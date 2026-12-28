//go:build !arm64 && !amd64

package p106

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p105"
	"math"
	"unsafe"
)

func Fn459(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, ar, g, H, as, l, at, c, I, A, b, n, au, J, av, B int32
	var C, K, L, N, o, O, p, P, aw, ax, Q, ay, R, az, S, aA int32
	var aB, aC, T, q, h, D, aD, aE, U, aF, V, aG, W, X, aH, aI int32
	var r, s, aJ, Y, aK, Z, t, aL, aM, aa, aN, aO, aP, ab, aQ, d int32
	var aR, E, aS, aT, u, aU, ac, ad, aV, F, v, G, aW, w, aX, aY int32
	var aZ, a0, a1, i, a2, ae, a3, a4, a5, a6, af, a7, j, k, a8, ag int32
	var a9, ah, ba, ai, aj, bb, e, ak, bc, x, bd, be, al, bf, bg, bh int32
	var bi, am, bj, an, ao, bk, f, ap, bl, y, bm, bn, aq, bo, bp, bq int32
	var br int32
	_ = bg
	z = 0
	ar = m.G0
	g = ar - 16
	m.G0 = g
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(H-6) <= 4294967293 {
		goto n
	}
	c = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 8 {
		goto o
	}
	Q = I
p:
	if Q&255 == 6 {
		goto q
	}
	R = Fn9542(m, c, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if R != 0 {
		T = R
		goto g
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	if S == 0 {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(S)+4))
	Fn9525(m, 5, 1, aB+16, 0, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
b:
	m.G0 = g + 16
	return
n:
	Fn9524(m, 4, 5)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	l = 0
	Fn9525(m, 1, l, l, l, l)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		goto b
	}
a:
	return
c:
	D = l0 + 96
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aD == 6 {
		goto s
	}
	U = Fn9542(m, D, 4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if U != 0 {
		W = U
		goto h
	}
	V = 4
	Fn9525(m, 9, V, 0, V, D)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
g:
	q = 0
	h = T
	goto c
o:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	if b == 0 {
		q = A
		h = z
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if n == b {
		q = A
		h = z
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if au&1 != 0 {
		goto t
	}
	N = n
u:
	o = *(*int32)(unsafe.Add(a, uint32(N)+8))
	O = base.B2i32(o == b)
	if o == b {
		p = O
		goto e
	}
	if o != 0 {
		N = o
		goto u
	}
	p = O
e:
	P = p
v:
	if P != 0 {
		goto w
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	Q = ax
	goto p
t:
	J = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if J == 0 {
		goto x
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)+288))
	B = av
	C = J - 1
y:
	K = *(*int32)(unsafe.Add(a, uint32(B)))
	L = base.B2i32(K == b)
	if K == b {
		p = L
		goto e
	}
	if C != 0 {
		B = B + 4
		C = C - 1
		goto y
	}
	p = L
	goto e
x:
	P = 0
	goto v
w:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	q = aw
	h = z
	goto c
q:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	T = ay
	goto g
r:
	Fn9525(m, 9, 1, 0, 34, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
h:
	if H == 4 {
		goto z
	}
	X = l0 + 112
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aH == 7 {
		r = X
		goto i
	}
	Fn9525(m, 9, 5, 0, 6, X)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
s:
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	W = aE
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	s = Fn516(m, q, h, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if s == 0 {
		goto A
	}
	Z = 0
	t = Fn526(m, l0+80, Z, 9355702, Z, 3)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if t == 0 {
		goto B
	}
	aO = Fn16836(m, s, t)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto C
	}
	d = 0
	if r == d {
		F = d
		v = d
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	E = Fn11250(m, aR, 8823677, 13)
	a = m.M
	if E == 0 {
		u = d
		goto k
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if aS != 6 {
		u = d
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	u = aT + 16
k:
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	ac = Fn11250(m, aU, 8501414, 10)
	a = m.M
	if ac == 0 {
		F = u
		v = d
		goto j
	}
	ad = Fn523(m, ac)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if ad == 0 {
		goto d
	}
	F = u
	v = ad
j:
	G = Fn16165(m, W+16, F, t, s, v)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if G != 0 {
		goto D
	}
	am = Fn14949(m)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if am == 0 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	if an == 0 {
		goto E
	}
	f = an
F:
	ap = am
G:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+64))
	y = base.I32_rem_s(bl+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = y
	bm = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if bm == y {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(f+y<<2))) = ap
	aq = Fn14949(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if aq != 0 {
		ap = aq
		goto G
	}
l:
	Fn522(m, v)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
d:
	Fn15598(m, t)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	Fn17028(m, s)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
z:
	r = 0
	goto i
A:
	Y = 0
	Fn8924(m, Y, 2, 8897616, Y)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
B:
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	if aM != 0 {
		goto d
	}
	aa = 0
	Fn8924(m, aa, 2, 9188057, aa)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto d
C:
	ab = 0
	Fn8924(m, ab, 2, 8449517, ab)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto d
D:
	w = Fn14229(m, 23329356)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if w == 0 {
		goto f
	}
	aY = Fn16180(m, w, G)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto f
	}
	a0 = Fn14237(m, w, 115, 0, g+12)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 <= 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if a2 != 0 {
		goto J
	}
	Fn11797(m, i+8)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	j = *(*int32)(unsafe.Add(a, uint32(af)))
	k = Fn9485(m, j&-8+24)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	ag = k + 16
	if j != 0 {
		goto K
	}
L:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(j+ag))) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = k
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
m:
	bg = Fn14230(m, w)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn16154(m, G)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto l
f:
	ah = Fn14949(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if ah == 0 {
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	if ai == 0 {
		goto N
	}
	e = ai
O:
	ak = ah
P:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+64))
	x = base.I32_rem_s(bc+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = x
	bd = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if bd == x {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(e+x<<2))) = ak
	al = Fn14949(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if al != 0 {
		ak = al
		goto P
	}
	goto m
J:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn9639(m, i, a3, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto M
K:
	base.MemoryCopy(m, ag, a7, j)
	goto L
N:
	aj = Fn9514(m, 1, 72)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = aj
	e = aj
	goto O
Q:
	be = base.I32_rem_s(base.I32_extend8_s(x+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = be
	goto R
E:
	ao = Fn9514(m, 1, 72)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = ao
	f = ao
	goto F
H:
	bn = base.I32_rem_s(base.I32_extend8_s(y+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = bn
	goto I
}
func Fn496(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, ao, b, A, j, ap, r, aq, ar, B, C, as, s, t, at, au int32
	var av, D, E, aw, u, ax, k, F, G, ay, az, aA, aB, v, aC, aD int32
	var H, aE, aF, w, aG, aH, I, aI, aJ, J, K, L, aK, aL, aM, aN int32
	var aO, h, aP, N, aQ, O, i, aR, aS, P, aT, aU, l, aV, Q, R int32
	var aW, S, T, aX, d, U, aY, n, aZ, a0, V, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, W, X, bd, Y, Z, be, e, aa, bf int32
	var o, bg, bh, ab, bi, ac, p, bj, ad, bk, ae, af, bl, f, ag, bm int32
	var q, bn, bo, ah, bp, c, bq, br, bs, ai, aj, x, y, z, ak, al int32
	var am, an, bt int32
	g = 0
	ao = m.G0
	b = ao - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	A = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j-7) <= 4294967291 {
		goto j
	}
	r = l0 + 48
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aq == 6 {
		goto k
	}
	B = 1
	C = Fn9542(m, r, B)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if C == 0 {
		ai = r
		aj = B
		goto e
	}
	s = C
l:
	t = l0 - -64
	at = *(*int32)(unsafe.Add(a, uint32(s)+12))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if au == 6 {
		goto m
	}
	D = 2
	E = Fn9542(m, t, D)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if E == 0 {
		ai = t
		aj = D
		goto e
	}
	u = E
n:
	ax = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if j == 3 {
		goto c
	}
	k = l0 + 96
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if F != 6 {
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aB
f:
	if uint32(j) < 5 {
		goto c
	}
	v = l0 + 112
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aC == 4 {
		goto p
	}
	H = 5
	aE = Fn9548(m, v, b+20, H)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		J = v
		K = H
		goto q
	}
r:
	if j != 6 {
		goto c
	}
	w = l0 + 128
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if aG == 4 {
		goto s
	}
	I = 6
	aI = Fn9548(m, w, b+16, I)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto c
	}
	J = w
	K = I
q:
	x = J
	y = K
	z = 0
g:
	ak = x
	al = y
	am = z
	an = 9
t:
	Fn9525(m, an, al, 0, am, ak)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
d:
	m.G0 = b + 32
	return
j:
	Fn9524(m, 3, 6)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		ak = g
		al = g
		am = g
		an = A
		goto t
	}
a:
	return
e:
	x = ai
	y = aj
	z = 4
	goto g
k:
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	s = ar
	goto l
m:
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	u = av
	goto n
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if L != 0 {
		goto u
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aN = Fn540(m, aM)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	h = aN
v:
	if h != 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aP == 0 {
		goto h
	}
	N = 0
	Fn8924(m, N, 2, 8695923, N)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
o:
	G = 4
	if F == G {
		goto w
	}
	az = Fn9555(m, k, b+28, b+24, 4)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto f
	}
	x = k
	y = G
	z = 28
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ay
	goto f
p:
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD
	goto r
s:
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aH
	goto c
h:
	O = 0
	i = Fn526(m, l0+80, 1, O, O, 3)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if i == 0 {
		goto x
	}
	l = Fn15015(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if l == 0 {
		goto y
	}
	a2 = Fn15479(m, l, b+12, h, i)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a6 = Fn494(m, a4, i, a5)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == -1 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bb = Fn495(m, a8, i, a9, ba)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != -1 {
		goto z
	}
i:
	W = -1
	X = Fn14949(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if X == 0 {
		c = W
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	if Y == 0 {
		goto A
	}
	e = Y
B:
	aa = X
C:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+64))
	o = base.I32_rem_s(bf+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = o
	bg = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if bg == o {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(e+o<<2))) = aa
	ab = Fn14949(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if ab != 0 {
		aa = ab
		goto C
	}
	c = W
b:
	Fn15016(m, l)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn541(m, h)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn15598(m, i)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto d
u:
	aK = Fn539(m, L+16)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	h = aK
	goto v
x:
	aS = *(*int32)(unsafe.Add(a, _consts[2]))
	if aS == 0 {
		goto F
	}
G:
	Fn541(m, h)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
F:
	P = 0
	Fn8924(m, P, 2, 8410368, P)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto G
y:
	Q = -1
	R = Fn14949(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if R == 0 {
		c = Q
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	if S == 0 {
		goto H
	}
	d = S
I:
	U = R
J:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+64))
	n = base.I32_rem_s(aY+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = n
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if aZ == n {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(d+n<<2))) = U
	V = Fn14949(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if V != 0 {
		U = V
		goto J
	}
	c = Q
	goto b
H:
	T = Fn9514(m, 1, 72)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = T
	d = T
	goto I
K:
	a0 = base.I32_rem_s(base.I32_extend8_s(n+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = a0
	goto L
z:
	ac = 16
	p = Fn15485(m, l, u+ac, ax, s+ac, at)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if 0 <= p {
		c = p
		goto b
	}
	ad = Fn14949(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if ad == 0 {
		c = p
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	if ae == 0 {
		goto M
	}
	f = ae
N:
	ag = ad
O:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+64))
	q = base.I32_rem_s(bm+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = q
	bn = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if bn == q {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(f+q<<2))) = ag
	ah = Fn14949(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if ah != 0 {
		ag = ah
		goto O
	}
	c = p
	goto b
A:
	Z = Fn9514(m, 1, 72)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = Z
	e = Z
	goto B
D:
	bh = base.I32_rem_s(base.I32_extend8_s(o+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = bh
	goto E
M:
	af = Fn9514(m, 1, 72)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = af
	f = af
	goto N
P:
	bo = base.I32_rem_s(base.I32_extend8_s(q+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = bo
	goto Q
}
func Fn730(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, J, b, j, t, K, L, k, u, N, c, v, O, P, d, n int32
	var Q, R, w, S, T, U, V, x, W, X, Y, Z, y, aa, ab, ac int32
	var ad, ae, z, af, A, o, ag, ah, h, ai, aj, ak, al, am, an, ao int32
	var ap, aq, B, ar, as, at, i, au, av, aw, ax, p, e, ay, az, aA int32
	var C, aB, aC, aD, D, aE, aF, aG, aH, aI, aJ, E, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, q, aS, aT, aU, F, aV, aW, aX, aY, aZ, a0, a1 int32
	var r, f, a2, a3, a4, G, a5, a6, a7, a8, a9, ba, H, bb, I, g int32
	var s float64
	l = 0
	J = m.G0
	b = J - 144
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == l {
		g = l
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if t == 0 {
		g = l
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	L = *(*int32)(unsafe.Add(a, uint32(j)+16))
	k = L
	u = t
i:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if N == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	v = c + 16
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if O == 10 {
		goto j
	}
	d = v
k:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n == 1 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch x - 1 {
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
	default:
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	Fn692(m, aZ, 0, 8954868, b+16)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	g = -1
c:
	m.G0 = b + 144
	return g
r:
	g = 0
	goto c
b:
	I = u - 1
	if I != 0 {
		k = k + (K<<1&8 ^ 24)
		u = I
		goto i
	}
	goto r
j:
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	d = P + 8
	goto k
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	w = Fn20029(m, Q, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	Fn692(m, T, w, 8955040, b)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		goto b
	}
a:
	return 0
d:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	G = Fn20030(m, a2, a3, r+16, a4, -1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if G != 0 {
		goto s
	}
e:
	if f == 0 {
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a9&64 != 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	H = ba - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto b
	}
	Fn9438(m, f)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
q:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	F = Fn20029(m, aT, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aX
	Fn692(m, aW, F, 8955040, b+128)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
o:
	if n == 6 {
		goto t
	}
	q = Fn11641(m, d)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if q != 0 {
		r = q
		f = q
		goto d
	}
	g = -1
	goto c
p:
	switch n - 6 {
	case 0:
		goto u
	default:
	case 3:
		goto v
	}
	aw = Fn11646(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	p = aw
w:
	if p == 0 {
		goto x
	}
	e = p
f:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = Fn20024(m, ay, az, e+16, aA, -1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aC&64 != 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	D = aD - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto g
	}
	Fn9438(m, e)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
g:
	if C == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	Fn692(m, aF, C, 8955040, b+80)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
n:
	Fn11634(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	A = af - 1
	o = Fn20025(m, z, A)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if o != 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(z)+100))
	h = ah + A*40
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if ai&144 != 0 {
		goto y
	}
	ak = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(ak)
z:
	if base.F64_ne(s, s) != 0 {
		goto h
	}
	al = 8
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(al)
	*(*float64)(unsafe.Add(a, uint32(h))) = s
h:
	if o == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	Fn692(m, am, o, 8955040, b+48)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
m:
	Fn11632(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	y = Fn20027(m, X, Y, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	Fn692(m, ab, y, 8955040, b+32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
y:
	Fn19922(m, h)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto z
A:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	Fn692(m, aO, 0, 8889153, b+96)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	g = -1
	goto c
x:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	E = Fn20029(m, aI, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	Fn692(m, aL, E, 8955040, b - -64)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
u:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if au&64 != 0 {
		e = i
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = av + 1
	e = i
	goto f
v:
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	aq = *(*int32)(unsafe.Add(a, _consts[4]))
	B = Fn11504(m, d, 8701267, ap, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if B == 0 {
		goto A
	}
	as = Fn9252(m, B, -1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	p = as
	goto w
t:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	r = aR
	f = 0
	goto d
s:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a7
	Fn692(m, a6, G, 8955040, b+112)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn864(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, bH, b, af, ag, bI, h, ah, K, l, u, bJ, ai, bK, L, N int32
	var aj, ak, al, v, am, w, an, bL, bM, ao, ap, aq, bN, ar, bO, bP int32
	var bQ, bR, as, at, bS, au, av, bT, bU, bV, aw, c, bW, bX, i, ax int32
	var O, ay, az, bY, aA, bZ, b0, x, aB, P, b1, b2, aC, b3, b4, aD int32
	var b5, b6, b7, b8, b9, Q, ca, R, aE, cb, aF, aG, cc, cd, aH, aI int32
	var S, ce, cf, cg, aJ, ch, ci, cj, y, T, ck, cl, aK, cm, z, aL int32
	var cn, A, U, co, cp, aM, cq, B, aN, cr, cs, ct, j, cu, cv, n int32
	var cw, V, cx, aO, C, W, cy, aP, cz, cA, aQ, D, aR, cB, o, p int32
	var aS, cC, X, aT, aU, cD, aV, cE, aW, aX, aY, E, aZ, F, a0, a1 int32
	var a2, a3, a4, a5, d, e, a6, a7, a8, a9, ba, bb, bc, bd, cF, k int32
	var cG, cH, q, cI, Y, cJ, be, G, Z, cK, bf, cL, cM, bg, H, bh int32
	var cN, r, s, bi, cO, aa, bj, bk, cP, bl, cQ, bm, bn, bo, I, bp int32
	var J, bq, br, bs, bt, bu, bv, f, g, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, cR, cS, ab, ac, ad, ae, cT int32
	var bF, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, bG, c4, c5, c6, c7 int64
	var c8, c9, da, db, dc, dd int64
	_ = ch
	t = 0
	bH = m.G0
	b = bH - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(af-3) <= 4294967293 {
		goto p
	}
	h = l0 + 48
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ah == 8 {
		goto q
	}
	ao = ah
r:
	ap = ao & 255
	if ap != 6 {
		goto s
	}
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
t:
	i = 0
c:
	ax = 1
	if af == ax {
		x = ax
		goto d
	}
	O = l0 - -64
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ay != 4 {
		goto u
	}
	bY = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bY
	x = 0
d:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	if i != 0 {
		goto v
	}
	if P == 0 {
		goto w
	}
	aD = P + 16
	b5 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	b6 = Fn905(m, b+92, aD, aD+b5, 0, b+108, 1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 == 0 {
		goto x
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Q = b9
y:
	if 0 <= Q {
		R = Q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2147483647
	Fn9533(m, 1, 8958312, b+16)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
e:
	if i != 0 {
		goto f
	}
	Fn890(m, b+92)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
f:
	m.G0 = b + 112
	return
g:
	Fn9525(m, ae, ad, 0, ac, ab)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto f
p:
	ag = 1
	Fn9524(m, ag, 2)
	a = m.M
	bI = m.ExcPending
	if bI == 0 {
		ab = t
		ac = 0
		ad = t
		ae = ag
		goto g
	}
a:
	return
q:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	if l == 0 {
		i = K
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if u == l {
		i = K
		goto c
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if bJ&1 != 0 {
		goto z
	}
	al = u
A:
	v = *(*int32)(unsafe.Add(a, uint32(al)+8))
	am = base.B2i32(v == l)
	if v == l {
		w = am
		goto h
	}
	if v != 0 {
		al = v
		goto A
	}
	w = am
h:
	an = w
B:
	if an != 0 {
		goto C
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	ao = bM
	goto r
z:
	ai = *(*int32)(unsafe.Add(a, uint32(u)+272))
	if ai == 0 {
		goto D
	}
	bK = *(*int32)(unsafe.Add(a, uint32(u)+288))
	L = bK
	N = ai - 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	ak = base.B2i32(aj == l)
	if aj == l {
		w = ak
		goto h
	}
	if N != 0 {
		L = L + 4
		N = N - 1
		goto E
	}
	w = ak
	goto h
D:
	an = 0
	goto B
C:
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	i = bL
	goto c
s:
	if ap == 4 {
		goto F
	}
	ar = 1
	bO = Fn9555(m, h, b+104, b+100, ar)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		goto t
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[5]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if as == 10 {
		goto G
	}
	au = h
	av = as
H:
	switch av&255 - 2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto M
	case 5:
		goto N
	case 6:
		goto O
	case 7:
		goto P
	case 8, 9, 13, 15:
		goto Q
	case 10:
		goto R
	case 11:
		goto S
	case 12:
		goto T
	case 14:
		goto U
	case 16:
		goto V
	case 17:
		goto W
	default:
		aw = 8710061
	}
X:
	c = aw
b:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bR
	Fn9532(m, 1, 8681259, b+32)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ab = h
	ac = 0
	ad = 1
	ae = ar
	goto g
F:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bN
	i = aq
	goto c
V:
	aw = 8704188
	goto X
J:
	c = 8779819
	goto b
I:
	c = 8799752
	goto b
Q:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	c = 8493834
	goto b
U:
	c = 8894789
	goto b
T:
	c = 8890053
	goto b
N:
	c = 8414624
	goto b
S:
	c = 8837936
	goto b
R:
	c = 8838188
	goto b
P:
	c = 8868385
	goto b
M:
	c = 8757634
	goto b
L:
	c = 8493975
	goto b
K:
	c = 8459706
	goto b
O:
	bT = *(*int32)(unsafe.Add(a, uint32(au)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	c = bV + 16
	goto b
G:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(at)+16)))
	au = at + 8
	av = bS
	goto H
Y:
	aA = 2
	bZ = Fn9548(m, O, b+96, aA)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		ab = O
		ac = az
		ad = aA
		ae = 9
		goto g
	}
	x = 0
	goto d
u:
	az = 1
	if ay != az {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	x = 1
	goto d
Z:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	T = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if T == 0 {
		goto i
	}
	ck = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(y)))
	aK = ck + cl
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aK+T-1))))
	if cm != 0 {
		goto i
	}
	z = T - 1
aa:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = z
	aL = z - 1
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aL+aK))))
	if cn != 0 {
		goto i
	}
	if z != 0 {
		z = aL
		goto aa
	}
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	U = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if U == 0 {
		goto j
	}
	co = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(A)))
	aM = co + cp
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aM+U-1))))
	if cq != 0 {
		goto j
	}
	B = U - 1
ab:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = B
	aN = B - 1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aN+aM))))
	if cr != 0 {
		goto j
	}
	if B != 0 {
		B = aN
		goto ab
	}
j:
	if i == 0 {
		goto ac
	}
ad:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	cu = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(j)+16))
	n = Fn9485(m, (cu-int32(uint32(cv^-1)>>30)&1)<<4 - -64)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(n))) = bF
	V = n + 16
	Fn11593(m, V, j)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = aO
	C = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if C == aO {
		goto k
	}
	W = n + 48
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(j)+19)))
	if cy&2 == 0 {
		goto n
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)+176))
	if aP == 0 {
		goto n
	}
	cz = *(*int32)(unsafe.Add(a, _consts[6]))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+aP)))
	aQ = cA
ae:
	D = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = D + C<<4
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if cB != 1 {
		goto af
	}
	aY = C & 3
	if aY != 0 {
		goto ag
	}
	a4 = W
	a5 = D
ah:
	if uint32((C-1)&268435455) < 3 {
		goto k
	}
	d = a4
	e = a5
ai:
	cW = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = cX
	a6 = 24
	cY = *(*int64)(unsafe.Add(a, uint32(e+a6)))
	*(*int64)(unsafe.Add(a, uint32(d+a6))) = cY
	a7 = 16
	cZ = *(*int64)(unsafe.Add(a, uint32(e+a7)))
	*(*int64)(unsafe.Add(a, uint32(d+a7))) = cZ
	a8 = 40
	c0 = *(*int64)(unsafe.Add(a, uint32(e+a8)))
	*(*int64)(unsafe.Add(a, uint32(d+a8))) = c0
	a9 = 32
	c1 = *(*int64)(unsafe.Add(a, uint32(e+a9)))
	*(*int64)(unsafe.Add(a, uint32(d+a9))) = c1
	ba = 48
	c2 = *(*int64)(unsafe.Add(a, uint32(e+ba)))
	*(*int64)(unsafe.Add(a, uint32(d+ba))) = c2
	bb = 56
	c3 = *(*int64)(unsafe.Add(a, uint32(e+bb)))
	*(*int64)(unsafe.Add(a, uint32(d+bb))) = c3
	bc = -64
	bd = e - bc
	if bd != aR {
		d = d - bc
		e = bd
		goto ai
	}
k:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ct
	cF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	cG = *(*int32)(unsafe.Add(a, uint32(k)+24))
	cH = *(*int32)(unsafe.Add(a, uint32(k)+16))
	q = Fn9485(m, (cG-int32(uint32(cH^-1)>>30)&1)<<4 - -64)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bG
	*(*int64)(unsafe.Add(a, uint32(q))) = bG
	Y = q + 16
	Fn11593(m, Y, k)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	be = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = be
	G = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if G == be {
		goto l
	}
	Z = q + 48
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(k)+19)))
	if cK&2 == 0 {
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k)+176))
	if bf == 0 {
		goto o
	}
	cL = *(*int32)(unsafe.Add(a, _consts[6]))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+bf)))
	bg = cM
aj:
	H = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = H + G<<4
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if cN != 1 {
		goto ak
	}
	bo = G & 3
	if bo != 0 {
		goto al
	}
	bu = Z
	bv = H
am:
	if uint32((G-1)&268435455) < 3 {
		goto l
	}
	f = bu
	g = bv
an:
	c6 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f))) = c7
	bw = 24
	c8 = *(*int64)(unsafe.Add(a, uint32(g+bw)))
	*(*int64)(unsafe.Add(a, uint32(f+bw))) = c8
	bx = 16
	c9 = *(*int64)(unsafe.Add(a, uint32(g+bx)))
	*(*int64)(unsafe.Add(a, uint32(f+bx))) = c9
	by = 40
	da = *(*int64)(unsafe.Add(a, uint32(g+by)))
	*(*int64)(unsafe.Add(a, uint32(f+by))) = da
	bz = 32
	db = *(*int64)(unsafe.Add(a, uint32(g+bz)))
	*(*int64)(unsafe.Add(a, uint32(f+bz))) = db
	bA = 48
	dc = *(*int64)(unsafe.Add(a, uint32(g+bA)))
	*(*int64)(unsafe.Add(a, uint32(f+bA))) = dc
	bB = 56
	dd = *(*int64)(unsafe.Add(a, uint32(g+bB)))
	*(*int64)(unsafe.Add(a, uint32(f+bB))) = dd
	bC = -64
	bD = g - bC
	if bD != bh {
		f = f - bC
		g = bD
		goto an
	}
l:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cF
	bE = 776
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	cR = Fn11258(m, b - -64, b+48)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = cR
	goto f
m:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aE < 0 {
		goto ao
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(aG-8)))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if x != 0 {
		goto ap
	}
	S = aE
aq:
	ce = Fn882(m, cc, cd, b+88, b+84, S)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce != 0 {
		goto Z
	}
	cg = *(*int32)(unsafe.Add(a, _consts[7]))
	aJ = 0
	ch = Fn10001(m, cg, aJ, 8632827, aJ)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto e
v:
	b2 = *(*int32)(unsafe.Add(a, uint32(i-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b2
	aC = *(*int32)(unsafe.Add(a, uint32(i-12)))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	Q = aC
	goto y
w:
	b3 = Fn887(m, b1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b3
	R = 0
	goto m
x:
	Fn9533(m, 1, 8922241, 0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto e
ao:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9533(m, 2, 8958312, b)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto e
ap:
	aH = *(*int32)(unsafe.Add(a, uint32(aG-12)))
	if uint32(R) < uint32(aH) {
		goto ar
	}
	aI = R
as:
	S = aI
	goto aq
ar:
	aI = aH
	goto as
ac:
	Fn890(m, b+92)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto ad
n:
	aQ = j + 32
	goto ae
af:
	o = W
	p = D
at:
	aS = 4
	cC = *(*int32)(unsafe.Add(a, uint32(p+aS)))
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	aT = 8
	aU = *(*int32)(unsafe.Add(a, uint32(p+aT)))
	*(*int32)(unsafe.Add(a, uint32(o+aT))) = aU
	*(*int32)(unsafe.Add(a, uint32(o+aS))) = cC
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if aU&65280 != 0 {
		goto au
	}
av:
	aV = 12
	cE = *(*int32)(unsafe.Add(a, uint32(p+aV)))
	*(*int32)(unsafe.Add(a, uint32(o+aV))) = cE
	aW = 16
	aX = p + aW
	if aX != aR {
		o = o + aW
		p = aX
		goto at
	}
	goto k
au:
	cD = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = cD + 1
	goto av
ag:
	E = W
	aZ = aY
	F = D
aw:
	cU = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(E))) = cV
	a0 = 16
	a1 = E + a0
	a2 = F + a0
	a3 = aZ - 1
	if a3 != 0 {
		E = a1
		aZ = a3
		F = a2
		goto aw
	}
	a4 = a1
	a5 = a2
	goto ah
o:
	bg = k + 32
	goto aj
ak:
	r = Z
	s = H
ax:
	bi = 4
	cO = *(*int32)(unsafe.Add(a, uint32(s+bi)))
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	bj = 8
	bk = *(*int32)(unsafe.Add(a, uint32(s+bj)))
	*(*int32)(unsafe.Add(a, uint32(r+bj))) = bk
	*(*int32)(unsafe.Add(a, uint32(r+bi))) = cO
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if bk&65280 != 0 {
		goto ay
	}
az:
	bl = 12
	cQ = *(*int32)(unsafe.Add(a, uint32(s+bl)))
	*(*int32)(unsafe.Add(a, uint32(r+bl))) = cQ
	bm = 16
	bn = s + bm
	if bn != bh {
		r = r + bm
		s = bn
		goto ax
	}
	goto l
ay:
	cP = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = cP + 1
	goto az
al:
	I = Z
	bp = bo
	J = H
aA:
	c4 = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(I))) = c5
	bq = 16
	br = I + bq
	bs = J + bq
	bt = bp - 1
	if bt != 0 {
		I = br
		bp = bt
		J = bs
		goto aA
	}
	bu = br
	bv = bs
	goto am
}
func Fn1964(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, b, am, G, an, r, ao, s, g, ap, aq, t, ar, H, as, A int32
	var B, I, J, K, u, L, v, N, at, C, au, av, aw, j, ax, ay int32
	var az, O, aA, w, aB, aC, aD, k, D, aE, aF, P, Q, aG, R, S int32
	var aH, aI, aJ, T, c, aK, aL, aM, x, aN, aO, aP, l, E, aQ, aR int32
	var U, V, aS, W, X, aT, aU, aV, Y, d, aW, aX, aY, y, aZ, a0 int32
	var a1, n, o, a2, a3, Z, aa, a4, ab, ac, a5, a6, a7, ad, e, a8 int32
	var a9, ba, z, bb, bc, bd, p, q, be, bf, ae, af, bg, ag, ah, bh int32
	var bi, bj, ai, f, bk, bl, bm, bn, bo, bp, i, aj, ak, bq, br, bs int32
	var bt, bu, h, bv, F, bw, bx, by, bz, bA, bB, bC, bD int32
	_ = bB
	al = m.G0
	b = al - 80
	m.G0 = b
	am = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if am != 2 {
		goto k
	}
	s = l0 + 48
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ap == 8 {
		goto l
	}
	C = g
m:
	if C == 0 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Fn9525(m, 3, 1, av+16, 0, s)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
k:
	G = 2
	Fn9524(m, G, G)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	r = 0
	Fn9525(m, 1, r, r, r, r)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		goto b
	}
a:
	return
g:
	j = l0 - -64
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ax != 7 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	O = *(*int32)(unsafe.Add(a, uint32(az-8)))
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	w = Fn11250(m, aA, 8422345, 1)
	a = m.M
	if w != 0 {
		goto p
	}
	Fn9533(m, 2, 8410698, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
l:
	if g == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if t == g {
		goto g
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if ar&1 != 0 {
		goto q
	}
	K = t
r:
	u = *(*int32)(unsafe.Add(a, uint32(K)+8))
	L = base.B2i32(u == g)
	if u == g {
		v = L
		goto h
	}
	if u != 0 {
		K = u
		goto r
	}
	v = L
h:
	N = v
s:
	if N != 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, _consts[8]))
	C = at
	goto m
q:
	H = *(*int32)(unsafe.Add(a, uint32(t)+272))
	if H == 0 {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)+288))
	A = as
	B = H - 1
u:
	I = *(*int32)(unsafe.Add(a, uint32(A)))
	J = base.B2i32(I == g)
	if I == g {
		v = J
		goto h
	}
	if B != 0 {
		A = A + 4
		B = B - 1
		goto u
	}
	v = J
	goto h
t:
	N = 0
	goto s
n:
	Fn9525(m, 9, 1, 0, 18, s)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
o:
	Fn9525(m, 9, 2, 0, 6, j)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	x = Fn11250(m, aM, 8415594, 1)
	a = m.M
	if x != 0 {
		goto w
	}
	Fn9533(m, 2, 8410678, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
p:
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(aB)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if aC == 10 {
		goto x
	}
	k = w
y:
	D = Fn11630(m, k, b+79)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+79)))
	if aF != 1 {
		goto v
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if P == 10 {
		goto z
	}
	R = k
	S = P
A:
	switch S&255 - 2 {
	case 0, 1, 16:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto E
	case 5:
		goto F
	case 6:
		goto G
	case 7:
		goto H
	case 8, 9, 13, 15:
		goto I
	case 10:
		goto J
	case 11:
		goto K
	case 12:
		goto L
	case 14:
		goto M
	case 17:
		goto N
	default:
		T = 8710061
	}
O:
	c = T
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = 8422345
	Fn9532(m, 2, 8678087, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
x:
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	k = aD + 8
	goto y
B:
	T = 8704188
	goto O
I:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	c = 8493834
	goto c
M:
	c = 8894789
	goto c
L:
	c = 8890053
	goto c
F:
	c = 8414624
	goto c
K:
	c = 8837936
	goto c
J:
	c = 8838188
	goto c
H:
	c = 8868385
	goto c
E:
	c = 8757634
	goto c
D:
	c = 8493975
	goto c
C:
	c = 8459706
	goto c
G:
	aH = *(*int32)(unsafe.Add(a, uint32(R)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	c = aJ + 16
	goto c
z:
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	R = Q + 8
	S = aG
	goto A
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	y = Fn11250(m, aY, 8737465, 5)
	a = m.M
	if y != 0 {
		goto Q
	}
	Fn9533(m, 2, 8410768, 0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
w:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(aN)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if aO == 10 {
		goto R
	}
	l = x
S:
	E = Fn11630(m, l, b+79)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+79)))
	if aR != 1 {
		goto P
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if U == 10 {
		goto T
	}
	W = l
	X = U
U:
	switch X&255 - 2 {
	case 0, 1, 16:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	case 4:
		goto Y
	case 5:
		goto Z
	case 6:
		goto aa
	case 7:
		goto ab
	case 8, 9, 13, 15:
		goto ac
	case 10:
		goto ad
	case 11:
		goto ae
	case 12:
		goto af
	case 14:
		goto ag
	case 17:
		goto ah
	default:
		Y = 8710061
	}
ai:
	d = Y
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8415594
	Fn9532(m, 2, 8678087, b+16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
R:
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	l = aP + 8
	goto S
V:
	Y = 8704188
	goto ai
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	d = 8493834
	goto d
ag:
	d = 8894789
	goto d
af:
	d = 8890053
	goto d
Z:
	d = 8414624
	goto d
ae:
	d = 8837936
	goto d
ad:
	d = 8838188
	goto d
ab:
	d = 8868385
	goto d
Y:
	d = 8757634
	goto d
X:
	d = 8493975
	goto d
W:
	d = 8459706
	goto d
aa:
	aT = *(*int32)(unsafe.Add(a, uint32(W)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	d = aV + 16
	goto d
T:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	W = V + 8
	X = aS
	goto U
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	z = Fn11250(m, ba, 8478678, 6)
	a = m.M
	if z != 0 {
		goto ak
	}
	Fn9533(m, 2, 8410719, 0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
Q:
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(aZ)
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if a0 == 10 {
		goto al
	}
	n = y
am:
	o = Fn11630(m, n, b+79)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+79)))
	if a3 != 1 {
		goto aj
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if Z == 10 {
		goto an
	}
	ab = n
	ac = Z
ao:
	switch ac&255 - 2 {
	case 0, 1, 16:
		goto ap
	case 2:
		goto aq
	case 3:
		goto ar
	case 4:
		goto as
	case 5:
		goto at
	case 6:
		goto au
	case 7:
		goto av
	case 8, 9, 13, 15:
		goto aw
	case 10:
		goto ax
	case 11:
		goto ay
	case 12:
		goto az
	case 14:
		goto aA
	case 17:
		goto aB
	default:
		ad = 8710061
	}
aC:
	e = ad
e:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8737465
	Fn9532(m, 2, 8678087, b+32)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
al:
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	n = a1 + 8
	goto am
ap:
	ad = 8704188
	goto aC
aw:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	e = 8493834
	goto e
aA:
	e = 8894789
	goto e
az:
	e = 8890053
	goto e
at:
	e = 8414624
	goto e
ay:
	e = 8837936
	goto e
ax:
	e = 8838188
	goto e
av:
	e = 8868385
	goto e
as:
	e = 8757634
	goto e
ar:
	e = 8493975
	goto e
aq:
	e = 8459706
	goto e
au:
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	e = a7 + 16
	goto e
an:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	ab = aa + 8
	ac = a4
	goto ao
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	if 0 < o {
		goto aE
	}
	if o == 0 {
		goto i
	}
	if -2147483648-o <= D {
		goto i
	}
	Fn9533(m, 2, 8496934, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
ak:
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(bb)
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if bc == 10 {
		goto aF
	}
	p = z
aG:
	q = Fn11630(m, p, b+79)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+79)))
	if bf != 1 {
		goto aD
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if ae == 10 {
		goto aH
	}
	ag = p
	ah = ae
aI:
	switch ah&255 - 2 {
	case 0, 1, 16:
		goto aJ
	case 2:
		goto aK
	case 3:
		goto aL
	case 4:
		goto aM
	case 5:
		goto aN
	case 6:
		goto aO
	case 7:
		goto aP
	case 8, 9, 13, 15:
		goto aQ
	case 10:
		goto aR
	case 11:
		goto aS
	case 12:
		goto aT
	case 14:
		goto aU
	case 17:
		goto aV
	default:
		ai = 8710061
	}
aW:
	f = ai
f:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8478678
	Fn9532(m, 2, 8678087, b+48)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
aF:
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	p = bd + 8
	goto aG
aJ:
	ai = 8704188
	goto aW
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	f = 8493834
	goto f
aU:
	f = 8894789
	goto f
aT:
	f = 8890053
	goto f
aN:
	f = 8414624
	goto f
aS:
	f = 8837936
	goto f
aR:
	f = 8838188
	goto f
aP:
	f = 8868385
	goto f
aM:
	f = 8757634
	goto f
aL:
	f = 8493975
	goto f
aK:
	f = 8459706
	goto f
aO:
	bh = *(*int32)(unsafe.Add(a, uint32(ag)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	f = bj + 16
	goto f
aH:
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(af)+16)))
	ag = af + 8
	ah = bg
	goto aI
i:
	if 0 < q {
		goto aX
	}
	if q == 0 {
		goto j
	}
	if -2147483648-q <= E {
		goto j
	}
	Fn9533(m, 2, 8496862, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
aE:
	if D <= o^2147483647 {
		goto i
	}
	Fn9533(m, 2, 8496899, 0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
j:
	i = b + 60
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[9])))
	if bq != 0 {
		goto aY
	}
	bt = Fn2106(m, ak, aj)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	h = bt
aZ:
	if h != 0 {
		goto a0
	}
a1:
	if h == 0 {
		goto a2
	}
	bA = *(*int32)(unsafe.Add(a, _consts[8]))
	bB = Fn9569(m, l1, bA)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(bD-8))) = h
	goto b
aX:
	if E <= q^2147483647 {
		goto j
	}
	Fn9533(m, 2, 8496826, 0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
aY:
	br = Fn2107(m, ak, aj)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	h = br
	goto aZ
a0:
	bv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10]))) = F
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	by = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn2133(m, h, O, F, F, bw, bx, by, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10]))) = bv
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2838(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, az, u, aA, R, aB, E, aC, aD, S, T, aE, F, G, aF, aG int32
	var U, V, aH, H, v, aI, i, W, aJ, z, A, X, Y, Z, aa, aK int32
	var d, f, aL, n, aM, ab, r, aN, aO, aP, aQ, aR, j, aS, aT, ac int32
	var aU, aV, ad, aW, ae, af, aX, h, aY, o, aZ, ag, s, a0, a1, a2 int32
	var a3, a4, k, B, a5, a6, a7, w, a8, a9, C, ba, bb, ah, bc, ai int32
	var bd, aj, I, be, J, ak, bf, al, bg, bh, am, bi, b, bj, c, bk int32
	var p, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, q int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, an, D int32
	var K, L, N, ao, t, bN, bO, bP, bQ, O, bR, bS, bT, bU, x, ap int32
	var aq, e, bV, bW, bX, bY, bZ, b0, b1, b2, ar, l, b3, y, b4, b5 int32
	var b6, as, at, au, av, aw, ax, ay, b7 int32
	var b8, b9, P, Q int64
	_, _, _, _ = bN, bP, bR, bT
	g = 0
	az = m.G0
	u = az - 16
	m.G0 = u
	Fn2371(m, g)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R&-2 != 2 {
		goto p
	}
	E = l0 + 48
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aC == 6 {
		goto q
	}
	S = 1
	T = Fn9542(m, E, S)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if T == 0 {
		at = S
		au = E
		goto i
	}
	F = T
r:
	G = l0 - -64
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aF == 6 {
		goto s
	}
	U = 2
	V = Fn9542(m, G, U)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if V == 0 {
		at = U
		au = G
		goto i
	}
	H = V
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn2371(m, v-16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(v-8)))
	if i == 0 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if 0 <= z {
		goto v
	}
w:
	X = 15
	*(*int32)(unsafe.Add(a, uint32(v-12))) = X
	aq = X
x:
	*(*int32)(unsafe.Add(a, _consts[11])) = aq
	e = *(*int32)(unsafe.Add(a, uint32(v-12)))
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
	ar = 9005711
G:
	l = ar
b:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	Fn8924(m, 0, 2, 8579862, u)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
g:
	m.G0 = u + 16
	return
a:
	return
j:
	Fn9525(m, ay, aw, 0, av, ax)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto g
p:
	Fn9524(m, 2, 3)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	av = g
	aw = g
	ax = g
	ay = 1
	goto j
i:
	av = 4
	aw = at
	ax = au
	ay = 9
	goto j
q:
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	F = aD
	goto r
s:
	aG = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aG
	goto t
u:
	W = 0
	Fn11869(m, W, 8604678, W)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto g
H:
	if R == 2 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if b4 != 0 {
		goto I
	}
	Fn11797(m, y+8)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = x
k:
	if x != 0 {
		goto J
	}
	as = 2
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = as
	goto g
L:
	Y = 16
	Z = F + Y
	aa = H + Y
	aK = m.G0
	d = aK - 160
	m.G0 = d
	f = v - 12
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if aL <= 0 {
		goto M
	}
h:
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < aS {
		x = g
		goto l
	}
	if base.B2i32(-2 < A)&base.B2i32(-1 <= z) == 0 {
		goto N
	}
	if z < 0 {
		goto O
	}
	ac = z
P:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = Z
	b8 = *(*int64)(unsafe.Add(a, uint32(d)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = b8
	Fn26649(m, d+96, d+8)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if A < 0 {
		goto Q
	}
	ad = A
R:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aa
	b9 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = b9
	Fn26649(m, d+24, d)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ae = d + 96
	af = d + 24
	aX = m.G0
	h = aX - 192
	m.G0 = h
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if aY <= 0 {
		goto S
	}
T:
	B = 0
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < a5 {
		O = g
		goto n
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if a6&7 == 0 {
		goto U
	}
	a7 = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+132)) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(h)+128)) = 24307284
	w = Fn25029(m, i, ae, h+128, f)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+68)) = uint16(a9)
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = 24307284
	C = Fn25029(m, i, af, h - -64, f)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < bb {
		t = g
		goto f
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(h)+132)))
	if ah&1 != 0 {
		goto V
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(h)+68)))
	if ai&1 != 0 {
		t = g
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aj = base.I32_extend16_s(ah)
	if aj < 0 {
		goto W
	}
	I = aj >> 5
X:
	be = *(*int32)(unsafe.Add(a, uint32(C)+8))
	J = base.I32_extend16_s(ai)
	if J < 0 {
		goto Y
	}
	ak = J >> 5
Z:
	if I != ak {
		t = g
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if J&2 != 0 {
		goto aa
	}
	al = bf
ab:
	bg = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	if bh&2 != 0 {
		goto ac
	}
	am = bg
ad:
	bi = Fn27942(m, am, al, I<<1)
	a = m.M
	if base.B2i32(bi == 0) == 0 {
		t = g
		goto f
	}
ae:
	b = h + 36
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Fn25039(m, ae, b, f)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	c = h + 8
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(c))) = Q
	Fn25039(m, af, c, f)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	p = 1
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	if bl&bm != 0 {
		q = p
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bn&bo != 0 {
		q = p
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bp&bq != 0 {
		q = p
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if br&bs != 0 {
		q = p
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bt&bu != 0 {
		q = p
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bv&bw != 0 {
		q = p
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	by = *(*int32)(unsafe.Add(a, uint32(b)+24))
	q = base.B2i32(bx&by != 0)
e:
	if q != 0 {
		D = p
		goto o
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(b)))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bz|(bA|(bB|(bC|(bD|(bE|bF))))) == 0 {
		D = 2
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bG|(bH|(bI|(bJ|(bK|(bL|bM))))) == 0 {
		goto af
	}
	an = 6
ag:
	D = an
o:
	K = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if K&1 != 0 {
		goto ah
	}
	L = D & 6
ai:
	if K&2 != 0 {
		goto aj
	}
	N = L & 5
ak:
	if K&4 != 0 {
		goto al
	}
	ao = N & 3
am:
	t = ao
f:
	bN = Fn26647(m, C)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = Fn26647(m, w)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	O = t
n:
	m.G0 = h + 192
	bR = Fn26647(m, d+24)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = Fn26647(m, d+96)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	x = O
l:
	m.G0 = d + 160
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if ap <= 0 {
		goto H
	}
	aq = ap
	goto x
v:
	A = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if 0 <= A {
		goto L
	}
	goto w
M:
	if i == 0 {
		goto an
	}
	n = 3
	aM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aM != 944111087 {
		j = n
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ab == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(ab)))
	if r == 0 {
		j = n
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	if aN != 944111087 {
		j = n
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if aO != 2 {
		j = n
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	if aP != 0 {
		j = n
		goto c
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+6)))
	if aQ != 0 {
		j = n
		goto c
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(r)+7)))
	if aR == 0 {
		goto h
	}
	j = n
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	goto h
an:
	j = 1
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	x = g
	goto l
O:
	aT = Fn27955(m, Z)
	a = m.M
	ac = aT
	goto P
Q:
	aV = Fn27955(m, aa)
	a = m.M
	ad = aV
	goto R
S:
	if i == 0 {
		goto ao
	}
	o = 3
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aZ != 944111087 {
		k = o
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ag == 0 {
		B = i
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(ag)))
	if s == 0 {
		k = o
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a0 != 944111087 {
		k = o
		goto d
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if a1 != 2 {
		k = o
		goto d
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	if a2 != 0 {
		k = o
		goto d
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+6)))
	if a3 != 0 {
		k = o
		goto d
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+7)))
	if a4 == 0 {
		B = i
		goto m
	}
	k = o
d:
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	goto T
ao:
	k = 1
	goto d
U:
	*(*int32)(unsafe.Add(a, uint32(f))) = 27
	O = g
	goto n
V:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(h)+68)))
	if bc&1 != 0 {
		goto ae
	}
	t = g
	goto f
W:
	I = bd
	goto X
Y:
	ak = be
	goto Z
aa:
	al = C + 6
	goto ab
ac:
	am = w + 6
	goto ad
af:
	an = 2
	goto ag
ah:
	L = D
	goto ai
aj:
	N = L
	goto ak
al:
	ao = N
	goto am
y:
	bV = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[12])))
	l = bV
	goto b
z:
	bW = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[13])))
	l = bW
	goto b
A:
	bX = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[14])))
	l = bX
	goto b
B:
	bY = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[15])))
	l = bY
	goto b
C:
	bZ = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[16])))
	l = bZ
	goto b
D:
	b0 = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[17])))
	l = b0
	goto b
E:
	b1 = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[18])))
	l = b1
	goto b
F:
	b2 = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[19])))
	ar = b2
	goto G
I:
	Fn9634(m, y, x)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto k
J:
	as = 3
	goto K
}
func Fn2839(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, av, q, aw, L, ax, N, ay, O, y, az, aA, P, Q, aB, R int32
	var S, T, U, aC, V, z, aD, n, W, aE, e, aF, k, aG, X, o int32
	var aH, aI, aJ, aK, aL, i, d, s, aM, b, f, aN, aO, Y, t, A int32
	var Z, aa, ab, aP, B, h, C, ac, aQ, u, ad, D, l, aR, ae, af int32
	var aS, E, v, aT, w, aU, aV, ag, r, aW, p, ah, aX, ai, g, aY int32
	var F, aj, aZ, a0, a1, a2, ak, a3, a4, a5, al, am, G, a6, a7, a8 int32
	var a9, an, ba, ao, bb, bc, bd, be, ap, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, H, br, aq, bs, ar, bt, bu, bv, bw, as, bx int32
	var by, bz, bA, bB, bC, bD, bE, at, c, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, au, j, bN int32
	var I, J, K int64
	_, _, _, _, _, _, _, _ = a0, a3, bd, bk, bn, bv, bB, bD
	x = 0
	av = m.G0
	q = av - 16
	m.G0 = q
	Fn2371(m, x)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	L = 1
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ax != L {
		goto m
	}
	y = l0 + 48
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if az == 6 {
		goto n
	}
	P = 1
	Q = Fn9542(m, y, P)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if Q != 0 {
		V = Q
		goto f
	}
	R = y
	S = 9
	T = P
	U = 4
o:
	Fn9525(m, S, T, 0, U, R)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
d:
	m.G0 = q + 16
	return
a:
	return
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn2371(m, z-16)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(z-8)))
	if n == 0 {
		goto p
	}
	e = z - 12
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if aF <= 0 {
		goto q
	}
r:
	d = 0
g:
	if d != 0 {
		goto s
	}
t:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if at <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = at
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(c) <= 31 {
		goto u
	}
	if uint32(c+128) <= 8 {
		goto v
	}
	if uint32(c-65536) <= 34 {
		goto w
	}
	if uint32(c-65792) <= 32 {
		goto x
	}
	if uint32(c-66048) <= 13 {
		goto y
	}
	if uint32(c-66304) <= 21 {
		goto z
	}
	if uint32(c-66560) <= 8 {
		goto A
	}
	if c&-2 == 66816 {
		goto B
	}
	au = 9005711
C:
	j = au
b:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	Fn8924(m, 0, 2, 8579862, q)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto d
m:
	N = 1
	Fn9524(m, N, N)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	O = 0
	R = O
	S = L
	T = x
	U = O
	goto o
n:
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	V = aA
	goto f
p:
	W = 0
	Fn11869(m, W, 8604678, W)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto d
q:
	if n == 0 {
		goto D
	}
	k = 3
	aG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aG != 944111087 {
		i = k
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if X == 0 {
		d = n
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(X)))
	if o == 0 {
		i = k
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if aH != 944111087 {
		i = k
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aI != 2 {
		i = k
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	if aJ != 0 {
		i = k
		goto c
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	if aK != 0 {
		i = k
		goto c
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(o)+7)))
	if aL == 0 {
		d = n
		goto g
	}
	i = k
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	goto r
D:
	i = 1
	goto c
s:
	s = V + 16
	aM = m.G0
	b = aM - 304
	m.G0 = b
	f = b + 152
	I = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = I
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(aN)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = I
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 204
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 24307056
	*(*int32)(unsafe.Add(a, uint32(f))) = 24307000
	aO = Fn27955(m, s)
	a = m.M
	Y = aO + s
	t = s
	A = x
E:
	Z = 0
	aa = 44
	ab = Fn27947(m, t, aa)
	a = m.M
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aP == aa {
		goto F
	}
	B = Z
G:
	h = t
	C = Z - t
H:
	ac = 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aQ == 32 {
		h = h + ac
		C = C - ac
		goto H
	}
	if B != 0 {
		goto I
	}
	u = Y
J:
	ad = u - 1
	if uint32(ad) <= uint32(h) {
		goto h
	}
	D = ad
	l = C + u
K:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aR == 32 {
		goto L
	}
	if l < 0 {
		goto M
	}
	w = Fn25405(m, l+1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if w == 0 {
		r = 0
		goto e
	}
	if l != 0 {
		goto N
	}
O:
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(w+l))) = uint8(aV)
	ag = w
P:
	r = ag
e:
	aW = m.G0
	p = aW - 288
	m.G0 = p
	ah = Fn26844(m, r, p+160, 30, e)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < ai {
		goto i
	}
	if ai == -127 {
		goto Q
	}
	g = p + 8
	J = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = J
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(aY)
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p + 60
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 24307056
	*(*int32)(unsafe.Add(a, uint32(g))) = 24307000
	if 0 < ah {
		goto R
	}
S:
	a3 = Fn26540(m, g)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
i:
	m.G0 = p + 288
	Fn25407(m, r)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < al {
		goto j
	}
	am = 1
	if al <= 0 {
		goto T
	}
	G = h
U:
	if uint32(G) < uint32(Y) {
		t = G
		A = A + am
		goto E
	}
j:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(bj)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24307056
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307000
	bk = Fn26614(m, b, 4106, 0, e)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn26560(m, f, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = Fn26614(m, b, 4106, 1, e)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn26560(m, f, b)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < bq {
		goto k
	}
	H = Fn26544(m, f)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aq = Fn25416(m, s)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if aq != 0 {
		goto V
	}
	ar = 0
W:
	if ar == 0 {
		goto X
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Fn25407(m, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aq
	bv = Fn26581(m, H)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if as != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	bA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bA | 64
k:
	bB = Fn26540(m, b)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
l:
	bD = Fn26540(m, f)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	m.G0 = b + 304
	goto t
aa:
	if A != 0 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Fn25407(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn25416(m, 9355702)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a8
	an = Fn25405(m, 152)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if an != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	goto l
F:
	B = ab
	goto G
h:
	goto aa
I:
	u = B
	goto J
L:
	ae = 1
	af = D - ae
	if uint32(h) < uint32(af) {
		D = af
		l = l - ae
		goto K
	}
	goto h
M:
	aS = Fn27955(m, h)
	a = m.M
	E = aS + 1
	v = Fn25405(m, E)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if v == 0 {
		r = 0
		goto e
	}
	if E == 0 {
		ag = v
		goto P
	}
	base.MemoryCopy(m, v, h, E)
	r = v
	goto e
N:
	base.MemoryCopy(m, w, h, l)
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto i
R:
	F = p + 160
	aj = ah
ad:
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	a0 = Fn26614(m, g, 4106, aZ, e)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn26560(m, f, g)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ak = aj - 1
	if ak != 0 {
		F = F + 4
		aj = ak
		goto ad
	}
	goto S
T:
	G = u + am
	goto U
ae:
	bd = Fn26581(m, ao)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ap != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ao
	bi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bi & -65
	goto l
ab:
	ao = Fn26529(m, an, 0, 1114111)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bc != 0 {
		goto ae
	}
	goto ac
af:
	bf = Fn26540(m, ap)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn24872(m, bf)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto ag
V:
	ar = H
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	goto k
Y:
	bx = Fn26540(m, as)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn24872(m, bx)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto Z
u:
	bF = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[12])))
	j = bF
	goto b
v:
	bG = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[13])))
	j = bG
	goto b
w:
	bH = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[14])))
	j = bH
	goto b
x:
	bI = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[15])))
	j = bI
	goto b
y:
	bJ = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[16])))
	j = bJ
	goto b
z:
	bK = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[17])))
	j = bK
	goto b
A:
	bL = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[18])))
	j = bL
	goto b
B:
	bM = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[19])))
	au = bM
	goto C
}
func Fn3606(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, ai, b, A, B, aj, n, o, C, D, E, ak, F, G, H, I int32
	var al, J, p, am, an, ao, K, ap, aq, ar, q, L, as, at, au, N int32
	var r, O, av, P, f, aw, ax, Q, ay, s, R, t, S, T, h, az int32
	var aA, aB, aC, U, aD, V, aE, W, u, i, aF, aG, aH, aI, v, aJ int32
	var w, X, Y, Z, aK, c, d, aL, aM, aN, j, aO, aP, g, aQ, aa int32
	var ab, ac, ad, aR, aS, x, y, aT, ae, aU, e, af, ag, k, l, aV int32
	var ah, aW int32
	_, _, _ = aw, aA, aG
	z = 0
	ai = m.G0
	b = ai - 16
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(A) {
		goto g
	}
	n = 25538168
	if A == 0 {
		e = n
		goto c
	}
	o = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 6 {
		goto h
	}
	D = 1
	if C == D {
		e = n
		goto c
	}
	E = Fn9542(m, o, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if E != 0 {
		p = E
		goto d
	}
	F = 9
	G = 5
	H = o
	I = D
i:
	Fn9525(m, F, I, 0, G, H)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if af != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	am = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if am != 1 {
		goto k
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	switch ao - 67 {
	case 0, 32:
		goto l
	default:
	case 4, 36:
		e = 25538172
		goto c
	case 6, 38:
		goto m
	case 9, 41:
		goto n
	case 13, 45:
		goto o
	case 16, 48:
		goto p
	}
	Fn9533(m, 1, 9283740, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
h:
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if J == 0 {
		e = n
		goto c
	}
	p = J
	goto d
g:
	B = 1
	Fn9524(m, 0, B)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		F = B
		G = z
		H = 0
		I = z
		goto i
	}
a:
	return
k:
	Fn9533(m, 1, 9283740, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
n:
	r = *(*int32)(unsafe.Add(a, _consts[20]))
	if r == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	O = *(*int32)(unsafe.Add(a, _consts[21]))
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(av)+4))
	f = Fn27955(m, P)
	a = m.M
	aw = Fn11736(m, b+8, f, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if f != 0 {
		goto r
	}
s:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = f
	if r != 1 {
		goto t
	}
	Y = f
	Z = s
u:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+Z)+16)) = uint8(aK)
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aL) <= uint32(d) {
		goto v
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aM&64 != 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN != 1 {
		goto e
	}
	j = Fn9490(m, c, 1, d, 24)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	aP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aP & -513
	x = j
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	y = x
w:
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	aT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aT&64 != 0 {
		goto x
	}
	ae = 262
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae
	goto b
m:
	K = *(*int32)(unsafe.Add(a, _consts[20]))
	ap = *(*int32)(unsafe.Add(a, _consts[21]))
	aq = Fn11253(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aq
	if K == 0 {
		goto b
	}
	q = ap
	L = K
z:
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	Fn9592(m, l1, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	N = L - 1
	if N != 0 {
		q = q + 4
		L = N
		goto z
	}
	goto b
p:
	e = 25538184
	goto c
l:
	e = 25538180
	goto c
o:
	e = 25538176
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	base.MemoryCopy(m, Q+ay+16, P, f)
	goto s
t:
	R = f
	t = O + 4
	S = s
	T = r - 1
A:
	h = R + 1
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(az) <= uint32(h) {
		goto B
	}
	U = S
C:
	aD = 44
	*(*uint8)(unsafe.Add(a, uint32(h+U+15))) = uint8(aD)
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = h
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	u = Fn27955(m, W)
	a = m.M
	i = h + u
	aF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aF) <= uint32(i) {
		goto D
	}
	v = V
E:
	if u != 0 {
		goto F
	}
G:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	X = T - 1
	if X != 0 {
		R = i
		t = t + 4
		S = w
		T = X
		goto A
	}
	Y = i
	Z = w
	goto u
B:
	aA = Fn11736(m, b+8, h, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = aC
	goto C
D:
	aG = Fn11736(m, b+8, i, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = aI
	goto E
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	base.MemoryCopy(m, v+aJ+16, W, u)
	goto G
v:
	y = c
	goto w
e:
	g = Fn9485(m, d&-8+24)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(d) < uint32(aa) {
		goto H
	}
	ab = aa
I:
	ac = ab + 1
	if ac != 0 {
		goto J
	}
K:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aR&64 != 0 {
		x = g
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aS - 1
	x = g
	goto f
H:
	ab = d
	goto I
J:
	ad = 16
	base.MemoryCopy(m, g+ad, c+ad, ac)
	goto K
x:
	ae = 6
	goto y
j:
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	k = Fn27955(m, ag)
	a = m.M
	l = Fn9485(m, k&-8+24)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	ah = l + 16
	if k != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(k+ah))) = uint8(aW)
	goto b
L:
	base.MemoryCopy(m, ah, ag, k)
	goto M
}
func Fn3638(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, aq, b, G, ar, n, H, as, I, J, at, au, K, d, v, w int32
	var av, aw, L, N, ax, x, o, y, O, P, ay, Q, R, az, p, q int32
	var r, s, aA, aB, e, h, i, aC, aD, aE, aF, aG, aH, j, aI, f int32
	var k, S, T, aJ, g, U, aK, c, z, V, W, aL, t, X, l, aM int32
	var aN, aO, Y, aP, A, Z, aQ, B, C, D, aa, ab, ac, ad, ae, af int32
	var aR, aS, ag, ah, aT, ai, aj, aU, aV, aW, aX, ak, aY, aZ, al, am int32
	var E, an, ao, a0, a1, F, a2, a3, a4, a5, a6, ap, a7, a8 int32
	_ = a3
	u = 0
	aq = m.G0
	b = aq - 16
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G&-2 != 2 {
		goto n
	}
	n = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H != 6 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	K = au
p:
	d = K
	v = 0
q:
	w = l0 - -64
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if av == 6 {
		goto r
	}
	L = 2
	N = Fn9542(m, w, L)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if N != 0 {
		x = N
		goto g
	}
	p = w
	q = 4
	r = L
	s = 9
d:
	Fn9525(m, s, r, 0, q, p)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
e:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9438(m, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[22]))
	a1 = *(*int32)(unsafe.Add(a, _consts[23]))
	F = Fn3931(m, al, am, an, ao, a0, a1, b+12)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = 25538248
	a4 = *(*int32)(unsafe.Add(a, _consts[24]))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[24])) = a4 + a5
	if F != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	if E == 0 {
		goto b
	}
	goto e
t:
	aY = Fn3637(m, v, A, 25538156, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aY
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ak
	goto e
u:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = Fn3637(m, v, i, aV, l)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aW
	ak = 775
	goto i
v:
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	ag = 1
	ah = Fn3636(m, b+12, b+8, ag, aa, l, aS, ag)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if ah != 0 {
		al = B
		am = D
		E = C
		an = ah
		ao = i
		goto h
	}
	ai = 2
	aj = 0
	Fn8924(m, aj, ai, 8762132, aj)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ak = ai
	goto i
j:
	aR = *(*int32)(unsafe.Add(a, uint32(ae)))
	al = ab
	am = ac
	E = ad
	an = aR
	ao = af
	goto h
w:
	if d == 0 {
		goto u
	}
	B = d + 16
	C = 1
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l != C {
		goto v
	}
	ab = B
	ac = D
	ad = C
	ae = aa
	af = i
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	Z = 25538156
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	if d == 0 {
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = d + 16
	ac = aQ
	ad = 0
	ae = Z
	af = A
	goto j
x:
	Y = Fn3616(m, x, 2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if Y == 0 {
		goto b
	}
	A = Y
	goto k
c:
	i = Fn3616(m, x, 2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	if h != 0 {
		goto y
	}
	if e == 0 {
		A = i
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aG = Fn3610(m, e+16, aF, b+4, b, 0, 3)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == -1 {
		goto b
	}
z:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 2 <= uint32(j) {
		goto A
	}
	l = j
B:
	if l != 0 {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9438(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn9533(m, 3, 8762317, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
C:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	e = aB
	h = y
	goto c
n:
	Fn9524(m, 2, 3)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		p = u
		q = 0
		r = u
		s = 1
		goto d
	}
a:
	return
o:
	if H == 7 {
		goto D
	}
	I = 1
	J = Fn9542(m, n, I)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if J != 0 {
		K = J
		goto p
	}
	p = n
	q = 26
	r = I
	s = 9
	goto d
D:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	d = u
	v = as
	goto q
g:
	if G == 2 {
		goto x
	}
	o = l0 + 80
	y = 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if O == 6 {
		goto C
	}
	P = 0
	switch O - 1 {
	case 0:
		e = P
		h = y
		goto c
	default:
	case 6:
		goto E
	}
	Q = 3
	R = Fn9542(m, o, Q)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if R != 0 {
		e = R
		h = y
		goto c
	}
	p = o
	q = 27
	r = Q
	s = 9
	goto d
r:
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	x = aw
	goto g
E:
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	e = P
	h = ay
	goto c
y:
	aD = Fn3609(m, h, b+4, b, 3)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != -1 {
		goto z
	}
	goto b
A:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = aI
	k = 0
	S = j & -2
F:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if aJ <= 8 {
		goto G
	}
	if k == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f-k<<2))) = T
	g = k
l:
	U = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 9 <= aK {
		goto I
	}
	c = g + 1
m:
	z = f + 8
	V = S - 2
	if V != 0 {
		f = z
		k = c
		S = V
		goto F
	}
	if j&1 == 0 {
		t = c
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	aL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 9 <= aL {
		goto J
	}
	t = c + 1
f:
	X = j - t
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	l = X
	goto B
G:
	g = k + 1
	goto l
H:
	g = 0
	goto l
I:
	if g != 0 {
		*(*int32)(unsafe.Add(a, uint32(f-g<<2+4))) = U
		c = g
		goto m
	}
	c = 0
	goto m
J:
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(z-c<<2))) = W
		t = c
		goto f
	}
	t = 0
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	a6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if a6&64 != 0 {
		goto K
	}
	ap = 262
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ap
	if E != 0 {
		goto e
	}
	goto b
K:
	ap = 6
	goto L
}
func Fn3721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, q, R, S, T, U, V, W, B, ba, bb, X, Y, Z, aa, C int32
	var c, d, f, b, ab, bc, w, ac, D, bd, E, ad, ae, af, x, y int32
	var z, be, bf, ag, k, l, bg, bh, bi, bj, ah, r, ai, aj, ak, F int32
	var al, e, am, an, ao, ap, aq, ar, as, G, bk, bl, at, au, s, av int32
	var bm, bn, bo, H, aw, ax, ay, az, aA, aB, I, bp, bq, aC, aD, t int32
	var aE, br, bs, bt, J, bu, K, aF, aG, aH, aI, aJ, aK, L, bv, bw int32
	var aL, aM, u, aN, bx, by, bz, aO, N, aP, bA, aQ, aR, aS, aT, aU int32
	var aV, O, bB, bC, aW, aX, v, aY, bD, bE, bF, P, bG, bH, bI, bJ int32
	var n, o, aZ, i, j, bK, a0, a1, a2, a3, a4, a5, a6, Q, bL, bM int32
	var a7, a8, A, a9, bN, bO, g, h int32
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(p-q) < uint32(l1) {
		goto n
	}
	if l1 == 0 {
		i = q
		j = p
		goto o
	}
	Z = q
	aa = p
p:
	C = l0
	c = Z
	d = aa
	f = l1 + 3
q:
	b = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(b) <= 1119 {
		w = b<<1 + 22085152
		goto f
	}
	if b == 8254 {
		x = 65662
		goto d
	}
	if uint32(b+-8192) <= 4351 {
		w = b<<1 + 22071008
		goto f
	}
	if uint32(b-19968) <= 20991 {
		w = b<<1 + 22056160
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(b) < uint32(ab) {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, _consts[27]))
	if uint32(bc) <= uint32(b) {
		goto i
	}
	w = (b-ab)<<1 + 22138080
f:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if ac != 0 {
		E = ac
		goto j
	}
r:
	if b <= 65292 {
		goto s
	}
	switch b - 65504 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
	if b != 65293 {
		goto w
	}
	e = 8541
a:
	if e != 0 {
		goto x
	}
	am = b
y:
	if am != 0 {
		goto k
	}
	if uint32(e) <= 127 {
		goto z
	}
	if uint32(e-160) <= 63 {
		goto A
	}
	if uint32(e) <= 37502 {
		goto B
	}
	if uint32(e) < 65536 {
		goto k
	}
	if uint32(d-c) < uint32(f) {
		goto C
	}
	v = c
	aY = d
D:
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bD != 1 {
		goto E
	}
	P = v
F:
	bG = e & 127
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(bG)
	n = aY
	o = P + 1
e:
	aZ = f - 1
	if aZ != 3 {
		C = C + 4
		c = o
		d = n
		f = aZ
		goto q
	}
	i = o
	j = n
o:
	if l3 == 0 {
		g = i
		h = j
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bK == 0 {
		g = i
		h = j
		goto b
	}
	if uint32(j-i) <= 2 {
		goto G
	}
	A = i
	a9 = j
H:
	bN = 66
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(bN)
	bO = 10267
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(bO)
	g = A + 3
	h = a9
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	return
n:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	S = 1
	T = p - R - 16
	U = int32(uint32(T) >> (uint(S) % 32))
	if uint32(l1) < uint32(U) {
		goto I
	}
	V = l1
J:
	W = V + T
	B = Fn9502(m, R, S, W, 17)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	if B == 0 {
		g = q
		h = p
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = B
	X = 16
	Y = B + X
	Z = Y + (q - bb) - X
	aa = W + Y
	goto p
I:
	V = U
	goto J
c:
	return
K:
	e = 8514
	goto a
l:
	e = al + 11553
	goto a
g:
	e = F
	goto a
d:
	y = 22138544
	z = 1
L:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if be == b {
		goto M
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(y+2))))
	if b == bf {
		al = z
		goto l
	}
	ag = z + 2
	if ag != 95 {
		y = y + 4
		z = ag
		goto L
	}
	k = 22139072
	l = 3
N:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if bg != b {
		goto O
	}
	r = l - 3
h:
	ai = 65535
	aj = 94
	ak = base.I32_div_u_s(r&ai, aj)
	F = (r - ak*aj + ak<<8 + 31009) & ai
	goto g
j:
	ad = 65535
	ae = E & ad
	af = 32640
	if uint32((E+af)&ad) <= uint32(af) {
		x = ae
		goto d
	}
	F = ae
	goto g
i:
	D = b - 57344
	if 1879 < uint32(D) {
		goto r
	}
	bd = base.I32_div_u_s(D&65535, int32(94))
	E = bd*162 + D + 32545
	goto j
m:
	x = 0
	goto d
P:
	if b == 8741 {
		goto K
	}
	goto m
s:
	if b == 0 {
		goto Q
	}
	if b != 165 {
		goto P
	}
	x = 65628
	goto d
Q:
	e = b
	goto a
v:
	e = 8780
	goto a
u:
	e = 8562
	goto a
t:
	e = 8561
	goto a
w:
	if b != 65340 {
		goto m
	}
	e = 8512
	goto a
M:
	al = z - 1
	goto l
R:
	r = l - 1
	goto h
S:
	r = l - 2
	goto h
O:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(k+2))))
	if b == bh {
		goto S
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(k+4))))
	if b == bi {
		goto R
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(k+6))))
	if b == bj {
		r = l
		goto h
	}
	ah = l + 4
	if ah != 379 {
		k = k + 8
		l = ah
		goto N
	}
	F = x
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	Fn3932(m, b, 2744, l2)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = bI
	o = bJ
	goto e
x:
	am = 0
	goto y
z:
	if uint32(d-c) < uint32(f) {
		goto T
	}
	s = c
	av = d
U:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bm != 0 {
		goto V
	}
	H = s
W:
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(e)
	n = av
	o = H + 1
	goto e
T:
	an = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ao = 1
	ap = d - an - 16
	aq = int32(uint32(ap) >> (uint(ao) % 32))
	if uint32(f) < uint32(aq) {
		goto X
	}
	ar = f
Y:
	as = ar + ap
	G = Fn9502(m, an, ao, as, 17)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto c
	}
	if G == 0 {
		g = c
		h = d
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = G
	at = 16
	au = G + at
	s = au + (c - bl) - at
	av = au + as
	goto U
X:
	ar = aq
	goto Y
V:
	bn = 66
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(bn)
	bo = 10267
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(bo)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	H = s + 3
	goto W
A:
	if uint32(d-c) < uint32(f) {
		goto Z
	}
	t = c
	aE = d
aa:
	br = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if br != 2 {
		goto ab
	}
	J = t
ac:
	bu = e & 127
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(bu)
	n = aE
	o = J + 1
	goto e
Z:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ax = 1
	ay = d - aw - 16
	az = int32(uint32(ay) >> (uint(ax) % 32))
	if uint32(f) < uint32(az) {
		goto ad
	}
	aA = f
ae:
	aB = aA + ay
	I = Fn9502(m, aw, ax, aB, 17)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto c
	}
	if I == 0 {
		g = c
		h = d
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = I
	aC = 16
	aD = I + aC
	t = aD + (c - bq) - aC
	aE = aD + aB
	goto aa
ad:
	aA = az
	goto ae
ab:
	bs = 73
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(bs)
	bt = 10267
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(bt)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	J = t + 3
	goto ac
B:
	K = f + 1
	if uint32(d-c) < uint32(K) {
		goto af
	}
	u = c
	aN = d
ag:
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bx != 3 {
		goto ah
	}
	N = u
ai:
	aP = 8
	bA = e<<(uint(aP)%32) | int32(uint32(e&65280)>>(uint(aP)%32))
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(bA)
	n = aN
	o = N + 2
	goto e
af:
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aG = 1
	aH = d - aF - 16
	aI = int32(uint32(aH) >> (uint(aG) % 32))
	if uint32(K) < uint32(aI) {
		goto aj
	}
	aJ = K
ak:
	aK = aJ + aH
	L = Fn9502(m, aF, aG, aK, 17)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto c
	}
	if L == 0 {
		g = c
		h = d
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = L
	aL = 16
	aM = L + aL
	u = aM + (c - bw) - aL
	aN = aM + aK
	goto ag
aj:
	aJ = aI
	goto ak
ah:
	by = 66
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(by)
	bz = 9243
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(bz)
	aO = 3
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aO
	N = u + aO
	goto ai
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aR = 1
	aS = d - aQ - 16
	aT = int32(uint32(aS) >> (uint(aR) % 32))
	if uint32(f) < uint32(aT) {
		goto al
	}
	aU = f
am:
	aV = aU + aS
	O = Fn9502(m, aQ, aR, aV, 17)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto c
	}
	if O == 0 {
		g = c
		h = d
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = O
	aW = 16
	aX = O + aW
	v = aX + (c - bC) - aW
	aY = aX + aV
	goto D
al:
	aU = aT
	goto am
E:
	bE = 74
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(bE)
	bF = 10267
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(bF)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	P = v + 3
	goto F
G:
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	a1 = 1
	a2 = 3
	a3 = j - a0 - 16
	a4 = int32(uint32(a3) >> (uint(a1) % 32))
	if uint32(a4) <= uint32(a2) {
		goto an
	}
	a5 = a4
ao:
	a6 = a5 + a3
	Q = Fn9502(m, a0, a1, a6, 17)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto c
	}
	if Q == 0 {
		g = i
		h = j
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = Q
	a7 = 16
	a8 = Q + a7
	A = a8 + (i - bM) - a7
	a9 = a6 + a8
	goto H
an:
	a5 = a2
	goto ao
}
func Fn3736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var r, w, s, a, n, t, k, x, F, h, y, G, H, c, z, I int32
	var A, J, o, B, p, C, v, i, j, K, L, N, O, D, e, f int32
	var E, g, d, u, q, l int32
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	s = r + w
	if w == 0 {
		goto g
	}
	if uint32(l3) < 2 {
		goto h
	}
	a = l2
	n = r
i:
	t = n + 1
	k = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	x = base.I32_extend8_s(k)
	if 0 <= x {
		goto j
	}
	if uint32((x+95)&255) <= 62 {
		goto k
	}
	if t == s {
		goto l
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(n)+1)))
	h = n + 2
	y = 1
	G = int32(*(*uint16)(unsafe.Add(b, uint32(F<<(uint(y)%32))+uint32(_consts[28]))))
	H = int32(*(*uint16)(unsafe.Add(b, uint32(k<<(uint(y)%32))+uint32(_consts[29]))))
	c = G + H
	if uint32(c) <= 137 {
		goto m
	}
	if uint32(c-9400) <= 939 {
		goto n
	}
	if uint32(c-1128) <= 93 {
		goto o
	}
	if 7807 < uint32(c) {
		goto p
	}
e:
	L = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[30]))))
	e = a
	f = L
b:
	if f != 0 {
		goto q
	}
	E = -1
r:
	*(*int32)(unsafe.Add(b, uint32(e))) = E
	g = e
	d = h
a:
	u = g + 4
	if uint32(s) <= uint32(d) {
		q = u
		l = d
		goto d
	}
	if uint32(u) < uint32(l2+l3<<2-4) {
		a = u
		n = d
		goto i
	}
	q = u
	l = d
d:
	*(*int32)(unsafe.Add(b, uint32(l0))) = l
	*(*int32)(unsafe.Add(b, uint32(l1))) = s - l
	return (q - l2) >> 2
g:
	q = l2
	l = r
	goto d
h:
	q = l2
	l = r
	goto d
j:
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	g = a
	d = t
	goto a
k:
	*(*int32)(unsafe.Add(b, uint32(a))) = k + 65216
	g = a
	d = t
	goto a
l:
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	q = a + 4
	l = s
	goto d
s:
	e = a
	f = p | 65536
	goto b
t:
	e = a
	f = o | 65536
	goto b
p:
	if uint32(c-8272) <= 375 {
		goto u
	}
	if uint32(c-10716) <= 387 {
		goto v
	}
	if uint32(c-8836) <= 1879 {
		goto w
	}
	if uint32(k-253) < 3 {
		goto f
	}
	if k == 160 {
		goto f
	}
	if k != 128 {
		D = h
		goto x
	}
f:
	D = t
x:
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	g = a
	d = D
	goto a
m:
	switch c - 31 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48:
		goto e
	case 29:
		goto B
	case 49:
		goto C
	case 50:
		goto D
	default:
	}
	if c != 137 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = 65506
	g = a
	d = h
	goto a
D:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65505
	g = a
	d = h
	goto a
C:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65504
	g = a
	d = h
	goto a
B:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65293
	g = a
	d = h
	goto a
A:
	*(*int32)(unsafe.Add(b, uint32(a))) = 8741
	g = a
	d = h
	goto a
z:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65374
	g = a
	d = h
	goto a
y:
	*(*int32)(unsafe.Add(b, uint32(a))) = 65340
	g = a
	d = h
	goto a
n:
	if uint32(c) <= 9670 {
		goto E
	}
	if 375 < uint32(c-9964) {
		goto F
	}
	if c == 10064 {
		goto G
	}
	if uint32(c-10150) <= 8 {
		goto H
	}
	if c == 10231 {
		goto I
	}
	if c == 10288 {
		goto J
	}
	p = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[31]))))
	if 61440 < uint32(p) {
		goto s
	}
	if 57344 < uint32(p) {
		goto K
	}
	C = p
L:
	v = C
M:
	if v != 0 {
		e = a
		f = v
		goto b
	}
F:
	e = a
	f = c + 48508
	goto b
c:
	*(*int32)(unsafe.Add(b, uint32(a))) = j
	e = a + 4
	f = i
	goto b
N:
	i = 127482
	j = 127479
	goto c
E:
	switch c - 9408 {
	case 0:
		i = 127480
		j = 127466
		goto c
	case 1:
		goto N
	default:
	}
	if uint32(c-9541) <= 5 {
		goto O
	}
	if c == 9660 {
		goto P
	}
	o = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[32]))))
	if 61440 < uint32(o) {
		goto t
	}
	if 57344 < uint32(o) {
		goto Q
	}
	B = o
R:
	v = B
	goto M
O:
	z = c << 1
	I = int32(*(*int8)(unsafe.Add(b, uint32(z)+uint32(_consts[33]))))
	A = 127397
	J = int32(*(*int8)(unsafe.Add(b, uint32(z)+uint32(_consts[34]))))
	i = I + A
	j = J + A
	goto c
P:
	i = 8419
	j = 35
	goto c
Q:
	B = o | 983040
	goto R
G:
	i = 127477
	j = 127471
	goto c
H:
	i = 8419
	j = c - 10101
	goto c
I:
	i = 127480
	j = 127482
	goto c
J:
	i = 8419
	j = 48
	goto c
K:
	C = p | 983040
	goto L
o:
	K = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[35]))))
	e = a
	f = K
	goto b
u:
	N = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[36]))))
	e = a
	f = N
	goto b
v:
	O = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[37]))))
	e = a
	f = O
	goto b
w:
	e = a
	f = c + 48508
	goto b
q:
	E = f
	goto r
}
func Fn3743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, k, l, N, O, P, Q, R, S, t, av, aw, T, U, u, v int32
	var w, V, e, j, x, b, ax, ay, az, W, aA, aB, X, y, Y, Z int32
	var c, g, aC, f, d, aa, z, A, B, ab, ac, C, D, E, F, G int32
	var ad, ae, H, I, aD, J, n, o, af, ag, ah, ai, aj, ak, K, aE int32
	var aF, al, am, an, ao, ap, aq, ar, p, as, at, aG, L, au, h, i int32
	var q, r int32
	s = l1 << 1
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(k-l) < uint32(s) {
		goto j
	}
	u = l
	v = k
k:
	if l1 == 0 {
		q = u
		r = v
		goto d
	}
	w = l0
	V = l1
	e = u
	j = v
l:
	x = V - 1
	b = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(b) <= 1119 {
		goto m
	}
	if b == 8254 {
		goto n
	}
	if uint32(b+-8192) <= 4351 {
		goto o
	}
	if uint32(b-19968) <= 20991 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(b) < uint32(W) {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, _consts[27]))
	if uint32(aA) <= uint32(b) {
		goto f
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32((b-W)<<1)+uint32(_consts[38]))))
	c = 0
	g = aB
b:
	if b <= 65292 {
		goto q
	}
	switch b - 65504 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	if b != 65293 {
		goto u
	}
	f = c
	d = 8541
a:
	if f|base.B2i32(uint32(d) < 32896) != 0 {
		goto v
	}
	aa = 0
w:
	if aa == 0 {
		goto x
	}
	if 255 < uint32(d) {
		p = d
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	h = e + 1
	i = j
c:
	if x != 0 {
		w = w + 4
		V = x
		e = h
		j = i
		goto l
	}
	q = h
	r = i
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	return
j:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	O = 1
	P = k - N - 16
	Q = int32(uint32(P) >> (uint(O) % 32))
	if uint32(s) < uint32(Q) {
		goto y
	}
	R = s
z:
	S = R + P
	t = Fn9502(m, N, O, S, 17)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto e
	}
	if t == 0 {
		q = l
		r = k
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	T = 16
	U = t + T
	u = U + (l - aw) - T
	v = S + U
	goto k
y:
	R = Q
	goto z
e:
	return
g:
	as = int32(uint32(p)>>8) & 255
	if uint32(as) < 95 {
		goto A
	}
	at = 177
B:
	aG = int32(uint32(as+511)>>1) + at
	L = p & 255
	if p&256 != 0 {
		goto C
	}
	au = L + 126
D:
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aG)
	h = e + 2
	i = j
	goto c
h:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+2)))
	aq = 94
	ar = base.I32_div_u_s(ap, aq)
	p = ar<<8 + (ap-ar*aq+an)&65535
	goto g
m:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[39]))))
	c = 0
	g = ax
	goto b
n:
	f = 0
	d = 126
	goto a
o:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[40]))))
	c = 0
	g = ay
	goto b
p:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[41]))))
	c = 0
	g = az
	goto b
f:
	X = 0
	y = b - 57344
	if 1879 < uint32(y) {
		c = X
		g = X
		goto b
	}
	Y = 94
	Z = base.I32_div_u_s(y&65535, Y)
	c = 1
	g = Z<<8 | (y - Z*Y) + 32545
	goto b
E:
	f = c
	d = 8514
	goto a
i:
	f = c
	d = g & 65535
	goto a
F:
	if b == 8741 {
		goto E
	}
	goto i
G:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aC)
	h = e + 1
	i = j
	goto c
q:
	if b == 0 {
		goto G
	}
	if b != 165 {
		goto F
	}
	f = c
	d = 92
	goto a
t:
	f = c
	d = 8780
	goto a
s:
	f = c
	d = 8562
	goto a
r:
	f = c
	d = 8561
	goto a
u:
	if b != 65340 {
		goto i
	}
	f = c
	d = 8512
	goto a
v:
	aa = d
	goto w
x:
	z = 84
	A = 0
H:
	B = (z + A) >> 1
	ab = B << 2
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+uint32(_consts[42]))))
	if uint32(b) < uint32(ac) {
		goto I
	}
	if uint32(b) <= uint32(ac) {
		goto J
	}
	C = z
	D = B + 1
K:
	if D < C {
		z = C
		A = D
		goto H
	}
	E = 388
	F = 0
L:
	G = (E + F) >> 1
	ad = G << 2
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+uint32(_consts[43]))))
	if uint32(b) < uint32(ae) {
		goto M
	}
	if uint32(b) <= uint32(ae) {
		goto N
	}
	H = E
	I = G + 1
O:
	if I < H {
		E = H
		F = I
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	Fn3932(m, b, 2754, l2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto e
	}
	J = x << 1
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(J) <= uint32(n-o) {
		h = o
		i = n
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ag = 1
	ah = n - af - 16
	ai = int32(uint32(ah) >> (uint(ag) % 32))
	if uint32(J) < uint32(ai) {
		goto P
	}
	aj = J
Q:
	ak = aj + ah
	K = Fn9502(m, af, ag, ak, 17)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto e
	}
	if K == 0 {
		q = o
		r = n
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = K
	al = 16
	am = K + al
	h = am + (o - aF) - al
	i = ak + am
	goto c
I:
	C = B
	D = A
	goto K
J:
	an = 11553
	ao = ab + 22138736
	goto h
M:
	H = G
	I = F
	goto O
N:
	an = 37665
	ao = ad + 22140608
	goto h
P:
	aj = ai
	goto Q
A:
	at = 113
	goto B
C:
	au = L - base.B2i32(uint32(L) < 96) + 32
	goto D
}
func Fn3765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var q, i, j, F, G, H, I, J, K, r, ai, aj, L, N, s, t int32
	var u, O, e, h, v, a, ak, al, am, an, k, w, x, y, z, P int32
	var ao, A, B, ap, aq, ar, Q, as, at, d, au, av, C, l, n, R int32
	var S, T, U, V, W, D, aw, ax, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, c, E, ah, ay, f, g, o, p int32
	q = l1 << 1
	i = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(b, uint32(l2)))
	if uint32(i-j) < uint32(q) {
		goto i
	}
	s = j
	t = i
j:
	if l1 == 0 {
		o = s
		p = t
		goto d
	}
	u = l0
	O = l1
	e = s
	h = t
k:
	v = O - 1
	a = *(*int32)(unsafe.Add(b, uint32(u)))
	if uint32(a) <= 1105 {
		goto l
	}
	if uint32(a+-8192) <= 1602 {
		goto m
	}
	if uint32(a-12288) <= 981 {
		goto n
	}
	if uint32(a-19968) <= 20991 {
		goto o
	}
	k = a - 57344
	if uint32(k) <= 2148 {
		goto p
	}
	if a == 63733 {
		E = 255
		goto g
	}
	if uint32(a-63744) <= 302 {
		goto q
	}
	if uint32(a-65072) <= 31 {
		goto r
	}
	if uint32(a-65104) <= 31 {
		goto s
	}
	if 254 < uint32(a-65280) {
		goto e
	}
	Q = a & 255
	if Q == 4 {
		goto t
	}
	if Q != 94 {
		goto u
	}
v:
	c = 41387
b:
	if uint32(c) < 129 {
		E = c
		goto g
	}
	if c != 255 {
		goto w
	}
	E = c
g:
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(E)
	f = e + 1
	g = h
c:
	if v != 0 {
		u = u + 4
		O = v
		e = f
		h = g
		goto k
	}
	o = f
	p = g
d:
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(b, uint32(l2))) = o
	return
i:
	F = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	G = 1
	H = i - F - 16
	I = int32(uint32(H) >> (uint(G) % 32))
	if uint32(q) < uint32(I) {
		goto x
	}
	J = q
y:
	K = J + H
	r = Fn9502(m, F, G, K, 17)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto f
	}
	if r == 0 {
		o = j
		p = i
		goto d
	}
	aj = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = r
	L = 16
	N = r + L
	s = N + (j - aj) - L
	t = K + N
	goto j
x:
	J = I
	goto y
f:
	return
w:
	ah = 8
	ay = c<<(uint(ah)%32) | int32(uint32(c&65280)>>(uint(ah)%32))
	*(*uint16)(unsafe.Add(b, uint32(e))) = uint16(ay)
	f = e + 2
	g = h
	goto c
z:
	if uint32(a) <= 58565 {
		goto A
	}
	ab = a + 6970
	ac = 65535
	ad = 96
	ae = base.I32_div_u_s(ab&ac, ad)
	af = (ab - ae*ad) & ac
	if 62 < uint32(af) {
		goto B
	}
	ag = 64
C:
	c = ae<<8 + (ag + af) + 41216
	goto b
h:
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = h
	*(*int32)(unsafe.Add(b, uint32(l2))) = e
	Fn3932(m, a, 2764, l2)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto f
	}
	C = v << 1
	l = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	n = *(*int32)(unsafe.Add(b, uint32(l2)))
	if uint32(C) <= uint32(l-n) {
		f = n
		g = l
		goto c
	}
	R = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	S = 1
	T = l - R - 16
	U = int32(uint32(T) >> (uint(S) % 32))
	if uint32(C) < uint32(U) {
		goto D
	}
	V = C
E:
	W = V + T
	D = Fn9502(m, R, S, W, 17)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto f
	}
	if D == 0 {
		o = n
		p = l
		goto d
	}
	ax = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = D
	X = 16
	Y = D + X
	f = Y + (n - ax) - X
	g = W + Y
	goto c
e:
	if a != 0 {
		goto h
	}
	au = 0
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(au)
	f = e + 1
	g = h
	goto c
a:
	if d != 0 {
		c = d
		goto b
	}
	goto e
l:
	ak = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[44]))))
	d = ak
	goto a
F:
	at = int32(*(*uint16)(unsafe.Add(b, uint32(z)+uint32(_consts[45]))))
	d = at + (a - P)
	goto a
u:
	if uint32(a-65281) <= 92 {
		goto G
	}
	if 5 < uint32(a-65504) {
		goto h
	}
	as = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[46]))))
	d = as
	goto a
m:
	if a == 8254 {
		goto H
	}
	if a == 8764 {
		goto v
	}
	if a == 8728 {
		goto I
	}
	al = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[47]))))
	d = al
	goto a
H:
	c = 41982
	goto b
I:
	c = 41443
	goto b
n:
	am = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[48]))))
	d = am
	goto a
o:
	an = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[49]))))
	d = an
	goto a
p:
	if uint32(a) < 59238 {
		goto z
	}
	w = 27
	x = 0
J:
	y = int32(uint32(w+x) >> 1)
	z = y * 6
	P = int32(*(*uint16)(unsafe.Add(b, uint32(z)+uint32(_consts[50]))))
	if uint32(a) < uint32(P) {
		goto K
	}
	ao = int32(*(*uint16)(unsafe.Add(b, uint32(z)+uint32(_consts[51]))))
	if uint32(a&65535) <= uint32(ao) {
		goto F
	}
	A = w
	B = y + 1
L:
	if uint32(B) < uint32(A) {
		w = A
		x = B
		goto J
	}
	goto e
K:
	A = y
	B = x
	goto L
q:
	ap = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[52]))))
	d = ap
	goto a
r:
	aq = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[53]))))
	d = aq
	goto a
s:
	ar = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[53]))))
	d = ar
	goto a
t:
	c = 41447
	goto b
G:
	c = a - 23392
	goto b
D:
	V = U
	goto E
A:
	Z = base.I32_div_u_s(k&65535, int32(94))
	if uint32(k) < 564 {
		goto M
	}
	aa = 242
N:
	c = (Z+aa)<<8 | (k-Z*94+161)&65535
	goto b
M:
	aa = 170
	goto N
B:
	ag = 65
	goto C
}
func Fn3779(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, b, p, C, D, E, F, G, H, I, J, q, K, L, N int32
	var r, O, P, Q, R, s, i, g, h, l, n, S, T, U, V, j int32
	var o, e, t, u, c, W, X, Y, Z, v, aa, ab, ac, ad, w, ae int32
	var af, ag, ah, x, ai, aj, ak, al, y, am, an, ao, ap, z, aq, ar int32
	var as, at, d, f, k, au int32
	_ = U
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < 0 {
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
	f = 0
e:
	k = f
g:
	au = m.G0
	m.G0 = au + 32
	return k
k:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d
	goto a
r:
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
	z = -1
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	as = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, z, aq)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if 0 <= as {
		goto a
	}
	f = z
	goto e
p:
	if l0&-3 == 64 {
		d = 128
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b & -16
	y = -1
	am = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = m.T0[an].(func(*base.Module, int32, int32) int32)(m, y, am)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if 0 <= ao {
		goto a
	}
	f = y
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
	x = -1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, x, ai)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if 0 <= ak {
		goto a
	}
	f = x
	goto e
n:
	switch l0 - 36 {
	case 0:
		goto r
	default:
	case 4:
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b & -16
	w = -1
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, w, ae)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if 0 <= ag {
		goto a
	}
	f = w
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b & -16
	if uint32(l0-33) <= 93 {
		goto t
	}
	v = -1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, v, aa)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if 0 <= ac {
		goto a
	}
	f = v
	goto e
l:
	if l0 == 27 {
		d = b + 2
		goto d
	}
	p = l0 - 33
	if 62 < uint32(p) {
		goto i
	}
	if b != 32 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, l0+65344, C)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if 0 <= E {
		goto a
	}
	k = -1
	goto g
i:
	if 94 < uint32(p) {
		goto j
	}
	if b != 128 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	d = 129
	goto d
b:
	return 0
j:
	if uint32(l0) <= 127 {
		goto u
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(l0-161) <= 62 {
		goto v
	}
	r = -1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	P = m.T0[q].(func(*base.Module, int32, int32) int32)(m, r, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if 0 <= P {
		goto a
	}
	f = r
	goto e
u:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, l0, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if 0 <= I {
		goto a
	}
	k = -1
	goto g
v:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	L = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0+65216, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if 0 <= L {
		goto a
	}
	k = -1
	goto g
t:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + R*94
	i = s - 3135
	g = s - 3102
	if g <= 170 {
		goto w
	}
	if 657 < uint32(g-7929) {
		e = i
		goto f
	}
	h = g + 2035
	if 8304 < uint32(g) {
		e = h
		goto f
	}
	if h == 10064 {
		goto x
	}
	if uint32(g-8115) <= 8 {
		goto y
	}
	if h == 10231 {
		goto z
	}
	if h != 10288 {
		goto A
	}
	l = 48
	n = 8419
h:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = m.T0[T].(func(*base.Module, int32, int32) int32)(m, l, S)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	c = n
c:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if 0 <= Y {
		goto a
	}
	k = -1
	goto g
f:
	if uint32(e-1128) <= 93 {
		goto B
	}
	if 7807 < uint32(e) {
		goto C
	}
	t = e<<1 + 22055104
D:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if u != 0 {
		c = u
		goto c
	}
C:
	c = -1
	goto c
w:
	switch i - 31 {
	case 0:
		c = 65340
		goto c
	case 1:
		goto E
	case 2:
		goto F
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48:
		e = i
		goto f
	case 29:
		goto G
	case 49:
		goto H
	case 50:
		goto I
	default:
	}
	if i != 137 {
		e = i
		goto f
	}
	c = 65506
	goto c
I:
	c = 65505
	goto c
H:
	c = 65504
	goto c
G:
	c = 65293
	goto c
F:
	c = 8741
	goto c
E:
	c = 65374
	goto c
A:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[31]))))
	if 61440 < uint32(j) {
		goto J
	}
	if 57344 < uint32(j) {
		goto K
	}
	o = j
L:
	if o != 0 {
		c = o
		goto c
	}
	e = h
	goto f
x:
	l = 127471
	n = 127477
	goto h
y:
	l = g - 8066
	n = 8419
	goto h
z:
	l = 127482
	n = 127480
	goto h
J:
	c = j | 65536
	goto c
K:
	o = j | 983040
	goto L
B:
	t = e<<1 + 22136288
	goto D
s:
	d = b + 3
	goto d
}
func Fn4497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, aT, K, aU, c, aV, i, f, r, L, N, O, aW, P, Q, R int32
	var S, T, s, U, V, W, X, aX, Y, t, Z, u, aa, aY, aZ, v int32
	var w, a0, ab, x, ac, j, k, a1, ad, a2, a3, ae, y, af, z, l int32
	var a4, ag, a5, a6, e, n, ah, a7, a8, a9, ai, ba, aj, bb, ak, al int32
	var o, bc, bd, am, A, B, be, bf, an, b, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, d, bz, bA int32
	var bB, bC, p, bD, bE, bF, ao, ap, bG, C, D, aq, bH, E, ar, bI int32
	var bJ, bK, as, bL, bM, bN, F, bO, bP, at, bQ, bR, bS, au, bT, av int32
	var bU, aw, bV, ax, bW, bX, ay, bY, bZ, az, b0, b1, b2, b3, aA, aB int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, aC, cg, ch, ci int32
	var cj, g, ck, cl, aD, cm, q, h, G, aE, aF, aG, cn, aH, aI, aJ int32
	var aK, aL, H, aM, aN, aO, aP, co, aQ, I, aR, aS int32
	_ = aY
	J = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if aT&12 == 4 {
		goto q
	}
	if l2 != 6 {
		goto b
	}
	if J == 0 {
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if cg&-2147418113 != 5 {
		goto b
	}
	ch = Fn11659(m, l1)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 2
	Fn11796(m, l1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	g = Fn9459(m)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(cl)
	if ch != 0 {
		goto r
	}
	aD = 102
s:
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aD)
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
b:
	return 1
t:
	cm = *(*int32)(unsafe.Add(a, uint32(l)))
	q = cm + 17
f:
	h = q + 1
	G = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	aE = G & 255
	if aE == 32 {
		q = h
		goto f
	}
	if 4294967290 < uint32(G-14) {
		q = h
		goto f
	}
	aF = 1
	switch aE - 43 {
	case 0:
		aG = aF
		goto g
	default:
	case 2:
		goto u
	}
	aH = h - 1
	aI = G
	aJ = aF
v:
	aK = 0
	aL = aI - 48
	if uint32(aL) <= 9 {
		goto w
	}
	I = aK
x:
	if aJ != 0 {
		goto y
	}
	aR = I
z:
	aS = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aR - aS
	return aS
q:
	if J == 0 {
		goto b
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
	default:
		goto b
	case 6:
		goto C
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if an == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bg == 0 {
		goto D
	}
E:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if bw < 0 {
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bx == 10 {
		goto F
	}
	d = l1
G:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	if bz != 3 {
		goto c
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bA != 9 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, _consts[3]))
	bC = *(*int32)(unsafe.Add(a, _consts[4]))
	p = Fn11504(m, d, 8701267, bB, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if p != 0 {
		goto H
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4465(m, bQ, l0, 7, 9176515, 0, 8975566, 587)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	return 0
A:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ah = 0
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a7&4 != 0 {
		goto I
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+(bb|n)<<2)))
	if ak == -1 {
		A = ah
		goto d
	}
	al = ak
J:
	o = al + aj
	bc = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bc != n {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if bd != 0 {
		goto h
	}
	B = o
i:
	if B != 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4465(m, be, l0, 0, 9186218, 8920922, 8975566, 514)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	return 0
C:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if c == 0 {
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aV == 36 {
		goto K
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u != 0 {
		goto L
	}
	ag = c
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4465(m, a5, l0, 0, 9186218, ag+16, 8975566, 502)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	return 0
B:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if K == 0 {
		goto b
	}
	Fn9438(m, K)
	a = m.M
	aU = m.ExcPending
	if aU == 0 {
		return 1
	}
a:
	return 0
K:
	i = c + 17
j:
	f = i + 1
	r = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	L = r & 255
	if L == 32 {
		i = f
		goto j
	}
	if 4294967290 < uint32(r-14) {
		i = f
		goto j
	}
	N = 1
	switch L - 43 {
	case 0:
		O = N
		goto k
	default:
	case 2:
		goto N
	}
	P = f - 1
	Q = r
	R = N
O:
	S = 0
	T = Q - 48
	if uint32(T) <= 9 {
		goto P
	}
	t = S
Q:
	if R != 0 {
		goto R
	}
	Z = t
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Z
	return 1
k:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	P = f
	Q = aW
	R = O
	goto O
N:
	O = 0
	goto k
P:
	s = P + 1
	U = T
	V = S
T:
	W = 10
	X = V*W - U
	aX = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	Y = aX - 48
	if uint32(Y) < uint32(W) {
		s = s + 1
		U = Y
		V = X
		goto T
	}
	t = X
	goto Q
R:
	Z = 0 - t
	goto S
L:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aa == 0 {
		goto U
	}
	v = aa
V:
	w = *(*int32)(unsafe.Add(a, uint32(u)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(w+(a0|v)<<2)))
	if ab == -1 {
		goto W
	}
	x = ab + w
	ac = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if ac == c {
		z = x
		goto l
	}
	j = x
	k = ac
X:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if a1 != v {
		goto e
	}
	if k == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ad != a2 {
		goto e
	}
	a3 = Fn27942(m, k+16, c+16, ad)
	a = m.M
	if a3 == 0 {
		z = j
		goto l
	}
e:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ae == -1 {
		goto Y
	}
	y = ae + w
	af = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if af != c {
		j = y
		k = af
		goto X
	}
	z = y
l:
	l = z
m:
	if l != 0 {
		goto t
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ag = a4
	goto M
U:
	aY = Fn11765(m, c)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = aZ
	goto V
W:
	l = 0
	goto m
Y:
	l = 0
	goto m
d:
	B = A
	goto i
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(n) < uint32(a8) {
		goto Z
	}
aa:
	B = 0
	goto i
Z:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ai = a9 + n<<4
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+8)))
	if ba != 0 {
		A = ai
		goto d
	}
	goto aa
ab:
	A = ah
	goto d
h:
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if am != -1 {
		al = am
		goto J
	}
	goto ab
D:
	bh = *(*int32)(unsafe.Add(a, uint32(an)+24))
	bi = Fn9493(m, bh, 4)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bi
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+24))
	bm = Fn9493(m, bl, 4)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bm
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+24))
	bq = Fn9493(m, bp, 4)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bq
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+24))
	bu = Fn9493(m, bt, 4)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu
	goto E
F:
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = by + 8
	goto G
c:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	if bT == 0 {
		goto n
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch av - 1 {
	case 0:
		goto n
	case 1, 2:
		goto ac
	default:
	case 5:
		goto ad
	}
	Fn11638(m, d)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
ad:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aA = 2
	aB = b3 << (uint(aA) % 32)
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(aB+b4))) = b5 + 16
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	*(*int32)(unsafe.Add(a, uint32(b6+aB))) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b9+ca<<(uint(aA)%32)))) = 0
o:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(cc+cd<<2))) = 0
	if cb != 3 {
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(ce+cf<<2))) = aC
	return aC
p:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = au
	goto c
ae:
	bS = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	au = 6
	goto p
H:
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if bE == 22760752 {
		goto af
	}
	F = Fn9252(m, p, -1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if F == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if bP&64 != 0 {
		goto ag
	}
	at = 262
ah:
	au = at
	goto p
af:
	bF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ao == 0 {
		goto ai
	}
	C = ao
aj:
	D = *(*int32)(unsafe.Add(a, uint32(bF)+24))
	aq = 8
	*(*int32)(unsafe.Add(a, uint32(C))) = int32(uint32((D^base.I32_rotr(D, int32(16)))&-16711936)>>(uint(aq)%32)) ^ base.I32_rotr(D, aq)
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	E = 2
	ar = bH << (uint(E) % 32)
	bI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(ar+bI))) = 4
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	as = 1
	*(*int32)(unsafe.Add(a, uint32(bJ+bK<<(uint(E)%32)))) = as
	bL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bL+ar))) = C
	bM = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(bM+bN<<(uint(E)%32)))) = 26
	return as
ai:
	ap = Fn9493(m, 1, 4)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ap
	C = ap
	goto aj
ag:
	at = 6
	goto ah
ac:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ay = bX << 2
	bY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(ay+bY))) = 1
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if av == 3 {
		goto ak
	}
	az = 8772134
al:
	*(*int32)(unsafe.Add(a, uint32(bZ+ay))) = az
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b0+b1<<2))) = 0
	goto o
n:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aw = bU << 2
	bV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(aw+bV))) = ax
	bW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bW+aw))) = ax
	goto o
ak:
	az = 8495938
	goto al
r:
	aD = 116
	goto s
g:
	cn = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	aH = h
	aI = cn
	aJ = aG
	goto v
u:
	aG = 0
	goto g
w:
	H = aH + 1
	aM = aL
	aN = aK
am:
	aO = 10
	aP = aN*aO - aM
	co = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	aQ = co - 48
	if uint32(aQ) < uint32(aO) {
		H = H + 1
		aM = aQ
		aN = aP
		goto am
	}
	I = aP
	goto x
y:
	aR = 0 - I
	goto z
}
func Fn4523(m *base.Module, l0 int32) {
	a := m.M
	var W, q, d, X, w, Y, Z, aa, ab, e, ac, x, ad, ae, af, y int32
	var b, ag, z, ah, ai, v, aj, ak, o, A, al, B, am, an, f, ao int32
	var C, ap, aq, ar, r, as, g, at, D, au, av, aw, ax, h, ay, E int32
	var az, aA, aB, s, aC, i, aD, F, aE, aF, aG, aH, j, aI, G, aJ int32
	var aK, aL, t, aM, k, aN, H, aO, aP, aQ, aR, I, J, c, aS, K int32
	var aT, aU, aV, p, L, aW, N, aX, aY, l, aZ, O, a0, a1, a2, u int32
	var a3, n, a4, P, a5, a6, a7, a8, Q int32
	var R, S, T, U, V int64
	_, _ = aj, aU
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if W != 0 {
		goto n
	}
o:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if y != 0 {
		goto p
	}
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if J != 0 {
		goto r
	}
s:
	return
n:
	q = l0 + 28
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if d == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	w = X - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w == 0 {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Z&-1008 != 0 {
		goto c
	}
	Fn11207(m, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	Fn9622(m, q)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if e == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	x = ac - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x == 0 {
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ae&-1008 != 0 {
		goto d
	}
	Fn11207(m, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	R = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(q))) = R
	goto o
t:
	Fn11591(m, d)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		goto c
	}
a:
	return
u:
	Fn11591(m, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto d
p:
	b = y
v:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ag
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z != 0 {
		goto w
	}
x:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if A&64 != 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	B = al - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	if B != 0 {
		goto e
	}
	if A&128 != 0 {
		goto y
	}
	Fn9438(m, o)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if an != 0 {
		goto z
	}
A:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ax != 0 {
		goto B
	}
C:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aH != 0 {
		goto D
	}
E:
	Fn9438(m, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if I != 0 {
		b = I
		goto v
	}
	goto q
w:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = 0
	aj = Fn20095(m, z, ah+16, ai, 1, b, v, v, v)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto x
y:
	Fn27978(m, o)
	a = m.M
	goto e
z:
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	C = ao - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C == 0 {
		goto F
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aq&-1008 != 0 {
		goto f
	}
	Fn11207(m, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
f:
	r = b + 12
	Fn9622(m, r)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if g == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	D = at - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D == 0 {
		goto G
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if av&-1008 != 0 {
		goto g
	}
	Fn11207(m, g)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 0
	S = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(r))) = S
	goto A
F:
	Fn11591(m, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto f
G:
	Fn11591(m, g)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto g
B:
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if h == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	E = ay - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E == 0 {
		goto H
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aA&-1008 != 0 {
		goto h
	}
	Fn11207(m, h)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
h:
	s = b + 32
	Fn9622(m, s)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if i == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	F = aD - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F == 0 {
		goto I
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aF&-1008 != 0 {
		goto i
	}
	Fn11207(m, i)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 0
	T = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(s))) = T
	goto C
H:
	Fn11591(m, h)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto h
I:
	Fn11591(m, i)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto i
D:
	j = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if j == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	G = aI - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G == 0 {
		goto J
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aK&-1008 != 0 {
		goto j
	}
	Fn11207(m, j)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
j:
	t = b + 52
	Fn9622(m, t)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if k == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	H = aN - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H == 0 {
		goto K
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aP&-1008 != 0 {
		goto k
	}
	Fn11207(m, k)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	U = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(t))) = U
	goto E
J:
	Fn11591(m, j)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto j
K:
	Fn11591(m, k)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto k
r:
	c = J
L:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aS
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if K != 0 {
		goto M
	}
N:
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if L&64 != 0 {
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	N = aW - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	if N != 0 {
		goto l
	}
	if L&128 != 0 {
		goto O
	}
	Fn9438(m, p)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
l:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aY != 0 {
		goto P
	}
Q:
	Fn9438(m, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Q != 0 {
		c = Q
		goto L
	}
	goto s
M:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = Fn20112(m, K, aT+16, c, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto N
O:
	Fn27978(m, p)
	a = m.M
	goto l
P:
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if l == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	O = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O == 0 {
		goto R
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if a1&-1008 != 0 {
		goto m
	}
	Fn11207(m, l)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
m:
	u = c + 8
	Fn9622(m, u)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if n == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	P = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P == 0 {
		goto S
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if a6&-1008 != 0 {
		goto b
	}
	Fn11207(m, n)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 0
	V = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(u))) = V
	goto Q
R:
	Fn11591(m, l)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto m
S:
	Fn11591(m, n)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4753(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ak, b, al, am, an, D, ao, ap, c, E, aq, F, ar, as, at, au int32
	var av, G, aw, ax, n, H, I, J, ay, az, K, aA, aB, o, d, aC int32
	var aD, p, q, r, L, N, O, s, P, t, aE, Q, aF, aG, u, v int32
	var aH, R, w, S, h, i, aI, T, aJ, aK, U, x, V, y, j, W int32
	var aL, aM, aN, aO, aP, aQ, aR, z, e, f, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, X, a3, a4, a5, Y, a6, a7, a8, a9, k, A int32
	var Z, aa, ba, bb, B, ab, bc, bd, be, bf, bg, g, C, ac, ad, ae int32
	var l, bh, af, bi, bj, bk, bl, ag, ah, ai, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, aj, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = ar, aw, ay, aA, aE, aF, aQ, a1, a8, be, bp, bB, bE, bK
	ak = m.G0
	b = ak - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 76
	am = Fn9560(m, al, 9051863, b - -64)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == -1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	c = D - ap
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E == 0 {
		goto n
	}
	at = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if at != 1 {
		goto e
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(E)+228)))
	if au&128 != 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, _consts[56]))
	G = 0
	aw = Fn10001(m, av, G, 8402212, G)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
a:
	return
n:
	aq = *(*int32)(unsafe.Add(a, _consts[57]))
	F = 0
	ar = Fn10001(m, aq, F, 8490495, F)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
e:
	*(*int64)(unsafe.Add(a, _consts[58])) = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = 0
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(n)+228)))
	if H&128 != 0 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if o != aC {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = 0
	if o == p {
		t = p
		goto g
	}
	q = d + 16
	r = aD
	L = o
p:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if N == O {
		goto q
	}
	t = N - O
g:
	if t != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
o:
	I = *(*int32)(unsafe.Add(a, _consts[56]))
	if H&64 != 0 {
		goto r
	}
	K = 0
	aA = Fn10001(m, I, K, 8778963, K)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
r:
	J = 0
	ay = Fn10001(m, I, J, 8778609, J)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
f:
	aE = 25545380
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Q == 0 {
		goto s
	}
	u = Q
t:
	v = *(*int32)(unsafe.Add(a, _consts[60]))
	aH = *(*int32)(unsafe.Add(a, _consts[61]))
	R = *(*int32)(unsafe.Add(a, uint32(v+(aH|u)<<2)))
	if R == -1 {
		goto u
	}
	w = R + v
	S = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if S == d {
		y = w
		goto h
	}
	h = w
	i = S
v:
	aI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aI != u {
		goto d
	}
	if i == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if T != aJ {
		goto d
	}
	aK = Fn27942(m, i+16, d+16, T)
	a = m.M
	if aK == 0 {
		y = h
		goto h
	}
d:
	U = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if U == -1 {
		goto w
	}
	x = U + v
	V = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if V != d {
		h = x
		i = V
		goto v
	}
	y = x
h:
	j = y
i:
	if j != 0 {
		goto x
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = z + 16
	f = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aS = Fn27941(m, e, 47, f)
	a = m.M
	if aS != 0 {
		goto c
	}
	aT = Fn27941(m, e, 92, f)
	a = m.M
	if aT != 0 {
		goto c
	}
	aU = Fn27941(m, e, 58, f)
	a = m.M
	if aU != 0 {
		goto c
	}
	aV = Fn27941(m, e, 59, f)
	a = m.M
	if aV != 0 {
		goto c
	}
	aW = Fn27941(m, e, 10, f)
	a = m.M
	if aW != 0 {
		goto c
	}
	aX = Fn27941(m, e, 13, f)
	a = m.M
	if aX == 0 {
		goto j
	}
c:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aZ
	a0 = *(*int32)(unsafe.Add(a, _consts[56]))
	a1 = Fn10001(m, a0, 0, 9283193, b+32)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
q:
	s = 1
	P = L - s
	if P != 0 {
		q = q + s
		r = r + s
		L = P
		goto p
	}
	t = p
	goto g
j:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+229)))
	if a3&1 == 0 {
		k = X
		goto k
	}
	a4 = Fn4880(m, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4 != -1 {
		k = Y
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a6
	a7 = *(*int32)(unsafe.Add(a, _consts[62]))
	a8 = Fn10001(m, a7, 0, 8787063, b+16)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
s:
	aF = Fn11765(m, d)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = aG
	goto t
u:
	j = 0
	goto i
w:
	j = 0
	goto i
x:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	aL = Fn4890(m, W)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(W)))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	aP = *(*int32)(unsafe.Add(a, _consts[62]))
	aQ = Fn10001(m, aP, 0, 8538018, b+48)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
k:
	A = 0
	Z = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if Z == A {
		g = k
		C = A
		goto l
	}
	aa = 25545380
	ba = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bb = Fn11250(m, aa, ba, Z)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = 0
	if bb == ab {
		g = B
		C = ab
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(B)+16))
	be = Fn11310(m, aa, bc, bd)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	g = bg
	C = 1
l:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ae
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(g)+228)))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if bi != 0 {
		goto y
	}
	ag = A
	ah = af
z:
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ag
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+228)))
	bn = bm & 65534
	*(*uint16)(unsafe.Add(a, uint32(ai)+228)) = uint16(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	bp = Fn4818(m, bo, b+72)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if br != 0 {
		goto A
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	bK = Fn11283(m, 25545380, bJ, b+80)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if l != 0 {
		goto B
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
y:
	bj = Fn9495(m, ad+16, ae)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = bj
	ah = bl
	goto z
A:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	Fn9438(m, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = l
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bw)+16)) = ac
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+228)))
	by = bx&65534 | bh&1
	*(*uint16)(unsafe.Add(a, uint32(aj)+228)) = uint16(by)
	bz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	bA = *(*int32)(unsafe.Add(a, _consts[62]))
	bB = Fn10001(m, bA, 0, 8580213, b)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if C != 0 {
		goto C
	}
D:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn9438(m, bG)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
C:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bD
	bE = Fn11290(m, 25545380, l, ac, b+80)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto D
B:
	Fn9438(m, l)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn4828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var X, c, e, i, Y, Z, B, aa, f, s, ab, ac, ad, C, D, ae int32
	var af, j, k, ag, ah, E, ai, l, aj, ak, F, al, am, an, G, ao int32
	var ap, aq, ar, b, as, g, at, au, h, av, n, H, I, t, J, K int32
	var u, aw, L, ax, ay, az, o, aA, N, aB, aC, aD, aE, O, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, P, aO, aP, v, w, aQ, Q, x, R int32
	var p, q, aR, S, aS, aT, T, y, U, z, r, aU, aV, aW, aX, A int32
	var aY, aZ, a0, a1, a2, V, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, W, be, bf, bg, bh, bi, d int32
	_, _, _, _, _, _, _, _, _ = aq, aD, aJ, aN, aO, aY, a1, a9, bc
	X = m.G0
	c = X - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	e = -1
	i = l0 + 16
	Y = Fn8907(m, i)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		d = e
		goto b
	}
	B = Fn9264(m, i, 8990680, 18, c+60, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if B != 0 {
		goto l
	}
	if f == 0 {
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if am&64 != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	G = an - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto c
	}
	Fn9438(m, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
c:
	if l2 != 0 {
		goto e
	}
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if ap&1 == 0 {
		goto e
	}
	if l3&8 == 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	aq = Fn11843(m, l5, 0, 8401679, c+48)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	d = e
b:
	m.G0 = c + 80
	return d
a:
	return 0
l:
	if f != 0 {
		goto m
	}
	s = l0
n:
	ab = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ac = Fn4831(m, B, s+16, ab, l1, l4, l5)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if l == 0 {
		d = e
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if aj&64 != 0 {
		d = e
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	F = ak - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	if F != 0 {
		d = e
		goto b
	}
	Fn9438(m, l)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = e
	goto b
m:
	s = f
	goto n
o:
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+228)))
	if D&128 == 0 {
		goto p
	}
q:
	af = D | 4
	*(*uint16)(unsafe.Add(a, uint32(C)+228)) = uint16(af)
r:
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if k == j {
		d = j
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ag&64 != 0 {
		d = j
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	E = ah - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	if E != 0 {
		d = j
		goto b
	}
	Fn9438(m, k)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = j
	goto b
p:
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if ae&1 != 0 {
		goto r
	}
	goto q
e:
	b = Fn9493(m, 1, 232)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	g = Fn8905(m, i, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if g == 0 {
		goto s
	}
	h = Fn27955(m, g)
	a = m.M
	av = Fn27955(m, g)
	a = m.M
	n = Fn27943(m, g, 47, av+1)
	a = m.M
	if n == 0 {
		goto f
	}
	H = h + g
	I = H - n
	t = Fn27941(m, n, 46, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	if n == t {
		goto t
	}
	u = t
u:
	if u == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H - u
f:
	Fn11252(m, b+36, 112, 3602, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	L = 0
	Fn11252(m, b+124, 4, L, L)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(b)+228)))
	Fn11252(m, b+80, 4, 0, int32(uint32(ay&256)>>8))
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	o = Fn9485(m, h&-8+24)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	N = o + 16
	if h != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(h+N))) = uint8(aB)
	Fn9438(m, g)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 9205232
	aD = Fn9111(m, b+20, 12, 8580213, c+32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = O
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+228)))
	aG = base.B2i32(l1 == O) | aF&65522 | 12
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(aG)
	Fn4829(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b
	aJ = Fn11283(m, 25545332, aI, c - -64)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if l2 != 0 {
		goto x
	}
	if l1 != 0 {
		goto y
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	be = *(*int32)(unsafe.Add(a, uint32(W)+12))
	bf = Fn9495(m, W+16, be)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bf
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bi
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = b
	d = 0
	goto b
s:
	Fn9438(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	d = e
	goto b
t:
	J = 1
	K = Fn27941(m, n+J, 46, I-J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	u = K
	goto u
v:
	base.MemoryCopy(m, N, g, h)
	goto w
x:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+228)))
	aM = aL | 192
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(aM)
	goto g
y:
	aN = 25545380
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P == 0 {
		goto z
	}
	v = P
A:
	w = *(*int32)(unsafe.Add(a, _consts[60]))
	aQ = *(*int32)(unsafe.Add(a, _consts[61]))
	Q = *(*int32)(unsafe.Add(a, uint32(w+(aQ|v)<<2)))
	if Q == -1 {
		goto B
	}
	x = Q + w
	R = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if R == l1 {
		z = x
		goto h
	}
	p = x
	q = R
C:
	aR = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aR != v {
		goto d
	}
	if q == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if S != aS {
		goto d
	}
	aT = Fn27942(m, q+16, l1+16, S)
	a = m.M
	if aT == 0 {
		z = p
		goto h
	}
d:
	T = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if T == -1 {
		goto D
	}
	y = T + w
	U = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if U != l1 {
		p = y
		q = U
		goto C
	}
	z = y
h:
	r = z
i:
	if r == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	aV = Fn4890(m, aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	A = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1 + A
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aX + A
	aY = Fn11843(m, l5, 4096, 8778708, c+A)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	a1 = Fn11308(m, 25545332, a0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	d = e
	goto b
j:
	V = l1 + 16
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a4 = Fn9495(m, V, a3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b
	a7 = Fn11283(m, 25545380, l1, c - -64)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		goto g
	}
	if l3&8 != 0 {
		goto E
	}
k:
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	bc = Fn11308(m, 25545332, bb)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	d = e
	goto b
z:
	aO = Fn11765(m, l1)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = aP
	goto A
B:
	r = 0
	goto i
D:
	r = 0
	goto i
E:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	a9 = Fn11843(m, l5, 0, 8796820, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn7579(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, c, b, g, e, i, q, W, X, r, Y, f, Z, aa, ab, s int32
	var ac, ad, ae, af, ag, ah, t, ai, aj, ak, al, u, am, an, v, w int32
	var x, y, ao, ap, aq, ar, z, A, B, C, D, as, at, au, av, E int32
	var F, G, H, h, j, aw, l, n, o, ax, k, ay, I, az, aA, aB int32
	var J, aC, aD, K, aE, aF, aG, aH, aI, L, N, O, P, Q, aJ, aK int32
	var aL, aM, R, S, T, U, V, aN, aO, aP, d int32
	_, _, _, _ = as, az, aJ, aN
	p = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	g = p
	e = p
c:
	if g&1 == 0 {
		goto d
	}
	i = 0
f:
	q = Fn9241(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if q == -1 {
		d = e
		goto b
	}
	if q != 255 {
		goto g
	}
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	Fn8924(m, 0, 2, 8604512, c+-48)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	r = Fn9241(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	switch r + 1 {
	case 0, 218, 219:
		d = e
		goto b
	default:
	case 193, 194, 195, 196, 198, 199, 200, 202, 203, 204, 206, 207, 208:
		goto h
	case 225, 226, 227, 228, 229, 230, 231, 232, 233, 234, 235, 236, 237, 238, 239, 240:
		goto i
	case 256:
		goto d
	}
	aL = Fn9235(m, l0, c+-32, 2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	S = 8
	if 2 <= uint32(aL) {
		goto j
	}
	T = 0
k:
	U = T & 65535
	if uint32(U) < 2 {
		d = e
		goto b
	}
	V = 1
	aN = Fn9248(m, l0, U-2, V)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	g = V
	goto c
b:
	m.G0 = b - -64
	return d
l:
	Fn9438(m, j)
	a = m.M
	aP = m.ExcPending
	if aP == 0 {
		d = e
		goto b
	}
a:
	return 0
g:
	i = i + 1
	goto f
i:
	if l1 != 0 {
		goto m
	}
	aH = Fn9235(m, l0, c+-32, 2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	N = 8
	if 2 <= uint32(aH) {
		goto n
	}
	O = 0
o:
	P = O & 65535
	if uint32(P) < 2 {
		d = e
		goto b
	}
	Q = 1
	aJ = Fn9248(m, l0, P-2, Q)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	g = Q
	goto c
h:
	if e == 0 {
		goto p
	}
	aq = Fn9235(m, l0, c+-32, 2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	A = 8
	if 2 <= uint32(aq) {
		goto q
	}
	B = 0
r:
	C = B & 65535
	if uint32(C) < 2 {
		d = e
		goto b
	}
	D = 1
	as = Fn9248(m, l0, C-2, D)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	g = D
	goto c
p:
	f = Fn9493(m, 1, 24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn9235(m, l0, c+-32, 2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	ac = Fn9241(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ac
	ae = Fn9235(m, l0, c+-32, 2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if 2 <= uint32(ae) {
		goto s
	}
	t = 0
t:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t
	ai = Fn9235(m, l0, c+-32, 2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if 2 <= uint32(ai) {
		goto u
	}
	u = 0
v:
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	am = Fn9241(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = am
	if l1 == 0 {
		d = f
		goto b
	}
	v = 8
	if 2 <= uint32(aa) {
		goto w
	}
	w = 0
x:
	x = w & 65535
	if uint32(x) < 8 {
		d = f
		goto b
	}
	y = 1
	ao = Fn9248(m, l0, x-8, y)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		g = y
		e = f
		goto c
	}
	d = f
	goto b
s:
	t = ag | ah<<8
	goto t
u:
	u = ak | al<<8
	goto v
w:
	w = s<<(uint(v)%32) | int32(uint32(s)>>(uint(v)%32))
	goto x
q:
	B = z<<(uint(A)%32) | int32(uint32(z)>>(uint(A)%32))
	goto r
m:
	au = Fn9235(m, l0, c+-2, 2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+62)))
	F = 8
	if 2 <= uint32(au) {
		goto y
	}
	G = 0
z:
	H = G & 65535
	if uint32(H) < 2 {
		d = e
		goto b
	}
	h = H - 2
	j = Fn9485(m, h)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	l = 0
	n = j
A:
	o = Fn9235(m, l0, n, h-l)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	k = o + l
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if uint32(ay) <= uint32(o) {
		goto e
	}
	if k == h {
		goto e
	}
	I = 0
B:
	if I != h {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r - 224
	az = Fn9111(m, c+-32, 16, 8949699, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = c + -32
	aC = Fn27955(m, J)
	a = m.M
	aD = Fn11250(m, aB, J, aC)
	a = m.M
	if aD == 0 {
		goto C
	}
D:
	Fn9438(m, j)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	g = 1
	goto c
y:
	G = E<<(uint(F)%32) | int32(uint32(E)>>(uint(F)%32))
	goto z
e:
	if uint32(k) < uint32(h) {
		l = k
		n = n + o
		goto A
	}
	I = k
	goto B
C:
	K = c + -32
	aE = Fn27955(m, K)
	a = m.M
	Fn9578(m, l1, K, aE, j, h)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto D
n:
	O = L<<(uint(N)%32) | int32(uint32(L)>>(uint(N)%32))
	goto o
j:
	T = R<<(uint(S)%32) | int32(uint32(R)>>(uint(S)%32))
	goto k
}
func Fn8642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, F, e, G, H, I, J, f, K, L, N, O, P, Q, g, R int32
	var h, S, i, T, U, j, V, W, X, Y, Z, k, aa, ab, ac, ad int32
	var ae, l, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, d, n, aq int32
	var c, ar, as, o, at, p, q, au, av, aw, ax, ay, az, aA, r, s int32
	var aB, aC, aD, aE, t, aF, u, aG, v, aH, aI, aJ, aK, aL, w, x int32
	var y, aM, aN, aO, aP, z, aQ, A, aR, B, aS, aT, C, aU, aV, D int32
	var aW, aX, aY, b, aZ int32
	_ = aX
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < 0 {
		goto f
	}
	switch l1 {
	case 0, 11, 12, 21, 203, 204, 205, 206, 207, 208:
		goto g
	case 1, 35, 202:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4, 5:
		goto c
	default:
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 32:
		goto n
	case 34:
		goto o
	case 37:
		goto p
	case 43:
		goto q
	case 201:
		goto r
	case 210:
		goto s
	case 211:
		goto t
	}
u:
	b = 1
a:
	aZ = m.G0
	m.G0 = aZ + 32
	return b
f:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = 0
	goto a
o:
	if l2 == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	D = *(*int32)(unsafe.Add(a, uint32(aV)+24))
	if D == 0 {
		goto c
	}
	aW = Fn27955(m, l2)
	a = m.M
	aX = Fn11310(m, D, l2, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	goto c
n:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	C = *(*int32)(unsafe.Add(a, uint32(aT)+24))
	if C == 0 {
		goto c
	}
	Fn11315(m, C)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	b = 0
	goto a
p:
	if l2 == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aQ == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aR | 4194304
	b = 0
	goto a
t:
	if l2 != 0 {
		goto v
	}
	w = 0
w:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if y != 0 {
		goto x
	}
	z = x
y:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = w
	b = 0
	goto a
s:
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(v) < 65537 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	*(*int32)(unsafe.Add(a, uint32(aH)+48)) = v
	b = 0
	goto a
m:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 4 < uint32(u) {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	*(*int32)(unsafe.Add(a, uint32(aG)+40)) = u
	b = 0
	goto a
i:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	*(*int32)(unsafe.Add(a, uint32(aF)+40)) = 3
	b = 0
	goto a
z:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	ay = *(*int32)(unsafe.Add(a, _consts[63]))
	az = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, l2, ax)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	s = *(*int32)(unsafe.Add(a, uint32(r)+44))
	if s != 0 {
		goto A
	}
	t = r
B:
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = az
	b = 0
	goto a
k:
	if l2 != 0 {
		goto C
	}
D:
	p = 0
E:
	if p != 0 {
		goto z
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	au = *(*int32)(unsafe.Add(a, uint32(q)+556))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	m.T0[av].(func(*base.Module, int32, int32, int32, int32))(m, q, 2019, 9209277, 8482942)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto u
j:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	af = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	ai = *(*int32)(unsafe.Add(a, _consts[64]))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, af, ag<<2+4, ah)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aj
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	an = *(*int32)(unsafe.Add(a, _consts[63]))
	ao = m.T0[an].(func(*base.Module, int32, int32) int32)(m, l2, am)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n + 1
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(aq+n<<2))) = ao
	b = 0
	goto a
q:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	j = *(*int32)(unsafe.Add(a, uint32(U)+56))
	if j != 0 {
		goto F
	}
G:
	if l2 != 0 {
		goto H
	}
I:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+56)) = k
	b = k
	goto a
l:
	if l2 == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	if R == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = S | 128
	b = 0
	goto a
r:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(P)+52)) = uint8(base.B2i32(Q != g))
	b = g
	goto a
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = *(*int32)(unsafe.Add(a, uint32(K)+40))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, f, l1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	b = N
	goto a
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+96))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, e, l1, l2)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		b = I
		goto a
	}
b:
	return 0
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = T & -129
	b = 0
	goto a
F:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	W = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[W].(func(*base.Module, int32, int32))(m, j, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto G
J:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	ab = *(*int32)(unsafe.Add(a, _consts[63]))
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, l2, aa)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	*(*int32)(unsafe.Add(a, uint32(ae)+56)) = ac
	b = 0
	goto a
H:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if Y != 0 {
		goto J
	}
	goto I
C:
	c = 23109536
K:
	ar = *(*int32)(unsafe.Add(a, uint32(c+4)))
	as = Fn27944(m, ar, l2)
	a = m.M
	if as == 0 {
		goto L
	}
	o = c + 28
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if at != 0 {
		c = o
		goto K
	}
	goto D
L:
	p = c
	goto E
A:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	aC = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[aC].(func(*base.Module, int32, int32))(m, s, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	t = aE
	goto B
v:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	aJ = *(*int32)(unsafe.Add(a, _consts[63]))
	aK = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, l2, aI)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	w = aK
	goto w
x:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	aN = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[aN].(func(*base.Module, int32, int32))(m, y, aM)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	z = aP
	goto y
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aS & -4194305
	b = 0
	goto a
}
func Fn8878(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, o, D, s, V, W, X, b, E, Y, Z, f, F, G, H, g int32
	var I, t, aa, ab, J, ac, ad, K, ae, af, u, L, v, N, h, i int32
	var O, w, d, p, q, x, c, ag, ah, P, Q, y, z, ai, aj, ak int32
	var al, j, r, A, B, R, C, S, am, an, ao, e, ap, T, aq, k int32
	var ar, as, at, au, l, av, aw, ax, ay, n int64
	U = m.G0
	o = U - 16
	m.G0 = o
	D = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	b = *(*int32)(unsafe.Add(a, uint32(s)))
	E = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Y = Fn8872(m, l1, s, V, W, X, l0+692, b, E, 4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		k = D
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f == 0 {
		goto i
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(F)
	if f == 1 {
		goto j
	}
	G = 1
	H = b + G
	g = f - G
	I = 255
	if F&I == I {
		goto k
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if uint32(w) <= 250 {
		goto l
	}
	switch w - 251 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
	}
	if uint32(g) < 9 {
		goto p
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+2))
	l = au
	d = b + 10
d:
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = l
	p = 935
	q = b - d + f
	if q == 0 {
		e = p
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(x) <= 250 {
		goto q
	}
	switch x - 251 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	if uint32(q) < 9 {
		e = p
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(d)+1))
	n = ay
	c = d + 9
e:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = n
	if uint32(f) < uint32(c-b+4) {
		goto u
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+32)) = uint16(ag)
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+34)) = uint16(ah)
	P = c + 4
	Q = P - b
	if uint32(f) <= uint32(Q) {
		goto h
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if uint32(y) <= 250 {
		j = y
		r = c + 5
		goto g
	}
	z = f - Q
	switch y - 251 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
	if uint32(z) < 9 {
		goto y
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+5))
	j = al
	r = c + 13
g:
	switch j + 2 {
	case 0:
		e = 950
		goto a
	default:
		A = j
		B = r
	case 2:
		goto h
	}
z:
	R = b + E - B
	if uint32(A) < uint32(R) {
		goto A
	}
	C = R
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = C
	S = 0
	am = *(*int32)(unsafe.Add(a, _consts[66]))
	an = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, B, C, S)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = an
	k = S
c:
	m.G0 = o + 16
	return k
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	Fn8924(m, 0, 2, 9228565, o)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	T = 0
	Fn8924(m, T, 2, 8906462, T)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	k = D
	goto c
i:
	e = 910
	goto a
j:
	e = 915
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+564)) = 2000
	t = 0
	aa = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(l1)+557)) = aa
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	*(*uint8)(unsafe.Add(a, uint32(l1)+561)) = uint8(ab)
	J = l1 + 44
	if uint32(g) < 3 {
		i = t
		goto f
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	*(*int32)(unsafe.Add(a, uint32(l1)+564)) = ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if ad != 35 {
		goto C
	}
	if uint32(g) < 8 {
		i = t
		goto f
	}
	K = l1 + 557
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*uint8)(unsafe.Add(a, uint32(K)+4)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(K))) = af
	u = b + 9
D:
	L = 0
	v = H - u + g
	if v == L {
		i = L
		goto f
	}
	N = 512
	if N <= v {
		goto E
	}
	h = v
F:
	if h == 0 {
		i = h
		goto f
	}
	base.MemoryCopy(m, J, u, h)
	i = h
f:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+562)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(i+J))) = uint8(O)
	k = t
	goto c
C:
	u = b + 3
	goto D
E:
	h = N
	goto F
l:
	l = base.I64_extend_i32_u(w)
	d = b + 2
	goto d
o:
	if uint32(g) < 4 {
		goto G
	}
	as = int64(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	at = int64(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	l = as | at<<16
	d = b + 5
	goto d
n:
	if uint32(g) < 3 {
		goto H
	}
	ar = int64(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	l = ar
	d = b + 4
	goto d
m:
	l = 4294967295
	d = b + 2
	goto d
H:
	e = 929
	goto a
G:
	e = 929
	goto a
p:
	e = 929
	goto a
q:
	n = base.I64_extend_i32_u(x)
	c = d + 1
	goto e
t:
	if uint32(q) < 4 {
		e = p
		goto a
	}
	aw = int64(*(*uint16)(unsafe.Add(a, uint32(d)+1)))
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	n = aw | ax<<16
	c = d + 4
	goto e
s:
	if uint32(q) < 3 {
		e = p
		goto a
	}
	av = int64(*(*uint16)(unsafe.Add(a, uint32(d)+1)))
	n = av
	c = d + 3
	goto e
r:
	n = 4294967295
	c = d + 1
	goto e
u:
	e = 939
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l1)+36)) = 0
	k = 0
	goto c
v:
	A = -1
	B = c + 5
	goto z
x:
	if uint32(z) < 4 {
		goto I
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c)+5)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	j = aj | ak<<16
	r = c + 8
	goto g
w:
	if !(uint32(z) < 3) {
		ai = int32(*(*uint16)(unsafe.Add(a, uint32(c)+5)))
		j = ai
		r = c + 7
		goto g
	}
	e = 950
	goto a
I:
	e = 950
	goto a
y:
	e = 950
	goto a
A:
	C = A
	goto B
}
func Fn9868(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, av, g, aw, ax, ay, o, w, N, p, h, az, O, aA, aB, aC int32
	var x, aD, P, aE, aF, aG, aH, Q, aI, aJ, aK, k, R, y, aL, aM int32
	var aN, z, A, q, b, aO, aP, B, S, aQ, d, T, U, aR, aS, r int32
	var V, aT, W, aU, aV, aW, aX, aY, X, aZ, Y, Z, aa, a0, ab, ac int32
	var a1, a2, a3, ad, c, a4, a5, ae, a6, i, a7, af, l, C, s, a8 int32
	var D, E, j, ag, F, ah, G, ai, H, aj, ak, al, I, a9, am, J int32
	var an, ao, t, ba, f, bb, bc, bd, be, bf, u, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, ap, bu, aq, bv, bw, bx, by int32
	var bz, bA, bB, ar, as, bC, n int32
	var e, at, K, au, bD, L float64
	_, _, _, _, _, _, _ = aU, bc, be, bh, bk, bn, bA
	v = 0
	av = m.G0
	g = av - 16
	m.G0 = g
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if aw == 1 {
		goto m
	}
n:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ay != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23159960
	n = 1
e:
	m.G0 = g + 16
	return n
m:
	Fn11863(m, 64, 8666612, 0)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		goto n
	}
a:
	return 0
q:
	aL = Fn11256(m, y)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = aL
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aN == 0 {
		goto r
	}
	z = v
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1+12+z<<2)))
	q = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b = q + 8
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if aO == 258 {
		goto t
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if a5 != 0 {
		goto u
	}
v:
	i = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if i != 0 {
		goto w
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = Fn11300(m, bq, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 0 {
		goto c
	}
i:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if bt == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	bu = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = bu - 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	if aq != 0 {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, bv)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
g:
	Fn11796(m, l0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	n = 0
	goto e
o:
	o = v
	w = l1 + 12
	N = v
	p = 1
x:
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	if h == 0 {
		goto y
	}
z:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	x = h + 8
	Fn9866(m, x)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 258 {
		goto A
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	k = base.B2i32(aK == 64) & p
h:
	R = N + 1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(R) < uint32(y) {
		o = h
		w = w + 4
		N = R
		p = k
		goto x
	}
	if k&1 == 0 {
		goto B
	}
	if y != 0 {
		goto q
	}
	goto p
y:
	if o != 0 {
		goto C
	}
D:
	Fn11863(m, 64, 8497081, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto z
C:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if az&65534 == 64 {
		goto E
	}
	O = 4
F:
	aA = *(*int32)(unsafe.Add(a, uint32(o+O)))
	*(*int32)(unsafe.Add(a, _consts[69])) = aA
	goto D
E:
	O = 20
	goto F
A:
	P = h + 12
	Fn9866(m, P)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if aF != 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	if aH != 64 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 0 {
		k = p
		goto h
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if aI == 64 {
		k = p
		goto h
	}
j:
	k = 0
	goto h
B:
	n = 0
	goto e
r:
	n = 1
	goto e
G:
	n = ar
	goto e
c:
	ar = 1
	as = z + ar
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(as) < uint32(bC) {
		z = as
		goto s
	}
	goto G
H:
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bA = Fn11302(m, by, bz, b)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto c
t:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if aP == 7 {
		goto I
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Z == 10 {
		goto J
	}
	ab = b
	ac = Z
K:
	switch ac&255 - 2 {
	case 0:
		goto L
	case 1:
		goto M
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
	case 8, 9, 13, 15:
		goto T
	case 10:
		goto U
	case 11:
		goto V
	case 12:
		goto W
	case 14:
		goto X
	case 16:
		goto Y
	case 17:
		goto Z
	default:
		ad = 8710061
	}
aa:
	c = ad
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	Fn11865(m, 64, 8681204, g)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if S == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)+16))
	d = aQ
	T = 0
	U = S
ab:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if aR&4 != 0 {
		goto ac
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+20))
	r = aS
	V = d + 24
ad:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aT == 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		goto ae
	}
	aW = Fn11300(m, W, d)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto g
	}
af:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aY == 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	aZ = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aZ + 1
k:
	Y = U - 1
	if Y != 0 {
		d = V
		T = r
		U = Y
		goto ab
	}
	goto c
ac:
	r = T
	V = d + 16
	goto ad
ae:
	aU = Fn11285(m, W, r, d)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto af
Y:
	ad = 8704188
	goto aa
M:
	c = 8779819
	goto b
L:
	c = 8799752
	goto b
T:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	c = 8493834
	goto b
X:
	c = 8894789
	goto b
W:
	c = 8890053
	goto b
Q:
	c = 8414624
	goto b
V:
	c = 8837936
	goto b
U:
	c = 8838188
	goto b
S:
	c = 8868385
	goto b
P:
	c = 8757634
	goto b
O:
	c = 8493975
	goto b
N:
	c = 8459706
	goto b
R:
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	c = a3 + 16
	goto b
J:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	ab = aa + 8
	ac = a0
	goto K
u:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = a6 + 1
	goto v
w:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	switch a7 - 1 {
	case 0:
		goto i
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto H
	case 4:
		goto ai
	case 5:
		goto aj
	default:
	}
	Fn11865(m, 64, 8810432, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	bn = Fn11302(m, bm, 1, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto c
ag:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = Fn11302(m, bj, 0, b)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto c
ai:
	e = *(*float64)(unsafe.Add(a, uint32(i)+8))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(e)<<1) {
		goto ak
	}
	if base.F64_lt(e, float64(-2.147483648e+09))|base.F64_gt(e, float64(2.147483647e+09)) != 0 {
		goto al
	}
	u = base.I32_trunc_sat_f64_s(e)
	L = e
l:
	if base.F64_ne(L, base.F64_convert_i32_s(u)) != 0 {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	bh = Fn11302(m, bg, u, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto c
aj:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(i)+8))
	C = int32(*(*int8)(unsafe.Add(a, uint32(l)+16)))
	if 57 < C {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if C <= 47 {
		goto am
	}
an:
	D = l + 16
	E = g + 12
	j = 0
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	F = base.B2i32(ag == 45)
	ah = D + F
	G = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	if base.B2i32(G == 48)&base.B2i32(2 <= uint32(s)) != 0 {
		f = j
		goto d
	}
	ai = s - F
	if 10 < ai {
		f = j
		goto d
	}
	if base.B2i32(ai == 10)&base.B2i32(51 <= G) != 0 {
		f = j
		goto d
	}
	H = G - 48
	*(*int32)(unsafe.Add(a, uint32(E))) = H
	if ag == 45 {
		goto ao
	}
	aj = 1
ap:
	if s != aj {
		goto aq
	}
	t = H
ar:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ba == 45 {
		goto as
	}
	if t < 0 {
		f = j
		goto d
	}
at:
	f = 1
d:
	if f == 0 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bc = Fn11302(m, af, bb, b)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto c
f:
	be = Fn11285(m, af, l, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto c
am:
	if C != 45 {
		goto f
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if uint32((a8-58)&255) < 246 {
		goto f
	}
	goto an
ao:
	aj = 2
	goto ap
aq:
	ak = F ^ -1 + s
	al = H
	I = ah + 1
au:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	am = (a9 - 48) & 255
	if 9 < uint32(am) {
		f = j
		goto d
	}
	J = al*10 + am
	*(*int32)(unsafe.Add(a, uint32(E))) = J
	an = 1
	ao = ak - an
	if ao != 0 {
		ak = ao
		al = J
		I = I + an
		goto au
	}
	t = J
	goto ar
as:
	if t-1 < 0 {
		f = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0 - t
	goto at
ak:
	u = 0
	L = e
	goto l
al:
	at = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), at)), e)
	if base.F64_lt(K, float64(0)) != 0 {
		goto av
	}
	au = K
aw:
	bD = *(*float64)(unsafe.Add(a, uint32(i)+8))
	u = base.I32_trunc_sat_f64_u(au)
	L = bD
	goto l
av:
	au = base.F64_add(base.F64_ceil(K), at)
	goto aw
}
func Fn9927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, u, v, aq, ar, H, as, I, b, at, au, av, J, K, L, aw int32
	var N, ax, O, ay, h, i, w, P, Q, R, x, az, S, aA, aB, T int32
	var aC, n, aD, aE, y, U, d, c, z, o, aF, V, p, e, aG, q int32
	var aH, A, W, r, aI, aJ, X, aK, j, s, B, Y, Z, aa, C, aL int32
	var ab, aM, aN, ac, aO, ad, aP, aQ, D, ae, f, af, k, aR, ag, aS int32
	var l, t, E, ah, ai, aj, F, aT, ak, aU, aV, al, aW, am, aX, aY int32
	var G, an, ao, ap int32
	g = *(*int32)(unsafe.Add(a, _consts[70]))
	u = *(*int32)(unsafe.Add(a, uint32(g)+64))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = u + 1
	v = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(u) < uint32(v) {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = v << 2
	ar = *(*int32)(unsafe.Add(a, uint32(g)+68))
	H = Fn9486(m, ar, v*112)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = H
	I = H
d:
	b = I + u*28
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = -1
	at = 99
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(at)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967295
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(au)
	av = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = av
	if l0 != 0 {
		goto e
	}
f:
	switch l3 {
	case 0, 3:
		goto g
	default:
	}
h:
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(ax)
	if l2 != 0 {
		goto i
	}
	O = 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, _consts[70]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+116))
	*(*int32)(unsafe.Add(a, uint32(h)+116)) = i + 1
	w = *(*int32)(unsafe.Add(a, _consts[72]))
	if uint32(w) <= uint32(i) {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)+124))
	T = aB
l:
	aC = *(*int32)(unsafe.Add(a, _consts[73]))
	n = m.T0[aC].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	y = T + i<<4
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = n
	if (ay|aE)&64 != 0 {
		goto m
	}
	U = 262
n:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = U
	d = n + 16
	c = *(*int32)(unsafe.Add(a, uint32(n)+12))
	z = 0
	if c == z {
		p = z
		goto b
	}
	o = c
o:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(o+(d-1)))))
	if 92 != aF {
		goto p
	}
	p = d + o - 1
b:
	if p == 0 {
		goto q
	}
	e = Fn9485(m, c&-8+24)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	q = e + 16
	if c != 0 {
		goto r
	}
s:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(c+q))) = uint8(aH)
	A = p + 1
	W = A + (d ^ -1)
	if W != 0 {
		goto t
	}
u:
	aK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = *(*int32)(unsafe.Add(a, _consts[70]))
	s = *(*int32)(unsafe.Add(a, uint32(j)+116))
	*(*int32)(unsafe.Add(a, uint32(j)+116)) = s + 1
	B = *(*int32)(unsafe.Add(a, _consts[72]))
	if uint32(B) <= uint32(s) {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)+124))
	ac = aN
w:
	aO = *(*int32)(unsafe.Add(a, _consts[73]))
	ad = m.T0[aO].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	D = ac + s<<4
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = ad
	if (aQ|aK)&64 != 0 {
		goto x
	}
	ae = 262
y:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ae
	if l2 == 0 {
		goto z
	}
	f = d + c - A
	af = A
A:
	k = Fn9485(m, f&-8+24)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	ag = k + 16
	if f != 0 {
		goto B
	}
C:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(f+ag))) = uint8(aS)
	l = *(*int32)(unsafe.Add(a, _consts[70]))
	t = *(*int32)(unsafe.Add(a, uint32(l)+116))
	*(*int32)(unsafe.Add(a, uint32(l)+116)) = t + 1
	E = *(*int32)(unsafe.Add(a, _consts[72]))
	if uint32(E) <= uint32(t) {
		goto D
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)+124))
	al = aV
E:
	aW = *(*int32)(unsafe.Add(a, _consts[73]))
	am = m.T0[aW].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(am)+4))
	G = al + t<<4
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = am
	if aY&64 != 0 {
		goto F
	}
	an = 262
G:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = an
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	ao = *(*int32)(unsafe.Add(a, _consts[70]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(ao)+56)) = ap + 4
	return
c:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+68))
	I = aq
	goto d
a:
	return
e:
	J = *(*int32)(unsafe.Add(a, _consts[70]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+44))
	*(*int32)(unsafe.Add(a, uint32(J)+44)) = K + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	L = 4
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(L)
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aw
	goto f
g:
	N = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(N)
	goto h
i:
	O = 2048
	goto j
k:
	P = w
	Q = w << 4
H:
	R = Q + 256
	x = P + 16
	if uint32(x) <= uint32(i) {
		P = x
		Q = R
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = x
	az = *(*int32)(unsafe.Add(a, uint32(h)+124))
	S = Fn9486(m, az, R)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+124)) = S
	T = S
	goto l
m:
	U = 6
	goto n
p:
	V = o - 1
	if V != 0 {
		o = V
		goto o
	}
	p = z
	goto b
q:
	f = c
	af = d
	goto A
r:
	base.MemoryCopy(m, q, d, c)
	goto s
t:
	r = q
I:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[74]))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aJ)
	X = r + 1
	if uint32(X) < uint32(q+W) {
		r = X
		goto I
	}
	goto u
v:
	Y = B
	Z = B << 4
J:
	aa = Z + 256
	C = Y + 16
	if uint32(C) <= uint32(s) {
		Y = C
		Z = aa
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = C
	aL = *(*int32)(unsafe.Add(a, uint32(j)+124))
	ab = Fn9486(m, aL, aa)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+124)) = ab
	ac = ab
	goto w
x:
	ae = 6
	goto y
B:
	base.MemoryCopy(m, ag, af, f)
	goto C
D:
	ah = E
	ai = E << 4
K:
	aj = ai + 256
	F = ah + 16
	if uint32(F) <= uint32(t) {
		ah = F
		ai = aj
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = F
	aT = *(*int32)(unsafe.Add(a, uint32(l)+124))
	ak = Fn9486(m, aT, aj)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+124)) = ak
	al = ak
	goto E
F:
	an = 6
	goto G
}
func Fn9937(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, aS, c, e, aT, aU, v, aV, aW, T, w, U, V, W, D, E int32
	var X, Y, F, Z, aa, j, aX, aY, aZ, G, ab, a0, x, ac, H, a1 int32
	var a2, ad, a3, a4, ae, k, af, y, I, ag, ah, l, n, z, h, J int32
	var ai, aj, ak, K, a5, o, p, a6, al, am, a7, a8, an, a9, ba, bb int32
	var ao, q, L, ap, r, bc, bd, be, aq, bf, bg, bh, bi, bj, bk, ar int32
	var bl, bm, N, as, O, P, A, at, au, i, s, Q, R, av, bn, t int32
	var bo, aw, ax, bp, bq, ay, br, bs, B, az, b, bt, bu, f, aA, bv int32
	var bw, bx, by, bz, aB, aC, bA, bB, bC, bD, aD, bE, bF, aE, aF, bG int32
	var bH, bI, aG, bJ, bK, bL, aH, aI, aJ, bM, bN, aK, aL, aM, S, bO int32
	var bP, aN, u, aO, aP, bQ, g, bR, aQ, bS, aR, bT, bU, d, bV int32
	var bW int64
	_, _ = bw, bN
	C = 0
	aS = m.G0
	c = aS - 32
	m.G0 = c
	e = -1
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aT == C {
		d = e
		goto b
	}
	Fn9866(m, l1+12)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if aV != 64 {
		d = e
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if aW != 6 {
		d = e
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if 255 < uint32(w) {
		d = e
		goto b
	}
	U = T + 16
	V = Fn27941(m, U, 37, w)
	a = m.M
	if V == 0 {
		goto h
	}
	W = U + w
	D = 0
	E = V
i:
	X = E + 1
	if X == W {
		d = e
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	switch Y - 100 {
	case 0, 15:
		goto j
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		d = e
		goto b
	default:
	}
	if Y == 37 {
		F = D
		goto f
	}
	d = e
b:
	m.G0 = c + 32
	return d
k:
	Fn9876(m)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != aX-1 {
		d = e
		goto b
	}
	if w == 0 {
		goto l
	}
	G = 0
	if j != 0 {
		goto m
	}
	k = G
n:
	af = *(*int32)(unsafe.Add(a, uint32(v)+8))
	y = af + 16
	I = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = y + I
	ah = Fn27941(m, y, 37, I)
	a = m.M
	if ah == 0 {
		goto o
	}
	l = ah
	n = G
	z = y
	h = 0
	J = -1
	ai = C
p:
	aj = l + 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if ak == 37 {
		goto q
	}
	K = l
r:
	if z == K {
		goto s
	}
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(a5)
	o = K - z
	p = Fn9485(m, o&-8+24)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	al = p + 16
	if o != 0 {
		goto t
	}
u:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(o+al))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	if n == am {
		goto v
	}
	an = J
w:
	a9 = Fn9940(m, l0, n, c+8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	ao = bb
	q = n + 1
	L = an
	ap = a9
x:
	switch ao&255 - 100 {
	case 0:
		goto y
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto z
	case 15:
		goto A
	default:
	}
	N = q
	as = h
	O = L
	P = ap
B:
	A = l + 2
	at = ag - A
	au = Fn27941(m, A, 37, at)
	a = m.M
	if au != 0 {
		l = au
		n = N
		z = A
		h = as
		J = O
		ai = P
		goto p
	}
	i = at
	s = N
	Q = A
	R = O
	av = P
C:
	if Q == ag {
		goto D
	}
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(bn)
	t = Fn9485(m, i&-8+24)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	aw = t + 16
	if i != 0 {
		goto E
	}
F:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(i+aw))) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	if s == ax {
		goto G
	}
	ay = R
H:
	br = Fn9940(m, l0, s, c+8)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	B = s + 1
	az = ay
	b = br
I:
	bt = *(*int32)(unsafe.Add(a, _consts[70]))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+68))
	f = bu + az*28
	switch B - 1 {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = B
	bN = 25635612
	aK = *(*int32)(unsafe.Add(a, _consts[70]))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+44))
	aM = 1
	*(*int32)(unsafe.Add(a, uint32(aK)+44)) = aL + aM
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	S = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(S)
	bO = 56
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(bO)
	bP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bP
	aN = *(*int32)(unsafe.Add(a, _consts[70]))
	u = *(*int32)(unsafe.Add(a, uint32(aN)+44))
	*(*int32)(unsafe.Add(a, uint32(aN)+44)) = u + aM
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	aO = B<<(uint(S)%32) + 12
	if 32 <= uint32(aO) {
		goto L
	}
M:
	if f != b {
		goto N
	}
d:
	Fn9438(m, k)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	d = 0
	goto b
h:
	j = 0
	goto g
O:
	j = F
	goto g
f:
	Z = E + 2
	aa = Fn27941(m, Z, 37, W-Z)
	a = m.M
	if aa != 0 {
		D = F
		E = aa
		goto i
	}
	goto O
j:
	F = D + 1
	goto f
l:
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	aZ = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aZ
	d = 0
	goto b
m:
	ab = Fn9488(m, 24, j, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	x = ab
	ac = j
	H = l1 + 16
P:
	a1 = *(*int32)(unsafe.Add(a, _consts[75]))
	if uint32(c) <= uint32(a1) {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[76]))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	Fn9904(m, x, ad)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn9905(m, a2, x, ad)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ae = ac - 1
	if ae != 0 {
		x = x + 24
		ac = ae
		H = H + 4
		goto P
	}
	k = ab
	goto n
o:
	i = I
	s = G
	Q = y
	R = -1
	av = C
	goto C
q:
	K = aj
	goto r
s:
	ao = ak
	q = n
	L = J
	ap = ai
	goto x
t:
	base.MemoryCopy(m, al, z, o)
	goto u
v:
	a7 = *(*int32)(unsafe.Add(a, _consts[70]))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+64))
	an = a8
	goto w
c:
	if q == 0 {
		goto Q
	}
	ar = L
R:
	bl = Fn9940(m, l0, q, k+h*24)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	N = q + 1
	as = h + 1
	O = ar
	P = bl
	goto B
S:
	bh = Fn9900(m, r, 51, r, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = 6
	goto c
z:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aq = k + h*24
	bf = Fn9900(m, aq, 51, aq, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = 4
	goto c
A:
	r = k + h*24
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bc != 1 {
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	switch bd - 6 {
	case 0:
		goto c
	case 1:
		goto S
	default:
	}
	Fn11638(m, r+8)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto c
Q:
	bj = *(*int32)(unsafe.Add(a, _consts[70]))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+64))
	ar = bk
	goto R
D:
	B = s
	az = R
	b = av
	goto I
E:
	base.MemoryCopy(m, aw, Q, i)
	goto F
G:
	bp = *(*int32)(unsafe.Add(a, _consts[70]))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+64))
	ay = bq
	goto H
K:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aG
	bJ = 53
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(bJ)
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+26)))
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(bK)
	bL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bL
	aH = *(*int32)(unsafe.Add(a, _consts[70]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+44))
	*(*int32)(unsafe.Add(a, uint32(aH)+44)) = aI + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI
	aJ = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(aJ)
	bM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aG
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = -1
	goto d
J:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if aA != 1 {
		bE = 512
		*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(bE)
		bF = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
		aE = *(*int32)(unsafe.Add(a, _consts[70]))
		aF = *(*int32)(unsafe.Add(a, uint32(aE)+44))
		*(*int32)(unsafe.Add(a, uint32(aE)+44)) = aF + 1
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
		bG = 2
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bG)
		*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(aA)
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6
		bH = 51
		*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(bH)
		bI = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bI
		goto d
	}
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bv)
	bw = 25635612
	bx = *(*int32)(unsafe.Add(a, _consts[70]))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+124))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aB = 4
	aC = by + bz<<(uint(aB)%32)
	bW = *(*int64)(unsafe.Add(a, uint32(aC)))
	bA = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bA
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bW
	bB = *(*int32)(unsafe.Add(a, _consts[70]))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+124))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(bC+bD<<(uint(aB)%32))+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -1
	goto d
L:
	aP = *(*int32)(unsafe.Add(a, _consts[70]))
	bQ = *(*int32)(unsafe.Add(a, uint32(aP)+44))
	*(*int32)(unsafe.Add(a, uint32(aP)+44)) = bQ + int32(uint32(aO)>>4) - 1
	goto M
N:
	g = b - 24
T:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(g+20))))
	switch bR - 54 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
e:
	if g-4 != f {
		g = g - 28
		goto T
	}
	goto d
U:
	aR = g + 8
	bT = *(*int32)(unsafe.Add(a, uint32(aR)))
	if bT != -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = u
	goto e
V:
	aQ = g + 8
	bS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if bS != -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	*(*int32)(unsafe.Add(a, uint32(aQ))) = u
	goto e
}
func Fn10311(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, e, X, j, l, z, A, B, b, n, Y, Z, aa, ab, p, ac int32
	var C, ad, D, ae, af, f, ag, ah, E, ai, aj, F, ak, al, am, q int32
	var an, G, ao, H, ap, aq, ar, I, as, J, at, au, av, K, aw, ax int32
	var ay, r, az, L, aA, N, aB, aC, aD, aE, g, aF, aG, aH, aI, aJ int32
	var O, aK, aL, P, aM, aN, c, h, aO, Q, aP, aQ, aR, aS, s, aT int32
	var d, aU, aV, t, aW, aX, u, aY, aZ, a0, a1, a2, R, a3, v, a4 int32
	var k, a5, o, a6, w, a7, a8, x, S, a9, i, ba, T, bb, bc, bd int32
	var be, y, bf, U, bg, V, bh, bi, bj, bk, bl int32
	var bm int64
	W = m.G0
	e = W - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + X
	l = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if l == 7 {
		goto l
	}
	if l == 10 {
		goto m
	}
	b = j
	n = l
n:
	if n != 8 {
		goto o
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ag + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if ai != 0 {
		goto p
	}
	Fn10093(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	F = 25636024
q:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10285(m, f, F, l0+ak, l1, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if an == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ao - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn11795(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
f:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	I = ar - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto b
	}
	Fn11591(m, f)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 16
	return bl + 56
c:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	y = l0 + be
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if bf == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	bg = *(*int32)(unsafe.Add(a, uint32(U)))
	V = bg - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	Fn11795(m, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
g:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bj == 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bk)+8)) = 1
	goto b
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(aO) < 2 {
		goto r
	}
	Q = Fn11278(m, h)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aQ&64 != 0 {
		s = Q
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aR - 1
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	s = aS
h:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = Fn10291(m, s, l0+aT, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aW == 0 {
		k = d
		goto i
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aX == 10 {
		goto s
	}
	v = d
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a4
	k = v
i:
	bm = *(*int64)(unsafe.Add(a, uint32(t)))
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(k))) = bm
	o = k
u:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a6 == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + a8
	S = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	if S&65280 == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = a9 + 1
j:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	T = ba - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T == 0 {
		goto v
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bc&-1008 != 0 {
		goto b
	}
	Fn11207(m, i)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
l:
	c = j
	goto d
m:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	A = z + 8
	B = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if B == 7 {
		c = A
		goto d
	}
	b = A
	n = B
	goto n
w:
	if uint32(n) <= 2 {
		goto x
	}
	Fn10286(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0+P)+8)))
	if aM != 0 {
		goto c
	}
	Fn10097(m, P, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto c
o:
	if n != 6 {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10284(m, b, l0+Y, l0+Z, l1, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = l0 + ab
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if ac == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ad - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn11795(m, ae)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		goto b
	}
a:
	return 0
p:
	F = E
	goto q
x:
	if l != 10 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	at = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if at == 0 {
		goto e
	}
	au = Fn10094(m, J)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0+K)+8)))
	if aw == 0 {
		goto y
	}
z:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if az == 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aA - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn11795(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
k:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aD&6 == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aE)+8)) = 0
	goto b
e:
	g = Fn11253(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	if aG != 2 {
		c = b
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aH + 1
	Fn11863(m, 8192, 8909013, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	O = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		c = b
		goto d
	}
	Fn11314(m, g)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto c
y:
	Fn10097(m, K, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto z
r:
	s = h
	goto h
s:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if aY != 0 {
		goto A
	}
	R = u + 8
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if a3 == 0 {
		k = R
		goto i
	}
	v = R
	goto t
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	a1 = Fn10099(m, d, t, 2, int32(uint32(a0)>>31), e+12)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	o = a1
	goto u
v:
	Fn11795(m, i)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ah, b, ai, aj, f, ak, g, al, c, t, j, G, H, I, am, u int32
	var an, ao, ap, aq, ar, v, as, J, w, at, K, au, av, aw, ax, k int32
	var L, ay, N, az, x, o, y, O, aA, P, z, Q, p, q, aB, R int32
	var aC, aD, S, A, T, B, r, U, aE, aF, C, aG, aH, aI, l, aJ int32
	var aK, s, aL, aM, aN, aO, aP, V, aQ, d, W, X, Y, aR, aS, e int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, n, a1, a2, Z, a3, D, aa, a4 int32
	var a5, h, a6, E, a7, a8, F, ab, a9, i, ba, ac, bb, ad, bc, ae int32
	var bd, af, ag, be int32
	var bf, bg int64
	ah = m.G0
	b = ah - 32
	m.G0 = b
	ai = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = ai + aj&-2
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if ak == al {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
e:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+36))
	C = m.T0[aF].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, U, 1, g)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if C == 0 {
		goto p
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if aP != 15 {
		V = C
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = aQ
b:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if W != 12 {
		goto q
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if aT&1 == 0 {
		goto i
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aU == 10 {
		goto i
	}
	aV = Fn10377(m, e, l2, b+12, l4)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	h = aV
d:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if a6 == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	F = l4 + a8
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	if ab&65280 == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = a9 + 1
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = ba - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac == 0 {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ad == 26 {
		goto s
	}
	af = i
	ag = ad
t:
	if ag&-1008 != 0 {
		goto f
	}
	Fn11207(m, af)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
f:
	m.G0 = b + 32
	return
o:
	c = *(*int32)(unsafe.Add(a, uint32(g)+8))
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 16 <= t {
		goto u
	}
	if 0 < t {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if k == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 2 <= uint32(L) {
		goto v
	}
	x = k
w:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	O = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(x)+12))
	P = *(*int32)(unsafe.Add(a, uint32(y+(O|aA)<<2)))
	if P == -1 {
		goto x
	}
	z = P + y
	Q = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if Q == o {
		B = z
		goto k
	}
	p = z
	q = Q
y:
	aB = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aB != O {
		goto g
	}
	if q == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if R != aC {
		goto g
	}
	aD = Fn27942(m, q+16, o+16, R)
	a = m.M
	if aD == 0 {
		B = p
		goto k
	}
g:
	S = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if S == -1 {
		goto z
	}
	A = S + y
	T = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if T != o {
		p = A
		q = T
		goto y
	}
	B = A
k:
	r = B
l:
	if r == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	d = c
	goto b
u:
	j = t + f
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if G == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if c == 0 {
		goto A
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if H&7296 == 0 {
		d = c
		goto b
	}
	if H&128 != 0 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, _consts[77]))
	if I == 0 {
		goto C
	}
	u = I
D:
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if u == an {
		goto E
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if ao&8 == 0 {
		goto F
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	ar = Fn11543(m, aq, u)
	a = m.M
	v = ar
m:
	if v != 0 {
		d = c
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	J = as
G:
	if J&255 == 8 {
		goto H
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if av&128 != 0 {
		goto I
	}
	Fn10064(m, c, 8405026)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15
	d = c
	goto b
A:
	d = 0
	goto b
B:
	J = G
	goto G
C:
	am = Fn10026(m)
	a = m.M
	u = am
	goto D
E:
	v = 1
	goto m
F:
	v = 0
	goto m
H:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	at = *(*int32)(unsafe.Add(a, uint32(j)+4))
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	if K&65280 == 0 {
		d = c
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = au + 1
	d = c
	goto b
I:
	Fn10062(m, c)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		goto J
	}
a:
	return
v:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ay&64 == 0 {
		goto K
	}
L:
	N = Fn11278(m, k)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = N
	x = N
	goto w
K:
	*(*int32)(unsafe.Add(a, uint32(k))) = L - 1
	goto L
x:
	r = 0
	goto l
z:
	r = 0
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	goto c
p:
	aH = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	l = m.T0[aI].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, U, 1, g, b+16)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if l == b+16 {
		goto M
	}
	aO = *(*int32)(unsafe.Add(a, _consts[2]))
	if aO == 0 {
		V = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15
	goto c
M:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aK != 10 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if aL != 1 {
		goto c
	}
	bf = *(*int64)(unsafe.Add(a, uint32(s)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(l))) = bf
	Fn9481(m, s)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto c
q:
	X = 25636024
	if W == 15 {
		h = X
		goto d
	}
	Y = 0
	Fn11869(m, Y, 8492070, Y)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn11796(m, b+16)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	h = X
	goto d
i:
	if d == 0 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aX&33554431 == 0 {
		goto n
	}
	aY = Fn10408(m, d, e, l2, b+12, l4)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	h = aY
	goto d
n:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if a0 != 10 {
		goto N
	}
	if l2 == e {
		h = e
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	D = Z
	aa = a3 + 1
O:
	*(*int32)(unsafe.Add(a, uint32(D))) = aa
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if a4 != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	h = e
	goto d
N:
	n = Fn9460(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 778
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = a2
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bg
	D = n
	aa = 2
	goto O
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a5
	goto Q
r:
	Fn11795(m, i)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto f
s:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if bc&2 == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	af = ae
	ag = bd
	goto t
}
func Fn10583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, d, X, b, w, c, f, x, Y, p, Z, aa, y, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, q, ak, z, al, am, r, an, ao, ap, aq int32
	var A, ar, as, at, au, av, aw, ax, k, g, B, C, D, ay, E, az int32
	var F, aA, h, aB, aC, aD, G, aE, aF, i, aG, H, I, J, aH, s int32
	var K, aI, n, aJ, aK, l, L, aL, aM, t, u, aN, N, aO, aP, O int32
	var aQ, aR, o, aS, aT, P, Q, aU, R, S, aV, aW, aX, T, e, aY int32
	var aZ int32
	var j, U, v, V float64
	var a0, a1 int64
	W = m.G0
	d = W - 48
	m.G0 = d
	X = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	b = l3 + X
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if w != 6 {
		goto l
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = l1
m:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if x == 4 {
		goto n
	}
	switch x {
	case 0:
		goto o
	case 1, 2, 3, 5:
		goto p
	default:
	case 6:
		goto q
	case 10:
		goto r
	}
	Fn10092(m, f, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
c:
	m.G0 = d + 48
	return
g:
	Fn10092(m, f, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto c
h:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aS == 0 {
		goto s
	}
t:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if P == 10 {
		goto u
	}
	R = o
	S = P
v:
	switch S&255 - 2 {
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
	case 16:
		goto J
	case 17:
		goto K
	default:
		T = 8710061
	}
L:
	e = T
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	Fn11863(m, 2, 8566139, d)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto c
M:
	Fn10091(m, l3)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	o = 25636024
	goto h
N:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aB + 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aC != 0 {
		goto O
	}
	Fn10093(m, l3)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	G = 25636024
P:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+28))
	i = m.T0[aF].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, G, 0, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if i != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
d:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	O = aP - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto c
	}
	Fn11591(m, h)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto c
l:
	switch w {
	case 0:
		goto M
	default:
		o = l0
		goto h
	case 8:
		goto N
	}
i:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = 0
	if g < C {
		goto R
	}
	D = g + 1
S:
	if uint32(B) < uint32(D) {
		goto T
	}
	if g < 0 {
		goto U
	}
	E = g
V:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(E+c+16))))
	F = az<<2 + 25641248
W:
	aA = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = k
	g = k
	goto i
n:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	k = ax
	goto e
X:
	av = Fn11633(m, f, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	k = av
	goto e
r:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	f = at + 8
	goto m
f:
	if r&64 == 0 {
		goto Y
	}
Z:
	Fn11863(m, 2, 8915913, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ap&64 != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	A = aq - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto j
	}
	Fn9438(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto c
p:
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = am
	goto f
o:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ah&64 == 0 {
		goto aa
	}
ab:
	Fn10093(m, l3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q&64 != 0 {
		r = q
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	z = ak - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		r = q
		goto f
	}
	Fn9438(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto c
q:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+43)) = uint8(Y)
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(p)+16)))
	if 57 < Z {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)+12))
	y = 0
	ab = Fn11629(m, p+16, aa, d+44, y, 1, y, d+43)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 4 {
		goto g
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	if ad == 1 {
		goto ac
	}
ad:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+44))
	g = ag
	goto i
a:
	return
ac:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ae
	Fn11863(m, 2, 9283110, d+32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto ad
aa:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
	goto ab
Y:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
	goto Z
j:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if as != 5 {
		goto X
	}
	j = *(*float64)(unsafe.Add(a, uint32(f)))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(j)<<1) {
		k = 0
		goto e
	}
	if base.F64_lt(j, float64(-2.147483648e+09))|base.F64_gt(j, float64(2.147483647e+09)) == 0 {
		k = base.I32_trunc_sat_f64_s(j)
		goto e
	}
	U = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), U)), j)
	if base.F64_lt(v, float64(0)) != 0 {
		goto ae
	}
	V = v
af:
	k = base.I32_trunc_sat_f64_u(V)
	goto e
ae:
	V = base.F64_add(base.F64_ceil(v), U)
	goto af
R:
	D = C - g
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	Fn11863(m, 2, 8954030, d+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	F = 25641172
	goto W
U:
	E = g + B
	goto V
O:
	G = l1
	goto P
Q:
	if i != b {
		goto ag
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aK != 10 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if L == 1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = L - 1
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(t)+12))
	N = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if N&65280 == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aO + 1
	goto d
ag:
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if H&65280 == 0 {
		n = i
		goto k
	}
	if H&255 == 10 {
		goto ai
	}
	s = i
aj:
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aI + 1
	n = s
k:
	a0 = *(*int64)(unsafe.Add(a, uint32(n)))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	goto d
ai:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = I + 8
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(I)+17)))
	if aH == 0 {
		n = J
		goto k
	}
	s = J
	goto aj
ah:
	a1 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	Fn9481(m, l)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto d
s:
	Fn10093(m, l3)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto t
J:
	T = 8704188
	goto L
x:
	e = 8779819
	goto b
w:
	e = 8799752
	goto b
E:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	e = 8493834
	goto b
I:
	e = 8894789
	goto b
H:
	e = 8890053
	goto b
B:
	e = 8414624
	goto b
G:
	e = 8837936
	goto b
F:
	e = 8838188
	goto b
D:
	e = 8868385
	goto b
A:
	e = 8757634
	goto b
z:
	e = 8493975
	goto b
y:
	e = 8459706
	goto b
C:
	aV = *(*int32)(unsafe.Add(a, uint32(R)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	e = aX + 16
	goto b
u:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	R = Q + 8
	S = aU
	goto v
}
func Fn11043(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, O, P, Q, y, e, i, j, R, S, k, T, U, V, b, f int32
	var l, n, W, X, o, Y, Z, aa, c, g, p, q, ab, ac, r, ad int32
	var ae, af, d, ag, ah, ai, s, aj, z, ak, A, al, am, an, ao, t int32
	var ap, B, aq, C, ar, as, at, au, u, av, D, aw, E, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, v, aG, F, aH, G, aI, aJ, aK, aL, aM int32
	var aN, w, aO, H, aP, I, aQ, aR, aS, aT, aU, aV, x, aW, J, aX int32
	var K, aY, aZ, a0, a1, L, a2, a3, a4, N, a5 int32
	_ = a0
	h = 0
	O = m.G0
	m.G0 = O - 32
	P = m.G0
	if P < h {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + Q
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if i&6 != 0 {
		goto o
	}
	switch i - 1 {
	case 0:
		goto p
	default:
		b = h
	case 7:
		goto q
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if l&6 != 0 {
		goto r
	}
	switch l - 1 {
	case 0:
		goto s
	default:
		c = h
	case 7:
		goto t
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if p&6 != 0 {
		goto u
	}
	switch p - 1 {
	case 0:
		goto v
	default:
		d = h
	case 7:
		goto w
	}
d:
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	if ag != 0 {
		goto x
	}
	aA = *(*int32)(unsafe.Add(a, _consts[78]))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(aA+aB<<2)))
	m.T0[aC].(func(*base.Module, int32, int32, int32, int32))(m, y, b, c, d)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if aE&6 == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + aF
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aG == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aH - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn11795(m, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if aK&6 == 0 {
		goto i
	}
j:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0+aL)+8)) = 0
i:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if aM&6 == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = l0 + aN
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aO == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	aP = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aP - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn11795(m, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if aS&6 == 0 {
		goto k
	}
l:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0+aT)+8)) = 0
k:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aU&6 == 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	x = l0 + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aW == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	aX = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aX - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	Fn11795(m, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
e:
	a0 = 25491588
	a1 = *(*int32)(unsafe.Add(a, _consts[79]))
	L = a1 - 1
	*(*int32)(unsafe.Add(a, _consts[79])) = L
	if L == 0 {
		goto y
	}
z:
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if a2 == 1 {
		goto A
	}
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = a4 + 56
B:
	a5 = m.G0
	m.G0 = a5 + 32
	return N
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if i == 2 {
		goto C
	}
	j = l0 + e
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if R != 10 {
		b = j
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	b = S + 8
	goto b
C:
	b = l0 + e
	goto b
q:
	k = l0 + e
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch T {
	case 0:
		goto D
	default:
		b = k
		goto b
	case 10:
		goto E
	}
p:
	b = e
	goto b
E:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	b = V + 8
	goto b
D:
	Fn10097(m, e, l0)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		b = 25636024
		goto b
	}
a:
	return 0
r:
	if l == 2 {
		goto F
	}
	n = l0 + f
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if W != 10 {
		c = n
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	c = X + 8
	goto c
F:
	c = l0 + f
	goto c
t:
	o = l0 + f
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	switch Y {
	case 0:
		goto G
	default:
		c = o
		goto c
	case 10:
		goto H
	}
s:
	c = f
	goto c
H:
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	c = aa + 8
	goto c
G:
	Fn10097(m, f, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = 25636024
	goto c
u:
	if p == 2 {
		goto I
	}
	q = l0 + g
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if ab != 10 {
		d = q
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	d = ac + 8
	goto d
I:
	d = l0 + g
	goto d
w:
	r = l0 + g
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	switch ad {
	case 0:
		goto J
	default:
		d = r
		goto d
	case 10:
		goto K
	}
v:
	d = g
	goto d
K:
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	d = af + 8
	goto d
J:
	Fn10097(m, g, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	d = 25636024
	goto d
x:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ah&6 == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + ai
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aj == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ak - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11795(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
f:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if an&6 == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if ap == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aq - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn11795(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
g:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if at&6 == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if av == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	aw = *(*int32)(unsafe.Add(a, uint32(D)))
	E = aw - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn11795(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
h:
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = az
	goto B
y:
	*(*int32)(unsafe.Add(a, _consts[79])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto z
A:
	Fn10106(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn11477(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, e, g, o, b, p, q, r, h, s, t, u, c, v, w, x int32
	var y, f, z, A, i, B, C, D, E, d, j, F, k, G, H, I int32
	var J int32
	var K, L, N, O, P, Q, R, l, S, T, U, V, W, X, Y int64
	_, _, _, _, _ = v, w, x, y, z
	n = m.G0
	e = n - 128
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, _consts[69]))
	o = *(*int32)(unsafe.Add(a, _consts[70]))
	b = Fn9469(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn11609(m, b, l0&255, 64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = b
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r | 67108864
	h = *(*int32)(unsafe.Add(a, _consts[81]))
	if h != 0 {
		goto b
	}
c:
	Fn9832(m, e+60)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = e + 4
	K = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = K
	L = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = L
	N = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = N
	v = 25635708
	O = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = O
	w = 25635700
	P = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = P
	x = 25635692
	Q = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Q
	y = 25635684
	R = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(c))) = R
	f = 0
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(f)
	*(*int64)(unsafe.Add(a, _consts[85])) = -1
	*(*int64)(unsafe.Add(a, _consts[72])) = -4294967296
	*(*int64)(unsafe.Add(a, _consts[71])) = 64
	*(*uint16)(unsafe.Add(a, _consts[88])) = uint16(f)
	z = 25635688
	A = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = b
	if A != 0 {
		goto d
	}
	i = f
e:
	*(*int32)(unsafe.Add(a, _consts[86])) = i
	l = 0
	*(*int64)(unsafe.Add(a, _consts[83])) = l
	*(*int64)(unsafe.Add(a, _consts[84])) = l
	*(*int32)(unsafe.Add(a, _consts[82])) = -1
	B = *(*int32)(unsafe.Add(a, _consts[90]))
	Fn9880(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = g
	Fn9859(m, base.B2i32(l0 == 2))
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 1
	Fn11624(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = e + 4
	j = *(*int32)(unsafe.Add(a, _consts[91]))
	if j != 0 {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(a, _consts[83]))
	if k != 0 {
		goto h
	}
i:
	S = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, _consts[82])) = S
	T = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, _consts[83])) = T
	U = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, _consts[84])) = U
	V = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, _consts[85])) = V
	W = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, _consts[72])) = W
	X = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, _consts[71])) = X
	Y = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, _consts[86])) = Y
	Fn9833(m, e+60)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		*(*int32)(unsafe.Add(a, _consts[70])) = o
		m.G0 = e + 128
		return b
	}
a:
	return 0
b:
	s = *(*int32)(unsafe.Add(a, _consts[90]))
	m.T0[h].(func(*base.Module, int32))(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
d:
	i = c
	goto e
f:
	Fn9438(m, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = 0
	goto g
h:
	Fn11312(m, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[83]))
	Fn9482(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = 0
	goto i
}
func Fn11599(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ax, b, H, I, J, k, t, c, ay, g, az, K, aA, L, aB, N int32
	var aC, O, P, aD, Q, aE, i, u, aF, v, aG, R, aH, w, x, aI int32
	var aJ, aK, aL, aM, S, T, U, aN, q, V, aO, W, aP, X, Y, Z int32
	var y, aQ, aR, aS, aa, aT, f, aU, aV, aW, r, ab, z, A, ac, aX int32
	var aY, aZ, a0, ad, a1, a2, a3, ae, af, a4, ag, h, ah, ai, d, a5 int32
	var aj, a6, j, B, a7, C, a8, ak, a9, D, E, e, al, am, ba, l int32
	var bb, bc, bd, be, bf, bg, bh, bi, an, bj, ao, bk, bl, bm, bn, bo int32
	var bp, ap, aq, n, bq, ar, o, as, at, br, bs, bt, F, au, bu, p int32
	var bv, G, bw, bx, s, av, by, aw, bz int32
	var bA, bB, bC, bD int64
	_ = bo
	ax = m.G0
	b = ax - 16
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+196))
	J = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if J != 0 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if f == 0 {
		r = f
		goto e
	}
	if I != 0 {
		r = f
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aU != 23221520 {
		ab = f
		goto h
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aV&64 == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
b:
	m.G0 = b + 16
	return
c:
	if I == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+18)))
	if bq&32 == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if ar == 0 {
		goto i
	}
	o = l0 + 44
	as = 0
	at = ar
q:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(o-4))))
	if br != 0 {
		goto r
	}
	F = at
s:
	au = as + 1
	if uint32(au) < uint32(F) {
		o = o + 16
		as = au
		at = F
		goto q
	}
i:
	bu = *(*int32)(unsafe.Add(a, uint32(n)+196))
	p = 0
	Fn10032(m, bu, l0, n, p, p, p, p, p)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(G)+18)))
	if bw&32 == 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if bx == 0 {
		goto b
	}
	s = l0 + 44
	av = 0
t:
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = by & -3
	aw = av + 1
	bz = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if uint32(aw) < uint32(bz) {
		s = s + 16
		av = aw
		goto t
	}
	goto b
h:
	z = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	if z == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A == 0 {
		goto u
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)+20))
	Fn11269(m, A, aZ+z, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
v:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = a1 | a3&32
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if af == 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	ag = 32
	h = a4
	ah = af * 24
w:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if ai == 0 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(h+20)))
	a5 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if ai == 12 {
		goto x
	}
	bC = *(*int64)(unsafe.Add(a, uint32(h+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if a6 == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a7 != 10 {
		goto y
	}
	if B != 1 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if ak&65280 == 0 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	D = a9
	E = C
k:
	*(*int32)(unsafe.Add(a, uint32(E))) = D + 1
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d != 0 {
		goto A
	}
	bo = Fn11299(m, e, a5, b)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
j:
	ap = 24
	aq = ah - ap
	if aq != 0 {
		h = h + ap
		ah = aq
		goto w
	}
	goto c
e:
	if r == 0 {
		goto c
	}
	ab = r
	goto h
n:
	k = 0
B:
	t = l0 + k
	c = t + 32
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t+41))))
	if ay == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	K = az - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K == 0 {
		goto C
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if L == 26 {
		goto D
	}
	O = g
	P = L
E:
	if P&-1008 != 0 {
		goto d
	}
	Fn11207(m, O)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
d:
	Q = k + (l1 + 32)
	bA = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bB
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aE == 0 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aF != 10 {
		goto F
	}
	if u != 1 {
		goto G
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	R = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if R&65280 == 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aH
	x = v
m:
	*(*int32)(unsafe.Add(a, uint32(x))) = w + 1
l:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(t+40))))
	if aI != 10 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+24))
	if aK == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+184))
	S = *(*int32)(unsafe.Add(a, uint32(aM+k>>2)))
	if S == 0 {
		goto H
	}
	y = S
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+28))
	if aQ&33554431 == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn10103(m, aR+24, y)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
g:
	aa = k + 16
	if J<<4 != aa {
		k = aa
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	r = aT
	goto e
C:
	Fn11795(m, g)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		goto d
	}
a:
	return
D:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if aB&2 == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = N
	P = aC
	goto E
F:
	w = u
	x = i
	goto m
G:
	w = u
	x = i
	goto m
H:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+108))
	if U != 0 {
		goto J
	}
K:
	Z = 0
L:
	y = Z
	goto I
J:
	aN = *(*int32)(unsafe.Add(a, uint32(T)+104))
	q = aN
	V = U * 24
M:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	if aO != 0 {
		goto N
	}
O:
	X = 24
	Y = V - X
	if Y != 0 {
		q = q + X
		V = Y
		goto M
	}
	goto K
N:
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	aP = *(*int32)(unsafe.Add(a, uint32(W)))
	if aP == c-l0 {
		Z = W
		goto L
	}
	goto O
o:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aW + 1
	goto p
u:
	ac = Fn11256(m, z)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ac
	Fn11264(m, ac)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + ag + (aj - (l1 + ag))
	goto f
y:
	D = B
	E = j
	goto k
z:
	D = B
	E = j
	goto k
A:
	al = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = al + 1
	bD = *(*int64)(unsafe.Add(a, uint32(b)))
	am = al * 24
	ba = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = am + ba
	bb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(l))) = bD
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bc&64 != 0 {
		goto P
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bd & -17
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if be&64 == 0 {
		goto Q
	}
R:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bg == 0 {
		bh = *(*int32)(unsafe.Add(a, uint32(d)+12))
		bi = Fn11766(m, d+16, bh)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = bi
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = d
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = an
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = (an | bj) << 2
	bk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(ao+bk)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(bm+ao))) = am
	bn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bn + 1
	goto j
Q:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bf + 1
	goto R
r:
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bs | 2
	bt = *(*int32)(unsafe.Add(a, uint32(n)+24))
	F = bt
	goto s
}
func Fn11612(m *base.Module, l0 int32) {
	a := m.M
	var ac, j, ad, u, ae, d, af, ag, v, ah, k, ai, w, aj, x, q int32
	var r, y, ak, l, al, am, z, an, A, ao, B, ap, aq, ar, C, D int32
	var n, as, at, c, au, av, E, aw, ax, ay, F, o, G, e, az, H int32
	var aA, I, aB, aC, J, aD, K, aE, aF, aG, p, aH, aI, L, aJ, f int32
	var aK, aL, N, aM, b, aN, aO, O, aP, aQ, aR, P, aS, Q, aT, aU int32
	var aV, aW, R, s, S, aX, T, g, U, h, aY, aZ, V, a0, i, a1 int32
	var a2, W, a3, a4, X, a5, Y, a6, a7, Z, t, aa, a8, a9, ba, ab int32
	var bb, bc, bd int32
	var be int64
	ac = m.G0
	j = ac - 16
	m.G0 = j
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if ad&4 == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if u == 0 {
		goto j
	}
	Fn9438(m, u)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
j:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto d
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if af&64 != 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	v = ag - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto d
	}
	Fn9438(m, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if k == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	w = ai - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	if w != 0 {
		goto e
	}
	Fn9480(m, k)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if x != 0 {
		goto p
	}
q:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if aq&16 == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ar != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if C == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	n = D
r:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(n+24))))
	if as != 210 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(n+32)))
	c = *(*int32)(unsafe.Add(a, uint32(at)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if au&64 != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	E = av - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto b
	}
	Fn11312(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ax&128 != 0 {
		goto s
	}
	Fn9438(m, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
b:
	F = n + 28
	if uint32(F) < uint32(D+C*28) {
		n = F
		goto r
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if o != 0 {
		goto t
	}
u:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn9438(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if aH&64 != 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	L = aI - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	if L != 0 {
		goto k
	}
	Fn9438(m, p)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
		goto g
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aK&64 != 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	N = aL - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto g
	}
	Fn9438(m, f)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
g:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b == 0 {
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aN&64 != 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	O = aO - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto c
	}
	Fn11312(m, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aQ&128 != 0 {
		goto v
	}
	Fn9438(m, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if P != 0 {
		goto w
	}
x:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if Q != 0 {
		goto y
	}
z:
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if aU&2 == 0 {
		goto l
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if aV&2 == 0 {
		goto l
	}
	Fn11520(m, 25639772, 8564, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
l:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R != 0 {
		goto A
	}
B:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if Y != 0 {
		goto C
	}
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if a7 == 0 {
		goto e
	}
	Z = 0
	t = Z
	aa = Z
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+t)))
	Fn11612(m, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ab = aa + 1
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if uint32(ab) < uint32(bb) {
		t = t + 4
		aa = ab
		goto D
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	Fn9438(m, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
e:
	m.G0 = j + 16
	return
a:
	return
p:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if q != 0 {
		goto E
	}
	B = x
F:
	Fn9438(m, B)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto q
E:
	r = q<<2 - 4
	y = q
G:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	l = *(*int32)(unsafe.Add(a, uint32(ak+r)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if al&64 != 0 {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	z = am - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	if z != 0 {
		goto n
	}
	Fn9438(m, l)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
n:
	A = y - 1
	if A != 0 {
		r = r - 4
		y = A
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	B = ao
	goto F
s:
	Fn27978(m, c)
	a = m.M
	goto b
t:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if G != 0 {
		goto H
	}
	K = o
I:
	Fn9438(m, K)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto u
H:
	e = o
J:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	if az == 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aA - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11795(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
o:
	J = e + 16
	if uint32(J) < uint32(o+G<<4) {
		e = J
		goto J
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	K = aD
	goto I
v:
	Fn27978(m, b)
	a = m.M
	goto c
w:
	Fn9438(m, P)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto x
y:
	Fn9438(m, Q)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto z
A:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = R + s<<18>>31&-20
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	T = aX + int32(uint32(s&8192)>>13) + int32(uint32(s)>>14)&1
	if T != 0 {
		goto K
	}
L:
	Fn9438(m, S)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto B
K:
	g = S
	U = T
M:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto h
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aY&64 != 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	V = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto h
	}
	Fn9438(m, h)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
h:
	i = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if i == 0 {
		goto i
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if a1&64 != 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	W = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto i
	}
	Fn9438(m, i)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
i:
	be = *(*int64)(unsafe.Add(a, uint32(g+4)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = be
	Fn11614(m, j+8, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	X = U - 1
	if X != 0 {
		g = g + 20
		U = X
		goto M
	}
	goto L
C:
	Fn11314(m, Y)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn11619(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, j, aj, ak, al, k, am, an, C, d, ao, D, E, p, b, l int32
	var q, r, c, s, t, ap, aq, F, G, u, ar, as, e, at, H, v int32
	var h, I, au, n, w, x, av, aw, J, K, ax, L, N, ay, az, aA int32
	var aB, O, P, o, Q, R, aC, y, S, T, z, U, V, W, f, g int32
	var aD, aE, X, Y, aF, Z, aG, aa, ab, aH, ac, aI, ad, ae, af, A int32
	var i, aJ, aK, ag, aL, aM, ah, ai, aN int32
	B = m.G0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	k = al << 2
	if 32769 <= uint32(k) {
		goto j
	}
	C = B - (k+15)&-16
	m.G0 = C
	d = C
k:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	D = ao << 2
	if D != 0 {
		goto l
	}
m:
	if j != 0 {
		goto n
	}
o:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if uint32(T) < 2 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	U = 12
	V = T * U
	W = z + V - U
	f = W
	g = z
p:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	X = 4
	Y = g + X
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = f + X
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aG
	aa = 8
	ab = g + aa
	aH = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = f + aa
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aI
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	*(*int32)(unsafe.Add(a, uint32(Z))) = aF
	*(*int32)(unsafe.Add(a, uint32(ac))) = aH
	ad = 12
	ae = g + ad
	af = f - ad
	if uint32(ae) < uint32(af) {
		f = af
		g = ae
		goto p
	}
	A = V - 12
	i = z
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if uint32(aK) < uint32(aJ) {
		goto r
	}
	ah = 12
	ai = i + ah
	if uint32(ai) < uint32(W) {
		A = A - ah
		i = ai
		goto q
	}
e:
	if 32769 <= uint32(k) {
		goto s
	}
f:
	m.G0 = B
	return
j:
	am = Fn9485(m, k)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		d = am
		goto k
	}
b:
	return
l:
	base.MemoryFill(m, d, int32(255), D)
	goto m
n:
	E = aj + j*28
	p = -3 - ak
	b = E
	l = j
	q = j + 1
	r = E + 16
t:
	c = l - 1
	s = b - 4
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if t == 156 {
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b-1))))
	if ap&6 == 0 {
		goto d
	}
	switch t - 55 {
	case 0, 17:
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		goto u
	default:
	}
	if t == 147 {
		goto d
	}
u:
	aq = *(*int32)(unsafe.Add(a, uint32(b-16)))
	F = int32(uint32(aq)>>4) + p
	G = d + F<<2
	u = *(*int32)(unsafe.Add(a, uint32(G)))
	if u == -1 {
		goto d
	}
	if u != l {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(G))) = -1
d:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b-3))))
	if as&6 == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	at = *(*int32)(unsafe.Add(a, uint32(b-24)))
	H = int32(uint32(at)>>4) + p
	v = d + H<<2
	h = *(*int32)(unsafe.Add(a, uint32(v)))
	if h == -1 {
		goto x
	}
	I = base.B2i32(e == 127)
	if base.B2i32(I == 0)&base.B2i32(e != 70) != 0 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b-12))))
	if au&1 == 0 {
		goto a
	}
	n = r
	w = q
y:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if base.B2i32(x != 127)&base.B2i32(x != 70) != 0 {
		goto g
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if av&1 == 0 {
		goto g
	}
	n = n + 28
	w = w + 1
	goto y
c:
	S = 28
	if c != 0 {
		b = b - S
		l = c
		q = q - 1
		r = r - S
		goto t
	}
	goto o
v:
	Fn11620(m, l0, F, c, u, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	goto w
a:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b-2))))
	if aA&6 == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b-20)))
	O = int32(uint32(aB)>>4) + p
	P = d + O<<2
	o = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if base.B2i32(Q != 126)&base.B2i32(Q != 78) == 0 {
		goto z
	}
	if o != -1 {
		goto c
	}
	y = c
h:
	*(*int32)(unsafe.Add(a, uint32(P))) = y
	goto c
x:
	switch e - 155 {
	case 0, 12, 32, 33, 40, 41, 42:
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 34, 35, 36, 37, 38, 39:
		goto i
	default:
	}
	switch e - 98 {
	case 0, 3:
		goto a
	case 1, 2:
		goto i
	default:
	}
	if e == 48 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(v))) = c - base.B2i32(e == 137)
	goto a
A:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	J = aw + h*28
	K = base.B2i32(x == 124) + w
	if h != K {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	L = b - 20
	N = h - c
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if ay&1 == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(L))) = az + N
	goto a
g:
	goto A
B:
	Fn11621(m, l0, H, I, K, h)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	goto C
z:
	if o == -1 {
		goto c
	}
	R = -1
	if o == l {
		y = R
		goto h
	}
	Fn11620(m, l0, O, c, o, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	y = R
	goto h
r:
	ag = 12
	aL = base.I32_div_s(A, ag)
	Fn11744(m, i, aL+1, ag, 8565, 8566)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	goto e
s:
	Fn9438(m, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn13171(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, au, av, aw, ax, ay, l, q, r, az, aA, aB, aC, I, aD, aE int32
	var aF, aG, aH, aI, aJ, J, aK, aL, aM, b, K, L, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, N, O, P, aW, aX, s, Q, n, R, t, S int32
	var u, h, aY, aZ, v, a0, i, a1, T, U, w, x, V, W, X, a2 int32
	var a3, j, a4, Y, y, Z, aa, ab, a5, ac, ad, ae, o, af, ag, z int32
	var A, ah, ai, a6, aj, a7, B, a8, a9, ba, k, bb, bc, ak int32
	var c, d, al, am, f, C, D, an, ao, ap, E, F, g, aq, ar, p float64
	var bd, e, as, at, G int64
	_ = aW
	H = 0
	if l0 == H {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch aw {
	case 0:
		goto m
	case 1, 9:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	default:
		ak = H
	case 8:
		goto r
	}
s:
	return ak
l:
	au = Fn12622(m, 9355702)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		return au
	}
a:
	return 0
r:
	bb = Fn12622(m, 9355702)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ak = bb
	goto s
p:
	c = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	aM = m.G0
	b = aM - 192
	m.G0 = b
	if base.F64_gt(c, float64(0)) != 0 {
		goto t
	}
	K = -1
u:
	d = base.F64_abs(c)
	if base.F64_eq(d, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto v
	}
	L = 0
w:
	switch L + 1 {
	case 0:
		goto x
	default:
	case 2:
		goto y
	}
	if base.F64_ne(c, c) != 0 {
		goto z
	}
	if base.F64_eq(c, float64(0)) != 0 {
		goto A
	}
	if base.F64_gt(c, float64(0)) == 0 {
		goto h
	}
	if base.F64_ne(d, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto h
	}
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(aV)
	bd = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
b:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+147)) = uint8(a8)
	a9 = Fn12622(m, b+48)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	k = a9
c:
	m.G0 = b + 192
	return k
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aJ != 0 {
		goto B
	}
	J = 8799752
C:
	aK = Fn12622(m, J)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	return aK
q:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aH = Fn12622(m, aG)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	return aH
n:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if q == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if r != 0 {
		goto D
	}
i:
	az = Fn12622(m, 9355702)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	return az
m:
	ax = Fn12622(m, 9355702)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	return ax
D:
	if 2 <= q {
		goto E
	}
	I = r
F:
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	aE = Fn12456(m, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	return aE
E:
	Fn13158(m, r, q)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	I = aC
	goto F
B:
	J = 8779819
	goto C
x:
	aP = Fn12622(m, 8393349)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	k = aP
	goto c
y:
	aN = Fn12622(m, 8393350)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	k = aN
	goto c
t:
	K = 1
	goto u
v:
	L = K
	goto w
z:
	aR = Fn12622(m, 9067800)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	k = aR
	goto c
A:
	aT = Fn12622(m, 9212211)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	k = aT
	goto c
h:
	if base.F64_gt(c, float64(-2.147483648e+09)) == 0 {
		goto d
	}
	if base.F64_lt(c, float64(2.147483647e+09)) == 0 {
		goto d
	}
	if base.F64_ne(c, base.F64_trunc(c)) != 0 {
		goto d
	}
	N = base.I32_trunc_sat_f64_s(c)
	if N == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	aW = Fn27917(m, b+160, 29, 8961680, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	s = b + 48
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if Q == 0 {
		u = s
		h = s
		goto j
	}
	n = 0
	R = Q
H:
	*(*uint8)(unsafe.Add(a, uint32(b+48+n))) = uint8(R)
	t = n + 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n+(b+160|1)))))
	if S == 0 {
		goto I
	}
	if t < 99 {
		n = t
		R = S
		goto H
	}
I:
	u = s
	h = b + 48 + t
j:
	if h-u <= 98 {
		goto J
	}
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(h-1))) = uint8(aZ)
	goto b
d:
	if base.F64_lt(d, float64(1e-05))|base.F64_gt(d, float64(1e+09)) != 0 {
		goto K
	}
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = c
	e = base.I64_reinterpret_f64(d)
	if e <= 4503599627370495 {
		goto L
	}
	if 9218868437227405311 < uint64(e) {
		ar = d
		goto k
	}
	U = -1023
	as = int64(uint64(e) >> 32)
	if as != 1072693248 {
		goto M
	}
	if base.I32_wrap_i64(e) != 0 {
		G = e
		w = U
		x = 1072693248
		goto e
	}
	p = float64(0)
f:
	W = base.I32_trunc_sat_f64_s(p)
	if 0 < W {
		goto N
	}
	X = 15
O:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X - W
	a2 = Fn27917(m, b+160, 28, 8772084, b+32)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	j = a2
g:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if a4 == 32 {
		goto P
	}
	ac = j
Q:
	ad = b + 160 + ac
	ae = ad
R:
	o = ae - 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if af == 48 {
		ae = o
		goto R
	}
	if af != 46 {
		goto S
	}
	ag = o
T:
	z = ag
	A = ad
U:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ah)
	ai = 1
	if ah != 0 {
		z = z + ai
		A = A + ai
		goto U
	}
	a6 = Fn27955(m, b+160)
	a = m.M
	aj = a6 + 1
	if 100 <= aj {
		goto V
	}
	B = aj
W:
	if B == 0 {
		goto b
	}
	base.MemoryCopy(m, b+48, b+160, B)
	goto b
G:
	O = 48
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(O)
	P = b + O
	u = P
	h = P | 1
	goto j
J:
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aY)
	goto b
K:
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 60129542165
	v = Fn27917(m, b+160, 28, 8875578, b+16)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if v <= 0 {
		j = v
		goto g
	}
	i = v
X:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b+160+i))))
	if a1 == 101 {
		j = i
		goto g
	}
	T = 1
	if T < i {
		i = i - T
		goto X
	}
	j = 0
	goto g
k:
	p = ar
	goto f
e:
	V = x + 614242
	al = base.F64_convert_i32_s(int32(uint32(V)>>20) + w)
	am = base.F64_mul(al, float64(0.30102999566361177))
	f = base.F64_add(base.F64_reinterpret_i64(G&4294967295|base.I64_extend_i32_u(V&1048575+1072079006)<<32), float64(-1))
	C = base.F64_mul(f, base.F64_mul(f, float64(0.5)))
	D = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(f, C)) & -4294967296)
	an = float64(0.4342944818781689)
	ao = base.F64_mul(D, an)
	ap = base.F64_add(am, ao)
	E = base.F64_div(f, base.F64_add(f, float64(2)))
	F = base.F64_mul(E, E)
	g = base.F64_mul(F, F)
	aq = base.F64_add(base.F64_mul(E, base.F64_add(C, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(F, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), base.F64_sub(base.F64_sub(f, D), C))
	ar = base.F64_add(ap, base.F64_add(base.F64_add(ao, base.F64_sub(am, ap)), base.F64_add(base.F64_mul(aq, an), base.F64_add(base.F64_mul(al, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(aq, D), float64(2.5082946711645275e-11))))))
	goto k
Y:
	at = base.I64_reinterpret_f64(base.F64_mul(d, float64(1.8014398509481984e+16)))
	G = at
	w = -1077
	x = base.I32_wrap_i64(int64(uint64(at) >> 32))
	goto e
L:
	if base.F64_eq(d, float64(0)) != 0 {
		goto Z
	}
	if 0 <= e {
		goto Y
	}
	p = base.F64_div(base.F64_sub(d, d), float64(0))
	goto f
Z:
	p = math.Float64frombits(uint64(0xfff0000000000000))
	goto f
M:
	G = e
	w = U
	x = base.I32_wrap_i64(as)
	goto e
N:
	X = 14
	goto O
P:
	Y = j
aa:
	y = b + 160
ab:
	Z = y + 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(aa)
	if aa != 0 {
		y = Z
		goto ab
	}
	ab = Y - 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if a5 == 32 {
		Y = ab
		goto aa
	}
	ac = ab
	goto Q
S:
	ag = o + 1
	goto T
V:
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+258)) = uint8(a7)
	B = 99
	goto W
}
func Fn13276(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, bA, p, q, Q, R, S, r, T, U, V, W, X, s, c int32
	var bB, Y, bC, Z, bD, aa, bE, ab, bF, ac, bG, ad, bH, ae, bI, af int32
	var bJ, ag, bK, ah, bL, ai, bM, aj, bN, ak, bO, al, bP, am, bQ, t int32
	var an, ao, ap, k, l, aq, u, f, ar, as, at, au, b, av, aw, ax int32
	var bR, ay, bS, az, bT, aA, bU, aB, bV, aC, bW, aD, bX, aE, bY, aF int32
	var bZ, aG, b0, aH, b1, aI, b2, aJ, b3, aK, b4, aL, b5, aM, aN, b6 int32
	var n, v, aO, aP, o, w, i, x, y, aQ, aR, aS, z, aT, aU, aV int32
	var A, aW, aX, b7, B, aY, aZ, a0, a1, C, D, a2, g, a3, a4, b8 int32
	var a5, b9, a6, ca, a7, cb, E, a8, a9, ba, j, F, bb, cc, bc, bd int32
	var G, be, bf, bg, H, bh, bi, cd, I, bj, bk, bl, bm, J, K, bn int32
	var h, bo, bp, ce, bq, cf, br, cg, bs, ch, L, bt, bu, bv, N, O int32
	var bw, ci, cj, bx, by, bz, P int32
	d = l0 & 65535
	e = int32(uint32(l0) >> 16)
	if l2 == 1 {
		goto f
	}
	if l1 != 0 {
		goto g
	}
	bz = 1
h:
	P = bz
b:
	return P
f:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	p = d + bA
	if 65520 < uint32(p) {
		goto i
	}
	q = p
j:
	Q = q + e
	R = Q << 16
	if 65520 < uint32(Q) {
		goto k
	}
	S = R
l:
	P = S | q
	goto b
i:
	q = p - 65521
	goto j
k:
	S = R + 983040
	goto l
g:
	if 16 <= uint32(l2) {
		goto m
	}
	if l2 == 0 {
		j = d
		F = e
		goto c
	}
	aR = l2 & 3
	if aR == 0 {
		goto n
	}
	aS = l2
	z = l1
	aT = d
	aU = e
	aV = aR
o:
	A = 1
	aW = z + A
	aX = aS - A
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	B = aT + b7
	aY = B + aU
	aZ = aV - A
	if aZ != 0 {
		aS = aX
		z = aW
		aT = B
		aU = aY
		aV = aZ
		goto o
	}
	a0 = aX
	a1 = aW
	C = B
	D = aY
p:
	if uint32(l2) < 4 {
		j = C
		F = D
		goto c
	}
	a2 = a0
	g = a1
	a3 = C
	a4 = D
q:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	a5 = a3 + b8
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	a6 = a5 + b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	a7 = a6 + ca
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	E = a7 + cb
	a8 = E + (a7 + (a6 + (a4 + a5)))
	a9 = 4
	ba = a2 - a9
	if ba != 0 {
		a2 = ba
		g = g + a9
		a3 = E
		a4 = a8
		goto q
	}
	j = E
	F = a8
c:
	bb = 65521
	cc = base.I32_rem_u_s(F, bb)
	if 65520 < uint32(j) {
		goto r
	}
	bc = j
s:
	P = cc<<16 | bc
	goto b
d:
	bz = by<<16 | bx
	goto h
a:
	bw = 65521
	ci = base.I32_rem_u_s(O, bw)
	cj = base.I32_rem_u_s(N, bw)
	bx = cj
	by = ci
	goto d
e:
	if uint32(i) < 4 {
		N = J
		O = K
		goto a
	}
	bn = bl
	h = bm
	bo = J
	bp = K
t:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bq = bo + ce
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	br = bq + cf
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	bs = br + cg
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	L = bs + ch
	bt = L + (bs + (br + (bp + bq)))
	bu = 4
	bv = bn - bu
	if bv != 0 {
		bn = bv
		h = h + bu
		bo = L
		bp = bt
		goto t
	}
	N = L
	O = bt
	goto a
u:
	bd = i
	G = w
	be = x
	bf = y
	bg = aQ
v:
	H = 1
	bh = G + H
	bi = bd - H
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	I = be + cd
	bj = I + bf
	bk = bg - H
	if bk != 0 {
		bd = bi
		G = bh
		be = I
		bf = bj
		bg = bk
		goto v
	}
	bl = bi
	bm = bh
	J = I
	K = bj
	goto e
m:
	if 5552 <= uint32(l2) {
		goto w
	}
	ar = l1
	as = l2
	at = d
	au = e
x:
	b = ar
	av = as
	aw = at
	ax = au
y:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ay = aw + bR
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	az = ay + bS
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	aA = az + bT
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	aB = aA + bU
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	aC = aB + bV
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	aD = aC + bW
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	aE = aD + bX
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	aF = aE + bY
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	aG = aF + bZ
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	aH = aG + b0
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	aI = aH + b1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	aJ = aI + b2
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	aK = aJ + b3
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	aL = aK + b4
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	aM = aL + b5
	aN = 15
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b+aN))))
	n = aM + b6
	v = ay + ax + az + aA + aB + aC + aD + aE + aF + aG + aH + aI + aJ + aK + aL + aM + n
	aO = 16
	aP = b + aO
	o = av - aO
	if uint32(aN) < uint32(o) {
		b = aP
		av = o
		aw = n
		ax = v
		goto y
	}
	if o == 0 {
		N = n
		O = v
		goto a
	}
	w = aP
	i = o
	x = n
	y = v
z:
	aQ = i & 3
	if aQ != 0 {
		goto u
	}
	bl = i
	bm = w
	J = x
	K = y
	goto e
w:
	r = l1
	T = l2
	U = d
	V = e
A:
	W = U
	X = V
	s = 0
B:
	c = r + s
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Y = W + bB
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	Z = Y + bC
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	aa = Z + bD
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	ab = aa + bE
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	ac = ab + bF
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	ad = ac + bG
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	ae = ad + bH
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	af = ae + bI
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	ag = af + bJ
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	ah = ag + bK
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	ai = ah + bL
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	aj = ai + bM
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	ak = aj + bN
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	al = ak + bO
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	am = al + bP
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+15))))
	t = am + bQ
	an = Y + X + Z + aa + ab + ac + ad + ae + af + ag + ah + ai + aj + ak + al + am + t
	ao = s + 16
	if ao != 5552 {
		W = t
		X = an
		s = ao
		goto B
	}
	ap = 65521
	k = base.I32_rem_u_s(an, ap)
	l = base.I32_rem_u_s(t, ap)
	aq = 5552
	u = r + aq
	f = T - aq
	if 5551 < uint32(f) {
		r = u
		T = f
		U = l
		V = k
		goto A
	}
	if f == 0 {
		bx = l
		by = k
		goto d
	}
	if uint32(f) < 16 {
		w = u
		i = f
		x = l
		y = k
		goto z
	}
	ar = u
	as = f
	at = l
	au = k
	goto x
n:
	a0 = l2
	a1 = l1
	C = d
	D = e
	goto p
r:
	bc = j - bb
	goto s
}
func Fn13941(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, o, p, d, g, q, r, s, t, u, v, b, w, x, y, z int32
	var A, B, C, h, i, D, j, k, E, F, l, G, H, I, e, J int32
	var K, c, L, N, O, P, n, Q int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(f)+116))
	p = *(*int32)(unsafe.Add(a, uint32(o)+40))
	d = p & 8
	if d != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g < 772 {
		goto e
	}
	if g == 65536 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	switch q - 1 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	case 3, 4:
		goto o
	case 7:
		goto p
	case 12:
		goto q
	case 41:
		goto r
	case 42:
		goto s
	}
a:
	Fn14959(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	Fn14960(m, 8975438, 420, 8648947)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	n = 0
	Fn13931(m, l0, 10, 244, n, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	return 0
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	switch w - 1 {
	case 0:
		goto t
	default:
	case 2:
		goto u
	case 3, 4:
		goto v
	case 5:
		goto f
	case 6:
		goto g
	case 7:
		goto w
	case 9:
		goto x
	case 10:
		goto y
	case 12:
		goto z
	case 19:
		goto A
	case 49:
		goto B
	}
b:
	if l1 != 257 {
		goto a
	}
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 3
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = e
	if l0 == e {
		c = e
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J != 0 {
		c = e
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = K
i:
	L = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L & -16
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N | 9
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = b
	return 1
m:
	switch l1 - 4 {
	case 0:
		b = 10
		goto c
	default:
		goto a
	case 9:
		goto C
	case 20:
		goto D
	}
s:
	if l1 != 20 {
		goto a
	}
	b = 12
	goto c
o:
	if l1 != 15 {
		goto a
	}
	b = 43
	goto c
p:
	if l1 != 11 {
		goto a
	}
	b = 4
	goto c
r:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if r != 0 {
		goto E
	}
	switch l1 - 11 {
	case 0:
		goto F
	default:
		goto a
	case 2:
		b = 8
		goto c
	}
n:
	if l1 != 8 {
		goto a
	}
	b = 42
	goto c
q:
	if l1 != 2 {
		goto a
	}
	b = 3
	goto c
E:
	if l1 != 20 {
		goto a
	}
	b = 12
	goto c
F:
	b = 4
	goto c
C:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if t != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2616)) = 4
	u = Fn14003(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	if u == 0 {
		goto a
	}
	b = 8
	goto c
D:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+225)))
	if s&32 != 0 {
		goto a
	}
	b = 49
	goto c
d:
	return 0
t:
	if l1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 45
	return 1
y:
	if l1 != 20 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 12
	return 1
x:
	if l1 != 257 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 11
	return 1
A:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+2132))
	if I != 0 {
		goto G
	}
	if l1 != 257 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 11
	return 1
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 9
	return 1
w:
	if l1 != 14 {
		goto b
	}
	goto j
H:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+20)))
	if H&84 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 8
	return 1
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 7
	return 1
I:
	if l1 != 12 {
		goto b
	}
	goto k
g:
	switch l1 - 13 {
	case 0:
		goto H
	case 1:
		goto j
	default:
		goto b
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	l = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if l&422 != 0 {
		goto I
	}
	if l1 != 12 {
		goto g
	}
	if l&72 != 0 {
		goto k
	}
	goto g
v:
	if l1 != 22 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+2108))
	if E == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 6
	return 1
u:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if x != 0 {
		goto J
	}
	if l1 != 3 {
		goto l
	}
	if d == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 2
	return 1
B:
	if l1 != 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 3
	return 1
z:
	if l1 == 2 {
		goto K
	}
	if l1 != 3 {
		goto b
	}
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 2
	return 1
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 3
	return 1
J:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+2132))
	if y != 0 {
		goto L
	}
	if l1 != 257 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 11
	return 1
L:
	if l1 != 4 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 10
	return 1
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if z < 769 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+2200))
	if A == 0 {
		goto h
	}
	if l1 != 257 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	C = *(*int32)(unsafe.Add(a, uint32(B)+740))
	if C != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 11
		h = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+952)) = h
		return h
	}
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i)+20)))
	if D&84 == 0 {
		goto M
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if j&422 == 0 {
		goto N
	}
	if l1 != 12 {
		goto b
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 7
	return 1
M:
	if l1 != 11 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 4
	return 1
N:
	if j&72 != 0 {
		goto P
	}
	k = 0
Q:
	if k != 0 {
		goto O
	}
	if l1 != 14 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 9
	return 1
P:
	k = base.B2i32(l1 == 12)
	goto Q
G:
	if l1 != 4 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 10
	return 1
}
func Fn14397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, dY, r, dZ, d0, d1, aX, d2, d3, d4, aY, d5, h, d6, b, d7 int32
	var d8, d9, ea, eb, aZ, a0, a1, a2, w, x, G, H, I, a3, ec, ed int32
	var ee, ef, a4, a5, a6, J, a7, eg, a8, a9, ba, bb, bc, c, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, K int32
	var eh, ei, ej, ek, bK, bL, bM, d, el, em, en, eo, ep, eq, er, es int32
	var bN, L, et, bO, eu, k, e, bP, ev, bQ, ew, bR, ex, bS, ey, bT int32
	var ez, bU, bV, s, l, bW, eA, bX, bY, eB, bZ, N, eC, b0, b1, b2 int32
	var eD, b3, O, b4, b5, P, eE, b6, b7, b8, eF, Q, R, S, eG, b9 int32
	var eH, T, y, ca, cb, cc, U, cd, ce, V, W, cf, cg, X, Y, ch int32
	var Z, aa, ci, ab, ac, cj, ck, cl, cm, cn, co, cp, cq, eI, ad, cr int32
	var cs, ae, ct, af, ag, cu, ah, ai, cv, aj, ak, cw, cx, z, al, am int32
	var an, eJ, cy, eK, ao, A, cz, cA, cB, ap, cC, cD, aq, ar, cE, cF int32
	var as, at, cG, au, av, cH, aw, ax, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var eL, ay, cQ, cR, az, cS, aA, aB, cT, aC, aD, cU, aE, aF, cV, cW int32
	var B, aG, cX, cY, cZ, c0, c1, aH, c2, eM, eN, C, c3, c4, eO, c5 int32
	var D, eP, eQ, c6, eR, n, f, c7, eS, c8, eT, c9, eU, da, eV, db int32
	var eW, dc, dd, t, o, de, eX, df, dg, eY, dh, aI, eZ, di, dj, dk int32
	var e0, dl, aJ, dm, dn, aK, e1, do, dp, dq, e2, e3, e4, u, e5, e6 int32
	var aL, e7, e8, p, g, dr, e9, ds, fa, dt, fb, du, fc, dv, fd, dw int32
	var dx, v, q, dy, fe, dz, dA, ff, dB, aM, fg, dC, dD, dE, fh, dF int32
	var aN, dG, dH, aO, fi, dI, dJ, dK, fj, fk, fl, dL, dM, dN, dO, dP int32
	var fm, fn, fo, fp, i, dQ, fq, dR, aP, fr, E, dS, F, aQ, aR, dT int32
	var dU, fs, ft, aS, aT, aU, dV, fu, fv, aV, fw, fx, dW, dX, aW int32
	j = 0
	dY = m.G0
	r = dY - 16
	m.G0 = r
	dZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if dZ == j {
		goto l
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d2 == 0 {
		goto m
	}
	Fn14317(m, l3)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	h = Fn14319(m, l3)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	b = Fn14319(m, l3)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if b == 0 {
		i = j
		goto b
	}
	d8 = Fn14417(m, b, l2)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 == 0 {
		i = j
		goto b
	}
	ea = Fn14417(m, l0, l1)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea == 0 {
		i = j
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aZ <= 0 {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a1 = 0
	if a1 < a0 {
		goto o
	}
	a2 = a1
p:
	w = 1
	x = 0
	G = a2
	H = j
	I = j
	a3 = aZ
q:
	if G != 0 {
		goto r
	}
	bb = H
	bc = I
s:
	c = bc ^ -1
	bd = bb << 5
t:
	be = 1
	bf = c & be
	bg = int32(uint32(c)>>(uint(be)%32)) & bf
	bh = int32(uint32(c)>>2) & bg
	bi = int32(uint32(c)>>3) & bh
	bj = int32(uint32(c)>>4) & bi
	bk = int32(uint32(c)>>5) & bj
	bl = int32(uint32(c)>>6) & bk
	bm = int32(uint32(c)>>7) & bl
	bn = int32(uint32(c)>>8) & bm
	bo = int32(uint32(c)>>9) & bn
	bp = int32(uint32(c)>>10) & bo
	bq = int32(uint32(c)>>11) & bp
	br = int32(uint32(c)>>12) & bq
	bs = int32(uint32(c)>>13) & br
	bt = int32(uint32(c)>>14) & bs
	bu = int32(uint32(c)>>15) & bt
	bv = int32(uint32(c)>>16) & bu
	bw = int32(uint32(c)>>17) & bv
	bx = int32(uint32(c)>>18) & bw
	by = int32(uint32(c)>>19) & bx
	bz = int32(uint32(c)>>20) & by
	bA = int32(uint32(c)>>21) & bz
	bB = int32(uint32(c)>>22) & bA
	bC = int32(uint32(c)>>23) & bB
	bD = int32(uint32(c)>>24) & bC
	bE = int32(uint32(c)>>25) & bD
	bF = int32(uint32(c)>>26) & bE
	bG = int32(uint32(c)>>27) & bF
	bH = int32(uint32(c)>>28) & bG
	bI = int32(uint32(c)>>29) & bH
	bJ = int32(uint32(c)>>30) & bI
	K = bd | bf + bg + bh + bi + bj + bk + bl + bm + bn + bo + bp + bq + br + bs + bt + bu + bv + bw + bx + by + bz + bA + bB + bC + bD + bE + bF + bG + bH + bI + bJ + int32(uint32(c)>>31)&bJ
	eh = Fn14421(m, l0, l0, K)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if eh == 0 {
		i = j
		goto b
	}
	ej = Fn14421(m, b, b, K)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ej == 0 {
		i = j
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bL < bK {
		goto u
	}
	bM = bL
v:
	d = bM + 1
	el = Fn14345(m, l0, d)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if el == 0 {
		i = j
		goto b
	}
	en = Fn14345(m, b, d)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if en == 0 {
		i = j
		goto b
	}
	ep = Fn14345(m, h, d)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if ep == 0 {
		i = j
		goto b
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	bN = -1
	L = 0
	et = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eu = m.G0
	k = eu - 16
	if (es^bN)&1 != 0 {
		goto w
	}
	e = L
x:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	bP = e & (bO ^ et)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bO ^ bP
	ev = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ev ^ bP
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	bR = e & (bQ ^ ew)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bQ ^ bR
	ex = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ex ^ bR
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	bT = e & (bS ^ ey) & 4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bS ^ bT
	ez = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ez ^ bT
	if d <= 0 {
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 1 {
		goto y
	}
	b4 = L
z:
	b5 = b4 << 2
	P = bU + b5
	eE = *(*int32)(unsafe.Add(a, uint32(P)))
	b6 = b5 + bV
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	b8 = e & (b7 ^ eE)
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7 ^ b8
	eF = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = eF ^ b8
c:
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = R - 1
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if eG&4 != 0 {
		goto A
	}
	if R == 0 {
		goto B
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(eI+S<<2)))
	cr = 0
	cs = 16
	ae = int32(uint32(ad) >> (uint(cs) % 32))
	if ae != 0 {
		goto C
	}
	ct = cr
D:
	if ae != 0 {
		goto E
	}
	af = ad
F:
	ag = int32(uint32(af) >> 8)
	if ag != 0 {
		goto G
	}
	cu = 0
H:
	if ag != 0 {
		goto I
	}
	ah = af
J:
	ai = int32(uint32(ah) >> 4)
	if ai != 0 {
		goto K
	}
	cv = 0
L:
	if ai != 0 {
		goto M
	}
	aj = ah
N:
	ak = int32(uint32(aj) >> 2)
	if ak != 0 {
		goto O
	}
	cw = 0
P:
	if ak != 0 {
		goto Q
	}
	cx = aj
R:
	z = S<<5 | base.B2i32(ad != cr) | ct | cu | cv | cw + base.B2i32(1 < uint32(cx))
d:
	al = 0
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = am - 1
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if eJ&4 != 0 {
		goto S
	}
	if am == 0 {
		goto T
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b)))
	ay = *(*int32)(unsafe.Add(a, uint32(eL+an<<2)))
	cQ = 0
	cR = 16
	az = int32(uint32(ay) >> (uint(cR) % 32))
	if az != 0 {
		goto U
	}
	cS = cQ
V:
	if az != 0 {
		goto W
	}
	aA = ay
X:
	aB = int32(uint32(aA) >> 8)
	if aB != 0 {
		goto Y
	}
	cT = 0
Z:
	if aB != 0 {
		goto aa
	}
	aC = aA
ab:
	aD = int32(uint32(aC) >> 4)
	if aD != 0 {
		goto ac
	}
	cU = 0
ad:
	if aD != 0 {
		goto ae
	}
	aE = aC
af:
	aF = int32(uint32(aE) >> 2)
	if aF != 0 {
		goto ag
	}
	cV = 0
ah:
	if aF != 0 {
		goto ai
	}
	cW = aE
aj:
	B = an<<5 | base.B2i32(ay != cQ) | cS | cT | cU | cV + base.B2i32(1 < uint32(cW))
e:
	if B < z {
		goto ak
	}
	aG = B
al:
	if aG < -1 {
		goto am
	}
	cX = 3
	cY = aG*cX + cX
	cZ = 0
	if cZ < cY {
		goto an
	}
	c0 = cZ
ao:
	c1 = 1
	aH = c1
	c2 = c0 + c1
ap:
	eM = *(*int32)(unsafe.Add(a, uint32(b)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	C = 0
	c3 = C - aH
	c4 = 31
	eO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c5 = -1
	D = eN & int32(uint32(c3)>>(uint(c4)%32)) & (int32(uint32(eO-1)>>(uint(c4)%32)) ^ c5)
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D ^ eP
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eR = m.G0
	n = eR - 16
	if D != 0 {
		goto aq
	}
	f = C
ar:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	c7 = f & (c6 ^ eQ)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c6 ^ c7
	eS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eS ^ c7
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	c9 = f & (c8 ^ eT)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c8 ^ c9
	eU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eU ^ c9
	da = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	db = f & (da ^ eV) & 4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = da ^ db
	eW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eW ^ db
	if d <= 0 {
		goto f
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)))
	dd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 1 {
		goto as
	}
	dm = C
at:
	dn = dm << 2
	aK = dc + dn
	e1 = *(*int32)(unsafe.Add(a, uint32(aK)))
	do = dn + dd
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	dq = f & (dp ^ e1)
	*(*int32)(unsafe.Add(a, uint32(do))) = dp ^ dq
	e2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = e2 ^ dq
f:
	e3 = Fn14380(m, h, b, l0)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if e3 == 0 {
		goto au
	}
	u = 0
	e5 = *(*int32)(unsafe.Add(a, uint32(b)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e8 = m.G0
	p = e8 - 16
	if e6&int32(uint32(u-aL)>>31) != 0 {
		goto av
	}
	g = u
aw:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	dr = g & (aL ^ e7)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL ^ dr
	e9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e9 ^ dr
	ds = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	dt = g & (ds ^ fa)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ds ^ dt
	fb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = fb ^ dt
	du = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fc = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	dv = g & (du ^ fc) & 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = du ^ dv
	fd = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = fd ^ dv
	if d <= 0 {
		goto g
	}
	dw = *(*int32)(unsafe.Add(a, uint32(h)))
	dx = *(*int32)(unsafe.Add(a, uint32(b)))
	if d != 1 {
		goto ax
	}
	dG = u
ay:
	dH = dG << 2
	aO = dw + dH
	fi = *(*int32)(unsafe.Add(a, uint32(aO)))
	dI = dH + dx
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	dK = g & (dJ ^ fi)
	*(*int32)(unsafe.Add(a, uint32(dI))) = dJ ^ dK
	fj = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = fj ^ dK
g:
	fk = Fn14418(m, b, b)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	if fk == 0 {
		i = u
		goto b
	}
	dL = 0
	if D != 0 {
		goto az
	}
	dM = aH
aA:
	dN = 1
	dO = c2 - dN
	if dO != 0 {
		aH = (dL-D)&c3 | dM + dN
		c2 = dO
		goto ap
	}
am:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dP
	fm = Fn14419(m, l0, l0, K)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	if fm == 0 {
		i = dP
		goto b
	}
	fo = Fn14418(m, l0, l0)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	i = base.B2i32(fo != 0)
b:
	if l3 != 0 {
		goto aB
	}
h:
	aW = i
i:
	m.G0 = r + 16
	return aW
l:
	d0 = Fn14344(m, l0, l1)
	a = m.M
	d1 = m.ExcPending
	if d1 == 0 {
		aX = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aX
		aW = base.B2i32(d0 != aX)
		goto i
	}
a:
	return 0
m:
	d3 = Fn14344(m, l0, l2)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aY
	aW = base.B2i32(d3 != aY)
	goto i
n:
	c = -1
	bd = 0
	goto t
o:
	a2 = a0
	goto p
r:
	ec = *(*int32)(unsafe.Add(a, uint32(b)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec+x)))
	ee = *(*int32)(unsafe.Add(a, uint32(l0)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee+x)))
	a4 = w - 1
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = a4
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = a5 - w
	a6 = ed | ef
	if a6 != 0 {
		goto aC
	}
	J = w
aD:
	a7 = J + H
	eg = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a8 = eg&a6 | I&a4
	a9 = 1
	ba = a3 - a9
	if ba != 0 {
		w = J
		x = x + 4
		G = G - a9
		H = a7
		I = a8
		a3 = ba
		goto q
	}
	bb = a7
	bc = a8
	goto s
aC:
	J = a5
	goto aD
u:
	bM = bK
	goto v
w:
	e = bN
	goto x
y:
	s = bV
	l = bU
	bW = L
aE:
	eA = *(*int32)(unsafe.Add(a, uint32(l)))
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	bY = e & (bX ^ eA)
	*(*int32)(unsafe.Add(a, uint32(s))) = bX ^ bY
	eB = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = eB ^ bY
	bZ = 4
	N = l + bZ
	eC = *(*int32)(unsafe.Add(a, uint32(N)))
	b0 = s + bZ
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	b2 = e & (b1 ^ eC)
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1 ^ b2
	eD = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = eD ^ b2
	b3 = 8
	O = bW + 2
	if d&2147483646 != O {
		s = s + b3
		l = l + b3
		bW = O
		goto aE
	}
	if d&1 == 0 {
		goto c
	}
	b4 = O
	goto z
A:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < b9 {
		goto aF
	}
	cp = Q
aG:
	if R != 0 {
		goto aH
	}
	cq = 0
aI:
	z = cq
	goto d
aF:
	eH = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = eH
	y = S
	ca = Q
	cb = b9
	cc = Q
aJ:
	if y != 0 {
		goto aK
	}
	U = -1
aL:
	cd = 0
	ce = 16
	V = *(*int32)(unsafe.Add(a, uint32(T)))
	W = int32(uint32(V) >> (uint(ce) % 32))
	if W != 0 {
		goto aM
	}
	cf = cd
aN:
	cg = 0
	if W != 0 {
		goto aO
	}
	X = V
aP:
	Y = int32(uint32(X) >> 8)
	if Y != 0 {
		goto aQ
	}
	ch = cg
aR:
	if Y != 0 {
		goto aS
	}
	Z = X
aT:
	aa = int32(uint32(Z) >> 4)
	if aa != 0 {
		goto aU
	}
	ci = 0
aV:
	if aa != 0 {
		goto aW
	}
	ab = Z
aX:
	ac = int32(uint32(ab) >> 2)
	if ac != 0 {
		goto aY
	}
	cj = 0
aZ:
	if ac != 0 {
		goto a0
	}
	ck = ab
a1:
	if y != 0 {
		goto a2
	}
	cl = cf | base.B2i32(V != cg) | ch | ci | cj + base.B2i32(1 < uint32(ck))
a3:
	cm = (U^-1)&32 + ca + cl
	cn = 1
	co = cb - cn
	if co != 0 {
		T = T + 4
		y = y - cn
		ca = cm
		cb = co
		cc = U
		goto aJ
	}
	cp = cm
	goto aG
aK:
	U = cc
	goto aL
aM:
	cf = ce
	goto aN
aO:
	X = W
	goto aP
aQ:
	ch = 8
	goto aR
aS:
	Z = Y
	goto aT
aU:
	ci = 4
	goto aV
aW:
	ab = aa
	goto aX
aY:
	cj = 2
	goto aZ
a0:
	ck = ac
	goto a1
a2:
	cl = cd
	goto a3
aH:
	cq = cp
	goto aI
B:
	z = 0
	goto d
C:
	ct = cs
	goto D
E:
	af = ae
	goto F
G:
	cu = 8
	goto H
I:
	ah = ag
	goto J
K:
	cv = 4
	goto L
M:
	aj = ai
	goto N
O:
	cw = 2
	goto P
Q:
	cx = ak
	goto R
S:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < cy {
		goto a4
	}
	cO = al
a5:
	if am != 0 {
		goto a6
	}
	cP = 0
a7:
	B = cP
	goto e
a4:
	eK = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = eK
	A = an
	cz = al
	cA = cy
	cB = al
a8:
	if A != 0 {
		goto a9
	}
	ap = -1
ba:
	cC = 0
	cD = 16
	aq = *(*int32)(unsafe.Add(a, uint32(ao)))
	ar = int32(uint32(aq) >> (uint(cD) % 32))
	if ar != 0 {
		goto bb
	}
	cE = cC
bc:
	cF = 0
	if ar != 0 {
		goto bd
	}
	as = aq
be:
	at = int32(uint32(as) >> 8)
	if at != 0 {
		goto bf
	}
	cG = cF
bg:
	if at != 0 {
		goto bh
	}
	au = as
bi:
	av = int32(uint32(au) >> 4)
	if av != 0 {
		goto bj
	}
	cH = 0
bk:
	if av != 0 {
		goto bl
	}
	aw = au
bm:
	ax = int32(uint32(aw) >> 2)
	if ax != 0 {
		goto bn
	}
	cI = 0
bo:
	if ax != 0 {
		goto bp
	}
	cJ = aw
bq:
	if A != 0 {
		goto br
	}
	cK = cE | base.B2i32(aq != cF) | cG | cH | cI + base.B2i32(1 < uint32(cJ))
bs:
	cL = (ap^-1)&32 + cz + cK
	cM = 1
	cN = cA - cM
	if cN != 0 {
		ao = ao + 4
		A = A - cM
		cz = cL
		cA = cN
		cB = ap
		goto a8
	}
	cO = cL
	goto a5
a9:
	ap = cB
	goto ba
bb:
	cE = cD
	goto bc
bd:
	as = ar
	goto be
bf:
	cG = 8
	goto bg
bh:
	au = at
	goto bi
bj:
	cH = 4
	goto bk
bl:
	aw = av
	goto bm
bn:
	cI = 2
	goto bo
bp:
	cJ = ax
	goto bq
br:
	cK = cC
	goto bs
a6:
	cP = cO
	goto a7
T:
	B = 0
	goto e
U:
	cS = cR
	goto V
W:
	aA = az
	goto X
Y:
	cT = 8
	goto Z
aa:
	aC = aB
	goto ab
ac:
	cU = 4
	goto ad
ae:
	aE = aD
	goto af
ag:
	cV = 2
	goto ah
ai:
	cW = aF
	goto aj
ak:
	aG = z
	goto al
an:
	c0 = cY
	goto ao
au:
	i = 0
	goto b
aq:
	f = c5
	goto ar
as:
	t = dd
	o = dc
	de = C
bt:
	eX = *(*int32)(unsafe.Add(a, uint32(o)))
	df = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	dg = f & (df ^ eX)
	*(*int32)(unsafe.Add(a, uint32(t))) = df ^ dg
	eY = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = eY ^ dg
	dh = 4
	aI = o + dh
	eZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	di = t + dh
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	dk = f & (dj ^ eZ)
	*(*int32)(unsafe.Add(a, uint32(di))) = dj ^ dk
	e0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = e0 ^ dk
	dl = 8
	aJ = de + 2
	if d&2147483646 != aJ {
		t = t + dl
		o = o + dl
		de = aJ
		goto bt
	}
	if d&1 == 0 {
		goto f
	}
	dm = aJ
	goto at
av:
	g = -1
	goto aw
ax:
	v = dx
	q = dw
	dy = u
bu:
	fe = *(*int32)(unsafe.Add(a, uint32(q)))
	dz = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	dA = g & (dz ^ fe)
	*(*int32)(unsafe.Add(a, uint32(v))) = dz ^ dA
	ff = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ff ^ dA
	dB = 4
	aM = q + dB
	fg = *(*int32)(unsafe.Add(a, uint32(aM)))
	dC = v + dB
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	dE = g & (dD ^ fg)
	*(*int32)(unsafe.Add(a, uint32(dC))) = dD ^ dE
	fh = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = fh ^ dE
	dF = 8
	aN = dy + 2
	if d&2147483646 != aN {
		v = v + dF
		q = q + dF
		dy = aN
		goto bu
	}
	if d&1 == 0 {
		goto g
	}
	dG = aN
	goto ay
az:
	dM = dL
	goto aA
aB:
	dQ = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if dQ != 0 {
		goto bv
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	dR = fq - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = dR
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	fr = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	E = *(*int32)(unsafe.Add(a, uint32(fr+dR<<2)))
	if uint32(aP) <= uint32(E) {
		goto j
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	F = aP - E
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = dS - F
	aQ = 1
	aR = (dS - aQ) & 15
	if F&aQ == 0 {
		aS = F
		aT = aR
		goto k
	}
	dT = 1
	dU = F - dT
	if aR != 0 {
		aS = dU
		aT = aR - dT
		goto k
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ft
	aS = dU
	aT = 15
k:
	if aP == E+aQ {
		goto j
	}
	aU = aT
	dV = aS
bw:
	if aU == 0 {
		goto bx
	}
	aV = aU - 1
by:
	if aV != 0 {
		goto bz
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = fx
	dW = 15
bA:
	dX = dV - 2
	if dX != 0 {
		aU = dW
		dV = dX
		goto bw
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = E
	goto h
bv:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = dQ - 1
	goto h
bx:
	fu = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = fv
	aV = 15
	goto by
bz:
	dW = aV - 1
	goto bA
}
func Fn14478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, as, b, i, at, au, av, U, aw, ax, ay, v, j, k, p, g int32
	var C, V, W, q, X, az, aA, aB, r, aC, D, E, w, h, f, aD int32
	var c, F, aE, Y, Z, G, aF, aa, H, aG, ab, I, aH, ac, J, aI int32
	var ad, ae, aJ, n, aK, af, l, o, ag, K, ah, aL, ai, aM, aj, aN int32
	var aO, aP, aQ, aR, s, t, aS, ak, al, am, an, x, u, y, L, z int32
	var aT, aU, ao, N, O, aV, P, aW, Q, ap, aX, A, R, S, T, d int32
	var e, aY, aZ, aq, a0, a1, a2, a3, a4, a5, ar int32
	_, _, _, _, _ = ax, aN, aP, a1, a4
	B = 0
	as = m.G0
	b = as - 16
	m.G0 = b
	i = Fn14432(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if i == 0 {
		goto k
	}
	ax = Fn14963(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	v = B
	j = B
	k = B
e:
	p = 2
	g = v
f:
	C = g - j
	if uint32(C) <= uint32(p) {
		goto l
	}
	h = C
	f = g
m:
	aD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = aD + j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if uint32(h) < 2 {
		goto n
	}
	F = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Y = 31
	if aE&Y != Y {
		goto o
	}
	Z = h - 2
	if Z == 0 {
		n = F
		goto d
	}
	G = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	aF = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if 0 <= aF {
		l = G
		o = Z
		goto c
	}
	aa = h - 3
	if aa == 0 {
		n = G
		goto d
	}
	H = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	aG = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if 0 <= aG {
		l = H
		o = aa
		goto c
	}
	ab = h - 4
	if ab == 0 {
		n = H
		goto d
	}
	I = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	aH = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	if 0 <= aH {
		l = I
		o = ab
		goto c
	}
	ac = h - 5
	if ac == 0 {
		n = I
		goto d
	}
	J = c + 5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	aI = int32(*(*int8)(unsafe.Add(a, uint32(c)+4)))
	if 0 <= aI {
		l = J
		o = ac
		goto c
	}
	ad = h - 6
	if ad == 0 {
		n = J
		goto d
	}
	ae = c + 6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	if 0 <= aJ {
		l = ae
		o = ad
		goto c
	}
	d = 123
	e = 190
b:
	Fn14959(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn14960(m, 8978721, e, 8634813)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	aq = 0
	Fn14961(m, 13, d, aq, aq)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
h:
	a1 = Fn14966(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn14433(m, i)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
p:
	ar = -1
q:
	m.G0 = b + 16
	return ar
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	a4 = Fn14966(m)
	a = m.M
	a5 = m.ExcPending
	if a5 == 0 {
		ar = T
		goto q
	}
a:
	return 0
k:
	Fn14959(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn14960(m, 8978721, 125, 8634813)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	U = 0
	Fn14961(m, 13, 524295, U, U)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto p
s:
	if 0 <= T {
		goto r
	}
	d = 155
	e = 314
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	ah = Fn14075(m, b+12, b+8, b+4, b, h)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if ah&128 != 0 {
		goto u
	}
v:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = aR - c + j
	if ah&1 != 0 {
		goto w
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == 0 {
		goto g
	}
	if t != 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aS != 0 {
		goto g
	}
	ak = k - 1
	if ak != 0 {
		v = f
		j = s
		k = ak
		goto e
	}
	T = s
x:
	goto s
l:
	V = 524295
	W = 138
	q = p - C
	X = q + g
	if uint32(X) < uint32(q) {
		d = V
		e = W
		goto b
	}
	az = Fn14435(m, i, X)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		d = V
		e = W
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	r = Fn14239(m, l0, aB+g, q)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if r <= 0 {
		goto y
	}
	w = r + g
	if uint32(w) < uint32(r) {
		goto z
	}
	if uint32(r) < uint32(q) {
		p = q
		g = w
		goto f
	}
	h = w - j
	f = w
	goto m
y:
	D = 142
	E = 157
	if g != j {
		d = D
		e = E
		goto b
	}
	if r != 0 {
		d = D
		e = E
		goto b
	}
	if k != 0 {
		d = D
		e = E
		goto b
	}
	goto h
z:
	d = 155
	e = 163
	goto b
n:
	d = 142
	e = 179
	goto b
c:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if 0 <= ag {
		goto i
	}
	K = ag & 127
	if 4 < uint32(K) {
		goto A
	}
	if uint32(K) <= uint32(o-1) {
		goto i
	}
	p = l - c + K + 1
	g = f
	goto f
o:
	l = F
	o = h - 1
	goto c
d:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if aK < 0 {
		goto B
	}
	af = 2
C:
	p = n - c + af
	g = f
	goto f
B:
	af = 3
	goto C
i:
	goto t
A:
	d = 155
	e = 216
	goto b
u:
	ai = Fn14952(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if ai < 0 {
		goto D
	}
	aj = 8388607
E:
	if aj&ai != 155 {
		goto h
	}
	aN = Fn14964(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn14963(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto v
D:
	aj = 2147483647
	goto E
w:
	if k != -1 {
		v = f
		j = s
		k = k + 1
		goto e
	}
	d = 123
	e = 246
	goto b
g:
	al = f - s
	if uint32(t) <= uint32(al) {
		A = t
		R = f
		goto j
	}
	am = 155
	an = 266
	x = t - al
	if x < 0 {
		d = am
		e = an
		goto b
	}
	if uint32(f^-1) < uint32(x) {
		d = am
		e = an
		goto b
	}
	if x == 0 {
		A = t
		R = f
		goto j
	}
	u = 16384
	y = x
	L = f
F:
	if uint32(y) < uint32(u) {
		goto G
	}
	z = u
H:
	aT = Fn14435(m, i, z+L)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		goto I
	}
	ao = y - z
	N = z
	O = L
J:
	aV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	P = Fn14239(m, l0, aV+O, N)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if P <= 0 {
		goto K
	}
	Q = P + O
	ap = N - P
	if ap != 0 {
		N = ap
		O = Q
		goto J
	}
	if ao != 0 {
		u = u << (uint(base.B2i32(uint32(u) < 1073741823)) % 32)
		y = ao
		L = Q
		goto F
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = aX
	R = Q
j:
	S = A + s
	if uint32(S) < uint32(A) {
		goto L
	}
	if k != 0 {
		v = R
		j = S
		goto e
	}
	T = S
	goto x
G:
	z = y
	goto H
I:
	d = 524295
	e = 280
	goto b
K:
	d = 142
	e = 287
	goto b
L:
	d = 155
	e = 302
	goto b
}
func Fn14574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, R, k, s, S, T, U, D, V, b, W, X, Y, E, Z, t int32
	var aa, ab, F, ac, ad, ae, G, af, ag, u, ah, ai, n, aj, ak, al int32
	var H, am, I, an, ao, ap, aq, ar, as, at, J, au, av, aw, ax, ay int32
	var az, aA, aB, aC, v, aD, aE, w, c, o, d, aF, r, aG, aH, aI int32
	var x, aJ, K, aK, aL, aM, L, aN, aO, y, aP, aQ, aR, N, aS, p int32
	var aT, aU, aV, aW, aX, e, f, g, aY, aZ, O, a0, P, a1, a2, a3 int32
	var z, a4, a5, A, a6, q, a7, a8, a9, B, ba, bb, bc, bd, be, bf int32
	var bg, C, bh, bi, h, i, j, bj, bk, bl, Q int32
	_, _ = av, az
	l = 0
	R = m.G0
	k = R - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = l2
	s = Fn15102(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if s == 0 {
		goto i
	}
	b = Fn14131(m, 23348920)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if b == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aa = Fn16067(m, s)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aa
	F = Fn14131(m, 23328344)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = F
	if F == 0 {
		goto k
	}
	if l0 == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = ag
m:
	if u <= 0 {
		goto d
	}
	ah = Fn16293(m, l3, k, u, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if 0 < ah {
		goto d
	}
	h = 0
	i = l
	j = b
b:
	Fn15059(m, h)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn14126(m, j, 23348920)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn14172(m, i)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Q = 0
n:
	m.G0 = k + 32
	return Q
e:
	h = l
	i = l
	j = 0
	goto b
a:
	return 0
i:
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8988433, 64, 8419189)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	D = 0
	Fn14961(m, 13, 108, D, D)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto e
j:
	Fn14959(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn14960(m, 8988433, 69, 8419189)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	E = 0
	Fn14961(m, 13, 524301, E, E)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto e
k:
	Fn14959(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn14960(m, 8988433, 77, 8419189)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	G = 0
	Fn14961(m, 13, 524301, G, G)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = 0
	i = l
	j = b
	goto b
d:
	n = Fn15058(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if n == 0 {
		goto o
	}
	I = 0
	an = Fn15060(m, n, l0, I, k, I)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		h = n
		i = l
		j = b
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aq = Fn15095(m, n, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq <= 0 {
		goto p
	}
	av = Fn14963(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if l2 != -1 {
		goto f
	}
	ax = Fn15074(m, n, 7, 0, k+28)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if 0 < ax {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = 799
f:
	az = Fn14964(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn15059(m, n)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if s == 37 {
		goto q
	}
	v = -1
r:
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14172(m, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)+28))
	c = 0
	o = 524301
	d = Fn14131(m, 23349000)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if d == 0 {
		e = c
		f = o
		g = 189
		goto c
	}
	r = Fn14086(m, 4)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if r == 0 {
		e = c
		f = o
		g = 193
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = r
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = 4
	x = Fn15838(m, 16, 8988433, 206)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = x
	if x == 0 {
		P = c
		goto s
	}
	K = 16
	*(*int32)(unsafe.Add(a, uint32(r))) = K
	aK = Fn16293(m, l3, x, K, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK <= 0 {
		goto t
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l1 <= 0 {
		goto u
	}
	L = l1
v:
	aN = Fn14032(m, aM, L)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		e = c
		f = o
		g = 222
		goto c
	}
	if v <= 0 {
		goto g
	}
	y = Fn14086(m, 2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	if y == 0 {
		e = c
		f = o
		g = 230
		goto c
	}
	aQ = Fn14032(m, y, v)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		goto g
	}
	e = c
	f = o
	g = 234
c:
	Fn14959(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn14960(m, 8988433, g, 8419482)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	O = 0
	Fn14961(m, 13, f, O, O)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	P = e
s:
	Fn14126(m, d, 23349000)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn14172(m, P)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	z = 0
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z == 0 {
		goto x
	}
	q = Fn14131(m, 23328664)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if q == 0 {
		goto y
	}
	bb = Fn16067(m, 161)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bb
	bd = Fn14071(m, 23348920, b, q+4)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto z
	}
	Fn14126(m, b, 23348920)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Q = q
	goto n
l:
	u = 0
	goto m
o:
	Fn14959(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn14960(m, 8988433, 92, 8419189)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	H = 0
	Fn14961(m, 13, 524294, H, H)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = 0
	i = l
	j = b
	goto b
p:
	Fn14959(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn14960(m, 8988433, 100, 8419189)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	J = 0
	Fn14961(m, 13, 114, J, J)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	h = n
	i = l
	j = b
	goto b
q:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = aC
	goto r
A:
	Fn14126(m, d, 23349000)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	z = p
	goto w
t:
	e = c
	f = 524324
	g = 214
	goto c
u:
	L = 2048
	goto v
g:
	if w <= 0 {
		goto h
	}
	if w == 163 {
		goto h
	}
	N = Fn14174(m, w, 5, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	if N == 0 {
		e = c
		f = 524299
		g = 243
		goto c
	}
h:
	p = Fn14131(m, 23328664)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if p == 0 {
		goto B
	}
	aU = Fn16067(m, 69)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	aW = Fn14071(m, 23349000, d, p+4)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto A
	}
	e = p
	f = o
	g = 262
	goto c
B:
	e = c
	f = 524299
	g = 252
	goto c
x:
	Fn14959(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn14960(m, 8988433, 130, 8419189)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	A = 0
	Fn14961(m, 13, 524301, A, A)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	h = 0
	i = A
	j = b
	goto b
y:
	Fn14959(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn14960(m, 8988433, 137, 8419189)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	B = 0
	Fn14961(m, 13, 524299, B, B)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	h = 0
	i = B
	j = b
	goto b
z:
	Fn14959(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn14960(m, 8988433, 147, 8419189)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	C = 0
	Fn14961(m, 13, 524301, C, C)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	h = C
	i = q
	j = b
	goto b
}
func Fn14895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, bf, b, c, bg, bh, ai, bi, bj, o, bk, aj, ak, bl, G, w int32
	var bm, bn, bo, p, bp, s, bq, br, al, bs, bt, bu, bv, bw, am, H int32
	var an, bx, ao, ap, t, u, by, bz, bA, q, bB, aq, I, ar, bC, as int32
	var at, J, bD, bE, au, K, av, bF, aw, ax, L, bG, bH, ay, N, az int32
	var bI, aA, aB, O, bJ, bK, aC, x, P, bL, Q, bM, aD, aE, bN, aF int32
	var bO, y, R, bP, S, bQ, aG, aH, bR, aI, bS, z, T, bT, U, bU int32
	var aJ, aK, bV, aL, bW, bX, bY, aM, A, V, bZ, W, b0, aN, aO, b1 int32
	var aP, h, i, r, b2, aQ, X, b3, b4, b5, aR, b6, n, b7, b8, b9 int32
	var aS, ca, aT, Y, j, k, Z, B, cb, cc, cd, g, ce, cf, cg, ch int32
	var aa, v, ab, aU, aV, C, ac, ci, ad, cj, aW, aX, ck, aY, cl, cm int32
	var aZ, cn, co, a0, D, ae, cp, af, cq, a1, a2, cr, a3, a4, cs, ct int32
	var cu, E, ag, cv, ah, cw, a5, a6, cx, a7, cy, cz, a8, cA, cB, cC int32
	var cD, cE, cF, cG, a9, cH, cI, F, cJ, cK, ba, cL, cM, bb, cN, cO int32
	var cP, cQ, cR, l, bc, bd, e, f, cS, cT, cU, cV, cW int32
	var be int64
	_, _, _, _, _, _ = cy, cC, cN, cP, cS, cV
	d = 0
	bf = m.G0
	b = bf - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	ai = 1
	bi = bh | ai
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(bi)
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bj + ai
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l0 == d {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = 0
	if o == w {
		p = w
		goto f
	}
	if G < 0 {
		p = w
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if bm <= G {
		p = w
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+G<<2)))
	p = bo
f:
	if p != 0 {
		goto r
	}
	s = d
s:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	br = bq & 253
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(br)
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if al == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bt = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, p, l0, bs)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt <= 0 {
		goto j
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	bw = bv | 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(bw)
	e = 1
	f = d
b:
	cS = Fn14884(m, f)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cV = Fn14230(m, cU)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	m.G0 = b + 32
	return e
c:
	e = 0
	f = d
	goto b
e:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b2 == 0 {
		goto c
	}
	aQ = 0
	X = Fn14237(m, i, 133, aQ, aQ)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if X < 0 {
		goto t
	}
	n = Fn14885(m, i)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if n == 0 {
		goto u
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aT <= 0 {
		goto v
	}
	Y = aT + 1
	j = h
w:
	k = 0
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = Y - 2
	if Z == k {
		g = k
		goto g
	}
	if B < 0 {
		g = k
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cb <= B {
		g = k
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+B<<2)))
	g = cd
g:
	if g != 0 {
		goto x
	}
	aa = k
	v = k
	ab = k
	aU = k
y:
	if r == 0 {
		goto z
	}
	cl = Fn14918(m, r, aa, g+16)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl == 0 {
		l = j
		goto d
	}
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aZ != 0 {
		goto A
	}
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a0 != 0 {
		goto C
	}
D:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if a4&4 != 0 {
		goto h
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cs == 0 {
		goto h
	}
	if v == 0 {
		goto h
	}
	ct = a4 | 4
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(ct)
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = v
	ag = cu
E:
	cv = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	ah = Fn15801(m, cv)
	a = m.M
	cw = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	a5 = Fn15801(m, cw)
	a = m.M
	if ah != a5 {
		a7 = a5
		goto F
	}
	a6 = 1
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if cx != 0 {
		E = E + a6
		ag = ag + a6
		goto E
	}
	a7 = ah
F:
	if ah-a7 != 0 {
		l = j
		goto d
	}
h:
	cy = Fn14237(m, i, 128, X, 0)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	a8 = 0
	cA = Fn14237(m, i, 133, a8, a8)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA != X {
		e = j
		f = n
		goto b
	}
	cC = Fn14963(m)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	cG = cE&251 | cF&4
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(cG)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(ab)+52))
	F = m.T0[cI].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, aU, n, cH, 9713, b+12, 9714, a9+28)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	ba = cK & 2
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	cM = ba | cL&253
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(cM)
	if ba != 0 {
		goto G
	}
	bb = F
H:
	if bb == 0 {
		goto I
	}
	cP = Fn14964(m)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if cR&1 != 0 {
		e = F
		f = n
		goto b
	}
	l = F
d:
	bc = 1
	bd = Y - bc
	if uint32(bc) < uint32(bd) {
		Y = bd
		j = l
		goto w
	}
	e = l
	f = n
	goto b
q:
	if o != 0 {
		goto J
	}
	ak = 0
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ak
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = d
	i = bl
	r = d
	goto e
J:
	if o == 0 {
		goto L
	}
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	aj = bk
M:
	ak = aj
	goto K
L:
	aj = -1
	goto M
r:
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	s = bp
	goto s
j:
	if l0 == 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if am == 0 {
		goto l
	}
	H = l0
	an = am
N:
	bx = Fn27948(m, 8998211, an)
	a = m.M
	if bx == 0 {
		goto O
	}
	ao = H + 20
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap != 0 {
		H = ao
		an = ap
		goto N
	}
l:
	t = 0
P:
	if t == 0 {
		goto c
	}
	u = 0
	by = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if by != 5 {
		e = u
		f = d
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	q = Fn14289(m, bz, bA)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	if q == 0 {
		goto c
	}
	if l0 == 0 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aq == 0 {
		goto m
	}
	I = l0
	ar = aq
Q:
	bC = Fn27948(m, 8808780, ar)
	a = m.M
	if bC == 0 {
		goto R
	}
	as = I + 20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at != 0 {
		I = as
		ar = at
		goto Q
	}
m:
	J = 0
S:
	if J != 0 {
		goto T
	}
U:
	if l0 == 0 {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	if au == 0 {
		goto n
	}
	K = l0
	av = au
V:
	bF = Fn27948(m, 8802118, av)
	a = m.M
	if bF == 0 {
		goto W
	}
	aw = K + 20
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax != 0 {
		K = aw
		av = ax
		goto V
	}
n:
	L = 0
X:
	if L != 0 {
		goto Y
	}
Z:
	if l0 == 0 {
		goto o
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ay == 0 {
		goto o
	}
	N = l0
	az = ay
aa:
	bI = Fn27948(m, 8808633, az)
	a = m.M
	if bI == 0 {
		goto ab
	}
	aA = N + 20
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aB != 0 {
		N = aA
		az = aB
		goto aa
	}
o:
	O = 0
ac:
	if O == 0 {
		goto i
	}
	bJ = Fn15941(m, O, c)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aC == 0 {
		goto i
	}
	x = aC
	P = 8638432
ad:
	bL = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	Q = Fn15801(m, bL)
	a = m.M
	bM = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	aD = Fn15801(m, bM)
	a = m.M
	if Q != aD {
		aF = aD
		goto ae
	}
	aE = 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bN != 0 {
		x = x + aE
		P = P + aE
		goto ad
	}
	aF = Q
ae:
	if Q-aF == 0 {
		goto p
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = bO
	R = 8637626
af:
	bP = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	S = Fn15801(m, bP)
	a = m.M
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	aG = Fn15801(m, bQ)
	a = m.M
	if S != aG {
		aI = aG
		goto ag
	}
	aH = 1
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bR != 0 {
		y = y + aH
		R = R + aH
		goto af
	}
	aI = S
ag:
	if S-aI == 0 {
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = bS
	T = 8637626
ah:
	bT = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	U = Fn15801(m, bT)
	a = m.M
	bU = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	aJ = Fn15801(m, bU)
	a = m.M
	if U != aJ {
		aL = aJ
		goto ai
	}
	aK = 1
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bV != 0 {
		z = z + aK
		T = T + aK
		goto ah
	}
	aL = U
ai:
	if U-aL != 0 {
		goto i
	}
p:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	bX = bW | 4
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(bX)
i:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bY == 0 {
		h = u
		i = q
		r = s
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aM == 0 {
		h = u
		i = q
		r = s
		goto e
	}
	A = aM
	V = 8969735
aj:
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	W = Fn15801(m, bZ)
	a = m.M
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	aN = Fn15801(m, b0)
	a = m.M
	if W != aN {
		aP = aN
		goto ak
	}
	aO = 1
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if b1 != 0 {
		A = A + aO
		V = V + aO
		goto aj
	}
	aP = W
ak:
	if W-aP != 0 {
		h = u
		i = q
		r = s
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	h = u
	i = q
	r = s
	goto e
a:
	return 0
O:
	t = H
	goto P
R:
	J = I
	goto S
T:
	bD = Fn15941(m, J, b+8)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == 0 {
		goto c
	}
	goto U
W:
	L = K
	goto X
Y:
	bG = Fn15941(m, L, b+4)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		goto c
	}
	goto Z
ab:
	O = N
	goto ac
t:
	Fn14959(m)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn14960(m, 8986853, 1009, 8511468)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aR = 0
	Fn14961(m, 60, 524320, aR, aR)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	e = h
	f = d
	goto b
u:
	Fn14959(m)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Fn14960(m, 8986853, 1014, 8511468)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aS = 0
	Fn14961(m, 60, 524320, aS, aS)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	e = h
	f = 0
	goto b
v:
	e = h
	f = n
	goto b
x:
	ce = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	ch = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = ch
	v = ce
	ab = cg
	aU = cf
	goto y
z:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV == 0 {
		goto k
	}
	C = aV
	ac = aa
al:
	ci = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	ad = Fn15801(m, ci)
	a = m.M
	cj = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	aW = Fn15801(m, cj)
	a = m.M
	if ad != aW {
		aY = aW
		goto am
	}
	aX = 1
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ck != 0 {
		C = C + aX
		ac = ac + aX
		goto al
	}
	aY = ad
am:
	if ad-aY == 0 {
		goto k
	}
	l = j
	goto d
A:
	cn = Fn14917(m, ab, aZ)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn == 0 {
		l = j
		goto d
	}
	goto B
C:
	if v == 0 {
		l = j
		goto d
	}
	D = a0
	ae = v
an:
	cp = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	af = Fn15801(m, cp)
	a = m.M
	cq = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	a1 = Fn15801(m, cq)
	a = m.M
	if af != a1 {
		a3 = a1
		goto ao
	}
	a2 = 1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cr != 0 {
		D = D + a2
		ae = ae + a2
		goto an
	}
	a3 = af
ao:
	if af-a3 != 0 {
		l = j
		goto d
	}
	goto D
G:
	bb = 0
	goto H
I:
	cN = Fn14966(m)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	e = F
	f = n
	goto b
}
func Fn15128(m *base.Module, l0 int32) int32 {
	a := m.M
	var aC, b, n, aD, aE, W, X, g, y, Y, Z, aa, aF, z, aG, A int32
	var o, p, aH, aI, aJ, c, q, aK, aL, aM, aN, B, C, ab, D, ac int32
	var ad, aO, aP, ae, r, E, aQ, F, aR, af, ag, aS, ah, aT, aU, aV int32
	var ai, s, G, aW, H, aX, aj, ak, aY, al, aZ, am, a0, I, an, a1 int32
	var t, J, ao, e, a2, ap, a3, a4, aq, a5, a6, a7, a8, ar, a9, ba int32
	var h, i, as, bb, at, u, j, au, bc, av, bd, d, k, be, bf, bg int32
	var K, bh, v, L, bi, N, bj, O, P, aw, Q, bk, ax, ay, bl, bm int32
	var bn, bo, R, S, T, bp, bq, f, w, l, br, bs, bt, bu, U, bv int32
	var bw, az, bx, by, bz, V int32
	var x, bA, bB, bC, bD, aA, bE, bF, bG, aB int64
	_, _, _ = bp, bt, bv
	aC = m.G0
	b = aC - 240
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto m
	}
n:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if X <= 0 {
		goto o
	}
	g = b + 36
	y = X + 1
p:
	Y = 0
	if n == Y {
		z = Y
		goto e
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aa == Z {
		z = Z
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aa)))
	z = aF
e:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	o = y - 2
	p = 0
	if A == p {
		c = p
		goto b
	}
	if o < 0 {
		c = p
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if aH <= o {
		c = p
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+o<<2)))
	c = aJ
b:
	if c == 0 {
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = aK
	C = aM
	ab = aL
	D = aN
r:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ac
	x = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(g))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP + 1
	if n == ac {
		goto s
	}
	aT = Fn14917(m, z, D)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		goto c
	}
f:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if ai == 0 {
		goto g
	}
	if B == 0 {
		goto g
	}
	s = ai
	G = B
t:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	H = Fn15801(m, aW)
	a = m.M
	aX = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	aj = Fn15801(m, aX)
	a = m.M
	if H != aj {
		al = aj
		goto u
	}
	ak = 1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aY != 0 {
		s = s + ak
		G = G + ak
		goto t
	}
	al = H
u:
	if H-al != 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aZ + 1
g:
	am = Fn15128(m, b+32)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = I
	an = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = an
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a1
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = t
	if am != 0 {
		goto v
	}
c:
	J = 1
	ao = y - J
	if uint32(J) < uint32(ao) {
		y = ao
		goto p
	}
	f = 0
	w = J
	l = -1
d:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15841(m, br, 8986818, 734)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	if f != 0 {
		goto w
	}
x:
	bv = Fn14230(m, f)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if w != 0 {
		V = l
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	bx = *(*int32)(unsafe.Add(a, uint32(az)+24))
	by = *(*int32)(unsafe.Add(a, uint32(az)+20))
	m.T0[by].(func(*base.Module, int32))(m, bx)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	V = l
h:
	m.G0 = b + 240
	return V
m:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if aE != 0 {
		goto y
	}
	W = -1
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = W
	goto n
y:
	W = 0
	goto z
o:
	f = 0
	w = 1
	l = -1
	goto d
v:
	e = 0
	switch am + 1 {
	case 0:
		goto A
	default:
		v = e
		L = e
	case 2:
		goto B
	}
i:
	if n == 0 {
		goto C
	}
	N = Fn14229(m, 23329356)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if N != 0 {
		P = N
		aw = N
		goto j
	}
	O = 0
	R = O
	S = O
	T = O
k:
	bp = Fn14884(m, S)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	f = R
	w = base.B2i32(v == 0)
	l = T
	goto d
q:
	q = 0
	B = q
	C = q
	ab = q
	D = q
	goto r
s:
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if ae == 0 {
		goto f
	}
	r = D
	E = ae
D:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	F = Fn15801(m, aQ)
	a = m.M
	aR = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	af = Fn15801(m, aR)
	a = m.M
	if F != af {
		ah = af
		goto E
	}
	ag = 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aS != 0 {
		r = r + ag
		E = E + ag
		goto D
	}
	ah = F
E:
	if F-ah == 0 {
		goto f
	}
	goto c
a:
	return 0
l:
	f = 0
	w = 1
	l = e
	goto d
B:
	if an == 0 {
		goto F
	}
	if I != 0 {
		goto G
	}
	h = e
H:
	i = b + 32
	as = 0
	if t == as {
		at = as
		goto I
	}
	bb = Fn27955(m, t)
	a = m.M
	at = bb
I:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(i))) = 8808780
	u = b + 52
	if h != 0 {
		goto J
	}
	d = u
K:
	k = b + 12
	be = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(k))) = 8998211
	bg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bg
	bC = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(d))) = bD
	K = b + 12
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 0
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(K))) = aA
	bh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bh
	bE = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = bF
	v = 0
	L = b + 32
	goto i
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if a2 == 0 {
		V = e
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	aq = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, c, a3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a6
	if aq != 0 {
		v = aq
		L = e
		goto i
	}
	goto l
F:
	Fn14959(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn14960(m, 8986818, 664, 8511452)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ar = 0
	Fn14961(m, 59, 786691, ar, ar)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto l
G:
	ba = *(*int32)(unsafe.Add(a, uint32(I)+12))
	h = ba
	goto H
J:
	j = b + 12
	au = 0
	if h == au {
		av = au
		goto L
	}
	bc = Fn27955(m, h)
	a = m.M
	av = bc
L:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(j))) = 8802118
	bd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bd
	bA = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(u))) = bB
	d = b + 72
	goto K
j:
	Q = Fn14885(m, aw)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if Q == 0 {
		goto M
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	bl = *(*int32)(unsafe.Add(a, uint32(ay)))
	bm = *(*int32)(unsafe.Add(a, uint32(C)+52))
	bn = m.T0[bm].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, ab, Q, v, L, bl, 9817, ay+28)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	R = P
	S = Q
	T = bn
	goto k
C:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = 0
	aw = bi
	goto j
M:
	ax = 0
	R = P
	S = ax
	T = ax
	goto k
w:
	bt = Fn14237(m, f, 115, 0, b+12)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bG = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = base.I64_rotl(bG, int64(32))
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(U))) = aB
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = aB
	goto x
}
func Fn16230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var j, ax, ay, b, az, aA, aB, X, k, aC, aD, aE, aF, Y, Z, aG int32
	var f, q, r, aH, B, aa, ab, C, s, aI, d, ac, aJ, ad, aK, aL int32
	var aM, aN, aO, J, K, aP, D, ae, aQ, aR, aS, af, aT, aU, aV, aW int32
	var t, e, aX, ag, aY, L, ah, aZ, u, v, a0, a1, a2, a3, a4, ai int32
	var a5, a6, a7, a8, aj, l, a9, ak, ba, N, al, bb, bc, bd, be, w int32
	var bf, bg, E, bh, bi, x, y, bj, F, am, an, G, z, bk, n, c int32
	var bl, H, bm, g, bn, bo, bp, bq, o, O, ao, br, ap, p, P, I int32
	var bs, bt, bu, A, bv, bw, bx, by, Q, aq, bz, ar, R, as, bA, at int32
	var bB, bC, bD, bE, bF, bG, S, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var au, bQ, h, bR int32
	var i, bS, av, T, U, bT, aw, V, W int64
	_, _, _ = aU, a3, bf
	j = 0
	ax = m.G0
	m.G0 = ax - 32
	ay = m.G0
	if ay < j {
		goto p
	}
	if l0 == 0 {
		h = j
		goto b
	}
	if l2 <= 0 {
		h = j
		goto b
	}
	if l4 == 0 {
		h = j
		goto b
	}
	if l1 == 0 {
		h = j
		goto b
	}
	b = Fn15838(m, 20, 8972464, 392)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if b == 0 {
		h = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	aA = m.T0[l5].(func(*base.Module, int32) int32)(m, l4)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto q
	}
	au = 399
r:
	Fn15841(m, b, 8972464, au)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	h = 0
b:
	bR = m.G0
	m.G0 = bR + 32
	return h
p:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if X != 0 {
		goto s
	}
	Y = l6
	Z = l4
t:
	m.T0[Y].(func(*base.Module, int32))(m, Z)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
m:
	au = 224
	goto r
u:
	if l3 != 0 {
		goto v
	}
	f = 9355702
w:
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	i = base.I64_extend_i32_u(l2)
	r = 0
	if q == r {
		d = r
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aH == 0 {
		d = r
		goto c
	}
	bS = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if uint64(bS) < uint64(i) {
		d = r
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if B == 0 {
		s = B
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if aa < 2 {
		s = B
		goto f
	}
	av = base.I64_extend_i32_u(aa)
	ab = B
	T = av
	U = av<<2 - 4
x:
	C = *(*int32)(unsafe.Add(a, uint32(ab+base.I32_wrap_i64(int64(uint64(i)>>(uint(U)%64)))&15<<2)))
	if C == 0 {
		s = C
		goto f
	}
	if 2 < uint64(T) {
		ab = C
		T = T - 1
		U = U - 4
		goto x
	}
	s = C
f:
	if s == 0 {
		d = r
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s+base.I32_wrap_i64(i)&15<<2)))
	d = aI
c:
	if d != 0 {
		goto y
	}
z:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = 0
	aP = m.G0
	D = aP - 16
	m.G0 = D
	ae = Fn15762(m, J, 2)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if ae == 0 {
		t = K
		goto g
	}
	aR = Fn15752(m, J)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		t = K
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = f
	af = Fn15738(m, ae, D+4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn15752(m, J)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if af == 0 {
		t = K
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(af)+4))
	t = aW
g:
	m.G0 = D + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	e = b + 4
	if t != 0 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = Fn16247(m, aX, f)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = 0
	aZ = m.G0
	u = aZ - 16
	m.G0 = u
	v = Fn15762(m, L, 2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if v == 0 {
		E = ah
		goto i
	}
	if f == 0 {
		goto A
	}
	a1 = Fn15752(m, L)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		E = ah
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = f
	if e == 0 {
		goto B
	}
	ai = Fn15738(m, v, u+4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if ai != 0 {
		goto C
	}
	aj = Fn27955(m, f)
	a = m.M
	l = Fn15838(m, aj+12, 8985216, 120)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if l != 0 {
		goto D
	}
E:
	Fn15841(m, l, 8985216, 132)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	w = 0
d:
	bf = Fn15752(m, L)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	E = w
i:
	m.G0 = u + 16
	if E != 0 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn16256(m, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
h:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.T0[bO].(func(*base.Module, int32))(m, bN)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto m
s:
	k = X + l2&3<<4
	aC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD == 1 {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Y = aE
	Z = aF
	goto t
v:
	f = l3
	goto w
y:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ac == 0 {
		goto F
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	ad = aJ
G:
	aK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aK - ad
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn15739(m, aL, 10289)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn15735(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto z
F:
	ad = 0
	goto G
n:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	y = 0
	if x == y {
		n = y
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if bj == 0 {
		n = y
		goto e
	}
	bT = *(*int64)(unsafe.Add(a, uint32(x)+8))
	if uint64(bT) < uint64(i) {
		n = y
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if F == 0 {
		z = F
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(x)))
	if am < 2 {
		z = F
		goto j
	}
	aw = base.I64_extend_i32_u(am)
	an = F
	V = aw
	W = aw<<2 - 4
H:
	G = *(*int32)(unsafe.Add(a, uint32(an+base.I32_wrap_i64(int64(uint64(i)>>(uint(W)%64)))&15<<2)))
	if G == 0 {
		z = G
		goto j
	}
	if 2 < uint64(V) {
		an = G
		V = V - 1
		W = W - 4
		goto H
	}
	z = G
j:
	if z == 0 {
		n = y
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(z+base.I32_wrap_i64(i)&15<<2)))
	n = bk
e:
	if n == 0 {
		goto I
	}
	o = n
J:
	O = 0
	ao = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ao == O {
		goto K
	}
	br = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = br
L:
	if ap <= 0 {
		R = O
		goto o
	}
	p = O
M:
	P = *(*int32)(unsafe.Add(a, uint32(o)+4))
	I = 0
	if P == I {
		A = I
		goto k
	}
	if p < 0 {
		A = I
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(P)))
	if bs <= p {
		A = I
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+p<<2)))
	A = bu
k:
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	if bv == bw {
		goto N
	}
O:
	Q = p + 1
	aq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aq == 0 {
		goto P
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = bz
Q:
	if Q < ar {
		p = Q
		goto M
	}
	R = Q
o:
	as = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if as == 0 {
		goto R
	}
	bA = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bA
S:
	if at != R {
		goto T
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bC = Fn16457(m, bB, b)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC != 0 {
		h = 1
		goto b
	}
T:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.T0[bF].(func(*base.Module, int32))(m, bE)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto m
A:
	E = 1
	goto i
B:
	a3 = Fn15737(m, v, u+4)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	w = 1
	goto d
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn16256(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	w = 1
	goto d
D:
	ak = l + 8
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ba
	N = 1
	al = aj + N
	if al != 0 {
		goto U
	}
V:
	bb = Fn15736(m, v, l)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		w = N
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(v)+56))
	if bd == 0 {
		w = N
		goto d
	}
	goto E
U:
	base.MemoryCopy(m, ak, f, al)
	goto V
l:
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if S != 0 {
		goto W
	}
X:
	Fn16460(m, S, 10288)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn15739(m, bI, 10289)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn15734(m, bK)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn15841(m, c, 8972464, 250)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto h
I:
	c = Fn15839(m, 12, 8972464, 447)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	H = Fn16444(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if H != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	if H == 0 {
		goto l
	}
	g = Fn15732(m, 10290, 10291)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if g != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	if g == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	bp = Fn16030(m, bo, i, c)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		goto l
	}
	o = c
	goto J
Y:
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = 10287
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 10295
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 10294
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 10292
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 10293
	goto ab
K:
	ap = -1
	goto L
N:
	bx = *(*int32)(unsafe.Add(a, uint32(A)+4))
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if bx == by {
		R = p
		goto o
	}
	goto O
P:
	ar = -1
	goto Q
R:
	at = -1
	goto S
W:
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = 10287
	goto X
}
func Fn16298(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aY, k, w, c, aZ, a0, g, a1, a2, a3, x, a4, a5, T, j, f int32
	var l, a6, a7, a8, b, a9, n, y, ba, z, bb, U, V, bc, W, X int32
	var Y, bd, be, o, A, bf, B, bg, Z, aa, bh, ab, ac, ad, bi, bj int32
	var p, C, bk, D, bl, ae, af, bm, ag, ah, ai, bn, bo, q, E, bp int32
	var F, bq, aj, ak, br, al, am, an, bs, bt, r, G, bu, H, bv, ao int32
	var ap, bw, aq, ar, as, bx, by, s, I, bz, J, bA, at, au, bB, av int32
	var aw, ax, bC, bD, t, K, bE, L, bF, ay, az, bG, aA, bH, i, bI int32
	var h, bJ, bK, bL, bM, aB, aC, u, N, bN, O, bO, aD, aE, bP, aF int32
	var bQ, aG, bR, aH, bS, P, aI, bT, bU, Q, bV, bW, bX, aJ, aK, v int32
	var R, bY, S, bZ, aL, aM, b0, aN, b1, aO, b2, aP, b3, b4, b5, b6 int32
	var aQ, b7, b8, aR, b9, ca, aS, cb, cc, aT, cd, ce, aU, cf, cg, aV int32
	var ch, ci, e, aW, cj, aX, d int32
	var ck int64
	aY = m.G0
	k = aY - 16
	m.G0 = k
	w = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	c = Fn15762(m, w, 5)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = Fn14623(m, l1, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if g == 0 {
		goto l
	}
	if c == 0 {
		goto m
	}
	if g == 0 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	T = a5
o:
	if T <= 0 {
		d = 1
		goto b
	}
	j = 0
	f = 1
p:
	l = 0
	if g == l {
		b = l
		goto d
	}
	if j < 0 {
		b = l
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a6 <= j {
		b = l
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+j<<2)))
	b = a8
d:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = a9
	y = 8694496
q:
	ba = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	z = Fn15801(m, ba)
	a = m.M
	bb = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	U = Fn15801(m, bb)
	a = m.M
	if z != U {
		W = U
		goto r
	}
	V = 1
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bc != 0 {
		n = n + V
		y = y + V
		goto q
	}
	W = z
r:
	if z-W == 0 {
		goto s
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = be
	A = 8607473
t:
	bf = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	B = Fn15801(m, bf)
	a = m.M
	bg = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	Z = Fn15801(m, bg)
	a = m.M
	if B != Z {
		ab = Z
		goto u
	}
	aa = 1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bh != 0 {
		o = o + aa
		A = A + aa
		goto t
	}
	ab = B
u:
	if B-ab == 0 {
		goto v
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = bj
	C = 8445505
w:
	bk = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	D = Fn15801(m, bk)
	a = m.M
	bl = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	ae = Fn15801(m, bl)
	a = m.M
	if D != ae {
		ag = ae
		goto x
	}
	af = 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bm != 0 {
		p = p + af
		C = C + af
		goto w
	}
	ag = D
x:
	if D-ag == 0 {
		goto y
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = bo
	E = 8549431
z:
	bp = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	F = Fn15801(m, bp)
	a = m.M
	bq = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	aj = Fn15801(m, bq)
	a = m.M
	if F != aj {
		al = aj
		goto A
	}
	ak = 1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if br != 0 {
		q = q + ak
		E = E + ak
		goto z
	}
	al = F
A:
	if F-al == 0 {
		goto B
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = bt
	G = 8933146
C:
	bu = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	H = Fn15801(m, bu)
	a = m.M
	bv = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	ao = Fn15801(m, bv)
	a = m.M
	if H != ao {
		aq = ao
		goto D
	}
	ap = 1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bw != 0 {
		r = r + ap
		G = G + ap
		goto C
	}
	aq = H
D:
	if H-aq == 0 {
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = by
	I = 8549018
F:
	bz = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	J = Fn15801(m, bz)
	a = m.M
	bA = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	at = Fn15801(m, bA)
	a = m.M
	if J != at {
		av = at
		goto G
	}
	au = 1
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bB != 0 {
		s = s + au
		I = I + au
		goto F
	}
	av = J
G:
	if J-av == 0 {
		goto H
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = bD
	K = 8615178
I:
	bE = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	L = Fn15801(m, bE)
	a = m.M
	bF = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	ay = Fn15801(m, bF)
	a = m.M
	if L != ay {
		aA = ay
		goto J
	}
	az = 1
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bG != 0 {
		t = t + az
		K = K + az
		goto I
	}
	aA = L
J:
	if L-aA == 0 {
		goto K
	}
	Fn14959(m)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn14960(m, 8987293, 1006, 8474361)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(k))) = ck
	Fn14961(m, 15, 120, 8560212, k)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	e = 0
c:
	aW = j + 1
	if g == 0 {
		goto L
	}
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = cj
M:
	if aW < aX {
		j = aW
		f = e
		goto p
	}
	d = e
b:
	m.G0 = k + 16
	return d
a:
	return 0
l:
	Fn14959(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn14960(m, 8987293, 953, 8474361)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 15, 119, x, x)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	d = x
	goto b
m:
	d = 0
	goto b
n:
	T = -1
	goto o
e:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn15841(m, ch, 8987293, 931)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aV
	e = f
	goto c
s:
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if X == 0 {
		goto N
	}
	Y = Fn15852(m, X, 8987293, 927)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if Y != 0 {
		aV = Y
		goto e
	}
	d = 0
	goto b
N:
	aV = 0
	goto e
f:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn15841(m, cf, 8987293, 931)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aU
	e = f
	goto c
v:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ac == 0 {
		goto O
	}
	ad = Fn15852(m, ac, 8987293, 927)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if ad != 0 {
		aU = ad
		goto f
	}
	d = 0
	goto b
O:
	aU = 0
	goto f
g:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn15841(m, cd, 8987293, 931)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aT
	e = f
	goto c
y:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ah == 0 {
		goto P
	}
	ai = Fn15852(m, ah, 8987293, 927)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if ai != 0 {
		aT = ai
		goto g
	}
	d = 0
	goto b
P:
	aT = 0
	goto g
h:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Fn15841(m, cb, 8987293, 931)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aS
	e = f
	goto c
B:
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if am == 0 {
		goto Q
	}
	an = Fn15852(m, am, 8987293, 927)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if an != 0 {
		aS = an
		goto h
	}
	d = 0
	goto b
Q:
	aS = 0
	goto h
i:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Fn15841(m, b9, 8987293, 931)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aR
	e = f
	goto c
E:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ar == 0 {
		goto R
	}
	as = Fn15852(m, ar, 8987293, 927)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if as != 0 {
		aR = as
		goto i
	}
	d = 0
	goto b
R:
	aR = 0
	goto i
j:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Fn15841(m, b7, 8987293, 931)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aQ
	e = f
	goto c
H:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aw == 0 {
		goto S
	}
	ax = Fn15852(m, aw, 8987293, 927)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if ax != 0 {
		aQ = ax
		goto j
	}
	d = 0
	goto b
S:
	aQ = 0
	goto j
K:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = Fn15977(m, w, bH, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if i != 0 {
		goto T
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aK != 0 {
		goto U
	}
	aO = 0
V:
	Fn15841(m, aO, 8987293, 112)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aP = Fn15852(m, aJ, 8987293, 113)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aP
	if aP != 0 {
		e = f
		goto c
	}
	d = 0
	goto b
T:
	h = Fn15762(m, w, 5)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if h != 0 {
		goto W
	}
	aI = 0
X:
	if aI == 0 {
		goto Y
	}
	Fn15959(m, i)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	e = f
	goto c
W:
	if i == 0 {
		goto Z
	}
	bM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bM == i {
		P = 1
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aC != 0 {
		goto aa
	}
	aG = 0
ab:
	Fn15841(m, aG, 8987293, 112)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aH = Fn15852(m, aB, 8987293, 113)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aH
	if aH == 0 {
		P = 0
		goto k
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
ad:
	P = 1
k:
	aI = P
	goto X
Z:
	bK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Fn15841(m, bK, 8987293, 1066)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	goto ad
aa:
	u = aC
	N = aB
ae:
	bN = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	O = Fn15801(m, bN)
	a = m.M
	bO = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	aD = Fn15801(m, bO)
	a = m.M
	if O != aD {
		aF = aD
		goto af
	}
	aE = 1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bP != 0 {
		u = u + aE
		N = N + aE
		goto ae
	}
	aF = O
af:
	if O-aF == 0 {
		goto ac
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aG = bQ
	goto ab
Y:
	Fn14959(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn14960(m, 8987293, 986, 8474361)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Q = 0
	Fn14961(m, 15, 786691, Q, Q)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Fn15959(m, i)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	d = Q
	goto b
U:
	v = aK
	R = aJ
ag:
	bY = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	S = Fn15801(m, bY)
	a = m.M
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	aL = Fn15801(m, bZ)
	a = m.M
	if S != aL {
		aN = aL
		goto ah
	}
	aM = 1
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if b0 != 0 {
		v = v + aM
		R = R + aM
		goto ag
	}
	aN = S
ah:
	if S-aN == 0 {
		e = f
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aO = b1
	goto V
L:
	aX = -1
	goto M
}
func Fn16870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, a6, b, aj, ak, i, a7, L, a8, a9, ba, bb, bc, bd, al, c int32
	var am, be, an, j, ao, N, O, x, bf, bg, bh, e, bi, ap, bj, aq int32
	var bk, bl, bm, bn, P, y, ar, Q, g, as, bo, p, at, bp, au, bq int32
	var av, aw, br, bs, bt, bu, ax, z, A, bv, ay, az, B, aA, aB, aC int32
	var R, bw, bx, by, aD, aE, bz, aF, aG, aH, bA, aI, bB, bC, C, h int32
	var bD, D, bE, aJ, aK, bF, bG, bH, S, E, aL, aM, aN, bI, T, aO int32
	var bJ, aP, U, bK, bL, q, V, bM, d, f, W, aQ, aR, X, F, bN int32
	var aS, aT, aU, k, l, r, Y, bO, Z, G, H, aa, aV, ab, aW, aX int32
	var ac, I, J, ad, aY, aZ, a0, ae, K, af, a1, ag, a2, a3, ah, n int32
	var s, bP, t, u, v, bQ, bR, ai, bS, bT, w int32
	var a4, a5 int64
	_ = bm
	o = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	if l1 == o {
		goto o
	}
	if l2 == 0 {
		goto p
	}
	if l0 == 0 {
		d = l1
		f = l2
		goto g
	}
	al = l2
	c = o
q:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if am == 0 {
		goto r
	}
	be = *(*int32)(unsafe.Add(a, uint32(am)))
	an = be
s:
	if 0 < an {
		goto t
	}
	U = o
u:
	if c == 0 {
		q = l1
		V = U
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn15841(m, c, 8981778, 168)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	q = bK
	V = U
h:
	if V != 0 {
		w = q
		goto c
	}
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(bM)
	w = q
c:
	m.G0 = b + 96
	return w
b:
	Fn14959(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn14960(m, 8981778, t, 8818094)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ai = 0
	Fn14961(m, 11, v, ai, ai)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn14433(m, u)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	w = ai
	goto c
g:
	W = 9110934
	if (d^W)&3 != 0 {
		goto v
	}
	if f == 0 {
		goto w
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aQ)
	if aQ == 0 {
		goto x
	}
	aR = 1
	X = d + aR
	F = f - aR
	bN = 9110935
	if F == 0 {
		goto y
	}
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(aS)
	if aS == 0 {
		n = F
		s = X
		goto d
	}
	aT = 2
	aU = f - aT
	k = aU
	l = d + aT
	r = 9110936
	Y = base.B2i32(aU != 0)
i:
	if Y == 0 {
		ah = l
		goto j
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bO == 0 {
		goto z
	}
	if uint32(k) < 4 {
		I = k
		J = l
		ad = r
		goto k
	}
	Z = k
	G = l
	H = r
A:
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	aV = -2139062144
	if (16843008-aa|aa)&aV != aV {
		aY = Z
		aZ = G
		a0 = H
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa
	ab = 4
	aW = G + ab
	aX = H + ab
	ac = Z - ab
	if 3 < uint32(ac) {
		Z = ac
		G = aW
		H = aX
		goto A
	}
	I = ac
	J = aW
	ad = aX
k:
	if I == 0 {
		ah = J
		goto j
	}
	aY = I
	aZ = J
	a0 = ad
B:
	ae = aY
	K = aZ
	af = a0
C:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(a1)
	if a1 == 0 {
		goto D
	}
	ag = 1
	a2 = K + ag
	a3 = ae - ag
	if a3 != 0 {
		ae = a3
		K = a2
		af = af + ag
		goto C
	}
	ah = a2
j:
	n = 0
	s = ah
d:
	if n != 0 {
		goto E
	}
F:
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(d+f-1))) = uint8(bP)
	w = d
	goto c
o:
	aj = 524295
	ak = 175
	i = Fn14432(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if i == 0 {
		goto G
	}
	L = 200
	a8 = Fn14434(m, i, L)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		t = ak
		u = i
		v = aj
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(bb)
	if l0 != 0 {
		al = L
		c = i
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn15841(m, i, 8981778, 54)
	a = m.M
	bd = m.ExcPending
	if bd == 0 {
		d = bc
		f = L
		goto g
	}
a:
	return 0
G:
	t = ak
	u = 0
	v = aj
	goto b
p:
	w = 0
	goto c
r:
	an = -1
	goto s
t:
	j = o
	ao = -1
	N = o
H:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = 0
	if O == x {
		e = x
		goto e
	}
	if j < 0 {
		e = x
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(O)))
	if bf <= j {
		e = x
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+j<<2)))
	e = bh
e:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = Fn16077(m, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if ap != 0 {
		goto I
	}
J:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	bm = Fn14042(m, b, 80, bl)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	P = b
K:
	y = Fn27955(m, P)
	a = m.M
	ar = 134
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1048576 < g {
		goto L
	}
	as = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if g&3 != 0 {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if bo != 27 {
		goto f
	}
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	if 0 < g {
		goto M
	}
N:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
O:
	bu = base.B2i32(g <= 0)
	if g <= 0 {
		goto P
	}
	ax = 0
	z = ax
	A = ax
Q:
	bv = *(*int32)(unsafe.Add(a, uint32(b+80|z&3<<2)))
	if bv == 0 {
		B = A
		goto l
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(z+as))))
	switch ay - 43 {
	case 0, 4:
		goto R
	default:
	}
	if uint32((ay-127)&255) < 161 {
		goto S
	}
	az = 1
T:
	B = az + A
l:
	aA = z + 1
	if g != aA {
		z = aA
		A = B
		goto Q
	}
	aB = B
U:
	aC = y + N + aB
	R = aC + 2
	if 1048576 < R {
		goto V
	}
	if c != 0 {
		goto W
	}
	if R < al {
		aD = l1
		goto m
	}
	q = l1
	V = j
	goto h
X:
	U = T
	goto u
I:
	aq = Fn16069(m, ap)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if aq != 0 {
		P = aq
		goto K
	}
	goto J
L:
	t = 75
	u = c
	v = ar
	goto b
f:
	a5 = 4294967297
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	goto O
M:
	p = 0
Y:
	at = p + as
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bp != 0 {
		goto Z
	}
aa:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(at+1))))
	if bq != 0 {
		goto ab
	}
ac:
	aw = p + 2
	if g != aw {
		p = aw
		goto Y
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if br|(bs|bt) != 0 {
		goto f
	}
	goto N
Z:
	au = 2
	*(*int32)(unsafe.Add(a, uint32(b+80|p&au<<(uint(au)%32)))) = 1
	goto aa
ab:
	av = 1
	*(*int32)(unsafe.Add(a, uint32(b+80|(p+av)&3<<2))) = av
	goto ac
P:
	aB = 0
	goto U
R:
	B = A + 2
	goto l
S:
	az = 4
	goto T
V:
	t = 116
	u = c
	v = ar
	goto b
m:
	aE = aD + N
	bz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ao == bz {
		goto ad
	}
	aF = 47
ae:
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(aF)
	aG = aE + 1
	if y != 0 {
		goto af
	}
ag:
	aH = aG + y
	bA = 61
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(bA)
	aI = aH + 1
	if bu == 0 {
		goto ah
	}
	aM = aI
ai:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(aN)
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = j + 1
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aO == aN {
		goto aj
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = bJ
ak:
	if T < aP {
		j = T
		ao = bI
		N = R
		goto H
	}
	goto X
al:
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = by
	goto m
W:
	bw = Fn14434(m, c, aC+3)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw != 0 {
		goto al
	}
	t = 175
	u = c
	v = 524295
	goto b
ad:
	aF = 43
	goto ae
af:
	base.MemoryCopy(m, aG, P, y)
	goto ag
ah:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	C = 0
	h = aI
am:
	bD = *(*int32)(unsafe.Add(a, uint32(b+80|C&3<<2)))
	if bD == 0 {
		E = h
		goto n
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C+bC))))
	if uint32((D-127)&255) <= 160 {
		goto an
	}
	if D&123 == 43 {
		goto ao
	}
	S = h
ap:
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(D)
	E = S + 1
n:
	aL = C + 1
	if g != aL {
		C = aL
		h = E
		goto am
	}
	aM = E
	goto ai
an:
	bE = 30812
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bE)
	aJ = h + 2
	aK = D & 255
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aK&15)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(aJ)+1)) = uint8(bF)
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aK)>>4))+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(bG)
	E = h + 4
	goto n
ao:
	bH = 92
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bH)
	S = h + 1
	goto ap
aj:
	aP = -1
	goto ak
v:
	I = f
	J = d
	ad = W
	goto k
w:
	k = f
	l = d
	r = W
	Y = base.B2i32(f != 0)
	goto i
x:
	n = f
	s = d
	goto d
y:
	k = F
	l = X
	r = bN
	Y = base.B2i32(F != 0)
	goto i
z:
	n = k
	s = l
	goto d
D:
	n = ae
	s = K
	goto d
E:
	base.MemoryFill(m, s, int32(0), n)
	goto F
}
func Fn17210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var w, T, x, c, y, n, z, A, B, b, aE, d, aF, aG, U, aH int32
	var aI, aJ, V, aK, aL, aM, W, aN, aO, aP, X, aQ, aR, aS, Y, aT int32
	var aU, aV, Z, aW, aX, aY, aa, aZ, a0, a1, ab, a2, a3, a4, ac, a5 int32
	var a6, a7, ad, a8, a9, ba, ae, bb, bc, bd, af, be, bf, bg, ag, bh int32
	var bi, bj, ah, bk, bl, bm, ai, bn, bo, bp, bq, C, D, E, aj, ak int32
	var F, j, G, o, H, I, J, h, br, p, bs, al, bt, bu, am, bv int32
	var bw, an, bx, by, bz, K, L, N, ao, k, f, e, g, i, ap, O int32
	var aq, bA, ar, bB, bC, q, bD, bE, bF, P, l, bG, bH, bI, as, at int32
	var au, r, av, bJ, aw, ax, ay, s, Q, R, az, t, u, bK, aA, bL int32
	var aB, bM, aC, bN, S, aD, bO, v int32
	var bP, bQ int64
	w = 0
	if l2 == w {
		goto c
	}
	if (l0|l1|l4)&3 != 0 {
		goto e
	}
	if 16 <= uint32(l2) {
		goto f
	}
	k = l0
	f = l1
	e = l2
	g = l4
a:
	if e == 0 {
		goto g
	}
	if e != 1 {
		goto h
	}
	l = 0
i:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l+g))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(k+l))))
	bI = bG ^ bH
	*(*uint8)(unsafe.Add(a, uint32(f+l))) = uint8(bI)
	as = l
j:
	if 14 < uint32(as) {
		goto d
	}
	at = 0
	au = (at - e) & 3
	if au == at {
		goto k
	}
	r = e
	av = au
l:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(r+g))))
	*(*uint8)(unsafe.Add(a, uint32(f+r))) = uint8(bJ)
	aw = 1
	ax = r + aw
	ay = av - aw
	if ay != 0 {
		r = ax
		av = ay
		goto l
	}
	s = ax
m:
	if 12 < uint32(e) {
		goto d
	}
	Q = f
	R = g
	az = 16
n:
	t = Q + s
	u = s + R
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bK)
	aA = 1
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(u+aA))))
	*(*uint8)(unsafe.Add(a, uint32(t+aA))) = uint8(bL)
	aB = 2
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(u+aB))))
	*(*uint8)(unsafe.Add(a, uint32(t+aB))) = uint8(bM)
	aC = 3
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(u+aC))))
	*(*uint8)(unsafe.Add(a, uint32(t+aC))) = uint8(bN)
	S = 4
	aD = az - S
	if s != aD {
		Q = Q + S
		R = R + S
		az = aD
		goto n
	}
d:
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, f, f, l3)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	v = f
o:
	if v == l4 {
		goto c
	}
	bP = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = bQ
c:
	return
f:
	F = l2
	G = l4
	H = w
	J = l1
	ak = F
	j = G
	o = H
	I = J
p:
	h = l1 + o
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	p = l0 + o
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(h))) = br ^ bs
	al = 4
	bt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(p+al)))
	*(*int32)(unsafe.Add(a, uint32(h+al))) = bt ^ bu
	am = 8
	bv = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(p+am)))
	*(*int32)(unsafe.Add(a, uint32(h+am))) = bv ^ bw
	an = 12
	bx = *(*int32)(unsafe.Add(a, uint32(j)+12))
	by = *(*int32)(unsafe.Add(a, uint32(p+an)))
	*(*int32)(unsafe.Add(a, uint32(h+an))) = bx ^ by
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, h, h, l3)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	K = 16
	L = o + K
	N = ak - K
	if 15 < uint32(N) {
		F = N
		G = I
		H = L
		J = I + K
		ak = F
		j = G
		o = H
		I = J
		goto p
	}
	ao = l1 + L
	k = l0 + L
	f = ao
	e = N
	g = ao - 16
	goto a
q:
	x = l2
	y = l4
	z = w
	B = l1
	T = x
	c = y
	n = z
	A = B
r:
	b = l1 + n
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	d = l0 + n
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aG = aE ^ aF
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aG)
	U = 1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d+U))))
	aJ = aH ^ aI
	*(*uint8)(unsafe.Add(a, uint32(b+U))) = uint8(aJ)
	V = 2
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d+V))))
	aM = aK ^ aL
	*(*uint8)(unsafe.Add(a, uint32(b+V))) = uint8(aM)
	W = 3
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d+W))))
	aP = aN ^ aO
	*(*uint8)(unsafe.Add(a, uint32(b+W))) = uint8(aP)
	X = 4
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d+X))))
	aS = aQ ^ aR
	*(*uint8)(unsafe.Add(a, uint32(b+X))) = uint8(aS)
	Y = 5
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d+Y))))
	aV = aT ^ aU
	*(*uint8)(unsafe.Add(a, uint32(b+Y))) = uint8(aV)
	Z = 6
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d+Z))))
	aY = aW ^ aX
	*(*uint8)(unsafe.Add(a, uint32(b+Z))) = uint8(aY)
	aa = 7
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d+aa))))
	a1 = aZ ^ a0
	*(*uint8)(unsafe.Add(a, uint32(b+aa))) = uint8(a1)
	ab = 8
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d+ab))))
	a4 = a2 ^ a3
	*(*uint8)(unsafe.Add(a, uint32(b+ab))) = uint8(a4)
	ac = 9
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d+ac))))
	a7 = a5 ^ a6
	*(*uint8)(unsafe.Add(a, uint32(b+ac))) = uint8(a7)
	ad = 10
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d+ad))))
	ba = a8 ^ a9
	*(*uint8)(unsafe.Add(a, uint32(b+ad))) = uint8(ba)
	ae = 11
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d+ae))))
	bd = bb ^ bc
	*(*uint8)(unsafe.Add(a, uint32(b+ae))) = uint8(bd)
	af = 12
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d+af))))
	bg = be ^ bf
	*(*uint8)(unsafe.Add(a, uint32(b+af))) = uint8(bg)
	ag = 13
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d+ag))))
	bj = bh ^ bi
	*(*uint8)(unsafe.Add(a, uint32(b+ag))) = uint8(bj)
	ah = 14
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d+ah))))
	bm = bk ^ bl
	*(*uint8)(unsafe.Add(a, uint32(b+ah))) = uint8(bm)
	ai = 15
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d+ai))))
	bp = bn ^ bo
	*(*uint8)(unsafe.Add(a, uint32(b+ai))) = uint8(bp)
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, b, b, l3)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	C = 16
	D = n + C
	E = T - C
	if 15 < uint32(E) {
		x = E
		y = A
		z = D
		B = A + C
		T = x
		c = y
		n = z
		A = B
		goto r
	}
	aj = l1 + D
	k = l0 + D
	f = aj
	e = E
	g = aj - 16
	goto a
e:
	if 16 <= uint32(l2) {
		goto q
	}
	k = l0
	f = l1
	e = l2
	g = l4
	goto a
b:
	return
g:
	v = g
	goto o
h:
	i = -1
s:
	ap = f + i
	O = 1
	aq = i + g
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aq+O))))
	ar = k + i
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ar+O))))
	bC = bA ^ bB
	*(*uint8)(unsafe.Add(a, uint32(ap+O))) = uint8(bC)
	q = 2
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aq+q))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ar+q))))
	bF = bD ^ bE
	*(*uint8)(unsafe.Add(a, uint32(ap+q))) = uint8(bF)
	P = i + q
	if 0-e&14+P != -1 {
		i = P
		goto s
	}
	if e&1 == 0 {
		as = P
		goto j
	}
	l = i + 3
	goto i
k:
	s = e
	goto m
}
func Fn17714(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bK, ck, gg, cl, dR, gh, b, gi, gj, gk, gl, gm, gn, gp, gq, f int32
	var dS, J, Q, bC, bL, bZ, b0, cm, cn, l, co, E, d, dT, gr, gs int32
	var gt, cp, gu, dU, gv, gw, gx, gy, dV, gz, gA, gB, gC, dW, cq, dX int32
	var cr, dY, cs, dZ, ct, d0, cu, d1, cv, d2, cw, d3, cx, d4, cy, d5 int32
	var cz, d6, cA, d7, cB, d8, q, r, s, d9, t, u, v, aa, aQ, ea int32
	var ab, aR, eb, ac, aS, ec, ad, aT, ed, ae, aU, ee, af, aV, ef, ag int32
	var aW, eg, ah, aX, eh, ai, aY, ei, aj, aZ, ej, ak, a0, ek, al, a1 int32
	var el, am, a2, em, bD, bM, en, b1, b2, eo, R, b9, ep, ca, bN, an int32
	var S, b3, eq, j, cC, n, gD, er, es, cb, h, gE, cD, et, F, cE int32
	var a3, K, ao, T, cc, L, eu, ev, gF, cF, gG, gH, cd, bO, cG, ew int32
	var ex, gI, cH, gJ, cI, cJ, ey, ez, gK, gL, cK, cL, eA, eB, gM, cM int32
	var cN, eC, eD, gN, cO, cP, eE, ap, eF, gO, cQ, cR, eG, gP, a4, a5 int32
	var eH, a6, a7, aq, gQ, a8, eI, ar, gR, a9, eJ, as, gS, ba, eK, at int32
	var gT, bb, eL, U, gU, au, eM, bc, gV, bE, eN, bP, gW, bQ, eO, eP int32
	var eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, cS, e0, cT, e1, e2, ce int32
	var cU, gX, c, gY, gZ, g0, g1, g2, g3, g4, g5, g, e3, N, V, bF int32
	var bR, b4, b5, cV, cW, o, cX, G, e, e4, g6, g7, g8, cY, g9, e5 int32
	var ha, hb, hc, hd, e6, he, hf, hg, hh, e7, cZ, e8, c0, e9, c1, fa int32
	var c2, fb, c3, fc, c4, fd, c5, fe, c6, ff, c7, fg, c8, fh, c9, fi int32
	var da, fj, w, x, y, fk, z, A, B, av, bd, fl, aw, be, fm, ax int32
	var bf, fn, ay, bg, fo, az, bh, fp, aA, bi, fq, aB, bj, fr, aC, bk int32
	var fs, aD, bl, ft, aE, bm, fu, aF, bn, fv, aG, bo, fw, aH, bp, fx int32
	var bG, bS, fy, b6, b7, fz, W, cf, fA, cg, bT, aI, X, b8, fB, k int32
	var db, p, hi, fC, fD, ch, i, hj, dc, fE, H, dd, bq, O, aJ, Y int32
	var ci, P, fF, fG, hk, de, hl, hm, cj, bU, df, fH, fI, hn, dg, ho int32
	var dh, di, fJ, fK, hp, hq, dj, dk, fL, fM, hr, dl, dm, fN, fO, hs int32
	var dn, do, fP, aK, fQ, ht, dp, dq, fR, hu, br, bs, fS, bt, bu, aL int32
	var hv, bv, fT, aM, hw, bw, fU, aN, hx, bx, fV, aO, hy, by, fW, Z int32
	var hz, aP, fX, bz, hA, bH, fY, bV, hB, bW, fZ, f0, f1, f2, f3, f4 int32
	var f5, f6, f7, f8, f9, ga, hC, dr, ds, bA, bB, C, dt, du, dv, dw int32
	var dx, dy, dz, dA, bI, bJ, D, dB, dC, dD, dE, dF, dG, dH, bX, bY int32
	var I, dI, dJ, dK, dL, dM, dN, dO, gb, dP, gc, gd, ge, gf, hD, dQ int32
	bK = l1 + 40
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	gg = 128
	*(*uint8)(unsafe.Add(a, uint32(bK+ck))) = uint8(gg)
	cl = ck + 1
	if uint32(cl) < 57 {
		cS = cl
	} else {
		dR = 63 - ck
		if dR != 0 {
			base.MemoryFill(m, bK+cl, int32(0), dR)
		} else {
		}
		gh = m.G0
		b = gh + -64
		gi = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		gj = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		gk = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		gl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		gm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		gn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		gp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		gq = *(*int32)(unsafe.Add(a, uint32(l1)))
		f = bK
		dS = 1
		J = gq
		Q = gl
		bC = gp
		bL = gk
		bZ = gj
		b0 = gn
		cm = gi
		cn = gm
		for {
			l = 16
			co = *(*int32)(unsafe.Add(a, uint32(f)))
			E = -16711936
			d = 8
			dT = int32(uint32((co^base.I32_rotr(co, l))&E)>>(uint(d)%32)) ^ base.I32_rotr(co, d)
			*(*int32)(unsafe.Add(a, uint32(b))) = dT
			gr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
			gs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
			gt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
			cp = 24
			gu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
			dU = gr | (gs<<(uint(l)%32) | gt<<(uint(cp)%32) | gu<<(uint(d)%32))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = dU
			gv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
			gw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
			gx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
			gy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
			dV = gv | (gw<<(uint(l)%32) | gx<<(uint(cp)%32) | gy<<(uint(d)%32))
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = dV
			gz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
			gA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
			gB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
			gC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
			dW = gz | (gA<<(uint(l)%32) | gB<<(uint(cp)%32) | gC<<(uint(d)%32))
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = dW
			cq = *(*int32)(unsafe.Add(a, uint32(f)+16))
			dX = int32(uint32((cq^base.I32_rotr(cq, l))&E)>>(uint(d)%32)) ^ base.I32_rotr(cq, d)
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = dX
			cr = *(*int32)(unsafe.Add(a, uint32(f)+20))
			dY = int32(uint32((cr^base.I32_rotr(cr, l))&E)>>(uint(d)%32)) ^ base.I32_rotr(cr, d)
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = dY
			cs = *(*int32)(unsafe.Add(a, uint32(f)+24))
			dZ = int32(uint32((cs^base.I32_rotr(cs, l))&E)>>(uint(d)%32)) ^ base.I32_rotr(cs, d)
			*(*int32)(unsafe.Add(a, uint32(b)+24)) = dZ
			ct = *(*int32)(unsafe.Add(a, uint32(f)+28))
			d0 = int32(uint32((ct^base.I32_rotr(ct, l))&E)>>(uint(d)%32)) ^ base.I32_rotr(ct, d)
			*(*int32)(unsafe.Add(a, uint32(b)+28)) = d0
			cu = *(*int32)(unsafe.Add(a, uint32(f)+32))
			d1 = int32(uint32((cu^base.I32_rotr(cu, l))&E)>>(uint(d)%32)) ^ base.I32_rotr(cu, d)
			*(*int32)(unsafe.Add(a, uint32(b)+32)) = d1
			cv = *(*int32)(unsafe.Add(a, uint32(f)+36))
			d2 = int32(uint32((cv^base.I32_rotr(cv, l))&E)>>(uint(d)%32)) ^ base.I32_rotr(cv, d)
			*(*int32)(unsafe.Add(a, uint32(b)+36)) = d2
			cw = *(*int32)(unsafe.Add(a, uint32(f)+40))
			d3 = int32(uint32((cw^base.I32_rotr(cw, l))&E)>>(uint(d)%32)) ^ base.I32_rotr(cw, d)
			*(*int32)(unsafe.Add(a, uint32(b)+40)) = d3
			cx = *(*int32)(unsafe.Add(a, uint32(f)+44))
			d4 = int32(uint32((cx^base.I32_rotr(cx, l))&E)>>(uint(d)%32)) ^ base.I32_rotr(cx, d)
			*(*int32)(unsafe.Add(a, uint32(b)+44)) = d4
			cy = *(*int32)(unsafe.Add(a, uint32(f)+48))
			d5 = int32(uint32((cy^base.I32_rotr(cy, l))&E)>>(uint(d)%32)) ^ base.I32_rotr(cy, d)
			*(*int32)(unsafe.Add(a, uint32(b)+48)) = d5
			cz = *(*int32)(unsafe.Add(a, uint32(f)+52))
			d6 = int32(uint32((cz^base.I32_rotr(cz, l))&E)>>(uint(d)%32)) ^ base.I32_rotr(cz, d)
			*(*int32)(unsafe.Add(a, uint32(b)+52)) = d6
			cA = *(*int32)(unsafe.Add(a, uint32(f)+56))
			d7 = int32(uint32((cA^base.I32_rotr(cA, l))&E)>>(uint(d)%32)) ^ base.I32_rotr(cA, d)
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = d7
			cB = *(*int32)(unsafe.Add(a, uint32(f)+60))
			d8 = int32(uint32((cB^base.I32_rotr(cB, l))&E)>>(uint(d)%32)) ^ base.I32_rotr(cB, d)
			*(*int32)(unsafe.Add(a, uint32(b)+60)) = d8
			q = 26
			r = 21
			s = 7
			d9 = base.I32_rotl(Q, q) ^ base.I32_rotl(Q, r) ^ base.I32_rotl(Q, s) + cm + ((bL^bZ)&Q ^ bZ) + dT + 1116352408
			t = 30
			u = 19
			v = 10
			aa = d9 + ((bC^b0)&J ^ bC&b0 + (base.I32_rotl(J, t) ^ base.I32_rotl(J, u) ^ base.I32_rotl(J, v)))
			aQ = d9 + cn
			ea = bZ + (aQ&(Q^bL) ^ bL) + (base.I32_rotl(aQ, q) ^ base.I32_rotl(aQ, r) ^ base.I32_rotl(aQ, s)) + dU + 1899447441
			ab = base.I32_rotl(aa, t) ^ base.I32_rotl(aa, u) ^ base.I32_rotl(aa, v) + (aa&(J^bC) ^ J&bC) + ea
			aR = ea + b0
			eb = dV + bL + (aR&(aQ^Q) ^ Q) + (base.I32_rotl(aR, q) ^ base.I32_rotl(aR, r) ^ base.I32_rotl(aR, s)) - 1245643825
			ac = base.I32_rotl(ab, t) ^ base.I32_rotl(ab, u) ^ base.I32_rotl(ab, v) + (ab&(aa^J) ^ aa&J) + eb
			aS = eb + bC
			ec = dW + Q + (aS&(aQ^aR) ^ aQ) + (base.I32_rotl(aS, q) ^ base.I32_rotl(aS, r) ^ base.I32_rotl(aS, s)) - 373957723
			ad = base.I32_rotl(ac, t) ^ base.I32_rotl(ac, u) ^ base.I32_rotl(ac, v) + (ac&(aa^ab) ^ aa&ab) + ec
			aT = J + ec
			ed = aQ + dX + (aT&(aR^aS) ^ aR) + (base.I32_rotl(aT, q) ^ base.I32_rotl(aT, r) ^ base.I32_rotl(aT, s)) + 961987163
			ae = base.I32_rotl(ad, t) ^ base.I32_rotl(ad, u) ^ base.I32_rotl(ad, v) + (ad&(ab^ac) ^ ab&ac) + ed
			aU = aa + ed
			ee = aR + dY + (aU&(aT^aS) ^ aS) + (base.I32_rotl(aU, q) ^ base.I32_rotl(aU, r) ^ base.I32_rotl(aU, s)) + 1508970993
			af = base.I32_rotl(ae, t) ^ base.I32_rotl(ae, u) ^ base.I32_rotl(ae, v) + (ae&(ad^ac) ^ ad&ac) + ee
			aV = ab + ee
			ef = aS + dZ + (aV&(aT^aU) ^ aT) + (base.I32_rotl(aV, q) ^ base.I32_rotl(aV, r) ^ base.I32_rotl(aV, s)) - 1841331548
			ag = base.I32_rotl(af, t) ^ base.I32_rotl(af, u) ^ base.I32_rotl(af, v) + (af&(ae^ad) ^ ae&ad) + ef
			aW = ac + ef
			eg = aT + d0 + (aW&(aU^aV) ^ aU) + (base.I32_rotl(aW, q) ^ base.I32_rotl(aW, r) ^ base.I32_rotl(aW, s)) - 1424204075
			ah = base.I32_rotl(ag, t) ^ base.I32_rotl(ag, u) ^ base.I32_rotl(ag, v) + (ag&(af^ae) ^ af&ae) + eg
			aX = ad + eg
			eh = aU + d1 + (aX&(aW^aV) ^ aV) + (base.I32_rotl(aX, q) ^ base.I32_rotl(aX, r) ^ base.I32_rotl(aX, s)) - 670586216
			ai = base.I32_rotl(ah, t) ^ base.I32_rotl(ah, u) ^ base.I32_rotl(ah, v) + (ah&(af^ag) ^ af&ag) + eh
			aY = ae + eh
			ei = aV + d2 + (aY&(aX^aW) ^ aW) + (base.I32_rotl(aY, q) ^ base.I32_rotl(aY, r) ^ base.I32_rotl(aY, s)) + 310598401
			aj = base.I32_rotl(ai, t) ^ base.I32_rotl(ai, u) ^ base.I32_rotl(ai, v) + (ai&(ag^ah) ^ ag&ah) + ei
			aZ = af + ei
			ej = aW + d3 + (aZ&(aY^aX) ^ aX) + (base.I32_rotl(aZ, q) ^ base.I32_rotl(aZ, r) ^ base.I32_rotl(aZ, s)) + 607225278
			ak = base.I32_rotl(aj, t) ^ base.I32_rotl(aj, u) ^ base.I32_rotl(aj, v) + (aj&(ai^ah) ^ ai&ah) + ej
			a0 = ag + ej
			ek = aX + d4 + (a0&(aY^aZ) ^ aY) + (base.I32_rotl(a0, q) ^ base.I32_rotl(a0, r) ^ base.I32_rotl(a0, s)) + 1426881987
			al = base.I32_rotl(ak, t) ^ base.I32_rotl(ak, u) ^ base.I32_rotl(ak, v) + (ak&(ai^aj) ^ ai&aj) + ek
			a1 = ek + ah
			el = aY + d5 + (a1&(a0^aZ) ^ aZ) + (base.I32_rotl(a1, q) ^ base.I32_rotl(a1, r) ^ base.I32_rotl(a1, s)) + 1925078388
			am = base.I32_rotl(al, t) ^ base.I32_rotl(al, u) ^ base.I32_rotl(al, v) + (al&(ak^aj) ^ ak&aj) + el
			a2 = el + ai
			em = aZ + d6 + (a2&(a0^a1) ^ a0) + (base.I32_rotl(a2, q) ^ base.I32_rotl(a2, r) ^ base.I32_rotl(a2, s)) - 2132889090
			bD = base.I32_rotl(am, t) ^ base.I32_rotl(am, u) ^ base.I32_rotl(am, v) + (am&(ak^al) ^ ak&al) + em
			bM = em + aj
			en = a0 + d7 + (bM&(a1^a2) ^ a1) + (base.I32_rotl(bM, q) ^ base.I32_rotl(bM, r) ^ base.I32_rotl(bM, s)) - 1680079193
			b1 = base.I32_rotl(bD, t) ^ base.I32_rotl(bD, u) ^ base.I32_rotl(bD, v) + (bD&(am^al) ^ am&al) + en
			b2 = ak + en
			eo = a1 + d8 + (b2&(bM^a2) ^ a2) + (base.I32_rotl(b2, q) ^ base.I32_rotl(b2, r) ^ base.I32_rotl(b2, s)) - 1046744716
			R = base.I32_rotl(b1, t) ^ base.I32_rotl(b1, u) ^ base.I32_rotl(b1, v) + (b1&(bD^am) ^ bD&am) + eo
			b9 = bD
			ep = am
			ca = bM
			bN = b1
			an = eo + al
			S = 23642784
			b3 = b2
			eq = a2
			j = l
			for {
				cC = 9
				n = 2
				gD = *(*int32)(unsafe.Add(a, uint32(b+(j+cC)&cC<<(uint(n)%32))))
				er = 1
				es = b + (j+er)&cC<<(uint(n)%32)
				cb = *(*int32)(unsafe.Add(a, uint32(es)))
				h = 10
				gE = *(*int32)(unsafe.Add(a, uint32(b+(j+h)&h<<(uint(n)%32))))
				cD = 8
				et = j & cD
				F = b + et<<(uint(n)%32)
				cE = *(*int32)(unsafe.Add(a, uint32(F)+8))
				a3 = 25
				K = 14
				ao = 3
				T = 15
				cc = *(*int32)(unsafe.Add(a, uint32(b+(j-er)&T<<(uint(n)%32))))
				L = 13
				eu = cb + gE + (base.I32_rotl(cE, a3) ^ base.I32_rotl(cE, K) ^ int32(uint32(cE)>>(uint(ao)%32))) + (base.I32_rotl(cc, T) ^ base.I32_rotl(cc, L) ^ int32(uint32(cc)>>(uint(h)%32)))
				*(*int32)(unsafe.Add(a, uint32(es))) = eu
				ev = b + (j+n)&h<<(uint(n)%32)
				gF = *(*int32)(unsafe.Add(a, uint32(ev)))
				cF = 11
				gG = *(*int32)(unsafe.Add(a, uint32(b+(j+cF)&cF<<(uint(n)%32))))
				gH = *(*int32)(unsafe.Add(a, uint32(F)))
				cd = *(*int32)(unsafe.Add(a, uint32(b+(j+K)&K<<(uint(n)%32))))
				bO = gH + (gD + (base.I32_rotl(cb, a3) ^ base.I32_rotl(cb, K) ^ int32(uint32(cb)>>(uint(ao)%32)))) + (base.I32_rotl(cd, T) ^ base.I32_rotl(cd, L) ^ int32(uint32(cd)>>(uint(h)%32)))
				cG = *(*int32)(unsafe.Add(a, uint32(F)+12))
				ew = gF + (gG + (base.I32_rotl(bO, T) ^ base.I32_rotl(bO, L) ^ int32(uint32(bO)>>(uint(h)%32)))) + (base.I32_rotl(cG, a3) ^ base.I32_rotl(cG, K) ^ int32(uint32(cG)>>(uint(ao)%32)))
				*(*int32)(unsafe.Add(a, uint32(ev))) = ew
				ex = b + (j+ao)&cF<<(uint(n)%32)
				gI = *(*int32)(unsafe.Add(a, uint32(ex)))
				cH = 12
				gJ = *(*int32)(unsafe.Add(a, uint32(b+(j+cH)&cH<<(uint(n)%32))))
				cI = *(*int32)(unsafe.Add(a, uint32(F)+16))
				cJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
				ey = gI + (gJ + (base.I32_rotl(cI, a3) ^ base.I32_rotl(cI, K) ^ int32(uint32(cI)>>(uint(ao)%32)))) + (base.I32_rotl(cJ, T) ^ base.I32_rotl(cJ, L) ^ int32(uint32(cJ)>>(uint(h)%32)))
				*(*int32)(unsafe.Add(a, uint32(ex))) = ey
				*(*int32)(unsafe.Add(a, uint32(F))) = bO
				ez = b + (j+4)&cH<<(uint(n)%32)
				gK = *(*int32)(unsafe.Add(a, uint32(ez)))
				gL = *(*int32)(unsafe.Add(a, uint32(b+(j+L)&L<<(uint(n)%32))))
				cK = *(*int32)(unsafe.Add(a, uint32(F)+20))
				cL = *(*int32)(unsafe.Add(a, uint32(F)+8))
				eA = gK + (gL + (base.I32_rotl(cK, a3) ^ base.I32_rotl(cK, K) ^ int32(uint32(cK)>>(uint(ao)%32)))) + (base.I32_rotl(cL, T) ^ base.I32_rotl(cL, L) ^ int32(uint32(cL)>>(uint(h)%32)))
				*(*int32)(unsafe.Add(a, uint32(ez))) = eA
				eB = b + (j+5)&L<<(uint(n)%32)
				gM = *(*int32)(unsafe.Add(a, uint32(eB)))
				cM = *(*int32)(unsafe.Add(a, uint32(F)+24))
				cN = *(*int32)(unsafe.Add(a, uint32(F)+12))
				eC = cd + gM + (base.I32_rotl(cM, a3) ^ base.I32_rotl(cM, K) ^ int32(uint32(cM)>>(uint(ao)%32))) + (base.I32_rotl(cN, T) ^ base.I32_rotl(cN, L) ^ int32(uint32(cN)>>(uint(h)%32)))
				*(*int32)(unsafe.Add(a, uint32(eB))) = eC
				eD = b + (j+6)&K<<(uint(n)%32)
				gN = *(*int32)(unsafe.Add(a, uint32(eD)))
				cO = *(*int32)(unsafe.Add(a, uint32(F)+28))
				cP = *(*int32)(unsafe.Add(a, uint32(F)+16))
				eE = cc + gN + (base.I32_rotl(cO, a3) ^ base.I32_rotl(cO, K) ^ int32(uint32(cO)>>(uint(ao)%32))) + (base.I32_rotl(cP, T) ^ base.I32_rotl(cP, L) ^ int32(uint32(cP)>>(uint(h)%32)))
				*(*int32)(unsafe.Add(a, uint32(eD))) = eE
				ap = 7
				eF = b + (j+ap)&T<<(uint(n)%32)
				gO = *(*int32)(unsafe.Add(a, uint32(eF)))
				cQ = *(*int32)(unsafe.Add(a, uint32(b+(et^cD)<<(uint(n)%32))))
				cR = *(*int32)(unsafe.Add(a, uint32(F)+20))
				eG = gO + bO + (base.I32_rotl(cQ, a3) ^ base.I32_rotl(cQ, K) ^ int32(uint32(cQ)>>(uint(ao)%32))) + (base.I32_rotl(cR, T) ^ base.I32_rotl(cR, L) ^ int32(uint32(cR)>>(uint(h)%32)))
				*(*int32)(unsafe.Add(a, uint32(eF))) = eG
				gP = *(*int32)(unsafe.Add(a, uint32(S - -64)))
				a4 = 26
				a5 = 21
				eH = gP + (eq + (base.I32_rotl(an, a4) ^ base.I32_rotl(an, a5) ^ base.I32_rotl(an, ap)) + ((ca^b3)&an ^ ca)) + bO
				a6 = 30
				a7 = 19
				aq = eH + (base.I32_rotl(R, a6) ^ base.I32_rotl(R, a7) ^ base.I32_rotl(R, h) + (R&(b9^bN) ^ b9&bN))
				gQ = *(*int32)(unsafe.Add(a, uint32(S+68)))
				a8 = ep + eH
				eI = gQ + ca + (a8&(an^b3) ^ b3) + (base.I32_rotl(a8, a4) ^ base.I32_rotl(a8, a5) ^ base.I32_rotl(a8, ap)) + eu
				ar = base.I32_rotl(aq, a6) ^ base.I32_rotl(aq, a7) ^ base.I32_rotl(aq, h) + (aq&(R^bN) ^ R&bN) + eI
				gR = *(*int32)(unsafe.Add(a, uint32(S+72)))
				a9 = b9 + eI
				eJ = gR + b3 + ew + (a9&(a8^an) ^ an) + (base.I32_rotl(a9, a4) ^ base.I32_rotl(a9, a5) ^ base.I32_rotl(a9, ap))
				as = base.I32_rotl(ar, a6) ^ base.I32_rotl(ar, a7) ^ base.I32_rotl(ar, h) + (ar&(aq^R) ^ aq&R) + eJ
				gS = *(*int32)(unsafe.Add(a, uint32(S+76)))
				ba = bN + eJ
				eK = gS + an + ey + (ba&(a9^a8) ^ a8) + (base.I32_rotl(ba, a4) ^ base.I32_rotl(ba, a5) ^ base.I32_rotl(ba, ap))
				at = base.I32_rotl(as, a6) ^ base.I32_rotl(as, a7) ^ base.I32_rotl(as, h) + (as&(aq^ar) ^ aq&ar) + eK
				gT = *(*int32)(unsafe.Add(a, uint32(S+80)))
				bb = R + eK
				eL = gT + a8 + eA + (bb&(a9^ba) ^ a9) + (base.I32_rotl(bb, a4) ^ base.I32_rotl(bb, a5) ^ base.I32_rotl(bb, ap))
				U = base.I32_rotl(at, a6) ^ base.I32_rotl(at, a7) ^ base.I32_rotl(at, h) + (at&(ar^as) ^ ar&as) + eL
				gU = *(*int32)(unsafe.Add(a, uint32(S+84)))
				au = aq + eL
				eM = gU + a9 + eC + (au&(bb^ba) ^ ba) + (base.I32_rotl(au, a4) ^ base.I32_rotl(au, a5) ^ base.I32_rotl(au, ap))
				bc = base.I32_rotl(U, a6) ^ base.I32_rotl(U, a7) ^ base.I32_rotl(U, h) + (U&(at^as) ^ at&as) + eM
				gV = *(*int32)(unsafe.Add(a, uint32(S+88)))
				bE = eM + ar
				eN = gV + ba + eE + (bE&(bb^au) ^ bb) + (base.I32_rotl(bE, a4) ^ base.I32_rotl(bE, a5) ^ base.I32_rotl(bE, ap))
				bP = base.I32_rotl(bc, a6) ^ base.I32_rotl(bc, a7) ^ base.I32_rotl(bc, h) + (bc&(U^at) ^ U&at) + eN
				gW = *(*int32)(unsafe.Add(a, uint32(S+92)))
				bQ = eN + as
				eO = gW + bb + eG + (bQ&(bE^au) ^ au) + (base.I32_rotl(bQ, a4) ^ base.I32_rotl(bQ, a5) ^ base.I32_rotl(bQ, ap))
				eP = base.I32_rotl(bP, a6) ^ base.I32_rotl(bP, a7) ^ base.I32_rotl(bP, h) + (bP&(bc^U) ^ bc&U) + eO
				eQ = eO + at
				if uint32(j) < 56 {
					R = eP
					b9 = bc
					ep = U
					ca = bE
					bN = bP
					an = eQ
					S = S + 32
					b3 = bQ
					eq = au
					j = j + cD
					continue
				}
				break
				break
			}
			eR = au + cm
			*(*int32)(unsafe.Add(a, uint32(l1)+28)) = eR
			eS = bE + bZ
			*(*int32)(unsafe.Add(a, uint32(l1)+24)) = eS
			eT = bQ + bL
			*(*int32)(unsafe.Add(a, uint32(l1)+20)) = eT
			eU = eQ + Q
			*(*int32)(unsafe.Add(a, uint32(l1)+16)) = eU
			eV = U + cn
			*(*int32)(unsafe.Add(a, uint32(l1)+12)) = eV
			eW = bc + b0
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = eW
			eX = bP + bC
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = eX
			eY = eP + J
			*(*int32)(unsafe.Add(a, uint32(l1))) = eY
			eZ = dS - 1
			if eZ != 0 {
				f = f - -64
				dS = eZ
				J = eY
				Q = eU
				bC = eX
				bL = eT
				bZ = eS
				b0 = eW
				cm = eR
				cn = eV
				continue
			}
			break
			break
		}
		cS = 0
	}
	e0 = 56 - cS
	if e0 != 0 {
		base.MemoryFill(m, bK+cS, int32(0), e0)
	} else {
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	e1 = 16
	e2 = -16711936
	ce = 8
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = int32(uint32((cT^base.I32_rotr(cT, e1))&e2)>>(uint(ce)%32)) ^ base.I32_rotr(cT, ce)
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+100)) = int32(uint32((cU^base.I32_rotr(cU, e1))&e2)>>(uint(ce)%32)) ^ base.I32_rotr(cU, ce)
	gX = m.G0
	c = gX + -64
	gY = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	gZ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	g0 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = bK
	e3 = 1
	N = g5
	V = g1
	bF = g4
	bR = g0
	b4 = gZ
	b5 = g3
	cV = gY
	cW = g2
	for {
		o = 16
		cX = *(*int32)(unsafe.Add(a, uint32(g)))
		G = -16711936
		e = 8
		e4 = int32(uint32((cX^base.I32_rotr(cX, o))&G)>>(uint(e)%32)) ^ base.I32_rotr(cX, e)
		*(*int32)(unsafe.Add(a, uint32(c))) = e4
		g6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
		g7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
		g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
		cY = 24
		g9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
		e5 = g6 | (g7<<(uint(o)%32) | g8<<(uint(cY)%32) | g9<<(uint(e)%32))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = e5
		ha = int32(*(*uint8)(unsafe.Add(a, uint32(g)+11)))
		hb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
		hc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
		hd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
		e6 = ha | (hb<<(uint(o)%32) | hc<<(uint(cY)%32) | hd<<(uint(e)%32))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = e6
		he = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
		hf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
		hg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
		hh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
		e7 = he | (hf<<(uint(o)%32) | hg<<(uint(cY)%32) | hh<<(uint(e)%32))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = e7
		cZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
		e8 = int32(uint32((cZ^base.I32_rotr(cZ, o))&G)>>(uint(e)%32)) ^ base.I32_rotr(cZ, e)
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = e8
		c0 = *(*int32)(unsafe.Add(a, uint32(g)+20))
		e9 = int32(uint32((c0^base.I32_rotr(c0, o))&G)>>(uint(e)%32)) ^ base.I32_rotr(c0, e)
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = e9
		c1 = *(*int32)(unsafe.Add(a, uint32(g)+24))
		fa = int32(uint32((c1^base.I32_rotr(c1, o))&G)>>(uint(e)%32)) ^ base.I32_rotr(c1, e)
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = fa
		c2 = *(*int32)(unsafe.Add(a, uint32(g)+28))
		fb = int32(uint32((c2^base.I32_rotr(c2, o))&G)>>(uint(e)%32)) ^ base.I32_rotr(c2, e)
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = fb
		c3 = *(*int32)(unsafe.Add(a, uint32(g)+32))
		fc = int32(uint32((c3^base.I32_rotr(c3, o))&G)>>(uint(e)%32)) ^ base.I32_rotr(c3, e)
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = fc
		c4 = *(*int32)(unsafe.Add(a, uint32(g)+36))
		fd = int32(uint32((c4^base.I32_rotr(c4, o))&G)>>(uint(e)%32)) ^ base.I32_rotr(c4, e)
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = fd
		c5 = *(*int32)(unsafe.Add(a, uint32(g)+40))
		fe = int32(uint32((c5^base.I32_rotr(c5, o))&G)>>(uint(e)%32)) ^ base.I32_rotr(c5, e)
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = fe
		c6 = *(*int32)(unsafe.Add(a, uint32(g)+44))
		ff = int32(uint32((c6^base.I32_rotr(c6, o))&G)>>(uint(e)%32)) ^ base.I32_rotr(c6, e)
		*(*int32)(unsafe.Add(a, uint32(c)+44)) = ff
		c7 = *(*int32)(unsafe.Add(a, uint32(g)+48))
		fg = int32(uint32((c7^base.I32_rotr(c7, o))&G)>>(uint(e)%32)) ^ base.I32_rotr(c7, e)
		*(*int32)(unsafe.Add(a, uint32(c)+48)) = fg
		c8 = *(*int32)(unsafe.Add(a, uint32(g)+52))
		fh = int32(uint32((c8^base.I32_rotr(c8, o))&G)>>(uint(e)%32)) ^ base.I32_rotr(c8, e)
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = fh
		c9 = *(*int32)(unsafe.Add(a, uint32(g)+56))
		fi = int32(uint32((c9^base.I32_rotr(c9, o))&G)>>(uint(e)%32)) ^ base.I32_rotr(c9, e)
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = fi
		da = *(*int32)(unsafe.Add(a, uint32(g)+60))
		fj = int32(uint32((da^base.I32_rotr(da, o))&G)>>(uint(e)%32)) ^ base.I32_rotr(da, e)
		*(*int32)(unsafe.Add(a, uint32(c)+60)) = fj
		w = 26
		x = 21
		y = 7
		fk = base.I32_rotl(V, w) ^ base.I32_rotl(V, x) ^ base.I32_rotl(V, y) + cV + ((bR^b4)&V ^ b4) + e4 + 1116352408
		z = 30
		A = 19
		B = 10
		av = fk + ((bF^b5)&N ^ bF&b5 + (base.I32_rotl(N, z) ^ base.I32_rotl(N, A) ^ base.I32_rotl(N, B)))
		bd = fk + cW
		fl = b4 + (bd&(V^bR) ^ bR) + (base.I32_rotl(bd, w) ^ base.I32_rotl(bd, x) ^ base.I32_rotl(bd, y)) + e5 + 1899447441
		aw = base.I32_rotl(av, z) ^ base.I32_rotl(av, A) ^ base.I32_rotl(av, B) + (av&(N^bF) ^ N&bF) + fl
		be = fl + b5
		fm = e6 + bR + (be&(bd^V) ^ V) + (base.I32_rotl(be, w) ^ base.I32_rotl(be, x) ^ base.I32_rotl(be, y)) - 1245643825
		ax = base.I32_rotl(aw, z) ^ base.I32_rotl(aw, A) ^ base.I32_rotl(aw, B) + (aw&(av^N) ^ av&N) + fm
		bf = fm + bF
		fn = e7 + V + (bf&(bd^be) ^ bd) + (base.I32_rotl(bf, w) ^ base.I32_rotl(bf, x) ^ base.I32_rotl(bf, y)) - 373957723
		ay = base.I32_rotl(ax, z) ^ base.I32_rotl(ax, A) ^ base.I32_rotl(ax, B) + (ax&(av^aw) ^ av&aw) + fn
		bg = N + fn
		fo = bd + e8 + (bg&(be^bf) ^ be) + (base.I32_rotl(bg, w) ^ base.I32_rotl(bg, x) ^ base.I32_rotl(bg, y)) + 961987163
		az = base.I32_rotl(ay, z) ^ base.I32_rotl(ay, A) ^ base.I32_rotl(ay, B) + (ay&(aw^ax) ^ aw&ax) + fo
		bh = av + fo
		fp = be + e9 + (bh&(bg^bf) ^ bf) + (base.I32_rotl(bh, w) ^ base.I32_rotl(bh, x) ^ base.I32_rotl(bh, y)) + 1508970993
		aA = base.I32_rotl(az, z) ^ base.I32_rotl(az, A) ^ base.I32_rotl(az, B) + (az&(ay^ax) ^ ay&ax) + fp
		bi = aw + fp
		fq = bf + fa + (bi&(bg^bh) ^ bg) + (base.I32_rotl(bi, w) ^ base.I32_rotl(bi, x) ^ base.I32_rotl(bi, y)) - 1841331548
		aB = base.I32_rotl(aA, z) ^ base.I32_rotl(aA, A) ^ base.I32_rotl(aA, B) + (aA&(az^ay) ^ az&ay) + fq
		bj = ax + fq
		fr = bg + fb + (bj&(bh^bi) ^ bh) + (base.I32_rotl(bj, w) ^ base.I32_rotl(bj, x) ^ base.I32_rotl(bj, y)) - 1424204075
		aC = base.I32_rotl(aB, z) ^ base.I32_rotl(aB, A) ^ base.I32_rotl(aB, B) + (aB&(aA^az) ^ aA&az) + fr
		bk = ay + fr
		fs = bh + fc + (bk&(bj^bi) ^ bi) + (base.I32_rotl(bk, w) ^ base.I32_rotl(bk, x) ^ base.I32_rotl(bk, y)) - 670586216
		aD = base.I32_rotl(aC, z) ^ base.I32_rotl(aC, A) ^ base.I32_rotl(aC, B) + (aC&(aA^aB) ^ aA&aB) + fs
		bl = az + fs
		ft = bi + fd + (bl&(bk^bj) ^ bj) + (base.I32_rotl(bl, w) ^ base.I32_rotl(bl, x) ^ base.I32_rotl(bl, y)) + 310598401
		aE = base.I32_rotl(aD, z) ^ base.I32_rotl(aD, A) ^ base.I32_rotl(aD, B) + (aD&(aB^aC) ^ aB&aC) + ft
		bm = aA + ft
		fu = bj + fe + (bm&(bl^bk) ^ bk) + (base.I32_rotl(bm, w) ^ base.I32_rotl(bm, x) ^ base.I32_rotl(bm, y)) + 607225278
		aF = base.I32_rotl(aE, z) ^ base.I32_rotl(aE, A) ^ base.I32_rotl(aE, B) + (aE&(aD^aC) ^ aD&aC) + fu
		bn = aB + fu
		fv = bk + ff + (bn&(bl^bm) ^ bl) + (base.I32_rotl(bn, w) ^ base.I32_rotl(bn, x) ^ base.I32_rotl(bn, y)) + 1426881987
		aG = base.I32_rotl(aF, z) ^ base.I32_rotl(aF, A) ^ base.I32_rotl(aF, B) + (aF&(aD^aE) ^ aD&aE) + fv
		bo = fv + aC
		fw = bl + fg + (bo&(bn^bm) ^ bm) + (base.I32_rotl(bo, w) ^ base.I32_rotl(bo, x) ^ base.I32_rotl(bo, y)) + 1925078388
		aH = base.I32_rotl(aG, z) ^ base.I32_rotl(aG, A) ^ base.I32_rotl(aG, B) + (aG&(aF^aE) ^ aF&aE) + fw
		bp = fw + aD
		fx = bm + fh + (bp&(bn^bo) ^ bn) + (base.I32_rotl(bp, w) ^ base.I32_rotl(bp, x) ^ base.I32_rotl(bp, y)) - 2132889090
		bG = base.I32_rotl(aH, z) ^ base.I32_rotl(aH, A) ^ base.I32_rotl(aH, B) + (aH&(aF^aG) ^ aF&aG) + fx
		bS = fx + aE
		fy = bn + fi + (bS&(bo^bp) ^ bo) + (base.I32_rotl(bS, w) ^ base.I32_rotl(bS, x) ^ base.I32_rotl(bS, y)) - 1680079193
		b6 = base.I32_rotl(bG, z) ^ base.I32_rotl(bG, A) ^ base.I32_rotl(bG, B) + (bG&(aH^aG) ^ aH&aG) + fy
		b7 = aF + fy
		fz = bo + fj + (b7&(bS^bp) ^ bp) + (base.I32_rotl(b7, w) ^ base.I32_rotl(b7, x) ^ base.I32_rotl(b7, y)) - 1046744716
		W = base.I32_rotl(b6, z) ^ base.I32_rotl(b6, A) ^ base.I32_rotl(b6, B) + (b6&(bG^aH) ^ bG&aH) + fz
		cf = bG
		fA = aH
		cg = bS
		bT = b6
		aI = fz + aG
		X = 23642784
		b8 = b7
		fB = bp
		k = o
		for {
			db = 9
			p = 2
			hi = *(*int32)(unsafe.Add(a, uint32(c+(k+db)&db<<(uint(p)%32))))
			fC = 1
			fD = c + (k+fC)&db<<(uint(p)%32)
			ch = *(*int32)(unsafe.Add(a, uint32(fD)))
			i = 10
			hj = *(*int32)(unsafe.Add(a, uint32(c+(k+i)&i<<(uint(p)%32))))
			dc = 8
			fE = k & dc
			H = c + fE<<(uint(p)%32)
			dd = *(*int32)(unsafe.Add(a, uint32(H)+8))
			bq = 25
			O = 14
			aJ = 3
			Y = 15
			ci = *(*int32)(unsafe.Add(a, uint32(c+(k-fC)&Y<<(uint(p)%32))))
			P = 13
			fF = ch + hj + (base.I32_rotl(dd, bq) ^ base.I32_rotl(dd, O) ^ int32(uint32(dd)>>(uint(aJ)%32))) + (base.I32_rotl(ci, Y) ^ base.I32_rotl(ci, P) ^ int32(uint32(ci)>>(uint(i)%32)))
			*(*int32)(unsafe.Add(a, uint32(fD))) = fF
			fG = c + (k+p)&i<<(uint(p)%32)
			hk = *(*int32)(unsafe.Add(a, uint32(fG)))
			de = 11
			hl = *(*int32)(unsafe.Add(a, uint32(c+(k+de)&de<<(uint(p)%32))))
			hm = *(*int32)(unsafe.Add(a, uint32(H)))
			cj = *(*int32)(unsafe.Add(a, uint32(c+(k+O)&O<<(uint(p)%32))))
			bU = hm + (hi + (base.I32_rotl(ch, bq) ^ base.I32_rotl(ch, O) ^ int32(uint32(ch)>>(uint(aJ)%32)))) + (base.I32_rotl(cj, Y) ^ base.I32_rotl(cj, P) ^ int32(uint32(cj)>>(uint(i)%32)))
			df = *(*int32)(unsafe.Add(a, uint32(H)+12))
			fH = hk + (hl + (base.I32_rotl(bU, Y) ^ base.I32_rotl(bU, P) ^ int32(uint32(bU)>>(uint(i)%32)))) + (base.I32_rotl(df, bq) ^ base.I32_rotl(df, O) ^ int32(uint32(df)>>(uint(aJ)%32)))
			*(*int32)(unsafe.Add(a, uint32(fG))) = fH
			fI = c + (k+aJ)&de<<(uint(p)%32)
			hn = *(*int32)(unsafe.Add(a, uint32(fI)))
			dg = 12
			ho = *(*int32)(unsafe.Add(a, uint32(c+(k+dg)&dg<<(uint(p)%32))))
			dh = *(*int32)(unsafe.Add(a, uint32(H)+16))
			di = *(*int32)(unsafe.Add(a, uint32(H)+4))
			fJ = hn + (ho + (base.I32_rotl(dh, bq) ^ base.I32_rotl(dh, O) ^ int32(uint32(dh)>>(uint(aJ)%32)))) + (base.I32_rotl(di, Y) ^ base.I32_rotl(di, P) ^ int32(uint32(di)>>(uint(i)%32)))
			*(*int32)(unsafe.Add(a, uint32(fI))) = fJ
			*(*int32)(unsafe.Add(a, uint32(H))) = bU
			fK = c + (k+4)&dg<<(uint(p)%32)
			hp = *(*int32)(unsafe.Add(a, uint32(fK)))
			hq = *(*int32)(unsafe.Add(a, uint32(c+(k+P)&P<<(uint(p)%32))))
			dj = *(*int32)(unsafe.Add(a, uint32(H)+20))
			dk = *(*int32)(unsafe.Add(a, uint32(H)+8))
			fL = hp + (hq + (base.I32_rotl(dj, bq) ^ base.I32_rotl(dj, O) ^ int32(uint32(dj)>>(uint(aJ)%32)))) + (base.I32_rotl(dk, Y) ^ base.I32_rotl(dk, P) ^ int32(uint32(dk)>>(uint(i)%32)))
			*(*int32)(unsafe.Add(a, uint32(fK))) = fL
			fM = c + (k+5)&P<<(uint(p)%32)
			hr = *(*int32)(unsafe.Add(a, uint32(fM)))
			dl = *(*int32)(unsafe.Add(a, uint32(H)+24))
			dm = *(*int32)(unsafe.Add(a, uint32(H)+12))
			fN = cj + hr + (base.I32_rotl(dl, bq) ^ base.I32_rotl(dl, O) ^ int32(uint32(dl)>>(uint(aJ)%32))) + (base.I32_rotl(dm, Y) ^ base.I32_rotl(dm, P) ^ int32(uint32(dm)>>(uint(i)%32)))
			*(*int32)(unsafe.Add(a, uint32(fM))) = fN
			fO = c + (k+6)&O<<(uint(p)%32)
			hs = *(*int32)(unsafe.Add(a, uint32(fO)))
			dn = *(*int32)(unsafe.Add(a, uint32(H)+28))
			do = *(*int32)(unsafe.Add(a, uint32(H)+16))
			fP = ci + hs + (base.I32_rotl(dn, bq) ^ base.I32_rotl(dn, O) ^ int32(uint32(dn)>>(uint(aJ)%32))) + (base.I32_rotl(do, Y) ^ base.I32_rotl(do, P) ^ int32(uint32(do)>>(uint(i)%32)))
			*(*int32)(unsafe.Add(a, uint32(fO))) = fP
			aK = 7
			fQ = c + (k+aK)&Y<<(uint(p)%32)
			ht = *(*int32)(unsafe.Add(a, uint32(fQ)))
			dp = *(*int32)(unsafe.Add(a, uint32(c+(fE^dc)<<(uint(p)%32))))
			dq = *(*int32)(unsafe.Add(a, uint32(H)+20))
			fR = ht + bU + (base.I32_rotl(dp, bq) ^ base.I32_rotl(dp, O) ^ int32(uint32(dp)>>(uint(aJ)%32))) + (base.I32_rotl(dq, Y) ^ base.I32_rotl(dq, P) ^ int32(uint32(dq)>>(uint(i)%32)))
			*(*int32)(unsafe.Add(a, uint32(fQ))) = fR
			hu = *(*int32)(unsafe.Add(a, uint32(X - -64)))
			br = 26
			bs = 21
			fS = hu + (fB + (base.I32_rotl(aI, br) ^ base.I32_rotl(aI, bs) ^ base.I32_rotl(aI, aK)) + ((cg^b8)&aI ^ cg)) + bU
			bt = 30
			bu = 19
			aL = fS + (base.I32_rotl(W, bt) ^ base.I32_rotl(W, bu) ^ base.I32_rotl(W, i) + (W&(cf^bT) ^ cf&bT))
			hv = *(*int32)(unsafe.Add(a, uint32(X+68)))
			bv = fA + fS
			fT = hv + cg + (bv&(aI^b8) ^ b8) + (base.I32_rotl(bv, br) ^ base.I32_rotl(bv, bs) ^ base.I32_rotl(bv, aK)) + fF
			aM = base.I32_rotl(aL, bt) ^ base.I32_rotl(aL, bu) ^ base.I32_rotl(aL, i) + (aL&(W^bT) ^ W&bT) + fT
			hw = *(*int32)(unsafe.Add(a, uint32(X+72)))
			bw = cf + fT
			fU = hw + b8 + fH + (bw&(bv^aI) ^ aI) + (base.I32_rotl(bw, br) ^ base.I32_rotl(bw, bs) ^ base.I32_rotl(bw, aK))
			aN = base.I32_rotl(aM, bt) ^ base.I32_rotl(aM, bu) ^ base.I32_rotl(aM, i) + (aM&(aL^W) ^ aL&W) + fU
			hx = *(*int32)(unsafe.Add(a, uint32(X+76)))
			bx = bT + fU
			fV = hx + aI + fJ + (bx&(bw^bv) ^ bv) + (base.I32_rotl(bx, br) ^ base.I32_rotl(bx, bs) ^ base.I32_rotl(bx, aK))
			aO = base.I32_rotl(aN, bt) ^ base.I32_rotl(aN, bu) ^ base.I32_rotl(aN, i) + (aN&(aL^aM) ^ aL&aM) + fV
			hy = *(*int32)(unsafe.Add(a, uint32(X+80)))
			by = W + fV
			fW = hy + bv + fL + (by&(bw^bx) ^ bw) + (base.I32_rotl(by, br) ^ base.I32_rotl(by, bs) ^ base.I32_rotl(by, aK))
			Z = base.I32_rotl(aO, bt) ^ base.I32_rotl(aO, bu) ^ base.I32_rotl(aO, i) + (aO&(aM^aN) ^ aM&aN) + fW
			hz = *(*int32)(unsafe.Add(a, uint32(X+84)))
			aP = aL + fW
			fX = hz + bw + fN + (aP&(by^bx) ^ bx) + (base.I32_rotl(aP, br) ^ base.I32_rotl(aP, bs) ^ base.I32_rotl(aP, aK))
			bz = base.I32_rotl(Z, bt) ^ base.I32_rotl(Z, bu) ^ base.I32_rotl(Z, i) + (Z&(aO^aN) ^ aO&aN) + fX
			hA = *(*int32)(unsafe.Add(a, uint32(X+88)))
			bH = fX + aM
			fY = hA + bx + fP + (bH&(by^aP) ^ by) + (base.I32_rotl(bH, br) ^ base.I32_rotl(bH, bs) ^ base.I32_rotl(bH, aK))
			bV = base.I32_rotl(bz, bt) ^ base.I32_rotl(bz, bu) ^ base.I32_rotl(bz, i) + (bz&(Z^aO) ^ Z&aO) + fY
			hB = *(*int32)(unsafe.Add(a, uint32(X+92)))
			bW = fY + aN
			fZ = hB + by + fR + (bW&(bH^aP) ^ aP) + (base.I32_rotl(bW, br) ^ base.I32_rotl(bW, bs) ^ base.I32_rotl(bW, aK))
			f0 = base.I32_rotl(bV, bt) ^ base.I32_rotl(bV, bu) ^ base.I32_rotl(bV, i) + (bV&(bz^Z) ^ bz&Z) + fZ
			f1 = fZ + aO
			if uint32(k) < 56 {
				W = f0
				cf = bz
				fA = Z
				cg = bH
				bT = bV
				aI = f1
				X = X + 32
				b8 = bW
				fB = aP
				k = k + dc
				continue
			}
			break
			break
		}
		f2 = aP + cV
		*(*int32)(unsafe.Add(a, uint32(l1)+28)) = f2
		f3 = bH + b4
		*(*int32)(unsafe.Add(a, uint32(l1)+24)) = f3
		f4 = bW + bR
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = f4
		f5 = f1 + V
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = f5
		f6 = Z + cW
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = f6
		f7 = bz + b5
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f7
		f8 = bV + bF
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f8
		f9 = f0 + N
		*(*int32)(unsafe.Add(a, uint32(l1))) = f9
		ga = e3 - 1
		if ga != 0 {
			g = g - -64
			e3 = ga
			N = f9
			V = f5
			bF = f8
			bR = f4
			b4 = f3
			b5 = f7
			cV = f2
			cW = f6
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = 0
	Fn15844(m, bK, 64)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		return 0
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	switch dr - 24 {
	case 0:
		dH = *(*int32)(unsafe.Add(a, uint32(l1)))
		bX = 16
		bY = -16711936
		I = 8
		*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32((dH^base.I32_rotr(dH, bX))&bY)>>(uint(I)%32)) ^ base.I32_rotr(dH, I)
		dI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = int32(uint32((dI^base.I32_rotr(dI, bX))&bY)>>(uint(I)%32)) ^ base.I32_rotr(dI, I)
		dJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = int32(uint32((dJ^base.I32_rotr(dJ, bX))&bY)>>(uint(I)%32)) ^ base.I32_rotr(dJ, I)
		dK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32((dK^base.I32_rotr(dK, bX))&bY)>>(uint(I)%32)) ^ base.I32_rotr(dK, I)
		dL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = int32(uint32((dL^base.I32_rotr(dL, bX))&bY)>>(uint(I)%32)) ^ base.I32_rotr(dL, I)
		dM = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = int32(uint32((dM^base.I32_rotr(dM, bX))&bY)>>(uint(I)%32)) ^ base.I32_rotr(dM, I)
		return 1
	default:
		if 32 < uint32(dr) {
			dQ = 0
		} else {
			if uint32(dr) < 4 {
				dQ = 1
			} else {
				dN = l0
				dO = l1
				gb = 0
				for {
					dP = *(*int32)(unsafe.Add(a, uint32(dO)))
					gc = 8
					*(*int32)(unsafe.Add(a, uint32(dN))) = int32(uint32((dP^base.I32_rotr(dP, int32(16)))&-16711936)>>(uint(gc)%32)) ^ base.I32_rotr(dP, gc)
					gd = 1
					ge = 4
					gf = gb + gd
					hD = *(*int32)(unsafe.Add(a, uint32(l1)+108))
					if uint32(gf) < uint32(int32(uint32(hD)>>2)) {
						dN = dN + ge
						dO = dO + ge
						gb = gf
						continue
					}
					break
					break
				}
				dQ = gd
			}
		}
		return dQ
	case 4:
		dA = *(*int32)(unsafe.Add(a, uint32(l1)))
		bI = 16
		bJ = -16711936
		D = 8
		*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32((dA^base.I32_rotr(dA, bI))&bJ)>>(uint(D)%32)) ^ base.I32_rotr(dA, D)
		dB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = int32(uint32((dB^base.I32_rotr(dB, bI))&bJ)>>(uint(D)%32)) ^ base.I32_rotr(dB, D)
		dC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = int32(uint32((dC^base.I32_rotr(dC, bI))&bJ)>>(uint(D)%32)) ^ base.I32_rotr(dC, D)
		dD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32((dD^base.I32_rotr(dD, bI))&bJ)>>(uint(D)%32)) ^ base.I32_rotr(dD, D)
		dE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = int32(uint32((dE^base.I32_rotr(dE, bI))&bJ)>>(uint(D)%32)) ^ base.I32_rotr(dE, D)
		dF = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = int32(uint32((dF^base.I32_rotr(dF, bI))&bJ)>>(uint(D)%32)) ^ base.I32_rotr(dF, D)
		dG = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = int32(uint32((dG^base.I32_rotr(dG, bI))&bJ)>>(uint(D)%32)) ^ base.I32_rotr(dG, D)
		return 1
	case 8:
		ds = *(*int32)(unsafe.Add(a, uint32(l1)))
		bA = 16
		bB = -16711936
		C = 8
		*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32((ds^base.I32_rotr(ds, bA))&bB)>>(uint(C)%32)) ^ base.I32_rotr(ds, C)
		dt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = int32(uint32((dt^base.I32_rotr(dt, bA))&bB)>>(uint(C)%32)) ^ base.I32_rotr(dt, C)
		du = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = int32(uint32((du^base.I32_rotr(du, bA))&bB)>>(uint(C)%32)) ^ base.I32_rotr(du, C)
		dv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32((dv^base.I32_rotr(dv, bA))&bB)>>(uint(C)%32)) ^ base.I32_rotr(dv, C)
		dw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = int32(uint32((dw^base.I32_rotr(dw, bA))&bB)>>(uint(C)%32)) ^ base.I32_rotr(dw, C)
		dx = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = int32(uint32((dx^base.I32_rotr(dx, bA))&bB)>>(uint(C)%32)) ^ base.I32_rotr(dx, C)
		dy = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = int32(uint32((dy^base.I32_rotr(dy, bA))&bB)>>(uint(C)%32)) ^ base.I32_rotr(dy, C)
		dz = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = int32(uint32((dz^base.I32_rotr(dz, bA))&bB)>>(uint(C)%32)) ^ base.I32_rotr(dz, C)
		return 1
	}
}
func Fn20408(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, y, g, W, z, A, X, n, Y, Z, aa, ab, B, ac, ad, ae int32
	var h, af, ag, ah, ai, aj, o, ak, al, am, p, an, ao, ap, aq, q int32
	var d, i, C, e, ar, D, E, as, at, au, av, F, aw, ax, ay, j int32
	var az, aA, aB, aC, aD, r, aE, aF, aG, s, aH, aI, aJ, aK, t, b int32
	var aL, aM, aN, G, aO, aP, f, aQ, u, aR, H, k, aS, I, J, c int32
	var K, aT, aU, aV, v, w, aW, l int32
	var L, N, O, P, x, Q, R, S, T, U, aX int64
	_, _ = al, aF
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(V)+228))
	if y == 0 {
		goto h
	}
	g = y
k:
	W = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if W != -429938 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if A != 0 {
		c = A
		goto i
	}
h:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if n != 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, _consts[98]))
	if aa != 0 {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, _consts[99]))
	ap = m.T0[ao].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	q = ap
o:
	if q != 0 {
		d = q
		goto c
	}
	return 7
b:
	return l
i:
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 4 <= K {
		goto p
	}
	v = K
q:
	w = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+38)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v + w
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = aW + w
	*(*int32)(unsafe.Add(a, uint32(c+v<<2+8))) = l1
	l = 0
	goto b
l:
	z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if z != 0 {
		g = z
		goto k
	}
	goto h
c:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = x
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = *(*int32)(unsafe.Add(a, uint32(i)+228))
	if C != 0 {
		goto r
	}
s:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if E != 0 {
		goto t
	}
	au = *(*int32)(unsafe.Add(a, _consts[98]))
	if au != 0 {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, _consts[99]))
	aJ = m.T0[aI].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	t = aJ
v:
	if t == 0 {
		goto d
	}
	b = t
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -429938
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(i)+228))
	*(*int32)(unsafe.Add(a, uint32(i)+228)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aN != 0 {
		f = b
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = -1
	f = b
e:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 14083
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
w:
	u = 7
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(aR)+228))
	if H == 0 {
		l = u
		goto b
	}
	k = H
x:
	aS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aS != -429938 {
		goto y
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if J == 0 {
		l = u
		goto b
	}
	c = J
	goto i
m:
	Y = Fn19876(m, n, 24)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		q = Y
		goto o
	}
a:
	return 0
n:
	ab = *(*int32)(unsafe.Add(a, _consts[100]))
	B = m.T0[ab].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[101]))
	if uint32(ad) <= 23 {
		goto z
	}
A:
	L = *(*int64)(unsafe.Add(a, _consts[102]))
	if L <= 0 {
		goto f
	}
	N = base.I64_extend_i32_s(B)
	O = int64(*(*uint32)(unsafe.Add(a, _consts[103])))
	if L-N <= O {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = 0
f:
	ae = *(*int32)(unsafe.Add(a, _consts[99]))
	h = m.T0[ae].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if h == 0 {
		goto C
	}
	ag = *(*int32)(unsafe.Add(a, _consts[105]))
	ah = m.T0[ag].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[103]))
	o = ah + aj
	*(*int32)(unsafe.Add(a, _consts[103])) = o
	ak = *(*int32)(unsafe.Add(a, _consts[106]))
	if uint32(ak) < uint32(o) {
		goto D
	}
E:
	al = 25702052
	am = *(*int32)(unsafe.Add(a, _consts[107]))
	p = am + 1
	*(*int32)(unsafe.Add(a, _consts[107])) = p
	an = *(*int32)(unsafe.Add(a, _consts[108]))
	if uint32(p) <= uint32(an) {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = p
	d = h
	goto c
z:
	*(*int32)(unsafe.Add(a, _consts[101])) = 24
	goto A
B:
	*(*int32)(unsafe.Add(a, _consts[104])) = 1
	P = *(*int64)(unsafe.Add(a, _consts[109]))
	if P == 0 {
		goto f
	}
	if O < P-N {
		goto f
	}
	return 7
C:
	return 7
D:
	*(*int32)(unsafe.Add(a, _consts[106])) = o
	goto E
d:
	Fn20409(m, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto w
F:
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if G == 0 {
		f = e
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.T0[G].(func(*base.Module, int32))(m, aO)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	f = e
	goto e
r:
	e = C
G:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ar == -429938 {
		goto F
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if D != 0 {
		e = D
		goto G
	}
	goto s
t:
	as = Fn19876(m, E, 20)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	t = as
	goto v
u:
	av = *(*int32)(unsafe.Add(a, _consts[100]))
	F = m.T0[av].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, _consts[101]))
	if uint32(ax) <= 19 {
		goto H
	}
I:
	Q = *(*int64)(unsafe.Add(a, _consts[102]))
	if Q <= 0 {
		goto g
	}
	R = base.I64_extend_i32_s(F)
	S = int64(*(*uint32)(unsafe.Add(a, _consts[103])))
	if Q-R <= S {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = 0
g:
	ay = *(*int32)(unsafe.Add(a, _consts[99]))
	j = m.T0[ay].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, _consts[105]))
	aB = m.T0[aA].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, _consts[103]))
	r = aB + aD
	*(*int32)(unsafe.Add(a, _consts[103])) = r
	aE = *(*int32)(unsafe.Add(a, _consts[106]))
	if uint32(aE) < uint32(r) {
		goto K
	}
L:
	aF = 25702052
	aG = *(*int32)(unsafe.Add(a, _consts[107]))
	s = aG + 1
	*(*int32)(unsafe.Add(a, _consts[107])) = s
	aH = *(*int32)(unsafe.Add(a, _consts[108]))
	if uint32(s) <= uint32(aH) {
		b = j
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = s
	b = j
	goto j
H:
	*(*int32)(unsafe.Add(a, _consts[101])) = 20
	goto I
J:
	*(*int32)(unsafe.Add(a, _consts[104])) = 1
	T = *(*int64)(unsafe.Add(a, _consts[109]))
	if T == 0 {
		goto g
	}
	if S < T-R {
		goto g
	}
	goto d
K:
	*(*int32)(unsafe.Add(a, _consts[106])) = r
	goto L
y:
	I = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if I != 0 {
		k = I
		goto x
	}
	l = u
	goto b
p:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn20410(m, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aX
	aV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aV
	v = 3
	goto q
}
func Fn20623(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, an, e, d, C, ao, p, D, E, ap, b, h, q, F, G, r int32
	var H, I, J, s, K, aq, ar, L, N, O, P, Q, R, S, i, as int32
	var at, t, u, v, T, au, av, U, V, w, W, j, aw, ax, X, ay int32
	var az, aA, Y, aB, aC, aD, x, aE, Z, aa, aF, ab, ac, k, y, aG int32
	var aH, aI, ad, aJ, z, aK, ae, af, aL, ag, aM, aN, aO, aP, aQ, ah int32
	var aR, c, ai, aS, aT, aU, aV, aW, aX, aY, aZ, aj, f, a0, A, a1 int32
	var a2, ak, a3, g, a4, l, a5, al, a6, a7, a8, n, B, a9, ba, bb int32
	var bc, am, bd int32
	_, _ = aw, a1
	o = 0
	an = m.G0
	e = an - 16
	m.G0 = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if C == o {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	p = ao + 12
	D = -1
i:
	E = D + 1
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if ap != C {
		p = p + 16
		D = E
		goto i
	}
	b = E
j:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if F == 0 {
		goto k
	}
	G = F
	r = q + 1
	H = o
l:
	I = (H + G&223) * -1640531535
	J = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if J != 0 {
		G = J
		r = r + 1
		H = I
		goto l
	}
	s = I
m:
	K = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if K != 0 {
		goto n
	}
	N = h + 12
	O = h + 16
o:
	P = 25702500
	Q = *(*int32)(unsafe.Add(a, uint32(N)))
	if Q == 0 {
		w = P
		goto d
	}
	R = O
	S = Q
p:
	i = *(*int32)(unsafe.Add(a, uint32(R)))
	as = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if s != as {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)+12))
	t = at
	u = q
q:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if v == T {
		goto r
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[110]))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[110]))))
	if au != av {
		goto f
	}
s:
	U = 1
	t = t + U
	u = u + U
	goto q
h:
	b = -32768
	goto j
k:
	s = o
	goto m
n:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ar = base.I32_rem_u_s(s, aq)
	L = K + ar<<3
	N = L
	O = L + 4
	goto o
d:
	W = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if W == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+364))
	if j == 0 {
		goto b
	}
	aw = base.B2i32(b == 1)
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	X = *(*int32)(unsafe.Add(a, uint32(ax+b<<4)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+181)))
	if ay != 0 {
		goto t
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if az != 0 {
		goto u
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+368))
	if b == 1 {
		goto v
	}
	Y = 16
w:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(W)))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	x = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, aA, Y, aB, aC, X, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if x == 1 {
		goto x
	}
	if x&-3 == 0 {
		goto y
	}
	Z = 1
	aa = 8651362
z:
	Fn19917(m, l0, aa, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Z
c:
	m.G0 = e + 16
	return
A:
	w = P
	goto d
f:
	V = S - 1
	if V != 0 {
		R = i
		S = V
		goto p
	}
	goto A
r:
	if v != 0 {
		goto s
	}
	w = i
	goto d
b:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ag == 0 {
		goto B
	}
	c = ag
C:
	ai = b << 4
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(ai+aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	Fn20495(m, l0, 9265094, e)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+ai)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	aj = aZ + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	A = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if a0 <= A {
		goto D
	}
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = A + ak
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	g = a3 + A*20
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(g))) = 102
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+108))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if a5 <= l {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = l + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	n = a8 + l*20
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(n))) = 156
	B = l
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+87)))
	if ba != 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if B < 0 {
		goto H
	}
	am = B
I:
	Fn20051(m, c, bb+am*20, a4, 0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto c
e:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+181)))
	if aG != 0 {
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if aH != 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)+368))
	if b == 1 {
		goto J
	}
	ad = 8598279
K:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	z = m.T0[y].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, aI, 9, ad, 0, X, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if z == 1 {
		goto L
	}
	if z&-3 == 0 {
		goto M
	}
	ae = 1
	af = 8651362
N:
	Fn19917(m, l0, af, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ae
	goto c
t:
	k = d
	y = j
	goto e
u:
	k = d
	y = j
	goto e
y:
	if x != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+364))
	if ac == 0 {
		goto b
	}
	k = ab
	y = ac
	goto e
v:
	Y = 14
	goto w
a:
	return
x:
	Z = 23
	aa = 8893576
	goto z
M:
	if z != 0 {
		goto c
	}
	goto b
J:
	ad = 8598260
	goto K
L:
	ae = 23
	af = 8893576
	goto N
B:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if aM != 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+80)))
	if aO&8 != 0 {
		goto g
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	aQ = aP | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(aQ)
g:
	ah = Fn20048(m, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if ah == 0 {
		goto c
	}
	c = ah
	goto C
D:
	a1 = Fn20060(m, f, 102, b, 1, aj)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto E
F:
	al = 0
	a6 = Fn20060(m, c, 156, b, al, al)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	B = a6
	goto G
H:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+108))
	am = bc - 1
	goto I
}
func Fn20812(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, ax, ay, g, H, I, az, aA, aB, aC, aD, b, l, u, aE, aF int32
	var J, aG, aH, aI, n, K, h, L, N, aJ, aK, aL, aM, aN, c, f int32
	var v, aO, aP, O, aQ, aR, aS, i, d, P, Q, aT, aU, aV, aW, e int32
	var aX, R, aY, o, p, w, q, x, aZ, S, T, U, V, W, X, A int32
	var Y, r, Z, B, aa, ab, ac, ad, C, y, z, D, ae, af, ag, ah int32
	var ai, aj, E, ak, s, al, F, am, an, ao, ap, aq, ar, G, a0, as int32
	var at, au, a1, av, aw, j, t, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd int32
	_, _, _ = aV, a7, a9
	k = 0
	ax = m.G0
	m.G0 = ax - 32
	ay = m.G0
	if ay < k {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	I = 514
	if H&I != I {
		goto f
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if az != 1 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b = g
	l = aA
g:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if u&2 == 0 {
		goto h
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if aE != 1 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = aF
c:
	K = 0
	if l1 != 2 {
		i = K
		d = 9355702
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	N = 514
	if L&N != N {
		goto i
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	if aJ != 1 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = h
	f = aK
j:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if v&2 == 0 {
		goto k
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if aO != 1 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = aP
	d = f
b:
	if l == 0 {
		goto e
	}
	if d == 0 {
		goto e
	}
	P = base.I32_div_s(n, int32(2))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+120))
	if aU <= P {
		goto o
	}
	e = Fn19863(m, base.I64_extend_i32_s(P+1))
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if e != 0 {
		goto p
	}
	Fn19997(m, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	j = 0
	t = k
d:
	Fn19995(m, l0, j, t-j, 0, 14029)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
q:
	bd = m.G0
	m.G0 = bd + 32
	return
n:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if H&1 != 0 {
		b = g
		l = k
		goto g
	}
	aB = Fn19870(m, g, 1)
	a = m.M
	aC = m.ExcPending
	if aC == 0 {
		aD = *(*int32)(unsafe.Add(a, uint32(l2)))
		b = aD
		l = aB
		goto g
	}
a:
	return
h:
	if u&16 != 0 {
		goto r
	}
	if u&1 != 0 {
		n = 0
		goto c
	}
	aH = Fn19987(m, b, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	n = aH
	goto c
r:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if u&1024 == 0 {
		n = J
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	n = aG + J
	goto c
i:
	if L&1 != 0 {
		c = h
		f = 0
		goto j
	}
	aL = Fn19870(m, h, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = aN
	f = aL
	goto j
k:
	if v&16 != 0 {
		goto s
	}
	if v&1 != 0 {
		i = K
		d = f
		goto b
	}
	aR = Fn19987(m, c, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	i = aR
	d = f
	goto b
s:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v&1024 == 0 {
		i = O
		d = f
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	i = aQ + O
	d = f
	goto b
e:
	goto q
l:
	a3 = *(*int32)(unsafe.Add(a, _consts[98]))
	if a3 != 0 {
		goto t
	}
u:
	bb = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[bb].(func(*base.Module, int32))(m, e)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	aV = Fn19921(m, Q, 8765921, -1, 1, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	j = k
	t = k
	goto d
v:
	o = R
	p = l
	w = e
m:
	q = p + 1
	x = o & 255
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[112]))))
	if aZ&8 == 0 {
		goto w
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[112]))))
	if a0&8 == 0 {
		goto l
	}
	as = 25
	at = 31
	au = 9
	a1 = (G<<(uint(as)%32)>>(uint(at)%32)&au+G)&15 | (x<<(uint(as)%32)>>(uint(at)%32)&au+o)<<4
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(a1)
	av = w + 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if aw != 0 {
		o = aw
		p = p + 2
		w = av
		goto m
	}
	j = e
	t = av
	goto d
p:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if R != 0 {
		goto v
	}
	j = e
	t = e
	goto d
w:
	if uint32(o&255) < 192 {
		goto x
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[113]))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if -65 < T {
		goto y
	}
	U = T
	V = S
	W = q
z:
	X = U&63 | V<<6
	A = W + 1
	Y = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if Y < -64 {
		U = Y
		V = X
		W = A
		goto z
	}
	r = X
	Z = A
A:
	B = 65533
	if r&-2048 == 55296 {
		goto B
	}
	aa = r
C:
	if uint32(r) < 128 {
		goto D
	}
	ab = aa
E:
	if r&-2 == 65534 {
		goto F
	}
	ac = ab
G:
	ad = ac
	C = Z
H:
	y = d
I:
	if uint32(i+d) <= uint32(y) {
		goto l
	}
	z = y + 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if uint32(D) < 192 {
		goto J
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[113]))))
	af = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if -65 < af {
		goto K
	}
	ag = ae
	ah = z
	ai = af
L:
	aj = ai&63 | ag<<6
	E = ah + 1
	ak = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	if ak < -64 {
		ag = aj
		ah = E
		ai = ak
		goto L
	}
	s = aj
	al = E
M:
	F = 65533
	if s&-2048 == 55296 {
		goto N
	}
	am = s
O:
	if uint32(s) < 128 {
		goto P
	}
	an = am
Q:
	if s&-2 == 65534 {
		goto R
	}
	ao = an
S:
	ap = ao
	aq = al
T:
	if ad != ap {
		y = aq
		goto I
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ar != 0 {
		o = ar
		p = C
		goto m
	}
	j = e
	t = w
	goto d
x:
	ad = x
	C = q
	goto H
y:
	r = S
	Z = q
	goto A
B:
	aa = B
	goto C
D:
	ab = B
	goto E
F:
	ac = B
	goto G
J:
	ap = D
	aq = z
	goto T
K:
	s = ae
	al = z
	goto M
N:
	am = F
	goto O
P:
	an = F
	goto Q
R:
	ao = F
	goto S
t:
	a4 = *(*int32)(unsafe.Add(a, _consts[105]))
	a5 = m.T0[a4].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = 25702016
	a8 = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = a8 - a5
	a9 = 25702052
	ba = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = ba - 1
	goto u
}
func Fn21554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ak, b, c, al, B, am, C, o, an, ao, D, j, ap, aq, p, E int32
	var F, G, H, ar, as, at, au, I, J, av, q, K, aw, ax, L, ay int32
	var az, aA, h, aB, N, aC, aD, aE, aF, aG, aH, O, r, aI, aJ, P int32
	var aK, aL, aM, aN, aO, aP, k, Q, aQ, s, R, S, f, i, t, aR int32
	var T, U, V, W, aS, aT, aU, aV, X, u, l, aW, aX, aY, Y, v int32
	var w, Z, aa, aZ, x, a0, a1, ab, a2, a3, a4, ac, a5, ad, a6, ae int32
	var a7, a8, a9, n, ba, d, af, bb, bc, ag, bd, be, bf, bg, e, y int32
	var z, bh, bi, ah, ai, bj, bk, A, bl, bm, aj, bn, bo, bp, g int32
	_ = aq
	ak = m.G0
	b = ak - 1104
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	B = 1
	am = int32(uint32(al)>>(uint(B)%32)) & B
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(am)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if C&2 != 0 {
		goto e
	}
	if C&1 != 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if o == 0 {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+12))
	D = base.B2i32(uint32(ao) <= uint32(an))
n:
	if D == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = base.B2i32(uint32(l3) < 1024)
	if uint32(l3) < 1024 {
		goto o
	}
	p = l2
p:
	E = 65536
	if uint32(E) <= uint32(l3) {
		goto q
	}
	F = l3
r:
	if uint32(l3) < 1024 {
		goto s
	}
	G = F - 12
t:
	H = Fn21827(m, l0, ap, p, G, b+60, b+59)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if H != 0 {
		g = H
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
	if as == 1 {
		goto u
	}
v:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I != 0 {
		goto w
	}
x:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+48)))
	if aH&1 == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = r
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+984))
	if aI == r {
		goto y
	}
	k = O + 16
	Q = Fn21277(m, k, 9350681, 3, b+1096)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if Q != 0 {
		goto z
	}
	s = b + 48
	R = 0
	S = 16405
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(R)
	if l0 == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == 0 {
		goto f
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(f)+84)))
	if i == 0 {
		goto A
	}
	t = i << 1
B:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(t+(f+84)))))
	if S == aR {
		goto f
	}
	T = t - 2
	if T != 0 {
		t = T
		goto B
	}
	if 14 < uint32(i) {
		goto f
	}
	U = i
C:
	V = 1
	*(*uint16)(unsafe.Add(a, uint32(f+U<<(uint(V)%32))+86)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	W = i + V
	*(*uint16)(unsafe.Add(a, uint32(f)+84)) = uint16(W)
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(W)
f:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+980))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+984))
	aU = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, b+1100, aS)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	X = b + 48
	u = int32(*(*uint16)(unsafe.Add(a, uint32(X)+4)))
	if u == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(X)))
	if l == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if aW != 764702 {
		goto g
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(l)+84)))
	if uint32(aX) < uint32(u) {
		goto g
	}
	aY = u - 1
	*(*uint16)(unsafe.Add(a, uint32(l)+84)) = uint16(aY)
g:
	if aU == 0 {
		goto D
	}
	Fn21447(m, l0, 8724542, 0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	n = 42
j:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+1100))
	d = n
	af = ba
E:
	Fn21869(m, af)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if bc&8 == 0 {
		e = d
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ag != 0 {
		goto F
	}
	bf = *(*int32)(unsafe.Add(a, _consts[114]))
	if bf <= 0 {
		e = d
		goto c
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn21456(m, l0, 8958937, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	e = d
c:
	if e != 0 {
		g = e
		goto b
	}
i:
	y = c + 16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto H
	}
	bh = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ah = base.B2i32(uint32(bi) <= uint32(bh))
I:
	if ah != 0 {
		goto e
	}
	ai = Fn21279(m, y, l2, l3, l4)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if ai != 0 {
		g = ai
		goto b
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if bk&1 == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(y)))
	if A == 0 {
		goto J
	}
	bl = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aj = base.B2i32(uint32(bm) <= uint32(bl))
K:
	if aj == 0 {
		goto e
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	bo = bn | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(bo)
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(bp)
e:
	g = 0
b:
	m.G0 = b + 1104
	return g
m:
	D = 1
	goto n
o:
	p = b - -64
	goto p
q:
	F = E
	goto r
s:
	G = 1024
	goto t
a:
	return 0
u:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j)+48)))
	au = at | 1
	*(*uint8)(unsafe.Add(a, uint32(j)+48)) = uint8(au)
	goto v
w:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+55)) = 0
	J = Fn21616(m, b+48, 11, 9349520, b+32)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if J <= 0 {
		goto L
	}
	q = j + 16
	K = Fn21277(m, q, b+48, J, b+1100)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if K != 0 {
		h = K
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = Fn21277(m, q, p, ax, b+1100)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if L != 0 {
		h = L
		goto l
	}
	az = Fn21277(m, q, 9350794, 2, b+1100)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	h = az
l:
	if l0 == 0 {
		goto d
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aB&8 == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if N != 0 {
		goto M
	}
	aE = *(*int32)(unsafe.Add(a, _consts[114]))
	if aE <= 0 {
		goto d
	}
N:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	Fn21456(m, l0, 8958998, b+16)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
d:
	if h != 0 {
		g = h
		goto b
	}
	goto x
L:
	g = 26
	goto b
M:
	aC = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if aC <= 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, _consts[114]))
	if 0 < aD {
		goto N
	}
	goto d
y:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aJ&8 == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if P != 0 {
		goto O
	}
	aM = *(*int32)(unsafe.Add(a, _consts[114]))
	if aM <= 0 {
		goto h
	}
P:
	Fn21456(m, l0, 8720688, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
h:
	aO = Fn21277(m, O+16, 9350786, 5, b+1096)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	e = aO
	goto c
O:
	aK = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if aK <= 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, _consts[114]))
	if 0 < aL {
		goto P
	}
	goto h
z:
	d = Q
	af = r
	goto E
A:
	U = R
	goto C
D:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+1100))
	if Y != 0 {
		goto Q
	}
R:
	a7 = Fn21277(m, k, 9350794, 2, b+1096)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	n = a7
	goto j
Q:
	v = Y
S:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	Z = 58
	aa = Fn27947(m, w, Z)
	a = m.M
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aZ == Z {
		goto T
	}
	x = 0
U:
	if x != 0 {
		goto V
	}
W:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if a1&8 == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ab != 0 {
		goto X
	}
Y:
	Fn21450(m, l0, 8603552, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
k:
	ae = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ae != 0 {
		v = ae
		goto S
	}
	goto R
Z:
	a4 = Fn27955(m, w)
	a = m.M
	ac = Fn21277(m, k, w, a4, b+1096)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if ac != 0 {
		n = ac
		goto j
	}
	ad = Fn21277(m, k, 9350794, 2, b+1096)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if ad != 0 {
		n = ad
		goto j
	}
	goto k
T:
	x = aa
	goto U
V:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if a0 == 32 {
		goto Z
	}
	goto W
X:
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if a2 <= 0 {
		goto k
	}
	goto Y
F:
	bd = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if bd <= 0 {
		e = d
		goto c
	}
	be = *(*int32)(unsafe.Add(a, _consts[114]))
	if 0 < be {
		goto G
	}
	e = d
	goto c
H:
	ah = 1
	goto I
J:
	aj = 1
	goto K
}
func Fn21959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	a := m.M
	var e, b, w, x, f, g, y, n, z, A, B, C, D, h, E, o int32
	var F, G, H, p, q, I, J, K, L, r, c, N, O, P, Q, R int32
	var S, T, i, j, k, l, U, s, V, W, t, X, Y, u, d int32
	var v, Z, aa, ab, ac, ad, ae, af, ag int64
	e = m.G0
	b = e + -64
	m.G0 = b
	if l3 < 0 {
		goto h
	}
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 0 < v {
		goto i
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	switch l2 & -33 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 8:
		c = 136
		goto a
	case 12:
		goto p
	case 16:
		goto q
	case 20:
		goto r
	case 64:
		goto s
	case 68:
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	Fn21447(m, l0, 8422305, e+-32)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	d = 43
c:
	m.G0 = b - -64
	return d
h:
	*(*int64)(unsafe.Add(a, uint32(b))) = l3
	Fn21447(m, l0, 8885799, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		d = 55
		goto c
	}
b:
	return 0
i:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	Fn21447(m, l0, 8462388, e+-48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	d = 55
	goto c
a:
	if l2&3 != 0 {
		goto u
	}
v:
	if l2&16 == 0 {
		goto d
	}
	if uint64(l3) < 126 {
		goto d
	}
	Fn21447(m, l0, 8765743, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	d = 100
	goto c
k:
	if f&1 != 0 {
		goto w
	}
	r = -127
x:
	c = r
	goto a
t:
	Fn21447(m, l0, 8903728, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	d = 43
	goto c
s:
	c = 138
	goto a
r:
	Fn21447(m, l0, 8903767, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	d = 43
	goto c
q:
	c = 137
	goto a
p:
	Fn21447(m, l0, 8903806, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	d = 43
	goto c
o:
	if f&1 != 0 {
		goto y
	}
	q = 2
z:
	c = q
	goto a
l:
	if f&1 != 0 {
		goto A
	}
	p = -126
B:
	c = p
	goto a
n:
	c = (f ^ -1) & 1
	goto a
m:
	if f&1 != 0 {
		goto C
	}
	Fn21447(m, l0, 8780042, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	d = 43
	goto c
j:
	if f&1 != 0 {
		goto D
	}
	Fn21447(m, l0, 8677283, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	d = 43
	goto c
D:
	g = 128
	if l0 == 0 {
		c = g
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if y&8 == 0 {
		c = g
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if n != 0 {
		goto E
	}
	B = *(*int32)(unsafe.Add(a, _consts[115]))
	if B <= 0 {
		c = g
		goto a
	}
F:
	Fn21461(m, l0, 8393947, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	c = g
	goto a
E:
	z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if z <= 0 {
		c = g
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[115]))
	if 0 < A {
		goto F
	}
	c = g
	goto a
C:
	h = 0
	if l0 == h {
		c = h
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if E&8 == 0 {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if o != 0 {
		goto G
	}
H:
	Fn21450(m, l0, 8932522, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	c = h
	goto a
G:
	F = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if F <= 0 {
		c = h
		goto a
	}
	goto H
A:
	p = -128
	goto B
y:
	q = 0
	goto z
w:
	r = -128
	goto x
u:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	O = N&254 | int32(uint32(l2)>>2)&1
	*(*uint8)(unsafe.Add(a, uint32(l1)+25)) = uint8(O)
	goto v
d:
	if l2&64 == 0 {
		goto e
	}
	if uint64(l3) < 126 {
		goto e
	}
	Fn21447(m, l0, 8765674, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	d = 100
	goto c
e:
	if l2&8 == 0 {
		goto f
	}
	if uint64(l3) < 126 {
		goto f
	}
	Fn21447(m, l0, 8765812, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	d = 100
	goto c
f:
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+50)) = uint8(c)
	if 65536 <= uint64(l3) {
		goto I
	}
	if 126 <= uint64(l3) {
		goto J
	}
	i = 6
	j = base.I32_wrap_i64(l3) | -128
	k = e + -12
	l = e + -13
g:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = l3
	*(*int64)(unsafe.Add(a, uint32(l1))) = l3
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(j)
	Fn21967(m, l1, l0, 8763780)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	s = Fn21767(m, l0, l1+20, 4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if s != 0 {
		d = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	t = Fn21277(m, l4, e+-14, i, e+-20)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if t != 0 {
		d = t
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if Y != i {
		goto K
	}
	u = 0
L:
	d = u
	goto c
I:
	S = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+51)) = uint8(S)
	Z = int64(uint64(l3) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+58)) = uint8(Z)
	aa = int64(uint64(l3) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+57)) = uint8(aa)
	ab = int64(uint64(l3) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(ab)
	ac = int64(uint64(l3) >> 32)
	*(*uint8)(unsafe.Add(a, uint32(b)+55)) = uint8(ac)
	ad = int64(uint64(l3) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(b)+54)) = uint8(ad)
	ae = int64(uint64(l3) >> 48)
	*(*uint8)(unsafe.Add(a, uint32(b)+53)) = uint8(ae)
	af = int64(uint64(l3) >> 56)
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(af)
	i = 14
	j = base.I32_wrap_i64(l3)
	k = e + -4
	l = e + -5
	goto g
J:
	T = 254
	*(*uint8)(unsafe.Add(a, uint32(b)+51)) = uint8(T)
	ag = int64(uint64(l3) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(ag)
	i = 8
	j = base.I32_wrap_i64(l3)
	k = e + -10
	l = e + -11
	goto g
K:
	u = 55
	goto L
}
func Fn21986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, b, g, ag, E, F, e, ah, G, H, ai, n, q, aj, r, ak int32
	var I, J, h, s, o, t, al, am, an, u, ao, ap, aq, K, v, ar int32
	var as, L, N, at, i, w, p, x, au, av, aw, y, ax, ay, az, O int32
	var aA, aB, c, z, aC, P, Q, aD, aE, aF, aG, aH, R, aI, aJ, aK int32
	var aL, d, A, aM, aN, aO, S, aP, aQ, aR, aS, T, aT, U, V, W int32
	var f, j, aU, X, Y, k, l, Z, aV, aW, aa, aX, aY, aZ, a0, a1 int32
	var a2, ab, ac, a3 int32
	var B, ad, a4, a5, a6, a7, ae, a8, a9, ba, C, D, bb int64
	af = m.G0
	b = af - 400
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if g == 0 {
		goto g
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ag&8 == 0 {
		goto g
	}
	e = g + 128
q:
	if g == 0 {
		goto h
	}
	if e != g+128 {
		goto h
	}
	Fn21431(m, l0, 3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
h:
	if e == 0 {
		goto b
	}
	G = b + 384
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ai = Fn27955(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	n = l1 & 3
	if n != 0 {
		goto r
	}
	q = 72
s:
	*(*uint8)(unsafe.Add(a, uint32(b)+394)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(q)
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+20)))
	*(*uint16)(unsafe.Add(a, uint32(b)+392)) = uint16(aj)
	r = b + 116 | 1
	ak = *(*int32)(unsafe.Add(a, uint32(b)+384))
	I = 254
	J = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if uint32(I) <= uint32(J) {
		goto t
	}
	h = J
u:
	if h == 0 {
		goto i
	}
	s = r
	o = ak
	t = h - 1
v:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if an == 0 {
		goto i
	}
	u = 1
	if t != 0 {
		s = s + u
		o = o + u
		t = t - u
		goto v
	}
i:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(b)+392)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = Fn21616(m, h+r, 7, 8431160, b - -64)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	K = ap + h + 2
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = K
	v = Fn21484(m, e, b+116, K)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if n == 0 {
		c = v
		goto j
	}
	if v != 0 {
		c = v
		goto j
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2077)))
	if as&128 == 0 {
		goto b
	}
	L = b + 80
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = 9226329
	N = 65
	*(*uint8)(unsafe.Add(a, uint32(b)+394)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(N)
	at = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+20)))
	*(*uint16)(unsafe.Add(a, uint32(b)+392)) = uint16(at)
	B = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = B
	ad = int64(uint64(B) >> 32)
	if 254 <= uint64(ad) {
		goto w
	}
	i = base.I32_wrap_i64(ad)
x:
	if i == 0 {
		goto k
	}
	w = r
	p = base.I32_wrap_i64(B)
	x = i - 1
y:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aw == 0 {
		goto k
	}
	y = 1
	if x != 0 {
		w = w + y
		p = p + y
		x = x - y
		goto y
	}
k:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(b)+392)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	ay = Fn21616(m, i+b+117, 7, 8431160, b+48)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	O = ay + i + 2
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = O
	aA = Fn21484(m, e, b+116, O)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	c = aA
j:
	if c == 0 {
		goto b
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l0)+728))
	if a4 == -1 {
		d = c
		goto e
	}
	z = l0 + 1056
	Fn22133(m, z)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if a8 == ae {
		goto z
	}
A:
	P = b + 80
	Q = c + 8
	a9 = *(*int64)(unsafe.Add(a, uint32(P)))
	ba = *(*int64)(unsafe.Add(a, uint32(Q)))
	C = a9 - ba
	if 9223372036854774 < C {
		goto B
	}
	if C < -9223372036854774 {
		goto C
	}
	aD = *(*int32)(unsafe.Add(a, uint32(P)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	aF = base.I32_div_s(aD-aE, int32(1000))
	D = base.I64_extend_i32_s(aF) + C*1000
l:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if D<<(uint(base.I64_extend_i32_u(base.B2i32(aG == 0)))%64) < bb {
		d = c
		goto e
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aH&8 == 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if R != 0 {
		goto D
	}
E:
	Fn21450(m, l0, 8919157, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
m:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+380))
	Fn21483(m, e, b+116, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	d = 0
e:
	A = 0
	if n == A {
		f = d
		j = A
		goto n
	}
	if d == 0 {
		f = d
		j = A
		goto n
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+35)))
	if aM&l1 != n {
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if aN&l1 == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U != 0 {
		goto G
	}
	V = 6
H:
	if U != 0 {
		goto I
	}
	W = 0
J:
	f = W
	j = V
n:
	if j != 0 {
		goto o
	}
	if f == 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aU + 1
	k = f
	l = 0
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if Z == 0 {
		goto p
	}
	if e != Z+128 {
		goto p
	}
	Fn21433(m, l0, 3)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
p:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aW&8 == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if aa != 0 {
		goto K
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[117]))
	if aZ <= 0 {
		goto c
	}
L:
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+20)))
	if uint32(l1) <= 7 {
		goto M
	}
	ab = 9137611
N:
	if k != 0 {
		goto O
	}
	ac = 9290818
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	Fn21458(m, l0, 8879785, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	m.G0 = b + 400
	return l
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if E != 0 {
		goto Q
	}
	F = 0
R:
	e = F
	goto q
Q:
	F = E + 164
	goto R
a:
	return 0
b:
	Y = 0
	k = Y
	l = Y
	goto f
r:
	q = 65
	goto s
t:
	h = I
	goto u
w:
	i = 254
	goto x
z:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aC == 0 {
		d = c
		goto e
	}
	goto A
B:
	D = 9223372036854775807
	goto l
C:
	D = int64(-9223372036854775807 - 1)
	goto l
D:
	aI = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if aI <= 0 {
		goto m
	}
	goto E
F:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aO&8 == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if S != 0 {
		goto S
	}
	aR = *(*int32)(unsafe.Add(a, _consts[117]))
	if aR <= 0 {
		goto d
	}
T:
	if uint32(l1) <= 7 {
		goto U
	}
	T = 9137611
V:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	Fn21458(m, l0, 8543485, b+32)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
d:
	k = 0
	l = 6
	goto f
S:
	aP = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if aP <= 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[117]))
	if 0 < aQ {
		goto T
	}
	goto d
U:
	aS = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[118])))
	T = aS
	goto V
G:
	V = 0
	goto H
I:
	W = d
	goto J
o:
	if j != 0 {
		goto W
	}
	X = f
X:
	k = X
	l = j
	goto f
W:
	X = 0
	goto X
K:
	aX = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if aX <= 0 {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, _consts[117]))
	if 0 < aY {
		goto L
	}
	goto c
M:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[118])))
	ab = a2
	goto N
O:
	ac = 9355702
	goto P
}
func Fn22454(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, ah, ai, c, aj, ak, al, v, am, an, ao, e, ap, aq, ar, as int32
	var at, au, av, aw, w, j, ax, x, ay, az, aA, aB, aC, aD, y, aE int32
	var aF, z, aG, A, B, aH, aI, aJ, k, C, aK, aL, aM, aN, aO, l int32
	var f, aP, D, d, E, F, G, H, I, J, K, L, aQ, aR, aS, aT int32
	var aU, aV, aW, n, g, o, p, q, h, r, N, O, P, i, aX, b int32
	var s, Q, R, S, aY, aZ, a0, T, a1, U, a2, a3, a4, V, a5, a6 int32
	var W, X, a7, Y, a8, a9, Z, ba, bb, bc, aa, bd, ab, ac, be, bf int32
	var ad, ae, bg, af, bh, bi, bj, bk, ag, bl, t, bm int32
	u = 0
	ah = m.G0
	m.G0 = ah - 32
	ai = m.G0
	if ai < u {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aj != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	v = m.T0[al].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	switch v - 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
		A = v
	}
i:
	t = A
d:
	bm = m.G0
	m.G0 = bm + 32
	return t
f:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 11 <= k {
		goto j
	}
	l = k
k:
	if e != 0 {
		goto l
	}
	f = 8
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+308)) = 4294967297
	if l <= 0 {
		goto n
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	D = 1
	d = aP + 12
	E = D
	F = l
	G = D
	H = u
o:
	I = d - 4
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 4294967292 <= uint32(J-5) {
		goto p
	}
q:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = 18
	aQ = *(*int32)(unsafe.Add(a, uint32(L)))
	m.T0[aQ].(func(*base.Module, int32))(m, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	aV = *(*int32)(unsafe.Add(a, uint32(I)))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	n = aU
	g = aS
	o = aW
	p = aT
	q = aV
r:
	if p < n {
		goto s
	}
	h = p
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = h
	if q < o {
		goto u
	}
	r = q
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = r
	N = H + 1
	if N < g {
		d = d + 84
		E = h
		F = g
		G = r
		H = N
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = f
	if 0 < g {
		goto w
	}
	O = h
x:
	if e != 0 {
		goto y
	}
	P = 3
z:
	ad = O
	ae = P
A:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	af = ad << (uint(ae) % 32)
	bh = base.I32_div_s(int32(int64(bg)+int64(af))-1, af)
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bj <= bi {
		goto B
	}
	ag = 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	*(*int32)(unsafe.Add(a, uint32(bl)+16)) = ag
	t = 1
	goto d
e:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = 15
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	m.T0[aI].(func(*base.Module, int32))(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto c
D:
	switch j - 8 {
	case 0, 4:
		goto c
	default:
		goto e
	}
b:
	A = 2
	goto i
h:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	aB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aB != 0 {
		goto E
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if aG <= z {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = z
	goto b
g:
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if an != 0 {
		goto F
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ax == 0 {
		goto G
	}
H:
	Fn22452(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		t = 1
		goto d
	}
a:
	return 0
F:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	e = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ap <= 65500 {
		goto I
	}
J:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(ar)+20)) = 281320357888041
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.T0[at].(func(*base.Module, int32))(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	w = aw
K:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if w == 0 {
		goto D
	}
	if 4294967281 <= uint32(j-17) {
		goto c
	}
	goto e
I:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aq < 65501 {
		w = e
		goto K
	}
	goto J
G:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = 35
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	m.T0[ay].(func(*base.Module, int32))(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto H
E:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	if aD == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = 59
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	m.T0[aE].(func(*base.Module, int32))(m, l0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
j:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = 26
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aK)+28)) = 10
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.T0[aM].(func(*base.Module, int32))(m, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = aO
	goto k
l:
	f = 1
	goto m
w:
	if e != 0 {
		goto L
	}
	i = 3
M:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	b = aX
	s = 64
	Q = 0
N:
	*(*int32)(unsafe.Add(a, uint32(b+36))) = f
	R = b + 28
	S = b + 8
	aY = *(*int32)(unsafe.Add(a, uint32(S)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	T = a0 << (uint(i) % 32)
	a1 = base.I32_div_s(int32(int64(aY*aZ)+int64(T))-1, T)
	*(*int32)(unsafe.Add(a, uint32(R))) = a1
	U = b + 12
	a2 = *(*int32)(unsafe.Add(a, uint32(U)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	V = a4 << (uint(i) % 32)
	a5 = base.I32_div_s(int32(int64(a2*a3)+int64(V))-1, V)
	*(*int32)(unsafe.Add(a, uint32(b+32))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	W = a6 + s
	X = 40
	*(*int32)(unsafe.Add(a, uint32(W-X))) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(R)))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(W))) = a7 - Y
	a8 = *(*int32)(unsafe.Add(a, uint32(S)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	ba = base.I32_div_s(a8*a9+Z-Y, Z)
	*(*int32)(unsafe.Add(a, uint32(b+X))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(U)))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	bd = base.I32_div_s(bb*bc+aa-1, aa)
	*(*int32)(unsafe.Add(a, uint32(b+76))) = 0
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ab
	*(*int32)(unsafe.Add(a, uint32(b+44))) = bd
	ac = Q + ab
	be = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ac < be {
		b = b + 84
		s = s + 4
		Q = ac
		goto N
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	ad = bf
	ae = i
	goto A
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = f
	O = 1
	goto x
p:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 4294967291 < uint32(K-5) {
		n = E
		g = F
		o = G
		p = K
		q = J
		goto r
	}
	goto q
s:
	h = n
	goto t
u:
	r = o
	goto v
y:
	P = 0
	goto z
L:
	i = 0
	goto M
B:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	ag = base.B2i32(bk != 0)
	goto C
}
func Fn22794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, D, b, E, e, F, G, H, I, f, J, K, L, N, O, g int32
	var P, Q, R, S, h, T, U, V, W, i, X, Y, Z, aa, ab, ac int32
	var j, ad, ae, af, ag, ah, ai, k, aj, ak, al, am, an, ao, l, ap int32
	var aq, ar, as, at, au, n, av, aw, ax, o, ay, az, aA, aB, aC, aD int32
	var p, aE, aF, aG, q, aH, aI, aJ, aK, r, aL, aM, aN, s, aO, aP int32
	var aQ, aR, t, aS, aT, aU, aV, u, aW, aX, aY, aZ, v, a0, a1, d int32
	var c, a2, w, a3, a4, x, a5, a6, a7, A, a8, a9, ba, B, bb, bc int32
	var bd, be, y, bf, bg, bh, bi, bj, C int32
	_, _ = G, aI
	z = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if E <= z {
		goto d
	}
	C = z
e:
	m.G0 = b + 16
	return C
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	switch l0 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	case 9:
		goto o
	case 10:
		goto p
	case 11:
		goto q
	case 12:
		goto r
	case 13:
		goto s
	case 14:
		goto t
	case 15:
		goto u
	case 16:
		goto v
	case 17:
		goto w
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
b:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = bj
	goto e
t:
	y = Fn25405(m, 240)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if y != 0 {
		goto x
	}
y:
	Fn22809(m, b+12, y, l2)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
s:
	v = Fn25405(m, 256)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if v != 0 {
		goto z
	}
A:
	Fn22809(m, b+12, v, l2)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
r:
	u = Fn25405(m, 232)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if u != 0 {
		goto B
	}
C:
	Fn22809(m, b+12, u, l2)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
q:
	t = Fn25405(m, 232)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if t != 0 {
		goto D
	}
E:
	Fn22809(m, b+12, t, l2)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
p:
	s = Fn25405(m, 232)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if s != 0 {
		goto F
	}
G:
	Fn22809(m, b+12, s, l2)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
o:
	r = Fn25405(m, 232)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if r != 0 {
		goto H
	}
I:
	Fn22809(m, b+12, r, l2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
n:
	q = Fn25405(m, 240)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if q != 0 {
		goto J
	}
K:
	Fn22809(m, b+12, q, l2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
m:
	p = Fn25405(m, 232)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if p != 0 {
		goto L
	}
M:
	Fn22809(m, b+12, p, l2)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
u:
	o = Fn25405(m, 232)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if o != 0 {
		goto N
	}
O:
	Fn22809(m, b+12, o, l2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
l:
	n = Fn25405(m, 232)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if n != 0 {
		goto P
	}
Q:
	Fn22809(m, b+12, n, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
w:
	l = Fn25405(m, 232)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if l != 0 {
		goto R
	}
S:
	Fn22809(m, b+12, l, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
k:
	k = Fn25405(m, 232)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if k != 0 {
		goto T
	}
U:
	Fn22809(m, b+12, k, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
v:
	j = Fn25405(m, 232)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if j != 0 {
		goto V
	}
W:
	Fn22809(m, b+12, j, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
j:
	i = Fn25405(m, 232)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if i != 0 {
		goto X
	}
Y:
	Fn22809(m, b+12, i, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
i:
	h = Fn25405(m, 256)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if h != 0 {
		goto Z
	}
aa:
	Fn22809(m, b+12, h, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
h:
	g = Fn25405(m, 256)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if g != 0 {
		goto ab
	}
ac:
	Fn22809(m, b+12, g, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
g:
	f = Fn25405(m, 256)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if f != 0 {
		goto ad
	}
ae:
	Fn22809(m, b+12, f, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
f:
	e = Fn25405(m, 256)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if e != 0 {
		goto af
	}
ag:
	Fn22809(m, b+12, e, l2)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto b
	}
a:
	return 0
af:
	G = Fn23249(m, e, l1, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto ag
ad:
	K = Fn23249(m, f, l1, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 23902160
	Fn23376(m, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto ae
ab:
	Q = Fn23249(m, g, l1, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 23882432
	goto ac
Z:
	U = Fn23249(m, h, l1, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 23938188
	goto aa
X:
	Y = Fn24703(m, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn22804(m, i, Y, l1, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = 23919956
	goto Y
V:
	ae = Fn24703(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn22804(m, j, ae, l1, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = 23899376
	goto W
T:
	ak = Fn24703(m, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn22804(m, k, ak, l1, l2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = 23899128
	goto U
R:
	aq = Fn24703(m, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn22804(m, l, aq, l1, l2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = 23901388
	goto S
P:
	Fn23324(m, n, l1, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto Q
N:
	az = Fn24703(m, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn22804(m, o, az, l1, l2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = 23899624
	goto O
L:
	Fn23286(m, p, l1, l2)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto M
J:
	aI = Fn22900(m, q, l1, l2)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto K
H:
	Fn23310(m, r, l1, l2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto I
F:
	aP = Fn22942(m, s, l1, l2)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = 23890028
	goto G
D:
	aT = Fn22942(m, t, l1, l2)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = 23894904
	goto E
B:
	aX = Fn22942(m, u, l1, l2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = 23895152
	goto C
z:
	a1 = m.G0
	d = a1 - 16
	m.G0 = d
	c = Fn23249(m, v, l1, l2)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 23901856
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	a3 = Fn25546(m, l1, 8424744, w, w, d+12)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	x = 0
	a5 = Fn25546(m, l1, 8745445, x, x, d+12)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a3 != x-a5 {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < a7 {
		goto c
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c)+141)))
	if 2 == int32(uint32(A)>>3)&15 {
		goto c
	}
	a8 = A&65415 | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+141)) = uint16(a8)
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	ba = a9 & 253
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(ba)
c:
	B = 4
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+143)))
	if B != bb {
		goto ah
	}
ai:
	m.G0 = d + 16
	goto A
ah:
	*(*uint8)(unsafe.Add(a, uint32(c)+143)) = uint8(B)
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	bd = bc & 253
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(bd)
	goto ai
x:
	bg = Fn22900(m, y, l1, l2)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = 23890452
	goto y
}
func Fn23645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, ag, b, ah, f, y, ai, aj, ak, al, z, d, am, an, ao, g int32
	var k, ap, aq, A, ar, as, at, au, av, l, B, e, c, h, C, aw int32
	var ax, ay, az, aA, D, aB, aC, n, o, aD, aE, E, aF, aG, p, F int32
	var G, aH, aI, H, I, aJ, aK, i, q, J, aL, aM, aN, aO, aP, r int32
	var K, aQ, L, aR, N, aS, aT, s, aU, t, O, P, Q, aV, aW, aX int32
	var aY, aZ, R, S, T, a0, U, V, W, a1, a2, a3, a4, a5, X, Y int32
	var a6, a7, j, a8, a9, u, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var Z, aa, ab, ac, v, bk, ad, bl, bm, w, ae, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv int32
	var af, bw int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aj, at, aJ, aN, aS, aX, a3, a6, bd, bg, bq, bs, bu
	x = 0
	ag = m.G0
	b = ag - 400
	m.G0 = b
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+644)))
	if ah&1 != 0 {
		goto h
	}
i:
	m.G0 = b + 400
	return
h:
	f = b + 336
	y = 13
	*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(y)
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 23903124
	Fn23649(m, b+80, l0, b+336, l3)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn23435(m, b+336)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(b)+84)))
	if 32 <= uint32(al) {
		goto j
	}
k:
	bu = Fn26647(m, b+80)
	a = m.M
	bv = m.ExcPending
	if bv == 0 {
		goto i
	}
a:
	return
j:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = af
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+352)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = b + 356
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = af
	d = Fn23601(m, l1, b+336, l3)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	switch an - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
		s = x
	}
d:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = *(*int32)(unsafe.Add(a, uint32(aU+s<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(t)+8))
	P = O >> 31
	if O^P-P == 1 {
		goto e
	}
	Q = Fn25528(m, b+200, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn23650(m, b+16, Q, 8595764, l3)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = Fn25523(m, Q)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	R = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if R < 0 {
		goto n
	}
	S = R >> 5
o:
	if S != 1 {
		goto b
	}
	T = Fn26647(m, b+16)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(t)+8))
	V = U >> 31
	if U^V-V == 1 {
		goto e
	}
	W = Fn25528(m, b+164, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn23650(m, T, W, 8417330, l3)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = Fn25523(m, W)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	X = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if X < 0 {
		goto p
	}
	Y = X >> 5
q:
	if Y != 1 {
		goto b
	}
	a6 = Fn26647(m, T)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
e:
	j = b + 144
	a8 = *(*int32)(unsafe.Add(a, _consts[119]))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(a8+a9<<2)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	if u == 0 {
		goto r
	}
	ba = Fn27955(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ba
s:
	bw = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	Fn23614(m, b+152, b+8, l3)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn23649(m, b+16, l0, b+152, l3)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = Fn23435(m, b+152)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
b:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+388))
	Fn24872(m, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if 0 < Z {
		goto t
	}
u:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+352)))
	if bn != 0 {
		goto v
	}
f:
	bq = Fn26655(m, l2+640, b+16)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = Fn26647(m, b+16)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto k
g:
	bg = Fn26647(m, b+272)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	bf = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(bf)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24307284
	goto b
l:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = g - 1
	ap = *(*int32)(unsafe.Add(a, uint32(ao+k<<2)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if aq < 0 {
		goto w
	}
	i = x
	q = k
x:
	if q <= i {
		s = i
		goto d
	}
	J = Fn25528(m, b+272, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn23650(m, b+16, J, 8546429, l3)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = Fn25523(m, J)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if r < 0 {
		goto y
	}
	K = r >> 5
z:
	if K != 1 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if r&2 != 0 {
		goto A
	}
	L = aQ
B:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if aR == 48 {
		goto C
	}
	N = q
D:
	aS = Fn26647(m, b+16)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	s = N
	goto d
w:
	A = Fn25528(m, b+236, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn23650(m, b+272, A, 8602683, l3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = Fn25523(m, A)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+280))
	l = int32(*(*int16)(unsafe.Add(a, uint32(b)+276)))
	if l < 0 {
		goto E
	}
	B = l >> 5
F:
	if B != 1 {
		goto G
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if l&2 != 0 {
		goto H
	}
	D = aA
I:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if aB != 49 {
		goto J
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = aG
	F = -1
K:
	G = F + 1
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if 0 <= aI {
		p = p + 4
		F = G
		goto K
	}
	H = G
	I = k
L:
	aJ = Fn26647(m, b+272)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	i = H
	q = I
	goto x
E:
	B = av
	goto F
G:
	e = b + 16
	c = b + 272
	*(*int32)(unsafe.Add(a, uint32(e))) = 24307284
	h = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(h)
	if h&2 != 0 {
		goto M
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ax
	if h < 0 {
		goto N
	}
O:
	az = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(az)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
c:
	goto g
M:
	if e == c {
		goto c
	}
	C = h >> 5 << 1
	if C == 0 {
		goto c
	}
	base.MemoryCopy(m, b+22, b+278, C)
	goto c
N:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ay
	goto O
P:
	H = 0
	I = n - 1
	goto L
H:
	D = b + 278
	goto I
J:
	if 0 < g {
		goto Q
	}
R:
	aF = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(aF)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24307284
	goto g
Q:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = g
	o = aC + g<<2 - 4
S:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if 0 <= aE {
		goto P
	}
	E = n - 1
	if 0 < E {
		n = E
		o = o - 4
		goto S
	}
	goto R
y:
	K = aP
	goto z
A:
	L = b + 22
	goto B
C:
	N = i
	goto D
n:
	S = aZ
	goto o
p:
	Y = a5
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	goto s
t:
	aa = 0
	ab = aa
	ac = Z
	v = aa
T:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+344))
	ad = *(*int32)(unsafe.Add(a, uint32(bk+v)))
	if ad != 0 {
		goto U
	}
	w = ac
V:
	ae = ab + 1
	if ae < w {
		ab = ae
		ac = w
		v = v + 4
		goto T
	}
	goto u
U:
	Fn24872(m, ad)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+340))
	w = bm
	goto V
v:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+344))
	Fn25407(m, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn23961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, i, b, Y, j, t, Z, aa, ab, u, v, w, ac, c, ad, x int32
	var y, e, l, z, A, ae, n, o, af, B, ag, ah, C, D, ai, E int32
	var F, aj, ak, al, G, H, am, an, ao, ap, f, I, g, J, K, aq int32
	var p, L, N, ar, as, O, d, P, at, q, Q, R, S, au, av, aw int32
	var ax, ay, az, T, r, aA, s, aB, U, V, aC, aD, aE, W, X, aF int32
	var aG, aH, aI int32
	var h, aJ, aK int64
	k = 0
	i = m.G0
	b = i + -64
	m.G0 = b
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(Y) <= 31 {
		goto g
	}
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(Z)
	if l3&512 != 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	u = ab
i:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23916540
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23916516
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i + -32
	w = i + -52
	ac = m.G0
	c = ac - 48
	m.G0 = c
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if x < v {
		goto j
	}
	y = x >> 5
k:
	if y == 0 {
		goto a
	}
	e = 0
	l = k
	z = k
	A = k
l:
	if e < 0 {
		goto a
	}
	if e != 0 {
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if E < 0 {
		goto n
	}
	F = E >> 5
o:
	if F <= 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aK
	Fn23494(m, c+32, c, l1, l5)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < aj {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+40))
	al = *(*int32)(unsafe.Add(a, uint32(c)+32))
	G = *(*int32)(unsafe.Add(a, uint32(c)+44))
	H = *(*int32)(unsafe.Add(a, uint32(c)+36))
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	m.T0[an].(func(*base.Module, int32, int32, int32, int32))(m, w, G, H, l5)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ap <= 0 {
		e = al
		l = ak
		z = H
		A = G
		goto l
	}
a:
	m.G0 = c + 48
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23916276
	g = i + -44
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(aq)
	p = i + -32
	if p == J {
		goto p
	}
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(g))) = p
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = I
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23917284
	as = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	d = l0 + 32
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 42
	at = *(*int32)(unsafe.Add(a, uint32(l5)))
	if P < at {
		goto d
	}
	if O < 0 {
		goto s
	}
	q = O >> 5
t:
	if q < 4 {
		goto d
	}
	Q = 1
	R = q + Q
	S = Fn25405(m, R<<(uint(Q)%32))
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	if S == 0 {
		goto d
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if av != 0 {
		goto u
	}
v:
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(d))) = S
d:
	az = *(*int32)(unsafe.Add(a, uint32(l5)))
	if az <= 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23916540
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23916516
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if aG != 0 {
		goto y
	}
e:
	m.G0 = b - -64
	return
g:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23916276
	t = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+42)) = uint16(t)
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23917284
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l0 + 42
	goto e
h:
	u = 0
	goto i
j:
	y = ad
	goto k
m:
	switch l {
	case 0:
	default:
		goto b
	case 2:
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if C < 0 {
		goto A
	}
	D = C >> 5
B:
	if e < D {
		goto b
	}
	goto a
z:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if n < 0 {
		goto C
	}
	o = n >> 5
D:
	if uint32(o) <= uint32(e) {
		goto b
	}
	if e != o-1 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if n&2 != 0 {
		goto E
	}
	B = af
F:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1+B))))
	if ag != 39 {
		goto b
	}
	goto a
C:
	o = ae
	goto D
E:
	B = l1 + 6
	goto F
A:
	D = ah
	goto B
n:
	F = ai
	goto o
c:
	return
p:
	L = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	N = K << 2
	if N == 0 {
		goto q
	}
	base.MemoryCopy(m, L, p, N)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = I
	goto r
s:
	q = as
	goto t
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn25407(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	goto v
w:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	r = base.I32_extend16_s(T)
	if T&17 != 0 {
		s = 0
		goto f
	}
	if r&2 != 0 {
		s = f + 6
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	s = aA
f:
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if r < 0 {
		goto G
	}
	U = r >> 5
H:
	V = U << 1
	if V != 0 {
		goto I
	}
J:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if W < 0 {
		goto K
	}
	X = W >> 5
L:
	aF = 0
	*(*uint16)(unsafe.Add(a, uint32(aD+X<<1))) = uint16(aF)
	goto x
G:
	U = aB
	goto H
I:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, aC, s, V)
	goto J
K:
	X = aE
	goto L
y:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn25407(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	goto e
	goto e
}
func Fn24208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cf, b, cg, c, ch, ci, aM, cj, ck, cl, aN, cm, aO, s, t, N int32
	var aP, u, cn, co, O, cp, v, aQ, aR, P, aS, aT, aU, aV, aW, aX int32
	var h, cq, aY, w, n, Q, aZ, x, cr, cs, R, ct, y, a0, a1, S int32
	var a2, a3, a4, a5, a6, a7, z, a8, cu, a9, A, o, T, cv, ba, U int32
	var cw, bb, B, bc, bd, V, be, cx, W, bf, bg, bh, X, bi, C, cy int32
	var bj, bk, D, p, bl, Y, Z, cz, k, cA, bm, aa, E, bn, bo, ab int32
	var bp, bq, br, ac, bs, ad, ae, cB, cC, e, cD, af, cE, F, bt, bu int32
	var cF, bv, bw, bx, ag, ah, cG, ai, i, cH, aj, by, ak, bz, cI, al int32
	var G, am, bA, bB, bC, q, cJ, bD, an, cK, bE, bF, bG, bH, cL, ao int32
	var H, bI, cM, cN, cO, cP, cQ, cR, f, cS, ap, cT, I, bJ, bK, cU int32
	var bL, bM, bN, aq, ar, cV, as, j, cW, at, bO, au, bP, cX, av, J int32
	var aw, bQ, bR, bS, r, cY, bT, ax, cZ, bU, bV, bW, bX, c0, ay, K int32
	var bY, c1, c2, c3, c4, c5, c6, bZ, c7, az, aA, c8, l, c9, b0, aB int32
	var L, b1, b2, aC, b3, b4, b5, aD, b6, aE, aF, da, db, aG, dc, g int32
	var dd, b7, de, d, df, aH, dg, dh, di, dj, dk, dl, dm, dn, aI, aJ int32
	var do, dp, b8, dq, b9, dr, ds, aK, ca, cb, dt, aL, cc, du, dv, dw int32
	var dx, dy, dz, dA int32
	var dB, cd, ce float64
	_, _, _, _, _, _, _, _, _, _, _ = ch, cB, cM, cP, c1, c4, da, dm, do, dx, dz
	cf = m.G0
	b = cf - 160
	m.G0 = b
	cg = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cg {
		goto b
	}
	c = l0 + 16
	ch = Fn26653(m, c, l2)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aM = Fn24212(m, l0, l1, l3, l4)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aM
	if aM != 0 {
		goto m
	}
	aN = 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aN
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aO = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if aO < 0 {
		goto o
	}
	s = aO >> 5
p:
	t = s & (s >> 31)
	N = s - t
	aP = -1
	u = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if u&1 != 0 {
		h = aP
		goto e
	}
	cn = int32(*(*uint16)(unsafe.Add(a, _consts[120])))
	if cn == 0 {
		h = aP
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u&2 != 0 {
		goto q
	}
	O = co
r:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u < 0 {
		goto s
	}
	v = u >> 5
t:
	if t < v {
		goto u
	}
	aQ = v
v:
	aR = 0
	if aR <= t {
		goto w
	}
	P = aR
x:
	aS = v - P
	if N < aS {
		goto y
	}
	aT = aS
z:
	aU = 0
	if aU <= N {
		goto A
	}
	aV = aU
B:
	aW = Fn26890(m, O+P<<1, aV, 23927194, -1)
	a = m.M
	if aW != 0 {
		goto C
	}
	aX = -1
D:
	h = aX
e:
	if h < 0 {
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aY = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if aY < 0 {
		goto E
	}
	w = aY >> 5
F:
	if h < w {
		goto G
	}
	n = w
H:
	Q = w - n
	aZ = -1
	x = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if x&1 != 0 {
		z = aZ
		goto f
	}
	cr = int32(*(*uint16)(unsafe.Add(a, _consts[121])))
	if cr == 0 {
		z = aZ
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if x&2 != 0 {
		goto I
	}
	R = cs
J:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x < 0 {
		goto K
	}
	y = x >> 5
L:
	if n < y {
		goto M
	}
	a0 = y
N:
	a1 = 0
	if a1 <= n {
		goto O
	}
	S = a1
P:
	a2 = y - S
	if Q < a2 {
		goto Q
	}
	a3 = a2
R:
	a4 = 0
	if a4 <= Q {
		goto S
	}
	a5 = a4
T:
	a6 = Fn26890(m, R+S<<1, a5, 23927200, -1)
	a = m.M
	if a6 != 0 {
		goto U
	}
	a7 = -1
V:
	z = a7
f:
	if z < 0 {
		goto b
	}
	a8 = 44
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a9 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if a9 < 0 {
		goto W
	}
	A = a9 >> 5
X:
	if h < A {
		goto Y
	}
	o = A
Z:
	T = A - o
	cv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if ba&2 != 0 {
		goto aa
	}
	U = cv
ab:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bb = base.I32_extend16_s(ba)
	if bb < 0 {
		goto ac
	}
	B = bb >> 5
ad:
	if o < B {
		goto ae
	}
	bc = B
af:
	bd = 0
	if bd <= o {
		goto ag
	}
	V = bd
ah:
	be = 0
	cx = m.G0
	W = cx - 16
	m.G0 = W
	*(*uint16)(unsafe.Add(a, uint32(W)+14)) = uint16(a8)
	bf = B - V
	if T < bf {
		goto ai
	}
	bg = bf
aj:
	bh = 0
	if bh <= T {
		goto ak
	}
	X = bh
al:
	if X <= 0 {
		D = be
		goto g
	}
	bi = X << 1
	C = U + V<<1
am:
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if a8 == cy {
		goto an
	}
	bj = 2
	bk = bi - bj
	if bk != 0 {
		bi = bk
		C = C + bj
		goto am
	}
	D = be
g:
	m.G0 = W + 16
	if D != 0 {
		goto ao
	}
	p = -1
ap:
	if p < 0 {
		goto aq
	}
	bl = 2
	Y = h + bl
	Z = p - h - bl
	cz = m.G0
	k = cz - 16
	m.G0 = k
	cA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	aa = base.I32_extend16_s(bm)
	if aa < 0 {
		goto ar
	}
	E = aa >> 5
as:
	if Y < E {
		goto at
	}
	bn = E
au:
	bo = 0
	if bo <= Y {
		goto av
	}
	ab = bo
aw:
	if bm&17 == 0 {
		goto ax
	}
ay:
	ad = -2
	ae = l0 + 22
h:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ae + ab<<1
	cB = Fn26636(m, b+96, 0, k+12, ad)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cC
	m.G0 = k + 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 23927206
	e = b + 32
	cD = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(cD)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24307284
	af = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if af == 0 {
		goto az
	}
	F = Fn26892(m, af)
	a = m.M
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if F <= 1023 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	bu = bt | -32
aB:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = af
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bu)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F + 1
aC:
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+100)))
	bv = 1
	bw = cF & bv
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if bx&bv != 0 {
		goto aD
	}
	if bw != 0 {
		goto aE
	}
	ag = b + 96
	ah = 0
	cG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = base.I32_extend16_s(bx)
	if ai < ah {
		goto aF
	}
	i = ai >> 5
aG:
	cH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ai&2 != 0 {
		goto aH
	}
	aj = cH
aI:
	by = 0
	if by < i {
		goto aJ
	}
	ak = by
aK:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+4)))
	if bz&1 != 0 {
		goto aL
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	al = base.I32_extend16_s(bz)
	if al < 0 {
		goto aM
	}
	G = al >> 5
aN:
	if ah < G {
		goto aO
	}
	am = G
aP:
	bA = G - am
	if i < bA {
		goto aQ
	}
	bB = bA
aR:
	bC = 0
	if bC <= i {
		goto aS
	}
	q = bC
aT:
	if aj == 0 {
		goto aU
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	bD = i & (i >> 31) << 1
	an = aj + bD
	if ak < 0 {
		goto aV
	}
	bE = ak
aW:
	if bE != q {
		goto aX
	}
	bF = 1
	if q == 0 {
		ao = bF
		goto i
	}
	if al&2 != 0 {
		goto aY
	}
	bG = cJ
aZ:
	bH = am<<1 + bG
	if bH == an {
		ao = bF
		goto i
	}
	cL = Fn26903(m, bH, an, q)
	a = m.M
	ao = base.B2i32(cL == 0)
i:
	H = ao
c:
	bI = base.B2i32(H == 0)
a0:
	cM = Fn26647(m, e)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cO
	if bI != 0 {
		goto j
	}
	bZ = 0
a1:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	az = p + 1
	aA = z + (p ^ -1)
	c8 = m.G0
	l = c8 - 16
	m.G0 = l
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	aB = base.I32_extend16_s(b0)
	if aB < 0 {
		goto a2
	}
	L = aB >> 5
a3:
	if az < L {
		goto a4
	}
	b1 = L
a5:
	b2 = 0
	if b2 <= az {
		goto a6
	}
	aC = b2
a7:
	if b0&17 == 0 {
		goto a8
	}
a9:
	aE = -2
	aF = l0 + 22
k:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aF + aC<<1
	da = Fn26636(m, b+32, 0, l+12, aE)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = db
	m.G0 = l + 16
	aG = Fn25405(m, 232)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if aG != 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
bb:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aG
	dx = Fn26647(m, b+32)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
bc:
	dz = Fn26647(m, b+96)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
b:
	m.G0 = b + 160
	return
a:
	return
m:
	ck = Fn24212(m, l0, l1, l3, l4)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aN = ck
	goto n
o:
	s = cm
	goto p
q:
	O = l0 + 22
	goto r
s:
	v = cp
	goto t
u:
	aQ = t
	goto v
w:
	P = aQ
	goto x
y:
	aT = N
	goto z
A:
	aV = aT
	goto B
C:
	aX = (aW - O) >> 1
	goto D
E:
	w = cq
	goto F
G:
	n = h
	goto H
I:
	R = l0 + 22
	goto J
K:
	y = ct
	goto L
M:
	a0 = n
	goto N
O:
	S = a0
	goto P
Q:
	a3 = Q
	goto R
S:
	a5 = a3
	goto T
U:
	a7 = (a6 - R) >> 1
	goto V
W:
	A = cu
	goto X
Y:
	o = h
	goto Z
aa:
	U = l0 + 22
	goto ab
ac:
	B = cw
	goto ad
ae:
	bc = o
	goto af
ag:
	V = bc
	goto ah
ai:
	bg = T
	goto aj
ak:
	X = bg
	goto al
an:
	D = C
	goto g
ao:
	p = (D - U) >> 1
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9
	goto b
ar:
	E = cA
	goto as
at:
	bn = Y
	goto au
av:
	ab = bn
	goto aw
ax:
	bp = E - ab
	if Z < bp {
		goto bd
	}
	bq = bp
be:
	br = 0
	if br <= Z {
		goto bf
	}
	ac = br
bg:
	if aa&2 != 0 {
		goto bh
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bs != 0 {
		ad = ac
		ae = bs
		goto h
	}
	goto ay
bd:
	bq = Z
	goto be
bf:
	ac = bq
	goto bg
bh:
	ad = ac
	ae = l0 + 22
	goto h
az:
	cE = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(cE)
	goto aC
aA:
	bu = bt&31 | F<<5
	goto aB
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23927224
	f = b + 32
	cS = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(cS)
	*(*int32)(unsafe.Add(a, uint32(f))) = 24307284
	ap = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if ap == 0 {
		goto bi
	}
	I = Fn26892(m, ap)
	a = m.M
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if I <= 1023 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	bK = bJ | -32
bk:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ap
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bK)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = I + 1
bl:
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+100)))
	bL = 1
	bM = cU & bL
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if bN&bL != 0 {
		goto bm
	}
	if bM != 0 {
		goto bn
	}
	aq = b + 96
	ar = 0
	cV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	as = base.I32_extend16_s(bN)
	if as < ar {
		goto bo
	}
	j = as >> 5
bp:
	cW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if as&2 != 0 {
		goto bq
	}
	at = cW
br:
	bO = 0
	if bO < j {
		goto bs
	}
	au = bO
bt:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+4)))
	if bP&1 != 0 {
		goto bu
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	av = base.I32_extend16_s(bP)
	if av < 0 {
		goto bv
	}
	J = av >> 5
bw:
	if ar < J {
		goto bx
	}
	aw = J
by:
	bQ = J - aw
	if j < bQ {
		goto bz
	}
	bR = bQ
bA:
	bS = 0
	if bS <= j {
		goto bB
	}
	r = bS
bC:
	if at == 0 {
		goto bD
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	bT = j & (j >> 31) << 1
	ax = at + bT
	if au < 0 {
		goto bE
	}
	bU = au
bF:
	if bU != r {
		goto bG
	}
	bV = 1
	if r == 0 {
		ay = bV
		goto l
	}
	if av&2 != 0 {
		goto bH
	}
	bW = cY
bI:
	bX = aw<<1 + bW
	if bX == ax {
		ay = bV
		goto l
	}
	c0 = Fn26903(m, bX, ax, r)
	a = m.M
	ay = base.B2i32(c0 == 0)
l:
	K = ay
d:
	bY = base.B2i32(K == 0)
bJ:
	c1 = Fn26647(m, f)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c3
	if bY == 0 {
		bZ = 1
		goto a1
	}
bK:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto bc
aE:
	cP = Fn26647(m, e)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cR
	goto j
aD:
	bI = base.B2i32(bw == 0)
	goto a0
aF:
	i = cG
	goto aG
aH:
	aj = b + 38
	goto aI
aJ:
	ak = i
	goto aK
aL:
	H = 0
	goto c
aM:
	G = cI
	goto aN
aO:
	am = ah
	goto aP
aQ:
	bB = i
	goto aR
aS:
	q = bB
	goto aT
aU:
	H = base.B2i32(q == 0)
	goto c
aV:
	cK = Fn26892(m, an+bD)
	a = m.M
	bE = cK
	goto aW
aX:
	H = 0
	goto c
aY:
	bG = b + 102
	goto aZ
bi:
	cT = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(cT)
	goto bl
bj:
	bK = bJ&31 | I<<5
	goto bk
bn:
	c4 = Fn26647(m, f)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c6
	goto bK
bm:
	bY = base.B2i32(bM == 0)
	goto bJ
bo:
	j = cV
	goto bp
bq:
	at = b + 38
	goto br
bs:
	au = j
	goto bt
bu:
	K = 0
	goto d
bv:
	J = cX
	goto bw
bx:
	aw = ar
	goto by
bz:
	bR = j
	goto bA
bB:
	r = bR
	goto bC
bD:
	K = base.B2i32(r == 0)
	goto d
bE:
	cZ = Fn26892(m, ax+bT)
	a = m.M
	bU = cZ
	goto bF
bG:
	K = 0
	goto d
bH:
	bW = b + 102
	goto bI
a2:
	L = c9
	goto a3
a4:
	b1 = az
	goto a5
a6:
	aC = b1
	goto a7
a8:
	b3 = L - aC
	if aA < b3 {
		goto bL
	}
	b4 = b3
bM:
	b5 = 0
	if b5 <= aA {
		goto bN
	}
	aD = b5
bO:
	if aB&2 != 0 {
		goto bP
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if b6 != 0 {
		aE = aD
		aF = b6
		goto k
	}
	goto a9
bL:
	b4 = aA
	goto bM
bN:
	aD = b4
	goto bO
bP:
	aE = aD
	aF = l0 + 22
	goto k
ba:
	g = Fn23197(m, aG)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 23927372
	b7 = Fn25528(m, g+76, c7+128)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	d = Fn25598(m, g+112, l4)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(g)+228)) = aH
	*(*int32)(unsafe.Add(a, uint32(g)+224)) = 23927428
	*(*int64)(unsafe.Add(a, uint32(g)+216)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+212)) = aH
	dg = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dg <= aH {
		goto bQ
	}
bR:
	dl = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dl <= 0 {
		goto bS
	}
bT:
	aJ = 0
	do = Fn25608(m, d, 3, aJ, aJ, aJ, l4)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if b8 != 0 {
		goto bU
	}
bV:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if b9 != 0 {
		goto bW
	}
bX:
	ds = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ds {
		goto bY
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)+76))
	aL = dt + 0
	cc = *(*int32)(unsafe.Add(a, uint32(aL)))
	if cc&-2 == 12 {
		goto bZ
	}
	cd = float64(0)
b0:
	ce = cd
b1:
	*(*float64)(unsafe.Add(a, uint32(g)+216)) = ce
b2:
	goto bb
bQ:
	dh = Fn24252(m, b7, bZ, l4)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+228)) = dh
	dj = Fn23918(m, b7, l4)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+212)) = dj
	goto bR
bS:
	dm = Fn26653(m, d+8, b+32)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+95)) = aI
	goto bT
bU:
	dq = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = dq
	goto bV
bW:
	dr = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = dr
	goto bX
bY:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = aK
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = aK
	*(*int32)(unsafe.Add(a, uint32(d)+95)) = aK
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if ca&1 != 0 {
		goto b3
	}
	cb = ca & 30
b4:
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(cb)
	*(*float64)(unsafe.Add(a, uint32(g)+216)) = float64(0)
	goto b2
b3:
	cb = 2
	goto b4
bZ:
	if cc != 12 {
		dv = *(*int32)(unsafe.Add(a, uint32(d)+88))
		dw = int32(*(*int16)(unsafe.Add(a, uint32(aL)+10)))
		dB = *(*float64)(unsafe.Add(a, uint32(dv+dw<<3)))
		cd = dB
		goto b0
	}
	du = int32(*(*int16)(unsafe.Add(a, uint32(aL)+10)))
	ce = base.F64_convert_i32_s(du)
	goto b1
}
func Fn25118(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ag, bc, b, bd, h, c, be, bf, ah, ai, q, bg, aj, ak, i, z int32
	var al, A, bh, bi, bj, e, j, bk, am, an, B, bl, C, D, bm, E int32
	var ao, d, ap, aq, ar, g, F, bn, bo, bp, as, at, bq, au, av, k int32
	var br, G, f, aw, ax, H, bs, bt, bu, I, ay, J, bv, bw, bx, l int32
	var az, by, r, bz, bA, bB, bC, aA, aB, bD, aC, aD, bE, bF, bG, bH int32
	var bI, aE, aF, bJ, bK, aG, K, n, L, bL, bM, bN, N, bO, aH, bP int32
	var O, aI, P, aJ, aK, Q, R, S, s, bQ, t, T, aL, bR, U, bS int32
	var bT, bU, bV, aM, aN, bW, bX, bY, bZ, b0, V, W, b1, aO, X, aP int32
	var o, u, b2, aQ, aR, b3, aS, v, Y, aT, aU, aV, aW, Z, aX, aY int32
	var b4, w, aZ, b5, b6, b7, a0, b8, b9, ca, cb, cc, aa, ab, cd, a1 int32
	var ac, a2, p, x, ce, a3, a4, cf, a5, y, ad, a6, a7, a8, a9, ae int32
	var ba, cg, ch, ci, af, bb, cj, ck int32
	_, _, _, _ = bZ, cb, ch, cj
	ag = 0
	bc = m.G0
	b = bc - 96
	m.G0 = b
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	c = Fn26998(m, b+8, h<<1, l2)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bf {
		goto b
	}
	ah = 1
	if h <= ah {
		goto m
	}
	ai = h
n:
	q = Fn25405(m, ai<<1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if q != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
b:
	cj = Fn27000(m, c)
	a = m.M
	ck = m.ExcPending
	if ck == 0 {
		m.G0 = b + 96
		return
	}
a:
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
m:
	ai = ah
	goto n
o:
	aj = 0
	ak = base.B2i32(h <= aj)
	if ak == aj {
		goto q
	}
r:
	av = l0 + 12
	k = ag
s:
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(av+k<<2))) = br
	if ak == 0 {
		goto t
	}
u:
	aD = k + 1
	if aD != 256 {
		k = aD
		goto s
	}
	Fn25407(m, q)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+1036)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bG {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn25407(m, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aE == 0 {
		goto v
	}
	aF = Fn25405(m, aE<<2)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aF
	if aF == 0 {
		goto p
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < bK {
		goto w
	}
x:
	O = 0
y:
	aI = av + O<<2
	P = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = aI + 4
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if P < aK-1 {
		goto z
	}
A:
	bb = O + 1
	if bb != 256 {
		O = bb
		goto y
	}
	goto b
q:
	i = ag
	z = q
B:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = 0
	if i < A {
		e = A
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if bh <= i {
		e = A
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(al)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+i<<2)))
	e = bj
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)+92))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+28))
	am = int32(*(*int16)(unsafe.Add(a, uint32(e)+24)))
	if am < 0 {
		goto C
	}
	an = am >> 5
D:
	if j != an {
		goto E
	}
	at = 65535
F:
	bq = base.I32_extend16_s(at)
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(bq)
	au = i + 1
	if h != au {
		i = au
		z = z + 2
		goto B
	}
	goto r
C:
	an = bk
	goto D
E:
	B = e + 20
	bl = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = int32(*(*int16)(unsafe.Add(a, uint32(B)+4)))
	if C < 0 {
		goto G
	}
	D = C >> 5
H:
	if uint32(D) <= uint32(j) {
		g = 65535
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if C&2 != 0 {
		goto I
	}
	E = bm
J:
	ao = E + j<<1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	if d&63488 != 55296 {
		g = d
		goto c
	}
	if d&1024 == 0 {
		goto K
	}
	if j <= 0 {
		g = d
		goto c
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(ao-2))))
	if ar&64512 != 55296 {
		g = d
		goto c
	}
	g = d + ar<<10 - 56613888
c:
	F = g
L:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+104))
	bo = Fn25123(m, bn, F)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		goto M
	}
	as = F & 255
N:
	at = as
	goto F
G:
	D = bl
	goto H
I:
	E = e + 26
	goto J
K:
	ap = j + 1
	if ap == D {
		g = d
		goto c
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(E+ap<<1))))
	if aq&64512 != 56320 {
		g = d
		goto c
	}
	F = d<<10 + aq - 56613888
	goto L
M:
	as = -1
	goto N
t:
	G = q
	f = 0
O:
	aw = int32(*(*int16)(unsafe.Add(a, uint32(G))))
	if 0 <= aw {
		goto P
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = 0
	if f < J {
		l = J
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if bv <= f {
		l = J
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+f<<2)))
	l = bx
g:
	az = *(*int32)(unsafe.Add(a, uint32(l)+8))
	by = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if az != 0 {
		goto Q
	}
	r = by
R:
	if r != 0 {
		goto S
	}
	aA = 1
T:
	if aA == 0 {
		goto h
	}
	aB = l
U:
	Fn27004(m, c, aB, l2)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
h:
	aC = f + 1
	if h != aC {
		G = G + 2
		f = aC
		goto O
	}
	goto u
P:
	if aw != k {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = 0
	if f < H {
		I = H
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if bs <= f {
		I = H
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+f<<2)))
	I = bu
i:
	aB = I
	goto U
Q:
	r = az
	goto R
S:
	bz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	bB = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, r+4, k&255)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aA = bB
	goto T
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto b
w:
	aG = 0
	K = aG
	n = aG
V:
	L = 0
	if n < L {
		N = L
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bL <= n {
		N = L
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+n<<2)))
	N = bN
j:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(bO+K))) = N
	aH = n + 1
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aH < bP {
		K = K + 4
		n = aH
		goto V
	}
	goto x
z:
	Q = aK
	R = P
	S = P<<2 + 4
W:
	s = R + 1
	if Q <= s {
		af = Q
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(bQ+R<<2)))
	T = S
	aL = s
X:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = *(*int32)(unsafe.Add(a, uint32(bR+T)))
	bS = *(*int32)(unsafe.Add(a, uint32(t)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	bU = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, t, U)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65557
	*(*int64)(unsafe.Add(a, uint32(l1))) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 24307284
	bW = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(bW)
	bX = *(*int32)(unsafe.Add(a, uint32(t)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	bZ = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, t, b+32, 0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	V = b + 32
	W = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aO = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if aO < W {
		goto Z
	}
	X = aO >> 5
aa:
	aP = 15
	if X < aP {
		goto ab
	}
	o = aP
ac:
	u = l1 + 8
	b2 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(V)+4)))
	if aQ&2 != 0 {
		goto ad
	}
	aR = b2
ae:
	b3 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	aS = base.I32_extend16_s(aQ)
	if aS < 0 {
		goto af
	}
	v = aS >> 5
ag:
	if W < v {
		goto ah
	}
	Y = v
ai:
	aT = aR + Y<<1
	if u == aT {
		goto d
	}
	aU = v - Y
	if o < aU {
		goto aj
	}
	aV = aU
ak:
	aW = 0
	if aW <= o {
		goto al
	}
	Z = aW
am:
	if Z <= 0 {
		goto d
	}
	aX = Z << 1
	if aX == 0 {
		goto d
	}
	base.MemoryCopy(m, u, aT, aX)
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	aY = 1
	b4 = 0
	*(*uint16)(unsafe.Add(a, uint32(u+o<<(uint(aY)%32)))) = uint16(b4)
	w = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if w&aY != 0 {
		goto an
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if w < 0 {
		goto ao
	}
	a0 = w >> 5
ap:
	if a0 == 0 {
		goto l
	}
	b8 = w & 30
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(b8)
l:
	b9 = *(*int32)(unsafe.Add(a, uint32(U)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+16))
	cb = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, U, b+32, 0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aa = b + 32
	ab = 0
	cd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a1 = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if a1 < ab {
		goto aq
	}
	ac = a1 >> 5
ar:
	a2 = 15
	if ac < a2 {
		goto as
	}
	p = a2
at:
	x = l1 + 40
	ce = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+4)))
	if a3&2 != 0 {
		goto au
	}
	a4 = ce
av:
	cf = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	a5 = base.I32_extend16_s(a3)
	if a5 < 0 {
		goto aw
	}
	y = a5 >> 5
ax:
	if ab < y {
		goto ay
	}
	ad = y
az:
	a6 = a4 + ad<<1
	if x == a6 {
		goto e
	}
	a7 = y - ad
	if p < a7 {
		goto aA
	}
	a8 = a7
aB:
	a9 = 0
	if a9 <= p {
		goto aC
	}
	ae = a9
aD:
	if ae <= 0 {
		goto e
	}
	ba = ae << 1
	if ba == 0 {
		goto e
	}
	base.MemoryCopy(m, x, a6, ba)
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	cg = 0
	*(*uint16)(unsafe.Add(a, uint32(x+p<<1))) = uint16(cg)
	ch = Fn26647(m, b+32)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto b
k:
	if s < af-1 {
		Q = af
		R = s
		S = S + 4
		goto W
	}
	goto A
Y:
	aM = aL + 1
	aN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aM < aN {
		T = T + 4
		aL = aM
		goto X
	}
	af = aN
	goto k
Z:
	X = b1
	goto aa
ab:
	o = X
	goto ac
ad:
	aR = b + 38
	goto ae
af:
	v = b3
	goto ag
ah:
	Y = W
	goto ai
aj:
	aV = o
	goto ak
al:
	Z = aV
	goto am
an:
	aZ = b + 32
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+4)))
	if b5&1 != 0 {
		goto aE
	}
aF:
	goto l
aE:
	b6 = 2
	*(*uint16)(unsafe.Add(a, uint32(aZ)+4)) = uint16(b6)
	goto aF
ao:
	a0 = b7
	goto ap
aq:
	ac = cd
	goto ar
as:
	p = ac
	goto at
au:
	a4 = b + 38
	goto av
aw:
	y = cf
	goto ax
ay:
	ad = ab
	goto az
aA:
	a8 = p
	goto aB
aC:
	ae = a8
	goto aD
}
func Fn25217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, b, O, q, P, r, k, Q, R, S, s, T, U, t, V, c int32
	var W, X, Y, Z, aa, u, v, ab, w, ac, x, ad, ae, af, l, ag int32
	var ah, d, j, ai, aj, y, ak, al, z, am, n, A, B, an, C, ao int32
	var e, ap, aq, D, E, F, ar, G, o, as, at, au, p, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, H, aE, aF, aG, aH, I, f, aI, J, aJ int32
	var aK, aL, aM, aN, g, aO, aP, aQ, aR, aS, aT, aU, aV, K, aW, h int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, L, i int32
	var a6 int64
	_, _, _, _, _, _, _, _, _, _, _ = Z, ax, az, aB, aK, aM, aQ, aS, aZ, a1, a3
	N = m.G0
	b = N - 528
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch O {
	case 0, 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 528
	return i
d:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	i = L
	goto b
c:
	i = 0
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto c
g:
	aU = Fn25196(m, b+16, l3)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	K = Fn26640(m, b+460, l1+4)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	h = Fn25405(m, 148)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if h != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	a3 = Fn26647(m, K)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn25197(m, aU)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto c
h:
	g = Fn25405(m, 148)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if g != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto d
k:
	x = Fn25405(m, 24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if x == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	l = Fn26997(m, x, 15796, 0, af, l3)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ah {
		goto e
	}
	d = 1
	j = 0
s:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aj <= j {
		goto t
	}
	y = Fn25405(m, 84)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if y != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
e:
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	m.T0[aG].(func(*base.Module, int32))(m, l)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto c
m:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = v
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	w = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, l0, b+4)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if w != 0 {
		i = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto c
l:
	c = Fn25405(m, 148)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if c != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto d
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	t = m.T0[U].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if t != 0 {
		i = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto c
j:
	q = Fn25405(m, 84)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if q == 0 {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	k = Fn25293(m, q, l0, 0)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		R = 0
		*(*uint8)(unsafe.Add(a, uint32(k)+80)) = uint8(R)
		*(*int32)(unsafe.Add(a, uint32(k)+76)) = r
		*(*int32)(unsafe.Add(a, uint32(k))) = 23944664
		S = *(*int32)(unsafe.Add(a, uint32(r+4)+1040))
		*(*int32)(unsafe.Add(a, uint32(k)+72)) = S
		i = k
		goto b
	}
a:
	return 0
v:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	Y = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 24307284
	Z = Fn26640(m, c+68, l1+4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = X
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = u
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	i = u
	goto b
t:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = I
	f = Fn25405(m, 148)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if f != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto d
u:
	al = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+464)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 24307284
	z = 0
	am = int32(*(*uint16)(unsafe.Add(a, _consts[122])))
	if am != 0 {
		goto x
	}
	C = z
y:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23943290
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	Fn26687(m, b+460, b+8)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	e = b + 396
	ap = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ap)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24307284
	if uint32(d) <= 65535 {
		goto z
	}
	if 1114111 < uint32(d) {
		goto A
	}
	aq = int32(uint32(d)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(aq)
	D = d&1023 | -9216
	E = 8
	F = 66
B:
	*(*uint16)(unsafe.Add(a, uint32(e+E))) = uint16(D)
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(F)
A:
	Fn26627(m, b+16, b+460, e)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	o = 0
	if j < o {
		p = o
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if as <= j {
		p = o
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(G)+12))
	au = *(*int32)(unsafe.Add(a, uint32(at+j<<2)))
	p = au
f:
	av = Fn25202(m, y, b+16, p, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn26647(m, b+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn26647(m, e)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn26647(m, b+460)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn27005(m, l, av, l3)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	H = 1
	aE = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aE <= 0 {
		d = d + H
		j = j + H
		goto s
	}
	goto e
x:
	n = 23943292
	A = z
C:
	B = A + 1
	an = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if an != 0 {
		n = n + 2
		A = B
		goto C
	}
	C = B
	goto y
z:
	D = d
	E = 6
	F = 34
	goto B
w:
	J = 4
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	aK = Fn26640(m, f+J, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = Fn26640(m, f+68, l1+J)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+140)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(f)+136)) = aJ
	*(*int32)(unsafe.Add(a, uint32(f)+132)) = l
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	i = I
	goto b
r:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	aQ = Fn26640(m, g+4, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = Fn26640(m, g+68, l1+4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = aP
	*(*int64)(unsafe.Add(a, uint32(g)+132)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	goto c
p:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = Fn26640(m, h+4, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn26640(m, h+68, K)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+144)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+140)) = base.B2i32(aY == 1)
	*(*int64)(unsafe.Add(a, uint32(h)+132)) = 0
	goto q
}
func Fn25325(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ay, b, az, aA, h, c, aB, w, x, P, y, Q, aC, aD, R, aE int32
	var S, T, aF, aG, z, aH, aI, aJ, A, aK, aL, aM, B, aN, aO, aP int32
	var aQ, C, aR, aS, aT, aU, i, aV, aW, aX, U, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, j, k, V, l, bc, W, n int32
	var bd, X, D, Y, o, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, Z, bB, p, q int32
	var aa, r, bC, ab, s, bD, ac, E, ad, t, bE, bF, bG, e, bH, bI int32
	var F, bJ, ae, u, af, ag, bK, G, v, H, ah, ai, aj, d, bL, ak int32
	var al, bM, f, bN, I, J, am, an, K, ao, L, ap, aq, ar, as, at int32
	var g, au, bO, bP, bQ, N, bR, bS, bT, O, bU, av, bV, aw, ax, bW int32
	var bX, bY, bZ, b0, b1, b2, b3 int32
	_, _, _, _, _ = aF, aL, bF, bR, b0
	ay = m.G0
	b = ay - 96
	m.G0 = b
	if l2 != 0 {
		goto l
	}
m:
	aA = m.G0
	h = aA - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	c = Fn24715(m, l0, h+12)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.G0 = h + 16
	if c == 0 {
		goto d
	}
	w = 23947984
	x = c
n:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if y == 0 {
		goto o
	}
	Q = 2
	if P == y {
		w = w + Q
		x = x + Q
		goto n
	}
o:
	if y-P == 0 {
		goto d
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aC&1 != 0 {
		goto p
	}
q:
	R = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if S < R {
		goto r
	}
	T = S >> 5
s:
	aF = Fn26644(m, l1, R, T, c, 0, -1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+94)) = uint8(z)
	*(*uint16)(unsafe.Add(a, uint32(b)+92)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	aH = *(*int32)(unsafe.Add(a, _consts[123]))
	if aH == 2 {
		goto e
	}
	aI = Fn26496(m, 25705684)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto e
	}
	A = Fn25405(m, 24)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if A != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 7
u:
	*(*int32)(unsafe.Add(a, _consts[124])) = A
	B = Fn25405(m, 24)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if B == 0 {
		goto v
	}
	aO = Fn26999(m, B, 0, 16953, b+88)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = aO
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aQ <= 0 {
		goto w
	}
x:
	C = *(*int32)(unsafe.Add(a, _consts[124]))
	if C != 0 {
		goto y
	}
	i = B
z:
	if i != 0 {
		goto A
	}
B:
	U = 0
	*(*int32)(unsafe.Add(a, _consts[125])) = U
	*(*int32)(unsafe.Add(a, _consts[124])) = U
w:
	Fn24923(m, 19, 17397)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, _consts[126])) = aZ
	Fn26497(m, 25705684)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a1 <= 0 {
		goto f
	}
b:
	m.G0 = b + 96
	return
l:
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(az)
	goto m
a:
	return
d:
	Fn26629(m, l1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto b
p:
	aD = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(aD)
	goto q
r:
	T = aE
	goto s
f:
	Fn26494(m, 25705652)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[124]))
	a6 = Fn27013(m, a5, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if 0 <= a6 {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[125]))
	a9 = Fn27013(m, a8, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, _consts[127]))
	Fn27779(m, bb)
	a = m.M
	if 0 <= a9 {
		goto h
	}
	j = c
	k = b + 92
	V = 4
C:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if uint32(l) <= 127 {
		goto D
	}
E:
	W = 0
F:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(W)
	n = int32(*(*uint16)(unsafe.Add(a, uint32(j+2))))
	if uint32(n) <= 127 {
		goto G
	}
H:
	X = 0
I:
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(X)
	D = 2
	Y = V - D
	if D < Y {
		j = j + 4
		k = k + D
		V = Y
		goto C
	}
	o = Fn24708(m, 2, b+92, 0, b+88)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	bh = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, o, b+88)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	m.T0[bl].(func(*base.Module, int32))(m, o)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn26494(m, 25705652)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if bh != 1 {
		goto i
	}
	if 0 < bj {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, _consts[124]))
	bp = Fn27013(m, bo, c)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if 0 <= bp {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, _consts[124]))
	Fn27004(m, br, c, b+20)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
g:
	bt = *(*int32)(unsafe.Add(a, _consts[127]))
	Fn27779(m, bt)
	a = m.M
	bu = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bu)
	goto b
e:
	a2 = *(*int32)(unsafe.Add(a, _consts[126]))
	if 0 < a2 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if 0 < a3 {
		goto b
	}
	goto f
t:
	aL = Fn26999(m, A, 0, 16953, b+88)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto u
v:
	*(*int32)(unsafe.Add(a, _consts[125])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 7
	goto x
y:
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	m.T0[aS].(func(*base.Module, int32))(m, C)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, _consts[125]))
	i = aU
	goto z
A:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	m.T0[aW].(func(*base.Module, int32))(m, i)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto B
h:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if bB == Z {
		goto J
	}
K:
	t = Fn26805(m, 0, 23947992, b+88)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = Fn26792(m, t, 23948002, t, b+88)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	e = Fn26794(m, t, b+92, b+84, b+88)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if 0 < bI {
		goto j
	}
	F = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if ae < F {
		goto L
	}
	u = ae >> 5
M:
	af = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if ag&1 != 0 {
		g = 255
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = base.I32_extend16_s(ag)
	if G < 0 {
		goto N
	}
	v = G >> 5
O:
	if F < v {
		goto P
	}
	H = v
Q:
	ah = v - H
	if u < ah {
		goto R
	}
	ai = ah
S:
	aj = 0
	if aj <= u {
		goto T
	}
	d = aj
U:
	if e == 0 {
		goto V
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = 0
	al = e + ak
	if af < ak {
		goto W
	}
	f = af
X:
	bN = base.B2i32(d < f)
	I = base.B2i32(f < d) - bN
	if d < f {
		goto Y
	}
	J = f
Z:
	if J <= 0 {
		g = I
		goto c
	}
	if G&2 != 0 {
		goto aa
	}
	am = bL
ab:
	an = H<<1 + am
	if an == al {
		g = I
		goto c
	}
	K = an
	ao = J + 1
	L = al
ac:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if ap == aq {
		goto ad
	}
	g = int32(uint32(ap-aq)>>15) | 1
c:
	au = base.I32_extend8_s(g)
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if au == 0 {
		goto af
	}
	bP = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(bP)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 24307284
	bQ = m.G0
	N = bQ - 16
	m.G0 = N
	bR = Fn24719(m, l0, b+20, N+15, b+88)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.G0 = N + 16
	bT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if 0 < bT {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	O = b + 20
	bU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	av = 0
	bV = *(*int32)(unsafe.Add(a, uint32(O)+8))
	aw = int32(*(*int16)(unsafe.Add(a, uint32(O)+4)))
	if aw < av {
		goto ag
	}
	ax = aw >> 5
ah:
	bW = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bX = Fn26661(m, O, av, ax, bW, 0, bU)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bY
	if bX != 0 {
		goto k
	}
	bZ = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bZ)
k:
	b0 = Fn26647(m, b+20)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
j:
	Fn26767(m, t)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
i:
	bv = *(*int32)(unsafe.Add(a, _consts[125]))
	bw = Fn27013(m, bv, c)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw < 0 {
		goto ai
	}
aj:
	bA = *(*int32)(unsafe.Add(a, _consts[127]))
	Fn27779(m, bA)
	a = m.M
	goto h
D:
	bc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l)>>3)&8188)+uint32(_consts[128])))
	if int32(uint32(bc)>>(uint(l)%32))&1 != 0 {
		W = l
		goto F
	}
	goto E
G:
	bd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>3)&8188)+uint32(_consts[128])))
	if int32(uint32(bd)>>(uint(n)%32))&1 != 0 {
		X = n
		goto I
	}
	goto H
ai:
	by = *(*int32)(unsafe.Add(a, _consts[125]))
	Fn27004(m, by, c, b+20)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto aj
J:
	p = c
	q = b + 92
	aa = 4
ak:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if uint32(r) <= 127 {
		goto al
	}
am:
	ab = 0
an:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ab)
	s = int32(*(*uint16)(unsafe.Add(a, uint32(p+2))))
	if uint32(s) <= 127 {
		goto ao
	}
ap:
	ac = 0
aq:
	*(*uint8)(unsafe.Add(a, uint32(q+1))) = uint8(ac)
	E = 2
	ad = aa - E
	if E < ad {
		p = p + 4
		q = q + E
		aa = ad
		goto ak
	}
	goto K
al:
	bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>3)&8188)+uint32(_consts[128])))
	if int32(uint32(bC)>>(uint(r)%32))&1 != 0 {
		ab = r
		goto an
	}
	goto am
ao:
	bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>3)&8188)+uint32(_consts[128])))
	if int32(uint32(bD)>>(uint(s)%32))&1 != 0 {
		ac = s
		goto aq
	}
	goto ap
L:
	u = bJ
	goto M
N:
	v = bK
	goto O
P:
	H = F
	goto Q
R:
	ai = u
	goto S
T:
	d = ai
	goto U
V:
	au = base.I32_extend8_s(base.B2i32(d != 0))
	goto ae
W:
	bM = Fn26892(m, e+0)
	a = m.M
	f = bM
	goto X
Y:
	J = d
	goto Z
aa:
	am = l0 + 6
	goto ab
ad:
	ar = 2
	as = 1
	at = ao - as
	if as < at {
		K = K + ar
		ao = at
		L = L + ar
		goto ac
	}
	g = I
	goto c
af:
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bO)
	goto j
ag:
	ax = bV
	goto ah
}
func Fn26030(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, t, X, Y, Z, e, g, u, aa, ab, ac, f, v, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, c, b, d, am, an, ao, ap, w, aq, ar int32
	var x, as, y, at, au, av, z, aw, ax, A, ay, B, az, aA, aB, C int32
	var aC, aD, D, aE, E, aF, aG, aH, F, aI, aJ, G, aK, H, aL, I int32
	var aM, aN, j, J, aO, aP, K, L, k, aQ, N, l, O, P, n, h int32
	var Q, o, p, aR, aS, aT, R, S, q, i, T, U, r, aU, V, s int32
	var aV, aW, aX int32
	if uint32(l0) <= 55295 {
		goto e
	}
	if uint32(l0) <= 65535 {
		goto f
	}
	if 1114111 < uint32(l0) {
		e = 3596
		goto c
	}
	if 919551 < uint32(l0) {
		e = 13540
		goto c
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[129]))))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+Y<<1)+uint32(_consts[130]))))
	e = l0&31 + Z<<2
c:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[130]))))
	if g&8 == 0 {
		goto g
	}
	f = int32(uint32(g)>>3) & 8190
	v = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[131]))))
	if v < 0 {
		goto h
	}
	if l0 == 305 {
		goto b
	}
	if l0 != 105 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[ak].(func(*base.Module, int32, int32))(m, aj, 73)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	return
b:
	return
e:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[130]))))
	e = l0&31 + W<<2
	goto c
f:
	if uint32(l0) < 56320 {
		goto i
	}
	t = 0
j:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+t)+uint32(_consts[130]))))
	e = l0&31 + X<<2
	goto c
i:
	t = 640
	goto j
g:
	if g&3 == 0 {
		goto b
	}
	u = base.I32_extend16_s(g) >> 7
	if u == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[ab].(func(*base.Module, int32, int32))(m, aa, l0+u)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		return
	}
a:
	return
d:
	c = f + 24075186
	b = v & 65535
	d = b & 256
	if b&1 != 0 {
		goto k
	}
l:
	if b&2 != 0 {
		goto m
	}
n:
	if b&4 != 0 {
		goto o
	}
p:
	if b&8 != 0 {
		goto q
	}
r:
	if b&16 != 0 {
		goto s
	}
t:
	if b&64 != 0 {
		goto u
	}
	N = 0
	l = 0
v:
	if b&128 != 0 {
		goto w
	}
	q = N
x:
	if l == 0 {
		goto b
	}
	i = 0
y:
	T = 1
	U = i + T
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q+i<<(uint(T)%32)))))
	if r&64512 != 55296 {
		goto z
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(q+U<<1))))
	V = aU + r<<10 - 56613888
	s = i + 2
A:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[aW].(func(*base.Module, int32, int32))(m, aV, V)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if s < l {
		i = s
		goto y
	}
	goto b
h:
	if l0 != 304 {
		goto B
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.T0[ah].(func(*base.Module, int32, int32, int32))(m, ag, 24073536, 2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	return
B:
	if l0 != 73 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[ae].(func(*base.Module, int32, int32))(m, ad, 105)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return
k:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		goto C
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[132]))))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[133]))))
	w = ao<<16 | ap
D:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[aq].(func(*base.Module, int32, int32))(m, am, w)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto l
C:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[132]))))
	w = an
	goto D
m:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b&1)+uint32(_consts[134]))))
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != 0 {
		goto E
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+x<<1))))
	z = av
F:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[aw].(func(*base.Module, int32, int32))(m, as, z)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto n
E:
	y = c + x<<2
	at = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(y)+2)))
	z = at<<16 | au
	goto F
o:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b&3)+uint32(_consts[134]))))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != 0 {
		goto G
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c+A<<1))))
	C = aB
H:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[aC].(func(*base.Module, int32, int32))(m, ay, C)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto p
G:
	B = c + A<<2
	az = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(B)+2)))
	C = az<<16 | aA
	goto H
q:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b&7)+uint32(_consts[134]))))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != 0 {
		goto I
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+D<<1))))
	F = aH
J:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[aI].(func(*base.Module, int32, int32))(m, aE, F)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto r
I:
	E = c + D<<2
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(E)+2)))
	F = aF<<16 | aG
	goto J
s:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b&15)+uint32(_consts[134]))))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = 0
	if d == H {
		goto K
	}
	I = c + G<<2
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(I)+2)))
	j = aM<<16 | aN
L:
	if b&1024 != 0 {
		goto M
	}
	J = j
N:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[aO].(func(*base.Module, int32, int32))(m, aK, J+l0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto t
K:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+G<<1))))
	j = aL
	goto L
M:
	J = H - j
	goto N
u:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b&63)+uint32(_consts[134]))))
	L = 2
	if d != 0 {
		goto O
	}
	k = c + K<<1
P:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	N = k + 2
	l = aQ & 15
	goto v
O:
	k = c + K<<(uint(L)%32) + L
	goto P
w:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b&127)+uint32(_consts[134]))))
	P = 2
	if d != 0 {
		goto Q
	}
	n = c + O<<1
R:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	Q = 15
	o = n + h&Q<<1 + 2
	p = int32(uint32(h)>>4) & Q
	if p != 0 {
		goto S
	}
	R = o
T:
	S = 30
	q = R + int32(uint32(h)>>7)&S + int32(uint32(h)>>11)&S
	goto x
Q:
	n = c + O<<(uint(P)%32) + P
	goto R
S:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.T0[aS].(func(*base.Module, int32, int32, int32))(m, aR, o, p)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	R = o + p<<1
	goto T
z:
	V = r
	s = U
	goto A
}
func Fn26508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c4, b, Q, c5, ba, bb, R, r, bc, bd, be, bf, S, T, c6, U int32
	var bg, V, W, l, bh, j, bi, bj, n, e, bk, bl, X, bm, s, c7 int32
	var Y, c8, bn, bo, bp, t, Z, aa, bq, br, ab, ac, bs, bt, bu, u int32
	var ad, bv, c9, bw, ae, af, bx, by, ag, bz, bA, bB, v, ah, w, bC int32
	var ai, bD, aj, bE, da, ak, db, dc, dd, bF, f, x, bG, al, de, df int32
	var dg, dh, bH, di, o, bI, dj, dk, k, bJ, bK, am, g, bL, bM, an int32
	var bN, y, dl, ao, dm, bO, bP, bQ, z, ap, aq, bR, bS, ar, as, bT int32
	var bU, bV, A, at, bW, dn, bX, au, av, bY, bZ, aw, b0, b1, b2, B int32
	var ax, C, b3, ay, b4, az, b5, do, aA, dp, dq, dr, b6, d, aB, b7 int32
	var p, b8, D, ds, dt, q, b9, ca, cb, cc, cd, aC, h, ce, cf, aD int32
	var cg, E, du, aE, dv, ch, ci, cj, F, aF, aG, ck, cl, aH, aI, cm int32
	var cn, co, G, aJ, cp, dw, cq, aK, aL, cr, cs, aM, ct, cu, cv, H int32
	var aN, I, cw, aO, cx, aP, cy, dx, aQ, dy, dz, dA, cz, aR, cA, aS int32
	var cB, dB, dC, J, aT, cC, dD, cD, cE, aU, cF, aV, i, cG, cH, aW int32
	var cI, K, dE, aX, dF, cJ, cK, cL, L, aY, aZ, cM, cN, a0, a1, cO int32
	var cP, cQ, N, a2, cR, dG, cS, a3, a4, cT, cU, a5, cV, cW, cX, O int32
	var a6, P, cY, a7, cZ, a8, c0, dH, a9, c1, dI, dJ, c2, c3, c int32
	_ = c6
	c4 = m.G0
	b = c4 - 208
	m.G0 = b
	Q = int32(uint32(l1) >> 5)
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ba = l0 + c5
	bb = ba + 2
	R = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	if uint32(R) <= 1 {
		goto v
	}
	r = Q & 65535
	bc = R
	bd = 0
	be = 0
	bf = R
w:
	S = int32(uint32(bd+bf) >> 1)
	T = int32(*(*uint16)(unsafe.Add(a, uint32(bb+S*6))))
	c6 = base.B2i32(uint32(r) < uint32(T))
	if uint32(r) < uint32(T) {
		goto x
	}
	U = bc
y:
	bg = U & 65535
	if uint32(r) < uint32(T) {
		goto z
	}
	V = S
A:
	W = V & 65535
	if W < bg-1 {
		bc = U
		bd = W
		be = V
		bf = bg
		goto w
	}
	l = r
	bh = W * 6
B:
	j = bh + bb
	if l5 != 2 {
		goto C
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if uint32(bi) <= uint32(l) {
		goto D
	}
	bj = bi << 5
	if bj < l2 {
		goto E
	}
	n = l2
F:
	if l3 == 0 {
		f = n
		goto d
	}
	if n <= l1 {
		f = n
		goto d
	}
	e = l1
G:
	if e < 64976 {
		goto k
	}
	bk = 30
	if uint32(e) < 65008 {
		s = bk
		goto f
	}
	if 1114111 < uint32(e) {
		goto k
	}
	bl = 65534
	if e&bl == bl {
		s = bk
		goto f
	}
k:
	X = Fn26041(m, e)
	a = m.M
	if X == 18 {
		goto H
	}
	if 32 < uint32(X) {
		Y = 8640610
		goto I
	}
	s = X
f:
	c7 = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[135])))
	Y = c7
I:
	c8 = 60
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(c8)
	bn = b + 1
	bo = 199
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bp != 0 {
		goto J
	}
	u = bn
	ad = bo
	bv = 3
K:
	if ad&65535 != 0 {
		goto L
	}
	ae = u
	af = 0
M:
	if e != 0 {
		goto N
	}
	v = 4
O:
	if af&65535 == 0 {
		goto l
	}
	ah = e
	w = v
	bC = af
P:
	ai = ah & 15
	if uint32(ai) < 10 {
		goto Q
	}
	bD = ai + 55
R:
	*(*uint8)(unsafe.Add(a, uint32(w+(ae-1)))) = uint8(bD)
	aj = bC - 1
	bE = ah >> 4
	if base.B2i32(bE == 0)&base.B2i32(w < 2) != 0 {
		goto S
	}
	if aj&65535 != 0 {
		ah = bE
		w = w - 1
		bC = aj
		goto P
	}
S:
	if aj&65535 == 0 {
		goto l
	}
	da = 62
	*(*uint8)(unsafe.Add(a, uint32(ae+v))) = uint8(da)
l:
	ak = (v + bv) & 65535
	db = 0
	*(*uint8)(unsafe.Add(a, uint32(b+ak))) = uint8(db)
	if ak != 0 {
		goto T
	}
U:
	bF = e + 1
	if n != bF {
		e = bF
		goto G
	}
	f = n
d:
	x = l2 - 1
	bG = int32(uint32(x) >> 5)
	al = bG & 65535
	if al == l {
		goto V
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bH = l0 + dh
	di = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	o = bH + di*6 + 2
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if bI == l {
		goto W
	}
	if uint32(l) <= uint32(bI) {
		d = j
		goto b
	}
	k = j + 6
	if uint32(o) <= uint32(k) {
		d = k
		goto b
	}
	if l5 != 2 {
		d = k
		goto b
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if uint32(bJ) <= uint32(l) {
		d = k
		goto b
	}
	if l3 == 0 {
		d = k
		goto b
	}
	bK = bJ << 5
	if bK < l2 {
		goto X
	}
	am = l2
Y:
	if am <= f {
		d = k
		goto b
	}
	g = f
Z:
	if g < 64976 {
		goto m
	}
	bL = 30
	if uint32(g) < 65008 {
		y = bL
		goto g
	}
	if 1114111 < uint32(g) {
		goto m
	}
	bM = 65534
	if g&bM == bM {
		y = bL
		goto g
	}
m:
	an = Fn26041(m, g)
	a = m.M
	if an == 18 {
		goto aa
	}
	if 32 < uint32(an) {
		ao = 8640610
		goto ab
	}
	y = an
g:
	dl = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[135])))
	ao = dl
ab:
	dm = 60
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dm)
	bO = b + 1
	bP = 199
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bQ != 0 {
		goto ac
	}
	A = bO
	at = bP
	bW = 3
ad:
	if at&65535 != 0 {
		goto ae
	}
	au = A
	av = 0
af:
	if g != 0 {
		goto ag
	}
	B = 4
ah:
	if av&65535 == 0 {
		goto n
	}
	ax = g
	C = B
	b3 = av
ai:
	ay = ax & 15
	if uint32(ay) < 10 {
		goto aj
	}
	b4 = ay + 55
ak:
	*(*uint8)(unsafe.Add(a, uint32(C+(au-1)))) = uint8(b4)
	az = b3 - 1
	b5 = ax >> 4
	if base.B2i32(b5 == 0)&base.B2i32(C < 2) != 0 {
		goto al
	}
	if az&65535 != 0 {
		ax = b5
		C = C - 1
		b3 = az
		goto ai
	}
al:
	if az&65535 == 0 {
		goto n
	}
	do = 62
	*(*uint8)(unsafe.Add(a, uint32(au+B))) = uint8(do)
n:
	aA = (B + bW) & 65535
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(b+aA))) = uint8(dp)
	if aA != 0 {
		goto am
	}
an:
	b6 = g + 1
	if am != b6 {
		g = b6
		goto Z
	}
	d = k
b:
	if uint32(o) <= uint32(d) {
		J = f
		aT = d
		goto h
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if uint32(aB) < uint32(al) {
		goto ao
	}
	cA = f
	aS = d
	cB = aB
ap:
	if cB != bG&65535 {
		J = cA
		aT = aS
		goto h
	}
	dB = Fn26509(m, l0, aS, x&-32, x, l3, l4, l5)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto c
	}
	c = dB
a:
	m.G0 = b + 208
	return c
v:
	l = Q & 65535
	bh = 0
	goto B
x:
	U = S
	goto y
z:
	V = be
	goto A
o:
	if l3 == 0 {
		goto aq
	}
	cF = 1114112
	if cF <= l2 {
		goto ar
	}
	aV = l2
as:
	if aV <= aU {
		goto at
	}
	i = aU
au:
	if i < 64976 {
		goto p
	}
	cG = 30
	if uint32(i) < 65008 {
		K = cG
		goto i
	}
	if 1114111 < uint32(i) {
		goto p
	}
	cH = 65534
	if i&cH == cH {
		K = cG
		goto i
	}
p:
	aW = Fn26041(m, i)
	a = m.M
	if aW == 18 {
		goto av
	}
	if 32 < uint32(aW) {
		aX = 8640610
		goto aw
	}
	K = aW
i:
	dE = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[135])))
	aX = dE
aw:
	dF = 60
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dF)
	cJ = b + 1
	cK = 199
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if cL != 0 {
		goto ax
	}
	N = cJ
	a2 = cK
	cR = 3
ay:
	if a2&65535 != 0 {
		goto az
	}
	a3 = N
	a4 = 0
aA:
	if i != 0 {
		goto aB
	}
	O = 4
aC:
	if a4&65535 == 0 {
		goto q
	}
	a6 = i
	P = O
	cY = a4
aD:
	a7 = a6 & 15
	if uint32(a7) < 10 {
		goto aE
	}
	cZ = a7 + 55
aF:
	*(*uint8)(unsafe.Add(a, uint32(P+(a3-1)))) = uint8(cZ)
	a8 = cY - 1
	c0 = a6 >> 4
	if base.B2i32(c0 == 0)&base.B2i32(P < 2) != 0 {
		goto aG
	}
	if a8&65535 != 0 {
		a6 = c0
		P = P - 1
		cY = a8
		goto aD
	}
aG:
	if a8&65535 == 0 {
		goto q
	}
	dH = 62
	*(*uint8)(unsafe.Add(a, uint32(a3+O))) = uint8(dH)
q:
	a9 = (O + cR) & 65535
	c1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b+a9))) = uint8(c1)
	if a9 == c1 {
		goto r
	}
	dI = m.T0[l3].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l4, i, 2, b, a9)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto c
	}
	if dI != 0 {
		goto r
	}
	c = 0
	goto a
aH:
	c = 0
	goto a
C:
	f = l1
	goto d
D:
	f = l1
	goto d
E:
	n = bj
	goto F
H:
	if e&-1024 == 55296 {
		goto aI
	}
	bm = 32
aJ:
	s = bm
	goto f
aI:
	bm = 31
	goto aJ
J:
	t = bn
	Z = bo
	aa = 1
	bq = bp
aK:
	if Z&65535 != 0 {
		goto aL
	}
	ab = t
	ac = 0
aM:
	bs = 1
	bt = aa + bs
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(Y+bt&65535-bs))))
	if bu != 0 {
		t = ab
		Z = ac
		aa = bt
		bq = bu
		goto aK
	}
	u = ab
	ad = ac
	bv = aa + 3
	goto K
aL:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bq)
	br = 1
	ab = t + br
	ac = Z - br
	goto aM
L:
	c9 = 45
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(c9)
	bw = 1
	ae = u + bw
	af = ad - bw
	goto M
N:
	bx = 0
	by = e
aN:
	ag = bx + 1
	bz = by >> 4
	if bz != 0 {
		bx = ag
		by = bz
		goto aN
	}
	bA = 4
	if uint32(ag) <= uint32(bA) {
		goto aO
	}
	bB = ag
aP:
	v = bB
	goto O
aO:
	bB = bA
	goto aP
Q:
	bD = ai | 48
	goto R
T:
	dc = m.T0[l3].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l4, e, 2, b, ak)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto c
	}
	if dc == 0 {
		goto aH
	}
	goto U
c:
	return 0
aQ:
	if l5 == 2 {
		aU = f
		goto o
	}
	c = 1
	goto a
V:
	de = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if de != Q&65535 {
		goto aQ
	}
	df = Fn26509(m, l0, j, f, x, l3, l4, l5)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto c
	}
	c = df
	goto a
aR:
	d = j + 6
	goto b
W:
	if f&31 == 0 {
		d = j
		goto b
	}
	dj = Fn26509(m, l0, j, f, l<<5|31, l3, l4, l5)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto c
	}
	if dj != 0 {
		goto aR
	}
	c = 0
	goto a
X:
	am = bK
	goto Y
aS:
	c = 0
	goto a
aa:
	if g&-1024 == 55296 {
		goto aT
	}
	bN = 32
aU:
	y = bN
	goto g
aT:
	bN = 31
	goto aU
ac:
	z = bO
	ap = bP
	aq = 1
	bR = bQ
aV:
	if ap&65535 != 0 {
		goto aW
	}
	ar = z
	as = 0
aX:
	bT = 1
	bU = aq + bT
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ao+bU&65535-bT))))
	if bV != 0 {
		z = ar
		ap = as
		aq = bU
		bR = bV
		goto aV
	}
	A = ar
	at = as
	bW = aq + 3
	goto ad
aW:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bR)
	bS = 1
	ar = z + bS
	as = ap - bS
	goto aX
ae:
	dn = 45
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(dn)
	bX = 1
	au = A + bX
	av = at - bX
	goto af
ag:
	bY = 0
	bZ = g
aY:
	aw = bY + 1
	b0 = bZ >> 4
	if b0 != 0 {
		bY = aw
		bZ = b0
		goto aY
	}
	b1 = 4
	if uint32(aw) <= uint32(b1) {
		goto aZ
	}
	b2 = aw
a0:
	B = b2
	goto ah
aZ:
	b2 = b1
	goto a0
aj:
	b4 = ay | 48
	goto ak
am:
	dq = m.T0[l3].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l4, g, 2, b, aA)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto c
	}
	if dq == 0 {
		goto aS
	}
	goto an
h:
	cC = 1
	if l5 != 2 {
		c = cC
		goto a
	}
	if aT != o {
		c = cC
		goto a
	}
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(o-6))))
	cD = dD<<5 + 32
	if J < cD {
		goto a1
	}
	cE = J
a2:
	aU = cE
	goto o
ao:
	b7 = 0
	p = d
	b8 = aB
a3:
	D = b8 << 5
	ds = Fn26509(m, l0, p, D, D|31, l3, l4, l5)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto c
	}
	if ds == 0 {
		c = b7
		goto a
	}
	q = p + 6
	if uint32(o) <= uint32(q) {
		J = D
		aT = q
		goto h
	}
	if l5 != 2 {
		goto e
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(p)+6)))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if uint32(b9) <= uint32(ca+1) {
		goto e
	}
	if l3 == 0 {
		goto e
	}
	cb = 5
	cc = ca<<(uint(cb)%32) + 32
	cd = b9 << (uint(cb) % 32)
	if cd < l2 {
		goto a4
	}
	aC = l2
a5:
	if aC <= cc {
		goto e
	}
	h = cc
a6:
	if h < 64976 {
		goto s
	}
	ce = 30
	if uint32(h) < 65008 {
		E = ce
		goto j
	}
	if 1114111 < uint32(h) {
		goto s
	}
	cf = 65534
	if h&cf == cf {
		E = ce
		goto j
	}
s:
	aD = Fn26041(m, h)
	a = m.M
	if aD == 18 {
		goto a7
	}
	if 32 < uint32(aD) {
		aE = 8640610
		goto a8
	}
	E = aD
j:
	du = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[135])))
	aE = du
a8:
	dv = 60
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dv)
	ch = b + 1
	ci = 199
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if cj != 0 {
		goto a9
	}
	G = ch
	aJ = ci
	cp = 3
ba:
	if aJ&65535 != 0 {
		goto bb
	}
	aK = G
	aL = 0
bc:
	if h != 0 {
		goto bd
	}
	H = 4
be:
	if aL&65535 == 0 {
		goto t
	}
	aN = h
	I = H
	cw = aL
bf:
	aO = aN & 15
	if uint32(aO) < 10 {
		goto bg
	}
	cx = aO + 55
bh:
	*(*uint8)(unsafe.Add(a, uint32(I+(aK-1)))) = uint8(cx)
	aP = cw - 1
	cy = aN >> 4
	if base.B2i32(cy == 0)&base.B2i32(I < 2) != 0 {
		goto bi
	}
	if aP&65535 != 0 {
		aN = cy
		I = I - 1
		cw = aP
		goto bf
	}
bi:
	if aP&65535 == 0 {
		goto t
	}
	dx = 62
	*(*uint8)(unsafe.Add(a, uint32(aK+H))) = uint8(dx)
t:
	aQ = (H + cp) & 65535
	dy = 0
	*(*uint8)(unsafe.Add(a, uint32(b+aQ))) = uint8(dy)
	if aQ != 0 {
		goto bj
	}
bk:
	cz = h + 1
	if aC != cz {
		h = cz
		goto a6
	}
e:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if uint32(aR) < uint32(al) {
		p = q
		b8 = aR
		goto a3
	}
	cA = D
	aS = q
	cB = aR
	goto ap
a4:
	aC = cd
	goto a5
a7:
	if h&-1024 == 55296 {
		goto bl
	}
	cg = 32
bm:
	E = cg
	goto j
bl:
	cg = 31
	goto bm
a9:
	F = ch
	aF = ci
	aG = 1
	ck = cj
bn:
	if aF&65535 != 0 {
		goto bo
	}
	aH = F
	aI = 0
bp:
	cm = 1
	cn = aG + cm
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aE+cn&65535-cm))))
	if co != 0 {
		F = aH
		aF = aI
		aG = cn
		ck = co
		goto bn
	}
	G = aH
	aJ = aI
	cp = aG + 3
	goto ba
bo:
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ck)
	cl = 1
	aH = F + cl
	aI = aF - cl
	goto bp
bb:
	dw = 45
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(dw)
	cq = 1
	aK = G + cq
	aL = aJ - cq
	goto bc
bd:
	cr = 0
	cs = h
bq:
	aM = cr + 1
	ct = cs >> 4
	if ct != 0 {
		cr = aM
		cs = ct
		goto bq
	}
	cu = 4
	if uint32(aM) <= uint32(cu) {
		goto br
	}
	cv = aM
bs:
	H = cv
	goto be
br:
	cv = cu
	goto bs
bg:
	cx = aO | 48
	goto bh
bj:
	dz = m.T0[l3].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l4, h, 2, b, aQ)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto c
	}
	if dz == 0 {
		c = b7
		goto a
	}
	goto bk
a1:
	cE = cD
	goto a2
aq:
	c = 1
	goto a
ar:
	aV = cF
	goto as
at:
	c = 1
	goto a
u:
	c = c2
	goto a
av:
	if i&-1024 == 55296 {
		goto bt
	}
	cI = 32
bu:
	K = cI
	goto i
bt:
	cI = 31
	goto bu
ax:
	L = cJ
	aY = cK
	aZ = 1
	cM = cL
bv:
	if aY&65535 != 0 {
		goto bw
	}
	a0 = L
	a1 = 0
bx:
	cO = 1
	cP = aZ + cO
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aX+cP&65535-cO))))
	if cQ != 0 {
		L = a0
		aY = a1
		aZ = cP
		cM = cQ
		goto bv
	}
	N = a0
	a2 = a1
	cR = aZ + 3
	goto ay
bw:
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(cM)
	cN = 1
	a0 = L + cN
	a1 = aY - cN
	goto bx
az:
	dG = 45
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(dG)
	cS = 1
	a3 = N + cS
	a4 = a2 - cS
	goto aA
aB:
	cT = 0
	cU = i
by:
	a5 = cT + 1
	cV = cU >> 4
	if cV != 0 {
		cT = a5
		cU = cV
		goto by
	}
	cW = 4
	if uint32(a5) <= uint32(cW) {
		goto bz
	}
	cX = a5
bA:
	O = cX
	goto aC
bz:
	cX = cW
	goto bA
aE:
	cZ = a7 | 48
	goto aF
r:
	c2 = 1
	c3 = i + c2
	if aV != c3 {
		i = c3
		goto au
	}
	goto u
	goto u
}
func Fn27360(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bR, b, bi, bS, c, bT, bj, bk, T, be, U, bU, bf, V, bl, bg int32
	var bV, bW, bm, bX, bY, bn, bZ, bo, bp, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, bq, bh, W, br, bs, bt, cg int32
	var ch, bu, ci, cj, bv, ck, cl, cm, cn, bw, co, cp, cq, cr, cs, ct int32
	var cu, o, cv, X, Y, Z, cw, aa, d, cx, ab, cy, ac, q, cz, ad int32
	var r, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, ae, af, ag, cU, ah, s, e, cV, ai, cW, aj int32
	var t, cX, ak, u, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, db, dc, dd, de, df, dg, dh, al, am, an, di, ao, v, f, dj int32
	var ap, dk, aq, w, dl, ar, x, dm, dn, do, dp, dq, dr, ds, dt, du int32
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, as, at, au, dG, av int32
	var y, g, dH, aw, dI, ax, z, dJ, ay, A, dK, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, az, aA int32
	var aB, d4, aC, B, h, d5, aD, d6, aE, C, d7, aF, D, d8, d9, ea int32
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq int32
	var er, aG, aH, aI, es, aJ, E, i, et, aK, eu, aL, F, ev, aM, G int32
	var ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL int32
	var eM, eN, eO, eP, aN, aO, aP, eQ, aQ, H, j, eR, aR, eS, aS, I int32
	var eT, aT, J, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int32
	var e7, e8, e9, fa, fb, fc, fd, aU, aV, aW, fe, aX, K, k, ff, aY int32
	var fg, aZ, L, fh, a0, N, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr int32
	var fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, a1, a2, a3, fC, a4, O int32
	var l, fD, a5, fE, a6, P, fF, a7, Q, fG, fH, fI, fJ, fK, fL, fM int32
	var fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, a8, p, a9 int32
	var f0, ba, R, n, f1, bb, f2, bc, f3, bd, S, f4, f5, f6, f7, f8 int32
	var f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj int32
	var gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA int64
	var gB, gC, gD, bx, by, gE, gF, bz, bA, gG, gH, bB, bC, gI, gJ, bD int64
	var bE, gK, gL, bF, bG, gM, gN, bH, bI, gO, gP, bJ, bK, gQ, gR, bL int64
	var bM, gS, gT, bN, bO, gU, gV, bP, bQ int64
	bR = m.G0
	b = bR - 704
	m.G0 = b
	bi = b + 320
	bS = m.G0
	c = bS - 176
	m.G0 = c
	bT = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bT
	bj = 4
	gk = *(*int64)(unsafe.Add(a, uint32(l2+bj)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = gk
	bk = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bk
	T = c
	be = bk
	U = bj
	for {
		if U&3 != 0 {
			bn = be
		} else {
			bU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U)>>2))+uint32(_consts[136]))))
			bf = 24
			V = base.I32_rotl(be, bf)
			bl = 8
			bg = 255
			bV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(bl)%32))&bg)+uint32(_consts[137]))))
			bW = int32(*(*uint8)(unsafe.Add(a, uint32(V&bg)+uint32(_consts[137]))))
			bm = 16
			bX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(bm)%32))&bg)+uint32(_consts[137]))))
			bY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(bf)%32)))+uint32(_consts[137]))))
			bn = bU ^ (bV<<(uint(bl)%32) | bW | bX<<(uint(bm)%32) | bY<<(uint(bf)%32))
		}
		bZ = *(*int32)(unsafe.Add(a, uint32(T)))
		bo = bn ^ bZ
		*(*int32)(unsafe.Add(a, uint32(T+16))) = bo
		bp = U + 1
		if bp != 44 {
			T = T + 4
			be = bo
			U = bp
			continue
		}
		break
		break
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = b0
	gl = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(b+324))) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b+332))) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(b+340))) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(b+348))) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(b+356))) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(b+364))) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(b+372))) = gs
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b+380))) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(bi - -64))) = b2
	gt = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(b+388))) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(b+396))) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(b+404))) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(c)+92))
	*(*int64)(unsafe.Add(a, uint32(b+412))) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(b+420))) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(b+428))) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(b+436))) = gz
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(b+444))) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(b+448))) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(b+452))) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(b+456))) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(b+460))) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(b+464))) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(b+468))) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(b+472))) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(b+476))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(b+480))) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(b+484))) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(b+488))) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(b+492))) = cf
	m.G0 = c + 176
	bq = b + 528
	base.MemoryCopy(m, bq, b+320, int32(176))
	bh = 0
	for {
		W = bq + bh
		br = W + 28
		bs = 16
		bt = W + bs
		cg = *(*int32)(unsafe.Add(a, uint32(bt)))
		ch = Fn27342(m, cg)
		a = m.M
		bu = W + 20
		ci = *(*int32)(unsafe.Add(a, uint32(bu)))
		cj = Fn27342(m, ci)
		a = m.M
		bv = W + 24
		ck = *(*int32)(unsafe.Add(a, uint32(bv)))
		cl = Fn27342(m, ck)
		a = m.M
		cm = *(*int32)(unsafe.Add(a, uint32(br)))
		cn = Fn27342(m, cm)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(br))) = cn
		*(*int32)(unsafe.Add(a, uint32(bv))) = cl
		*(*int32)(unsafe.Add(a, uint32(bu))) = cj
		*(*int32)(unsafe.Add(a, uint32(bt))) = ch
		bw = bh + bs
		if bw != 144 {
			bh = bw
			continue
		}
		break
		break
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+692))
	cp = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = co ^ cp
	cq = *(*int32)(unsafe.Add(a, uint32(b)+688))
	cr = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = cq ^ cr
	cs = *(*int32)(unsafe.Add(a, uint32(b)+700))
	ct = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = cs ^ ct
	cu = *(*int32)(unsafe.Add(a, uint32(b)+696))
	o = 8
	cv = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = cu ^ cv
	gA = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gD
	X = b + 496
	Y = b + 304
	Z = b + 288
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	d = 255
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(o)%32))&d)+uint32(_consts[138]))))
	ab = *(*int32)(unsafe.Add(a, uint32(Y)))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(ab&d)+uint32(_consts[138]))))
	ac = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	q = 16
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(q)%32))&d)+uint32(_consts[138]))))
	ad = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	r = 24
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(r)%32)))+uint32(_consts[138]))))
	cB = Fn27342(m, cx<<(uint(o)%32)|cy|cz<<(uint(q)%32)|cA<<(uint(r)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X))) = cw ^ cB
	cC = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ad&d)+uint32(_consts[138]))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(o)%32))&d)+uint32(_consts[138]))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(q)%32))&d)+uint32(_consts[138]))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(r)%32)))+uint32(_consts[138]))))
	cH = Fn27342(m, cD|cE<<(uint(o)%32)|cF<<(uint(q)%32)|cG<<(uint(r)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = cC ^ cH
	cI = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(ac&d)+uint32(_consts[138]))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(o)%32))&d)+uint32(_consts[138]))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(q)%32))&d)+uint32(_consts[138]))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(r)%32)))+uint32(_consts[138]))))
	cN = Fn27342(m, cJ|cK<<(uint(o)%32)|cL<<(uint(q)%32)|cM<<(uint(r)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = cI ^ cN
	cO = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aa&d)+uint32(_consts[138]))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(o)%32))&d)+uint32(_consts[138]))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(q)%32))&d)+uint32(_consts[138]))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(r)%32)))+uint32(_consts[138]))))
	cT = Fn27342(m, cP|cQ<<(uint(o)%32)|cR<<(uint(q)%32)|cS<<(uint(r)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = cO ^ cT
	bx = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bx
	gE = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gF
	ae = b + 496
	af = b + 272
	ag = b + 256
	cU = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(af)+12))
	s = 8
	e = 255
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(s)%32))&e)+uint32(_consts[138]))))
	ai = *(*int32)(unsafe.Add(a, uint32(af)))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(ai&e)+uint32(_consts[138]))))
	aj = *(*int32)(unsafe.Add(a, uint32(af)+8))
	t = 16
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(t)%32))&e)+uint32(_consts[138]))))
	ak = *(*int32)(unsafe.Add(a, uint32(af)+4))
	u = 24
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(u)%32)))+uint32(_consts[138]))))
	cZ = Fn27342(m, cV<<(uint(s)%32)|cW|cX<<(uint(t)%32)|cY<<(uint(u)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae))) = cU ^ cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ak&e)+uint32(_consts[138]))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(s)%32))&e)+uint32(_consts[138]))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(t)%32))&e)+uint32(_consts[138]))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(u)%32)))+uint32(_consts[138]))))
	c5 = Fn27342(m, c1|c2<<(uint(s)%32)|c3<<(uint(t)%32)|c4<<(uint(u)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = c0 ^ c5
	c6 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aj&e)+uint32(_consts[138]))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(s)%32))&e)+uint32(_consts[138]))))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(t)%32))&e)+uint32(_consts[138]))))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(u)%32)))+uint32(_consts[138]))))
	db = Fn27342(m, c7|c8<<(uint(s)%32)|c9<<(uint(t)%32)|da<<(uint(u)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = c6 ^ db
	dc = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(ah&e)+uint32(_consts[138]))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(s)%32))&e)+uint32(_consts[138]))))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(t)%32))&e)+uint32(_consts[138]))))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(u)%32)))+uint32(_consts[138]))))
	dh = Fn27342(m, dd|de<<(uint(s)%32)|df<<(uint(t)%32)|dg<<(uint(u)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = dc ^ dh
	bz = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bz
	gG = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gH
	al = b + 496
	am = b + 240
	an = b + 224
	di = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(am)+12))
	v = 8
	f = 255
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(v)%32))&f)+uint32(_consts[138]))))
	ap = *(*int32)(unsafe.Add(a, uint32(am)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(ap&f)+uint32(_consts[138]))))
	aq = *(*int32)(unsafe.Add(a, uint32(am)+8))
	w = 16
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(w)%32))&f)+uint32(_consts[138]))))
	ar = *(*int32)(unsafe.Add(a, uint32(am)+4))
	x = 24
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(x)%32)))+uint32(_consts[138]))))
	dn = Fn27342(m, dj<<(uint(v)%32)|dk|dl<<(uint(w)%32)|dm<<(uint(x)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al))) = di ^ dn
	do = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(ar&f)+uint32(_consts[138]))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(v)%32))&f)+uint32(_consts[138]))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(w)%32))&f)+uint32(_consts[138]))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(x)%32)))+uint32(_consts[138]))))
	dt = Fn27342(m, dp|dq<<(uint(v)%32)|dr<<(uint(w)%32)|ds<<(uint(x)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = do ^ dt
	du = *(*int32)(unsafe.Add(a, uint32(an)+8))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aq&f)+uint32(_consts[138]))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(v)%32))&f)+uint32(_consts[138]))))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(w)%32))&f)+uint32(_consts[138]))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(x)%32)))+uint32(_consts[138]))))
	dz = Fn27342(m, dv|dw<<(uint(v)%32)|dx<<(uint(w)%32)|dy<<(uint(x)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = du ^ dz
	dA = *(*int32)(unsafe.Add(a, uint32(an)+12))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(ao&f)+uint32(_consts[138]))))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(v)%32))&f)+uint32(_consts[138]))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(w)%32))&f)+uint32(_consts[138]))))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(x)%32)))+uint32(_consts[138]))))
	dF = Fn27342(m, dB|dC<<(uint(v)%32)|dD<<(uint(w)%32)|dE<<(uint(x)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = dA ^ dF
	bB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bB
	gI = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gJ
	as = b + 496
	at = b + 208
	au = b + 192
	dG = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(at)+12))
	y = 8
	g = 255
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(y)%32))&g)+uint32(_consts[138]))))
	aw = *(*int32)(unsafe.Add(a, uint32(at)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aw&g)+uint32(_consts[138]))))
	ax = *(*int32)(unsafe.Add(a, uint32(at)+8))
	z = 16
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(z)%32))&g)+uint32(_consts[138]))))
	ay = *(*int32)(unsafe.Add(a, uint32(at)+4))
	A = 24
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(A)%32)))+uint32(_consts[138]))))
	dL = Fn27342(m, dH<<(uint(y)%32)|dI|dJ<<(uint(z)%32)|dK<<(uint(A)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as))) = dG ^ dL
	dM = *(*int32)(unsafe.Add(a, uint32(au)+4))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(ay&g)+uint32(_consts[138]))))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(y)%32))&g)+uint32(_consts[138]))))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(z)%32))&g)+uint32(_consts[138]))))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(A)%32)))+uint32(_consts[138]))))
	dR = Fn27342(m, dN|dO<<(uint(y)%32)|dP<<(uint(z)%32)|dQ<<(uint(A)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = dM ^ dR
	dS = *(*int32)(unsafe.Add(a, uint32(au)+8))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(ax&g)+uint32(_consts[138]))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(y)%32))&g)+uint32(_consts[138]))))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(z)%32))&g)+uint32(_consts[138]))))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(A)%32)))+uint32(_consts[138]))))
	dX = Fn27342(m, dT|dU<<(uint(y)%32)|dV<<(uint(z)%32)|dW<<(uint(A)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = dS ^ dX
	dY = *(*int32)(unsafe.Add(a, uint32(au)+12))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(av&g)+uint32(_consts[138]))))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(y)%32))&g)+uint32(_consts[138]))))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(z)%32))&g)+uint32(_consts[138]))))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(A)%32)))+uint32(_consts[138]))))
	d3 = Fn27342(m, dZ|d0<<(uint(y)%32)|d1<<(uint(z)%32)|d2<<(uint(A)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = dY ^ d3
	bD = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bD
	gK = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gL
	az = b + 496
	aA = b + 176
	aB = b + 160
	d4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	B = 8
	h = 255
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(B)%32))&h)+uint32(_consts[138]))))
	aD = *(*int32)(unsafe.Add(a, uint32(aA)))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aD&h)+uint32(_consts[138]))))
	aE = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	C = 16
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(C)%32))&h)+uint32(_consts[138]))))
	aF = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	D = 24
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(D)%32)))+uint32(_consts[138]))))
	d9 = Fn27342(m, d5<<(uint(B)%32)|d6|d7<<(uint(C)%32)|d8<<(uint(D)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az))) = d4 ^ d9
	ea = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(aF&h)+uint32(_consts[138]))))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(B)%32))&h)+uint32(_consts[138]))))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(C)%32))&h)+uint32(_consts[138]))))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(D)%32)))+uint32(_consts[138]))))
	ef = Fn27342(m, eb|ec<<(uint(B)%32)|ed<<(uint(C)%32)|ee<<(uint(D)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = ea ^ ef
	eg = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(aE&h)+uint32(_consts[138]))))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(B)%32))&h)+uint32(_consts[138]))))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(C)%32))&h)+uint32(_consts[138]))))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(D)%32)))+uint32(_consts[138]))))
	el = Fn27342(m, eh|ei<<(uint(B)%32)|ej<<(uint(C)%32)|ek<<(uint(D)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = eg ^ el
	em = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aC&h)+uint32(_consts[138]))))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(B)%32))&h)+uint32(_consts[138]))))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(C)%32))&h)+uint32(_consts[138]))))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(D)%32)))+uint32(_consts[138]))))
	er = Fn27342(m, en|eo<<(uint(B)%32)|ep<<(uint(C)%32)|eq<<(uint(D)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = em ^ er
	bF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bF
	gM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gN
	aG = b + 496
	aH = b + 144
	aI = b + 128
	es = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	E = 8
	i = 255
	et = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aJ)>>(uint(E)%32))&i)+uint32(_consts[138]))))
	aK = *(*int32)(unsafe.Add(a, uint32(aH)))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(aK&i)+uint32(_consts[138]))))
	aL = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	F = 16
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(F)%32))&i)+uint32(_consts[138]))))
	aM = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	G = 24
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(G)%32)))+uint32(_consts[138]))))
	ex = Fn27342(m, et<<(uint(E)%32)|eu|ev<<(uint(F)%32)|ew<<(uint(G)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG))) = es ^ ex
	ey = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(aM&i)+uint32(_consts[138]))))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(E)%32))&i)+uint32(_consts[138]))))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aJ)>>(uint(F)%32))&i)+uint32(_consts[138]))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(G)%32)))+uint32(_consts[138]))))
	eD = Fn27342(m, ez|eA<<(uint(E)%32)|eB<<(uint(F)%32)|eC<<(uint(G)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = ey ^ eD
	eE = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(aL&i)+uint32(_consts[138]))))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(E)%32))&i)+uint32(_consts[138]))))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(F)%32))&i)+uint32(_consts[138]))))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aJ)>>(uint(G)%32)))+uint32(_consts[138]))))
	eJ = Fn27342(m, eF|eG<<(uint(E)%32)|eH<<(uint(F)%32)|eI<<(uint(G)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = eE ^ eJ
	eK = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aJ&i)+uint32(_consts[138]))))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(E)%32))&i)+uint32(_consts[138]))))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(F)%32))&i)+uint32(_consts[138]))))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(G)%32)))+uint32(_consts[138]))))
	eP = Fn27342(m, eL|eM<<(uint(E)%32)|eN<<(uint(F)%32)|eO<<(uint(G)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = eK ^ eP
	bH = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bH
	gO = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gP
	aN = b + 496
	aO = b + 112
	aP = b + 96
	eQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	H = 8
	j = 255
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(H)%32))&j)+uint32(_consts[138]))))
	aR = *(*int32)(unsafe.Add(a, uint32(aO)))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(aR&j)+uint32(_consts[138]))))
	aS = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	I = 16
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(I)%32))&j)+uint32(_consts[138]))))
	aT = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	J = 24
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(J)%32)))+uint32(_consts[138]))))
	eV = Fn27342(m, eR<<(uint(H)%32)|eS|eT<<(uint(I)%32)|eU<<(uint(J)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN))) = eQ ^ eV
	eW = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(aT&j)+uint32(_consts[138]))))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(H)%32))&j)+uint32(_consts[138]))))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(I)%32))&j)+uint32(_consts[138]))))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(J)%32)))+uint32(_consts[138]))))
	e1 = Fn27342(m, eX|eY<<(uint(H)%32)|eZ<<(uint(I)%32)|e0<<(uint(J)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = eW ^ e1
	e2 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(aS&j)+uint32(_consts[138]))))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(H)%32))&j)+uint32(_consts[138]))))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(I)%32))&j)+uint32(_consts[138]))))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(J)%32)))+uint32(_consts[138]))))
	e7 = Fn27342(m, e3|e4<<(uint(H)%32)|e5<<(uint(I)%32)|e6<<(uint(J)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = e2 ^ e7
	e8 = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ&j)+uint32(_consts[138]))))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(H)%32))&j)+uint32(_consts[138]))))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(I)%32))&j)+uint32(_consts[138]))))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(J)%32)))+uint32(_consts[138]))))
	fd = Fn27342(m, e9|fa<<(uint(H)%32)|fb<<(uint(I)%32)|fc<<(uint(J)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = e8 ^ fd
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bJ
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gR
	aU = b + 496
	aV = b + 80
	aW = b - -64
	fe = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	K = 8
	k = 255
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(K)%32))&k)+uint32(_consts[138]))))
	aY = *(*int32)(unsafe.Add(a, uint32(aV)))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(aY&k)+uint32(_consts[138]))))
	aZ = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	L = 16
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(L)%32))&k)+uint32(_consts[138]))))
	a0 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	N = 24
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(N)%32)))+uint32(_consts[138]))))
	fj = Fn27342(m, ff<<(uint(K)%32)|fg|fh<<(uint(L)%32)|fi<<(uint(N)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU))) = fe ^ fj
	fk = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(a0&k)+uint32(_consts[138]))))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(K)%32))&k)+uint32(_consts[138]))))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(L)%32))&k)+uint32(_consts[138]))))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(N)%32)))+uint32(_consts[138]))))
	fp = Fn27342(m, fl|fm<<(uint(K)%32)|fn<<(uint(L)%32)|fo<<(uint(N)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = fk ^ fp
	fq = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(aZ&k)+uint32(_consts[138]))))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(K)%32))&k)+uint32(_consts[138]))))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(L)%32))&k)+uint32(_consts[138]))))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(N)%32)))+uint32(_consts[138]))))
	fv = Fn27342(m, fr|fs<<(uint(K)%32)|ft<<(uint(L)%32)|fu<<(uint(N)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = fq ^ fv
	fw = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(aX&k)+uint32(_consts[138]))))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(K)%32))&k)+uint32(_consts[138]))))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(L)%32))&k)+uint32(_consts[138]))))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(N)%32)))+uint32(_consts[138]))))
	fB = Fn27342(m, fx|fy<<(uint(K)%32)|fz<<(uint(L)%32)|fA<<(uint(N)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = fw ^ fB
	bL = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	gS = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gT
	a1 = b + 496
	a2 = b + 48
	a3 = b + 32
	fC = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	O = 8
	l = 255
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a4)>>(uint(O)%32))&l)+uint32(_consts[138]))))
	a5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(a5&l)+uint32(_consts[138]))))
	a6 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	P = 16
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(P)%32))&l)+uint32(_consts[138]))))
	a7 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	Q = 24
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(Q)%32)))+uint32(_consts[138]))))
	fH = Fn27342(m, fD<<(uint(O)%32)|fE|fF<<(uint(P)%32)|fG<<(uint(Q)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1))) = fC ^ fH
	fI = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(a7&l)+uint32(_consts[138]))))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(O)%32))&l)+uint32(_consts[138]))))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a4)>>(uint(P)%32))&l)+uint32(_consts[138]))))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(Q)%32)))+uint32(_consts[138]))))
	fN = Fn27342(m, fJ|fK<<(uint(O)%32)|fL<<(uint(P)%32)|fM<<(uint(Q)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = fI ^ fN
	fO = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(a6&l)+uint32(_consts[138]))))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(O)%32))&l)+uint32(_consts[138]))))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(P)%32))&l)+uint32(_consts[138]))))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a4)>>(uint(Q)%32)))+uint32(_consts[138]))))
	fT = Fn27342(m, fP|fQ<<(uint(O)%32)|fR<<(uint(P)%32)|fS<<(uint(Q)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = fO ^ fT
	fU = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(a4&l)+uint32(_consts[138]))))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(O)%32))&l)+uint32(_consts[138]))))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(P)%32))&l)+uint32(_consts[138]))))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(Q)%32)))+uint32(_consts[138]))))
	fZ = Fn27342(m, fV|fW<<(uint(O)%32)|fX<<(uint(P)%32)|fY<<(uint(Q)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = fU ^ fZ
	bN = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bN
	gU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gV
	a8 = b + 496
	p = 16
	a9 = b + p
	f0 = *(*int32)(unsafe.Add(a, uint32(b)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	R = 8
	n = 255
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(R)%32))&n)+uint32(_consts[138]))))
	bb = *(*int32)(unsafe.Add(a, uint32(a9)))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(bb&n)+uint32(_consts[138]))))
	bc = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(p)%32))&n)+uint32(_consts[138]))))
	bd = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	S = 24
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(S)%32)))+uint32(_consts[138]))))
	*(*int32)(unsafe.Add(a, uint32(a8))) = f0 ^ (f1<<(uint(R)%32) | f2 | f3<<(uint(p)%32) | f4<<(uint(S)%32))
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(bd&n)+uint32(_consts[138]))))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(R)%32))&n)+uint32(_consts[138]))))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(p)%32))&n)+uint32(_consts[138]))))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(S)%32)))+uint32(_consts[138]))))
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = f5 ^ (f6 | f7<<(uint(R)%32) | f8<<(uint(p)%32) | f9<<(uint(S)%32))
	ga = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(bc&n)+uint32(_consts[138]))))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(R)%32))&n)+uint32(_consts[138]))))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(p)%32))&n)+uint32(_consts[138]))))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(S)%32)))+uint32(_consts[138]))))
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = ga ^ (gb | gc<<(uint(R)%32) | gd<<(uint(p)%32) | ge<<(uint(S)%32))
	gf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(ba&n)+uint32(_consts[138]))))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(R)%32))&n)+uint32(_consts[138]))))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bd)>>(uint(p)%32))&n)+uint32(_consts[138]))))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(S)%32)))+uint32(_consts[138]))))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = gf ^ (gg | gh<<(uint(R)%32) | gi<<(uint(p)%32) | gj<<(uint(S)%32))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bQ
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = bP
	*(*int64)(unsafe.Add(a, uint32(l0))) = bQ
	m.G0 = b + 704
	return
}
func Fn27502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, c, aQ, cc, cd, aR, v, ce, cf, aS, o, cg, ch, aT, w int32
	var ci, cj, aU, p, ck, cl, aV, x, cm, cn, aW, q, co, cp, aX, y int32
	var cq, cr, aY, r, cs, ct, aZ, z, cu, cv, a0, s, cw, cx, a1, A int32
	var cy, cz, a2, t, cA, cB, a3, B, cC, cD, a4, u, cE, cF, a5, C int32
	var cG, cH, a6, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, ak, al, am, an, D, E, F, G, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, e, H, f, ao, g, bg, I, ap, bh, h, aq, J, K int32
	var L, ar, N, as, bi, at, bj, au, O, P, av, bk, bl, aw, Q, R int32
	var ax, bm, ay, S, T, az, bn, bo, cX, bp, cY, bq, cZ, br, c0, bs int32
	var c1, bt, c2, bu, c3, bv, c4, bw, c5, bx, c6, by, c7, bz, c8, bA int32
	var c9, bB, da, bC, db, bD, dc, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, dW, dX, dY, aA, aB, aC, aD, U, V, W, X, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, i, Y, j, aE, k, bN, Z, aF int32
	var bO, l, aG, aa, ab, ac, aH, ad, aI, bP, aJ, bQ, aK, ae, af, aL int32
	var bR, bS, aM, ag, ah, aN, bT, aO, ai, aj, aP, bU, bV, dZ, bW, d0 int32
	var bX, d1, bY, d2, bZ, d3, b0, d4, b1, d5, b2, d6, b3, d7, b4, d8 int32
	var b5, d9, b6, ea, b7, eb, b8, ec, b9, ed, ca, ee, n, cb int32
	var ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu int64
	var ev, ew, ex, ey, ez, eA, eB, eC int64
	d = l0 + l3<<7 + -64
	ef = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = el
	em = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = em
	b = l0
	c = l1
	aQ = 0
	for {
		cc = *(*int32)(unsafe.Add(a, uint32(l2)))
		cd = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = cc ^ cd
		aR = 4
		v = l2 + aR
		ce = *(*int32)(unsafe.Add(a, uint32(v)))
		cf = *(*int32)(unsafe.Add(a, uint32(b+aR)))
		*(*int32)(unsafe.Add(a, uint32(v))) = ce ^ cf
		aS = 8
		o = l2 + aS
		cg = *(*int32)(unsafe.Add(a, uint32(o)))
		ch = *(*int32)(unsafe.Add(a, uint32(b+aS)))
		*(*int32)(unsafe.Add(a, uint32(o))) = cg ^ ch
		aT = 12
		w = l2 + aT
		ci = *(*int32)(unsafe.Add(a, uint32(w)))
		cj = *(*int32)(unsafe.Add(a, uint32(b+aT)))
		*(*int32)(unsafe.Add(a, uint32(w))) = ci ^ cj
		aU = 16
		p = l2 + aU
		ck = *(*int32)(unsafe.Add(a, uint32(p)))
		cl = *(*int32)(unsafe.Add(a, uint32(b+aU)))
		*(*int32)(unsafe.Add(a, uint32(p))) = ck ^ cl
		aV = 20
		x = l2 + aV
		cm = *(*int32)(unsafe.Add(a, uint32(x)))
		cn = *(*int32)(unsafe.Add(a, uint32(b+aV)))
		*(*int32)(unsafe.Add(a, uint32(x))) = cm ^ cn
		aW = 24
		q = l2 + aW
		co = *(*int32)(unsafe.Add(a, uint32(q)))
		cp = *(*int32)(unsafe.Add(a, uint32(b+aW)))
		*(*int32)(unsafe.Add(a, uint32(q))) = co ^ cp
		aX = 28
		y = l2 + aX
		cq = *(*int32)(unsafe.Add(a, uint32(y)))
		cr = *(*int32)(unsafe.Add(a, uint32(b+aX)))
		*(*int32)(unsafe.Add(a, uint32(y))) = cq ^ cr
		aY = 32
		r = l2 + aY
		cs = *(*int32)(unsafe.Add(a, uint32(r)))
		ct = *(*int32)(unsafe.Add(a, uint32(b+aY)))
		*(*int32)(unsafe.Add(a, uint32(r))) = cs ^ ct
		aZ = 36
		z = l2 + aZ
		cu = *(*int32)(unsafe.Add(a, uint32(z)))
		cv = *(*int32)(unsafe.Add(a, uint32(b+aZ)))
		*(*int32)(unsafe.Add(a, uint32(z))) = cu ^ cv
		a0 = 40
		s = l2 + a0
		cw = *(*int32)(unsafe.Add(a, uint32(s)))
		cx = *(*int32)(unsafe.Add(a, uint32(b+a0)))
		*(*int32)(unsafe.Add(a, uint32(s))) = cw ^ cx
		a1 = 44
		A = l2 + a1
		cy = *(*int32)(unsafe.Add(a, uint32(A)))
		cz = *(*int32)(unsafe.Add(a, uint32(b+a1)))
		*(*int32)(unsafe.Add(a, uint32(A))) = cy ^ cz
		a2 = 48
		t = l2 + a2
		cA = *(*int32)(unsafe.Add(a, uint32(t)))
		cB = *(*int32)(unsafe.Add(a, uint32(b+a2)))
		*(*int32)(unsafe.Add(a, uint32(t))) = cA ^ cB
		a3 = 52
		B = l2 + a3
		cC = *(*int32)(unsafe.Add(a, uint32(B)))
		cD = *(*int32)(unsafe.Add(a, uint32(b+a3)))
		*(*int32)(unsafe.Add(a, uint32(B))) = cC ^ cD
		a4 = 56
		u = l2 + a4
		cE = *(*int32)(unsafe.Add(a, uint32(u)))
		cF = *(*int32)(unsafe.Add(a, uint32(b+a4)))
		*(*int32)(unsafe.Add(a, uint32(u))) = cE ^ cF
		a5 = 60
		C = l2 + a5
		cG = *(*int32)(unsafe.Add(a, uint32(C)))
		cH = *(*int32)(unsafe.Add(a, uint32(b+a5)))
		a6 = cG ^ cH
		*(*int32)(unsafe.Add(a, uint32(C))) = a6
		cI = *(*int32)(unsafe.Add(a, uint32(u)))
		cJ = *(*int32)(unsafe.Add(a, uint32(B)))
		cK = *(*int32)(unsafe.Add(a, uint32(t)))
		cL = *(*int32)(unsafe.Add(a, uint32(A)))
		cM = *(*int32)(unsafe.Add(a, uint32(s)))
		cN = *(*int32)(unsafe.Add(a, uint32(z)))
		cO = *(*int32)(unsafe.Add(a, uint32(r)))
		cP = *(*int32)(unsafe.Add(a, uint32(y)))
		cQ = *(*int32)(unsafe.Add(a, uint32(q)))
		cR = *(*int32)(unsafe.Add(a, uint32(x)))
		cS = *(*int32)(unsafe.Add(a, uint32(p)))
		cT = *(*int32)(unsafe.Add(a, uint32(w)))
		cU = *(*int32)(unsafe.Add(a, uint32(o)))
		cV = *(*int32)(unsafe.Add(a, uint32(v)))
		cW = *(*int32)(unsafe.Add(a, uint32(l2)))
		ak = cQ
		al = cV
		am = cK
		an = cL
		D = cM
		E = cR
		F = cW
		G = a6
		a7 = cP
		a8 = cS
		a9 = cT
		ba = cU
		bb = cO
		bc = cJ
		bd = cI
		be = cN
		bf = -2
		for {
			e = 7
			H = base.I32_rotl(am+F, e) ^ a8
			f = 9
			ao = base.I32_rotl(H+F, f) ^ bb
			g = 13
			bg = base.I32_rotl(ao+H, g) ^ am
			I = base.I32_rotl(an+G, e) ^ a9
			ap = base.I32_rotl(I+G, f) ^ a7
			bh = base.I32_rotl(ap+I, g) ^ an
			h = 18
			aq = base.I32_rotl(bh+ap, h) ^ G
			J = base.I32_rotl(ak+D, e) ^ bd
			K = bg ^ base.I32_rotl(aq+J, e)
			L = base.I32_rotl(al+E, e) ^ be
			ar = base.I32_rotl(L+E, f) ^ bc
			N = base.I32_rotl(K+aq, f) ^ ar
			as = base.I32_rotl(N+K, g) ^ J
			bi = base.I32_rotl(as+N, h) ^ aq
			at = base.I32_rotl(J+D, f) ^ ba
			bj = base.I32_rotl(J+at, g) ^ ak
			au = base.I32_rotl(bj+at, h) ^ D
			O = bh ^ base.I32_rotl(au+L, e)
			P = base.I32_rotl(O+au, f) ^ ao
			av = base.I32_rotl(P+O, g) ^ L
			bk = base.I32_rotl(av+P, h) ^ au
			bl = base.I32_rotl(L+ar, g) ^ al
			aw = base.I32_rotl(ar+bl, h) ^ E
			Q = bj ^ base.I32_rotl(aw+H, e)
			R = ap ^ base.I32_rotl(Q+aw, f)
			ax = base.I32_rotl(R+Q, g) ^ H
			bm = base.I32_rotl(ax+R, h) ^ aw
			ay = base.I32_rotl(ao+bg, h) ^ F
			S = base.I32_rotl(I+ay, e) ^ bl
			T = base.I32_rotl(S+ay, f) ^ at
			az = base.I32_rotl(T+S, g) ^ I
			bn = base.I32_rotl(az+T, h) ^ ay
			bo = bf + 2
			if uint32(bo) < 6 {
				ak = Q
				al = S
				am = K
				an = O
				D = bk
				E = bm
				F = bn
				G = bi
				a7 = R
				a8 = ax
				a9 = az
				ba = T
				bb = P
				bc = N
				bd = as
				be = av
				bf = bo
				continue
			}
			break
			break
		}
		cX = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = cX + bn
		bp = l2 + 4
		cY = *(*int32)(unsafe.Add(a, uint32(bp)))
		*(*int32)(unsafe.Add(a, uint32(bp))) = cY + S
		bq = l2 + 8
		cZ = *(*int32)(unsafe.Add(a, uint32(bq)))
		*(*int32)(unsafe.Add(a, uint32(bq))) = cZ + T
		br = l2 + 12
		c0 = *(*int32)(unsafe.Add(a, uint32(br)))
		*(*int32)(unsafe.Add(a, uint32(br))) = c0 + az
		bs = l2 + 16
		c1 = *(*int32)(unsafe.Add(a, uint32(bs)))
		*(*int32)(unsafe.Add(a, uint32(bs))) = c1 + ax
		bt = l2 + 20
		c2 = *(*int32)(unsafe.Add(a, uint32(bt)))
		*(*int32)(unsafe.Add(a, uint32(bt))) = c2 + bm
		bu = l2 + 24
		c3 = *(*int32)(unsafe.Add(a, uint32(bu)))
		*(*int32)(unsafe.Add(a, uint32(bu))) = c3 + Q
		bv = l2 + 28
		c4 = *(*int32)(unsafe.Add(a, uint32(bv)))
		*(*int32)(unsafe.Add(a, uint32(bv))) = c4 + R
		bw = l2 + 32
		c5 = *(*int32)(unsafe.Add(a, uint32(bw)))
		*(*int32)(unsafe.Add(a, uint32(bw))) = c5 + P
		bx = l2 + 36
		c6 = *(*int32)(unsafe.Add(a, uint32(bx)))
		*(*int32)(unsafe.Add(a, uint32(bx))) = c6 + av
		by = l2 + 40
		c7 = *(*int32)(unsafe.Add(a, uint32(by)))
		*(*int32)(unsafe.Add(a, uint32(by))) = c7 + bk
		bz = l2 + 44
		c8 = *(*int32)(unsafe.Add(a, uint32(bz)))
		*(*int32)(unsafe.Add(a, uint32(bz))) = c8 + O
		bA = l2 + 48
		c9 = *(*int32)(unsafe.Add(a, uint32(bA)))
		*(*int32)(unsafe.Add(a, uint32(bA))) = c9 + K
		bB = l2 + 52
		da = *(*int32)(unsafe.Add(a, uint32(bB)))
		*(*int32)(unsafe.Add(a, uint32(bB))) = da + N
		bC = l2 + 56
		db = *(*int32)(unsafe.Add(a, uint32(bC)))
		*(*int32)(unsafe.Add(a, uint32(bC))) = db + as
		bD = l2 + 60
		dc = *(*int32)(unsafe.Add(a, uint32(bD)))
		*(*int32)(unsafe.Add(a, uint32(bD))) = dc + bi
		en = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(c)+56)) = en
		eo = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(c)+48)) = eo
		ep = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ep
		eq = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = eq
		er = *(*int64)(unsafe.Add(a, uint32(q)))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = er
		es = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = es
		et = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = et
		eu = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(c))) = eu
		dd = *(*int32)(unsafe.Add(a, uint32(l2)))
		de = *(*int32)(unsafe.Add(a, uint32(b - -64)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = dd ^ de
		df = *(*int32)(unsafe.Add(a, uint32(v)))
		dg = *(*int32)(unsafe.Add(a, uint32(b+68)))
		*(*int32)(unsafe.Add(a, uint32(v))) = df ^ dg
		dh = *(*int32)(unsafe.Add(a, uint32(o)))
		di = *(*int32)(unsafe.Add(a, uint32(b+72)))
		*(*int32)(unsafe.Add(a, uint32(o))) = dh ^ di
		dj = *(*int32)(unsafe.Add(a, uint32(w)))
		dk = *(*int32)(unsafe.Add(a, uint32(b+76)))
		*(*int32)(unsafe.Add(a, uint32(w))) = dj ^ dk
		dl = *(*int32)(unsafe.Add(a, uint32(p)))
		dm = *(*int32)(unsafe.Add(a, uint32(b+80)))
		*(*int32)(unsafe.Add(a, uint32(p))) = dl ^ dm
		dn = *(*int32)(unsafe.Add(a, uint32(x)))
		do = *(*int32)(unsafe.Add(a, uint32(b+84)))
		*(*int32)(unsafe.Add(a, uint32(x))) = dn ^ do
		dp = *(*int32)(unsafe.Add(a, uint32(q)))
		dq = *(*int32)(unsafe.Add(a, uint32(b+88)))
		*(*int32)(unsafe.Add(a, uint32(q))) = dp ^ dq
		dr = *(*int32)(unsafe.Add(a, uint32(y)))
		ds = *(*int32)(unsafe.Add(a, uint32(b+92)))
		*(*int32)(unsafe.Add(a, uint32(y))) = dr ^ ds
		dt = *(*int32)(unsafe.Add(a, uint32(r)))
		du = *(*int32)(unsafe.Add(a, uint32(b+96)))
		*(*int32)(unsafe.Add(a, uint32(r))) = dt ^ du
		dv = *(*int32)(unsafe.Add(a, uint32(z)))
		dw = *(*int32)(unsafe.Add(a, uint32(b+100)))
		*(*int32)(unsafe.Add(a, uint32(z))) = dv ^ dw
		dx = *(*int32)(unsafe.Add(a, uint32(s)))
		dy = *(*int32)(unsafe.Add(a, uint32(b+104)))
		*(*int32)(unsafe.Add(a, uint32(s))) = dx ^ dy
		dz = *(*int32)(unsafe.Add(a, uint32(A)))
		dA = *(*int32)(unsafe.Add(a, uint32(b+108)))
		*(*int32)(unsafe.Add(a, uint32(A))) = dz ^ dA
		dB = *(*int32)(unsafe.Add(a, uint32(t)))
		dC = *(*int32)(unsafe.Add(a, uint32(b+112)))
		*(*int32)(unsafe.Add(a, uint32(t))) = dB ^ dC
		dD = *(*int32)(unsafe.Add(a, uint32(B)))
		dE = *(*int32)(unsafe.Add(a, uint32(b+116)))
		*(*int32)(unsafe.Add(a, uint32(B))) = dD ^ dE
		dF = *(*int32)(unsafe.Add(a, uint32(u)))
		dG = *(*int32)(unsafe.Add(a, uint32(b+120)))
		*(*int32)(unsafe.Add(a, uint32(u))) = dF ^ dG
		dH = *(*int32)(unsafe.Add(a, uint32(C)))
		dI = *(*int32)(unsafe.Add(a, uint32(b+124)))
		*(*int32)(unsafe.Add(a, uint32(C))) = dH ^ dI
		dJ = *(*int32)(unsafe.Add(a, uint32(l2+60)))
		dK = *(*int32)(unsafe.Add(a, uint32(l2+56)))
		dL = *(*int32)(unsafe.Add(a, uint32(l2+52)))
		dM = *(*int32)(unsafe.Add(a, uint32(l2+48)))
		dN = *(*int32)(unsafe.Add(a, uint32(l2+44)))
		dO = *(*int32)(unsafe.Add(a, uint32(l2+40)))
		dP = *(*int32)(unsafe.Add(a, uint32(l2+36)))
		dQ = *(*int32)(unsafe.Add(a, uint32(l2+32)))
		dR = *(*int32)(unsafe.Add(a, uint32(l2+28)))
		dS = *(*int32)(unsafe.Add(a, uint32(l2+24)))
		dT = *(*int32)(unsafe.Add(a, uint32(l2+20)))
		dU = *(*int32)(unsafe.Add(a, uint32(l2+16)))
		dV = *(*int32)(unsafe.Add(a, uint32(l2+12)))
		dW = *(*int32)(unsafe.Add(a, uint32(l2+8)))
		dX = *(*int32)(unsafe.Add(a, uint32(l2+4)))
		dY = *(*int32)(unsafe.Add(a, uint32(l2)))
		aA = dS
		aB = dX
		aC = dM
		aD = dN
		U = dO
		V = dT
		W = dY
		X = dJ
		bE = dR
		bF = dU
		bG = dV
		bH = dW
		bI = dQ
		bJ = dL
		bK = dK
		bL = dP
		bM = -2
		for {
			i = 7
			Y = base.I32_rotl(aC+W, i) ^ bF
			j = 9
			aE = base.I32_rotl(Y+W, j) ^ bI
			k = 13
			bN = base.I32_rotl(aE+Y, k) ^ aC
			Z = base.I32_rotl(aD+X, i) ^ bG
			aF = base.I32_rotl(Z+X, j) ^ bE
			bO = base.I32_rotl(aF+Z, k) ^ aD
			l = 18
			aG = base.I32_rotl(bO+aF, l) ^ X
			aa = base.I32_rotl(aA+U, i) ^ bK
			ab = bN ^ base.I32_rotl(aG+aa, i)
			ac = base.I32_rotl(aB+V, i) ^ bL
			aH = base.I32_rotl(ac+V, j) ^ bJ
			ad = base.I32_rotl(ab+aG, j) ^ aH
			aI = base.I32_rotl(ad+ab, k) ^ aa
			bP = base.I32_rotl(aI+ad, l) ^ aG
			aJ = base.I32_rotl(aa+U, j) ^ bH
			bQ = base.I32_rotl(aa+aJ, k) ^ aA
			aK = base.I32_rotl(bQ+aJ, l) ^ U
			ae = bO ^ base.I32_rotl(aK+ac, i)
			af = base.I32_rotl(ae+aK, j) ^ aE
			aL = base.I32_rotl(af+ae, k) ^ ac
			bR = base.I32_rotl(aL+af, l) ^ aK
			bS = base.I32_rotl(ac+aH, k) ^ aB
			aM = base.I32_rotl(aH+bS, l) ^ V
			ag = bQ ^ base.I32_rotl(aM+Y, i)
			ah = aF ^ base.I32_rotl(ag+aM, j)
			aN = base.I32_rotl(ah+ag, k) ^ Y
			bT = base.I32_rotl(aN+ah, l) ^ aM
			aO = base.I32_rotl(aE+bN, l) ^ W
			ai = base.I32_rotl(Z+aO, i) ^ bS
			aj = base.I32_rotl(ai+aO, j) ^ aJ
			aP = base.I32_rotl(aj+ai, k) ^ Z
			bU = base.I32_rotl(aP+aj, l) ^ aO
			bV = bM + 2
			if uint32(bV) < 6 {
				aA = ag
				aB = ai
				aC = ab
				aD = ae
				U = bR
				V = bT
				W = bU
				X = bP
				bE = ah
				bF = aN
				bG = aP
				bH = aj
				bI = af
				bJ = ad
				bK = aI
				bL = aL
				bM = bV
				continue
			}
			break
			break
		}
		dZ = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = dZ + bU
		bW = l2 + 4
		d0 = *(*int32)(unsafe.Add(a, uint32(bW)))
		*(*int32)(unsafe.Add(a, uint32(bW))) = d0 + ai
		bX = l2 + 8
		d1 = *(*int32)(unsafe.Add(a, uint32(bX)))
		*(*int32)(unsafe.Add(a, uint32(bX))) = d1 + aj
		bY = l2 + 12
		d2 = *(*int32)(unsafe.Add(a, uint32(bY)))
		*(*int32)(unsafe.Add(a, uint32(bY))) = d2 + aP
		bZ = l2 + 16
		d3 = *(*int32)(unsafe.Add(a, uint32(bZ)))
		*(*int32)(unsafe.Add(a, uint32(bZ))) = d3 + aN
		b0 = l2 + 20
		d4 = *(*int32)(unsafe.Add(a, uint32(b0)))
		*(*int32)(unsafe.Add(a, uint32(b0))) = d4 + bT
		b1 = l2 + 24
		d5 = *(*int32)(unsafe.Add(a, uint32(b1)))
		*(*int32)(unsafe.Add(a, uint32(b1))) = d5 + ag
		b2 = l2 + 28
		d6 = *(*int32)(unsafe.Add(a, uint32(b2)))
		*(*int32)(unsafe.Add(a, uint32(b2))) = d6 + ah
		b3 = l2 + 32
		d7 = *(*int32)(unsafe.Add(a, uint32(b3)))
		*(*int32)(unsafe.Add(a, uint32(b3))) = d7 + af
		b4 = l2 + 36
		d8 = *(*int32)(unsafe.Add(a, uint32(b4)))
		*(*int32)(unsafe.Add(a, uint32(b4))) = d8 + aL
		b5 = l2 + 40
		d9 = *(*int32)(unsafe.Add(a, uint32(b5)))
		*(*int32)(unsafe.Add(a, uint32(b5))) = d9 + bR
		b6 = l2 + 44
		ea = *(*int32)(unsafe.Add(a, uint32(b6)))
		*(*int32)(unsafe.Add(a, uint32(b6))) = ea + ae
		b7 = l2 + 48
		eb = *(*int32)(unsafe.Add(a, uint32(b7)))
		*(*int32)(unsafe.Add(a, uint32(b7))) = eb + ab
		b8 = l2 + 52
		ec = *(*int32)(unsafe.Add(a, uint32(b8)))
		*(*int32)(unsafe.Add(a, uint32(b8))) = ec + ad
		b9 = l2 + 56
		ed = *(*int32)(unsafe.Add(a, uint32(b9)))
		*(*int32)(unsafe.Add(a, uint32(b9))) = ed + aI
		ca = l2 + 60
		ee = *(*int32)(unsafe.Add(a, uint32(ca)))
		*(*int32)(unsafe.Add(a, uint32(ca))) = ee + bP
		n = c + l3<<6
		ev = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(n)+56)) = ev
		ew = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(n)+48)) = ew
		ex = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(n)+40)) = ex
		ey = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(n)+32)) = ey
		ez = *(*int64)(unsafe.Add(a, uint32(q)))
		*(*int64)(unsafe.Add(a, uint32(n)+24)) = ez
		eA = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(n)+16)) = eA
		eB = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = eB
		eC = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(n))) = eC
		cb = aQ + 2
		if uint32(cb) < uint32(l3<<1) {
			b = b + 128
			c = c - -64
			aQ = cb
			continue
		}
		break
		break
	}
	return
}
