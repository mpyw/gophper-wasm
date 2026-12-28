//go:build !arm64 && !amd64

package p111

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p110"
	"unsafe"
)

func Fn903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, g, ak, B, j, al, am, k, an, ao, l, ap, C, aq, ar, as int32
	var D, at, n, o, E, F, G, h, p, au, H, I, av, aw, ax, ay int32
	var az, q, aA, r, e, J, aB, aC, aD, s, aE, aF, aG, aH, K, aI int32
	var aJ, L, N, O, aK, aL, aM, aN, c, t, P, f, aO, Q, aP, aQ int32
	var aR, R, u, S, v, T, aS, U, V, W, aT, X, aU, aV, Y, w int32
	var aW, aX, aY, aZ, a0, a1, x, a2, a3, Z, a4, aa, a5, a6, a7, a8 int32
	var y, a9, b, ab, ac, ba, bb, bc, ad, bd, z, A, ae, af, ag, i int32
	var ah, ai, d int32
	aj = m.G0
	g = aj - 16
	m.G0 = g
	Fn890(m, l3)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if l1 < 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(q) <= uint32(l1) {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = aA
n:
	e = l1 + r
	if e != 0 {
		goto o
	}
	J = Fn888(m, 1, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = J
	c = J
p:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = P + e
	switch l2 - 1 {
	case 0:
		goto q
	case 1, 2, 3:
		goto r
	case 4:
		b = c
		goto c
	case 5:
		goto s
	case 6:
		goto t
	case 7:
		goto u
	default:
	}
e:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R+(u+(e^-1)) != 0 {
		goto v
	}
w:
	switch l2 - 3 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	default:
		b = c
	}
c:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = 1
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	if b == ba {
		i = ac
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = bb + bc
	if ad == 0 {
		i = ac
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = bd
	A = ad - 1
A:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	af = base.B2i32(ae == 0)
	if ae != 0 {
		i = af
		goto g
	}
	ag = 1
	if A != 0 {
		z = z + ag
		A = A - ag
		goto A
	}
	i = af
g:
	if i == 0 {
		d = ab
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ai
	d = ab
b:
	m.G0 = g + 16
	return d
a:
	return 0
o:
	L = 0
	if L < l1 {
		goto B
	}
	N = L
C:
	O = Fn888(m, r, N)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = O
	if e != 0 {
		goto D
	}
E:
	aN = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = aN
	goto p
m:
	if l1 == q {
		goto F
	}
	if uint32(l1) <= uint32(q) {
		d = l1
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = Fn888(m, aD, l1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = aG + aH
	if K == 0 {
		d = l1
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, aI, aJ, K)
	d = l1
	goto b
l:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(0-l1) <= uint32(B) {
		r = B
		goto n
	}
	switch l2 - 1 {
	case 0, 1, 2, 3, 4:
		goto G
	default:
	case 6:
		goto H
	case 7:
		goto I
	}
i:
	C = 1
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	if l0 == aq {
		h = C
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = ar + as
	if D == 0 {
		h = C
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = at
	o = D - 1
J:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	F = base.B2i32(E == 0)
	if E != 0 {
		h = F
		goto h
	}
	G = 1
	if o != 0 {
		n = n + G
		o = o - G
		goto J
	}
	h = F
h:
	if h != 0 {
		goto K
	}
	H = 0
	I = Fn888(m, 1-l1, H)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = I
	aw = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(l3)))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = az
	d = H
	goto b
H:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao != 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	ap = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ap + 1
	d = 0
	goto b
I:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am != 1 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	an = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = an + 1
	d = 0
	goto b
G:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = al + 1
	d = 0
	goto b
K:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	au = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = au + 1
	d = 0
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aC + 1
	d = l1
	goto b
B:
	N = l1
	goto C
D:
	aL = *(*int32)(unsafe.Add(a, uint32(O)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, aL, aM, e)
	goto E
j:
	Fn890(m, l3)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = y
	b = y
	goto c
f:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = Fn888(m, a0, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	a3 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(a3+e-Z))) = uint8(Z)
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	aa = Fn884(m, a4, x)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = a7
	Fn890(m, g+12)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	y = aa
	goto j
k:
	w = Fn888(m, Y+1, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aZ
	y = w
	goto j
d:
	if e != 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = aV
	goto k
s:
	aR = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 0 < aR {
		goto d
	}
	goto e
t:
	if t != 1 {
		b = c
		goto c
	}
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if aQ <= 0 {
		goto e
	}
	goto d
u:
	if t != 0 {
		b = c
		goto c
	}
	aP = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 0 < aP {
		goto d
	}
	goto e
r:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 5 < Q {
		goto d
	}
	if Q != 5 {
		b = c
		goto c
	}
	goto e
q:
	aO = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 4 < aO {
		goto d
	}
	b = c
	goto c
v:
	S = e + 1
	v = P + S
	T = S - R - u
L:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aS != 0 {
		goto d
	}
	U = 1
	V = T + U
	if V != 0 {
		v = v + U
		T = V
		goto L
	}
	goto w
z:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if e == 0 {
		Y = u
		goto k
	}
	X = 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f-X))))
	if aU&129 == X {
		b = c
		goto c
	}
	goto f
x:
	if e == 0 {
		b = c
		goto c
	}
	W = 1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(f-W))))
	if aT&W == 0 {
		b = c
		goto c
	}
	goto f
	goto f
}
func Fn1876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var N, b, s, O, P, Q, R, S, T, U, V, W, t, e, X, Y int32
	var u, Z, aa, v, c, ab, w, ac, x, ad, ae, y, af, ag, o, ah int32
	var ai, g, aj, ak, al, z, am, A, an, ao, ap, aq, ar, as, at, au int32
	var av, j, aw, ax, ay, az, B, aA, h, aB, aC, aD, aE, f, p, aF int32
	var aG, aH, aI, k, aJ, aK, aL, aM, aN, C, aO, D, aP, E, aQ, F int32
	var d, G, H, aR, aS, q, I, aT, aU, J, K, aV, aW, i, aX, l int32
	var aY, aZ, a0, a1, a2, L, a3, a4, r, a5, a6, a7, n, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh int32
	_, _, _, _ = a6, a8, bb, bg
	N = m.G0
	b = N - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2 == 10 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 108
	U = Fn9560(m, s, 8631466, b - -64)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == -1 {
		goto b
	}
l:
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	t = 0
	e = Fn9264(m, W, 8990680, 8, t, t)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if e == 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if Y == 25491440 {
		goto n
	}
	v = 0
	if base.B2i32(l5 == v)&base.B2i32(l2 != 10) == v {
		goto o
	}
	h = 0
	aB = Fn9138(m, e, h, h, h)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		f = h
		goto c
	}
	aD = Fn9138(m, e, -2147483648, b+84, 8)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == -1 {
		goto d
	}
	f = h
c:
	if f != 0 {
		n = f
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		n = f
		goto f
	}
	switch l2 - 3 {
	case 0:
		goto p
	default:
	case 7:
		goto q
	}
	a3 = m.T0[l4].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	r = a3
g:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a6 = Fn27888(m, a5)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	n = r
f:
	if n != 0 {
		goto r
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	Fn8924(m, 0, 2, 8831412, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
d:
	bg = Fn9230(m, e, 3)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 112
	return
k:
	*(*int32)(unsafe.Add(a, uint32(b+52))) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 108
	O = Fn9560(m, s, 8710530, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == -1 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if Q <= 0 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if 0 < S {
		goto l
	}
	Fn9533(m, 5, 9205604, 0)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		goto b
	}
a:
	return
s:
	Fn9533(m, 4, 9205604, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	u = 0
	Z = Fn9138(m, e, u, b+84, 8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != -1 {
		f = u
		goto c
	}
	goto d
o:
	c = Fn9252(m, e, -1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if c == 0 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x < 0 {
		goto u
	}
	o = Fn9496(m, c+16, x)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = Fn2027(m, ai, o, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if g == 0 {
		goto v
	}
	if l2 == 10 {
		goto w
	}
	au = m.T0[l5].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	j = au
x:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+24))
	m.T0[aw].(func(*base.Module, int32))(m, g)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn27978(m, o)
	a = m.M
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ay&64 != 0 {
		f = j
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	B = az - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		f = j
		goto c
	}
	Fn9438(m, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	f = j
	goto c
t:
	w = 0
	Fn8924(m, w, 2, 8997471, w)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto d
u:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ad&64 != 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	y = ae - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto h
	}
	Fn9438(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2147483647
	Fn8924(m, 0, 2, 8541468, b+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto d
v:
	Fn27978(m, o)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ak&64 != 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	z = al - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto i
	}
	Fn9438(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
i:
	A = 0
	Fn8924(m, A, 2, 8435028, A)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto d
w:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+88))
	as = Fn1989(m, g, ao, ap, aq, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	j = as
	goto x
p:
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	D = Fn11250(m, aO, 8758773, 22)
	a = m.M
	if D == 0 {
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(aP+20)))
	aQ = *(*int32)(unsafe.Add(a, _consts[2]))
	if E != 0 {
		goto z
	}
	F = aQ
A:
	d = F
B:
	if d == 0 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if G == 4 {
		goto D
	}
	q = G
E:
	if q == 3 {
		goto F
	}
	J = q
G:
	if J != 2 {
		goto j
	}
	K = 2
	aV = Fn11669(m, d+16, K, 8673057, K)
	a = m.M
	if aV != 0 {
		goto j
	}
	i = 1
e:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	l = Fn2036(m, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if l == 0 {
		L = 0
		goto H
	}
	aZ = Fn2063(m, l, i)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	m.T0[a1].(func(*base.Module, int32))(m, l)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	L = aZ
H:
	r = L
	goto g
q:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	k = Fn2036(m, p)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if k == 0 {
		C = 0
		goto I
	}
	aK = Fn1989(m, k, aF, aG, aH, aI)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)+24))
	m.T0[aM].(func(*base.Module, int32))(m, k)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	C = aK
I:
	r = C
	goto g
y:
	d = 0
	goto B
z:
	F = E
	goto A
C:
	i = 0
	goto e
D:
	H = 4
	aR = Fn11669(m, d+16, H, 8779819, H)
	a = m.M
	if aR != 0 {
		aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
		q = aS
		goto E
	}
	i = 1
	goto e
j:
	aW = Fn27927(m, d+16)
	a = m.M
	i = base.B2i32(aW != 0)
	goto e
F:
	I = 3
	aT = Fn11669(m, d+16, I, 8537793, I)
	a = m.M
	if aT != 0 {
		aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
		J = aU
		goto G
	}
	i = 1
	goto e
r:
	a8 = Fn9230(m, e, 3)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, _consts[3]))
	bb = Fn9569(m, l1, ba)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(bd-8))) = n
	goto b
}
func Fn1951(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aU, d, aV, V, aW, j, aX, k, c, aY, aZ, l, a0, W, a1, w int32
	var x, X, Y, Z, n, aa, o, ab, a2, y, a3, z, a4, a5, a6, a7 int32
	var ac, a8, a9, ba, A, bb, ad, bc, bd, ae, be, bf, af, ag, bg, b int32
	var ah, bh, ai, bi, B, aj, p, q, f, bj, bk, C, r, bl, bm, bn int32
	var bo, g, ak, al, am, s, t, u, an, bp, h, D, E, bq, ao, F int32
	var i, ap, G, H, br, aq, e, I, J, v, K, bs, bt, ar, bu, as int32
	var bv, at, bw, au, av, aw, ax, ay, az, L, aA, aB, N, aC, aD, aE int32
	var bx, aF, O, aG, aH, aI int32
	var aJ, aK, P, aL, Q, aM, aN, R, aO, S, aP, aQ, T, aR, U, aS float64
	var aT float64
	aU = m.G0
	d = aU - 16
	m.G0 = d
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aV != 3 {
		goto g
	}
	k = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aY == 8 {
		goto h
	}
	y = c
i:
	if y != 0 {
		goto j
	}
	Fn9525(m, 9, 1, 0, 18, k)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return
g:
	V = 3
	Fn9524(m, V, V)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	j = 0
	Fn9525(m, 1, j, j, j, j)
	a = m.M
	aX = m.ExcPending
	if aX == 0 {
		goto b
	}
a:
	return
e:
	A = l0 + 80
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bb == 4 {
		goto k
	}
	bc = Fn9548(m, A, d+12, 3)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = bf
m:
	ag = 0
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	b = *(*int32)(unsafe.Add(a, uint32(bg-8)))
	if b == ag {
		aH = ag
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < ah {
		goto o
	}
p:
	aH = 1
n:
	if aH == 1 {
		goto q
	}
	aI = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aI
	goto b
j:
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Fn9525(m, 3, 1, a9+16, 0, k)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
c:
	z = l0 - -64
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a4 == 4 {
		goto s
	}
	a6 = Fn9548(m, z, d+8, 2)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto e
	}
	ac = 0
	Fn9525(m, 9, 2, ac, ac, z)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
h:
	if c == 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	if l == c {
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if a0&1 != 0 {
		goto t
	}
	Z = l
u:
	n = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	aa = base.B2i32(n == c)
	if n == c {
		o = aa
		goto d
	}
	if n != 0 {
		Z = n
		goto u
	}
	o = aa
d:
	ab = o
v:
	if ab != 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[3]))
	y = a2
	goto i
t:
	W = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if W == 0 {
		goto w
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+288))
	w = a1
	x = W - 1
x:
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	Y = base.B2i32(X == c)
	if X == c {
		o = Y
		goto d
	}
	if x != 0 {
		w = w + 4
		x = x - 1
		goto x
	}
	o = Y
	goto d
w:
	ab = 0
	goto v
s:
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a5
	goto e
k:
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ad
	af = ad
	goto m
l:
	ae = 0
	Fn9525(m, 9, 3, ae, ae, A)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
o:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if bh != 0 {
		goto y
	}
	ai = 1343
z:
	aJ = float64(100)
	aK = base.F64_div(base.F64_sub(aJ, base.F64_convert_i32_s(af)), aJ)
	P = base.F64_mul(aK, aK)
	bi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = bi
	aj = ah
	p = 0
A:
	if 0 < B {
		goto B
	}
	aF = B
	O = aj
C:
	aG = p + 1
	if aG < O {
		B = aF
		aj = O
		p = aG
		goto A
	}
	goto p
y:
	ai = 1342
	goto z
B:
	q = 0
D:
	f = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, b, q, p)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if bk != 0 {
		goto E
	}
	r = f << 2
	bl = *(*int32)(unsafe.Add(a, uint32(b+6200+r)))
	bm = *(*int32)(unsafe.Add(a, uint32(r+(b+2064))))
	bn = *(*int32)(unsafe.Add(a, uint32(r+(b+1040))))
	bo = *(*int32)(unsafe.Add(a, uint32(r+(b+16))))
	g = bl
	ak = bm
	al = bn
	am = bo
F:
	aL = float64(255)
	Q = base.F64_mul(base.F64_add(base.F64_mul(P, base.F64_add(base.F64_div(base.F64_convert_i32_s(am), aL), float64(-0.5))), float64(0.5)), aL)
	if base.F64_lt(Q, float64(0)) != 0 {
		goto G
	}
	aM = Q
H:
	if base.F64_gt(Q, float64(255)) != 0 {
		goto I
	}
	aN = aM
J:
	s = base.I32_trunc_sat_f64_s(aN)
	R = float64(255)
	aO = float64(0)
	S = base.F64_mul(base.F64_add(base.F64_mul(P, base.F64_add(base.F64_div(base.F64_convert_i32_s(al), R), float64(-0.5))), float64(0.5)), R)
	if base.F64_lt(S, aO) != 0 {
		goto K
	}
	aP = S
L:
	if base.F64_gt(S, float64(255)) != 0 {
		goto M
	}
	aQ = aP
N:
	t = base.I32_trunc_sat_f64_s(aQ)
	T = float64(255)
	aR = float64(0)
	U = base.F64_mul(base.F64_add(base.F64_mul(P, base.F64_add(base.F64_div(base.F64_convert_i32_s(ak), T), float64(-0.5))), float64(0.5)), T)
	if base.F64_lt(U, aR) != 0 {
		goto O
	}
	aS = U
P:
	if base.F64_gt(U, float64(255)) != 0 {
		goto Q
	}
	aT = aS
R:
	u = base.I32_trunc_sat_f64_s(aT)
	an = 0
	bp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if bp == an {
		goto S
	}
	G = t<<8 + s<<16 + u + g<<24
T:
	if G == -1 {
		goto U
	}
	aC = G
V:
	Fn2115(m, b, q, p, aC)
	a = m.M
	aD = q + 1
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aD < aE {
		q = aD
		goto D
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aF = aE
	O = bx
	goto C
E:
	C = 255
	g = int32(uint32(f)>>24) & 127
	ak = f & C
	al = int32(uint32(f)>>8) & C
	am = int32(uint32(f)>>16) & C
	goto F
G:
	aM = float64(0)
	goto H
I:
	aN = float64(255)
	goto J
K:
	aP = aO
	goto L
M:
	aQ = R
	goto N
O:
	aS = aR
	goto P
Q:
	aT = T
	goto R
S:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < h {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 1
	F = h
Y:
	i = b + F<<2
	*(*int32)(unsafe.Add(a, uint32(i+1040))) = t
	*(*int32)(unsafe.Add(a, uint32(i+16))) = s
	*(*int32)(unsafe.Add(a, uint32(i+2064))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(i+3088))) = 0
	ap = F
Z:
	G = ap
	goto T
W:
	D = b + 3088
	E = an
aa:
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if bq != 0 {
		goto ab
	}
	ao = E + 1
	if h != ao {
		D = D + 4
		E = ao
		goto aa
	}
	if h == 256 {
		ap = -1
		goto Z
	}
	goto X
ab:
	F = E
	goto Y
U:
	H = 0
	br = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if br == H {
		goto ac
	}
	N = t<<8 + s<<16 + u + g<<24
f:
	aC = N
	goto V
ad:
	e = b + 6200
	I = 1
	J = -1
	v = H
	K = H
ae:
	bs = *(*int32)(unsafe.Add(a, uint32(e-3112)))
	if bs == 0 {
		goto af
	}
	az = I
	L = J
	aA = v
ag:
	aB = K + 1
	if aq != aB {
		e = e + 4
		I = az
		J = L
		v = aA
		K = aB
		goto ae
	}
	N = L
	goto f
ac:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < aq {
		goto ad
	}
	N = -1
	goto f
af:
	bt = *(*int32)(unsafe.Add(a, uint32(e-5160)))
	ar = bt - t
	bu = *(*int32)(unsafe.Add(a, uint32(e-6184)))
	as = bu - s
	bv = *(*int32)(unsafe.Add(a, uint32(e-4136)))
	at = bv - u
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	au = bw - g
	av = ar*ar + as*as + at*at + au*au
	aw = I | base.B2i32(av < v)
	if aw != 0 {
		goto ah
	}
	ax = v
ai:
	if aw != 0 {
		goto aj
	}
	ay = J
ak:
	az = 0
	L = ay
	aA = ax
	goto ag
ah:
	ax = av
	goto ai
aj:
	ay = K
	goto ak
q:
	aI = 3
	goto r
}
func Fn2509(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, f, b, ae, af, ag, ah, y, ai, aj, ak, r, e, al, s, am int32
	var z, an, A, ao, B, ap, aq, ar, t, C, D, as, E, F, at, au int32
	var av, G, d, H, aw, I, J, K, u, L, v, N, O, c, ax, ay int32
	var az, aA, w, aB, o, P, Q, k, aC, R, aD, p, S, aE, aF, aG int32
	var aH, aI, g, aJ, aK, aL, aM, aN, T, U, h, V, aO, i, q, W int32
	var aP, aQ, l, X, Y, Z, aa, x, ab, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ac, ba, bb, bc int32
	var bd, ad, n, be, bf, bg, bh, bi int32
	j = 0
	f = m.G0
	b = f + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	Fn2371(m, j)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(f+-32))) = f + -20
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f + -28
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f + -12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f + -16
	if ag == 8 {
		goto i
	}
	y = 0
j:
	ai = Fn9561(m, af, y, 9286300, f+-48)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == -1 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	r = *(*int32)(unsafe.Add(a, uint32(ak)))
	e = r - 32
	Fn2371(m, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	s = r - 24
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if am == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if A == 0 {
		goto l
	}
	B = Fn11630(m, A, f+-4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if aq == 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	I = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(I) < uint32(B) {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if J != 0 {
		goto o
	}
	K = 0
p:
	u = I
	L = K
	v = base.B2i32(J == 0)
q:
	N = *(*int32)(unsafe.Add(a, uint32(b)+52))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	c = r - 28
	Fn2363(m, f+-4, f+-8, N, u, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[7])) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < az {
		goto r
	}
	if v != 0 {
		goto e
	}
	w = f + -24
	aB = m.G0
	o = aB - 16
	m.G0 = o
	P = 1
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	if Q < 0 {
		p = P
		goto f
	}
	if uint32(u) < uint32(Q) {
		p = P
		goto f
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn26911(m, k, k, o+12, N, aC, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(R != 15)&base.B2i32(k < R) != 0 {
		p = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	p = 1
f:
	m.G0 = o + 16
	if p != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S != 0 {
		goto s
	}
t:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[7])) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG <= 0 {
		goto e
	}
	Fn2379(m, e, 8480684)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ad == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(ad)))
	be = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if be != 0 {
		goto u
	}
	Fn11797(m, n+8)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 4
	bi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bi
c:
	m.G0 = b - -64
	return
a:
	return
i:
	y = l0 + 16
	goto j
k:
	z = 0
	Fn11869(m, z, 8597651, z)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto c
l:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+48))
	u = ao
	L = j
	v = 1
	goto q
m:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if C == 10 {
		goto v
	}
	E = t
	F = C
w:
	switch F&255 - 2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto B
	case 5:
		goto C
	case 6:
		goto D
	case 7:
		goto E
	case 8, 9, 13, 15:
		goto F
	case 10:
		goto G
	case 11:
		goto H
	case 12:
		goto I
	case 14:
		goto J
	case 16:
		goto K
	case 17:
		goto L
	default:
		G = 8710061
	}
M:
	d = G
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if ar == 8 {
		goto N
	}
	H = 3
O:
	Fn9532(m, H, 8678729, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
K:
	G = 8704188
	goto M
y:
	d = 8779819
	goto b
x:
	d = 8799752
	goto b
F:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	d = 8493834
	goto b
J:
	d = 8894789
	goto b
I:
	d = 8890053
	goto b
C:
	d = 8414624
	goto b
H:
	d = 8837936
	goto b
G:
	d = 8838188
	goto b
E:
	d = 8868385
	goto b
B:
	d = 8757634
	goto b
A:
	d = 8493975
	goto b
z:
	d = 8459706
	goto b
D:
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+16))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	d = av + 16
	goto b
v:
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	E = D + 8
	F = as
	goto w
N:
	H = 2
	goto O
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
o:
	K = f + -24
	goto p
r:
	Fn2379(m, e, 9173229)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
e:
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	g = Fn24946(m, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn24944(m, aK, g, aL, aM, L, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if v == 0 {
		goto P
	}
Q:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab != 0 {
		goto R
	}
S:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[7])) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < aT {
		goto T
	}
	aV = Fn11256(m, 9)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aV
	Fn2510(m, e, l1, g, 13, 8970349)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn2510(m, e, l1, g, 12, 8673764)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn2510(m, e, l1, g, 11, 8580345)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn2510(m, e, l1, g, 1, 8621146)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn2510(m, e, l1, g, 5, 8415167)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn2510(m, e, l1, g, 7, 8415049)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn2510(m, e, l1, g, 6, 8415041)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn2510(m, e, l1, g, 2, 8644252)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a5 <= 0 {
		goto U
	}
	ac = 255
V:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[7])) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < bb {
		goto W
	}
	Fn9572(m, l1, 8445872, 8, base.B2i32(base.I32_extend8_s(ac) == 1))
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto d
s:
	Fn9438(m, S)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto t
P:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	V = 0
	aO = m.G0
	i = aO - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = V
	if h < V {
		x = h
		goto h
	}
	if U < h {
		x = h
		goto h
	}
	q = 0
	if h == q {
		l = q
		goto g
	}
	if U <= h {
		l = h
		goto g
	}
	W = T + h<<1
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(W-2))))
	if aP&64512 != 55296 {
		l = h
		goto g
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	l = h - base.B2i32(aQ&64512 == 56320)
g:
	Fn26913(m, q, q, i+12, T, l, i+8)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 0 < Y {
		goto X
	}
	Z = X
Y:
	if Y != 15 {
		goto Z
	}
	aa = X
aa:
	x = aa
h:
	m.G0 = i + 16
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	goto Q
X:
	Z = l
	goto Y
Z:
	aa = Z
	goto aa
R:
	Fn9438(m, ab)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto S
T:
	Fn2379(m, e, 8925477)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
U:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+48))
	a8 = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, g, c)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ac = a8
	goto V
W:
	Fn2379(m, e, 9224039)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
u:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9634(m, n, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, Q, b, r, f, R, S, T, U, s, i, e, V, W, X, c int32
	var t, Y, Z, aa, g, ab, ac, ad, ae, af, ag, d, j, ah, h, ai int32
	var aj, u, ak, v, al, w, x, am, k, an, ao, ap, aq, l, y, z int32
	var ar, A, B, as, C, at, au, D, av, aw, ax, E, F, ay, az, G int32
	var aA, aB, H, aC, I, J, o, aD, aE, aF, aG, aH, K, aI, aJ, aK int32
	var aL, aM, L, aN, aO, aP, N, p, O, aQ, aR, aS, aT, P, aU, aV int32
	var aW int32
	var aX, aY float64
	var aZ, q int64
	_, _, _, _, _ = ao, av, aA, aG, aS
	n = 0
	Q = m.G0
	b = Q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	r = 4
	f = l0 + r
	Fn2363(m, b+r, b, l1, l2, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, _consts[7])) = S
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < T {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = b + 8
	e = b + 12
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	X = m.G0
	c = X - 128
	m.G0 = c
	t = Fn26634(m, c - -64, V, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+96))
	g = m.T0[aa].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, t, i, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < ac {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = Fn9488(m, ad, 16, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < ag {
		goto g
	}
	if g == 0 {
		goto c
	}
h:
	I = *(*int32)(unsafe.Add(a, uint32(g-4)))
	if I != 0 {
		goto i
	}
j:
	Fn24872(m, g-8)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
c:
	aG = Fn26647(m, t)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.G0 = c + 128
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if K != 0 {
		goto k
	}
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, _consts[7])) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < aK {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = Fn11256(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l3))) = L
	Fn11262(m, L)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < aP {
		goto n
	}
d:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
e:
	m.G0 = b + 16
	return
a:
	return
f:
	Fn2379(m, l0, 8925535)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 2
	goto e
g:
	d = 0
	j = 1
o:
	ah = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	h = g + d*96
	ai = *(*int32)(unsafe.Add(a, uint32(h)+24))
	switch ai {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4, 6:
		goto t
	case 5:
		goto u
	default:
	}
b:
	aA = Fn26647(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	H = d + 1
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if H < aC {
		d = H
		j = j + 1
		goto o
	}
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	F = j
v:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11796(m, ay+d<<4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	G = F - 1
	if 0 < G {
		F = G
		goto v
	}
	goto b
s:
	an = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ao = Fn26653(m, c, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if l&2 != 0 {
		goto w
	}
	y = aq
x:
	if l&17 != 0 {
		goto y
	}
	z = y
z:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l < 0 {
		goto A
	}
	A = l >> 5
B:
	B = Fn2365(m, z, A, f)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if B == 0 {
		goto C
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	E = ax + d<<4
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(E))) = B
	goto b
u:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	k = am + d<<4
	q = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if uint64(q-2147483648) <= 18446744069414584319 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(k))) = uint32(q)
	goto b
r:
	aZ = *(*int64)(unsafe.Add(a, uint32(h)+8))
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	w = 4
	x = al + d<<(uint(w)%32)
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = w
	*(*uint32)(unsafe.Add(a, uint32(x))) = uint32(aZ)
	goto b
q:
	aY = *(*float64)(unsafe.Add(a, uint32(h)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	v = ak + d<<4
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(v))) = aY
	goto b
p:
	aX = *(*float64)(unsafe.Add(a, uint32(h)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	u = aj + d<<4
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_div(aX, float64(1000))
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i64_s(q)
	goto b
w:
	y = c + 6
	goto x
y:
	z = 0
	goto z
A:
	A = ar
	goto B
C:
	C = j
E:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11796(m, at+d<<4)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	D = C - 1
	if 0 < D {
		C = D
		goto E
	}
	av = Fn26647(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
i:
	J = 96
	o = I*J + g - J
F:
	aD = Fn23181(m, o)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != g {
		o = o - 96
		goto F
	}
	goto j
k:
	Fn9438(m, K)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto l
m:
	Fn2379(m, l0, 8925497)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 2
	goto e
n:
	N = 0
	p = N
	O = N
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aS = Fn11300(m, aQ, aR+p)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	P = O + 1
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if P < aU {
		p = p + 16
		O = P
		goto G
	}
	goto d
	goto d
}
func Fn2906(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, Q, b, R, s, S, t, T, j, u, v, w, x, U, V, y int32
	var z, A, B, W, C, X, Y, n, o, Z, aa, c, ab, D, ac, ad int32
	var ae, g, h, E, F, k, e, G, af, H, ag, I, ah, ai, J, aj int32
	var ak, p, K, q, d, al, am, an, L, N, O, ao, r, ap, f, aq int32
	var i, ar, P, as int32
	l = 0
	Q = m.G0
	b = Q - 32
	m.G0 = b
	Fn2371(m, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -1
	s = 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if S != s {
		goto h
	}
	j = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 6 {
		goto i
	}
	if u == 4 {
		goto j
	}
	x = 1
	U = Fn9555(m, j, b+24, b+20, x)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto k
	}
	y = j
	z = x
	A = 9
	B = 28
l:
	Fn9525(m, A, z, 0, B, y)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	m.G0 = b + 32
	return
a:
	return
d:
	Z = Fn2850(m, b+28, n, o)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == -1 {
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
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[8]))))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+ad<<1)+uint32(_consts[9]))))
	g = c&31 + ae<<2
b:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[9]))))
	if h&8 == 0 {
		goto p
	}
	E = 3
	F = int32(uint32(h)>>(uint(E)%32)) & 8190
	k = F + 24075186
	e = int32(*(*uint16)(unsafe.Add(a, uint32(F)+uint32(_consts[10]))))
	if h&E != 1 {
		goto f
	}
	if e&16 == 0 {
		goto f
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[11]))))
	if e&256 != 0 {
		goto q
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(k+G<<1))))
	p = af
r:
	if e&1024 != 0 {
		goto s
	}
	K = p
t:
	q = K + c
g:
	d = q
e:
	al = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if al != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto c
k:
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	n = Y
	o = X
	goto d
i:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	n = C
	o = -1
	goto d
h:
	t = 1
	Fn9524(m, t, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = l
	z = l
	A = s
	B = 0
	goto l
j:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	n = v
	o = w
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
n:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[9]))))
	g = c&31 + ab<<2
	goto b
o:
	if uint32(c) < 56320 {
		goto v
	}
	D = 0
w:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+D)+uint32(_consts[9]))))
	g = c&31 + ac<<2
	goto b
v:
	D = 640
	goto w
p:
	if h&3 != 1 {
		q = c
		goto g
	}
	d = c + base.I32_extend16_s(h)>>7
	goto e
q:
	J = k + G<<2
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(J)+2)))
	p = aj<<16 | ak
	goto r
f:
	if e&4 == 0 {
		q = c
		goto g
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e&3)+uint32(_consts[11]))))
	if e&256 != 0 {
		I = k + H<<2
		ah = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
		ai = int32(*(*uint16)(unsafe.Add(a, uint32(I)+2)))
		d = ah<<16 | ai
		goto e
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(k+H<<1))))
	d = ag
	goto e
s:
	K = 0 - p
	goto t
u:
	if uint32(d) <= 127 {
		goto x
	}
	if uint32(d) <= 2047 {
		goto y
	}
	if uint32(d) <= 65535 {
		goto z
	}
	an = int32(uint32(d)>>12)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(an)
	L = b + 17
	N = int32(uint32(d)>>18) | -16
	O = 3
A:
	ao = int32(uint32(d)>>6)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(N)
	r = O
B:
	ap = d&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b+15+r))) = uint8(ap)
	f = r + 1
C:
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(f+(b+15)))) = uint8(aq)
	i = Fn9459(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	P = i + 16
	if f != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(f+P))) = uint8(as)
	goto c
x:
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(d)
	f = 1
	goto C
y:
	am = int32(uint32(d)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(am)
	r = 1
	goto B
z:
	L = b + 16
	N = int32(uint32(d)>>12) | -32
	O = 2
	goto A
D:
	base.MemoryCopy(m, P, b+15, f)
	goto E
}
func Fn2919(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, b, r, c, s, t, W, X, Y, Z, h, aa, ab, ac, ad, ae int32
	var e, af, ag, ah, ai, aj, ak, al, j, am, an, u, ao, v, ap, d int32
	var aq, ar, w, as, x, y, z, l, A, at, B, au, C, D, n, av int32
	var aw, E, ax, ay, az, F, G, H, i, aA, I, aB, aC, aD, J, K int32
	var aE, aF, k, L, N, o, O, P, p, Q, R, S, T, U, aG, aH int32
	var f, V int32
	var g, aI, aJ int64
	q = 0
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if r != -2147483648 {
		goto i
	}
	c = q
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s&4 != 0 {
		goto k
	}
	if s&8 != 0 {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+28))
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B+(au|c)<<2)))
	if C != -1 {
		goto m
	}
n:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(ax) < uint32(at) {
		goto c
	}
	ay = Fn11287(m, b, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == -1 {
		k = -1
		goto d
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F + 1
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	H = F * 24
	i = G + H
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = (aA | c) << 2
	aB = *(*int32)(unsafe.Add(a, uint32(G+I)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aC+I))) = H
	aD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aD <= c {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = c
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aE + 1
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(i))) = aI
	k = i
d:
	f = k
b:
	if f == -1 {
		goto q
	}
	V = q
r:
	return V
i:
	c = r
	goto j
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = c << 4
	o = L + N
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(O) < uint32(c) {
		goto s
	}
t:
	T = 1
	U = c + T
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	aG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aG + T
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(o))) = aJ
	f = o
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(c) < uint32(t) {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(c) < uint32(h) {
		goto e
	}
	if uint32(h) <= uint32(int32(uint32(c)>>1)) {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(aa) <= uint32(int32(uint32(h)>>1)) {
		goto f
	}
	ab = Fn11259(m, b, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != -1 {
		goto e
	}
	k = -1
	goto d
u:
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+c<<4)+8)))
	if X != 0 {
		f = 0
		goto b
	}
	Y = Fn11266(m, b, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != -1 {
		goto c
	}
	k = -1
	goto d
a:
	return 0
f:
	if uint32(h) <= uint32(t) {
		goto v
	}
w:
	ad = Fn11266(m, b, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	f = -1
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h << 1
	goto w
l:
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(c) < uint32(e) {
		goto x
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ao&128 != 0 {
		goto y
	}
	if e == 8 {
		goto z
	}
	w = Fn9497(m, e<<5)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if w != 0 {
		x = w
		goto g
	}
	f = -1
	goto b
x:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if af&128 != 0 {
		goto A
	}
	if e == 8 {
		goto B
	}
	ak = Fn9497(m, e<<4|8)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	j = ak
h:
	if j == 0 {
		f = -1
		goto b
	}
	am = 20
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(am)
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = j - an<<2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(u-8))) = -1
	goto e
A:
	ag = Fn9436(m, e<<4|8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	j = ag
	goto h
B:
	ai = Fn9497(m, 136)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	j = ai
	goto h
g:
	y = 0
	z = y - e<<1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16
	l = e << 3
	A = x + l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	if l == y {
		goto c
	}
	base.MemoryFill(m, A+z<<2, int32(255), l)
	goto c
y:
	v = Fn9436(m, e<<5)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if v != 0 {
		x = v
		goto g
	}
	f = -1
	goto b
z:
	d = Fn9497(m, 256)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if d == 0 {
		f = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -16
	ar = 16
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(ar)
	g = -1
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d - -64
	goto c
m:
	D = C
C:
	n = D + B
	av = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if av != c {
		goto D
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if aw == 0 {
		f = 0
		goto b
	}
D:
	E = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if E != -1 {
		D = E
		goto C
	}
	goto n
o:
	J = c + 1
	if J < c {
		goto E
	}
	K = J
F:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	goto p
E:
	K = 2147483647
	goto F
s:
	P = O << 4
	p = L + P + 8
	Q = N - P
G:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	R = 16
	S = Q - R
	if S != 0 {
		p = p + R
		Q = S
		goto G
	}
	goto t
q:
	V = -1
	goto r
}
func Fn3709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, u, g, o, b, c, f, k, r, F, G, s, v, w, x, t int32
	var H, l, n, y, z, A, B, C, D, E, p, j, d, e, i, h int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = q + u
	if u == 0 {
		goto j
	}
	o = l2 + l3<<2
	b = l2
	c = q
k:
	f = c + 1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch k - 14 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	case 13:
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l4)))
	n = base.I32_extend8_s(k)
	if n != 92 {
		goto f
	}
	if l != 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 165
	j = f
c:
	d = b + 4
	e = j
a:
	if uint32(g) <= uint32(e) {
		i = d
		h = e
		goto b
	}
	if uint32(d) < uint32(o) {
		b = d
		c = e
		goto k
	}
	i = d
	h = e
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l1))) = g - h
	return (i - l2) >> 2
j:
	i = l2
	h = q
	goto b
g:
	d = b + 8
	e = c + 2
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	j = f
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	d = b
	e = f
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	d = b
	e = f
	goto a
n:
	if g-f <= 1 {
		goto o
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch G - 36 {
	case 0:
		goto p
	default:
		goto h
	case 4:
		goto q
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	r = b + 4
	if f == g {
		goto r
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch F - 36 {
	case 0, 4:
		goto s
	default:
		d = r
		e = f
		goto a
	}
r:
	d = r
	e = g
	goto a
s:
	d = r
	e = c + 2
	goto a
q:
	t = c + 3
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch H - 66 {
	case 0, 6:
		goto t
	default:
	case 7:
		goto u
	case 8:
		goto v
	}
	if o-b < 5 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 176093659135
	goto g
p:
	s = c + 3
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if v&253 == 64 {
		goto x
	}
	if v == 40 {
		goto y
	}
	if o-b < 5 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 158913789951
	goto g
x:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	e = s
	goto a
y:
	if s == g {
		goto A
	}
	w = c + 4
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if x&253 == 64 {
		goto B
	}
	if x == 68 {
		goto C
	}
	if o-b < 9 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 40
	*(*int64)(unsafe.Add(a, uint32(b))) = 158913789951
	d = b + 12
	e = s
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	i = b + 4
	h = g
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = b
	e = w
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
	d = b
	e = w
	goto a
D:
	i = b
	h = c
	goto b
z:
	i = b
	h = c
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	d = b
	e = t
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	d = b
	e = t
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	d = b
	e = t
	goto a
w:
	i = b
	h = c
	goto b
f:
	if n != 126 {
		goto E
	}
	if l == 1 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 8254
		j = f
		goto c
	}
E:
	y = (n - 33) & 255
	if 62 < uint32(y) {
		goto F
	}
	if l == 2 {
		*(*int32)(unsafe.Add(a, uint32(b))) = k + 65344
		j = f
		goto c
	}
F:
	if 93 < uint32(y) {
		goto i
	}
	if uint32(l) < 3 {
		goto i
	}
	if f == g {
		goto G
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 93 < uint32((z-33)&255) {
		p = -1
		goto d
	}
	A = k*94 + z
	B = A - 3135
	C = A - 3102
	if l == 3 {
		goto H
	}
	if 7243 < uint32(C) {
		goto e
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[12]))))
	if E != 0 {
		p = E
		goto d
	}
e:
	p = -1
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	j = c + 2
	goto c
i:
	if 0 <= n {
		goto I
	}
	if 62 < uint32((n+95)&255) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 65216
	j = f
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	i = b + 4
	h = g
	goto b
H:
	if 7840 < uint32(C) {
		goto e
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[13]))))
	if D == 0 {
		goto e
	}
	p = D
	goto d
I:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	j = f
	goto c
}
func Fn3752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, l, n, D, E, F, G, H, I, w, af, ag, J, K, x, y int32
	var z, L, c, j, A, b, ah, N, ai, o, O, P, p, q, aj, ak int32
	var Q, f, g, al, am, an, ao, R, k, S, T, U, V, e, ap, B int32
	var r, s, W, X, Y, Z, aa, ab, C, aq, ar, ac, ad, as, d, ae int32
	var at, au, h, i, t, u int32
	v = l1 << 1
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l-n) < uint32(v) {
		goto k
	}
	x = n
	y = l
l:
	if l1 == 0 {
		t = x
		u = y
		goto d
	}
	z = l0
	L = l1
	c = x
	j = y
m:
	A = L - 1
	b = *(*int32)(unsafe.Add(a, uint32(z)))
	if b == 0 {
		goto n
	}
	if uint32(b) <= 1119 {
		o = b<<1 + 22085152
		goto e
	}
	if uint32(b+-8192) <= 4351 {
		o = b<<1 + 22071008
		goto e
	}
	if uint32(b-19968) <= 20991 {
		o = b<<1 + 22056160
		goto e
	}
	N = *(*int32)(unsafe.Add(a, _consts[14]))
	if uint32(b) < uint32(N) {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, _consts[15]))
	if uint32(ai) <= uint32(b) {
		goto h
	}
	o = (b-N)<<1 + 22138080
e:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	P = 32640
	if uint32(P) < uint32((O+P)&65535) {
		e = O
		goto f
	}
h:
	if b <= 65339 {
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
	if b == 65340 {
		goto s
	}
t:
	p = 22138544
	q = 1
u:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if aj == b {
		goto v
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(p+2))))
	if b == ak {
		V = q
		goto i
	}
	Q = q + 2
	if Q != 95 {
		p = p + 4
		q = Q
		goto u
	}
	f = 22139072
	g = 3
w:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if al == b {
		goto x
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(f+2))))
	if b == am {
		goto y
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(f+4))))
	if b == an {
		goto z
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(f+6))))
	if b == ao {
		k = g
		goto b
	}
	R = g + 4
	if R != 379 {
		f = f + 8
		g = R
		goto w
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	Fn3932(m, b, 2758, l2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto g
	}
	B = A << 1
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(B) <= uint32(r-s) {
		h = s
		i = r
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	X = 1
	Y = r - W - 16
	Z = int32(uint32(Y) >> (uint(X) % 32))
	if uint32(B) < uint32(Z) {
		goto B
	}
	aa = B
C:
	ab = aa + Y
	C = Fn9502(m, W, X, ab, 17)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto g
	}
	if C == 0 {
		t = s
		u = r
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = C
	ac = 16
	ad = C + ac
	h = ad + (s - ar) - ac
	i = ab + ad
c:
	if A != 0 {
		z = z + 4
		L = A
		c = h
		j = i
		goto m
	}
	t = h
	u = i
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	return
k:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	E = 1
	F = l - D - 16
	G = int32(uint32(F) >> (uint(E) % 32))
	if uint32(v) < uint32(G) {
		goto D
	}
	H = v
E:
	I = H + F
	w = Fn9502(m, D, E, I, 17)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto g
	}
	if w == 0 {
		t = n
		u = l
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = w
	J = 16
	K = w + J
	x = K + (n - ag) - J
	y = I + K
	goto l
D:
	H = G
	goto E
g:
	return
n:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ah)
	h = c + 1
	i = j
	goto c
j:
	h = c + 2
	i = j
	goto c
a:
	ae = 128
	at = d | ae
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(at)
	au = int32(uint32(d)>>8) | ae
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(au)
	goto j
F:
	if 255 < uint32(e) {
		d = e
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(e)
	as = 142
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(as)
	goto j
f:
	if uint32(e-32896) <= 4294934400 {
		goto A
	}
	if 127 < uint32(e) {
		goto F
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e)
	h = c + 1
	i = j
	goto c
i:
	e = V + 11553
	goto f
G:
	d = 8514
	goto a
p:
	d = 8561
	goto a
q:
	d = 8562
	goto a
r:
	d = 8780
	goto a
b:
	S = 65535
	T = 94
	U = base.I32_div_u_s(k&S, T)
	e = (k - U*T + U<<8 + 31009) & S
	goto f
y:
	k = g - 2
	goto b
z:
	k = g - 1
	goto b
s:
	d = 8512
	goto a
o:
	if b == 165 {
		goto H
	}
	if b == 8741 {
		goto G
	}
	if b != 65293 {
		goto t
	}
	d = 8541
	goto a
H:
	d = 8559
	goto a
v:
	V = q - 1
	goto i
x:
	k = g - 3
	goto b
B:
	aa = Z
	goto C
}
func Fn3793(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, b, i, y, z, A, B, l, n, j, h, f, k, o, p int32
	var C, D, E, F, q, G, H, I, J, r, K, L, N, O, s, P int32
	var Q, R, S, t, T, U, V, W, d, c, X, Y, Z, aa, ab, ac int32
	var ad, ae, u, af, ag, ah, v, ai, aj, ak, e, g, al int32
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < 0 {
		goto k
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch b & 15 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	default:
	}
a:
	e = 0
e:
	g = e
f:
	al = m.G0
	m.G0 = al + 32
	return g
k:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if uint32(l0) <= 127 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(l0-161) <= 62 {
		goto s
	}
	v = -1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aj = m.T0[u].(func(*base.Module, int32, int32) int32)(m, v, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	if aj < 0 {
		e = v
		goto e
	}
	goto a
b:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Z = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	if 0 <= Z {
		goto a
	}
	g = -1
	goto f
t:
	c = 65506
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d
	goto a
u:
	d = b + 1
	goto d
q:
	if l0&-9 == 66 {
		d = 0
		goto d
	}
	if l0 == 73 {
		d = 32
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b & -16
	t = -1
	T = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = m.T0[U].(func(*base.Module, int32, int32) int32)(m, t, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if 0 <= V {
		goto a
	}
	e = t
	goto e
p:
	if l0&-3 == 64 {
		d = 128
		goto d
	}
	if l0 == 63 {
		d = 160
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b & -16
	s = -1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, s, P)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	if 0 <= R {
		goto a
	}
	e = s
	goto e
o:
	if l0&-3 == 64 {
		d = 128
		goto d
	}
	if l0 == 40 {
		d = b + 1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b & -16
	r = -1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, r, K)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if 0 <= N {
		goto a
	}
	e = r
	goto e
n:
	switch l0 - 36 {
	case 0:
		goto u
	default:
	case 4:
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b & -16
	q = -1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, q, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	if 0 <= I {
		goto a
	}
	e = q
	goto e
m:
	l = b & -16
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = l
	if uint32(l0-33) <= 93 {
		goto w
	}
	p = -1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, p, C)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if 0 <= E {
		goto a
	}
	e = p
	goto e
l:
	if l0 == 27 {
		d = b + 2
		goto d
	}
	i = l0 - 33
	if 62 < uint32(i) {
		goto i
	}
	if b != 32 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l0+65344, y)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if 0 <= A {
		goto a
	}
	g = -1
	goto f
i:
	if b != 128 {
		goto x
	}
	if 94 < uint32(i) {
		goto g
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	d = b + 1
	goto d
c:
	return 0
x:
	if 94 < uint32(i) {
		goto g
	}
	if b == 160 {
		goto y
	}
	goto g
w:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = l0 + n*94
	if l == 128 {
		goto z
	}
	if 19 < uint32(n-33) {
		goto A
	}
	c = j + 54209
	goto b
z:
	h = j - 3135
	f = j - 3102
	if f <= 170 {
		goto B
	}
	if 93 < uint32(f-1161) {
		goto h
	}
	k = f<<1 + 22136222
j:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if o != 0 {
		c = o
		goto b
	}
C:
	c = -1
	goto b
h:
	if uint32(h) <= 7807 {
		k = h<<1 + 22055104
		goto j
	}
	if 375 < uint32(f-8305) {
		goto C
	}
	k = f<<1 + 22122462
	goto j
D:
	if h == 137 {
		goto t
	}
	goto h
B:
	switch h - 31 {
	case 0:
		c = 65340
		goto b
	case 1:
		goto E
	case 2:
		goto F
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48:
		goto h
	case 29:
		goto G
	case 49:
		goto H
	case 50:
	default:
		goto D
	}
	c = 65505
	goto b
H:
	c = 65504
	goto b
G:
	c = 65293
	goto b
F:
	c = 8741
	goto b
E:
	c = 65374
	goto b
A:
	c = -1
	goto b
v:
	d = b + 3
	goto d
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, l0, ab)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	if 0 <= ad {
		goto a
	}
	g = -1
	goto f
s:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ag = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l0+65216, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	if 0 <= ag {
		goto a
	}
	g = -1
	goto f
}
func Fn3809(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, V, W, b, c, X, Y, Z, aa, ab, ac, ad, u, i, j, v int32
	var w, x, y, z, A, B, k, C, g, l, D, E, F, n, ae, af int32
	var ag, ah, o, ai, aj, ak, al, am, G, an, ao, ap, aq, ar, H, I int32
	var h, J, as, K, L, at, au, av, aw, f, ax, N, O, p, q, ay int32
	var r, P, az, aA, aB, Q, aC, R, aD, S, aE, aF, aG, s, T, aH int32
	var aI, aJ, U, aK, t, e, aL int32
	d = l0
	V = m.G0
	m.G0 = V - 32
	W = m.G0
	if W < 0 {
		goto m
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if c == 0 {
		goto n
	}
	if d == 59 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c + 1
	*(*uint8)(unsafe.Add(a, uint32(c+b))) = uint8(d)
	f = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ax = Fn27941(m, 22722448, d, 64)
	a = m.M
	if ax == 0 {
		goto f
	}
	if f == 15 {
		goto f
	}
	if d != 35 {
		goto a
	}
	if f <= 2 {
		goto a
	}
	p = f
	q = 0
g:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(p+b))) = uint8(ay)
	r = b
p:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = P - 1
	if P == 0 {
		goto q
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Q = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, az, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if Q == 0 {
		r = r + 1
		goto p
	}
	t = Q
h:
	e = t
c:
	aL = m.G0
	m.G0 = aL + 32
	return e
m:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	t = 0
	goto h
n:
	if d == 38 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aa = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, d, Y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if 0 <= aa {
		goto a
	}
	e = -1
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
	X = 38
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(X)
	goto a
b:
	return 0
e:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = S + 1
	aE = 59
	*(*uint8)(unsafe.Add(a, uint32(S+b))) = uint8(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(b+aF))) = uint8(aG)
	s = b
s:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = T - 1
	if T == 0 {
		goto i
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, aH, aI)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if U == 0 {
		s = s + 1
		goto s
	}
	t = U
	goto h
o:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ac == 35 {
		goto t
	}
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c+b))) = uint8(H)
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	if I == H {
		goto e
	}
	h = 22052788
	J = I
u:
	as = Fn27948(m, b+1, J)
	a = m.M
	if as != 0 {
		goto v
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if L == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	av = m.T0[au].(func(*base.Module, int32, int32) int32)(m, L, at)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av < 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto a
t:
	if c < 3 {
		goto d
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ad|32 != 120 {
		goto x
	}
	if c == 3 {
		goto y
	}
	A = 3
	B = 0
	k = b + A
	C = c - A
z:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if uint32((g-48)&255) < 10 {
		l = -48
		goto j
	}
	if uint32((g-65)&255) < 6 {
		l = -55
		goto j
	}
	if 5 < uint32((g-97)&255) {
		goto d
	}
	l = -87
j:
	D = g + l + B<<4
	E = 1
	F = C - E
	if F != 0 {
		B = D
		k = k + E
		C = F
		goto z
	}
	n = D
A:
	if uint32(n) < 1114112 {
		goto B
	}
d:
	if c <= 0 {
		goto k
	}
y:
	o = 0
C:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(o+b))))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	al = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, ai, aj)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if 0 <= al {
		goto D
	}
	e = -1
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto a
k:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, 59, ao)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if 0 <= aq {
		goto l
	}
	e = -1
	goto c
B:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, n, ae)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if 0 <= ag {
		goto l
	}
	e = -1
	goto c
x:
	u = 2
	i = 0
	j = b + u
	v = c - u
E:
	if 429496729 < uint32(i) {
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 9 < uint32((w-48)&255) {
		goto d
	}
	x = 1
	y = i*10 + w - 48
	z = v - x
	if z != 0 {
		i = y
		j = j + x
		v = z
		goto E
	}
	n = y
	goto A
D:
	G = o + 1
	an = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if G < an {
		o = G
		goto C
	}
	goto k
v:
	K = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if K != 0 {
		h = h + 8
		J = K
		goto u
	}
	goto e
w:
	e = -1
	goto c
f:
	if d != 38 {
		p = f
		q = 0
		goto g
	}
	N = 1
	O = f - N
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = O
	p = O
	q = N
	goto g
q:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = R
	if q == R {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
	aD = 38
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aD)
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto a
	goto i
}
func Fn3895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, q, r, k, s, t, u, v, w, x, y, z, d, c, A, o int32
	var p, B, C, D, E, h, l, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, f, i int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, j, n, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, b, g, a2 int32
	e = 0
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < e {
		goto g
	}
	if uint32(l0) <= 127 {
		goto h
	}
	if uint32(l0) < 65536 {
		goto i
	}
	if uint32(l0) <= 1114111 {
		goto j
	}
	y = Fn3927(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = y >> 31
e:
	a2 = m.G0
	m.G0 = a2 + 32
	return g
g:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch A - 1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c == 0 {
		goto n
	}
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, 43, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D < 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
c:
	b = 0
b:
	g = b
	goto e
h:
	k = 1
	if uint32(l0&95-65) < 26 {
		d = k
		c = e
		goto d
	}
	if uint32(l0-47) < 11 {
		d = k
		c = e
		goto d
	}
	if l0 == 0 {
		d = k
		c = e
		goto d
	}
	if l0 == 45 {
		d = k
		c = e
		goto d
	}
	d = 0
	c = base.B2i32(l0 != 32) & base.B2i32(l0&123 != 9) & base.B2i32(l0 != 10) & base.B2i32(uint32(l0-42) < 4294967293) & base.B2i32(l0&125 != 44) & base.B2i32(l0 != 58) & base.B2i32(l0 != 63)
	goto d
i:
	d = e
	c = 1
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, int32(uint32(l0)>>10)+-64|55296, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t < 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l0&1023|56320, l1)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		g = w >> 31
		goto e
	}
a:
	return 0
p:
	g = -1
	goto e
m:
	j = -1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>12)&63)+uint32(_consts[17]))))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aI = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, aF, aG)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI < 0 {
		b = j
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>6)&63)+uint32(_consts[17]))))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aN = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, aK, aL)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN < 0 {
		b = j
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(n&63)+uint32(_consts[17]))))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aS = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, aP, aQ)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS < 0 {
		b = j
		goto b
	}
	if c == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
	goto c
l:
	f = -1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>14)&63)+uint32(_consts[17]))))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, ad, ae)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag < 0 {
		b = f
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>8)&63)+uint32(_consts[17]))))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	al = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, ai, aj)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al < 0 {
		b = f
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>2)&63)+uint32(_consts[17]))))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, an, ao)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq < 0 {
		b = f
		goto b
	}
	if c == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 3
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = i<<16&196608 | l0
	goto c
k:
	h = -1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>10)&63)+uint32(_consts[17]))))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, F, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I < 0 {
		b = h
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>4)&63)+uint32(_consts[17]))))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	O = m.T0[N].(func(*base.Module, int32, int32) int32)(m, K, L)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O < 0 {
		b = h
		goto b
	}
	if c == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l<<16&983040 | l0
	goto c
n:
	B = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 0 <= B {
		goto c
	}
	g = -1
	goto e
o:
	g = -1
	goto e
s:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l<<2&60)+uint32(_consts[17]))))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, Q, R)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T < 0 {
		b = h
		goto b
	}
	if d != 0 {
		goto t
	}
u:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, l0, Z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab < 0 {
		b = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto c
t:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, 45, V)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X < 0 {
		b = h
		goto b
	}
	goto u
r:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i<<4&48)+uint32(_consts[17]))))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	av = m.T0[au].(func(*base.Module, int32, int32) int32)(m, as, at)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av < 0 {
		b = f
		goto b
	}
	if d != 0 {
		goto v
	}
w:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aD = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, aB)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD < 0 {
		b = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto c
v:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, 45, ax)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az < 0 {
		b = f
		goto b
	}
	goto w
q:
	if d != 0 {
		goto x
	}
f:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a0 = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, l0, aY)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 < 0 {
		b = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto c
x:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aW = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, 45, aU)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW < 0 {
		b = j
		goto b
	}
	goto f
	goto f
}
func Fn3903(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, p, q, r, s, t, u, v, w, x, y, c, z, l, n, o int32
	var A, B, C, D, E, F, G, H, e, j, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, d, g, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, f, k, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, b, h, bh int32
	i = 0
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < i {
		goto g
	}
	if l0 == 38 {
		c = i
		goto d
	}
	if l0 == 0 {
		c = i
		goto d
	}
	if uint32(l0-32) < 95 {
		c = i
		goto d
	}
	if uint32(l0) < 65536 {
		c = 1
		goto d
	}
	if uint32(l0) <= 2097151 {
		goto h
	}
	x = Fn3927(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = x >> 31
e:
	bh = m.G0
	m.G0 = bh + 32
	return h
g:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch z - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c == 0 {
		goto l
	}
	G = m.T0[n].(func(*base.Module, int32, int32) int32)(m, 38, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
c:
	b = 0
b:
	h = b
	goto e
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, int32(uint32(l0)>>10)+-64|55296, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s < 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l0&1023|56320, l1)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		h = v >> 31
		goto e
	}
a:
	return 0
n:
	h = -1
	goto e
k:
	f = -1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>12)&63)+uint32(_consts[18]))))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aT = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, aQ, aR)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT < 0 {
		b = f
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&63)+uint32(_consts[18]))))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aY = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, aV, aW)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY < 0 {
		b = f
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(k&63)+uint32(_consts[18]))))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a3 = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, a0, a1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 < 0 {
		b = f
		goto b
	}
	if c == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
	goto c
j:
	d = -1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>14)&63)+uint32(_consts[18]))))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = m.T0[am].(func(*base.Module, int32, int32) int32)(m, ak, al)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an < 0 {
		b = d
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>8)&63)+uint32(_consts[18]))))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	as = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, ap, aq)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as < 0 {
		b = d
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>2)&63)+uint32(_consts[18]))))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ax = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, au, av)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax < 0 {
		b = d
		goto b
	}
	if c == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 3
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = g<<16&196608 | l0
	goto c
i:
	e = -1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>10)&63)+uint32(_consts[18]))))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, I, J)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L < 0 {
		b = e
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>4)&63)+uint32(_consts[18]))))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, O, P)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R < 0 {
		b = e
		goto b
	}
	if c == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = j<<16&983040 | l0
	goto c
l:
	o = -1
	A = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A < 0 {
		b = o
		goto b
	}
	if l0 != 38 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, 45, C)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if 0 <= E {
		goto c
	}
	b = o
	goto b
m:
	h = -1
	goto e
q:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j<<2&60)+uint32(_consts[18]))))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = m.T0[V].(func(*base.Module, int32, int32) int32)(m, T, U)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W < 0 {
		b = e
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aa = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, 45, Y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa < 0 {
		b = e
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, l0, ac)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae < 0 {
		b = e
		goto b
	}
	if l0 == 38 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto c
r:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, 45, ag)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai < 0 {
		b = e
		goto b
	}
	goto s
p:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g<<4&48)+uint32(_consts[18]))))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aC = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, az, aA)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC < 0 {
		b = d
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aG = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, 45, aE)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG < 0 {
		b = d
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aK = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, l0, aI)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK < 0 {
		b = d
		goto b
	}
	if l0 == 38 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto c
t:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aO = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, 45, aM)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO < 0 {
		b = d
		goto b
	}
	goto u
o:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a7 = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, 45, a5)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 < 0 {
		b = f
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bb = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, l0, a9)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb < 0 {
		b = f
		goto b
	}
	if l0 == 38 {
		goto v
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto c
v:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bf = m.T0[be].(func(*base.Module, int32, int32) int32)(m, 45, bd)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf < 0 {
		b = f
		goto b
	}
	goto f
	goto f
}
func Fn4174(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var dg, b, dh, di, r, F, dj, g, dk, at, n, dl, au, G, av, dm int32
	var dn, do, q, aw, k, dp, H, ax, ay, az, aA, dq, dr, ds, dt, aB int32
	var du, dv, I, aC, aD, aE, aF, dw, dx, dy, dz, dA, dB, dC, l, dD int32
	var J, dE, dF, dG, dH, dI, dJ, dK, j, aG, K, aH, L, aI, aJ, aK int32
	var aL, aM, N, e, dL, aN, dM, aO, dN, aP, dO, aQ, dP, aR, dQ, aS int32
	var dR, aT, dS, aU, dT, aV, dU, aW, dV, aX, dW, aY, dX, aZ, dY, a0 int32
	var dZ, a1, d0, O, a2, a3, a4, a5, a6, a7, a8, P, s, o, t, u int32
	var a9, c, ba, bb, d1, bc, d2, bd, d3, be, d4, bf, d5, bg, d6, bh int32
	var d7, bi, d8, bj, d9, bk, ea, bl, eb, bm, ec, bn, ed, bo, ee, bp int32
	var ef, bq, eg, v, Q, br, bs, w, R, S, x, bt, T, bu, bv, bw int32
	var bx, by, eh, U, bz, bA, bB, V, W, h, bC, bD, ei, bE, ej, bF int32
	var ek, bG, el, bH, em, bI, en, bJ, eo, bK, ep, X, bL, bM, Y, Z int32
	var bN, eq, er, bO, bP, aa, bQ, ab, ac, bR, bS, ad, bT, bU, bV, bW int32
	var bX, ae, f, es, bY, et, bZ, eu, b0, ev, b1, ew, b2, ex, b3, ey int32
	var b4, ez, b5, eA, b6, eB, b7, eC, b8, eD, b9, eE, ca, eF, cb, eG int32
	var cc, eH, af, cd, ce, cf, cg, ch, ci, cj, ag, y, p, z, A, ck int32
	var d, cl, cm, eI, cn, eJ, co, eK, cp, eL, cq, eM, cr, eN, cs, eO int32
	var ct, eP, cu, eQ, cv, eR, cw, eS, cx, eT, cy, eU, cz, eV, cA, eW int32
	var cB, eX, B, ah, cC, cD, C, ai, aj, D, cE, ak, cF, cG, cH, cI int32
	var cJ, eY, al, cK, cL, cM, am, an, i, cN, cO, eZ, cP, e0, cQ, e1 int32
	var cR, e2, cS, e3, cT, e4, cU, e5, cV, e6, ao, cW, cX, ap, aq, cY int32
	var e7, e8, cZ, c0, c1, c2, ar, c3, e9, fa, E, c4, c5, c6, c7, fb int32
	var fc, fd, fe, ff, fg, c8, fh, fi, fj, fk, as, c9, fl, fm, fn, fo int32
	var fp, da, fq, fr, fs, db, dc, dd, de, df, ft, fu, fv, fw, fx, fy int32
	var fz int32
	var fA, fB, fC, fD int64
	_, _, _, _, _ = dB, e9, fi, fm, fx
	dg = m.G0
	b = dg - 176
	m.G0 = b
	dh = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if dh != 0 {
		goto b
	}
	di = *(*int32)(unsafe.Add(a, _consts[20]))
	r = Fn27955(m, di)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	dj = *(*int32)(unsafe.Add(a, uint32(F)+12))
	g = Fn9485(m, r+dj+38)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[20]))
	if r != 0 {
		goto i
	}
j:
	n = r + g
	dl = 47
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(dl)
	fA = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(n)+1)) = fA
	fB = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(n)+9)) = fB
	fC = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(n)+17)) = fC
	fD = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(n)+25)) = fD
	au = n + 33
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if G != 0 {
		goto k
	}
l:
	av = au + G
	dm = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	*(*uint8)(unsafe.Add(a, uint32(av)+4)) = uint8(dm)
	dn = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(av))) = dn
	do = Fn27955(m, at)
	a = m.M
	q = do + g
m:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aw != 47 {
		goto n
	}
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aB)
	du = Fn27746(m, g, 448)
	a = m.M
	dv = 47
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dv)
	if aB <= du {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, _consts[27]))
	if I != 20 {
		goto o
	}
d:
	q = q + 1
	goto m
b:
	m.G0 = b + 176
	return
a:
	return
i:
	base.MemoryCopy(m, g, at, r)
	goto j
k:
	base.MemoryCopy(m, au, F+16, G)
	goto l
c:
	Fn9438(m, g)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	goto b
p:
	dA = Fn12060(m, k, 2)
	a = m.M
	if dA != 0 {
		goto q
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	l = Fn9485(m, dC)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	J = Fn9477(m, 4096)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 17519171600384
	*(*int64)(unsafe.Add(a, uint32(J))) = 94489280513
	*(*int32)(unsafe.Add(a, _consts[28])) = J
	Fn4230(m)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if l1 == 0 {
		goto r
	}
	Fn4175(m, l0, b+72, l)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
s:
	Fn11312(m, 25543944)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[28]))
	aG = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	aH = 0
	if 5552 <= uint32(K) {
		goto t
	}
	s = l
	o = K
	t = aH
	u = aG
u:
	if o != 0 {
		goto v
	}
	bO = t
	bP = u
w:
	aa = bO<<16 | bP
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aa
	bQ = 16
	ab = j + bQ
	ac = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bR = int32(uint32(aa) >> (uint(bQ) % 32))
	bS = aa & 65535
	if 5552 <= uint32(ac) {
		goto x
	}
	y = ab
	p = ac
	z = bR
	A = bS
y:
	if p != 0 {
		goto z
	}
	cZ = z
	c0 = A
A:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cZ<<16 | c0
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l
	ar = 72
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + ar
	c3 = Fn12019(m, k, b+144, 3)
	a = m.M
	if c3 != c2+c1+ar {
		goto B
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if fo&64 != 0 {
		goto e
	}
	fp = *(*int32)(unsafe.Add(a, uint32(j)))
	da = fp - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = da
	if da != 0 {
		goto e
	}
	Fn9438(m, j)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
e:
	Fn9438(m, l)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	fs = Fn12060(m, k, 8)
	a = m.M
	if fs != 0 {
		goto C
	}
D:
	fx = Fn12021(m, k)
	a = m.M
	Fn9438(m, g)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto b
o:
	aC = *(*int32)(unsafe.Add(a, _consts[29]))
	if aC == 0 {
		goto E
	}
	aE = aC
F:
	if uint32(I) <= 76 {
		goto G
	}
	aF = 0
H:
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<1)+uint32(_consts[30]))))
	dx = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	dy = Fn27816(m, dw+24457136, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	Fn4139(m, 2, 9313517, b - -64)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto c
n:
	if aw != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 384
	k = Fn12033(m, g, 335564800, b+48)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if 0 <= k {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, _consts[27]))
	if H == 20 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, _consts[29]))
	if ax == 0 {
		goto I
	}
	az = ax
J:
	if uint32(H) <= 76 {
		goto K
	}
	aA = 0
L:
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<1)+uint32(_consts[30]))))
	dr = *(*int32)(unsafe.Add(a, uint32(az)+20))
	ds = Fn27816(m, dq+24457136, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn4139(m, 2, 9313568, b)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto c
I:
	ay = 25709480
	*(*int32)(unsafe.Add(a, _consts[29])) = ay
	az = ay
	goto J
K:
	aA = H
	goto L
E:
	aD = 25709480
	*(*int32)(unsafe.Add(a, _consts[29])) = aD
	aE = aD
	goto F
G:
	aF = I
	goto H
q:
	dB = Fn12021(m, k)
	a = m.M
	goto c
r:
	dG = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+264)) = uint8(dG)
	Fn4175(m, l0, b+72, l)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+264)) = uint8(dI)
	goto s
t:
	L = l
	aI = K
	aJ = aH
	aK = aG
M:
	aL = aJ
	aM = aK
	N = -5552
N:
	e = L + N
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[31]))))
	aN = aM + dL
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[32]))))
	aO = aN + dM
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[33]))))
	aP = aO + dN
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[34]))))
	aQ = aP + dO
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[35]))))
	aR = aQ + dP
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[36]))))
	aS = aR + dQ
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[37]))))
	aT = aS + dR
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[38]))))
	aU = aT + dS
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[39]))))
	aV = aU + dT
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[40]))))
	aW = aV + dU
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[41]))))
	aX = aW + dV
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[42]))))
	aY = aX + dW
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[43]))))
	aZ = aY + dX
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[44]))))
	a0 = aZ + dY
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[45]))))
	a1 = a0 + dZ
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[46]))))
	O = a1 + d0
	a2 = aN + aL + aO + aP + aQ + aR + aS + aT + aU + aV + aW + aX + aY + aZ + a0 + a1 + O
	a3 = N + 16
	if a3 != 0 {
		aL = a2
		aM = O
		N = a3
		goto N
	}
	a4 = 65521
	a5 = base.I32_rem_u_s(a2, a4)
	a6 = base.I32_rem_u_s(O, a4)
	a7 = 5552
	a8 = L + a7
	P = aI - a7
	if 5551 < uint32(P) {
		L = a8
		aI = P
		aJ = a5
		aK = a6
		goto M
	}
	s = a8
	o = P
	t = a5
	u = a6
	goto u
v:
	if uint32(o) < 16 {
		goto O
	}
	a9 = s + o&8176
	c = s
	ba = t
	bb = u
P:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bc = bb + d1
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	bd = bc + d2
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	be = bd + d3
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	bf = be + d4
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	bg = bf + d5
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	bh = bg + d6
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	bi = bh + d7
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	bj = bi + d8
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	bk = bj + d9
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	bl = bk + ea
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	bm = bl + eb
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	bn = bm + ec
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	bo = bn + ed
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	bp = bo + ee
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	bq = bp + ef
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(c+15))))
	v = bq + eg
	Q = bc + ba + bd + be + bf + bg + bh + bi + bj + bk + bl + bm + bn + bo + bp + bq + v
	br = c + 16
	if br != a9 {
		c = br
		ba = Q
		bb = v
		goto P
	}
	bs = o & 15
	if bs == 0 {
		Y = Q
		Z = v
		goto f
	}
	w = bs
	R = Q
	S = v
	x = a9
Q:
	bt = w & 7
	if bt == 0 {
		goto R
	}
	T = x
	bu = R
	bv = S
	bw = bt
S:
	bx = 1
	by = T + bx
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	U = bv + eh
	bz = U + bu
	bA = bw - bx
	if bA != 0 {
		T = by
		bu = bz
		bv = U
		bw = bA
		goto S
	}
	bB = by
	V = bz
	W = U
T:
	if uint32(w) < 8 {
		Y = V
		Z = W
		goto f
	}
	h = bB
	bC = V
	bD = W
U:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bE = bD + ei
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	bF = bE + ej
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	bG = bF + ek
	el = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	bH = bG + el
	em = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	bI = bH + em
	en = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	bJ = bI + en
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(h+6))))
	bK = bJ + eo
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(h+7))))
	X = bK + ep
	bL = X + (bK + (bJ + (bI + (bH + (bG + (bF + (bC + bE)))))))
	bM = h + 8
	if bM != w+x {
		h = bM
		bC = bL
		bD = X
		goto U
	}
	Y = bL
	Z = X
f:
	bN = 65521
	eq = base.I32_rem_u_s(Z, bN)
	er = base.I32_rem_u_s(Y, bN)
	bO = er
	bP = eq
	goto w
O:
	w = o
	R = t
	S = u
	x = s
	goto Q
R:
	bB = x
	V = R
	W = S
	goto T
x:
	ad = ab
	bT = ac
	bU = bR
	bV = bS
V:
	bW = bU
	bX = bV
	ae = -5552
W:
	f = ad + ae
	es = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[31]))))
	bY = bX + es
	et = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[32]))))
	bZ = bY + et
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))))
	b0 = bZ + eu
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[34]))))
	b1 = b0 + ev
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[35]))))
	b2 = b1 + ew
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[36]))))
	b3 = b2 + ex
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[37]))))
	b4 = b3 + ey
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[38]))))
	b5 = b4 + ez
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[39]))))
	b6 = b5 + eA
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[40]))))
	b7 = b6 + eB
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))))
	b8 = b7 + eC
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[42]))))
	b9 = b8 + eD
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[43]))))
	ca = b9 + eE
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[44]))))
	cb = ca + eF
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[45]))))
	cc = cb + eG
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[46]))))
	af = cc + eH
	cd = bY + bW + bZ + b0 + b1 + b2 + b3 + b4 + b5 + b6 + b7 + b8 + b9 + ca + cb + cc + af
	ce = ae + 16
	if ce != 0 {
		bW = cd
		bX = af
		ae = ce
		goto W
	}
	cf = 65521
	cg = base.I32_rem_u_s(cd, cf)
	ch = base.I32_rem_u_s(af, cf)
	ci = 5552
	cj = ad + ci
	ag = bT - ci
	if 5551 < uint32(ag) {
		ad = cj
		bT = ag
		bU = cg
		bV = ch
		goto V
	}
	y = cj
	p = ag
	z = cg
	A = ch
	goto y
z:
	if uint32(p) < 16 {
		goto X
	}
	ck = y + p&8176
	d = y
	cl = z
	cm = A
Y:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cn = cm + eI
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	co = cn + eJ
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	cp = co + eK
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	cq = cp + eL
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	cr = cq + eM
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	cs = cr + eN
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	ct = cs + eO
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	cu = ct + eP
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	cv = cu + eQ
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	cw = cv + eR
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(d+10))))
	cx = cw + eS
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(d+11))))
	cy = cx + eT
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	cz = cy + eU
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	cA = cz + eV
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(d+14))))
	cB = cA + eW
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(d+15))))
	B = cB + eX
	ah = cn + cl + co + cp + cq + cr + cs + ct + cu + cv + cw + cx + cy + cz + cA + cB + B
	cC = d + 16
	if cC != ck {
		d = cC
		cl = ah
		cm = B
		goto Y
	}
	cD = p & 15
	if cD == 0 {
		ap = ah
		aq = B
		goto g
	}
	C = cD
	ai = ah
	aj = B
	D = ck
Z:
	cE = C & 7
	if cE == 0 {
		goto aa
	}
	ak = D
	cF = ai
	cG = aj
	cH = cE
ab:
	cI = 1
	cJ = ak + cI
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	al = cG + eY
	cK = al + cF
	cL = cH - cI
	if cL != 0 {
		ak = cJ
		cF = cK
		cG = al
		cH = cL
		goto ab
	}
	cM = cJ
	am = cK
	an = al
ac:
	if uint32(C) < 8 {
		ap = am
		aq = an
		goto g
	}
	i = cM
	cN = am
	cO = an
ad:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	cP = cO + eZ
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	cQ = cP + e0
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	cR = cQ + e1
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	cS = cR + e2
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	cT = cS + e3
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	cU = cT + e4
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	cV = cU + e5
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	ao = cV + e6
	cW = ao + (cV + (cU + (cT + (cS + (cR + (cQ + (cN + cP)))))))
	cX = i + 8
	if cX != C+D {
		i = cX
		cN = cW
		cO = ao
		goto ad
	}
	ap = cW
	aq = ao
g:
	cY = 65521
	e7 = base.I32_rem_u_s(aq, cY)
	e8 = base.I32_rem_u_s(ap, cY)
	cZ = e8
	c0 = e7
	goto A
X:
	C = p
	ai = z
	aj = A
	D = y
	goto Z
aa:
	cM = D
	am = ai
	an = aj
	goto ac
B:
	e9 = 25709124
	fa = *(*int32)(unsafe.Add(a, _consts[27]))
	if c3 != -1 {
		goto ae
	}
	E = fa
af:
	*(*int32)(unsafe.Add(a, _consts[27])) = E
	c4 = *(*int32)(unsafe.Add(a, _consts[29]))
	if c4 == 0 {
		goto ag
	}
	c6 = c4
ah:
	if uint32(E) <= 76 {
		goto ai
	}
	c7 = 0
aj:
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(c7<<1)+uint32(_consts[30]))))
	fc = *(*int32)(unsafe.Add(a, uint32(c6)+20))
	fd = Fn27816(m, fb+24457136, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	Fn4139(m, 2, 9312946, b+32)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ff&64 != 0 {
		goto h
	}
	fg = *(*int32)(unsafe.Add(a, uint32(j)))
	c8 = fg - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = c8
	if c8 != 0 {
		goto h
	}
	Fn9438(m, j)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
h:
	fi = Fn12021(m, k)
	a = m.M
	Fn9438(m, l)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	fk = m.G0
	as = fk - 16
	m.G0 = as
	c9 = Fn27732(m, g, as+12, 25709156, 25709160, 1)
	a = m.M
	if c9 == -1 {
		goto ak
	}
	fl = *(*int32)(unsafe.Add(a, _consts[47]))
	fm = Fn27728(m, c9, fl)
	a = m.M
al:
	m.G0 = as + 16
	Fn9438(m, g)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto b
ae:
	E = 6
	goto af
ag:
	c5 = 25709480
	*(*int32)(unsafe.Add(a, _consts[29])) = c5
	c6 = c5
	goto ah
ai:
	c7 = E
	goto aj
ak:
	*(*int32)(unsafe.Add(a, _consts[27])) = 44
	goto al
C:
	db = *(*int32)(unsafe.Add(a, _consts[27]))
	dc = *(*int32)(unsafe.Add(a, _consts[29]))
	if dc == 0 {
		goto am
	}
	de = dc
an:
	if uint32(db) <= 76 {
		goto ao
	}
	df = 0
ap:
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(df<<1)+uint32(_consts[30]))))
	fu = *(*int32)(unsafe.Add(a, uint32(de)+20))
	fv = Fn27816(m, ft+24457136, fu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	Fn4139(m, 2, 9312985, b+16)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto D
am:
	dd = 25709480
	*(*int32)(unsafe.Add(a, _consts[29])) = dd
	de = dd
	goto an
ao:
	df = db
	goto ap
}
func Fn5211(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, Z, d, aa, ab, c, ac, ad, ae, af, ag, ah, ai, b, aj, A int32
	var ak, o, al, am, B, an, ao, p, ap, aq, C, ar, as, q, at, D int32
	var E, au, av, r, s, F, G, H, I, aw, ax, J, ay, az, K, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, t, e, i, aK, L, aL, N int32
	var aM, aN, aO, u, O, aP, aQ, aR, aS, P, aT, aU, aV, j, aW, Q int32
	var R, v, f, w, h, S, x, T, U, k, l, V, W, aX, aY, aZ int32
	var y, a0, a1, g, a2, a3, X, a4, z, a5, Y, a6 int32
	_, _ = ad, aU
	n = 0
	Z = m.G0
	d = Z - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aa == 8 {
		goto j
	}
k:
	ac = *(*int32)(unsafe.Add(a, _consts[48]))
	ad = Fn9980(m, ac, 8413189, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = d + 16
	return
m:
	ai = m.G0
	b = ai - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aj != 3 {
		goto n
	}
	o = l0 + 48
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if al == 4 {
		goto o
	}
	B = 1
	an = Fn9548(m, o, b+28, B)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		r = o
		s = B
		goto d
	}
p:
	p = l0 - -64
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ap == 4 {
		goto q
	}
	C = 2
	ar = Fn9548(m, p, b+24, C)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		r = p
		s = C
		goto d
	}
r:
	q = l0 + 80
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if at == 4 {
		goto s
	}
	E = 3
	au = Fn9548(m, q, b+20, E)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto t
	}
	r = q
	s = E
d:
	F = r
	G = s
	H = 9
u:
	I = 0
	Fn9525(m, H, G, I, I, F)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	t = -1
e:
	m.G0 = b + 32
	if t == -1 {
		goto v
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if aK&2 != 0 {
		goto w
	}
	aP = Fn5446(m, c, i, e)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if 0 <= aP {
		goto f
	}
	Fn9438(m, i)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
x:
	af = Fn5545(m, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if 0 <= af {
		goto m
	}
	Fn5012(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto l
j:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(ab-8)))
	if c != 0 {
		goto x
	}
	goto k
a:
	return
g:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ay < 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if az < 0 {
		goto h
	}
	if 0 <= J {
		goto y
	}
h:
	K = 0
	Fn8924(m, K, 2, 8777197, K)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	t = -1
	goto e
t:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	J = ax
	goto g
n:
	A = 3
	Fn9524(m, A, A)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	F = n
	G = n
	H = 1
	goto u
o:
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	goto p
q:
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aq
	goto r
s:
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	J = D
	goto g
y:
	Fn5440(m, b+8, 3, 9099178, 7)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5476(m, b+8, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn5476(m, b+8, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn5476(m, b+8, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d+4))) = aJ
	t = 0
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	Fn9438(m, i)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c)+120)))
	if P == 0 {
		goto z
	}
	if P&2 != 0 {
		goto i
	}
	j = Fn5458(m, c, d+12)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if j != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
w:
	L = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if L != 0 {
		goto C
	}
D:
	Fn11741(m, c+136, e)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+136))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+140))
	u = aO
	O = aN
E:
	if e != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = e + u
	goto f
C:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+144))
	N = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if uint32(e) < uint32(aL-N) {
		u = N
		O = L
		goto E
	}
	goto D
F:
	base.MemoryCopy(m, u+O, i, e)
	goto G
z:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aU = Fn5465(m, l0, l1, c, 0, aT)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
i:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = Fn5549(m, c)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(y))) = 3825
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+172)))
	*(*uint8)(unsafe.Add(a, uint32(y)+4)) = uint8(a1)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if a2 != 10 {
		goto H
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	if Y&65280 == 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = a6 + 1
	goto b
A:
	Q = 9121617
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if R == 0 {
		goto I
	}
	v = j + 1
	f = Q
	w = 6
	h = R
J:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != S {
		k = f
		l = h
		goto c
	}
	if S == 0 {
		k = f
		l = h
		goto c
	}
	if w == 0 {
		k = f
		l = h
		goto c
	}
	x = 1
	T = f + x
	U = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if U != 0 {
		v = v + x
		f = T
		w = w - x
		h = U
		goto J
	}
	k = T
	l = 0
c:
	V = k
	W = l
K:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	Fn9438(m, j)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if W-aX == 0 {
		goto i
	}
	goto B
I:
	V = Q
	W = 0
	goto K
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if X&65280 == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = a4 + 1
	goto b
}
func Fn5401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	B = Fn9542(m, j, A)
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
	D = Fn9542(m, l, C)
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
	aq = Fn9548(m, r, b+28, K)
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
	aw = Fn9548(m, t, b+24, P)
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
	Fn9525(m, ab, aa, 0, Z, Y)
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
	Fn9524(m, 2, 7)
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
	Fn5479(m, b+8, V)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto k
e:
	U = 8
	Fn5440(m, b+U, 2, 9097221, U)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn5481(m, b+8, k, l1, l4)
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
	G = Fn9542(m, o, F)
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
	Fn8924(m, S, 2, 8504050, S)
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
	J = Fn9542(m, p, I)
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
	O = Fn9542(m, s, N)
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
	Fn5440(m, b+8, base.B2i32(aA != 0)+T, 9097221, 8)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn5481(m, b+8, k, l1, l4)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn5479(m, b+8, n)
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
	Fn5479(m, b+8, i)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn5479(m, b+8, f)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5476(m, b+8, aK)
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
	Fn5441(m, b+8, 9112461, 4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn5476(m, b+8, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn5572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, b, n, af, i, z, ag, c, A, B, o, C, t, j, ah, ai int32
	var aj, ak, al, p, am, D, e, E, an, u, ao, F, k, G, d, ap int32
	var H, I, J, aq, K, ar, L, as, N, at, au, av, aw, O, ax, P int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, q, aM int32
	var aN, aO, aP, v, Q, aQ, R, S, T, w, f, x, l, U, y, V int32
	var W, r, s, X, Y, aR, Z, aa, aS, aT, ab, aU, aV, ac, aW, aX int32
	var aY, aZ, a0, a1, g, a2, ad, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, h int32
	ae = m.G0
	b = ae - 80
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	i = -1
	if n == 0 {
		h = i
		goto b
	}
	z = l1 + 16
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = base.I32_rem_u_s(ag, A)
	o = 0
	C = c
	t = A
i:
	j = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(B) < uint32(o) {
		p = t
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(ah+o) <= uint32(B) {
		p = t
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	aj = Fn5545(m, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	p = al
e:
	am = *(*int32)(unsafe.Add(a, uint32(j)+4))
	D = am + o
	if uint32(D) < uint32(p) {
		o = D
		C = j
		t = p
		goto i
	}
k:
	E = 0
	Fn8924(m, E, 2, 8838658, E)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	h = i
b:
	m.G0 = b + 80
	return h
l:
	u = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if u == 0 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)+12))
	F = u + 16
	k = ao
n:
	G = k + n
	d = Fn9485(m, G&-8+24)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	H = d + 16
	if k != 0 {
		goto o
	}
p:
	if n != 0 {
		goto q
	}
r:
	I = l2 + 16
	J = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if aq != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	K = Fn11410(m, 8819475, 22)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if K <= 0 {
		goto u
	}
	N = K
v:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	at = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	av = Fn5471(m, e, 0, b+68, 9013264, 8554164, b+32)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if O&64 != 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	P = ax - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto c
	}
	if O&128 != 0 {
		goto w
	}
	Fn9438(m, d)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
c:
	az = Fn11410(m, 8928169, 29)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto f
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aB == 1 {
		goto x
	}
y:
	ac = 0
	Fn8924(m, ac, 2, 8888941, ac)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn9438(m, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	h = i
	goto b
j:
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if e != 0 {
		goto l
	}
	goto k
a:
	return 0
m:
	F = 22812912
	k = 17
	goto n
o:
	base.MemoryCopy(m, H, F, k)
	goto p
q:
	base.MemoryCopy(m, k+H, z, n)
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = J
	*(*int32)(unsafe.Add(a, uint32(b+60))) = I
	goto t
u:
	L = 0
	Fn8924(m, L, 8, 8553716, L)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	N = 1440
	goto v
w:
	Fn27978(m, d)
	a = m.M
	goto c
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a0 = Fn5446(m, e, aZ, av)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if 0 <= a0 {
		goto z
	}
A:
	ad = 0
	Fn8924(m, ad, 2, 8596023, ad)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn9438(m, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	h = i
	goto b
x:
	aC = Fn11410(m, 8806324, 25)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = Fn5471(m, e, 0, b+76, 9028331, 9051863, b+16)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aI = Fn5446(m, e, aH, aF)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI < 0 {
		goto B
	}
	q = Fn5458(m, e, b+72)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9438(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if q != 0 {
		goto C
	}
D:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aP)
E:
	ab = 0
	Fn8924(m, ab, 2, 8917607, ab)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
g:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aV != 0 {
		goto f
	}
	goto y
C:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if v == aQ {
		goto F
	}
	aa = 1
G:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(base.B2i32(aa == 0))
	Fn9438(m, q)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aT != 0 {
		goto g
	}
	goto E
B:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9438(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto D
F:
	R = Q + 16
	if v == 0 {
		goto H
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if S == 0 {
		goto I
	}
	T = 1
	w = q + T
	f = R
	x = v - T
	l = S
J:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l != U {
		r = f
		s = l
		goto d
	}
	if U == 0 {
		r = f
		s = l
		goto d
	}
	if x == 0 {
		r = f
		s = l
		goto d
	}
	y = 1
	V = f + y
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if W != 0 {
		w = w + y
		f = V
		x = x - y
		l = W
		goto J
	}
	r = V
	s = 0
d:
	X = r
	Y = s
K:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	Z = Y - aR
L:
	aa = Z
	goto G
H:
	Z = 0
	goto L
I:
	X = R
	Y = 0
	goto K
M:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn9438(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a8 != 3 {
		goto h
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	if a9^20267|(ba^75) != 0 {
		goto h
	}
	Fn9438(m, g)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	h = 0
	goto b
z:
	g = Fn5458(m, e, b+76)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if g != 0 {
		goto M
	}
	goto A
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn8924(m, 0, 2, 8570799, b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn9438(m, g)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	h = i
	goto b
}
func Fn5836(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b7, d, B, c, b8, g, b9, aJ, ca, F, aK, aL, G, H, aM int32
	var aN, cb, aO, aP, aQ, aR, aS, aT, aU, e, f, aV, aW, cc, aX, aY int32
	var cd, aZ, a0, ce, a1, a2, cf, a3, a4, I, l, a5, cg, ch, ci, a6 int32
	var cj, C, ck, cl, cm, cn, b, co, a7, a8, Z, n, aa, o, ab, cp int32
	var cq, ac, a9, ba, bb, J, K, cr, cs, ct, bc, bd, ad, p, ae, q int32
	var af, cu, cv, ag, be, bf, bg, L, N, cw, cx, cy, bh, bi, bj, ah int32
	var r, ai, s, aj, cz, cA, ak, bk, bl, bm, O, P, cB, cC, cD, bn int32
	var bo, al, t, am, u, an, cE, cF, ao, bp, bq, br, Q, R, cG, cH int32
	var cI, bs, bt, bu, ap, v, aq, w, ar, cJ, cK, as, bv, bw, bx, S int32
	var T, cL, cM, cN, by, bz, at, x, au, y, av, cO, cP, aw, bA, bB int32
	var bC, U, V, cQ, cR, cS, bD, bE, ax, z, ay, A, az, cT, cU, aA int32
	var bF, bG, bH, W, X, cV, cW, cX, i, cY, bI, bJ, bK, aB, aC, bL int32
	var cZ, bM, c0, bN, aD, bO, aE, c1, bP, bQ, bR, aF, aG, bS, c2, bT int32
	var c3, bU, aH, bV, aI, bW, Y, bX, c4, bY, c5, D, bZ, c6, E, c7 int32
	var c8, c9, da, j, db, b0, dc, b1, dd, b2, b3, de, df, b4, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, k, dr, ds, dt, b5, du, b6 int32
	var dv, dw, dx, dy int32
	var dz, dA, dB, dC, dD int64
	_ = dl
	h = 0
	b7 = m.G0
	d = b7 - 16
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c <= 1 {
		goto u
	}
	g = Fn9485(m, c<<4)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[49]))
	ca = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	if uint32(ca) < uint32(c) {
		I = -1
		goto d
	}
	F = 0
	if c == F {
		I = F
		goto d
	}
	aK = aJ + 48
	aL = c & 3
	if aL == 0 {
		goto v
	}
	G = g
	H = aK
	aM = aL
w:
	dz = *(*int64)(unsafe.Add(a, uint32(H)))
	aN = 8
	cb = *(*int32)(unsafe.Add(a, uint32(H+aN)))
	*(*int32)(unsafe.Add(a, uint32(G+aN))) = cb
	*(*int64)(unsafe.Add(a, uint32(G))) = dz
	aO = 16
	aP = H + aO
	aQ = G + aO
	aR = aM - 1
	if aR != 0 {
		G = aQ
		H = aP
		aM = aR
		goto w
	}
	aS = aQ
	aT = aP
	aU = c & -4
x:
	if uint32(c) < 4 {
		I = F
		goto d
	}
	e = aS
	f = aT
	aV = aU
y:
	dA = *(*int64)(unsafe.Add(a, uint32(f)))
	aW = 8
	cc = *(*int32)(unsafe.Add(a, uint32(f+aW)))
	*(*int32)(unsafe.Add(a, uint32(e+aW))) = cc
	*(*int64)(unsafe.Add(a, uint32(e))) = dA
	aX = 16
	dB = *(*int64)(unsafe.Add(a, uint32(f+aX)))
	aY = 24
	cd = *(*int32)(unsafe.Add(a, uint32(f+aY)))
	*(*int32)(unsafe.Add(a, uint32(e+aY))) = cd
	*(*int64)(unsafe.Add(a, uint32(e+aX))) = dB
	aZ = 32
	dC = *(*int64)(unsafe.Add(a, uint32(f+aZ)))
	a0 = 40
	ce = *(*int32)(unsafe.Add(a, uint32(f+a0)))
	*(*int32)(unsafe.Add(a, uint32(e+a0))) = ce
	*(*int64)(unsafe.Add(a, uint32(e+aZ))) = dC
	a1 = 48
	dD = *(*int64)(unsafe.Add(a, uint32(f+a1)))
	a2 = 56
	cf = *(*int32)(unsafe.Add(a, uint32(f+a2)))
	*(*int32)(unsafe.Add(a, uint32(e+a2))) = cf
	*(*int64)(unsafe.Add(a, uint32(e+a1))) = dD
	a3 = -64
	a4 = aV - 4
	if a4 != 0 {
		e = e - a3
		f = f - a3
		aV = a4
		goto y
	}
	I = F
d:
	if I != -1 {
		goto z
	}
A:
	Fn9438(m, g)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
e:
	m.G0 = d + 16
	return
u:
	Fn9517(m)
	a = m.M
	b8 = m.ExcPending
	if b8 == 0 {
		goto e
	}
a:
	return
B:
	Fn5440(m, d, c-1, 9082690, 3)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	a6 = g + 16
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if cj == 6 {
		goto C
	}
	cm = Fn11646(m, a6)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	b = cm
o:
	co = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch co - 3 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	case 4:
		goto H
	default:
	}
c:
	i = 1
b:
	Fn5479(m, d, b)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bI == 7 {
		goto I
	}
	bP = bI
J:
	if bP != 3 {
		Y = 4235
		goto p
	}
	bQ = b + 16
	bR = 9093789
	if bQ == bR {
		goto K
	}
	aF = bQ
	aG = bR
	bS = 3
L:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[50]))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[50]))))
	if bT == bU {
		goto M
	}
	aI = bT - bU
q:
	if aI != 0 {
		goto N
	}
	bW = 4253
O:
	Y = bW
p:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bX&64 != 0 {
		goto f
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)))
	bY = c4 - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = bY
	if bY != 0 {
		goto f
	}
	if bX&128 != 0 {
		goto P
	}
	Fn9438(m, b)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
f:
	if c != 2 {
		goto Q
	}
R:
	b3 = int32(uint32(a5&32768) >> 15)
	if i != 0 {
		goto S
	}
	de = *(*int32)(unsafe.Add(a, uint32(l)))
	df = int32(*(*uint16)(unsafe.Add(a, uint32(de)+120)))
	b4 = base.B2i32(df != 1)
T:
	*(*uint16)(unsafe.Add(a, uint32(B-83304))) = uint16(b4)
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	dh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	di = Fn5909(m, l, b3, dg, dh, -1)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if di < 0 {
		goto U
	}
	do = *(*int32)(unsafe.Add(a, uint32(l)))
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(do)+120)))
	if dp != 1 {
		goto V
	}
	k = Fn9459(m)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(b3)
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	ds = *(*int32)(unsafe.Add(a, uint32(l)))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+172)))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(dt)
	b5 = B - 17756
	du = *(*int32)(unsafe.Add(a, uint32(b5)))
	if du == 0 {
		goto W
	}
	b6 = B - 17752
	dv = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(dv)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b6))) = k
r:
	dw = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn9438(m, dw)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	Fn9438(m, g)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto e
v:
	aS = g
	aT = aK
	aU = c
	goto x
z:
	l = B - 83312
	a5 = Fn5837(m, l, g)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if 0 <= a5 {
		goto B
	}
	goto A
C:
	C = *(*int32)(unsafe.Add(a, uint32(a6)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if ck&64 != 0 {
		b = C
		goto o
	}
	cl = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = cl + 1
	b = C
	goto o
G:
	bD = 9088316
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if bE != 0 {
		goto X
	}
	bH = bD
Y:
	W = bH
	X = 0
g:
	cV = Fn27806(m, X)
	a = m.M
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	cX = Fn27806(m, cW)
	a = m.M
	if cV-cX != 0 {
		goto c
	}
	i = h
	goto b
D:
	bs = b + 16
	bt = 9029788
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if bu != 0 {
		goto Z
	}
	bx = bt
aa:
	S = bx
	T = 0
h:
	cL = Fn27806(m, T)
	a = m.M
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	cN = Fn27806(m, cM)
	a = m.M
	if cL-cN == 0 {
		i = h
		goto b
	}
	by = 9093789
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if bz != 0 {
		goto ab
	}
	bC = by
ac:
	U = bC
	V = 0
i:
	cQ = Fn27806(m, V)
	a = m.M
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	cS = Fn27806(m, cR)
	a = m.M
	if cQ-cS == 0 {
		i = h
		goto b
	}
	goto c
H:
	bh = b + 16
	bi = 9058977
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if bj != 0 {
		goto ad
	}
	bm = bi
ae:
	O = bm
	P = 0
j:
	cB = Fn27806(m, P)
	a = m.M
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	cD = Fn27806(m, cC)
	a = m.M
	if cB-cD == 0 {
		i = h
		goto b
	}
	bn = 9039131
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if bo != 0 {
		goto af
	}
	br = bn
ag:
	Q = br
	R = 0
k:
	cG = Fn27806(m, R)
	a = m.M
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	cI = Fn27806(m, cH)
	a = m.M
	if cG-cI != 0 {
		goto c
	}
	i = h
	goto b
F:
	bc = 9040270
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if bd != 0 {
		goto ah
	}
	bg = bc
ai:
	L = bg
	N = 0
l:
	cw = Fn27806(m, N)
	a = m.M
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	cy = Fn27806(m, cx)
	a = m.M
	if cw-cy != 0 {
		goto c
	}
	i = h
	goto b
E:
	a7 = 9019544
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if a8 != 0 {
		goto aj
	}
	bb = a7
ak:
	J = bb
	K = 0
m:
	cr = Fn27806(m, K)
	a = m.M
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	ct = Fn27806(m, cs)
	a = m.M
	if cr-ct != 0 {
		goto c
	}
	i = h
	goto b
aj:
	Z = b + 17
	n = a7
	aa = 3
	o = a8
al:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ab == 0 {
		J = n
		K = o
		goto m
	}
	if aa == 0 {
		J = n
		K = o
		goto m
	}
	if o != ab {
		goto am
	}
an:
	ac = 1
	a9 = n + ac
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if ba != 0 {
		Z = Z + ac
		n = a9
		aa = aa - ac
		o = ba
		goto al
	}
	bb = a9
	goto ak
am:
	cp = Fn27806(m, o)
	a = m.M
	cq = Fn27806(m, ab)
	a = m.M
	if cp != cq {
		J = n
		K = o
		goto m
	}
	goto an
ah:
	ad = b + 17
	p = bc
	ae = 4
	q = bd
ao:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if af == 0 {
		L = p
		N = q
		goto l
	}
	if ae == 0 {
		L = p
		N = q
		goto l
	}
	if q != af {
		goto ap
	}
aq:
	ag = 1
	be = p + ag
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bf != 0 {
		ad = ad + ag
		p = be
		ae = ae - ag
		q = bf
		goto ao
	}
	bg = be
	goto ai
ap:
	cu = Fn27806(m, q)
	a = m.M
	cv = Fn27806(m, af)
	a = m.M
	if cu != cv {
		L = p
		N = q
		goto l
	}
	goto aq
ad:
	ah = b + 17
	r = bi
	ai = 6
	s = bj
ar:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aj == 0 {
		O = r
		P = s
		goto j
	}
	if ai == 0 {
		O = r
		P = s
		goto j
	}
	if s != aj {
		goto as
	}
at:
	ak = 1
	bk = r + ak
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bl != 0 {
		ah = ah + ak
		r = bk
		ai = ai - ak
		s = bl
		goto ar
	}
	bm = bk
	goto ae
as:
	cz = Fn27806(m, s)
	a = m.M
	cA = Fn27806(m, aj)
	a = m.M
	if cz != cA {
		O = r
		P = s
		goto j
	}
	goto at
af:
	al = b + 17
	t = bn
	am = 6
	u = bo
au:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if an == 0 {
		Q = t
		R = u
		goto k
	}
	if am == 0 {
		Q = t
		R = u
		goto k
	}
	if u != an {
		goto av
	}
aw:
	ao = 1
	bp = t + ao
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bq != 0 {
		al = al + ao
		t = bp
		am = am - ao
		u = bq
		goto au
	}
	br = bp
	goto ag
av:
	cE = Fn27806(m, u)
	a = m.M
	cF = Fn27806(m, an)
	a = m.M
	if cE != cF {
		Q = t
		R = u
		goto k
	}
	goto aw
Z:
	ap = b + 17
	v = bt
	aq = 2
	w = bu
ax:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ar == 0 {
		S = v
		T = w
		goto h
	}
	if aq == 0 {
		S = v
		T = w
		goto h
	}
	if w != ar {
		goto ay
	}
az:
	as = 1
	bv = v + as
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bw != 0 {
		ap = ap + as
		v = bv
		aq = aq - as
		w = bw
		goto ax
	}
	bx = bv
	goto aa
ay:
	cJ = Fn27806(m, w)
	a = m.M
	cK = Fn27806(m, ar)
	a = m.M
	if cJ != cK {
		S = v
		T = w
		goto h
	}
	goto az
ab:
	at = b + 17
	x = by
	au = 2
	y = bz
aA:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if av == 0 {
		U = x
		V = y
		goto i
	}
	if au == 0 {
		U = x
		V = y
		goto i
	}
	if y != av {
		goto aB
	}
aC:
	aw = 1
	bA = x + aw
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bB != 0 {
		at = at + aw
		x = bA
		au = au - aw
		y = bB
		goto aA
	}
	bC = bA
	goto ac
aB:
	cO = Fn27806(m, y)
	a = m.M
	cP = Fn27806(m, av)
	a = m.M
	if cO != cP {
		U = x
		V = y
		goto i
	}
	goto aC
X:
	ax = b + 17
	z = bD
	ay = 5
	A = bE
aD:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if az == 0 {
		W = z
		X = A
		goto g
	}
	if ay == 0 {
		W = z
		X = A
		goto g
	}
	if A != az {
		goto aE
	}
aF:
	aA = 1
	bF = z + aA
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bG != 0 {
		ax = ax + aA
		z = bF
		ay = ay - aA
		A = bG
		goto aD
	}
	bH = bF
	goto Y
aE:
	cT = Fn27806(m, A)
	a = m.M
	cU = Fn27806(m, az)
	a = m.M
	if cT != cU {
		W = z
		X = A
		goto g
	}
	goto aF
I:
	bJ = b + 16
	bK = 9058977
	if bJ == bK {
		goto aG
	}
	aB = bJ
	aC = bK
	bL = 7
aH:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+uint32(_consts[50]))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+uint32(_consts[50]))))
	if bM == bN {
		goto aI
	}
	aE = bM - bN
s:
	if aE == 0 {
		Y = 4252
		goto p
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bP = c1
	goto J
aG:
	aE = 0
	goto s
aJ:
	aE = 0
	goto s
aI:
	aD = 1
	bO = bL - aD
	if bO != 0 {
		aB = aB + aD
		aC = aC + aD
		bL = bO
		goto aH
	}
	goto aJ
K:
	aI = 0
	goto q
aK:
	aI = 0
	goto q
M:
	aH = 1
	bV = bS - aH
	if bV != 0 {
		aF = aF + aH
		aG = aG + aH
		bS = bV
		goto L
	}
	goto aK
N:
	bW = 4235
	goto O
P:
	Fn27978(m, b)
	a = m.M
	goto f
Q:
	D = g + 32
	bZ = c - 2
aL:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(D+8))))
	if c6 == 6 {
		goto aM
	}
	c9 = Fn11646(m, D)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	j = c9
t:
	Fn5479(m, d, j)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if b0&64 != 0 {
		goto n
	}
	dc = *(*int32)(unsafe.Add(a, uint32(j)))
	b1 = dc - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	if b1 != 0 {
		goto n
	}
	if b0&128 != 0 {
		goto aN
	}
	Fn9438(m, j)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
n:
	b2 = bZ - 1
	if b2 != 0 {
		D = D + 16
		bZ = b2
		goto aL
	}
	goto R
aM:
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if c7&64 != 0 {
		j = E
		goto t
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = c8 + 1
	j = E
	goto t
aN:
	Fn27978(m, j)
	a = m.M
	goto n
S:
	b4 = 0
	goto T
U:
	dk = *(*int32)(unsafe.Add(a, _consts[51]))
	dl = Fn9980(m, dk, 8884559, 0)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	Fn9438(m, g)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
V:
	m.T0[Y].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l, 0)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto r
W:
	*(*int32)(unsafe.Add(a, uint32(b5))) = k
	*(*int32)(unsafe.Add(a, uint32(B-17752))) = k
	goto r
}
func Fn7323(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, ad, d, v, w, ae, af, i, ag, ah, x, y, ai, f, z, A int32
	var j, aj, k, l, n, o, ak, al, am, B, an, h, ao, C, ap, D int32
	var aq, E, p, F, ar, G, as, H, at, I, q, J, au, K, av, L int32
	var aw, N, r, O, ax, P, ay, Q, az, R, s, S, aA, T, aB, U int32
	var aC, V, t, W, u, aD, aE, b, g, c, aF, X, aG, aH, aI, Y int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, Z, aX int32
	var aa, aY, aZ, ab, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, be, ac, bf, bg, bh, bi, bj int64
	_, _, _, _, _, _ = aJ, aK, aL, aN, aO, aQ
	e = 0
	ad = m.G0
	d = ad - 32
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(v-3) <= 4294967293 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, _consts[52]))
	i = l0 + 48
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ag == 6 {
		goto i
	}
	x = 1
	y = Fn9542(m, i, x)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if y != 0 {
		f = y
		goto e
	}
	k = 4
	l = i
	n = 9
	o = x
f:
	Fn9525(m, n, o, 0, k, l)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	return
c:
	*(*int32)(unsafe.Add(a, _consts[52])) = 1
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	C = Fn11250(m, ao, 8465696, 17)
	a = m.M
	if C != 0 {
		goto j
	}
	p = 0
k:
	if p != 0 {
		goto l
	}
	F = 0
m:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	G = Fn11250(m, ar, 8472285, 17)
	a = m.M
	if G != 0 {
		goto n
	}
	q = 0
o:
	if q != 0 {
		goto p
	}
	J = 0
q:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = J
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	K = Fn11250(m, au, 8708651, 14)
	a = m.M
	if K != 0 {
		goto r
	}
	r = 0
s:
	if r != 0 {
		goto t
	}
	O = 0
u:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = O
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	P = Fn11250(m, ax, 8876303, 17)
	a = m.M
	if P != 0 {
		goto v
	}
	s = 0
w:
	if s != 0 {
		goto x
	}
	S = 0
y:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = S
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	T = Fn11250(m, aA, 8754928, 16)
	a = m.M
	if T != 0 {
		goto z
	}
	t = 0
A:
	if t != 0 {
		goto B
	}
	W = 0
C:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = W
	u = Fn11876(m, 8865980)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = m.G0
	b = aE - 160
	m.G0 = b
	g = Fn27955(m, u)
	a = m.M
	c = Fn9485(m, g&-8+24)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	X = c + 16
	if g != 0 {
		goto D
	}
E:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(g+X))) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aH&64 != 0 {
		goto F
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aI + 1
	Y = 262
G:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	a6 = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
	a8 = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a8
	aJ = 25640724
	a9 = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = a9
	ba = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ba
	*(*int32)(unsafe.Add(a, _consts[58])) = 0
	*(*int64)(unsafe.Add(a, _consts[59])) = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = 4
	bb = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	aK = 25640760
	bc = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	*(*int32)(unsafe.Add(a, _consts[62])) = 0
	*(*int64)(unsafe.Add(a, _consts[63])) = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = 8
	aL = 25640756
	aM = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	aN = 25640748
	bd = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = bd
	aO = 25640740
	be = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = be
	aP = 0
	*(*uint8)(unsafe.Add(a, _consts[64])) = uint8(aP)
	ac = 0
	*(*int64)(unsafe.Add(a, _consts[65])) = ac
	*(*int64)(unsafe.Add(a, _consts[66])) = ac
	aQ = 25635604
	bf = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = 0
	aR = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	aT = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aT
	bg = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bg
	bh = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	bi = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bi
	bj = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bj
	aU = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = base.I64_rotl(bf, int64(32))
	aV = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aV
	Fn11478(m, b+8, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Z&64 != 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = aX - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto d
	}
	if Z&128 != 0 {
		goto H
	}
	Fn9438(m, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[69])) = 8
	Fn11345(m, d+12)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[77]))
	if ab != 0 {
		goto I
	}
J:
	Fn11468(m, b+24)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn11796(m, b+8)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.G0 = b + 160
	Fn9438(m, u)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = af
	if h != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
g:
	al = Fn8995(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		h = 1
		goto c
	}
	B = 0
	Fn11869(m, B, 8604242, B)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
h:
	w = 1
	Fn9524(m, w, 2)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		k = 0
		l = e
		n = w
		o = e
		goto f
	}
a:
	return
e:
	if v == 1 {
		h = e
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if z == 3 {
		goto g
	}
	if z == 2 {
		h = e
		goto c
	}
	A = l0 - -64
	j = Fn9545(m, A, 2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	switch j {
	case 0:
		h = e
		goto c
	default:
		goto g
	case 2:
		k = j
		l = A
		n = 9
		o = j
		goto f
	}
i:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	f = ah
	goto e
j:
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(ap+20)))
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	if D != 0 {
		goto L
	}
	E = aq
M:
	p = E
	goto k
L:
	E = D
	goto M
l:
	F = p + 16
	goto m
n:
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(as+20)))
	at = *(*int32)(unsafe.Add(a, _consts[2]))
	if H != 0 {
		goto N
	}
	I = at
O:
	q = I
	goto o
N:
	I = H
	goto O
p:
	J = q + 16
	goto q
r:
	av = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(av+20)))
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	if L != 0 {
		goto P
	}
	N = aw
Q:
	r = N
	goto s
P:
	N = L
	goto Q
t:
	O = r + 16
	goto u
v:
	ay = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(ay+20)))
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	if Q != 0 {
		goto R
	}
	R = az
S:
	s = R
	goto w
R:
	R = Q
	goto S
x:
	S = s + 16
	goto y
z:
	aB = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(aB+20)))
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	if U != 0 {
		goto T
	}
	V = aC
U:
	t = V
	goto A
T:
	V = U
	goto U
B:
	W = t + 16
	goto C
D:
	base.MemoryCopy(m, X, u, g)
	goto E
F:
	Y = 6
	goto G
H:
	Fn27978(m, c)
	a = m.M
	goto d
I:
	Fn9438(m, ab)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = 0
	goto J
K:
	Fn8994(m, l1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn8992(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7669(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Y, b, Z, d, l, n, u, o, v, i, e, j, aa, ab, w, x int32
	var y, z, ac, ad, ae, af, f, A, p, B, q, ag, r, ah, ai, C int32
	var aj, D, k, E, F, G, g, ak, al, am, H, an, I, J, ao, K int32
	var s, h, ap, aq, ar, L, as, N, O, P, t, at, au, av, Q, aw int32
	var R, S, ax, ay, az, T, U, aA, V, W, aB, aC, aD, X, c, aE int32
	var aF int32
	_, _, _, _ = ah, al, aq, au
	Y = m.G0
	b = Y - 96
	m.G0 = b
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch Z - 6 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if T == 10 {
		goto i
	}
	V = l2
	W = T
j:
	switch W&255 - 2 {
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
		goto q
	case 7:
		goto r
	case 8, 9, 13, 15:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 14:
		goto w
	case 16:
		goto x
	case 17:
		goto y
	default:
		X = 8710061
	}
z:
	c = X
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn11871(m, 8680422, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
c:
	m.G0 = b + 96
	return
h:
	Fn7670(m, l0, l1, l2)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto c
g:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto A
	}
B:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = o + 16
	i = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if i != 0 {
		goto C
	}
D:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p != 0 {
		goto E
	}
	r = d
F:
	ah = Fn11736(m, l0, r, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = aj
	k = r
	E = C
G:
	if d != 0 {
		goto H
	}
I:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = k
	g = k + 2
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ak) <= uint32(g) {
		goto J
	}
	I = G
	J = k
K:
	ao = 8250
	*(*uint16)(unsafe.Add(a, uint32(I+J)+16)) = uint16(ao)
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = g
	s = *(*int32)(unsafe.Add(a, uint32(o)+12))
	h = s + g
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ap) <= uint32(h) {
		goto L
	}
	N = g
	O = K
M:
	if s != 0 {
		goto N
	}
O:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = h
	t = h + 2
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(at) <= uint32(t) {
		goto P
	}
	R = P
	S = h
Q:
	ax = 2573
	*(*uint16)(unsafe.Add(a, uint32(R+S)+16)) = uint16(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = t
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	Fn11873(m, 8517714, b+80)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto c
A:
	l = 0
R:
	n = int32(*(*int8)(unsafe.Add(a, uint32(l1+l+16))))
	if n < 33 {
		goto e
	}
	if n == 58 {
		goto e
	}
	if n&255 == 127 {
		goto e
	}
	u = l + 1
	if d != u {
		l = u
		goto R
	}
	goto B
C:
	e = 0
S:
	j = e + v
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch aa {
	case 0:
		goto T
	default:
		f = 1
	case 10:
		goto U
	case 13:
		goto V
	}
d:
	A = e + f
	if uint32(A) < uint32(i) {
		e = A
		goto S
	}
	goto D
T:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	Fn11873(m, 8616476, b - -64)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn11873(m, 8616616, b+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto c
W:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	Fn11873(m, 8616407, b+32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto c
U:
	if 2 <= uint32(i-e) {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	Fn11873(m, 8616547, b+48)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto c
V:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ab != 10 {
		goto W
	}
	if uint32(i-e) < 3 {
		goto f
	}
	w = 3
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if x == 32 {
		f = w
		goto d
	}
	if x != 9 {
		goto f
	}
	f = w
	goto d
X:
	y = 2
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if z == 9 {
		f = y
		goto d
	}
	if z == 32 {
		f = y
		goto d
	}
	goto Y
b:
	return
E:
	B = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = B + d
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(q) < uint32(ag) {
		D = B
		k = q
		E = p
		goto G
	}
	r = q
	goto F
H:
	F = 16
	base.MemoryCopy(m, D+E+F, l1+F, d)
	goto I
J:
	al = Fn11736(m, l0, g, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = H
	J = an
	goto K
L:
	aq = Fn11736(m, l0, h, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = as
	O = L
	goto M
N:
	base.MemoryCopy(m, N+O+16, v, s)
	goto O
P:
	au = Fn11736(m, l0, t, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = Q
	S = aw
	goto Q
x:
	X = 8704188
	goto z
l:
	c = 8779819
	goto a
k:
	c = 8799752
	goto a
s:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	c = 8493834
	goto a
w:
	c = 8894789
	goto a
v:
	c = 8890053
	goto a
p:
	c = 8414624
	goto a
u:
	c = 8837936
	goto a
t:
	c = 8838188
	goto a
r:
	c = 8868385
	goto a
o:
	c = 8757634
	goto a
n:
	c = 8493975
	goto a
m:
	c = 8459706
	goto a
q:
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	c = aD + 16
	goto a
i:
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	V = U + 8
	W = aA
	goto j
}
func Fn7670(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, w, c, g, j, x, d, k, l, y, z, f, n, h, A, o int32
	var B, e, p, q, r, C, s, t, D, E, F, u, b, G, H, v int32
	i = 0
	w = m.G0
	c = w - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if j == i {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d = x
	k = i
	l = j
d:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if y&4 != 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f = z
	n = d + 24
f:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if h != 0 {
		goto g
	}
h:
	v = l - 1
	if v != 0 {
		d = n
		k = f
		l = v
		goto d
	}
b:
	m.G0 = c + 32
	return
e:
	f = k
	n = d + 16
	goto f
g:
	if f != 0 {
		goto i
	}
	if h == 10 {
		goto j
	}
	e = d
	p = h
k:
	if p&255 != 6 {
		goto l
	}
	Fn7669(m, l0, l1, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	Fn11871(m, 8882650, c+16)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto b
	}
c:
	return
j:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	e = o + 8
	p = B
	goto k
l:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if q == 10 {
		goto m
	}
	s = e
	t = q
n:
	switch t&255 - 2 {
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
	case 8, 9, 13, 15:
		goto w
	case 10:
		goto x
	case 11:
		goto y
	case 12:
		goto z
	case 14:
		goto A
	case 16:
		goto B
	case 17:
		goto C
	default:
		u = 8710061
	}
D:
	b = u
a:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	Fn11871(m, 8880783, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	goto b
B:
	u = 8704188
	goto D
p:
	b = 8779819
	goto a
o:
	b = 8799752
	goto a
w:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	b = 8493834
	goto a
A:
	b = 8894789
	goto a
z:
	b = 8890053
	goto a
t:
	b = 8414624
	goto a
y:
	b = 8837936
	goto a
x:
	b = 8838188
	goto a
v:
	b = 8868385
	goto a
s:
	b = 8757634
	goto a
r:
	b = 8493975
	goto a
q:
	b = 8459706
	goto a
u:
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	b = F + 16
	goto a
m:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	t = C
	goto n
}
func Fn7929(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, ar, b, K, w, as, x, at, au, L, N, av, g, y, aw, ax int32
	var O, ay, az, z, aA, aB, P, Q, aC, A, B, C, D, aD, aE, R int32
	var aF, aG, S, T, c, h, E, F, aH, aI, aJ, aK, aL, l, d, aM int32
	var G, U, V, f, W, i, aN, n, X, o, Y, Z, r, aa, aO, H int32
	var ab, s, e, I, J, j, k, aP, p, ac, q, ad, ae, t, af, aQ int32
	var u, ag, ah, aR, ai, aj, ak, al, am, an, ao, ap, aq, aS int32
	v = 0
	ar = m.G0
	b = ar - 16
	m.G0 = b
	K = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(w-5) <= 4294967292 {
		goto i
	}
	x = l0 + 48
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if at == 6 {
		goto j
	}
	L = 1
	N = Fn9542(m, x, L)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if N == 0 {
		ai = x
		aj = L
		goto e
	}
	g = N
k:
	y = l0 - -64
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aw == 4 {
		goto l
	}
	O = 2
	ay = Fn9548(m, y, b+12, O)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		S = y
		T = O
		goto m
	}
n:
	if w == 2 {
		goto o
	}
	z = l0 + 80
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aA == 6 {
		goto p
	}
	P = 3
	Q = Fn9542(m, z, P)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if Q == 0 {
		ai = z
		aj = P
		goto e
	}
	A = Q
q:
	B = A + 16
	C = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if w != 4 {
		c = C
		h = B
		goto c
	}
	D = l0 + 96
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aD == 4 {
		goto r
	}
	R = 4
	aF = Fn9548(m, D, b+8, R)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		c = C
		h = B
		goto c
	}
	S = D
	T = R
m:
	ak = S
	al = T
	am = 0
s:
	an = am
	ao = ak
	ap = al
	aq = 9
t:
	Fn9525(m, aq, ap, 0, an, ao)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
i:
	Fn9524(m, 2, 4)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		an = 0
		ao = v
		ap = v
		aq = K
		goto t
	}
a:
	return
e:
	ak = ai
	al = aj
	am = 4
	goto s
j:
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	g = au
	goto k
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= E {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aH&64 != 0 {
		goto w
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aI + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto b
l:
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	goto n
o:
	c = 1
	h = 9298503
	goto c
p:
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	A = aB
	goto q
r:
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	c = C
	h = B
	goto c
x:
	if c == 0 {
		goto y
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 3 <= uint32(aK) {
		goto z
	}
	l = E - F
	d = Fn9499(m, 1, F, l&-8+24)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	G = 0
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch U {
	case 0:
		f = l
		W = U
		goto f
	case 1:
		goto A
	case 2:
		goto B
	default:
		s = G
		e = v
	}
g:
	I = d + 16
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if J != 0 {
		goto C
	}
D:
	j = s + J
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	if e != 0 {
		goto E
	}
	ah = j
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(ah+I))) = uint8(aR)
	goto b
u:
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(F) < uint32(E) {
		goto x
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto b
y:
	Fn9538(m, 3)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
z:
	Fn9533(m, 4, 9089637, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
f:
	if f != 0 {
		goto G
	}
	ab = G
H:
	s = ab
	e = W
	goto g
B:
	V = int32(uint32(l) >> 1)
	f = V
	W = l - V
	goto f
A:
	s = G
	e = l
	goto g
G:
	i = d + 16
	if c == 1 {
		goto I
	}
	if uint32(c) < uint32(f) {
		goto J
	}
	n = f
K:
	if n != 0 {
		goto L
	}
M:
	if f <= n {
		H = 0
		goto h
	}
	X = i + f
	o = n + i
N:
	Y = o - i
	Z = X - o
	if Y < Z {
		goto O
	}
	r = Z
P:
	if r != 0 {
		goto Q
	}
R:
	aa = o + r
	if uint32(aa) < uint32(X) {
		o = aa
		goto N
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = aO
h:
	ab = H + f
	goto H
I:
	if f != 0 {
		goto S
	}
T:
	H = 0
	goto h
S:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	base.MemoryFill(m, i, aN, f)
	goto T
J:
	n = c
	goto K
L:
	base.MemoryCopy(m, i, h, n)
	goto M
O:
	r = Y
	goto P
Q:
	base.MemoryCopy(m, o, i, r)
	goto R
C:
	base.MemoryCopy(m, s+I, g+16, J)
	goto D
E:
	k = j + I
	if c == 1 {
		goto U
	}
	if uint32(c) < uint32(e) {
		goto V
	}
	p = e
W:
	if p != 0 {
		goto X
	}
Y:
	if e <= p {
		u = j
		goto d
	}
	ac = e + k
	q = p + k
Z:
	ad = q - k
	ae = ac - q
	if ad < ae {
		goto aa
	}
	t = ae
ab:
	if t != 0 {
		goto ac
	}
ad:
	af = q + t
	if uint32(af) < uint32(ac) {
		q = af
		goto Z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = aQ
d:
	ag = u + e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ag
	ah = ag
	goto F
U:
	if e == 0 {
		u = j
		goto d
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	base.MemoryFill(m, k, aP, e)
	u = j
	goto d
V:
	p = c
	goto W
X:
	base.MemoryCopy(m, k, h, p)
	goto Y
aa:
	t = ad
	goto ab
ac:
	base.MemoryCopy(m, q, k, t)
	goto ad
}
func Fn8278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, K, L, k, N, O, P, Q, R, g, x, S, T, U, n, V int32
	var W, X, Y, Z, aa, y, ab, ac, ad, o, z, p, ae, af, ag, ah int32
	var ai, aj, c, ak, al, A, am, an, ao, ap, aq, ar, B, as, at, au int32
	var q, C, av, aw, ax, ay, e, az, D, r, aA, aB, aC, aD, E, aE int32
	var aF, aG, aH, h, aI, aJ, s, t, F, l, u, aK, aL, f, aM, G int32
	var H, v, aN, aO, d, aP, aQ, aR, w, aS, aT, aU, aV, aW, aX, i int32
	var aY, aZ, I, a0, b, a1, j, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	_ = L
	J = m.G0
	m.G0 = J - 32
	K = m.G0
	if K < 0 {
		goto o
	}
	L = 23095016
	k = 0
	N = *(*int32)(unsafe.Add(a, _consts[78]))
	if N == 0 {
		g = k
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[79]))
	if O == 0 {
		g = k
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[80]))
	if P == 0 {
		g = k
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, _consts[81]))
	if Q == 0 {
		g = k
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[82]))
	g = base.B2i32(R != 0)
d:
	if g != 1 {
		goto p
	}
	if l0 == 0 {
		goto q
	}
	if l0 != 0 {
		goto r
	}
s:
	x = 2
	if l1 == 0 {
		b = x
		goto b
	}
	if l2 == 0 {
		b = x
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	if S == 0 {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	if U != 0 {
		goto u
	}
	if l1 == 0 {
		goto v
	}
	y = 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ab != 0 {
		o = y
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if ac != 0 {
		o = y
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	o = base.B2i32(ad != 0)
g:
	z = o
w:
	if z != 0 {
		goto x
	}
	c = 3
	ak = Fn8235(m, l0, l2, 23095016)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		b = c
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if am == 0 {
		goto y
	}
	if A == 0 {
		goto z
	}
A:
	aq = Fn8234(m, l0, l1, 23095016)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		b = c
		goto b
	}
	if l0 == 0 {
		goto B
	}
	B = 1
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if as != 0 {
		q = B
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if at != 0 {
		q = B
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = base.B2i32(au != 0)
h:
	C = q
C:
	if C == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if av == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aw == 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
i:
	r = 0
F:
	if r != 0 {
		b = r
		goto b
	}
	aA = Fn8231(m, l0, 23095016)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto j
	}
	b = 3
b:
	Fn8267(m, l0, 23095016)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	j = b
e:
	a2 = m.G0
	m.G0 = a2 + 32
	return j
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	j = 10
	goto e
q:
	j = 2
	goto e
r:
	base.MemoryFill(m, l0, int32(0), int32(84))
	goto s
t:
	Fn8267(m, l0, 23095016)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		j = 5
		goto e
	}
a:
	return 0
k:
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = bc
	j = 0
	goto e
u:
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a3
	n = 3
	V = Fn8235(m, l0, l1, 23095016)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		b = n
		goto b
	}
	X = Fn8234(m, l0, l1, 23095016)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		b = n
		goto b
	}
	Z = Fn8231(m, l0, 23095016)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		b = n
		goto b
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = a4
	goto k
l:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bb
	goto k
v:
	z = 0
	goto w
x:
	p = 3
	ae = Fn8235(m, l0, l1, 23095016)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		b = p
		goto b
	}
	ag = Fn8234(m, l0, l1, 23095016)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		b = p
		goto b
	}
	ai = Fn8231(m, l0, 23095016)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		b = p
		goto b
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = a5
	goto l
f:
	Fn8238(m, l0, 23095016)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto l
j:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = ba
	goto f
z:
	aC = Fn8234(m, l0, l2, 23095016)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		b = c
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if E == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aE != 0 {
		goto G
	}
	aG = 23095016
	aH = *(*int32)(unsafe.Add(a, _consts[78]))
	h = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, aG, 16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if h == 0 {
		v = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	s = h
	t = aJ
H:
	a8 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(s))) = a8
	F = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if F == 0 {
		goto m
	}
	l = s
	u = F
I:
	aK = 23095016
	aL = *(*int32)(unsafe.Add(a, _consts[78]))
	f = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, aK, 16)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if f == 0 {
		goto J
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(f))) = a9
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = f
	H = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if H != 0 {
		l = f
		u = H
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
m:
	v = 1
n:
	if v == 0 {
		b = c
		goto b
	}
	aN = Fn8231(m, l0, 23095016)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		b = c
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if aP != 0 {
		goto K
	}
	if d == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS != aT {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if aU != aV {
		goto c
	}
L:
	aW = 23095016
	aX = *(*int32)(unsafe.Add(a, _consts[78]))
	i = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, aW, 16)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if i == 0 {
		I = 0
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 9225379
	*(*int32)(unsafe.Add(a, uint32(i))) = 9225378
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = i
c:
	I = 1
M:
	if I == 0 {
		b = c
		goto b
	}
	goto j
y:
	if A != 0 {
		goto A
	}
	an = Fn8234(m, l0, l2, 23095016)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		b = c
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if ap == 0 {
		a7 = *(*int64)(unsafe.Add(a, uint32(l2)+56))
		*(*int64)(unsafe.Add(a, uint32(l0)+56)) = a7
		goto f
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = a6
	goto f
B:
	C = 0
	goto C
D:
	ax = 23095016
	ay = *(*int32)(unsafe.Add(a, _consts[78]))
	e = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, ax, 16)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if e == 0 {
		r = 3
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e
	D = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	goto E
G:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	s = aF
	t = E
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = G
	v = G
	goto n
K:
	if d == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if aQ == aR {
		goto L
	}
	goto c
	goto c
}
func Fn8395(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, c, J, K, L, N, O, P, Q, p, R, S, T, l, U, V int32
	var W, X, Y, Z, aa, q, j, b, ab, ac, r, ad, s, ae, af, t int32
	var ag, e, ah, ai, aj, f, g, u, v, ak, al, am, an, w, n, ao int32
	var ap, aq, x, y, ar, as, at, au, av, z, A, B, aw, o, ax, ay int32
	var h, C, k, i, D, E, F, d, G, az, H, aA int32
	_, _, _, _, _ = S, U, W, Y, aa
	I = m.G0
	c = I - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	K = Fn9560(m, J, 9287514, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == -1 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if N == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if O != 0 {
		goto f
	}
	Fn9538(m, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	return
a:
	return
f:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = Q - 16
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if R != 0 {
		goto h
	}
	H = 0
	Fn11869(m, H, 8764403, H)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
h:
	S = 25695164
	T = *(*int32)(unsafe.Add(a, _consts[84]))
	l = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = l
	U = 25695152
	V = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = l
	W = 25695168
	X = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = l
	Y = 25695172
	Z = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = 0
	aa = 25695160
	q = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = 1
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == 0 {
		d = -1
		goto b
	}
	if j == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if ab != 0 {
		d = -1
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ac != 0 {
		goto g
	}
	d = -1
b:
	*(*int32)(unsafe.Add(a, _consts[84])) = T
	*(*int32)(unsafe.Add(a, _consts[85])) = V
	*(*int32)(unsafe.Add(a, _consts[86])) = X
	*(*int32)(unsafe.Add(a, _consts[87])) = Z
	*(*int32)(unsafe.Add(a, _consts[88])) = q
	if q == 0 {
		goto i
	}
j:
	if d == 0 {
		goto k
	}
	G = 0
	Fn8924(m, G, 2, 8515271, G)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if r != 0 {
		goto l
	}
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if s != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if t != 0 {
		goto p
	}
q:
	if j != 0 {
		goto r
	}
	F = 0
s:
	d = F
	goto b
l:
	Fn13028(m, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	goto m
n:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ae == 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	goto o
t:
	Fn12922(m, s)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto u
p:
	Fn12916(m, t)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	goto q
r:
	if j != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 1
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	B = Fn12998(m, z, A, A+4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = B
	if B == 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+140)) = 0
		d = -1
		goto b
	}
w:
	o = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if o != 0 {
		goto x
	}
y:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ax == 0 {
		goto z
	}
A:
	h = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if h == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8856
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b
	C = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if C == 0 {
		goto d
	}
	k = C
B:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 8856
	i = *(*int32)(unsafe.Add(a, uint32(k)+92))
	if i == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 8856
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b
	D = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if D != 0 {
		k = D
		goto B
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = E
	F = E
	goto s
v:
	e = Fn12920(m, j)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ai == 0 {
		goto C
	}
D:
	f = e
E:
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8856
	g = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if g == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8856
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b
	u = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if u != 0 {
		f = u
		goto E
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if v != 0 {
		goto F
	}
G:
	al = Fn12940(m, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = al
	Fn12921(m, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if w == 0 {
		d = -1
		goto b
	}
	n = Fn12988(m, w)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	if n == 0 {
		goto H
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = Fn12998(m, n, x, x+4)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = y
	if y != 0 {
		goto w
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn12916(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn12922(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	d = -1
	goto b
C:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aj == 0 {
		goto e
	}
	goto D
F:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if e != 0 {
		goto I
	}
J:
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = v
	goto J
H:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn12916(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	d = -1
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(o)+200)) = b
	*(*int32)(unsafe.Add(a, uint32(o)+196)) = 8863
	goto y
z:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if ay == 0 {
		goto d
	}
	goto A
i:
	*(*int32)(unsafe.Add(a, _consts[89])) = 1
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
}
func Fn8609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, a3, a4, g, n, b, F, a5, a6, v, G, a7, ab, ac, ad, w int32
	var a8, a9, ba, bb, ae, af, H, ag, ah, bc, bd, ai, I, be, aj, ak int32
	var J, bf, K, al, x, bg, am, bh, an, y, z, bi, bj, bk, bl, bm int32
	var o, bn, ao, bo, ap, L, bp, bq, aq, N, ar, br, bs, as, at, au int32
	var O, av, aw, ax, bt, ay, P, bu, bv, d, j, bw, bx, by, bz, bA int32
	var t, q, az, Q, bB, h, c, l, e, bC, bD, A, R, bE, aA, aB int32
	var aC, B, bF, bG, bH, bI, aD, aE, S, aF, aG, bJ, bK, aH, T, bL int32
	var aI, aJ, U, bM, V, aK, C, bN, aL, bO, aM, D, E, bP, bQ, bR int32
	var bS, bT, p, bU, aN, bV, aO, W, bW, bX, aP, X, aQ, bY, bZ, aR int32
	var aS, aT, Y, aU, aV, aW, b0, aX, Z, b1, b2, f, k, b3, b4, b5 int32
	var b6, b7, aY, aZ, a0, a1, i, b8, u, r, a2, aa, b9 int32
	_, _ = bi, bP
	s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+5)))
	if a4&2 != 0 {
		goto v
	}
	if l3 != 0 {
		goto w
	}
	aa = l1
x:
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(b9)
	return aa - l1
v:
	if l3 != 0 {
		goto y
	}
	Q = l1
z:
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(bB)
	return Q - l1
y:
	g = l2 + l3
	n = l1
	b = l2
A:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if uint32(F) < uint32(a5) {
		goto k
	}
	a6 = int32(*(*int16)(unsafe.Add(a, uint32(s)+22)))
	v = 2
	switch a6 - v {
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
	case 5:
		goto G
	case 6:
		d = v
		goto c
	case 7:
		goto H
	case 8:
		goto I
	case 9:
		goto J
	case 10:
		goto l
	case 11:
		goto K
	case 12:
		goto L
	default:
	}
	G = 0
	if g-b < 2 {
		d = G
		goto c
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 88 < uint32((a7+95)&255) {
		d = G
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32((ab+-64)&255) < 63 {
		goto M
	}
	ac = ab & 255
	if uint32(ac) < 161 {
		d = G
		goto c
	}
	if ac != 255 {
		goto N
	}
	ad = 0
O:
	j = ad
f:
	if j == 0 {
		goto k
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(bw)
	if j == 1 {
		goto m
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(bx)
	if j == 2 {
		goto P
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(by)
	if j == 3 {
		goto Q
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	*(*uint8)(unsafe.Add(a, uint32(n)+3)) = uint8(bz)
	t = b + 3
	q = n + 4
i:
	az = t + 1
	if uint32(az) < uint32(g) {
		n = q
		b = az
		goto A
	}
	Q = q
	goto z
m:
	t = b
	q = n + 1
	goto i
k:
	if F == 39 {
		goto R
	}
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(F)
	goto m
a:
	j = 0
	goto f
c:
	j = d
	goto f
l:
	d = 4
	goto c
L:
	aw = 0
	ax = g - b
	if ax < 2 {
		d = aw
		goto c
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32((bt+1)&255) < 130 {
		d = aw
		goto c
	}
	ay = 2
	P = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if P < -1 {
		d = ay
		goto c
	}
	if 192 < uint32((P-127)&255) {
		d = ay
		goto c
	}
	if uint32(ax) < 4 {
		goto a
	}
	if 9 < uint32((P-48)&255) {
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32((bu+1)&255) < 130 {
		goto a
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if 10 <= uint32((bv-48)&255) {
		goto a
	}
	goto l
K:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 31 <= uint32((at+127)&255) {
		goto S
	}
	if g-b < 2 {
		goto a
	}
T:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32((O+-64)&255) < 63 {
		d = 2
		goto c
	}
	if 0 <= base.I32_extend8_s(O) {
		goto a
	}
	if uint32(O&255) < 253 {
		goto U
	}
	av = 0
V:
	j = av
	goto f
J:
	N = 0
	ar = b + 2
	if uint32(g) < uint32(ar) {
		d = N
		goto c
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch br&252 - 216 {
	case 0:
		goto W
	default:
	case 4:
		d = N
		goto c
	}
	j = 2
	goto f
I:
	if uint32(g) <= uint32(b) {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(o) < 194 {
		goto a
	}
	if uint32(o) <= 223 {
		goto X
	}
	if uint32(o) <= 239 {
		goto Y
	}
	if 244 < uint32(o) {
		goto a
	}
	if uint32(g) < uint32(b+4) {
		goto a
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if -65 < L {
		goto a
	}
	bp = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if -65 < bp {
		goto a
	}
	bq = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if -65 < bq {
		goto a
	}
	if base.B2i32(o == 240)&base.B2i32(uint32(L) < 4294967184) != 0 {
		goto a
	}
	aq = 4
	if o != 244 {
		d = aq
		goto c
	}
	if uint32(L) < 4294967184 {
		d = aq
		goto c
	}
	goto a
H:
	y = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= y {
		goto a
	}
	z = g - b
	bi = base.B2i32(z < 2)
	if z < 2 {
		goto n
	}
	if 93 < uint32((y+95)&255) {
		goto n
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32((bj+1)&255) < 162 {
		goto a
	}
	j = 2
	goto f
G:
	if uint32(g) <= uint32(b) {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(x) < 194 {
		goto a
	}
	if uint32(x) <= 223 {
		goto Z
	}
	if 239 < uint32(x) {
		goto a
	}
	if uint32(g) < uint32(b+3) {
		goto a
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if -65 < am {
		goto a
	}
	bh = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if -65 < bh {
		goto a
	}
	an = 3
	if x != 224 {
		d = an
		goto c
	}
	if uint32(am) <= 4294967199 {
		goto a
	}
	d = an
	goto c
F:
	J = 0
	if g-b < 2 {
		d = J
		goto c
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 125 < uint32((bf+127)&255) {
		d = J
		goto c
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if uint32((K+-64)&255) < 63 {
		goto aa
	}
	if 0 <= K {
		d = J
		goto c
	}
	if K != -1 {
		goto ab
	}
	al = 0
ac:
	j = al
	goto f
E:
	I = 0
	if g-b < 2 {
		d = I
		goto c
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 86 < uint32((be+95)&255) {
		d = I
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(aj) < 161 {
		d = I
		goto c
	}
	if aj != 255 {
		goto ad
	}
	ak = 0
ae:
	j = ak
	goto f
D:
	ah = 0
	if g-b < 2 {
		d = ah
		goto c
	}
	bc = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= bc {
		d = ah
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 162 <= uint32((bd+1)&255) {
		goto af
	}
	ai = 0
ag:
	j = ai
	goto f
C:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 31 <= uint32((ae+127)&255) {
		goto ah
	}
	if g-b < 2 {
		goto a
	}
ai:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32((H+-64)&255) < 63 {
		d = 2
		goto c
	}
	if 0 <= base.I32_extend8_s(H) {
		goto a
	}
	if uint32(H&255) < 253 {
		goto aj
	}
	ag = 0
ak:
	j = ag
	goto f
B:
	w = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= w {
		goto a
	}
	if 162 <= uint32((w+1)&255) {
		goto al
	}
	if w == -114 {
		goto am
	}
	if g-b < 3 {
		goto a
	}
	if w != -113 {
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32((ba+1)&255) < 162 {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32((bb+1)&255) < 162 {
		goto a
	}
	j = 3
	goto f
M:
	j = 2
	goto f
N:
	ad = 2
	goto O
al:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32((a8+1)&255) < 162 {
		goto a
	}
	d = 2
	goto c
am:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 63 <= uint32((a9+95)&255) {
		goto a
	}
	d = 2
	goto c
ah:
	af = 0
	if g-b < 2 {
		d = af
		goto c
	}
	if uint32((ae+32)&255) < 29 {
		goto ai
	}
	d = af
	goto c
aj:
	ag = 2
	goto ak
af:
	ai = 2
	goto ag
ad:
	ak = 2
	goto ae
aa:
	j = 2
	goto f
ab:
	al = 2
	goto ac
Z:
	if uint32(g) < uint32(b+2) {
		goto a
	}
	bg = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if -64 <= bg {
		goto a
	}
	d = v
	goto c
n:
	if z < 2 {
		goto o
	}
	if y != -114 {
		goto o
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 63 <= uint32((bk+95)&255) {
		goto a
	}
	j = 2
	goto f
o:
	if z < 3 {
		goto a
	}
	if y != -113 {
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32((bl+1)&255) < 162 {
		goto a
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32((bm+1)&255) < 162 {
		goto a
	}
	j = 3
	goto f
X:
	if uint32(g) < uint32(b+2) {
		goto a
	}
	bn = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if -64 <= bn {
		goto a
	}
	d = v
	goto c
Y:
	if uint32(g) < uint32(b+3) {
		goto a
	}
	ao = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if -65 < ao {
		goto a
	}
	bo = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if -65 < bo {
		goto a
	}
	ap = 3
	if o != 224 {
		d = ap
		goto c
	}
	if uint32(ao) <= 4294967199 {
		goto a
	}
	d = ap
	goto c
W:
	if uint32(g) < uint32(b+4) {
		d = N
		goto c
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bs&252 == 220 {
		goto an
	}
	as = 0
ao:
	j = as
	goto f
an:
	as = 4
	goto ao
S:
	au = 0
	if g-b < 2 {
		d = au
		goto c
	}
	if uint32((at+32)&255) < 29 {
		goto T
	}
	d = au
	goto c
U:
	av = 2
	goto V
P:
	t = b + 1
	q = n + 2
	goto i
Q:
	t = b + 2
	q = n + 3
	goto i
R:
	bA = 10023
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(bA)
	t = b
	q = n + 2
	goto i
w:
	h = l2 + l3
	c = l2
	l = l1
ap:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bC = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if uint32(e) < uint32(bC) {
		goto h
	}
	bD = int32(*(*int16)(unsafe.Add(a, uint32(s)+22)))
	A = 2
	switch bD - A {
	case 0:
		goto aq
	case 1:
		goto ar
	case 2:
		goto as
	case 3:
		goto at
	case 4:
		goto au
	case 5:
		goto av
	case 6:
		f = A
		goto d
	case 7:
		goto aw
	case 8:
		goto ax
	case 9:
		goto ay
	case 10:
		goto p
	case 11:
		goto az
	case 12:
		goto aA
	default:
	}
	R = 0
	if h-c < 2 {
		f = R
		goto d
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 88 < uint32((bE+95)&255) {
		f = R
		goto d
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((aA+-64)&255) < 63 {
		goto aB
	}
	aB = aA & 255
	if uint32(aB) < 161 {
		f = R
		goto d
	}
	if aB != 255 {
		goto aC
	}
	aC = 0
aD:
	k = aC
g:
	if k != 0 {
		goto aE
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(s)+20)))
	switch b7 - 2 {
	case 0:
		goto aF
	case 1:
		goto aG
	case 2:
		goto aH
	case 3:
		goto aI
	case 4:
		goto aJ
	case 5, 8, 12:
		goto h
	case 6, 9, 10:
		goto aK
	case 7:
		goto aL
	case 11:
		goto aM
	default:
	}
	if uint32((e+6)&255) < 167 {
		goto h
	}
	i = e
e:
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(i)
	b8 = 92
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(b8)
	u = c
	r = l + 2
j:
	a2 = u + 1
	if uint32(a2) < uint32(h) {
		c = a2
		l = r
		goto ap
	}
	aa = r
	goto x
q:
	u = c
	r = l + 1
	goto j
r:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(e)
	goto q
h:
	switch e {
	case 0:
		i = 48
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38:
		goto r
	case 10:
		goto aN
	case 13:
		goto aO
	case 26:
		goto aP
	case 34, 39:
		goto aQ
	default:
	}
	if e != 92 {
		goto r
	}
	i = e
	goto e
b:
	k = 0
	goto g
d:
	k = f
	goto g
p:
	f = 4
	goto d
aA:
	aV = 0
	aW = h - c
	if aW < 2 {
		f = aV
		goto d
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((b0+1)&255) < 130 {
		f = aV
		goto d
	}
	aX = 2
	Z = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if Z < -1 {
		f = aX
		goto d
	}
	if 192 < uint32((Z-127)&255) {
		f = aX
		goto d
	}
	if uint32(aW) < 4 {
		goto b
	}
	if 9 < uint32((Z-48)&255) {
		goto b
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((b1+1)&255) < 130 {
		goto b
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if 10 <= uint32((b2-48)&255) {
		goto b
	}
	goto p
az:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 31 <= uint32((aS+127)&255) {
		goto aR
	}
	if h-c < 2 {
		goto b
	}
aS:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((Y+-64)&255) < 63 {
		f = 2
		goto d
	}
	if 0 <= base.I32_extend8_s(Y) {
		goto b
	}
	if uint32(Y&255) < 253 {
		goto aT
	}
	aU = 0
aU:
	k = aU
	goto g
ay:
	X = 0
	aQ = c + 2
	if uint32(h) < uint32(aQ) {
		f = X
		goto d
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch bY&252 - 216 {
	case 0:
		goto aV
	default:
	case 4:
		f = X
		goto d
	}
	k = 2
	goto g
ax:
	if uint32(h) <= uint32(c) {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(p) < 194 {
		goto b
	}
	if uint32(p) <= 223 {
		goto aW
	}
	if uint32(p) <= 239 {
		goto aX
	}
	if 244 < uint32(p) {
		goto b
	}
	if uint32(h) < uint32(c+4) {
		goto b
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -65 < W {
		goto b
	}
	bW = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if -65 < bW {
		goto b
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	if -65 < bX {
		goto b
	}
	if base.B2i32(p == 240)&base.B2i32(uint32(W) < 4294967184) != 0 {
		goto b
	}
	aP = 4
	if p != 244 {
		f = aP
		goto d
	}
	if uint32(W) < 4294967184 {
		f = aP
		goto d
	}
	goto b
aw:
	D = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= D {
		goto b
	}
	E = h - c
	bP = base.B2i32(E < 2)
	if E < 2 {
		goto s
	}
	if 93 < uint32((D+95)&255) {
		goto s
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((bQ+1)&255) < 162 {
		goto b
	}
	k = 2
	goto g
av:
	if uint32(h) <= uint32(c) {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(C) < 194 {
		goto b
	}
	if uint32(C) <= 223 {
		goto aY
	}
	if 239 < uint32(C) {
		goto b
	}
	if uint32(h) < uint32(c+3) {
		goto b
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -65 < aL {
		goto b
	}
	bO = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if -65 < bO {
		goto b
	}
	aM = 3
	if C != 224 {
		f = aM
		goto d
	}
	if uint32(aL) <= 4294967199 {
		goto b
	}
	f = aM
	goto d
au:
	U = 0
	if h-c < 2 {
		f = U
		goto d
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 125 < uint32((bM+127)&255) {
		f = U
		goto d
	}
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((V+-64)&255) < 63 {
		goto aZ
	}
	if 0 <= V {
		f = U
		goto d
	}
	if V != -1 {
		goto a0
	}
	aK = 0
a1:
	k = aK
	goto g
at:
	T = 0
	if h-c < 2 {
		f = T
		goto d
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 86 < uint32((bL+95)&255) {
		f = T
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(aI) < 161 {
		f = T
		goto d
	}
	if aI != 255 {
		goto a2
	}
	aJ = 0
a3:
	k = aJ
	goto g
as:
	aG = 0
	if h-c < 2 {
		f = aG
		goto d
	}
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= bJ {
		f = aG
		goto d
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 162 <= uint32((bK+1)&255) {
		goto a4
	}
	aH = 0
a5:
	k = aH
	goto g
ar:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 31 <= uint32((aD+127)&255) {
		goto a6
	}
	if h-c < 2 {
		goto b
	}
a7:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((S+-64)&255) < 63 {
		f = 2
		goto d
	}
	if 0 <= base.I32_extend8_s(S) {
		goto b
	}
	if uint32(S&255) < 253 {
		goto a8
	}
	aF = 0
a9:
	k = aF
	goto g
aq:
	B = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= B {
		goto b
	}
	if 162 <= uint32((B+1)&255) {
		goto ba
	}
	if B == -114 {
		goto bb
	}
	if h-c < 3 {
		goto b
	}
	if B != -113 {
		goto b
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((bH+1)&255) < 162 {
		goto b
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((bI+1)&255) < 162 {
		goto b
	}
	k = 3
	goto g
aB:
	k = 2
	goto g
aC:
	aC = 2
	goto aD
ba:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((bF+1)&255) < 162 {
		goto b
	}
	f = 2
	goto d
bb:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 63 <= uint32((bG+95)&255) {
		goto b
	}
	f = 2
	goto d
a6:
	aE = 0
	if h-c < 2 {
		f = aE
		goto d
	}
	if uint32((aD+32)&255) < 29 {
		goto a7
	}
	f = aE
	goto d
a8:
	aF = 2
	goto a9
a4:
	aH = 2
	goto a5
a2:
	aJ = 2
	goto a3
aZ:
	k = 2
	goto g
a0:
	aK = 2
	goto a1
aY:
	if uint32(h) < uint32(c+2) {
		goto b
	}
	bN = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -64 <= bN {
		goto b
	}
	f = A
	goto d
s:
	if E < 2 {
		goto t
	}
	if D != -114 {
		goto t
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 63 <= uint32((bR+95)&255) {
		goto b
	}
	k = 2
	goto g
t:
	if E < 3 {
		goto b
	}
	if D != -113 {
		goto b
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((bS+1)&255) < 162 {
		goto b
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((bT+1)&255) < 162 {
		goto b
	}
	k = 3
	goto g
aW:
	if uint32(h) < uint32(c+2) {
		goto b
	}
	bU = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -64 <= bU {
		goto b
	}
	f = A
	goto d
aX:
	if uint32(h) < uint32(c+3) {
		goto b
	}
	aN = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -65 < aN {
		goto b
	}
	bV = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if -65 < bV {
		goto b
	}
	aO = 3
	if p != 224 {
		f = aO
		goto d
	}
	if uint32(aN) <= 4294967199 {
		goto b
	}
	f = aO
	goto d
aV:
	if uint32(h) < uint32(c+4) {
		f = X
		goto d
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if bZ&252 == 220 {
		goto bc
	}
	aR = 0
bd:
	k = aR
	goto g
bc:
	aR = 4
	goto bd
aR:
	aT = 0
	if h-c < 2 {
		f = aT
		goto d
	}
	if uint32((aS+32)&255) < 29 {
		goto aS
	}
	f = aT
	goto d
aT:
	aU = 2
	goto aU
aE:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(b3)
	if k == 1 {
		goto q
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(b4)
	if k == 2 {
		goto be
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(b5)
	if k == 3 {
		goto bf
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l)+3)) = uint8(b6)
	u = c + 3
	r = l + 4
	goto j
be:
	u = c + 1
	r = l + 2
	goto j
bf:
	u = c + 2
	r = l + 3
	goto j
aK:
	if e != 0 {
		goto bg
	}
	a1 = 48
bh:
	i = a1
	goto e
u:
	if e == 0 {
		goto h
	}
	if a0 == 1 {
		goto h
	}
	i = e
	goto e
bi:
	if e == 143 {
		goto bj
	}
	aZ = 1
bk:
	a0 = aZ
	goto u
aM:
	if 224 < uint32((e+96)&255) {
		goto bl
	}
	if uint32((e+3)&255) < 227 {
		goto h
	}
	i = e
	goto e
aL:
	if e == 142 {
		goto bm
	}
	if uint32((e+95)&255) < 94 {
		goto bn
	}
	if e == 143 {
		goto bo
	}
	aY = 1
bp:
	a0 = aY
	goto u
aJ:
	if uint32((e+1)&255) < 130 {
		goto h
	}
	i = e
	goto e
aI:
	if uint32((e+8)&255) < 169 {
		goto h
	}
	i = e
	goto e
aH:
	if uint32((e+1)&255) < 162 {
		goto h
	}
	i = e
	goto e
aG:
	if 224 < uint32((e+96)&255) {
		goto bq
	}
	if uint32((e+3)&255) < 227 {
		goto h
	}
	i = e
	goto e
aF:
	if e == 142 {
		goto br
	}
	if 94 <= uint32((e+95)&255) {
		goto bi
	}
	i = e
	goto e
br:
	i = e
	goto e
bq:
	i = e
	goto e
bm:
	i = e
	goto e
bn:
	i = e
	goto e
bo:
	aY = 3
	goto bp
bl:
	i = e
	goto e
bj:
	aZ = 3
	goto bk
bg:
	a1 = e
	goto bh
aP:
	i = 90
	goto e
aQ:
	i = e
	goto e
aO:
	i = 114
	goto e
aN:
	i = 110
	goto e
}
func Fn8817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, W, X, t, c, Y, Z, b, d, f, aa, ab, ac, ad, u, ae int32
	var af, ag, ah, n, v, ai, aj, ak, al, w, am, an, ao, g, x, o int32
	var ap, y, i, aq, z, A, h, ar, as, at, au, av, aw, ax, ay, az int32
	var p, B, C, j, e, D, E, aA, aB, aC, F, aD, aE, aF, G, q int32
	var r, H, aG, aH, aI, I, aJ, J, K, L, N, aK, aL, aM, O, s int32
	var P, Q, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var R, a1, a2, a3, S, a4, T, a5, U, a6, a7, a8, a9, ba, V, k int32
	var bb int32
	var bc, bd, be, bf int64
	l = 0
	W = m.G0
	m.G0 = W - 32
	X = m.G0
	if X < l {
		goto h
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(t)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if Y == t {
		goto i
	}
	V = l
j:
	k = V
d:
	bb = m.G0
	m.G0 = bb + 32
	return k
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = *(*int32)(unsafe.Add(a, uint32(c)+48))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = d + 692
	aa = *(*int32)(unsafe.Add(a, uint32(d)+696))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 4 {
		goto k
	}
	if b == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	w = m.T0[al].(func(*base.Module, int32, int32) int32)(m, d, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	switch w {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aZ != 1 {
		goto b
	}
o:
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(a0)
	R = *(*int32)(unsafe.Add(a, uint32(d)+84))
	a1 = *(*int32)(unsafe.Add(a, uint32(R)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	m.T0[a2].(func(*base.Module, int32))(m, R)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+84))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	*(*int32)(unsafe.Add(a, uint32(S))) = a4
	T = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = T
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+696))
	U = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if T&8 != 0 {
		goto p
	}
	m.T0[U].(func(*base.Module, int32, int32))(m, f, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
b:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn8575(m, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 == 0 {
		ba = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		*(*int32)(unsafe.Add(a, uint32(ba)+4)) = v
		V = w
		goto j
	}
a:
	return 0
k:
	u = *(*int32)(unsafe.Add(a, uint32(d)+128))
	ae = *(*int32)(unsafe.Add(a, _consts[90]))
	af = *(*int32)(unsafe.Add(a, uint32(u)+556))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	m.T0[ag].(func(*base.Module, int32, int32, int32, int32))(m, u, 2014, 9209277, ae)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	k = 1
	goto d
l:
	k = 1
	goto d
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+564))
	if J == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+128))
	L = b + 557
	N = b + 44
	aK = *(*int32)(unsafe.Add(a, uint32(K)+556))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	m.T0[aL].(func(*base.Module, int32, int32, int32, int32))(m, K, J, L, N)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if O == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(O)+80))
	P = *(*int32)(unsafe.Add(a, uint32(s)+556))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+564))
	if Q != 0 {
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(P)))
	m.T0[aP].(func(*base.Module, int32))(m, s)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
e:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+696))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.T0[aS].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 6 {
		goto r
	}
s:
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(aY)
	goto b
m:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if an != 0 {
		goto o
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ao != 0 {
		goto t
	}
	g = 39
u:
	x = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if x != 1 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, _consts[92]))
	if o == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if g == ap {
		goto f
	}
	y = o + g<<3
	bd = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = bd + 1
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+780))
	if x == 0 {
		goto g
	}
	if i == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if g == aq {
		goto g
	}
	z = i + g<<3
	be = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = be + 1
g:
	if l1 == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	h = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+40))
	as = *(*int32)(unsafe.Add(a, uint32(d)+716))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+52)))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = m.T0[au].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c+32, A, h, ar, at, i)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto v
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if p == 0 {
		goto c
	}
	if h == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = 0
	if h != 1 {
		goto w
	}
	r = C
x:
	H = B + r<<4
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if aG == 6 {
		goto y
	}
	I = l
z:
	*(*int32)(unsafe.Add(a, uint32(p+r<<2))) = I
c:
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(aJ)
	bf = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bf + 1
	goto b
t:
	g = 41
	goto u
v:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn8575(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = v
	k = 1
	goto d
w:
	j = p
	e = B
	D = C
A:
	E = 0
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if aA == 6 {
		goto B
	}
	F = E
C:
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e+24))))
	if aD == 6 {
		goto D
	}
	G = E
E:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = G
	q = D + 2
	if h&-2 != q {
		j = j + 8
		e = e + 32
		D = q
		goto A
	}
	if h&1 == 0 {
		goto c
	}
	r = q
	goto x
B:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	F = aC
	goto C
D:
	aE = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	G = aF
	goto E
y:
	aH = *(*int32)(unsafe.Add(a, uint32(H)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	I = aI
	goto z
q:
	aN = *(*int32)(unsafe.Add(a, uint32(P)+4))
	m.T0[aN].(func(*base.Module, int32, int32, int32, int32))(m, s, Q, L, N)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto e
r:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+696))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	m.T0[aW].(func(*base.Module, int32, int32))(m, f, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto s
p:
	m.T0[U].(func(*base.Module, int32, int32))(m, f, 5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9156(m *base.Module, l0 int32) int32 {
	a := m.M
	var ag, e, B, i, b, g, ah, ai, aj, ak, C, j, q, k, r, l int32
	var s, D, al, am, an, ao, E, h, t, u, F, ap, n, G, v, aq int32
	var ar, H, I, as, at, J, w, au, av, K, L, aw, ax, ay, az, aA int32
	var N, O, c, P, aB, aC, aD, aE, aF, x, Q, y, R, o, S, T int32
	var aG, U, aH, V, aI, aJ, aK, aL, W, d, aM, aN, aO, aP, X, aQ int32
	var aR, z, Y, A, Z, p, aa, ab, aS, ac, aT, ad, aU, aV, aW, aX int32
	var ae, f int32
	var af int64
	ag = m.G0
	e = ag - 16
	m.G0 = e
	af = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(e))) = af
	B = -1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if i == 0 {
		f = B
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if b == 0 {
		f = B
		goto a
	}
	g = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, b, l0, e+8, e, g, 2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	switch aj {
	case 0:
		goto c
	case 1:
		f = g
		goto a
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if C == 0 {
		goto k
	}
	q = C
	r = e
	s = e + 8
	j = q
	k = r
	l = s
l:
	D = 0
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.T0[am].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, b, j, k, l, D, D)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	switch an {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	E = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if E != 0 {
		q = E
		r = l
		s = k
		j = q
		k = r
		l = s
		goto l
	}
	h = l
m:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if t == 0 {
		f = g
		goto a
	}
	u = t
	F = 0
n:
	ap = *(*int32)(unsafe.Add(a, uint32(u)+16))
	n = ap + F
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if G != 0 {
		u = G
		F = n
		goto n
	}
	if n == 0 {
		f = g
		goto a
	}
	if b+8 == i {
		goto o
	}
	if i != b+24 {
		f = g
		goto a
	}
	d = t
p:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	X = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, b, aM, aN)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if 0 < X {
		goto q
	}
r:
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z != 0 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Z == 0 {
		p = A
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = A
	p = A
e:
	if p == 0 {
		goto t
	}
	ab = p
u:
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = z
v:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ac = aS - 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ac
	if ac != 0 {
		goto f
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if aT != 1 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	if aU == 1 {
		goto w
	}
	Fn9438(m, ad)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
g:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	if aW == 1 {
		goto x
	}
	Fn9438(m, d)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
f:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if ae != 0 {
		d = ae
		goto p
	}
	f = 0
a:
	m.G0 = e + 16
	return f
d:
	f = 0
	goto a
c:
	f = -1
	goto a
b:
	return 0
k:
	h = e
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if v <= 0 {
		goto y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+120))
	H = ar - v
	if H != 0 {
		goto z
	}
A:
	as = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	J = at - as
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	w = J
B:
	au = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if uint32(au-w) < uint32(n) {
		goto C
	}
D:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if O == 0 {
		goto d
	}
	c = O
E:
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if P != 0 {
		goto F
	}
G:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aE + aF
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x != 0 {
		goto H
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R == 0 {
		o = y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = y
	o = y
h:
	if o == 0 {
		goto I
	}
	T = o
J:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = x
K:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	U = aG - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = U
	if U != 0 {
		goto i
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if aH != 1 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if aI == 1 {
		goto L
	}
	Fn9438(m, V)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
j:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if aK == 1 {
		goto M
	}
	Fn9438(m, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
i:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if W != 0 {
		c = W
		goto E
	}
	f = 0
	goto a
y:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	w = aq
	goto B
z:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	base.MemoryCopy(m, I, v+I, H)
	goto A
C:
	av = *(*int32)(unsafe.Add(a, uint32(b)+124))
	K = av + (w + n)
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if aw&1 != 0 {
		goto N
	}
	az = Fn9486(m, L, K)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	N = az
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto D
N:
	ax = Fn9492(m, L, K)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	N = ax
	goto O
F:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, aB+aC, aD, P)
	goto G
H:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(x))) = Q
	o = Q
	goto h
I:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if S == 0 {
		goto K
	}
	T = S
	goto J
L:
	Fn27978(m, V)
	a = m.M
	goto j
M:
	Fn27978(m, c)
	a = m.M
	goto i
q:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR + X
	goto r
s:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Y
	p = Y
	goto e
t:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aa == 0 {
		goto v
	}
	ab = aa
	goto u
w:
	Fn27978(m, ad)
	a = m.M
	goto g
x:
	Fn27978(m, d)
	a = m.M
	goto f
}
func Fn9338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, b, l, g, Z, t, aa, u, ab, ac, n, ad, v, ae, o, af int32
	var w, x, ag, ah, h, p, ai, aj, y, z, A, B, ak, C, al, c int32
	var am, an, ao, D, ap, aq, ar, E, i, as, F, at, au, e, G, H int32
	var av, aw, ax, ay, az, aA, I, aB, J, aC, aD, q, aE, K, aF, r int32
	var aG, L, N, aH, aI, j, s, aJ, aK, O, P, Q, R, aL, S, aM int32
	var d, aN, aO, aP, T, aQ, aR, aS, U, k, aT, V, aU, aV, f, W int32
	var X, aW int32
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	b = Y + l2<<4
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if l == 254 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if g == 255 {
		goto a
	}
	if base.B2i32(l != 255)&base.B2i32(g != 254) == 0 {
		goto g
	}
	if uint32(g) < 252 {
		goto a
	}
	if l == g {
		goto h
	}
i:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aA == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aB - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto e
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if K&65280 != 0 {
		goto j
	}
k:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(r)+40))
	L = aG + l2<<5
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if 0 <= N {
		goto l
	}
m:
	S = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if S == 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = S
n:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aN < 0 {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	f = aR
b:
	W = *(*int32)(unsafe.Add(a, uint32(d)+44))
	X = aM + int32(uint32(W)>>3)&536870908
	aW = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = int32(int64(aW) | int64(int32(1)<<(uint(W)%32)))
	if f != 0 {
		d = f
		goto n
	}
a:
	return
g:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if Z == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	u = aa - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto e
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if v&65280 != 0 {
		goto p
	}
q:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(o)+40))
	w = af + l2<<5
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if 0 <= x {
		goto r
	}
s:
	C = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if C == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = C
t:
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if am < 0 {
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	e = aq
c:
	G = *(*int32)(unsafe.Add(a, uint32(c)+44))
	H = al + int32(uint32(G)>>3)&536870908
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = int32(int64(av) | int64(int32(1)<<(uint(G)%32)))
	if e != 0 {
		c = e
		goto t
	}
	goto a
e:
	return
p:
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ae + 1
	goto q
r:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+36))
	h = x
v:
	p = ah + h*36
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if l2 != ai {
		goto w
	}
	z = 24
x:
	A = *(*int32)(unsafe.Add(a, uint32(z+p)))
	B = ag + int32(uint32(h)>>3)&536870908
	ak = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = int32(int64(int32(1)<<(uint(h)%32)) | int64(ak))
	if 0 <= A {
		h = A
		goto v
	}
	goto s
w:
	aj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aj == l2 {
		goto y
	}
	y = 32
z:
	z = y
	goto x
y:
	y = 28
	goto z
A:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+64))
	E = D
	i = 0
B:
	as = *(*int32)(unsafe.Add(a, uint32(i+ar)))
	if as == l2 {
		goto C
	}
	F = E - 1
	if F != 0 {
		E = F
		i = i + 4
		goto B
	}
	e = 0
	goto c
u:
	an = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+48))
	D = *(*int32)(unsafe.Add(a, uint32(an+ao*56)+20))
	if D != 0 {
		goto A
	}
	e = 0
	goto c
C:
	at = *(*int32)(unsafe.Add(a, uint32(c)+56))
	au = *(*int32)(unsafe.Add(a, uint32(at+i)))
	e = au
	goto c
h:
	aw = *(*int32)(unsafe.Add(a, uint32(l3)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	if ax == az {
		goto a
	}
	goto i
j:
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aF + 1
	goto k
l:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(r)+36))
	j = N
D:
	s = aI + j*36
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if l2 != aJ {
		goto E
	}
	P = 24
F:
	Q = *(*int32)(unsafe.Add(a, uint32(P+s)))
	R = aH + int32(uint32(j)>>3)&536870908
	aL = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = int32(int64(int32(1)<<(uint(j)%32)) | int64(aL))
	if 0 <= Q {
		j = Q
		goto D
	}
	goto m
E:
	aK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aK == l2 {
		goto G
	}
	O = 32
H:
	P = O
	goto F
G:
	O = 28
	goto H
I:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+64))
	U = T
	k = 0
J:
	aT = *(*int32)(unsafe.Add(a, uint32(k+aS)))
	if aT == l2 {
		goto K
	}
	V = U - 1
	if V != 0 {
		U = V
		k = k + 4
		goto J
	}
	f = 0
	goto b
o:
	aO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+48))
	T = *(*int32)(unsafe.Add(a, uint32(aO+aP*56)+20))
	if T != 0 {
		goto I
	}
	f = 0
	goto b
K:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+56))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+k)))
	f = aV
	goto b
}
func Fn10290(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, f, U, p, z, A, V, k, n, B, C, D, E, b, q, F int32
	var W, X, Y, g, Z, aa, ab, ac, ad, G, ae, H, af, ag, ah, ai int32
	var aj, h, ak, al, am, an, ao, I, ap, aq, c, i, ar, J, as, at int32
	var au, av, r, aw, d, ax, o, ay, az, s, aA, aB, aC, aD, aE, K int32
	var aF, t, aG, e, u, aH, L, aI, l, aJ, v, aK, aL, w, N, aM int32
	var j, aN, O, aO, aP, aQ, aR, aS, aT, x, aU, P, aV, Q, aW, aX int32
	var aY, y, aZ, R, a0, S, a1, a2, a3 int32
	T = m.G0
	f = T - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + U
	z = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if z == 12 {
		goto l
	}
	k = p
	n = z
m:
	B = n & 255
	if B == 7 {
		goto n
	}
	if B == 10 {
		goto o
	}
	b = k
	q = n
p:
	F = q & 255
	if F != 8 {
		goto q
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10285(m, g, l0+aa, ab, l1, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	G = ad - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto b
	}
	Fn11591(m, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + aT
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aU == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	aV = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aV - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	Fn11795(m, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
f:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = l0 + aY
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if aZ == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	a0 = *(*int32)(unsafe.Add(a, uint32(R)))
	S = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	Fn11795(m, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
g:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	return a3 + 56
l:
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	k = A
	n = V
	goto m
d:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aR == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aS)+8)) = 1
	goto b
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(ar) < 2 {
		goto r
	}
	J = Fn11278(m, i)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if at&64 != 0 {
		r = J
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = au - 1
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	r = av
h:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = Fn10291(m, r, l0+aw, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if ay == 0 {
		e = d
		goto i
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if az == 10 {
		goto s
	}
	t = d
t:
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aG
	e = t
i:
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	aH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	L = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if L&65280 == 0 {
		l = e
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aI + 1
	l = e
j:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aJ == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + aL
	N = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	if N&65280 == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aM + 1
k:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	O = aN - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O == 0 {
		goto u
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aP&-1008 != 0 {
		goto b
	}
	Fn11207(m, j)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
n:
	c = k
	goto c
o:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = C + 8
	E = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if E == 7 {
		c = D
		goto c
	}
	b = D
	q = E
	goto p
v:
	if uint32(q&255) <= 2 {
		goto w
	}
	Fn10286(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto d
q:
	if F != 6 {
		goto v
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10284(m, b, l0+W, X, l1, l0)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		goto b
	}
a:
	return 0
w:
	if n&255 != 10 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	af = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if af == 0 {
		goto e
	}
	ag = Fn10094(m, H)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto e
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ai&6 == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aj)+8)) = 0
	goto b
e:
	h = Fn11253(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	if al != 2 {
		c = b
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = am + 1
	Fn11863(m, 8192, 8909013, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	I = ao - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		c = b
		goto c
	}
	Fn11314(m, h)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto d
r:
	r = i
	goto h
s:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aA != 0 {
		goto x
	}
	K = s + 8
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if aF == 0 {
		e = K
		goto i
	}
	t = K
	goto t
x:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aD = Fn10099(m, d, o, 1, int32(uint32(aC)>>31), f+12)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	l = aD
	goto j
u:
	Fn11795(m, j)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10325(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var al, e, am, b, c, O, an, ao, n, ap, o, aq, ar, g, as, u int32
	var at, au, d, v, av, aw, ax, ay, h, P, az, Q, aA, w, x, R int32
	var aB, S, y, T, p, q, aC, U, aD, aE, V, z, W, A, r, X int32
	var aF, aG, aH, aI, aJ, aK, B, aL, aM, C, Y, aN, D, aO, Z, aP int32
	var aQ, E, aa, F, aR, aS, aT, f, aU, aV, G, aW, aX, aY, aZ, a0 int32
	var ab, a1, H, a2, k, a3, s, a4, I, a5, a6, J, ac, a7, i, a8 int32
	var a9, ba, bb, bc, bd, be, bf, K, bg, l, ad, ae, af, bh, L, ag int32
	var bi, t, bj, ah, bk, bl, N, bm, ai, bn, aj, bo, bp, j, bq, ak int32
	var br, bs, bt, bu int32
	var bv, bw int64
	_, _ = ax, aI
	al = m.G0
	e = al - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b = l0 + am
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = an + ao
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if O != ap {
		i = c
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if 16 <= o {
		goto m
	}
	if o < 0 {
		goto n
	}
	if o&4 == 0 {
		i = c
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(D)+28))
	if aO&33554431 != 0 {
		goto o
	}
	Z = 0
p:
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	E = Z
	aa = aP
q:
	F = c + aa
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if aR == 0 {
		i = c
		goto c
	}
	if E == 0 {
		f = F
		goto g
	}
	aS = Fn10315(m, E, F, b, e+12, 0, l0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	K = aS
r:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bg == 0 {
		goto e
	}
	if K == 0 {
		goto e
	}
	l = K
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ad&65280 == 0 {
		t = l
		goto h
	}
	if ad&255 == 10 {
		goto t
	}
	L = l
u:
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	bi = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bi + 1
	t = L
h:
	bw = *(*int64)(unsafe.Add(a, uint32(t)))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = l0 + bj
	bk = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(ah))) = bw
e:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	N = l0 + bl
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if bm == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	bn = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bn - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	Fn11795(m, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if j == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = bq - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak == 0 {
		goto v
	}
	bs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bs&-1008 != 0 {
		goto d
	}
	Fn11207(m, j)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
d:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 16
	return bu + 56
c:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+24))
	be = m.T0[bd].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, a9, b, ba+bb)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	K = be
	goto r
g:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aU == 0 {
		k = f
		goto i
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aV == 10 {
		goto w
	}
	H = f
x:
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a2
	k = H
i:
	bv = *(*int64)(unsafe.Add(a, uint32(b)))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(k))) = bv
	s = k
y:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a4 == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = l0 + a6
	ac = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	if ac&65280 == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = a7 + 1
	goto b
m:
	aq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	E = aq
	aa = o
	goto q
z:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aQ == 0 {
		goto e
	}
	l = 25636024
	goto s
n:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1073741824 <= uint32(as) {
		goto A
	}
	d = c
	v = O
B:
	av = *(*int32)(unsafe.Add(a, uint32(v)+204))
	if av != 0 {
		goto j
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aw&128 == 0 {
		goto j
	}
	ax = Fn11534(m, d)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
j:
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h != 0 {
		goto C
	}
D:
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(X)+204))
	if aF != 0 {
		i = d
		goto c
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(X)+17)))
	if aG&128 == 0 {
		i = d
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aI = Fn11284(m, aH, g, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aK == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = l0 + aM
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	if Y&65280 == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aN + 1
	goto b
A:
	u = Fn11492(m, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if u == 0 {
		goto z
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)+16))
	d = u
	v = au
	goto B
a:
	return 0
C:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 2 <= uint32(P) {
		goto E
	}
	w = h
F:
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+12))
	S = *(*int32)(unsafe.Add(a, uint32(x+(R|aB)<<2)))
	if S == -1 {
		goto G
	}
	y = S + x
	T = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if T == g {
		A = y
		goto k
	}
	p = y
	q = T
H:
	aC = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aC != R {
		goto f
	}
	if q == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if U != aD {
		goto f
	}
	aE = Fn27942(m, q+16, g+16, U)
	a = m.M
	if aE == 0 {
		A = p
		goto k
	}
f:
	V = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if V == -1 {
		goto I
	}
	z = V + x
	W = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if W != g {
		p = z
		q = W
		goto H
	}
	A = z
k:
	r = A
l:
	if r != 0 {
		f = r
		goto g
	}
	goto D
E:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if az&64 == 0 {
		goto J
	}
K:
	Q = Fn11278(m, h)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Q
	w = Q
	goto F
J:
	*(*int32)(unsafe.Add(a, uint32(h))) = P - 1
	goto K
G:
	r = 0
	goto l
I:
	r = 0
	goto l
o:
	Z = D
	goto p
w:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if aW != 0 {
		goto L
	}
	ab = G + 8
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+17)))
	if a1 == 0 {
		k = ab
		goto i
	}
	H = ab
	goto x
L:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	aZ = Fn10099(m, f, b, 2, int32(uint32(aY)>>31), e+12)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	s = aZ
	goto y
t:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	af = ae + 8
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+17)))
	if bh == 0 {
		t = af
		goto h
	}
	L = af
	goto u
v:
	Fn11795(m, j)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn10797(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, ao, k, C, D, E, ap, F, d, G, l, H, aq, ar, as, I int32
	var at, J, au, K, L, n, av, aw, N, r, s, ax, ay, az, t, aA int32
	var O, P, aB, aC, aD, aE, aF, i, u, Q, aG, R, v, S, o, p int32
	var aH, T, aI, aJ, U, w, V, x, y, e, W, aK, z, X, aL, aM int32
	var g, Y, aN, Z, aO, aP, aa, ab, aQ, aR, aS, ac, ad, aT, b, ae int32
	var aU, aV, af, ag, A, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, c int32
	var a6, h, a7, a8, ah, a9, ai, ba, bb, aj, ak, bc, bd, be, al, am int32
	var bf, q, bg, bh, j int32
	var B, bi, an float64
	_, _, _, _ = aO, aR, ba, bd
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + ao
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if C != 7 {
		goto q
	}
	F = k
r:
	d = *(*int32)(unsafe.Add(a, uint32(F)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if G == 6 {
		goto s
	}
	if G == 4 {
		goto t
	}
	ax = Fn10789(m, d, f, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, _consts[93]))
	if az != 0 {
		goto j
	}
	e = ax
k:
	W = 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aK&W == 0 {
		goto u
	}
	if e == 0 {
		h = W
		goto d
	}
	b = e
v:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ae != 10 {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	b = a6 + 8
	goto v
c:
	return j
e:
	bg = Fn10119(m, l0, q)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	j = bg
	goto c
x:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ah != 18 {
		goto y
	}
	if h != 0 {
		goto z
	}
	ba = 25491588
	bb = *(*int32)(unsafe.Add(a, _consts[94]))
	aj = bb - 1
	*(*int32)(unsafe.Add(a, _consts[94])) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aj == 0 {
		goto A
	}
B:
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if bc == 1 {
		q = ak
		goto e
	}
	j = ak
	goto c
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	return a8
d:
	a7 = *(*int32)(unsafe.Add(a, _consts[93]))
	if a7 == 0 {
		goto x
	}
	goto j
s:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(u+(Q|aG)<<2)))
	if R == -1 {
		goto C
	}
	v = R + u
	S = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if S == i {
		x = v
		goto l
	}
	o = v
	p = S
D:
	aH = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aH != Q {
		goto g
	}
	if p == 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if T != aI {
		goto g
	}
	aJ = Fn27942(m, p+16, i+16, T)
	a = m.M
	if aJ == 0 {
		x = o
		goto l
	}
g:
	U = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if U == -1 {
		goto E
	}
	w = U + u
	V = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if V != i {
		o = w
		p = V
		goto D
	}
	x = w
l:
	y = x
m:
	e = y
	goto k
n:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aA == 1 {
		goto F
	}
	O = 0
G:
	P = f + O
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aB&1 == 0 {
		goto H
	}
	aE = Fn10791(m, t, P, l0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	h = aE
	goto d
q:
	if C != 10 {
		t = k
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	E = D + 8
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if ap != 7 {
		t = E
		goto n
	}
	F = E
	goto r
t:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	H = 0
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aq&4 != 0 {
		goto I
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J+(au|l)<<2)))
	if K == -1 {
		r = H
		goto h
	}
	L = K
J:
	n = L + J
	av = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if av != l {
		goto o
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if aw != 0 {
		goto o
	}
	s = n
p:
	e = s
	goto k
h:
	s = r
	goto p
I:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(l) < uint32(ar) {
		goto K
	}
L:
	s = 0
	goto p
K:
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	I = as + l<<4
	at = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if at != 0 {
		r = I
		goto h
	}
	goto L
M:
	r = H
	goto h
o:
	N = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if N != -1 {
		L = N
		goto J
	}
	goto M
b:
	return 0
F:
	O = 16
	goto G
H:
	aC = Fn10790(m, t, P, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	h = aC
	goto d
C:
	y = 0
	goto m
E:
	y = 0
	goto m
u:
	z = 0
	if e == z {
		g = z
		goto i
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if uint32(X) < 2 {
		g = z
		goto i
	}
	if X != 10 {
		g = 1
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+16)))
	g = base.B2i32(aM != 1)
i:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Y != 18 {
		goto N
	}
	if g != 0 {
		goto O
	}
	aO = 25491588
	aP = *(*int32)(unsafe.Add(a, _consts[94]))
	aa = aP - 1
	*(*int32)(unsafe.Add(a, _consts[94])) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aa == 0 {
		goto P
	}
Q:
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if aQ == 1 {
		q = ab
		goto e
	}
	j = ab
	goto c
R:
	if g == 0 {
		goto S
	}
	aR = 25491588
	aS = *(*int32)(unsafe.Add(a, _consts[94]))
	ac = aS - 1
	*(*int32)(unsafe.Add(a, _consts[94])) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ac == 0 {
		goto T
	}
U:
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if aT == 1 {
		q = ad
		goto e
	}
	j = ad
	goto c
N:
	if Y == 34 {
		goto R
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g != 0 {
		goto V
	}
	Z = 2
W:
	*(*int32)(unsafe.Add(a, uint32(l0+aN)+8)) = Z
	return l1 + 28
V:
	Z = 3
	goto W
O:
	return l1 + 56
P:
	*(*int32)(unsafe.Add(a, _consts[94])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto Q
S:
	return l1 + 56
T:
	*(*int32)(unsafe.Add(a, _consts[94])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto U
X:
	h = c ^ 1
	goto d
w:
	switch ae - 3 {
	case 0:
		goto f
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	case 5:
		goto ac
	case 6:
		goto ad
	default:
	}
ae:
	c = 0
a:
	goto X
ad:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	c = base.B2i32(a5 != 0)
	goto a
ac:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if a1 == 3283 {
		goto af
	}
	a2 = Fn11660(m, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	c = a2
	goto a
ab:
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+24))
	c = base.B2i32(aY != 0)
	goto a
f:
	c = 1
	goto a
aa:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if 1 < uint32(ag) {
		goto f
	}
	A = 0
	if ag == A {
		c = A
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(af)+16)))
	if aW == 48 {
		c = A
		goto a
	}
	goto f
Z:
	B = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(B, B) != 0 {
		goto ag
	}
	an = B
ah:
	if base.F64_ne(an, float64(0)) != 0 {
		goto f
	}
	goto ae
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	c = base.B2i32(aU != 0)
	goto a
ag:
	Fn11636(m, 18)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)))
	an = bi
	goto ah
af:
	c = 1
	goto a
ai:
	if h == 0 {
		goto aj
	}
	bd = 25491588
	be = *(*int32)(unsafe.Add(a, _consts[94]))
	al = be - 1
	*(*int32)(unsafe.Add(a, _consts[94])) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if al == 0 {
		goto ak
	}
al:
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if bf != 1 {
		j = am
		goto c
	}
	q = am
	goto e
y:
	if ah == 34 {
		goto ai
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h != 0 {
		goto am
	}
	ai = 2
an:
	*(*int32)(unsafe.Add(a, uint32(l0+a9)+8)) = ai
	return l1 + 28
am:
	ai = 3
	goto an
z:
	return l1 + 56
A:
	*(*int32)(unsafe.Add(a, _consts[94])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto B
aj:
	return l1 + 56
ak:
	*(*int32)(unsafe.Add(a, _consts[94])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto al
}
func Fn10831(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, j, P, d, s, t, u, Q, v, w, R, S, T, x, b, U int32
	var V, y, W, X, n, Y, z, Z, A, aa, ab, ac, ad, ae, e, af int32
	var f, B, ag, o, ah, ai, aj, p, ak, al, am, k, an, ao, ap, aq int32
	var ar, as, at, g, au, h, i, C, av, aw, ax, D, ay, az, aA, aB int32
	var l, aC, aD, E, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, F, G int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, q, aW, H, aX, I, aY, aZ, a0 int32
	var a1, a2, a3, J, K, a4, a5, a6, L, N, a7, r, a8, a9, c int32
	var ba, bb int64
	_, _, _, _ = aq, aM, a2, a5
	O = m.G0
	j = O - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + P
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s != 7 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = Fn9460(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	ba = *(*int64)(unsafe.Add(a, uint32(d)+4))
	B = l0 + ae
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 778
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(ag) < 2 {
		goto j
	}
	o = Fn11278(m, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ai&64 != 0 {
		p = o
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aj - 1
	p = o
e:
	ak = Fn11274(m, p, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+am)+12)) = ak
	c = l1 + 28
c:
	m.G0 = j + 16
	return c
d:
	a8 = Fn10119(m, l0, r)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	c = a8
	goto c
k:
	a5 = 25491588
	a6 = *(*int32)(unsafe.Add(a, _consts[94]))
	L = a6 - 1
	*(*int32)(unsafe.Add(a, _consts[94])) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == 0 {
		goto l
	}
m:
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if a7 != 1 {
		c = N
		goto c
	}
	r = N
	goto d
n:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+256))
	if ao == 0 {
		goto o
	}
	aT = Fn10569(m, d, 1, l1, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if aW == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aX - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn11795(m, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
f:
	a0 = *(*int32)(unsafe.Add(a, _consts[93]))
	if a0 != 0 {
		goto p
	}
	if aT != 0 {
		goto q
	}
	c = l1 + 28
	goto c
i:
	if s == 8 {
		goto n
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if t == 10 {
		goto r
	}
	v = d
	w = t
s:
	switch w&255 - 2 {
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
	case 5:
		goto y
	case 6:
		goto z
	case 7:
		goto A
	case 8, 9, 13, 15:
		goto B
	case 10:
		goto C
	case 11:
		goto D
	case 12:
		goto E
	case 14:
		goto F
	case 16:
		goto G
	case 17:
		goto H
	default:
		x = 8710061
	}
I:
	b = x
a:
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	Fn11863(m, 2, 8678870, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0+V)+8)) = y
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+W)+12)) = -1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if Y == y {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	A = Z - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11795(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
g:
	ac = *(*int32)(unsafe.Add(a, _consts[93]))
	if ac == 0 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = ad
	goto c
G:
	x = 8704188
	goto I
u:
	b = 8779819
	goto a
t:
	b = 8799752
	goto a
B:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	b = 8493834
	goto a
F:
	b = 8894789
	goto a
E:
	b = 8890053
	goto a
y:
	b = 8414624
	goto a
D:
	b = 8837936
	goto a
C:
	b = 8838188
	goto a
A:
	b = 8868385
	goto a
x:
	b = 8757634
	goto a
w:
	b = 8493975
	goto a
v:
	b = 8459706
	goto a
z:
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	b = T + 16
	goto a
r:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	v = u + 8
	w = Q
	goto s
b:
	return 0
j:
	p = f
	goto e
o:
	ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if 1073741824 <= uint32(ap) {
		goto J
	}
	g = k
K:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + au
	bb = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	i = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if i == 0 {
		l = g
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(C) < 2 {
		l = g
		goto h
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if av&64 != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C - 1
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	D = ax
M:
	ay = Fn11278(m, D)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(aA)+24)) = ay
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	l = aB
h:
	aC = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+56))
	E = m.T0[aD].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if aF != 0 {
		goto N
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aG)+12)) = -1
	aH = *(*int32)(unsafe.Add(a, _consts[93]))
	if aH == 0 {
		goto O
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = aI
	goto c
N:
	aP = Fn11274(m, E, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aR)+12)) = aP
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = aS + 28
	goto c
O:
	aM = 25491588
	aN = *(*int32)(unsafe.Add(a, _consts[94]))
	F = aN - 1
	*(*int32)(unsafe.Add(a, _consts[94])) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if F == 0 {
		goto P
	}
Q:
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if aO == 1 {
		r = G
		goto d
	}
	c = G
	goto c
R:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aJ&6 != 0 {
		goto S
	}
T:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = aL
	goto c
J:
	aq = Fn11492(m, k)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, _consts[93]))
	if as != 0 {
		goto R
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	g = at
	goto K
L:
	D = i
	goto M
S:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aK)+8)) = 0
	goto T
P:
	*(*int32)(unsafe.Add(a, _consts[94])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto Q
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = a1
	goto c
q:
	a2 = 25491588
	a3 = *(*int32)(unsafe.Add(a, _consts[94]))
	J = a3 - 1
	*(*int32)(unsafe.Add(a, _consts[94])) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J == 0 {
		goto U
	}
V:
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if a4 == 1 {
		r = K
		goto d
	}
	c = K
	goto c
U:
	*(*int32)(unsafe.Add(a, _consts[94])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto V
l:
	*(*int32)(unsafe.Add(a, _consts[94])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
}
func Fn11352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, b, P, q, aQ, Q, k, R, S, T, aR, U, V, l, aS, aT int32
	var W, d, i, aU, X, Y, Z, r, s, aa, aV, ab, aW, ac, t, ad int32
	var u, v, aX, aY, ae, e, aZ, af, ag, ah, w, x, ai, a0, aj, a1 int32
	var ak, y, al, z, am, a2, n, an, a3, a4, a5, ao, o, a6, A, a7 int32
	var ap, B, a8, aq, ar, a9, as, C, f, at, au, ba, bb, bc, av, g int32
	var j, bd, aw, ax, ay, D, E, az, be, aA, bf, aB, F, aC, G, H int32
	var bg, bh, aD, h, bi, aE, aF, aG, I, J, aH, bj, aI, bk, aJ, K int32
	var aK, L, aL, aM, bl, bm, N, bn, bo, p, aN, aO, bp, bq, c int32
	var O, br, bs, bt, bu, bv, bw, bx, by int64
	aP = m.G0
	b = aP - 80
	m.G0 = b
	P = 2
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Q = aQ & 262143
	if base.B2i32(q&16384 == 0)&base.B2i32(Q == 1022) != 0 {
		c = P
		goto b
	}
	k = q & (Q ^ -1) & 262143
	if k != 0 {
		goto x
	}
	A = q
y:
	if A&524288 != 0 {
		goto z
	}
	if A&4194304 != 0 {
		goto A
	}
	as = l1
	C = l1 + 8
B:
	f = as
	at = 0
h:
	au = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if au&524288 != 0 {
		goto C
	}
	if au&16777216 == 0 {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, _consts[96]))
	av = *(*int32)(unsafe.Add(a, uint32(bc)+264))
	g = *(*int32)(unsafe.Add(a, uint32(av)+12))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	bd = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if g != bd {
		goto c
	}
	aw = 16
	ax = j + aw
	ay = av + aw
	if ax == ay {
		goto D
	}
	if g == 0 {
		goto j
	}
	D = ax
	E = ay
	az = g
E:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[50]))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[50]))))
	if aA == aB {
		goto F
	}
	G = aA - aB
k:
	if G != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H == 0 {
		goto c
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if bg&2 != 0 {
		aL = H
		goto l
	}
	N = H
m:
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bw
	bn = Fn11356(m, l0, N, l2, b+32)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	p = bn
n:
	switch p + 1 {
	case 0:
		goto G
	case 1:
		c = p
		goto b
	default:
	}
i:
	aN = f + 8
	if uint32(aN) < uint32(C) {
		f = aN
		goto h
	}
	if at&1 != 0 {
		goto d
	}
H:
	c = 2
b:
	m.G0 = b + 80
	return c
I:
	c = 0
	goto b
x:
	if k&32768 == 0 {
		o = k
		goto o
	}
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	R = base.I32_wrap_i64(int64(uint64(O) >> 32))
	if R&256 != 0 {
		goto p
	}
	if R&4194304 != 0 {
		goto J
	}
	U = b + 72
	V = b + 80
K:
	l = U
L:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l+7))))
	if aS&1 == 0 {
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, _consts[96]))
	W = *(*int32)(unsafe.Add(a, uint32(aT)+264))
	d = *(*int32)(unsafe.Add(a, uint32(W)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if d != aU {
		goto e
	}
	X = 16
	Y = i + X
	Z = W + X
	if Y == Z {
		goto M
	}
	if d == 0 {
		goto r
	}
	r = Y
	s = Z
	aa = d
N:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[50]))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[50]))))
	if ab == ac {
		goto O
	}
	u = ab - ac
s:
	if u != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto e
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	if aX&2 != 0 {
		am = v
		goto t
	}
	n = v
f:
	an = Fn11353(m, l0, n, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if an == 0 {
		goto q
	}
	a4 = Fn11354(m, l0, an)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		goto p
	}
q:
	ao = l + 8
	if uint32(ao) < uint32(V) {
		l = ao
		goto L
	}
	o = k
o:
	if o == 131072 {
		c = P
		goto b
	}
	if o != 0 {
		goto I
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = a6
	goto y
p:
	o = k & 229375
	goto o
J:
	S = base.I32_wrap_i64(O)
	T = S + 4
	aR = *(*int32)(unsafe.Add(a, uint32(S)))
	U = T
	V = T + aR<<3
	goto K
t:
	a2 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	n = a2
	goto f
e:
	aY = *(*int32)(unsafe.Add(a, _consts[96]))
	ae = *(*int32)(unsafe.Add(a, uint32(aY)+260))
	e = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if e != aZ {
		n = i
		goto f
	}
	af = 16
	ag = i + af
	ah = ae + af
	if ag == ah {
		goto P
	}
	if e == 0 {
		goto u
	}
	w = ag
	x = ah
	ai = e
Q:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[50]))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[50]))))
	if aj == ak {
		goto R
	}
	z = aj - ak
v:
	if z != 0 {
		n = i
		goto f
	}
	am = l2
	goto t
M:
	u = 0
	goto s
r:
	u = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto s
O:
	t = 1
	ad = aa - t
	if ad != 0 {
		r = r + t
		s = s + t
		aa = ad
		goto N
	}
	goto r
P:
	z = 0
	goto v
u:
	z = base.B2i32(uint32(e) < uint32(e)) - base.B2i32(uint32(e) < uint32(e))
	goto v
R:
	y = 1
	al = ai - y
	if al != 0 {
		w = w + y
		x = x + y
		ai = al
		goto Q
	}
	goto u
a:
	return 0
d:
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bx
	Fn11357(m, l0, b+16)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = by
	Fn11357(m, l2, b+8)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	c = -1
	goto b
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	ap = int32(uint32(a7)>>18) & 2
	B = Fn11355(m, l0, b - -64, l2, b+56)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if ap^B == 2 {
		c = B
		goto b
	}
	if B == -1 {
		goto d
	}
	if ap != 0 {
		goto H
	}
	c = 0
	goto b
A:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = aq + 4
	a9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = ar
	C = ar + a9<<3
	goto B
G:
	aO = f + 8
	if uint32(aO) < uint32(C) {
		f = aO
		at = 1
		goto h
	}
	goto d
C:
	bt = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bu
	ba = Fn11355(m, l0, b+48, l2, b+40)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	p = ba
	goto n
l:
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if aM == 0 {
		goto i
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv
	bl = Fn11356(m, l0, aM, l2, b+24)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	p = bl
	goto n
c:
	bh = *(*int32)(unsafe.Add(a, _consts[96]))
	aD = *(*int32)(unsafe.Add(a, uint32(bh)+260))
	h = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if h != bi {
		N = j
		goto m
	}
	aE = 16
	aF = j + aE
	aG = aD + aE
	if aF == aG {
		goto S
	}
	if h == 0 {
		goto g
	}
	I = aF
	J = aG
	aH = h
T:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[50]))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[50]))))
	if aI == aJ {
		goto U
	}
	L = aI - aJ
w:
	if L != 0 {
		N = j
		goto m
	}
	aL = l0
	goto l
D:
	G = 0
	goto k
j:
	G = base.B2i32(uint32(g) < uint32(g)) - base.B2i32(uint32(g) < uint32(g))
	goto k
F:
	F = 1
	aC = az - F
	if aC != 0 {
		D = D + F
		E = E + F
		az = aC
		goto E
	}
	goto j
S:
	L = 0
	goto w
g:
	L = base.B2i32(uint32(h) < uint32(h)) - base.B2i32(uint32(h) < uint32(h))
	goto w
U:
	K = 1
	aK = aH - K
	if aK != 0 {
		I = I + K
		J = J + K
		aH = aK
		goto T
	}
	goto g
	goto g
}
func Fn11470(m *base.Module, l0 int32) {
	a := m.M
	var u, au, av, v, c, b, aw, ax, L, ay, az, aA, aB, e, j, N int32
	var O, w, P, Q, R, k, S, T, U, x, f, y, g, z, aC, aD int32
	var A, V, W, X, o, p, aE, aF, aG, l, B, aH, C, n, aI, q int32
	var Y, Z, aa, h, ab, D, ac, ad, E, ae, r, aJ, aK, F, af, d int32
	var s, t, ag, ah, aL, ai, aj, ak, al, am, G, H, aM, aN, aO, aP int32
	var aQ, I, i, an, ao, aR, ap, aq, aS, aT, aU, ar, aV, as, at, J int32
	var K int32
	u = Fn11531(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if l0 != 0 {
		i = l0
		goto e
	}
	av = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if av != 1 {
		goto b
	}
	v = 4
	c = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(c) < uint32(v) {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[70]))
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if aw == -131072 {
		e = v
		j = 25491948
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if ax == 65279 {
		e = v
		j = 25491952
		goto d
	}
	L = 2
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if ay == 65534 {
		e = L
		j = 25491956
		goto d
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if az == 65279 {
		e = L
		j = 25491960
		goto d
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if aA^48111|(aB^191) != 0 {
		goto j
	}
	e = 3
	j = 25491964
d:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if N == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = c - e
	*(*int32)(unsafe.Add(a, _consts[70])) = e + b
	i = N
e:
	*(*int64)(unsafe.Add(a, _consts[98])) = 0
	*(*int32)(unsafe.Add(a, _consts[99])) = i
	if i != u {
		goto p
	}
	an = 0
q:
	if an == 0 {
		goto r
	}
	aS = Fn11527(m, u)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		goto s
	}
	aU = *(*int32)(unsafe.Add(a, _consts[99]))
	ar = Fn11527(m, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if ar != 0 {
		goto t
	}
	as = 8528
u:
	if ar != 0 {
		goto v
	}
	at = 8526
w:
	J = as
	K = at
k:
	*(*int32)(unsafe.Add(a, _consts[73])) = J
	*(*int32)(unsafe.Add(a, _consts[98])) = K
f:
	return
a:
	return
b:
	G = *(*int32)(unsafe.Add(a, _consts[100]))
	if G == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[101]))
	if H == 0 {
		goto f
	}
	if 2 <= uint32(H) {
		goto x
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	I = aQ
y:
	if I == 0 {
		goto f
	}
	i = I
	goto e
j:
	O = 0
	w = Fn27941(m, b, O, c)
	a = m.M
	if w == O {
		goto b
	}
	P = w - b
	if uint32(P) < 18 {
		goto g
	}
	Q = b
	R = P
z:
	k = Fn27941(m, Q, 95, R)
	a = m.M
	if k == 0 {
		goto g
	}
	S = k + 1
	T = 9059521
	U = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if U != 0 {
		goto A
	}
	X = T
B:
	o = X
	p = 0
h:
	aE = Fn27806(m, p)
	a = m.M
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aG = Fn27806(m, aF)
	a = m.M
	if aE-aG != 0 {
		h = S
		goto c
	}
	l = k + 15
	B = k + 16
C:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	C = aH - 9
	if 31 < uint32(C) {
		h = l
		goto c
	}
	if int32(1)<<(uint(C)%32)&8388627 == 0 {
		goto D
	}
	aa = 1
	l = l + aa
	B = B + aa
	goto C
g:
	D = 2
	ac = 0
	ad = c
E:
	E = 1
	ae = 0
	r = Fn27941(m, ac+b, ae, ad-2)
	a = m.M
	if r == ae {
		d = D
		s = E
		goto i
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if aJ != 0 {
		goto l
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if aK != 0 {
		goto l
	}
	d = 4
	s = 0
i:
	t = b
	ag = c
F:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d-1+t))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aL == 0 {
		goto G
	}
	if ah&255 != 0 {
		goto m
	}
	aj = 25491960
	ak = 25491952
H:
	if s&1 != 0 {
		goto I
	}
	al = ak
J:
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am != 0 {
		i = am
		goto e
	}
	goto b
c:
	ab = w - h
	if 17 < uint32(ab) {
		Q = h
		R = ab
		goto z
	}
	goto g
A:
	x = k + 2
	f = T
	y = 13
	g = U
K:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if z == 0 {
		o = f
		p = g
		goto h
	}
	if y == 0 {
		o = f
		p = g
		goto h
	}
	if g != z {
		goto L
	}
M:
	A = 1
	V = f + A
	W = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if W != 0 {
		x = x + A
		f = V
		y = y - A
		g = W
		goto K
	}
	X = V
	goto B
L:
	aC = Fn27806(m, g)
	a = m.M
	aD = Fn27806(m, z)
	a = m.M
	if aC != aD {
		o = f
		p = g
		goto h
	}
	goto M
N:
	if Y == 59 {
		goto b
	}
	h = q
	goto c
n:
	goto N
D:
	if C != 31 {
		h = l
		goto c
	}
	n = B
O:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch aI - 9 {
	case 0, 1, 4, 23:
		goto P
	default:
	case 32:
		goto Q
	}
	h = n
	goto c
Q:
	q = n + 1
R:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	Z = Y - 9
	if 23 < uint32(Z) {
		goto n
	}
	if int32(1)<<(uint(Z)%32)&8388627 == 0 {
		goto n
	}
	q = q + 1
	goto R
P:
	n = n + 1
	goto O
l:
	F = r + (4 - b)
	if uint32(c) <= uint32(F) {
		d = D
		s = E
		goto i
	}
	af = c - F
	if 2 < uint32(af) {
		ac = F
		ad = af
		goto E
	}
	d = D
	s = E
	goto i
S:
	aj = 25491956
	ak = 25491948
	goto H
o:
	goto S
m:
	ai = ag - d
	if uint32(d) <= uint32(ai) {
		t = d + t
		ag = ai
		goto F
	}
	goto o
G:
	if ah&255 != 0 {
		goto o
	}
	goto m
I:
	al = aj
	goto J
x:
	aM = *(*int32)(unsafe.Add(a, _consts[70]))
	aN = *(*int32)(unsafe.Add(a, _consts[71]))
	aO = Fn11528(m, aM, aN, G, H)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	I = aO
	goto y
p:
	an = u
	goto q
r:
	ao = Fn11527(m, i)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if ao != 0 {
		goto T
	}
	ap = 8525
U:
	if ao != 0 {
		goto V
	}
	aq = 8526
W:
	J = ap
	K = aq
	goto k
T:
	ap = 0
	goto U
V:
	aq = 0
	goto W
s:
	J = 0
	K = 8527
	goto k
t:
	as = 8527
	goto u
v:
	at = 0
	goto w
}
func Fn11638(m *base.Module, l0 int32) {
	a := m.M
	var L, b, t, N, O, P, Q, R, S, e, T, u, v, i, k, w int32
	var x, U, l, V, W, j, y, n, z, A, X, o, f, d, Y, B int32
	var Z, p, aa, C, D, E, F, ab, ac, g, c, ad, G, ae, af, ag int32
	var H, ah, ai, aj, ak, al, I, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, h, J, az, aA, q, r, aB, K, aC, aD int32
	var s float64
	var aE, aF int64
	_ = ab
	L = m.G0
	b = L - 1120
	m.G0 = b
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if t != 10 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if J == 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = J - 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(q)+12))
	K = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	if K&65280 == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aC + 1
	goto c
b:
	m.G0 = b + 1120
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aD
	goto b
d:
	switch t - 3 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto b
	case 4:
		goto j
	case 5:
	case 6:
		goto k
	default:
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = *(*int32)(unsafe.Add(a, uint32(I)+20))
	an = *(*int32)(unsafe.Add(a, uint32(am)+72))
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, I, b+32, 6)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, _consts[93]))
	if as == 0 {
		goto m
	}
n:
	Fn11796(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto b
j:
	Fn11863(m, 2, 8667987, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn11796(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[96]))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = al
	goto b
i:
	s = *(*float64)(unsafe.Add(a, uint32(l0)))
	D = 1
	E = *(*int32)(unsafe.Add(a, _consts[102]))
	if uint32(E) <= uint32(D) {
		goto o
	}
	F = E
p:
	ab = Fn11793(m, s, F, 46, 69, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = Fn27955(m, b+32)
	a = m.M
	c = Fn9485(m, g&-8+24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	G = c + 16
	if g != 0 {
		goto q
	}
r:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(g+G))) = uint8(ae)
	if base.F64_ne(s, s) != 0 {
		goto s
	}
	H = 534
t:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	Fn11796(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	goto b
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) <= 9 {
		goto u
	}
	u = b + 43
	if e < 0 {
		goto v
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(W)
	j = e
	y = u
w:
	n = y - 1
	z = 10
	A = base.I32_div_u_s(j, z)
	X = j - A*z | 48
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(X)
	if 9 < uint32(j) {
		j = A
		y = n
		goto w
	}
	o = n
x:
	f = u - o
	d = Fn9485(m, f&-8+24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	B = d + 16
	if f != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 534
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(f+B))) = uint8(Z)
	p = d
A:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	aa = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aa&64 != 0 {
		goto B
	}
	C = 262
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	goto b
k:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	Q = Fn11845(m, 0, 8952946, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn11796(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
	goto b
g:
	N = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	goto b
a:
	return
u:
	T = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[104])))
	p = T
	goto A
v:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(v)
	i = v - e
	k = b + 42
D:
	w = 10
	x = base.I32_div_u_s(i, w)
	U = i - x*w | 48
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(U)
	l = k - 1
	if 9 < uint32(i) {
		i = x
		k = l
		goto D
	}
	V = 45
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(V)
	o = l
	goto x
y:
	base.MemoryCopy(m, B, o, f)
	goto z
B:
	C = 6
	goto C
o:
	F = D
	goto p
q:
	base.MemoryCopy(m, G, b+32, g)
	goto r
s:
	Fn11636(m, 6)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = ag | 512
	goto t
l:
	Fn11796(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	ar = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ar
	goto b
m:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+16))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	Fn11869(m, 0, 8755514, b+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto n
e:
	aF = *(*int64)(unsafe.Add(a, uint32(h)+8))
	az = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	Fn9481(m, h)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12024(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, aD, b, u, v, k, O, P, Q, w, aE, x, y, z, aF, A int32
	var B, C, R, S, D, aG, E, e, aH, h, aI, T, U, aJ, V, c int32
	var W, i, aK, d, F, X, Y, aL, aM, Z, g, l, aa, n, ab, o int32
	var aN, ac, aO, ad, ae, af, ag, G, aP, p, aQ, ah, ai, aj, ak, aR int32
	var j, al, am, an, ao, ap, aS, q, aT, aq, aU, aV, aW, H, aX, aY int32
	var I, r, ar, s, as, t, J, aZ, K, a0, L, at, au, av, aw, N int32
	var a1, ax, ay, az, a2, aA, aB, aC, a3, a4, a5 int64
	f = 0
	aD = m.G0
	b = aD - 32
	m.G0 = b
	if l1 != 0 {
		goto i
	}
j:
	aH = m.G0
	h = aH - 16
	m.G0 = h
	if l2 < 0 {
		goto k
	}
	T = 1000
	U = base.I32_div_u_s(l2, T)
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(U)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = (l2 - U*T) * 1000000
	aJ = Fn27749(m, l0, l1, h)
	a = m.M
	V = aJ
l:
	m.G0 = h + 16
	N = V
d:
	m.G0 = b + 32
	return N
m:
	c = Fn27977(m, e*12)
	a = m.M
	W = 0
	i = l1 - e
	if W < i {
		goto n
	}
	d = W
o:
	if c != 0 {
		goto p
	}
q:
	Fn27978(m, c)
	a = m.M
	Fn27978(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[27])) = 48
r:
	N = -1
	goto d
i:
	u = *(*int32)(unsafe.Add(a, _consts[105]))
	v = *(*int32)(unsafe.Add(a, _consts[106]))
	if l1 != 1 {
		goto s
	}
	R = f
	S = f
t:
	D = *(*int32)(unsafe.Add(a, uint32(l0+S<<3)))
	if D < 0 {
		E = f
		goto e
	}
	if v <= D {
		E = f
		goto e
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(u+D*12))))
	E = aG
e:
	e = R + E
u:
	if e != 0 {
		goto m
	}
	goto j
s:
	k = l0
	O = f
	P = f
v:
	Q = 0
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if w < Q {
		x = Q
		goto f
	}
	if v <= w {
		x = 0
		goto f
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(u+w*12))))
	x = aE
f:
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if z < y {
		A = y
		goto g
	}
	if v <= z {
		A = y
		goto g
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(u+z*12))))
	A = aF
g:
	B = A + (x + O)
	C = P + 2
	if l1&-2 != C {
		k = k + 16
		O = B
		P = C
		goto v
	}
	if l1&1 == 0 {
		e = B
		goto u
	}
	R = B
	S = C
	goto t
k:
	aI = Fn27749(m, l0, l1, 0)
	a = m.M
	V = aI
	goto l
n:
	aK = Fn27977(m, i<<3)
	a = m.M
	d = aK
	goto o
w:
	X = c + e<<3
	Y = c + e<<2
	aL = *(*int32)(unsafe.Add(a, _consts[105]))
	aM = *(*int32)(unsafe.Add(a, _consts[106]))
	Z = 0
	g = l0
	l = Z
	aa = l1
	n = Z
x:
	ab = 0
	*(*uint16)(unsafe.Add(a, uint32(g+6))) = uint16(ab)
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if o < ab {
		goto a
	}
	if aM <= o {
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aL+o*12))))
	if aN != 1 {
		goto a
	}
	ac = n << 2
	*(*int32)(unsafe.Add(a, uint32(c+ac))) = o
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(g+4))))
	*(*int32)(unsafe.Add(a, uint32(Y+ac))) = aO & 3
	ad = l
	ae = n + 1
y:
	af = aa - 1
	if af != 0 {
		g = g + 8
		l = ad
		aa = af
		n = ae
		goto x
	}
	ag = 16
	G = b + ag
	aP = m.G0
	p = aP - ag
	m.G0 = p
	aQ = *(*int32)(unsafe.Add(a, _consts[107]))
	ah = Fn27713(m, aQ, 1, p+8)
	a = m.M
	if ah != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 0
	ax = *(*int64)(unsafe.Add(a, uint32(p)+8))
	ay = 1000000000
	az = base.I64_div_u_s(ax, ay)
	*(*int64)(unsafe.Add(a, uint32(G))) = az
	a2 = ax - az*ay
	*(*uint32)(unsafe.Add(a, uint32(G)+8)) = uint32(a2)
A:
	m.G0 = p + 16
	ai = 10
	if uint32(ai) <= uint32(l2) {
		goto B
	}
	aj = l2
b:
	if base.B2i32(i <= 0) == 0 {
		goto C
	}
	ao = l2
D:
	ap = m.Gophper.Sock_poll(m, c, Y, X, e, ao)
	a = m.M
	if ap != 0 {
		H = ap
		goto h
	}
	if l2 < 0 {
		goto b
	}
	aS = m.G0
	q = aS - 16
	m.G0 = q
	aT = *(*int32)(unsafe.Add(a, _consts[107]))
	aq = Fn27713(m, aT, 1, q+8)
	a = m.M
	if aq != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	aA = *(*int64)(unsafe.Add(a, uint32(q)+8))
	aB = 1000000000
	aC = base.I64_div_u_s(aA, aB)
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	a3 = aA - aC*aB
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(a3)
F:
	m.G0 = q + 16
	a4 = *(*int64)(unsafe.Add(a, uint32(b)))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aW = base.I32_div_s(aU-aV, int32(1000000))
	if base.I32_wrap_i64(a4-a5)*1000+aW < l2 {
		goto b
	}
G:
	aX = *(*int32)(unsafe.Add(a, _consts[105]))
	aY = *(*int32)(unsafe.Add(a, _consts[106]))
	I = 0
	r = l0
	ar = l1
	s = I
	as = I
	t = I
H:
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if J < 0 {
		goto c
	}
	if aY <= J {
		goto c
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aX+J*12))))
	if aZ != 1 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(X+t<<2)))
	L = K<<11&8192 | K&3 | K<<9&4096
	at = s
	au = t + 1
I:
	*(*uint16)(unsafe.Add(a, uint32(r+6))) = uint16(L)
	av = as + base.B2i32(L&65535 != 0)
	aw = ar - 1
	if aw != 0 {
		r = r + 8
		ar = aw
		s = at
		as = av
		t = au
		goto H
	}
	Fn27978(m, c)
	a = m.M
	Fn27978(m, d)
	a = m.M
	N = av
	goto d
p:
	F = 0
	if base.B2i32(d == F)&base.B2i32(F < i) == F {
		goto w
	}
	goto q
a:
	a1 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d+l<<3))) = a1
	ad = l + 1
	ae = n
	goto y
z:
	*(*int32)(unsafe.Add(a, _consts[27])) = ah
	goto A
B:
	aj = ai
	goto b
J:
	Fn27978(m, c)
	a = m.M
	Fn27978(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[27])) = 0 - H
	goto r
K:
	if H < 0 {
		goto J
	}
	goto G
h:
	goto K
C:
	ak = 0
	aR = m.G0
	j = aR - 16
	m.G0 = j
	al = 1000
	am = base.I32_div_u_s(ak, al)
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(am)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = (ak - am*al) * 1000000
	an = Fn27749(m, d, i, j)
	a = m.M
	m.G0 = j + 16
	if an != 0 {
		H = an
		goto h
	}
	ao = aj
	goto D
E:
	*(*int32)(unsafe.Add(a, _consts[27])) = aq
	goto F
c:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(d+s<<3)+6)))
	L = a0
	at = s + 1
	au = t
	goto I
}
func Fn12531(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, E, c, i, F, G, H, j, I, J, K, L, N, d, O, P int32
	var Q, R, q, S, T, U, V, W, X, Y, Z, aa, ab, y, ac, ad int32
	var ae, af, ag, ah, r, ai, aj, ak, al, am, an, s, ao, ap, aq, ar int32
	var as, at, au, z, A, av, B, aw, g, t, ax, ay, az, k, aA, aB int32
	var aC, aD, aE, u, v, aF, l, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, C, aS, aT, aU, D, aV, f, aW, h, aX, w, aY, aZ int32
	var a0, a1, a2, a3, a4, n, a5, a6, a7, a8, a9, ba, bb, bc, bd, x int32
	var be, o, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, p, br int32
	var bs, b int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = F, I, ae, ak, aq, aH, aK, aN, aQ, a3, bb, bg, bj, bm, bp, br
	e = 0
	E = m.G0
	c = E - 112
	m.G0 = c
	if l0 == e {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch H - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	p = 0
	br = Fn12533(m, l1, p, 1, 2, l2, p, p, p, 9309415, c+16)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	b = e
b:
	m.G0 = c + 112
	return b
e:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	i = 0
	F = Fn12533(m, l1, i, 1, 2, l2, i, i, i, 9310763, c)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		b = e
		goto b
	}
a:
	return 0
i:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 2 <= uint32(C-3) {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	D = Fn12811(m, aT, aU, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = D
	f = D
k:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	h = Fn12810(m, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	w = l0
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = f
	aY = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aZ = Fn12531(m, aY, l1, l2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		b = e
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	a3 = Fn12811(m, a1, a2, h)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(w)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a5 == 4 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = f
	a7 = Fn12531(m, n, l1, l2)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		b = e
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	bb = Fn12811(m, a9, ba, h)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	x = Fn12811(m, bd, h, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = x
	o = 1
	switch C - 2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
		b = o
		goto b
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if A != 1 {
		goto r
	}
	g = z
s:
	t = l0
t:
	ax = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ay = Fn12531(m, ax, l1, l2)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if aA == 3 {
		goto u
	}
v:
	aC = Fn12531(m, k, l1, l2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		b = e
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	v = Fn12811(m, aE, u, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = v
	l = 1
	switch A - 2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
		b = l
		goto b
	}
g:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = Fn12397(m, L, N, c+48, 50)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d == 0 {
		goto z
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch V - 1 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	default:
	}
c:
	if d == c+48 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == as {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[at].(func(*base.Module, int32))(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
d:
	b = 1
	goto b
f:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	j = 0
	I = Fn12533(m, l1, j, 1, 2, l2, j, j, j, 9310806, c+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	b = e
	goto b
z:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if P&2 != 0 {
		goto E
	}
	q = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn12202(m, q, S, T, 23, q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	b = q
	goto b
E:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn12324(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	b = 0
	goto b
C:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	s = Fn12811(m, am, an, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = s
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aq = Fn12805(m, ap, s, s, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto c
D:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	r = Fn12805(m, ag, ah, 0, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = r
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	ak = Fn12805(m, aj, r, r, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto c
B:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	y = Fn12805(m, aa, ab, 0, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = y
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	ae = Fn12811(m, ad, K, y)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
A:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	Y = Fn12805(m, W, X, 0, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = Y
	goto c
r:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	B = Fn12811(m, av, z, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = B
	g = B
	goto s
u:
	aB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aB == 1 {
		t = k
		goto t
	}
	goto v
y:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aQ = Fn12811(m, aP, u, g)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b = l
	goto b
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aK = Fn12811(m, aJ, g, v)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aN = Fn12811(m, aM, u, g)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	b = l
	goto b
w:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aH = Fn12811(m, aG, g, v)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	b = l
	goto b
j:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	f = aS
	goto k
m:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if a6 == 1 {
		w = n
		goto l
	}
	goto n
q:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bp = Fn12811(m, bo, h, f)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	b = o
	goto b
p:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bj = Fn12811(m, bi, f, x)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bm = Fn12811(m, bl, h, f)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	b = o
	goto b
o:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bg = Fn12811(m, bf, f, x)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	b = o
	goto b
}
func Fn12585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var au, b, I, J, p, K, L, N, O, P, Q, R, S, d, k, q int32
	var r, c, s, t, T, U, V, av, aw, l, ax, ay, az, aA, aB, j int32
	var n, o, aC, aD, aE, W, aF, u, aG, X, aH, aI, Y, aJ, Z, aK int32
	var v, g, aL, aM, aa, ab, aN, e, w, ac, x, y, ad, ae, f, z int32
	var af, aO, ag, ah, A, ai, aj, B, ak, al, C, am, an, D, ao, ap int32
	var E, aq, ar, F, as, G, at, h, i, aP, aQ, aR, H int32
	_, _, _, _, _ = av, ax, aA, aN, aQ
	au = m.G0
	b = au - 16
	m.G0 = b
	if l1 == 0 {
		goto c
	}
	if l3&1 != 0 {
		goto k
	}
	I = 23248016
l:
	if l3&4 != 0 {
		p = I
		goto g
	}
	if l3&8 != 0 {
		p = 23248144
		goto g
	}
	if l3&1 != 0 {
		goto m
	}
	J = 23248400
n:
	p = J
g:
	if l2 == 0 {
		goto c
	}
	K = l1 + l2
	L = b + 14
	N = b + 13
	O = b + 12
	P = b + 11
	Q = b + 10
	R = b + 9
	S = b + 8
	d = l1
o:
	k = 0
	q = d
	r = -1
p:
	c = k + d
	s = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= s {
		goto q
	}
	if l3&2 != 0 {
		l = r
		goto h
	}
	T = r
r:
	U = 1
	V = k + U
	if uint32(d+(0-l1)+V) < uint32(l2) {
		k = V
		q = q + U
		r = T
		goto p
	}
	if uint32(d+K-d) <= uint32(d) {
		goto c
	}
	av = Fn12586(m, l0, K-d, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto d
	}
c:
	m.G0 = b + 16
	return
k:
	I = 23247888
	goto l
m:
	J = 23248272
	goto n
h:
	if uint32(d) < uint32(c) {
		goto s
	}
t:
	if 0 <= l {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	if c == 0 {
		goto i
	}
	if b == 0 {
		goto i
	}
	j = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	n = j & 255
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 <= j {
		goto v
	}
	if o < 2 {
		goto a
	}
	aC = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -65 < aC {
		goto a
	}
	if uint32(j) <= 4294967263 {
		goto w
	}
	if o == 2 {
		goto a
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if -65 < aE {
		goto a
	}
	if uint32(j) <= 4294967279 {
		goto x
	}
	if uint32(o) < 4 {
		goto a
	}
	aH = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	if -65 < aH {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	Y = n<<18&1835008 | aI&63<<12
	if uint32(Y-1114112) < 4293918720 {
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	Z = 63
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	g = aJ&Z | aK&Z<<6 | Y
e:
	aL = 120
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(aL)
	aM = 8998
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aM)
	aa = 65533
	if g&2147483646 == 65534 {
		goto y
	}
	ab = g
z:
	aN = base.B2i32(g < 0)
	if g < 0 {
		goto A
	}
	e = ab
B:
	w = e & 65280
	if w != 0 {
		goto C
	}
	ac = 0
D:
	x = e & 16711680
	if x != 0 {
		goto E
	}
	y = ac
F:
	if w != 0 {
		goto G
	}
	ad = e
H:
	if x != 0 {
		goto I
	}
	ae = ad
J:
	if ae&15790320 != 0 {
		goto K
	}
	f = y
L:
	z = int32(uint32(e)>>(uint(f)%32)) & 15
	if uint32(z) < 10 {
		goto M
	}
	af = z + 55
N:
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(af)
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	if g < 0 {
		goto O
	}
	ag = aO
P:
	if f == 0 {
		h = b + 7
		i = S
		goto b
	}
	ah = f - 4
	A = int32(uint32(e)>>(uint(ah)%32)) & 15
	if uint32(A) < 10 {
		goto Q
	}
	ai = A + 55
R:
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(ai)
	if ah == 0 {
		h = S
		i = R
		goto b
	}
	aj = f - 8
	B = int32(uint32(e)>>(uint(aj)%32)) & 15
	if uint32(B) < 10 {
		goto S
	}
	ak = B + 55
T:
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(ak)
	if aj == 0 {
		h = R
		i = Q
		goto b
	}
	al = f - 12
	C = int32(uint32(e)>>(uint(al)%32)) & 15
	if uint32(C) < 10 {
		goto U
	}
	am = C + 55
V:
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(am)
	if al == 0 {
		h = Q
		i = P
		goto b
	}
	an = f - 16
	D = int32(uint32(e)>>(uint(an)%32)) & 15
	if uint32(D) < 10 {
		goto W
	}
	ao = D + 55
X:
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(ao)
	if an == 0 {
		h = P
		i = O
		goto b
	}
	ap = f - 20
	E = int32(uint32(e)>>(uint(ap)%32)) & 15
	if uint32(E) < 10 {
		goto Y
	}
	aq = E + 55
Z:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aq)
	if ap == 0 {
		h = O
		i = N
		goto b
	}
	ar = f - 24
	F = int32(uint32(e)>>(uint(ar)%32)) & 15
	if uint32(F) < 10 {
		goto aa
	}
	as = F + 55
ab:
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(as)
	if ar == 0 {
		h = N
		i = L
		goto b
	}
	G = int32(uint32(e)>>(uint(f-28)%32)) & 15
	if uint32(G) < 10 {
		goto ac
	}
	at = G + 55
ad:
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(at)
	h = L
	i = b + 15
b:
	aP = 59
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aP)
	aQ = Fn12586(m, l0, h-b-2, b+4)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto d
	}
	H = d + ag + k
ae:
	if uint32(H-l1) < uint32(l2) {
		d = H
		goto o
	}
	goto c
q:
	t = int32(*(*int8)(unsafe.Add(a, uint32(s+p))))
	if t < 0 {
		T = t
		goto r
	}
	l = t
	goto h
d:
	return
s:
	ax = Fn12586(m, l0, q-d, d)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto d
	}
	goto t
u:
	if s == 0 {
		goto c
	}
	az = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[109]))))
	aA = Fn12586(m, l0, az, l+23248529)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto d
	}
	H = c + 1
	goto ae
f:
	g = v
	goto e
j:
	v = -1
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto j
i:
	if b == 0 {
		goto j
	}
	goto a
v:
	if o <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	g = n
	goto e
w:
	if uint32(j) < 4294967234 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	g = n<<6&1984 | aD&63
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	W = n << 12 & 61440
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	u = W | aF&63<<6
	if uint32(u) < 2048 {
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	X = u | aG&63
	if uint32(u) < 55296 {
		v = X
		goto f
	}
	if uint32(W) < 57344 {
		goto a
	}
	v = X
	goto f
y:
	ab = aa
	goto z
A:
	e = aa
	goto B
C:
	ac = 8
	goto D
E:
	y = 16
	goto F
G:
	ad = w
	goto H
I:
	ae = x
	goto J
K:
	f = y | 4
	goto L
M:
	af = z | 48
	goto N
O:
	ag = 1
	goto P
Q:
	ai = A | 48
	goto R
S:
	ak = B | 48
	goto T
U:
	am = C | 48
	goto V
W:
	ao = D | 48
	goto X
Y:
	aq = E | 48
	goto Z
aa:
	as = F | 48
	goto ab
ac:
	at = G | 48
	goto ad
}
func Fn12738(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, G, H, p, I, b, J, K, L, N, q, O, f, r, c, s int32
	var g, t, h, P, u, v, k, w, x, Q, y, R, S, T, l, U int32
	var d, z, i, A, j, V, B, C, n, D, W, E, X, Y, e, F int32
	var Z, aa, ab, ac int32
	o = 0
	G = m.G0
	m.G0 = G - 32
	H = m.G0
	if H < o {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p != 0 {
		goto j
	}
	b = o
k:
	J = *(*int32)(unsafe.Add(a, _consts[110]))
	if J == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[111]))
	if K == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[L].(func(*base.Module, int32))(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if q != 0 {
		goto l
	}
m:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if f != 0 {
		goto n
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 0 {
		goto b
	}
	if b != 0 {
		goto o
	}
	E = d
p:
	X = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[X].(func(*base.Module, int32))(m, E)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+376))
	if 99 < F {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+380))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+380)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+376)) = F + 1
e:
	ac = m.G0
	m.G0 = ac + 32
	return
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	I = *(*int32)(unsafe.Add(a, uint32(p)+296))
	b = I
	goto k
a:
	return
l:
	Fn12739(m, l0, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto m
n:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	c = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if c == r {
		l = f
		goto f
	}
	if b != 0 {
		goto q
	}
	y = c
r:
	R = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[R].(func(*base.Module, int32))(m, y)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	l = T
f:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	goto b
q:
	s = -1
	if c == 0 {
		k = s
		goto g
	}
	g = b
s:
	if g == 0 {
		k = s
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if t != 0 {
		goto t
	}
u:
	v = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if v != 0 {
		g = v
		goto s
	}
	k = 0
g:
	w = k
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if w != 0 {
		l = x
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = Q
	goto r
t:
	h = t
w:
	if uint32(c) < uint32(h+20) {
		goto x
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if !(uint32(P) < uint32(c)) {
		w = 1
		goto v
	}
x:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if u != 0 {
		h = u
		goto w
	}
	goto u
o:
	z = -1
	if d == 0 {
		n = z
		goto h
	}
	i = b
y:
	if i == 0 {
		n = z
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if A != 0 {
		goto z
	}
A:
	C = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if C != 0 {
		i = C
		goto y
	}
	n = 0
h:
	D = n
B:
	if D != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = W
	goto p
z:
	j = A
C:
	if uint32(d) < uint32(j+20) {
		goto D
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if !(uint32(V) < uint32(d)) {
		D = 1
		goto B
	}
D:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if B != 0 {
		j = B
		goto C
	}
	goto A
d:
	aa = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[aa].(func(*base.Module, int32))(m, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn12739(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, S, f, T, U, b, g, w, o, V, p, x, W, X, Y, Z int32
	var y, z, q, A, aa, d, B, C, r, D, j, E, k, ab, F, G int32
	var s, H, ac, I, ad, ae, af, ag, c, J, ah, ai, e, h, K, l int32
	var L, n, aj, N, O, t, P, ak, Q, al, am, an, u, i, R, ao int32
	var ap, aq, ar int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if v != 0 {
		goto o
	}
	f = 0
p:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch T - 9 {
	case 0, 4:
		goto q
	default:
	case 9:
		goto r
	}
	b = l1
	g = 0
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch w - 5 {
	case 0, 9:
		goto c
	default:
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if V != b {
		goto c
	}
	b = o
	g = g + 1
	goto b
o:
	S = *(*int32)(unsafe.Add(a, uint32(v)+296))
	f = S
	goto p
d:
	return
r:
	Fn12407(m, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto d
q:
	Fn12417(m, l1)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		return
	}
a:
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if w == 14 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, _consts[110]))
	if W == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, _consts[111]))
	if X == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[Y].(func(*base.Module, int32))(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 20 < uint32(y) {
		goto e
	}
	if int32(1)<<(uint(y)%32)&1572866 == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if z == 0 {
		goto e
	}
	q = z
s:
	A = *(*int32)(unsafe.Add(a, uint32(q)+24))
	Fn12738(m, l0, q)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if A != 0 {
		q = A
		goto s
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if d == b+44 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = 1
	r = B - C
	if base.B2i32(uint32(r) <= 19)&(int32(base.Ui32(int32(786449))>>(uint(r)%32))&C) != 0 {
		goto t
	}
	if d == 0 {
		c = B
		goto j
	}
	if f != 0 {
		goto u
	}
	I = d
v:
	ad = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[ad].(func(*base.Module, int32))(m, I)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
i:
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = af
j:
	if 20 < uint32(c) {
		e = c
		goto f
	}
	if int32(1)<<(uint(c)%32)&1572866 == 0 {
		e = c
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if J == 0 {
		e = c
		goto f
	}
	Fn12407(m, J)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = ai
f:
	switch e - 3 {
	case 0, 5:
		u = e
		goto k
	default:
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == 0 {
		u = e
		goto k
	}
	if f != 0 {
		goto w
	}
	Q = h
x:
	al = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[al].(func(*base.Module, int32))(m, Q)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
y:
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = an
k:
	switch u - 1 {
	case 0, 2:
		goto z
	default:
	}
l:
	ap = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[ap].(func(*base.Module, int32))(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
g:
	if x != 0 {
		b = x
		goto b
	}
	if g == 0 {
		goto d
	}
	if p == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	b = p
	g = g - 1
	goto b
t:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[112]))))
	c = ag
	goto j
u:
	D = -1
	if d == 0 {
		s = D
		goto m
	}
	j = f
A:
	if j == 0 {
		s = D
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if E != 0 {
		goto B
	}
C:
	G = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if G != 0 {
		j = G
		goto A
	}
	s = 0
m:
	H = s
D:
	if H != 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+40))
	I = ac
	goto v
B:
	k = E
E:
	if uint32(d) < uint32(k+20) {
		goto F
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if !(uint32(ab) < uint32(d)) {
		H = 1
		goto D
	}
F:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if F != 0 {
		k = F
		goto E
	}
	goto C
w:
	K = -1
	if h == 0 {
		t = K
		goto n
	}
	l = f
G:
	if l == 0 {
		t = K
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if L != 0 {
		goto H
	}
I:
	O = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if O != 0 {
		l = O
		goto G
	}
	t = 0
n:
	P = t
J:
	if P != 0 {
		goto y
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = ak
	goto x
H:
	n = L
K:
	if uint32(h) < uint32(n+20) {
		goto L
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if !(uint32(aj) < uint32(h)) {
		P = 1
		goto J
	}
L:
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if N != 0 {
		n = N
		goto K
	}
	goto I
z:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)+368))
	if 99 < R {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)+372))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ao
	*(*int32)(unsafe.Add(a, uint32(i)+372)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+368)) = R + 1
	goto g
}
func Fn12751(m *base.Module, l0 int32) {
	a := m.M
	var k, X, l, Y, Z, n, aa, o, ab, ac, p, ad, q, ae, r, s int32
	var f, t, u, af, v, ag, ah, g, w, ai, x, aj, ak, al, y, z int32
	var am, d, A, an, ao, B, ap, aq, h, ar, as, C, at, au, D, c int32
	var av, E, F, b, aw, ax, ay, az, aA, G, aB, H, aC, I, i, e int32
	var aD, aE, aF, aG, aH, J, aI, K, aJ, aK, L, aL, aM, N, aN, aO int32
	var O, aP, P, aQ, aR, Q, aS, aT, aU, aV, R, S, aW, aX, aY, j int32
	var aZ, a0, a1, a2, T, a3, a4, U, a5, V, a6, a7, W, a8, a9, ba int32
	_ = ap
	if l0 != 0 {
		goto j
	}
k:
	return
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if k != 0 {
		goto l
	}
m:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if l != 0 {
		goto n
	}
o:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if n != 0 {
		goto p
	}
q:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if o != 0 {
		goto r
	}
s:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if p != 0 {
		goto t
	}
u:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if q != 0 {
		goto v
	}
w:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if r != 0 {
		goto x
	}
y:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l0 != 0 {
		goto z
	}
	y = 0
A:
	if y != 0 {
		goto B
	}
C:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+296))
	if aZ == a0 {
		goto D
	}
E:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if a1&2 == 0 {
		goto b
	}
	Fn12355(m, j)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
b:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if T != 0 {
		goto F
	}
G:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if U != 0 {
		goto H
	}
I:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if V != 0 {
		goto J
	}
K:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if W != 0 {
		goto L
	}
c:
	a9 = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[a9].(func(*base.Module, int32))(m, l0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto k
l:
	Fn12826(m, k)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
		goto m
	}
a:
	return
n:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if Y == 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	goto o
M:
	Fn12883(m, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto N
p:
	Fn13028(m, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	goto q
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if ab == 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	goto s
O:
	Fn12922(m, o)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto P
t:
	Fn12916(m, p)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	goto u
v:
	Fn13147(m, q)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto w
x:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if 0 < s {
		goto Q
	}
	x = r
R:
	aj = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[aj].(func(*base.Module, int32))(m, x)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto y
Q:
	f = 0
	t = s
	u = 0
S:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	v = *(*int32)(unsafe.Add(a, uint32(af+f)))
	if v != 0 {
		goto T
	}
	g = t
U:
	w = u + 1
	if w < g {
		f = f + 4
		t = g
		u = w
		goto S
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	x = ai
	goto R
T:
	Fn12721(m, v)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	g = ah
	goto U
z:
	y = base.B2i32(al != 4)
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if z != 0 {
		goto V
	}
W:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if A == 0 {
		c = d
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+156))
	if an <= 0 {
		c = d
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+152))
	if 0 < ao {
		goto X
	}
	C = A
Y:
	at = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[at].(func(*base.Module, int32))(m, C)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(D)+156)) = 0
	c = D
e:
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = 2
	av = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if av != 0 {
		goto f
	}
	E = 111
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if b == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if aw != 0 {
		goto Z
	}
	ax = *(*int32)(unsafe.Add(a, _consts[110]))
	if ax == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, _consts[111]))
	if ay == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[az].(func(*base.Module, int32))(m, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if H != 0 {
		goto ac
	}
ad:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if e == I {
		goto h
	}
	if i == e {
		goto h
	}
	Fn12449(m, e)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	Fn12409(m, e)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
h:
	if i != 0 {
		goto ae
	}
af:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if J != 0 {
		goto ag
	}
ah:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K != 0 {
		goto ai
	}
aj:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if L != 0 {
		goto ak
	}
al:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N != 0 {
		goto am
	}
an:
	O = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if O != 0 {
		goto ao
	}
ap:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P != 0 {
		goto aq
	}
ar:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Q != 0 {
		goto as
	}
at:
	aT = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[aT].(func(*base.Module, int32))(m, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = aV
au:
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 0
d:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if S == 0 {
		goto i
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if aW&1 == 0 {
		goto i
	}
	Fn12594(m, S)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aY - 1
i:
	goto C
V:
	Fn12410(m, z)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	goto W
X:
	B = d
av:
	ap = Fn12574(m, B+108)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+152))
	if 0 < ar {
		B = h
		goto av
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)+160))
	C = as
	goto Y
Z:
	R = F
	goto au
aa:
	Fn12553(m, G)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto ab
ac:
	Fn12560(m, H)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto ad
ae:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn12449(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Fn12409(m, i)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto af
ag:
	Fn12739(m, l0, J)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto ah
ai:
	aJ = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[aJ].(func(*base.Module, int32))(m, K)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto aj
ak:
	aL = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[aL].(func(*base.Module, int32))(m, L)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto al
am:
	aN = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[aN].(func(*base.Module, int32))(m, N)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto an
ao:
	Fn12407(m, O)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto ap
aq:
	aQ = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[aQ].(func(*base.Module, int32))(m, P)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto ar
as:
	Fn12153(m, Q)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto at
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	goto E
F:
	a3 = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[a3].(func(*base.Module, int32))(m, T)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto G
H:
	Fn12135(m, U)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto I
J:
	a6 = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[a6].(func(*base.Module, int32))(m, V)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto K
L:
	Fn12153(m, W)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, b, K, q, h, r, s, L, N, O, P, Q, d, i, R, j int32
	var k, t, S, u, T, U, V, W, v, X, Y, Z, aa, ab, e, w int32
	var x, ac, ad, ae, af, ag, ah, y, ai, aj, ak, al, am, an, ao, ap int32
	var z, aq, A, ar, f, as, B, at, au, l, n, av, aw, ax, ay, az int32
	var C, aA, aB, aC, D, aD, aE, aF, aG, aH, E, aI, aJ, aK, F, aL int32
	var G, aM, aN, aO, H, aP, aQ, aR, aS, aT, g, aU, o, aV, p, aW int32
	var I, aX, aY int32
	var J int64
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	Fn12939(m, c+-4, l0, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l6 == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	z = Fn12636(m, ap, l6)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	A = Fn12636(m, z, 9343065)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = J
	Fn12946(m, l0, l2, l1, 2, f, f, f, A, c+-32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I != 0 {
		goto n
	}
h:
	m.G0 = b - -64
	return
a:
	return
b:
	if l4 != 0 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aS = Fn12636(m, aR, 9355080)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	g = aS
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aU == 2 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	p = 0
	Fn12946(m, l0, l2, l1, 2, p, p, p, g, c+-48)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto g
i:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ay = Fn12642(m, c+-8)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	C = Fn12636(m, ax, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	aB = Fn12636(m, C, 9225061)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[aD].(func(*base.Module, int32))(m, D)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
c:
	av = Fn12622(m, n)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	if l != 0 {
		goto i
	}
	n = 0
	goto c
k:
	at = Fn12636(m, B, 9245950)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	l = at
	goto j
m:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if l3 != 0 {
		goto r
	}
	if q == 2 {
		goto s
	}
	an = Fn12636(m, h, 9222554)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	goto b
r:
	if q == 2 {
		goto t
	}
	r = 9292455
u:
	s = Fn12636(m, h, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch N - 4 {
	case 0, 1:
		goto v
	default:
	case 10:
		goto w
	case 11:
		goto x
	}
d:
	d = 9292961
e:
	i = Fn12636(m, s, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	if j&256 != 0 {
		k = 8813855
		goto l
	}
	if j&64 != 0 {
		k = 8809618
		goto l
	}
	if j&128 == 0 {
		u = i
		goto y
	}
	k = 8811478
l:
	t = Fn12636(m, i, k)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	u = t
y:
	T = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch T - 4 {
	case 0, 1:
		goto z
	default:
	case 10:
		goto A
	case 11:
		goto B
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	v = Fn12636(m, u, 9272110)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	if Y != 0 {
		goto C
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l3)+112))
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x != 0 {
		goto D
	}
E:
	if w == 0 {
		goto F
	}
	ae = Fn12622(m, 8389264)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn12636(m, ae, w)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	y = Fn12636(m, ag, 8389010)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if e == 0 {
		B = y
		goto k
	}
	aj = Fn12636(m, y, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	l = aj
	goto j
t:
	r = 9292502
	goto u
x:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+60)))
	if Q&1 != 0 {
		goto d
	}
	d = 9292101
	goto e
w:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+48)))
	if P&2 != 0 {
		goto d
	}
	d = 9292101
	goto e
v:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+48)))
	if O&8 != 0 {
		goto d
	}
	d = 9292101
	goto e
B:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+60)))
	if W&1 == 0 {
		goto b
	}
	goto f
A:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+48)))
	if V&2 != 0 {
		goto f
	}
	goto b
z:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+48)))
	if U&8 != 0 {
		goto f
	}
	goto b
C:
	Z = Fn12636(m, v, 9156941)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	n = ab
	goto c
D:
	ac = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[ac].(func(*base.Module, int32))(m, x)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto E
F:
	if e != 0 {
		n = e
		goto c
	}
	B = 0
	goto k
s:
	al = Fn12636(m, h, 9222590)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	goto b
o:
	aF = Fn12623(m, l4)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	E = Fn12636(m, aH, 9271260)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	aJ = Fn12642(m, c+-8)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	F = Fn12636(m, E, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if G != 0 {
		goto G
	}
	H = F
H:
	aP = Fn12636(m, H, 9343064)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	g = aP
	goto p
G:
	aM = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[aM].(func(*base.Module, int32))(m, G)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	H = aO
	goto H
q:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	Fn12946(m, l0, l2, l1, 2, l5, o, o, g, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto g
n:
	aX = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[aX].(func(*base.Module, int32))(m, I)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn13841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var G, an, b, ao, ap, aq, H, ar, as, at, au, av, aw, ax, ay, az int32
	var r, aA, aB, I, J, K, aC, aD, L, N, O, aE, aF, d, e, aG int32
	var aH, P, Q, aI, aJ, aK, aL, R, aM, aN, s, aO, S, T, aP, t int32
	var aQ, aR, aS, i, f, g, U, aT, aU, aV, aW, aX, aY, V, u, W int32
	var X, aZ, j, Y, a0, Z, k, v, a1, a2, a3, aa, w, x, a4, y int32
	var ab, a5, ac, z, a6, a7, a8, h, a9, ad, ba, bb, A, bc, bd, be int32
	var ae, l, af, bf, ag, bg, bh, B, bi, bj, n, bk, o, ah, bl, bm int32
	var ai, bn, bo, p, q, aj, C, ak, bp, D, bq, al, am, br, bs, E int32
	var bt, bu, bv, bw, bx, by, bz, F, bA, c int32
	G = 0
	an = m.G0
	b = an - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	if l2 != 128 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ao != 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if ap == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	if aq != 0 {
		goto c
	}
	H = Fn13781(m, l0, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if uint32(H) < 2 {
		c = H
		goto b
	}
c:
	as = Fn15882(m, l1, 51, 2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto f
	}
	au = Fn15871(m, l1, 2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto f
	}
	aw = Fn15871(m, l1, 2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto m
	}
f:
	Fn14959(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn14960(m, 8975409, 872, 8806967)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	r = 0
	Fn13931(m, l0, 80, 786691, r, r)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	c = r
b:
	m.G0 = b + 16
	return c
a:
	return 0
m:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+2160))
	if aB == 0 {
		goto n
	}
	J = l0 + 2172
	K = l0 + 2176
o:
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aD
	L = 1
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = base.B2i32(N != L)
	if O == 0 {
		goto p
	}
	R = N
q:
	if R != 0 {
		S = O
		goto g
	}
	Fn14959(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn14960(m, 8975409, 884, 8806967)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	s = 0
	Fn13931(m, l0, 80, 101, s, s)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	c = s
	goto b
n:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = I + 396
	K = I + 400
	goto o
g:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+930)))
	if T == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	if aP != 0 {
		goto h
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+640)) = t
	aQ = Fn13842(m, l0, l1, T, t)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		c = t
		goto b
	}
r:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+2396))
	if bj != 1 {
		goto i
	}
	n = 0
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+2536))
	if bk != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+2536)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	if bo != 0 {
		goto u
	}
	al = n
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+2536)) = al
	am = 1
w:
	if am != 0 {
		goto i
	}
	Fn14959(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn14960(m, 8975409, 935, 8806967)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	E = 0
	Fn13931(m, l0, 80, 786691, E, E)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	c = E
	goto b
p:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if aF != 0 {
		S = L
		goto g
	}
	d = b + 8
	e = b + 12
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG)+18)))
	switch aH&3 - 1 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+2160))
	if P == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+2156))
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
d:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = aL
	goto q
y:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23321594
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23321592
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23321592
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	goto d
A:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(Q)+400))
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)+396))
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	goto d
h:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+2160))
	i = 0
	f = i
	g = i
	U = i
B:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT+f))))
	aV = Fn13628(m, l0, aU, 131076)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		l = g
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX+f))))
	V = 772
	u = 0
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+980))
	if X == u {
		k = u
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(W)+976))
	j = aZ
	Y = X
C:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(j+16))))
	if aY != a0 {
		goto D
	}
	k = j
k:
	if k == 0 {
		goto E
	}
	v = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+116))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+40))
	aa = k + a3&8
	w = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if w < v {
		h = v
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if x < 0 {
		h = v
		goto e
	}
	if x != 0 {
		goto F
	}
	y = 1
G:
	if w != 0 {
		goto H
	}
	z = y
I:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+116))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+40)))
	if a8&8 != 0 {
		h = z
		goto e
	}
	h = z
e:
	if h == 0 {
		l = g
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(a9+f))))
	if ad == 0 {
		goto J
	}
	bd = Fn13842(m, l0, l1, ad, g)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto K
	}
	ae = g + 1
	if S&base.B2i32(aS != i) == 0 {
		ag = ae
		goto L
	}
	l = ae
j:
	af = U + 1
	bf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(af) < uint32(bf) {
		f = f + 2
		g = l
		U = af
		goto B
	}
	ag = l
L:
	if ag != 0 {
		goto r
	}
	Fn14959(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn14960(m, 8975409, 928, 8806967)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	B = 0
	Fn13931(m, l0, 80, 101, B, B)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	c = B
	goto b
D:
	Z = Y - 1
	if Z != 0 {
		j = j + 40
		Y = Z
		goto C
	}
	k = u
	goto k
E:
	h = 0
	goto e
F:
	a4 = Fn13973(m, l0, V, x)
	a = m.M
	y = base.B2i32(a4 <= 0)
	goto G
H:
	ab = 0
	a5 = Fn13973(m, l0, V, w)
	a = m.M
	if ab <= a5 {
		goto M
	}
	ac = ab
N:
	z = ac
	goto I
M:
	ac = y
	goto N
J:
	Fn14959(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn14960(m, 8975409, 913, 8806967)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	A = 0
	Fn13931(m, l0, 80, 101, A, A)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	c = A
	goto b
K:
	c = 0
	goto b
i:
	bu = Fn15872(m, l1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		goto l
	}
	bw = Fn15872(m, l1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		goto l
	}
	c = 1
	goto b
s:
	o = l0 + 2512
	ah = n
O:
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn15598(m, bl)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	ai = ah + 1
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+2536))
	if ai != bn {
		o = o + 4
		ah = ai
		goto O
	}
	goto t
u:
	p = l0 + 2512
	q = l0 + 2528
	aj = n
P:
	C = *(*int32)(unsafe.Add(a, uint32(p-1896)))
	*(*int32)(unsafe.Add(a, uint32(p))) = C
	ak = *(*int32)(unsafe.Add(a, uint32(C)+20))
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = ak + 1
	if base.B2i32(0 < ak) != 1 {
		am = n
		goto w
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(q-1896))))
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(bp)
	D = aj + 1
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	if D != bq {
		p = p + 4
		q = q + 2
		aj = D
		goto P
	}
	al = D
	goto v
l:
	Fn14959(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn14960(m, 8975409, 941, 8806967)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	F = 0
	Fn13931(m, l0, 80, 786691, F, F)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	c = F
	goto b
}
func Fn13963(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aO, e, W, f, aP, X, Y, Z, r, aa, ab, aQ, aR, aS, ac, ad int32
	var k, ae, af, ag, ah, n, L, l, aT, ai, aU, aV, N, aj, aW, aX int32
	var aY, d, aZ, ak, a0, a1, b, a2, s, al, am, a3, a4, a5, a6, a7 int32
	var an, ao, a8, a9, ba, bb, bc, bd, be, o, t, bf, ap, bg, aq, bh int32
	var ar, bi, bj, O, as, bk, bl, bm, at, au, av, aw, ax, P, bn, bo int32
	var ay, az, bp, aA, aB, aC, aD, bq, aE, br, bs, bt, Q, R, S, bu int32
	var bv, T, bw, aF, bx, c, by, bz, U, u, aG, v, aH, w, aI, V int32
	var aJ, p, bA, bB, bC, bD, bE, q int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, g, x, y, z, A, B, C, D int64
	var aK, h, aL, i, E, F, G, H, I, J, K, aM, j, aN int64
	aO = m.G0
	e = aO - 272
	m.G0 = e
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(W) < uint32(f+aP) {
		goto b
	}
	X = 17740
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+2028))
	if uint32(Y) <= uint32(X) {
		goto l
	}
	Z = Y
m:
	if uint32(Z) < uint32(W) {
		goto b
	}
	r = -3
	if f == 0 {
		q = r
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e)+264)) = 0
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	ab = 8
	aQ = aa<<(uint(ab)%32) | int32(uint32(aa)>>(uint(ab)%32))
	*(*uint16)(unsafe.Add(a, uint32(e)+270)) = uint16(aQ)
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+272))
	ac = e + 264
	ad = *(*int32)(unsafe.Add(a, uint32(aS)))
	if ad == 0 {
		goto n
	}
	k = ad
o:
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if af == ae {
		ag = ae
		goto p
	}
	bF = *(*int64)(unsafe.Add(a, uint32(k)))
	bG = *(*int64)(unsafe.Add(a, uint32(ac)))
	if bF != bG {
		k = af
		goto o
	}
	ag = k
p:
	bH = *(*int64)(unsafe.Add(a, uint32(k)))
	bI = *(*int64)(unsafe.Add(a, uint32(ac)))
	if bH == bI {
		goto q
	}
	ah = ag
r:
	n = ah
s:
	if n == 0 {
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a0 != a1 {
		goto b
	}
	b = ak
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a2 == 0 {
		goto v
	}
	ao = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	bc = m.T0[bb].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 22, ao, a8+a9, f, ao, e+260)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc <= 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+260))
	if be != f {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f <= 8 {
		goto w
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	O = 3
	as = bj + o>>(uint(O)%32)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(o&7)+uint32(_consts[113]))))
	bm = bk | bl
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(bm)
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = 1
	av = at>>(uint(O)%32) + au
	aw = f + at
	ax = (aw - au) >> (uint(O) % 32)
	if av < ax {
		goto x
	}
	aC = aw
	aD = ax
y:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aE = bq + aD
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aC&7)+uint32(_consts[114]))))
	bt = br | bs
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(bt)
g:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if Q == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+36))
	S = (Q - 1) >> 3
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(R+S))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(Q&7)+uint32(_consts[114]))))
	if bu != bv {
		goto h
	}
	if 0 < S {
		goto z
	}
A:
	Fn15841(m, R, 8977267, 690)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
h:
	if n != 0 {
		q = r
		goto c
	}
	c = Fn13346(m, e+264, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if c != 0 {
		goto B
	}
C:
	if b != 0 {
		goto i
	}
b:
	q = -1
c:
	m.G0 = e + 272
	return q
l:
	Z = X
	goto m
n:
	n = 0
	goto s
q:
	ah = k
	goto r
t:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = Fn15839(m, 40, 8977267, 76)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if l == 0 {
		d = 0
		goto f
	}
	if L == 0 {
		N = 0
		goto j
	}
	ai = Fn15838(m, L, 8977267, 80)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if ai != 0 {
		N = ai
		goto j
	}
	Fn15841(m, l, 8977267, 81)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	d = 0
f:
	if d == 0 {
		goto b
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bM
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aZ
	b = d
	goto u
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = N
	aj = Fn15839(m, int32(uint32(L+7)>>3), 8977267, 91)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aj != 0 {
		*(*int32)(unsafe.Add(a, uint32(l)+36)) = aj
		d = l
		goto f
	}
	Fn15841(m, N, 8977267, 93)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn15841(m, l, 8977267, 94)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	d = 0
	goto f
i:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn15841(m, bA, 8977267, 109)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn15841(m, bC, 8977267, 110)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn15841(m, b, 8977267, 111)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto b
d:
	if n != 0 {
		goto b
	}
	if b == 0 {
		goto b
	}
	goto i
v:
	s = f
D:
	al = 256
	if uint32(al) <= uint32(s) {
		goto E
	}
	am = s
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 22, 0, e, am, 0, e+260)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 <= 0 {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+260))
	an = s - a7
	if an != 0 {
		s = an
		goto D
	}
	q = r
	goto c
E:
	am = al
	goto F
w:
	if o+f <= o {
		goto g
	}
	t = o
G:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ap = bf + t>>3
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	aq = 1
	bh = int32(int64(bg) | int64(aq<<(uint(t&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(bh)
	ar = t + aq
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ar < bi+f {
		t = ar
		goto G
	}
	goto g
x:
	P = av
H:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bo = 255
	*(*uint8)(unsafe.Add(a, uint32(bn+P))) = uint8(bo)
	ay = 1
	az = P + ay
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aA = bp + f
	aB = (aA - ay) >> 3
	if az < aB {
		P = az
		goto H
	}
	aC = aA
	aD = aB
	goto y
z:
	T = S + 1
I:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(T+R-2))))
	if bw != 255 {
		goto h
	}
	aF = T - 1
	if 2 <= aF {
		T = aF
		goto I
	}
	goto A
B:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	U = *(*int32)(unsafe.Add(a, uint32(bz)+272))
	u = *(*int32)(unsafe.Add(a, uint32(U)))
	if u != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = c
	p = c
e:
	if p != 0 {
		q = r
		goto c
	}
	goto C
K:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	p = c
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aJ
	if V == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = c
	p = c
	goto e
M:
	v = u
	aH = aG
N:
	if aH == 0 {
		goto O
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w == 0 {
		goto K
	}
	i = *(*int64)(unsafe.Add(a, uint32(w)))
	E = 56
	F = 65280
	G = 40
	H = 16711680
	I = 24
	J = 4278190080
	K = 8
	aM = i<<(uint(E)%64) | i&F<<(uint(G)%64) | (i&H<<(uint(I)%64) | i&J<<(uint(K)%64)) | (int64(uint64(i)>>(uint(K)%64))&J | int64(uint64(i)>>(uint(I)%64))&H | (int64(uint64(i)>>(uint(G)%64))&F | int64(uint64(i)>>(uint(E)%64))))
	j = *(*int64)(unsafe.Add(a, uint32(c)))
	aN = j<<(uint(E)%64) | j&F<<(uint(G)%64) | (j&H<<(uint(I)%64) | j&J<<(uint(K)%64)) | (int64(uint64(j)>>(uint(K)%64))&J | int64(uint64(j)>>(uint(I)%64))&H | (int64(uint64(j)>>(uint(G)%64))&F | int64(uint64(j)>>(uint(E)%64))))
	aI = base.B2i32(uint64(aN) < uint64(aM)) - base.B2i32(uint64(aM) < uint64(aN))
	if aI <= 0 {
		v = w
		aH = aI
		goto N
	}
	V = v
	aJ = w
	goto k
J:
	g = *(*int64)(unsafe.Add(a, uint32(u)))
	x = 56
	y = 65280
	z = 40
	A = 16711680
	B = 24
	C = 4278190080
	D = 8
	aK = g<<(uint(x)%64) | g&y<<(uint(z)%64) | (g&A<<(uint(B)%64) | g&C<<(uint(D)%64)) | (int64(uint64(g)>>(uint(D)%64))&C | int64(uint64(g)>>(uint(B)%64))&A | (int64(uint64(g)>>(uint(z)%64))&y | int64(uint64(g)>>(uint(x)%64))))
	h = *(*int64)(unsafe.Add(a, uint32(c)))
	aL = h<<(uint(x)%64) | h&y<<(uint(z)%64) | (h&A<<(uint(B)%64) | h&C<<(uint(D)%64)) | (int64(uint64(h)>>(uint(D)%64))&C | int64(uint64(h)>>(uint(B)%64))&A | (int64(uint64(h)>>(uint(z)%64))&y | int64(uint64(h)>>(uint(x)%64))))
	aG = base.B2i32(uint64(aL) < uint64(aK)) - base.B2i32(uint64(aK) < uint64(aL))
	if aG <= 0 {
		goto M
	}
	V = 0
	aJ = u
	goto k
O:
	p = 0
	goto e
L:
	*(*int32)(unsafe.Add(a, uint32(U))) = c
	p = c
	goto e
}
func Fn14748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var az, aA, aB, h, u, aC, aD, aE, aF, aG, v, aH, aI, aJ, aK, aL int32
	var aM, aN, e, w, aO, aP, x, y, i, z, aQ, A, B, C, D, j int32
	var E, aR, F, G, H, I, k, J, aS, K, L, N, O, aT, P, aU int32
	var l, aV, aW, aX, n, o, aY, aZ, a0, a1, a2, a3, Q, p, R, a4 int32
	var S, T, U, V, a5, a6, W, q, X, a7, Y, Z, aa, a8, a9, ab int32
	var r, ac, ba, ad, ae, af, ag, bb, ah, ai, bc, bd, be, bf, aj, s int32
	var ak, bg, al, am, an, ao, bh, bi, ap, t, aq, bj, ar, as, at, au int32
	var av, bk, bl, b, c, bm, bn, aw, d, bo, bp, ax, bq, br, f, bs int32
	var bt, bu, bv, g, ay, bw int32
	if l0 == 0 {
		goto x
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	switch aB - 2 {
	case 0:
		goto y
	default:
	case 2:
		h = 23370112
		goto e
	case 4:
		goto z
	}
i:
	Fn14959(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn14960(m, 8985643, 309, 8994260)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	g = 104
c:
	ay = 0
	Fn14961(m, 16, g, ay, ay)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	return 0
x:
	Fn14959(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn14960(m, 8985643, 299, 8994260)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		g = 134
		goto c
	}
a:
	return 0
A:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aG&1 != 0 {
		goto B
	}
	v = 8476236
C:
	aH = Fn15901(m, l1, l2, 8762804, v)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto D
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aM = Fn15900(m, l1, l2, 8476223, aL)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto E
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 0 {
		goto F
	}
	w = 0
G:
	if w != 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	switch aP - 406 {
	case 0:
		x = 8886667
		goto k
	case 1:
		goto H
	default:
		b = 103
		c = 181
	}
b:
	Fn14959(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn14960(m, 8985643, c, 8994235)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	g = b
	goto c
e:
	u = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if u == 0 {
		goto i
	}
	aC = Fn15901(m, l1, l2, 8494271, u)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto A
	}
	goto i
z:
	h = 23370128
	goto e
y:
	h = 23370120
	goto e
B:
	v = 8774881
	goto C
D:
	Fn14959(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn14960(m, 8985643, 318, 8994260)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	g = 102
	goto c
E:
	return 0
j:
	aw = 0
	if e <= aw {
		goto I
	}
	d = aw
J:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	if bo == e {
		goto K
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	if bp == e {
		goto L
	}
	ax = d + 16
	if ax != 656 {
		d = ax
		goto J
	}
	f = 0
f:
	if f == 0 {
		goto l
	}
	bs = Fn15901(m, l1, l2, 8624315, f)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		goto l
	}
	return 1
F:
	w = l1
	goto G
d:
	if e != 0 {
		goto j
	}
	return 1
k:
	if l2 == 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if y == 0 {
		goto m
	}
	i = l2
	z = y
M:
	aQ = Fn27948(m, 8631466, z)
	a = m.M
	if aQ == 0 {
		goto N
	}
	A = i + 20
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != 0 {
		i = A
		z = B
		goto M
	}
m:
	C = 0
O:
	if l2 == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if D == 0 {
		goto n
	}
	j = l2
	E = D
P:
	aR = Fn27948(m, 9004428, E)
	a = m.M
	if aR == 0 {
		goto Q
	}
	F = j + 20
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G != 0 {
		j = F
		E = G
		goto P
	}
n:
	H = 0
R:
	if l2 == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if I == 0 {
		goto o
	}
	k = l2
	J = I
S:
	aS = Fn27948(m, 8993355, J)
	a = m.M
	if aS == 0 {
		goto T
	}
	K = k + 20
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L != 0 {
		k = K
		J = L
		goto S
	}
o:
	N = 0
U:
	if l1 != 0 {
		goto g
	}
	if C != 0 {
		goto g
	}
	if H != 0 {
		goto g
	}
	if N == 0 {
		goto V
	}
g:
	O = Fn14319(m, l3)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	P = Fn14319(m, l3)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	l = Fn14319(m, l3)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if l == 0 {
		goto W
	}
	aW = Fn14800(m, l0, O, P, l, l3)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto X
	}
	n = 524303
	o = 205
	aY = Fn15903(m, l1, l2, 8631466, O)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		b = n
		c = o
		goto b
	}
	a0 = Fn15903(m, l1, l2, 9004428, P)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		b = n
		c = o
		goto b
	}
	a2 = Fn15903(m, l1, l2, 8993355, l)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		b = n
		c = o
		goto b
	}
V:
	if l2 == 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Q == 0 {
		goto p
	}
	p = l2
	R = Q
Y:
	a4 = Fn27948(m, 8610331, R)
	a = m.M
	if a4 == 0 {
		goto Z
	}
	S = p + 20
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T != 0 {
		p = S
		R = T
		goto Y
	}
p:
	U = 0
aa:
	if U|l1 == 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if V == 0 {
		goto ab
	}
	a5 = Fn15903(m, l1, l2, 8610331, V)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		goto q
	}
	b = 524303
	c = 220
	goto b
H:
	x = 8886642
	goto k
N:
	C = i
	goto O
Q:
	H = j
	goto R
T:
	N = k
	goto U
W:
	b = 524291
	c = 194
	goto b
X:
	b = 141
	c = 199
	goto b
q:
	if l2 == 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if W == 0 {
		goto r
	}
	q = l2
	X = W
ac:
	a7 = Fn27948(m, 8808760, X)
	a = m.M
	if a7 == 0 {
		goto ad
	}
	Y = q + 20
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z != 0 {
		q = Y
		X = Z
		goto ac
	}
r:
	aa = 0
ae:
	if aa|l1 == 0 {
		goto s
	}
	a8 = Fn15901(m, l1, l2, 8808760, x)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		goto s
	}
	b = 524303
	c = 230
	goto b
Z:
	U = p
	goto aa
ab:
	b = 122
	c = 215
	goto b
s:
	if l2 == 0 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ab == 0 {
		goto t
	}
	r = l2
	ac = ab
af:
	ba = Fn27948(m, 8587029, ac)
	a = m.M
	if ba == 0 {
		goto ag
	}
	ad = r + 20
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae != 0 {
		r = ad
		ac = ae
		goto af
	}
t:
	af = 0
ah:
	if af|l1 == 0 {
		goto u
	}
	ag = 173
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ah == 0 {
		goto ai
	}
	ai = Fn14826(m, l0, ah, bb, l4, l3)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if ai == 0 {
		goto aj
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l4)))
	be = Fn15902(m, l1, l2, 8587029, bd, ai)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		goto u
	}
	b = 524303
	c = 253
	goto b
ad:
	aa = q
	goto ae
u:
	if l2 == 0 {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aj == 0 {
		goto v
	}
	s = l2
	ak = aj
ak:
	bg = Fn27948(m, 8584809, ak)
	a = m.M
	if bg == 0 {
		goto al
	}
	al = s + 20
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am != 0 {
		s = al
		ak = am
		goto ak
	}
v:
	an = 0
am:
	if an|l1 == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ao == 0 {
		goto h
	}
	bh = Fn15903(m, l1, l2, 8584809, ao)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto h
	}
	b = 524303
	c = 265
	goto b
ag:
	af = r
	goto ah
ai:
	b = ag
	c = 242
	goto b
aj:
	b = ag
	c = 247
	goto b
h:
	if l2 == 0 {
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ap == 0 {
		goto w
	}
	t = l2
	aq = ap
an:
	bj = Fn27948(m, 8933146, aq)
	a = m.M
	if bj == 0 {
		goto ao
	}
	ar = t + 20
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as != 0 {
		t = ar
		aq = as
		goto an
	}
w:
	at = 0
ap:
	if at|l1 == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if au == 0 {
		goto d
	}
	if av == 0 {
		goto d
	}
	bk = Fn15902(m, l1, l2, 8933146, au, av)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		goto d
	}
	b = 524303
	c = 280
	goto b
al:
	an = s
	goto am
ao:
	at = t
	goto ap
l:
	Fn14959(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn14960(m, 8985643, 346, 8994260)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	g = 141
	goto c
I:
	f = 0
	goto f
L:
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	f = br
	goto f
K:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	f = bq
	goto f
}
func Fn15333(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ald, b, T, Cg, c1, Ch, Ci, tx, Cj, ty, Ck, Cl, Cm, Cn, tz, tA int32
	var U, V, Co, c2, Cp, Cq, tB, Cr, tC, Cs, Ct, Cu, Cv, tD, tE, f int32
	var Cw, c3, Cx, Cy, tF, Cz, tG, CA, CB, CC, CD, tH, tI, tJ, J, W int32
	var CE, c4, CF, CG, tK, CH, tL, CI, CJ, CK, CL, tM, tN, K, Q, CM int32
	var c5, CN, CO, tO, CP, tP, CQ, CR, CS, CT, tQ, tR, g, CU, c6, CV int32
	var CW, tS, CX, tT, CY, CZ, C0, C1, tU, tV, h, C2, c7, C3, C4, tW int32
	var C5, tX, C6, C7, C8, C9, tY, tZ, i, Da, c8, Db, Dc, t0, Dd, t1 int32
	var De, Df, Dg, Dh, t2, t3, j, Di, c9, Dj, Dk, t4, Dl, t5, Dm, Dn int32
	var Do, Dp, t6, t7, L, R, Dq, da, Dr, Ds, t8, Dt, t9, Du, Dv, Dw int32
	var Dx, ua, ub, k, Dy, db, Dz, DA, uc, DB, ud, DC, DD, DE, DF, ue int32
	var uf, l, DG, dc, DH, DI, ug, DJ, uh, DK, DL, DM, DN, ui, uj, n int32
	var DO, dd, DP, DQ, uk, DR, ul, DS, DT, DU, DV, um, un, o, DW, de int32
	var DX, DY, uo, DZ, up, D0, D1, D2, D3, uq, ur, p, D4, df, D5, D6 int32
	var us, D7, ut, D8, D9, Ea, Eb, uu, uv, q, Ec, dg, Ed, Ee, uw, Ef int32
	var ux, Eg, Eh, Ei, Ej, uy, uz, r, Ek, dh, El, Em, uA, En, uB, Eo int32
	var Ep, Eq, Er, uC, uD, s, Es, di, Et, Eu, uE, Ev, uF, Ew, Ex, Ey int32
	var Ez, uG, uH, t, EA, dj, EB, EC, uI, ED, uJ, EE, EF, EG, EH, uK int32
	var uL, N, EI, dk, EJ, EK, uM, EL, uN, EM, EN, EO, EP, uO, uP, EQ int32
	var dl, ER, ES, uQ, ET, uR, EU, EV, EW, EX, uS, uT, EY, dm, EZ, E0 int32
	var uU, E1, uV, E2, E3, E4, E5, uW, uX, E6, dn, E7, E8, uY, E9, uZ int32
	var Fa, Fb, Fc, Fd, u0, u1, Fe, do, Ff, Fg, u2, Fh, u3, Fi, Fj, Fk int32
	var Fl, u4, u5, Fm, dp, Fn, Fo, u6, Fp, u7, Fq, Fr, Fs, Ft, u8, u9 int32
	var Fu, dq, Fv, Fw, va, Fx, vb, Fy, Fz, FA, FB, vc, vd, FC, dr, FD int32
	var FE, ve, FF, vf, FG, FH, FI, FJ, vg, vh, FK, ds, FL, FM, vi, FN int32
	var vj, FO, FP, FQ, FR, vk, vl, FS, dt, FT, FU, vm, FV, vn, FW, FX int32
	var FY, FZ, vo, vp, F0, du, F1, F2, vq, F3, vr, F4, F5, F6, F7, vs int32
	var vt, F8, dv, F9, Ga, vu, Gb, vv, Gc, Gd, Ge, Gf, vw, vx, Gg, dw int32
	var Gh, Gi, vy, Gj, vz, Gk, Gl, Gm, Gn, vA, vB, Go, dx, Gp, Gq, vC int32
	var Gr, vD, Gs, Gt, Gu, Gv, vE, vF, Gw, dy, Gx, Gy, vG, Gz, vH, GA int32
	var GB, GC, GD, vI, vJ, GE, dz, GF, GG, vK, GH, vL, GI, GJ, GK, GL int32
	var vM, vN, GM, dA, GN, GO, vO, GP, vP, GQ, GR, GS, GT, vQ, vR, GU int32
	var dB, GV, GW, vS, GX, vT, GY, GZ, G1, G2, vU, vV, G3, dC, G4, G5 int32
	var vW, G6, vX, G7, G8, G9, Ha, vY, vZ, Hb, dD, Hc, Hd, v0, He, v1 int32
	var Hf, Hg, Hh, Hi, v2, v3, c, Hj, dE, Hk, Hl, v4, Hm, v5, Hn, Ho int32
	var Hp, Hq, v6, v7, u, Hr, dF, Hs, Ht, v8, Hu, v9, Hv, Hw, Hx, Hy int32
	var wa, wb, v, Hz, dG, HA, HB, wc, HC, wd, HD, HE, HF, HG, we, wf int32
	var w, HH, dH, HI, HJ, wg, HK, wh, HL, HM, HN, HO, wi, wj, x, HP int32
	var dI, HQ, HR, wk, HS, wl, HT, HU, HV, HW, wm, wn, y, HX, dJ, HY int32
	var HZ, wo, H0, wp, H1, H2, H3, H4, wq, wr, z, H5, dK, H6, H7, ws int32
	var H8, wt, H9, Ia, Ib, Ic, wu, wv, A, Id, dL, Ie, If, ww, Ig, wx int32
	var Ih, Ii, Ij, Ik, wy, wz, B, Il, dM, Im, In, wA, Io, wB, Ip, Iq int32
	var Ir, Is, wC, wD, C, It, dN, Iu, Iv, wE, Iw, wF, Ix, Iy, Iz, IA int32
	var wG, wH, O, S, IB, dO, IC, ID, wI, IE, wJ, IF, IG, IH, II, wK int32
	var wL, IJ, D, IK, dP, IL, IM, wM, IN, wN, IO, IP, IQ, IR, wO, wP int32
	var IS, P, IT, dQ, IU, IV, wQ, IW, wR, IX, IY, IZ, I0, wS, wT, I1 int32
	var I2, dR, I3, I4, wU, I5, wV, I6, I7, I8, I9, wW, wX, Ja, d, Jb int32
	var dS, Jc, Jd, wY, Je, wZ, Jf, Jg, Jh, Ji, w0, w1, Jj, E, Jk, dT int32
	var Jl, Jm, w2, Jn, w3, Jo, Jp, Jq, Jr, w4, w5, Js, e, Jt, dU, Ju int32
	var Jv, w6, Jw, w7, Jx, Jy, Jz, JA, w8, w9, F, JB, dV, JC, JD, xa int32
	var JE, xb, JF, JG, JH, JI, xc, xd, G, JJ, dW, JK, JL, xe, JM, xf int32
	var JN, JO, JP, JQ, xg, xh, H, JR, dX, JS, JT, xi, JU, xj, JV, JW int32
	var JX, JY, xk, xl, I, JZ, dY, J0, J1, xm, J2, xn, J3, J4, J5, J6 int32
	var xo, xp int32
	var dZ, xq, d0, jP, jQ, X, fV, Y, fW, rB, Z, xr, rC, lL, lM, xs int64
	var J7, fX, J8, fY, J9, lN, Ka, lO, Kb, Kc, lP, ale, Kd, xt, xu, Ke int64
	var Kf, Kg, Kh, Ki, Kj, Kk, alf, Kl, Km, lQ, alg, Kn, Ko, alh, Kp, Kq int64
	var Kr, ali, Ks, Kt, Ku, alj, alk, Kv, Kw, all, Kx, Ky, alm, aln, d1, xv int64
	var d2, jR, jS, aa, fZ, ab, f0, rD, ac, xw, rE, lR, lS, xx, Kz, f1 int64
	var KA, f2, KB, lT, KC, lU, KD, KE, lV, alo, KF, xy, xz, KG, KH, KI int64
	var KJ, KK, KL, KM, alp, KN, KO, lW, alq, KP, KQ, alr, KR, KS, KT, als int64
	var KU, KV, KW, alt, alu, KX, KY, alv, KZ, K0, alw, alx, d3, xA, d4, jT int64
	var jU, ad, f3, ae, f4, rF, af, xB, rG, lX, lY, xC, K1, f5, K2, f6 int64
	var K3, lZ, K4, l2, K5, K6, l3, aly, K7, xD, xE, K8, K9, La, Lb, Lc int64
	var Ld, Le, alz, Lf, Lg, l4, alA, Lh, Li, alB, Lj, Lk, Ll, alC, Lm, Ln int64
	var Lo, alD, alE, Lp, Lq, alF, Lr, Ls, alG, alH, d5, xF, d6, jV, jW, ag int64
	var f7, ah, f8, rH, ai, xG, rI, l5, l6, xH, Lt, f9, Lu, ga, Lv, l7 int64
	var Lw, l8, Lx, Ly, l9, alI, Lz, xI, xJ, LA, LB, LC, LD, LE, LF, LG int64
	var alJ, LH, LI, ma, alK, LJ, LK, alL, LL, LM, LN, alM, LO, LP, LQ, alN int64
	var alO, LR, LS, alP, LT, LU, alQ, alR, d7, xK, d8, jX, jY, aj, gb, ak int64
	var gc, rJ, al, xL, rK, mb, mc, xM, LV, gd, LW, ge, LX, md, LY, me int64
	var LZ, L0, mf, alS, L1, xN, xO, L2, L3, L4, L5, L6, L7, L8, alT, L9 int64
	var Ma, mg, alU, Mb, Mc, alV, Md, Me, Mf, alW, Mg, Mh, Mi, alX, alY, Mj int64
	var Mk, alZ, Ml, Mm, al0, al1, d9, xP, ea, jZ, j0, am, gf, an, gg, rL int64
	var ao, xQ, rM, mh, mi, xR, Mn, gh, Mo, gi, Mp, mj, Mq, mk, Mr, Ms int64
	var ml, al2, Mt, xS, xT, Mu, Mv, Mw, Mx, My, Mz, MA, al3, MB, MC, mm int64
	var al4, MD, ME, al5, MF, MG, MH, al6, MI, MJ, MK, al7, al8, ML, MM, al9 int64
	var MN, MO, ama, amb, eb, xU, ec, j1, j2, ap, gj, aq, gk, rN, ar, xV int64
	var rO, mn, mo, xW, MP, gl, MQ, gm, MR, mp, MS, mq, MT, MU, mr, amc int64
	var MV, xX, xY, MW, MX, MY, MZ, M0, M1, M2, amd, M3, M4, ms, ame, M5 int64
	var M6, amf, M7, M8, M9, amg, Na, Nb, Nc, amh, ami, Nd, Ne, amj, Nf, Ng int64
	var amk, aml, ed, xZ, ee, j3, j4, as, gn, at, gp, rP, au, x0, rQ, mt int64
	var mu, x1, Nh, gq, Ni, gr, Nj, mv, Nk, mw, Nl, Nm, mx, amm, Nn, x2 int64
	var x3, No, Np, Nq, Nr, Ns, Nt, Nu, amn, Nv, Nw, my, amo, Nx, Ny, amp int64
	var Nz, NA, NB, amq, NC, ND, NE, amr, ams, NF, NG, amt, NH, NI, amu, amv int64
	var ef, x4, eg, j5, j6, av, gs, aw, gt, rR, ax, x5, rS, mz, mA, x6 int64
	var NJ, gu, NK, gv, NL, mB, NM, mC, NN, NO, mD, amw, NP, x7, x8, NQ int64
	var NR, NS, NT, NU, NV, NW, amx, NX, NY, mE, amy, NZ, N0, amz, N1, N2 int64
	var N3, amA, N4, N5, N6, amB, amC, N7, N8, amD, N9, Oa, amE, amF, eh, x9 int64
	var ei, j7, j8, ay, gw, az, gx, rT, aA, ya, rU, mF, mG, yb, Ob, gy int64
	var Oc, gz, Od, mH, Oe, mI, Of, Og, mJ, amG, Oh, yc, yd, Oi, Oj, Ok int64
	var Ol, Om, On, Oo, amH, Op, Oq, mK, amI, Or, Os, amJ, Ot, Ou, Ov, amK int64
	var Ow, Ox, Oy, amL, amM, Oz, OA, amN, OB, OC, amO, amP, ej, ye, ek, j9 int64
	var ka, aB, gA, aC, gB, rV, aD, yf, rW, mL, mM, yg, OD, gC, OE, gD int64
	var OF, mN, OG, mO, OH, OI, mP, amQ, OJ, yh, yi, OK, OL, OM, ON, OO int64
	var OP, OQ, amR, OR, OS, mQ, amS, OT, OU, amT, OV, OW, OX, amU, OY, OZ int64
	var O0, amV, amW, O1, O2, amX, O3, O4, amY, amZ, el, yj, em, kb, kc, aE int64
	var gE, aF, gF, rX, aG, yk, rY, mR, mS, yl, O5, gG, O6, gH, O7, mT int64
	var O8, mU, O9, Pa, mV, am0, Pb, ym, yn, Pc, Pd, Pe, Pf, Pg, Ph, Pi int64
	var am1, Pj, Pk, mW, am2, Pl, Pm, am3, Pn, Po, Pp, am4, Pq, Pr, Ps, am5 int64
	var am6, Pt, Pu, am7, Pv, Pw, am8, am9, en, yo, eo, kd, ke, aH, gI, aI int64
	var gJ, rZ, aJ, yp, r0, mX, mY, yq, Px, gK, Py, gL, Pz, mZ, PA, m0 int64
	var PB, PC, m1, ana, PD, yr, ys, PE, PF, PG, PH, PI, PJ, PK, anb, PL int64
	var PM, m2, anc, PN, PO, and, PP, PQ, PR, ane, PS, PT, PU, anf, ang, PV int64
	var PW, anh, PX, PY, ani, anj, ep, yt, eq, kf, kg, aK, gM, aL, gN, r1 int64
	var aM, yu, r2, m3, m4, yv, PZ, gO, P0, gP, P1, m5, P2, m6, P3, P4 int64
	var m7, ank, P5, yw, yx, P6, P7, P8, P9, Qa, Qb, Qc, anl, Qd, Qe, m8 int64
	var anm, Qf, Qg, ann, Qh, Qi, Qj, ano, Qk, Ql, Qm, anp, anq, Qn, Qo, anr int64
	var Qp, Qq, ans, ant, er, yy, es, kh, ki, aN, gQ, aO, gR, r3, aP, yz int64
	var r4, m9, na, yA, Qr, gS, Qs, gT, Qt, nb, Qu, nc, Qv, Qw, nd, anu int64
	var Qx, yB, yC, Qy, Qz, QA, QB, QC, QD, QE, anv, QF, QG, ne, anw, QH int64
	var QI, anx, QJ, QK, QL, anz, QM, QN, QO, anA, anB, QP, QQ, anC, QR, QS int64
	var anD, anE, et, yD, eu, kj, kk, aQ, gU, aR, gV, r5, aS, yE, r6, nf int64
	var ng, yF, QT, gW, QU, gX, QV, nh, QW, ni, QX, QY, nj, anF, QZ, yG int64
	var yH, Q0, Q1, Q2, Q3, Q4, Q5, Q6, anG, Q7, Q8, nk, anH, Q9, Ra, anI int64
	var Rb, Rc, Rd, anJ, Re, Rf, Rg, anK, anL, Rh, Ri, anM, Rj, Rk, anN, anO int64
	var ev, yI, ew, kl, km, aT, gY, aU, gZ, r7, aV, yJ, r8, nl, nm, yK int64
	var Rl, g0, Rm, g1, Rn, nn, Ro, no, Rp, Rq, np, anP, Rr, yL, yM, Rs int64
	var Rt, Ru, Rv, Rw, Rx, Ry, anQ, Rz, RA, nq, anR, RB, RC, anS, RD, RE int64
	var RF, anT, RG, RH, RI, anU, anV, RJ, RK, anW, RL, RM, anX, anY, ex, yN int64
	var ey, kn, ko, aW, g2, aX, g3, r9, aY, yO, sa, nr, ns, yP, RN, g4 int64
	var RO, g5, RP, nt, RQ, nu, RR, RS, nv, anZ, RT, yQ, yR, RU, RV, RW int64
	var RX, RY, RZ, R0, an0, R1, R2, nw, an1, R3, R4, an2, R5, R6, R7, an3 int64
	var R8, R9, Sa, an4, an5, Sb, Sc, an6, Sd, Se, an7, an8, ez, yS, eA, kp int64
	var kq, aZ, g6, a0, g7, sb, a1, yT, sc, nx, ny, yU, Sf, g8, Sg, g9 int64
	var Sh, nz, Si, nA, Sj, Sk, nB, an9, Sl, yV, yW, Sm, Sn, So, Sp, Sq int64
	var Sr, Ss, aoa, St, Su, nC, aob, Sv, Sw, aoc, Sx, Sy, Sz, aod, SA, SB int64
	var SC, aoe, aof, SD, SE, aog, SF, SG, aoh, aoi, eB, yX, eC, kr, ks, a2 int64
	var ha, a3, hb, sd, a4, yY, se, nD, nE, yZ, SH, hc, SI, hd, SJ, nF int64
	var SK, nG, SL, SM, nH, aoj, SN, y0, y1, SO, SP, SQ, SR, SS, ST, SU int64
	var aok, SV, SW, nI, aol, SX, SY, aom, SZ, S0, S1, aon, S2, S3, S4, aoo int64
	var aop, S5, S6, aoq, S7, S8, aor, aos, eD, y2, eE, kt, ku, a5, he, a6 int64
	var hf, sf, a7, y3, sg, nJ, nK, y4, S9, hg, Ta, hh, Tb, nL, Tc, nM int64
	var Td, Te, nN, aot, Tf, y5, y6, Tg, Th, Ti, Tj, Tk, Tl, Tm, aou, Tn int64
	var To, nO, aov, Tp, Tq, aow, Tr, Ts, Tt, aox, Tu, Tv, Tw, aoy, aoz, Tx int64
	var Ty, aoA, Tz, TA, aoB, aoC, eF, y7, eG, kv, kw, a8, hi, a9, hj, sh int64
	var ba, y8, si, nP, nQ, y9, TB, hk, TC, hl, TD, nR, TE, nS, TF, TG int64
	var nT, aoD, TH, za, zb, TI, TJ, TK, TL, TM, TN, TO, aoE, TP, TQ, nU int64
	var aoF, TR, TS, aoG, TT, TU, TV, aoH, TW, TX, TY, aoI, aoJ, TZ, T0, aoK int64
	var T1, T2, aoL, aoM, eH, zc, eI, kx, ky, bb, hm, bc, hn, sj, bd, zd int64
	var sk, nV, nW, ze, T3, ho, T4, hp, T5, nX, T6, nY, T7, T8, nZ, aoN int64
	var T9, zf, zg, Ua, Ub, Uc, Ud, Ue, Uf, Ug, aoO, Uh, Ui, n0, aoP, Uj int64
	var Uk, aoQ, Ul, Um, Un, aoR, Uo, Up, Uq, aoS, aoT, Ur, Us, aoU, Ut, Uu int64
	var aoV, aoW, eJ, zh, eK, kz, kA, be, hq, bf, hr, sl, bg, zi, sm, n1 int64
	var n2, zj, Uv, hs, Uw, ht, Ux, n3, Uy, n4, Uz, UA, n5, aoX, UB, zk int64
	var zl, UC, UD, UE, UF, UG, UH, UI, aoY, UJ, UK, n6, aoZ, UL, UM, ao0 int64
	var UN, UO, UP, ao1, UQ, UR, US, ao2, ao3, UT, UU, ao4, UV, UW, ao5, ao6 int64
	var eL, zm, eM, kB, kC, bh, hu, bi, hv, sn, bj, zn, so, n7, n8, zo int64
	var UX, hw, UY, hx, UZ, n9, U0, oa, U1, U2, ob, ao7, U3, zp, zq, U4 int64
	var U5, U6, U7, U8, U9, Va, ao8, Vb, Vc, oc, ao9, Vd, Ve, apa, Vf, Vg int64
	var Vh, apb, Vi, Vj, Vk, apc, apd, Vl, Vm, ape, Vn, Vo, apf, apg, eN, zr int64
	var eO, kD, kE, bk, hy, bl, hz, sp, bm, zs, sq, od, oe, zt, Vp, hA int64
	var Vq, hB, Vr, of, Vs, og, Vt, Vu, oh, aph, Vv, zu, zv, Vw, Vx, Vy int64
	var Vz, VA, VB, VC, api, VD, VE, oi, apj, VF, VG, apk, VH, VI, VJ, apl int64
	var VK, VL, VM, apm, apn, VN, VO, apo, VP, VQ, app, apq, eP, zw, eQ, kF int64
	var kG, bn, hC, bo, hD, sr, bp, zx, ss, oj, ok, zy, VR, hE, VS, hF int64
	var VT, ol, VU, om, VV, VW, on, apr, VX, zz, zA, VY, VZ, V0, V1, V2 int64
	var V3, V4, aps, V5, V6, oo, apt, V7, V8, apu, V9, Wa, Wb, apv, Wc, Wd int64
	var We, apw, apx, Wf, Wg, apy, Wh, Wi, apz, apA, eR, zB, eS, kH, kI, bq int64
	var hG, br, hH, st, bs, zC, su, op, oq, zD, Wj, hI, Wk, hJ, Wl, or int64
	var Wm, os, Wn, Wo, ot, apB, Wp, zE, zF, Wq, Wr, Ws, Wt, Wu, Wv, Ww int64
	var apC, Wx, Wy, ou, apD, Wz, WA, apE, WB, WC, WD, apF, WE, WF, WG, apG int64
	var apH, WH, WI, apI, WJ, WK, apJ, apK, eT, zG, eU, kJ, kK, bt, hK, bu int64
	var hL, sv, bv, zH, sw, ov, ow, zI, WL, hM, WM, hN, WN, ox, WO, oy int64
	var WP, WQ, oz, apL, WR, zJ, zK, WS, WT, WU, WV, WW, WX, WY, apM, WZ int64
	var W0, oA, apN, W1, W2, apO, W3, W4, W5, apP, W6, W7, W8, apQ, apR, W9 int64
	var Xa, apS, Xb, Xc, apT, apU, eV, zL, eW, kL, kM, bw, hO, bx, hP, sx int64
	var by, zM, sy, oB, oC, zN, Xd, hQ, Xe, hR, Xf, oD, Xg, oE, Xh, Xi int64
	var oF, apV, Xj, zO, zP, Xk, Xl, Xm, Xn, Xo, Xp, Xq, apW, Xr, Xs, oG int64
	var apX, Xt, Xu, apY, Xv, Xw, Xx, apZ, Xy, Xz, XA, ap0, ap1, XB, XC, ap2 int64
	var XD, XE, ap3, ap4, eX, zQ, eY, kN, kO, bz, hS, bA, hT, sz, bB, zR int64
	var sA, oH, oI, zS, XF, hU, XG, hV, XH, oJ, XI, oK, XJ, XK, oL, ap5 int64
	var XL, zT, zU, XM, XN, XO, XP, XQ, XR, XS, ap6, XT, XU, oM, ap7, XV int64
	var XW, ap8, XX, XY, XZ, ap9, X0, X1, X2, aqa, aqb, X3, X4, aqc, X5, X6 int64
	var aqd, aqe, eZ, zV, e0, kP, kQ, bC, hW, bD, hX, sB, bE, zW, sC, oN int64
	var oO, zX, X7, hY, X8, hZ, X9, oP, Ya, oQ, Yb, Yc, oR, aqf, Yd, zY int64
	var zZ, Ye, Yf, Yg, Yh, Yi, Yj, Yk, aqg, Yl, Ym, oS, aqh, Yn, Yo, aqi int64
	var Yp, Yq, Yr, aqj, Ys, Yt, Yu, aqk, aql, Yv, Yw, aqm, Yx, Yy, aqn, aqo int64
	var e1, z0, e2, kR, kS, bF, h0, bG, h1, sD, bH, z1, sE, oT, oU, z2 int64
	var Yz, h2, YA, h3, YB, oV, YC, oW, YD, YE, oX, aqp, YF, z3, z4, YG int64
	var YH, YI, YJ, YK, YL, YM, aqq, YN, YO, oY, aqr, YP, YQ, aqs, YR, YS int64
	var YT, aqt, YU, YV, YW, aqu, aqv, YX, YY, aqw, YZ, Y0, aqx, aqy, e3, z5 int64
	var e4, kT, kU, bI, h4, bJ, h5, sF, bK, z6, sG, oZ, o0, z7, Y1, h6 int64
	var Y2, h7, Y3, o1, Y4, o2, Y5, Y6, o3, aqz, Y7, z8, z9, Y8, Y9, Za int64
	var Zb, Zc, Zd, Ze, aqA, Zf, Zg, o4, aqB, Zh, Zi, aqC, Zj, Zk, Zl, aqD int64
	var Zm, Zn, Zo, aqE, aqF, Zp, Zq, aqG, Zr, Zs, aqH, aqI, e5, Aa, e6, kV int64
	var kW, bL, h8, bM, h9, sH, bN, Ab, sI, o5, o6, Ac, Zt, ia, Zu, ib int64
	var Zv, o7, Zw, o8, Zx, Zy, o9, aqJ, Zz, Ad, Ae, ZA, ZB, ZC, ZD, ZE int64
	var ZF, ZG, aqK, ZH, ZI, pa, aqL, ZJ, ZK, aqM, ZL, ZM, ZN, aqN, ZO, ZP int64
	var ZQ, aqO, aqP, ZR, ZS, aqQ, ZT, ZU, aqR, aqS, e7, Af, e8, kX, kY, bO int64
	var ic, bP, id, sJ, bQ, Ag, sK, pb, pc, Ah, ZV, ie, ZW, ig, ZX, pd int64
	var ZY, pe, ZZ, Z0, pf, aqT, Z1, Ai, Aj, Z2, Z3, Z4, Z5, Z6, Z7, Z8 int64
	var aqU, Z9, aaa, pg, aqV, aab, aac, aqW, aad, aae, aaf, aqX, aag, aah, aai, aqY int64
	var aqZ, aaj, aak, aq0, aal, aam, aq1, aq2, e9, Ak, fa, kZ, k0, bR, ih, bS int64
	var ii, sL, bT, Al, sM, ph, pi, Am, aan, ij, aao, ik, aap, pj, aaq, pk int64
	var aar, aas, pl, aq3, aat, An, Ao, aau, aav, aaw, aax, aay, aaz, aaA, aq4, aaB int64
	var aaC, pm, aq5, aaD, aaE, aq6, aaF, aaG, aaH, aq7, aaI, aaJ, aaK, aq8, aq9, aaL int64
	var aaM, ara, aaN, aaO, arb, arc, fb, Ap, fc, k1, k2, bU, il, bV, im, sN int64
	var bW, Aq, sO, pn, po, Ar, aaP, in, aaQ, io, aaR, pp, aaS, pq, aaT, aaU int64
	var pr, ard, aaV, As, At, aaW, aaX, aaY, aaZ, aa0, aa1, aa2, are, aa3, aa4, ps int64
	var arf, aa5, aa6, arg, aa7, aa8, aa9, arh, aba, abb, abc, ari, arj, abd, abe, ark int64
	var abf, abg, arl, arm, fd, Au, fe, k3, k4, bX, ip, bY, iq, sP, bZ, Av int64
	var sQ, pt, pu, Aw, abh, ir, abi, is, abj, pv, abk, pw, abl, abm, px, arn int64
	var abn, Ax, Ay, abo, abp, abq, abr, abs, abt, abu, aro, abv, abw, py, arp, abx int64
	var aby, arq, abz, abA, abB, arr, abC, abD, abE, ars, art, abF, abG, aru, abH, abI int64
	var arv, arw, ff, Az, fg, k5, k6, b0, it, b1, iu, sR, b2, AA, sS, pz int64
	var pA, AB, abJ, iv, abK, iw, abL, pB, abM, pC, abN, abO, pD, arx, abP, AC int64
	var AD, abQ, abR, abS, abT, abU, abV, abW, ary, abX, abY, pE, arz, abZ, ab0, arA int64
	var ab1, ab2, ab3, arB, ab4, ab5, ab6, arC, arD, ab7, ab8, arE, ab9, aca, arF, arG int64
	var fh, AE, fi, k7, k8, b3, ix, b4, iy, sT, b5, AF, sU, pF, pG, AG int64
	var acb, iz, acc, iA, acd, pH, ace, pI, acf, acg, pJ, arH, ach, AH, AI, aci int64
	var acj, ack, acl, acm, acn, aco, arI, acp, acq, pK, arJ, acr, acs, arK, act, acu int64
	var acv, arL, acw, acx, acy, arM, arN, acz, acA, arO, acB, acC, arP, arQ, fj, AJ int64
	var fk, k9, la, b6, iB, b7, iC, sV, b8, AK, sW, pL, pM, AL, acD, iD int64
	var acE, iE, acF, pN, acG, pO, acH, acI, pP, arR, acJ, AM, AN, acK, acL, acM int64
	var acN, acO, acP, acQ, arS, acR, acS, pQ, arT, acT, acU, arU, acV, acW, acX, arV int64
	var acY, acZ, ac0, arW, arX, ac1, ac2, arY, ac3, ac4, arZ, ar0, fl, AO, fm, lb int64
	var lc, b9, iF, ca, iG, sX, cb, AP, sY, pR, pS, AQ, ac5, iH, ac6, iI int64
	var ac7, pT, ac8, pU, ac9, ada, pV, ar1, adb, AR, AS, adc, add, ade, adf, adg int64
	var adh, adi, ar2, adj, adk, pW, ar3, adl, adm, ar4, adn, ado, adp, ar5, adq, adr int64
	var ads, ar6, ar7, adt, adu, ar8, adv, adw, ar9, asa, fn, AT, fo, ld, le, cc int64
	var iJ, cd, iK, sZ, ce, AU, s0, pX, pY, AV, adx, iL, ady, iM, adz, pZ int64
	var adA, p0, adB, adC, p1, asb, adD, AW, AX, adE, adF, adG, adH, adI, adJ, adK int64
	var asc, adL, adM, p2, asd, adN, adO, ase, adP, adQ, adR, asf, adS, adT, adU, asg int64
	var ash, adV, adW, asi, adX, adY, asj, ask, fp, AY, fq, lf, lg, cf, iN, cg int64
	var iO, s1, ch, AZ, s2, p3, p4, A0, adZ, iP, ad0, iQ, ad1, p5, ad2, p6 int64
	var ad3, ad4, p7, asl, ad5, A1, A2, ad6, ad7, ad8, ad9, aea, aeb, aec, asm, aed int64
	var aee, p8, asn, aef, aeg, aso, aeh, aei, aej, asp, aek, ael, aem, asq, asr, aen int64
	var aeo, ass, aep, aeq, ast, asu, fr, A3, fs, lh, li, ci, iR, cj, iS, s3 int64
	var ck, A4, s4, p9, qa, A5, aer, iT, aes, iU, aet, qb, aeu, qc, aev, aew int64
	var qd, asv, aex, A6, A7, aey, aez, aeA, aeB, aeC, aeD, aeE, asw, aeF, aeG, qe int64
	var asx, aeH, aeI, asy, aeJ, aeK, aeL, asz, aeM, aeN, aeO, asA, asB, aeP, aeQ, asC int64
	var aeR, aeS, asD, asE, ft, A8, fu, lj, lk, cl, iV, cm, iW, s5, cn, A9 int64
	var s6, qf, qg, Ba, aeT, iX, aeU, iY, aeV, qh, aeW, qi, aeX, aeY, qj, asF int64
	var aeZ, Bb, Bc, ae0, ae1, ae2, ae3, ae4, ae5, ae6, asG, ae7, ae8, qk, asH, ae9 int64
	var afa, asI, afb, afc, afd, asJ, afe, aff, afg, asK, asL, afh, afi, asM, afj, afk int64
	var asN, asO, fv, Bd, fw, ll, lm, co, iZ, cp, i0, s7, cq, Be, s8, ql int64
	var qm, Bf, afl, i1, afm, i2, afn, qn, afo, qo, afp, afq, qp, asP, afr, Bg int64
	var Bh, afs, aft, afu, afv, afw, afx, afy, asQ, afz, afA, qq, asR, afB, afC, asS int64
	var afD, afE, afF, asT, afG, afH, afI, asU, asV, afJ, afK, asW, afL, afM, asX, asY int64
	var fx, Bi, fy, ln, lo, cr, i3, cs, i4, s9, ct, Bj, ta, qr, qs, Bk int64
	var afN, i5, afO, i6, afP, qt, afQ, qu, afR, afS, qv, asZ, afT, Bl, Bm, afU int64
	var afV, afW, afX, afY, afZ, af0, as0, af1, af2, qw, as1, af3, af4, as2, af5, af6 int64
	var af7, as3, af8, af9, aga, as4, as5, agb, agc, as6, agd, age, as7, as8, fz, Bn int64
	var fA, lp, lq, cu, i7, cv, i8, tb, cw, Bo, tc, qx, qy, Bp, agf, i9 int64
	var agg, ja, agh, qz, agi, qA, agj, agk, qB, as9, agl, Bq, Br, agm, agn, ago int64
	var agp, agq, agr, ags, ata, agt, agu, qC, atb, agv, agw, atc, agx, agy, agz, atd int64
	var agA, agB, agC, ate, atf, agD, agE, atg, agF, agG, ath, ati, fB, Bs, fC, lr int64
	var ls, cx, jb, cy, jc, td, cz, Bt, te, qD, qE, Bu, agH, jd, agI, je int64
	var agJ, qF, agK, qG, agL, agM, qH, atj, agN, Bv, Bw, agO, agP, agQ, agR, agS int64
	var agT, agU, atk, agV, agW, qI, atl, agX, agY, atm, agZ, ag0, ag1, atn, ag2, ag3 int64
	var ag4, ato, atp, ag5, ag6, atq, ag7, ag8, atr, ats, fD, Bx, fE, lt, lu, cA int64
	var jf, cB, jg, tf, cC, By, tg, qJ, qK, Bz, ag9, jh, aha, ji, ahb, qL int64
	var ahc, qM, ahd, ahe, qN, att, ahf, BA, BB, ahg, ahh, ahi, ahj, ahk, ahl, ahm int64
	var atu, ahn, aho, qO, atv, ahp, ahq, atw, ahr, ahs, aht, atx, ahu, ahv, ahw, aty int64
	var atz, ahx, ahy, atA, ahz, ahA, atB, atC, fF, BC, fG, lv, lw, cD, jj, cE int64
	var jk, th, cF, BD, ti, qP, qQ, BE, ahB, jl, ahC, jm, ahD, qR, ahE, qS int64
	var ahF, ahG, qT, atD, ahH, BF, BG, ahI, ahJ, ahK, ahL, ahM, ahN, ahO, atE, ahP int64
	var ahQ, qU, atF, ahR, ahS, atG, ahT, ahU, ahV, atH, ahW, ahX, ahY, atI, atJ, ahZ int64
	var ah0, atK, ah1, ah2, atL, atM, fH, BH, fI, lx, ly, cG, jn, cH, jo, tj int64
	var cI, BI, tk, qV, qW, BJ, ah3, jp, ah4, jq, ah5, qX, ah6, qY, ah7, ah8 int64
	var qZ, atN, ah9, BK, BL, aia, aib, aic, aid, aie, aif, aig, atO, aih, aii, q0 int64
	var atP, aij, aik, atQ, ail, aim, ain, atR, aio, aip, aiq, atS, atT, air, ais, atU int64
	var ait, aiu, atV, atW, fJ, BM, fK, lz, lA, cJ, jr, cK, js, tl, cL, BN int64
	var tm, q1, q2, BO, aiv, jt, aiw, ju, aix, q3, aiy, q4, aiz, aiA, q5, atX int64
	var aiB, BP, BQ, aiC, aiD, aiE, aiF, aiG, aiH, aiI, atY, aiJ, aiK, q6, atZ, aiL int64
	var aiM, at0, aiN, aiO, aiP, at1, aiQ, aiR, aiS, at2, at3, aiT, aiU, at4, aiV, aiW int64
	var at5, at6, fL, BR, fM, lB, lC, cM, jv, cN, jw, tn, cO, BS, to, q7 int64
	var q8, BT, aiX, jx, aiY, jy, aiZ, q9, ai0, ra, ai1, ai2, rb, at7, ai3, BU int64
	var BV, ai4, ai5, ai6, ai7, ai8, ai9, aja, at8, ajb, ajc, rc, at9, ajd, aje, aua int64
	var ajf, ajg, ajh, aub, aji, ajj, ajk, auc, aud, ajl, ajm, aue, ajn, ajo, auf, aug int64
	var fN, BW, fO, lD, lE, cP, jz, cQ, jA, tp, cR, BX, tq, rd, re, BY int64
	var ajp, jB, ajq, jC, ajr, rf, ajs, rg, ajt, aju, rh, auh, ajv, BZ, B0, ajw int64
	var ajx, ajy, ajz, ajA, ajB, ajC, aui, ajD, ajE, ri, auj, ajF, ajG, auk, ajH, ajI int64
	var ajJ, aul, ajK, ajL, ajM, aum, aun, ajN, ajO, auo, ajP, ajQ, aup, auq, fP, B1 int64
	var fQ, lF, lG, cS, jD, cT, jE, tr, cU, B2, ts, rj, rk, B3, ajR, jF int64
	var ajS, jG, ajT, rl, ajU, rm, ajV, ajW, rn, aur, ajX, B4, B5, ajY, ajZ, aj0 int64
	var aj1, aj2, aj3, aj4, aus, aj5, aj6, ro, aut, aj7, aj8, auu, aj9, aka, akb, auv int64
	var akc, akd, ake, auw, aux, akf, akg, auy, akh, aki, auz, auA, fR, B6, fS, lH int64
	var lI, cV, jH, cW, jI, tt, cX, B7, tu, rp, rq, B8, akj, jJ, akk, jK int64
	var akl, rr, akm, rs, akn, ako, rt, auB, akp, B9, Ca, akq, akr, aks, akt, aku int64
	var akv, akw, auC, akx, aky, ru, auD, akz, akA, auE, akB, akC, akD, auF, akE, akF int64
	var akG, auG, auH, akH, akI, auI, akJ, akK, auJ, auK, fT, Cb, fU, lJ, lK, cY int64
	var jL, cZ, jM, tv, c0, Cc, tw, rv, rw, Cd, akL, jN, akM, jO, akN, rx int64
	var akO, ry, akP, akQ, rz, auL, akR, Ce, Cf, akS, akT, akU, akV, akW, akX, akY int64
	var auM, akZ, ak0, rA, auN, ak1, ak2, auO, ak3, ak4, ak5, auP, ak6, ak7, ak8, auQ int64
	var auR, ak9, ala, auS, alb, alc, auT, auU int64
	ald = m.G0
	b = ald - 192
	m.G0 = b
	T = b + 144
	Cg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c1 = 1
	dZ = base.I64_extend_i32_s(Cg << (uint(c1) % 32))
	xq = base.I64_extend_i32_s(Cg)
	Ch = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d0 = base.I64_extend_i32_s(Ch)
	Ci = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	jP = base.I64_extend_i32_s(Ci << (uint(c1) % 32))
	tx = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	jQ = base.I64_extend_i32_s(tx << (uint(c1) % 32))
	Cj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = base.I64_extend_i32_s(Cj << (uint(c1) % 32))
	ty = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	fV = base.I64_extend_i32_s(ty)
	Ck = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = base.I64_extend_i32_s(Ck << (uint(c1) % 32))
	Cl = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Cm = 19
	fW = base.I64_extend_i32_s(Cl * Cm)
	rB = base.I64_extend_i32_s(Cl)
	Cn = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	tz = 38
	Z = base.I64_extend_i32_s(Cn * tz)
	tA = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	xr = base.I64_extend_i32_s(tA << (uint(c1) % 32))
	rC = base.I64_extend_i32_s(tx)
	lL = base.I64_extend_i32_s(Ci)
	lM = base.I64_extend_i32_s(tA * tz)
	xs = base.I64_extend_i32_s(tA)
	J7 = X*dZ + lL*lL + Y*d0 + lM*xs + fW*base.I64_extend_i32_s(ty<<(uint(c1)%32)) + Z*jQ
	fX = 33554432
	J8 = J7 + fX
	fY = 26
	J9 = X*d0 + jP*xq + rC*Y + fW*xr + Z*fV + J8>>(uint(fY)%64)
	lN = 16777216
	Ka = J9 + lN
	lO = 25
	Kb = dZ*xq + d0*jP + jQ*X + fV*Y + fW*rB + Z*xr + Ka>>(uint(lO)%64)
	Kc = Kb + fX
	lP = 4227858432
	ale = Kb - Kc&lP
	*(*uint32)(unsafe.Add(a, uint32(T)+24)) = uint32(ale)
	Kd = base.I64_extend_i32_s(Cj)
	xt = base.I64_extend_i32_s(ty * Cm)
	xu = base.I64_extend_i32_s(Ch << (uint(c1) % 32))
	Ke = base.I64_extend_i32_s(Ck)
	Kf = base.I64_extend_i32_s(tx*tz)*rC + Ke*Ke + xt*xu + dZ*lM + fW*jP + X*Z
	Kg = Kf + fX
	Kh = jQ*xt + Y*Kd + d0*lM + fW*dZ + Z*lL + Kg>>(uint(fY)%64)
	Ki = Kh + lN
	Kj = Y*lL + X*Kd + xt*fV + jQ*lM + fW*xu + Z*dZ + Ki>>(uint(lO)%64)
	Kk = Kj + fX
	alf = Kj - Kk&lP
	*(*uint32)(unsafe.Add(a, uint32(T)+8)) = uint32(alf)
	Kl = jP*rC + d0*dZ + X*fV + Y*xs + Z*rB + Kc>>(uint(fY)%64)
	Km = Kl + lN
	lQ = 4261412864
	alg = Kl - Km&lQ
	*(*uint32)(unsafe.Add(a, uint32(T)+28)) = uint32(alg)
	Kn = Y*xq + X*lL + fV*lM + fW*jQ + Z*d0 + Kk>>(uint(fY)%64)
	Ko = Kn + lN
	alh = Kn - Ko&lQ
	*(*uint32)(unsafe.Add(a, uint32(T)+12)) = uint32(alh)
	Kp = base.I64_extend_i32_s(Cn)
	Kq = fV*jP + d0*d0 + dZ*jQ + X*xr + Y*rB + Z*Kp + Km>>(uint(lO)%64)
	Kr = Kq + fX
	ali = Kq - Kr&lP
	*(*uint32)(unsafe.Add(a, uint32(T)+32)) = uint32(ali)
	Ks = -67108864
	Kt = J7 - J8&Ks + Ko>>(uint(lO)%64)
	Ku = Kt + fX
	alj = J9 - Ka&lQ + int64(uint64(Ku)>>(uint(fY)%64))
	*(*uint32)(unsafe.Add(a, uint32(T)+20)) = uint32(alj)
	alk = Kt - Ku&lP
	*(*uint32)(unsafe.Add(a, uint32(T)+16)) = uint32(alk)
	Kv = dZ*fV + rC*xu + jP*xs + X*rB + Y*Kp + Kr>>(uint(fY)%64)
	Kw = Kv + lN
	all = Kv - Kw&lQ
	*(*uint32)(unsafe.Add(a, uint32(T)+36)) = uint32(all)
	Kx = Kf - Kg&Ks + Kw>>(uint(lO)%64)*19
	Ky = Kx + fX
	alm = Kh - Ki&lQ + int64(uint64(Ky)>>(uint(fY)%64))
	*(*uint32)(unsafe.Add(a, uint32(T)+4)) = uint32(alm)
	aln = Kx - Ky&lP
	*(*uint32)(unsafe.Add(a, uint32(T))) = uint32(aln)
	U = b + 96
	V = b + 144
	Co = *(*int32)(unsafe.Add(a, uint32(V)+12))
	c2 = 1
	d1 = base.I64_extend_i32_s(Co << (uint(c2) % 32))
	xv = base.I64_extend_i32_s(Co)
	Cp = *(*int32)(unsafe.Add(a, uint32(V)+16))
	d2 = base.I64_extend_i32_s(Cp)
	Cq = *(*int32)(unsafe.Add(a, uint32(V)+8))
	jR = base.I64_extend_i32_s(Cq << (uint(c2) % 32))
	tB = *(*int32)(unsafe.Add(a, uint32(V)+20))
	jS = base.I64_extend_i32_s(tB << (uint(c2) % 32))
	Cr = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aa = base.I64_extend_i32_s(Cr << (uint(c2) % 32))
	tC = *(*int32)(unsafe.Add(a, uint32(V)+24))
	fZ = base.I64_extend_i32_s(tC)
	Cs = *(*int32)(unsafe.Add(a, uint32(V)))
	ab = base.I64_extend_i32_s(Cs << (uint(c2) % 32))
	Ct = *(*int32)(unsafe.Add(a, uint32(V)+32))
	Cu = 19
	f0 = base.I64_extend_i32_s(Ct * Cu)
	rD = base.I64_extend_i32_s(Ct)
	Cv = *(*int32)(unsafe.Add(a, uint32(V)+36))
	tD = 38
	ac = base.I64_extend_i32_s(Cv * tD)
	tE = *(*int32)(unsafe.Add(a, uint32(V)+28))
	xw = base.I64_extend_i32_s(tE << (uint(c2) % 32))
	rE = base.I64_extend_i32_s(tB)
	lR = base.I64_extend_i32_s(Cq)
	lS = base.I64_extend_i32_s(tE * tD)
	xx = base.I64_extend_i32_s(tE)
	Kz = aa*d1 + lR*lR + ab*d2 + lS*xx + f0*base.I64_extend_i32_s(tC<<(uint(c2)%32)) + ac*jS
	f1 = 33554432
	KA = Kz + f1
	f2 = 26
	KB = aa*d2 + jR*xv + rE*ab + f0*xw + ac*fZ + KA>>(uint(f2)%64)
	lT = 16777216
	KC = KB + lT
	lU = 25
	KD = d1*xv + d2*jR + jS*aa + fZ*ab + f0*rD + ac*xw + KC>>(uint(lU)%64)
	KE = KD + f1
	lV = 4227858432
	alo = KD - KE&lV
	*(*uint32)(unsafe.Add(a, uint32(U)+24)) = uint32(alo)
	KF = base.I64_extend_i32_s(Cr)
	xy = base.I64_extend_i32_s(tC * Cu)
	xz = base.I64_extend_i32_s(Cp << (uint(c2) % 32))
	KG = base.I64_extend_i32_s(Cs)
	KH = base.I64_extend_i32_s(tB*tD)*rE + KG*KG + xy*xz + d1*lS + f0*jR + aa*ac
	KI = KH + f1
	KJ = jS*xy + ab*KF + d2*lS + f0*d1 + ac*lR + KI>>(uint(f2)%64)
	KK = KJ + lT
	KL = ab*lR + aa*KF + xy*fZ + jS*lS + f0*xz + ac*d1 + KK>>(uint(lU)%64)
	KM = KL + f1
	alp = KL - KM&lV
	*(*uint32)(unsafe.Add(a, uint32(U)+8)) = uint32(alp)
	KN = jR*rE + d2*d1 + aa*fZ + ab*xx + ac*rD + KE>>(uint(f2)%64)
	KO = KN + lT
	lW = 4261412864
	alq = KN - KO&lW
	*(*uint32)(unsafe.Add(a, uint32(U)+28)) = uint32(alq)
	KP = ab*xv + aa*lR + fZ*lS + f0*jS + ac*d2 + KM>>(uint(f2)%64)
	KQ = KP + lT
	alr = KP - KQ&lW
	*(*uint32)(unsafe.Add(a, uint32(U)+12)) = uint32(alr)
	KR = base.I64_extend_i32_s(Cv)
	KS = fZ*jR + d2*d2 + d1*jS + aa*xw + ab*rD + ac*KR + KO>>(uint(lU)%64)
	KT = KS + f1
	als = KS - KT&lV
	*(*uint32)(unsafe.Add(a, uint32(U)+32)) = uint32(als)
	KU = -67108864
	KV = Kz - KA&KU + KQ>>(uint(lU)%64)
	KW = KV + f1
	alt = KB - KC&lW + int64(uint64(KW)>>(uint(f2)%64))
	*(*uint32)(unsafe.Add(a, uint32(U)+20)) = uint32(alt)
	alu = KV - KW&lV
	*(*uint32)(unsafe.Add(a, uint32(U)+16)) = uint32(alu)
	KX = d1*fZ + rE*xz + jR*xx + aa*rD + ab*KR + KT>>(uint(f2)%64)
	KY = KX + lT
	alv = KX - KY&lW
	*(*uint32)(unsafe.Add(a, uint32(U)+36)) = uint32(alv)
	KZ = KH - KI&KU + KY>>(uint(lU)%64)*19
	K0 = KZ + f1
	alw = KJ - KK&lW + int64(uint64(K0)>>(uint(f2)%64))
	*(*uint32)(unsafe.Add(a, uint32(U)+4)) = uint32(alw)
	alx = KZ - K0&lV
	*(*uint32)(unsafe.Add(a, uint32(U))) = uint32(alx)
	f = b + 96
	Cw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c3 = 1
	d3 = base.I64_extend_i32_s(Cw << (uint(c3) % 32))
	xA = base.I64_extend_i32_s(Cw)
	Cx = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d4 = base.I64_extend_i32_s(Cx)
	Cy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	jT = base.I64_extend_i32_s(Cy << (uint(c3) % 32))
	tF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	jU = base.I64_extend_i32_s(tF << (uint(c3) % 32))
	Cz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = base.I64_extend_i32_s(Cz << (uint(c3) % 32))
	tG = *(*int32)(unsafe.Add(a, uint32(f)+24))
	f3 = base.I64_extend_i32_s(tG)
	CA = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = base.I64_extend_i32_s(CA << (uint(c3) % 32))
	CB = *(*int32)(unsafe.Add(a, uint32(f)+32))
	CC = 19
	f4 = base.I64_extend_i32_s(CB * CC)
	rF = base.I64_extend_i32_s(CB)
	CD = *(*int32)(unsafe.Add(a, uint32(f)+36))
	tH = 38
	af = base.I64_extend_i32_s(CD * tH)
	tI = *(*int32)(unsafe.Add(a, uint32(f)+28))
	xB = base.I64_extend_i32_s(tI << (uint(c3) % 32))
	rG = base.I64_extend_i32_s(tF)
	lX = base.I64_extend_i32_s(Cy)
	lY = base.I64_extend_i32_s(tI * tH)
	xC = base.I64_extend_i32_s(tI)
	K1 = ad*d3 + lX*lX + ae*d4 + lY*xC + f4*base.I64_extend_i32_s(tG<<(uint(c3)%32)) + af*jU
	f5 = 33554432
	K2 = K1 + f5
	f6 = 26
	K3 = ad*d4 + jT*xA + rG*ae + f4*xB + af*f3 + K2>>(uint(f6)%64)
	lZ = 16777216
	K4 = K3 + lZ
	l2 = 25
	K5 = d3*xA + d4*jT + jU*ad + f3*ae + f4*rF + af*xB + K4>>(uint(l2)%64)
	K6 = K5 + f5
	l3 = 4227858432
	aly = K5 - K6&l3
	*(*uint32)(unsafe.Add(a, uint32(f)+24)) = uint32(aly)
	K7 = base.I64_extend_i32_s(Cz)
	xD = base.I64_extend_i32_s(tG * CC)
	xE = base.I64_extend_i32_s(Cx << (uint(c3) % 32))
	K8 = base.I64_extend_i32_s(CA)
	K9 = base.I64_extend_i32_s(tF*tH)*rG + K8*K8 + xD*xE + d3*lY + f4*jT + ad*af
	La = K9 + f5
	Lb = jU*xD + ae*K7 + d4*lY + f4*d3 + af*lX + La>>(uint(f6)%64)
	Lc = Lb + lZ
	Ld = ae*lX + ad*K7 + xD*f3 + jU*lY + f4*xE + af*d3 + Lc>>(uint(l2)%64)
	Le = Ld + f5
	alz = Ld - Le&l3
	*(*uint32)(unsafe.Add(a, uint32(f)+8)) = uint32(alz)
	Lf = jT*rG + d4*d3 + ad*f3 + ae*xC + af*rF + K6>>(uint(f6)%64)
	Lg = Lf + lZ
	l4 = 4261412864
	alA = Lf - Lg&l4
	*(*uint32)(unsafe.Add(a, uint32(f)+28)) = uint32(alA)
	Lh = ae*xA + ad*lX + f3*lY + f4*jU + af*d4 + Le>>(uint(f6)%64)
	Li = Lh + lZ
	alB = Lh - Li&l4
	*(*uint32)(unsafe.Add(a, uint32(f)+12)) = uint32(alB)
	Lj = base.I64_extend_i32_s(CD)
	Lk = f3*jT + d4*d4 + d3*jU + ad*xB + ae*rF + af*Lj + Lg>>(uint(l2)%64)
	Ll = Lk + f5
	alC = Lk - Ll&l3
	*(*uint32)(unsafe.Add(a, uint32(f)+32)) = uint32(alC)
	Lm = -67108864
	Ln = K1 - K2&Lm + Li>>(uint(l2)%64)
	Lo = Ln + f5
	alD = K3 - K4&l4 + int64(uint64(Lo)>>(uint(f6)%64))
	*(*uint32)(unsafe.Add(a, uint32(f)+20)) = uint32(alD)
	alE = Ln - Lo&l3
	*(*uint32)(unsafe.Add(a, uint32(f)+16)) = uint32(alE)
	Lp = d3*f3 + rG*xE + jT*xC + ad*rF + ae*Lj + Ll>>(uint(f6)%64)
	Lq = Lp + lZ
	alF = Lp - Lq&l4
	*(*uint32)(unsafe.Add(a, uint32(f)+36)) = uint32(alF)
	Lr = K9 - La&Lm + Lq>>(uint(l2)%64)*19
	Ls = Lr + f5
	alG = Lb - Lc&l4 + int64(uint64(Ls)>>(uint(f6)%64))
	*(*uint32)(unsafe.Add(a, uint32(f)+4)) = uint32(alG)
	alH = Lr - Ls&l3
	*(*uint32)(unsafe.Add(a, uint32(f))) = uint32(alH)
	tJ = b + 96
	Fn15331(m, tJ, l1, tJ)
	a = m.M
	J = b + 144
	Fn15331(m, J, J, tJ)
	a = m.M
	W = b + 48
	CE = *(*int32)(unsafe.Add(a, uint32(J)+12))
	c4 = 1
	d5 = base.I64_extend_i32_s(CE << (uint(c4) % 32))
	xF = base.I64_extend_i32_s(CE)
	CF = *(*int32)(unsafe.Add(a, uint32(J)+16))
	d6 = base.I64_extend_i32_s(CF)
	CG = *(*int32)(unsafe.Add(a, uint32(J)+8))
	jV = base.I64_extend_i32_s(CG << (uint(c4) % 32))
	tK = *(*int32)(unsafe.Add(a, uint32(J)+20))
	jW = base.I64_extend_i32_s(tK << (uint(c4) % 32))
	CH = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ag = base.I64_extend_i32_s(CH << (uint(c4) % 32))
	tL = *(*int32)(unsafe.Add(a, uint32(J)+24))
	f7 = base.I64_extend_i32_s(tL)
	CI = *(*int32)(unsafe.Add(a, uint32(J)))
	ah = base.I64_extend_i32_s(CI << (uint(c4) % 32))
	CJ = *(*int32)(unsafe.Add(a, uint32(J)+32))
	CK = 19
	f8 = base.I64_extend_i32_s(CJ * CK)
	rH = base.I64_extend_i32_s(CJ)
	CL = *(*int32)(unsafe.Add(a, uint32(J)+36))
	tM = 38
	ai = base.I64_extend_i32_s(CL * tM)
	tN = *(*int32)(unsafe.Add(a, uint32(J)+28))
	xG = base.I64_extend_i32_s(tN << (uint(c4) % 32))
	rI = base.I64_extend_i32_s(tK)
	l5 = base.I64_extend_i32_s(CG)
	l6 = base.I64_extend_i32_s(tN * tM)
	xH = base.I64_extend_i32_s(tN)
	Lt = ag*d5 + l5*l5 + ah*d6 + l6*xH + f8*base.I64_extend_i32_s(tL<<(uint(c4)%32)) + ai*jW
	f9 = 33554432
	Lu = Lt + f9
	ga = 26
	Lv = ag*d6 + jV*xF + rI*ah + f8*xG + ai*f7 + Lu>>(uint(ga)%64)
	l7 = 16777216
	Lw = Lv + l7
	l8 = 25
	Lx = d5*xF + d6*jV + jW*ag + f7*ah + f8*rH + ai*xG + Lw>>(uint(l8)%64)
	Ly = Lx + f9
	l9 = 4227858432
	alI = Lx - Ly&l9
	*(*uint32)(unsafe.Add(a, uint32(W)+24)) = uint32(alI)
	Lz = base.I64_extend_i32_s(CH)
	xI = base.I64_extend_i32_s(tL * CK)
	xJ = base.I64_extend_i32_s(CF << (uint(c4) % 32))
	LA = base.I64_extend_i32_s(CI)
	LB = base.I64_extend_i32_s(tK*tM)*rI + LA*LA + xI*xJ + d5*l6 + f8*jV + ag*ai
	LC = LB + f9
	LD = jW*xI + ah*Lz + d6*l6 + f8*d5 + ai*l5 + LC>>(uint(ga)%64)
	LE = LD + l7
	LF = ah*l5 + ag*Lz + xI*f7 + jW*l6 + f8*xJ + ai*d5 + LE>>(uint(l8)%64)
	LG = LF + f9
	alJ = LF - LG&l9
	*(*uint32)(unsafe.Add(a, uint32(W)+8)) = uint32(alJ)
	LH = jV*rI + d6*d5 + ag*f7 + ah*xH + ai*rH + Ly>>(uint(ga)%64)
	LI = LH + l7
	ma = 4261412864
	alK = LH - LI&ma
	*(*uint32)(unsafe.Add(a, uint32(W)+28)) = uint32(alK)
	LJ = ah*xF + ag*l5 + f7*l6 + f8*jW + ai*d6 + LG>>(uint(ga)%64)
	LK = LJ + l7
	alL = LJ - LK&ma
	*(*uint32)(unsafe.Add(a, uint32(W)+12)) = uint32(alL)
	LL = base.I64_extend_i32_s(CL)
	LM = f7*jV + d6*d6 + d5*jW + ag*xG + ah*rH + ai*LL + LI>>(uint(l8)%64)
	LN = LM + f9
	alM = LM - LN&l9
	*(*uint32)(unsafe.Add(a, uint32(W)+32)) = uint32(alM)
	LO = -67108864
	LP = Lt - Lu&LO + LK>>(uint(l8)%64)
	LQ = LP + f9
	alN = Lv - Lw&ma + int64(uint64(LQ)>>(uint(ga)%64))
	*(*uint32)(unsafe.Add(a, uint32(W)+20)) = uint32(alN)
	alO = LP - LQ&l9
	*(*uint32)(unsafe.Add(a, uint32(W)+16)) = uint32(alO)
	LR = d5*f7 + rI*xJ + jV*xH + ag*rH + ah*LL + LN>>(uint(ga)%64)
	LS = LR + l7
	alP = LR - LS&ma
	*(*uint32)(unsafe.Add(a, uint32(W)+36)) = uint32(alP)
	LT = LB - LC&LO + LS>>(uint(l8)%64)*19
	LU = LT + f9
	alQ = LD - LE&ma + int64(uint64(LU)>>(uint(ga)%64))
	*(*uint32)(unsafe.Add(a, uint32(W)+4)) = uint32(alQ)
	alR = LT - LU&l9
	*(*uint32)(unsafe.Add(a, uint32(W))) = uint32(alR)
	K = b + 96
	Q = b + 48
	Fn15331(m, K, K, Q)
	a = m.M
	CM = *(*int32)(unsafe.Add(a, uint32(K)+12))
	c5 = 1
	d7 = base.I64_extend_i32_s(CM << (uint(c5) % 32))
	xK = base.I64_extend_i32_s(CM)
	CN = *(*int32)(unsafe.Add(a, uint32(K)+16))
	d8 = base.I64_extend_i32_s(CN)
	CO = *(*int32)(unsafe.Add(a, uint32(K)+8))
	jX = base.I64_extend_i32_s(CO << (uint(c5) % 32))
	tO = *(*int32)(unsafe.Add(a, uint32(K)+20))
	jY = base.I64_extend_i32_s(tO << (uint(c5) % 32))
	CP = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aj = base.I64_extend_i32_s(CP << (uint(c5) % 32))
	tP = *(*int32)(unsafe.Add(a, uint32(K)+24))
	gb = base.I64_extend_i32_s(tP)
	CQ = *(*int32)(unsafe.Add(a, uint32(K)))
	ak = base.I64_extend_i32_s(CQ << (uint(c5) % 32))
	CR = *(*int32)(unsafe.Add(a, uint32(K)+32))
	CS = 19
	gc = base.I64_extend_i32_s(CR * CS)
	rJ = base.I64_extend_i32_s(CR)
	CT = *(*int32)(unsafe.Add(a, uint32(K)+36))
	tQ = 38
	al = base.I64_extend_i32_s(CT * tQ)
	tR = *(*int32)(unsafe.Add(a, uint32(K)+28))
	xL = base.I64_extend_i32_s(tR << (uint(c5) % 32))
	rK = base.I64_extend_i32_s(tO)
	mb = base.I64_extend_i32_s(CO)
	mc = base.I64_extend_i32_s(tR * tQ)
	xM = base.I64_extend_i32_s(tR)
	LV = aj*d7 + mb*mb + ak*d8 + mc*xM + gc*base.I64_extend_i32_s(tP<<(uint(c5)%32)) + al*jY
	gd = 33554432
	LW = LV + gd
	ge = 26
	LX = aj*d8 + jX*xK + rK*ak + gc*xL + al*gb + LW>>(uint(ge)%64)
	md = 16777216
	LY = LX + md
	me = 25
	LZ = d7*xK + d8*jX + jY*aj + gb*ak + gc*rJ + al*xL + LY>>(uint(me)%64)
	L0 = LZ + gd
	mf = 4227858432
	alS = LZ - L0&mf
	*(*uint32)(unsafe.Add(a, uint32(Q)+24)) = uint32(alS)
	L1 = base.I64_extend_i32_s(CP)
	xN = base.I64_extend_i32_s(tP * CS)
	xO = base.I64_extend_i32_s(CN << (uint(c5) % 32))
	L2 = base.I64_extend_i32_s(CQ)
	L3 = base.I64_extend_i32_s(tO*tQ)*rK + L2*L2 + xN*xO + d7*mc + gc*jX + aj*al
	L4 = L3 + gd
	L5 = jY*xN + ak*L1 + d8*mc + gc*d7 + al*mb + L4>>(uint(ge)%64)
	L6 = L5 + md
	L7 = ak*mb + aj*L1 + xN*gb + jY*mc + gc*xO + al*d7 + L6>>(uint(me)%64)
	L8 = L7 + gd
	alT = L7 - L8&mf
	*(*uint32)(unsafe.Add(a, uint32(Q)+8)) = uint32(alT)
	L9 = jX*rK + d8*d7 + aj*gb + ak*xM + al*rJ + L0>>(uint(ge)%64)
	Ma = L9 + md
	mg = 4261412864
	alU = L9 - Ma&mg
	*(*uint32)(unsafe.Add(a, uint32(Q)+28)) = uint32(alU)
	Mb = ak*xK + aj*mb + gb*mc + gc*jY + al*d8 + L8>>(uint(ge)%64)
	Mc = Mb + md
	alV = Mb - Mc&mg
	*(*uint32)(unsafe.Add(a, uint32(Q)+12)) = uint32(alV)
	Md = base.I64_extend_i32_s(CT)
	Me = gb*jX + d8*d8 + d7*jY + aj*xL + ak*rJ + al*Md + Ma>>(uint(me)%64)
	Mf = Me + gd
	alW = Me - Mf&mf
	*(*uint32)(unsafe.Add(a, uint32(Q)+32)) = uint32(alW)
	Mg = -67108864
	Mh = LV - LW&Mg + Mc>>(uint(me)%64)
	Mi = Mh + gd
	alX = LX - LY&mg + int64(uint64(Mi)>>(uint(ge)%64))
	*(*uint32)(unsafe.Add(a, uint32(Q)+20)) = uint32(alX)
	alY = Mh - Mi&mf
	*(*uint32)(unsafe.Add(a, uint32(Q)+16)) = uint32(alY)
	Mj = d7*gb + rK*xO + jX*xM + aj*rJ + ak*Md + Mf>>(uint(ge)%64)
	Mk = Mj + md
	alZ = Mj - Mk&mg
	*(*uint32)(unsafe.Add(a, uint32(Q)+36)) = uint32(alZ)
	Ml = L3 - L4&Mg + Mk>>(uint(me)%64)*19
	Mm = Ml + gd
	al0 = L5 - L6&mg + int64(uint64(Mm)>>(uint(ge)%64))
	*(*uint32)(unsafe.Add(a, uint32(Q)+4)) = uint32(al0)
	al1 = Ml - Mm&mf
	*(*uint32)(unsafe.Add(a, uint32(Q))) = uint32(al1)
	g = b + 48
	CU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c6 = 1
	d9 = base.I64_extend_i32_s(CU << (uint(c6) % 32))
	xP = base.I64_extend_i32_s(CU)
	CV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ea = base.I64_extend_i32_s(CV)
	CW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	jZ = base.I64_extend_i32_s(CW << (uint(c6) % 32))
	tS = *(*int32)(unsafe.Add(a, uint32(g)+20))
	j0 = base.I64_extend_i32_s(tS << (uint(c6) % 32))
	CX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	am = base.I64_extend_i32_s(CX << (uint(c6) % 32))
	tT = *(*int32)(unsafe.Add(a, uint32(g)+24))
	gf = base.I64_extend_i32_s(tT)
	CY = *(*int32)(unsafe.Add(a, uint32(g)))
	an = base.I64_extend_i32_s(CY << (uint(c6) % 32))
	CZ = *(*int32)(unsafe.Add(a, uint32(g)+32))
	C0 = 19
	gg = base.I64_extend_i32_s(CZ * C0)
	rL = base.I64_extend_i32_s(CZ)
	C1 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	tU = 38
	ao = base.I64_extend_i32_s(C1 * tU)
	tV = *(*int32)(unsafe.Add(a, uint32(g)+28))
	xQ = base.I64_extend_i32_s(tV << (uint(c6) % 32))
	rM = base.I64_extend_i32_s(tS)
	mh = base.I64_extend_i32_s(CW)
	mi = base.I64_extend_i32_s(tV * tU)
	xR = base.I64_extend_i32_s(tV)
	Mn = am*d9 + mh*mh + an*ea + mi*xR + gg*base.I64_extend_i32_s(tT<<(uint(c6)%32)) + ao*j0
	gh = 33554432
	Mo = Mn + gh
	gi = 26
	Mp = am*ea + jZ*xP + rM*an + gg*xQ + ao*gf + Mo>>(uint(gi)%64)
	mj = 16777216
	Mq = Mp + mj
	mk = 25
	Mr = d9*xP + ea*jZ + j0*am + gf*an + gg*rL + ao*xQ + Mq>>(uint(mk)%64)
	Ms = Mr + gh
	ml = 4227858432
	al2 = Mr - Ms&ml
	*(*uint32)(unsafe.Add(a, uint32(g)+24)) = uint32(al2)
	Mt = base.I64_extend_i32_s(CX)
	xS = base.I64_extend_i32_s(tT * C0)
	xT = base.I64_extend_i32_s(CV << (uint(c6) % 32))
	Mu = base.I64_extend_i32_s(CY)
	Mv = base.I64_extend_i32_s(tS*tU)*rM + Mu*Mu + xS*xT + d9*mi + gg*jZ + am*ao
	Mw = Mv + gh
	Mx = j0*xS + an*Mt + ea*mi + gg*d9 + ao*mh + Mw>>(uint(gi)%64)
	My = Mx + mj
	Mz = an*mh + am*Mt + xS*gf + j0*mi + gg*xT + ao*d9 + My>>(uint(mk)%64)
	MA = Mz + gh
	al3 = Mz - MA&ml
	*(*uint32)(unsafe.Add(a, uint32(g)+8)) = uint32(al3)
	MB = jZ*rM + ea*d9 + am*gf + an*xR + ao*rL + Ms>>(uint(gi)%64)
	MC = MB + mj
	mm = 4261412864
	al4 = MB - MC&mm
	*(*uint32)(unsafe.Add(a, uint32(g)+28)) = uint32(al4)
	MD = an*xP + am*mh + gf*mi + gg*j0 + ao*ea + MA>>(uint(gi)%64)
	ME = MD + mj
	al5 = MD - ME&mm
	*(*uint32)(unsafe.Add(a, uint32(g)+12)) = uint32(al5)
	MF = base.I64_extend_i32_s(C1)
	MG = gf*jZ + ea*ea + d9*j0 + am*xQ + an*rL + ao*MF + MC>>(uint(mk)%64)
	MH = MG + gh
	al6 = MG - MH&ml
	*(*uint32)(unsafe.Add(a, uint32(g)+32)) = uint32(al6)
	MI = -67108864
	MJ = Mn - Mo&MI + ME>>(uint(mk)%64)
	MK = MJ + gh
	al7 = Mp - Mq&mm + int64(uint64(MK)>>(uint(gi)%64))
	*(*uint32)(unsafe.Add(a, uint32(g)+20)) = uint32(al7)
	al8 = MJ - MK&ml
	*(*uint32)(unsafe.Add(a, uint32(g)+16)) = uint32(al8)
	ML = d9*gf + rM*xT + jZ*xR + am*rL + an*MF + MH>>(uint(gi)%64)
	MM = ML + mj
	al9 = ML - MM&mm
	*(*uint32)(unsafe.Add(a, uint32(g)+36)) = uint32(al9)
	MN = Mv - Mw&MI + MM>>(uint(mk)%64)*19
	MO = MN + gh
	ama = Mx - My&mm + int64(uint64(MO)>>(uint(gi)%64))
	*(*uint32)(unsafe.Add(a, uint32(g)+4)) = uint32(ama)
	amb = MN - MO&ml
	*(*uint32)(unsafe.Add(a, uint32(g))) = uint32(amb)
	h = b + 48
	C2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c7 = 1
	eb = base.I64_extend_i32_s(C2 << (uint(c7) % 32))
	xU = base.I64_extend_i32_s(C2)
	C3 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ec = base.I64_extend_i32_s(C3)
	C4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j1 = base.I64_extend_i32_s(C4 << (uint(c7) % 32))
	tW = *(*int32)(unsafe.Add(a, uint32(h)+20))
	j2 = base.I64_extend_i32_s(tW << (uint(c7) % 32))
	C5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ap = base.I64_extend_i32_s(C5 << (uint(c7) % 32))
	tX = *(*int32)(unsafe.Add(a, uint32(h)+24))
	gj = base.I64_extend_i32_s(tX)
	C6 = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = base.I64_extend_i32_s(C6 << (uint(c7) % 32))
	C7 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	C8 = 19
	gk = base.I64_extend_i32_s(C7 * C8)
	rN = base.I64_extend_i32_s(C7)
	C9 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	tY = 38
	ar = base.I64_extend_i32_s(C9 * tY)
	tZ = *(*int32)(unsafe.Add(a, uint32(h)+28))
	xV = base.I64_extend_i32_s(tZ << (uint(c7) % 32))
	rO = base.I64_extend_i32_s(tW)
	mn = base.I64_extend_i32_s(C4)
	mo = base.I64_extend_i32_s(tZ * tY)
	xW = base.I64_extend_i32_s(tZ)
	MP = ap*eb + mn*mn + aq*ec + mo*xW + gk*base.I64_extend_i32_s(tX<<(uint(c7)%32)) + ar*j2
	gl = 33554432
	MQ = MP + gl
	gm = 26
	MR = ap*ec + j1*xU + rO*aq + gk*xV + ar*gj + MQ>>(uint(gm)%64)
	mp = 16777216
	MS = MR + mp
	mq = 25
	MT = eb*xU + ec*j1 + j2*ap + gj*aq + gk*rN + ar*xV + MS>>(uint(mq)%64)
	MU = MT + gl
	mr = 4227858432
	amc = MT - MU&mr
	*(*uint32)(unsafe.Add(a, uint32(h)+24)) = uint32(amc)
	MV = base.I64_extend_i32_s(C5)
	xX = base.I64_extend_i32_s(tX * C8)
	xY = base.I64_extend_i32_s(C3 << (uint(c7) % 32))
	MW = base.I64_extend_i32_s(C6)
	MX = base.I64_extend_i32_s(tW*tY)*rO + MW*MW + xX*xY + eb*mo + gk*j1 + ap*ar
	MY = MX + gl
	MZ = j2*xX + aq*MV + ec*mo + gk*eb + ar*mn + MY>>(uint(gm)%64)
	M0 = MZ + mp
	M1 = aq*mn + ap*MV + xX*gj + j2*mo + gk*xY + ar*eb + M0>>(uint(mq)%64)
	M2 = M1 + gl
	amd = M1 - M2&mr
	*(*uint32)(unsafe.Add(a, uint32(h)+8)) = uint32(amd)
	M3 = j1*rO + ec*eb + ap*gj + aq*xW + ar*rN + MU>>(uint(gm)%64)
	M4 = M3 + mp
	ms = 4261412864
	ame = M3 - M4&ms
	*(*uint32)(unsafe.Add(a, uint32(h)+28)) = uint32(ame)
	M5 = aq*xU + ap*mn + gj*mo + gk*j2 + ar*ec + M2>>(uint(gm)%64)
	M6 = M5 + mp
	amf = M5 - M6&ms
	*(*uint32)(unsafe.Add(a, uint32(h)+12)) = uint32(amf)
	M7 = base.I64_extend_i32_s(C9)
	M8 = gj*j1 + ec*ec + eb*j2 + ap*xV + aq*rN + ar*M7 + M4>>(uint(mq)%64)
	M9 = M8 + gl
	amg = M8 - M9&mr
	*(*uint32)(unsafe.Add(a, uint32(h)+32)) = uint32(amg)
	Na = -67108864
	Nb = MP - MQ&Na + M6>>(uint(mq)%64)
	Nc = Nb + gl
	amh = MR - MS&ms + int64(uint64(Nc)>>(uint(gm)%64))
	*(*uint32)(unsafe.Add(a, uint32(h)+20)) = uint32(amh)
	ami = Nb - Nc&mr
	*(*uint32)(unsafe.Add(a, uint32(h)+16)) = uint32(ami)
	Nd = eb*gj + rO*xY + j1*xW + ap*rN + aq*M7 + M9>>(uint(gm)%64)
	Ne = Nd + mp
	amj = Nd - Ne&ms
	*(*uint32)(unsafe.Add(a, uint32(h)+36)) = uint32(amj)
	Nf = MX - MY&Na + Ne>>(uint(mq)%64)*19
	Ng = Nf + gl
	amk = MZ - M0&ms + int64(uint64(Ng)>>(uint(gm)%64))
	*(*uint32)(unsafe.Add(a, uint32(h)+4)) = uint32(amk)
	aml = Nf - Ng&mr
	*(*uint32)(unsafe.Add(a, uint32(h))) = uint32(aml)
	i = b + 48
	Da = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c8 = 1
	ed = base.I64_extend_i32_s(Da << (uint(c8) % 32))
	xZ = base.I64_extend_i32_s(Da)
	Db = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ee = base.I64_extend_i32_s(Db)
	Dc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j3 = base.I64_extend_i32_s(Dc << (uint(c8) % 32))
	t0 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	j4 = base.I64_extend_i32_s(t0 << (uint(c8) % 32))
	Dd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = base.I64_extend_i32_s(Dd << (uint(c8) % 32))
	t1 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	gn = base.I64_extend_i32_s(t1)
	De = *(*int32)(unsafe.Add(a, uint32(i)))
	at = base.I64_extend_i32_s(De << (uint(c8) % 32))
	Df = *(*int32)(unsafe.Add(a, uint32(i)+32))
	Dg = 19
	gp = base.I64_extend_i32_s(Df * Dg)
	rP = base.I64_extend_i32_s(Df)
	Dh = *(*int32)(unsafe.Add(a, uint32(i)+36))
	t2 = 38
	au = base.I64_extend_i32_s(Dh * t2)
	t3 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	x0 = base.I64_extend_i32_s(t3 << (uint(c8) % 32))
	rQ = base.I64_extend_i32_s(t0)
	mt = base.I64_extend_i32_s(Dc)
	mu = base.I64_extend_i32_s(t3 * t2)
	x1 = base.I64_extend_i32_s(t3)
	Nh = as*ed + mt*mt + at*ee + mu*x1 + gp*base.I64_extend_i32_s(t1<<(uint(c8)%32)) + au*j4
	gq = 33554432
	Ni = Nh + gq
	gr = 26
	Nj = as*ee + j3*xZ + rQ*at + gp*x0 + au*gn + Ni>>(uint(gr)%64)
	mv = 16777216
	Nk = Nj + mv
	mw = 25
	Nl = ed*xZ + ee*j3 + j4*as + gn*at + gp*rP + au*x0 + Nk>>(uint(mw)%64)
	Nm = Nl + gq
	mx = 4227858432
	amm = Nl - Nm&mx
	*(*uint32)(unsafe.Add(a, uint32(i)+24)) = uint32(amm)
	Nn = base.I64_extend_i32_s(Dd)
	x2 = base.I64_extend_i32_s(t1 * Dg)
	x3 = base.I64_extend_i32_s(Db << (uint(c8) % 32))
	No = base.I64_extend_i32_s(De)
	Np = base.I64_extend_i32_s(t0*t2)*rQ + No*No + x2*x3 + ed*mu + gp*j3 + as*au
	Nq = Np + gq
	Nr = j4*x2 + at*Nn + ee*mu + gp*ed + au*mt + Nq>>(uint(gr)%64)
	Ns = Nr + mv
	Nt = at*mt + as*Nn + x2*gn + j4*mu + gp*x3 + au*ed + Ns>>(uint(mw)%64)
	Nu = Nt + gq
	amn = Nt - Nu&mx
	*(*uint32)(unsafe.Add(a, uint32(i)+8)) = uint32(amn)
	Nv = j3*rQ + ee*ed + as*gn + at*x1 + au*rP + Nm>>(uint(gr)%64)
	Nw = Nv + mv
	my = 4261412864
	amo = Nv - Nw&my
	*(*uint32)(unsafe.Add(a, uint32(i)+28)) = uint32(amo)
	Nx = at*xZ + as*mt + gn*mu + gp*j4 + au*ee + Nu>>(uint(gr)%64)
	Ny = Nx + mv
	amp = Nx - Ny&my
	*(*uint32)(unsafe.Add(a, uint32(i)+12)) = uint32(amp)
	Nz = base.I64_extend_i32_s(Dh)
	NA = gn*j3 + ee*ee + ed*j4 + as*x0 + at*rP + au*Nz + Nw>>(uint(mw)%64)
	NB = NA + gq
	amq = NA - NB&mx
	*(*uint32)(unsafe.Add(a, uint32(i)+32)) = uint32(amq)
	NC = -67108864
	ND = Nh - Ni&NC + Ny>>(uint(mw)%64)
	NE = ND + gq
	amr = Nj - Nk&my + int64(uint64(NE)>>(uint(gr)%64))
	*(*uint32)(unsafe.Add(a, uint32(i)+20)) = uint32(amr)
	ams = ND - NE&mx
	*(*uint32)(unsafe.Add(a, uint32(i)+16)) = uint32(ams)
	NF = ed*gn + rQ*x3 + j3*x1 + as*rP + at*Nz + NB>>(uint(gr)%64)
	NG = NF + mv
	amt = NF - NG&my
	*(*uint32)(unsafe.Add(a, uint32(i)+36)) = uint32(amt)
	NH = Np - Nq&NC + NG>>(uint(mw)%64)*19
	NI = NH + gq
	amu = Nr - Ns&my + int64(uint64(NI)>>(uint(gr)%64))
	*(*uint32)(unsafe.Add(a, uint32(i)+4)) = uint32(amu)
	amv = NH - NI&mx
	*(*uint32)(unsafe.Add(a, uint32(i))) = uint32(amv)
	j = b + 48
	Di = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c9 = 1
	ef = base.I64_extend_i32_s(Di << (uint(c9) % 32))
	x4 = base.I64_extend_i32_s(Di)
	Dj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	eg = base.I64_extend_i32_s(Dj)
	Dk = *(*int32)(unsafe.Add(a, uint32(j)+8))
	j5 = base.I64_extend_i32_s(Dk << (uint(c9) % 32))
	t4 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	j6 = base.I64_extend_i32_s(t4 << (uint(c9) % 32))
	Dl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	av = base.I64_extend_i32_s(Dl << (uint(c9) % 32))
	t5 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	gs = base.I64_extend_i32_s(t5)
	Dm = *(*int32)(unsafe.Add(a, uint32(j)))
	aw = base.I64_extend_i32_s(Dm << (uint(c9) % 32))
	Dn = *(*int32)(unsafe.Add(a, uint32(j)+32))
	Do = 19
	gt = base.I64_extend_i32_s(Dn * Do)
	rR = base.I64_extend_i32_s(Dn)
	Dp = *(*int32)(unsafe.Add(a, uint32(j)+36))
	t6 = 38
	ax = base.I64_extend_i32_s(Dp * t6)
	t7 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	x5 = base.I64_extend_i32_s(t7 << (uint(c9) % 32))
	rS = base.I64_extend_i32_s(t4)
	mz = base.I64_extend_i32_s(Dk)
	mA = base.I64_extend_i32_s(t7 * t6)
	x6 = base.I64_extend_i32_s(t7)
	NJ = av*ef + mz*mz + aw*eg + mA*x6 + gt*base.I64_extend_i32_s(t5<<(uint(c9)%32)) + ax*j6
	gu = 33554432
	NK = NJ + gu
	gv = 26
	NL = av*eg + j5*x4 + rS*aw + gt*x5 + ax*gs + NK>>(uint(gv)%64)
	mB = 16777216
	NM = NL + mB
	mC = 25
	NN = ef*x4 + eg*j5 + j6*av + gs*aw + gt*rR + ax*x5 + NM>>(uint(mC)%64)
	NO = NN + gu
	mD = 4227858432
	amw = NN - NO&mD
	*(*uint32)(unsafe.Add(a, uint32(j)+24)) = uint32(amw)
	NP = base.I64_extend_i32_s(Dl)
	x7 = base.I64_extend_i32_s(t5 * Do)
	x8 = base.I64_extend_i32_s(Dj << (uint(c9) % 32))
	NQ = base.I64_extend_i32_s(Dm)
	NR = base.I64_extend_i32_s(t4*t6)*rS + NQ*NQ + x7*x8 + ef*mA + gt*j5 + av*ax
	NS = NR + gu
	NT = j6*x7 + aw*NP + eg*mA + gt*ef + ax*mz + NS>>(uint(gv)%64)
	NU = NT + mB
	NV = aw*mz + av*NP + x7*gs + j6*mA + gt*x8 + ax*ef + NU>>(uint(mC)%64)
	NW = NV + gu
	amx = NV - NW&mD
	*(*uint32)(unsafe.Add(a, uint32(j)+8)) = uint32(amx)
	NX = j5*rS + eg*ef + av*gs + aw*x6 + ax*rR + NO>>(uint(gv)%64)
	NY = NX + mB
	mE = 4261412864
	amy = NX - NY&mE
	*(*uint32)(unsafe.Add(a, uint32(j)+28)) = uint32(amy)
	NZ = aw*x4 + av*mz + gs*mA + gt*j6 + ax*eg + NW>>(uint(gv)%64)
	N0 = NZ + mB
	amz = NZ - N0&mE
	*(*uint32)(unsafe.Add(a, uint32(j)+12)) = uint32(amz)
	N1 = base.I64_extend_i32_s(Dp)
	N2 = gs*j5 + eg*eg + ef*j6 + av*x5 + aw*rR + ax*N1 + NY>>(uint(mC)%64)
	N3 = N2 + gu
	amA = N2 - N3&mD
	*(*uint32)(unsafe.Add(a, uint32(j)+32)) = uint32(amA)
	N4 = -67108864
	N5 = NJ - NK&N4 + N0>>(uint(mC)%64)
	N6 = N5 + gu
	amB = NL - NM&mE + int64(uint64(N6)>>(uint(gv)%64))
	*(*uint32)(unsafe.Add(a, uint32(j)+20)) = uint32(amB)
	amC = N5 - N6&mD
	*(*uint32)(unsafe.Add(a, uint32(j)+16)) = uint32(amC)
	N7 = ef*gs + rS*x8 + j5*x6 + av*rR + aw*N1 + N3>>(uint(gv)%64)
	N8 = N7 + mB
	amD = N7 - N8&mE
	*(*uint32)(unsafe.Add(a, uint32(j)+36)) = uint32(amD)
	N9 = NR - NS&N4 + N8>>(uint(mC)%64)*19
	Oa = N9 + gu
	amE = NT - NU&mE + int64(uint64(Oa)>>(uint(gv)%64))
	*(*uint32)(unsafe.Add(a, uint32(j)+4)) = uint32(amE)
	amF = N9 - Oa&mD
	*(*uint32)(unsafe.Add(a, uint32(j))) = uint32(amF)
	L = b + 96
	R = b + 48
	Fn15331(m, L, R, L)
	a = m.M
	Dq = *(*int32)(unsafe.Add(a, uint32(L)+12))
	da = 1
	eh = base.I64_extend_i32_s(Dq << (uint(da) % 32))
	x9 = base.I64_extend_i32_s(Dq)
	Dr = *(*int32)(unsafe.Add(a, uint32(L)+16))
	ei = base.I64_extend_i32_s(Dr)
	Ds = *(*int32)(unsafe.Add(a, uint32(L)+8))
	j7 = base.I64_extend_i32_s(Ds << (uint(da) % 32))
	t8 = *(*int32)(unsafe.Add(a, uint32(L)+20))
	j8 = base.I64_extend_i32_s(t8 << (uint(da) % 32))
	Dt = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ay = base.I64_extend_i32_s(Dt << (uint(da) % 32))
	t9 = *(*int32)(unsafe.Add(a, uint32(L)+24))
	gw = base.I64_extend_i32_s(t9)
	Du = *(*int32)(unsafe.Add(a, uint32(L)))
	az = base.I64_extend_i32_s(Du << (uint(da) % 32))
	Dv = *(*int32)(unsafe.Add(a, uint32(L)+32))
	Dw = 19
	gx = base.I64_extend_i32_s(Dv * Dw)
	rT = base.I64_extend_i32_s(Dv)
	Dx = *(*int32)(unsafe.Add(a, uint32(L)+36))
	ua = 38
	aA = base.I64_extend_i32_s(Dx * ua)
	ub = *(*int32)(unsafe.Add(a, uint32(L)+28))
	ya = base.I64_extend_i32_s(ub << (uint(da) % 32))
	rU = base.I64_extend_i32_s(t8)
	mF = base.I64_extend_i32_s(Ds)
	mG = base.I64_extend_i32_s(ub * ua)
	yb = base.I64_extend_i32_s(ub)
	Ob = ay*eh + mF*mF + az*ei + mG*yb + gx*base.I64_extend_i32_s(t9<<(uint(da)%32)) + aA*j8
	gy = 33554432
	Oc = Ob + gy
	gz = 26
	Od = ay*ei + j7*x9 + rU*az + gx*ya + aA*gw + Oc>>(uint(gz)%64)
	mH = 16777216
	Oe = Od + mH
	mI = 25
	Of = eh*x9 + ei*j7 + j8*ay + gw*az + gx*rT + aA*ya + Oe>>(uint(mI)%64)
	Og = Of + gy
	mJ = 4227858432
	amG = Of - Og&mJ
	*(*uint32)(unsafe.Add(a, uint32(R)+24)) = uint32(amG)
	Oh = base.I64_extend_i32_s(Dt)
	yc = base.I64_extend_i32_s(t9 * Dw)
	yd = base.I64_extend_i32_s(Dr << (uint(da) % 32))
	Oi = base.I64_extend_i32_s(Du)
	Oj = base.I64_extend_i32_s(t8*ua)*rU + Oi*Oi + yc*yd + eh*mG + gx*j7 + ay*aA
	Ok = Oj + gy
	Ol = j8*yc + az*Oh + ei*mG + gx*eh + aA*mF + Ok>>(uint(gz)%64)
	Om = Ol + mH
	On = az*mF + ay*Oh + yc*gw + j8*mG + gx*yd + aA*eh + Om>>(uint(mI)%64)
	Oo = On + gy
	amH = On - Oo&mJ
	*(*uint32)(unsafe.Add(a, uint32(R)+8)) = uint32(amH)
	Op = j7*rU + ei*eh + ay*gw + az*yb + aA*rT + Og>>(uint(gz)%64)
	Oq = Op + mH
	mK = 4261412864
	amI = Op - Oq&mK
	*(*uint32)(unsafe.Add(a, uint32(R)+28)) = uint32(amI)
	Or = az*x9 + ay*mF + gw*mG + gx*j8 + aA*ei + Oo>>(uint(gz)%64)
	Os = Or + mH
	amJ = Or - Os&mK
	*(*uint32)(unsafe.Add(a, uint32(R)+12)) = uint32(amJ)
	Ot = base.I64_extend_i32_s(Dx)
	Ou = gw*j7 + ei*ei + eh*j8 + ay*ya + az*rT + aA*Ot + Oq>>(uint(mI)%64)
	Ov = Ou + gy
	amK = Ou - Ov&mJ
	*(*uint32)(unsafe.Add(a, uint32(R)+32)) = uint32(amK)
	Ow = -67108864
	Ox = Ob - Oc&Ow + Os>>(uint(mI)%64)
	Oy = Ox + gy
	amL = Od - Oe&mK + int64(uint64(Oy)>>(uint(gz)%64))
	*(*uint32)(unsafe.Add(a, uint32(R)+20)) = uint32(amL)
	amM = Ox - Oy&mJ
	*(*uint32)(unsafe.Add(a, uint32(R)+16)) = uint32(amM)
	Oz = eh*gw + rU*yd + j7*yb + ay*rT + az*Ot + Ov>>(uint(gz)%64)
	OA = Oz + mH
	amN = Oz - OA&mK
	*(*uint32)(unsafe.Add(a, uint32(R)+36)) = uint32(amN)
	OB = Oj - Ok&Ow + OA>>(uint(mI)%64)*19
	OC = OB + gy
	amO = Ol - Om&mK + int64(uint64(OC)>>(uint(gz)%64))
	*(*uint32)(unsafe.Add(a, uint32(R)+4)) = uint32(amO)
	amP = OB - OC&mJ
	*(*uint32)(unsafe.Add(a, uint32(R))) = uint32(amP)
	k = b + 48
	Dy = *(*int32)(unsafe.Add(a, uint32(k)+12))
	db = 1
	ej = base.I64_extend_i32_s(Dy << (uint(db) % 32))
	ye = base.I64_extend_i32_s(Dy)
	Dz = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ek = base.I64_extend_i32_s(Dz)
	DA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	j9 = base.I64_extend_i32_s(DA << (uint(db) % 32))
	uc = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ka = base.I64_extend_i32_s(uc << (uint(db) % 32))
	DB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aB = base.I64_extend_i32_s(DB << (uint(db) % 32))
	ud = *(*int32)(unsafe.Add(a, uint32(k)+24))
	gA = base.I64_extend_i32_s(ud)
	DC = *(*int32)(unsafe.Add(a, uint32(k)))
	aC = base.I64_extend_i32_s(DC << (uint(db) % 32))
	DD = *(*int32)(unsafe.Add(a, uint32(k)+32))
	DE = 19
	gB = base.I64_extend_i32_s(DD * DE)
	rV = base.I64_extend_i32_s(DD)
	DF = *(*int32)(unsafe.Add(a, uint32(k)+36))
	ue = 38
	aD = base.I64_extend_i32_s(DF * ue)
	uf = *(*int32)(unsafe.Add(a, uint32(k)+28))
	yf = base.I64_extend_i32_s(uf << (uint(db) % 32))
	rW = base.I64_extend_i32_s(uc)
	mL = base.I64_extend_i32_s(DA)
	mM = base.I64_extend_i32_s(uf * ue)
	yg = base.I64_extend_i32_s(uf)
	OD = aB*ej + mL*mL + aC*ek + mM*yg + gB*base.I64_extend_i32_s(ud<<(uint(db)%32)) + aD*ka
	gC = 33554432
	OE = OD + gC
	gD = 26
	OF = aB*ek + j9*ye + rW*aC + gB*yf + aD*gA + OE>>(uint(gD)%64)
	mN = 16777216
	OG = OF + mN
	mO = 25
	OH = ej*ye + ek*j9 + ka*aB + gA*aC + gB*rV + aD*yf + OG>>(uint(mO)%64)
	OI = OH + gC
	mP = 4227858432
	amQ = OH - OI&mP
	*(*uint32)(unsafe.Add(a, uint32(k)+24)) = uint32(amQ)
	OJ = base.I64_extend_i32_s(DB)
	yh = base.I64_extend_i32_s(ud * DE)
	yi = base.I64_extend_i32_s(Dz << (uint(db) % 32))
	OK = base.I64_extend_i32_s(DC)
	OL = base.I64_extend_i32_s(uc*ue)*rW + OK*OK + yh*yi + ej*mM + gB*j9 + aB*aD
	OM = OL + gC
	ON = ka*yh + aC*OJ + ek*mM + gB*ej + aD*mL + OM>>(uint(gD)%64)
	OO = ON + mN
	OP = aC*mL + aB*OJ + yh*gA + ka*mM + gB*yi + aD*ej + OO>>(uint(mO)%64)
	OQ = OP + gC
	amR = OP - OQ&mP
	*(*uint32)(unsafe.Add(a, uint32(k)+8)) = uint32(amR)
	OR = j9*rW + ek*ej + aB*gA + aC*yg + aD*rV + OI>>(uint(gD)%64)
	OS = OR + mN
	mQ = 4261412864
	amS = OR - OS&mQ
	*(*uint32)(unsafe.Add(a, uint32(k)+28)) = uint32(amS)
	OT = aC*ye + aB*mL + gA*mM + gB*ka + aD*ek + OQ>>(uint(gD)%64)
	OU = OT + mN
	amT = OT - OU&mQ
	*(*uint32)(unsafe.Add(a, uint32(k)+12)) = uint32(amT)
	OV = base.I64_extend_i32_s(DF)
	OW = gA*j9 + ek*ek + ej*ka + aB*yf + aC*rV + aD*OV + OS>>(uint(mO)%64)
	OX = OW + gC
	amU = OW - OX&mP
	*(*uint32)(unsafe.Add(a, uint32(k)+32)) = uint32(amU)
	OY = -67108864
	OZ = OD - OE&OY + OU>>(uint(mO)%64)
	O0 = OZ + gC
	amV = OF - OG&mQ + int64(uint64(O0)>>(uint(gD)%64))
	*(*uint32)(unsafe.Add(a, uint32(k)+20)) = uint32(amV)
	amW = OZ - O0&mP
	*(*uint32)(unsafe.Add(a, uint32(k)+16)) = uint32(amW)
	O1 = ej*gA + rW*yi + j9*yg + aB*rV + aC*OV + OX>>(uint(gD)%64)
	O2 = O1 + mN
	amX = O1 - O2&mQ
	*(*uint32)(unsafe.Add(a, uint32(k)+36)) = uint32(amX)
	O3 = OL - OM&OY + O2>>(uint(mO)%64)*19
	O4 = O3 + gC
	amY = ON - OO&mQ + int64(uint64(O4)>>(uint(gD)%64))
	*(*uint32)(unsafe.Add(a, uint32(k)+4)) = uint32(amY)
	amZ = O3 - O4&mP
	*(*uint32)(unsafe.Add(a, uint32(k))) = uint32(amZ)
	l = b + 48
	DG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dc = 1
	el = base.I64_extend_i32_s(DG << (uint(dc) % 32))
	yj = base.I64_extend_i32_s(DG)
	DH = *(*int32)(unsafe.Add(a, uint32(l)+16))
	em = base.I64_extend_i32_s(DH)
	DI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	kb = base.I64_extend_i32_s(DI << (uint(dc) % 32))
	ug = *(*int32)(unsafe.Add(a, uint32(l)+20))
	kc = base.I64_extend_i32_s(ug << (uint(dc) % 32))
	DJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aE = base.I64_extend_i32_s(DJ << (uint(dc) % 32))
	uh = *(*int32)(unsafe.Add(a, uint32(l)+24))
	gE = base.I64_extend_i32_s(uh)
	DK = *(*int32)(unsafe.Add(a, uint32(l)))
	aF = base.I64_extend_i32_s(DK << (uint(dc) % 32))
	DL = *(*int32)(unsafe.Add(a, uint32(l)+32))
	DM = 19
	gF = base.I64_extend_i32_s(DL * DM)
	rX = base.I64_extend_i32_s(DL)
	DN = *(*int32)(unsafe.Add(a, uint32(l)+36))
	ui = 38
	aG = base.I64_extend_i32_s(DN * ui)
	uj = *(*int32)(unsafe.Add(a, uint32(l)+28))
	yk = base.I64_extend_i32_s(uj << (uint(dc) % 32))
	rY = base.I64_extend_i32_s(ug)
	mR = base.I64_extend_i32_s(DI)
	mS = base.I64_extend_i32_s(uj * ui)
	yl = base.I64_extend_i32_s(uj)
	O5 = aE*el + mR*mR + aF*em + mS*yl + gF*base.I64_extend_i32_s(uh<<(uint(dc)%32)) + aG*kc
	gG = 33554432
	O6 = O5 + gG
	gH = 26
	O7 = aE*em + kb*yj + rY*aF + gF*yk + aG*gE + O6>>(uint(gH)%64)
	mT = 16777216
	O8 = O7 + mT
	mU = 25
	O9 = el*yj + em*kb + kc*aE + gE*aF + gF*rX + aG*yk + O8>>(uint(mU)%64)
	Pa = O9 + gG
	mV = 4227858432
	am0 = O9 - Pa&mV
	*(*uint32)(unsafe.Add(a, uint32(l)+24)) = uint32(am0)
	Pb = base.I64_extend_i32_s(DJ)
	ym = base.I64_extend_i32_s(uh * DM)
	yn = base.I64_extend_i32_s(DH << (uint(dc) % 32))
	Pc = base.I64_extend_i32_s(DK)
	Pd = base.I64_extend_i32_s(ug*ui)*rY + Pc*Pc + ym*yn + el*mS + gF*kb + aE*aG
	Pe = Pd + gG
	Pf = kc*ym + aF*Pb + em*mS + gF*el + aG*mR + Pe>>(uint(gH)%64)
	Pg = Pf + mT
	Ph = aF*mR + aE*Pb + ym*gE + kc*mS + gF*yn + aG*el + Pg>>(uint(mU)%64)
	Pi = Ph + gG
	am1 = Ph - Pi&mV
	*(*uint32)(unsafe.Add(a, uint32(l)+8)) = uint32(am1)
	Pj = kb*rY + em*el + aE*gE + aF*yl + aG*rX + Pa>>(uint(gH)%64)
	Pk = Pj + mT
	mW = 4261412864
	am2 = Pj - Pk&mW
	*(*uint32)(unsafe.Add(a, uint32(l)+28)) = uint32(am2)
	Pl = aF*yj + aE*mR + gE*mS + gF*kc + aG*em + Pi>>(uint(gH)%64)
	Pm = Pl + mT
	am3 = Pl - Pm&mW
	*(*uint32)(unsafe.Add(a, uint32(l)+12)) = uint32(am3)
	Pn = base.I64_extend_i32_s(DN)
	Po = gE*kb + em*em + el*kc + aE*yk + aF*rX + aG*Pn + Pk>>(uint(mU)%64)
	Pp = Po + gG
	am4 = Po - Pp&mV
	*(*uint32)(unsafe.Add(a, uint32(l)+32)) = uint32(am4)
	Pq = -67108864
	Pr = O5 - O6&Pq + Pm>>(uint(mU)%64)
	Ps = Pr + gG
	am5 = O7 - O8&mW + int64(uint64(Ps)>>(uint(gH)%64))
	*(*uint32)(unsafe.Add(a, uint32(l)+20)) = uint32(am5)
	am6 = Pr - Ps&mV
	*(*uint32)(unsafe.Add(a, uint32(l)+16)) = uint32(am6)
	Pt = el*gE + rY*yn + kb*yl + aE*rX + aF*Pn + Pp>>(uint(gH)%64)
	Pu = Pt + mT
	am7 = Pt - Pu&mW
	*(*uint32)(unsafe.Add(a, uint32(l)+36)) = uint32(am7)
	Pv = Pd - Pe&Pq + Pu>>(uint(mU)%64)*19
	Pw = Pv + gG
	am8 = Pf - Pg&mW + int64(uint64(Pw)>>(uint(gH)%64))
	*(*uint32)(unsafe.Add(a, uint32(l)+4)) = uint32(am8)
	am9 = Pv - Pw&mV
	*(*uint32)(unsafe.Add(a, uint32(l))) = uint32(am9)
	n = b + 48
	DO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dd = 1
	en = base.I64_extend_i32_s(DO << (uint(dd) % 32))
	yo = base.I64_extend_i32_s(DO)
	DP = *(*int32)(unsafe.Add(a, uint32(n)+16))
	eo = base.I64_extend_i32_s(DP)
	DQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	kd = base.I64_extend_i32_s(DQ << (uint(dd) % 32))
	uk = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ke = base.I64_extend_i32_s(uk << (uint(dd) % 32))
	DR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aH = base.I64_extend_i32_s(DR << (uint(dd) % 32))
	ul = *(*int32)(unsafe.Add(a, uint32(n)+24))
	gI = base.I64_extend_i32_s(ul)
	DS = *(*int32)(unsafe.Add(a, uint32(n)))
	aI = base.I64_extend_i32_s(DS << (uint(dd) % 32))
	DT = *(*int32)(unsafe.Add(a, uint32(n)+32))
	DU = 19
	gJ = base.I64_extend_i32_s(DT * DU)
	rZ = base.I64_extend_i32_s(DT)
	DV = *(*int32)(unsafe.Add(a, uint32(n)+36))
	um = 38
	aJ = base.I64_extend_i32_s(DV * um)
	un = *(*int32)(unsafe.Add(a, uint32(n)+28))
	yp = base.I64_extend_i32_s(un << (uint(dd) % 32))
	r0 = base.I64_extend_i32_s(uk)
	mX = base.I64_extend_i32_s(DQ)
	mY = base.I64_extend_i32_s(un * um)
	yq = base.I64_extend_i32_s(un)
	Px = aH*en + mX*mX + aI*eo + mY*yq + gJ*base.I64_extend_i32_s(ul<<(uint(dd)%32)) + aJ*ke
	gK = 33554432
	Py = Px + gK
	gL = 26
	Pz = aH*eo + kd*yo + r0*aI + gJ*yp + aJ*gI + Py>>(uint(gL)%64)
	mZ = 16777216
	PA = Pz + mZ
	m0 = 25
	PB = en*yo + eo*kd + ke*aH + gI*aI + gJ*rZ + aJ*yp + PA>>(uint(m0)%64)
	PC = PB + gK
	m1 = 4227858432
	ana = PB - PC&m1
	*(*uint32)(unsafe.Add(a, uint32(n)+24)) = uint32(ana)
	PD = base.I64_extend_i32_s(DR)
	yr = base.I64_extend_i32_s(ul * DU)
	ys = base.I64_extend_i32_s(DP << (uint(dd) % 32))
	PE = base.I64_extend_i32_s(DS)
	PF = base.I64_extend_i32_s(uk*um)*r0 + PE*PE + yr*ys + en*mY + gJ*kd + aH*aJ
	PG = PF + gK
	PH = ke*yr + aI*PD + eo*mY + gJ*en + aJ*mX + PG>>(uint(gL)%64)
	PI = PH + mZ
	PJ = aI*mX + aH*PD + yr*gI + ke*mY + gJ*ys + aJ*en + PI>>(uint(m0)%64)
	PK = PJ + gK
	anb = PJ - PK&m1
	*(*uint32)(unsafe.Add(a, uint32(n)+8)) = uint32(anb)
	PL = kd*r0 + eo*en + aH*gI + aI*yq + aJ*rZ + PC>>(uint(gL)%64)
	PM = PL + mZ
	m2 = 4261412864
	anc = PL - PM&m2
	*(*uint32)(unsafe.Add(a, uint32(n)+28)) = uint32(anc)
	PN = aI*yo + aH*mX + gI*mY + gJ*ke + aJ*eo + PK>>(uint(gL)%64)
	PO = PN + mZ
	and = PN - PO&m2
	*(*uint32)(unsafe.Add(a, uint32(n)+12)) = uint32(and)
	PP = base.I64_extend_i32_s(DV)
	PQ = gI*kd + eo*eo + en*ke + aH*yp + aI*rZ + aJ*PP + PM>>(uint(m0)%64)
	PR = PQ + gK
	ane = PQ - PR&m1
	*(*uint32)(unsafe.Add(a, uint32(n)+32)) = uint32(ane)
	PS = -67108864
	PT = Px - Py&PS + PO>>(uint(m0)%64)
	PU = PT + gK
	anf = Pz - PA&m2 + int64(uint64(PU)>>(uint(gL)%64))
	*(*uint32)(unsafe.Add(a, uint32(n)+20)) = uint32(anf)
	ang = PT - PU&m1
	*(*uint32)(unsafe.Add(a, uint32(n)+16)) = uint32(ang)
	PV = en*gI + r0*ys + kd*yq + aH*rZ + aI*PP + PR>>(uint(gL)%64)
	PW = PV + mZ
	anh = PV - PW&m2
	*(*uint32)(unsafe.Add(a, uint32(n)+36)) = uint32(anh)
	PX = PF - PG&PS + PW>>(uint(m0)%64)*19
	PY = PX + gK
	ani = PH - PI&m2 + int64(uint64(PY)>>(uint(gL)%64))
	*(*uint32)(unsafe.Add(a, uint32(n)+4)) = uint32(ani)
	anj = PX - PY&m1
	*(*uint32)(unsafe.Add(a, uint32(n))) = uint32(anj)
	o = b + 48
	DW = *(*int32)(unsafe.Add(a, uint32(o)+12))
	de = 1
	ep = base.I64_extend_i32_s(DW << (uint(de) % 32))
	yt = base.I64_extend_i32_s(DW)
	DX = *(*int32)(unsafe.Add(a, uint32(o)+16))
	eq = base.I64_extend_i32_s(DX)
	DY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	kf = base.I64_extend_i32_s(DY << (uint(de) % 32))
	uo = *(*int32)(unsafe.Add(a, uint32(o)+20))
	kg = base.I64_extend_i32_s(uo << (uint(de) % 32))
	DZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = base.I64_extend_i32_s(DZ << (uint(de) % 32))
	up = *(*int32)(unsafe.Add(a, uint32(o)+24))
	gM = base.I64_extend_i32_s(up)
	D0 = *(*int32)(unsafe.Add(a, uint32(o)))
	aL = base.I64_extend_i32_s(D0 << (uint(de) % 32))
	D1 = *(*int32)(unsafe.Add(a, uint32(o)+32))
	D2 = 19
	gN = base.I64_extend_i32_s(D1 * D2)
	r1 = base.I64_extend_i32_s(D1)
	D3 = *(*int32)(unsafe.Add(a, uint32(o)+36))
	uq = 38
	aM = base.I64_extend_i32_s(D3 * uq)
	ur = *(*int32)(unsafe.Add(a, uint32(o)+28))
	yu = base.I64_extend_i32_s(ur << (uint(de) % 32))
	r2 = base.I64_extend_i32_s(uo)
	m3 = base.I64_extend_i32_s(DY)
	m4 = base.I64_extend_i32_s(ur * uq)
	yv = base.I64_extend_i32_s(ur)
	PZ = aK*ep + m3*m3 + aL*eq + m4*yv + gN*base.I64_extend_i32_s(up<<(uint(de)%32)) + aM*kg
	gO = 33554432
	P0 = PZ + gO
	gP = 26
	P1 = aK*eq + kf*yt + r2*aL + gN*yu + aM*gM + P0>>(uint(gP)%64)
	m5 = 16777216
	P2 = P1 + m5
	m6 = 25
	P3 = ep*yt + eq*kf + kg*aK + gM*aL + gN*r1 + aM*yu + P2>>(uint(m6)%64)
	P4 = P3 + gO
	m7 = 4227858432
	ank = P3 - P4&m7
	*(*uint32)(unsafe.Add(a, uint32(o)+24)) = uint32(ank)
	P5 = base.I64_extend_i32_s(DZ)
	yw = base.I64_extend_i32_s(up * D2)
	yx = base.I64_extend_i32_s(DX << (uint(de) % 32))
	P6 = base.I64_extend_i32_s(D0)
	P7 = base.I64_extend_i32_s(uo*uq)*r2 + P6*P6 + yw*yx + ep*m4 + gN*kf + aK*aM
	P8 = P7 + gO
	P9 = kg*yw + aL*P5 + eq*m4 + gN*ep + aM*m3 + P8>>(uint(gP)%64)
	Qa = P9 + m5
	Qb = aL*m3 + aK*P5 + yw*gM + kg*m4 + gN*yx + aM*ep + Qa>>(uint(m6)%64)
	Qc = Qb + gO
	anl = Qb - Qc&m7
	*(*uint32)(unsafe.Add(a, uint32(o)+8)) = uint32(anl)
	Qd = kf*r2 + eq*ep + aK*gM + aL*yv + aM*r1 + P4>>(uint(gP)%64)
	Qe = Qd + m5
	m8 = 4261412864
	anm = Qd - Qe&m8
	*(*uint32)(unsafe.Add(a, uint32(o)+28)) = uint32(anm)
	Qf = aL*yt + aK*m3 + gM*m4 + gN*kg + aM*eq + Qc>>(uint(gP)%64)
	Qg = Qf + m5
	ann = Qf - Qg&m8
	*(*uint32)(unsafe.Add(a, uint32(o)+12)) = uint32(ann)
	Qh = base.I64_extend_i32_s(D3)
	Qi = gM*kf + eq*eq + ep*kg + aK*yu + aL*r1 + aM*Qh + Qe>>(uint(m6)%64)
	Qj = Qi + gO
	ano = Qi - Qj&m7
	*(*uint32)(unsafe.Add(a, uint32(o)+32)) = uint32(ano)
	Qk = -67108864
	Ql = PZ - P0&Qk + Qg>>(uint(m6)%64)
	Qm = Ql + gO
	anp = P1 - P2&m8 + int64(uint64(Qm)>>(uint(gP)%64))
	*(*uint32)(unsafe.Add(a, uint32(o)+20)) = uint32(anp)
	anq = Ql - Qm&m7
	*(*uint32)(unsafe.Add(a, uint32(o)+16)) = uint32(anq)
	Qn = ep*gM + r2*yx + kf*yv + aK*r1 + aL*Qh + Qj>>(uint(gP)%64)
	Qo = Qn + m5
	anr = Qn - Qo&m8
	*(*uint32)(unsafe.Add(a, uint32(o)+36)) = uint32(anr)
	Qp = P7 - P8&Qk + Qo>>(uint(m6)%64)*19
	Qq = Qp + gO
	ans = P9 - Qa&m8 + int64(uint64(Qq)>>(uint(gP)%64))
	*(*uint32)(unsafe.Add(a, uint32(o)+4)) = uint32(ans)
	ant = Qp - Qq&m7
	*(*uint32)(unsafe.Add(a, uint32(o))) = uint32(ant)
	p = b + 48
	D4 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	df = 1
	er = base.I64_extend_i32_s(D4 << (uint(df) % 32))
	yy = base.I64_extend_i32_s(D4)
	D5 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	es = base.I64_extend_i32_s(D5)
	D6 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	kh = base.I64_extend_i32_s(D6 << (uint(df) % 32))
	us = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ki = base.I64_extend_i32_s(us << (uint(df) % 32))
	D7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aN = base.I64_extend_i32_s(D7 << (uint(df) % 32))
	ut = *(*int32)(unsafe.Add(a, uint32(p)+24))
	gQ = base.I64_extend_i32_s(ut)
	D8 = *(*int32)(unsafe.Add(a, uint32(p)))
	aO = base.I64_extend_i32_s(D8 << (uint(df) % 32))
	D9 = *(*int32)(unsafe.Add(a, uint32(p)+32))
	Ea = 19
	gR = base.I64_extend_i32_s(D9 * Ea)
	r3 = base.I64_extend_i32_s(D9)
	Eb = *(*int32)(unsafe.Add(a, uint32(p)+36))
	uu = 38
	aP = base.I64_extend_i32_s(Eb * uu)
	uv = *(*int32)(unsafe.Add(a, uint32(p)+28))
	yz = base.I64_extend_i32_s(uv << (uint(df) % 32))
	r4 = base.I64_extend_i32_s(us)
	m9 = base.I64_extend_i32_s(D6)
	na = base.I64_extend_i32_s(uv * uu)
	yA = base.I64_extend_i32_s(uv)
	Qr = aN*er + m9*m9 + aO*es + na*yA + gR*base.I64_extend_i32_s(ut<<(uint(df)%32)) + aP*ki
	gS = 33554432
	Qs = Qr + gS
	gT = 26
	Qt = aN*es + kh*yy + r4*aO + gR*yz + aP*gQ + Qs>>(uint(gT)%64)
	nb = 16777216
	Qu = Qt + nb
	nc = 25
	Qv = er*yy + es*kh + ki*aN + gQ*aO + gR*r3 + aP*yz + Qu>>(uint(nc)%64)
	Qw = Qv + gS
	nd = 4227858432
	anu = Qv - Qw&nd
	*(*uint32)(unsafe.Add(a, uint32(p)+24)) = uint32(anu)
	Qx = base.I64_extend_i32_s(D7)
	yB = base.I64_extend_i32_s(ut * Ea)
	yC = base.I64_extend_i32_s(D5 << (uint(df) % 32))
	Qy = base.I64_extend_i32_s(D8)
	Qz = base.I64_extend_i32_s(us*uu)*r4 + Qy*Qy + yB*yC + er*na + gR*kh + aN*aP
	QA = Qz + gS
	QB = ki*yB + aO*Qx + es*na + gR*er + aP*m9 + QA>>(uint(gT)%64)
	QC = QB + nb
	QD = aO*m9 + aN*Qx + yB*gQ + ki*na + gR*yC + aP*er + QC>>(uint(nc)%64)
	QE = QD + gS
	anv = QD - QE&nd
	*(*uint32)(unsafe.Add(a, uint32(p)+8)) = uint32(anv)
	QF = kh*r4 + es*er + aN*gQ + aO*yA + aP*r3 + Qw>>(uint(gT)%64)
	QG = QF + nb
	ne = 4261412864
	anw = QF - QG&ne
	*(*uint32)(unsafe.Add(a, uint32(p)+28)) = uint32(anw)
	QH = aO*yy + aN*m9 + gQ*na + gR*ki + aP*es + QE>>(uint(gT)%64)
	QI = QH + nb
	anx = QH - QI&ne
	*(*uint32)(unsafe.Add(a, uint32(p)+12)) = uint32(anx)
	QJ = base.I64_extend_i32_s(Eb)
	QK = gQ*kh + es*es + er*ki + aN*yz + aO*r3 + aP*QJ + QG>>(uint(nc)%64)
	QL = QK + gS
	anz = QK - QL&nd
	*(*uint32)(unsafe.Add(a, uint32(p)+32)) = uint32(anz)
	QM = -67108864
	QN = Qr - Qs&QM + QI>>(uint(nc)%64)
	QO = QN + gS
	anA = Qt - Qu&ne + int64(uint64(QO)>>(uint(gT)%64))
	*(*uint32)(unsafe.Add(a, uint32(p)+20)) = uint32(anA)
	anB = QN - QO&nd
	*(*uint32)(unsafe.Add(a, uint32(p)+16)) = uint32(anB)
	QP = er*gQ + r4*yC + kh*yA + aN*r3 + aO*QJ + QL>>(uint(gT)%64)
	QQ = QP + nb
	anC = QP - QQ&ne
	*(*uint32)(unsafe.Add(a, uint32(p)+36)) = uint32(anC)
	QR = Qz - QA&QM + QQ>>(uint(nc)%64)*19
	QS = QR + gS
	anD = QB - QC&ne + int64(uint64(QS)>>(uint(gT)%64))
	*(*uint32)(unsafe.Add(a, uint32(p)+4)) = uint32(anD)
	anE = QR - QS&nd
	*(*uint32)(unsafe.Add(a, uint32(p))) = uint32(anE)
	q = b + 48
	Ec = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dg = 1
	et = base.I64_extend_i32_s(Ec << (uint(dg) % 32))
	yD = base.I64_extend_i32_s(Ec)
	Ed = *(*int32)(unsafe.Add(a, uint32(q)+16))
	eu = base.I64_extend_i32_s(Ed)
	Ee = *(*int32)(unsafe.Add(a, uint32(q)+8))
	kj = base.I64_extend_i32_s(Ee << (uint(dg) % 32))
	uw = *(*int32)(unsafe.Add(a, uint32(q)+20))
	kk = base.I64_extend_i32_s(uw << (uint(dg) % 32))
	Ef = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aQ = base.I64_extend_i32_s(Ef << (uint(dg) % 32))
	ux = *(*int32)(unsafe.Add(a, uint32(q)+24))
	gU = base.I64_extend_i32_s(ux)
	Eg = *(*int32)(unsafe.Add(a, uint32(q)))
	aR = base.I64_extend_i32_s(Eg << (uint(dg) % 32))
	Eh = *(*int32)(unsafe.Add(a, uint32(q)+32))
	Ei = 19
	gV = base.I64_extend_i32_s(Eh * Ei)
	r5 = base.I64_extend_i32_s(Eh)
	Ej = *(*int32)(unsafe.Add(a, uint32(q)+36))
	uy = 38
	aS = base.I64_extend_i32_s(Ej * uy)
	uz = *(*int32)(unsafe.Add(a, uint32(q)+28))
	yE = base.I64_extend_i32_s(uz << (uint(dg) % 32))
	r6 = base.I64_extend_i32_s(uw)
	nf = base.I64_extend_i32_s(Ee)
	ng = base.I64_extend_i32_s(uz * uy)
	yF = base.I64_extend_i32_s(uz)
	QT = aQ*et + nf*nf + aR*eu + ng*yF + gV*base.I64_extend_i32_s(ux<<(uint(dg)%32)) + aS*kk
	gW = 33554432
	QU = QT + gW
	gX = 26
	QV = aQ*eu + kj*yD + r6*aR + gV*yE + aS*gU + QU>>(uint(gX)%64)
	nh = 16777216
	QW = QV + nh
	ni = 25
	QX = et*yD + eu*kj + kk*aQ + gU*aR + gV*r5 + aS*yE + QW>>(uint(ni)%64)
	QY = QX + gW
	nj = 4227858432
	anF = QX - QY&nj
	*(*uint32)(unsafe.Add(a, uint32(q)+24)) = uint32(anF)
	QZ = base.I64_extend_i32_s(Ef)
	yG = base.I64_extend_i32_s(ux * Ei)
	yH = base.I64_extend_i32_s(Ed << (uint(dg) % 32))
	Q0 = base.I64_extend_i32_s(Eg)
	Q1 = base.I64_extend_i32_s(uw*uy)*r6 + Q0*Q0 + yG*yH + et*ng + gV*kj + aQ*aS
	Q2 = Q1 + gW
	Q3 = kk*yG + aR*QZ + eu*ng + gV*et + aS*nf + Q2>>(uint(gX)%64)
	Q4 = Q3 + nh
	Q5 = aR*nf + aQ*QZ + yG*gU + kk*ng + gV*yH + aS*et + Q4>>(uint(ni)%64)
	Q6 = Q5 + gW
	anG = Q5 - Q6&nj
	*(*uint32)(unsafe.Add(a, uint32(q)+8)) = uint32(anG)
	Q7 = kj*r6 + eu*et + aQ*gU + aR*yF + aS*r5 + QY>>(uint(gX)%64)
	Q8 = Q7 + nh
	nk = 4261412864
	anH = Q7 - Q8&nk
	*(*uint32)(unsafe.Add(a, uint32(q)+28)) = uint32(anH)
	Q9 = aR*yD + aQ*nf + gU*ng + gV*kk + aS*eu + Q6>>(uint(gX)%64)
	Ra = Q9 + nh
	anI = Q9 - Ra&nk
	*(*uint32)(unsafe.Add(a, uint32(q)+12)) = uint32(anI)
	Rb = base.I64_extend_i32_s(Ej)
	Rc = gU*kj + eu*eu + et*kk + aQ*yE + aR*r5 + aS*Rb + Q8>>(uint(ni)%64)
	Rd = Rc + gW
	anJ = Rc - Rd&nj
	*(*uint32)(unsafe.Add(a, uint32(q)+32)) = uint32(anJ)
	Re = -67108864
	Rf = QT - QU&Re + Ra>>(uint(ni)%64)
	Rg = Rf + gW
	anK = QV - QW&nk + int64(uint64(Rg)>>(uint(gX)%64))
	*(*uint32)(unsafe.Add(a, uint32(q)+20)) = uint32(anK)
	anL = Rf - Rg&nj
	*(*uint32)(unsafe.Add(a, uint32(q)+16)) = uint32(anL)
	Rh = et*gU + r6*yH + kj*yF + aQ*r5 + aR*Rb + Rd>>(uint(gX)%64)
	Ri = Rh + nh
	anM = Rh - Ri&nk
	*(*uint32)(unsafe.Add(a, uint32(q)+36)) = uint32(anM)
	Rj = Q1 - Q2&Re + Ri>>(uint(ni)%64)*19
	Rk = Rj + gW
	anN = Q3 - Q4&nk + int64(uint64(Rk)>>(uint(gX)%64))
	*(*uint32)(unsafe.Add(a, uint32(q)+4)) = uint32(anN)
	anO = Rj - Rk&nj
	*(*uint32)(unsafe.Add(a, uint32(q))) = uint32(anO)
	r = b + 48
	Ek = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dh = 1
	ev = base.I64_extend_i32_s(Ek << (uint(dh) % 32))
	yI = base.I64_extend_i32_s(Ek)
	El = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ew = base.I64_extend_i32_s(El)
	Em = *(*int32)(unsafe.Add(a, uint32(r)+8))
	kl = base.I64_extend_i32_s(Em << (uint(dh) % 32))
	uA = *(*int32)(unsafe.Add(a, uint32(r)+20))
	km = base.I64_extend_i32_s(uA << (uint(dh) % 32))
	En = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aT = base.I64_extend_i32_s(En << (uint(dh) % 32))
	uB = *(*int32)(unsafe.Add(a, uint32(r)+24))
	gY = base.I64_extend_i32_s(uB)
	Eo = *(*int32)(unsafe.Add(a, uint32(r)))
	aU = base.I64_extend_i32_s(Eo << (uint(dh) % 32))
	Ep = *(*int32)(unsafe.Add(a, uint32(r)+32))
	Eq = 19
	gZ = base.I64_extend_i32_s(Ep * Eq)
	r7 = base.I64_extend_i32_s(Ep)
	Er = *(*int32)(unsafe.Add(a, uint32(r)+36))
	uC = 38
	aV = base.I64_extend_i32_s(Er * uC)
	uD = *(*int32)(unsafe.Add(a, uint32(r)+28))
	yJ = base.I64_extend_i32_s(uD << (uint(dh) % 32))
	r8 = base.I64_extend_i32_s(uA)
	nl = base.I64_extend_i32_s(Em)
	nm = base.I64_extend_i32_s(uD * uC)
	yK = base.I64_extend_i32_s(uD)
	Rl = aT*ev + nl*nl + aU*ew + nm*yK + gZ*base.I64_extend_i32_s(uB<<(uint(dh)%32)) + aV*km
	g0 = 33554432
	Rm = Rl + g0
	g1 = 26
	Rn = aT*ew + kl*yI + r8*aU + gZ*yJ + aV*gY + Rm>>(uint(g1)%64)
	nn = 16777216
	Ro = Rn + nn
	no = 25
	Rp = ev*yI + ew*kl + km*aT + gY*aU + gZ*r7 + aV*yJ + Ro>>(uint(no)%64)
	Rq = Rp + g0
	np = 4227858432
	anP = Rp - Rq&np
	*(*uint32)(unsafe.Add(a, uint32(r)+24)) = uint32(anP)
	Rr = base.I64_extend_i32_s(En)
	yL = base.I64_extend_i32_s(uB * Eq)
	yM = base.I64_extend_i32_s(El << (uint(dh) % 32))
	Rs = base.I64_extend_i32_s(Eo)
	Rt = base.I64_extend_i32_s(uA*uC)*r8 + Rs*Rs + yL*yM + ev*nm + gZ*kl + aT*aV
	Ru = Rt + g0
	Rv = km*yL + aU*Rr + ew*nm + gZ*ev + aV*nl + Ru>>(uint(g1)%64)
	Rw = Rv + nn
	Rx = aU*nl + aT*Rr + yL*gY + km*nm + gZ*yM + aV*ev + Rw>>(uint(no)%64)
	Ry = Rx + g0
	anQ = Rx - Ry&np
	*(*uint32)(unsafe.Add(a, uint32(r)+8)) = uint32(anQ)
	Rz = kl*r8 + ew*ev + aT*gY + aU*yK + aV*r7 + Rq>>(uint(g1)%64)
	RA = Rz + nn
	nq = 4261412864
	anR = Rz - RA&nq
	*(*uint32)(unsafe.Add(a, uint32(r)+28)) = uint32(anR)
	RB = aU*yI + aT*nl + gY*nm + gZ*km + aV*ew + Ry>>(uint(g1)%64)
	RC = RB + nn
	anS = RB - RC&nq
	*(*uint32)(unsafe.Add(a, uint32(r)+12)) = uint32(anS)
	RD = base.I64_extend_i32_s(Er)
	RE = gY*kl + ew*ew + ev*km + aT*yJ + aU*r7 + aV*RD + RA>>(uint(no)%64)
	RF = RE + g0
	anT = RE - RF&np
	*(*uint32)(unsafe.Add(a, uint32(r)+32)) = uint32(anT)
	RG = -67108864
	RH = Rl - Rm&RG + RC>>(uint(no)%64)
	RI = RH + g0
	anU = Rn - Ro&nq + int64(uint64(RI)>>(uint(g1)%64))
	*(*uint32)(unsafe.Add(a, uint32(r)+20)) = uint32(anU)
	anV = RH - RI&np
	*(*uint32)(unsafe.Add(a, uint32(r)+16)) = uint32(anV)
	RJ = ev*gY + r8*yM + kl*yK + aT*r7 + aU*RD + RF>>(uint(g1)%64)
	RK = RJ + nn
	anW = RJ - RK&nq
	*(*uint32)(unsafe.Add(a, uint32(r)+36)) = uint32(anW)
	RL = Rt - Ru&RG + RK>>(uint(no)%64)*19
	RM = RL + g0
	anX = Rv - Rw&nq + int64(uint64(RM)>>(uint(g1)%64))
	*(*uint32)(unsafe.Add(a, uint32(r)+4)) = uint32(anX)
	anY = RL - RM&np
	*(*uint32)(unsafe.Add(a, uint32(r))) = uint32(anY)
	s = b + 48
	Es = *(*int32)(unsafe.Add(a, uint32(s)+12))
	di = 1
	ex = base.I64_extend_i32_s(Es << (uint(di) % 32))
	yN = base.I64_extend_i32_s(Es)
	Et = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ey = base.I64_extend_i32_s(Et)
	Eu = *(*int32)(unsafe.Add(a, uint32(s)+8))
	kn = base.I64_extend_i32_s(Eu << (uint(di) % 32))
	uE = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ko = base.I64_extend_i32_s(uE << (uint(di) % 32))
	Ev = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aW = base.I64_extend_i32_s(Ev << (uint(di) % 32))
	uF = *(*int32)(unsafe.Add(a, uint32(s)+24))
	g2 = base.I64_extend_i32_s(uF)
	Ew = *(*int32)(unsafe.Add(a, uint32(s)))
	aX = base.I64_extend_i32_s(Ew << (uint(di) % 32))
	Ex = *(*int32)(unsafe.Add(a, uint32(s)+32))
	Ey = 19
	g3 = base.I64_extend_i32_s(Ex * Ey)
	r9 = base.I64_extend_i32_s(Ex)
	Ez = *(*int32)(unsafe.Add(a, uint32(s)+36))
	uG = 38
	aY = base.I64_extend_i32_s(Ez * uG)
	uH = *(*int32)(unsafe.Add(a, uint32(s)+28))
	yO = base.I64_extend_i32_s(uH << (uint(di) % 32))
	sa = base.I64_extend_i32_s(uE)
	nr = base.I64_extend_i32_s(Eu)
	ns = base.I64_extend_i32_s(uH * uG)
	yP = base.I64_extend_i32_s(uH)
	RN = aW*ex + nr*nr + aX*ey + ns*yP + g3*base.I64_extend_i32_s(uF<<(uint(di)%32)) + aY*ko
	g4 = 33554432
	RO = RN + g4
	g5 = 26
	RP = aW*ey + kn*yN + sa*aX + g3*yO + aY*g2 + RO>>(uint(g5)%64)
	nt = 16777216
	RQ = RP + nt
	nu = 25
	RR = ex*yN + ey*kn + ko*aW + g2*aX + g3*r9 + aY*yO + RQ>>(uint(nu)%64)
	RS = RR + g4
	nv = 4227858432
	anZ = RR - RS&nv
	*(*uint32)(unsafe.Add(a, uint32(s)+24)) = uint32(anZ)
	RT = base.I64_extend_i32_s(Ev)
	yQ = base.I64_extend_i32_s(uF * Ey)
	yR = base.I64_extend_i32_s(Et << (uint(di) % 32))
	RU = base.I64_extend_i32_s(Ew)
	RV = base.I64_extend_i32_s(uE*uG)*sa + RU*RU + yQ*yR + ex*ns + g3*kn + aW*aY
	RW = RV + g4
	RX = ko*yQ + aX*RT + ey*ns + g3*ex + aY*nr + RW>>(uint(g5)%64)
	RY = RX + nt
	RZ = aX*nr + aW*RT + yQ*g2 + ko*ns + g3*yR + aY*ex + RY>>(uint(nu)%64)
	R0 = RZ + g4
	an0 = RZ - R0&nv
	*(*uint32)(unsafe.Add(a, uint32(s)+8)) = uint32(an0)
	R1 = kn*sa + ey*ex + aW*g2 + aX*yP + aY*r9 + RS>>(uint(g5)%64)
	R2 = R1 + nt
	nw = 4261412864
	an1 = R1 - R2&nw
	*(*uint32)(unsafe.Add(a, uint32(s)+28)) = uint32(an1)
	R3 = aX*yN + aW*nr + g2*ns + g3*ko + aY*ey + R0>>(uint(g5)%64)
	R4 = R3 + nt
	an2 = R3 - R4&nw
	*(*uint32)(unsafe.Add(a, uint32(s)+12)) = uint32(an2)
	R5 = base.I64_extend_i32_s(Ez)
	R6 = g2*kn + ey*ey + ex*ko + aW*yO + aX*r9 + aY*R5 + R2>>(uint(nu)%64)
	R7 = R6 + g4
	an3 = R6 - R7&nv
	*(*uint32)(unsafe.Add(a, uint32(s)+32)) = uint32(an3)
	R8 = -67108864
	R9 = RN - RO&R8 + R4>>(uint(nu)%64)
	Sa = R9 + g4
	an4 = RP - RQ&nw + int64(uint64(Sa)>>(uint(g5)%64))
	*(*uint32)(unsafe.Add(a, uint32(s)+20)) = uint32(an4)
	an5 = R9 - Sa&nv
	*(*uint32)(unsafe.Add(a, uint32(s)+16)) = uint32(an5)
	Sb = ex*g2 + sa*yR + kn*yP + aW*r9 + aX*R5 + R7>>(uint(g5)%64)
	Sc = Sb + nt
	an6 = Sb - Sc&nw
	*(*uint32)(unsafe.Add(a, uint32(s)+36)) = uint32(an6)
	Sd = RV - RW&R8 + Sc>>(uint(nu)%64)*19
	Se = Sd + g4
	an7 = RX - RY&nw + int64(uint64(Se)>>(uint(g5)%64))
	*(*uint32)(unsafe.Add(a, uint32(s)+4)) = uint32(an7)
	an8 = Sd - Se&nv
	*(*uint32)(unsafe.Add(a, uint32(s))) = uint32(an8)
	t = b + 48
	EA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dj = 1
	ez = base.I64_extend_i32_s(EA << (uint(dj) % 32))
	yS = base.I64_extend_i32_s(EA)
	EB = *(*int32)(unsafe.Add(a, uint32(t)+16))
	eA = base.I64_extend_i32_s(EB)
	EC = *(*int32)(unsafe.Add(a, uint32(t)+8))
	kp = base.I64_extend_i32_s(EC << (uint(dj) % 32))
	uI = *(*int32)(unsafe.Add(a, uint32(t)+20))
	kq = base.I64_extend_i32_s(uI << (uint(dj) % 32))
	ED = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aZ = base.I64_extend_i32_s(ED << (uint(dj) % 32))
	uJ = *(*int32)(unsafe.Add(a, uint32(t)+24))
	g6 = base.I64_extend_i32_s(uJ)
	EE = *(*int32)(unsafe.Add(a, uint32(t)))
	a0 = base.I64_extend_i32_s(EE << (uint(dj) % 32))
	EF = *(*int32)(unsafe.Add(a, uint32(t)+32))
	EG = 19
	g7 = base.I64_extend_i32_s(EF * EG)
	sb = base.I64_extend_i32_s(EF)
	EH = *(*int32)(unsafe.Add(a, uint32(t)+36))
	uK = 38
	a1 = base.I64_extend_i32_s(EH * uK)
	uL = *(*int32)(unsafe.Add(a, uint32(t)+28))
	yT = base.I64_extend_i32_s(uL << (uint(dj) % 32))
	sc = base.I64_extend_i32_s(uI)
	nx = base.I64_extend_i32_s(EC)
	ny = base.I64_extend_i32_s(uL * uK)
	yU = base.I64_extend_i32_s(uL)
	Sf = aZ*ez + nx*nx + a0*eA + ny*yU + g7*base.I64_extend_i32_s(uJ<<(uint(dj)%32)) + a1*kq
	g8 = 33554432
	Sg = Sf + g8
	g9 = 26
	Sh = aZ*eA + kp*yS + sc*a0 + g7*yT + a1*g6 + Sg>>(uint(g9)%64)
	nz = 16777216
	Si = Sh + nz
	nA = 25
	Sj = ez*yS + eA*kp + kq*aZ + g6*a0 + g7*sb + a1*yT + Si>>(uint(nA)%64)
	Sk = Sj + g8
	nB = 4227858432
	an9 = Sj - Sk&nB
	*(*uint32)(unsafe.Add(a, uint32(t)+24)) = uint32(an9)
	Sl = base.I64_extend_i32_s(ED)
	yV = base.I64_extend_i32_s(uJ * EG)
	yW = base.I64_extend_i32_s(EB << (uint(dj) % 32))
	Sm = base.I64_extend_i32_s(EE)
	Sn = base.I64_extend_i32_s(uI*uK)*sc + Sm*Sm + yV*yW + ez*ny + g7*kp + aZ*a1
	So = Sn + g8
	Sp = kq*yV + a0*Sl + eA*ny + g7*ez + a1*nx + So>>(uint(g9)%64)
	Sq = Sp + nz
	Sr = a0*nx + aZ*Sl + yV*g6 + kq*ny + g7*yW + a1*ez + Sq>>(uint(nA)%64)
	Ss = Sr + g8
	aoa = Sr - Ss&nB
	*(*uint32)(unsafe.Add(a, uint32(t)+8)) = uint32(aoa)
	St = kp*sc + eA*ez + aZ*g6 + a0*yU + a1*sb + Sk>>(uint(g9)%64)
	Su = St + nz
	nC = 4261412864
	aob = St - Su&nC
	*(*uint32)(unsafe.Add(a, uint32(t)+28)) = uint32(aob)
	Sv = a0*yS + aZ*nx + g6*ny + g7*kq + a1*eA + Ss>>(uint(g9)%64)
	Sw = Sv + nz
	aoc = Sv - Sw&nC
	*(*uint32)(unsafe.Add(a, uint32(t)+12)) = uint32(aoc)
	Sx = base.I64_extend_i32_s(EH)
	Sy = g6*kp + eA*eA + ez*kq + aZ*yT + a0*sb + a1*Sx + Su>>(uint(nA)%64)
	Sz = Sy + g8
	aod = Sy - Sz&nB
	*(*uint32)(unsafe.Add(a, uint32(t)+32)) = uint32(aod)
	SA = -67108864
	SB = Sf - Sg&SA + Sw>>(uint(nA)%64)
	SC = SB + g8
	aoe = Sh - Si&nC + int64(uint64(SC)>>(uint(g9)%64))
	*(*uint32)(unsafe.Add(a, uint32(t)+20)) = uint32(aoe)
	aof = SB - SC&nB
	*(*uint32)(unsafe.Add(a, uint32(t)+16)) = uint32(aof)
	SD = ez*g6 + sc*yW + kp*yU + aZ*sb + a0*Sx + Sz>>(uint(g9)%64)
	SE = SD + nz
	aog = SD - SE&nC
	*(*uint32)(unsafe.Add(a, uint32(t)+36)) = uint32(aog)
	SF = Sn - So&SA + SE>>(uint(nA)%64)*19
	SG = SF + g8
	aoh = Sp - Sq&nC + int64(uint64(SG)>>(uint(g9)%64))
	*(*uint32)(unsafe.Add(a, uint32(t)+4)) = uint32(aoh)
	aoi = SF - SG&nB
	*(*uint32)(unsafe.Add(a, uint32(t))) = uint32(aoi)
	N = b + 48
	Fn15331(m, N, N, b+96)
	a = m.M
	EI = *(*int32)(unsafe.Add(a, uint32(N)+12))
	dk = 1
	eB = base.I64_extend_i32_s(EI << (uint(dk) % 32))
	yX = base.I64_extend_i32_s(EI)
	EJ = *(*int32)(unsafe.Add(a, uint32(N)+16))
	eC = base.I64_extend_i32_s(EJ)
	EK = *(*int32)(unsafe.Add(a, uint32(N)+8))
	kr = base.I64_extend_i32_s(EK << (uint(dk) % 32))
	uM = *(*int32)(unsafe.Add(a, uint32(N)+20))
	ks = base.I64_extend_i32_s(uM << (uint(dk) % 32))
	EL = *(*int32)(unsafe.Add(a, uint32(N)+4))
	a2 = base.I64_extend_i32_s(EL << (uint(dk) % 32))
	uN = *(*int32)(unsafe.Add(a, uint32(N)+24))
	ha = base.I64_extend_i32_s(uN)
	EM = *(*int32)(unsafe.Add(a, uint32(N)))
	a3 = base.I64_extend_i32_s(EM << (uint(dk) % 32))
	EN = *(*int32)(unsafe.Add(a, uint32(N)+32))
	EO = 19
	hb = base.I64_extend_i32_s(EN * EO)
	sd = base.I64_extend_i32_s(EN)
	EP = *(*int32)(unsafe.Add(a, uint32(N)+36))
	uO = 38
	a4 = base.I64_extend_i32_s(EP * uO)
	uP = *(*int32)(unsafe.Add(a, uint32(N)+28))
	yY = base.I64_extend_i32_s(uP << (uint(dk) % 32))
	se = base.I64_extend_i32_s(uM)
	nD = base.I64_extend_i32_s(EK)
	nE = base.I64_extend_i32_s(uP * uO)
	yZ = base.I64_extend_i32_s(uP)
	SH = a2*eB + nD*nD + a3*eC + nE*yZ + hb*base.I64_extend_i32_s(uN<<(uint(dk)%32)) + a4*ks
	hc = 33554432
	SI = SH + hc
	hd = 26
	SJ = a2*eC + kr*yX + se*a3 + hb*yY + a4*ha + SI>>(uint(hd)%64)
	nF = 16777216
	SK = SJ + nF
	nG = 25
	SL = eB*yX + eC*kr + ks*a2 + ha*a3 + hb*sd + a4*yY + SK>>(uint(nG)%64)
	SM = SL + hc
	nH = 4227858432
	aoj = SL - SM&nH
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(aoj)
	SN = base.I64_extend_i32_s(EL)
	y0 = base.I64_extend_i32_s(uN * EO)
	y1 = base.I64_extend_i32_s(EJ << (uint(dk) % 32))
	SO = base.I64_extend_i32_s(EM)
	SP = base.I64_extend_i32_s(uM*uO)*se + SO*SO + y0*y1 + eB*nE + hb*kr + a2*a4
	SQ = SP + hc
	SR = ks*y0 + a3*SN + eC*nE + hb*eB + a4*nD + SQ>>(uint(hd)%64)
	SS = SR + nF
	ST = a3*nD + a2*SN + y0*ha + ks*nE + hb*y1 + a4*eB + SS>>(uint(nG)%64)
	SU = ST + hc
	aok = ST - SU&nH
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(aok)
	SV = kr*se + eC*eB + a2*ha + a3*yZ + a4*sd + SM>>(uint(hd)%64)
	SW = SV + nF
	nI = 4261412864
	aol = SV - SW&nI
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(aol)
	SX = a3*yX + a2*nD + ha*nE + hb*ks + a4*eC + SU>>(uint(hd)%64)
	SY = SX + nF
	aom = SX - SY&nI
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(aom)
	SZ = base.I64_extend_i32_s(EP)
	S0 = ha*kr + eC*eC + eB*ks + a2*yY + a3*sd + a4*SZ + SW>>(uint(nG)%64)
	S1 = S0 + hc
	aon = S0 - S1&nH
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(aon)
	S2 = -67108864
	S3 = SH - SI&S2 + SY>>(uint(nG)%64)
	S4 = S3 + hc
	aoo = SJ - SK&nI + int64(uint64(S4)>>(uint(hd)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(aoo)
	aop = S3 - S4&nH
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(aop)
	S5 = eB*ha + se*y1 + kr*yZ + a2*sd + a3*SZ + S1>>(uint(hd)%64)
	S6 = S5 + nF
	aoq = S5 - S6&nI
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(aoq)
	S7 = SP - SQ&S2 + S6>>(uint(nG)%64)*19
	S8 = S7 + hc
	aor = SR - SS&nI + int64(uint64(S8)>>(uint(hd)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(aor)
	aos = S7 - S8&nH
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(aos)
	EQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dl = 1
	eD = base.I64_extend_i32_s(EQ << (uint(dl) % 32))
	y2 = base.I64_extend_i32_s(EQ)
	ER = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eE = base.I64_extend_i32_s(ER)
	ES = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kt = base.I64_extend_i32_s(ES << (uint(dl) % 32))
	uQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ku = base.I64_extend_i32_s(uQ << (uint(dl) % 32))
	ET = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a5 = base.I64_extend_i32_s(ET << (uint(dl) % 32))
	uR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	he = base.I64_extend_i32_s(uR)
	EU = *(*int32)(unsafe.Add(a, uint32(b)))
	a6 = base.I64_extend_i32_s(EU << (uint(dl) % 32))
	EV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	EW = 19
	hf = base.I64_extend_i32_s(EV * EW)
	sf = base.I64_extend_i32_s(EV)
	EX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	uS = 38
	a7 = base.I64_extend_i32_s(EX * uS)
	uT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	y3 = base.I64_extend_i32_s(uT << (uint(dl) % 32))
	sg = base.I64_extend_i32_s(uQ)
	nJ = base.I64_extend_i32_s(ES)
	nK = base.I64_extend_i32_s(uT * uS)
	y4 = base.I64_extend_i32_s(uT)
	S9 = a5*eD + nJ*nJ + a6*eE + nK*y4 + hf*base.I64_extend_i32_s(uR<<(uint(dl)%32)) + a7*ku
	hg = 33554432
	Ta = S9 + hg
	hh = 26
	Tb = a5*eE + kt*y2 + sg*a6 + hf*y3 + a7*he + Ta>>(uint(hh)%64)
	nL = 16777216
	Tc = Tb + nL
	nM = 25
	Td = eD*y2 + eE*kt + ku*a5 + he*a6 + hf*sf + a7*y3 + Tc>>(uint(nM)%64)
	Te = Td + hg
	nN = 4227858432
	aot = Td - Te&nN
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(aot)
	Tf = base.I64_extend_i32_s(ET)
	y5 = base.I64_extend_i32_s(uR * EW)
	y6 = base.I64_extend_i32_s(ER << (uint(dl) % 32))
	Tg = base.I64_extend_i32_s(EU)
	Th = base.I64_extend_i32_s(uQ*uS)*sg + Tg*Tg + y5*y6 + eD*nK + hf*kt + a5*a7
	Ti = Th + hg
	Tj = ku*y5 + a6*Tf + eE*nK + hf*eD + a7*nJ + Ti>>(uint(hh)%64)
	Tk = Tj + nL
	Tl = a6*nJ + a5*Tf + y5*he + ku*nK + hf*y6 + a7*eD + Tk>>(uint(nM)%64)
	Tm = Tl + hg
	aou = Tl - Tm&nN
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(aou)
	Tn = kt*sg + eE*eD + a5*he + a6*y4 + a7*sf + Te>>(uint(hh)%64)
	To = Tn + nL
	nO = 4261412864
	aov = Tn - To&nO
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(aov)
	Tp = a6*y2 + a5*nJ + he*nK + hf*ku + a7*eE + Tm>>(uint(hh)%64)
	Tq = Tp + nL
	aow = Tp - Tq&nO
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(aow)
	Tr = base.I64_extend_i32_s(EX)
	Ts = he*kt + eE*eE + eD*ku + a5*y3 + a6*sf + a7*Tr + To>>(uint(nM)%64)
	Tt = Ts + hg
	aox = Ts - Tt&nN
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(aox)
	Tu = -67108864
	Tv = S9 - Ta&Tu + Tq>>(uint(nM)%64)
	Tw = Tv + hg
	aoy = Tb - Tc&nO + int64(uint64(Tw)>>(uint(hh)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(aoy)
	aoz = Tv - Tw&nN
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(aoz)
	Tx = eD*he + sg*y6 + kt*y4 + a5*sf + a6*Tr + Tt>>(uint(hh)%64)
	Ty = Tx + nL
	aoA = Tx - Ty&nO
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(aoA)
	Tz = Th - Ti&Tu + Ty>>(uint(nM)%64)*19
	TA = Tz + hg
	aoB = Tj - Tk&nO + int64(uint64(TA)>>(uint(hh)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(aoB)
	aoC = Tz - TA&nN
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(aoC)
	EY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dm = 1
	eF = base.I64_extend_i32_s(EY << (uint(dm) % 32))
	y7 = base.I64_extend_i32_s(EY)
	EZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eG = base.I64_extend_i32_s(EZ)
	E0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kv = base.I64_extend_i32_s(E0 << (uint(dm) % 32))
	uU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kw = base.I64_extend_i32_s(uU << (uint(dm) % 32))
	E1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a8 = base.I64_extend_i32_s(E1 << (uint(dm) % 32))
	uV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hi = base.I64_extend_i32_s(uV)
	E2 = *(*int32)(unsafe.Add(a, uint32(b)))
	a9 = base.I64_extend_i32_s(E2 << (uint(dm) % 32))
	E3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	E4 = 19
	hj = base.I64_extend_i32_s(E3 * E4)
	sh = base.I64_extend_i32_s(E3)
	E5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	uW = 38
	ba = base.I64_extend_i32_s(E5 * uW)
	uX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	y8 = base.I64_extend_i32_s(uX << (uint(dm) % 32))
	si = base.I64_extend_i32_s(uU)
	nP = base.I64_extend_i32_s(E0)
	nQ = base.I64_extend_i32_s(uX * uW)
	y9 = base.I64_extend_i32_s(uX)
	TB = a8*eF + nP*nP + a9*eG + nQ*y9 + hj*base.I64_extend_i32_s(uV<<(uint(dm)%32)) + ba*kw
	hk = 33554432
	TC = TB + hk
	hl = 26
	TD = a8*eG + kv*y7 + si*a9 + hj*y8 + ba*hi + TC>>(uint(hl)%64)
	nR = 16777216
	TE = TD + nR
	nS = 25
	TF = eF*y7 + eG*kv + kw*a8 + hi*a9 + hj*sh + ba*y8 + TE>>(uint(nS)%64)
	TG = TF + hk
	nT = 4227858432
	aoD = TF - TG&nT
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(aoD)
	TH = base.I64_extend_i32_s(E1)
	za = base.I64_extend_i32_s(uV * E4)
	zb = base.I64_extend_i32_s(EZ << (uint(dm) % 32))
	TI = base.I64_extend_i32_s(E2)
	TJ = base.I64_extend_i32_s(uU*uW)*si + TI*TI + za*zb + eF*nQ + hj*kv + a8*ba
	TK = TJ + hk
	TL = kw*za + a9*TH + eG*nQ + hj*eF + ba*nP + TK>>(uint(hl)%64)
	TM = TL + nR
	TN = a9*nP + a8*TH + za*hi + kw*nQ + hj*zb + ba*eF + TM>>(uint(nS)%64)
	TO = TN + hk
	aoE = TN - TO&nT
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(aoE)
	TP = kv*si + eG*eF + a8*hi + a9*y9 + ba*sh + TG>>(uint(hl)%64)
	TQ = TP + nR
	nU = 4261412864
	aoF = TP - TQ&nU
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(aoF)
	TR = a9*y7 + a8*nP + hi*nQ + hj*kw + ba*eG + TO>>(uint(hl)%64)
	TS = TR + nR
	aoG = TR - TS&nU
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(aoG)
	TT = base.I64_extend_i32_s(E5)
	TU = hi*kv + eG*eG + eF*kw + a8*y8 + a9*sh + ba*TT + TQ>>(uint(nS)%64)
	TV = TU + hk
	aoH = TU - TV&nT
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(aoH)
	TW = -67108864
	TX = TB - TC&TW + TS>>(uint(nS)%64)
	TY = TX + hk
	aoI = TD - TE&nU + int64(uint64(TY)>>(uint(hl)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(aoI)
	aoJ = TX - TY&nT
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(aoJ)
	TZ = eF*hi + si*zb + kv*y9 + a8*sh + a9*TT + TV>>(uint(hl)%64)
	T0 = TZ + nR
	aoK = TZ - T0&nU
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(aoK)
	T1 = TJ - TK&TW + T0>>(uint(nS)%64)*19
	T2 = T1 + hk
	aoL = TL - TM&nU + int64(uint64(T2)>>(uint(hl)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(aoL)
	aoM = T1 - T2&nT
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(aoM)
	E6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dn = 1
	eH = base.I64_extend_i32_s(E6 << (uint(dn) % 32))
	zc = base.I64_extend_i32_s(E6)
	E7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eI = base.I64_extend_i32_s(E7)
	E8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kx = base.I64_extend_i32_s(E8 << (uint(dn) % 32))
	uY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ky = base.I64_extend_i32_s(uY << (uint(dn) % 32))
	E9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bb = base.I64_extend_i32_s(E9 << (uint(dn) % 32))
	uZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hm = base.I64_extend_i32_s(uZ)
	Fa = *(*int32)(unsafe.Add(a, uint32(b)))
	bc = base.I64_extend_i32_s(Fa << (uint(dn) % 32))
	Fb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fc = 19
	hn = base.I64_extend_i32_s(Fb * Fc)
	sj = base.I64_extend_i32_s(Fb)
	Fd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	u0 = 38
	bd = base.I64_extend_i32_s(Fd * u0)
	u1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	zd = base.I64_extend_i32_s(u1 << (uint(dn) % 32))
	sk = base.I64_extend_i32_s(uY)
	nV = base.I64_extend_i32_s(E8)
	nW = base.I64_extend_i32_s(u1 * u0)
	ze = base.I64_extend_i32_s(u1)
	T3 = bb*eH + nV*nV + bc*eI + nW*ze + hn*base.I64_extend_i32_s(uZ<<(uint(dn)%32)) + bd*ky
	ho = 33554432
	T4 = T3 + ho
	hp = 26
	T5 = bb*eI + kx*zc + sk*bc + hn*zd + bd*hm + T4>>(uint(hp)%64)
	nX = 16777216
	T6 = T5 + nX
	nY = 25
	T7 = eH*zc + eI*kx + ky*bb + hm*bc + hn*sj + bd*zd + T6>>(uint(nY)%64)
	T8 = T7 + ho
	nZ = 4227858432
	aoN = T7 - T8&nZ
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(aoN)
	T9 = base.I64_extend_i32_s(E9)
	zf = base.I64_extend_i32_s(uZ * Fc)
	zg = base.I64_extend_i32_s(E7 << (uint(dn) % 32))
	Ua = base.I64_extend_i32_s(Fa)
	Ub = base.I64_extend_i32_s(uY*u0)*sk + Ua*Ua + zf*zg + eH*nW + hn*kx + bb*bd
	Uc = Ub + ho
	Ud = ky*zf + bc*T9 + eI*nW + hn*eH + bd*nV + Uc>>(uint(hp)%64)
	Ue = Ud + nX
	Uf = bc*nV + bb*T9 + zf*hm + ky*nW + hn*zg + bd*eH + Ue>>(uint(nY)%64)
	Ug = Uf + ho
	aoO = Uf - Ug&nZ
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(aoO)
	Uh = kx*sk + eI*eH + bb*hm + bc*ze + bd*sj + T8>>(uint(hp)%64)
	Ui = Uh + nX
	n0 = 4261412864
	aoP = Uh - Ui&n0
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(aoP)
	Uj = bc*zc + bb*nV + hm*nW + hn*ky + bd*eI + Ug>>(uint(hp)%64)
	Uk = Uj + nX
	aoQ = Uj - Uk&n0
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(aoQ)
	Ul = base.I64_extend_i32_s(Fd)
	Um = hm*kx + eI*eI + eH*ky + bb*zd + bc*sj + bd*Ul + Ui>>(uint(nY)%64)
	Un = Um + ho
	aoR = Um - Un&nZ
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(aoR)
	Uo = -67108864
	Up = T3 - T4&Uo + Uk>>(uint(nY)%64)
	Uq = Up + ho
	aoS = T5 - T6&n0 + int64(uint64(Uq)>>(uint(hp)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(aoS)
	aoT = Up - Uq&nZ
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(aoT)
	Ur = eH*hm + sk*zg + kx*ze + bb*sj + bc*Ul + Un>>(uint(hp)%64)
	Us = Ur + nX
	aoU = Ur - Us&n0
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(aoU)
	Ut = Ub - Uc&Uo + Us>>(uint(nY)%64)*19
	Uu = Ut + ho
	aoV = Ud - Ue&n0 + int64(uint64(Uu)>>(uint(hp)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(aoV)
	aoW = Ut - Uu&nZ
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(aoW)
	Fe = *(*int32)(unsafe.Add(a, uint32(b)+12))
	do = 1
	eJ = base.I64_extend_i32_s(Fe << (uint(do) % 32))
	zh = base.I64_extend_i32_s(Fe)
	Ff = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eK = base.I64_extend_i32_s(Ff)
	Fg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kz = base.I64_extend_i32_s(Fg << (uint(do) % 32))
	u2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kA = base.I64_extend_i32_s(u2 << (uint(do) % 32))
	Fh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	be = base.I64_extend_i32_s(Fh << (uint(do) % 32))
	u3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hq = base.I64_extend_i32_s(u3)
	Fi = *(*int32)(unsafe.Add(a, uint32(b)))
	bf = base.I64_extend_i32_s(Fi << (uint(do) % 32))
	Fj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fk = 19
	hr = base.I64_extend_i32_s(Fj * Fk)
	sl = base.I64_extend_i32_s(Fj)
	Fl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	u4 = 38
	bg = base.I64_extend_i32_s(Fl * u4)
	u5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	zi = base.I64_extend_i32_s(u5 << (uint(do) % 32))
	sm = base.I64_extend_i32_s(u2)
	n1 = base.I64_extend_i32_s(Fg)
	n2 = base.I64_extend_i32_s(u5 * u4)
	zj = base.I64_extend_i32_s(u5)
	Uv = be*eJ + n1*n1 + bf*eK + n2*zj + hr*base.I64_extend_i32_s(u3<<(uint(do)%32)) + bg*kA
	hs = 33554432
	Uw = Uv + hs
	ht = 26
	Ux = be*eK + kz*zh + sm*bf + hr*zi + bg*hq + Uw>>(uint(ht)%64)
	n3 = 16777216
	Uy = Ux + n3
	n4 = 25
	Uz = eJ*zh + eK*kz + kA*be + hq*bf + hr*sl + bg*zi + Uy>>(uint(n4)%64)
	UA = Uz + hs
	n5 = 4227858432
	aoX = Uz - UA&n5
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(aoX)
	UB = base.I64_extend_i32_s(Fh)
	zk = base.I64_extend_i32_s(u3 * Fk)
	zl = base.I64_extend_i32_s(Ff << (uint(do) % 32))
	UC = base.I64_extend_i32_s(Fi)
	UD = base.I64_extend_i32_s(u2*u4)*sm + UC*UC + zk*zl + eJ*n2 + hr*kz + be*bg
	UE = UD + hs
	UF = kA*zk + bf*UB + eK*n2 + hr*eJ + bg*n1 + UE>>(uint(ht)%64)
	UG = UF + n3
	UH = bf*n1 + be*UB + zk*hq + kA*n2 + hr*zl + bg*eJ + UG>>(uint(n4)%64)
	UI = UH + hs
	aoY = UH - UI&n5
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(aoY)
	UJ = kz*sm + eK*eJ + be*hq + bf*zj + bg*sl + UA>>(uint(ht)%64)
	UK = UJ + n3
	n6 = 4261412864
	aoZ = UJ - UK&n6
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(aoZ)
	UL = bf*zh + be*n1 + hq*n2 + hr*kA + bg*eK + UI>>(uint(ht)%64)
	UM = UL + n3
	ao0 = UL - UM&n6
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(ao0)
	UN = base.I64_extend_i32_s(Fl)
	UO = hq*kz + eK*eK + eJ*kA + be*zi + bf*sl + bg*UN + UK>>(uint(n4)%64)
	UP = UO + hs
	ao1 = UO - UP&n5
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(ao1)
	UQ = -67108864
	UR = Uv - Uw&UQ + UM>>(uint(n4)%64)
	US = UR + hs
	ao2 = Ux - Uy&n6 + int64(uint64(US)>>(uint(ht)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(ao2)
	ao3 = UR - US&n5
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(ao3)
	UT = eJ*hq + sm*zl + kz*zj + be*sl + bf*UN + UP>>(uint(ht)%64)
	UU = UT + n3
	ao4 = UT - UU&n6
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(ao4)
	UV = UD - UE&UQ + UU>>(uint(n4)%64)*19
	UW = UV + hs
	ao5 = UF - UG&n6 + int64(uint64(UW)>>(uint(ht)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(ao5)
	ao6 = UV - UW&n5
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(ao6)
	Fm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dp = 1
	eL = base.I64_extend_i32_s(Fm << (uint(dp) % 32))
	zm = base.I64_extend_i32_s(Fm)
	Fn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eM = base.I64_extend_i32_s(Fn)
	Fo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kB = base.I64_extend_i32_s(Fo << (uint(dp) % 32))
	u6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kC = base.I64_extend_i32_s(u6 << (uint(dp) % 32))
	Fp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bh = base.I64_extend_i32_s(Fp << (uint(dp) % 32))
	u7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hu = base.I64_extend_i32_s(u7)
	Fq = *(*int32)(unsafe.Add(a, uint32(b)))
	bi = base.I64_extend_i32_s(Fq << (uint(dp) % 32))
	Fr = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fs = 19
	hv = base.I64_extend_i32_s(Fr * Fs)
	sn = base.I64_extend_i32_s(Fr)
	Ft = *(*int32)(unsafe.Add(a, uint32(b)+36))
	u8 = 38
	bj = base.I64_extend_i32_s(Ft * u8)
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	zn = base.I64_extend_i32_s(u9 << (uint(dp) % 32))
	so = base.I64_extend_i32_s(u6)
	n7 = base.I64_extend_i32_s(Fo)
	n8 = base.I64_extend_i32_s(u9 * u8)
	zo = base.I64_extend_i32_s(u9)
	UX = bh*eL + n7*n7 + bi*eM + n8*zo + hv*base.I64_extend_i32_s(u7<<(uint(dp)%32)) + bj*kC
	hw = 33554432
	UY = UX + hw
	hx = 26
	UZ = bh*eM + kB*zm + so*bi + hv*zn + bj*hu + UY>>(uint(hx)%64)
	n9 = 16777216
	U0 = UZ + n9
	oa = 25
	U1 = eL*zm + eM*kB + kC*bh + hu*bi + hv*sn + bj*zn + U0>>(uint(oa)%64)
	U2 = U1 + hw
	ob = 4227858432
	ao7 = U1 - U2&ob
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(ao7)
	U3 = base.I64_extend_i32_s(Fp)
	zp = base.I64_extend_i32_s(u7 * Fs)
	zq = base.I64_extend_i32_s(Fn << (uint(dp) % 32))
	U4 = base.I64_extend_i32_s(Fq)
	U5 = base.I64_extend_i32_s(u6*u8)*so + U4*U4 + zp*zq + eL*n8 + hv*kB + bh*bj
	U6 = U5 + hw
	U7 = kC*zp + bi*U3 + eM*n8 + hv*eL + bj*n7 + U6>>(uint(hx)%64)
	U8 = U7 + n9
	U9 = bi*n7 + bh*U3 + zp*hu + kC*n8 + hv*zq + bj*eL + U8>>(uint(oa)%64)
	Va = U9 + hw
	ao8 = U9 - Va&ob
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(ao8)
	Vb = kB*so + eM*eL + bh*hu + bi*zo + bj*sn + U2>>(uint(hx)%64)
	Vc = Vb + n9
	oc = 4261412864
	ao9 = Vb - Vc&oc
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(ao9)
	Vd = bi*zm + bh*n7 + hu*n8 + hv*kC + bj*eM + Va>>(uint(hx)%64)
	Ve = Vd + n9
	apa = Vd - Ve&oc
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(apa)
	Vf = base.I64_extend_i32_s(Ft)
	Vg = hu*kB + eM*eM + eL*kC + bh*zn + bi*sn + bj*Vf + Vc>>(uint(oa)%64)
	Vh = Vg + hw
	apb = Vg - Vh&ob
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(apb)
	Vi = -67108864
	Vj = UX - UY&Vi + Ve>>(uint(oa)%64)
	Vk = Vj + hw
	apc = UZ - U0&oc + int64(uint64(Vk)>>(uint(hx)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(apc)
	apd = Vj - Vk&ob
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(apd)
	Vl = eL*hu + so*zq + kB*zo + bh*sn + bi*Vf + Vh>>(uint(hx)%64)
	Vm = Vl + n9
	ape = Vl - Vm&oc
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(ape)
	Vn = U5 - U6&Vi + Vm>>(uint(oa)%64)*19
	Vo = Vn + hw
	apf = U7 - U8&oc + int64(uint64(Vo)>>(uint(hx)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(apf)
	apg = Vn - Vo&ob
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(apg)
	Fu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dq = 1
	eN = base.I64_extend_i32_s(Fu << (uint(dq) % 32))
	zr = base.I64_extend_i32_s(Fu)
	Fv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eO = base.I64_extend_i32_s(Fv)
	Fw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kD = base.I64_extend_i32_s(Fw << (uint(dq) % 32))
	va = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kE = base.I64_extend_i32_s(va << (uint(dq) % 32))
	Fx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bk = base.I64_extend_i32_s(Fx << (uint(dq) % 32))
	vb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hy = base.I64_extend_i32_s(vb)
	Fy = *(*int32)(unsafe.Add(a, uint32(b)))
	bl = base.I64_extend_i32_s(Fy << (uint(dq) % 32))
	Fz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	FA = 19
	hz = base.I64_extend_i32_s(Fz * FA)
	sp = base.I64_extend_i32_s(Fz)
	FB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	vc = 38
	bm = base.I64_extend_i32_s(FB * vc)
	vd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	zs = base.I64_extend_i32_s(vd << (uint(dq) % 32))
	sq = base.I64_extend_i32_s(va)
	od = base.I64_extend_i32_s(Fw)
	oe = base.I64_extend_i32_s(vd * vc)
	zt = base.I64_extend_i32_s(vd)
	Vp = bk*eN + od*od + bl*eO + oe*zt + hz*base.I64_extend_i32_s(vb<<(uint(dq)%32)) + bm*kE
	hA = 33554432
	Vq = Vp + hA
	hB = 26
	Vr = bk*eO + kD*zr + sq*bl + hz*zs + bm*hy + Vq>>(uint(hB)%64)
	of = 16777216
	Vs = Vr + of
	og = 25
	Vt = eN*zr + eO*kD + kE*bk + hy*bl + hz*sp + bm*zs + Vs>>(uint(og)%64)
	Vu = Vt + hA
	oh = 4227858432
	aph = Vt - Vu&oh
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(aph)
	Vv = base.I64_extend_i32_s(Fx)
	zu = base.I64_extend_i32_s(vb * FA)
	zv = base.I64_extend_i32_s(Fv << (uint(dq) % 32))
	Vw = base.I64_extend_i32_s(Fy)
	Vx = base.I64_extend_i32_s(va*vc)*sq + Vw*Vw + zu*zv + eN*oe + hz*kD + bk*bm
	Vy = Vx + hA
	Vz = kE*zu + bl*Vv + eO*oe + hz*eN + bm*od + Vy>>(uint(hB)%64)
	VA = Vz + of
	VB = bl*od + bk*Vv + zu*hy + kE*oe + hz*zv + bm*eN + VA>>(uint(og)%64)
	VC = VB + hA
	api = VB - VC&oh
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(api)
	VD = kD*sq + eO*eN + bk*hy + bl*zt + bm*sp + Vu>>(uint(hB)%64)
	VE = VD + of
	oi = 4261412864
	apj = VD - VE&oi
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(apj)
	VF = bl*zr + bk*od + hy*oe + hz*kE + bm*eO + VC>>(uint(hB)%64)
	VG = VF + of
	apk = VF - VG&oi
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(apk)
	VH = base.I64_extend_i32_s(FB)
	VI = hy*kD + eO*eO + eN*kE + bk*zs + bl*sp + bm*VH + VE>>(uint(og)%64)
	VJ = VI + hA
	apl = VI - VJ&oh
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(apl)
	VK = -67108864
	VL = Vp - Vq&VK + VG>>(uint(og)%64)
	VM = VL + hA
	apm = Vr - Vs&oi + int64(uint64(VM)>>(uint(hB)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(apm)
	apn = VL - VM&oh
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(apn)
	VN = eN*hy + sq*zv + kD*zt + bk*sp + bl*VH + VJ>>(uint(hB)%64)
	VO = VN + of
	apo = VN - VO&oi
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(apo)
	VP = Vx - Vy&VK + VO>>(uint(og)%64)*19
	VQ = VP + hA
	app = Vz - VA&oi + int64(uint64(VQ)>>(uint(hB)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(app)
	apq = VP - VQ&oh
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(apq)
	FC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dr = 1
	eP = base.I64_extend_i32_s(FC << (uint(dr) % 32))
	zw = base.I64_extend_i32_s(FC)
	FD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eQ = base.I64_extend_i32_s(FD)
	FE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kF = base.I64_extend_i32_s(FE << (uint(dr) % 32))
	ve = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kG = base.I64_extend_i32_s(ve << (uint(dr) % 32))
	FF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bn = base.I64_extend_i32_s(FF << (uint(dr) % 32))
	vf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hC = base.I64_extend_i32_s(vf)
	FG = *(*int32)(unsafe.Add(a, uint32(b)))
	bo = base.I64_extend_i32_s(FG << (uint(dr) % 32))
	FH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	FI = 19
	hD = base.I64_extend_i32_s(FH * FI)
	sr = base.I64_extend_i32_s(FH)
	FJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	vg = 38
	bp = base.I64_extend_i32_s(FJ * vg)
	vh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	zx = base.I64_extend_i32_s(vh << (uint(dr) % 32))
	ss = base.I64_extend_i32_s(ve)
	oj = base.I64_extend_i32_s(FE)
	ok = base.I64_extend_i32_s(vh * vg)
	zy = base.I64_extend_i32_s(vh)
	VR = bn*eP + oj*oj + bo*eQ + ok*zy + hD*base.I64_extend_i32_s(vf<<(uint(dr)%32)) + bp*kG
	hE = 33554432
	VS = VR + hE
	hF = 26
	VT = bn*eQ + kF*zw + ss*bo + hD*zx + bp*hC + VS>>(uint(hF)%64)
	ol = 16777216
	VU = VT + ol
	om = 25
	VV = eP*zw + eQ*kF + kG*bn + hC*bo + hD*sr + bp*zx + VU>>(uint(om)%64)
	VW = VV + hE
	on = 4227858432
	apr = VV - VW&on
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(apr)
	VX = base.I64_extend_i32_s(FF)
	zz = base.I64_extend_i32_s(vf * FI)
	zA = base.I64_extend_i32_s(FD << (uint(dr) % 32))
	VY = base.I64_extend_i32_s(FG)
	VZ = base.I64_extend_i32_s(ve*vg)*ss + VY*VY + zz*zA + eP*ok + hD*kF + bn*bp
	V0 = VZ + hE
	V1 = kG*zz + bo*VX + eQ*ok + hD*eP + bp*oj + V0>>(uint(hF)%64)
	V2 = V1 + ol
	V3 = bo*oj + bn*VX + zz*hC + kG*ok + hD*zA + bp*eP + V2>>(uint(om)%64)
	V4 = V3 + hE
	aps = V3 - V4&on
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(aps)
	V5 = kF*ss + eQ*eP + bn*hC + bo*zy + bp*sr + VW>>(uint(hF)%64)
	V6 = V5 + ol
	oo = 4261412864
	apt = V5 - V6&oo
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(apt)
	V7 = bo*zw + bn*oj + hC*ok + hD*kG + bp*eQ + V4>>(uint(hF)%64)
	V8 = V7 + ol
	apu = V7 - V8&oo
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(apu)
	V9 = base.I64_extend_i32_s(FJ)
	Wa = hC*kF + eQ*eQ + eP*kG + bn*zx + bo*sr + bp*V9 + V6>>(uint(om)%64)
	Wb = Wa + hE
	apv = Wa - Wb&on
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(apv)
	Wc = -67108864
	Wd = VR - VS&Wc + V8>>(uint(om)%64)
	We = Wd + hE
	apw = VT - VU&oo + int64(uint64(We)>>(uint(hF)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(apw)
	apx = Wd - We&on
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(apx)
	Wf = eP*hC + ss*zA + kF*zy + bn*sr + bo*V9 + Wb>>(uint(hF)%64)
	Wg = Wf + ol
	apy = Wf - Wg&oo
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(apy)
	Wh = VZ - V0&Wc + Wg>>(uint(om)%64)*19
	Wi = Wh + hE
	apz = V1 - V2&oo + int64(uint64(Wi)>>(uint(hF)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(apz)
	apA = Wh - Wi&on
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(apA)
	FK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ds = 1
	eR = base.I64_extend_i32_s(FK << (uint(ds) % 32))
	zB = base.I64_extend_i32_s(FK)
	FL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eS = base.I64_extend_i32_s(FL)
	FM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kH = base.I64_extend_i32_s(FM << (uint(ds) % 32))
	vi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kI = base.I64_extend_i32_s(vi << (uint(ds) % 32))
	FN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bq = base.I64_extend_i32_s(FN << (uint(ds) % 32))
	vj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hG = base.I64_extend_i32_s(vj)
	FO = *(*int32)(unsafe.Add(a, uint32(b)))
	br = base.I64_extend_i32_s(FO << (uint(ds) % 32))
	FP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	FQ = 19
	hH = base.I64_extend_i32_s(FP * FQ)
	st = base.I64_extend_i32_s(FP)
	FR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	vk = 38
	bs = base.I64_extend_i32_s(FR * vk)
	vl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	zC = base.I64_extend_i32_s(vl << (uint(ds) % 32))
	su = base.I64_extend_i32_s(vi)
	op = base.I64_extend_i32_s(FM)
	oq = base.I64_extend_i32_s(vl * vk)
	zD = base.I64_extend_i32_s(vl)
	Wj = bq*eR + op*op + br*eS + oq*zD + hH*base.I64_extend_i32_s(vj<<(uint(ds)%32)) + bs*kI
	hI = 33554432
	Wk = Wj + hI
	hJ = 26
	Wl = bq*eS + kH*zB + su*br + hH*zC + bs*hG + Wk>>(uint(hJ)%64)
	or = 16777216
	Wm = Wl + or
	os = 25
	Wn = eR*zB + eS*kH + kI*bq + hG*br + hH*st + bs*zC + Wm>>(uint(os)%64)
	Wo = Wn + hI
	ot = 4227858432
	apB = Wn - Wo&ot
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(apB)
	Wp = base.I64_extend_i32_s(FN)
	zE = base.I64_extend_i32_s(vj * FQ)
	zF = base.I64_extend_i32_s(FL << (uint(ds) % 32))
	Wq = base.I64_extend_i32_s(FO)
	Wr = base.I64_extend_i32_s(vi*vk)*su + Wq*Wq + zE*zF + eR*oq + hH*kH + bq*bs
	Ws = Wr + hI
	Wt = kI*zE + br*Wp + eS*oq + hH*eR + bs*op + Ws>>(uint(hJ)%64)
	Wu = Wt + or
	Wv = br*op + bq*Wp + zE*hG + kI*oq + hH*zF + bs*eR + Wu>>(uint(os)%64)
	Ww = Wv + hI
	apC = Wv - Ww&ot
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(apC)
	Wx = kH*su + eS*eR + bq*hG + br*zD + bs*st + Wo>>(uint(hJ)%64)
	Wy = Wx + or
	ou = 4261412864
	apD = Wx - Wy&ou
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(apD)
	Wz = br*zB + bq*op + hG*oq + hH*kI + bs*eS + Ww>>(uint(hJ)%64)
	WA = Wz + or
	apE = Wz - WA&ou
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(apE)
	WB = base.I64_extend_i32_s(FR)
	WC = hG*kH + eS*eS + eR*kI + bq*zC + br*st + bs*WB + Wy>>(uint(os)%64)
	WD = WC + hI
	apF = WC - WD&ot
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(apF)
	WE = -67108864
	WF = Wj - Wk&WE + WA>>(uint(os)%64)
	WG = WF + hI
	apG = Wl - Wm&ou + int64(uint64(WG)>>(uint(hJ)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(apG)
	apH = WF - WG&ot
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(apH)
	WH = eR*hG + su*zF + kH*zD + bq*st + br*WB + WD>>(uint(hJ)%64)
	WI = WH + or
	apI = WH - WI&ou
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(apI)
	WJ = Wr - Ws&WE + WI>>(uint(os)%64)*19
	WK = WJ + hI
	apJ = Wt - Wu&ou + int64(uint64(WK)>>(uint(hJ)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(apJ)
	apK = WJ - WK&ot
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(apK)
	FS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dt = 1
	eT = base.I64_extend_i32_s(FS << (uint(dt) % 32))
	zG = base.I64_extend_i32_s(FS)
	FT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eU = base.I64_extend_i32_s(FT)
	FU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kJ = base.I64_extend_i32_s(FU << (uint(dt) % 32))
	vm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kK = base.I64_extend_i32_s(vm << (uint(dt) % 32))
	FV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bt = base.I64_extend_i32_s(FV << (uint(dt) % 32))
	vn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hK = base.I64_extend_i32_s(vn)
	FW = *(*int32)(unsafe.Add(a, uint32(b)))
	bu = base.I64_extend_i32_s(FW << (uint(dt) % 32))
	FX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	FY = 19
	hL = base.I64_extend_i32_s(FX * FY)
	sv = base.I64_extend_i32_s(FX)
	FZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	vo = 38
	bv = base.I64_extend_i32_s(FZ * vo)
	vp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	zH = base.I64_extend_i32_s(vp << (uint(dt) % 32))
	sw = base.I64_extend_i32_s(vm)
	ov = base.I64_extend_i32_s(FU)
	ow = base.I64_extend_i32_s(vp * vo)
	zI = base.I64_extend_i32_s(vp)
	WL = bt*eT + ov*ov + bu*eU + ow*zI + hL*base.I64_extend_i32_s(vn<<(uint(dt)%32)) + bv*kK
	hM = 33554432
	WM = WL + hM
	hN = 26
	WN = bt*eU + kJ*zG + sw*bu + hL*zH + bv*hK + WM>>(uint(hN)%64)
	ox = 16777216
	WO = WN + ox
	oy = 25
	WP = eT*zG + eU*kJ + kK*bt + hK*bu + hL*sv + bv*zH + WO>>(uint(oy)%64)
	WQ = WP + hM
	oz = 4227858432
	apL = WP - WQ&oz
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(apL)
	WR = base.I64_extend_i32_s(FV)
	zJ = base.I64_extend_i32_s(vn * FY)
	zK = base.I64_extend_i32_s(FT << (uint(dt) % 32))
	WS = base.I64_extend_i32_s(FW)
	WT = base.I64_extend_i32_s(vm*vo)*sw + WS*WS + zJ*zK + eT*ow + hL*kJ + bt*bv
	WU = WT + hM
	WV = kK*zJ + bu*WR + eU*ow + hL*eT + bv*ov + WU>>(uint(hN)%64)
	WW = WV + ox
	WX = bu*ov + bt*WR + zJ*hK + kK*ow + hL*zK + bv*eT + WW>>(uint(oy)%64)
	WY = WX + hM
	apM = WX - WY&oz
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(apM)
	WZ = kJ*sw + eU*eT + bt*hK + bu*zI + bv*sv + WQ>>(uint(hN)%64)
	W0 = WZ + ox
	oA = 4261412864
	apN = WZ - W0&oA
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(apN)
	W1 = bu*zG + bt*ov + hK*ow + hL*kK + bv*eU + WY>>(uint(hN)%64)
	W2 = W1 + ox
	apO = W1 - W2&oA
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(apO)
	W3 = base.I64_extend_i32_s(FZ)
	W4 = hK*kJ + eU*eU + eT*kK + bt*zH + bu*sv + bv*W3 + W0>>(uint(oy)%64)
	W5 = W4 + hM
	apP = W4 - W5&oz
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(apP)
	W6 = -67108864
	W7 = WL - WM&W6 + W2>>(uint(oy)%64)
	W8 = W7 + hM
	apQ = WN - WO&oA + int64(uint64(W8)>>(uint(hN)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(apQ)
	apR = W7 - W8&oz
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(apR)
	W9 = eT*hK + sw*zK + kJ*zI + bt*sv + bu*W3 + W5>>(uint(hN)%64)
	Xa = W9 + ox
	apS = W9 - Xa&oA
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(apS)
	Xb = WT - WU&W6 + Xa>>(uint(oy)%64)*19
	Xc = Xb + hM
	apT = WV - WW&oA + int64(uint64(Xc)>>(uint(hN)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(apT)
	apU = Xb - Xc&oz
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(apU)
	F0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	du = 1
	eV = base.I64_extend_i32_s(F0 << (uint(du) % 32))
	zL = base.I64_extend_i32_s(F0)
	F1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eW = base.I64_extend_i32_s(F1)
	F2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kL = base.I64_extend_i32_s(F2 << (uint(du) % 32))
	vq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kM = base.I64_extend_i32_s(vq << (uint(du) % 32))
	F3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bw = base.I64_extend_i32_s(F3 << (uint(du) % 32))
	vr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hO = base.I64_extend_i32_s(vr)
	F4 = *(*int32)(unsafe.Add(a, uint32(b)))
	bx = base.I64_extend_i32_s(F4 << (uint(du) % 32))
	F5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	F6 = 19
	hP = base.I64_extend_i32_s(F5 * F6)
	sx = base.I64_extend_i32_s(F5)
	F7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	vs = 38
	by = base.I64_extend_i32_s(F7 * vs)
	vt = *(*int32)(unsafe.Add(a, uint32(b)+28))
	zM = base.I64_extend_i32_s(vt << (uint(du) % 32))
	sy = base.I64_extend_i32_s(vq)
	oB = base.I64_extend_i32_s(F2)
	oC = base.I64_extend_i32_s(vt * vs)
	zN = base.I64_extend_i32_s(vt)
	Xd = bw*eV + oB*oB + bx*eW + oC*zN + hP*base.I64_extend_i32_s(vr<<(uint(du)%32)) + by*kM
	hQ = 33554432
	Xe = Xd + hQ
	hR = 26
	Xf = bw*eW + kL*zL + sy*bx + hP*zM + by*hO + Xe>>(uint(hR)%64)
	oD = 16777216
	Xg = Xf + oD
	oE = 25
	Xh = eV*zL + eW*kL + kM*bw + hO*bx + hP*sx + by*zM + Xg>>(uint(oE)%64)
	Xi = Xh + hQ
	oF = 4227858432
	apV = Xh - Xi&oF
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(apV)
	Xj = base.I64_extend_i32_s(F3)
	zO = base.I64_extend_i32_s(vr * F6)
	zP = base.I64_extend_i32_s(F1 << (uint(du) % 32))
	Xk = base.I64_extend_i32_s(F4)
	Xl = base.I64_extend_i32_s(vq*vs)*sy + Xk*Xk + zO*zP + eV*oC + hP*kL + bw*by
	Xm = Xl + hQ
	Xn = kM*zO + bx*Xj + eW*oC + hP*eV + by*oB + Xm>>(uint(hR)%64)
	Xo = Xn + oD
	Xp = bx*oB + bw*Xj + zO*hO + kM*oC + hP*zP + by*eV + Xo>>(uint(oE)%64)
	Xq = Xp + hQ
	apW = Xp - Xq&oF
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(apW)
	Xr = kL*sy + eW*eV + bw*hO + bx*zN + by*sx + Xi>>(uint(hR)%64)
	Xs = Xr + oD
	oG = 4261412864
	apX = Xr - Xs&oG
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(apX)
	Xt = bx*zL + bw*oB + hO*oC + hP*kM + by*eW + Xq>>(uint(hR)%64)
	Xu = Xt + oD
	apY = Xt - Xu&oG
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(apY)
	Xv = base.I64_extend_i32_s(F7)
	Xw = hO*kL + eW*eW + eV*kM + bw*zM + bx*sx + by*Xv + Xs>>(uint(oE)%64)
	Xx = Xw + hQ
	apZ = Xw - Xx&oF
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(apZ)
	Xy = -67108864
	Xz = Xd - Xe&Xy + Xu>>(uint(oE)%64)
	XA = Xz + hQ
	ap0 = Xf - Xg&oG + int64(uint64(XA)>>(uint(hR)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(ap0)
	ap1 = Xz - XA&oF
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(ap1)
	XB = eV*hO + sy*zP + kL*zN + bw*sx + bx*Xv + Xx>>(uint(hR)%64)
	XC = XB + oD
	ap2 = XB - XC&oG
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(ap2)
	XD = Xl - Xm&Xy + XC>>(uint(oE)%64)*19
	XE = XD + hQ
	ap3 = Xn - Xo&oG + int64(uint64(XE)>>(uint(hR)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(ap3)
	ap4 = XD - XE&oF
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(ap4)
	F8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dv = 1
	eX = base.I64_extend_i32_s(F8 << (uint(dv) % 32))
	zQ = base.I64_extend_i32_s(F8)
	F9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eY = base.I64_extend_i32_s(F9)
	Ga = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kN = base.I64_extend_i32_s(Ga << (uint(dv) % 32))
	vu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kO = base.I64_extend_i32_s(vu << (uint(dv) % 32))
	Gb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bz = base.I64_extend_i32_s(Gb << (uint(dv) % 32))
	vv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hS = base.I64_extend_i32_s(vv)
	Gc = *(*int32)(unsafe.Add(a, uint32(b)))
	bA = base.I64_extend_i32_s(Gc << (uint(dv) % 32))
	Gd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Ge = 19
	hT = base.I64_extend_i32_s(Gd * Ge)
	sz = base.I64_extend_i32_s(Gd)
	Gf = *(*int32)(unsafe.Add(a, uint32(b)+36))
	vw = 38
	bB = base.I64_extend_i32_s(Gf * vw)
	vx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	zR = base.I64_extend_i32_s(vx << (uint(dv) % 32))
	sA = base.I64_extend_i32_s(vu)
	oH = base.I64_extend_i32_s(Ga)
	oI = base.I64_extend_i32_s(vx * vw)
	zS = base.I64_extend_i32_s(vx)
	XF = bz*eX + oH*oH + bA*eY + oI*zS + hT*base.I64_extend_i32_s(vv<<(uint(dv)%32)) + bB*kO
	hU = 33554432
	XG = XF + hU
	hV = 26
	XH = bz*eY + kN*zQ + sA*bA + hT*zR + bB*hS + XG>>(uint(hV)%64)
	oJ = 16777216
	XI = XH + oJ
	oK = 25
	XJ = eX*zQ + eY*kN + kO*bz + hS*bA + hT*sz + bB*zR + XI>>(uint(oK)%64)
	XK = XJ + hU
	oL = 4227858432
	ap5 = XJ - XK&oL
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(ap5)
	XL = base.I64_extend_i32_s(Gb)
	zT = base.I64_extend_i32_s(vv * Ge)
	zU = base.I64_extend_i32_s(F9 << (uint(dv) % 32))
	XM = base.I64_extend_i32_s(Gc)
	XN = base.I64_extend_i32_s(vu*vw)*sA + XM*XM + zT*zU + eX*oI + hT*kN + bz*bB
	XO = XN + hU
	XP = kO*zT + bA*XL + eY*oI + hT*eX + bB*oH + XO>>(uint(hV)%64)
	XQ = XP + oJ
	XR = bA*oH + bz*XL + zT*hS + kO*oI + hT*zU + bB*eX + XQ>>(uint(oK)%64)
	XS = XR + hU
	ap6 = XR - XS&oL
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(ap6)
	XT = kN*sA + eY*eX + bz*hS + bA*zS + bB*sz + XK>>(uint(hV)%64)
	XU = XT + oJ
	oM = 4261412864
	ap7 = XT - XU&oM
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(ap7)
	XV = bA*zQ + bz*oH + hS*oI + hT*kO + bB*eY + XS>>(uint(hV)%64)
	XW = XV + oJ
	ap8 = XV - XW&oM
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(ap8)
	XX = base.I64_extend_i32_s(Gf)
	XY = hS*kN + eY*eY + eX*kO + bz*zR + bA*sz + bB*XX + XU>>(uint(oK)%64)
	XZ = XY + hU
	ap9 = XY - XZ&oL
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(ap9)
	X0 = -67108864
	X1 = XF - XG&X0 + XW>>(uint(oK)%64)
	X2 = X1 + hU
	aqa = XH - XI&oM + int64(uint64(X2)>>(uint(hV)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(aqa)
	aqb = X1 - X2&oL
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(aqb)
	X3 = eX*hS + sA*zU + kN*zS + bz*sz + bA*XX + XZ>>(uint(hV)%64)
	X4 = X3 + oJ
	aqc = X3 - X4&oM
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(aqc)
	X5 = XN - XO&X0 + X4>>(uint(oK)%64)*19
	X6 = X5 + hU
	aqd = XP - XQ&oM + int64(uint64(X6)>>(uint(hV)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(aqd)
	aqe = X5 - X6&oL
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(aqe)
	Gg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dw = 1
	eZ = base.I64_extend_i32_s(Gg << (uint(dw) % 32))
	zV = base.I64_extend_i32_s(Gg)
	Gh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e0 = base.I64_extend_i32_s(Gh)
	Gi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kP = base.I64_extend_i32_s(Gi << (uint(dw) % 32))
	vy = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kQ = base.I64_extend_i32_s(vy << (uint(dw) % 32))
	Gj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bC = base.I64_extend_i32_s(Gj << (uint(dw) % 32))
	vz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hW = base.I64_extend_i32_s(vz)
	Gk = *(*int32)(unsafe.Add(a, uint32(b)))
	bD = base.I64_extend_i32_s(Gk << (uint(dw) % 32))
	Gl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Gm = 19
	hX = base.I64_extend_i32_s(Gl * Gm)
	sB = base.I64_extend_i32_s(Gl)
	Gn = *(*int32)(unsafe.Add(a, uint32(b)+36))
	vA = 38
	bE = base.I64_extend_i32_s(Gn * vA)
	vB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	zW = base.I64_extend_i32_s(vB << (uint(dw) % 32))
	sC = base.I64_extend_i32_s(vy)
	oN = base.I64_extend_i32_s(Gi)
	oO = base.I64_extend_i32_s(vB * vA)
	zX = base.I64_extend_i32_s(vB)
	X7 = bC*eZ + oN*oN + bD*e0 + oO*zX + hX*base.I64_extend_i32_s(vz<<(uint(dw)%32)) + bE*kQ
	hY = 33554432
	X8 = X7 + hY
	hZ = 26
	X9 = bC*e0 + kP*zV + sC*bD + hX*zW + bE*hW + X8>>(uint(hZ)%64)
	oP = 16777216
	Ya = X9 + oP
	oQ = 25
	Yb = eZ*zV + e0*kP + kQ*bC + hW*bD + hX*sB + bE*zW + Ya>>(uint(oQ)%64)
	Yc = Yb + hY
	oR = 4227858432
	aqf = Yb - Yc&oR
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(aqf)
	Yd = base.I64_extend_i32_s(Gj)
	zY = base.I64_extend_i32_s(vz * Gm)
	zZ = base.I64_extend_i32_s(Gh << (uint(dw) % 32))
	Ye = base.I64_extend_i32_s(Gk)
	Yf = base.I64_extend_i32_s(vy*vA)*sC + Ye*Ye + zY*zZ + eZ*oO + hX*kP + bC*bE
	Yg = Yf + hY
	Yh = kQ*zY + bD*Yd + e0*oO + hX*eZ + bE*oN + Yg>>(uint(hZ)%64)
	Yi = Yh + oP
	Yj = bD*oN + bC*Yd + zY*hW + kQ*oO + hX*zZ + bE*eZ + Yi>>(uint(oQ)%64)
	Yk = Yj + hY
	aqg = Yj - Yk&oR
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(aqg)
	Yl = kP*sC + e0*eZ + bC*hW + bD*zX + bE*sB + Yc>>(uint(hZ)%64)
	Ym = Yl + oP
	oS = 4261412864
	aqh = Yl - Ym&oS
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(aqh)
	Yn = bD*zV + bC*oN + hW*oO + hX*kQ + bE*e0 + Yk>>(uint(hZ)%64)
	Yo = Yn + oP
	aqi = Yn - Yo&oS
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(aqi)
	Yp = base.I64_extend_i32_s(Gn)
	Yq = hW*kP + e0*e0 + eZ*kQ + bC*zW + bD*sB + bE*Yp + Ym>>(uint(oQ)%64)
	Yr = Yq + hY
	aqj = Yq - Yr&oR
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(aqj)
	Ys = -67108864
	Yt = X7 - X8&Ys + Yo>>(uint(oQ)%64)
	Yu = Yt + hY
	aqk = X9 - Ya&oS + int64(uint64(Yu)>>(uint(hZ)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(aqk)
	aql = Yt - Yu&oR
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(aql)
	Yv = eZ*hW + sC*zZ + kP*zX + bC*sB + bD*Yp + Yr>>(uint(hZ)%64)
	Yw = Yv + oP
	aqm = Yv - Yw&oS
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(aqm)
	Yx = Yf - Yg&Ys + Yw>>(uint(oQ)%64)*19
	Yy = Yx + hY
	aqn = Yh - Yi&oS + int64(uint64(Yy)>>(uint(hZ)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(aqn)
	aqo = Yx - Yy&oR
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(aqo)
	Go = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dx = 1
	e1 = base.I64_extend_i32_s(Go << (uint(dx) % 32))
	z0 = base.I64_extend_i32_s(Go)
	Gp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e2 = base.I64_extend_i32_s(Gp)
	Gq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kR = base.I64_extend_i32_s(Gq << (uint(dx) % 32))
	vC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kS = base.I64_extend_i32_s(vC << (uint(dx) % 32))
	Gr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bF = base.I64_extend_i32_s(Gr << (uint(dx) % 32))
	vD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h0 = base.I64_extend_i32_s(vD)
	Gs = *(*int32)(unsafe.Add(a, uint32(b)))
	bG = base.I64_extend_i32_s(Gs << (uint(dx) % 32))
	Gt = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Gu = 19
	h1 = base.I64_extend_i32_s(Gt * Gu)
	sD = base.I64_extend_i32_s(Gt)
	Gv = *(*int32)(unsafe.Add(a, uint32(b)+36))
	vE = 38
	bH = base.I64_extend_i32_s(Gv * vE)
	vF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z1 = base.I64_extend_i32_s(vF << (uint(dx) % 32))
	sE = base.I64_extend_i32_s(vC)
	oT = base.I64_extend_i32_s(Gq)
	oU = base.I64_extend_i32_s(vF * vE)
	z2 = base.I64_extend_i32_s(vF)
	Yz = bF*e1 + oT*oT + bG*e2 + oU*z2 + h1*base.I64_extend_i32_s(vD<<(uint(dx)%32)) + bH*kS
	h2 = 33554432
	YA = Yz + h2
	h3 = 26
	YB = bF*e2 + kR*z0 + sE*bG + h1*z1 + bH*h0 + YA>>(uint(h3)%64)
	oV = 16777216
	YC = YB + oV
	oW = 25
	YD = e1*z0 + e2*kR + kS*bF + h0*bG + h1*sD + bH*z1 + YC>>(uint(oW)%64)
	YE = YD + h2
	oX = 4227858432
	aqp = YD - YE&oX
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(aqp)
	YF = base.I64_extend_i32_s(Gr)
	z3 = base.I64_extend_i32_s(vD * Gu)
	z4 = base.I64_extend_i32_s(Gp << (uint(dx) % 32))
	YG = base.I64_extend_i32_s(Gs)
	YH = base.I64_extend_i32_s(vC*vE)*sE + YG*YG + z3*z4 + e1*oU + h1*kR + bF*bH
	YI = YH + h2
	YJ = kS*z3 + bG*YF + e2*oU + h1*e1 + bH*oT + YI>>(uint(h3)%64)
	YK = YJ + oV
	YL = bG*oT + bF*YF + z3*h0 + kS*oU + h1*z4 + bH*e1 + YK>>(uint(oW)%64)
	YM = YL + h2
	aqq = YL - YM&oX
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(aqq)
	YN = kR*sE + e2*e1 + bF*h0 + bG*z2 + bH*sD + YE>>(uint(h3)%64)
	YO = YN + oV
	oY = 4261412864
	aqr = YN - YO&oY
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(aqr)
	YP = bG*z0 + bF*oT + h0*oU + h1*kS + bH*e2 + YM>>(uint(h3)%64)
	YQ = YP + oV
	aqs = YP - YQ&oY
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(aqs)
	YR = base.I64_extend_i32_s(Gv)
	YS = h0*kR + e2*e2 + e1*kS + bF*z1 + bG*sD + bH*YR + YO>>(uint(oW)%64)
	YT = YS + h2
	aqt = YS - YT&oX
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(aqt)
	YU = -67108864
	YV = Yz - YA&YU + YQ>>(uint(oW)%64)
	YW = YV + h2
	aqu = YB - YC&oY + int64(uint64(YW)>>(uint(h3)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(aqu)
	aqv = YV - YW&oX
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(aqv)
	YX = e1*h0 + sE*z4 + kR*z2 + bF*sD + bG*YR + YT>>(uint(h3)%64)
	YY = YX + oV
	aqw = YX - YY&oY
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(aqw)
	YZ = YH - YI&YU + YY>>(uint(oW)%64)*19
	Y0 = YZ + h2
	aqx = YJ - YK&oY + int64(uint64(Y0)>>(uint(h3)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(aqx)
	aqy = YZ - Y0&oX
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(aqy)
	Gw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dy = 1
	e3 = base.I64_extend_i32_s(Gw << (uint(dy) % 32))
	z5 = base.I64_extend_i32_s(Gw)
	Gx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e4 = base.I64_extend_i32_s(Gx)
	Gy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kT = base.I64_extend_i32_s(Gy << (uint(dy) % 32))
	vG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kU = base.I64_extend_i32_s(vG << (uint(dy) % 32))
	Gz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bI = base.I64_extend_i32_s(Gz << (uint(dy) % 32))
	vH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h4 = base.I64_extend_i32_s(vH)
	GA = *(*int32)(unsafe.Add(a, uint32(b)))
	bJ = base.I64_extend_i32_s(GA << (uint(dy) % 32))
	GB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	GC = 19
	h5 = base.I64_extend_i32_s(GB * GC)
	sF = base.I64_extend_i32_s(GB)
	GD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	vI = 38
	bK = base.I64_extend_i32_s(GD * vI)
	vJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z6 = base.I64_extend_i32_s(vJ << (uint(dy) % 32))
	sG = base.I64_extend_i32_s(vG)
	oZ = base.I64_extend_i32_s(Gy)
	o0 = base.I64_extend_i32_s(vJ * vI)
	z7 = base.I64_extend_i32_s(vJ)
	Y1 = bI*e3 + oZ*oZ + bJ*e4 + o0*z7 + h5*base.I64_extend_i32_s(vH<<(uint(dy)%32)) + bK*kU
	h6 = 33554432
	Y2 = Y1 + h6
	h7 = 26
	Y3 = bI*e4 + kT*z5 + sG*bJ + h5*z6 + bK*h4 + Y2>>(uint(h7)%64)
	o1 = 16777216
	Y4 = Y3 + o1
	o2 = 25
	Y5 = e3*z5 + e4*kT + kU*bI + h4*bJ + h5*sF + bK*z6 + Y4>>(uint(o2)%64)
	Y6 = Y5 + h6
	o3 = 4227858432
	aqz = Y5 - Y6&o3
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(aqz)
	Y7 = base.I64_extend_i32_s(Gz)
	z8 = base.I64_extend_i32_s(vH * GC)
	z9 = base.I64_extend_i32_s(Gx << (uint(dy) % 32))
	Y8 = base.I64_extend_i32_s(GA)
	Y9 = base.I64_extend_i32_s(vG*vI)*sG + Y8*Y8 + z8*z9 + e3*o0 + h5*kT + bI*bK
	Za = Y9 + h6
	Zb = kU*z8 + bJ*Y7 + e4*o0 + h5*e3 + bK*oZ + Za>>(uint(h7)%64)
	Zc = Zb + o1
	Zd = bJ*oZ + bI*Y7 + z8*h4 + kU*o0 + h5*z9 + bK*e3 + Zc>>(uint(o2)%64)
	Ze = Zd + h6
	aqA = Zd - Ze&o3
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(aqA)
	Zf = kT*sG + e4*e3 + bI*h4 + bJ*z7 + bK*sF + Y6>>(uint(h7)%64)
	Zg = Zf + o1
	o4 = 4261412864
	aqB = Zf - Zg&o4
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(aqB)
	Zh = bJ*z5 + bI*oZ + h4*o0 + h5*kU + bK*e4 + Ze>>(uint(h7)%64)
	Zi = Zh + o1
	aqC = Zh - Zi&o4
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(aqC)
	Zj = base.I64_extend_i32_s(GD)
	Zk = h4*kT + e4*e4 + e3*kU + bI*z6 + bJ*sF + bK*Zj + Zg>>(uint(o2)%64)
	Zl = Zk + h6
	aqD = Zk - Zl&o3
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(aqD)
	Zm = -67108864
	Zn = Y1 - Y2&Zm + Zi>>(uint(o2)%64)
	Zo = Zn + h6
	aqE = Y3 - Y4&o4 + int64(uint64(Zo)>>(uint(h7)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(aqE)
	aqF = Zn - Zo&o3
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(aqF)
	Zp = e3*h4 + sG*z9 + kT*z7 + bI*sF + bJ*Zj + Zl>>(uint(h7)%64)
	Zq = Zp + o1
	aqG = Zp - Zq&o4
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(aqG)
	Zr = Y9 - Za&Zm + Zq>>(uint(o2)%64)*19
	Zs = Zr + h6
	aqH = Zb - Zc&o4 + int64(uint64(Zs)>>(uint(h7)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(aqH)
	aqI = Zr - Zs&o3
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(aqI)
	GE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dz = 1
	e5 = base.I64_extend_i32_s(GE << (uint(dz) % 32))
	Aa = base.I64_extend_i32_s(GE)
	GF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e6 = base.I64_extend_i32_s(GF)
	GG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kV = base.I64_extend_i32_s(GG << (uint(dz) % 32))
	vK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kW = base.I64_extend_i32_s(vK << (uint(dz) % 32))
	GH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bL = base.I64_extend_i32_s(GH << (uint(dz) % 32))
	vL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h8 = base.I64_extend_i32_s(vL)
	GI = *(*int32)(unsafe.Add(a, uint32(b)))
	bM = base.I64_extend_i32_s(GI << (uint(dz) % 32))
	GJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	GK = 19
	h9 = base.I64_extend_i32_s(GJ * GK)
	sH = base.I64_extend_i32_s(GJ)
	GL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	vM = 38
	bN = base.I64_extend_i32_s(GL * vM)
	vN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Ab = base.I64_extend_i32_s(vN << (uint(dz) % 32))
	sI = base.I64_extend_i32_s(vK)
	o5 = base.I64_extend_i32_s(GG)
	o6 = base.I64_extend_i32_s(vN * vM)
	Ac = base.I64_extend_i32_s(vN)
	Zt = bL*e5 + o5*o5 + bM*e6 + o6*Ac + h9*base.I64_extend_i32_s(vL<<(uint(dz)%32)) + bN*kW
	ia = 33554432
	Zu = Zt + ia
	ib = 26
	Zv = bL*e6 + kV*Aa + sI*bM + h9*Ab + bN*h8 + Zu>>(uint(ib)%64)
	o7 = 16777216
	Zw = Zv + o7
	o8 = 25
	Zx = e5*Aa + e6*kV + kW*bL + h8*bM + h9*sH + bN*Ab + Zw>>(uint(o8)%64)
	Zy = Zx + ia
	o9 = 4227858432
	aqJ = Zx - Zy&o9
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(aqJ)
	Zz = base.I64_extend_i32_s(GH)
	Ad = base.I64_extend_i32_s(vL * GK)
	Ae = base.I64_extend_i32_s(GF << (uint(dz) % 32))
	ZA = base.I64_extend_i32_s(GI)
	ZB = base.I64_extend_i32_s(vK*vM)*sI + ZA*ZA + Ad*Ae + e5*o6 + h9*kV + bL*bN
	ZC = ZB + ia
	ZD = kW*Ad + bM*Zz + e6*o6 + h9*e5 + bN*o5 + ZC>>(uint(ib)%64)
	ZE = ZD + o7
	ZF = bM*o5 + bL*Zz + Ad*h8 + kW*o6 + h9*Ae + bN*e5 + ZE>>(uint(o8)%64)
	ZG = ZF + ia
	aqK = ZF - ZG&o9
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(aqK)
	ZH = kV*sI + e6*e5 + bL*h8 + bM*Ac + bN*sH + Zy>>(uint(ib)%64)
	ZI = ZH + o7
	pa = 4261412864
	aqL = ZH - ZI&pa
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(aqL)
	ZJ = bM*Aa + bL*o5 + h8*o6 + h9*kW + bN*e6 + ZG>>(uint(ib)%64)
	ZK = ZJ + o7
	aqM = ZJ - ZK&pa
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(aqM)
	ZL = base.I64_extend_i32_s(GL)
	ZM = h8*kV + e6*e6 + e5*kW + bL*Ab + bM*sH + bN*ZL + ZI>>(uint(o8)%64)
	ZN = ZM + ia
	aqN = ZM - ZN&o9
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(aqN)
	ZO = -67108864
	ZP = Zt - Zu&ZO + ZK>>(uint(o8)%64)
	ZQ = ZP + ia
	aqO = Zv - Zw&pa + int64(uint64(ZQ)>>(uint(ib)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(aqO)
	aqP = ZP - ZQ&o9
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(aqP)
	ZR = e5*h8 + sI*Ae + kV*Ac + bL*sH + bM*ZL + ZN>>(uint(ib)%64)
	ZS = ZR + o7
	aqQ = ZR - ZS&pa
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(aqQ)
	ZT = ZB - ZC&ZO + ZS>>(uint(o8)%64)*19
	ZU = ZT + ia
	aqR = ZD - ZE&pa + int64(uint64(ZU)>>(uint(ib)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(aqR)
	aqS = ZT - ZU&o9
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(aqS)
	GM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dA = 1
	e7 = base.I64_extend_i32_s(GM << (uint(dA) % 32))
	Af = base.I64_extend_i32_s(GM)
	GN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e8 = base.I64_extend_i32_s(GN)
	GO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kX = base.I64_extend_i32_s(GO << (uint(dA) % 32))
	vO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kY = base.I64_extend_i32_s(vO << (uint(dA) % 32))
	GP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bO = base.I64_extend_i32_s(GP << (uint(dA) % 32))
	vP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ic = base.I64_extend_i32_s(vP)
	GQ = *(*int32)(unsafe.Add(a, uint32(b)))
	bP = base.I64_extend_i32_s(GQ << (uint(dA) % 32))
	GR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	GS = 19
	id = base.I64_extend_i32_s(GR * GS)
	sJ = base.I64_extend_i32_s(GR)
	GT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	vQ = 38
	bQ = base.I64_extend_i32_s(GT * vQ)
	vR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Ag = base.I64_extend_i32_s(vR << (uint(dA) % 32))
	sK = base.I64_extend_i32_s(vO)
	pb = base.I64_extend_i32_s(GO)
	pc = base.I64_extend_i32_s(vR * vQ)
	Ah = base.I64_extend_i32_s(vR)
	ZV = bO*e7 + pb*pb + bP*e8 + pc*Ah + id*base.I64_extend_i32_s(vP<<(uint(dA)%32)) + bQ*kY
	ie = 33554432
	ZW = ZV + ie
	ig = 26
	ZX = bO*e8 + kX*Af + sK*bP + id*Ag + bQ*ic + ZW>>(uint(ig)%64)
	pd = 16777216
	ZY = ZX + pd
	pe = 25
	ZZ = e7*Af + e8*kX + kY*bO + ic*bP + id*sJ + bQ*Ag + ZY>>(uint(pe)%64)
	Z0 = ZZ + ie
	pf = 4227858432
	aqT = ZZ - Z0&pf
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(aqT)
	Z1 = base.I64_extend_i32_s(GP)
	Ai = base.I64_extend_i32_s(vP * GS)
	Aj = base.I64_extend_i32_s(GN << (uint(dA) % 32))
	Z2 = base.I64_extend_i32_s(GQ)
	Z3 = base.I64_extend_i32_s(vO*vQ)*sK + Z2*Z2 + Ai*Aj + e7*pc + id*kX + bO*bQ
	Z4 = Z3 + ie
	Z5 = kY*Ai + bP*Z1 + e8*pc + id*e7 + bQ*pb + Z4>>(uint(ig)%64)
	Z6 = Z5 + pd
	Z7 = bP*pb + bO*Z1 + Ai*ic + kY*pc + id*Aj + bQ*e7 + Z6>>(uint(pe)%64)
	Z8 = Z7 + ie
	aqU = Z7 - Z8&pf
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(aqU)
	Z9 = kX*sK + e8*e7 + bO*ic + bP*Ah + bQ*sJ + Z0>>(uint(ig)%64)
	aaa = Z9 + pd
	pg = 4261412864
	aqV = Z9 - aaa&pg
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(aqV)
	aab = bP*Af + bO*pb + ic*pc + id*kY + bQ*e8 + Z8>>(uint(ig)%64)
	aac = aab + pd
	aqW = aab - aac&pg
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(aqW)
	aad = base.I64_extend_i32_s(GT)
	aae = ic*kX + e8*e8 + e7*kY + bO*Ag + bP*sJ + bQ*aad + aaa>>(uint(pe)%64)
	aaf = aae + ie
	aqX = aae - aaf&pf
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(aqX)
	aag = -67108864
	aah = ZV - ZW&aag + aac>>(uint(pe)%64)
	aai = aah + ie
	aqY = ZX - ZY&pg + int64(uint64(aai)>>(uint(ig)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(aqY)
	aqZ = aah - aai&pf
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(aqZ)
	aaj = e7*ic + sK*Aj + kX*Ah + bO*sJ + bP*aad + aaf>>(uint(ig)%64)
	aak = aaj + pd
	aq0 = aaj - aak&pg
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(aq0)
	aal = Z3 - Z4&aag + aak>>(uint(pe)%64)*19
	aam = aal + ie
	aq1 = Z5 - Z6&pg + int64(uint64(aam)>>(uint(ig)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(aq1)
	aq2 = aal - aam&pf
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(aq2)
	GU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dB = 1
	e9 = base.I64_extend_i32_s(GU << (uint(dB) % 32))
	Ak = base.I64_extend_i32_s(GU)
	GV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fa = base.I64_extend_i32_s(GV)
	GW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kZ = base.I64_extend_i32_s(GW << (uint(dB) % 32))
	vS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k0 = base.I64_extend_i32_s(vS << (uint(dB) % 32))
	GX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bR = base.I64_extend_i32_s(GX << (uint(dB) % 32))
	vT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ih = base.I64_extend_i32_s(vT)
	GY = *(*int32)(unsafe.Add(a, uint32(b)))
	bS = base.I64_extend_i32_s(GY << (uint(dB) % 32))
	GZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	G1 = 19
	ii = base.I64_extend_i32_s(GZ * G1)
	sL = base.I64_extend_i32_s(GZ)
	G2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	vU = 38
	bT = base.I64_extend_i32_s(G2 * vU)
	vV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Al = base.I64_extend_i32_s(vV << (uint(dB) % 32))
	sM = base.I64_extend_i32_s(vS)
	ph = base.I64_extend_i32_s(GW)
	pi = base.I64_extend_i32_s(vV * vU)
	Am = base.I64_extend_i32_s(vV)
	aan = bR*e9 + ph*ph + bS*fa + pi*Am + ii*base.I64_extend_i32_s(vT<<(uint(dB)%32)) + bT*k0
	ij = 33554432
	aao = aan + ij
	ik = 26
	aap = bR*fa + kZ*Ak + sM*bS + ii*Al + bT*ih + aao>>(uint(ik)%64)
	pj = 16777216
	aaq = aap + pj
	pk = 25
	aar = e9*Ak + fa*kZ + k0*bR + ih*bS + ii*sL + bT*Al + aaq>>(uint(pk)%64)
	aas = aar + ij
	pl = 4227858432
	aq3 = aar - aas&pl
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(aq3)
	aat = base.I64_extend_i32_s(GX)
	An = base.I64_extend_i32_s(vT * G1)
	Ao = base.I64_extend_i32_s(GV << (uint(dB) % 32))
	aau = base.I64_extend_i32_s(GY)
	aav = base.I64_extend_i32_s(vS*vU)*sM + aau*aau + An*Ao + e9*pi + ii*kZ + bR*bT
	aaw = aav + ij
	aax = k0*An + bS*aat + fa*pi + ii*e9 + bT*ph + aaw>>(uint(ik)%64)
	aay = aax + pj
	aaz = bS*ph + bR*aat + An*ih + k0*pi + ii*Ao + bT*e9 + aay>>(uint(pk)%64)
	aaA = aaz + ij
	aq4 = aaz - aaA&pl
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(aq4)
	aaB = kZ*sM + fa*e9 + bR*ih + bS*Am + bT*sL + aas>>(uint(ik)%64)
	aaC = aaB + pj
	pm = 4261412864
	aq5 = aaB - aaC&pm
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(aq5)
	aaD = bS*Ak + bR*ph + ih*pi + ii*k0 + bT*fa + aaA>>(uint(ik)%64)
	aaE = aaD + pj
	aq6 = aaD - aaE&pm
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(aq6)
	aaF = base.I64_extend_i32_s(G2)
	aaG = ih*kZ + fa*fa + e9*k0 + bR*Al + bS*sL + bT*aaF + aaC>>(uint(pk)%64)
	aaH = aaG + ij
	aq7 = aaG - aaH&pl
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(aq7)
	aaI = -67108864
	aaJ = aan - aao&aaI + aaE>>(uint(pk)%64)
	aaK = aaJ + ij
	aq8 = aap - aaq&pm + int64(uint64(aaK)>>(uint(ik)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(aq8)
	aq9 = aaJ - aaK&pl
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(aq9)
	aaL = e9*ih + sM*Ao + kZ*Am + bR*sL + bS*aaF + aaH>>(uint(ik)%64)
	aaM = aaL + pj
	ara = aaL - aaM&pm
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(ara)
	aaN = aav - aaw&aaI + aaM>>(uint(pk)%64)*19
	aaO = aaN + ij
	arb = aax - aay&pm + int64(uint64(aaO)>>(uint(ik)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(arb)
	arc = aaN - aaO&pl
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(arc)
	G3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dC = 1
	fb = base.I64_extend_i32_s(G3 << (uint(dC) % 32))
	Ap = base.I64_extend_i32_s(G3)
	G4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fc = base.I64_extend_i32_s(G4)
	G5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k1 = base.I64_extend_i32_s(G5 << (uint(dC) % 32))
	vW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k2 = base.I64_extend_i32_s(vW << (uint(dC) % 32))
	G6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bU = base.I64_extend_i32_s(G6 << (uint(dC) % 32))
	vX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	il = base.I64_extend_i32_s(vX)
	G7 = *(*int32)(unsafe.Add(a, uint32(b)))
	bV = base.I64_extend_i32_s(G7 << (uint(dC) % 32))
	G8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	G9 = 19
	im = base.I64_extend_i32_s(G8 * G9)
	sN = base.I64_extend_i32_s(G8)
	Ha = *(*int32)(unsafe.Add(a, uint32(b)+36))
	vY = 38
	bW = base.I64_extend_i32_s(Ha * vY)
	vZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Aq = base.I64_extend_i32_s(vZ << (uint(dC) % 32))
	sO = base.I64_extend_i32_s(vW)
	pn = base.I64_extend_i32_s(G5)
	po = base.I64_extend_i32_s(vZ * vY)
	Ar = base.I64_extend_i32_s(vZ)
	aaP = bU*fb + pn*pn + bV*fc + po*Ar + im*base.I64_extend_i32_s(vX<<(uint(dC)%32)) + bW*k2
	in = 33554432
	aaQ = aaP + in
	io = 26
	aaR = bU*fc + k1*Ap + sO*bV + im*Aq + bW*il + aaQ>>(uint(io)%64)
	pp = 16777216
	aaS = aaR + pp
	pq = 25
	aaT = fb*Ap + fc*k1 + k2*bU + il*bV + im*sN + bW*Aq + aaS>>(uint(pq)%64)
	aaU = aaT + in
	pr = 4227858432
	ard = aaT - aaU&pr
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(ard)
	aaV = base.I64_extend_i32_s(G6)
	As = base.I64_extend_i32_s(vX * G9)
	At = base.I64_extend_i32_s(G4 << (uint(dC) % 32))
	aaW = base.I64_extend_i32_s(G7)
	aaX = base.I64_extend_i32_s(vW*vY)*sO + aaW*aaW + As*At + fb*po + im*k1 + bU*bW
	aaY = aaX + in
	aaZ = k2*As + bV*aaV + fc*po + im*fb + bW*pn + aaY>>(uint(io)%64)
	aa0 = aaZ + pp
	aa1 = bV*pn + bU*aaV + As*il + k2*po + im*At + bW*fb + aa0>>(uint(pq)%64)
	aa2 = aa1 + in
	are = aa1 - aa2&pr
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(are)
	aa3 = k1*sO + fc*fb + bU*il + bV*Ar + bW*sN + aaU>>(uint(io)%64)
	aa4 = aa3 + pp
	ps = 4261412864
	arf = aa3 - aa4&ps
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(arf)
	aa5 = bV*Ap + bU*pn + il*po + im*k2 + bW*fc + aa2>>(uint(io)%64)
	aa6 = aa5 + pp
	arg = aa5 - aa6&ps
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(arg)
	aa7 = base.I64_extend_i32_s(Ha)
	aa8 = il*k1 + fc*fc + fb*k2 + bU*Aq + bV*sN + bW*aa7 + aa4>>(uint(pq)%64)
	aa9 = aa8 + in
	arh = aa8 - aa9&pr
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(arh)
	aba = -67108864
	abb = aaP - aaQ&aba + aa6>>(uint(pq)%64)
	abc = abb + in
	ari = aaR - aaS&ps + int64(uint64(abc)>>(uint(io)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(ari)
	arj = abb - abc&pr
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(arj)
	abd = fb*il + sO*At + k1*Ar + bU*sN + bV*aa7 + aa9>>(uint(io)%64)
	abe = abd + pp
	ark = abd - abe&ps
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(ark)
	abf = aaX - aaY&aba + abe>>(uint(pq)%64)*19
	abg = abf + in
	arl = aaZ - aa0&ps + int64(uint64(abg)>>(uint(io)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(arl)
	arm = abf - abg&pr
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(arm)
	Hb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dD = 1
	fd = base.I64_extend_i32_s(Hb << (uint(dD) % 32))
	Au = base.I64_extend_i32_s(Hb)
	Hc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fe = base.I64_extend_i32_s(Hc)
	Hd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k3 = base.I64_extend_i32_s(Hd << (uint(dD) % 32))
	v0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k4 = base.I64_extend_i32_s(v0 << (uint(dD) % 32))
	He = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bX = base.I64_extend_i32_s(He << (uint(dD) % 32))
	v1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ip = base.I64_extend_i32_s(v1)
	Hf = *(*int32)(unsafe.Add(a, uint32(b)))
	bY = base.I64_extend_i32_s(Hf << (uint(dD) % 32))
	Hg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Hh = 19
	iq = base.I64_extend_i32_s(Hg * Hh)
	sP = base.I64_extend_i32_s(Hg)
	Hi = *(*int32)(unsafe.Add(a, uint32(b)+36))
	v2 = 38
	bZ = base.I64_extend_i32_s(Hi * v2)
	v3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Av = base.I64_extend_i32_s(v3 << (uint(dD) % 32))
	sQ = base.I64_extend_i32_s(v0)
	pt = base.I64_extend_i32_s(Hd)
	pu = base.I64_extend_i32_s(v3 * v2)
	Aw = base.I64_extend_i32_s(v3)
	abh = bX*fd + pt*pt + bY*fe + pu*Aw + iq*base.I64_extend_i32_s(v1<<(uint(dD)%32)) + bZ*k4
	ir = 33554432
	abi = abh + ir
	is = 26
	abj = bX*fe + k3*Au + sQ*bY + iq*Av + bZ*ip + abi>>(uint(is)%64)
	pv = 16777216
	abk = abj + pv
	pw = 25
	abl = fd*Au + fe*k3 + k4*bX + ip*bY + iq*sP + bZ*Av + abk>>(uint(pw)%64)
	abm = abl + ir
	px = 4227858432
	arn = abl - abm&px
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(arn)
	abn = base.I64_extend_i32_s(He)
	Ax = base.I64_extend_i32_s(v1 * Hh)
	Ay = base.I64_extend_i32_s(Hc << (uint(dD) % 32))
	abo = base.I64_extend_i32_s(Hf)
	abp = base.I64_extend_i32_s(v0*v2)*sQ + abo*abo + Ax*Ay + fd*pu + iq*k3 + bX*bZ
	abq = abp + ir
	abr = k4*Ax + bY*abn + fe*pu + iq*fd + bZ*pt + abq>>(uint(is)%64)
	abs = abr + pv
	abt = bY*pt + bX*abn + Ax*ip + k4*pu + iq*Ay + bZ*fd + abs>>(uint(pw)%64)
	abu = abt + ir
	aro = abt - abu&px
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(aro)
	abv = k3*sQ + fe*fd + bX*ip + bY*Aw + bZ*sP + abm>>(uint(is)%64)
	abw = abv + pv
	py = 4261412864
	arp = abv - abw&py
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(arp)
	abx = bY*Au + bX*pt + ip*pu + iq*k4 + bZ*fe + abu>>(uint(is)%64)
	aby = abx + pv
	arq = abx - aby&py
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(arq)
	abz = base.I64_extend_i32_s(Hi)
	abA = ip*k3 + fe*fe + fd*k4 + bX*Av + bY*sP + bZ*abz + abw>>(uint(pw)%64)
	abB = abA + ir
	arr = abA - abB&px
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(arr)
	abC = -67108864
	abD = abh - abi&abC + aby>>(uint(pw)%64)
	abE = abD + ir
	ars = abj - abk&py + int64(uint64(abE)>>(uint(is)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(ars)
	art = abD - abE&px
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(art)
	abF = fd*ip + sQ*Ay + k3*Aw + bX*sP + bY*abz + abB>>(uint(is)%64)
	abG = abF + pv
	aru = abF - abG&py
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(aru)
	abH = abp - abq&abC + abG>>(uint(pw)%64)*19
	abI = abH + ir
	arv = abr - abs&py + int64(uint64(abI)>>(uint(is)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(arv)
	arw = abH - abI&px
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(arw)
	c = b + 48
	Fn15331(m, c, b, c)
	a = m.M
	Hj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dE = 1
	ff = base.I64_extend_i32_s(Hj << (uint(dE) % 32))
	Az = base.I64_extend_i32_s(Hj)
	Hk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fg = base.I64_extend_i32_s(Hk)
	Hl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k5 = base.I64_extend_i32_s(Hl << (uint(dE) % 32))
	v4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k6 = base.I64_extend_i32_s(v4 << (uint(dE) % 32))
	Hm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = base.I64_extend_i32_s(Hm << (uint(dE) % 32))
	v5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	it = base.I64_extend_i32_s(v5)
	Hn = *(*int32)(unsafe.Add(a, uint32(c)))
	b1 = base.I64_extend_i32_s(Hn << (uint(dE) % 32))
	Ho = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Hp = 19
	iu = base.I64_extend_i32_s(Ho * Hp)
	sR = base.I64_extend_i32_s(Ho)
	Hq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	v6 = 38
	b2 = base.I64_extend_i32_s(Hq * v6)
	v7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	AA = base.I64_extend_i32_s(v7 << (uint(dE) % 32))
	sS = base.I64_extend_i32_s(v4)
	pz = base.I64_extend_i32_s(Hl)
	pA = base.I64_extend_i32_s(v7 * v6)
	AB = base.I64_extend_i32_s(v7)
	abJ = b0*ff + pz*pz + b1*fg + pA*AB + iu*base.I64_extend_i32_s(v5<<(uint(dE)%32)) + b2*k6
	iv = 33554432
	abK = abJ + iv
	iw = 26
	abL = b0*fg + k5*Az + sS*b1 + iu*AA + b2*it + abK>>(uint(iw)%64)
	pB = 16777216
	abM = abL + pB
	pC = 25
	abN = ff*Az + fg*k5 + k6*b0 + it*b1 + iu*sR + b2*AA + abM>>(uint(pC)%64)
	abO = abN + iv
	pD = 4227858432
	arx = abN - abO&pD
	*(*uint32)(unsafe.Add(a, uint32(c)+24)) = uint32(arx)
	abP = base.I64_extend_i32_s(Hm)
	AC = base.I64_extend_i32_s(v5 * Hp)
	AD = base.I64_extend_i32_s(Hk << (uint(dE) % 32))
	abQ = base.I64_extend_i32_s(Hn)
	abR = base.I64_extend_i32_s(v4*v6)*sS + abQ*abQ + AC*AD + ff*pA + iu*k5 + b0*b2
	abS = abR + iv
	abT = k6*AC + b1*abP + fg*pA + iu*ff + b2*pz + abS>>(uint(iw)%64)
	abU = abT + pB
	abV = b1*pz + b0*abP + AC*it + k6*pA + iu*AD + b2*ff + abU>>(uint(pC)%64)
	abW = abV + iv
	ary = abV - abW&pD
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(ary)
	abX = k5*sS + fg*ff + b0*it + b1*AB + b2*sR + abO>>(uint(iw)%64)
	abY = abX + pB
	pE = 4261412864
	arz = abX - abY&pE
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(arz)
	abZ = b1*Az + b0*pz + it*pA + iu*k6 + b2*fg + abW>>(uint(iw)%64)
	ab0 = abZ + pB
	arA = abZ - ab0&pE
	*(*uint32)(unsafe.Add(a, uint32(c)+12)) = uint32(arA)
	ab1 = base.I64_extend_i32_s(Hq)
	ab2 = it*k5 + fg*fg + ff*k6 + b0*AA + b1*sR + b2*ab1 + abY>>(uint(pC)%64)
	ab3 = ab2 + iv
	arB = ab2 - ab3&pD
	*(*uint32)(unsafe.Add(a, uint32(c)+32)) = uint32(arB)
	ab4 = -67108864
	ab5 = abJ - abK&ab4 + ab0>>(uint(pC)%64)
	ab6 = ab5 + iv
	arC = abL - abM&pE + int64(uint64(ab6)>>(uint(iw)%64))
	*(*uint32)(unsafe.Add(a, uint32(c)+20)) = uint32(arC)
	arD = ab5 - ab6&pD
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(arD)
	ab7 = ff*it + sS*AD + k5*AB + b0*sR + b1*ab1 + ab3>>(uint(iw)%64)
	ab8 = ab7 + pB
	arE = ab7 - ab8&pE
	*(*uint32)(unsafe.Add(a, uint32(c)+36)) = uint32(arE)
	ab9 = abR - abS&ab4 + ab8>>(uint(pC)%64)*19
	aca = ab9 + iv
	arF = abT - abU&pE + int64(uint64(aca)>>(uint(iw)%64))
	*(*uint32)(unsafe.Add(a, uint32(c)+4)) = uint32(arF)
	arG = ab9 - aca&pD
	*(*uint32)(unsafe.Add(a, uint32(c))) = uint32(arG)
	u = b + 48
	Hr = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dF = 1
	fh = base.I64_extend_i32_s(Hr << (uint(dF) % 32))
	AE = base.I64_extend_i32_s(Hr)
	Hs = *(*int32)(unsafe.Add(a, uint32(u)+16))
	fi = base.I64_extend_i32_s(Hs)
	Ht = *(*int32)(unsafe.Add(a, uint32(u)+8))
	k7 = base.I64_extend_i32_s(Ht << (uint(dF) % 32))
	v8 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	k8 = base.I64_extend_i32_s(v8 << (uint(dF) % 32))
	Hu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b3 = base.I64_extend_i32_s(Hu << (uint(dF) % 32))
	v9 = *(*int32)(unsafe.Add(a, uint32(u)+24))
	ix = base.I64_extend_i32_s(v9)
	Hv = *(*int32)(unsafe.Add(a, uint32(u)))
	b4 = base.I64_extend_i32_s(Hv << (uint(dF) % 32))
	Hw = *(*int32)(unsafe.Add(a, uint32(u)+32))
	Hx = 19
	iy = base.I64_extend_i32_s(Hw * Hx)
	sT = base.I64_extend_i32_s(Hw)
	Hy = *(*int32)(unsafe.Add(a, uint32(u)+36))
	wa = 38
	b5 = base.I64_extend_i32_s(Hy * wa)
	wb = *(*int32)(unsafe.Add(a, uint32(u)+28))
	AF = base.I64_extend_i32_s(wb << (uint(dF) % 32))
	sU = base.I64_extend_i32_s(v8)
	pF = base.I64_extend_i32_s(Ht)
	pG = base.I64_extend_i32_s(wb * wa)
	AG = base.I64_extend_i32_s(wb)
	acb = b3*fh + pF*pF + b4*fi + pG*AG + iy*base.I64_extend_i32_s(v9<<(uint(dF)%32)) + b5*k8
	iz = 33554432
	acc = acb + iz
	iA = 26
	acd = b3*fi + k7*AE + sU*b4 + iy*AF + b5*ix + acc>>(uint(iA)%64)
	pH = 16777216
	ace = acd + pH
	pI = 25
	acf = fh*AE + fi*k7 + k8*b3 + ix*b4 + iy*sT + b5*AF + ace>>(uint(pI)%64)
	acg = acf + iz
	pJ = 4227858432
	arH = acf - acg&pJ
	*(*uint32)(unsafe.Add(a, uint32(u)+24)) = uint32(arH)
	ach = base.I64_extend_i32_s(Hu)
	AH = base.I64_extend_i32_s(v9 * Hx)
	AI = base.I64_extend_i32_s(Hs << (uint(dF) % 32))
	aci = base.I64_extend_i32_s(Hv)
	acj = base.I64_extend_i32_s(v8*wa)*sU + aci*aci + AH*AI + fh*pG + iy*k7 + b3*b5
	ack = acj + iz
	acl = k8*AH + b4*ach + fi*pG + iy*fh + b5*pF + ack>>(uint(iA)%64)
	acm = acl + pH
	acn = b4*pF + b3*ach + AH*ix + k8*pG + iy*AI + b5*fh + acm>>(uint(pI)%64)
	aco = acn + iz
	arI = acn - aco&pJ
	*(*uint32)(unsafe.Add(a, uint32(u)+8)) = uint32(arI)
	acp = k7*sU + fi*fh + b3*ix + b4*AG + b5*sT + acg>>(uint(iA)%64)
	acq = acp + pH
	pK = 4261412864
	arJ = acp - acq&pK
	*(*uint32)(unsafe.Add(a, uint32(u)+28)) = uint32(arJ)
	acr = b4*AE + b3*pF + ix*pG + iy*k8 + b5*fi + aco>>(uint(iA)%64)
	acs = acr + pH
	arK = acr - acs&pK
	*(*uint32)(unsafe.Add(a, uint32(u)+12)) = uint32(arK)
	act = base.I64_extend_i32_s(Hy)
	acu = ix*k7 + fi*fi + fh*k8 + b3*AF + b4*sT + b5*act + acq>>(uint(pI)%64)
	acv = acu + iz
	arL = acu - acv&pJ
	*(*uint32)(unsafe.Add(a, uint32(u)+32)) = uint32(arL)
	acw = -67108864
	acx = acb - acc&acw + acs>>(uint(pI)%64)
	acy = acx + iz
	arM = acd - ace&pK + int64(uint64(acy)>>(uint(iA)%64))
	*(*uint32)(unsafe.Add(a, uint32(u)+20)) = uint32(arM)
	arN = acx - acy&pJ
	*(*uint32)(unsafe.Add(a, uint32(u)+16)) = uint32(arN)
	acz = fh*ix + sU*AI + k7*AG + b3*sT + b4*act + acv>>(uint(iA)%64)
	acA = acz + pH
	arO = acz - acA&pK
	*(*uint32)(unsafe.Add(a, uint32(u)+36)) = uint32(arO)
	acB = acj - ack&acw + acA>>(uint(pI)%64)*19
	acC = acB + iz
	arP = acl - acm&pK + int64(uint64(acC)>>(uint(iA)%64))
	*(*uint32)(unsafe.Add(a, uint32(u)+4)) = uint32(arP)
	arQ = acB - acC&pJ
	*(*uint32)(unsafe.Add(a, uint32(u))) = uint32(arQ)
	v = b + 48
	Hz = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dG = 1
	fj = base.I64_extend_i32_s(Hz << (uint(dG) % 32))
	AJ = base.I64_extend_i32_s(Hz)
	HA = *(*int32)(unsafe.Add(a, uint32(v)+16))
	fk = base.I64_extend_i32_s(HA)
	HB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	k9 = base.I64_extend_i32_s(HB << (uint(dG) % 32))
	wc = *(*int32)(unsafe.Add(a, uint32(v)+20))
	la = base.I64_extend_i32_s(wc << (uint(dG) % 32))
	HC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b6 = base.I64_extend_i32_s(HC << (uint(dG) % 32))
	wd = *(*int32)(unsafe.Add(a, uint32(v)+24))
	iB = base.I64_extend_i32_s(wd)
	HD = *(*int32)(unsafe.Add(a, uint32(v)))
	b7 = base.I64_extend_i32_s(HD << (uint(dG) % 32))
	HE = *(*int32)(unsafe.Add(a, uint32(v)+32))
	HF = 19
	iC = base.I64_extend_i32_s(HE * HF)
	sV = base.I64_extend_i32_s(HE)
	HG = *(*int32)(unsafe.Add(a, uint32(v)+36))
	we = 38
	b8 = base.I64_extend_i32_s(HG * we)
	wf = *(*int32)(unsafe.Add(a, uint32(v)+28))
	AK = base.I64_extend_i32_s(wf << (uint(dG) % 32))
	sW = base.I64_extend_i32_s(wc)
	pL = base.I64_extend_i32_s(HB)
	pM = base.I64_extend_i32_s(wf * we)
	AL = base.I64_extend_i32_s(wf)
	acD = b6*fj + pL*pL + b7*fk + pM*AL + iC*base.I64_extend_i32_s(wd<<(uint(dG)%32)) + b8*la
	iD = 33554432
	acE = acD + iD
	iE = 26
	acF = b6*fk + k9*AJ + sW*b7 + iC*AK + b8*iB + acE>>(uint(iE)%64)
	pN = 16777216
	acG = acF + pN
	pO = 25
	acH = fj*AJ + fk*k9 + la*b6 + iB*b7 + iC*sV + b8*AK + acG>>(uint(pO)%64)
	acI = acH + iD
	pP = 4227858432
	arR = acH - acI&pP
	*(*uint32)(unsafe.Add(a, uint32(v)+24)) = uint32(arR)
	acJ = base.I64_extend_i32_s(HC)
	AM = base.I64_extend_i32_s(wd * HF)
	AN = base.I64_extend_i32_s(HA << (uint(dG) % 32))
	acK = base.I64_extend_i32_s(HD)
	acL = base.I64_extend_i32_s(wc*we)*sW + acK*acK + AM*AN + fj*pM + iC*k9 + b6*b8
	acM = acL + iD
	acN = la*AM + b7*acJ + fk*pM + iC*fj + b8*pL + acM>>(uint(iE)%64)
	acO = acN + pN
	acP = b7*pL + b6*acJ + AM*iB + la*pM + iC*AN + b8*fj + acO>>(uint(pO)%64)
	acQ = acP + iD
	arS = acP - acQ&pP
	*(*uint32)(unsafe.Add(a, uint32(v)+8)) = uint32(arS)
	acR = k9*sW + fk*fj + b6*iB + b7*AL + b8*sV + acI>>(uint(iE)%64)
	acS = acR + pN
	pQ = 4261412864
	arT = acR - acS&pQ
	*(*uint32)(unsafe.Add(a, uint32(v)+28)) = uint32(arT)
	acT = b7*AJ + b6*pL + iB*pM + iC*la + b8*fk + acQ>>(uint(iE)%64)
	acU = acT + pN
	arU = acT - acU&pQ
	*(*uint32)(unsafe.Add(a, uint32(v)+12)) = uint32(arU)
	acV = base.I64_extend_i32_s(HG)
	acW = iB*k9 + fk*fk + fj*la + b6*AK + b7*sV + b8*acV + acS>>(uint(pO)%64)
	acX = acW + iD
	arV = acW - acX&pP
	*(*uint32)(unsafe.Add(a, uint32(v)+32)) = uint32(arV)
	acY = -67108864
	acZ = acD - acE&acY + acU>>(uint(pO)%64)
	ac0 = acZ + iD
	arW = acF - acG&pQ + int64(uint64(ac0)>>(uint(iE)%64))
	*(*uint32)(unsafe.Add(a, uint32(v)+20)) = uint32(arW)
	arX = acZ - ac0&pP
	*(*uint32)(unsafe.Add(a, uint32(v)+16)) = uint32(arX)
	ac1 = fj*iB + sW*AN + k9*AL + b6*sV + b7*acV + acX>>(uint(iE)%64)
	ac2 = ac1 + pN
	arY = ac1 - ac2&pQ
	*(*uint32)(unsafe.Add(a, uint32(v)+36)) = uint32(arY)
	ac3 = acL - acM&acY + ac2>>(uint(pO)%64)*19
	ac4 = ac3 + iD
	arZ = acN - acO&pQ + int64(uint64(ac4)>>(uint(iE)%64))
	*(*uint32)(unsafe.Add(a, uint32(v)+4)) = uint32(arZ)
	ar0 = ac3 - ac4&pP
	*(*uint32)(unsafe.Add(a, uint32(v))) = uint32(ar0)
	w = b + 48
	HH = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dH = 1
	fl = base.I64_extend_i32_s(HH << (uint(dH) % 32))
	AO = base.I64_extend_i32_s(HH)
	HI = *(*int32)(unsafe.Add(a, uint32(w)+16))
	fm = base.I64_extend_i32_s(HI)
	HJ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	lb = base.I64_extend_i32_s(HJ << (uint(dH) % 32))
	wg = *(*int32)(unsafe.Add(a, uint32(w)+20))
	lc = base.I64_extend_i32_s(wg << (uint(dH) % 32))
	HK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b9 = base.I64_extend_i32_s(HK << (uint(dH) % 32))
	wh = *(*int32)(unsafe.Add(a, uint32(w)+24))
	iF = base.I64_extend_i32_s(wh)
	HL = *(*int32)(unsafe.Add(a, uint32(w)))
	ca = base.I64_extend_i32_s(HL << (uint(dH) % 32))
	HM = *(*int32)(unsafe.Add(a, uint32(w)+32))
	HN = 19
	iG = base.I64_extend_i32_s(HM * HN)
	sX = base.I64_extend_i32_s(HM)
	HO = *(*int32)(unsafe.Add(a, uint32(w)+36))
	wi = 38
	cb = base.I64_extend_i32_s(HO * wi)
	wj = *(*int32)(unsafe.Add(a, uint32(w)+28))
	AP = base.I64_extend_i32_s(wj << (uint(dH) % 32))
	sY = base.I64_extend_i32_s(wg)
	pR = base.I64_extend_i32_s(HJ)
	pS = base.I64_extend_i32_s(wj * wi)
	AQ = base.I64_extend_i32_s(wj)
	ac5 = b9*fl + pR*pR + ca*fm + pS*AQ + iG*base.I64_extend_i32_s(wh<<(uint(dH)%32)) + cb*lc
	iH = 33554432
	ac6 = ac5 + iH
	iI = 26
	ac7 = b9*fm + lb*AO + sY*ca + iG*AP + cb*iF + ac6>>(uint(iI)%64)
	pT = 16777216
	ac8 = ac7 + pT
	pU = 25
	ac9 = fl*AO + fm*lb + lc*b9 + iF*ca + iG*sX + cb*AP + ac8>>(uint(pU)%64)
	ada = ac9 + iH
	pV = 4227858432
	ar1 = ac9 - ada&pV
	*(*uint32)(unsafe.Add(a, uint32(w)+24)) = uint32(ar1)
	adb = base.I64_extend_i32_s(HK)
	AR = base.I64_extend_i32_s(wh * HN)
	AS = base.I64_extend_i32_s(HI << (uint(dH) % 32))
	adc = base.I64_extend_i32_s(HL)
	add = base.I64_extend_i32_s(wg*wi)*sY + adc*adc + AR*AS + fl*pS + iG*lb + b9*cb
	ade = add + iH
	adf = lc*AR + ca*adb + fm*pS + iG*fl + cb*pR + ade>>(uint(iI)%64)
	adg = adf + pT
	adh = ca*pR + b9*adb + AR*iF + lc*pS + iG*AS + cb*fl + adg>>(uint(pU)%64)
	adi = adh + iH
	ar2 = adh - adi&pV
	*(*uint32)(unsafe.Add(a, uint32(w)+8)) = uint32(ar2)
	adj = lb*sY + fm*fl + b9*iF + ca*AQ + cb*sX + ada>>(uint(iI)%64)
	adk = adj + pT
	pW = 4261412864
	ar3 = adj - adk&pW
	*(*uint32)(unsafe.Add(a, uint32(w)+28)) = uint32(ar3)
	adl = ca*AO + b9*pR + iF*pS + iG*lc + cb*fm + adi>>(uint(iI)%64)
	adm = adl + pT
	ar4 = adl - adm&pW
	*(*uint32)(unsafe.Add(a, uint32(w)+12)) = uint32(ar4)
	adn = base.I64_extend_i32_s(HO)
	ado = iF*lb + fm*fm + fl*lc + b9*AP + ca*sX + cb*adn + adk>>(uint(pU)%64)
	adp = ado + iH
	ar5 = ado - adp&pV
	*(*uint32)(unsafe.Add(a, uint32(w)+32)) = uint32(ar5)
	adq = -67108864
	adr = ac5 - ac6&adq + adm>>(uint(pU)%64)
	ads = adr + iH
	ar6 = ac7 - ac8&pW + int64(uint64(ads)>>(uint(iI)%64))
	*(*uint32)(unsafe.Add(a, uint32(w)+20)) = uint32(ar6)
	ar7 = adr - ads&pV
	*(*uint32)(unsafe.Add(a, uint32(w)+16)) = uint32(ar7)
	adt = fl*iF + sY*AS + lb*AQ + b9*sX + ca*adn + adp>>(uint(iI)%64)
	adu = adt + pT
	ar8 = adt - adu&pW
	*(*uint32)(unsafe.Add(a, uint32(w)+36)) = uint32(ar8)
	adv = add - ade&adq + adu>>(uint(pU)%64)*19
	adw = adv + iH
	ar9 = adf - adg&pW + int64(uint64(adw)>>(uint(iI)%64))
	*(*uint32)(unsafe.Add(a, uint32(w)+4)) = uint32(ar9)
	asa = adv - adw&pV
	*(*uint32)(unsafe.Add(a, uint32(w))) = uint32(asa)
	x = b + 48
	HP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dI = 1
	fn = base.I64_extend_i32_s(HP << (uint(dI) % 32))
	AT = base.I64_extend_i32_s(HP)
	HQ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	fo = base.I64_extend_i32_s(HQ)
	HR = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ld = base.I64_extend_i32_s(HR << (uint(dI) % 32))
	wk = *(*int32)(unsafe.Add(a, uint32(x)+20))
	le = base.I64_extend_i32_s(wk << (uint(dI) % 32))
	HS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cc = base.I64_extend_i32_s(HS << (uint(dI) % 32))
	wl = *(*int32)(unsafe.Add(a, uint32(x)+24))
	iJ = base.I64_extend_i32_s(wl)
	HT = *(*int32)(unsafe.Add(a, uint32(x)))
	cd = base.I64_extend_i32_s(HT << (uint(dI) % 32))
	HU = *(*int32)(unsafe.Add(a, uint32(x)+32))
	HV = 19
	iK = base.I64_extend_i32_s(HU * HV)
	sZ = base.I64_extend_i32_s(HU)
	HW = *(*int32)(unsafe.Add(a, uint32(x)+36))
	wm = 38
	ce = base.I64_extend_i32_s(HW * wm)
	wn = *(*int32)(unsafe.Add(a, uint32(x)+28))
	AU = base.I64_extend_i32_s(wn << (uint(dI) % 32))
	s0 = base.I64_extend_i32_s(wk)
	pX = base.I64_extend_i32_s(HR)
	pY = base.I64_extend_i32_s(wn * wm)
	AV = base.I64_extend_i32_s(wn)
	adx = cc*fn + pX*pX + cd*fo + pY*AV + iK*base.I64_extend_i32_s(wl<<(uint(dI)%32)) + ce*le
	iL = 33554432
	ady = adx + iL
	iM = 26
	adz = cc*fo + ld*AT + s0*cd + iK*AU + ce*iJ + ady>>(uint(iM)%64)
	pZ = 16777216
	adA = adz + pZ
	p0 = 25
	adB = fn*AT + fo*ld + le*cc + iJ*cd + iK*sZ + ce*AU + adA>>(uint(p0)%64)
	adC = adB + iL
	p1 = 4227858432
	asb = adB - adC&p1
	*(*uint32)(unsafe.Add(a, uint32(x)+24)) = uint32(asb)
	adD = base.I64_extend_i32_s(HS)
	AW = base.I64_extend_i32_s(wl * HV)
	AX = base.I64_extend_i32_s(HQ << (uint(dI) % 32))
	adE = base.I64_extend_i32_s(HT)
	adF = base.I64_extend_i32_s(wk*wm)*s0 + adE*adE + AW*AX + fn*pY + iK*ld + cc*ce
	adG = adF + iL
	adH = le*AW + cd*adD + fo*pY + iK*fn + ce*pX + adG>>(uint(iM)%64)
	adI = adH + pZ
	adJ = cd*pX + cc*adD + AW*iJ + le*pY + iK*AX + ce*fn + adI>>(uint(p0)%64)
	adK = adJ + iL
	asc = adJ - adK&p1
	*(*uint32)(unsafe.Add(a, uint32(x)+8)) = uint32(asc)
	adL = ld*s0 + fo*fn + cc*iJ + cd*AV + ce*sZ + adC>>(uint(iM)%64)
	adM = adL + pZ
	p2 = 4261412864
	asd = adL - adM&p2
	*(*uint32)(unsafe.Add(a, uint32(x)+28)) = uint32(asd)
	adN = cd*AT + cc*pX + iJ*pY + iK*le + ce*fo + adK>>(uint(iM)%64)
	adO = adN + pZ
	ase = adN - adO&p2
	*(*uint32)(unsafe.Add(a, uint32(x)+12)) = uint32(ase)
	adP = base.I64_extend_i32_s(HW)
	adQ = iJ*ld + fo*fo + fn*le + cc*AU + cd*sZ + ce*adP + adM>>(uint(p0)%64)
	adR = adQ + iL
	asf = adQ - adR&p1
	*(*uint32)(unsafe.Add(a, uint32(x)+32)) = uint32(asf)
	adS = -67108864
	adT = adx - ady&adS + adO>>(uint(p0)%64)
	adU = adT + iL
	asg = adz - adA&p2 + int64(uint64(adU)>>(uint(iM)%64))
	*(*uint32)(unsafe.Add(a, uint32(x)+20)) = uint32(asg)
	ash = adT - adU&p1
	*(*uint32)(unsafe.Add(a, uint32(x)+16)) = uint32(ash)
	adV = fn*iJ + s0*AX + ld*AV + cc*sZ + cd*adP + adR>>(uint(iM)%64)
	adW = adV + pZ
	asi = adV - adW&p2
	*(*uint32)(unsafe.Add(a, uint32(x)+36)) = uint32(asi)
	adX = adF - adG&adS + adW>>(uint(p0)%64)*19
	adY = adX + iL
	asj = adH - adI&p2 + int64(uint64(adY)>>(uint(iM)%64))
	*(*uint32)(unsafe.Add(a, uint32(x)+4)) = uint32(asj)
	ask = adX - adY&p1
	*(*uint32)(unsafe.Add(a, uint32(x))) = uint32(ask)
	y = b + 48
	HX = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dJ = 1
	fp = base.I64_extend_i32_s(HX << (uint(dJ) % 32))
	AY = base.I64_extend_i32_s(HX)
	HY = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fq = base.I64_extend_i32_s(HY)
	HZ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	lf = base.I64_extend_i32_s(HZ << (uint(dJ) % 32))
	wo = *(*int32)(unsafe.Add(a, uint32(y)+20))
	lg = base.I64_extend_i32_s(wo << (uint(dJ) % 32))
	H0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cf = base.I64_extend_i32_s(H0 << (uint(dJ) % 32))
	wp = *(*int32)(unsafe.Add(a, uint32(y)+24))
	iN = base.I64_extend_i32_s(wp)
	H1 = *(*int32)(unsafe.Add(a, uint32(y)))
	cg = base.I64_extend_i32_s(H1 << (uint(dJ) % 32))
	H2 = *(*int32)(unsafe.Add(a, uint32(y)+32))
	H3 = 19
	iO = base.I64_extend_i32_s(H2 * H3)
	s1 = base.I64_extend_i32_s(H2)
	H4 = *(*int32)(unsafe.Add(a, uint32(y)+36))
	wq = 38
	ch = base.I64_extend_i32_s(H4 * wq)
	wr = *(*int32)(unsafe.Add(a, uint32(y)+28))
	AZ = base.I64_extend_i32_s(wr << (uint(dJ) % 32))
	s2 = base.I64_extend_i32_s(wo)
	p3 = base.I64_extend_i32_s(HZ)
	p4 = base.I64_extend_i32_s(wr * wq)
	A0 = base.I64_extend_i32_s(wr)
	adZ = cf*fp + p3*p3 + cg*fq + p4*A0 + iO*base.I64_extend_i32_s(wp<<(uint(dJ)%32)) + ch*lg
	iP = 33554432
	ad0 = adZ + iP
	iQ = 26
	ad1 = cf*fq + lf*AY + s2*cg + iO*AZ + ch*iN + ad0>>(uint(iQ)%64)
	p5 = 16777216
	ad2 = ad1 + p5
	p6 = 25
	ad3 = fp*AY + fq*lf + lg*cf + iN*cg + iO*s1 + ch*AZ + ad2>>(uint(p6)%64)
	ad4 = ad3 + iP
	p7 = 4227858432
	asl = ad3 - ad4&p7
	*(*uint32)(unsafe.Add(a, uint32(y)+24)) = uint32(asl)
	ad5 = base.I64_extend_i32_s(H0)
	A1 = base.I64_extend_i32_s(wp * H3)
	A2 = base.I64_extend_i32_s(HY << (uint(dJ) % 32))
	ad6 = base.I64_extend_i32_s(H1)
	ad7 = base.I64_extend_i32_s(wo*wq)*s2 + ad6*ad6 + A1*A2 + fp*p4 + iO*lf + cf*ch
	ad8 = ad7 + iP
	ad9 = lg*A1 + cg*ad5 + fq*p4 + iO*fp + ch*p3 + ad8>>(uint(iQ)%64)
	aea = ad9 + p5
	aeb = cg*p3 + cf*ad5 + A1*iN + lg*p4 + iO*A2 + ch*fp + aea>>(uint(p6)%64)
	aec = aeb + iP
	asm = aeb - aec&p7
	*(*uint32)(unsafe.Add(a, uint32(y)+8)) = uint32(asm)
	aed = lf*s2 + fq*fp + cf*iN + cg*A0 + ch*s1 + ad4>>(uint(iQ)%64)
	aee = aed + p5
	p8 = 4261412864
	asn = aed - aee&p8
	*(*uint32)(unsafe.Add(a, uint32(y)+28)) = uint32(asn)
	aef = cg*AY + cf*p3 + iN*p4 + iO*lg + ch*fq + aec>>(uint(iQ)%64)
	aeg = aef + p5
	aso = aef - aeg&p8
	*(*uint32)(unsafe.Add(a, uint32(y)+12)) = uint32(aso)
	aeh = base.I64_extend_i32_s(H4)
	aei = iN*lf + fq*fq + fp*lg + cf*AZ + cg*s1 + ch*aeh + aee>>(uint(p6)%64)
	aej = aei + iP
	asp = aei - aej&p7
	*(*uint32)(unsafe.Add(a, uint32(y)+32)) = uint32(asp)
	aek = -67108864
	ael = adZ - ad0&aek + aeg>>(uint(p6)%64)
	aem = ael + iP
	asq = ad1 - ad2&p8 + int64(uint64(aem)>>(uint(iQ)%64))
	*(*uint32)(unsafe.Add(a, uint32(y)+20)) = uint32(asq)
	asr = ael - aem&p7
	*(*uint32)(unsafe.Add(a, uint32(y)+16)) = uint32(asr)
	aen = fp*iN + s2*A2 + lf*A0 + cf*s1 + cg*aeh + aej>>(uint(iQ)%64)
	aeo = aen + p5
	ass = aen - aeo&p8
	*(*uint32)(unsafe.Add(a, uint32(y)+36)) = uint32(ass)
	aep = ad7 - ad8&aek + aeo>>(uint(p6)%64)*19
	aeq = aep + iP
	ast = ad9 - aea&p8 + int64(uint64(aeq)>>(uint(iQ)%64))
	*(*uint32)(unsafe.Add(a, uint32(y)+4)) = uint32(ast)
	asu = aep - aeq&p7
	*(*uint32)(unsafe.Add(a, uint32(y))) = uint32(asu)
	z = b + 48
	H5 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dK = 1
	fr = base.I64_extend_i32_s(H5 << (uint(dK) % 32))
	A3 = base.I64_extend_i32_s(H5)
	H6 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	fs = base.I64_extend_i32_s(H6)
	H7 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	lh = base.I64_extend_i32_s(H7 << (uint(dK) % 32))
	ws = *(*int32)(unsafe.Add(a, uint32(z)+20))
	li = base.I64_extend_i32_s(ws << (uint(dK) % 32))
	H8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ci = base.I64_extend_i32_s(H8 << (uint(dK) % 32))
	wt = *(*int32)(unsafe.Add(a, uint32(z)+24))
	iR = base.I64_extend_i32_s(wt)
	H9 = *(*int32)(unsafe.Add(a, uint32(z)))
	cj = base.I64_extend_i32_s(H9 << (uint(dK) % 32))
	Ia = *(*int32)(unsafe.Add(a, uint32(z)+32))
	Ib = 19
	iS = base.I64_extend_i32_s(Ia * Ib)
	s3 = base.I64_extend_i32_s(Ia)
	Ic = *(*int32)(unsafe.Add(a, uint32(z)+36))
	wu = 38
	ck = base.I64_extend_i32_s(Ic * wu)
	wv = *(*int32)(unsafe.Add(a, uint32(z)+28))
	A4 = base.I64_extend_i32_s(wv << (uint(dK) % 32))
	s4 = base.I64_extend_i32_s(ws)
	p9 = base.I64_extend_i32_s(H7)
	qa = base.I64_extend_i32_s(wv * wu)
	A5 = base.I64_extend_i32_s(wv)
	aer = ci*fr + p9*p9 + cj*fs + qa*A5 + iS*base.I64_extend_i32_s(wt<<(uint(dK)%32)) + ck*li
	iT = 33554432
	aes = aer + iT
	iU = 26
	aet = ci*fs + lh*A3 + s4*cj + iS*A4 + ck*iR + aes>>(uint(iU)%64)
	qb = 16777216
	aeu = aet + qb
	qc = 25
	aev = fr*A3 + fs*lh + li*ci + iR*cj + iS*s3 + ck*A4 + aeu>>(uint(qc)%64)
	aew = aev + iT
	qd = 4227858432
	asv = aev - aew&qd
	*(*uint32)(unsafe.Add(a, uint32(z)+24)) = uint32(asv)
	aex = base.I64_extend_i32_s(H8)
	A6 = base.I64_extend_i32_s(wt * Ib)
	A7 = base.I64_extend_i32_s(H6 << (uint(dK) % 32))
	aey = base.I64_extend_i32_s(H9)
	aez = base.I64_extend_i32_s(ws*wu)*s4 + aey*aey + A6*A7 + fr*qa + iS*lh + ci*ck
	aeA = aez + iT
	aeB = li*A6 + cj*aex + fs*qa + iS*fr + ck*p9 + aeA>>(uint(iU)%64)
	aeC = aeB + qb
	aeD = cj*p9 + ci*aex + A6*iR + li*qa + iS*A7 + ck*fr + aeC>>(uint(qc)%64)
	aeE = aeD + iT
	asw = aeD - aeE&qd
	*(*uint32)(unsafe.Add(a, uint32(z)+8)) = uint32(asw)
	aeF = lh*s4 + fs*fr + ci*iR + cj*A5 + ck*s3 + aew>>(uint(iU)%64)
	aeG = aeF + qb
	qe = 4261412864
	asx = aeF - aeG&qe
	*(*uint32)(unsafe.Add(a, uint32(z)+28)) = uint32(asx)
	aeH = cj*A3 + ci*p9 + iR*qa + iS*li + ck*fs + aeE>>(uint(iU)%64)
	aeI = aeH + qb
	asy = aeH - aeI&qe
	*(*uint32)(unsafe.Add(a, uint32(z)+12)) = uint32(asy)
	aeJ = base.I64_extend_i32_s(Ic)
	aeK = iR*lh + fs*fs + fr*li + ci*A4 + cj*s3 + ck*aeJ + aeG>>(uint(qc)%64)
	aeL = aeK + iT
	asz = aeK - aeL&qd
	*(*uint32)(unsafe.Add(a, uint32(z)+32)) = uint32(asz)
	aeM = -67108864
	aeN = aer - aes&aeM + aeI>>(uint(qc)%64)
	aeO = aeN + iT
	asA = aet - aeu&qe + int64(uint64(aeO)>>(uint(iU)%64))
	*(*uint32)(unsafe.Add(a, uint32(z)+20)) = uint32(asA)
	asB = aeN - aeO&qd
	*(*uint32)(unsafe.Add(a, uint32(z)+16)) = uint32(asB)
	aeP = fr*iR + s4*A7 + lh*A5 + ci*s3 + cj*aeJ + aeL>>(uint(iU)%64)
	aeQ = aeP + qb
	asC = aeP - aeQ&qe
	*(*uint32)(unsafe.Add(a, uint32(z)+36)) = uint32(asC)
	aeR = aez - aeA&aeM + aeQ>>(uint(qc)%64)*19
	aeS = aeR + iT
	asD = aeB - aeC&qe + int64(uint64(aeS)>>(uint(iU)%64))
	*(*uint32)(unsafe.Add(a, uint32(z)+4)) = uint32(asD)
	asE = aeR - aeS&qd
	*(*uint32)(unsafe.Add(a, uint32(z))) = uint32(asE)
	A = b + 48
	Id = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dL = 1
	ft = base.I64_extend_i32_s(Id << (uint(dL) % 32))
	A8 = base.I64_extend_i32_s(Id)
	Ie = *(*int32)(unsafe.Add(a, uint32(A)+16))
	fu = base.I64_extend_i32_s(Ie)
	If = *(*int32)(unsafe.Add(a, uint32(A)+8))
	lj = base.I64_extend_i32_s(If << (uint(dL) % 32))
	ww = *(*int32)(unsafe.Add(a, uint32(A)+20))
	lk = base.I64_extend_i32_s(ww << (uint(dL) % 32))
	Ig = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cl = base.I64_extend_i32_s(Ig << (uint(dL) % 32))
	wx = *(*int32)(unsafe.Add(a, uint32(A)+24))
	iV = base.I64_extend_i32_s(wx)
	Ih = *(*int32)(unsafe.Add(a, uint32(A)))
	cm = base.I64_extend_i32_s(Ih << (uint(dL) % 32))
	Ii = *(*int32)(unsafe.Add(a, uint32(A)+32))
	Ij = 19
	iW = base.I64_extend_i32_s(Ii * Ij)
	s5 = base.I64_extend_i32_s(Ii)
	Ik = *(*int32)(unsafe.Add(a, uint32(A)+36))
	wy = 38
	cn = base.I64_extend_i32_s(Ik * wy)
	wz = *(*int32)(unsafe.Add(a, uint32(A)+28))
	A9 = base.I64_extend_i32_s(wz << (uint(dL) % 32))
	s6 = base.I64_extend_i32_s(ww)
	qf = base.I64_extend_i32_s(If)
	qg = base.I64_extend_i32_s(wz * wy)
	Ba = base.I64_extend_i32_s(wz)
	aeT = cl*ft + qf*qf + cm*fu + qg*Ba + iW*base.I64_extend_i32_s(wx<<(uint(dL)%32)) + cn*lk
	iX = 33554432
	aeU = aeT + iX
	iY = 26
	aeV = cl*fu + lj*A8 + s6*cm + iW*A9 + cn*iV + aeU>>(uint(iY)%64)
	qh = 16777216
	aeW = aeV + qh
	qi = 25
	aeX = ft*A8 + fu*lj + lk*cl + iV*cm + iW*s5 + cn*A9 + aeW>>(uint(qi)%64)
	aeY = aeX + iX
	qj = 4227858432
	asF = aeX - aeY&qj
	*(*uint32)(unsafe.Add(a, uint32(A)+24)) = uint32(asF)
	aeZ = base.I64_extend_i32_s(Ig)
	Bb = base.I64_extend_i32_s(wx * Ij)
	Bc = base.I64_extend_i32_s(Ie << (uint(dL) % 32))
	ae0 = base.I64_extend_i32_s(Ih)
	ae1 = base.I64_extend_i32_s(ww*wy)*s6 + ae0*ae0 + Bb*Bc + ft*qg + iW*lj + cl*cn
	ae2 = ae1 + iX
	ae3 = lk*Bb + cm*aeZ + fu*qg + iW*ft + cn*qf + ae2>>(uint(iY)%64)
	ae4 = ae3 + qh
	ae5 = cm*qf + cl*aeZ + Bb*iV + lk*qg + iW*Bc + cn*ft + ae4>>(uint(qi)%64)
	ae6 = ae5 + iX
	asG = ae5 - ae6&qj
	*(*uint32)(unsafe.Add(a, uint32(A)+8)) = uint32(asG)
	ae7 = lj*s6 + fu*ft + cl*iV + cm*Ba + cn*s5 + aeY>>(uint(iY)%64)
	ae8 = ae7 + qh
	qk = 4261412864
	asH = ae7 - ae8&qk
	*(*uint32)(unsafe.Add(a, uint32(A)+28)) = uint32(asH)
	ae9 = cm*A8 + cl*qf + iV*qg + iW*lk + cn*fu + ae6>>(uint(iY)%64)
	afa = ae9 + qh
	asI = ae9 - afa&qk
	*(*uint32)(unsafe.Add(a, uint32(A)+12)) = uint32(asI)
	afb = base.I64_extend_i32_s(Ik)
	afc = iV*lj + fu*fu + ft*lk + cl*A9 + cm*s5 + cn*afb + ae8>>(uint(qi)%64)
	afd = afc + iX
	asJ = afc - afd&qj
	*(*uint32)(unsafe.Add(a, uint32(A)+32)) = uint32(asJ)
	afe = -67108864
	aff = aeT - aeU&afe + afa>>(uint(qi)%64)
	afg = aff + iX
	asK = aeV - aeW&qk + int64(uint64(afg)>>(uint(iY)%64))
	*(*uint32)(unsafe.Add(a, uint32(A)+20)) = uint32(asK)
	asL = aff - afg&qj
	*(*uint32)(unsafe.Add(a, uint32(A)+16)) = uint32(asL)
	afh = ft*iV + s6*Bc + lj*Ba + cl*s5 + cm*afb + afd>>(uint(iY)%64)
	afi = afh + qh
	asM = afh - afi&qk
	*(*uint32)(unsafe.Add(a, uint32(A)+36)) = uint32(asM)
	afj = ae1 - ae2&afe + afi>>(uint(qi)%64)*19
	afk = afj + iX
	asN = ae3 - ae4&qk + int64(uint64(afk)>>(uint(iY)%64))
	*(*uint32)(unsafe.Add(a, uint32(A)+4)) = uint32(asN)
	asO = afj - afk&qj
	*(*uint32)(unsafe.Add(a, uint32(A))) = uint32(asO)
	B = b + 48
	Il = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dM = 1
	fv = base.I64_extend_i32_s(Il << (uint(dM) % 32))
	Bd = base.I64_extend_i32_s(Il)
	Im = *(*int32)(unsafe.Add(a, uint32(B)+16))
	fw = base.I64_extend_i32_s(Im)
	In = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ll = base.I64_extend_i32_s(In << (uint(dM) % 32))
	wA = *(*int32)(unsafe.Add(a, uint32(B)+20))
	lm = base.I64_extend_i32_s(wA << (uint(dM) % 32))
	Io = *(*int32)(unsafe.Add(a, uint32(B)+4))
	co = base.I64_extend_i32_s(Io << (uint(dM) % 32))
	wB = *(*int32)(unsafe.Add(a, uint32(B)+24))
	iZ = base.I64_extend_i32_s(wB)
	Ip = *(*int32)(unsafe.Add(a, uint32(B)))
	cp = base.I64_extend_i32_s(Ip << (uint(dM) % 32))
	Iq = *(*int32)(unsafe.Add(a, uint32(B)+32))
	Ir = 19
	i0 = base.I64_extend_i32_s(Iq * Ir)
	s7 = base.I64_extend_i32_s(Iq)
	Is = *(*int32)(unsafe.Add(a, uint32(B)+36))
	wC = 38
	cq = base.I64_extend_i32_s(Is * wC)
	wD = *(*int32)(unsafe.Add(a, uint32(B)+28))
	Be = base.I64_extend_i32_s(wD << (uint(dM) % 32))
	s8 = base.I64_extend_i32_s(wA)
	ql = base.I64_extend_i32_s(In)
	qm = base.I64_extend_i32_s(wD * wC)
	Bf = base.I64_extend_i32_s(wD)
	afl = co*fv + ql*ql + cp*fw + qm*Bf + i0*base.I64_extend_i32_s(wB<<(uint(dM)%32)) + cq*lm
	i1 = 33554432
	afm = afl + i1
	i2 = 26
	afn = co*fw + ll*Bd + s8*cp + i0*Be + cq*iZ + afm>>(uint(i2)%64)
	qn = 16777216
	afo = afn + qn
	qo = 25
	afp = fv*Bd + fw*ll + lm*co + iZ*cp + i0*s7 + cq*Be + afo>>(uint(qo)%64)
	afq = afp + i1
	qp = 4227858432
	asP = afp - afq&qp
	*(*uint32)(unsafe.Add(a, uint32(B)+24)) = uint32(asP)
	afr = base.I64_extend_i32_s(Io)
	Bg = base.I64_extend_i32_s(wB * Ir)
	Bh = base.I64_extend_i32_s(Im << (uint(dM) % 32))
	afs = base.I64_extend_i32_s(Ip)
	aft = base.I64_extend_i32_s(wA*wC)*s8 + afs*afs + Bg*Bh + fv*qm + i0*ll + co*cq
	afu = aft + i1
	afv = lm*Bg + cp*afr + fw*qm + i0*fv + cq*ql + afu>>(uint(i2)%64)
	afw = afv + qn
	afx = cp*ql + co*afr + Bg*iZ + lm*qm + i0*Bh + cq*fv + afw>>(uint(qo)%64)
	afy = afx + i1
	asQ = afx - afy&qp
	*(*uint32)(unsafe.Add(a, uint32(B)+8)) = uint32(asQ)
	afz = ll*s8 + fw*fv + co*iZ + cp*Bf + cq*s7 + afq>>(uint(i2)%64)
	afA = afz + qn
	qq = 4261412864
	asR = afz - afA&qq
	*(*uint32)(unsafe.Add(a, uint32(B)+28)) = uint32(asR)
	afB = cp*Bd + co*ql + iZ*qm + i0*lm + cq*fw + afy>>(uint(i2)%64)
	afC = afB + qn
	asS = afB - afC&qq
	*(*uint32)(unsafe.Add(a, uint32(B)+12)) = uint32(asS)
	afD = base.I64_extend_i32_s(Is)
	afE = iZ*ll + fw*fw + fv*lm + co*Be + cp*s7 + cq*afD + afA>>(uint(qo)%64)
	afF = afE + i1
	asT = afE - afF&qp
	*(*uint32)(unsafe.Add(a, uint32(B)+32)) = uint32(asT)
	afG = -67108864
	afH = afl - afm&afG + afC>>(uint(qo)%64)
	afI = afH + i1
	asU = afn - afo&qq + int64(uint64(afI)>>(uint(i2)%64))
	*(*uint32)(unsafe.Add(a, uint32(B)+20)) = uint32(asU)
	asV = afH - afI&qp
	*(*uint32)(unsafe.Add(a, uint32(B)+16)) = uint32(asV)
	afJ = fv*iZ + s8*Bh + ll*Bf + co*s7 + cp*afD + afF>>(uint(i2)%64)
	afK = afJ + qn
	asW = afJ - afK&qq
	*(*uint32)(unsafe.Add(a, uint32(B)+36)) = uint32(asW)
	afL = aft - afu&afG + afK>>(uint(qo)%64)*19
	afM = afL + i1
	asX = afv - afw&qq + int64(uint64(afM)>>(uint(i2)%64))
	*(*uint32)(unsafe.Add(a, uint32(B)+4)) = uint32(asX)
	asY = afL - afM&qp
	*(*uint32)(unsafe.Add(a, uint32(B))) = uint32(asY)
	C = b + 48
	It = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dN = 1
	fx = base.I64_extend_i32_s(It << (uint(dN) % 32))
	Bi = base.I64_extend_i32_s(It)
	Iu = *(*int32)(unsafe.Add(a, uint32(C)+16))
	fy = base.I64_extend_i32_s(Iu)
	Iv = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ln = base.I64_extend_i32_s(Iv << (uint(dN) % 32))
	wE = *(*int32)(unsafe.Add(a, uint32(C)+20))
	lo = base.I64_extend_i32_s(wE << (uint(dN) % 32))
	Iw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cr = base.I64_extend_i32_s(Iw << (uint(dN) % 32))
	wF = *(*int32)(unsafe.Add(a, uint32(C)+24))
	i3 = base.I64_extend_i32_s(wF)
	Ix = *(*int32)(unsafe.Add(a, uint32(C)))
	cs = base.I64_extend_i32_s(Ix << (uint(dN) % 32))
	Iy = *(*int32)(unsafe.Add(a, uint32(C)+32))
	Iz = 19
	i4 = base.I64_extend_i32_s(Iy * Iz)
	s9 = base.I64_extend_i32_s(Iy)
	IA = *(*int32)(unsafe.Add(a, uint32(C)+36))
	wG = 38
	ct = base.I64_extend_i32_s(IA * wG)
	wH = *(*int32)(unsafe.Add(a, uint32(C)+28))
	Bj = base.I64_extend_i32_s(wH << (uint(dN) % 32))
	ta = base.I64_extend_i32_s(wE)
	qr = base.I64_extend_i32_s(Iv)
	qs = base.I64_extend_i32_s(wH * wG)
	Bk = base.I64_extend_i32_s(wH)
	afN = cr*fx + qr*qr + cs*fy + qs*Bk + i4*base.I64_extend_i32_s(wF<<(uint(dN)%32)) + ct*lo
	i5 = 33554432
	afO = afN + i5
	i6 = 26
	afP = cr*fy + ln*Bi + ta*cs + i4*Bj + ct*i3 + afO>>(uint(i6)%64)
	qt = 16777216
	afQ = afP + qt
	qu = 25
	afR = fx*Bi + fy*ln + lo*cr + i3*cs + i4*s9 + ct*Bj + afQ>>(uint(qu)%64)
	afS = afR + i5
	qv = 4227858432
	asZ = afR - afS&qv
	*(*uint32)(unsafe.Add(a, uint32(C)+24)) = uint32(asZ)
	afT = base.I64_extend_i32_s(Iw)
	Bl = base.I64_extend_i32_s(wF * Iz)
	Bm = base.I64_extend_i32_s(Iu << (uint(dN) % 32))
	afU = base.I64_extend_i32_s(Ix)
	afV = base.I64_extend_i32_s(wE*wG)*ta + afU*afU + Bl*Bm + fx*qs + i4*ln + cr*ct
	afW = afV + i5
	afX = lo*Bl + cs*afT + fy*qs + i4*fx + ct*qr + afW>>(uint(i6)%64)
	afY = afX + qt
	afZ = cs*qr + cr*afT + Bl*i3 + lo*qs + i4*Bm + ct*fx + afY>>(uint(qu)%64)
	af0 = afZ + i5
	as0 = afZ - af0&qv
	*(*uint32)(unsafe.Add(a, uint32(C)+8)) = uint32(as0)
	af1 = ln*ta + fy*fx + cr*i3 + cs*Bk + ct*s9 + afS>>(uint(i6)%64)
	af2 = af1 + qt
	qw = 4261412864
	as1 = af1 - af2&qw
	*(*uint32)(unsafe.Add(a, uint32(C)+28)) = uint32(as1)
	af3 = cs*Bi + cr*qr + i3*qs + i4*lo + ct*fy + af0>>(uint(i6)%64)
	af4 = af3 + qt
	as2 = af3 - af4&qw
	*(*uint32)(unsafe.Add(a, uint32(C)+12)) = uint32(as2)
	af5 = base.I64_extend_i32_s(IA)
	af6 = i3*ln + fy*fy + fx*lo + cr*Bj + cs*s9 + ct*af5 + af2>>(uint(qu)%64)
	af7 = af6 + i5
	as3 = af6 - af7&qv
	*(*uint32)(unsafe.Add(a, uint32(C)+32)) = uint32(as3)
	af8 = -67108864
	af9 = afN - afO&af8 + af4>>(uint(qu)%64)
	aga = af9 + i5
	as4 = afP - afQ&qw + int64(uint64(aga)>>(uint(i6)%64))
	*(*uint32)(unsafe.Add(a, uint32(C)+20)) = uint32(as4)
	as5 = af9 - aga&qv
	*(*uint32)(unsafe.Add(a, uint32(C)+16)) = uint32(as5)
	agb = fx*i3 + ta*Bm + ln*Bk + cr*s9 + cs*af5 + af7>>(uint(i6)%64)
	agc = agb + qt
	as6 = agb - agc&qw
	*(*uint32)(unsafe.Add(a, uint32(C)+36)) = uint32(as6)
	agd = afV - afW&af8 + agc>>(uint(qu)%64)*19
	age = agd + i5
	as7 = afX - afY&qw + int64(uint64(age)>>(uint(i6)%64))
	*(*uint32)(unsafe.Add(a, uint32(C)+4)) = uint32(as7)
	as8 = agd - age&qv
	*(*uint32)(unsafe.Add(a, uint32(C))) = uint32(as8)
	O = b + 96
	S = b + 48
	Fn15331(m, O, S, O)
	a = m.M
	IB = *(*int32)(unsafe.Add(a, uint32(O)+12))
	dO = 1
	fz = base.I64_extend_i32_s(IB << (uint(dO) % 32))
	Bn = base.I64_extend_i32_s(IB)
	IC = *(*int32)(unsafe.Add(a, uint32(O)+16))
	fA = base.I64_extend_i32_s(IC)
	ID = *(*int32)(unsafe.Add(a, uint32(O)+8))
	lp = base.I64_extend_i32_s(ID << (uint(dO) % 32))
	wI = *(*int32)(unsafe.Add(a, uint32(O)+20))
	lq = base.I64_extend_i32_s(wI << (uint(dO) % 32))
	IE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cu = base.I64_extend_i32_s(IE << (uint(dO) % 32))
	wJ = *(*int32)(unsafe.Add(a, uint32(O)+24))
	i7 = base.I64_extend_i32_s(wJ)
	IF = *(*int32)(unsafe.Add(a, uint32(O)))
	cv = base.I64_extend_i32_s(IF << (uint(dO) % 32))
	IG = *(*int32)(unsafe.Add(a, uint32(O)+32))
	IH = 19
	i8 = base.I64_extend_i32_s(IG * IH)
	tb = base.I64_extend_i32_s(IG)
	II = *(*int32)(unsafe.Add(a, uint32(O)+36))
	wK = 38
	cw = base.I64_extend_i32_s(II * wK)
	wL = *(*int32)(unsafe.Add(a, uint32(O)+28))
	Bo = base.I64_extend_i32_s(wL << (uint(dO) % 32))
	tc = base.I64_extend_i32_s(wI)
	qx = base.I64_extend_i32_s(ID)
	qy = base.I64_extend_i32_s(wL * wK)
	Bp = base.I64_extend_i32_s(wL)
	agf = cu*fz + qx*qx + cv*fA + qy*Bp + i8*base.I64_extend_i32_s(wJ<<(uint(dO)%32)) + cw*lq
	i9 = 33554432
	agg = agf + i9
	ja = 26
	agh = cu*fA + lp*Bn + tc*cv + i8*Bo + cw*i7 + agg>>(uint(ja)%64)
	qz = 16777216
	agi = agh + qz
	qA = 25
	agj = fz*Bn + fA*lp + lq*cu + i7*cv + i8*tb + cw*Bo + agi>>(uint(qA)%64)
	agk = agj + i9
	qB = 4227858432
	as9 = agj - agk&qB
	*(*uint32)(unsafe.Add(a, uint32(S)+24)) = uint32(as9)
	agl = base.I64_extend_i32_s(IE)
	Bq = base.I64_extend_i32_s(wJ * IH)
	Br = base.I64_extend_i32_s(IC << (uint(dO) % 32))
	agm = base.I64_extend_i32_s(IF)
	agn = base.I64_extend_i32_s(wI*wK)*tc + agm*agm + Bq*Br + fz*qy + i8*lp + cu*cw
	ago = agn + i9
	agp = lq*Bq + cv*agl + fA*qy + i8*fz + cw*qx + ago>>(uint(ja)%64)
	agq = agp + qz
	agr = cv*qx + cu*agl + Bq*i7 + lq*qy + i8*Br + cw*fz + agq>>(uint(qA)%64)
	ags = agr + i9
	ata = agr - ags&qB
	*(*uint32)(unsafe.Add(a, uint32(S)+8)) = uint32(ata)
	agt = lp*tc + fA*fz + cu*i7 + cv*Bp + cw*tb + agk>>(uint(ja)%64)
	agu = agt + qz
	qC = 4261412864
	atb = agt - agu&qC
	*(*uint32)(unsafe.Add(a, uint32(S)+28)) = uint32(atb)
	agv = cv*Bn + cu*qx + i7*qy + i8*lq + cw*fA + ags>>(uint(ja)%64)
	agw = agv + qz
	atc = agv - agw&qC
	*(*uint32)(unsafe.Add(a, uint32(S)+12)) = uint32(atc)
	agx = base.I64_extend_i32_s(II)
	agy = i7*lp + fA*fA + fz*lq + cu*Bo + cv*tb + cw*agx + agu>>(uint(qA)%64)
	agz = agy + i9
	atd = agy - agz&qB
	*(*uint32)(unsafe.Add(a, uint32(S)+32)) = uint32(atd)
	agA = -67108864
	agB = agf - agg&agA + agw>>(uint(qA)%64)
	agC = agB + i9
	ate = agh - agi&qC + int64(uint64(agC)>>(uint(ja)%64))
	*(*uint32)(unsafe.Add(a, uint32(S)+20)) = uint32(ate)
	atf = agB - agC&qB
	*(*uint32)(unsafe.Add(a, uint32(S)+16)) = uint32(atf)
	agD = fz*i7 + tc*Br + lp*Bp + cu*tb + cv*agx + agz>>(uint(ja)%64)
	agE = agD + qz
	atg = agD - agE&qC
	*(*uint32)(unsafe.Add(a, uint32(S)+36)) = uint32(atg)
	agF = agn - ago&agA + agE>>(uint(qA)%64)*19
	agG = agF + i9
	ath = agp - agq&qC + int64(uint64(agG)>>(uint(ja)%64))
	*(*uint32)(unsafe.Add(a, uint32(S)+4)) = uint32(ath)
	ati = agF - agG&qB
	*(*uint32)(unsafe.Add(a, uint32(S))) = uint32(ati)
	IJ = 49
	for {
		D = b + 48
		IK = *(*int32)(unsafe.Add(a, uint32(D)+12))
		dP = 1
		fB = base.I64_extend_i32_s(IK << (uint(dP) % 32))
		Bs = base.I64_extend_i32_s(IK)
		IL = *(*int32)(unsafe.Add(a, uint32(D)+16))
		fC = base.I64_extend_i32_s(IL)
		IM = *(*int32)(unsafe.Add(a, uint32(D)+8))
		lr = base.I64_extend_i32_s(IM << (uint(dP) % 32))
		wM = *(*int32)(unsafe.Add(a, uint32(D)+20))
		ls = base.I64_extend_i32_s(wM << (uint(dP) % 32))
		IN = *(*int32)(unsafe.Add(a, uint32(D)+4))
		cx = base.I64_extend_i32_s(IN << (uint(dP) % 32))
		wN = *(*int32)(unsafe.Add(a, uint32(D)+24))
		jb = base.I64_extend_i32_s(wN)
		IO = *(*int32)(unsafe.Add(a, uint32(D)))
		cy = base.I64_extend_i32_s(IO << (uint(dP) % 32))
		IP = *(*int32)(unsafe.Add(a, uint32(D)+32))
		IQ = 19
		jc = base.I64_extend_i32_s(IP * IQ)
		td = base.I64_extend_i32_s(IP)
		IR = *(*int32)(unsafe.Add(a, uint32(D)+36))
		wO = 38
		cz = base.I64_extend_i32_s(IR * wO)
		wP = *(*int32)(unsafe.Add(a, uint32(D)+28))
		Bt = base.I64_extend_i32_s(wP << (uint(dP) % 32))
		te = base.I64_extend_i32_s(wM)
		qD = base.I64_extend_i32_s(IM)
		qE = base.I64_extend_i32_s(wP * wO)
		Bu = base.I64_extend_i32_s(wP)
		agH = cx*fB + qD*qD + cy*fC + qE*Bu + jc*base.I64_extend_i32_s(wN<<(uint(dP)%32)) + cz*ls
		jd = 33554432
		agI = agH + jd
		je = 26
		agJ = cx*fC + lr*Bs + te*cy + jc*Bt + cz*jb + agI>>(uint(je)%64)
		qF = 16777216
		agK = agJ + qF
		qG = 25
		agL = fB*Bs + fC*lr + ls*cx + jb*cy + jc*td + cz*Bt + agK>>(uint(qG)%64)
		agM = agL + jd
		qH = 4227858432
		atj = agL - agM&qH
		*(*uint32)(unsafe.Add(a, uint32(D)+24)) = uint32(atj)
		agN = base.I64_extend_i32_s(IN)
		Bv = base.I64_extend_i32_s(wN * IQ)
		Bw = base.I64_extend_i32_s(IL << (uint(dP) % 32))
		agO = base.I64_extend_i32_s(IO)
		agP = base.I64_extend_i32_s(wM*wO)*te + agO*agO + Bv*Bw + fB*qE + jc*lr + cx*cz
		agQ = agP + jd
		agR = ls*Bv + cy*agN + fC*qE + jc*fB + cz*qD + agQ>>(uint(je)%64)
		agS = agR + qF
		agT = cy*qD + cx*agN + Bv*jb + ls*qE + jc*Bw + cz*fB + agS>>(uint(qG)%64)
		agU = agT + jd
		atk = agT - agU&qH
		*(*uint32)(unsafe.Add(a, uint32(D)+8)) = uint32(atk)
		agV = lr*te + fC*fB + cx*jb + cy*Bu + cz*td + agM>>(uint(je)%64)
		agW = agV + qF
		qI = 4261412864
		atl = agV - agW&qI
		*(*uint32)(unsafe.Add(a, uint32(D)+28)) = uint32(atl)
		agX = cy*Bs + cx*qD + jb*qE + jc*ls + cz*fC + agU>>(uint(je)%64)
		agY = agX + qF
		atm = agX - agY&qI
		*(*uint32)(unsafe.Add(a, uint32(D)+12)) = uint32(atm)
		agZ = base.I64_extend_i32_s(IR)
		ag0 = jb*lr + fC*fC + fB*ls + cx*Bt + cy*td + cz*agZ + agW>>(uint(qG)%64)
		ag1 = ag0 + jd
		atn = ag0 - ag1&qH
		*(*uint32)(unsafe.Add(a, uint32(D)+32)) = uint32(atn)
		ag2 = -67108864
		ag3 = agH - agI&ag2 + agY>>(uint(qG)%64)
		ag4 = ag3 + jd
		ato = agJ - agK&qI + int64(uint64(ag4)>>(uint(je)%64))
		*(*uint32)(unsafe.Add(a, uint32(D)+20)) = uint32(ato)
		atp = ag3 - ag4&qH
		*(*uint32)(unsafe.Add(a, uint32(D)+16)) = uint32(atp)
		ag5 = fB*jb + te*Bw + lr*Bu + cx*td + cy*agZ + ag1>>(uint(je)%64)
		ag6 = ag5 + qF
		atq = ag5 - ag6&qI
		*(*uint32)(unsafe.Add(a, uint32(D)+36)) = uint32(atq)
		ag7 = agP - agQ&ag2 + ag6>>(uint(qG)%64)*19
		ag8 = ag7 + jd
		atr = agR - agS&qI + int64(uint64(ag8)>>(uint(je)%64))
		*(*uint32)(unsafe.Add(a, uint32(D)+4)) = uint32(atr)
		ats = ag7 - ag8&qH
		*(*uint32)(unsafe.Add(a, uint32(D))) = uint32(ats)
		IS = IJ - 1
		if IS != 0 {
			IJ = IS
			continue
		}
		break
		break
	}
	P = b + 48
	Fn15331(m, P, P, b+96)
	a = m.M
	IT = *(*int32)(unsafe.Add(a, uint32(P)+12))
	dQ = 1
	fD = base.I64_extend_i32_s(IT << (uint(dQ) % 32))
	Bx = base.I64_extend_i32_s(IT)
	IU = *(*int32)(unsafe.Add(a, uint32(P)+16))
	fE = base.I64_extend_i32_s(IU)
	IV = *(*int32)(unsafe.Add(a, uint32(P)+8))
	lt = base.I64_extend_i32_s(IV << (uint(dQ) % 32))
	wQ = *(*int32)(unsafe.Add(a, uint32(P)+20))
	lu = base.I64_extend_i32_s(wQ << (uint(dQ) % 32))
	IW = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cA = base.I64_extend_i32_s(IW << (uint(dQ) % 32))
	wR = *(*int32)(unsafe.Add(a, uint32(P)+24))
	jf = base.I64_extend_i32_s(wR)
	IX = *(*int32)(unsafe.Add(a, uint32(P)))
	cB = base.I64_extend_i32_s(IX << (uint(dQ) % 32))
	IY = *(*int32)(unsafe.Add(a, uint32(P)+32))
	IZ = 19
	jg = base.I64_extend_i32_s(IY * IZ)
	tf = base.I64_extend_i32_s(IY)
	I0 = *(*int32)(unsafe.Add(a, uint32(P)+36))
	wS = 38
	cC = base.I64_extend_i32_s(I0 * wS)
	wT = *(*int32)(unsafe.Add(a, uint32(P)+28))
	By = base.I64_extend_i32_s(wT << (uint(dQ) % 32))
	tg = base.I64_extend_i32_s(wQ)
	qJ = base.I64_extend_i32_s(IV)
	qK = base.I64_extend_i32_s(wT * wS)
	Bz = base.I64_extend_i32_s(wT)
	ag9 = cA*fD + qJ*qJ + cB*fE + qK*Bz + jg*base.I64_extend_i32_s(wR<<(uint(dQ)%32)) + cC*lu
	jh = 33554432
	aha = ag9 + jh
	ji = 26
	ahb = cA*fE + lt*Bx + tg*cB + jg*By + cC*jf + aha>>(uint(ji)%64)
	qL = 16777216
	ahc = ahb + qL
	qM = 25
	ahd = fD*Bx + fE*lt + lu*cA + jf*cB + jg*tf + cC*By + ahc>>(uint(qM)%64)
	ahe = ahd + jh
	qN = 4227858432
	att = ahd - ahe&qN
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(att)
	ahf = base.I64_extend_i32_s(IW)
	BA = base.I64_extend_i32_s(wR * IZ)
	BB = base.I64_extend_i32_s(IU << (uint(dQ) % 32))
	ahg = base.I64_extend_i32_s(IX)
	ahh = base.I64_extend_i32_s(wQ*wS)*tg + ahg*ahg + BA*BB + fD*qK + jg*lt + cA*cC
	ahi = ahh + jh
	ahj = lu*BA + cB*ahf + fE*qK + jg*fD + cC*qJ + ahi>>(uint(ji)%64)
	ahk = ahj + qL
	ahl = cB*qJ + cA*ahf + BA*jf + lu*qK + jg*BB + cC*fD + ahk>>(uint(qM)%64)
	ahm = ahl + jh
	atu = ahl - ahm&qN
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(atu)
	ahn = lt*tg + fE*fD + cA*jf + cB*Bz + cC*tf + ahe>>(uint(ji)%64)
	aho = ahn + qL
	qO = 4261412864
	atv = ahn - aho&qO
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(atv)
	ahp = cB*Bx + cA*qJ + jf*qK + jg*lu + cC*fE + ahm>>(uint(ji)%64)
	ahq = ahp + qL
	atw = ahp - ahq&qO
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(atw)
	ahr = base.I64_extend_i32_s(I0)
	ahs = jf*lt + fE*fE + fD*lu + cA*By + cB*tf + cC*ahr + aho>>(uint(qM)%64)
	aht = ahs + jh
	atx = ahs - aht&qN
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(atx)
	ahu = -67108864
	ahv = ag9 - aha&ahu + ahq>>(uint(qM)%64)
	ahw = ahv + jh
	aty = ahb - ahc&qO + int64(uint64(ahw)>>(uint(ji)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(aty)
	atz = ahv - ahw&qN
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(atz)
	ahx = fD*jf + tg*BB + lt*Bz + cA*tf + cB*ahr + aht>>(uint(ji)%64)
	ahy = ahx + qL
	atA = ahx - ahy&qO
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(atA)
	ahz = ahh - ahi&ahu + ahy>>(uint(qM)%64)*19
	ahA = ahz + jh
	atB = ahj - ahk&qO + int64(uint64(ahA)>>(uint(ji)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(atB)
	atC = ahz - ahA&qN
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(atC)
	I1 = 99
	for {
		I2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
		dR = 1
		fF = base.I64_extend_i32_s(I2 << (uint(dR) % 32))
		BC = base.I64_extend_i32_s(I2)
		I3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
		fG = base.I64_extend_i32_s(I3)
		I4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
		lv = base.I64_extend_i32_s(I4 << (uint(dR) % 32))
		wU = *(*int32)(unsafe.Add(a, uint32(b)+20))
		lw = base.I64_extend_i32_s(wU << (uint(dR) % 32))
		I5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
		cD = base.I64_extend_i32_s(I5 << (uint(dR) % 32))
		wV = *(*int32)(unsafe.Add(a, uint32(b)+24))
		jj = base.I64_extend_i32_s(wV)
		I6 = *(*int32)(unsafe.Add(a, uint32(b)))
		cE = base.I64_extend_i32_s(I6 << (uint(dR) % 32))
		I7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
		I8 = 19
		jk = base.I64_extend_i32_s(I7 * I8)
		th = base.I64_extend_i32_s(I7)
		I9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
		wW = 38
		cF = base.I64_extend_i32_s(I9 * wW)
		wX = *(*int32)(unsafe.Add(a, uint32(b)+28))
		BD = base.I64_extend_i32_s(wX << (uint(dR) % 32))
		ti = base.I64_extend_i32_s(wU)
		qP = base.I64_extend_i32_s(I4)
		qQ = base.I64_extend_i32_s(wX * wW)
		BE = base.I64_extend_i32_s(wX)
		ahB = cD*fF + qP*qP + cE*fG + qQ*BE + jk*base.I64_extend_i32_s(wV<<(uint(dR)%32)) + cF*lw
		jl = 33554432
		ahC = ahB + jl
		jm = 26
		ahD = cD*fG + lv*BC + ti*cE + jk*BD + cF*jj + ahC>>(uint(jm)%64)
		qR = 16777216
		ahE = ahD + qR
		qS = 25
		ahF = fF*BC + fG*lv + lw*cD + jj*cE + jk*th + cF*BD + ahE>>(uint(qS)%64)
		ahG = ahF + jl
		qT = 4227858432
		atD = ahF - ahG&qT
		*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(atD)
		ahH = base.I64_extend_i32_s(I5)
		BF = base.I64_extend_i32_s(wV * I8)
		BG = base.I64_extend_i32_s(I3 << (uint(dR) % 32))
		ahI = base.I64_extend_i32_s(I6)
		ahJ = base.I64_extend_i32_s(wU*wW)*ti + ahI*ahI + BF*BG + fF*qQ + jk*lv + cD*cF
		ahK = ahJ + jl
		ahL = lw*BF + cE*ahH + fG*qQ + jk*fF + cF*qP + ahK>>(uint(jm)%64)
		ahM = ahL + qR
		ahN = cE*qP + cD*ahH + BF*jj + lw*qQ + jk*BG + cF*fF + ahM>>(uint(qS)%64)
		ahO = ahN + jl
		atE = ahN - ahO&qT
		*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(atE)
		ahP = lv*ti + fG*fF + cD*jj + cE*BE + cF*th + ahG>>(uint(jm)%64)
		ahQ = ahP + qR
		qU = 4261412864
		atF = ahP - ahQ&qU
		*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(atF)
		ahR = cE*BC + cD*qP + jj*qQ + jk*lw + cF*fG + ahO>>(uint(jm)%64)
		ahS = ahR + qR
		atG = ahR - ahS&qU
		*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(atG)
		ahT = base.I64_extend_i32_s(I9)
		ahU = jj*lv + fG*fG + fF*lw + cD*BD + cE*th + cF*ahT + ahQ>>(uint(qS)%64)
		ahV = ahU + jl
		atH = ahU - ahV&qT
		*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(atH)
		ahW = -67108864
		ahX = ahB - ahC&ahW + ahS>>(uint(qS)%64)
		ahY = ahX + jl
		atI = ahD - ahE&qU + int64(uint64(ahY)>>(uint(jm)%64))
		*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(atI)
		atJ = ahX - ahY&qT
		*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(atJ)
		ahZ = fF*jj + ti*BG + lv*BE + cD*th + cE*ahT + ahV>>(uint(jm)%64)
		ah0 = ahZ + qR
		atK = ahZ - ah0&qU
		*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(atK)
		ah1 = ahJ - ahK&ahW + ah0>>(uint(qS)%64)*19
		ah2 = ah1 + jl
		atL = ahL - ahM&qU + int64(uint64(ah2)>>(uint(jm)%64))
		*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(atL)
		atM = ah1 - ah2&qT
		*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(atM)
		Ja = I1 - 1
		if Ja != 0 {
			I1 = Ja
			continue
		}
		break
		break
	}
	d = b + 48
	Fn15331(m, d, b, d)
	a = m.M
	Jb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dS = 1
	fH = base.I64_extend_i32_s(Jb << (uint(dS) % 32))
	BH = base.I64_extend_i32_s(Jb)
	Jc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fI = base.I64_extend_i32_s(Jc)
	Jd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	lx = base.I64_extend_i32_s(Jd << (uint(dS) % 32))
	wY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ly = base.I64_extend_i32_s(wY << (uint(dS) % 32))
	Je = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cG = base.I64_extend_i32_s(Je << (uint(dS) % 32))
	wZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	jn = base.I64_extend_i32_s(wZ)
	Jf = *(*int32)(unsafe.Add(a, uint32(d)))
	cH = base.I64_extend_i32_s(Jf << (uint(dS) % 32))
	Jg = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Jh = 19
	jo = base.I64_extend_i32_s(Jg * Jh)
	tj = base.I64_extend_i32_s(Jg)
	Ji = *(*int32)(unsafe.Add(a, uint32(d)+36))
	w0 = 38
	cI = base.I64_extend_i32_s(Ji * w0)
	w1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	BI = base.I64_extend_i32_s(w1 << (uint(dS) % 32))
	tk = base.I64_extend_i32_s(wY)
	qV = base.I64_extend_i32_s(Jd)
	qW = base.I64_extend_i32_s(w1 * w0)
	BJ = base.I64_extend_i32_s(w1)
	ah3 = cG*fH + qV*qV + cH*fI + qW*BJ + jo*base.I64_extend_i32_s(wZ<<(uint(dS)%32)) + cI*ly
	jp = 33554432
	ah4 = ah3 + jp
	jq = 26
	ah5 = cG*fI + lx*BH + tk*cH + jo*BI + cI*jn + ah4>>(uint(jq)%64)
	qX = 16777216
	ah6 = ah5 + qX
	qY = 25
	ah7 = fH*BH + fI*lx + ly*cG + jn*cH + jo*tj + cI*BI + ah6>>(uint(qY)%64)
	ah8 = ah7 + jp
	qZ = 4227858432
	atN = ah7 - ah8&qZ
	*(*uint32)(unsafe.Add(a, uint32(d)+24)) = uint32(atN)
	ah9 = base.I64_extend_i32_s(Je)
	BK = base.I64_extend_i32_s(wZ * Jh)
	BL = base.I64_extend_i32_s(Jc << (uint(dS) % 32))
	aia = base.I64_extend_i32_s(Jf)
	aib = base.I64_extend_i32_s(wY*w0)*tk + aia*aia + BK*BL + fH*qW + jo*lx + cG*cI
	aic = aib + jp
	aid = ly*BK + cH*ah9 + fI*qW + jo*fH + cI*qV + aic>>(uint(jq)%64)
	aie = aid + qX
	aif = cH*qV + cG*ah9 + BK*jn + ly*qW + jo*BL + cI*fH + aie>>(uint(qY)%64)
	aig = aif + jp
	atO = aif - aig&qZ
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(atO)
	aih = lx*tk + fI*fH + cG*jn + cH*BJ + cI*tj + ah8>>(uint(jq)%64)
	aii = aih + qX
	q0 = 4261412864
	atP = aih - aii&q0
	*(*uint32)(unsafe.Add(a, uint32(d)+28)) = uint32(atP)
	aij = cH*BH + cG*qV + jn*qW + jo*ly + cI*fI + aig>>(uint(jq)%64)
	aik = aij + qX
	atQ = aij - aik&q0
	*(*uint32)(unsafe.Add(a, uint32(d)+12)) = uint32(atQ)
	ail = base.I64_extend_i32_s(Ji)
	aim = jn*lx + fI*fI + fH*ly + cG*BI + cH*tj + cI*ail + aii>>(uint(qY)%64)
	ain = aim + jp
	atR = aim - ain&qZ
	*(*uint32)(unsafe.Add(a, uint32(d)+32)) = uint32(atR)
	aio = -67108864
	aip = ah3 - ah4&aio + aik>>(uint(qY)%64)
	aiq = aip + jp
	atS = ah5 - ah6&q0 + int64(uint64(aiq)>>(uint(jq)%64))
	*(*uint32)(unsafe.Add(a, uint32(d)+20)) = uint32(atS)
	atT = aip - aiq&qZ
	*(*uint32)(unsafe.Add(a, uint32(d)+16)) = uint32(atT)
	air = fH*jn + tk*BL + lx*BJ + cG*tj + cH*ail + ain>>(uint(jq)%64)
	ais = air + qX
	atU = air - ais&q0
	*(*uint32)(unsafe.Add(a, uint32(d)+36)) = uint32(atU)
	ait = aib - aic&aio + ais>>(uint(qY)%64)*19
	aiu = ait + jp
	atV = aid - aie&q0 + int64(uint64(aiu)>>(uint(jq)%64))
	*(*uint32)(unsafe.Add(a, uint32(d)+4)) = uint32(atV)
	atW = ait - aiu&qZ
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(atW)
	Jj = 49
	for {
		E = b + 48
		Jk = *(*int32)(unsafe.Add(a, uint32(E)+12))
		dT = 1
		fJ = base.I64_extend_i32_s(Jk << (uint(dT) % 32))
		BM = base.I64_extend_i32_s(Jk)
		Jl = *(*int32)(unsafe.Add(a, uint32(E)+16))
		fK = base.I64_extend_i32_s(Jl)
		Jm = *(*int32)(unsafe.Add(a, uint32(E)+8))
		lz = base.I64_extend_i32_s(Jm << (uint(dT) % 32))
		w2 = *(*int32)(unsafe.Add(a, uint32(E)+20))
		lA = base.I64_extend_i32_s(w2 << (uint(dT) % 32))
		Jn = *(*int32)(unsafe.Add(a, uint32(E)+4))
		cJ = base.I64_extend_i32_s(Jn << (uint(dT) % 32))
		w3 = *(*int32)(unsafe.Add(a, uint32(E)+24))
		jr = base.I64_extend_i32_s(w3)
		Jo = *(*int32)(unsafe.Add(a, uint32(E)))
		cK = base.I64_extend_i32_s(Jo << (uint(dT) % 32))
		Jp = *(*int32)(unsafe.Add(a, uint32(E)+32))
		Jq = 19
		js = base.I64_extend_i32_s(Jp * Jq)
		tl = base.I64_extend_i32_s(Jp)
		Jr = *(*int32)(unsafe.Add(a, uint32(E)+36))
		w4 = 38
		cL = base.I64_extend_i32_s(Jr * w4)
		w5 = *(*int32)(unsafe.Add(a, uint32(E)+28))
		BN = base.I64_extend_i32_s(w5 << (uint(dT) % 32))
		tm = base.I64_extend_i32_s(w2)
		q1 = base.I64_extend_i32_s(Jm)
		q2 = base.I64_extend_i32_s(w5 * w4)
		BO = base.I64_extend_i32_s(w5)
		aiv = cJ*fJ + q1*q1 + cK*fK + q2*BO + js*base.I64_extend_i32_s(w3<<(uint(dT)%32)) + cL*lA
		jt = 33554432
		aiw = aiv + jt
		ju = 26
		aix = cJ*fK + lz*BM + tm*cK + js*BN + cL*jr + aiw>>(uint(ju)%64)
		q3 = 16777216
		aiy = aix + q3
		q4 = 25
		aiz = fJ*BM + fK*lz + lA*cJ + jr*cK + js*tl + cL*BN + aiy>>(uint(q4)%64)
		aiA = aiz + jt
		q5 = 4227858432
		atX = aiz - aiA&q5
		*(*uint32)(unsafe.Add(a, uint32(E)+24)) = uint32(atX)
		aiB = base.I64_extend_i32_s(Jn)
		BP = base.I64_extend_i32_s(w3 * Jq)
		BQ = base.I64_extend_i32_s(Jl << (uint(dT) % 32))
		aiC = base.I64_extend_i32_s(Jo)
		aiD = base.I64_extend_i32_s(w2*w4)*tm + aiC*aiC + BP*BQ + fJ*q2 + js*lz + cJ*cL
		aiE = aiD + jt
		aiF = lA*BP + cK*aiB + fK*q2 + js*fJ + cL*q1 + aiE>>(uint(ju)%64)
		aiG = aiF + q3
		aiH = cK*q1 + cJ*aiB + BP*jr + lA*q2 + js*BQ + cL*fJ + aiG>>(uint(q4)%64)
		aiI = aiH + jt
		atY = aiH - aiI&q5
		*(*uint32)(unsafe.Add(a, uint32(E)+8)) = uint32(atY)
		aiJ = lz*tm + fK*fJ + cJ*jr + cK*BO + cL*tl + aiA>>(uint(ju)%64)
		aiK = aiJ + q3
		q6 = 4261412864
		atZ = aiJ - aiK&q6
		*(*uint32)(unsafe.Add(a, uint32(E)+28)) = uint32(atZ)
		aiL = cK*BM + cJ*q1 + jr*q2 + js*lA + cL*fK + aiI>>(uint(ju)%64)
		aiM = aiL + q3
		at0 = aiL - aiM&q6
		*(*uint32)(unsafe.Add(a, uint32(E)+12)) = uint32(at0)
		aiN = base.I64_extend_i32_s(Jr)
		aiO = jr*lz + fK*fK + fJ*lA + cJ*BN + cK*tl + cL*aiN + aiK>>(uint(q4)%64)
		aiP = aiO + jt
		at1 = aiO - aiP&q5
		*(*uint32)(unsafe.Add(a, uint32(E)+32)) = uint32(at1)
		aiQ = -67108864
		aiR = aiv - aiw&aiQ + aiM>>(uint(q4)%64)
		aiS = aiR + jt
		at2 = aix - aiy&q6 + int64(uint64(aiS)>>(uint(ju)%64))
		*(*uint32)(unsafe.Add(a, uint32(E)+20)) = uint32(at2)
		at3 = aiR - aiS&q5
		*(*uint32)(unsafe.Add(a, uint32(E)+16)) = uint32(at3)
		aiT = fJ*jr + tm*BQ + lz*BO + cJ*tl + cK*aiN + aiP>>(uint(ju)%64)
		aiU = aiT + q3
		at4 = aiT - aiU&q6
		*(*uint32)(unsafe.Add(a, uint32(E)+36)) = uint32(at4)
		aiV = aiD - aiE&aiQ + aiU>>(uint(q4)%64)*19
		aiW = aiV + jt
		at5 = aiF - aiG&q6 + int64(uint64(aiW)>>(uint(ju)%64))
		*(*uint32)(unsafe.Add(a, uint32(E)+4)) = uint32(at5)
		at6 = aiV - aiW&q5
		*(*uint32)(unsafe.Add(a, uint32(E))) = uint32(at6)
		Js = Jj - 1
		if Js != 0 {
			Jj = Js
			continue
		}
		break
		break
	}
	e = b + 96
	Fn15331(m, e, b+48, e)
	a = m.M
	Jt = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dU = 1
	fL = base.I64_extend_i32_s(Jt << (uint(dU) % 32))
	BR = base.I64_extend_i32_s(Jt)
	Ju = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fM = base.I64_extend_i32_s(Ju)
	Jv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	lB = base.I64_extend_i32_s(Jv << (uint(dU) % 32))
	w6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	lC = base.I64_extend_i32_s(w6 << (uint(dU) % 32))
	Jw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cM = base.I64_extend_i32_s(Jw << (uint(dU) % 32))
	w7 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	jv = base.I64_extend_i32_s(w7)
	Jx = *(*int32)(unsafe.Add(a, uint32(e)))
	cN = base.I64_extend_i32_s(Jx << (uint(dU) % 32))
	Jy = *(*int32)(unsafe.Add(a, uint32(e)+32))
	Jz = 19
	jw = base.I64_extend_i32_s(Jy * Jz)
	tn = base.I64_extend_i32_s(Jy)
	JA = *(*int32)(unsafe.Add(a, uint32(e)+36))
	w8 = 38
	cO = base.I64_extend_i32_s(JA * w8)
	w9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	BS = base.I64_extend_i32_s(w9 << (uint(dU) % 32))
	to = base.I64_extend_i32_s(w6)
	q7 = base.I64_extend_i32_s(Jv)
	q8 = base.I64_extend_i32_s(w9 * w8)
	BT = base.I64_extend_i32_s(w9)
	aiX = cM*fL + q7*q7 + cN*fM + q8*BT + jw*base.I64_extend_i32_s(w7<<(uint(dU)%32)) + cO*lC
	jx = 33554432
	aiY = aiX + jx
	jy = 26
	aiZ = cM*fM + lB*BR + to*cN + jw*BS + cO*jv + aiY>>(uint(jy)%64)
	q9 = 16777216
	ai0 = aiZ + q9
	ra = 25
	ai1 = fL*BR + fM*lB + lC*cM + jv*cN + jw*tn + cO*BS + ai0>>(uint(ra)%64)
	ai2 = ai1 + jx
	rb = 4227858432
	at7 = ai1 - ai2&rb
	*(*uint32)(unsafe.Add(a, uint32(e)+24)) = uint32(at7)
	ai3 = base.I64_extend_i32_s(Jw)
	BU = base.I64_extend_i32_s(w7 * Jz)
	BV = base.I64_extend_i32_s(Ju << (uint(dU) % 32))
	ai4 = base.I64_extend_i32_s(Jx)
	ai5 = base.I64_extend_i32_s(w6*w8)*to + ai4*ai4 + BU*BV + fL*q8 + jw*lB + cM*cO
	ai6 = ai5 + jx
	ai7 = lC*BU + cN*ai3 + fM*q8 + jw*fL + cO*q7 + ai6>>(uint(jy)%64)
	ai8 = ai7 + q9
	ai9 = cN*q7 + cM*ai3 + BU*jv + lC*q8 + jw*BV + cO*fL + ai8>>(uint(ra)%64)
	aja = ai9 + jx
	at8 = ai9 - aja&rb
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(at8)
	ajb = lB*to + fM*fL + cM*jv + cN*BT + cO*tn + ai2>>(uint(jy)%64)
	ajc = ajb + q9
	rc = 4261412864
	at9 = ajb - ajc&rc
	*(*uint32)(unsafe.Add(a, uint32(e)+28)) = uint32(at9)
	ajd = cN*BR + cM*q7 + jv*q8 + jw*lC + cO*fM + aja>>(uint(jy)%64)
	aje = ajd + q9
	aua = ajd - aje&rc
	*(*uint32)(unsafe.Add(a, uint32(e)+12)) = uint32(aua)
	ajf = base.I64_extend_i32_s(JA)
	ajg = jv*lB + fM*fM + fL*lC + cM*BS + cN*tn + cO*ajf + ajc>>(uint(ra)%64)
	ajh = ajg + jx
	aub = ajg - ajh&rb
	*(*uint32)(unsafe.Add(a, uint32(e)+32)) = uint32(aub)
	aji = -67108864
	ajj = aiX - aiY&aji + aje>>(uint(ra)%64)
	ajk = ajj + jx
	auc = aiZ - ai0&rc + int64(uint64(ajk)>>(uint(jy)%64))
	*(*uint32)(unsafe.Add(a, uint32(e)+20)) = uint32(auc)
	aud = ajj - ajk&rb
	*(*uint32)(unsafe.Add(a, uint32(e)+16)) = uint32(aud)
	ajl = fL*jv + to*BV + lB*BT + cM*tn + cN*ajf + ajh>>(uint(jy)%64)
	ajm = ajl + q9
	aue = ajl - ajm&rc
	*(*uint32)(unsafe.Add(a, uint32(e)+36)) = uint32(aue)
	ajn = ai5 - ai6&aji + ajm>>(uint(ra)%64)*19
	ajo = ajn + jx
	auf = ai7 - ai8&rc + int64(uint64(ajo)>>(uint(jy)%64))
	*(*uint32)(unsafe.Add(a, uint32(e)+4)) = uint32(auf)
	aug = ajn - ajo&rb
	*(*uint32)(unsafe.Add(a, uint32(e))) = uint32(aug)
	F = b + 96
	JB = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dV = 1
	fN = base.I64_extend_i32_s(JB << (uint(dV) % 32))
	BW = base.I64_extend_i32_s(JB)
	JC = *(*int32)(unsafe.Add(a, uint32(F)+16))
	fO = base.I64_extend_i32_s(JC)
	JD = *(*int32)(unsafe.Add(a, uint32(F)+8))
	lD = base.I64_extend_i32_s(JD << (uint(dV) % 32))
	xa = *(*int32)(unsafe.Add(a, uint32(F)+20))
	lE = base.I64_extend_i32_s(xa << (uint(dV) % 32))
	JE = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cP = base.I64_extend_i32_s(JE << (uint(dV) % 32))
	xb = *(*int32)(unsafe.Add(a, uint32(F)+24))
	jz = base.I64_extend_i32_s(xb)
	JF = *(*int32)(unsafe.Add(a, uint32(F)))
	cQ = base.I64_extend_i32_s(JF << (uint(dV) % 32))
	JG = *(*int32)(unsafe.Add(a, uint32(F)+32))
	JH = 19
	jA = base.I64_extend_i32_s(JG * JH)
	tp = base.I64_extend_i32_s(JG)
	JI = *(*int32)(unsafe.Add(a, uint32(F)+36))
	xc = 38
	cR = base.I64_extend_i32_s(JI * xc)
	xd = *(*int32)(unsafe.Add(a, uint32(F)+28))
	BX = base.I64_extend_i32_s(xd << (uint(dV) % 32))
	tq = base.I64_extend_i32_s(xa)
	rd = base.I64_extend_i32_s(JD)
	re = base.I64_extend_i32_s(xd * xc)
	BY = base.I64_extend_i32_s(xd)
	ajp = cP*fN + rd*rd + cQ*fO + re*BY + jA*base.I64_extend_i32_s(xb<<(uint(dV)%32)) + cR*lE
	jB = 33554432
	ajq = ajp + jB
	jC = 26
	ajr = cP*fO + lD*BW + tq*cQ + jA*BX + cR*jz + ajq>>(uint(jC)%64)
	rf = 16777216
	ajs = ajr + rf
	rg = 25
	ajt = fN*BW + fO*lD + lE*cP + jz*cQ + jA*tp + cR*BX + ajs>>(uint(rg)%64)
	aju = ajt + jB
	rh = 4227858432
	auh = ajt - aju&rh
	*(*uint32)(unsafe.Add(a, uint32(F)+24)) = uint32(auh)
	ajv = base.I64_extend_i32_s(JE)
	BZ = base.I64_extend_i32_s(xb * JH)
	B0 = base.I64_extend_i32_s(JC << (uint(dV) % 32))
	ajw = base.I64_extend_i32_s(JF)
	ajx = base.I64_extend_i32_s(xa*xc)*tq + ajw*ajw + BZ*B0 + fN*re + jA*lD + cP*cR
	ajy = ajx + jB
	ajz = lE*BZ + cQ*ajv + fO*re + jA*fN + cR*rd + ajy>>(uint(jC)%64)
	ajA = ajz + rf
	ajB = cQ*rd + cP*ajv + BZ*jz + lE*re + jA*B0 + cR*fN + ajA>>(uint(rg)%64)
	ajC = ajB + jB
	aui = ajB - ajC&rh
	*(*uint32)(unsafe.Add(a, uint32(F)+8)) = uint32(aui)
	ajD = lD*tq + fO*fN + cP*jz + cQ*BY + cR*tp + aju>>(uint(jC)%64)
	ajE = ajD + rf
	ri = 4261412864
	auj = ajD - ajE&ri
	*(*uint32)(unsafe.Add(a, uint32(F)+28)) = uint32(auj)
	ajF = cQ*BW + cP*rd + jz*re + jA*lE + cR*fO + ajC>>(uint(jC)%64)
	ajG = ajF + rf
	auk = ajF - ajG&ri
	*(*uint32)(unsafe.Add(a, uint32(F)+12)) = uint32(auk)
	ajH = base.I64_extend_i32_s(JI)
	ajI = jz*lD + fO*fO + fN*lE + cP*BX + cQ*tp + cR*ajH + ajE>>(uint(rg)%64)
	ajJ = ajI + jB
	aul = ajI - ajJ&rh
	*(*uint32)(unsafe.Add(a, uint32(F)+32)) = uint32(aul)
	ajK = -67108864
	ajL = ajp - ajq&ajK + ajG>>(uint(rg)%64)
	ajM = ajL + jB
	aum = ajr - ajs&ri + int64(uint64(ajM)>>(uint(jC)%64))
	*(*uint32)(unsafe.Add(a, uint32(F)+20)) = uint32(aum)
	aun = ajL - ajM&rh
	*(*uint32)(unsafe.Add(a, uint32(F)+16)) = uint32(aun)
	ajN = fN*jz + tq*B0 + lD*BY + cP*tp + cQ*ajH + ajJ>>(uint(jC)%64)
	ajO = ajN + rf
	auo = ajN - ajO&ri
	*(*uint32)(unsafe.Add(a, uint32(F)+36)) = uint32(auo)
	ajP = ajx - ajy&ajK + ajO>>(uint(rg)%64)*19
	ajQ = ajP + jB
	aup = ajz - ajA&ri + int64(uint64(ajQ)>>(uint(jC)%64))
	*(*uint32)(unsafe.Add(a, uint32(F)+4)) = uint32(aup)
	auq = ajP - ajQ&rh
	*(*uint32)(unsafe.Add(a, uint32(F))) = uint32(auq)
	G = b + 96
	JJ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dW = 1
	fP = base.I64_extend_i32_s(JJ << (uint(dW) % 32))
	B1 = base.I64_extend_i32_s(JJ)
	JK = *(*int32)(unsafe.Add(a, uint32(G)+16))
	fQ = base.I64_extend_i32_s(JK)
	JL = *(*int32)(unsafe.Add(a, uint32(G)+8))
	lF = base.I64_extend_i32_s(JL << (uint(dW) % 32))
	xe = *(*int32)(unsafe.Add(a, uint32(G)+20))
	lG = base.I64_extend_i32_s(xe << (uint(dW) % 32))
	JM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cS = base.I64_extend_i32_s(JM << (uint(dW) % 32))
	xf = *(*int32)(unsafe.Add(a, uint32(G)+24))
	jD = base.I64_extend_i32_s(xf)
	JN = *(*int32)(unsafe.Add(a, uint32(G)))
	cT = base.I64_extend_i32_s(JN << (uint(dW) % 32))
	JO = *(*int32)(unsafe.Add(a, uint32(G)+32))
	JP = 19
	jE = base.I64_extend_i32_s(JO * JP)
	tr = base.I64_extend_i32_s(JO)
	JQ = *(*int32)(unsafe.Add(a, uint32(G)+36))
	xg = 38
	cU = base.I64_extend_i32_s(JQ * xg)
	xh = *(*int32)(unsafe.Add(a, uint32(G)+28))
	B2 = base.I64_extend_i32_s(xh << (uint(dW) % 32))
	ts = base.I64_extend_i32_s(xe)
	rj = base.I64_extend_i32_s(JL)
	rk = base.I64_extend_i32_s(xh * xg)
	B3 = base.I64_extend_i32_s(xh)
	ajR = cS*fP + rj*rj + cT*fQ + rk*B3 + jE*base.I64_extend_i32_s(xf<<(uint(dW)%32)) + cU*lG
	jF = 33554432
	ajS = ajR + jF
	jG = 26
	ajT = cS*fQ + lF*B1 + ts*cT + jE*B2 + cU*jD + ajS>>(uint(jG)%64)
	rl = 16777216
	ajU = ajT + rl
	rm = 25
	ajV = fP*B1 + fQ*lF + lG*cS + jD*cT + jE*tr + cU*B2 + ajU>>(uint(rm)%64)
	ajW = ajV + jF
	rn = 4227858432
	aur = ajV - ajW&rn
	*(*uint32)(unsafe.Add(a, uint32(G)+24)) = uint32(aur)
	ajX = base.I64_extend_i32_s(JM)
	B4 = base.I64_extend_i32_s(xf * JP)
	B5 = base.I64_extend_i32_s(JK << (uint(dW) % 32))
	ajY = base.I64_extend_i32_s(JN)
	ajZ = base.I64_extend_i32_s(xe*xg)*ts + ajY*ajY + B4*B5 + fP*rk + jE*lF + cS*cU
	aj0 = ajZ + jF
	aj1 = lG*B4 + cT*ajX + fQ*rk + jE*fP + cU*rj + aj0>>(uint(jG)%64)
	aj2 = aj1 + rl
	aj3 = cT*rj + cS*ajX + B4*jD + lG*rk + jE*B5 + cU*fP + aj2>>(uint(rm)%64)
	aj4 = aj3 + jF
	aus = aj3 - aj4&rn
	*(*uint32)(unsafe.Add(a, uint32(G)+8)) = uint32(aus)
	aj5 = lF*ts + fQ*fP + cS*jD + cT*B3 + cU*tr + ajW>>(uint(jG)%64)
	aj6 = aj5 + rl
	ro = 4261412864
	aut = aj5 - aj6&ro
	*(*uint32)(unsafe.Add(a, uint32(G)+28)) = uint32(aut)
	aj7 = cT*B1 + cS*rj + jD*rk + jE*lG + cU*fQ + aj4>>(uint(jG)%64)
	aj8 = aj7 + rl
	auu = aj7 - aj8&ro
	*(*uint32)(unsafe.Add(a, uint32(G)+12)) = uint32(auu)
	aj9 = base.I64_extend_i32_s(JQ)
	aka = jD*lF + fQ*fQ + fP*lG + cS*B2 + cT*tr + cU*aj9 + aj6>>(uint(rm)%64)
	akb = aka + jF
	auv = aka - akb&rn
	*(*uint32)(unsafe.Add(a, uint32(G)+32)) = uint32(auv)
	akc = -67108864
	akd = ajR - ajS&akc + aj8>>(uint(rm)%64)
	ake = akd + jF
	auw = ajT - ajU&ro + int64(uint64(ake)>>(uint(jG)%64))
	*(*uint32)(unsafe.Add(a, uint32(G)+20)) = uint32(auw)
	aux = akd - ake&rn
	*(*uint32)(unsafe.Add(a, uint32(G)+16)) = uint32(aux)
	akf = fP*jD + ts*B5 + lF*B3 + cS*tr + cT*aj9 + akb>>(uint(jG)%64)
	akg = akf + rl
	auy = akf - akg&ro
	*(*uint32)(unsafe.Add(a, uint32(G)+36)) = uint32(auy)
	akh = ajZ - aj0&akc + akg>>(uint(rm)%64)*19
	aki = akh + jF
	auz = aj1 - aj2&ro + int64(uint64(aki)>>(uint(jG)%64))
	*(*uint32)(unsafe.Add(a, uint32(G)+4)) = uint32(auz)
	auA = akh - aki&rn
	*(*uint32)(unsafe.Add(a, uint32(G))) = uint32(auA)
	H = b + 96
	JR = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dX = 1
	fR = base.I64_extend_i32_s(JR << (uint(dX) % 32))
	B6 = base.I64_extend_i32_s(JR)
	JS = *(*int32)(unsafe.Add(a, uint32(H)+16))
	fS = base.I64_extend_i32_s(JS)
	JT = *(*int32)(unsafe.Add(a, uint32(H)+8))
	lH = base.I64_extend_i32_s(JT << (uint(dX) % 32))
	xi = *(*int32)(unsafe.Add(a, uint32(H)+20))
	lI = base.I64_extend_i32_s(xi << (uint(dX) % 32))
	JU = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cV = base.I64_extend_i32_s(JU << (uint(dX) % 32))
	xj = *(*int32)(unsafe.Add(a, uint32(H)+24))
	jH = base.I64_extend_i32_s(xj)
	JV = *(*int32)(unsafe.Add(a, uint32(H)))
	cW = base.I64_extend_i32_s(JV << (uint(dX) % 32))
	JW = *(*int32)(unsafe.Add(a, uint32(H)+32))
	JX = 19
	jI = base.I64_extend_i32_s(JW * JX)
	tt = base.I64_extend_i32_s(JW)
	JY = *(*int32)(unsafe.Add(a, uint32(H)+36))
	xk = 38
	cX = base.I64_extend_i32_s(JY * xk)
	xl = *(*int32)(unsafe.Add(a, uint32(H)+28))
	B7 = base.I64_extend_i32_s(xl << (uint(dX) % 32))
	tu = base.I64_extend_i32_s(xi)
	rp = base.I64_extend_i32_s(JT)
	rq = base.I64_extend_i32_s(xl * xk)
	B8 = base.I64_extend_i32_s(xl)
	akj = cV*fR + rp*rp + cW*fS + rq*B8 + jI*base.I64_extend_i32_s(xj<<(uint(dX)%32)) + cX*lI
	jJ = 33554432
	akk = akj + jJ
	jK = 26
	akl = cV*fS + lH*B6 + tu*cW + jI*B7 + cX*jH + akk>>(uint(jK)%64)
	rr = 16777216
	akm = akl + rr
	rs = 25
	akn = fR*B6 + fS*lH + lI*cV + jH*cW + jI*tt + cX*B7 + akm>>(uint(rs)%64)
	ako = akn + jJ
	rt = 4227858432
	auB = akn - ako&rt
	*(*uint32)(unsafe.Add(a, uint32(H)+24)) = uint32(auB)
	akp = base.I64_extend_i32_s(JU)
	B9 = base.I64_extend_i32_s(xj * JX)
	Ca = base.I64_extend_i32_s(JS << (uint(dX) % 32))
	akq = base.I64_extend_i32_s(JV)
	akr = base.I64_extend_i32_s(xi*xk)*tu + akq*akq + B9*Ca + fR*rq + jI*lH + cV*cX
	aks = akr + jJ
	akt = lI*B9 + cW*akp + fS*rq + jI*fR + cX*rp + aks>>(uint(jK)%64)
	aku = akt + rr
	akv = cW*rp + cV*akp + B9*jH + lI*rq + jI*Ca + cX*fR + aku>>(uint(rs)%64)
	akw = akv + jJ
	auC = akv - akw&rt
	*(*uint32)(unsafe.Add(a, uint32(H)+8)) = uint32(auC)
	akx = lH*tu + fS*fR + cV*jH + cW*B8 + cX*tt + ako>>(uint(jK)%64)
	aky = akx + rr
	ru = 4261412864
	auD = akx - aky&ru
	*(*uint32)(unsafe.Add(a, uint32(H)+28)) = uint32(auD)
	akz = cW*B6 + cV*rp + jH*rq + jI*lI + cX*fS + akw>>(uint(jK)%64)
	akA = akz + rr
	auE = akz - akA&ru
	*(*uint32)(unsafe.Add(a, uint32(H)+12)) = uint32(auE)
	akB = base.I64_extend_i32_s(JY)
	akC = jH*lH + fS*fS + fR*lI + cV*B7 + cW*tt + cX*akB + aky>>(uint(rs)%64)
	akD = akC + jJ
	auF = akC - akD&rt
	*(*uint32)(unsafe.Add(a, uint32(H)+32)) = uint32(auF)
	akE = -67108864
	akF = akj - akk&akE + akA>>(uint(rs)%64)
	akG = akF + jJ
	auG = akl - akm&ru + int64(uint64(akG)>>(uint(jK)%64))
	*(*uint32)(unsafe.Add(a, uint32(H)+20)) = uint32(auG)
	auH = akF - akG&rt
	*(*uint32)(unsafe.Add(a, uint32(H)+16)) = uint32(auH)
	akH = fR*jH + tu*Ca + lH*B8 + cV*tt + cW*akB + akD>>(uint(jK)%64)
	akI = akH + rr
	auI = akH - akI&ru
	*(*uint32)(unsafe.Add(a, uint32(H)+36)) = uint32(auI)
	akJ = akr - aks&akE + akI>>(uint(rs)%64)*19
	akK = akJ + jJ
	auJ = akt - aku&ru + int64(uint64(akK)>>(uint(jK)%64))
	*(*uint32)(unsafe.Add(a, uint32(H)+4)) = uint32(auJ)
	auK = akJ - akK&rt
	*(*uint32)(unsafe.Add(a, uint32(H))) = uint32(auK)
	I = b + 96
	JZ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dY = 1
	fT = base.I64_extend_i32_s(JZ << (uint(dY) % 32))
	Cb = base.I64_extend_i32_s(JZ)
	J0 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	fU = base.I64_extend_i32_s(J0)
	J1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	lJ = base.I64_extend_i32_s(J1 << (uint(dY) % 32))
	xm = *(*int32)(unsafe.Add(a, uint32(I)+20))
	lK = base.I64_extend_i32_s(xm << (uint(dY) % 32))
	J2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cY = base.I64_extend_i32_s(J2 << (uint(dY) % 32))
	xn = *(*int32)(unsafe.Add(a, uint32(I)+24))
	jL = base.I64_extend_i32_s(xn)
	J3 = *(*int32)(unsafe.Add(a, uint32(I)))
	cZ = base.I64_extend_i32_s(J3 << (uint(dY) % 32))
	J4 = *(*int32)(unsafe.Add(a, uint32(I)+32))
	J5 = 19
	jM = base.I64_extend_i32_s(J4 * J5)
	tv = base.I64_extend_i32_s(J4)
	J6 = *(*int32)(unsafe.Add(a, uint32(I)+36))
	xo = 38
	c0 = base.I64_extend_i32_s(J6 * xo)
	xp = *(*int32)(unsafe.Add(a, uint32(I)+28))
	Cc = base.I64_extend_i32_s(xp << (uint(dY) % 32))
	tw = base.I64_extend_i32_s(xm)
	rv = base.I64_extend_i32_s(J1)
	rw = base.I64_extend_i32_s(xp * xo)
	Cd = base.I64_extend_i32_s(xp)
	akL = cY*fT + rv*rv + cZ*fU + rw*Cd + jM*base.I64_extend_i32_s(xn<<(uint(dY)%32)) + c0*lK
	jN = 33554432
	akM = akL + jN
	jO = 26
	akN = cY*fU + lJ*Cb + tw*cZ + jM*Cc + c0*jL + akM>>(uint(jO)%64)
	rx = 16777216
	akO = akN + rx
	ry = 25
	akP = fT*Cb + fU*lJ + lK*cY + jL*cZ + jM*tv + c0*Cc + akO>>(uint(ry)%64)
	akQ = akP + jN
	rz = 4227858432
	auL = akP - akQ&rz
	*(*uint32)(unsafe.Add(a, uint32(I)+24)) = uint32(auL)
	akR = base.I64_extend_i32_s(J2)
	Ce = base.I64_extend_i32_s(xn * J5)
	Cf = base.I64_extend_i32_s(J0 << (uint(dY) % 32))
	akS = base.I64_extend_i32_s(J3)
	akT = base.I64_extend_i32_s(xm*xo)*tw + akS*akS + Ce*Cf + fT*rw + jM*lJ + cY*c0
	akU = akT + jN
	akV = lK*Ce + cZ*akR + fU*rw + jM*fT + c0*rv + akU>>(uint(jO)%64)
	akW = akV + rx
	akX = cZ*rv + cY*akR + Ce*jL + lK*rw + jM*Cf + c0*fT + akW>>(uint(ry)%64)
	akY = akX + jN
	auM = akX - akY&rz
	*(*uint32)(unsafe.Add(a, uint32(I)+8)) = uint32(auM)
	akZ = lJ*tw + fU*fT + cY*jL + cZ*Cd + c0*tv + akQ>>(uint(jO)%64)
	ak0 = akZ + rx
	rA = 4261412864
	auN = akZ - ak0&rA
	*(*uint32)(unsafe.Add(a, uint32(I)+28)) = uint32(auN)
	ak1 = cZ*Cb + cY*rv + jL*rw + jM*lK + c0*fU + akY>>(uint(jO)%64)
	ak2 = ak1 + rx
	auO = ak1 - ak2&rA
	*(*uint32)(unsafe.Add(a, uint32(I)+12)) = uint32(auO)
	ak3 = base.I64_extend_i32_s(J6)
	ak4 = jL*lJ + fU*fU + fT*lK + cY*Cc + cZ*tv + c0*ak3 + ak0>>(uint(ry)%64)
	ak5 = ak4 + jN
	auP = ak4 - ak5&rz
	*(*uint32)(unsafe.Add(a, uint32(I)+32)) = uint32(auP)
	ak6 = -67108864
	ak7 = akL - akM&ak6 + ak2>>(uint(ry)%64)
	ak8 = ak7 + jN
	auQ = akN - akO&rA + int64(uint64(ak8)>>(uint(jO)%64))
	*(*uint32)(unsafe.Add(a, uint32(I)+20)) = uint32(auQ)
	auR = ak7 - ak8&rz
	*(*uint32)(unsafe.Add(a, uint32(I)+16)) = uint32(auR)
	ak9 = fT*jL + tw*Cf + lJ*Cd + cY*tv + cZ*ak3 + ak5>>(uint(jO)%64)
	ala = ak9 + rx
	auS = ak9 - ala&rA
	*(*uint32)(unsafe.Add(a, uint32(I)+36)) = uint32(auS)
	alb = akT - akU&ak6 + ala>>(uint(ry)%64)*19
	alc = alb + jN
	auT = akV - akW&rA + int64(uint64(alc)>>(uint(jO)%64))
	*(*uint32)(unsafe.Add(a, uint32(I)+4)) = uint32(auT)
	auU = alb - alc&rz
	*(*uint32)(unsafe.Add(a, uint32(I))) = uint32(auU)
	Fn15331(m, l0, b+96, b+144)
	a = m.M
	m.G0 = b + 192
	return
}
func Fn15787(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, c, p, q, r, s, t, u, v, w, g, x, y, z, A int32
	var B, C, D, E, F, G, H, I, J, h, K, d, e, i, j, k int32
	var L, N, O, P, f, Q, R, S, l, T, U, V, W, X, Y, Z int32
	var n int32
	_, _, _, _ = r, A, E, I
	o = m.G0
	b = o - 16
	m.G0 = b
	c = Fn15762(m, l0, 4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if q != 0 {
		goto d
	}
	r = Fn15816(m, 12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn16057(m, 2, 10082, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn16057(m, 1, 10083, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if base.B2i32(w == 1) == 0 {
		goto c
	}
	g = Fn15790(m, c, 0, 9038709)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 1 {
		goto f
	}
g:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 1 {
		goto h
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if base.B2i32(H == 1) == 0 {
		goto c
	}
	I = Fn15790(m, c, g, 9208750)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	h = 0
j:
	if uint32(h) <= 14 {
		goto k
	}
	d = 0
l:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	i = b + 12
	j = b + 8
	k = b + 4
	if d == e {
		goto e
	}
	if i != 0 {
		goto m
	}
n:
	if j != 0 {
		goto o
	}
p:
	if k != 0 {
		goto q
	}
r:
	if b != 0 {
		goto s
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Q&1 == 0 {
		goto t
	}
	if f == 1172 {
		goto u
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15791(m, X, f, Y, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	n = h + 1
	if n != 15 {
		h = n
		goto j
	}
d:
	m.G0 = b + 16
	return c
a:
	return 0
f:
	A = Fn15790(m, c, g, 8514374)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto g
h:
	E = Fn15790(m, c, g, 9038591)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto i
k:
	K = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[119])))
	d = K
	goto l
m:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	goto n
o:
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	goto p
q:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	goto r
s:
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	goto e
t:
	if f == 920 {
		goto v
	}
	l = f
w:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15791(m, 0, l, T, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
v:
	Fn15791(m, 0, 920, 9013152, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = S
	goto w
u:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15791(m, 0, 1172, V, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, y, f, t, z, A, B, l, C, D, E, F, G, g, u, H int32
	var I, J, n, h, K, L, N, O, P, b, v, Q, R, S, o, i int32
	var T, U, V, W, X, j, w, Y, Z, aa, p, k, ab, ac, ad, ae int32
	var af, c, x, ag, ah, ai, aj, ak, q, r, al, am, an, ao, ap, d int32
	var aq, ar, s, as, at, au, av, aw int32
	_ = av
	e = 0
	y = m.G0
	f = y + -64
	m.G0 = f
	if l0 == e {
		goto h
	}
	t = Fn16069(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l3 == 0 {
		goto i
	}
	l = l3
j:
	if t == 0 {
		g = e
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if C == 0 {
		g = e
		goto d
	}
	if l == 0 {
		g = e
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)+8))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if base.B2i32(E == 1) == 0 {
		g = e
		goto d
	}
	F = Fn15790(m, l, 0, t)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = F
d:
	u = Fn16070(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if l3 == 0 {
		goto k
	}
	n = l3
l:
	h = 0
	if u == h {
		b = h
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if K == 0 {
		b = h
		goto c
	}
	if n == 0 {
		b = h
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)+8))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if base.B2i32(N == 1) == 0 {
		b = h
		goto c
	}
	O = Fn15790(m, n, g, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	b = O
c:
	if l1 == 0 {
		d = b
		goto b
	}
	v = Fn16069(m, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if l3 == 0 {
		goto m
	}
	o = l3
n:
	i = 0
	if v == i {
		j = i
		goto e
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if T == 0 {
		j = i
		goto e
	}
	if o == 0 {
		j = i
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)+8))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if base.B2i32(V == 1) == 0 {
		j = i
		goto e
	}
	W = Fn15790(m, o, b, v)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	j = W
e:
	w = Fn16070(m, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if l3 == 0 {
		goto o
	}
	p = l3
p:
	k = 0
	if w == k {
		c = k
		goto f
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ab == 0 {
		c = k
		goto f
	}
	if p == 0 {
		c = k
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if base.B2i32(ad == 1) == 0 {
		c = k
		goto f
	}
	ae = Fn15790(m, p, j, w)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	c = ae
f:
	x = Fn16067(m, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if x == 0 {
		goto q
	}
	ah = Fn16076(m, f, 50, x, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah <= 0 {
		goto r
	}
	if l3 == 0 {
		goto s
	}
	q = l3
t:
	r = 0
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if al == r {
		d = r
		goto b
	}
	if q == 0 {
		d = r
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)+8))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if base.B2i32(an == 1) == 0 {
		d = r
		goto b
	}
	ao = Fn15790(m, q, c, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	d = ao
b:
	if l2 == 0 {
		goto g
	}
	if l3 == 0 {
		goto u
	}
	s = l3
v:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if as == 0 {
		goto g
	}
	if s == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)+8))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if base.B2i32(au == 1) == 0 {
		goto g
	}
	av = Fn15790(m, s, d, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
g:
	m.G0 = f - -64
	return
h:
	b = 0
	goto c
a:
	return
i:
	A = Fn15787(m, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = A
	goto j
k:
	I = Fn15787(m, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = I
	goto l
m:
	R = Fn15787(m, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = R
	goto n
o:
	Z = Fn15787(m, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	p = Z
	goto p
q:
	d = c
	goto b
r:
	d = c
	goto b
s:
	aj = Fn15787(m, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	q = aj
	goto t
u:
	aq = Fn15787(m, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	s = aq
	goto v
}
func Fn16173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var C, af, h, ag, D, i, j, ah, ai, aj, c, p, ak, al, am, q int32
	var r, an, ao, ap, k, aq, ar, as, at, au, av, aw, ax, E, F, ay int32
	var az, G, H, aA, g, I, J, aB, aC, aD, aE, s, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, K, l, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, t, a0, a1, a2, a3, b, a4, n, L, u, N, O, a5 int32
	var a6, P, v, a7, w, Q, x, a8, R, a9, ba, e, S, bb, T, bc int32
	var o, U, y, V, W, bd, be, X, z, bf, A, Y, B, bg, Z, bh int32
	var bi, f, aa, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, ab, bt, bu int32
	var ac, ad, bv, ae, d int32
	C = 0
	af = m.G0
	h = af - 16
	m.G0 = h
	if l0 == C {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = ag
l:
	if D <= 0 {
		d = 1
		goto c
	}
	i = C
m:
	j = 0
	if l0 == j {
		c = j
		goto g
	}
	if i < 0 {
		c = j
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ah <= i {
		c = j
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+i<<2)))
	c = aj
g:
	p = Fn16179(m, c, 156)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if p != 0 {
		goto n
	}
	q = j
o:
	r = Fn16179(m, c, 157)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if r != 0 {
		goto p
	}
	k = 0
q:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = Fn16077(m, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	switch ar - 150 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	case 5:
		goto u
	}
b:
	ac = 1
	ad = i + ac
	if l0 == 0 {
		goto v
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = bv
w:
	if ad < ae {
		i = ad
		goto m
	}
	d = ac
c:
	m.G0 = h + 16
	return d
k:
	D = -1
	goto l
f:
	d = 0
	goto c
a:
	return 0
n:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if al != 30 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = am
	goto o
p:
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if ao != 4 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)+4))
	k = ap
	goto q
u:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	bq = Fn16077(m, bp)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 155 {
		goto x
	}
	ab = 0
y:
	bt = Fn16173(m, ab, l1, l2, l3, l4, l5)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != 0 {
		goto b
	}
	goto f
t:
	if l3 == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = Fn16077(m, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if 4294967293 <= uint32(aL-155) {
		goto z
	}
	K = -1
A:
	if K != 158 {
		goto b
	}
	l = 0
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = Fn16077(m, aR)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 152 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = Fn16077(m, aV)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 158 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	t = Fn14094(m, aZ, 23565700, l4, l5)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn17030(m, t, l4, l5)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto B
	}
	Fn17028(m, t)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
i:
	b = 0
C:
	if b == 0 {
		d = l
		goto c
	}
	if k == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	n = 0
	L = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if L == n {
		goto D
	}
	if b == 0 {
		e = n
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if P == 0 {
		goto E
	}
	w = P
F:
	Q = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if Q == 0 {
		goto G
	}
	R = Q
H:
	a9 = Fn14081(m, R, L, a4)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	e = a9
d:
	S = e
I:
	if S != 0 {
		goto j
	}
	Fn17028(m, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	d = l
	goto c
s:
	if l2 == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	if az != 0 {
		goto b
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = m.G0
	g = aA - 16
	m.G0 = g
	I = g + 12
	J = g + 8
	if I != 0 {
		goto J
	}
K:
	if J != 0 {
		goto L
	}
M:
	aD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	s = Fn16169(m, aD, 23327772, l1, -1, aE, l4, l5)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.G0 = g + 16
	if s == 0 {
		d = G
		goto c
	}
	aG = Fn15416(m, s, l4, l5)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aG
	Fn14103(m, s)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aJ == 0 {
		d = G
		goto c
	}
	goto b
r:
	if l2 == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	if at != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = Fn16077(m, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 150 {
		goto N
	}
	E = 0
O:
	F = Fn15416(m, E, l4, l5)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	if F != 0 {
		goto b
	}
	goto f
N:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = ax
	goto O
J:
	aB = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aB
	goto K
L:
	aC = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(J))) = aC
	goto M
z:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = Fn16077(m, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	K = aP
	goto A
B:
	b = t
	goto C
j:
	if q == 0 {
		goto h
	}
	T = Fn14061(m, h+12, q)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if T < 0 {
		goto h
	}
	o = 0
	U = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if U == o {
		goto P
	}
	if b == 0 {
		f = o
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if X == 0 {
		goto Q
	}
	A = X
R:
	Y = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if Y == 0 {
		goto S
	}
	Z = Y
T:
	bh = Fn14081(m, Z, U, T)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	f = bh
e:
	aa = f
U:
	bj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn15841(m, bj, 8976790, 251)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if aa != 0 {
		goto h
	}
	Fn17028(m, b)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	d = l
	goto c
D:
	u = 1
	if b == 0 {
		e = u
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if N == 0 {
		e = u
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if O == 0 {
		e = u
		goto d
	}
	Fn14084(m, O)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = 0
	S = 1
	goto I
E:
	v = Fn14131(m, 23565816)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	if v == 0 {
		e = n
		goto d
	}
	w = v
	goto F
G:
	x = Fn14086(m, 4)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = x
	if x == 0 {
		e = n
		goto d
	}
	R = x
	goto H
h:
	bm = Fn16457(m, l3, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 0 {
		goto b
	}
	Fn17028(m, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	d = l
	goto c
P:
	y = 1
	if b == 0 {
		f = y
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if V == 0 {
		f = y
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if W == 0 {
		f = y
		goto e
	}
	Fn14084(m, W)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = 0
	aa = 1
	goto U
Q:
	z = Fn14131(m, 23565816)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = z
	if z == 0 {
		f = o
		goto e
	}
	A = z
	goto R
S:
	B = Fn14086(m, 12)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = B
	if B == 0 {
		f = o
		goto e
	}
	Z = B
	goto T
x:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = bs
	goto y
v:
	ae = -1
	goto w
}
func Fn16258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, bf, b, ab, bg, ac, e, ad, bh, H, ae, af, ag, ah, ai, aj int32
	var ak, bi, bj, bk, bl, x, al, am, bm, I, y, bn, bo, z, bp, c int32
	var f, g, an, bq, l, A, ao, n, br, bs, J, ap, aq, s, ar, as int32
	var t, K, L, at, au, bt, av, bu, N, bv, bw, aw, B, ax, j, bx int32
	var by, bz, ay, az, aA, bA, bB, aB, bC, O, aC, bD, bE, bF, bG, bH int32
	var P, aD, bI, bJ, bK, aE, aF, aG, bL, aH, Q, bM, bN, aI, aJ, aK int32
	var bO, aL, R, bP, aM, bQ, bR, C, bS, d, h, i, aN, bT, o, D int32
	var aO, p, bU, bV, S, aP, aQ, u, aR, aS, v, T, U, aT, aU, bW int32
	var aV, bX, V, bY, bZ, aW, E, aX, k, b0, b1, b2, aY, aZ, a0, b3 int32
	var b4, a1, b5, W, a2, b6, b7, b8, b9, ca, X, a3, cb, Y, a4, a5 int32
	var w, cc, q, a6, cd, ce, a7, a8, a9, ba, cf, cg, bb, ch, ci, cj int32
	var bc, Z, ck, cl, r int32
	var F, bd, be, aa, cm int64
	_ = cd
	G = 0
	bf = m.G0
	b = bf - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	if l1 == G {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ac {
		goto l
	}
	bb = l3
m:
	if bb != 0 {
		goto n
	}
	bc = 1
	Z = b + 20
o:
	ck = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ck + bc
	cl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	r = cl
a:
	m.G0 = b + 32
	return r
k:
	ab = 1
	if l3 == 0 {
		r = ab
		goto a
	}
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bg)
	r = ab
	goto a
l:
	e = l1 + ac*24 - 16
	ad = G
p:
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if bh == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if H != 0 {
		goto q
	}
r:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if bi&1 != 0 {
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bk != 2 {
		goto t
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch bl {
	case 0:
		I = 1
		y = b + 20
		goto g
	case 1:
		x = 0
		goto c
	default:
	}
	x = 45
c:
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(x)
	am = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al + am
	bm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bm + am
	I = -1
	y = b + 24
g:
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bn + I
t:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	z = Fn16266(m, l0, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto d
	}
	if z == 0 {
		goto u
	}
	c = b + 28
	f = b + 24
	g = b + 20
	an = 0
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	l = Fn27955(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = bq + l
	if l != 0 {
		goto v
	}
	t = an
w:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	L = t & 255
	at = base.B2i32(L != 0)
	if uint32(K) <= uint32(at) {
		goto x
	}
	if L != 0 {
		goto y
	}
	B = K
z:
	ax = 1
	if uint32(B) < uint32(at+l+ax) {
		goto A
	}
	j = l
B:
	if j != 0 {
		goto C
	}
	az = B
D:
	if t&255 != 0 {
		goto E
	}
F:
	if uint32(l) <= uint32(j) {
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if bE != 1 {
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(bG)
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bH + 1
	P = f
	aD = -1
G:
	bI = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bI + aD
h:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch bJ {
	case 0:
		goto i
	case 1:
		goto H
	default:
	}
b:
	ba = ad + 1
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ba < cf {
		e = e - 24
		ad = ba
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bb = cg
	goto m
q:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch ae {
	case 0:
		ai = 1
		aj = H
		ak = b + 20
		goto I
	case 1:
		af = 0
		goto J
	default:
	}
	af = 44
J:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(af)
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag + ah
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H + ah
	ai = -1
	aj = ae
	ak = b + 24
I:
	*(*int32)(unsafe.Add(a, uint32(ak))) = ai + aj
	goto r
s:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch bj {
	case 0:
		I = 1
		y = b + 20
		goto g
	case 1:
		x = 0
		goto c
	default:
	}
	x = 63
	goto c
d:
	return 0
u:
	r = 0
	goto a
v:
	A = z
	ao = l
	n = an
K:
	br = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	bs = Fn15798(m, br, 7)
	a = m.M
	if bs != 0 {
		s = n
		goto e
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if J == 46 {
		s = n
		goto e
	}
	if J == 95 {
		s = n
		goto e
	}
	if n&255 != 0 {
		goto L
	}
	ap = 39
M:
	if J == 39 {
		goto N
	}
	aq = ap
O:
	s = aq
e:
	ar = 1
	as = ao - ar
	if as != 0 {
		A = A + ar
		ao = as
		n = s
		goto K
	}
	t = s
	goto w
L:
	ap = n
	goto M
N:
	aq = 34
	goto O
x:
	if L != 0 {
		goto P
	}
	au = 0
Q:
	P = g
	aD = au
	goto G
P:
	au = 2
	goto Q
y:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if K != 1 {
		goto R
	}
	av = 0
S:
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(av)
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu + N
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bv + N
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = bw - N
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	B = aw
	goto z
R:
	av = t
	goto S
A:
	j = B - ax
	goto B
C:
	if j != 0 {
		goto T
	}
U:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = by + j
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = bz - j
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	az = ay
	goto D
T:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, bx, z, j)
	goto U
E:
	switch az {
	case 0:
		O = g
		aC = 1
		goto V
	case 1:
		aA = 0
		goto W
	default:
	}
	aA = t
W:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(aA)
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB + aB
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bC + aB
	O = f
	aC = -1
V:
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bD + aC
	goto F
i:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch bN {
	case 0:
		aL = 1
		R = b + 20
		goto X
	case 1:
		aI = 0
		goto Y
	default:
	}
	aI = 61
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(aI)
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aJ + aK
	bO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bO + aK
	aL = -1
	R = b + 24
X:
	bP = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bP + aL
	aM = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch bQ {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
		r = aM
		goto a
	}
H:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch bK {
	case 0:
		aH = 1
		Q = b + 20
		goto ab
	case 1:
		aE = 0
		goto ac
	default:
	}
	aE = 33
ac:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(aE)
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aF + aG
	bL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bL + aG
	aH = -1
	Q = b + 24
ab:
	bM = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = bM + aH
	goto i
aa:
	F = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if F < 0 {
		goto ad
	}
	Y = 1
ae:
	bd = F >> 63
	be = F ^ bd - bd
	if 10 <= uint64(be) {
		goto af
	}
	w = Y
ag:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cc + w
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if q == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cd = Fn14270(m, a6, q, 8886096, b)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto d
	}
	a7 = q - w
	if uint32(a7) <= uint32(q) {
		goto ah
	}
	a8 = 0
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a8
	if uint32(q) < uint32(w) {
		goto aj
	}
	a9 = w
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a6 + a9
	goto b
Z:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	C = Fn16269(m, l0, bR)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto d
	}
	if C == 0 {
		r = aM
		goto a
	}
	d = b + 28
	h = b + 24
	i = b + 20
	aN = 0
	bT = *(*int32)(unsafe.Add(a, uint32(i)))
	o = Fn27955(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = bT + o
	if o != 0 {
		goto al
	}
	v = aN
am:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	U = v & 255
	aT = base.B2i32(U != 0)
	if uint32(T) <= uint32(aT) {
		goto an
	}
	if U != 0 {
		goto ao
	}
	E = T
ap:
	aX = 1
	if uint32(E) < uint32(aT+o+aX) {
		goto aq
	}
	k = o
ar:
	if k != 0 {
		goto as
	}
	aZ = E
at:
	if v&255 != 0 {
		goto au
	}
av:
	if uint32(o) <= uint32(k) {
		goto j
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if b7 != 1 {
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(b9)
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ca + 1
	X = h
	a3 = -1
aw:
	cb = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = cb + a3
j:
	goto b
al:
	D = C
	aO = o
	p = aN
ax:
	bU = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	bV = Fn15798(m, bU, 7)
	a = m.M
	if bV != 0 {
		u = p
		goto f
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if S == 46 {
		u = p
		goto f
	}
	if S == 95 {
		u = p
		goto f
	}
	if p&255 != 0 {
		goto ay
	}
	aP = 39
az:
	if S == 39 {
		goto aA
	}
	aQ = aP
aB:
	u = aQ
f:
	aR = 1
	aS = aO - aR
	if aS != 0 {
		D = D + aR
		aO = aS
		p = u
		goto ax
	}
	v = u
	goto am
ay:
	aP = p
	goto az
aA:
	aQ = 34
	goto aB
an:
	if U != 0 {
		goto aC
	}
	aU = 0
aD:
	X = i
	a3 = aU
	goto aw
aC:
	aU = 2
	goto aD
ao:
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if T != 1 {
		goto aE
	}
	aV = 0
aF:
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(aV)
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	V = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bX + V
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bY + V
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	aW = bZ - V
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	E = aW
	goto ap
aE:
	aV = v
	goto aF
aq:
	k = E - aX
	goto ar
as:
	if k != 0 {
		goto aG
	}
aH:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b1 + k
	b2 = *(*int32)(unsafe.Add(a, uint32(h)))
	aY = b2 - k
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	aZ = aY
	goto at
aG:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, b0, C, k)
	goto aH
au:
	switch aZ {
	case 0:
		W = i
		a2 = 1
		goto aI
	case 1:
		a0 = 0
		goto aJ
	default:
	}
	a0 = v
aJ:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(a0)
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	a1 = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4 + a1
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b5 + a1
	W = h
	a2 = -1
aI:
	b6 = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = b6 + a2
	goto av
ad:
	Y = 2
	goto ae
af:
	a4 = Y
	aa = be
aK:
	a5 = a4 + 1
	cm = base.I64_div_u_s(aa, int64(10))
	if 99 < uint64(aa) {
		a4 = a5
		aa = cm
		goto aK
	}
	w = a5
	goto ag
ah:
	a8 = a7
	goto ai
aj:
	a9 = q
	goto ak
n:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(ci)
	cj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cj + 1
	bc = -1
	Z = b + 24
	goto o
}
func Fn16379(m *base.Module, l0 int32) int32 {
	bg := m.M
	var z, G, H, aV, I, aW, J, aX, K, aY, L, aZ, N, a0, O, a1 int32
	var P, a2, Q, a3, R, a4, S, a5, T, a6, U, a7, V, a8, W, a9 int32
	var X, ba, Y, bb, Z, bc, bd, aa, ab, A, ac, be, f int32
	var ad, b, B, ae, c, af, d, ag, ah, g, ai, aj, h, ak, al, i int64
	var am, an, j, ao, ap, k, aq, ar, l, as, at, n, au, av, o, aw int64
	var ax, p, ay, az, q, aA, aB, r, aC, aD, s, aE, aF, t, aG, aH int64
	var u, aI, aJ, C, aK, a, D, e, aL, aM, aN, v, E, aO, aP, aQ int64
	var w, aR, x, aS, aT, y, aU, F, bf int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba
	_, _, _ = bb, bc, bd
	z = base.I32_rotl(l0-2048, int32(23))
	if base.B2i32(uint32(z) <= 26)&(int32(base.Ui32(int32(67115285))>>(uint(z)%32))&1) == 0 {
		if 687736 < l0 {
			f = 1200
		} else {
			if l0 < 8 {
				f = 0
			} else {
				ad = base.I64_extend_i32_u(l0) * 181704
				b = ad
				G = 0
				for {
					H = G + 262144
					B = int64(uint64(b) >> 1)
					if 1048575 < uint64(b) {
						b = B
						G = H
						continue
					}
					break
					break
				}
				aV = base.B2i32(741455 < uint64(b))
				if 741455 < uint64(b) {
					I = 131072
				} else {
					I = 0
				}
				if 741455 < uint64(b) {
					ae = 19
				} else {
					ae = 18
				}
				c = int64(uint64(B*B) >> (uint(ae) % 64))
				aW = base.B2i32(370727 < uint64(c))
				if 370727 < uint64(c) {
					J = 65536
				} else {
					J = 0
				}
				if 370727 < uint64(c) {
					af = 19
				} else {
					af = 18
				}
				d = int64(uint64(c*c) >> (uint(af) % 64))
				aX = base.B2i32(370727 < uint64(d))
				if 370727 < uint64(d) {
					K = 32768
				} else {
					K = 0
				}
				if 370727 < uint64(d) {
					ag = 19
				} else {
					ag = 18
				}
				ah = int64(uint64(d*d) >> (uint(ag) % 64))
				g = ah * ah
				aY = base.B2i32(137438953471 < uint64(g))
				if 137438953471 < uint64(g) {
					L = 16384
				} else {
					L = 0
				}
				if 137438953471 < uint64(g) {
					ai = 19
				} else {
					ai = 18
				}
				aj = int64(uint64(g) >> (uint(ai) % 64))
				h = aj * aj
				aZ = base.B2i32(137438953471 < uint64(h))
				if 137438953471 < uint64(h) {
					N = 8192
				} else {
					N = 0
				}
				if 137438953471 < uint64(h) {
					ak = 19
				} else {
					ak = 18
				}
				al = int64(uint64(h) >> (uint(ak) % 64))
				i = al * al
				a0 = base.B2i32(137438953471 < uint64(i))
				if 137438953471 < uint64(i) {
					O = 4096
				} else {
					O = 0
				}
				if 137438953471 < uint64(i) {
					am = 19
				} else {
					am = 18
				}
				an = int64(uint64(i) >> (uint(am) % 64))
				j = an * an
				a1 = base.B2i32(137438953471 < uint64(j))
				if 137438953471 < uint64(j) {
					P = 2048
				} else {
					P = 0
				}
				if 137438953471 < uint64(j) {
					ao = 19
				} else {
					ao = 18
				}
				ap = int64(uint64(j) >> (uint(ao) % 64))
				k = ap * ap
				a2 = base.B2i32(137438953471 < uint64(k))
				if 137438953471 < uint64(k) {
					Q = 1024
				} else {
					Q = 0
				}
				if 137438953471 < uint64(k) {
					aq = 19
				} else {
					aq = 18
				}
				ar = int64(uint64(k) >> (uint(aq) % 64))
				l = ar * ar
				a3 = base.B2i32(137438953471 < uint64(l))
				if 137438953471 < uint64(l) {
					R = 512
				} else {
					R = 0
				}
				if 137438953471 < uint64(l) {
					as = 19
				} else {
					as = 18
				}
				at = int64(uint64(l) >> (uint(as) % 64))
				n = at * at
				a4 = base.B2i32(137438953471 < uint64(n))
				if 137438953471 < uint64(n) {
					S = 256
				} else {
					S = 0
				}
				if 137438953471 < uint64(n) {
					au = 19
				} else {
					au = 18
				}
				av = int64(uint64(n) >> (uint(au) % 64))
				o = av * av
				a5 = base.B2i32(137438953471 < uint64(o))
				if 137438953471 < uint64(o) {
					T = 128
				} else {
					T = 0
				}
				if 137438953471 < uint64(o) {
					aw = 19
				} else {
					aw = 18
				}
				ax = int64(uint64(o) >> (uint(aw) % 64))
				p = ax * ax
				a6 = base.B2i32(137438953471 < uint64(p))
				if 137438953471 < uint64(p) {
					U = 64
				} else {
					U = 0
				}
				if 137438953471 < uint64(p) {
					ay = 19
				} else {
					ay = 18
				}
				az = int64(uint64(p) >> (uint(ay) % 64))
				q = az * az
				a7 = base.B2i32(137438953471 < uint64(q))
				if 137438953471 < uint64(q) {
					V = 32
				} else {
					V = 0
				}
				if 137438953471 < uint64(q) {
					aA = 19
				} else {
					aA = 18
				}
				aB = int64(uint64(q) >> (uint(aA) % 64))
				r = aB * aB
				a8 = base.B2i32(137438953471 < uint64(r))
				if 137438953471 < uint64(r) {
					W = 16
				} else {
					W = 0
				}
				if 137438953471 < uint64(r) {
					aC = 19
				} else {
					aC = 18
				}
				aD = int64(uint64(r) >> (uint(aC) % 64))
				s = aD * aD
				a9 = base.B2i32(137438953471 < uint64(s))
				if 137438953471 < uint64(s) {
					X = 8
				} else {
					X = 0
				}
				if 137438953471 < uint64(s) {
					aE = 19
				} else {
					aE = 18
				}
				aF = int64(uint64(s) >> (uint(aE) % 64))
				t = aF * aF
				ba = base.B2i32(137438953471 < uint64(t))
				if 137438953471 < uint64(t) {
					Y = 4
				} else {
					Y = 0
				}
				if 137438953471 < uint64(t) {
					aG = 19
				} else {
					aG = 18
				}
				aH = int64(uint64(t) >> (uint(aG) % 64))
				u = aH * aH
				bb = base.B2i32(137438953471 < uint64(u))
				if 137438953471 < uint64(u) {
					Z = 2
				} else {
					Z = 0
				}
				if 137438953471 < uint64(u) {
					aI = 19
				} else {
					aI = 18
				}
				aJ = int64(uint64(u) >> (uint(aI) % 64))
				C = 18
				aK = base.I64_div_u_s(base.I64_extend_i32_u(H|(I|J|K|L|N|O)+P+Q+R+S+T+U+V+W+X+Y+Z+base.B2i32(137438953471 < uint64(aJ*aJ)))<<(uint(C)%64), int64(378193))
				a = 63
				D = 0
				e = int64(uint64(int64(uint64(aK*ad)>>(uint(C)%64))*aK) >> (uint(C) % 64))
				for {
					aL = 1
					aM = D << (uint(aL) % 64)
					aN = aM | aL
					v = D * aN * 6
					bc = base.B2i32(uint64(v) < uint64(int64(uint64(e)>>(uint(a)%64))))
					if uint64(v) < uint64(int64(uint64(e)>>(uint(a)%64))) {
						E = aN
					} else {
						E = aM
					}
					aO = 1
					aP = E << (uint(aO) % 64)
					aQ = aP | aO
					w = E * aQ * 6
					aR = -1
					x = a - 3
					aS = 0
					if uint64(v) < uint64(int64(uint64(e)>>(uint(a)%64))) {
						aT = (v ^ aR) << (uint(a) % 64)
					} else {
						aT = aS
					}
					y = aT + e
					bd = base.B2i32(uint64(w) < uint64(int64(uint64(y)>>(uint(x)%64))))
					if uint64(w) < uint64(int64(uint64(y)>>(uint(x)%64))) {
						aU = (w ^ aR) << (uint(x) % 64)
					} else {
						aU = aS
					}
					if uint64(w) < uint64(int64(uint64(y)>>(uint(x)%64))) {
						F = aQ
					} else {
						F = aP
					}
					if 5 < a {
						a = a - 6
						D = F
						e = aU + y
						continue
					}
					break
					break
				}
				bf = base.I64_div_u_s(int64(uint64(F*2064801792)>>18)-1229455, int64(181704))
				aa = (base.I32_wrap_i64(bf) + 4) & 65528
				if uint32(l0) < 15361 {
					ab = 256
				} else {
					ab = 1200
				}
				if uint32(l0) < 7681 {
					A = 192
				} else {
					A = ab
				}
				if uint32(aa) < uint32(A) {
					ac = aa
				} else {
					ac = A
				}
				f = ac
			}
		}
	} else {
		be = int32(*(*uint16)(unsafe.Add(bg, uint32(z<<1)+uint32(_consts[120]))))
		f = be
	}
	return f & 65535
}
func Fn17044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, b, I, J int32
	var K, L, N, O, P, Q, R, d, aF, S, T, U, V, W, X, Y int32
	var Z, aa, ab, f, aG, aH, aI, aJ, aK, aL, aM, aN, c, n, o, p int32
	var q, r, s, t, e, ac, u, v, w, x, y, z, A, B, g, ad int32
	var h, k, ae, aO, aP, aQ, af, ag, aR, ah, aS, C, ai, aT, aj, aU int32
	var aV, ak, al, am, D, an, aW, aX, i, l, ao, aY, aZ, ap, E, F int32
	var a0, G, aq, ar, as, H, a1 int32
	var a2, a3, a4, a5 int64
	j = 0
	at = m.G0
	m.G0 = at - 32
	au = m.G0
	if au < j {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, _consts[121]))
	aw = *(*int32)(unsafe.Add(a, _consts[122]))
	ax = *(*int32)(unsafe.Add(a, _consts[123]))
	ay = *(*int32)(unsafe.Add(a, _consts[124]))
	az = *(*int32)(unsafe.Add(a, _consts[125]))
	aA = *(*int32)(unsafe.Add(a, _consts[126]))
	aB = *(*int32)(unsafe.Add(a, _consts[127]))
	aC = *(*int32)(unsafe.Add(a, _consts[128]))
	aD = *(*int32)(unsafe.Add(a, _consts[129]))
	aE = *(*int32)(unsafe.Add(a, _consts[130]))
	b = l1
	I = av
	J = aw
	K = ax
	L = ay
	N = az
	O = aA
	P = aB
	Q = aC
	R = aD
	d = aE
c:
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	switch aF {
	case 0:
		goto l
	default:
		f = d
	case 40:
		goto m
	case 41:
		goto n
	case 42:
		goto o
	case 43:
		goto p
	case 44:
		goto q
	case 45:
		goto r
	case 46:
		goto s
	case 48:
		goto t
	case 49:
		goto u
	case 50:
		goto v
	}
a:
	b = b + 8
	d = f
	goto c
k:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a1 = m.G0
	m.G0 = a1 + 32
	return H
h:
	H = as
	goto g
l:
	aG = *(*int32)(unsafe.Add(a, _consts[131]))
	aH = *(*int32)(unsafe.Add(a, _consts[132]))
	aI = *(*int32)(unsafe.Add(a, _consts[133]))
	aJ = *(*int32)(unsafe.Add(a, _consts[134]))
	aK = *(*int32)(unsafe.Add(a, _consts[135]))
	aL = *(*int32)(unsafe.Add(a, _consts[136]))
	aM = *(*int32)(unsafe.Add(a, _consts[137]))
	aN = *(*int32)(unsafe.Add(a, _consts[138]))
	c = l1
	n = aG
	o = aH
	p = aI
	q = aJ
	r = aK
	s = aL
	t = aM
	e = aN
d:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	switch ac - 96 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		g = e
		goto b
	case 5:
		goto A
	case 6:
		goto B
	case 7:
		goto C
	case 8:
		goto D
	default:
	}
	if ac != 0 {
		g = e
		goto b
	}
	ad = 1
E:
	if ad == 0 {
		as = j
		goto h
	}
	h = l1
	k = j
	ae = j
i:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	switch aO {
	case 0:
		goto F
	default:
		af = k
	case 2:
		goto G
	case 4:
		goto H
	}
I:
	h = h + 8
	k = af
	goto i
s:
	if d != 0 {
		f = d
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[130])) = ab
	f = ab
	goto a
r:
	if R != 0 {
		f = d
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[129])) = aa
	b = b + 8
	R = aa
	goto c
q:
	if Q != 0 {
		f = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[128])) = Z
	b = b + 8
	Q = Z
	goto c
v:
	if P != 0 {
		f = d
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[127])) = Y
	b = b + 8
	P = Y
	goto c
t:
	if O != 0 {
		f = d
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[126])) = X
	b = b + 8
	O = X
	goto c
u:
	if N != 0 {
		f = d
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[125])) = W
	b = b + 8
	N = W
	goto c
p:
	if L != 0 {
		f = d
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[124])) = V
	b = b + 8
	L = V
	goto c
o:
	if K != 0 {
		f = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[123])) = U
	b = b + 8
	K = U
	goto c
n:
	if J != 0 {
		f = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[122])) = T
	b = b + 8
	J = T
	goto c
m:
	if I != 0 {
		f = d
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[121])) = S
	b = b + 8
	I = S
	goto c
b:
	c = c + 8
	e = g
	goto d
e:
	ad = 0
	goto E
x:
	B = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if e == 0 {
		goto J
	}
	if B == e {
		g = e
		goto b
	}
	goto e
D:
	A = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if t == 0 {
		goto K
	}
	if A == t {
		g = e
		goto b
	}
	goto e
z:
	z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if s == 0 {
		goto L
	}
	if z == s {
		g = e
		goto b
	}
	goto e
C:
	y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if r == 0 {
		goto M
	}
	if y == r {
		g = e
		goto b
	}
	goto e
w:
	x = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if q == 0 {
		goto N
	}
	if x == q {
		g = e
		goto b
	}
	goto e
B:
	w = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if p == 0 {
		goto O
	}
	if w == p {
		g = e
		goto b
	}
	goto e
y:
	v = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if o == 0 {
		goto P
	}
	if v == o {
		g = e
		goto b
	}
	goto e
A:
	u = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if n == 0 {
		goto Q
	}
	if u == n {
		g = e
		goto b
	}
	goto e
Q:
	*(*int32)(unsafe.Add(a, _consts[131])) = u
	c = c + 8
	n = u
	goto d
P:
	*(*int32)(unsafe.Add(a, _consts[132])) = v
	c = c + 8
	o = v
	goto d
O:
	*(*int32)(unsafe.Add(a, _consts[133])) = w
	c = c + 8
	p = w
	goto d
N:
	*(*int32)(unsafe.Add(a, _consts[134])) = x
	c = c + 8
	q = x
	goto d
M:
	*(*int32)(unsafe.Add(a, _consts[135])) = y
	c = c + 8
	r = y
	goto d
L:
	*(*int32)(unsafe.Add(a, _consts[136])) = z
	c = c + 8
	s = z
	goto d
K:
	*(*int32)(unsafe.Add(a, _consts[137])) = A
	c = c + 8
	t = A
	goto d
J:
	*(*int32)(unsafe.Add(a, _consts[138])) = B
	g = B
	goto b
F:
	if k == 0 {
		goto R
	}
	ag = Fn19819(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ag
	if ag != 0 {
		goto S
	}
	ai = 0
T:
	Fn19820(m, ai)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto f
	}
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = aj
	H = aj
	goto g
H:
	aQ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	af = aQ
	goto I
G:
	aP = *(*int32)(unsafe.Add(a, uint32(h+4)))
	h = h + 8
	ae = aP
	goto i
R:
	H = 0
	goto g
f:
	return 0
U:
	aU = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto f
	}
	if C != 0 {
		goto V
	}
W:
	ak = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ak != 0 {
		goto X
	}
Y:
	al = *(*int32)(unsafe.Add(a, uint32(l3)))
	if al != 0 {
		goto Z
	}
aa:
	am = *(*int32)(unsafe.Add(a, uint32(l3)))
	if am != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 23571376
	D = 0
	an = 23571424
	aW = *(*int32)(unsafe.Add(a, _consts[139]))
	if aW == D {
		goto ad
	}
ae:
	as = 1
	goto h
S:
	ah = Fn17058(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ah != 0 {
		goto U
	}
	ai = C
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aU
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(ak))) = l0
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ah
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = ae
	goto ac
ad:
	aX = *(*int32)(unsafe.Add(a, _consts[140]))
	if aX != 0 {
		goto af
	}
	G = an
	aq = D
ag:
	ar = aq << 4
	a4 = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[141]))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[139]))) = a5
	goto ae
af:
	i = an
	l = D
ah:
	ao = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if ao != 0 {
		goto ai
	}
j:
	ap = l << 4
	a2 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[141]))) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[139]))) = a3
	E = l + 1
aj:
	F = i + 20
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a0 != 0 {
		i = F
		l = E
		goto ah
	}
	G = F
	aq = E
	goto ag
ai:
	aY = m.T0[ao].(func(*base.Module) int32)(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto f
	}
	if aY == 0 {
		E = l
		goto aj
	}
	goto j
	goto j
}
func Fn18627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, E, s, ao, ap, t, aq, F, ar, as, at, G int32
	var H, au, av, u, aw, v, ax, ay, w, az, e, l, aA, aB, I, J int32
	var aC, K, aD, g, aE, i, aF, f, aG, L, aH, aI, aJ, n, aK, aL int32
	var x, aM, aN, aO, aP, aQ, N, O, y, j, P, Q, R, aR, S, z int32
	var k, A, T, U, aS, aT, V, W, X, Y, Z, d, aa, o, ab, ac int32
	var aU, ad, aV, aW, ae, aX, aY, aZ, B, C, af, a0, a1, a2, ag, a3 int32
	var a4, ah, h, a5, D, a6, a7, a8, a9, ba, bb, bc, bd, p, q, r int32
	var be, bf, ai, bg, bh, bi, bj, c int32
	var aj, bk, bl, bm, bn int64
	ak = m.G0
	b = ak - 128
	m.G0 = b
	al = Fn18628(m, l0, l3)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		c = 0
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	if an != 0 {
	}
	E = l0 + 4
	s = *(*int32)(unsafe.Add(a, uint32(E)))
	if s == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ar == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(F)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if as == at {
		goto g
	}
	G = 183
	H = 105
l:
	Fn14959(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn14960(m, 8984005, G, 8406984)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 57, H, u, u)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	c = u
b:
	m.G0 = b + 128
	return c
a:
	return 0
j:
	Fn14959(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn14960(m, 8984005, 204, 8777854)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 57, 155, t, t)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	c = t
	goto b
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if v == 0 {
		goto m
	}
	e = 0
	if l1 == e {
		c = e
		goto b
	}
	if l2 < 0 {
		c = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if 7 < uint32(l) {
		c = e
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = int32(1) << (uint(l) % 32)
	if K&73 == 0 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	g = aD
h:
	if l2 < g {
		c = e
		goto b
	}
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	aE = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(aE)
	bk = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(v)+6))
	*(*int64)(unsafe.Add(a, uint32(b)+6)) = bl
	i = Fn14340(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	f = Fn14340(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if f != 0 {
		goto o
	}
	L = 0
p:
	if L == 0 {
		goto q
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[142]))))
	if aJ != 0 {
		goto r
	}
	n = 4
s:
	if J == 0 {
		goto c
	}
	if I == 0 {
		goto c
	}
	if aB == 0 {
		goto c
	}
	if I < n {
		goto t
	}
	aN = Fn14349(m, J, n, i)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto i
	}
	aP = Fn14421(m, f, i, aA)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto i
	}
	N = b + 32
	O = 0
	y = Fn14336(m, f)
	a = m.M
	j = base.I32_div_s(y+7, int32(8))
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if P == O {
		goto u
	}
	if uint32(y+14) < 15 {
		goto v
	}
	Q = 1
	R = 0
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = 2
	z = R - aR<<(uint(S)%32)
	k = R
	A = j
	T = O
w:
	U = 31
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+k&-4)))
	V = 255
	W = z >> (uint(U) % 32) & int32(uint32(aT)>>(uint(k<<3)%32)) & V
	X = W + T
	*(*uint8)(unsafe.Add(a, uint32(A+(N-Q)))) = uint8(X)
	Y = 1
	Z = A - Y
	if Z != 0 {
		z = z + Y
		k = int32(uint32(k+(Q-P<<(uint(S)%32)))>>(uint(U)%32)) + k
		A = Z
		T = base.B2i32(uint32(X&V) < uint32(W))
		goto w
	}
x:
	d = j
d:
	if d <= 0 {
		goto c
	}
	if d != 1 {
		goto y
	}
	C = 1
z:
	af = b - C + 14
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b+32+(d-C)))))
	a2 = a0 ^ a1
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(a2)
c:
	bm = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+6))
	*(*int64)(unsafe.Add(a, uint32(b)+22)) = bn
	ag = b - n + 29
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	a4 = a3 ^ l
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(a4)
	ah = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(ah)
	if g != 0 {
		goto A
	}
B:
	h = Fn15058(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if h == 0 {
		goto C
	}
	D = 0
	a6 = Fn15070(m, h, s, aC, b+16)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 <= 0 {
		p = D
		goto e
	}
	a8 = Fn15073(m, h)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 <= 0 {
		p = D
		goto e
	}
	ba = Fn15065(m, h, l1, b+124, b+48, g)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba <= 0 {
		p = D
		goto e
	}
	bc = Fn15068(m, h, l1, b+124)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	p = base.B2i32(0 < bc)
e:
	q = p
	r = h
f:
	Fn15059(m, r)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn15844(m, b+32, 16)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ai = 16
	Fn15844(m, b+ai, ai)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn15844(m, b, 16)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn14337(m, i)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn14337(m, f)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	c = q
	goto b
k:
	G = 179
	H = 128
	goto l
m:
	Fn14959(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn14960(m, 8984005, 210, 8777854)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 57, 131, w, w)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	c = w
	goto b
D:
	g = 14
	goto h
n:
	if K&164 != 0 {
		goto D
	}
	g = 20
	goto h
o:
	L = i
	goto p
q:
	Fn14339(m, i)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn14339(m, f)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	c = e
	goto b
r:
	n = 6
	goto s
i:
	q = e
	r = 0
	goto f
t:
	Fn14959(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn14960(m, 8984005, 457, 9100160)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 57, 259, x, x)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	q = e
	r = x
	goto f
u:
	if uint32(y+14) < 15 {
		goto E
	}
	if j == 0 {
		goto x
	}
	base.MemoryFill(m, N, int32(0), j)
	d = j
	goto d
E:
	d = 0
	goto d
v:
	d = 0
	goto d
y:
	aa = 0
	o = aa
F:
	ab = o + b
	ac = ab + 13
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	ad = o + (b + d + 30)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ad+1))))
	aW = aU ^ aV
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(aW)
	ae = ab + 12
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	aZ = aX ^ aY
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(aZ)
	B = o - 2
	if aa-d&2147483646 != B {
		o = B
		goto F
	}
	if d&1 == 0 {
		goto c
	}
	C = 1 - B
	goto z
A:
	base.MemoryFill(m, b+48, int32(0), g)
	goto B
C:
	q = 0
	r = ah
	goto f
}
func Fn19174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, e, aA, k, aB, aC, aD, b, f, I, aE, aF, aG, aH, l, g int32
	var aI, aJ, aK, aL, J, aM, n, aN, aO, w, aP, aQ, K, L, aR, N int32
	var O, P, aS, x, aT, Q, R, o, aU, y, S, T, aV, aW, aX, aY int32
	var p, U, aZ, a0, V, W, d, z, A, B, X, q, Y, a1, a2, Z int32
	var aa, a3, a4, ab, ac, C, D, ad, ae, af, r, ag, ah, a5, a6, ai int32
	var aj, ak, s, al, t, a7, E, am, an, a8, u, h, i, ao, a9, F int32
	var ap, aq, ba, G, ar, as, bb, at, au, bc, av, bd, aw, v, ax, be int32
	var H, ay, az, c int32
	j = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aA == j {
		c = j
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if l3 == 0 {
		b = e
		goto f
	}
	if l4 == 0 {
		b = e
		goto f
	}
	aB = Fn19185(m, l0, 2, l3, l4)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if aB == 0 {
		c = j
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	b = aD
f:
	if l2 == 0 {
		p = j
		goto c
	}
	f = b + 238
	I = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if I != 0 {
		goto g
	}
h:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	aG = Fn15022(m, aE, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if aG == 0 {
		goto i
	}
	l = l1
	g = l2
j:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	aK = Fn15023(m, aI, f, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if aK == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(g) < uint32(aM) {
		goto l
	}
	w = 0
	aP = Fn15024(m, J, l, w)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if aP == 0 {
		c = w
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = g - K
	if L == 0 {
		p = w
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	N = f + aR
	O = 1
	P = N - O
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	x = aS + O
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(x)
	if x&255 == x {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	Q = aT - 1
	if Q == 0 {
		goto d
	}
	R = Q
	o = N - 2
m:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	y = aU + 1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(y)
	if y&255 == y {
		goto d
	}
	S = 1
	T = R - S
	if T != 0 {
		R = T
		o = o - S
		goto m
	}
d:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	aX = Fn15022(m, aV, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if aX != 0 {
		l = l + K
		g = L
		goto j
	}
	c = 0
a:
	return c
b:
	return 0
c:
	U = 0
	aZ = Fn19185(m, l0, 3, U, U)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aZ == 0 {
		c = p
		goto a
	}
	V = 16
	W = e + V
	d = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if d == 0 {
		goto n
	}
	z = d + e
	if d == 1 {
		goto o
	}
	A = 0
	B = A
	X = A
p:
	q = z + B
	Y = q + 15
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(q+126))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	Z = a1 + (X + a2)
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(Z)
	aa = q + 14
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(q+125))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ab = 8
	ac = a3 + (a4 + int32(uint32(Z)>>(uint(ab)%32)))
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(ac)
	C = int32(uint32(ac) >> (uint(ab) % 32))
	D = B - 2
	if A-d&-2 != D {
		B = D
		X = C
		goto p
	}
	ad = z + D
	ae = ad + 15
	if d&1 == 0 {
		aj = C
		ak = ae
		goto q
	}
	af = C
	r = ae
	ag = ad + 127
r:
	ah = 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ag-ah))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ai = a5 + (af + a6)
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ai)
	aj = int32(uint32(ai) >> 8)
	ak = r - ah
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if aj == 0 {
		u = s
		goto e
	}
	if s == d {
		u = s
		goto e
	}
	al = d - s
	t = ak
s:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	E = a7 + 1
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(E)
	if E&255 == E {
		goto t
	}
	am = 1
	an = al + am
	if an != 0 {
		al = an
		t = t - am
		goto s
	}
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	u = a8
e:
	h = u + W
	i = 1
	ao = h - i
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	F = 255
	ap = a9 + k&F
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(ap)
	aq = h - 2
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	G = 8
	ar = ba + int32(uint32(ap)>>(uint(G)%32)) + int32(uint32(k)>>8)&F
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(ar)
	as = h - 3
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	at = bb + int32(uint32(ar)>>(uint(G)%32)) + int32(uint32(k)>>(uint(V)%32))&F
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(at)
	au = h - 4
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	av = bc + int32(uint32(at)>>(uint(G)%32)) + int32(uint32(k)>>24)
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(av)
	if uint32(av) < 256 {
		c = i
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	aw = bd - 4
	if aw == 0 {
		c = i
		goto a
	}
	v = h - 5
	ax = aw
u:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	H = be + 1
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(H)
	if H&255 == H {
		c = i
		goto a
	}
	ay = 1
	az = ax - ay
	if az != 0 {
		v = v - ay
		ax = az
		goto u
	}
	c = i
	goto a
g:
	base.MemoryCopy(m, f, b+16, I)
	goto h
i:
	return 0
k:
	return 0
l:
	n = 0
	aN = Fn15024(m, J, f, n)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if aN == 0 {
		c = n
		goto a
	}
	if g == 0 {
		p = n
		goto c
	}
	base.MemoryCopy(m, l, f, g)
	p = n
	goto c
n:
	u = 0
	goto e
o:
	af = 0
	r = d + W - 1
	ag = z + 127
	goto r
}
func Fn19834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, J, b, K, j, t, c, L, N, O, P, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, u, v, k, d, l, w, x int32
	var e, f, y, aK, g, aL, aM, z, aN, aO, aP, A, aQ, aR, aS, B int32
	var aT, aU, aV, n, o, p, h, C, aW, aX, aY, q, D, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, r, E, i, bd, be int32
	var bf, F, bg int32
	var s, bh, G, bi, bj, H int64
	I = m.G0
	m.G0 = I - 32
	J = m.G0
	if J < 0 {
		goto b
	}
	b = l0 + 208
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	if l2 == 12 {
		goto c
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	j = b - -64
	if uint32(l2) < 16 {
		goto d
	}
	t = l2
	c = l1
e:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	O = L ^ N
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	R = P ^ Q
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	U = S ^ T
	*(*uint8)(unsafe.Add(a, uint32(b)+66)) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	X = V ^ W
	*(*uint8)(unsafe.Add(a, uint32(b)+67)) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	aa = Y ^ Z
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	ad = ab ^ ac
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+70)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	ag = ae ^ af
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(ag)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+71)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	aj = ah ^ ai
	*(*uint8)(unsafe.Add(a, uint32(b)+71)) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	am = ak ^ al
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	ap = an ^ ao
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+74)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	as = aq ^ ar
	*(*uint8)(unsafe.Add(a, uint32(b)+74)) = uint8(as)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+75)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	av = at ^ au
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	ay = aw ^ ax
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(ay)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+77)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	aB = az ^ aA
	*(*uint8)(unsafe.Add(a, uint32(b)+77)) = uint8(aB)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+78)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	aE = aC ^ aD
	*(*uint8)(unsafe.Add(a, uint32(b)+78)) = uint8(aE)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+79)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c+15))))
	aH = aF ^ aG
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(b)+360))
	m.T0[aI].(func(*base.Module, int32, int32))(m, j, l0+304)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	u = 16
	v = c + u
	k = t - u
	if 15 < uint32(k) {
		t = k
		c = v
		goto e
	}
	d = k
	l = v
f:
	if d != 0 {
		goto g
	}
h:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+75)))
	a2 = a1 ^ int32(uint32(l2)>>29)
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(a2)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	a4 = a3 ^ int32(uint32(l2)>>21)
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(a4)
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+77)))
	a6 = a5 ^ int32(uint32(l2)>>13)
	*(*uint8)(unsafe.Add(a, uint32(b)+77)) = uint8(a6)
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+78)))
	a8 = a7 ^ int32(uint32(l2)>>5)
	*(*uint8)(unsafe.Add(a, uint32(b)+78)) = uint8(a8)
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+79)))
	ba = a9 ^ l2<<3
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(b)+360))
	m.T0[bb].(func(*base.Module, int32, int32))(m, j, l0+304)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	E = 8
	i = int32(uint32((r^base.I32_rotr(r, int32(16)))&-16711936)>>(uint(E)%32)) ^ base.I32_rotr(r, E) + 1
i:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	bd = *(*int32)(unsafe.Add(a, uint32(b)+376))
	be = *(*int32)(unsafe.Add(a, uint32(b)+372))
	m.T0[be].(func(*base.Module, int32, int32, int32))(m, b, l0+240, bd)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	F = 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32((i^base.I32_rotr(i, int32(16)))&-16711936)>>(uint(F)%32)) ^ base.I32_rotr(i, F)
	bg = m.G0
	m.G0 = bg + 32
	return 1
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16777216
	i = 2
	goto i
d:
	d = l2
	l = l1
	goto f
a:
	return 0
g:
	w = d & 3
	x = 0
	if 4 <= uint32(d) {
		goto j
	}
	o = x
k:
	p = l + o
	h = b + o - -64
	C = w
l:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aY = aW ^ aX
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aY)
	q = 1
	D = C - q
	if D != 0 {
		p = p + q
		h = h + q
		C = D
		goto l
	}
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+360))
	m.T0[aZ].(func(*base.Module, int32, int32))(m, j, l0+304)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto h
j:
	e = x
n:
	f = b + e
	y = f - -64
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	g = l + e
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aM = aK ^ aL
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(aM)
	z = f + 65
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	aP = aN ^ aO
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aP)
	A = f + 66
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	aS = aQ ^ aR
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aS)
	B = f + 67
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	aV = aT ^ aU
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(aV)
	n = e + 4
	if d&12 != n {
		e = n
		goto n
	}
	if w == 0 {
		goto m
	}
	o = n
	goto k
}
func Fn20427(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, h, e, G, H, I, J, s, l, n, K, L, c, N, O, P int32
	var Q, R, S, T, f, g, U, V, W, X, d, Y, Z, aa, ab, ac int32
	var ad, i, j, ae, af, o, ag, t, u, v, ah, w, x, ai, b, aj int32
	var y, z, ak, al, am, A, B, C, an, D, ao, ap, p, E, q, aq int32
	var r, ar, as, at, au, av, aw, ax, ay int32
	var k int64
	F = m.G0
	h = F - 32
	m.G0 = h
	e = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if e == 0 {
		goto g
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if G == 1 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = int32(*(*int16)(unsafe.Add(a, uint32(e)+34)))
	s = 12
	l = I + J*s
	n = l - s
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l-4))))
	if K != 0 {
		goto c
	}
	if l2 == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	switch L - 6 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
c:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = as
	Fn19917(m, l0, 9278346, h+16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
g:
	if l1 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn19857(m, au, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
f:
	m.G0 = h + 32
	return
n:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn19857(m, aw, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn20490(m, l0, e, n, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto f
k:
	Fn19917(m, l0, 8527318, 0)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto g
	}
a:
	return
h:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = o | ag
	t = l - 2
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	v = u | o
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(v)
	if u&1 == 0 {
		goto i
	}
	if v&96 == 0 {
		goto i
	}
	Fn19917(m, l0, 9010026, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
i:
	w = 0
	if l1 == w {
		r = w
		goto j
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if x != 60 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn19876(m, ai, 52)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if b == 0 {
		goto n
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	z = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	ak = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(ak)
	al = 173
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am & 4194824
	A = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if y < A {
		goto p
	}
	C = z
q:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(an)+132))
	if C <= D {
		q = b
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	Fn19917(m, l0, 9242617, h)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	p = b
	E = ap
s:
	if E&255 == 72 {
		r = p
		goto j
	}
	q = p
r:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l-7))))
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(aq)
	r = q
j:
	Fn20490(m, l0, e, n, r)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto f
l:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d == 0 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Y&223 != 83 {
		i = d
		j = 115
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if Z&223 != 84 {
		goto t
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if aa&223 != 79 {
		goto u
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if ab&223 != 82 {
		goto v
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ac&223 != 69 {
		goto w
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if ad&223 == 68 {
		goto x
	}
	i = d + 5
	j = 100
d:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[143]))))
	if j != af {
		goto c
	}
x:
	o = 64
	goto h
e:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(e)+36)))
	X = W - 1
	*(*uint16)(unsafe.Add(a, uint32(e)+36)) = uint16(X)
	o = 32
	goto h
m:
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c == 0 {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if N&223 != 86 {
		f = c
		g = 118
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if O&223 != 73 {
		goto y
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if P&223 != 82 {
		goto z
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if Q&223 != 84 {
		goto A
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if R&223 != 85 {
		goto B
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if S&223 != 65 {
		goto C
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if T&223 == 76 {
		goto e
	}
	f = c + 6
	g = 108
b:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[143]))))
	if g != V {
		goto c
	}
	goto e
y:
	f = c + 1
	g = 105
	goto b
z:
	f = c + 2
	g = 114
	goto b
A:
	f = c + 3
	g = 116
	goto b
B:
	f = c + 4
	g = 117
	goto b
C:
	f = c + 5
	g = 97
	goto b
t:
	i = d + 1
	j = 116
	goto d
u:
	i = d + 2
	j = 111
	goto d
v:
	i = d + 3
	j = 114
	goto d
w:
	i = d + 4
	j = 101
	goto d
o:
	p = l1
	E = x
	goto s
p:
	B = A + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	C = B
	goto q
}
func Fn20999(m *base.Module, l0 int32) int32 {
	a := m.M
	var T, j, n, U, V, W, x, y, X, o, Y, p, k, z, Z, aa int32
	var ab, ac, A, B, q, ad, d, ae, af, ag, b, C, ah, r, ai, aj int32
	var ak, al, am, g, an, ao, s, ap, aq, f, ar, as, D, E, F, at int32
	var G, au, H, t, u, h, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, i, aI, aJ, aK, aL, aM, I, c, v, aN, J, K, aO int32
	var w, aP, aQ, aR, L, aS, aT, aU, aV, aW, aX, aY, e int32
	var N, l, O, P, aZ, Q, R, a0, S int64
	T = m.G0
	j = T - 16
	m.G0 = j
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == 1 {
		goto l
	}
m:
	if 2 < n {
		goto n
	}
f:
	q = 0
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if ad&32 == q {
		H = q
		t = q
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+16))
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	N = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	b = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = *(*int64)(unsafe.Add(a, uint32(b)+24))
	C = Fn21001(m, d, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if C != 0 {
		f = C
		goto c
	}
	r = 0
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ai != 0 {
		g = r
		goto d
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aj == 0 {
		goto o
	}
	if O <= l {
		g = r
		goto d
	}
p:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32, int64) int32)(m, d, b, 1, l)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	g = al
d:
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if an == 0 {
		f = g
		goto c
	}
	if g != 0 {
		f = g
		goto c
	}
q:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = m.T0[ao].(func(*base.Module, int32, int32, int32, int64) int32)(m, d, b, 0, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aq == 0 {
		f = s
		goto c
	}
	if s == 0 {
		goto q
	}
	f = s
c:
	P = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ar == 0 {
		goto r
	}
	if N <= P {
		goto h
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
h:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	D = *(*int32)(unsafe.Add(a, uint32(as)+8))
	E = 0
	if f == E {
		goto t
	}
	F = E
u:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	G = at & -111
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = G | 78
	au = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if au == 0 {
		H = F
		t = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = G | 79
	e = f
b:
	m.G0 = j + 16
	return e
n:
	switch n - 3 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+108))
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = aI + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aK = Fn19905(m, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)+108))
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = aM - 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aK != 100 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = I | 4
i:
	e = 0
	goto b
l:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = *(*int32)(unsafe.Add(a, uint32(V)+60))
	if W == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if y <= 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(x)+20))
	o = 0
y:
	Y = *(*int32)(unsafe.Add(a, uint32(X+o<<2)))
	p = Y + 20
z:
	k = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if k == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if z == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if Z != 0 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
e:
	A = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if A != 0 {
		p = A
		goto z
	}
	B = o + 1
	if B != y {
		o = B
		goto y
	}
	goto m
A:
	aa = *(*int32)(unsafe.Add(a, uint32(k)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+68))
	if ac == 0 {
		goto e
	}
	goto B
g:
	if H|t != 0 {
		e = t
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = *(*int32)(unsafe.Add(a, uint32(u)+8))
C:
	av = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aw = m.T0[av].(func(*base.Module, int32, int32, int32, int64) int32)(m, u, h, 0, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ay != 0 {
		goto C
	}
	R = *(*int64)(unsafe.Add(a, uint32(h)+24))
	az = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if az == 0 {
		goto D
	}
	if Q <= R {
		goto j
	}
E:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 1
j:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aC | aD | 78
	e = aw
	goto b
a:
	return 0
o:
	if O < l {
		goto p
	}
	g = r
	goto d
r:
	if N < P {
		goto s
	}
	goto h
t:
	aZ = *(*int64)(unsafe.Add(a, uint32(D)+24))
	F = base.B2i32(l != aZ)
	goto u
D:
	if Q < R {
		goto E
	}
	goto j
w:
	aF = Fn21002(m, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	e = aF
	goto b
v:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aE | 1
	goto i
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = I | 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+136))
	if 0 < a0 {
		goto F
	}
G:
	J = 0
	K = Fn19915(m, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+151)) = uint8(aP)
	S = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = S
	aQ = 65282
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(aQ)
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = w
	if K == w {
		goto H
	}
k:
	L = Fn19916(m, v, K)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if L == 0 {
		e = J
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	aU = Fn19928(m, aT)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	aW = Fn19881(m, 8580213, j)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = aW
	e = L
	goto b
F:
	Fn19914(m, v, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto G
H:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if aR == 0 {
		e = J
		goto b
	}
	goto k
	goto k
}
func Fn22400(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, o, b, p, W, X, Y, Z, c, q, r, aa, ab, s, ac, ad int32
	var ae, t, af, ag, d, u, v, ah, ai, w, aj, ak, al, x, am, an int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var e, y, z, k, A, aE, aF, B, aG, aH, aI, C, aJ, aK, f, D int32
	var E, aL, F, aM, aN, aO, G, aP, aQ, g, H, I, aR, J, aS, aT int32
	var aU, K, aV, aW, l, aX, h, L, N, aY, O, aZ, a0, a1, P, a2 int32
	var a3, Q, n, a4, i, R, S, a5, T, a6, a7, a8, U, a9, ba, V int32
	if l2 != 0 {
		goto j
	}
	j = l1
k:
	if l2 != 0 {
		goto l
	}
	o = 88
m:
	b = *(*int32)(unsafe.Add(a, uint32(l0+o+l1<<2)))
	if b == 0 {
		goto n
	}
o:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if Z == 0 {
		goto p
	}
q:
	return
j:
	j = l1 + 16
	goto k
l:
	o = 104
	goto m
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 50
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	m.T0[X].(func(*base.Module, int32))(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		goto o
	}
a:
	return
p:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q + r
	aa = 255
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = ab - r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	if s != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = 24
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	m.T0[af].(func(*base.Module, int32))(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u + v
	ah = 196
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = ai - v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	if w != 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = m.T0[aj].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = 24
	am = *(*int32)(unsafe.Add(a, uint32(x)))
	m.T0[am].(func(*base.Module, int32))(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = y + z
	k = ao + (ap + (aq + (ar + (as + (at + (au + (av + (aw + (ax + (ay + (az + (aA + (aB + (aC + aD))))))))))))))
	A = k + 19
	aE = int32(uint32(A) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = aF - z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = B
	if B != 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = m.T0[aG].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = 24
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	m.T0[aJ].(func(*base.Module, int32))(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = D + E
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(A)
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = aL - E
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = F
	if F != 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = m.T0[aM].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = 24
	aP = *(*int32)(unsafe.Add(a, uint32(G)))
	m.T0[aP].(func(*base.Module, int32))(m, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = H + I
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(j)
	aR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	J = aR - I
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = J
	if J != 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = m.T0[aS].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = 24
	aV = *(*int32)(unsafe.Add(a, uint32(K)))
	m.T0[aV].(func(*base.Module, int32))(m, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
f:
	l = 0
r:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l+(b+1)))))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = L + N
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = aY - N
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = O
	if O != 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a0 = m.T0[aZ].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = 24
	a2 = *(*int32)(unsafe.Add(a, uint32(P)))
	m.T0[a2].(func(*base.Module, int32))(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
g:
	Q = l + 1
	if Q != 16 {
		l = Q
		goto r
	}
	if k != 0 {
		goto s
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 1
	goto q
s:
	n = 0
t:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(n+(b+17)))))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	S = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = R + S
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	T = a5 - S
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = T
	if T != 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a7 = m.T0[a6].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = 24
	a9 = *(*int32)(unsafe.Add(a, uint32(U)))
	m.T0[a9].(func(*base.Module, int32))(m, l0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
i:
	V = n + 1
	if uint32(V) < uint32(k) {
		n = V
		goto t
	}
	goto h
	goto h
}
func Fn22615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, K, aQ, L, aR, N, aS, z, O, P, Q, R, S, T, U, V int32
	var W, h, k, X, Y, Z, aa, ab, ac, i, j, l, n, o, p, A int32
	var B, ad, ae, q, af, aT, c, ag, aU, b, r, aV, C, aW, aX, ah int32
	var aY, aZ, f, s, d, t, a0, a1, u, a2, a3, D, a4, e, v, ai int32
	var a5, w, a6, aj, a7, a8, ak, a9, E, ba, bb, bc, bd, F, be, al int32
	var bf, bg, am, bh, bi, an, ao, ap, aq, ar, as, at, au, av, aw, G int32
	var H, ax, ay, az, aA, aB, aC, bj, aD, aE, bk, bl, aF, bm, g, aG int32
	var bn, I, aH, bo, x, aI, aJ, aK, bp, aL, bq, aM, aN, br, aO, bs int32
	var bt, bu, J, bv, aP, bw, bx, by int32
	y = 2
	K = l2 << (uint(y) % 32)
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(K+aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aR+K)))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = 3
	O = aS + l2<<(uint(z)%32)
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(O)))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	S = *(*int32)(unsafe.Add(a, uint32(R&z<<(uint(y)%32))+uint32(_consts[144])))
	T = 1
	U = *(*int32)(unsafe.Add(a, uint32((R+T)&z<<(uint(y)%32))+uint32(_consts[144])))
	V = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l3)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	X = *(*int32)(unsafe.Add(a, uint32(k)+52))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+48))
	Z = *(*int32)(unsafe.Add(a, uint32(k)+44))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+40))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ac = int32(uint32(ab) >> (uint(T) % 32))
	if ac != 0 {
		i = S
		j = U
		l = W
		n = Q
		o = P
		p = V
		A = L
		B = N
		ad = ac
		for {
			ae = 7
			q = 510
			af = int32(uint32(i)>>(uint(ae)%32)) & q
			aT = int32(*(*int16)(unsafe.Add(a, uint32(B))))
			c = 2
			ag = aT << (uint(c) % 32)
			aU = *(*int32)(unsafe.Add(a, uint32(Z+ag)))
			b = 1
			r = h + aU<<(uint(b)%32)
			aV = int32(*(*int16)(unsafe.Add(a, uint32(n+c))))
			C = aV << (uint(b) % 32)
			aW = int32(*(*int16)(unsafe.Add(a, uint32(af+(r+C)))))
			aX = int32(*(*int16)(unsafe.Add(a, uint32(A))))
			ah = aX << (uint(c) % 32)
			aY = *(*int32)(unsafe.Add(a, uint32(Y+ah)))
			aZ = *(*int32)(unsafe.Add(a, uint32(ag+X)))
			f = 16
			s = h + (aY+aZ)>>(uint(f)%32)<<(uint(b)%32)
			d = 8
			t = 254
			a0 = int32(*(*uint16)(unsafe.Add(a, uint32(s+C+int32(uint32(i)>>(uint(d)%32))&t))))
			a1 = *(*int32)(unsafe.Add(a, uint32(ah+aa)))
			u = h + a1<<(uint(b)%32)
			a2 = int32(*(*uint16)(unsafe.Add(a, uint32(u+C+af))))
			a3 = int32(*(*int16)(unsafe.Add(a, uint32(n))))
			D = a3 << (uint(b) % 32)
			a4 = int32(*(*uint16)(unsafe.Add(a, uint32(s+D+i&t))))
			e = 3
			v = 2016
			ai = i << (uint(b) % 32) & q
			a5 = int32(*(*uint16)(unsafe.Add(a, uint32(ai+(D+u)))))
			w = 63488
			a6 = int32(*(*int16)(unsafe.Add(a, uint32(r+D+ai))))
			aj = int32(uint32(a6) >> (uint(e) % 32))
			a7 = a4<<(uint(e)%32)&v | a5<<(uint(d)%32)&w | aj
			*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(a7)
			a8 = int32(uint32((a0<<(uint(e)%32)&v|a2<<(uint(d)%32)&w|int32(uint32(aW)>>(uint(e)%32)))<<(uint(f)%32)|aj) >> (uint(f) % 32))
			*(*uint16)(unsafe.Add(a, uint32(l+c))) = uint16(a8)
			ak = int32(uint32(j)>>(uint(ae)%32)) & q
			a9 = int32(*(*int16)(unsafe.Add(a, uint32(o+c))))
			E = a9 << (uint(b) % 32)
			ba = int32(*(*int16)(unsafe.Add(a, uint32(ak+(r+E)))))
			bb = int32(*(*uint16)(unsafe.Add(a, uint32(s+E+int32(uint32(j)>>(uint(d)%32))&t))))
			bc = int32(*(*uint16)(unsafe.Add(a, uint32(E+u+ak))))
			bd = int32(*(*int16)(unsafe.Add(a, uint32(o))))
			F = bd << (uint(b) % 32)
			be = int32(*(*uint16)(unsafe.Add(a, uint32(s+F+j&t))))
			al = j << (uint(b) % 32) & q
			bf = int32(*(*uint16)(unsafe.Add(a, uint32(al+(F+u)))))
			bg = int32(*(*int16)(unsafe.Add(a, uint32(r+F+al))))
			am = int32(uint32(bg) >> (uint(e) % 32))
			bh = be<<(uint(e)%32)&v | bf<<(uint(d)%32)&w | am
			*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(bh)
			bi = int32(uint32((bb<<(uint(e)%32)&v|bc<<(uint(d)%32)&w|int32(uint32(ba)>>(uint(e)%32)))<<(uint(f)%32)|am) >> (uint(f) % 32))
			*(*uint16)(unsafe.Add(a, uint32(p+c))) = uint16(bi)
			an = 4
			ao = o + an
			ap = l + d
			aq = n + an
			ar = p + d
			as = base.I32_rotl(j, f)
			at = base.I32_rotl(i, f)
			au = A + c
			av = B + c
			aw = ad - b
			if aw != 0 {
				i = at
				j = as
				l = ap
				n = aq
				o = ao
				p = ar
				A = au
				B = av
				ad = aw
				continue
			}
			break
			break
		}
		G = at
		H = as
		ax = ap
		ay = aq
		az = ao
		aA = ar
		aB = au
		aC = av
	} else {
		G = S
		H = U
		ax = W
		ay = Q
		az = P
		aA = V
		aB = L
		aC = N
	}
	if ab&1 != 0 {
		bj = int32(*(*int16)(unsafe.Add(a, uint32(aB))))
		aD = 2
		aE = bj << (uint(aD) % 32)
		bk = *(*int32)(unsafe.Add(a, uint32(Y+aE)))
		bl = int32(*(*int16)(unsafe.Add(a, uint32(aC))))
		aF = bl << (uint(aD) % 32)
		bm = *(*int32)(unsafe.Add(a, uint32(X+aF)))
		g = 1
		aG = h + (bk+bm)>>16<<(uint(g)%32)
		bn = int32(*(*int16)(unsafe.Add(a, uint32(ay))))
		I = bn << (uint(g) % 32)
		aH = 254
		bo = int32(*(*uint16)(unsafe.Add(a, uint32(aG+I+G&aH))))
		x = 3
		aI = 2016
		aJ = 510
		aK = G << (uint(g) % 32) & aJ
		bp = *(*int32)(unsafe.Add(a, uint32(aE+aa)))
		aL = h + bp<<(uint(g)%32)
		bq = int32(*(*uint16)(unsafe.Add(a, uint32(aK+(aL+I)))))
		aM = 8
		aN = 63488
		br = *(*int32)(unsafe.Add(a, uint32(aF+Z)))
		aO = h + br<<(uint(g)%32)
		bs = int32(*(*int16)(unsafe.Add(a, uint32(aO+I+aK))))
		bt = bo<<(uint(x)%32)&aI | bq<<(uint(aM)%32)&aN | int32(uint32(bs)>>(uint(x)%32))
		*(*uint16)(unsafe.Add(a, uint32(ax))) = uint16(bt)
		bu = int32(*(*int16)(unsafe.Add(a, uint32(az))))
		J = bu << (uint(g) % 32)
		bv = int32(*(*uint16)(unsafe.Add(a, uint32(aG+J+H&aH))))
		aP = H << (uint(g) % 32) & aJ
		bw = int32(*(*uint16)(unsafe.Add(a, uint32(aP+(aL+J)))))
		bx = int32(*(*int16)(unsafe.Add(a, uint32(J+aO+aP))))
		by = bv<<(uint(x)%32)&aI | bw<<(uint(aM)%32)&aN | int32(uint32(bx)>>(uint(x)%32))
		*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(by)
	} else {
	}
	return
}
func Fn22867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, aH, k, aI, T, aJ, aK, r, d, l, s, f, U, V, W, t int32
	var X, u, v, w, Y, x, y, Z, aa, ab, ac, z, ad, g, A, B int32
	var aL, ae, e, C, n, D, h, af, ag, ah, E, ai, F, G, H, aj int32
	var I, J, aM, aN, K, o, ak, p, L, al, am, an, ao, aO, c, aP int32
	var N, ap, aq, ar, as, O, aQ, aR, at, aS, aT, au, P, av, i, q int32
	var aU, aV, aw, aW, aX, aY, ax, aZ, ay, a0, a1, a2, a3, az, Q, R int32
	var S, aA, a4, a5, a6, a7, aB, a8, a9, aC, ba, aD, bb, bc, bd, be int32
	var bf, b int32
	var aE, bg, aF, aG int64
	j = 0
	aH = m.G0
	k = aH - 16
	m.G0 = k
	aI = *(*int32)(unsafe.Add(a, uint32(l3)))
	if j < aI {
		b = j
		goto a
	}
	T = l0 + 100
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(l0)+104)))
	aK = int32(*(*int8)(unsafe.Add(a, uint32(l0)+105)))
	r = j
	d = 5
	l = 24
	s = 23883476
	f = j
i:
	U = 0
	V = base.B2i32(31 < d) << 2
	W = *(*int32)(unsafe.Add(a, uint32(V+(r<<5+23883472))))
	if W != -1 {
		goto j
	}
	x = U
k:
	if x <= f {
		g = l
		A = f
		goto e
	}
	if d < 32 {
		goto l
	}
	y = d & 31
	Z = base.B2i32(y != 5) | base.B2i32(base.I32_extend8_s(aJ) < base.I32_extend8_s(aK))
	if Z != 0 {
		goto m
	}
	aa = l
n:
	if Z != 0 {
		goto o
	}
	ab = 5
p:
	ac = ab
	z = aa
q:
	if ac == z {
		goto r
	}
	ad = f
s:
	g = z
	A = ad
e:
	B = r + 1
	aL = *(*int32)(unsafe.Add(a, uint32(B<<5)+uint32(_consts[145])))
	if int64(1)<<(uint(base.I64_extend_i32_u(B))%64)&16909312 == 0 {
		r = B
		d = aL
		l = g
		s = s + 32
		f = A
		goto i
	}
	if g == 24 {
		goto t
	}
	an = g
u:
	ao = 0
	aO = m.G0
	c = aO - 16
	m.G0 = c
	aP = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ao < aP {
		i = ao
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	N = int32(*(*int8)(unsafe.Add(a, uint32(l0)+107)))
	ap = int32(*(*int8)(unsafe.Add(a, uint32(l0)+118)))
	if ap != 0 {
		goto v
	}
w:
	if N <= 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = as
	O = 0
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	aR = Fn25721(m, as, O-int32(uint32(aQ)>>3)&15, c+12)
	a = m.M
	if aR == O {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	i = O
c:
	m.G0 = c + 16
	q = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if q < aU {
		b = q
		goto a
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	aw = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+160))
	aE = m.T0[aX].(func(*base.Module, int32, int32, int32, int32, int32) int64)(m, l0, l1, aw, aw, l3)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	ax = l1 + 1
	*(*int32)(unsafe.Add(a, uint32(k+12))) = ax
	if 0^base.B2i32(ax < l1) != 0 {
		goto x
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ay = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+160))
	bg = m.T0[a1].(func(*base.Module, int32, int32, int32, int32, int32) int64)(m, l0, aZ, ay, ay, l3)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < a3 {
		b = q
		goto a
	}
	aF = 32
	aG = base.I64_rem_s((aE<<(uint(aF)%64)+4294967296)>>(uint(aF)%64)+1, int64(7))
	switch an - 3 {
	case 0:
		goto y
	default:
		b = l1
	case 2:
		goto z
	}
a:
	m.G0 = k + 16
	return b
j:
	t = U
	X = W
	u = V + s
A:
	v = int32(*(*int8)(unsafe.Add(a, uint32(X+T))))
	if v == 0 {
		g = l
		A = f
		goto e
	}
	if v < t {
		goto B
	}
	w = v
C:
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	if Y != -1 {
		t = w
		X = Y
		u = u + 4
		goto A
	}
	x = w
	goto k
B:
	w = t
	goto C
l:
	ac = d
	z = d
	goto q
m:
	aa = y
	goto n
o:
	ab = y
	goto p
r:
	ad = x
	goto s
t:
	ae = 0
	e = 3
	C = ae
	n = 24
	D = 23883860
	h = ae
D:
	af = 0
	ag = base.B2i32(31 < e) << 2
	ah = *(*int32)(unsafe.Add(a, uint32(ag+(C<<5+23883472))+384))
	if ah != -1 {
		goto E
	}
	I = af
F:
	if I <= h {
		p = n
		L = h
		goto f
	}
	if e < 32 {
		goto G
	}
	J = e & 31
	if J == 5 {
		goto H
	}
I:
	K = J
	o = J
g:
	if K == o {
		goto J
	}
	ak = h
K:
	p = o
	L = ak
f:
	al = C + 1
	am = *(*int32)(unsafe.Add(a, uint32(al<<5)+uint32(_consts[146])))
	if am != -1 {
		e = am
		C = al
		n = p
		D = D + 32
		h = L
		goto D
	}
	an = p
	goto u
E:
	E = af
	ai = ah
	F = ag + D
L:
	G = int32(*(*int8)(unsafe.Add(a, uint32(ai+T))))
	if G == 0 {
		p = n
		L = h
		goto f
	}
	if G < E {
		goto M
	}
	H = G
N:
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	if aj != -1 {
		E = H
		ai = aj
		F = F + 4
		goto L
	}
	I = H
	goto F
M:
	H = E
	goto N
G:
	K = e
	o = e
	goto g
H:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(l0)+104)))
	aN = int32(*(*int8)(unsafe.Add(a, uint32(l0)+105)))
	if aN <= aM {
		K = 5
		o = n
		goto g
	}
	goto I
J:
	ak = I
	goto K
d:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = 7
	P = base.I32_rem_s(aT, au)
	if P < 0 {
		goto O
	}
	av = P
P:
	i = av
	goto c
Q:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = at
	aS = Fn25721(m, at, -1, c+12)
	a = m.M
	if aS == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	i = 0
	goto c
v:
	aq = 0
	if aq < N {
		goto R
	}
	ar = aq
S:
	if ar < ap {
		goto Q
	}
	goto w
R:
	ar = N
	goto S
O:
	av = P + au
	goto P
b:
	return 0
x:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	b = q
	goto a
z:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+140))
	aC = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, l0, l3)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	aD = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aD < bb {
		b = aD
		goto a
	}
	if aC != 0 {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+80))
	be = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, l0, 3)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	if l2 < be {
		goto h
	}
	b = l1 + 1
	goto a
y:
	if aG < 0 {
		goto T
	}
	az = 1
U:
	Q = (base.I32_wrap_i64(aG)+az)&255 - int32(uint32(aV)>>3)&15
	if Q < 0 {
		goto V
	}
	R = Q
W:
	S = 7 - R
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+143)))
	if l2 == 1 {
		goto X
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+80))
	a6 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, l0, 3)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	if l2 < a6 {
		goto Y
	}
	if aA <= S {
		goto Z
	}
	aB = 1
aa:
	b = l1 + base.B2i32(base.I32_wrap_i64(bg) <= base.I32_wrap_i64(aE)+(l2*7+i)+S+aB-7)
	goto a
T:
	az = 8
	goto U
V:
	R = Q + 7
	goto W
X:
	b = l1 - base.B2i32(i < R)&base.B2i32(aA <= S)
	goto a
Y:
	b = l1
	goto a
Z:
	aB = -6
	goto aa
h:
	if l2 == 1 {
		b = l1 - base.B2i32(aC != 0)
		goto a
	}
	b = l1
	goto a
}
func Fn24079(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	a := m.M
	var e, T, b, U, r, V, W, X, s, Y, Z, aa, t, ab, ac, ad int32
	var ae, af, u, ag, ah, ai, aj, v, ak, al, am, an, ao, ap, j, aq int32
	var f, i, w, x, c, y, ar, z, k, as, at, A, B, au, av, aw int32
	var C, ax, D, g, ay, h, az, E, l, aA, aB, F, G, H, aC, aD int32
	var I, aE, J, aF, K, n, aG, o, L, N, aH, O, aI, aJ, P, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, Q, a3, a4, a5, a6, d int32
	var a7, a8, R, S float64
	var a9, ba, bb, bc, bd, p, be, bf, bg, bh, bi, q int64
	_, _ = a3, a5
	e = 0
	T = m.G0
	b = T - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	U = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if U == 2 {
		goto d
	}
	r = l0 + 148
	V = Fn26496(m, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto d
	}
	Fn24077(m, l0, b+140)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = s
	Fn26497(m, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	t = s
i:
	if 0 < t {
		d = e
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if ab == 0 {
		goto e
	}
	if l2 == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	a7 = *(*float64)(unsafe.Add(a, uint32(ac)+8))
	if base.F64_ne(l1, a7) != 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	Fn24917(m, l3, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	d = 1
b:
	m.G0 = b + 144
	return d
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if 0 < Z {
		d = e
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+140))
	t = aa
	goto i
a:
	return 0
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if j == 0 {
		d = e
		goto b
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l0)+70)))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l0)+68)))
	w = int32(*(*int16)(unsafe.Add(a, uint32(l0)+128)))
	x = aq + (f + i)
j:
	c = base.I32_extend16_s(x - 1)
	if c < w {
		d = e
		goto b
	}
	y = base.B2i32(i <= c)
	if y == 0 {
		goto k
	}
	k = base.I32_extend16_s(c - i)
	if k < f {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	A = at + base.I32_extend16_s(k-f)<<3
	bc = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
	bd = int64(*(*uint32)(unsafe.Add(a, uint32(A+4))))
	p = bc<<32 | bd
g:
	R = base.F64_mul(base.F64_convert_i64_s(p), float64(1000))
	B = 0
	if base.B2i32(base.F64_gt(l1, R) == B)&(base.B2i32(l2 == B)|base.F64_ne(l1, R)) != 0 {
		x = c
		goto j
	}
	if c == w {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	C = aw + c
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	D = 2
	g = *(*int32)(unsafe.Add(a, uint32(j+ax<<(uint(D)%32))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(C-1))))
	h = *(*int32)(unsafe.Add(a, uint32(j+ay<<(uint(D)%32))))
	if y == 0 {
		goto n
	}
	l = base.I32_extend16_s(c - i)
	if l < f {
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	F = aB + base.I32_extend16_s(l-f)<<3
	bh = int64(*(*uint32)(unsafe.Add(a, uint32(F))))
	bi = int64(*(*uint32)(unsafe.Add(a, uint32(F+4))))
	q = bh<<32 | bi
h:
	G = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(G)
	H = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	Fn24878(m, h, b+76)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn24878(m, g, b+12)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	S = base.F64_mul(base.F64_convert_i64_s(q), float64(1000))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(b)+80)))
	if I&1 != 0 {
		goto p
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if J&1 != 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	K = base.I32_extend16_s(I)
	if K < 0 {
		goto q
	}
	n = K >> 5
r:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o = base.I32_extend16_s(J)
	if o < 0 {
		goto s
	}
	L = o >> 5
t:
	if n != L {
		goto c
	}
	N = b + 76
	aH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if o&2 != 0 {
		goto u
	}
	O = aH
v:
	aI = *(*int32)(unsafe.Add(a, uint32(N)+16))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(N)+4)))
	if aJ&2 != 0 {
		goto w
	}
	P = aI
x:
	aK = Fn27942(m, P, O, n<<1)
	a = m.M
	if base.B2i32(aK == 0) == 0 {
		goto c
	}
y:
	aL = *(*int32)(unsafe.Add(a, uint32(h)+68))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if aL != aM {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)+72))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if aN != aO {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+60))
	aR = m.T0[aQ].(func(*base.Module, int32, float64, int32, int32) int32)(m, l0, S, 0, l3)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Q = aR
z:
	a3 = Fn26647(m, b+12)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = Fn26647(m, b+76)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	d = Q
	goto b
f:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	a8 = *(*float64)(unsafe.Add(a, uint32(af)+8))
	if base.F64_gt(l1, a8) == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+36))
	ai = m.T0[ah].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto A
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	Fn24917(m, l3, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	d = 1
	goto b
A:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+60))
	am = m.T0[al].(func(*base.Module, int32, float64, int32, int32) int32)(m, v, l1, l2, l3)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	d = am
	goto b
k:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	z = ar + c<<3
	a9 = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(z+4))))
	p = a9<<32 | ba
	goto g
l:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bb = int64(*(*int32)(unsafe.Add(a, uint32(as+k<<2))))
	p = bb
	goto g
m:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	Fn24917(m, l3, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = 1
	goto b
n:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	E = az + c<<3
	be = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	bf = int64(*(*uint32)(unsafe.Add(a, uint32(E+4))))
	q = be<<32 | bf
	goto h
o:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bg = int64(*(*int32)(unsafe.Add(a, uint32(aA+l<<2))))
	q = bg
	goto h
c:
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = S
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	aV = m.T0[aU].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn24920(m, l3, aV)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	a0 = m.T0[aZ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn24921(m, l3, a0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Q = 1
	goto z
p:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if aE&1 != 0 {
		goto y
	}
	goto c
q:
	n = aF
	goto r
s:
	L = aG
	goto t
u:
	O = b + 18
	goto v
w:
	P = b + 82
	goto x
}
func Fn24199(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var X, g, o, p, Y, w, c, i, x, y, q, Z, j, z, e, r int32
	var aa, A, s, B, C, ab, ac, ad, ae, D, t, E, af, F, ag, ah int32
	var k, ai, l, G, aj, b, H, ak, al, I, f, am, an, ao, ap, J int32
	var aq, ar, as, K, at, au, h, n, u, L, av, aw, v, N, O, P int32
	var ax, ay, az, Q, aA, aB, R, aC int32
	var aD, S, T, U, V, aE, W, d int64
	X = m.G0
	g = X - 16
	m.G0 = g
	o = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o < p {
		goto g
	}
	if 40 <= p {
		goto h
	}
	F = p
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = F + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	k = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, l0, g+12, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	l = k & 255
	if uint32(l) <= 191 {
		goto j
	}
	if l == 192 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = k
	N = l
	O = aw
l:
	if N == 193 {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)+12))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = az - Q
	Fn24175(m, l0, O, ay, v, Q, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aB <= 0 {
		goto n
	}
	W = 1
o:
	d = W
a:
	m.G0 = g + 16
	return d
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = o + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aD = *(*int64)(unsafe.Add(a, uint32(Y+o<<3)))
	d = aD
	goto a
h:
	w = 1
	c = l0 + 16
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	x = i + w
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x <= y {
		t = w
		goto d
	}
	q = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q < Z {
		t = q
		goto d
	}
	j = y
p:
	if j < 1000 {
		goto q
	}
	z = 1
r:
	e = j << (uint(z) % 32)
	if e < x {
		j = e
		goto p
	}
	if j <= 0 {
		goto e
	}
	r = Fn25405(m, e<<3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if r == 0 {
		goto e
	}
	if i <= 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i < A {
		goto s
	}
	s = A
t:
	if s < e {
		goto u
	}
	B = e
v:
	C = B << 3
	if C == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	base.MemoryCopy(m, r, ab, C)
f:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ac != 0 {
		goto w
	}
x:
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	E = D
y:
	if E == 0 {
		goto z
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	F = af
	goto i
d:
	E = t
	goto y
q:
	z = 2
	goto r
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	t = q
	goto d
b:
	return 0
s:
	s = i
	goto t
u:
	B = s
	goto v
w:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn25407(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto x
z:
	d = 4311744768
	goto a
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = G + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = base.I64_extend_i32_u(l<<8) | (base.I64_extend_i32_u(k<<16&-16777216) | base.I64_extend_i32_u(k&-65536)<<32)
	*(*int64)(unsafe.Add(a, uint32(aj+G<<3))) = S
	d = S
	goto a
k:
	b = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if b < 0 {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(al)+16))
	f = *(*int32)(unsafe.Add(a, uint32(I)))
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(b) <= 55295 {
		goto B
	}
	if uint32(b) <= 65535 {
		goto C
	}
	if 1114111 < uint32(b) {
		h = 128
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if ar <= b {
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(K+int32(uint32(b)>>10)&4194302)+uint32(_consts[147]))))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(K+int32(uint32(b)>>4)&126+at<<1))))
	h = b&31 + au<<2
c:
	n = *(*int32)(unsafe.Add(a, uint32(am+h<<2)))
	u = n & 255
	if 191 < uint32(u) {
		v = n
		N = u
		O = I
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = L + 1
	av = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	U = base.I64_extend_i32_u(u<<8) | (base.I64_extend_i32_u(n<<16&-16777216) | base.I64_extend_i32_u(n&-65536)<<32)
	*(*int64)(unsafe.Add(a, uint32(av+L<<3))) = U
	d = U
	goto a
A:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = H + 1
	T = 4311744768
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(ak+H<<3))) = T
	d = T
	goto a
B:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an+int32(uint32(b)>>4)&268435454))))
	h = b&31 + ao<<2
	goto c
C:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(b) < 56320 {
		goto E
	}
	J = 0
F:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap+J+int32(uint32(b)>>4)&268435454))))
	h = b&31 + aq<<2
	goto c
E:
	J = 640
	goto F
D:
	as = *(*int32)(unsafe.Add(a, uint32(f)+36))
	h = as
	goto c
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = P + 1
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	V = base.I64_extend_i32_u(v-193)<<32 | 83887360
	*(*int64)(unsafe.Add(a, uint32(ax+P<<3))) = V
	d = V
	goto a
n:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = R + 1
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aE = *(*int64)(unsafe.Add(a, uint32(aC+R<<3)))
	W = aE
	goto o
}
func Fn24339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, h, aX, al, I, J, am, K, L, d, i, j, s, an, b, aY int32
	var N, l, aZ, a0, a1, a2, O, t, P, y, ao, n, a3, Q, ap, a4 int32
	var R, u, a5, a6, S, a7, T, U, a8, a9, V, W, ba, X, aq, e int32
	var ar, as, at, o, Y, bb, bc, au, k, Z, bd, aa, av, be, bf, p int32
	var ab, aw, ac, ad, z, bg, f, ax, bh, ay, az, r, bi, ae, af, bj int32
	var ag, aA, g, aB, aC, aD, q, A, bk, bl, bm, bn, aE, aF, bo, aG int32
	var aH, bp, B, bq, br, C, bs, D, E, v, w, F, bt, ah, aI, bu int32
	var aJ, bv, aK, G, aL, aM, aN, aO, aP, x, bw, ai, aj, ak, aQ, aR int32
	var bx, aS, by, aT, H, aU, aV, bz, bA, c int32
	_, _, _, _ = a1, a5, bb, be
	aW = m.G0
	h = aW - 16
	m.G0 = h
	aX = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aX {
		goto o
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if al&1 != 0 {
		goto p
	}
	I = al & 30
q:
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	am = *(*int32)(unsafe.Add(a, uint32(J)+8))
	K = int32(*(*int16)(unsafe.Add(a, uint32(J)+4)))
	if K < 0 {
		goto r
	}
	L = K >> 5
s:
	if l1 < L {
		goto t
	}
	f = l1
	ax = I
u:
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ay = base.I32_extend16_s(ax)
	if ay < 0 {
		goto v
	}
	az = ay >> 5
w:
	if az <= 0 {
		goto x
	}
	r = 0
y:
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ae = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if ae < 0 {
		goto z
	}
	af = ae >> 5
A:
	if uint32(af) <= uint32(r) {
		q = 65535
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if ae&2 != 0 {
		goto B
	}
	ag = bj
C:
	aA = ag + r<<1
	g = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	if g&63488 != 55296 {
		q = g
		goto b
	}
	if g&1024 == 0 {
		goto D
	}
	if r <= 0 {
		q = g
		goto b
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aA-2))))
	if aD&64512 != 55296 {
		q = g
		goto b
	}
	q = g + aD<<10 - 56613888
b:
	A = q
E:
	if A&-2048 == 55296 {
		goto F
	}
	if uint32(A-65533) <= 2 {
		goto G
	}
	if uint32(A) < 65536 {
		goto H
	}
	aE = 2
I:
	aF = aE + r
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aG = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if aG < 0 {
		goto J
	}
	aH = aG >> 5
K:
	if aF < aH {
		r = aF
		goto y
	}
	c = f
a:
	m.G0 = h + 16
	return c
o:
	c = l1
	goto a
p:
	I = 2
	goto q
d:
	bs = m.G0
	D = bs - 16
	m.G0 = D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if E != 0 {
		goto L
	}
M:
	m.G0 = D + 16
	c = C
	goto a
i:
	bq = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bq {
		c = B
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 8842214
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	br = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if br == 0 {
		c = B
		goto a
	}
	C = B
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 8756288
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bp == 0 {
		c = j
		goto a
	}
	C = j
	goto d
r:
	L = am
	goto s
t:
	d = l1
	i = J
	j = L
	s = K
	an = am
O:
	b = d + 1
	if uint32(j) <= uint32(d) {
		k = 65535
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if s&2 != 0 {
		goto P
	}
	N = aY
Q:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(N+d<<1))))
	if 93 < uint32((l-33)&65535) {
		k = l
		goto g
	}
	if 48 <= uint32(l) {
		goto R
	}
S:
	if l != 39 {
		z = d
		goto h
	}
	if base.B2i32(j <= b)|base.B2i32(uint32(j) <= uint32(b)) != 0 {
		goto j
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(N+b<<1))))
	if aZ != 39 {
		goto j
	}
	a0 = 39
	*(*uint16)(unsafe.Add(a, uint32(h)+10)) = uint16(a0)
	a1 = Fn26628(m, l2, h+10, 0, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto e
	}
	p = d + 2
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ac = int32(*(*int16)(unsafe.Add(a, uint32(ab)+4)))
	if ac < 0 {
		goto T
	}
	ad = ac >> 5
U:
	if p < ad {
		d = p
		i = ab
		j = ad
		s = ac
		an = aw
		goto O
	}
	z = p
h:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	f = z
	ax = bg
	goto u
g:
	Z = 0
	if k < Z {
		aa = Z
		goto k
	}
	if uint32(k) <= 255 {
		goto V
	}
	if 27 < uint32(k-8206) {
		aa = Z
		goto k
	}
	aa = base.B2i32(uint32(k-8232) < 4294967272)
k:
	av = aa
W:
	if av != 0 {
		z = d
		goto h
	}
	*(*uint16)(unsafe.Add(a, uint32(h)+14)) = uint16(k)
	be = Fn26628(m, l2, h+14, 0, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto e
	}
	p = b
	goto f
P:
	N = i + 6
	goto Q
X:
	if b == j {
		goto Y
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	V = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if V < 0 {
		goto Z
	}
	W = V >> 5
aa:
	if uint32(W) <= uint32(b) {
		o = 65535
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if V&2 != 0 {
		goto ab
	}
	X = ba
ac:
	aq = X + b<<1
	e = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if e&63488 != 55296 {
		o = e
		goto c
	}
	if e&1024 == 0 {
		goto ad
	}
	if b <= 0 {
		o = e
		goto c
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(aq-2))))
	if at&64512 != 55296 {
		o = e
		goto c
	}
	o = e + at<<10 - 56613888
c:
	Y = o
ae:
	bb = Fn26658(m, l2, Y)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto e
	}
	if uint32(Y) < 65536 {
		goto af
	}
	au = 2
ag:
	p = au + b
	goto f
R:
	switch l - 58 {
	case 0, 1, 2, 3, 4, 5, 6, 33, 35, 36, 37, 38:
		z = d
		goto h
	default:
	case 34:
		goto X
	}
	if uint32(l) < 123 {
		k = l
		goto g
	}
	goto S
j:
	if s < 0 {
		goto ah
	}
	O = s >> 5
ai:
	if b == O {
		B = b
		goto i
	}
	t = b
	P = i
	y = O
	ao = s
aj:
	n = t + 1
	if uint32(y) <= uint32(t) {
		R = 65535
		u = n
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if ao&2 != 0 {
		goto ak
	}
	Q = a3
al:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(Q+t<<1))))
	if ap != 39 {
		R = ap
		u = n
		goto l
	}
	if base.B2i32(y <= n)|base.B2i32(uint32(y) <= uint32(n)) != 0 {
		p = n
		goto f
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(Q+n<<1))))
	if a4 != 39 {
		p = n
		goto f
	}
	R = 39
	u = t + 2
l:
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(R)
	a5 = Fn26628(m, l2, h+12, 0, 1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	T = int32(*(*int16)(unsafe.Add(a, uint32(S)+4)))
	if T < 0 {
		goto am
	}
	U = T >> 5
an:
	if U != u {
		t = u
		P = S
		y = U
		ao = T
		goto aj
	}
	B = u
	goto i
e:
	return 0
ah:
	O = an
	goto ai
ak:
	Q = P + 6
	goto al
am:
	U = a7
	goto an
Y:
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if a8 <= 0 {
		goto N
	}
	c = j
	goto a
Z:
	W = a9
	goto aa
ab:
	X = i + 6
	goto ac
ad:
	ar = d + 2
	if ar == W {
		o = e
		goto c
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(X+ar<<1))))
	if as&64512 != 56320 {
		o = e
		goto c
	}
	Y = e<<10 + as - 56613888
	goto ae
af:
	au = 1
	goto ag
V:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[148]))))
	av = int32(uint32(bd)>>2) & 1
	goto W
T:
	ad = aw
	goto U
v:
	az = bh
	goto w
x:
	c = f
	goto a
z:
	af = bi
	goto A
B:
	ag = l2 + 6
	goto C
D:
	aB = r + 1
	if aB == af {
		q = g
		goto b
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(ag+aB<<1))))
	if aC&64512 != 56320 {
		q = g
		goto b
	}
	A = g<<10 + aC - 56613888
	goto E
F:
	bk = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bk {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 8791078
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bl != 0 {
		C = f
		goto d
	}
	c = f
	goto a
ao:
	c = f
	goto a
G:
	bm = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bm {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 9099573
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bn != 0 {
		C = f
		goto d
	}
	c = f
	goto a
ap:
	c = f
	goto a
H:
	aE = 1
	goto I
J:
	aH = bo
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v < 16 {
		G = 0
		goto m
	}
	F = v - 15
	bt = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ah = int32(*(*int16)(unsafe.Add(a, uint32(w)+4)))
	if ah < 0 {
		goto aq
	}
	aI = ah >> 5
ar:
	if uint32(aI) <= uint32(F) {
		G = F
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if ah&2 != 0 {
		goto as
	}
	aJ = bu
at:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1+aJ))))
	if bv&64512 == 56320 {
		goto au
	}
	aK = F
av:
	G = aK
m:
	aL = v - G
	aM = 8
	aN = E + aM
	Fn26668(m, w, G, aL, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aP = 0
	*(*uint16)(unsafe.Add(a, uint32(aO+aL<<1+aM))) = uint16(aP)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ai = int32(*(*int16)(unsafe.Add(a, uint32(x)+4)))
	if ai < aP {
		goto aw
	}
	aj = ai >> 5
ax:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aQ = aj - ak
	if aQ < 16 {
		H = aQ
		goto n
	}
	aR = ak + 14
	if uint32(aj) <= uint32(aR) {
		H = 15
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if ai&2 != 0 {
		goto ay
	}
	aS = bx
az:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1+aS))))
	if by&64512 == 55296 {
		goto aA
	}
	aT = 15
aB:
	H = aT
n:
	aU = 40
	aV = aO + aU
	Fn26668(m, x, ak, H, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aV
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bA = 0
	*(*uint16)(unsafe.Add(a, uint32(bz+H<<1+aU))) = uint16(bA)
	goto M
aq:
	aI = bt
	goto ar
as:
	aJ = w + 6
	goto at
au:
	aK = v - 14
	goto av
aw:
	aj = bw
	goto ax
ay:
	aS = x + 6
	goto az
aA:
	aT = 14
	goto aB
}
func Fn24759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var B, b3, d, b4, b, i, j, h, I, ak, b5, b6, b7, S, b8, J int32
	var al, aL, b9, K, ca, aM, aN, cb, am, an, cc, ao, aO, z, aP, aQ int32
	var aR, G, L, ap, cd, aq, aS, N, T, H, aT, x, ar, ce, as, aU int32
	var at, aV, au, C, y, cf, U, aW, cg, av, V, aX, aY, aw, aZ, a0 int32
	var a1, W, X, ch, a2, a3, ax, ay, Y, a4, ci, az, Z, aa, aA, cj int32
	var a5, a6, a7, aB, a8, ck, a9, ba, k, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, cu, bb, l, cv, D, cw, A, cx, bc, bd, ab, be, bf, cy int32
	var bg, bh, n, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, bi, o, cJ int32
	var ac, bj, bk, bl, bm, cK, ad, ae, aC, O, cL, bn, bo, bp, aD, bq int32
	var cM, br, bs, p, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, bt, q int32
	var cX, af, cY, E, cZ, bu, aE, P, bv, bw, c0, bx, by, r, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, da, bz, s, db, ag, bA, dc, bB, bC int32
	var bD, aF, Q, dd, bE, bF, bG, aG, bH, de, bI, bJ, t, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, bK, u, dp, ah, dq, F, dr, bL, aH int32
	var R, bM, bN, ds, bO, bP, v, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var dC, bQ, w, dD, ai, bR, dE, bS, bT, bU, c, e, f, g, bV, aI int32
	var aJ, aK, bW, bX, dF, bY, bZ, b0, b1, aj, b2 int32
	B = 0
	b3 = m.G0
	d = b3 - 16
	m.G0 = d
	b4 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if b4 <= B {
		goto z
	}
	b = l2
	i = B
	j = B
	h = B
	I = B
A:
	ak = 0
	if I < ak {
		S = ak
		goto m
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if b5 <= I {
		S = ak
		goto m
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+I<<2)))
	S = b7
m:
	b8 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	switch b8 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
	case 4:
		goto E
	}
n:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(l7))) = aj
	*(*int32)(unsafe.Add(a, uint32(l6))) = aj
	*(*int32)(unsafe.Add(a, uint32(l5))) = aj
	b2 = aj
F:
	m.G0 = d + 16
	return b2
o:
	*(*int32)(unsafe.Add(a, uint32(l5))) = b1
	*(*int32)(unsafe.Add(a, uint32(l6))) = b0
	*(*int32)(unsafe.Add(a, uint32(l7))) = bZ
	b2 = bY - l2
	goto F
z:
	bY = l2
	bZ = B
	b0 = B
	b1 = B
	goto o
G:
	bY = bW
	bZ = aI
	b0 = aJ
	b1 = aK
	goto o
p:
	bW = bV + b
	bX = I + 1
	dF = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if bX < dF {
		b = bW
		i = aI
		j = aJ
		h = aK
		I = bX
		goto A
	}
	goto G
a:
	if c == 0 {
		goto n
	}
	bV = c
	aI = e
	aJ = f
	aK = g
	goto p
E:
	aF = 0
	Q = -1
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bE = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if bE < aF {
		goto H
	}
	bF = bE >> 5
I:
	if bF <= b {
		c = aF
		e = Q
		f = j
		g = h
		goto a
	}
	bG = d + 12
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(bG))) = aG
	bH = -1
	de = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bI = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if bI < aG {
		goto J
	}
	bJ = bI >> 5
K:
	if bJ <= b {
		ah = bH
		goto q
	}
	t = Fn26664(m, l1, b)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(l0)+572))
	if t == df {
		u = aG
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	if dg == t {
		goto L
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	if dh == t {
		goto M
	}
	di = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	if di == t {
		goto N
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	if dj == t {
		goto O
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if dk == t {
		goto P
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if dl == t {
		goto Q
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	if dm == t {
		goto R
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	if dn == t {
		goto S
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	if do == t {
		goto T
	}
	bK = Fn26053(m, t)
	a = m.M
	if 9 < uint32(bK) {
		ah = bH
		goto q
	}
	u = bK
b:
	dp = Fn26667(m, l1, b, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG))) = dp - b
	ah = u
q:
	if ah < 0 {
		c = aF
		e = Q
		f = j
		g = h
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = dq + b
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bL = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if bL < 0 {
		goto U
	}
	aH = bL >> 5
V:
	if F < aH {
		goto W
	}
	bS = Q
	bT = F
X:
	if F < aH {
		goto Y
	}
	bU = 0
Z:
	c = bU
	e = bS
	f = j
	g = h
	goto a
D:
	aC = 0
	O = -1
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bn = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if bn < aC {
		goto aa
	}
	bo = bn >> 5
ab:
	if bo <= b {
		c = aC
		e = i
		f = O
		g = h
		goto a
	}
	bp = d + 8
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(bp))) = aD
	bq = -1
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	br = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if br < aD {
		goto ac
	}
	bs = br >> 5
ad:
	if bs <= b {
		af = bq
		goto r
	}
	p = Fn26664(m, l1, b)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+572))
	if p == cN {
		q = aD
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	if cO == p {
		goto ae
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	if cP == p {
		goto af
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	if cQ == p {
		goto ag
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	if cR == p {
		goto ah
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if cS == p {
		goto ai
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if cT == p {
		goto aj
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	if cU == p {
		goto ak
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	if cV == p {
		goto al
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	if cW == p {
		goto am
	}
	bt = Fn26053(m, p)
	a = m.M
	if 9 < uint32(bt) {
		af = bq
		goto r
	}
	q = bt
c:
	cX = Fn26667(m, l1, b, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp))) = cX - b
	af = q
r:
	if af < 0 {
		c = aC
		e = i
		f = O
		g = h
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = cY + b
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if bu < 0 {
		goto an
	}
	aE = bu >> 5
ao:
	if E < aE {
		goto ap
	}
	bB = O
	bC = E
aq:
	if E < aE {
		goto ar
	}
	bD = 0
as:
	c = bD
	e = i
	f = bB
	g = h
	goto a
C:
	aa = 0
	aA = -1
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if a5 < aa {
		goto at
	}
	a6 = a5 >> 5
au:
	if a6 <= b {
		c = aa
		e = i
		f = j
		g = aA
		goto a
	}
	a7 = d + 4
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(a7))) = aB
	a8 = -1
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a9 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if a9 < aB {
		goto av
	}
	ba = a9 >> 5
aw:
	if ba <= b {
		D = a8
		goto s
	}
	k = Fn26664(m, l1, b)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+572))
	if k == cl {
		l = aB
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	if cm == k {
		goto ax
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	if cn == k {
		goto ay
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	if co == k {
		goto az
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	if cp == k {
		goto aA
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if cq == k {
		goto aB
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if cr == k {
		goto aC
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	if cs == k {
		goto aD
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	if ct == k {
		goto aE
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	if cu == k {
		goto aF
	}
	bb = Fn26053(m, k)
	a = m.M
	if 9 < uint32(bb) {
		D = a8
		goto s
	}
	l = bb
d:
	cv = Fn26667(m, l1, b, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7))) = cv - b
	D = l
s:
	if D < 0 {
		c = aa
		e = i
		f = j
		g = aA
		goto a
	}
	if uint32(D) <= 23 {
		goto aG
	}
	bk = b
	bl = 0
	bm = 1
aH:
	if bm == 0 {
		ad = bk
		ae = bl
		goto j
	}
	c = aa
	e = i
	f = j
	g = aA
	goto a
B:
	J = *(*int32)(unsafe.Add(a, uint32(S)+4))
	al = 0
aI:
	aL = al + 2
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(J+al))))
	if b9 != 0 {
		al = aL
		goto aI
	}
	K = (aL - 2) >> 1
	if I != 0 {
		C = J
		y = K
		goto i
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aM < 0 {
		goto aJ
	}
	aN = aM >> 5
aK:
	if aN <= b {
		C = J
		y = K
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if am < 0 {
		goto aL
	}
	an = am >> 5
aM:
	if uint32(an) <= uint32(b) {
		G = 65535
		goto h
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if am&2 != 0 {
		goto aN
	}
	ao = cc
aO:
	aO = ao + b<<1
	z = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	if z&63488 != 55296 {
		G = z
		goto h
	}
	if z&1024 == 0 {
		goto aP
	}
	if b <= 0 {
		G = z
		goto h
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aO-2))))
	if aR&64512 != 55296 {
		G = z
		goto h
	}
	G = z + aR<<10 - 56613888
h:
	L = G
aQ:
	ap = 0
	if L < ap {
		aq = ap
		goto t
	}
	if uint32(L) <= 255 {
		goto aR
	}
	if 27 < uint32(L-8206) {
		aq = ap
		goto t
	}
	aq = base.B2i32(uint32(L-8232) < 4294967272)
t:
	aS = aq
aS:
	if aS != 0 {
		C = J
		y = K
		goto i
	}
	if K <= 0 {
		C = J
		y = K
		goto i
	}
	N = J
	T = K
aT:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if H&63488 != 55296 {
		x = H
		goto k
	}
	if H&1024 != 0 {
		x = H
		goto k
	}
	if T == 1 {
		x = H
		goto k
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(N)+2)))
	if aT&64512 != 56320 {
		x = H
		goto k
	}
	x = H<<10 + aT - 56613888
k:
	ar = 0
	if x < ar {
		as = ar
		goto u
	}
	if uint32(x) <= 255 {
		goto aU
	}
	if 27 < uint32(x-8206) {
		as = ar
		goto u
	}
	as = base.B2i32(uint32(x-8232) < 4294967272)
u:
	aU = as
aV:
	if aU == 0 {
		C = N
		y = T
		goto i
	}
	if uint32(x) < 65536 {
		goto aW
	}
	at = 2
aX:
	aV = N + at<<1
	au = T - at
	if 0 < au {
		N = aV
		T = au
		goto aT
	}
	C = aV
	y = au
i:
	cf = m.G0
	U = cf - 16
	m.G0 = U
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if aW&1 != 0 {
		Z = 255
		goto l
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = base.I32_extend16_s(aW)
	if av < 0 {
		goto aY
	}
	V = av >> 5
aZ:
	if b < V {
		goto a0
	}
	aX = V
a1:
	aY = 0
	if aY <= b {
		goto a2
	}
	aw = aY
a3:
	aZ = V - aw
	if y < aZ {
		goto a4
	}
	a0 = aZ
a5:
	a1 = 0
	if a1 <= y {
		goto a6
	}
	W = a1
a7:
	if C != 0 {
		goto a8
	}
	X = 0
a9:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if av&2 != 0 {
		goto ba
	}
	a2 = ch
bb:
	a3 = aw<<1 + a2
	if C != 0 {
		goto bc
	}
	ax = 0
bd:
	ay = C + ax<<1
	if a3 != ay {
		goto be
	}
	if X < 0 {
		goto bf
	}
	az = X
bg:
	if W == az {
		goto v
	}
	Z = int32(uint32(W-az)>>24) | 1
l:
	m.G0 = U + 16
	if base.I32_extend8_s(Z) == 0 {
		bV = y
		aI = i
		aJ = j
		aK = h
		goto p
	}
	goto n
aJ:
	aN = ca
	goto aK
aL:
	an = cb
	goto aM
aN:
	ao = l1 + 6
	goto aO
aP:
	aP = b + 1
	if aP == an {
		G = z
		goto h
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(ao+aP<<1))))
	if aQ&64512 != 56320 {
		G = z
		goto h
	}
	L = z<<10 + aQ - 56613888
	goto aQ
aR:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[148]))))
	aS = int32(uint32(cd)>>2) & 1
	goto aS
aU:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[148]))))
	aU = int32(uint32(ce)>>2) & 1
	goto aV
aW:
	at = 1
	goto aX
aY:
	V = cg
	goto aZ
a0:
	aX = b
	goto a1
a2:
	aw = aX
	goto a3
a4:
	a0 = y
	goto a5
a6:
	W = a0
	goto a7
a8:
	X = y
	goto a9
v:
	Z = 0
	goto l
ba:
	a2 = l1 + 6
	goto bb
bc:
	ax = 0
	goto bd
be:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = Y
	a4 = Fn26873(m, a3, W, ay, X, 65536, Y, Y, U+12)
	a = m.M
	if a4 == Y {
		goto v
	}
	Z = int32(uint32(a4)>>24) | 1
	goto l
bf:
	ci = Fn26892(m, ay+ax<<1)
	a = m.M
	az = ci
	goto bg
at:
	a6 = cj
	goto au
av:
	ba = ck
	goto aw
ax:
	l = 1
	goto d
ay:
	l = 2
	goto d
az:
	l = 3
	goto d
aA:
	l = 4
	goto d
aB:
	l = 5
	goto d
aC:
	l = 6
	goto d
aD:
	l = 7
	goto d
aE:
	l = 8
	goto d
aF:
	l = 9
	goto d
j:
	c = ad - b
	e = i
	f = j
	g = ae
	goto a
bh:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = cK + A
	ae = bj
	goto j
aG:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = cw + b
	if l4 != 0 {
		goto bi
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bc = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if bc < 0 {
		goto bj
	}
	bd = bc >> 5
bk:
	if bd <= A {
		goto bl
	}
	ab = 0
	be = d + 4
	*(*int32)(unsafe.Add(a, uint32(be))) = ab
	bf = -1
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if bg < ab {
		goto bm
	}
	bh = bg >> 5
bn:
	if bh <= A {
		ac = bf
		goto w
	}
	n = Fn26664(m, l1, A)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+572))
	if n == cz {
		o = ab
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	if cA == n {
		goto bo
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	if cB == n {
		goto bp
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	if cC == n {
		goto bq
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	if cD == n {
		goto br
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if cE == n {
		goto bs
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if cF == n {
		goto bt
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	if cG == n {
		goto bu
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	if cH == n {
		goto bv
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	if cI == n {
		goto bw
	}
	bi = Fn26053(m, n)
	a = m.M
	if 9 < uint32(bi) {
		ac = bf
		goto w
	}
	o = bi
e:
	cJ = Fn26667(m, l1, A, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be))) = cJ - A
	ac = o
w:
	if 0 <= ac {
		goto bx
	}
by:
	bk = A
	bl = D
	bm = ab
	goto aH
bi:
	ad = A
	ae = D
	goto j
bj:
	bd = cx
	goto bk
bl:
	ad = A
	ae = D
	goto j
bm:
	bh = cy
	goto bn
bo:
	o = 1
	goto e
bp:
	o = 2
	goto e
bq:
	o = 3
	goto e
br:
	o = 4
	goto e
bs:
	o = 5
	goto e
bt:
	o = 6
	goto e
bu:
	o = 7
	goto e
bv:
	o = 8
	goto e
bw:
	o = 9
	goto e
bx:
	bj = ac + D*10
	if uint32(bj) < 24 {
		goto bh
	}
	goto by
aa:
	bo = cL
	goto ab
ac:
	bs = cM
	goto ad
ae:
	q = 1
	goto c
af:
	q = 2
	goto c
ag:
	q = 3
	goto c
ah:
	q = 4
	goto c
ai:
	q = 5
	goto c
aj:
	q = 6
	goto c
ak:
	q = 7
	goto c
al:
	q = 8
	goto c
am:
	q = 9
	goto c
an:
	aE = cZ
	goto ao
ap:
	P = 0
	bv = d + 8
	*(*int32)(unsafe.Add(a, uint32(bv))) = P
	bw = -1
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bx = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if bx < P {
		goto bz
	}
	by = bx >> 5
bA:
	if by <= E {
		ag = bw
		goto x
	}
	r = Fn26664(m, l1, E)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+572))
	if r == c1 {
		s = P
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	if c2 == r {
		goto bB
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	if c3 == r {
		goto bC
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	if c4 == r {
		goto bD
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	if c5 == r {
		goto bE
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if c6 == r {
		goto bF
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if c7 == r {
		goto bG
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	if c8 == r {
		goto bH
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	if c9 == r {
		goto bI
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	if da == r {
		goto bJ
	}
	bz = Fn26053(m, r)
	a = m.M
	if 9 < uint32(bz) {
		ag = bw
		goto x
	}
	s = bz
f:
	db = Fn26667(m, l1, E, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv))) = db - E
	ag = s
x:
	if ag < 0 {
		c = P
		e = i
		f = O
		g = h
		goto a
	}
	bA = ag + af*10
	if 59 < uint32(bA) {
		c = P
		e = i
		f = O
		g = h
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bB = bA
	bC = dc + E
	goto aq
bz:
	by = c0
	goto bA
bB:
	s = 1
	goto f
bC:
	s = 2
	goto f
bD:
	s = 3
	goto f
bE:
	s = 4
	goto f
bF:
	s = 5
	goto f
bG:
	s = 6
	goto f
bH:
	s = 7
	goto f
bI:
	s = 8
	goto f
bJ:
	s = 9
	goto f
ar:
	bD = bC - b
	goto as
H:
	bF = dd
	goto I
J:
	bJ = de
	goto K
L:
	u = 1
	goto b
M:
	u = 2
	goto b
N:
	u = 3
	goto b
O:
	u = 4
	goto b
P:
	u = 5
	goto b
Q:
	u = 6
	goto b
R:
	u = 7
	goto b
S:
	u = 8
	goto b
T:
	u = 9
	goto b
U:
	aH = dr
	goto V
W:
	R = 0
	bM = d + 12
	*(*int32)(unsafe.Add(a, uint32(bM))) = R
	bN = -1
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bO = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if bO < R {
		goto bK
	}
	bP = bO >> 5
bL:
	if bP <= F {
		ai = bN
		goto y
	}
	v = Fn26664(m, l1, F)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+572))
	if v == dt {
		w = R
		goto g
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	if du == v {
		goto bM
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	if dv == v {
		goto bN
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	if dw == v {
		goto bO
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	if dx == v {
		goto bP
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if dy == v {
		goto bQ
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if dz == v {
		goto bR
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	if dA == v {
		goto bS
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	if dB == v {
		goto bT
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	if dC == v {
		goto bU
	}
	bQ = Fn26053(m, v)
	a = m.M
	if 9 < uint32(bQ) {
		ai = bN
		goto y
	}
	w = bQ
g:
	dD = Fn26667(m, l1, F, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM))) = dD - F
	ai = w
y:
	if ai < 0 {
		c = R
		e = Q
		f = j
		g = h
		goto a
	}
	bR = ai + ah*10
	if 59 < uint32(bR) {
		c = R
		e = Q
		f = j
		g = h
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bS = bR
	bT = dE + F
	goto X
bK:
	bP = ds
	goto bL
bM:
	w = 1
	goto g
bN:
	w = 2
	goto g
bO:
	w = 3
	goto g
bP:
	w = 4
	goto g
bQ:
	w = 5
	goto g
bR:
	w = 6
	goto g
bS:
	w = 7
	goto g
bT:
	w = 8
	goto g
bU:
	w = 9
	goto g
Y:
	bU = bT - b
	goto Z
}
func Fn25662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b, as, n, at, au, s, o, t, d, p, g, G, av, aw, H, ax int32
	var k, I, J, l, ay, az, q, aA, K, aB, L, N, u, O, P, aC int32
	var v, Q, R, aD, S, aE, T, aF, U, V, w, aG, x, e, y, z int32
	var aH, aI, c, aJ, aK, W, X, aL, aM, Y, A, aN, Z, aa, B, aO int32
	var aP, aQ, ab, aR, aS, f, h, aT, ac, C, i, aU, ad, D, ae, aV int32
	var af, aW, aX, ag, ah, aY, aZ, a0, a1, a2, ai, E, a3, r, a4, aj int32
	var a5, a6, a7, a8, a9, j, ba, bb, ak, al, am, an, F, ao, ap, aq int32
	var ar, bc, bd int32
	_, _, _, _, _, _ = aZ, a1, a5, a8, ba, bc
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = m.G0
	n = as - 80
	m.G0 = n
	at = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if at == au {
		goto l
	}
	s = Fn25701(m, b, l1, l2)
	a = m.M
	if s == l1 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if uint32(t) <= uint32(o) {
		f = t
		goto a
	}
	d = t
e:
	p = d - 2
	g = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if g&63488 != 55296 {
		goto n
	}
	if g&1024 != 0 {
		goto o
	}
	H = 0
p:
	if H == 0 {
		goto q
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	I = d - 4
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if J&64512 != 55296 {
		w = k
		goto f
	}
	l = g + J<<10 - 56613888
	ay = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ay <= l {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+22)))
	if aA != 0 {
		goto s
	}
	K = 2040
t:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(q+l>>14<<1+K))))
	L = int32(*(*int16)(unsafe.Add(a, uint32(q+int32(uint32(l)>>8)&62+aB<<1))))
	N = L & 65535
	u = int32(uint32(l) >> 4)
	O = u & 31
	if 0 <= L {
		goto u
	}
	v = 1
	Q = 2
	R = q + N&32767<<(uint(v)%32) + u&24<<(uint(v)%32) + int32(uint32(O)>>(uint(Q)%32))&6
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	S = u & 7 << (uint(v) % 32)
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(R+S)+2)))
	T = aD<<(uint(S+Q)%32)&196608 | aE
v:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	U = aF
	V = T + l&15
w:
	x = l
	e = I
	y = U
	z = V
g:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if uint32(x) < uint32(aH) {
		f = d
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = int32(*(*uint16)(unsafe.Add(a, uint32(aI+z<<1))))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	if uint32(c) <= uint32(aJ) {
		f = d
		goto a
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	if c == aK|1 {
		f = d
		goto a
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	X = base.B2i32(uint32(W) <= uint32(c))
	if X == 0 {
		goto x
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(b)+30)))
	if uint32(c) < uint32(aM) {
		goto y
	}
	if uint32(c) < 64513 {
		f = d
		goto a
	}
	if c == 65024 {
		f = d
		goto a
	}
d:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	if uint32(c) < uint32(aP) {
		h = e
		goto c
	}
	if X == 0 {
		goto z
	}
	if uint32(c) < 64513 {
		h = e
		goto c
	}
	if c == 65024 {
		h = e
		goto c
	}
	if uint32(o) < uint32(e) {
		d = e
		goto e
	}
	f = e
a:
	h = f
c:
	aT = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	ac = aT - h
	C = ac >> 1
	i = Fn26634(m, n+16, h, C)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if ac < ad-D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = D
	af = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(af)+4)))
	if aX&2 != 0 {
		goto B
	}
	ag = aW
C:
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = ag
	ah = D
D:
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = ah
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(l5)+24)) = uint8(aY)
	aZ = Fn26653(m, l4, i)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	a1 = Fn26628(m, i, l1, 0, (s-l1)>>1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l1
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	E = base.I32_extend16_s(ai)
	if ai&17 != 0 {
		r = 0
		goto h
	}
	if E&2 != 0 {
		r = i + 6
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	r = a3
h:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if E < 0 {
		goto E
	}
	aj = E >> 5
F:
	a5 = Fn25700(m, b, r, r+aj<<1, l5, l6)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	a8 = Fn26647(m, i)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	if 0 < a7 {
		goto i
	}
	j = s
j:
	if l3 != 0 {
		goto G
	}
	if l2 != 0 {
		goto H
	}
	ak = 0
	al = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if al == ak {
		ap = j
		goto I
	}
	am = j
	an = al
J:
	if an == 0 {
		goto K
	}
	F = am + 2
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if ao != ak {
		am = F
		an = ao
		goto J
	}
	ap = F
I:
	aq = ap
L:
	ar = aq
M:
	bc = Fn25676(m, l5, j, ar, l6)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
i:
	m.G0 = n + 80
	return
l:
	j = l1
	goto j
m:
	j = l1
	goto j
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av+int32(uint32(g)>>5)&2046))))
	x = g
	e = p
	y = G
	z = aw + g&63
	goto g
f:
	aG = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = g
	e = p
	y = w
	z = aG - 1
	goto g
o:
	H = base.B2i32(p != o)
	goto p
q:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+32))
	w = ax
	goto f
r:
	az = *(*int32)(unsafe.Add(a, uint32(k)+12))
	U = k
	V = az - 2
	goto w
s:
	K = 128
	goto t
u:
	P = 1
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(q+O<<(uint(P)%32)+N<<(uint(P)%32)))))
	T = aC
	goto v
k:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(c) < uint32(A&65535) {
		goto N
	}
	Z = c + W - A
O:
	aa = aN + Z&65534
	B = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if 511 < uint32(B) {
		goto d
	}
	if uint32(B) < 256 {
		f = d
		goto a
	}
	if B&128 == 0 {
		f = d
		goto a
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aa-2))))
	if uint32(aO) < 256 {
		f = d
		goto a
	}
	goto d
x:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	A = aL
	goto k
y:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	if uint32(Y) <= uint32(c) {
		A = Y
		goto k
	}
	if 3 <= uint32(c&6) {
		goto d
	}
	f = d
	goto a
N:
	Z = c
	goto O
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ab = aQ + c&65534
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aR&128 == 0 {
		h = e
		goto c
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(ab-2))))
	if uint32(aS) < 256 {
		h = e
		goto c
	}
	if uint32(o) < uint32(e) {
		d = e
		goto e
	}
	f = e
	goto a
b:
	return
A:
	ae = ad - C<<1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = ae
	aV = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = aV + C
	ah = ae
	goto D
B:
	ag = 29
	goto C
E:
	aj = a4
	goto F
G:
	ba = Fn25700(m, b, j, l2, l5, l6)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	goto i
H:
	ar = l2
	goto M
K:
	aq = 0
	goto L
}
func Fn26094(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, U, f, V, B, l, g, W, X, C, D, Y, E, F, Z, h int32
	var s, t, u, aa, v, j, n, ab, ac, ad, G, ae, af, w, H, ag int32
	var ah, ai, aj, x, ak, I, b, o, c, al, y, am, e, d, p, an int32
	var J, q, r, ao, ap, aq, ar, K, as, at, z, L, au, N, O, av int32
	var aw, P, Q, R, S, ax, T, A, ay, az, aA, aB, k int32
	_, _, _ = ai, ay, aA
	i = 0
	U = m.G0
	f = U - 16
	m.G0 = f
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i < V {
		k = i
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B != 0 {
		x = B
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	g = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if g == 0 {
		k = i
		goto b
	}
	if g <= 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)+16))
	C = *(*int32)(unsafe.Add(a, uint32(X+g<<2-4)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 1 {
		h = C
		s = i
		t = -1
		u = D
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)+16))
	E = 2
	F = g - E
	Z = *(*int32)(unsafe.Add(a, uint32(Y+F<<(uint(E)%32))))
	h = C
	s = Z
	t = F
	u = D
f:
	Fn27024(m, l, t)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	v = l0 + 24
	j = int32(*(*int16)(unsafe.Add(a, uint32(l0)+28)))
	n = h & 65535
	if n != 0 {
		goto g
	}
	if j&1 == 0 {
		goto g
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if ab&1 != 0 {
		goto q
	}
c:
	w = s<<1 + u
	if 131072 <= uint32(h) {
		goto r
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(ah)
	ai = Fn26628(m, v, f+14, 0, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	x = w + 2
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ak < 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
d:
	k = 1
b:
	m.G0 = f + 16
	return k
p:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = 0
	s = i
	t = g - 2
	u = W
	goto f
a:
	return 0
g:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if j < 0 {
		goto t
	}
	G = j >> 5
u:
	if uint32(G) <= uint32(n) {
		goto c
	}
	if uint32(n) <= 1023 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = n
	af = j | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(af)
	goto c
q:
	ac = 2
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(ac)
	goto c
t:
	G = ad
	goto u
v:
	ae = j&31 | h<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(ae)
	goto c
r:
	H = Fn26095(m, l0, w, int32(uint32(h)>>16), l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if H != 0 {
		x = H
		goto e
	}
	goto d
s:
	I = l0 + 24
	b = x
h:
	o = b + 2
	c = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 64 <= uint32(c) {
		goto w
	}
	e = c
	d = o
x:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if p <= 0 {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = int32(*(*int16)(unsafe.Add(a, uint32(l0)+28)))
	if J < 0 {
		goto z
	}
	q = J >> 5
A:
	if p != q {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto d
C:
	aA = Fn26628(m, I, d, 0, p-q)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto d
i:
	ay = Fn26628(m, I, d, 0, A)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	b = d + A<<1
	goto h
D:
	T = e - 47
	if p < q+T {
		goto C
	}
	A = T
	goto i
j:
	if e != 0 {
		goto E
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	P = aw
	Q = d + 2
F:
	R = 1
	S = Fn26095(m, l0, Q, P+R, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if S != 0 {
		b = S
		goto h
	}
	k = R
	goto b
B:
	if 48 <= uint32(e) {
		goto D
	}
	goto j
y:
	if uint32(e) < 48 {
		goto j
	}
	A = e - 47
	goto i
G:
	if base.I32_extend16_s(c) < 0 {
		goto H
	}
	if uint32(c) <= 16447 {
		z = int32(uint32(c)>>6) - 1
		goto k
	}
	if 32703 < uint32(c) {
		goto I
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	z = ap | c<<10&33488896 - 16842752
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = z
	L = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if L <= 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	N = int32(*(*int16)(unsafe.Add(a, uint32(l0)+28)))
	if N < 0 {
		goto J
	}
	O = N >> 5
K:
	if O != L {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto d
w:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if al == 0 {
		goto G
	}
	if uint32(c) < 16448 {
		y = o
		goto n
	}
	if uint32(c) <= 32703 {
		goto L
	}
	y = b + 6
n:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(am)
	e = c & 63
	d = y
	goto x
L:
	y = b + 4
	goto n
z:
	q = an
	goto A
l:
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	k = 1
	goto b
I:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	z = as | at<<16
	goto k
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = K
	goto m
M:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	K = aq | ar<<16
	goto o
H:
	r = c & 32767
	if uint32(r) < 16384 {
		K = r
		goto o
	}
	if r == 32767 {
		goto M
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ao | r<<16 - 1073741824
	goto m
J:
	O = au
	goto K
E:
	P = e
	Q = d
	goto F
}
func Fn26296(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var au, D, t, u, E, av, aw, ax, b, F, G, ay, az, l, h, H int32
	var I, J, aA, aB, aC, aD, K, L, aE, N, aF, n, aG, f, aH, aI int32
	var v, aJ, i, O, aK, P, Q, aL, aM, aN, R, aO, aP, aQ, S, T int32
	var c, o, j, aR, U, V, w, W, X, x, Y, Z, aa, y, ab, g int32
	var k, p, ac, ad, ae, z, af, ag, A, q, ah, B, r, s, C, ai int32
	var aj, ak, al, aS, am, aT, aU, aV, aW, aX, aY, aZ, a0, an, d, a1 int32
	var ao, a2, a3, ap, a4, a5, aq, a6, a7, ar, a8, a9, e, ba, bb, as int32
	var bc, at, bd int32
	var be int64
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if au != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+200)))
	if u == 219 {
		goto j
	}
	if D&16 == 0 {
		goto c
	}
	Fn26494(m, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)+40))
	ax = *(*int32)(unsafe.Add(a, _consts[149]))
	Fn27779(m, ax)
	a = m.M
	if aw != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+200)))
	switch F {
	case 0, 12:
		goto k
	default:
	}
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aZ {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = a0 & -17
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = an
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a1 = Fn27963(m, d, 9207971)
	a = m.M
	if a1 != 0 {
		goto l
	}
	ap = 4096
	a4 = Fn27963(m, d, 9044577)
	a = m.M
	if a4 != 0 {
		e = ap
		goto b
	}
	a5 = Fn27963(m, d, 8534810)
	a = m.M
	if a5 != 0 {
		e = ap
		goto b
	}
	aq = 8192
	a6 = Fn27963(m, d, 9100077)
	a = m.M
	if a6 != 0 {
		e = aq
		goto b
	}
	a7 = Fn27963(m, d, 8770855)
	a = m.M
	if a7 != 0 {
		e = aq
		goto b
	}
	ar = 16384
	a8 = Fn27963(m, d, 9041039)
	a = m.M
	if a8 != 0 {
		e = ar
		goto b
	}
	a9 = Fn27963(m, d, 8522780)
	a = m.M
	if a9 == 0 {
		goto h
	}
	e = ar
b:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ba | e
h:
	if u == 12 {
		goto m
	}
n:
	as = *(*int32)(unsafe.Add(a, uint32(t)+224))
	if as == 0 {
		goto e
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(as)+68)))
	at = base.I32_extend8_s(bc + base.B2i32(u == 12))
	bd = int32(*(*int8)(unsafe.Add(a, uint32(l0)+60)))
	if at <= bd {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(at)
e:
	return
j:
	E = D & -17
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = E
	goto c
f:
	return
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ay = *(*int32)(unsafe.Add(a, uint32(G)+148))
	if ay != -2147483638 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if az != -2147483515 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+188))
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if F == 0 {
		goto o
	}
	K = h + H<<2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L&67108864 == 0 {
		goto a
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(l+L<<5&2097120)+20)))
	if aE != 37 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(K)+32))
	if N&2097152 == 0 {
		goto a
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l+N<<5&2097120)+10)))
	if aF != 21 {
		goto a
	}
p:
	n = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if n != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	return
o:
	I = 1
	J = h + H<<(uint(I)%32)
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l+aA<<(uint(I)%32))+20)))
	if aB != 3877 {
		goto a
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(J)+16)))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(l+aC<<1)+10)))
	if aD == 3861 {
		goto p
	}
	goto a
q:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	f = Fn25405(m, n+aG<<10+80)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto f
	}
	if f == 0 {
		goto r
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	v = aI << 10
	if v != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = -2147483638
	*(*int32)(unsafe.Add(a, uint32(f)+148)) = -2147483515
	i = v + f
	if n != 0 {
		goto u
	}
v:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+200)))
	if aK == 0 {
		goto w
	}
	R = h + O<<2
	aO = *(*int32)(unsafe.Add(a, uint32(R)))
	aP = 21
	*(*uint16)(unsafe.Add(a, uint32(i+aO<<5&2097120)+20)) = uint16(aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(R)+32))
	S = 37
	T = aQ << 4 & 1048560
x:
	*(*uint16)(unsafe.Add(a, uint32(i+T<<1)+10)) = uint16(S)
	c = i + n
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = o + 4
	if (j^c)&3 != 0 {
		goto y
	}
	if j&3 == 0 {
		g = j
		k = c
		goto g
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(U)
	if U == 0 {
		goto d
	}
	V = c + 1
	w = o + 5
	if w&3 == 0 {
		goto z
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(W)
	if W == 0 {
		goto d
	}
	X = c + 2
	x = o + 6
	if x&3 == 0 {
		goto A
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(Y)
	if Y == 0 {
		goto d
	}
	Z = 3
	aa = c + Z
	y = o + 7
	if y&Z == 0 {
		goto B
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(ab)
	if ab == 0 {
		goto d
	}
	g = o + 8
	k = c + 4
g:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = -2139062144
	if (16843008-p|p)&ac != ac {
		B = g
		r = p
		s = k
		goto i
	}
	ad = g
	ae = p
	z = k
C:
	*(*int32)(unsafe.Add(a, uint32(z))) = ae
	af = 4
	ag = z + af
	A = ad + af
	q = *(*int32)(unsafe.Add(a, uint32(A)))
	ah = -2139062144
	if (16843008-q|q)&ah == ah {
		ad = A
		ae = q
		z = ag
		goto C
	}
	B = A
	r = q
	s = ag
i:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(r)
	if r&255 == 0 {
		goto d
	}
	C = B + 1
	ai = s
D:
	aj = 1
	ak = ai + aj
	al = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(al)
	if al != 0 {
		C = C + aj
		ai = ak
		goto D
	}
d:
	aS = Fn27955(m, c)
	a = m.M
	am = aS + c
	aT = int32(*(*uint16)(unsafe.Add(a, _consts[150])))
	*(*uint16)(unsafe.Add(a, uint32(am)+8)) = uint16(aT)
	be = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(am))) = be
	Fn26494(m, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aV == 0 {
		goto E
	}
	aX = *(*int32)(unsafe.Add(a, _consts[149]))
	Fn27779(m, aX)
	a = m.M
	Fn25407(m, f)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto f
	}
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	return
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	base.MemoryCopy(m, f, aJ, v)
	goto t
u:
	base.MemoryCopy(m, i, l, n)
	goto v
w:
	P = 1
	Q = h + O<<(uint(P)%32)
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	aM = 3861
	*(*uint16)(unsafe.Add(a, uint32(i+aL<<(uint(P)%32))+20)) = uint16(aM)
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+16)))
	S = 3877
	T = aN
	goto x
y:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	B = j
	r = aR
	s = c
	goto i
z:
	g = w
	k = V
	goto g
A:
	g = x
	k = X
	goto g
B:
	g = y
	k = aa
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	aW = *(*int32)(unsafe.Add(a, _consts[149]))
	Fn27779(m, aW)
	a = m.M
	goto c
l:
	ao = 32768
	a2 = Fn27963(m, d, 9207952)
	a = m.M
	if a2 != 0 {
		e = ao
		goto b
	}
	a3 = Fn27963(m, d, 9207960)
	a = m.M
	if a3 != 0 {
		e = ao
		goto b
	}
	goto h
m:
	bb = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bb)
	goto n
}
func Fn26635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ac, e, j, ad, y, b, ae, af, ag, z, ah, A, ai, B, aj, C int32
	var ak, D, E, F, al, am, an, p, q, k, f, r, ao, G, l, H int32
	var I, ap, J, K, L, aq, ar, as, at, n, c, N, s, au, O, t int32
	var av, P, u, aw, Q, v, g, d, ax, R, w, h, S, ay, T, az int32
	var x, U, aA, aB, o, V, W, aC, X, Y, Z, aa, ab, aD, aE, aF int32
	var i int32
	ac = m.G0
	e = ac + -64
	m.G0 = e
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if j&17 != 0 {
		i = 0
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j&2 != 0 {
		goto o
	}
	y = ad
p:
	if l1 == -1 {
		goto q
	}
	b = l1
r:
	if l5 != 0 {
		goto c
	}
	if j&8 != 0 {
		goto c
	}
	if j&4 != 0 {
		goto s
	}
	z = j
t:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z&2 != 0 {
		goto u
	}
	A = ah
v:
	if b <= A {
		i = 1
		goto b
	}
c:
	if l2 < 0 {
		goto w
	}
	if uint32(l2) < 30 {
		goto h
	}
	B = 29
	if B < b {
		goto h
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	k = B
	f = aj
x:
	r = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = base.I32_extend16_s(f)
	if G < r {
		goto y
	}
	l = G >> 5
z:
	H = f & 2
	if H == 0 {
		goto A
	}
	if l3 == 0 {
		n = r
		goto d
	}
	if k < 30 {
		n = r
		goto d
	}
	if l <= 0 {
		c = e
		goto e
	}
	I = l << 1
	if I == 0 {
		c = e
		goto e
	}
	base.MemoryCopy(m, e, l0+6, I)
	c = e
e:
	N = (k<<1 + 20) & -16
	s = Fn25405(m, N)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if s != 0 {
		goto B
	}
	av = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(av)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	if k <= b {
		goto i
	}
	if b < 30 {
		g = c
		d = 2
		goto f
	}
	P = (b<<1 + 20) & -16
	u = Fn25405(m, P)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if u == 0 {
		goto C
	}
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = Q
	v = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u + v
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32(P-v) >> (uint(Q) % 32))
	g = c
	d = v
f:
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(d)
	if l3 != 0 {
		goto D
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(d)
j:
	if f&4 == 0 {
		goto g
	}
	o = g - 4
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	W = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = V - W
	if V != W {
		goto g
	}
	if l4 != 0 {
		goto E
	}
	Fn25407(m, o)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
g:
	i = 1
b:
	m.G0 = e - -64
	return i
o:
	y = 29
	goto p
q:
	b = y
	goto r
s:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae-4)))
	if 1 < af {
		goto c
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	z = ag
	goto t
u:
	A = 29
	goto v
E:
	*(*int32)(unsafe.Add(a, uint32(l4))) = o
	goto g
i:
	X = 0
	if H == X {
		goto F
	}
	Y = X
G:
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(f)
	if f&4 == 0 {
		goto k
	}
	Z = Y - 4
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa - ab
	if aa != ab {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn25407(m, aD-4)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
k:
	aF = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aF)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	i = 0
	goto b
C:
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto i
d:
	if 30 <= k {
		c = n
		goto e
	}
	g = n
	d = 2
	goto f
A:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = at
	goto d
H:
	if q&4 == 0 {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = ap - 4
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K - L
	if K != L {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn25407(m, aq-4)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
l:
	as = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(as)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	i = 0
	goto b
m:
	if 2147483638 <= p {
		goto H
	}
	k = p
	f = q
	goto x
w:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	p = b
	q = ai
	goto m
h:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if b <= l2 {
		p = l2
		q = C
		goto m
	}
	if C&4 == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = ak - 4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E - F
	if E != F {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn25407(m, al-4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
n:
	an = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(an)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	i = 0
	goto b
a:
	return 0
y:
	l = ao
	goto z
B:
	O = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = O
	t = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s + t
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32(N-t) >> (uint(O) % 32))
	g = c
	d = t
	goto f
D:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = d & 2
	if R != 0 {
		goto I
	}
	w = ax
J:
	if w < l {
		goto K
	}
	h = l
L:
	if g != 0 {
		goto M
	}
	x = d
N:
	if 1023 < h {
		goto O
	}
	U = x
P:
	aA = U&31 | h<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aA)
	goto j
I:
	w = 29
	goto J
K:
	h = w
	goto L
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	aB = x | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aB)
	goto j
M:
	if h <= 0 {
		U = d
		goto P
	}
	S = h << 1
	if S != 0 {
		goto Q
	}
R:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	x = az
	goto N
Q:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R != 0 {
		goto S
	}
	T = ay
T:
	base.MemoryCopy(m, T, g, S)
	goto R
S:
	T = l0 + 6
	goto T
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	Y = c
	goto G
}
func Fn27227(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, e, f, x, g, y, z, h, A, i, j, B, c, k, C int32
	var l, n, o, D, p, E, q, F, r, s, t, G, H, I, u, J int32
	var b, d, K int32
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f != 0 {
		goto g
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = z + 1
	h = Fn27226(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if h != 0 {
		b = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	switch i - 1 {
	case 0:
		goto i
	default:
	case 3:
		goto c
	}
	q = 11
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F != 0 {
		goto j
	}
	r = q
k:
	if i == 12 {
		goto l
	}
	s = r
m:
	d = s
d:
	K = m.G0
	m.G0 = K + 32
	return d
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	d = b
	goto d
g:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = m.T0[f].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if g != 0 {
		b = g
		goto a
	}
	goto h
b:
	return 0
c:
	t = Fn27226(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if t != 0 {
		b = t
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = H - 1
	if e != 0 {
		goto n
	}
e:
	b = 0
	goto a
i:
	j = Fn27230(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if j != 0 {
		b = j
		goto a
	}
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != 7 {
		goto p
	}
	o = Fn27226(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if o != 0 {
		b = o
		goto a
	}
	p = Fn27230(m, l0, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if p == 0 {
		goto o
	}
	b = p
	goto a
p:
	if c == 4 {
		goto c
	}
	k = 11
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if C != 0 {
		goto q
	}
	l = k
r:
	if c == 12 {
		goto s
	}
	n = l
t:
	d = n
	goto d
q:
	l = 13
	goto r
s:
	n = k
	goto t
j:
	r = 12
	goto k
l:
	s = q
	goto m
n:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = m.T0[e].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if u != 0 {
		b = u
		goto a
	}
	goto e
	goto e
}
func Fn27228(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, e, f, x, g, y, z, h, i, A, j, k, l, B, C int32
	var n, D, c, o, E, p, q, r, F, s, G, t, H, I, J, u int32
	var K, b, d, L int32
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f != 0 {
		goto g
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = z + 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 5 {
		goto i
	}
	l = Fn27226(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l != 0 {
		b = l
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C == 6 {
		goto c
	}
	n = Fn27231(m, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if n != 0 {
		b = n
		goto b
	}
j:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != 7 {
		goto k
	}
	r = Fn27226(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if r != 0 {
		b = r
		goto b
	}
	s = Fn27231(m, l0, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if s == 0 {
		goto j
	}
	b = s
b:
	d = b
d:
	L = m.G0
	m.G0 = L + 32
	return d
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = m.T0[f].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if g != 0 {
		b = g
		goto b
	}
	goto h
a:
	return 0
i:
	i = 11
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if A != 0 {
		goto l
	}
	j = i
m:
	if h == 12 {
		goto n
	}
	k = j
o:
	d = k
	goto d
l:
	j = 6
	goto m
n:
	k = i
	goto o
c:
	t = Fn27226(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if t != 0 {
		b = t
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I - 1
	if e != 0 {
		goto p
	}
e:
	b = 0
	goto b
k:
	if c == 6 {
		goto c
	}
	o = 11
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if E != 0 {
		goto q
	}
	p = o
r:
	if c == 12 {
		goto s
	}
	q = p
t:
	d = q
	goto d
q:
	p = 7
	goto r
s:
	q = o
	goto t
p:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = m.T0[e].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if u != 0 {
		b = u
		goto b
	}
	goto e
	goto e
}
func Fn27230(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, n, z, o, p, g, h, A, B, q, C, i, e, b, r int32
	var D, s, t, E, u, v, w, F, j, G, x, H, I, J, K, L int32
	var N, O, c, P, Q, R, d, S, f, y int32
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 1 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if g|h == 0 {
		b = k
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A != 1 {
		b = k
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	q = *(*int32)(unsafe.Add(a, uint32(B)))
	C = Fn27955(m, q)
	a = m.M
	i = C + 1
	e = Fn27977(m, i)
	a = m.M
	if e == 0 {
		goto e
	}
	if i == 0 {
		goto e
	}
	base.MemoryCopy(m, e, q, i)
e:
	if e != 0 {
		b = e
		goto b
	}
	return 16
g:
	n = 11
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z != 0 {
		goto h
	}
	o = n
i:
	if l == 12 {
		goto j
	}
	p = o
k:
	return p
h:
	o = 14
	goto i
j:
	p = n
	goto k
b:
	r = Fn27226(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if r != 0 {
		f = r
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 8 {
		goto l
	}
	w = Fn27226(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if w != 0 {
		f = w
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto m
	}
n:
	switch j - 3 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
	N = Fn27229(m, l0, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
f:
	if c != 0 {
		d = c
		goto d
	}
	if h == 0 {
		d = c
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, P, b, base.B2i32(j == 11))
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = Q
d:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if S&4 == 0 {
		y = d
		goto q
	}
	f = d
c:
	Fn27978(m, b)
	a = m.M
	y = f
q:
	return y
a:
	return 0
l:
	t = 11
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if E != 0 {
		goto r
	}
	u = t
s:
	if s == 12 {
		goto t
	}
	v = u
u:
	f = v
	goto c
r:
	u = 8
	goto s
t:
	v = t
	goto u
m:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, G, b, base.B2i32(j == 11))
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if x != 0 {
		d = x
		goto d
	}
	goto n
p:
	K = Fn27228(m, l0, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = K
	goto f
o:
	I = Fn27227(m, l0, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = I
	goto f
}
func Fn27231(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, i, g, j, k, l, n, o, p, q, b, r, h, s int32
	var c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if f != 0 {
		goto e
	}
f:
	switch d - 3 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	p = Fn27229(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = p
c:
	if b != 0 {
		c = b
		goto b
	}
	if e != 0 {
		goto i
	}
d:
	c = 0
b:
	return c
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, i, base.B2i32(d == 11))
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if g != 0 {
		c = g
		goto b
	}
	goto f
a:
	return 0
h:
	n = Fn27228(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = n
	goto c
g:
	k = Fn27227(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = k
	goto c
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = m.T0[e].(func(*base.Module, int32, int32) int32)(m, r, base.B2i32(d == 11))
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h != 0 {
		c = h
		goto b
	}
	goto d
	goto d
}
func Fn27269(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, t, Q, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var aM, c, aN, d, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, J, ag, K, q, r, ah, ai, L, j, k, N, e, s int32
	var aj, ak, l, h, a3, a4, n, al, am, a5, O, o, f, P, an, ao int32
	var p int32
	var i, ap, aq, ar, as, at, au, g, av, aw int64
	if uint32(l1) < 16 {
		goto k
	}
	b = l0
	t = 11
	Q = l1
l:
	if t != 11 {
		goto m
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ap = 48
	R = base.I32_wrap_i64(int64(uint64(i) >> (uint(ap) % 64)))
	aq = 40
	S = base.I32_wrap_i64(int64(uint64(i) >> (uint(aq) % 64)))
	ar = 32
	T = base.I32_wrap_i64(int64(uint64(i) >> (uint(ar) % 64)))
	as = 24
	U = base.I32_wrap_i64(int64(uint64(i) >> (uint(as) % 64)))
	at = 16
	V = base.I32_wrap_i64(int64(uint64(i) >> (uint(at) % 64)))
	au = 8
	W = base.I32_wrap_i64(int64(uint64(i) >> (uint(au) % 64)))
	g = *(*int64)(unsafe.Add(a, uint32(b)))
	X = base.I32_wrap_i64(int64(uint64(g) >> 56))
	Y = base.I32_wrap_i64(int64(uint64(g) >> (uint(ap) % 64)))
	Z = base.I32_wrap_i64(int64(uint64(g) >> (uint(aq) % 64)))
	aa = base.I32_wrap_i64(int64(uint64(g) >> (uint(ar) % 64)))
	ab = base.I32_wrap_i64(int64(uint64(g) >> (uint(as) % 64)))
	ac = base.I32_wrap_i64(int64(uint64(g) >> (uint(at) % 64)))
	ad = base.I32_wrap_i64(int64(uint64(g) >> (uint(au) % 64)))
	ae = base.I32_wrap_i64(i)
	af = base.I32_wrap_i64(g)
	if (g|i)&-9187201950435737472 != 0 {
		u = S
		v = R
		w = T
		x = U
		y = V
		z = W
		A = ae
		B = X
		C = Y
		D = Z
		E = aa
		F = ab
		G = ac
		H = ad
		I = af
		goto f
	}
	av = 9187201950435737471
	aw = -9187201950435737472
	if (g+av)&(i+av)&aw == aw {
		J = 11
		goto n
	}
	u = S
	v = R
	w = T
	x = U
	y = V
	z = W
	A = ae
	B = X
	C = Y
	D = Z
	E = aa
	F = ab
	G = ac
	H = ad
	I = af
f:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	c = 2
	aN = *(*int32)(unsafe.Add(a, uint32(aM<<(uint(c)%32))+uint32(_consts[152])))
	d = 255
	aO = *(*int32)(unsafe.Add(a, uint32(v&d<<(uint(c)%32))+uint32(_consts[152])))
	aP = *(*int32)(unsafe.Add(a, uint32(u&d<<(uint(c)%32))+uint32(_consts[152])))
	aQ = *(*int32)(unsafe.Add(a, uint32(w&d<<(uint(c)%32))+uint32(_consts[152])))
	aR = *(*int32)(unsafe.Add(a, uint32(x&d<<(uint(c)%32))+uint32(_consts[152])))
	aS = *(*int32)(unsafe.Add(a, uint32(y&d<<(uint(c)%32))+uint32(_consts[152])))
	aT = *(*int32)(unsafe.Add(a, uint32(z&d<<(uint(c)%32))+uint32(_consts[152])))
	aU = *(*int32)(unsafe.Add(a, uint32(A&d<<(uint(c)%32))+uint32(_consts[152])))
	aV = *(*int32)(unsafe.Add(a, uint32(B<<(uint(c)%32))+uint32(_consts[152])))
	aW = *(*int32)(unsafe.Add(a, uint32(C&d<<(uint(c)%32))+uint32(_consts[152])))
	aX = *(*int32)(unsafe.Add(a, uint32(D&d<<(uint(c)%32))+uint32(_consts[152])))
	aY = *(*int32)(unsafe.Add(a, uint32(E&d<<(uint(c)%32))+uint32(_consts[152])))
	aZ = *(*int32)(unsafe.Add(a, uint32(F&d<<(uint(c)%32))+uint32(_consts[152])))
	a0 = *(*int32)(unsafe.Add(a, uint32(G&d<<(uint(c)%32))+uint32(_consts[152])))
	a1 = *(*int32)(unsafe.Add(a, uint32(H&d<<(uint(c)%32))+uint32(_consts[152])))
	a2 = *(*int32)(unsafe.Add(a, uint32(I&d<<(uint(c)%32))+uint32(_consts[152])))
	J = int32(uint32(aN)>>(uint(int32(uint32(aO)>>(uint(int32(uint32(aP)>>(uint(int32(uint32(aQ)>>(uint(int32(uint32(aR)>>(uint(int32(uint32(aS)>>(uint(int32(uint32(aT)>>(uint(int32(uint32(aU)>>(uint(int32(uint32(aV)>>(uint(int32(uint32(aW)>>(uint(int32(uint32(aX)>>(uint(int32(uint32(aY)>>(uint(int32(uint32(aZ)>>(uint(int32(uint32(a0)>>(uint(int32(uint32(a1)>>(uint(int32(uint32(a2)>>(uint(t)%32)))%32)))%32)))%32)))%32)))%32)))%32)))%32)))%32)))%32)))%32)))%32)))%32)))%32)))%32)))%32)) & 31
n:
	ag = 16
	K = b + ag
	q = Q - ag
	if 15 < uint32(q) {
		b = K
		t = J
		Q = q
		goto l
	}
	switch J {
	case 0:
		j = l1
		k = l0
		goto c
	default:
	case 11:
		goto o
	}
	r = -1
p:
	ah = K + r
	ai = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	L = ai & 255
	if ai < 0 {
		goto q
	}
r:
	r = r - 1
	goto p
c:
	if j <= 0 {
		p = k
		goto d
	}
	N = j
	e = k
s:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aj = base.I32_extend8_s(s)
	if 0 <= aj {
		goto t
	}
	if s&224 == 192 {
		l = 2
		goto g
	}
	if s&240 == 224 {
		l = 3
		goto g
	}
	if s&248 == 240 {
		goto u
	}
	ak = 1
v:
	l = ak
g:
	if uint32(N) < uint32(l) {
		p = e
		goto d
	}
	h = 0
	switch l - 1 {
	case 0:
		goto w
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto x
	default:
		f = h
	}
a:
	if f == 0 {
		p = e
		goto d
	}
	P = l
y:
	an = P + e
	ao = N - P
	if 0 < ao {
		N = ao
		e = an
		goto s
	}
	p = an
d:
	return p - l0
k:
	j = l1
	k = l0
	goto c
m:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	u = ay
	v = ax
	w = az
	x = aA
	y = aB
	z = aC
	A = aD
	B = aE
	C = aF
	D = aG
	E = aH
	F = aI
	G = aJ
	H = aK
	I = aL
	goto f
e:
	j = q - r
	k = ah
	goto c
o:
	j = q
	k = K
	goto c
q:
	if L&248 == 240 {
		goto e
	}
	if L&224 == 192 {
		goto e
	}
	if L&240 == 224 {
		goto e
	}
	goto r
t:
	if aj != 0 {
		P = 1
		goto y
	}
	p = e
	goto d
u:
	ak = 4
	goto v
b:
	f = base.B2i32(uint32(o&255) < 245)
	goto a
j:
	if base.I32_extend8_s(O) < -62 {
		f = h
		goto a
	}
	o = O
	goto b
w:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	O = a5
	goto j
h:
	n = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch al - 224 {
	case 0:
		goto z
	default:
	case 13:
		goto A
	case 16:
		goto B
	case 20:
		goto C
	}
	if n <= -65 {
		O = al
		goto j
	}
	f = h
	goto a
i:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if -65 < a4 {
		f = h
		goto a
	}
	goto h
x:
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	if -65 < a3 {
		f = h
		goto a
	}
	goto i
C:
	if -113 < n {
		f = h
		goto a
	}
	o = 244
	goto b
B:
	if uint32((n - -64)&255) < 208 {
		f = h
		goto a
	}
	o = 240
	goto b
A:
	if -97 < n {
		f = h
		goto a
	}
	o = 237
	goto b
z:
	am = 224
	if uint32(am) <= uint32((n - -64)&255) {
		o = am
		goto b
	}
	f = h
	goto a
}
func Fn27415(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, G, H, e, I, J, K, L, N, w, O, P, x, Q, R, S int32
	var T, U, V, y, W, z int32
	var f, A, g, l, n, b, h, c, i, u, d, B, v, o, p, C int64
	var X, j, Y, k, Z, q, aa, r, ab, ac, s, az, ad, D, E, ae int64
	var af, ag, ah, ai, aj, ak, aA, al, am, t, aB, an, ao, aC, ap, aq int64
	var ar, aD, as, at, au, aE, aF, av, aw, aG, ax, ay, aH, aI int64
	F = 24
	G = 12
	H = *(*int32)(unsafe.Add(a, uint32(l1+G)))
	e = 1
	f = base.I64_extend_i32_s(H << (uint(e) % 32))
	A = base.I64_extend_i32_s(H)
	I = 16
	J = *(*int32)(unsafe.Add(a, uint32(l1+I)))
	g = base.I64_extend_i32_s(J)
	K = 8
	L = *(*int32)(unsafe.Add(a, uint32(l1+K)))
	l = base.I64_extend_i32_s(L << (uint(e) % 32))
	N = 20
	w = *(*int32)(unsafe.Add(a, uint32(l1+N)))
	n = base.I64_extend_i32_s(w << (uint(e) % 32))
	O = 4
	P = *(*int32)(unsafe.Add(a, uint32(l1+O)))
	b = base.I64_extend_i32_s(P << (uint(e) % 32))
	x = *(*int32)(unsafe.Add(a, uint32(l1+F)))
	h = base.I64_extend_i32_s(x)
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = base.I64_extend_i32_s(Q << (uint(e) % 32))
	R = 32
	S = *(*int32)(unsafe.Add(a, uint32(l1+R)))
	T = 19
	i = base.I64_extend_i32_s(S * T)
	u = base.I64_extend_i32_s(S)
	U = 36
	V = *(*int32)(unsafe.Add(a, uint32(l1+U)))
	y = 38
	d = base.I64_extend_i32_s(V * y)
	W = 28
	z = *(*int32)(unsafe.Add(a, uint32(l1+W)))
	B = base.I64_extend_i32_s(z << (uint(e) % 32))
	v = base.I64_extend_i32_s(w)
	o = base.I64_extend_i32_s(L)
	p = base.I64_extend_i32_s(z * y)
	C = base.I64_extend_i32_s(z)
	X = b*f + o*o + c*g + p*C + i*base.I64_extend_i32_s(x<<(uint(e)%32)) + d*n
	j = 33554432
	Y = X + j
	k = 26
	Z = b*g + l*A + v*c + i*B + d*h + Y>>(uint(k)%64)
	q = 16777216
	aa = Z + q
	r = 25
	ab = f*A + g*l + n*b + h*c + i*u + d*B + aa>>(uint(r)%64)
	ac = ab + j
	s = 4227858432
	az = ab - ac&s
	*(*uint32)(unsafe.Add(a, uint32(l0+F))) = uint32(az)
	ad = base.I64_extend_i32_s(P)
	D = base.I64_extend_i32_s(x * T)
	E = base.I64_extend_i32_s(J << (uint(e) % 32))
	ae = base.I64_extend_i32_s(Q)
	af = base.I64_extend_i32_s(w*y)*v + ae*ae + D*E + f*p + i*l + b*d
	ag = af + j
	ah = n*D + c*ad + g*p + i*f + d*o + ag>>(uint(k)%64)
	ai = ah + q
	aj = c*o + b*ad + D*h + n*p + i*E + d*f + ai>>(uint(r)%64)
	ak = aj + j
	aA = aj - ak&s
	*(*uint32)(unsafe.Add(a, uint32(l0+K))) = uint32(aA)
	al = l*v + g*f + b*h + c*C + d*u + ac>>(uint(k)%64)
	am = al + q
	t = 4261412864
	aB = al - am&t
	*(*uint32)(unsafe.Add(a, uint32(l0+W))) = uint32(aB)
	an = c*A + b*o + h*p + i*n + d*g + ak>>(uint(k)%64)
	ao = an + q
	aC = an - ao&t
	*(*uint32)(unsafe.Add(a, uint32(l0+G))) = uint32(aC)
	ap = base.I64_extend_i32_s(V)
	aq = h*l + g*g + f*n + b*B + c*u + d*ap + am>>(uint(r)%64)
	ar = aq + j
	aD = aq - ar&s
	*(*uint32)(unsafe.Add(a, uint32(l0+R))) = uint32(aD)
	as = -67108864
	at = X - Y&as + ao>>(uint(r)%64)
	au = at + j
	aE = Z - aa&t + int64(uint64(au)>>(uint(k)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0+N))) = uint32(aE)
	aF = at - au&s
	*(*uint32)(unsafe.Add(a, uint32(l0+I))) = uint32(aF)
	av = f*h + v*E + l*C + b*u + c*ap + ar>>(uint(k)%64)
	aw = av + q
	aG = av - aw&t
	*(*uint32)(unsafe.Add(a, uint32(l0+U))) = uint32(aG)
	ax = af - ag&as + aw>>(uint(r)%64)*19
	ay = ax + j
	aH = ah - ai&t + int64(uint64(ay)>>(uint(k)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0+O))) = uint32(aH)
	aI = ax - ay&s
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(aI)
	return
}
func Fn27418(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var an2, b, zN, b6, zO, zP, rz, zQ, rA, zR, zS, zT, zU, rB, rC, zV int32
	var b7, zW, zX, rD, zY, rE, zZ, z0, z1, z2, rF, rG, z3, z4, z5, z6 int32
	var b8, z7, z8, z9, Aa, Ab, rH, Ac, Ad, rI, Ae, Af, Ag, Ah, Ai, Aj int32
	var rJ, Ak, rK, rL, pI, Al, Am, An, b9, Ao, Ap, Aq, Ar, As, rM, At int32
	var Au, rN, Av, Aw, Ax, Ay, Az, AA, rO, AB, rP, rQ, AC, AD, ca, AE int32
	var AF, rR, AG, rS, AH, AI, AJ, AK, rT, rU, AL, AM, AN, AO, cb, AP int32
	var AQ, AR, AS, AT, rV, AU, AV, rW, AW, AX, AY, AZ, A0, A1, rX, A2 int32
	var rY, A3, A4, A5, A6, cc, A7, A8, A9, Ba, Bb, rZ, Bc, Bd, r0, Be int32
	var Bf, Bg, Bh, Bi, Bj, r1, Bk, r2, Bl, Bm, Bn, Bo, cd, Bp, Bq, Br int32
	var Bs, Bt, r3, Bu, Bv, r4, Bw, Bx, By, Bz, BA, BB, r5, BC, r6, BD int32
	var BE, BF, BG, ce, BH, BI, BJ, BK, BL, r7, BM, BN, r8, BO, BP, BQ int32
	var BR, BS, BT, r9, BU, sa, sb, BV, BW, cf, BX, BY, sc, BZ, sd, B0 int32
	var B1, B2, B3, se, sf, B4, B5, B6, B7, cg, B8, B9, Ca, Cb, Cc, sg int32
	var Cd, Ce, sh, Cf, Cg, Ch, Ci, Cj, Ck, si, Cl, sj, Cm, Cn, Co, Cp int32
	var ch, Cq, Cr, Cs, Ct, Cu, sk, Cv, Cw, sl, Cx, Cy, Cz, CA, CB, CC int32
	var sm, CD, sn, CE, CF, CG, CH, ci, CI, CJ, CK, CL, CM, so, CN, CO int32
	var sp, CP, CQ, CR, CS, CT, CU, sq, CV, sr, CW, CX, CY, CZ, cj, C0 int32
	var C1, C2, C3, C4, ss, C5, C6, st, C7, C8, C9, Da, Db, Dc, su, Dd int32
	var sv, De, Df, Dg, Dh, ck, Di, Dj, Dk, Dl, Dm, sw, Dn, Do, sx, Dp int32
	var Dq, Dr, Ds, Dt, Du, sy, Dv, sz, Dw, Dx, Dy, Dz, cl, DA, DB, DC int32
	var DD, DE, sA, DF, DG, sB, DH, DI, DJ, DK, DL, DM, sC, DN, sD, DO int32
	var DP, DQ, DR, cm, DS, DT, DU, DV, DW, sE, DX, DY, sF, DZ, D0, D1 int32
	var D2, D3, D4, sG, D5, sH, D6, D7, D8, D9, cn, Ea, Eb, Ec, Ed, Ee int32
	var sI, Ef, Eg, sJ, Eh, Ei, Ej, Ek, El, Em, sK, En, sL, Eo, Ep, Eq int32
	var Er, co, Es, Et, Eu, Ev, Ew, sM, Ex, Ey, sN, Ez, EA, EB, EC, ED int32
	var EE, sO, EF, sP, sQ, EG, cp, EH, EI, sR, EJ, sS, EK, EL, EM, EN int32
	var sT, sU, EO, EP, EQ, cq, ER, ES, ET, EU, EV, sV, EW, EX, sW, EY int32
	var EZ, E0, E1, E2, E3, sX, E4, sY, E5, E6, E7, cr, E8, E9, Fa, Fb int32
	var Fc, sZ, Fd, Fe, s0, Ff, Fg, Fh, Fi, Fj, Fk, s1, Fl, s2, Fm, Fn int32
	var Fo, cs, Fp, Fq, Fr, Fs, Ft, s3, Fu, Fv, s4, Fw, Fx, Fy, Fz, FA int32
	var FB, s5, FC, s6, FD, FE, FF, ct, FG, FH, FI, FJ, FK, s7, FL, FM int32
	var s8, FN, FO, FP, FQ, FR, FS, s9, FT, ta, FU, FV, FW, cu, FX, FY int32
	var FZ, F0, F1, tb, F2, F3, tc, F4, F5, F6, F7, F8, F9, td, Ga, te int32
	var Gb, Gc, Gd, cv, Ge, Gf, Gg, Gh, Gi, tf, Gj, Gk, tg, Gl, Gm, Gn int32
	var Go, Gp, Gq, th, Gr, ti, Gs, Gt, Gu, cw, Gv, Gw, Gx, Gy, Gz, tj int32
	var GA, GB, tk, GC, GD, GE, GF, GG, GH, tl, GI, tm, GJ, GK, GL, cx int32
	var GM, GN, GO, GP, GQ, tn, GR, GS, to, GT, GU, GV, GW, GX, GY, tp int32
	var GZ, tq, G1, G2, G3, cy, G4, G5, G6, G7, G8, tr, G9, Ha, ts, Hb int32
	var Hc, Hd, He, Hf, Hg, tt, Hh, tu, Hi, Hj, Hk, cz, Hl, Hm, Hn, Ho int32
	var Hp, tv, Hq, Hr, tw, Hs, Ht, Hu, Hv, Hw, Hx, tx, Hy, ty, Hz, HA int32
	var HB, cA, HC, HD, HE, HF, HG, tz, HH, HI, tA, HJ, HK, HL, HM, HN int32
	var HO, tB, HP, tC, HQ, HR, HS, cB, HT, HU, HV, HW, HX, tD, HY, HZ int32
	var tE, H0, H1, H2, H3, H4, H5, tF, H6, tG, H7, H8, H9, cC, Ia, Ib int32
	var Ic, Id, Ie, tH, If, Ig, tI, Ih, Ii, Ij, Ik, Il, Im, tJ, In, tK int32
	var Io, Ip, Iq, cD, Ir, Is, It, Iu, Iv, tL, Iw, Ix, tM, Iy, Iz, IA int32
	var IB, IC, ID, tN, IE, tO, IF, IG, IH, cE, II, IJ, IK, IL, IM, tP int32
	var IN, IO, tQ, IP, IQ, IR, IS, IT, IU, tR, IV, tS, IW, IX, IY, cF int32
	var IZ, I0, I1, I2, I3, tT, I4, I5, tU, I6, I7, I8, I9, Ja, Jb, tV int32
	var Jc, tW, Jd, Je, Jf, cG, Jg, Jh, Ji, Jj, Jk, tX, Jl, Jm, tY, Jn int32
	var Jo, Jp, Jq, Jr, Js, tZ, Jt, t0, Ju, Jv, Jw, cH, Jx, Jy, Jz, JA int32
	var JB, t1, JC, JD, t2, JE, JF, JG, JH, JI, JJ, t3, JK, t4, JL, JM int32
	var JN, cI, JO, JP, JQ, JR, JS, t5, JT, JU, t6, JV, JW, JX, JY, JZ int32
	var J0, t7, J1, t8, pJ, J2, J3, J4, cJ, J5, J6, J7, J8, J9, t9, Ka int32
	var Kb, ua, Kc, Kd, Ke, Kf, Kg, Kh, ub, Ki, uc, Kj, Kk, Kl, Km, cK int32
	var Kn, Ko, Kp, Kq, Kr, ud, Ks, Kt, ue, Ku, Kv, Kw, Kx, Ky, Kz, uf int32
	var KA, ug, KB, KC, KD, KE, cL, KF, KG, KH, KI, KJ, uh, KK, KL, ui int32
	var KM, KN, KO, KP, KQ, KR, uj, KS, uk, KT, KU, KV, KW, cM, KX, KY int32
	var KZ, K0, K1, ul, K2, K3, um, K4, K5, K6, K7, K8, K9, un, La, uo int32
	var Lb, Lc, Ld, Le, cN, Lf, Lg, Lh, Li, Lj, up, Lk, Ll, uq, Lm, Ln int32
	var Lo, Lp, Lq, Lr, ur, Ls, us, Lt, Lu, Lv, Lw, cO, Lx, Ly, Lz, LA int32
	var LB, ut, LC, LD, uu, LE, LF, LG, LH, LI, LJ, uv, LK, uw, LL, LM int32
	var LN, LO, cP, LP, LQ, LR, LS, LT, ux, LU, LV, uy, LW, LX, LY, LZ int32
	var L0, L1, uz, L2, uA, L3, L4, L5, L6, cQ, L7, L8, L9, Ma, Mb, uB int32
	var Mc, Md, uC, Me, Mf, Mg, Mh, Mi, Mj, uD, Mk, uE, Ml, Mm, Mn, Mo int32
	var cR, Mp, Mq, Mr, Ms, Mt, uF, Mu, Mv, uG, Mw, Mx, My, Mz, MA, MB int32
	var uH, MC, uI, MD, ME, MF, MG, cS, MH, MI, MJ, MK, ML, uJ, MM, MN int32
	var uK, MO, MP, MQ, MR, MS, MT, uL, MU, uM, uN, MV, MW, cT, MX, MY int32
	var uO, MZ, uP, M0, M1, M2, M3, uQ, uR, M4, M5, M6, M7, M8, cU, M9 int32
	var Na, Nb, Nc, Nd, uS, Ne, Nf, uT, Ng, Nh, Ni, Nj, Nk, Nl, uU, Nm int32
	var uV, Nn, uW, No, cV, Np, Nq, uX, Nr, uY, Ns, Nt, Nu, Nv, uZ, u0 int32
	var Nw, Nx, Ny, Nz, cW, NA, NB, NC, ND, NE, u1, NF, NG, u2, NH, NI int32
	var NJ, NK, NL, NM, u3, NN, u4, NO, NP, NQ, NR, NS, NT, NU, cX, NV int32
	var NW, NX, NY, NZ, u5, N0, N1, u6, N2, N3, N4, N5, N6, N7, u7, N8 int32
	var u8, N9, pK, Oa, Ob, Oc, cY, Od, Oe, Of, Og, Oh, u9, Oi, Oj, va int32
	var Ok, Ol, Om, On, Oo, Op, vb, Oq, vc, Or, Os, Ot, Ou, cZ, Ov, Ow int32
	var Ox, Oy, Oz, vd, OA, OB, ve, OC, OD, OE, OF, OG, OH, vf, OI, vg int32
	var c0, vh, c1, is, it, c, eO, d, eP, pL, e, vi, pM, kg, kh, vj int64
	var OJ, eQ, OK, eR, OL, ki, OM, kj, ON, OO, kk, an3, OP, vk, vl, OQ int64
	var OR, OS, OT, OU, OV, OW, an4, OX, OY, kl, an5, OZ, O0, an6, O1, O2 int64
	var O3, an7, O4, O5, O6, an8, an9, O7, O8, aoa, O9, Pa, aob, aoc, c2, vm int64
	var c3, iu, iv, f, eS, g, eT, pN, h, vn, pO, km, kn, vo, Pb, eU int64
	var Pc, eV, Pd, ko, Pe, kp, Pf, Pg, kq, aod, Ph, vp, vq, Pi, Pj, Pk int64
	var Pl, Pm, Pn, Po, aoe, Pp, Pq, kr, aof, Pr, Ps, aog, Pt, Pu, Pv, aoh int64
	var Pw, Px, Py, aoi, aoj, Pz, PA, aok, PB, PC, aol, aom, c4, vr, c5, iw int64
	var ix, i, eW, j, eX, pP, k, vs, pQ, ks, kt, vt, PD, eY, PE, eZ int64
	var PF, ku, PG, kv, PH, PI, kw, aon, PJ, vu, vv, PK, PL, PM, PN, PO int64
	var PP, PQ, aoo, PR, PS, kx, aop, PT, PU, aoq, PV, PW, PX, aor, PY, PZ int64
	var P0, aos, aot, P1, P2, aou, P3, P4, aov, aow, c6, vw, c7, iy, iz, l int64
	var e0, n, e1, pR, o, vx, pS, ky, kz, vy, P5, e2, P6, e3, P7, kA int64
	var P8, kB, P9, Qa, kC, aox, Qb, vz, vA, Qc, Qd, Qe, Qf, Qg, Qh, Qi int64
	var aoy, Qj, Qk, kD, aoz, Ql, Qm, aoA, Qn, Qo, Qp, aoB, Qq, Qr, Qs, aoC int64
	var aoD, Qt, Qu, aoE, Qv, Qw, aoF, aoG, c8, vB, c9, iA, iB, p, e4, q int64
	var e5, pT, r, vC, pU, kE, kF, vD, Qx, e6, Qy, e7, Qz, kG, QA, kH int64
	var QB, QC, kI, aoH, QD, vE, vF, QE, QF, QG, QH, QI, QJ, QK, aoI, QL int64
	var QM, kJ, aoJ, QN, QO, aoK, QP, QQ, QR, aoL, QS, QT, QU, aoM, aoN, QV int64
	var QW, aoO, QX, QY, aoP, aoQ, da, vG, db, iC, iD, s, e8, t, e9, pV int64
	var u, vH, pW, kK, kL, vI, QZ, fa, Q0, fb, Q1, kM, Q2, kN, Q3, Q4 int64
	var kO, aoR, Q5, vJ, vK, Q6, Q7, Q8, Q9, Ra, Rb, Rc, aoS, Rd, Re, kP int64
	var aoT, Rf, Rg, aoU, Rh, Ri, Rj, aoV, Rk, Rl, Rm, aoW, aoX, Rn, Ro, aoY int64
	var Rp, Rq, aoZ, ao0, dc, vL, dd, iE, iF, v, fc, w, fd, pX, x, vM int64
	var pY, kQ, kR, vN, Rr, fe, Rs, ff, Rt, kS, Ru, kT, Rv, Rw, kU, ao1 int64
	var Rx, vO, vP, Ry, Rz, RA, RB, RC, RD, RE, ao2, RF, RG, kV, ao3, RH int64
	var RI, ao4, RJ, RK, RL, ao5, RM, RN, RO, ao6, ao7, RP, RQ, ao8, RR, RS int64
	var ao9, apa, de, vQ, df, iG, iH, y, fg, z, fh, pZ, A, vR, p0, kW int64
	var kX, vS, RT, fi, RU, fj, RV, kY, RW, kZ, RX, RY, k0, apb, RZ, vT int64
	var vU, R0, R1, R2, R3, R4, R5, R6, apc, R7, R8, k1, apd, R9, Sa, ape int64
	var Sb, Sc, Sd, apf, Se, Sf, Sg, apg, aph, Sh, Si, api, Sj, Sk, apj, apk int64
	var dg, vV, dh, iI, iJ, B, fk, C, fl, p1, D, vW, p2, k2, k3, vX int64
	var Sl, fm, Sm, fn, Sn, k4, So, k5, Sp, Sq, k6, apl, Sr, vY, vZ, Ss int64
	var St, Su, Sv, Sw, Sx, Sy, apm, Sz, SA, k7, apn, SB, SC, apo, SD, SE int64
	var SF, app, SG, SH, SI, apq, apr, SJ, SK, aps, SL, SM, apt, apu, di, v0 int64
	var dj, iK, iL, E, fo, F, fp, p3, G, v1, p4, k8, k9, v2, SN, fq int64
	var SO, fr, SP, la, SQ, lb, SR, SS, lc, apv, ST, v3, v4, SU, SV, SW int64
	var SX, SY, SZ, S0, apw, S1, S2, ld, apx, S3, S4, apy, S5, S6, S7, apz int64
	var S8, S9, Ta, apA, apB, Tb, Tc, apC, Td, Te, apD, apE, dk, v5, dl, iM int64
	var iN, H, fs, I, ft, p5, J, v6, p6, le, lf, v7, Tf, fu, Tg, fv int64
	var Th, lg, Ti, lh, Tj, Tk, li, apF, Tl, v8, v9, Tm, Tn, To, Tp, Tq int64
	var Tr, Ts, apG, Tt, Tu, lj, apH, Tv, Tw, apI, Tx, Ty, Tz, apJ, TA, TB int64
	var TC, apK, apL, TD, TE, apM, TF, TG, apN, apO, dm, wa, dn, iO, iP, K int64
	var fw, L, fx, p7, N, wb, p8, lk, ll, wc, TH, fy, TI, fz, TJ, lm int64
	var TK, ln, TL, TM, lo, apP, TN, wd, we, TO, TP, TQ, TR, TS, TT, TU int64
	var apQ, TV, TW, lp, apR, TX, TY, apS, TZ, T0, T1, apT, T2, T3, T4, apU int64
	var apV, T5, T6, apW, T7, T8, apX, apY, do, wf, dp, iQ, iR, O, fA, P int64
	var fB, p9, Q, wg, qa, lq, lr, wh, T9, fC, Ua, fD, Ub, ls, Uc, lt int64
	var Ud, Ue, lu, apZ, Uf, wi, wj, Ug, Uh, Ui, Uj, Uk, Ul, Um, ap0, Un int64
	var Uo, lv, ap1, Up, Uq, ap2, Ur, Us, Ut, ap3, Uu, Uv, Uw, ap4, ap5, Ux int64
	var Uy, ap6, Uz, UA, ap7, ap8, dq, wk, dr, iS, iT, R, fE, S, fF, qb int64
	var T, wl, qc, lw, lx, wm, UB, fG, UC, fH, UD, ly, UE, lz, UF, UG int64
	var lA, ap9, UH, wn, wo, UI, UJ, UK, UL, UM, UN, UO, aqa, UP, UQ, lB int64
	var aqb, UR, US, aqc, UT, UU, UV, aqd, UW, UX, UY, aqe, aqf, UZ, U0, aqg int64
	var U1, U2, aqh, aqi, ds, wp, dt, iU, iV, U, fI, V, fJ, qd, W, wq int64
	var qe, lC, lD, wr, U3, fK, U4, fL, U5, lE, U6, lF, U7, U8, lG, aqj int64
	var U9, ws, wt, Va, Vb, Vc, Vd, Ve, Vf, Vg, aqk, Vh, Vi, lH, aql, Vj int64
	var Vk, aqm, Vl, Vm, Vn, aqn, Vo, Vp, Vq, aqo, aqp, Vr, Vs, aqq, Vt, Vu int64
	var aqr, aqs, du, wu, dv, iW, iX, X, fM, Y, fN, qf, Z, wv, qg, lI int64
	var lJ, ww, Vv, fO, Vw, fP, Vx, lK, Vy, lL, Vz, VA, lM, aqt, VB, wx int64
	var wy, VC, VD, VE, VF, VG, VH, VI, aqu, VJ, VK, lN, aqv, VL, VM, aqw int64
	var VN, VO, VP, aqx, VQ, VR, VS, aqy, aqz, VT, VU, aqA, VV, VW, aqB, aqC int64
	var dw, wz, dx, iY, iZ, aa, fQ, ab, fR, qh, ac, wA, qi, lO, lP, wB int64
	var VX, fS, VY, fT, VZ, lQ, V0, lR, V1, V2, lS, aqD, V3, wC, wD, V4 int64
	var V5, V6, V7, V8, V9, Wa, aqE, Wb, Wc, lT, aqF, Wd, We, aqG, Wf, Wg int64
	var Wh, aqH, Wi, Wj, Wk, aqI, aqJ, Wl, Wm, aqK, Wn, Wo, aqL, aqM, dy, wE int64
	var dz, i0, i1, ad, fU, ae, fV, qj, af, wF, qk, lU, lV, wG, Wp, fW int64
	var Wq, fX, Wr, lW, Ws, lX, Wt, Wu, lY, aqN, Wv, wH, wI, Ww, Wx, Wy int64
	var Wz, WA, WB, WC, aqO, WD, WE, lZ, aqP, WF, WG, aqQ, WH, WI, WJ, aqR int64
	var WK, WL, WM, aqS, aqT, WN, WO, aqU, WP, WQ, aqV, aqW, dA, wJ, dB, i2 int64
	var i3, ag, fY, ah, fZ, ql, ai, wK, qm, l2, l3, wL, WR, f0, WS, f1 int64
	var WT, l4, WU, l5, WV, WW, l6, aqX, WX, wM, wN, WY, WZ, W0, W1, W2 int64
	var W3, W4, aqY, W5, W6, l7, aqZ, W7, W8, aq0, W9, Xa, Xb, aq1, Xc, Xd int64
	var Xe, aq2, aq3, Xf, Xg, aq4, Xh, Xi, aq5, aq6, dC, wO, dD, i4, i5, aj int64
	var f2, ak, f3, qn, al, wP, qo, l8, l9, wQ, Xj, f4, Xk, f5, Xl, ma int64
	var Xm, mb, Xn, Xo, mc, aq7, Xp, wR, wS, Xq, Xr, Xs, Xt, Xu, Xv, Xw int64
	var aq8, Xx, Xy, md, aq9, Xz, XA, ara, XB, XC, XD, arb, XE, XF, XG, arc int64
	var ard, XH, XI, are, XJ, XK, arf, arg, dE, wT, dF, i6, i7, am, f6, an int64
	var f7, qp, ao, wU, qq, me, mf, wV, XL, f8, XM, f9, XN, mg, XO, mh int64
	var XP, XQ, mi, arh, XR, wW, wX, XS, XT, XU, XV, XW, XX, XY, ari, XZ int64
	var X0, mj, arj, X1, X2, ark, X3, X4, X5, arl, X6, X7, X8, arm, arn, X9 int64
	var Ya, aro, Yb, Yc, arp, arq, dG, wY, dH, i8, i9, ap, ga, aq, gb, qr int64
	var ar, wZ, qs, mk, ml, w0, Yd, gc, Ye, gd, Yf, mm, Yg, mn, Yh, Yi int64
	var mo, arr, Yj, w1, w2, Yk, Yl, Ym, Yn, Yo, Yp, Yq, ars, Yr, Ys, mp int64
	var art, Yt, Yu, aru, Yv, Yw, Yx, arv, Yy, Yz, YA, arw, arx, YB, YC, ary int64
	var YD, YE, arz, arA, dI, w3, dJ, ja, jb, as, ge, at, gf, qt, au, w4 int64
	var qu, mq, mr, w5, YF, gg, YG, gh, YH, ms, YI, mt, YJ, YK, mu, arB int64
	var YL, w6, w7, YM, YN, YO, YP, YQ, YR, YS, arC, YT, YU, mv, arD, YV int64
	var YW, arE, YX, YY, YZ, arF, Y0, Y1, Y2, arG, arH, Y3, Y4, arI, Y5, Y6 int64
	var arJ, arK, dK, w8, dL, jc, jd, av, gi, aw, gj, qv, ax, w9, qw, mw int64
	var mx, xa, Y7, gk, Y8, gl, Y9, my, Za, mz, Zb, Zc, mA, arL, Zd, xb int64
	var xc, Ze, Zf, Zg, Zh, Zi, Zj, Zk, arM, Zl, Zm, mB, arN, Zn, Zo, arO int64
	var Zp, Zq, Zr, arP, Zs, Zt, Zu, arQ, arR, Zv, Zw, arS, Zx, Zy, arT, arU int64
	var dM, xd, dN, je, jf, ay, gm, az, gn, qx, aA, xe, qy, mC, mD, xf int64
	var Zz, gp, ZA, gq, ZB, mE, ZC, mF, ZD, ZE, mG, arV, ZF, xg, xh, ZG int64
	var ZH, ZI, ZJ, ZK, ZL, ZM, arW, ZN, ZO, mH, arX, ZP, ZQ, arY, ZR, ZS int64
	var ZT, arZ, ZU, ZV, ZW, ar0, ar1, ZX, ZY, ar2, ZZ, Z0, ar3, ar4, dO, xi int64
	var dP, jg, jh, aB, gr, aC, gs, qz, aD, xj, qA, mI, mJ, xk, Z1, gt int64
	var Z2, gu, Z3, mK, Z4, mL, Z5, Z6, mM, ar5, Z7, xl, xm, Z8, Z9, aaa int64
	var aab, aac, aad, aae, ar6, aaf, aag, mN, ar7, aah, aai, ar8, aaj, aak, aal, ar9 int64
	var aam, aan, aao, asa, asb, aap, aaq, asc, aar, aas, asd, ase, dQ, xn, dR, ji int64
	var jj, aE, gv, aF, gw, qB, aG, xo, qC, mO, mP, xp, aat, gx, aau, gy int64
	var aav, mQ, aaw, mR, aax, aay, mS, asf, aaz, xq, xr, aaA, aaB, aaC, aaD, aaE int64
	var aaF, aaG, asg, aaH, aaI, mT, ash, aaJ, aaK, asi, aaL, aaM, aaN, asj, aaO, aaP int64
	var aaQ, ask, asl, aaR, aaS, asm, aaT, aaU, asn, aso, dS, xs, dT, jk, jl, aH int64
	var gz, aI, gA, qD, aJ, xt, qE, mU, mV, xu, aaV, gB, aaW, gC, aaX, mW int64
	var aaY, mX, aaZ, aa0, mY, asp, aa1, xv, xw, aa2, aa3, aa4, aa5, aa6, aa7, aa8 int64
	var asq, aa9, aba, mZ, asr, abb, abc, ass, abd, abe, abf, ast, abg, abh, abi, asu int64
	var asv, abj, abk, asw, abl, abm, asx, asy, dU, xx, dV, jm, jn, aK, gD, aL int64
	var gE, qF, aM, xy, qG, m0, m1, xz, abn, gF, abo, gG, abp, m2, abq, m3 int64
	var abr, abs, m4, asz, abt, xA, xB, abu, abv, abw, abx, aby, abz, abA, asA, abB int64
	var abC, m5, asB, abD, abE, asC, abF, abG, abH, asD, abI, abJ, abK, asE, asF, abL int64
	var abM, asG, abN, abO, asH, asI, dW, xC, dX, jo, jp, aN, gH, aO, gI, qH int64
	var aP, xD, qI, m6, m7, xE, abP, gJ, abQ, gK, abR, m8, abS, m9, abT, abU int64
	var na, asJ, abV, xF, xG, abW, abX, abY, abZ, ab0, ab1, ab2, asK, ab3, ab4, nb int64
	var asL, ab5, ab6, asM, ab7, ab8, ab9, asN, aca, acb, acc, asO, asP, acd, ace, asQ int64
	var acf, acg, asR, asS, dY, xH, dZ, jq, jr, aQ, gL, aR, gM, qJ, aS, xI int64
	var qK, nc, nd, xJ, ach, gN, aci, gO, acj, ne, ack, nf, acl, acm, ng, asT int64
	var acn, xK, xL, aco, acp, acq, acr, acs, act, acu, asU, acv, acw, nh, asV, acx int64
	var acy, asW, acz, acA, acB, asX, acC, acD, acE, asY, asZ, acF, acG, as0, acH, acI int64
	var as1, as2, d0, xM, d1, js, jt, aT, gP, aU, gQ, qL, aV, xN, qM, ni int64
	var nj, xO, acJ, gR, acK, gS, acL, nk, acM, nl, acN, acO, nm, as3, acP, xP int64
	var xQ, acQ, acR, acS, acT, acU, acV, acW, as4, acX, acY, nn, as5, acZ, ac0, as6 int64
	var ac1, ac2, ac3, as7, ac4, ac5, ac6, as8, as9, ac7, ac8, ata, ac9, ada, atb, atc int64
	var d2, xR, d3, ju, jv, aW, gT, aX, gU, qN, aY, xS, qO, no, np, xT int64
	var adb, gV, adc, gW, add, nq, ade, nr, adf, adg, ns, atd, adh, xU, xV, adi int64
	var adj, adk, adl, adm, adn, ado, ate, adp, adq, nt, atf, adr, ads, atg, adt, adu int64
	var adv, ath, adw, adx, ady, ati, atj, adz, adA, atk, adB, adC, atl, atm, d4, xW int64
	var d5, jw, jx, aZ, gX, a0, gY, qP, a1, xX, qQ, nu, nv, xY, adD, gZ int64
	var adE, g0, adF, nw, adG, nx, adH, adI, ny, atn, adJ, xZ, x0, adK, adL, adM int64
	var adN, adO, adP, adQ, ato, adR, adS, nz, atp, adT, adU, atq, adV, adW, adX, atr int64
	var adY, adZ, ad0, ats, att, ad1, ad2, atu, ad3, ad4, atv, atw, d6, x1, d7, jy int64
	var jz, a2, g1, a3, g2, qR, a4, x2, qS, nA, nB, x3, ad5, g3, ad6, g4 int64
	var ad7, nC, ad8, nD, ad9, aea, nE, atx, aeb, x4, x5, aec, aed, aee, aef, aeg int64
	var aeh, aei, aty, aej, aek, nF, atz, ael, aem, atA, aen, aeo, aep, atB, aeq, aer int64
	var aes, atC, atD, aet, aeu, atE, aev, aew, atF, atG, d8, x6, d9, jA, jB, a5 int64
	var g5, a6, g6, qT, a7, x7, qU, nG, nH, x8, aex, g7, aey, g8, aez, nI int64
	var aeA, nJ, aeB, aeC, nK, atH, aeD, x9, ya, aeE, aeF, aeG, aeH, aeI, aeJ, aeK int64
	var atI, aeL, aeM, nL, atJ, aeN, aeO, atK, aeP, aeQ, aeR, atL, aeS, aeT, aeU, atM int64
	var atN, aeV, aeW, atO, aeX, aeY, atP, atQ, ea, yb, eb, jC, jD, a8, g9, a9 int64
	var ha, qV, ba, yc, qW, nM, nN, yd, aeZ, hb, ae0, hc, ae1, nO, ae2, nP int64
	var ae3, ae4, nQ, atR, ae5, ye, yf, ae6, ae7, ae8, ae9, afa, afb, afc, atS, afd int64
	var afe, nR, atT, aff, afg, atU, afh, afi, afj, atV, afk, afl, afm, atW, atX, afn int64
	var afo, atY, afp, afq, atZ, at0, ec, yg, ed, jE, jF, bb, hd, bc, he, qX int64
	var bd, yh, qY, nS, nT, yi, afr, hf, afs, hg, aft, nU, afu, nV, afv, afw int64
	var nW, at1, afx, yj, yk, afy, afz, afA, afB, afC, afD, afE, at2, afF, afG, nX int64
	var at3, afH, afI, at4, afJ, afK, afL, at5, afM, afN, afO, at6, at7, afP, afQ, at8 int64
	var afR, afS, at9, aua, ee, yl, ef, jG, jH, be, hh, bf, hi, qZ, bg, ym int64
	var q0, nY, nZ, yn, afT, hj, afU, hk, afV, n0, afW, n1, afX, afY, n2, aub int64
	var afZ, yo, yp, af0, af1, af2, af3, af4, af5, af6, auc, af7, af8, n3, aud, af9 int64
	var aga, aue, agb, agc, agd, auf, age, agf, agg, aug, auh, agh, agi, aui, agj, agk int64
	var auj, auk, eg, yq, eh, jI, jJ, bh, hl, bi, hm, q1, bj, yr, q2, n4 int64
	var n5, ys, agl, hn, agm, ho, agn, n6, ago, n7, agp, agq, n8, aul, agr, yt int64
	var yu, ags, agt, agu, agv, agw, agx, agy, aum, agz, agA, n9, aun, agB, agC, auo int64
	var agD, agE, agF, aup, agG, agH, agI, auq, aur, agJ, agK, aus, agL, agM, aut, auu int64
	var ei, yv, ej, jK, jL, bk, hp, bl, hq, q3, bm, yw, q4, oa, ob, yx int64
	var agN, hr, agO, hs, agP, oc, agQ, od, agR, agS, oe, auv, agT, yy, yz, agU int64
	var agV, agW, agX, agY, agZ, ag0, auw, ag1, ag2, of, aux, ag3, ag4, auy, ag5, ag6 int64
	var ag7, auz, ag8, ag9, aha, auA, auB, ahb, ahc, auC, ahd, ahe, auD, auE, ek, yA int64
	var el, jM, jN, bn, ht, bo, hu, q5, bp, yB, q6, og, oh, yC, ahf, hv int64
	var ahg, hw, ahh, oi, ahi, oj, ahj, ahk, ok, auF, ahl, yD, yE, ahm, ahn, aho int64
	var ahp, ahq, ahr, ahs, auG, aht, ahu, ol, auH, ahv, ahw, auI, ahx, ahy, ahz, auJ int64
	var ahA, ahB, ahC, auK, auL, ahD, ahE, auM, ahF, ahG, auN, auO, em, yF, en, jO int64
	var jP, bq, hx, br, hy, q7, bs, yG, q8, om, on, yH, ahH, hz, ahI, hA int64
	var ahJ, oo, ahK, op, ahL, ahM, oq, auP, ahN, yI, yJ, ahO, ahP, ahQ, ahR, ahS int64
	var ahT, ahU, auQ, ahV, ahW, or, auR, ahX, ahY, auS, ahZ, ah0, ah1, auT, ah2, ah3 int64
	var ah4, auU, auV, ah5, ah6, auW, ah7, ah8, auX, auY, eo, yK, ep, jQ, jR, bt int64
	var hB, bu, hC, q9, bv, yL, ra, os, ot, yM, ah9, hD, aia, hE, aib, ou int64
	var aic, ov, aid, aie, ow, auZ, aif, yN, yO, aig, aih, aii, aij, aik, ail, aim int64
	var au0, ain, aio, ox, au1, aip, aiq, au2, air, ais, ait, au3, aiu, aiv, aiw, au4 int64
	var au5, aix, aiy, au6, aiz, aiA, au7, au8, eq, yP, er, jS, jT, bw, hF, bx int64
	var hG, rb, by, yQ, rc, oy, oz, yR, aiB, hH, aiC, hI, aiD, oA, aiE, oB int64
	var aiF, aiG, oC, au9, aiH, yS, yT, aiI, aiJ, aiK, aiL, aiM, aiN, aiO, ava, aiP int64
	var aiQ, oD, avb, aiR, aiS, avc, aiT, aiU, aiV, avd, aiW, aiX, aiY, ave, avf, aiZ int64
	var ai0, avg, ai1, ai2, avh, avi, es, yU, et, jU, jV, bz, hJ, bA, hK, rd int64
	var bB, yV, re, oE, oF, yW, ai3, hL, ai4, hM, ai5, oG, ai6, oH, ai7, ai8 int64
	var oI, avj, ai9, yX, yY, aja, ajb, ajc, ajd, aje, ajf, ajg, avk, ajh, aji, oJ int64
	var avl, ajj, ajk, avm, ajl, ajm, ajn, avn, ajo, ajp, ajq, avo, avp, ajr, ajs, avq int64
	var ajt, aju, avr, avs, eu, yZ, ev, jW, jX, bC, hN, bD, hO, rf, bE, y0 int64
	var rg, oK, oL, y1, ajv, hP, ajw, hQ, ajx, oM, ajy, oN, ajz, ajA, oO, avt int64
	var ajB, y2, y3, ajC, ajD, ajE, ajF, ajG, ajH, ajI, avu, ajJ, ajK, oP, avv, ajL int64
	var ajM, avw, ajN, ajO, ajP, avx, ajQ, ajR, ajS, avy, avz, ajT, ajU, avA, ajV, ajW int64
	var avB, avC, ew, y4, ex, jY, jZ, bF, hR, bG, hS, rh, bH, y5, ri, oQ int64
	var oR, y6, ajX, hT, ajY, hU, ajZ, oS, aj0, oT, aj1, aj2, oU, avD, aj3, y7 int64
	var y8, aj4, aj5, aj6, aj7, aj8, aj9, aka, avE, akb, akc, oV, avF, akd, ake, avG int64
	var akf, akg, akh, avH, aki, akj, akk, avI, avJ, akl, akm, avK, akn, ako, avL, avM int64
	var ey, y9, ez, j0, j1, bI, hV, bJ, hW, rj, bK, za, rk, oW, oX, zb int64
	var akp, hX, akq, hY, akr, oY, aks, oZ, akt, aku, o0, avN, akv, zc, zd, akw int64
	var akx, aky, akz, akA, akB, akC, avO, akD, akE, o1, avP, akF, akG, avQ, akH, akI int64
	var akJ, avR, akK, akL, akM, avS, avT, akN, akO, avU, akP, akQ, avV, avW, eA, ze int64
	var eB, j2, j3, bL, hZ, bM, h0, rl, bN, zf, rm, o2, o3, zg, akR, h1 int64
	var akS, h2, akT, o4, akU, o5, akV, akW, o6, avX, akX, zh, zi, akY, akZ, ak0 int64
	var ak1, ak2, ak3, ak4, avY, ak5, ak6, o7, avZ, ak7, ak8, av0, ak9, ala, alb, av1 int64
	var alc, ald, ale, av2, av3, alf, alg, av4, alh, ali, av5, av6, eC, zj, eD, j4 int64
	var j5, bO, h3, bP, h4, rn, bQ, zk, ro, o8, o9, zl, alj, h5, alk, h6 int64
	var all, pa, alm, pb, aln, alo, pc, av7, alp, zm, zn, alq, alr, als, alt, alu int64
	var alv, alw, av8, alx, aly, pd, av9, alz, alA, awa, alB, alC, alD, awb, alE, alF int64
	var alG, awc, awd, alH, alI, awe, alJ, alK, awf, awg, eE, zo, eF, j6, j7, bR int64
	var h7, bS, h8, rp, bT, zp, rq, pe, pf, zq, alL, h9, alM, ia, alN, pg int64
	var alO, ph, alP, alQ, pi, awh, alR, zr, zs, alS, alT, alU, alV, alW, alX, alY int64
	var awi, alZ, al0, pj, awj, al1, al2, awk, al3, al4, al5, awl, al6, al7, al8, awm int64
	var awn, al9, ama, awo, amb, amc, awp, awq, eG, zt, eH, j8, j9, bU, ib, bV int64
	var ic, rr, bW, zu, rs, pk, pl, zv, amd, id, ame, ie, amf, pm, amg, pn int64
	var amh, ami, po, awr, amj, zw, zx, amk, aml, amm, amn, amo, amp, amq, aws, amr int64
	var ams, pp, awt, amt, amu, awu, amv, amw, amx, awv, amy, amz, amA, aww, awx, amB int64
	var amC, awy, amD, amE, awz, awA, eI, zy, eJ, ka, kb, bX, ig, bY, ih, rt int64
	var bZ, zz, ru, pq, pr, zA, amF, ii, amG, ij, amH, ps, amI, pt, amJ, amK int64
	var pu, awB, amL, zB, zC, amM, amN, amO, amP, amQ, amR, amS, awC, amT, amU, pv int64
	var awD, amV, amW, awE, amX, amY, amZ, awF, am0, am1, am2, awG, awH, am3, am4, awI int64
	var am5, am6, awJ, awK, eK, zD, eL, kc, kd, b0, ik, b1, il, rv, b2, zE int64
	var rw, pw, px, zF, am7, im, am8, in, am9, py, ana, pz, anb, anc, pA, awL int64
	var and, zG, zH, ane, anf, ang, anh, ani, anj, ank, awM, anl, anm, pB, awN, ann int64
	var ano, awO, anp, anq, anr, awP, ans, ant, anu, awQ, awR, anv, anw, awS, anx, anz int64
	var awT, awU, eM, zI, eN, ke, kf, b3, io, b4, ip, rx, b5, zJ, ry, pC int64
	var pD, zK, anA, iq, anB, ir, anC, pE, anD, pF, anE, anF, pG, awV, anG, zL int64
	var zM, anH, anI, anJ, anK, anL, anM, anN, awW, anO, anP, pH, awX, anQ, anR, awY int64
	var anS, anT, anU, awZ, anV, anW, anX, aw0, aw1, anY, anZ, aw2, an0, an1, aw3, aw4 int64
	an2 = m.G0
	b = an2 - 144
	m.G0 = b
	zN = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	b6 = 1
	c0 = base.I64_extend_i32_s(zN << (uint(b6) % 32))
	vh = base.I64_extend_i32_s(zN)
	zO = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	c1 = base.I64_extend_i32_s(zO)
	zP = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	is = base.I64_extend_i32_s(zP << (uint(b6) % 32))
	rz = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	it = base.I64_extend_i32_s(rz << (uint(b6) % 32))
	zQ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c = base.I64_extend_i32_s(zQ << (uint(b6) % 32))
	rA = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	eO = base.I64_extend_i32_s(rA)
	zR = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = base.I64_extend_i32_s(zR << (uint(b6) % 32))
	zS = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	zT = 19
	eP = base.I64_extend_i32_s(zS * zT)
	pL = base.I64_extend_i32_s(zS)
	zU = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	rB = 38
	e = base.I64_extend_i32_s(zU * rB)
	rC = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	vi = base.I64_extend_i32_s(rC << (uint(b6) % 32))
	pM = base.I64_extend_i32_s(rz)
	kg = base.I64_extend_i32_s(zP)
	kh = base.I64_extend_i32_s(rC * rB)
	vj = base.I64_extend_i32_s(rC)
	OJ = c*c0 + kg*kg + d*c1 + kh*vj + eP*base.I64_extend_i32_s(rA<<(uint(b6)%32)) + e*it
	eQ = 33554432
	OK = OJ + eQ
	eR = 26
	OL = c*c1 + is*vh + pM*d + eP*vi + e*eO + OK>>(uint(eR)%64)
	ki = 16777216
	OM = OL + ki
	kj = 25
	ON = c0*vh + c1*is + it*c + eO*d + eP*pL + e*vi + OM>>(uint(kj)%64)
	OO = ON + eQ
	kk = 4227858432
	an3 = ON - OO&kk
	*(*uint32)(unsafe.Add(a, uint32(b+120))) = uint32(an3)
	OP = base.I64_extend_i32_s(zQ)
	vk = base.I64_extend_i32_s(rA * zT)
	vl = base.I64_extend_i32_s(zO << (uint(b6) % 32))
	OQ = base.I64_extend_i32_s(zR)
	OR = base.I64_extend_i32_s(rz*rB)*pM + OQ*OQ + vk*vl + c0*kh + eP*is + c*e
	OS = OR + eQ
	OT = it*vk + d*OP + c1*kh + eP*c0 + e*kg + OS>>(uint(eR)%64)
	OU = OT + ki
	OV = d*kg + c*OP + vk*eO + it*kh + eP*vl + e*c0 + OU>>(uint(kj)%64)
	OW = OV + eQ
	an4 = OV - OW&kk
	*(*uint32)(unsafe.Add(a, uint32(b+104))) = uint32(an4)
	OX = is*pM + c1*c0 + c*eO + d*vj + e*pL + OO>>(uint(eR)%64)
	OY = OX + ki
	kl = 4261412864
	an5 = OX - OY&kl
	*(*uint32)(unsafe.Add(a, uint32(b+124))) = uint32(an5)
	OZ = d*vh + c*kg + eO*kh + eP*it + e*c1 + OW>>(uint(eR)%64)
	O0 = OZ + ki
	an6 = OZ - O0&kl
	*(*uint32)(unsafe.Add(a, uint32(b+108))) = uint32(an6)
	O1 = base.I64_extend_i32_s(zU)
	O2 = eO*is + c1*c1 + c0*it + c*vi + d*pL + e*O1 + OY>>(uint(kj)%64)
	O3 = O2 + eQ
	an7 = O2 - O3&kk
	*(*uint32)(unsafe.Add(a, uint32(b+128))) = uint32(an7)
	O4 = -67108864
	O5 = OJ - OK&O4 + O0>>(uint(kj)%64)
	O6 = O5 + eQ
	an8 = OL - OM&kl + int64(uint64(O6)>>(uint(eR)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+116))) = uint32(an8)
	an9 = O5 - O6&kk
	*(*uint32)(unsafe.Add(a, uint32(b+112))) = uint32(an9)
	O7 = c0*eO + pM*vl + is*vj + c*pL + d*O1 + O3>>(uint(eR)%64)
	O8 = O7 + ki
	aoa = O7 - O8&kl
	*(*uint32)(unsafe.Add(a, uint32(b+132))) = uint32(aoa)
	O9 = OR - OS&O4 + O8>>(uint(kj)%64)*19
	Pa = O9 + eQ
	aob = OT - OU&kl + int64(uint64(Pa)>>(uint(eR)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+100))) = uint32(aob)
	aoc = O9 - Pa&kk
	*(*uint32)(unsafe.Add(a, uint32(b+96))) = uint32(aoc)
	zV = *(*int32)(unsafe.Add(a, uint32(b+108)))
	b7 = 1
	c2 = base.I64_extend_i32_s(zV << (uint(b7) % 32))
	vm = base.I64_extend_i32_s(zV)
	zW = *(*int32)(unsafe.Add(a, uint32(b+112)))
	c3 = base.I64_extend_i32_s(zW)
	zX = *(*int32)(unsafe.Add(a, uint32(b+104)))
	iu = base.I64_extend_i32_s(zX << (uint(b7) % 32))
	rD = *(*int32)(unsafe.Add(a, uint32(b+116)))
	iv = base.I64_extend_i32_s(rD << (uint(b7) % 32))
	zY = *(*int32)(unsafe.Add(a, uint32(b+100)))
	f = base.I64_extend_i32_s(zY << (uint(b7) % 32))
	rE = *(*int32)(unsafe.Add(a, uint32(b+120)))
	eS = base.I64_extend_i32_s(rE)
	zZ = *(*int32)(unsafe.Add(a, uint32(b+96)))
	g = base.I64_extend_i32_s(zZ << (uint(b7) % 32))
	z0 = *(*int32)(unsafe.Add(a, uint32(b+128)))
	z1 = 19
	eT = base.I64_extend_i32_s(z0 * z1)
	pN = base.I64_extend_i32_s(z0)
	z2 = *(*int32)(unsafe.Add(a, uint32(b+132)))
	rF = 38
	h = base.I64_extend_i32_s(z2 * rF)
	rG = *(*int32)(unsafe.Add(a, uint32(b+124)))
	vn = base.I64_extend_i32_s(rG << (uint(b7) % 32))
	pO = base.I64_extend_i32_s(rD)
	km = base.I64_extend_i32_s(zX)
	kn = base.I64_extend_i32_s(rG * rF)
	vo = base.I64_extend_i32_s(rG)
	Pb = f*c2 + km*km + g*c3 + kn*vo + eT*base.I64_extend_i32_s(rE<<(uint(b7)%32)) + h*iv
	eU = 33554432
	Pc = Pb + eU
	eV = 26
	Pd = f*c3 + iu*vm + pO*g + eT*vn + h*eS + Pc>>(uint(eV)%64)
	ko = 16777216
	Pe = Pd + ko
	kp = 25
	Pf = c2*vm + c3*iu + iv*f + eS*g + eT*pN + h*vn + Pe>>(uint(kp)%64)
	Pg = Pf + eU
	kq = 4227858432
	aod = Pf - Pg&kq
	*(*uint32)(unsafe.Add(a, uint32(b+72))) = uint32(aod)
	Ph = base.I64_extend_i32_s(zY)
	vp = base.I64_extend_i32_s(rE * z1)
	vq = base.I64_extend_i32_s(zW << (uint(b7) % 32))
	Pi = base.I64_extend_i32_s(zZ)
	Pj = base.I64_extend_i32_s(rD*rF)*pO + Pi*Pi + vp*vq + c2*kn + eT*iu + f*h
	Pk = Pj + eU
	Pl = iv*vp + g*Ph + c3*kn + eT*c2 + h*km + Pk>>(uint(eV)%64)
	Pm = Pl + ko
	Pn = g*km + f*Ph + vp*eS + iv*kn + eT*vq + h*c2 + Pm>>(uint(kp)%64)
	Po = Pn + eU
	aoe = Pn - Po&kq
	*(*uint32)(unsafe.Add(a, uint32(b+56))) = uint32(aoe)
	Pp = iu*pO + c3*c2 + f*eS + g*vo + h*pN + Pg>>(uint(eV)%64)
	Pq = Pp + ko
	kr = 4261412864
	aof = Pp - Pq&kr
	*(*uint32)(unsafe.Add(a, uint32(b+76))) = uint32(aof)
	Pr = g*vm + f*km + eS*kn + eT*iv + h*c3 + Po>>(uint(eV)%64)
	Ps = Pr + ko
	aog = Pr - Ps&kr
	*(*uint32)(unsafe.Add(a, uint32(b+60))) = uint32(aog)
	Pt = base.I64_extend_i32_s(z2)
	Pu = eS*iu + c3*c3 + c2*iv + f*vn + g*pN + h*Pt + Pq>>(uint(kp)%64)
	Pv = Pu + eU
	aoh = Pu - Pv&kq
	*(*uint32)(unsafe.Add(a, uint32(b+80))) = uint32(aoh)
	Pw = -67108864
	Px = Pb - Pc&Pw + Ps>>(uint(kp)%64)
	Py = Px + eU
	aoi = Pd - Pe&kr + int64(uint64(Py)>>(uint(eV)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+68))) = uint32(aoi)
	aoj = Px - Py&kq
	*(*uint32)(unsafe.Add(a, uint32(b+64))) = uint32(aoj)
	Pz = c2*eS + pO*vq + iu*vo + f*pN + g*Pt + Pv>>(uint(eV)%64)
	PA = Pz + ko
	aok = Pz - PA&kr
	*(*uint32)(unsafe.Add(a, uint32(b+84))) = uint32(aok)
	PB = Pj - Pk&Pw + PA>>(uint(kp)%64)*19
	PC = PB + eU
	aol = Pl - Pm&kr + int64(uint64(PC)>>(uint(eV)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+52))) = uint32(aol)
	aom = PB - PC&kq
	*(*uint32)(unsafe.Add(a, uint32(b+48))) = uint32(aom)
	z3 = b + 48
	z4 = b + 72
	z5 = b + 60
	z6 = *(*int32)(unsafe.Add(a, uint32(z5)))
	b8 = 1
	c4 = base.I64_extend_i32_s(z6 << (uint(b8) % 32))
	vr = base.I64_extend_i32_s(z6)
	z7 = b + 64
	z8 = *(*int32)(unsafe.Add(a, uint32(z7)))
	c5 = base.I64_extend_i32_s(z8)
	z9 = b + 56
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)))
	iw = base.I64_extend_i32_s(Aa << (uint(b8) % 32))
	Ab = b + 68
	rH = *(*int32)(unsafe.Add(a, uint32(Ab)))
	ix = base.I64_extend_i32_s(rH << (uint(b8) % 32))
	Ac = b + 52
	Ad = *(*int32)(unsafe.Add(a, uint32(Ac)))
	i = base.I64_extend_i32_s(Ad << (uint(b8) % 32))
	rI = *(*int32)(unsafe.Add(a, uint32(z4)))
	eW = base.I64_extend_i32_s(rI)
	Ae = *(*int32)(unsafe.Add(a, uint32(z3)))
	j = base.I64_extend_i32_s(Ae << (uint(b8) % 32))
	Af = b + 80
	Ag = *(*int32)(unsafe.Add(a, uint32(Af)))
	Ah = 19
	eX = base.I64_extend_i32_s(Ag * Ah)
	pP = base.I64_extend_i32_s(Ag)
	Ai = b + 84
	Aj = *(*int32)(unsafe.Add(a, uint32(Ai)))
	rJ = 38
	k = base.I64_extend_i32_s(Aj * rJ)
	Ak = b + 76
	rK = *(*int32)(unsafe.Add(a, uint32(Ak)))
	vs = base.I64_extend_i32_s(rK << (uint(b8) % 32))
	pQ = base.I64_extend_i32_s(rH)
	ks = base.I64_extend_i32_s(Aa)
	kt = base.I64_extend_i32_s(rK * rJ)
	vt = base.I64_extend_i32_s(rK)
	PD = i*c4 + ks*ks + j*c5 + kt*vt + eX*base.I64_extend_i32_s(rI<<(uint(b8)%32)) + k*ix
	eY = 33554432
	PE = PD + eY
	eZ = 26
	PF = i*c5 + iw*vr + pQ*j + eX*vs + k*eW + PE>>(uint(eZ)%64)
	ku = 16777216
	PG = PF + ku
	kv = 25
	PH = c4*vr + c5*iw + ix*i + eW*j + eX*pP + k*vs + PG>>(uint(kv)%64)
	PI = PH + eY
	kw = 4227858432
	aon = PH - PI&kw
	*(*uint32)(unsafe.Add(a, uint32(z4))) = uint32(aon)
	PJ = base.I64_extend_i32_s(Ad)
	vu = base.I64_extend_i32_s(rI * Ah)
	vv = base.I64_extend_i32_s(z8 << (uint(b8) % 32))
	PK = base.I64_extend_i32_s(Ae)
	PL = base.I64_extend_i32_s(rH*rJ)*pQ + PK*PK + vu*vv + c4*kt + eX*iw + i*k
	PM = PL + eY
	PN = ix*vu + j*PJ + c5*kt + eX*c4 + k*ks + PM>>(uint(eZ)%64)
	PO = PN + ku
	PP = j*ks + i*PJ + vu*eW + ix*kt + eX*vv + k*c4 + PO>>(uint(kv)%64)
	PQ = PP + eY
	aoo = PP - PQ&kw
	*(*uint32)(unsafe.Add(a, uint32(z9))) = uint32(aoo)
	PR = iw*pQ + c5*c4 + i*eW + j*vt + k*pP + PI>>(uint(eZ)%64)
	PS = PR + ku
	kx = 4261412864
	aop = PR - PS&kx
	*(*uint32)(unsafe.Add(a, uint32(Ak))) = uint32(aop)
	PT = j*vr + i*ks + eW*kt + eX*ix + k*c5 + PQ>>(uint(eZ)%64)
	PU = PT + ku
	aoq = PT - PU&kx
	*(*uint32)(unsafe.Add(a, uint32(z5))) = uint32(aoq)
	PV = base.I64_extend_i32_s(Aj)
	PW = eW*iw + c5*c5 + c4*ix + i*vs + j*pP + k*PV + PS>>(uint(kv)%64)
	PX = PW + eY
	aor = PW - PX&kw
	*(*uint32)(unsafe.Add(a, uint32(Af))) = uint32(aor)
	PY = -67108864
	PZ = PD - PE&PY + PU>>(uint(kv)%64)
	P0 = PZ + eY
	aos = PF - PG&kx + int64(uint64(P0)>>(uint(eZ)%64))
	*(*uint32)(unsafe.Add(a, uint32(Ab))) = uint32(aos)
	aot = PZ - P0&kw
	*(*uint32)(unsafe.Add(a, uint32(z7))) = uint32(aot)
	P1 = c4*eW + pQ*vv + iw*vt + i*pP + j*PV + PX>>(uint(eZ)%64)
	P2 = P1 + ku
	aou = P1 - P2&kx
	*(*uint32)(unsafe.Add(a, uint32(Ai))) = uint32(aou)
	P3 = PL - PM&PY + P2>>(uint(kv)%64)*19
	P4 = P3 + eY
	aov = PN - PO&kx + int64(uint64(P4)>>(uint(eZ)%64))
	*(*uint32)(unsafe.Add(a, uint32(Ac))) = uint32(aov)
	aow = P3 - P4&kw
	*(*uint32)(unsafe.Add(a, uint32(z3))) = uint32(aow)
	rL = b + 48
	Fn27416(m, rL, l1, rL)
	a = m.M
	pI = b + 96
	Fn27416(m, pI, pI, rL)
	a = m.M
	Al = b + 120
	Am = b + 108
	An = *(*int32)(unsafe.Add(a, uint32(Am)))
	b9 = 1
	c6 = base.I64_extend_i32_s(An << (uint(b9) % 32))
	vw = base.I64_extend_i32_s(An)
	Ao = b + 112
	Ap = *(*int32)(unsafe.Add(a, uint32(Ao)))
	c7 = base.I64_extend_i32_s(Ap)
	Aq = b + 104
	Ar = *(*int32)(unsafe.Add(a, uint32(Aq)))
	iy = base.I64_extend_i32_s(Ar << (uint(b9) % 32))
	As = b + 116
	rM = *(*int32)(unsafe.Add(a, uint32(As)))
	iz = base.I64_extend_i32_s(rM << (uint(b9) % 32))
	At = b + 100
	Au = *(*int32)(unsafe.Add(a, uint32(At)))
	l = base.I64_extend_i32_s(Au << (uint(b9) % 32))
	rN = *(*int32)(unsafe.Add(a, uint32(Al)))
	e0 = base.I64_extend_i32_s(rN)
	Av = *(*int32)(unsafe.Add(a, uint32(pI)))
	n = base.I64_extend_i32_s(Av << (uint(b9) % 32))
	Aw = b + 128
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)))
	Ay = 19
	e1 = base.I64_extend_i32_s(Ax * Ay)
	pR = base.I64_extend_i32_s(Ax)
	Az = b + 132
	AA = *(*int32)(unsafe.Add(a, uint32(Az)))
	rO = 38
	o = base.I64_extend_i32_s(AA * rO)
	AB = b + 124
	rP = *(*int32)(unsafe.Add(a, uint32(AB)))
	vx = base.I64_extend_i32_s(rP << (uint(b9) % 32))
	pS = base.I64_extend_i32_s(rM)
	ky = base.I64_extend_i32_s(Ar)
	kz = base.I64_extend_i32_s(rP * rO)
	vy = base.I64_extend_i32_s(rP)
	P5 = l*c6 + ky*ky + n*c7 + kz*vy + e1*base.I64_extend_i32_s(rN<<(uint(b9)%32)) + o*iz
	e2 = 33554432
	P6 = P5 + e2
	e3 = 26
	P7 = l*c7 + iy*vw + pS*n + e1*vx + o*e0 + P6>>(uint(e3)%64)
	kA = 16777216
	P8 = P7 + kA
	kB = 25
	P9 = c6*vw + c7*iy + iz*l + e0*n + e1*pR + o*vx + P8>>(uint(kB)%64)
	Qa = P9 + e2
	kC = 4227858432
	aox = P9 - Qa&kC
	*(*uint32)(unsafe.Add(a, uint32(Al))) = uint32(aox)
	Qb = base.I64_extend_i32_s(Au)
	vz = base.I64_extend_i32_s(rN * Ay)
	vA = base.I64_extend_i32_s(Ap << (uint(b9) % 32))
	Qc = base.I64_extend_i32_s(Av)
	Qd = base.I64_extend_i32_s(rM*rO)*pS + Qc*Qc + vz*vA + c6*kz + e1*iy + l*o
	Qe = Qd + e2
	Qf = iz*vz + n*Qb + c7*kz + e1*c6 + o*ky + Qe>>(uint(e3)%64)
	Qg = Qf + kA
	Qh = n*ky + l*Qb + vz*e0 + iz*kz + e1*vA + o*c6 + Qg>>(uint(kB)%64)
	Qi = Qh + e2
	aoy = Qh - Qi&kC
	*(*uint32)(unsafe.Add(a, uint32(Aq))) = uint32(aoy)
	Qj = iy*pS + c7*c6 + l*e0 + n*vy + o*pR + Qa>>(uint(e3)%64)
	Qk = Qj + kA
	kD = 4261412864
	aoz = Qj - Qk&kD
	*(*uint32)(unsafe.Add(a, uint32(AB))) = uint32(aoz)
	Ql = n*vw + l*ky + e0*kz + e1*iz + o*c7 + Qi>>(uint(e3)%64)
	Qm = Ql + kA
	aoA = Ql - Qm&kD
	*(*uint32)(unsafe.Add(a, uint32(Am))) = uint32(aoA)
	Qn = base.I64_extend_i32_s(AA)
	Qo = e0*iy + c7*c7 + c6*iz + l*vx + n*pR + o*Qn + Qk>>(uint(kB)%64)
	Qp = Qo + e2
	aoB = Qo - Qp&kC
	*(*uint32)(unsafe.Add(a, uint32(Aw))) = uint32(aoB)
	Qq = -67108864
	Qr = P5 - P6&Qq + Qm>>(uint(kB)%64)
	Qs = Qr + e2
	aoC = P7 - P8&kD + int64(uint64(Qs)>>(uint(e3)%64))
	*(*uint32)(unsafe.Add(a, uint32(As))) = uint32(aoC)
	aoD = Qr - Qs&kC
	*(*uint32)(unsafe.Add(a, uint32(Ao))) = uint32(aoD)
	Qt = c6*e0 + pS*vA + iy*vy + l*pR + n*Qn + Qp>>(uint(e3)%64)
	Qu = Qt + kA
	aoE = Qt - Qu&kD
	*(*uint32)(unsafe.Add(a, uint32(Az))) = uint32(aoE)
	Qv = Qd - Qe&Qq + Qu>>(uint(kB)%64)*19
	Qw = Qv + e2
	aoF = Qf - Qg&kD + int64(uint64(Qw)>>(uint(e3)%64))
	*(*uint32)(unsafe.Add(a, uint32(At))) = uint32(aoF)
	aoG = Qv - Qw&kC
	*(*uint32)(unsafe.Add(a, uint32(pI))) = uint32(aoG)
	rQ = b + 96
	AC = b + 48
	Fn27416(m, rQ, AC, rQ)
	a = m.M
	AD = *(*int32)(unsafe.Add(a, uint32(b+108)))
	ca = 1
	c8 = base.I64_extend_i32_s(AD << (uint(ca) % 32))
	vB = base.I64_extend_i32_s(AD)
	AE = *(*int32)(unsafe.Add(a, uint32(b+112)))
	c9 = base.I64_extend_i32_s(AE)
	AF = *(*int32)(unsafe.Add(a, uint32(b+104)))
	iA = base.I64_extend_i32_s(AF << (uint(ca) % 32))
	rR = *(*int32)(unsafe.Add(a, uint32(b+116)))
	iB = base.I64_extend_i32_s(rR << (uint(ca) % 32))
	AG = *(*int32)(unsafe.Add(a, uint32(b+100)))
	p = base.I64_extend_i32_s(AG << (uint(ca) % 32))
	rS = *(*int32)(unsafe.Add(a, uint32(b+120)))
	e4 = base.I64_extend_i32_s(rS)
	AH = *(*int32)(unsafe.Add(a, uint32(rQ)))
	q = base.I64_extend_i32_s(AH << (uint(ca) % 32))
	AI = *(*int32)(unsafe.Add(a, uint32(b+128)))
	AJ = 19
	e5 = base.I64_extend_i32_s(AI * AJ)
	pT = base.I64_extend_i32_s(AI)
	AK = *(*int32)(unsafe.Add(a, uint32(b+132)))
	rT = 38
	r = base.I64_extend_i32_s(AK * rT)
	rU = *(*int32)(unsafe.Add(a, uint32(b+124)))
	vC = base.I64_extend_i32_s(rU << (uint(ca) % 32))
	pU = base.I64_extend_i32_s(rR)
	kE = base.I64_extend_i32_s(AF)
	kF = base.I64_extend_i32_s(rU * rT)
	vD = base.I64_extend_i32_s(rU)
	Qx = p*c8 + kE*kE + q*c9 + kF*vD + e5*base.I64_extend_i32_s(rS<<(uint(ca)%32)) + r*iB
	e6 = 33554432
	Qy = Qx + e6
	e7 = 26
	Qz = p*c9 + iA*vB + pU*q + e5*vC + r*e4 + Qy>>(uint(e7)%64)
	kG = 16777216
	QA = Qz + kG
	kH = 25
	QB = c8*vB + c9*iA + iB*p + e4*q + e5*pT + r*vC + QA>>(uint(kH)%64)
	QC = QB + e6
	kI = 4227858432
	aoH = QB - QC&kI
	*(*uint32)(unsafe.Add(a, uint32(b+72))) = uint32(aoH)
	QD = base.I64_extend_i32_s(AG)
	vE = base.I64_extend_i32_s(rS * AJ)
	vF = base.I64_extend_i32_s(AE << (uint(ca) % 32))
	QE = base.I64_extend_i32_s(AH)
	QF = base.I64_extend_i32_s(rR*rT)*pU + QE*QE + vE*vF + c8*kF + e5*iA + p*r
	QG = QF + e6
	QH = iB*vE + q*QD + c9*kF + e5*c8 + r*kE + QG>>(uint(e7)%64)
	QI = QH + kG
	QJ = q*kE + p*QD + vE*e4 + iB*kF + e5*vF + r*c8 + QI>>(uint(kH)%64)
	QK = QJ + e6
	aoI = QJ - QK&kI
	*(*uint32)(unsafe.Add(a, uint32(b+56))) = uint32(aoI)
	QL = iA*pU + c9*c8 + p*e4 + q*vD + r*pT + QC>>(uint(e7)%64)
	QM = QL + kG
	kJ = 4261412864
	aoJ = QL - QM&kJ
	*(*uint32)(unsafe.Add(a, uint32(b+76))) = uint32(aoJ)
	QN = q*vB + p*kE + e4*kF + e5*iB + r*c9 + QK>>(uint(e7)%64)
	QO = QN + kG
	aoK = QN - QO&kJ
	*(*uint32)(unsafe.Add(a, uint32(b+60))) = uint32(aoK)
	QP = base.I64_extend_i32_s(AK)
	QQ = e4*iA + c9*c9 + c8*iB + p*vC + q*pT + r*QP + QM>>(uint(kH)%64)
	QR = QQ + e6
	aoL = QQ - QR&kI
	*(*uint32)(unsafe.Add(a, uint32(b+80))) = uint32(aoL)
	QS = -67108864
	QT = Qx - Qy&QS + QO>>(uint(kH)%64)
	QU = QT + e6
	aoM = Qz - QA&kJ + int64(uint64(QU)>>(uint(e7)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+68))) = uint32(aoM)
	aoN = QT - QU&kI
	*(*uint32)(unsafe.Add(a, uint32(b+64))) = uint32(aoN)
	QV = c8*e4 + pU*vF + iA*vD + p*pT + q*QP + QR>>(uint(e7)%64)
	QW = QV + kG
	aoO = QV - QW&kJ
	*(*uint32)(unsafe.Add(a, uint32(b+84))) = uint32(aoO)
	QX = QF - QG&QS + QW>>(uint(kH)%64)*19
	QY = QX + e6
	aoP = QH - QI&kJ + int64(uint64(QY)>>(uint(e7)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+52))) = uint32(aoP)
	aoQ = QX - QY&kI
	*(*uint32)(unsafe.Add(a, uint32(AC))) = uint32(aoQ)
	AL = b + 48
	AM = b + 72
	AN = b + 60
	AO = *(*int32)(unsafe.Add(a, uint32(AN)))
	cb = 1
	da = base.I64_extend_i32_s(AO << (uint(cb) % 32))
	vG = base.I64_extend_i32_s(AO)
	AP = b + 64
	AQ = *(*int32)(unsafe.Add(a, uint32(AP)))
	db = base.I64_extend_i32_s(AQ)
	AR = b + 56
	AS = *(*int32)(unsafe.Add(a, uint32(AR)))
	iC = base.I64_extend_i32_s(AS << (uint(cb) % 32))
	AT = b + 68
	rV = *(*int32)(unsafe.Add(a, uint32(AT)))
	iD = base.I64_extend_i32_s(rV << (uint(cb) % 32))
	AU = b + 52
	AV = *(*int32)(unsafe.Add(a, uint32(AU)))
	s = base.I64_extend_i32_s(AV << (uint(cb) % 32))
	rW = *(*int32)(unsafe.Add(a, uint32(AM)))
	e8 = base.I64_extend_i32_s(rW)
	AW = *(*int32)(unsafe.Add(a, uint32(AL)))
	t = base.I64_extend_i32_s(AW << (uint(cb) % 32))
	AX = b + 80
	AY = *(*int32)(unsafe.Add(a, uint32(AX)))
	AZ = 19
	e9 = base.I64_extend_i32_s(AY * AZ)
	pV = base.I64_extend_i32_s(AY)
	A0 = b + 84
	A1 = *(*int32)(unsafe.Add(a, uint32(A0)))
	rX = 38
	u = base.I64_extend_i32_s(A1 * rX)
	A2 = b + 76
	rY = *(*int32)(unsafe.Add(a, uint32(A2)))
	vH = base.I64_extend_i32_s(rY << (uint(cb) % 32))
	pW = base.I64_extend_i32_s(rV)
	kK = base.I64_extend_i32_s(AS)
	kL = base.I64_extend_i32_s(rY * rX)
	vI = base.I64_extend_i32_s(rY)
	QZ = s*da + kK*kK + t*db + kL*vI + e9*base.I64_extend_i32_s(rW<<(uint(cb)%32)) + u*iD
	fa = 33554432
	Q0 = QZ + fa
	fb = 26
	Q1 = s*db + iC*vG + pW*t + e9*vH + u*e8 + Q0>>(uint(fb)%64)
	kM = 16777216
	Q2 = Q1 + kM
	kN = 25
	Q3 = da*vG + db*iC + iD*s + e8*t + e9*pV + u*vH + Q2>>(uint(kN)%64)
	Q4 = Q3 + fa
	kO = 4227858432
	aoR = Q3 - Q4&kO
	*(*uint32)(unsafe.Add(a, uint32(AM))) = uint32(aoR)
	Q5 = base.I64_extend_i32_s(AV)
	vJ = base.I64_extend_i32_s(rW * AZ)
	vK = base.I64_extend_i32_s(AQ << (uint(cb) % 32))
	Q6 = base.I64_extend_i32_s(AW)
	Q7 = base.I64_extend_i32_s(rV*rX)*pW + Q6*Q6 + vJ*vK + da*kL + e9*iC + s*u
	Q8 = Q7 + fa
	Q9 = iD*vJ + t*Q5 + db*kL + e9*da + u*kK + Q8>>(uint(fb)%64)
	Ra = Q9 + kM
	Rb = t*kK + s*Q5 + vJ*e8 + iD*kL + e9*vK + u*da + Ra>>(uint(kN)%64)
	Rc = Rb + fa
	aoS = Rb - Rc&kO
	*(*uint32)(unsafe.Add(a, uint32(AR))) = uint32(aoS)
	Rd = iC*pW + db*da + s*e8 + t*vI + u*pV + Q4>>(uint(fb)%64)
	Re = Rd + kM
	kP = 4261412864
	aoT = Rd - Re&kP
	*(*uint32)(unsafe.Add(a, uint32(A2))) = uint32(aoT)
	Rf = t*vG + s*kK + e8*kL + e9*iD + u*db + Rc>>(uint(fb)%64)
	Rg = Rf + kM
	aoU = Rf - Rg&kP
	*(*uint32)(unsafe.Add(a, uint32(AN))) = uint32(aoU)
	Rh = base.I64_extend_i32_s(A1)
	Ri = e8*iC + db*db + da*iD + s*vH + t*pV + u*Rh + Re>>(uint(kN)%64)
	Rj = Ri + fa
	aoV = Ri - Rj&kO
	*(*uint32)(unsafe.Add(a, uint32(AX))) = uint32(aoV)
	Rk = -67108864
	Rl = QZ - Q0&Rk + Rg>>(uint(kN)%64)
	Rm = Rl + fa
	aoW = Q1 - Q2&kP + int64(uint64(Rm)>>(uint(fb)%64))
	*(*uint32)(unsafe.Add(a, uint32(AT))) = uint32(aoW)
	aoX = Rl - Rm&kO
	*(*uint32)(unsafe.Add(a, uint32(AP))) = uint32(aoX)
	Rn = da*e8 + pW*vK + iC*vI + s*pV + t*Rh + Rj>>(uint(fb)%64)
	Ro = Rn + kM
	aoY = Rn - Ro&kP
	*(*uint32)(unsafe.Add(a, uint32(A0))) = uint32(aoY)
	Rp = Q7 - Q8&Rk + Ro>>(uint(kN)%64)*19
	Rq = Rp + fa
	aoZ = Q9 - Ra&kP + int64(uint64(Rq)>>(uint(fb)%64))
	*(*uint32)(unsafe.Add(a, uint32(AU))) = uint32(aoZ)
	ao0 = Rp - Rq&kO
	*(*uint32)(unsafe.Add(a, uint32(AL))) = uint32(ao0)
	A3 = b + 48
	A4 = b + 72
	A5 = b + 60
	A6 = *(*int32)(unsafe.Add(a, uint32(A5)))
	cc = 1
	dc = base.I64_extend_i32_s(A6 << (uint(cc) % 32))
	vL = base.I64_extend_i32_s(A6)
	A7 = b + 64
	A8 = *(*int32)(unsafe.Add(a, uint32(A7)))
	dd = base.I64_extend_i32_s(A8)
	A9 = b + 56
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)))
	iE = base.I64_extend_i32_s(Ba << (uint(cc) % 32))
	Bb = b + 68
	rZ = *(*int32)(unsafe.Add(a, uint32(Bb)))
	iF = base.I64_extend_i32_s(rZ << (uint(cc) % 32))
	Bc = b + 52
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)))
	v = base.I64_extend_i32_s(Bd << (uint(cc) % 32))
	r0 = *(*int32)(unsafe.Add(a, uint32(A4)))
	fc = base.I64_extend_i32_s(r0)
	Be = *(*int32)(unsafe.Add(a, uint32(A3)))
	w = base.I64_extend_i32_s(Be << (uint(cc) % 32))
	Bf = b + 80
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)))
	Bh = 19
	fd = base.I64_extend_i32_s(Bg * Bh)
	pX = base.I64_extend_i32_s(Bg)
	Bi = b + 84
	Bj = *(*int32)(unsafe.Add(a, uint32(Bi)))
	r1 = 38
	x = base.I64_extend_i32_s(Bj * r1)
	Bk = b + 76
	r2 = *(*int32)(unsafe.Add(a, uint32(Bk)))
	vM = base.I64_extend_i32_s(r2 << (uint(cc) % 32))
	pY = base.I64_extend_i32_s(rZ)
	kQ = base.I64_extend_i32_s(Ba)
	kR = base.I64_extend_i32_s(r2 * r1)
	vN = base.I64_extend_i32_s(r2)
	Rr = v*dc + kQ*kQ + w*dd + kR*vN + fd*base.I64_extend_i32_s(r0<<(uint(cc)%32)) + x*iF
	fe = 33554432
	Rs = Rr + fe
	ff = 26
	Rt = v*dd + iE*vL + pY*w + fd*vM + x*fc + Rs>>(uint(ff)%64)
	kS = 16777216
	Ru = Rt + kS
	kT = 25
	Rv = dc*vL + dd*iE + iF*v + fc*w + fd*pX + x*vM + Ru>>(uint(kT)%64)
	Rw = Rv + fe
	kU = 4227858432
	ao1 = Rv - Rw&kU
	*(*uint32)(unsafe.Add(a, uint32(A4))) = uint32(ao1)
	Rx = base.I64_extend_i32_s(Bd)
	vO = base.I64_extend_i32_s(r0 * Bh)
	vP = base.I64_extend_i32_s(A8 << (uint(cc) % 32))
	Ry = base.I64_extend_i32_s(Be)
	Rz = base.I64_extend_i32_s(rZ*r1)*pY + Ry*Ry + vO*vP + dc*kR + fd*iE + v*x
	RA = Rz + fe
	RB = iF*vO + w*Rx + dd*kR + fd*dc + x*kQ + RA>>(uint(ff)%64)
	RC = RB + kS
	RD = w*kQ + v*Rx + vO*fc + iF*kR + fd*vP + x*dc + RC>>(uint(kT)%64)
	RE = RD + fe
	ao2 = RD - RE&kU
	*(*uint32)(unsafe.Add(a, uint32(A9))) = uint32(ao2)
	RF = iE*pY + dd*dc + v*fc + w*vN + x*pX + Rw>>(uint(ff)%64)
	RG = RF + kS
	kV = 4261412864
	ao3 = RF - RG&kV
	*(*uint32)(unsafe.Add(a, uint32(Bk))) = uint32(ao3)
	RH = w*vL + v*kQ + fc*kR + fd*iF + x*dd + RE>>(uint(ff)%64)
	RI = RH + kS
	ao4 = RH - RI&kV
	*(*uint32)(unsafe.Add(a, uint32(A5))) = uint32(ao4)
	RJ = base.I64_extend_i32_s(Bj)
	RK = fc*iE + dd*dd + dc*iF + v*vM + w*pX + x*RJ + RG>>(uint(kT)%64)
	RL = RK + fe
	ao5 = RK - RL&kU
	*(*uint32)(unsafe.Add(a, uint32(Bf))) = uint32(ao5)
	RM = -67108864
	RN = Rr - Rs&RM + RI>>(uint(kT)%64)
	RO = RN + fe
	ao6 = Rt - Ru&kV + int64(uint64(RO)>>(uint(ff)%64))
	*(*uint32)(unsafe.Add(a, uint32(Bb))) = uint32(ao6)
	ao7 = RN - RO&kU
	*(*uint32)(unsafe.Add(a, uint32(A7))) = uint32(ao7)
	RP = dc*fc + pY*vP + iE*vN + v*pX + w*RJ + RL>>(uint(ff)%64)
	RQ = RP + kS
	ao8 = RP - RQ&kV
	*(*uint32)(unsafe.Add(a, uint32(Bi))) = uint32(ao8)
	RR = Rz - RA&RM + RQ>>(uint(kT)%64)*19
	RS = RR + fe
	ao9 = RB - RC&kV + int64(uint64(RS)>>(uint(ff)%64))
	*(*uint32)(unsafe.Add(a, uint32(Bc))) = uint32(ao9)
	apa = RR - RS&kU
	*(*uint32)(unsafe.Add(a, uint32(A3))) = uint32(apa)
	Bl = b + 48
	Bm = b + 72
	Bn = b + 60
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)))
	cd = 1
	de = base.I64_extend_i32_s(Bo << (uint(cd) % 32))
	vQ = base.I64_extend_i32_s(Bo)
	Bp = b + 64
	Bq = *(*int32)(unsafe.Add(a, uint32(Bp)))
	df = base.I64_extend_i32_s(Bq)
	Br = b + 56
	Bs = *(*int32)(unsafe.Add(a, uint32(Br)))
	iG = base.I64_extend_i32_s(Bs << (uint(cd) % 32))
	Bt = b + 68
	r3 = *(*int32)(unsafe.Add(a, uint32(Bt)))
	iH = base.I64_extend_i32_s(r3 << (uint(cd) % 32))
	Bu = b + 52
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)))
	y = base.I64_extend_i32_s(Bv << (uint(cd) % 32))
	r4 = *(*int32)(unsafe.Add(a, uint32(Bm)))
	fg = base.I64_extend_i32_s(r4)
	Bw = *(*int32)(unsafe.Add(a, uint32(Bl)))
	z = base.I64_extend_i32_s(Bw << (uint(cd) % 32))
	Bx = b + 80
	By = *(*int32)(unsafe.Add(a, uint32(Bx)))
	Bz = 19
	fh = base.I64_extend_i32_s(By * Bz)
	pZ = base.I64_extend_i32_s(By)
	BA = b + 84
	BB = *(*int32)(unsafe.Add(a, uint32(BA)))
	r5 = 38
	A = base.I64_extend_i32_s(BB * r5)
	BC = b + 76
	r6 = *(*int32)(unsafe.Add(a, uint32(BC)))
	vR = base.I64_extend_i32_s(r6 << (uint(cd) % 32))
	p0 = base.I64_extend_i32_s(r3)
	kW = base.I64_extend_i32_s(Bs)
	kX = base.I64_extend_i32_s(r6 * r5)
	vS = base.I64_extend_i32_s(r6)
	RT = y*de + kW*kW + z*df + kX*vS + fh*base.I64_extend_i32_s(r4<<(uint(cd)%32)) + A*iH
	fi = 33554432
	RU = RT + fi
	fj = 26
	RV = y*df + iG*vQ + p0*z + fh*vR + A*fg + RU>>(uint(fj)%64)
	kY = 16777216
	RW = RV + kY
	kZ = 25
	RX = de*vQ + df*iG + iH*y + fg*z + fh*pZ + A*vR + RW>>(uint(kZ)%64)
	RY = RX + fi
	k0 = 4227858432
	apb = RX - RY&k0
	*(*uint32)(unsafe.Add(a, uint32(Bm))) = uint32(apb)
	RZ = base.I64_extend_i32_s(Bv)
	vT = base.I64_extend_i32_s(r4 * Bz)
	vU = base.I64_extend_i32_s(Bq << (uint(cd) % 32))
	R0 = base.I64_extend_i32_s(Bw)
	R1 = base.I64_extend_i32_s(r3*r5)*p0 + R0*R0 + vT*vU + de*kX + fh*iG + y*A
	R2 = R1 + fi
	R3 = iH*vT + z*RZ + df*kX + fh*de + A*kW + R2>>(uint(fj)%64)
	R4 = R3 + kY
	R5 = z*kW + y*RZ + vT*fg + iH*kX + fh*vU + A*de + R4>>(uint(kZ)%64)
	R6 = R5 + fi
	apc = R5 - R6&k0
	*(*uint32)(unsafe.Add(a, uint32(Br))) = uint32(apc)
	R7 = iG*p0 + df*de + y*fg + z*vS + A*pZ + RY>>(uint(fj)%64)
	R8 = R7 + kY
	k1 = 4261412864
	apd = R7 - R8&k1
	*(*uint32)(unsafe.Add(a, uint32(BC))) = uint32(apd)
	R9 = z*vQ + y*kW + fg*kX + fh*iH + A*df + R6>>(uint(fj)%64)
	Sa = R9 + kY
	ape = R9 - Sa&k1
	*(*uint32)(unsafe.Add(a, uint32(Bn))) = uint32(ape)
	Sb = base.I64_extend_i32_s(BB)
	Sc = fg*iG + df*df + de*iH + y*vR + z*pZ + A*Sb + R8>>(uint(kZ)%64)
	Sd = Sc + fi
	apf = Sc - Sd&k0
	*(*uint32)(unsafe.Add(a, uint32(Bx))) = uint32(apf)
	Se = -67108864
	Sf = RT - RU&Se + Sa>>(uint(kZ)%64)
	Sg = Sf + fi
	apg = RV - RW&k1 + int64(uint64(Sg)>>(uint(fj)%64))
	*(*uint32)(unsafe.Add(a, uint32(Bt))) = uint32(apg)
	aph = Sf - Sg&k0
	*(*uint32)(unsafe.Add(a, uint32(Bp))) = uint32(aph)
	Sh = de*fg + p0*vU + iG*vS + y*pZ + z*Sb + Sd>>(uint(fj)%64)
	Si = Sh + kY
	api = Sh - Si&k1
	*(*uint32)(unsafe.Add(a, uint32(BA))) = uint32(api)
	Sj = R1 - R2&Se + Si>>(uint(kZ)%64)*19
	Sk = Sj + fi
	apj = R3 - R4&k1 + int64(uint64(Sk)>>(uint(fj)%64))
	*(*uint32)(unsafe.Add(a, uint32(Bu))) = uint32(apj)
	apk = Sj - Sk&k0
	*(*uint32)(unsafe.Add(a, uint32(Bl))) = uint32(apk)
	BD = b + 48
	BE = b + 72
	BF = b + 60
	BG = *(*int32)(unsafe.Add(a, uint32(BF)))
	ce = 1
	dg = base.I64_extend_i32_s(BG << (uint(ce) % 32))
	vV = base.I64_extend_i32_s(BG)
	BH = b + 64
	BI = *(*int32)(unsafe.Add(a, uint32(BH)))
	dh = base.I64_extend_i32_s(BI)
	BJ = b + 56
	BK = *(*int32)(unsafe.Add(a, uint32(BJ)))
	iI = base.I64_extend_i32_s(BK << (uint(ce) % 32))
	BL = b + 68
	r7 = *(*int32)(unsafe.Add(a, uint32(BL)))
	iJ = base.I64_extend_i32_s(r7 << (uint(ce) % 32))
	BM = b + 52
	BN = *(*int32)(unsafe.Add(a, uint32(BM)))
	B = base.I64_extend_i32_s(BN << (uint(ce) % 32))
	r8 = *(*int32)(unsafe.Add(a, uint32(BE)))
	fk = base.I64_extend_i32_s(r8)
	BO = *(*int32)(unsafe.Add(a, uint32(BD)))
	C = base.I64_extend_i32_s(BO << (uint(ce) % 32))
	BP = b + 80
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)))
	BR = 19
	fl = base.I64_extend_i32_s(BQ * BR)
	p1 = base.I64_extend_i32_s(BQ)
	BS = b + 84
	BT = *(*int32)(unsafe.Add(a, uint32(BS)))
	r9 = 38
	D = base.I64_extend_i32_s(BT * r9)
	BU = b + 76
	sa = *(*int32)(unsafe.Add(a, uint32(BU)))
	vW = base.I64_extend_i32_s(sa << (uint(ce) % 32))
	p2 = base.I64_extend_i32_s(r7)
	k2 = base.I64_extend_i32_s(BK)
	k3 = base.I64_extend_i32_s(sa * r9)
	vX = base.I64_extend_i32_s(sa)
	Sl = B*dg + k2*k2 + C*dh + k3*vX + fl*base.I64_extend_i32_s(r8<<(uint(ce)%32)) + D*iJ
	fm = 33554432
	Sm = Sl + fm
	fn = 26
	Sn = B*dh + iI*vV + p2*C + fl*vW + D*fk + Sm>>(uint(fn)%64)
	k4 = 16777216
	So = Sn + k4
	k5 = 25
	Sp = dg*vV + dh*iI + iJ*B + fk*C + fl*p1 + D*vW + So>>(uint(k5)%64)
	Sq = Sp + fm
	k6 = 4227858432
	apl = Sp - Sq&k6
	*(*uint32)(unsafe.Add(a, uint32(BE))) = uint32(apl)
	Sr = base.I64_extend_i32_s(BN)
	vY = base.I64_extend_i32_s(r8 * BR)
	vZ = base.I64_extend_i32_s(BI << (uint(ce) % 32))
	Ss = base.I64_extend_i32_s(BO)
	St = base.I64_extend_i32_s(r7*r9)*p2 + Ss*Ss + vY*vZ + dg*k3 + fl*iI + B*D
	Su = St + fm
	Sv = iJ*vY + C*Sr + dh*k3 + fl*dg + D*k2 + Su>>(uint(fn)%64)
	Sw = Sv + k4
	Sx = C*k2 + B*Sr + vY*fk + iJ*k3 + fl*vZ + D*dg + Sw>>(uint(k5)%64)
	Sy = Sx + fm
	apm = Sx - Sy&k6
	*(*uint32)(unsafe.Add(a, uint32(BJ))) = uint32(apm)
	Sz = iI*p2 + dh*dg + B*fk + C*vX + D*p1 + Sq>>(uint(fn)%64)
	SA = Sz + k4
	k7 = 4261412864
	apn = Sz - SA&k7
	*(*uint32)(unsafe.Add(a, uint32(BU))) = uint32(apn)
	SB = C*vV + B*k2 + fk*k3 + fl*iJ + D*dh + Sy>>(uint(fn)%64)
	SC = SB + k4
	apo = SB - SC&k7
	*(*uint32)(unsafe.Add(a, uint32(BF))) = uint32(apo)
	SD = base.I64_extend_i32_s(BT)
	SE = fk*iI + dh*dh + dg*iJ + B*vW + C*p1 + D*SD + SA>>(uint(k5)%64)
	SF = SE + fm
	app = SE - SF&k6
	*(*uint32)(unsafe.Add(a, uint32(BP))) = uint32(app)
	SG = -67108864
	SH = Sl - Sm&SG + SC>>(uint(k5)%64)
	SI = SH + fm
	apq = Sn - So&k7 + int64(uint64(SI)>>(uint(fn)%64))
	*(*uint32)(unsafe.Add(a, uint32(BL))) = uint32(apq)
	apr = SH - SI&k6
	*(*uint32)(unsafe.Add(a, uint32(BH))) = uint32(apr)
	SJ = dg*fk + p2*vZ + iI*vX + B*p1 + C*SD + SF>>(uint(fn)%64)
	SK = SJ + k4
	aps = SJ - SK&k7
	*(*uint32)(unsafe.Add(a, uint32(BS))) = uint32(aps)
	SL = St - Su&SG + SK>>(uint(k5)%64)*19
	SM = SL + fm
	apt = Sv - Sw&k7 + int64(uint64(SM)>>(uint(fn)%64))
	*(*uint32)(unsafe.Add(a, uint32(BM))) = uint32(apt)
	apu = SL - SM&k6
	*(*uint32)(unsafe.Add(a, uint32(BD))) = uint32(apu)
	sb = b + 96
	BV = b + 48
	Fn27416(m, sb, BV, sb)
	a = m.M
	BW = *(*int32)(unsafe.Add(a, uint32(b+108)))
	cf = 1
	di = base.I64_extend_i32_s(BW << (uint(cf) % 32))
	v0 = base.I64_extend_i32_s(BW)
	BX = *(*int32)(unsafe.Add(a, uint32(b+112)))
	dj = base.I64_extend_i32_s(BX)
	BY = *(*int32)(unsafe.Add(a, uint32(b+104)))
	iK = base.I64_extend_i32_s(BY << (uint(cf) % 32))
	sc = *(*int32)(unsafe.Add(a, uint32(b+116)))
	iL = base.I64_extend_i32_s(sc << (uint(cf) % 32))
	BZ = *(*int32)(unsafe.Add(a, uint32(b+100)))
	E = base.I64_extend_i32_s(BZ << (uint(cf) % 32))
	sd = *(*int32)(unsafe.Add(a, uint32(b+120)))
	fo = base.I64_extend_i32_s(sd)
	B0 = *(*int32)(unsafe.Add(a, uint32(sb)))
	F = base.I64_extend_i32_s(B0 << (uint(cf) % 32))
	B1 = *(*int32)(unsafe.Add(a, uint32(b+128)))
	B2 = 19
	fp = base.I64_extend_i32_s(B1 * B2)
	p3 = base.I64_extend_i32_s(B1)
	B3 = *(*int32)(unsafe.Add(a, uint32(b+132)))
	se = 38
	G = base.I64_extend_i32_s(B3 * se)
	sf = *(*int32)(unsafe.Add(a, uint32(b+124)))
	v1 = base.I64_extend_i32_s(sf << (uint(cf) % 32))
	p4 = base.I64_extend_i32_s(sc)
	k8 = base.I64_extend_i32_s(BY)
	k9 = base.I64_extend_i32_s(sf * se)
	v2 = base.I64_extend_i32_s(sf)
	SN = E*di + k8*k8 + F*dj + k9*v2 + fp*base.I64_extend_i32_s(sd<<(uint(cf)%32)) + G*iL
	fq = 33554432
	SO = SN + fq
	fr = 26
	SP = E*dj + iK*v0 + p4*F + fp*v1 + G*fo + SO>>(uint(fr)%64)
	la = 16777216
	SQ = SP + la
	lb = 25
	SR = di*v0 + dj*iK + iL*E + fo*F + fp*p3 + G*v1 + SQ>>(uint(lb)%64)
	SS = SR + fq
	lc = 4227858432
	apv = SR - SS&lc
	*(*uint32)(unsafe.Add(a, uint32(b+72))) = uint32(apv)
	ST = base.I64_extend_i32_s(BZ)
	v3 = base.I64_extend_i32_s(sd * B2)
	v4 = base.I64_extend_i32_s(BX << (uint(cf) % 32))
	SU = base.I64_extend_i32_s(B0)
	SV = base.I64_extend_i32_s(sc*se)*p4 + SU*SU + v3*v4 + di*k9 + fp*iK + E*G
	SW = SV + fq
	SX = iL*v3 + F*ST + dj*k9 + fp*di + G*k8 + SW>>(uint(fr)%64)
	SY = SX + la
	SZ = F*k8 + E*ST + v3*fo + iL*k9 + fp*v4 + G*di + SY>>(uint(lb)%64)
	S0 = SZ + fq
	apw = SZ - S0&lc
	*(*uint32)(unsafe.Add(a, uint32(b+56))) = uint32(apw)
	S1 = iK*p4 + dj*di + E*fo + F*v2 + G*p3 + SS>>(uint(fr)%64)
	S2 = S1 + la
	ld = 4261412864
	apx = S1 - S2&ld
	*(*uint32)(unsafe.Add(a, uint32(b+76))) = uint32(apx)
	S3 = F*v0 + E*k8 + fo*k9 + fp*iL + G*dj + S0>>(uint(fr)%64)
	S4 = S3 + la
	apy = S3 - S4&ld
	*(*uint32)(unsafe.Add(a, uint32(b+60))) = uint32(apy)
	S5 = base.I64_extend_i32_s(B3)
	S6 = fo*iK + dj*dj + di*iL + E*v1 + F*p3 + G*S5 + S2>>(uint(lb)%64)
	S7 = S6 + fq
	apz = S6 - S7&lc
	*(*uint32)(unsafe.Add(a, uint32(b+80))) = uint32(apz)
	S8 = -67108864
	S9 = SN - SO&S8 + S4>>(uint(lb)%64)
	Ta = S9 + fq
	apA = SP - SQ&ld + int64(uint64(Ta)>>(uint(fr)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+68))) = uint32(apA)
	apB = S9 - Ta&lc
	*(*uint32)(unsafe.Add(a, uint32(b+64))) = uint32(apB)
	Tb = di*fo + p4*v4 + iK*v2 + E*p3 + F*S5 + S7>>(uint(fr)%64)
	Tc = Tb + la
	apC = Tb - Tc&ld
	*(*uint32)(unsafe.Add(a, uint32(b+84))) = uint32(apC)
	Td = SV - SW&S8 + Tc>>(uint(lb)%64)*19
	Te = Td + fq
	apD = SX - SY&ld + int64(uint64(Te)>>(uint(fr)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+52))) = uint32(apD)
	apE = Td - Te&lc
	*(*uint32)(unsafe.Add(a, uint32(BV))) = uint32(apE)
	B4 = b + 48
	B5 = b + 72
	B6 = b + 60
	B7 = *(*int32)(unsafe.Add(a, uint32(B6)))
	cg = 1
	dk = base.I64_extend_i32_s(B7 << (uint(cg) % 32))
	v5 = base.I64_extend_i32_s(B7)
	B8 = b + 64
	B9 = *(*int32)(unsafe.Add(a, uint32(B8)))
	dl = base.I64_extend_i32_s(B9)
	Ca = b + 56
	Cb = *(*int32)(unsafe.Add(a, uint32(Ca)))
	iM = base.I64_extend_i32_s(Cb << (uint(cg) % 32))
	Cc = b + 68
	sg = *(*int32)(unsafe.Add(a, uint32(Cc)))
	iN = base.I64_extend_i32_s(sg << (uint(cg) % 32))
	Cd = b + 52
	Ce = *(*int32)(unsafe.Add(a, uint32(Cd)))
	H = base.I64_extend_i32_s(Ce << (uint(cg) % 32))
	sh = *(*int32)(unsafe.Add(a, uint32(B5)))
	fs = base.I64_extend_i32_s(sh)
	Cf = *(*int32)(unsafe.Add(a, uint32(B4)))
	I = base.I64_extend_i32_s(Cf << (uint(cg) % 32))
	Cg = b + 80
	Ch = *(*int32)(unsafe.Add(a, uint32(Cg)))
	Ci = 19
	ft = base.I64_extend_i32_s(Ch * Ci)
	p5 = base.I64_extend_i32_s(Ch)
	Cj = b + 84
	Ck = *(*int32)(unsafe.Add(a, uint32(Cj)))
	si = 38
	J = base.I64_extend_i32_s(Ck * si)
	Cl = b + 76
	sj = *(*int32)(unsafe.Add(a, uint32(Cl)))
	v6 = base.I64_extend_i32_s(sj << (uint(cg) % 32))
	p6 = base.I64_extend_i32_s(sg)
	le = base.I64_extend_i32_s(Cb)
	lf = base.I64_extend_i32_s(sj * si)
	v7 = base.I64_extend_i32_s(sj)
	Tf = H*dk + le*le + I*dl + lf*v7 + ft*base.I64_extend_i32_s(sh<<(uint(cg)%32)) + J*iN
	fu = 33554432
	Tg = Tf + fu
	fv = 26
	Th = H*dl + iM*v5 + p6*I + ft*v6 + J*fs + Tg>>(uint(fv)%64)
	lg = 16777216
	Ti = Th + lg
	lh = 25
	Tj = dk*v5 + dl*iM + iN*H + fs*I + ft*p5 + J*v6 + Ti>>(uint(lh)%64)
	Tk = Tj + fu
	li = 4227858432
	apF = Tj - Tk&li
	*(*uint32)(unsafe.Add(a, uint32(B5))) = uint32(apF)
	Tl = base.I64_extend_i32_s(Ce)
	v8 = base.I64_extend_i32_s(sh * Ci)
	v9 = base.I64_extend_i32_s(B9 << (uint(cg) % 32))
	Tm = base.I64_extend_i32_s(Cf)
	Tn = base.I64_extend_i32_s(sg*si)*p6 + Tm*Tm + v8*v9 + dk*lf + ft*iM + H*J
	To = Tn + fu
	Tp = iN*v8 + I*Tl + dl*lf + ft*dk + J*le + To>>(uint(fv)%64)
	Tq = Tp + lg
	Tr = I*le + H*Tl + v8*fs + iN*lf + ft*v9 + J*dk + Tq>>(uint(lh)%64)
	Ts = Tr + fu
	apG = Tr - Ts&li
	*(*uint32)(unsafe.Add(a, uint32(Ca))) = uint32(apG)
	Tt = iM*p6 + dl*dk + H*fs + I*v7 + J*p5 + Tk>>(uint(fv)%64)
	Tu = Tt + lg
	lj = 4261412864
	apH = Tt - Tu&lj
	*(*uint32)(unsafe.Add(a, uint32(Cl))) = uint32(apH)
	Tv = I*v5 + H*le + fs*lf + ft*iN + J*dl + Ts>>(uint(fv)%64)
	Tw = Tv + lg
	apI = Tv - Tw&lj
	*(*uint32)(unsafe.Add(a, uint32(B6))) = uint32(apI)
	Tx = base.I64_extend_i32_s(Ck)
	Ty = fs*iM + dl*dl + dk*iN + H*v6 + I*p5 + J*Tx + Tu>>(uint(lh)%64)
	Tz = Ty + fu
	apJ = Ty - Tz&li
	*(*uint32)(unsafe.Add(a, uint32(Cg))) = uint32(apJ)
	TA = -67108864
	TB = Tf - Tg&TA + Tw>>(uint(lh)%64)
	TC = TB + fu
	apK = Th - Ti&lj + int64(uint64(TC)>>(uint(fv)%64))
	*(*uint32)(unsafe.Add(a, uint32(Cc))) = uint32(apK)
	apL = TB - TC&li
	*(*uint32)(unsafe.Add(a, uint32(B8))) = uint32(apL)
	TD = dk*fs + p6*v9 + iM*v7 + H*p5 + I*Tx + Tz>>(uint(fv)%64)
	TE = TD + lg
	apM = TD - TE&lj
	*(*uint32)(unsafe.Add(a, uint32(Cj))) = uint32(apM)
	TF = Tn - To&TA + TE>>(uint(lh)%64)*19
	TG = TF + fu
	apN = Tp - Tq&lj + int64(uint64(TG)>>(uint(fv)%64))
	*(*uint32)(unsafe.Add(a, uint32(Cd))) = uint32(apN)
	apO = TF - TG&li
	*(*uint32)(unsafe.Add(a, uint32(B4))) = uint32(apO)
	Cm = b + 48
	Cn = b + 72
	Co = b + 60
	Cp = *(*int32)(unsafe.Add(a, uint32(Co)))
	ch = 1
	dm = base.I64_extend_i32_s(Cp << (uint(ch) % 32))
	wa = base.I64_extend_i32_s(Cp)
	Cq = b + 64
	Cr = *(*int32)(unsafe.Add(a, uint32(Cq)))
	dn = base.I64_extend_i32_s(Cr)
	Cs = b + 56
	Ct = *(*int32)(unsafe.Add(a, uint32(Cs)))
	iO = base.I64_extend_i32_s(Ct << (uint(ch) % 32))
	Cu = b + 68
	sk = *(*int32)(unsafe.Add(a, uint32(Cu)))
	iP = base.I64_extend_i32_s(sk << (uint(ch) % 32))
	Cv = b + 52
	Cw = *(*int32)(unsafe.Add(a, uint32(Cv)))
	K = base.I64_extend_i32_s(Cw << (uint(ch) % 32))
	sl = *(*int32)(unsafe.Add(a, uint32(Cn)))
	fw = base.I64_extend_i32_s(sl)
	Cx = *(*int32)(unsafe.Add(a, uint32(Cm)))
	L = base.I64_extend_i32_s(Cx << (uint(ch) % 32))
	Cy = b + 80
	Cz = *(*int32)(unsafe.Add(a, uint32(Cy)))
	CA = 19
	fx = base.I64_extend_i32_s(Cz * CA)
	p7 = base.I64_extend_i32_s(Cz)
	CB = b + 84
	CC = *(*int32)(unsafe.Add(a, uint32(CB)))
	sm = 38
	N = base.I64_extend_i32_s(CC * sm)
	CD = b + 76
	sn = *(*int32)(unsafe.Add(a, uint32(CD)))
	wb = base.I64_extend_i32_s(sn << (uint(ch) % 32))
	p8 = base.I64_extend_i32_s(sk)
	lk = base.I64_extend_i32_s(Ct)
	ll = base.I64_extend_i32_s(sn * sm)
	wc = base.I64_extend_i32_s(sn)
	TH = K*dm + lk*lk + L*dn + ll*wc + fx*base.I64_extend_i32_s(sl<<(uint(ch)%32)) + N*iP
	fy = 33554432
	TI = TH + fy
	fz = 26
	TJ = K*dn + iO*wa + p8*L + fx*wb + N*fw + TI>>(uint(fz)%64)
	lm = 16777216
	TK = TJ + lm
	ln = 25
	TL = dm*wa + dn*iO + iP*K + fw*L + fx*p7 + N*wb + TK>>(uint(ln)%64)
	TM = TL + fy
	lo = 4227858432
	apP = TL - TM&lo
	*(*uint32)(unsafe.Add(a, uint32(Cn))) = uint32(apP)
	TN = base.I64_extend_i32_s(Cw)
	wd = base.I64_extend_i32_s(sl * CA)
	we = base.I64_extend_i32_s(Cr << (uint(ch) % 32))
	TO = base.I64_extend_i32_s(Cx)
	TP = base.I64_extend_i32_s(sk*sm)*p8 + TO*TO + wd*we + dm*ll + fx*iO + K*N
	TQ = TP + fy
	TR = iP*wd + L*TN + dn*ll + fx*dm + N*lk + TQ>>(uint(fz)%64)
	TS = TR + lm
	TT = L*lk + K*TN + wd*fw + iP*ll + fx*we + N*dm + TS>>(uint(ln)%64)
	TU = TT + fy
	apQ = TT - TU&lo
	*(*uint32)(unsafe.Add(a, uint32(Cs))) = uint32(apQ)
	TV = iO*p8 + dn*dm + K*fw + L*wc + N*p7 + TM>>(uint(fz)%64)
	TW = TV + lm
	lp = 4261412864
	apR = TV - TW&lp
	*(*uint32)(unsafe.Add(a, uint32(CD))) = uint32(apR)
	TX = L*wa + K*lk + fw*ll + fx*iP + N*dn + TU>>(uint(fz)%64)
	TY = TX + lm
	apS = TX - TY&lp
	*(*uint32)(unsafe.Add(a, uint32(Co))) = uint32(apS)
	TZ = base.I64_extend_i32_s(CC)
	T0 = fw*iO + dn*dn + dm*iP + K*wb + L*p7 + N*TZ + TW>>(uint(ln)%64)
	T1 = T0 + fy
	apT = T0 - T1&lo
	*(*uint32)(unsafe.Add(a, uint32(Cy))) = uint32(apT)
	T2 = -67108864
	T3 = TH - TI&T2 + TY>>(uint(ln)%64)
	T4 = T3 + fy
	apU = TJ - TK&lp + int64(uint64(T4)>>(uint(fz)%64))
	*(*uint32)(unsafe.Add(a, uint32(Cu))) = uint32(apU)
	apV = T3 - T4&lo
	*(*uint32)(unsafe.Add(a, uint32(Cq))) = uint32(apV)
	T5 = dm*fw + p8*we + iO*wc + K*p7 + L*TZ + T1>>(uint(fz)%64)
	T6 = T5 + lm
	apW = T5 - T6&lp
	*(*uint32)(unsafe.Add(a, uint32(CB))) = uint32(apW)
	T7 = TP - TQ&T2 + T6>>(uint(ln)%64)*19
	T8 = T7 + fy
	apX = TR - TS&lp + int64(uint64(T8)>>(uint(fz)%64))
	*(*uint32)(unsafe.Add(a, uint32(Cv))) = uint32(apX)
	apY = T7 - T8&lo
	*(*uint32)(unsafe.Add(a, uint32(Cm))) = uint32(apY)
	CE = b + 48
	CF = b + 72
	CG = b + 60
	CH = *(*int32)(unsafe.Add(a, uint32(CG)))
	ci = 1
	do = base.I64_extend_i32_s(CH << (uint(ci) % 32))
	wf = base.I64_extend_i32_s(CH)
	CI = b + 64
	CJ = *(*int32)(unsafe.Add(a, uint32(CI)))
	dp = base.I64_extend_i32_s(CJ)
	CK = b + 56
	CL = *(*int32)(unsafe.Add(a, uint32(CK)))
	iQ = base.I64_extend_i32_s(CL << (uint(ci) % 32))
	CM = b + 68
	so = *(*int32)(unsafe.Add(a, uint32(CM)))
	iR = base.I64_extend_i32_s(so << (uint(ci) % 32))
	CN = b + 52
	CO = *(*int32)(unsafe.Add(a, uint32(CN)))
	O = base.I64_extend_i32_s(CO << (uint(ci) % 32))
	sp = *(*int32)(unsafe.Add(a, uint32(CF)))
	fA = base.I64_extend_i32_s(sp)
	CP = *(*int32)(unsafe.Add(a, uint32(CE)))
	P = base.I64_extend_i32_s(CP << (uint(ci) % 32))
	CQ = b + 80
	CR = *(*int32)(unsafe.Add(a, uint32(CQ)))
	CS = 19
	fB = base.I64_extend_i32_s(CR * CS)
	p9 = base.I64_extend_i32_s(CR)
	CT = b + 84
	CU = *(*int32)(unsafe.Add(a, uint32(CT)))
	sq = 38
	Q = base.I64_extend_i32_s(CU * sq)
	CV = b + 76
	sr = *(*int32)(unsafe.Add(a, uint32(CV)))
	wg = base.I64_extend_i32_s(sr << (uint(ci) % 32))
	qa = base.I64_extend_i32_s(so)
	lq = base.I64_extend_i32_s(CL)
	lr = base.I64_extend_i32_s(sr * sq)
	wh = base.I64_extend_i32_s(sr)
	T9 = O*do + lq*lq + P*dp + lr*wh + fB*base.I64_extend_i32_s(sp<<(uint(ci)%32)) + Q*iR
	fC = 33554432
	Ua = T9 + fC
	fD = 26
	Ub = O*dp + iQ*wf + qa*P + fB*wg + Q*fA + Ua>>(uint(fD)%64)
	ls = 16777216
	Uc = Ub + ls
	lt = 25
	Ud = do*wf + dp*iQ + iR*O + fA*P + fB*p9 + Q*wg + Uc>>(uint(lt)%64)
	Ue = Ud + fC
	lu = 4227858432
	apZ = Ud - Ue&lu
	*(*uint32)(unsafe.Add(a, uint32(CF))) = uint32(apZ)
	Uf = base.I64_extend_i32_s(CO)
	wi = base.I64_extend_i32_s(sp * CS)
	wj = base.I64_extend_i32_s(CJ << (uint(ci) % 32))
	Ug = base.I64_extend_i32_s(CP)
	Uh = base.I64_extend_i32_s(so*sq)*qa + Ug*Ug + wi*wj + do*lr + fB*iQ + O*Q
	Ui = Uh + fC
	Uj = iR*wi + P*Uf + dp*lr + fB*do + Q*lq + Ui>>(uint(fD)%64)
	Uk = Uj + ls
	Ul = P*lq + O*Uf + wi*fA + iR*lr + fB*wj + Q*do + Uk>>(uint(lt)%64)
	Um = Ul + fC
	ap0 = Ul - Um&lu
	*(*uint32)(unsafe.Add(a, uint32(CK))) = uint32(ap0)
	Un = iQ*qa + dp*do + O*fA + P*wh + Q*p9 + Ue>>(uint(fD)%64)
	Uo = Un + ls
	lv = 4261412864
	ap1 = Un - Uo&lv
	*(*uint32)(unsafe.Add(a, uint32(CV))) = uint32(ap1)
	Up = P*wf + O*lq + fA*lr + fB*iR + Q*dp + Um>>(uint(fD)%64)
	Uq = Up + ls
	ap2 = Up - Uq&lv
	*(*uint32)(unsafe.Add(a, uint32(CG))) = uint32(ap2)
	Ur = base.I64_extend_i32_s(CU)
	Us = fA*iQ + dp*dp + do*iR + O*wg + P*p9 + Q*Ur + Uo>>(uint(lt)%64)
	Ut = Us + fC
	ap3 = Us - Ut&lu
	*(*uint32)(unsafe.Add(a, uint32(CQ))) = uint32(ap3)
	Uu = -67108864
	Uv = T9 - Ua&Uu + Uq>>(uint(lt)%64)
	Uw = Uv + fC
	ap4 = Ub - Uc&lv + int64(uint64(Uw)>>(uint(fD)%64))
	*(*uint32)(unsafe.Add(a, uint32(CM))) = uint32(ap4)
	ap5 = Uv - Uw&lu
	*(*uint32)(unsafe.Add(a, uint32(CI))) = uint32(ap5)
	Ux = do*fA + qa*wj + iQ*wh + O*p9 + P*Ur + Ut>>(uint(fD)%64)
	Uy = Ux + ls
	ap6 = Ux - Uy&lv
	*(*uint32)(unsafe.Add(a, uint32(CT))) = uint32(ap6)
	Uz = Uh - Ui&Uu + Uy>>(uint(lt)%64)*19
	UA = Uz + fC
	ap7 = Uj - Uk&lv + int64(uint64(UA)>>(uint(fD)%64))
	*(*uint32)(unsafe.Add(a, uint32(CN))) = uint32(ap7)
	ap8 = Uz - UA&lu
	*(*uint32)(unsafe.Add(a, uint32(CE))) = uint32(ap8)
	CW = b + 48
	CX = b + 72
	CY = b + 60
	CZ = *(*int32)(unsafe.Add(a, uint32(CY)))
	cj = 1
	dq = base.I64_extend_i32_s(CZ << (uint(cj) % 32))
	wk = base.I64_extend_i32_s(CZ)
	C0 = b + 64
	C1 = *(*int32)(unsafe.Add(a, uint32(C0)))
	dr = base.I64_extend_i32_s(C1)
	C2 = b + 56
	C3 = *(*int32)(unsafe.Add(a, uint32(C2)))
	iS = base.I64_extend_i32_s(C3 << (uint(cj) % 32))
	C4 = b + 68
	ss = *(*int32)(unsafe.Add(a, uint32(C4)))
	iT = base.I64_extend_i32_s(ss << (uint(cj) % 32))
	C5 = b + 52
	C6 = *(*int32)(unsafe.Add(a, uint32(C5)))
	R = base.I64_extend_i32_s(C6 << (uint(cj) % 32))
	st = *(*int32)(unsafe.Add(a, uint32(CX)))
	fE = base.I64_extend_i32_s(st)
	C7 = *(*int32)(unsafe.Add(a, uint32(CW)))
	S = base.I64_extend_i32_s(C7 << (uint(cj) % 32))
	C8 = b + 80
	C9 = *(*int32)(unsafe.Add(a, uint32(C8)))
	Da = 19
	fF = base.I64_extend_i32_s(C9 * Da)
	qb = base.I64_extend_i32_s(C9)
	Db = b + 84
	Dc = *(*int32)(unsafe.Add(a, uint32(Db)))
	su = 38
	T = base.I64_extend_i32_s(Dc * su)
	Dd = b + 76
	sv = *(*int32)(unsafe.Add(a, uint32(Dd)))
	wl = base.I64_extend_i32_s(sv << (uint(cj) % 32))
	qc = base.I64_extend_i32_s(ss)
	lw = base.I64_extend_i32_s(C3)
	lx = base.I64_extend_i32_s(sv * su)
	wm = base.I64_extend_i32_s(sv)
	UB = R*dq + lw*lw + S*dr + lx*wm + fF*base.I64_extend_i32_s(st<<(uint(cj)%32)) + T*iT
	fG = 33554432
	UC = UB + fG
	fH = 26
	UD = R*dr + iS*wk + qc*S + fF*wl + T*fE + UC>>(uint(fH)%64)
	ly = 16777216
	UE = UD + ly
	lz = 25
	UF = dq*wk + dr*iS + iT*R + fE*S + fF*qb + T*wl + UE>>(uint(lz)%64)
	UG = UF + fG
	lA = 4227858432
	ap9 = UF - UG&lA
	*(*uint32)(unsafe.Add(a, uint32(CX))) = uint32(ap9)
	UH = base.I64_extend_i32_s(C6)
	wn = base.I64_extend_i32_s(st * Da)
	wo = base.I64_extend_i32_s(C1 << (uint(cj) % 32))
	UI = base.I64_extend_i32_s(C7)
	UJ = base.I64_extend_i32_s(ss*su)*qc + UI*UI + wn*wo + dq*lx + fF*iS + R*T
	UK = UJ + fG
	UL = iT*wn + S*UH + dr*lx + fF*dq + T*lw + UK>>(uint(fH)%64)
	UM = UL + ly
	UN = S*lw + R*UH + wn*fE + iT*lx + fF*wo + T*dq + UM>>(uint(lz)%64)
	UO = UN + fG
	aqa = UN - UO&lA
	*(*uint32)(unsafe.Add(a, uint32(C2))) = uint32(aqa)
	UP = iS*qc + dr*dq + R*fE + S*wm + T*qb + UG>>(uint(fH)%64)
	UQ = UP + ly
	lB = 4261412864
	aqb = UP - UQ&lB
	*(*uint32)(unsafe.Add(a, uint32(Dd))) = uint32(aqb)
	UR = S*wk + R*lw + fE*lx + fF*iT + T*dr + UO>>(uint(fH)%64)
	US = UR + ly
	aqc = UR - US&lB
	*(*uint32)(unsafe.Add(a, uint32(CY))) = uint32(aqc)
	UT = base.I64_extend_i32_s(Dc)
	UU = fE*iS + dr*dr + dq*iT + R*wl + S*qb + T*UT + UQ>>(uint(lz)%64)
	UV = UU + fG
	aqd = UU - UV&lA
	*(*uint32)(unsafe.Add(a, uint32(C8))) = uint32(aqd)
	UW = -67108864
	UX = UB - UC&UW + US>>(uint(lz)%64)
	UY = UX + fG
	aqe = UD - UE&lB + int64(uint64(UY)>>(uint(fH)%64))
	*(*uint32)(unsafe.Add(a, uint32(C4))) = uint32(aqe)
	aqf = UX - UY&lA
	*(*uint32)(unsafe.Add(a, uint32(C0))) = uint32(aqf)
	UZ = dq*fE + qc*wo + iS*wm + R*qb + S*UT + UV>>(uint(fH)%64)
	U0 = UZ + ly
	aqg = UZ - U0&lB
	*(*uint32)(unsafe.Add(a, uint32(Db))) = uint32(aqg)
	U1 = UJ - UK&UW + U0>>(uint(lz)%64)*19
	U2 = U1 + fG
	aqh = UL - UM&lB + int64(uint64(U2)>>(uint(fH)%64))
	*(*uint32)(unsafe.Add(a, uint32(C5))) = uint32(aqh)
	aqi = U1 - U2&lA
	*(*uint32)(unsafe.Add(a, uint32(CW))) = uint32(aqi)
	De = b + 48
	Df = b + 72
	Dg = b + 60
	Dh = *(*int32)(unsafe.Add(a, uint32(Dg)))
	ck = 1
	ds = base.I64_extend_i32_s(Dh << (uint(ck) % 32))
	wp = base.I64_extend_i32_s(Dh)
	Di = b + 64
	Dj = *(*int32)(unsafe.Add(a, uint32(Di)))
	dt = base.I64_extend_i32_s(Dj)
	Dk = b + 56
	Dl = *(*int32)(unsafe.Add(a, uint32(Dk)))
	iU = base.I64_extend_i32_s(Dl << (uint(ck) % 32))
	Dm = b + 68
	sw = *(*int32)(unsafe.Add(a, uint32(Dm)))
	iV = base.I64_extend_i32_s(sw << (uint(ck) % 32))
	Dn = b + 52
	Do = *(*int32)(unsafe.Add(a, uint32(Dn)))
	U = base.I64_extend_i32_s(Do << (uint(ck) % 32))
	sx = *(*int32)(unsafe.Add(a, uint32(Df)))
	fI = base.I64_extend_i32_s(sx)
	Dp = *(*int32)(unsafe.Add(a, uint32(De)))
	V = base.I64_extend_i32_s(Dp << (uint(ck) % 32))
	Dq = b + 80
	Dr = *(*int32)(unsafe.Add(a, uint32(Dq)))
	Ds = 19
	fJ = base.I64_extend_i32_s(Dr * Ds)
	qd = base.I64_extend_i32_s(Dr)
	Dt = b + 84
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)))
	sy = 38
	W = base.I64_extend_i32_s(Du * sy)
	Dv = b + 76
	sz = *(*int32)(unsafe.Add(a, uint32(Dv)))
	wq = base.I64_extend_i32_s(sz << (uint(ck) % 32))
	qe = base.I64_extend_i32_s(sw)
	lC = base.I64_extend_i32_s(Dl)
	lD = base.I64_extend_i32_s(sz * sy)
	wr = base.I64_extend_i32_s(sz)
	U3 = U*ds + lC*lC + V*dt + lD*wr + fJ*base.I64_extend_i32_s(sx<<(uint(ck)%32)) + W*iV
	fK = 33554432
	U4 = U3 + fK
	fL = 26
	U5 = U*dt + iU*wp + qe*V + fJ*wq + W*fI + U4>>(uint(fL)%64)
	lE = 16777216
	U6 = U5 + lE
	lF = 25
	U7 = ds*wp + dt*iU + iV*U + fI*V + fJ*qd + W*wq + U6>>(uint(lF)%64)
	U8 = U7 + fK
	lG = 4227858432
	aqj = U7 - U8&lG
	*(*uint32)(unsafe.Add(a, uint32(Df))) = uint32(aqj)
	U9 = base.I64_extend_i32_s(Do)
	ws = base.I64_extend_i32_s(sx * Ds)
	wt = base.I64_extend_i32_s(Dj << (uint(ck) % 32))
	Va = base.I64_extend_i32_s(Dp)
	Vb = base.I64_extend_i32_s(sw*sy)*qe + Va*Va + ws*wt + ds*lD + fJ*iU + U*W
	Vc = Vb + fK
	Vd = iV*ws + V*U9 + dt*lD + fJ*ds + W*lC + Vc>>(uint(fL)%64)
	Ve = Vd + lE
	Vf = V*lC + U*U9 + ws*fI + iV*lD + fJ*wt + W*ds + Ve>>(uint(lF)%64)
	Vg = Vf + fK
	aqk = Vf - Vg&lG
	*(*uint32)(unsafe.Add(a, uint32(Dk))) = uint32(aqk)
	Vh = iU*qe + dt*ds + U*fI + V*wr + W*qd + U8>>(uint(fL)%64)
	Vi = Vh + lE
	lH = 4261412864
	aql = Vh - Vi&lH
	*(*uint32)(unsafe.Add(a, uint32(Dv))) = uint32(aql)
	Vj = V*wp + U*lC + fI*lD + fJ*iV + W*dt + Vg>>(uint(fL)%64)
	Vk = Vj + lE
	aqm = Vj - Vk&lH
	*(*uint32)(unsafe.Add(a, uint32(Dg))) = uint32(aqm)
	Vl = base.I64_extend_i32_s(Du)
	Vm = fI*iU + dt*dt + ds*iV + U*wq + V*qd + W*Vl + Vi>>(uint(lF)%64)
	Vn = Vm + fK
	aqn = Vm - Vn&lG
	*(*uint32)(unsafe.Add(a, uint32(Dq))) = uint32(aqn)
	Vo = -67108864
	Vp = U3 - U4&Vo + Vk>>(uint(lF)%64)
	Vq = Vp + fK
	aqo = U5 - U6&lH + int64(uint64(Vq)>>(uint(fL)%64))
	*(*uint32)(unsafe.Add(a, uint32(Dm))) = uint32(aqo)
	aqp = Vp - Vq&lG
	*(*uint32)(unsafe.Add(a, uint32(Di))) = uint32(aqp)
	Vr = ds*fI + qe*wt + iU*wr + U*qd + V*Vl + Vn>>(uint(fL)%64)
	Vs = Vr + lE
	aqq = Vr - Vs&lH
	*(*uint32)(unsafe.Add(a, uint32(Dt))) = uint32(aqq)
	Vt = Vb - Vc&Vo + Vs>>(uint(lF)%64)*19
	Vu = Vt + fK
	aqr = Vd - Ve&lH + int64(uint64(Vu)>>(uint(fL)%64))
	*(*uint32)(unsafe.Add(a, uint32(Dn))) = uint32(aqr)
	aqs = Vt - Vu&lG
	*(*uint32)(unsafe.Add(a, uint32(De))) = uint32(aqs)
	Dw = b + 48
	Dx = b + 72
	Dy = b + 60
	Dz = *(*int32)(unsafe.Add(a, uint32(Dy)))
	cl = 1
	du = base.I64_extend_i32_s(Dz << (uint(cl) % 32))
	wu = base.I64_extend_i32_s(Dz)
	DA = b + 64
	DB = *(*int32)(unsafe.Add(a, uint32(DA)))
	dv = base.I64_extend_i32_s(DB)
	DC = b + 56
	DD = *(*int32)(unsafe.Add(a, uint32(DC)))
	iW = base.I64_extend_i32_s(DD << (uint(cl) % 32))
	DE = b + 68
	sA = *(*int32)(unsafe.Add(a, uint32(DE)))
	iX = base.I64_extend_i32_s(sA << (uint(cl) % 32))
	DF = b + 52
	DG = *(*int32)(unsafe.Add(a, uint32(DF)))
	X = base.I64_extend_i32_s(DG << (uint(cl) % 32))
	sB = *(*int32)(unsafe.Add(a, uint32(Dx)))
	fM = base.I64_extend_i32_s(sB)
	DH = *(*int32)(unsafe.Add(a, uint32(Dw)))
	Y = base.I64_extend_i32_s(DH << (uint(cl) % 32))
	DI = b + 80
	DJ = *(*int32)(unsafe.Add(a, uint32(DI)))
	DK = 19
	fN = base.I64_extend_i32_s(DJ * DK)
	qf = base.I64_extend_i32_s(DJ)
	DL = b + 84
	DM = *(*int32)(unsafe.Add(a, uint32(DL)))
	sC = 38
	Z = base.I64_extend_i32_s(DM * sC)
	DN = b + 76
	sD = *(*int32)(unsafe.Add(a, uint32(DN)))
	wv = base.I64_extend_i32_s(sD << (uint(cl) % 32))
	qg = base.I64_extend_i32_s(sA)
	lI = base.I64_extend_i32_s(DD)
	lJ = base.I64_extend_i32_s(sD * sC)
	ww = base.I64_extend_i32_s(sD)
	Vv = X*du + lI*lI + Y*dv + lJ*ww + fN*base.I64_extend_i32_s(sB<<(uint(cl)%32)) + Z*iX
	fO = 33554432
	Vw = Vv + fO
	fP = 26
	Vx = X*dv + iW*wu + qg*Y + fN*wv + Z*fM + Vw>>(uint(fP)%64)
	lK = 16777216
	Vy = Vx + lK
	lL = 25
	Vz = du*wu + dv*iW + iX*X + fM*Y + fN*qf + Z*wv + Vy>>(uint(lL)%64)
	VA = Vz + fO
	lM = 4227858432
	aqt = Vz - VA&lM
	*(*uint32)(unsafe.Add(a, uint32(Dx))) = uint32(aqt)
	VB = base.I64_extend_i32_s(DG)
	wx = base.I64_extend_i32_s(sB * DK)
	wy = base.I64_extend_i32_s(DB << (uint(cl) % 32))
	VC = base.I64_extend_i32_s(DH)
	VD = base.I64_extend_i32_s(sA*sC)*qg + VC*VC + wx*wy + du*lJ + fN*iW + X*Z
	VE = VD + fO
	VF = iX*wx + Y*VB + dv*lJ + fN*du + Z*lI + VE>>(uint(fP)%64)
	VG = VF + lK
	VH = Y*lI + X*VB + wx*fM + iX*lJ + fN*wy + Z*du + VG>>(uint(lL)%64)
	VI = VH + fO
	aqu = VH - VI&lM
	*(*uint32)(unsafe.Add(a, uint32(DC))) = uint32(aqu)
	VJ = iW*qg + dv*du + X*fM + Y*ww + Z*qf + VA>>(uint(fP)%64)
	VK = VJ + lK
	lN = 4261412864
	aqv = VJ - VK&lN
	*(*uint32)(unsafe.Add(a, uint32(DN))) = uint32(aqv)
	VL = Y*wu + X*lI + fM*lJ + fN*iX + Z*dv + VI>>(uint(fP)%64)
	VM = VL + lK
	aqw = VL - VM&lN
	*(*uint32)(unsafe.Add(a, uint32(Dy))) = uint32(aqw)
	VN = base.I64_extend_i32_s(DM)
	VO = fM*iW + dv*dv + du*iX + X*wv + Y*qf + Z*VN + VK>>(uint(lL)%64)
	VP = VO + fO
	aqx = VO - VP&lM
	*(*uint32)(unsafe.Add(a, uint32(DI))) = uint32(aqx)
	VQ = -67108864
	VR = Vv - Vw&VQ + VM>>(uint(lL)%64)
	VS = VR + fO
	aqy = Vx - Vy&lN + int64(uint64(VS)>>(uint(fP)%64))
	*(*uint32)(unsafe.Add(a, uint32(DE))) = uint32(aqy)
	aqz = VR - VS&lM
	*(*uint32)(unsafe.Add(a, uint32(DA))) = uint32(aqz)
	VT = du*fM + qg*wy + iW*ww + X*qf + Y*VN + VP>>(uint(fP)%64)
	VU = VT + lK
	aqA = VT - VU&lN
	*(*uint32)(unsafe.Add(a, uint32(DL))) = uint32(aqA)
	VV = VD - VE&VQ + VU>>(uint(lL)%64)*19
	VW = VV + fO
	aqB = VF - VG&lN + int64(uint64(VW)>>(uint(fP)%64))
	*(*uint32)(unsafe.Add(a, uint32(DF))) = uint32(aqB)
	aqC = VV - VW&lM
	*(*uint32)(unsafe.Add(a, uint32(Dw))) = uint32(aqC)
	DO = b + 48
	DP = b + 72
	DQ = b + 60
	DR = *(*int32)(unsafe.Add(a, uint32(DQ)))
	cm = 1
	dw = base.I64_extend_i32_s(DR << (uint(cm) % 32))
	wz = base.I64_extend_i32_s(DR)
	DS = b + 64
	DT = *(*int32)(unsafe.Add(a, uint32(DS)))
	dx = base.I64_extend_i32_s(DT)
	DU = b + 56
	DV = *(*int32)(unsafe.Add(a, uint32(DU)))
	iY = base.I64_extend_i32_s(DV << (uint(cm) % 32))
	DW = b + 68
	sE = *(*int32)(unsafe.Add(a, uint32(DW)))
	iZ = base.I64_extend_i32_s(sE << (uint(cm) % 32))
	DX = b + 52
	DY = *(*int32)(unsafe.Add(a, uint32(DX)))
	aa = base.I64_extend_i32_s(DY << (uint(cm) % 32))
	sF = *(*int32)(unsafe.Add(a, uint32(DP)))
	fQ = base.I64_extend_i32_s(sF)
	DZ = *(*int32)(unsafe.Add(a, uint32(DO)))
	ab = base.I64_extend_i32_s(DZ << (uint(cm) % 32))
	D0 = b + 80
	D1 = *(*int32)(unsafe.Add(a, uint32(D0)))
	D2 = 19
	fR = base.I64_extend_i32_s(D1 * D2)
	qh = base.I64_extend_i32_s(D1)
	D3 = b + 84
	D4 = *(*int32)(unsafe.Add(a, uint32(D3)))
	sG = 38
	ac = base.I64_extend_i32_s(D4 * sG)
	D5 = b + 76
	sH = *(*int32)(unsafe.Add(a, uint32(D5)))
	wA = base.I64_extend_i32_s(sH << (uint(cm) % 32))
	qi = base.I64_extend_i32_s(sE)
	lO = base.I64_extend_i32_s(DV)
	lP = base.I64_extend_i32_s(sH * sG)
	wB = base.I64_extend_i32_s(sH)
	VX = aa*dw + lO*lO + ab*dx + lP*wB + fR*base.I64_extend_i32_s(sF<<(uint(cm)%32)) + ac*iZ
	fS = 33554432
	VY = VX + fS
	fT = 26
	VZ = aa*dx + iY*wz + qi*ab + fR*wA + ac*fQ + VY>>(uint(fT)%64)
	lQ = 16777216
	V0 = VZ + lQ
	lR = 25
	V1 = dw*wz + dx*iY + iZ*aa + fQ*ab + fR*qh + ac*wA + V0>>(uint(lR)%64)
	V2 = V1 + fS
	lS = 4227858432
	aqD = V1 - V2&lS
	*(*uint32)(unsafe.Add(a, uint32(DP))) = uint32(aqD)
	V3 = base.I64_extend_i32_s(DY)
	wC = base.I64_extend_i32_s(sF * D2)
	wD = base.I64_extend_i32_s(DT << (uint(cm) % 32))
	V4 = base.I64_extend_i32_s(DZ)
	V5 = base.I64_extend_i32_s(sE*sG)*qi + V4*V4 + wC*wD + dw*lP + fR*iY + aa*ac
	V6 = V5 + fS
	V7 = iZ*wC + ab*V3 + dx*lP + fR*dw + ac*lO + V6>>(uint(fT)%64)
	V8 = V7 + lQ
	V9 = ab*lO + aa*V3 + wC*fQ + iZ*lP + fR*wD + ac*dw + V8>>(uint(lR)%64)
	Wa = V9 + fS
	aqE = V9 - Wa&lS
	*(*uint32)(unsafe.Add(a, uint32(DU))) = uint32(aqE)
	Wb = iY*qi + dx*dw + aa*fQ + ab*wB + ac*qh + V2>>(uint(fT)%64)
	Wc = Wb + lQ
	lT = 4261412864
	aqF = Wb - Wc&lT
	*(*uint32)(unsafe.Add(a, uint32(D5))) = uint32(aqF)
	Wd = ab*wz + aa*lO + fQ*lP + fR*iZ + ac*dx + Wa>>(uint(fT)%64)
	We = Wd + lQ
	aqG = Wd - We&lT
	*(*uint32)(unsafe.Add(a, uint32(DQ))) = uint32(aqG)
	Wf = base.I64_extend_i32_s(D4)
	Wg = fQ*iY + dx*dx + dw*iZ + aa*wA + ab*qh + ac*Wf + Wc>>(uint(lR)%64)
	Wh = Wg + fS
	aqH = Wg - Wh&lS
	*(*uint32)(unsafe.Add(a, uint32(D0))) = uint32(aqH)
	Wi = -67108864
	Wj = VX - VY&Wi + We>>(uint(lR)%64)
	Wk = Wj + fS
	aqI = VZ - V0&lT + int64(uint64(Wk)>>(uint(fT)%64))
	*(*uint32)(unsafe.Add(a, uint32(DW))) = uint32(aqI)
	aqJ = Wj - Wk&lS
	*(*uint32)(unsafe.Add(a, uint32(DS))) = uint32(aqJ)
	Wl = dw*fQ + qi*wD + iY*wB + aa*qh + ab*Wf + Wh>>(uint(fT)%64)
	Wm = Wl + lQ
	aqK = Wl - Wm&lT
	*(*uint32)(unsafe.Add(a, uint32(D3))) = uint32(aqK)
	Wn = V5 - V6&Wi + Wm>>(uint(lR)%64)*19
	Wo = Wn + fS
	aqL = V7 - V8&lT + int64(uint64(Wo)>>(uint(fT)%64))
	*(*uint32)(unsafe.Add(a, uint32(DX))) = uint32(aqL)
	aqM = Wn - Wo&lS
	*(*uint32)(unsafe.Add(a, uint32(DO))) = uint32(aqM)
	D6 = b + 48
	D7 = b + 72
	D8 = b + 60
	D9 = *(*int32)(unsafe.Add(a, uint32(D8)))
	cn = 1
	dy = base.I64_extend_i32_s(D9 << (uint(cn) % 32))
	wE = base.I64_extend_i32_s(D9)
	Ea = b + 64
	Eb = *(*int32)(unsafe.Add(a, uint32(Ea)))
	dz = base.I64_extend_i32_s(Eb)
	Ec = b + 56
	Ed = *(*int32)(unsafe.Add(a, uint32(Ec)))
	i0 = base.I64_extend_i32_s(Ed << (uint(cn) % 32))
	Ee = b + 68
	sI = *(*int32)(unsafe.Add(a, uint32(Ee)))
	i1 = base.I64_extend_i32_s(sI << (uint(cn) % 32))
	Ef = b + 52
	Eg = *(*int32)(unsafe.Add(a, uint32(Ef)))
	ad = base.I64_extend_i32_s(Eg << (uint(cn) % 32))
	sJ = *(*int32)(unsafe.Add(a, uint32(D7)))
	fU = base.I64_extend_i32_s(sJ)
	Eh = *(*int32)(unsafe.Add(a, uint32(D6)))
	ae = base.I64_extend_i32_s(Eh << (uint(cn) % 32))
	Ei = b + 80
	Ej = *(*int32)(unsafe.Add(a, uint32(Ei)))
	Ek = 19
	fV = base.I64_extend_i32_s(Ej * Ek)
	qj = base.I64_extend_i32_s(Ej)
	El = b + 84
	Em = *(*int32)(unsafe.Add(a, uint32(El)))
	sK = 38
	af = base.I64_extend_i32_s(Em * sK)
	En = b + 76
	sL = *(*int32)(unsafe.Add(a, uint32(En)))
	wF = base.I64_extend_i32_s(sL << (uint(cn) % 32))
	qk = base.I64_extend_i32_s(sI)
	lU = base.I64_extend_i32_s(Ed)
	lV = base.I64_extend_i32_s(sL * sK)
	wG = base.I64_extend_i32_s(sL)
	Wp = ad*dy + lU*lU + ae*dz + lV*wG + fV*base.I64_extend_i32_s(sJ<<(uint(cn)%32)) + af*i1
	fW = 33554432
	Wq = Wp + fW
	fX = 26
	Wr = ad*dz + i0*wE + qk*ae + fV*wF + af*fU + Wq>>(uint(fX)%64)
	lW = 16777216
	Ws = Wr + lW
	lX = 25
	Wt = dy*wE + dz*i0 + i1*ad + fU*ae + fV*qj + af*wF + Ws>>(uint(lX)%64)
	Wu = Wt + fW
	lY = 4227858432
	aqN = Wt - Wu&lY
	*(*uint32)(unsafe.Add(a, uint32(D7))) = uint32(aqN)
	Wv = base.I64_extend_i32_s(Eg)
	wH = base.I64_extend_i32_s(sJ * Ek)
	wI = base.I64_extend_i32_s(Eb << (uint(cn) % 32))
	Ww = base.I64_extend_i32_s(Eh)
	Wx = base.I64_extend_i32_s(sI*sK)*qk + Ww*Ww + wH*wI + dy*lV + fV*i0 + ad*af
	Wy = Wx + fW
	Wz = i1*wH + ae*Wv + dz*lV + fV*dy + af*lU + Wy>>(uint(fX)%64)
	WA = Wz + lW
	WB = ae*lU + ad*Wv + wH*fU + i1*lV + fV*wI + af*dy + WA>>(uint(lX)%64)
	WC = WB + fW
	aqO = WB - WC&lY
	*(*uint32)(unsafe.Add(a, uint32(Ec))) = uint32(aqO)
	WD = i0*qk + dz*dy + ad*fU + ae*wG + af*qj + Wu>>(uint(fX)%64)
	WE = WD + lW
	lZ = 4261412864
	aqP = WD - WE&lZ
	*(*uint32)(unsafe.Add(a, uint32(En))) = uint32(aqP)
	WF = ae*wE + ad*lU + fU*lV + fV*i1 + af*dz + WC>>(uint(fX)%64)
	WG = WF + lW
	aqQ = WF - WG&lZ
	*(*uint32)(unsafe.Add(a, uint32(D8))) = uint32(aqQ)
	WH = base.I64_extend_i32_s(Em)
	WI = fU*i0 + dz*dz + dy*i1 + ad*wF + ae*qj + af*WH + WE>>(uint(lX)%64)
	WJ = WI + fW
	aqR = WI - WJ&lY
	*(*uint32)(unsafe.Add(a, uint32(Ei))) = uint32(aqR)
	WK = -67108864
	WL = Wp - Wq&WK + WG>>(uint(lX)%64)
	WM = WL + fW
	aqS = Wr - Ws&lZ + int64(uint64(WM)>>(uint(fX)%64))
	*(*uint32)(unsafe.Add(a, uint32(Ee))) = uint32(aqS)
	aqT = WL - WM&lY
	*(*uint32)(unsafe.Add(a, uint32(Ea))) = uint32(aqT)
	WN = dy*fU + qk*wI + i0*wG + ad*qj + ae*WH + WJ>>(uint(fX)%64)
	WO = WN + lW
	aqU = WN - WO&lZ
	*(*uint32)(unsafe.Add(a, uint32(El))) = uint32(aqU)
	WP = Wx - Wy&WK + WO>>(uint(lX)%64)*19
	WQ = WP + fW
	aqV = Wz - WA&lZ + int64(uint64(WQ)>>(uint(fX)%64))
	*(*uint32)(unsafe.Add(a, uint32(Ef))) = uint32(aqV)
	aqW = WP - WQ&lY
	*(*uint32)(unsafe.Add(a, uint32(D6))) = uint32(aqW)
	Eo = b + 48
	Ep = b + 72
	Eq = b + 60
	Er = *(*int32)(unsafe.Add(a, uint32(Eq)))
	co = 1
	dA = base.I64_extend_i32_s(Er << (uint(co) % 32))
	wJ = base.I64_extend_i32_s(Er)
	Es = b + 64
	Et = *(*int32)(unsafe.Add(a, uint32(Es)))
	dB = base.I64_extend_i32_s(Et)
	Eu = b + 56
	Ev = *(*int32)(unsafe.Add(a, uint32(Eu)))
	i2 = base.I64_extend_i32_s(Ev << (uint(co) % 32))
	Ew = b + 68
	sM = *(*int32)(unsafe.Add(a, uint32(Ew)))
	i3 = base.I64_extend_i32_s(sM << (uint(co) % 32))
	Ex = b + 52
	Ey = *(*int32)(unsafe.Add(a, uint32(Ex)))
	ag = base.I64_extend_i32_s(Ey << (uint(co) % 32))
	sN = *(*int32)(unsafe.Add(a, uint32(Ep)))
	fY = base.I64_extend_i32_s(sN)
	Ez = *(*int32)(unsafe.Add(a, uint32(Eo)))
	ah = base.I64_extend_i32_s(Ez << (uint(co) % 32))
	EA = b + 80
	EB = *(*int32)(unsafe.Add(a, uint32(EA)))
	EC = 19
	fZ = base.I64_extend_i32_s(EB * EC)
	ql = base.I64_extend_i32_s(EB)
	ED = b + 84
	EE = *(*int32)(unsafe.Add(a, uint32(ED)))
	sO = 38
	ai = base.I64_extend_i32_s(EE * sO)
	EF = b + 76
	sP = *(*int32)(unsafe.Add(a, uint32(EF)))
	wK = base.I64_extend_i32_s(sP << (uint(co) % 32))
	qm = base.I64_extend_i32_s(sM)
	l2 = base.I64_extend_i32_s(Ev)
	l3 = base.I64_extend_i32_s(sP * sO)
	wL = base.I64_extend_i32_s(sP)
	WR = ag*dA + l2*l2 + ah*dB + l3*wL + fZ*base.I64_extend_i32_s(sN<<(uint(co)%32)) + ai*i3
	f0 = 33554432
	WS = WR + f0
	f1 = 26
	WT = ag*dB + i2*wJ + qm*ah + fZ*wK + ai*fY + WS>>(uint(f1)%64)
	l4 = 16777216
	WU = WT + l4
	l5 = 25
	WV = dA*wJ + dB*i2 + i3*ag + fY*ah + fZ*ql + ai*wK + WU>>(uint(l5)%64)
	WW = WV + f0
	l6 = 4227858432
	aqX = WV - WW&l6
	*(*uint32)(unsafe.Add(a, uint32(Ep))) = uint32(aqX)
	WX = base.I64_extend_i32_s(Ey)
	wM = base.I64_extend_i32_s(sN * EC)
	wN = base.I64_extend_i32_s(Et << (uint(co) % 32))
	WY = base.I64_extend_i32_s(Ez)
	WZ = base.I64_extend_i32_s(sM*sO)*qm + WY*WY + wM*wN + dA*l3 + fZ*i2 + ag*ai
	W0 = WZ + f0
	W1 = i3*wM + ah*WX + dB*l3 + fZ*dA + ai*l2 + W0>>(uint(f1)%64)
	W2 = W1 + l4
	W3 = ah*l2 + ag*WX + wM*fY + i3*l3 + fZ*wN + ai*dA + W2>>(uint(l5)%64)
	W4 = W3 + f0
	aqY = W3 - W4&l6
	*(*uint32)(unsafe.Add(a, uint32(Eu))) = uint32(aqY)
	W5 = i2*qm + dB*dA + ag*fY + ah*wL + ai*ql + WW>>(uint(f1)%64)
	W6 = W5 + l4
	l7 = 4261412864
	aqZ = W5 - W6&l7
	*(*uint32)(unsafe.Add(a, uint32(EF))) = uint32(aqZ)
	W7 = ah*wJ + ag*l2 + fY*l3 + fZ*i3 + ai*dB + W4>>(uint(f1)%64)
	W8 = W7 + l4
	aq0 = W7 - W8&l7
	*(*uint32)(unsafe.Add(a, uint32(Eq))) = uint32(aq0)
	W9 = base.I64_extend_i32_s(EE)
	Xa = fY*i2 + dB*dB + dA*i3 + ag*wK + ah*ql + ai*W9 + W6>>(uint(l5)%64)
	Xb = Xa + f0
	aq1 = Xa - Xb&l6
	*(*uint32)(unsafe.Add(a, uint32(EA))) = uint32(aq1)
	Xc = -67108864
	Xd = WR - WS&Xc + W8>>(uint(l5)%64)
	Xe = Xd + f0
	aq2 = WT - WU&l7 + int64(uint64(Xe)>>(uint(f1)%64))
	*(*uint32)(unsafe.Add(a, uint32(Ew))) = uint32(aq2)
	aq3 = Xd - Xe&l6
	*(*uint32)(unsafe.Add(a, uint32(Es))) = uint32(aq3)
	Xf = dA*fY + qm*wN + i2*wL + ag*ql + ah*W9 + Xb>>(uint(f1)%64)
	Xg = Xf + l4
	aq4 = Xf - Xg&l7
	*(*uint32)(unsafe.Add(a, uint32(ED))) = uint32(aq4)
	Xh = WZ - W0&Xc + Xg>>(uint(l5)%64)*19
	Xi = Xh + f0
	aq5 = W1 - W2&l7 + int64(uint64(Xi)>>(uint(f1)%64))
	*(*uint32)(unsafe.Add(a, uint32(Ex))) = uint32(aq5)
	aq6 = Xh - Xi&l6
	*(*uint32)(unsafe.Add(a, uint32(Eo))) = uint32(aq6)
	sQ = b + 48
	Fn27416(m, sQ, sQ, b+96)
	a = m.M
	EG = *(*int32)(unsafe.Add(a, uint32(b+60)))
	cp = 1
	dC = base.I64_extend_i32_s(EG << (uint(cp) % 32))
	wO = base.I64_extend_i32_s(EG)
	EH = *(*int32)(unsafe.Add(a, uint32(b+64)))
	dD = base.I64_extend_i32_s(EH)
	EI = *(*int32)(unsafe.Add(a, uint32(b+56)))
	i4 = base.I64_extend_i32_s(EI << (uint(cp) % 32))
	sR = *(*int32)(unsafe.Add(a, uint32(b+68)))
	i5 = base.I64_extend_i32_s(sR << (uint(cp) % 32))
	EJ = *(*int32)(unsafe.Add(a, uint32(b+52)))
	aj = base.I64_extend_i32_s(EJ << (uint(cp) % 32))
	sS = *(*int32)(unsafe.Add(a, uint32(b+72)))
	f2 = base.I64_extend_i32_s(sS)
	EK = *(*int32)(unsafe.Add(a, uint32(sQ)))
	ak = base.I64_extend_i32_s(EK << (uint(cp) % 32))
	EL = *(*int32)(unsafe.Add(a, uint32(b+80)))
	EM = 19
	f3 = base.I64_extend_i32_s(EL * EM)
	qn = base.I64_extend_i32_s(EL)
	EN = *(*int32)(unsafe.Add(a, uint32(b+84)))
	sT = 38
	al = base.I64_extend_i32_s(EN * sT)
	sU = *(*int32)(unsafe.Add(a, uint32(b+76)))
	wP = base.I64_extend_i32_s(sU << (uint(cp) % 32))
	qo = base.I64_extend_i32_s(sR)
	l8 = base.I64_extend_i32_s(EI)
	l9 = base.I64_extend_i32_s(sU * sT)
	wQ = base.I64_extend_i32_s(sU)
	Xj = aj*dC + l8*l8 + ak*dD + l9*wQ + f3*base.I64_extend_i32_s(sS<<(uint(cp)%32)) + al*i5
	f4 = 33554432
	Xk = Xj + f4
	f5 = 26
	Xl = aj*dD + i4*wO + qo*ak + f3*wP + al*f2 + Xk>>(uint(f5)%64)
	ma = 16777216
	Xm = Xl + ma
	mb = 25
	Xn = dC*wO + dD*i4 + i5*aj + f2*ak + f3*qn + al*wP + Xm>>(uint(mb)%64)
	Xo = Xn + f4
	mc = 4227858432
	aq7 = Xn - Xo&mc
	*(*uint32)(unsafe.Add(a, uint32(b+24))) = uint32(aq7)
	Xp = base.I64_extend_i32_s(EJ)
	wR = base.I64_extend_i32_s(sS * EM)
	wS = base.I64_extend_i32_s(EH << (uint(cp) % 32))
	Xq = base.I64_extend_i32_s(EK)
	Xr = base.I64_extend_i32_s(sR*sT)*qo + Xq*Xq + wR*wS + dC*l9 + f3*i4 + aj*al
	Xs = Xr + f4
	Xt = i5*wR + ak*Xp + dD*l9 + f3*dC + al*l8 + Xs>>(uint(f5)%64)
	Xu = Xt + ma
	Xv = ak*l8 + aj*Xp + wR*f2 + i5*l9 + f3*wS + al*dC + Xu>>(uint(mb)%64)
	Xw = Xv + f4
	aq8 = Xv - Xw&mc
	*(*uint32)(unsafe.Add(a, uint32(b+8))) = uint32(aq8)
	Xx = i4*qo + dD*dC + aj*f2 + ak*wQ + al*qn + Xo>>(uint(f5)%64)
	Xy = Xx + ma
	md = 4261412864
	aq9 = Xx - Xy&md
	*(*uint32)(unsafe.Add(a, uint32(b+28))) = uint32(aq9)
	Xz = ak*wO + aj*l8 + f2*l9 + f3*i5 + al*dD + Xw>>(uint(f5)%64)
	XA = Xz + ma
	ara = Xz - XA&md
	*(*uint32)(unsafe.Add(a, uint32(b+12))) = uint32(ara)
	XB = base.I64_extend_i32_s(EN)
	XC = f2*i4 + dD*dD + dC*i5 + aj*wP + ak*qn + al*XB + Xy>>(uint(mb)%64)
	XD = XC + f4
	arb = XC - XD&mc
	*(*uint32)(unsafe.Add(a, uint32(b+32))) = uint32(arb)
	XE = -67108864
	XF = Xj - Xk&XE + XA>>(uint(mb)%64)
	XG = XF + f4
	arc = Xl - Xm&md + int64(uint64(XG)>>(uint(f5)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+20))) = uint32(arc)
	ard = XF - XG&mc
	*(*uint32)(unsafe.Add(a, uint32(b+16))) = uint32(ard)
	XH = dC*f2 + qo*wS + i4*wQ + aj*qn + ak*XB + XD>>(uint(f5)%64)
	XI = XH + ma
	are = XH - XI&md
	*(*uint32)(unsafe.Add(a, uint32(b+36))) = uint32(are)
	XJ = Xr - Xs&XE + XI>>(uint(mb)%64)*19
	XK = XJ + f4
	arf = Xt - Xu&md + int64(uint64(XK)>>(uint(f5)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+4))) = uint32(arf)
	arg = XJ - XK&mc
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(arg)
	EO = b + 24
	EP = b + 12
	EQ = *(*int32)(unsafe.Add(a, uint32(EP)))
	cq = 1
	dE = base.I64_extend_i32_s(EQ << (uint(cq) % 32))
	wT = base.I64_extend_i32_s(EQ)
	ER = b + 16
	ES = *(*int32)(unsafe.Add(a, uint32(ER)))
	dF = base.I64_extend_i32_s(ES)
	ET = b + 8
	EU = *(*int32)(unsafe.Add(a, uint32(ET)))
	i6 = base.I64_extend_i32_s(EU << (uint(cq) % 32))
	EV = b + 20
	sV = *(*int32)(unsafe.Add(a, uint32(EV)))
	i7 = base.I64_extend_i32_s(sV << (uint(cq) % 32))
	EW = b + 4
	EX = *(*int32)(unsafe.Add(a, uint32(EW)))
	am = base.I64_extend_i32_s(EX << (uint(cq) % 32))
	sW = *(*int32)(unsafe.Add(a, uint32(EO)))
	f6 = base.I64_extend_i32_s(sW)
	EY = *(*int32)(unsafe.Add(a, uint32(b)))
	an = base.I64_extend_i32_s(EY << (uint(cq) % 32))
	EZ = b + 32
	E0 = *(*int32)(unsafe.Add(a, uint32(EZ)))
	E1 = 19
	f7 = base.I64_extend_i32_s(E0 * E1)
	qp = base.I64_extend_i32_s(E0)
	E2 = b + 36
	E3 = *(*int32)(unsafe.Add(a, uint32(E2)))
	sX = 38
	ao = base.I64_extend_i32_s(E3 * sX)
	E4 = b + 28
	sY = *(*int32)(unsafe.Add(a, uint32(E4)))
	wU = base.I64_extend_i32_s(sY << (uint(cq) % 32))
	qq = base.I64_extend_i32_s(sV)
	me = base.I64_extend_i32_s(EU)
	mf = base.I64_extend_i32_s(sY * sX)
	wV = base.I64_extend_i32_s(sY)
	XL = am*dE + me*me + an*dF + mf*wV + f7*base.I64_extend_i32_s(sW<<(uint(cq)%32)) + ao*i7
	f8 = 33554432
	XM = XL + f8
	f9 = 26
	XN = am*dF + i6*wT + qq*an + f7*wU + ao*f6 + XM>>(uint(f9)%64)
	mg = 16777216
	XO = XN + mg
	mh = 25
	XP = dE*wT + dF*i6 + i7*am + f6*an + f7*qp + ao*wU + XO>>(uint(mh)%64)
	XQ = XP + f8
	mi = 4227858432
	arh = XP - XQ&mi
	*(*uint32)(unsafe.Add(a, uint32(EO))) = uint32(arh)
	XR = base.I64_extend_i32_s(EX)
	wW = base.I64_extend_i32_s(sW * E1)
	wX = base.I64_extend_i32_s(ES << (uint(cq) % 32))
	XS = base.I64_extend_i32_s(EY)
	XT = base.I64_extend_i32_s(sV*sX)*qq + XS*XS + wW*wX + dE*mf + f7*i6 + am*ao
	XU = XT + f8
	XV = i7*wW + an*XR + dF*mf + f7*dE + ao*me + XU>>(uint(f9)%64)
	XW = XV + mg
	XX = an*me + am*XR + wW*f6 + i7*mf + f7*wX + ao*dE + XW>>(uint(mh)%64)
	XY = XX + f8
	ari = XX - XY&mi
	*(*uint32)(unsafe.Add(a, uint32(ET))) = uint32(ari)
	XZ = i6*qq + dF*dE + am*f6 + an*wV + ao*qp + XQ>>(uint(f9)%64)
	X0 = XZ + mg
	mj = 4261412864
	arj = XZ - X0&mj
	*(*uint32)(unsafe.Add(a, uint32(E4))) = uint32(arj)
	X1 = an*wT + am*me + f6*mf + f7*i7 + ao*dF + XY>>(uint(f9)%64)
	X2 = X1 + mg
	ark = X1 - X2&mj
	*(*uint32)(unsafe.Add(a, uint32(EP))) = uint32(ark)
	X3 = base.I64_extend_i32_s(E3)
	X4 = f6*i6 + dF*dF + dE*i7 + am*wU + an*qp + ao*X3 + X0>>(uint(mh)%64)
	X5 = X4 + f8
	arl = X4 - X5&mi
	*(*uint32)(unsafe.Add(a, uint32(EZ))) = uint32(arl)
	X6 = -67108864
	X7 = XL - XM&X6 + X2>>(uint(mh)%64)
	X8 = X7 + f8
	arm = XN - XO&mj + int64(uint64(X8)>>(uint(f9)%64))
	*(*uint32)(unsafe.Add(a, uint32(EV))) = uint32(arm)
	arn = X7 - X8&mi
	*(*uint32)(unsafe.Add(a, uint32(ER))) = uint32(arn)
	X9 = dE*f6 + qq*wX + i6*wV + am*qp + an*X3 + X5>>(uint(f9)%64)
	Ya = X9 + mg
	aro = X9 - Ya&mj
	*(*uint32)(unsafe.Add(a, uint32(E2))) = uint32(aro)
	Yb = XT - XU&X6 + Ya>>(uint(mh)%64)*19
	Yc = Yb + f8
	arp = XV - XW&mj + int64(uint64(Yc)>>(uint(f9)%64))
	*(*uint32)(unsafe.Add(a, uint32(EW))) = uint32(arp)
	arq = Yb - Yc&mi
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(arq)
	E5 = b + 24
	E6 = b + 12
	E7 = *(*int32)(unsafe.Add(a, uint32(E6)))
	cr = 1
	dG = base.I64_extend_i32_s(E7 << (uint(cr) % 32))
	wY = base.I64_extend_i32_s(E7)
	E8 = b + 16
	E9 = *(*int32)(unsafe.Add(a, uint32(E8)))
	dH = base.I64_extend_i32_s(E9)
	Fa = b + 8
	Fb = *(*int32)(unsafe.Add(a, uint32(Fa)))
	i8 = base.I64_extend_i32_s(Fb << (uint(cr) % 32))
	Fc = b + 20
	sZ = *(*int32)(unsafe.Add(a, uint32(Fc)))
	i9 = base.I64_extend_i32_s(sZ << (uint(cr) % 32))
	Fd = b + 4
	Fe = *(*int32)(unsafe.Add(a, uint32(Fd)))
	ap = base.I64_extend_i32_s(Fe << (uint(cr) % 32))
	s0 = *(*int32)(unsafe.Add(a, uint32(E5)))
	ga = base.I64_extend_i32_s(s0)
	Ff = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = base.I64_extend_i32_s(Ff << (uint(cr) % 32))
	Fg = b + 32
	Fh = *(*int32)(unsafe.Add(a, uint32(Fg)))
	Fi = 19
	gb = base.I64_extend_i32_s(Fh * Fi)
	qr = base.I64_extend_i32_s(Fh)
	Fj = b + 36
	Fk = *(*int32)(unsafe.Add(a, uint32(Fj)))
	s1 = 38
	ar = base.I64_extend_i32_s(Fk * s1)
	Fl = b + 28
	s2 = *(*int32)(unsafe.Add(a, uint32(Fl)))
	wZ = base.I64_extend_i32_s(s2 << (uint(cr) % 32))
	qs = base.I64_extend_i32_s(sZ)
	mk = base.I64_extend_i32_s(Fb)
	ml = base.I64_extend_i32_s(s2 * s1)
	w0 = base.I64_extend_i32_s(s2)
	Yd = ap*dG + mk*mk + aq*dH + ml*w0 + gb*base.I64_extend_i32_s(s0<<(uint(cr)%32)) + ar*i9
	gc = 33554432
	Ye = Yd + gc
	gd = 26
	Yf = ap*dH + i8*wY + qs*aq + gb*wZ + ar*ga + Ye>>(uint(gd)%64)
	mm = 16777216
	Yg = Yf + mm
	mn = 25
	Yh = dG*wY + dH*i8 + i9*ap + ga*aq + gb*qr + ar*wZ + Yg>>(uint(mn)%64)
	Yi = Yh + gc
	mo = 4227858432
	arr = Yh - Yi&mo
	*(*uint32)(unsafe.Add(a, uint32(E5))) = uint32(arr)
	Yj = base.I64_extend_i32_s(Fe)
	w1 = base.I64_extend_i32_s(s0 * Fi)
	w2 = base.I64_extend_i32_s(E9 << (uint(cr) % 32))
	Yk = base.I64_extend_i32_s(Ff)
	Yl = base.I64_extend_i32_s(sZ*s1)*qs + Yk*Yk + w1*w2 + dG*ml + gb*i8 + ap*ar
	Ym = Yl + gc
	Yn = i9*w1 + aq*Yj + dH*ml + gb*dG + ar*mk + Ym>>(uint(gd)%64)
	Yo = Yn + mm
	Yp = aq*mk + ap*Yj + w1*ga + i9*ml + gb*w2 + ar*dG + Yo>>(uint(mn)%64)
	Yq = Yp + gc
	ars = Yp - Yq&mo
	*(*uint32)(unsafe.Add(a, uint32(Fa))) = uint32(ars)
	Yr = i8*qs + dH*dG + ap*ga + aq*w0 + ar*qr + Yi>>(uint(gd)%64)
	Ys = Yr + mm
	mp = 4261412864
	art = Yr - Ys&mp
	*(*uint32)(unsafe.Add(a, uint32(Fl))) = uint32(art)
	Yt = aq*wY + ap*mk + ga*ml + gb*i9 + ar*dH + Yq>>(uint(gd)%64)
	Yu = Yt + mm
	aru = Yt - Yu&mp
	*(*uint32)(unsafe.Add(a, uint32(E6))) = uint32(aru)
	Yv = base.I64_extend_i32_s(Fk)
	Yw = ga*i8 + dH*dH + dG*i9 + ap*wZ + aq*qr + ar*Yv + Ys>>(uint(mn)%64)
	Yx = Yw + gc
	arv = Yw - Yx&mo
	*(*uint32)(unsafe.Add(a, uint32(Fg))) = uint32(arv)
	Yy = -67108864
	Yz = Yd - Ye&Yy + Yu>>(uint(mn)%64)
	YA = Yz + gc
	arw = Yf - Yg&mp + int64(uint64(YA)>>(uint(gd)%64))
	*(*uint32)(unsafe.Add(a, uint32(Fc))) = uint32(arw)
	arx = Yz - YA&mo
	*(*uint32)(unsafe.Add(a, uint32(E8))) = uint32(arx)
	YB = dG*ga + qs*w2 + i8*w0 + ap*qr + aq*Yv + Yx>>(uint(gd)%64)
	YC = YB + mm
	ary = YB - YC&mp
	*(*uint32)(unsafe.Add(a, uint32(Fj))) = uint32(ary)
	YD = Yl - Ym&Yy + YC>>(uint(mn)%64)*19
	YE = YD + gc
	arz = Yn - Yo&mp + int64(uint64(YE)>>(uint(gd)%64))
	*(*uint32)(unsafe.Add(a, uint32(Fd))) = uint32(arz)
	arA = YD - YE&mo
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(arA)
	Fm = b + 24
	Fn = b + 12
	Fo = *(*int32)(unsafe.Add(a, uint32(Fn)))
	cs = 1
	dI = base.I64_extend_i32_s(Fo << (uint(cs) % 32))
	w3 = base.I64_extend_i32_s(Fo)
	Fp = b + 16
	Fq = *(*int32)(unsafe.Add(a, uint32(Fp)))
	dJ = base.I64_extend_i32_s(Fq)
	Fr = b + 8
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr)))
	ja = base.I64_extend_i32_s(Fs << (uint(cs) % 32))
	Ft = b + 20
	s3 = *(*int32)(unsafe.Add(a, uint32(Ft)))
	jb = base.I64_extend_i32_s(s3 << (uint(cs) % 32))
	Fu = b + 4
	Fv = *(*int32)(unsafe.Add(a, uint32(Fu)))
	as = base.I64_extend_i32_s(Fv << (uint(cs) % 32))
	s4 = *(*int32)(unsafe.Add(a, uint32(Fm)))
	ge = base.I64_extend_i32_s(s4)
	Fw = *(*int32)(unsafe.Add(a, uint32(b)))
	at = base.I64_extend_i32_s(Fw << (uint(cs) % 32))
	Fx = b + 32
	Fy = *(*int32)(unsafe.Add(a, uint32(Fx)))
	Fz = 19
	gf = base.I64_extend_i32_s(Fy * Fz)
	qt = base.I64_extend_i32_s(Fy)
	FA = b + 36
	FB = *(*int32)(unsafe.Add(a, uint32(FA)))
	s5 = 38
	au = base.I64_extend_i32_s(FB * s5)
	FC = b + 28
	s6 = *(*int32)(unsafe.Add(a, uint32(FC)))
	w4 = base.I64_extend_i32_s(s6 << (uint(cs) % 32))
	qu = base.I64_extend_i32_s(s3)
	mq = base.I64_extend_i32_s(Fs)
	mr = base.I64_extend_i32_s(s6 * s5)
	w5 = base.I64_extend_i32_s(s6)
	YF = as*dI + mq*mq + at*dJ + mr*w5 + gf*base.I64_extend_i32_s(s4<<(uint(cs)%32)) + au*jb
	gg = 33554432
	YG = YF + gg
	gh = 26
	YH = as*dJ + ja*w3 + qu*at + gf*w4 + au*ge + YG>>(uint(gh)%64)
	ms = 16777216
	YI = YH + ms
	mt = 25
	YJ = dI*w3 + dJ*ja + jb*as + ge*at + gf*qt + au*w4 + YI>>(uint(mt)%64)
	YK = YJ + gg
	mu = 4227858432
	arB = YJ - YK&mu
	*(*uint32)(unsafe.Add(a, uint32(Fm))) = uint32(arB)
	YL = base.I64_extend_i32_s(Fv)
	w6 = base.I64_extend_i32_s(s4 * Fz)
	w7 = base.I64_extend_i32_s(Fq << (uint(cs) % 32))
	YM = base.I64_extend_i32_s(Fw)
	YN = base.I64_extend_i32_s(s3*s5)*qu + YM*YM + w6*w7 + dI*mr + gf*ja + as*au
	YO = YN + gg
	YP = jb*w6 + at*YL + dJ*mr + gf*dI + au*mq + YO>>(uint(gh)%64)
	YQ = YP + ms
	YR = at*mq + as*YL + w6*ge + jb*mr + gf*w7 + au*dI + YQ>>(uint(mt)%64)
	YS = YR + gg
	arC = YR - YS&mu
	*(*uint32)(unsafe.Add(a, uint32(Fr))) = uint32(arC)
	YT = ja*qu + dJ*dI + as*ge + at*w5 + au*qt + YK>>(uint(gh)%64)
	YU = YT + ms
	mv = 4261412864
	arD = YT - YU&mv
	*(*uint32)(unsafe.Add(a, uint32(FC))) = uint32(arD)
	YV = at*w3 + as*mq + ge*mr + gf*jb + au*dJ + YS>>(uint(gh)%64)
	YW = YV + ms
	arE = YV - YW&mv
	*(*uint32)(unsafe.Add(a, uint32(Fn))) = uint32(arE)
	YX = base.I64_extend_i32_s(FB)
	YY = ge*ja + dJ*dJ + dI*jb + as*w4 + at*qt + au*YX + YU>>(uint(mt)%64)
	YZ = YY + gg
	arF = YY - YZ&mu
	*(*uint32)(unsafe.Add(a, uint32(Fx))) = uint32(arF)
	Y0 = -67108864
	Y1 = YF - YG&Y0 + YW>>(uint(mt)%64)
	Y2 = Y1 + gg
	arG = YH - YI&mv + int64(uint64(Y2)>>(uint(gh)%64))
	*(*uint32)(unsafe.Add(a, uint32(Ft))) = uint32(arG)
	arH = Y1 - Y2&mu
	*(*uint32)(unsafe.Add(a, uint32(Fp))) = uint32(arH)
	Y3 = dI*ge + qu*w7 + ja*w5 + as*qt + at*YX + YZ>>(uint(gh)%64)
	Y4 = Y3 + ms
	arI = Y3 - Y4&mv
	*(*uint32)(unsafe.Add(a, uint32(FA))) = uint32(arI)
	Y5 = YN - YO&Y0 + Y4>>(uint(mt)%64)*19
	Y6 = Y5 + gg
	arJ = YP - YQ&mv + int64(uint64(Y6)>>(uint(gh)%64))
	*(*uint32)(unsafe.Add(a, uint32(Fu))) = uint32(arJ)
	arK = Y5 - Y6&mu
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(arK)
	FD = b + 24
	FE = b + 12
	FF = *(*int32)(unsafe.Add(a, uint32(FE)))
	ct = 1
	dK = base.I64_extend_i32_s(FF << (uint(ct) % 32))
	w8 = base.I64_extend_i32_s(FF)
	FG = b + 16
	FH = *(*int32)(unsafe.Add(a, uint32(FG)))
	dL = base.I64_extend_i32_s(FH)
	FI = b + 8
	FJ = *(*int32)(unsafe.Add(a, uint32(FI)))
	jc = base.I64_extend_i32_s(FJ << (uint(ct) % 32))
	FK = b + 20
	s7 = *(*int32)(unsafe.Add(a, uint32(FK)))
	jd = base.I64_extend_i32_s(s7 << (uint(ct) % 32))
	FL = b + 4
	FM = *(*int32)(unsafe.Add(a, uint32(FL)))
	av = base.I64_extend_i32_s(FM << (uint(ct) % 32))
	s8 = *(*int32)(unsafe.Add(a, uint32(FD)))
	gi = base.I64_extend_i32_s(s8)
	FN = *(*int32)(unsafe.Add(a, uint32(b)))
	aw = base.I64_extend_i32_s(FN << (uint(ct) % 32))
	FO = b + 32
	FP = *(*int32)(unsafe.Add(a, uint32(FO)))
	FQ = 19
	gj = base.I64_extend_i32_s(FP * FQ)
	qv = base.I64_extend_i32_s(FP)
	FR = b + 36
	FS = *(*int32)(unsafe.Add(a, uint32(FR)))
	s9 = 38
	ax = base.I64_extend_i32_s(FS * s9)
	FT = b + 28
	ta = *(*int32)(unsafe.Add(a, uint32(FT)))
	w9 = base.I64_extend_i32_s(ta << (uint(ct) % 32))
	qw = base.I64_extend_i32_s(s7)
	mw = base.I64_extend_i32_s(FJ)
	mx = base.I64_extend_i32_s(ta * s9)
	xa = base.I64_extend_i32_s(ta)
	Y7 = av*dK + mw*mw + aw*dL + mx*xa + gj*base.I64_extend_i32_s(s8<<(uint(ct)%32)) + ax*jd
	gk = 33554432
	Y8 = Y7 + gk
	gl = 26
	Y9 = av*dL + jc*w8 + qw*aw + gj*w9 + ax*gi + Y8>>(uint(gl)%64)
	my = 16777216
	Za = Y9 + my
	mz = 25
	Zb = dK*w8 + dL*jc + jd*av + gi*aw + gj*qv + ax*w9 + Za>>(uint(mz)%64)
	Zc = Zb + gk
	mA = 4227858432
	arL = Zb - Zc&mA
	*(*uint32)(unsafe.Add(a, uint32(FD))) = uint32(arL)
	Zd = base.I64_extend_i32_s(FM)
	xb = base.I64_extend_i32_s(s8 * FQ)
	xc = base.I64_extend_i32_s(FH << (uint(ct) % 32))
	Ze = base.I64_extend_i32_s(FN)
	Zf = base.I64_extend_i32_s(s7*s9)*qw + Ze*Ze + xb*xc + dK*mx + gj*jc + av*ax
	Zg = Zf + gk
	Zh = jd*xb + aw*Zd + dL*mx + gj*dK + ax*mw + Zg>>(uint(gl)%64)
	Zi = Zh + my
	Zj = aw*mw + av*Zd + xb*gi + jd*mx + gj*xc + ax*dK + Zi>>(uint(mz)%64)
	Zk = Zj + gk
	arM = Zj - Zk&mA
	*(*uint32)(unsafe.Add(a, uint32(FI))) = uint32(arM)
	Zl = jc*qw + dL*dK + av*gi + aw*xa + ax*qv + Zc>>(uint(gl)%64)
	Zm = Zl + my
	mB = 4261412864
	arN = Zl - Zm&mB
	*(*uint32)(unsafe.Add(a, uint32(FT))) = uint32(arN)
	Zn = aw*w8 + av*mw + gi*mx + gj*jd + ax*dL + Zk>>(uint(gl)%64)
	Zo = Zn + my
	arO = Zn - Zo&mB
	*(*uint32)(unsafe.Add(a, uint32(FE))) = uint32(arO)
	Zp = base.I64_extend_i32_s(FS)
	Zq = gi*jc + dL*dL + dK*jd + av*w9 + aw*qv + ax*Zp + Zm>>(uint(mz)%64)
	Zr = Zq + gk
	arP = Zq - Zr&mA
	*(*uint32)(unsafe.Add(a, uint32(FO))) = uint32(arP)
	Zs = -67108864
	Zt = Y7 - Y8&Zs + Zo>>(uint(mz)%64)
	Zu = Zt + gk
	arQ = Y9 - Za&mB + int64(uint64(Zu)>>(uint(gl)%64))
	*(*uint32)(unsafe.Add(a, uint32(FK))) = uint32(arQ)
	arR = Zt - Zu&mA
	*(*uint32)(unsafe.Add(a, uint32(FG))) = uint32(arR)
	Zv = dK*gi + qw*xc + jc*xa + av*qv + aw*Zp + Zr>>(uint(gl)%64)
	Zw = Zv + my
	arS = Zv - Zw&mB
	*(*uint32)(unsafe.Add(a, uint32(FR))) = uint32(arS)
	Zx = Zf - Zg&Zs + Zw>>(uint(mz)%64)*19
	Zy = Zx + gk
	arT = Zh - Zi&mB + int64(uint64(Zy)>>(uint(gl)%64))
	*(*uint32)(unsafe.Add(a, uint32(FL))) = uint32(arT)
	arU = Zx - Zy&mA
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(arU)
	FU = b + 24
	FV = b + 12
	FW = *(*int32)(unsafe.Add(a, uint32(FV)))
	cu = 1
	dM = base.I64_extend_i32_s(FW << (uint(cu) % 32))
	xd = base.I64_extend_i32_s(FW)
	FX = b + 16
	FY = *(*int32)(unsafe.Add(a, uint32(FX)))
	dN = base.I64_extend_i32_s(FY)
	FZ = b + 8
	F0 = *(*int32)(unsafe.Add(a, uint32(FZ)))
	je = base.I64_extend_i32_s(F0 << (uint(cu) % 32))
	F1 = b + 20
	tb = *(*int32)(unsafe.Add(a, uint32(F1)))
	jf = base.I64_extend_i32_s(tb << (uint(cu) % 32))
	F2 = b + 4
	F3 = *(*int32)(unsafe.Add(a, uint32(F2)))
	ay = base.I64_extend_i32_s(F3 << (uint(cu) % 32))
	tc = *(*int32)(unsafe.Add(a, uint32(FU)))
	gm = base.I64_extend_i32_s(tc)
	F4 = *(*int32)(unsafe.Add(a, uint32(b)))
	az = base.I64_extend_i32_s(F4 << (uint(cu) % 32))
	F5 = b + 32
	F6 = *(*int32)(unsafe.Add(a, uint32(F5)))
	F7 = 19
	gn = base.I64_extend_i32_s(F6 * F7)
	qx = base.I64_extend_i32_s(F6)
	F8 = b + 36
	F9 = *(*int32)(unsafe.Add(a, uint32(F8)))
	td = 38
	aA = base.I64_extend_i32_s(F9 * td)
	Ga = b + 28
	te = *(*int32)(unsafe.Add(a, uint32(Ga)))
	xe = base.I64_extend_i32_s(te << (uint(cu) % 32))
	qy = base.I64_extend_i32_s(tb)
	mC = base.I64_extend_i32_s(F0)
	mD = base.I64_extend_i32_s(te * td)
	xf = base.I64_extend_i32_s(te)
	Zz = ay*dM + mC*mC + az*dN + mD*xf + gn*base.I64_extend_i32_s(tc<<(uint(cu)%32)) + aA*jf
	gp = 33554432
	ZA = Zz + gp
	gq = 26
	ZB = ay*dN + je*xd + qy*az + gn*xe + aA*gm + ZA>>(uint(gq)%64)
	mE = 16777216
	ZC = ZB + mE
	mF = 25
	ZD = dM*xd + dN*je + jf*ay + gm*az + gn*qx + aA*xe + ZC>>(uint(mF)%64)
	ZE = ZD + gp
	mG = 4227858432
	arV = ZD - ZE&mG
	*(*uint32)(unsafe.Add(a, uint32(FU))) = uint32(arV)
	ZF = base.I64_extend_i32_s(F3)
	xg = base.I64_extend_i32_s(tc * F7)
	xh = base.I64_extend_i32_s(FY << (uint(cu) % 32))
	ZG = base.I64_extend_i32_s(F4)
	ZH = base.I64_extend_i32_s(tb*td)*qy + ZG*ZG + xg*xh + dM*mD + gn*je + ay*aA
	ZI = ZH + gp
	ZJ = jf*xg + az*ZF + dN*mD + gn*dM + aA*mC + ZI>>(uint(gq)%64)
	ZK = ZJ + mE
	ZL = az*mC + ay*ZF + xg*gm + jf*mD + gn*xh + aA*dM + ZK>>(uint(mF)%64)
	ZM = ZL + gp
	arW = ZL - ZM&mG
	*(*uint32)(unsafe.Add(a, uint32(FZ))) = uint32(arW)
	ZN = je*qy + dN*dM + ay*gm + az*xf + aA*qx + ZE>>(uint(gq)%64)
	ZO = ZN + mE
	mH = 4261412864
	arX = ZN - ZO&mH
	*(*uint32)(unsafe.Add(a, uint32(Ga))) = uint32(arX)
	ZP = az*xd + ay*mC + gm*mD + gn*jf + aA*dN + ZM>>(uint(gq)%64)
	ZQ = ZP + mE
	arY = ZP - ZQ&mH
	*(*uint32)(unsafe.Add(a, uint32(FV))) = uint32(arY)
	ZR = base.I64_extend_i32_s(F9)
	ZS = gm*je + dN*dN + dM*jf + ay*xe + az*qx + aA*ZR + ZO>>(uint(mF)%64)
	ZT = ZS + gp
	arZ = ZS - ZT&mG
	*(*uint32)(unsafe.Add(a, uint32(F5))) = uint32(arZ)
	ZU = -67108864
	ZV = Zz - ZA&ZU + ZQ>>(uint(mF)%64)
	ZW = ZV + gp
	ar0 = ZB - ZC&mH + int64(uint64(ZW)>>(uint(gq)%64))
	*(*uint32)(unsafe.Add(a, uint32(F1))) = uint32(ar0)
	ar1 = ZV - ZW&mG
	*(*uint32)(unsafe.Add(a, uint32(FX))) = uint32(ar1)
	ZX = dM*gm + qy*xh + je*xf + ay*qx + az*ZR + ZT>>(uint(gq)%64)
	ZY = ZX + mE
	ar2 = ZX - ZY&mH
	*(*uint32)(unsafe.Add(a, uint32(F8))) = uint32(ar2)
	ZZ = ZH - ZI&ZU + ZY>>(uint(mF)%64)*19
	Z0 = ZZ + gp
	ar3 = ZJ - ZK&mH + int64(uint64(Z0)>>(uint(gq)%64))
	*(*uint32)(unsafe.Add(a, uint32(F2))) = uint32(ar3)
	ar4 = ZZ - Z0&mG
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(ar4)
	Gb = b + 24
	Gc = b + 12
	Gd = *(*int32)(unsafe.Add(a, uint32(Gc)))
	cv = 1
	dO = base.I64_extend_i32_s(Gd << (uint(cv) % 32))
	xi = base.I64_extend_i32_s(Gd)
	Ge = b + 16
	Gf = *(*int32)(unsafe.Add(a, uint32(Ge)))
	dP = base.I64_extend_i32_s(Gf)
	Gg = b + 8
	Gh = *(*int32)(unsafe.Add(a, uint32(Gg)))
	jg = base.I64_extend_i32_s(Gh << (uint(cv) % 32))
	Gi = b + 20
	tf = *(*int32)(unsafe.Add(a, uint32(Gi)))
	jh = base.I64_extend_i32_s(tf << (uint(cv) % 32))
	Gj = b + 4
	Gk = *(*int32)(unsafe.Add(a, uint32(Gj)))
	aB = base.I64_extend_i32_s(Gk << (uint(cv) % 32))
	tg = *(*int32)(unsafe.Add(a, uint32(Gb)))
	gr = base.I64_extend_i32_s(tg)
	Gl = *(*int32)(unsafe.Add(a, uint32(b)))
	aC = base.I64_extend_i32_s(Gl << (uint(cv) % 32))
	Gm = b + 32
	Gn = *(*int32)(unsafe.Add(a, uint32(Gm)))
	Go = 19
	gs = base.I64_extend_i32_s(Gn * Go)
	qz = base.I64_extend_i32_s(Gn)
	Gp = b + 36
	Gq = *(*int32)(unsafe.Add(a, uint32(Gp)))
	th = 38
	aD = base.I64_extend_i32_s(Gq * th)
	Gr = b + 28
	ti = *(*int32)(unsafe.Add(a, uint32(Gr)))
	xj = base.I64_extend_i32_s(ti << (uint(cv) % 32))
	qA = base.I64_extend_i32_s(tf)
	mI = base.I64_extend_i32_s(Gh)
	mJ = base.I64_extend_i32_s(ti * th)
	xk = base.I64_extend_i32_s(ti)
	Z1 = aB*dO + mI*mI + aC*dP + mJ*xk + gs*base.I64_extend_i32_s(tg<<(uint(cv)%32)) + aD*jh
	gt = 33554432
	Z2 = Z1 + gt
	gu = 26
	Z3 = aB*dP + jg*xi + qA*aC + gs*xj + aD*gr + Z2>>(uint(gu)%64)
	mK = 16777216
	Z4 = Z3 + mK
	mL = 25
	Z5 = dO*xi + dP*jg + jh*aB + gr*aC + gs*qz + aD*xj + Z4>>(uint(mL)%64)
	Z6 = Z5 + gt
	mM = 4227858432
	ar5 = Z5 - Z6&mM
	*(*uint32)(unsafe.Add(a, uint32(Gb))) = uint32(ar5)
	Z7 = base.I64_extend_i32_s(Gk)
	xl = base.I64_extend_i32_s(tg * Go)
	xm = base.I64_extend_i32_s(Gf << (uint(cv) % 32))
	Z8 = base.I64_extend_i32_s(Gl)
	Z9 = base.I64_extend_i32_s(tf*th)*qA + Z8*Z8 + xl*xm + dO*mJ + gs*jg + aB*aD
	aaa = Z9 + gt
	aab = jh*xl + aC*Z7 + dP*mJ + gs*dO + aD*mI + aaa>>(uint(gu)%64)
	aac = aab + mK
	aad = aC*mI + aB*Z7 + xl*gr + jh*mJ + gs*xm + aD*dO + aac>>(uint(mL)%64)
	aae = aad + gt
	ar6 = aad - aae&mM
	*(*uint32)(unsafe.Add(a, uint32(Gg))) = uint32(ar6)
	aaf = jg*qA + dP*dO + aB*gr + aC*xk + aD*qz + Z6>>(uint(gu)%64)
	aag = aaf + mK
	mN = 4261412864
	ar7 = aaf - aag&mN
	*(*uint32)(unsafe.Add(a, uint32(Gr))) = uint32(ar7)
	aah = aC*xi + aB*mI + gr*mJ + gs*jh + aD*dP + aae>>(uint(gu)%64)
	aai = aah + mK
	ar8 = aah - aai&mN
	*(*uint32)(unsafe.Add(a, uint32(Gc))) = uint32(ar8)
	aaj = base.I64_extend_i32_s(Gq)
	aak = gr*jg + dP*dP + dO*jh + aB*xj + aC*qz + aD*aaj + aag>>(uint(mL)%64)
	aal = aak + gt
	ar9 = aak - aal&mM
	*(*uint32)(unsafe.Add(a, uint32(Gm))) = uint32(ar9)
	aam = -67108864
	aan = Z1 - Z2&aam + aai>>(uint(mL)%64)
	aao = aan + gt
	asa = Z3 - Z4&mN + int64(uint64(aao)>>(uint(gu)%64))
	*(*uint32)(unsafe.Add(a, uint32(Gi))) = uint32(asa)
	asb = aan - aao&mM
	*(*uint32)(unsafe.Add(a, uint32(Ge))) = uint32(asb)
	aap = dO*gr + qA*xm + jg*xk + aB*qz + aC*aaj + aal>>(uint(gu)%64)
	aaq = aap + mK
	asc = aap - aaq&mN
	*(*uint32)(unsafe.Add(a, uint32(Gp))) = uint32(asc)
	aar = Z9 - aaa&aam + aaq>>(uint(mL)%64)*19
	aas = aar + gt
	asd = aab - aac&mN + int64(uint64(aas)>>(uint(gu)%64))
	*(*uint32)(unsafe.Add(a, uint32(Gj))) = uint32(asd)
	ase = aar - aas&mM
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(ase)
	Gs = b + 24
	Gt = b + 12
	Gu = *(*int32)(unsafe.Add(a, uint32(Gt)))
	cw = 1
	dQ = base.I64_extend_i32_s(Gu << (uint(cw) % 32))
	xn = base.I64_extend_i32_s(Gu)
	Gv = b + 16
	Gw = *(*int32)(unsafe.Add(a, uint32(Gv)))
	dR = base.I64_extend_i32_s(Gw)
	Gx = b + 8
	Gy = *(*int32)(unsafe.Add(a, uint32(Gx)))
	ji = base.I64_extend_i32_s(Gy << (uint(cw) % 32))
	Gz = b + 20
	tj = *(*int32)(unsafe.Add(a, uint32(Gz)))
	jj = base.I64_extend_i32_s(tj << (uint(cw) % 32))
	GA = b + 4
	GB = *(*int32)(unsafe.Add(a, uint32(GA)))
	aE = base.I64_extend_i32_s(GB << (uint(cw) % 32))
	tk = *(*int32)(unsafe.Add(a, uint32(Gs)))
	gv = base.I64_extend_i32_s(tk)
	GC = *(*int32)(unsafe.Add(a, uint32(b)))
	aF = base.I64_extend_i32_s(GC << (uint(cw) % 32))
	GD = b + 32
	GE = *(*int32)(unsafe.Add(a, uint32(GD)))
	GF = 19
	gw = base.I64_extend_i32_s(GE * GF)
	qB = base.I64_extend_i32_s(GE)
	GG = b + 36
	GH = *(*int32)(unsafe.Add(a, uint32(GG)))
	tl = 38
	aG = base.I64_extend_i32_s(GH * tl)
	GI = b + 28
	tm = *(*int32)(unsafe.Add(a, uint32(GI)))
	xo = base.I64_extend_i32_s(tm << (uint(cw) % 32))
	qC = base.I64_extend_i32_s(tj)
	mO = base.I64_extend_i32_s(Gy)
	mP = base.I64_extend_i32_s(tm * tl)
	xp = base.I64_extend_i32_s(tm)
	aat = aE*dQ + mO*mO + aF*dR + mP*xp + gw*base.I64_extend_i32_s(tk<<(uint(cw)%32)) + aG*jj
	gx = 33554432
	aau = aat + gx
	gy = 26
	aav = aE*dR + ji*xn + qC*aF + gw*xo + aG*gv + aau>>(uint(gy)%64)
	mQ = 16777216
	aaw = aav + mQ
	mR = 25
	aax = dQ*xn + dR*ji + jj*aE + gv*aF + gw*qB + aG*xo + aaw>>(uint(mR)%64)
	aay = aax + gx
	mS = 4227858432
	asf = aax - aay&mS
	*(*uint32)(unsafe.Add(a, uint32(Gs))) = uint32(asf)
	aaz = base.I64_extend_i32_s(GB)
	xq = base.I64_extend_i32_s(tk * GF)
	xr = base.I64_extend_i32_s(Gw << (uint(cw) % 32))
	aaA = base.I64_extend_i32_s(GC)
	aaB = base.I64_extend_i32_s(tj*tl)*qC + aaA*aaA + xq*xr + dQ*mP + gw*ji + aE*aG
	aaC = aaB + gx
	aaD = jj*xq + aF*aaz + dR*mP + gw*dQ + aG*mO + aaC>>(uint(gy)%64)
	aaE = aaD + mQ
	aaF = aF*mO + aE*aaz + xq*gv + jj*mP + gw*xr + aG*dQ + aaE>>(uint(mR)%64)
	aaG = aaF + gx
	asg = aaF - aaG&mS
	*(*uint32)(unsafe.Add(a, uint32(Gx))) = uint32(asg)
	aaH = ji*qC + dR*dQ + aE*gv + aF*xp + aG*qB + aay>>(uint(gy)%64)
	aaI = aaH + mQ
	mT = 4261412864
	ash = aaH - aaI&mT
	*(*uint32)(unsafe.Add(a, uint32(GI))) = uint32(ash)
	aaJ = aF*xn + aE*mO + gv*mP + gw*jj + aG*dR + aaG>>(uint(gy)%64)
	aaK = aaJ + mQ
	asi = aaJ - aaK&mT
	*(*uint32)(unsafe.Add(a, uint32(Gt))) = uint32(asi)
	aaL = base.I64_extend_i32_s(GH)
	aaM = gv*ji + dR*dR + dQ*jj + aE*xo + aF*qB + aG*aaL + aaI>>(uint(mR)%64)
	aaN = aaM + gx
	asj = aaM - aaN&mS
	*(*uint32)(unsafe.Add(a, uint32(GD))) = uint32(asj)
	aaO = -67108864
	aaP = aat - aau&aaO + aaK>>(uint(mR)%64)
	aaQ = aaP + gx
	ask = aav - aaw&mT + int64(uint64(aaQ)>>(uint(gy)%64))
	*(*uint32)(unsafe.Add(a, uint32(Gz))) = uint32(ask)
	asl = aaP - aaQ&mS
	*(*uint32)(unsafe.Add(a, uint32(Gv))) = uint32(asl)
	aaR = dQ*gv + qC*xr + ji*xp + aE*qB + aF*aaL + aaN>>(uint(gy)%64)
	aaS = aaR + mQ
	asm = aaR - aaS&mT
	*(*uint32)(unsafe.Add(a, uint32(GG))) = uint32(asm)
	aaT = aaB - aaC&aaO + aaS>>(uint(mR)%64)*19
	aaU = aaT + gx
	asn = aaD - aaE&mT + int64(uint64(aaU)>>(uint(gy)%64))
	*(*uint32)(unsafe.Add(a, uint32(GA))) = uint32(asn)
	aso = aaT - aaU&mS
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(aso)
	GJ = b + 24
	GK = b + 12
	GL = *(*int32)(unsafe.Add(a, uint32(GK)))
	cx = 1
	dS = base.I64_extend_i32_s(GL << (uint(cx) % 32))
	xs = base.I64_extend_i32_s(GL)
	GM = b + 16
	GN = *(*int32)(unsafe.Add(a, uint32(GM)))
	dT = base.I64_extend_i32_s(GN)
	GO = b + 8
	GP = *(*int32)(unsafe.Add(a, uint32(GO)))
	jk = base.I64_extend_i32_s(GP << (uint(cx) % 32))
	GQ = b + 20
	tn = *(*int32)(unsafe.Add(a, uint32(GQ)))
	jl = base.I64_extend_i32_s(tn << (uint(cx) % 32))
	GR = b + 4
	GS = *(*int32)(unsafe.Add(a, uint32(GR)))
	aH = base.I64_extend_i32_s(GS << (uint(cx) % 32))
	to = *(*int32)(unsafe.Add(a, uint32(GJ)))
	gz = base.I64_extend_i32_s(to)
	GT = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = base.I64_extend_i32_s(GT << (uint(cx) % 32))
	GU = b + 32
	GV = *(*int32)(unsafe.Add(a, uint32(GU)))
	GW = 19
	gA = base.I64_extend_i32_s(GV * GW)
	qD = base.I64_extend_i32_s(GV)
	GX = b + 36
	GY = *(*int32)(unsafe.Add(a, uint32(GX)))
	tp = 38
	aJ = base.I64_extend_i32_s(GY * tp)
	GZ = b + 28
	tq = *(*int32)(unsafe.Add(a, uint32(GZ)))
	xt = base.I64_extend_i32_s(tq << (uint(cx) % 32))
	qE = base.I64_extend_i32_s(tn)
	mU = base.I64_extend_i32_s(GP)
	mV = base.I64_extend_i32_s(tq * tp)
	xu = base.I64_extend_i32_s(tq)
	aaV = aH*dS + mU*mU + aI*dT + mV*xu + gA*base.I64_extend_i32_s(to<<(uint(cx)%32)) + aJ*jl
	gB = 33554432
	aaW = aaV + gB
	gC = 26
	aaX = aH*dT + jk*xs + qE*aI + gA*xt + aJ*gz + aaW>>(uint(gC)%64)
	mW = 16777216
	aaY = aaX + mW
	mX = 25
	aaZ = dS*xs + dT*jk + jl*aH + gz*aI + gA*qD + aJ*xt + aaY>>(uint(mX)%64)
	aa0 = aaZ + gB
	mY = 4227858432
	asp = aaZ - aa0&mY
	*(*uint32)(unsafe.Add(a, uint32(GJ))) = uint32(asp)
	aa1 = base.I64_extend_i32_s(GS)
	xv = base.I64_extend_i32_s(to * GW)
	xw = base.I64_extend_i32_s(GN << (uint(cx) % 32))
	aa2 = base.I64_extend_i32_s(GT)
	aa3 = base.I64_extend_i32_s(tn*tp)*qE + aa2*aa2 + xv*xw + dS*mV + gA*jk + aH*aJ
	aa4 = aa3 + gB
	aa5 = jl*xv + aI*aa1 + dT*mV + gA*dS + aJ*mU + aa4>>(uint(gC)%64)
	aa6 = aa5 + mW
	aa7 = aI*mU + aH*aa1 + xv*gz + jl*mV + gA*xw + aJ*dS + aa6>>(uint(mX)%64)
	aa8 = aa7 + gB
	asq = aa7 - aa8&mY
	*(*uint32)(unsafe.Add(a, uint32(GO))) = uint32(asq)
	aa9 = jk*qE + dT*dS + aH*gz + aI*xu + aJ*qD + aa0>>(uint(gC)%64)
	aba = aa9 + mW
	mZ = 4261412864
	asr = aa9 - aba&mZ
	*(*uint32)(unsafe.Add(a, uint32(GZ))) = uint32(asr)
	abb = aI*xs + aH*mU + gz*mV + gA*jl + aJ*dT + aa8>>(uint(gC)%64)
	abc = abb + mW
	ass = abb - abc&mZ
	*(*uint32)(unsafe.Add(a, uint32(GK))) = uint32(ass)
	abd = base.I64_extend_i32_s(GY)
	abe = gz*jk + dT*dT + dS*jl + aH*xt + aI*qD + aJ*abd + aba>>(uint(mX)%64)
	abf = abe + gB
	ast = abe - abf&mY
	*(*uint32)(unsafe.Add(a, uint32(GU))) = uint32(ast)
	abg = -67108864
	abh = aaV - aaW&abg + abc>>(uint(mX)%64)
	abi = abh + gB
	asu = aaX - aaY&mZ + int64(uint64(abi)>>(uint(gC)%64))
	*(*uint32)(unsafe.Add(a, uint32(GQ))) = uint32(asu)
	asv = abh - abi&mY
	*(*uint32)(unsafe.Add(a, uint32(GM))) = uint32(asv)
	abj = dS*gz + qE*xw + jk*xu + aH*qD + aI*abd + abf>>(uint(gC)%64)
	abk = abj + mW
	asw = abj - abk&mZ
	*(*uint32)(unsafe.Add(a, uint32(GX))) = uint32(asw)
	abl = aa3 - aa4&abg + abk>>(uint(mX)%64)*19
	abm = abl + gB
	asx = aa5 - aa6&mZ + int64(uint64(abm)>>(uint(gC)%64))
	*(*uint32)(unsafe.Add(a, uint32(GR))) = uint32(asx)
	asy = abl - abm&mY
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(asy)
	G1 = b + 24
	G2 = b + 12
	G3 = *(*int32)(unsafe.Add(a, uint32(G2)))
	cy = 1
	dU = base.I64_extend_i32_s(G3 << (uint(cy) % 32))
	xx = base.I64_extend_i32_s(G3)
	G4 = b + 16
	G5 = *(*int32)(unsafe.Add(a, uint32(G4)))
	dV = base.I64_extend_i32_s(G5)
	G6 = b + 8
	G7 = *(*int32)(unsafe.Add(a, uint32(G6)))
	jm = base.I64_extend_i32_s(G7 << (uint(cy) % 32))
	G8 = b + 20
	tr = *(*int32)(unsafe.Add(a, uint32(G8)))
	jn = base.I64_extend_i32_s(tr << (uint(cy) % 32))
	G9 = b + 4
	Ha = *(*int32)(unsafe.Add(a, uint32(G9)))
	aK = base.I64_extend_i32_s(Ha << (uint(cy) % 32))
	ts = *(*int32)(unsafe.Add(a, uint32(G1)))
	gD = base.I64_extend_i32_s(ts)
	Hb = *(*int32)(unsafe.Add(a, uint32(b)))
	aL = base.I64_extend_i32_s(Hb << (uint(cy) % 32))
	Hc = b + 32
	Hd = *(*int32)(unsafe.Add(a, uint32(Hc)))
	He = 19
	gE = base.I64_extend_i32_s(Hd * He)
	qF = base.I64_extend_i32_s(Hd)
	Hf = b + 36
	Hg = *(*int32)(unsafe.Add(a, uint32(Hf)))
	tt = 38
	aM = base.I64_extend_i32_s(Hg * tt)
	Hh = b + 28
	tu = *(*int32)(unsafe.Add(a, uint32(Hh)))
	xy = base.I64_extend_i32_s(tu << (uint(cy) % 32))
	qG = base.I64_extend_i32_s(tr)
	m0 = base.I64_extend_i32_s(G7)
	m1 = base.I64_extend_i32_s(tu * tt)
	xz = base.I64_extend_i32_s(tu)
	abn = aK*dU + m0*m0 + aL*dV + m1*xz + gE*base.I64_extend_i32_s(ts<<(uint(cy)%32)) + aM*jn
	gF = 33554432
	abo = abn + gF
	gG = 26
	abp = aK*dV + jm*xx + qG*aL + gE*xy + aM*gD + abo>>(uint(gG)%64)
	m2 = 16777216
	abq = abp + m2
	m3 = 25
	abr = dU*xx + dV*jm + jn*aK + gD*aL + gE*qF + aM*xy + abq>>(uint(m3)%64)
	abs = abr + gF
	m4 = 4227858432
	asz = abr - abs&m4
	*(*uint32)(unsafe.Add(a, uint32(G1))) = uint32(asz)
	abt = base.I64_extend_i32_s(Ha)
	xA = base.I64_extend_i32_s(ts * He)
	xB = base.I64_extend_i32_s(G5 << (uint(cy) % 32))
	abu = base.I64_extend_i32_s(Hb)
	abv = base.I64_extend_i32_s(tr*tt)*qG + abu*abu + xA*xB + dU*m1 + gE*jm + aK*aM
	abw = abv + gF
	abx = jn*xA + aL*abt + dV*m1 + gE*dU + aM*m0 + abw>>(uint(gG)%64)
	aby = abx + m2
	abz = aL*m0 + aK*abt + xA*gD + jn*m1 + gE*xB + aM*dU + aby>>(uint(m3)%64)
	abA = abz + gF
	asA = abz - abA&m4
	*(*uint32)(unsafe.Add(a, uint32(G6))) = uint32(asA)
	abB = jm*qG + dV*dU + aK*gD + aL*xz + aM*qF + abs>>(uint(gG)%64)
	abC = abB + m2
	m5 = 4261412864
	asB = abB - abC&m5
	*(*uint32)(unsafe.Add(a, uint32(Hh))) = uint32(asB)
	abD = aL*xx + aK*m0 + gD*m1 + gE*jn + aM*dV + abA>>(uint(gG)%64)
	abE = abD + m2
	asC = abD - abE&m5
	*(*uint32)(unsafe.Add(a, uint32(G2))) = uint32(asC)
	abF = base.I64_extend_i32_s(Hg)
	abG = gD*jm + dV*dV + dU*jn + aK*xy + aL*qF + aM*abF + abC>>(uint(m3)%64)
	abH = abG + gF
	asD = abG - abH&m4
	*(*uint32)(unsafe.Add(a, uint32(Hc))) = uint32(asD)
	abI = -67108864
	abJ = abn - abo&abI + abE>>(uint(m3)%64)
	abK = abJ + gF
	asE = abp - abq&m5 + int64(uint64(abK)>>(uint(gG)%64))
	*(*uint32)(unsafe.Add(a, uint32(G8))) = uint32(asE)
	asF = abJ - abK&m4
	*(*uint32)(unsafe.Add(a, uint32(G4))) = uint32(asF)
	abL = dU*gD + qG*xB + jm*xz + aK*qF + aL*abF + abH>>(uint(gG)%64)
	abM = abL + m2
	asG = abL - abM&m5
	*(*uint32)(unsafe.Add(a, uint32(Hf))) = uint32(asG)
	abN = abv - abw&abI + abM>>(uint(m3)%64)*19
	abO = abN + gF
	asH = abx - aby&m5 + int64(uint64(abO)>>(uint(gG)%64))
	*(*uint32)(unsafe.Add(a, uint32(G9))) = uint32(asH)
	asI = abN - abO&m4
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(asI)
	Hi = b + 24
	Hj = b + 12
	Hk = *(*int32)(unsafe.Add(a, uint32(Hj)))
	cz = 1
	dW = base.I64_extend_i32_s(Hk << (uint(cz) % 32))
	xC = base.I64_extend_i32_s(Hk)
	Hl = b + 16
	Hm = *(*int32)(unsafe.Add(a, uint32(Hl)))
	dX = base.I64_extend_i32_s(Hm)
	Hn = b + 8
	Ho = *(*int32)(unsafe.Add(a, uint32(Hn)))
	jo = base.I64_extend_i32_s(Ho << (uint(cz) % 32))
	Hp = b + 20
	tv = *(*int32)(unsafe.Add(a, uint32(Hp)))
	jp = base.I64_extend_i32_s(tv << (uint(cz) % 32))
	Hq = b + 4
	Hr = *(*int32)(unsafe.Add(a, uint32(Hq)))
	aN = base.I64_extend_i32_s(Hr << (uint(cz) % 32))
	tw = *(*int32)(unsafe.Add(a, uint32(Hi)))
	gH = base.I64_extend_i32_s(tw)
	Hs = *(*int32)(unsafe.Add(a, uint32(b)))
	aO = base.I64_extend_i32_s(Hs << (uint(cz) % 32))
	Ht = b + 32
	Hu = *(*int32)(unsafe.Add(a, uint32(Ht)))
	Hv = 19
	gI = base.I64_extend_i32_s(Hu * Hv)
	qH = base.I64_extend_i32_s(Hu)
	Hw = b + 36
	Hx = *(*int32)(unsafe.Add(a, uint32(Hw)))
	tx = 38
	aP = base.I64_extend_i32_s(Hx * tx)
	Hy = b + 28
	ty = *(*int32)(unsafe.Add(a, uint32(Hy)))
	xD = base.I64_extend_i32_s(ty << (uint(cz) % 32))
	qI = base.I64_extend_i32_s(tv)
	m6 = base.I64_extend_i32_s(Ho)
	m7 = base.I64_extend_i32_s(ty * tx)
	xE = base.I64_extend_i32_s(ty)
	abP = aN*dW + m6*m6 + aO*dX + m7*xE + gI*base.I64_extend_i32_s(tw<<(uint(cz)%32)) + aP*jp
	gJ = 33554432
	abQ = abP + gJ
	gK = 26
	abR = aN*dX + jo*xC + qI*aO + gI*xD + aP*gH + abQ>>(uint(gK)%64)
	m8 = 16777216
	abS = abR + m8
	m9 = 25
	abT = dW*xC + dX*jo + jp*aN + gH*aO + gI*qH + aP*xD + abS>>(uint(m9)%64)
	abU = abT + gJ
	na = 4227858432
	asJ = abT - abU&na
	*(*uint32)(unsafe.Add(a, uint32(Hi))) = uint32(asJ)
	abV = base.I64_extend_i32_s(Hr)
	xF = base.I64_extend_i32_s(tw * Hv)
	xG = base.I64_extend_i32_s(Hm << (uint(cz) % 32))
	abW = base.I64_extend_i32_s(Hs)
	abX = base.I64_extend_i32_s(tv*tx)*qI + abW*abW + xF*xG + dW*m7 + gI*jo + aN*aP
	abY = abX + gJ
	abZ = jp*xF + aO*abV + dX*m7 + gI*dW + aP*m6 + abY>>(uint(gK)%64)
	ab0 = abZ + m8
	ab1 = aO*m6 + aN*abV + xF*gH + jp*m7 + gI*xG + aP*dW + ab0>>(uint(m9)%64)
	ab2 = ab1 + gJ
	asK = ab1 - ab2&na
	*(*uint32)(unsafe.Add(a, uint32(Hn))) = uint32(asK)
	ab3 = jo*qI + dX*dW + aN*gH + aO*xE + aP*qH + abU>>(uint(gK)%64)
	ab4 = ab3 + m8
	nb = 4261412864
	asL = ab3 - ab4&nb
	*(*uint32)(unsafe.Add(a, uint32(Hy))) = uint32(asL)
	ab5 = aO*xC + aN*m6 + gH*m7 + gI*jp + aP*dX + ab2>>(uint(gK)%64)
	ab6 = ab5 + m8
	asM = ab5 - ab6&nb
	*(*uint32)(unsafe.Add(a, uint32(Hj))) = uint32(asM)
	ab7 = base.I64_extend_i32_s(Hx)
	ab8 = gH*jo + dX*dX + dW*jp + aN*xD + aO*qH + aP*ab7 + ab4>>(uint(m9)%64)
	ab9 = ab8 + gJ
	asN = ab8 - ab9&na
	*(*uint32)(unsafe.Add(a, uint32(Ht))) = uint32(asN)
	aca = -67108864
	acb = abP - abQ&aca + ab6>>(uint(m9)%64)
	acc = acb + gJ
	asO = abR - abS&nb + int64(uint64(acc)>>(uint(gK)%64))
	*(*uint32)(unsafe.Add(a, uint32(Hp))) = uint32(asO)
	asP = acb - acc&na
	*(*uint32)(unsafe.Add(a, uint32(Hl))) = uint32(asP)
	acd = dW*gH + qI*xG + jo*xE + aN*qH + aO*ab7 + ab9>>(uint(gK)%64)
	ace = acd + m8
	asQ = acd - ace&nb
	*(*uint32)(unsafe.Add(a, uint32(Hw))) = uint32(asQ)
	acf = abX - abY&aca + ace>>(uint(m9)%64)*19
	acg = acf + gJ
	asR = abZ - ab0&nb + int64(uint64(acg)>>(uint(gK)%64))
	*(*uint32)(unsafe.Add(a, uint32(Hq))) = uint32(asR)
	asS = acf - acg&na
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(asS)
	Hz = b + 24
	HA = b + 12
	HB = *(*int32)(unsafe.Add(a, uint32(HA)))
	cA = 1
	dY = base.I64_extend_i32_s(HB << (uint(cA) % 32))
	xH = base.I64_extend_i32_s(HB)
	HC = b + 16
	HD = *(*int32)(unsafe.Add(a, uint32(HC)))
	dZ = base.I64_extend_i32_s(HD)
	HE = b + 8
	HF = *(*int32)(unsafe.Add(a, uint32(HE)))
	jq = base.I64_extend_i32_s(HF << (uint(cA) % 32))
	HG = b + 20
	tz = *(*int32)(unsafe.Add(a, uint32(HG)))
	jr = base.I64_extend_i32_s(tz << (uint(cA) % 32))
	HH = b + 4
	HI = *(*int32)(unsafe.Add(a, uint32(HH)))
	aQ = base.I64_extend_i32_s(HI << (uint(cA) % 32))
	tA = *(*int32)(unsafe.Add(a, uint32(Hz)))
	gL = base.I64_extend_i32_s(tA)
	HJ = *(*int32)(unsafe.Add(a, uint32(b)))
	aR = base.I64_extend_i32_s(HJ << (uint(cA) % 32))
	HK = b + 32
	HL = *(*int32)(unsafe.Add(a, uint32(HK)))
	HM = 19
	gM = base.I64_extend_i32_s(HL * HM)
	qJ = base.I64_extend_i32_s(HL)
	HN = b + 36
	HO = *(*int32)(unsafe.Add(a, uint32(HN)))
	tB = 38
	aS = base.I64_extend_i32_s(HO * tB)
	HP = b + 28
	tC = *(*int32)(unsafe.Add(a, uint32(HP)))
	xI = base.I64_extend_i32_s(tC << (uint(cA) % 32))
	qK = base.I64_extend_i32_s(tz)
	nc = base.I64_extend_i32_s(HF)
	nd = base.I64_extend_i32_s(tC * tB)
	xJ = base.I64_extend_i32_s(tC)
	ach = aQ*dY + nc*nc + aR*dZ + nd*xJ + gM*base.I64_extend_i32_s(tA<<(uint(cA)%32)) + aS*jr
	gN = 33554432
	aci = ach + gN
	gO = 26
	acj = aQ*dZ + jq*xH + qK*aR + gM*xI + aS*gL + aci>>(uint(gO)%64)
	ne = 16777216
	ack = acj + ne
	nf = 25
	acl = dY*xH + dZ*jq + jr*aQ + gL*aR + gM*qJ + aS*xI + ack>>(uint(nf)%64)
	acm = acl + gN
	ng = 4227858432
	asT = acl - acm&ng
	*(*uint32)(unsafe.Add(a, uint32(Hz))) = uint32(asT)
	acn = base.I64_extend_i32_s(HI)
	xK = base.I64_extend_i32_s(tA * HM)
	xL = base.I64_extend_i32_s(HD << (uint(cA) % 32))
	aco = base.I64_extend_i32_s(HJ)
	acp = base.I64_extend_i32_s(tz*tB)*qK + aco*aco + xK*xL + dY*nd + gM*jq + aQ*aS
	acq = acp + gN
	acr = jr*xK + aR*acn + dZ*nd + gM*dY + aS*nc + acq>>(uint(gO)%64)
	acs = acr + ne
	act = aR*nc + aQ*acn + xK*gL + jr*nd + gM*xL + aS*dY + acs>>(uint(nf)%64)
	acu = act + gN
	asU = act - acu&ng
	*(*uint32)(unsafe.Add(a, uint32(HE))) = uint32(asU)
	acv = jq*qK + dZ*dY + aQ*gL + aR*xJ + aS*qJ + acm>>(uint(gO)%64)
	acw = acv + ne
	nh = 4261412864
	asV = acv - acw&nh
	*(*uint32)(unsafe.Add(a, uint32(HP))) = uint32(asV)
	acx = aR*xH + aQ*nc + gL*nd + gM*jr + aS*dZ + acu>>(uint(gO)%64)
	acy = acx + ne
	asW = acx - acy&nh
	*(*uint32)(unsafe.Add(a, uint32(HA))) = uint32(asW)
	acz = base.I64_extend_i32_s(HO)
	acA = gL*jq + dZ*dZ + dY*jr + aQ*xI + aR*qJ + aS*acz + acw>>(uint(nf)%64)
	acB = acA + gN
	asX = acA - acB&ng
	*(*uint32)(unsafe.Add(a, uint32(HK))) = uint32(asX)
	acC = -67108864
	acD = ach - aci&acC + acy>>(uint(nf)%64)
	acE = acD + gN
	asY = acj - ack&nh + int64(uint64(acE)>>(uint(gO)%64))
	*(*uint32)(unsafe.Add(a, uint32(HG))) = uint32(asY)
	asZ = acD - acE&ng
	*(*uint32)(unsafe.Add(a, uint32(HC))) = uint32(asZ)
	acF = dY*gL + qK*xL + jq*xJ + aQ*qJ + aR*acz + acB>>(uint(gO)%64)
	acG = acF + ne
	as0 = acF - acG&nh
	*(*uint32)(unsafe.Add(a, uint32(HN))) = uint32(as0)
	acH = acp - acq&acC + acG>>(uint(nf)%64)*19
	acI = acH + gN
	as1 = acr - acs&nh + int64(uint64(acI)>>(uint(gO)%64))
	*(*uint32)(unsafe.Add(a, uint32(HH))) = uint32(as1)
	as2 = acH - acI&ng
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(as2)
	HQ = b + 24
	HR = b + 12
	HS = *(*int32)(unsafe.Add(a, uint32(HR)))
	cB = 1
	d0 = base.I64_extend_i32_s(HS << (uint(cB) % 32))
	xM = base.I64_extend_i32_s(HS)
	HT = b + 16
	HU = *(*int32)(unsafe.Add(a, uint32(HT)))
	d1 = base.I64_extend_i32_s(HU)
	HV = b + 8
	HW = *(*int32)(unsafe.Add(a, uint32(HV)))
	js = base.I64_extend_i32_s(HW << (uint(cB) % 32))
	HX = b + 20
	tD = *(*int32)(unsafe.Add(a, uint32(HX)))
	jt = base.I64_extend_i32_s(tD << (uint(cB) % 32))
	HY = b + 4
	HZ = *(*int32)(unsafe.Add(a, uint32(HY)))
	aT = base.I64_extend_i32_s(HZ << (uint(cB) % 32))
	tE = *(*int32)(unsafe.Add(a, uint32(HQ)))
	gP = base.I64_extend_i32_s(tE)
	H0 = *(*int32)(unsafe.Add(a, uint32(b)))
	aU = base.I64_extend_i32_s(H0 << (uint(cB) % 32))
	H1 = b + 32
	H2 = *(*int32)(unsafe.Add(a, uint32(H1)))
	H3 = 19
	gQ = base.I64_extend_i32_s(H2 * H3)
	qL = base.I64_extend_i32_s(H2)
	H4 = b + 36
	H5 = *(*int32)(unsafe.Add(a, uint32(H4)))
	tF = 38
	aV = base.I64_extend_i32_s(H5 * tF)
	H6 = b + 28
	tG = *(*int32)(unsafe.Add(a, uint32(H6)))
	xN = base.I64_extend_i32_s(tG << (uint(cB) % 32))
	qM = base.I64_extend_i32_s(tD)
	ni = base.I64_extend_i32_s(HW)
	nj = base.I64_extend_i32_s(tG * tF)
	xO = base.I64_extend_i32_s(tG)
	acJ = aT*d0 + ni*ni + aU*d1 + nj*xO + gQ*base.I64_extend_i32_s(tE<<(uint(cB)%32)) + aV*jt
	gR = 33554432
	acK = acJ + gR
	gS = 26
	acL = aT*d1 + js*xM + qM*aU + gQ*xN + aV*gP + acK>>(uint(gS)%64)
	nk = 16777216
	acM = acL + nk
	nl = 25
	acN = d0*xM + d1*js + jt*aT + gP*aU + gQ*qL + aV*xN + acM>>(uint(nl)%64)
	acO = acN + gR
	nm = 4227858432
	as3 = acN - acO&nm
	*(*uint32)(unsafe.Add(a, uint32(HQ))) = uint32(as3)
	acP = base.I64_extend_i32_s(HZ)
	xP = base.I64_extend_i32_s(tE * H3)
	xQ = base.I64_extend_i32_s(HU << (uint(cB) % 32))
	acQ = base.I64_extend_i32_s(H0)
	acR = base.I64_extend_i32_s(tD*tF)*qM + acQ*acQ + xP*xQ + d0*nj + gQ*js + aT*aV
	acS = acR + gR
	acT = jt*xP + aU*acP + d1*nj + gQ*d0 + aV*ni + acS>>(uint(gS)%64)
	acU = acT + nk
	acV = aU*ni + aT*acP + xP*gP + jt*nj + gQ*xQ + aV*d0 + acU>>(uint(nl)%64)
	acW = acV + gR
	as4 = acV - acW&nm
	*(*uint32)(unsafe.Add(a, uint32(HV))) = uint32(as4)
	acX = js*qM + d1*d0 + aT*gP + aU*xO + aV*qL + acO>>(uint(gS)%64)
	acY = acX + nk
	nn = 4261412864
	as5 = acX - acY&nn
	*(*uint32)(unsafe.Add(a, uint32(H6))) = uint32(as5)
	acZ = aU*xM + aT*ni + gP*nj + gQ*jt + aV*d1 + acW>>(uint(gS)%64)
	ac0 = acZ + nk
	as6 = acZ - ac0&nn
	*(*uint32)(unsafe.Add(a, uint32(HR))) = uint32(as6)
	ac1 = base.I64_extend_i32_s(H5)
	ac2 = gP*js + d1*d1 + d0*jt + aT*xN + aU*qL + aV*ac1 + acY>>(uint(nl)%64)
	ac3 = ac2 + gR
	as7 = ac2 - ac3&nm
	*(*uint32)(unsafe.Add(a, uint32(H1))) = uint32(as7)
	ac4 = -67108864
	ac5 = acJ - acK&ac4 + ac0>>(uint(nl)%64)
	ac6 = ac5 + gR
	as8 = acL - acM&nn + int64(uint64(ac6)>>(uint(gS)%64))
	*(*uint32)(unsafe.Add(a, uint32(HX))) = uint32(as8)
	as9 = ac5 - ac6&nm
	*(*uint32)(unsafe.Add(a, uint32(HT))) = uint32(as9)
	ac7 = d0*gP + qM*xQ + js*xO + aT*qL + aU*ac1 + ac3>>(uint(gS)%64)
	ac8 = ac7 + nk
	ata = ac7 - ac8&nn
	*(*uint32)(unsafe.Add(a, uint32(H4))) = uint32(ata)
	ac9 = acR - acS&ac4 + ac8>>(uint(nl)%64)*19
	ada = ac9 + gR
	atb = acT - acU&nn + int64(uint64(ada)>>(uint(gS)%64))
	*(*uint32)(unsafe.Add(a, uint32(HY))) = uint32(atb)
	atc = ac9 - ada&nm
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(atc)
	H7 = b + 24
	H8 = b + 12
	H9 = *(*int32)(unsafe.Add(a, uint32(H8)))
	cC = 1
	d2 = base.I64_extend_i32_s(H9 << (uint(cC) % 32))
	xR = base.I64_extend_i32_s(H9)
	Ia = b + 16
	Ib = *(*int32)(unsafe.Add(a, uint32(Ia)))
	d3 = base.I64_extend_i32_s(Ib)
	Ic = b + 8
	Id = *(*int32)(unsafe.Add(a, uint32(Ic)))
	ju = base.I64_extend_i32_s(Id << (uint(cC) % 32))
	Ie = b + 20
	tH = *(*int32)(unsafe.Add(a, uint32(Ie)))
	jv = base.I64_extend_i32_s(tH << (uint(cC) % 32))
	If = b + 4
	Ig = *(*int32)(unsafe.Add(a, uint32(If)))
	aW = base.I64_extend_i32_s(Ig << (uint(cC) % 32))
	tI = *(*int32)(unsafe.Add(a, uint32(H7)))
	gT = base.I64_extend_i32_s(tI)
	Ih = *(*int32)(unsafe.Add(a, uint32(b)))
	aX = base.I64_extend_i32_s(Ih << (uint(cC) % 32))
	Ii = b + 32
	Ij = *(*int32)(unsafe.Add(a, uint32(Ii)))
	Ik = 19
	gU = base.I64_extend_i32_s(Ij * Ik)
	qN = base.I64_extend_i32_s(Ij)
	Il = b + 36
	Im = *(*int32)(unsafe.Add(a, uint32(Il)))
	tJ = 38
	aY = base.I64_extend_i32_s(Im * tJ)
	In = b + 28
	tK = *(*int32)(unsafe.Add(a, uint32(In)))
	xS = base.I64_extend_i32_s(tK << (uint(cC) % 32))
	qO = base.I64_extend_i32_s(tH)
	no = base.I64_extend_i32_s(Id)
	np = base.I64_extend_i32_s(tK * tJ)
	xT = base.I64_extend_i32_s(tK)
	adb = aW*d2 + no*no + aX*d3 + np*xT + gU*base.I64_extend_i32_s(tI<<(uint(cC)%32)) + aY*jv
	gV = 33554432
	adc = adb + gV
	gW = 26
	add = aW*d3 + ju*xR + qO*aX + gU*xS + aY*gT + adc>>(uint(gW)%64)
	nq = 16777216
	ade = add + nq
	nr = 25
	adf = d2*xR + d3*ju + jv*aW + gT*aX + gU*qN + aY*xS + ade>>(uint(nr)%64)
	adg = adf + gV
	ns = 4227858432
	atd = adf - adg&ns
	*(*uint32)(unsafe.Add(a, uint32(H7))) = uint32(atd)
	adh = base.I64_extend_i32_s(Ig)
	xU = base.I64_extend_i32_s(tI * Ik)
	xV = base.I64_extend_i32_s(Ib << (uint(cC) % 32))
	adi = base.I64_extend_i32_s(Ih)
	adj = base.I64_extend_i32_s(tH*tJ)*qO + adi*adi + xU*xV + d2*np + gU*ju + aW*aY
	adk = adj + gV
	adl = jv*xU + aX*adh + d3*np + gU*d2 + aY*no + adk>>(uint(gW)%64)
	adm = adl + nq
	adn = aX*no + aW*adh + xU*gT + jv*np + gU*xV + aY*d2 + adm>>(uint(nr)%64)
	ado = adn + gV
	ate = adn - ado&ns
	*(*uint32)(unsafe.Add(a, uint32(Ic))) = uint32(ate)
	adp = ju*qO + d3*d2 + aW*gT + aX*xT + aY*qN + adg>>(uint(gW)%64)
	adq = adp + nq
	nt = 4261412864
	atf = adp - adq&nt
	*(*uint32)(unsafe.Add(a, uint32(In))) = uint32(atf)
	adr = aX*xR + aW*no + gT*np + gU*jv + aY*d3 + ado>>(uint(gW)%64)
	ads = adr + nq
	atg = adr - ads&nt
	*(*uint32)(unsafe.Add(a, uint32(H8))) = uint32(atg)
	adt = base.I64_extend_i32_s(Im)
	adu = gT*ju + d3*d3 + d2*jv + aW*xS + aX*qN + aY*adt + adq>>(uint(nr)%64)
	adv = adu + gV
	ath = adu - adv&ns
	*(*uint32)(unsafe.Add(a, uint32(Ii))) = uint32(ath)
	adw = -67108864
	adx = adb - adc&adw + ads>>(uint(nr)%64)
	ady = adx + gV
	ati = add - ade&nt + int64(uint64(ady)>>(uint(gW)%64))
	*(*uint32)(unsafe.Add(a, uint32(Ie))) = uint32(ati)
	atj = adx - ady&ns
	*(*uint32)(unsafe.Add(a, uint32(Ia))) = uint32(atj)
	adz = d2*gT + qO*xV + ju*xT + aW*qN + aX*adt + adv>>(uint(gW)%64)
	adA = adz + nq
	atk = adz - adA&nt
	*(*uint32)(unsafe.Add(a, uint32(Il))) = uint32(atk)
	adB = adj - adk&adw + adA>>(uint(nr)%64)*19
	adC = adB + gV
	atl = adl - adm&nt + int64(uint64(adC)>>(uint(gW)%64))
	*(*uint32)(unsafe.Add(a, uint32(If))) = uint32(atl)
	atm = adB - adC&ns
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(atm)
	Io = b + 24
	Ip = b + 12
	Iq = *(*int32)(unsafe.Add(a, uint32(Ip)))
	cD = 1
	d4 = base.I64_extend_i32_s(Iq << (uint(cD) % 32))
	xW = base.I64_extend_i32_s(Iq)
	Ir = b + 16
	Is = *(*int32)(unsafe.Add(a, uint32(Ir)))
	d5 = base.I64_extend_i32_s(Is)
	It = b + 8
	Iu = *(*int32)(unsafe.Add(a, uint32(It)))
	jw = base.I64_extend_i32_s(Iu << (uint(cD) % 32))
	Iv = b + 20
	tL = *(*int32)(unsafe.Add(a, uint32(Iv)))
	jx = base.I64_extend_i32_s(tL << (uint(cD) % 32))
	Iw = b + 4
	Ix = *(*int32)(unsafe.Add(a, uint32(Iw)))
	aZ = base.I64_extend_i32_s(Ix << (uint(cD) % 32))
	tM = *(*int32)(unsafe.Add(a, uint32(Io)))
	gX = base.I64_extend_i32_s(tM)
	Iy = *(*int32)(unsafe.Add(a, uint32(b)))
	a0 = base.I64_extend_i32_s(Iy << (uint(cD) % 32))
	Iz = b + 32
	IA = *(*int32)(unsafe.Add(a, uint32(Iz)))
	IB = 19
	gY = base.I64_extend_i32_s(IA * IB)
	qP = base.I64_extend_i32_s(IA)
	IC = b + 36
	ID = *(*int32)(unsafe.Add(a, uint32(IC)))
	tN = 38
	a1 = base.I64_extend_i32_s(ID * tN)
	IE = b + 28
	tO = *(*int32)(unsafe.Add(a, uint32(IE)))
	xX = base.I64_extend_i32_s(tO << (uint(cD) % 32))
	qQ = base.I64_extend_i32_s(tL)
	nu = base.I64_extend_i32_s(Iu)
	nv = base.I64_extend_i32_s(tO * tN)
	xY = base.I64_extend_i32_s(tO)
	adD = aZ*d4 + nu*nu + a0*d5 + nv*xY + gY*base.I64_extend_i32_s(tM<<(uint(cD)%32)) + a1*jx
	gZ = 33554432
	adE = adD + gZ
	g0 = 26
	adF = aZ*d5 + jw*xW + qQ*a0 + gY*xX + a1*gX + adE>>(uint(g0)%64)
	nw = 16777216
	adG = adF + nw
	nx = 25
	adH = d4*xW + d5*jw + jx*aZ + gX*a0 + gY*qP + a1*xX + adG>>(uint(nx)%64)
	adI = adH + gZ
	ny = 4227858432
	atn = adH - adI&ny
	*(*uint32)(unsafe.Add(a, uint32(Io))) = uint32(atn)
	adJ = base.I64_extend_i32_s(Ix)
	xZ = base.I64_extend_i32_s(tM * IB)
	x0 = base.I64_extend_i32_s(Is << (uint(cD) % 32))
	adK = base.I64_extend_i32_s(Iy)
	adL = base.I64_extend_i32_s(tL*tN)*qQ + adK*adK + xZ*x0 + d4*nv + gY*jw + aZ*a1
	adM = adL + gZ
	adN = jx*xZ + a0*adJ + d5*nv + gY*d4 + a1*nu + adM>>(uint(g0)%64)
	adO = adN + nw
	adP = a0*nu + aZ*adJ + xZ*gX + jx*nv + gY*x0 + a1*d4 + adO>>(uint(nx)%64)
	adQ = adP + gZ
	ato = adP - adQ&ny
	*(*uint32)(unsafe.Add(a, uint32(It))) = uint32(ato)
	adR = jw*qQ + d5*d4 + aZ*gX + a0*xY + a1*qP + adI>>(uint(g0)%64)
	adS = adR + nw
	nz = 4261412864
	atp = adR - adS&nz
	*(*uint32)(unsafe.Add(a, uint32(IE))) = uint32(atp)
	adT = a0*xW + aZ*nu + gX*nv + gY*jx + a1*d5 + adQ>>(uint(g0)%64)
	adU = adT + nw
	atq = adT - adU&nz
	*(*uint32)(unsafe.Add(a, uint32(Ip))) = uint32(atq)
	adV = base.I64_extend_i32_s(ID)
	adW = gX*jw + d5*d5 + d4*jx + aZ*xX + a0*qP + a1*adV + adS>>(uint(nx)%64)
	adX = adW + gZ
	atr = adW - adX&ny
	*(*uint32)(unsafe.Add(a, uint32(Iz))) = uint32(atr)
	adY = -67108864
	adZ = adD - adE&adY + adU>>(uint(nx)%64)
	ad0 = adZ + gZ
	ats = adF - adG&nz + int64(uint64(ad0)>>(uint(g0)%64))
	*(*uint32)(unsafe.Add(a, uint32(Iv))) = uint32(ats)
	att = adZ - ad0&ny
	*(*uint32)(unsafe.Add(a, uint32(Ir))) = uint32(att)
	ad1 = d4*gX + qQ*x0 + jw*xY + aZ*qP + a0*adV + adX>>(uint(g0)%64)
	ad2 = ad1 + nw
	atu = ad1 - ad2&nz
	*(*uint32)(unsafe.Add(a, uint32(IC))) = uint32(atu)
	ad3 = adL - adM&adY + ad2>>(uint(nx)%64)*19
	ad4 = ad3 + gZ
	atv = adN - adO&nz + int64(uint64(ad4)>>(uint(g0)%64))
	*(*uint32)(unsafe.Add(a, uint32(Iw))) = uint32(atv)
	atw = ad3 - ad4&ny
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(atw)
	IF = b + 24
	IG = b + 12
	IH = *(*int32)(unsafe.Add(a, uint32(IG)))
	cE = 1
	d6 = base.I64_extend_i32_s(IH << (uint(cE) % 32))
	x1 = base.I64_extend_i32_s(IH)
	II = b + 16
	IJ = *(*int32)(unsafe.Add(a, uint32(II)))
	d7 = base.I64_extend_i32_s(IJ)
	IK = b + 8
	IL = *(*int32)(unsafe.Add(a, uint32(IK)))
	jy = base.I64_extend_i32_s(IL << (uint(cE) % 32))
	IM = b + 20
	tP = *(*int32)(unsafe.Add(a, uint32(IM)))
	jz = base.I64_extend_i32_s(tP << (uint(cE) % 32))
	IN = b + 4
	IO = *(*int32)(unsafe.Add(a, uint32(IN)))
	a2 = base.I64_extend_i32_s(IO << (uint(cE) % 32))
	tQ = *(*int32)(unsafe.Add(a, uint32(IF)))
	g1 = base.I64_extend_i32_s(tQ)
	IP = *(*int32)(unsafe.Add(a, uint32(b)))
	a3 = base.I64_extend_i32_s(IP << (uint(cE) % 32))
	IQ = b + 32
	IR = *(*int32)(unsafe.Add(a, uint32(IQ)))
	IS = 19
	g2 = base.I64_extend_i32_s(IR * IS)
	qR = base.I64_extend_i32_s(IR)
	IT = b + 36
	IU = *(*int32)(unsafe.Add(a, uint32(IT)))
	tR = 38
	a4 = base.I64_extend_i32_s(IU * tR)
	IV = b + 28
	tS = *(*int32)(unsafe.Add(a, uint32(IV)))
	x2 = base.I64_extend_i32_s(tS << (uint(cE) % 32))
	qS = base.I64_extend_i32_s(tP)
	nA = base.I64_extend_i32_s(IL)
	nB = base.I64_extend_i32_s(tS * tR)
	x3 = base.I64_extend_i32_s(tS)
	ad5 = a2*d6 + nA*nA + a3*d7 + nB*x3 + g2*base.I64_extend_i32_s(tQ<<(uint(cE)%32)) + a4*jz
	g3 = 33554432
	ad6 = ad5 + g3
	g4 = 26
	ad7 = a2*d7 + jy*x1 + qS*a3 + g2*x2 + a4*g1 + ad6>>(uint(g4)%64)
	nC = 16777216
	ad8 = ad7 + nC
	nD = 25
	ad9 = d6*x1 + d7*jy + jz*a2 + g1*a3 + g2*qR + a4*x2 + ad8>>(uint(nD)%64)
	aea = ad9 + g3
	nE = 4227858432
	atx = ad9 - aea&nE
	*(*uint32)(unsafe.Add(a, uint32(IF))) = uint32(atx)
	aeb = base.I64_extend_i32_s(IO)
	x4 = base.I64_extend_i32_s(tQ * IS)
	x5 = base.I64_extend_i32_s(IJ << (uint(cE) % 32))
	aec = base.I64_extend_i32_s(IP)
	aed = base.I64_extend_i32_s(tP*tR)*qS + aec*aec + x4*x5 + d6*nB + g2*jy + a2*a4
	aee = aed + g3
	aef = jz*x4 + a3*aeb + d7*nB + g2*d6 + a4*nA + aee>>(uint(g4)%64)
	aeg = aef + nC
	aeh = a3*nA + a2*aeb + x4*g1 + jz*nB + g2*x5 + a4*d6 + aeg>>(uint(nD)%64)
	aei = aeh + g3
	aty = aeh - aei&nE
	*(*uint32)(unsafe.Add(a, uint32(IK))) = uint32(aty)
	aej = jy*qS + d7*d6 + a2*g1 + a3*x3 + a4*qR + aea>>(uint(g4)%64)
	aek = aej + nC
	nF = 4261412864
	atz = aej - aek&nF
	*(*uint32)(unsafe.Add(a, uint32(IV))) = uint32(atz)
	ael = a3*x1 + a2*nA + g1*nB + g2*jz + a4*d7 + aei>>(uint(g4)%64)
	aem = ael + nC
	atA = ael - aem&nF
	*(*uint32)(unsafe.Add(a, uint32(IG))) = uint32(atA)
	aen = base.I64_extend_i32_s(IU)
	aeo = g1*jy + d7*d7 + d6*jz + a2*x2 + a3*qR + a4*aen + aek>>(uint(nD)%64)
	aep = aeo + g3
	atB = aeo - aep&nE
	*(*uint32)(unsafe.Add(a, uint32(IQ))) = uint32(atB)
	aeq = -67108864
	aer = ad5 - ad6&aeq + aem>>(uint(nD)%64)
	aes = aer + g3
	atC = ad7 - ad8&nF + int64(uint64(aes)>>(uint(g4)%64))
	*(*uint32)(unsafe.Add(a, uint32(IM))) = uint32(atC)
	atD = aer - aes&nE
	*(*uint32)(unsafe.Add(a, uint32(II))) = uint32(atD)
	aet = d6*g1 + qS*x5 + jy*x3 + a2*qR + a3*aen + aep>>(uint(g4)%64)
	aeu = aet + nC
	atE = aet - aeu&nF
	*(*uint32)(unsafe.Add(a, uint32(IT))) = uint32(atE)
	aev = aed - aee&aeq + aeu>>(uint(nD)%64)*19
	aew = aev + g3
	atF = aef - aeg&nF + int64(uint64(aew)>>(uint(g4)%64))
	*(*uint32)(unsafe.Add(a, uint32(IN))) = uint32(atF)
	atG = aev - aew&nE
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(atG)
	IW = b + 24
	IX = b + 12
	IY = *(*int32)(unsafe.Add(a, uint32(IX)))
	cF = 1
	d8 = base.I64_extend_i32_s(IY << (uint(cF) % 32))
	x6 = base.I64_extend_i32_s(IY)
	IZ = b + 16
	I0 = *(*int32)(unsafe.Add(a, uint32(IZ)))
	d9 = base.I64_extend_i32_s(I0)
	I1 = b + 8
	I2 = *(*int32)(unsafe.Add(a, uint32(I1)))
	jA = base.I64_extend_i32_s(I2 << (uint(cF) % 32))
	I3 = b + 20
	tT = *(*int32)(unsafe.Add(a, uint32(I3)))
	jB = base.I64_extend_i32_s(tT << (uint(cF) % 32))
	I4 = b + 4
	I5 = *(*int32)(unsafe.Add(a, uint32(I4)))
	a5 = base.I64_extend_i32_s(I5 << (uint(cF) % 32))
	tU = *(*int32)(unsafe.Add(a, uint32(IW)))
	g5 = base.I64_extend_i32_s(tU)
	I6 = *(*int32)(unsafe.Add(a, uint32(b)))
	a6 = base.I64_extend_i32_s(I6 << (uint(cF) % 32))
	I7 = b + 32
	I8 = *(*int32)(unsafe.Add(a, uint32(I7)))
	I9 = 19
	g6 = base.I64_extend_i32_s(I8 * I9)
	qT = base.I64_extend_i32_s(I8)
	Ja = b + 36
	Jb = *(*int32)(unsafe.Add(a, uint32(Ja)))
	tV = 38
	a7 = base.I64_extend_i32_s(Jb * tV)
	Jc = b + 28
	tW = *(*int32)(unsafe.Add(a, uint32(Jc)))
	x7 = base.I64_extend_i32_s(tW << (uint(cF) % 32))
	qU = base.I64_extend_i32_s(tT)
	nG = base.I64_extend_i32_s(I2)
	nH = base.I64_extend_i32_s(tW * tV)
	x8 = base.I64_extend_i32_s(tW)
	aex = a5*d8 + nG*nG + a6*d9 + nH*x8 + g6*base.I64_extend_i32_s(tU<<(uint(cF)%32)) + a7*jB
	g7 = 33554432
	aey = aex + g7
	g8 = 26
	aez = a5*d9 + jA*x6 + qU*a6 + g6*x7 + a7*g5 + aey>>(uint(g8)%64)
	nI = 16777216
	aeA = aez + nI
	nJ = 25
	aeB = d8*x6 + d9*jA + jB*a5 + g5*a6 + g6*qT + a7*x7 + aeA>>(uint(nJ)%64)
	aeC = aeB + g7
	nK = 4227858432
	atH = aeB - aeC&nK
	*(*uint32)(unsafe.Add(a, uint32(IW))) = uint32(atH)
	aeD = base.I64_extend_i32_s(I5)
	x9 = base.I64_extend_i32_s(tU * I9)
	ya = base.I64_extend_i32_s(I0 << (uint(cF) % 32))
	aeE = base.I64_extend_i32_s(I6)
	aeF = base.I64_extend_i32_s(tT*tV)*qU + aeE*aeE + x9*ya + d8*nH + g6*jA + a5*a7
	aeG = aeF + g7
	aeH = jB*x9 + a6*aeD + d9*nH + g6*d8 + a7*nG + aeG>>(uint(g8)%64)
	aeI = aeH + nI
	aeJ = a6*nG + a5*aeD + x9*g5 + jB*nH + g6*ya + a7*d8 + aeI>>(uint(nJ)%64)
	aeK = aeJ + g7
	atI = aeJ - aeK&nK
	*(*uint32)(unsafe.Add(a, uint32(I1))) = uint32(atI)
	aeL = jA*qU + d9*d8 + a5*g5 + a6*x8 + a7*qT + aeC>>(uint(g8)%64)
	aeM = aeL + nI
	nL = 4261412864
	atJ = aeL - aeM&nL
	*(*uint32)(unsafe.Add(a, uint32(Jc))) = uint32(atJ)
	aeN = a6*x6 + a5*nG + g5*nH + g6*jB + a7*d9 + aeK>>(uint(g8)%64)
	aeO = aeN + nI
	atK = aeN - aeO&nL
	*(*uint32)(unsafe.Add(a, uint32(IX))) = uint32(atK)
	aeP = base.I64_extend_i32_s(Jb)
	aeQ = g5*jA + d9*d9 + d8*jB + a5*x7 + a6*qT + a7*aeP + aeM>>(uint(nJ)%64)
	aeR = aeQ + g7
	atL = aeQ - aeR&nK
	*(*uint32)(unsafe.Add(a, uint32(I7))) = uint32(atL)
	aeS = -67108864
	aeT = aex - aey&aeS + aeO>>(uint(nJ)%64)
	aeU = aeT + g7
	atM = aez - aeA&nL + int64(uint64(aeU)>>(uint(g8)%64))
	*(*uint32)(unsafe.Add(a, uint32(I3))) = uint32(atM)
	atN = aeT - aeU&nK
	*(*uint32)(unsafe.Add(a, uint32(IZ))) = uint32(atN)
	aeV = d8*g5 + qU*ya + jA*x8 + a5*qT + a6*aeP + aeR>>(uint(g8)%64)
	aeW = aeV + nI
	atO = aeV - aeW&nL
	*(*uint32)(unsafe.Add(a, uint32(Ja))) = uint32(atO)
	aeX = aeF - aeG&aeS + aeW>>(uint(nJ)%64)*19
	aeY = aeX + g7
	atP = aeH - aeI&nL + int64(uint64(aeY)>>(uint(g8)%64))
	*(*uint32)(unsafe.Add(a, uint32(I4))) = uint32(atP)
	atQ = aeX - aeY&nK
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(atQ)
	Jd = b + 24
	Je = b + 12
	Jf = *(*int32)(unsafe.Add(a, uint32(Je)))
	cG = 1
	ea = base.I64_extend_i32_s(Jf << (uint(cG) % 32))
	yb = base.I64_extend_i32_s(Jf)
	Jg = b + 16
	Jh = *(*int32)(unsafe.Add(a, uint32(Jg)))
	eb = base.I64_extend_i32_s(Jh)
	Ji = b + 8
	Jj = *(*int32)(unsafe.Add(a, uint32(Ji)))
	jC = base.I64_extend_i32_s(Jj << (uint(cG) % 32))
	Jk = b + 20
	tX = *(*int32)(unsafe.Add(a, uint32(Jk)))
	jD = base.I64_extend_i32_s(tX << (uint(cG) % 32))
	Jl = b + 4
	Jm = *(*int32)(unsafe.Add(a, uint32(Jl)))
	a8 = base.I64_extend_i32_s(Jm << (uint(cG) % 32))
	tY = *(*int32)(unsafe.Add(a, uint32(Jd)))
	g9 = base.I64_extend_i32_s(tY)
	Jn = *(*int32)(unsafe.Add(a, uint32(b)))
	a9 = base.I64_extend_i32_s(Jn << (uint(cG) % 32))
	Jo = b + 32
	Jp = *(*int32)(unsafe.Add(a, uint32(Jo)))
	Jq = 19
	ha = base.I64_extend_i32_s(Jp * Jq)
	qV = base.I64_extend_i32_s(Jp)
	Jr = b + 36
	Js = *(*int32)(unsafe.Add(a, uint32(Jr)))
	tZ = 38
	ba = base.I64_extend_i32_s(Js * tZ)
	Jt = b + 28
	t0 = *(*int32)(unsafe.Add(a, uint32(Jt)))
	yc = base.I64_extend_i32_s(t0 << (uint(cG) % 32))
	qW = base.I64_extend_i32_s(tX)
	nM = base.I64_extend_i32_s(Jj)
	nN = base.I64_extend_i32_s(t0 * tZ)
	yd = base.I64_extend_i32_s(t0)
	aeZ = a8*ea + nM*nM + a9*eb + nN*yd + ha*base.I64_extend_i32_s(tY<<(uint(cG)%32)) + ba*jD
	hb = 33554432
	ae0 = aeZ + hb
	hc = 26
	ae1 = a8*eb + jC*yb + qW*a9 + ha*yc + ba*g9 + ae0>>(uint(hc)%64)
	nO = 16777216
	ae2 = ae1 + nO
	nP = 25
	ae3 = ea*yb + eb*jC + jD*a8 + g9*a9 + ha*qV + ba*yc + ae2>>(uint(nP)%64)
	ae4 = ae3 + hb
	nQ = 4227858432
	atR = ae3 - ae4&nQ
	*(*uint32)(unsafe.Add(a, uint32(Jd))) = uint32(atR)
	ae5 = base.I64_extend_i32_s(Jm)
	ye = base.I64_extend_i32_s(tY * Jq)
	yf = base.I64_extend_i32_s(Jh << (uint(cG) % 32))
	ae6 = base.I64_extend_i32_s(Jn)
	ae7 = base.I64_extend_i32_s(tX*tZ)*qW + ae6*ae6 + ye*yf + ea*nN + ha*jC + a8*ba
	ae8 = ae7 + hb
	ae9 = jD*ye + a9*ae5 + eb*nN + ha*ea + ba*nM + ae8>>(uint(hc)%64)
	afa = ae9 + nO
	afb = a9*nM + a8*ae5 + ye*g9 + jD*nN + ha*yf + ba*ea + afa>>(uint(nP)%64)
	afc = afb + hb
	atS = afb - afc&nQ
	*(*uint32)(unsafe.Add(a, uint32(Ji))) = uint32(atS)
	afd = jC*qW + eb*ea + a8*g9 + a9*yd + ba*qV + ae4>>(uint(hc)%64)
	afe = afd + nO
	nR = 4261412864
	atT = afd - afe&nR
	*(*uint32)(unsafe.Add(a, uint32(Jt))) = uint32(atT)
	aff = a9*yb + a8*nM + g9*nN + ha*jD + ba*eb + afc>>(uint(hc)%64)
	afg = aff + nO
	atU = aff - afg&nR
	*(*uint32)(unsafe.Add(a, uint32(Je))) = uint32(atU)
	afh = base.I64_extend_i32_s(Js)
	afi = g9*jC + eb*eb + ea*jD + a8*yc + a9*qV + ba*afh + afe>>(uint(nP)%64)
	afj = afi + hb
	atV = afi - afj&nQ
	*(*uint32)(unsafe.Add(a, uint32(Jo))) = uint32(atV)
	afk = -67108864
	afl = aeZ - ae0&afk + afg>>(uint(nP)%64)
	afm = afl + hb
	atW = ae1 - ae2&nR + int64(uint64(afm)>>(uint(hc)%64))
	*(*uint32)(unsafe.Add(a, uint32(Jk))) = uint32(atW)
	atX = afl - afm&nQ
	*(*uint32)(unsafe.Add(a, uint32(Jg))) = uint32(atX)
	afn = ea*g9 + qW*yf + jC*yd + a8*qV + a9*afh + afj>>(uint(hc)%64)
	afo = afn + nO
	atY = afn - afo&nR
	*(*uint32)(unsafe.Add(a, uint32(Jr))) = uint32(atY)
	afp = ae7 - ae8&afk + afo>>(uint(nP)%64)*19
	afq = afp + hb
	atZ = ae9 - afa&nR + int64(uint64(afq)>>(uint(hc)%64))
	*(*uint32)(unsafe.Add(a, uint32(Jl))) = uint32(atZ)
	at0 = afp - afq&nQ
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(at0)
	Ju = b + 24
	Jv = b + 12
	Jw = *(*int32)(unsafe.Add(a, uint32(Jv)))
	cH = 1
	ec = base.I64_extend_i32_s(Jw << (uint(cH) % 32))
	yg = base.I64_extend_i32_s(Jw)
	Jx = b + 16
	Jy = *(*int32)(unsafe.Add(a, uint32(Jx)))
	ed = base.I64_extend_i32_s(Jy)
	Jz = b + 8
	JA = *(*int32)(unsafe.Add(a, uint32(Jz)))
	jE = base.I64_extend_i32_s(JA << (uint(cH) % 32))
	JB = b + 20
	t1 = *(*int32)(unsafe.Add(a, uint32(JB)))
	jF = base.I64_extend_i32_s(t1 << (uint(cH) % 32))
	JC = b + 4
	JD = *(*int32)(unsafe.Add(a, uint32(JC)))
	bb = base.I64_extend_i32_s(JD << (uint(cH) % 32))
	t2 = *(*int32)(unsafe.Add(a, uint32(Ju)))
	hd = base.I64_extend_i32_s(t2)
	JE = *(*int32)(unsafe.Add(a, uint32(b)))
	bc = base.I64_extend_i32_s(JE << (uint(cH) % 32))
	JF = b + 32
	JG = *(*int32)(unsafe.Add(a, uint32(JF)))
	JH = 19
	he = base.I64_extend_i32_s(JG * JH)
	qX = base.I64_extend_i32_s(JG)
	JI = b + 36
	JJ = *(*int32)(unsafe.Add(a, uint32(JI)))
	t3 = 38
	bd = base.I64_extend_i32_s(JJ * t3)
	JK = b + 28
	t4 = *(*int32)(unsafe.Add(a, uint32(JK)))
	yh = base.I64_extend_i32_s(t4 << (uint(cH) % 32))
	qY = base.I64_extend_i32_s(t1)
	nS = base.I64_extend_i32_s(JA)
	nT = base.I64_extend_i32_s(t4 * t3)
	yi = base.I64_extend_i32_s(t4)
	afr = bb*ec + nS*nS + bc*ed + nT*yi + he*base.I64_extend_i32_s(t2<<(uint(cH)%32)) + bd*jF
	hf = 33554432
	afs = afr + hf
	hg = 26
	aft = bb*ed + jE*yg + qY*bc + he*yh + bd*hd + afs>>(uint(hg)%64)
	nU = 16777216
	afu = aft + nU
	nV = 25
	afv = ec*yg + ed*jE + jF*bb + hd*bc + he*qX + bd*yh + afu>>(uint(nV)%64)
	afw = afv + hf
	nW = 4227858432
	at1 = afv - afw&nW
	*(*uint32)(unsafe.Add(a, uint32(Ju))) = uint32(at1)
	afx = base.I64_extend_i32_s(JD)
	yj = base.I64_extend_i32_s(t2 * JH)
	yk = base.I64_extend_i32_s(Jy << (uint(cH) % 32))
	afy = base.I64_extend_i32_s(JE)
	afz = base.I64_extend_i32_s(t1*t3)*qY + afy*afy + yj*yk + ec*nT + he*jE + bb*bd
	afA = afz + hf
	afB = jF*yj + bc*afx + ed*nT + he*ec + bd*nS + afA>>(uint(hg)%64)
	afC = afB + nU
	afD = bc*nS + bb*afx + yj*hd + jF*nT + he*yk + bd*ec + afC>>(uint(nV)%64)
	afE = afD + hf
	at2 = afD - afE&nW
	*(*uint32)(unsafe.Add(a, uint32(Jz))) = uint32(at2)
	afF = jE*qY + ed*ec + bb*hd + bc*yi + bd*qX + afw>>(uint(hg)%64)
	afG = afF + nU
	nX = 4261412864
	at3 = afF - afG&nX
	*(*uint32)(unsafe.Add(a, uint32(JK))) = uint32(at3)
	afH = bc*yg + bb*nS + hd*nT + he*jF + bd*ed + afE>>(uint(hg)%64)
	afI = afH + nU
	at4 = afH - afI&nX
	*(*uint32)(unsafe.Add(a, uint32(Jv))) = uint32(at4)
	afJ = base.I64_extend_i32_s(JJ)
	afK = hd*jE + ed*ed + ec*jF + bb*yh + bc*qX + bd*afJ + afG>>(uint(nV)%64)
	afL = afK + hf
	at5 = afK - afL&nW
	*(*uint32)(unsafe.Add(a, uint32(JF))) = uint32(at5)
	afM = -67108864
	afN = afr - afs&afM + afI>>(uint(nV)%64)
	afO = afN + hf
	at6 = aft - afu&nX + int64(uint64(afO)>>(uint(hg)%64))
	*(*uint32)(unsafe.Add(a, uint32(JB))) = uint32(at6)
	at7 = afN - afO&nW
	*(*uint32)(unsafe.Add(a, uint32(Jx))) = uint32(at7)
	afP = ec*hd + qY*yk + jE*yi + bb*qX + bc*afJ + afL>>(uint(hg)%64)
	afQ = afP + nU
	at8 = afP - afQ&nX
	*(*uint32)(unsafe.Add(a, uint32(JI))) = uint32(at8)
	afR = afz - afA&afM + afQ>>(uint(nV)%64)*19
	afS = afR + hf
	at9 = afB - afC&nX + int64(uint64(afS)>>(uint(hg)%64))
	*(*uint32)(unsafe.Add(a, uint32(JC))) = uint32(at9)
	aua = afR - afS&nW
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(aua)
	JL = b + 24
	JM = b + 12
	JN = *(*int32)(unsafe.Add(a, uint32(JM)))
	cI = 1
	ee = base.I64_extend_i32_s(JN << (uint(cI) % 32))
	yl = base.I64_extend_i32_s(JN)
	JO = b + 16
	JP = *(*int32)(unsafe.Add(a, uint32(JO)))
	ef = base.I64_extend_i32_s(JP)
	JQ = b + 8
	JR = *(*int32)(unsafe.Add(a, uint32(JQ)))
	jG = base.I64_extend_i32_s(JR << (uint(cI) % 32))
	JS = b + 20
	t5 = *(*int32)(unsafe.Add(a, uint32(JS)))
	jH = base.I64_extend_i32_s(t5 << (uint(cI) % 32))
	JT = b + 4
	JU = *(*int32)(unsafe.Add(a, uint32(JT)))
	be = base.I64_extend_i32_s(JU << (uint(cI) % 32))
	t6 = *(*int32)(unsafe.Add(a, uint32(JL)))
	hh = base.I64_extend_i32_s(t6)
	JV = *(*int32)(unsafe.Add(a, uint32(b)))
	bf = base.I64_extend_i32_s(JV << (uint(cI) % 32))
	JW = b + 32
	JX = *(*int32)(unsafe.Add(a, uint32(JW)))
	JY = 19
	hi = base.I64_extend_i32_s(JX * JY)
	qZ = base.I64_extend_i32_s(JX)
	JZ = b + 36
	J0 = *(*int32)(unsafe.Add(a, uint32(JZ)))
	t7 = 38
	bg = base.I64_extend_i32_s(J0 * t7)
	J1 = b + 28
	t8 = *(*int32)(unsafe.Add(a, uint32(J1)))
	ym = base.I64_extend_i32_s(t8 << (uint(cI) % 32))
	q0 = base.I64_extend_i32_s(t5)
	nY = base.I64_extend_i32_s(JR)
	nZ = base.I64_extend_i32_s(t8 * t7)
	yn = base.I64_extend_i32_s(t8)
	afT = be*ee + nY*nY + bf*ef + nZ*yn + hi*base.I64_extend_i32_s(t6<<(uint(cI)%32)) + bg*jH
	hj = 33554432
	afU = afT + hj
	hk = 26
	afV = be*ef + jG*yl + q0*bf + hi*ym + bg*hh + afU>>(uint(hk)%64)
	n0 = 16777216
	afW = afV + n0
	n1 = 25
	afX = ee*yl + ef*jG + jH*be + hh*bf + hi*qZ + bg*ym + afW>>(uint(n1)%64)
	afY = afX + hj
	n2 = 4227858432
	aub = afX - afY&n2
	*(*uint32)(unsafe.Add(a, uint32(JL))) = uint32(aub)
	afZ = base.I64_extend_i32_s(JU)
	yo = base.I64_extend_i32_s(t6 * JY)
	yp = base.I64_extend_i32_s(JP << (uint(cI) % 32))
	af0 = base.I64_extend_i32_s(JV)
	af1 = base.I64_extend_i32_s(t5*t7)*q0 + af0*af0 + yo*yp + ee*nZ + hi*jG + be*bg
	af2 = af1 + hj
	af3 = jH*yo + bf*afZ + ef*nZ + hi*ee + bg*nY + af2>>(uint(hk)%64)
	af4 = af3 + n0
	af5 = bf*nY + be*afZ + yo*hh + jH*nZ + hi*yp + bg*ee + af4>>(uint(n1)%64)
	af6 = af5 + hj
	auc = af5 - af6&n2
	*(*uint32)(unsafe.Add(a, uint32(JQ))) = uint32(auc)
	af7 = jG*q0 + ef*ee + be*hh + bf*yn + bg*qZ + afY>>(uint(hk)%64)
	af8 = af7 + n0
	n3 = 4261412864
	aud = af7 - af8&n3
	*(*uint32)(unsafe.Add(a, uint32(J1))) = uint32(aud)
	af9 = bf*yl + be*nY + hh*nZ + hi*jH + bg*ef + af6>>(uint(hk)%64)
	aga = af9 + n0
	aue = af9 - aga&n3
	*(*uint32)(unsafe.Add(a, uint32(JM))) = uint32(aue)
	agb = base.I64_extend_i32_s(J0)
	agc = hh*jG + ef*ef + ee*jH + be*ym + bf*qZ + bg*agb + af8>>(uint(n1)%64)
	agd = agc + hj
	auf = agc - agd&n2
	*(*uint32)(unsafe.Add(a, uint32(JW))) = uint32(auf)
	age = -67108864
	agf = afT - afU&age + aga>>(uint(n1)%64)
	agg = agf + hj
	aug = afV - afW&n3 + int64(uint64(agg)>>(uint(hk)%64))
	*(*uint32)(unsafe.Add(a, uint32(JS))) = uint32(aug)
	auh = agf - agg&n2
	*(*uint32)(unsafe.Add(a, uint32(JO))) = uint32(auh)
	agh = ee*hh + q0*yp + jG*yn + be*qZ + bf*agb + agd>>(uint(hk)%64)
	agi = agh + n0
	aui = agh - agi&n3
	*(*uint32)(unsafe.Add(a, uint32(JZ))) = uint32(aui)
	agj = af1 - af2&age + agi>>(uint(n1)%64)*19
	agk = agj + hj
	auj = af3 - af4&n3 + int64(uint64(agk)>>(uint(hk)%64))
	*(*uint32)(unsafe.Add(a, uint32(JT))) = uint32(auj)
	auk = agj - agk&n2
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(auk)
	pJ = b + 48
	Fn27416(m, pJ, b, pJ)
	a = m.M
	J2 = b + 72
	J3 = b + 60
	J4 = *(*int32)(unsafe.Add(a, uint32(J3)))
	cJ = 1
	eg = base.I64_extend_i32_s(J4 << (uint(cJ) % 32))
	yq = base.I64_extend_i32_s(J4)
	J5 = b + 64
	J6 = *(*int32)(unsafe.Add(a, uint32(J5)))
	eh = base.I64_extend_i32_s(J6)
	J7 = b + 56
	J8 = *(*int32)(unsafe.Add(a, uint32(J7)))
	jI = base.I64_extend_i32_s(J8 << (uint(cJ) % 32))
	J9 = b + 68
	t9 = *(*int32)(unsafe.Add(a, uint32(J9)))
	jJ = base.I64_extend_i32_s(t9 << (uint(cJ) % 32))
	Ka = b + 52
	Kb = *(*int32)(unsafe.Add(a, uint32(Ka)))
	bh = base.I64_extend_i32_s(Kb << (uint(cJ) % 32))
	ua = *(*int32)(unsafe.Add(a, uint32(J2)))
	hl = base.I64_extend_i32_s(ua)
	Kc = *(*int32)(unsafe.Add(a, uint32(pJ)))
	bi = base.I64_extend_i32_s(Kc << (uint(cJ) % 32))
	Kd = b + 80
	Ke = *(*int32)(unsafe.Add(a, uint32(Kd)))
	Kf = 19
	hm = base.I64_extend_i32_s(Ke * Kf)
	q1 = base.I64_extend_i32_s(Ke)
	Kg = b + 84
	Kh = *(*int32)(unsafe.Add(a, uint32(Kg)))
	ub = 38
	bj = base.I64_extend_i32_s(Kh * ub)
	Ki = b + 76
	uc = *(*int32)(unsafe.Add(a, uint32(Ki)))
	yr = base.I64_extend_i32_s(uc << (uint(cJ) % 32))
	q2 = base.I64_extend_i32_s(t9)
	n4 = base.I64_extend_i32_s(J8)
	n5 = base.I64_extend_i32_s(uc * ub)
	ys = base.I64_extend_i32_s(uc)
	agl = bh*eg + n4*n4 + bi*eh + n5*ys + hm*base.I64_extend_i32_s(ua<<(uint(cJ)%32)) + bj*jJ
	hn = 33554432
	agm = agl + hn
	ho = 26
	agn = bh*eh + jI*yq + q2*bi + hm*yr + bj*hl + agm>>(uint(ho)%64)
	n6 = 16777216
	ago = agn + n6
	n7 = 25
	agp = eg*yq + eh*jI + jJ*bh + hl*bi + hm*q1 + bj*yr + ago>>(uint(n7)%64)
	agq = agp + hn
	n8 = 4227858432
	aul = agp - agq&n8
	*(*uint32)(unsafe.Add(a, uint32(J2))) = uint32(aul)
	agr = base.I64_extend_i32_s(Kb)
	yt = base.I64_extend_i32_s(ua * Kf)
	yu = base.I64_extend_i32_s(J6 << (uint(cJ) % 32))
	ags = base.I64_extend_i32_s(Kc)
	agt = base.I64_extend_i32_s(t9*ub)*q2 + ags*ags + yt*yu + eg*n5 + hm*jI + bh*bj
	agu = agt + hn
	agv = jJ*yt + bi*agr + eh*n5 + hm*eg + bj*n4 + agu>>(uint(ho)%64)
	agw = agv + n6
	agx = bi*n4 + bh*agr + yt*hl + jJ*n5 + hm*yu + bj*eg + agw>>(uint(n7)%64)
	agy = agx + hn
	aum = agx - agy&n8
	*(*uint32)(unsafe.Add(a, uint32(J7))) = uint32(aum)
	agz = jI*q2 + eh*eg + bh*hl + bi*ys + bj*q1 + agq>>(uint(ho)%64)
	agA = agz + n6
	n9 = 4261412864
	aun = agz - agA&n9
	*(*uint32)(unsafe.Add(a, uint32(Ki))) = uint32(aun)
	agB = bi*yq + bh*n4 + hl*n5 + hm*jJ + bj*eh + agy>>(uint(ho)%64)
	agC = agB + n6
	auo = agB - agC&n9
	*(*uint32)(unsafe.Add(a, uint32(J3))) = uint32(auo)
	agD = base.I64_extend_i32_s(Kh)
	agE = hl*jI + eh*eh + eg*jJ + bh*yr + bi*q1 + bj*agD + agA>>(uint(n7)%64)
	agF = agE + hn
	aup = agE - agF&n8
	*(*uint32)(unsafe.Add(a, uint32(Kd))) = uint32(aup)
	agG = -67108864
	agH = agl - agm&agG + agC>>(uint(n7)%64)
	agI = agH + hn
	auq = agn - ago&n9 + int64(uint64(agI)>>(uint(ho)%64))
	*(*uint32)(unsafe.Add(a, uint32(J9))) = uint32(auq)
	aur = agH - agI&n8
	*(*uint32)(unsafe.Add(a, uint32(J5))) = uint32(aur)
	agJ = eg*hl + q2*yu + jI*ys + bh*q1 + bi*agD + agF>>(uint(ho)%64)
	agK = agJ + n6
	aus = agJ - agK&n9
	*(*uint32)(unsafe.Add(a, uint32(Kg))) = uint32(aus)
	agL = agt - agu&agG + agK>>(uint(n7)%64)*19
	agM = agL + hn
	aut = agv - agw&n9 + int64(uint64(agM)>>(uint(ho)%64))
	*(*uint32)(unsafe.Add(a, uint32(Ka))) = uint32(aut)
	auu = agL - agM&n8
	*(*uint32)(unsafe.Add(a, uint32(pJ))) = uint32(auu)
	Kj = b + 48
	Kk = b + 72
	Kl = b + 60
	Km = *(*int32)(unsafe.Add(a, uint32(Kl)))
	cK = 1
	ei = base.I64_extend_i32_s(Km << (uint(cK) % 32))
	yv = base.I64_extend_i32_s(Km)
	Kn = b + 64
	Ko = *(*int32)(unsafe.Add(a, uint32(Kn)))
	ej = base.I64_extend_i32_s(Ko)
	Kp = b + 56
	Kq = *(*int32)(unsafe.Add(a, uint32(Kp)))
	jK = base.I64_extend_i32_s(Kq << (uint(cK) % 32))
	Kr = b + 68
	ud = *(*int32)(unsafe.Add(a, uint32(Kr)))
	jL = base.I64_extend_i32_s(ud << (uint(cK) % 32))
	Ks = b + 52
	Kt = *(*int32)(unsafe.Add(a, uint32(Ks)))
	bk = base.I64_extend_i32_s(Kt << (uint(cK) % 32))
	ue = *(*int32)(unsafe.Add(a, uint32(Kk)))
	hp = base.I64_extend_i32_s(ue)
	Ku = *(*int32)(unsafe.Add(a, uint32(Kj)))
	bl = base.I64_extend_i32_s(Ku << (uint(cK) % 32))
	Kv = b + 80
	Kw = *(*int32)(unsafe.Add(a, uint32(Kv)))
	Kx = 19
	hq = base.I64_extend_i32_s(Kw * Kx)
	q3 = base.I64_extend_i32_s(Kw)
	Ky = b + 84
	Kz = *(*int32)(unsafe.Add(a, uint32(Ky)))
	uf = 38
	bm = base.I64_extend_i32_s(Kz * uf)
	KA = b + 76
	ug = *(*int32)(unsafe.Add(a, uint32(KA)))
	yw = base.I64_extend_i32_s(ug << (uint(cK) % 32))
	q4 = base.I64_extend_i32_s(ud)
	oa = base.I64_extend_i32_s(Kq)
	ob = base.I64_extend_i32_s(ug * uf)
	yx = base.I64_extend_i32_s(ug)
	agN = bk*ei + oa*oa + bl*ej + ob*yx + hq*base.I64_extend_i32_s(ue<<(uint(cK)%32)) + bm*jL
	hr = 33554432
	agO = agN + hr
	hs = 26
	agP = bk*ej + jK*yv + q4*bl + hq*yw + bm*hp + agO>>(uint(hs)%64)
	oc = 16777216
	agQ = agP + oc
	od = 25
	agR = ei*yv + ej*jK + jL*bk + hp*bl + hq*q3 + bm*yw + agQ>>(uint(od)%64)
	agS = agR + hr
	oe = 4227858432
	auv = agR - agS&oe
	*(*uint32)(unsafe.Add(a, uint32(Kk))) = uint32(auv)
	agT = base.I64_extend_i32_s(Kt)
	yy = base.I64_extend_i32_s(ue * Kx)
	yz = base.I64_extend_i32_s(Ko << (uint(cK) % 32))
	agU = base.I64_extend_i32_s(Ku)
	agV = base.I64_extend_i32_s(ud*uf)*q4 + agU*agU + yy*yz + ei*ob + hq*jK + bk*bm
	agW = agV + hr
	agX = jL*yy + bl*agT + ej*ob + hq*ei + bm*oa + agW>>(uint(hs)%64)
	agY = agX + oc
	agZ = bl*oa + bk*agT + yy*hp + jL*ob + hq*yz + bm*ei + agY>>(uint(od)%64)
	ag0 = agZ + hr
	auw = agZ - ag0&oe
	*(*uint32)(unsafe.Add(a, uint32(Kp))) = uint32(auw)
	ag1 = jK*q4 + ej*ei + bk*hp + bl*yx + bm*q3 + agS>>(uint(hs)%64)
	ag2 = ag1 + oc
	of = 4261412864
	aux = ag1 - ag2&of
	*(*uint32)(unsafe.Add(a, uint32(KA))) = uint32(aux)
	ag3 = bl*yv + bk*oa + hp*ob + hq*jL + bm*ej + ag0>>(uint(hs)%64)
	ag4 = ag3 + oc
	auy = ag3 - ag4&of
	*(*uint32)(unsafe.Add(a, uint32(Kl))) = uint32(auy)
	ag5 = base.I64_extend_i32_s(Kz)
	ag6 = hp*jK + ej*ej + ei*jL + bk*yw + bl*q3 + bm*ag5 + ag2>>(uint(od)%64)
	ag7 = ag6 + hr
	auz = ag6 - ag7&oe
	*(*uint32)(unsafe.Add(a, uint32(Kv))) = uint32(auz)
	ag8 = -67108864
	ag9 = agN - agO&ag8 + ag4>>(uint(od)%64)
	aha = ag9 + hr
	auA = agP - agQ&of + int64(uint64(aha)>>(uint(hs)%64))
	*(*uint32)(unsafe.Add(a, uint32(Kr))) = uint32(auA)
	auB = ag9 - aha&oe
	*(*uint32)(unsafe.Add(a, uint32(Kn))) = uint32(auB)
	ahb = ei*hp + q4*yz + jK*yx + bk*q3 + bl*ag5 + ag7>>(uint(hs)%64)
	ahc = ahb + oc
	auC = ahb - ahc&of
	*(*uint32)(unsafe.Add(a, uint32(Ky))) = uint32(auC)
	ahd = agV - agW&ag8 + ahc>>(uint(od)%64)*19
	ahe = ahd + hr
	auD = agX - agY&of + int64(uint64(ahe)>>(uint(hs)%64))
	*(*uint32)(unsafe.Add(a, uint32(Ks))) = uint32(auD)
	auE = ahd - ahe&oe
	*(*uint32)(unsafe.Add(a, uint32(Kj))) = uint32(auE)
	KB = b + 48
	KC = b + 72
	KD = b + 60
	KE = *(*int32)(unsafe.Add(a, uint32(KD)))
	cL = 1
	ek = base.I64_extend_i32_s(KE << (uint(cL) % 32))
	yA = base.I64_extend_i32_s(KE)
	KF = b + 64
	KG = *(*int32)(unsafe.Add(a, uint32(KF)))
	el = base.I64_extend_i32_s(KG)
	KH = b + 56
	KI = *(*int32)(unsafe.Add(a, uint32(KH)))
	jM = base.I64_extend_i32_s(KI << (uint(cL) % 32))
	KJ = b + 68
	uh = *(*int32)(unsafe.Add(a, uint32(KJ)))
	jN = base.I64_extend_i32_s(uh << (uint(cL) % 32))
	KK = b + 52
	KL = *(*int32)(unsafe.Add(a, uint32(KK)))
	bn = base.I64_extend_i32_s(KL << (uint(cL) % 32))
	ui = *(*int32)(unsafe.Add(a, uint32(KC)))
	ht = base.I64_extend_i32_s(ui)
	KM = *(*int32)(unsafe.Add(a, uint32(KB)))
	bo = base.I64_extend_i32_s(KM << (uint(cL) % 32))
	KN = b + 80
	KO = *(*int32)(unsafe.Add(a, uint32(KN)))
	KP = 19
	hu = base.I64_extend_i32_s(KO * KP)
	q5 = base.I64_extend_i32_s(KO)
	KQ = b + 84
	KR = *(*int32)(unsafe.Add(a, uint32(KQ)))
	uj = 38
	bp = base.I64_extend_i32_s(KR * uj)
	KS = b + 76
	uk = *(*int32)(unsafe.Add(a, uint32(KS)))
	yB = base.I64_extend_i32_s(uk << (uint(cL) % 32))
	q6 = base.I64_extend_i32_s(uh)
	og = base.I64_extend_i32_s(KI)
	oh = base.I64_extend_i32_s(uk * uj)
	yC = base.I64_extend_i32_s(uk)
	ahf = bn*ek + og*og + bo*el + oh*yC + hu*base.I64_extend_i32_s(ui<<(uint(cL)%32)) + bp*jN
	hv = 33554432
	ahg = ahf + hv
	hw = 26
	ahh = bn*el + jM*yA + q6*bo + hu*yB + bp*ht + ahg>>(uint(hw)%64)
	oi = 16777216
	ahi = ahh + oi
	oj = 25
	ahj = ek*yA + el*jM + jN*bn + ht*bo + hu*q5 + bp*yB + ahi>>(uint(oj)%64)
	ahk = ahj + hv
	ok = 4227858432
	auF = ahj - ahk&ok
	*(*uint32)(unsafe.Add(a, uint32(KC))) = uint32(auF)
	ahl = base.I64_extend_i32_s(KL)
	yD = base.I64_extend_i32_s(ui * KP)
	yE = base.I64_extend_i32_s(KG << (uint(cL) % 32))
	ahm = base.I64_extend_i32_s(KM)
	ahn = base.I64_extend_i32_s(uh*uj)*q6 + ahm*ahm + yD*yE + ek*oh + hu*jM + bn*bp
	aho = ahn + hv
	ahp = jN*yD + bo*ahl + el*oh + hu*ek + bp*og + aho>>(uint(hw)%64)
	ahq = ahp + oi
	ahr = bo*og + bn*ahl + yD*ht + jN*oh + hu*yE + bp*ek + ahq>>(uint(oj)%64)
	ahs = ahr + hv
	auG = ahr - ahs&ok
	*(*uint32)(unsafe.Add(a, uint32(KH))) = uint32(auG)
	aht = jM*q6 + el*ek + bn*ht + bo*yC + bp*q5 + ahk>>(uint(hw)%64)
	ahu = aht + oi
	ol = 4261412864
	auH = aht - ahu&ol
	*(*uint32)(unsafe.Add(a, uint32(KS))) = uint32(auH)
	ahv = bo*yA + bn*og + ht*oh + hu*jN + bp*el + ahs>>(uint(hw)%64)
	ahw = ahv + oi
	auI = ahv - ahw&ol
	*(*uint32)(unsafe.Add(a, uint32(KD))) = uint32(auI)
	ahx = base.I64_extend_i32_s(KR)
	ahy = ht*jM + el*el + ek*jN + bn*yB + bo*q5 + bp*ahx + ahu>>(uint(oj)%64)
	ahz = ahy + hv
	auJ = ahy - ahz&ok
	*(*uint32)(unsafe.Add(a, uint32(KN))) = uint32(auJ)
	ahA = -67108864
	ahB = ahf - ahg&ahA + ahw>>(uint(oj)%64)
	ahC = ahB + hv
	auK = ahh - ahi&ol + int64(uint64(ahC)>>(uint(hw)%64))
	*(*uint32)(unsafe.Add(a, uint32(KJ))) = uint32(auK)
	auL = ahB - ahC&ok
	*(*uint32)(unsafe.Add(a, uint32(KF))) = uint32(auL)
	ahD = ek*ht + q6*yE + jM*yC + bn*q5 + bo*ahx + ahz>>(uint(hw)%64)
	ahE = ahD + oi
	auM = ahD - ahE&ol
	*(*uint32)(unsafe.Add(a, uint32(KQ))) = uint32(auM)
	ahF = ahn - aho&ahA + ahE>>(uint(oj)%64)*19
	ahG = ahF + hv
	auN = ahp - ahq&ol + int64(uint64(ahG)>>(uint(hw)%64))
	*(*uint32)(unsafe.Add(a, uint32(KK))) = uint32(auN)
	auO = ahF - ahG&ok
	*(*uint32)(unsafe.Add(a, uint32(KB))) = uint32(auO)
	KT = b + 48
	KU = b + 72
	KV = b + 60
	KW = *(*int32)(unsafe.Add(a, uint32(KV)))
	cM = 1
	em = base.I64_extend_i32_s(KW << (uint(cM) % 32))
	yF = base.I64_extend_i32_s(KW)
	KX = b + 64
	KY = *(*int32)(unsafe.Add(a, uint32(KX)))
	en = base.I64_extend_i32_s(KY)
	KZ = b + 56
	K0 = *(*int32)(unsafe.Add(a, uint32(KZ)))
	jO = base.I64_extend_i32_s(K0 << (uint(cM) % 32))
	K1 = b + 68
	ul = *(*int32)(unsafe.Add(a, uint32(K1)))
	jP = base.I64_extend_i32_s(ul << (uint(cM) % 32))
	K2 = b + 52
	K3 = *(*int32)(unsafe.Add(a, uint32(K2)))
	bq = base.I64_extend_i32_s(K3 << (uint(cM) % 32))
	um = *(*int32)(unsafe.Add(a, uint32(KU)))
	hx = base.I64_extend_i32_s(um)
	K4 = *(*int32)(unsafe.Add(a, uint32(KT)))
	br = base.I64_extend_i32_s(K4 << (uint(cM) % 32))
	K5 = b + 80
	K6 = *(*int32)(unsafe.Add(a, uint32(K5)))
	K7 = 19
	hy = base.I64_extend_i32_s(K6 * K7)
	q7 = base.I64_extend_i32_s(K6)
	K8 = b + 84
	K9 = *(*int32)(unsafe.Add(a, uint32(K8)))
	un = 38
	bs = base.I64_extend_i32_s(K9 * un)
	La = b + 76
	uo = *(*int32)(unsafe.Add(a, uint32(La)))
	yG = base.I64_extend_i32_s(uo << (uint(cM) % 32))
	q8 = base.I64_extend_i32_s(ul)
	om = base.I64_extend_i32_s(K0)
	on = base.I64_extend_i32_s(uo * un)
	yH = base.I64_extend_i32_s(uo)
	ahH = bq*em + om*om + br*en + on*yH + hy*base.I64_extend_i32_s(um<<(uint(cM)%32)) + bs*jP
	hz = 33554432
	ahI = ahH + hz
	hA = 26
	ahJ = bq*en + jO*yF + q8*br + hy*yG + bs*hx + ahI>>(uint(hA)%64)
	oo = 16777216
	ahK = ahJ + oo
	op = 25
	ahL = em*yF + en*jO + jP*bq + hx*br + hy*q7 + bs*yG + ahK>>(uint(op)%64)
	ahM = ahL + hz
	oq = 4227858432
	auP = ahL - ahM&oq
	*(*uint32)(unsafe.Add(a, uint32(KU))) = uint32(auP)
	ahN = base.I64_extend_i32_s(K3)
	yI = base.I64_extend_i32_s(um * K7)
	yJ = base.I64_extend_i32_s(KY << (uint(cM) % 32))
	ahO = base.I64_extend_i32_s(K4)
	ahP = base.I64_extend_i32_s(ul*un)*q8 + ahO*ahO + yI*yJ + em*on + hy*jO + bq*bs
	ahQ = ahP + hz
	ahR = jP*yI + br*ahN + en*on + hy*em + bs*om + ahQ>>(uint(hA)%64)
	ahS = ahR + oo
	ahT = br*om + bq*ahN + yI*hx + jP*on + hy*yJ + bs*em + ahS>>(uint(op)%64)
	ahU = ahT + hz
	auQ = ahT - ahU&oq
	*(*uint32)(unsafe.Add(a, uint32(KZ))) = uint32(auQ)
	ahV = jO*q8 + en*em + bq*hx + br*yH + bs*q7 + ahM>>(uint(hA)%64)
	ahW = ahV + oo
	or = 4261412864
	auR = ahV - ahW&or
	*(*uint32)(unsafe.Add(a, uint32(La))) = uint32(auR)
	ahX = br*yF + bq*om + hx*on + hy*jP + bs*en + ahU>>(uint(hA)%64)
	ahY = ahX + oo
	auS = ahX - ahY&or
	*(*uint32)(unsafe.Add(a, uint32(KV))) = uint32(auS)
	ahZ = base.I64_extend_i32_s(K9)
	ah0 = hx*jO + en*en + em*jP + bq*yG + br*q7 + bs*ahZ + ahW>>(uint(op)%64)
	ah1 = ah0 + hz
	auT = ah0 - ah1&oq
	*(*uint32)(unsafe.Add(a, uint32(K5))) = uint32(auT)
	ah2 = -67108864
	ah3 = ahH - ahI&ah2 + ahY>>(uint(op)%64)
	ah4 = ah3 + hz
	auU = ahJ - ahK&or + int64(uint64(ah4)>>(uint(hA)%64))
	*(*uint32)(unsafe.Add(a, uint32(K1))) = uint32(auU)
	auV = ah3 - ah4&oq
	*(*uint32)(unsafe.Add(a, uint32(KX))) = uint32(auV)
	ah5 = em*hx + q8*yJ + jO*yH + bq*q7 + br*ahZ + ah1>>(uint(hA)%64)
	ah6 = ah5 + oo
	auW = ah5 - ah6&or
	*(*uint32)(unsafe.Add(a, uint32(K8))) = uint32(auW)
	ah7 = ahP - ahQ&ah2 + ah6>>(uint(op)%64)*19
	ah8 = ah7 + hz
	auX = ahR - ahS&or + int64(uint64(ah8)>>(uint(hA)%64))
	*(*uint32)(unsafe.Add(a, uint32(K2))) = uint32(auX)
	auY = ah7 - ah8&oq
	*(*uint32)(unsafe.Add(a, uint32(KT))) = uint32(auY)
	Lb = b + 48
	Lc = b + 72
	Ld = b + 60
	Le = *(*int32)(unsafe.Add(a, uint32(Ld)))
	cN = 1
	eo = base.I64_extend_i32_s(Le << (uint(cN) % 32))
	yK = base.I64_extend_i32_s(Le)
	Lf = b + 64
	Lg = *(*int32)(unsafe.Add(a, uint32(Lf)))
	ep = base.I64_extend_i32_s(Lg)
	Lh = b + 56
	Li = *(*int32)(unsafe.Add(a, uint32(Lh)))
	jQ = base.I64_extend_i32_s(Li << (uint(cN) % 32))
	Lj = b + 68
	up = *(*int32)(unsafe.Add(a, uint32(Lj)))
	jR = base.I64_extend_i32_s(up << (uint(cN) % 32))
	Lk = b + 52
	Ll = *(*int32)(unsafe.Add(a, uint32(Lk)))
	bt = base.I64_extend_i32_s(Ll << (uint(cN) % 32))
	uq = *(*int32)(unsafe.Add(a, uint32(Lc)))
	hB = base.I64_extend_i32_s(uq)
	Lm = *(*int32)(unsafe.Add(a, uint32(Lb)))
	bu = base.I64_extend_i32_s(Lm << (uint(cN) % 32))
	Ln = b + 80
	Lo = *(*int32)(unsafe.Add(a, uint32(Ln)))
	Lp = 19
	hC = base.I64_extend_i32_s(Lo * Lp)
	q9 = base.I64_extend_i32_s(Lo)
	Lq = b + 84
	Lr = *(*int32)(unsafe.Add(a, uint32(Lq)))
	ur = 38
	bv = base.I64_extend_i32_s(Lr * ur)
	Ls = b + 76
	us = *(*int32)(unsafe.Add(a, uint32(Ls)))
	yL = base.I64_extend_i32_s(us << (uint(cN) % 32))
	ra = base.I64_extend_i32_s(up)
	os = base.I64_extend_i32_s(Li)
	ot = base.I64_extend_i32_s(us * ur)
	yM = base.I64_extend_i32_s(us)
	ah9 = bt*eo + os*os + bu*ep + ot*yM + hC*base.I64_extend_i32_s(uq<<(uint(cN)%32)) + bv*jR
	hD = 33554432
	aia = ah9 + hD
	hE = 26
	aib = bt*ep + jQ*yK + ra*bu + hC*yL + bv*hB + aia>>(uint(hE)%64)
	ou = 16777216
	aic = aib + ou
	ov = 25
	aid = eo*yK + ep*jQ + jR*bt + hB*bu + hC*q9 + bv*yL + aic>>(uint(ov)%64)
	aie = aid + hD
	ow = 4227858432
	auZ = aid - aie&ow
	*(*uint32)(unsafe.Add(a, uint32(Lc))) = uint32(auZ)
	aif = base.I64_extend_i32_s(Ll)
	yN = base.I64_extend_i32_s(uq * Lp)
	yO = base.I64_extend_i32_s(Lg << (uint(cN) % 32))
	aig = base.I64_extend_i32_s(Lm)
	aih = base.I64_extend_i32_s(up*ur)*ra + aig*aig + yN*yO + eo*ot + hC*jQ + bt*bv
	aii = aih + hD
	aij = jR*yN + bu*aif + ep*ot + hC*eo + bv*os + aii>>(uint(hE)%64)
	aik = aij + ou
	ail = bu*os + bt*aif + yN*hB + jR*ot + hC*yO + bv*eo + aik>>(uint(ov)%64)
	aim = ail + hD
	au0 = ail - aim&ow
	*(*uint32)(unsafe.Add(a, uint32(Lh))) = uint32(au0)
	ain = jQ*ra + ep*eo + bt*hB + bu*yM + bv*q9 + aie>>(uint(hE)%64)
	aio = ain + ou
	ox = 4261412864
	au1 = ain - aio&ox
	*(*uint32)(unsafe.Add(a, uint32(Ls))) = uint32(au1)
	aip = bu*yK + bt*os + hB*ot + hC*jR + bv*ep + aim>>(uint(hE)%64)
	aiq = aip + ou
	au2 = aip - aiq&ox
	*(*uint32)(unsafe.Add(a, uint32(Ld))) = uint32(au2)
	air = base.I64_extend_i32_s(Lr)
	ais = hB*jQ + ep*ep + eo*jR + bt*yL + bu*q9 + bv*air + aio>>(uint(ov)%64)
	ait = ais + hD
	au3 = ais - ait&ow
	*(*uint32)(unsafe.Add(a, uint32(Ln))) = uint32(au3)
	aiu = -67108864
	aiv = ah9 - aia&aiu + aiq>>(uint(ov)%64)
	aiw = aiv + hD
	au4 = aib - aic&ox + int64(uint64(aiw)>>(uint(hE)%64))
	*(*uint32)(unsafe.Add(a, uint32(Lj))) = uint32(au4)
	au5 = aiv - aiw&ow
	*(*uint32)(unsafe.Add(a, uint32(Lf))) = uint32(au5)
	aix = eo*hB + ra*yO + jQ*yM + bt*q9 + bu*air + ait>>(uint(hE)%64)
	aiy = aix + ou
	au6 = aix - aiy&ox
	*(*uint32)(unsafe.Add(a, uint32(Lq))) = uint32(au6)
	aiz = aih - aii&aiu + aiy>>(uint(ov)%64)*19
	aiA = aiz + hD
	au7 = aij - aik&ox + int64(uint64(aiA)>>(uint(hE)%64))
	*(*uint32)(unsafe.Add(a, uint32(Lk))) = uint32(au7)
	au8 = aiz - aiA&ow
	*(*uint32)(unsafe.Add(a, uint32(Lb))) = uint32(au8)
	Lt = b + 48
	Lu = b + 72
	Lv = b + 60
	Lw = *(*int32)(unsafe.Add(a, uint32(Lv)))
	cO = 1
	eq = base.I64_extend_i32_s(Lw << (uint(cO) % 32))
	yP = base.I64_extend_i32_s(Lw)
	Lx = b + 64
	Ly = *(*int32)(unsafe.Add(a, uint32(Lx)))
	er = base.I64_extend_i32_s(Ly)
	Lz = b + 56
	LA = *(*int32)(unsafe.Add(a, uint32(Lz)))
	jS = base.I64_extend_i32_s(LA << (uint(cO) % 32))
	LB = b + 68
	ut = *(*int32)(unsafe.Add(a, uint32(LB)))
	jT = base.I64_extend_i32_s(ut << (uint(cO) % 32))
	LC = b + 52
	LD = *(*int32)(unsafe.Add(a, uint32(LC)))
	bw = base.I64_extend_i32_s(LD << (uint(cO) % 32))
	uu = *(*int32)(unsafe.Add(a, uint32(Lu)))
	hF = base.I64_extend_i32_s(uu)
	LE = *(*int32)(unsafe.Add(a, uint32(Lt)))
	bx = base.I64_extend_i32_s(LE << (uint(cO) % 32))
	LF = b + 80
	LG = *(*int32)(unsafe.Add(a, uint32(LF)))
	LH = 19
	hG = base.I64_extend_i32_s(LG * LH)
	rb = base.I64_extend_i32_s(LG)
	LI = b + 84
	LJ = *(*int32)(unsafe.Add(a, uint32(LI)))
	uv = 38
	by = base.I64_extend_i32_s(LJ * uv)
	LK = b + 76
	uw = *(*int32)(unsafe.Add(a, uint32(LK)))
	yQ = base.I64_extend_i32_s(uw << (uint(cO) % 32))
	rc = base.I64_extend_i32_s(ut)
	oy = base.I64_extend_i32_s(LA)
	oz = base.I64_extend_i32_s(uw * uv)
	yR = base.I64_extend_i32_s(uw)
	aiB = bw*eq + oy*oy + bx*er + oz*yR + hG*base.I64_extend_i32_s(uu<<(uint(cO)%32)) + by*jT
	hH = 33554432
	aiC = aiB + hH
	hI = 26
	aiD = bw*er + jS*yP + rc*bx + hG*yQ + by*hF + aiC>>(uint(hI)%64)
	oA = 16777216
	aiE = aiD + oA
	oB = 25
	aiF = eq*yP + er*jS + jT*bw + hF*bx + hG*rb + by*yQ + aiE>>(uint(oB)%64)
	aiG = aiF + hH
	oC = 4227858432
	au9 = aiF - aiG&oC
	*(*uint32)(unsafe.Add(a, uint32(Lu))) = uint32(au9)
	aiH = base.I64_extend_i32_s(LD)
	yS = base.I64_extend_i32_s(uu * LH)
	yT = base.I64_extend_i32_s(Ly << (uint(cO) % 32))
	aiI = base.I64_extend_i32_s(LE)
	aiJ = base.I64_extend_i32_s(ut*uv)*rc + aiI*aiI + yS*yT + eq*oz + hG*jS + bw*by
	aiK = aiJ + hH
	aiL = jT*yS + bx*aiH + er*oz + hG*eq + by*oy + aiK>>(uint(hI)%64)
	aiM = aiL + oA
	aiN = bx*oy + bw*aiH + yS*hF + jT*oz + hG*yT + by*eq + aiM>>(uint(oB)%64)
	aiO = aiN + hH
	ava = aiN - aiO&oC
	*(*uint32)(unsafe.Add(a, uint32(Lz))) = uint32(ava)
	aiP = jS*rc + er*eq + bw*hF + bx*yR + by*rb + aiG>>(uint(hI)%64)
	aiQ = aiP + oA
	oD = 4261412864
	avb = aiP - aiQ&oD
	*(*uint32)(unsafe.Add(a, uint32(LK))) = uint32(avb)
	aiR = bx*yP + bw*oy + hF*oz + hG*jT + by*er + aiO>>(uint(hI)%64)
	aiS = aiR + oA
	avc = aiR - aiS&oD
	*(*uint32)(unsafe.Add(a, uint32(Lv))) = uint32(avc)
	aiT = base.I64_extend_i32_s(LJ)
	aiU = hF*jS + er*er + eq*jT + bw*yQ + bx*rb + by*aiT + aiQ>>(uint(oB)%64)
	aiV = aiU + hH
	avd = aiU - aiV&oC
	*(*uint32)(unsafe.Add(a, uint32(LF))) = uint32(avd)
	aiW = -67108864
	aiX = aiB - aiC&aiW + aiS>>(uint(oB)%64)
	aiY = aiX + hH
	ave = aiD - aiE&oD + int64(uint64(aiY)>>(uint(hI)%64))
	*(*uint32)(unsafe.Add(a, uint32(LB))) = uint32(ave)
	avf = aiX - aiY&oC
	*(*uint32)(unsafe.Add(a, uint32(Lx))) = uint32(avf)
	aiZ = eq*hF + rc*yT + jS*yR + bw*rb + bx*aiT + aiV>>(uint(hI)%64)
	ai0 = aiZ + oA
	avg = aiZ - ai0&oD
	*(*uint32)(unsafe.Add(a, uint32(LI))) = uint32(avg)
	ai1 = aiJ - aiK&aiW + ai0>>(uint(oB)%64)*19
	ai2 = ai1 + hH
	avh = aiL - aiM&oD + int64(uint64(ai2)>>(uint(hI)%64))
	*(*uint32)(unsafe.Add(a, uint32(LC))) = uint32(avh)
	avi = ai1 - ai2&oC
	*(*uint32)(unsafe.Add(a, uint32(Lt))) = uint32(avi)
	LL = b + 48
	LM = b + 72
	LN = b + 60
	LO = *(*int32)(unsafe.Add(a, uint32(LN)))
	cP = 1
	es = base.I64_extend_i32_s(LO << (uint(cP) % 32))
	yU = base.I64_extend_i32_s(LO)
	LP = b + 64
	LQ = *(*int32)(unsafe.Add(a, uint32(LP)))
	et = base.I64_extend_i32_s(LQ)
	LR = b + 56
	LS = *(*int32)(unsafe.Add(a, uint32(LR)))
	jU = base.I64_extend_i32_s(LS << (uint(cP) % 32))
	LT = b + 68
	ux = *(*int32)(unsafe.Add(a, uint32(LT)))
	jV = base.I64_extend_i32_s(ux << (uint(cP) % 32))
	LU = b + 52
	LV = *(*int32)(unsafe.Add(a, uint32(LU)))
	bz = base.I64_extend_i32_s(LV << (uint(cP) % 32))
	uy = *(*int32)(unsafe.Add(a, uint32(LM)))
	hJ = base.I64_extend_i32_s(uy)
	LW = *(*int32)(unsafe.Add(a, uint32(LL)))
	bA = base.I64_extend_i32_s(LW << (uint(cP) % 32))
	LX = b + 80
	LY = *(*int32)(unsafe.Add(a, uint32(LX)))
	LZ = 19
	hK = base.I64_extend_i32_s(LY * LZ)
	rd = base.I64_extend_i32_s(LY)
	L0 = b + 84
	L1 = *(*int32)(unsafe.Add(a, uint32(L0)))
	uz = 38
	bB = base.I64_extend_i32_s(L1 * uz)
	L2 = b + 76
	uA = *(*int32)(unsafe.Add(a, uint32(L2)))
	yV = base.I64_extend_i32_s(uA << (uint(cP) % 32))
	re = base.I64_extend_i32_s(ux)
	oE = base.I64_extend_i32_s(LS)
	oF = base.I64_extend_i32_s(uA * uz)
	yW = base.I64_extend_i32_s(uA)
	ai3 = bz*es + oE*oE + bA*et + oF*yW + hK*base.I64_extend_i32_s(uy<<(uint(cP)%32)) + bB*jV
	hL = 33554432
	ai4 = ai3 + hL
	hM = 26
	ai5 = bz*et + jU*yU + re*bA + hK*yV + bB*hJ + ai4>>(uint(hM)%64)
	oG = 16777216
	ai6 = ai5 + oG
	oH = 25
	ai7 = es*yU + et*jU + jV*bz + hJ*bA + hK*rd + bB*yV + ai6>>(uint(oH)%64)
	ai8 = ai7 + hL
	oI = 4227858432
	avj = ai7 - ai8&oI
	*(*uint32)(unsafe.Add(a, uint32(LM))) = uint32(avj)
	ai9 = base.I64_extend_i32_s(LV)
	yX = base.I64_extend_i32_s(uy * LZ)
	yY = base.I64_extend_i32_s(LQ << (uint(cP) % 32))
	aja = base.I64_extend_i32_s(LW)
	ajb = base.I64_extend_i32_s(ux*uz)*re + aja*aja + yX*yY + es*oF + hK*jU + bz*bB
	ajc = ajb + hL
	ajd = jV*yX + bA*ai9 + et*oF + hK*es + bB*oE + ajc>>(uint(hM)%64)
	aje = ajd + oG
	ajf = bA*oE + bz*ai9 + yX*hJ + jV*oF + hK*yY + bB*es + aje>>(uint(oH)%64)
	ajg = ajf + hL
	avk = ajf - ajg&oI
	*(*uint32)(unsafe.Add(a, uint32(LR))) = uint32(avk)
	ajh = jU*re + et*es + bz*hJ + bA*yW + bB*rd + ai8>>(uint(hM)%64)
	aji = ajh + oG
	oJ = 4261412864
	avl = ajh - aji&oJ
	*(*uint32)(unsafe.Add(a, uint32(L2))) = uint32(avl)
	ajj = bA*yU + bz*oE + hJ*oF + hK*jV + bB*et + ajg>>(uint(hM)%64)
	ajk = ajj + oG
	avm = ajj - ajk&oJ
	*(*uint32)(unsafe.Add(a, uint32(LN))) = uint32(avm)
	ajl = base.I64_extend_i32_s(L1)
	ajm = hJ*jU + et*et + es*jV + bz*yV + bA*rd + bB*ajl + aji>>(uint(oH)%64)
	ajn = ajm + hL
	avn = ajm - ajn&oI
	*(*uint32)(unsafe.Add(a, uint32(LX))) = uint32(avn)
	ajo = -67108864
	ajp = ai3 - ai4&ajo + ajk>>(uint(oH)%64)
	ajq = ajp + hL
	avo = ai5 - ai6&oJ + int64(uint64(ajq)>>(uint(hM)%64))
	*(*uint32)(unsafe.Add(a, uint32(LT))) = uint32(avo)
	avp = ajp - ajq&oI
	*(*uint32)(unsafe.Add(a, uint32(LP))) = uint32(avp)
	ajr = es*hJ + re*yY + jU*yW + bz*rd + bA*ajl + ajn>>(uint(hM)%64)
	ajs = ajr + oG
	avq = ajr - ajs&oJ
	*(*uint32)(unsafe.Add(a, uint32(L0))) = uint32(avq)
	ajt = ajb - ajc&ajo + ajs>>(uint(oH)%64)*19
	aju = ajt + hL
	avr = ajd - aje&oJ + int64(uint64(aju)>>(uint(hM)%64))
	*(*uint32)(unsafe.Add(a, uint32(LU))) = uint32(avr)
	avs = ajt - aju&oI
	*(*uint32)(unsafe.Add(a, uint32(LL))) = uint32(avs)
	L3 = b + 48
	L4 = b + 72
	L5 = b + 60
	L6 = *(*int32)(unsafe.Add(a, uint32(L5)))
	cQ = 1
	eu = base.I64_extend_i32_s(L6 << (uint(cQ) % 32))
	yZ = base.I64_extend_i32_s(L6)
	L7 = b + 64
	L8 = *(*int32)(unsafe.Add(a, uint32(L7)))
	ev = base.I64_extend_i32_s(L8)
	L9 = b + 56
	Ma = *(*int32)(unsafe.Add(a, uint32(L9)))
	jW = base.I64_extend_i32_s(Ma << (uint(cQ) % 32))
	Mb = b + 68
	uB = *(*int32)(unsafe.Add(a, uint32(Mb)))
	jX = base.I64_extend_i32_s(uB << (uint(cQ) % 32))
	Mc = b + 52
	Md = *(*int32)(unsafe.Add(a, uint32(Mc)))
	bC = base.I64_extend_i32_s(Md << (uint(cQ) % 32))
	uC = *(*int32)(unsafe.Add(a, uint32(L4)))
	hN = base.I64_extend_i32_s(uC)
	Me = *(*int32)(unsafe.Add(a, uint32(L3)))
	bD = base.I64_extend_i32_s(Me << (uint(cQ) % 32))
	Mf = b + 80
	Mg = *(*int32)(unsafe.Add(a, uint32(Mf)))
	Mh = 19
	hO = base.I64_extend_i32_s(Mg * Mh)
	rf = base.I64_extend_i32_s(Mg)
	Mi = b + 84
	Mj = *(*int32)(unsafe.Add(a, uint32(Mi)))
	uD = 38
	bE = base.I64_extend_i32_s(Mj * uD)
	Mk = b + 76
	uE = *(*int32)(unsafe.Add(a, uint32(Mk)))
	y0 = base.I64_extend_i32_s(uE << (uint(cQ) % 32))
	rg = base.I64_extend_i32_s(uB)
	oK = base.I64_extend_i32_s(Ma)
	oL = base.I64_extend_i32_s(uE * uD)
	y1 = base.I64_extend_i32_s(uE)
	ajv = bC*eu + oK*oK + bD*ev + oL*y1 + hO*base.I64_extend_i32_s(uC<<(uint(cQ)%32)) + bE*jX
	hP = 33554432
	ajw = ajv + hP
	hQ = 26
	ajx = bC*ev + jW*yZ + rg*bD + hO*y0 + bE*hN + ajw>>(uint(hQ)%64)
	oM = 16777216
	ajy = ajx + oM
	oN = 25
	ajz = eu*yZ + ev*jW + jX*bC + hN*bD + hO*rf + bE*y0 + ajy>>(uint(oN)%64)
	ajA = ajz + hP
	oO = 4227858432
	avt = ajz - ajA&oO
	*(*uint32)(unsafe.Add(a, uint32(L4))) = uint32(avt)
	ajB = base.I64_extend_i32_s(Md)
	y2 = base.I64_extend_i32_s(uC * Mh)
	y3 = base.I64_extend_i32_s(L8 << (uint(cQ) % 32))
	ajC = base.I64_extend_i32_s(Me)
	ajD = base.I64_extend_i32_s(uB*uD)*rg + ajC*ajC + y2*y3 + eu*oL + hO*jW + bC*bE
	ajE = ajD + hP
	ajF = jX*y2 + bD*ajB + ev*oL + hO*eu + bE*oK + ajE>>(uint(hQ)%64)
	ajG = ajF + oM
	ajH = bD*oK + bC*ajB + y2*hN + jX*oL + hO*y3 + bE*eu + ajG>>(uint(oN)%64)
	ajI = ajH + hP
	avu = ajH - ajI&oO
	*(*uint32)(unsafe.Add(a, uint32(L9))) = uint32(avu)
	ajJ = jW*rg + ev*eu + bC*hN + bD*y1 + bE*rf + ajA>>(uint(hQ)%64)
	ajK = ajJ + oM
	oP = 4261412864
	avv = ajJ - ajK&oP
	*(*uint32)(unsafe.Add(a, uint32(Mk))) = uint32(avv)
	ajL = bD*yZ + bC*oK + hN*oL + hO*jX + bE*ev + ajI>>(uint(hQ)%64)
	ajM = ajL + oM
	avw = ajL - ajM&oP
	*(*uint32)(unsafe.Add(a, uint32(L5))) = uint32(avw)
	ajN = base.I64_extend_i32_s(Mj)
	ajO = hN*jW + ev*ev + eu*jX + bC*y0 + bD*rf + bE*ajN + ajK>>(uint(oN)%64)
	ajP = ajO + hP
	avx = ajO - ajP&oO
	*(*uint32)(unsafe.Add(a, uint32(Mf))) = uint32(avx)
	ajQ = -67108864
	ajR = ajv - ajw&ajQ + ajM>>(uint(oN)%64)
	ajS = ajR + hP
	avy = ajx - ajy&oP + int64(uint64(ajS)>>(uint(hQ)%64))
	*(*uint32)(unsafe.Add(a, uint32(Mb))) = uint32(avy)
	avz = ajR - ajS&oO
	*(*uint32)(unsafe.Add(a, uint32(L7))) = uint32(avz)
	ajT = eu*hN + rg*y3 + jW*y1 + bC*rf + bD*ajN + ajP>>(uint(hQ)%64)
	ajU = ajT + oM
	avA = ajT - ajU&oP
	*(*uint32)(unsafe.Add(a, uint32(Mi))) = uint32(avA)
	ajV = ajD - ajE&ajQ + ajU>>(uint(oN)%64)*19
	ajW = ajV + hP
	avB = ajF - ajG&oP + int64(uint64(ajW)>>(uint(hQ)%64))
	*(*uint32)(unsafe.Add(a, uint32(Mc))) = uint32(avB)
	avC = ajV - ajW&oO
	*(*uint32)(unsafe.Add(a, uint32(L3))) = uint32(avC)
	Ml = b + 48
	Mm = b + 72
	Mn = b + 60
	Mo = *(*int32)(unsafe.Add(a, uint32(Mn)))
	cR = 1
	ew = base.I64_extend_i32_s(Mo << (uint(cR) % 32))
	y4 = base.I64_extend_i32_s(Mo)
	Mp = b + 64
	Mq = *(*int32)(unsafe.Add(a, uint32(Mp)))
	ex = base.I64_extend_i32_s(Mq)
	Mr = b + 56
	Ms = *(*int32)(unsafe.Add(a, uint32(Mr)))
	jY = base.I64_extend_i32_s(Ms << (uint(cR) % 32))
	Mt = b + 68
	uF = *(*int32)(unsafe.Add(a, uint32(Mt)))
	jZ = base.I64_extend_i32_s(uF << (uint(cR) % 32))
	Mu = b + 52
	Mv = *(*int32)(unsafe.Add(a, uint32(Mu)))
	bF = base.I64_extend_i32_s(Mv << (uint(cR) % 32))
	uG = *(*int32)(unsafe.Add(a, uint32(Mm)))
	hR = base.I64_extend_i32_s(uG)
	Mw = *(*int32)(unsafe.Add(a, uint32(Ml)))
	bG = base.I64_extend_i32_s(Mw << (uint(cR) % 32))
	Mx = b + 80
	My = *(*int32)(unsafe.Add(a, uint32(Mx)))
	Mz = 19
	hS = base.I64_extend_i32_s(My * Mz)
	rh = base.I64_extend_i32_s(My)
	MA = b + 84
	MB = *(*int32)(unsafe.Add(a, uint32(MA)))
	uH = 38
	bH = base.I64_extend_i32_s(MB * uH)
	MC = b + 76
	uI = *(*int32)(unsafe.Add(a, uint32(MC)))
	y5 = base.I64_extend_i32_s(uI << (uint(cR) % 32))
	ri = base.I64_extend_i32_s(uF)
	oQ = base.I64_extend_i32_s(Ms)
	oR = base.I64_extend_i32_s(uI * uH)
	y6 = base.I64_extend_i32_s(uI)
	ajX = bF*ew + oQ*oQ + bG*ex + oR*y6 + hS*base.I64_extend_i32_s(uG<<(uint(cR)%32)) + bH*jZ
	hT = 33554432
	ajY = ajX + hT
	hU = 26
	ajZ = bF*ex + jY*y4 + ri*bG + hS*y5 + bH*hR + ajY>>(uint(hU)%64)
	oS = 16777216
	aj0 = ajZ + oS
	oT = 25
	aj1 = ew*y4 + ex*jY + jZ*bF + hR*bG + hS*rh + bH*y5 + aj0>>(uint(oT)%64)
	aj2 = aj1 + hT
	oU = 4227858432
	avD = aj1 - aj2&oU
	*(*uint32)(unsafe.Add(a, uint32(Mm))) = uint32(avD)
	aj3 = base.I64_extend_i32_s(Mv)
	y7 = base.I64_extend_i32_s(uG * Mz)
	y8 = base.I64_extend_i32_s(Mq << (uint(cR) % 32))
	aj4 = base.I64_extend_i32_s(Mw)
	aj5 = base.I64_extend_i32_s(uF*uH)*ri + aj4*aj4 + y7*y8 + ew*oR + hS*jY + bF*bH
	aj6 = aj5 + hT
	aj7 = jZ*y7 + bG*aj3 + ex*oR + hS*ew + bH*oQ + aj6>>(uint(hU)%64)
	aj8 = aj7 + oS
	aj9 = bG*oQ + bF*aj3 + y7*hR + jZ*oR + hS*y8 + bH*ew + aj8>>(uint(oT)%64)
	aka = aj9 + hT
	avE = aj9 - aka&oU
	*(*uint32)(unsafe.Add(a, uint32(Mr))) = uint32(avE)
	akb = jY*ri + ex*ew + bF*hR + bG*y6 + bH*rh + aj2>>(uint(hU)%64)
	akc = akb + oS
	oV = 4261412864
	avF = akb - akc&oV
	*(*uint32)(unsafe.Add(a, uint32(MC))) = uint32(avF)
	akd = bG*y4 + bF*oQ + hR*oR + hS*jZ + bH*ex + aka>>(uint(hU)%64)
	ake = akd + oS
	avG = akd - ake&oV
	*(*uint32)(unsafe.Add(a, uint32(Mn))) = uint32(avG)
	akf = base.I64_extend_i32_s(MB)
	akg = hR*jY + ex*ex + ew*jZ + bF*y5 + bG*rh + bH*akf + akc>>(uint(oT)%64)
	akh = akg + hT
	avH = akg - akh&oU
	*(*uint32)(unsafe.Add(a, uint32(Mx))) = uint32(avH)
	aki = -67108864
	akj = ajX - ajY&aki + ake>>(uint(oT)%64)
	akk = akj + hT
	avI = ajZ - aj0&oV + int64(uint64(akk)>>(uint(hU)%64))
	*(*uint32)(unsafe.Add(a, uint32(Mt))) = uint32(avI)
	avJ = akj - akk&oU
	*(*uint32)(unsafe.Add(a, uint32(Mp))) = uint32(avJ)
	akl = ew*hR + ri*y8 + jY*y6 + bF*rh + bG*akf + akh>>(uint(hU)%64)
	akm = akl + oS
	avK = akl - akm&oV
	*(*uint32)(unsafe.Add(a, uint32(MA))) = uint32(avK)
	akn = aj5 - aj6&aki + akm>>(uint(oT)%64)*19
	ako = akn + hT
	avL = aj7 - aj8&oV + int64(uint64(ako)>>(uint(hU)%64))
	*(*uint32)(unsafe.Add(a, uint32(Mu))) = uint32(avL)
	avM = akn - ako&oU
	*(*uint32)(unsafe.Add(a, uint32(Ml))) = uint32(avM)
	MD = b + 48
	ME = b + 72
	MF = b + 60
	MG = *(*int32)(unsafe.Add(a, uint32(MF)))
	cS = 1
	ey = base.I64_extend_i32_s(MG << (uint(cS) % 32))
	y9 = base.I64_extend_i32_s(MG)
	MH = b + 64
	MI = *(*int32)(unsafe.Add(a, uint32(MH)))
	ez = base.I64_extend_i32_s(MI)
	MJ = b + 56
	MK = *(*int32)(unsafe.Add(a, uint32(MJ)))
	j0 = base.I64_extend_i32_s(MK << (uint(cS) % 32))
	ML = b + 68
	uJ = *(*int32)(unsafe.Add(a, uint32(ML)))
	j1 = base.I64_extend_i32_s(uJ << (uint(cS) % 32))
	MM = b + 52
	MN = *(*int32)(unsafe.Add(a, uint32(MM)))
	bI = base.I64_extend_i32_s(MN << (uint(cS) % 32))
	uK = *(*int32)(unsafe.Add(a, uint32(ME)))
	hV = base.I64_extend_i32_s(uK)
	MO = *(*int32)(unsafe.Add(a, uint32(MD)))
	bJ = base.I64_extend_i32_s(MO << (uint(cS) % 32))
	MP = b + 80
	MQ = *(*int32)(unsafe.Add(a, uint32(MP)))
	MR = 19
	hW = base.I64_extend_i32_s(MQ * MR)
	rj = base.I64_extend_i32_s(MQ)
	MS = b + 84
	MT = *(*int32)(unsafe.Add(a, uint32(MS)))
	uL = 38
	bK = base.I64_extend_i32_s(MT * uL)
	MU = b + 76
	uM = *(*int32)(unsafe.Add(a, uint32(MU)))
	za = base.I64_extend_i32_s(uM << (uint(cS) % 32))
	rk = base.I64_extend_i32_s(uJ)
	oW = base.I64_extend_i32_s(MK)
	oX = base.I64_extend_i32_s(uM * uL)
	zb = base.I64_extend_i32_s(uM)
	akp = bI*ey + oW*oW + bJ*ez + oX*zb + hW*base.I64_extend_i32_s(uK<<(uint(cS)%32)) + bK*j1
	hX = 33554432
	akq = akp + hX
	hY = 26
	akr = bI*ez + j0*y9 + rk*bJ + hW*za + bK*hV + akq>>(uint(hY)%64)
	oY = 16777216
	aks = akr + oY
	oZ = 25
	akt = ey*y9 + ez*j0 + j1*bI + hV*bJ + hW*rj + bK*za + aks>>(uint(oZ)%64)
	aku = akt + hX
	o0 = 4227858432
	avN = akt - aku&o0
	*(*uint32)(unsafe.Add(a, uint32(ME))) = uint32(avN)
	akv = base.I64_extend_i32_s(MN)
	zc = base.I64_extend_i32_s(uK * MR)
	zd = base.I64_extend_i32_s(MI << (uint(cS) % 32))
	akw = base.I64_extend_i32_s(MO)
	akx = base.I64_extend_i32_s(uJ*uL)*rk + akw*akw + zc*zd + ey*oX + hW*j0 + bI*bK
	aky = akx + hX
	akz = j1*zc + bJ*akv + ez*oX + hW*ey + bK*oW + aky>>(uint(hY)%64)
	akA = akz + oY
	akB = bJ*oW + bI*akv + zc*hV + j1*oX + hW*zd + bK*ey + akA>>(uint(oZ)%64)
	akC = akB + hX
	avO = akB - akC&o0
	*(*uint32)(unsafe.Add(a, uint32(MJ))) = uint32(avO)
	akD = j0*rk + ez*ey + bI*hV + bJ*zb + bK*rj + aku>>(uint(hY)%64)
	akE = akD + oY
	o1 = 4261412864
	avP = akD - akE&o1
	*(*uint32)(unsafe.Add(a, uint32(MU))) = uint32(avP)
	akF = bJ*y9 + bI*oW + hV*oX + hW*j1 + bK*ez + akC>>(uint(hY)%64)
	akG = akF + oY
	avQ = akF - akG&o1
	*(*uint32)(unsafe.Add(a, uint32(MF))) = uint32(avQ)
	akH = base.I64_extend_i32_s(MT)
	akI = hV*j0 + ez*ez + ey*j1 + bI*za + bJ*rj + bK*akH + akE>>(uint(oZ)%64)
	akJ = akI + hX
	avR = akI - akJ&o0
	*(*uint32)(unsafe.Add(a, uint32(MP))) = uint32(avR)
	akK = -67108864
	akL = akp - akq&akK + akG>>(uint(oZ)%64)
	akM = akL + hX
	avS = akr - aks&o1 + int64(uint64(akM)>>(uint(hY)%64))
	*(*uint32)(unsafe.Add(a, uint32(ML))) = uint32(avS)
	avT = akL - akM&o0
	*(*uint32)(unsafe.Add(a, uint32(MH))) = uint32(avT)
	akN = ey*hV + rk*zd + j0*zb + bI*rj + bJ*akH + akJ>>(uint(hY)%64)
	akO = akN + oY
	avU = akN - akO&o1
	*(*uint32)(unsafe.Add(a, uint32(MS))) = uint32(avU)
	akP = akx - aky&akK + akO>>(uint(oZ)%64)*19
	akQ = akP + hX
	avV = akz - akA&o1 + int64(uint64(akQ)>>(uint(hY)%64))
	*(*uint32)(unsafe.Add(a, uint32(MM))) = uint32(avV)
	avW = akP - akQ&o0
	*(*uint32)(unsafe.Add(a, uint32(MD))) = uint32(avW)
	uN = b + 96
	MV = b + 48
	Fn27416(m, uN, MV, uN)
	a = m.M
	MW = *(*int32)(unsafe.Add(a, uint32(b+108)))
	cT = 1
	eA = base.I64_extend_i32_s(MW << (uint(cT) % 32))
	ze = base.I64_extend_i32_s(MW)
	MX = *(*int32)(unsafe.Add(a, uint32(b+112)))
	eB = base.I64_extend_i32_s(MX)
	MY = *(*int32)(unsafe.Add(a, uint32(b+104)))
	j2 = base.I64_extend_i32_s(MY << (uint(cT) % 32))
	uO = *(*int32)(unsafe.Add(a, uint32(b+116)))
	j3 = base.I64_extend_i32_s(uO << (uint(cT) % 32))
	MZ = *(*int32)(unsafe.Add(a, uint32(b+100)))
	bL = base.I64_extend_i32_s(MZ << (uint(cT) % 32))
	uP = *(*int32)(unsafe.Add(a, uint32(b+120)))
	hZ = base.I64_extend_i32_s(uP)
	M0 = *(*int32)(unsafe.Add(a, uint32(uN)))
	bM = base.I64_extend_i32_s(M0 << (uint(cT) % 32))
	M1 = *(*int32)(unsafe.Add(a, uint32(b+128)))
	M2 = 19
	h0 = base.I64_extend_i32_s(M1 * M2)
	rl = base.I64_extend_i32_s(M1)
	M3 = *(*int32)(unsafe.Add(a, uint32(b+132)))
	uQ = 38
	bN = base.I64_extend_i32_s(M3 * uQ)
	uR = *(*int32)(unsafe.Add(a, uint32(b+124)))
	zf = base.I64_extend_i32_s(uR << (uint(cT) % 32))
	rm = base.I64_extend_i32_s(uO)
	o2 = base.I64_extend_i32_s(MY)
	o3 = base.I64_extend_i32_s(uR * uQ)
	zg = base.I64_extend_i32_s(uR)
	akR = bL*eA + o2*o2 + bM*eB + o3*zg + h0*base.I64_extend_i32_s(uP<<(uint(cT)%32)) + bN*j3
	h1 = 33554432
	akS = akR + h1
	h2 = 26
	akT = bL*eB + j2*ze + rm*bM + h0*zf + bN*hZ + akS>>(uint(h2)%64)
	o4 = 16777216
	akU = akT + o4
	o5 = 25
	akV = eA*ze + eB*j2 + j3*bL + hZ*bM + h0*rl + bN*zf + akU>>(uint(o5)%64)
	akW = akV + h1
	o6 = 4227858432
	avX = akV - akW&o6
	*(*uint32)(unsafe.Add(a, uint32(b+72))) = uint32(avX)
	akX = base.I64_extend_i32_s(MZ)
	zh = base.I64_extend_i32_s(uP * M2)
	zi = base.I64_extend_i32_s(MX << (uint(cT) % 32))
	akY = base.I64_extend_i32_s(M0)
	akZ = base.I64_extend_i32_s(uO*uQ)*rm + akY*akY + zh*zi + eA*o3 + h0*j2 + bL*bN
	ak0 = akZ + h1
	ak1 = j3*zh + bM*akX + eB*o3 + h0*eA + bN*o2 + ak0>>(uint(h2)%64)
	ak2 = ak1 + o4
	ak3 = bM*o2 + bL*akX + zh*hZ + j3*o3 + h0*zi + bN*eA + ak2>>(uint(o5)%64)
	ak4 = ak3 + h1
	avY = ak3 - ak4&o6
	*(*uint32)(unsafe.Add(a, uint32(b+56))) = uint32(avY)
	ak5 = j2*rm + eB*eA + bL*hZ + bM*zg + bN*rl + akW>>(uint(h2)%64)
	ak6 = ak5 + o4
	o7 = 4261412864
	avZ = ak5 - ak6&o7
	*(*uint32)(unsafe.Add(a, uint32(b+76))) = uint32(avZ)
	ak7 = bM*ze + bL*o2 + hZ*o3 + h0*j3 + bN*eB + ak4>>(uint(h2)%64)
	ak8 = ak7 + o4
	av0 = ak7 - ak8&o7
	*(*uint32)(unsafe.Add(a, uint32(b+60))) = uint32(av0)
	ak9 = base.I64_extend_i32_s(M3)
	ala = hZ*j2 + eB*eB + eA*j3 + bL*zf + bM*rl + bN*ak9 + ak6>>(uint(o5)%64)
	alb = ala + h1
	av1 = ala - alb&o6
	*(*uint32)(unsafe.Add(a, uint32(b+80))) = uint32(av1)
	alc = -67108864
	ald = akR - akS&alc + ak8>>(uint(o5)%64)
	ale = ald + h1
	av2 = akT - akU&o7 + int64(uint64(ale)>>(uint(h2)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+68))) = uint32(av2)
	av3 = ald - ale&o6
	*(*uint32)(unsafe.Add(a, uint32(b+64))) = uint32(av3)
	alf = eA*hZ + rm*zi + j2*zg + bL*rl + bM*ak9 + alb>>(uint(h2)%64)
	alg = alf + o4
	av4 = alf - alg&o7
	*(*uint32)(unsafe.Add(a, uint32(b+84))) = uint32(av4)
	alh = akZ - ak0&alc + alg>>(uint(o5)%64)*19
	ali = alh + h1
	av5 = ak1 - ak2&o7 + int64(uint64(ali)>>(uint(h2)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+52))) = uint32(av5)
	av6 = alh - ali&o6
	*(*uint32)(unsafe.Add(a, uint32(MV))) = uint32(av6)
	M4 = 49
	for {
		M5 = b + 48
		M6 = b + 72
		M7 = b + 60
		M8 = *(*int32)(unsafe.Add(a, uint32(M7)))
		cU = 1
		eC = base.I64_extend_i32_s(M8 << (uint(cU) % 32))
		zj = base.I64_extend_i32_s(M8)
		M9 = b + 64
		Na = *(*int32)(unsafe.Add(a, uint32(M9)))
		eD = base.I64_extend_i32_s(Na)
		Nb = b + 56
		Nc = *(*int32)(unsafe.Add(a, uint32(Nb)))
		j4 = base.I64_extend_i32_s(Nc << (uint(cU) % 32))
		Nd = b + 68
		uS = *(*int32)(unsafe.Add(a, uint32(Nd)))
		j5 = base.I64_extend_i32_s(uS << (uint(cU) % 32))
		Ne = b + 52
		Nf = *(*int32)(unsafe.Add(a, uint32(Ne)))
		bO = base.I64_extend_i32_s(Nf << (uint(cU) % 32))
		uT = *(*int32)(unsafe.Add(a, uint32(M6)))
		h3 = base.I64_extend_i32_s(uT)
		Ng = *(*int32)(unsafe.Add(a, uint32(M5)))
		bP = base.I64_extend_i32_s(Ng << (uint(cU) % 32))
		Nh = b + 80
		Ni = *(*int32)(unsafe.Add(a, uint32(Nh)))
		Nj = 19
		h4 = base.I64_extend_i32_s(Ni * Nj)
		rn = base.I64_extend_i32_s(Ni)
		Nk = b + 84
		Nl = *(*int32)(unsafe.Add(a, uint32(Nk)))
		uU = 38
		bQ = base.I64_extend_i32_s(Nl * uU)
		Nm = b + 76
		uV = *(*int32)(unsafe.Add(a, uint32(Nm)))
		zk = base.I64_extend_i32_s(uV << (uint(cU) % 32))
		ro = base.I64_extend_i32_s(uS)
		o8 = base.I64_extend_i32_s(Nc)
		o9 = base.I64_extend_i32_s(uV * uU)
		zl = base.I64_extend_i32_s(uV)
		alj = bO*eC + o8*o8 + bP*eD + o9*zl + h4*base.I64_extend_i32_s(uT<<(uint(cU)%32)) + bQ*j5
		h5 = 33554432
		alk = alj + h5
		h6 = 26
		all = bO*eD + j4*zj + ro*bP + h4*zk + bQ*h3 + alk>>(uint(h6)%64)
		pa = 16777216
		alm = all + pa
		pb = 25
		aln = eC*zj + eD*j4 + j5*bO + h3*bP + h4*rn + bQ*zk + alm>>(uint(pb)%64)
		alo = aln + h5
		pc = 4227858432
		av7 = aln - alo&pc
		*(*uint32)(unsafe.Add(a, uint32(M6))) = uint32(av7)
		alp = base.I64_extend_i32_s(Nf)
		zm = base.I64_extend_i32_s(uT * Nj)
		zn = base.I64_extend_i32_s(Na << (uint(cU) % 32))
		alq = base.I64_extend_i32_s(Ng)
		alr = base.I64_extend_i32_s(uS*uU)*ro + alq*alq + zm*zn + eC*o9 + h4*j4 + bO*bQ
		als = alr + h5
		alt = j5*zm + bP*alp + eD*o9 + h4*eC + bQ*o8 + als>>(uint(h6)%64)
		alu = alt + pa
		alv = bP*o8 + bO*alp + zm*h3 + j5*o9 + h4*zn + bQ*eC + alu>>(uint(pb)%64)
		alw = alv + h5
		av8 = alv - alw&pc
		*(*uint32)(unsafe.Add(a, uint32(Nb))) = uint32(av8)
		alx = j4*ro + eD*eC + bO*h3 + bP*zl + bQ*rn + alo>>(uint(h6)%64)
		aly = alx + pa
		pd = 4261412864
		av9 = alx - aly&pd
		*(*uint32)(unsafe.Add(a, uint32(Nm))) = uint32(av9)
		alz = bP*zj + bO*o8 + h3*o9 + h4*j5 + bQ*eD + alw>>(uint(h6)%64)
		alA = alz + pa
		awa = alz - alA&pd
		*(*uint32)(unsafe.Add(a, uint32(M7))) = uint32(awa)
		alB = base.I64_extend_i32_s(Nl)
		alC = h3*j4 + eD*eD + eC*j5 + bO*zk + bP*rn + bQ*alB + aly>>(uint(pb)%64)
		alD = alC + h5
		awb = alC - alD&pc
		*(*uint32)(unsafe.Add(a, uint32(Nh))) = uint32(awb)
		alE = -67108864
		alF = alj - alk&alE + alA>>(uint(pb)%64)
		alG = alF + h5
		awc = all - alm&pd + int64(uint64(alG)>>(uint(h6)%64))
		*(*uint32)(unsafe.Add(a, uint32(Nd))) = uint32(awc)
		awd = alF - alG&pc
		*(*uint32)(unsafe.Add(a, uint32(M9))) = uint32(awd)
		alH = eC*h3 + ro*zn + j4*zl + bO*rn + bP*alB + alD>>(uint(h6)%64)
		alI = alH + pa
		awe = alH - alI&pd
		*(*uint32)(unsafe.Add(a, uint32(Nk))) = uint32(awe)
		alJ = alr - als&alE + alI>>(uint(pb)%64)*19
		alK = alJ + h5
		awf = alt - alu&pd + int64(uint64(alK)>>(uint(h6)%64))
		*(*uint32)(unsafe.Add(a, uint32(Ne))) = uint32(awf)
		awg = alJ - alK&pc
		*(*uint32)(unsafe.Add(a, uint32(M5))) = uint32(awg)
		Nn = M4 - 1
		if Nn != 0 {
			M4 = Nn
			continue
		}
		break
		break
	}
	uW = b + 48
	Fn27416(m, uW, uW, b+96)
	a = m.M
	No = *(*int32)(unsafe.Add(a, uint32(b+60)))
	cV = 1
	eE = base.I64_extend_i32_s(No << (uint(cV) % 32))
	zo = base.I64_extend_i32_s(No)
	Np = *(*int32)(unsafe.Add(a, uint32(b+64)))
	eF = base.I64_extend_i32_s(Np)
	Nq = *(*int32)(unsafe.Add(a, uint32(b+56)))
	j6 = base.I64_extend_i32_s(Nq << (uint(cV) % 32))
	uX = *(*int32)(unsafe.Add(a, uint32(b+68)))
	j7 = base.I64_extend_i32_s(uX << (uint(cV) % 32))
	Nr = *(*int32)(unsafe.Add(a, uint32(b+52)))
	bR = base.I64_extend_i32_s(Nr << (uint(cV) % 32))
	uY = *(*int32)(unsafe.Add(a, uint32(b+72)))
	h7 = base.I64_extend_i32_s(uY)
	Ns = *(*int32)(unsafe.Add(a, uint32(uW)))
	bS = base.I64_extend_i32_s(Ns << (uint(cV) % 32))
	Nt = *(*int32)(unsafe.Add(a, uint32(b+80)))
	Nu = 19
	h8 = base.I64_extend_i32_s(Nt * Nu)
	rp = base.I64_extend_i32_s(Nt)
	Nv = *(*int32)(unsafe.Add(a, uint32(b+84)))
	uZ = 38
	bT = base.I64_extend_i32_s(Nv * uZ)
	u0 = *(*int32)(unsafe.Add(a, uint32(b+76)))
	zp = base.I64_extend_i32_s(u0 << (uint(cV) % 32))
	rq = base.I64_extend_i32_s(uX)
	pe = base.I64_extend_i32_s(Nq)
	pf = base.I64_extend_i32_s(u0 * uZ)
	zq = base.I64_extend_i32_s(u0)
	alL = bR*eE + pe*pe + bS*eF + pf*zq + h8*base.I64_extend_i32_s(uY<<(uint(cV)%32)) + bT*j7
	h9 = 33554432
	alM = alL + h9
	ia = 26
	alN = bR*eF + j6*zo + rq*bS + h8*zp + bT*h7 + alM>>(uint(ia)%64)
	pg = 16777216
	alO = alN + pg
	ph = 25
	alP = eE*zo + eF*j6 + j7*bR + h7*bS + h8*rp + bT*zp + alO>>(uint(ph)%64)
	alQ = alP + h9
	pi = 4227858432
	awh = alP - alQ&pi
	*(*uint32)(unsafe.Add(a, uint32(b+24))) = uint32(awh)
	alR = base.I64_extend_i32_s(Nr)
	zr = base.I64_extend_i32_s(uY * Nu)
	zs = base.I64_extend_i32_s(Np << (uint(cV) % 32))
	alS = base.I64_extend_i32_s(Ns)
	alT = base.I64_extend_i32_s(uX*uZ)*rq + alS*alS + zr*zs + eE*pf + h8*j6 + bR*bT
	alU = alT + h9
	alV = j7*zr + bS*alR + eF*pf + h8*eE + bT*pe + alU>>(uint(ia)%64)
	alW = alV + pg
	alX = bS*pe + bR*alR + zr*h7 + j7*pf + h8*zs + bT*eE + alW>>(uint(ph)%64)
	alY = alX + h9
	awi = alX - alY&pi
	*(*uint32)(unsafe.Add(a, uint32(b+8))) = uint32(awi)
	alZ = j6*rq + eF*eE + bR*h7 + bS*zq + bT*rp + alQ>>(uint(ia)%64)
	al0 = alZ + pg
	pj = 4261412864
	awj = alZ - al0&pj
	*(*uint32)(unsafe.Add(a, uint32(b+28))) = uint32(awj)
	al1 = bS*zo + bR*pe + h7*pf + h8*j7 + bT*eF + alY>>(uint(ia)%64)
	al2 = al1 + pg
	awk = al1 - al2&pj
	*(*uint32)(unsafe.Add(a, uint32(b+12))) = uint32(awk)
	al3 = base.I64_extend_i32_s(Nv)
	al4 = h7*j6 + eF*eF + eE*j7 + bR*zp + bS*rp + bT*al3 + al0>>(uint(ph)%64)
	al5 = al4 + h9
	awl = al4 - al5&pi
	*(*uint32)(unsafe.Add(a, uint32(b+32))) = uint32(awl)
	al6 = -67108864
	al7 = alL - alM&al6 + al2>>(uint(ph)%64)
	al8 = al7 + h9
	awm = alN - alO&pj + int64(uint64(al8)>>(uint(ia)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+20))) = uint32(awm)
	awn = al7 - al8&pi
	*(*uint32)(unsafe.Add(a, uint32(b+16))) = uint32(awn)
	al9 = eE*h7 + rq*zs + j6*zq + bR*rp + bS*al3 + al5>>(uint(ia)%64)
	ama = al9 + pg
	awo = al9 - ama&pj
	*(*uint32)(unsafe.Add(a, uint32(b+36))) = uint32(awo)
	amb = alT - alU&al6 + ama>>(uint(ph)%64)*19
	amc = amb + h9
	awp = alV - alW&pj + int64(uint64(amc)>>(uint(ia)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+4))) = uint32(awp)
	awq = amb - amc&pi
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(awq)
	Nw = 99
	for {
		Nx = b + 24
		Ny = b + 12
		Nz = *(*int32)(unsafe.Add(a, uint32(Ny)))
		cW = 1
		eG = base.I64_extend_i32_s(Nz << (uint(cW) % 32))
		zt = base.I64_extend_i32_s(Nz)
		NA = b + 16
		NB = *(*int32)(unsafe.Add(a, uint32(NA)))
		eH = base.I64_extend_i32_s(NB)
		NC = b + 8
		ND = *(*int32)(unsafe.Add(a, uint32(NC)))
		j8 = base.I64_extend_i32_s(ND << (uint(cW) % 32))
		NE = b + 20
		u1 = *(*int32)(unsafe.Add(a, uint32(NE)))
		j9 = base.I64_extend_i32_s(u1 << (uint(cW) % 32))
		NF = b + 4
		NG = *(*int32)(unsafe.Add(a, uint32(NF)))
		bU = base.I64_extend_i32_s(NG << (uint(cW) % 32))
		u2 = *(*int32)(unsafe.Add(a, uint32(Nx)))
		ib = base.I64_extend_i32_s(u2)
		NH = *(*int32)(unsafe.Add(a, uint32(b)))
		bV = base.I64_extend_i32_s(NH << (uint(cW) % 32))
		NI = b + 32
		NJ = *(*int32)(unsafe.Add(a, uint32(NI)))
		NK = 19
		ic = base.I64_extend_i32_s(NJ * NK)
		rr = base.I64_extend_i32_s(NJ)
		NL = b + 36
		NM = *(*int32)(unsafe.Add(a, uint32(NL)))
		u3 = 38
		bW = base.I64_extend_i32_s(NM * u3)
		NN = b + 28
		u4 = *(*int32)(unsafe.Add(a, uint32(NN)))
		zu = base.I64_extend_i32_s(u4 << (uint(cW) % 32))
		rs = base.I64_extend_i32_s(u1)
		pk = base.I64_extend_i32_s(ND)
		pl = base.I64_extend_i32_s(u4 * u3)
		zv = base.I64_extend_i32_s(u4)
		amd = bU*eG + pk*pk + bV*eH + pl*zv + ic*base.I64_extend_i32_s(u2<<(uint(cW)%32)) + bW*j9
		id = 33554432
		ame = amd + id
		ie = 26
		amf = bU*eH + j8*zt + rs*bV + ic*zu + bW*ib + ame>>(uint(ie)%64)
		pm = 16777216
		amg = amf + pm
		pn = 25
		amh = eG*zt + eH*j8 + j9*bU + ib*bV + ic*rr + bW*zu + amg>>(uint(pn)%64)
		ami = amh + id
		po = 4227858432
		awr = amh - ami&po
		*(*uint32)(unsafe.Add(a, uint32(Nx))) = uint32(awr)
		amj = base.I64_extend_i32_s(NG)
		zw = base.I64_extend_i32_s(u2 * NK)
		zx = base.I64_extend_i32_s(NB << (uint(cW) % 32))
		amk = base.I64_extend_i32_s(NH)
		aml = base.I64_extend_i32_s(u1*u3)*rs + amk*amk + zw*zx + eG*pl + ic*j8 + bU*bW
		amm = aml + id
		amn = j9*zw + bV*amj + eH*pl + ic*eG + bW*pk + amm>>(uint(ie)%64)
		amo = amn + pm
		amp = bV*pk + bU*amj + zw*ib + j9*pl + ic*zx + bW*eG + amo>>(uint(pn)%64)
		amq = amp + id
		aws = amp - amq&po
		*(*uint32)(unsafe.Add(a, uint32(NC))) = uint32(aws)
		amr = j8*rs + eH*eG + bU*ib + bV*zv + bW*rr + ami>>(uint(ie)%64)
		ams = amr + pm
		pp = 4261412864
		awt = amr - ams&pp
		*(*uint32)(unsafe.Add(a, uint32(NN))) = uint32(awt)
		amt = bV*zt + bU*pk + ib*pl + ic*j9 + bW*eH + amq>>(uint(ie)%64)
		amu = amt + pm
		awu = amt - amu&pp
		*(*uint32)(unsafe.Add(a, uint32(Ny))) = uint32(awu)
		amv = base.I64_extend_i32_s(NM)
		amw = ib*j8 + eH*eH + eG*j9 + bU*zu + bV*rr + bW*amv + ams>>(uint(pn)%64)
		amx = amw + id
		awv = amw - amx&po
		*(*uint32)(unsafe.Add(a, uint32(NI))) = uint32(awv)
		amy = -67108864
		amz = amd - ame&amy + amu>>(uint(pn)%64)
		amA = amz + id
		aww = amf - amg&pp + int64(uint64(amA)>>(uint(ie)%64))
		*(*uint32)(unsafe.Add(a, uint32(NE))) = uint32(aww)
		awx = amz - amA&po
		*(*uint32)(unsafe.Add(a, uint32(NA))) = uint32(awx)
		amB = eG*ib + rs*zx + j8*zv + bU*rr + bV*amv + amx>>(uint(ie)%64)
		amC = amB + pm
		awy = amB - amC&pp
		*(*uint32)(unsafe.Add(a, uint32(NL))) = uint32(awy)
		amD = aml - amm&amy + amC>>(uint(pn)%64)*19
		amE = amD + id
		awz = amn - amo&pp + int64(uint64(amE)>>(uint(ie)%64))
		*(*uint32)(unsafe.Add(a, uint32(NF))) = uint32(awz)
		awA = amD - amE&po
		*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(awA)
		NO = Nw - 1
		if NO != 0 {
			Nw = NO
			continue
		}
		break
		break
	}
	NP = b + 48
	Fn27416(m, NP, b, NP)
	a = m.M
	NQ = 50
	for {
		NR = b + 48
		NS = b + 72
		NT = b + 60
		NU = *(*int32)(unsafe.Add(a, uint32(NT)))
		cX = 1
		eI = base.I64_extend_i32_s(NU << (uint(cX) % 32))
		zy = base.I64_extend_i32_s(NU)
		NV = b + 64
		NW = *(*int32)(unsafe.Add(a, uint32(NV)))
		eJ = base.I64_extend_i32_s(NW)
		NX = b + 56
		NY = *(*int32)(unsafe.Add(a, uint32(NX)))
		ka = base.I64_extend_i32_s(NY << (uint(cX) % 32))
		NZ = b + 68
		u5 = *(*int32)(unsafe.Add(a, uint32(NZ)))
		kb = base.I64_extend_i32_s(u5 << (uint(cX) % 32))
		N0 = b + 52
		N1 = *(*int32)(unsafe.Add(a, uint32(N0)))
		bX = base.I64_extend_i32_s(N1 << (uint(cX) % 32))
		u6 = *(*int32)(unsafe.Add(a, uint32(NS)))
		ig = base.I64_extend_i32_s(u6)
		N2 = *(*int32)(unsafe.Add(a, uint32(NR)))
		bY = base.I64_extend_i32_s(N2 << (uint(cX) % 32))
		N3 = b + 80
		N4 = *(*int32)(unsafe.Add(a, uint32(N3)))
		N5 = 19
		ih = base.I64_extend_i32_s(N4 * N5)
		rt = base.I64_extend_i32_s(N4)
		N6 = b + 84
		N7 = *(*int32)(unsafe.Add(a, uint32(N6)))
		u7 = 38
		bZ = base.I64_extend_i32_s(N7 * u7)
		N8 = b + 76
		u8 = *(*int32)(unsafe.Add(a, uint32(N8)))
		zz = base.I64_extend_i32_s(u8 << (uint(cX) % 32))
		ru = base.I64_extend_i32_s(u5)
		pq = base.I64_extend_i32_s(NY)
		pr = base.I64_extend_i32_s(u8 * u7)
		zA = base.I64_extend_i32_s(u8)
		amF = bX*eI + pq*pq + bY*eJ + pr*zA + ih*base.I64_extend_i32_s(u6<<(uint(cX)%32)) + bZ*kb
		ii = 33554432
		amG = amF + ii
		ij = 26
		amH = bX*eJ + ka*zy + ru*bY + ih*zz + bZ*ig + amG>>(uint(ij)%64)
		ps = 16777216
		amI = amH + ps
		pt = 25
		amJ = eI*zy + eJ*ka + kb*bX + ig*bY + ih*rt + bZ*zz + amI>>(uint(pt)%64)
		amK = amJ + ii
		pu = 4227858432
		awB = amJ - amK&pu
		*(*uint32)(unsafe.Add(a, uint32(NS))) = uint32(awB)
		amL = base.I64_extend_i32_s(N1)
		zB = base.I64_extend_i32_s(u6 * N5)
		zC = base.I64_extend_i32_s(NW << (uint(cX) % 32))
		amM = base.I64_extend_i32_s(N2)
		amN = base.I64_extend_i32_s(u5*u7)*ru + amM*amM + zB*zC + eI*pr + ih*ka + bX*bZ
		amO = amN + ii
		amP = kb*zB + bY*amL + eJ*pr + ih*eI + bZ*pq + amO>>(uint(ij)%64)
		amQ = amP + ps
		amR = bY*pq + bX*amL + zB*ig + kb*pr + ih*zC + bZ*eI + amQ>>(uint(pt)%64)
		amS = amR + ii
		awC = amR - amS&pu
		*(*uint32)(unsafe.Add(a, uint32(NX))) = uint32(awC)
		amT = ka*ru + eJ*eI + bX*ig + bY*zA + bZ*rt + amK>>(uint(ij)%64)
		amU = amT + ps
		pv = 4261412864
		awD = amT - amU&pv
		*(*uint32)(unsafe.Add(a, uint32(N8))) = uint32(awD)
		amV = bY*zy + bX*pq + ig*pr + ih*kb + bZ*eJ + amS>>(uint(ij)%64)
		amW = amV + ps
		awE = amV - amW&pv
		*(*uint32)(unsafe.Add(a, uint32(NT))) = uint32(awE)
		amX = base.I64_extend_i32_s(N7)
		amY = ig*ka + eJ*eJ + eI*kb + bX*zz + bY*rt + bZ*amX + amU>>(uint(pt)%64)
		amZ = amY + ii
		awF = amY - amZ&pu
		*(*uint32)(unsafe.Add(a, uint32(N3))) = uint32(awF)
		am0 = -67108864
		am1 = amF - amG&am0 + amW>>(uint(pt)%64)
		am2 = am1 + ii
		awG = amH - amI&pv + int64(uint64(am2)>>(uint(ij)%64))
		*(*uint32)(unsafe.Add(a, uint32(NZ))) = uint32(awG)
		awH = am1 - am2&pu
		*(*uint32)(unsafe.Add(a, uint32(NV))) = uint32(awH)
		am3 = eI*ig + ru*zC + ka*zA + bX*rt + bY*amX + amZ>>(uint(ij)%64)
		am4 = am3 + ps
		awI = am3 - am4&pv
		*(*uint32)(unsafe.Add(a, uint32(N6))) = uint32(awI)
		am5 = amN - amO&am0 + am4>>(uint(pt)%64)*19
		am6 = am5 + ii
		awJ = amP - amQ&pv + int64(uint64(am6)>>(uint(ij)%64))
		*(*uint32)(unsafe.Add(a, uint32(N0))) = uint32(awJ)
		awK = am5 - am6&pu
		*(*uint32)(unsafe.Add(a, uint32(NR))) = uint32(awK)
		N9 = NQ - 1
		if N9 != 0 {
			NQ = N9
			continue
		}
		break
		break
	}
	pK = b + 96
	Fn27416(m, pK, b+48, pK)
	a = m.M
	Oa = b + 120
	Ob = b + 108
	Oc = *(*int32)(unsafe.Add(a, uint32(Ob)))
	cY = 1
	eK = base.I64_extend_i32_s(Oc << (uint(cY) % 32))
	zD = base.I64_extend_i32_s(Oc)
	Od = b + 112
	Oe = *(*int32)(unsafe.Add(a, uint32(Od)))
	eL = base.I64_extend_i32_s(Oe)
	Of = b + 104
	Og = *(*int32)(unsafe.Add(a, uint32(Of)))
	kc = base.I64_extend_i32_s(Og << (uint(cY) % 32))
	Oh = b + 116
	u9 = *(*int32)(unsafe.Add(a, uint32(Oh)))
	kd = base.I64_extend_i32_s(u9 << (uint(cY) % 32))
	Oi = b + 100
	Oj = *(*int32)(unsafe.Add(a, uint32(Oi)))
	b0 = base.I64_extend_i32_s(Oj << (uint(cY) % 32))
	va = *(*int32)(unsafe.Add(a, uint32(Oa)))
	ik = base.I64_extend_i32_s(va)
	Ok = *(*int32)(unsafe.Add(a, uint32(pK)))
	b1 = base.I64_extend_i32_s(Ok << (uint(cY) % 32))
	Ol = b + 128
	Om = *(*int32)(unsafe.Add(a, uint32(Ol)))
	On = 19
	il = base.I64_extend_i32_s(Om * On)
	rv = base.I64_extend_i32_s(Om)
	Oo = b + 132
	Op = *(*int32)(unsafe.Add(a, uint32(Oo)))
	vb = 38
	b2 = base.I64_extend_i32_s(Op * vb)
	Oq = b + 124
	vc = *(*int32)(unsafe.Add(a, uint32(Oq)))
	zE = base.I64_extend_i32_s(vc << (uint(cY) % 32))
	rw = base.I64_extend_i32_s(u9)
	pw = base.I64_extend_i32_s(Og)
	px = base.I64_extend_i32_s(vc * vb)
	zF = base.I64_extend_i32_s(vc)
	am7 = b0*eK + pw*pw + b1*eL + px*zF + il*base.I64_extend_i32_s(va<<(uint(cY)%32)) + b2*kd
	im = 33554432
	am8 = am7 + im
	in = 26
	am9 = b0*eL + kc*zD + rw*b1 + il*zE + b2*ik + am8>>(uint(in)%64)
	py = 16777216
	ana = am9 + py
	pz = 25
	anb = eK*zD + eL*kc + kd*b0 + ik*b1 + il*rv + b2*zE + ana>>(uint(pz)%64)
	anc = anb + im
	pA = 4227858432
	awL = anb - anc&pA
	*(*uint32)(unsafe.Add(a, uint32(Oa))) = uint32(awL)
	and = base.I64_extend_i32_s(Oj)
	zG = base.I64_extend_i32_s(va * On)
	zH = base.I64_extend_i32_s(Oe << (uint(cY) % 32))
	ane = base.I64_extend_i32_s(Ok)
	anf = base.I64_extend_i32_s(u9*vb)*rw + ane*ane + zG*zH + eK*px + il*kc + b0*b2
	ang = anf + im
	anh = kd*zG + b1*and + eL*px + il*eK + b2*pw + ang>>(uint(in)%64)
	ani = anh + py
	anj = b1*pw + b0*and + zG*ik + kd*px + il*zH + b2*eK + ani>>(uint(pz)%64)
	ank = anj + im
	awM = anj - ank&pA
	*(*uint32)(unsafe.Add(a, uint32(Of))) = uint32(awM)
	anl = kc*rw + eL*eK + b0*ik + b1*zF + b2*rv + anc>>(uint(in)%64)
	anm = anl + py
	pB = 4261412864
	awN = anl - anm&pB
	*(*uint32)(unsafe.Add(a, uint32(Oq))) = uint32(awN)
	ann = b1*zD + b0*pw + ik*px + il*kd + b2*eL + ank>>(uint(in)%64)
	ano = ann + py
	awO = ann - ano&pB
	*(*uint32)(unsafe.Add(a, uint32(Ob))) = uint32(awO)
	anp = base.I64_extend_i32_s(Op)
	anq = ik*kc + eL*eL + eK*kd + b0*zE + b1*rv + b2*anp + anm>>(uint(pz)%64)
	anr = anq + im
	awP = anq - anr&pA
	*(*uint32)(unsafe.Add(a, uint32(Ol))) = uint32(awP)
	ans = -67108864
	ant = am7 - am8&ans + ano>>(uint(pz)%64)
	anu = ant + im
	awQ = am9 - ana&pB + int64(uint64(anu)>>(uint(in)%64))
	*(*uint32)(unsafe.Add(a, uint32(Oh))) = uint32(awQ)
	awR = ant - anu&pA
	*(*uint32)(unsafe.Add(a, uint32(Od))) = uint32(awR)
	anv = eK*ik + rw*zH + kc*zF + b0*rv + b1*anp + anr>>(uint(in)%64)
	anw = anv + py
	awS = anv - anw&pB
	*(*uint32)(unsafe.Add(a, uint32(Oo))) = uint32(awS)
	anx = anf - ang&ans + anw>>(uint(pz)%64)*19
	anz = anx + im
	awT = anh - ani&pB + int64(uint64(anz)>>(uint(in)%64))
	*(*uint32)(unsafe.Add(a, uint32(Oi))) = uint32(awT)
	awU = anx - anz&pA
	*(*uint32)(unsafe.Add(a, uint32(pK))) = uint32(awU)
	Or = b + 96
	Os = b + 120
	Ot = b + 108
	Ou = *(*int32)(unsafe.Add(a, uint32(Ot)))
	cZ = 1
	eM = base.I64_extend_i32_s(Ou << (uint(cZ) % 32))
	zI = base.I64_extend_i32_s(Ou)
	Ov = b + 112
	Ow = *(*int32)(unsafe.Add(a, uint32(Ov)))
	eN = base.I64_extend_i32_s(Ow)
	Ox = b + 104
	Oy = *(*int32)(unsafe.Add(a, uint32(Ox)))
	ke = base.I64_extend_i32_s(Oy << (uint(cZ) % 32))
	Oz = b + 116
	vd = *(*int32)(unsafe.Add(a, uint32(Oz)))
	kf = base.I64_extend_i32_s(vd << (uint(cZ) % 32))
	OA = b + 100
	OB = *(*int32)(unsafe.Add(a, uint32(OA)))
	b3 = base.I64_extend_i32_s(OB << (uint(cZ) % 32))
	ve = *(*int32)(unsafe.Add(a, uint32(Os)))
	io = base.I64_extend_i32_s(ve)
	OC = *(*int32)(unsafe.Add(a, uint32(Or)))
	b4 = base.I64_extend_i32_s(OC << (uint(cZ) % 32))
	OD = b + 128
	OE = *(*int32)(unsafe.Add(a, uint32(OD)))
	OF = 19
	ip = base.I64_extend_i32_s(OE * OF)
	rx = base.I64_extend_i32_s(OE)
	OG = b + 132
	OH = *(*int32)(unsafe.Add(a, uint32(OG)))
	vf = 38
	b5 = base.I64_extend_i32_s(OH * vf)
	OI = b + 124
	vg = *(*int32)(unsafe.Add(a, uint32(OI)))
	zJ = base.I64_extend_i32_s(vg << (uint(cZ) % 32))
	ry = base.I64_extend_i32_s(vd)
	pC = base.I64_extend_i32_s(Oy)
	pD = base.I64_extend_i32_s(vg * vf)
	zK = base.I64_extend_i32_s(vg)
	anA = b3*eM + pC*pC + b4*eN + pD*zK + ip*base.I64_extend_i32_s(ve<<(uint(cZ)%32)) + b5*kf
	iq = 33554432
	anB = anA + iq
	ir = 26
	anC = b3*eN + ke*zI + ry*b4 + ip*zJ + b5*io + anB>>(uint(ir)%64)
	pE = 16777216
	anD = anC + pE
	pF = 25
	anE = eM*zI + eN*ke + kf*b3 + io*b4 + ip*rx + b5*zJ + anD>>(uint(pF)%64)
	anF = anE + iq
	pG = 4227858432
	awV = anE - anF&pG
	*(*uint32)(unsafe.Add(a, uint32(Os))) = uint32(awV)
	anG = base.I64_extend_i32_s(OB)
	zL = base.I64_extend_i32_s(ve * OF)
	zM = base.I64_extend_i32_s(Ow << (uint(cZ) % 32))
	anH = base.I64_extend_i32_s(OC)
	anI = base.I64_extend_i32_s(vd*vf)*ry + anH*anH + zL*zM + eM*pD + ip*ke + b3*b5
	anJ = anI + iq
	anK = kf*zL + b4*anG + eN*pD + ip*eM + b5*pC + anJ>>(uint(ir)%64)
	anL = anK + pE
	anM = b4*pC + b3*anG + zL*io + kf*pD + ip*zM + b5*eM + anL>>(uint(pF)%64)
	anN = anM + iq
	awW = anM - anN&pG
	*(*uint32)(unsafe.Add(a, uint32(Ox))) = uint32(awW)
	anO = ke*ry + eN*eM + b3*io + b4*zK + b5*rx + anF>>(uint(ir)%64)
	anP = anO + pE
	pH = 4261412864
	awX = anO - anP&pH
	*(*uint32)(unsafe.Add(a, uint32(OI))) = uint32(awX)
	anQ = b4*zI + b3*pC + io*pD + ip*kf + b5*eN + anN>>(uint(ir)%64)
	anR = anQ + pE
	awY = anQ - anR&pH
	*(*uint32)(unsafe.Add(a, uint32(Ot))) = uint32(awY)
	anS = base.I64_extend_i32_s(OH)
	anT = io*ke + eN*eN + eM*kf + b3*zJ + b4*rx + b5*anS + anP>>(uint(pF)%64)
	anU = anT + iq
	awZ = anT - anU&pG
	*(*uint32)(unsafe.Add(a, uint32(OD))) = uint32(awZ)
	anV = -67108864
	anW = anA - anB&anV + anR>>(uint(pF)%64)
	anX = anW + iq
	aw0 = anC - anD&pH + int64(uint64(anX)>>(uint(ir)%64))
	*(*uint32)(unsafe.Add(a, uint32(Oz))) = uint32(aw0)
	aw1 = anW - anX&pG
	*(*uint32)(unsafe.Add(a, uint32(Ov))) = uint32(aw1)
	anY = eM*io + ry*zM + ke*zK + b3*rx + b4*anS + anU>>(uint(ir)%64)
	anZ = anY + pE
	aw2 = anY - anZ&pH
	*(*uint32)(unsafe.Add(a, uint32(OG))) = uint32(aw2)
	an0 = anI - anJ&anV + anZ>>(uint(pF)%64)*19
	an1 = an0 + iq
	aw3 = anK - anL&pH + int64(uint64(an1)>>(uint(ir)%64))
	*(*uint32)(unsafe.Add(a, uint32(OA))) = uint32(aw3)
	aw4 = an0 - an1&pG
	*(*uint32)(unsafe.Add(a, uint32(Or))) = uint32(aw4)
	Fn27416(m, l0, b+96, l1)
	a = m.M
	m.G0 = b + 144
	return
}
