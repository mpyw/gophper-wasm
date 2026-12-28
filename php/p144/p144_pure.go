//go:build !arm64 && !amd64

package p144

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p143"
	"math"
	"unsafe"
)

func Fn137(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, c, t, u, v, S, e, w, x, T, U, y, z, f, V, W int32
	var d, X, Y, Z, A, B, aa, b, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, C, g, an, ao, ap, aq, ar, as, D, h, at, E int32
	var i, au, av, F, aw, ax, ay, az, aA, aB, aC int32
	var G, H, I, aD, aE, j, aF, aG, k, l, aH, n, J, K, L, o int64
	var aI, aJ, aK, aL, aM, p, aN, aO, q, r, aP, s, N, O, P, Q int64
	_ = X
	R = m.G0
	c = R - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(t) {
		goto i
	}
	if t == 0 {
		goto b
	}
	e = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 4 {
		goto j
	}
	x = 1
	if w == x {
		goto b
	}
	T = Fn9548(m, e, c, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto c
	}
	y = 9
	z = e
	f = x
k:
	Fn9525(m, y, f, 0, f, z)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	return
c:
	B = Fn117(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if B == 0 {
		goto d
	}
	b = Fn319(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	aE = int64(*(*int32)(unsafe.Add(a, uint32(c))))
	Fn342(m, b, aE)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn11256(m, 11)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	af = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9572(m, l1, 8553767, 7, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9572(m, l1, 8542022, 7, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9572(m, l1, 8514399, 5, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9572(m, l1, 8415170, 4, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+16))
	k = base.I64_rem_s(j, int64(100))
	l = base.I64_rem_s(j, int64(400))
	if j&3 == 0 {
		goto l
	}
m:
	g = 9365792
e:
	aH = int64(*(*int32)(unsafe.Add(a, uint32(g+base.I32_wrap_i64(aF)<<2))))
	n = 63
	J = k>>(uint(n)%64)&100 + k
	an = base.I32_div_u_s(base.I32_wrap_i64(l>>(uint(n)%64)&400+l)&65535, int32(100))
	K = 7
	L = base.I64_rem_s(aH+(aG+J+int64(uint64(J)>>2)-base.I64_extend_i32_u(an<<1))+6, K)
	Fn9572(m, l1, 8415052, 4, base.I32_wrap_i64(L>>(uint(n)%64)&K+L))
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9572(m, l1, 8644255, 3, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9572(m, l1, 8621258, 4, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if o&3 == 0 {
		goto n
	}
o:
	h = 9365536
f:
	aM = int64(*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(aI)<<2))))
	Fn9572(m, l1, 8415044, 4, base.I32_wrap_i64(aJ+aM-1))
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+16))
	q = base.I64_rem_s(p, int64(100))
	r = base.I64_rem_s(p, int64(400))
	if p&3 == 0 {
		goto p
	}
q:
	i = 9365792
g:
	aP = int64(*(*int32)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(aN)<<2))))
	s = 63
	N = q>>(uint(s)%64)&100 + q
	au = base.I32_div_u_s(base.I32_wrap_i64(r>>(uint(s)%64)&400+r)&65535, int32(100))
	O = 7
	P = base.I64_rem_s(aP+(aO+N+int64(uint64(N)>>2)-base.I64_extend_i32_u(au<<1))+6, O)
	Q = P>>(uint(s)%64)&O + P
	if Q < 0 {
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Q)<<2)+uint32(_consts[0])))
	F = av
s:
	Fn9577(m, l1, 8415175, 7, F)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(ax<<2)+uint32(_consts[1])))
	Fn9577(m, l1, 8734389, 5, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn9580(m, l1, 0, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn320(m, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	goto c
j:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = Z
	goto h
b:
	W = m.G0
	d = W - 16
	m.G0 = d
	if c != 0 {
		goto t
	}
u:
	m.G0 = d + 16
	aD = *(*int64)(unsafe.Add(a, uint32(c)))
	A = base.I32_wrap_i64(aD)
	goto h
i:
	u = 1
	v = 0
	Fn9524(m, v, u)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		y = u
		z = v
		f = 0
		goto k
	}
a:
	return
t:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	X = Fn27713(m, 0, 1000, d+8)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(d)+8))
	H = 1000000000
	I = base.I64_div_u_s(G, H)
	*(*int64)(unsafe.Add(a, uint32(c))) = I
	Y = base.I32_div_u_s(base.I32_wrap_i64(G-I*H), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(Y)
	goto u
l:
	C = 9365728
	if k != 0 {
		g = C
		goto e
	}
	if l == 0 {
		g = C
		goto e
	}
	goto m
n:
	D = 9365472
	aK = base.I64_rem_s(o, int64(100))
	if aK != 0 {
		h = D
		goto f
	}
	aL = base.I64_rem_s(o, int64(400))
	if aL == 0 {
		h = D
		goto f
	}
	goto o
p:
	E = 9365728
	if q != 0 {
		i = E
		goto g
	}
	if r == 0 {
		i = E
		goto g
	}
	goto q
r:
	F = 8640633
	goto s
}
func Fn214(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, d, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, e, Q, R, S, f, g, T, U int32
	var V, W, X, Y, Z, aa, ab, h int64
	_, _, _, _, _, _, _, _, _, _, _ = k, q, t, w, z, C, F, I, N, Q, T
	i = m.G0
	b = i - 16
	m.G0 = b
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if j == 1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(V)
	q = Fn11292(m, l1, 8415594, 1, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(W)
	t = Fn11292(m, l1, 8701568, 1, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(X)
	w = Fn11292(m, l1, 8961760, 1, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(Y)
	z = Fn11292(m, l1, 8744695, 1, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(Z)
	C = Fn11292(m, l1, 8733408, 1, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int64)(unsafe.Add(a, uint32(E)+40))
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(aa)
	F = Fn11292(m, l1, 8580241, 1, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int64)(unsafe.Add(a, uint32(H)+48))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_div(base.F64_convert_i64_s(ab), float64(1e+06))
	I = Fn11292(m, l1, 8772134, 1, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	N = Fn11292(m, l1, 8448866, 6, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int64)(unsafe.Add(a, uint32(P)+72))
	if h != -9999999 {
		goto c
	}
	e = 2
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	Q = Fn11292(m, l1, 8497203, 4, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if S != 0 {
		goto e
	}
	f = 2
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	g = 8754455
g:
	T = Fn11292(m, l1, g, 11, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.G0 = b + 16
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = Fn11292(m, l1, 8754455, 11, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	d = 262
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	g = 8754543
	goto g
a:
	return
h:
	d = 6
	goto i
c:
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(h)
	e = 4
	goto d
e:
	f = 3
	goto f
}
func Fn388(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, i, w, e, x, y, j, k, z, A, f, l, n, B int32
	var C, c, D, o, E, F, G, H, d, I, p, J, K, L, N, O int32
	var q, P, Q, r, g, R, h, S int32
	var s, T, t int64
	_ = Q
	u = m.G0
	b = u - 80
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if v != 1 {
		goto g
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 1 {
		goto h
	}
	k = l0 + 48
	z = Fn9627(m, k, b+32, b+12, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto i
	}
	l = 9
j:
	if f != 0 {
		goto k
	}
	n = 13
l:
	Fn9525(m, l, 1, f, n, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	m.G0 = b + 80
	return
g:
	i = 1
	Fn9524(m, i, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 0
	Fn9525(m, 1, e, e, e, e)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto e
	}
a:
	return
d:
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	if C != 0 {
		goto m
	}
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if N == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[3])) = O
	T = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, _consts[4])) = T
	t = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, _consts[2])) = t
	if base.I32_wrap_i64(t) == 25637016 {
		goto o
	}
p:
	g = *(*int32)(unsafe.Add(a, _consts[5]))
	if g != 0 {
		goto q
	}
r:
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	if h == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = S + 1
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto e
h:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	goto d
i:
	l = 11
	goto j
k:
	n = 0
	goto l
m:
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	if c == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	o = D - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o == 0 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if F&-1008 != 0 {
		goto b
	}
	Fn11207(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	Fn9622(m, 25526252)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	if d == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	p = I - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p == 0 {
		goto t
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K&-1008 != 0 {
		goto c
	}
	Fn11207(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	s = 0
	*(*int64)(unsafe.Add(a, _consts[4])) = s
	*(*int64)(unsafe.Add(a, _consts[2])) = s
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	goto n
s:
	Fn11591(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
t:
	Fn11591(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
o:
	q = Fn9469(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 25526252
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryCopy(m, q, r, int32(156))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = q
	goto p
q:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = R + 1
	goto r
}
func Fn714(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, p int64
	var q, b, e, r, s, t, u, v, j, w, x, y, z, c, A, B int32
	var C, D, E, f, F, G, H, k, I, l, n, g, J, h, K, o int32
	var L, N, O int32
	d = 0
	q = m.G0
	b = q - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 92
	s = Fn9560(m, r, 9098820, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e-72))))
	if u == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if y == 0 {
		goto d
	}
	c = Fn9493(m, 1, 32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e - 36
	B = *(*int32)(unsafe.Add(a, uint32(e-68)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+92))
	D = Fn20112(m, B, C+16, c, 367)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto e
	}
	Fn9438(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn9622(m, b+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 96
	return
a:
	return
c:
	Fn9622(m, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	Fn11869(m, j, 8915167, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
d:
	Fn9622(m, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if F&64 == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	i = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	p = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
	H = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	if base.I32_wrap_i64(i) == 25637016 {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g != 0 {
		goto j
	}
k:
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if h != 0 {
		goto l
	}
m:
	o = e - 60
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
	goto g
h:
	k = Fn9469(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = c + 8
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	base.MemoryCopy(m, k, n, int32(156))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	goto i
j:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
	goto k
l:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K + 1
	goto m
}
func Fn729(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, F, p, i, q, r, s, t, u, v, G, w, x, y, z int32
	var H, h, I, J, A, K, j, L, B, N, O, P, Q, b, k, C int32
	var R, S, c, d, e, T, D, U, V, W, l, f, g, X, E, Y int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(n) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = 0
	if n == q {
		h = q
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 3 {
		h = 1
		goto b
	}
	s = 2
	if r == s {
		goto e
	}
	t = 1
	u = l0 + 48
	v = Fn9545(m, u, t)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if v != 2 {
		goto f
	}
	w = u
	x = 9
	y = t
	z = s
g:
	Fn9525(m, x, y, 0, z, w)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
b:
	I = *(*int32)(unsafe.Add(a, uint32(i-12)))
	if I != 0 {
		goto h
	}
i:
	A = 0
	Fn11869(m, A, 8915167, A)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
f:
	h = base.B2i32(v != 0)
	goto b
e:
	h = 0
	goto b
d:
	o = 1
	Fn9524(m, 0, o)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		p = 0
		w = p
		x = o
		y = p
		z = 0
		goto g
	}
a:
	return
j:
	j = i - 16
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if L == 0 {
		goto k
	}
	O = Fn730(m, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != -1 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
h:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i-8))))
	if J != 0 {
		goto j
	}
	goto i
k:
	B = 0
	Fn11869(m, B, 8915007, B)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return
n:
	b = *(*int32)(unsafe.Add(a, uint32(j)))
	if h != 0 {
		goto o
	}
	if b != 0 {
		goto p
	}
	l = 0
q:
	f = Fn27955(m, l)
	a = m.M
	g = Fn9485(m, f&-8+24)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	E = g + 16
	if f != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(f+E))) = uint8(Y)
	return
l:
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	if Q == 0 {
		goto n
	}
	goto m
o:
	k = 0
	if b == k {
		c = k
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if C == 0 {
		c = k
		goto c
	}
	R = Fn20037(m, b, C)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = R
c:
	d = Fn27955(m, c)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	D = e + 16
	if d != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(d+D))) = uint8(U)
	Fn19864(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return
t:
	base.MemoryCopy(m, D, c, d)
	goto u
p:
	W = *(*int32)(unsafe.Add(a, uint32(b)+200))
	l = W
	goto q
r:
	base.MemoryCopy(m, E, l, f)
	goto s
}
func Fn900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, T, U, e, u, v, w, c, f, g, h, i, V, j, k, x int32
	var y, z, l, W, A, B, n, C, o, D, b, d, E, X, Y, Z int32
	var F, G, aa, ab, ac, H, p, I, J, K, ad, ae, af, L, N, ag int32
	var q, r, O, P, Q, s, ah, R, S int32
	t = 0
	if l1 != 1 {
		goto a
	}
	if l3 != 1 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = T * U
	*(*int32)(unsafe.Add(a, uint32(l4))) = e
	if l5 == 2 {
		u = 10000
		v = base.I32_div_u_s(e, u)
		*(*int32)(unsafe.Add(a, uint32(l4)+4)) = v
		*(*int32)(unsafe.Add(a, uint32(l4))) = e - v*u
		return
	}
b:
	return
a:
	if l5 == 0 {
		goto c
	}
	w = l5 << 2
	if w == 0 {
		goto c
	}
	base.MemoryFill(m, l4, int32(0), w)
c:
	c = l5 - 1
	if l1 != 0 {
		goto f
	}
g:
	if c == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l4)))
	q = l4
	r = ag
	O = c
h:
	P = 10000
	Q = base.I32_div_u_s(r, P)
	*(*int32)(unsafe.Add(a, uint32(q))) = r - Q*P
	s = q + 4
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	R = ah + Q
	*(*int32)(unsafe.Add(a, uint32(s))) = R
	S = O - 1
	if S != 0 {
		q = s
		r = R
		O = S
		goto h
	}
	goto b
f:
	f = t
	g = t
	h = l4
i:
	if uint32(f) < 42 {
		n = f
		goto d
	}
	i = 0
	if c == i {
		n = i
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l4)))
	j = l4
	k = V
	x = c
j:
	y = 10000
	z = base.I32_div_u_s(k, y)
	*(*int32)(unsafe.Add(a, uint32(j))) = k - z*y
	l = j + 4
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	A = W + z
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	B = x - 1
	if B != 0 {
		j = l
		k = A
		x = B
		goto j
	}
	n = i
d:
	if l3 == 0 {
		goto e
	}
	C = g << 2
	o = l0 + C
	D = 0
	if l3 != 1 {
		goto k
	}
	I = D
l:
	J = I << 2
	K = J + (l4 + C)
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	ae = *(*int32)(unsafe.Add(a, uint32(l2+J)))
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + ae*af
e:
	L = 1
	N = g + L
	if N != l1 {
		f = n + L
		g = N
		h = h + 4
		goto i
	}
	goto g
k:
	b = h
	d = l2
	E = D
m:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b))) = X + Y*Z
	F = 4
	G = b + F
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	ab = *(*int32)(unsafe.Add(a, uint32(d+F)))
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + ab*ac
	H = 8
	p = E + 2
	if l3&-2 != p {
		b = b + H
		d = d + H
		E = p
		goto m
	}
	if l3&1 == 0 {
		goto e
	}
	I = p
	goto l
}
func Fn1043(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, c, t, F, f, G, g, b, H, I, h, J, u, K, l, n int32
	var v, w, x, i, y, j, z, L, o, N, O, P, p, Q, R, S int32
	var T, A, q, U, d, V, W, X, Y, B, r, k, Z, aa, ab, C int32
	var D, ac int32
	var ad, s, e float64
	E = m.G0
	c = E - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(t-3) <= 4294967293 {
		goto h
	}
	g = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[7]))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 8 {
		goto i
	}
	o = b
j:
	if o == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Fn9525(m, 3, 1, O+16, 0, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
h:
	Fn9524(m, 1, 2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = 0
	Fn9525(m, 1, f, f, f, f)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto b
	}
a:
	return
d:
	if t == 1 {
		goto l
	}
	p = l0 - -64
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Q == 5 {
		goto m
	}
	s = Fn9551(m, p, 2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if base.F64_eq(s, s) != 0 {
		e = s
		goto e
	}
	Fn9525(m, 9, 2, 0, 20, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
i:
	if b == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if h == b {
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if J&1 != 0 {
		goto n
	}
	x = h
o:
	i = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = base.B2i32(i == b)
	if i == b {
		j = y
		goto f
	}
	if i != 0 {
		x = i
		goto o
	}
	j = y
f:
	z = j
p:
	if z != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[7]))
	o = L
	goto j
n:
	u = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if u == 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+288))
	l = K
	n = u - 1
r:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	w = base.B2i32(v == b)
	if v == b {
		j = w
		goto f
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto r
	}
	j = w
	goto f
q:
	z = 0
	goto p
k:
	Fn9525(m, 9, 1, 0, 18, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
e:
	if base.F64_le(e, float64(2.147483647e+06))&base.F64_ge(e, float64(0)) == 0 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	q = *(*int32)(unsafe.Add(a, uint32(A-56)))
	U = m.G0
	d = U - 16
	m.G0 = d
	V = Fn21334(m, d+8, q, 17, d+4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if q == 0 {
		goto g
	}
	if V == 0 {
		goto g
	}
	X = Fn21647(m, q, base.I32_trunc_sat_f64_s(base.F64_mul(e, float64(1000))), c+12, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = X
g:
	B = d + 8
	r = int32(*(*uint16)(unsafe.Add(a, uint32(B)+4)))
	if r == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(B)))
	if k == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if Z != 764702 {
		goto c
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(k)+84)))
	if uint32(aa) < uint32(r) {
		goto c
	}
	ab = r - 1
	*(*uint16)(unsafe.Add(a, uint32(k)+84)) = uint16(ab)
c:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.G0 = d + 16
	if C != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	goto b
l:
	e = float64(1)
	goto e
m:
	ad = *(*float64)(unsafe.Add(a, uint32(p)))
	e = ad
	goto e
s:
	*(*int64)(unsafe.Add(a, uint32(c))) = 4701866097363707232
	Fn9533(m, 2, 8772111, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
t:
	D = 4
	*(*int32)(unsafe.Add(a, uint32(A-D))) = C
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	goto b
}
func Fn1222(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, l, I, Y, n, Z, aa, ab, ac, o, ad, p, f, ae, af, ag int32
	var q, ah, r, J, g, s, c, t, h, ai, aj, ak, al, am, an, u int32
	var v, w, x, K, i, j, ao, ap, aq, ar, as, at, y, z, L, au int32
	var N, O, P, b, k, d, e, av, Q, aw, ax, R, A, S, B, C int32
	var D, T, U, E, F, V, ay, az, G, aA, W, H int32
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch X - 3 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 14:
		goto f
	case 13:
		H = 0
		goto c
	case 15:
		goto g
	default:
	}
	l = 0
	if l1 == l {
		n = l
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I == 0 {
		n = l
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(I)+8))
	n = Y
d:
	if n != 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn1538(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn12449(m, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn12414(m, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	if l2 == 0 {
		goto i
	}
	G = 1
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	W = aA + G
	if W == 0 {
		H = G
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = W
	H = G
c:
	return H
f:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn12449(m, l1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l1 == o {
		goto j
	}
	if o == 0 {
		goto b
	}
	p = o
k:
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	if f == 0 {
		goto e
	}
	if l1 != f {
		p = f
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn365(m, af, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	q = Fn9475(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = l0
	r = 128
	J = 1
	g = q
l:
	s = J - 1
	c = g + s<<3
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if l1 == ai {
		goto m
	}
	w = t
	x = h
n:
	K = *(*int32)(unsafe.Add(a, uint32(x)+44))
	if K != 0 {
		goto o
	}
	N = w
	O = x
p:
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if P != 0 {
		goto q
	}
	U = r
	E = s
	F = g
r:
	if E != 0 {
		r = U
		J = E
		g = F
		goto l
	}
	V = F
s:
	Fn9438(m, V)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		goto b
	}
a:
	return 0
j:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ad
	goto e
m:
	if t == 0 {
		goto t
	}
	u = t
	v = h
u:
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = u
	w = u
	x = v
	goto n
t:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = Fn12404(m, h, aj, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	u = al
	v = an
	goto u
o:
	i = K
	j = w
v:
	ao = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if l1 == ao {
		goto w
	}
	z = j
x:
	L = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if L != 0 {
		i = L
		j = z
		goto v
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	N = z
	O = au
	goto p
w:
	if j == 0 {
		goto y
	}
	y = j
z:
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = y
	z = y
	goto x
y:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = Fn12404(m, ap, aq, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	y = as
	goto z
q:
	b = r
	k = P
	d = s
	e = g
A:
	av = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if av == 1 {
		goto B
	}
	B = b
	C = d
	D = e
C:
	T = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if T != 0 {
		b = B
		k = T
		d = C
		e = D
		goto A
	}
	U = B
	E = C
	F = D
	goto r
B:
	if b == d {
		goto D
	}
	R = b
	A = e
E:
	S = A + d<<3
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(S))) = k
	B = R
	C = d + 1
	D = A
	goto C
D:
	if 357913940 < uint32(b) {
		V = e
		goto s
	}
	Q = int32(uint32(b)>>1) + b
	aw = Fn9486(m, e, Q<<3)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	R = Q
	A = aw
	goto E
i:
	return 1
}
func Fn1324(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, d, k, H, al, am, I, an, e, J, b, f, i, K, ao int32
	var ap, aq, ar, L, as, at, au, av, N, O, aw, ax, ay, az, l, aA int32
	var aB, aC, g, aD, P, aE, aF, aG, Q, n, o, p, R, S, T, q int32
	var U, r, V, s, t, u, W, X, Y, v, Z, w, aa, x, y, z int32
	var ab, ac, ad, A, ae, B, af, aH, aI, ag, C, D, E, ah, ai, aj int32
	var F, ak, G, c int32
	var aJ, aK, aL int64
	h = 0
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if d == h {
		e = h
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if j == k {
		goto i
	}
	if k&1 != 0 {
		goto j
	}
	H = k
k:
	if H != 0 {
		e = h
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = Fn12625(m, al, j)
	a = m.M
	if am == 0 {
		e = h
		goto c
	}
	I = 1
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if an != 0 {
		e = I
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	e = I
c:
	J = e
l:
	if J == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = Fn27955(m, b)
	a = m.M
	switch f - 2 {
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
	case 5:
		goto r
	case 6:
		goto s
	default:
	}
b:
	return 0
i:
	J = 1
	goto l
j:
	H = 0
	goto k
a:
	return c
d:
	c = 1
	goto a
r:
	aL = *(*int64)(unsafe.Add(a, uint32(b)))
	if aL != 28268948331128674 {
		goto b
	}
	goto d
s:
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	aK = *(*int64)(unsafe.Add(a, uint32(b)))
	if aJ|(aK^8389765641417220450) != 0 {
		goto b
	}
	goto d
q:
	af = 1
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = *(*int32)(unsafe.Add(a, uint32(b+3)))
	if aH^1920298867|(aI^6644594) == 0 {
		c = af
		goto a
	}
	ag = f + 1
	C = 0
	if ag == C {
		G = C
		goto e
	}
	D = b
	E = 8687335
	ah = ag
t:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ai == aj {
		goto u
	}
	G = ai - aj
e:
	if G == 0 {
		c = af
		goto a
	}
	goto b
p:
	g = 1
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	P = b + 4
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if aD^1700949349|(aE^100) == 0 {
		c = g
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if aF^1970302569|(aG^116) == 0 {
		c = g
		goto a
	}
	Q = f + 1
	n = 0
	if Q == n {
		r = n
		goto f
	}
	o = b
	p = 8724017
	R = Q
v:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if S == T {
		goto w
	}
	r = S - T
f:
	if r == 0 {
		c = g
		goto a
	}
	V = f + 1
	s = 0
	if V == s {
		w = s
		goto g
	}
	t = b
	u = 8822255
	W = V
x:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if X == Y {
		goto y
	}
	w = X - Y
g:
	if w == 0 {
		c = g
		goto a
	}
	aa = f + 1
	x = 0
	if aa == x {
		B = x
		goto h
	}
	y = b
	z = 8699761
	ab = aa
z:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ac == ad {
		goto A
	}
	B = ac - ad
h:
	if B != 0 {
		goto b
	}
	c = g
	goto a
n:
	l = 1
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	if aA == 7106403 {
		c = l
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	if aB == 6778217 {
		c = l
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if aC != 7496311 {
		goto b
	}
	c = l
	goto a
m:
	N = 1
	O = b + 2
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if aw|(ax^29282) == 0 {
		c = N
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if ay|(az^29288) != 0 {
		goto b
	}
	c = N
	goto a
o:
	i = 1
	K = b + 4
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if ao|(ap^1634038369) == 0 {
		c = i
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if aq|(ar^1702060386) == 0 {
		c = i
		goto a
	}
	L = b + 4
	as = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if as|(at^1802398060) == 0 {
		c = i
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if au|(av^1635018093) != 0 {
		goto b
	}
	c = i
	goto a
w:
	q = 1
	U = R - q
	if U != 0 {
		o = o + q
		p = p + q
		R = U
		goto v
	}
	r = n
	goto f
y:
	v = 1
	Z = W - v
	if Z != 0 {
		t = t + v
		u = u + v
		W = Z
		goto x
	}
	w = s
	goto g
A:
	A = 1
	ae = ab - A
	if ae != 0 {
		y = y + A
		z = z + A
		ab = ae
		goto z
	}
	B = x
	goto h
u:
	F = 1
	ak = ah - F
	if ak != 0 {
		D = D + F
		E = E + F
		ah = ak
		goto t
	}
	G = C
	goto e
}
func Fn1417(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, ah, o, z, ai, A, aj, r, B, C, D, ak, E, F, G, H int32
	var al, am, c, s, I, an, ao, ap, h, J, aq, ar, K, b, p, g int32
	var as, L, N, at, au, O, P, av, Q, R, i, S, aw, ax, ay, az int32
	var T, d, U, aA, aB, aC, V, aD, aE, aF, aG, aH, W, X, aI, Y int32
	var t, u, aJ, v, aK, Z, e, f, j, k, aL, aa, aM, aN, ab, q int32
	var aO, ac, w, ad, ae, af, aP, x, l, n, aQ, ag, aR int32
	y = 0
	ah = m.G0
	o = ah - 16
	m.G0 = o
	z = 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ai != z {
		goto l
	}
	r = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 6 {
		goto m
	}
	C = 1
	if B == C {
		c = 0
		goto f
	}
	D = Fn9542(m, r, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if D != 0 {
		c = D
		goto f
	}
	E = 9
	F = r
	G = C
	H = 5
n:
	Fn9525(m, E, G, 0, H, F)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
a:
	m.G0 = o + 16
	return
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(s-16)))
	if I == 0 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(s-12)))
	if J == 0 {
		goto g
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(J)+24)))
	if aq != 2 {
		goto g
	}
	if c != 0 {
		goto p
	}
	b = 0
q:
	p = 0
	g = h
h:
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch as - 1 {
	case 0:
		goto r
	default:
	case 8, 12:
		goto s
	case 10, 13:
		e = p
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if v == 0 {
		e = p
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aK == 1 {
		g = v
		goto h
	}
	e = p
c:
	f = e
e:
	if f == 0 {
		goto a
	}
	j = Fn27955(m, f)
	a = m.M
	k = Fn9485(m, j&-8+24)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	aa = k + 16
	if j != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(j+aa))) = uint8(aM)
	goto a
m:
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	c = am
	goto f
l:
	A = 1
	Fn9524(m, A, A)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		E = z
		F = y
		G = y
		H = 0
		goto n
	}
b:
	return
o:
	an = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	Fn11869(m, 0, 9034556, o)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto a
g:
	aN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	switch aN - 9 {
	case 0, 4:
		goto v
	default:
		ad = h
	}
w:
	if c != 0 {
		goto x
	}
	ae = 0
y:
	af = Fn12479(m, ad, ae)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if af == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if x == 0 {
		goto a
	}
	l = Fn27955(m, x)
	a = m.M
	n = Fn9485(m, l&-8+24)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	ag = n + 16
	if l != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(l+ag))) = uint8(aR)
	goto a
p:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ar != 0 {
		goto B
	}
	K = 0
C:
	b = K
	goto q
B:
	K = c
	goto C
s:
	Z = Fn12466(m, g)
	a = m.M
	if Z != 0 {
		g = Z
		goto h
	}
	e = p
	goto c
r:
	if b == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if L == 3 {
		goto D
	}
	O = L
E:
	if O != 5 {
		goto i
	}
	P = 5
	av = Fn11669(m, b+16, P, 8527451, P)
	a = m.M
	if av == 0 {
		f = 9212347
		goto e
	}
i:
	Q = b + 16
	if b != 0 {
		goto F
	}
	R = 0
G:
	i = g
H:
	S = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if S == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(S)+12))
	ax = Fn12625(m, aw, R)
	a = m.M
	if ax == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)+36))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	f = az
	goto e
D:
	N = 3
	at = Fn11669(m, b+16, N, 8708488, N)
	a = m.M
	if at != 0 {
		au = *(*int32)(unsafe.Add(a, uint32(b)+12))
		O = au
		goto E
	}
	f = 8873668
	goto e
F:
	R = Q
	goto G
I:
	e = t
	goto c
j:
	T = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if T != 0 {
		goto J
	}
K:
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if u == t {
		e = t
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if aJ == 1 {
		i = u
		goto H
	}
	goto I
J:
	d = T
L:
	U = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if U == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, _consts[9]))
	aB = Fn1351(m, U, aA)
	a = m.M
	if aB == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+36))
	V = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if b != 0 {
		goto M
	}
	if V != 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aH = Fn12625(m, aG, 8527451)
	a = m.M
	if aH == 0 {
		goto d
	}
N:
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if W != 0 {
		goto O
	}
P:
	f = 0
	goto e
d:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if Y != 0 {
		d = Y
		goto L
	}
	goto K
M:
	aD = Fn12625(m, V, 8527451)
	a = m.M
	if aD == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = Fn12625(m, aE, Q)
	a = m.M
	if aF != 0 {
		goto N
	}
	goto d
O:
	X = *(*int32)(unsafe.Add(a, uint32(W)+40))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aI != 0 {
		e = X
		goto c
	}
	goto P
t:
	base.MemoryCopy(m, aa, f, j)
	goto u
v:
	if h == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ab == 0 {
		goto k
	}
	q = ab
Q:
	aO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aO == 1 {
		goto R
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if ac != 0 {
		q = ac
		goto Q
	}
k:
	w = 0
S:
	if w == 0 {
		goto a
	}
	ad = w
	goto w
R:
	w = q
	goto S
x:
	ae = c + 16
	goto y
z:
	base.MemoryCopy(m, ag, x, l)
	goto A
}
func Fn1489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, d, p, j, g, q, k, r, e, l, s, t, u, h, v int32
	var w, x, y, z, c, A, B, n, i, C, f, D, E, F int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if o == 11 {
		goto h
	}
	if l1 == l3 {
		goto i
	}
	c = l3
j:
	Fn12449(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = c
	i = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if i != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if C != c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = l1
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l2
	f = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if f == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if D != 14 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = l1
	return
h:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l3 == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l3
	g = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if g != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = d
	q = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if q != l3 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = k
q:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l2
	if e == r {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if l != 0 {
		e = l
		goto q
	}
f:
	if l0 != 0 {
		goto r
	}
s:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	Fn1547(m, t, b, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
t:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if h == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v != 14 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = b
c:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = 0
	return
n:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2)+12)) = b
		*(*int32)(unsafe.Add(a, uint32(l2)+16)) = d
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = d
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = b
	goto p
r:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if s == 2 {
		goto t
	}
	goto s
a:
	return
u:
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[x].(func(*base.Module, int32))(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
i:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	c = z
	goto j
k:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if B == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2)+12)) = l1
		*(*int32)(unsafe.Add(a, uint32(l2)+16)) = l1
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = l1
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = l1
	goto m
e:
	if l0 != 0 {
		goto v
	}
g:
	Fn1546(m, f, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
w:
	return
v:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if E == 2 {
		goto w
	}
	goto g
	goto g
}
func Fn1520(m *base.Module, l0 int32) {
	a := m.M
	var x, y, i, b, d, z, j, k, A, B, C, D, l, n, f, E int32
	var o, F, G, p, q, g, H, r, I, c, s, J, t, K, L, h int32
	var N, O, u, P, e, Q, v, w, R, S, T, U, V, W, X, Y int32
	var Z, aa int32
	_ = X
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < 0 {
		goto h
	}
	i = l0 - 16
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if b != 0 {
		goto i
	}
j:
	X = Fn395(m, i)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn11595(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = m.G0
	m.G0 = aa + 32
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = z - 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	k = d + 16
	if j == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if B&-1008 != 0 {
		goto f
	}
	Fn11207(m, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
f:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if D != 1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l-12)))
	if n&64 != 0 {
		goto b
	}
	f = l - 16
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	o = E - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		goto b
	}
	if n&128 != 0 {
		goto l
	}
	Fn9438(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if G != 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p-12)))
	if q&64 != 0 {
		goto c
	}
	g = p - 16
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	r = H - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	if r != 0 {
		goto c
	}
	if q&128 != 0 {
		goto m
	}
	Fn9438(m, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s&64 != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	t = J - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto d
	}
	if s&128 != 0 {
		goto n
	}
	Fn9438(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	if L != 1 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if N&64 != 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	u = O - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	if u != 0 {
		goto g
	}
	Fn11314(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	v = Q - 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = v
	w = e + 16
	if v == 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if S&-1008 != 0 {
		goto e
	}
	Fn11207(m, w)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn12153(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto j
k:
	Fn11591(m, k)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto f
	}
a:
	return
l:
	Fn27978(m, f)
	a = m.M
	goto b
m:
	Fn27978(m, g)
	a = m.M
	goto c
n:
	Fn27978(m, c)
	a = m.M
	goto d
o:
	Fn11591(m, w)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, n, D, E, F, b, G, H, o, f, I, J, K, L, p, g int32
	var q, c, i, d, N, O, P, Q, R, e, S, r, T, s, t, u int32
	var v, j, w, x, U, V, y, z, k, W, A, X, B, C, Y, Z int32
	var h int32
	_, _ = E, K
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l == 14 {
		goto h
	}
	if l0 != 0 {
		goto i
	}
	if l == 1 {
		goto j
	}
	B = l3
k:
	if l3 != 0 {
		goto l
	}
	C = B
m:
	Y = Fn12463(m, l1, l2, C)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = Y
b:
	return h
h:
	n = Fn12458(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn12438(m, n, l2)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		return n
	}
a:
	return 0
i:
	b = Fn1558(m, l0, l1, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if l3 == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch H - 1 {
	case 0, 10:
		g = l2
		goto d
	default:
	case 8, 12:
		goto n
	}
c:
	if b == 0 {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+32))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if U == V {
		h = b
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 13 < uint32(y) {
		goto e
	}
	if int32(1)<<(uint(y)%32)&10752 == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z == 0 {
		h = b
		goto b
	}
	k = z
p:
	Fn1355(m, l0, k)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if A != 0 {
		k = A
		goto p
	}
	h = b
	goto b
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if q == 0 {
		goto c
	}
	c = b
	i = q
f:
	d = i
q:
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch N - 1 {
	case 0:
		goto r
	default:
	case 13:
		goto g
	}
	Q = Fn12463(m, d, g, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = Q
s:
	if e != 0 {
		goto t
	}
u:
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if T != 1 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s != 0 {
		c = e
		i = s
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if t != 0 {
		d = t
		goto q
	}
	u = d
	v = c
v:
	j = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if j == l1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	x = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if x == 0 {
		u = j
		v = w
		goto v
	}
	c = w
	i = x
	goto f
n:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if o == 0 {
		g = b
		goto d
	}
	f = Fn12458(m, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if f == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	K = Fn12438(m, f, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	g = b
	goto d
w:
	Fn12410(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return 0
r:
	O = Fn1558(m, l0, d, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = O
	goto s
t:
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if S == 0 {
		goto x
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = e
y:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	goto u
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	goto y
o:
	return 0
e:
	Fn1355(m, l0, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return b
j:
	B = 2
	goto k
l:
	C = l3
	goto m
}
func Fn1557(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, h, l, i, t, c, d, u, o, v, w, x, n, e, f, y int32
	var p, z, j, A, b, g, B, q, C, D, E, F, k, G, r, H int32
	var I, J, K int32
	s = m.G0
	h = s - 16
	m.G0 = h
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l) <= 8 {
		goto e
	}
f:
	i = Fn12456(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if i == 0 {
		goto c
	}
	c = Fn27955(m, i)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	o = d + 16
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(o+c))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[w].(func(*base.Module, int32))(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = h + 16
	return
c:
	if l2 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	K = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	goto b
j:
	j = Fn398(m, l0, h+15)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = Fn27955(m, j)
	a = m.M
	if 2 <= uint32(b) {
		goto k
	}
	if b == 0 {
		goto l
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	F = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[12])))
	k = F
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	G = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if G&64 != 0 {
		goto m
	}
	r = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+15)))
	if H != 1 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	m.T0[I].(func(*base.Module, int32))(m, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
o:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if n == 0 {
		goto c
	}
	e = Fn27955(m, n)
	a = m.M
	f = Fn9485(m, e&-8+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	p = f + 16
	if e != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(p+e))) = uint8(z)
	goto b
e:
	if int32(1)<<(uint(l)%32)&408 != 0 {
		goto o
	}
	if l == 2 {
		goto j
	}
	goto f
a:
	return
g:
	base.MemoryCopy(m, o, i, c)
	goto h
p:
	base.MemoryCopy(m, p, n, e)
	goto q
k:
	g = Fn9488(m, b, 1, 24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	q = g + 16
	if b != 0 {
		goto r
	}
s:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(b+q))) = uint8(C)
	k = g
	goto d
r:
	base.MemoryCopy(m, q, j, b)
	goto s
l:
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	k = D
	goto d
m:
	r = 6
	goto n
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
}
func Fn1703(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, z, A, p, B, C, f, q, D, r, E, F, g, s, t, h int32
	var u, G, i, v, w, d, j, H, I, e, k, J, x, K, L, l int32
	var y, N, b int32
	var n float32
	var o float64
	c = 0
	switch l1 - 1 {
	case 0:
		goto c
	default:
		b = c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 7:
		goto h
	case 8:
		goto i
	case 9:
		goto j
	case 10:
		goto k
	case 11:
		goto l
	}
a:
	return b
l:
	o = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_ge(o, float64(0)) == 0 {
		b = c
		goto a
	}
	if base.F64_gt(o, float64(4.294967295e+09)) != 0 {
		goto m
	}
	b = base.I32_trunc_sat_f64_u(o)
	goto a
k:
	n = *(*float32)(unsafe.Add(a, uint32(l0)))
	if base.F32_ge(n, float32(0)) == 0 {
		b = c
		goto a
	}
	if base.F32_gt(n, float32(4.2949673e+09)) != 0 {
		goto n
	}
	return base.I32_trunc_sat_f32_u(n)
i:
	if l2 != 0 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	return N
h:
	x = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.B2i32(l2 != x)))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.B2i32(l2 == x)))))
	return K | L<<8
j:
	if l2 != 0 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = H
	k = I
q:
	if e == 0 {
		b = c
		goto a
	}
	if k != -2147483648 {
		goto b
	}
	if e != -1 {
		goto b
	}
	return 2147483647
f:
	if l2 == 0 {
		goto r
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = 8
	t = int32(uint32((g^base.I32_rotr(g, int32(16)))&-16711936)>>(uint(s)%32)) ^ base.I32_rotr(g, s)
	if t == 0 {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = 8
	G = base.I32_div_u_s(int32(uint32((h^base.I32_rotr(h, int32(16)))&-16711936)>>(uint(u)%32))^base.I32_rotr(h, u), t)
	return G
e:
	if l2 != 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	return D
d:
	p = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.B2i32(l2 != p)))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.B2i32(l2 == p)))))
	return B | C<<8
c:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	return A
g:
	z = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	return z
s:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = 8
	return int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(q)%32)) ^ base.I32_rotr(f, q)
r:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r == 0 {
		b = c
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = base.I32_div_u_s(E, r)
	return F
p:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = 16
	w = -16711936
	d = 8
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = int32(uint32((i^base.I32_rotr(i, v))&w)>>(uint(d)%32)) ^ base.I32_rotr(i, d)
	k = int32(uint32((j^base.I32_rotr(j, v))&w)>>(uint(d)%32)) ^ base.I32_rotr(j, d)
	goto q
b:
	J = base.I32_div_s(k, e)
	return J
o:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = 8
	return int32(uint32((l^base.I32_rotr(l, int32(16)))&-16711936)>>(uint(y)%32)) ^ base.I32_rotr(l, y)
n:
	return -1
m:
	return -1
}
func Fn2343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, b, C, e, f, n, o, D, h, p, E, F, q, G, r, s int32
	var H, t, i, I, J, K, L, d, g, u, v, N, j, w, O, P int32
	var x, Q, y, z, k, R, A, S, T, U, l, V, W, c int32
	B = m.G0
	b = B - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	if l1 != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = 128
	g = L
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if g != 0 {
		goto f
	}
	j = d
g:
	w = 8
	O = Fn11736(m, l0, j, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if j == -1 {
		c = w
		goto a
	}
	if O == 0 {
		c = w
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = x
	z = Q
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + z + 16
	k = 0
	R = Fn27811(m, l3, k, k, b+4, b)
	a = m.M
	if R == k {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, _consts[13]))
	if U != 1 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(l)+12))
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = V + (d - W)
	d = d << 1
	g = l
	goto e
a:
	m.G0 = b + 16
	return c
k:
	c = 4
	goto a
l:
	c = 5
	goto a
d:
	if l2 == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = 128
	f = C
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if f != 0 {
		goto o
	}
	h = e
p:
	p = 8
	E = Fn11736(m, l0, h, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if h == -1 {
		c = p
		goto a
	}
	if E == 0 {
		c = p
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = q
	s = G
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + s + 16
	H = Fn27811(m, l3, b+12, b+8, b+4, b)
	a = m.M
	if H != -1 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[13]))
	if t == 1 {
		goto c
	}
	switch t - 25 {
	case 0:
		goto k
	default:
		c = 6
		goto a
	case 3:
		goto l
	}
m:
	c = 0
	goto a
r:
	c = 0
	goto a
o:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	o = n + e
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) < uint32(D) {
		r = f
		s = n
		goto q
	}
	h = o
	goto p
b:
	return 0
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(i)+12))
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = I + (e - J)
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if K != 0 {
		e = e << 1
		f = i
		goto n
	}
	goto r
f:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	v = u + d
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(v) < uint32(N) {
		y = g
		z = u
		goto h
	}
	j = v
	goto g
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(A)+12))
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = S + (d - T)
	c = 0
	goto a
j:
	c = 6
	goto a
}
func Fn2385(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, C, e, f, l, h, D, i, n, j, k, E, o, F, p int32
	var d, g, G, H, I, J, q, K, L, r, N, O, s, P, Q, t int32
	var R, S, u, T, U, v, V, W, w, X, Y, x, Z, aa, c, y int32
	var ab, ac, z, ad, ae, b, af int32
	_, _, _, _, _, _, _, _, _, _ = K, N, P, R, T, V, X, Z, ab, ad
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < 0 {
		goto d
	}
	Fn11406(m, l1, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = 9063353
	f = 0
	Fn27733(m)
	a = m.M
	l = Fn27947(m, e, 61)
	a = m.M
	if e == l {
		goto e
	}
	h = l - e
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[14]))))
	if D != 0 {
		d = f
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[15]))
	if i == 0 {
		d = f
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if n == 0 {
		d = f
		goto b
	}
	j = n
	k = i + 4
f:
	E = Fn27958(m, e, j, h)
	a = m.M
	if E == 0 {
		goto g
	}
h:
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	if p != 0 {
		j = p
		k = k + 4
		goto f
	}
	d = f
b:
	g = d
i:
	if g == 0 {
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if G == 48 {
		goto j
	}
k:
	Fn26494(m, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn27779(m, J)
	a = m.M
	q = *(*int32)(unsafe.Add(a, _consts[17]))
	if q != 0 {
		goto l
	}
m:
	r = *(*int32)(unsafe.Add(a, _consts[18]))
	if r != 0 {
		goto n
	}
o:
	s = *(*int32)(unsafe.Add(a, _consts[19]))
	if s != 0 {
		goto p
	}
q:
	t = *(*int32)(unsafe.Add(a, _consts[20]))
	if t != 0 {
		goto r
	}
s:
	u = *(*int32)(unsafe.Add(a, _consts[21]))
	if u != 0 {
		goto t
	}
u:
	v = *(*int32)(unsafe.Add(a, _consts[22]))
	if v != 0 {
		goto v
	}
w:
	w = *(*int32)(unsafe.Add(a, _consts[23]))
	if w != 0 {
		goto x
	}
y:
	x = *(*int32)(unsafe.Add(a, _consts[24]))
	if x != 0 {
		goto z
	}
A:
	c = -112
B:
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	if y != 0 {
		goto C
	}
D:
	if c != 0 {
		goto E
	}
	b = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = b
	*(*int32)(unsafe.Add(a, _consts[27])) = b
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	*(*int32)(unsafe.Add(a, _consts[29])) = b
	*(*int32)(unsafe.Add(a, _consts[30])) = -1
	*(*int32)(unsafe.Add(a, _consts[31])) = b
	*(*int32)(unsafe.Add(a, _consts[32])) = b
	*(*int32)(unsafe.Add(a, _consts[33])) = b
	*(*int32)(unsafe.Add(a, _consts[34])) = b
c:
	af = m.G0
	m.G0 = af + 32
	return 0
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	g = 0
	goto i
F:
	d = o + 1
	goto b
g:
	o = j + h
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if F == 61 {
		goto F
	}
	goto h
j:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if H == 0 {
		goto c
	}
	goto k
l:
	K = m.T0[q].(func(*base.Module) int32)(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 0
	goto m
n:
	N = m.T0[r].(func(*base.Module) int32)(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 0
	goto o
p:
	P = m.T0[s].(func(*base.Module) int32)(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = 0
	goto q
r:
	R = m.T0[t].(func(*base.Module) int32)(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = 0
	goto s
t:
	T = m.T0[u].(func(*base.Module) int32)(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = 0
	goto u
v:
	V = m.T0[v].(func(*base.Module) int32)(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = 0
	goto w
x:
	X = m.T0[w].(func(*base.Module) int32)(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = 0
	goto y
z:
	Z = m.T0[x].(func(*base.Module) int32)(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = 0
	goto A
C:
	ab = m.T0[y].(func(*base.Module) int32)(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = 0
	goto D
E:
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	if z != 0 {
		goto G
	}
H:
	c = c + 8
	goto B
G:
	ad = m.T0[z].(func(*base.Module) int32)(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = 0
	goto H
}
func Fn2468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, g, f, u, C, v, D, E, b, F, G, H, I, J, K, L int32
	var N, w, h, O, x, y, i, P, q, Q, d, R, S, T, U, V int32
	var W, X, Y, z, j, Z, aa, r, s, ab, c, ac, ad, ae, af, ag int32
	var ah, ai, aj, A, k, ak, l, al, am, t, an, ao, ap, e, aq, ar int32
	var as, at, au, av, aw, ax, B, n, ay, az, o int32
	p = 0
	g = m.G0
	f = g + -64
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = p
	if l1 != 0 {
		goto i
	}
	u = p
j:
	if u == 0 {
		goto k
	}
	v = 0
	D = Fn26136(m, l1, v, v, l2, l3, g+-4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if b <= 0 {
		goto g
	}
	if b == 15 {
		goto g
	}
	if uint32(b) <= 31 {
		goto l
	}
	if uint32(b+128) <= 8 {
		goto m
	}
	if uint32(b-65536) <= 34 {
		goto n
	}
	if uint32(b-65792) <= 32 {
		goto o
	}
	if uint32(b-66048) <= 13 {
		goto p
	}
	if uint32(b-66304) <= 21 {
		goto q
	}
	if uint32(b-66560) <= 8 {
		goto r
	}
	if b&-2 == 66816 {
		goto s
	}
	w = 9005711
t:
	h = w
b:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	Fn2451(m, l4, b, 8576972, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = p
f:
	m.G0 = f - -64
	return o
i:
	u = l0
	goto j
k:
	Fn2451(m, l4, 27, 8894129, 0)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		o = p
		goto f
	}
a:
	return 0
g:
	x = 2
	y = D + 1
	i = Fn9499(m, x, y, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if i == 0 {
		o = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = 0
	q = Fn26136(m, l1, i, y, l2, l3, g+-4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if 0 < d {
		goto u
	}
	r = 0
	*(*uint16)(unsafe.Add(a, uint32(i+q<<1))) = uint16(r)
	s = Fn26131(m, l0, r, r, i, q, g+-4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if c <= 0 {
		goto h
	}
	if c == 15 {
		goto h
	}
	if uint32(c) <= 31 {
		goto v
	}
	if uint32(c+128) <= 8 {
		goto w
	}
	if uint32(c-65536) <= 34 {
		goto x
	}
	if uint32(c-65792) <= 32 {
		goto y
	}
	if uint32(c-66048) <= 13 {
		goto z
	}
	if uint32(c-66304) <= 21 {
		goto A
	}
	if uint32(c-66560) <= 8 {
		goto B
	}
	if c&-2 == 66816 {
		goto C
	}
	A = 9005711
D:
	k = A
c:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	Fn2451(m, l4, c, 8576972, g+-48)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
E:
	Fn9438(m, i)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	o = 0
	goto f
l:
	F = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[36])))
	h = F
	goto b
m:
	G = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[37])))
	h = G
	goto b
n:
	H = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[38])))
	h = H
	goto b
o:
	I = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[39])))
	h = I
	goto b
p:
	J = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[40])))
	h = J
	goto b
q:
	K = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[41])))
	h = K
	goto b
r:
	L = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[42])))
	h = L
	goto b
s:
	N = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[43])))
	w = N
	goto t
u:
	if uint32(d) <= 31 {
		goto F
	}
	if uint32(d+128) <= 8 {
		goto G
	}
	if uint32(d-65536) <= 34 {
		goto H
	}
	if uint32(d-65792) <= 32 {
		goto I
	}
	if uint32(d-66048) <= 13 {
		goto J
	}
	if uint32(d-66304) <= 21 {
		goto K
	}
	if uint32(d-66560) <= 8 {
		goto L
	}
	if d&-2 == 66816 {
		goto M
	}
	z = 9005711
N:
	j = z
d:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = d
	Fn2451(m, l4, d, 8576972, g+-16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn9438(m, i)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	o = p
	goto f
F:
	R = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[36])))
	j = R
	goto d
G:
	S = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[37])))
	j = S
	goto d
H:
	T = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[38])))
	j = T
	goto d
I:
	U = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[39])))
	j = U
	goto d
J:
	V = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[40])))
	j = V
	goto d
K:
	W = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[41])))
	j = W
	goto d
L:
	X = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[42])))
	j = X
	goto d
M:
	Y = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[43])))
	z = Y
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = s
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = t
	an = Fn26131(m, l0, l+16, s+1, i, q, g+-4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = an
	Fn9438(m, i)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if e <= 0 {
		goto P
	}
	if uint32(e) <= 31 {
		goto Q
	}
	if uint32(e+128) <= 8 {
		goto R
	}
	if uint32(e-65536) <= 34 {
		goto S
	}
	if uint32(e-65792) <= 32 {
		goto T
	}
	if uint32(e-66048) <= 13 {
		goto U
	}
	if uint32(e-66304) <= 21 {
		goto V
	}
	if uint32(e-66560) <= 8 {
		goto W
	}
	if e&-2 == 66816 {
		goto X
	}
	B = 9005711
Y:
	n = B
e:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = e
	Fn2451(m, l4, e, 8576972, g+-32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn9438(m, l)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	o = t
	goto f
h:
	l = Fn9497(m, s&-8+24)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if l != 0 {
		goto O
	}
	goto E
v:
	ac = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[36])))
	k = ac
	goto c
w:
	ad = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[37])))
	k = ad
	goto c
x:
	ae = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[38])))
	k = ae
	goto c
y:
	af = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[39])))
	k = af
	goto c
z:
	ag = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[40])))
	k = ag
	goto c
A:
	ah = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[41])))
	k = ah
	goto c
B:
	ai = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[42])))
	k = ai
	goto c
C:
	aj = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[43])))
	A = aj
	goto D
P:
	o = l
	goto f
Q:
	aq = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[36])))
	n = aq
	goto e
R:
	ar = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[37])))
	n = ar
	goto e
S:
	as = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[38])))
	n = as
	goto e
T:
	at = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[39])))
	n = at
	goto e
U:
	au = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[40])))
	n = au
	goto e
V:
	av = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[41])))
	n = av
	goto e
W:
	aw = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[42])))
	n = aw
	goto e
X:
	ax = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[43])))
	B = ax
	goto Y
}
func Fn2638(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, v, b, w, x, y, j, k, z, A, B, g, l, C, d, n int32
	var D, E, F, e, G, o, H, c, I, J, K, L, N, O, p, q int32
	var P, Q, R, S, T, U, V, r, s, W, X, f, Y, Z, aa, t int32
	var u, ab, ac, h float64
	i = 0
	u = float64(0)
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn2371(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if y == 8 {
		goto f
	}
	k = 0
g:
	z = Fn9561(m, x, k, 9066408, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = *(*int32)(unsafe.Add(a, uint32(B)))
	l = g - 16
	Fn2371(m, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if d == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	e = *(*int32)(unsafe.Add(a, uint32(F-8)))
	if e == 0 {
		goto i
	}
	c = g - 12
	if d == e {
		f = 1
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < I {
		f = 1
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if J&1 != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+124))
	m.T0[L].(func(*base.Module, int32, int32))(m, d, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < O {
		f = 1
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if p&20 == 4 {
		goto j
	}
	q = -12
k:
	P = q&p | 1
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q <= 0 {
		goto d
	}
	f = 1
c:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[45])) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < Z {
		goto l
	}
	if f != 0 {
		goto m
	}
	t = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
b:
	m.G0 = b + 32
	return
a:
	return
f:
	k = l0 + 16
	goto g
h:
	n = 0
	Fn11869(m, n, 8621991, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
i:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto o
	}
	o = 2
p:
	Fn9536(m, 0, o, 8893817, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
o:
	o = 1
	goto p
d:
	ab = *(*float64)(unsafe.Add(a, uint32(d)+128))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+140)))
	if R&1 == 0 {
		goto q
	}
r:
	ac = *(*float64)(unsafe.Add(a, uint32(e)+128))
	h = ac
e:
	f = base.F64_eq(h, ab)
	goto c
j:
	q = -10
	goto k
q:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+124))
	m.T0[T].(func(*base.Module, int32, int32))(m, e, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < V {
		h = u
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+140)))
	if r&20 == 4 {
		goto s
	}
	s = -12
t:
	W = s&r | 1
	*(*uint8)(unsafe.Add(a, uint32(e)+140)) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < X {
		h = u
		goto e
	}
	goto r
s:
	s = -10
	goto t
l:
	Fn2379(m, l, 8532713)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	t = 3
	goto n
}
func Fn3479(m *base.Module, l0 int32) {
	a := m.M
	var h, c, n, b, d, e, i, f, o, p, j, k, g, l, q, r int32
	var s, t, u int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if c == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	b = c - 1
	d = n + c<<2 - 4
d:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if p != 2 {
		goto a
	}
	j = e
f:
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	switch k - 89 {
	case 0:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 9, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 93, 94, 98, 99:
		goto h
	case 8:
		goto i
	case 12:
		goto j
	case 89:
		goto k
	case 90, 95, 97:
		goto l
	case 91, 96:
		goto m
	case 92:
		goto n
	case 100:
		goto o
	default:
	}
	switch k - 31 {
	case 0:
		goto p
	default:
	case 4:
		goto q
	case 10:
		goto r
	}
h:
	if b != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2608
c:
	return
a:
	b = b - 1
	d = d - 4
	goto d
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != 0 {
		goto s
	}
	f = e
t:
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o == 2 {
		j = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2608
	return
s:
	f = i
	goto t
j:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if u == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2618
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2616
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2608
	return
i:
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2615
	return
n:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if l == 0 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = *(*int32)(unsafe.Add(a, uint32(q+r*(l-1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = s
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2614
	return
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2613
	return
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2612
	return
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2611
	return
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2610
	return
m:
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2609
	return
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	return
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2617
	return
}
func Fn3584(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, x, y, e, h, i, z, j, A, B, k, C, D, E, F, c int32
	var f, l, n, G, o, H, I, p, J, K, L, N, d, g, q, r int32
	var O, s, P, Q, t, R, S, T, U, u, V, W, X, Y, Z, aa int32
	var v, ab, ac, w, ad, ae, af, ag, ah, ai int32
	var aj, ak, al int64
	_, _, _, _ = D, K, S, ah
	b = Fn2982(m, l0, 88)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
g:
	return 0
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e == 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h != 0 {
		goto i
	}
	k = e
j:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = Fn2991(m, b, l0, k, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if F == 0 {
		goto b
	}
c:
	c = b + 32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if f == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l != 0 {
		goto l
	}
	p = f
m:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	K = Fn2991(m, c, l0, p, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N == 0 {
		goto b
	}
d:
	d = b + 40
	g = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if g == 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q != 0 {
		goto o
	}
	t = g
p:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	S = Fn2991(m, d, l0, t, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U == 0 {
		goto b
	}
e:
	u = 12
	V = Fn3565(m, l1+u, b+u, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto b
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+48)))
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+50)))
	*(*uint8)(unsafe.Add(a, uint32(b)+50)) = uint8(Y)
	Z = Fn3567(m, l1, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto b
	}
	v = 68
	ab = Fn3568(m, l1+v, b+v, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto b
	}
	w = 76
	ad = Fn3568(m, l1+w, b+w, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		return b
	}
b:
	Fn3558(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ah = Fn2984(m, ag, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto g
h:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	goto c
i:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(i) <= uint32(z) {
		goto q
	}
	Fn2992(m, b, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = B
	goto j
q:
	j = i + 1
	if j == 0 {
		goto c
	}
	base.MemoryCopy(m, h, e, j)
	goto c
k:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ak
	goto d
l:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(n) <= uint32(G) {
		goto r
	}
	Fn2992(m, c, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = I
	goto m
r:
	o = n + 1
	if o == 0 {
		goto d
	}
	base.MemoryCopy(m, l, f, o)
	goto d
n:
	al = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(d))) = al
	goto e
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	O = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(r) <= uint32(O) {
		goto s
	}
	Fn2992(m, d, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	t = Q
	goto p
s:
	s = r + 1
	if s == 0 {
		goto e
	}
	base.MemoryCopy(m, q, g, s)
	goto e
}
func Fn3862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, g, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, c, s, h, b, R, d, e, S, T, U, V, F, W, i, j int32
	var G, H, I, J, K, L, t, X, Y, N, O, k, Z, l, n, o int32
	var p int32
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(f-g) < uint32(l1) {
		goto f
	}
	if l1 == 0 {
		o = g
		p = f
		goto b
	}
	C = g
	D = f
g:
	r = l0
	E = l1
	c = C
	s = D
h:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if b&-8 == 40 {
		goto i
	}
	if 160 <= uint32(b) {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
d:
	l = c + 1
	n = s
e:
	if h != 0 {
		r = r + 4
		E = h
		c = l
		s = n
		goto h
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
f:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = f - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto k
	}
	y = l1
l:
	z = y + w
	q = Fn9502(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = g
		p = f
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (g - Q) - A
	D = B + z
	goto g
k:
	y = x
	goto l
c:
	return
i:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(R)
	goto d
j:
	d = 22728848
	e = 3
m:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(d+4))))
	if b == U {
		goto p
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d+6))))
	if b == V {
		k = e
		goto a
	}
	F = e + 4
	if F != 99 {
		d = d + 8
		e = F
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	Fn3932(m, b, 2871, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto q
	}
	K = h
r:
	L = K + I
	t = Fn9502(m, G, H, L, 17)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - Y) - N
	n = O + L
	goto e
a:
	Z = k - 96
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(Z)
	goto d
p:
	k = e - 1
	goto a
o:
	k = e - 2
	goto a
n:
	k = e - 3
	goto a
q:
	K = J
	goto r
}
func Fn3896(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, d, i, c, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, e, f, av, aw, ax, b, ay int32
	_ = aw
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	c = -1
	switch i - 1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
c:
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == e {
		b = e
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aw = m.T0[f].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	b = e
a:
	ay = m.G0
	m.G0 = ay + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>12)&63)+uint32(_consts[47]))))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, ac, ad)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af < 0 {
		b = c
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&63)+uint32(_consts[47]))))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, ah, ai)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak < 0 {
		b = c
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d&63)+uint32(_consts[47]))))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, am, an)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if ap < 0 {
		b = c
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = m.T0[as].(func(*base.Module, int32, int32) int32)(m, 45, ar)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if at < 0 {
		b = c
		goto a
	}
	goto c
f:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>14)&63)+uint32(_consts[47]))))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, D, E)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G < 0 {
		b = c
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>8)&63)+uint32(_consts[47]))))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, I, J)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L < 0 {
		b = c
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>2)&63)+uint32(_consts[47]))))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, O, P)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R < 0 {
		b = c
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d<<4&48)+uint32(_consts[47]))))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = m.T0[V].(func(*base.Module, int32, int32) int32)(m, T, U)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W < 0 {
		b = c
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, 45, Y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if 0 <= aa {
		goto c
	}
	b = c
	goto a
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&63)+uint32(_consts[47]))))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, j, k)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n < 0 {
		b = c
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&63)+uint32(_consts[47]))))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, p, q)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s < 0 {
		b = c
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d<<2&60)+uint32(_consts[47]))))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, u, v)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x < 0 {
		b = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, 45, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if 0 <= B {
		goto c
	}
	b = c
	goto a
b:
	return 0
}
func Fn3924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, j, h, f, g, k, d, r, e, s, t, u, v, w, x, y int32
	var z, A, B, C, D, l, E, n, i, b, c, F, o, p, G, H int32
	var I, J, K, L int32
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch q - 2 {
	case 0, 3:
		f = 22736484
		g = l1
		goto g
	default:
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 5 < uint32(j) {
		h = l1
		goto c
	}
	if int32(1)<<(uint(j)%32)&44 == 0 {
		h = l1
		goto c
	}
	h = 22736484
c:
	f = l0
	g = h
g:
	if f == g {
		goto h
	}
i:
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 1 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	if e != 1 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b = u
a:
	if b == 0 {
		goto l
	}
	c = Fn9464(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 270582939649
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	if l2 != 0 {
		goto m
	}
	p = 2950
n:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[K].(func(*base.Module, int32))(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	return c
b:
	b = i
	goto a
h:
	k = 22736580
	if f == 22736608 {
		i = k
		goto b
	}
	if f == 22736484 {
		i = k
		goto b
	}
	goto i
j:
	r = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b = r
	goto a
e:
	v = *(*int32)(unsafe.Add(a, _consts[48]))
	if v != e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, _consts[49]))
	if w != d {
		goto f
	}
	b = 22054988
	goto a
k:
	s = *(*int32)(unsafe.Add(a, _consts[50]))
	if s != e {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[51]))
	if t != d {
		goto e
	}
	b = 22054960
	goto a
f:
	x = *(*int32)(unsafe.Add(a, _consts[52]))
	if x != e {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, _consts[53]))
	if y == d {
		b = 22736400
		goto a
	}
o:
	z = *(*int32)(unsafe.Add(a, _consts[54]))
	if z != e {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, _consts[55]))
	if A == d {
		b = 22722560
		goto a
	}
p:
	B = *(*int32)(unsafe.Add(a, _consts[56]))
	if B != e {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, _consts[57]))
	if C == d {
		b = 22722588
		goto a
	}
q:
	D = *(*int32)(unsafe.Add(a, _consts[58]))
	if D == d {
		goto r
	}
	l = 0
s:
	E = *(*int32)(unsafe.Add(a, _consts[59]))
	if E == e {
		goto t
	}
	n = 0
u:
	i = n
	goto b
r:
	l = 22736580
	goto s
t:
	n = l
	goto u
l:
	return 0
d:
	return 0
m:
	p = l2
	goto n
}
func Fn4130(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, t, u, v, d, f, w, x, y, z, A, B, C int32
	var g, D, E, F, G, c, H, I, h, J, K, i, L, N, e, O int32
	var P, j, k, Q, R, S, T, U, V, l, W, X, Y, Z, n, aa int32
	var ab, ac, ad, o, ae, af, ag, ah, p, ai, aj, ak, al, am, an int32
	q = m.G0
	b = q - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 68
	t = Fn9560(m, r, 9286860, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	f = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if f == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(z) <= 1 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if D == 0 {
		goto f
	}
	c = Fn9493(m, 1, 8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(h)+856))
	K = *(*int32)(unsafe.Add(a, uint32(J)+40))
	i = m.T0[K].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i == 0 {
		goto g
	}
	e = Fn9493(m, 1, 12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(P-8))) = e
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if j != 0 {
		goto h
	}
	Fn11863(m, 8192, 8910178, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
a:
	return
d:
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	Fn11869(m, 0, 8914978, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
e:
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
f:
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	Fn11869(m, 0, 8893983, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
g:
	Fn9438(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	R = *(*int32)(unsafe.Add(a, uint32(k)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, k, j, Q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 2
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if V&1 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(l)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+108))
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+116))
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+108))
	ag = m.T0[af].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+112))
	ak = m.T0[aj].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn4094(m, ac, ag, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4263(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, N, O, P, k, p, Q, q, R, S, T, b, U, V, r, s int32
	var W, t, X, Y, u, Z, aa, v, d, ab, l, w, ac, ad, ae, af int32
	var x, i, n, ag, y, ah, z, f, ai, aj, ak, al, am, j, an, c int32
	var ao, ap, A, B, aq, C, ar, as, D, at, au, E, e, av, o, F int32
	var aw, ax, ay, az, G, g, H, aA, aB, aC, aD, aE, I, aF, J, aG int32
	var aH, aI, K, h, aJ int32
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < 0 {
		goto k
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if O != 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if P&1 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[64]))
	if k == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if p == 0 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Q == 1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q)+24)))
	if R != 73 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)+16))
	switch S - 4 {
	case 0, 12:
		goto h
	default:
	}
b:
	*(*int64)(unsafe.Add(a, _consts[65])) = 0
	aG = *(*int32)(unsafe.Add(a, _consts[66]))
	aH = m.T0[aG].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	K = aH
l:
	h = K
c:
	aJ = m.G0
	m.G0 = aJ + 32
	return h
k:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	T = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if T != 0 {
		j = 0
		goto d
	}
	b = Fn4243(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if b != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, _consts[65])) = 0
	ak = *(*int32)(unsafe.Add(a, _consts[66]))
	al = m.T0[ak].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = al
	goto c
d:
	an = *(*int32)(unsafe.Add(a, _consts[66]))
	c = m.T0[an].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, _consts[68]))
	A = ap + 24
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B == 0 {
		goto n
	}
	C = B
o:
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	as = *(*int32)(unsafe.Add(a, _consts[69]))
	D = as ^ C
	at = *(*int32)(unsafe.Add(a, uint32(A)+12))
	au = base.I32_rem_u_s(D, at)
	E = *(*int32)(unsafe.Add(a, uint32(ar+au<<2)))
	if E != 0 {
		goto p
	}
q:
	g = 0
i:
	if g == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(H)+264)))
	if aA != 0 {
		goto e
	}
	if j != 0 {
		goto r
	}
	aE = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = 0
s:
	I = *(*int32)(unsafe.Add(a, _consts[64]))
	if I != 0 {
		goto t
	}
	J = 0
u:
	*(*int32)(unsafe.Add(a, _consts[71])) = H
	*(*int32)(unsafe.Add(a, _consts[65])) = J
	h = c
	goto c
a:
	return 0
m:
	V = *(*int32)(unsafe.Add(a, _consts[68]))
	r = V + 24
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s == 0 {
		goto v
	}
	t = s
w:
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	Y = *(*int32)(unsafe.Add(a, _consts[69]))
	u = Y ^ t
	Z = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aa = base.I32_rem_u_s(u, Z)
	v = *(*int32)(unsafe.Add(a, uint32(X+aa<<2)))
	if v != 0 {
		goto x
	}
y:
	i = 0
j:
	if i == 0 {
		j = b
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n)+264)))
	if ag != 0 {
		j = b
		goto d
	}
	y = *(*int32)(unsafe.Add(a, _consts[64]))
	if y != 0 {
		goto z
	}
	z = 0
A:
	*(*int32)(unsafe.Add(a, _consts[71])) = n
	*(*int32)(unsafe.Add(a, _consts[65])) = z
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ai&64 != 0 {
		K = f
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aj + 1
	h = f
	goto c
v:
	W = Fn11765(m, b)
	a = m.M
	t = W
	goto w
x:
	d = v
B:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab != u {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if b != l {
		goto C
	}
D:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ae != 1 {
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = af
	goto j
f:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x != 0 {
		d = x
		goto B
	}
	goto y
C:
	w = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w != ac {
		goto f
	}
	ad = Fn27942(m, l+16, b+16, w)
	a = m.M
	if ad != 0 {
		goto f
	}
	goto D
E:
	i = d
	goto j
z:
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ah
	goto A
e:
	*(*int64)(unsafe.Add(a, _consts[65])) = 0
	h = c
	goto c
n:
	aq = Fn11765(m, c)
	a = m.M
	C = aq
	goto o
p:
	e = E
F:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if av != D {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if c != o {
		goto G
	}
H:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ay != 1 {
		goto I
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = az
	goto i
g:
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if G != 0 {
		e = G
		goto F
	}
	goto q
G:
	F = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if F != aw {
		goto g
	}
	ax = Fn27942(m, o+16, c+16, F)
	a = m.M
	if ax != 0 {
		goto g
	}
	goto H
I:
	g = e
	goto i
r:
	Fn4229(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn4248(m, j, g)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn4228(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto s
t:
	aF = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aF
	goto u
}
func Fn4383(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, x, b, k, y, l, z, f, A, B, n, C, D, o, p, q int32
	var r, E, c, g, s, F, G, H, t, I, d, u, J, K, h, L int32
	var N, O, P, Q, R, S, T, v, w, U, V, W, X, i, e, Y int32
	var Z, aa, ab, ac, ad, ae int32
	j = 0
	x = m.G0
	b = x - 16
	m.G0 = b
	k = 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != k {
		goto d
	}
	f = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 4 {
		goto e
	}
	n = 1
	C = Fn9548(m, f, b+12, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto c
	}
	o = f
	p = 9
	q = n
f:
	r = 0
	Fn9525(m, p, q, r, r, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = c - 24
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t < 0 {
		goto h
	}
	d = c - 88
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if J == 0 {
		goto i
	}
	h = c - 80
	L = int32(*(*uint16)(unsafe.Add(a, _consts[72])))
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(L)
	N = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	O = *(*int32)(unsafe.Add(a, uint32(u)+32))
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, d, t, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c-60)))
	if v != 0 {
		goto k
	}
l:
	Fn11796(m, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn4326(m, W, d, 9159269, 8418526)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	l = 1
	Fn9524(m, l, l)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		o = j
		p = k
		q = j
		goto f
	}
a:
	return
e:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	goto c
g:
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 16
	Fn11869(m, 0, 8893807, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
h:
	Fn9533(m, 1, 9211118, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
i:
	Fn4326(m, s, d, 9204058, 8998013)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	R = Fn27948(m, h, 9209722)
	a = m.M
	if R != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn4327(m, S, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto n
o:
	i = v + w*12
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Y&64 == 0 {
		goto p
	}
q:
	Fn9576(m, l1, 8826753, 4, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn9572(m, l1, 8686230, 3, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Fn9572(m, l1, 8672528, 9, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	U = *(*int32)(unsafe.Add(a, uint32(c-56)))
	if w < U {
		goto o
	}
	goto l
p:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + 1
	goto q
}
func Fn4697(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b, K, L, N, O, P, Q, R, s, S, T, t, k, u, l int32
	var n, U, v, V, c, w, x, y, z, o, d, p, e, q, W, X int32
	var r, A, B, C, h, i, Y, Z, aa, D, f, ab, ac, ad, g, ae int32
	var af, E, ag, ah, ai, aj, F, ak, al, am, G, an, H, ao, ap, aq int32
	var I, ar, j, as, at, au, av, aw, ax, ay, az int32
	_ = ag
	J = m.G0
	b = J - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	K = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if K != 1 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[75]))
	N = *(*int32)(unsafe.Add(a, _consts[76]))
	if L|N&8 == 0 {
		goto h
	}
i:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	Q = Fn9560(m, P, 9287385, b+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == -1 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if S == 47 {
		goto b
	}
	T = Fn27963(m, s, 9214126)
	a = m.M
	if T != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[77]))
	if t != 0 {
		c = t
		goto d
	}
	k = 0
	u = *(*int32)(unsafe.Add(a, _consts[64]))
	if u == k {
		c = k
		goto d
	}
	l = u
j:
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if n != 0 {
		goto k
	}
l:
	v = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if v != 0 {
		l = v
		goto j
	}
	c = k
d:
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(w) < 7 {
		goto b
	}
	x = c + 16
	y = 9214035
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if z != 0 {
		goto m
	}
	C = y
n:
	h = C
	i = 0
e:
	Y = Fn27806(m, i)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aa = Fn27806(m, Z)
	a = m.M
	if Y-aa != 0 {
		goto b
	}
	D = 0
	f = Fn4836(m, x, w, D, 2, D)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g = Fn4834(m, ac, ad, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if af == 47 {
		goto o
	}
	E = 9030753
p:
	ag = Fn11843(m, b+32, 4096, E, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ai&64 != 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	F = aj - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto f
	}
	Fn9438(m, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
f:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if al&64 != 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	G = am - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto g
	}
	Fn9438(m, f)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if H != 0 {
		goto q
	}
	I = 0
r:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+32))
	j = Fn9262(m, ar, 8, I)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9438(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if j == 0 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = av
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(j)+64)))
	ax = aw | 16
	*(*uint16)(unsafe.Add(a, uint32(j)+64)) = uint16(ax)
c:
	m.G0 = b + 48
	return
b:
	ay = *(*int32)(unsafe.Add(a, _consts[78]))
	m.T0[ay].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto c
h:
	O = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if O&8 != 0 {
		goto b
	}
	goto i
a:
	return
t:
	V = *(*int32)(unsafe.Add(a, uint32(n)+104))
	c = V
	goto d
k:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if U != 1 {
		goto t
	}
	goto l
m:
	o = c + 17
	d = y
	p = 6
	e = z
u:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if q == 0 {
		h = d
		i = e
		goto e
	}
	if p == 0 {
		h = d
		i = e
		goto e
	}
	if e != q {
		goto v
	}
w:
	r = 1
	A = d + r
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if B != 0 {
		o = o + r
		d = A
		p = p - r
		e = B
		goto u
	}
	C = A
	goto n
v:
	W = Fn27806(m, e)
	a = m.M
	X = Fn27806(m, q)
	a = m.M
	if W != X {
		h = d
		i = e
		goto e
	}
	goto w
o:
	E = 9030363
	goto p
q:
	ao = *(*int32)(unsafe.Add(a, _consts[80]))
	ap = Fn11503(m, H, 8435288, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	I = ap
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn4726(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, y, z, A, B, j, C, D, h, k, E, F, G, e int32
	var l, i, n, o, H, p, q, f, c, I, r, g, s, t, u, d int32
	var J, v, K, L int32
	var N, O, P, Q, R, S, T int64
	_ = K
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	y = Fn9560(m, x, 9004428, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y == -1 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	j = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if j == 0 {
		goto f
	}
	if 4 < uint32(j) {
		goto g
	}
	Fn4829(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = *(*int32)(unsafe.Add(a, uint32(D)))
	k = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if k == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	G = *(*int32)(unsafe.Add(a, _consts[81]))
	e = F
	l = k
	i = G
h:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	switch n {
	case 0:
		t = i
		goto e
	default:
		p = e
		q = n
	case 10:
		goto i
	}
j:
	if q&255 != 6 {
		goto k
	}
	f = 9110300
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch I - 8 {
	case 0:
		goto l
	default:
		d = f
	case 3:
		goto m
	case 7:
		goto n
	}
a:
	J = *(*int32)(unsafe.Add(a, _consts[82]))
	v = 0
	K = Fn10001(m, J, v, d, v)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
d:
	m.G0 = b + 16
	return
c:
	return
f:
	d = 9110021
	goto a
g:
	d = 9109879
	goto a
e:
	u = l - 1
	if u != 0 {
		e = e + (E<<1&8 ^ 24)
		l = u
		i = t
		goto h
	}
	goto d
i:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	p = o + 8
	q = H
	goto j
k:
	d = 9110157
	goto a
b:
	s = g | i
	*(*int32)(unsafe.Add(a, _consts[81])) = s
	t = s
	goto e
n:
	S = *(*int64)(unsafe.Add(a, uint32(c)+16))
	T = *(*int64)(unsafe.Add(a, uint32(c+23)))
	if S^5070864409246712659|(T^4993719366249630022) != 0 {
		d = f
		goto a
	}
	g = 8
	goto b
m:
	O = *(*int64)(unsafe.Add(a, uint32(c)+16))
	r = c + 19
	P = *(*int64)(unsafe.Add(a, uint32(r)))
	if O^6869206888896087378|(P^5283379180784010581) == 0 {
		g = 2
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(c)+16))
	R = *(*int64)(unsafe.Add(a, uint32(r)))
	if Q^5647325161550136147|(R^4993719366686363721) != 0 {
		d = f
		goto a
	}
	g = 4
	goto b
l:
	N = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if N != 5065499905268664400 {
		d = f
		goto a
	}
	g = 1
	goto b
}
func Fn4993(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, r, H, f, I, l, g, s, n, c, h, J, t, K, o int32
	var p, u, v, w, i, x, j, y, L, d, z, N, O, P, A, B int32
	var Q, R, S, T, U, V, W, X, Y, e, Z, C, aa, ab, ac, ad int32
	var D, k, ae, af, q, ag, ah, E, ai, F, aj int32
	var ak int64
	_ = U
	G = m.G0
	b = G - 16
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(r) {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto e
	}
	g = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 8 {
		goto i
	}
	A = s
j:
	if A&255 == 1 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, _consts[83]))
	if B == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Fn9525(m, 4, 1, R+16, 0, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
h:
	Fn9524(m, 0, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = 0
	Fn9525(m, 1, f, f, f, f)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto b
	}
a:
	return
c:
	W = *(*int32)(unsafe.Add(a, _consts[84]))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9645(m, W, X, 8818487, 6, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	C = Z - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C == 0 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ab&-1008 != 0 {
		goto f
	}
	Fn11207(m, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	if ad != 0 {
		goto b
	}
	D = l - 16
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+16))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if af == 1 {
		goto m
	}
	q = Fn4968(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l-12))) = q
	*(*int32)(unsafe.Add(a, uint32(D))) = 22788396
	*(*int32)(unsafe.Add(a, uint32(q))) = k
	ah = *(*int32)(unsafe.Add(a, uint32(k)+16))
	E = Fn11250(m, ah+44, 8789405, 8)
	a = m.M
	if E != 0 {
		goto n
	}
	F = 0
o:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = F
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(l-8))) = uint8(aj)
	goto b
e:
	T = *(*int32)(unsafe.Add(a, _consts[85]))
	U = Fn9569(m, b, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	c = *(*int32)(unsafe.Add(a, _consts[83]))
	if c == 0 {
		d = n
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if h == c {
		d = n
		goto g
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if J&1 != 0 {
		goto p
	}
	w = h
q:
	i = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = base.B2i32(i == c)
	if i == c {
		j = x
		goto d
	}
	if i != 0 {
		w = i
		goto q
	}
	j = x
d:
	y = j
r:
	if y == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	d = L
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	N = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	if z&65280 == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
	goto c
s:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	A = P
	goto j
p:
	t = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if t == 0 {
		goto t
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+288))
	o = K
	p = t - 1
u:
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	v = base.B2i32(u == c)
	if u == c {
		j = v
		goto d
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto u
	}
	j = v
	goto d
t:
	y = 0
	goto r
k:
	Fn9525(m, 9, 1, 0, 19, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
l:
	Fn11591(m, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto f
m:
	ak = *(*int64)(unsafe.Add(a, uint32(k-8)))
	*(*int64)(unsafe.Add(a, uint32(D))) = ak
	goto b
n:
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ai
	goto o
}
func Fn5474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, r, b, s, t, u, v, w, d, x, j, y, z, A, B, C int32
	var D, h, k, E, l, F, G, H, I, n, J, K, L, f, N, O int32
	var P, o, Q, R, S, i, T, p, U, V, W, g, X, Y, Z, q int32
	var aa, c int32
	e = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l2))) = 9355702
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	switch s - 1 {
	case 0:
		goto d
	case 1, 2:
		c = e
		goto a
	case 3:
		goto e
	default:
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch t - 6 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	d = Fn11646(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	j = d + 16
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if y&64 != 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = Fn9495(m, j, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = D
	h = 1
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k&64 != 0 {
		c = h
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	l = E - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		c = h
		goto a
	}
	if k&128 != 0 {
		goto j
	}
	Fn9438(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	c = h
a:
	m.G0 = b + 16
	return c
e:
	i = 1
	Fn2929(m, b, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(p)+12))
	V = Fn9495(m, p+16, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = V
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if Y&64 != 0 {
		c = i
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	q = Z - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	if q != 0 {
		c = i
		goto a
	}
	Fn9438(m, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	c = i
	goto a
d:
	G = Fn8035(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	Fn8030(m, b, l1, b+12)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	J = *(*int32)(unsafe.Add(a, uint32(n)+12))
	K = Fn9495(m, n+16, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = K
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if O&64 != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	o = P - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		goto c
	}
	Fn9438(m, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8037(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	c = 1
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8414839
	c = e
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 6
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8492499
	c = e
	goto a
f:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = u + 16
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = w
	c = e
	goto a
b:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = z
	c = e
	goto a
j:
	Fn27978(m, d)
	a = m.M
	c = h
	goto a
}
func Fn6213(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, R, S, n, o, T, p, q, r, s, t, u, v, U, c, j int32
	var b, w, V, W, x, X, g, Y, Z, aa, y, ab, ac, z, ad, A int32
	var e, B, C, d, ae, D, af, k, l, E, F, G, h, H, i, I int32
	var J, ag, K, L, ah, N, ai, O, aj, ak, al, P, am, an, ao, ap int32
	var aq, Q, ar, as, at, au int32
	_, _ = aj, as
	f = 0
	R = m.G0
	m.G0 = R - 32
	S = m.G0
	if S < f {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(n) {
		goto i
	}
	if n == 0 {
		c = f
		goto c
	}
	q = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 8 {
		goto j
	}
	if r == 1 {
		c = f
		goto c
	}
	s = 9
	t = q
	u = 19
	v = 1
k:
	Fn9525(m, s, v, 0, u, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
a:
	au = m.G0
	m.G0 = au + 32
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if b == 0 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == 0 {
		goto e
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if Y&16 == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j-12)))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = Fn9655(m, Z, aa, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if y != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
i:
	o = 1
	Fn9524(m, 0, o)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		p = 0
		s = o
		t = p
		u = f
		v = p
		goto k
	}
b:
	return
j:
	c = q
	goto c
n:
	ar = *(*int32)(unsafe.Add(a, _consts[86]))
	as = Fn9980(m, ar, 8676049, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	goto a
f:
	goto a
l:
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	if w != 0 {
		goto o
	}
p:
	x = 0
	Fn11869(m, x, 8491073, x)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto a
o:
	V = *(*int32)(unsafe.Add(a, uint32(w)+16))
	W = *(*int32)(unsafe.Add(a, _consts[86]))
	if V == W {
		goto f
	}
	goto p
e:
	if c == 0 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(A)+16))
	B = j - 12
	if g != 0 {
		goto r
	}
	C = B
s:
	d = *(*int32)(unsafe.Add(a, uint32(C)))
	if e != d {
		goto t
	}
	K = A
	L = e
u:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if L != ah {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if N < 16 {
		goto g
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(N+K)+8)))
	if ai != 0 {
		goto v
	}
	O = 2
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	goto a
m:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if ac != 0 {
		goto x
	}
	z = 2
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	goto a
x:
	z = 3
	goto y
q:
	Fn9532(m, 1, 8549143, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto a
g:
	aj = 25636348
	ak = *(*int32)(unsafe.Add(a, _consts[87]))
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, _consts[87])) = al
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(P)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+40))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32, int32) int32)(m, P, am, 2, b+8)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = ak
	if ap != 0 {
		goto z
	}
	Q = 2
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Q
	goto f
r:
	C = g + 20
	goto s
t:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ae&1 != 0 {
		goto B
	}
	G = e
C:
	h = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = base.B2i32(h == d)
	if h == d {
		i = H
		goto d
	}
	if h != 0 {
		G = h
		goto C
	}
	i = H
d:
	I = i
D:
	if I == 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(J)+16))
	K = J
	L = ag
	goto u
B:
	D = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if D == 0 {
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+288))
	k = af
	l = D - 1
F:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	F = base.B2i32(E == d)
	if E == d {
		i = F
		goto d
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto F
	}
	i = F
	goto d
E:
	I = 0
	goto D
v:
	O = 3
	goto w
z:
	Q = 3
	goto A
}
func Fn6304(m *base.Module) {
	a := m.M
	var k, z, b, l, f, n, A, B, C, D, E, F, o, p, g, q int32
	var G, H, I, J, h, d, K, L, r, N, e, O, P, s, Q, c int32
	var t, R, u, S, T, v, w, i, x, y, U, j, V, W int32
	var X int64
	_, _ = E, I
	k = 0
	z = m.G0
	b = z - 192
	m.G0 = b
	l = -1
	f = k
	n = k
f:
	if l != 1 {
		goto g
	}
	g = f
	q = n
h:
	if q == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[88])) = g
	h = g
k:
	d = *(*int32)(unsafe.Add(a, _consts[89]))
	if d != 0 {
		goto l
	}
m:
	e = *(*int32)(unsafe.Add(a, _consts[90]))
	if e != 0 {
		goto n
	}
o:
	c = *(*int32)(unsafe.Add(a, _consts[91]))
	if c == 0 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t&64 != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	u = R - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	if t&128 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h
	Fn9438(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, _consts[91])) = 0
p:
	*(*int32)(unsafe.Add(a, _consts[92])) = 1
	m.G0 = b + 192
	return
a:
	T = int32(m.ExcTag)
	X = int64(m.ExcVals[0])
	m.ExcPending = 0
	if T == 0 {
		goto r
	}
	m.ExcPending = 1
s:
	return
g:
	A = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if A != 0 {
		goto t
	}
u:
	C = *(*int32)(unsafe.Add(a, _consts[94]))
	if C == 0 {
		goto v
	}
w:
	E = 25636280
	F = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = b + 16
	o = b + 16
	p = b + 12
	if p == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	g = F
	q = 0
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f
	Fn11796(m, 25549840)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = 0
	goto u
v:
	D = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if D&1 == 0 {
		h = f
		goto k
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = g
	G = *(*int32)(unsafe.Add(a, _consts[96]))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, 25549620)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto j
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if K&64 != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	r = L - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h
	Fn9438(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, _consts[89])) = 0
	goto m
n:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if O&64 != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	s = P - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h
	Fn9438(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[90])) = 0
	goto o
q:
	Fn27978(m, c)
	a = m.M
	goto b
r:
	v = int32(X)
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(v+4)))
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	x = b + 12
	y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if y == 0 {
		goto e
	}
	if x == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if U == x {
		goto y
	}
	j = 0
z:
	if j != 0 {
		goto A
	}
	Fn12098(m, i, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	j = y
	goto z
A:
	V = *(*int32)(unsafe.Add(a, uint32(b)+188))
	l = j
	f = V
	n = w
	goto f
}
func Fn6431(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, r, b, g, s, t, u, v, w, x, y, z, A, B, C, D int32
	var E, F, h, G, H, I, J, K, L, N, j, k, l, O, P, Q int32
	var R, S, T, U, V, c, W, X, Y, i, Z, d, aa, ab, ac, n int32
	var ad, ae, o, e, af, p, q, ag int32
	_, _, _, _, _, _ = E, G, I, K, N, X
	f = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(f)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 34
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 35
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 40
	u = Fn9560(m, t, 8993269, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if x < 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if B < 0 {
		goto e
	}
	E = 25695164
	F = *(*int32)(unsafe.Add(a, _consts[97]))
	h = 0
	*(*int32)(unsafe.Add(a, _consts[97])) = h
	G = 25695152
	H = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = h
	I = 25695168
	J = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = h
	K = 25695172
	L = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = 0
	N = 25695160
	j = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	l = k + 16
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	if O == 1 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+12))
	T = *(*int32)(unsafe.Add(a, uint32(b)+36))
	U = Fn12318(m, l, S, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = U
g:
	*(*int32)(unsafe.Add(a, _consts[97])) = F
	*(*int32)(unsafe.Add(a, _consts[98])) = H
	*(*int32)(unsafe.Add(a, _consts[99])) = J
	*(*int32)(unsafe.Add(a, _consts[100])) = L
	*(*int32)(unsafe.Add(a, _consts[101])) = j
	if j == 0 {
		goto h
	}
i:
	if c == 0 {
		goto j
	}
	i = g - 72
	Fn6432(m, i)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aa != 0 {
		goto k
	}
	n = 0
l:
	*(*int32)(unsafe.Add(a, uint32(g-52))) = n
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+34)))
	*(*int32)(unsafe.Add(a, uint32(g-48))) = ad
	Fn394(m, i, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o == 0 {
		goto c
	}
	e = o
m:
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if af == 1 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if p != 0 {
		e = p
		goto m
	}
c:
	q = 0
o:
	Fn392(m, i, q, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
d:
	y = *(*int32)(unsafe.Add(a, _consts[102]))
	Fn9536(m, y, 1, 8750366, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
e:
	C = *(*int32)(unsafe.Add(a, _consts[102]))
	Fn9536(m, C, 4, 8750366, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Q = Fn12317(m, l, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = Q
	goto g
h:
	*(*int32)(unsafe.Add(a, _consts[103])) = 1
	goto i
j:
	W = *(*int32)(unsafe.Add(a, _consts[102]))
	X = Fn9980(m, W, 9080220, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
k:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ab&64 == 0 {
		goto p
	}
q:
	n = d
	goto l
p:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
	goto q
n:
	q = e
	goto o
}
func Fn6505(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, u, v, w, x, y, z, A, i, B, C, D, c, E int32
	var d, f, k, F, l, G, n, g, o, h, p, H, I, J, K, L int32
	var q, N int32
	var r, e, j, O int64
	_, _ = C, K
	s = m.G0
	b = s - 48
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	u = Fn9560(m, t, 8514385, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if y != 32 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 4294967271 <= uint32(i) {
		goto h
	}
	c = Fn9485(m, i&-8+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = c + 16
	f = b + 32
	k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	r = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	if uint64(r) < 64 {
		goto c
	}
	e = r + -64
	if 4294967231 < uint64(e) {
		goto c
	}
	l = k - -64
	G = Fn27446(m, k, l, e, F)
	a = m.M
	if G == 0 {
		goto i
	}
	if d == 0 {
		goto c
	}
	n = base.I32_wrap_i64(e)
	if n == 0 {
		goto c
	}
	base.MemoryFill(m, d, int32(0), n)
c:
	if f == 0 {
		h = -1
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	p = -1
j:
	if p != 0 {
		goto k
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if uint64(j) <= 4294967270 {
		goto l
	}
e:
	Fn9438(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[104]))
	K = Fn9980(m, J, 8424405, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
f:
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn6476(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	z = *(*int32)(unsafe.Add(a, _consts[104]))
	Fn9536(m, z, 2, 8747713, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
h:
	B = *(*int32)(unsafe.Add(a, _consts[104]))
	C = Fn9980(m, B, 8424405, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
d:
	p = h
	goto j
i:
	if f != 0 {
		goto m
	}
n:
	g = 0
	if d == g {
		h = g
		goto d
	}
	o = base.I32_wrap_i64(e)
	if o == 0 {
		h = g
		goto d
	}
	base.MemoryCopy(m, d, l, o)
	h = g
	goto d
m:
	*(*int64)(unsafe.Add(a, uint32(f))) = e
	goto n
k:
	Fn9438(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	q = base.I32_wrap_i64(j)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(q+d))) = uint8(N)
	goto b
l:
	O = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	if uint64(j) <= uint64(O) {
		goto o
	}
	goto e
	goto e
}
func Fn6670(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, b, f, am, an, ao, g, h, ap, aq, ar, E, as, F, at, G int32
	var H, p, au, av, I, v, i, j, w, J, aw, ax, ay, K, az, L int32
	var aA, N, O, q, aB, aC, P, x, k, l, y, Q, aD, aE, aF, R int32
	var aG, S, aH, T, U, r, aI, aJ, V, z, n, o, A, W, aK, aL int32
	var aM, X, aN, Y, aO, Z, aa, s, aP, aQ, ab, B, c, aR, aS, aT int32
	var aU, aV, aW, ac, ad, aX, ae, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, d, a9, ba, bb, bc, bd, e, be, af, bf, C, D, ag, ah int32
	var ai, t, aj, u, ak, bg, bh, bi, bj int32
	_, _, _, _ = aV, a1, bc, bi
	al = m.G0
	b = al - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	an = Fn9560(m, am, 8744695, b+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	h = 0
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ap&4 != 0 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+16))
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	G = *(*int32)(unsafe.Add(a, uint32(F+(at|h)<<2)))
	if G == -1 {
		v = h
		goto d
	}
	H = G
t:
	p = H + F
	au = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if au != h {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if av != 0 {
		goto i
	}
	i = p
j:
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	w = 1
	J = 0
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aw&4 != 0 {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	N = *(*int32)(unsafe.Add(a, uint32(L+(aA|w)<<2)))
	if N == -1 {
		x = J
		goto e
	}
	O = N
v:
	q = O + L
	aB = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aB != w {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if aC != 0 {
		goto k
	}
	k = q
l:
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y = 2
	Q = 0
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aD&4 != 0 {
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	T = *(*int32)(unsafe.Add(a, uint32(S+(aH|y)<<2)))
	if T == -1 {
		z = Q
		goto f
	}
	U = T
x:
	r = U + S
	aI = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aI != y {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if aJ != 0 {
		goto m
	}
	n = r
n:
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	A = 3
	W = 0
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if aK&4 != 0 {
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+(aO|A)<<2)))
	if Z == -1 {
		B = W
		goto g
	}
	aa = Z
z:
	s = aa + Y
	aP = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aP != A {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if aQ != 0 {
		goto o
	}
	c = s
p:
	if i == 0 {
		goto c
	}
	if k == 0 {
		goto c
	}
	if n == 0 {
		goto c
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aR != 4 {
		goto c
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aS != 7 {
		goto c
	}
	if c == 0 {
		goto q
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch aT - 1 {
	case 0, 5:
		goto q
	default:
	}
c:
	aU = *(*int32)(unsafe.Add(a, _consts[105]))
	aV = Fn9980(m, aU, 8996607, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
d:
	i = v
	goto j
s:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(h) < uint32(aq) {
		goto A
	}
B:
	i = 0
	goto j
A:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+16))
	E = ar + 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if as != 0 {
		v = E
		goto d
	}
	goto B
C:
	v = h
	goto d
i:
	I = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if I != -1 {
		H = I
		goto t
	}
	goto C
e:
	k = x
	goto l
u:
	ax = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(w) < uint32(ax) {
		goto D
	}
E:
	k = 0
	goto l
D:
	ay = *(*int32)(unsafe.Add(a, uint32(j)+16))
	K = ay + 16
	az = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if az != 0 {
		x = K
		goto e
	}
	goto E
F:
	x = J
	goto e
k:
	P = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if P != -1 {
		O = P
		goto v
	}
	goto F
f:
	n = z
	goto n
w:
	aE = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(y) < uint32(aE) {
		goto G
	}
H:
	n = 0
	goto n
G:
	aF = *(*int32)(unsafe.Add(a, uint32(l)+16))
	R = aF + 32
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if aG != 0 {
		z = R
		goto f
	}
	goto H
I:
	z = Q
	goto f
m:
	V = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if V != -1 {
		U = V
		goto x
	}
	goto I
g:
	c = B
	goto p
y:
	aL = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(A) < uint32(aL) {
		goto J
	}
K:
	c = 0
	goto p
J:
	aM = *(*int32)(unsafe.Add(a, uint32(o)+16))
	X = aM + 48
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if aN != 0 {
		B = X
		goto g
	}
	goto K
L:
	B = W
	goto g
o:
	ab = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ab != -1 {
		aa = ab
		goto z
	}
	goto L
q:
	ac = f - 56
	ad = f - 32
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aX&-16842752 | ae&16842751
	if ae&16777216 != 0 {
		goto M
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if 2 <= uint32((aZ-7)&255) {
		goto N
	}
	Fn6650(m, l0+16, ac, k, 0, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
O:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn9568(m, f, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[6]))
	if a6 != 0 {
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a7 != 6 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	d = Fn10037(m, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if d == 0 {
		goto P
	}
	e = *(*int32)(unsafe.Add(a, _consts[106]))
	if d == e {
		goto r
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if be&1 != 0 {
		goto Q
	}
	ai = d
R:
	t = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aj = base.B2i32(t == e)
	if t == e {
		u = aj
		goto h
	}
	if t != 0 {
		ai = t
		goto R
	}
	u = aj
h:
	ak = u
S:
	if ak != 0 {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bg
	bh = *(*int32)(unsafe.Add(a, _consts[105]))
	bi = Fn10001(m, bh, 0, 8585387, b+16)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
M:
	Fn11796(m, ac)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f-48))) = 0
	goto O
N:
	a0 = *(*int32)(unsafe.Add(a, _consts[107]))
	a1 = Fn9980(m, a0, 8490198, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
P:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	bb = *(*int32)(unsafe.Add(a, _consts[105]))
	bc = Fn10001(m, bb, 0, 8500734, b)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(f-4))) = d
	goto b
Q:
	af = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if af == 0 {
		goto T
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+288))
	C = bf
	D = af - 1
U:
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	ah = base.B2i32(ag == e)
	if ag == e {
		u = ah
		goto h
	}
	if D != 0 {
		C = C + 4
		D = D - 1
		goto U
	}
	u = ah
	goto h
T:
	ak = 0
	goto S
}
func Fn6918(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, r, s, e, f, t, j, u, v, w, x, y, z, A, B int32
	var C, D, E, F, G, H, I, J, g, K, L, N, O, h, P, i int32
	var k, Q, R, c, S, T, U, V, l, W, n, X, Y, o, Z, aa int32
	var ab, ac, ad, ae, p, af, q, ag, ah, ai, aj int32
	_, _, _, _, _, _ = v, y, H, aa, ac, ai
	d = m.G0
	b = d + -64
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = e - 16
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	j = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if j&1 != 0 {
		goto e
	}
	if j&2 != 0 {
		goto f
	}
	A = Fn11253(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	C = Fn11536(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11278(m, C)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = Fn11300(m, G, d+-48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(J)+16))
	K = Fn11253(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	N = *(*int32)(unsafe.Add(a, uint32(e-12)))
	Fn9572(m, b, 8537363, 5, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = Fn11256(m, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	if 0 < g {
		goto g
	}
h:
	Fn9579(m, b, 8504662, 13, d+-16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = Fn11300(m, ah, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
d:
	Fn9523(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto b
	}
a:
	return
e:
	u = *(*int32)(unsafe.Add(a, _consts[108]))
	v = Fn9980(m, u, 9222753, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	x = *(*int32)(unsafe.Add(a, _consts[108]))
	y = Fn9980(m, x, 9223391, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	i = 0
i:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	R = *(*int32)(unsafe.Add(a, uint32(k)+28))
	c = Q + R*i
	if l2 != 0 {
		goto j
	}
	ac = Fn11300(m, h, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if ae == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af + 1
c:
	q = i + 1
	if g != q {
		i = q
		goto i
	}
	goto h
j:
	S = Fn11253(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	Fn9579(m, d+-32, 8998211, 4, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if V != 0 {
		goto k
	}
l:
	n = c + 16
	Fn9579(m, d+-32, 8393050, 8, n)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if Y != 0 {
		goto m
	}
n:
	aa = Fn11300(m, h, d+-32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
k:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = W + 1
	goto l
m:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
	goto n
}
func Fn6920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, c, e, i, A, o, p, q, j, B, k, r, C, D, d, s int32
	var t, f, u, E, g, F, h, l, G, v, H, n, I, w, J, K int32
	var L, N, O, x, P, Q, R, S, y, b int32
	z = m.G0
	c = z - 32
	m.G0 = c
	e = -1
	i = Fn11250(m, l0, 8537363, 5)
	a = m.M
	if i == 0 {
		b = e
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if A != 4 {
		b = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	if l3 != 0 {
		goto d
	}
	if o != 0 {
		b = e
		goto a
	}
	q = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = q
	j = Fn11250(m, l0, 8504662, 13)
	a = m.M
	if j == 0 {
		b = e
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if B != 7 {
		b = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	r = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if r != 0 {
		goto f
	}
g:
	b = 0
a:
	m.G0 = c + 32
	return b
d:
	p = o & 3
	if p != 0 {
		q = p
		goto e
	}
	b = e
	goto a
f:
	C = *(*int32)(unsafe.Add(a, uint32(k)+8))
	D = *(*int32)(unsafe.Add(a, uint32(k)+16))
	d = D
	s = r
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if t == 0 {
		goto b
	}
	if l3 != 0 {
		goto i
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	if O != 0 {
		goto j
	}
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn6890(m, Q, d, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	if S != 0 {
		b = -1
		goto a
	}
b:
	y = s - 1
	if y != 0 {
		d = d + (C<<1&8 ^ 24)
		s = y
		goto h
	}
	goto g
i:
	f = -1
	if t != 7 {
		b = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if E != 2 {
		b = f
		goto a
	}
	g = Fn11250(m, u, 8998211, 4)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	h = Fn11250(m, F, 8393050, 8)
	a = m.M
	if g == 0 {
		b = f
		goto a
	}
	if h == 0 {
		b = f
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if v&65280 != 0 {
		goto l
	}
m:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(h)+4))
	w = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	if w&65280 != 0 {
		goto n
	}
o:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn6890(m, K, c, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	if N != 0 {
		b = f
		goto a
	}
	goto b
l:
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = H + 1
	goto m
n:
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = J + 1
	goto o
c:
	return 0
j:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
	goto k
}
func Fn7605(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, h, q, r, i, s, j, c, d, t, e, u, v int32
	var f, w, x, y, z, A, B, g, k, l, C, D, E, F, G, H int32
	var I int32
	_, _, _, _ = u, A, D, F
	n = m.G0
	b = n - 192
	m.G0 = b
	if l1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8928102
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	Fn7598(m, 2, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = b + 192
	return
f:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if o != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	F = Fn9111(m, b - -64, 128, 8568438, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8917944
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b - -64
	Fn7598(m, 2, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	p = *(*int32)(unsafe.Add(a, _consts[109]))
	if p != 0 {
		goto h
	}
	h = 9154655
i:
	Fn7595(m, h, b+48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if r&4 != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if i == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = i * 24
	c = s + 20
	d = 1
j:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c-12))))
	if t == 0 {
		g = d
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		g = d
		goto d
	}
	if d == 0 {
		goto k
	}
l:
	f = e + 16
	w = *(*int32)(unsafe.Add(a, _consts[109]))
	if w == 0 {
		goto m
	}
	z = Fn27955(m, f)
	a = m.M
	A = Fn8985(m, f, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	g = 0
d:
	k = 24
	l = j - k
	if l != 0 {
		j = l
		c = c + k
		d = g
		goto j
	}
c:
	C = *(*int32)(unsafe.Add(a, _consts[109]))
	if C != 0 {
		goto b
	}
	D = Fn8985(m, 9328690, 11)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	h = 9295086
	goto i
a:
	return
k:
	u = Fn8985(m, 9298037, 2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto l
m:
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn7609(m, f, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn7724(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bl, bS, b, bm, bn, bT, a9, bU, bV, bo, bp, bW, ba, bq, br, bs int32
	var bt, bu, bX, bb, bc, bd, be, bY, bf, h, bv, d, bZ, b0, b1, b2 int32
	var e, bw, g, i, O, bg, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aR, j, k, aS, l, aT int32
	var n, o, p, q, r, s, t, u, v, w, aj, x, y, aU, z, aV int32
	var A, aW, B, C, D, E, F, G, H, I, J, K, L, ak, aX, bx int32
	var al, am, aY, an, ao, aZ, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, f, a0, aC, a1, aD, a2, aE, a3, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, a4, bh, by, bz, bA, bB, bC, bD, bE, bi, bF int32
	var c, aP, bG, bH, bj, b3, bI, a5, bJ, b4, b5, bK, bL, bM, bN, bO int32
	var b6, b7, b8, b9, a6, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int32
	var cl, cm, cn, co, cp, cq, cr, N, cs, ct, aQ, cu, bP, a7, a8, bQ int32
	var cv, cw, bk, cx, cy, bR, cz int32
	var cA, cB int64
	_, _ = b4, b7
	bl = 0
	bS = m.G0
	b = bS - 176
	m.G0 = b
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(bm-3) <= 4294967293 {
		goto g
	}
	a9 = l0 + 48
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bU == 6 {
		goto h
	}
	bo = 1
	bp = Fn9542(m, a9, bo)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bp != 0 {
		ba = bp
		goto c
	}
	bb = 9
	bc = a9
	bd = bo
	be = 4
d:
	Fn9525(m, bb, bd, 0, be, bc)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
e:
	m.G0 = b + 176
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -1167088121787636991
	h = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = int32(uint32(h) >> 29)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h & 536870911
	bv = ba + 16
	if uint32(h) < 64 {
		goto i
	}
	d = b + 24
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = bv
	bw = h & -64
	g = b1
	i = b0
	O = bZ
	bg = b2
j:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = P
	Q = 4
	R = *(*int32)(unsafe.Add(a, uint32(e+Q)))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = R
	S = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = S
	T = 12
	U = *(*int32)(unsafe.Add(a, uint32(e+T)))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = U
	V = 16
	W = *(*int32)(unsafe.Add(a, uint32(e+V)))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = W
	X = 20
	Y = *(*int32)(unsafe.Add(a, uint32(e+X)))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(e+24)))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(e+28)))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(e+32)))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(e+36)))
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(e+40)))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(e+44)))
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(e+48)))
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(e+52)))
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(e+56)))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(e+60)))
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = ai
	aR = 7
	j = base.I32_rotl(P+(bg+(g&(i^O)^O))-680876936, aR) + g
	k = base.I32_rotl(O+R+(j&(g^i)^i)-389564586, T) + j
	aS = 17
	l = base.I32_rotl(i+S+(k&(j^g)^g)+606105819, aS) + k
	aT = 22
	n = base.I32_rotl(g+U+(l&(j^k)^j)-1044525330, aT) + l
	o = base.I32_rotl(j+W+(n&(k^l)^k)-176418897, aR) + n
	p = base.I32_rotl(k+Y+(o&(n^l)^l)+1200080426, T) + o
	q = base.I32_rotl(Z+l+(p&(n^o)^n)-1473231341, aS) + p
	r = base.I32_rotl(n+aa+(q&(o^p)^o)-45705983, aT) + q
	s = base.I32_rotl(o+ab+(r&(p^q)^p)+1770035416, aR) + r
	t = base.I32_rotl(p+ac+(s&(r^q)^q)-1958414417, T) + s
	u = base.I32_rotl(ad+q+(t&(r^s)^r)-42063, aS) + t
	v = base.I32_rotl(r+ae+(u&(s^t)^s)-1990404162, aT) + u
	w = base.I32_rotl(s+af+(v&(t^u)^t)+1804603682, aR) + v
	aj = base.I32_rotl(t+ag+(w&(v^u)^u)-40341101, T) + w
	x = base.I32_rotl(ah+u+(aj&(v^w)^v)-1502002290, aS) + aj
	y = base.I32_rotl(v+ai+(x&(w^aj)^w)+1236535329, aT) + x
	aU = 5
	z = base.I32_rotl(w+R+((y^x)&aj^x)-165796510, aU) + y
	aV = 9
	A = base.I32_rotl(aj+Z+((z^y)&x^y)-1069501632, aV) + z
	aW = 14
	B = base.I32_rotl(ae+x+((A^z)&y^z)+643717713, aW) + A
	C = base.I32_rotl(y+P+((A^B)&z^A)-373897302, X) + B
	D = base.I32_rotl(z+Y+((C^B)&A^B)-701558691, aU) + C
	E = base.I32_rotl(A+ad+((D^C)&B^C)+38016083, aV) + D
	F = base.I32_rotl(ai+B+((E^D)&C^D)-660478335, aW) + E
	G = base.I32_rotl(C+W+((E^F)&D^E)-405537848, X) + F
	H = base.I32_rotl(D+ac+((G^F)&E^F)+568446438, aU) + G
	I = base.I32_rotl(E+ah+((H^G)&F^G)-1019803690, aV) + H
	J = base.I32_rotl(U+F+((I^H)&G^H)-187363961, aW) + I
	K = base.I32_rotl(G+ab+((I^J)&H^I)+1163531501, X) + J
	L = base.I32_rotl(H+ag+((K^J)&I^J)-1444681467, aU) + K
	ak = base.I32_rotl(I+S+((L^K)&J^K)-51403784, aV) + L
	aX = base.I32_rotl(aa+J+((ak^L)&K^L)+1735328473, aW) + ak
	bx = ak ^ aX
	al = base.I32_rotl(K+af+(L&bx^ak)-1926607734, X) + aX
	am = base.I32_rotl(L+Y+(bx^al)-378558, Q) + al
	aY = 11
	an = base.I32_rotl(ak+ab+(al^aX^am)-2022574463, aY) + am
	ao = base.I32_rotl(ae+aX+(am^al^an)+1839030562, V) + an
	aZ = 23
	ap = base.I32_rotl(al+ah+(am^an^ao)-35309556, aZ) + ao
	aq = base.I32_rotl(am+R+(ap^(an^ao))-1530992060, Q) + ap
	ar = base.I32_rotl(an+W+(ap^ao^aq)+1272893353, aY) + aq
	as = base.I32_rotl(aa+ao+(aq^ap^ar)-155497632, V) + ar
	at = base.I32_rotl(ap+ad+(aq^ar^as)-1094730640, aZ) + as
	au = base.I32_rotl(aq+ag+(at^(ar^as))+681279174, Q) + at
	av = base.I32_rotl(ar+P+(at^as^au)-358537222, aY) + au
	aw = base.I32_rotl(U+as+(au^at^av)-722521979, V) + av
	ax = base.I32_rotl(at+Z+(au^av^aw)+76029189, aZ) + aw
	ay = base.I32_rotl(au+ac+(ax^(av^aw))-640364487, Q) + ax
	az = base.I32_rotl(av+af+(ax^aw^ay)-421815835, aY) + ay
	aA = base.I32_rotl(ai+aw+(ay^ax^az)+530742520, V) + az
	aB = base.I32_rotl(ax+S+(ay^az^aA)-995338651, aZ) + aA
	f = -1
	a0 = 6
	aC = base.I32_rotl(ay+P+(aB|(az^f)^aA)-198630844, a0) + aB
	a1 = 10
	aD = base.I32_rotl(az+aa+(aC|(aA^f)^aB)+1126891415, a1) + aC
	a2 = 15
	aE = base.I32_rotl(ah+aA+(aD|(aB^f)^aC)-1416354905, a2) + aD
	a3 = 21
	aF = base.I32_rotl(aB+Y+(aE|(aC^f)^aD)-57434055, a3) + aE
	aG = base.I32_rotl(aC+af+(aF|(aD^f)^aE)+1700485571, a0) + aF
	aH = base.I32_rotl(aD+U+(aG|(aE^f)^aF)-1894986606, a1) + aG
	aI = base.I32_rotl(ad+aE+(aH|(aF^f)^aG)-1051523, a2) + aH
	aJ = base.I32_rotl(aF+R+(aI|(aG^f)^aH)-2054922799, a3) + aI
	aK = base.I32_rotl(aG+ab+(aJ|(aH^f)^aI)+1873313359, a0) + aJ
	aL = base.I32_rotl(aH+ai+(aK|(aI^f)^aJ)-30611744, a1) + aK
	aM = base.I32_rotl(Z+aI+(aL|(aJ^f)^aK)-1560198380, a2) + aL
	aN = base.I32_rotl(aJ+ag+(aM|(aK^f)^aL)+1309151649, a3) + aM
	aO = base.I32_rotl(aK+W+(aN|(aL^f)^aM)-145523070, a0) + aN
	a4 = base.I32_rotl(aL+ae+(aO|(aM^f)^aN)-1120210379, a1) + aO
	bh = base.I32_rotl(S+aM+(a4|(aN^f)^aO)+718787259, a2) + a4
	by = g + bh + base.I32_rotl(aN+ac+(bh|(aO^f)^a4)-343485551, a3)
	bz = bh + i
	bA = a4 + O
	bB = aO + bg
	bC = -64
	bD = e - bC
	bE = bw + bC
	if bE != 0 {
		e = bD
		bw = bE
		g = by
		i = bz
		O = bA
		bg = bB
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bA
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bB
	bi = h & 63
	bF = bD
k:
	if bi != 0 {
		goto l
	}
m:
	c = b + 24
	aP = b + 48
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	bH = 63
	bj = bG & bH
	b3 = 128
	*(*uint8)(unsafe.Add(a, uint32(aP+bj))) = uint8(b3)
	bI = bj + 1
	a5 = bj ^ bH
	if 7 < uint32(a5) {
		goto n
	}
	if a5 != 0 {
		goto o
	}
p:
	bJ = 64
	b4 = Fn7725(m, c, aP, bJ)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = bJ
	bL = b5
	bM = 0
q:
	bN = bK - 8
	if bN != 0 {
		goto r
	}
s:
	bO = bL << 3
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bO
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = b6
	b7 = Fn7725(m, c, aP, 64)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(b8)
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a6 = 8
	ca = int32(uint32(b9) >> (uint(a6) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ca)
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(cb)
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(cc)
	cd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(cd)
	ce = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cf = int32(uint32(ce) >> (uint(a6) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(cf)
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(cg)
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(ch)
	ci = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(ci)
	cj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ck = int32(uint32(cj) >> (uint(a6) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(ck)
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(cl)
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(cm)
	cn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(cn)
	co = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cp = int32(uint32(co) >> (uint(a6) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(cp)
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(cq)
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(cr)
	Fn22760(m, c, 152)
	a = m.M
	if bf != 0 {
		goto t
	}
	aQ = Fn9463(m)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(aQ))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = aQ
	bP = 16
	a7 = aQ + bP
	a8 = b
	bQ = bP
u:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cv)>>4))+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(cw)
	bk = 1
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx&15)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(a7+bk))) = uint8(cy)
	bR = bQ - bk
	if bR != 0 {
		a7 = a7 + 2
		a8 = a8 + bk
		bQ = bR
		goto u
	}
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ)+48)) = uint8(cz)
	goto e
v:
	bf = base.B2i32(bu != 0)
	goto b
f:
	bf = 0
	goto b
g:
	bn = 1
	Fn9524(m, bn, 2)
	a = m.M
	bT = m.ExcPending
	if bT == 0 {
		bb = bn
		bc = bl
		bd = bl
		be = 0
		goto d
	}
a:
	return
c:
	bq = 1
	if bm == bq {
		goto f
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if br == 3 {
		bf = bq
		goto b
	}
	bs = 2
	if br == bs {
		goto f
	}
	bt = l0 - -64
	bu = Fn9545(m, bt, 2)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bu != 2 {
		goto v
	}
	bb = 9
	bc = bt
	bd = 2
	be = bs
	goto d
h:
	bV = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = bV
	goto c
i:
	bi = h
	bF = bv
	goto k
l:
	base.MemoryCopy(m, b+48, bF, bi)
	goto m
n:
	bK = a5
	bL = bG
	bM = bI
	goto q
o:
	base.MemoryFill(m, aP+bI, int32(0), a5)
	goto p
r:
	base.MemoryFill(m, aP+bM, int32(0), bN)
	goto s
t:
	N = Fn9461(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(N))) = 94489280513
	ct = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+32)) = uint8(ct)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	cA = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = cB
	goto e
}
func Fn7780(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, F, d, G, n, H, o, I, J, f, K, L, N, O, p, q int32
	var r, s, t, u, v, w, P, g, h, i, j, Q, k, R, S, c int32
	var x, y, l, z, A, B, T, U, V, C, W, b, X, Y, Z, aa int32
	var D, ab, ac, E int32
	e = 0
	F = m.G0
	d = F - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != 2 {
		goto g
	}
	o = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 9 {
		goto h
	}
i:
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	if p != 0 {
		goto j
	}
	q = 9
k:
	if p != 0 {
		goto l
	}
	r = 14
m:
	g = q
	h = o
	i = r
	j = 1
d:
	Fn9525(m, g, j, 0, i, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return
c:
	Fn9208(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = m.G0
	c = S - 80
	m.G0 = c
	x = 12
	y = 0
	base.MemoryFill(m, c+x, y, int32(68))
	l = d + x
	if l != 0 {
		goto n
	}
	z = y
o:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(z)
	if k != 0 {
		goto p
	}
	A = 5
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	B = Fn9238(m, s, 7, 0, c+8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if B == 0 {
		goto r
	}
	C = B
s:
	m.G0 = c + 80
	Fn9211(m, s)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if C == 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
v:
	k = base.B2i32(w != 0)
	goto c
w:
	k = 0
	goto c
g:
	n = 2
	Fn9524(m, n, n)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		g = 1
		h = e
		i = e
		j = 0
		goto d
	}
a:
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if t == 3 {
		k = 1
		goto c
	}
	u = 2
	if t == u {
		goto w
	}
	v = l0 - -64
	w = Fn9545(m, v, 2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if w != 2 {
		goto v
	}
	g = 9
	h = v
	i = u
	j = 2
	goto d
h:
	J = *(*int32)(unsafe.Add(a, _consts[111]))
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if J == K {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[112]))
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if L == N {
		goto e
	}
	Fn9532(m, 1, 8868169, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto i
j:
	q = 1
	goto k
l:
	r = 0
	goto m
n:
	z = 2
	goto o
p:
	A = 6
	goto q
r:
	if l != 0 {
		goto x
	}
y:
	V = *(*int32)(unsafe.Add(a, uint32(c)+72))
	C = V
	goto s
x:
	U = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	goto y
z:
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if X != 0 {
		goto A
	}
B:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Z&64 != 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	D = aa - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto f
	}
	Fn9438(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
t:
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b != 0 {
		goto z
	}
	goto u
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ac&64 != 0 {
		goto D
	}
	E = 262
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	goto b
A:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if Y != 0 {
		goto C
	}
	goto B
D:
	E = 6
	goto E
}
func Fn7966(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, b, h, J, i, K, L, u, v, N, w, e, x, y, z int32
	var A, O, j, k, l, n, P, o, f, p, q, Q, d, R, S, B int32
	var C, T, U, V, W, D, E, X, Y, Z, aa, r, ab, F int32
	var G, H, I, s, t, ac, ad, ae, af int64
	_ = R
	g = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(h) {
		goto f
	}
	if h == 0 {
		goto g
	}
	i = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 6 {
		goto h
	}
	u = 1
	v = Fn9542(m, i, u)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if v != 0 {
		w = v
		goto d
	}
	j = i
	k = u
	l = 4
	n = 9
e:
	Fn9525(m, n, k, 0, l, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
i:
	m.G0 = b - -64
	return
b:
	q = c + -16
	Q = m.G0
	d = Q - 16
	m.G0 = d
	if q != 0 {
		goto j
	}
k:
	m.G0 = d + 16
	s = *(*int64)(unsafe.Add(a, uint32(b)+56))
	t = *(*int64)(unsafe.Add(a, uint32(b)+48))
	ac = *(*int64)(unsafe.Add(a, _consts[113]))
	if t != ac {
		goto l
	}
	ad = *(*int64)(unsafe.Add(a, _consts[114]))
	if s == ad {
		goto b
	}
l:
	*(*int64)(unsafe.Add(a, _consts[114])) = s
	*(*int64)(unsafe.Add(a, _consts[113])) = t
	ae = base.I64_rem_s(s, int64(1048576))
	B = base.I32_wrap_i64(ae)
	C = base.I32_wrap_i64(t)
	if p != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	Z = Fn11845(m, 0, 8421500, c+-32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	r = Z
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	ab = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ab&64 != 0 {
		goto o
	}
	F = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	goto i
c:
	f = o
	p = 0
	goto b
q:
	f = e
	p = base.B2i32(A != 0)
	goto b
f:
	Fn9524(m, 0, 2)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		j = g
		k = g
		l = g
		n = 1
		goto e
	}
a:
	return
g:
	o = 9355702
	goto c
d:
	e = w + 16
	if h != 2 {
		o = e
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if x == 3 {
		f = e
		p = 1
		goto b
	}
	y = 2
	if x == y {
		o = e
		goto c
	}
	z = l0 - -64
	A = Fn9545(m, z, 2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if A != 2 {
		goto q
	}
	j = z
	k = 2
	l = y
	n = 9
	goto e
h:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	w = L
	goto d
j:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	R = Fn27713(m, 0, 1000, d+8)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(d)+8))
	H = 1000000000
	I = base.I64_div_u_s(G, H)
	*(*int64)(unsafe.Add(a, uint32(q))) = I
	S = base.I32_div_u_s(base.I32_wrap_i64(G-I*H), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(S)
	goto k
m:
	T = Fn4936(m, c+-20, 4, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != -1 {
		goto r
	}
	af = Fn4975(m, 25545718)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	D = base.I32_wrap_i64(af)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	E = D
s:
	*(*float64)(unsafe.Add(a, uint32(c+-48))) = base.F64_mul(base.F64_div(base.F64_convert_i32_u(E), float64(4.294967295e+09)), float64(10))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	X = Fn11845(m, 0, 9100413, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	r = X
	goto n
r:
	V = *(*int32)(unsafe.Add(a, uint32(b)+44))
	E = V
	goto s
o:
	F = 6
	goto p
}
func Fn8075(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, h, b, i, e, j, c, k, d, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, g int32
	f = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, f, f, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e == 0 {
		g = f
		goto c
	}
	c = Fn9457(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	d = Fn9493(m, 1, 32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, e, 0, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q == 6 {
		goto d
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, e, 0, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if v == 6 {
		goto f
	}
g:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+36))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 0, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if C == 6 {
		goto h
	}
i:
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+44))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, 0, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == -1 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if J == 6 {
		goto j
	}
k:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+52))
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, L, 0, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if R == 4 {
		goto l
	}
m:
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+60))
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, 0, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == -1 {
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Y == 6 {
		goto n
	}
o:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+68))
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, aa, 0, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == -1 {
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if af == 6 {
		goto p
	}
q:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+76))
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, ah, 0, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == -1 {
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if am == 6 {
		goto r
	}
s:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	m.T0[aq].(func(*base.Module, int32))(m, ao)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	Fn9438(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	g = d
c:
	m.G0 = b + 16
	return g
a:
	return 0
b:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+16))
	m.T0[av].(func(*base.Module, int32))(m, at)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	Fn9438(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn8076(m, d)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	g = 0
	goto c
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	goto g
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	goto i
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	goto k
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = S
	goto m
n:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Z
	goto o
p:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ag
	goto q
r:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = an
	goto s
}
func Fn8114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aa, d, g, h, e, ab, z, ac, o, p, A, B, C, i, D, j int32
	var E, k, f, ad, F, ae, q, r, G, H, I, l, J, n, K, af int32
	var L, N, ag, ah, b, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var c, at, O, au, P, av, aw, ax, ay, az, aA, aB, aC, Q, s, aD int32
	var R, t, u, v, S, T, U, w, V, x, y, W, aE, X, aF, Y int32
	var aG, Z, aH int32
	_, _ = ao, aB
	aa = m.G0
	d = aa - 32
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if h == e {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ab&1 != 0 {
		goto j
	}
	C = h
k:
	i = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(i == e)
	if i == e {
		j = D
		goto d
	}
	if i != 0 {
		C = i
		goto k
	}
	j = D
d:
	E = j
l:
	if E != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	f = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if k == f {
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if ad&1 != 0 {
		goto m
	}
	I = k
n:
	l = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = base.B2i32(l == f)
	if l == f {
		n = J
		goto e
	}
	if l != 0 {
		I = l
		goto n
	}
	n = J
e:
	K = n
o:
	if K != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = d + 32
	return
c:
	af = *(*int32)(unsafe.Add(a, uint32(g-4)))
	L = 2
	N = base.B2i32(l3 == L)
	ag = *(*int32)(unsafe.Add(a, uint32(g-8)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	b = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, af, L, N)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if b == 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	c = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, aq, 2, N)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if c == 0 {
		goto q
	}
	if c != b {
		goto r
	}
s:
	y = 3
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if W&64 != 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	X = aE - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X != 0 {
		goto f
	}
	if W&128 != 0 {
		goto t
	}
	Fn9438(m, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
f:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Y&64 != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = aG - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto b
	}
	if Y&128 != 0 {
		goto u
	}
	Fn9438(m, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
j:
	z = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if z == 0 {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+288))
	o = ac
	p = z - 1
w:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	B = base.B2i32(A == e)
	if A == e {
		j = B
		goto d
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto w
	}
	j = B
	goto d
v:
	E = 0
	goto l
m:
	F = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if F == 0 {
		goto x
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)+288))
	q = ae
	r = F - 1
y:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	H = base.B2i32(G == f)
	if G == f {
		n = H
		goto e
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto y
	}
	n = H
	goto e
x:
	K = 0
	goto o
a:
	return
p:
	aj = *(*int32)(unsafe.Add(a, _consts[115]))
	if aj != 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)+16))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	an = *(*int32)(unsafe.Add(a, _consts[116]))
	ao = Fn10001(m, an, 0, 8757044, d)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
z:
	Fn9513(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
q:
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if O&64 != 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	P = au - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto g
	}
	if O&128 != 0 {
		goto A
	}
	Fn9438(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
g:
	aw = *(*int32)(unsafe.Add(a, _consts[115]))
	if aw != 0 {
		goto B
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = az
	aA = *(*int32)(unsafe.Add(a, _consts[116]))
	aB = Fn10001(m, aA, 0, 8757044, d+16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
A:
	Fn27978(m, b)
	a = m.M
	goto g
B:
	Fn9513(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
r:
	Q = 2
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s != aD {
		y = Q
		goto h
	}
	R = 16
	t = 0
	if s == t {
		x = t
		goto i
	}
	u = b + R
	v = c + R
	S = s
C:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if T == U {
		goto D
	}
	x = T - U
i:
	if x != 0 {
		y = Q
		goto h
	}
	goto s
D:
	w = 1
	V = S - w
	if V != 0 {
		u = u + w
		v = v + w
		S = V
		goto C
	}
	x = t
	goto i
t:
	Fn27978(m, b)
	a = m.M
	goto f
u:
	Fn27978(m, c)
	a = m.M
	goto b
}
func Fn8174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, z, g, A, s, B, C, j, D, E, F, G, H, I, J, K int32
	var t, p, u, L, k, b, N, q, h, O, v, r, l, P, w, n int32
	var e, Q, R, i, S, T, f, U, x, V, W, o, X, y, Y, c int32
	d = 0
	z = m.G0
	g = z - 16
	m.G0 = g
	if 2 <= uint32(l1) {
		goto g
	}
	p = l0
h:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	L = Fn8277(m, u, p, 2147483647, g+12)
	a = m.M
	if L != 0 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 2147483647 {
		c = d
		goto a
	}
	b = Fn9485(m, k&-8+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	h = b + 16
	O = Fn8277(m, h, p, k+1, q)
	a = m.M
	if O == q {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if y&64 != 0 {
		c = d
		goto a
	}
	if y&128 != 0 {
		goto j
	}
	Fn9438(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	c = d
a:
	m.G0 = g + 16
	return c
g:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+172)))
	if A == 0 {
		goto k
	}
l:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if K != 0 {
		goto m
	}
	t = 0
n:
	p = l0 + t
	goto h
k:
	s = l0 + 168
	Fn8253(m, l0, s)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if C == 0 {
		goto c
	}
	j = l0 + 84
	D = Fn8239(m, j, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		c = d
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	G = Fn8257(m, j, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G == 0 {
		goto c
	}
	Fn8267(m, j, 23095016)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		base.MemoryFill(m, j, int32(0), int32(84))
		c = d
		goto a
	}
b:
	return 0
c:
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+172)) = uint8(J)
	goto l
m:
	t = 84
	goto n
i:
	if l2 == 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = 0
	if v == r {
		n = r
		goto d
	}
	l = v
p:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l+(h-1)))))
	if 35 != P {
		goto q
	}
	n = h + l - 1
d:
	if n == 0 {
		goto r
	}
	e = n - h
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Q&64 != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if R != 1 {
		goto e
	}
	i = Fn9490(m, b, 1, e, 24)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	T = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = T & -513
	o = i
f:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(e+o)+16)) = uint8(X)
	c = o
	goto a
o:
	c = b
	goto a
q:
	w = l - 1
	if w != 0 {
		l = w
		goto p
	}
	n = r
	goto d
r:
	c = b
	goto a
e:
	f = Fn9485(m, e&-8+24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	x = e + 1
	if x != 0 {
		goto s
	}
t:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if V&64 != 0 {
		o = f
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = W - 1
	o = f
	goto f
s:
	base.MemoryCopy(m, f+16, h, x)
	goto t
j:
	Fn27978(m, b)
	a = m.M
	c = d
	goto a
}
func Fn8306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, af, c, F, G, w, g, h, x, ag, ah, H, I, J, q, r int32
	var ai, aj, ak, K, y, L, z, i, j, A, al, am, N, O, P, s int32
	var t, an, ao, ap, Q, B, R, C, k, l, D, aq, ar, S, T, U int32
	var u, v, as, at, au, E, V, n, av, W, aw, b, ax, X, Y, Z int32
	var ay, aa, az, aA, ab, ac, aB, d, ad, aC, aD, aE, o, aF, aG, e int32
	var aH, ae, aI, aJ, p int32
	f = 0
	af = m.G0
	c = af - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	F = 9205381
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if G == f {
		q = F
		r = f
		goto c
	}
	w = l2 + 1
	g = F
	h = G
l:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if x == 0 {
		goto m
	}
	if h == x {
		goto f
	}
	ag = Fn27806(m, h)
	a = m.M
	ah = Fn27806(m, x)
	a = m.M
	if ag == ah {
		goto f
	}
	q = g
	r = h
c:
	ai = Fn27806(m, r)
	a = m.M
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ak = Fn27806(m, aj)
	a = m.M
	if ai-ak == 0 {
		E = 23096800
		goto g
	}
	K = 9088657
	y = 0
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if L == y {
		s = K
		t = y
		goto d
	}
	z = l2 + 1
	i = K
	j = L
n:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if A == 0 {
		goto o
	}
	if j == A {
		goto h
	}
	al = Fn27806(m, j)
	a = m.M
	am = Fn27806(m, A)
	a = m.M
	if al == am {
		goto h
	}
	s = i
	t = j
d:
	an = Fn27806(m, t)
	a = m.M
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ap = Fn27806(m, ao)
	a = m.M
	if an-ap == 0 {
		E = 23096812
		goto g
	}
	Q = 9164328
	B = 0
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if R == B {
		u = Q
		v = B
		goto e
	}
	C = l2 + 1
	k = Q
	l = R
p:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if D == 0 {
		goto q
	}
	if l == D {
		goto i
	}
	aq = Fn27806(m, l)
	a = m.M
	ar = Fn27806(m, D)
	a = m.M
	if aq == ar {
		goto i
	}
	u = k
	v = l
e:
	as = Fn27806(m, v)
	a = m.M
	at = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	au = Fn27806(m, at)
	a = m.M
	if as-au != 0 {
		goto r
	}
	E = 23096824
g:
	V = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if V != 0 {
		goto s
	}
r:
	n = Fn9485(m, l1&-8+24)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	W = n + 16
	if l1 != 0 {
		goto t
	}
u:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+W))) = uint8(aw)
	p = n
b:
	m.G0 = c + 16
	return p
s:
	b = Fn9485(m, l1&-8+24)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	if l1 != 0 {
		goto j
	}
	d = f
v:
	ad = b + 16
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+d))) = uint8(aC)
	if uint32(l1) <= uint32(d) {
		goto w
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aD&64 != 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if aE != 1 {
		goto k
	}
	o = Fn9490(m, b, 1, d, 24)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = d
	aG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aG & -513
	p = o
	goto b
x:
	q = I
	r = f
	goto c
m:
	q = g
	r = h
	goto c
f:
	H = 1
	I = g + H
	J = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if J != 0 {
		w = w + H
		g = I
		h = J
		goto l
	}
	goto x
y:
	s = O
	t = y
	goto d
o:
	s = i
	t = j
	goto d
h:
	N = 1
	O = i + N
	P = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if P != 0 {
		z = z + N
		i = O
		j = P
		goto n
	}
	goto y
z:
	u = T
	v = B
	goto e
q:
	u = k
	v = l
	goto e
i:
	S = 1
	T = k + S
	U = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if U != 0 {
		C = C + S
		k = T
		l = U
		goto p
	}
	goto z
a:
	return 0
t:
	base.MemoryCopy(m, W, l0, l1)
	goto u
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	X = 63
	Y = Fn7543(m, 0, l0, l1, c+12, c+8)
	a = m.M
	if 255 < uint32(Y) {
		goto A
	}
	Z = Y
B:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ay == -1 {
		goto C
	}
	aa = Z
D:
	az = m.T0[V].(func(*base.Module, int32) int32)(m, aa&65535)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(b+16+ab))) = uint8(az)
	ac = ab + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(aB) < uint32(l1) {
		goto j
	}
	d = ac
	goto v
A:
	Z = X
	goto B
C:
	aa = X
	goto D
w:
	p = b
	goto b
k:
	e = Fn9485(m, d&-8+24)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	ae = d + 1
	if ae != 0 {
		goto E
	}
F:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aI&64 != 0 {
		p = e
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ - 1
	p = e
	goto b
E:
	base.MemoryCopy(m, e+16, ad, ae)
	goto F
}
func Fn8552(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, e, c, h, A, B, S, i, C, p, f, q, g, r, T, U int32
	var s, D, E, F, j, k, V, W, X, G, H, l, t, n, u, b int32
	var Y, Z, aa, ab, ac, I, J, v, ad, K, ae, af, ag, ah, ai, aj int32
	var L, w, ak, al, N, x, am, an, O, ao, ap, P, o, aq, d int32
	var y, z, ar, Q int64
	_, _ = ag, ak
	R = m.G0
	e = R - 4176
	m.G0 = e
	c = -1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	A = 35
	B = Fn27947(m, h, A)
	a = m.M
	S = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if S == A {
		goto e
	}
	i = 0
f:
	if i == 0 {
		d = c
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if C != 0 {
		goto g
	}
	F = h
h:
	j = F
	k = 0
c:
	V = Fn27806(m, k)
	a = m.M
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	X = Fn27806(m, W)
	a = m.M
	G = Fn27955(m, i)
	a = m.M
	if G == 0 {
		d = c
		goto a
	}
	if V-X != 0 {
		goto i
	}
	H = 6
j:
	l = h + H
	t = Fn27955(m, l)
	a = m.M
	if 4095 < uint32(t) {
		d = c
		goto a
	}
	n = t - G
	if n != 0 {
		goto k
	}
l:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(e+16+n))) = uint8(u)
	b = Fn7854(m, l, n, u, u)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = Fn8907(m, e+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z != 0 {
		goto m
	}
	J = 16
	v = Fn27596(m, e+J, J, e+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if v != 0 {
		goto n
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ao&64 != 0 {
		d = c
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	P = ap - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		d = c
		goto a
	}
	o = c
d:
	Fn9438(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	d = o
a:
	m.G0 = e + 4176
	return d
e:
	i = B
	goto f
g:
	p = 9214059
	f = h
	q = 5
	g = C
o:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if r == 0 {
		j = f
		k = g
		goto c
	}
	if q == 0 {
		j = f
		k = g
		goto c
	}
	if g != r {
		goto p
	}
q:
	s = 1
	D = f + s
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if E != 0 {
		p = p + s
		f = D
		q = q - s
		g = E
		goto o
	}
	F = D
	goto h
p:
	T = Fn27806(m, g)
	a = m.M
	U = Fn27806(m, r)
	a = m.M
	if T != U {
		j = f
		k = g
		goto c
	}
	goto q
i:
	H = 0
	goto j
k:
	base.MemoryCopy(m, e+16, l, n)
	goto l
b:
	return 0
m:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ab&64 != 0 {
		d = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	I = ac - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I == 0 {
		o = c
		goto d
	}
	d = c
	goto a
n:
	base.MemoryFill(m, l1, int32(0), int32(144))
	K = 1
	ae = Fn27663(m, v, i+K, K, e+4112)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = Fn27526(m, v)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if ae != 0 {
		goto r
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l+t-1))))
	y = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(l1)+104)) = y
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = y
	z = -1
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = -1
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = z
	ar = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	ak = base.B2i32(w == 47)
	if w == 47 {
		goto s
	}
	Q = ar
t:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = Q
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if w == 47 {
		goto u
	}
	N = 32768
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = al | N
	x = 0
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if am&64 != 0 {
		d = x
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	O = an - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O == 0 {
		o = x
		goto d
	}
	d = x
	goto a
r:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ai&64 != 0 {
		d = c
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	L = aj - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L == 0 {
		o = c
		goto d
	}
	d = c
	goto a
s:
	Q = 0
	goto t
u:
	N = 16384
	goto v
}
func Fn8684(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, o, p, g, q, d, r, s, h, t, u, v, w, x, y, b int32
	var i, z, e, A, B, C, D, E, F, G, j, H, I, J, K, L int32
	var N, O, k, P, Q, R, S, T, l, U, V, W, X, Y, Z, aa int32
	var n, ab, ac, ad, ae, af, ag, ah, f, ai int32
	var aj, ak, al int64
	_ = J
	c = l1
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, _consts[120]))
	q = *(*int32)(unsafe.Add(a, _consts[121]))
	d = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, 1, g<<2+12, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
c:
	f = 0
d:
	ai = m.G0
	m.G0 = ai + 32
	return f
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	s = *(*int32)(unsafe.Add(a, _consts[121]))
	h = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, 1, g<<2+864, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h == 0 {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(c)
	w = *(*int32)(unsafe.Add(a, _consts[122]))
	x = m.T0[w].(func(*base.Module) int32)(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	i = b + 132
	Fn8603(m, i, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = b + 720
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	e = b + 88
	Fn8600(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.T0[C].(func(*base.Module, int32))(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+860)) = uint8(c)
	E = *(*int32)(unsafe.Add(a, _consts[123]))
	F = m.T0[E].(func(*base.Module) int32)(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+856)) = F
	aj = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+828)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+836)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+844)) = al
	j = b + 692
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 25490016
	H = *(*int32)(unsafe.Add(a, uint32(b)+856))
	I = *(*int32)(unsafe.Add(a, uint32(H)+164))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn8828(m, b+780, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+780))
	O = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if l0 != 0 {
		goto h
	}
	k = 25490404
i:
	P = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, c, N, O)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	S = *(*int32)(unsafe.Add(a, uint32(b)+780))
	T = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if l0 != 0 {
		goto j
	}
	l = 25490404
k:
	U = *(*int32)(unsafe.Add(a, uint32(l)+16))
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, S, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	X = *(*int32)(unsafe.Add(a, _consts[124]))
	Y = m.T0[X].(func(*base.Module, int32, int32) int32)(m, b, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	aa = *(*int32)(unsafe.Add(a, _consts[125]))
	n = m.T0[aa].(func(*base.Module) int32)(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = n
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if ac == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ad == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ae == 0 {
		goto b
	}
	if n == 0 {
		goto b
	}
	f = d
	goto d
g:
	u = *(*int32)(unsafe.Add(a, _consts[126]))
	m.T0[u].(func(*base.Module, int32, int32))(m, d, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 0
	goto d
h:
	k = l0
	goto i
j:
	l = l0
	goto k
b:
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	m.T0[ag].(func(*base.Module, int32))(m, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8757(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, G, i, b, p, q, H, I, J, r, K, L, N, O, d, j int32
	var e, s, c, t, u, v, w, k, x, y, z, P, Q, R, S, T int32
	var U, V, W, A, X, Y, Z, B, aa, l, C, n, D, ab, ac, ad int32
	var ae, o, f, g, h, E, af int32
	var ag, ah, ai, aj int64
	_ = R
	F = m.G0
	m.G0 = F - 32
	G = m.G0
	if G < 0 {
		goto f
	}
	i = 1
	if l0 == 0 {
		h = i
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		h = i
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p == 0 {
		h = i
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	H = *(*int32)(unsafe.Add(a, uint32(q)+556))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	m.T0[I].(func(*base.Module, int32))(m, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(p)+128))
	K = *(*int32)(unsafe.Add(a, uint32(r)+556))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	m.T0[L].(func(*base.Module, int32))(m, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if O == 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if j == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e == 0 {
		goto b
	}
	s = 0
	if e != 1 {
		goto h
	}
	x = s
i:
	y = j + x*24
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if z&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = z & -2
b:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+160))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+696))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, d+692)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 1 {
		o = 0
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(A)+852))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+56))
	B = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, A, X)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if B != 1 {
		o = B
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	C = *(*int32)(unsafe.Add(a, uint32(l)+556))
	n = *(*int32)(unsafe.Add(a, uint32(d)+128))
	D = *(*int32)(unsafe.Add(a, uint32(n)+520))
	if D != 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	m.T0[ad].(func(*base.Module, int32))(m, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
e:
	o = 1
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g = *(*int32)(unsafe.Add(a, uint32(d)+84))
	ag = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f))) = aj
	h = o
c:
	E = h
k:
	af = m.G0
	m.G0 = af + 32
	return E
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	E = 0
	goto k
h:
	c = j + 44
	t = s
l:
	u = c - 24
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v&1 != 0 {
		goto m
	}
n:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w&1 != 0 {
		goto o
	}
p:
	k = t + 2
	if e&-2 != k {
		c = c + 48
		t = k
		goto l
	}
	if e&1 == 0 {
		goto b
	}
	x = k
	goto i
m:
	*(*int32)(unsafe.Add(a, uint32(u))) = v & -2
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = w & -2
	goto p
j:
	ab = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.T0[ab].(func(*base.Module, int32, int32, int32, int32))(m, l, D, n+513, n)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn8848(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, e, k, c, b, i, t, u, v, l, f, w, x, y, j, z int32
	var A, B, C, D, n, E, F, G, H, I, d, J, o, K, L, N int32
	var p, O, P, q, g, Q, R, S, T, h, U, V, W, r int32
	var X, Y, Z, aa int64
	s = m.G0
	e = s - 16
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(t)+36))
	m.T0[u].(func(*base.Module, int32, int32, int32))(m, c, b, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if l != 1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[128]))
	if f == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w == 13 {
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(f)+112))
	*(*int64)(unsafe.Add(a, uint32(f)+112)) = X + 1
b:
	if b == 0 {
		goto c
	}
	if l == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x == 13 {
		goto c
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y + 1
c:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if y != 0 {
		goto g
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)+52))
	C = m.T0[B].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c, k, e+11, 1, b, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = C
f:
	if h != 0 {
		r = h
		goto i
	}
j:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	m.T0[V].(func(*base.Module, int32, int32))(m, l0+692, 6)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = 0
i:
	m.G0 = e + 16
	return r
a:
	return 0
k:
	n = j + 5
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(E) < uint32(n) {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	d = I
m:
	if d == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(J)
	o = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if o != 0 {
		goto n
	}
o:
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(L)+52))
	p = m.T0[N].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c, k, d, j+1, b, i)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == P {
		h = p
		goto f
	}
	q = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if q != 1 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[128]))
	if g == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if Q == 49 {
		goto d
	}
	Z = *(*int64)(unsafe.Add(a, uint32(g)+400))
	*(*int64)(unsafe.Add(a, uint32(g)+400)) = Z + 1
d:
	if b == 0 {
		goto e
	}
	if q == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if R == 49 {
		goto e
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aa + 1
e:
	S = *(*int32)(unsafe.Add(a, _consts[130]))
	m.T0[S].(func(*base.Module, int32))(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = p
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if j != 0 {
		goto k
	}
	goto h
l:
	F = *(*int32)(unsafe.Add(a, _consts[129]))
	G = m.T0[F].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = G
	goto m
n:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	base.MemoryCopy(m, d+5, K, o)
	goto o
}
func Fn9107(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var a4, c, af, T, ag, ah, n, a5, ai, b, a6, aj, a7, z, A, ak int32
	var a8, a9, U, ba, V, W, al, am, h, d, B, C, an, bb, bc, o int32
	var ao, ap, aq, D, p, ar, as, q, at, au, E, av, r, aw, ax, s int32
	var ay, X, F, t, az, aA, u, aB, aC, aD, f, e, g, i, bd, G int32
	var H, Y, Z, aE, aa, aF, aG, ab, v, w, x, j, k, l, I, J int32
	var aH, aI, ac, aJ, aK, aL, K, L, be, aM, bf, bg, N, O, aN, bh int32
	var bi, bj, P, ad, aO, aP, Q, aQ, aR, aS, aT, ae, bk, aU, aV, aW int32
	var aX, aY, R, S, aZ, a0, a1, a2, bl, a3, bm, y int32
	_ = bf
	a4 = m.G0
	c = a4 - 16
	m.G0 = c
	af = l1 >> 31
	T = l1 ^ af - af + 1
	if base.F64_eq(l0, float64(0)) != 0 {
		goto i
	}
	b = Fn11791(m, l0, l4|2, l1, l2, l3, c+12)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aj == 9999 {
		goto k
	}
	al = 0
	if l4 != 0 {
		goto l
	}
	am = al
m:
	h = am + T
	d = Fn27977(m, h+1)
	a = m.M
	if d == 0 {
		goto n
	}
	if h == 0 {
		goto o
	}
	o = h - 1
	if (d^b)&3 != 0 {
		goto p
	}
	ao = 0
	if b&3 == ao {
		goto f
	}
	if o == 0 {
		goto f
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ap)
	if ap == 0 {
		goto q
	}
	aq = 1
	D = d + aq
	p = h - 2
	ar = 0
	as = base.B2i32(p != ar)
	q = b + aq
	if q&3 == ar {
		f = D
		e = q
		g = p
		i = as
		goto a
	}
	if p == 0 {
		f = D
		e = q
		g = p
		i = as
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(at)
	if at == 0 {
		j = D
		k = q
		l = p
		goto b
	}
	au = 2
	E = d + au
	av = 3
	r = h - av
	aw = 0
	ax = base.B2i32(r != aw)
	s = b + au
	if s&av == aw {
		f = E
		e = s
		g = r
		i = ax
		goto a
	}
	if r == 0 {
		f = E
		e = s
		g = r
		i = ax
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ay)
	if ay == 0 {
		j = E
		k = s
		l = r
		goto b
	}
	X = 3
	F = d + X
	t = h - 4
	az = 0
	aA = base.B2i32(t != az)
	u = b + X
	if u&X == az {
		f = F
		e = u
		g = t
		i = aA
		goto a
	}
	if t == 0 {
		f = F
		e = u
		g = t
		i = aA
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aB)
	if aB == 0 {
		j = F
		k = u
		l = t
		goto b
	}
	aC = 4
	aD = h - 5
	f = d + aC
	e = b + aC
	g = aD
	i = base.B2i32(aD != 0)
a:
	if i == 0 {
		K = f
		L = e
		goto d
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bd == 0 {
		v = f
		w = e
		x = g
		goto e
	}
	if uint32(g) < 4 {
		v = f
		w = e
		x = g
		goto e
	}
	G = f
	H = e
	Y = g
r:
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	aE = -2139062144
	if (16843008-Z|Z)&aE != aE {
		j = G
		k = H
		l = Y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z
	aa = 4
	aF = G + aa
	aG = H + aa
	ab = Y - aa
	if 3 < uint32(ab) {
		G = aF
		H = aG
		Y = ab
		goto r
	}
	v = aF
	w = aG
	x = ab
e:
	if x == 0 {
		K = v
		L = w
		goto d
	}
	j = v
	k = w
	l = x
b:
	I = j
	J = k
	aH = l
s:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aI)
	if aI == 0 {
		K = I
		L = J
		goto d
	}
	ac = 1
	aJ = I + ac
	aK = J + ac
	aL = aH - ac
	if aL != 0 {
		I = aJ
		J = aK
		aH = aL
		goto s
	}
	K = aJ
	L = aK
d:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(be)
	aM = L
t:
	bf = Fn27955(m, aM)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + (bg - b)
	N = b - 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(1) << (uint(O) % 32)
	if 8 <= O {
		goto u
	}
	aN = O << 2
	bh = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(N))) = bh
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[131]))) = N
v:
	bi = *(*int32)(unsafe.Add(a, _consts[132]))
	if bi == b {
		goto w
	}
x:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = bj
	ad = d
	aO = h
y:
	aP = ad + aO
	Q = aP + (P ^ -1)
	if Q != 0 {
		goto z
	}
	a3 = P
A:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(bm)
	y = ad
c:
	m.G0 = c + 16
	return y
i:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(l2))) = l4 ^ 1
	if l1 != 0 {
		goto B
	}
	ah = 2
C:
	n = Fn27977(m, ah)
	a = m.M
	if n == 0 {
		y = ag
		goto c
	}
	a5 = 48
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(a5)
	ai = n + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ai
	if l1 != 0 {
		P = ai
		ad = n
		aO = T
		goto y
	}
	y = n
	goto c
B:
	ah = T
	goto C
j:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	z = b - 4
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(1) << (uint(A) % 32)
	if 8 <= A {
		goto D
	}
	ak = A << 2
	a8 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(z))) = a8
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[131]))) = z
E:
	a9 = *(*int32)(unsafe.Add(a, _consts[132]))
	if a9 == b {
		goto F
	}
G:
	if a7 == 73 {
		goto H
	}
	U = 9074716
I:
	ba = Fn27955(m, U)
	a = m.M
	V = ba + 1
	W = Fn27977(m, V)
	a = m.M
	if W == 0 {
		goto g
	}
	if V == 0 {
		goto g
	}
	base.MemoryCopy(m, W, U, V)
g:
	y = W
	goto c
D:
	Fn27978(m, z)
	a = m.M
	goto E
F:
	*(*int32)(unsafe.Add(a, _consts[132])) = 0
	goto G
H:
	U = 9099271
	goto I
l:
	am = aj
	goto m
n:
	B = b - 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(1) << (uint(C) % 32)
	if 8 <= C {
		goto J
	}
	an = C << 2
	bb = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(B))) = bb
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[131]))) = B
K:
	bc = *(*int32)(unsafe.Add(a, _consts[132]))
	if bc == b {
		goto L
	}
M:
	y = al
	goto c
J:
	Fn27978(m, B)
	a = m.M
	goto K
L:
	*(*int32)(unsafe.Add(a, _consts[132])) = 0
	goto M
o:
	aM = b
	goto t
p:
	v = d
	w = b
	x = o
	goto e
f:
	f = d
	e = b
	g = o
	i = base.B2i32(o != ao)
	goto a
q:
	j = d
	k = b
	l = o
	goto b
u:
	Fn27978(m, N)
	a = m.M
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[132])) = 0
	goto x
z:
	aQ = Q & 3
	if aQ != 0 {
		goto N
	}
	aW = Q
O:
	if 3 <= uint32(aP-P-2) {
		goto P
	}
h:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = bl
	goto A
N:
	aR = Q
	aS = aQ
Q:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aT + ae
	bk = 48
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(bk)
	aU = aR - ae
	aV = aS - ae
	if aV != 0 {
		aR = aU
		aS = aV
		goto Q
	}
	aW = aU
	goto O
P:
	aX = aW
R:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aY + R
	S = 48
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(S)
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aZ + R
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(S)
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a0 + R
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(S)
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a1 + R
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(S)
	a2 = aX - 4
	if a2 != 0 {
		aX = a2
		goto R
	}
	goto h
	goto h
}
func Fn9168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, y, b, z, p, c, o, A, h, B, C, e, D, q, r int32
	var E, F, k, G, H, i, I, J, f, K, s, t, u, v, L, N int32
	var l, w, O, n, P, x, g int32
	if l1 != 10 {
		goto h
	}
	switch l2 {
	case 0:
		g = l2
		goto a
	case 1:
		goto i
	default:
	}
h:
	g = -2
a:
	return g
i:
	j = -1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if y&1 != 0 {
		g = j
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = z & 64
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(c) <= uint32(o) {
		goto j
	}
	if p != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H != 1 {
		goto c
	}
	i = Fn9502(m, b, 1, c, 24)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if i == 0 {
		g = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	J = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = J & -513
	l = i
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	w = c - o
	if w != 0 {
		goto k
	}
l:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	n = O
e:
	P = *(*int32)(unsafe.Add(a, uint32(n)+12))
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(n+P)+16)) = uint8(x)
	return x
j:
	if p != 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A != 1 {
		goto f
	}
	h = Fn9502(m, b, 1, c, 24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if h == 0 {
		g = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = C & -513
	k = h
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(G) <= uint32(c) {
		n = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	n = k
	goto e
f:
	e = Fn9497(m, c&-8+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if e == 0 {
		g = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	q = c + 1
	if q != 0 {
		goto m
	}
n:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if E&64 != 0 {
		k = e
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = F - 1
	k = e
	goto g
b:
	return 0
m:
	r = 16
	base.MemoryCopy(m, e+r, b+r, q)
	goto n
c:
	f = Fn9497(m, c&-8+24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if f == 0 {
		g = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(c) < uint32(s) {
		goto o
	}
	t = s
p:
	u = t + 1
	if u != 0 {
		goto q
	}
r:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if L&64 != 0 {
		l = f
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = N - 1
	l = f
	goto d
o:
	t = c
	goto p
q:
	v = 16
	base.MemoryCopy(m, f+v, b+v, u)
	goto r
k:
	base.MemoryFill(m, l+o+16, int32(0), w)
	goto l
}
func Fn9407(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, q, r, s, t, u, v, w, e, c, g, h, f, d, x, y int32
	var i, j, b, k, z, A, l, B, n, C, o, D int32
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	switch p - 42 {
	case 0, 120:
		goto c
	case 1, 2, 4, 5, 35, 83, 109, 110, 127, 156, 161, 166:
		goto d
	default:
	case 36, 84:
		goto e
	case 65:
		goto f
	case 145, 146, 153:
		goto g
	}
a:
	return
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e = *(*int32)(unsafe.Add(a, uint32(v+w<<4)))
	c = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = 1
	f = g<<(uint(h)%32)&8 ^ 24
	d = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if c&h != 0 {
		goto h
	}
	i = d
	j = c
i:
	if c == 1 {
		goto b
	}
	b = i
	k = j
j:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if z != 0 {
		goto k
	}
l:
	l = b + (0 - g<<1&8)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l+32))))
	if B != 0 {
		goto m
	}
n:
	o = k - 2
	if o != 0 {
		b = b + f + f
		k = o
		goto j
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l2 + D - l1
	goto a
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if t&1 != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l2 + s - l1
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = q
	return
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if x != 0 {
		goto o
	}
p:
	i = d + f
	j = c - 1
	goto i
o:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l2 + y - l1
	goto p
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l2 + A - l1
	goto l
m:
	n = l + 24
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = l2 + C - l1
	goto n
}
func Fn9512(m *base.Module, l0 int32) {
	a := m.M
	var s, t, b, u, c, e, v, w, j, x, f, y, g, z, A, B int32
	var i, C, k, h, D, l, n, o, d, p, E, q, F, r, G, H int32
	var I, J, K, L, N, O int32
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < 0 {
		goto e
	}
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[133]))
	if l0 == b {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+232)))
	c = l0 - u
	e = c & 2097151
	if e == 0 {
		goto f
	}
	j = c & -2097152
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if x != b {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(j|int32(uint32(e)>>10)&2044)+432))
	if f < 0 {
		goto h
	}
	if uint32(f) <= 1073741823 {
		goto i
	}
	g = f << 12 & 4190208
c:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+230)))
	if z != 1 {
		goto d
	}
	if g == 0 {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+231)))
	base.MemoryFill(m, c, A, g)
d:
	if e == 0 {
		goto j
	}
	i = c & -2097152
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if C != b {
		goto k
	}
	k = int32(uint32(e) >> 12)
	h = *(*int32)(unsafe.Add(a, uint32(i|k<<2)+432))
	if h < 0 {
		goto l
	}
	if uint32(h) <= 1073741823 {
		goto m
	}
	if c&4095 != 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = h & 1023
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F - r<<12
	Fn9451(m, b, i, k, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	O = m.G0
	m.G0 = O + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn9435(m, 8903246)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn9435(m, 8903246)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn9435(m, 9238065)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn9435(m, 8903246)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn9435(m, 8903246)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn9435(m, 8903246)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	v = Fn9455(m, b, c)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		g = v
		goto c
	}
a:
	return
h:
	y = *(*int32)(unsafe.Add(a, uint32(f&31<<2)+uint32(_consts[134])))
	g = y
	goto c
j:
	Fn9450(m, b, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = h << 2 & 124
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D - n
	o = b + l
	d = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if c == d {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	p = c + n - 4
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = 8
	*(*int32)(unsafe.Add(a, uint32(p))) = E ^ (p ^ (int32(uint32((d^base.I32_rotr(d, int32(16)))&-16711936)>>(uint(q)%32)) ^ base.I32_rotr(d, q)))
	*(*int32)(unsafe.Add(a, uint32(o+20))) = c
	goto b
}
func Fn9564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, b, n, o, A, B, p, C, l, D, q, E, F, G, H, f int32
	var g, h, r, I, J, K, L, N, O, i, P, Q, R, S, d, e int32
	var T, s, t, U, u, v, V, W, X, w, c, Y, Z, aa, x, ab int32
	var y, ac, j, ad, ae, af, k int32
	var ag, ah, ai int64
	z = m.G0
	b = z - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if n&262143 != 1022 {
		goto h
	}
	o = 0
i:
	if o == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if p&65280 != 0 {
		goto k
	}
l:
	q = -1
	E = Fn10028(m, b, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == -1 {
		goto m
	}
	H = m.G0
	f = H - 16
	m.G0 = f
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if int32(uint32(h)>>(uint(r)%32))&g != 0 {
		j = g
		goto c
	}
	if h&29392896 == 0 {
		i = h
		goto f
	}
	if r != 8 {
		i = h
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ag = *(*int64)(unsafe.Add(a, uint32(l0+28)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ag
	L = Fn10066(m, I, f+8, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		j = g
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = O
f:
	if i&32 == 0 {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if P != 4 {
		goto g
	}
	Q = Fn10058(m, i, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 0 {
		j = g
		goto c
	}
g:
	S = m.G0
	d = S - 32
	m.G0 = d
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ah
	e = Fn9850(m, d+24)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if s == 10 {
		goto n
	}
	u = b
	v = s
o:
	switch v&255 - 2 {
	case 0, 1, 16:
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
	case 17:
		goto B
	default:
		w = 8710061
	}
C:
	c = w
a:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	Fn11871(m, 9035473, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x&64 != 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	y = ab - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto d
	}
	if x&128 != 0 {
		goto D
	}
	Fn9438(m, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
d:
	m.G0 = d + 32
	j = 0
c:
	m.G0 = f + 16
	if j == 0 {
		goto E
	}
	Fn11796(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af
	ai = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	k = 0
e:
	m.G0 = b + 16
	return k
h:
	o = n & 33554431
	goto i
j:
	A = Fn10028(m, l0, l2)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		k = A
		goto e
	}
b:
	return 0
k:
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = D + 1
	goto l
m:
	Fn11796(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	k = q
	goto e
p:
	w = 8704188
	goto C
w:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	c = 8493834
	goto a
A:
	c = 8894789
	goto a
z:
	c = 8890053
	goto a
t:
	c = 8414624
	goto a
y:
	c = 8837936
	goto a
x:
	c = 8838188
	goto a
v:
	c = 8868385
	goto a
s:
	c = 8757634
	goto a
r:
	c = 8493975
	goto a
q:
	c = 8459706
	goto a
u:
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	c = X + 16
	goto a
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	u = t + 8
	v = U
	goto o
D:
	Fn27978(m, e)
	a = m.M
	goto d
E:
	Fn11796(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	k = q
	goto e
}
func Fn9594(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, i, g, K, h, n, j, L, o, p, f, x, q, y, r, z int32
	var s, A, B, C, t, N, D, u, E, F, k, O, d, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, l int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, c, v int32
	var av, G, aw, e int32
	var b, H, w, I float64
	J = m.G0
	i = J - 16
	m.G0 = i
	g = -1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch K - 1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	default:
	case 8:
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, _consts[135]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+184))
	Fn11870(m, ar, l1, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	e = g
c:
	m.G0 = i + 16
	return e
b:
	if c == 0 {
		e = g
		goto c
	}
	v = 0
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if av == v {
		e = v
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aw + 1
	e = v
	goto c
e:
	at = Fn11285(m, l0, h, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	c = at
	goto b
h:
	Fn11863(m, 8192, 8940111, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	if am != 0 {
		e = g
		goto c
	}
	an = *(*int32)(unsafe.Add(a, _consts[11]))
	ao = Fn11285(m, l0, an, l2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	c = ao
	goto b
l:
	b = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(b)<<1) {
		goto o
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto p
	}
	l = base.I32_trunc_sat_f64_s(b)
g:
	if base.F64_lt(b, float64(-2.147483648e+09)) != 0 {
		goto f
	}
	if base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto f
	}
	if base.F64_eq(b, base.F64_convert_i32_s(l)) != 0 {
		goto f
	}
	Fn11643(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
f:
	ai = *(*int32)(unsafe.Add(a, _consts[6]))
	if ai != 0 {
		e = g
		goto c
	}
	aj = Fn11302(m, l0, l, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	c = aj
	goto b
k:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = Fn11302(m, l0, ac, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = ad
	goto b
j:
	aa = Fn11302(m, l0, 1, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = aa
	goto b
i:
	Y = Fn11302(m, l0, 0, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = Y
	goto b
n:
	Fn10087(m, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	if T != 0 {
		e = g
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+8))
	W = Fn11302(m, l0, V, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = W
	goto b
m:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = int32(*(*int8)(unsafe.Add(a, uint32(h)+16)))
	if 57 < n {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if n <= 47 {
		goto q
	}
r:
	o = h + 16
	p = i + 12
	f = 0
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	q = base.B2i32(x == 45)
	y = o + q
	r = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if base.B2i32(r == 48)&base.B2i32(2 <= uint32(j)) != 0 {
		d = f
		goto d
	}
	z = j - q
	if 10 < z {
		d = f
		goto d
	}
	if base.B2i32(z == 10)&base.B2i32(51 <= r) != 0 {
		d = f
		goto d
	}
	s = r - 48
	*(*int32)(unsafe.Add(a, uint32(p))) = s
	if x == 45 {
		goto s
	}
	A = 1
t:
	if j != A {
		goto u
	}
	k = s
v:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if O == 45 {
		goto w
	}
	if k < 0 {
		d = f
		goto d
	}
x:
	d = 1
d:
	if d == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Q = Fn11302(m, l0, P, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = Q
	goto b
q:
	if n != 45 {
		goto e
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if uint32((L-58)&255) < 246 {
		goto e
	}
	goto r
s:
	A = 2
	goto t
u:
	B = q ^ -1 + j
	C = s
	t = y + 1
y:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	D = (N - 48) & 255
	if 9 < uint32(D) {
		d = f
		goto d
	}
	u = C*10 + D
	*(*int32)(unsafe.Add(a, uint32(p))) = u
	E = 1
	F = B - E
	if F != 0 {
		B = F
		C = u
		t = t + E
		goto y
	}
	k = u
	goto v
w:
	if k-1 < 0 {
		d = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0 - k
	goto x
a:
	return 0
o:
	Fn11644(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	l = 0
	goto g
p:
	Fn11644(m, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	H = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), H)), b)
	if base.F64_lt(w, float64(0)) != 0 {
		goto z
	}
	I = w
A:
	l = base.I32_trunc_sat_f64_u(I)
	goto g
z:
	I = base.F64_add(base.F64_ceil(w), H)
	goto A
}
func Fn9741(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, o, p, q, g, c, d, r, s, t, u, e, v, h, i int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S int32
	var T, U, j, k, l, n, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	var af int64
	f = m.G0
	b = f + -64
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto b
	}
	q = m.G0
	g = 16
	c = q - g
	m.G0 = c
	d = f + -56
	r = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(r)
	s = int32(*(*uint16)(unsafe.Add(a, _consts[137])))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(s)
	T = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = T
	t = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	U = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = U
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	u = m.G0
	e = u - g
	m.G0 = e
	v = *(*int32)(unsafe.Add(a, _consts[141]))
	h = Fn27713(m, v, 1, e+8)
	a = m.M
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	k = *(*int64)(unsafe.Add(a, uint32(e)+8))
	l = 1000000000
	n = base.I64_div_u_s(k, l)
	*(*int64)(unsafe.Add(a, uint32(c))) = n
	V = k - n*l
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(V)
d:
	m.G0 = e + 16
	W = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	X = *(*int64)(unsafe.Add(a, uint32(c)))
	Y = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aa
	ab = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = W + X*1000000000 - ab
	i = 16
	m.G0 = c + i
	w = Fn11256(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	Fn9574(m, l1, 8759208, 7, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	Fn9574(m, l1, 8905830, 9, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	Fn9574(m, l1, 8710173, 4, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9572(m, l1, 8523535, 4, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9572(m, l1, 8907395, 9, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9572(m, l1, 8885280, 9, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9572(m, l1, 8772617, 11, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9572(m, l1, 8501922, 5, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+32))
	Fn9575(m, l1, 8819843, 16, base.F64_div(base.F64_convert_i64_u(ac), float64(1e+09)))
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+40))
	Fn9575(m, l1, 8819757, 14, base.F64_div(base.F64_convert_i64_u(ad), float64(1e+09)))
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+48))
	Fn9575(m, l1, 8819741, 15, base.F64_div(base.F64_convert_i64_u(ae), float64(1e+09)))
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+56))
	Fn9575(m, l1, 8819964, 9, base.F64_div(base.F64_convert_i64_u(af), float64(1e+09)))
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	m.G0 = b - -64
	return
b:
	Fn9523(m)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto e
	}
a:
	return
c:
	*(*int32)(unsafe.Add(a, _consts[13])) = h
	goto d
}
func Fn9874(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, J, k, K, L, f, s, t, u, o, v, N, O, P, g, p int32
	var w, Q, x, R, S, T, l, y, z, U, A, V, B, d, e, W int32
	var h, X, C, D, Y, Z, aa, ab, q, ac, ad, n, ae, af, r, E int32
	var F, i, G, ag, ah, ai, aj, ak, al, am, H, an, ao, I, j, b int32
	var ap, aq int32
	c = 0
	J = m.G0
	k = J - 16
	m.G0 = k
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if K != 64 {
		b = c
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if L != 6 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	t = *(*int32)(unsafe.Add(a, _consts[135]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+260))
	o = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if s == o {
		goto h
	}
	g = s
	p = t
i:
	w = *(*int32)(unsafe.Add(a, uint32(p)+264))
	Q = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if Q == g {
		goto j
	}
	l = g
	y = p
k:
	z = *(*int32)(unsafe.Add(a, uint32(y)+84))
	U = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if U != l {
		goto l
	}
	A = 16
	V = Fn11669(m, f+A, l, z+A, l)
	a = m.M
	if V != 0 {
		goto m
	}
	B = 3
n:
	d = B
e:
	if d != 0 {
		goto o
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ak != 6 {
		goto p
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	H = Fn9878(m, al, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if ao&64 != 0 {
		goto q
	}
	I = 262
r:
	j = I
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	b = 1
a:
	m.G0 = k + 16
	return b
p:
	Fn11865(m, 64, 8825482, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn11865(m, 64, 8825482, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	v = 16
	N = Fn11669(m, f+v, o, u+v, o)
	a = m.M
	if N != 0 {
		O = *(*int32)(unsafe.Add(a, _consts[135]))
		P = *(*int32)(unsafe.Add(a, uint32(f)+12))
		g = P
		p = O
		goto i
	}
	d = 1
	goto e
j:
	x = 16
	R = Fn11669(m, f+x, g, w+x, g)
	a = m.M
	if R != 0 {
		S = *(*int32)(unsafe.Add(a, _consts[135]))
		T = *(*int32)(unsafe.Add(a, uint32(f)+12))
		l = T
		y = S
		goto k
	}
	d = 2
	goto e
l:
	d = 0
	goto e
m:
	B = 0
	goto n
o:
	e = *(*int32)(unsafe.Add(a, _consts[146]))
	if e == 0 {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if W&64 != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[147]))
	if h == 0 {
		goto s
	}
	if d != 2 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if Z&2 != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aa != 0 {
		goto t
	}
	Fn11865(m, 64, 8462797, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if ag&64 != 0 {
		b = c
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if ah&2 != 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ai&64 != 0 {
		j = 6
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aj + 1
	j = 262
	goto d
t:
	F = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if F == 0 {
		b = c
		goto a
	}
	i = F
	G = h
	goto f
c:
	switch d - 2 {
	case 0:
		goto u
	case 1:
		b = c
		goto a
	default:
	}
	q = *(*int32)(unsafe.Add(a, _consts[147]))
	if q == 0 {
		b = c
		goto a
	}
	if e == 0 {
		b = c
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if ac&64 != 0 {
		b = c
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if ad&2 != 0 {
		b = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if ae&64 != 0 {
		j = 6
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	j = 262
	goto d
s:
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if X == 0 {
		goto c
	}
	if d == 2 {
		goto v
	}
	C = 8968277
w:
	if d == 1 {
		goto x
	}
	D = C
y:
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	Fn11865(m, 64, 8776503, k)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	C = 8462977
	goto w
x:
	D = 8770095
	goto y
b:
	return 0
u:
	r = *(*int32)(unsafe.Add(a, _consts[147]))
	if r == 0 {
		b = c
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if E == 0 {
		b = c
		goto a
	}
	if e != 0 {
		i = E
		G = r
		goto f
	}
	b = c
	goto a
q:
	I = 6
	goto r
}
func Fn10441(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, c, g, r, s, t, h, i, u, v, w, x, y, b, j, z int32
	var k, l, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, d, Q, R, S, T, n, U, o, V, W, e int32
	var f, X, p float64
	_, _ = s, S
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + q
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 3 {
		goto g
	}
	if uint32(g) <= 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = c
i:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if j != 10 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	b = I + 8
	goto i
c:
	return e
e:
	V = Fn10119(m, l0, o)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	e = V
	goto c
g:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 3
	s = 25491588
	t = *(*int32)(unsafe.Add(a, _consts[148]))
	h = t - 1
	*(*int32)(unsafe.Add(a, _consts[148])) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		goto k
	}
l:
	u = int32(*(*uint8)(unsafe.Add(a, _consts[149])))
	if u == 1 {
		o = i
		goto e
	}
	e = i
	goto c
k:
	*(*int32)(unsafe.Add(a, _consts[148])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
h:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+v)+8)) = 2
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w != 0 {
		return l1 + 28
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10091(m, l0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l0)))
		return y + 28
	}
d:
	return 0
f:
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	if Q != 0 {
		goto m
	}
	S = 25491588
	T = *(*int32)(unsafe.Add(a, _consts[148]))
	n = T - 1
	*(*int32)(unsafe.Add(a, _consts[148])) = n
	if n == 0 {
		goto n
	}
o:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[149])))
	if U != 1 {
		e = d
		goto c
	}
	o = d
	goto e
a:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 3
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = P
	goto f
b:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 2
	d = l1 + 28
	goto f
p:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if L != 0 {
		goto a
	}
	goto b
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if K == 0 {
		goto b
	}
	goto a
j:
	switch j - 3 {
	case 0:
		goto a
	case 1:
		goto p
	case 2:
		goto r
	case 3:
		goto s
	case 4:
	case 5:
		goto t
	case 6:
		goto u
	default:
		goto b
	}
	goto q
u:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if H != 0 {
		goto a
	}
	goto b
t:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+72))
	if D == 3283 {
		goto a
	}
	E = Fn11660(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	if E != 0 {
		goto a
	}
	goto b
s:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if 1 < uint32(l) {
		goto a
	}
	if l == 0 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if A != 48 {
		goto a
	}
	goto b
r:
	f = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(f, f) != 0 {
		goto v
	}
	p = f
w:
	if base.F64_ne(p, float64(0)) != 0 {
		goto a
	}
	goto b
v:
	Fn11636(m, 18)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)))
	p = X
	goto w
m:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	return R
n:
	*(*int32)(unsafe.Add(a, _consts[148])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
}
func Fn10497(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, e, n, x, y, z, A, c, B, C, D, f, j, E, o, p int32
	var F, q, G, H, I, b, J, r, K, L, d, N, O, s, P, g int32
	var k, Q, R, t, u, S, l, v, T, h, U, i int32
	var V, W int64
	w = m.G0
	e = w - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = l0 + 4
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = Fn10116(m, n, y, e+12, z+A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	f = *(*int32)(unsafe.Add(a, uint32(D)+12))
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(j) <= 12 {
		goto f
	}
	o = j - 1
	p = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(p) <= uint32(o) {
		goto g
	}
	q = o
h:
	G = *(*int32)(unsafe.Add(a, uint32(f)+28))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+q*20)+11)))
	if H&6 == 0 {
		goto b
	}
i:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch J {
	case 0:
		goto j
	default:
	case 10:
		goto k
	}
l:
	d = Fn9460(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	V = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = V
	s = d
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	i = l1 + 28
c:
	m.G0 = e + 16
	return i
a:
	return 0
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = C
	goto c
b:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + P
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if k == 0 {
		goto n
	}
	if k&65280 == 0 {
		h = g
		goto d
	}
	if k&255 == 10 {
		goto o
	}
	l = g
p:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = T + 1
	h = l
d:
	W = *(*int64)(unsafe.Add(a, uint32(h)))
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(c))) = W
	i = l1 + 28
	goto c
f:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if int32(uint32(E)>>(uint(j<<1)%32))&192 != 0 {
		goto i
	}
	goto b
g:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if F&64 == 0 {
		goto b
	}
	q = p
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto l
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = K + 1
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	s = L
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10091(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = R + 28
	goto c
o:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	u = t + 8
	S = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if S == 0 {
		h = u
		goto d
	}
	l = u
	goto p
}
func Fn10510(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, g, c, v, i, w, e, j, x, y, z, A, k, B, l, C int32
	var D, E, F, G, f, H, I, n, J, K, L, N, O, o, P, p int32
	var Q, R, q, S, T, U, V, W, d, X, Y, Z, aa, ab, r int32
	var b, s, h, t float64
	_, _ = V, Z
	u = m.G0
	g = u - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if v != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if j == 6 {
		q = e
		goto d
	}
	switch j - 1 {
	case 0:
		goto i
	case 1:
		d = 0
		goto b
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	default:
	case 8:
		goto m
	}
	Fn10540(m, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if O == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	p = P - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11795(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = ab + 28
n:
	m.G0 = g + 16
	return r
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
	goto h
b:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(l0+X)))
	Z = Fn11302(m, Y, d, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
d:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l0+S)))
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	V = Fn11285(m, T, U, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
m:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	Fn11863(m, 2, 9241943, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	d = L
	goto b
l:
	b = *(*float64)(unsafe.Add(a, uint32(e)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(b)<<1) {
		goto o
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto p
	}
	f = base.I32_trunc_sat_f64_s(b)
e:
	if base.F64_lt(b, float64(-2.147483648e+09)) != 0 {
		d = f
		goto b
	}
	if base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		d = f
		goto b
	}
	if base.F64_eq(b, base.F64_convert_i32_s(f)) != 0 {
		d = f
		goto b
	}
	Fn11643(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = f
	goto b
i:
	Fn11863(m, 8192, 8940111, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	if z == 0 {
		q = 25641172
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if A == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	l = B - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11795(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = E
	goto n
j:
	d = 1
	goto b
k:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	d = x
	goto b
a:
	return 0
o:
	Fn11644(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = 0
	goto e
p:
	Fn11644(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), s)), b)
	if base.F64_lt(h, float64(0)) != 0 {
		goto q
	}
	t = h
r:
	f = base.I32_trunc_sat_f64_u(t)
	goto e
q:
	t = base.F64_add(base.F64_ceil(h), s)
	goto r
}
func Fn10596(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, l, B, f, C, D, g, E, F, c, n, o, G, H, I int32
	var b, J, K, L, p, N, O, q, r, s, P, h, t, Q, e, R int32
	var u, S, T, d, v, U, V, i, j, W, w, X, Y, k, Z, x int32
	var aa, y, ab, ac, ad, ae int32
	var af, ag int64
	z = m.G0
	m.G0 = z - 32
	A = m.G0
	if A < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if C == 6 {
		goto h
	}
	g = Fn11641(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if g != 0 {
		c = g
		n = g
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = 0
a:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if Z == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	y = aa - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11795(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
e:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = m.G0
	m.G0 = ae + 32
	return ad + 28
g:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)+20))
	b = m.T0[I].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l, n, o, o, l0+G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if K&64 != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	p = L - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
c:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+O != b {
		goto i
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if T != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if v == 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v - 1
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	w = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if w&65280 == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 1
	goto a
h:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	c = 0
	n = D
	goto d
b:
	return 0
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q&65280 == 0 {
		e = b
		goto f
	}
	if q&255 == 10 {
		goto k
	}
	h = b
l:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = Q + 1
	e = h
f:
	af = *(*int64)(unsafe.Add(a, uint32(e)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + R
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(u))) = af
	goto a
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	s = r + 8
	P = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if P == 0 {
		e = s
		goto f
	}
	h = s
	goto l
j:
	ag = *(*int64)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	Fn9481(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10663(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, l, A, f, B, C, g, D, E, c, n, F, G, H, b int32
	var I, J, K, o, L, N, p, q, r, O, h, s, P, e, Q, t int32
	var R, S, d, u, T, U, i, j, V, v, W, X, k, Y, w, Z int32
	var x, aa, ab, ac, ad int32
	var ae, af int64
	y = m.G0
	m.G0 = y - 32
	z = m.G0
	if z < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if B == 6 {
		goto h
	}
	g = Fn11641(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if g != 0 {
		c = g
		n = g
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = 0
a:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if Y == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	x = Z - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11795(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
e:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = m.G0
	m.G0 = ad + 32
	return ac + 28
g:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	b = m.T0[H].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l, n, 3, 0, l0+F)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if J&64 != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	o = K - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
c:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+N != b {
		goto i
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if S != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u == 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = u - 1
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	V = *(*int32)(unsafe.Add(a, uint32(i)+12))
	v = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if v&65280 == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
	goto a
h:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	c = 0
	n = C
	goto d
b:
	return 0
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p&65280 == 0 {
		e = b
		goto f
	}
	if p&255 == 10 {
		goto k
	}
	h = b
l:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = P + 1
	e = h
f:
	ae = *(*int64)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = l0 + Q
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(t))) = ae
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	r = q + 8
	O = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if O == 0 {
		e = r
		goto f
	}
	h = r
	goto l
j:
	af = *(*int64)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	Fn9481(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10769(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, d, A, h, o, p, B, i, e, q, C, D, E, b, F, G int32
	var H, I, J, K, L, N, O, r, P, Q, R, j, S, T, s, U int32
	var V, W, t, k, f, X, u, Y, Z, v, w, x, l, aa, n, ab int32
	var ac, c, y, ad, g int32
	z = m.G0
	d = z - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + A
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if o != 6 {
		goto e
	}
	i = h
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+60))
	b = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, d+12, C, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	if G == 0 {
		goto h
	}
i:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = K
b:
	m.G0 = d + 16
	return g
g:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if R != 2 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if j&1 != 0 {
		goto j
	}
	s = j
k:
	if s != 0 {
		goto d
	}
	Fn10109(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if V&16 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	t = q
	k = 0
m:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(b)+44))
	u = f + X + 3
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Y != 1 {
		goto n
	}
	x = u
o:
	l = x << 4
	aa = *(*int32)(unsafe.Add(a, _consts[150]))
	n = *(*int32)(unsafe.Add(a, _consts[151]))
	if uint32(aa-n) < uint32(l) {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = n + l
	c = n
	y = k
q:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ad
	g = l1 + 28
	goto b
c:
	r = 0
	Fn11869(m, r, 8757181, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = Q
	goto b
r:
	Fn10093(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = O
	goto b
e:
	switch o {
	case 0:
		goto r
	default:
		goto c
	case 10:
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if B != 6 {
		goto c
	}
	i = p + 8
	goto f
a:
	return 0
h:
	H = *(*int32)(unsafe.Add(a, uint32(e)+16))
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn10083(m, H, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto i
j:
	S = *(*int32)(unsafe.Add(a, _consts[152]))
	T = *(*int32)(unsafe.Add(a, uint32(S+j)))
	s = T
	goto k
l:
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = W
	k = 776
	goto m
n:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(v) < uint32(f) {
		goto s
	}
	w = f
t:
	x = Z + u - w
	goto o
s:
	w = v
	goto t
p:
	ab = Fn10053(m, l)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	c = ab
	y = k | 262144
	goto q
}
func Fn10853(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, B, d, C, g, o, p, D, e, q, r, s, E, t, h int32
	var F, G, i, H, I, J, K, c, j, L, N, f, O, P, Q, R int32
	var k, S, T, u, U, V, W, X, v, Y, Z, l, aa, w, ab, x int32
	var ac, ad, ae, n, af, y, ag, z, ah, ai, aj int32
	A = m.G0
	b = A - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + C
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if o == 12 {
		goto h
	}
	e = g
	q = o
i:
	r = q & 255
	if r != 8 {
		goto j
	}
	t = e
k:
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if F == 6 {
		goto l
	}
	i = Fn11641(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if i != 0 {
		c = i
		j = i
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if I&6 == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = 0
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if aa == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ab - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11795(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if af == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ag - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11795(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
f:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 16
	return aj + 28
d:
	L = *(*int32)(unsafe.Add(a, uint32(h)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L)+36))
	f = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, j, 2, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if f != 0 {
		goto m
	}
	Fn10852(m, h, j, b, l1, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	if c == 0 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if W&64 != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	v = X - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
g:
	Fn10314(m, e, d, l1, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
h:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	e = p
	q = D
	goto i
j:
	if r != 10 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if E != 8 {
		goto g
	}
	t = s + 8
	goto k
l:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	c = 0
	j = G
	goto d
a:
	return 0
m:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if P == 15 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if T&33554431 != 0 {
		goto p
	}
	u = 0
q:
	Fn10426(m, f, u, l1, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
n:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Q == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = 1
	goto c
o:
	Fn10426(m, f, 0, l1, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
p:
	u = k
	goto q
}
func Fn10990(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, g, x, y, z, A, b, B, C, h, D, l, E, n, F, G int32
	var H, I, f, i, J, K, o, L, c, p, q, N, O, d, P, Q int32
	var r, R, j, S, s, T, t, U, V, e, W, X, u, Y, Z, v int32
	var aa, k int32
	var ab, ac, ad int64
	w = m.G0
	g = w - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = Fn10116(m, l0+4, y, g+12, z+A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + I
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if K < 0 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	if i&255 == 10 {
		goto h
	}
	ad = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(b))) = e
b:
	k = l1 + 28
c:
	m.G0 = g + 16
	return k
a:
	return 0
f:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if D == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	n = E - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11795(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = H
	goto c
g:
	if i&255 == 12 {
		goto i
	}
	c = f
	p = i
j:
	if p&255 == 10 {
		goto k
	}
	d = Fn9460(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	ab = *(*int64)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	r = d
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if S == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	t = T - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11795(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	k = l1 + 28
	goto c
i:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	c = o
	p = L
	goto j
k:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = N + 1
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	r = O
	goto l
h:
	ac = *(*int64)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	u = X - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u == 0 {
		goto m
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if Z == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aa + 1
	goto b
m:
	Fn9481(m, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11277(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, g, h, b, H, I, n, ah, J, ai, K, aj, ak, al, L, N int32
	var O, d, o, P, Q, am, p, q, R, an, ao, ap, r, aq, s, t int32
	var ar, S, u, as, at, T, au, av, U, V, W, e, v, X, Y, aw int32
	var w, x, Z, ax, ay, az, y, aA, z, A, aB, aa, B, aC, aD, k int32
	var aE, aF, aG, aH, ab, aI, aJ, aK, aL, ac, aM, c, l, ad, aN, i int32
	var f, aO, aP, C, D, aQ, ae, aR, E, F, aS, af, j, ag, aT int32
	var aU int64
	G = *(*int32)(unsafe.Add(a, _consts[153]))
	g = G + l0*12
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h != b {
		goto i
	}
	ag = g
j:
	aT = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	return aT
i:
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if l0 != H {
		goto k
	}
	k = h
l:
	if 4294967293 < uint32(k-1) {
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if aE == 255 {
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+10)))
	aG = aF - 1
	*(*uint8)(unsafe.Add(a, uint32(k)+10)) = uint8(aG)
b:
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(aH) < 2 {
		goto m
	}
	ab = Fn11278(m, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aJ&64 == 0 {
		goto o
	}
	ac = ab
p:
	aM = *(*int32)(unsafe.Add(a, _consts[153]))
	c = ac
	l = aM + l0*12
q:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if ad != 255 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aO&4 != 0 {
		goto t
	}
	if uint32(i) <= uint32(f) {
		j = f
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = f
	F = aR + f*24 + 8
u:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aS != 0 {
		j = E
		goto a
	}
	af = E + 1
	if i != af {
		E = af
		F = F + 24
		goto u
	}
c:
	j = i
a:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = j
	ag = l
	goto j
k:
	I = H
v:
	n = G + I*12
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if b == ah {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if T != l0 {
		I = T
		goto v
	}
	au = m.G0
	m.G0 = au - 32
	av = m.G0
	if av < 0 {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, _consts[153]))
	V = U + l0*12
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if l0 != W {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = l0
	aC = m.G0
	m.G0 = aC + 32
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	k = aD
	goto l
w:
	if 4294967293 < uint32(h-1) {
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	if J == 255 {
		goto d
	}
	ai = J - 1
	*(*uint8)(unsafe.Add(a, uint32(h)+10)) = uint8(ai)
d:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if K != 255 {
		goto A
	}
B:
	aU = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(g))) = aU
	ak = m.G0
	m.G0 = ak - 32
	al = m.G0
	if al < 0 {
		goto C
	}
	L = *(*int32)(unsafe.Add(a, _consts[153]))
	N = L + l0*12
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if l0 != O {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = l0
	as = m.G0
	m.G0 = as + 32
	at = *(*int32)(unsafe.Add(a, uint32(g)+4))
	return at
A:
	aj = K + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(aj)
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	d = O
F:
	o = d * 12
	P = L + o
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = d
	am = *(*int32)(unsafe.Add(a, _consts[153]))
	p = am + o
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 4294967293 < uint32(q-1) {
		goto e
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q)+10)))
	if R == 255 {
		goto e
	}
	an = R - 1
	*(*uint8)(unsafe.Add(a, uint32(q)+10)) = uint8(an)
e:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if d != ao {
		goto G
	}
H:
	ap = *(*int32)(unsafe.Add(a, _consts[154]))
	if ap-1 == d {
		goto I
	}
J:
	if Q != l0 {
		d = Q
		goto F
	}
	goto E
G:
	Fn11276(m, d)
	a = m.M
	goto H
I:
	r = 0
	if d == r {
		u = r
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, _consts[153]))
	s = d
	t = aq + o - 12
K:
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if ar != 0 {
		goto L
	}
	S = s - 1
	if S != 0 {
		s = S
		t = t - 12
		goto K
	}
	u = r
f:
	*(*int32)(unsafe.Add(a, _consts[154])) = u
	goto J
L:
	u = s
	goto f
x:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	e = W
M:
	v = e * 12
	X = U + v
	Y = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = e
	aw = *(*int32)(unsafe.Add(a, _consts[153]))
	w = aw + v
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if 4294967293 < uint32(x-1) {
		goto g
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+10)))
	if Z == 255 {
		goto g
	}
	ax = Z - 1
	*(*uint8)(unsafe.Add(a, uint32(x)+10)) = uint8(ax)
g:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if e != ay {
		goto N
	}
O:
	az = *(*int32)(unsafe.Add(a, _consts[154]))
	if az-1 == e {
		goto P
	}
Q:
	if Y != l0 {
		e = Y
		goto M
	}
	goto z
N:
	Fn11276(m, e)
	a = m.M
	goto O
P:
	y = 0
	if e == y {
		B = y
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, _consts[153]))
	z = e
	A = aA + v - 12
R:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB != 0 {
		goto S
	}
	aa = z - 1
	if aa != 0 {
		z = aa
		A = A - 12
		goto R
	}
	B = y
h:
	*(*int32)(unsafe.Add(a, _consts[154])) = B
	goto Q
S:
	B = z
	goto h
m:
	c = b
	l = g
	goto q
n:
	return 0
o:
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aK - 1
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = aL
	goto p
r:
	aN = ad + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(aN)
	goto s
t:
	if uint32(i) <= uint32(f) {
		j = f
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = f
	D = aP + f<<4 + 8
T:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aQ != 0 {
		j = C
		goto a
	}
	ae = C + 1
	if i != ae {
		C = ae
		D = D + 16
		goto T
	}
	goto c
	goto c
}
func Fn11305(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, R, S, T, k, e, v, w, l, x, f, g, U, n, V, o int32
	var p, q, y, z, A, r, B, s, C, t, D, h, E, W, X, Y int32
	var Z, b, aa, F, G, c, ab, H, I, J, ac, d, K, ad, L, ae int32
	var N, af, O, i, P, Q, j int32
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto g
	}
	k = u
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(e+(v|k)<<2)))
	if w == -1 {
		goto c
	}
	l = w + e
	x = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if x == l2 {
		h = l
		goto d
	}
	f = l
	g = x
i:
	U = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if U != k {
		goto a
	}
	if g == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if n != V {
		goto a
	}
	o = 0
	if n == o {
		s = o
		goto e
	}
	p = g + 16
	q = l2 + 16
	y = n
j:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if z == A {
		goto k
	}
	s = z - A
e:
	if s == 0 {
		h = f
		goto d
	}
a:
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if C == -1 {
		goto c
	}
	t = C + e
	D = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if D != l2 {
		f = t
		g = D
		goto i
	}
	h = t
d:
	if l1 == h {
		goto l
	}
	E = 0
m:
	return E
g:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	S = Fn11766(m, l2+16, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	k = T
	goto h
c:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if W&64 == 0 {
		goto n
	}
	b = e
o:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = b + (aa|v)<<2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	c = l1 - b
	if G == c {
		goto p
	}
	H = G
q:
	I = H + b
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if J != c {
		H = J
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ac
r:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K&64 != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	L = ad - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto b
	}
	if K&128 != 0 {
		goto s
	}
	Fn9438(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto t
	}
b:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l2
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = b + (N|af)<<2
	i = *(*int32)(unsafe.Add(a, uint32(O)))
	if i == -1 {
		goto f
	}
	if uint32(i) < uint32(c) {
		goto f
	}
	P = i
u:
	Q = P + b
	j = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if base.B2i32(j != -1)&base.B2i32(uint32(c) < uint32(j)) != 0 {
		P = j
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = c
	return l1
k:
	r = 1
	B = y - r
	if B != 0 {
		p = p + r
		q = q + r
		y = B
		goto j
	}
	s = o
	goto e
l:
	E = h
	goto m
n:
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = X + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Y & -17
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Z
	goto o
p:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(F))) = ab
	goto r
s:
	Fn27978(m, d)
	a = m.M
	goto b
t:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	return l1
}
func Fn11391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var af, f, ag, ah, k, l, g, r, x, y, z, ai, A, B, C, D int32
	var E, s, F, G, H, I, aj, J, t, n, K, ak, b, h, al, am int32
	var o, p, i, u, L, N, O, an, P, Q, R, S, T, v, U, V int32
	var W, X, ao, Y, w, q, Z, ap, d, c, aq, j, ar, aa, as, at int32
	var au, av, aw, ab, e, ac, ax, ad, ae int32
	var ay, az float64
	af = m.G0
	f = af - 16
	m.G0 = f
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch ag - 5 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	b = ah
d:
	h = 0
	if l3 == h {
		d = h
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	switch al - 5 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)))
	d = am
b:
	switch l0 - 33 {
	case 0:
		goto m
	case 1, 2, 3, 4:
		c = h
		goto a
	case 5:
		goto n
	default:
	}
	switch l0 - 124 {
	case 0:
		goto o
	case 1:
		c = h
		goto a
	case 2:
		goto p
	default:
	}
	if l0 != 94 {
		c = h
		goto a
	}
	c = d ^ b
a:
	aq = *(*int32)(unsafe.Add(a, _consts[155]))
	if aq != 2 {
		goto q
	}
	ad = c
	ae = 4
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	m.G0 = f + 16
	return
j:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = k + 16
e:
	g = l + 1
	r = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	x = r & 255
	if x == 32 {
		l = g
		goto e
	}
	if 4294967290 < uint32(r-14) {
		l = g
		goto e
	}
	y = 1
	switch x - 43 {
	case 0:
		z = y
		goto f
	default:
	case 2:
		goto s
	}
	A = g - 1
	B = r
	C = y
t:
	D = 0
	E = B - 48
	if uint32(E) <= 9 {
		goto u
	}
	t = D
v:
	if C != 0 {
		goto w
	}
	n = t
x:
	K = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if K&64 != 0 {
		b = n
		goto d
	}
	if K&128 != 0 {
		goto y
	}
	Fn9438(m, k)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	b = n
	goto d
i:
	ay = *(*float64)(unsafe.Add(a, uint32(l2)))
	b = base.I32_trunc_sat_f64_s(ay)
	goto d
f:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	A = g
	B = ai
	C = z
	goto t
s:
	z = 0
	goto f
u:
	s = A + 1
	F = E
	G = D
z:
	H = 10
	I = G*H - F
	aj = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	J = aj - 48
	if uint32(J) < uint32(H) {
		s = s + 1
		F = J
		G = I
		goto z
	}
	t = I
	goto v
w:
	n = 0 - t
	goto x
y:
	Fn27978(m, k)
	a = m.M
	b = n
	goto d
c:
	return
l:
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	p = o + 16
g:
	i = p + 1
	u = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	L = u & 255
	if L == 32 {
		p = i
		goto g
	}
	if 4294967290 < uint32(u-14) {
		p = i
		goto g
	}
	N = 1
	switch L - 43 {
	case 0:
		O = N
		goto h
	default:
	case 2:
		goto A
	}
	P = i - 1
	Q = u
	R = N
B:
	S = 0
	T = Q - 48
	if uint32(T) <= 9 {
		goto C
	}
	w = S
D:
	if R != 0 {
		goto E
	}
	q = w
F:
	Z = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if Z&64 != 0 {
		d = q
		goto b
	}
	if Z&128 != 0 {
		goto G
	}
	Fn9438(m, o)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	d = q
	goto b
k:
	az = *(*float64)(unsafe.Add(a, uint32(l3)))
	d = base.I32_trunc_sat_f64_s(az)
	goto b
h:
	an = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	P = i
	Q = an
	R = O
	goto B
A:
	O = 0
	goto h
C:
	v = P + 1
	U = T
	V = S
H:
	W = 10
	X = V*W - U
	ao = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	Y = ao - 48
	if uint32(Y) < uint32(W) {
		v = v + 1
		U = Y
		V = X
		goto H
	}
	w = X
	goto D
E:
	q = 0 - w
	goto F
G:
	Fn27978(m, o)
	a = m.M
	d = q
	goto b
m:
	c = base.B2i32(b == 0)
	goto a
p:
	c = b ^ -1
	goto a
n:
	c = d & b
	goto a
o:
	c = d | b
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	j = Fn27918(m, f+4, 8961680, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	aa = j&-8 + 24
	as = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	if as == 1 {
		goto I
	}
	av = Fn9485(m, aa)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	ab = 22
	e = av
J:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	ac = e + 16
	if j != 0 {
		goto K
	}
L:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(ac+j))) = uint8(ax)
	ad = e
	ae = 262
	goto r
I:
	at = Fn9436(m, aa)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	ab = 150
	e = at
	goto J
K:
	base.MemoryCopy(m, ac, f+4, j)
	goto L
}
func Fn11547(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, c, T, U, f, b, y, k, z, V, W, l, n, X, A, o int32
	var B, g, h, Y, C, Z, aa, D, p, E, q, i, ab, e, r, ac int32
	var F, s, t, u, G, H, I, v, J, w, x, ad, ae, af, K, ag int32
	var ah, ai, aj, j, ak, al, am, an, ao, L, ap, N, aq, ar, O, P int32
	var as, Q, at, au, av, aw, R, ax, d int32
	_, _ = V, am
	S = m.G0
	c = S - 16
	m.G0 = c
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+24))
	f = l0 + U<<4
	b = f + 32
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f+40))))
	if y != 6 {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if l1 != e {
		goto l
	}
m:
	d = f + 44
b:
	m.G0 = c + 16
	return d
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if av&64 != 0 {
		goto o
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aw + 1
	R = 262
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax & -32
	d = f + 44
	goto b
d:
	P = Fn9457(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	Q = Fn11284(m, O, l1, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if Q == 0 {
		d = 0
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	d = au
	goto b
k:
	if y != 7 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 0 {
		goto q
	}
	l = z
r:
	n = *(*int32)(unsafe.Add(a, uint32(k)+16))
	X = *(*int32)(unsafe.Add(a, uint32(k)+12))
	A = *(*int32)(unsafe.Add(a, uint32(n+(X|l)<<2)))
	if A == -1 {
		goto s
	}
	o = A + n
	B = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if B == l1 {
		q = o
		goto e
	}
	g = o
	h = B
t:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if Y != l {
		goto c
	}
	if h == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if C != Z {
		goto c
	}
	aa = Fn27942(m, h+16, l1+16, C)
	a = m.M
	if aa == 0 {
		q = g
		goto e
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if D == -1 {
		goto u
	}
	p = D + n
	E = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if E != l1 {
		g = p
		h = E
		goto t
	}
	q = p
e:
	i = q
f:
	if i == 0 {
		O = k
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	d = ab & -2
	goto b
q:
	V = Fn11765(m, l1)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = W
	goto r
s:
	i = 0
	goto f
u:
	i = 0
	goto f
g:
	x = f + 44
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ad == 0 {
		goto v
	}
	j = Fn9462(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn11252(m, j, 8, 8546, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = x | 1
	am = Fn11284(m, j, e, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ao == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	N = ap - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	O = j
	goto d
l:
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if r != ac {
		goto g
	}
	F = 16
	s = 0
	if r == s {
		w = s
		goto i
	}
	t = e + F
	u = l1 + F
	G = r
w:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if H == I {
		goto x
	}
	w = H - I
i:
	if w != 0 {
		goto g
	}
	goto m
x:
	v = 1
	J = G - v
	if J != 0 {
		t = t + v
		u = u + v
		G = J
		goto w
	}
	w = s
	goto i
v:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ae == 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	K = af - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if ai&64 != 0 {
		goto y
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	d = x
	goto b
a:
	return 0
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 6
	d = x
	goto b
o:
	R = 6
	goto p
}
func Fn11657(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, d, h, k, l, n, c, o, D, E, p, F, G, H, I, J int32
	var K, q, i, L, e, r, j, s, t, u, f, v, N, O, w, P int32
	var Q, R, S, T, U, x, y, V, g, W, X, Y, z, Z, aa, A int32
	var ab, B, ac, b, ad int32
	_ = Z
	C = m.G0
	d = C - 16
	m.G0 = d
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if h == 4 {
		i = l1
		goto c
	}
	if h == 10 {
		goto j
	}
	c = l1
	o = h
k:
	if o != 8 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	p = *(*int32)(unsafe.Add(a, uint32(E)+92))
	if p == 0 {
		goto d
	}
	F = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, 5, l0, c, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		b = 0
		goto b
	}
d:
	H = Fn11631(m, c, d+15)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if J != 1 {
		e = c
		r = H
		goto e
	}
	Fn11650(m, 9272221, c, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = -1
	if l0 == c {
		b = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	b = q
b:
	m.G0 = d + 16
	return b
f:
	Fn11865(m, 1, 8632812, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if j == 4 {
		y = l2
		goto g
	}
	if j == 10 {
		goto l
	}
	f = l2
	v = j
m:
	if v != 8 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+20))
	w = *(*int32)(unsafe.Add(a, uint32(O)+92))
	if w == 0 {
		goto h
	}
	P = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, 5, l0, e, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		b = 0
		goto b
	}
h:
	R = Fn11631(m, f, d+14)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	if T != 1 {
		g = R
		goto i
	}
	Fn11650(m, 9272221, e, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = -1
	if l0 == e {
		b = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	b = x
	goto b
c:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	e = i
	r = L
	goto e
j:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = k + 8
	n = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if n == 4 {
		i = l
		goto c
	}
	c = l
	o = n
	goto k
a:
	return 0
i:
	if g == 0 {
		goto n
	}
	if l0 == e {
		goto o
	}
p:
	if g == -1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	ac = base.I32_rem_s(r, g)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	b = 0
	goto b
g:
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	g = V
	goto i
l:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = s + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if u == 4 {
		y = t
		goto g
	}
	f = t
	v = u
	goto m
n:
	W = *(*int32)(unsafe.Add(a, _consts[64]))
	if W == 0 {
		goto f
	}
	X = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if X&1 != 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, _consts[158]))
	z = 0
	Z = Fn10001(m, Y, z, 8632812, z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	A = -1
	if l0 == e {
		b = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	b = A
	goto b
o:
	Fn11796(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	b = B
	goto b
}
func Fn11781(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, c, k, r, s, b, t, u, v, w, x, y, z, g, A int32
	var B, T, C, h, D, l, U, i, d, V, E, F, G, H, W, e int32
	var X int32
	var f, I, J, Y, K, Z, j, L, aa, N, ab, O, n, P, Q, ac int64
	var R, S, o int64
	p = l0 + 20
	q = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c <= q {
		goto c
	}
	k = c
d:
	r = k & 3
	f = base.I64_extend_i32_s(l1)
	I = base.I64_extend_i32_s(l2)
	if 4 <= c {
		goto e
	}
	z = p
	P = I
f:
	g = z
	Q = P
	A = r
g:
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	R = ac*f + Q
	*(*uint32)(unsafe.Add(a, uint32(g))) = uint32(R)
	S = int64(uint64(R) >> 32)
	B = A - 1
	if B != 0 {
		g = g + 4
		Q = S
		A = B
		goto g
	}
	o = S
h:
	if o == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c < T {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = C + 1
	if 6 < C {
		goto a
	}
	D = h << 2
	l = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[131])))
	if l == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[131]))) = U
	d = l
k:
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = V<<2 + 8
	if E != 0 {
		goto l
	}
m:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 8 <= G {
		goto n
	}
	H = G << 2
	W = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = W
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[131]))) = l0
	e = d
b:
	*(*uint32)(unsafe.Add(a, uint32(e+c<<2+20))) = uint32(o)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c + 1
	return e
c:
	k = q
	goto d
e:
	s = k & 2147483644
	b = p
	J = I
o:
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	K = Y*f + J
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(K)
	t = 4
	u = b + t
	Z = int64(*(*uint32)(unsafe.Add(a, uint32(u))))
	j = 32
	L = Z*f + int64(uint64(K)>>(uint(j)%64))
	*(*uint32)(unsafe.Add(a, uint32(u))) = uint32(L)
	v = b + 8
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
	N = aa*f + int64(uint64(L)>>(uint(j)%64))
	*(*uint32)(unsafe.Add(a, uint32(v))) = uint32(N)
	w = b + 12
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(w))))
	O = ab*f + int64(uint64(N)>>(uint(j)%64))
	*(*uint32)(unsafe.Add(a, uint32(w))) = uint32(O)
	n = int64(uint64(O) >> (uint(j) % 64))
	x = b + 16
	y = s - t
	if y != 0 {
		s = y
		b = x
		J = n
		goto o
	}
	if r == 0 {
		o = n
		goto h
	}
	z = x
	P = n
	goto f
i:
	return l0
p:
	Fn11865(m, 1, 8397407, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e = l0
	goto b
a:
	i = Fn27977(m, int32(int64(int32(4)<<(uint(h)%32))+int64(int32(20))))
	a = m.M
	if i == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = int32(1) << (uint(h) % 32)
	d = i
	goto k
l:
	F = 12
	base.MemoryCopy(m, d+F, l0+F, E)
	goto m
n:
	Fn27978(m, l0)
	a = m.M
	e = d
	goto b
q:
	return 0
}
func Fn12106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, C, D, E, F, G, k, H, I, J, K, L, l, i, n, c int32
	var o, p, N, q, O, P, Q, R, d, e, r, s, t, S, T, U int32
	var b, f, u, v, V, w, W, X, Y, Z, x, g, h, y, z, A int32
	var aa, ab, ac, ad, B, ae int32
	j = 0
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < j {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if E == G {
		goto g
	}
	i = l0 + 16
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = 1
	p = c & o
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+55)))
	if N == o {
		goto h
	}
	if p == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = R
	d = j
	e = 0
b:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	s = 2
	if c&s != 0 {
		goto j
	}
	t = s
k:
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+28))
	m.T0[T].(func(*base.Module, int32, int32, int32, int32))(m, r, l1, d+e, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	if uint32(n) < 2 {
		goto a
	}
	b = l0 + 24
l:
	f = *(*int32)(unsafe.Add(a, uint32(b+4)))
	u = 1
	v = f & u
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+55)))
	if V == u {
		goto m
	}
	if v == 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = Z
	x = 0
	g = x
	h = x
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	z = 2
	if f&z != 0 {
		goto o
	}
	A = z
p:
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	m.T0[ab].(func(*base.Module, int32, int32, int32, int32))(m, y, l1, g+h, A)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+54)))
	if ad != 0 {
		goto a
	}
	B = b + 8
	if uint32(B) < uint32(i+n<<3) {
		b = B
		goto l
	}
a:
	ae = m.G0
	m.G0 = ae + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if I != J {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if K != l2 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if L != 2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l3
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = H
	goto a
e:
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+54)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = k + l
	goto a
h:
	q = c >> 8
	if p == 0 {
		d = q
		e = l2
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(O+q)))
	d = P
	e = l2
	goto b
i:
	d = c >> 8
	e = l2
	goto b
j:
	t = l3
	goto k
d:
	return
m:
	w = f >> 8
	if v == 0 {
		g = w
		h = l2
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = *(*int32)(unsafe.Add(a, uint32(W+w)))
	g = X
	h = l2
	goto c
n:
	g = f >> 8
	h = l2
	goto c
o:
	A = l3
	goto p
}
func Fn12412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, u, j, e, v, k, l, n, w, b, x, o, y, p, z, q int32
	var A, f, B, d, C, r, s, i, D, g, E, F, G, H, h, I int32
	var c int64
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto f
	}
	if l0 != 0 {
		goto g
	}
h:
	n = 0
	w = *(*int32)(unsafe.Add(a, _consts[159]))
	b = m.T0[w].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b == 0 {
		g = n
		goto b
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 14
	if l1 != 0 {
		goto i
	}
j:
	if l2 != 0 {
		goto k
	}
l:
	if l3 != 0 {
		goto m
	}
n:
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B == 13 {
		goto p
	}
	d = f
q:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if C == 1 {
		goto r
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if r != 0 {
		d = r
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
c:
	E = *(*int32)(unsafe.Add(a, _consts[160]))
	if E == 0 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, _consts[161]))
	if F == 0 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, _consts[161]))
	m.T0[G].(func(*base.Module, int32))(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = b
d:
	I = m.G0
	m.G0 = I + 32
	return h
f:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	goto c
b:
	h = g
	goto d
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != 0 {
		goto u
	}
v:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l != 0 {
		g = l
		goto b
	}
	goto h
u:
	e = j
w:
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if v == 14 {
		g = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if k != 0 {
		e = k
		goto w
	}
	goto v
a:
	return 0
e:
	Fn12409(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = n
	goto b
i:
	o = Fn12622(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if o == 0 {
		goto e
	}
	goto j
k:
	p = Fn12622(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	if p == 0 {
		goto e
	}
	goto l
m:
	q = Fn12622(m, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	if q == 0 {
		goto e
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	i = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = b
y:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = b
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	goto y
s:
	h = b
	goto d
t:
	h = b
	goto d
}
func Fn12904(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, k, w, x, y, c, z, l, A, n, B, C, D, b, o int32
	var E, p, f, q, F, g, G, r, H, s, I, J, K, L, N, h int32
	var O, t, P, u, Q, R, S, T, i, U, v, V int32
	var e, W, X, Y int64
	if l1 == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j <= 0 {
		goto b
	}
	k = j - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(w+k<<2)))
	b = x
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	E = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	X = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p <= 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if f == 0 {
		goto g
	}
	if p <= o {
		i = f
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, _consts[162]))
	h = m.T0[N].(func(*base.Module, int32, int32) int32)(m, f, L<<2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	i = h
d:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = U << 2
	if v == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	base.MemoryCopy(m, i, V, v)
c:
	return b
e:
	return 0
b:
	y = *(*int32)(unsafe.Add(a, _consts[159]))
	c = m.T0[y].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	b = c
	goto f
a:
	return 0
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l == 0 {
		goto j
	}
	n = 0
k:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12202(m, l, n, C, 19, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 0
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = A
	goto k
g:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	F = *(*int32)(unsafe.Add(a, _consts[159]))
	g = m.T0[F].(func(*base.Module, int32) int32)(m, q<<2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g != 0 {
		i = g
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		goto l
	}
	s = 0
m:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = I + 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12202(m, r, s, J, 19, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	return b
l:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = H
	goto m
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == 0 {
		goto n
	}
	u = 0
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Q + 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12202(m, t, u, R, 19, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	return b
n:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = P
	goto o
}
func Fn13097(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, d, c, p, q, r, b, j, s, E, t, u, v, w, k, x int32
	var f, F, y, l, n, G, z, g, e, A, B, h, H, C, D, I int32
	var i, J, K int32
	o = 0
	if l0 == o {
		goto i
	}
	d = o
j:
	c = l0 + d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	q = p - 9
	if int32(1)<<(uint(q)%32)&8388627 != 0 {
		goto k
	}
	r = 0
l:
	if r != 0 {
		goto m
	}
	b = 0
	j = p
b:
	switch j & 255 {
	case 0:
		goto c
	default:
	case 9, 10, 13:
		goto d
	case 32:
		goto n
	}
	s = 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+s))))
	b = b + s
	j = E
	goto b
i:
	return 0
a:
	if d != 0 {
		goto e
	}
	if i != k {
		goto e
	}
	return 0
o:
	i = f + 1
	goto a
k:
	r = base.B2i32(uint32(q) <= 23)
	goto l
m:
	d = d + 1
	goto j
f:
	goto o
p:
	n = Fn12622(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto g
	}
	if n == 0 {
		goto q
	}
	z = b + n
	g = z
	e = z
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch A {
	case 0:
		goto r
	default:
	case 9, 10, 13, 32:
		goto s
	}
	C = A
	D = e + 1
t:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(C)
	g = g + 1
	e = D
	goto h
c:
	k = b + c
	x = k - 1
	if uint32(x) <= uint32(c) {
		i = k
		goto a
	}
	f = x
u:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	y = F - 9
	if 23 < uint32(y) {
		goto f
	}
	if int32(1)<<(uint(y)%32)&8388627 == 0 {
		goto f
	}
	l = f - 1
	if uint32(c) < uint32(l) {
		f = l
		goto u
	}
	i = l + 1
	goto a
v:
	if b != 0 {
		goto p
	}
	goto c
d:
	goto v
n:
	t = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+t))))
	v = u - 9
	if t<<(uint(v)%32)&8388627 != 0 {
		goto w
	}
	w = 0
x:
	if w != 0 {
		goto d
	}
	b = b + 1
	j = u
	goto b
w:
	w = base.B2i32(uint32(v) <= 23)
	goto x
g:
	return 0
q:
	return 0
r:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(I)
	return n
y:
	C = 32
	D = h
	goto t
s:
	B = e
z:
	h = B + 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch H {
	case 0:
		e = h
		goto h
	default:
		goto y
	case 9, 10, 13, 32:
		B = h
		goto z
	}
e:
	J = Fn12621(m, c, i-l0-d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto g
	}
	return J
}
func Fn13252(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, w, b, x, y, z, A, B, C, c, D, j, E, F, k, l int32
	var n, G, o, p, e, f, H, I, J, K, L, d, N, q, g, O int32
	var P, Q, R, r, s, S, T, U, t, u, V, W, X, Y, v, Z int32
	var aa, h, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	i = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	if l1 == i {
		goto f
	}
	if l0 == 0 {
		goto b
	}
	if l1 == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8503715
	Fn13163(m, l0, 12, 9313814, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c <= 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	switch E - 1 {
	case 0, 8:
		goto i
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8813760
	Fn13163(m, l0, 11, 9313814, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	z = Fn13214(m, l0, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn13167(m, l0, z)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto d
	}
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8591548
	Fn13163(m, l0, 23, 9313814, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
i:
	k = 1
	l = c - k
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != k {
		goto j
	}
	o = i
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	p = n + l<<2
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f != 0 {
		goto l
	}
m:
	I = Fn13194(m, l0, 9355702)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn13167(m, l0, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, aj, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
j:
	G = *(*int32)(unsafe.Add(a, uint32(n+c<<2-8)))
	o = G
	goto k
n:
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = 1
	if uint32(N-q) <= uint32(q) {
		goto o
	}
	af = Fn13214(m, l0, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn13167(m, l0, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn13220(m, l0, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
l:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if H != 0 {
		goto n
	}
	goto m
o:
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if O == 32 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if r != 0 {
		goto q
	}
r:
	S = Fn13194(m, l0, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn13167(m, l0, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
p:
	P = Fn13194(m, l0, 9355702)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn13167(m, l0, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
s:
	t = 0
	u = Fn12397(m, g, s, t, t)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	v = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if u == v {
		goto t
	}
	h = u
u:
	if h == 0 {
		goto v
	}
e:
	ac = Fn13223(m, l0, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn13167(m, l0, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
q:
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if s != 0 {
		goto s
	}
	goto r
t:
	Z = Fn12622(m, v)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = Z
	goto u
v:
	Fn13161(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn13313(m *base.Module, l0 int32) int32 {
	a := m.M
	var U, V, r, e, g, h, s, i, j, t, W, k, u, v, w, x int32
	var y, z, b, c, A, X, B, Y, C, Z, D, aa, E, ab, F, ac int32
	var G, ad, H, ae, l, I, af, f, J, ag, K, ah, d, ai, L, N int32
	var O, n, o, p, P, Q, R, S, aj, ak, al, am, q, an, ao, T int32
	U = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	switch U + 5 {
	case 0, 5:
		goto c
	default:
		T = -1
	}
d:
	return T
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if V == 0 {
		goto e
	}
f:
	T = 0
	goto d
e:
	r = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if e == r {
		f = r
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g == h {
		f = e
		goto a
	}
	s = e & 7
	if s == 0 {
		goto g
	}
	i = g
	j = h
	t = s
h:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(W)
	k = 1
	u = j + k
	v = i + k
	w = t - k
	if w != 0 {
		i = v
		j = u
		t = w
		goto h
	}
	x = v
	y = u
	z = e & -8
i:
	if 8 <= uint32(e) {
		goto j
	}
k:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	f = af
a:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = J
	*(*int32)(unsafe.Add(a, _consts[13])) = J
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	K = ag - f
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = 0
l:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	L = 1073741824
	N = K - d
	if uint32(L) <= uint32(N) {
		goto m
	}
	O = N
n:
	n = Fn12017(m, ai, d+(ah+f), O)
	a = m.M
	if 0 < n {
		goto o
	}
	if n < 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1
	q = d
b:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = ao + q
	goto f
g:
	x = g
	y = h
	z = e
	goto i
j:
	b = x
	c = y
	A = z
q:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(X)
	B = 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b+B))))
	*(*uint8)(unsafe.Add(a, uint32(c+B))) = uint8(Y)
	C = 2
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b+C))))
	*(*uint8)(unsafe.Add(a, uint32(c+C))) = uint8(Z)
	D = 3
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b+D))))
	*(*uint8)(unsafe.Add(a, uint32(c+D))) = uint8(aa)
	E = 4
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b+E))))
	*(*uint8)(unsafe.Add(a, uint32(c+E))) = uint8(ab)
	F = 5
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b+F))))
	*(*uint8)(unsafe.Add(a, uint32(c+F))) = uint8(ac)
	G = 6
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b+G))))
	*(*uint8)(unsafe.Add(a, uint32(c+G))) = uint8(ad)
	H = 7
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b+H))))
	*(*uint8)(unsafe.Add(a, uint32(c+H))) = uint8(ae)
	l = 8
	I = A - l
	if I != 0 {
		b = b + l
		c = c + l
		A = I
		goto q
	}
	goto k
m:
	O = L
	goto n
o:
	o = n + d
	if uint32(o) < uint32(K) {
		d = o
		goto l
	}
	q = o
	goto b
p:
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	if p == 6 {
		goto r
	}
s:
	P = *(*int32)(unsafe.Add(a, _consts[163]))
	if P == 0 {
		goto t
	}
	R = P
u:
	if uint32(p) <= 76 {
		goto v
	}
	S = 0
w:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[164]))))
	ak = *(*int32)(unsafe.Add(a, uint32(R)+20))
	al = Fn27816(m, aj+24457136, ak)
	a = m.M
	Fn13308(m, l0, -1, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto x
	}
	return -1
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	if d != 0 {
		q = d
		goto b
	}
	goto s
t:
	Q = 25709480
	*(*int32)(unsafe.Add(a, _consts[163])) = Q
	R = Q
	goto u
v:
	S = p
	goto w
x:
	return 0
}
func Fn13391(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, x, y, z, k, l, e, A, B, f, C, g, D, E, h int32
	var i, F, G, j, H, n, I, J, o, K, L, N, O, P, Q, R int32
	var p, q, S, T, U, V, W, d, X, Y, Z, aa, ab, r, ac, ad int32
	var s, ae, af, ag, t, ah, u, v, ai, aj, ak, c int32
	_ = ac
	w = m.G0
	b = w - 16
	m.G0 = b
	if l0 != 0 {
		goto g
	}
h:
	c = -1
a:
	m.G0 = b + 16
	return c
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+2724))
	if y == 0 {
		goto j
	}
	z = 21
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(z)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if k == 772 {
		goto k
	}
	l = k
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	e = 0
	if l0 == e {
		f = e
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A != 0 {
		f = e
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	f = B
d:
	if f != 13 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	if C != 0 {
		goto c
	}
	g = 0
	if l0 == g {
		h = g
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D != 0 {
		h = g
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = E
e:
	if h&-256 != 768 {
		goto c
	}
	i = 0
	if l0 == i {
		j = i
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F != 0 {
		j = i
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	j = G
f:
	if j < 770 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if H != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 769
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	n = l0 + 316
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	I = *(*int32)(unsafe.Add(a, uint32(l0+2708)+52))
	if I != 0 {
		goto m
	}
	q = 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+2732))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+2724))
	U = *(*int32)(unsafe.Add(a, uint32(T)+24))
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, S, b, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	d = Fn13698(m, l0, q, V, 8983094, 127)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if d <= 0 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	r = 0
	ac = Fn14237(m, ab, 11, r, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if s != 0 {
		goto o
	}
p:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+1960))
	if t == 0 {
		goto q
	}
	v = t
r:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+317)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+316)))
	m.T0[v].(func(*base.Module, int32, int32, int32))(m, l0, 16392, ai|aj<<8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	c = d
	goto a
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == 0 {
		goto i
	}
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = 0
	c = 1
	goto a
k:
	l = 771
	goto l
m:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if J != 2 {
		goto s
	}
	o = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+2732))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+2724))
	N = *(*int32)(unsafe.Add(a, uint32(L)+28))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = Fn13698(m, l0, o, O, 8983094, 116)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q <= 0 {
		goto t
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+2760)) = p
	c = o
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = 0
	c = -1
	goto a
b:
	return 0
t:
	c = -1
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = 2
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+2760)) = Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2764)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+2768)) = aa
	c = d
	goto a
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+948))
	m.T0[s].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, 1, ae, 21, n, 2, l0, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto p
q:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ah)+176))
	if u == 0 {
		c = d
		goto a
	}
	v = u
	goto r
}
func Fn13496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, r, g, s, h, t, i, u, d, v, w, x, e, j, y, z int32
	var A, B, k, C, D, E, l, F, G, H, I, J, K, L, n, N int32
	var O, P, Q, R, f, S, T, U, o, V, W, p, X, Y, q, Z int32
	var b int32
	_, _, _ = I, T, V
	c = 0
	r = m.G0
	g = r - 16
	m.G0 = g
	if l0 == c {
		b = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s != 0 {
		b = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	t = base.B2i32(h == 1)
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = t
	if h == 1 {
		b = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	switch i {
	case 0:
		goto h
	case 1:
		goto c
	default:
	case 3:
		goto e
	case 5:
		goto f
	case 10, 12:
		goto i
	}
	Fn14959(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn14960(m, 8987124, 2931, 8995188)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 20, 786689, q, q)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	b = c
b:
	m.G0 = g + 16
	return b
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 6
	f = Fn13494(m, l0, l1, l2, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = base.B2i32(0 < f)
	if 0 < f {
		goto j
	}
k:
	if 0 < f {
		goto l
	}
	p = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = i
	b = p
	goto b
f:
	Q = Fn13939(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 1 {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 3
	*(*int32)(unsafe.Add(a, uint32(l3))) = l2
	b = 1
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 4
	n = *(*int32)(unsafe.Add(a, uint32(l0)+2016))
	*(*int32)(unsafe.Add(a, uint32(l0)+2016)) = n & -2
	N = Fn13494(m, l0, l1, l2, g+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+2016))
	*(*int32)(unsafe.Add(a, uint32(l0)+2016)) = P | n&1
	if N <= 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 5
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 2
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 1
	b = c
	goto b
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if u != 0 {
		goto g
	}
	d = 0
	if l0 == d {
		e = d
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v != 0 {
		e = d
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if w != 0 {
		e = d
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	e = base.B2i32(x == 0)
d:
	if e == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if j != 0 {
		goto q
	}
r:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+1984))
	if z != 0 {
		goto c
	}
g:
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8987124, 2876, 8995188)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 20, 786689, k, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	b = c
	goto b
q:
	y = *(*int32)(unsafe.Add(a, uint32(j)+756))
	if y != 0 {
		goto c
	}
	goto r
a:
	return 0
o:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if E == 0 {
		goto s
	}
t:
	K = Fn13483(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if 0 < K {
		goto e
	}
	goto p
s:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = l
	Fn13927(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = H
	I = Fn13699(m, l0+2708)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto t
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 3
	b = c
	goto b
j:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	o = 0
	V = Fn14237(m, U, 11, o, o)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto k
l:
	p = f
	goto m
}
func Fn13572(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, b, c, y, z, A, f, B, C, D, E, F, g, G, l, n int32
	var H, d, I, J, h, o, p, K, i, q, L, r, N, O, P, s int32
	var Q, R, j, S, t, T, u, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, v, aj, ak, al, am, an, ao, w, ap, aq int32
	var k, ar, e int32
	_ = U
	x = m.G0
	b = x - 16
	m.G0 = b
	c = Fn16834(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	C = Fn13424(m, c, b+12, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l == 3 {
		goto j
	}
	t = l
k:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, uint32(T+t*20)+4))
	if u == 0 {
		goto e
	}
	U = Fn15587(m, c, u)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14946(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(X+Y*20)+4))
	aa = Fn16836(m, l1, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(ac+ad*20)+4))
	Fn15598(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ag+ah*20)+4)) = 0
	Fn14946(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+112)) = v + 1
	if base.B2i32(0 < v) == 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = *(*int32)(unsafe.Add(a, uint32(aj+ak*20)))
	Fn17028(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = an + ao*20
	*(*int32)(unsafe.Add(a, uint32(w))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	e = 1
b:
	m.G0 = b + 16
	return e
a:
	return 0
h:
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8987616, 265, 8449235)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 20, 268, f, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = f
	goto b
i:
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8987616, 270, 8449235)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 20, 247, g, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = g
	goto b
m:
	Fn14959(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn14960(m, 8987616, 275, 8449235)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 20, 318, k, k)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = k
	goto b
j:
	n = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if n == 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if q == 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+40))
	r = L
p:
	N = *(*int32)(unsafe.Add(a, uint32(c)+48))
	O = Fn15457(m, N, 12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = Fn15667(m, r, O, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if s == 0 {
		goto d
	}
	Fn15666(m, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	j = 1
f:
	if j == 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = S
	goto k
d:
	j = 0
	goto f
n:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	d = Fn15421(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if d <= 911 {
		goto q
	}
	if uint32(d-1087) < 2 {
		goto c
	}
	if d == 912 {
		goto c
	}
	goto d
q:
	if d == 6 {
		goto c
	}
	if d == 116 {
		goto c
	}
	if d != 408 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = 0
	o = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if o == h {
		i = h
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		i = h
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	i = int32(uint32(K^-1)>>2) & 1
g:
	j = i
	goto f
o:
	r = 0
	goto p
l:
	e = 0
	goto b
}
func Fn14006(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, ac, b, D, ad, ae, j, af, E, ag, ah, k, s, t, l, ai int32
	var aj, ak, n, h, al, am, u, o, an, ao, ap, d, aq, ar, as, at int32
	var c, au, F, av, aw, v, G, H, I, p, ax, J, ay, az, K, aA int32
	var aB, q, aC, aD, aE, aF, L, aG, f, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, w, aS, aT, i, r, N, O, aU, aV, P, x, Q int32
	var aW, R, y, aX, S, T, U, V, z, A, aY, W, aZ, a0, X, a1 int32
	var a2, B, Y, C, a3, a4, a5, Z, a6, aa, a7, a8, ab, g int32
	_, _, _, _, _, _ = ad, as, ay, aE, aQ, a7
	e = 0
	ac = m.G0
	b = ac - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = Fn13470(m, l0, 115, e, b+136)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if l1 == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	t = l1 - 1
	l = 0
	if s == l {
		n = l
		goto c
	}
	if t < 0 {
		n = l
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if ai <= t {
		n = l
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+t<<2)))
	n = ak
c:
	h = n
m:
	if h == 0 {
		g = e
		goto b
	}
	al = Fn16905(m, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		g = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+2128))
	o = 0
	if u == o {
		d = o
		goto d
	}
	if l1 < 0 {
		d = o
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if an <= l1 {
		d = o
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+l1<<2)))
	d = ap
d:
	if d == 0 {
		g = e
		goto b
	}
	aq = Fn16111(m, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto n
	}
	ab = d
o:
	g = ab
b:
	m.G0 = b + 144
	return g
a:
	return 0
l:
	j = 0
	if l0 == j {
		k = j
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if af != 0 {
		k = j
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	if E == 0 {
		k = j
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	k = ah
e:
	h = k
	goto m
n:
	as = Fn14963(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = Fn16112(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	F = 0
	if c == F {
		goto p
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = Fn16462(m, av, F)
	a = m.M
	v = aw
q:
	if v == 0 {
		goto f
	}
	G = b + 72
	H = b + 132
	I = b + 76
	p = *(*int32)(unsafe.Add(a, uint32(v)))
	if p == 0 {
		goto g
	}
	if H != 0 {
		goto r
	}
s:
	if G != 0 {
		goto t
	}
u:
	if I != 0 {
		goto v
	}
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if J != 0 {
		goto w
	}
	K = 9201853
x:
	aA = *(*int32)(unsafe.Add(a, uint32(D)))
	aB = *(*int32)(unsafe.Add(a, uint32(D)+672))
	q = Fn15034(m, aA, K, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if q == 0 {
		goto y
	}
	L = h + 4
	aG = *(*int32)(unsafe.Add(a, uint32(h)+28))
	f = Fn14086(m, 4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = Fn16962(m, aG, q, b, b+140)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto z
	}
A:
	Fn14084(m, f)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn16108(m, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn15012(m, q)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn14966(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	g = 0
	goto b
h:
	a7 = Fn14964(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ab = aa
	goto o
f:
	Fn16108(m, c)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	aa = d
	goto h
p:
	v = 0
	goto q
r:
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ax
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 8
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(I))) = p + 40
	goto g
w:
	ay = Fn16076(m, b+80, 50, J, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	K = b + 80
	goto x
y:
	Fn16108(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn14966(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	g = 0
	goto b
B:
	w = 0
	if c == w {
		goto C
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aT = Fn16461(m, aS)
	a = m.M
	i = aT
D:
	if i <= 0 {
		C = w
		goto i
	}
	r = w
E:
	N = b + 72
	O = b + 76
	if c == 0 {
		goto F
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aV = Fn16462(m, aU, r)
	a = m.M
	P = aV
G:
	x = *(*int32)(unsafe.Add(a, uint32(P)))
	if x == 0 {
		goto j
	}
	if N != 0 {
		goto H
	}
I:
	if O != 0 {
		goto J
	}
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aW = *(*int32)(unsafe.Add(a, uint32(L)+4))
	R = 256
	y = aW & R
	aX = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if y != aX&R {
		goto K
	}
	T = Fn14088(m, L, Q)
	a = m.M
	if y != 0 {
		goto L
	}
	U = T
M:
	V = U
N:
	if V == 0 {
		goto O
	}
P:
	Y = r + 1
	if i != Y {
		r = Y
		goto E
	}
	C = i
i:
	Fn14084(m, f)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn16108(m, c)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn15012(m, q)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if C != i {
		goto Q
	}
	Z = 0
R:
	aa = Z
	goto h
z:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aL = Fn14081(m, f, b, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto B
	}
	goto A
C:
	i = -1
	goto D
F:
	P = 0
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(N))) = x + 8
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(O))) = x + 40
	goto j
K:
	if y != 0 {
		goto S
	}
	S = 1
T:
	V = S
	goto N
S:
	S = -1
	goto T
L:
	U = 0 - T
	goto M
O:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	W = A - aY
	if W != 0 {
		B = W
		goto k
	}
	if A != 0 {
		goto U
	}
V:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	B = a1 - a2
k:
	if B == 0 {
		C = r
		goto i
	}
	goto P
U:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	X = Fn27942(m, aZ, a0, A)
	a = m.M
	if X != 0 {
		B = X
		goto k
	}
	goto V
Q:
	Z = d
	goto R
}
func Fn14030(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, E, i, j, F, k, l, G, n, o, H, p, q, I int64
	var r, s, J, t, u, K, c, b, v, w int64
	var L, N, x, O, y, P, Q, z, R, d, S, T, A, U, e, B int32
	var V, W, C, X, Y, Z, D, aa int32
	f = 0
	if l1 == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l2 != y&-257 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 9 <= uint32(d) {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == 0 {
		goto g
	}
	B = y & 256
	if d != 0 {
		goto h
	}
	if B != 0 {
		w = f
		goto c
	}
	v = f
i:
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	return 1
d:
	Fn14959(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn14960(m, 8975506, 344, 9180545)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 13, 786690, x, x)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		return 0
	}
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn14960(m, 8975506, 348, 9180545)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = 0
	Fn14961(m, 13, 225, z, z)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return 0
f:
	Fn14959(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn14960(m, 8975506, 228, 9180508)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	A = 0
	Fn14961(m, 13, 223, A, A)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return 0
g:
	return 0
c:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0 - w
	return 1
h:
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	if d == 1 {
		c = f
		b = g
		goto b
	}
	h = g << 8
	E = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	i = h | E
	if d == 2 {
		c = h
		b = i
		goto b
	}
	j = i << 8
	F = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	k = j | F
	if d == 3 {
		c = j
		b = k
		goto b
	}
	l = k << 8
	G = int64(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	n = l | G
	if d == 4 {
		c = l
		b = n
		goto b
	}
	o = n << 8
	H = int64(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	p = o | H
	if d == 5 {
		c = o
		b = p
		goto b
	}
	q = p << 8
	I = int64(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	r = q | I
	if d == 6 {
		c = q
		b = r
		goto b
	}
	s = r << 8
	J = int64(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	t = s | J
	if d == 7 {
		c = s
		b = t
		goto b
	}
	u = t << 8
	K = int64(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	c = u
	b = u | K
b:
	if B != 0 {
		goto j
	}
	if 0 <= c {
		v = b
		goto i
	}
	Fn14959(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn14960(m, 8975506, 291, 9180588)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	D = 0
	Fn14961(m, 13, 223, D, D)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return 0
j:
	if 0 <= c {
		w = b
		goto c
	}
	if b == int64(-9223372036854775807-1) {
		goto k
	}
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14960(m, 8975506, 284, 9180588)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	C = 0
	Fn14961(m, 13, 224, C, C)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return 0
k:
	*(*int64)(unsafe.Add(a, uint32(l0))) = int64(-9223372036854775807 - 1)
	return 1
}
func Fn14305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, k, l, g, n, o, h, p, e, q, r, i, s, t, j int32
	var u, f, c int32
	var v, w, x, y, z, A int64
	_ = n
	d = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	switch l1 - 91 {
	case 0, 1:
		goto d
	case 2, 3, 4, 5, 6, 7, 8, 10, 11, 12, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68:
		goto c
	case 9:
		goto e
	case 13:
		goto f
	case 14:
		goto g
	case 32:
		goto h
	case 69:
		goto i
	default:
	}
	switch l1 - 2 {
	case 0:
		goto j
	default:
	case 6:
		goto k
	case 7:
		goto l
	case 9, 10:
		c = 1
		goto a
	}
c:
	c = 0
a:
	return c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l2
	return 1
e:
	if l2 != 2 {
		c = d
		goto a
	}
	if l3 == 0 {
		c = d
		goto a
	}
	j = 0
	base.MemoryFill(m, b, j, int32(112))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	switch u - 1 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
		f = j
	}
p:
	if f == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 1
	return f
h:
	if l2 != 2 {
		c = d
		goto a
	}
	if l3 == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	return 1
j:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	return int32(uint32(t)>>11) & 1
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if r == 0 {
		goto c
	}
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = s
	return i
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2
	return 1
k:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	return q
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p == 0 {
		goto q
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l3 == 0 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	return e
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k != 0 {
		goto r
	}
s:
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = o
	h = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	base.MemoryFill(m, b, int32(0), int32(116))
	return h
r:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto s
t:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 <= g {
		goto v
	}
w:
	goto u
v:
	n = Fn12021(m, g)
	a = m.M
	goto w
q:
	return -1
b:
	f = 1
	goto p
o:
	base.MemoryCopy(m, b, l3, int32(112))
	goto b
n:
	x = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	goto b
m:
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	goto b
}
func Fn14488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, p, q, b, r, d, s, t, u, v, g, w, x, y, h, i int32
	var z, A, B, C, j, k, D, l, E, n, F, G, H, I, J, o int32
	var K, L, N, O, P, Q, R, e, c, S int32
	var T, U, V, W int64
	f = 0
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < f {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b == 0 {
		e = f
		goto b
	}
	if l0 == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	d = r
g:
	switch l1 - 101 {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47:
		goto i
	case 48:
		goto j
	case 49:
		goto k
	case 50:
		goto l
	case 51:
		goto m
	case 52:
		goto n
	case 53:
		goto o
	default:
	}
	switch l1 - 2 {
	case 0:
		goto p
	default:
	case 9:
		goto q
	}
i:
	if d == 0 {
		e = f
		goto b
	}
	Q = Fn14237(m, d, l1, l2, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	e = Q
b:
	c = e
a:
	S = m.G0
	m.G0 = S + 32
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d = 0
	goto g
p:
	if d == 0 {
		goto r
	}
	O = Fn14237(m, d, 2, l2, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	c = O
	goto a
q:
	if d == 0 {
		e = f
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 2 {
		goto s
	}
	l = h
t:
	if l == 5 {
		goto u
	}
v:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = G & -16
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H != 6 {
		e = 0
		goto b
	}
	I = Fn14237(m, d, 11, l2, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	K = *(*int32)(unsafe.Add(a, uint32(o)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	N = *(*int32)(unsafe.Add(a, uint32(o)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = L | N&15
	c = I
	goto a
h:
	if d == 0 {
		e = f
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = t & -16
	u = Fn14237(m, d, 101, l2, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	w = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	y = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x | y&15
	c = u
	goto a
o:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	c = 1
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l3
	c = 1
	goto a
m:
	W = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l3))) = W
	c = 1
	goto a
l:
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	c = 1
	goto a
k:
	U = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l3))) = U
	c = 1
	goto a
j:
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	c = 1
	goto a
c:
	return 0
s:
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if i == 0 {
		goto d
	}
	z = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b+48, b+52, b+60)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = B & -16
	k = 0
w:
	if k == 0 {
		e = f
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	l = D
	goto t
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 0 < C {
		goto x
	}
	j = 6
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	k = 1
	goto w
x:
	j = 5
	goto y
u:
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	n = Fn14484(m, l0, b, E, 6)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if n <= 0 {
		e = n
		goto b
	}
	goto v
r:
	c = 1
	goto a
}
func Fn14687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, T, g, U, V, W, X, i, Y, Z, k, l, D, e, b, f int32
	var d, h, r, n, c, E, F, G, aa, H, j, ab, o, s, ac, I int32
	var t, J, ad, ae, u, K, af, L, v, ag, p, N, q, w, x, O int32
	var P, ah, ai, y, z, A, Q, aj, ak, B, al, am, R, S int32
	C = 0
	Fn14317(m, l3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = Fn14319(m, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if g == 0 {
		u = C
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = Fn14345(m, g, V<<1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		u = C
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < i {
		goto f
	}
	H = i
g:
	j = H << 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	if 0 < j {
		goto h
	}
	J = j
i:
	if J == 0 {
		goto j
	}
k:
	ad = Fn14685(m, l0, g, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	u = ad
b:
	if l3 != 0 {
		goto l
	}
c:
	return u
a:
	return 0
f:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	k = Y + i<<2 - 4
	l = Z + i<<3 - 8
	D = i + 1
m:
	e = 4
	b = *(*int32)(unsafe.Add(a, uint32(k)))
	f = 16
	d = 1
	h = 64
	r = 24
	n = 8
	*(*int32)(unsafe.Add(a, uint32(l+e))) = int32(uint32(b)>>14)&f | int32(uint32(b)>>(uint(f)%32))&d | int32(uint32(b)>>13)&h | int32(uint32(b)>>15)&e | (int32(uint32(b)>>23)&e|(int32(uint32(b)>>21)&h|(int32(uint32(b)>>22)&f|int32(uint32(b)>>(uint(r)%32))&d)))<<(uint(f)%32) | (int32(uint32(b)>>27)&e|(int32(uint32(b)>>25)&h|(int32(uint32(b)>>26)&f|int32(uint32(b)>>28)&d)))<<(uint(r)%32) | (int32(uint32(b)>>19)&e|(int32(uint32(b)>>17)&h|(int32(uint32(b)>>18)&f|int32(uint32(b)>>20)&d)))<<(uint(n)%32)
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	E = 2
	F = 3
	*(*int32)(unsafe.Add(a, uint32(l))) = c<<(uint(E)%32)&f | c&d | c<<(uint(F)%32)&h | c<<(uint(d)%32)&e | (int32(uint32(c)>>7)&e|(int32(uint32(c)>>5)&h|(int32(uint32(c)>>6)&f|int32(uint32(c)>>(uint(n)%32))&d)))<<(uint(f)%32) | (int32(uint32(c)>>11)&e|(int32(uint32(c)>>9)&h|(int32(uint32(c)>>10)&f|int32(uint32(c)>>12)&d)))<<(uint(r)%32) | (int32(uint32(c)>>(uint(F)%32))&e|(int32(uint32(c)>>(uint(d)%32))&h|(int32(uint32(c)>>(uint(E)%32))&f|int32(uint32(c)>>(uint(e)%32))&d)))<<(uint(n)%32)
	G = D - d
	if uint32(d) < uint32(G) {
		k = k - e
		l = l - n
		D = G
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = aa
	goto g
h:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	o = j
	s = ab + j<<2 - 4
n:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac != 0 {
		t = o
		goto o
	}
	I = 1
	if I < o {
		o = o - I
		s = s - 4
		goto n
	}
	t = 0
o:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
	J = t
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	goto k
l:
	K = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if K != 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	L = af - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = L
	v = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	p = *(*int32)(unsafe.Add(a, uint32(ag+L<<2)))
	if uint32(v) <= uint32(p) {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	q = v - p
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = N - q
	w = 1
	x = (N - w) & 15
	if q&w == 0 {
		y = q
		z = x
		goto e
	}
	O = 1
	P = q - O
	if x != 0 {
		y = P
		z = x - O
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ai
	y = P
	z = 15
e:
	if v == p+w {
		goto d
	}
	A = z
	Q = y
q:
	if A == 0 {
		goto r
	}
	B = A - 1
s:
	if B != 0 {
		goto t
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = am
	R = 15
u:
	S = Q - 2
	if S != 0 {
		A = R
		Q = S
		goto q
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = p
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = K - 1
	goto c
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ak
	B = 15
	goto s
t:
	R = B - 1
	goto u
}
func Fn14719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var be, bf, bg, bh, d, i, j, k, bi, ac, bj, l, g, ad, ae, af int32
	var n, ag, ah, o, p, ai, aj, q, r, ak, s, t, al, u, v, am int32
	var an, ao, ap, aq, ar, as, at, bk, w, au, av, x, aw, y, z, ax int32
	var A, B, ay, C, D, az, aA, E, bl, bm, bn, bo, aB, bp, bq, br int32
	var aC, aD, aE, bs, bt, bu, aF, bv, bw, bx, by, bz, bA, bB, e, F int32
	var G, H, bC, aG, bD, I, h, aH, aI, aJ, J, aK, aL, K, L, aM int32
	var aN, N, O, aO, P, Q, aP, R, S, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, bE, T, aY, aZ, U, a0, V, W, a1, X, Y, a2, Z, aa, a3 int32
	var a4, ab, bF, bG, bH, bI, a5, bJ, bK, bL, a6, a7, a8, bM, bN, bO int32
	var a9, f, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, ba, b0, b1 int32
	var b2, bb, b3, b4, b5, b6, b7, bc, b8, b9, ca, cb, cc, bd, c, b int32
	var cd int32
	be = m.G0
	m.G0 = be - 32
	bf = m.G0
	if bf < 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if bg == 0 {
		goto g
	}
h:
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = j - 1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if bi&4 != 0 {
		goto i
	}
	if j == 0 {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(bk+k<<2)))
	au = 0
	av = 16
	x = int32(uint32(w) >> (uint(av) % 32))
	if x != 0 {
		goto k
	}
	aw = au
l:
	if x != 0 {
		goto m
	}
	y = w
n:
	z = int32(uint32(y) >> 8)
	if z != 0 {
		goto o
	}
	ax = 0
p:
	if z != 0 {
		goto q
	}
	A = y
r:
	B = int32(uint32(A) >> 4)
	if B != 0 {
		goto s
	}
	ay = 0
t:
	if B != 0 {
		goto u
	}
	C = A
v:
	D = int32(uint32(C) >> 2)
	if D != 0 {
		goto w
	}
	az = 0
x:
	if D != 0 {
		goto y
	}
	aA = C
z:
	E = k<<5 | base.B2i32(w != au) | aw | ax | ay | az + base.B2i32(1 < uint32(aA))
d:
	bl = Fn14680(m, bh, E-1, -1, 0, l4)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		goto A
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if br == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+144))
	if aD != 0 {
		goto B
	}
	aF = aC
C:
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	by = *(*int32)(unsafe.Add(a, uint32(aF)+128))
	bz = m.T0[by].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, bv, bw, bx, l4)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		goto D
	}
E:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = G - 1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if bC&4 != 0 {
		goto F
	}
	if G == 0 {
		goto G
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(bE+H<<2)))
	aY = 0
	aZ = 16
	U = int32(uint32(T) >> (uint(aZ) % 32))
	if U != 0 {
		goto H
	}
	a0 = aY
I:
	if U != 0 {
		goto J
	}
	V = T
K:
	W = int32(uint32(V) >> 8)
	if W != 0 {
		goto L
	}
	a1 = 0
M:
	if W != 0 {
		goto N
	}
	X = V
O:
	Y = int32(uint32(X) >> 4)
	if Y != 0 {
		goto P
	}
	a2 = 0
Q:
	if Y != 0 {
		goto R
	}
	Z = X
S:
	aa = int32(uint32(Z) >> 2)
	if aa != 0 {
		goto T
	}
	a3 = 0
U:
	if aa != 0 {
		goto V
	}
	a4 = Z
W:
	ab = H<<5 | base.B2i32(T != aY) | a0 | a1 | a2 | a3 + base.B2i32(1 < uint32(a4))
e:
	bF = Fn14680(m, bB, ab-1, -1, 0, l4)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		goto X
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if bL == 0 {
		goto E
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+144))
	if a7 != 0 {
		goto Y
	}
	a9 = a6
Z:
	f = 0
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(a9)+132))
	bS = m.T0[bR].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, bP, bQ, l4)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS == 0 {
		c = f
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+132))
	bY = m.T0[bX].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, bU, bV, l4)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY == 0 {
		c = f
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	b1 = Fn14684(m, ba, ba, b0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		c = f
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+128))
	b6 = m.T0[b5].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, bb, bb, b3, l4)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 == 0 {
		c = f
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+128))
	cb = m.T0[ca].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, bc, bc, b8, l4)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		c = f
		goto c
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = bd
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bd
	c = 1
c:
	b = c
b:
	cd = m.G0
	m.G0 = cd + 32
	return b
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b = 0
	goto b
i:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < ac {
		goto aa
	}
	as = i
ab:
	if j != 0 {
		goto ac
	}
	at = 0
ad:
	E = at
	goto d
aa:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	l = bj
	g = k
	ad = i
	ae = ac
	af = i
ae:
	if g != 0 {
		goto af
	}
	n = -1
ag:
	ag = 0
	ah = 16
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	p = int32(uint32(o) >> (uint(ah) % 32))
	if p != 0 {
		goto ah
	}
	ai = ag
ai:
	aj = 0
	if p != 0 {
		goto aj
	}
	q = o
ak:
	r = int32(uint32(q) >> 8)
	if r != 0 {
		goto al
	}
	ak = aj
am:
	if r != 0 {
		goto an
	}
	s = q
ao:
	t = int32(uint32(s) >> 4)
	if t != 0 {
		goto ap
	}
	al = 0
aq:
	if t != 0 {
		goto ar
	}
	u = s
as:
	v = int32(uint32(u) >> 2)
	if v != 0 {
		goto at
	}
	am = 0
au:
	if v != 0 {
		goto av
	}
	an = u
aw:
	if g != 0 {
		goto ax
	}
	ao = ai | base.B2i32(o != aj) | ak | al | am + base.B2i32(1 < uint32(an))
ay:
	ap = (n^-1)&32 + ad + ao
	aq = 1
	ar = ae - aq
	if ar != 0 {
		l = l + 4
		g = g - aq
		ad = ap
		ae = ar
		af = n
		goto ae
	}
	as = ap
	goto ab
af:
	n = af
	goto ag
ah:
	ai = ah
	goto ai
aj:
	q = p
	goto ak
al:
	ak = 8
	goto am
an:
	s = r
	goto ao
ap:
	al = 4
	goto aq
ar:
	u = t
	goto as
at:
	am = 2
	goto au
av:
	an = v
	goto aw
ax:
	ao = ag
	goto ay
ac:
	at = as
	goto ad
j:
	E = 0
	goto d
k:
	aw = av
	goto l
m:
	y = x
	goto n
o:
	ax = 8
	goto p
q:
	A = z
	goto r
s:
	ay = 4
	goto t
u:
	C = B
	goto v
w:
	az = 2
	goto x
y:
	aA = D
	goto z
a:
	return 0
A:
	Fn14959(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn14960(m, 8981122, 731, 8805278)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aB = 0
	Fn14961(m, 16, 524291, aB, aB)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	b = 0
	goto b
B:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bs = m.T0[aD].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, aE, aE, l4)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		bu = *(*int32)(unsafe.Add(a, uint32(l0)))
		aF = bu
		goto C
	}
	b = 0
	goto b
D:
	b = 0
	goto b
F:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < aG {
		goto az
	}
	aW = F
aA:
	if G != 0 {
		goto aB
	}
	aX = 0
aC:
	ab = aX
	goto e
az:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	I = bD
	h = H
	aH = F
	aI = aG
	aJ = F
aD:
	if h != 0 {
		goto aE
	}
	J = -1
aF:
	aK = 0
	aL = 16
	K = *(*int32)(unsafe.Add(a, uint32(I)))
	L = int32(uint32(K) >> (uint(aL) % 32))
	if L != 0 {
		goto aG
	}
	aM = aK
aH:
	aN = 0
	if L != 0 {
		goto aI
	}
	N = K
aJ:
	O = int32(uint32(N) >> 8)
	if O != 0 {
		goto aK
	}
	aO = aN
aL:
	if O != 0 {
		goto aM
	}
	P = N
aN:
	Q = int32(uint32(P) >> 4)
	if Q != 0 {
		goto aO
	}
	aP = 0
aP:
	if Q != 0 {
		goto aQ
	}
	R = P
aR:
	S = int32(uint32(R) >> 2)
	if S != 0 {
		goto aS
	}
	aQ = 0
aT:
	if S != 0 {
		goto aU
	}
	aR = R
aV:
	if h != 0 {
		goto aW
	}
	aS = aM | base.B2i32(K != aN) | aO | aP | aQ + base.B2i32(1 < uint32(aR))
aX:
	aT = (J^-1)&32 + aH + aS
	aU = 1
	aV = aI - aU
	if aV != 0 {
		I = I + 4
		h = h - aU
		aH = aT
		aI = aV
		aJ = J
		goto aD
	}
	aW = aT
	goto aA
aE:
	J = aJ
	goto aF
aG:
	aM = aL
	goto aH
aI:
	N = L
	goto aJ
aK:
	aO = 8
	goto aL
aM:
	P = O
	goto aN
aO:
	aP = 4
	goto aP
aQ:
	R = Q
	goto aR
aS:
	aQ = 2
	goto aT
aU:
	aR = S
	goto aV
aW:
	aS = aK
	goto aX
aB:
	aX = aW
	goto aC
G:
	ab = 0
	goto e
H:
	a0 = aZ
	goto I
J:
	V = U
	goto K
L:
	a1 = 8
	goto M
N:
	X = W
	goto O
P:
	a2 = 4
	goto Q
R:
	Z = Y
	goto S
T:
	a3 = 2
	goto U
V:
	a4 = aa
	goto W
X:
	Fn14959(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Fn14960(m, 8981122, 746, 8805278)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	a5 = 0
	Fn14961(m, 16, 524291, a5, a5)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	b = 0
	goto b
Y:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bM = m.T0[a7].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, a8, a8, l4)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != 0 {
		bO = *(*int32)(unsafe.Add(a, uint32(l0)))
		a9 = bO
		goto Z
	}
	b = 0
	goto b
}
func Fn15908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, w, x, h, y, z, c, A, e, i, j, f, k, B, l, n int32
	var C, D, E, o, F, d, p, q, g, r, G, s, t, H, I, J int32
	var u, K, L, N, v, O int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch z - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	Fn14959(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn14960(m, 8977195, 209, 8458794)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 15, 124, v, v)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8977195, 202, 8458794)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 15, 786690, h, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return 0
	}
a:
	return 0
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(d) < uint32(l2) {
		goto e
	}
	q = l2 + b
	if d != l2 {
		goto f
	}
g:
	H = int32(*(*int8)(unsafe.Add(a, uint32(q-1))))
	if 0 <= H {
		goto h
	}
i:
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8977195, 156, 8607935)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 15, 126, u, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 0
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = int32(*(*int8)(unsafe.Add(a, uint32(b+c-1))))
	e = A >> 7
	if uint32(c) < uint32(l2) {
		goto j
	}
	j = l2 + b
	if c != l2 {
		goto k
	}
l:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j-1))))
	if 0 <= base.I32_extend8_s(C^e) {
		goto m
	}
n:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8977195, 156, 8607935)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 15, 126, o, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return 0
j:
	i = l2 - c
	if i != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	return 1
o:
	base.MemoryFill(m, c+l1, e, i)
	goto p
q:
	base.MemoryCopy(m, l1, b, c)
	goto r
m:
	if l2 != 0 {
		goto s
	}
t:
	return 1
k:
	f = j
	k = c - l2
u:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if B != e&255 {
		goto n
	}
	l = 1
	n = k - l
	if n != 0 {
		f = f + l
		k = n
		goto u
	}
	goto l
s:
	base.MemoryCopy(m, l1, b, l2)
	goto t
e:
	p = l2 - d
	if p != 0 {
		goto v
	}
w:
	if d != 0 {
		goto x
	}
y:
	return 1
v:
	base.MemoryFill(m, d+l1, int32(0), p)
	goto w
x:
	base.MemoryCopy(m, l1, b, d)
	goto y
h:
	if l2 != 0 {
		goto z
	}
A:
	return 1
f:
	g = q
	r = d - l2
B:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if G != 0 {
		goto i
	}
	s = 1
	t = r - s
	if t != 0 {
		g = g + s
		r = t
		goto B
	}
	goto g
z:
	base.MemoryCopy(m, l1, b, l2)
	goto A
}
func Fn16817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, D, E, F, p, G, H, I, q, J, K, L, r, N, s int32
	var O, P, t, Q, u, R, S, T, l, U, V, W, v, X, w, x int32
	var d, Y, Z, aa, y, n, ab, ac, z, e, A, c, ad, ae, af, ag int32
	var B, ah, ai, aj, f, g, h, i, ak, al, o, am, an, ao, C, j int32
	var ap int32
	k = 0
	b = Fn14131(m, 23564128)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if b == 0 {
		goto i
	}
	if l0 == 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14046(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = Fn16084(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r == 0 {
		goto c
	}
	s = 0
	if b == s {
		goto k
	}
	u = l1 & 4096
	if u != 0 {
		goto l
	}
	if l3 != -1 {
		goto m
	}
	y = s
	n = k
n:
	if l1 != 0 {
		z = y
		e = n
		goto e
	}
	Fn14084(m, n)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	j = 1
d:
	if j == 0 {
		goto c
	}
	return b
a:
	return 0
i:
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8974970, 297, 9086947)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 11, 524301, p, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return 0
c:
	Fn16966(m, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	return 0
j:
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8974970, 339, 8489965)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 11, 786690, q, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
k:
	Fn14959(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn14960(m, 8974970, 355, 8995760)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 11, 786690, t, t)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = 0
	goto d
f:
	j = C
	goto d
b:
	Fn14959(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn14960(m, 8974970, h, 8995760)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 11, i, o, o)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn14156(m, g)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn14084(m, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	C = o
	goto f
e:
	A = 524301
	c = Fn14131(m, 23328344)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if c == 0 {
		goto o
	}
	if u != 0 {
		goto g
	}
	if l3 != -1 {
		goto g
	}
	ae = Fn14069(m, c, l1, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		B = e
		goto h
	}
	f = e
	g = c
	h = 389
	i = A
	goto b
p:
	ac = *(*int32)(unsafe.Add(a, uint32(l)+4))
	z = ac
	e = l
	goto e
l:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = Fn16077(m, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = Fn14063(m, 0, l2, l3, l1, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if l != 0 {
		goto p
	}
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14960(m, 8974970, 362, 8995760)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 11, 524301, v, v)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	j = 0
	goto d
m:
	w = 524301
	x = 369
	d = Fn14086(m, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if d == 0 {
		f = d
		g = k
		h = x
		i = w
		goto b
	}
	Z = Fn14081(m, d, l2, l3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		f = d
		g = k
		h = x
		i = w
		goto b
	}
	y = l1
	n = d
	goto n
o:
	f = e
	g = 0
	h = 384
	i = A
	goto b
h:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ai = Fn16457(m, ah, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		C = 1
		goto f
	}
	f = B
	g = c
	h = 397
	i = 524303
	goto b
g:
	Fn14068(m, c, z, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	B = 0
	goto h
}
func Fn17004(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, v, b, l, w, x, f, y, z, c, A, B, C, g, D, E int32
	var n, F, G, H, I, o, J, K, p, q, L, N, O, P, Q, R int32
	var S, h, T, U, V, W, X, i, Y, d, Z, aa, r, ab, ac, s int32
	var ad, t, ae, af, ag, u, ah, e, ai, j int32
	k = 0
	v = m.G0
	b = v - 16
	m.G0 = b
	if l1 != 0 {
		goto f
	}
	l = k
g:
	if l == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z != 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if K != 0 {
		goto j
	}
k:
	Fn14959(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn14960(m, 8972816, 365, 8481617)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 11, 111, i, i)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = i
b:
	Fn14126(m, e, 23565016)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	j = 0
c:
	m.G0 = b + 16
	return j
f:
	l = l0
	goto g
h:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8972816, 329, 8481617)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 11, 786690, f, f)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		j = f
		goto c
	}
a:
	return 0
l:
	Fn14959(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn14960(m, 8972816, 344, 8481617)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 11, 124, u, u)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = c
	goto b
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn14126(m, Z, 23565016)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = r + 1
	if base.B2i32(0 < r) == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t != 0 {
		goto n
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	j = 1
	goto c
i:
	c = Fn14131(m, 23565016)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if n == 0 {
		goto l
	}
	F = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		d = c
		goto d
	}
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8972816, 340, 8481617)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 11, 126, o, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = c
	goto b
o:
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8972816, 335, 8481617)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 11, 524301, g, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = g
	goto b
j:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	q = Fn15147(m, l1, 134, 9060949, 8638432)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn15129(m, q, b+12, b+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto p
	}
	h = k
q:
	Fn15139(m, q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, U, 8972816, 361)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if h != 0 {
		d = h
		goto d
	}
	goto k
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = Fn14112(m, 0, b+4, Q, 23565016)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = R
	goto q
m:
	Fn14959(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn14960(m, 8972816, 371, 8481617)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	s = 0
	Fn14961(m, 11, 786691, s, s)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = d
	goto b
n:
	Fn15598(m, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn17396(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, D, e, x, y, c, i, j, k, l, n, o, p, E, F, G int32
	var H, t, I, J, K, q, r, s, f, g, h, z, A, L, N, O int32
	var P, u, Q, R, S, T, U, v, V, B, C, W, X, Y, Z, w int32
	var aa, b int32
	var ab, ac int64
	d = 0
	D = m.G0
	e = D - 32
	m.G0 = e
	if l0 == d {
		b = d
		goto b
	}
	x = 1
	if l1 == 0 {
		b = x
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y == 0 {
		b = x
		goto b
	}
	c = l1
	i = 0
	j = y
	k = d
	l = d
	n = d
	o = d
	p = d
h:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch E - 105 {
	case 0:
		goto i
	default:
		q = i
		r = k
		s = l
		f = n
		g = o
		h = p
	case 2:
		goto j
	case 12:
		goto k
	}
c:
	z = c + 20
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A != 0 {
		c = z
		i = q
		j = A
		k = r
		l = s
		n = f
		o = g
		p = h
		goto h
	}
	if f == 0 {
		goto f
	}
	L = Fn15914(m, f, 16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto f
	}
	Fn14959(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn14960(m, 8988881, 114, 8530574)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 57, 104, u, u)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	b = u
b:
	m.G0 = e + 32
	return b
d:
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8967481, t, 8614070)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	Fn14961(m, 57, 252, 8908320, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = 0
	goto b
l:
	if k == 0 {
		q = i
		r = c
		s = l
		f = n
		g = o
		h = c
		goto c
	}
	t = 68
	goto d
e:
	q = i
	r = k
	s = l
	f = n
	g = o
	h = p
	goto c
k:
	H = Fn27948(m, 8426829, j+1)
	a = m.M
	if H == 0 {
		goto l
	}
	goto e
j:
	G = Fn27948(m, 8685434, j+1)
	a = m.M
	if G != 0 {
		goto e
	}
	if l == 0 {
		q = i
		r = k
		s = c
		f = n
		g = c
		h = p
		goto c
	}
	t = 57
	goto d
i:
	F = Fn27948(m, 8685448, j+1)
	a = m.M
	if F != 0 {
		goto e
	}
	if i == 0 {
		q = c
		r = k
		s = l
		f = c
		g = o
		h = p
		goto c
	}
	t = 46
	goto d
a:
	return 0
f:
	if g == 0 {
		goto g
	}
	R = Fn15914(m, g, 32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto g
	}
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8988881, 119, 8530574)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 57, 104, v, v)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	b = v
	goto b
g:
	B = 1
	if h == 0 {
		b = B
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ac
	C = 16
	W = Fn15929(m, h, e+C, C)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		b = B
		goto b
	}
	Fn14959(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn14960(m, 8988881, 129, 8530574)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 57, 104, w, w)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	b = w
	goto b
}
func Fn18618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, v, c, w, x, g, y, z, l, A, n, B, C, o, D, i int32
	var E, F, p, G, h, H, q, e, I, J, K, r, L, j, N, O int32
	var P, s, Q, R, k, t, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, u, d, ag, ah, f int32
	b = 0
	v = m.G0
	c = v - 80
	m.G0 = c
	w = Fn18619(m, l0, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		f = b
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	if l1 == q {
		f = b
		goto c
	}
	if l2 == 0 {
		f = b
		goto c
	}
	e = Fn15015(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	j = Fn15111(m, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if uint32(l2) <= uint32(j-1) {
		d = b
		goto b
	}
	O = Fn15022(m, e, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		d = b
		goto b
	}
	if h != 1048576 {
		goto h
	}
	t = 1048576
i:
	S = Fn15023(m, e, i, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		d = b
		goto b
	}
	U = Fn15025(m, e, c+16, c+12)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		d = b
		goto b
	}
	W = Fn15022(m, e, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		d = b
		goto b
	}
	Y = Fn15023(m, e, c+16, j)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		d = b
		goto b
	}
	aa = Fn15023(m, e, n, H)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		d = b
		goto b
	}
	ac = Fn15023(m, e, c+16, j)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		d = b
		goto b
	}
	ae = Fn15025(m, e, c+16, c+12)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		d = b
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u != 0 {
		goto j
	}
k:
	d = 1
b:
	Fn15016(m, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn15844(m, c+16, 64)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = d
c:
	m.G0 = c + 80
	return f
a:
	return 0
d:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8984046, 139, 8777873)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 57, 129, l, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = b
	goto c
e:
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8984046, 143, 8777873)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 57, 255, o, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = b
	goto c
f:
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8984046, 147, 8777873)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 57, 130, p, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = b
	goto c
g:
	Fn14959(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14960(m, 8984046, 303, 9100168)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 57, 129, r, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = b
	goto b
h:
	s = 0
l:
	Q = Fn15023(m, e, i, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		d = b
		goto b
	}
	k = s + h
	if uint32(k) < uint32(1048576-h) {
		s = k
		goto l
	}
	t = 1048576 - k
	goto i
j:
	base.MemoryCopy(m, l1, c+16, u)
	goto k
}
func Fn19961(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, e, l, I, n, o, J, K, p, L, q, h, N, O, r, s int32
	var P, Q, R, S, t, u, b, v, c, T, U, w, x, V, W, i int32
	var y, z, f, j, A, X, Y, B, k, Z, aa, C, ab, ac, ad, D int32
	var ae, af, d, E, g int32
	var ag, F, ah, G, ai, aj int64
	_ = Q
	H = m.G0
	e = H - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if I == 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h) <= uint32(q) {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if N == 0 {
		goto g
	}
h:
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ag * base.I64_extend_i32_u(h)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != 0 {
		goto i
	}
	t = h
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = t
d:
	if l1 == 0 {
		goto k
	}
	u = l0 + 112
	b = l1
l:
	v = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(T) < uint32(c) {
		d = v
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if U&16 != 0 {
		d = v
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	w = 1
	x = base.B2i32(c != w)
	if x == 0 {
		goto m
	}
	G = F
n:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	C = m.T0[aa].(func(*base.Module, int32, int32, int32, int64) int32)(m, B, k, base.I32_wrap_i64(G), F*base.I64_extend_i32_u(c-w))
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if x == 0 {
		goto o
	}
p:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(ac) < uint32(c) {
		goto q
	}
r:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = ad + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if D == 0 {
		d = C
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn20179(m, D, c, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	d = C
b:
	if d != 0 {
		g = d
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if E != 0 {
		b = E
		goto l
	}
	g = d
c:
	m.G0 = e + 16
	return g
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	K = *(*int32)(unsafe.Add(a, uint32(n)+24))
	p = m.T0[K].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, n, o, l, J&17334113|30, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if p != 0 {
		g = p
		goto c
	}
	goto f
a:
	return 0
g:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(O) <= uint32(q) {
		goto d
	}
	goto h
i:
	P = *(*int32)(unsafe.Add(a, uint32(s)+40))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, r, 5, e+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = S
	goto j
k:
	g = 0
	goto c
m:
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = *(*int32)(unsafe.Add(a, uint32(W)+112))
	y = 16
	z = -16711936
	f = 8
	j = int32(uint32((i^base.I32_rotr(i, y))&z)>>(uint(f)%32)) ^ base.I32_rotr(i, f) + 1
	A = int32(uint32((j^base.I32_rotr(j, y))&z)>>(uint(f)%32)) ^ base.I32_rotr(j, f)
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = A
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(X)+92)) = A
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(Y)+96)) = -862638592
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	G = ah
	goto n
o:
	ai = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(u))) = aj
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	goto r
}
func Fn20187(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, N, b, h, O, P, p, q, r, Q, s, t, c, R, S, u int32
	var i, T, v, j, f, w, x, k, y, z, A, B, g, C, D, l int32
	var U, V, E, d, F, G, W, H, I, J, n, K, L, e int32
	o = 0
	N = m.G0
	b = N - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if h != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	e = o
a:
	m.G0 = b + 32
	return e
b:
	p = 33
	q = 12
	r = int32(uint32(h+p) >> (uint(q) % 32))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	s = int32(uint32(Q+p) >> (uint(q) % 32))
	if uint32(r) < uint32(s) {
		n = o
		goto c
	}
	t = l1 * 383 & 8191
	c = r
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c < R {
		goto i
	}
j:
	i = Fn20188(m, l0, c, b+24)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if v == 0 {
		goto k
	}
	j = i
	f = v
l:
	if c == 0 {
		goto m
	}
	x = f
	k = c<<12 - 34
n:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if j != 0 {
		e = j
		goto a
	}
	y = f + 16384
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y+t<<1))))
	if z != 0 {
		goto o
	}
p:
	if s < c {
		c = c - 1
		goto h
	}
	n = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	e = 0
	goto a
f:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	if O != 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+50)))
	if P != 0 {
		goto b
	}
	goto g
k:
	K = 1
	if uint32(i) <= uint32(K) {
		goto q
	}
	L = i
r:
	e = L
	goto a
i:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = *(*int32)(unsafe.Add(a, uint32(S+c<<2)))
	if u != 0 {
		j = 0
		f = u
		goto l
	}
	goto j
d:
	return 0
m:
	w = f + 136
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	x = w
	k = 0
	goto n
o:
	A = z
	B = -8193
	g = 0
	C = t
s:
	D = A & 65535
	l = k + D
	if uint32(h) < uint32(l) {
		d = g
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(l) < uint32(U) {
		d = g
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(x+(D-1)&4095<<2)))
	if V == l1 {
		goto t
	}
	E = g
u:
	d = E
e:
	F = B + 1
	if F == 0 {
		goto v
	}
	H = 1
	I = (C + H) & 8191
	J = int32(*(*uint16)(unsafe.Add(a, uint32(y+I<<(uint(H)%32)))))
	if J != 0 {
		A = J
		B = F
		g = d
		C = I
		goto s
	}
	if d != 0 {
		n = d
		goto c
	}
	goto p
t:
	E = l
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 71118
	*(*int32)(unsafe.Add(a, uint32(b))) = 8645452
	G = 11
	Fn19851(m, G, 9005116, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	e = G
	goto a
q:
	L = K
	goto r
}
func Fn20214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, b, G, q, d, h, k, r, H, I, J, s, K, L, t, u int32
	var N, O, l, P, n, Q, R, S, v, w, x, y, T, z, U, o int32
	var c, V, W, A, B, C, p, D, f, e, i, g, X, j, Y, Z int32
	var aa, E int32
	F = m.G0
	b = F - 16
	m.G0 = b
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if G == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[165]))
	d = l1
e:
	h = d + 1
	if 2 <= uint32(h) {
		goto h
	}
	u = 0
i:
	if h == u {
		d = h
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	O = base.I32_div_u_s(q, N)
	if d == O {
		d = h
		goto e
	}
	l = d + 1
	P = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(P) < uint32(l) {
		goto a
	}
	n = Fn20208(m, l0, l, b+7, b+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if n != 0 {
		goto f
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if R != 4 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S != l1 {
		goto a
	}
	f = 101
	e = 0
	i = l
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	if l2 != 0 {
		goto j
	}
	if e == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+72))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	if X&32 != 0 {
		goto k
	}
	Fn19910(m, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
d:
	m.G0 = b + 16
	if f != 101 {
		goto l
	}
	E = 0
m:
	return E
a:
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 != 0 {
		goto n
	}
	y = 2
o:
	T = *(*int32)(unsafe.Add(a, uint32(x)+220))
	z = m.T0[T].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, l1, b+12, y)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if z == 0 {
		goto p
	}
	f = z
	e = 0
	i = w
	goto c
h:
	k = 1
	r = d - k
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = base.I32_div_u_s(H, int32(5))
	J = base.I32_rem_u_s(r, I+k)
	s = r - J
	K = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	L = base.I32_div_u_s(q, K)
	if s+k == L {
		goto q
	}
	t = 2
r:
	u = t + s
	goto i
q:
	t = 3
	goto r
f:
	v = 0
	if n != 0 {
		f = n
		e = v
		i = v
		goto c
	}
	goto a
b:
	return 0
g:
	p = *(*int32)(unsafe.Add(a, uint32(C)))
	D = 8
	f = 0
	e = c
	i = int32(uint32((p^base.I32_rotr(p, int32(16)))&-16711936)>>(uint(D)%32)) ^ base.I32_rotr(p, D)
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	A = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = A
	if l1 == 1 {
		goto t
	}
	B = 0
u:
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(B)
	C = A
	goto g
n:
	y = w
	goto o
p:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = *(*int32)(unsafe.Add(a, uint32(o)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l1 != V {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+56))
	C = W
	goto g
t:
	B = 100
	goto u
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	goto d
k:
	j = *(*int32)(unsafe.Add(a, uint32(g)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+144))
	*(*int32)(unsafe.Add(a, uint32(j)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(j)+128))
	*(*int32)(unsafe.Add(a, uint32(j)+128)) = Z - 1
	goto d
l:
	E = f
	goto m
}
func Fn20231(m *base.Module, l0 int32) {
	a := m.M
	var e, k, l, n, f, i, o, b, g, p, q, r, s, t, u, v int32
	var w, x, y, h, z, A, B, C, D, E, F, G, H, I, d, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, j, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah int32
	var c int64
	_, _, _, _, _, _, _, _ = t, v, D, F, Q, S, ab, ad
	e = 0
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < e {
		goto b
	}
	if l0 != 0 {
		goto c
	}
d:
	ah = m.G0
	m.G0 = ah + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < n {
		goto e
	}
f:
	X = *(*int32)(unsafe.Add(a, _consts[166]))
	if X != 0 {
		goto g
	}
h:
	af = *(*int32)(unsafe.Add(a, _consts[167]))
	m.T0[af].(func(*base.Module, int32))(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto d
e:
	f = e
	i = e
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = o + f
	g = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if g != 0 {
		goto j
	}
k:
	h = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if h != 0 {
		goto l
	}
m:
	d = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if d != 0 {
		goto n
	}
o:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	j = i + 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j < W {
		f = f + 56
		i = j
		goto i
	}
	goto f
j:
	p = *(*int32)(unsafe.Add(a, _consts[166]))
	if p != 0 {
		goto p
	}
q:
	x = *(*int32)(unsafe.Add(a, _consts[167]))
	m.T0[x].(func(*base.Module, int32))(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto k
p:
	q = *(*int32)(unsafe.Add(a, _consts[168]))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = 25702016
		u = *(*int32)(unsafe.Add(a, _consts[169]))
		*(*int32)(unsafe.Add(a, _consts[169])) = u - r
		v = 25702052
		w = *(*int32)(unsafe.Add(a, _consts[170]))
		*(*int32)(unsafe.Add(a, _consts[170])) = w - 1
		goto q
	}
a:
	return
l:
	z = *(*int32)(unsafe.Add(a, _consts[166]))
	if z != 0 {
		goto r
	}
s:
	H = *(*int32)(unsafe.Add(a, _consts[167]))
	m.T0[H].(func(*base.Module, int32))(m, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto m
r:
	A = *(*int32)(unsafe.Add(a, _consts[168]))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 25702016
	E = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, _consts[169])) = E - B
	F = 25702052
	G = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, _consts[170])) = G - 1
	goto s
n:
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn20231(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[166]))
	if L != 0 {
		goto t
	}
u:
	U = *(*int32)(unsafe.Add(a, _consts[167]))
	m.T0[U].(func(*base.Module, int32))(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto o
t:
	N = *(*int32)(unsafe.Add(a, _consts[168]))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 25702016
	R = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, _consts[169])) = R - O
	S = 25702052
	T = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, _consts[170])) = T - 1
	goto u
g:
	Y = *(*int32)(unsafe.Add(a, _consts[168]))
	Z = m.T0[Y].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = 25702016
	ac = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, _consts[169])) = ac - Z
	ad = 25702052
	ae = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, _consts[170])) = ae - 1
	goto h
}
func Fn20522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, D, j, E, t, F, b, k, i, u, v, w, x, d, G, H int32
	var I, J, l, e, y, K, L, z, A, B, f, c, N, O, P, Q int32
	var g, R, S, T, n, U, V, W, X, o, p, q, Y, r, C, Z int32
	var h int32
	s = 0
	D = m.G0
	j = D - 16
	m.G0 = j
	if l2 == s {
		h = l1
		goto a
	}
	if l1 != 0 {
		goto f
	}
	t = 0
g:
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if F <= 0 {
		h = l1
		goto a
	}
	b = l1
	k = s
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = k << 4
	v = l2 + 8 + u
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != 0 {
		goto i
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if J != 0 {
		h = b
		goto a
	}
	if l3 != 0 {
		goto j
	}
	g = 0
d:
	if b == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n < U {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = Fn20508(m, V, b, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	o = W
m:
	if o != 0 {
		q = o
		goto e
	}
	r = 0
n:
	C = k + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if C < Z {
		b = r
		k = C
		goto h
	}
	h = r
a:
	m.G0 = j + 16
	return h
f:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = E
	goto g
b:
	N = Fn20569(m, c, j+12, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if N == 0 {
		g = f
		goto d
	}
	P = 122
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q & -805308417
	g = f
	goto d
j:
	B = 0
	f = B
	c = B
	goto b
o:
	if l3 == 0 {
		g = d
		goto d
	}
	l = 0
	if d == l {
		goto p
	}
	e = d
q:
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y&532480 == 0 {
		goto r
	}
	if y&524288 != 0 {
		goto s
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if L != 114 {
		goto t
	}
	z = e + 12
u:
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A != 0 {
		e = A
		goto q
	}
	f = d
	c = l
	goto b
i:
	x = 0
	d = Fn20498(m, i, w, x, x)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if H == 0 {
		goto o
	}
	if d == 0 {
		h = b
		goto a
	}
	Fn19857(m, i, d)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		h = b
		goto a
	}
c:
	return 0
p:
	f = 0
	c = l
	goto b
r:
	f = d
	c = e
	goto b
s:
	K = *(*int32)(unsafe.Add(a, uint32(e)+20))
	z = K + 8
	goto u
t:
	f = d
	c = e
	goto b
e:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	*(*uint8)(unsafe.Add(a, uint32(q+t<<4+u+16))) = uint8(Y)
	r = q
	goto n
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
	p = b + n<<4
	*(*int32)(unsafe.Add(a, uint32(p+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(p+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(p+8))) = g
	q = b
	goto e
k:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = Fn20442(m, R, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	o = S
	goto m
}
func Fn20576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, d, c, s, F, i, t, u, G, v, w, H, I, J, x, y int32
	var b, K, z, A, f, j, L, k, N, O, P, Q, h, B, l, R int32
	var n, S, o, p, T, q, g, r, U, V, W, X, Y int32
	var e, C, D int64
	_ = W
	E = m.G0
	d = E - 32
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if s == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = F + 12
	t = -1
f:
	u = t + 1
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if s != G {
		i = i + 16
		t = u
		goto f
	}
	v = u
g:
	if l2 == 0 {
		goto h
	}
	w = 0
	H = Fn20498(m, c, l2, w, w)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = H
	y = J
i:
	b = Fn19876(m, y, 56)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if b != 0 {
		goto j
	}
k:
	g = 0
	r = Fn20433(m, l0, g, b, x, g, g, g, 131072, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	V = 10
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = D
	W = Fn20429(m, l0, r, d+4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if r != 0 {
		goto l
	}
b:
	m.G0 = d + 32
	return
e:
	v = -32768
	goto g
h:
	x = 0
	y = c
	goto i
a:
	return
j:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b+48))) = e
	z = b + 24
	*(*int64)(unsafe.Add(a, uint32(z))) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(b+40))) = e
	*(*int64)(unsafe.Add(a, uint32(b+32))) = e
	*(*int64)(unsafe.Add(a, uint32(b+16))) = e
	A = b + 8
	*(*int64)(unsafe.Add(a, uint32(A))) = e
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b+52))) = f
	*(*int32)(unsafe.Add(a, uint32(z))) = -1
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == f {
		l = f
		goto c
	}
	L = Fn27955(m, j)
	a = m.M
	k = L + 1
	C = base.I64_extend_i32_u(k)
	if c != 0 {
		goto m
	}
	P = Fn19863(m, C)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = P
n:
	B = 0
	if h == B {
		l = B
		goto c
	}
	if k != 0 {
		goto o
	}
p:
	l = h
c:
	*(*int32)(unsafe.Add(a, uint32(A))) = l
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = *(*int32)(unsafe.Add(a, uint32(R+v<<4)))
	if n == 0 {
		q = f
		goto d
	}
	S = Fn27955(m, n)
	a = m.M
	o = S + 1
	p = Fn19876(m, c, base.I64_extend_i32_u(o))
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if p == 0 {
		q = f
		goto d
	}
	if o != 0 {
		goto q
	}
r:
	q = p
d:
	*(*int32)(unsafe.Add(a, uint32(b+52))) = q
	goto k
m:
	N = Fn19876(m, c, C)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = N
	goto n
o:
	base.MemoryCopy(m, h, j, k)
	goto p
q:
	base.MemoryCopy(m, p, n, o)
	goto r
l:
	Fn20320(m, c, r, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var E, c, n, f, F, o, p, g, q, r, G, s, t, u, H, I int32
	var b, J, v, w, h, x, y, K, i, L, e, z, A, j, N, O int32
	var P, Q, k, B, R, S, T, U, V, W, l, X, C, D, Y, d int32
	var Z int32
	E = m.G0
	c = E - 16
	m.G0 = c
	n = l1 + 52
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	if F&1 != 0 {
		goto d
	}
	t = n
e:
	u = 0
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	b = Fn20045(m, l0, u, H, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if b == 0 {
		d = u
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+16))
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto f
	}
	h = v + 12
	x = -1
g:
	y = x + 1
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if w != K {
		h = h + 16
		x = y
		goto g
	}
	i = y
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	L = *(*int32)(unsafe.Add(a, uint32(v+i<<4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = L
	e = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	if z == 2 {
		goto i
	}
	A = e
j:
	if z == 1 {
		goto k
	}
	j = A
l:
	if j != 0 {
		goto m
	}
	P = Fn20628(m, l0, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		d = e
		goto b
	}
	if l4 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(k)+364))
	if B == 0 {
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k)+181)))
	if R != 0 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if S != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)+368))
	U = *(*int32)(unsafe.Add(a, uint32(l3)))
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	l = m.T0[B].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, T, 26, U, V, 0, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if l == 1 {
		goto n
	}
	if l&-3 == 0 {
		goto o
	}
	C = 1
	D = 8651362
p:
	Fn19917(m, l0, D, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C
	d = e
b:
	Fn20319(m, f, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.G0 = c + 16
	return d
d:
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if p == 0 {
		goto q
	}
	g = o + 12
	q = -1
r:
	r = q + 1
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if p != G {
		g = g + 16
		q = r
		goto r
	}
	s = r
s:
	t = o + s<<4
	goto e
q:
	s = -32768
	goto s
a:
	return 0
f:
	i = -32768
	goto h
i:
	A = 8425445
	goto j
k:
	j = 8836965
	goto l
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = 8768820
	Fn19917(m, l0, 9274242, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = e
	goto b
c:
	d = b
	goto b
o:
	if l != 0 {
		d = e
		goto b
	}
	goto c
n:
	C = 23
	D = 8893576
	goto p
}
func Fn20857(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, G, H, r, b, I, J, K, s, L, N, i, t, d, j, u int32
	var O, P, c, k, v, e, l, w, Q, R, n, x, f, o, y, S int32
	var T, z, U, V, A, W, X, g, B, h, C, D, Y, Z, aa, ab int32
	var ac, ad, p, E, F int32
	_, _, _, _, _, _ = G, J, L, U, W, ab
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if q != 0 {
		goto g
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if r != 0 {
		goto i
	}
j:
	return
g:
	G = Fn20461(m, l0, q)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto h
	}
a:
	return
i:
	b = r
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = Fn20504(m, l0, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if s != 0 {
		goto l
	}
m:
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if i == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t <= 0 {
		goto b
	}
	d = t
	j = i + 8
n:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if u != 0 {
		goto o
	}
	if d < 2 {
		goto b
	}
p:
	d = d - 1
	j = j + 16
	goto n
l:
	L = Fn20461(m, l0, s)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto m
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if v <= 0 {
		goto c
	}
	e = v
	l = k + 8
q:
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if w != 0 {
		goto r
	}
	if e < 2 {
		goto c
	}
s:
	e = e - 1
	l = l + 16
	goto q
o:
	O = Fn20461(m, l0, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto b
	}
	if 1 < d {
		goto p
	}
	goto b
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B <= 0 {
		goto f
	}
	h = g + 52
	C = 0
	D = B
t:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h-31))))
	if Y&4 != 0 {
		goto u
	}
	p = D
v:
	E = C + 1
	if E < p {
		h = h + 48
		C = E
		D = p
		goto t
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if F != 0 {
		b = F
		goto k
	}
	goto j
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if x <= 0 {
		goto d
	}
	f = x
	o = n + 8
w:
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if y != 0 {
		goto x
	}
	if f < 2 {
		goto d
	}
y:
	f = f - 1
	o = o + 16
	goto w
r:
	Q = Fn20461(m, l0, w)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto c
	}
	if 1 < e {
		goto s
	}
	goto c
d:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z != 0 {
		goto z
	}
A:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A == 0 {
		goto e
	}
	W = Fn20461(m, l0, A)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto e
x:
	S = Fn20461(m, l0, y)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto d
	}
	if 1 < f {
		goto y
	}
	goto d
z:
	U = Fn20461(m, l0, z)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto A
u:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = Fn20504(m, l0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	p = ad
	goto v
}
func Fn20931(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, d, n, v, w, p, g, x, y, z, A, q, B, C, D int32
	var r, E, F, G, h, s, H, I, J, K, t, L, N, O, f, P int32
	var Q, R, S, T, U, V, W, j, X, Y, Z int32
	var aa, ab, k, e, i, o, c int64
	var u float64
	_, _, _ = A, C, F
	l = m.G0
	b = l + -64
	m.G0 = b
	if l1 == 2 {
		goto g
	}
	h = 1
h:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(s)+16)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H&63)+uint32(_consts[171]))))
	switch I - 4 {
	case 0:
		goto i
	case 1:
		goto c
	default:
	}
j:
	i = 0
	if h&3 == 0 {
		c = i
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = Fn20914(m, l0, O, 2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if f != 0 {
		goto k
	}
	Fn19997(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = i
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if X&144 != 0 {
		goto l
	}
	Z = 4
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(Z)
	*(*int64)(unsafe.Add(a, uint32(j))) = c
c:
	m.G0 = b - -64
	return
g:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if n&36 != 0 {
		goto m
	}
	if n&8 != 0 {
		goto n
	}
	if n&18 == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v == 0 {
		goto d
	}
	w = m.G0
	p = 16
	g = w - p
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	A = Fn20042(m, x, g+8, y, z)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(g)+8))
	m.G0 = g + p
	k = ab
e:
	if uint64(k-1) < 15 {
		goto o
	}
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = Fn19921(m, B, 9176292, -1, q, -1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
o:
	h = base.I32_wrap_i64(k)
	goto h
d:
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = Fn19921(m, E, 9176292, -1, r, -1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
m:
	aa = *(*int64)(unsafe.Add(a, uint32(d)))
	k = aa
	goto e
n:
	u = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_gt(base.F64_abs(u), float64(9.223372036854775e+18)) != 0 {
		goto d
	}
	k = base.I64_trunc_sat_f64_s(u)
	goto e
a:
	return
i:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	J = Fn20372(m, s, l+-56)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto j
	}
	if h&4 != 0 {
		goto p
	}
	if h&8 == 0 {
		goto q
	}
	t = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = Fn20385(m, l+-56, t, L, 1)
	a = m.M
	c = base.I64_extend_i32_u(base.B2i32(N == t))
	goto b
p:
	c = 1
	goto b
q:
	c = 0
	goto b
k:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+35)))
	if Q != 0 {
		goto r
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+34)))
	if T != 0 {
		o = i
		goto f
	}
	if h&2 == 0 {
		goto s
	}
t:
	o = 1
f:
	Fn20410(m, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = o
	goto b
r:
	Fn19997(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn20410(m, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = i
	goto b
s:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+37)))
	if U != 0 {
		o = i
		goto f
	}
	goto t
l:
	Fn19920(m, j, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn21259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, y, b, i, z, l, n, A, B, C, D, o, E, F, p, G int32
	var g, H, I, J, K, q, L, N, O, h, P, Q, R, S, T, j int32
	var U, V, W, k, X, Y, r, Z, c, s, e, f, t int32
	var u, v, w, x int64
	_, _ = E, V
	d = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	if l2 < 4 {
		o = d
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if i != 0 {
		goto f
	}
	l = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	n = Fn20480(m, l0, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 0 <= n {
		o = n
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	C = Fn19881(m, 8573793, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = C
	t = 1
h:
	m.G0 = b + 16
	return t
d:
	E = Fn20084(m, l0, 3, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = Fn20080(m, l0, 23796032)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if p != 0 {
		e = d
		f = p
		goto b
	}
	g = 7
	H = Fn19861(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		e = d
		f = g
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[166]))
	if J != 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, _consts[172]))
	r = m.T0[Y].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if r == 0 {
		e = d
		f = g
		goto b
	}
	c = r
e:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	e = c
	f = s
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = e
	t = f
	goto h
f:
	z = Fn27955(m, i)
	a = m.M
	l = z & 1073741823
	goto g
a:
	return 0
i:
	K = *(*int32)(unsafe.Add(a, _consts[173]))
	q = m.T0[K].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[174]))
	if uint32(N) <= 19 {
		goto j
	}
k:
	u = *(*int64)(unsafe.Add(a, _consts[175]))
	if u <= 0 {
		goto c
	}
	v = base.I64_extend_i32_s(q)
	w = int64(*(*uint32)(unsafe.Add(a, _consts[169])))
	if u-v <= w {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[176])) = 0
c:
	O = *(*int32)(unsafe.Add(a, _consts[172]))
	h = m.T0[O].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if h == 0 {
		e = d
		f = g
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[168]))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[169]))
	j = R + T
	*(*int32)(unsafe.Add(a, _consts[169])) = j
	U = *(*int32)(unsafe.Add(a, _consts[177]))
	if uint32(U) < uint32(j) {
		goto m
	}
n:
	V = 25702052
	W = *(*int32)(unsafe.Add(a, _consts[170]))
	k = W + 1
	*(*int32)(unsafe.Add(a, _consts[170])) = k
	X = *(*int32)(unsafe.Add(a, _consts[178]))
	if uint32(k) <= uint32(X) {
		c = h
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[178])) = k
	c = h
	goto e
j:
	*(*int32)(unsafe.Add(a, _consts[174])) = 20
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[176])) = 1
	x = *(*int64)(unsafe.Add(a, _consts[179]))
	if x == 0 {
		goto c
	}
	if w < x-v {
		goto c
	}
	e = d
	f = g
	goto b
m:
	*(*int32)(unsafe.Add(a, _consts[177])) = j
	goto n
}
func Fn21411(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, O, b, P, w, Q, R, S, T, x, U, V, y, W, X, Y int32
	var Z, z, aa, ab, g, ac, ad, ae, af, A, B, C, e, ag, ah, d int32
	var ai, aj, ak, D, al, am, an, ao, ap, aq, h, E, F, i, ar, j int32
	var as, at, au, av, aw, ax, k, l, G, H, ay, az, p, I, q, aA int32
	var J, K, r, c int32
	var aB, aC, aD, s, n, L, aE, aF, aG, t, o, N, aH, aI, u, v int64
	var aJ, aK, aL, aM, aN, aO, aP int64
	f = 0
	O = m.G0
	b = O - 48
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	if P != 0 {
		goto c
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+432))
	if aB == 0 {
		goto h
	}
	w = l0 + 120
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	aD = *(*int64)(unsafe.Add(a, uint32(w)))
	s = aC - aD
	if 9223372036854774 < s {
		goto q
	}
	if s < -9223372036854774 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	R = *(*int32)(unsafe.Add(a, uint32(w)+8))
	S = base.I32_div_s(Q-R, int32(1000))
	n = base.I64_extend_i32_s(S) + s*1000
i:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+432))
	if n <= L {
		goto h
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if T&8 == 0 {
		c = f
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if x != 0 {
		goto s
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	Fn21450(m, l1, 8477963, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	c = f
a:
	m.G0 = b + 48
	return c
c:
	g = l0 + 136
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	aI = *(*int64)(unsafe.Add(a, uint32(g)))
	u = aH - aI
	if 9223372036854774 < u {
		goto u
	}
	if u < -9223372036854774 {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = base.I32_div_s(ac-ad, int32(1000))
	v = base.I64_extend_i32_s(ae) + u*1000
j:
	if v < 1000 {
		c = 1
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if af == 0 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if A != 0 {
		C = A
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if B != 0 {
		C = B
		goto k
	}
	d = l1
l:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	if ak != 0 {
		goto x
	}
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(i)
	Fn21644(m, d, l0, i)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if j == 0 {
		k = f
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+12))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+440)))
	if at&4 != 0 {
		k = f
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+44))
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, j, d, b+47)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	k = aw
m:
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if l == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+444))
	if G == 0 {
		goto d
	}
	H = G - 1
	*(*int32)(unsafe.Add(a, uint32(l)+444)) = H
	if H != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
d:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	if k == 0 {
		goto e
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	if ay&1 == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	if az != 0 {
		goto e
	}
	p = 0
	if l0 == p {
		r = p
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if I == 0 {
		r = p
		goto n
	}
	q = I
y:
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	J = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if J&7 == 0 {
		goto z
	}
o:
	r = int32(uint32(J&4) >> 2)
n:
	if r != 0 {
		goto f
	}
	c = i
	goto a
h:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+440))
	if aE == 0 {
		goto c
	}
	y = l0 + 104
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	aG = *(*int64)(unsafe.Add(a, uint32(y)))
	t = aF - aG
	if 9223372036854774 < t {
		goto A
	}
	if t < -9223372036854774 {
		goto B
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	X = *(*int32)(unsafe.Add(a, uint32(y)+8))
	Y = base.I32_div_s(W-X, int32(1000))
	o = base.I64_extend_i32_s(Y) + t*1000
p:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+440))
	if o <= N {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if Z&8 == 0 {
		c = f
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if z != 0 {
		goto C
	}
D:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn21450(m, l1, 8477882, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	c = f
	goto a
q:
	n = 9223372036854775807
	goto i
r:
	n = int64(-9223372036854775807 - 1)
	goto i
s:
	U = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if U <= 0 {
		c = f
		goto a
	}
	goto t
b:
	return 0
A:
	o = 9223372036854775807
	goto p
B:
	o = int64(-9223372036854775807 - 1)
	goto p
C:
	aa = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if aa <= 0 {
		c = f
		goto a
	}
	goto D
u:
	v = 9223372036854775807
	goto j
v:
	v = int64(-9223372036854775807 - 1)
	goto j
w:
	d = l1
	goto l
k:
	e = *(*int32)(unsafe.Add(a, uint32(C)+144))
	if l1 != e {
		goto E
	}
F:
	d = e
	goto l
E:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+432))
	*(*int64)(unsafe.Add(a, uint32(e)+432)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+440))
	*(*int64)(unsafe.Add(a, uint32(e)+440)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+968))
	*(*int64)(unsafe.Add(a, uint32(e)+968)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+920))
	*(*int64)(unsafe.Add(a, uint32(e)+920)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+944))
	*(*int64)(unsafe.Add(a, uint32(e)+944)) = aN
	ag = *(*int32)(unsafe.Add(a, uint32(e)+1029))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+1029))
	*(*int32)(unsafe.Add(a, uint32(e)+1029)) = ag&-1073741825 | ah&1073741824
	goto F
f:
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(g))) = aP
	c = 1
	goto a
x:
	D = 0
	Fn21644(m, d, l0, D)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, d, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if h == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+444))
	if E == 0 {
		goto g
	}
	F = E - 1
	*(*int32)(unsafe.Add(a, uint32(h)+444)) = F
	if F != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
g:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	if ap == 0 {
		goto f
	}
	c = D
	goto a
e:
	if k == 0 {
		c = i
		goto a
	}
	goto f
z:
	K = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if K != 0 {
		q = K
		goto y
	}
	goto o
	goto o
}
func Fn21762(m *base.Module, l0 int32) int32 {
	c := m.M
	var f, a, g, b, h, e, i, d int32
	f = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	a = int32(*(*uint8)(unsafe.Add(c, uint32(f)+uint32(_consts[180]))))
	g = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	b = int32(*(*uint8)(unsafe.Add(c, uint32(g)+uint32(_consts[180]))))
	h = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	e = int32(*(*uint8)(unsafe.Add(c, uint32(h)+uint32(_consts[180]))))
	i = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+3)))
	d = int32(*(*uint8)(unsafe.Add(c, uint32(i)+uint32(_consts[180]))))
	if d == 112 {
		goto d
	}
	switch e - 100 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	case 9:
		goto g
	case 12:
		goto h
	case 15:
		goto i
	}
a:
	return 0
d:
	switch e - 104 {
	case 0:
		goto j
	case 1:
		goto k
	default:
		goto a
	case 4:
		goto l
	case 10:
		goto m
	case 11:
	case 12:
		goto n
	}
	if b != 102 {
		goto b
	}
	if a != 116 {
		goto b
	}
	return 23805072
n:
	if b != 102 {
		goto a
	}
	if a != 116 {
		goto a
	}
	return 23805456
m:
	if b != 116 {
		goto a
	}
	if a != 115 {
		goto a
	}
	return 23805040
l:
	if b != 100 {
		goto a
	}
	if a != 97 {
		goto a
	}
	return 23804848
k:
	if b != 109 {
		goto a
	}
	if a != 97 {
		goto a
	}
	return 23804784
j:
	if b != 116 {
		goto a
	}
	if a != 116 {
		goto a
	}
	return 23804720
b:
	if b != 109 {
		goto a
	}
	if a != 116 {
		goto a
	}
	return 23805200
i:
	if b != 109 {
		goto a
	}
	if a != 98 {
		goto a
	}
	if d != 115 {
		goto a
	}
	return 23805168
e:
	if b != 105 {
		goto a
	}
	if a != 99 {
		goto a
	}
	if d != 116 {
		goto a
	}
	return 23804528
h:
	if b != 111 {
		goto a
	}
	if a != 112 {
		goto a
	}
	if d != 51 {
		goto a
	}
	return 23804976
g:
	if b != 113 {
		goto a
	}
	if a != 116 {
		goto a
	}
	if d != 116 {
		goto a
	}
	return 23804912
f:
	if b != 116 {
		goto c
	}
	if a != 112 {
		goto c
	}
	if d == 115 {
		return 23804624
	}
c:
	if b != 105 {
		goto a
	}
	if a != 108 {
		goto a
	}
	if d != 101 {
		goto a
	}
	return 23804560
}
func Fn22155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, t, aE, c, e, Y, H, I, Z, u, aa, v, aF, d, ab, ac int32
	var ad, J, K, ae, w, af, k, aG, f, ag, ah, L, N, ai, x, aj int32
	var o, aH, b, ak, O, p, al, y, am, z, A, an, h, aI, aJ, ao int32
	var B, P, C, Q, ap, aq, D, aK, q, l, ar, as, at, R, S, au int32
	var E, av, n, aL, g, aw, ax, T, U, ay, F, az, r, aM, V, i int32
	var aA, aB, W, X, aC, G, aD, s, aN, aO int32
	j = l2
	t = 0
	aE = m.G0
	c = aE - 240
	m.G0 = c
	e = c + 32
	if e == t {
		d = t
		goto r
	}
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	if Y == 0 {
		v = t
		goto k
	}
	H = 9271343
	I = t
	Z = Y
s:
	*(*uint8)(unsafe.Add(a, uint32(e+I))) = uint8(Z)
	u = I + 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aa == 0 {
		v = u
		goto k
	}
	if uint32(u) < 195 {
		H = H + 1
		I = u
		Z = aa
		goto s
	}
	v = u
k:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(e+v))) = uint8(aF)
	d = v
r:
	ab = d + 79
	if e == 0 {
		f = d
		goto l
	}
	if uint32(ab) <= uint32(d) {
		f = d
		goto l
	}
	if l1 == 0 {
		k = d
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ac == 0 {
		k = d
		goto a
	}
	ad = ab - 1
	if uint32(ad) <= uint32(d) {
		k = d
		goto a
	}
	J = l1 + 1
	K = d
	ae = ac
t:
	*(*uint8)(unsafe.Add(a, uint32(e+K))) = uint8(ae)
	w = K + 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if af == 0 {
		k = w
		goto a
	}
	if uint32(w) < uint32(ad) {
		J = J + 1
		K = w
		ae = af
		goto t
	}
	k = w
a:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(e+k))) = uint8(aG)
	f = k
l:
	if e == 0 {
		b = f
		goto m
	}
	if 196 <= uint32(f) {
		b = f
		goto m
	}
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[182])))
	if ag == 0 {
		o = f
		goto e
	}
	ah = 195
	if uint32(ah) <= uint32(f) {
		o = f
		goto e
	}
	L = 9297502
	N = f
	ai = ag
u:
	*(*uint8)(unsafe.Add(a, uint32(e+N))) = uint8(ai)
	x = N + 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aj == 0 {
		o = x
		goto e
	}
	if uint32(x) < uint32(ah) {
		L = L + 1
		N = x
		ai = aj
		goto u
	}
	o = x
e:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(aH)
	b = o
m:
	ak = 32
	O = c + ak
	p = int32(uint32(j) >> 24)
	if p == ak {
		goto f
	}
	if 4294967285 < uint32(p-58) {
		goto f
	}
	if 4294967269 < uint32(p-91) {
		goto f
	}
	if uint32(p-123) < 4294967270 {
		goto b
	}
f:
	al = int32(uint32(j) >> 16)
	y = al & 255
	if y == 32 {
		goto g
	}
	if 4294967285 < uint32(y-58) {
		goto g
	}
	if 4294967269 < uint32(y-91) {
		goto g
	}
	if uint32(y-123) < 4294967270 {
		goto b
	}
g:
	am = int32(uint32(j) >> 8)
	z = am & 255
	if z == 32 {
		goto h
	}
	if 4294967285 < uint32(z-58) {
		goto h
	}
	if 4294967269 < uint32(z-91) {
		goto h
	}
	if uint32(z-123) < 4294967270 {
		goto b
	}
h:
	A = j & 255
	if A == 32 {
		goto i
	}
	if 4294967285 < uint32(A-58) {
		goto i
	}
	if 4294967269 < uint32(A-91) {
		goto i
	}
	if uint32(A-123) < 4294967270 {
		goto b
	}
i:
	an = 32
	h = c + an + b
	aI = 14887
	*(*uint16)(unsafe.Add(a, uint32(h)+5)) = uint16(aI)
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(p)
	aJ = 39
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(h+7))) = uint8(an)
	i = b + 8
v:
	if O == 0 {
		goto n
	}
	if 196 <= uint32(i) {
		goto n
	}
	if l3 == 0 {
		s = i
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if aA == 0 {
		s = i
		goto c
	}
	aB = 195
	if uint32(aB) <= uint32(i) {
		s = i
		goto c
	}
	W = l3 + 1
	X = i
	aC = aA
w:
	*(*uint8)(unsafe.Add(a, uint32(O+X))) = uint8(aC)
	G = X + 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aD == 0 {
		s = G
		goto c
	}
	if uint32(G) < uint32(aB) {
		W = W + 1
		X = G
		aC = aD
		goto w
	}
	s = G
c:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(O+s))) = uint8(aN)
n:
	Fn22175(m, l0, c+32)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto x
	}
	m.G0 = c + 240
	return
b:
	ao = 0
	B = c + 23
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ao)
	if uint32(B) <= uint32(c) {
		q = B
		goto o
	}
	P = B
	C = j
	Q = ao
y:
	ap = 0
	if base.B2i32(C == ap)&base.B2i32(ap < Q) != 0 {
		q = P
		goto o
	}
	aq = 1
	D = P - aq
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(C&15)+uint32(_consts[183]))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aK)
	if uint32(c) < uint32(D) {
		P = D
		C = int32(uint32(C) >> 4)
		Q = Q + aq
		goto y
	}
	q = D
o:
	l = c + 32
	ar = 196
	if l == 0 {
		g = b
		goto p
	}
	if uint32(ar) <= uint32(b) {
		g = b
		goto p
	}
	if q == 0 {
		n = b
		goto d
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if as == 0 {
		n = b
		goto d
	}
	at = 195
	if uint32(at) <= uint32(b) {
		n = b
		goto d
	}
	R = q + 1
	S = b
	au = as
z:
	*(*uint8)(unsafe.Add(a, uint32(l+S))) = uint8(au)
	E = S + 1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if av == 0 {
		n = E
		goto d
	}
	if uint32(E) < uint32(at) {
		R = R + 1
		S = E
		au = av
		goto z
	}
	n = E
d:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(l+n))) = uint8(aL)
	g = n
p:
	if l == 0 {
		V = g
		goto q
	}
	if uint32(ar) <= uint32(g) {
		V = g
		goto q
	}
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[184])))
	if aw == 0 {
		r = g
		goto j
	}
	ax = 195
	if uint32(ax) <= uint32(g) {
		r = g
		goto j
	}
	T = 9296538
	U = g
	ay = aw
A:
	*(*uint8)(unsafe.Add(a, uint32(l+U))) = uint8(ay)
	F = U + 1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if az == 0 {
		r = F
		goto j
	}
	if uint32(F) < uint32(ax) {
		T = T + 1
		U = F
		ay = az
		goto A
	}
	r = F
j:
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l+r))) = uint8(aM)
	V = r
q:
	i = V
	goto v
x:
	return
}
func Fn22715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var w, x, y, g, z, b, A, B, C, h, D, E, i, F, G, j int32
	var H, I, J, K, L, N, k, l, n, o, O, d, p, P, Q, R int32
	var S, q, T, U, r, V, c, e, W, s, t, f, u, X, Y, v int32
	var Z, aa, ab int32
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y != 0 {
		goto i
	}
	g = 56
j:
	z = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	b = l2 + l3
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(A) < uint32(b) {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(B) < uint32(l3) {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C != 0 {
		goto k
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 22
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
k:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(i) <= uint32(l2) {
		goto l
	}
m:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if G == 0 {
		goto n
	}
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if J != 0 {
		goto p
	}
q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(l2) <= uint32(L) {
		goto r
	}
	o = l2
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = o
	Fn22723(m, l0, l1, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
t:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if uint32(b) <= uint32(d) {
		goto b
	}
	if uint32(d) < uint32(l2) {
		goto u
	}
	if l4 != 0 {
		r = d
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if R != 0 {
		c = d
		goto c
	}
v:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = 22
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	m.T0[T].(func(*base.Module, int32))(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ab = m.G0
	m.G0 = ab + 32
	return Z + (l2-aa)<<2
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	g = 212
	goto j
a:
	return 0
l:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(b) <= uint32(F+i) {
		goto t
	}
	goto m
n:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 69
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	m.T0[H].(func(*base.Module, int32))(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto o
p:
	Fn22723(m, l0, l1, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 0
	goto q
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = b - N
	l = 0
	if l < k {
		goto w
	}
	n = l
x:
	o = n
	goto s
w:
	n = k
	goto x
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 1
	goto f
b:
	if l4 == 0 {
		goto f
	}
	goto g
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(b-e) <= uint32(c-e) {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = W << (uint(base.B2i32(8 < z)) % 32)
	t = 2
	f = c<<(uint(t)%32) - e<<(uint(t)%32)
	u = b - c
y:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+f)))
	if s != 0 {
		goto z
	}
A:
	v = u - 1
	if v != 0 {
		f = f + 4
		u = v
		goto y
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b
	V = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if V == 0 {
		goto g
	}
	c = r
	goto c
B:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if S != 0 {
		c = l2
		goto c
	}
	goto v
u:
	if l4 == 0 {
		goto B
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 22
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	m.T0[P].(func(*base.Module, int32))(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = l2
	goto e
z:
	base.MemoryFill(m, Y, int32(0), s)
	goto A
}
func Fn22769(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, x, y, d, z, e, k, l, A, B, n, C, D, E, o, F int32
	var G, f, p, q, H, I, r, J, K, L, s, N, O, P, h, g int32
	var t, u, Q, R, S, T, b, i, U, V, W, X, v, w, Y, Z int32
	var c int64
	j = 0
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < j {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	Fn22762(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = k + l
	A = 255
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = B - l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	if n != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 24
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	m.T0[F].(func(*base.Module, int32))(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = p + q
	H = l1 - 48
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r = I - q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	if r != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = 24
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	m.T0[N].(func(*base.Module, int32))(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if 0 < P {
		goto g
	}
h:
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = -4294967285
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 281474976710656
	Z = m.G0
	m.G0 = Z + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	h = l0 + 248
	g = d + 44
	t = j
i:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if Q != 0 {
		goto j
	}
d:
	T = *(*int32)(unsafe.Add(a, uint32(u)+20))
	b = *(*int32)(unsafe.Add(a, uint32(d+84+T<<2)))
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	i = 0
	*(*int32)(unsafe.Add(a, uint32(g+16))) = i
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	U = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if U == i {
		goto k
	}
e:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if V == 0 {
		goto l
	}
k:
	W = *(*int32)(unsafe.Add(a, uint32(u)+24))
	X = *(*int32)(unsafe.Add(a, uint32(d+148+W<<2)))
	base.MemoryFill(m, X, int32(0), int32(256))
l:
	v = 4
	w = t + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if w < Y {
		h = h + v
		g = g + v
		t = w
		goto i
	}
	goto h
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if R != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if S != 0 {
		goto e
	}
	goto d
	goto d
}
func Fn22913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, G, d, H, e, I, s, J, K, t, L, N, k, O, u, P int32
	var Q, R, v, l, n, S, b, T, U, V, W, X, Y, w, Z, h int32
	var aa, x, ab, f, ac, ad, ae, af, ag, ah, ai, o, aj, ak, y, al int32
	var z, am, A, c int32
	var p, B, C, D, an, E int64
	var q, F, i, r, g float64
	j = 0
	G = m.G0
	d = G - 80
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j < H {
		c = j
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = Fn22893(m, I, l1, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < K {
		c = j
		goto a
	}
	if s != 0 {
		c = s
		goto a
	}
	p = base.I64_extend_i32_s(l1) - 1
	B = p * 365
	if 0 < l1 {
		goto e
	}
	k = 0 - l1
	O = base.I32_div_u_s(k, int32(400))
	u = -1
	P = base.I32_div_u_s(k, int32(100))
	C = base.I64_extend_i32_s(1721422-int32(uint32(k)>>2)) + base.I64_extend_i32_s(O^u) + B
	D = base.I64_extend_i32_s(P ^ u)
f:
	if l1&3 != 0 {
		l = 0
		goto d
	}
	Q = base.I32_rem_s(l1, int32(100))
	if Q != 0 {
		l = 12
		goto d
	}
	R = base.I32_rem_s(l1, int32(400))
	if R != 0 {
		goto g
	}
	v = 12
h:
	l = v
d:
	an = int64(*(*int16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[185]))))
	n = 0
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n < S {
		c = n
		goto a
	}
	q = base.F64_mul(base.F64_convert_i64_s(an+(base.I64_extend_i32_s(int32(1))+C-D)-2440586), float64(8.64e+07))
	b = d + 8
	if e != 0 {
		goto i
	}
	F = base.F64_add(q, float64(-2.88e+07))
j:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	*(*float64)(unsafe.Add(a, uint32(b))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(w)
	i = math.Float64frombits(uint64(0x7ff8000000000000))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = i
	Z = m.G0
	h = Z - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 23886944
	r = Fn22890(m, b, h+12, float64(4.71238898038469), float64(365.242191), 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	x = 16
	m.G0 = h + x
	ab = m.G0
	f = ab - x
	m.G0 = f
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ac {
		g = float64(0)
		goto c
	}
	if e != 0 {
		goto k
	}
	g = base.F64_floor(base.F64_div(base.F64_add(r, float64(2.88e+07)), float64(8.64e+07)))
c:
	m.G0 = f + 16
	o = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o < aj {
		c = o
		goto a
	}
	if base.F64_lt(g, float64(-2.147483648e+09))|base.F64_gt(g, float64(2.147483647e+09)) != 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = base.I32_trunc_sat_f64_s(g)
	Fn22894(m, ak, l1, y, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	z = 0
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	if am <= z {
		goto m
	}
	A = z
n:
	c = A
a:
	m.G0 = d + 80
	return c
b:
	return 0
e:
	t = base.I32_wrap_i64(p)
	L = base.I32_div_u_s(t, int32(400))
	N = base.I32_div_u_s(t, int32(100))
	C = base.I64_extend_i32_u(L) + (B + int64(uint64(p)>>2)&1073741823) + 1721423
	D = base.I64_extend_i32_u(N)
	goto f
g:
	v = 0
	goto h
i:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+24))
	m.T0[U].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, e, q, 0, d+8, d+76, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < W {
		c = n
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+76))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = base.F64_sub(q, base.F64_convert_i32_s(X+Y))
	goto j
k:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	m.T0[ae].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, e, r, 0, f+12, f+8, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ag {
		g = float64(0)
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = base.F64_floor(base.F64_div(base.F64_add(r, base.F64_convert_i32_s(ah+ai)), float64(8.64e+07)))
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	c = o
	goto a
m:
	A = y
	goto n
}
func Fn23135(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, b, l, c, d, e, v, O, P, f, Q, g, w, R, x, S int32
	var T, y, z, U, V, W, A, n, X, B, h, Y, C, o, Z, D int32
	var i, p, E, aa, q, F, G, H, r, I, j, ab, J, K, k, s int32
	var t, ac, ad, u, ae, af, L int32
	_, _, _, _ = S, U, ac, ae
	N = m.G0
	b = N - 3488
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 23894040
	l = -3200
d:
	c = b + 276 + l
	d = 2
	*(*uint16)(unsafe.Add(a, uint32(c+3464))) = uint16(d)
	e = 24307284
	*(*int32)(unsafe.Add(a, uint32(c+3460))) = e
	*(*uint16)(unsafe.Add(a, uint32(c+3400))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c+3396))) = e
	*(*uint16)(unsafe.Add(a, uint32(c+3336))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c+3332))) = e
	*(*uint16)(unsafe.Add(a, uint32(c+3272))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c+3268))) = e
	*(*uint16)(unsafe.Add(a, uint32(c+3208))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c+3204))) = e
	v = l + 320
	if v != 0 {
		l = v
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 23894060
	base.MemoryFill(m, b+68, int32(0), int32(65))
	Fn23133(m, b+136, l1, b+276, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = m.G0
	f = P - 16
	m.G0 = f
	Q = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	g = 0
e:
	w = int32(*(*int8)(unsafe.Add(a, uint32(g+(b+84)))))
	if 0 < w {
		goto f
	}
g:
	z = g + 1
	if z != 16 {
		g = z
		goto e
	}
	U = Fn26653(m, l0, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if W == 0 {
		goto b
	}
	A = 97
	n = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if B < n {
		goto h
	}
	h = B >> 5
i:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if C&2 != 0 {
		goto j
	}
	o = Y
k:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = base.I32_extend16_s(C)
	if D < 0 {
		goto l
	}
	i = D >> 5
m:
	if n < i {
		goto n
	}
	p = i
o:
	E = 0
	aa = m.G0
	q = aa - 16
	m.G0 = q
	*(*uint16)(unsafe.Add(a, uint32(q)+14)) = uint16(A)
	F = i - p
	if h < F {
		goto p
	}
	G = F
q:
	H = 0
	if H <= h {
		goto r
	}
	r = H
s:
	if r <= 0 {
		k = E
		goto c
	}
	I = r << 1
	j = o + p<<1
t:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if A == ab {
		goto u
	}
	J = 2
	K = I - J
	if K != 0 {
		I = K
		j = j + J
		goto t
	}
	k = E
c:
	m.G0 = q + 16
	if k != 0 {
		goto v
	}
	s = -1
w:
	if s < 0 {
		goto b
	}
	t = 0
	ac = Fn26644(m, l0, s, 1, t, t, t)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 23894040
	u = 3140
x:
	ae = Fn26647(m, b+276+u)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	L = u + -64
	if L != -60 {
		u = L
		goto x
	}
	m.G0 = b + 3488
	return
a:
	return
f:
	R = int32(*(*int8)(unsafe.Add(a, uint32(g+(b+68)))))
	x = w
y:
	*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(R)
	S = Fn26628(m, l0, f+14, 0, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = x - 1
	if y != 0 {
		x = y
		goto y
	}
	goto g
h:
	h = X
	goto i
j:
	o = l0 + 6
	goto k
l:
	i = Z
	goto m
n:
	p = n
	goto o
p:
	G = h
	goto q
r:
	r = G
	goto s
u:
	k = j
	goto c
v:
	s = (k - o) >> 1
	goto w
}
func Fn23180(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, J, K, r, s, L, d, e, t, N, u, v, O, w, l, P int32
	var n, x, Q, y, R, S, z, T, A, U, i, B, V, W, o, X int32
	var C, Y, f, D, g, E, Z, F, aa, ab, ac, ad, ae, G, af, ag int32
	var j, k, ah, p, H, ai, aj, ak, al, h, I, b, c, am int32
	var an, ao, ap, aq float64
	var ar, as int64
	q = 0
	J = m.G0
	m.G0 = J - 32
	K = m.G0
	if K < q {
		goto e
	}
	r = 1
	if l0 == l1 {
		b = r
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if s != L {
		goto f
	}
	switch s {
	case 0:
		goto g
	case 1:
		goto h
	case 2, 5:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 6:
		goto l
	default:
		b = r
	}
a:
	c = b & 1
b:
	am = m.G0
	m.G0 = am + 32
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = 0
	goto b
l:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto m
	}
	D = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == D {
		b = D
		goto a
	}
	E = 0
	if f == g {
		I = 1
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	F = 4
	aa = *(*int32)(unsafe.Add(a, uint32(Z-F)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac-F)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if ab != ae {
		h = E
		goto c
	}
	G = 8
	af = Fn23180(m, f+G, g+G)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	if af == 0 {
		h = E
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+104))
	k = 0
	ah = base.B2i32(j == k)
	p = *(*int32)(unsafe.Add(a, uint32(g)+104))
	H = base.B2i32(ah^base.B2i32(p == k) == k)
	if j == k {
		h = H
		goto c
	}
	if p == 0 {
		h = H
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	ak = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, j, p)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	h = ak
c:
	I = h
n:
	b = I
	goto a
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if A != U {
		b = 0
		goto a
	}
	if A <= 0 {
		b = 1
		goto a
	}
	i = 0
	B = q
o:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = Fn23180(m, V+i, W+i)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	if o == 0 {
		b = o
		goto a
	}
	C = B + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if C < Y {
		i = i + 96
		B = C
		goto o
	}
	b = o
	goto a
j:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if t&1 != 0 {
		goto p
	}
	u = 0
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if v&1 != 0 {
		b = u
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = base.I32_extend16_s(t)
	if w < 0 {
		goto q
	}
	l = w >> 5
r:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = base.I32_extend16_s(v)
	if n < 0 {
		goto s
	}
	x = n >> 5
t:
	if l != x {
		b = u
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if n&2 != 0 {
		goto u
	}
	y = Q
v:
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if S&2 != 0 {
		goto w
	}
	z = R
x:
	T = Fn27942(m, z, y, l<<1)
	a = m.M
	c = base.B2i32(base.B2i32(T == 0) != 0)
	goto b
i:
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c = base.B2i32(ar == as)
	goto b
h:
	ap = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aq = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	c = base.F64_eq(ap, aq)
	goto b
g:
	an = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	c = base.F64_eq(an, ao)
	goto b
p:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	c = N & 1
	goto b
q:
	l = O
	goto r
s:
	x = P
	goto t
u:
	y = d + 6
	goto v
w:
	z = e + 6
	goto x
d:
	return 0
m:
	c = 0
	goto b
}
func Fn23334(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, B, C, D, E, F, c, n, o, i, G, H, p, I, j int32
	var J, K, d, L, N, O, e, q, k, g, P, Q, R, S, T, U int32
	var V, W, f, r int32
	var s, X, h, Y, Z, t, u, aa, l, v float64
	var w, ab, x, y, ac, z int64
	A = m.G0
	b = A + -64
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < B {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, _consts[186]))
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+236))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	c = l1 - E
	n = base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_convert_i32_s(c), s)))
	X = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*float64)(unsafe.Add(a, uint32(b))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(o)
	h = math.Float64frombits(uint64(0x7ff8000000000000))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = h
	Fn22891(m, b)
	a = m.M
	Y = *(*float64)(unsafe.Add(a, uint32(b)+32))
	Z = *(*float64)(unsafe.Add(a, uint32(b)+16))
	t = base.F64_sub(Y, Z)
	u = float64(180)
	aa = *(*float64)(unsafe.Add(a, _consts[187]))
	l = base.F64_div(base.F64_mul(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(t, float64(6.283185307179586))), float64(-6.283185307179586)), t), u), aa)
	if base.F64_gt(l, u) != 0 {
		goto c
	}
	v = l
d:
	i = base.B2i32(24 < c-base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_mul(s, base.F64_convert_i32_s(n)))))&base.F64_gt(v, float64(0)) + n
	G = Fn23327(m, i, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if c < G {
		goto e
	}
	d = i
f:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < L {
		goto a
	}
	if 0 <= d {
		goto g
	}
	O = base.I32_div_u_s(d^-1, int32(12))
	e = 0 - O
h:
	q = 12
	k = base.I32_rem_s(d, q)
	if k < 0 {
		goto i
	}
	g = k
j:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+232))
	ab = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int64)(m, l0, e, g, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < S {
		goto a
	}
	x = base.I64_extend_i32_s(c)
	y = x - ab
	if uint64(y-2147483647) <= 18446744069414584319 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+232))
	ac = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int64)(m, l0, e, 0, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < W {
		goto a
	}
	z = x - ac
	if uint64(z-2147483647) <= 18446744069414584319 {
		goto l
	}
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+100)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*uint8)(unsafe.Add(a, uint32(l0)+119)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = e
	r = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+101)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = g
	*(*uint16)(unsafe.Add(a, uint32(l0)+105)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = base.I32_wrap_i64(y) + f
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = base.I32_wrap_i64(z) + f
a:
	m.G0 = b - -64
	return
b:
	return
c:
	v = base.F64_add(l, float64(-360))
	goto d
e:
	p = i
m:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < I {
		goto a
	}
	j = p - 1
	J = Fn23327(m, j, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if c < J {
		p = j
		goto m
	}
	d = j
	goto f
g:
	N = base.I32_div_u_s(d, int32(12))
	e = N + 1
	goto h
i:
	g = k + q
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
}
func Fn23618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, b, I, j, c, J, K, L, N, d, k, O, P, Q, R, l int32
	var S, T, n, o, p, e, q, U, V, W, X, r, Y, Z, s, t int32
	var f, u, v, aa, w, ab, ac, g, x, ad, ae, af, ag, ah, y, z int32
	var h, A, B, ai, C, aj, ak, i, D, al, am, an int32
	var E, F, G int64
	_ = Q
	H = m.G0
	b = H - 128
	m.G0 = b
	Fn23611(m, b - -64, l1, l3)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	c = Fn23601(m, l2, b, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if K == 2 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L == 2 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < N {
		goto f
	}
g:
	F = *(*int64)(unsafe.Add(a, uint32(c)+56))
	G = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if G == 0 {
		goto c
	}
	if F == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	T = 17
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(T)
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23903124
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn24872(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < s {
		goto h
	}
i:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ad != 0 {
		goto j
	}
k:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn24872(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if 0 < y {
		goto l
	}
m:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if al != 0 {
		goto n
	}
e:
	m.G0 = b + 128
	return
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	X = 17
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(X)
	r = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23903124
	goto d
f:
	d = 0
	k = 0
o:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(O+d)))
	Q = Fn23600(m, b - -64, P, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	l = k + 1
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l < S {
		d = d + 4
		k = l
		goto o
	}
	goto g
c:
	o = base.I32_wrap_i64(G)
	p = base.I32_wrap_i64(F)
	if p < o {
		goto p
	}
	e = p
q:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_s(e)
	q = 0
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if base.B2i32(e == q)&base.B2i32(U <= 1) == q {
		goto r
	}
s:
	Fn23595(m, b - -64, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn23431(m, l0, b - -64)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto d
p:
	e = o
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	goto s
h:
	t = 0
	f = t
	u = t
	v = s
t:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = *(*int32)(unsafe.Add(a, uint32(aa+f)))
	if w != 0 {
		goto u
	}
	g = v
v:
	x = u + 1
	if x < g {
		f = f + 4
		u = x
		v = g
		goto t
	}
	goto i
u:
	Fn24872(m, w)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = ac
	goto v
j:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25407(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto k
l:
	z = 0
	h = z
	A = z
	B = y
w:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	C = *(*int32)(unsafe.Add(a, uint32(ai+h)))
	if C != 0 {
		goto x
	}
	i = B
y:
	D = A + 1
	if D < i {
		h = h + 4
		A = D
		B = i
		goto w
	}
	goto m
x:
	Fn24872(m, C)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	i = ak
	goto y
n:
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn25407(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn24186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, y, z, A, B, l, g, e, n, o, p, b, i, c, C int32
	var D, E, F, q, G, H, I, r, J, K, f, h, s, L, N, O int32
	var P, t, d, u, v, Q, R, S, T, w, U, x int32
	_ = R
	if l3 != 192 {
		goto g
	}
	x = 1
h:
	return x
g:
	j = 192
	if l3&j == j {
		goto i
	}
	e = l3
j:
	n = e & 15
	if l1 < l2 {
		goto k
	}
	o = l1
l:
	p = 192
	b = l1
m:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(b) <= 55295 {
		goto n
	}
	if uint32(b) <= 65535 {
		goto o
	}
	if 1114111 < uint32(b) {
		f = 128
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if H <= b {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(r+int32(uint32(b)>>10)&4194302)+uint32(_consts[188]))))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(r+int32(uint32(b)>>4)&126+J<<1))))
	f = b&31 + K<<2
a:
	h = *(*int32)(unsafe.Add(a, uint32(C+f<<2)))
	s = 192
	if h&s != s {
		goto q
	}
	switch h&15 - 10 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	case 3:
		t = -1
		goto t
	}
q:
	t = h
t:
	d = t
c:
	if base.B2i32(e&p != p) == 0 {
		goto u
	}
v:
	u = 192
	if d&u == u {
		goto w
	}
x:
	if d == e {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = Fn26533(m, Q, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
d:
	w = b + 1
	if o+1 != w {
		b = w
		goto m
	}
y:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	x = base.B2i32(U <= 0)
	goto h
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch l3&15 - 10 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	case 3:
		l = -1
		goto B
	}
	l = l3
B:
	g = l
f:
	if g == 192 {
		goto y
	}
	e = g
	goto j
A:
	A = *(*int32)(unsafe.Add(a, uint32(k)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	g = B
	goto f
z:
	y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y+int32(uint32(l3)>>11)&2097148)))
	g = z
	goto f
k:
	o = l2
	goto l
n:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D+int32(uint32(b)>>4)&268435454))))
	f = b&31 + E<<2
	goto a
o:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(b) < 56320 {
		goto C
	}
	q = 0
D:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F+q+int32(uint32(b)>>4)&268435454))))
	f = b&31 + G<<2
	goto a
C:
	q = 640
	goto D
p:
	I = *(*int32)(unsafe.Add(a, uint32(c)+36))
	f = I
	goto a
s:
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	d = P
	goto c
r:
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L+int32(uint32(h)>>11)&2097148)))
	d = N
	goto c
b:
	Fn24187(m, l0, b, e, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	goto d
u:
	if 4 < uint32(n) {
		goto b
	}
	if int32(1)<<(uint(n)%32)&22 == 0 {
		goto b
	}
	goto v
w:
	v = d & 15
	if 4 < uint32(v) {
		goto b
	}
	if int32(1)<<(uint(v)%32)&22 == 0 {
		goto b
	}
	goto x
e:
	return 0
}
func Fn24401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ac, e, ad, b, ae, af, F, ag, r, G, ah, ai, aj, H, ak, al int32
	var I, am, an, ao, J, n, ap, K, aq, L, s, ar, as, at, au, t int32
	var u, av, aw, ax, ay, v, N, O, c, d, az, i, aA, P, aB, aC int32
	var aD, aE, aF, aG, j, aH, Q, aI, aJ, aK, R, aL, aM, aN, S, aO int32
	var aP, k, aQ, aR, g, aS, aT, aU, aV, aW, aX, T, w, aY, aZ, f int32
	var x, h, a0, a1, a2, a3, U, a4, a5, a6, V, a7, a8, l, o, W int32
	var a9, ba, bb, bc, X, p, bd, be, bf, bg, y, z, bh, bi, bj, A int32
	var bk, bl, bm, bn, q, bo, Y, bp, Z, B, bq, br, bs, bt, C, D int32
	var bu, bv, bw, bx, E, aa, by, bz, bA, bB int32
	var ab int64
	_ = bz
	ac = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ac {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ad = m.G0
	b = ad - 48
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ae {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if af != 1 {
		r = 0
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if F == 0 {
		r = 1
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(F)+4))
	r = base.B2i32(ag == 0)
i:
	if r != 0 {
		goto h
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 24326648
	if l1 == G {
		goto p
	}
	ah = Fn26547(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah - 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aj = Fn26527(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aj
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -4294967296
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ak < H {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = 0
	am = Fn26549(m, al, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ao = Fn26548(m, an, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ao
j:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	n = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if n <= ap {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if K < aq {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if av <= u {
		N = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+44))
	ay = Fn27009(m, ax, u)
	a = m.M
	v = ay
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	N = 1
s:
	if N == 0 {
		goto l
	}
	O = e + 60
t:
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c < 0 {
		goto l
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+16))
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if az != 0 {
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Q != 0 {
		goto v
	}
	if 1114112 <= uint32(c) {
		goto w
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+52))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[189])))
	if aS <= c {
		goto x
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[190])))
	if c&2096128 == 55296 {
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(c)>>9)&8388604)))
	T = aX + int32(uint32(c)>>5)&63
z:
	w = 2
	aY = *(*int32)(unsafe.Add(a, uint32(g+T<<(uint(w)%32)+2176)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aW+aY<<(uint(w)%32)+c&31<<(uint(w)%32))))
	f = aZ
b:
	if f == 192 {
		goto A
	}
	if f&207 != 199 {
		goto f
	}
	y = int32(uint32(f) >> 13)
	z = 0
	if y < z {
		A = z
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if bh <= y {
		A = z
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(O)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+y<<2)))
	A = bj
m:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(A)+68))
	Fn26977(m, bk, c, bl, l3)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn26573(m, e+84, c)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if q <= bo {
		goto B
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Y < bp {
		goto C
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bu <= D {
		aa = 0
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 1
	bv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+44))
	bx = Fn27009(m, bw, D)
	a = m.M
	E = bx
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	aa = 1
D:
	if aa != 0 {
		goto t
	}
l:
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+608)) = uint8(by)
	bz = Fn26850(m, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
h:
	m.G0 = b + 48
	bB = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bB <= 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8926138
g:
	return
p:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ab = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ab
	goto j
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 1
	v = 0
	goto k
r:
	L = 1
	s = K + L
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	ar = *(*int32)(unsafe.Add(a, uint32(b)+16))
	as = Fn26549(m, ar, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	au = Fn26548(m, at, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = au
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + L
	v = 0
	goto k
u:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(c) <= 55295 {
		goto E
	}
	if uint32(c) <= 65535 {
		goto F
	}
	if 1114112 <= uint32(c) {
		goto G
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aD <= c {
		goto H
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(i+int32(uint32(c)>>10)&4194302)+uint32(_consts[188]))))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(i+int32(uint32(c)>>4)&126+aF<<1))))
	j = c&31 + aG<<2
c:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(i+j<<1))))
	f = aH
	goto b
E:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(i+int32(uint32(c)>>4)&268435454))))
	j = c&31 + aA<<2
	goto c
F:
	if uint32(c) < 56320 {
		goto I
	}
	P = 0
J:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(i+P+int32(uint32(c)>>4)&268435454))))
	j = c&31 + aB<<2
	goto c
I:
	P = 640
	goto J
G:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = aC + 128
	goto c
H:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+36))
	j = aE
	goto c
v:
	if uint32(c) <= 55295 {
		goto K
	}
	if uint32(c) <= 65535 {
		goto L
	}
	if 1114111 < uint32(c) {
		k = 128
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aM <= c {
		goto M
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(S+int32(uint32(c)>>10)&4194302)+uint32(_consts[188]))))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(S+int32(uint32(c)>>4)&126+aO<<1))))
	k = c&31 + aP<<2
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(Q+k<<2)))
	f = aQ
	goto b
K:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI+int32(uint32(c)>>4)&268435454))))
	k = c&31 + aJ<<2
	goto d
L:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(c) < 56320 {
		goto N
	}
	R = 0
O:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK+R+int32(uint32(c)>>4)&268435454))))
	k = c&31 + aL<<2
	goto d
N:
	R = 640
	goto O
M:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+36))
	k = aN
	goto d
w:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+28))
	f = aR
	goto b
x:
	aT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[190])))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[191])))
	aV = *(*int32)(unsafe.Add(a, uint32(aT+aU<<2-16)))
	f = aV
	goto b
y:
	T = int32(uint32(c)>>5) + 320
	goto z
A:
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = *(*int32)(unsafe.Add(a, uint32(x)))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(c) <= 55295 {
		goto P
	}
	if uint32(c) <= 65535 {
		goto Q
	}
	if 1114111 < uint32(c) {
		l = 128
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if a5 <= c {
		goto R
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(V+int32(uint32(c)>>10)&4194302)+uint32(_consts[188]))))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(V+int32(uint32(c)>>4)&126+a7<<1))))
	l = c&31 + a8<<2
e:
	o = *(*int32)(unsafe.Add(a, uint32(a0+l<<2)))
	W = 192
	if o&W != W {
		goto S
	}
	switch o&15 - 10 {
	case 0:
		goto T
	case 1:
		goto U
	default:
	case 3:
		X = -1
		goto V
	}
S:
	X = o
V:
	p = X
o:
	if p&206 != 200 {
		goto f
	}
	bd = Fn24369(m, e, c, p, 0, l3)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn26977(m, bf, c, bd, l3)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto f
P:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(a1+int32(uint32(c)>>4)&268435454))))
	l = c&31 + a2<<2
	goto e
Q:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(c) < 56320 {
		goto W
	}
	U = 0
X:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a3+U+int32(uint32(c)>>4)&268435454))))
	l = c&31 + a4<<2
	goto e
W:
	U = 640
	goto X
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	l = a6
	goto e
U:
	bb = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	p = bc
	goto o
T:
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+int32(uint32(o)>>11)&2097148)))
	p = ba
	goto o
a:
	return
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 1
	E = 0
	goto n
C:
	Z = 1
	B = Y + Z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	bq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	br = Fn26549(m, bq, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bt = Fn26548(m, bs, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bt
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + Z
	E = 0
	goto n
}
func Fn24565(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var v, b, w, x, y, z, A, B, g, C, D, E, F, G, k, c int32
	var H, I, l, h, J, K, L, N, O, P, n, Q, o, R, S, T int32
	var U, V, i, W, p, X, Y, Z, aa, q, d, ab, ac, r, j, ad int32
	var ae, af, ag, ah, ai int32
	var s, e, t, u, f float64
	v = m.G0
	b = v - 16
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < w {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+32))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = z
	B = m.G0
	g = B - 16
	m.G0 = g
	C = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < C {
		goto d
	}
	s = float64(8.64e+07)
	e = base.F64_floor(base.F64_div(l1, s))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(l1), base.F64_mul(e, s)))
	if base.F64_lt(e, float64(-2.147483648e+09))|base.F64_gt(e, float64(2.147483647e+09)) != 0 {
		goto h
	}
	Fn23281(m, base.I32_trunc_sat_f64_s(e), b+12, b+7, b+6, b+5, g+14, l6)
	a = m.M
d:
	m.G0 = g + 16
	D = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < D {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	G = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	k = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c&3 != 0 {
		h = 0
		goto e
	}
	H = base.I32_rem_s(c, int32(100))
	if H != 0 {
		h = 12
		goto e
	}
	I = base.I32_rem_s(c, int32(400))
	if I != 0 {
		goto i
	}
	l = 12
j:
	h = l
e:
	J = int32(*(*int8)(unsafe.Add(a, uint32(k+23896832+h))))
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	N = m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 1, c, k, G, F, E, J, l6)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l4)))
	n = N - P
	*(*int32)(unsafe.Add(a, uint32(l5))) = n
	Q = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < Q {
		goto a
	}
	if 0 < n {
		goto k
	}
	switch l3&3 - 1 {
	case 0:
		goto a
	default:
	case 2:
		goto c
	}
	if l3&12 != 4 {
		goto a
	}
c:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+52))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	t = base.F64_sub(l1, base.F64_convert_i32_s(T))
	V = m.G0
	i = V - 16
	m.G0 = i
	W = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < W {
		goto f
	}
	u = float64(8.64e+07)
	f = base.F64_floor(base.F64_div(t, u))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(t), base.F64_mul(f, u)))
	if base.F64_lt(f, float64(-2.147483648e+09))|base.F64_gt(f, float64(2.147483647e+09)) != 0 {
		goto l
	}
	Fn23281(m, base.I32_trunc_sat_f64_s(f), b+12, b+7, b+6, b+5, i+14, l6)
	a = m.M
f:
	m.G0 = i + 16
	p = 0
	X = *(*int32)(unsafe.Add(a, uint32(l6)))
	if p < X {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	q = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d&3 != 0 {
		j = p
		goto g
	}
	ab = base.I32_rem_s(d, int32(100))
	if ab != 0 {
		j = 12
		goto g
	}
	ac = base.I32_rem_s(d, int32(400))
	if ac != 0 {
		goto m
	}
	r = 12
n:
	j = r
g:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(q+23896832+j))))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	ag = m.T0[af].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 1, d, q, aa, Z&255, Y, ad, l6)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = ag - ai
a:
	m.G0 = b + 16
	return
b:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	goto d
i:
	l = 0
	goto j
k:
	switch l2&3 - 1 {
	case 0:
		goto c
	default:
	case 2:
		goto a
	}
	o = 12
	if l2&o != o {
		goto c
	}
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	goto f
m:
	r = 0
	goto n
}
func Fn24769(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, z, g, h, i, A, B, c, C, D, E, j, F, G int32
	var d, k, l, n, H, I, J, K, o, L, p, N, q, e, O, f int32
	var r, P, s, Q, R, t, S, u, T, U, V, W, X, Y, Z, v int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, w, aj, ak, al, am, an, ao int32
	var ap, aq, ar int32
	_, _, _, _, _, _, _, _ = y, J, V, Y, ac, af, ao, aq
	x = m.G0
	b = x - 144
	m.G0 = b
	y = Fn24772(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	g = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(g)
	h = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(g)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+24))
	c = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, i, l1, b+140)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+28))
	j = m.T0[E].(func(*base.Module, int32, int32) int32)(m, c, b+140)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if 0 < G {
		goto b
	}
	d = j
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if l != 0 {
		goto g
	}
	n = 9355702
h:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+32))
	J = m.T0[I].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, d, n, b+76)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if o&1 != 0 {
		goto i
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b)+80)))
	if p&1 != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = base.I32_extend16_s(o)
	if q < 0 {
		goto j
	}
	e = q >> 5
k:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = base.I32_extend16_s(p)
	if f < 0 {
		goto l
	}
	r = f >> 5
m:
	if e != r {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f&2 != 0 {
		goto n
	}
	s = P
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if R&2 != 0 {
		goto p
	}
	t = Q
q:
	S = Fn27942(m, t, s, e<<1)
	a = m.M
	if S == 0 {
		goto d
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+36))
	V = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, d, 1, b+12)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if 32 <= uint32(X) {
		goto r
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32, int32) int32)(m, v, d, 8, b+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if uint32(ae) < 32 {
		goto d
	}
	af = Fn24773(m, l0, l1, d, 0, b+12)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
d:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	w = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, b+140)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ak <= 0 {
		d = w
		goto f
	}
b:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	m.T0[am].(func(*base.Module, int32))(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn26647(m, b+12)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn26647(m, b+76)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		m.G0 = b + 144
		return
	}
a:
	return
g:
	n = l
	goto h
i:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b)+80)))
	if L&1 == 0 {
		goto c
	}
	goto d
j:
	e = N
	goto k
l:
	r = O
	goto m
n:
	s = b + 82
	goto o
p:
	t = l1 + 6
	goto q
r:
	Y = Fn24773(m, l0, l1, d, 1, b+12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn24861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, T, d, U, y, V, z, A, B, f, e, i, p, W, q, X int32
	var Y, Z, r, b, aa, ab, ac, ad, C, D, E, s, F, ae, t, af int32
	var G, u, ag, H, v, ah, I, ai, aj, w, J, K, ak, L, g, k int32
	var N, l, n, al, am, O, P, x, Q, j, an, R, o, ao, ap, S int32
	var aq, ar, as, at, au, av, c int32
	_ = as
	h = 0
	T = m.G0
	d = T + -64
	m.G0 = d
	U = *(*int32)(unsafe.Add(a, uint32(l3)))
	if h < U {
		c = h
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if y == 0 {
		goto i
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	if V != 0 {
		goto j
	}
	A = 1
k:
	B = l0 + 16
	f = h
	e = h
	i = h
l:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	if W != 0 {
		goto m
	}
	b = p
n:
	if b == 0 {
		g = f
		k = e
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aa&ab == 0 {
		g = f
		k = e
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ac != 0 {
		goto o
	}
	if e != 0 {
		goto p
	}
	D = b
q:
	if e != 0 {
		goto r
	}
	E = b
s:
	g = D
	k = E
c:
	N = i + 1
	if N != A {
		f = g
		e = k
		i = N
		goto l
	}
	if g != 0 {
		l = g
		goto d
	}
	c = 1
a:
	m.G0 = d - -64
	return c
i:
	c = 1
	goto a
j:
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z <= 0 {
		c = 1
		goto a
	}
	A = z
	goto k
d:
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if al == 0 {
		x = n
		goto e
	}
	switch n - 16 {
	case 0, 16:
		goto t
	default:
		x = n
	}
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Q == 0 {
		goto u
	}
	R = Q
v:
	o = 1
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ao {
		c = o
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	S = Fn26634(m, d, ap, -1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	Fn24808(m, R, x, l1, S, l3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = Fn26647(m, S)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < au {
		c = o
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 <= av {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	c = o
	goto a
m:
	q = 0
	if i < q {
		r = q
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if X <= i {
		r = q
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+i<<2)))
	r = Z
f:
	b = r
	goto n
g:
	if f != 0 {
		goto w
	}
	L = b
x:
	g = L
	k = e
	goto c
y:
	s = C
	F = C
z:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = *(*int32)(unsafe.Add(a, uint32(ae+s)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t == 0 {
		goto A
	}
	af = Fn27955(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = af
B:
	G = 0
	u = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u != ag {
		w = G
		goto h
	}
	if u == 0 {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, uint32(B)))
	v = u - 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(H+v))))
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(I+v))))
	if ah != ai {
		w = G
		goto h
	}
	aj = Fn27942(m, H, I, v)
	a = m.M
	w = base.B2i32(aj == 0)
h:
	J = w
D:
	if J == 0 {
		goto E
	}
	l = b
	goto d
o:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ad <= 0 {
		goto g
	}
	C = 0
	goto y
p:
	D = f
	goto q
r:
	E = e
	goto s
A:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto B
C:
	J = 1
	goto D
E:
	K = F + 1
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if K < ak {
		s = s + 4
		F = K
		goto z
	}
	goto g
w:
	L = f
	goto x
t:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = 48
	if am&O == O {
		goto F
	}
	P = n
G:
	x = P
	goto e
F:
	P = 8
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	c = 1
	goto a
u:
	j = Fn25405(m, 8)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if j == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 23939760
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	R = j
	goto v
b:
	return 0
}
func Fn24893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var A, ap, aq, c, h, ar, as, at, B, au, av, i, aw, C, ax, ay int32
	var az, D, j, k, aA, E, F, G, aB, aC, l, aD, H, aE, aF, aG int32
	var I, n, aH, aI, J, aJ, aK, K, o, aL, L, aM, aN, p, aO, N int32
	var aP, aQ, aR, O, q, P, aS, d, aT, aU, Q, b, R, aV, aW, r int32
	var aX, S, aY, aZ, a0, T, s, e, a1, a2, t, U, a3, a4, V, W int32
	var X, u, Y, v, Z, aa, a5, a6, a7, a8, ab, a9, ba, f int32
	var w, ac, ad, ae, bb, x, af, ag, ah, bc, y, ai, aj, ak, bd, z int64
	var al, am, an, be int64
	var g, ao, bf, bg float64
	A = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if l1 < ap {
		f = A
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aq < l1 {
		f = A
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	switch h {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	d = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if h != 3 {
		b = d
		goto a
	}
	if P != 1 {
		b = d
		goto a
	}
	if d != 29 {
		b = d
		goto a
	}
	if l1&3 != 0 {
		goto k
	}
	aT = base.I32_rem_s(l1, int32(100))
	if aT != 0 {
		goto l
	}
	aU = base.I32_rem_s(l1, int32(400))
	if aU != 0 {
		goto m
	}
	Q = 29
n:
	b = Q
a:
	z = base.I64_extend_i32_s(l1) - 1
	al = z * 365
	if 0 < l1 {
		goto o
	}
	r = 0 - l1
	aX = base.I32_div_u_s(r, int32(400))
	S = -1
	aY = base.I32_div_u_s(r, int32(100))
	am = base.I64_extend_i32_s(1721422-int32(uint32(r)>>2)) + base.I64_extend_i32_s(aX^S) + al
	an = base.I64_extend_i32_s(aY ^ S)
p:
	if l1&3 != 0 {
		s = 0
		goto c
	}
	aZ = base.I32_rem_s(l1, int32(100))
	if aZ != 0 {
		s = 12
		goto c
	}
	a0 = base.I32_rem_s(l1, int32(400))
	if a0 != 0 {
		goto q
	}
	T = 12
r:
	s = T
c:
	be = int64(*(*int16)(unsafe.Add(a, uint32(P<<1+s<<1)+uint32(_consts[192]))))
	e = base.B2i32(h == 3)
	g = base.F64_convert_i64_s(be + (base.I64_extend_i32_s(b) + am - an) - 2440586)
d:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	t = base.I32_trunc_sat_f64_s(g)
	U = t + 5
	if -5 <= t {
		goto s
	}
	a4 = base.I32_div_u_s(-6-t, int32(7))
	V = a4 ^ -1
t:
	W = U + V*-7
	if W != 0 {
		goto u
	}
	X = 7
v:
	u = a2 - X
	if e != 0 {
		goto w
	}
	Y = 7
x:
	v = 0
	if e != 0 {
		goto y
	}
	Z = base.B2i32(u < v)
z:
	if Z != 0 {
		goto A
	}
	aa = v
B:
	ao = base.F64_add(g, base.F64_convert_i32_s(u+aa))
C:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_add(base.F64_mul(ao, float64(8.64e+07)), base.F64_convert_i32_s(a6))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+28))
	if a8 != 2 {
		goto D
	}
E:
	ab = 1
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+28))
	if ba != 0 {
		f = ab
		goto b
	}
	bg = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_sub(bg, base.F64_convert_i32_s(l3))
	f = ab
b:
	return f
j:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	E = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if 0 < k {
		goto F
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	J = 7
	if l1&3 != 0 {
		o = 0
		goto e
	}
	aJ = base.I32_rem_s(l1, int32(100))
	if aJ != 0 {
		o = 12
		goto e
	}
	aK = base.I32_rem_s(l1, int32(400))
	if aK != 0 {
		goto G
	}
	K = 12
H:
	o = K
e:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(o+(aI+23896832)))))
	y = base.I64_extend_i32_s(l1) - 1
	ai = y * 365
	if 0 < l1 {
		goto I
	}
	p = 0 - l1
	aO = base.I32_div_u_s(p, int32(400))
	N = -1
	aP = base.I32_div_u_s(p, int32(100))
	aj = base.I64_extend_i32_s(1721422-int32(uint32(p)>>2)) + base.I64_extend_i32_s(aO^N) + ai
	ak = base.I64_extend_i32_s(aP ^ N)
J:
	if l1&3 != 0 {
		q = 0
		goto f
	}
	aQ = base.I32_rem_s(l1, int32(100))
	if aQ != 0 {
		q = 12
		goto f
	}
	aR = base.I32_rem_s(l1, int32(400))
	if aR != 0 {
		goto K
	}
	O = 12
L:
	q = O
f:
	bd = int64(*(*int16)(unsafe.Add(a, uint32(E<<1+q<<1)+uint32(_consts[192]))))
	e = 1
	g = base.F64_add(base.F64_convert_i32_s(k*J+J), base.F64_convert_i64_s(bd+(base.I64_extend_i32_s(aL)+aj-ak)-2440586))
	goto d
i:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	at = *(*int32)(unsafe.Add(a, uint32(as)+8))
	w = base.I64_extend_i32_s(l1) - 1
	ac = w * 365
	if 0 < l1 {
		goto M
	}
	i = 0 - l1
	aw = base.I32_div_u_s(i, int32(400))
	C = -1
	ax = base.I32_div_u_s(i, int32(100))
	ad = base.I64_extend_i32_s(1721422-int32(uint32(i)>>2)) + base.I64_extend_i32_s(aw^C) + ac
	ae = base.I64_extend_i32_s(ax ^ C)
N:
	if l1&3 != 0 {
		j = 0
		goto g
	}
	ay = base.I32_rem_s(l1, int32(100))
	if ay != 0 {
		j = 12
		goto g
	}
	az = base.I32_rem_s(l1, int32(400))
	if az != 0 {
		goto O
	}
	D = 12
P:
	j = D
g:
	bb = int64(*(*int16)(unsafe.Add(a, uint32(ar<<1+j<<1)+uint32(_consts[192]))))
	ao = base.F64_convert_i64_s(bb + (base.I64_extend_i32_s(at) + ad - ae) - 2440586)
	goto C
M:
	B = base.I32_wrap_i64(w)
	au = base.I32_div_u_s(B, int32(400))
	av = base.I32_div_u_s(B, int32(100))
	ad = base.I64_extend_i32_u(au) + (ac + int64(uint64(w)>>2)&1073741823) + 1721423
	ae = base.I64_extend_i32_u(av)
	goto N
O:
	D = 0
	goto P
F:
	F = 7
	x = base.I64_extend_i32_s(l1) - 1
	af = x * 365
	if 0 < l1 {
		goto Q
	}
	l = 0 - l1
	aD = base.I32_div_u_s(l, int32(400))
	H = -1
	aE = base.I32_div_u_s(l, int32(100))
	ag = base.I64_extend_i32_s(1721422-int32(uint32(l)>>2)) + base.I64_extend_i32_s(aD^H) + af
	ah = base.I64_extend_i32_s(aE ^ H)
R:
	if l1&3 != 0 {
		n = 0
		goto h
	}
	aF = base.I32_rem_s(l1, int32(100))
	if aF != 0 {
		n = 12
		goto h
	}
	aG = base.I32_rem_s(l1, int32(400))
	if aG != 0 {
		goto S
	}
	I = 12
T:
	n = I
h:
	bc = int64(*(*int16)(unsafe.Add(a, uint32(E<<1+n<<1)+uint32(_consts[192]))))
	e = 0
	g = base.F64_add(base.F64_convert_i32_u(k*F-F), base.F64_convert_i64_s(bc+(base.I64_extend_i32_s(int32(1))+ag-ah)-2440586))
	goto d
Q:
	G = base.I32_wrap_i64(x)
	aB = base.I32_div_u_s(G, int32(400))
	aC = base.I32_div_u_s(G, int32(100))
	ag = base.I64_extend_i32_u(aB) + (af + int64(uint64(x)>>2)&1073741823) + 1721423
	ah = base.I64_extend_i32_u(aC)
	goto R
S:
	I = 0
	goto T
G:
	K = 0
	goto H
I:
	L = base.I32_wrap_i64(y)
	aM = base.I32_div_u_s(L, int32(400))
	aN = base.I32_div_u_s(L, int32(100))
	aj = base.I64_extend_i32_u(aM) + (ai + int64(uint64(y)>>2)&1073741823) + 1721423
	ak = base.I64_extend_i32_u(aN)
	goto J
K:
	O = 0
	goto L
k:
	b = 28
	goto a
l:
	b = 29
	goto a
m:
	Q = 28
	goto n
o:
	R = base.I32_wrap_i64(z)
	aV = base.I32_div_u_s(R, int32(400))
	aW = base.I32_div_u_s(R, int32(100))
	am = base.I64_extend_i32_u(aV) + (al + int64(uint64(z)>>2)&1073741823) + 1721423
	an = base.I64_extend_i32_u(aW)
	goto p
q:
	T = 0
	goto r
s:
	a3 = base.I32_div_u_s(U, int32(7))
	V = a3
	goto t
u:
	X = W
	goto v
w:
	Y = -7
	goto x
y:
	Z = base.B2i32(v < u)
	goto z
A:
	aa = Y
	goto B
D:
	bf = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_sub(bf, base.F64_convert_i32_s(l2))
	goto E
}
func Fn26063(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, A, h, bG, S, T, aD, U, b, aE, bH, B, bI, bJ, bK, V int32
	var W, X, aF, k, u, aG, aH, aI, c, bL, aJ, C, aK, bM, bN, bO int32
	var Y, Z, aL, aM, aN, aO, bP, aP, l, aQ, bQ, aR, aS, aT, D, E int32
	var n, bR, aa, ab, aU, ac, d, aV, bS, F, bT, bU, bV, ad, ae, af int32
	var aW, o, v, aX, aY, aZ, e, bW, a0, G, a1, bX, bY, bZ, ag, ah int32
	var a2, a3, a4, a5, b0, a6, p, a7, b1, a8, a9, ba, H, I, ai, bb int32
	var j, aj, J, K, ak, al, b2, am, an, bc, ao, f, bd, b3, L, b4 int32
	var b5, b6, ap, aq, ar, be, q, w, bf, bg, bh, g, b7, bi, N, bj int32
	var b8, b9, ca, as, at, bk, bl, bm, bn, cb, bo, r, bp, cc, bq, br int32
	var bs, O, au, av, cd, bt, bu, bv, bw, P, x, y, i, aw, ax, bx int32
	var ce, ay, Q, cf, az, aA, cg, by, bz, bA, bB, z, s, aB, aC, ch int32
	var bC, bD, bE, R, bF int32
	if l1 <= 65535 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = I + 2
	bb = int32(uint32(l1)>>10) + 55232
	j = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if uint32(j) < 48 {
		goto C
	}
	if uint32(j) < 64 {
		goto D
	}
	if base.I32_extend16_s(j) < 0 {
		goto c
	}
	aj = j & 63
	if uint32(j) < 16448 {
		J = ai
		goto l
	}
	if 32704 <= uint32(j) {
		goto E
	}
	J = I + 4
l:
	if 47 < uint32(aj) {
		au = J
		av = aj
		goto m
	}
	K = J
	ak = aj
F:
	al = bb & 65535
	if ak != 0 {
		goto G
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	am = b2
	an = K + 2
H:
	bc = am + 1
	if 5 <= am {
		goto I
	}
	bf = bc
	bg = an
J:
	bh = bf + 1
	g = bg
K:
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if b7 == al {
		goto L
	}
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	bo = cb & 32767
	if uint32(bo) < 16384 {
		r = g + 4
		goto n
	}
	if bo != 32767 {
		r = g + 6
		goto n
	}
	r = g + 8
n:
	bp = bh - 1
	if 2 < bp {
		bh = bp
		g = r
		goto K
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if cc == al {
		goto M
	}
	br = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = br
	bs = br
N:
	O = bs
d:
	bv = O
O:
	bw = 0
	if bv&1 == bw {
		R = bw
		goto e
	}
o:
	P = l1&1023 | 56320
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x == 0 {
		goto P
	}
	y = x + 2
	i = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= aw {
		goto Q
	}
	if uint32(i) < 48 {
		goto R
	}
	if uint32(i) < 64 {
		goto S
	}
	if base.I32_extend16_s(i) < 0 {
		goto f
	}
	ay = i & 63
	if uint32(i) < 16448 {
		Q = y
		goto p
	}
	if 32704 <= uint32(i) {
		goto T
	}
	Q = x + 4
p:
	if 47 < uint32(ay) {
		az = Q
		aA = ay
		goto q
	}
	cf = Fn26064(m, l0, Q, ay, P)
	a = m.M
	s = cf
a:
	R = s
e:
	return R
c:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bF
	return bF
r:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	if l1 != ch {
		goto c
	}
	bC = aB + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aC - 49
	bD = 1
	if aC != 48 {
		R = bD
		goto e
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	if uint32(bE) < 64 {
		R = bD
		goto e
	}
	return int32(uint32(bE)>>15) ^ 3
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = t + 2
	h = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if uint32(h) < 48 {
		goto U
	}
	if uint32(h) < 64 {
		goto V
	}
	if base.I32_extend16_s(h) < 0 {
		goto c
	}
	E = h & 63
	if uint32(h) < 16448 {
		n = A
		goto s
	}
	if 32704 <= uint32(h) {
		goto W
	}
	n = t + 4
s:
	if 47 < uint32(E) {
		aB = n
		aC = E
		goto r
	}
	if E != 0 {
		goto X
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	aa = bR
	ab = n + 2
Y:
	aU = aa + 1
	if 5 <= aa {
		goto Z
	}
	aX = aU
	aY = ab
aa:
	aZ = aX + 1
	e = aY
ab:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if bW == l1 {
		goto ac
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	a6 = b0 & 32767
	if uint32(a6) < 16384 {
		p = e + 4
		goto t
	}
	if a6 != 32767 {
		p = e + 6
		goto t
	}
	p = e + 8
t:
	a7 = aZ - 1
	if 2 < a7 {
		aZ = a7
		e = p
		goto ab
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if b1 == l1 {
		goto ad
	}
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a9
	ba = a9
ae:
	H = ba
g:
	return H
U:
	if h != 0 {
		goto af
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	S = bG
	T = t + 4
ag:
	aD = S + 1
	if 5 <= S {
		goto ah
	}
	aG = aD
	aH = T
ai:
	aI = aG + 1
	c = aH
aj:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if bL == l1 {
		goto ak
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	aP = bP & 32767
	if uint32(aP) < 16384 {
		l = c + 4
		goto u
	}
	if aP != 32767 {
		l = c + 6
		goto u
	}
	l = c + 8
u:
	aQ = aI - 1
	if 2 < aQ {
		aI = aQ
		c = l
		goto aj
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if bQ == l1 {
		goto al
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aS
	aT = aS
am:
	D = aT
h:
	return D
af:
	S = h
	T = A
	goto ag
ah:
	U = aD
	b = T
an:
	aE = int32(uint32(U) >> 1)
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if l1 < bH {
		goto ao
	}
	X = U - aE
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if uint32(aF) < 64512 {
		goto ap
	}
	if aF == 65535 {
		goto aq
	}
	k = X
	u = b + 6
i:
	if 5 < k {
		U = k
		b = u
		goto an
	}
	aG = k
	aH = u
	goto ai
ao:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if uint32(B) < 64512 {
		V = B
		W = b + 4
		goto v
	}
	if B == 65535 {
		goto ar
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	V = bK | B<<16 + 67108864
	W = b + 6
v:
	k = aE
	u = W + V<<1
	goto i
ar:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	V = bI | bJ<<16
	W = b + 8
	goto v
ap:
	k = X
	u = b + 4
	goto i
aq:
	k = X
	u = b + 8
	goto i
ak:
	aJ = c + 2
	C = int32(*(*int16)(unsafe.Add(a, uint32(aJ))))
	if C < 0 {
		goto as
	}
	aK = C & 65535
	if uint32(C) < 16384 {
		Y = aK
		Z = c + 4
		goto w
	}
	if C != 32767 {
		goto at
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	Y = bN | bO<<16
	Z = c + 8
w:
	aL = 1
	aM = Z + Y<<(uint(aL)%32)
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if 64 <= uint32(aN) {
		goto au
	}
	aO = aL
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aM
	D = aO
	goto h
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aJ
	D = 2
	goto h
at:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	Y = bM | aK<<16 - 1073741824
	Z = c + 6
	goto w
au:
	aO = int32(uint32(aN)>>15) ^ 3
	goto av
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l + 2
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	if uint32(aR) < 64 {
		aT = 1
		goto am
	}
	D = int32(uint32(aR)>>15) ^ 3
	goto h
V:
	aB = A
	aC = h
	goto r
W:
	n = t + 6
	goto s
X:
	aa = E
	ab = n
	goto Y
Z:
	ac = aU
	d = ab
aw:
	aV = int32(uint32(ac) >> 1)
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if l1 < bS {
		goto ax
	}
	af = ac - aV
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if uint32(aW) < 64512 {
		goto ay
	}
	if aW == 65535 {
		goto az
	}
	o = af
	v = d + 6
j:
	if 5 < o {
		ac = o
		d = v
		goto aw
	}
	aX = o
	aY = v
	goto aa
ax:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if uint32(F) < 64512 {
		ad = F
		ae = d + 4
		goto x
	}
	if F == 65535 {
		goto aA
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	ad = bV | F<<16 + 67108864
	ae = d + 6
x:
	o = aV
	v = ae + ad<<1
	goto j
aA:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	ad = bT | bU<<16
	ae = d + 8
	goto x
ay:
	o = af
	v = d + 4
	goto j
az:
	o = af
	v = d + 8
	goto j
ac:
	a0 = e + 2
	G = int32(*(*int16)(unsafe.Add(a, uint32(a0))))
	if G < 0 {
		goto aB
	}
	a1 = G & 65535
	if uint32(G) < 16384 {
		ag = a1
		ah = e + 4
		goto y
	}
	if G != 32767 {
		goto aC
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	ag = bY | bZ<<16
	ah = e + 8
y:
	a2 = 1
	a3 = ah + ag<<(uint(a2)%32)
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	if 64 <= uint32(a4) {
		goto aD
	}
	a5 = a2
aE:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a3
	H = a5
	goto g
aB:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a0
	H = 2
	goto g
aC:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	ag = bX | a1<<16 - 1073741824
	ah = e + 6
	goto y
aD:
	a5 = int32(uint32(a4)>>15) ^ 3
	goto aE
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p + 2
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(p)+2)))
	if uint32(a8) < 64 {
		ba = 1
		goto ae
	}
	H = int32(uint32(a8)>>15) ^ 3
	goto g
m:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	if cd != bb&65535 {
		goto c
	}
	bt = au + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = av - 49
	if av != 48 {
		goto o
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	if uint32(bu) < 64 {
		goto o
	}
	bv = int32(uint32(bu)>>15) ^ 3
	goto O
C:
	K = ai
	ak = j
	goto F
D:
	au = ai
	av = j
	goto m
E:
	J = I + 6
	goto l
G:
	am = ak
	an = K
	goto H
I:
	ao = bc
	f = an
aF:
	bd = int32(uint32(ao) >> 1)
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if al < b3 {
		goto aG
	}
	ar = ao - bd
	be = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if uint32(be) < 64512 {
		goto aH
	}
	if be == 65535 {
		goto aI
	}
	q = ar
	w = f + 6
k:
	if 5 < q {
		ao = q
		f = w
		goto aF
	}
	bf = q
	bg = w
	goto J
aG:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if uint32(L) < 64512 {
		ap = L
		aq = f + 4
		goto z
	}
	if L == 65535 {
		goto aJ
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	ap = b6 | L<<16 + 67108864
	aq = f + 6
z:
	q = bd
	w = aq + ap<<1
	goto k
aJ:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	ap = b4 | b5<<16
	aq = f + 8
	goto z
aH:
	q = ar
	w = f + 4
	goto k
aI:
	q = ar
	w = f + 8
	goto k
L:
	bi = g + 2
	N = int32(*(*int16)(unsafe.Add(a, uint32(bi))))
	if N < 0 {
		goto aK
	}
	bj = N & 65535
	if uint32(N) < 16384 {
		as = bj
		at = g + 4
		goto A
	}
	if N != 32767 {
		goto aL
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	as = b9 | ca<<16
	at = g + 8
A:
	bk = 1
	bl = at + as<<(uint(bk)%32)
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	if 64 <= uint32(bm) {
		goto aM
	}
	bn = bk
aN:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bl
	O = bn
	goto d
aK:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bi
	O = 2
	goto d
aL:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	as = b8 | bj<<16 - 1073741824
	at = g + 6
	goto A
aM:
	bn = int32(uint32(bm)>>15) ^ 3
	goto aN
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r + 2
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(r)+2)))
	if uint32(bq) < 64 {
		bs = 1
		goto N
	}
	O = int32(uint32(bq)>>15) ^ 3
	goto d
P:
	s = 0
	goto a
b:
	s = z
	goto a
f:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bB
	z = bB
	goto b
Q:
	if P != i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aw - ax
	if aw != 0 {
		z = ax
		goto b
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if uint32(bx) < 64 {
		z = ax
		goto b
	}
	s = int32(uint32(bx)>>15) ^ 3
	goto a
R:
	ce = Fn26064(m, l0, y, i, P)
	a = m.M
	s = ce
	goto a
q:
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if P != cg {
		goto f
	}
	by = az + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aA - 49
	bz = 1
	if aA != 48 {
		z = bz
		goto b
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	if uint32(bA) < 64 {
		z = bz
		goto b
	}
	s = int32(uint32(bA)>>15) ^ 3
	goto a
S:
	az = y
	aA = i
	goto q
T:
	Q = x + 6
	goto p
}
func Fn26168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var e, h, q, r, s, aa, t, u, i, v, w, x, y, z, ab, A int32
	var B, C, j, D, k, l, n, o, f, g, b, H, I, E, J, F int32
	var ac, G, K, L, N, O, P, Q, c, R, d, ad, S, ae, T, af int32
	var U, ag, V, ah, W, ai, X, aj, Y, ak, p, Z int32
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l5 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l5)))
	if h == 0 {
		goto c
	}
	if l2 <= 0 {
		goto e
	}
	if uint32(e) < uint32(l4) {
		goto f
	}
	k = l1
	l = e
	n = l2
	o = h
b:
	*(*int32)(unsafe.Add(a, uint32(l5))) = o
	f = k
	g = l
	b = n
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	if 0 < b {
		goto g
	}
h:
	return
f:
	w = l1
	x = l2
	y = e
	z = h
i:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(z))) = l6
	A = 1
	B = x - A
	C = z + 4
	j = y + A
	D = w + A
	if uint32(x) < 2 {
		k = D
		l = j
		n = B
		o = C
		goto b
	}
	if uint32(j) < uint32(l4) {
		w = D
		x = B
		y = j
		z = C
		goto i
	}
	k = D
	l = j
	n = B
	o = C
	goto b
c:
	if l2 <= 0 {
		goto j
	}
	if uint32(l4) <= uint32(e) {
		goto k
	}
	q = l1
	r = l2
	s = e
l:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aa)
	t = 1
	u = r - t
	i = s + t
	v = q + t
	if uint32(r) < 2 {
		f = v
		g = i
		b = u
		goto a
	}
	if uint32(i) < uint32(l4) {
		q = v
		r = u
		s = i
		goto l
	}
	f = v
	g = i
	b = u
	goto a
e:
	k = l1
	l = e
	n = l2
	o = h
	goto b
j:
	f = l1
	g = e
	b = l2
	goto a
k:
	f = l1
	g = e
	b = l2
	goto a
g:
	if l0 == 0 {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+63)) = uint8(b)
	H = l0 + 76
	I = b & 7
	if I == 0 {
		goto m
	}
	E = f
	J = I
	F = H
n:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ac)
	G = 1
	K = F + G
	L = E + G
	N = J - G
	if N != 0 {
		E = L
		J = N
		F = K
		goto n
	}
	O = L
	P = K
	Q = b & -8
o:
	if uint32(b) < 8 {
		goto d
	}
	c = O
	R = Q + 8
	d = P
p:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ad)
	S = 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c+S))))
	*(*uint8)(unsafe.Add(a, uint32(d+S))) = uint8(ae)
	T = 2
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c+T))))
	*(*uint8)(unsafe.Add(a, uint32(d+T))) = uint8(af)
	U = 3
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c+U))))
	*(*uint8)(unsafe.Add(a, uint32(d+U))) = uint8(ag)
	V = 4
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c+V))))
	*(*uint8)(unsafe.Add(a, uint32(d+V))) = uint8(ah)
	W = 5
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c+W))))
	*(*uint8)(unsafe.Add(a, uint32(d+W))) = uint8(ai)
	X = 6
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c+X))))
	*(*uint8)(unsafe.Add(a, uint32(d+X))) = uint8(aj)
	Y = 7
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c+Y))))
	*(*uint8)(unsafe.Add(a, uint32(d+Y))) = uint8(ak)
	p = 8
	Z = R - p
	if p < Z {
		c = c + p
		R = Z
		d = d + p
		goto p
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 15
	goto h
m:
	O = f
	P = H
	Q = b
	goto o
}
func Fn26169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var e, h, q, r, s, aa, t, u, i, v, w, x, y, z, ab, A int32
	var B, C, j, D, k, l, n, o, f, g, b, G, H, E, I, F int32
	var ac, J, K, L, N, O, P, Q, c, R, d, ad, S, ae, T, af int32
	var U, ag, p, ah, V, ai, W, aj, X, ak, Y, Z int32
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l5 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l5)))
	if h == 0 {
		goto c
	}
	if l2 <= 0 {
		goto e
	}
	if uint32(e) < uint32(l4) {
		goto f
	}
	k = l1
	l = e
	n = l2
	o = h
b:
	*(*int32)(unsafe.Add(a, uint32(l5))) = o
	f = k
	g = l
	b = n
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	if 0 < b {
		goto g
	}
h:
	return
f:
	w = l1
	x = l2
	y = e
	z = h
i:
	*(*int32)(unsafe.Add(a, uint32(z))) = l6
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(ab)
	A = x - 1
	B = z + 4
	C = 2
	j = y + C
	D = w + C
	if uint32(x) < uint32(C) {
		k = D
		l = j
		n = A
		o = B
		goto b
	}
	if uint32(j) < uint32(l4) {
		w = D
		x = A
		y = j
		z = B
		goto i
	}
	k = D
	l = j
	n = A
	o = B
	goto b
c:
	if l2 <= 0 {
		goto j
	}
	if uint32(l4) <= uint32(e) {
		goto k
	}
	q = l1
	r = l2
	s = e
l:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(aa)
	t = r - 1
	u = 2
	i = s + u
	v = q + u
	if uint32(r) < uint32(u) {
		f = v
		g = i
		b = t
		goto a
	}
	if uint32(i) < uint32(l4) {
		q = v
		r = t
		s = i
		goto l
	}
	f = v
	g = i
	b = t
	goto a
e:
	k = l1
	l = e
	n = l2
	o = h
	goto b
j:
	f = l1
	g = e
	b = l2
	goto a
k:
	f = l1
	g = e
	b = l2
	goto a
g:
	if l0 == 0 {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+65)) = uint8(b)
	G = l0 + 116
	H = b & 7
	if H == 0 {
		goto m
	}
	E = f
	I = H
	F = G
n:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(ac)
	J = 2
	K = F + J
	L = E + J
	N = I - 1
	if N != 0 {
		E = L
		I = N
		F = K
		goto n
	}
	O = L
	P = K
	Q = b & -8
o:
	if uint32(b) < 8 {
		goto d
	}
	c = O
	R = Q + 8
	d = P
p:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ad)
	S = 2
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c+S))))
	*(*uint16)(unsafe.Add(a, uint32(d+S))) = uint16(ae)
	T = 4
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c+T))))
	*(*uint16)(unsafe.Add(a, uint32(d+T))) = uint16(af)
	U = 6
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c+U))))
	*(*uint16)(unsafe.Add(a, uint32(d+U))) = uint16(ag)
	p = 8
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+p))))
	*(*uint16)(unsafe.Add(a, uint32(d+p))) = uint16(ah)
	V = 10
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c+V))))
	*(*uint16)(unsafe.Add(a, uint32(d+V))) = uint16(ai)
	W = 12
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c+W))))
	*(*uint16)(unsafe.Add(a, uint32(d+W))) = uint16(aj)
	X = 14
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c+X))))
	*(*uint16)(unsafe.Add(a, uint32(d+X))) = uint16(ak)
	Y = 16
	Z = R - p
	if p < Z {
		c = c + Y
		R = Z
		d = d + Y
		goto p
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 15
	goto h
m:
	O = f
	P = G
	Q = b
	goto o
}
func Fn26293(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aV, aW, b, aX, f, j, D, k, ak, aY, aZ, a0, c, a1, g, l int32
	var E, al, am, a2, a3, a4, a5, n, an, ao, F, o, G, ap, aq, a6 int32
	var a7, H, I, a8, ar, p, a9, as, J, K, at, L, ba, bb, bc, bd int32
	var be, au, bf, bg, bh, bi, q, av, aw, N, r, O, s, ax, bj, bk int32
	var bl, d, bm, h, t, P, ay, az, bn, bo, bp, bq, u, aA, aB, Q int32
	var v, R, aC, aD, br, bs, S, T, bt, aE, w, bu, aF, U, V, aG int32
	var W, bv, bw, bx, by, bz, aH, bA, bB, X, Y, bC, aI, x, bD, aJ int32
	var Z, aa, y, ab, bE, bF, bG, e, bH, i, z, ac, aK, aL, bI, bJ int32
	var bK, bL, A, aM, aN, ad, B, ae, aO, aP, bM, bN, af, ag, bO, aQ int32
	var C, bP, aR, ah, ai, aS, aj, bQ, bR, bS, bT, bU, aT, bV, bW, bX int32
	var bY, bZ, aU, b0 int32
	aV = m.G0
	m.G0 = aV - 32
	aW = m.G0
	if aW < 0 {
		goto q
	}
	b = l1 + l2
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aX)
	f = -1
	j = l0 + l2<<10
r:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	k = int32(uint32(D)>>24) & 127
	ak = l1 + k
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if aY == 255 {
		goto s
	}
t:
	if 0 <= D {
		goto u
	}
	if uint32(D&14680064) < 6291456 {
		goto a
	}
v:
	if f == 254 {
		goto w
	}
	f = f + 1
	j = j + 4
	goto r
q:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b0 = m.G0
	m.G0 = b0 + 32
	return
x:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	q = f + 1
	av = bi | int32(uint32(q)>>2)&1073741816
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(av)
	aw = 255
	if uint32(q) <= 254 {
		goto y
	}
	aI = av
	x = aw
z:
	bD = aI | int32(uint32(x)>>5)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bD)
	if q <= x {
		goto A
	}
B:
	goto b
s:
	aZ = m.G0
	m.G0 = aZ - 32
	a0 = m.G0
	if a0 < 0 {
		goto C
	}
	c = l1 + k
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(a1)
	g = -1
	l = l0 + k<<10
D:
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	al = int32(uint32(E)>>24) & 127
	am = l1 + al
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if a2 == 255 {
		goto E
	}
F:
	if 0 <= E {
		goto G
	}
	if uint32(E&14680064) < 6291456 {
		goto c
	}
H:
	if g == 254 {
		goto I
	}
	g = g + 1
	l = l + 4
	goto D
C:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bf = m.G0
	m.G0 = bf + 32
	goto t
J:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	n = g + 1
	an = a5 | int32(uint32(n)>>2)&1073741816
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(an)
	ao = 255
	if uint32(n) <= 254 {
		goto K
	}
	ar = an
	p = ao
L:
	a9 = ar | int32(uint32(p)>>5)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(a9)
	if n <= p {
		goto M
	}
N:
	goto d
E:
	Fn26293(m, l0, l1, al)
	a = m.M
	goto F
c:
	goto J
G:
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(am))))
	if a3 < 0 {
		goto H
	}
	goto c
I:
	a4 = 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(a4)
	goto d
K:
	F = k<<10 + l0 + 1020
	o = ao
O:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	ap = int32(uint32(G)>>24) & 127
	aq = l1 + ap
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if a6 == 255 {
		goto P
	}
Q:
	if 0 <= G {
		goto R
	}
	if uint32(G&14680064) < 6291456 {
		I = o
		goto e
	}
S:
	H = o - 1
	if uint32(n) < uint32(H) {
		F = F - 4
		o = H
		goto O
	}
	I = H
e:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ar = a8
	p = I
	goto L
P:
	Fn26293(m, l0, l1, ap)
	a = m.M
	goto Q
R:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	if a7 < 0 {
		goto S
	}
	I = o
	goto e
M:
	as = p - g
	J = l
T:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	at = int32(uint32(K)>>24) & 127
	L = l1 + at
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ba == 255 {
		goto U
	}
V:
	if 0 <= K {
		goto f
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	bc = bb | 64
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(bc)
	if K&12582912 != 0 {
		goto f
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	be = bd | 64
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(be)
f:
	au = as - 1
	if au != 0 {
		as = au
		J = J + 4
		goto T
	}
	goto N
U:
	Fn26293(m, l0, l1, at)
	a = m.M
	goto V
a:
	goto x
u:
	bg = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	if bg < 0 {
		goto v
	}
	goto a
w:
	bh = 192
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bh)
	goto b
y:
	N = l2<<10 + l0 + 1020
	r = aw
W:
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	s = int32(uint32(O)>>24) & 127
	ax = l1 + s
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bj == 255 {
		goto X
	}
Y:
	if 0 <= O {
		goto Z
	}
	if uint32(O&14680064) < 6291456 {
		Y = r
		goto g
	}
aa:
	X = r - 1
	if uint32(q) < uint32(X) {
		N = N - 4
		r = X
		goto W
	}
	Y = X
g:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aI = bC
	x = Y
	goto z
X:
	bk = m.G0
	m.G0 = bk - 32
	bl = m.G0
	if bl < 0 {
		goto ab
	}
	d = l1 + s
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bm)
	h = -1
	t = l0 + s<<10
ac:
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	ay = int32(uint32(P)>>24) & 127
	az = l1 + ay
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if bn == 255 {
		goto ad
	}
ae:
	if 0 <= P {
		goto af
	}
	if uint32(P&14680064) < 6291456 {
		goto h
	}
ag:
	if h == 254 {
		goto ah
	}
	h = h + 1
	t = t + 4
	goto ac
ab:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bA = m.G0
	m.G0 = bA + 32
	goto Y
ai:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	u = h + 1
	aA = bq | int32(uint32(u)>>2)&1073741816
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aA)
	aB = 255
	if uint32(u) <= 254 {
		goto aj
	}
	aE = aA
	w = aB
ak:
	bu = aE | int32(uint32(w)>>5)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bu)
	if u <= w {
		goto al
	}
am:
	goto i
ad:
	Fn26293(m, l0, l1, ay)
	a = m.M
	goto ae
h:
	goto ai
af:
	bo = int32(*(*int8)(unsafe.Add(a, uint32(az))))
	if bo < 0 {
		goto ag
	}
	goto h
ah:
	bp = 192
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bp)
	goto i
aj:
	Q = s<<10 + l0 + 1020
	v = aB
an:
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	aC = int32(uint32(R)>>24) & 127
	aD = l1 + aC
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if br == 255 {
		goto ao
	}
ap:
	if 0 <= R {
		goto aq
	}
	if uint32(R&14680064) < 6291456 {
		T = v
		goto j
	}
ar:
	S = v - 1
	if uint32(u) < uint32(S) {
		Q = Q - 4
		v = S
		goto an
	}
	T = S
j:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aE = bt
	w = T
	goto ak
ao:
	Fn26293(m, l0, l1, aC)
	a = m.M
	goto ap
aq:
	bs = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	if bs < 0 {
		goto ar
	}
	T = v
	goto j
al:
	aF = w - h
	U = t
as:
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	aG = int32(uint32(V)>>24) & 127
	W = l1 + aG
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bv == 255 {
		goto at
	}
au:
	if 0 <= V {
		goto k
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bx = bw | 64
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(bx)
	if V&12582912 != 0 {
		goto k
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bz = by | 64
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bz)
k:
	aH = aF - 1
	if aH != 0 {
		aF = aH
		U = U + 4
		goto as
	}
	goto am
at:
	Fn26293(m, l0, l1, aG)
	a = m.M
	goto au
Z:
	bB = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	if bB < 0 {
		goto aa
	}
	Y = r
	goto g
A:
	aJ = x - f
	Z = j
av:
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	y = int32(uint32(aa)>>24) & 127
	ab = l1 + y
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bE == 255 {
		goto aw
	}
ax:
	if 0 <= aa {
		goto l
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bX = bW | 64
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(bX)
	if aa&12582912 != 0 {
		goto l
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bZ = bY | 64
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bZ)
l:
	aU = aJ - 1
	if aU != 0 {
		aJ = aU
		Z = Z + 4
		goto av
	}
	goto B
aw:
	bF = m.G0
	m.G0 = bF - 32
	bG = m.G0
	if bG < 0 {
		goto ay
	}
	e = l1 + y
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bH)
	i = -1
	z = l0 + y<<10
az:
	ac = *(*int32)(unsafe.Add(a, uint32(z)))
	aK = int32(uint32(ac)>>24) & 127
	aL = l1 + aK
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if bI == 255 {
		goto aA
	}
aB:
	if 0 <= ac {
		goto aC
	}
	if uint32(ac&14680064) < 6291456 {
		goto m
	}
aD:
	if i == 254 {
		goto aE
	}
	i = i + 1
	z = z + 4
	goto az
ay:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bV = m.G0
	m.G0 = bV + 32
	goto ax
aF:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	A = i + 1
	aM = bL | int32(uint32(A)>>2)&1073741816
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aM)
	aN = 255
	if uint32(A) <= 254 {
		goto aG
	}
	aQ = aM
	C = aN
aH:
	bP = aQ | int32(uint32(C)>>5)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bP)
	if A <= C {
		goto aI
	}
aJ:
	goto n
aA:
	Fn26293(m, l0, l1, aK)
	a = m.M
	goto aB
m:
	goto aF
aC:
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(aL))))
	if bJ < 0 {
		goto aD
	}
	goto m
aE:
	bK = 192
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bK)
	goto n
aG:
	ad = y<<10 + l0 + 1020
	B = aN
aK:
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	aO = int32(uint32(ae)>>24) & 127
	aP = l1 + aO
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if bM == 255 {
		goto aL
	}
aM:
	if 0 <= ae {
		goto aN
	}
	if uint32(ae&14680064) < 6291456 {
		ag = B
		goto o
	}
aO:
	af = B - 1
	if uint32(A) < uint32(af) {
		ad = ad - 4
		B = af
		goto aK
	}
	ag = af
o:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aQ = bO
	C = ag
	goto aH
aL:
	Fn26293(m, l0, l1, aO)
	a = m.M
	goto aM
aN:
	bN = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	if bN < 0 {
		goto aO
	}
	ag = B
	goto o
aI:
	aR = C - i
	ah = z
aP:
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aS = int32(uint32(ai)>>24) & 127
	aj = l1 + aS
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if bQ == 255 {
		goto aQ
	}
aR:
	if 0 <= ai {
		goto p
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bS = bR | 64
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(bS)
	if ai&12582912 != 0 {
		goto p
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bU = bT | 64
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bU)
p:
	aT = aR - 1
	if aT != 0 {
		aR = aT
		ah = ah + 4
		goto aP
	}
	goto aJ
aQ:
	Fn26293(m, l0, l1, aS)
	a = m.M
	goto aR
}
func Fn26516(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, s, t, u, v, w, b, x, e, f, y, d, z, g, A int32
	var h, B, C, i, D, E, F, G, j, k, H, l, I, n, J, o int32
	var c, p int64
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < q {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[194]))
	if r == 2 {
		goto c
	}
	s = Fn26496(m, 25707704)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
	Fn26125(m, 26, 18046)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, _consts[196])) = c
	*(*int64)(unsafe.Add(a, _consts[197])) = c
	v = 25707712
	*(*int64)(unsafe.Add(a, _consts[198])) = c
	*(*int32)(unsafe.Add(a, _consts[199])) = v
	w = 25707736
	*(*int64)(unsafe.Add(a, _consts[200])) = c
	*(*int64)(unsafe.Add(a, _consts[201])) = c
	*(*int64)(unsafe.Add(a, _consts[202])) = c
	*(*int64)(unsafe.Add(a, _consts[203])) = c
	*(*int64)(unsafe.Add(a, _consts[204])) = c
	*(*int64)(unsafe.Add(a, _consts[205])) = c
	*(*int32)(unsafe.Add(a, _consts[206])) = w
	b = Fn25405(m, 48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 429496730600
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b))) = 24306716
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f < y {
		goto d
	}
	d = Fn25405(m, 16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = 24041872
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = b
	h = Fn26366(m, 18047, 18048, g, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if !(0 < C) {
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = 18049
	}
d:
	*(*int32)(unsafe.Add(a, _consts[193])) = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i <= 0 {
		k = i
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m.T0[E].(func(*base.Module, int32))(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = G
h:
	*(*int32)(unsafe.Add(a, _consts[193])) = 0
	k = j
g:
	*(*int32)(unsafe.Add(a, _consts[195])) = k
	Fn26497(m, 25707704)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	I = *(*int32)(unsafe.Add(a, _consts[193]))
	n = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J <= n {
		goto i
	}
	o = n
j:
	return o
c:
	l = *(*int32)(unsafe.Add(a, _consts[195]))
	if l <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	goto b
a:
	return 0
e:
	e = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	j = e
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto d
i:
	o = I
	goto j
}
func Fn26545(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, s, t, c, h, u, v, w, i, j, x, y, k, z, l, A int32
	var d, B, C, D, E, F, G, H, I, J, K, L, n, N, o, O int32
	var P, p, e, q, Q, f, R, r, S, T, U int32
	var g int64
	b = Fn25405(m, 152)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
h:
	return b
a:
	return 0
g:
	t = m.G0
	c = t - 16
	m.G0 = c
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24307056
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307000
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = Fn26531(m, b, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	j = i << 2
	if j != 0 {
		goto i
	}
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if z == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	l = Fn25405(m, 24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l == 0 {
		goto k
	}
	d = Fn26997(m, l, 15796, 15813, 1, c+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < C {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn27002(m, d, G, c+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if I <= 0 {
		goto c
	}
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	K = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if J|K != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(L))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	n = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if n != 0 {
		goto m
	}
n:
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if o == 0 {
		goto e
	}
	Fn27001(m, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(P)
b:
	m.G0 = c + 16
	goto h
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, x, y, j)
	goto j
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if p == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if q != 0 {
		goto o
	}
p:
	f = Fn25405(m, e<<1+2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	if e <= 0 {
		goto f
	}
	r = e << 1
	if r == 0 {
		goto f
	}
	base.MemoryCopy(m, f, p, r)
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)+36))
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	U = 0
	*(*uint16)(unsafe.Add(a, uint32(S+T<<1))) = uint16(U)
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 7
	goto d
l:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m.T0[E].(func(*base.Module, int32))(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto d
m:
	Fn25407(m, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	goto n
o:
	Fn25407(m, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	goto p
}
func Fn27043(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, G, n, H, t, I, J, K, q, u, o, e, f, L, N, O int32
	var v, b, P, g, Q, R, S, T, h, i, w, U, x, V, y, W int32
	var X, Y, Z, aa, r, ab, ac, ad, c, z, A, B, s, ae, C, j int32
	var af, ag, p int32
	var k, D, E, F, ah, ai, d int64
	_ = Q
	l = 0
	G = m.G0
	n = G - 16
	m.G0 = n
	if l0 == l {
		p = l
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if H == 1 {
		p = l
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t != 0 {
		goto j
	}
	q = l
k:
	u = -2
	o = 2
	e = u
	k = -1
	f = u
f:
	if o == 3 {
		h = e
		d = k
		i = f
		goto d
	}
	if q <= 0 {
		h = e
		d = k
		i = f
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if e == L {
		goto l
	}
m:
	O = m.G0
	v = 16
	b = O - v
	m.G0 = b
	P = m.G0
	g = P - v
	m.G0 = g
	if b != 0 {
		goto n
	}
o:
	m.G0 = g + 16
	ah = *(*int64)(unsafe.Add(a, uint32(b)))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+8))
	m.G0 = b + 16
	S = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	h = T
	d = base.I64_extend_i32_u(q)*1000000 + (ai + ah*1000000)
	i = S
d:
	switch o - 1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 1
	p = 0
c:
	m.G0 = n + 16
	return p
j:
	I = Fn27046(m, t, n+12, l0, 8437213)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)+12))
	q = K
	goto k
a:
	return 0
l:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if N == f {
		h = e
		d = k
		i = f
		goto d
	}
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	Q = Fn27713(m, 0, 1000, g+8)
	a = m.M
	D = *(*int64)(unsafe.Add(a, uint32(g)+8))
	E = 1000000000
	F = base.I64_div_u_s(D, E)
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	R = base.I32_div_u_s(base.I32_wrap_i64(D-F*E), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(R)
	goto o
g:
	if y == 1 {
		goto s
	}
t:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if X == 1 {
		goto u
	}
	af = Fn27045(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	o = af
	e = h
	k = d
	f = i
	goto f
r:
	p = 1
	goto c
p:
	x = Fn27164(m, 1, 0, l0, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if x != -1 {
		y = x
		goto g
	}
	goto e
q:
	w = Fn27164(m, 0, 1, l0, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if w == -1 {
		goto e
	}
	y = w
	goto g
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 8
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+524)) = uint8(W)
	goto t
u:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if Y != 4 {
		goto v
	}
	r = Fn27159(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if r == 0 {
		j = 1
		goto b
	}
	if 0 <= r {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, _consts[13]))
	if ac == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 1
	j = 0
b:
	o = j
	e = h
	k = d
	f = i
	goto f
v:
	Z = Fn27045(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	j = Z
	goto b
h:
	if 0 < r {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 0
	c = l0 + 724
	if c != 0 {
		goto x
	}
i:
	j = 3
	goto b
w:
	Fn27161(m, l0, 8596157, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 1
	j = 0
	goto b
x:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z != 24330144 {
		goto y
	}
	B = 256
	s = Fn27977(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s == 0 {
		goto z
	}
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ae)
	C = B
A:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	goto i
y:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(A)
	goto i
z:
	*(*int32)(unsafe.Add(a, uint32(c))) = 24330144
	C = 0
	goto A
}
func Fn27078(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aK, c, aL, aM, aN, V, b, e, D, f, W, X, Y, aO, Z, aa int32
	var aP, ab, n, aQ, ac, E, aR, ad, u, aS, aT, r, d, aU, v, o int32
	var aV, ae, af, F, ag, ah, G, ai, aj, H, ak, g, p, w, al, am int32
	var an, I, ao, ap, J, x, aq, K, y, z, L, ar, as, at, au, aW int32
	var N, O, av, aw, ax, aX, ay, az, aY, A, aZ, a0, P, h, a1, a2 int32
	var a3, a4, Q, R, aA, aB, aC, a5, aD, aE, a6, B, a7, a8, S, i int32
	var a9, ba, bb, bc, T, j, s, aF, aG, bd, aH, q, be, aI, U, bf int32
	var aJ, C, bg, bh, t, k, bi, bj, bk, bl, bm, bn int32
	var l, bo, bp int64
	_, _ = aM, bi
	aK = m.G0
	c = aK - 1040
	m.G0 = c
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aL == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	aM = Fn27308(m, c+16, 1024, l1, l2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1039)) = uint8(V)
	b = Fn27977(m, 160)
	a = m.M
	if b == V {
		goto h
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = l
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+133)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 687194767360
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	bo = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bp
	D = Fn27955(m, c+16)
	a = m.M
	f = D + 6
	if b == e {
		r = e
		goto c
	}
	if f == 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+148))
	X = base.I32_rem_s(W, int32(8))
	if X == 0 {
		goto n
	}
	Y = 8 - X
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Y + W
	aO = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aO - Y
n:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if uint32(f) <= uint32(Z) {
		goto o
	}
	if 1024 <= uint32(f) {
		goto p
	}
	u = Fn27977(m, 2048)
	a = m.M
	if u == 0 {
		r = e
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = u
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aT + 2048
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 2040 - f
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = D + 14
	r = 8 + u
c:
	d = r
d:
	if d != 0 {
		goto q
	}
r:
	N = 12
	O = 0
	if b == O {
		P = O
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aw = base.I32_rem_s(av, int32(8))
	if aw == 0 {
		goto s
	}
	ax = 8 - aw
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ax + av
	aX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aX - ax
s:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if uint32(N) <= uint32(ay) {
		goto t
	}
	A = Fn27977(m, 2048)
	a = m.M
	if A == 0 {
		P = O
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = A
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a0 + 2048
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 2028
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 20
	P = 8 + A
i:
	h = P
u:
	if h != 0 {
		goto v
	}
w:
	Q = 12
	R = 0
	if b == R {
		S = R
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aB = base.I32_rem_s(aA, int32(8))
	if aB == 0 {
		goto x
	}
	aC = 8 - aB
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aC + aA
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a5 - aC
x:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if uint32(Q) <= uint32(aD) {
		goto y
	}
	B = Fn27977(m, 2048)
	a = m.M
	if B == 0 {
		S = R
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = B
	*(*int32)(unsafe.Add(a, uint32(B))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a8 + 2048
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 2028
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 20
	S = 8 + B
j:
	i = S
z:
	if i != 0 {
		goto A
	}
B:
	T = Fn27955(m, c+16)
	a = m.M
	j = T + 2
	s = 0
	if b == s {
		t = s
		goto e
	}
	if j == 0 {
		goto C
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if uint32(j) <= uint32(aF) {
		goto D
	}
	if 1024 <= uint32(j) {
		goto E
	}
	C = Fn27977(m, 2048)
	a = m.M
	if C == 0 {
		t = s
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = C
	*(*int32)(unsafe.Add(a, uint32(C))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bh + 2048
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 2044 - j
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = T + 6
	t = 4 + C
e:
	k = t
f:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = k
	if k != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = 9301590
k:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+100))
	m.T0[bl].(func(*base.Module, int32, int32))(m, bk, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	Fn27076(m, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
h:
	m.G0 = c + 1040
	return
b:
	return
m:
	d = b + 140
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Z - f
	aa = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aa + f
	aP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	d = aa + aP
	goto d
p:
	if 4294967287 < uint32(f) {
		r = e
		goto c
	}
	ab = D + 14
	n = Fn27977(m, ab)
	a = m.M
	if n == 0 {
		r = e
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aQ + ab
	ac = n + 8
	E = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if E == 0 {
		ad = 0
		*(*int32)(unsafe.Add(a, uint32(b)+152)) = ad
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
		*(*int32)(unsafe.Add(a, uint32(n))) = ad
		d = ac
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	*(*int32)(unsafe.Add(a, uint32(E))) = n
	d = ac
	goto d
q:
	aU = 77
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(aU)
	v = d + 5
	o = c + 16
	if (o^v)&3 != 0 {
		goto G
	}
	if o&3 == 0 {
		g = o
		p = v
		goto g
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(ae)
	if ae == 0 {
		goto a
	}
	af = d + 6
	F = c + 17
	if F&3 == 0 {
		goto H
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(ag)
	if ag == 0 {
		goto a
	}
	ah = d + 7
	G = c + 18
	if G&3 == 0 {
		goto I
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(ai)
	if ai == 0 {
		goto a
	}
	aj = d + 8
	H = c + 19
	if H&3 == 0 {
		goto J
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(ak)
	if ak == 0 {
		goto a
	}
	g = c + 20
	p = d + 9
g:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	al = -2139062144
	if (16843008-w|w)&al != al {
		K = g
		y = w
		z = p
		goto l
	}
	am = g
	an = w
	I = p
K:
	*(*int32)(unsafe.Add(a, uint32(I))) = an
	ao = 4
	ap = I + ao
	J = am + ao
	x = *(*int32)(unsafe.Add(a, uint32(J)))
	aq = -2139062144
	if (16843008-x|x)&aq == aq {
		am = J
		an = x
		I = ap
		goto K
	}
	K = J
	y = x
	z = ap
l:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(y)
	if y&255 == 0 {
		goto a
	}
	L = K + 1
	ar = z
L:
	as = 1
	at = ar + as
	au = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(au)
	if au != 0 {
		L = L + as
		ar = at
		goto L
	}
a:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	goto r
G:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	K = o
	y = aV
	z = v
	goto l
H:
	g = F
	p = af
	goto g
I:
	g = G
	p = ah
	goto g
J:
	g = H
	p = aj
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ay - N
	az = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = az + N
	aY = *(*int32)(unsafe.Add(a, uint32(b)+144))
	h = az + aY
	goto u
v:
	a1 = 83
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(a1)
	a2 = *(*int32)(unsafe.Add(a, _consts[207]))
	*(*int32)(unsafe.Add(a, uint32(h)+5)) = a2
	a3 = *(*int32)(unsafe.Add(a, _consts[208]))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aD - Q
	aE = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aE + Q
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	i = aE + a6
	goto z
A:
	a9 = 86
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(a9)
	ba = *(*int32)(unsafe.Add(a, _consts[207]))
	*(*int32)(unsafe.Add(a, uint32(i)+5)) = ba
	bb = *(*int32)(unsafe.Add(a, _consts[208]))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	goto B
C:
	k = b + 140
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aF - j
	aG = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aG + j
	bd = *(*int32)(unsafe.Add(a, uint32(b)+144))
	k = aG + bd
	goto f
E:
	if 4294967287 < uint32(j) {
		t = s
		goto e
	}
	aH = T + 10
	q = Fn27977(m, aH)
	a = m.M
	if q == 0 {
		t = s
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = be + aH
	aI = q + 8
	U = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if U == 0 {
		aJ = 0
		*(*int32)(unsafe.Add(a, uint32(b)+152)) = aJ
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = q
		*(*int32)(unsafe.Add(a, uint32(q))) = aJ
		k = aI
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bf
	*(*int32)(unsafe.Add(a, uint32(U))) = q
	k = aI
	goto f
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 16
	bi = Fn27315(m, k, 9313814, c)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	goto k
	goto k
}
func Fn27357(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var eo, b, bD, ep, bE, cP, cQ, F, bF, cR, a1, a2, a3, a4, a5, a6 int32
	var a7, e, c, cS, cT, cU, cV, cW, cX, cY, cZ, c0, cv, cw, cx, cy int32
	var cz, cA, cB, c1, c2, c3, c4, c5, c6, c7, c8, G, bG, c9, a8, a9 int32
	var ba, bb, bc, bd, be, f, d, da, db, dc, dd, de, df, dg, dh, di int32
	var cC, cD, cE, cF, cG, cH, cI, dj, dk, dl, dm, dn, do, dp, bH, dq int32
	var eq, bf, aX, er, bI, es, et, eu, dr, ev, bg, aY, ew, bJ, ex, ey int32
	var ez, ds int32
	var aI, dt, du, dv, dw, dx, dy, dz, eA, eB, eC, eD, eE, eF, eG, eH int64
	var eI, eJ, eK, aJ, g, h, i, bK, cJ, dA, eL, ag, ah, j, k, l int64
	var cK, bh, H, eM, eN, dB, ai, I, eO, eP, dC, aj, J, eQ, eR, dD int64
	var ak, K, eS, eT, dE, L, al, eU, eV, dF, N, am, eW, eX, dG, O int64
	var an, eY, eZ, dH, P, ao, e0, e1, dI, Q, ap, e2, e3, dJ, R, aq int64
	var e4, e5, dK, S, ar, e6, e7, dL, T, as, e8, e9, dM, at, aK, fa int64
	var fb, dN, aT, aZ, fc, fd, dO, bi, bj, fe, ff, dP, dQ, fg, dR, bL int64
	var n, o, p, bM, q, r, s, aL, bN, aU, bO, bk, bP, bQ, bl, bR int64
	var bS, bm, bT, bU, bn, bV, bW, bo, bX, bY, bp, bq, bZ, cL, br, fh int64
	var b0, fi, b1, fj, b2, fk, b3, fl, fm, fn, fo, fp, fq, fr, fs, ft int64
	var fu, fv, fw, fx, fy, fz, fA, aM, b4, b5, b6, b7, b8, b9, ca, aN int64
	var aO, dS, dT, dU, dV, dW, dX, dY, fB, fC, fD, fE, fF, fG, fH, fI int64
	var fJ, fK, fL, aP, t, u, v, cb, cM, dZ, fM, au, av, w, x, y int64
	var cN, bs, U, fN, fO, d0, aw, V, fP, fQ, d1, ax, W, fR, fS, d2 int64
	var ay, X, fT, fU, d3, Y, az, fV, fW, d4, Z, aA, fX, fY, d5, aa int64
	var aB, fZ, f0, d6, ab, aC, f1, f2, d7, ac, aD, f3, f4, d8, ad, aE int64
	var f5, f6, d9, ae, aF, f7, f8, ea, af, aG, f9, ga, eb, aH, aQ, gb int64
	var gc, ec, aV, a0, gd, ge, ed, bt, bu, gf, gg, ee, ef, gh, eg, cc int64
	var z, A, B, cd, C, D, E, aR, ce, aW, cf, bv, cg, ch, bw, ci int64
	var cj, bx, ck, cl, by, cm, cn, bz, co, cp, bA, bB, cq, cO, bC, gi int64
	var cr, gj, cs, gk, ct, gl, cu, gm, gn, gp, gq, gr, gs, gt, gu, gv int64
	var gw, gx, gy, gz, gA, gB, gC, aS, eh, ei, ej, ek, el, em, en int64
	eo = m.G0
	b = eo - 704
	m.G0 = b
	bD = l0 + 80
	ep = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	bE = int32(uint32(ep)>>3) & 127
	cP = bD + bE
	if 112 <= uint32(bE) {
		cQ = 128 - bE
		if cQ != 0 {
			base.MemoryCopy(m, cP, int32(24422448), cQ)
		} else {
		}
		F = b + 640
		bF = 0
		for {
			aI = *(*int64)(unsafe.Add(a, uint32(bD+bF)))
			dt = 56
			du = 65280
			dv = 40
			dw = 16711680
			dx = 24
			dy = 4278190080
			dz = 8
			*(*int64)(unsafe.Add(a, uint32(b+bF))) = aI<<(uint(dt)%64) | aI&du<<(uint(dv)%64) | (aI&dw<<(uint(dx)%64) | aI&dy<<(uint(dz)%64)) | (int64(uint64(aI)>>(uint(dz)%64))&dy | int64(uint64(aI)>>(uint(dx)%64))&dw | (int64(uint64(aI)>>(uint(dv)%64))&du | int64(uint64(aI)>>(uint(dt)%64))))
			cR = bF + 8
			if cR != 128 {
				bF = cR
				continue
			}
			break
			break
		}
		eA = *(*int64)(unsafe.Add(a, uint32(l0)+56))
		*(*int64)(unsafe.Add(a, uint32(F)+56)) = eA
		eB = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		*(*int64)(unsafe.Add(a, uint32(F)+48)) = eB
		eC = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		*(*int64)(unsafe.Add(a, uint32(F)+40)) = eC
		eD = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		*(*int64)(unsafe.Add(a, uint32(F)+32)) = eD
		eE = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		*(*int64)(unsafe.Add(a, uint32(F)+24)) = eE
		eF = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		*(*int64)(unsafe.Add(a, uint32(F)+16)) = eF
		eG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = eG
		eH = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(F))) = eH
		a1 = b + 680
		a2 = b + 688
		a3 = b + 672
		a4 = b + 696
		a5 = b + 664
		a6 = b + 648
		a7 = b + 656
		e = -512
		for {
			eI = *(*int64)(unsafe.Add(a, uint32(a4)))
			eJ = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[209])))
			c = b + e
			cS = c + 512
			eK = *(*int64)(unsafe.Add(a, uint32(cS)))
			aJ = *(*int64)(unsafe.Add(a, uint32(a3)))
			g = 50
			h = 46
			i = 23
			bK = *(*int64)(unsafe.Add(a, uint32(a1)))
			cJ = *(*int64)(unsafe.Add(a, uint32(a2)))
			dA = eI + (eJ + (eK + (base.I64_rotl(aJ, g) ^ base.I64_rotl(aJ, h) ^ base.I64_rotl(aJ, i))) + (aJ&(bK^cJ) ^ cJ))
			eL = *(*int64)(unsafe.Add(a, uint32(a5)))
			ag = dA + eL
			*(*int64)(unsafe.Add(a, uint32(a5))) = ag
			ah = *(*int64)(unsafe.Add(a, uint32(F)))
			j = 36
			k = 30
			l = 25
			cK = *(*int64)(unsafe.Add(a, uint32(a7)))
			bh = *(*int64)(unsafe.Add(a, uint32(a6)))
			H = base.I64_rotl(ah, j) ^ base.I64_rotl(ah, k) ^ base.I64_rotl(ah, l) + dA + ((cK|bh)&ah | cK&bh)
			*(*int64)(unsafe.Add(a, uint32(a4))) = H
			eM = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[210])))
			cT = c + 520
			eN = *(*int64)(unsafe.Add(a, uint32(cT)))
			dB = eM + (eN + (cJ + (bK ^ ag&(bK^aJ)) + (base.I64_rotl(ag, g) ^ base.I64_rotl(ag, h) ^ base.I64_rotl(ag, i))))
			ai = cK + dB
			*(*int64)(unsafe.Add(a, uint32(a7))) = ai
			I = H&(ah|bh) | ah&bh + dB + (base.I64_rotl(H, j) ^ base.I64_rotl(H, k) ^ base.I64_rotl(H, l))
			*(*int64)(unsafe.Add(a, uint32(a2))) = I
			eO = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[211])))
			cU = c + 528
			eP = *(*int64)(unsafe.Add(a, uint32(cU)))
			dC = eO + (bK + eP) + (aJ ^ ai&(ag^aJ)) + (base.I64_rotl(ai, g) ^ base.I64_rotl(ai, h) ^ base.I64_rotl(ai, i))
			aj = bh + dC
			*(*int64)(unsafe.Add(a, uint32(a6))) = aj
			J = I&(ah|H) | ah&H + (base.I64_rotl(I, j) ^ base.I64_rotl(I, k) ^ base.I64_rotl(I, l)) + dC
			*(*int64)(unsafe.Add(a, uint32(a1))) = J
			eQ = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[212])))
			cV = c + 536
			eR = *(*int64)(unsafe.Add(a, uint32(cV)))
			dD = eQ + (aJ + eR) + (aj&(ag^ai) ^ ag) + (base.I64_rotl(aj, g) ^ base.I64_rotl(aj, h) ^ base.I64_rotl(aj, i))
			ak = ah + dD
			*(*int64)(unsafe.Add(a, uint32(F))) = ak
			K = J&(H|I) | H&I + (base.I64_rotl(J, j) ^ base.I64_rotl(J, k) ^ base.I64_rotl(J, l)) + dD
			*(*int64)(unsafe.Add(a, uint32(a3))) = K
			eS = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[213])))
			cW = c + 544
			eT = *(*int64)(unsafe.Add(a, uint32(cW)))
			dE = eS + (eT + ag) + (ak&(ai^aj) ^ ai) + (base.I64_rotl(ak, g) ^ base.I64_rotl(ak, h) ^ base.I64_rotl(ak, i))
			L = dE + (K&(J|I) | J&I + (base.I64_rotl(K, j) ^ base.I64_rotl(K, k) ^ base.I64_rotl(K, l)))
			*(*int64)(unsafe.Add(a, uint32(a5))) = L
			al = H + dE
			*(*int64)(unsafe.Add(a, uint32(a4))) = al
			eU = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[214])))
			cX = c + 552
			eV = *(*int64)(unsafe.Add(a, uint32(cX)))
			dF = eU + (eV + ai) + (al&(aj^ak) ^ aj) + (base.I64_rotl(al, g) ^ base.I64_rotl(al, h) ^ base.I64_rotl(al, i))
			N = dF + (L&(K|J) | K&J + (base.I64_rotl(L, j) ^ base.I64_rotl(L, k) ^ base.I64_rotl(L, l)))
			*(*int64)(unsafe.Add(a, uint32(a7))) = N
			am = dF + I
			*(*int64)(unsafe.Add(a, uint32(a2))) = am
			eW = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[215])))
			cY = c + 560
			eX = *(*int64)(unsafe.Add(a, uint32(cY)))
			dG = eW + (eX + aj) + (am&(ak^al) ^ ak) + (base.I64_rotl(am, g) ^ base.I64_rotl(am, h) ^ base.I64_rotl(am, i))
			O = dG + (N&(K|L) | K&L + (base.I64_rotl(N, j) ^ base.I64_rotl(N, k) ^ base.I64_rotl(N, l)))
			*(*int64)(unsafe.Add(a, uint32(a6))) = O
			an = J + dG
			*(*int64)(unsafe.Add(a, uint32(a1))) = an
			eY = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[216])))
			cZ = c + 568
			eZ = *(*int64)(unsafe.Add(a, uint32(cZ)))
			dH = eY + (eZ + ak) + (an&(am^al) ^ al) + (base.I64_rotl(an, g) ^ base.I64_rotl(an, h) ^ base.I64_rotl(an, i))
			P = dH + (O&(N|L) | N&L + (base.I64_rotl(O, j) ^ base.I64_rotl(O, k) ^ base.I64_rotl(O, l)))
			*(*int64)(unsafe.Add(a, uint32(F))) = P
			ao = K + dH
			*(*int64)(unsafe.Add(a, uint32(a3))) = ao
			e0 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[217])))
			c0 = c + 576
			e1 = *(*int64)(unsafe.Add(a, uint32(c0)))
			dI = e0 + (e1 + al) + (ao&(am^an) ^ am) + (base.I64_rotl(ao, g) ^ base.I64_rotl(ao, h) ^ base.I64_rotl(ao, i))
			Q = dI + (P&(N|O) | N&O + (base.I64_rotl(P, j) ^ base.I64_rotl(P, k) ^ base.I64_rotl(P, l)))
			*(*int64)(unsafe.Add(a, uint32(a4))) = Q
			ap = L + dI
			*(*int64)(unsafe.Add(a, uint32(a5))) = ap
			e2 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[218])))
			cv = c + 584
			e3 = *(*int64)(unsafe.Add(a, uint32(cv)))
			dJ = e2 + (e3 + am) + (ap&(an^ao) ^ an) + (base.I64_rotl(ap, g) ^ base.I64_rotl(ap, h) ^ base.I64_rotl(ap, i))
			R = dJ + (Q&(P|O) | P&O + (base.I64_rotl(Q, j) ^ base.I64_rotl(Q, k) ^ base.I64_rotl(Q, l)))
			*(*int64)(unsafe.Add(a, uint32(a2))) = R
			aq = N + dJ
			*(*int64)(unsafe.Add(a, uint32(a7))) = aq
			e4 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[219])))
			cw = c + 592
			e5 = *(*int64)(unsafe.Add(a, uint32(cw)))
			dK = e4 + (an + e5) + (aq&(ao^ap) ^ ao) + (base.I64_rotl(aq, g) ^ base.I64_rotl(aq, h) ^ base.I64_rotl(aq, i))
			S = dK + (R&(Q|P) | Q&P + (base.I64_rotl(R, j) ^ base.I64_rotl(R, k) ^ base.I64_rotl(R, l)))
			*(*int64)(unsafe.Add(a, uint32(a1))) = S
			ar = dK + O
			*(*int64)(unsafe.Add(a, uint32(a6))) = ar
			e6 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[220])))
			cx = c + 600
			e7 = *(*int64)(unsafe.Add(a, uint32(cx)))
			dL = e6 + e7 + ao + (ar&(aq^ap) ^ ap) + (base.I64_rotl(ar, g) ^ base.I64_rotl(ar, h) ^ base.I64_rotl(ar, i))
			T = dL + (S&(Q|R) | Q&R + (base.I64_rotl(S, j) ^ base.I64_rotl(S, k) ^ base.I64_rotl(S, l)))
			*(*int64)(unsafe.Add(a, uint32(a3))) = T
			as = P + dL
			*(*int64)(unsafe.Add(a, uint32(F))) = as
			e8 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
			cy = c + 608
			e9 = *(*int64)(unsafe.Add(a, uint32(cy)))
			dM = e8 + e9 + ap + (as&(aq^ar) ^ aq) + (base.I64_rotl(as, g) ^ base.I64_rotl(as, h) ^ base.I64_rotl(as, i))
			at = dM + (T&(S|R) | S&R + (base.I64_rotl(T, j) ^ base.I64_rotl(T, k) ^ base.I64_rotl(T, l)))
			*(*int64)(unsafe.Add(a, uint32(a5))) = at
			aK = Q + dM
			*(*int64)(unsafe.Add(a, uint32(a4))) = aK
			fa = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[222])))
			cz = c + 616
			fb = *(*int64)(unsafe.Add(a, uint32(cz)))
			dN = fa + fb + aq + (aK&(as^ar) ^ ar) + (base.I64_rotl(aK, g) ^ base.I64_rotl(aK, h) ^ base.I64_rotl(aK, i))
			aT = dN + (at&(S|T) | S&T + (base.I64_rotl(at, j) ^ base.I64_rotl(at, k) ^ base.I64_rotl(at, l)))
			*(*int64)(unsafe.Add(a, uint32(a7))) = aT
			aZ = R + dN
			*(*int64)(unsafe.Add(a, uint32(a2))) = aZ
			fc = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[223])))
			cA = c + 624
			fd = *(*int64)(unsafe.Add(a, uint32(cA)))
			dO = fc + fd + ar + (aZ&(aK^as) ^ as) + (base.I64_rotl(aZ, g) ^ base.I64_rotl(aZ, h) ^ base.I64_rotl(aZ, i))
			bi = dO + (aT&(T|at) | T&at + (base.I64_rotl(aT, j) ^ base.I64_rotl(aT, k) ^ base.I64_rotl(aT, l)))
			*(*int64)(unsafe.Add(a, uint32(a6))) = bi
			bj = S + dO
			*(*int64)(unsafe.Add(a, uint32(a1))) = bj
			fe = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[224])))
			cB = c + 632
			ff = *(*int64)(unsafe.Add(a, uint32(cB)))
			dP = fe + ff + as + (bj&(aK^aZ) ^ aK) + (base.I64_rotl(bj, g) ^ base.I64_rotl(bj, h) ^ base.I64_rotl(bj, i))
			dQ = dP + (bi&(aT|at) | aT&at + (base.I64_rotl(bi, j) ^ base.I64_rotl(bi, k) ^ base.I64_rotl(bi, l)))
			*(*int64)(unsafe.Add(a, uint32(F))) = dQ
			*(*int64)(unsafe.Add(a, uint32(a3))) = dP + T
			if e != 0 {
				fg = *(*int64)(unsafe.Add(a, uint32(cS)))
				dR = *(*int64)(unsafe.Add(a, uint32(cv)))
				bL = *(*int64)(unsafe.Add(a, uint32(cA)))
				n = 45
				o = 3
				p = 6
				bM = *(*int64)(unsafe.Add(a, uint32(cT)))
				q = 63
				r = 56
				s = 7
				aL = fg + (dR + (base.I64_rotl(bL, n) ^ base.I64_rotl(bL, o) ^ int64(uint64(bL)>>(uint(p)%64)))) + (base.I64_rotl(bM, q) ^ base.I64_rotl(bM, r) ^ int64(uint64(bM)>>(uint(s)%64)))
				*(*int64)(unsafe.Add(a, uint32(c+640))) = aL
				bN = *(*int64)(unsafe.Add(a, uint32(cw)))
				aU = *(*int64)(unsafe.Add(a, uint32(cB)))
				bO = *(*int64)(unsafe.Add(a, uint32(cU)))
				bk = bM + bN + (base.I64_rotl(aU, n) ^ base.I64_rotl(aU, o) ^ int64(uint64(aU)>>(uint(p)%64))) + (base.I64_rotl(bO, q) ^ base.I64_rotl(bO, r) ^ int64(uint64(bO)>>(uint(s)%64)))
				*(*int64)(unsafe.Add(a, uint32(c+648))) = bk
				bP = *(*int64)(unsafe.Add(a, uint32(cx)))
				bQ = *(*int64)(unsafe.Add(a, uint32(cV)))
				bl = bO + (bP + (base.I64_rotl(aL, n) ^ base.I64_rotl(aL, o) ^ int64(uint64(aL)>>(uint(p)%64)))) + (base.I64_rotl(bQ, q) ^ base.I64_rotl(bQ, r) ^ int64(uint64(bQ)>>(uint(s)%64)))
				*(*int64)(unsafe.Add(a, uint32(c+656))) = bl
				bR = *(*int64)(unsafe.Add(a, uint32(cy)))
				bS = *(*int64)(unsafe.Add(a, uint32(cW)))
				bm = bQ + (bR + (base.I64_rotl(bk, n) ^ base.I64_rotl(bk, o) ^ int64(uint64(bk)>>(uint(p)%64)))) + (base.I64_rotl(bS, q) ^ base.I64_rotl(bS, r) ^ int64(uint64(bS)>>(uint(s)%64)))
				*(*int64)(unsafe.Add(a, uint32(c+664))) = bm
				bT = *(*int64)(unsafe.Add(a, uint32(cz)))
				bU = *(*int64)(unsafe.Add(a, uint32(cX)))
				bn = bS + (bT + (base.I64_rotl(bl, n) ^ base.I64_rotl(bl, o) ^ int64(uint64(bl)>>(uint(p)%64)))) + (base.I64_rotl(bU, q) ^ base.I64_rotl(bU, r) ^ int64(uint64(bU)>>(uint(s)%64)))
				*(*int64)(unsafe.Add(a, uint32(c+672))) = bn
				bV = *(*int64)(unsafe.Add(a, uint32(cA)))
				bW = *(*int64)(unsafe.Add(a, uint32(cY)))
				bo = bU + (bV + (base.I64_rotl(bm, n) ^ base.I64_rotl(bm, o) ^ int64(uint64(bm)>>(uint(p)%64)))) + (base.I64_rotl(bW, q) ^ base.I64_rotl(bW, r) ^ int64(uint64(bW)>>(uint(s)%64)))
				*(*int64)(unsafe.Add(a, uint32(c+680))) = bo
				bX = *(*int64)(unsafe.Add(a, uint32(cZ)))
				bY = *(*int64)(unsafe.Add(a, uint32(c0)))
				bp = bX + aL + (base.I64_rotl(bo, n) ^ base.I64_rotl(bo, o) ^ int64(uint64(bo)>>(uint(p)%64))) + (base.I64_rotl(bY, q) ^ base.I64_rotl(bY, r) ^ int64(uint64(bY)>>(uint(s)%64)))
				*(*int64)(unsafe.Add(a, uint32(c+696))) = bp
				bq = bW + (aU + (base.I64_rotl(bn, n) ^ base.I64_rotl(bn, o) ^ int64(uint64(bn)>>(uint(p)%64)))) + (base.I64_rotl(bX, q) ^ base.I64_rotl(bX, r) ^ int64(uint64(bX)>>(uint(s)%64)))
				*(*int64)(unsafe.Add(a, uint32(c+688))) = bq
				bZ = dR + (base.I64_rotl(bN, q) ^ base.I64_rotl(bN, r) ^ int64(uint64(bN)>>(uint(s)%64))) + bl + (base.I64_rotl(bp, n) ^ base.I64_rotl(bp, o) ^ int64(uint64(bp)>>(uint(p)%64)))
				*(*int64)(unsafe.Add(a, uint32(c+712))) = bZ
				cL = *(*int64)(unsafe.Add(a, uint32(cv)))
				br = bk + bY + (base.I64_rotl(bq, n) ^ base.I64_rotl(bq, o) ^ int64(uint64(bq)>>(uint(p)%64))) + (base.I64_rotl(cL, q) ^ base.I64_rotl(cL, r) ^ int64(uint64(cL)>>(uint(s)%64)))
				*(*int64)(unsafe.Add(a, uint32(c+704))) = br
				fh = *(*int64)(unsafe.Add(a, uint32(cx)))
				b0 = fh + (bn + (base.I64_rotl(bR, q) ^ base.I64_rotl(bR, r) ^ int64(uint64(bR)>>(uint(s)%64)))) + (base.I64_rotl(bZ, n) ^ base.I64_rotl(bZ, o) ^ int64(uint64(bZ)>>(uint(p)%64)))
				*(*int64)(unsafe.Add(a, uint32(c+728))) = b0
				fi = *(*int64)(unsafe.Add(a, uint32(cw)))
				b1 = fi + (bm + (base.I64_rotl(bP, q) ^ base.I64_rotl(bP, r) ^ int64(uint64(bP)>>(uint(s)%64)))) + (base.I64_rotl(br, n) ^ base.I64_rotl(br, o) ^ int64(uint64(br)>>(uint(p)%64)))
				*(*int64)(unsafe.Add(a, uint32(c+720))) = b1
				fj = *(*int64)(unsafe.Add(a, uint32(cy)))
				b2 = fj + (bo + (base.I64_rotl(bT, q) ^ base.I64_rotl(bT, r) ^ int64(uint64(bT)>>(uint(s)%64)))) + (base.I64_rotl(b1, n) ^ base.I64_rotl(b1, o) ^ int64(uint64(b1)>>(uint(p)%64)))
				*(*int64)(unsafe.Add(a, uint32(c+736))) = b2
				fk = *(*int64)(unsafe.Add(a, uint32(cz)))
				b3 = fk + (bq + (base.I64_rotl(bV, q) ^ base.I64_rotl(bV, r) ^ int64(uint64(bV)>>(uint(s)%64)))) + (base.I64_rotl(b0, n) ^ base.I64_rotl(b0, o) ^ int64(uint64(b0)>>(uint(p)%64)))
				*(*int64)(unsafe.Add(a, uint32(c+744))) = b3
				*(*int64)(unsafe.Add(a, uint32(c+752))) = bL + (base.I64_rotl(aU, q) ^ base.I64_rotl(aU, r) ^ int64(uint64(aU)>>(uint(s)%64))) + bp + (base.I64_rotl(b2, n) ^ base.I64_rotl(b2, o) ^ int64(uint64(b2)>>(uint(p)%64)))
				fl = *(*int64)(unsafe.Add(a, uint32(cB)))
				*(*int64)(unsafe.Add(a, uint32(c+760))) = fl + (br + (base.I64_rotl(aL, q) ^ base.I64_rotl(aL, r) ^ int64(uint64(aL)>>(uint(s)%64)))) + (base.I64_rotl(b3, n) ^ base.I64_rotl(b3, o) ^ int64(uint64(b3)>>(uint(p)%64)))
				e = e + 128
				continue
			}
			break
			break
		}
		fm = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = fm + dQ
		c1 = l0 + 8
		fn = *(*int64)(unsafe.Add(a, uint32(c1)))
		fo = *(*int64)(unsafe.Add(a, uint32(b+648)))
		*(*int64)(unsafe.Add(a, uint32(c1))) = fn + fo
		c2 = l0 + 16
		fp = *(*int64)(unsafe.Add(a, uint32(c2)))
		fq = *(*int64)(unsafe.Add(a, uint32(b+656)))
		*(*int64)(unsafe.Add(a, uint32(c2))) = fp + fq
		c3 = l0 + 24
		fr = *(*int64)(unsafe.Add(a, uint32(c3)))
		fs = *(*int64)(unsafe.Add(a, uint32(b+664)))
		*(*int64)(unsafe.Add(a, uint32(c3))) = fr + fs
		c4 = l0 + 32
		ft = *(*int64)(unsafe.Add(a, uint32(c4)))
		fu = *(*int64)(unsafe.Add(a, uint32(b+672)))
		*(*int64)(unsafe.Add(a, uint32(c4))) = ft + fu
		c5 = l0 + 40
		fv = *(*int64)(unsafe.Add(a, uint32(c5)))
		fw = *(*int64)(unsafe.Add(a, uint32(b+680)))
		*(*int64)(unsafe.Add(a, uint32(c5))) = fv + fw
		c6 = l0 + 48
		fx = *(*int64)(unsafe.Add(a, uint32(c6)))
		fy = *(*int64)(unsafe.Add(a, uint32(b+688)))
		*(*int64)(unsafe.Add(a, uint32(c6))) = fx + fy
		c7 = l0 + 56
		fz = *(*int64)(unsafe.Add(a, uint32(c7)))
		fA = *(*int64)(unsafe.Add(a, uint32(b+696)))
		*(*int64)(unsafe.Add(a, uint32(c7))) = fz + fA
		base.MemoryFill(m, bD, int32(0), int32(112))
	} else {
		c8 = 112 - bE
		if c8 == 0 {
		} else {
			base.MemoryCopy(m, cP, int32(24422448), c8)
		}
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l0 - -64)))
	b4 = 56
	b5 = 65280
	b6 = 40
	b7 = 16711680
	b8 = 24
	b9 = 4278190080
	ca = 8
	*(*int64)(unsafe.Add(a, uint32(l0+192))) = aM<<(uint(b4)%64) | aM&b5<<(uint(b6)%64) | (aM&b7<<(uint(b8)%64) | aM&b9<<(uint(ca)%64)) | (int64(uint64(aM)>>(uint(ca)%64))&b9 | int64(uint64(aM)>>(uint(b8)%64))&b7 | (int64(uint64(aM)>>(uint(b6)%64))&b5 | int64(uint64(aM)>>(uint(b4)%64))))
	aN = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	*(*int64)(unsafe.Add(a, uint32(l0+200))) = aN<<(uint(b4)%64) | aN&b5<<(uint(b6)%64) | (aN&b7<<(uint(b8)%64) | aN&b9<<(uint(ca)%64)) | (int64(uint64(aN)>>(uint(ca)%64))&b9 | int64(uint64(aN)>>(uint(b8)%64))&b7 | (int64(uint64(aN)>>(uint(b6)%64))&b5 | int64(uint64(aN)>>(uint(b4)%64))))
	G = b + 640
	bG = 0
	for {
		aO = *(*int64)(unsafe.Add(a, uint32(bD+bG)))
		dS = 56
		dT = 65280
		dU = 40
		dV = 16711680
		dW = 24
		dX = 4278190080
		dY = 8
		*(*int64)(unsafe.Add(a, uint32(b+bG))) = aO<<(uint(dS)%64) | aO&dT<<(uint(dU)%64) | (aO&dV<<(uint(dW)%64) | aO&dX<<(uint(dY)%64)) | (int64(uint64(aO)>>(uint(dY)%64))&dX | int64(uint64(aO)>>(uint(dW)%64))&dV | (int64(uint64(aO)>>(uint(dU)%64))&dT | int64(uint64(aO)>>(uint(dS)%64))))
		c9 = bG + 8
		if c9 != 128 {
			bG = c9
			continue
		}
		break
		break
	}
	fB = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(G)+56)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(G)+48)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(G)+40)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(G))) = fI
	a8 = b + 680
	a9 = b + 688
	ba = b + 672
	bb = b + 696
	bc = b + 664
	bd = b + 648
	be = b + 656
	f = -512
	for {
		fJ = *(*int64)(unsafe.Add(a, uint32(bb)))
		fK = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[209])))
		d = b + f
		da = d + 512
		fL = *(*int64)(unsafe.Add(a, uint32(da)))
		aP = *(*int64)(unsafe.Add(a, uint32(ba)))
		t = 50
		u = 46
		v = 23
		cb = *(*int64)(unsafe.Add(a, uint32(a8)))
		cM = *(*int64)(unsafe.Add(a, uint32(a9)))
		dZ = fJ + (fK + (fL + (base.I64_rotl(aP, t) ^ base.I64_rotl(aP, u) ^ base.I64_rotl(aP, v))) + (aP&(cb^cM) ^ cM))
		fM = *(*int64)(unsafe.Add(a, uint32(bc)))
		au = dZ + fM
		*(*int64)(unsafe.Add(a, uint32(bc))) = au
		av = *(*int64)(unsafe.Add(a, uint32(G)))
		w = 36
		x = 30
		y = 25
		cN = *(*int64)(unsafe.Add(a, uint32(be)))
		bs = *(*int64)(unsafe.Add(a, uint32(bd)))
		U = base.I64_rotl(av, w) ^ base.I64_rotl(av, x) ^ base.I64_rotl(av, y) + dZ + ((cN|bs)&av | cN&bs)
		*(*int64)(unsafe.Add(a, uint32(bb))) = U
		fN = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[210])))
		db = d + 520
		fO = *(*int64)(unsafe.Add(a, uint32(db)))
		d0 = fN + (fO + (cM + (cb ^ au&(cb^aP)) + (base.I64_rotl(au, t) ^ base.I64_rotl(au, u) ^ base.I64_rotl(au, v))))
		aw = cN + d0
		*(*int64)(unsafe.Add(a, uint32(be))) = aw
		V = U&(av|bs) | av&bs + d0 + (base.I64_rotl(U, w) ^ base.I64_rotl(U, x) ^ base.I64_rotl(U, y))
		*(*int64)(unsafe.Add(a, uint32(a9))) = V
		fP = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[211])))
		dc = d + 528
		fQ = *(*int64)(unsafe.Add(a, uint32(dc)))
		d1 = fP + (cb + fQ) + (aP ^ aw&(au^aP)) + (base.I64_rotl(aw, t) ^ base.I64_rotl(aw, u) ^ base.I64_rotl(aw, v))
		ax = bs + d1
		*(*int64)(unsafe.Add(a, uint32(bd))) = ax
		W = V&(av|U) | av&U + (base.I64_rotl(V, w) ^ base.I64_rotl(V, x) ^ base.I64_rotl(V, y)) + d1
		*(*int64)(unsafe.Add(a, uint32(a8))) = W
		fR = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[212])))
		dd = d + 536
		fS = *(*int64)(unsafe.Add(a, uint32(dd)))
		d2 = fR + (aP + fS) + (ax&(au^aw) ^ au) + (base.I64_rotl(ax, t) ^ base.I64_rotl(ax, u) ^ base.I64_rotl(ax, v))
		ay = av + d2
		*(*int64)(unsafe.Add(a, uint32(G))) = ay
		X = W&(U|V) | U&V + (base.I64_rotl(W, w) ^ base.I64_rotl(W, x) ^ base.I64_rotl(W, y)) + d2
		*(*int64)(unsafe.Add(a, uint32(ba))) = X
		fT = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[213])))
		de = d + 544
		fU = *(*int64)(unsafe.Add(a, uint32(de)))
		d3 = fT + (fU + au) + (ay&(aw^ax) ^ aw) + (base.I64_rotl(ay, t) ^ base.I64_rotl(ay, u) ^ base.I64_rotl(ay, v))
		Y = d3 + (X&(W|V) | W&V + (base.I64_rotl(X, w) ^ base.I64_rotl(X, x) ^ base.I64_rotl(X, y)))
		*(*int64)(unsafe.Add(a, uint32(bc))) = Y
		az = U + d3
		*(*int64)(unsafe.Add(a, uint32(bb))) = az
		fV = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[214])))
		df = d + 552
		fW = *(*int64)(unsafe.Add(a, uint32(df)))
		d4 = fV + (fW + aw) + (az&(ax^ay) ^ ax) + (base.I64_rotl(az, t) ^ base.I64_rotl(az, u) ^ base.I64_rotl(az, v))
		Z = d4 + (Y&(X|W) | X&W + (base.I64_rotl(Y, w) ^ base.I64_rotl(Y, x) ^ base.I64_rotl(Y, y)))
		*(*int64)(unsafe.Add(a, uint32(be))) = Z
		aA = d4 + V
		*(*int64)(unsafe.Add(a, uint32(a9))) = aA
		fX = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[215])))
		dg = d + 560
		fY = *(*int64)(unsafe.Add(a, uint32(dg)))
		d5 = fX + (fY + ax) + (aA&(ay^az) ^ ay) + (base.I64_rotl(aA, t) ^ base.I64_rotl(aA, u) ^ base.I64_rotl(aA, v))
		aa = d5 + (Z&(X|Y) | X&Y + (base.I64_rotl(Z, w) ^ base.I64_rotl(Z, x) ^ base.I64_rotl(Z, y)))
		*(*int64)(unsafe.Add(a, uint32(bd))) = aa
		aB = W + d5
		*(*int64)(unsafe.Add(a, uint32(a8))) = aB
		fZ = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[216])))
		dh = d + 568
		f0 = *(*int64)(unsafe.Add(a, uint32(dh)))
		d6 = fZ + (f0 + ay) + (aB&(aA^az) ^ az) + (base.I64_rotl(aB, t) ^ base.I64_rotl(aB, u) ^ base.I64_rotl(aB, v))
		ab = d6 + (aa&(Z|Y) | Z&Y + (base.I64_rotl(aa, w) ^ base.I64_rotl(aa, x) ^ base.I64_rotl(aa, y)))
		*(*int64)(unsafe.Add(a, uint32(G))) = ab
		aC = X + d6
		*(*int64)(unsafe.Add(a, uint32(ba))) = aC
		f1 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[217])))
		di = d + 576
		f2 = *(*int64)(unsafe.Add(a, uint32(di)))
		d7 = f1 + (f2 + az) + (aC&(aA^aB) ^ aA) + (base.I64_rotl(aC, t) ^ base.I64_rotl(aC, u) ^ base.I64_rotl(aC, v))
		ac = d7 + (ab&(Z|aa) | Z&aa + (base.I64_rotl(ab, w) ^ base.I64_rotl(ab, x) ^ base.I64_rotl(ab, y)))
		*(*int64)(unsafe.Add(a, uint32(bb))) = ac
		aD = Y + d7
		*(*int64)(unsafe.Add(a, uint32(bc))) = aD
		f3 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[218])))
		cC = d + 584
		f4 = *(*int64)(unsafe.Add(a, uint32(cC)))
		d8 = f3 + (f4 + aA) + (aD&(aB^aC) ^ aB) + (base.I64_rotl(aD, t) ^ base.I64_rotl(aD, u) ^ base.I64_rotl(aD, v))
		ad = d8 + (ac&(ab|aa) | ab&aa + (base.I64_rotl(ac, w) ^ base.I64_rotl(ac, x) ^ base.I64_rotl(ac, y)))
		*(*int64)(unsafe.Add(a, uint32(a9))) = ad
		aE = Z + d8
		*(*int64)(unsafe.Add(a, uint32(be))) = aE
		f5 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[219])))
		cD = d + 592
		f6 = *(*int64)(unsafe.Add(a, uint32(cD)))
		d9 = f5 + (aB + f6) + (aE&(aC^aD) ^ aC) + (base.I64_rotl(aE, t) ^ base.I64_rotl(aE, u) ^ base.I64_rotl(aE, v))
		ae = d9 + (ad&(ac|ab) | ac&ab + (base.I64_rotl(ad, w) ^ base.I64_rotl(ad, x) ^ base.I64_rotl(ad, y)))
		*(*int64)(unsafe.Add(a, uint32(a8))) = ae
		aF = d9 + aa
		*(*int64)(unsafe.Add(a, uint32(bd))) = aF
		f7 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[220])))
		cE = d + 600
		f8 = *(*int64)(unsafe.Add(a, uint32(cE)))
		ea = f7 + f8 + aC + (aF&(aE^aD) ^ aD) + (base.I64_rotl(aF, t) ^ base.I64_rotl(aF, u) ^ base.I64_rotl(aF, v))
		af = ea + (ae&(ac|ad) | ac&ad + (base.I64_rotl(ae, w) ^ base.I64_rotl(ae, x) ^ base.I64_rotl(ae, y)))
		*(*int64)(unsafe.Add(a, uint32(ba))) = af
		aG = ab + ea
		*(*int64)(unsafe.Add(a, uint32(G))) = aG
		f9 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[221])))
		cF = d + 608
		ga = *(*int64)(unsafe.Add(a, uint32(cF)))
		eb = f9 + ga + aD + (aG&(aE^aF) ^ aE) + (base.I64_rotl(aG, t) ^ base.I64_rotl(aG, u) ^ base.I64_rotl(aG, v))
		aH = eb + (af&(ae|ad) | ae&ad + (base.I64_rotl(af, w) ^ base.I64_rotl(af, x) ^ base.I64_rotl(af, y)))
		*(*int64)(unsafe.Add(a, uint32(bc))) = aH
		aQ = ac + eb
		*(*int64)(unsafe.Add(a, uint32(bb))) = aQ
		gb = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[222])))
		cG = d + 616
		gc = *(*int64)(unsafe.Add(a, uint32(cG)))
		ec = gb + gc + aE + (aQ&(aG^aF) ^ aF) + (base.I64_rotl(aQ, t) ^ base.I64_rotl(aQ, u) ^ base.I64_rotl(aQ, v))
		aV = ec + (aH&(ae|af) | ae&af + (base.I64_rotl(aH, w) ^ base.I64_rotl(aH, x) ^ base.I64_rotl(aH, y)))
		*(*int64)(unsafe.Add(a, uint32(be))) = aV
		a0 = ad + ec
		*(*int64)(unsafe.Add(a, uint32(a9))) = a0
		gd = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[223])))
		cH = d + 624
		ge = *(*int64)(unsafe.Add(a, uint32(cH)))
		ed = gd + ge + aF + (a0&(aQ^aG) ^ aG) + (base.I64_rotl(a0, t) ^ base.I64_rotl(a0, u) ^ base.I64_rotl(a0, v))
		bt = ed + (aV&(af|aH) | af&aH + (base.I64_rotl(aV, w) ^ base.I64_rotl(aV, x) ^ base.I64_rotl(aV, y)))
		*(*int64)(unsafe.Add(a, uint32(bd))) = bt
		bu = ae + ed
		*(*int64)(unsafe.Add(a, uint32(a8))) = bu
		gf = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[224])))
		cI = d + 632
		gg = *(*int64)(unsafe.Add(a, uint32(cI)))
		ee = gf + gg + aG + (bu&(aQ^a0) ^ aQ) + (base.I64_rotl(bu, t) ^ base.I64_rotl(bu, u) ^ base.I64_rotl(bu, v))
		ef = ee + (bt&(aV|aH) | aV&aH + (base.I64_rotl(bt, w) ^ base.I64_rotl(bt, x) ^ base.I64_rotl(bt, y)))
		*(*int64)(unsafe.Add(a, uint32(G))) = ef
		*(*int64)(unsafe.Add(a, uint32(ba))) = ee + af
		if f != 0 {
			gh = *(*int64)(unsafe.Add(a, uint32(da)))
			eg = *(*int64)(unsafe.Add(a, uint32(cC)))
			cc = *(*int64)(unsafe.Add(a, uint32(cH)))
			z = 45
			A = 3
			B = 6
			cd = *(*int64)(unsafe.Add(a, uint32(db)))
			C = 63
			D = 56
			E = 7
			aR = gh + (eg + (base.I64_rotl(cc, z) ^ base.I64_rotl(cc, A) ^ int64(uint64(cc)>>(uint(B)%64)))) + (base.I64_rotl(cd, C) ^ base.I64_rotl(cd, D) ^ int64(uint64(cd)>>(uint(E)%64)))
			*(*int64)(unsafe.Add(a, uint32(d+640))) = aR
			ce = *(*int64)(unsafe.Add(a, uint32(cD)))
			aW = *(*int64)(unsafe.Add(a, uint32(cI)))
			cf = *(*int64)(unsafe.Add(a, uint32(dc)))
			bv = cd + ce + (base.I64_rotl(aW, z) ^ base.I64_rotl(aW, A) ^ int64(uint64(aW)>>(uint(B)%64))) + (base.I64_rotl(cf, C) ^ base.I64_rotl(cf, D) ^ int64(uint64(cf)>>(uint(E)%64)))
			*(*int64)(unsafe.Add(a, uint32(d+648))) = bv
			cg = *(*int64)(unsafe.Add(a, uint32(cE)))
			ch = *(*int64)(unsafe.Add(a, uint32(dd)))
			bw = cf + (cg + (base.I64_rotl(aR, z) ^ base.I64_rotl(aR, A) ^ int64(uint64(aR)>>(uint(B)%64)))) + (base.I64_rotl(ch, C) ^ base.I64_rotl(ch, D) ^ int64(uint64(ch)>>(uint(E)%64)))
			*(*int64)(unsafe.Add(a, uint32(d+656))) = bw
			ci = *(*int64)(unsafe.Add(a, uint32(cF)))
			cj = *(*int64)(unsafe.Add(a, uint32(de)))
			bx = ch + (ci + (base.I64_rotl(bv, z) ^ base.I64_rotl(bv, A) ^ int64(uint64(bv)>>(uint(B)%64)))) + (base.I64_rotl(cj, C) ^ base.I64_rotl(cj, D) ^ int64(uint64(cj)>>(uint(E)%64)))
			*(*int64)(unsafe.Add(a, uint32(d+664))) = bx
			ck = *(*int64)(unsafe.Add(a, uint32(cG)))
			cl = *(*int64)(unsafe.Add(a, uint32(df)))
			by = cj + (ck + (base.I64_rotl(bw, z) ^ base.I64_rotl(bw, A) ^ int64(uint64(bw)>>(uint(B)%64)))) + (base.I64_rotl(cl, C) ^ base.I64_rotl(cl, D) ^ int64(uint64(cl)>>(uint(E)%64)))
			*(*int64)(unsafe.Add(a, uint32(d+672))) = by
			cm = *(*int64)(unsafe.Add(a, uint32(cH)))
			cn = *(*int64)(unsafe.Add(a, uint32(dg)))
			bz = cl + (cm + (base.I64_rotl(bx, z) ^ base.I64_rotl(bx, A) ^ int64(uint64(bx)>>(uint(B)%64)))) + (base.I64_rotl(cn, C) ^ base.I64_rotl(cn, D) ^ int64(uint64(cn)>>(uint(E)%64)))
			*(*int64)(unsafe.Add(a, uint32(d+680))) = bz
			co = *(*int64)(unsafe.Add(a, uint32(dh)))
			cp = *(*int64)(unsafe.Add(a, uint32(di)))
			bA = co + aR + (base.I64_rotl(bz, z) ^ base.I64_rotl(bz, A) ^ int64(uint64(bz)>>(uint(B)%64))) + (base.I64_rotl(cp, C) ^ base.I64_rotl(cp, D) ^ int64(uint64(cp)>>(uint(E)%64)))
			*(*int64)(unsafe.Add(a, uint32(d+696))) = bA
			bB = cn + (aW + (base.I64_rotl(by, z) ^ base.I64_rotl(by, A) ^ int64(uint64(by)>>(uint(B)%64)))) + (base.I64_rotl(co, C) ^ base.I64_rotl(co, D) ^ int64(uint64(co)>>(uint(E)%64)))
			*(*int64)(unsafe.Add(a, uint32(d+688))) = bB
			cq = eg + (base.I64_rotl(ce, C) ^ base.I64_rotl(ce, D) ^ int64(uint64(ce)>>(uint(E)%64))) + bw + (base.I64_rotl(bA, z) ^ base.I64_rotl(bA, A) ^ int64(uint64(bA)>>(uint(B)%64)))
			*(*int64)(unsafe.Add(a, uint32(d+712))) = cq
			cO = *(*int64)(unsafe.Add(a, uint32(cC)))
			bC = bv + cp + (base.I64_rotl(bB, z) ^ base.I64_rotl(bB, A) ^ int64(uint64(bB)>>(uint(B)%64))) + (base.I64_rotl(cO, C) ^ base.I64_rotl(cO, D) ^ int64(uint64(cO)>>(uint(E)%64)))
			*(*int64)(unsafe.Add(a, uint32(d+704))) = bC
			gi = *(*int64)(unsafe.Add(a, uint32(cE)))
			cr = gi + (by + (base.I64_rotl(ci, C) ^ base.I64_rotl(ci, D) ^ int64(uint64(ci)>>(uint(E)%64)))) + (base.I64_rotl(cq, z) ^ base.I64_rotl(cq, A) ^ int64(uint64(cq)>>(uint(B)%64)))
			*(*int64)(unsafe.Add(a, uint32(d+728))) = cr
			gj = *(*int64)(unsafe.Add(a, uint32(cD)))
			cs = gj + (bx + (base.I64_rotl(cg, C) ^ base.I64_rotl(cg, D) ^ int64(uint64(cg)>>(uint(E)%64)))) + (base.I64_rotl(bC, z) ^ base.I64_rotl(bC, A) ^ int64(uint64(bC)>>(uint(B)%64)))
			*(*int64)(unsafe.Add(a, uint32(d+720))) = cs
			gk = *(*int64)(unsafe.Add(a, uint32(cF)))
			ct = gk + (bz + (base.I64_rotl(ck, C) ^ base.I64_rotl(ck, D) ^ int64(uint64(ck)>>(uint(E)%64)))) + (base.I64_rotl(cs, z) ^ base.I64_rotl(cs, A) ^ int64(uint64(cs)>>(uint(B)%64)))
			*(*int64)(unsafe.Add(a, uint32(d+736))) = ct
			gl = *(*int64)(unsafe.Add(a, uint32(cG)))
			cu = gl + (bB + (base.I64_rotl(cm, C) ^ base.I64_rotl(cm, D) ^ int64(uint64(cm)>>(uint(E)%64)))) + (base.I64_rotl(cr, z) ^ base.I64_rotl(cr, A) ^ int64(uint64(cr)>>(uint(B)%64)))
			*(*int64)(unsafe.Add(a, uint32(d+744))) = cu
			*(*int64)(unsafe.Add(a, uint32(d+752))) = cc + (base.I64_rotl(aW, C) ^ base.I64_rotl(aW, D) ^ int64(uint64(aW)>>(uint(E)%64))) + bA + (base.I64_rotl(ct, z) ^ base.I64_rotl(ct, A) ^ int64(uint64(ct)>>(uint(B)%64)))
			gm = *(*int64)(unsafe.Add(a, uint32(cI)))
			*(*int64)(unsafe.Add(a, uint32(d+760))) = gm + (bC + (base.I64_rotl(aR, C) ^ base.I64_rotl(aR, D) ^ int64(uint64(aR)>>(uint(E)%64)))) + (base.I64_rotl(cu, z) ^ base.I64_rotl(cu, A) ^ int64(uint64(cu)>>(uint(B)%64)))
			f = f + 128
			continue
		}
		break
		break
	}
	gn = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gn + ef
	dj = l0 + 8
	gp = *(*int64)(unsafe.Add(a, uint32(dj)))
	gq = *(*int64)(unsafe.Add(a, uint32(b+648)))
	*(*int64)(unsafe.Add(a, uint32(dj))) = gp + gq
	dk = l0 + 16
	gr = *(*int64)(unsafe.Add(a, uint32(dk)))
	gs = *(*int64)(unsafe.Add(a, uint32(b+656)))
	*(*int64)(unsafe.Add(a, uint32(dk))) = gr + gs
	dl = l0 + 24
	gt = *(*int64)(unsafe.Add(a, uint32(dl)))
	gu = *(*int64)(unsafe.Add(a, uint32(b+664)))
	*(*int64)(unsafe.Add(a, uint32(dl))) = gt + gu
	dm = l0 + 32
	gv = *(*int64)(unsafe.Add(a, uint32(dm)))
	gw = *(*int64)(unsafe.Add(a, uint32(b+672)))
	*(*int64)(unsafe.Add(a, uint32(dm))) = gv + gw
	dn = l0 + 40
	gx = *(*int64)(unsafe.Add(a, uint32(dn)))
	gy = *(*int64)(unsafe.Add(a, uint32(b+680)))
	*(*int64)(unsafe.Add(a, uint32(dn))) = gx + gy
	do = l0 + 48
	gz = *(*int64)(unsafe.Add(a, uint32(do)))
	gA = *(*int64)(unsafe.Add(a, uint32(b+688)))
	*(*int64)(unsafe.Add(a, uint32(do))) = gz + gA
	dp = l0 + 56
	gB = *(*int64)(unsafe.Add(a, uint32(dp)))
	gC = *(*int64)(unsafe.Add(a, uint32(b+696)))
	*(*int64)(unsafe.Add(a, uint32(dp))) = gB + gC
	bH = 0
	for {
		aS = *(*int64)(unsafe.Add(a, uint32(l0+bH)))
		eh = 56
		ei = 65280
		ej = 40
		ek = 16711680
		el = 24
		em = 4278190080
		en = 8
		*(*int64)(unsafe.Add(a, uint32(l1+bH))) = aS<<(uint(eh)%64) | aS&ei<<(uint(ej)%64) | (aS&ek<<(uint(el)%64) | aS&em<<(uint(en)%64)) | (int64(uint64(aS)>>(uint(en)%64))&em | int64(uint64(aS)>>(uint(el)%64))&ek | (int64(uint64(aS)>>(uint(ej)%64))&ei | int64(uint64(aS)>>(uint(eh)%64))))
		dq = bH + 8
		if dq != 64 {
			bH = dq
			continue
		}
		break
		break
	}
	eq = m.G0
	bf = eq - 16
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = b
	aX = 0
	for {
		er = *(*int32)(unsafe.Add(a, uint32(bf)+12))
		bI = 0
		*(*uint8)(unsafe.Add(a, uint32(er+aX))) = uint8(bI)
		es = *(*int32)(unsafe.Add(a, uint32(bf)+12))
		*(*uint8)(unsafe.Add(a, uint32(es+aX+1))) = uint8(bI)
		et = *(*int32)(unsafe.Add(a, uint32(bf)+12))
		*(*uint8)(unsafe.Add(a, uint32(et+aX+2))) = uint8(bI)
		eu = *(*int32)(unsafe.Add(a, uint32(bf)+12))
		*(*uint8)(unsafe.Add(a, uint32(eu+aX+3))) = uint8(bI)
		dr = aX + 4
		if 704 != dr {
			aX = dr
			continue
		}
		break
		break
	}
	ev = m.G0
	bg = ev - 16
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = l0
	aY = 0
	for {
		ew = *(*int32)(unsafe.Add(a, uint32(bg)+12))
		bJ = 0
		*(*uint8)(unsafe.Add(a, uint32(ew+aY))) = uint8(bJ)
		ex = *(*int32)(unsafe.Add(a, uint32(bg)+12))
		*(*uint8)(unsafe.Add(a, uint32(ex+aY+1))) = uint8(bJ)
		ey = *(*int32)(unsafe.Add(a, uint32(bg)+12))
		*(*uint8)(unsafe.Add(a, uint32(ey+aY+2))) = uint8(bJ)
		ez = *(*int32)(unsafe.Add(a, uint32(bg)+12))
		*(*uint8)(unsafe.Add(a, uint32(ez+aY+3))) = uint8(bJ)
		ds = aY + 4
		if 208 != ds {
			aY = ds
			continue
		}
		break
		break
	}
	m.G0 = b + 704
	return
}
func Fn27587(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, r, g, s, t, u, h, L, N, O, v, w, b, i, j int32
	var k, P, Q, R, x, l, c, n, y, z, A, B, e, d, S, C int32
	var o, D, f, E, T, U, F, V, G, H, I int32
	var W, X, Y, J, K, Z int64
	if l1 != 0 {
		goto h
	}
	p = 0
i:
	if p == 0 {
		goto j
	}
	W = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if W == 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if q == 0 {
		goto k
	}
	r = q
	g = l1 + 1
	s = 5381
l:
	t = s*33 + r&255
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if u != 0 {
		r = u
		g = g + 1
		s = t
		goto l
	}
	h = t
m:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = base.I32_rem_u_s(h, N)
	v = L + O<<2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 0 {
		goto a
	}
	i = w
	k = 0
	b = i
	j = k
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if P != h {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = Fn27948(m, l1, Q)
	a = m.M
	if R != 0 {
		goto d
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if X == -1 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -1
b:
	return 1
h:
	p = l0
	goto i
j:
	if l2 != 0 {
		goto p
	}
q:
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 18
	goto q
e:
	return 0
a:
	if l2 != 0 {
		goto r
	}
s:
	goto e
k:
	h = 5381
	goto m
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if I != 0 {
		i = I
		k = b
		b = i
		j = k
		goto n
	}
	goto a
o:
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = x
u:
	Fn27978(m, b)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	J = Y - 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(l) < 257 {
		goto b
	}
	if base.F64_ge(base.F64_convert_i64_u(J), base.F64_mul(base.F64_convert_i32_u(l), float64(0.01))) != 0 {
		goto b
	}
	c = int32(uint32(l) >> 1)
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != n {
		goto v
	}
w:
	H = 1
x:
	if H != 0 {
		goto b
	}
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = x
	goto u
v:
	y = 4
	z = 0
	if c == z {
		e = z
		goto f
	}
	K = base.I64_extend_i32_u(c) * base.I64_extend_i32_u(y)
	A = base.I32_wrap_i64(K)
	if uint32(c|y) < 65536 {
		e = A
		goto f
	}
	if base.I32_wrap_i64(int64(uint64(K)>>32)) != 0 {
		goto y
	}
	B = A
z:
	e = B
f:
	d = Fn27977(m, e)
	a = m.M
	if d == 0 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d-4))))
	if S&3 == 0 {
		goto c
	}
	if e == 0 {
		goto c
	}
	base.MemoryFill(m, d, int32(0), e)
c:
	if d == 0 {
		goto A
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if Z == 0 {
		goto g
	}
	if n == 0 {
		goto g
	}
	o = 0
B:
	D = *(*int32)(unsafe.Add(a, uint32(C+o<<2)))
	if D != 0 {
		goto C
	}
D:
	G = o + 1
	if G != n {
		o = G
		goto B
	}
g:
	Fn27978(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	goto w
y:
	B = -1
	goto z
A:
	if l2 != 0 {
		goto E
	}
F:
	H = 0
	goto x
E:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 14
	goto F
C:
	f = D
G:
	E = *(*int32)(unsafe.Add(a, uint32(f)+24))
	T = *(*int32)(unsafe.Add(a, uint32(f)+28))
	U = base.I32_rem_u_s(T, c)
	F = d + U<<2
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	if E != 0 {
		f = E
		goto G
	}
	goto D
r:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 9
	goto s
}
func Fn27594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	a := m.M
	var q, e, X, w, x, y, z, A, B, b, C, l, D, Y, Z, aa int32
	var c, r, E, f, d, F, G, ab, ac, h, ad, H, I, J, ae, af int32
	var ag, ah, K, n, j, L, N, O, s, P, Q, R, ai, aj, ak, S int32
	var k, al, am, T, g, i, an, ao int32
	var o, ap, p, U, aq, ar, V, W, t, u, v int64
	q = 0
	o = -1
	if l0 == q {
		v = o
		goto c
	}
	if l1 == 0 {
		goto i
	}
	e = Fn27955(m, l1)
	a = m.M
	if 65536 <= uint32(e) {
		goto j
	}
	if l2&2112 != 0 {
		f = l1
		d = q
		goto d
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if X == 0 {
		f = l1
		d = q
		goto d
	}
	if e != 0 {
		goto k
	}
l:
	c = 0
b:
	if c == 0 {
		v = o
		goto c
	}
	r = 0
	E = Fn27671(m, c, r, r, l3)
	a = m.M
	if E == r {
		i = c
		u = o
		goto e
	}
	f = E
	d = c
d:
	if l2&195 != 0 {
		goto m
	}
	K = 18
	n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if n == 0 {
		g = K
		goto a
	}
	if f == 0 {
		g = K
		goto a
	}
	j = 9
	ar = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if ar == 0 {
		g = j
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if L == 0 {
		goto n
	}
	N = L
	O = 5381
	s = f + 1
o:
	P = O*33 + N&255
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if Q != 0 {
		N = Q
		O = P
		s = s + 1
		goto o
	}
	R = P
p:
	ai = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	ak = base.I32_rem_u_s(R, aj)
	S = *(*int32)(unsafe.Add(a, uint32(ai+ak<<2)))
	if S == 0 {
		g = j
		goto a
	}
	k = S
q:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	am = Fn27948(m, f, al)
	a = m.M
	if am == 0 {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if T != 0 {
		k = T
		goto q
	}
	g = j
a:
	if l3 != 0 {
		goto s
	}
t:
	t = -1
f:
	i = d
	u = t
e:
	if i != 0 {
		goto u
	}
v:
	v = u
c:
	return v
i:
	if l3 != 0 {
		goto w
	}
x:
	return -1
w:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 18
	goto x
j:
	if l3 != 0 {
		goto y
	}
z:
	return -1
y:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 18
	goto z
k:
	w = 1
	x = int32(uint32(l2)>>11) & 3
	switch x - w {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
		A = w
		B = x
	}
D:
	b = Fn27977(m, 20)
	a = m.M
	if b == 0 {
		goto E
	}
	l = Fn27977(m, e+1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l == 0 {
		goto F
	}
	if e != 0 {
		goto G
	}
H:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(e+l))) = uint8(D)
	if A != 0 {
		goto I
	}
	Y = Fn27679(m, b, B)
	a = m.M
	if Y != 5 {
		goto J
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn27978(m, Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn27978(m, aa)
	a = m.M
	Fn27978(m, b)
	a = m.M
	Fn27552(m, l3, 18, 0)
	a = m.M
	goto l
g:
	A = 0
	B = z
	goto D
A:
	z = 2
	goto g
C:
	y = 0
	Fn27552(m, l3, 18, y)
	a = m.M
	c = y
	goto b
B:
	z = 4
	goto g
E:
	C = 0
	Fn27552(m, l3, 14, C)
	a = m.M
	c = C
	goto b
F:
	Fn27978(m, b)
	a = m.M
	c = 0
	goto b
G:
	base.MemoryCopy(m, l, l1, e)
	goto H
I:
	c = b
	goto b
J:
	c = b
	goto b
m:
	ap = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if ap != 0 {
		goto K
	}
L:
	if l3 != 0 {
		goto M
	}
N:
	i = d
	u = o
	goto e
K:
	if l2&1 != 0 {
		goto O
	}
	F = 10062
P:
	p = 0
Q:
	G = Fn27541(m, l0, p, l2, l3)
	a = m.M
	if G == 0 {
		goto R
	}
	ab = *(*int32)(unsafe.Add(a, uint32(G)+48))
	ac = Fn27671(m, ab, 0, l2, l3)
	a = m.M
	h = ac
S:
	if h == 0 {
		goto h
	}
	if l2&2 != 0 {
		goto T
	}
	J = h
U:
	ae = m.T0[F].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto V
	}
	if ae != 0 {
		goto h
	}
	if l3 != 0 {
		goto W
	}
X:
	if d != 0 {
		goto Y
	}
Z:
	return p
O:
	F = 18394
	goto P
h:
	U = p + 1
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(U) < uint64(aq) {
		p = U
		goto Q
	}
	goto L
R:
	h = 0
	goto S
T:
	ad = Fn27955(m, h)
	a = m.M
	H = Fn27943(m, h, 47, ad+1)
	a = m.M
	if H != 0 {
		goto aa
	}
	I = h
ab:
	J = I
	goto U
aa:
	I = H + 1
	goto ab
V:
	return 0
W:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	goto X
Y:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn27978(m, ag)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27978(m, ah)
	a = m.M
	Fn27978(m, d)
	a = m.M
	goto Z
M:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9
	goto N
n:
	R = 5381
	goto p
r:
	if l2&8 != 0 {
		goto ac
	}
	W = *(*int64)(unsafe.Add(a, uint32(k)+16))
	if W == -1 {
		g = j
		goto a
	}
	t = W
	goto f
ac:
	V = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if V == -1 {
		g = j
		goto a
	}
	t = V
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	goto t
u:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn27978(m, an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn27978(m, ao)
	a = m.M
	Fn27978(m, i)
	a = m.M
	goto v
}
func Fn27639(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, f, y, g, z, A, B, h, C, D, E, F, G, i, j int32
	var k, l, H, n, o, I, J, K, L, N, d, p, q, O, P, r int32
	var c int32
	var Q, e, s, t, u, v, w int64
	x = m.G0
	b = x - 32
	m.G0 = b
	f = -1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if y != 0 {
		c = f
		goto a
	}
	if l1 == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(z)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if A&8 != 0 {
		goto i
	}
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		goto k
	}
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	D = Fn27639(m, h, b+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if 0 <= D {
		goto l
	}
	d = l0 + 12
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto m
	}
	q = Fn27625(m, p)
	a = m.M
	if d == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	P = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = P
n:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
c:
	c = f
a:
	m.G0 = b + 32
	return c
h:
	g = l0 + 12
	if g != 0 {
		goto o
	}
p:
	c = f
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 18
	goto p
i:
	Q = Fn27609(m, l0, l1, 24, 19)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if Q < 0 {
		c = f
		goto a
	}
	goto j
b:
	return 0
k:
	c = 0
	goto a
l:
	e = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if e&1 == 0 {
		goto d
	}
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	if base.I32_wrap_i64(s)&1 != 0 {
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(F)
	*(*int64)(unsafe.Add(a, uint32(l1))) = s | 1
d:
	if e&2 == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	if t&2 != 0 {
		goto e
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(G)
	*(*int64)(unsafe.Add(a, uint32(l1))) = t | 2
e:
	if e&4 == 0 {
		goto f
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	if u&4 != 0 {
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(l1))) = u | 4
f:
	if e&8 == 0 {
		goto g
	}
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	if v&8 != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = H
	*(*int64)(unsafe.Add(a, uint32(l1))) = v | 8
g:
	if e&16 != 0 {
		goto r
	}
s:
	c = 0
	goto a
q:
	j = i & 255
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	if uint32(k) < uint32(j) {
		goto t
	}
	l = k
u:
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(l)
	goto f
t:
	l = j
	goto u
r:
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	if w&16 == 0 {
		N = *(*int32)(unsafe.Add(a, uint32(b)+24))
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = N
		*(*int64)(unsafe.Add(a, uint32(l1))) = w | 16
		goto s
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	I = n | o
	*(*uint16)(unsafe.Add(a, uint32(l1)+18)) = uint16(I)
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	L = J | n&(K&(o^-1))
	*(*uint16)(unsafe.Add(a, uint32(l1)+16)) = uint16(L)
	c = 0
	goto a
m:
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 18
	r = 0
	goto n
}
func Fn27778(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, h, o, c, C, D, i, j, E, f, b, p, F, q, g, r int32
	var G, H, s, t, k, I, u, v, J, w, K, x, y, z, l, A int32
	var n, d, e int32
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if B&15 == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = 25709512
	D = *(*int32)(unsafe.Add(a, _consts[225]))
	if D != C {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, _consts[234]))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = b & 1073741823
	if f != p {
		goto c
	}
	if c&8 == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 <= F {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	w = b & 1073741824
i:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if K == 0 {
		y = w
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[235])) = 0
	if c&4 != 0 {
		goto j
	}
	x = 10
k:
	e = x
b:
	return e
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 0 {
		goto l
	}
	o = 10
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	return h & 10
l:
	o = h
	goto m
g:
	i = 25709512
	*(*int32)(unsafe.Add(a, _consts[225])) = i
	*(*int32)(unsafe.Add(a, _consts[226])) = 0
	j = 8388608
	*(*int32)(unsafe.Add(a, _consts[227])) = j
	*(*int32)(unsafe.Add(a, _consts[228])) = j
	E = *(*int32)(unsafe.Add(a, _consts[229]))
	*(*int32)(unsafe.Add(a, _consts[230])) = E
	*(*int32)(unsafe.Add(a, _consts[231])) = j
	*(*int32)(unsafe.Add(a, _consts[232])) = i
	*(*int32)(unsafe.Add(a, _consts[233])) = i
	goto h
a:
	e = d
	goto b
e:
	z = 25709584
	l = *(*int32)(unsafe.Add(a, _consts[236]))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z
	A = l0 + 16
	if l != z {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, _consts[236])) = A
	n = 0
	*(*int32)(unsafe.Add(a, _consts[235])) = n
	if y == n {
		d = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	d = 62
	goto a
c:
	g = 10
	if p != 0 {
		d = g
		goto a
	}
	if c&4 != 0 {
		goto p
	}
	r = b
q:
	if r != 0 {
		d = g
		goto a
	}
	if c&128 != 0 {
		goto r
	}
	t = f
s:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = base.B2i32(k == b)
	if k == b {
		goto t
	}
	u = k
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	if I == 0 {
		goto v
	}
	if c&8 == 0 {
		y = b
		goto e
	}
	w = b
	goto i
d:
	if c&3 != 1 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 2147483646 < uint32(q) {
		e = 6
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q + 1
	e = 0
	goto b
p:
	r = 0
	goto q
r:
	G = *(*int32)(unsafe.Add(a, _consts[237]))
	if G == 0 {
		goto w
	}
x:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, _consts[235])) = l0 + 16
	if H != 0 {
		goto y
	}
	s = f
z:
	t = s
	goto s
w:
	*(*int32)(unsafe.Add(a, _consts[237])) = -12
	goto x
y:
	s = f | -2147483648
	goto z
t:
	u = t | b&1073741824
	goto u
v:
	*(*int32)(unsafe.Add(a, _consts[235])) = 0
	v = 12
	if c&v != v {
		d = g
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if J == 0 {
		d = g
		goto a
	}
	e = 56
	goto b
j:
	x = 56
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(l-4))) = A
	goto o
}
func Fn27840(m *base.Module, l0 float64, l1 float64) float64 {
	var b, g, a, u, v, w, x, h, y, z, A, i, j, k, B, C int64
	var l, n, c, o, D, p, E int64
	var F, q, G, H, I, J, r, d, K, L, M, s, e, N, O, t int32
	var P, Q, f int32
	var R, S float64
	b = base.I64_reinterpret_f64(l1)
	g = b << 1
	if g == 0 {
		goto a
	}
	if base.F64_ne(l1, l1) != 0 {
		goto a
	}
	a = base.I64_reinterpret_f64(l0)
	F = 2047
	q = base.I32_wrap_i64(int64(uint64(a)>>52)) & F
	if q != F {
		goto d
	}
a:
	R = base.F64_mul(l0, l1)
	return base.F64_div(R, R)
d:
	u = a << 1
	if uint64(u) <= uint64(g) {
		goto e
	}
	G = base.I32_wrap_i64(int64(uint64(b)>>52)) & 2047
	if q == 0 {
		goto f
	}
	d = q
	h = a&4503599627370495 | 4503599627370496
g:
	if G == 0 {
		goto h
	}
	e = G
	i = b&4503599627370495 | 4503599627370496
i:
	if e < d {
		goto j
	}
	l = h
	t = d
k:
	n = l - i
	if n < 0 {
		c = l
		goto b
	}
	if n != 0 {
		c = n
		goto b
	}
	return base.F64_mul(l0, float64(0))
e:
	if g == u {
		goto l
	}
	S = l0
m:
	return S
l:
	S = base.F64_mul(l0, float64(0))
	goto m
f:
	H = 0
	v = a << 12
	if 0 <= v {
		goto n
	}
	r = H
o:
	d = r
	h = a << (uint(base.I64_extend_i32_u(1-r)) % 64)
	goto g
n:
	w = v
	I = H
p:
	J = I - 1
	x = w << 1
	if 0 <= x {
		w = x
		I = J
		goto p
	}
	r = J
	goto o
h:
	K = 0
	y = b << 12
	if 0 <= y {
		goto q
	}
	s = K
r:
	e = s
	i = b << (uint(base.I64_extend_i32_u(1-s)) % 64)
	goto i
q:
	z = y
	L = K
s:
	M = L - 1
	A = z << 1
	if 0 <= A {
		z = A
		L = M
		goto s
	}
	s = M
	goto r
j:
	j = h
	N = d
t:
	k = j - i
	if k < 0 {
		B = j
		goto c
	}
	if k != 0 {
		B = k
		goto c
	}
	return base.F64_mul(l0, float64(0))
u:
	l = C
	t = e
	goto k
c:
	C = B << 1
	O = N - 1
	if e < O {
		j = C
		N = O
		goto t
	}
	goto u
b:
	if uint64(c) <= 4503599627370495 {
		goto v
	}
	p = c
	f = t
w:
	if 0 < f {
		goto x
	}
	E = int64(uint64(p) >> (uint(base.I64_extend_i32_u(1-f)) % 64))
y:
	return base.F64_reinterpret_i64(E | a&int64(-9223372036854775807-1))
v:
	o = c
	P = t
z:
	Q = P - 1
	D = o << 1
	if uint64(o) < 2251799813685248 {
		o = D
		P = Q
		goto z
	}
	p = D
	f = Q
	goto w
x:
	E = p - 4503599627370496 | base.I64_extend_i32_u(f)<<52
	goto y
}
