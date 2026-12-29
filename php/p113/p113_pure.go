//go:build !arm64 && !amd64

package p113

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p112"
	"unsafe"
)

func Fn498(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, Z, b, w, j, aa, p, ab, ac, x, y, ad, q, z, k, A int32
	var B, ae, af, ag, ah, r, ai, aj, C, ak, al, s, am, an, D, ao int32
	var ap, E, F, t, u, v, G, H, I, J, aq, K, d, ar, as, L int32
	var at, N, au, av, aw, ax, ay, l, az, aA, O, aB, g, aC, n, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, P, aO, aP, Q, c, aQ int32
	var R, aR, aS, S, aT, h, aU, aV, aW, e, T, aX, U, V, aY, f int32
	var W, aZ, o, a0, a1, X, a2, a3, Y, a4, a5, a6 int32
	i = 0
	Z = m.G0
	b = Z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	w = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j-7) <= 4294967291 {
		goto i
	}
	p = l0 + 48
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ab == 6 {
		goto j
	}
	x = 1
	y = Fn9547(m, p, x)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if y != 0 {
		q = y
		goto e
	}
	t = p
	u = x
	v = 4
f:
	G = v
	H = t
	I = u
	J = 9
k:
	Fn9530(m, J, I, 0, G, H)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
d:
	m.G0 = b + 32
	return
c:
	K = 0
	d = Fn531(m, l0+80, K, 9357320, K, 3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if d == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if N != 0 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ax = Fn545(m, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	l = ax
n:
	if l != 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if az == 0 {
		goto g
	}
	Fn15665(m, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	O = 0
	Fn8929(m, O, 2, 8696781, O)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
i:
	Fn9529(m, 3, 6)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		G = 0
		H = i
		I = i
		J = w
		goto k
	}
a:
	return
e:
	z = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if j == 3 {
		goto c
	}
	k = l0 + 96
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if A != 6 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ah
h:
	if uint32(j) < 5 {
		goto c
	}
	r = l0 + 112
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ai == 4 {
		goto p
	}
	C = 5
	ak = Fn9553(m, r, b+20, C)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		E = r
		F = C
		goto q
	}
r:
	if j != 6 {
		goto c
	}
	s = l0 + 128
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if am == 4 {
		goto s
	}
	D = 6
	ao = Fn9553(m, s, b+16, D)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto c
	}
	E = s
	F = D
q:
	t = E
	u = F
	v = 0
	goto f
j:
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	q = ac
	goto e
o:
	B = 4
	if A == B {
		goto t
	}
	af = Fn9560(m, k, b+28, b+24, 4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto h
	}
	t = k
	u = B
	v = 28
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	goto h
p:
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	goto r
s:
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	goto c
l:
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	if as == 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
u:
	L = 0
	Fn8929(m, L, 2, 8409050, L)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto v
g:
	g = Fn15082(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if g == 0 {
		goto w
	}
	n = 0
	aD = Fn15544(m, g, b+12, l, d)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		e = n
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aH = Fn499(m, aF, d, aG)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		e = n
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aM = Fn500(m, aJ, d, aK, aL)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		e = n
		goto b
	}
	P = q + 16
	aO = Fn15550(m, g, 0, b+8, P, z)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		e = n
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = Fn9490(m, Q&-8+24)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	R = c + 16
	aR = Fn15550(m, g, R, b+8, P, z)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		e = c
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(S+R))) = uint8(aT)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if aU != 0 {
		goto x
	}
	Fn11806(m, h+8)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
y:
	Y = 3
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Y
	Fn15083(m, g)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn546(m, l)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn15665(m, d)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto d
m:
	au = Fn544(m, N+16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	l = au
	goto n
b:
	T = Fn15016(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if T != 0 {
		goto A
	}
B:
	Fn9443(m, e)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Y = 2
	goto z
w:
	e = 0
	goto b
x:
	Fn9643(m, h, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto y
A:
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	if U == 0 {
		goto C
	}
	f = U
D:
	W = T
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+64))
	o = base.I32_rem_s(aZ+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = o
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if a0 == o {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(f+o<<2))) = W
	X = Fn15016(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if X != 0 {
		W = X
		goto E
	}
	goto B
C:
	V = Fn9519(m, 1, 72)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = V
	f = V
	goto D
F:
	a1 = base.I32_rem_s(base.I32_extend8_s(o+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = a1
	goto G
}
func Fn792(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, p, q, r, s, t, u, v, w, x, e, c, y, f int32
	var g, z, A, B, h, d, C, i, D, E, F, G, H, I, J, K int32
	var L, N, O, P, j, Q, R, S, T, U, V, W, X, Y, Z, k int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var l, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = o, q, D, F, H, J, L, O, Q, S, U, W, Y, aa, ac, ae
	_, _, _, _, _, _, _, _, _, _, _, _, _ = ag, ai, ak, am, ao, aq, as, au, aw, ay, aA, aC, aE
	n = m.G0
	b = n - 336
	m.G0 = b
	o = Fn9260(m, 8993016, 9898528)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn9147(m, 9227760, 9898540)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn9010(m, 8604202, 12, 437)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn9009(m, 8604202, 12, 438)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn9009(m, 8667649, 23, 438)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.MemoryFill(m, b+4, int32(0), int32(332))
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, 8435350, 14, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	c = Fn9623(m, b+4, e, 536879136)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 439
	f = 25533592
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = f
	base.MemoryCopy(m, f, int32(23223184), int32(104))
	*(*int32)(unsafe.Add(a, _consts[4])) = 440
	*(*int32)(unsafe.Add(a, _consts[5])) = 441
	*(*int32)(unsafe.Add(a, _consts[6])) = 88
	*(*int32)(unsafe.Add(a, _consts[7])) = 207
	g = 0
	*(*int32)(unsafe.Add(a, _consts[8])) = g
	base.MemoryFill(m, b+4, g, int32(332))
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, 8435365, 14, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	d = Fn9623(m, b+4, h, 536879136)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+252)) = 442
	i = 25533696
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = i
	base.MemoryCopy(m, i, int32(23223184), int32(104))
	*(*int32)(unsafe.Add(a, _consts[10])) = 443
	*(*int32)(unsafe.Add(a, _consts[11])) = 444
	*(*int32)(unsafe.Add(a, _consts[12])) = 88
	*(*int32)(unsafe.Add(a, _consts[13])) = 207
	*(*int32)(unsafe.Add(a, _consts[14])) = 0
	D = Fn9955(m, 9066251, 10, 31, 1, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn9955(m, 9106281, 13, 15, 1, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn9955(m, 9017818, 17, -15, 1, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn9955(m, 9066232, 18, 31, 1, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn9955(m, 9106259, 21, 15, 1, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn9955(m, 9092229, 13, 0, 1, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = 1
	Q = Fn9955(m, 9092259, 18, j, j, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn9955(m, 9092278, 15, 2, 1, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn9955(m, 9092243, 15, 3, 1, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn9955(m, 9087786, 10, 5, 1, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn9955(m, 9092462, 11, 4, 1, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	k = 1
	aa = Fn9955(m, 9124745, 13, k, k, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn9955(m, 9010384, 17, 2, 1, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn9955(m, 9113082, 8, 3, 1, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn9955(m, 9123032, 10, 4, 1, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn9955(m, 9010903, 21, 0, 1, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn9958(m, 9073512, 12, 9196555, 1, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn9955(m, 9077123, 11, 4896, 1, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn9955(m, 9086996, 7, 0, 1, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	l = 1
	aq = Fn9955(m, 9120712, 15, l, l, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn9955(m, 9030098, 14, 2, 1, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn9955(m, 9068001, 10, -1, 1, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn9955(m, 9057162, 17, -2, 1, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn9955(m, 9058196, 15, -3, 1, l1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = Fn9955(m, 9057110, 14, -4, 1, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn9955(m, 9057629, 14, -5, 1, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn9955(m, 9057043, 18, -6, 1, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn11412(m, 9898304, l1, l0)
	a = m.M
	aG = m.ExcPending
	if aG == 0 {
		m.G0 = b + 336
		return 0
	}
a:
	return 0
}
func Fn1864(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aJ, b, aK, X, aL, i, aM, j, e, aN, aO, k, aP, Y, aQ, v int32
	var w, Z, aa, ab, l, ac, n, ad, aR, x, aS, aT, aU, y, aV, aW int32
	var aX, aY, ae, aZ, z, a0, a1, a2, a3, af, a4, A, a5, a6, a7, a8 int32
	var ag, a9, B, ba, bb, bc, bd, ah, be, C, bf, bg, bh, bi, ai, bj int32
	var aj, bk, bl, D, ak, E, F, al, c, bm, d, o, am, bn, f, an int32
	var p, ao, bo, g, ap, G, H, aq, I, J, K, L, N, ar, as, at int32
	var au, av, O, h, P, Q, q, r, s, aw int32
	var t, R, ax, ay, az, aA, aB, S, aC, u, T, U, V, W, aD, aE int64
	var aF, aG, aH, aI int64
	aJ = m.G0
	b = aJ - 32
	m.G0 = b
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aK != 6 {
		goto n
	}
	j = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[15]))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aN == 8 {
		goto o
	}
	x = e
p:
	if x == 0 {
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Fn9530(m, 3, 1, aT+16, 0, j)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
n:
	X = 6
	Fn9529(m, X, X)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	i = 0
	Fn9530(m, 1, i, i, i, i)
	a = m.M
	aM = m.ExcPending
	if aM == 0 {
		goto b
	}
a:
	return
e:
	y = l0 - -64
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aV == 4 {
		goto r
	}
	aX = Fn9553(m, y, b+28, 2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto h
	}
	ae = 0
	Fn9530(m, 9, 2, ae, ae, y)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
o:
	if e == 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	if k == e {
		goto e
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aP&1 != 0 {
		goto s
	}
	ab = k
t:
	l = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ac = base.B2i32(l == e)
	if l == e {
		n = ac
		goto f
	}
	if l != 0 {
		ab = l
		goto t
	}
	n = ac
f:
	ad = n
u:
	if ad != 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, _consts[15]))
	x = aR
	goto p
s:
	Y = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if Y == 0 {
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+288))
	v = aQ
	w = Y - 1
w:
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	aa = base.B2i32(Z == e)
	if Z == e {
		n = aa
		goto f
	}
	if w != 0 {
		v = v + 4
		w = w - 1
		goto w
	}
	n = aa
	goto f
v:
	ad = 0
	goto u
q:
	Fn9530(m, 9, 1, 0, 18, j)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
h:
	z = l0 + 80
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if a0 == 4 {
		goto x
	}
	a2 = Fn9553(m, z, b+24, 3)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		goto i
	}
	af = 0
	Fn9530(m, 9, 3, af, af, z)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
r:
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aW
	goto h
i:
	A = l0 + 96
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if a5 == 4 {
		goto y
	}
	a7 = Fn9553(m, A, b+20, 4)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		goto j
	}
	ag = 0
	Fn9530(m, 9, 4, ag, ag, A)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
x:
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a1
	goto i
j:
	B = l0 + 112
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ba == 4 {
		goto z
	}
	bc = Fn9553(m, B, b+16, 5)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		goto k
	}
	ah = 0
	Fn9530(m, 9, 5, ah, ah, B)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a6
	goto j
k:
	C = l0 + 128
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if bf == 4 {
		goto A
	}
	bh = Fn9553(m, C, b+12, 6)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto l
	}
	ai = 0
	Fn9530(m, 9, 6, ai, ai, C)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
z:
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bb
	goto k
l:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aj < 0 {
		goto B
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	D = *(*int32)(unsafe.Add(a, uint32(bl-8)))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+28))
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = 1
	c = aj >> (uint(al) % 32)
	bm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = bm >> (uint(al) % 32)
	o = 0
	if c|d|d < o {
		goto C
	}
	if c == 0 {
		f = o
		goto c
	}
	if d == 0 {
		f = o
		goto c
	}
	if d == 0 {
		f = o
		goto c
	}
	am = base.I32_div_u_s(int32(2147483647), d)
	if am < c {
		f = 1
		goto c
	}
	bn = base.I32_div_u_s(am, d)
	f = base.B2i32(bn < c)
c:
	an = f
D:
	if an != 0 {
		goto g
	}
	p = 0
	if d|c|c < p {
		goto E
	}
	if d == 0 {
		g = p
		goto d
	}
	if c == 0 {
		g = p
		goto d
	}
	if c == 0 {
		g = p
		goto d
	}
	ao = base.I32_div_u_s(int32(2147483647), c)
	if ao < d {
		g = 1
		goto d
	}
	bo = base.I32_div_u_s(ao, c)
	g = base.B2i32(bo < d)
d:
	ap = g
F:
	if ap != 0 {
		goto g
	}
	t = base.I64_extend_i32_s(c)
	R = t + base.I64_extend_i32_s(ak)
	G = ak - c
	ax = base.I64_extend_i32_s(G)
	if ax <= R {
		goto G
	}
H:
	if c <= 0 {
		goto g
	}
	aA = base.I64_extend_i32_s(d)
	aB = aA * aA
	S = 1
	aC = aB * t
	aq = -2
	I = E
	u = aC
	J = E
	K = c
	L = G
	T = aC << (uint(S) % 64)
	U = 0
	N = base.I32_wrap_i64(R)
I:
	if u <= 0 {
		goto J
	}
	ar = 1
	as = I - ar
	at = J + ar
	V = U + t*t<<(uint(S)%64)
	W = u - V
	if 0 < W {
		h = as
		aG = W
		P = at
		Q = K
		q = L
		aH = T
		aI = V
		r = N
		goto K
	}
	au = as
	aD = W
	av = at
	aE = V
L:
	O = 1
	aF = T - aB<<(uint(S)%64)
	h = au
	aG = aD + aF
	P = av
	Q = K - O
	q = L + O
	aH = aF
	aI = aE
	r = N - O
K:
	if h == aq {
		goto m
	}
	if r < q {
		goto m
	}
	s = q
M:
	Fn2120(m, D, s, P, F)
	a = m.M
	Fn2120(m, D, s, h, F)
	a = m.M
	aw = s + 1
	if r+1 != aw {
		s = aw
		goto M
	}
m:
	if 0 < Q {
		aq = h
		I = h
		u = aG
		J = P
		K = Q
		L = q
		T = aH
		U = aI
		N = r
		goto I
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
A:
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bg
	goto l
B:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9538(m, 4, 8959838, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
C:
	an = 1
	goto D
E:
	ap = 1
	goto F
G:
	H = G
	ay = ax - 1
N:
	Fn2120(m, D, H, E, F)
	a = m.M
	az = ay + 1
	if az < R {
		H = H + 1
		ay = az
		goto N
	}
	goto H
J:
	au = I
	aD = u
	av = J
	aE = U
	goto L
}
func Fn1965(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aj, b, E, ak, l, al, n, d, am, an, o, ao, F, ap, t, u int32
	var G, H, I, p, J, q, K, aq, v, ar, as, at, w, au, av, aw int32
	var ax, L, ay, x, az, aA, aB, aC, N, aD, y, aE, aF, aG, aH, O int32
	var aI, P, aJ, aK, r, z, aL, A, aM, aN, B, aO, C, Q, aP, R int32
	var f, aQ, S, h, aR, D, T, aS, aT, i, s, U, V, aU, aV, j int32
	var W, aW, aX, aY, X, Y, aZ, Z, aa, a0, a1, a2, ab, c, a3, a4 int32
	var a5, ac, ad, a6, a7, a8, e, a9, k, ba, bb, ae, bc, af, bd, ag int32
	var g, be, ah int32
	var bf, ai, bg, bh, bi int64
	_ = ba
	aj = m.G0
	b = aj - 80
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(E-6) <= 4294967293 {
		goto j
	}
	n = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[15]))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if am == 8 {
		goto k
	}
	v = d
l:
	if v == 0 {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Fn9530(m, 3, 1, as+16, 0, n)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
j:
	Fn9529(m, 4, 5)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	l = 0
	Fn9530(m, 1, l, l, l, l)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		goto b
	}
a:
	return
d:
	w = l0 - -64
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if au == 4 {
		goto n
	}
	aw = Fn9553(m, w, b+76, 2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto f
	}
	L = 0
	Fn9530(m, 9, 2, L, L, w)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
k:
	if d == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if o == d {
		goto d
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ao&1 != 0 {
		goto o
	}
	I = o
p:
	p = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = base.B2i32(p == d)
	if p == d {
		q = J
		goto e
	}
	if p != 0 {
		I = p
		goto p
	}
	q = J
e:
	K = q
q:
	if K != 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, _consts[15]))
	v = aq
	goto l
o:
	F = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if F == 0 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)+288))
	t = ap
	u = F - 1
s:
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	H = base.B2i32(G == d)
	if G == d {
		q = H
		goto e
	}
	if u != 0 {
		t = t + 4
		u = u - 1
		goto s
	}
	q = H
	goto e
r:
	K = 0
	goto q
m:
	Fn9530(m, 9, 1, 0, 18, n)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
f:
	x = l0 + 80
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if az == 4 {
		goto t
	}
	aB = Fn9553(m, x, b+72, 3)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto g
	}
	N = 0
	Fn9530(m, 9, 3, N, N, x)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
n:
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	goto f
g:
	y = l0 + 96
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aE == 4 {
		goto u
	}
	aG = Fn9553(m, y, b+68, 4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto h
	}
	O = 0
	Fn9530(m, 9, 4, O, O, y)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
t:
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	goto g
h:
	if E == 4 {
		goto v
	}
	P = l0 + 112
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aJ == 7 {
		r = P
		goto i
	}
	Fn9530(m, 9, 5, 0, 6, P)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
u:
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	goto h
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z < 0 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A < 0 {
		goto x
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	B = *(*int32)(unsafe.Add(a, uint32(aN-8)))
	if r != 0 {
		goto y
	}
	af = 0
	bd = m.G0
	ag = 32
	g = bd - ag
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = z
	bi = Fn27776(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = base.I32_wrap_i64(bi) * 42
	be = Fn1984(m, B, g+12)
	a = m.M
	m.G0 = g + ag
	if be != 0 {
		goto z
	}
	ah = 2
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ah
	goto b
v:
	r = 0
	goto i
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9538(m, 3, 8959838, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2147483647
	Fn9538(m, 4, 8959838, b+16)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
y:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	C = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	if C == 0 {
		goto B
	}
	h = Fn9493(m, C, 4, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	T = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if T != 0 {
		goto C
	}
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a8 = m.G0
	e = a8 - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a7
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = C
	a9 = m.G0
	k = a9 - 16
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	ai = 1000000000
	ba = Fn27780(m, 0, ai, k+8)
	a = m.M
	bg = *(*int64)(unsafe.Add(a, uint32(k)+8))
	bh = base.I64_div_u_s(bg, ai)
	m.G0 = k + 16
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = base.I32_wrap_i64(bh) * 42
	bb = Fn1984(m, B, e+12)
	a = m.M
	m.G0 = e + 32
	if bb != 0 {
		goto E
	}
	ae = 2
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae
	Fn9443(m, h)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
B:
	Q = 0
	aP = m.G0
	R = 32
	f = aP - R
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z
	bf = Fn27776(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = base.I32_wrap_i64(bf) * 42
	aQ = Fn1984(m, B, f+12)
	a = m.M
	m.G0 = f + R
	if aQ != 0 {
		goto G
	}
	S = 2
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	goto b
G:
	S = 3
	goto H
C:
	aS = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(D)+16))
	i = aT
	s = 0
	U = T
I:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if V != 0 {
		goto J
	}
	ac = s
K:
	ad = U - 1
	if ad != 0 {
		i = i + (aS<<1&8 ^ 24)
		s = ac
		U = ad
		goto I
	}
	goto D
J:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+67)) = uint8(aU)
	if V == 10 {
		goto L
	}
	j = i
M:
	W = Fn11639(m, j, b+67)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	if aX == 1 {
		goto N
	}
	if W < 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(h+s<<2))) = W
	ac = s + 1
	goto K
L:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	j = aV + 8
	goto M
N:
	Fn9443(m, h)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if X == 10 {
		goto P
	}
	Z = j
	aa = X
Q:
	switch aa&255 - 2 {
	case 0, 1, 16:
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
	case 17:
		goto ad
	default:
		ab = 8710982
	}
ae:
	c = ab
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	Fn9537(m, 5, 8679510, b+32)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
R:
	ab = 8705109
	goto ae
Y:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	c = 8493992
	goto c
ac:
	c = 8896023
	goto c
ab:
	c = 8891287
	goto c
V:
	c = 8414685
	goto c
aa:
	c = 8839066
	goto c
Z:
	c = 8839331
	goto c
X:
	c = 8869551
	goto c
U:
	c = 8758555
	goto c
T:
	c = 8494133
	goto c
S:
	c = 8459864
	goto c
W:
	a0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	c = a2 + 16
	goto c
P:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	Z = Y + 8
	aa = aZ
	goto Q
O:
	Fn9443(m, h)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2147483647
	Fn9538(m, 5, 8959598, b+48)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
E:
	ae = 3
	goto F
z:
	ah = 3
	goto A
}
func Fn2228(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aV, b, F, G, H, I, aW, aX, ax, J, f, K, k, L, l, N int32
	var ay, O, n, P, o, Q, p, R, g, S, aY, az, aZ, a0, aA, a1 int32
	var a2, a3, aB, aC, aD, T, c, U, q, V, aE, W, r, X, s, Y int32
	var t, Z, h, aa, u, ab, a4, ac, a5, aF, a6, a7, aG, a8, a9, ba int32
	var bb, aH, aI, aJ, ad, d, ae, v, af, w, ag, aK, ah, x, ai, y int32
	var aj, z, ak, i, al, bc, am, bd, aL, be, bf, aM, bg, bh, bi, bj int32
	var aN, aO, aP, an, e, ao, A, ap, aQ, aq, B, ar, C, as, j, at int32
	var D, au, E, av, bk, aw, bl, aR, bm, bn, aS, bo, bp, bq, br, aT int32
	var aU int32
	var bs, bt, bu, bv, bw, bx, by int64
	aV = m.G0
	b = aV + -64
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = by
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	J = I
	K = -16
	L = F
	N = G
	O = I
	P = F
	Q = H
	R = H
	S = G
	ax = J
	f = K
	k = L
	l = N
	ay = O
	n = P
	o = Q
	p = R
	g = S
	for {
		aY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[16]))))
		az = 2
		aZ = *(*int32)(unsafe.Add(a, uint32(b+aY<<(uint(az)%32))))
		a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[17]))))
		aA = base.I32_rotl(aZ+(ay+(n^(l^p))), a0)
		a1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[18]))))
		a2 = *(*int32)(unsafe.Add(a, uint32(b+a1<<(uint(az)%32))))
		a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))))
		aB = base.I32_rotl(a2+(ax+(k&(o^g)^g))+1352829926, a3)
		aC = f + 1
		if aC != 0 {
			J = k
			K = aC
			L = g
			N = p
			O = n
			P = l
			Q = aB
			R = aA
			S = o
			ax = J
			f = K
			k = L
			l = N
			ay = O
			n = P
			o = Q
			p = R
			g = S
			continue
		}
		break
		break
	}
	T = k
	U = 16
	V = g
	W = n
	X = aB
	Y = aA
	Z = p
	aa = l
	ab = o
	aD = T
	c = U
	q = V
	aE = W
	r = X
	s = Y
	t = Z
	h = aa
	u = ab
	for {
		a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))))
		ac = 2
		a5 = *(*int32)(unsafe.Add(a, uint32(b+a4<<(uint(ac)%32))))
		aF = int32(uint32(c)>>(uint(ac)%32)) & 1073741820
		a6 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[21])))
		a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))))
		aG = base.I32_rotl(a5+(aD+(q^(r|(u^-1))))+a6, a7)
		a8 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[23])))
		a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))))
		ba = *(*int32)(unsafe.Add(a, uint32(b+a9<<(uint(ac)%32))))
		bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))))
		aH = base.I32_rotl(a8+(ba+(aE+(s&(t^h)^h))), bb)
		aI = c + 1
		if aI != 32 {
			T = q
			U = aI
			V = u
			W = h
			X = aG
			Y = aH
			Z = s
			aa = t
			ab = r
			aD = T
			c = U
			q = V
			aE = W
			r = X
			s = Y
			t = Z
			h = aa
			u = ab
			continue
		}
		break
		break
	}
	ad = q
	ae = 32
	af = r
	ag = s
	ah = h
	ai = t
	aj = aG
	ak = aH
	al = u
	aJ = ad
	d = ae
	v = af
	w = ag
	aK = ah
	x = ai
	y = aj
	z = ak
	i = al
	for {
		bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[20]))))
		am = 2
		bd = *(*int32)(unsafe.Add(a, uint32(b+bc<<(uint(am)%32))))
		aL = int32(uint32(d)>>(uint(am)%32)) & 1073741820
		be = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[21])))
		bf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[22]))))
		aM = base.I32_rotl(bd+(aJ+(y&(v^i)^i))+be, bf)
		bg = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[23])))
		bh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[24]))))
		bi = *(*int32)(unsafe.Add(a, uint32(b+bh<<(uint(am)%32))))
		bj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))))
		aN = base.I32_rotl(bg+(bi+(aK+(x^(z|(w^-1))))), bj)
		aO = d + 1
		if aO != 48 {
			ad = i
			ae = aO
			af = y
			ag = z
			ah = x
			ai = w
			aj = aM
			ak = aN
			al = v
			aJ = ad
			d = ae
			v = af
			w = ag
			aK = ah
			x = ai
			y = aj
			z = ak
			i = al
			continue
		}
		break
		break
	}
	an = i
	ao = 48
	ap = v
	aq = x
	ar = aM
	as = aN
	at = z
	au = y
	av = w
	aP = an
	e = ao
	A = ap
	aQ = aq
	B = ar
	C = as
	j = at
	D = au
	E = av
	for {
		bk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[20]))))
		aw = 2
		bl = *(*int32)(unsafe.Add(a, uint32(b+bk<<(uint(aw)%32))))
		aR = int32(uint32(e)>>(uint(aw)%32)) & 1073741820
		bm = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[21])))
		bn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[22]))))
		aS = base.I32_rotl(bl+(aP+(A^(D^B)))+bm, bn)
		bo = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[23])))
		bp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[24]))))
		bq = *(*int32)(unsafe.Add(a, uint32(b+bp<<(uint(aw)%32))))
		br = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[25]))))
		aT = base.I32_rotl(bo+(bq+(aQ+(E&(C^j)^j))), br)
		aU = e + 1
		if aU != 64 {
			an = A
			ao = aU
			ap = D
			aq = E
			ar = aS
			as = aT
			at = C
			au = B
			av = j
			aP = an
			e = ao
			A = ap
			aQ = aq
			B = ar
			C = as
			j = at
			D = au
			E = av
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aT + I + B
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E + F + aS
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j + G + A
	*(*int32)(unsafe.Add(a, uint32(l0))) = C + H + D
	base.MemoryFill(m, b, int32(0), int32(64))
	m.G0 = b - -64
	return
}
func Fn2502(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, c, b, aK, S, aL, T, U, aM, V, k, l, F, W, X, Y int32
	var p, i, aN, Z, aO, G, H, aa, ab, ac, q, ad, r, ae, aP, aQ int32
	var af, ag, aR, aS, aT, aU, aV, ah, ai, aj, ak, aW, al, aX, s, aY int32
	var d, e, aZ, a0, t, a1, am, a2, I, J, an, ao, ap, u, aq, v int32
	var ar, a3, K, a4, a5, a6, n, L, as, at, au, w, j, a7, av, a8 int32
	var N, O, aw, ax, ay, x, az, y, aA, a9, ba, aB, aC, bb, bc, bd int32
	var be, bf, bg, z, A, f, g, h, B, C, bh, P, bi, aD, bj, bk int32
	var bl, D, bm, bn, bo, bp, aE, bq, br, aF, bs, bt, bu, aG, bv, bw int32
	var Q, bx, by, bz, aH, bA, bB, R, bC, bD, bE, bF, bG, aI, aJ, bH int32
	var bI, bJ, bK, o, bL, bM int32
	_ = bL
	E = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	Fn2376(m, E)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aL == 8 {
		goto l
	}
	if S != 2 {
		goto m
	}
	d = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[26]))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aZ == 8 {
		goto n
	}
	K = e
o:
	if K == 0 {
		goto p
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	Fn9530(m, 3, 1, a5+16, 0, d)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
c:
	m.G0 = b - -64
	return
a:
	return
b:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	C = B - 32
	Fn2376(m, C)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	P = B - 24
	bi = *(*int32)(unsafe.Add(a, uint32(P)))
	if bi == 0 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(B-8)))
	Fn25605(m, c+-52, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	D = 2
	bm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bn = Fn2510(m, f, bm, h, c+-52, C, c+-8, c+-12, c+-13)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == -1 {
		o = D
		goto d
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+51)))
	if bp == 1 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bA = *(*int32)(unsafe.Add(a, uint32(aH)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	R = m.T0[bB].(func(*base.Module, int32) int32)(m, aH)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	if R != 0 {
		aI = R
		goto j
	}
	Fn2382(m, C, 7, 8622334)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	o = D
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	bL = Fn25590(m, c+-52)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto c
e:
	f = z
	g = A
	h = 0
	goto b
l:
	T = 1
	if S != T {
		goto s
	}
	k = l0 + 16
	l = l0 + 48
	F = 0
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if W == 8 {
		goto t
	}
	af = W
u:
	ag = af & 255
	if ag != 4 {
		goto v
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	z = F
	A = k
	goto e
k:
	Fn9530(m, aj, ah, ak, 0, ai)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto c
s:
	U = 1
	Fn9529(m, U, U)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	V = 0
	ah = V
	ai = E
	aj = T
	ak = V
	goto k
w:
	aS = Fn9553(m, l, c+-4, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		z = F
		A = k
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, _consts[27]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ah = 1
	ai = l
	aj = 8
	ak = aV + 16
	goto k
t:
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	p = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	i = *(*int32)(unsafe.Add(a, _consts[27]))
	if p == i {
		goto x
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if aN&1 != 0 {
		goto y
	}
	ac = p
z:
	q = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ad = base.B2i32(q == i)
	if q == i {
		r = ad
		goto f
	}
	if q != 0 {
		ac = q
		goto z
	}
	r = ad
f:
	ae = r
A:
	if ae != 0 {
		goto B
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	af = aQ
	goto u
x:
	f = Y
	g = k
	h = X
	goto b
y:
	Z = *(*int32)(unsafe.Add(a, uint32(p)+272))
	if Z == 0 {
		goto C
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)+288))
	G = aO
	H = Z - 1
D:
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	ab = base.B2i32(aa == i)
	if aa == i {
		r = ab
		goto f
	}
	if H != 0 {
		G = G + 4
		H = H - 1
		goto D
	}
	r = ab
	goto f
C:
	ae = 0
	goto A
B:
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	f = aP
	g = k
	h = X
	goto b
v:
	if ag != 1 {
		goto w
	}
	f = F
	g = k
	h = 1
	goto b
m:
	al = 2
	Fn9529(m, al, al)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	s = 0
	Fn9530(m, 1, s, s, s, s)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto c
g:
	n = l0 - -64
	L = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if as == 8 {
		goto E
	}
	aB = as
F:
	aC = aB & 255
	if aC != 4 {
		goto G
	}
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb
	z = L
	A = d
	goto e
n:
	if e == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	if t == e {
		goto g
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if a1&1 != 0 {
		goto H
	}
	ap = t
I:
	u = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aq = base.B2i32(u == e)
	if u == e {
		v = aq
		goto h
	}
	if u != 0 {
		ap = u
		goto I
	}
	v = aq
h:
	ar = v
J:
	if ar != 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[26]))
	K = a3
	goto o
H:
	am = *(*int32)(unsafe.Add(a, uint32(t)+272))
	if am == 0 {
		goto K
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+288))
	I = a2
	J = am - 1
L:
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	ao = base.B2i32(an == e)
	if an == e {
		v = ao
		goto h
	}
	if J != 0 {
		I = I + 4
		J = J - 1
		goto L
	}
	v = ao
	goto h
K:
	ar = 0
	goto J
p:
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto c
M:
	bc = Fn9553(m, n, c+-4, 2)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		z = L
		A = d
		goto e
	}
	be = *(*int32)(unsafe.Add(a, _consts[27]))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	Fn9530(m, 8, 2, bf+16, 0, n)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto c
E:
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	w = *(*int32)(unsafe.Add(a, uint32(au)+16))
	j = *(*int32)(unsafe.Add(a, _consts[27]))
	if w == j {
		goto N
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if a7&1 != 0 {
		goto O
	}
	ay = w
P:
	x = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	az = base.B2i32(x == j)
	if x == j {
		y = az
		goto i
	}
	if x != 0 {
		ay = x
		goto P
	}
	y = az
i:
	aA = y
Q:
	if aA != 0 {
		goto R
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	aB = ba
	goto F
N:
	f = au
	g = d
	h = at
	goto b
O:
	av = *(*int32)(unsafe.Add(a, uint32(w)+272))
	if av == 0 {
		goto S
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+288))
	N = a8
	O = av - 1
T:
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	ax = base.B2i32(aw == j)
	if aw == j {
		y = ax
		goto i
	}
	if O != 0 {
		N = N + 4
		O = O - 1
		goto T
	}
	y = ax
	goto i
S:
	aA = 0
	goto Q
R:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	f = a9
	g = d
	h = at
	goto b
G:
	if aC != 1 {
		goto M
	}
	f = L
	g = d
	h = 1
	goto b
q:
	aD = 0
	Fn11878(m, aD, 8598238, aD)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto c
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(P)))
	bH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+68))
	m.T0[bI].(func(*base.Module, int32, int32))(m, aJ, aI)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(B-12))) = bK
	o = 3
	goto d
U:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn22880(m, bE, aG)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aI = bG
	goto j
r:
	aE = *(*int32)(unsafe.Add(a, uint32(P)))
	bq = *(*int32)(unsafe.Add(a, uint32(aE)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+88))
	aF = m.T0[br].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aF)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+48))
	aG = m.T0[bu].(func(*base.Module, int32) int32)(m, aF)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if aG != 0 {
		goto U
	}
	Fn2382(m, C, 7, 8622334)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Q == 0 {
		o = D
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(Q)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	m.T0[by].(func(*base.Module, int32))(m, Q)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	o = D
	goto d
}
func Fn2847(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, X, b, Y, z, A, Z, u, aa, ab, B, C, ac, s, v, ad int32
	var ae, D, af, ag, E, F, G, H, I, J, K, ah, w, ai, L, aj int32
	var N, ak, x, al, am, O, an, ao, g, ap, d, aq, ar, as, at, au int32
	var av, aw, ax, P, h, ay, c, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, p, aJ, Q, aK, aL, aM, aN, aO, e, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, R, i, aX, aY, aZ, a0, a1, a2, r, a3, n, a4, S, q int32
	var a5, a6, a7, a8, a9, j, o, ba, t, bb, bc, bd, be, T, bf, bg int32
	var bh, bi, bj, bk, bl, U, f, bm, bn, bo, bp, bq, br, bs, bt, V int32
	var k, bu int32
	var y, W int64
	_, _, _, _ = aL, aN, a1, bd
	l = 0
	X = m.G0
	b = X - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	Fn2376(m, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(z-3) <= 4294967293 {
		goto l
	}
	u = l0 + 48
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aa == 6 {
		goto m
	}
	B = 1
	C = Fn9547(m, u, B)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if C != 0 {
		s = C
		goto i
	}
	E = u
	F = B
	G = 4
n:
	H = 9
	I = E
	J = G
	K = F
o:
	Fn9530(m, H, K, 0, J, I)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
a:
	return
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn2376(m, w-16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	L = w - 8
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if aj == 0 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if x < 0 {
		goto q
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if am == 91 {
		goto r
	}
s:
	Fn9538(m, 1, 8642614, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
l:
	A = 1
	Fn9529(m, A, 2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	H = A
	I = l
	J = l
	K = l
	goto o
i:
	if z == 1 {
		goto g
	}
	v = l0 - -64
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ad == 4 {
		goto t
	}
	D = 2
	af = Fn9553(m, v, b+84, D)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto g
	}
	E = v
	F = D
	G = 0
	goto n
m:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	s = ab
	goto i
t:
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	goto g
p:
	N = 0
	Fn11878(m, N, 8605265, N)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9538(m, 1, 8747017, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
u:
	g = w - 12
	Fn2368(m, b+92, b+88, O, x, g)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < d {
		goto v
	}
	c = Fn25472(m, 152)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if c != 0 {
		goto w
	}
x:
	W = int64(*(*int32)(unsafe.Add(a, uint32(b)+84)))
	if int32(base.Ui32(int32(171))>>(uint(base.I32_wrap_i64(W))%32))&base.B2i32(uint64(W) < 8) == 0 {
		goto y
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aI = m.G0
	p = aI - 80
	m.G0 = p
	if g == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < aJ {
		goto h
	}
	if c == 0 {
		goto z
	}
	Q = Fn26701(m, p+16, aF, aG)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 23990908
	aL = Fn26668(m, c, Q, p+4, aH, 0, g)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = Fn26714(m, Q)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
h:
	m.G0 = p + 80
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < e {
		goto A
	}
	a1 = Fn26642(m, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(L)))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a3 <= 0 {
		goto B
	}
C:
	o = 0
j:
	if o != 0 {
		goto D
	}
E:
	Fn26913(m, c)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9443(m, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if U <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = U
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(f) <= 31 {
		goto F
	}
	if uint32(f+128) <= 8 {
		goto G
	}
	if uint32(f-65536) <= 34 {
		goto H
	}
	if uint32(f-65792) <= 32 {
		goto I
	}
	if uint32(f-66048) <= 13 {
		goto J
	}
	if uint32(f-66304) <= 21 {
		goto K
	}
	if uint32(f-66560) <= 8 {
		goto L
	}
	if f&-2 == 66816 {
		goto M
	}
	V = 9007263
N:
	k = V
c:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	Fn8929(m, 0, 2, 8580322, b+32)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
r:
	O = s + 16
	an = int32(*(*uint8)(unsafe.Add(a, uint32(O+x-1))))
	if an == 93 {
		goto u
	}
	goto s
v:
	if uint32(d) <= 31 {
		goto O
	}
	if uint32(d+128) <= 8 {
		goto P
	}
	if uint32(d-65536) <= 34 {
		goto Q
	}
	if uint32(d-65792) <= 32 {
		goto R
	}
	if uint32(d-66048) <= 13 {
		goto S
	}
	if uint32(d-66304) <= 21 {
		goto T
	}
	if uint32(d-66560) <= 8 {
		goto U
	}
	if d&-2 == 66816 {
		goto V
	}
	P = 9007263
W:
	h = P
d:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	Fn9538(m, 1, 8580277, b - -64)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
O:
	aq = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[29])))
	h = aq
	goto d
P:
	ar = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[30])))
	h = ar
	goto d
Q:
	as = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[31])))
	h = as
	goto d
R:
	at = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[32])))
	h = at
	goto d
S:
	au = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[33])))
	h = au
	goto d
T:
	av = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[34])))
	h = av
	goto d
U:
	aw = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[35])))
	h = aw
	goto d
V:
	ax = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[36])))
	P = ax
	goto W
w:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(aA)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 52
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309032
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9251090
	Fn9538(m, 2, 8580673, b+16)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn26913(m, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9443(m, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto h
A:
	if uint32(e) <= 31 {
		goto X
	}
	if uint32(e+128) <= 8 {
		goto Y
	}
	if uint32(e-65536) <= 34 {
		goto Z
	}
	if uint32(e-65792) <= 32 {
		goto aa
	}
	if uint32(e-66048) <= 13 {
		goto ab
	}
	if uint32(e-66304) <= 21 {
		goto ac
	}
	if uint32(e-66560) <= 8 {
		goto ad
	}
	if e&-2 == 66816 {
		goto ae
	}
	R = 9007263
af:
	i = R
e:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	Fn9538(m, 1, 8580212, b+48)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn26913(m, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9443(m, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
X:
	aP = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[29])))
	i = aP
	goto e
Y:
	aQ = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[30])))
	i = aQ
	goto e
Z:
	aR = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[31])))
	i = aR
	goto e
aa:
	aS = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[32])))
	i = aS
	goto e
ab:
	aT = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[33])))
	i = aT
	goto e
ac:
	aU = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[34])))
	i = aU
	goto e
ad:
	aV = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[35])))
	i = aV
	goto e
ae:
	aW = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[36])))
	R = aW
	goto af
B:
	if r == 0 {
		goto ag
	}
	n = 3
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if a4 != 944111087 {
		j = n
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if S == 0 {
		o = r
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(S)))
	if q == 0 {
		j = n
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a5 != 944111087 {
		j = n
		goto f
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if a6 != 2 {
		j = n
		goto f
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	if a7 != 0 {
		j = n
		goto f
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+6)))
	if a8 != 0 {
		j = n
		goto f
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+7)))
	if a9 == 0 {
		o = r
		goto j
	}
	j = n
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	goto C
ag:
	j = 1
	goto f
D:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if ba&1 != 0 {
		goto ah
	}
	t = Fn26611(m, c)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if t != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
k:
	goto E
ah:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto k
ak:
	bd = Fn26648(m, t)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if T != 0 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = t
	bi = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bi | 64
	goto k
ai:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(t)+20)))
	if bc&1 == 0 {
		goto ak
	}
	goto aj
al:
	bf = Fn26607(m, T)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn24939(m, bf)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto am
F:
	bm = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[29])))
	k = bm
	goto c
G:
	bn = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[30])))
	k = bn
	goto c
H:
	bo = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[31])))
	k = bo
	goto c
I:
	bp = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[32])))
	k = bp
	goto c
J:
	bq = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[33])))
	k = bq
	goto c
K:
	br = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[34])))
	k = br
	goto c
L:
	bs = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[35])))
	k = bs
	goto c
M:
	bt = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[36])))
	V = bt
	goto N
}
func Fn3450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, N, o, O, p, y, j, P, Q, R, q, S, T, U, z, V int32
	var W, c, X, Y, Z, A, k, aa, ab, ac, ad, B, r, s, C, l int32
	var ae, t, af, u, i, D, E, ag, ah, ai, v, aj, ak, al, F, am int32
	var an, d, ao, ap, aq, ar, G, as, at, au, av, w, H, n, aw, ax int32
	var ay, x, az, aA, aB, I, aC, aD, e, aE, aF, aG, J, K, b, aH int32
	var f, aI, g, h, aJ int64
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < 0 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	O = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[37])))
	if O != 255 {
		goto e
	}
	if o != 0 {
		goto f
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if ad != 1 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(B) < uint32(r+2) {
		goto g
	}
	t = r
h:
	af = 12092
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(af)
	u = t + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = u
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if u != E {
		goto i
	}
	G = D
j:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, as, G, 11)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	b = l2
b:
	aH = m.G0
	m.G0 = aH + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2575
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if p != y {
		goto k
	}
	A = p
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = A
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(k))) = l1
	aI = *(*int64)(unsafe.Add(a, uint32(l0)+84))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aI
	aa = *(*int32)(unsafe.Add(a, uint32(k)+44))
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = aa | 1
	b = l1
	goto b
k:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = p
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if P&16 == 0 {
		goto m
	}
	q = j
n:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(q)+44)))
	if S&1 != 0 {
		goto o
	}
	z = q
p:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, l0, z, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c == 0 {
		goto q
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	A = Z
	goto l
m:
	Fn3370(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		q = R
		goto n
	}
a:
	return 0
o:
	Fn3371(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	z = U
	goto p
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if Y == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto b
	}
	b = l2
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2577
	au = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, au, l1, 20)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if w != H {
		goto s
	}
	J = w
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(K))) = l1
	aJ = *(*int64)(unsafe.Add(a, uint32(l0)+84))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = aJ
	b = l1
	goto b
f:
	if o != 62 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2573
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, ab, l1, 25)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	b = l1 + 1
	goto b
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	C = B - s + 4098
	l = Fn3535(m, s, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l
	if l == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l + C
	t = l + (r - s)
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = 2
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ag&16 == 0 {
		goto u
	}
	v = i
v:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(v)+44)))
	if aj&1 != 0 {
		goto w
	}
	F = v
x:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, l0, F, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto y
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	G = ar
	goto j
u:
	Fn3370(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = ai
	goto v
w:
	Fn3371(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	F = al
	goto x
y:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ap == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto b
	}
	b = l2
	goto b
s:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = w
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aw&16 == 0 {
		goto z
	}
	x = n
A:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(x)+44)))
	if az&1 != 0 {
		goto B
	}
	I = x
C:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, l0, I, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto D
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	J = aG
	goto t
z:
	Fn3370(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	x = ay
	goto A
B:
	Fn3371(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	I = aB
	goto C
D:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if aF == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto b
	}
	b = l2
	goto b
}
func Fn3675(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, O, c, r, s, P, l, Q, R, t, S, T, n, u, v, w int32
	var U, x, y, z, A, B, C, D, V, W, j, b, k, X, E, F int32
	var e, Y, Z, aa, ab, d, ac, ad, G, H, ae, af, ag, o, ah, ai int32
	var I, aj, ak, al, am, f, an, ao, ap, aq, J, K, ar, L, as, i int32
	var at, au, av, p, q, aw, ax, ay, az, g, aA, N int32
	_, _ = ah, ao
	h = 0
	O = m.G0
	c = O - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(r-3) <= 4294967293 {
		goto h
	}
	l = l0 + 48
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Q == 4 {
		goto i
	}
	t = 1
	S = Fn9553(m, l, c+4, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto f
	}
	x = l
	y = t
	z = 0
j:
	A = 9
	B = x
	C = z
	D = y
k:
	Fn9530(m, A, D, 0, C, B)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	return
c:
	b = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = Fn3621(m, j, 2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	switch E + 1 {
	case 0, 1, 2, 3, 4, 5, 6, 27, 28, 42, 43, 44, 45, 46, 80, 81, 82:
		goto l
	default:
	}
	if 1114111 < uint32(b) {
		goto b
	}
	if uint32(E-21) <= 4 {
		goto m
	}
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(o)
	ah = 25540280
	ai = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = o
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(b)
	I = 8
	aj = int32(uint32(b) >> (uint(I) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(aj)
	ak = int32(uint32(b) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	al = *(*int32)(unsafe.Add(a, _consts[39]))
	am = *(*int32)(unsafe.Add(a, _consts[40]))
	f = Fn3936(m, c+I, 4, 22730904, k, al, am, c+12)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 25540280
	ap = *(*int32)(unsafe.Add(a, _consts[38]))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = ap + aq
	*(*int32)(unsafe.Add(a, _consts[38])) = J
	if J == 0 {
		i = f
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if K&64 != 0 {
		i = 0
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	L = ar - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		i = 0
		goto e
	}
	if K&128 != 0 {
		goto n
	}
	Fn9443(m, f)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
o:
	i = 0
e:
	*(*int32)(unsafe.Add(a, _consts[38])) = ai
	if i == 0 {
		goto b
	}
	g = i
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	aA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aA&64 != 0 {
		goto p
	}
	N = 262
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	goto g
r:
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	j = W
	goto c
h:
	s = 1
	Fn9529(m, s, 2)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		A = s
		B = h
		C = h
		D = h
		goto k
	}
a:
	return
f:
	if r == 1 {
		j = h
		goto c
	}
	n = l0 - -64
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if u == 6 {
		goto r
	}
	if u == 1 {
		j = h
		goto c
	}
	v = 2
	w = Fn9547(m, n, v)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if w != 0 {
		j = w
		goto c
	}
	x = n
	y = v
	z = 5
	goto j
i:
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	goto f
s:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 4
	p = 63
	q = 128
	aw = b&p | q
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(aw)
	ax = int32(uint32(b)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ax)
	ay = int32(uint32(b)>>6)&p | q
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(ay)
	az = int32(uint32(b)>>12)&p | q
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(az)
	g = d
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
l:
	at = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	Fn11882(m, 8763646, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
m:
	if b&2095104 == 55296 {
		goto b
	}
	if uint32(b) <= 127 {
		goto t
	}
	if uint32(b) <= 2047 {
		goto u
	}
	d = Fn9464(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	if 65535 < uint32(b) {
		goto s
	}
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 3
	G = 63
	H = 128
	ae = b&G | H
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(ae)
	af = int32(uint32(b)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(af)
	ag = int32(uint32(b)>>6)&G | H
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ag)
	g = d
	goto d
t:
	F = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[41])))
	if F == 0 {
		goto b
	}
	g = F
	goto d
u:
	e = Fn9464(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(Z)
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	aa = b&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aa)
	ab = int32(uint32(b)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ab)
	g = e
	goto d
n:
	Fn28045(m, f)
	a = m.M
	goto o
p:
	N = 6
	goto q
}
func Fn3735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, l, n, D, E, F, G, H, I, v, al, am, J, K, w, x int32
	var y, L, d, e, h, b, N, an, o, p, O, ao, q, r, P, Q int32
	var R, S, T, U, z, ap, aq, V, W, A, ar, s, t, X, Y, Z int32
	var aa, ab, ac, B, as, at, ad, ae, C, af, c, ag, ah, ai, u, aj int32
	var f, g, ak, i, j int32
	k = l1 << 1
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l-n) < uint32(k) {
		goto j
	}
	w = n
	x = l
k:
	if l1 == 0 {
		i = w
		j = x
		goto d
	}
	y = l0
	L = l1
	d = w
	e = k - 2
	h = x
l:
	b = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(b) <= 1119 {
		goto m
	}
	if uint32(b+-8192) <= 4351 {
		o = b<<1 + 22072672
		goto f
	}
	if uint32(b-19968) <= 20991 {
		o = b<<1 + 22057824
		goto f
	}
	N = *(*int32)(unsafe.Add(a, _consts[42]))
	if uint32(b) < uint32(N) {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, _consts[43]))
	if uint32(an) <= uint32(b) {
		goto g
	}
	o = (b-N)<<1 + 22139744
f:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if p != 0 {
		goto n
	}
g:
	if b <= 65292 {
		goto o
	}
	switch b - 65504 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
	if b == 65293 {
		goto s
	}
	if b != 65340 {
		goto e
	}
	c = 8512
a:
	ah = c
	ai = 129
	u = c & 127
t:
	if ah&256 != 0 {
		goto u
	}
	aj = u + 126
v:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ai)
	f = d + 2
	g = h
b:
	ak = L - 1
	if ak != 0 {
		y = y + 4
		L = ak
		d = f
		e = e - 2
		h = g
		goto l
	}
	i = f
	j = g
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	return
j:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	E = 1
	F = l - D - 16
	G = int32(uint32(F) >> (uint(E) % 32))
	if uint32(k) < uint32(G) {
		goto w
	}
	H = k
x:
	I = H + F
	v = Fn9507(m, D, E, I, 17)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	if v == 0 {
		i = n
		j = l
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = v
	J = 16
	K = v + J
	w = K + (n - am) - J
	x = I + K
	goto k
w:
	H = G
	goto x
c:
	return
y:
	if uint32(C) < 24320 {
		goto z
	}
	ag = 177
A:
	ah = A
	ai = int32(uint32(int32(uint32(C)>>8)+511)>>1) + ag
	u = A & 255
	goto t
s:
	c = 8541
	goto a
h:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(af)
	f = d + 1
	g = h
	goto b
B:
	C = p & 65535
	if 255 < uint32(C) {
		goto y
	}
	af = p
	goto h
i:
	c = 8497
	goto a
n:
	A = p & 65535
	if uint32(A) < 32896 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	Fn3937(m, b, 2748, l2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e) <= uint32(s-t) {
		f = t
		g = s
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	Y = 1
	Z = s - X - 16
	aa = int32(uint32(Z) >> (uint(Y) % 32))
	if uint32(e) < uint32(aa) {
		goto C
	}
	ab = e
D:
	ac = ab + Z
	B = Fn9507(m, X, Y, ac, 17)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	if B == 0 {
		i = t
		j = s
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = B
	ad = 16
	ae = B + ad
	f = ae + (t - at) - ad
	g = ae + ac
	goto b
m:
	o = b<<1 + 22086816
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	Fn3937(m, b, 2748, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e) <= uint32(q-r) {
		f = r
		g = q
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	Q = 1
	R = q - P - 16
	S = int32(uint32(R) >> (uint(Q) % 32))
	if uint32(e) < uint32(S) {
		goto E
	}
	T = e
F:
	U = T + R
	z = Fn9507(m, P, Q, U, 17)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	if z == 0 {
		i = r
		j = q
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = z
	V = 16
	W = z + V
	f = W + (r - aq) - V
	g = W + U
	goto b
G:
	O = 0
	if b == O {
		af = O
		goto h
	}
	goto e
o:
	if b <= 8253 {
		goto H
	}
	if b == 8254 {
		goto i
	}
	if b != 8741 {
		goto e
	}
	c = 8514
	goto a
H:
	switch b - 165 {
	case 0:
		c = 8559
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto e
	case 10:
		goto i
	default:
		goto G
	}
r:
	c = 8780
	goto a
q:
	c = 8562
	goto a
p:
	c = 8561
	goto a
E:
	T = S
	goto F
C:
	ab = aa
	goto D
z:
	ag = 113
	goto A
u:
	aj = u - base.B2i32(uint32(u) < 96) + 32
	goto v
}
func Fn3775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.M
	var q, x, r, s, k, l, f, t, n, c, d, y, z, A, B, C int32
	var F, i, h, j, u, v, G, D, H, g, E, b, a, o, w, p int32
	q = *(*int32)(unsafe.Add(e, uint32(l0)))
	x = *(*int32)(unsafe.Add(e, uint32(l1)))
	r = q + x
	if x == 0 {
		goto e
	}
	if l3 == 0 {
		goto e
	}
	s = l2
	k = q
j:
	l = k + 1
	f = int32(*(*uint8)(unsafe.Add(e, uint32(k))))
	t = base.I32_extend8_s(f)
	if 0 <= t {
		goto k
	}
	n = -1
	if f == 128 {
		b = n
		a = l
		goto a
	}
	if f == 255 {
		b = n
		a = l
		goto a
	}
	if uint32(r) <= uint32(l) {
		b = n
		a = l
		goto a
	}
	c = k + 2
	d = int32(*(*uint8)(unsafe.Add(e, uint32(k)+1)))
	y = d + 95
	z = 255
	A = d + -64
	if base.B2i32(93 < uint32(y&z))&base.B2i32(63 <= uint32(A&z)) != 0 {
		b = n
		a = c
		goto a
	}
	if uint32(d) < 127 {
		goto l
	}
	B = -98
m:
	C = f*157 + d + B - 25277
	if uint32(C) <= 13972 {
		goto n
	}
	i = 0
o:
	if 167 <= uint32((t+6)&255) {
		goto p
	}
q:
	if uint32(y&255) < 222 {
		goto f
	}
	switch f - 161 {
	case 0:
		goto g
	case 1:
		goto h
	default:
		g = i
	}
b:
	if g != 0 {
		goto r
	}
	E = -1
s:
	b = E
	a = c
a:
	*(*int32)(unsafe.Add(e, uint32(s))) = b
	o = s + 4
	if uint32(r) <= uint32(a) {
		w = o
		p = a
		goto i
	}
	if uint32(o) < uint32(l2+l3<<2) {
		s = o
		k = a
		goto j
	}
	w = o
	p = a
i:
	*(*int32)(unsafe.Add(e, uint32(l0))) = p
	*(*int32)(unsafe.Add(e, uint32(l1))) = r - p
	return (w - l2) >> 2
e:
	w = l2
	p = q
	goto i
k:
	b = f
	a = l
	goto a
l:
	B = -64
	goto m
n:
	F = int32(*(*uint16)(unsafe.Add(e, uint32(C<<1)+uint32(_consts[44]))))
	i = F
	goto o
t:
	H = int32(*(*uint16)(unsafe.Add(e, uint32(u)+uint32(_consts[45]))))
	g = H + (h - v)
	goto b
h:
	switch A {
	case 0:
		b = 65340
		a = c
		goto a
	case 1:
		goto u
	case 2:
		goto v
	case 3, 4, 5:
		g = i
		goto b
	case 6:
		goto w
	case 7:
		goto x
	default:
	}
	switch d - 204 {
	case 0:
		goto y
	default:
		g = i
		goto b
	case 2:
		goto z
	}
g:
	switch d - 194 {
	case 0:
		goto A
	case 1:
		goto B
	case 2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59:
		g = i
		goto b
	case 3:
		goto C
	case 33:
		goto D
	case 48:
		goto E
	case 49:
		goto F
	case 60:
		goto G
	default:
	}
	switch d - 69 {
	case 0:
		b = 8231
		a = c
		goto a
	default:
		g = i
		goto b
	case 9:
		goto H
	case 21:
		goto I
	}
f:
	h = f<<8 | d
	if 64064 <= uint32(h) {
		goto J
	}
	if 36416 <= uint32(h) {
		goto K
	}
	if uint32(h-36351) < 4294964033 {
		goto d
	}
	j = 2
c:
	u = j << 3
	v = int32(*(*uint16)(unsafe.Add(e, uint32(u)+uint32(_consts[46]))))
	if v&255 != 64 {
		goto t
	}
	G = int32(*(*uint16)(unsafe.Add(e, uint32(u)+uint32(_consts[45]))))
	if 160 < uint32(d) {
		goto L
	}
	D = -64
M:
	g = G + (D + d + (f-int32(uint32(v)>>8))*157)
	goto b
N:
	switch f - 161 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	if f != 198 {
		g = i
		goto b
	}
	if uint32(d) < 161 {
		g = i
		goto b
	}
	goto f
p:
	if 1 < uint32((t+57)&255) {
		goto N
	}
	goto q
d:
	j = 5
	goto c
J:
	if 65278 < uint32(h) {
		goto d
	}
	j = 0
	goto c
O:
	if uint32(h) < 50849 {
		goto d
	}
	if uint32(h) < 50943 {
		j = 3
		goto c
	}
	if uint32(h-51455) <= 4294966848 {
		goto d
	}
	j = 4
	goto c
K:
	if 41214 < uint32(h) {
		goto O
	}
	j = 1
	goto c
L:
	D = -98
	goto M
G:
	b = 65295
	a = c
	goto a
F:
	b = 8857
	a = c
	goto a
E:
	b = 8853
	a = c
	goto a
D:
	b = 65374
	a = c
	goto a
C:
	b = 717
	a = c
	goto a
B:
	b = 65507
	a = c
	goto a
A:
	b = 175
	a = c
	goto a
I:
	b = 9588
	a = c
	goto a
H:
	b = 65105
	a = c
	goto a
z:
	b = 21317
	a = c
	goto a
y:
	b = 21313
	a = c
	goto a
x:
	b = 65505
	a = c
	goto a
w:
	b = 65504
	a = c
	goto a
v:
	b = 65128
	a = c
	goto a
u:
	b = 8725
	a = c
	goto a
r:
	E = g
	goto s
}
func Fn3808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, R, j, k, c, b, f, S, g, T, U, u, V, W, X, d int32
	var aw, Y, ax, Z, G, v, l, w, aa, ab, H, ac, ad, ae, af, ag int32
	var ah, x, y, ai, I, n, J, o, aj, K, ak, al, z, A, am, an int32
	var ay, ao, az, ap, aA, B, aq, e, ar, p, as, L, N, aB, q, O int32
	var C, D, P, Q, E, r, at, au, av, aC, aD, h, i, F, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = t + R
	if R == 0 {
		goto l
	}
	if l3 == 0 {
		goto m
	}
	k = l2 + l3<<2
	c = t
	b = l2
n:
	f = c + 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if S == 38 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = S
p:
	h = b + 4
	i = f
b:
	if uint32(j) <= uint32(i) {
		F = h
		s = i
		goto c
	}
	if uint32(h) < uint32(k) {
		c = i
		b = h
		goto n
	}
	F = h
	s = i
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	*(*int32)(unsafe.Add(a, uint32(l1))) = j - s
	return (F - l2) >> 2
l:
	F = l2
	s = t
	goto c
m:
	F = l2
	s = t
	goto c
f:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if aC != 59 {
		h = E
		i = r
		goto b
	}
	if at == 0 {
		h = E
		i = r
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*int32)(unsafe.Add(a, uint32(E))) = aD
	h = av + 8
	i = r + 1
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	ar = c + e
	p = b + 4
	as = base.B2i32(uint32(p) < uint32(k))
	if e < 2 {
		goto q
	}
	if uint32(k) <= uint32(p) {
		goto r
	}
	L = p
	N = f
s:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*int32)(unsafe.Add(a, uint32(L))) = aB
	q = L + 4
	O = N + 1
	if uint32(ar) <= uint32(O) {
		goto t
	}
	if uint32(q) < uint32(k) {
		L = q
		N = O
		goto s
	}
t:
	C = q
	D = O
	P = base.B2i32(uint32(q) < uint32(k))
	Q = q - 4
g:
	if W == 0 {
		h = C
		i = D
		goto b
	}
	E = C
	r = D
	at = P
	au = ar
	av = Q
	goto f
h:
	h = b + 4
	i = T + 2
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	goto h
d:
	if 1114111 < uint32(B) {
		e = d
		goto a
	}
	aq = B
	goto i
o:
	if !(uint32(f) < uint32(j)) {
		*(*int32)(unsafe.Add(a, uint32(b))) = 38
		goto p
	}
	g = 0
u:
	T = g + c
	U = T + 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if uint32((u-58)&255) < 246 {
		goto v
	}
	V = 0
w:
	W = base.B2i32(u != 35) & V
	if W == 0 {
		goto x
	}
	d = g + 1
	if u != 59 {
		e = d
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aw != 35 {
		goto j
	}
	if j-f < 2 {
		goto j
	}
	Y = c + d
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ax|32 == 120 {
		goto y
	}
	if g == 1 {
		goto z
	}
	ab = 0
	if uint32(d) < 3 {
		B = ab
		goto d
	}
	H = c + 2
	ac = ab
A:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if 10 <= uint32((ad-48)&255) {
		e = d
		goto a
	}
	ae = ac*10 + ad - 48
	af = H + 1
	if uint32(af) < uint32(Y) {
		H = af
		ac = ae
		goto A
	}
	B = ae
	goto d
v:
	V = base.B2i32(uint32((u&223-91)&255) < 230)
	goto w
x:
	X = g + 1
	if j-1-c != X {
		g = X
		goto u
	}
	e = j - c
	goto a
j:
	if uint32(d) <= 1 {
		goto B
	}
	ah = *(*int32)(unsafe.Add(a, _consts[47]))
	if ah == 0 {
		e = d
		goto a
	}
	x = 22054452
	y = ah
C:
	if g == 0 {
		goto D
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ai == 0 {
		goto E
	}
	I = c + 2
	n = y
	J = g - 1
	o = ai
F:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if o != aj {
		z = n
		A = o
		goto e
	}
	if aj == 0 {
		z = n
		A = o
		goto e
	}
	if J == 0 {
		z = n
		A = o
		goto e
	}
	K = 1
	ak = n + K
	al = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if al != 0 {
		I = I + K
		n = ak
		J = J - K
		o = al
		goto F
	}
	z = ak
	A = 0
e:
	am = z
	an = A
G:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	ao = an - ay
H:
	if ao == 0 {
		goto I
	}
J:
	ap = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if ap != 0 {
		x = x + 8
		y = ap
		goto C
	}
	e = d
	goto a
y:
	if g == 2 {
		goto K
	}
	Z = 0
	if uint32(d) < 4 {
		aq = Z
		goto i
	}
	G = c + 3
	v = Z
L:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if uint32((l-48)&255) <= 9 {
		goto M
	}
	if uint32((l-65)&255) <= 5 {
		w = v<<4 + l - 55
		goto k
	}
	if 5 < uint32((l-97)&255) {
		e = d
		goto a
	}
	w = v<<4 + l - 87
k:
	aa = G + 1
	if uint32(aa) < uint32(Y) {
		G = aa
		v = w
		goto L
	}
	B = w
	goto d
K:
	e = 3
	goto a
M:
	w = l + v<<4 - 48
	goto k
z:
	e = 2
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b))) = 38
	ag = b + 4
	E = ag
	r = f
	at = base.B2i32(uint32(ag) < uint32(k))
	au = U
	av = b
	goto f
N:
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	goto h
D:
	ao = 0
	goto H
E:
	am = y
	an = 0
	goto G
I:
	az = Fn28022(m, y)
	a = m.M
	if az == g {
		goto N
	}
	goto J
q:
	C = p
	D = f
	P = as
	Q = b
	goto g
r:
	C = p
	D = f
	P = as
	Q = b
	goto g
}
func Fn3809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aJ, f, g, h, Q, R, S, T, U, V, A, aK, aL, W, X, Y int32
	var Z, B, n, i, b, j, aM, c, aa, aN, o, ab, aO, p, aP, C int32
	var ac, ad, ae, af, ag, ah, D, aQ, aR, ai, aj, E, ak, al, F, am int32
	var G, an, ao, ap, H, aS, I, aq, ar, as, at, au, av, J, aT, aU int32
	var aw, ax, d, ay, aV, q, r, K, az, aW, e, aA, s, aB, aX, t int32
	var aC, aD, u, L, v, w, x, aY, aE, aZ, aF, a0, aG, a1, N, aH int32
	var O, P, a2, y, z, aI, k, l int32
	aJ = m.G0
	f = aJ - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(g-h) < uint32(l1) {
		goto f
	}
	if l1 == 0 {
		k = h
		l = g
		goto a
	}
	Y = h
	Z = g
g:
	B = l0
	n = l1
	i = Y
	b = Z
h:
	j = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(j) <= 127 {
		goto i
	}
	aM = 38
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aM)
	c = i + 1
	aa = *(*int32)(unsafe.Add(a, _consts[47]))
	if aa == 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, _consts[48]))
	if aN != j {
		goto j
	}
	p = aa
k:
	aP = Fn28022(m, p)
	a = m.M
	C = aP + n
	if uint32(b-c) < uint32(C) {
		goto l
	}
	E = c
	ak = b
m:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if al != 0 {
		goto n
	}
	H = E
o:
	aS = 59
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(aS)
	y = ak
	z = H + 1
d:
	aI = n - 1
	if aI != 0 {
		B = B + 4
		n = aI
		i = z
		b = y
		goto h
	}
	k = z
	l = y
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	m.G0 = f + 16
	return
f:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	R = 1
	S = g - Q - 16
	T = int32(uint32(S) >> (uint(R) % 32))
	if uint32(l1) < uint32(T) {
		goto p
	}
	U = l1
q:
	V = U + S
	A = Fn9507(m, Q, R, V, 17)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if A == 0 {
		k = h
		l = g
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = A
	W = 16
	X = A + W
	Y = X + (h - aL) - W
	Z = V + X
	goto g
p:
	U = T
	goto q
b:
	return
i:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(j)
	y = b
	z = i + 1
	goto d
c:
	I = n + 11
	if uint32(b-c) < uint32(I) {
		goto r
	}
	d = c
	ay = b
s:
	aV = 35
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aV)
	q = 0
	r = j
t:
	K = 10
	az = base.I32_div_u_s(r, K)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(r-az*K)+uint32(_consts[49]))))
	*(*uint8)(unsafe.Add(a, uint32(f+15+q))) = uint8(aW)
	e = q - 1
	if base.B2i32(uint32(r) < uint32(K)) == 0 {
		q = e
		r = az
		goto t
	}
	aA = d + 1
	if 12 < e+13 {
		O = d
		P = aA
		goto e
	}
	if (0-e)&3 != 0 {
		goto u
	}
	aD = d
	u = aA
	L = e + 12
v:
	if uint32(e^-1) < 3 {
		O = aD
		P = u
		goto e
	}
	v = 0
w:
	w = v + u
	x = v + (f + 4 + L)
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(aY)
	aE = 1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(x+aE))))
	*(*uint8)(unsafe.Add(a, uint32(w+aE))) = uint8(aZ)
	aF = 2
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(x+aF))))
	*(*uint8)(unsafe.Add(a, uint32(w+aF))) = uint8(a0)
	aG = 3
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(x+aG))))
	*(*uint8)(unsafe.Add(a, uint32(w+aG))) = uint8(a1)
	N = v + 4
	if 12-L != N {
		v = N
		goto w
	}
	aH = N + u
	O = aH - 1
	P = aH
e:
	a2 = 59
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(a2)
	y = ay
	z = O + 2
	goto d
j:
	o = 22054460
x:
	ab = *(*int32)(unsafe.Add(a, uint32(o-4)))
	if ab == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if j != aO {
		o = o + 8
		goto x
	}
	p = ab
	goto k
l:
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ad = 1
	ae = b - ac - 16
	af = int32(uint32(ae) >> (uint(ad) % 32))
	if uint32(C) < uint32(af) {
		goto y
	}
	ag = C
z:
	ah = ag + ae
	D = Fn9507(m, ac, ad, ah, 17)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if D == 0 {
		k = c
		l = b
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = D
	ai = 16
	aj = D + ai
	E = aj + (c - aR) - ai
	ak = ah + aj
	goto m
y:
	ag = af
	goto z
n:
	F = p + 1
	am = al
	G = E
A:
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(am)
	an = 1
	ao = G + an
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ap != 0 {
		F = F + an
		am = ap
		G = ao
		goto A
	}
	H = ao
	goto o
r:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ar = 1
	as = b - aq - 16
	at = int32(uint32(as) >> (uint(ar) % 32))
	if uint32(I) < uint32(at) {
		goto B
	}
	au = I
C:
	av = au + as
	J = Fn9507(m, aq, ar, av, 17)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if J == 0 {
		k = c
		l = b
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = J
	aw = 16
	ax = J + aw
	d = ax + (c - aU) - aw
	ay = ax + av
	goto s
B:
	au = at
	goto C
u:
	s = 0
D:
	aB = 1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(s+(e+(f+16))))))
	*(*uint8)(unsafe.Add(a, uint32(s+d+aB))) = uint8(aX)
	t = s + aB
	if (q^1)&3 != t {
		s = t
		goto D
	}
	aC = t + d
	aD = aC
	u = aC + 1
	L = e + t + 12
	goto v
}
func Fn4161(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ak, al, d, am, an, ao, l, ap, p, q, aq, r, s, t, F, G int32
	var H, u, I, v, J, ar, j, as, f, c, K, at, au, av, aw, L int32
	var ax, ay, az, b, w, aA, aB, aC, n, aD, o, aE, aF, g, aG, N int32
	var x, O, aH, aI, aJ, y, P, aK, aL, aM, aN, Q, z, R, aO, S int32
	var aP, aQ, T, aR, aS, U, h, aT, A, V, aU, aV, W, aW, aX, X int32
	var B, e, aY, i, aZ, a0, a1, a2, a3, a4, a5, Y, C, a6, a7, Z int32
	var a8, a9, aa, ba, bb, bc, bd, be, D, bf, bg, bh, bi, ab, ac, ad int32
	var ae, af, bj, bk, bl, bm, bn, bo, bp, ag, bq, E, ah, ai int32
	var br, bs, bt, bu, k, aj int64
	var bv float64
	_ = aL
	ak = 0
	al = m.G0
	d = al - 16
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(ak)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 11
	an = Fn9565(m, am, 8990912, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != -1 {
		goto m
	}
n:
	m.G0 = d + 16
	return
a:
	return
m:
	l = *(*int32)(unsafe.Add(a, _consts[50]))
	if l == 0 {
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ap == 0 {
		goto b
	}
	p = Fn28022(m, l)
	a = m.M
	q = *(*int32)(unsafe.Add(a, _consts[51]))
	if q == 0 {
		goto f
	}
	aq = Fn28022(m, q)
	a = m.M
	if uint32(aq) < uint32(p) {
		goto f
	}
	r = 0
	if p == r {
		v = r
		goto g
	}
	s = q
	t = l
	F = p
o:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if G == H {
		goto p
	}
	v = G - H
g:
	if v == 0 {
		goto b
	}
f:
	J = 2
	Fn11872(m, J, 8776255, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	ai = J
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ai
	goto n
b:
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	f = m.G0
	c = f + -64
	m.G0 = c
	K = -1
	at = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if at != 1 {
		E = K
		goto h
	}
	au = Fn4250(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		E = K
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, _consts[53]))
	L = m.T0[aw].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if L == 0 {
		goto r
	}
	b = L
	w = -1
s:
	aA = *(*int32)(unsafe.Add(a, _consts[54]))
	if aA != 0 {
		goto t
	}
u:
	aN = *(*int32)(unsafe.Add(a, _consts[55]))
	Q = aN + 24
	z = 0
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if R == z {
		goto v
	}
	S = R
w:
	aP = *(*int32)(unsafe.Add(a, uint32(Q)))
	aQ = *(*int32)(unsafe.Add(a, _consts[56]))
	T = aQ ^ S
	aR = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aS = base.I32_rem_u_s(T, aR)
	U = *(*int32)(unsafe.Add(a, uint32(aP+aS<<2)))
	if U == 0 {
		B = z
		goto c
	}
	h = U
x:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if aT != T {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b != A {
		goto y
	}
z:
	W = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if aW != 1 {
		B = W
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(W)+12))
	e = aX
A:
	if e == 0 {
		D = w
		goto i
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+264)))
	if aY != 0 {
		D = w
		goto i
	}
	i = f + -40
	k = 0
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(i))) = k
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aZ&64 == 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b
	if as != 0 {
		goto j
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if a1&1 == 0 {
		goto j
	}
	a2 = Fn4246(m, e, f+-40)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != -1 {
		goto D
	}
j:
	Fn4234(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+264)))
	if a5 != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+256)) = 0
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+264)) = uint8(Y)
	C = *(*int32)(unsafe.Add(a, _consts[58]))
	a6 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+308))
	Z = a6 + a7
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = Z
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if a8 != Y {
		goto e
	}
	bv = *(*float64)(unsafe.Add(a, _consts[59]))
	a9 = *(*int32)(unsafe.Add(a, _consts[60]))
	if base.F64_le(bv, base.F64_div(base.F64_convert_i32_u(Z), base.F64_convert_i32_s(a9))) == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, _consts[55]))
	ba = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	bb = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	Fn4242(m, base.B2i32(ba == bb))
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
e:
	Fn4233(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
D:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	Fn11770(m, f+-40)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	D = -1
i:
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if bf != 0 {
		goto k
	}
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aj
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f + -40
	bg = *(*int32)(unsafe.Add(a, _consts[62]))
	bh = Fn12031(m, bg, 8, f+-48)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != -1 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, _consts[63]))
	ac = *(*int32)(unsafe.Add(a, _consts[64]))
	if ac == 0 {
		goto E
	}
	ae = ac
F:
	if uint32(ab) <= 76 {
		goto G
	}
	af = 0
H:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[65]))))
	bk = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	bl = Fn27883(m, bj+24459168, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	bm = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bm
	Fn4144(m, 4, 9243409, c)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
k:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bo&64 != 0 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = bp - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		goto l
	}
	Fn9443(m, b)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
l:
	E = D ^ -1
h:
	m.G0 = c - -64
	if E != 0 {
		goto I
	}
	ah = 3
J:
	ai = ah
	goto q
p:
	u = 1
	I = F - u
	if I != 0 {
		s = s + u
		t = t + u
		F = I
		goto o
	}
	v = r
	goto g
r:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ay&64 == 0 {
		goto K
	}
L:
	b = j
	w = 0
	goto s
K:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = az + 1
	goto L
t:
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if aB == 0 {
		goto M
	}
N:
	goto u
M:
	aC = *(*int32)(unsafe.Add(a, _consts[54]))
	n = Fn28022(m, aC)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = Fn9490(m, n+aD+38)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if n != 0 {
		goto O
	}
P:
	g = n + o
	aG = 47
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aG)
	br = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(g)+1)) = br
	bs = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(g)+9)) = bs
	bt = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(g)+17)) = bt
	bu = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(g)+25)) = bu
	N = g + 33
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x != 0 {
		goto Q
	}
R:
	O = N + x
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	*(*uint8)(unsafe.Add(a, uint32(O)+4)) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(O))) = aI
	aJ = m.G0
	y = aJ - 16
	m.G0 = y
	P = Fn27799(m, o, y+12, 25711556, 25711560, 1)
	a = m.M
	if P == -1 {
		goto S
	}
	aK = *(*int32)(unsafe.Add(a, _consts[73]))
	aL = Fn27795(m, P, aK)
	a = m.M
T:
	m.G0 = y + 16
	Fn9443(m, o)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto N
O:
	aF = *(*int32)(unsafe.Add(a, _consts[54]))
	base.MemoryCopy(m, o, aF, n)
	goto P
Q:
	base.MemoryCopy(m, N, b+16, x)
	goto R
S:
	*(*int32)(unsafe.Add(a, _consts[63])) = 44
	goto T
v:
	aO = Fn11774(m, b)
	a = m.M
	S = aO
	goto w
c:
	e = B
	goto A
U:
	B = z
	goto c
d:
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if X != 0 {
		h = X
		goto x
	}
	goto U
y:
	V = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if V != aU {
		goto d
	}
	aV = Fn28009(m, A+16, b+16, V)
	a = m.M
	if aV != 0 {
		goto d
	}
	goto z
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0 + 1
	goto C
E:
	ad = 25711880
	*(*int32)(unsafe.Add(a, _consts[64])) = ad
	ae = ad
	goto F
G:
	af = ab
	goto H
I:
	ah = 2
	goto J
}
func Fn4512(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, K, b, r, L, f, N, h, O, P, s, Q, R, e, t, S int32
	var T, i, u, v, U, w, V, W, j, x, y, X, k, Y, Z, aa int32
	var ab, ac, ad, z, A, ae, af, ag, ah, l, c, ai, aj, ak, al, am int32
	var an, ao, ap, B, aq, C, D, n, ar, o, as, at, E, au, F, G int32
	var p, av, q, aw, ax, ay, az, aA, aB, H int32
	var d, I, aC, aD, J int64
	g = 0
	d = 0
	K = m.G0
	b = K - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if uint32(r-5) <= 4294967293 {
		goto e
	}
	h = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 6 {
		goto f
	}
	s = Fn9547(m, h, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if s != 0 {
		e = s
		goto d
	}
	Fn9530(m, 9, 1, 0, 4, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	Fn9628(m, b+40)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn9628(m, b+16)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	H = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	m.G0 = b + 160
	return
e:
	Fn9529(m, 3, 4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = 0
	Fn9530(m, 1, f, f, f, f)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto b
	}
a:
	return
d:
	t = l0 - -64
	S = Fn9633(m, t, b+112, b+40, b+8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto h
	}
	w = l0 + 80
	V = Fn9633(m, w, b - -64, b+16, b+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto i
	}
	if r == 3 {
		goto c
	}
	k = l0 + 96
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if Y == 4 {
		goto j
	}
	aa = Fn9553(m, k, b+12, 4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9530(m, 9, 4, ac, 0, k)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
f:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	e = P
	goto d
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i != 0 {
		goto k
	}
	u = 9
l:
	if i != 0 {
		goto m
	}
	v = 12
n:
	Fn9530(m, u, 2, i, v, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
k:
	u = 2
	goto l
m:
	v = 0
	goto n
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j != 0 {
		goto o
	}
	x = 9
p:
	if j != 0 {
		goto q
	}
	y = 12
r:
	Fn9530(m, x, 3, j, y, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
o:
	x = 2
	goto p
q:
	y = 0
	goto r
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z-8)))
	ae = *(*int32)(unsafe.Add(a, uint32(A)+60))
	if ae == 0 {
		goto s
	}
	l = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = Fn9498(m, 1, 72)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = Fn20162(m, aj, e+16, ak, 1, c, 0, 3414, 3415)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto t
	}
	Fn9443(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
j:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	goto c
s:
	af = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 16
	Fn11878(m, 0, 8895041, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
t:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if an&64 == 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	I = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = I
	aC = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aC
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ap
	if base.I32_wrap_i64(I) == 25639048 {
		goto w
	}
x:
	n = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if n != 0 {
		goto y
	}
z:
	o = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if o != 0 {
		goto A
	}
B:
	at = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = at
	aD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = aD
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = J
	if base.I32_wrap_i64(J) == 25639048 {
		goto C
	}
D:
	p = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if p != 0 {
		goto E
	}
F:
	q = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if q != 0 {
		goto G
	}
H:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	H = 3
	goto g
u:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ao + 1
	goto v
w:
	B = Fn9474(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	C = c + 32
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	base.MemoryCopy(m, B, D, int32(156))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	goto x
y:
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ar + 1
	goto z
A:
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = as + 1
	goto B
C:
	E = Fn9474(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	F = c + 52
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	base.MemoryCopy(m, E, G, int32(156))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	goto D
E:
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = av + 1
	goto F
G:
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aw + 1
	goto H
}
func Fn4679(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, b, z, X, g, Y, h, d, Z, aa, i, ab, A, ac, q, r int32
	var B, C, D, j, E, k, F, ad, s, ae, af, ag, l, ah, G, ai int32
	var aj, H, n, ak, al, am, o, t, an, ao, u, ap, aq, ar, as, I int32
	var at, au, av, aw, ax, ay, c, J, az, aA, aB, K, aC, p, L, aD int32
	var aE, N, O, v, aF, aG, aH, P, aI, aJ, aK, aL, e, aM, aN, Q int32
	var aO, R, w, aP, aQ, x, f, aR, aS, S, aT, T, aU, aV, aW, aX int32
	var aY, y, aZ, a0, a1, U, a2, V int32
	_ = aX
	W = m.G0
	b = W - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 512
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(z-5) <= 4294967293 {
		goto k
	}
	h = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[74]))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z == 8 {
		goto l
	}
	s = d
m:
	if s == 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Fn9530(m, 3, 1, af+16, 0, h)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
k:
	Fn9529(m, 3, 4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = 0
	Fn9530(m, 1, g, g, g, g)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		goto b
	}
a:
	return
c:
	l = l0 - -64
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ah != 6 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if H != 0 {
		n = H
		goto g
	}
	o = 0
p:
	t = l0 + 80
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if an != 7 {
		goto q
	}
	if z == 3 {
		goto d
	}
	u = l0 + 96
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ap == 4 {
		goto r
	}
	ar = Fn9553(m, u, b+12, 4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto d
	}
	I = 0
	Fn9530(m, 9, 4, I, I, u)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
l:
	if d == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if i == d {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ab&1 != 0 {
		goto s
	}
	D = i
t:
	j = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(j == d)
	if j == d {
		k = E
		goto e
	}
	if j != 0 {
		D = j
		goto t
	}
	k = E
e:
	F = k
u:
	if F != 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, _consts[74]))
	s = ad
	goto m
s:
	A = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if A == 0 {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)+288))
	q = ac
	r = A - 1
w:
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	C = base.B2i32(B == d)
	if B == d {
		k = C
		goto e
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto w
	}
	k = C
	goto e
v:
	F = 0
	goto u
n:
	Fn9530(m, 9, 1, 0, 18, h)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
g:
	ak = *(*int32)(unsafe.Add(a, uint32(n)+12))
	al = Fn28022(m, n+16)
	a = m.M
	if ak == al {
		o = n
		goto p
	}
	Fn9530(m, 9, 2, 0, 16, l)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
o:
	G = Fn9547(m, l, 2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if G != 0 {
		n = G
		goto g
	}
	Fn9530(m, 9, 2, 0, 16, l)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
q:
	Fn9530(m, 9, 3, 0, 6, t)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
d:
	au = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if au == 0 {
		goto x
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aw&-7951 != 0 {
		goto y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	c = *(*int32)(unsafe.Add(a, uint32(ay-16)))
	if c == 0 {
		goto z
	}
	aA = Fn4675(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto A
	}
B:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p&512 != 0 {
		goto C
	}
	a0 = Fn4676(m, c, o, t, p, b+8)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == -1 {
		goto D
	}
	if p&2048 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
r:
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq
	goto d
x:
	Fn9543(m, 2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
y:
	Fn9538(m, 4, 9096381, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
z:
	J = 0
	Fn11878(m, J, 8916859, J)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
A:
	K = 0
	Fn8929(m, K, 8, 8654617, K)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto B
C:
	L = p & -513
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	aD = Fn4676(m, c, o, t, L|2048, b+8)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == -1 {
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = N + 16
	v = Fn27164(m, c, O)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if aG&2 == 0 {
		e = v
		goto h
	}
	if c == 0 {
		goto G
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+256))
	P = aH
H:
	if P == 0 {
		e = v
		goto h
	}
	Fn27143(m, v)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn27129(m, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn27164(m, c, O)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	e = aK
h:
	Fn9443(m, N)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if e != 0 {
		goto I
	}
	if c == 0 {
		goto J
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+256))
	R = aO
K:
	w = R
L:
	if 7 < uint32(w) {
		goto i
	}
	if int32(1)<<(uint(w)%32)&225 == 0 {
		goto i
	}
	if c == 0 {
		goto M
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+732))
	if aP == 0 {
		goto N
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+724))
	x = aQ
j:
	f = Fn4572(m, x)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 16
	Fn8929(m, 0, 2, 8576053, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if S&64 != 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	T = aT - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto f
	}
	if S&128 != 0 {
		goto O
	}
	Fn9443(m, f)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
f:
	Fn27143(m, e)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
G:
	P = 1
	goto H
i:
	if e != 0 {
		goto P
	}
	Fn27143(m, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
I:
	if e == 0 {
		goto Q
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	Q = aN
R:
	w = Q
	goto L
Q:
	Q = 7
	goto R
J:
	R = 1
	goto K
M:
	x = 9328803
	goto j
N:
	x = 9303208
	goto j
O:
	Fn28045(m, f)
	a = m.M
	goto f
P:
	aW = *(*int32)(unsafe.Add(a, _consts[76]))
	aX = Fn9574(m, l1, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(y-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(y-12))) = e
	*(*int32)(unsafe.Add(a, uint32(y-16))) = c
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
E:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	a2 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if a2&64 != 0 {
		goto S
	}
	V = 262
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = V
	goto b
S:
	V = 6
	goto T
}
func Fn5128(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, d, V, W, c, X, Y, Z, aa, ab, ac, ad, b, y, ae, z int32
	var af, ag, ah, ai, aj, r, A, ak, al, am, an, B, ao, ap, aq, f int32
	var C, ar, D, as, g, h, E, at, F, au, e, i, n, av, G, aw int32
	var H, ax, ay, az, I, s, aA, aB, aC, aD, J, aE, aF, aG, o, aH int32
	var K, L, t, j, u, l, N, v, O, P, p, q, Q, R, aI, aJ int32
	var aK, w, aL, aM, k, aN, aO, S, aP, x, aQ, T, aR int32
	_, _ = Y, aF
	U = m.G0
	d = U - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if V == 8 {
		goto i
	}
j:
	X = *(*int32)(unsafe.Add(a, _consts[77]))
	Y = Fn9987(m, X, 8413250, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = d + 16
	return
l:
	ad = m.G0
	b = ad - 48
	m.G0 = b
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 36
	z = -1
	af = Fn9565(m, ae, 9287933, b+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == -1 {
		e = z
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ai = Fn5444(m, ah, b+44, b+40)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == -1 {
		e = z
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if A == 0 {
		goto f
	}
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	ak = Fn5476(m, c, 0, d, 9090847, 9041110, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	B = ak
m:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = B
	ao = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn5441(m, c, ao, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if f == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if C&64 != 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	D = ar - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto d
	}
	if C&128 != 0 {
		goto n
	}
	Fn9443(m, f)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
d:
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if h == g {
		e = g
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if E&64 != 0 {
		e = g
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	F = at - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		e = g
		goto c
	}
	if E&128 != 0 {
		goto o
	}
	Fn9443(m, h)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	e = g
c:
	m.G0 = b + 48
	if e == -1 {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if av&2 != 0 {
		goto q
	}
	aA = Fn5451(m, c, n, i)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if 0 <= aA {
		goto g
	}
	Fn9443(m, n)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	aa = Fn5550(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if 0 <= aa {
		goto l
	}
	Fn5017(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto k
i:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(W-8)))
	if c != 0 {
		goto r
	}
	goto j
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	am = Fn5476(m, c, 0, d, 9090847, 9053415, b+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	B = am
	goto m
n:
	Fn28045(m, f)
	a = m.M
	goto d
o:
	Fn28045(m, h)
	a = m.M
	e = g
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	Fn9443(m, n)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+120)))
	if J == 0 {
		goto s
	}
	if J&2 != 0 {
		goto h
	}
	o = Fn5463(m, c, d+12)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if o != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	G = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if G != 0 {
		goto v
	}
w:
	Fn11750(m, c+136, i)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+136))
	az = *(*int32)(unsafe.Add(a, uint32(c)+140))
	I = ay
	s = az
x:
	if i != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = i + s
	goto g
v:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+144))
	H = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if uint32(i) < uint32(aw-H) {
		I = G
		s = H
		goto x
	}
	goto w
y:
	base.MemoryCopy(m, I+s, n, i)
	goto z
s:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = Fn5491(m, l0, l1, c, 0, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
h:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = Fn5554(m, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(w))) = 3820
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+172)))
	*(*uint8)(unsafe.Add(a, uint32(w)+4)) = uint8(aM)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aN != 10 {
		goto A
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	T = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	if T&65280 == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aR + 1
	goto b
t:
	K = 9123169
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if L == 0 {
		goto B
	}
	t = o + 1
	j = K
	u = 6
	l = L
C:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if l != N {
		p = j
		q = l
		goto e
	}
	if N == 0 {
		p = j
		q = l
		goto e
	}
	if u == 0 {
		p = j
		q = l
		goto e
	}
	v = 1
	O = j + v
	P = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if P != 0 {
		t = t + v
		j = O
		u = u - v
		l = P
		goto C
	}
	p = O
	q = 0
e:
	Q = p
	R = q
D:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	Fn9443(m, o)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if R-aI == 0 {
		goto h
	}
	goto u
B:
	Q = K
	R = 0
	goto D
A:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	if S&65280 == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aP + 1
	goto b
}
func Fn6151(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, b, Q, R, S, T, U, p, e, w, V, W, x, X, Y, Z int32
	var y, aa, f, z, ab, d, ac, A, j, q, ad, ae, af, ag, r, g int32
	var ah, ai, aj, s, k, ak, al, B, am, l, an, ao, C, ap, aq, D int32
	var E, ar, as, F, at, au, t, av, G, aw, H, I, h, ax, ay, c int32
	var J, az, aA, aB, aC, u, i, aD, K, aE, aF, v, n, aG, aH, L int32
	var o, aI, aJ, N, aK, aL, aM, O int32
	_, _, _, _ = af, ap, aB, aL
	P = m.G0
	b = P - 32
	m.G0 = b
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 11
	S = Fn9565(m, R, 9289260, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == -1 {
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if U == 1 {
		goto e
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(p-16)))
	if e == 0 {
		goto g
	}
	Y = Fn11261(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	y = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if y != 0 {
		goto h
	}
i:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(p-24))))
	if ar == 0 {
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if as&1 == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(p-32)))
	at = *(*int32)(unsafe.Add(a, uint32(F)+20))
	au = *(*int32)(unsafe.Add(a, uint32(at)+56))
	t = m.T0[au].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if G == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)+16))
	H = 0
	I = G
	h = aw
j:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if ax&4 != 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)+20))
	c = ay
	J = h + 24
l:
	if c == 0 {
		goto d
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch az {
	case 0, 12:
		goto d
	default:
	}
	aA = *(*int32)(unsafe.Add(a, _consts[78]))
	aB = Fn9574(m, b+16, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = Fn9464(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aE&64 == K {
		goto m
	}
n:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	v = 6
	*(*int32)(unsafe.Add(a, uint32(u-8))) = v
	*(*int32)(unsafe.Add(a, uint32(u-12))) = e
	*(*int32)(unsafe.Add(a, uint32(u-16))) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = c
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aG&64 != 0 {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aH + 1
	L = 262
p:
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = L
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = o
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aI&64 != 0 {
		goto q
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ + 1
	N = 262
r:
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = N
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = Fn11308(m, aK, b+16)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
d:
	O = I - 1
	if O != 0 {
		H = c
		I = O
		h = J
		goto j
	}
b:
	m.G0 = b + 32
	return
a:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23
	goto f
g:
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if w != 0 {
		goto s
	}
t:
	x = 0
	Fn11878(m, x, 8491231, x)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
s:
	V = *(*int32)(unsafe.Add(a, uint32(w)+16))
	W = *(*int32)(unsafe.Add(a, _consts[79]))
	if V == W {
		goto b
	}
	goto t
h:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+104))
	f = aa
	z = y * 24
u:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if ab == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(f+20)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if q&4 != 0 {
		goto v
	}
	if A&q == 0 {
		goto c
	}
w:
	ae = *(*int32)(unsafe.Add(a, _consts[78]))
	af = Fn9574(m, b+16, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = Fn9464(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ai&64 == 0 {
		goto x
	}
y:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	s = 6
	*(*int32)(unsafe.Add(a, uint32(r-8))) = s
	*(*int32)(unsafe.Add(a, uint32(r-12))) = e
	*(*int32)(unsafe.Add(a, uint32(r-16))) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = d
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ak&64 != 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
	B = 262
A:
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = B
	am = *(*int32)(unsafe.Add(a, uint32(j)+20))
	l = *(*int32)(unsafe.Add(a, uint32(am)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = l
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if an&64 != 0 {
		goto B
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ao + 1
	C = 262
C:
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = C
	ap = Fn11309(m, ac, b+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
c:
	D = 24
	E = z - D
	if E != 0 {
		f = f + D
		z = E
		goto u
	}
	goto i
v:
	if A&q == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if ad == e {
		goto w
	}
	goto c
x:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
	goto y
z:
	B = s
	goto A
B:
	C = s
	goto C
k:
	c = H
	J = h + 16
	goto l
m:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aF + 1
	goto n
o:
	L = v
	goto p
q:
	N = v
	goto r
}
func Fn6394(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, K, b, i, n, q, o, v, w, j, g, L, x, N, r, y int32
	var z, A, B, O, k, h, P, C, Q, D, s, R, E, S, T, F int32
	var G, e, c, d, f, U, p, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, H, aj, t, I, J, ak, u, al, am, an, ao int32
	var ap int32
	var aq int64
	_ = S
	l = 0
	K = m.G0
	b = K - 256
	m.G0 = b
	i = l
	n = l
	q = l
	o = l
	v = -1
d:
	if v != 1 {
		goto e
	}
	e = i
	c = n
	d = q
	f = o
f:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if U == 1 {
		goto g
	}
	W = 1
	*(*uint8)(unsafe.Add(a, _consts[80])) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = f
	X = Fn10036(m, 0, 25551720, b+192, 2, b+208)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == -1 {
		goto h
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+200)))
	if aa != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 1
b:
	ab = 0
	*(*uint8)(unsafe.Add(a, _consts[80])) = uint8(ab)
i:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = f
	Fn11805(m, b+208)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = f
	Fn11805(m, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = c
	ae = 1
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = f
	af = Fn6395(m, b+192)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = f
	Fn11805(m, b+192)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		m.G0 = b + 256
		return af
	}
a:
	ai = int32(m.ExcTag)
	aq = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ai == 0 {
		goto j
	}
	m.ExcPending = 1
k:
	return 0
e:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w&64 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = o
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = Fn9490(m, j&-8+24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	x = g + 16
	if j != 0 {
		goto m
	}
n:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(j+x))) = uint8(N)
	r = g
	y = 22
	z = g
o:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = z
	if y&64 != 0 {
		goto p
	}
	A = 262
q:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = A
	B = b + 224
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if O&64 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = r
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	h = Fn9490(m, k&-8+24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	C = h + 16
	if k != 0 {
		goto s
	}
t:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(k+C))) = uint8(Q)
	D = h
	s = h
u:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = s
	R = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if R&64 != 0 {
		goto v
	}
	E = 262
w:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = E
	S = 25638312
	T = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = b + 16
	F = b + 16
	G = b + 12
	if G == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	e = D
	c = T
	d = B
	f = r
	goto f
l:
	r = o
	y = w
	z = l1
	goto o
m:
	base.MemoryCopy(m, x, l1+16, j)
	goto n
p:
	A = 6
	goto q
r:
	D = i
	s = l2
	goto u
s:
	base.MemoryCopy(m, C, l2+16, k)
	goto t
v:
	E = 6
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	p = 0
	*(*uint8)(unsafe.Add(a, _consts[80])) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = f
	Fn8929(m, p, 2, 8603448, p)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto i
h:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = f
	Fn11805(m, b+192)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	goto b
j:
	H = int32(aq)
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, uint32(H+4)))
	t = *(*int32)(unsafe.Add(a, uint32(H)))
	I = b + 12
	J = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if J == 0 {
		goto c
	}
	if I == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if ak == I {
		goto y
	}
	u = 0
z:
	if u != 0 {
		goto A
	}
	Fn12165(m, t, aj)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	u = J
	goto z
A:
	al = *(*int32)(unsafe.Add(a, uint32(b)+252))
	am = *(*int32)(unsafe.Add(a, uint32(b)+248))
	an = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+240))
	i = an
	n = ao
	q = am
	o = al
	v = u
	goto d
}
func Fn6555(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, B, C, D, E, F, i, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, e, U, k, g, V, l, W, d, n, p, c int32
	var q, r, o, s, X, h, f, Y, j, Z, aa, ab, t, ac, ad, ae int32
	var af, ag, ah, u int32
	var ai, v, aj, ak, al, w, x, am, an, y, z int64
	_ = ac
	A = m.G0
	b = A - 48
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	C = Fn9565(m, B, 8509739, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if i <= 15 {
		goto f
	}
	if 65 <= uint32(i) {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if K < 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if O != 8 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if R != 32 {
		goto j
	}
	e = Fn9490(m, i&120+24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	k = e + 16
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ai = int64(*(*int32)(unsafe.Add(a, uint32(b)+36)))
	V = *(*int32)(unsafe.Add(a, uint32(b)+44))
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	W = m.G0
	d = W - 32
	m.G0 = d
	v = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(d))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aj
	if uint32(g-65) <= 4294967246 {
		goto k
	}
	n = d + 16
	if 4294967232 <= uint32(g-65) {
		goto l
	}
d:
	m.G0 = d + 32
	af = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(k+af))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ah&64 != 0 {
		goto m
	}
	u = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
b:
	m.G0 = b + 48
	return
a:
	return
e:
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn6481(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
f:
	G = *(*int32)(unsafe.Add(a, _consts[83]))
	Fn9541(m, G, 1, 9074560, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
g:
	I = *(*int32)(unsafe.Add(a, _consts[83]))
	Fn9541(m, I, 1, 9015679, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
h:
	L = *(*int32)(unsafe.Add(a, _consts[83]))
	Fn9541(m, L, 2, 9212670, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
i:
	P = *(*int32)(unsafe.Add(a, _consts[83]))
	Fn9541(m, P, 3, 8748915, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
j:
	S = *(*int32)(unsafe.Add(a, _consts[83]))
	Fn9541(m, S, 4, 8747962, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, _consts[63])) = 28
	goto d
l:
	p = m.G0
	c = (p - 512) & -64
	m.G0 = c
	if k == 0 {
		goto c
	}
	if uint32((g-65)&255) <= 191 {
		goto c
	}
	if l == 0 {
		goto c
	}
	if l == 0 {
		goto c
	}
	if d == 0 {
		goto o
	}
	ak = *(*int64)(unsafe.Add(a, uint32(d)+8))
	al = *(*int64)(unsafe.Add(a, uint32(d)))
	w = ak ^ -7276294671716946913
	x = al ^ 5840696475078001361
p:
	if n == 0 {
		goto q
	}
	am = *(*int64)(unsafe.Add(a, uint32(n)+8))
	an = *(*int64)(unsafe.Add(a, uint32(n)))
	y = am ^ 6620516959819538809
	z = an ^ 2270897969802886507
r:
	q = 0
	base.MemoryFill(m, c - -64, q, int32(293))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(g) | 8192 ^ 7640891576939301128
	r = 96
	base.MemoryFill(m, c+416, q, r)
	o = c + 384
	base.MemoryCopy(m, o, l, int32(32))
	s = 128
	base.MemoryCopy(m, c+r, o, s)
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = s
	X = m.G0
	h = X - 16
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	f = 0
s:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+f))) = uint8(j)
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(Z+f+1))) = uint8(j)
	aa = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(aa+f+2))) = uint8(j)
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(ab+f+3))) = uint8(j)
	t = f + 4
	if 128 != t {
		f = t
		goto s
	}
	ac = Fn27416(m, c, k, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.G0 = p
	goto d
c:
	Fn27549(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	w = -7276294671716946913
	x = 5840696475078001361
	goto p
q:
	y = 6620516959819538809
	z = 2270897969802886507
	goto r
m:
	u = 6
	goto n
}
func Fn7106(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aY, b, aj, ak, aZ, a0, a1, a2, a3, f, p, a4, a5, C, D, a6 int32
	var al, a7, E, F, a8, am, G, q, r, h, a9, an, ba, H, I, bb int32
	var ao, bc, J, K, bd, ap, v, aq, i, L, be, ar, as, w, c, bf int32
	var N, at, bg, bh, au, bi, bj, x, bk, av, bl, aw, bm, bn, y, bo int32
	var bp, bq, br, ax, bs, bt, bu, bv, bw, bx, by, ay, bz, az, bA, bB int32
	var bC, bD, aA, bE, bF, aB, bG, bH, bI, bJ, bK, aC, s, O, z, bL int32
	var P, Q, j, aD, R, aE, S, aF, T, aG, aH, aI, U, bM, aJ, V int32
	var aK, aL, A, bN, g, bO, bP, bQ, bR, bS, bT, bU, aM, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, aN, b6, b7, b8, b9, d, k, ca int32
	var aO, cb, W, X, cc, aP, cd, Y, Z, ce, aQ, e, aR, cf, cg, aa int32
	var ab, ch, aS, ac, ad, ci, aT, l, t, u, n, cj, aU, ck, ae, af int32
	var cl, aV, cm, ag, ah, cn, aW, B, aX, o, ai, co, cp, cq int32
	_, _, _, _, _, _, _, _, _ = a0, bx, bE, bJ, bP, bR, b0, b3, cp
	aY = m.G0
	b = aY - 48
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aj <= 0 {
		goto v
	}
	a2 = Fn11264(m, aj)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l2))) = a2
	f = l0 + 48
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if a4&4 != 0 {
		goto w
	}
	if p != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
k:
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	an = a9 & 4
	if an != 0 {
		goto y
	}
	if uint32(r) <= uint32(h) {
		i = q
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = h
	K = bc + h*24 + 8
z:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bd != 0 {
		v = J
		goto l
	}
	ap = J + 1
	if r != ap {
		J = ap
		K = K + 24
		goto z
	}
	i = q
d:
	L = i
A:
	if L == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	if be != 0 {
		goto b
	}
	if l1 == 1 {
		goto B
	}
	ar = 12
C:
	as = L
D:
	w = *(*int32)(unsafe.Add(a, uint32(as)))
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bf + 1
	N = *(*int32)(unsafe.Add(a, uint32(w)+8))
	at = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at
	bg = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	if at&65280 != 0 {
		goto E
	}
F:
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(au)+244))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	x = 0
	Fn10039(m, bj, c, au, b+24, x, x, x, x)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if av == 0 {
		goto m
	}
	Fn11805(m, b+24)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if av != 3 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(aw)+244))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+ar)))
	y = 0
	Fn10039(m, bn, c, aw, b+24, y, y, y, y)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if bp != 0 {
		goto G
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = br - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax == 0 {
		goto H
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bt&-1008 != 0 {
		goto n
	}
	Fn11215(m, c)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
n:
	Fn11805(m, b+8)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, _consts[84]))
	bx = Fn9987(m, bw, 8880130, 0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
v:
	if l1 == 1 {
		goto I
	}
	ak = 8410798
J:
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	aZ = *(*int32)(unsafe.Add(a, _consts[84]))
	a0 = Fn10008(m, aZ, 0, 8585691, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
I:
	ak = 8462621
	goto J
a:
	return
i:
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	goto k
o:
	G = p
	goto i
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = 0
	F = a7 + 8
K:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if a8 != 0 {
		G = E
		goto i
	}
	am = E + 1
	if p != am {
		E = am
		F = F + 24
		goto K
	}
	goto o
L:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = 0
	D = a5 + 8
M:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if a6 != 0 {
		G = C
		goto i
	}
	al = C + 1
	if p != al {
		C = al
		D = D + 16
		goto M
	}
	goto o
w:
	if p != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto k
l:
	if uint32(r) <= uint32(v) {
		i = q
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if an != 0 {
		goto N
	}
	i = aq + v*24
	goto d
y:
	if uint32(r) <= uint32(h) {
		i = q
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = h
	I = ba + h<<4 + 8
O:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bb != 0 {
		v = H
		goto l
	}
	ao = H + 1
	if r != ao {
		H = ao
		I = I + 16
		goto O
	}
	i = q
	goto d
N:
	L = aq + v<<4
	goto A
B:
	ar = 8
	goto C
P:
	cp = Fn9987(m, aA, 8585726, 0)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto b
E:
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bh + 1
	goto F
p:
	if aB&2 != 0 {
		goto Q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	b3 = Fn11308(m, b2, b+24)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
j:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = b5 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN == 0 {
		goto R
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if b7&-1008 != 0 {
		goto q
	}
	Fn11215(m, c)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
q:
	Fn11805(m, b+8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aO = ca & 4
	if aO != 0 {
		goto S
	}
	if uint32(d) <= uint32(k) {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = k
	Z = cd + k*24 + 8
T:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if ce != 0 {
		e = Y
		goto r
	}
	aQ = Y + 1
	if d != aQ {
		Y = aQ
		Z = Z + 24
		goto T
	}
e:
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aU = cj & 4
	if aU != 0 {
		goto U
	}
	if uint32(u) <= uint32(n) {
		o = t
		goto f
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = n
	ah = cm + n*24 + 8
V:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if cn != 0 {
		B = ag
		goto s
	}
	aW = ag + 1
	if u != aW {
		ag = aW
		ah = ah + 24
		goto V
	}
	o = t
f:
	ai = o
W:
	if ai == 0 {
		goto b
	}
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	if co == 0 {
		as = ai
		goto D
	}
	goto b
m:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if ay&1 != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	aB = ay
	goto p
G:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aB = bq
	goto p
H:
	Fn11600(m, c)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto n
X:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	az = bz - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az == 0 {
		goto Y
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bB&-1008 != 0 {
		goto t
	}
	Fn11215(m, c)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
t:
	Fn11805(m, b+8)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[84]))
	if l1 != 1 {
		goto P
	}
	bE = Fn9987(m, aA, 8585767, 0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
Y:
	Fn11600(m, c)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto t
Q:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch bG - 4 {
	case 0:
		goto Z
	default:
	case 2:
		goto aa
	}
	Fn11805(m, b+24)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = bU - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM == 0 {
		goto ab
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bW&-1008 != 0 {
		goto u
	}
	Fn11215(m, c)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
u:
	Fn11805(m, b+8)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[85]))
	b0 = Fn9987(m, bZ, 9082366, 0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto b
aa:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = int32(*(*int8)(unsafe.Add(a, uint32(s)+16)))
	if 57 < O {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if O <= 47 {
		goto ac
	}
ad:
	P = s + 16
	Q = b + 44
	j = 0
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	R = base.B2i32(aD == 45)
	aE = P + R
	S = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	if base.B2i32(S == 48)&base.B2i32(2 <= uint32(z)) != 0 {
		g = j
		goto c
	}
	aF = z - R
	if 10 < aF {
		g = j
		goto c
	}
	if base.B2i32(aF == 10)&base.B2i32(51 <= S) != 0 {
		g = j
		goto c
	}
	T = S - 48
	*(*int32)(unsafe.Add(a, uint32(Q))) = T
	if aD == 45 {
		goto ae
	}
	aG = 1
af:
	if z != aG {
		goto ag
	}
	A = T
ah:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bN == 45 {
		goto ai
	}
	if A < 0 {
		g = j
		goto c
	}
aj:
	g = 1
c:
	if g == 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bP = Fn11310(m, aC, bO, b+24)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto j
Z:
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bJ = Fn11310(m, bH, bI, b+24)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto j
h:
	bR = Fn11293(m, aC, s, b+24)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto j
ac:
	if O != 45 {
		goto h
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if uint32((bL-58)&255) < 246 {
		goto h
	}
	goto ad
ae:
	aG = 2
	goto af
ag:
	aH = R ^ -1 + z
	aI = T
	U = aE + 1
ak:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aJ = (bM - 48) & 255
	if 9 < uint32(aJ) {
		g = j
		goto c
	}
	V = aI*10 + aJ
	*(*int32)(unsafe.Add(a, uint32(Q))) = V
	aK = 1
	aL = aH - aK
	if aL != 0 {
		aH = aL
		aI = V
		U = U + aK
		goto ak
	}
	A = V
	goto ah
ai:
	if A-1 < 0 {
		g = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0 - A
	goto aj
ab:
	Fn11600(m, c)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto u
R:
	Fn11600(m, c)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto q
r:
	if uint32(d) <= uint32(e) {
		goto e
	}
	aR = d - 1
	if aO != 0 {
		goto al
	}
	if e == aR {
		l = d
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = cg + e*24 + 32
	ad = e + 1
am:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if ci == 0 {
		goto an
	}
	l = ad
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	goto e
S:
	if uint32(d) <= uint32(k) {
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = k
	X = cb + k<<4 + 8
ao:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if cc != 0 {
		e = W
		goto r
	}
	aP = W + 1
	if d != aP {
		W = aP
		X = X + 16
		goto ao
	}
	goto e
ap:
	aa = cf + e<<4 + 24
	ab = e + 1
aq:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if ch == 0 {
		goto ar
	}
	l = ab
	goto g
al:
	if e == aR {
		l = d
		goto g
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	goto ap
ar:
	aS = ab + 1
	if aS != d {
		aa = aa + 16
		ab = aS
		goto aq
	}
	l = d
	goto g
an:
	aT = ad + 1
	if aT != d {
		ac = ac + 24
		ad = aT
		goto am
	}
	l = d
	goto g
s:
	if uint32(u) <= uint32(B) {
		o = t
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aU != 0 {
		goto as
	}
	o = aX + B*24
	goto f
U:
	if uint32(u) <= uint32(n) {
		o = t
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = n
	af = ck + n<<4 + 8
at:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if cl != 0 {
		B = ae
		goto s
	}
	aV = ae + 1
	if u != aV {
		ae = aV
		af = af + 16
		goto at
	}
	o = t
	goto f
as:
	ai = aX + B<<4
	goto W
}
func Fn7293(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, l, F, n, G, H, o, I, J, p, K, L, q, r, s, N int32
	var b, O, c, P, Q, R, S, T, U, V, W, X, Y, Z, g, aa int32
	var ab, t, ac, e, u, ad, v, ae, f, w, af, x, ag, ah, ai, y int32
	var aj, ak, al, am, h, an, ao, z, ap, i, aq, ar, A, as, at, au int32
	var j, av, aw, B, ax, k, ay, az, C, aA, D, aB, aC, aD, E, aE int32
	var aF, aG, aH, aI, aJ int32
	_, _ = J, L
	d = *(*int32)(unsafe.Add(a, _consts[86]))
	if d != 0 {
		goto p
	}
q:
	Fn11320(m, 25553932)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[87]))
	if o != -1 {
		goto r
	}
s:
	I = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if I != 1 {
		goto i
	}
	J = Fn27885(m, 6, 9130494)
	a = m.M
	p = 0
	K = Fn27885(m, p, 9165300)
	a = m.M
	if K == p {
		goto t
	}
u:
	q = *(*int32)(unsafe.Add(a, _consts[64]))
	if q != 0 {
		goto v
	}
	r = 25711880
	*(*int32)(unsafe.Add(a, _consts[64])) = r
	s = r
w:
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N != 0 {
		goto x
	}
	Y = 0
	*(*uint8)(unsafe.Add(a, _consts[95])) = uint8(Y)
c:
	Z = 1
	*(*uint8)(unsafe.Add(a, _consts[96])) = uint8(Z)
b:
	g = *(*int32)(unsafe.Add(a, _consts[97]))
	if g == 0 {
		goto i
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aa&64 != 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	t = ab - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
		goto j
	}
	Fn9443(m, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, _consts[97])) = 0
i:
	e = *(*int32)(unsafe.Add(a, _consts[90]))
	if e != 0 {
		goto y
	}
z:
	f = *(*int32)(unsafe.Add(a, _consts[91]))
	if f != 0 {
		goto A
	}
B:
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if ah == 1 {
		goto C
	}
D:
	y = *(*int32)(unsafe.Add(a, _consts[93]))
	if y != 0 {
		goto E
	}
F:
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if aj != 0 {
		goto G
	}
H:
	al = *(*int32)(unsafe.Add(a, _consts[98]))
	if al != 0 {
		goto I
	}
J:
	h = *(*int32)(unsafe.Add(a, _consts[99]))
	if h != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, _consts[100])) = 0
	i = *(*int32)(unsafe.Add(a, _consts[101]))
	if i != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, _consts[102])) = 0
	at = *(*int32)(unsafe.Add(a, _consts[103]))
	if at != 0 {
		goto O
	}
P:
	j = *(*int32)(unsafe.Add(a, _consts[104]))
	if j != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, _consts[105])) = 0
	k = *(*int32)(unsafe.Add(a, _consts[106]))
	if k != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, _consts[107])) = 0
	D = *(*int32)(unsafe.Add(a, _consts[108]))
	if D != 0 {
		goto U
	}
V:
	E = *(*int32)(unsafe.Add(a, _consts[109]))
	if E != 0 {
		goto W
	}
X:
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if aH != 0 {
		goto Y
	}
k:
	Fn11805(m, 25554344)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[111])) = -1
	return 0
p:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l&64 != 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	n = F - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto f
	}
	if l&128 != 0 {
		goto Z
	}
	Fn9443(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, _consts[86])) = 0
	goto q
Z:
	Fn28045(m, d)
	a = m.M
	goto f
a:
	return 0
r:
	*(*int32)(unsafe.Add(a, _consts[88])) = o & 511
	goto s
t:
	L = Fn27885(m, 0, 9130494)
	a = m.M
	goto u
v:
	s = q
	goto w
x:
	b = Fn27882(m, 14)
	a = m.M
	O = 1
	*(*uint16)(unsafe.Add(a, _consts[95])) = uint16(O)
	if b == 0 {
		goto b
	}
	c = Fn28022(m, b)
	a = m.M
	if b == 9165248 {
		goto c
	}
	if c == 0 {
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if P&223 != 85 {
		goto e
	}
	if c == 1 {
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Q&223 != 84 {
		goto e
	}
	if c == 2 {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if R&223 != 70 {
		goto e
	}
	if c == 3 {
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if S != 45 {
		goto e
	}
	if c == 4 {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if T != 56 {
		goto e
	}
d:
	if c == 5 {
		goto c
	}
	if b == 9162254 {
		goto c
	}
aa:
	if c == 0 {
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if U&223 != 85 {
		goto b
	}
	if c == 1 {
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if V&223 != 84 {
		goto b
	}
	if c == 2 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if W&223 != 70 {
		goto b
	}
	if c == 3 {
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if X != 56 {
		goto b
	}
	if c == 4 {
		goto c
	}
	goto b
e:
	if b == 9162254 {
		goto c
	}
	goto aa
y:
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if u&64 != 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	v = ad - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto g
	}
	if u&128 != 0 {
		goto ab
	}
	Fn9443(m, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, _consts[90])) = 0
	goto z
ab:
	Fn28045(m, e)
	a = m.M
	goto g
A:
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if w&64 != 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	x = af - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		goto h
	}
	if w&128 != 0 {
		goto ac
	}
	Fn9443(m, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, _consts[91])) = 0
	goto B
ac:
	Fn28045(m, f)
	a = m.M
	goto h
C:
	ai = 0
	*(*uint8)(unsafe.Add(a, _consts[92])) = uint8(ai)
	goto D
E:
	Fn28045(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[93])) = 0
	goto F
G:
	Fn11805(m, 25553896)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 0
	goto H
I:
	Fn7975(m, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[112])) = 0
	*(*int32)(unsafe.Add(a, _consts[98])) = 0
	goto J
K:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if an&64 != 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	z = ao - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		goto l
	}
	Fn9443(m, h)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, _consts[99])) = 0
	goto L
M:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aq&64 != 0 {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	A = ar - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	if A != 0 {
		goto m
	}
	Fn9443(m, i)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, _consts[101])) = 0
	goto N
O:
	Fn7975(m, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[113])) = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = 0
	goto P
Q:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if av&64 != 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	B = aw - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	if B != 0 {
		goto n
	}
	Fn9443(m, j)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, _consts[104])) = 0
	goto R
S:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ay&64 != 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	C = az - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto o
	}
	Fn9443(m, k)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, _consts[106])) = 0
	goto T
U:
	Fn11524(m, D)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, _consts[108]))
	Fn9443(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = 0
	goto V
W:
	Fn11320(m, E)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, _consts[109]))
	Fn9443(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = 0
	goto X
Y:
	Fn7358(m, 25554992, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn7411(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, aR, e, Q, ai, aS, D, aT, aj, ak, aU, al, E, am, aV, aW int32
	var an, F, R, aX, aY, ao, aZ, a0, ap, aq, ar, as, n, o, p, q int32
	var a1, r, G, a2, a3, a4, a5, a6, a7, at, au, a8, k, b, a9, ba int32
	var bb, bc, f, bd, H, be, s, bf, av, bg, bh, t, u, I, J, v int32
	var aw, bi, bj, d, bk, ax, K, ay, az, g, aA, w, L, S, T, bl int32
	var U, aB, aC, bm, aD, aE, V, W, N, X, aF, aG, aH, aI, Y, Z int32
	var aa, ab, ac, ad, O, x, P, h, ae, y, z, A, l, i, af, B int32
	var aJ, aK, C, j, ag, aL, bn, aM, ah, bo, aN, aO, aP, aQ, bp, bq int32
	var br, bs int32
	_ = bq
	c = 0
	aR = m.G0
	e = aR - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(Q-4) <= 4294967292 {
		goto q
	}
	D = l0 + 48
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aT != 6 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if al != 0 {
		E = al
		goto h
	}
	an = 0
s:
	F = 0
	if Q == 1 {
		r = F
		goto b
	}
	R = l0 - -64
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aX == 4 {
		goto t
	}
	ao = 2
	aZ = Fn9553(m, R, e+12, ao)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		goto i
	}
	n = R
	o = 9
	p = F
	q = ao
c:
	Fn9530(m, o, q, 0, p, n)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
e:
	m.G0 = e + 16
	return
b:
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if G&-24 != 0 {
		goto u
	}
	Fn9213(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if r != 0 {
		goto v
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if a7&16 != 0 {
		k = c
		goto f
	}
	at = *(*int32)(unsafe.Add(a, _consts[114]))
	if at != 0 {
		k = at
		goto f
	}
	au = Fn9271(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = au
	k = au
f:
	b = Fn9269(m, an+16, 8992232, G&1|8, 0, k)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if b == 0 {
		goto w
	}
	bb = Fn11261(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bb
	f = Fn9257(m, b, -1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if f == 0 {
		goto j
	}
	H = f + 16
	be = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = H + be
	if f == 0 {
		goto x
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	t = bh
	u = f + 16
y:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I&4 != 0 {
		goto z
	}
	if I&8 != 0 {
		goto A
	}
	bj = Fn28008(m, u, 10, t)
	a = m.M
	d = bj
d:
	if d == 0 {
		goto B
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ax = bk & 8
	if ax != 0 {
		goto C
	}
	K = 10
D:
	ay = 0
	if G&2 != 0 {
		goto E
	}
	Y = d
	Z = ay
	aa = c
	ab = c
	ac = K
	ad = 0
k:
	x = Y
	h = ad
	y = H
	A = Z
	i = aa
	B = ab
	O = x
	P = h
	ae = y
	z = A
	l = i
	af = B
g:
	switch P {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	if l == s {
		goto l
	}
	if af != 0 {
		goto l
	}
	C = l
	j = s
	ag = 0
	aL = 1
H:
	if aL&1 == 0 {
		goto I
	}
	Fn9590(m, l1, z, C, j-C)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aM = z + 1
	ah = Fn28008(m, j, ac&255, s-j)
	a = m.M
	if ah != 0 {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, _consts[115]))
	aN = ah
	aO = aM
	aP = j
	aQ = bo
J:
	x = aN
	h = 2
	y = C
	A = aO
	i = aP
	B = aQ
	O = x
	P = h
	ae = y
	z = A
	l = i
	af = B
	goto g
q:
	ai = 1
	Fn9529(m, ai, 3)
	a = m.M
	aS = m.ExcPending
	if aS == 0 {
		n = c
		o = ai
		p = c
		q = c
		goto c
	}
a:
	return
h:
	am = 16
	aV = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aW = Fn28022(m, E+am)
	a = m.M
	if aV == aW {
		an = E
		goto s
	}
	n = D
	o = 9
	p = am
	q = 1
	goto c
r:
	aj = 1
	ak = Fn9547(m, D, aj)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if ak != 0 {
		E = ak
		goto h
	}
	n = D
	o = 9
	p = 16
	q = aj
	goto c
i:
	ap = 3
	if Q != ap {
		r = F
		goto b
	}
	aq = l0 + 80
	ar = 9
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if as == ar {
		goto K
	}
	if as == 1 {
		r = F
		goto b
	}
	n = aq
	o = ar
	p = 15
	q = ap
	goto c
t:
	aY = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aY
	goto i
K:
	r = aq
	goto b
u:
	Fn9538(m, 2, 8783607, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto e
v:
	a4 = *(*int32)(unsafe.Add(a, _consts[116]))
	a5 = Fn11511(m, r, 8435396, a4)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	k = a5
	goto f
w:
	Fn9214(m, k)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
j:
	bq = Fn9235(m, b, 3)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn9214(m, k)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto e
n:
	Y = aF
	Z = aG
	aa = aH
	ab = aI
	ac = K
	ad = 2
	goto k
B:
	Y = d
	Z = 0
	aa = s
	ab = c
	ac = 10
	ad = 1
	goto k
x:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	t = bf - av
	u = bg + av
	goto y
z:
	J = Fn28008(m, u, 13, t)
	a = m.M
	v = Fn28008(m, u, 10, t)
	a = m.M
	if J == 0 {
		goto o
	}
	if v == J+1 {
		goto o
	}
	if uint32(v) < uint32(J) {
		goto L
	}
	aw = 0
M:
	if aw == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = I&-13 | 8
		d = J
		goto d
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I & -5
	d = v
	goto d
o:
	if v != 0 {
		goto N
	}
	d = 0
	goto d
L:
	aw = v
	goto M
A:
	bi = Fn28008(m, u, 13, t)
	a = m.M
	d = bi
	goto d
C:
	K = 13
	goto D
E:
	az = *(*int32)(unsafe.Add(a, _consts[115]))
	g = d
	aA = az
	w = ay
	L = H
	S = az
O:
	if aA != 0 {
		aF = g
		aG = w
		aH = L
		aI = S
		goto n
	}
	T = 0
	if ax != 0 {
		U = T
		goto p
	}
	if g == H {
		U = 0
		goto p
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(g-1))))
	U = base.B2i32(bl == 13)
p:
	aB = U + L
	if aB == g {
		goto P
	}
	aC = T
Q:
	if aC == 0 {
		goto R
	}
	aE = T
	V = w
	W = S
S:
	N = g + 1
	X = Fn28008(m, N, K, s-N)
	a = m.M
	if X != 0 {
		g = X
		aA = aE
		w = V
		L = N
		S = W
		goto O
	}
	aF = X
	aG = V
	aH = N
	aI = W
	goto n
P:
	aC = G & 4
	goto Q
R:
	Fn9590(m, l1, w, L, g-aB)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, _consts[115]))
	aE = aD
	V = w + 1
	W = aD
	goto S
m:
	x = ah
	h = 0
	y = j
	A = aM
	i = j
	B = ag
	O = x
	P = h
	ae = y
	z = A
	l = i
	af = B
	goto g
l:
	Fn9443(m, f)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto j
G:
	aK = *(*int32)(unsafe.Add(a, _consts[115]))
	C = ae
	j = l
	ag = aK
	aL = base.B2i32(aK == 0)
	goto H
F:
	aJ = 1
	h = aJ
	i = O + aJ
	P = h
	l = i
	goto g
I:
	aN = O
	aO = z
	aP = C
	aQ = ag
	goto J
	goto m
}
func Fn7445(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, am, b, e, E, an, F, ao, ap, q, aq, ar, as, at, G, H int32
	var I, J, K, d, L, r, s, N, O, au, P, av, aw, c, t, ax int32
	var ay, Q, R, az, h, S, u, aA, aB, T, U, aC, aD, v, aE, w int32
	var aF, aG, V, W, aH, X, Y, Z, aa, ab, i, j, k, l, aI, f int32
	var aJ, aK, x, y, ac, aL, aM, n, o, p, ad, aN, aO, z, A, B int32
	var C, ae, aP, aQ, af, ag, ah, aR, aS, D, aT, aU, aV, aW, aX, aY int32
	var ai, aZ, aj, a0, a1, ak, a2, a3, a4, al int32
	_ = a3
	g = 0
	am = m.G0
	b = am - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(e-6) <= 4294967290 {
		goto n
	}
	F = l0 + 48
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ao == 9 {
		goto o
	}
p:
	G = 1
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if H != 0 {
		goto q
	}
	I = 9
r:
	if H != 0 {
		goto s
	}
	J = 14
t:
	i = I
	j = F
	k = J
	l = G
d:
	Fn9530(m, i, l, 0, k, j)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
e:
	if B == 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
w:
	Fn9213(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if af < 0 {
		goto x
	}
	D = Fn9490(m, af+1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aV = Fn9249(m, d, D, aU+1, b+8)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		ai = D
		goto g
	}
	Fn9443(m, D)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn9216(m, d)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
c:
	ad = 0
	Fn8929(m, ad, 8192, 8847316, ad)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	if aO != 0 {
		goto b
	}
	z = n
	A = o
	B = p
	C = 92
	goto e
y:
	if aE != 1 {
		goto z
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if f == 0 {
		n = x
		o = y
		p = c
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 2 <= uint32(ac) {
		goto A
	}
	if ac == 0 {
		z = x
		A = y
		B = c
		C = -1
		goto e
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	z = x
	A = y
	B = c
	C = aM
	goto e
h:
	Fn9538(m, 3, 8602337, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
f:
	if S == 1 {
		goto y
	}
	goto h
n:
	E = 1
	Fn9529(m, E, 5)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		i = E
		j = g
		k = g
		l = g
		goto d
	}
a:
	return
i:
	K = 1
	d = *(*int32)(unsafe.Add(a, uint32(q)+16))
	L = 44
	r = 34
	if e == K {
		n = L
		o = r
		p = K
		goto c
	}
	s = l0 - -64
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if N != 4 {
		goto B
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	c = 0
j:
	if uint32(e) < 3 {
		n = L
		o = r
		p = c
		goto c
	}
	t = l0 + 80
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ax == 6 {
		goto C
	}
	Q = 3
	R = Fn9547(m, t, Q)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if R == 0 {
		X = t
		Y = Q
		goto k
	}
	h = R
D:
	S = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if e != 3 {
		goto E
	}
	if S != 1 {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	n = aD
	o = r
	p = c
	goto c
o:
	ap = *(*int32)(unsafe.Add(a, _consts[117]))
	q = *(*int32)(unsafe.Add(a, uint32(F)))
	aq = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ap == aq {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, _consts[118]))
	as = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ar == as {
		goto i
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto p
q:
	I = G
	goto r
s:
	J = 0
	goto t
l:
	i = 9
	j = Z
	k = aa
	l = ab
	goto d
F:
	P = 2
	av = Fn9553(m, s, b+12, P)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		Z = s
		aa = O
		ab = P
		goto l
	}
	c = 0
	goto j
B:
	O = 1
	if N != O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	c = 1
	goto j
k:
	Z = X
	aa = 4
	ab = Y
	goto l
C:
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	h = ay
	goto D
m:
	aE = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if e != 5 {
		goto G
	}
	w = l0 + 112
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aF == 6 {
		goto H
	}
	V = 5
	W = Fn9547(m, w, V)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if W != 0 {
		f = W
		goto f
	}
	X = w
	Y = V
	goto k
E:
	u = l0 + 96
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aA == 6 {
		goto I
	}
	T = 4
	U = Fn9547(m, u, T)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if U != 0 {
		v = U
		goto m
	}
	i = 9
	j = u
	k = 4
	l = T
	goto d
I:
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	v = aB
	goto m
G:
	f = 0
	goto f
H:
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	f = aG
	goto f
z:
	Fn9538(m, 4, 8602337, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
A:
	Fn9538(m, 5, 8602283, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
J:
	if uint32(ae) < 2147483647 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483646
	Fn9538(m, 2, 8959838, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
u:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ae != 0 {
		goto J
	}
	goto v
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = Fn7446(m, d, base.I32_extend8_s(z), base.I32_extend8_s(A), C, aZ, ai)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn9216(m, d)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if aj == 0 {
		goto K
	}
	al = aj
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = al
	goto b
x:
	ag = 0
	ah = Fn9249(m, d, ag, ag, b+8)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if ah != 0 {
		ai = ah
		goto g
	}
	Fn9216(m, d)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
K:
	ak = Fn11261(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	a3 = Fn11309(m, ak, b+16)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	al = ak
	goto L
}
func Fn7784(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, Z, b, h, z, aa, A, ab, ac, k, ad, ae, af, ag, B, C int32
	var D, E, l, n, F, G, ah, o, p, q, r, ai, H, I, aj, J int32
	var s, t, ak, al, c, u, i, K, v, L, am, N, an, ao, ap, aq int32
	var ar, O, d, as, f, at, au, av, P, aw, Q, w, ax, ay, az, R int32
	var aA, S, aB, T, U, aC, aD, g, aE, aF, V, aG, aH int32
	var x, aI, y, j float64
	var W, X, Y int64
	e = 0
	Z = m.G0
	b = Z - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h-4) <= 4294967292 {
		goto l
	}
	A = l0 + 48
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ab == 9 {
		goto m
	}
n:
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if B != 0 {
		goto o
	}
	C = 14
p:
	D = 1
	if B != 0 {
		goto q
	}
	E = 9
r:
	o = E
	p = A
	q = C
	r = D
d:
	Fn9530(m, o, r, 0, q, p)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
s:
	Fn9538(m, 2, 8783808, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
e:
	if base.F64_lt(j, float64(0)) != 0 {
		t = 0
		goto f
	}
	if base.F64_ge(j, float64(1.844674407370955e+13)) != 0 {
		t = 0
		goto f
	}
	W = base.I64_trunc_sat_f64_u(base.F64_mul(j, float64(1e+06)))
	X = 1000000
	Y = base.I64_div_u_s(W, X)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W - Y*X
	t = b + 24
f:
	Fn9213(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = m.G0
	c = al - 80
	m.G0 = c
	u = 0
	base.MemoryFill(m, c+12, u, int32(68))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 3
	if s != 0 {
		goto t
	}
	i = u
u:
	if i != 0 {
		goto v
	}
	K = u
w:
	v = b + 16
	if v != 0 {
		goto x
	}
	L = 0
y:
	am = K | L
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(am)
	N = Fn9243(m, l, 7, 0, c+8)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if N == 0 {
		goto z
	}
	O = N
A:
	m.G0 = c + 80
	d = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if O != 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if as == 0 {
		goto g
	}
	if d == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	at = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if at != 0 {
		goto B
	}
	Fn11806(m, f+8)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = P
	aw = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if aw&64 != 0 {
		goto C
	}
	Q = 262
D:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Q
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(w)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(w)+64)))
	az = ay | 16
	*(*uint16)(unsafe.Add(a, uint32(w)+64)) = uint16(az)
E:
	Fn9216(m, l)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g == 0 {
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aE&64 != 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	V = aF - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto b
	}
	Fn9443(m, g)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
i:
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(y)<<1) {
		goto s
	}
	if h == 3 {
		goto F
	}
	J = 0
G:
	s = J
	j = y
	goto e
H:
	aI = *(*float64)(unsafe.Add(a, uint32(n)))
	y = aI
	goto i
j:
	aj = *(*int32)(unsafe.Add(a, _consts[119]))
	s = I
	j = base.F64_convert_i32_s(aj)
	goto e
I:
	if h == 3 {
		goto J
	}
	H = 0
K:
	I = H
	goto j
l:
	z = 1
	Fn9529(m, z, 3)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		o = z
		p = e
		q = e
		r = e
		goto d
	}
a:
	return
k:
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if h == 1 {
		I = 0
		goto j
	}
	n = l0 - -64
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F == 5 {
		goto H
	}
	if F == 1 {
		goto I
	}
	G = 2
	x = Fn9556(m, n, G)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if base.F64_eq(x, x) != 0 {
		y = x
		goto i
	}
	o = 9
	p = n
	q = 21
	r = G
	goto d
m:
	ac = *(*int32)(unsafe.Add(a, _consts[117]))
	k = *(*int32)(unsafe.Add(a, uint32(A)))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ac == ad {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, _consts[118]))
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ae == af {
		goto k
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto n
o:
	C = 0
	goto p
q:
	E = D
	goto r
J:
	H = l0 + 80
	goto K
F:
	J = l0 + 80
	goto G
t:
	i = b + 44
	goto u
v:
	K = 2
	goto w
x:
	L = 4
	goto y
z:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ao
	if i != 0 {
		goto L
	}
M:
	if v != 0 {
		goto N
	}
O:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+72))
	O = ar
	goto A
L:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	goto M
N:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	goto O
g:
	if d == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if R&64 != 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	S = aA - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto c
	}
	if R&128 != 0 {
		goto P
	}
	Fn9443(m, d)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
c:
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if T != 0 {
		goto Q
	}
	U = 8590163
R:
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	Fn9221(m, l, 0, 2, 1, 12, 8576127, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto E
B:
	Fn9643(m, f, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto h
C:
	Q = 6
	goto D
P:
	Fn28045(m, d)
	a = m.M
	goto c
Q:
	U = T + 16
	goto R
}
func Fn7923(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, X, b, D, t, Y, j, Z, aa, E, ab, ac, ad, u, v, w int32
	var F, ae, k, l, af, ag, G, n, H, e, g, f, x, ah, ai, aj int32
	var y, ak, z, A, al, am, I, an, J, ao, K, o, L, ap, B, N int32
	var aq, ar, h, O, P, as, at, C, au, c, p, av, aw, i, ax, ay int32
	var az, Q, q, aA, aB, aC, R, S, aD, d, aE, aF, T, U, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, r, aO, aP, V, W, aQ int32
	s = 0
	X = m.G0
	b = X - 16
	m.G0 = b
	D = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(t) <= uint32(D) {
		goto k
	}
	j = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z == 4 {
		goto l
	}
	E = 1
	ab = Fn9553(m, j, b+12, E)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto f
	}
	u = j
	v = 9
	w = E
g:
	F = 0
	Fn9530(m, v, w, F, F, u)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
h:
	m.G0 = b + 16
	return
m:
	k = t - 1
	l = k << 2
	if 32769 <= uint32(l) {
		goto n
	}
	G = b - (l+15)&-16
	m.G0 = G
	n = G
o:
	H = l0 - -64
	e = H
	g = n
	f = 0
p:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if x == 7 {
		goto q
	}
	if x != 6 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z == 0 {
		goto d
	}
	A = z
s:
	al = *(*int32)(unsafe.Add(a, uint32(A)+12))
	am = Fn28022(m, A+16)
	a = m.M
	if al == am {
		goto d
	}
t:
	if f != 0 {
		goto u
	}
	I = 27
v:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if an == 6 {
		goto w
	}
	J = I
x:
	Fn9535(m, f+2, J, e)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	if uint32(l) < 32769 {
		goto h
	}
	Fn9443(m, n)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto h
k:
	Fn9529(m, 2, -1)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		u = s
		v = D
		w = s
		goto g
	}
a:
	return
f:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if ad&8 == 0 {
		goto m
	}
	u = j
	v = 10
	w = t
	goto g
l:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	goto f
n:
	af = Fn9490(m, l)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	n = af
	goto o
y:
	o = s
z:
	L = H + o<<4
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	switch ap - 1 {
	case 0:
		goto A
	default:
	case 6:
		goto B
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(n+o<<2)))
	aI = Fn7924(m, aG, aH)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	r = aI
C:
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	if aO != 0 {
		goto b
	}
	if r == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	aP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aP&64 != 0 {
		goto D
	}
	V = 262
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = V
	goto b
i:
	goto y
q:
	if f != 0 {
		goto F
	}
	if k == 1 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	Fn11881(m, 8682585, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
F:
	Fn9535(m, f+2, 5, e)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
d:
	K = f + 1
	if k != K {
		e = e + 16
		g = g + 4
		f = K
		goto p
	}
	goto i
r:
	if x == 1 {
		goto G
	}
	y = Fn9547(m, e, f+2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		A = y
		goto s
	}
	goto t
G:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto d
u:
	I = 5
	goto v
w:
	J = 16
	goto x
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	W = o + 1
	if W != k {
		o = W
		goto z
	}
	goto H
A:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aL = *(*int32)(unsafe.Add(a, _consts[120]))
	aM = Fn7924(m, aK, aL)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	r = aM
	goto C
B:
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if N == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(B)+16))
	h = ar
	O = N
I:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if P == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if P == 6 {
		goto J
	}
	C = Fn11650(m, h)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if C == 0 {
		d = 0
		goto c
	}
	c = C
	p = C
K:
	av = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aw = Fn28022(m, p+16)
	a = m.M
	if av != aw {
		goto L
	}
	q = Fn7924(m, as, p)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if c == 0 {
		d = q
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aB&64 != 0 {
		d = q
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	R = aC - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		d = q
		goto c
	}
	S = q
M:
	Fn9443(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = S
c:
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	if aE != 0 {
		goto b
	}
	if d == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aF&64 != 0 {
		goto N
	}
	T = 262
O:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T
	goto b
j:
	U = O - 1
	if U != 0 {
		h = h + (aq<<1&8 ^ 24)
		O = U
		goto I
	}
	goto e
J:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	c = 0
	p = at
	goto K
L:
	i = 0
	Fn9538(m, 2, 8540610, i)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if c == 0 {
		d = i
		goto c
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ay&64 != 0 {
		d = i
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = az - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q == 0 {
		S = i
		goto M
	}
	d = i
	goto c
N:
	T = 6
	goto O
D:
	V = 6
	goto E
}
func Fn8575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var o, c, b, V, W, X, C, p, Y, q, Z, r, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, D int32
	var at, au, av, aw, ax, E, ay, az, aA, aB, aC, j, aD, F, aE, aF int32
	var G, aG, H, s, t, aH, d, aI, aJ, I, aK, u, aL, aM, aN, aO int32
	var aP, J, aQ, k, aR, aS, e, f, aT, aU, K, g, L, N, v, w int32
	var l, x, aV, aW, O, aX, aY, P, Q, aZ, a0, a1, R, y, z, S int32
	var a2, a3, a4, a5, n, a6, a7, T, a8, a9, ba, A, h, bb, bc, bd int32
	var be, bf, bg, bh, U, bi, bj, B, bk, i int32
	_, _, _ = aB, aM, aR
	o = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if X == 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l8)+16))
	if q != 0 {
		goto i
	}
j:
	r = *(*int32)(unsafe.Add(a, _consts[121]))
	if r != 0 {
		goto k
	}
l:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+60))
	m.T0[ac].(func(*base.Module, int32))(m, c+-12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+64))
	m.T0[af].(func(*base.Module, int32))(m, c+-32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aj = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, l2, c+-12)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, l2, c+-32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 1 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 42
	Fn11872(m, 2, 8953143, c+-48)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)+696))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	m.T0[av].(func(*base.Module, int32, int32))(m, l2+692, 6)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	j = o
e:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	F = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if F != 0 {
		goto p
	}
q:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	G = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if G == 0 {
		e = j
		goto f
	}
	m.T0[G].(func(*base.Module, int32))(m, c+-32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	e = j
f:
	if e == 0 {
		goto r
	}
	f = l5 + 1
	if 32769 <= uint32(f) {
		goto s
	}
	K = b - (l5+16)&-16
	m.G0 = K
	g = K
t:
	if l5 != 0 {
		goto u
	}
v:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l5+g))) = uint8(L)
	if 2 <= uint32(f) {
		goto w
	}
	z = L
x:
	S = z + g
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	a3 = base.I32_rem_u_s(z, int32(20))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l6+a3))))
	a5 = a2 ^ a4
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(a5)
y:
	n = Fn15690(m, e)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	if uint32(n) <= uint32(l5+41) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	A = Fn28044(m, n)
	a = m.M
	h = Fn15715(m, e)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	bc = Fn15046(m, h)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc <= 0 {
		goto b
	}
	be = Fn16462(m, h, 4)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be <= 0 {
		goto b
	}
	bg = Fn15051(m, h, A, c+-32, g, f)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg <= 0 {
		goto b
	}
	U = A
A:
	Fn15712(m, h)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn15665(m, e)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	B = U
B:
	if uint32(f) < 32769 {
		i = B
		goto c
	}
	Fn9443(m, g)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	i = B
c:
	m.G0 = b - -64
	return i
h:
	C = l5 + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	p = Fn28044(m, C)
	a = m.M
	if l5 != 0 {
		goto C
	}
D:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l5+p))) = uint8(Y)
	i = p
	goto c
C:
	base.MemoryCopy(m, p, l4, l5)
	goto D
g:
	s = 0
	t = Fn9269(m, H, 8992232, 8, s, s)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if t == 0 {
		i = s
		goto c
	}
	d = Fn9257(m, t, -1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if d == 0 {
		k = o
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = Fn14356(m, d+16, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	u = Fn16214(m, I)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = Fn14297(m, I)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aO&64 != 0 {
		k = u
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	J = aP - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		k = u
		goto d
	}
	Fn9443(m, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	k = u
d:
	aR = Fn9235(m, t, 3)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	e = k
	goto f
i:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if Z != 0 {
		H = q
		goto g
	}
	goto j
k:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aa != 0 {
		H = r
		goto g
	}
	goto l
a:
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = 42
	Fn11872(m, 2, 8953184, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2)+696))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	m.T0[an].(func(*base.Module, int32, int32))(m, l2+692, 6)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	j = o
	goto e
E:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+48))
	E = Fn14356(m, D, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn16214(m, E)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn14297(m, E)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	j = az
	goto e
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if D != 0 {
		goto E
	}
	goto o
p:
	m.T0[F].(func(*base.Module, int32))(m, c+-12)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto q
r:
	i = 0
	goto c
s:
	aT = Fn9490(m, f)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	g = aT
	goto t
u:
	base.MemoryCopy(m, g, l4, l5)
	goto v
w:
	N = 1
	if uint32(f) <= uint32(N) {
		goto F
	}
	v = f
G:
	w = l6
	l = 0
H:
	x = l + g
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aW = base.I32_div_u_s(l, int32(20))
	O = w + aW*-20
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aY = aV ^ aX
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(aY)
	P = 1
	Q = x + P
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(O+P))))
	a1 = aZ ^ a0
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(a1)
	R = 2
	y = l + R
	if v&-2 != y {
		w = w + R
		l = y
		goto H
	}
	if v&1 == 0 {
		goto y
	}
	z = y
	goto x
F:
	v = N
	goto G
z:
	Fn15665(m, e)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	a8 = *(*int32)(unsafe.Add(a, uint32(T)+556))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	m.T0[a9].(func(*base.Module, int32, int32, int32, int32))(m, T, 2000, 9210829, 8751142)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	B = 0
	goto B
b:
	Fn28045(m, A)
	a = m.M
	U = 0
	goto A
}
func Fn8787(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, Y, k, b, c, l, Z, aa, ab, ac, ad, v, ae, n, w, o int32
	var x, af, ag, ah, ai, y, aj, ak, al, am, an, ao, ap, aq, ar, z int32
	var A, as, at, au, B, av, aw, ax, p, q, ay, az, C, aA, aB, aC int32
	var aD, aE, aF, e, D, E, F, r, aG, aH, G, aI, aJ, aK, H, I int32
	var aL, J, aM, K, s, h, L, N, O, P, Q, R, f, aN, aO, aP int32
	var aQ, S, aR, aS, aT, aU, aV, aW, aX, aY, aZ, T, a0, a1, a2, a3 int32
	var a4, a5, a6, t, u, g, a7, U, i, a8, j, a9, d, V, ba int32
	var bb, bc, bd, be, W, bf, bg, bh int64
	_ = aq
	X = m.G0
	m.G0 = X - 32
	Y = m.G0
	if Y < 0 {
		goto f
	}
	k = 1
	if l0 == 0 {
		d = k
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		d = k
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		d = k
		goto b
	}
	l = c + 692
	Z = *(*int32)(unsafe.Add(a, uint32(c)+696))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	m.T0[aa].(func(*base.Module, int32, int32))(m, l, 2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+856))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+160))
	v = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if v == 1 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	as = *(*int32)(unsafe.Add(a, uint32(A)+556))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.T0[at].(func(*base.Module, int32))(m, A)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+128))
	av = *(*int32)(unsafe.Add(a, uint32(B)+556))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	m.T0[aw].(func(*base.Module, int32))(m, B)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	q = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bc = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(p))) = bd
	be = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = be
	ay = *(*int32)(unsafe.Add(a, uint32(c)+700))
	switch ay {
	case 0, 2:
		goto h
	default:
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 2
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	if aA == 0 {
		goto i
	}
j:
	e = *(*int32)(unsafe.Add(a, uint32(c)+712))
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if D == 0 {
		f = e
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if e == E {
		f = e
		goto d
	}
	if uint32(e) < uint32(E) {
		goto k
	}
	H = e
	I = D
l:
	aL = *(*int32)(unsafe.Add(a, _consts[122]))
	J = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, I, H*24)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	K = *(*int32)(unsafe.Add(a, uint32(c)+712))
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(K) <= uint32(s) {
		f = K
		goto d
	}
	h = s*24 + 16
	L = s
	N = J
m:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(h+N-8))) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*uint8)(unsafe.Add(a, uint32(P+h))) = uint8(O)
	Q = L + 1
	R = *(*int32)(unsafe.Add(a, uint32(c)+712))
	if uint32(Q) < uint32(R) {
		h = h + 24
		L = Q
		N = P
		goto m
	}
	f = R
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	aN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = f
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aO&1 != 0 {
		goto n
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = aZ
c:
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+5)))
	if a0&16 != 0 {
		goto o
	}
	t = T
	u = v
p:
	if u != 0 {
		d = u
		goto b
	}
	g = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+700))
	if a7 != 0 {
		d = g
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if W == 0 {
		d = g
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if U != 1 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, _consts[124]))
	if i == 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a8 == 44 {
		goto e
	}
	bf = *(*int64)(unsafe.Add(a, uint32(i)+360))
	*(*int64)(unsafe.Add(a, uint32(i)+360)) = bf + W
e:
	if U == 0 {
		d = g
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+780))
	if j == 0 {
		d = g
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a9 == 44 {
		d = g
		goto b
	}
	bg = *(*int64)(unsafe.Add(a, uint32(j)+360))
	bh = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+360)) = bg + bh
	d = g
b:
	V = d
q:
	ba = m.G0
	m.G0 = ba + 32
	return V
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	w = *(*int32)(unsafe.Add(a, uint32(n)+556))
	o = *(*int32)(unsafe.Add(a, uint32(c)+128))
	x = *(*int32)(unsafe.Add(a, uint32(o)+520))
	if x != 0 {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	m.T0[ah].(func(*base.Module, int32))(m, n)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
s:
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aj = *(*int32)(unsafe.Add(a, uint32(y)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	m.T0[ak].(func(*base.Module, int32))(m, y)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+40))
	an = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bb = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = bb
	ao = *(*int32)(unsafe.Add(a, uint32(c)+696))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.T0[ap].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	goto c
r:
	af = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.T0[af].(func(*base.Module, int32, int32, int32, int32))(m, n, x, o+513, o)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto s
h:
	az = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	V = 0
	goto q
i:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+856))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+164))
	aD = m.T0[aC].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aD
	goto j
k:
	F = e
	r = e * 24
t:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn11805(m, aG+r)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	G = F + 1
	aI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(G) < uint32(aI) {
		F = G
		r = r + 24
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+712))
	H = aK
	I = aJ
	goto l
n:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+4)))
	if aQ&64 == 0 {
		aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		aX = *(*int32)(unsafe.Add(a, uint32(aW)+16))
		*(*int32)(unsafe.Add(a, uint32(b)+648)) = aX
		goto c
	}
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+645)) = uint8(S)
	aR = *(*int32)(unsafe.Add(a, uint32(c)+696))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	m.T0[aS].(func(*base.Module, int32, int32))(m, l, S)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = aV
	goto c
o:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+156))
	m.T0[a2].(func(*base.Module, int32))(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn8787(m, l0, l0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	t = a6
	u = a4
	goto p
}
func Fn8907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ac, b, n, ad, ae, af, s, B, C, ag, h, ah, o, ai, D, E int32
	var aj, p, ak, t, F, al, am, an, i, ao, ap, G, aq, ar, as, j int32
	var at, au, H, I, av, q, J, K, k, aw, ax, ay, az, L, aA, N int32
	var O, u, v, w, aB, P, x, aC, aD, Q, aE, R, S, y, T, aF int32
	var aG, z, aH, U, c, e, aI, aJ, aK, l, aL, aM, g, aN, V, W int32
	var X, Y, aO, aP, A, Z, aQ, f, aR, aS, aT, aU, aV, aW, r, aa int32
	var aX, ab, aY, d int32
	_, _ = ax, aC
	ac = m.G0
	b = ac - 4112
	m.G0 = b
	n = l2 + l3
	if base.I32_popcnt(l5) != 1 {
		goto e
	}
	if l5&15 == 0 {
		goto e
	}
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if ad == 1 {
		goto i
	}
j:
	s = 0
	*(*uint8)(unsafe.Add(a, _consts[125])) = uint8(s)
	if l1 != 0 {
		goto k
	}
	B = s
l:
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	d = s
b:
	m.G0 = b + 4112
	return d
e:
	C = -1
	if l1 == 0 {
		d = C
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ag == 0 {
		d = C
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = 0
	h = Fn9499(m, l1+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	o = h
m:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ai == 0 {
		goto d
	}
	D = 58
	E = Fn28014(m, o, D)
	a = m.M
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aj == D {
		goto n
	}
	p = 0
o:
	if p != 0 {
		goto p
	}
	t = 0
q:
	F = 0
	al = Fn8908(m, o, b, F, F, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto r
	}
	aq = Fn8909(m, b, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto s
	}
	Fn9443(m, h)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	if j == 0 {
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if at&64 != 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	H = au - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto c
	}
	I = j
t:
	Fn9443(m, I)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = -1
	goto b
i:
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn9443(m, ae)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		goto j
	}
a:
	return 0
k:
	B = l1 + 16
	goto l
c:
	d = -1
	goto b
d:
	Fn9443(m, h)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	if z != 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[120]))
	f = aQ
f:
	aR = Fn9499(m, f+16)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if aT == 1 {
		goto v
	}
w:
	aW = 1
	*(*uint8)(unsafe.Add(a, _consts[125])) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	r = 0
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aa&64 != 0 {
		d = r
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = aX - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		d = r
		goto b
	}
	if aa&128 != 0 {
		goto x
	}
	Fn9443(m, f)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	d = r
	goto b
n:
	p = E
	goto o
p:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ak)
	t = p + 1
	goto q
s:
	q = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	if q == 0 {
		goto y
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if K == 0 {
		goto z
	}
	k = K + 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	if uint32(aw) <= uint32(k) {
		goto A
	}
	L = q
B:
	aA = 58
	*(*uint8)(unsafe.Add(a, uint32(L+k+15))) = uint8(aA)
	N = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = k
	O = N
	u = k
C:
	v = Fn28022(m, b)
	a = m.M
	w = u + v
	aB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	if uint32(w) < uint32(aB) {
		R = O
		S = u
		y = v
		T = w
		goto D
	}
	P = v
	x = w
E:
	aC = Fn11745(m, b+4104, x, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	aE = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = Q
	S = aE
	y = P
	T = x
D:
	if y != 0 {
		goto F
	}
G:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = T
	if t != 0 {
		o = t
		goto m
	}
	goto d
r:
	Fn9443(m, h)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	if i == 0 {
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ao&64 != 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	G = ap - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G == 0 {
		I = i
		goto t
	}
	goto c
y:
	J = Fn28022(m, b)
	a = m.M
	P = J
	x = J
	goto E
z:
	O = q
	u = 0
	goto C
A:
	ax = Fn11745(m, b+4104, k, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	L = az
	goto B
F:
	base.MemoryCopy(m, R+S+16, b, y)
	goto G
u:
	aH = *(*int32)(unsafe.Add(a, uint32(z)+12))
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(z+aH)+16)) = uint8(U)
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	if c != 0 {
		goto H
	}
	Z = U
I:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = 0
	f = Z
	goto f
H:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	if uint32(aI) <= uint32(e) {
		goto J
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aJ&64 != 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if aK != 1 {
		goto g
	}
	l = Fn9495(m, c, 1, e, 24)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	aM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aM & -513
	A = l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = e
	Z = A
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = 0
	f = c
	goto f
g:
	g = Fn9490(m, e&-8+24)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(V) {
		goto K
	}
	W = V
L:
	X = W + 1
	if X != 0 {
		goto M
	}
N:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aO&64 != 0 {
		A = g
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aP - 1
	A = g
	goto h
K:
	W = e
	goto L
M:
	Y = 16
	base.MemoryCopy(m, g+Y, c+Y, X)
	goto N
v:
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn9443(m, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto w
x:
	Fn28045(m, f)
	a = m.M
	d = r
	goto b
}
func Fn9961(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, D, s, i, t, j, k, E, u, F, c, l, G, b, H, v int32
	var w, I, J, n, o, K, x, p, y, e, f, L, z, N, O, A int32
	var q, B, r, g, P, C, Q, h int32
	var R, S, T int64
	_ = I
	d = 0
	if l1 != 24 {
		h = d
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[128]))
	if D == 0 {
		h = d
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l0)))
	S = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	T = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if R^5497013113154920287|(S^6869199174917640773)|(T^6872304213117257295) != 0 {
		h = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[129]))
	if s != 0 {
		c = s
		goto b
	}
	i = 0
	t = *(*int32)(unsafe.Add(a, _consts[128]))
	if t == i {
		c = i
		goto b
	}
	j = t
g:
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k != 0 {
		goto h
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if u != 0 {
		j = u
		goto g
	}
	c = i
b:
	if c != 0 {
		goto j
	}
	l = 9007246
k:
	G = Fn28022(m, l)
	a = m.M
	b = Fn9857(m, 23143392, 24, l, G, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[130]))
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w == 0 {
		goto l
	}
	n = w
m:
	o = *(*int32)(unsafe.Add(a, uint32(v)+16))
	K = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = *(*int32)(unsafe.Add(a, uint32(o+(K|n)<<2)))
	if x == -1 {
		goto n
	}
	p = x + o
	y = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if y == b {
		r = p
		goto e
	}
	e = p
	f = y
o:
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if L != n {
		goto c
	}
	if f == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z != N {
		goto c
	}
	O = Fn28009(m, f+16, b+16, z)
	a = m.M
	if O == 0 {
		r = e
		goto e
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if A == -1 {
		goto p
	}
	q = A + o
	B = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if B != b {
		e = q
		f = B
		goto o
	}
	r = q
e:
	g = r
f:
	if g != 0 {
		goto q
	}
	C = d
r:
	Fn9443(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	h = C
a:
	return h
s:
	F = *(*int32)(unsafe.Add(a, uint32(k)+104))
	c = F
	goto b
h:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if E != 1 {
		goto s
	}
	goto i
j:
	l = c + 16
	goto k
d:
	return 0
l:
	I = Fn11774(m, b)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = J
	goto m
n:
	g = 0
	goto f
p:
	g = 0
	goto f
q:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	C = P
	goto r
}
func Fn10460(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, p, q, K, L, c, b, i, N, O, P, Q, r, R, S, T int32
	var f, U, V, W, X, h, Y, s, t, u, Z, d, j, k, aa, v int32
	var ab, ac, g, ad, ae, af, w, ag, ah, ai, aj, ak, l, e, al, x int32
	var am, an, ao, ap, n, aq, ar, as, at, y, au, av, aw, ax, ay, az int32
	var o, aA, aB, aC, aD, z, aE, aF, A, aG, aH, aI, aJ, B, aK, aL int32
	var C, aM, D, aN, E, aO, aP, F, aQ, aR int32
	var aS, aT, G, H, I float64
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + p
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if K == 0 {
		goto h
	}
	c = q
i:
	b = l0 + J
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	switch i - 4 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t == 10 {
		goto m
	}
	d = c
	j = t
n:
	if j&255 == i {
		goto o
	}
	if i == 7 {
		goto p
	}
	av = *(*int32)(unsafe.Add(a, _consts[131]))
	aw = Fn11606(m, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch ay - 1 {
	case 0:
		goto b
	default:
	case 4:
		goto q
	case 6:
		goto r
	}
e:
	A = Fn11261(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(aH)+24)) = A
	aI = *(*int32)(unsafe.Add(a, _consts[132]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+76))
	B = Fn11292(m, A, aJ, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if aL == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aM + 1
b:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	return aR + 28
h:
	Fn10105(m, p, l0)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		c = 25638056
		goto i
	}
a:
	return 0
l:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if T == 6 {
		goto s
	}
	W = Fn11655(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	h = W
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if Y&64 != 0 {
		goto t
	}
	s = 262
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	goto b
k:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if R == 5 {
		goto v
	}
	aT = Fn11654(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	G = aT
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(b))) = G
	goto b
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if N == 4 {
		goto x
	}
	P = Fn11642(m, c, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = P
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	goto b
x:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	r = O
	goto y
v:
	aS = *(*float64)(unsafe.Add(a, uint32(c)))
	G = aS
	goto w
s:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if U&64 != 0 {
		h = f
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = V + 1
	h = f
	goto f
t:
	s = 6
	goto u
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	d = u + 8
	j = Z
	goto n
o:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if v&65280 == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ab + 1
	goto b
c:
	D = Fn11261(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	E = Fn11307(m, D, 0, d)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(E)+9)))
	if aP == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aQ + 1
	goto b
p:
	switch j&255 - 1 {
	case 0:
		goto z
	default:
		goto c
	case 4:
		goto A
	case 7:
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ae = *(*int32)(unsafe.Add(a, _consts[133]))
	if ad == ae {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if af != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(w)+100))
	if ag != 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)+56))
	if ah != 2075 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ai&-1073741824 == 1073741824 {
		goto d
	}
	aj = Fn11543(m, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(b))) = 23161624
	goto b
A:
	H = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(H, H) != 0 {
		goto c
	}
	Fn11645(m, 7)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
d:
	l = 1
	e = Fn11596(m, d, l)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 7
		*(*int32)(unsafe.Add(a, uint32(b))) = 23161624
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	am = *(*int32)(unsafe.Add(a, uint32(x)+16))
	an = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if an != 0 {
		n = l
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if ao != 23223184 {
		n = l
		goto g
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	n = int32(uint32(ap&32) >> 5)
g:
	aq = Fn11351(m, e, n)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if as&64 != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	y = at - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto b
	}
	Fn11322(m, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
q:
	I = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(I, I) != 0 {
		goto e
	}
	Fn11645(m, 8)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto e
r:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	o = Fn11350(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aB&64 != 0 {
		goto B
	}
	z = o
C:
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(aE)+24)) = z
	goto b
B:
	aC = Fn11286(m, o)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	z = aC
	goto C
}
func Fn10543(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, f, F, d, s, af, G, ag, l, ah, ai, aj, ak, t, H, al int32
	var n, am, I, an, b, ao, h, J, g, u, q, ap, v, w, k, K int32
	var x, L, y, N, z, O, P, Q, A, aq, R, B, S, T, r, ar int32
	var i, as, at, au, o, C, av, aw, ax, ay, az, U, aA, aB, aC, aD int32
	var p, aE, aF, aG, aH, aI, aJ, j, aK, aL, V, aM, aN, aO, aP, aQ int32
	var W, aR, X, aS, aT, e, Y, aU, aV, aW, aX, aY, D, aZ, Z, a0 int32
	var aa, a1, a2, a3, ab int32
	var a4 int64
	var c, ac, E, ad float64
	_, _ = aG, aW
	ae = m.G0
	f = ae - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + F
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if af&1 != 0 {
		goto j
	}
	if s != 0 {
		goto k
	}
	Fn10105(m, F, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	t = 25638056
	H = ak
l:
	if H&255 == 10 {
		goto m
	}
	n = t
n:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if am == 0 {
		b = n
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = an + 1
	b = n
f:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + ao
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if J != 6 {
		goto o
	}
	g = *(*int32)(unsafe.Add(a, uint32(h)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < u {
		p = g
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if u <= 47 {
		goto p
	}
q:
	v = g + 16
	w = f + 12
	k = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	x = base.B2i32(K == 45)
	L = v + x
	y = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	if base.B2i32(y == 48)&base.B2i32(2 <= uint32(q)) != 0 {
		i = k
		goto c
	}
	N = q - x
	if 10 < N {
		i = k
		goto c
	}
	if base.B2i32(N == 10)&base.B2i32(51 <= y) != 0 {
		i = k
		goto c
	}
	z = y - 48
	*(*int32)(unsafe.Add(a, uint32(w))) = z
	if K == 45 {
		goto r
	}
	O = 1
s:
	if q != O {
		goto t
	}
	r = z
u:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ar == 45 {
		goto v
	}
	if r < 0 {
		i = k
		goto c
	}
w:
	i = 1
c:
	if i == 0 {
		p = g
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Y = as
x:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(l0+aU)))
	aW = Fn11310(m, aV, Y, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
e:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = l0 + aY
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+9)))
	if aZ == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	a0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	Fn11804(m, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
g:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = a3 + 28
y:
	m.G0 = f + 16
	return ab
j:
	switch s {
	case 0:
		goto z
	default:
	case 10:
		goto A
	}
B:
	l = Fn9465(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	a4 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ai
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = a4
	b = d
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto B
A:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
	b = d
	goto f
a:
	return 0
k:
	t = d
	H = s
	goto l
m:
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	n = al + 8
	goto n
b:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	Y = e
	goto x
C:
	Fn10548(m, h)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aQ == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	aR = *(*int32)(unsafe.Add(a, uint32(W)))
	X = aR - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	if X != 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto e
D:
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	Fn11872(m, 2, 9243495, f)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	e = aO
	goto b
E:
	e = 1
	goto b
F:
	e = 0
	goto b
G:
	c = *(*float64)(unsafe.Add(a, uint32(h)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(c)<<1) {
		goto H
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto I
	}
	j = base.I32_trunc_sat_f64_s(c)
h:
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		e = j
		goto b
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		e = j
		goto b
	}
	if base.F64_eq(c, base.F64_convert_i32_s(j)) != 0 {
		e = j
		goto b
	}
	Fn11652(m, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	e = j
	goto b
d:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l0+aE)))
	aG = Fn11293(m, aF, p, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto e
J:
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C&65280 != 0 {
		goto K
	}
L:
	Fn11872(m, 8192, 8941596, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	if ay != 0 {
		goto M
	}
	aD = *(*int32)(unsafe.Add(a, _consts[120]))
	p = aD
	goto d
N:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	e = at
	goto b
o:
	switch J - 1 {
	case 0:
		goto J
	case 1:
		goto F
	case 2:
		goto E
	case 3:
		goto N
	case 4:
		goto G
	default:
		goto C
	case 8:
		goto D
	}
p:
	if u != 45 {
		p = g
		goto d
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((ap-58)&255) < 246 {
		p = g
		goto d
	}
	goto q
r:
	O = 2
	goto s
t:
	P = x ^ -1 + q
	Q = z
	A = L + 1
O:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	R = (aq - 48) & 255
	if 9 < uint32(R) {
		i = k
		goto c
	}
	B = Q*10 + R
	*(*int32)(unsafe.Add(a, uint32(w))) = B
	S = 1
	T = P - S
	if T != 0 {
		P = T
		Q = B
		A = A + S
		goto O
	}
	r = B
	goto u
v:
	if r-1 < 0 {
		i = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0 - r
	goto w
K:
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = av + 1
	goto L
M:
	if C&65280 == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	U = az - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
i:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = aC
	goto y
H:
	Fn11653(m, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	j = 0
	goto h
I:
	Fn11653(m, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	ac = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), ac)), c)
	if base.F64_lt(E, float64(0)) != 0 {
		goto P
	}
	ad = E
Q:
	j = base.I32_trunc_sat_f64_u(ad)
	goto h
P:
	ad = base.F64_add(base.F64_ceil(E), ac)
	goto Q
}
func Fn10796(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, j, aj, c, B, k, C, ak, al, am, D, an, E, ao, F, G int32
	var l, ap, aq, H, r, s, ar, as, at, au, I, J, av, aw, ax, ay int32
	var az, i, t, K, aA, L, u, N, n, o, aB, O, aC, aD, P, v int32
	var Q, w, x, e, R, aE, y, S, aF, aG, g, T, aH, U, aI, aJ int32
	var V, W, aK, aL, aM, X, Y, aN, b, Z, aO, aP, aa, ab, z, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, d, a0, h, a1, a2, ac, a3 int32
	var ad, a4, a5, ae, af, a6, a7, a8, ag, ah, a9, p, q, ba, bb int32
	var A, bc, ai float64
	_, _, _, _ = aI, aL, a4, a7
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aj == 7 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if au == 1 {
		goto p
	}
	I = 0
q:
	J = f + I
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if av&1 == 0 {
		goto r
	}
	ay = Fn10799(m, j, J, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	h = ay
f:
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	if a1 == 0 {
		goto s
	}
t:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	return a2
d:
	ba = Fn10127(m, l0, q)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	return ba
e:
	return p
s:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ac != 18 {
		goto u
	}
	if h != 0 {
		goto v
	}
	a4 = 25493620
	a5 = *(*int32)(unsafe.Add(a, _consts[135]))
	ae = a5 - 1
	*(*int32)(unsafe.Add(a, _consts[135])) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ae == 0 {
		goto w
	}
x:
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if a6 == 1 {
		q = af
		goto d
	}
	p = af
	goto e
g:
	R = 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aE&R == 0 {
		goto y
	}
	if e == 0 {
		h = R
		goto f
	}
	b = e
z:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Z != 10 {
		goto A
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	b = a0 + 8
	goto z
B:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(t+(K|aA)<<2)))
	if L == -1 {
		goto C
	}
	u = L + t
	N = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if N == i {
		w = u
		goto k
	}
	n = u
	o = N
D:
	aB = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aB != K {
		goto h
	}
	if o == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if O != aC {
		goto h
	}
	aD = Fn28009(m, o+16, i+16, O)
	a = m.M
	if aD == 0 {
		w = n
		goto k
	}
h:
	P = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if P == -1 {
		goto E
	}
	v = P + t
	Q = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if Q != i {
		n = v
		o = Q
		goto D
	}
	w = v
k:
	x = w
l:
	e = x
	goto g
o:
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if B == 6 {
		goto B
	}
	if B == 4 {
		goto F
	}
	ar = Fn10797(m, c, f, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	if at != 0 {
		goto t
	}
	e = ar
	goto g
F:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	C = 0
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ak&4 != 0 {
		goto G
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E+(ao|k)<<2)))
	if F == -1 {
		r = C
		goto i
	}
	G = F
H:
	l = G + E
	ap = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ap != k {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if aq != 0 {
		goto m
	}
	s = l
n:
	e = s
	goto g
i:
	s = r
	goto n
G:
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(k) < uint32(al) {
		goto I
	}
J:
	s = 0
	goto n
I:
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = am + k<<4
	an = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if an != 0 {
		r = D
		goto i
	}
	goto J
K:
	r = C
	goto i
m:
	H = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if H != -1 {
		G = H
		goto H
	}
	goto K
b:
	return 0
p:
	I = 16
	goto q
r:
	aw = Fn10798(m, j, J, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	h = aw
	goto f
C:
	x = 0
	goto l
E:
	x = 0
	goto l
y:
	y = 0
	if e == y {
		g = y
		goto j
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if uint32(S) < 2 {
		g = y
		goto j
	}
	if S != 10 {
		g = 1
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+16)))
	g = base.B2i32(aG != 1)
j:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if T != 18 {
		goto L
	}
	if g != 0 {
		goto M
	}
	aI = 25493620
	aJ = *(*int32)(unsafe.Add(a, _consts[135]))
	V = aJ - 1
	*(*int32)(unsafe.Add(a, _consts[135])) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if V == 0 {
		goto N
	}
O:
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if aK != 1 {
		p = W
		goto e
	}
	q = W
	goto d
P:
	if g == 0 {
		goto Q
	}
	aL = 25493620
	aM = *(*int32)(unsafe.Add(a, _consts[135]))
	X = aM - 1
	*(*int32)(unsafe.Add(a, _consts[135])) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if X == 0 {
		goto R
	}
S:
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if aN == 1 {
		q = Y
		goto d
	}
	p = Y
	goto e
L:
	if T == 34 {
		goto P
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g != 0 {
		goto T
	}
	U = 2
U:
	*(*int32)(unsafe.Add(a, uint32(l0+aH)+8)) = U
	return l1 + 28
T:
	U = 3
	goto U
M:
	return l1 + 56
N:
	*(*int32)(unsafe.Add(a, _consts[135])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto O
Q:
	return l1 + 56
R:
	*(*int32)(unsafe.Add(a, _consts[135])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto S
V:
	h = d ^ 1
	goto f
A:
	switch Z - 3 {
	case 0:
		goto c
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto aa
	case 6:
		goto ab
	default:
	}
ac:
	d = 0
a:
	goto V
ab:
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	d = base.B2i32(aZ != 0)
	goto a
ad:
	aW = Fn11669(m, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	d = aW
	goto a
c:
	d = 1
	goto a
aa:
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if aV != 3283 {
		goto ad
	}
	goto c
Z:
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+24))
	d = base.B2i32(aS != 0)
	goto a
Y:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if 1 < uint32(ab) {
		goto c
	}
	z = 0
	if ab == z {
		d = z
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	if aQ != 48 {
		goto c
	}
	d = z
	goto a
X:
	A = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(A, A) != 0 {
		goto ae
	}
	ai = A
af:
	if base.F64_ne(ai, float64(0)) != 0 {
		goto c
	}
	goto ac
W:
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	d = base.B2i32(aO != 0)
	goto a
ae:
	Fn11645(m, 18)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)))
	ai = bc
	goto af
ag:
	if h == 0 {
		goto ah
	}
	a7 = 25493620
	a8 = *(*int32)(unsafe.Add(a, _consts[135]))
	ag = a8 - 1
	*(*int32)(unsafe.Add(a, _consts[135])) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ag == 0 {
		goto ai
	}
aj:
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if a9 == 1 {
		q = ah
		goto d
	}
	p = ah
	goto e
u:
	if ac == 34 {
		goto ag
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h != 0 {
		goto ak
	}
	ad = 2
al:
	*(*int32)(unsafe.Add(a, uint32(l0+a3)+8)) = ad
	return l1 + 28
ak:
	ad = 3
	goto al
v:
	return l1 + 56
w:
	*(*int32)(unsafe.Add(a, _consts[135])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto x
ah:
	return l1 + 56
ai:
	*(*int32)(unsafe.Add(a, _consts[135])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto aj
}
func Fn10804(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aL, l, aM, w, aN, o, aO, b, j, U, c, x, p, aP, y, z int32
	var k, V, A, W, B, X, C, Y, Z, aa, D, aQ, ab, E, ac, ad int32
	var q, aR, h, r, ae, aS, aT, aU, af, aV, ag, aW, ah, ai, s, aX int32
	var aY, aj, F, G, n, ak, aZ, a0, a1, al, a2, am, a3, an, ao, t int32
	var a4, a5, ap, H, I, a6, a7, a8, a9, aq, ba, bb, J, K, bc, ar int32
	var L, as, u, v, bd, at, be, bf, au, N, av, O, P, g, aw, bg int32
	var Q, ax, bh, bi, d, ay, bj, bk, az, aA, R, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, f, bv, bw, bx, by, bz, bA, e, bB, S, bC int32
	var aB, bD, aC, bE, bF, bG, bH, aD, bI, aE, bJ, bK, aF, aG, bL, bM int32
	var bN, aH, aI, bO, aJ, bP, bQ, i int32
	var T, bR, aK float64
	_, _, _ = ba, bJ, bM
	aL = m.G0
	l = aL - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = l0 + aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + aN
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if aO == 7 {
		goto t
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bw&1 == 0 {
		goto u
	}
	bz = Fn10799(m, o, w, l0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto c
	}
	e = bz
a:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = l0 + bB
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(S)+9)))
	if bC == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(S)))
	bD = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bD - 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	if aC != 0 {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	Fn11804(m, bE)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto c
	}
l:
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	if bG != 0 {
		goto v
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aD != 18 {
		goto w
	}
	if e != 0 {
		goto x
	}
	bJ = 25493620
	bK = *(*int32)(unsafe.Add(a, _consts[135]))
	aF = bK - 1
	*(*int32)(unsafe.Add(a, _consts[135])) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aF == 0 {
		goto y
	}
z:
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if bL == 1 {
		aJ = aG
		goto m
	}
	i = aG
d:
	m.G0 = l + 16
	return i
t:
	b = *(*int32)(unsafe.Add(a, uint32(o)))
	j = w
A:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if U != 6 {
		goto B
	}
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	x = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	if 57 < x {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x <= 47 {
		goto C
	}
D:
	y = c + 16
	z = l + 12
	k = 0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	A = base.B2i32(V == 45)
	W = y + A
	B = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	if base.B2i32(B == 48)&base.B2i32(2 <= uint32(p)) != 0 {
		h = k
		goto e
	}
	X = p - A
	if 10 < X {
		h = k
		goto e
	}
	if base.B2i32(X == 10)&base.B2i32(51 <= B) != 0 {
		h = k
		goto e
	}
	C = B - 48
	*(*int32)(unsafe.Add(a, uint32(z))) = C
	if V == 45 {
		goto E
	}
	Y = 1
F:
	if p != Y {
		goto G
	}
	q = C
H:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aR == 45 {
		goto I
	}
	if q < 0 {
		h = k
		goto e
	}
J:
	h = 1
e:
	if h == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ae = 0
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aS&4 != 0 {
		goto K
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+(aW|r)<<2)))
	if ah == -1 {
		F = ae
		goto h
	}
	ai = ah
L:
	s = ai + ag
	aX = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aX != r {
		goto n
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if aY != 0 {
		goto n
	}
	G = s
o:
	g = G
i:
	aw = 1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bg&aw == 0 {
		goto M
	}
	if g == 0 {
		e = aw
		goto a
	}
	d = g
N:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ay != 10 {
		goto O
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	d = bv + 8
	goto N
f:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aq == 0 {
		goto P
	}
	J = aq
Q:
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(K+(bc|J)<<2)))
	if ar == -1 {
		goto R
	}
	L = ar + K
	as = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if as == c {
		O = L
		goto p
	}
	u = L
	v = as
S:
	bd = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bd != J {
		goto j
	}
	if v == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)+12))
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if at != be {
		goto j
	}
	bf = Fn28009(m, v+16, c+16, at)
	a = m.M
	if bf == 0 {
		O = u
		goto p
	}
j:
	au = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if au == -1 {
		goto T
	}
	N = au + K
	av = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if av != c {
		u = N
		v = av
		goto S
	}
	O = N
p:
	P = O
q:
	g = P
	goto i
U:
	a7 = Fn10797(m, b, j, l0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	if a9 == 0 {
		g = a7
		goto i
	}
	e = 0
	goto a
V:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	j = a6 + 8
	goto A
W:
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = n
	ak = 0
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aZ&4 != 0 {
		goto X
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = *(*int32)(unsafe.Add(a, uint32(am+(a3|n)<<2)))
	if an == -1 {
		H = ak
		goto k
	}
	ao = an
Y:
	t = ao + am
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if a4 != n {
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if a5 != 0 {
		goto r
	}
	I = t
s:
	g = I
	goto i
B:
	switch U - 4 {
	case 0:
		goto W
	default:
		goto U
	case 6:
		goto V
	}
C:
	if x != 45 {
		goto f
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if uint32((aP-58)&255) < 246 {
		goto f
	}
	goto D
E:
	Y = 2
	goto F
G:
	Z = A ^ -1 + p
	aa = C
	D = W + 1
Z:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ab = (aQ - 48) & 255
	if 9 < uint32(ab) {
		h = k
		goto e
	}
	E = aa*10 + ab
	*(*int32)(unsafe.Add(a, uint32(z))) = E
	ac = 1
	ad = Z - ac
	if ad != 0 {
		Z = ad
		aa = E
		D = D + ac
		goto Z
	}
	q = E
	goto H
I:
	if q-1 < 0 {
		h = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 0 - q
	goto J
h:
	G = F
	goto o
K:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(r) < uint32(aT) {
		goto aa
	}
ab:
	G = 0
	goto o
aa:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	af = aU + r<<4
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(af)+8)))
	if aV != 0 {
		F = af
		goto h
	}
	goto ab
ac:
	F = ae
	goto h
n:
	aj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aj != -1 {
		ai = aj
		goto L
	}
	goto ac
k:
	I = H
	goto s
X:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(n) < uint32(a0) {
		goto ad
	}
ae:
	I = 0
	goto s
ad:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	al = a1 + n<<4
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+8)))
	if a2 != 0 {
		H = al
		goto k
	}
	goto ae
af:
	H = ak
	goto k
r:
	ap = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ap != -1 {
		ao = ap
		goto Y
	}
	goto af
c:
	return 0
P:
	ba = Fn11774(m, c)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = bb
	goto Q
R:
	P = 0
	goto q
T:
	P = 0
	goto q
M:
	Q = 0
	if g == Q {
		e = Q
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if uint32(ax) < 2 {
		e = Q
		goto a
	}
	if ax != 10 {
		e = 1
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+16)))
	e = base.B2i32(bi != 1)
	goto a
O:
	switch ay - 3 {
	case 0:
		goto g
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
	default:
	}
am:
	f = 0
b:
	e = f ^ 1
	goto a
al:
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	f = base.B2i32(bu != 0)
	goto b
ak:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if bq == 3283 {
		goto an
	}
	br = Fn11669(m, d)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto c
	}
	f = br
	goto b
aj:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+24))
	f = base.B2i32(bn != 0)
	goto b
g:
	f = 1
	goto b
ai:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if 1 < uint32(aA) {
		goto g
	}
	R = 0
	if aA == R {
		f = R
		goto b
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(az)+16)))
	if bl == 48 {
		f = R
		goto b
	}
	goto g
ah:
	T = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_ne(T, T) != 0 {
		goto ao
	}
	aK = T
ap:
	if base.F64_ne(aK, float64(0)) != 0 {
		goto g
	}
	goto am
ag:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	f = base.B2i32(bj != 0)
	goto b
ao:
	Fn11645(m, 18)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto c
	}
	bR = *(*float64)(unsafe.Add(a, uint32(d)))
	aK = bR
	goto ap
an:
	f = 1
	goto b
u:
	bx = Fn10798(m, o, w, l0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	e = bx
	goto a
v:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = bH
	goto d
m:
	bP = Fn10127(m, l0, aJ)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto c
	}
	i = bP
	goto d
aq:
	if e == 0 {
		goto ar
	}
	bM = 25493620
	bN = *(*int32)(unsafe.Add(a, _consts[135]))
	aH = bN - 1
	*(*int32)(unsafe.Add(a, _consts[135])) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aH == 0 {
		goto as
	}
at:
	bO = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if bO != 1 {
		i = aI
		goto d
	}
	aJ = aI
	goto m
w:
	if aD == 34 {
		goto aq
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto au
	}
	aE = 2
av:
	*(*int32)(unsafe.Add(a, uint32(l0+bI)+8)) = aE
	i = l1 + 28
	goto d
au:
	aE = 3
	goto av
x:
	i = l1 + 56
	goto d
y:
	*(*int32)(unsafe.Add(a, _consts[135])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto z
ar:
	i = l1 + 56
	goto d
as:
	*(*int32)(unsafe.Add(a, _consts[135])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto at
}
func Fn11310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, U, p, q, V, r, W, X, Y, e, Z, aa, ab, ac, ad, b int32
	var ae, af, ag, ah, ai, aj, ak, j, al, am, s, an, ao, ap, c, aq int32
	var ar, as, at, t, u, v, k, w, au, x, av, y, z, h, aw, ax int32
	var A, ay, az, aA, B, C, D, f, aB, E, aC, aD, aE, F, G, aF int32
	var aG, aH, aI, H, I, J, K, L, l, N, O, P, Q, R, aJ, aK int32
	var aL, aM, i, S, aN, aO, aP, aQ, n, g, o, aR int32
	var d int64
	_, _, _, _ = X, aa, ac, az
	T = m.G0
	m.G0 = T - 32
	U = m.G0
	if U < 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p&4 != 0 {
		goto j
	}
	if p&8 != 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(x+(av|l1)<<2)))
	if y != -1 {
		goto l
	}
m:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(ay) < uint32(au) {
		goto b
	}
	az = Fn11295(m, l0, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = B * 24
	f = C + D
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = (aB | l1) << 2
	aC = *(*int32)(unsafe.Add(a, uint32(C+E)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aD+E))) = D
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aE <= l1 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aF + 1
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	n = aG
	g = f
	o = aH
d:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	aR = m.G0
	m.G0 = aR + 32
	return g
i:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if S != 0 {
		goto p
	}
f:
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	n = aO
	g = i
	o = aP
	goto d
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = l1 << 4
	J = H + I
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(K) < uint32(l1) {
		goto q
	}
r:
	Q = 1
	R = l1 + Q
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = R
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aJ + Q
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aM
	n = aK
	g = J
	o = aL
	goto d
j:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) < uint32(q) {
		goto s
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(e) {
		goto c
	}
	if uint32(e) <= uint32(int32(uint32(l1)>>1)) {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(Z) <= uint32(int32(uint32(e)>>1)) {
		goto g
	}
	aa = Fn11267(m, l0, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
s:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = V + l1<<4
	W = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if W != 0 {
		i = r
		goto e
	}
	X = Fn11274(m, l0, 0)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		goto b
	}
a:
	return 0
g:
	if uint32(e) <= uint32(q) {
		goto t
	}
u:
	ac = Fn11274(m, l0, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e << 1
	goto u
k:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(b) {
		goto v
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if an&128 != 0 {
		goto w
	}
	if b == 8 {
		goto x
	}
	as = Fn9490(m, b<<5)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	t = as
y:
	u = 0
	v = u - b<<1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16
	k = b << 3
	w = t + k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w
	if k == u {
		goto b
	}
	base.MemoryFill(m, w+v<<2, int32(255), k)
	goto b
v:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ae&128 != 0 {
		goto z
	}
	if b == 8 {
		goto A
	}
	aj = Fn9490(m, b<<4|8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	j = aj
h:
	al = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(al)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = j - am<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(s-8))) = -1
	goto c
z:
	af = Fn9441(m, b<<4|8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	j = af
	goto h
A:
	ah = Fn9474(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	j = ah
	goto h
w:
	ao = Fn9441(m, b<<5)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	t = ao
	goto y
x:
	c = Fn9477(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -16
	ar = 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ar)
	d = -1
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c - -64
	goto b
l:
	z = y
B:
	h = z + x
	aw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if l1 == aw {
		goto C
	}
D:
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if A != -1 {
		z = A
		goto B
	}
	goto m
C:
	ax = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ax == 0 {
		i = h
		goto e
	}
	goto D
n:
	F = l1 + 1
	if F < l1 {
		goto E
	}
	G = F
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = G
	goto o
E:
	G = 2147483647
	goto F
q:
	L = K << 4
	l = H + L + 8
	N = I - L
G:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	O = 16
	P = N - O
	if P != 0 {
		l = l + O
		N = P
		goto G
	}
	goto r
p:
	m.T0[S].(func(*base.Module, int32))(m, i)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn11590(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, d, U, s, V, f, W, X, l, t, u, h, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, v, w, ah, ai, aj, ak, x, al, y, b, c int32
	var i, am, n, an, ao, ap, aq, z, A, ar, as, B, at, au, o, j int32
	var C, av, D, E, F, G, H, aw, I, ax, ay, k, J, az, g, K int32
	var aA, aB, L, aC, aD, aE, aF, N, aG, aH, aI, O, aJ, aK, aL, aM int32
	var aN, aO, p, aP, aQ, aR, P, aS, aT, q, r, aU, aV, Q, aW, aX int32
	var aY, aZ, R, a0, a1, S, a2, e int32
	_ = X
	T = m.G0
	d = T - 32
	m.G0 = d
	U = *(*int32)(unsafe.Add(a, _consts[137]))
	if uint32(d) <= uint32(U) {
		goto l
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if f != W {
		goto m
	}
	y = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == c {
		e = y
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if i != am {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if n != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if an != 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 1073741823 < uint32(ao) {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1073741823 < uint32(ap) {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if aq == 0 {
		e = y
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if z&32 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z | 32
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = as + B
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = at + B
	au = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if 0 < au {
		goto p
	}
q:
	g = 0
e:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aA & -33
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	L = aB - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L == 0 {
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aD&-1008 != 0 {
		goto f
	}
	Fn11215(m, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
f:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	N = aF - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N == 0 {
		goto s
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aH&-1008 == 0 {
		S = g
		goto g
	}
	e = g
b:
	m.G0 = d + 32
	return e
l:
	s = 0
	Fn11878(m, s, 8644326, s)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		e = 1
		goto b
	}
a:
	return 0
m:
	X = base.B2i32(f == 8)
	if f == 8 {
		goto t
	}
	l = l1
u:
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	if f == 8 {
		goto v
	}
	u = l0
w:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	Y = *(*int32)(unsafe.Add(a, uint32(t)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, t, d+16, h)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == -1 {
		goto x
	}
y:
	if f == 8 {
		goto z
	}
	aj = Fn11685(m, l0, d+16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	x = aj
A:
	Fn11805(m, d+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	e = x
	goto b
t:
	l = l0
	goto u
v:
	u = l1
	goto w
x:
	if h&254 == 4 {
		goto B
	}
	if f == 8 {
		goto C
	}
	v = -1
D:
	e = v
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = w
	goto y
E:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 4607182418800017408
	w = 5
	goto h
B:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	af = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	Fn11872(m, 8, 8565988, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if h != 4 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	w = 4
	goto h
C:
	v = 1
	goto D
z:
	ah = Fn11685(m, d+16, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	x = ah
	goto A
n:
	e = 1
	goto b
g:
	Fn11215(m, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	e = S
	goto b
c:
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aI + O
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + O
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 1073741824 <= uint32(aK) {
		goto F
	}
	if n != 0 {
		p = n
		goto i
	}
	aN = Fn11542(m, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	p = aN
i:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1073741824 <= uint32(aP) {
		goto G
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if P != 0 {
		q = P
		goto j
	}
	aS = Fn11542(m, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	q = aS
j:
	r = Fn11686(m, p, q)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = aV - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q == 0 {
		goto H
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aX&-1008 != 0 {
		goto k
	}
	Fn11215(m, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	R = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R == 0 {
		goto I
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a1&-1008 != 0 {
		e = r
		goto b
	}
	S = r
	goto g
o:
	A = 0
	Fn11878(m, A, 9137956, A)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = 1
	goto b
p:
	o = 0
	j = i
	C = 0
J:
	av = *(*int32)(unsafe.Add(a, uint32(j)+184))
	D = *(*int32)(unsafe.Add(a, uint32(av+o)))
	if D == 0 {
		k = j
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = c + E
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	H = b + E
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if aw != 0 {
		goto K
	}
	if G == 0 {
		k = j
		goto d
	}
L:
	g = 1
	goto e
d:
	J = C + 1
	az = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if J < az {
		o = o + 4
		j = k
		C = J
		goto J
	}
	goto q
K:
	if G == 0 {
		goto L
	}
	I = Fn11685(m, H, F)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if I != 0 {
		g = I
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = ay
	goto d
r:
	Fn11600(m, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto f
s:
	Fn11600(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	e = g
	goto b
F:
	aL = Fn11503(m, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	p = aL
	goto i
G:
	aQ = Fn11503(m, c)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	q = aQ
	goto j
H:
	Fn11600(m, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto k
I:
	Fn11600(m, c)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	e = r
	goto b
}
func Fn11766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, al, e, L, am, N, O, an, ao, D, ap, aq, ar, as, P, at int32
	var Q, f, au, av, aw, ax, R, l, b, n, ay, az, S, T, U, aA int32
	var o, aB, V, E, W, aC, aD, p, aE, X, aF, F, g, q, G, aG int32
	var r, aH, aI, aJ, aK, aL, s, Y, t, aM, aN, aO, aP, aQ, j, H int32
	var Z, aa, ab, aR, u, c, d, I, aS, v, aT, aU, aV, aW, aX, w int32
	var ac, x, aY, aZ, a0, a1, a2, h, y, ad, ae, af, a3, ag, z, ah int32
	var ai, a4, a5, k, A, a6, J, a7, aj, a8, B, a9, ba, ak, bb, i int32
	var C int64
	_ = ay
	K = 0
	al = m.G0
	e = al - 16
	m.G0 = e
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if L != 0 {
		goto p
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if N != 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, _consts[139]))
	if O == 0 {
		goto r
	}
	aq = m.T0[O].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == -1 {
		i = -1
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	P = as
s:
	if P&255 != 1 {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Q != 0 {
		f = Q
		goto e
	}
	i = -1
b:
	m.G0 = e + 16
	return i
f:
	Fn9443(m, ak)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	i = -1
	goto b
g:
	i = 0
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	am = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l2))) = am
	goto g
h:
	if W != 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = m.T0[aD].(func(*base.Module, int32) int32)(m, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	switch p + 1 {
	case 0:
		i = p
		goto b
	case 1:
		goto i
	default:
	}
	X = Fn9493(m, 1, p, 32)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	F = X
	g = K
u:
	q = p - g
	G = F + g
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aG != 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aP = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, aN, G, q)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	j = aP
j:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < j {
		goto w
	}
	if j < 0 {
		ak = H
		goto f
	}
	Z = H
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g
	k = Z
	A = g
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k
	if A == 0 {
		goto y
	}
	aj = k
z:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	B = aj + a8
	C = 0
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(B))) = C
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l1))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ba
	goto g
e:
	au = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(au)
	av = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if av < 0 {
		goto A
	}
	ax = Fn27949(m, f)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if ax == 0 {
		l = R
		goto k
	}
	Fn27950(m, f)
	a = m.M
	l = R
k:
	if l < 0 {
		goto B
	}
	b = l
C:
	n = 0
	ay = base.B2i32(b < n)
	if b < n {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, _consts[140]))
	if az <= b {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, _consts[141]))
	if S == 0 {
		goto D
	}
	T = S + b*20
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 0 <= U {
		o = U
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if aA != 1 {
		o = b
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = 8
	E = 0
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 8585
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8586
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 8587
	W = E
	goto h
q:
	P = N
	goto s
r:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ao = *(*int32)(unsafe.Add(a, _consts[142]))
	D = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, an, e+8)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	if D != 0 {
		f = D
		goto e
	}
	i = -1
	goto b
a:
	return 0
t:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = at
	goto h
A:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+56))
	l = aw
	goto k
B:
	*(*int32)(unsafe.Add(a, _consts[63])) = 8
	b = -1
	goto C
m:
	E = V
	goto E
c:
	aB = Fn27804(m, o)
	a = m.M
	V = aB
	goto m
l:
	if b < n {
		V = n
		goto m
	}
	o = b
	goto c
D:
	o = b
	goto c
i:
	aa = 4096
	ab = Fn9482(m, aa)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	u = ab
	c = K
	d = aa
n:
	I = u + c
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aS != 0 {
		goto F
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, aZ, I, d)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	h = a1
o:
	if 0 < h {
		goto G
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h < 0 {
		ak = ag
		goto f
	}
	z = ag
	ah = d
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	if c == 0 {
		k = z
		A = c
		goto d
	}
	if 31 < uint32(ah) {
		k = z
		A = c
		goto d
	}
	ai = Fn9495(m, z, c, 1, 32)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = ai
	A = a5
	goto d
v:
	if q == 0 {
		Z = F
		goto x
	}
	r = 0
I:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, aH, e+14, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(e)+14)))
	if aJ != 0 {
		goto J
	}
	s = -1
K:
	switch s + 1 {
	case 0, 11:
		t = r
		goto L
	default:
	}
	*(*uint8)(unsafe.Add(a, uint32(r+G))) = uint8(s)
	Y = r + 1
	if q != Y {
		r = Y
		goto I
	}
	t = q
L:
	if s != 10 {
		j = t
		goto j
	}
	aM = 10
	*(*uint8)(unsafe.Add(a, uint32(t+G))) = uint8(aM)
	j = t + 1
	goto j
J:
	s = aL
	goto K
w:
	F = H
	g = j + g
	goto u
F:
	if d == 0 {
		goto M
	}
	v = 0
N:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, aT, e+15, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = int32(*(*int8)(unsafe.Add(a, uint32(e)+15)))
	if aV != 0 {
		goto O
	}
	w = -1
P:
	switch w + 1 {
	case 0, 11:
		x = v
		goto Q
	default:
	}
	*(*uint8)(unsafe.Add(a, uint32(v+I))) = uint8(w)
	ac = v + 1
	if d != ac {
		v = ac
		goto N
	}
	x = d
Q:
	if w != 10 {
		h = x
		goto o
	}
	aY = 10
	*(*uint8)(unsafe.Add(a, uint32(x+I))) = uint8(aY)
	h = x + 1
	goto o
M:
	z = u
	ah = 0
	goto H
O:
	w = aX
	goto P
G:
	y = h + c
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = d - h
	if ae != 0 {
		u = ad
		c = y
		d = ae
		goto n
	}
	af = Fn9495(m, ad, y, 2, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
	u = af
	c = y
	d = y
	goto n
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = Fn9491(m, a6, 32)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = J
	aj = J
	goto z
}
func Fn12321(m *base.Module, l0 int32) {
	a := m.M
	var T, f, g, d, U, V, W, X, Y, Z, C, D, t, aa, ab, ac int32
	var E, i, c, F, u, ad, ae, G, af, j, h, v, k, H, ag, ah int32
	var ai, aj, ak, l, al, w, am, I, an, ao, ap, aq, n, ar, x, as int32
	var at, J, b, K, o, p, y, q, L, au, av, aw, ax, ay, az, e int32
	var r, aA, aB, N, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, O, aM int32
	var aN, P, z, Q, A, aO, aP, aQ, aR, R, B, S, s, aS int32
	_, _, _, _, _ = ad, aj, ax, aE, aP
	T = m.G0
	f = T - 32
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = *(*int32)(unsafe.Add(a, uint32(g)+16))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if U != 60 {
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if V != 63 {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if W != 120 {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if X != 109 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Y != 108 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	C = Z - 9
	if 23 < uint32(C) {
		goto c
	}
	if int32(1)<<(uint(C)%32)&8388627 == 0 {
		goto c
	}
	D = 5
	t = d + D
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = t
	aa = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aa + D
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ab != 0 {
		goto j
	}
	E = 0
k:
	i = t
	c = g
	F = 0
	u = E
h:
	if u == 0 {
		goto l
	}
	j = i
	h = F
	v = i
m:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if k == 32 {
		goto e
	}
	if 2 <= uint32((k-9)&255) {
		goto n
	}
	if k != 10 {
		goto e
	}
	H = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H
	ag = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ag + H
o:
	R = h + 1
	if R < h {
		goto p
	}
	B = R
q:
	S = 1
	s = j + S
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aS != 0 {
		j = s
		h = B
		v = v + S
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	i = s
	F = B
	u = 0
	goto h
b:
	m.G0 = f + 32
	return
j:
	E = 1
	goto k
c:
	Fn12396(m, l0, 56, 0)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		goto b
	}
a:
	return
l:
	ad = Fn12398(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	af = *(*int32)(unsafe.Add(a, uint32(G)+16))
	i = af
	c = G
	u = 1
	goto h
e:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aR + 1
	goto o
r:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	if 5 <= h {
		goto s
	}
	if h != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 9347399
	l = 0
	Fn12393(m, l0, 1, 65, 3, l, l, l, l, 8580673, f+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	w = Fn12347(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if w == 0 {
		goto t
	}
	ap = Fn12316(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		x = w
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 9321604
	n = 0
	Fn12393(m, l0, 1, 65, 3, n, n, n, n, 8580673, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	x = w
i:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(as)+48)) = x
	Fn12348(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	J = 0
u:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = K
	p = J
	y = K
v:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if q == 32 {
		goto f
	}
	if 2 <= uint32((q-9)&255) {
		goto w
	}
	if q != 10 {
		goto f
	}
	L = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = au + L
x:
	P = p + 1
	if P < p {
		goto y
	}
	z = P
z:
	Q = 1
	A = o + Q
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aO != 0 {
		o = A
		p = z
		y = y + Q
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	aP = Fn12398(m, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	J = z
	goto u
n:
	if k != 13 {
		goto r
	}
	goto e
s:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if ah&64 != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 249 < ai-v {
		goto d
	}
	aj = Fn12398(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto d
t:
	I = Fn12690(m, 9212236)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if I != 0 {
		x = I
		goto i
	}
	Fn12391(m, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
f:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN + 1
	goto x
A:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	if p < 5 {
		e = b
		goto g
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if av&64 != 0 {
		e = b
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 249 < aw-y {
		e = b
		goto g
	}
	ax = Fn12398(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = az
g:
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	switch aA - 62 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
D:
	Fn12396(m, l0, 57, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < aJ {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if O == 0 {
		goto b
	}
	Fn12401(m, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if O != 62 {
		goto E
	}
	goto b
w:
	if q != 13 {
		goto A
	}
	goto f
B:
	Fn12396(m, l0, 57, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn12401(m, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
C:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if aB != 62 {
		goto D
	}
	N = 2
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r + N
	aC = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aC + N
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if aD != 0 {
		goto b
	}
	aE = Fn12398(m, l0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
y:
	z = 2147483647
	goto z
p:
	B = 2147483647
	goto q
}
func Fn12826(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, q, c, U, r, s, V, W, X, Y, Z, t, aa, u, ab int32
	var d, ac, ad, v, ae, w, af, e, ag, x, ah, y, ai, z, aj, f int32
	var ak, A, al, B, am, C, an, g, ao, ap, D, aq, E, ar, h, as int32
	var at, F, au, G, av, i, aw, ax, H, ay, I, az, j, aA, J, aB int32
	var K, aC, L, aD, k, aE, N, aF, O, aG, P, aH, l, aI, Q, aJ int32
	var R, aK, S, aL, n, aM, T, aN, aO, b int32
	o = 0
	if l0 == o {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if p == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if q != 0 {
		goto f
	}
	c = p
g:
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch U - 1 {
	case 0, 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4, 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8, 12:
		goto n
	case 9, 13:
		goto o
	case 10:
		goto p
	case 11:
		goto q
	default:
		b = o
	case 17:
		goto r
	}
b:
	return b
d:
	return 0
e:
	return 0
r:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q == 0 {
		goto s
	}
	aN = Fn12827(m, l0, 8527647, Q)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	b = aN
	goto b
o:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if N == 0 {
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	O = Fn12225(m, aF, N, -1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if O != 0 {
		b = O
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if P != 0 {
		goto u
	}
	l = 0
	Fn12269(m, l, l, l, 1, l)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	return 0
q:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J == 0 {
		goto w
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	K = Fn12225(m, aB, J, -1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if K != 0 {
		b = K
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if L != 0 {
		goto x
	}
	k = 0
	Fn12269(m, k, k, k, 1, k)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	return 0
p:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	H = Fn12225(m, ax, 8466471, -1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if H != 0 {
		b = H
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if I != 0 {
		goto z
	}
	j = 0
	Fn12269(m, j, j, j, 1, j)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	return 0
n:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	F = Fn12225(m, at, 8464726, -1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if F != 0 {
		b = F
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if G != 0 {
		goto B
	}
	i = 0
	Fn12269(m, i, i, i, 1, i)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	return 0
m:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	D = Fn12225(m, ap, 8465988, -1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if D != 0 {
		b = D
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if E != 0 {
		goto D
	}
	h = 0
	Fn12269(m, h, h, h, 1, h)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	return 0
l:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A == 0 {
		goto F
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	B = Fn12225(m, al, A, -1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if B != 0 {
		b = B
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if C != 0 {
		goto G
	}
	g = 0
	Fn12269(m, g, g, g, 1, g)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	return 0
k:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x == 0 {
		goto I
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	y = Fn12225(m, ah, x, -1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if y != 0 {
		b = y
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if z != 0 {
		goto J
	}
	f = 0
	Fn12269(m, f, f, f, 1, f)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	return 0
j:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	v = Fn12225(m, ad, 8654033, -1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if v != 0 {
		b = v
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if w != 0 {
		goto L
	}
	e = 0
	Fn12269(m, e, e, e, 1, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	return 0
i:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	t = Fn12225(m, Z, 8436068, -1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if t != 0 {
		b = t
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u != 0 {
		goto N
	}
	d = 0
	Fn12269(m, d, d, d, 1, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	return 0
h:
	r = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if r != 0 {
		goto P
	}
Q:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	return V
f:
	c = q
	goto g
R:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = Fn12827(m, l0, s, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return X
P:
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if s != 0 {
		goto R
	}
	goto Q
a:
	return 0
N:
	Fn12391(m, u)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto O
L:
	Fn12391(m, w)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto M
I:
	return 0
J:
	Fn12391(m, z)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto K
F:
	return 0
G:
	Fn12391(m, C)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto H
D:
	Fn12391(m, E)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto E
B:
	Fn12391(m, G)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto C
z:
	Fn12391(m, I)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto A
w:
	return 0
x:
	Fn12391(m, L)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto y
t:
	return 0
u:
	Fn12391(m, P)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto v
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	R = Fn12225(m, aJ, 8527647, -1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if R != 0 {
		goto S
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if S != 0 {
		goto T
	}
	n = 0
	Fn12269(m, n, n, n, 1, n)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	T = 0
U:
	return T
S:
	T = R
	goto U
T:
	Fn12391(m, S)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13019(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, bR, c, bS, n, bT, bU, bV, bW, bX, bY, o, aF, g, aG, G int32
	var aH, H, I, aI, bZ, aJ, p, aK, aL, J, aM, K, L, aN, b0, aO int32
	var q, b1, aP, aQ, k, b2, N, aR, O, P, aS, b3, aT, r, aU, b4 int32
	var b5, aV, b, d, b6, Q, aW, R, S, aX, b7, aY, s, b8, T, aZ int32
	var U, V, a0, b9, a1, t, a2, h, a3, W, a4, X, Y, a5, ca, a6 int32
	var u, a7, a8, Z, a9, aa, ab, ba, cb, bb, v, cc, bc, w, cd, ce int32
	var bd, ac, cf, be, l, cg, ad, bf, ae, af, bg, ch, bh, x, bi, ci int32
	var cj, ck, ag, bj, ah, ai, bk, cl, bl, y, cm, aj, bm, ak, al, bn int32
	var cn, bo, z, bp, f, bq, am, br, an, ao, bs, co, bt, A, ap, bu int32
	var aq, ar, bv, cp, bw, B, as, bx, at, au, by, cq, bz, C, cr, av int32
	var bA, aw, ax, bB, cs, bC, D, ct, bD, bE, i, cu, ay, bF, az, aA int32
	var bG, cv, bH, E, cw, aB, bI, aC, aD, bJ, cx, bK, F, bL, cy, cz int32
	var cA, cB, bM, cC, cD, bN, bO, cE, bP, cF, cG, e, bQ, aE int32
	_, _, _, _ = b4, ci, cA, cC
	j = 0
	bR = m.G0
	c = bR - 32
	m.G0 = c
	if l1 == j {
		aE = j
		goto v
	}
	if l2 == 0 {
		o = j
		goto w
	}
	bS = *(*int32)(unsafe.Add(a, _consts[143]))
	n = m.T0[bS].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if n == 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l1
	o = n
w:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aF == 0 {
		goto d
	}
	g = aF
E:
	aG = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if aG == 0 {
		goto F
	}
	aL = aG
G:
	J = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	aM = 9003429
	if J == aM {
		goto H
	}
	if J == 0 {
		goto I
	}
	K = J
	L = aM
J:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aN != b0 {
		goto K
	}
	aO = 1
	if aN != 0 {
		K = K + aO
		L = L + aO
		goto J
	}
	q = 1
e:
	if q == 0 {
		goto x
	}
L:
	Fn13020(m, l0, g)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
x:
	aP = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if aP != 0 {
		g = aP
		goto E
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aQ == 0 {
		goto d
	}
	k = aQ
M:
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if b2 == 0 {
		goto N
	}
O:
	aU = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if aU != 0 {
		k = aU
		goto M
	}
d:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aV == 0 {
		aE = o
		goto v
	}
	b = aV
	d = j
P:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if b6 == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aW = 8636049
	if Q == aW {
		goto Q
	}
	if Q == 0 {
		goto R
	}
	R = Q
	S = aW
S:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aX != b7 {
		goto T
	}
	aY = 1
	if aX != 0 {
		R = R + aY
		S = S + aY
		goto S
	}
	s = 1
f:
	if s == 0 {
		goto y
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	T = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	aZ = 9003429
	if T == aZ {
		goto U
	}
	if T == 0 {
		goto V
	}
	U = T
	V = aZ
W:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if a0 != b9 {
		goto X
	}
	a1 = 1
	if a0 != 0 {
		U = U + a1
		V = V + a1
		goto W
	}
	t = 1
g:
	if t == 0 {
		goto y
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a2 != 0 {
		goto Y
	}
Z:
	w = Fn13157(m, 29)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if w == 0 {
		e = d
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(w)))
	if ce != 1 {
		goto aa
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if be == 0 {
		e = d
		goto b
	}
	l = be
ab:
	cg = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if cg == 0 {
		goto ac
	}
ad:
	bi = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if bi != 0 {
		l = bi
		goto ab
	}
	e = d
b:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bQ != 0 {
		b = bQ
		d = e
		goto P
	}
	aE = o
v:
	m.G0 = c + 32
	return aE
a:
	return 0
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bU + 1
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, bV, bW, bX, 16, 0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	o = j
	goto w
F:
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aH = 8894451
	if G == aH {
		goto ae
	}
	if G == 0 {
		goto af
	}
	H = G
	I = aH
ag:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aI != bZ {
		goto ah
	}
	aJ = 1
	if aI != 0 {
		H = H + aJ
		I = I + aJ
		goto ag
	}
	p = 1
h:
	if p == 0 {
		goto L
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if aK == 0 {
		goto x
	}
	aL = aK
	goto G
ae:
	p = 1
	goto h
af:
	p = 0
	goto h
ah:
	p = 0
	goto h
H:
	q = 1
	goto e
I:
	q = 0
	goto e
K:
	q = 0
	goto e
ai:
	b4 = Fn13015(m, l0, k)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto d
N:
	N = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aR = 8894451
	if N == aR {
		goto aj
	}
	if N == 0 {
		goto ak
	}
	O = N
	P = aR
al:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aS != b3 {
		goto am
	}
	aT = 1
	if aS != 0 {
		O = O + aT
		P = P + aT
		goto al
	}
	r = 1
i:
	if r != 0 {
		goto ai
	}
	goto O
aj:
	r = 1
	goto i
ak:
	r = 0
	goto i
am:
	r = 0
	goto i
c:
	if d != 0 {
		goto z
	}
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bM
	cC = Fn13005(m, c+28, bM, l1)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bN = 9227779
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	Fn13013(m, l0, b, 3033, 2, bO, bN, 0, 9341130, c)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bP == 0 {
		goto z
	}
	cF = *(*int32)(unsafe.Add(a, _consts[144]))
	m.T0[cF].(func(*base.Module, int32))(m, bP)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
z:
	e = 1
	goto b
y:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ck == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bj = 8658049
	if ag == bj {
		goto an
	}
	if ag == 0 {
		goto ao
	}
	ah = ag
	ai = bj
ap:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bk != cl {
		goto aq
	}
	bl = 1
	if bk != 0 {
		ah = ah + bl
		ai = ai + bl
		goto ap
	}
	y = 1
j:
	if y == 0 {
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aj = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	bm = 9003429
	if aj == bm {
		goto ar
	}
	if aj == 0 {
		goto as
	}
	ak = aj
	al = bm
at:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bn != cn {
		goto au
	}
	bo = 1
	if bn != 0 {
		ak = ak + bo
		al = al + bo
		goto at
	}
	z = 1
k:
	if z == 0 {
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bp == 0 {
		e = d
		goto b
	}
	f = bp
av:
	bq = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if bq == 0 {
		goto aw
	}
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	bu = 9003429
	if ap == bu {
		goto ax
	}
	if ap == 0 {
		goto ay
	}
	aq = ap
	ar = bu
az:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bv != cp {
		goto aA
	}
	bw = 1
	if bv != 0 {
		aq = aq + bw
		ar = ar + bw
		goto az
	}
	B = 1
l:
	if B != 0 {
		goto A
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bx = 8765525
	if as == bx {
		goto aB
	}
	if as == 0 {
		goto aC
	}
	at = as
	au = bx
aD:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if by != cq {
		goto aE
	}
	bz = 1
	if by != 0 {
		at = at + bz
		au = au + bz
		goto aD
	}
	C = 1
m:
	if C == 0 {
		goto n
	}
	cr = *(*int32)(unsafe.Add(a, uint32(f)+36))
	av = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	bA = 8874834
	if av == bA {
		goto aF
	}
	if av == 0 {
		goto aG
	}
	aw = av
	ax = bA
aH:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bB != cs {
		goto aI
	}
	bC = 1
	if bB != 0 {
		aw = aw + bC
		ax = ax + bC
		goto aH
	}
	D = 1
o:
	if D != 0 {
		goto n
	}
A:
	Fn13020(m, l0, f)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
n:
	bD = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bD != 0 {
		f = bD
		goto av
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bE == 0 {
		e = d
		goto b
	}
	i = bE
aJ:
	cu = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if cu == 0 {
		goto B
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bF = 8765525
	if ay == bF {
		goto aK
	}
	if ay == 0 {
		goto aL
	}
	az = ay
	aA = bF
aM:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if bG != cv {
		goto aN
	}
	bH = 1
	if bG != 0 {
		az = az + bH
		aA = aA + bH
		goto aM
	}
	E = 1
p:
	if E == 0 {
		goto B
	}
	cw = *(*int32)(unsafe.Add(a, uint32(i)+36))
	aB = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	bI = 8874834
	if aB == bI {
		goto aO
	}
	if aB == 0 {
		goto aP
	}
	aC = aB
	aD = bI
aQ:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if bJ != cx {
		goto aR
	}
	bK = 1
	if bJ != 0 {
		aC = aC + bK
		aD = aD + bK
		goto aQ
	}
	F = 1
q:
	if F != 0 {
		goto aS
	}
B:
	bL = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if bL != 0 {
		i = bL
		goto aJ
	}
	e = d
	goto b
Q:
	s = 1
	goto f
R:
	s = 0
	goto f
T:
	s = 0
	goto f
U:
	t = 1
	goto g
V:
	t = 0
	goto g
X:
	t = 0
	goto g
Y:
	h = a2
aT:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if a3 == 0 {
		goto aU
	}
	a8 = a3
aV:
	Z = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	a9 = 9003429
	if Z == a9 {
		goto aW
	}
	if Z == 0 {
		goto aX
	}
	aa = Z
	ab = a9
aY:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ba != cb {
		goto aZ
	}
	bb = 1
	if ba != 0 {
		aa = aa + bb
		ab = ab + bb
		goto aY
	}
	v = 1
r:
	if v == 0 {
		goto C
	}
a0:
	Fn13020(m, l0, h)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
C:
	bc = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if bc != 0 {
		h = bc
		goto aT
	}
	goto Z
aU:
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a4 = 8869738
	if W == a4 {
		goto a1
	}
	if W == 0 {
		goto a2
	}
	X = W
	Y = a4
a3:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if a5 != ca {
		goto a4
	}
	a6 = 1
	if a5 != 0 {
		X = X + a6
		Y = Y + a6
		goto a3
	}
	u = 1
s:
	if u == 0 {
		goto a0
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if a7 == 0 {
		goto C
	}
	a8 = a7
	goto aV
a1:
	u = 1
	goto s
a2:
	u = 0
	goto s
a4:
	u = 0
	goto s
aW:
	v = 1
	goto r
aX:
	v = 0
	goto r
aZ:
	v = 0
	goto r
aa:
	bd = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bd
	Fn13013(m, l0, b, 3069, 2, bd, ac, ac, 9342586, c+16)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	e = d
	goto b
a5:
	ci = Fn13016(m, l0, l, w, 0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	e = d
	goto b
ac:
	ad = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bf = 8869738
	if ad == bf {
		goto a6
	}
	if ad == 0 {
		goto a7
	}
	ae = ad
	af = bf
a8:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bg != ch {
		goto a9
	}
	bh = 1
	if bg != 0 {
		ae = ae + bh
		af = af + bh
		goto a8
	}
	x = 1
t:
	if x != 0 {
		goto a5
	}
	goto ad
a6:
	x = 1
	goto t
a7:
	x = 0
	goto t
a9:
	x = 0
	goto t
an:
	y = 1
	goto j
ao:
	y = 0
	goto j
aq:
	y = 0
	goto j
ar:
	z = 1
	goto k
as:
	z = 0
	goto k
au:
	z = 0
	goto k
aw:
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	br = 8869738
	if am == br {
		goto ba
	}
	if am == 0 {
		goto bb
	}
	an = am
	ao = br
bc:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bs != co {
		goto bd
	}
	bt = 1
	if bs != 0 {
		an = an + bt
		ao = ao + bt
		goto bc
	}
	A = 1
u:
	if A == 0 {
		goto A
	}
	goto n
ba:
	A = 1
	goto u
bb:
	A = 0
	goto u
bd:
	A = 0
	goto u
ax:
	B = 1
	goto l
ay:
	B = 0
	goto l
aA:
	B = 0
	goto l
aB:
	C = 1
	goto m
aC:
	C = 0
	goto m
aE:
	C = 0
	goto m
aF:
	D = 1
	goto o
aG:
	D = 0
	goto o
aI:
	D = 0
	goto o
aS:
	cy = Fn13157(m, 17)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = Fn13016(m, l0, i, cy, 0)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	e = d
	goto b
aK:
	E = 1
	goto p
aL:
	E = 0
	goto p
aN:
	E = 0
	goto p
aO:
	F = 1
	goto q
aP:
	F = 0
	goto q
aR:
	F = 0
	goto q
}
func Fn13196(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, g, l, z, n, h, o, A, B, i, C, d, D, p, E, F int32
	var q, G, H, I, c, r, J, s, K, t, L, N, e, O, f, P int32
	var u, Q, v, R, b, S, T, U, V, W, X, Y, Z, j, w, x int32
	var aa, y int32
	k = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == k {
		goto c
	}
	if g == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	n = base.B2i32(z == l)
e:
	if n != 0 {
		goto f
	}
	h = k
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	i = B
i:
	if i == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d = C
k:
	if d != 0 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn12592(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	j = h
m:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w == 0 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	y = base.B2i32(aa == x)
o:
	if y == 0 {
		h = j
		goto g
	}
	return j
c:
	return -1
d:
	n = -1
	goto e
f:
	return 0
h:
	i = 0
	goto i
j:
	d = 0
	goto k
l:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = Fn12689(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	q = Fn12689(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn12592(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = -1
	r = Fn13201(m, l0, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if r < 0 {
		b = c
		goto b
	}
	s = Fn13202(m, l0, p)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if s < 0 {
		b = c
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t == 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	e = N
q:
	if e == 0 {
		b = c
		goto b
	}
	if e == 0 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = O
s:
	if f == 0 {
		b = c
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if P != 2 {
		b = c
		goto b
	}
	u = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = Fn12653(m, Q, u, l0+28)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if v < 0 {
		b = c
		goto b
	}
	b = r + s + v
b:
	S = *(*int32)(unsafe.Add(a, _consts[144]))
	m.T0[S].(func(*base.Module, int32))(m, p)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[144]))
	m.T0[U].(func(*base.Module, int32))(m, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if b < 0 {
		goto t
	}
	j = b + h
	goto m
a:
	return 0
p:
	e = 0
	goto q
r:
	f = 0
	goto s
t:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn12589(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	return -1
n:
	y = -1
	goto o
}
func Fn13202(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, q, r, d, s, e, t, u, i, v, j, w, x, y, f int32
	var b, k, l, n, o, p, z, A, B, c int32
	g = -1
	if l0 == 0 {
		c = g
		goto a
	}
	if l1 == 0 {
		c = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	d = r
e:
	if d == 0 {
		b = l1
		goto c
	}
	if d == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = s
g:
	if e == 0 {
		b = l1
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch t - 1 {
	case 0, 2:
		goto h
	case 1:
		goto i
	default:
		b = l1
	}
c:
	if b == 0 {
		goto j
	}
	k = Fn28022(m, b)
	a = m.M
	l = 0
	if l < k {
		goto k
	}
	n = l
l:
	o = n
m:
	p = Fn13203(m, l0, b, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if l1 == b {
		c = p
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[144]))
	m.T0[A].(func(*base.Module, int32))(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	c = p
a:
	return c
d:
	d = 0
	goto e
f:
	e = 0
	goto g
h:
	if l1 != 0 {
		goto n
	}
	f = 0
o:
	if f == 0 {
		c = 0
		goto a
	}
	b = f
	goto c
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i != 0 {
		goto p
	}
q:
	j = 3
r:
	Fn12652(m, u, l1, -1, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	return 0
p:
	v = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if v != 0 {
		j = 1
		goto r
	}
	goto q
b:
	return 0
n:
	x = Fn12651(m, l1, 8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	f = x
	goto o
j:
	o = 0
	goto m
k:
	n = k
	goto l
}
func Fn13203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, w, e, c, x, y, l, n, z, d, A, B, o, C, D, i int32
	var E, j, F, b, G, H, p, I, J, K, L, N, O, P, Q, f int32
	var g, R, q, S, r, h, s, T, U, t, V, u, v int32
	_, _ = x, A
	k = 0
	w = m.G0
	e = w - 32
	m.G0 = e
	if l0 == k {
		goto f
	}
	l = 0
	if l <= l2 {
		goto g
	}
	n = l
h:
	if n == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	i = D
k:
	if i == 0 {
		goto l
	}
	if i == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = E
n:
	F = m.G0
	b = F - 16
	m.G0 = b
	if j == 0 {
		h = k
		goto c
	}
	G = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(G)
	H = *(*int32)(unsafe.Add(a, uint32(j)+4))
	switch H - 1 {
	case 0:
		goto o
	default:
		h = k
	case 3:
		goto p
	case 6:
		goto q
	case 8:
		goto r
	case 10:
		goto s
	case 12, 14:
		goto t
	}
c:
	m.G0 = b + 16
	if 0 <= h {
		s = h
		goto d
	}
e:
	v = -1
u:
	m.G0 = e + 32
	return v
d:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if T != 0 {
		goto v
	}
w:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = Fn12653(m, U, l2, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if t < 0 {
		goto x
	}
	u = t + s
y:
	v = u
	goto u
f:
	*(*int32)(unsafe.Add(a, uint32(e))) = 9350430
	c = 0
	x = Fn12280(m, c, c, c, c, c, 25, 1, 3, c, c, c, c, c, 8580673, e)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto e
	}
b:
	return 0
g:
	n = l1
	goto h
i:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 9350115
	d = 0
	A = Fn12280(m, d, d, d, z, d, 25, 1, 3, d, d, d, d, d, 8580673, e+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto e
j:
	i = 0
	goto k
l:
	s = 0
	goto d
m:
	j = 0
	goto n
a:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = Fn12685(m, R, b+13)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if q < 0 {
		goto z
	}
	r = f + q
A:
	h = r
	goto c
t:
	P = 32
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(Q)
	f = 0
	g = 14
	goto a
s:
	O = 32
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(O)
	f = 0
	g = 12
	goto a
r:
	N = 32
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(N)
	f = 0
	g = 10
	goto a
q:
	L = 23328
	*(*uint16)(unsafe.Add(a, uint32(b)+13)) = uint16(L)
	f = 0
	g = 8
	goto a
p:
	K = 32
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(K)
	f = 0
	g = 5
	goto a
o:
	p = Fn13196(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if p < 0 {
		h = -1
		goto c
	}
	J = 62
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(J)
	f = p
	g = 3
	goto a
z:
	r = -1
	goto A
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto w
x:
	u = -1
	goto y
}
func Fn13296(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, al, b, am, an, B, ao, ap, C, aq, ar, k, D, E, F, as int32
	var G, H, at, q, au, av, I, aw, ax, J, ay, az, l, K, L, N int32
	var aA, O, P, aB, r, aC, aD, Q, aE, aF, R, aG, aH, n, o, S int32
	var T, U, aI, V, W, aJ, f, X, d, g, s, Y, Z, e, h, aa int32
	var ab, p, aK, ac, ad, aL, ae, aM, i, t, af, ag, ah, j, u, aN int32
	var ai, v, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, w, c, x, aj, y, ak, z float64
	A = 0
	al = m.G0
	b = al - 80
	m.G0 = b
	if l1 <= 1 {
		goto q
	}
	if 4 <= uint32(l1) {
		goto r
	}
	if l1 == 3 {
		goto s
	}
	w = float64(0)
t:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if I == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(I)))
	if aw == 3 {
		goto h
	}
	Fn13262(m, l0, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if J == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if ay == 3 {
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8814681
	Fn13230(m, l0, 11, 9315432, b+48)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
q:
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8503873
	Fn13230(m, l0, 12, 9315432, b)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		goto b
	}
a:
	return
r:
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8503873
	Fn13230(m, l0, 12, 9315432, b+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
s:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if ao == 3 {
		goto j
	}
	Fn13262(m, l0, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	if aq == 3 {
		goto j
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8814681
	Fn13230(m, l0, 11, 9315432, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k <= 0 {
		goto u
	}
	D = 1
	E = k - D
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != D {
		goto v
	}
	G = A
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = G
	H = F + E<<2
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	q = at
x:
	a0 = *(*float64)(unsafe.Add(a, uint32(q)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, au, q)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	w = a0
	goto t
u:
	q = 0
	goto x
v:
	as = *(*int32)(unsafe.Add(a, uint32(F+k<<2-8)))
	G = as
	goto w
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l <= 0 {
		goto y
	}
	K = 1
	L = l - K
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != K {
		goto z
	}
	O = A
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O
	P = N + L<<2
	aB = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	r = aB
B:
	c = *(*float64)(unsafe.Add(a, uint32(r)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, aC, r)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aE == 4 {
		goto l
	}
	Fn13289(m, l0, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	if aG == 4 {
		goto l
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8814681
	Fn13230(m, l0, 11, 9315432, b - -64)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
y:
	r = 0
	goto B
z:
	aA = *(*int32)(unsafe.Add(a, uint32(N+l<<2-8)))
	O = aA
	goto A
l:
	n = 0
	if l0 == n {
		f = n
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o <= 0 {
		f = n
		goto m
	}
	S = 1
	T = o - S
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != S {
		goto C
	}
	V = n
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = V
	W = U + T<<2
	aJ = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	f = aJ
m:
	if base.F64_lt(c, float64(2.147483647e+09)) == 0 {
		d = 2147483647
		goto d
	}
	if base.F64_ge(c, float64(1)) == 0 {
		d = 1
		goto d
	}
	X = base.I32_trunc_sat_f64_s(c)
	if base.F64_ge(base.F64_sub(c, base.F64_floor(c)), float64(0.5)) == 0 {
		d = X
		goto d
	}
	d = X + 1
d:
	if l1 != 3 {
		g = 2147483646
		goto e
	}
	x = base.F64_floor(w)
	if base.F64_ge(base.F64_sub(w, x), float64(0.5)) != 0 {
		goto E
	}
	aj = x
F:
	y = base.F64_floor(c)
	if base.F64_ge(base.F64_sub(c, y), float64(0.5)) != 0 {
		goto G
	}
	ak = y
H:
	z = base.F64_add(aj, ak)
	if base.F64_ge(z, float64(1)) == 0 {
		g = 0
		goto e
	}
	if base.F64_lt(z, float64(2.147483647e+09)) == 0 {
		g = 2147483646
		goto e
	}
	g = base.I32_trunc_sat_f64_s(z) - 1
e:
	if g < d {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+24))
	Y = 0
	if s == Y {
		goto I
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if Z == 0 {
		goto J
	}
	e = s
	h = Z
	aa = Y
K:
	ab = e + 1
	if 0 <= base.I32_extend8_s(h) {
		i = ab
		goto f
	}
	p = -1
	aK = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	if -65 < aK {
		j = p
		goto c
	}
	ac = e + 2
	ad = 224
	if h&ad != ad {
		i = ac
		goto f
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	if -65 < aL {
		j = p
		goto c
	}
	ae = 240
	if h&ae == ae {
		goto L
	}
	i = e + 3
f:
	t = aa + 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if af != 0 {
		e = i
		h = af
		aa = t
		goto K
	}
	ag = 0
	if ag < t {
		goto M
	}
	ah = ag
N:
	j = ah
c:
	u = j
o:
	if u < d {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ai = d - 1
	v = Fn12708(m, aN, ai, g-ai)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if v == 0 {
		goto O
	}
p:
	aQ = Fn13261(m, l0, v)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn13234(m, l0, aQ)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, _consts[144]))
	m.T0[aT].(func(*base.Module, int32))(m, v)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
P:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, aY, f)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
C:
	aI = *(*int32)(unsafe.Add(a, uint32(U+o<<2-8)))
	V = aI
	goto D
n:
	aV = Fn13261(m, l0, 9357320)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn13234(m, l0, aV)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto P
E:
	aj = base.F64_add(x, float64(1))
	goto F
G:
	ak = base.F64_add(y, float64(1))
	goto H
I:
	u = -1
	goto o
J:
	u = 0
	goto o
L:
	if h&248 != 240 {
		j = p
		goto c
	}
	aM = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	if -65 < aM {
		j = p
		goto c
	}
	i = e + 4
	goto f
M:
	ah = t
	goto N
O:
	Fn13228(m, l0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn14346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, aF, aG, aa, aH, aI, aJ, aK, aL, aM, ab, aN, ac, aO, n, o int32
	var aP, aQ, g, ad, ae, b, aR, aS, aT, af, ag, h, p, q, B, C int32
	var D, ah, r, e, s, E, ai, aj, F, ak, G, al, am, H, I, J int32
	var aU, an, t, aV, f, i, u, j, K, k, v, ao, L, w, d, aW int32
	var N, x, ap, aq, O, P, ar, Q, R, S, as, at, au, av, aw, ax int32
	var ay, T, aX, y, z, U, V, az, A, l, aA, aB, W, aC, aD, aE int32
	var c, aY, aZ, X, a0, Y int32
	Z = 0
	if l2 < Z {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if base.B2i32(aK == 1) == 0 {
		goto h
	}
	ac = -1
	aO = m.G0
	n = aO - 240
	m.G0 = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aP & -16
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aQ == 0 {
		goto i
	}
	g = -104
	if o == 0 {
		c = g
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if ad != 0 {
		goto j
	}
	b = o
k:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aR == 0 {
		c = g
		goto a
	}
	if l1 != 0 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	c = -125
a:
	m.G0 = n + 240
	if 0 <= c {
		goto l
	}
	if c == -112 {
		Y = ac
		goto d
	}
	Fn15026(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	Fn15027(m, 8979535, 1132, 8949184)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	X = 0
	Fn15028(m, 32, X-c, X, X)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	Y = ac
d:
	return Y
g:
	Fn15026(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	Fn15027(m, 8979535, 1120, 8949184)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	aa = 0
	Fn15028(m, 32, 125, aa, aa)
	a = m.M
	aH = m.ExcPending
	if aH == 0 {
		return -1
	}
b:
	return 0
h:
	Fn15026(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	Fn15027(m, 8979535, 1125, 8949184)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	ab = 0
	Fn15028(m, 32, 786704, ab, ab)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	return -1
i:
	c = -120
	goto a
j:
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+40))
	if ae == 0 {
		c = g
		goto a
	}
	b = ae
	goto k
c:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = af
	p = ag
	q = 240
	B = n
	C = Z
	D = aT
m:
	ah = D - p
	if uint32(ah) < uint32(h) {
		goto n
	}
	r = h
o:
	if r != 0 {
		goto p
	}
	H = p
	I = C
	J = D
q:
	if I != 0 {
		goto r
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aU | 9
	c = -112
	goto a
n:
	r = ah
	goto o
p:
	if uint32(r) < uint32(q) {
		goto s
	}
	e = q
t:
	if e != 0 {
		goto u
	}
v:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(e) <= uint32(s-E) {
		goto w
	}
	ak = h
	G = E
x:
	al = e + C
	am = q - e
	if am != 0 {
		h = ak
		p = G
		q = am
		B = e + B
		C = al
		D = s
		goto m
	}
	H = G
	I = al
	J = s
	goto q
s:
	e = r
	goto t
u:
	base.MemoryCopy(m, B, p+aS, e)
	goto v
w:
	ai = h - e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	aj = e + E
	if aj != s {
		goto y
	}
	F = 0
z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	ak = ai
	G = F
	goto x
y:
	F = aj
	goto z
A:
	an = 0
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(t) < uint32(l2) {
		goto B
	}
	if uint32(t) <= uint32(l2) {
		f = l2
		i = an
		goto e
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+44)))
	if aV&1 != 0 {
		goto C
	}
	f = l2
	i = t - l2
e:
	if f != 0 {
		goto D
	}
	ay = H
	T = J
E:
	if i != 0 {
		goto F
	}
G:
	c = f
	goto a
r:
	if I == 240 {
		goto A
	}
	c = -124
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	c = -112
	goto a
B:
	f = t
	i = an
	goto e
D:
	u = f
	j = H
	K = 0
	k = J
	v = l1
H:
	ao = k - j
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ao) < uint32(L) {
		goto I
	}
	w = L
J:
	if w != 0 {
		goto K
	}
	av = j
	aw = K
	ax = k
L:
	if f != aw {
		c = g
		goto a
	}
	ay = av
	T = ax
	goto E
I:
	w = ao
	goto J
K:
	if uint32(w) < uint32(u) {
		goto M
	}
	d = u
N:
	if v != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L - d
	ar = d + j
	if ar != k {
		goto P
	}
	Q = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	R = Q
	S = k
	as = 0
R:
	at = d + K
	au = u - d
	if au != 0 {
		u = au
		j = R
		K = at
		k = S
		v = as
		goto H
	}
	av = R
	aw = at
	ax = S
	goto L
M:
	d = w
	goto N
O:
	if d != 0 {
		goto S
	}
T:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(N-x) < uint32(d) {
		P = x
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ap) < uint32(d) {
		P = x
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap - d
	aq = d + x
	if aq != N {
		goto U
	}
	O = 0
V:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	P = O
f:
	R = P
	S = N
	as = d + v
	goto R
S:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, v, aW+j, d)
	goto T
U:
	O = aq
	goto V
P:
	Q = ar
	goto Q
F:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = i
	z = aX
	U = ay
	V = 0
W:
	az = T - U
	if uint32(az) < uint32(z) {
		goto X
	}
	A = z
Y:
	if A != 0 {
		goto Z
	}
	aE = V
aa:
	if aE != i {
		c = g
		goto a
	}
	goto G
X:
	A = az
	goto Y
Z:
	if uint32(A) < uint32(y) {
		goto ab
	}
	l = y
ac:
	aA = z - l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA
	aB = U + l
	if aB != T {
		goto ad
	}
	W = 0
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	aC = l + V
	aD = y - l
	if aD != 0 {
		y = aD
		z = aA
		U = W
		V = aC
		goto W
	}
	aE = aC
	goto aa
ab:
	l = A
	goto ac
ad:
	W = aB
	goto ae
l:
	Y = c
	goto d
}
func Fn14933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, h, K, q int32
	var g, au, v, av, b, L, aw, f, ax, i, ay, n, az, k, aA, l int32
	var aB, j, aC, o, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, N, bm, O, w, bn, r, P, s, x, y, Q, R, bo, bp, z int32
	var A, B, S, bq, br, C, bs, bt, T, U, bu, bv, V, W, bw, bx int32
	var by, bz, X, bA, bB, bC, bD, bE, bF, bG, Y, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, Z, ce, cf, cg int32
	var ch, ci, c, d, aa, cj, ab, D, ck, t, ac, u, E, F, ad, ae int32
	var cl, cm, G, H, I, af, cn, co, J, cp, cq, ag, ah, cr, p, cs int32
	e = 0
	ai = m.G0
	m.G0 = ai - 32
	aj = m.G0
	if aj < e {
		goto l
	}
	if l2 == l3 {
		goto m
	}
	am = Fn14875(m, l0, l2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto n
	}
	aq = Fn14875(m, l0, l3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(K)+132))
	g = *(*int32)(unsafe.Add(a, uint32(K)+128))
	if l4 != 0 {
		b = l4
		L = 0
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	v = Fn14379(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if v != 0 {
		b = v
		L = v
		goto d
	}
	p = 0
c:
	cs = m.G0
	m.G0 = cs + 32
	return p
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ak = Fn14877(m, l0, l1, l2, l4)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		p = ak
		goto c
	}
a:
	return 0
n:
	ao = Fn14858(m, l1, l3)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	p = ao
	goto c
o:
	as = Fn14858(m, l1, l2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	p = as
	goto c
d:
	Fn14384(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	f = Fn14386(m, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	i = Fn14386(m, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = Fn14386(m, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	k = Fn14386(m, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	l = Fn14386(m, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	j = Fn14386(m, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	o = Fn14386(m, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if o == 0 {
		c = b
		d = e
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if aE != 0 {
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	aM = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, aL, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		c = b
		d = e
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aP = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, i, aO, f, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		c = b
		d = e
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	aS = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, f, aR, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		c = b
		d = e
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aV = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, n, aU, f, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		c = b
		d = e
		goto b
	}
q:
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if aX != 0 {
		goto r
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	a5 = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, a4, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		c = b
		d = e
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	a8 = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, k, a7, f, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		c = b
		d = e
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bb = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, f, ba, b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		c = b
		d = e
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	be = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l, bd, f, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		c = b
		d = e
		goto b
	}
s:
	bg = Fn14457(m, j, i, k, h)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		c = b
		d = e
		goto b
	}
	bi = Fn14457(m, o, n, l, h)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		c = b
		d = e
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bk == 0 {
		goto t
	}
	bw = Fn14454(m, i, i, k, h)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		c = b
		d = e
		goto b
	}
	by = Fn14454(m, n, n, l, h)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		c = b
		d = e
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if bA != 0 {
		goto u
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if X != 0 {
		goto v
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	bK = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, Y, bJ, b)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK == 0 {
		c = b
		d = e
		goto b
	}
e:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bN = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, bM, f, j, b)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 0 {
		c = b
		d = e
		goto b
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	bP = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, o, b)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 0 {
		c = b
		d = e
		goto b
	}
	bR = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l, j, b)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == 0 {
		c = b
		d = e
		goto b
	}
	bT = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, k, i, l, b)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		c = b
		d = e
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bW = Fn14457(m, bV, f, k, h)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		c = b
		d = e
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bZ = Fn14460(m, f, bY, h)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		c = b
		d = e
		goto b
	}
	b1 = Fn14457(m, f, k, f, h)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		c = b
		d = e
		goto b
	}
	b3 = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, f, o, b)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 == 0 {
		c = b
		d = e
		goto b
	}
	b5 = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, j, l, j, b)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 == 0 {
		c = b
		d = e
		goto b
	}
	b7 = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, i, n, j, b)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 == 0 {
		c = b
		d = e
		goto b
	}
	b9 = Fn14457(m, f, f, i, h)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 0 {
		c = b
		d = e
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cb <= 0 {
		goto x
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	Z = cd & 1
y:
	if Z != 0 {
		goto z
	}
A:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ch = Fn14485(m, cg, f)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	c = b
	d = base.B2i32(ch != 0)
b:
	if c != 0 {
		goto B
	}
f:
	Fn14383(m, L)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	p = d
	goto c
p:
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aG = Fn14411(m, i, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		c = b
		d = e
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aJ = Fn14411(m, n, aI)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto q
	}
	c = b
	d = e
	goto b
r:
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aZ = Fn14411(m, k, aY)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		c = b
		d = e
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	a2 = Fn14411(m, l, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		goto s
	}
	c = b
	d = e
	goto b
t:
	bl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bl != 0 {
		V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		W = 0
		*(*int32)(unsafe.Add(a, uint32(V)+4)) = W
		*(*int32)(unsafe.Add(a, uint32(V)+12)) = W
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
		c = b
		d = 1
		goto b
	}
	if b != 0 {
		goto C
	}
g:
	bu = Fn14877(m, l0, l1, l2, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	c = 0
	d = bu
	goto b
C:
	N = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if N != 0 {
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = bm - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	r = *(*int32)(unsafe.Add(a, uint32(bn+O<<2)))
	if uint32(w) <= uint32(r) {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = w - r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P - s
	x = 1
	y = (P - x) & 15
	if s&x == 0 {
		z = s
		A = y
		goto i
	}
	Q = 1
	R = s - Q
	if y != 0 {
		z = R
		A = y - Q
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	z = R
	A = 15
i:
	if w == r+x {
		goto h
	}
	B = A
	S = z
E:
	if B == 0 {
		goto F
	}
	C = B - 1
G:
	if C != 0 {
		goto H
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bt
	T = 15
I:
	U = S - 2
	if U != 0 {
		B = T
		S = U
		goto E
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	goto g
D:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N - 1
	goto g
F:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	C = 15
	goto G
H:
	T = C - 1
	goto I
u:
	if X != 0 {
		goto J
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	bF = Fn14411(m, f, bE)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF != 0 {
		goto e
	}
	c = b
	d = e
	goto b
J:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bC = Fn14411(m, bB, j)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC != 0 {
		goto w
	}
	c = b
	d = e
	goto b
v:
	bH = Fn14411(m, f, Y)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto e
	}
	c = b
	d = e
	goto b
x:
	Z = 0
	goto y
z:
	ce = Fn14447(m, f, f, h)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 0 {
		c = b
		d = e
		goto b
	}
	goto A
B:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aa != 0 {
		goto K
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ab = cj - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ab
	D = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+20))
	t = *(*int32)(unsafe.Add(a, uint32(ck+ab<<2)))
	if uint32(D) <= uint32(t) {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = D - t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac - u
	E = 1
	F = (ac - E) & 15
	if u&E == 0 {
		G = u
		H = F
		goto k
	}
	ad = 1
	ae = u - ad
	if F != 0 {
		G = ae
		H = F - ad
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cm
	G = ae
	H = 15
k:
	if D == t+E {
		goto j
	}
	I = H
	af = G
L:
	if I == 0 {
		goto M
	}
	J = I - 1
N:
	if J != 0 {
		goto O
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cq
	ag = 15
P:
	ah = af - 2
	if ah != 0 {
		I = ag
		af = ah
		goto L
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aa - 1
	goto f
M:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = co
	J = 15
	goto N
O:
	ag = J - 1
	goto P
}
func Fn14944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, f, aa int32
	var d, ab, t, ac, j, ad, k, ae, u, af, e, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, v int32
	var w, bS, bT, bU, x, bV, bW, bX, y, z, bY, bZ, b0, A, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, B, ca, C, cb, cc, cd, ce, D, c int32
	var E, cf, F, l, cg, g, G, h, n, o, H, I, ch, ci, p, q int32
	var r, J, cj, ck, s, cl, cm, K, L, i, cn int32
	b = 0
	N = m.G0
	m.G0 = N - 32
	O = m.G0
	if O < b {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if Q == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if U == 0 {
		goto i
	}
	Fn14384(m, l4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = Fn14386(m, l4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	d = Fn14386(m, l4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	t = Fn14386(m, l4)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	j = Fn14386(m, l4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	k = Fn14386(m, l4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	u = Fn14386(m, l4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = Fn14386(m, l4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if e == 0 {
		c = b
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aj = Fn14460(m, k, ah, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		c = b
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+128))
	ao = m.T0[an].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, e, al, k, l4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		c = b
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+128))
	at = m.T0[as].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, e, aq, e, l4)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		c = b
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+128))
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, u, av, e, l4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		c = b
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aC = Fn14460(m, d, aA, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		c = b
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+128))
	aH = m.T0[aG].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, d, aE, d, l4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		c = b
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+132))
	aM = m.T0[aL].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, j, aJ, l4)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		c = b
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+128))
	aQ = m.T0[aP].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, t, j, d, l4)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		c = b
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+128))
	aW = m.T0[aV].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, e, aS, aT, l4)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		c = b
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+128))
	a2 = m.T0[a1].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, d, aY, aZ, l4)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		c = b
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a5 = Fn14454(m, d, d, e, a4)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		c = b
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+128))
	ba = m.T0[a9].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, d, a7, d, l4)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		c = b
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+128))
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, bc, bd, l4)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		c = b
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bk = Fn14454(m, e, bi, f, bj)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		c = b
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+128))
	bo = m.T0[bn].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, e, e, d, l4)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		c = b
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	br = Fn14454(m, e, e, t, bq)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		c = b
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bv = Fn14457(m, f, f, bt, bu)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		c = b
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+132))
	bz = m.T0[by].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, f, l4)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		c = b
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+128))
	bE = m.T0[bD].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, f, bB, l4)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		c = b
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bH = Fn14457(m, f, e, f, bG)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		c = b
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+128))
	bM = m.T0[bL].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, d, bJ, k, l4)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		c = b
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+128))
	bQ = m.T0[bP].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, d, j, d, l4)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		c = b
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+148))
	if w != 0 {
		goto j
	}
	x = v
k:
	bV = *(*int32)(unsafe.Add(a, uint32(x)+140))
	bW = m.T0[bV].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, d, l4)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		c = b
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+144))
	if z != 0 {
		goto l
	}
	A = y
m:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+128))
	b3 = m.T0[b2].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b1, u, d, l4)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 == 0 {
		c = b
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+128))
	b8 = m.T0[b7].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b5, f, d, l4)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 == 0 {
		c = b
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(ca)+152))
	if C != 0 {
		goto n
	}
	cd = Fn14415(m, B, 1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd == 0 {
		c = b
		goto b
	}
o:
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = D
	c = D
b:
	if l4 != 0 {
		goto p
	}
d:
	i = c
c:
	cn = m.G0
	m.G0 = cn + 32
	return i
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	R = Fn14871(m, l0, l1)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		i = R
		goto c
	}
a:
	return 0
i:
	V = Fn14858(m, l1, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto q
	}
	X = Fn14878(m, l0, l1, l4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	i = base.B2i32(X != 0)
	goto c
q:
	i = 0
	goto c
j:
	bS = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, d, l4)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS == 0 {
		c = b
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = bU
	goto k
l:
	bY = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, d, l4)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY == 0 {
		c = b
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = b0
	goto m
n:
	cb = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, l0, B, l4)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb != 0 {
		goto o
	}
	c = b
	goto b
p:
	E = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if E != 0 {
		goto r
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	F = cf - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = F
	l = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	cg = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	g = *(*int32)(unsafe.Add(a, uint32(cg+F<<2)))
	if uint32(l) <= uint32(g) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	h = l - g
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = G - h
	n = 1
	o = (G - n) & 15
	if h&n == 0 {
		p = h
		q = o
		goto f
	}
	H = 1
	I = h - H
	if o != 0 {
		p = I
		q = o - H
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ci
	p = I
	q = 15
f:
	if l == g+n {
		goto e
	}
	r = q
	J = p
s:
	if r == 0 {
		goto t
	}
	s = r - 1
u:
	if s != 0 {
		goto v
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = cm
	K = 15
w:
	L = J - 2
	if L != 0 {
		r = K
		J = L
		goto s
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = g
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = E - 1
	goto d
t:
	cj = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ck
	s = 15
	goto u
v:
	K = s - 1
	goto w
}
func Fn15230(m *base.Module, l0 int32) int32 {
	a := m.M
	var c2, C, d, c3, a3, k, c4, ad, ae, af, c5, a4, c6, ag, D, a5 int32
	var a6, a7, ah, a8, a9, ai, aj, ba, bb, ak, al, bc, am, an, bd, ao int32
	var ap, be, bf, bg, bh, bi, bj, bk, bl, c7, aq, bm, bn, ar, bo, as int32
	var at, bp, au, av, bq, aw, ax, br, bs, ay, c8, c9, bt, da, db, dc int32
	var q, dd, b, de, df, e, dg, r, dh, i, l, az, di, c, bu, bv int32
	var E, F, dj, dk, n, o, f, aA, bw, aB, bx, s, t, by, bz, aC int32
	var bA, bB, aD, bC, bD, bE, bF, bG, G, dl, bH, aE, bI, aF, bJ, aG int32
	var bK, bL, bM, bN, bO, H, bP, dm, I, bQ, bR, aH, aI, J, bS, bT int32
	var dn, K, bU, bV, do, L, bW, bX, bY, bZ, u, b0, dp, N, b1, aJ int32
	var aK, O, b2, b3, dq, P, b4, b5, dr, Q, b6, b7, b8, j, b9, v int32
	var ds, ca, aL, R, dt, w, cb, cc, cd, du, dv, aM, aN, ce, cf, cg int32
	var ch, ci, S, T, x, y, cj, ck, aO, U, dw, z, cl, cm, cn, dx int32
	var dy, aP, aQ, co, cp, cq, cr, cs, V, W, dz, dA, dB, dC, dD, ct int32
	var dE, dF, dG, dH, aR, dI, dJ, cu, dK, dL, dM, dN, dO, dP, cv, dQ int32
	var dR, dS, dT, aS, dU, p, cw, cx, aT, X, dV, A, cy, cz, cA, dW int32
	var dX, aU, aV, cB, cC, cD, cE, cF, Y, Z, cG, dY, aa, dZ, cH, d0 int32
	var d1, d2, d3, d4, cI, d5, cJ, d6, g, cK, d7, cL, aW, d8, ab, cM int32
	var ac, aX, aY, cN, cO, d9, ea, aZ, a0, a1, cP, eb, ec, a2, ed, ee int32
	var cQ, cR, ef, B, h, eg, eh, cS, ei, ej, ek, cT, el, em, en, cU int32
	var eo, ep, eq, cV, er, es, et, cW, eu, ev, ew, cX, ex, ey, ez, cY int32
	var eA, eB, eC, cZ, eD, eE, eF, c0, eG, c1 int32
	_ = ds
	c2 = m.G0
	C = c2 - 16
	m.G0 = C
	d = C + 12
	if l0 == 0 {
		goto x
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a3 = c3
y:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(d))) = 9
	B = 1
d:
	if B != 0 {
		goto B
	}
	c1 = 0
C:
	m.G0 = C + 16
	return c1
x:
	a3 = 0
	goto y
D:
	if a3 != 0 {
		B = 1
		goto d
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(k)+4))
	af = ae - 1
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if c5&4 != 0 {
		goto E
	}
	if ae == 0 {
		goto F
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(k)))
	aq = *(*int32)(unsafe.Add(a, uint32(c7+af<<2)))
	bm = 0
	bn = 16
	ar = int32(uint32(aq) >> (uint(bn) % 32))
	if ar != 0 {
		goto G
	}
	bo = bm
H:
	if ar != 0 {
		goto I
	}
	as = aq
J:
	at = int32(uint32(as) >> 8)
	if at != 0 {
		goto K
	}
	bp = 0
L:
	if at != 0 {
		goto M
	}
	au = as
N:
	av = int32(uint32(au) >> 4)
	if av != 0 {
		goto O
	}
	bq = 0
P:
	if av != 0 {
		goto Q
	}
	aw = au
R:
	ax = int32(uint32(aw) >> 2)
	if ax != 0 {
		goto S
	}
	br = 0
T:
	if ax != 0 {
		goto U
	}
	bs = aw
V:
	ay = af<<5 | base.B2i32(aq != bm) | bo | bp | bq | br + base.B2i32(1 < uint32(bs))
l:
	if 32769 <= ay {
		goto W
	}
	db = Fn15229(m, l0, d)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db == 0 {
		B = 0
		goto d
	}
	q = 0
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	b = Fn14379(m, dd)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if b == 0 {
		g = q
		goto b
	}
	Fn14384(m, b)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	e = Fn14386(m, b)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	r = Fn14386(m, b)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if r == 0 {
		g = q
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	az = 0
	di = m.G0
	c = di - 16
	if i != 0 {
		goto X
	}
	bu = az
Y:
	if bu == 0 {
		goto Z
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if dj&4 == 0 {
		goto aa
	}
ab:
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	o = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if n < o {
		goto ac
	}
	f = o
ad:
	if f <= 0 {
		H = az
		goto ae
	}
	aA = F
	bw = az
	aB = E
	bx = f
af:
	s = *(*int32)(unsafe.Add(a, uint32(aA)))
	t = *(*int32)(unsafe.Add(a, uint32(aB)))
	by = s ^ t
	bz = 31
	aC = (s - t ^ t | by ^ s) >> (uint(bz) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aC
	bA = -1
	bB = aC ^ bA
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bB
	aD = (t ^ (s ^ (t - s) | by)) >> (uint(bz) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aD
	bC = aD ^ bA
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bC
	bD = 1
	bE = bC&(aC|bw&bB) | aD&bD
	bF = 4
	bG = bx - bD
	if bG != 0 {
		aA = aA + bF
		bw = bE
		aB = aB + bF
		bx = bG
		goto af
	}
	H = bE
ae:
	if n <= o {
		u = H
		goto m
	}
	bP = n - f
	if bP&1 != 0 {
		goto ag
	}
	aH = H
	aI = f
ah:
	if bP == 1 {
		u = aH
		goto m
	}
	J = F + aI<<2
	bS = n - aI
	bT = aH
ai:
	dn = *(*int32)(unsafe.Add(a, uint32(J)))
	if dn != 0 {
		goto aj
	}
	K = -1
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	bU = -1
	bV = K ^ bU
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bV
	do = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if do != 0 {
		goto al
	}
	L = bU
am:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	bW = L ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bW
	bX = 1
	bY = bW&bX | L&(bV&bX|bT&K)
	bZ = bS - 2
	if bZ != 0 {
		J = J + 8
		bS = bZ
		bT = bY
		goto ai
	}
	u = bY
m:
	if o <= n {
		j = u
		goto c
	}
	b0 = o - f
	if b0&1 != 0 {
		goto an
	}
	aJ = u
	aK = f
ao:
	if b0 == 1 {
		j = aJ
		goto c
	}
	O = E + aK<<2
	b2 = o - aK
	b3 = aJ
ap:
	dq = *(*int32)(unsafe.Add(a, uint32(O)))
	if dq != 0 {
		goto aq
	}
	P = -1
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	b4 = -1
	b5 = P ^ b4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b5
	dr = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if dr != 0 {
		goto as
	}
	Q = b4
at:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	b6 = Q ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b6
	b7 = b6 | Q&(b5|b3&P)
	b8 = b2 - 2
	if b8 != 0 {
		O = O + 8
		b2 = b8
		b3 = b7
		goto ap
	}
	j = b7
c:
	b9 = j
au:
	if b9 <= 0 {
		goto av
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ds = 23346280
	if v == 0 {
		goto aw
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if aL != 0 {
		goto ax
	}
	R = 1
ay:
	dt = *(*int32)(unsafe.Add(a, _consts[145]))
	if aL != dt {
		S = R
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cb = *(*int32)(unsafe.Add(a, _consts[146]))
	if cb < w {
		S = R
		goto e
	}
	if aL != 0 {
		goto az
	}
	cc = -1
aA:
	if w < cb {
		goto n
	}
	if w <= 0 {
		goto aB
	}
	cd = w<<2 - 4
	du = *(*int32)(unsafe.Add(a, uint32(v)))
	dv = *(*int32)(unsafe.Add(a, _consts[147]))
	aM = cd + du
	aN = dv + cd
	ce = w + 1
aC:
	cf = *(*int32)(unsafe.Add(a, uint32(aM)))
	cg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if uint32(cg) < uint32(cf) {
		S = R
		goto e
	}
	if uint32(cf) < uint32(cg) {
		goto n
	}
	ch = 4
	ci = ce - 1
	if 2 <= ci {
		aM = aM - ch
		aN = aN - ch
		ce = ci
		goto aC
	}
	T = 0
i:
	if T <= 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if y != 0 {
		goto aD
	}
	cj = 0
aE:
	if cj == 0 {
		goto aF
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aO != 0 {
		goto aG
	}
	U = 1
aH:
	dw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if aO != dw {
		V = U
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if cl < z {
		V = U
		goto f
	}
	if aO != 0 {
		goto aI
	}
	cm = -1
aJ:
	if z < cl {
		goto p
	}
	if z <= 0 {
		goto aK
	}
	cn = z<<2 - 4
	dx = *(*int32)(unsafe.Add(a, uint32(x)))
	dy = *(*int32)(unsafe.Add(a, uint32(y)))
	aP = cn + dx
	aQ = dy + cn
	co = z + 1
aL:
	cp = *(*int32)(unsafe.Add(a, uint32(aP)))
	cq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if uint32(cq) < uint32(cp) {
		V = U
		goto f
	}
	if uint32(cp) < uint32(cq) {
		goto p
	}
	cr = 4
	cs = co - 1
	if 2 <= cs {
		aP = aP - cr
		aQ = aQ - cr
		co = cs
		goto aL
	}
	W = 0
j:
	if 0 <= W {
		goto o
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dC = Fn14397(m, e, dz, dA, dB, b)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if dC == 0 {
		g = q
		goto b
	}
	ct = 0
	dE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if dE != 1 {
		aR = ct
		goto q
	}
	dF = *(*int32)(unsafe.Add(a, uint32(e)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	if dG != 1 {
		aR = ct
		goto q
	}
	dH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aR = base.B2i32(dH == 0)
q:
	if aR != 0 {
		goto aM
	}
o:
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dI | 8
aM:
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cu = Fn15228(m, dJ, b, 0)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if cu < 0 {
		g = q
		goto b
	}
	if cu == 0 {
		goto aN
	}
aO:
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dO = Fn14396(m, e, r, dM, dN, b)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if dO == 0 {
		g = q
		goto b
	}
	cv = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if dQ != 1 {
		aS = cv
		goto r
	}
	dR = *(*int32)(unsafe.Add(a, uint32(r)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if dS != 1 {
		aS = cv
		goto r
	}
	dT = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aS = base.B2i32(dT == 0)
r:
	if aS == 0 {
		goto aP
	}
aQ:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p == 0 {
		goto h
	}
	if e != 0 {
		goto aR
	}
	cw = 0
aS:
	if cw == 0 {
		goto aT
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aT != 0 {
		goto aU
	}
	X = 1
aV:
	dV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aT != dV {
		Y = X
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cy < A {
		Y = X
		goto g
	}
	if aT != 0 {
		goto aW
	}
	cz = -1
aX:
	if A < cy {
		goto s
	}
	if A <= 0 {
		goto aY
	}
	cA = A<<2 - 4
	dW = *(*int32)(unsafe.Add(a, uint32(p)))
	dX = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = cA + dW
	aV = dX + cA
	cB = A + 1
aZ:
	cC = *(*int32)(unsafe.Add(a, uint32(aU)))
	cD = *(*int32)(unsafe.Add(a, uint32(aV)))
	if uint32(cD) < uint32(cC) {
		Y = X
		goto g
	}
	if uint32(cC) < uint32(cD) {
		goto s
	}
	cE = 4
	cF = cB - 1
	if 2 <= cF {
		aU = aU - cE
		aV = aV - cE
		cB = cF
		goto aZ
	}
	Z = 0
k:
	if Z == 0 {
		goto h
	}
	cG = 64
a0:
	dY = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cG | dY
h:
	aa = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cH = Fn15228(m, dZ, b, aa)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if cH < 0 {
		g = aa
		goto b
	}
	if cH != 0 {
		goto a1
	}
	cJ = 1
a2:
	d6 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cJ | d6
a3:
	g = 1
b:
	if b != 0 {
		goto a4
	}
t:
	Fn14383(m, b)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	B = g
	goto d
z:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c4 != 0 {
		goto D
	}
	goto A
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 0 < a4 {
		goto a5
	}
	bk = ad
a6:
	if ae != 0 {
		goto a7
	}
	bl = 0
a8:
	ay = bl
	goto l
a5:
	c6 = *(*int32)(unsafe.Add(a, uint32(k)))
	ag = c6
	D = af
	a5 = ad
	a6 = a4
	a7 = ad
a9:
	if D != 0 {
		goto ba
	}
	ah = -1
bb:
	a8 = 0
	a9 = 16
	ai = *(*int32)(unsafe.Add(a, uint32(ag)))
	aj = int32(uint32(ai) >> (uint(a9) % 32))
	if aj != 0 {
		goto bc
	}
	ba = a8
bd:
	bb = 0
	if aj != 0 {
		goto be
	}
	ak = ai
bf:
	al = int32(uint32(ak) >> 8)
	if al != 0 {
		goto bg
	}
	bc = bb
bh:
	if al != 0 {
		goto bi
	}
	am = ak
bj:
	an = int32(uint32(am) >> 4)
	if an != 0 {
		goto bk
	}
	bd = 0
bl:
	if an != 0 {
		goto bm
	}
	ao = am
bn:
	ap = int32(uint32(ao) >> 2)
	if ap != 0 {
		goto bo
	}
	be = 0
bp:
	if ap != 0 {
		goto bq
	}
	bf = ao
br:
	if D != 0 {
		goto bs
	}
	bg = ba | base.B2i32(ai != bb) | bc | bd | be + base.B2i32(1 < uint32(bf))
bt:
	bh = (ah^-1)&32 + a5 + bg
	bi = 1
	bj = a6 - bi
	if bj != 0 {
		ag = ag + 4
		D = D - bi
		a5 = bh
		a6 = bj
		a7 = ah
		goto a9
	}
	bk = bh
	goto a6
ba:
	ah = a7
	goto bb
bc:
	ba = a9
	goto bd
be:
	ak = aj
	goto bf
bg:
	bc = 8
	goto bh
bi:
	am = al
	goto bj
bk:
	bd = 4
	goto bl
bm:
	ao = an
	goto bn
bo:
	be = 2
	goto bp
bq:
	bf = ap
	goto br
bs:
	bg = a8
	goto bt
a7:
	bl = bk
	goto a8
F:
	ay = 0
	goto l
G:
	bo = bn
	goto H
I:
	as = ar
	goto J
K:
	bp = 8
	goto L
M:
	au = at
	goto N
O:
	bq = 4
	goto P
Q:
	aw = av
	goto R
S:
	br = 2
	goto T
U:
	bs = ax
	goto V
W:
	Fn15026(m)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	Fn15027(m, 8983188, 171, 8724506)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bt = 0
	Fn15028(m, 5, 103, bt, bt)
	a = m.M
	da = m.ExcPending
	if da == 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = 257
		B = 0
		goto d
	}
a:
	return 0
X:
	bu = l
	goto Y
Z:
	bv = 0
	b9 = base.B2i32(i == bv) - base.B2i32(l == bv)
	goto au
bu:
	G = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bH = G - dl
	if bH != 0 {
		j = bH
		goto c
	}
	aE = 0
	if G <= aE {
		j = aE
		goto c
	}
	bI = G<<2 - 4
	aF = bI + E
	bJ = G + 1
	aG = F + bI
bv:
	bK = *(*int32)(unsafe.Add(a, uint32(aG)))
	bL = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bK == bL {
		goto bw
	}
	if uint32(bL) < uint32(bK) {
		goto bx
	}
	bO = -1
by:
	j = bO
	goto c
aa:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if dk&4 == 0 {
		goto bu
	}
	goto ab
ac:
	f = n
	goto ad
bw:
	bM = 4
	bN = bJ - 1
	if 2 <= bN {
		aF = aF - bM
		bJ = bN
		aG = aG - bM
		goto bv
	}
	j = aE
	goto c
bx:
	bO = 1
	goto by
ag:
	dm = *(*int32)(unsafe.Add(a, uint32(F+f<<2)))
	if dm != 0 {
		goto bz
	}
	I = -1
bA:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	bQ = I ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bQ
	bR = 1
	aH = bQ&bR | I&H
	aI = f + bR
	goto ah
bz:
	I = 0
	goto bA
aj:
	K = 0
	goto ak
al:
	L = 0
	goto am
an:
	dp = *(*int32)(unsafe.Add(a, uint32(E+f<<2)))
	if dp != 0 {
		goto bB
	}
	N = -1
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	b1 = N ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b1
	aJ = b1 | N&u
	aK = f + 1
	goto ao
bB:
	N = 0
	goto bC
aq:
	P = 0
	goto ar
as:
	Q = 0
	goto at
av:
	cG = 32
	goto a0
aw:
	if v != 0 {
		goto bD
	}
	ca = 1
bE:
	T = ca
	goto i
bD:
	ca = -1
	goto bE
ax:
	R = -1
	goto ay
e:
	T = S
	goto i
az:
	cc = 1
	goto aA
n:
	S = cc
	goto e
aB:
	T = 0
	goto i
aD:
	cj = x
	goto aE
aF:
	if x != 0 {
		goto bF
	}
	ck = base.B2i32(y != 0)
bG:
	W = ck
	goto j
bF:
	ck = -1
	goto bG
aG:
	U = -1
	goto aH
f:
	W = V
	goto j
aI:
	cm = 1
	goto aJ
p:
	V = cm
	goto f
aK:
	W = 0
	goto j
aN:
	dL = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dL | 16
	goto aO
aP:
	dU = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dU | 32
	goto aQ
aR:
	cw = p
	goto aS
aT:
	if p != 0 {
		goto bH
	}
	cx = base.B2i32(e != 0)
bI:
	Z = cx
	goto k
bH:
	cx = -1
	goto bI
aU:
	X = -1
	goto aV
g:
	Z = Y
	goto k
aW:
	cz = 1
	goto aX
s:
	Y = cz
	goto g
aY:
	Z = 0
	goto k
a1:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d1 != 0 {
		goto a3
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d3 = Fn14485(m, e, d2)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if d3 == 0 {
		g = aa
		goto b
	}
	cI = Fn15228(m, e, b, 0)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if cI < 0 {
		g = aa
		goto b
	}
	if cI != 0 {
		g = 1
		goto b
	}
	cJ = 2
	goto a2
a4:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cK != 0 {
		goto bJ
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cL = d7 - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cL
	aW = *(*int32)(unsafe.Add(a, uint32(b)+32))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(d8+cL<<2)))
	if uint32(aW) <= uint32(ab) {
		goto u
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = aW - ab
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cM - ac
	aX = 1
	aY = (cM - aX) & 15
	if ac&aX == 0 {
		aZ = ac
		a0 = aY
		goto v
	}
	cN = 1
	cO = ac - cN
	if aY != 0 {
		aZ = cO
		a0 = aY - cN
		goto v
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ea
	aZ = cO
	a0 = 15
v:
	if aW == ab+aX {
		goto u
	}
	a1 = a0
	cP = aZ
bK:
	if a1 == 0 {
		goto bL
	}
	a2 = a1 - 1
bM:
	if a2 != 0 {
		goto bN
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ee
	cQ = 15
bO:
	cR = cP - 2
	if cR != 0 {
		a1 = cQ
		cP = cR
		goto bK
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	goto t
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cK - 1
	goto t
bL:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ec
	a2 = 15
	goto bM
bN:
	cQ = a2 - 1
	goto bO
B:
	h = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if h&8 != 0 {
		goto bP
	}
bQ:
	if h&16 != 0 {
		goto bR
	}
bS:
	if h&32 != 0 {
		goto bT
	}
bU:
	if h&64 != 0 {
		goto bV
	}
bW:
	if h&4 != 0 {
		goto bX
	}
bY:
	if h&1 != 0 {
		goto bZ
	}
b0:
	if h&2 != 0 {
		goto b1
	}
b2:
	if h&128 != 0 {
		goto b3
	}
b4:
	if h&256 != 0 {
		goto b5
	}
w:
	c1 = base.B2i32(h == 0)
	goto C
bP:
	Fn15026(m)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	Fn15027(m, 8983188, 128, 8420164)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	cS = 0
	Fn15028(m, 5, 120, cS, cS)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto bQ
bR:
	Fn15026(m)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	Fn15027(m, 8983188, 130, 8420164)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	cT = 0
	Fn15028(m, 5, 119, cT, cT)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto bS
bT:
	Fn15026(m)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	Fn15027(m, 8983188, 132, 8420164)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	cU = 0
	Fn15028(m, 5, 116, cU, cU)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto bU
bV:
	Fn15026(m)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	Fn15027(m, 8983188, 134, 8420164)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	cV = 0
	Fn15028(m, 5, 115, cV, cV)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	goto bW
bX:
	Fn15026(m)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	Fn15027(m, 8983188, 136, 8420164)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	cW = 0
	Fn15028(m, 5, 121, cW, cW)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto bY
bZ:
	Fn15026(m)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	Fn15027(m, 8983188, 138, 8420164)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	cX = 0
	Fn15028(m, 5, 117, cX, cX)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	goto b0
b1:
	Fn15026(m)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	Fn15027(m, 8983188, 140, 8420164)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	cY = 0
	Fn15028(m, 5, 118, cY, cY)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto b2
b3:
	Fn15026(m)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	Fn15027(m, 8983188, 142, 8420164)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	cZ = 0
	Fn15028(m, 5, 126, cZ, cZ)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto b4
b5:
	Fn15026(m)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	Fn15027(m, 8983188, 144, 8420164)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	c0 = 0
	Fn15028(m, 5, 103, c0, c0)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto w
	goto w
}
func Fn15494(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, Q, c, R, S, q, T, U, V, W, r, s, e, X, Y, Z int32
	var aa, ab, t, ac, ad, u, i, v, ae, af, ag, ah, w, ai, j, aj int32
	var d, h, x, y, ak, al, am, an, ao, ap, aq, ar, as, k, at, z int32
	var au, av, A, aw, B, ax, l, C, ay, az, aA, n, aB, aC, aD, aE int32
	var D, aF, aG, E, aH, b, f, aI, aJ, F, G, aK, aL, aM, aN, aO int32
	var aP, aQ, H, aR, aS, I, aT, J, o, aU, aV, aW, K, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, L, a8, a9, ba, bb, bc, N, bd int32
	var be, bf, bg, bh, O, bi, bj, P, bk, bl, g int32
	_, _, _, _, _, _ = V, ae, aI, a3, a9, be
	p = 0
	Q = m.G0
	c = Q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	if l0 == p {
		goto i
	}
	Fn15714(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2048
	V = Fn15030(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if s == 0 {
		goto j
	}
	u = s
	i = r
k:
	v = *(*int32)(unsafe.Add(a, uint32(u)+48))
	if v == 0 {
		goto e
	}
	if v == i {
		goto e
	}
	ae = Fn15033(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn15027(m, 8986797, 261, 8419465)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 6, 786691, w, w)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	Fn15714(m, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
	bk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15528(m, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	g = P
c:
	m.G0 = c + 16
	return g
i:
	Fn15026(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15027(m, 8986797, 225, 8419465)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 6, 786690, q, q)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		g = -2
		goto c
	}
a:
	return 0
l:
	be = Fn15031(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn15027(m, 8986797, 314, 8419465)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	O = 0
	Fn15028(m, 6, 150, O, O)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	g = -2
	goto c
m:
	a9 = Fn15033(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn15027(m, 8986797, 268, 8419465)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	N = 0
	Fn15028(m, 6, 134, N, N)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
d:
	a3 = Fn15033(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn15665(m, e)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn15027(m, 8986797, 249, 8419465)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	L = 0
	Fn15028(m, 6, 134, L, L)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
j:
	e = Fn15661(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = Fn15657(m, e, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = Fn15533(m, ab, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = t
	if t == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = e
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = e
	i = ad
	goto k
e:
	j = Fn15524(m, i, 11)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if j == 0 {
		goto m
	}
	d = 0
	h = 1
n:
	if d == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x - y
	if y < x {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn15908(m, ak, 8986797, 170)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn16042(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn15908(m, d, 8986797, 173)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
f:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15528(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if h == 1 {
		goto o
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(av)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = Fn15149(m, A, 11, j, aw, 9995, 9996, 9997)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if B == 0 {
		goto l
	}
	l = B
	C = A
p:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = Fn15525(m, C, az, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	if n == 0 {
		goto q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = Fn15659(m, aC, aD, c+12, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aG != 0 {
		b = l
		f = D
		goto g
	}
	E = D
r:
	Fn15528(m, n)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	b = l
	f = E
g:
	if uint32(h) <= 1 {
		goto s
	}
t:
	aI = Fn15031(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if f == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	aS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if I == 0 {
		goto v
	}
	aT = *(*int32)(unsafe.Add(a, uint32(I)+108))
	J = aT
w:
	o = m.T0[aS].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	if o == 0 {
		goto x
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aZ = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, o, f, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15528(m, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	g = base.B2i32(aZ != 0)
	goto c
o:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = Fn15147(m, ar, 11, j, as, 9995, 9996, 9997)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if k != 0 {
		au = *(*int32)(unsafe.Add(a, uint32(k)+12))
		l = k
		C = au
		goto p
	}
	z = 0
	b = z
	f = z
	goto g
q:
	E = 0
	goto r
s:
	if f == 0 {
		d = b
		h = h + 1
		goto n
	}
	goto t
u:
	if b == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F - G
	if G < F {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15908(m, aK, 8986797, 170)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn16042(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn15908(m, b, 8986797, 173)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
h:
	Fn15026(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn15027(m, 8986797, 344, 8419465)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	H = 0
	Fn15028(m, 6, 150, H, H)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	g = -2
	goto c
v:
	J = 0
	goto w
x:
	Fn15026(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn15027(m, 8986797, 358, 8419465)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	K = 0
	Fn15028(m, 6, 134, K, K)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, w, k, x, f, y, z, A, B, e, C, c, D, E, F, G int32
	var H, I, J, K, L, N, O, P, Q, R, S, l, T, g, d, U int32
	var b, n, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, o, ak, al, am, an, ao, h, ap, p, i, aq, j, ar, q, as int32
	var at, r, s, t, u, au int32
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < 0 {
		goto h
	}
	k = Fn19886(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	if k != 0 {
		goto i
	}
j:
	Fn15825(m, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	if j == 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)+4))
	q = ar
l:
	Fn15825(m, q)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn19887(m, j)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = r
	u = r
m:
	au = m.G0
	m.G0 = au + 32
	return u
h:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
n:
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if s != 0 {
		goto o
	}
p:
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if t != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 23584784
	u = 1
	goto m
i:
	f = Fn15906(m, 164, 8976374, 486)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f != 0 {
		goto s
	}
	p = 0
t:
	i = p
f:
	if i != 0 {
		goto n
	}
	goto j
s:
	z = Fn15824(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto u
	}
	e = Fn15829(m, f, 17)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e == 0 {
		l = 0
		goto g
	}
	c = l1
e:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	switch D {
	case 0:
		goto v
	default:
	case 42:
		goto w
	case 43:
		goto x
	case 44:
		goto y
	case 45:
		goto z
	case 48:
		goto A
	case 49:
		goto B
	case 50:
		goto C
	}
c:
	c = c + 8
	goto e
u:
	Fn15908(m, f, 8976374, 489)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = 0
	goto f
g:
	if l == 0 {
		goto D
	}
	g = 0
	if f == g {
		h = g
		goto b
	}
	d = Fn15829(m, f, 18)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if d == 0 {
		h = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	b = l1
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	switch n - 105 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5:
		goto J
	case 6:
		goto K
	default:
	}
	switch n {
	case 0:
		goto L
	default:
	case 4:
		goto M
	}
N:
	b = b + 8
	goto d
v:
	l = 1
	goto g
z:
	R = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if R != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = S
	goto c
y:
	P = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if P != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Q
	c = c + 8
	goto e
C:
	N = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if N != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = O
	c = c + 8
	goto e
A:
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if K != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	c = c + 8
	goto e
B:
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if I != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	c = c + 8
	goto e
x:
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if G != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = H
	c = c + 8
	goto e
w:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if E != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	c = c + 8
	goto e
D:
	Fn15825(m, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = 0
	goto f
b:
	if h == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f)+156)) = 1
	p = f
	goto t
L:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ad == 0 {
		h = g
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ae == 0 {
		h = g
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if af == 0 {
		h = g
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ag == 0 {
		h = g
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if ah == 0 {
		h = g
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ai == 0 {
		h = g
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if aj == 0 {
		h = g
		goto b
	}
	o = Fn16108(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	if o == 0 {
		h = g
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	an = m.T0[am].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, al, 10136, 10137, 10138, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	h = base.B2i32(an != 0)
	goto b
K:
	ac = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ac
	goto N
J:
	ab = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ab
	b = b + 8
	goto d
I:
	aa = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aa
	b = b + 8
	goto d
H:
	Z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Z
	b = b + 8
	goto d
G:
	Y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y
	b = b + 8
	goto d
F:
	X = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = X
	b = b + 8
	goto d
E:
	W = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = W
	b = b + 8
	goto d
M:
	V = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	b = b + 8
	goto d
O:
	Fn15825(m, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	i = 0
	goto f
k:
	q = 0
	goto l
o:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = i
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(t))) = l0
	goto r
}
func Fn18130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var g, X, b, Y, e, Z, A, B, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, C, D, E, F, j, G, f, H, c, aj, ak, al, n, I, am int32
	var an, ao, ap, aq, ar, as, at, k, au, J, K, o, p, L, av, N int32
	var aw, q, ax, O, ay, P, az, aA, aB, aC, aD, aE, aF, aG, l, r int32
	var h, aH, s, aI, Q, aJ, i, aK, t, aL, aM, aN, u, v, w, aO int32
	var aP, R, aQ, d, aR, aS, aT, x, y, S, T, U, aU, aV, aW, aX int32
	var aY, aZ, a0, V int32
	var z, a1, a2, a3, a4, W, a5, a6 int64
	_, _, _, _, _, _ = ac, ag, aC, aF, aS, aU
	g = 0
	X = m.G0
	b = X - 176
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = Fn17133(m, Y, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	A = -1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if e != 0 {
		goto i
	}
	V = g
j:
	m.G0 = b + 176
	return V
a:
	return 0
i:
	B = 123
	aa = Fn14306(m, e, b+144, 16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 16 {
		goto k
	}
	ac = Fn15030(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b + 144
	ae = Fn18115(m, b+172, 16, b+136, b+140, b+132, b+128)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn15031(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ae <= 0 {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ai)))
	D = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if D != 0 {
		goto l
	}
	if C != 6 {
		d = g
		goto b
	}
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)+140))
	F = *(*int32)(unsafe.Add(a, uint32(b)+128))
	j = int32(uint32(E+7) >> 3)
	if D != 0 {
		goto n
	}
	if F != 0 {
		goto o
	}
	G = 4
	f = int32(uint32(E+15)>>(uint(G)%32))*5 + j<<1 + G
c:
	if 102400 < uint32(f) {
		goto p
	}
	H = 0
	c = Fn15905(m, f, 8974694, 133)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if c == 0 {
		x = e
		y = H
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	ak = Fn14306(m, e, c, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != f {
		goto q
	}
	if l2 != 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if I != 0 {
		L = I
		goto s
	}
t:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if an != 0 {
		goto u
	}
v:
	K = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if l2 == 0 {
		p = K
		goto w
	}
	o = K
f:
	if l2&2 == 0 {
		d = c
		goto b
	}
	p = o
w:
	if p == 0 {
		d = c
		goto b
	}
	L = p
s:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if N == 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	aw = *(*int32)(unsafe.Add(a, uint32(b)+140))
	q = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, b+172, aw, L)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	if q == 0 {
		d = c
		goto b
	}
	O = q
x:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if P != 0 {
		goto y
	}
	Fn15908(m, c, 8974694, 180)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = Fn14297(m, e)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2
	l = b + 32
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = 8815075
	r = 0
	h = b + 8
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if s == r {
		Q = r
		goto z
	}
	aI = Fn28022(m, s)
	a = m.M
	Q = aI
z:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(h))) = 8809701
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = a2
	i = b + 8
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(i))) = 8872158
	aK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	t = b + 8
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	W = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(t))) = W
	aL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aL
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = a6
	aM = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, b+32, l4)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	x = r
	y = aM
e:
	S = x
	T = y
	U = 0
A:
	aU = Fn14297(m, S)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn15908(m, U, 8974694, 202)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+24))
	m.T0[aZ].(func(*base.Module, int32))(m, aX)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	V = T
	goto j
h:
	x = 0
	y = 1
	goto e
b:
	Fn15908(m, d, 8974694, 180)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = Fn14297(m, e)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto h
d:
	Fn15026(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn15027(m, 8974694, u, 8865938)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	R = 0
	Fn15028(m, 9, w, R, R)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	d = v
	goto b
k:
	u = 111
	v = g
	w = B
	goto d
l:
	if C == 116 {
		goto m
	}
	d = g
	goto b
n:
	if F == 0 {
		f = j<<1 - -64
		goto c
	}
	f = j*3 + 44
	goto c
o:
	f = j + 4
	goto c
p:
	u = 130
	v = g
	w = 128
	goto d
q:
	u = 138
	v = c
	w = B
	goto d
r:
	n = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if l2&1 == 0 {
		o = n
		goto f
	}
	if n == 0 {
		goto t
	}
	o = n
	goto f
u:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	ao = Fn16019(m, b+32, l5, l6)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		S = e
		T = H
		U = c
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	aq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+128))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	k = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, b+172, aq, ar)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	if k != 0 {
		goto B
	}
	J = l2
C:
	if J != 0 {
		d = c
		goto b
	}
	if k != 0 {
		O = k
		goto x
	}
	goto v
B:
	J = 0
	goto C
y:
	m.T0[P].(func(*base.Module, int32, int32))(m, O, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn15908(m, c, 8974694, 180)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn14297(m, e)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aA == 0 {
		goto h
	}
	goto g
	goto g
}
func Fn19635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, bJ, d, aw, bK, bL, bM, ax, bN, bO, bP, bQ, bR, ay, bS, bT int32
	var bU, bV, bW, S, T, U, az, aA, aB, V, aC, W, bX, bY, aD, bZ int32
	var X, b0, b1, b2, aE, b3, aF, y, b4, c, z, e, b5, b, b6, b7 int32
	var b8, aG, b9, ca, f, cb, Y, cc, cd, ce, aH, cf, g, cg, ch, ci int32
	var Z, cj, aI, aJ, ck, cl, k, l, cm, aK, aa, A, cn, n, aL, aM int32
	var aN, co, cp, ab, ac, aO, aP, aQ, aR, aS, B, C, o, cq, aT, ad int32
	var D, cr, p, aU, aV, aW, cs, ct, ae, af, aX, aY, aZ, a0, a1, E int32
	var F, q, a2, a3, ag, G, cu, r, a4, a5, a6, cv, cw, ah, ai, a7 int32
	var a8, a9, ba, bb, H, I, s, bc, bd, aj, J, cx, t, be, bf, bg int32
	var cy, cz, ak, al, bh, bi, bj, bk, bl, K, L, cA, cB, bm, cC, cD int32
	var cE, cF, cG, cH, cI, bn, cJ, cK, cL, cM, bo, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, bp, cW, cX, cY, cZ, c0, bq, c1, u, br, bs, am int32
	var N, c2, v, bt, bu, bv, c3, c4, an, ao, bw, bx, by, bz, bA, O int32
	var P, h, i, c5, bB, c6, bC, ap, c7, Q, bD, R, aq, ar, bE, bF int32
	var c8, c9, as, at, au, bG, da, db, av, dc, dd, bH, bI, de, w, x int32
	var df, dg, dh, di, dj int32
	_, _ = cm, cq
	j = 0
	bJ = m.G0
	d = bJ - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	aw = Fn14803(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aw
	if aw == 0 {
		goto x
	}
	bO = Fn14805(m, d+12, d+8, l3)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == 0 {
		goto y
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bU = Fn14806(m, bT, d+4)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == l3 {
		goto z
	}
A:
	Fn15026(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn15027(m, 8981192, 589, 8404626)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aD = 0
	Fn15028(m, 53, 104, aD, aD)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	w = -1
	x = j
c:
	df = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn15908(m, df, 8981192, 602)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	Fn14406(m, x)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn14804(m, di)
	a = m.M
	dj = m.ExcPending
	if dj == 0 {
		m.G0 = d + 16
		return w
	}
a:
	return 0
x:
	Fn15026(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn15027(m, 8981192, 579, 8404626)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ax = 0
	Fn15028(m, 53, 524330, ax, ax)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	w = -1
	x = j
	goto c
y:
	Fn15026(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn15027(m, 8981192, 583, 8404626)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ay = 0
	Fn15028(m, 53, 104, ay, ay)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	w = -1
	x = j
	goto c
B:
	X = Fn14416(m, l0, l1, 0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if X == 0 {
		goto C
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = 0
	b4 = m.G0
	c = b4 - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	e = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	b5 = *(*int32)(unsafe.Add(a, uint32(l4)+44))
	b = Fn14379(m, b5)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b == 0 {
		goto D
	}
	Fn14384(m, b)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	f = Fn14386(m, b)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Y = Fn14386(m, b)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if Y == 0 {
		goto E
	}
	g = Fn14857(m, z)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if g == 0 {
		goto F
	}
	aI = c + 12
	aJ = c + 8
	if aI != 0 {
		goto G
	}
H:
	if aJ != 0 {
		goto I
	}
J:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cm = 23346280
	if l == 0 {
		goto K
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aa != 0 {
		goto L
	}
	A = 1
M:
	cn = *(*int32)(unsafe.Add(a, _consts[145]))
	if aa != cn {
		B = A
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aL = *(*int32)(unsafe.Add(a, _consts[146]))
	if aL < n {
		B = A
		goto d
	}
	if aa != 0 {
		goto N
	}
	aM = -1
O:
	if n < aL {
		goto o
	}
	if n <= 0 {
		goto P
	}
	aN = n<<2 - 4
	co = *(*int32)(unsafe.Add(a, uint32(l)))
	cp = *(*int32)(unsafe.Add(a, _consts[147]))
	ab = aN + co
	ac = cp + aN
	aO = n + 1
Q:
	aP = *(*int32)(unsafe.Add(a, uint32(ab)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(aQ) < uint32(aP) {
		B = A
		goto d
	}
	if uint32(aP) < uint32(aQ) {
		goto o
	}
	aR = 4
	aS = aO - 1
	if 2 <= aS {
		ab = ab - aR
		ac = ac - aR
		aO = aS
		goto Q
	}
	C = 0
i:
	if C < 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cq = 23346280
	if o == 0 {
		goto R
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ad != 0 {
		goto S
	}
	D = 1
T:
	cr = *(*int32)(unsafe.Add(a, _consts[145]))
	if ad != cr {
		E = D
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aU = *(*int32)(unsafe.Add(a, _consts[146]))
	if aU < p {
		E = D
		goto e
	}
	if ad != 0 {
		goto U
	}
	aV = -1
V:
	if p < aU {
		goto p
	}
	if p <= 0 {
		goto W
	}
	aW = p<<2 - 4
	cs = *(*int32)(unsafe.Add(a, uint32(o)))
	ct = *(*int32)(unsafe.Add(a, _consts[147]))
	ae = aW + cs
	af = ct + aW
	aX = p + 1
X:
	aY = *(*int32)(unsafe.Add(a, uint32(ae)))
	aZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(aZ) < uint32(aY) {
		E = D
		goto e
	}
	if uint32(aY) < uint32(aZ) {
		goto p
	}
	a0 = 4
	a1 = aX - 1
	if 2 <= a1 {
		ae = ae - a0
		af = af - a0
		aX = a1
		goto X
	}
	F = 0
k:
	if F < 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != 0 {
		goto Y
	}
	a2 = 0
Z:
	if a2 == 0 {
		goto aa
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ag != 0 {
		goto ab
	}
	G = 1
ac:
	cu = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ag != cu {
		H = G
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if a4 < r {
		H = G
		goto f
	}
	if ag != 0 {
		goto ad
	}
	a5 = -1
ae:
	if r < a4 {
		goto q
	}
	if r <= 0 {
		goto af
	}
	a6 = r<<2 - 4
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	cw = *(*int32)(unsafe.Add(a, uint32(q)))
	ah = a6 + cv
	ai = cw + a6
	a7 = r + 1
ag:
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(a9) < uint32(a8) {
		H = G
		goto f
	}
	if uint32(a8) < uint32(a9) {
		goto q
	}
	ba = 4
	bb = a7 - 1
	if 2 <= bb {
		ah = ah - ba
		ai = ai - ba
		a7 = bb
		goto ag
	}
	I = 0
l:
	if I <= 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != 0 {
		goto ah
	}
	bc = 0
ai:
	if bc == 0 {
		goto aj
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aj != 0 {
		goto ak
	}
	J = 1
al:
	cx = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aj != cx {
		K = J
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	be = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if be < t {
		K = J
		goto g
	}
	if aj != 0 {
		goto am
	}
	bf = -1
an:
	if t < be {
		goto r
	}
	if t <= 0 {
		goto ao
	}
	bg = t<<2 - 4
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	cz = *(*int32)(unsafe.Add(a, uint32(s)))
	ak = bg + cy
	al = cz + bg
	bh = t + 1
ap:
	bi = *(*int32)(unsafe.Add(a, uint32(ak)))
	bj = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(bj) < uint32(bi) {
		K = J
		goto g
	}
	if uint32(bi) < uint32(bj) {
		goto r
	}
	bk = 4
	bl = bh - 1
	if 2 <= bl {
		ak = ak - bk
		al = al - bk
		bh = bl
		goto ap
	}
	L = 0
m:
	if 0 < L {
		goto aq
	}
j:
	Fn15026(m)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	Fn15027(m, 8981192, 445, 8404697)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	bm = 0
	Fn15028(m, 53, 101, bm, bm)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	h = k
	i = g
b:
	Fn14854(m, i)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if b != 0 {
		goto ar
	}
s:
	Fn14383(m, b)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	m.G0 = c + 16
	w = h
	x = X
	goto c
z:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = 0
	if l3 == S {
		W = S
		goto t
	}
	T = l2
	U = bW
	az = l3
as:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aA == aB {
		goto at
	}
	W = aA - aB
t:
	if W == 0 {
		goto B
	}
	goto A
at:
	V = 1
	aC = az - V
	if aC != 0 {
		T = T + V
		U = U + V
		az = aC
		goto as
	}
	W = S
	goto t
C:
	Fn15026(m)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn15027(m, 8981192, 595, 8404626)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aE = 0
	Fn15028(m, 53, 524291, aE, aE)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	w = -1
	x = j
	goto c
D:
	Fn15026(m)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn15027(m, 8981192, 412, 8404697)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aG = 0
	Fn15028(m, 53, 524291, aG, aG)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	h = 0
	i = y
	goto b
E:
	Fn15026(m)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	Fn15027(m, 8981192, 419, 8404697)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aH = 0
	Fn15028(m, 53, 524291, aH, aH)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	h = 0
	i = y
	goto b
F:
	Fn15026(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Fn15027(m, 8981192, 425, 8404697)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	Z = 0
	Fn15028(m, 53, 524304, Z, Z)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	h = Z
	i = 0
	goto b
G:
	ck = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = ck
	goto H
I:
	cl = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cl
	goto J
aq:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cF = Fn14452(m, f, cD, cE, e, b)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == 0 {
		goto au
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cK == 0 {
		goto av
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	cQ = Fn14879(m, z, g, cO, cP, f, b)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ != 0 {
		goto aw
	}
ax:
	Fn15026(m)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	Fn15027(m, 8981192, 461, 8404697)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	bp = 0
	Fn15028(m, 53, 524304, bp, bp)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	h = k
	i = g
	goto b
K:
	if l != 0 {
		goto ay
	}
	aK = 1
az:
	C = aK
	goto i
ay:
	aK = -1
	goto az
L:
	A = -1
	goto M
d:
	C = B
	goto i
N:
	aM = 1
	goto O
o:
	B = aM
	goto d
P:
	C = 0
	goto i
R:
	if o != 0 {
		goto aA
	}
	aT = 1
aB:
	F = aT
	goto k
aA:
	aT = -1
	goto aB
S:
	D = -1
	goto T
e:
	F = E
	goto k
U:
	aV = 1
	goto V
p:
	E = aV
	goto e
W:
	F = 0
	goto k
Y:
	a2 = e
	goto Z
aa:
	if e != 0 {
		goto aC
	}
	a3 = base.B2i32(q != 0)
aD:
	I = a3
	goto l
aC:
	a3 = -1
	goto aD
ab:
	G = -1
	goto ac
f:
	I = H
	goto l
ad:
	a5 = 1
	goto ae
q:
	H = a5
	goto f
af:
	I = 0
	goto l
ah:
	bc = e
	goto ai
aj:
	if e != 0 {
		goto aE
	}
	bd = base.B2i32(s != 0)
aF:
	L = bd
	goto m
aE:
	bd = -1
	goto aF
ak:
	J = -1
	goto al
g:
	L = K
	goto m
am:
	bf = 1
	goto an
r:
	K = bf
	goto g
ao:
	L = 0
	goto m
au:
	Fn15026(m)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	Fn15027(m, 8981192, 450, 8404697)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	bn = 0
	Fn15028(m, 53, 524291, bn, bn)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	h = k
	i = g
	goto b
av:
	Fn15026(m)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	Fn15027(m, 8981192, 455, 8404697)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bo = 0
	Fn15028(m, 53, 101, bo, bo)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	h = k
	i = g
	goto b
aG:
	cX = Fn14452(m, f, X, Y, e, b)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX == 0 {
		goto aH
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f != 0 {
		goto aI
	}
	br = 0
aJ:
	if br == 0 {
		goto aK
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if am != 0 {
		goto aL
	}
	N = 1
aM:
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if am != c2 {
		O = N
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bt < v {
		O = N
		goto h
	}
	if am != 0 {
		goto aN
	}
	bu = -1
aO:
	if v < bt {
		goto u
	}
	if v <= 0 {
		goto aP
	}
	bv = v<<2 - 4
	c3 = *(*int32)(unsafe.Add(a, uint32(u)))
	c4 = *(*int32)(unsafe.Add(a, uint32(f)))
	an = bv + c3
	ao = c4 + bv
	bw = v + 1
aQ:
	bx = *(*int32)(unsafe.Add(a, uint32(an)))
	by = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(by) < uint32(bx) {
		O = N
		goto h
	}
	if uint32(bx) < uint32(by) {
		goto u
	}
	bz = 4
	bA = bw - 1
	if 2 <= bA {
		an = an - bz
		ao = ao - bz
		bw = bA
		goto aQ
	}
	P = 0
n:
	h = base.B2i32(P == 0)
	i = g
	goto b
aw:
	cS = Fn14874(m, z, g, Y, 0, b)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if cS != 0 {
		goto aG
	}
	goto ax
aH:
	Fn15026(m)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	Fn15027(m, 8981192, 466, 8404697)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bq = 0
	Fn15028(m, 53, 524291, bq, bq)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	h = k
	i = g
	goto b
aI:
	br = u
	goto aJ
aK:
	if u != 0 {
		goto aR
	}
	bs = base.B2i32(f != 0)
aS:
	P = bs
	goto n
aR:
	bs = -1
	goto aS
aL:
	N = -1
	goto aM
h:
	P = O
	goto n
aN:
	bu = 1
	goto aO
u:
	O = bu
	goto h
aP:
	P = 0
	goto n
ar:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bB != 0 {
		goto aT
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bC = c6 - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bC
	ap = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(c7+bC<<2)))
	if uint32(ap) <= uint32(Q) {
		goto v
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = ap - Q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bD - R
	aq = 1
	ar = (bD - aq) & 15
	if R&aq == 0 {
		as = R
		at = ar
		goto w
	}
	bE = 1
	bF = R - bE
	if ar != 0 {
		as = bF
		at = ar - bE
		goto w
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c9
	as = bF
	at = 15
w:
	if ap == Q+aq {
		goto v
	}
	au = at
	bG = as
aU:
	if au == 0 {
		goto aV
	}
	av = au - 1
aW:
	if av != 0 {
		goto aX
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dd
	bH = 15
aY:
	bI = bG - 2
	if bI != 0 {
		au = bH
		bG = bI
		goto aU
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	goto s
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bB - 1
	goto s
aV:
	da = *(*int32)(unsafe.Add(a, uint32(b)+4))
	db = *(*int32)(unsafe.Add(a, uint32(da)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = db
	av = 15
	goto aW
aX:
	bH = av - 1
	goto aY
}
func Fn20014(m *base.Module, l0 int32) int32 {
	a := m.M
	var I, ar, g, b, as, at, J, K, r, L, S, B, T, k, C, s int32
	var au, N, U, av, h, l, O, V, W, aw, X, Y, Z, aa, ab, ac int32
	var P, ad, ax, ay, az, ae, aA, aB, af, aC, t, ag, Q, D, aD, aE int32
	var aF, u, aG, aH, aI, n, aJ, v, w, aK, aL, c, aM, aN, i, aO int32
	var o, ah, R, E, aP, aQ, aR, e, f, ai, F, aj, aS, aT, aU, p int32
	var aV, x, G, aW, aX, d, aY, aZ, q, a0, j, ak, a1, H, a2, a3 int32
	var a4, al, am, y, a5, a6 int32
	var a7, a8, a9, ba, an, bb, z, bc, ao, bd, be, ap, bf, A, bg, aq int64
	var bh int64
	I = 0
	ar = m.G0
	g = ar - 16
	m.G0 = g
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	at = as | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(at)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a7 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+156)))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	a9 = base.I64_div_s(a7, a8)
	K = base.I32_wrap_i64(a9)
	r = (J - 1) & (I - K)
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(L) < uint32(J) {
		goto g
	}
	if uint32(L) < uint32(K+r) {
		goto h
	}
	S = K
i:
	B = S
j:
	if B <= 0 {
		goto k
	}
	T = r + 1
	k = I
	C = I
l:
	s = T + C
	au = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if s == au {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		goto b
	}
	U = r + C
	av = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(av) <= uint32(U) {
		goto b
	}
	h = U
	l = N
m:
	O = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if O != 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 4001 <= uint32(aw) {
		goto o
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l+int32(uint32(h)>>3))+12)))
	if int32(uint32(ax)>>(uint(h&7)%32))&1 != 0 {
		goto f
	}
b:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if s == ay {
		e = 0
		f = k
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ae = m.T0[az].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, s, g+12, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if ae != 0 {
		y = ae
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	af = Fn20015(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(t)+28)))
	if ag&8 != 0 {
		goto p
	}
	Q = k
q:
	if ag&32 != 0 {
		goto r
	}
	Fn19977(m, t)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	e = af
	f = Q
c:
	ai = C + 1
	if base.B2i32(e == 0)&base.B2i32(ai < B) != 0 {
		k = f
		C = ai
		goto l
	}
	if e != 0 {
		y = e
		goto d
	}
	if f == 0 {
		y = e
		goto d
	}
	F = T
	aj = B
s:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+228))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+52))
	aU = *(*int32)(unsafe.Add(a, _consts[148]))
	p = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, aT, F, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if p == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+228))
	G = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	if aW != 0 {
		goto t
	}
	aX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = aX
u:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = A
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = A
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 48
	aZ = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aY
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a0 == 0 {
		d = q
		goto u
	}
	bg = *(*int64)(unsafe.Add(a, uint32(x)+16))
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = bg + aq
	bh = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = bh + aq
	if q == 0 {
		goto e
	}
	j = q
v:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(j)+28)))
	a1 = ak | 8
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(a1)
	if ak&32 != 0 {
		goto w
	}
	Fn19977(m, j)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
e:
	al = 1
	am = aj - al
	if am != 0 {
		F = F + al
		aj = am
		goto s
	}
	y = e
d:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	a6 = a5 & 251
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(a6)
	m.G0 = g + 16
	return y
g:
	B = J - r
	goto j
h:
	S = L - r
	goto i
k:
	y = 0
	goto d
f:
	u = 0
	aG = *(*int32)(unsafe.Add(a, uint32(b)+228))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+52))
	aI = *(*int32)(unsafe.Add(a, _consts[148]))
	n = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, aH, s, u)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if n == 0 {
		e = u
		f = k
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+228))
	w = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if aK != 0 {
		goto x
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = aL
y:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 48
	aN = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(aN)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aM
	i = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if aO == 0 {
		c = i
		goto y
	}
	bc = *(*int64)(unsafe.Add(a, uint32(v)+16))
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = bc + ao
	bd = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = bd + ao
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	if i == 0 {
		e = u
		f = k
		goto c
	}
	o = i
z:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(o)+28)))
	if ah&8 != 0 {
		goto A
	}
	R = k
B:
	if ah&32 != 0 {
		goto C
	}
	Fn19977(m, o)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	e = u
	f = R
	goto c
n:
	V = base.I32_div_u_s(h, O)
	W = *(*int32)(unsafe.Add(a, uint32(l+V<<2)+12))
	if W != 0 {
		h = h - V*O
		l = W
		goto m
	}
	goto b
o:
	X = l + 12
	Y = base.I32_rem_u_s(h, int32(125))
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y<<2)))
	if Z == 0 {
		goto b
	}
	aa = Y
	ab = Z
D:
	if h+1 == ab {
		goto f
	}
	ac = aa + 1
	if ac != 125 {
		goto E
	}
	P = 0
F:
	ad = *(*int32)(unsafe.Add(a, uint32(X+P<<2)))
	if ad != 0 {
		aa = P
		ab = ad
		goto D
	}
	goto b
E:
	P = ac
	goto F
a:
	return 0
p:
	Q = 1
	goto q
r:
	D = *(*int32)(unsafe.Add(a, uint32(t)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(D)+144))
	*(*int32)(unsafe.Add(a, uint32(D)+144)) = t
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(D)+128))
	*(*int32)(unsafe.Add(a, uint32(D)+128)) = aE - 1
	e = af
	f = Q
	goto c
x:
	ba = *(*int64)(unsafe.Add(a, uint32(v)+16))
	an = 1
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ba + an
	bb = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = bb + an
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w
	o = w
	goto z
A:
	R = 1
	goto B
C:
	E = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(E)+144))
	*(*int32)(unsafe.Add(a, uint32(E)+144)) = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(E)+128))
	*(*int32)(unsafe.Add(a, uint32(E)+128)) = aQ - 1
	e = u
	f = R
	goto c
t:
	be = *(*int64)(unsafe.Add(a, uint32(x)+16))
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = be + ap
	bf = *(*int64)(unsafe.Add(a, uint32(G)+32))
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = bf + ap
	j = G
	goto v
w:
	H = *(*int32)(unsafe.Add(a, uint32(j)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+144))
	*(*int32)(unsafe.Add(a, uint32(H)+144)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(H)+128))
	*(*int32)(unsafe.Add(a, uint32(H)+128)) = a3 - 1
	goto e
}
func Fn20157(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, ab, b, D, E, ac, ad, ae, af, ag, ah, ai, e, F, f, G int32
	var n, aj, ak, o, al, am, p, H, q, an, ao, r, s, ap, I, J int32
	var t, u, aq, g, ar, v, h, as, w, K, at, au, L, av, i, N int32
	var O, x, aw, y, j, ax, z, k, ay, A, P, az, aA, Q, R, B int32
	var S, aB, aC, aD, T, aE, C, U, V, aF, W, X, c, aG, Y, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, Z, aT, aU, aa, aV int32
	var l int32
	_, _, _ = ah, aN, aP
	d = 0
	ab = m.G0
	b = ab - 32
	m.G0 = b
	if l0 == d {
		l = d
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+97)))
	switch D - 109 {
	case 0, 9:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto j
	default:
	}
	if D == 186 {
		goto e
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8892582
	E = 21
	Fn19918(m, E, 8599197, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 188644
	*(*int32)(unsafe.Add(a, uint32(b))) = 8796958
	Fn19918(m, 21, 9006668, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	l = E
b:
	m.G0 = b + 32
	return l
e:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if ae&8 != 0 {
		goto k
	}
l:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 < e {
		goto m
	}
n:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if O != 0 {
		goto o
	}
p:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	if R != 0 {
		goto q
	}
r:
	Fn20158(m, l0, 68)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if l1 != 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aD != 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if T <= 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = aE + 4
	U = T
s:
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if V != 0 {
		goto t
	}
u:
	W = U - 1
	if W != 0 {
		C = C + 16
		U = W
		goto s
	}
f:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if X != 0 {
		goto v
	}
w:
	aT = 167
	*(*uint8)(unsafe.Add(a, uint32(l0)+97)) = uint8(aT)
	Fn19996(m, l0)
	a = m.M
	aU = m.ExcPending
	if aU == 0 {
		l = d
		goto b
	}
a:
	return 0
k:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32, int32) int32)(m, 8, af, l0, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto l
m:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 1 {
		goto x
	}
	H = d
y:
	q = *(*int32)(unsafe.Add(a, uint32(F+H<<4)+4))
	if q == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = ao
h:
	r = e
	s = 0
z:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(ap+s<<4)+12))
	if I == 0 {
		i = r
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if J == 0 {
		i = r
		goto i
	}
	t = J
A:
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(u)+43)))
	if aq != 1 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(u)+52))
	if g == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if l0 == ar {
		goto B
	}
	v = g
C:
	h = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if h == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if as != l0 {
		v = h
		goto C
	}
	w = h
	K = v + 24
D:
	at = *(*int32)(unsafe.Add(a, uint32(w)+24))
	*(*int32)(unsafe.Add(a, uint32(K))) = at
	Fn20021(m, w)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
c:
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	if L != 0 {
		t = L
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = av
i:
	N = s + 1
	if N < i {
		r = i
		s = N
		goto z
	}
	goto n
x:
	f = F + 20
	G = d
E:
	n = *(*int32)(unsafe.Add(a, uint32(f-16)))
	if n != 0 {
		goto F
	}
G:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		goto H
	}
I:
	p = G + 2
	if e&2147483646 != p {
		f = f + 32
		G = p
		goto E
	}
	if e&1 == 0 {
		goto h
	}
	H = p
	goto y
F:
	aj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ak
	goto G
H:
	al = *(*int32)(unsafe.Add(a, uint32(o)+4))
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = am
	goto I
B:
	w = g
	K = u + 52
	goto D
o:
	x = O
J:
	aw = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	if y == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(y)+52))
	if j == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if l0 == ax {
		goto K
	}
	z = j
L:
	k = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if k == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if ay != l0 {
		z = k
		goto L
	}
	A = k
	P = z + 24
M:
	az = *(*int32)(unsafe.Add(a, uint32(A)+24))
	*(*int32)(unsafe.Add(a, uint32(P))) = az
	Fn20021(m, A)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
d:
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q != 0 {
		x = Q
		goto J
	}
	goto p
K:
	A = j
	P = y + 52
	goto M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+412)) = 0
	B = R
N:
	S = *(*int32)(unsafe.Add(a, uint32(B)+24))
	Fn20021(m, B)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if S != 0 {
		B = S
		goto N
	}
	goto r
g:
	aa = 5
	Fn19997(m, l0, aa, 8522769, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	l = aa
	goto b
t:
	aF = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if aF != 0 {
		goto g
	}
	goto u
v:
	c = X
O:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = aG
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Y != 0 {
		goto P
	}
Q:
	aJ = *(*int32)(unsafe.Add(a, _consts[149]))
	if aJ != 0 {
		goto R
	}
S:
	aR = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[aR].(func(*base.Module, int32))(m, c)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if Z != 0 {
		c = Z
		goto O
	}
	goto w
P:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.T0[Y].(func(*base.Module, int32))(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto Q
R:
	aK = *(*int32)(unsafe.Add(a, _consts[151]))
	aL = m.T0[aK].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = 25704416
	aO = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[152])) = aO - aL
	aP = 25704452
	aQ = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = aQ - 1
	goto S
}
func Fn20299(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, b, n, G, o, d, p, H, I, J, K, L, N, O, P int32
	var Q, R, g, S, T, U, q, r, V, s, W, X, e, Y, Z, aa int32
	var ab, ac, ad, t, h, u, ae, af, ag, ah, i, j, ai, aj, v, ak int32
	var w, al, x, y, am, an, ao, f, ap, z, aq, A, ar, k, B, as int32
	var at, au, l, C, av, aw, ax, ay, az, aA, aB, aC, aD, D, aE, aF int32
	var E, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = L, O, ab, at, aw, aA, aC, aE, aK, aQ, aS, a4, a6
	F = m.G0
	c = F - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	n = *(*int32)(unsafe.Add(a, _consts[154]))
	if n != 0 {
		goto g
	}
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if o != 0 {
		goto i
	}
j:
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(g)
	if l1 == g {
		e = g
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	if S&8 != 0 {
		e = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if T != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)+40))
	s = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, q, 20, c+12)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if s == 12 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s|X != 0 {
		e = 0
		goto c
	}
b:
	e = b
c:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	ab = Fn20300(m, Y, l1, Z, aa, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = ad + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if t != 0 {
		goto k
	}
l:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	Fn20185(m, ae, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if ag != 0 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto d
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if ai == 0 {
		goto n
	}
	x = i
	y = j
o:
	am = *(*int32)(unsafe.Add(a, uint32(y)+24))
	an = m.T0[am].(func(*base.Module, int32, int32) int32)(m, x, l0+88)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	f = an
p:
	switch f&255 - 10 {
	case 0, 3:
		goto q
	default:
	}
d:
	Fn20041(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
r:
	A = *(*int32)(unsafe.Add(a, _consts[155]))
	if A != 0 {
		goto s
	}
t:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if B != 0 {
		goto u
	}
v:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if C != 0 {
		goto w
	}
x:
	if b == 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, _consts[156]))
	if uint32(b) < uint32(ay) {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, _consts[157]))
	if uint32(az) <= uint32(b) {
		goto f
	}
	aA = 25704872
	aB = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	*(*int32)(unsafe.Add(a, _consts[158])) = b
	aC = 25704420
	aD = *(*int32)(unsafe.Add(a, _consts[159]))
	D = 1
	*(*int32)(unsafe.Add(a, _consts[159])) = aD - D
	aE = 25704876
	aF = *(*int32)(unsafe.Add(a, _consts[160]))
	E = aF + D
	*(*int32)(unsafe.Add(a, _consts[160])) = E
	aG = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, _consts[162])) = base.B2i32(E < aG)
e:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+52))
	aY = *(*int32)(unsafe.Add(a, _consts[163]))
	m.T0[aY].(func(*base.Module, int32))(m, aX)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[149]))
	if a0 != 0 {
		goto y
	}
z:
	a8 = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[a8].(func(*base.Module, int32))(m, l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	m.G0 = c + 16
	return
g:
	m.T0[n].(func(*base.Module))(m)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto h
	}
a:
	return
i:
	d = o
A:
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	H = *(*int32)(unsafe.Add(a, _consts[149]))
	if H != 0 {
		goto B
	}
C:
	Q = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[Q].(func(*base.Module, int32))(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if p != 0 {
		d = p
		goto A
	}
	goto j
B:
	I = *(*int32)(unsafe.Add(a, _consts[151]))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 25704416
	N = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[152])) = N - J
	O = 25704452
	P = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = P - 1
	goto C
k:
	h = t
D:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 1
	u = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if u != 0 {
		h = u
		goto D
	}
	goto l
m:
	Fn20239(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto r
n:
	aj = *(*int32)(unsafe.Add(a, uint32(j)+20))
	v = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, i, 2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if v != 0 {
		f = v
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	x = w
	y = al
	goto o
q:
	ap = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = f
	if f != 0 {
		goto E
	}
	z = 14061
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = z
	goto d
E:
	z = 14060
	goto F
s:
	m.T0[A].(func(*base.Module))(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto t
u:
	as = *(*int32)(unsafe.Add(a, uint32(B)+4))
	at = m.T0[as].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto v
w:
	av = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aw = m.T0[av].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	goto x
f:
	aH = *(*int32)(unsafe.Add(a, _consts[151]))
	aI = m.T0[aH].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = 25704424
	aL = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, _consts[164])) = aL - aI
	aM = *(*int32)(unsafe.Add(a, _consts[149]))
	if aM != 0 {
		goto G
	}
H:
	aU = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[aU].(func(*base.Module, int32))(m, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto e
G:
	aN = *(*int32)(unsafe.Add(a, _consts[151]))
	aO = m.T0[aN].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = 25704416
	aR = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[152])) = aR - aO
	aS = 25704452
	aT = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = aT - 1
	goto H
y:
	a1 = *(*int32)(unsafe.Add(a, _consts[151]))
	a2 = m.T0[a1].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = 25704416
	a5 = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[152])) = a5 - a2
	a6 = 25704452
	a7 = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = a7 - 1
	goto z
}
func Fn20602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, p, b, ak, A, al, am, l, B, an, q, ao, C, r, s, ap int32
	var t, D, aq, E, ar, as, F, at, G, H, au, av, aw, u, I, ax int32
	var ay, az, J, v, aA, g, n, k, aB, e, K, L, N, O, P, Q int32
	var aC, aD, aE, aF, o, R, aG, S, aH, aI, aJ, aK, aL, aM, j, aN int32
	var h, aO, T, w, aP, U, V, aQ, aR, f, aS, aT, x, aU, y, W int32
	var X, aV, Y, Z, aW, aX, aa, aY, ab, aZ, z, ac, a0, i, a1, a2 int32
	var a3, a4, ad, a5, ae, af, a6, ag, a7, ah, a8, a9, ba, bb, bc, bd int32
	var be, ai, bf, bg, bh, aj, d int32
	_, _ = aK, a9
	c = 0
	p = m.G0
	b = p + -64
	m.G0 = b
	if l2 == c {
		d = c
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ak&33562624 != 0 {
		d = c
		goto a
	}
	A = l3 + l4*48 + 8
	al = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	if al&80 != 0 {
		d = c
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if am != 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if H == 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if au == 0 {
		d = c
		goto a
	}
e:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if av != 0 {
		d = c
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aw == 44 {
		goto k
	}
	g = l2
	n = c
l:
	k = 0
	aB = m.G0
	e = aB - 32
	m.G0 = e
	K = l3 + l4*48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+20))))
	if L&64 != 0 {
		j = k
		goto c
	}
	N = 8
	O = K + N
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Q = P & 1
	if L&N != 0 {
		goto m
	}
	if Q != 0 {
		j = k
		goto c
	}
n:
	if P&3 == 0 {
		goto d
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+20)))
	if aE&64 == 0 {
		goto d
	}
	if l4 <= 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)+36))
	o = l3 + 20
	R = l4
o:
	aG = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if aG != aF {
		goto p
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aH&64 != 0 {
		j = k
		goto c
	}
d:
	aI = *(*int32)(unsafe.Add(a, uint32(O)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aI
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 14159
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 14068
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	aJ = 3
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(aJ)
	aK = Fn20528(m, e+4, g)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	j = aM
c:
	m.G0 = e + 32
	if j == 0 {
		d = n
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aN | 16777216
	h = l1
q:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = 0
	w = Fn20565(m, aO, g, T, T)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	U = -1
	V = 1
	aQ = m.G0
	m.G0 = aQ - 32
	aR = m.G0
	if aR < 0 {
		goto r
	}
	if w != 0 {
		goto s
	}
t:
	aY = m.G0
	m.G0 = aY + 32
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aZ
	z = h
u:
	ac = *(*int32)(unsafe.Add(a, uint32(z)+44))
	if ac != 0 {
		z = ac
		goto u
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0
	i = Fn20769(m, p+-56, w)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if a2 != 0 {
		goto f
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if a3 != 50 {
		goto f
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if a4&16 == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ae = 32
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = a5 | ae
	af = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = a6 | ae
f:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if ag == 0 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 14142
	a8 = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	if i == ah {
		goto g
	}
	a9 = Fn20528(m, p+-28, i)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(b)+56)))
	if bb != 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn19924(m, bc, i)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	d = n
a:
	m.G0 = b - -64
	return d
j:
	l = l1
	B = c
v:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch an - 136 {
	case 0, 3:
		q = B
		goto w
	default:
	}
	q = 1
w:
	ao = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if ao != 0 {
		d = c
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)+44))
	if C != 0 {
		l = C
		B = q
		goto v
	}
	if q == 0 {
		goto e
	}
	r = l1
x:
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 0 < ap {
		goto y
	}
z:
	G = *(*int32)(unsafe.Add(a, uint32(r)+44))
	if G != 0 {
		r = G
		goto x
	}
	goto e
y:
	t = s + 8
	D = 0
A:
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	E = Fn20153(m, l0, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if E == 0 {
		goto B
	}
	as = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if as != 14070 {
		d = c
		goto a
	}
B:
	F = D + 1
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if F < at {
		t = t + 16
		D = F
		goto A
	}
	goto z
b:
	return 0
k:
	u = l2
	I = c
C:
	ax = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ay = Fn20602(m, l0, l1, ax, l3, l4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	J = ay + I
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aA == 44 {
		u = v
		I = J
		goto C
	}
	g = v
	n = J
	goto l
m:
	if Q == 0 {
		j = k
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)+36))
	aD = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if aC == aD {
		goto n
	}
	j = k
	goto c
p:
	S = R - 1
	if S != 0 {
		o = o + 48
		R = S
		goto o
	}
	goto d
i:
	d = n + 1
	goto a
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	f = w
D:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aS & -4
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch aT - 168 {
	case 0:
	default:
	case 4:
		goto E
	}
h:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn20599(m, aX, U, V)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aa != 0 {
		f = aa
		goto D
	}
	goto t
E:
	x = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if x == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if aU <= 0 {
		goto h
	}
	y = 8
	W = x
	X = 0
F:
	aV = *(*int32)(unsafe.Add(a, uint32(y+W)))
	Fn20599(m, aV, U, V)
	a = m.M
	Y = X + 1
	Z = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if Y < aW {
		y = y + 16
		W = Z
		X = Y
		goto F
	}
	goto h
g:
	be = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ai = h + be&8
	bf = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	bg = Fn20522(m, l0, bf, i)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+28)) = bg
	aj = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if aj != 0 {
		h = aj
		goto q
	}
	goto i
	goto i
}
func Fn21068(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, ar, as, E, g, F, G, p, H, q, I, r, J, b, K, L int32
	var h, s, at, au, av, N, aw, ax, O, ay, az, aA, aB, P, aC, Q int32
	var aD, R, aE, aF, aG, t, S, T, aH, aI, u, U, i, aJ, V, v int32
	var W, w, X, Y, aK, aL, Z, aa, aM, x, ab, y, ac, ad, ae, aN int32
	var aO, aP, z, af, aQ, ag, aR, aS, ah, aT, aU, aV, A, ai, aW, aj int32
	var aX, aY, aZ, a0, ak, a1, a2, a3, a4, B, C, al, a5, a6, a7, am int32
	var a8, a9, an, ao, ap, D, c, j, ba, bb, bc, bd, d, aq, k, be int32
	var bf, bg, bh, l, e, bi int32
	var bj, bk, n, o, bl int64
	_ = aw
	f = 0
	ar = m.G0
	m.G0 = ar - 32
	as = m.G0
	if as < f {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch E - 4 {
	case 0, 5:
		goto k
	default:
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aJ != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 1
	e = 0
b:
	bi = m.G0
	m.G0 = bi + 32
	return e
j:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = l
	goto b
g:
	if ak != 0 {
		l = 0
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch a1 - 1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	case 3:
		goto o
	case 8:
		goto p
	}
	bg = Fn21148(m, l0, l1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	l = bg
	goto c
k:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < F {
		goto q
	}
r:
	i = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = i
	ak = i
	goto g
q:
	G = F
	p = f
s:
	H = 1
	q = *(*int32)(unsafe.Add(a, uint32(g+12+p<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if I == 0 {
		i = H
		goto h
	}
	if 0 < I {
		goto t
	}
	u = G
u:
	U = p + 1
	if U < u {
		G = u
		p = U
		goto s
	}
	goto r
t:
	r = 0
v:
	J = q + 20 + r*24
	b = J
	K = 0
w:
	L = b + 16
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if h != 0 {
		goto x
	}
y:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	P = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aC != 0 {
		goto z
	}
	Q = P
A:
	aD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	R = Fn21165(m, ay, az, aA, base.B2i32(aB != P)|Q, aD, L)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if R != 0 {
		l = R
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+16)))
	if aG != 0 {
		goto B
	}
	t = 1
C:
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if S != 0 {
		b = S
		K = t
		goto w
	}
	if t == 0 {
		i = H
		goto h
	}
	T = r + 1
	aH = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if T < aH {
		r = T
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	u = aI
	goto u
x:
	s = *(*int32)(unsafe.Add(a, uint32(h)+28))
	at = *(*int32)(unsafe.Add(a, uint32(h)+24))
	Fn21126(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn21127(m, h)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if N != 0 {
		goto D
	}
E:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = O
	*(*int32)(unsafe.Add(a, uint32(s)+44)) = O
	goto y
a:
	return 0
D:
	*(*int32)(unsafe.Add(a, uint32(s)+52)) = 0
	aw = Fn20134(m, N)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto E
z:
	Q = 2
	goto A
B:
	t = K
	goto C
i:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bj = *(*int64)(unsafe.Add(a, uint32(ad)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = bj
	switch ab - 1 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aZ
d:
	if x != 0 {
		l = x
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = a0
	goto g
H:
	v = l1 + 40
	W = f
	w = 1
I:
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	Y = Fn21068(m, l0, X)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Z = aL + W
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aa <= w {
		goto J
	}
	if Y == 0 {
		v = v + 4
		W = Z
		w = w + 1
		goto I
	}
J:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = Y
	ab = aM
	y = Z
	ac = aa
	goto i
l:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if 0 < V {
		goto H
	}
	x = f
	ab = E
	y = f
	ac = V
	goto i
F:
	if y != ac {
		goto d
	}
	ah = 0
	aT = m.G0
	m.G0 = aT - 32
	aU = m.G0
	if aU < ah {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 1
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if 0 < aV {
		goto L
	}
M:
	aY = m.G0
	m.G0 = aY + 32
	goto d
G:
	if y <= 0 {
		goto d
	}
	ae = 0
	aN = m.G0
	m.G0 = aN - 32
	aO = m.G0
	if aO < ae {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 1
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if 0 < aP {
		goto O
	}
P:
	aS = m.G0
	m.G0 = aS + 32
	goto d
N:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	z = l1 + 40
	af = ae
Q:
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn21163(m, aQ)
	a = m.M
	ag = af + 1
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ag < aR {
		z = z + 4
		af = ag
		goto Q
	}
	goto P
K:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	A = l1 + 40
	ai = ah
R:
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn21163(m, aW)
	a = m.M
	aj = ai + 1
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aj < aX {
		A = A + 4
		ai = aj
		goto R
	}
	goto M
m:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if 2 <= ao {
		goto S
	}
	k = an
T:
	be = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = be
	bl = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = bl
	bf = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bf
	e = 0
	goto b
n:
	a8 = Fn21147(m, l0, l1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	e = a8
	goto b
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	B = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)+36))
	al = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = al
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+68))
	if a6 == 0 {
		goto U
	}
V:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = base.B2i32(al == am)
	bk = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = bk
	e = am
	goto b
p:
	a2 = Fn21146(m, l0, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	e = a2
	goto b
U:
	a7 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = a7
	goto V
S:
	ap = ao - 1
	D = l1 + 44
	c = an
W:
	j = *(*int32)(unsafe.Add(a, uint32(D)))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ba != 0 {
		d = c
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bb != 0 {
		goto f
	}
	n = *(*int64)(unsafe.Add(a, uint32(j)+24))
	o = *(*int64)(unsafe.Add(a, uint32(c)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bc == 0 {
		goto X
	}
	if n < o {
		d = c
		goto e
	}
	if o < n {
		goto f
	}
Y:
	bd = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bd != 0 {
		d = c
		goto e
	}
f:
	d = j
e:
	aq = ap - 1
	if aq != 0 {
		ap = aq
		D = D + 4
		c = d
		goto W
	}
	k = d
	goto T
X:
	if o < n {
		d = c
		goto e
	}
	if o <= n {
		goto Y
	}
	goto f
	goto f
}
func Fn21088(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var A, B, C, D, E, F, l, G, H, I, c, J, K, L, N, O int32
	var e, P, Q, R, f, S, T, g, U, b, V, W, X, Y, Z, n int32
	var aa, ab, ac, d, ad, ae, af, ag, ah, h, ai, aj, ak, i, al, am int32
	var j, an, o, p, ao, ap, aq, ar, as, at, au, av, aw, ax, q, ay int32
	var az, aA, aB, aC, aD, aE int32
	var r, s, t, u, k, v, w, x, y, z int64
	_, _, _, _ = Q, aj, as, au
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if A == 0 {
		goto i
	}
j:
	z = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if l2 < z {
		goto g
	}
	if l2 == z {
		goto k
	}
l:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+136))
	if az <= aB {
		goto m
	}
g:
	Fn21080(m, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = l2
	if l1 == 0 {
		goto n
	}
o:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	return aE
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = Fn19928(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[149]))
	if E != 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, _consts[165]))
	g = m.T0[T].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	if g == 0 {
		goto c
	}
	b = g
q:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1024
	V = *(*int32)(unsafe.Add(a, uint32(B)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	W = Fn19928(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, _consts[149]))
	if Y != 0 {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, _consts[165]))
	j = m.T0[am].(func(*base.Module, int32) int32)(m, 4096)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto h
	}
	o = j
s:
	p = 0
	base.MemoryFill(m, o, p, int32(4096))
	q = p
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = q
	goto j
c:
	q = 7
	goto t
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto c
a:
	return 0
p:
	F = *(*int32)(unsafe.Add(a, _consts[166]))
	l = m.T0[F].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[167]))
	if uint32(H) <= 23 {
		goto u
	}
v:
	r = *(*int64)(unsafe.Add(a, _consts[168]))
	if r <= 0 {
		goto e
	}
	s = base.I64_extend_i32_s(l)
	t = int64(*(*uint32)(unsafe.Add(a, _consts[152])))
	if r-s <= t {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[169])) = 0
e:
	I = *(*int32)(unsafe.Add(a, _consts[165]))
	c = m.T0[I].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[151]))
	L = m.T0[K].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[152]))
	e = L + O
	*(*int32)(unsafe.Add(a, _consts[152])) = e
	P = *(*int32)(unsafe.Add(a, _consts[170]))
	if uint32(P) < uint32(e) {
		goto x
	}
y:
	Q = 25704452
	R = *(*int32)(unsafe.Add(a, _consts[153]))
	f = R + 1
	*(*int32)(unsafe.Add(a, _consts[153])) = f
	S = *(*int32)(unsafe.Add(a, _consts[171]))
	if uint32(S) < uint32(f) {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	b = c
	goto q
u:
	*(*int32)(unsafe.Add(a, _consts[167])) = 24
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[169])) = 1
	u = *(*int64)(unsafe.Add(a, _consts[172]))
	if u == 0 {
		goto e
	}
	if t < u-s {
		goto e
	}
	goto b
x:
	*(*int32)(unsafe.Add(a, _consts[170])) = e
	goto y
z:
	*(*int32)(unsafe.Add(a, _consts[171])) = f
	goto A
h:
	ao = *(*int32)(unsafe.Add(a, _consts[149]))
	if ao != 0 {
		goto B
	}
C:
	aw = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[aw].(func(*base.Module, int32))(m, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto h
r:
	Z = *(*int32)(unsafe.Add(a, _consts[166]))
	n = m.T0[Z].(func(*base.Module, int32) int32)(m, 4096)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[167]))
	if uint32(ab) <= 4095 {
		goto D
	}
E:
	v = *(*int64)(unsafe.Add(a, _consts[168]))
	if v <= 0 {
		goto f
	}
	w = base.I64_extend_i32_s(n)
	x = int64(*(*uint32)(unsafe.Add(a, _consts[152])))
	if v-w <= x {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[169])) = 0
f:
	ac = *(*int32)(unsafe.Add(a, _consts[165]))
	d = m.T0[ac].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, _consts[151]))
	af = m.T0[ae].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[152]))
	h = af + ah
	*(*int32)(unsafe.Add(a, _consts[152])) = h
	ai = *(*int32)(unsafe.Add(a, _consts[170]))
	if uint32(ai) < uint32(h) {
		goto G
	}
H:
	aj = 25704452
	ak = *(*int32)(unsafe.Add(a, _consts[153]))
	i = ak + 1
	*(*int32)(unsafe.Add(a, _consts[153])) = i
	al = *(*int32)(unsafe.Add(a, _consts[171]))
	if uint32(al) < uint32(i) {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	o = d
	goto s
D:
	*(*int32)(unsafe.Add(a, _consts[167])) = 4096
	goto E
F:
	*(*int32)(unsafe.Add(a, _consts[169])) = 1
	y = *(*int64)(unsafe.Add(a, _consts[172]))
	if y == 0 {
		goto f
	}
	if y-w <= x {
		goto d
	}
	goto f
G:
	*(*int32)(unsafe.Add(a, _consts[170])) = h
	goto H
I:
	*(*int32)(unsafe.Add(a, _consts[171])) = i
	goto J
B:
	ap = *(*int32)(unsafe.Add(a, _consts[151]))
	aq = m.T0[ap].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = 25704416
	at = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[152])) = at - aq
	au = 25704452
	av = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = av - 1
	goto C
k:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ay == 0 {
		goto g
	}
	goto l
n:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aD + 1
	goto o
}
func Fn21697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var al, am, an, b, ao, n, ap, aq, o, ar, d, as, at, au, av, aw int32
	var J, ax, h, r, ay, e, az, aA, aB, aC, aD, K, A, aE, aF, aG int32
	var L, N, O, i, P, c, Q, f, s, t, u, g, R, B, S, aH int32
	var T, aI, j, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, C int32
	var D, U, p, V, E, v, aV, w, F, aW, W, aX, x, G, aY, X int32
	var Y, H, aZ, Z, y, a0, a1, aa, a2, k, ab, a3, a4, z, a5, a6 int32
	var a7, a8, a9, l, ba, bb, bc, ac, bd, be, bf, ad, bg, bh, ae, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, af, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, ag, bA, ah, bB, bC, bD, ai, bE int32
	var bF, bG, aj, bH, bI, bJ, bK, ak, bL, bM, q, I, bN int64
	_, _, _, _, _, _ = av, aC, bd, bg, bA, bB
	al = m.G0
	m.G0 = al - 32
	am = m.G0
	if am < 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, _consts[173]))
	b = m.T0[an].(func(*base.Module, int32, int32) int32)(m, 1, 496)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
h:
	ai = 0
i:
	bE = m.G0
	m.G0 = bE + 32
	return ai
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = 764702
	n = Fn21536(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	if n != 0 {
		goto j
	}
k:
	bC = *(*int32)(unsafe.Add(a, _consts[174]))
	m.T0[bC].(func(*base.Module, int32))(m, b)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = b
	aq = *(*int32)(unsafe.Add(a, uint32(n)+2076))
	*(*int32)(unsafe.Add(a, uint32(n)+2076)) = aq | 131072
	o = b + 192
	ar = m.G0
	d = ar - 32
	m.G0 = d
	as = Fn27772(m, 24459136, d+16)
	a = m.M
	if as == 0 {
		goto l
	}
	av = Fn27771(m, d)
	a = m.M
	bG = *(*int64)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = bG
	J = aw
m:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(o))) = aj
	m.G0 = d + 32
	ax = m.G0
	h = ax - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(b+208))) = 0
	r = b + 216
	if o != 0 {
		goto n
	}
	ay = m.G0
	e = ay - 32
	m.G0 = e
	az = Fn27772(m, 24459136, e+16)
	a = m.M
	if az == 0 {
		goto o
	}
	aC = Fn27771(m, e)
	a = m.M
	bK = *(*int64)(unsafe.Add(a, uint32(e)))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = bK
	K = aD
p:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(h))) = ak
	m.G0 = e + 32
	bL = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(r))) = bM
q:
	m.G0 = h + 16
	A = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aE = 12
	*(*uint8)(unsafe.Add(a, uint32(A)+1868)) = uint8(aE)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1756)))
	aG = aF & 254
	*(*uint8)(unsafe.Add(a, uint32(A)+1756)) = uint8(aG)
	L = b + 164
	Fn21547(m, L, l3, 14623, 14624, 14814)
	a = m.M
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = N
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	O = b + 288
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(O))) = q
	i = b + 256
	P = 0
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 14720
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 14719
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 14718
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l1
	c = b + 16
	I = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = I
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	f = b + 36
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(f))) = I
	s = b + 48
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	t = b + 60
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	u = b + 72
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
	g = b + 316
	R = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 14711
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 14624
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 14623
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 23
	B = b + 116
	S = 0
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = S
	*(*int64)(unsafe.Add(a, uint32(B))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+488)))
	T = 2
	aI = aH | T
	*(*uint16)(unsafe.Add(a, uint32(b)+488)) = uint16(aI)
	j = b + 468
	aJ = Fn21971(m, b+288, T)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto b
	}
	aL = Fn21971(m, f, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto b
	}
	aN = Fn21971(m, t, l0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto b
	}
	aP = Fn21971(m, s, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto b
	}
	aR = Fn21971(m, u, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto b
	}
	aT = Fn21990(m, c, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+144))
	D = C + 4
	if C == 0 {
		goto c
	}
	if D == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = -1
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if U == p {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(V) < uint32(p) {
		goto r
	}
	E = p
s:
	v = E + 1
	if uint32(v) < uint32(p) {
		goto t
	}
u:
	if v == 0 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	x = aX
	G = 0
v:
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if aY == 0 {
		Y = x
		H = G
		goto d
	}
	X = G + 1
	if v != X {
		x = x + 4
		G = X
		goto v
	}
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Z = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	y = int32(uint32(Z) >> 6)
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(a0) <= uint32(y) {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = a1 + y<<3
	bN = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = bN | int64(1)<<(uint(base.I64_extend_i32_u(Z))%64)
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(a2) <= uint32(y) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y
e:
	k = b + 340
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = b
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ab
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+20)))
	a4 = a3 | 1
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(a4)
	z = b + 368
	Fn21547(m, z, l2, 14623, 14624, 14625)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+64)) = 0
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+68)))
	a6 = a5 | 2
	*(*uint8)(unsafe.Add(a, uint32(z)+68)) = uint8(a6)
	a7 = Fn22156(m, l4, b+188)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		goto b
	}
	a9 = m.G0
	l = a9 - 32
	m.G0 = l
	ba = Fn12050(m, j)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		goto x
	}
	ae = -1
y:
	m.G0 = l + 32
	if ae != 0 {
		goto b
	}
	ai = b
	goto i
l:
	bF = *(*int64)(unsafe.Add(a, uint32(d)+16))
	at = *(*int32)(unsafe.Add(a, uint32(d)+24))
	au = base.I32_div_s(at, int32(1000))
	aj = bF
	J = au
	goto m
n:
	bH = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(r))) = bI
	goto q
o:
	bJ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aB = base.I32_div_s(aA, int32(1000))
	ak = bJ
	K = aB
	goto p
b:
	Fn21741(m, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn21552(m, g)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn21552(m, L)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn21469(m, b+368, bl)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn21463(m, b+340, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn22157(m, bp)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if af != 0 {
		goto z
	}
A:
	Fn21742(m, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn21972(m, f)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn21972(m, s)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn21972(m, t)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn21972(m, u)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn21991(m, c)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ag != -1 {
		goto B
	}
C:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if ah != -1 {
		goto D
	}
E:
	*(*int64)(unsafe.Add(a, uint32(j))) = -1
	goto k
c:
	goto w
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U + 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = C
	*(*int32)(unsafe.Add(a, uint32(D))) = H
	goto c
r:
	E = V
	goto s
t:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	w = aV + E<<2 + 4
	F = v
F:
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	if aW == 0 {
		Y = w
		H = F
		goto d
	}
	W = F + 1
	if p != W {
		w = w + 4
		F = W
		goto F
	}
	goto u
x:
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	ac = 4
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ac
	bd = Fn12031(m, bc, ac, l+16)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	bg = Fn12031(m, bf, ad, l)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ae = 0
	goto y
z:
	Fn21737(m, b, af)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(bs)+20)) = 0
	Fn21997(m, b+144)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto A
B:
	bA = Fn12030(m, ag)
	a = m.M
	goto C
D:
	bB = Fn12030(m, ah)
	a = m.M
	goto E
}
func Fn21795(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, e, l, b, V, f, W, s, t, u, X, Y, v, n, w, Z int32
	var x, o, h, aa, ab, y, ac, z, i, j, ad, ae, A, k, af, ag int32
	var ah, ai, B, C, aj, ak, al, am, an, D, ao, ap, aq, ar, E, as int32
	var F, at, G, H, au, I, av, aw, ax, ay, az, d, aA, J, K, aB int32
	var aC, aD, L, aE, aF, N, aG, aH, aI, O, aJ, aK, aL, aM, aN, aO int32
	var aP, p, P, Q, aQ, aR, aS, g, aT, aU, R, aV, aW, aX, aY, aZ int32
	var a0, c int32
	var a1, q, S, r, T, a2 int64
	U = m.G0
	e = U - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn22008(m, l, 8673860)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	f = Fn21540(m, l0, 8394632)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(s)
	t = 2
	if b == s {
		c = t
		goto a
	}
	if f == 0 {
		c = t
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	X = *(*int32)(unsafe.Add(a, uint32(l)+196))
	if X == u {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(Y+196)))
	if v != 0 {
		goto l
	}
	o = 0
m:
	h = Fn21457(m, l0, 1, 0, e+15)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if h == 27 {
		c = h
		goto a
	}
	if h == 0 {
		goto n
	}
	if o != 0 {
		c = h
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if af != 0 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	ag = Fn21798(m, l0, b, l)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	c = ag
a:
	m.G0 = e + 16
	return c
b:
	return 0
e:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if ai != 0 {
		goto o
	}
p:
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(am) <= 1 {
		goto q
	}
	Fn21962(m, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	g = 0
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	if aT&32 != 0 {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aU&8 == 0 {
		c = g
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if R != 0 {
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, _consts[175]))
	if aX <= 0 {
		c = g
		goto a
	}
s:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(aY<<2)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	Fn21526(m, l0, 8958057, e)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	c = g
	goto a
l:
	n = v
t:
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	Z = base.B2i32(w == 25520400)
	if w == 25520400 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if x != 0 {
		n = x
		goto t
	}
u:
	o = Z
	goto m
n:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if (ab|o)&1 != 0 {
		goto e
	}
	y = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(ac+4)+192))
	if z == y {
		k = y
		goto f
	}
	i = z
v:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if j&1 != 0 {
		k = j
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if ae&1 != 0 {
		k = j
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if A != 0 {
		i = A
		goto v
	}
	k = j
f:
	if k&1 != 0 {
		goto e
	}
	c = 0
	goto a
o:
	B = 0
	C = Fn21783(m, l0, b, B, B)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if ak == 0 {
		goto w
	}
x:
	if C != 0 {
		c = C
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	if al&32 == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto p
w:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto x
y:
	c = 0
	goto a
q:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	if an&32 != 0 {
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	if G&65536 != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = -1
	az = m.G0
	d = az - 32
	m.G0 = d
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2077)))
	if aA&2 == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+1876))
	if J == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	K = d + 12
	aB = Fn22190(m, K, d+24, 9223372036854775807)
	a = m.M
	aC = Fn22188(m, K, 45)
	a = m.M
	if aC != 0 {
		goto c
	}
	aD = Fn22190(m, d+12, d+16, 9223372036854775807)
	a = m.M
	if aD != 0 {
		goto B
	}
	if aB != 0 {
		goto C
	}
	S = *(*int64)(unsafe.Add(a, uint32(d)+16))
	r = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if S < r {
		goto c
	}
	T = S - r
	if T == 9223372036854775807 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = T + 1
	*(*int64)(unsafe.Add(a, uint32(l0)+1880)) = r
g:
	L = 0
D:
	m.G0 = d + 32
	if L != 0 {
		goto d
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	if 0 <= a2 {
		goto E
	}
F:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	if N&16384 == 0 {
		goto G
	}
H:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+776))
	if aH != 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aI != 0 {
		goto d
	}
	O = Fn21801(m, l0, b, f, 1, 21)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if O == 0 {
		goto d
	}
	c = O
	goto a
z:
	D = Fn21457(m, l0, 1, 0, e+14)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if D != 0 {
		c = D
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	if ap == 1 {
		goto I
	}
	F = Fn21800(m, l0, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if F != 0 {
		c = F
		goto a
	}
	c = 0
	goto a
I:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	ar = aq & 223
	*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(ar)
	E = Fn21799(m, l0, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if E != 0 {
		c = E
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	c = 0
	goto a
A:
	H = Fn21801(m, l0, b, f, int32(uint32(G&8192)>>13), 24)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if H != 0 {
		c = H
		goto a
	}
	I = 0
	av = Fn21783(m, l0, b, I, I)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.B2i32(ax|ay&32 == 0)
	c = av
	goto a
d:
	P = 0
	Q = Fn21783(m, l0, b, P, P)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if aR != 0 {
		c = Q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	c = Q
	goto a
c:
	L = 33
	goto D
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = -1
	goto g
B:
	a1 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+1880)) = a1
	goto g
C:
	q = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if q == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+1880)) = 0 - q
	goto g
E:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	aF = aE | 2
	*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(aF)
	goto F
j:
	if p != 0 {
		c = p
		goto a
	}
	goto d
k:
	aO = Fn21801(m, l0, b, f, int32(uint32(N&8192)>>13), 23)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	p = aO
	goto j
i:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aL != 0 {
		goto k
	}
	aM = Fn21801(m, l0, b, f, 1, 22)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	p = aM
	goto j
J:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+776))
	if aK == 0 {
		goto k
	}
	goto i
G:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aG != 0 {
		goto J
	}
	goto H
r:
	aV = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if aV <= 0 {
		c = g
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, _consts[175]))
	if 0 < aW {
		goto s
	}
	c = g
	goto a
}
func Fn22326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cg, y, ch, aB, ci, aC, z, aD, cj, aE, aF, e, ck, b, aG, k int32
	var h, A, aH, aI, B, aJ, C, aK, aL, D, E, aM, aN, aO, F, aP int32
	var G, aQ, aR, H, I, aS, aT, aU, J, K, aV, aW, L, N, aX, aY int32
	var aZ, p, a0, cl, cm, cn, co, O, q, cp, P, a1, r, a2, Q, o int32
	var cq, cr, a3, a4, f, cs, c, a5, l, i, R, a6, a7, S, a8, T int32
	var a9, ba, U, V, bb, bc, bd, W, be, X, bf, bg, Y, Z, bh, bi int32
	var bj, aa, ab, bk, bl, ac, ad, bm, bn, bo, s, t, ae, bp, af, bq int32
	var br, ag, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, ct, ah, ai, cu int32
	var cv, cw, cx, u, cy, bC, v, bD, bE, cz, cA, bF, bG, g, cB, d int32
	var bH, n, j, aj, bI, bJ, ak, bK, al, bL, bM, am, an, bN, bO, bP int32
	var ao, bQ, ap, bR, bS, aq, ar, bT, bU, bV, as, at, bW, bX, au, av int32
	var bY, bZ, b0, w, x, aw, b1, ax, b2, b3, b4, ay, b5, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, cC, az, aA, cD, cE, cF, cG, cH, cI, cJ, ce int32
	var cK, cf, cL, cM int32
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if cg != 1229209940 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = l1
	O = l2
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = O
	q = Fn13348(m, l0+232, l3)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if a1 != 0 {
		u = a1
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	a2 = 4
	Q = r + a2
	o = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+216)))
	if cq&a2 != 0 {
		goto b
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+776)))
	if cr != 0 {
		goto b
	}
	a3 = -1
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	if 32767 < uint32(a4) {
		s = a3
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if 32767 < uint32(f) {
		s = a3
		goto d
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+436)))
	if cs != 0 {
		goto n
	}
	s = (a4 + 1) * f
d:
	t = s
o:
	if 16384 < uint32(t) {
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if ae&15 != 8 {
		goto b
	}
	bp = ae & 240
	if 112 < uint32(bp) {
		goto b
	}
	af = int32(uint32(ae) >> 4)
	bq = int32(128) << (uint(af) % 32)
	if uint32(bq) < uint32(t) {
		goto b
	}
	br = af << 12
	ag = af - 1
	bs = br ^ -2048
	bt = bp + 8
	bu = br | 2048
	bv = bq
p:
	bw = bt - 16
	bx = 4096
	by = bs + bx
	bz = bu - bx
	if ag == 0 {
		goto q
	}
	bA = 1
	bB = int32(uint32(bv) >> (uint(bA) % 32))
	if uint32(t) <= uint32(bB) {
		ag = ag - bA
		bs = by
		bt = bw
		bu = bz
		bv = bB
		goto p
	}
q:
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(bw)
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	ah = ct & 224
	ai = 31
	cu = base.I32_div_u_s(ah+bz, ai)
	cv = ah | (ah - cu*ai - by) ^ ai
	*(*uint8)(unsafe.Add(a, uint32(r)+5)) = uint8(cv)
b:
	if o != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = Q
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = cx | 4
	if l3 == 0 {
		u = o
		goto h
	}
	if q == 0 {
		O = P
		goto g
	}
	u = o
h:
	if q != 0 {
		goto t
	}
	if P != 0 {
		O = P
		goto g
	}
	if l3 != 4 {
		goto i
	}
	Fn22232(m, l0, 8875426)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if cJ == 0 {
		goto u
	}
v:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	Fn22232(m, l0, cL)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	Fn22232(m, l0, cH)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	if y == 0 {
		goto x
	}
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if aC == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = aC
y:
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn22247(m, l0, z)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if aD != 0 {
		z = aD
		goto y
	}
k:
	aE = -1
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	if 32767 < uint32(aF) {
		p = aE
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if 32767 < uint32(e) {
		p = aE
		goto e
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+436)))
	if ck != 0 {
		goto z
	}
	p = (aF + 1) * e
e:
	a0 = p
A:
	cl = Fn22328(m, l0, 1229209940, a0)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl != 0 {
		goto w
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = co + 4
	goto m
x:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	aB = Fn22249(m, l0, ch+4)
	a = m.M
	ci = m.ExcPending
	if ci == 0 {
		*(*int32)(unsafe.Add(a, uint32(aB))) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+288)) = aB
		goto k
	}
a:
	return
z:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+442)))
	aG = 3
	k = int32(uint32(b) >> (uint(aG) % 32))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	A = int32(uint32(h+7) >> (uint(aG) % 32))
	if A != 0 {
		goto B
	}
	B = 0
C:
	aJ = 3
	C = int32(uint32(h+aJ) >> (uint(aJ) % 32))
	if C != 0 {
		goto D
	}
	D = B
E:
	E = int32(uint32(h+3) >> 2)
	if E != 0 {
		goto F
	}
	F = D
G:
	aP = h + 1
	G = int32(uint32(aP) >> 2)
	if G != 0 {
		goto H
	}
	H = F
I:
	I = int32(uint32(aP) >> 1)
	if I != 0 {
		goto J
	}
	J = H
K:
	K = int32(uint32(h) >> 1)
	if K != 0 {
		goto L
	}
	N = J
M:
	if h == 0 {
		p = N
		goto e
	}
	aX = 7
	if uint32(aX) < uint32(b) {
		goto N
	}
	aY = int32(uint32(h*b+aX) >> 3)
O:
	aZ = 1
	a0 = (aY+aZ)*int32(uint32(e)>>(uint(aZ)%32)) + N
	goto A
B:
	aH = 7
	if uint32(aH) < uint32(b) {
		goto P
	}
	aI = int32(uint32(A*b+aH) >> 3)
Q:
	B = (aI + 1) * int32(uint32(e+7)>>3)
	goto C
P:
	aI = A * k
	goto Q
D:
	aK = 7
	if uint32(aK) < uint32(b) {
		goto R
	}
	aL = int32(uint32(b*C+aK) >> 3)
S:
	D = (aL+1)*int32(uint32(e+7)>>3) + B
	goto E
R:
	aL = C * k
	goto S
F:
	aM = 7
	if uint32(aM) < uint32(b) {
		goto T
	}
	aN = int32(uint32(b*E+aM) >> 3)
U:
	aO = 3
	F = (aN+1)*int32(uint32(e+aO)>>(uint(aO)%32)) + D
	goto G
T:
	aN = E * k
	goto U
H:
	aQ = 7
	if uint32(aQ) < uint32(b) {
		goto V
	}
	aR = int32(uint32(b*G+aQ) >> 3)
W:
	H = (aR+1)*int32(uint32(e+3)>>2) + F
	goto I
V:
	aR = G * k
	goto W
J:
	aS = 7
	if uint32(aS) < uint32(b) {
		goto X
	}
	aT = int32(uint32(b*I+aS) >> 3)
Y:
	aU = 1
	J = (aT+aU)*int32(uint32(e+aU)>>2) + H
	goto K
X:
	aT = I * k
	goto Y
L:
	aV = 7
	if uint32(aV) < uint32(b) {
		goto Z
	}
	aW = int32(uint32(b*K+aV) >> 3)
aa:
	L = 1
	N = (aW+L)*int32(uint32(e+L)>>(uint(L)%32)) + J
	goto M
Z:
	aW = K * k
	goto aa
N:
	aY = h * k
	goto O
i:
	return
t:
	if l3 != 4 {
		goto j
	}
	if q != 1 {
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	bD = 4
	bE = v + bD
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+216)))
	if cz&bD != 0 {
		goto c
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+776)))
	if cA != 0 {
		goto c
	}
	bF = -1
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	if 32767 < uint32(bG) {
		w = bF
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if 32767 < uint32(g) {
		w = bF
		goto f
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+436)))
	if cB != 0 {
		goto ab
	}
	w = (bG + 1) * g
f:
	x = w
ac:
	if 16384 < uint32(x) {
		goto c
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if aw&15 != 8 {
		goto c
	}
	b1 = aw & 240
	if 112 < uint32(b1) {
		goto c
	}
	ax = int32(uint32(aw) >> 4)
	b2 = int32(128) << (uint(ax) % 32)
	if uint32(b2) < uint32(x) {
		goto c
	}
	b3 = ax << 12
	b4 = b1 + 8
	ay = ax - 1
	b5 = b3 | 2048
	b6 = b3 ^ -2048
	b7 = b2
ad:
	b8 = b4 - 16
	b9 = 4096
	ca = b6 + b9
	cb = b5 - b9
	if ay == 0 {
		goto ae
	}
	cc = 1
	cd = int32(uint32(b7) >> (uint(cc) % 32))
	if uint32(x) <= uint32(cd) {
		b4 = b8
		ay = ay - cc
		b5 = cb
		b6 = ca
		b7 = cd
		goto ad
	}
ae:
	*(*uint8)(unsafe.Add(a, uint32(v)+4)) = uint8(b8)
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+5)))
	az = cC & 224
	aA = 31
	cD = base.I32_div_u_s(az+cb, aA)
	cE = az | (az - cD*aA - ca) ^ aA
	*(*uint8)(unsafe.Add(a, uint32(v)+5)) = uint8(cE)
c:
	if bC != u {
		goto af
	}
ag:
	*(*int64)(unsafe.Add(a, uint32(l0)+244)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = cG | 12
	goto i
n:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+442)))
	a5 = 3
	l = int32(uint32(c) >> (uint(a5) % 32))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	R = int32(uint32(i+7) >> (uint(a5) % 32))
	if R != 0 {
		goto ah
	}
	S = 0
ai:
	a8 = 3
	T = int32(uint32(i+a8) >> (uint(a8) % 32))
	if T != 0 {
		goto aj
	}
	U = S
ak:
	V = int32(uint32(i+3) >> 2)
	if V != 0 {
		goto al
	}
	W = U
am:
	be = i + 1
	X = int32(uint32(be) >> 2)
	if X != 0 {
		goto an
	}
	Y = W
ao:
	Z = int32(uint32(be) >> 1)
	if Z != 0 {
		goto ap
	}
	aa = Y
aq:
	ab = int32(uint32(i) >> 1)
	if ab != 0 {
		goto ar
	}
	ad = aa
as:
	if i == 0 {
		s = ad
		goto d
	}
	bm = 7
	if uint32(bm) < uint32(c) {
		goto at
	}
	bn = int32(uint32(i*c+bm) >> 3)
au:
	bo = 1
	t = (bn+bo)*int32(uint32(f)>>(uint(bo)%32)) + ad
	goto o
ah:
	a6 = 7
	if uint32(a6) < uint32(c) {
		goto av
	}
	a7 = int32(uint32(R*c+a6) >> 3)
aw:
	S = (a7 + 1) * int32(uint32(f+7)>>3)
	goto ai
av:
	a7 = R * l
	goto aw
aj:
	a9 = 7
	if uint32(a9) < uint32(c) {
		goto ax
	}
	ba = int32(uint32(c*T+a9) >> 3)
ay:
	U = (ba+1)*int32(uint32(f+7)>>3) + S
	goto ak
ax:
	ba = T * l
	goto ay
al:
	bb = 7
	if uint32(bb) < uint32(c) {
		goto az
	}
	bc = int32(uint32(c*V+bb) >> 3)
aA:
	bd = 3
	W = (bc+1)*int32(uint32(f+bd)>>(uint(bd)%32)) + U
	goto am
az:
	bc = V * l
	goto aA
an:
	bf = 7
	if uint32(bf) < uint32(c) {
		goto aB
	}
	bg = int32(uint32(c*X+bf) >> 3)
aC:
	Y = (bg+1)*int32(uint32(f+3)>>2) + W
	goto ao
aB:
	bg = X * l
	goto aC
ap:
	bh = 7
	if uint32(bh) < uint32(c) {
		goto aD
	}
	bi = int32(uint32(c*Z+bh) >> 3)
aE:
	bj = 1
	aa = (bi+bj)*int32(uint32(f+bj)>>2) + Y
	goto aq
aD:
	bi = Z * l
	goto aE
ar:
	bk = 7
	if uint32(bk) < uint32(c) {
		goto aF
	}
	bl = int32(uint32(c*ab+bk) >> 3)
aG:
	ac = 1
	ad = (bl+ac)*int32(uint32(f+ac)>>(uint(ac)%32)) + aa
	goto as
aF:
	bl = ab * l
	goto aG
at:
	bn = i * l
	goto au
r:
	Fn22325(m, l0, 1229209940, Q, o)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto s
ab:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+442)))
	bH = 3
	n = int32(uint32(d) >> (uint(bH) % 32))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	aj = int32(uint32(j+7) >> (uint(bH) % 32))
	if aj != 0 {
		goto aH
	}
	ak = 0
aI:
	bK = 3
	al = int32(uint32(j+bK) >> (uint(bK) % 32))
	if al != 0 {
		goto aJ
	}
	am = ak
aK:
	an = int32(uint32(j+3) >> 2)
	if an != 0 {
		goto aL
	}
	ao = am
aM:
	bQ = j + 1
	ap = int32(uint32(bQ) >> 2)
	if ap != 0 {
		goto aN
	}
	aq = ao
aO:
	ar = int32(uint32(bQ) >> 1)
	if ar != 0 {
		goto aP
	}
	as = aq
aQ:
	at = int32(uint32(j) >> 1)
	if at != 0 {
		goto aR
	}
	av = as
aS:
	if j == 0 {
		w = av
		goto f
	}
	bY = 7
	if uint32(bY) < uint32(d) {
		goto aT
	}
	bZ = int32(uint32(j*d+bY) >> 3)
aU:
	b0 = 1
	x = (bZ+b0)*int32(uint32(g)>>(uint(b0)%32)) + av
	goto ac
aH:
	bI = 7
	if uint32(bI) < uint32(d) {
		goto aV
	}
	bJ = int32(uint32(aj*d+bI) >> 3)
aW:
	ak = (bJ + 1) * int32(uint32(g+7)>>3)
	goto aI
aV:
	bJ = aj * n
	goto aW
aJ:
	bL = 7
	if uint32(bL) < uint32(d) {
		goto aX
	}
	bM = int32(uint32(d*al+bL) >> 3)
aY:
	am = (bM+1)*int32(uint32(g+7)>>3) + ak
	goto aK
aX:
	bM = al * n
	goto aY
aL:
	bN = 7
	if uint32(bN) < uint32(d) {
		goto aZ
	}
	bO = int32(uint32(d*an+bN) >> 3)
a0:
	bP = 3
	ao = (bO+1)*int32(uint32(g+bP)>>(uint(bP)%32)) + am
	goto aM
aZ:
	bO = an * n
	goto a0
aN:
	bR = 7
	if uint32(bR) < uint32(d) {
		goto a1
	}
	bS = int32(uint32(d*ap+bR) >> 3)
a2:
	aq = (bS+1)*int32(uint32(g+3)>>2) + ao
	goto aO
a1:
	bS = ap * n
	goto a2
aP:
	bT = 7
	if uint32(bT) < uint32(d) {
		goto a3
	}
	bU = int32(uint32(d*ar+bT) >> 3)
a4:
	bV = 1
	as = (bU+bV)*int32(uint32(g+bV)>>2) + aq
	goto aQ
a3:
	bU = ar * n
	goto a4
aR:
	bW = 7
	if uint32(bW) < uint32(d) {
		goto a5
	}
	bX = int32(uint32(d*at+bW) >> 3)
a6:
	au = 1
	av = (bX+au)*int32(uint32(g+au)>>(uint(au)%32)) + as
	goto aS
a5:
	bX = at * n
	goto a6
aT:
	bZ = j * n
	goto aU
af:
	Fn22325(m, l0, 1229209940, bE, bC-u)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto ag
u:
	ce = q + 7
	if uint32(ce) <= 9 {
		goto a7
	}
	cf = 8866910
a8:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = cf
	goto v
a7:
	cK = *(*int32)(unsafe.Add(a, uint32(ce<<2)+uint32(_consts[177])))
	cf = cK
	goto a8
}
func Fn22509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, aC, aD, aE, L, N, O, P, w, x, Q, R, n, S, aF, y int32
	var c, z, T, U, V, W, X, Y, Z, aa, b, ab, A, ac, ad, ae int32
	var B, C, af, aG, ag, e, D, E, f, ah, ai, o, aH, aI, aj, aJ int32
	var aK, ak, g, al, h, p, am, aL, aM, aN, aO, aP, aQ, aR, an, ao int32
	var ap, aq, ar, i, j, k, F, l, as, d, aS, aT, aU, aV, aW, q int32
	var G, aX, aY, aZ, a0, a1, a2, a3, a4, H, a5, I, a6, at, J, a7 int32
	var a8, au, av, r, s, t, aw, u, a9, ba, bb, ax, bc, v, bd, be int32
	var ay, az, bf, bg, bh, bi, aA, bj, aB int32
	K = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if aE != 0 {
		L = K
	} else {
		L = 3
	}
	N = aC << (uint(L) % 32)
	O = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if O < -1 {
	} else {
		P = N << 1
		w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		x = P - w
		if x <= 0 {
		} else {
			Q = x & 7
			R = w - P
			n = K
			for {
				S = 2
				aF = *(*int32)(unsafe.Add(a, uint32(l2-4+n<<(uint(S)%32))))
				y = aF + w<<1
				c = int32(*(*uint16)(unsafe.Add(a, uint32(y-S))))
				if Q != 0 {
					z = y
					T = R
					U = Q
					for {
						*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(c)
						V = 1
						W = T + V
						X = z + 2
						Y = U - V
						if Y != 0 {
							z = X
							T = W
							U = Y
							continue
						}
						break
						break
					}
					Z = X
					aa = 0 - W
				} else {
					Z = y
					aa = x
				}
				if base.B2i32(4294967288 < uint32(R)) == 0 {
					b = Z
					ab = aa + 8
					for {
						*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(c)
						A = 8
						*(*uint16)(unsafe.Add(a, uint32(b+A))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+4))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+2))) = uint16(c)
						ac = ab - A
						if A < ac {
							b = b + 16
							ab = ac
							continue
						}
						break
						break
					}
				} else {
				}
				if n != O+1 {
					n = n + 1
					continue
				}
				break
				break
			}
		}
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 0 < ad {
		ae = *(*int32)(unsafe.Add(a, uint32(l0)+192))
		B = ae << 4
		C = ae*-80 + 16384
		af = N - 2
		aG = *(*int32)(unsafe.Add(a, uint32(l2)))
		ag = 0
		e = aG
		D = ag
		E = ag
		for {
			f = 2
			ah = *(*int32)(unsafe.Add(a, uint32(l3+D<<(uint(f)%32))))
			ai = l2 + E<<(uint(f)%32)
			o = *(*int32)(unsafe.Add(a, uint32(ai)+4))
			aH = int32(*(*int16)(unsafe.Add(a, uint32(o))))
			aI = int32(*(*int16)(unsafe.Add(a, uint32(e))))
			aj = aH + aI
			aJ = int32(*(*int16)(unsafe.Add(a, uint32(e)+2)))
			aK = int32(*(*int16)(unsafe.Add(a, uint32(o)+2)))
			ak = E + f
			g = *(*int32)(unsafe.Add(a, uint32(l2+ak<<(uint(f)%32))))
			al = int32(*(*int16)(unsafe.Add(a, uint32(g))))
			h = 4
			p = *(*int32)(unsafe.Add(a, uint32(ai-h)))
			am = int32(*(*int16)(unsafe.Add(a, uint32(p))))
			aL = int32(*(*int16)(unsafe.Add(a, uint32(p)+4)))
			aM = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
			aN = int32(*(*int16)(unsafe.Add(a, uint32(o)+4)))
			aO = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
			aP = int32(*(*int16)(unsafe.Add(a, uint32(g)+2)))
			aQ = int32(*(*int16)(unsafe.Add(a, uint32(p)+2)))
			aR = int32(uint32((aj+aJ+aK)*C+(al+am+aL+aM+(aN+(aO+(aP+(aQ+(am+aj)+al))))<<1)*B+32768) >> 16)
			*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(aR)
			an = e + h
			ao = ah + f
			ap = o + h
			aq = g + h
			ar = p + h
			if af != 0 {
				i = aq
				j = an
				k = ap
				F = ao
				l = ar
				as = af
				for {
					d = 2
					aS = int32(*(*int16)(unsafe.Add(a, uint32(k+d))))
					aT = int32(*(*int16)(unsafe.Add(a, uint32(k))))
					aU = int32(*(*int16)(unsafe.Add(a, uint32(j+d))))
					aV = int32(*(*int16)(unsafe.Add(a, uint32(j))))
					aW = int32(*(*int16)(unsafe.Add(a, uint32(i-d))))
					q = 4
					G = l + q
					aX = int32(*(*int16)(unsafe.Add(a, uint32(G))))
					aY = int32(*(*int16)(unsafe.Add(a, uint32(l-d))))
					aZ = int32(*(*int16)(unsafe.Add(a, uint32(k-d))))
					a0 = int32(*(*int16)(unsafe.Add(a, uint32(j-d))))
					a1 = int32(*(*int16)(unsafe.Add(a, uint32(i+d))))
					a2 = int32(*(*int16)(unsafe.Add(a, uint32(i))))
					a3 = int32(*(*int16)(unsafe.Add(a, uint32(l+d))))
					a4 = int32(*(*int16)(unsafe.Add(a, uint32(l))))
					H = j + q
					a5 = int32(*(*int16)(unsafe.Add(a, uint32(H))))
					I = k + q
					a6 = int32(*(*int16)(unsafe.Add(a, uint32(I))))
					at = 1
					J = i + q
					a7 = int32(*(*int16)(unsafe.Add(a, uint32(J))))
					a8 = int32(uint32((aS+(aT+(aU+aV)))*C+(aW+(aX+aY+(aZ+(a0+(a1+(a2+(a3+a4)))+a5)+a6)<<(uint(at)%32))+a7)*B+32768) >> 16)
					*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(a8)
					au = F + d
					av = as - at
					if av != 0 {
						i = J
						j = H
						k = I
						F = au
						l = G
						as = av
						continue
					}
					break
					break
				}
				r = J
				s = H
				t = I
				aw = au
				u = G
			} else {
				r = aq
				s = an
				t = ap
				aw = ao
				u = ar
			}
			a9 = int32(*(*int16)(unsafe.Add(a, uint32(t))))
			ba = int32(*(*int16)(unsafe.Add(a, uint32(t)+2)))
			bb = int32(*(*int16)(unsafe.Add(a, uint32(s)+2)))
			ax = ba + bb
			bc = int32(*(*int16)(unsafe.Add(a, uint32(s))))
			v = 2
			bd = int32(*(*int16)(unsafe.Add(a, uint32(r-v))))
			be = int32(*(*int16)(unsafe.Add(a, uint32(u-v))))
			ay = int32(*(*int16)(unsafe.Add(a, uint32(r)+2)))
			az = int32(*(*int16)(unsafe.Add(a, uint32(u)+2)))
			bf = int32(*(*int16)(unsafe.Add(a, uint32(t-v))))
			bg = int32(*(*int16)(unsafe.Add(a, uint32(s-v))))
			bh = int32(*(*int16)(unsafe.Add(a, uint32(r))))
			bi = int32(*(*int16)(unsafe.Add(a, uint32(u))))
			aA = 1
			bj = int32(uint32((a9+(ax+bc))*C+(bd+(be+(ay+az))+(bf+(bg+(bh+(ax+bi+az)+ay)))<<(uint(aA)%32))*B+32768) >> 16)
			*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(bj)
			aB = D + aA
			if aB != ad {
				e = g
				D = aB
				E = ak
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, aC, aD, aE, L, N, O, P, w, x, Q, R, n, S, aF, y int32
	var c, z, T, U, V, W, X, Y, Z, aa, b, ab, A, ac, ad, ae int32
	var B, C, af, aG, ag, e, D, E, f, ah, ai, o, aH, aI, aj, aJ int32
	var aK, ak, g, al, h, p, am, aL, aM, aN, aO, aP, aQ, aR, an, ao int32
	var ap, aq, ar, i, j, k, F, l, as, d, aS, aT, aU, aV, aW, q int32
	var G, aX, aY, aZ, a0, a1, a2, a3, a4, H, a5, I, a6, at, J, a7 int32
	var a8, au, av, r, s, t, aw, u, a9, ba, bb, ax, bc, v, bd, be int32
	var ay, az, bf, bg, bh, bi, aA, bj, aB int32
	K = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if aE != 0 {
		L = K
	} else {
		L = 3
	}
	N = aC << (uint(L) % 32)
	O = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if O < -1 {
	} else {
		P = N << 1
		w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		x = P - w
		if x <= 0 {
		} else {
			Q = x & 7
			R = w - P
			n = K
			for {
				S = 2
				aF = *(*int32)(unsafe.Add(a, uint32(l2-4+n<<(uint(S)%32))))
				y = aF + w<<1
				c = int32(*(*uint16)(unsafe.Add(a, uint32(y-S))))
				if Q != 0 {
					z = y
					T = R
					U = Q
					for {
						*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(c)
						V = 1
						W = T + V
						X = z + 2
						Y = U - V
						if Y != 0 {
							z = X
							T = W
							U = Y
							continue
						}
						break
						break
					}
					Z = X
					aa = 0 - W
				} else {
					Z = y
					aa = x
				}
				if base.B2i32(4294967288 < uint32(R)) == 0 {
					b = Z
					ab = aa + 8
					for {
						*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(c)
						A = 8
						*(*uint16)(unsafe.Add(a, uint32(b+A))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+4))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+2))) = uint16(c)
						ac = ab - A
						if A < ac {
							b = b + 16
							ab = ac
							continue
						}
						break
						break
					}
				} else {
				}
				if n != O+1 {
					n = n + 1
					continue
				}
				break
				break
			}
		}
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 0 < ad {
		ae = *(*int32)(unsafe.Add(a, uint32(l0)+192))
		B = ae << 4
		C = ae*-80 + 16384
		af = N - 2
		aG = *(*int32)(unsafe.Add(a, uint32(l2)))
		ag = 0
		e = aG
		D = ag
		E = ag
		for {
			f = 2
			ah = *(*int32)(unsafe.Add(a, uint32(l3+D<<(uint(f)%32))))
			ai = l2 + E<<(uint(f)%32)
			o = *(*int32)(unsafe.Add(a, uint32(ai)+4))
			aH = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
			aI = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
			aj = aH + aI
			aJ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
			aK = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
			ak = E + f
			g = *(*int32)(unsafe.Add(a, uint32(l2+ak<<(uint(f)%32))))
			al = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
			h = 4
			p = *(*int32)(unsafe.Add(a, uint32(ai-h)))
			am = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
			aL = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
			aM = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
			aN = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
			aO = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
			aP = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
			aQ = int32(*(*uint16)(unsafe.Add(a, uint32(p)+2)))
			aR = int32(uint32((aj+aJ+aK)*C+(al+am+aL+aM+(aN+(aO+(aP+(aQ+(am+aj)+al))))<<1)*B+32768) >> 16)
			*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(aR)
			an = e + h
			ao = ah + f
			ap = o + h
			aq = g + h
			ar = p + h
			if af != 0 {
				i = aq
				j = an
				k = ap
				F = ao
				l = ar
				as = af
				for {
					d = 2
					aS = int32(*(*uint16)(unsafe.Add(a, uint32(k+d))))
					aT = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
					aU = int32(*(*uint16)(unsafe.Add(a, uint32(j+d))))
					aV = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
					aW = int32(*(*uint16)(unsafe.Add(a, uint32(i-d))))
					q = 4
					G = l + q
					aX = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
					aY = int32(*(*uint16)(unsafe.Add(a, uint32(l-d))))
					aZ = int32(*(*uint16)(unsafe.Add(a, uint32(k-d))))
					a0 = int32(*(*uint16)(unsafe.Add(a, uint32(j-d))))
					a1 = int32(*(*uint16)(unsafe.Add(a, uint32(i+d))))
					a2 = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
					a3 = int32(*(*uint16)(unsafe.Add(a, uint32(l+d))))
					a4 = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
					H = j + q
					a5 = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
					I = k + q
					a6 = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
					at = 1
					J = i + q
					a7 = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
					a8 = int32(uint32((aS+(aT+(aU+aV)))*C+(aW+(aX+aY+(aZ+(a0+(a1+(a2+(a3+a4)))+a5)+a6)<<(uint(at)%32))+a7)*B+32768) >> 16)
					*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(a8)
					au = F + d
					av = as - at
					if av != 0 {
						i = J
						j = H
						k = I
						F = au
						l = G
						as = av
						continue
					}
					break
					break
				}
				r = J
				s = H
				t = I
				aw = au
				u = G
			} else {
				r = aq
				s = an
				t = ap
				aw = ao
				u = ar
			}
			a9 = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
			ba = int32(*(*uint16)(unsafe.Add(a, uint32(t)+2)))
			bb = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
			ax = ba + bb
			bc = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
			v = 2
			bd = int32(*(*uint16)(unsafe.Add(a, uint32(r-v))))
			be = int32(*(*uint16)(unsafe.Add(a, uint32(u-v))))
			ay = int32(*(*uint16)(unsafe.Add(a, uint32(r)+2)))
			az = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
			bf = int32(*(*uint16)(unsafe.Add(a, uint32(t-v))))
			bg = int32(*(*uint16)(unsafe.Add(a, uint32(s-v))))
			bh = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
			bi = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
			aA = 1
			bj = int32(uint32((a9+(ax+bc))*C+(bd+(be+(ay+az))+(bf+(bg+(bh+(ax+bi+az)+ay)))<<(uint(aA)%32))*B+32768) >> 16)
			*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(bj)
			aB = D + aA
			if aB != ad {
				e = g
				D = aB
				E = ak
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22639(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, aq, k, g, ar, J, l, K, as, at, L, au, av, aw, ax, ay int32
	var N, az, O, P, aA, aB, e, Q, r, h, s, n, t, R, aC, o int32
	var S, T, i, u, U, V, W, f, aD, v, w, X, Y, j, x, y int32
	var aE, Z, z, A, aa, ab, B, ac, C, b, c, ad, ae, af, ag, D int32
	var ah, ai, aF, aG, aH, aI, aJ, aK, aj, ak, aL, E, al, am, an, d int32
	var F, aM, G, ao, p, aN, ap, aO, aP, aQ, aR, aS, H, I int32
	q = 0
	aq = m.G0
	k = aq - 16
	m.G0 = k
	g = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if q < ar {
		goto e
	}
f:
	O = *(*int32)(unsafe.Add(a, uint32(g)+44))
	P = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if O < P {
		goto g
	}
	d = l0
	F = k
h:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+148))
	G = aM + 1
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = G
	ao = *(*int32)(unsafe.Add(a, uint32(d)+320))
	if uint32(G) < uint32(ao) {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+436))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	m.T0[aR].(func(*base.Module, int32))(m, d)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	H = F
	I = 4
b:
	m.G0 = H + 16
	return I
e:
	J = q
	l = q
j:
	K = *(*int32)(unsafe.Add(a, uint32(l0+l+332)))
	as = *(*int32)(unsafe.Add(a, uint32(K)+4))
	at = *(*int32)(unsafe.Add(a, uint32(g+96+as<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+32))
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, at, L*au, L, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l+k))) = ax
	N = J + 1
	az = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if N < az {
		J = N
		l = l + 4
		goto j
	}
	goto f
a:
	return 0
g:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+40))
	e = l0
	Q = P
	r = aA
	h = g
	s = aB
	n = O
	t = k
	R = g + 52
	aC = l0 + 332
k:
	if uint32(s) < uint32(r) {
		goto l
	}
	E = Q
	al = r
m:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = am
	an = n + 1
	if an < E {
		Q = E
		r = al
		s = am
		n = an
		goto k
	}
	d = e
	F = t
	goto h
l:
	o = s
n:
	S = *(*int32)(unsafe.Add(a, uint32(e)+328))
	if 0 < S {
		goto o
	}
p:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+444))
	aF = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if aF == 0 {
		goto q
	}
r:
	aI = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aJ = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, e, R)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		goto s
	}
	aj = o + 1
	ak = *(*int32)(unsafe.Add(a, uint32(e)+348))
	if uint32(aj) < uint32(ak) {
		o = aj
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)+48))
	E = aL
	al = ak
	goto m
o:
	T = 0
	i = T
	u = T
t:
	U = u << 2
	V = *(*int32)(unsafe.Add(a, uint32(aC+U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+56))
	if W <= 0 {
		D = i
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(V)+52))
	if f <= 0 {
		D = i
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(U+t)))
	v = 2
	w = 0
	X = 7
	Y = f & X
	j = i
	x = w
	y = R + i<<(uint(v)%32)
u:
	aE = *(*int32)(unsafe.Add(a, uint32(aD+n<<(uint(v)%32)+x<<2)))
	Z = aE + o*f<<(uint(X)%32)
	if Y != 0 {
		goto v
	}
	ac = Z
	C = j
w:
	if base.B2i32(uint32(f) < 8) == 0 {
		goto x
	}
y:
	af = j + f
	ag = x + 1
	if ag != W {
		j = af
		x = ag
		y = y + f<<(uint(v)%32)
		goto u
	}
	D = af
c:
	ah = u + 1
	if ah != S {
		i = D
		u = ah
		goto t
	}
	goto p
v:
	z = y
	A = Z
	aa = 0
z:
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	ab = A + 128
	B = aa - 1
	if w-Y != B {
		z = z + 4
		A = ab
		aa = B
		goto z
	}
	ac = ab
	C = j - B
	goto w
x:
	b = h + C<<2
	c = ac
	ad = C + (w - f)
A:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = c + 896
	*(*int32)(unsafe.Add(a, uint32(b+76))) = c + 768
	*(*int32)(unsafe.Add(a, uint32(b+72))) = c + 640
	*(*int32)(unsafe.Add(a, uint32(b+68))) = c + 512
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = c + 384
	*(*int32)(unsafe.Add(a, uint32(b+60))) = c + 256
	*(*int32)(unsafe.Add(a, uint32(b+56))) = c + 128
	*(*int32)(unsafe.Add(a, uint32(b+52))) = c
	ae = ad + 8
	if j != ae {
		b = b + 32
		c = c + 1024
		ad = ae
		goto A
	}
	goto y
q:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+420))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+148))
	*(*int32)(unsafe.Add(a, uint32(aG)+108)) = aH
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = n
	H = t
	I = 0
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(d)+428))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+328))
	if 2 <= aN {
		goto B
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+332))
	if uint32(G) < uint32(ao-1) {
		goto C
	}
	aP = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = aP
d:
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = 0
	H = F
	I = 3
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = 1
	goto d
C:
	aO = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = aO
	goto d
}
func Fn22697(m *base.Module, l0 int32) {
	a := m.M
	var r, Z, aa, i, b, ab, s, c, t, u, v, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, j, am, k, l, n, an, ao, w, ap, aq, ar int32
	var as, x, o, d, y, at, au, z, A, B, p, C, q, e, f, av int32
	var D, E, F, G, aw, ax, ay, az, aA, aB, H, I, J, K, aC, L int32
	var N, g, O, aD, P, Q, aE, aF, R, aG, h, S, aH, aI, T, aJ int32
	var U, aK, V, W, aL, X, aM, aN int32
	var Y int64
	r = 0
	Z = m.G0
	m.G0 = Z - 32
	aa = m.G0
	if aa < r {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if b != 0 {
		goto f
	}
	s = base.B2i32(i != 0)
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	if 13 < t {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if base.B2i32(u != 0)&base.B2i32(t != u-1) != 0 {
		goto c
	}
	if s == 0 {
		goto h
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = 16
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	*(*int32)(unsafe.Add(a, uint32(ae)+32)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	*(*int32)(unsafe.Add(a, uint32(ag)+36)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.T0[aj].(func(*base.Module, int32))(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
h:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if 0 < al {
		goto i
	}
	if b != 0 {
		goto j
	}
	V = 15393
k:
	if b != 0 {
		goto l
	}
	W = 15395
m:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if aL != 0 {
		goto n
	}
	X = W
o:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
b:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Y
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aM
	aN = m.G0
	m.G0 = aN + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	s = base.B2i32(i < b) | base.B2i32(63 < i) | base.B2i32(ab != 1)
	goto g
a:
	return
i:
	j = r
p:
	am = *(*int32)(unsafe.Add(a, uint32(l0+332+j<<2)))
	k = *(*int32)(unsafe.Add(a, uint32(am)+4))
	l = k << 8
	n = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if b == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l+n)))
	if 0 <= ao {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = 115
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ap)+28)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	m.T0[ar].(func(*base.Module, int32, int32))(m, l0, -1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if 0 < x {
		goto q
	}
	o = x
r:
	d = n + (l + o<<2)
	y = o - 1
s:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if 2 <= at {
		goto t
	}
	z = 0
u:
	*(*int32)(unsafe.Add(a, uint32(d+an<<8))) = z
	A = y + 1
	B = 9
	p = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	if p <= B {
		goto v
	}
	C = p
w:
	if A < C {
		d = d + 4
		y = A
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if q <= p {
		goto x
	}
y:
	H = j + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if H < I {
		j = H
		goto p
	}
	if b != 0 {
		goto z
	}
	J = 15393
A:
	if b != 0 {
		goto B
	}
	K = 15395
C:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if aC != 0 {
		goto D
	}
	L = K
E:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	if I <= 0 {
		goto b
	}
	N = c + 52
	if b != 0 {
		goto F
	}
	h = 332
	S = 0
G:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if aH == 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(h+c-300))) = 0
	U = S + 1
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if U < aK {
		h = h + 4
		S = U
		goto G
	}
	goto b
q:
	o = 1
	goto r
t:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	z = au
	goto u
v:
	C = B
	goto w
x:
	e = n + (l + q<<2)
	f = q
J:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = 0
	if E < D {
		goto K
	}
	F = E
L:
	if av != F {
		goto M
	}
N:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	if f < aB {
		e = e + 4
		f = f + 1
		goto J
	}
	goto y
K:
	F = D
	goto L
M:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = 115
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aw)+28)) = f
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	m.T0[ay].(func(*base.Module, int32, int32))(m, l0, -1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto N
z:
	J = 15392
	goto A
B:
	K = 15394
	goto C
D:
	L = J
	goto E
F:
	g = 332
	O = 0
O:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	P = *(*int32)(unsafe.Add(a, uint32(aD)+24))
	Q = N + P<<2
	Fn22619(m, l0, 0, P, Q)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+c-300))) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aF
	R = O + 1
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if R < aG {
		g = g + 4
		O = R
		goto O
	}
	goto b
H:
	aI = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	T = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	Fn22619(m, l0, 1, T, N+T<<2)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto I
j:
	V = 15392
	goto k
l:
	W = 15394
	goto m
n:
	X = V
	goto o
}
func Fn22701(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, at, b, au, c, K, av, aw, y, ax, ay, az, aA, aB, aC, L int32
	var z, N, aD, A, aE, l, aF, aG, B, O, P, Q, R, aH, S, n int32
	var C, o, T, aI, aJ, U, D, aK, aL, V, W, aM, aN, X, E, p int32
	var q, F, Y, G, Z, aa, ab, ac, aO, aP, aQ, d, r, g, ad, aR int32
	var aS, aT, aU, aV, ae, h, af, ag, H, s, ah, ai, i, t, e, aj int32
	var ak, aW, aX, u, j, v, k, w, al, aY, am, aZ, a0, a1, a2, I int32
	var an, ao, ap, aq, J, a3, a4, ar, as, a5, f int32
	var a6, a7, a8, a9 int64
	x = 0
	at = m.G0
	b = at - 48
	m.G0 = b
	au = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if K == x {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if av != 0 {
		l = K
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	ax = *(*int32)(unsafe.Add(a, uint32(y)+24))
	ay = base.I32_div_s(aw, int32(8))
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = ax + ay
	az = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aA = m.T0[az].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		f = x
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if 0 < aC {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = A
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if aE != 0 {
		l = A
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	l = A
c:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aF == 0 {
		goto j
	}
	ar = l
k:
	as = 1
	if ar == 0 {
		f = as
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a5 - 1
	f = as
b:
	m.G0 = b + 48
	return f
g:
	l = 0
	goto c
a:
	return 0
h:
	L = 0
	z = c + 32
l:
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	N = L + 1
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if N < aD {
		L = N
		z = z + 4
		goto l
	}
	goto i
j:
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a7
	aG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	P = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if 0 < aH {
		goto m
	}
	I = B
	an = Q
	ao = P
	ap = R
	aq = O
n:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(I))) = aq
	J = c + 28
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = a3
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(J))) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ap
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	ar = a4
	goto k
m:
	S = b + 8 | 4
	n = Q
	C = R
	o = 0
	T = x
o:
	aI = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+o+360)))
	U = 2
	D = aJ << (uint(U) % 32)
	aK = *(*int32)(unsafe.Add(a, uint32(l0+332+D)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	V = *(*int32)(unsafe.Add(a, uint32(c+52+aL<<(uint(U)%32))))
	if n <= 7 {
		goto p
	}
	p = n
	q = C
q:
	F = 8
	Y = *(*int32)(unsafe.Add(a, uint32(V+int32(uint32(q)>>(uint(p-F)%32))&255<<2)+148))
	G = Y >> (uint(F) % 32)
	if F < G {
		Z = p
		aa = G
		ab = q
		goto e
	}
	d = Y & 255
	r = q
	g = p - G
r:
	if d == 0 {
		goto s
	}
	if g < d {
		goto t
	}
	ae = g
	h = r
u:
	af = -1
	ag = af << (uint(d) % 32)
	H = 1
	s = ae - d
	ah = int32(int64(ag)^int64(af)) & int32(uint32(h)>>(uint(s)%32))
	if ah < H<<(uint(d-H)%32) {
		goto v
	}
	ai = 0
w:
	i = ai + ah
	t = D + S
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	aj = 0
	if base.B2i32(aj <= e)&base.B2i32(e^2147483647 < i) == aj {
		goto x
	}
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = 6
	aW = *(*int32)(unsafe.Add(a, uint32(ak)))
	m.T0[aW].(func(*base.Module, int32))(m, l0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	u = e
	j = s
	v = i
	k = h
	w = t
d:
	al = u + v
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	aY = al << (uint(au) % 32)
	*(*uint16)(unsafe.Add(a, uint32(aI))) = uint16(aY)
	am = T + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if am < aZ {
		n = j
		C = k
		o = o + 4
		T = am
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	I = a2
	an = j
	ao = a0
	ap = k
	aq = a1
	goto n
e:
	ac = Fn22621(m, b+28, ab, Z, V, aa)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if ac < 0 {
		f = 0
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d = ac
	r = aP
	g = aQ
	goto r
p:
	W = 0
	aM = Fn22620(m, b+28, C, n, W)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		f = W
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+36))
	E = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if E < 8 {
		Z = E
		aa = 1
		ab = X
		goto e
	}
	p = E
	q = X
	goto q
s:
	ad = D + S
	aR = *(*int32)(unsafe.Add(a, uint32(ad)))
	u = aR
	j = g
	v = 0
	k = r
	w = ad
	goto d
t:
	aS = Fn22620(m, b+28, r, g, d)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		aU = *(*int32)(unsafe.Add(a, uint32(b)+36))
		aV = *(*int32)(unsafe.Add(a, uint32(b)+40))
		ae = aV
		h = aU
		goto u
	}
	f = 0
	goto b
v:
	ai = int32(int64(ag) + int64(H))
	goto w
x:
	if 0 <= e {
		u = e
		j = s
		v = i
		k = h
		w = t
		goto d
	}
	if -2147483648-e <= i {
		u = e
		j = s
		v = i
		k = h
		w = t
		goto d
	}
	goto f
	goto f
}
func Fn22925(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, ag, g, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, b, aw, ax, ay, az, B, aA, C, e, c, j, D, k, l int32
	var n, o, E, p, F, q, G, H, I, J, h, K, L, N, O, aB int32
	var P, r, aC, Q, R, aD, S, f, d, s, T, t, u, v, w, U int32
	var x, V, y, W, X, Y, Z, i, aa, ab, ac, ad, aE, ae, aF, z int32
	var af, aG int32
	A = 0
	ag = m.G0
	g = ag - 16
	m.G0 = g
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	if A < ah {
		goto c
	}
	ai = Fn28022(m, l1)
	a = m.M
	if ai != 3 {
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aj != 77 {
		goto b
	}
	ak = Fn28015(m, l1, 9205395)
	a = m.M
	if ak == 0 {
		goto d
	}
	al = Fn28015(m, l1, 9196168)
	a = m.M
	if al == 0 {
		goto e
	}
	am = Fn28015(m, l1, 9188735)
	a = m.M
	if am == 0 {
		goto f
	}
	an = Fn28015(m, l1, 9183815)
	a = m.M
	if an == 0 {
		goto g
	}
	ao = Fn28015(m, l1, 9177907)
	a = m.M
	if ao == 0 {
		goto h
	}
	ap = Fn28015(m, l1, 9175084)
	a = m.M
	if ap == 0 {
		goto i
	}
	aq = Fn28015(m, l1, 9167289)
	a = m.M
	if aq == 0 {
		goto j
	}
	ar = Fn28015(m, l1, 9164907)
	a = m.M
	if ar == 0 {
		goto k
	}
	as = Fn28015(m, l1, 9160772)
	a = m.M
	if as == 0 {
		goto l
	}
	at = Fn28015(m, l1, 9210016)
	a = m.M
	if at == 0 {
		goto m
	}
	au = Fn28015(m, l1, 9204913)
	a = m.M
	if au == 0 {
		goto n
	}
	av = Fn28015(m, l1, 9193757)
	a = m.M
	if av != 0 {
		goto b
	}
	b = 11
a:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aw&8 != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if B == 127 {
		goto q
	}
	r = B
r:
	*(*uint8)(unsafe.Add(a, uint32(l0)+102)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	Q = aC & -12
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(Q)
	R = r + 1
	if R&255 == 127 {
		goto s
	}
	z = R
	af = Q
t:
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(l0)+122)) = uint8(z)
	aG = z + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(aG)
c:
	m.G0 = g + 16
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto c
d:
	b = 0
	goto a
e:
	b = 1
	goto a
f:
	b = 2
	goto a
g:
	b = 3
	goto a
h:
	b = 4
	goto a
i:
	b = 5
	goto a
j:
	b = 6
	goto a
k:
	b = 7
	goto a
l:
	b = 8
	goto a
m:
	b = 9
	goto a
n:
	b = 10
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+128))
	m.T0[ay].(func(*base.Module, int32, int32))(m, l0, g+12)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		goto p
	}
	return
q:
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(aA)
	C = A
u:
	e = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	c = 0
	j = 127
	D = -1
v:
	k = l0 + c
	l = int32(*(*int8)(unsafe.Add(a, uint32(k+102))))
	n = int32(*(*int8)(unsafe.Add(a, uint32(k+101))))
	o = int32(*(*int8)(unsafe.Add(a, uint32(k+100))))
	E = base.B2i32(e < o) & base.B2i32(o < j)
	if E != 0 {
		goto w
	}
	p = j
x:
	F = base.B2i32(e < n) & base.B2i32(n < p)
	if F != 0 {
		goto y
	}
	q = p
z:
	G = base.B2i32(e < l) & base.B2i32(l < q)
	if G != 0 {
		goto A
	}
	H = q
B:
	if E != 0 {
		goto C
	}
	I = D
D:
	if F != 0 {
		goto E
	}
	J = I
F:
	if G != 0 {
		goto G
	}
	h = J
H:
	K = c + 3
	if K != 24 {
		c = K
		j = H
		D = h
		goto v
	}
	if h < 0 {
		P = e
		goto I
	}
	L = 1
	N = e + L
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(h+(l0+100)))) = uint8(N)
	O = C + L
	if O != 24 {
		C = O
		goto u
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	P = aB
I:
	r = P + 1
	goto r
w:
	p = o
	goto x
y:
	q = n
	goto z
A:
	H = l
	goto B
C:
	I = c
	goto D
E:
	J = c + 1
	goto F
G:
	h = c + 2
	goto H
s:
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(aD)
	S = 0
J:
	f = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	d = 0
	s = 127
	T = -1
K:
	t = l0 + d
	u = int32(*(*int8)(unsafe.Add(a, uint32(t+102))))
	v = int32(*(*int8)(unsafe.Add(a, uint32(t+101))))
	w = int32(*(*int8)(unsafe.Add(a, uint32(t+100))))
	U = base.B2i32(f < w) & base.B2i32(w < s)
	if U != 0 {
		goto L
	}
	x = s
M:
	V = base.B2i32(f < v) & base.B2i32(v < x)
	if V != 0 {
		goto N
	}
	y = x
O:
	W = base.B2i32(f < u) & base.B2i32(u < y)
	if W != 0 {
		goto P
	}
	X = y
Q:
	if U != 0 {
		goto R
	}
	Y = T
S:
	if V != 0 {
		goto T
	}
	Z = Y
U:
	if W != 0 {
		goto V
	}
	i = Z
W:
	aa = d + 3
	if aa != 24 {
		d = aa
		s = X
		T = i
		goto K
	}
	if i < 0 {
		ae = f
		goto X
	}
	ab = 1
	ac = f + ab
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(i+(l0+100)))) = uint8(ac)
	ad = S + ab
	if ad != 24 {
		S = ad
		goto J
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	ae = aE
X:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	z = ae + 1
	af = aF & -12
	goto t
L:
	x = w
	goto M
N:
	y = v
	goto O
P:
	X = u
	goto Q
R:
	Y = d
	goto S
T:
	Z = d + 1
	goto U
V:
	i = d + 2
	goto W
}
func Fn23589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, mw, b, mx, h, c, cn, co, my, cp, cq, d, cr, cs, fl, ct int32
	var aY, C, ab, aZ, ac, fm, fn, fo, cu, fp, fq, fr, fs, cv, ft, D int32
	var g, a0, cw, fu, a1, ad, fv, fw, fx, cx, fy, fz, cy, fA, fB, cz int32
	var fC, ae, v, fD, mz, mA, a2, fE, a3, cA, fF, a4, af, fG, fH, fI int32
	var fJ, fK, fL, cB, cC, fM, fN, fO, fP, cD, mB, fQ, cE, fR, fS, cF int32
	var p, E, ag, cG, cH, cI, fT, a5, fU, mC, fV, cJ, cK, w, fW, a6 int32
	var fX, mD, fY, mE, a7, mF, mG, fZ, f0, f1, mH, f2, f3, f4, a8, r int32
	var f5, cL, cM, f6, f7, a9, f8, f9, ba, cN, cO, ga, gb, mI, mJ, gc int32
	var gd, ge, gf, gg, cP, cQ, gh, bb, cR, gi, mK, gj, gk, gl, gm, bc int32
	var gn, gp, gq, gr, cS, f, mL, cT, gs, bd, gt, cU, be, F, ah, bf int32
	var ai, gu, gv, gw, cV, gx, gy, gz, gA, cW, gB, G, aj, bg, gC, bh int32
	var bi, gD, cX, bj, H, ak, bk, al, gE, gF, gG, cY, gH, gI, gJ, gK int32
	var cZ, gL, I, am, bl, gM, c0, k, gN, bm, an, gO, gP, gQ, c1, gR int32
	var gS, c2, gT, gU, c3, gV, ao, x, gW, mM, mN, bn, gX, bo, c4, gY int32
	var bp, ap, gZ, g0, g1, g2, g3, g4, c5, c6, g5, g6, g7, g8, c7, mO int32
	var g9, c8, ha, hb, c9, q, J, aq, da, db, dc, hc, bq, hd, mP, he int32
	var dd, de, y, hf, br, hg, mQ, hh, mR, bs, mS, mT, hi, hj, hk, mU int32
	var hl, hm, hn, bt, s, ho, df, dg, hp, hq, bu, hr, hs, bv, dh, di int32
	var ht, hu, mV, mW, hv, hw, hx, hy, hz, dj, dk, hA, bw, dl, hB, mX int32
	var hC, hD, hE, hF, bx, hG, by, hH, dm, bz, K, ar, bA, as, hI, hJ int32
	var hK, dn, hL, hM, hN, hO, do, hP, L, at, bB, hQ, bC, bD, hR, dp int32
	var bE, N, au, bF, av, hS, hT, hU, dq, hV, hW, hX, hY, dr, hZ, O int32
	var aw, bG, h0, ds, l, h1, bH, ax, h2, h3, h4, dt, h5, h6, du, h7 int32
	var h8, dv, h9, ay, z, ia, mY, mZ, bI, ib, bJ, dw, ic, bK, az, id int32
	var ie, ig, ih, ii, ij, dx, dy, ik, il, im, in, dz, m0, dA, bL, m1 int32
	var io, ip, m2, iq, ir, is, dB, it, i, bM, iu, dC, bN, P, aA, bO int32
	var aB, iv, iw, ix, dD, iy, iz, iA, iB, dE, iC, Q, aC, bP, iD, bQ int32
	var bR, iE, dF, bS, R, aD, bT, aE, iF, iG, iH, dG, iI, iJ, iK, iL int32
	var dH, iM, S, aF, bU, iN, dI, n, iO, bV, aG, iP, iQ, iR, dJ, iS int32
	var iT, dK, iU, iV, dL, iW, aH, A, iX, m3, m4, bW, iY, bX, dM, iZ int32
	var bY, aI, i0, i1, i2, i3, i4, i5, dN, dO, i6, i7, i8, i9, dP, m5 int32
	var j, ja, T, bZ, jb, dQ, b0, U, aJ, b1, aK, jc, jd, je, dR, jf int32
	var jg, jh, ji, dS, jj, V, aL, b2, jk, b3, b4, jl, dT, b5, W, aM int32
	var b6, aN, jm, jn, jo, dU, jp, jq, jr, js, dV, jt, X, aO, b7, ju int32
	var dW, o, jv, b8, aP, jw, jx, jy, dX, jz, jA, dY, jB, jC, dZ, jD int32
	var aQ, B, jE, m6, m7, b9, d0, ca, d1, jF, cb, aR, jG, jH, jI, jJ int32
	var jK, jL, d2, d3, jM, jN, jO, jP, d4, m8, cc, cd, d5, t, jQ, m9 int32
	var na, d6, ce, d7, jR, jS, aS, jT, jU, jV, jW, jX, jY, d8, d9, jZ int32
	var j0, j1, j2, ea, nb, cf, cg, j3, u, j4, nc, nd, j5, ch, eb, j6 int32
	var j7, aT, j8, j9, ka, kb, kc, kd, ec, ed, ke, kf, kg, kh, ee, ne int32
	var ef, eg, ci, ki, Y, aU, nf, eh, ei, ej, Z, ek, el, kj, em, ng int32
	var aV, nh, aW, kk, en, kl, km, aX int32
	var kn, ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw int64
	var nx, ny, nz, nA, ko, nB, kp, kq, nC, kr, ks, eo, kt, nD, ku, ep int64
	var eq, kv, er, kw, nE, kx, nF, ky, kz, es, kA, nG, kB, et, eu, kC int64
	var e, kD, ev, kE, kF, nH, ew, ex, kG, kH, kI, kJ, kK, kL, cj, kM int64
	var kN, ey, ez, kO, kP, kQ, eA, eB, kR, kS, nI, kT, kU, nJ, kV, kW int64
	var eC, kX, nK, kY, eD, eE, kZ, eF, k0, nL, k1, nM, k2, k3, eG, k4 int64
	var nN, k5, eH, eI, k6, eJ, k7, eK, k8, k9, la, lb, lc, ld, ck, le int64
	var lf, eL, eM, lg, lh, li, eN, eO, lj, lk, nO, ll, lm, nP, ln, lo int64
	var eP, lp, nQ, lq, eQ, eR, lr, eS, ls, nR, lt, nS, lu, lv, eT, lw int64
	var nT, lx, eU, eV, ly, lz, eW, lA, eX, lB, lC, lD, lE, lF, lG, cl int64
	var lH, lI, eY, eZ, lJ, lK, lL, e0, e1, lM, lN, nU, lO, lP, nV, lQ int64
	var lR, e2, lS, nW, lT, e3, e4, lU, e5, lV, nX, lW, nY, lX, lY, e6 int64
	var lZ, nZ, l3, e7, e8, l4, e9, l5, l6, l7, l8, l9, ma, cm, mb, mc int64
	var fa, fb, md, me, mf, fc, fd, mg, mh, n0, mi, mj, n1, mk, ml, fe int64
	var mm, n2, mn, ff, fg, mo, fh, mp, n3, mq, n4, mr, ms, fi, mt, n5 int64
	var mu, fj, fk, mv int64
	aa = 0
	mw = m.G0
	b = mw - 1056
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	kn = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kn
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kn
	mx = m.G0
	h = mx - 528
	m.G0 = h
	c = b + 540
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	cn = b + 8
	co = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if 19 <= co {
		goto ac
	}
	cS = aa
	f = co
ad:
	if 0 < f {
		goto ae
	}
	if f == 0 {
		goto a
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if by == 0 {
		goto a
	}
	if f < 27 {
		goto af
	}
	hH = b + 544
	dm = f
	bz = by
	K = by
ag:
	ar = K & 65535
	if ar == 0 {
		goto ah
	}
	bA = base.I32_extend16_s(K)
	if bA <= 0 {
		at = bz
		bB = K
		goto f
	}
	if ar == 1 {
		goto ai
	}
	as = b + 548
	eK = 0
	hI = 0
aj:
	hJ = as - 4
	k8 = int64(*(*uint32)(unsafe.Add(a, uint32(hJ))))
	k9 = 4195354525
	la = 268435455
	lb = k8*k9 + eK&la
	hK = 268435455
	*(*int32)(unsafe.Add(a, uint32(hJ))) = base.I32_wrap_i64(lb) & hK
	lc = int64(*(*uint32)(unsafe.Add(a, uint32(as))))
	ld = 27755575600
	ck = 28
	le = k8*ld + int64(uint64(eK)>>(uint(ck)%64)) + int64(uint64(lb)>>(uint(ck)%64))
	lf = lc*k9 + le&la
	*(*int32)(unsafe.Add(a, uint32(as))) = base.I32_wrap_i64(lf) & hK
	eL = lc*ld + int64(uint64(le)>>(uint(ck)%64)) + int64(uint64(lf)>>(uint(ck)%64))
	dn = hI + 2
	if bA&32766 != dn {
		as = as + 8
		eK = eL
		hI = dn
		goto aj
	}
	if K&1 == 0 {
		eN = eL
		goto ak
	}
	eM = eL
	hL = dn
al:
	hM = hH + hL<<2
	lg = int64(*(*uint32)(unsafe.Add(a, uint32(hM))))
	lh = lg*4195354525 + eM&268435455
	*(*int32)(unsafe.Add(a, uint32(hM))) = base.I32_wrap_i64(lh) & 268435455
	li = 28
	eN = lg*27755575600 + int64(uint64(eM)>>(uint(li)%64)) + int64(uint64(lh)>>(uint(li)%64))
ak:
	if eN == 0 {
		at = bz
		bB = K
		goto f
	}
	if 127 < uint32(ar) {
		goto g
	}
	hN = 128
	if uint32(ar) <= uint32(hN) {
		goto am
	}
	hO = ar
an:
	do = hH + bA<<2
	eO = eN
	hP = bA
ao:
	*(*int32)(unsafe.Add(a, uint32(do))) = base.I32_wrap_i64(eO) & 268435455
	L = hP + 1
	lj = int64(uint64(eO) >> 28)
	if lj == 0 {
		goto ap
	}
	if L != hO {
		do = do + 4
		eO = lj
		hP = L
		goto ao
	}
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(L)
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	my = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = aa
	cq = co
aq:
	d = cp + my
	ni = int64(*(*int8)(unsafe.Add(a, uint32(d)+18)))
	nj = int64(*(*int8)(unsafe.Add(a, uint32(d)+17)))
	nk = int64(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	nl = int64(*(*int8)(unsafe.Add(a, uint32(d)+15)))
	nm = int64(*(*int8)(unsafe.Add(a, uint32(d)+14)))
	nn = int64(*(*int8)(unsafe.Add(a, uint32(d)+13)))
	no = int64(*(*int8)(unsafe.Add(a, uint32(d)+12)))
	np = int64(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	nq = int64(*(*int8)(unsafe.Add(a, uint32(d)+10)))
	nr = int64(*(*int8)(unsafe.Add(a, uint32(d)+9)))
	ns = int64(*(*int8)(unsafe.Add(a, uint32(d)+8)))
	nt = int64(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	nu = int64(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	nv = int64(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	nw = int64(*(*int8)(unsafe.Add(a, uint32(d)+4)))
	nx = int64(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	ny = int64(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	nz = int64(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	nA = int64(*(*int8)(unsafe.Add(a, uint32(d))))
	cr = 19
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if cs == 0 {
		goto e
	}
	fl = b + 544
	ct = cr
	aY = cs
	C = cs
ar:
	ab = C & 65535
	if ab == 0 {
		goto as
	}
	aZ = base.I32_extend16_s(C)
	if aZ <= 0 {
		g = aY
		a0 = C
		goto h
	}
	if ab == 1 {
		goto at
	}
	ac = b + 548
	ko = 0
	fm = 0
au:
	fn = ac - 4
	nB = int64(*(*uint32)(unsafe.Add(a, uint32(fn))))
	kp = 1220703125
	kq = nB*kp + ko
	fo = 268435455
	*(*int32)(unsafe.Add(a, uint32(fn))) = base.I32_wrap_i64(kq) & fo
	nC = int64(*(*uint32)(unsafe.Add(a, uint32(ac))))
	kr = 28
	ks = nC*kp + int64(uint64(kq)>>(uint(kr)%64))
	*(*int32)(unsafe.Add(a, uint32(ac))) = base.I32_wrap_i64(ks) & fo
	eo = int64(uint64(ks) >> (uint(kr) % 64))
	cu = fm + 2
	if aZ&32766 != cu {
		ac = ac + 8
		ko = eo
		fm = cu
		goto au
	}
	if C&1 == 0 {
		ep = eo
		goto av
	}
	kt = eo
	fp = cu
aw:
	fq = fl + fp<<2
	nD = int64(*(*uint32)(unsafe.Add(a, uint32(fq))))
	ku = nD*1220703125 + kt
	*(*int32)(unsafe.Add(a, uint32(fq))) = base.I32_wrap_i64(ku) & 268435455
	ep = int64(uint64(ku) >> 28)
av:
	if ep == 0 {
		g = aY
		a0 = C
		goto h
	}
	if 127 < uint32(ab) {
		goto z
	}
	fr = 128
	if uint32(ab) <= uint32(fr) {
		goto ax
	}
	fs = ab
ay:
	cv = fl + aZ<<2
	eq = ep
	ft = aZ
az:
	*(*int32)(unsafe.Add(a, uint32(cv))) = base.I32_wrap_i64(eq) & 268435455
	D = ft + 1
	kv = int64(uint64(eq) >> 28)
	if kv == 0 {
		goto aA
	}
	if D != fs {
		cv = cv + 4
		eq = kv
		ft = D
		goto az
	}
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(D)
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	cS = gq
	f = gr
	goto ad
C:
	e = 10
	kD = ni + (nj+(nk+(nl+(nm+(nn+(no+(np+(nq+(nr+(ns+(nt+(nu+(nv+(nw+(nx+(ny+(nz+nA*e)*e)*e)*e)*e)*e)*e)*e)*e)*e)*e)*e)*e)*e)*e)*e)*e)*e + 2006898887795321520
	if kD != 0 {
		goto aC
	}
aD:
	gp = 19
	gq = cp + gp
	gr = cq - gp
	if 37 < uint32(cq) {
		cp = gq
		cq = gr
		goto aq
	}
	goto aB
z:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto C
aE:
	if cw <= 0 {
		goto D
	}
	fu = *(*int32)(unsafe.Add(a, uint32(cw<<2)+uint32(_consts[178])))
	switch fu {
	case 0:
		goto aF
	case 1:
		goto D
	default:
	}
	if g&65535 == 0 {
		goto e
	}
	a1 = base.I32_extend16_s(g)
	if a1 <= 0 {
		v = g
		goto i
	}
	er = base.I64_extend_i32_u(fu)
	if g&65535 == 1 {
		goto aG
	}
	ad = b + 548
	kw = 0
	fv = 0
aH:
	fw = ad - 4
	nE = int64(*(*uint32)(unsafe.Add(a, uint32(fw))))
	kx = nE*er + kw
	fx = 268435455
	*(*int32)(unsafe.Add(a, uint32(fw))) = base.I32_wrap_i64(kx) & fx
	nF = int64(*(*uint32)(unsafe.Add(a, uint32(ad))))
	ky = 28
	kz = nF*er + int64(uint64(kx)>>(uint(ky)%64))
	*(*int32)(unsafe.Add(a, uint32(ad))) = base.I32_wrap_i64(kz) & fx
	es = int64(uint64(kz) >> (uint(ky) % 64))
	cx = fv + 2
	if a1&32766 != cx {
		ad = ad + 8
		kw = es
		fv = cx
		goto aH
	}
	if g&1 == 0 {
		et = es
		goto aI
	}
	kA = es
	fy = cx
aJ:
	fz = b + 544 + fy<<2
	nG = int64(*(*uint32)(unsafe.Add(a, uint32(fz))))
	kB = nG*er + kA
	*(*int32)(unsafe.Add(a, uint32(fz))) = base.I32_wrap_i64(kB) & 268435455
	et = int64(uint64(kB) >> 28)
aI:
	if et == 0 {
		v = g
		goto i
	}
	cy = g & 65535
	if 127 < uint32(cy) {
		goto z
	}
	fA = 128
	if uint32(cy) <= uint32(fA) {
		goto aK
	}
	fB = cy
aL:
	cz = a1<<2 + c + 4
	eu = et
	fC = a1
aM:
	*(*int32)(unsafe.Add(a, uint32(cz))) = base.I32_wrap_i64(eu) & 268435455
	ae = fC + 1
	kC = int64(uint64(eu) >> 28)
	if kC == 0 {
		goto aN
	}
	if ae != fB {
		cz = cz + 4
		eu = kC
		fC = ae
		goto aM
	}
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ae)
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	goto aE
h:
	cw = ct - 13
	if 25 < ct {
		ct = cw
		aY = g
		C = a0
		goto ar
	}
	goto aO
as:
	g = aY
	a0 = 0
	goto h
at:
	kt = 0
	fp = 0
	goto aw
ax:
	fs = fr
	goto ay
aA:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(D)
	g = D
	a0 = D
	goto h
i:
	fD = base.I32_div_s(cr, int32(28))
	mz = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	mA = fD + mz
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(mA)
	a2 = base.I32_extend16_s(v)
	if 128 <= a2 {
		goto z
	}
	if a2 <= 0 {
		goto e
	}
	fE = 28
	a3 = cr - fD*fE
	cA = fE - a3
	fF = b + 544
	a4 = 0
	if v&65535 != 1 {
		goto aP
	}
	fM = a4
	fN = a4
aQ:
	fO = fF + fN<<2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = int32(int64(fP<<(uint(a3)%32))+int64(fM)) & 268435455
	cD = int32(uint32(fP) >> (uint(cA) % 32))
aR:
	if cD == 0 {
		goto e
	}
	mB = v + 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(mB)
	*(*int32)(unsafe.Add(a, uint32(fF+a2<<2))) = cD
	goto e
D:
	if g&65535 == 0 {
		goto e
	}
	v = g
	goto i
aF:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto C
aG:
	kA = 0
	fy = 0
	goto aJ
aK:
	fB = fA
	goto aL
aN:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ae)
	v = ae
	goto i
aP:
	af = b + 548
	fG = a4
	fH = a4
aS:
	fI = af - 4
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = 268435455
	*(*int32)(unsafe.Add(a, uint32(fI))) = int32(int64(fJ<<(uint(a3)%32))+int64(fG)) & fK
	fL = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = int32(int64(fL<<(uint(a3)%32))+int64(int32(uint32(fJ)>>(uint(cA)%32)))) & fK
	cB = int32(uint32(fL) >> (uint(cA) % 32))
	cC = fH + 2
	if a2&32766 != cC {
		af = af + 8
		fG = cB
		fH = cC
		goto aS
	}
	if v&1 == 0 {
		cD = cB
		goto aR
	}
	fM = cB
	fN = cC
	goto aQ
aC:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = fQ
	cE = h + 16
	ev = kD
	fR = fQ
aT:
	*(*int32)(unsafe.Add(a, uint32(cE))) = base.I32_wrap_i64(ev) & 268435455
	fS = fR + 1
	kE = int64(uint64(ev) >> 28)
	if kE != 0 {
		cE = cE + 4
		ev = kE
		fR = fS
		goto aT
	}
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(fS)
	cF = h + 12
	p = int32(*(*int16)(unsafe.Add(a, uint32(c))))
	E = int32(*(*int16)(unsafe.Add(a, uint32(c)+2)))
	ag = int32(*(*int16)(unsafe.Add(a, uint32(cF)+2)))
	if E <= ag {
		goto aU
	}
	cG = E - ag
	cH = cG + p
	if 128 < cH {
		goto E
	}
	if p <= 0 {
		goto F
	}
	if p&3 == 0 {
		goto aV
	}
	cI = 2
	fT = p & 3
	a5 = c + p<<(uint(cI)%32)
	fU = fT
aW:
	mC = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5+(E<<(uint(cI)%32)-ag<<(uint(cI)%32))))) = mC
	fV = fU - 1
	if fV != 0 {
		a5 = a5 - 4
		fU = fV
		goto aW
	}
	cJ = p - fT
aX:
	if uint32(p) < 4 {
		goto F
	}
	cK = 2
	w = cJ<<(uint(cK)%32) + c - 12
	fW = cJ + 4
aY:
	a6 = w + (E<<(uint(cK)%32) - ag<<(uint(cK)%32))
	fX = 12
	mD = *(*int32)(unsafe.Add(a, uint32(w+fX)))
	*(*int32)(unsafe.Add(a, uint32(a6+fX))) = mD
	fY = 8
	mE = *(*int32)(unsafe.Add(a, uint32(w+fY)))
	*(*int32)(unsafe.Add(a, uint32(a6+fY))) = mE
	a7 = 4
	mF = *(*int32)(unsafe.Add(a, uint32(w+a7)))
	*(*int32)(unsafe.Add(a, uint32(a6+a7))) = mF
	mG = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = mG
	fZ = fW - a7
	if a7 < fZ {
		w = w - 16
		fW = fZ
		goto aY
	}
F:
	f0 = cG << 2
	if f0 != 0 {
		goto aZ
	}
a0:
	f1 = E - cG
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(f1)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cH)
	mH = int32(*(*uint16)(unsafe.Add(a, uint32(cF)+2)))
	f2 = cH
	f3 = f1
	f4 = mH
a1:
	a8 = base.I32_extend16_s(f3)
	r = base.I32_extend16_s(f2)
	f5 = a8 + r
	cL = base.I32_extend16_s(f4)
	cM = int32(*(*int16)(unsafe.Add(a, uint32(cF))))
	f6 = cL + cM
	if f6 < f5 {
		goto a2
	}
	f7 = f6
a3:
	if 128 <= f7-a8 {
		goto E
	}
	a9 = cL - a8
	if a9 <= r {
		goto G
	}
	f8 = (a9 - r) << 2
	if f8 == 0 {
		goto G
	}
	base.MemoryFill(m, c+r<<2+4, int32(0), f8)
G:
	if cM <= 0 {
		bc = a9
		goto H
	}
	f9 = 2
	ba = cL<<(uint(f9)%32) - a8<<(uint(f9)%32) + c + 4
	cN = h + 16
	cO = a9
	ga = 0
	gb = cM
a4:
	mI = *(*int32)(unsafe.Add(a, uint32(cN)))
	if cO < r {
		goto a5
	}
	gc = 0
a6:
	gd = mI + (gc + ga)
	*(*int32)(unsafe.Add(a, uint32(ba))) = gd & 268435455
	ge = 4
	gf = ba + ge
	gg = 1
	cP = cO + gg
	cQ = int32(uint32(gd) >> 28)
	gh = gb - gg
	if gh != 0 {
		ba = gf
		cN = cN + ge
		cO = cP
		ga = cQ
		gb = gh
		goto a4
	}
	if cQ == 0 {
		bc = cP
		goto H
	}
	bb = gf
	cR = cP
	gi = cQ
a7:
	if cR < r {
		goto a8
	}
	gj = 0
a9:
	gk = gj + gi
	*(*int32)(unsafe.Add(a, uint32(bb))) = gk & 268435455
	gl = cR + 1
	gm = int32(uint32(gk) >> 28)
	if gm != 0 {
		bb = bb + 4
		cR = gl
		gi = gm
		goto a7
	}
	bc = gl
H:
	if r < bc {
		goto ba
	}
	gn = r
bb:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(gn)
	goto aD
E:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	f2 = p
	f3 = E
	f4 = ag
	goto a1
aV:
	cJ = p
	goto aX
aZ:
	base.MemoryFill(m, b+544, int32(0), f0)
	goto a0
a2:
	f7 = f5
	goto a3
a5:
	mJ = *(*int32)(unsafe.Add(a, uint32(ba)))
	gc = mJ
	goto a6
a8:
	mK = *(*int32)(unsafe.Add(a, uint32(bb)))
	gj = mK
	goto a9
ba:
	gn = bc
	goto bb
A:
	dA = int32(*(*int16)(unsafe.Add(a, uint32(c))))
	if 0 < dA {
		goto bc
	}
	if dA != 0 {
		goto I
	}
bd:
	m2 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(m2)
I:
	m.G0 = h + 528
	iq = b + 24
	lz = *(*int64)(unsafe.Add(a, uint32(l2)))
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(iq))) = ir
	if lz != 0 {
		goto be
	}
bf:
	if 0 <= l1 {
		goto bg
	}
	j = b + 24
	ja = 0
	T = ja - l1
	if T == ja {
		goto b
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if bZ == 0 {
		goto b
	}
	if T < 27 {
		goto bh
	}
	jb = b + 28
	dQ = T
	b0 = bZ
	U = bZ
bi:
	aJ = U & 65535
	if aJ == 0 {
		goto bj
	}
	b1 = base.I32_extend16_s(U)
	if b1 <= 0 {
		aL = b0
		b2 = U
		goto j
	}
	if aJ == 1 {
		goto bk
	}
	aK = b + 32
	e9 = 0
	jc = 0
bl:
	jd = aK - 4
	l5 = int64(*(*uint32)(unsafe.Add(a, uint32(jd))))
	l6 = 4195354525
	l7 = 268435455
	l8 = l5*l6 + e9&l7
	je = 268435455
	*(*int32)(unsafe.Add(a, uint32(jd))) = base.I32_wrap_i64(l8) & je
	l9 = int64(*(*uint32)(unsafe.Add(a, uint32(aK))))
	ma = 27755575600
	cm = 28
	mb = l5*ma + int64(uint64(e9)>>(uint(cm)%64)) + int64(uint64(l8)>>(uint(cm)%64))
	mc = l9*l6 + mb&l7
	*(*int32)(unsafe.Add(a, uint32(aK))) = base.I32_wrap_i64(mc) & je
	fa = l9*ma + int64(uint64(mb)>>(uint(cm)%64)) + int64(uint64(mc)>>(uint(cm)%64))
	dR = jc + 2
	if b1&32766 != dR {
		aK = aK + 8
		e9 = fa
		jc = dR
		goto bl
	}
	if U&1 == 0 {
		fc = fa
		goto bm
	}
	fb = fa
	jf = dR
bn:
	jg = jb + jf<<2
	md = int64(*(*uint32)(unsafe.Add(a, uint32(jg))))
	me = md*4195354525 + fb&268435455
	*(*int32)(unsafe.Add(a, uint32(jg))) = base.I32_wrap_i64(me) & 268435455
	mf = 28
	fc = md*27755575600 + int64(uint64(fb)>>(uint(mf)%64)) + int64(uint64(me)>>(uint(mf)%64))
bm:
	if fc == 0 {
		aL = b0
		b2 = U
		goto j
	}
	if 127 < uint32(aJ) {
		goto k
	}
	jh = 128
	if uint32(aJ) <= uint32(jh) {
		goto bo
	}
	ji = aJ
bp:
	dS = jb + b1<<2
	fd = fc
	jj = b1
bq:
	*(*int32)(unsafe.Add(a, uint32(dS))) = base.I32_wrap_i64(fd) & 268435455
	V = jj + 1
	mg = int64(uint64(fd) >> 28)
	if mg == 0 {
		goto br
	}
	if V != ji {
		dS = dS + 4
		fd = mg
		jj = V
		goto bq
	}
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(V)
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	mL = *(*int32)(unsafe.Add(a, uint32(cn)))
	kF = 0
	cT = cS
bs:
	nH = int64(*(*int8)(unsafe.Add(a, uint32(mL+cT))))
	ew = nH + kF*10 - 48
	gs = cT + 1
	if gs < cS+f {
		kF = ew
		cT = gs
		goto bs
	}
	if f == 0 {
		goto c
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if bd == 0 {
		goto c
	}
	if f < 27 {
		goto bt
	}
	gt = b + 544
	cU = f
	be = bd
	F = bd
bu:
	ah = F & 65535
	if ah == 0 {
		goto bv
	}
	bf = base.I32_extend16_s(F)
	if bf <= 0 {
		aj = be
		bg = F
		goto l
	}
	if ah == 1 {
		goto bw
	}
	ai = b + 548
	ex = 0
	gu = 0
bx:
	gv = ai - 4
	kG = int64(*(*uint32)(unsafe.Add(a, uint32(gv))))
	kH = 4195354525
	kI = 268435455
	kJ = kG*kH + ex&kI
	gw = 268435455
	*(*int32)(unsafe.Add(a, uint32(gv))) = base.I32_wrap_i64(kJ) & gw
	kK = int64(*(*uint32)(unsafe.Add(a, uint32(ai))))
	kL = 27755575600
	cj = 28
	kM = kG*kL + int64(uint64(ex)>>(uint(cj)%64)) + int64(uint64(kJ)>>(uint(cj)%64))
	kN = kK*kH + kM&kI
	*(*int32)(unsafe.Add(a, uint32(ai))) = base.I32_wrap_i64(kN) & gw
	ey = kK*kL + int64(uint64(kM)>>(uint(cj)%64)) + int64(uint64(kN)>>(uint(cj)%64))
	cV = gu + 2
	if bf&32766 != cV {
		ai = ai + 8
		ex = ey
		gu = cV
		goto bx
	}
	if F&1 == 0 {
		eA = ey
		goto by
	}
	ez = ey
	gx = cV
bz:
	gy = gt + gx<<2
	kO = int64(*(*uint32)(unsafe.Add(a, uint32(gy))))
	kP = kO*4195354525 + ez&268435455
	*(*int32)(unsafe.Add(a, uint32(gy))) = base.I32_wrap_i64(kP) & 268435455
	kQ = 28
	eA = kO*27755575600 + int64(uint64(ez)>>(uint(kQ)%64)) + int64(uint64(kP)>>(uint(kQ)%64))
by:
	if eA == 0 {
		aj = be
		bg = F
		goto l
	}
	if 127 < uint32(ah) {
		goto m
	}
	gz = 128
	if uint32(ah) <= uint32(gz) {
		goto bA
	}
	gA = ah
bB:
	cW = gt + bf<<2
	eB = eA
	gB = bf
bC:
	*(*int32)(unsafe.Add(a, uint32(cW))) = base.I32_wrap_i64(eB) & 268435455
	G = gB + 1
	kR = int64(uint64(eB) >> 28)
	if kR == 0 {
		goto bD
	}
	if G != gA {
		cW = cW + 4
		eB = kR
		gB = G
		goto bC
	}
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(G)
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if ew == 0 {
		goto A
	}
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g9
	c8 = h + 16
	eJ = ew
	ha = g9
bE:
	*(*int32)(unsafe.Add(a, uint32(c8))) = base.I32_wrap_i64(eJ) & 268435455
	hb = ha + 1
	k7 = int64(uint64(eJ) >> 28)
	if k7 != 0 {
		c8 = c8 + 4
		eJ = k7
		ha = hb
		goto bE
	}
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(hb)
	c9 = h + 12
	q = int32(*(*int16)(unsafe.Add(a, uint32(c))))
	J = int32(*(*int16)(unsafe.Add(a, uint32(c)+2)))
	aq = int32(*(*int16)(unsafe.Add(a, uint32(c9)+2)))
	if J <= aq {
		goto bF
	}
	da = J - aq
	db = da + q
	if 128 < db {
		goto K
	}
	if q <= 0 {
		goto L
	}
	if q&3 == 0 {
		goto bG
	}
	dc = 2
	hc = q & 3
	bq = c + q<<(uint(dc)%32)
	hd = hc
bH:
	mP = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq+(J<<(uint(dc)%32)-aq<<(uint(dc)%32))))) = mP
	he = hd - 1
	if he != 0 {
		bq = bq - 4
		hd = he
		goto bH
	}
	dd = q - hc
bI:
	if uint32(q) < 4 {
		goto L
	}
	de = 2
	y = dd<<(uint(de)%32) + c - 12
	hf = dd + 4
bJ:
	br = y + (J<<(uint(de)%32) - aq<<(uint(de)%32))
	hg = 12
	mQ = *(*int32)(unsafe.Add(a, uint32(y+hg)))
	*(*int32)(unsafe.Add(a, uint32(br+hg))) = mQ
	hh = 8
	mR = *(*int32)(unsafe.Add(a, uint32(y+hh)))
	*(*int32)(unsafe.Add(a, uint32(br+hh))) = mR
	bs = 4
	mS = *(*int32)(unsafe.Add(a, uint32(y+bs)))
	*(*int32)(unsafe.Add(a, uint32(br+bs))) = mS
	mT = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(br))) = mT
	hi = hf - bs
	if bs < hi {
		y = y - 16
		hf = hi
		goto bJ
	}
L:
	hj = da << 2
	if hj != 0 {
		goto bK
	}
bL:
	hk = J - da
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(hk)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(db)
	mU = int32(*(*uint16)(unsafe.Add(a, uint32(c9)+2)))
	hl = db
	hm = hk
	hn = mU
bM:
	bt = base.I32_extend16_s(hm)
	s = base.I32_extend16_s(hl)
	ho = bt + s
	df = base.I32_extend16_s(hn)
	dg = int32(*(*int16)(unsafe.Add(a, uint32(c9))))
	hp = df + dg
	if hp < ho {
		goto bN
	}
	hq = hp
bO:
	if 128 <= hq-bt {
		goto K
	}
	bu = df - bt
	if bu <= s {
		goto M
	}
	hr = (bu - s) << 2
	if hr == 0 {
		goto M
	}
	base.MemoryFill(m, c+s<<2+4, int32(0), hr)
M:
	if dg <= 0 {
		bx = bu
		goto N
	}
	hs = 2
	bv = df<<(uint(hs)%32) - bt<<(uint(hs)%32) + c + 4
	dh = h + 16
	di = bu
	ht = 0
	hu = dg
bP:
	mV = *(*int32)(unsafe.Add(a, uint32(dh)))
	if di < s {
		goto bQ
	}
	hv = 0
bR:
	hw = mV + (hv + ht)
	*(*int32)(unsafe.Add(a, uint32(bv))) = hw & 268435455
	hx = 4
	hy = bv + hx
	hz = 1
	dj = di + hz
	dk = int32(uint32(hw) >> 28)
	hA = hu - hz
	if hA != 0 {
		bv = hy
		dh = dh + hx
		di = dj
		ht = dk
		hu = hA
		goto bP
	}
	if dk == 0 {
		bx = dj
		goto N
	}
	bw = hy
	dl = dj
	hB = dk
bS:
	if dl < s {
		goto bT
	}
	hC = 0
bU:
	hD = hC + hB
	*(*int32)(unsafe.Add(a, uint32(bw))) = hD & 268435455
	hE = dl + 1
	hF = int32(uint32(hD) >> 28)
	if hF != 0 {
		bw = bw + 4
		dl = hE
		hB = hF
		goto bS
	}
	bx = hE
N:
	if s < bx {
		goto bV
	}
	hG = s
bW:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(hG)
	goto A
m:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto J
O:
	if 13 <= bh {
		goto bX
	}
	c0 = bh
	k = bi
bY:
	if c0 <= 0 {
		goto P
	}
	gN = *(*int32)(unsafe.Add(a, uint32(c0<<2)+uint32(_consts[178])))
	switch gN {
	case 0:
		goto bZ
	case 1:
		goto P
	default:
	}
	if k&65535 == 0 {
		goto c
	}
	bm = base.I32_extend16_s(k)
	if bm <= 0 {
		x = k
		goto n
	}
	eF = base.I64_extend_i32_u(gN)
	if k&65535 == 1 {
		goto b0
	}
	an = b + 548
	k0 = 0
	gO = 0
b1:
	gP = an - 4
	nL = int64(*(*uint32)(unsafe.Add(a, uint32(gP))))
	k1 = nL*eF + k0
	gQ = 268435455
	*(*int32)(unsafe.Add(a, uint32(gP))) = base.I32_wrap_i64(k1) & gQ
	nM = int64(*(*uint32)(unsafe.Add(a, uint32(an))))
	k2 = 28
	k3 = nM*eF + int64(uint64(k1)>>(uint(k2)%64))
	*(*int32)(unsafe.Add(a, uint32(an))) = base.I32_wrap_i64(k3) & gQ
	eG = int64(uint64(k3) >> (uint(k2) % 64))
	c1 = gO + 2
	if bm&32766 != c1 {
		an = an + 8
		k0 = eG
		gO = c1
		goto b1
	}
	if k&1 == 0 {
		eH = eG
		goto b2
	}
	k4 = eG
	gR = c1
b3:
	gS = b + 544 + gR<<2
	nN = int64(*(*uint32)(unsafe.Add(a, uint32(gS))))
	k5 = nN*eF + k4
	*(*int32)(unsafe.Add(a, uint32(gS))) = base.I32_wrap_i64(k5) & 268435455
	eH = int64(uint64(k5) >> 28)
b2:
	if eH == 0 {
		x = k
		goto n
	}
	c2 = k & 65535
	if 127 < uint32(c2) {
		goto m
	}
	gT = 128
	if uint32(c2) <= uint32(gT) {
		goto b4
	}
	gU = c2
b5:
	c3 = bm<<2 + c + 4
	eI = eH
	gV = bm
b6:
	*(*int32)(unsafe.Add(a, uint32(c3))) = base.I32_wrap_i64(eI) & 268435455
	ao = gV + 1
	k6 = int64(uint64(eI) >> 28)
	if k6 == 0 {
		goto b7
	}
	if ao != gU {
		c3 = c3 + 4
		eI = k6
		gV = ao
		goto b6
	}
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ao)
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	bh = f
	bi = bd
	goto O
b8:
	bh = gC
	bi = aj
	goto O
l:
	gC = cU - 27
	if 53 < cU {
		cU = gC
		be = aj
		F = bg
		goto bu
	}
	goto b8
bv:
	aj = be
	bg = 0
	goto l
bw:
	ez = 0
	gx = 0
	goto bz
bA:
	gA = gz
	goto bB
bD:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(G)
	aj = G
	bg = G
	goto l
bX:
	gD = b + 544
	cX = bh
	bj = bi
	H = bi
b9:
	ak = H & 65535
	if ak == 0 {
		goto ca
	}
	bk = base.I32_extend16_s(H)
	if bk <= 0 {
		am = bj
		bl = H
		goto o
	}
	if ak == 1 {
		goto cb
	}
	al = b + 548
	kS = 0
	gE = 0
cc:
	gF = al - 4
	nI = int64(*(*uint32)(unsafe.Add(a, uint32(gF))))
	kT = 1220703125
	kU = nI*kT + kS
	gG = 268435455
	*(*int32)(unsafe.Add(a, uint32(gF))) = base.I32_wrap_i64(kU) & gG
	nJ = int64(*(*uint32)(unsafe.Add(a, uint32(al))))
	kV = 28
	kW = nJ*kT + int64(uint64(kU)>>(uint(kV)%64))
	*(*int32)(unsafe.Add(a, uint32(al))) = base.I32_wrap_i64(kW) & gG
	eC = int64(uint64(kW) >> (uint(kV) % 64))
	cY = gE + 2
	if bk&32766 != cY {
		al = al + 8
		kS = eC
		gE = cY
		goto cc
	}
	if H&1 == 0 {
		eD = eC
		goto cd
	}
	kX = eC
	gH = cY
ce:
	gI = gD + gH<<2
	nK = int64(*(*uint32)(unsafe.Add(a, uint32(gI))))
	kY = nK*1220703125 + kX
	*(*int32)(unsafe.Add(a, uint32(gI))) = base.I32_wrap_i64(kY) & 268435455
	eD = int64(uint64(kY) >> 28)
cd:
	if eD == 0 {
		am = bj
		bl = H
		goto o
	}
	if 127 < uint32(ak) {
		goto m
	}
	gJ = 128
	if uint32(ak) <= uint32(gJ) {
		goto cf
	}
	gK = ak
cg:
	cZ = gD + bk<<2
	eE = eD
	gL = bk
ch:
	*(*int32)(unsafe.Add(a, uint32(cZ))) = base.I32_wrap_i64(eE) & 268435455
	I = gL + 1
	kZ = int64(uint64(eE) >> 28)
	if kZ == 0 {
		goto ci
	}
	if I != gK {
		cZ = cZ + 4
		eE = kZ
		gL = I
		goto ch
	}
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(I)
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	c0 = gM
	k = am
	goto bY
o:
	gM = cX - 13
	if 25 < cX {
		cX = gM
		bj = am
		H = bl
		goto b9
	}
	goto cj
ca:
	am = bj
	bl = 0
	goto o
cb:
	kX = 0
	gH = 0
	goto ce
cf:
	gK = gJ
	goto cg
ci:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(I)
	am = I
	bl = I
	goto o
n:
	gW = base.I32_div_s(f, int32(28))
	mM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	mN = gW + mM
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(mN)
	bn = base.I32_extend16_s(x)
	if 128 <= bn {
		goto m
	}
	if bn <= 0 {
		goto c
	}
	gX = 28
	bo = f - gW*gX
	c4 = gX - bo
	gY = b + 544
	bp = 0
	if x&65535 != 1 {
		goto ck
	}
	g5 = bp
	g6 = bp
cl:
	g7 = gY + g6<<2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = int32(int64(g8<<(uint(bo)%32))+int64(g5)) & 268435455
	c7 = int32(uint32(g8) >> (uint(c4) % 32))
cm:
	if c7 == 0 {
		goto c
	}
	mO = x + 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(mO)
	*(*int32)(unsafe.Add(a, uint32(gY+bn<<2))) = c7
	goto c
P:
	if k&65535 == 0 {
		goto c
	}
	x = k
	goto n
bZ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto J
b0:
	k4 = 0
	gR = 0
	goto b3
b4:
	gU = gT
	goto b5
b7:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ao)
	x = ao
	goto n
ck:
	ap = b + 548
	gZ = bp
	g0 = bp
cn:
	g1 = ap - 4
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = 268435455
	*(*int32)(unsafe.Add(a, uint32(g1))) = int32(int64(g2<<(uint(bo)%32))+int64(gZ)) & g3
	g4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = int32(int64(g4<<(uint(bo)%32))+int64(int32(uint32(g2)>>(uint(c4)%32)))) & g3
	c5 = int32(uint32(g4) >> (uint(c4) % 32))
	c6 = g0 + 2
	if bn&32766 != c6 {
		ap = ap + 8
		gZ = c5
		g0 = c6
		goto cn
	}
	if x&1 == 0 {
		c7 = c5
		goto cm
	}
	g5 = c5
	g6 = c6
	goto cl
K:
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	hl = q
	hm = J
	hn = aq
	goto bM
bG:
	dd = q
	goto bI
bK:
	base.MemoryFill(m, b+544, int32(0), hj)
	goto bL
bN:
	hq = ho
	goto bO
bQ:
	mW = *(*int32)(unsafe.Add(a, uint32(bv)))
	hv = mW
	goto bR
bT:
	mX = *(*int32)(unsafe.Add(a, uint32(bw)))
	hC = mX
	goto bU
bV:
	hG = bx
	goto bW
Q:
	goto A
g:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto Q
R:
	if 13 <= bC {
		goto co
	}
	ds = bC
	l = bD
cp:
	if ds <= 0 {
		goto S
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(ds<<2)+uint32(_consts[178])))
	switch h1 {
	case 0:
		goto cq
	case 1:
		goto S
	default:
	}
	if l&65535 == 0 {
		goto a
	}
	bH = base.I32_extend16_s(l)
	if bH <= 0 {
		z = l
		goto p
	}
	eS = base.I64_extend_i32_u(h1)
	if l&65535 == 1 {
		goto cr
	}
	ax = b + 548
	ls = 0
	h2 = 0
cs:
	h3 = ax - 4
	nR = int64(*(*uint32)(unsafe.Add(a, uint32(h3))))
	lt = nR*eS + ls
	h4 = 268435455
	*(*int32)(unsafe.Add(a, uint32(h3))) = base.I32_wrap_i64(lt) & h4
	nS = int64(*(*uint32)(unsafe.Add(a, uint32(ax))))
	lu = 28
	lv = nS*eS + int64(uint64(lt)>>(uint(lu)%64))
	*(*int32)(unsafe.Add(a, uint32(ax))) = base.I32_wrap_i64(lv) & h4
	eT = int64(uint64(lv) >> (uint(lu) % 64))
	dt = h2 + 2
	if bH&32766 != dt {
		ax = ax + 8
		ls = eT
		h2 = dt
		goto cs
	}
	if l&1 == 0 {
		eU = eT
		goto ct
	}
	lw = eT
	h5 = dt
cu:
	h6 = b + 544 + h5<<2
	nT = int64(*(*uint32)(unsafe.Add(a, uint32(h6))))
	lx = nT*eS + lw
	*(*int32)(unsafe.Add(a, uint32(h6))) = base.I32_wrap_i64(lx) & 268435455
	eU = int64(uint64(lx) >> 28)
ct:
	if eU == 0 {
		z = l
		goto p
	}
	du = l & 65535
	if 127 < uint32(du) {
		goto g
	}
	h7 = 128
	if uint32(du) <= uint32(h7) {
		goto cv
	}
	h8 = du
cw:
	dv = bH<<2 + c + 4
	eV = eU
	h9 = bH
cx:
	*(*int32)(unsafe.Add(a, uint32(dv))) = base.I32_wrap_i64(eV) & 268435455
	ay = h9 + 1
	ly = int64(uint64(eV) >> 28)
	if ly == 0 {
		goto cy
	}
	if ay != h8 {
		dv = dv + 4
		eV = ly
		h9 = ay
		goto cx
	}
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ay)
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bC = f
	bD = by
	goto R
cz:
	bC = hQ
	bD = at
	goto R
f:
	hQ = dm - 27
	if 53 < dm {
		dm = hQ
		bz = at
		K = bB
		goto ag
	}
	goto cz
ah:
	at = bz
	bB = 0
	goto f
ai:
	eM = 0
	hL = 0
	goto al
am:
	hO = hN
	goto an
ap:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(L)
	at = L
	bB = L
	goto f
co:
	hR = b + 544
	dp = bC
	bE = bD
	N = bD
cA:
	au = N & 65535
	if au == 0 {
		goto cB
	}
	bF = base.I32_extend16_s(N)
	if bF <= 0 {
		aw = bE
		bG = N
		goto q
	}
	if au == 1 {
		goto cC
	}
	av = b + 548
	lk = 0
	hS = 0
cD:
	hT = av - 4
	nO = int64(*(*uint32)(unsafe.Add(a, uint32(hT))))
	ll = 1220703125
	lm = nO*ll + lk
	hU = 268435455
	*(*int32)(unsafe.Add(a, uint32(hT))) = base.I32_wrap_i64(lm) & hU
	nP = int64(*(*uint32)(unsafe.Add(a, uint32(av))))
	ln = 28
	lo = nP*ll + int64(uint64(lm)>>(uint(ln)%64))
	*(*int32)(unsafe.Add(a, uint32(av))) = base.I32_wrap_i64(lo) & hU
	eP = int64(uint64(lo) >> (uint(ln) % 64))
	dq = hS + 2
	if bF&32766 != dq {
		av = av + 8
		lk = eP
		hS = dq
		goto cD
	}
	if N&1 == 0 {
		eQ = eP
		goto cE
	}
	lp = eP
	hV = dq
cF:
	hW = hR + hV<<2
	nQ = int64(*(*uint32)(unsafe.Add(a, uint32(hW))))
	lq = nQ*1220703125 + lp
	*(*int32)(unsafe.Add(a, uint32(hW))) = base.I32_wrap_i64(lq) & 268435455
	eQ = int64(uint64(lq) >> 28)
cE:
	if eQ == 0 {
		aw = bE
		bG = N
		goto q
	}
	if 127 < uint32(au) {
		goto g
	}
	hX = 128
	if uint32(au) <= uint32(hX) {
		goto cG
	}
	hY = au
cH:
	dr = hR + bF<<2
	eR = eQ
	hZ = bF
cI:
	*(*int32)(unsafe.Add(a, uint32(dr))) = base.I32_wrap_i64(eR) & 268435455
	O = hZ + 1
	lr = int64(uint64(eR) >> 28)
	if lr == 0 {
		goto cJ
	}
	if O != hY {
		dr = dr + 4
		eR = lr
		hZ = O
		goto cI
	}
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(O)
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	ds = h0
	l = aw
	goto cp
q:
	h0 = dp - 13
	if 25 < dp {
		dp = h0
		bE = aw
		N = bG
		goto cA
	}
	goto cK
cB:
	aw = bE
	bG = 0
	goto q
cC:
	lp = 0
	hV = 0
	goto cF
cG:
	hY = hX
	goto cH
cJ:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(O)
	aw = O
	bG = O
	goto q
p:
	ia = base.I32_div_s(f, int32(28))
	mY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	mZ = ia + mY
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(mZ)
	bI = base.I32_extend16_s(z)
	if 128 <= bI {
		goto g
	}
	if bI <= 0 {
		goto a
	}
	ib = 28
	bJ = f - ia*ib
	dw = ib - bJ
	ic = b + 544
	bK = 0
	if z&65535 != 1 {
		goto cL
	}
	ik = bK
	il = bK
cM:
	im = ic + il<<2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(im))) = int32(int64(in<<(uint(bJ)%32))+int64(ik)) & 268435455
	dz = int32(uint32(in) >> (uint(dw) % 32))
cN:
	if dz == 0 {
		goto a
	}
	m0 = z + 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(m0)
	*(*int32)(unsafe.Add(a, uint32(ic+bI<<2))) = dz
	goto a
S:
	if l&65535 == 0 {
		goto a
	}
	z = l
	goto p
cq:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto Q
cr:
	lw = 0
	h5 = 0
	goto cu
cv:
	h8 = h7
	goto cw
cy:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ay)
	z = ay
	goto p
cL:
	az = b + 548
	id = bK
	ie = bK
cO:
	ig = az - 4
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = 268435455
	*(*int32)(unsafe.Add(a, uint32(ig))) = int32(int64(ih<<(uint(bJ)%32))+int64(id)) & ii
	ij = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = int32(int64(ij<<(uint(bJ)%32))+int64(int32(uint32(ih)>>(uint(dw)%32)))) & ii
	dx = int32(uint32(ij) >> (uint(dw) % 32))
	dy = ie + 2
	if bI&32766 != dy {
		az = az + 8
		id = dx
		ie = dy
		goto cO
	}
	if z&1 == 0 {
		dz = dx
		goto cN
	}
	ik = dx
	il = dy
	goto cM
bc:
	bL = dA
cP:
	m1 = *(*int32)(unsafe.Add(a, uint32(c+bL&65535<<2)))
	if m1 != 0 {
		goto I
	}
	io = 1
	ip = bL - io
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ip)
	if io < base.I32_extend16_s(bL) {
		bL = ip
		goto cP
	}
	goto bd
be:
	eW = lz
	is = ir
	dB = b + 28
cQ:
	*(*int32)(unsafe.Add(a, uint32(dB))) = base.I32_wrap_i64(eW) & 268435455
	it = is + 1
	lA = int64(uint64(eW) >> 28)
	if lA != 0 {
		eW = lA
		is = it
		dB = dB + 4
		goto cQ
	}
	*(*uint16)(unsafe.Add(a, uint32(iq))) = uint16(it)
	goto bf
T:
	cc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 0 < cc {
		goto cR
	}
	cf = b + 540
	cg = 0
	j3 = cg - cc
	u = int32(*(*int16)(unsafe.Add(a, uint32(cf))))
	if u == cg {
		goto r
	}
	j4 = base.I32_div_s(j3, int32(28))
	nc = int32(*(*uint16)(unsafe.Add(a, uint32(cf)+2)))
	nd = j4 + nc
	*(*uint16)(unsafe.Add(a, uint32(cf)+2)) = uint16(nd)
	if 128 <= u {
		goto cS
	}
	if u <= 0 {
		goto r
	}
	j5 = 28
	ch = j3 - j4*j5
	eb = j5 - ch
	j6 = b + 544
	j7 = 0
	if u != 1 {
		goto cT
	}
	ke = j7
	kf = cg
cU:
	kg = j6 + kf<<2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = int32(int64(kh<<(uint(ch)%32))+int64(ke)) & 268435455
	ee = int32(uint32(kh) >> (uint(eb) % 32))
cV:
	if ee == 0 {
		goto r
	}
	ne = u + 1
	*(*uint16)(unsafe.Add(a, uint32(cf))) = uint16(ne)
	*(*int32)(unsafe.Add(a, uint32(j6+u<<2))) = ee
r:
	ef = b + 540
	eg = b + 24
	ci = int32(*(*int16)(unsafe.Add(a, uint32(ef)+2)))
	ki = int32(*(*int16)(unsafe.Add(a, uint32(ef))))
	Y = ci + ki
	aU = int32(*(*int16)(unsafe.Add(a, uint32(eg)+2)))
	nf = int32(*(*int16)(unsafe.Add(a, uint32(eg))))
	eh = aU + nf
	if Y < eh {
		goto cW
	}
	if eh < Y {
		goto cX
	}
	if aU < ci {
		goto cY
	}
	ei = ci
cZ:
	if Y <= ei {
		goto c0
	}
	ej = 2
	Z = Y
	ek = eg + (Y<<(uint(ej)%32) - aU<<(uint(ej)%32))
	el = ef + ki<<(uint(ej)%32)
	kj = 0
c1:
	em = 0
	if Z <= ci {
		aV = em
		goto U
	}
	if Y < Z {
		aV = 0
		goto U
	}
	ng = *(*int32)(unsafe.Add(a, uint32(el)))
	aV = ng
U:
	if Z <= aU {
		aW = em
		goto V
	}
	if eh < Z {
		aW = em
		goto V
	}
	nh = *(*int32)(unsafe.Add(a, uint32(ek)))
	aW = nh
V:
	if uint32(aW) < uint32(aV) {
		goto c2
	}
	kk = kj
c3:
	if uint32(aV) < uint32(aW) {
		goto c4
	}
	en = kk
c5:
	if aV != aW {
		goto c6
	}
	kl = 4
	km = Z - 1
	if ei < km {
		Z = km
		ek = ek - kl
		el = el - kl
		kj = en
		goto c1
	}
	aX = 0
s:
	m.G0 = b + 1056
	return aX
bg:
	i = b + 540
	if l1 == 0 {
		goto d
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if bM == 0 {
		goto d
	}
	if l1 < 27 {
		goto c7
	}
	iu = b + 544
	dC = l1
	bN = bM
	P = bM
c8:
	aA = P & 65535
	if aA == 0 {
		goto c9
	}
	bO = base.I32_extend16_s(P)
	if bO <= 0 {
		aC = bN
		bP = P
		goto t
	}
	if aA == 1 {
		goto da
	}
	aB = b + 548
	eX = 0
	iv = 0
db:
	iw = aB - 4
	lB = int64(*(*uint32)(unsafe.Add(a, uint32(iw))))
	lC = 4195354525
	lD = 268435455
	lE = lB*lC + eX&lD
	ix = 268435455
	*(*int32)(unsafe.Add(a, uint32(iw))) = base.I32_wrap_i64(lE) & ix
	lF = int64(*(*uint32)(unsafe.Add(a, uint32(aB))))
	lG = 27755575600
	cl = 28
	lH = lB*lG + int64(uint64(eX)>>(uint(cl)%64)) + int64(uint64(lE)>>(uint(cl)%64))
	lI = lF*lC + lH&lD
	*(*int32)(unsafe.Add(a, uint32(aB))) = base.I32_wrap_i64(lI) & ix
	eY = lF*lG + int64(uint64(lH)>>(uint(cl)%64)) + int64(uint64(lI)>>(uint(cl)%64))
	dD = iv + 2
	if bO&32766 != dD {
		aB = aB + 8
		eX = eY
		iv = dD
		goto db
	}
	if P&1 == 0 {
		e0 = eY
		goto dc
	}
	eZ = eY
	iy = dD
dd:
	iz = iu + iy<<2
	lJ = int64(*(*uint32)(unsafe.Add(a, uint32(iz))))
	lK = lJ*4195354525 + eZ&268435455
	*(*int32)(unsafe.Add(a, uint32(iz))) = base.I32_wrap_i64(lK) & 268435455
	lL = 28
	e0 = lJ*27755575600 + int64(uint64(eZ)>>(uint(lL)%64)) + int64(uint64(lK)>>(uint(lL)%64))
dc:
	if e0 == 0 {
		aC = bN
		bP = P
		goto t
	}
	if 127 < uint32(aA) {
		goto u
	}
	iA = 128
	if uint32(aA) <= uint32(iA) {
		goto de
	}
	iB = aA
df:
	dE = iu + bO<<2
	e1 = e0
	iC = bO
dg:
	*(*int32)(unsafe.Add(a, uint32(dE))) = base.I32_wrap_i64(e1) & 268435455
	Q = iC + 1
	lM = int64(uint64(e1) >> 28)
	if lM == 0 {
		goto dh
	}
	if Q != iB {
		dE = dE + 4
		e1 = lM
		iC = Q
		goto dg
	}
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(Q)
	base.Wasm_trap_unreachable()
	for {
	}
W:
	goto T
u:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto W
X:
	if 13 <= bQ {
		goto di
	}
	dI = bQ
	n = bR
dj:
	if dI <= 0 {
		goto Y
	}
	iO = *(*int32)(unsafe.Add(a, uint32(dI<<2)+uint32(_consts[178])))
	switch iO {
	case 0:
		goto dk
	case 1:
		goto Y
	default:
	}
	if n&65535 == 0 {
		goto d
	}
	bV = base.I32_extend16_s(n)
	if bV <= 0 {
		A = n
		goto v
	}
	e5 = base.I64_extend_i32_u(iO)
	if n&65535 == 1 {
		goto dl
	}
	aG = b + 548
	lV = 0
	iP = 0
dm:
	iQ = aG - 4
	nX = int64(*(*uint32)(unsafe.Add(a, uint32(iQ))))
	lW = nX*e5 + lV
	iR = 268435455
	*(*int32)(unsafe.Add(a, uint32(iQ))) = base.I32_wrap_i64(lW) & iR
	nY = int64(*(*uint32)(unsafe.Add(a, uint32(aG))))
	lX = 28
	lY = nY*e5 + int64(uint64(lW)>>(uint(lX)%64))
	*(*int32)(unsafe.Add(a, uint32(aG))) = base.I32_wrap_i64(lY) & iR
	e6 = int64(uint64(lY) >> (uint(lX) % 64))
	dJ = iP + 2
	if bV&32766 != dJ {
		aG = aG + 8
		lV = e6
		iP = dJ
		goto dm
	}
	if n&1 == 0 {
		e7 = e6
		goto dn
	}
	lZ = e6
	iS = dJ
do:
	iT = b + 544 + iS<<2
	nZ = int64(*(*uint32)(unsafe.Add(a, uint32(iT))))
	l3 = nZ*e5 + lZ
	*(*int32)(unsafe.Add(a, uint32(iT))) = base.I32_wrap_i64(l3) & 268435455
	e7 = int64(uint64(l3) >> 28)
dn:
	if e7 == 0 {
		A = n
		goto v
	}
	dK = n & 65535
	if 127 < uint32(dK) {
		goto u
	}
	iU = 128
	if uint32(dK) <= uint32(iU) {
		goto dp
	}
	iV = dK
dq:
	dL = bV<<2 + i + 4
	e8 = e7
	iW = bV
dr:
	*(*int32)(unsafe.Add(a, uint32(dL))) = base.I32_wrap_i64(e8) & 268435455
	aH = iW + 1
	l4 = int64(uint64(e8) >> 28)
	if l4 == 0 {
		goto ds
	}
	if aH != iV {
		dL = dL + 4
		e8 = l4
		iW = aH
		goto dr
	}
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aH)
	base.Wasm_trap_unreachable()
	for {
	}
c7:
	bQ = l1
	bR = bM
	goto X
dt:
	bQ = iD
	bR = aC
	goto X
t:
	iD = dC - 27
	if 53 < dC {
		dC = iD
		bN = aC
		P = bP
		goto c8
	}
	goto dt
c9:
	aC = bN
	bP = 0
	goto t
da:
	eZ = 0
	iy = 0
	goto dd
de:
	iB = iA
	goto df
dh:
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(Q)
	aC = Q
	bP = Q
	goto t
di:
	iE = b + 544
	dF = bQ
	bS = bR
	R = bR
du:
	aD = R & 65535
	if aD == 0 {
		goto dv
	}
	bT = base.I32_extend16_s(R)
	if bT <= 0 {
		aF = bS
		bU = R
		goto w
	}
	if aD == 1 {
		goto dw
	}
	aE = b + 548
	lN = 0
	iF = 0
dx:
	iG = aE - 4
	nU = int64(*(*uint32)(unsafe.Add(a, uint32(iG))))
	lO = 1220703125
	lP = nU*lO + lN
	iH = 268435455
	*(*int32)(unsafe.Add(a, uint32(iG))) = base.I32_wrap_i64(lP) & iH
	nV = int64(*(*uint32)(unsafe.Add(a, uint32(aE))))
	lQ = 28
	lR = nV*lO + int64(uint64(lP)>>(uint(lQ)%64))
	*(*int32)(unsafe.Add(a, uint32(aE))) = base.I32_wrap_i64(lR) & iH
	e2 = int64(uint64(lR) >> (uint(lQ) % 64))
	dG = iF + 2
	if bT&32766 != dG {
		aE = aE + 8
		lN = e2
		iF = dG
		goto dx
	}
	if R&1 == 0 {
		e3 = e2
		goto dy
	}
	lS = e2
	iI = dG
dz:
	iJ = iE + iI<<2
	nW = int64(*(*uint32)(unsafe.Add(a, uint32(iJ))))
	lT = nW*1220703125 + lS
	*(*int32)(unsafe.Add(a, uint32(iJ))) = base.I32_wrap_i64(lT) & 268435455
	e3 = int64(uint64(lT) >> 28)
dy:
	if e3 == 0 {
		aF = bS
		bU = R
		goto w
	}
	if 127 < uint32(aD) {
		goto u
	}
	iK = 128
	if uint32(aD) <= uint32(iK) {
		goto dA
	}
	iL = aD
dB:
	dH = iE + bT<<2
	e4 = e3
	iM = bT
dC:
	*(*int32)(unsafe.Add(a, uint32(dH))) = base.I32_wrap_i64(e4) & 268435455
	S = iM + 1
	lU = int64(uint64(e4) >> 28)
	if lU == 0 {
		goto dD
	}
	if S != iL {
		dH = dH + 4
		e4 = lU
		iM = S
		goto dC
	}
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(S)
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	dI = iN
	n = aF
	goto dj
w:
	iN = dF - 13
	if 25 < dF {
		dF = iN
		bS = aF
		R = bU
		goto du
	}
	goto dE
dv:
	aF = bS
	bU = 0
	goto w
dw:
	lS = 0
	iI = 0
	goto dz
dA:
	iL = iK
	goto dB
dD:
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(S)
	aF = S
	bU = S
	goto w
v:
	iX = base.I32_div_s(l1, int32(28))
	m3 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	m4 = iX + m3
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(m4)
	bW = base.I32_extend16_s(A)
	if 128 <= bW {
		goto u
	}
	if bW <= 0 {
		goto d
	}
	iY = 28
	bX = l1 - iX*iY
	dM = iY - bX
	iZ = b + 544
	bY = 0
	if A&65535 != 1 {
		goto dF
	}
	i6 = bY
	i7 = bY
dG:
	i8 = iZ + i7<<2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = int32(int64(i9<<(uint(bX)%32))+int64(i6)) & 268435455
	dP = int32(uint32(i9) >> (uint(dM) % 32))
dH:
	if dP == 0 {
		goto d
	}
	m5 = A + 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(m5)
	*(*int32)(unsafe.Add(a, uint32(iZ+bW<<2))) = dP
	goto d
Y:
	if n&65535 == 0 {
		goto d
	}
	A = n
	goto v
dk:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto W
dl:
	lZ = 0
	iS = 0
	goto do
dp:
	iV = iU
	goto dq
ds:
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aH)
	A = aH
	goto v
dF:
	aI = b + 548
	i0 = bY
	i1 = bY
dI:
	i2 = aI - 4
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = 268435455
	*(*int32)(unsafe.Add(a, uint32(i2))) = int32(int64(i3<<(uint(bX)%32))+int64(i0)) & i4
	i5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = int32(int64(i5<<(uint(bX)%32))+int64(int32(uint32(i3)>>(uint(dM)%32)))) & i4
	dN = int32(uint32(i5) >> (uint(dM) % 32))
	dO = i1 + 2
	if bW&32766 != dO {
		aI = aI + 8
		i0 = dN
		i1 = dO
		goto dI
	}
	if A&1 == 0 {
		dP = dN
		goto dH
	}
	i6 = dN
	i7 = dO
	goto dG
Z:
	goto T
k:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto Z
aa:
	if 13 <= b3 {
		goto dJ
	}
	dW = b3
	o = b4
dK:
	if dW <= 0 {
		goto ab
	}
	jv = *(*int32)(unsafe.Add(a, uint32(dW<<2)+uint32(_consts[178])))
	switch jv {
	case 0:
		goto dL
	case 1:
		goto ab
	default:
	}
	if o&65535 == 0 {
		goto b
	}
	b8 = base.I32_extend16_s(o)
	if b8 <= 0 {
		B = o
		goto x
	}
	fh = base.I64_extend_i32_u(jv)
	if o&65535 == 1 {
		goto dM
	}
	aP = b + 32
	mp = 0
	jw = 0
dN:
	jx = aP - 4
	n3 = int64(*(*uint32)(unsafe.Add(a, uint32(jx))))
	mq = n3*fh + mp
	jy = 268435455
	*(*int32)(unsafe.Add(a, uint32(jx))) = base.I32_wrap_i64(mq) & jy
	n4 = int64(*(*uint32)(unsafe.Add(a, uint32(aP))))
	mr = 28
	ms = n4*fh + int64(uint64(mq)>>(uint(mr)%64))
	*(*int32)(unsafe.Add(a, uint32(aP))) = base.I32_wrap_i64(ms) & jy
	fi = int64(uint64(ms) >> (uint(mr) % 64))
	dX = jw + 2
	if b8&32766 != dX {
		aP = aP + 8
		mp = fi
		jw = dX
		goto dN
	}
	if o&1 == 0 {
		fj = fi
		goto dO
	}
	mt = fi
	jz = dX
dP:
	jA = b + 28 + jz<<2
	n5 = int64(*(*uint32)(unsafe.Add(a, uint32(jA))))
	mu = n5*fh + mt
	*(*int32)(unsafe.Add(a, uint32(jA))) = base.I32_wrap_i64(mu) & 268435455
	fj = int64(uint64(mu) >> 28)
dO:
	if fj == 0 {
		B = o
		goto x
	}
	dY = o & 65535
	if 127 < uint32(dY) {
		goto k
	}
	jB = 128
	if uint32(dY) <= uint32(jB) {
		goto dQ
	}
	jC = dY
dR:
	dZ = b8<<2 + j + 4
	fk = fj
	jD = b8
dS:
	*(*int32)(unsafe.Add(a, uint32(dZ))) = base.I32_wrap_i64(fk) & 268435455
	aQ = jD + 1
	mv = int64(uint64(fk) >> 28)
	if mv == 0 {
		goto dT
	}
	if aQ != jC {
		dZ = dZ + 4
		fk = mv
		jD = aQ
		goto dS
	}
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aQ)
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	b3 = T
	b4 = bZ
	goto aa
dU:
	b3 = jk
	b4 = aL
	goto aa
j:
	jk = dQ - 27
	if 53 < dQ {
		dQ = jk
		b0 = aL
		U = b2
		goto bi
	}
	goto dU
bj:
	aL = b0
	b2 = 0
	goto j
bk:
	fb = 0
	jf = 0
	goto bn
bo:
	ji = jh
	goto bp
br:
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(V)
	aL = V
	b2 = V
	goto j
dJ:
	jl = b + 28
	dT = b3
	b5 = b4
	W = b4
dV:
	aM = W & 65535
	if aM == 0 {
		goto dW
	}
	b6 = base.I32_extend16_s(W)
	if b6 <= 0 {
		aO = b5
		b7 = W
		goto y
	}
	if aM == 1 {
		goto dX
	}
	aN = b + 32
	mh = 0
	jm = 0
dY:
	jn = aN - 4
	n0 = int64(*(*uint32)(unsafe.Add(a, uint32(jn))))
	mi = 1220703125
	mj = n0*mi + mh
	jo = 268435455
	*(*int32)(unsafe.Add(a, uint32(jn))) = base.I32_wrap_i64(mj) & jo
	n1 = int64(*(*uint32)(unsafe.Add(a, uint32(aN))))
	mk = 28
	ml = n1*mi + int64(uint64(mj)>>(uint(mk)%64))
	*(*int32)(unsafe.Add(a, uint32(aN))) = base.I32_wrap_i64(ml) & jo
	fe = int64(uint64(ml) >> (uint(mk) % 64))
	dU = jm + 2
	if b6&32766 != dU {
		aN = aN + 8
		mh = fe
		jm = dU
		goto dY
	}
	if W&1 == 0 {
		ff = fe
		goto dZ
	}
	mm = fe
	jp = dU
d0:
	jq = jl + jp<<2
	n2 = int64(*(*uint32)(unsafe.Add(a, uint32(jq))))
	mn = n2*1220703125 + mm
	*(*int32)(unsafe.Add(a, uint32(jq))) = base.I32_wrap_i64(mn) & 268435455
	ff = int64(uint64(mn) >> 28)
dZ:
	if ff == 0 {
		aO = b5
		b7 = W
		goto y
	}
	if 127 < uint32(aM) {
		goto k
	}
	jr = 128
	if uint32(aM) <= uint32(jr) {
		goto d1
	}
	js = aM
d2:
	dV = jl + b6<<2
	fg = ff
	jt = b6
d3:
	*(*int32)(unsafe.Add(a, uint32(dV))) = base.I32_wrap_i64(fg) & 268435455
	X = jt + 1
	mo = int64(uint64(fg) >> 28)
	if mo == 0 {
		goto d4
	}
	if X != js {
		dV = dV + 4
		fg = mo
		jt = X
		goto d3
	}
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(X)
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	dW = ju
	o = aO
	goto dK
y:
	ju = dT - 13
	if 25 < dT {
		dT = ju
		b5 = aO
		W = b7
		goto dV
	}
	goto d5
dW:
	aO = b5
	b7 = 0
	goto y
dX:
	mm = 0
	jp = 0
	goto d0
d1:
	js = jr
	goto d2
d4:
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(X)
	aO = X
	b7 = X
	goto y
x:
	jE = base.I32_div_s(T, int32(28))
	m6 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	m7 = jE + m6
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(m7)
	b9 = base.I32_extend16_s(B)
	if 128 <= b9 {
		goto k
	}
	if b9 <= 0 {
		goto b
	}
	d0 = 28
	ca = T - jE*d0
	d1 = d0 - ca
	jF = b + d0
	cb = 0
	if B&65535 != 1 {
		goto d6
	}
	jM = cb
	jN = cb
d7:
	jO = jF + jN<<2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = int32(int64(jP<<(uint(ca)%32))+int64(jM)) & 268435455
	d4 = int32(uint32(jP) >> (uint(d1) % 32))
d8:
	if d4 == 0 {
		goto b
	}
	m8 = B + 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(m8)
	*(*int32)(unsafe.Add(a, uint32(jF+b9<<2))) = d4
	goto b
ab:
	if o&65535 == 0 {
		goto b
	}
	B = o
	goto x
dL:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto Z
dM:
	mt = 0
	jz = 0
	goto dP
dQ:
	jC = jB
	goto dR
dT:
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aQ)
	B = aQ
	goto x
d6:
	aR = b + 32
	jG = cb
	jH = cb
d9:
	jI = aR - 4
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = 268435455
	*(*int32)(unsafe.Add(a, uint32(jI))) = int32(int64(jJ<<(uint(ca)%32))+int64(jG)) & jK
	jL = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = int32(int64(jL<<(uint(ca)%32))+int64(int32(uint32(jJ)>>(uint(d1)%32)))) & jK
	d2 = int32(uint32(jL) >> (uint(d1) % 32))
	d3 = jH + 2
	if b9&32766 != d3 {
		aR = aR + 8
		jG = d2
		jH = d3
		goto d9
	}
	if B&1 == 0 {
		d4 = d2
		goto d8
	}
	jM = d2
	jN = d3
	goto d7
cR:
	cd = b + 24
	d5 = 0
	t = int32(*(*int16)(unsafe.Add(a, uint32(cd))))
	if t == d5 {
		goto B
	}
	jQ = base.I32_div_s(cc, int32(28))
	m9 = int32(*(*uint16)(unsafe.Add(a, uint32(cd)+2)))
	na = jQ + m9
	*(*uint16)(unsafe.Add(a, uint32(cd)+2)) = uint16(na)
	if 128 <= t {
		goto ea
	}
	if t <= 0 {
		goto B
	}
	d6 = 28
	ce = cc - jQ*d6
	d7 = d6 - ce
	jR = b + d6
	jS = 0
	if t != 1 {
		goto eb
	}
	jZ = jS
	j0 = d5
ec:
	j1 = jR + j0<<2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = int32(int64(j2<<(uint(ce)%32))+int64(jZ)) & 268435455
	ea = int32(uint32(j2) >> (uint(d7) % 32))
ed:
	if ea == 0 {
		goto B
	}
	nb = t + 1
	*(*uint16)(unsafe.Add(a, uint32(cd))) = uint16(nb)
	*(*int32)(unsafe.Add(a, uint32(jR+t<<2))) = ea
B:
	goto r
ea:
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	aS = b + 32
	jT = jS
	jU = d5
ee:
	jV = aS - 4
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = 268435455
	*(*int32)(unsafe.Add(a, uint32(jV))) = int32(int64(jW<<(uint(ce)%32))+int64(jT)) & jX
	jY = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = int32(int64(jY<<(uint(ce)%32))+int64(int32(uint32(jW)>>(uint(d7)%32)))) & jX
	d8 = int32(uint32(jY) >> (uint(d7) % 32))
	d9 = jU + 2
	if t&32766 != d9 {
		aS = aS + 8
		jT = d8
		jU = d9
		goto ee
	}
	if t&1 == 0 {
		ea = d8
		goto ed
	}
	jZ = d8
	j0 = d9
	goto ec
cS:
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	aT = b + 548
	j8 = j7
	j9 = cg
ef:
	ka = aT - 4
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = 268435455
	*(*int32)(unsafe.Add(a, uint32(ka))) = int32(int64(kb<<(uint(ch)%32))+int64(j8)) & kc
	kd = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = int32(int64(kd<<(uint(ch)%32))+int64(int32(uint32(kb)>>(uint(eb)%32)))) & kc
	ec = int32(uint32(kd) >> (uint(eb) % 32))
	ed = j9 + 2
	if u&32766 != ed {
		aT = aT + 8
		j8 = ec
		j9 = ed
		goto ef
	}
	if u&1 == 0 {
		ee = ec
		goto cV
	}
	ke = ec
	kf = ed
	goto cU
cW:
	aX = -1
	goto s
cX:
	aX = 1
	goto s
cY:
	ei = aU
	goto cZ
c0:
	aX = 0
	goto s
c6:
	aX = en
	goto s
c2:
	kk = 1
	goto c3
c4:
	en = -1
	goto c5
}
func Fn24352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, aw, c, ax, ay, H, k, az, aA, aB, h, I, y, J, aC, f int32
	var l, n, o, d, K, p, L, aD, N, O, P, q, z, A, Q, r int32
	var s, R, aE, S, aF, T, aG, B, U, C, V, W, t, u, X, i int32
	var D, Y, Z, v, aa, ab, ac, ad, b, e, ae, aH, af, aI, ag, aJ int32
	var ah, aK, ai, aL, aj, aM, ak, aN, al, g, am, w, an, ao, aO, E int32
	var F, aP, ap, aQ, aR, aS, x, aq, ar, G, as, at, au, av, aT, aU int32
	var aV, aW int32
	_ = aV
	j = 0
	aw = m.G0
	c = aw - 288
	m.G0 = c
	ax = *(*int32)(unsafe.Add(a, uint32(l4)))
	if j < ax {
		goto c
	}
	switch l3 {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
h:
	k = Fn27087(m, c+268, l4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn24252(m, l1, l2, l3, 0, k, l4)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aB {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if h == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)+16))
	J = 2
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(y+h<<(uint(J)%32)-J))))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aC << 16
	if h <= 0 {
		goto j
	}
	f = j
	l = -1
	n = j
k:
	o = *(*int32)(unsafe.Add(a, uint32(y+n<<2)))
	d = int32(uint32(o) >> 24)
	if d <= f {
		C = f
		goto e
	}
	K = (d - f) & 3
	if K != 0 {
		goto l
	}
	q = f
m:
	if 4294967292 < uint32(f-d) {
		C = d
		goto e
	}
	z = c
	A = o
	Q = d
n:
	r = q + z
	s = q + A
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(s)
	R = 3
	aE = s + R
	*(*uint8)(unsafe.Add(a, uint32(r+R))) = uint8(aE)
	S = 2
	aF = s + S
	*(*uint8)(unsafe.Add(a, uint32(r+S))) = uint8(aF)
	T = 1
	aG = s + T
	*(*uint8)(unsafe.Add(a, uint32(r+T))) = uint8(aG)
	B = 4
	U = Q - B
	if q != U {
		z = z + B
		A = A + B
		Q = U
		goto n
	}
	C = d
e:
	if o&16711680 != 0 {
		goto o
	}
	t = C
	u = l
p:
	X = n + 1
	if X != h {
		f = t
		l = u
		n = X
		goto k
	}
	if 255 < uint32(t) {
		g = u
		goto f
	}
	i = t
	D = u
q:
	Y = (0 - i) & 7
	if Y != 0 {
		goto r
	}
	ad = i
s:
	if uint32(i^255) < 7 {
		g = D
		goto f
	}
	b = ad
t:
	e = b + c
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(b)
	ae = 7
	aH = b + ae
	*(*uint8)(unsafe.Add(a, uint32(e+ae))) = uint8(aH)
	af = 6
	aI = b + af
	*(*uint8)(unsafe.Add(a, uint32(e+af))) = uint8(aI)
	ag = 5
	aJ = b + ag
	*(*uint8)(unsafe.Add(a, uint32(e+ag))) = uint8(aJ)
	ah = 4
	aK = b + ah
	*(*uint8)(unsafe.Add(a, uint32(e+ah))) = uint8(aK)
	ai = 3
	aL = b + ai
	*(*uint8)(unsafe.Add(a, uint32(e+ai))) = uint8(aL)
	aj = 2
	aM = b + aj
	*(*uint8)(unsafe.Add(a, uint32(e+aj))) = uint8(aM)
	ak = 1
	aN = b + ak
	*(*uint8)(unsafe.Add(a, uint32(e+ak))) = uint8(aN)
	al = b + 8
	if al != 256 {
		b = al
		goto t
	}
	g = D
f:
	am = 0
	if am <= g {
		goto u
	}
	w = am
v:
	an = w + l3
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if an <= ao {
		goto w
	}
	E = (an + 3) & -4
	F = Fn25472(m, E<<2+256)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if F == 0 {
		goto x
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aQ != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = F
	x = F
	aq = E
A:
	ar = 2
	base.MemoryCopy(m, x+aq<<(uint(ar)%32), c, int32(256))
	G = l3 << (uint(ar) % 32)
	if G != 0 {
		goto B
	}
C:
	as = x + G
	at = w << 2
	if at != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = as
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aT + aU<<2
b:
	aV = Fn27089(m, k)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
c:
	m.G0 = c + 288
	return
d:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = H
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto c
g:
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ay != 103 {
		goto h
	}
	goto d
a:
	return
i:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = I
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto b
j:
	i = j
	D = -1
	goto q
l:
	p = f
	L = K
F:
	aD = p + o
	*(*uint8)(unsafe.Add(a, uint32(p+c))) = uint8(aD)
	N = 1
	O = p + N
	P = L - N
	if P != 0 {
		p = O
		L = P
		goto F
	}
	q = O
	goto m
o:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(c+d))) = uint8(V)
	if l < V {
		goto G
	}
	W = l
H:
	t = d + 1
	u = W
	goto p
G:
	W = n
	goto H
r:
	Z = Y
	v = i
I:
	*(*uint8)(unsafe.Add(a, uint32(v+c))) = uint8(v)
	aa = 1
	ab = v + aa
	ac = Z - aa
	if ac != 0 {
		Z = ac
		v = ab
		goto I
	}
	ad = ab
	goto s
u:
	w = h - g
	goto v
w:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	x = aO
	aq = ao
	goto A
x:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ap
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto b
y:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn25474(m, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto z
B:
	base.MemoryCopy(m, x, l2, G)
	goto C
D:
	au = 0
	if au < g {
		goto J
	}
	av = au
K:
	base.MemoryCopy(m, as, y+av<<2, at)
	goto E
J:
	av = g
	goto K
}
func Fn24522(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var ad, bh, bi, ae, aA, bj, bk, bl, z, aB, bm, aC, bn, af, A, ag int32
	var B, C, i, j, D, aD, aE, E, aF, d, ah, ai, k, aj, bo, bp int32
	var bq, w, aG, br, aH, bs, ak, F, al, G, H, l, n, I, aI, aJ int32
	var J, aK, e, K, aL, am, an, bt, bu, bv, x, aM, bw, aN, bx, ao int32
	var L, ap, N, O, o, p, P, aO, aP, Q, aQ, f, aR, by, R, bz int32
	var u, aq, aS, bA, bB, bC, b, aT, bD, bE, bF, c, ar, S, as, T int32
	var U, bG, q, bH, r, V, aU, aV, W, aW, g, bI, bJ, bK, bL, aX int32
	var bM, at, X, au, Y, Z, bN, s, bO, t, aa, aY, aZ, ab, a0, h int32
	var bP, bQ, bR, bS, a1, bT, a2, a3, a4, a5, v, a6, av, bU, bV, bW int32
	var aw, y, a7, ax, bX, bY, bZ, ay, ac, a8, az, b0, b1 int32
	var a9, ba, bb, bc, bd, be, bf, bg, b2, b3 float64
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = ad
	*(*int32)(unsafe.Add(a, uint32(l6))) = ad
	bh = *(*int32)(unsafe.Add(a, uint32(l7)))
	if ad < bh {
		goto i
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if bi == 0 {
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if ae == 0 {
		ac = l0 + 68
		goto g
	}
	aA = 0
	bj = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if bj <= aA {
		z = aA
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+0)))
	z = bl
p:
	a9 = *(*float64)(unsafe.Add(a, uint32(z)))
	if l2 != 0 {
		goto q
	}
	ba = a9
r:
	if base.F64_gt(ba, l1) != 0 {
		ac = l0 + 68
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	k = ai - 1
	aj = 0
	if k < aj {
		w = aj
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if bo <= k {
		w = aj
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+k<<2)))
	w = bq
j:
	bb = *(*float64)(unsafe.Add(a, uint32(w)))
	if l2 != 0 {
		goto s
	}
	bc = bb
t:
	if base.F64_lt(bc, l1) == 0 {
		goto u
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if by != 0 {
		goto v
	}
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	av = 0
	if k < av {
		aw = av
		goto k
	}
	bU = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if bU <= k {
		aw = av
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+k<<2)))
	aw = bW
k:
	ac = aw + 12
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if a8 == 0 {
		goto i
	}
	az = a8
x:
	b0 = *(*int32)(unsafe.Add(a, uint32(az)+68))
	*(*int32)(unsafe.Add(a, uint32(l5))) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(az)+72))
	*(*int32)(unsafe.Add(a, uint32(l6))) = b1
i:
	return
o:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 27
	return
q:
	aB = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(aB)+68))
	aC = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(aC)+68))
	af = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	A = 0
	ag = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	B = base.B2i32(af == A) & base.B2i32(ag != A)
	C = base.B2i32(ag == A) & base.B2i32(af != A)
	i = ag + bn
	j = af + bm
	if j <= i {
		goto y
	}
	E = l4 & 3
	if C&base.B2i32(E == 1) != 0 {
		goto z
	}
	if B&base.B2i32(E == 3) != 0 {
		goto A
	}
	if base.B2i32(E == 1)&B != 0 {
		d = j
		goto a
	}
	if base.B2i32(E == 3)&C != 0 {
		d = j
		goto a
	}
	if l4&12 == 4 {
		goto B
	}
	aF = i
C:
	d = aF
a:
	ba = base.F64_add(a9, base.F64_convert_i32_s(d))
	goto r
y:
	D = l3 & 3
	if base.B2i32(D == 1)&C != 0 {
		d = j
		goto a
	}
	if base.B2i32(D == 3)&B != 0 {
		d = j
		goto a
	}
	if B&base.B2i32(D == 1) != 0 {
		goto D
	}
	if C&base.B2i32(D == 3) != 0 {
		goto E
	}
	aD = 12
	if l3&aD == aD {
		goto F
	}
	aE = i
G:
	d = aE
	goto a
D:
	d = i
	goto a
E:
	d = i
	goto a
F:
	aE = j
	goto G
z:
	d = i
	goto a
A:
	d = i
	goto a
B:
	aF = j
	goto C
h:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ax = 0
	if y < ax {
		ay = ax
		goto l
	}
	bX = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if bX <= y {
		ay = ax
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+y<<2)))
	ay = bZ
l:
	ac = ay + 12
	goto g
H:
	y = K - 1
	goto h
s:
	aG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	br = *(*int32)(unsafe.Add(a, uint32(aG)+68))
	aH = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(aH)+68))
	ak = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	F = 0
	al = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	G = base.B2i32(ak == F) & base.B2i32(al != F)
	H = base.B2i32(al == F) & base.B2i32(ak != F)
	l = al + bs
	n = ak + br
	if n <= l {
		goto I
	}
	J = l4 & 3
	if H&base.B2i32(J == 1) != 0 {
		goto J
	}
	if G&base.B2i32(J == 3) != 0 {
		goto K
	}
	if base.B2i32(J == 1)&G != 0 {
		e = n
		goto b
	}
	if base.B2i32(J == 3)&H != 0 {
		e = n
		goto b
	}
	if l4&12 == 4 {
		goto L
	}
	aK = l
M:
	e = aK
b:
	bc = base.F64_add(bb, base.F64_convert_i32_s(e))
	goto t
I:
	I = l3 & 3
	if base.B2i32(I == 1)&H != 0 {
		e = n
		goto b
	}
	if base.B2i32(I == 3)&G != 0 {
		e = n
		goto b
	}
	if G&base.B2i32(I == 1) != 0 {
		goto N
	}
	if H&base.B2i32(I == 3) != 0 {
		goto O
	}
	aI = 12
	if l3&aI == aI {
		goto P
	}
	aJ = l
Q:
	e = aJ
	goto b
N:
	e = l
	goto b
O:
	e = l
	goto b
P:
	aJ = n
	goto Q
J:
	e = l
	goto b
K:
	e = l
	goto b
L:
	aK = n
	goto M
u:
	if ai <= 0 {
		y = k
		goto h
	}
	K = ai
R:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	am = K - 1
	an = 0
	if am < an {
		x = an
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if bt <= am {
		x = an
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+am<<2)))
	x = bv
m:
	bd = *(*float64)(unsafe.Add(a, uint32(x)))
	if l2 != 0 {
		goto S
	}
	be = bd
T:
	if base.F64_le(be, l1) != 0 {
		goto H
	}
	aR = K - 1
	if 0 < aR {
		K = aR
		goto R
	}
	y = -1
	goto h
S:
	aM = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(aM)+68))
	aN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(aN)+68))
	ao = *(*int32)(unsafe.Add(a, uint32(aM)+72))
	L = 0
	ap = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	N = base.B2i32(ao == L) & base.B2i32(ap != L)
	O = base.B2i32(ap == L) & base.B2i32(ao != L)
	o = ap + bx
	p = ao + bw
	if p <= o {
		goto U
	}
	Q = l4 & 3
	if O&base.B2i32(Q == 1) != 0 {
		goto V
	}
	if N&base.B2i32(Q == 3) != 0 {
		goto W
	}
	if base.B2i32(Q == 1)&N != 0 {
		f = p
		goto c
	}
	if base.B2i32(Q == 3)&O != 0 {
		f = p
		goto c
	}
	if l4&12 == 4 {
		goto X
	}
	aQ = o
Y:
	f = aQ
c:
	be = base.F64_add(bd, base.F64_convert_i32_s(f))
	goto T
U:
	P = l3 & 3
	if base.B2i32(P == 1)&O != 0 {
		f = p
		goto c
	}
	if base.B2i32(P == 3)&N != 0 {
		f = p
		goto c
	}
	if N&base.B2i32(P == 1) != 0 {
		goto Z
	}
	if O&base.B2i32(P == 3) != 0 {
		goto aa
	}
	aO = 12
	if l3&aO == aO {
		goto ab
	}
	aP = o
ac:
	f = aP
	goto c
Z:
	f = o
	goto c
aa:
	f = o
	goto c
ab:
	aP = p
	goto ac
V:
	f = o
	goto c
W:
	f = o
	goto c
X:
	aQ = p
	goto Y
v:
	R = 0
	bz = m.G0
	u = bz - 16
	m.G0 = u
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if aq == R {
		v = R
		goto f
	}
	aS = 0
	bA = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if bA <= aS {
		b = aS
		goto ad
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+0)))
	b = bC
ad:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bD = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if bD <= 1 {
		c = 0
		goto ae
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	c = bF
ae:
	if b == 0 {
		v = R
		goto f
	}
	if c == 0 {
		v = R
		goto f
	}
	if l2 != 0 {
		goto af
	}
	bf = l1
ag:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bK = *(*int32)(unsafe.Add(a, uint32(b)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+40))
	aX = m.T0[bL].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, b, bf, bI, bJ, 1, u+8)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto n
	}
	if l2 != 0 {
		goto ah
	}
	bg = l1
ai:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+40))
	a1 = m.T0[bS].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, c, bg, bP, bQ, 1, u)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto n
	}
	if a1 != 0 {
		goto aj
	}
	a2 = 0
ak:
	if a2 == 0 {
		goto al
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(u)+8))
	b3 = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.F64_gt(b2, b3) != 0 {
		goto am
	}
	a5 = c
an:
	v = a5
f:
	m.G0 = u + 16
	if v != 0 {
		az = v
		goto x
	}
	goto w
af:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+72))
	S = 0
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = base.B2i32(ar == S) & base.B2i32(as != S)
	U = base.B2i32(as == S) & base.B2i32(ar != S)
	bG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	q = bG + as
	bH = *(*int32)(unsafe.Add(a, uint32(c)+68))
	r = bH + ar
	if r <= q {
		goto ao
	}
	W = l4 & 3
	if U&base.B2i32(W == 1) != 0 {
		goto ap
	}
	if T&base.B2i32(W == 3) != 0 {
		goto aq
	}
	if base.B2i32(W == 1)&T != 0 {
		g = r
		goto d
	}
	if base.B2i32(W == 3)&U != 0 {
		g = r
		goto d
	}
	if l4&12 == 4 {
		goto ar
	}
	aW = q
as:
	g = aW
d:
	bf = base.F64_sub(l1, base.F64_convert_i32_s(g))
	goto ag
ao:
	V = l3 & 3
	if base.B2i32(V == 1)&U != 0 {
		g = r
		goto d
	}
	if base.B2i32(V == 3)&T != 0 {
		g = r
		goto d
	}
	if T&base.B2i32(V == 1) != 0 {
		goto at
	}
	if U&base.B2i32(V == 3) != 0 {
		goto au
	}
	aU = 12
	if l3&aU == aU {
		goto av
	}
	aV = q
aw:
	g = aV
	goto d
at:
	g = q
	goto d
au:
	g = q
	goto d
av:
	aV = r
	goto aw
ap:
	g = q
	goto d
aq:
	g = q
	goto d
ar:
	aW = r
	goto as
n:
	return
ah:
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	X = 0
	au = *(*int32)(unsafe.Add(a, uint32(c)+72))
	Y = base.B2i32(at == X) & base.B2i32(au != X)
	Z = base.B2i32(au == X) & base.B2i32(at != X)
	bN = *(*int32)(unsafe.Add(a, uint32(c)+68))
	s = bN + au
	bO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	t = bO + at
	if t <= s {
		goto ax
	}
	ab = l4 & 3
	if Z&base.B2i32(ab == 1) != 0 {
		goto ay
	}
	if Y&base.B2i32(ab == 3) != 0 {
		goto az
	}
	if base.B2i32(ab == 1)&Y != 0 {
		h = t
		goto e
	}
	if base.B2i32(ab == 3)&Z != 0 {
		h = t
		goto e
	}
	if l4&12 == 4 {
		goto aA
	}
	a0 = s
aB:
	h = a0
e:
	bg = base.F64_sub(l1, base.F64_convert_i32_s(h))
	goto ai
ax:
	aa = l3 & 3
	if base.B2i32(aa == 1)&Z != 0 {
		h = t
		goto e
	}
	if base.B2i32(aa == 3)&Y != 0 {
		h = t
		goto e
	}
	if Y&base.B2i32(aa == 1) != 0 {
		goto aC
	}
	if Z&base.B2i32(aa == 3) != 0 {
		goto aD
	}
	aY = 12
	if l3&aY == aY {
		goto aE
	}
	aZ = s
aF:
	h = aZ
	goto e
aC:
	h = s
	goto e
aD:
	h = s
	goto e
aE:
	aZ = t
	goto aF
ay:
	h = s
	goto e
az:
	h = s
	goto e
aA:
	a0 = t
	goto aB
aj:
	a2 = aX
	goto ak
al:
	if a1 != 0 {
		goto aG
	}
	a3 = 0
aH:
	if aX != 0 {
		goto aI
	}
	a4 = a3
aJ:
	v = a4
	goto f
aG:
	a3 = c
	goto aH
aI:
	a4 = b
	goto aJ
am:
	a5 = b
	goto an
}
func Fn24800(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, E, b, F, G, H, c, d, I, e, g, J, K, L, h, N int32
	var O, P, i, Q, R, S, r, T, U, s, V, W, X, Y, j, Z int32
	var aa, ab, ac, t, ad, ae, u, af, ag, v, ah, ai, w, aj, ak, k int32
	var al, am, an, x, ao, ap, l, aq, ar, as, y, at, au, n, av, aw int32
	var ax, z, ay, az, o, aA, aB, aC, A, aD, aE, p, aF, aG, aH, B int32
	var aI, aJ, q, aK, aL, aM, aN, C, aO, aP, aQ, aR int32
	var f, aS, aT, aU, aV, aW int64
	_, _, _, _, _, _, _, _, _, _, _ = G, ad, af, ah, aj, ao, at, ay, aD, aI, aO
	D = m.G0
	m.G0 = D - 32
	E = m.G0
	if E < 0 {
		goto c
	}
	b = Fn23266(m, l0, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23940764
	G = Fn25592(m, b+76)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = 0
	c = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+748)) = uint16(c)
	d = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+684)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+616)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+512)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+448)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+384)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+256)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+192)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+128)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = f
	I = m.G0
	e = I - 16
	m.G0 = e
	if b != l1 {
		goto d
	}
e:
	m.G0 = e + 16
	aR = m.G0
	m.G0 = aR + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if g != 0 {
		goto f
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if h != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)+836))
	if i != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = 0
	r = 76
	Fn25597(m, b+r, l1+r)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	s = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+16))
	X = m.T0[W].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	j = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if j != 0 {
		goto l
	}
m:
	t = 124
	ad = Fn26720(m, b+t, l1+t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	u = 680
	af = Fn26720(m, b+u, l1+u)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	v = 744
	ah = Fn26720(m, b+v, l1+v)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	w = 188
	aj = Fn26720(m, b+w, l1+w)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if k != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = 0
	x = 252
	ao = Fn26720(m, b+x, l1+x)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+812))
	if l != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = 0
	y = 316
	at = Fn26720(m, b+y, l1+y)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+816))
	if n != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = 0
	z = 380
	ay = Fn26720(m, b+z, l1+z)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+820))
	if o != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = 0
	A = 444
	aD = Fn26720(m, b+A, l1+A)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if p != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = 0
	B = 508
	aI = Fn26720(m, b+B, l1+B)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+828))
	if q != 0 {
		goto x
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = 0
	Fn24797(m, b, e+12)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	C = 612
	aO = Fn26720(m, b+C, l1+C)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+604))
	*(*int64)(unsafe.Add(a, uint32(b)+604)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+596))
	*(*int64)(unsafe.Add(a, uint32(b)+596)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+588))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+580))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+572))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = aW
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+676))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = aQ
	goto e
f:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	m.T0[K].(func(*base.Module, int32))(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto g
h:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	m.T0[O].(func(*base.Module, int32))(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto i
j:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	m.T0[R].(func(*base.Module, int32))(m, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto k
l:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	goto m
n:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	m.T0[am].(func(*base.Module, int32))(m, k)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto o
p:
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	m.T0[ar].(func(*base.Module, int32))(m, l)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto q
r:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	m.T0[aw].(func(*base.Module, int32))(m, n)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto s
t:
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	m.T0[aB].(func(*base.Module, int32))(m, o)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto u
v:
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	m.T0[aG].(func(*base.Module, int32))(m, p)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto w
x:
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	m.T0[aL].(func(*base.Module, int32))(m, q)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, W, b, X, Y, Z, H, aa, d, ab, ac, i, I, e, ad, ae int32
	var af, ag, ah, ai, J, aj, ak, al, j, am, an, ao, ap, f, r, k int32
	var s, K, aq, ar, as, t, g, L, at, au, av, aw, ax, u, N, v int32
	var l, w, ay, O, x, n, az, aA, aB, o, P, aC, y, z, aD, aE int32
	var aF, A, aG, Q, aH, B, R, C, p, D, S, aI, q, T, aJ, aK int32
	var aL, aM, aN, E, U, F, V, G, aO, h int32
	var aP, aQ int64
	c = 0
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c < W {
		h = c
		goto b
	}
	b = l0 + 24
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(b+X<<2)))
	if Y-15 < l1 {
		goto g
	}
h:
	if l1 < 16 {
		f = c
		r = c
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn25872(m, aa, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(b+ac<<2)))
	if base.B2i32(i < l1)&base.B2i32(d-15 <= i) != 0 {
		k = i
		goto c
	}
	if 15 <= d {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(b+ao<<2)))
	if ap <= l1+15 {
		k = i
		goto c
	}
	f = c
	r = 0
e:
	*(*uint16)(unsafe.Add(a, uint32(l0)+536)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	k = f
c:
	if k < l1 {
		goto f
	}
	n = 1
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(b+az<<2)))
	if aA <= l1 {
		h = n
		goto b
	}
j:
	Fn25889(m, l0, l2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = b + o<<2
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	if l1 < aC {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	y = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y
	if y < l1 {
		goto k
	}
	q = o
	T = y
l:
	if T <= l1 {
		h = n
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aJ {
		h = n
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aK == q {
		goto m
	}
	E = (q - 1) & 127
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = E
	U = *(*int32)(unsafe.Add(a, uint32(b+E<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = U
	F = E
	V = U
n:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(G)+288)) = uint8(base.B2i32(F == q))
	*(*int32)(unsafe.Add(a, uint32(G)+232)) = V
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(l0+F<<1+536))))
	*(*int32)(unsafe.Add(a, uint32(G)+236)) = aO
	h = n
b:
	return h
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(b+Z<<2)))
	if l1 < H+15 {
		k = H
		goto c
	}
	goto h
a:
	return 0
i:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+232)) = d
	e = Fn25871(m, I)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if e != -1 {
		goto o
	}
p:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = Fn26984(m, ak+112)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	j = base.I32_wrap_i64(aQ)
d:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+236))
	f = j
	r = an
	goto e
o:
	if d+4 < e {
		j = e
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn26986(m, ae+112, base.I64_extend_i32_s(e))
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = Fn26987(m, ag+112)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if aP != base.I64_extend_i32_u(d) {
		j = e
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = Fn25871(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if J != -1 {
		j = J
		goto d
	}
	goto p
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = b + s<<2
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	if l1 <= aq {
		goto q
	}
	ar = Fn25887(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	t = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	if t <= l1 {
		goto r
	}
	g = s
	L = t
s:
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	if at <= 0 {
		goto t
	}
	O = g
	x = L
u:
	if l1 < x {
		g = O
		L = x
		goto s
	}
	return 1
r:
	return 1
t:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if au == g {
		goto v
	}
	u = (g - 1) & 127
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u
	N = *(*int32)(unsafe.Add(a, uint32(b+u<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = N
	v = N
	l = u
w:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(w)+288)) = uint8(base.B2i32(g == l))
	*(*int32)(unsafe.Add(a, uint32(w)+232)) = v
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(l0+536+l<<1))))
	*(*int32)(unsafe.Add(a, uint32(w)+236)) = ay
	O = l
	x = v
	goto u
v:
	Fn25889(m, l0, l2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = aw
	l = ax
	goto w
k:
	z = o
x:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aD == z {
		goto y
	}
	B = (z + 1) & 127
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(b+B<<2)))
	*(*int32)(unsafe.Add(a, uint32(R)+232)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = C
	p = B
	D = C
	S = R
z:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l0+536+p<<1))))
	*(*int32)(unsafe.Add(a, uint32(S)+236)) = aI
	if D < l1 {
		z = p
		goto x
	}
	q = p
	T = D
	goto l
y:
	aE = Fn25887(m, l0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = aE ^ 1
	*(*uint8)(unsafe.Add(a, uint32(A)+288)) = uint8(aG)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(A)+232)) = Q
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = aH
	D = Q
	S = A
	goto z
m:
	Fn25889(m, l0, l2)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = aN
	V = aM
	goto n
}
func Fn26419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, ax, b, ay, p, az, L, N, O, v, aA, aB, P, Q, aC, aD int32
	var aE, aF, R, aG, aH, aI, aJ, aK, aL, S, e, aM, w, aN, aO, aP int32
	var T, aQ, aR, U, aS, V, W, aT, aU, X, Y, aV, aW, aX, i, aY int32
	var aZ, Z, a0, a1, a2, a3, x, a4, a5, a6, q, a7, n, aa, a8, a9 int32
	var c, ba, j, bb, bc, bd, be, bf, bg, ab, d, bh, f, bi, bj, bk int32
	var bl, bm, ac, ad, ae, y, af, ag, ah, z, ai, A, aj, B, ak, al int32
	var k, o, r, am, an, ao, C, ap, aq, D, s, ar, E, t, u, F int32
	var as, at, au, av, bn, G, bo, bp, bq, br, H, aw, bs, bt, bu, bv int32
	var bw, bx, by, l, I, bz, bA, bB, bC, bD, bE, bF, bG, bH, g int32
	var J, K, bI, bJ, bK int64
	_ = a1
	h = 0
	ax = m.G0
	b = ax - 224
	m.G0 = b
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h < ay {
		g = h
		goto b
	}
	p = b + 196
	J = 0
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(p))) = J
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = -1
	if 0 <= l1 {
		goto k
	}
	aL = Fn28022(m, l0)
	a = m.M
	S = Fn28010(m, l0, 47, aL+1)
	a = m.M
	if S != 0 {
		goto l
	}
	e = l0
m:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aM == 0 {
		goto n
	}
	aO = Fn26412(m, l2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	T = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if T < aQ {
		g = T
		goto b
	}
	aR = Fn28022(m, e)
	a = m.M
	U = Fn28010(m, e, 47, aR+1)
	a = m.M
	Fn26561(m, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if U != 0 {
		goto o
	}
	V = e
p:
	W = Fn26443(m, aO, V)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, _consts[179]))
	Fn27846(m, aU)
	a = m.M
	if W != 0 {
		goto q
	}
r:
	Y = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Y < aV {
		g = Y
		goto b
	}
	aW = Fn25792(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	i = Fn26408(m, b, aW, e, l0, 8495800, 1, l2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b+196)+4))
	if aZ != 0 {
		goto f
	}
s:
	Z = Fn26409(m, i, l2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if Z == 0 {
		goto f
	}
	a1 = Fn26542(m, b+196, Z, l2)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b+196)+4))
	if base.B2i32(a3 != 0) == 0 {
		goto s
	}
f:
	x = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if x < a4 {
		I = x
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b+196)+4))
	if base.B2i32(a5 != 0) == 0 {
		goto t
	}
	Fn26404(m, b+196, l2)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	q = b + 196
	a7 = m.G0
	n = a7 - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	aa = Fn26412(m, l2)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < a9 {
		l = h
		goto c
	}
	c = Fn25472(m, 8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if c == 0 {
		goto u
	}
	j = Fn26422(m, l2)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	bc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bc {
		goto v
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	bI = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(j))) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bK
	bf = *(*int32)(unsafe.Add(a, uint32(q)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = bf
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(be)
	bg = Fn28022(m, e)
	a = m.M
	ab = Fn28010(m, e, 47, bg+1)
	a = m.M
	if ab != 0 {
		goto w
	}
	d = e
x:
	bh = Fn28022(m, d)
	a = m.M
	f = Fn25472(m, bh+1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f == 0 {
		goto y
	}
	if (d^f)&3 != 0 {
		goto z
	}
	if d&3 == 0 {
		k = d
		o = f
		goto e
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ac)
	if ac == 0 {
		goto d
	}
	ad = 1
	ae = f + ad
	y = d + ad
	if y&3 == 0 {
		goto A
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(af)
	if af == 0 {
		goto d
	}
	ag = 2
	ah = f + ag
	z = d + ag
	if z&3 == 0 {
		goto B
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(ai)
	if ai == 0 {
		goto d
	}
	A = 3
	aj = f + A
	B = d + A
	if B&A == 0 {
		goto C
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(ak)
	if ak == 0 {
		goto d
	}
	al = 4
	k = d + al
	o = f + al
e:
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	am = -2139062144
	if (16843008-r|r)&am != am {
		E = k
		t = r
		u = o
		goto h
	}
	an = k
	ao = r
	C = o
D:
	*(*int32)(unsafe.Add(a, uint32(C))) = ao
	ap = 4
	aq = C + ap
	D = an + ap
	s = *(*int32)(unsafe.Add(a, uint32(D)))
	ar = -2139062144
	if (16843008-s|s)&ar == ar {
		an = D
		ao = s
		C = aq
		goto D
	}
	E = D
	t = s
	u = aq
h:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(t)
	if t&255 == 0 {
		goto d
	}
	F = E + 1
	as = u
E:
	at = 1
	au = as + at
	av = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(av)
	if av != 0 {
		F = F + at
		as = au
		goto E
	}
d:
	Fn26561(m, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	G = Fn26443(m, aa, e)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if G != 0 {
		goto F
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn26445(m, aa, bp, c, n+12)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
G:
	br = *(*int32)(unsafe.Add(a, _consts[179]))
	Fn27846(m, br)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aw = 0
	if base.B2i32(H != -127)&base.B2i32(H <= aw) == aw {
		goto H
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = by
c:
	m.G0 = n + 16
	I = l
g:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(i)+144)))
	if bz != 0 {
		goto I
	}
J:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+88)))
	if bC != 0 {
		goto K
	}
L:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	if bF != 0 {
		goto M
	}
i:
	g = I
b:
	m.G0 = b + 224
	return g
k:
	if 9 < uint32(l1) {
		g = h
		goto b
	}
	Fn26561(m, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	L = l1 << 2
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[180])))
	if N == 0 {
		goto N
	}
	Q = N
O:
	aC = *(*int32)(unsafe.Add(a, _consts[179]))
	Fn27846(m, aC)
	a = m.M
	g = Q
	goto b
a:
	return 0
j:
	aD = *(*int32)(unsafe.Add(a, _consts[179]))
	Fn27846(m, aD)
	a = m.M
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	if aE == 218 {
		goto P
	}
Q:
	R = 24331880
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	Fn26404(m, b, l2)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn26410(m, b, l2)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn26561(m, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[180])))
	aK = *(*int32)(unsafe.Add(a, _consts[179]))
	Fn27846(m, aK)
	a = m.M
	g = aJ
	goto b
N:
	if l1 == 0 {
		goto j
	}
	O = l1
	v = 25709728
S:
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if aB == 24331872 {
		Q = 0
		goto O
	}
	P = O - 1
	if P != 0 {
		O = P
		v = v + 4
		goto S
	}
	goto j
P:
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[182])))
	if aF == 39 {
		R = 24331872
		goto R
	}
	goto Q
l:
	e = S + 1
	goto m
n:
	w = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if w < aN {
		g = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 4
	g = w
	goto b
o:
	V = U + 1
	goto p
q:
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if X != 0 {
		g = X
		goto b
	}
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 4
	I = x
	goto g
u:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	l = h
	goto c
v:
	Fn25474(m, c)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	l = h
	goto c
w:
	d = ab + 1
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn25474(m, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn25474(m, c)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	l = h
	goto c
z:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	E = d
	t = bm
	u = f
	goto h
A:
	k = y
	o = ae
	goto e
B:
	k = z
	o = ah
	goto e
C:
	k = B
	o = aj
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = -127
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l2))) = H
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn25474(m, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn25474(m, bu)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn25474(m, c)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if G == 0 {
		l = h
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(G)+4))
	l = bx
	goto c
I:
	bA = *(*int32)(unsafe.Add(a, uint32(i)+136))
	Fn25474(m, bA)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto J
K:
	bD = *(*int32)(unsafe.Add(a, uint32(i)+80))
	Fn25474(m, bD)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto L
M:
	bG = *(*int32)(unsafe.Add(a, uint32(i)+24))
	Fn25474(m, bG)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn26503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, ak, f, al, i, am, x, b, q, K, r, s, L, g, y, N int32
	var an, O, j, h, d, k, ao, ap, aq, P, z, ar, as, Q, at, A int32
	var B, R, C, S, au, D, T, av, aw, ax, U, t, V, W, ay, az int32
	var E, u, X, v, Y, F, Z, w, l, G, aa, aA, aB, aC, aD, ab int32
	var H, ac, ad, ae, aE, aF, aG, I, n, af, J, ag, ah, ai, aH, aI int32
	var aJ, aj, o, p, e int32
	c = 0
	ak = m.G0
	f = ak - 208
	m.G0 = f
	al = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c < al {
		e = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == 0 {
		e = c
		goto a
	}
	switch l1 - 45 {
	case 0:
		goto j
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto g
	case 19:
		w = i
		l = c
		goto h
	default:
	}
	if l1 != 95 {
		goto g
	}
j:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = l3
	b = i
	q = am
	K = c
k:
	r = 1
	s = -1
	L = 0
	if b == L {
		j = r
		h = s
		d = L
		goto d
	}
	g = 0
l:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g+q))))
	if uint32(y-45) < 2 {
		goto e
	}
	if y == 64 {
		goto e
	}
	if y == 95 {
		goto e
	}
	N = g + 1
	if b != N {
		g = N
		goto l
	}
	j = r
	h = s
	d = b
d:
	k = d + K
	if 180 <= uint32(k) {
		goto m
	}
	if l2 != 0 {
		goto n
	}
	U = x
o:
	if j != 0 {
		e = k
		goto a
	}
	t = q + h
	V = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch V - 46 {
	case 0, 18:
		e = k
		goto a
	default:
	}
	W = b - h
	if uint32(W) < 3 {
		goto f
	}
	if V != 45 {
		goto f
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	switch ay - 84 {
	case 0, 1, 4, 32, 33, 36:
		goto p
	default:
	}
f:
	E = 1
	x = U
	b = W - E
	q = t + E
	K = k + E
	goto k
a:
	m.G0 = f + 208
	return e
b:
	e = o + p
	goto a
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	switch aa - 46 {
	case 0, 18:
		o = c
		p = l
		goto b
	default:
	}
	if l3 == 0 {
		goto q
	}
	if l2 == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	m.T0[aB].(func(*base.Module, int32, int32, int32))(m, l2, 9006627, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ab = aD
r:
	H = base.I32_extend8_s(ab)
	if uint32((H-97)&255) < 26 {
		goto s
	}
	ac = H
t:
	ad = base.I32_extend8_s(ac)
	if ad&-2 == 44 {
		goto u
	}
	ae = ad
v:
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ae)
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	m.T0[aF].(func(*base.Module, int32, int32, int32))(m, l2, f+16, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
i:
	I = 1
	if w == I {
		o = I
		p = l
		goto b
	}
	n = I
w:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(G+n))))
	switch af - 46 {
	case 0, 18:
		o = n
		p = l
		goto b
	default:
	}
	if n == 179 {
		goto x
	}
	if l2 != 0 {
		goto y
	}
z:
	aj = n + 1
	if w != aj {
		n = aj
		goto w
	}
	o = w
	p = l
	goto b
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = Fn28008(m, u, 64, i)
	a = m.M
	if u == 0 {
		e = c
		goto a
	}
	if X != 0 {
		goto A
	}
	v = -1
B:
	if v == -1 {
		e = c
		goto a
	}
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + v + Y
	F = v + Y
	Z = i - F
	if Z != 0 {
		w = Z
		l = F
		goto h
	}
	o = c
	p = F
	goto b
e:
	if g == b {
		j = r
		h = s
		d = b
		goto d
	}
	if g == -1 {
		j = r
		h = s
		d = b
		goto d
	}
	an = base.B2i32(b-1 == g)
	if b-1 == g {
		goto C
	}
	O = g
D:
	j = an
	h = g
	d = O
	goto d
C:
	O = b
	goto D
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	e = 0
	goto a
n:
	if x&1 != 0 {
		goto E
	}
F:
	P = 179
	if d < P {
		goto G
	}
	z = P
H:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	Q = m.T0[as].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l2, z, z, f+16, 179, f+12)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	if d != 0 {
		goto I
	}
J:
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+8))
	m.T0[aw].(func(*base.Module, int32, int32, int32))(m, l2, Q, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	U = 1
	goto o
E:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	m.T0[ap].(func(*base.Module, int32, int32, int32))(m, l2, 9006627, 1)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		goto F
	}
c:
	return 0
G:
	z = d
	goto H
I:
	A = q
	B = Q
	R = d
K:
	C = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if uint32((C-97)&255) < 26 {
		goto L
	}
	S = C
M:
	au = base.I32_extend8_s(S)
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(au)
	D = 1
	T = R - D
	if T != 0 {
		A = A + D
		B = B + D
		R = T
		goto K
	}
	goto J
L:
	S = C - 32
	goto M
p:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if az == 45 {
		e = k
		goto a
	}
	goto f
A:
	v = X - u
	goto B
q:
	if l2 != 0 {
		ab = aa
		goto r
	}
	goto i
s:
	ac = H - 32
	goto t
u:
	ae = 95
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	e = c
	goto a
y:
	J = base.I32_extend8_s(af)
	if uint32((J-97)&255) < 26 {
		goto N
	}
	ag = J
O:
	ah = base.I32_extend8_s(ag)
	if ah&-2 == 44 {
		goto P
	}
	ai = ah
Q:
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ai)
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	m.T0[aI].(func(*base.Module, int32, int32, int32))(m, l2, f+16, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	goto z
N:
	ag = J - 32
	goto O
P:
	ai = 95
	goto Q
}
