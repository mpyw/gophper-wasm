//go:build !arm64 && !amd64

package p121

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p120"
	"unsafe"
)

func Fn474(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, H, b, I, J, K, s, L, N, O, r, P, Q, t, R, S int32
	var T, U, j, V, u, W, v, w, X, e, x, Y, k, Z, aa, y int32
	var ab, l, ac, z, ad, n, o, ae, af, ag, A, f, ah, ai, h, aj int32
	var ak, al, am, an, i, ao, B, ap, C, aq, D, E, ar, g, F, as int32
	var p, at, au, G, av, q, aw, ax, ay, az int32
	var d int64
	_ = ax
	c = 0
	H = m.G0
	b = H - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 28
	J = Fn9565(m, I, 9291137, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if s < 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+44))
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	r = Fn531(m, N, 0, O, s, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	S = *(*int32)(unsafe.Add(a, uint32(b)+40))
	T = Fn518(m, b+48, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		q = c
		goto c
	}
	j = Fn14296(m, 23331388)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if j == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if l == 0 {
		n = l
		o = c
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ac == 0 {
		n = l
		o = c
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z != 0 {
		n = l
		o = z
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+32))
	n = ad
	o = 23374696
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+28))
	af = Fn16217(m, j, r, o, n, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto i
	}
	C = Fn15016(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if C == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if D == 0 {
		goto j
	}
	g = D
k:
	F = C
l:
	as = *(*int32)(unsafe.Add(a, uint32(g)+64))
	p = base.I32_rem_s(as+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = p
	at = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if at == p {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(g+p<<2))) = F
	G = Fn15016(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if G != 0 {
		F = G
		goto l
	}
e:
	q = j
c:
	Fn15665(m, r)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn14297(m, q)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn519(m, b+48)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	m.G0 = b + 112
	return
a:
	return
f:
	Fn9538(m, 3, 8751035, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
g:
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if Q == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	t = 0
	Fn8929(m, t, 2, 9207091, t)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto p
h:
	u = Fn15016(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if u == 0 {
		q = c
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if v == 0 {
		goto q
	}
	e = v
r:
	x = u
s:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+64))
	k = base.I32_rem_s(Y+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = k
	Z = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if Z == k {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(e+k<<2))) = x
	y = Fn15016(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if y != 0 {
		x = y
		goto s
	}
	q = c
	goto c
q:
	w = Fn9519(m, 1, 72)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	e = w
	goto r
t:
	aa = base.I32_rem_s(base.I32_extend8_s(k+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = aa
	goto u
i:
	A = 3
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	f = Fn14304(m, j, A, 0, b+24)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+36))
	h = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if aj != 0 {
		goto v
	}
	Fn11806(m, h+8)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	i = Fn9490(m, f&-8+24)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	B = i + 16
	if f != 0 {
		goto w
	}
x:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(f+B))) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = i
	goto e
v:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9645(m, h, ak, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto e
w:
	base.MemoryCopy(m, B, an, f)
	goto x
j:
	E = Fn9519(m, 1, 72)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	g = E
	goto k
m:
	au = base.I32_rem_s(base.I32_extend8_s(p+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = au
	goto n
}
func Fn684(m *base.Module, l0 int32) {
	a := m.M
	var p, q, r, k, n, l, s, d, t, e, u, v, b, w, x, y int32
	var h, z, g, f, A, B, c, C, D, E, F, G, i, H, I, J int32
	var j, K, L, N, o, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, ah, ai, aj, ak, al, am, an, ao, ap int64
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto e
	}
	Fn11260(m, l0, 0, 337, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if n == k {
		goto f
	}
	d = n
g:
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	if t == 0 {
		goto h
	}
i:
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	if z == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	if I != 0 {
		goto b
	}
k:
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	j = Fn618(m, 312, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if j != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, _consts[5])) = j
b:
	o = 1
	Fn11260(m, 25533152, o, 340, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = m.G0
	m.G0 = P + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	l = Fn621(m, 338, 339)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = l
	if l == 0 {
		goto b
	}
	d = l
	goto g
h:
	if d == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	b = m.T0[v].(func(*base.Module, int32, int32) int32)(m, 48, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b != 0 {
		goto o
	}
	h = 0
c:
	*(*int32)(unsafe.Add(a, _consts[3])) = h
	if h == 0 {
		goto b
	}
	goto i
o:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	W = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	h = b
	goto c
p:
	Q = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = R
	S = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = S
	T = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = T
	U = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = U
	V = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(e))) = V
	h = e
	goto c
n:
	e = Fn28044(m, 48)
	a = m.M
	if e != 0 {
		goto p
	}
	h = 0
	goto c
j:
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if g == 0 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	c = m.T0[B].(func(*base.Module, int32, int32) int32)(m, 44, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c != 0 {
		goto r
	}
	i = 0
d:
	*(*int32)(unsafe.Add(a, _consts[4])) = i
	if i == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	if H == 0 {
		goto k
	}
	goto b
r:
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	aj = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aj
	ak = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ak
	al = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = al
	am = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = am
	F = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = F
	an = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = an
	ao = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(c))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ap
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	i = c
	goto d
s:
	D = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = D
	ae = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ae
	af = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = af
	ag = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(f))) = ai
	i = f
	goto d
q:
	f = Fn28044(m, 44)
	a = m.M
	if f != 0 {
		goto s
	}
	i = 0
	goto d
l:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+49)) = uint8(L)
	N = 32
	*(*uint16)(unsafe.Add(a, uint32(j)+50)) = uint16(N)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 0
	goto m
}
func Fn1305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var bt, c, b, bu, ar, bv, f, e, O, as, P, at, Q, bw, au, bx int32
	var by, bz, t, l, u, o, R, S, bA, bB, av, aw, ax, ay, T, U int32
	var bC, bD, az, aA, aB, aC, aD, aE, g, j, V, x, aF, bE, aG, aH int32
	var W, aI, aJ, q, aK, aL, d, aM, X, bF, aN, Y, aO, bG, aP, aQ int32
	var bH, aR, Z, aa, bI, aS, ab, aT, bJ, aU, bK, G, H, aV, y, bL int32
	var bM, bN, aW, aX, aY, bO, bP, bQ, bR, aZ, z, A, r, bS, B, bT int32
	var ac, C, I, a0, bU, a1, ad, a2, ae, h, af, a3, ag, a4, ah, bV int32
	var a5, bW, bX, bY, v, n, w, p, ai, aj, bZ, b0, a6, a7, a8, a9 int32
	var ak, al, b1, b2, ba, bb, bc, bd, be, bf, i, k, am, D, bg, b3 int32
	var bh, bi, an, bj, bk, s, bl, bm, J, bn, b4, b5, b6, b7, b8, b9 int32
	var ao, K, ap, E, F, bo, ca, cb, bp, aq, cc, bq, cd, ce, cf, cg int32
	var br, ch, ci, cj, ck, cl, bs, cm, cn, L, N int32
	bt = m.G0
	c = bt - 16
	m.G0 = c
	b = l5 + 32
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if bu == 1 {
		goto s
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cc
	bq = l5 + 4192
t:
	cd = *(*int32)(unsafe.Add(a, uint32(l5)+92))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	cf = m.T0[ce].(func(*base.Module, int32, int32, int32) int32)(m, b, c+12, l4)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(l5)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bq
u:
	ch = *(*int32)(unsafe.Add(a, uint32(l5)+88))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	cj = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, l5+4, c+8, bq+br<<2)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	bs = Fn1308(m, l0, l1, l2, cl, l5+96, br, l6, l7)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto c
	}
	if bs == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 0
	if cj == 15 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+44)) = 0
	if cf == 15 {
		goto t
	}
v:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cn
	N = bs
j:
	m.G0 = c + 16
	return N
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = L
	N = 0
	goto j
s:
	ar = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ar
	bv = *(*int32)(unsafe.Add(a, uint32(l5)+68))
	if bv == 14 {
		goto w
	}
	z = ar
x:
	if l4 == z {
		aq = z
		goto o
	}
	A = z
	r = z
y:
	bS = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	if bS != 0 {
		ae = A
		goto k
	}
	if uint32(A+4) <= uint32(l4) {
		goto z
	}
	C = A
A:
	if uint32(l4) <= uint32(C) {
		E = C
		F = r
		goto p
	}
	I = C
	a0 = l4 - C
B:
	bU = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	if bU < 0 {
		ae = I
		goto k
	}
	a1 = 1
	ad = I + a1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	a2 = a0 - a1
	if a2 != 0 {
		I = ad
		a0 = a2
		goto B
	}
	E = ad
	F = r
p:
	if E == F {
		aq = E
		goto o
	}
	bo = E - F
	ca = Fn1308(m, l0, l1, l2, bo, F, bo, l6, l7)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ca == 0 {
		L = bp
		goto h
	}
	aq = bp
o:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aq
	N = 1
	goto j
w:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	f = c + 4
	e = c + 12
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if O != 0 {
		goto C
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	l = t + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	u = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	o = u & 255
	if 0 <= u {
		aK = o
		goto D
	}
	if uint32(u) <= 4294967263 {
		goto E
	}
	if uint32(u) <= 4294967279 {
		goto F
	}
	if 4294967284 < uint32(u) {
		goto l
	}
	T = o & 7
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = T
	if l4 == l {
		goto G
	}
	switch o - 240 {
	case 0:
		goto H
	default:
		g = l
		j = 3
	case 4:
		goto I
	}
a:
	if uint32(g) < uint32(l4) {
		goto J
	}
	aI = g
	aJ = j
K:
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	q = aJ
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	aK = 3145727
D:
	d = aK
q:
	if uint32(d) <= 127 {
		goto L
	}
	if uint32(d) <= 2047 {
		goto M
	}
	if uint32(d) <= 65535 {
		goto N
	}
	if 1114111 < uint32(d) {
		goto O
	}
	aR = 4
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(e) < uint32(Z+aR) {
		goto P
	}
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z + aa
	bI = int32(uint32(d)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(bI)
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aS + aa
	ab = 63
	aT = 128
	bJ = int32(uint32(d)>>12)&ab | aT
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(bJ)
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aU + aa
	bK = int32(uint32(d)>>6)&ab | aT
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(bK)
	G = d&ab | -128
	H = aR
m:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aV + 1
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(G)
	y = base.I32_extend8_s(H)
i:
	if uint32(y) <= 4 {
		goto Q
	}
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(bM)
	bN = int32(*(*uint16)(unsafe.Add(a, _consts[19])))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(bN)
	aW = c + 11
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aW
	aX = aW
R:
	*(*int32)(unsafe.Add(a, uint32(l5)+68)) = 0
	aY = c + 8
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(l3)))
	bQ = Fn1308(m, l0, l1, l2, aX-aY, aY, bO-bP, l6, l7)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bQ == 0 {
		L = aZ
		goto h
	}
	z = aZ
	goto x
l:
	d = 2097151
	goto q
d:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aL
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aL)
	goto l
C:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = as
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if at == as {
		g = P
		j = O
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if uint32(Q) < uint32(at) {
		goto d
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if uint32(bw) < uint32(Q) {
		goto d
	}
	au = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = P + au
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bx)
	by = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q&63 | by<<6
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	g = bz
	j = O - au
	goto a
E:
	if uint32(u) < 4294967234 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o & 31
	g = l
	j = 1
	goto a
F:
	R = o & 15
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	if l4 == l {
		goto S
	}
	switch o - 224 {
	case 0:
		goto T
	default:
		g = l
		j = 2
		goto a
	case 13:
		goto U
	}
S:
	S = 2
	switch o - 224 {
	case 0:
		goto V
	default:
		q = S
		goto f
	case 13:
	}
	bB = 40832
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(bB)
	q = S
	goto f
V:
	bA = 49056
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(bA)
	q = S
	goto f
U:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if -97 < ax {
		goto d
	}
	ay = t + 2
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax&31 | R<<6
	g = ay
	j = 1
	goto a
T:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32((av - -64)&255) < 224 {
		goto d
	}
	aw = t + 2
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = av&63 | R<<6
	g = aw
	j = 1
	goto a
G:
	U = 3
	switch o - 240 {
	case 0:
		goto W
	default:
		q = U
		goto f
	case 4:
	}
	bD = 36736
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(bD)
	q = U
	goto f
W:
	bC = 49040
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(bC)
	q = U
	goto f
I:
	aC = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if -113 < aC {
		goto d
	}
	aD = 2
	aE = t + aD
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aC&15 | T<<6
	g = aE
	j = aD
	goto a
H:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32((az - -64)&255) < 208 {
		goto d
	}
	aA = 2
	aB = t + aA
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = az&63 | T<<6
	g = aB
	j = aA
	goto a
J:
	V = j - 1
	x = g
X:
	aF = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if -64 <= aF {
		goto Y
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aG = aF&63 | bE<<6
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aG
	if V == 0 {
		goto Z
	}
	aH = 1
	W = x + aH
	if W != l4 {
		V = V - aH
		x = W
		goto X
	}
	aI = W
	aJ = g + j - l4
	goto K
Y:
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	goto d
Z:
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 1
	d = aG
	goto q
L:
	G = d
	H = 1
	goto m
M:
	aM = 2
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(uint32(e) < uint32(X+aM)) {
		*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
		bF = int32(uint32(d)>>6) | 192
		*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(bF)
		G = d&63 | -128
		H = aM
		goto m
	}
	y = -2
	goto i
N:
	aN = 3
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(uint32(e) < uint32(Y+aN)) {
		aO = 1
		*(*int32)(unsafe.Add(a, uint32(f))) = Y + aO
		bG = int32(uint32(d)>>12) | 224
		*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(bG)
		aP = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = aP + aO
		aQ = 63
		bH = int32(uint32(d)>>6)&aQ | 128
		*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(bH)
		G = d&aQ | -128
		H = aN
		goto m
	}
	y = -2
	goto i
O:
	y = -1
	goto i
P:
	y = -2
	goto i
Q:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = bL
	goto R
c:
	return 0
k:
	h = c + 12
	af = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if af != 0 {
		goto aa
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	n = v + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	w = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	p = w & 255
	if 0 <= w {
		bl = p
		goto ab
	}
	if uint32(w) <= 4294967263 {
		goto ac
	}
	if uint32(w) <= 4294967279 {
		goto ad
	}
	if 4294967284 < uint32(w) {
		goto n
	}
	ak = p & 7
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	if l4 == n {
		goto ae
	}
	switch p - 240 {
	case 0:
		goto af
	default:
		i = n
		k = 3
	case 4:
		goto ag
	}
b:
	if uint32(i) < uint32(l4) {
		goto ah
	}
	bj = i
	bk = k
ai:
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	s = bk
g:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	bl = 3145727
ab:
	J = bl
r:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(J) < 1114112 {
		goto aj
	}
	b4 = Fn1308(m, l0, l1, l2, ae-r, r, bn-r, l6, l7)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto c
	}
	if b4 == 0 {
		goto ak
	}
	if J == 3145727 {
		goto al
	}
	b8 = Fn1308(m, l0, l1, l2, 3, 8388673, 0, l6, l7)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b8 == 0 {
		L = ao
		goto h
	}
	K = ao
	ap = ao
am:
	if l4 != K {
		A = K
		r = ap
		goto y
	}
	E = K
	F = ap
	goto p
z:
	B = A
an:
	bT = *(*int32)(unsafe.Add(a, uint32(B)))
	if bT&-2139062144 != 0 {
		ae = B
		goto k
	}
	ac = B + 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	if uint32(B+8) <= uint32(l4) {
		B = ac
		goto an
	}
	C = ac
	goto A
n:
	J = 2097151
	goto r
e:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bm
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bm)
	goto n
aa:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a3
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if a4 == a3 {
		i = ag
		k = af
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if uint32(ah) < uint32(a4) {
		goto e
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if uint32(bV) < uint32(ah) {
		goto e
	}
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag + a5
	bW = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bW)
	bX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah&63 | bX<<6
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	i = bY
	k = af - a5
	goto b
ac:
	if uint32(w) < 4294967234 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p & 31
	i = n
	k = 1
	goto b
ad:
	ai = p & 15
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ai
	if l4 == n {
		goto ao
	}
	switch p - 224 {
	case 0:
		goto ap
	default:
		i = n
		k = 2
		goto b
	case 13:
		goto aq
	}
ao:
	aj = 2
	switch p - 224 {
	case 0:
		goto ar
	default:
		s = aj
		goto g
	case 13:
	}
	b0 = 40832
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(b0)
	s = aj
	goto g
ar:
	bZ = 49056
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(bZ)
	s = aj
	goto g
aq:
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if -97 < a8 {
		goto e
	}
	a9 = v + 2
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a8&31 | ai<<6
	i = a9
	k = 1
	goto b
ap:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32((a6 - -64)&255) < 224 {
		goto e
	}
	a7 = v + 2
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a6&63 | ai<<6
	i = a7
	k = 1
	goto b
ae:
	al = 3
	switch p - 240 {
	case 0:
		goto as
	default:
		s = al
		goto g
	case 4:
	}
	b2 = 36736
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(b2)
	s = al
	goto g
as:
	b1 = 49040
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(b1)
	s = al
	goto g
ag:
	bd = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if -113 < bd {
		goto e
	}
	be = 2
	bf = v + be
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bd&15 | ak<<6
	i = bf
	k = be
	goto b
af:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32((ba - -64)&255) < 208 {
		goto e
	}
	bb = 2
	bc = v + bb
	*(*int32)(unsafe.Add(a, uint32(h))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ba&63 | ak<<6
	i = bc
	k = bb
	goto b
ah:
	am = k - 1
	D = i
at:
	bg = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	if -64 <= bg {
		goto au
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bh = bg&63 | b3<<6
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bh
	if am == 0 {
		goto av
	}
	bi = 1
	an = D + bi
	if an != l4 {
		am = am - bi
		D = an
		goto at
	}
	bj = an
	bk = i + k - l4
	goto ai
au:
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	goto e
av:
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	J = bh
	goto r
aj:
	K = bn
	ap = r
	goto am
ak:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = b6
	goto h
al:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = b7
	*(*int32)(unsafe.Add(a, uint32(l5)+68)) = 14
	N = 1
	goto j
}
func Fn1308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, i, aA, aB, aC, s, aD, O, j, aE, aF, aG, t, aH, k, P int32
	var l, Q, R, S, aI, aJ, T, aK, aL, aM, u, v, w, x, aN, n int32
	var U, V, o, W, X, aO, aP, p, aQ, Y, aR, aS, aT, aU, y, z int32
	var A, Z, d, c, e, f, B, aa, ab, ac, ad, aV, ae, C, D, E int32
	var q, af, ag, ah, ai, aj, aW, ak, al, aX, F, am, an, ao, ap, aq int32
	var G, aY, ar, H, I, J, r, as, at, au, av, K, aZ, aw, L, a0 int32
	var N, ax, ay, az, g, h, a1 int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	i = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if aA != 1 {
		j = 10
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	s = Fn3367(m, aC, l4, l3)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = s
	O = 0
	if s == O {
		j = O
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 4
	j = s
c:
	if j == 0 {
		goto f
	}
g:
	return base.B2i32(j == 0)
b:
	return 0
f:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aE == 0 {
		goto h
	}
i:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l6)))
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(aH)+44))
	P = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(P) <= uint32(t) {
		w = t
		goto d
	}
	l = t
	Q = P
j:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if R == 0 {
		w = l
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	if S != 0 {
		goto k
	}
	u = Q
l:
	v = l + 1
	if uint32(v) < uint32(u) {
		l = v
		Q = u
		goto j
	}
	w = v
d:
	*(*int32)(unsafe.Add(a, uint32(l6))) = w
	x = *(*int32)(unsafe.Add(a, uint32(l7)))
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n = *(*int32)(unsafe.Add(a, uint32(aN)+36))
	U = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(U) <= uint32(x) {
		A = x
		goto e
	}
	V = U
	o = x
m:
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if W == 0 {
		A = o
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if X != 0 {
		goto n
	}
	y = V
o:
	z = o + 1
	if uint32(z) < uint32(y) {
		V = y
		o = z
		goto m
	}
	A = z
e:
	*(*int32)(unsafe.Add(a, uint32(l7))) = A
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(l5) < uint32(Z) {
		goto p
	}
	d = Z
q:
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if B != 0 {
		goto r
	}
	if uint32(d) <= uint32(c) {
		g = f
		h = e
		goto a
	}
	ao = 1
	ap = c + ao
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if (d-c)&ao != 0 {
		goto s
	}
	H = c
	I = f
	J = e
t:
	if d == ap {
		g = I
		h = J
		goto a
	}
	r = H + aq
	as = d - H
	at = I
	au = J
u:
	av = 1
	K = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	aZ = base.B2i32(K&255 == 10)
	if K&255 == 10 {
		goto v
	}
	aw = at + base.B2i32(-65 < K)
w:
	L = int32(*(*int8)(unsafe.Add(a, uint32(r+1))))
	a0 = base.B2i32(L&255 == 10)
	if L&255 == 10 {
		goto x
	}
	N = aw + base.B2i32(-65 < L)
y:
	ax = au + aZ + a0
	ay = 2
	az = as - ay
	if az != 0 {
		r = r + ay
		as = az
		at = N
		au = ax
		goto u
	}
	g = N
	h = ax
a:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
z:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a1 + l5
	goto g
h:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aF == 0 {
		goto z
	}
	goto i
k:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	T = R + aJ*l
	aK = *(*int32)(unsafe.Add(a, uint32(T)))
	m.T0[S].(func(*base.Module, int32, int32, int32))(m, aI, T, aG-l4+aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	u = aM
	goto l
n:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = W + aP*o
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Y = 1
	aR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.T0[X].(func(*base.Module, int32, int32, int32, int32, int32))(m, aO, p, aQ+Y, aR+Y, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)+8))
	y = aU
	goto o
p:
	d = l5
	goto q
r:
	if uint32(d) <= uint32(c) {
		g = f
		h = e
		goto a
	}
	aa = 1
	ab = c + aa
	if (d-c)&aa != 0 {
		goto A
	}
	C = c
	D = f
	E = e
B:
	if d == ab {
		g = D
		h = E
		goto a
	}
	q = B + C<<2
	af = d - C
	ag = D
	ah = E
C:
	ai = 2
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	aW = base.B2i32(aj == 10)
	if aj == 10 {
		goto D
	}
	ak = ag + ai
E:
	al = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aX = base.B2i32(al == 10)
	if al == 10 {
		goto F
	}
	F = ak
G:
	am = ah + aW + aX
	an = af - 2
	if an != 0 {
		q = q + 8
		af = an
		ag = F
		ah = am
		goto C
	}
	g = F
	h = am
	goto a
A:
	ac = 1
	ad = *(*int32)(unsafe.Add(a, uint32(B+c<<2)))
	aV = base.B2i32(ad == 10)
	if ad == 10 {
		goto H
	}
	ae = f + ac
I:
	C = ab
	D = ae
	E = aV + e
	goto B
H:
	ae = ac
	goto I
D:
	ak = ai
	goto E
F:
	F = 1
	goto G
s:
	G = int32(*(*int8)(unsafe.Add(a, uint32(c+aq))))
	aY = base.B2i32(G&255 == 10)
	if G&255 == 10 {
		goto J
	}
	ar = f + base.B2i32(-65 < G)
K:
	H = ap
	I = ar
	J = aY + e
	goto t
J:
	ar = 1
	goto K
v:
	aw = av
	goto w
x:
	N = av
	goto y
}
func Fn1312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, b, l, n, o, g, p, I, c, d, q, J, r, s, t, u int32
	var K, L, h, v, w, x, i, N, O, P, Q, R, S, T, j, U int32
	var V, W, X, y, Y, z, k, A, Z, aa, B, C, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, D, an, E, ao, ap, aq, F, ar int32
	var as, at, au, f int32
	var G, e int64
	_, _ = J, ac
	H = m.G0
	b = H - 20608
	m.G0 = b
	l = 20866056
	n = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	o = Fn28022(m, n)
	a = m.M
	g = 0
	if o == g {
		c = g
		goto d
	}
	p = Fn2994(m, 20866448, n, o)
	a = m.M
	if p == 0 {
		c = g
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = I
d:
	if c != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 0
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 4096
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 16416
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20524
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 20580
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 65533
	q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = q
	J = base.B2i32(d == 27)
	if d == 27 {
		goto k
	}
	r = q
l:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = r
	if d == 27 {
		goto m
	}
	s = 9139771
n:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	if d == 27 {
		goto o
	}
	t = 719
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	if d == 27 {
		goto q
	}
	u = 721
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	h = -1
	v = b + 12
	w = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 13 < uint32(w) {
		goto e
	}
	if int32(1)<<(uint(w)%32)&10752 == 0 {
		goto e
	}
	x = 0
	i = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if i == x {
		j = x
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+20))
	O = Fn1330(m, v, i, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = O
f:
	if j != 0 {
		f = h
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if U == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W == 8 {
		goto s
	}
t:
	y = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	if y == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	z = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	if uint32(Y) < uint32(z+k) {
		goto b
	}
	A = k << 2
	if A != 0 {
		goto u
	}
v:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aa + k
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if B != 0 {
		goto w
	}
x:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak == 8 {
		goto y
	}
z:
	F = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if F != 0 {
		goto A
	}
g:
	f = 0
c:
	m.G0 = b + 20608
	return f
i:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 4096
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = b + 16416
	goto j
k:
	r = 3
	goto l
m:
	s = 8388673
	goto n
o:
	t = 718
	goto p
q:
	u = 720
	goto r
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	S = Fn1330(m, v, l3, R)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		*(*int32)(unsafe.Add(a, uint32(l3)+24)) = Q
		j = S
		goto f
	}
a:
	return 0
s:
	X = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	if X == 0 {
		goto b
	}
	goto t
u:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	base.MemoryCopy(m, Z+z<<2, y, A)
	goto v
w:
	C = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, b+20580, b+8, C+B<<2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	af = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, ae, b+16416, af)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		f = h
		goto c
	}
	goto x
y:
	al = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	if al == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if uint32(am) < uint32(D+3) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	E = an + D
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	*(*uint8)(unsafe.Add(a, uint32(E)+2)) = uint8(ao)
	ap = int32(*(*uint16)(unsafe.Add(a, _consts[38])))
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aq + 3
h:
	goto z
A:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, ar, b+16416, F)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		f = h
		goto c
	}
	goto g
	goto g
}
func Fn1856(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, u, N, v, O, f, P, w, x, Q, R, n, y, S, z, T int32
	var o, p, q, r, U, A, c, V, b, W, g, B, X, C, Y, Z int32
	var aa, D, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, E, at, au, av, aw, e, h, i, j, s, t, d int32
	var F, G, ax, ay, az, aA, aB, aC, aD, H, aE, aF, aG, aH, aI, aJ int32
	var aK, I, aL, aM, aN, aO, aP, aQ, k, aR, J, aS, K, aT, aU, aV int32
	var aW, aX, L, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	_, _, _, _, _, _, _, _, _ = ac, af, ai, av, aG, aN, aZ, a1, a4
	l = 0
	u = 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != u {
		goto d
	}
	f = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P != 6 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	n = R
f:
	y = 16
	S = *(*int32)(unsafe.Add(a, uint32(n)+12))
	z = n + y
	T = Fn28022(m, z)
	a = m.M
	if S == T {
		goto g
	}
	o = f
	p = y
	q = 9
	r = 1
b:
	Fn9530(m, q, r, 0, p, o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return
g:
	A = 0
	c = Fn9269(m, z, 8992232, 8, A, A)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	b = Fn9464(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = 0
i:
	B = Fn9240(m, c, g+b, 16-g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 < B {
		goto j
	}
	Fn9443(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn9242(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto k
	}
	D = 8616910
l:
	Fn8929(m, 0, 2, D, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn9235(m, c, 3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
d:
	v = 1
	Fn9529(m, v, v)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		o = l
		p = l
		q = u
		r = l
		goto b
	}
a:
	return
e:
	w = 1
	x = Fn9547(m, f, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if x != 0 {
		n = x
		goto f
	}
	o = f
	p = 16
	q = 9
	r = w
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
m:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+104))
	af = Fn9253(m, c, 0, 2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ai = Fn9253(m, c, ae, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = Fn2089(m, ak, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto n
	}
o:
	E = 0
	Fn8929(m, E, 2, 8616747, E)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn9443(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = Fn9235(m, c, 3)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
j:
	C = g + B
	if C <= 15 {
		g = C
		goto i
	}
	goto m
k:
	D = 8616937
	goto l
p:
	e = ah - 16
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == h*(i*j) {
		goto c
	}
	s = 16
	t = -16711936
	d = 8
	F = int32(uint32((i^base.I32_rotr(i, s))&t)>>(uint(d)%32)) ^ base.I32_rotr(i, d)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32((j^base.I32_rotr(j, s))&t)>>(uint(d)%32)) ^ base.I32_rotr(j, d)
	G = int32(uint32((h^base.I32_rotr(h, s))&t)>>(uint(d)%32)) ^ base.I32_rotr(h, d)
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	ax = Fn2089(m, G, F)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto q
	}
r:
	H = 0
	Fn8929(m, H, 2, 8616747, H)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn9443(m, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn9235(m, c, 3)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
n:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ar = Fn2089(m, ao*ap, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto p
	}
	goto o
c:
	aP = Fn9490(m, e)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP
	k = 0
s:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = Fn9240(m, c, aR+k, e-k)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if 0 < J {
		goto t
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9443(m, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn9443(m, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = Fn9242(m, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto u
	}
	L = 8411799
v:
	Fn8929(m, 0, 2, L, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn9235(m, c, 3)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
w:
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aI*(aJ*aK) == e {
		goto c
	}
	I = 0
	Fn8929(m, I, 2, 8456861, I)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn9443(m, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = Fn9235(m, c, 3)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
q:
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aC = Fn2089(m, az*aA, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto w
	}
	goto r
x:
	a1 = Fn9235(m, c, 3)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[39]))
	a4 = Fn9574(m, l1, a3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(a6-8))) = b
	return
t:
	K = k + J
	if K < e {
		k = K
		goto s
	}
	goto x
u:
	L = 8411824
	goto v
}
func Fn1865(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, b, S, w, T, d, U, e, c, V, W, f, X, x, Y, i int32
	var j, y, z, A, g, B, h, C, Z, k, aa, l, ab, ac, ad, ae int32
	var D, af, ag, ah, n, ai, aj, ak, al, E, am, o, an, ao, ap, aq int32
	var F, ar, p, as, at, au, av, G, aw, q, ax, ay, az, aA, H, aB int32
	var r, aC, aD, aE, aF, I, aG, s, aH, aI, aJ, aK, J, aL, t, aM int32
	var K, aN, aO, L, N, aP, aQ, O, aR, aS, aT, aU, aV, aW, u, aX int32
	var P, v, aY, Q, aZ, a0 int32
	R = m.G0
	b = R - 32
	m.G0 = b
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if S != 9 {
		goto l
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[40]))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 8 {
		goto m
	}
	k = c
n:
	if k != 0 {
		goto o
	}
	Fn9530(m, 9, 1, 0, 18, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
l:
	w = 9
	Fn9529(m, w, w)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		goto b
	}
a:
	return
e:
	n = l0 + 80
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ai == 4 {
		goto p
	}
	ak = Fn9553(m, n, b+24, 3)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto f
	}
	E = 0
	Fn9530(m, 9, 3, E, E, n)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
o:
	ag = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn9530(m, 3, 1, ag+16, 0, e)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
c:
	l = l0 - -64
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ab == 4 {
		goto q
	}
	ad = Fn9553(m, l, b+28, 2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto e
	}
	D = 0
	Fn9530(m, 9, 2, D, D, l)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
m:
	if c == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if f == c {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if X&1 != 0 {
		goto r
	}
	A = f
s:
	g = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(g == c)
	if g == c {
		h = B
		goto d
	}
	if g != 0 {
		A = g
		goto s
	}
	h = B
d:
	C = h
t:
	if C != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[40]))
	k = Z
	goto n
r:
	x = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if x == 0 {
		goto u
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+288))
	i = Y
	j = x - 1
v:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	z = base.B2i32(y == c)
	if y == c {
		h = z
		goto d
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto v
	}
	h = z
	goto d
u:
	C = 0
	goto t
q:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	goto e
f:
	o = l0 + 96
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if an == 4 {
		goto w
	}
	ap = Fn9553(m, o, b+20, 4)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto g
	}
	F = 0
	Fn9530(m, 9, 4, F, F, o)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
p:
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aj
	goto f
g:
	p = l0 + 112
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if as == 4 {
		goto x
	}
	au = Fn9553(m, p, b+16, 5)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto h
	}
	G = 0
	Fn9530(m, 9, 5, G, G, p)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
w:
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ao
	goto g
h:
	q = l0 + 128
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if ax == 4 {
		goto y
	}
	az = Fn9553(m, q, b+12, 6)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto i
	}
	H = 0
	Fn9530(m, 9, 6, H, H, q)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
x:
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at
	goto h
i:
	r = l0 + 144
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if aC == 4 {
		goto z
	}
	aE = Fn9553(m, r, b+8, 7)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto j
	}
	I = 0
	Fn9530(m, 9, 7, I, I, r)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
y:
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	goto i
j:
	s = l0 + 160
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+168)))
	if aH == 4 {
		goto A
	}
	aJ = Fn9553(m, s, b+4, 8)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto k
	}
	J = 0
	Fn9530(m, 9, 8, J, J, s)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
z:
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	goto j
k:
	t = l0 + 176
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if aM == 4 {
		goto B
	}
	aN = Fn9553(m, t, b, 9)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto C
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	O = aQ
D:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR-8)))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aX = base.I32_rem_s(u, int32(360))
	if u < 0 {
		goto E
	}
	P = u
F:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aY = base.I32_rem_s(v, int32(360))
	if v < 0 {
		goto G
	}
	Q = v
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2131(m, aS, aT, aU, aV, aW, P, Q, aZ, O)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
A:
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	goto k
B:
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	O = K
	goto D
C:
	L = 9
	N = 0
	Fn9530(m, L, L, N, N, t)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
E:
	P = aX
	goto F
G:
	Q = aY
	goto H
}
func Fn1879(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, P, j, B, Q, C, R, s, S, T, D, E, U, F, G, H int32
	var I, V, c, J, W, X, f, b, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, t, ao, ap, k, aq, ar, as, at int32
	var au, av, l, aw, u, ax, n, ay, v, az, o, aA, w, aB, p, aC int32
	var x, aD, q, aE, y, aF, r, aG, z, aH, K, aI, L, aJ, g, h int32
	var i, aK, d, e, aL, aM, N, aN, aO, aP, aQ, aR, O, aS int32
	var aT, aU int64
	_, _ = as, aP
	A = 0
	P = m.G0
	j = P - 16
	m.G0 = j
	B = 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Q != B {
		goto i
	}
	s = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S == 6 {
		goto j
	}
	D = 1
	E = Fn9547(m, s, D)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if E != 0 {
		c = E
		goto f
	}
	F = s
	G = 9
	H = D
	I = 4
k:
	Fn9530(m, G, H, 0, I, F)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	m.G0 = j + 16
	return
f:
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if J < 0 {
		goto l
	}
	f = J
m:
	if uint32(f) < 12 {
		goto g
	}
	b = c + 16
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c+18))))
	if Y^25703|(Z^50) != 0 {
		goto n
	}
	q = Fn2032(m, f, b, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	y = Fn1992(m, q)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if y != 0 {
		d = q
		e = y
		goto c
	}
	g = q
	h = y
	i = 9191765
e:
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	Fn8929(m, 0, 2, 8495232, j)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	d = g
	e = h
c:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.T0[aL].(func(*base.Module, int32))(m, d)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if e != 0 {
		goto o
	}
b:
	N = 0
	Fn8929(m, N, 2, 9001000, N)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
i:
	C = 1
	Fn9529(m, C, C)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		F = A
		G = B
		H = A
		I = 0
		goto k
	}
a:
	return
j:
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	c = T
	goto f
l:
	Fn9538(m, 1, 8751287, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = X
	goto m
g:
	O = 0
	Fn8929(m, O, 2, 8495176, O)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
o:
	aO = *(*int32)(unsafe.Add(a, _consts[40]))
	aP = Fn9574(m, l1, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aR-8))) = e
	goto d
p:
	L = 0
	Fn8929(m, L, 2, 8887381, L)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
q:
	K = 0
	Fn8929(m, K, 2, 8887347, K)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
r:
	r = Fn2032(m, f, b, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	z = Fn1980(m, r)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if z != 0 {
		d = r
		e = z
		goto c
	}
	g = r
	h = z
	i = 9065889
	goto e
n:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	ab = int32(*(*uint16)(unsafe.Add(a, _consts[41])))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c+18))))
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if aa^ab|(ac^ad) != 0 {
		goto s
	}
	n = Fn2032(m, f, b, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	v = Fn2072(m, n)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if v != 0 {
		d = n
		e = v
		goto c
	}
	g = n
	h = v
	i = 9099622
	goto e
t:
	p = Fn2032(m, f, b, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	x = Fn1999(m, p)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if x != 0 {
		d = p
		e = x
		goto c
	}
	g = p
	h = x
	i = 9101033
	goto e
u:
	o = Fn2032(m, f, b, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	w = Fn2081(m, o)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if w != 0 {
		d = o
		e = w
		goto c
	}
	g = o
	h = w
	i = 9095561
	goto e
s:
	aT = *(*int64)(unsafe.Add(a, uint32(b)))
	aU = *(*int64)(unsafe.Add(a, _consts[43]))
	if aT == aU {
		goto u
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	af = int32(*(*uint16)(unsafe.Add(a, _consts[44])))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c+18))))
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if ae^af|(ag^ah) == 0 {
		goto t
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	aj = int32(*(*uint16)(unsafe.Add(a, _consts[46])))
	if ai == aj {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	al = *(*int32)(unsafe.Add(a, _consts[47]))
	if ak == al {
		goto v
	}
w:
	t = Fn9175(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if t != 0 {
		goto x
	}
h:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if au != 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = Fn2032(m, av, b, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	u = Fn2103(m, l)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if u != 0 {
		d = l
		e = u
		goto c
	}
	g = l
	h = u
	i = 9065888
	goto e
v:
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	an = *(*int32)(unsafe.Add(a, _consts[48]))
	if am == an {
		goto q
	}
	goto w
x:
	ap = m.G0
	k = ap - 80
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	aq = Fn7664(m, k+12)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.G0 = k + 80
	as = Fn9235(m, t, 3)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if aq == 0 {
		goto p
	}
	goto h
	goto h
}
func Fn1944(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ad, b, ae, B, af, f, ag, g, c, ah, ai, h, aj, C, ak, p int32
	var q, D, E, F, i, G, j, H, I, r, al, d, e, am, an, k int32
	var ao, J, ap, s, t, K, L, N, l, O, n, P, aq, u, Q, ar int32
	var R, S, T, as, at, au, o, v, av, aw, ax, ay, U, az, aA, aB int32
	var w, aC, aD, aE, aF, V, aG, x, aH, aI, aJ, aK, W, aL, y, aM int32
	var aN, aO, aP, X, aQ, z, aR, aS, aT, aU, Y, aV, A, aW, Z, aX int32
	var aY, aa, aZ, a0, ab, a1, ac, a2, a3, a4, a5, a6, a7, a8, a9 int32
	ad = m.G0
	b = ad - 32
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ae != 8 {
		goto m
	}
	g = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[40]))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ah == 8 {
		goto n
	}
	r = c
o:
	if r != 0 {
		goto p
	}
	Fn9530(m, 9, 1, 0, 18, g)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
m:
	B = 8
	Fn9529(m, B, B)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = 0
	Fn9530(m, 1, f, f, f, f)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		goto b
	}
a:
	return
f:
	w = l0 + 96
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aC == 4 {
		goto q
	}
	aE = Fn9553(m, w, b+8, 4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto g
	}
	V = 0
	Fn9530(m, 9, 4, V, V, w)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
p:
	aA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn9530(m, 3, 1, aA+16, 0, g)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
c:
	v = l0 + 80
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if av == 4 {
		goto r
	}
	ax = Fn9553(m, v, b+12, 3)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto f
	}
	U = 0
	Fn9530(m, 9, 3, U, U, v)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
s:
	at = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Fn9530(m, 3, 2, at+16, 0, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
h:
	Fn9530(m, 9, R, 0, T, S)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
t:
	Q = l0 - -64
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ar == 8 {
		o = Q
		goto c
	}
	R = 2
	S = Q
	T = 18
	goto h
i:
	e = l0 - -64
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if am == 8 {
		goto u
	}
	u = d
v:
	if u != 0 {
		goto s
	}
	R = 2
	S = e
	T = 18
	goto h
n:
	if c == 0 {
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if h == c {
		d = c
		goto i
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aj&1 != 0 {
		goto w
	}
	F = h
x:
	i = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.B2i32(i == c)
	if i == c {
		j = G
		goto d
	}
	if i != 0 {
		F = i
		goto x
	}
	j = G
d:
	H = j
y:
	I = *(*int32)(unsafe.Add(a, _consts[40]))
	if H != 0 {
		d = I
		goto i
	}
	r = I
	goto o
w:
	C = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if C == 0 {
		goto z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+288))
	p = ak
	q = C - 1
A:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	E = base.B2i32(D == c)
	if D == c {
		j = E
		goto d
	}
	if q != 0 {
		p = p + 4
		q = q - 1
		goto A
	}
	j = E
	goto d
z:
	H = 0
	goto y
u:
	if d == 0 {
		o = e
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	k = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if k == d {
		o = e
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ao&1 != 0 {
		goto B
	}
	N = k
C:
	l = *(*int32)(unsafe.Add(a, uint32(N)+8))
	O = base.B2i32(l == d)
	if l == d {
		n = O
		goto e
	}
	if l != 0 {
		N = l
		goto C
	}
	n = O
e:
	P = n
D:
	if P != 0 {
		o = e
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, _consts[40]))
	u = aq
	goto v
B:
	J = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if J == 0 {
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)+288))
	s = ap
	t = J - 1
F:
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	L = base.B2i32(K == d)
	if K == d {
		n = L
		goto e
	}
	if t != 0 {
		s = s + 4
		t = t - 1
		goto F
	}
	n = L
	goto e
E:
	P = 0
	goto D
r:
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	goto f
g:
	x = l0 + 112
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aH == 4 {
		goto G
	}
	aJ = Fn9553(m, x, b+28, 5)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto j
	}
	W = 0
	Fn9530(m, 9, 5, W, W, x)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
q:
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	goto g
j:
	y = l0 + 128
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if aM == 4 {
		goto H
	}
	aO = Fn9553(m, y, b+24, 6)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto k
	}
	X = 0
	Fn9530(m, 9, 6, X, X, y)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
G:
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aI
	goto j
k:
	z = l0 + 144
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if aR == 4 {
		goto I
	}
	aT = Fn9553(m, z, b+20, 7)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto l
	}
	Y = 0
	Fn9530(m, 9, 7, Y, Y, z)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
H:
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aN
	goto k
l:
	A = l0 + 160
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+168)))
	if aW == 4 {
		goto J
	}
	aX = Fn9553(m, A, b+16, 8)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto K
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = a0
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = 8
	a2 = *(*int32)(unsafe.Add(a, uint32(a1-ac)))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3-ac)))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn2138(m, a2, a4, a5, a6, a7, a8, a9, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
I:
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aS
	goto l
J:
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	ab = Z
	goto L
K:
	aa = 0
	Fn9530(m, 9, 8, aa, aa, A)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2245(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, c, r, f, d, s, e, t, u, h, v, w, i, g, x, j int32
	var y, z, n, A, k, B, o, F, l, p, q, C, D, G, H, I int32
	var b, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au int32
	E = m.G0
	c = E - 16
	m.G0 = c
	r = 56
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = int32(uint32(f)>>3) & 63
	if uint32(d) < uint32(r) {
		s = r
	} else {
		s = 120
	}
	e = s - d
	t = e << 3
	u = t + f
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = u
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = h + int32(uint32(e)>>29) + base.B2i32(uint32(u) < uint32(t))
	v = 16
	w = -16711936
	i = 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = int32(uint32((f^base.I32_rotr(f, v))&w)>>(uint(i)%32)) ^ base.I32_rotr(f, i)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = int32(uint32((h^base.I32_rotr(h, v))&w)>>(uint(i)%32)) ^ base.I32_rotr(h, i)
	g = 64 - d
	if uint32(g) <= uint32(e) {
		x = l1 + 40
		if g != 0 {
			base.MemoryCopy(m, x+d, int32(20768272), g)
		} else {
		}
		Fn2244(m, l1, x)
		a = m.M
		if uint32(d^127) < uint32(e) {
			j = g
			for {
				Fn2244(m, l1, j+20768272)
				a = m.M
				y = j - -64
				if uint32(j+127) < uint32(e) {
					j = y
					continue
				}
				break
				break
			}
			z = y
		} else {
			z = g
		}
		n = z
		A = 0
	} else {
		n = 0
		A = d
	}
	k = l1 + 40
	B = e - n
	if B != 0 {
		base.MemoryCopy(m, A+k, n+20768272, B)
	} else {
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = o - -64
	F = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = F + base.B2i32(4294967231 < uint32(o))
	l = int32(uint32(o)>>3) & 63
	if 56 <= uint32(l) {
		p = 64 - l
		if p != 0 {
			base.MemoryCopy(m, l+k, c+8, p)
		} else {
		}
		Fn2244(m, l1, k)
		a = m.M
		q = p
		C = 0
	} else {
		q = 0
		C = l
	}
	D = 8 - q
	if D != 0 {
		base.MemoryCopy(m, C+k, c+8+q, D)
	} else {
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(G)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 8
	J = int32(uint32(I) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(L)
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = int32(uint32(O) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(R)
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = int32(uint32(T) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(W)
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = int32(uint32(Y) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(ab)
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = int32(uint32(ad) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(ag)
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+22)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aj = int32(uint32(ai) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(al)
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+26)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(am)
	an = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ao = int32(uint32(an) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+31)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(aq)
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+30)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	at = int32(uint32(as) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*uint8)(unsafe.Add(a, uint32(l0)+31)) = uint8(au)
	base.MemoryFill(m, l1, int32(0), int32(104))
	m.G0 = c + 16
	return
}
func Fn2474(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, ah, b, x, ai, n, aj, ak, y, z, al, o, p, am, an, ao int32
	var A, B, ap, C, q, aq, ar, D, E, as, F, G, H, I, h, at int32
	var au, av, aw, ax, J, ay, i, K, L, az, N, O, P, e, j, Q int32
	var aA, aB, R, aC, aD, aE, aF, S, aG, k, T, U, aH, V, W, X int32
	var f, l, Y, aI, aJ, Z, aK, aL, aM, aN, aa, aO, aP, ab, aQ, ac int32
	var ad, c, aR, aS, aT, aU, aV, aW, aX, aY, ae, d, aZ, af, a0, ag int32
	var a1, r, s, t, u, v, w, a2 int32
	g = 0
	ah = m.G0
	b = ah - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(x-5) <= 4294967293 {
		goto o
	}
	n = l0 + 48
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aj == 6 {
		goto p
	}
	y = 1
	z = Fn9547(m, n, y)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if z == 0 {
		r = n
		s = y
		goto e
	}
	o = z
q:
	p = l0 - -64
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if an == 6 {
		goto r
	}
	A = 2
	B = Fn9547(m, p, A)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if B == 0 {
		r = p
		s = A
		goto e
	}
	C = B
s:
	q = l0 + 80
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aq == 6 {
		goto t
	}
	D = 3
	E = Fn9547(m, q, D)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if E == 0 {
		r = q
		s = D
		goto e
	}
	F = E
u:
	if x == 3 {
		h = 0
		goto g
	}
	G = l0 + 96
	H = 7
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if I == H {
		h = G
		goto g
	}
	if I != 1 {
		goto v
	}
	h = 0
g:
	Fn2376(m, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn2460(m, 0, b+28, F+16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto h
	}
	aw = Fn2460(m, 0, b+24, C+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if h != 0 {
		goto w
	}
x:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ab = Fn2473(m, aO, aP, o+16, am, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if ab != 0 {
		goto y
	}
z:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 0 < ac {
		c = ac
		goto d
	}
i:
	af = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if af != 0 {
		goto A
	}
j:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ag == 0 {
		goto k
	}
	Fn26195(m, ag)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
k:
	m.G0 = b + 32
	return
f:
	Fn9530(m, w, v, 0, u, t)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto k
o:
	Fn9529(m, 3, 4)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		t = g
		u = g
		v = g
		w = 1
		goto f
	}
a:
	return
e:
	t = r
	u = 4
	v = s
	w = 9
	goto f
p:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	o = ak
	goto q
r:
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	C = ao
	goto s
t:
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	F = ar
	goto u
v:
	t = G
	u = H
	v = 4
	w = 9
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto i
d:
	if uint32(c) <= 31 {
		goto B
	}
	if uint32(c+128) <= 8 {
		goto C
	}
	if uint32(c-65536) <= 34 {
		goto D
	}
	if uint32(c-65792) <= 32 {
		goto E
	}
	if uint32(c-66048) <= 13 {
		goto F
	}
	if uint32(c-66304) <= 21 {
		goto G
	}
	if uint32(c-66560) <= 8 {
		goto H
	}
	if c&-2 == 66816 {
		goto I
	}
	ae = 9007263
J:
	d = ae
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn2456(m, 0, c, 8577432, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto i
l:
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	c = ad
	goto d
w:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if ay == 0 {
		goto c
	}
	i = Fn11258(m, J, 8446078, 10)
	a = m.M
	if i == 0 {
		goto m
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if K == 10 {
		goto K
	}
	N = i
	O = K
L:
	if O&255 != 6 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(N)))
	e = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if 127 < uint32(e) {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Q = b + 20
	aA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aA <= 0 {
		goto M
	}
n:
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 0 < S {
		c = S
		goto d
	}
m:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	k = Fn11258(m, aG, 8446069, 8)
	a = m.M
	if k == 0 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if T == 10 {
		goto N
	}
	V = k
	W = T
O:
	if W&255 != 6 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(V)))
	f = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if 127 < uint32(f) {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Y = b + 20
	aI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aI <= 0 {
		goto P
	}
c:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 0 < aa {
		c = aa
		goto d
	}
	goto x
K:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	N = L + 8
	O = az
	goto L
M:
	aB = *(*int32)(unsafe.Add(a, uint32(j)+24))
	R = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = int32(*(*int8)(unsafe.Add(a, uint32(R)+71)))
	if e <= aC {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	goto n
S:
	if e != 0 {
		goto T
	}
U:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+66)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(j)+61)) = uint8(e)
	goto n
Q:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(R)+70)))
	if aD <= e {
		goto S
	}
	goto R
T:
	aE = *(*int32)(unsafe.Add(a, uint32(j)+20))
	base.MemoryCopy(m, aE, P+16, e)
	goto U
N:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	V = U + 8
	W = aH
	goto O
P:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aK = int32(*(*int8)(unsafe.Add(a, uint32(Z)+71)))
	if f <= aK {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 1
	goto c
X:
	if f != 0 {
		goto Y
	}
Z:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+66)) = uint8(aN)
	*(*uint8)(unsafe.Add(a, uint32(l)+61)) = uint8(f)
	goto c
V:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(Z)+70)))
	if aL <= f {
		goto X
	}
	goto W
Y:
	aM = *(*int32)(unsafe.Add(a, uint32(l)+20))
	base.MemoryCopy(m, aM, X+16, f)
	goto Z
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	goto z
B:
	aR = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[49])))
	d = aR
	goto b
C:
	aS = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[50])))
	d = aS
	goto b
D:
	aT = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[51])))
	d = aT
	goto b
E:
	aU = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[52])))
	d = aU
	goto b
F:
	aV = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[53])))
	d = aV
	goto b
G:
	aW = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[54])))
	d = aW
	goto b
H:
	aX = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[55])))
	d = aX
	goto b
I:
	aY = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[56])))
	ae = aY
	goto J
A:
	Fn26195(m, af)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn2583(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, Y, c, Z, aa, x, ab, l, ac, ad, y, z, ae, n, o, af int32
	var ag, ah, A, ai, aj, B, C, D, E, F, G, H, ak, I, al, am int32
	var an, ao, ap, p, aq, b, q, ar, J, i, K, as, at, e, au, av int32
	var L, r, N, aw, ax, O, P, ay, s, az, Q, t, R, u, aA, aB int32
	var aC, S, aD, T, aE, aF, aG, aH, d, f, aI, j, aJ, aK, aL, aM int32
	var aN, g, k, U, aO, aP, aQ, aR, aS, aT, aU, aV, V, v, aW, w int32
	var aX, W, aY, aZ, a0, a1, a2, X, a3, a4, a5, a6 int32
	_, _, _, _, _ = au, aO, aQ, a3, a5
	h = 0
	Y = m.G0
	c = Y - 144
	m.G0 = c
	Fn2376(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aa != 2 {
		goto k
	}
	l = l0 + 48
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ac == 6 {
		goto l
	}
	y = 1
	z = Fn9547(m, l, y)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if z != 0 {
		n = z
		goto d
	}
	B = l
	C = y
	D = 4
m:
	E = D
	F = B
	G = C
	H = 9
n:
	Fn9530(m, H, G, 0, E, F)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
o:
	m.G0 = c + 144
	return
a:
	return
e:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = I
	al = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 24309316
	am = Fn2395(m, c+72, n+16, af, c+136)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == -1 {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+140))
	aq = m.G0
	b = aq - 240
	m.G0 = b
	q = c + 8
	ar = 2
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(ar)
	*(*int32)(unsafe.Add(a, uint32(q))) = 24309316
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = J
	i = b + 124
	base.MemoryFill(m, i, J, int32(112))
	K = Fn24779(m, c+72, i, b+236)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if 0 < at {
		goto b
	}
	e = b + 12
	base.MemoryFill(m, e, int32(0), int32(112))
	au = Fn26859(m, i, 8533839, e, b+236)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	L = b + 8
	r = b + 236
	N = 0
	if r != 0 {
		goto q
	}
r:
	u = 0
f:
	if p < 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if 0 < aA {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p < aB {
		goto s
	}
g:
	Fn26834(m, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
b:
	Fn26834(m, K)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn26834(m, i)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.G0 = b + 240
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	v = base.I32_extend16_s(V)
	if V&17 != 0 {
		w = I
		goto h
	}
	if v&2 != 0 {
		goto t
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	w = aW
h:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if v < 0 {
		goto u
	}
	W = v >> 5
v:
	aY = Fn2370(m, w, W, c+136)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, _consts[57])) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if 0 < a1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aY
	X = 262
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = X
	a3 = Fn26714(m, c+8)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
y:
	a5 = Fn26714(m, c+72)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto o
k:
	x = 2
	Fn9529(m, x, x)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	E = h
	F = h
	G = h
	H = 1
	goto n
d:
	o = l0 - -64
	af = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ag == 4 {
		goto z
	}
	A = 2
	ai = Fn9553(m, o, c+140, A)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto e
	}
	B = o
	C = A
	D = 0
	goto m
l:
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	n = ad
	goto d
z:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ah
	goto e
p:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+136))
	Fn2381(m, ao, 9174817)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto y
q:
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 0 < aw {
		u = N
		goto f
	}
	if e != 0 {
		goto A
	}
	R = 1
B:
	*(*int32)(unsafe.Add(a, uint32(r))) = R
	goto r
A:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if O&-268435456 == -536870912 {
		goto C
	}
	Q = 0
	t = N
D:
	if L != 0 {
		goto E
	}
F:
	if t != 0 {
		u = t
		goto f
	}
	R = 17
	goto B
C:
	P = O & 268435455
	if P != 0 {
		goto G
	}
	s = 24327688
H:
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	Q = az
	t = s + 4
	goto D
G:
	ay = *(*int32)(unsafe.Add(a, uint32(ax+20)+4))
	s = ay + P<<2
	goto H
E:
	*(*int32)(unsafe.Add(a, uint32(L))) = Q
	goto F
s:
	S = *(*int32)(unsafe.Add(a, uint32(u+p<<2)))
	Fn26834(m, e)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if S < 0 {
		goto b
	}
	T = Fn26859(m, K, 8547178, 0, b+236)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if aF <= 0 {
		goto I
	}
J:
	Fn26834(m, T)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	aG = Fn26849(m, T, S, b+8, b+236)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	d = b + 12
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aI = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if j == 0 {
		goto K
	}
	if f < -1 {
		goto c
	}
	if 0&base.B2i32(f == -1) != 0 {
		goto c
	}
	if f == -1 {
		goto L
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(j+f<<1))))
	if aK != 0 {
		goto c
	}
	g = f
	k = 8
i:
	if g <= 1023 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	U = k | -32
N:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g + 1
j:
	aO = Fn26721(m, q, d)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn26714(m, d)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	goto J
K:
	aJ = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aJ)
	goto j
L:
	if f != -1 {
		g = f
		k = 8
		goto i
	}
	aM = Fn26959(m, j)
	a = m.M
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	g = aM
	k = aN
	goto i
c:
	aL = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aL)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto j
M:
	U = k&31 | g<<5
	goto N
t:
	w = c + 14
	goto h
u:
	W = aX
	goto v
w:
	Fn2377(m, 0, 9174858)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	X = 2
	goto x
}
func Fn2671(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, u, b, v, w, x, y, n, z, A, B, h, f, C, o, D int32
	var p, E, F, G, H, c, I, J, K, L, N, d, O, P, Q, R int32
	var e, i, S, q, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, j, ai, aj, k, r, ak, al, am, an, ao, ap, s, aq int32
	var ar, as, at, au, t, l, av, aw, ax, ay, az, aA, aB int32
	var aC float64
	_, _, _, _, _, _ = I, aa, am, av, ax, aA
	g = 0
	u = m.G0
	b = u - 304
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = g
	Fn2376(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	y = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 288
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 284
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 296
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 292
	if x == 8 {
		goto f
	}
	n = 0
g:
	z = Fn9566(m, w, n, 8554364, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+284))
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	f = h - 16
	Fn2376(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = h - 8
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if D == 0 {
		goto h
	}
	F = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+224)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 24309316
	G = *(*int32)(unsafe.Add(a, uint32(b)+292))
	H = *(*int32)(unsafe.Add(a, uint32(b)+288))
	c = h - 12
	I = Fn2395(m, b+220, G, H, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[57])) = K
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < L {
		goto i
	}
	d = Fn25472(m, 112)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d != 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < ah {
		goto c
	}
k:
	j = Fn23241(m, b+120)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn23259(m, j, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	k = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+60)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 23897620
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 4294967295
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	am = m.T0[al].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, r, j, b+56, b+40, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < ao {
		goto l
	}
	s = Fn2396(m, b+56, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[57])) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < as {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	au = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if au&64 != 0 {
		goto n
	}
	t = 262
o:
	l = t
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	av = Fn26714(m, b+56)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn23248(m, j)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
e:
	aA = Fn26714(m, b+220)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
b:
	m.G0 = b + 304
	return
a:
	return
f:
	n = l0 + 16
	goto g
h:
	p = 0
	Fn11878(m, p, 8598123, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	Fn2384(m, f, 8928028)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
c:
	Fn2384(m, f, 8926845)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
j:
	aC = *(*float64)(unsafe.Add(a, uint32(b)+296))
	P = Fn26747(m, b+220)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = P
	R = m.G0
	e = R - 112
	m.G0 = e
	i = Fn23242(m, e+16, aC)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	q = Fn25472(m, 20)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if q != 0 {
		goto p
	}
	Fn23509(m, d, i, 0, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
q:
	aa = Fn23248(m, i)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 23892348
	m.G0 = e + 112
	ac = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad <= 0 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	m.T0[af].(func(*base.Module, int32))(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto c
p:
	U = *(*int32)(unsafe.Add(a, uint32(b+216)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U
	V = Fn23032(m, q, e+12, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn23509(m, d, i, V, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Y
	goto q
l:
	Fn2384(m, f, 8926845)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	l = k
	goto d
m:
	Fn2384(m, f, 9165414)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	l = k
	goto d
n:
	t = 6
	goto o
}
func Fn3181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, q, ad, r, s, ae, t, u, af, v, ag, ah, ai, w, x, y int32
	var z, A, B, C, D, h, j, k, d, l, E, F, b, e, f, G int32
	var c, H, I, J, K, aj, L, N, O, P, Q, ak, al, am, n, R int32
	var o, an, S, i, T, U, V, W, X, Y, ao, Z, ap, aq, ar, as int32
	var p, aa, ab, ac int32
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g
	q = 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if ad == q {
		goto f
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if x != 0 {
		goto h
	}
	A = g
	B = g
	C = g
	D = 0
i:
	h = w
	j = D
	k = A
	d = B
	l = C
b:
	if j == 0 {
		goto j
	}
	b = k
	e = l
k:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l1 != 0 {
		goto l
	}
	c = G<<8 + d
m:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H == 0 {
		goto n
	}
	I = c - 56320
	if uint32(I) <= 1023 {
		goto o
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if N == L {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e) < uint32(O+b) {
		goto q
	}
	Q = O << 2
	if Q != 0 {
		goto r
	}
s:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = al + am
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(n) < uint32(R) {
		b = n
		e = R
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d + 1
	return 15
c:
	ac = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ac
	return ac
d:
	return ab
f:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == r {
		ab = q
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ae) < uint32(t+u) {
		goto t
	}
	v = t << 2
	if v != 0 {
		goto u
	}
v:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ah + ai
	goto g
t:
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(af)
	return 15
u:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ag+u<<2, s, v)
	goto v
w:
	A = y
	B = x - 1
	C = z
	D = 1
	goto i
h:
	if uint32(l3) <= uint32(w) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if !(uint32(z) <= uint32(y)) {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		goto w
	}
	return 15
x:
	aa = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = W + 1
	ab = aa
	goto d
a:
	h = p
	j = 0
	k = b
	l = e
	goto b
y:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X == 0 {
		goto z
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e) < uint32(Y+b) {
		goto A
	}
	Z = Y << 2
	if Z != 0 {
		goto B
	}
C:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aq + ar
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = as
	goto a
e:
	V = i + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(l3) <= uint32(V) {
		goto x
	}
	h = i
	j = 1
	k = T
	d = W
	l = U
	goto b
j:
	if uint32(l3) <= uint32(h) {
		goto D
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(E) < uint32(F) {
		i = h
		T = E
		U = F
		goto e
	}
	return 15
D:
	return 0
n:
	o = f + 1
	if c&-2048 != 55296 {
		goto E
	}
	S = 56320
	if c&S == S {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	if uint32(l3) <= uint32(o) {
		goto c
	}
	i = o
	T = b
	U = e
	goto e
l:
	c = d<<8 | G
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	J = H<<10 + I - 56557568
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = J
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + K
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aj+b<<2))) = J
	p = f + K
	goto a
p:
	return 1
q:
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d + P
	return 15
r:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ak+b<<2, N, Q)
	goto s
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(an+b<<2))) = c
	p = o
	goto a
z:
	return 1
A:
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(ao)
	return 15
B:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ap+b<<2, X, Z)
	goto C
}
func Fn3868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aA, ab, ac, h, t, ad, Q, ae, R, C, aB, aC, w, af, D, j int32
	var k, E, ag, ah, i, u, ai, S, aj, T, U, aD, x, ak, F, l int32
	var n, G, V, y, f, al, am, an, ao, v, ap, aq, ar, W, as, X int32
	var Y, aE, z, at, H, o, p, I, au, g, q, av, aw, ax, Z, ay int32
	var aa, J, aF, aG, A, az, K, r, s, L, B, N, O, P, c, b int32
	var d, e int32
	aA = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch aA - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(y) < 2 {
		goto g
	}
	f = V + 2
	al = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	am = 8
	an = (al<<(uint(am)%32) | int32(uint32(al)>>(uint(am)%32))) & 65535
	if an != 65279 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	au = y - 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = au
	g = f
	q = au
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	av = 0
	aw = base.B2i32(l3 != av)
	ax = q & -2
	Z = g + ax
	if l3 == av {
		goto l
	}
	if ax == 0 {
		r = l2
		s = g
		L = aw
		goto b
	}
	ay = l2 + l3<<2
	aa = l2
	J = g
m:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(J+1))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aF | aG<<8
	A = aa + 4
	az = base.B2i32(uint32(A) < uint32(ay))
	K = J + 2
	if uint32(Z) <= uint32(K) {
		r = A
		s = K
		L = az
		goto b
	}
	if uint32(A) < uint32(ay) {
		aa = A
		J = K
		goto m
	}
	r = A
	s = K
	L = az
b:
	if s != Z {
		c = r
		b = s
		d = g
		e = q
		goto a
	}
	if q&1 == 0 {
		c = r
		b = s
		d = g
		e = q
		goto a
	}
	if L == 0 {
		c = r
		b = s
		d = g
		e = q
		goto a
	}
	B = r
	N = g
	O = Z
	P = q
c:
	*(*int32)(unsafe.Add(a, uint32(B))) = -1
	c = B + 4
	b = O + 1
	d = N
	e = P
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + e - b
	return (c - l2) >> 2
i:
	ag = 0
	ah = base.B2i32(l3 != ag)
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = u & -2
	S = i + ai
	if l3 == ag {
		goto n
	}
	if ai == 0 {
		l = l2
		n = i
		G = ah
		goto d
	}
	aj = l2 + l3<<2
	T = l2
	U = i
o:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	*(*int32)(unsafe.Add(a, uint32(T))) = aD
	x = T + 4
	ak = base.B2i32(uint32(x) < uint32(aj))
	F = U + 2
	if uint32(S) <= uint32(F) {
		l = x
		n = F
		G = ak
		goto d
	}
	if uint32(x) < uint32(aj) {
		T = x
		U = F
		goto o
	}
	l = x
	n = F
	G = ak
d:
	if n != S {
		c = l
		b = n
		d = i
		e = u
		goto a
	}
	if u&1 == 0 {
		c = l
		b = n
		d = i
		e = u
		goto a
	}
	if G != 0 {
		B = l
		N = i
		O = S
		P = u
		goto c
	}
	c = l
	b = n
	d = i
	e = u
	goto a
h:
	ab = 0
	ac = base.B2i32(l3 != ab)
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = t & -2
	Q = h + ad
	if l3 == ab {
		goto p
	}
	if ad == 0 {
		j = l2
		k = h
		E = ac
		goto e
	}
	ae = l2 + l3<<2
	R = l2
	C = h
q:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(C+1))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*int32)(unsafe.Add(a, uint32(R))) = aB | aC<<8
	w = R + 4
	af = base.B2i32(uint32(w) < uint32(ae))
	D = C + 2
	if uint32(Q) <= uint32(D) {
		j = w
		k = D
		E = af
		goto e
	}
	if uint32(w) < uint32(ae) {
		R = w
		C = D
		goto q
	}
	j = w
	k = D
	E = af
e:
	if k != Q {
		c = j
		b = k
		d = h
		e = t
		goto a
	}
	if t&1 == 0 {
		c = j
		b = k
		d = h
		e = t
		goto a
	}
	if E != 0 {
		B = j
		N = h
		O = Q
		P = t
		goto c
	}
	c = j
	b = k
	d = h
	e = t
	goto a
p:
	j = l2
	k = h
	E = ac
	goto e
n:
	l = l2
	n = i
	G = ah
	goto d
g:
	g = V
	q = y
	goto k
j:
	if an != 65534 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	ao = 2
	*(*int32)(unsafe.Add(a, uint32(l4))) = ao
	v = y - ao
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	ap = 0
	aq = base.B2i32(l3 != ap)
	ar = v & -2
	W = f + ar
	if l3 == ap {
		goto r
	}
	if ar == 0 {
		o = l2
		p = f
		I = aq
		goto f
	}
	as = l2 + l3<<2
	X = l2
	Y = f
s:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	*(*int32)(unsafe.Add(a, uint32(X))) = aE
	z = X + 4
	at = base.B2i32(uint32(z) < uint32(as))
	H = Y + 2
	if uint32(W) <= uint32(H) {
		o = z
		p = H
		I = at
		goto f
	}
	if uint32(z) < uint32(as) {
		X = z
		Y = H
		goto s
	}
	o = z
	p = H
	I = at
f:
	if p != W {
		c = o
		b = p
		d = f
		e = v
		goto a
	}
	if y&1 == 0 {
		c = o
		b = p
		d = f
		e = v
		goto a
	}
	if I != 0 {
		B = o
		N = f
		O = W
		P = v
		goto c
	}
	c = o
	b = p
	d = f
	e = v
	goto a
r:
	o = l2
	p = f
	I = aq
	goto f
l:
	r = l2
	s = g
	L = aw
	goto b
}
func Fn3923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, B, C, c, D, V, W, E, d, F, ak, p, G, X, H, al int32
	var am, I, r, an, Y, Z, ao, z, aa, J, K, L, ab, N, O, P int32
	var Q, e, s, A, i, b, t, g, u, f, v, R, S, ap, w, aq int32
	var ac, ar, as, ad, ae, af, ag, j, T, ah, U, q, k, x, ai, aj int32
	var h, l, n, o int32
	y = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = B + C
	D = *(*int32)(unsafe.Add(a, uint32(l4)))
	V = int32(uint32(D) >> 8)
	W = D & 255
	if C == y {
		K = B
		L = W
		goto h
	}
	E = l2 + l3<<2
	d = B
	F = C - 1
j:
	switch D & 255 {
	case 0:
		goto k
	default:
	case 3:
		goto l
	case 4:
		goto m
	case 8:
		goto n
	}
	aa = 1
	J = d + aa
	if uint32(J) < uint32(c) {
		d = J
		F = F - aa
		goto j
	}
	K = J
	L = W
h:
	h = K
	l = L
	n = l2
	o = V
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l1))) = c - h
	*(*int32)(unsafe.Add(a, uint32(l4))) = o<<8 | l
	return (n - l2) >> 2
c:
	s = N
	i = O
	t = l2
	u = P
	v = V
	S = Q
	e = s
	A = i
	b = t
	g = u
	f = v
	R = S
d:
	switch A {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	aj = 3
	if uint32(c) <= uint32(e) {
		h = e
		l = aj
		n = b
		o = f
		goto a
	}
	if E-b <= 8 {
		h = e
		l = aj
		n = b
		o = f
		goto a
	}
	i = 0
	u = e + 1
	A = i
	g = u
	goto d
l:
	N = d
	O = 0
	P = d + 1
	Q = y
	goto c
m:
	ab = 1
	N = d
	O = ab
	P = d
	Q = d + ab
	goto c
b:
	N = z
	O = 2
	P = y
	Q = y
	goto c
n:
	z = d + 1
	goto b
k:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	p = d + 5
	G = F
	X = ak
q:
	H = p - 4
	if X&255 != 98 {
		goto e
	}
	if G < 5 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if al^1852401509|(am^32) != 0 {
		goto e
	}
	I = p + 1
	if uint32(c) <= uint32(I) {
		z = I
		goto b
	}
	r = I
r:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if an != 10 {
		goto s
	}
	z = r + 1
	goto b
t:
	K = p - 4
	L = 0
	goto h
e:
	if uint32(H) < uint32(c) {
		goto u
	}
	goto t
v:
	z = r + 1
	goto b
s:
	Y = r + 1
	if uint32(Y) < uint32(c) {
		r = Y
		goto r
	}
	goto v
u:
	Z = 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	p = p + Z
	G = G - Z
	X = ao
	goto q
w:
	s = g + 5
	i = 2
	t = j
	v = T
	e = s
	A = i
	b = t
	f = v
	goto d
i:
	s = U
	i = 1
	t = q
	u = k
	v = x
	S = k + 1
	e = s
	A = i
	b = t
	g = u
	f = v
	R = S
	goto d
x:
	if 8 < E-q {
		goto i
	}
	h = k
	l = ai
	n = q
	o = x
	goto a
f:
	ai = 4
	if uint32(k) < uint32(c) {
		goto x
	}
	h = k
	l = ai
	n = q
	o = x
	goto a
p:
	if c-R < 4 {
		goto y
	}
	w = g + 4
	if f == 0 {
		j = b
		goto g
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ad = as&63 ^ 32
	*(*int32)(unsafe.Add(a, uint32(b))) = (ar<<2^128)&252 | int32(uint32(ad)>>4)
	if f == 1 {
		goto z
	}
	ae = 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad<<4&240 | (int32(uint32(ac)>>(uint(ae)%32))&15 ^ 8)
	if f == ae {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = (aq&63 | ac<<6 ^ 32) & 255
	af = b + 12
	ag = f - 3
	if ag != 0 {
		goto B
	}
	j = af
g:
	T = 0
	ah = 8
	if uint32(c) <= uint32(w) {
		h = w
		l = ah
		n = j
		o = T
		goto a
	}
	if E-j <= 8 {
		h = w
		l = ah
		n = j
		o = T
		goto a
	}
	goto w
o:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	U = e
	q = b
	k = g
	x = ap&63 ^ 32
	goto f
y:
	U = e
	q = b
	k = c
	x = f
	goto f
B:
	U = w
	q = af
	k = w
	x = ag
	goto f
z:
	j = b + 4
	goto g
A:
	j = b + 8
	goto g
	goto i
}
func Fn4309(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, U, c, v, V, l, W, X, w, Y, Z, x, y, aa, z, A int32
	var B, C, ab, n, o, p, q, ac, D, r, i, j, ad, s, ae, af int32
	var E, F, ag, ah, ai, G, aj, ak, k, f, H, t, al, u, am, an int32
	var d, ao, I, ap, aq, ar, J, as, at, au, av, g, aw, ax, K, L int32
	var ay, N, O, az, aA, aB, P, b, aC, aD, aE, e, Q, aF, aG, aH int32
	var R, aI, aJ, S, aK, aL, T, aM int32
	_, _, _, _, _ = ah, ao, ap, au, aF
	h = 0
	U = m.G0
	c = U - 32
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v&-2 != 2 {
		goto i
	}
	l = l0 + 48
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if W == 4 {
		goto j
	}
	w = 1
	Y = Fn9553(m, l, c+28, w)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto e
	}
	n = l
	o = h
	p = w
	q = 9
f:
	Fn9530(m, q, p, 0, o, n)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if j <= 0 {
		goto k
	}
	s = int32(*(*uint16)(unsafe.Add(a, _consts[59])))
	if uint32(s) <= uint32(j) {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, _consts[60]))
	if af != 0 {
		k = j
		goto g
	}
	if s == 0 {
		k = j
		goto g
	}
	E = 0
m:
	F = Fn9467(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 25546176
	ai = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(F))) = ai
	*(*int32)(unsafe.Add(a, _consts[60])) = F
	G = E + 1
	aj = int32(*(*uint16)(unsafe.Add(a, _consts[59])))
	if uint32(G) < uint32(aj) {
		E = G
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k = ak
g:
	f = l0 - -64
	if k != 14 {
		goto n
	}
	H = 0
o:
	if r != 0 {
		goto p
	}
	t = i
q:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if al == 4 {
		goto r
	}
	g = 0
	aw = Fn9632(m, f, g, g, g, g, g)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aE = m.G0
	e = aE - 272
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = 3209
	base.MemoryFill(m, e+140, int32(255), int32(128))
	if t&1 != 0 {
		goto t
	}
	Q = 134217732
u:
	*(*int32)(unsafe.Add(a, uint32(e)+268)) = Q
	aF = Fn12087(m, aD, e+136, e)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	m.G0 = e + 272
	if aG == 3206 {
		goto v
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	S = Fn11310(m, 25546112, aJ, f)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(S)+9)))
	if aL != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
y:
	D = 0
	r = D
	i = base.B2i32(C != D)
	goto d
z:
	r = base.B2i32(A == 0)
	i = int32(base.Ui32(int32(65536)) >> (uint(z<<3&248) % 32))
	goto d
i:
	Fn9529(m, 2, 3)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		n = h
		o = h
		p = h
		q = 1
		goto f
	}
a:
	return
e:
	if v == 2 {
		goto A
	}
	y = 3
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	z = aa - 1
	A = z & 255
	if uint32(A) < uint32(y) {
		goto z
	}
	B = l0 + 80
	C = Fn9550(m, B, 3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if C != 2 {
		goto y
	}
	n = B
	o = y
	p = 3
	q = 9
	goto f
j:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = X
	goto e
A:
	x = 1
	r = x
	i = x
	goto d
k:
	Fn9538(m, 1, 9207156, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	Fn9538(m, 1, 8957707, c+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
n:
	H = i
	goto o
p:
	t = H
	goto q
r:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if u == 0 {
		goto h
	}
	if u == 3205 {
		goto h
	}
	Fn9538(m, 2, 8677999, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
h:
	an = m.G0
	d = an - 272
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = u
	ao = Fn12088(m, d+140)
	a = m.M
	if t&1 != 0 {
		goto B
	}
	I = 134217732
C:
	*(*int32)(unsafe.Add(a, uint32(d)+268)) = I
	ap = Fn12087(m, k, d+136, d)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	m.G0 = d + 272
	if aq == 3206 {
		goto D
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+28))
	au = Fn11310(m, 25546112, at, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
B:
	I = 402653188
	goto C
D:
	ar = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[62])) = ar
	J = 0
	Fn8929(m, J, 2, 8718657, J)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
s:
	*(*int32)(unsafe.Add(a, _consts[62])) = 28
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if K == 10 {
		goto E
	}
	N = f
	O = K
F:
	switch O&255 - 2 {
	case 0:
		goto G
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
	case 6:
		goto M
	case 7:
		goto N
	case 8, 9, 13, 15:
		goto O
	case 10:
		goto P
	case 11:
		goto Q
	case 12:
		goto R
	case 14:
		goto S
	case 16:
		goto T
	case 17:
		goto U
	default:
		P = 8710982
	}
V:
	b = P
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn9537(m, 2, 8678715, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
T:
	P = 8705109
	goto V
H:
	b = 8780740
	goto b
G:
	b = 8800673
	goto b
O:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	b = 8493992
	goto b
S:
	b = 8896023
	goto b
R:
	b = 8891287
	goto b
L:
	b = 8414685
	goto b
Q:
	b = 8839066
	goto b
P:
	b = 8839331
	goto b
N:
	b = 8869551
	goto b
K:
	b = 8758555
	goto b
J:
	b = 8494133
	goto b
I:
	b = 8459864
	goto b
M:
	az = *(*int32)(unsafe.Add(a, uint32(N)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	b = aB + 16
	goto b
E:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	N = L + 8
	O = ay
	goto F
t:
	Q = 402653188
	goto u
v:
	aH = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[62])) = aH
	R = 0
	Fn8929(m, R, 2, 8718657, R)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
w:
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aM + 1
	goto x
}
func Fn4542(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, O, p, q, P, Q, R, e, S, r, s, T, U, V, f, W int32
	var t, b, X, u, v, Y, Z, aa, g, ab, w, x, ac, ad, ae, h int32
	var af, ag, y, z, ah, ai, aj, i, ak, A, B, al, am, an, j, ao int32
	var ap, C, D, aq, ar, as, k, at, E, F, au, av, aw, l, ax, G int32
	var H, d, ay, I, J, az, aA, aB, n, aC, K, L, aD, aE, aF, o int32
	var aG, N int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if O == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if p != 0 {
		goto g
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if s == T {
		goto i
	}
	f = s
j:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = W + 16
b:
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if t != 0 {
		goto k
	}
l:
	H = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if H != 0 {
		goto m
	}
n:
	return
g:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q == P {
		goto o
	}
	e = q
p:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = S + 16
	goto h
o:
	Fn11225(m, l1)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		R = *(*int32)(unsafe.Add(a, uint32(l1)))
		e = R
		goto p
	}
a:
	return
i:
	Fn11225(m, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = V
	goto j
k:
	b = t
q:
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if X == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if u != 0 {
		goto r
	}
s:
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if x == ac {
		goto t
	}
	h = x
u:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = af + 16
c:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ag == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if y != 0 {
		goto v
	}
w:
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if A == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if B == al {
		goto x
	}
	j = B
y:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ao + 16
d:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if C != 0 {
		goto z
	}
A:
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if E == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if F == au {
		goto B
	}
	l = F
C:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax + 16
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if G != 0 {
		b = G
		goto q
	}
	goto l
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if v == Y {
		goto D
	}
	g = v
E:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab + 16
	goto s
D:
	Fn11225(m, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = aa
	goto E
t:
	Fn11225(m, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = ae
	goto u
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if z == ah {
		goto F
	}
	i = z
G:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak + 16
	goto w
F:
	Fn11225(m, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = aj
	goto G
x:
	Fn11225(m, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = an
	goto y
z:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if D == aq {
		goto H
	}
	k = D
I:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = at + 16
	goto A
H:
	Fn11225(m, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = as
	goto I
B:
	Fn11225(m, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = aw
	goto C
m:
	d = H
J:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ay == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if I != 0 {
		goto K
	}
L:
	K = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if K == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if L == aD {
		goto M
	}
	o = L
N:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(o))) = K
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aG + 16
f:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if N != 0 {
		d = N
		goto J
	}
	goto n
K:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if J == az {
		goto O
	}
	n = J
P:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(n))) = I
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aC + 16
	goto L
O:
	Fn11225(m, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = aB
	goto P
M:
	Fn11225(m, l1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = aF
	goto N
}
func Fn4810(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, E, F, G, b, c, H, n, o, p, I, q, r, J, K int32
	var s, t, u, h, i, L, v, w, g, l, N, O, P, Q, R, x int32
	var y, j, z, A, B, e, f, S, C, D, T int32
	_ = L
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch k - 1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
d:
	b = d
b:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(c) <= 91 {
		goto l
	}
	if 236 < uint32(c) {
		goto m
	}
	if 193 < uint32(c) {
		goto n
	}
	if c == 92 {
		goto o
	}
	if base.I32_extend8_s(c) < 0 {
		goto a
	}
e:
	b = b + 1
	goto b
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if F != 46 {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if G != 46 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8871361
	return 3
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if E != 46 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8871333
	return 4
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8602078
	return 7
a:
	goto p
h:
	D = C + b
	T = int32(*(*int8)(unsafe.Add(a, uint32(D)+1)))
	if -64 <= T {
		goto a
	}
	b = D + 2
	goto b
f:
	S = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if -64 <= S {
		goto a
	}
	C = 2
	goto h
g:
	C = 1
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	return e
q:
	x = 4
	y = 8871333
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if j == 0 {
		e = x
		f = y
		goto c
	}
	if uint32(j) < 46 {
		b = g
		goto b
	}
	if j != 46 {
		goto r
	}
	z = 3
	A = 8871361
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if B == 47 {
		e = z
		f = A
		goto c
	}
	if B != 0 {
		b = g
		goto b
	}
	e = z
	f = A
	goto c
s:
	R = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if -64 <= R {
		goto a
	}
	goto f
t:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 48 <= uint32((Q+112)&255) {
		goto a
	}
	goto f
u:
	P = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if -96 <= P {
		goto a
	}
	goto g
i:
	O = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if -64 <= O {
		goto a
	}
	goto g
v:
	N = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if -64 <= N {
		goto a
	}
	b = b + 2
	goto b
w:
	g = b + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(l) < 46 {
		b = g
		goto b
	}
	if l == 46 {
		goto q
	}
	if 48 <= uint32(l) {
		b = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8740366
	return 2
x:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if K == 47 {
		goto y
	}
	h = d
	i = k
z:
	L = base.B2i32(h^-1+(b+1) == i)
	if h^-1+(b+1) == i {
		goto A
	}
	v = 8602078
B:
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	if h^-1+(b+1) == i {
		goto C
	}
	w = 7
D:
	return w
m:
	if uint32(c) <= 240 {
		goto E
	}
	if uint32(c) < 244 {
		goto s
	}
	q = 7
	r = 8602078
	if c != 244 {
		e = q
		f = r
		goto c
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if -112 <= J {
		e = q
		f = r
		goto c
	}
	goto f
n:
	if uint32(c) < 224 {
		goto v
	}
	if c != 224 {
		goto i
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if I&224 != 160 {
		goto a
	}
	goto g
l:
	if uint32(c) <= 41 {
		goto F
	}
	if uint32(c) <= 47 {
		goto G
	}
	if c != 63 {
		goto e
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if H == 47 {
		goto H
	}
	o = d
I:
	*(*int32)(unsafe.Add(a, uint32(l1))) = o ^ -1 + (b + 1)
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	return p
F:
	if uint32(c) <= 12 {
		goto J
	}
	if uint32(c) < 26 {
		goto a
	}
	goto e
J:
	if c == 0 {
		goto x
	}
	goto a
G:
	switch c - 42 {
	case 0:
		e = 6
		f = 8620522
		goto c
	default:
		goto e
	case 5:
		goto w
	}
H:
	n = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	o = n
	goto I
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8740355
	return 5
E:
	switch c - 237 {
	case 0:
		goto u
	default:
		goto i
	case 3:
		goto t
	}
y:
	s = 1
	t = k - s
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	u = d + s
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	h = u
	i = t
	goto z
A:
	v = 0
	goto B
C:
	w = 1
	goto D
r:
	if 48 <= uint32(j) {
		b = g
		goto b
	}
	e = x
	f = y
	goto c
}
func Fn4943(m *base.Module, l0 int32) {
	a := m.M
	var t, u, Z, f, v, d, aa, w, g, x, b, y, z, ab, A, o int32
	var B, C, h, D, E, ac, i, F, G, ad, H, I, ae, p, J, j int32
	var q, e, af, K, L, N, k, ag, O, P, c, Q, r, ah, R, l int32
	var S, T, s, U, V, ai, n, W, X, aj, Y, ak int32
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Z != 0 {
		j = t
		q = u
		for {
			e = l0 + j
			af = *(*int32)(unsafe.Add(a, uint32(e+1596)))
			K = 0
			L = 1
			N = e + 12
			k = *(*int32)(unsafe.Add(a, uint32(N)))
			*(*int32)(unsafe.Add(a, uint32(e+8))) = af ^ (K-q&L)&-1727483681 ^ int32(uint32(k&2147483646|q&-2147483648)>>(uint(L)%32))
			if base.B2i32(j == 904) == K {
				ag = *(*int32)(unsafe.Add(a, uint32(e+1600)))
				O = 1
				P = *(*int32)(unsafe.Add(a, uint32(e+16)))
				*(*int32)(unsafe.Add(a, uint32(N))) = ag ^ (0-k&O)&-1727483681 ^ int32(uint32(P&2147483646|k&-2147483648)>>(uint(O)%32))
				j = j + 8
				q = P
				continue
			}
			break
			break
		}
		c = e - 896
		Q = -396
		r = k
		for {
			ah = *(*int32)(unsafe.Add(a, uint32(c)))
			R = 0
			l = 1
			S = -1727483681
			T = c + 912
			s = *(*int32)(unsafe.Add(a, uint32(T)))
			U = 2147483646
			V = -2147483648
			*(*int32)(unsafe.Add(a, uint32(c+908))) = ah ^ (R-r&l)&S ^ int32(uint32(s&U|r&V)>>(uint(l)%32))
			ai = *(*int32)(unsafe.Add(a, uint32(c+4)))
			n = *(*int32)(unsafe.Add(a, uint32(c+916)))
			*(*int32)(unsafe.Add(a, uint32(T))) = ai ^ (R-s&l)&S ^ int32(uint32(n&U|s&V)>>(uint(l)%32))
			W = c + 8
			X = Q + 2
			if X != 0 {
				c = W
				Q = X
				r = n
				continue
			}
			break
			break
		}
		aj = *(*int32)(unsafe.Add(a, uint32(W)))
		Y = 1
		ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(c+916))) = aj ^ (0-n&Y)&-1727483681 ^ int32(uint32(ak&2147483646|n&-2147483648)>>(uint(Y)%32))
	} else {
		f = t
		v = u
		for {
			d = l0 + f
			aa = *(*int32)(unsafe.Add(a, uint32(d+1596)))
			w = d + 12
			g = *(*int32)(unsafe.Add(a, uint32(w)))
			x = 1
			*(*int32)(unsafe.Add(a, uint32(d+8))) = aa ^ int32(uint32(g&2147483646|v&-2147483648)>>(uint(x)%32)) ^ (0-g&x)&-1727483681
			if f == 904 {
				break
			}
			ae = *(*int32)(unsafe.Add(a, uint32(d+1600)))
			p = *(*int32)(unsafe.Add(a, uint32(d+16)))
			J = 1
			*(*int32)(unsafe.Add(a, uint32(w))) = ae ^ int32(uint32(p&2147483646|g&-2147483648)>>(uint(J)%32)) ^ (0-p&J)&-1727483681
			f = f + 8
			v = p
			continue
			break
		}
		b = d - 896
		y = -396
		z = g
		for {
			ab = *(*int32)(unsafe.Add(a, uint32(b)))
			A = b + 912
			o = *(*int32)(unsafe.Add(a, uint32(A)))
			B = 2147483646
			C = -2147483648
			h = 1
			D = 0
			E = -1727483681
			*(*int32)(unsafe.Add(a, uint32(b+908))) = ab ^ int32(uint32(o&B|z&C)>>(uint(h)%32)) ^ (D-o&h)&E
			ac = *(*int32)(unsafe.Add(a, uint32(b+4)))
			i = *(*int32)(unsafe.Add(a, uint32(b+916)))
			*(*int32)(unsafe.Add(a, uint32(A))) = ac ^ int32(uint32(i&B|o&C)>>(uint(h)%32)) ^ (D-i&h)&E
			F = b + 8
			G = y + 2
			if G != 0 {
				b = F
				y = G
				z = i
				continue
			}
			break
			break
		}
		ad = *(*int32)(unsafe.Add(a, uint32(F)))
		H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		I = 1
		*(*int32)(unsafe.Add(a, uint32(b+916))) = ad ^ int32(uint32(H&2147483646|i&-2147483648)>>(uint(I)%32)) ^ (0-H&I)&-1727483681
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
}
func Fn5133(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, U, c, V, W, b, X, Y, Z, aa, ab, ac, ad, d, x, ae int32
	var y, af, p, ag, z, A, ah, ai, B, C, D, E, aj, ak, i, F int32
	var al, am, q, e, j, an, G, ao, H, ap, aq, ar, r, I, as, at int32
	var au, av, J, aw, ax, ay, k, az, K, L, s, f, t, h, N, u int32
	var O, P, l, n, Q, R, aA, aB, aC, v, aD, aE, g, aF, aG, S int32
	var aH, w, aI, T, aJ int32
	_, _ = Y, ax
	o = 0
	U = m.G0
	c = U - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if V == 8 {
		goto h
	}
i:
	X = *(*int32)(unsafe.Add(a, _consts[63]))
	Y = Fn9987(m, X, 8413250, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
k:
	ad = m.G0
	d = ad - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	x = 1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ae != x {
		goto l
	}
	p = l0 + 48
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ag == 4 {
		goto m
	}
	A = 1
	ah = Fn9553(m, p, d+12, A)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto n
	}
	B = p
	C = A
	D = 9
o:
	E = 0
	Fn9530(m, D, C, E, E, B)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	q = -1
d:
	m.G0 = d + 16
	if q == -1 {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if an&2 != 0 {
		goto q
	}
	as = Fn5451(m, b, j, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if 0 <= as {
		goto e
	}
	Fn9443(m, j)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	aa = Fn5550(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if 0 <= aa {
		goto k
	}
	Fn5017(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto j
h:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(W-8)))
	if b != 0 {
		goto r
	}
	goto i
a:
	return
f:
	F = 0
	if i < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	al = Fn5476(m, b, 0, c, 9030557, 8963286, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = al
	q = F
	goto d
n:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = ak
	goto f
l:
	y = 1
	Fn9529(m, y, y)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = o
	C = o
	D = x
	goto o
m:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	i = z
	goto f
s:
	q = -1
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	Fn9443(m, j)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if J == 0 {
		goto t
	}
	if J&2 != 0 {
		goto g
	}
	k = Fn5463(m, b, c+12)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if k != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	G = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if G != 0 {
		goto w
	}
x:
	Fn11750(m, b+136, e)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+140))
	r = ar
	I = aq
y:
	if e != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e + r
	goto e
w:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+144))
	H = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(e) < uint32(ao-H) {
		r = H
		I = G
		goto y
	}
	goto x
z:
	base.MemoryCopy(m, r+I, j, e)
	goto A
t:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = Fn5508(m, l0, l1, b, 0, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
g:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = Fn5554(m, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(v))) = 3842
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(v)+4)) = uint8(aE)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aF != 10 {
		goto B
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	T = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	if T&65280 == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ + 1
	goto b
u:
	K = 9123169
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if L == 0 {
		goto C
	}
	s = k + 1
	f = K
	t = 6
	h = L
D:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != N {
		l = f
		n = h
		goto c
	}
	if N == 0 {
		l = f
		n = h
		goto c
	}
	if t == 0 {
		l = f
		n = h
		goto c
	}
	u = 1
	O = f + u
	P = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if P != 0 {
		s = s + u
		f = O
		t = t - u
		h = P
		goto D
	}
	l = O
	n = 0
c:
	Q = l
	R = n
E:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	Fn9443(m, k)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if R-aA == 0 {
		goto g
	}
	goto v
C:
	Q = K
	R = 0
	goto E
B:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if S&65280 == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aH + 1
	goto b
}
func Fn5814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ac, c, ad, p, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var q, aq, b, r, ar, as, at, s, t, u, au, av, aw, v, ax, ay int32
	var j, az, aA, aB, aC, aD, d, k, w, aE, aF, aG, x, aH, y, aI int32
	var z, A, f, aJ, aK, B, l, g, e, n, C, aL, aM, aN, D, aO int32
	var E, aP, F, G, h, aQ, aR, H, o, i, I, aS, aT, J, aU, K int32
	var aV, aW, aX, L, aY, N, aZ, O, a0, P, a1, a2, a3, Q, a4, R int32
	var a5, a6, a7, S, a8, T, a9, U, ba, bb, bc, bd, V, be, W, bf int32
	var bg, X, bh, bi, bj, bk int32
	var Y, bl, Z, aa, ab int64
	_ = ao
	ac = m.G0
	c = ac - 16
	m.G0 = c
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+uint32(_consts[64]))))
	if ad == 65535 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	ag = Fn5340(m, l0, af, l3, c+12, c+8, c+2, c+4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == -1 {
		goto q
	}
	ai = int32(*(*int16)(unsafe.Add(a, uint32(l2)+uint32(_consts[64]))))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = Fn5914(m, l2, ai, aj, ak, 42)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == -1 {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = m.G0
	b = aq - 32
	m.G0 = b
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Fn9443(m, q)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn11261(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	if r == 0 {
		goto h
	}
	s = 1
	t = r
s:
	u = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	if s&u == 0 {
		goto t
	}
u:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[65])))
	if aw != 42 {
		goto b
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[66])))
	if bl == -1 {
		goto b
	}
	v = Fn11261(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[66])))
	if Z != 0 {
		goto v
	}
	d = v
w:
	k = 1
	w = 0
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aE&4 != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = *(*int32)(unsafe.Add(a, uint32(y+(aI|k)<<2)))
	if z == -1 {
		l = w
		goto e
	}
	A = z
y:
	f = A + y
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aJ != k {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aK != 0 {
		goto i
	}
	g = f
j:
	if g == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = 2
	C = 0
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aL&4 != 0 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E+(aP|n)<<2)))
	if F == -1 {
		o = C
		goto f
	}
	G = F
A:
	h = G + E
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aQ != n {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if aR != 0 {
		goto k
	}
	i = h
l:
	if i != 0 {
		goto B
	}
m:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if aT == 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aU - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn11804(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
n:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if aX == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aY - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto c
	}
C:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11804(m, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
h:
	m.G0 = b + 32
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn9443(m, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	return
p:
	p = 0
	Fn8929(m, p, 2, 8626909, p)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto g
	}
a:
	return
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
r:
	an = *(*int32)(unsafe.Add(a, _consts[67]))
	ao = Fn9987(m, an, 9289053, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
D:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	U = a9 + 16
	ba = Fn28022(m, U)
	a = m.M
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(I)+17)))
	Fn9579(m, l1, U, ba, base.B2i32(bb == 49))
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if bd == 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	be = *(*int32)(unsafe.Add(a, uint32(V)))
	W = be - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn11804(m, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
o:
	X = t - 1
	if X != 0 {
		s = 0
		t = X
		goto s
	}
	goto h
d:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if a7 == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(S)))
	T = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T == 0 {
		goto C
	}
	goto c
b:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if a3 == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn11804(m, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto d
t:
	au = Fn5917(m, l2, l2+83024)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au < 0 {
		goto b
	}
	goto u
E:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if aZ == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(O)))
	P = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn11804(m, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
v:
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[68])))
	aa = Z
F:
	j = Fn5463(m, ay, b+28)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if j == 0 {
		goto E
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9598(m, b+8, j, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn9443(m, j)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	ab = aa - 1
	if ab != 0 {
		aa = ab
		goto F
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = aD
	goto w
e:
	g = l
	goto j
x:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(k) < uint32(aF) {
		goto G
	}
H:
	g = 0
	goto j
G:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = aG + 16
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if aH != 0 {
		l = x
		goto e
	}
	goto H
I:
	l = w
	goto e
i:
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if B != -1 {
		A = B
		goto y
	}
	goto I
f:
	i = o
	goto l
z:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(n) < uint32(aM) {
		goto J
	}
K:
	i = 0
	goto l
J:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = aN + 32
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if aO != 0 {
		o = D
		goto f
	}
	goto K
L:
	o = C
	goto f
k:
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if H != -1 {
		G = H
		goto A
	}
	goto L
B:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	aS = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if aS == 2 {
		goto D
	}
	goto m
	goto m
}
func Fn6313(m *base.Module) int32 {
	a := m.M
	var E, ai, b, F, aj, ak, al, r, k, G, am, an, ao, l, H, ap int32
	var I, f, J, n, aq, ar, as, c, K, L, N, at, au, av, O, aw int32
	var P, Q, ax, ay, s, t, az, R, u, S, o, p, aA, T, aB, aC int32
	var U, v, V, w, q, W, x, aD, y, aE, z, aF, aG, aH, i, X int32
	var Y, A, B, aI, aJ, aK, Z, aL, aa, ab, ac, aM, aN, ad, aO, aP int32
	var aQ, C, D, aR, d, e, aS, aT, aU, j, aV, aW, g, aX, ae, af int32
	var ag, ah, aY, aZ, a0, h int32
	_, _, _ = ax, aF, aJ
	E = 0
	ai = m.G0
	b = ai - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	F = Fn8040(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if ak == 1 {
		goto h
	}
i:
	r = *(*int32)(unsafe.Add(a, _consts[70]))
	k = *(*int32)(unsafe.Add(a, uint32(r)+8))
	G = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	am = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	if G&65280 != 0 {
		goto j
	}
	l = k
k:
	H = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if H != 0 {
		goto l
	}
m:
	Fn11805(m, b+16)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn8042(m, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if C != 0 {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[71]))
	h = a0
c:
	m.G0 = b + 48
	return h
a:
	return 0
h:
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+48)) = uint8(al)
	goto i
j:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = an + 1
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = ao
	goto k
l:
	ap = *(*int32)(unsafe.Add(a, uint32(l)+16))
	I = H
	f = ap
	J = E
	n = E
o:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aq&4 != 0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+20))
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = ar
	K = as
	L = n
	N = f + 24
q:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if at == 0 {
		goto b
	}
	if c == 0 {
		goto r
	}
	av = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if av != 10 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[70]))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	if aw != 7 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q == 0 {
		goto s
	}
	s = Q
t:
	t = *(*int32)(unsafe.Add(a, uint32(P)+16))
	az = *(*int32)(unsafe.Add(a, uint32(P)+12))
	R = *(*int32)(unsafe.Add(a, uint32(t+(az|s)<<2)))
	if R == -1 {
		goto u
	}
	u = R + t
	S = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if S == c {
		w = u
		goto e
	}
	o = u
	p = S
v:
	aA = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aA != s {
		goto d
	}
	if p == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T != aB {
		goto d
	}
	aC = Fn28009(m, p+16, c+16, T)
	a = m.M
	if aC == 0 {
		w = o
		goto e
	}
d:
	U = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if U == -1 {
		goto w
	}
	v = U + t
	V = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if V != c {
		o = v
		p = V
		goto v
	}
	w = v
e:
	q = w
f:
	if q == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 127 < uint32(W) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if x == 0 {
		goto x
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = aD + 1
	aE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(y) < uint32(aE) {
		i = y
		X = x
		goto y
	}
	z = y
z:
	aF = Fn11745(m, b+40, z, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	i = z
	X = aH
y:
	*(*uint8)(unsafe.Add(a, uint32(i+X+15))) = uint8(W)
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = i
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = A + i
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(aI) <= uint32(B) {
		goto A
	}
	aa = i
	ab = Y
B:
	if A != 0 {
		goto C
	}
D:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = B
	Fn8035(m, b+40, q, b+36)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
b:
	ad = I - 1
	if ad != 0 {
		I = ad
		f = N
		J = c
		n = L
		goto o
	}
	goto m
p:
	c = J
	K = n
	L = n + 1
	N = f + 16
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	Fn8929(m, 0, 2, 8954706, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
s:
	ax = Fn11774(m, c)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = ay
	goto t
u:
	q = 0
	goto f
w:
	q = 0
	goto f
x:
	z = 1
	goto z
A:
	aJ = Fn11745(m, b+40, B, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aL = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = aL
	ab = Z
	goto B
C:
	ac = 16
	base.MemoryCopy(m, aa+ab+ac, c+ac, A)
	goto D
n:
	D = 0
	aR = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*uint8)(unsafe.Add(a, uint32(C+aR)+16)) = uint8(D)
	d = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if d == D {
		h = D
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(aS) <= uint32(e) {
		goto E
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aT&64 != 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if aU != 1 {
		goto g
	}
	j = Fn9495(m, d, 1, e, 24)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	aW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aW & -513
	h = j
	goto c
E:
	h = d
	goto c
g:
	g = Fn9490(m, e&-8+24)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(ae) {
		goto F
	}
	af = ae
G:
	ag = af + 1
	if ag != 0 {
		goto H
	}
I:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aY&64 != 0 {
		h = g
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ - 1
	h = g
	goto c
F:
	af = e
	goto G
H:
	ah = 16
	base.MemoryCopy(m, g+ah, d+ah, ag)
	goto I
}
func Fn6530(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, R, S, T, U, V, W, X, Y, Z, aa, ab, i, ac, ad int32
	var ae, e, af, n, u, ag, x, y, ah, c, ai, aj, ak, al, j, f int32
	var am, o, an, ao, ap, z, aq, ar, as, at, au, av, k, g, aw, p int32
	var ax, ay, az, A, B, aA, d, q, aB, aC, C, aD, aE, D, aF, aG int32
	var aH, E, aI, aJ, aK, F, aL, aM, G, aN, aO, aP, aQ, aR, H, aS int32
	var l, h, aT, r, aU, aV, aW, I, J, aX, aY, v, w, K, aZ, a0 int32
	var a1, a2, a3, L, a4 int32
	var N, s, t, O, P int64
	_, _, _, _ = ad, ai, aX, a2
	Q = m.G0
	b = Q - 80
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 72
	S = Fn9565(m, R, 8509700, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == -1 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if W != 8 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Z != 32 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(i) <= 15 {
		goto g
	}
	if 4294967271 <= uint32(i) {
		goto h
	}
	e = Fn9490(m, i&-8+24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	n = e + 16
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	N = int64(*(*uint32)(unsafe.Add(a, uint32(b)+52)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	s = int64(*(*uint32)(unsafe.Add(a, uint32(b)+48)))
	if 16 <= uint64(s) {
		goto i
	}
	w = -1
j:
	K = b + 56
	if K != 0 {
		goto k
	}
l:
	if w != 0 {
		goto m
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if uint64(base.I64_extend_i32_u(i)) < uint64(P) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	L = base.I32_wrap_i64(P)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(L+n))) = uint8(a4)
b:
	m.G0 = b + 80
	return
a:
	return
d:
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn6481(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
e:
	X = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn9541(m, X, 3, 8750457, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
f:
	aa = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn9541(m, aa, 4, 8748117, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	ac = *(*int32)(unsafe.Add(a, _consts[73]))
	ad = Fn9987(m, ac, 8424513, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
i:
	t = s - 16
	ah = m.G0
	c = ah - 352
	m.G0 = c
	ai = Fn27515(m, c+32, 64, x, y)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn27454(m, c+96, c+32)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = m.G0
	j = al - 16
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c + 32
	f = 0
o:
	am = *(*int32)(unsafe.Add(a, uint32(j)+12))
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(am+f))) = uint8(o)
	an = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(an+f+1))) = uint8(o)
	ao = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(ao+f+2))) = uint8(o)
	ap = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(ap+f+3))) = uint8(o)
	z = f + 4
	if 64 != z {
		f = z
		goto o
	}
	Fn27455(m, c+96, ag, N)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = N
	Fn27455(m, c+96, c+24, 8)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn27455(m, c+96, u, t)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t
	Fn27455(m, c+96, c+24, 8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn27456(m, c+96, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = m.G0
	k = av - 16
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c + 96
	g = 0
p:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(aw+g))) = uint8(p)
	ax = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(ax+g+1))) = uint8(p)
	ay = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(ay+g+2))) = uint8(p)
	az = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(az+g+3))) = uint8(p)
	A = g + 4
	if 256 != A {
		g = A
		goto p
	}
	B = 0
	aA = m.G0
	d = aA - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u + base.I32_wrap_i64(s) - 16
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	q = B
q:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = aC + q
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = aE + q
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aG = aB | (aD ^ aF)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aG)
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	E = 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(C+E))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(D+E))))
	aK = aH | (aI ^ aJ)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aK)
	F = q + 2
	if F != 16 {
		q = F
		goto q
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aL)
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	G = 1
	aN = aM - G
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aN)
	aO = int32(*(*uint16)(unsafe.Add(a, _consts[74])))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	aQ = int32(uint32(aO)>>2) ^ int32(uint32(aP)>>15)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aQ)
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	H = aR - G
	aS = m.G0
	l = aS - 16
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	h = 0
r:
	aT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(aT+h))) = uint8(r)
	aU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(aU+h+1))) = uint8(r)
	aV = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(aV+h+2))) = uint8(r)
	aW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(aW+h+3))) = uint8(r)
	I = h + 4
	if 16 != I {
		h = I
		goto r
	}
	if n == 0 {
		v = H
		goto c
	}
	if H != 0 {
		goto s
	}
	aX = Fn27516(m, n, u, t, x, 1, y)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	v = 0
c:
	m.G0 = c + 352
	w = v
	goto j
s:
	J = base.I32_wrap_i64(t)
	if J != 0 {
		goto t
	}
u:
	v = -1
	goto c
t:
	base.MemoryFill(m, n, int32(0), J)
	goto u
k:
	if w != 0 {
		goto v
	}
	O = s - 16
w:
	*(*int64)(unsafe.Add(a, uint32(K))) = O
	goto l
v:
	O = 0
	goto w
m:
	Fn9443(m, e)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	Fn9443(m, e)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[73]))
	a2 = Fn9987(m, a1, 8424513, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7176(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, C, aq, ar, D, t, as, b, l, E, at, u, F, au, av, G int32
	var e, g, aw, ax, ay, H, c, I, J, K, L, az, v, N, aA, n int32
	var aB, aC, aD, h, o, i, p, O, w, P, x, Q, R, S, T, f int32
	var y, j, U, V, W, z, X, aE, Y, Z, aa, ab, ac, ad, ae, af int32
	var q, A, r, ag, aF, aG, ah, ai, s, B, aH, aj, aI int32
	var aJ int64
	var aK, ak, k, al, am, an, ao, ap float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto j
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if ar&8 == 0 {
		goto k
	}
	D = 10
l:
	t = 0
	Fn9530(m, D, d, t, t, t)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	return
k:
	b = l0 + 48
	l = 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if d == l {
		goto m
	}
	switch E - 4 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	ad = l
	ae = b
	af = 1
p:
	q = ad
	A = af
	r = ae
b:
	if A == 0 {
		goto q
	}
	if uint32(d) <= uint32(q) {
		s = r
		goto c
	}
	A = 0
	goto b
j:
	C = 1
	Fn9529(m, C, -1)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		D = C
		goto l
	}
a:
	return
m:
	if E != 7 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if F == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)+8))
	av = *(*int32)(unsafe.Add(a, uint32(u)+16))
	G = F
	e = av
	g = 0
s:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if aw == 0 {
		c = g
		goto e
	}
	if g == 0 {
		c = e
		goto e
	}
	ax = Fn11685(m, g, e)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if 0 < ax {
		goto t
	}
	H = g
u:
	c = H
e:
	I = G - 1
	if I != 0 {
		G = I
		e = e + (au<<1&8 ^ 24)
		g = c
		goto s
	}
	if c == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J&65280 == 0 {
		n = c
		goto f
	}
	if J&255 == 10 {
		goto v
	}
	v = c
w:
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aA + 1
	n = v
f:
	aJ = *(*int64)(unsafe.Add(a, uint32(n)))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(l1))) = aJ
	return
r:
	Fn9535(m, 1, 6, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	return
d:
	Fn9538(m, 1, 8468778, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	return
t:
	H = e
	goto u
v:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = K + 8
	az = int32(*(*uint8)(unsafe.Add(a, uint32(K)+17)))
	if az == 0 {
		n = L
		goto f
	}
	v = L
	goto w
c:
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	aH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	if aj&65280 != 0 {
		goto x
	}
y:
	return
g:
	ad = ab
	ae = ac
	af = 0
	goto p
h:
	f = R
	y = T
	j = S
	k = ak
i:
	if y == 0 {
		goto z
	}
	if uint32(d) <= uint32(f) {
		s = j
		goto c
	}
	z = b + f<<4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if X == 5 {
		goto A
	}
	if X != 4 {
		ab = f
		ac = j
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	an = base.F64_convert_i32_s(aE)
	Y = base.F64_gt(k, an)
	if Y != 0 {
		goto B
	}
	ao = k
C:
	if Y != 0 {
		goto D
	}
	Z = j
E:
	ap = ao
	aa = Z
F:
	f = f + 1
	y = 1
	j = aa
	k = ap
	goto i
o:
	aK = *(*float64)(unsafe.Add(a, uint32(b)))
	R = l
	S = b
	ak = aK
	T = 1
	goto h
n:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	h = aD
	o = l
	i = l0 - -64
	p = b
G:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if O != 4 {
		goto H
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w < h {
		goto I
	}
	P = p
J:
	if h < w {
		goto K
	}
	x = w
L:
	Q = o + 1
	if d != Q {
		h = x
		o = Q
		i = i + 16
		p = P
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	return
H:
	if O != 5 {
		ab = o
		ac = p
		goto g
	}
	R = o
	S = p
	ak = base.F64_convert_i32_s(h)
	T = 0
	goto h
I:
	P = i
	goto J
K:
	x = h
	goto L
A:
	y = 0
	goto i
z:
	U = b + f<<4
	al = *(*float64)(unsafe.Add(a, uint32(U)))
	V = base.F64_gt(k, al)
	if V != 0 {
		goto M
	}
	am = k
N:
	if V != 0 {
		goto O
	}
	W = j
P:
	ap = am
	aa = W
	goto F
M:
	am = al
	goto N
O:
	W = U
	goto P
B:
	ao = an
	goto C
D:
	Z = z
	goto E
q:
	ag = b + q<<4
	aF = Fn11685(m, ag, r)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF < 0 {
		goto Q
	}
	ah = r
R:
	ai = 1
	q = q + ai
	A = ai
	r = ah
	goto b
Q:
	ah = ag
	goto R
x:
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aI + 1
	goto y
}
func Fn7178(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, C, aq, ar, D, t, as, b, l, E, at, u, F, au, av, G int32
	var e, g, aw, ax, ay, H, c, I, J, K, L, az, v, N, aA, n int32
	var aB, aC, aD, h, o, i, p, O, w, P, x, Q, R, S, T, f int32
	var y, j, U, V, W, z, X, aE, Y, Z, aa, ab, ac, ad, ae, af int32
	var q, A, r, ag, aF, aG, ah, ai, s, B, aH, aj, aI int32
	var aJ int64
	var aK, ak, k, al, am, an, ao, ap float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto j
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if ar&8 == 0 {
		goto k
	}
	D = 10
l:
	t = 0
	Fn9530(m, D, d, t, t, t)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	return
k:
	b = l0 + 48
	l = 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if d == l {
		goto m
	}
	switch E - 4 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	ad = l
	ae = b
	af = 1
p:
	q = ad
	A = af
	r = ae
b:
	if A == 0 {
		goto q
	}
	if uint32(d) <= uint32(q) {
		s = r
		goto c
	}
	A = 0
	goto b
j:
	C = 1
	Fn9529(m, C, -1)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		D = C
		goto l
	}
a:
	return
m:
	if E != 7 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if F == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)+8))
	av = *(*int32)(unsafe.Add(a, uint32(u)+16))
	G = F
	e = av
	g = 0
s:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if aw == 0 {
		c = g
		goto e
	}
	if g == 0 {
		c = e
		goto e
	}
	ax = Fn11685(m, g, e)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax < 0 {
		goto t
	}
	H = g
u:
	c = H
e:
	I = G - 1
	if I != 0 {
		G = I
		e = e + (au<<1&8 ^ 24)
		g = c
		goto s
	}
	if c == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J&65280 == 0 {
		n = c
		goto f
	}
	if J&255 == 10 {
		goto v
	}
	v = c
w:
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aA + 1
	n = v
f:
	aJ = *(*int64)(unsafe.Add(a, uint32(n)))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(l1))) = aJ
	return
r:
	Fn9535(m, 1, 6, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	return
d:
	Fn9538(m, 1, 8468778, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	return
t:
	H = e
	goto u
v:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = K + 8
	az = int32(*(*uint8)(unsafe.Add(a, uint32(K)+17)))
	if az == 0 {
		n = L
		goto f
	}
	v = L
	goto w
c:
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	aH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	if aj&65280 != 0 {
		goto x
	}
y:
	return
g:
	ad = ab
	ae = ac
	af = 0
	goto p
h:
	f = R
	y = T
	j = S
	k = ak
i:
	if y == 0 {
		goto z
	}
	if uint32(d) <= uint32(f) {
		s = j
		goto c
	}
	z = b + f<<4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if X == 5 {
		goto A
	}
	if X != 4 {
		ab = f
		ac = j
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	an = base.F64_convert_i32_s(aE)
	Y = base.F64_lt(k, an)
	if Y != 0 {
		goto B
	}
	ao = k
C:
	if Y != 0 {
		goto D
	}
	Z = j
E:
	ap = ao
	aa = Z
F:
	f = f + 1
	y = 1
	j = aa
	k = ap
	goto i
o:
	aK = *(*float64)(unsafe.Add(a, uint32(b)))
	R = l
	S = b
	ak = aK
	T = 1
	goto h
n:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	h = aD
	o = l
	i = l0 - -64
	p = b
G:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if O != 4 {
		goto H
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if h < w {
		goto I
	}
	P = p
J:
	if w < h {
		goto K
	}
	x = w
L:
	Q = o + 1
	if d != Q {
		h = x
		o = Q
		i = i + 16
		p = P
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	return
H:
	if O != 5 {
		ab = o
		ac = p
		goto g
	}
	R = o
	S = p
	ak = base.F64_convert_i32_s(h)
	T = 0
	goto h
I:
	P = i
	goto J
K:
	x = h
	goto L
A:
	y = 0
	goto i
z:
	U = b + f<<4
	al = *(*float64)(unsafe.Add(a, uint32(U)))
	V = base.F64_lt(k, al)
	if V != 0 {
		goto M
	}
	am = k
N:
	if V != 0 {
		goto O
	}
	W = j
P:
	ap = am
	aa = W
	goto F
M:
	am = al
	goto N
O:
	W = U
	goto P
B:
	ao = an
	goto C
D:
	Z = z
	goto E
q:
	ag = b + q<<4
	aF = Fn11685(m, ag, r)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if 0 < aF {
		goto Q
	}
	ah = r
R:
	ai = 1
	q = q + ai
	A = ai
	r = ah
	goto b
Q:
	ah = ag
	goto R
x:
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aI + 1
	goto y
}
func Fn7437(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, d, h, i, c, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = p, s, v, y, B, E, H, K, O, R, U, X, aa
	e = m.G0
	b = e - 352
	m.G0 = b
	f = Fn9247(m, l0, b+208)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto b
	}
	d = Fn11264(m, 26)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	Fn11272(m, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 4
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	aC = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*uint32)(unsafe.Add(a, uint32(b)+192)) = uint32(aC)
	aD = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint32)(unsafe.Add(a, uint32(b)+176)) = uint32(aD)
	j = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = j
	aE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*uint32)(unsafe.Add(a, uint32(b)+144)) = uint32(aE)
	k = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = k
	l = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	aF = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*uint32)(unsafe.Add(a, uint32(b)+96)) = uint32(aF)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	aG = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(aG)
	aH = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*uint32)(unsafe.Add(a, uint32(b)+64)) = uint32(aH)
	aI = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*uint32)(unsafe.Add(a, uint32(b)+48)) = uint32(aI)
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(aJ)
	n = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	aK = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(aK)
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = Fn11309(m, o, b+192)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = Fn11309(m, r, b+176)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = Fn11309(m, u, b+160)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = Fn11309(m, x, b+144)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = Fn11309(m, A, b+128)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = Fn11309(m, D, b+112)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = Fn11309(m, G, b+96)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = Fn11309(m, J, b+80)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = Fn11309(m, N, b - -64)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = Fn11309(m, Q, b+48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = Fn11309(m, T, b+32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = Fn11309(m, W, b+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = Fn11309(m, Z, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11299(m, ac, 8427124, 3, b+192)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11299(m, ae, 8634176, 3, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11299(m, ag, 8855566, 4, b+160)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11299(m, ai, 8722234, 5, b+144)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11299(m, ak, 8890990, 3, b+128)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11299(m, am, 8893322, 3, b+112)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11299(m, ao, 8427123, 4, b+96)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11299(m, aq, 8774738, 4, b+80)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11299(m, as, 8820470, 5, b - -64)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11299(m, au, 8820207, 5, b+48)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11299(m, aw, 8820460, 5, b+32)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11299(m, ay, 8773068, 7, b+16)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11299(m, aA, 8534022, 6, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
c:
	m.G0 = b + 352
	return
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn7663(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, an, b, n, ao, ap, aq, o, p, c, q, r, j, s, Q, g int32
	var ar, d, as, at, t, au, u, v, k, w, x, R, e, f, S, T int32
	var y, z, A, B, U, V, W, X, av, h, C, Y, D, i, E, F int32
	var G, H, Z, aw, I, J, aa, K, ab, ac, ad, ae, af, ax, ay, ag int32
	var ah, L, N, ai, aj, ak, al, O, am, az, aA, aB, P, aC int32
	l = 0
	an = m.G0
	b = an - 48
	m.G0 = b
	n = 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	ap = Fn9565(m, ao, 8711421, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c = *(*int32)(unsafe.Add(a, uint32(b)+36))
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if p == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Q = base.B2i32(c == s) & base.B2i32(j == s) & base.B2i32(uint32(r) < uint32(p))
	if Q != 0 {
		goto f
	}
	g = o
g:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d = Fn9504(m, ar+1, 4, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	t = Fn9504(m, at+1, 4, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if t == 0 {
		goto h
	}
	if Q != 0 {
		goto i
	}
	u = q
j:
	v = 1
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	w = k + v
	if uint32(w) <= uint32(v) {
		goto k
	}
	x = w
l:
	R = x & 3
	if 4 <= uint32(w) {
		goto m
	}
	z = l
n:
	A = c * z
	B = d + z<<2
	U = R
o:
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	V = U - 1
	if V != 0 {
		A = A + c
		B = B + 4
		U = V
		goto o
	}
p:
	W = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if W == 0 {
		goto q
	}
	X = 16
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	C = d
	D = av
	E = t
	G = l
	h = C
	Y = D
	i = E
	F = G
r:
	H = Y + j
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if k != 0 {
		goto s
	}
t:
	al = F + 1
	if al != W {
		C = i
		D = H
		E = h
		G = al
		h = C
		Y = D
		i = E
		F = G
		goto r
	}
	O = i
	am = h
u:
	az = *(*int32)(unsafe.Add(a, uint32(O+k<<2)))
	Fn9443(m, O)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn9443(m, am)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	P = az
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
b:
	m.G0 = b + 48
	return
a:
	return
h:
	Fn9443(m, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
d:
	P = p * c
	goto c
e:
	P = r * j
	goto c
f:
	g = q
	goto g
i:
	u = o
	goto j
k:
	x = v
	goto l
m:
	e = 0
	f = d
	S = l
v:
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f+12))) = e + c*3
	*(*int32)(unsafe.Add(a, uint32(f+8))) = e + c<<1
	T = 4
	*(*int32)(unsafe.Add(a, uint32(f+T))) = e + c
	y = S + T
	if x&-4 != y {
		e = e + c<<2
		f = f + 16
		S = y
		goto v
	}
	if R == 0 {
		goto p
	}
	z = y
	goto n
q:
	O = d
	am = t
	goto u
s:
	Z = 4
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	I = h + Z
	J = i + Z
	aa = aw
	K = g + X
	ab = k
	ac = H
w:
	ad = c + ac
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	af = ae + j
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(F+(u+X)))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ax != ay {
		goto x
	}
	ag = 0
y:
	ah = ag + aa
	if af < ah {
		goto z
	}
	L = ah
A:
	if ad < L {
		goto B
	}
	N = L
C:
	*(*int32)(unsafe.Add(a, uint32(J))) = N
	ai = 1
	aj = 4
	ak = ab - ai
	if ak != 0 {
		I = I + aj
		J = J + aj
		aa = ae
		K = K + ai
		ab = ak
		ac = N
		goto w
	}
	goto t
x:
	ag = s
	goto y
z:
	L = af
	goto A
B:
	N = ad
	goto C
}
func Fn7839(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, b, o, aa, v, ab, ac, ad, F, ae, G, H, af, ag, p, c int32
	var q, ah, w, ai, aj, ak, I, al, J, am, an, x, r, K, L, j int32
	var e, g, N, O, s, P, ao, Q, R, d, y, z, ap, aq, t, S int32
	var ar, as, T, U, f, A, B, at, au, C, av, h, k, u, i, aw int32
	var ax, ay, l, az, V, aA, n, aB, W, D, X, Y, aC, E, aD int32
	Z = m.G0
	b = Z - 288
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aa == 6 {
		p = l1
		c = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	if v&65280 != 0 {
		goto j
	}
	F = v
k:
	if F&255 == 6 {
		goto l
	}
	G = b + 16
	H = Fn9559(m, G, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if H != 0 {
		p = G
		c = H
		goto b
	}
	Fn9535(m, 1, 4, b+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	X = b + 16
	Y = l2
m:
	Fn11805(m, X)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	E = Y
n:
	if E == b {
		goto o
	}
f:
	m.G0 = b + 288
	return
b:
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ah == 6 {
		x = l2
		r = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	if w&65280 != 0 {
		goto p
	}
	I = w
q:
	if I&255 == 6 {
		goto r
	}
	J = Fn9559(m, b, 2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if J != 0 {
		x = b
		r = J
		goto c
	}
	Fn9535(m, 2, 4, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	D = b
s:
	if p != b+16 {
		E = D
		goto n
	}
	X = p
	Y = D
	goto m
j:
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ac + 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	F = ad
	goto k
l:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = b + 16
	c = ae
	goto b
a:
	return
c:
	K = 16
	L = r + K
	j = c + K
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = j + e
	N = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if N == 1 {
		goto t
	}
	Fn7836(m, L, N, b+32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if e == 0 {
		f = j
		goto g
	}
	t = j
	S = e
u:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+(b+32)))))
	if as == 0 {
		f = t
		goto g
	}
	T = 1
	U = S - T
	if U != 0 {
		t = t + T
		S = U
		goto u
	}
	f = g
g:
	if f == g {
		goto v
	}
	A = g
w:
	B = A - 1
	at = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+(b+32)))))
	if au == 0 {
		C = A
		goto h
	}
	if f != B {
		A = B
		goto w
	}
	C = f
h:
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = f
	k = C
	u = av
d:
	i = k - h
	if i == u {
		goto x
	}
	if h == k {
		goto y
	}
	l = Fn9490(m, i&-8+24)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	V = l + 16
	if i != 0 {
		goto z
	}
A:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(i+V))) = uint8(aA)
	n = l
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	aB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aB&64 != 0 {
		goto B
	}
	W = 262
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W
	D = x
	goto s
p:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	I = ak
	goto q
r:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	x = b
	r = al
	goto c
t:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if e == 0 {
		d = j
		goto i
	}
	s = j
	P = e
D:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ao != O {
		d = s
		goto i
	}
	Q = 1
	R = P - Q
	if R != 0 {
		s = s + Q
		P = R
		goto D
	}
	d = g
i:
	if d == g {
		goto E
	}
	y = g
F:
	z = y - 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ap != O {
		h = d
		k = y
		u = e
		goto d
	}
	if d != z {
		y = z
		goto F
	}
	h = d
	k = d
	u = e
	goto d
E:
	h = d
	k = d
	u = e
	goto d
v:
	C = f
	goto h
x:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aw&64 != 0 {
		n = c
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + 1
	n = c
	goto e
y:
	ay = *(*int32)(unsafe.Add(a, _consts[71]))
	n = ay
	goto e
z:
	base.MemoryCopy(m, V, h, i)
	goto A
B:
	W = 6
	goto C
o:
	Fn11805(m, E)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn7879(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, ap, c, E, aq, w, ar, as, F, G, at, j, x, au, av, H int32
	var I, aw, f, ax, y, ay, J, K, az, aA, aB, n, aC, z, A, L int32
	var aD, B, C, D, o, d, p, N, O, P, Q, R, S, e, T, U int32
	var aE, g, V, W, k, q, X, Y, Z, aa, aF, aG, b, r, s, ab int32
	var t, aH, aI, aJ, aK, ac, aL, h, aM, i, ad, ae, u, v, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, aN int32
	l = 0
	ap = m.G0
	c = ap - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E&-2 != 2 {
		goto k
	}
	w = l0 + 48
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ar == 6 {
		goto l
	}
	F = 1
	G = Fn9547(m, w, F)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if G == 0 {
		ag = w
		ah = F
		goto d
	}
	j = G
m:
	x = l0 - -64
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if au == 6 {
		goto n
	}
	H = 2
	I = Fn9547(m, x, H)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if I == 0 {
		ag = x
		ah = H
		goto d
	}
	f = I
o:
	if E == 2 {
		goto p
	}
	y = l0 + 80
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ay == 4 {
		goto q
	}
	K = 3
	az = Fn9553(m, y, c+12, K)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		ai = y
		aj = K
		ak = 0
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = aB
r:
	if n < 0 {
		goto s
	}
	A = n
t:
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(A) <= uint32(L) {
		B = A
		C = L
		goto f
	}
u:
	Fn9538(m, 3, 9237430, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	return
g:
	Fn9530(m, ao, am, 0, an, al)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto c
k:
	Fn9529(m, 2, 3)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		al = l
		am = l
		an = l
		ao = 1
		goto g
	}
a:
	return
e:
	al = ai
	am = aj
	an = ak
	ao = 9
	goto g
d:
	ai = ag
	aj = ah
	ak = 4
	goto e
l:
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	j = as
	goto m
n:
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	f = av
	goto o
f:
	D = j + 16
	o = D + B
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if d == 0 {
		af = o
		goto h
	}
	p = C - B
	if uint32(p) < uint32(d) {
		goto b
	}
	N = f + 16
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[75]))))
	Q = base.I32_extend8_s(P)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[76]))))
	S = base.I32_extend8_s(R)
	e = Fn28008(m, o, S, p)
	a = m.M
	if P != R {
		goto v
	}
	g = 0
w:
	if uint32(e) < uint32(g) {
		goto x
	}
	V = g
y:
	if e != 0 {
		goto z
	}
	W = g
A:
	if g != 0 {
		goto B
	}
	k = e
C:
	if d == 1 {
		v = k
		goto i
	}
	if k == 0 {
		goto b
	}
	q = C + D - d
	if uint32(q) < uint32(k) {
		goto b
	}
	X = f + 17
	Y = X + d - 2
	Z = d - 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(N+Z))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[76]))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[75]))))
	b = k
	r = e
	s = g
D:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b+Z))))
	if base.B2i32(ab != aF)&base.B2i32(ab != aG) != 0 {
		goto j
	}
	if uint32(Y) <= uint32(X) {
		v = b
		goto i
	}
	t = 17
E:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(t+f))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[76]))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(t+b-16))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[76]))))
	if aI != aK {
		goto j
	}
	ac = t + 1
	if uint32(f+ac) < uint32(Y) {
		t = ac
		goto E
	}
	v = b
i:
	if v != 0 {
		af = v
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
p:
	ax = *(*int32)(unsafe.Add(a, uint32(j)+12))
	B = 0
	C = ax
	goto f
q:
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	n = J
	goto r
s:
	aC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	z = aC + n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	if z < 0 {
		goto u
	}
	A = z
	goto t
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = af - D
	goto c
v:
	if e != 0 {
		goto F
	}
	T = p
G:
	if d == 1 {
		goto H
	}
	U = p
I:
	aE = Fn28008(m, o, Q, U)
	a = m.M
	g = aE
	goto w
F:
	T = e - o
	goto G
H:
	U = T
	goto I
x:
	V = e
	goto y
z:
	W = V
	goto A
B:
	k = W
	goto C
j:
	if b == r {
		goto J
	}
	h = r
K:
	if b == s {
		goto L
	}
	i = s
M:
	if uint32(h) < uint32(i) {
		goto N
	}
	ad = i
O:
	if h != 0 {
		goto P
	}
	ae = i
Q:
	if i != 0 {
		goto R
	}
	u = h
S:
	if u == 0 {
		goto b
	}
	if uint32(u) <= uint32(q) {
		b = u
		r = h
		s = i
		goto D
	}
	goto b
J:
	aL = Fn28008(m, r+1, S, q-b)
	a = m.M
	h = aL
	goto K
L:
	aM = Fn28008(m, s+1, Q, q-b)
	a = m.M
	i = aM
	goto M
N:
	ad = h
	goto O
P:
	ae = ad
	goto Q
R:
	u = ae
	goto S
}
func Fn8056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, l, d, n, ae, o, p, af, q, r, ag, s, t, u, ah, v int32
	var ai, w, aj, x, ak, y, al, am, an, ao, ap, aq, ar, as, at, au int32
	var z, A, av, B, C, D, f, h, E, i, b, j, F, G, H, I int32
	var aw, J, K, L, N, ax, g, ay, O, az, aA, aB, P, aC, aD, aE int32
	var aF, e, Q, R, S, c, T, aG, U, V, aH, W, X, aI, Y, aJ int32
	var Z, aK, aa, aL, ab, ac, aM, ad, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV int32
	_ = au
	k = l4 >> 31
	l = 6
	d = 1020
	n = int32(uint32(l1)>>(uint(l)%32)) & d
	ae = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[77])))
	o = 14
	p = int32(uint32(l1)>>(uint(o)%32)) & d
	af = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[78])))
	q = 22
	r = int32(uint32(l1)>>(uint(q)%32)) & d
	ag = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[79])))
	s = 255
	t = 2
	u = l0 & s << (uint(t) % 32)
	ah = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[80])))
	v = int32(uint32(l0)>>(uint(l)%32)) & d
	ai = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[81])))
	w = int32(uint32(l0)>>(uint(o)%32)) & d
	aj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[82])))
	x = int32(uint32(l0)>>(uint(q)%32)) & d
	ak = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[83])))
	y = l1 & s << (uint(t) % 32)
	al = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[84])))
	am = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[85])))
	an = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[86])))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[87])))
	ap = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[88])))
	aq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[89])))
	ar = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[90])))
	as = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[91])))
	at = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[92])))
	au = base.B2i32(0 < l4)
	if 0 < l4 {
		z = 76
	} else {
		z = 204
	}
	if 0 < l4 {
		A = 12
	} else {
		A = 140
	}
	av = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	B = ae | (af | (ag | (ah | (ai | (aj | ak))))) | al
	C = am | (an | (ao | (ap | (aq | (ar | (as | at))))))
	D = l4 ^ k - k
	for {
		h = 0
		i = C
		j = B
		f = h
		E = i
		b = j
		for {
			F = 16515072
			G = 258048
			H = 4032
			I = base.I32_rotl(b, int32(23))&F | int32(uint32(b)>>11)&G | int32(uint32(b)>>13)&H | int32(uint32(b)>>15)&63
			aw = *(*int32)(unsafe.Add(a, uint32(f+(l5+A))))
			J = b<<1&62 | (b<<3&H | (b<<7&F | (b<<5&G | int32(uint32(b)>>31))))
			K = (I ^ J) & av
			L = I ^ aw ^ K
			N = 4095
			ax = int32(*(*uint8)(unsafe.Add(a, uint32(L&N)+uint32(_consts[93]))))
			g = 2
			ay = *(*int32)(unsafe.Add(a, uint32(ax<<(uint(g)%32))+uint32(_consts[94])))
			O = 12
			az = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(O)%32)))+uint32(_consts[95]))))
			aA = *(*int32)(unsafe.Add(a, uint32(az<<(uint(g)%32))+uint32(_consts[96])))
			aB = *(*int32)(unsafe.Add(a, uint32(f+(l5+z))))
			P = J ^ aB ^ K
			aC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(O)%32)))+uint32(_consts[97]))))
			aD = *(*int32)(unsafe.Add(a, uint32(aC<<(uint(g)%32))+uint32(_consts[98])))
			aE = int32(*(*uint8)(unsafe.Add(a, uint32(P&N)+uint32(_consts[99]))))
			aF = *(*int32)(unsafe.Add(a, uint32(aE<<(uint(g)%32))+uint32(_consts[100])))
			e = ay | aA | aD | aF ^ E
			Q = f + 4
			if Q != 64 {
				h = Q
				i = b
				j = e
				f = h
				E = i
				b = j
				continue
			}
			break
			break
		}
		R = D - 1
		if R != 0 {
			B = b
			C = e
			D = R
			continue
		}
		break
		break
	}
	S = 6
	c = 1020
	T = int32(uint32(b)>>(uint(S)%32)) & c
	aG = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[101])))
	U = 14
	V = int32(uint32(b)>>(uint(U)%32)) & c
	aH = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[102])))
	W = 22
	X = int32(uint32(b)>>(uint(W)%32)) & c
	aI = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[103])))
	Y = int32(uint32(e)>>(uint(S)%32)) & c
	aJ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[104])))
	Z = int32(uint32(e)>>(uint(U)%32)) & c
	aK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[105])))
	aa = int32(uint32(e)>>(uint(W)%32)) & c
	aL = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[106])))
	ab = 2
	ac = e << (uint(ab) % 32) & c
	aM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[107])))
	ad = b << (uint(ab) % 32) & c
	aN = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aG | (aH | (aI | (aJ | (aK | aL) | aM))) | aN
	aO = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[109])))
	aP = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[110])))
	aQ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[111])))
	aR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[112])))
	aS = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[113])))
	aT = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[114])))
	aU = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[115])))
	aV = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aO | (aP | (aQ | (aR | (aS | (aT | (aU | aV))))))
	return
}
func Fn8683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var F, b, c, G, H, I, J, K, L, d, k, f, l, N, g, n int32
	var O, o, p, q, P, Q, R, S, r, h, T, e, U, V, i, W int32
	var X, Y, Z, aa, s, ab, ac, ad, t, ae, af, ag, ah, ai, aj, u int32
	var ak, al, v, am, w, x, y, z, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, A, B, ax, ay, az, aA, aB, aC, aD, aE, j int32
	var C, D, E, aF, aG, aH int64
	_, _, _, _, _, _, _, _, _ = Q, U, X, ab, ae, ah, ak, az, aD
	F = m.G0
	b = F - 912
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G == 0 {
		goto d
	}
e:
	if l3 == -1 {
		goto f
	}
	d = l3
g:
	k = 255
	if uint32(k) <= uint32(d) {
		goto h
	}
	f = d
i:
	l = f << 1
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l+(b+400)))) = uint8(N)
	if d != 0 {
		goto j
	}
k:
	q = c & 4
	if q != 0 {
		goto l
	}
m:
	r = c & 1
	if r == 0 {
		goto b
	}
	h = b + 128
	T = m.G0
	e = T - 16
	m.G0 = e
	if h != 0 {
		goto n
	}
o:
	m.G0 = e + 16
	aF = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	i = Fn27853(m, b+112, 25712092)
	a = m.M
	if i != 0 {
		goto p
	}
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+336)) = uint8(aa)
b:
	s = c & 16
	if s != 0 {
		goto q
	}
r:
	t = c & 8
	if t != 0 {
		goto s
	}
t:
	if c&32 != 0 {
		goto u
	}
	u = 9357320
v:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = l6
	ak = Fn11851(m, b+392, l5, l6)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = u
	if l4 != 0 {
		goto w
	}
	v = 9357320
x:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = v
	am = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = am
	if q != 0 {
		goto y
	}
	w = 9357320
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if r != 0 {
		goto A
	}
	x = 9357320
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	if s != 0 {
		goto C
	}
	y = 9357320
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	if t != 0 {
		goto E
	}
	z = 9357320
F:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 400
	an = Fn11852(m, b+396, 0, 9309724, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Fn9443(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(b)+396))
	at = Fn9245(m, ar, as, an)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+396))
	Fn9443(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	A = 0
	B = base.B2i32(at == A)
	if c&128 == A {
		j = B
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+24))
	az = m.T0[ay].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	j = B
c:
	m.G0 = b + 912
	return j
d:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 1 {
		j = 1
		goto c
	}
	goto e
a:
	return 0
f:
	L = *(*int32)(unsafe.Add(a, uint32(l0+20)+4))
	d = L
	goto g
h:
	f = k
	goto i
j:
	g = b + l + 398
	n = f + 1
G:
	O = 8316
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(O)
	o = 1
	p = n - o
	if uint32(o) < uint32(p) {
		g = g - 2
		n = p
		goto G
	}
	goto k
l:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	Q = Fn9116(m, b+378, 9, 9296957, b+96)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+387)) = uint8(S)
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	U = Fn27780(m, 0, 1000, e+8)
	a = m.M
	C = *(*int64)(unsafe.Add(a, uint32(e)+8))
	D = 1000000000
	E = base.I64_div_u_s(C, D)
	*(*int64)(unsafe.Add(a, uint32(h))) = E
	V = base.I32_div_u_s(base.I32_wrap_i64(C-E*D), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(V)
	goto o
p:
	aG = *(*int64)(unsafe.Add(a, uint32(i)))
	W = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	aH = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*uint32)(unsafe.Add(a, uint32(b)+92)) = uint32(aH)
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = base.I64_rotl(aG, int64(32))
	X = Fn9116(m, b+336, 29, 9294824, b+80)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+365)) = uint8(Z)
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	ab = Fn9116(m, b+128, 199, 9297388, b - -64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+327)) = uint8(ad)
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	ae = Fn9116(m, b+122, 5, 9296957, b+48)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+127)) = uint8(ag)
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	ah = Fn9116(m, b+112, 6, 9296963, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+118)) = uint8(aj)
	u = b + 112
	goto v
w:
	v = l4
	goto x
y:
	w = b + 378
	goto z
A:
	x = b + 336
	goto B
C:
	y = b + 128
	goto D
E:
	z = b + 122
	goto F
}
func Fn8757(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, D, c, b, d, E, F, G, H, I, J, p, K, q, L, N int32
	var O, P, r, Q, R, S, s, T, U, V, t, h, W, i, X, Y int32
	var j, u, Z, aa, ab, ac, ad, k, v, l, w, ae, af, ag, ah, ai int32
	var aj, ak, al, e, am, an, x, ao, ap, y, aq, z, ar, as, at, au int32
	var av, aw, ax, ay, az, n, A, o, B, aA, aB, aC, aD, aE, aF, aG int32
	var C, aH, aI, aJ, aK, f int32
	var aL, aM, aN, aO int64
	_ = aF
	g = 0
	D = m.G0
	c = D - 32
	m.G0 = c
	if l0 == g {
		f = g
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		f = g
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		f = g
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if E == 0 {
		f = g
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if F == 0 {
		f = g
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if G != 3 {
		goto e
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+645)))
	I = *(*int32)(unsafe.Add(a, uint32(d)+696))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	p = m.T0[J].(func(*base.Module, int32) int32)(m, d+692)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto j
	}
	if p == 1 {
		goto f
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	L = *(*int32)(unsafe.Add(a, _consts[117]))
	N = *(*int32)(unsafe.Add(a, uint32(q)+556))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	m.T0[O].(func(*base.Module, int32, int32, int32, int32))(m, q, 2014, 9210829, L)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = 0
b:
	m.G0 = c + 32
	return f
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Q = *(*int32)(unsafe.Add(a, uint32(r)+556))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.T0[R].(func(*base.Module, int32))(m, r)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+128))
	T = *(*int32)(unsafe.Add(a, uint32(s)+556))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.T0[U].(func(*base.Module, int32))(m, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if t != 1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[119]))
	if h == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if W == 26 {
		goto c
	}
	aL = *(*int64)(unsafe.Add(a, uint32(h)+216))
	*(*int64)(unsafe.Add(a, uint32(h)+216)) = aL + 1
c:
	if t == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+780))
	if i == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if X == 26 {
		goto d
	}
	aM = *(*int64)(unsafe.Add(a, uint32(i)+216))
	*(*int64)(unsafe.Add(a, uint32(i)+216)) = aM + 1
d:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+645)))
	if Y != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	u = 8
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 24
	aa = *(*int32)(unsafe.Add(a, uint32(j)+852))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	aN = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aN
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, j, c+u)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 1 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	v = *(*int32)(unsafe.Add(a, uint32(k)+556))
	l = *(*int32)(unsafe.Add(a, uint32(j)+128))
	w = *(*int32)(unsafe.Add(a, uint32(l)+520))
	if w != 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	m.T0[ag].(func(*base.Module, int32))(m, k)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
h:
	f = 0
	goto b
a:
	return 0
j:
	if p != 4 {
		goto e
	}
	goto f
l:
	C = *(*int32)(unsafe.Add(a, uint32(d)+128))
	aH = *(*int32)(unsafe.Add(a, _consts[120]))
	aI = *(*int32)(unsafe.Add(a, uint32(C)+556))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	m.T0[aJ].(func(*base.Module, int32, int32, int32, int32))(m, C, 2008, 9210829, aH)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	f = 0
	goto b
g:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+856))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+188))
	e = m.T0[al].(func(*base.Module, int32) int32)(m, aj)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if e == 0 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = *(*int32)(unsafe.Add(a, uint32(an)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	y = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, e, x)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = y
	if y == 0 {
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, e, d, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	A = *(*int32)(unsafe.Add(a, uint32(n)+556))
	o = *(*int32)(unsafe.Add(a, uint32(d)+128))
	B = *(*int32)(unsafe.Add(a, uint32(o)+520))
	if B != 0 {
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	m.T0[aC].(func(*base.Module, int32))(m, n)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
p:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+108))
	aF = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto h
k:
	ae = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.T0[ae].(func(*base.Module, int32, int32, int32, int32))(m, k, w, l+513, l)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto h
m:
	z = *(*int32)(unsafe.Add(a, uint32(d)+128))
	ar = *(*int32)(unsafe.Add(a, _consts[120]))
	as = *(*int32)(unsafe.Add(a, uint32(z)+556))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	m.T0[at].(func(*base.Module, int32, int32, int32, int32))(m, z, 2008, 9210829, ar)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto p
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 2
	ay = *(*int32)(unsafe.Add(a, uint32(b)+40))
	az = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aO = *(*int64)(unsafe.Add(a, uint32(az)+32))
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = aO
	f = e
	goto b
o:
	aA = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.T0[aA].(func(*base.Module, int32, int32, int32, int32))(m, n, B, o+513, o)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn8800(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, P, Q, t, u, R, d, S, T, v, U, w, V, h, W, X int32
	var x, y, Y, z, Z, i, j, A, b, f, B, c, aa, ab, l, ac int32
	var g, C, ad, e, ae, af, ag, D, ah, E, ai, n, aj, ak, o, al int32
	var am, p, an, ao, q, ap, aq, r, ar, as, F, at, G, H, au, av int32
	var s, aw, ax, I, ay, J, K, L, az, aA, aB, N, aC int32
	var O int64
	k = 0
	P = m.G0
	m.G0 = P - 32
	Q = m.G0
	if Q < k {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	d = m.T0[R].(func(*base.Module, int32, int32) int32)(m, u, 16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if d != 0 {
		goto j
	}
k:
	N = 0
l:
	aC = m.G0
	m.G0 = aC + 32
	return N
i:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
j:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(d))) = O
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = T
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = 96
	V = *(*int32)(unsafe.Add(a, uint32(v)+8))
	h = m.T0[V].(func(*base.Module, int32, int32) int32)(m, v, U*w+w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = 96
	y = X*x + x
	if y != 0 {
		goto m
	}
n:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = Y * 96
	if z != 0 {
		goto o
	}
p:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if Z != 0 {
		goto q
	}
	L = 0
r:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	N = d
	goto l
b:
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+28))
	m.T0[aA].(func(*base.Module, int32))(m, d)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto k
m:
	base.MemoryFill(m, h, int32(0), y)
	goto n
o:
	base.MemoryCopy(m, h, t, z)
	goto p
q:
	i = *(*int32)(unsafe.Add(a, _consts[121]))
	j = k
	A = k
s:
	b = h + j
	f = b + 88
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = j + t
	aa = *(*int32)(unsafe.Add(a, uint32(c+92)))
	ab = *(*int32)(unsafe.Add(a, uint32(B)+8))
	l = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, B, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	if l == 0 {
		goto b
	}
	g = c + 88
	C = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if C != 0 {
		goto t
	}
u:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto v
	}
w:
	D = 4
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c+D))))
	*(*uint8)(unsafe.Add(a, uint32(b+D))) = uint8(ah)
	E = 8
	ai = *(*int32)(unsafe.Add(a, uint32(c+E)))
	*(*int32)(unsafe.Add(a, uint32(b+E))) = ai
	n = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if n == 0 {
		goto c
	}
	if n == i {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aj + (n - ak)
c:
	o = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if o == 0 {
		goto d
	}
	if o == i {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = al + (o - am)
d:
	p = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if p == 0 {
		goto e
	}
	if p == i {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = an + (p - ao)
e:
	q = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if q == 0 {
		goto f
	}
	if q == i {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = ap + (q - aq)
f:
	r = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if r == 0 {
		goto g
	}
	if r == i {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ar + (r - as)
g:
	F = c + 36
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	if at == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	H = c + 68
	au = *(*int32)(unsafe.Add(a, uint32(H)))
	av = *(*int32)(unsafe.Add(a, uint32(G)+8))
	s = m.T0[av].(func(*base.Module, int32, int32) int32)(m, G, au+1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+36))) = s
	if s == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ax + 1
	if I == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	base.MemoryCopy(m, s, ay, I)
h:
	J = A + 1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(J) < uint32(K) {
		j = j + 96
		A = J
		goto s
	}
	L = K
	goto r
t:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	base.MemoryCopy(m, l, ad, C)
	goto u
v:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ae&64 == 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b+12))) = e + 16
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b+44))) = ag
	goto w
x:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
	goto y
}
func Fn9053(m *base.Module, l0 int32) {
	a := m.M
	var f, c, b, K, p, L, g, d, q, N, r, O, P, Q, h, s int32
	var t, u, R, v, S, T, U, i, w, V, e, W, x, X, Y, Z int32
	var j, y, aa, z, ab, ac, ad, k, A, ae, l, af, B, ag, ah, ai int32
	var aj, n, C, ak, D, al, E, am, an, ao, F, o, G, ap, aq, ar int32
	var as, H, I, at, J, au int32
	var av int64
	f = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	K = *(*int32)(unsafe.Add(a, _consts[122]))
	if K != 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 16
	Fn12006(m, 8580673, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
c:
	m.G0 = b - -64
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	Fn12006(m, 8558284, c+-48)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if J == 0 {
		goto c
	}
	Fn9443(m, J)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto c
i:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+48))
	as = *(*int32)(unsafe.Add(a, uint32(b)+52))
	H = ar
	I = as
	goto d
h:
	p = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if L == p {
		H = f
		I = p
		goto d
	}
	g = f
j:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(g+(l0+16)))))
	if uint32((d-32)&255) <= 94 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, _consts[122]))
	if 0 <= base.I32_extend8_s(d) {
		goto e
	}
	if t == 2 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if u != 0 {
		goto l
	}
m:
	Fn11750(m, c+-16, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+48))
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	i = U
	w = T
n:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i + 1
	*(*uint8)(unsafe.Add(a, uint32(i+w))) = uint8(d)
b:
	G = g + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(G) < uint32(ap) {
		g = G
		goto j
	}
	goto i
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if q != 0 {
		goto o
	}
p:
	Fn11750(m, c+-16, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	h = Q
	s = P
q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h + 1
	*(*uint8)(unsafe.Add(a, uint32(h+s))) = uint8(d)
	goto b
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 1 < uint32(N-r) {
		h = r
		s = q
		goto q
	}
	goto p
a:
	return
e:
	if d == 10 {
		goto r
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 31 < uint32(d) {
		goto f
	}
	if t != 0 {
		goto f
	}
	if e != 0 {
		goto s
	}
t:
	Fn11750(m, c+-16, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j = Z
	y = Y
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j + 1
	*(*uint8)(unsafe.Add(a, uint32(j+y))) = uint8(d)
	goto b
l:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 1 < uint32(R-v) {
		i = v
		w = u
		goto n
	}
	goto m
r:
	av = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_rotl(av, int64(32))
	Fn12006(m, 8558284, c+-32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto b
f:
	if e != 0 {
		goto v
	}
w:
	Fn11750(m, c+-16, 2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+52))
	k = ad
	A = ac
x:
	ae = 30812
	*(*uint16)(unsafe.Add(a, uint32(k+A))) = uint16(ae)
	l = k + 2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	af = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>4))+uint32(_consts[123]))))
	B = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if B != 0 {
		goto y
	}
z:
	Fn11750(m, c+-16, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	n = aj
	C = ai
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n + 1
	*(*uint8)(unsafe.Add(a, uint32(n+C))) = uint8(af)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d&15)+uint32(_consts[123]))))
	D = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if D != 0 {
		goto B
	}
g:
	Fn11750(m, c+-16, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+52))
	F = an
	o = ao
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o + 1
	*(*uint8)(unsafe.Add(a, uint32(F+o))) = uint8(ak)
	goto b
s:
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 1 < uint32(W-x) {
		j = x
		y = e
		goto u
	}
	goto t
v:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 2 < uint32(aa-z) {
		k = z
		A = e
		goto x
	}
	goto w
y:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if 1 < uint32(ag-l) {
		n = l
		C = B
		goto A
	}
	goto z
B:
	al = *(*int32)(unsafe.Add(a, uint32(b)+56))
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 1 < uint32(al-E) {
		F = D
		o = E
		goto C
	}
	goto g
	goto g
}
func Fn9353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, b, g, o, D, E, F, G, H, p, I, J, f, q, K, r int32
	var L, N, O, P, c, Q, k, i, s, l, n, R, t, S, u, T int32
	var U, v, j, V, w, x, W, y, X, Y, z, Z, aa, ab, ac, ad int32
	var ae, af, A, ag, d int32
	var ah, ai, aj, ak, B, e, h int64
	C = m.G0
	b = C - 80
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l3 != 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if D != 6 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	F = Fn9404(m, l1, g, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		goto c
	}
	d = 0
a:
	m.G0 = b + 80
	return d
c:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+7)))
	if H&8 != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if p == 7 {
		goto g
	}
	f = -1
	if l3 != 2 {
		d = f
		goto a
	}
	if p != 10 {
		d = f
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(g)+16))
	ai = int64(*(*uint16)(unsafe.Add(a, uint32(g+24))))
	if ah^7309453737124328563|(ai^29793) != 0 {
		d = f
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if K != 6 {
		d = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if L != 4 {
		d = f
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	aj = int64(*(*uint32)(unsafe.Add(a, uint32(N)+12)))
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	B = aj * ak
	if base.I32_wrap_i64(int64(uint64(B)>>32)) != 0 {
		d = f
		goto a
	}
	if 65535 < uint32(base.I32_wrap_i64(B)) {
		d = f
		goto a
	}
d:
	O = *(*int32)(unsafe.Add(a, _consts[124]))
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	P = 60
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b
	c = Fn9493(m, l3, 16, 48)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, _consts[125])) = 1
	*(*int32)(unsafe.Add(a, _consts[124])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b + 32
	if l3 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	m.T0[Z].(func(*base.Module, int32, int32))(m, c, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
i:
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	if ab != 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, _consts[125]))
	if ae < 2 {
		A = 0
		goto k
	}
	Fn11805(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
e:
	A = -1
k:
	*(*int32)(unsafe.Add(a, _consts[125])) = 0
	Fn9443(m, c)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		*(*int32)(unsafe.Add(a, _consts[124])) = O
		d = A
		goto a
	}
b:
	return 0
g:
	I = *(*int32)(unsafe.Add(a, uint32(g)+16))
	J = *(*int32)(unsafe.Add(a, uint32(g+19)))
	if I^1852991844|(J^1701667182) == 0 {
		goto d
	}
	d = -1
	goto a
h:
	k = l4
	i = c + 56
	s = l3
l:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	R = *(*int32)(unsafe.Add(a, uint32(l)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	*(*int32)(unsafe.Add(a, uint32(i-4))) = R
	*(*int32)(unsafe.Add(a, uint32(i-8))) = n
	if t&65280 != 0 {
		goto m
	}
n:
	u = s - 1
	if u != 0 {
		k = k + 4
		i = i + 16
		s = u
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	T = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	m.T0[T].(func(*base.Module, int32, int32))(m, c, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	v = l3
	j = c + 57
o:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if V == 0 {
		goto f
	}
	w = j - 9
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	y = W - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn11804(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
f:
	z = v - 1
	if z != 0 {
		v = z
		j = j + 16
		goto o
	}
	goto i
m:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = S + 1
	goto n
j:
	Fn11805(m, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	Fn9985(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn10124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, d, e, c, A, n, ab, ac, g, f, o, p, q, ad, r, s int32
	var t, B, C, D, u, E, v, ae, af, ag, ah, F, w, ai, aj, G int32
	var b, H, ak, al, I, am, J, an, K, L, ao, N, ap, j, k, l int32
	var aq, O, ar, as, P, at, h, Q, R, S, T, x, U, V, au, W int32
	var X, y, z, Y, Z, av, i int32
	aa = m.G0
	d = aa - 48
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = A | 1
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	if n == ab {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g != 0 {
		goto j
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w&16384 == 0 {
		goto l
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch ai - 1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		b = g
	}
a:
	if b != -1 {
		goto o
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	H = 0
	Fn11878(m, H, 9033744, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	i = H
c:
	m.G0 = d + 48
	return i
o:
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if al == b {
		goto p
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if uint32(j) <= uint32(b) {
		goto q
	}
	W = e + b<<4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+56))))
	if X != 0 {
		goto r
	}
	y = W + 48
	z = b + 1
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = z
	i = y
	goto c
i:
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	b = ac
	goto a
j:
	f = 0
	o = A
s:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != l1 {
		goto t
	}
u:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch ae - 1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
		b = f
		goto a
	}
x:
	goto k
g:
	F = f + 1
	if g != F {
		f = F
		o = o + 20
		goto s
	}
	goto x
t:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if q != ad {
		goto g
	}
	r = 0
	if q == r {
		v = r
		goto h
	}
	s = l1 + 16
	t = p + 16
	B = q
y:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if C == D {
		goto z
	}
	v = C - D
h:
	if v != 0 {
		goto g
	}
	goto u
z:
	u = 1
	E = B - u
	if E != 0 {
		s = s + u
		t = t + u
		B = E
		goto y
	}
	v = r
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	b = f
	goto a
v:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if ah&8 != 0 {
		b = f
		goto a
	}
	goto d
w:
	af = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if af == 0 {
		goto d
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if ag&64 == 0 {
		goto d
	}
	b = f
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = G
	b = G
	goto a
m:
	if w&524288 != 0 {
		b = g
		goto a
	}
	goto e
n:
	if w&4194304 == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if aj == 0 {
		goto e
	}
	b = g
	goto a
b:
	return 0
p:
	I = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if I&134217728 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = I | 134217728
	J = Fn11261(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = J
	K = J
B:
	L = Fn11305(m, K, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if L == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 1
	i = L
	goto c
A:
	am = *(*int32)(unsafe.Add(a, uint32(e)+44))
	K = am
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	N = 0
	Fn11878(m, N, 8463480, d+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	i = N
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l1
	if X == 20 {
		goto D
	}
	Y = 8464529
E:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = Y
	Z = 0
	Fn11878(m, Z, 8563775, d+32)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	i = Z
	goto c
q:
	k = b + 1
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = k
	l = k - j
	aq = *(*int32)(unsafe.Add(a, _consts[126]))
	O = *(*int32)(unsafe.Add(a, _consts[127]))
	if uint32(l) < uint32((aq-O)>>4) {
		goto F
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = Fn10119(m, as, j, l)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
	h = P
G:
	Q = b << 4
	R = h + Q + 48
	if uint32(l) < 2 {
		y = R
		z = k
		goto f
	}
	S = j << 4
	T = Q - S
	x = S + h + 56
H:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	U = 16
	V = T - U
	if V != 0 {
		T = V
		x = x + U
		goto H
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = au | 67108864
	y = R
	z = k
	goto f
F:
	*(*int32)(unsafe.Add(a, _consts[127])) = O + l<<4
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = ar
	goto G
D:
	Y = 8615690
	goto E
}
func Fn10316(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, g, h, s, t, u, b, i, J, K, k, L, v, N, w, O int32
	var P, Q, R, d, S, T, U, V, l, W, x, X, y, Y, Z, aa int32
	var z, ab, A, ac, ad, ae, af, n, ag, B, ah, C, ai, aj, ak, al int32
	var e, am, an, ao, ap, aq, D, ar, as, c, f, at, E, au, av, aw int32
	var ax, o, ay, j, az, aA, aB, p, aC, aD, q, F, aE, aF, r, aG int32
	var G, aH, H, aI, aJ, aK, aL, aM int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + I
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if h == 7 {
		goto k
	}
	if h == 10 {
		goto l
	}
	b = g
	i = h
m:
	if i != 8 {
		goto n
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 1
	T = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10293(m, d, 0, l0+T, l1, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if W == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	y = X - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11804(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	z = aa - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto b
	}
	Fn11600(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	return aM + 56
c:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + aF
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aG == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	aH = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aH - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn11804(m, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
g:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aK == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aL)+8)) = 1
	goto b
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(at) < 2 {
		goto o
	}
	E = Fn11286(m, f)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if av&64 != 0 {
		o = E
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aw - 1
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	o = ax
h:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = Fn11308(m, o, l0+ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if j == 0 {
		goto p
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aB == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + aD
	F = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	if F&65280 == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aE + 1
	goto b
k:
	c = g
	goto d
l:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = s + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if u == 7 {
		c = t
		goto d
	}
	b = t
	i = u
	goto m
q:
	if uint32(i) <= 2 {
		goto r
	}
	Fn10294(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
n:
	if i != 6 {
		goto q
	}
	Fn10303(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if L == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	w = N - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11804(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
i:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Q&6 == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = 0
	goto b
a:
	return 0
r:
	if h != 10 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if ac == 0 {
		goto e
	}
	ad = Fn10102(m, A)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ag == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ah - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11804(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
j:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ak&6 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+al)+8)) = 0
	goto b
e:
	e = Fn11261(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	if an != 2 {
		c = b
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ao + 1
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	D = aq - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		c = b
		goto d
	}
	Fn11322(m, e)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto c
o:
	o = f
	goto h
p:
	Fn10094(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10376(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, K, c, L, k, N, O, f, w, x, P, Q, g, i, y, z int32
	var R, S, b, A, B, T, C, l, U, V, n, W, X, Y, Z, o int32
	var d, aa, ab, j, ac, ad, ae, af, p, D, ag, ah, e, q, ai, aj int32
	var ak, al, am, an, h, ao, r, ap, aq, s, E, ar, as, at, au, F int32
	var av, aw, ax, t, ay, G, az, H, aA, aB, aC, u, aD, I, aE, J int32
	var aF, aG, aH int32
	_ = am
	v = 0
	K = m.G0
	c = K - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if N == 12 {
		goto k
	}
	f = k
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + w
	P = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if P == 0 {
		goto m
	}
	g = x
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if y&6 != 0 {
		goto o
	}
	switch y - 1 {
	case 0:
		goto p
	default:
		b = v
	case 7:
		goto q
	}
d:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if A != 8 {
		goto r
	}
	C = f
s:
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if U == 6 {
		goto t
	}
	n = Fn11650(m, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if n != 0 {
		o = n
		d = n
		goto f
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if X&6 == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Y)+8)) = 0
b:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aw&6 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if ay == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	H = az - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn11804(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
e:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + aC
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aD == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	aE = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aE - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn11804(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
g:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return aH + 56
k:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	f = O
	goto l
m:
	Fn10105(m, w, l0)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		g = 25638056
		goto n
	}
a:
	return 0
o:
	b = l0 + i
	goto d
q:
	z = l0 + i
	R = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if R != 0 {
		b = z
		goto d
	}
	Fn10105(m, i, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	b = 25638056
	goto d
p:
	b = i
	goto d
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	j = m.T0[ab].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, o, 2, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if j != 0 {
		goto u
	}
	Fn10374(m, l, o, c, b, l1, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
c:
	if d == 0 {
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if at&64 != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	F = au - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto b
	}
	Fn9443(m, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
h:
	Fn10322(m, f, g, l1, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
r:
	if A != 10 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if T != 8 {
		goto h
	}
	C = B + 8
	goto s
t:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	o = V
	d = 0
	goto f
u:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch ad - 10 {
	case 0:
		goto v
	default:
		e = j
	case 5:
		goto w
	}
x:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if ai&33554431 == 0 {
		goto i
	}
	Fn10373(m, q, e, b, l1, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = e
j:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ao == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + aq
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if E&65280 == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ar + 1
	goto c
v:
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	D = p + 8
	ag = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if ag == 0 {
		e = D
		goto x
	}
	Fn10354(m, p, b, l1, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	h = D
	goto j
w:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+af)+8)) = 1
	goto c
i:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	al = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[128])))
	am = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, e, e, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	h = e
	goto j
}
func Fn10465(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, J, i, K, d, c, p, L, q, N, O, r, P, Q, s, R int32
	var S, T, t, f, U, u, l, V, v, W, w, X, Y, x, Z, e int32
	var aa, j, ab, ac, ad, ae, b, y, af, ag, ah, z, ai, A, aj, ak int32
	var B, al, C, g, am, D, n, an, E, ao, ap, aq, F, ar, as, G int32
	var at, au, o, av, H, aw, I, ax, ay, az, h int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if K == 6 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aa == 6 {
		goto g
	}
	ad = Fn11655(m, i)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	b = ad
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if y == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = al + y
	g = Fn9490(m, C&-8+24)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	D = g + 16
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if n != 0 {
		goto i
	}
j:
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = an + 1
	if E != 0 {
		goto k
	}
l:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = l0 + aq
	*(*int32)(unsafe.Add(a, uint32(F))) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ap&ao&512 | 22
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ar&64 != 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	G = as - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto c
	}
m:
	Fn9443(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
c:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if av == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	aw = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aw - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11804(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
e:
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = az
b:
	return h + 28
f:
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p == 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = T + p
	f = Fn9490(m, t&-8+24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	u = f + 16
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l != 0 {
		goto o
	}
p:
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = V + 1
	if v != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R&S&512 | 22
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + W
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 262
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if X&64 != 0 {
		h = l1
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	x = Y - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		h = l1
		goto b
	}
s:
	Fn9443(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = l1
	goto b
n:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + L
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if N&64 != 0 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
	r = 262
u:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if P&64 != 0 {
		h = l1
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	s = Q - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s == 0 {
		goto s
	}
	h = l1
	goto b
t:
	r = 6
	goto u
a:
	return 0
o:
	base.MemoryCopy(m, u, d+16, l)
	goto p
q:
	base.MemoryCopy(m, u+l, c+16, v)
	goto r
g:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ab&64 != 0 {
		b = j
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ac + 1
	b = j
	goto d
h:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if af != 0 {
		goto v
	}
w:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + ah
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ai&64 != 0 {
		goto x
	}
	A = 262
y:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = A
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aj&64 != 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	B = ak - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B == 0 {
		goto m
	}
	goto c
v:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ag + 1
	goto w
x:
	A = 6
	goto y
i:
	base.MemoryCopy(m, D, e+16, n)
	goto j
k:
	base.MemoryCopy(m, D+n, b+16, E)
	goto l
}
func Fn10673(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var am, an, ao, r, H, I, ap, J, d, aq, ar, as, f, at, g, au int32
	var av, j, aw, c, K, ax, ay, k, l, az, aA, s, aB, L, t, u int32
	var v, N, O, P, w, Q, x, aC, y, z, R, aD, S, A, T, n int32
	var o, aE, U, aF, aG, V, B, W, C, h, aH, aI, aJ, X, Y, aK int32
	var e, Z, aa, ab, aL, D, ac, aM, p, aN, ad, aO, aP, aQ, aR, aS int32
	var aT, b, aU, aV, ae, af, ag, aW, E, ah, aX, q, aY, ai, aZ, a0 int32
	var i, aj, a1, a2, F, G, a3, ak, a4, a5, al, a6 int32
	var a7, a8, a9 int64
	am = m.G0
	m.G0 = am - 32
	an = m.G0
	if an < 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + ao
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if H != 8 {
		goto o
	}
	J = r
p:
	d = *(*int32)(unsafe.Add(a, uint32(J)))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = ar + as
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if aq != at {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 16 <= g {
		X = g
		goto f
	}
	if 0 < g {
		goto q
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(aw)))
	if g != -1 {
		goto r
	}
	y = j
s:
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	S = *(*int32)(unsafe.Add(a, uint32(z+(R|aD)<<2)))
	if S == -1 {
		goto t
	}
	A = S + z
	T = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if T == c {
		C = A
		goto g
	}
	n = A
	o = T
u:
	aE = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aE != R {
		goto d
	}
	if o == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if U != aF {
		goto d
	}
	aG = Fn28009(m, o+16, c+16, U)
	a = m.M
	if aG == 0 {
		C = n
		goto g
	}
d:
	V = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if V == -1 {
		goto v
	}
	B = V + z
	W = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if W != c {
		n = B
		o = W
		goto u
	}
	C = B
g:
	h = C
h:
	if h == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aI - h - 2
	e = h
e:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Z&65280 == 0 {
		p = e
		goto i
	}
	if Z&255 == 10 {
		goto w
	}
	D = e
x:
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	aM = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aM + 1
	p = D
i:
	a7 = *(*int64)(unsafe.Add(a, uint32(p)))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = l0 + aN
	aO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(ad))) = a7
	al = l1
y:
	a6 = m.G0
	m.G0 = a6 + 32
	return al + 28
n:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = a5
	goto y
b:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	b = m.T0[aT].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, aQ, 3, f, l0+aR)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != l0+aV {
		goto z
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a0 != 10 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if aj == 1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aj - 1
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if ak&65280 == 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = a4 + 1
	goto a
f:
	Y = X + d
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if aK == 0 {
		goto b
	}
	e = Y
	goto e
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aJ)+8)) = 1
	goto a
o:
	if H != 10 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if ap != 8 {
		goto k
	}
	J = I + 8
	goto p
q:
	if g&2 == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	X = av
	goto f
r:
	K = -2 - g
	ax = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(ax*24) <= uint32(K) {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)+16))
	k = ay + K
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if l == c {
		e = k
		goto e
	}
	if l == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if az != aA {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s != aB {
		goto c
	}
	L = 16
	t = 0
	if s == t {
		x = t
		goto l
	}
	u = l + L
	v = c + L
	N = s
B:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if O == P {
		goto C
	}
	x = O - P
l:
	if x == 0 {
		e = k
		goto e
	}
c:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = -1
	aC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	y = aC
	goto s
C:
	w = 1
	Q = N - w
	if Q != 0 {
		u = u + w
		v = v + w
		N = Q
		goto B
	}
	x = t
	goto l
t:
	h = 0
	goto h
v:
	h = 0
	goto h
w:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = aa + 8
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+17)))
	if aL == 0 {
		p = ab
		goto i
	}
	D = ab
	goto x
j:
	return 0
z:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ae&65280 == 0 {
		q = b
		goto m
	}
	if ae&255 == 10 {
		goto D
	}
	E = b
E:
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	aX = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aX + 1
	q = E
m:
	a8 = *(*int64)(unsafe.Add(a, uint32(q)))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = l0 + aY
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(ai))) = a8
	goto a
D:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = af + 8
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(af)+17)))
	if aW == 0 {
		q = ag
		goto m
	}
	E = ag
	goto E
A:
	a9 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	Fn9486(m, i)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto j
	}
	goto a
	goto a
}
func Fn10802(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, af, i, ag, e, A, j, B, ah, ai, aj, C, ak, D, al, E int32
	var F, k, am, an, G, o, p, ao, ap, aq, h, q, H, ar, I, r int32
	var J, l, n, as, K, at, au, L, s, N, t, u, f, O, av, v int32
	var P, aw, ax, b, Q, ay, az, R, S, w, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, d, aK, aL, T, U, aM, aN, aO, aP, aQ, c, aR int32
	var x, aS, V, aT, W, aU, aV, aW, aX, X, aY, Y, aZ, a0, Z, aa int32
	var a1, a2, a3, ab, ac, a4, ad, a5, a6, y int32
	var z, a7, ae float64
	_, _ = aZ, a2
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ag == 7 {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aL == 1 {
		goto p
	}
	T = 0
q:
	U = g + T
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aM&1 == 0 {
		goto r
	}
	aP = Fn10799(m, i, U, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto c
	}
	c = aP
a:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aS == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	aT = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aT - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	Fn11804(m, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
g:
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	if aW != 0 {
		goto s
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if X != 18 {
		goto t
	}
	if c != 0 {
		goto u
	}
	aZ = 25493620
	a0 = *(*int32)(unsafe.Add(a, _consts[129]))
	Z = a0 - 1
	*(*int32)(unsafe.Add(a, _consts[129])) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if Z == 0 {
		goto v
	}
w:
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if a1 == 1 {
		ad = aa
		goto h
	}
	y = aa
i:
	return y
o:
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A != 6 {
		goto x
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	H = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(q+(H|ar)<<2)))
	if I == -1 {
		goto y
	}
	r = I + q
	J = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if J == h {
		t = r
		goto j
	}
	l = r
	n = J
z:
	as = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if as != H {
		goto e
	}
	if n == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)+12))
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if K != at {
		goto e
	}
	au = Fn28009(m, n+16, h+16, K)
	a = m.M
	if au == 0 {
		t = l
		goto j
	}
e:
	L = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if L == -1 {
		goto A
	}
	s = L + q
	N = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if N != h {
		l = s
		n = N
		goto z
	}
	t = s
j:
	u = t
k:
	f = u
l:
	O = 1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if av&O == 0 {
		goto B
	}
	if f == 0 {
		c = O
		goto a
	}
	b = f
C:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Q != 10 {
		goto D
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	b = aK + 8
	goto C
x:
	if A == 4 {
		goto E
	}
	ao = Fn10797(m, e, g, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	if aq == 0 {
		f = ao
		goto l
	}
	c = 0
	goto a
E:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	B = 0
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ah&4 != 0 {
		goto F
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+16))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D+(al|j)<<2)))
	if E == -1 {
		o = B
		goto f
	}
	F = E
G:
	k = F + D
	am = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if am != j {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if an != 0 {
		goto m
	}
	p = k
n:
	f = p
	goto l
f:
	p = o
	goto n
F:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(j) < uint32(ai) {
		goto H
	}
I:
	p = 0
	goto n
H:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	C = aj + j<<4
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if ak != 0 {
		o = C
		goto f
	}
	goto I
J:
	o = B
	goto f
m:
	G = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if G != -1 {
		F = G
		goto G
	}
	goto J
c:
	return 0
y:
	u = 0
	goto k
A:
	u = 0
	goto k
B:
	v = 0
	if f == v {
		c = v
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if uint32(P) < 2 {
		c = v
		goto a
	}
	if P != 10 {
		c = 1
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+16)))
	c = base.B2i32(ax != 1)
	goto a
D:
	switch Q - 3 {
	case 0:
		goto d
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
	default:
	}
Q:
	d = 0
b:
	c = d ^ 1
	goto a
P:
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	d = base.B2i32(aJ != 0)
	goto b
O:
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if aF == 3283 {
		goto R
	}
	aG = Fn11669(m, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	d = aG
	goto b
N:
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+24))
	d = base.B2i32(aC != 0)
	goto b
d:
	d = 1
	goto b
M:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if 1 < uint32(S) {
		goto d
	}
	w = 0
	if S == w {
		d = w
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	if aA == 48 {
		d = w
		goto b
	}
	goto d
L:
	z = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(z, z) != 0 {
		goto S
	}
	ae = z
T:
	if base.F64_ne(ae, float64(0)) != 0 {
		goto d
	}
	goto Q
K:
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	d = base.B2i32(ay != 0)
	goto b
S:
	Fn11645(m, 18)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)))
	ae = a7
	goto T
R:
	d = 1
	goto b
p:
	T = 16
	goto q
r:
	aN = Fn10798(m, i, U, l0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	c = aN
	goto a
s:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	return aX
h:
	a5 = Fn10127(m, l0, ad)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto c
	}
	y = a5
	goto i
U:
	if c == 0 {
		goto V
	}
	a2 = 25493620
	a3 = *(*int32)(unsafe.Add(a, _consts[129]))
	ab = a3 - 1
	*(*int32)(unsafe.Add(a, _consts[129])) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ab == 0 {
		goto W
	}
X:
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if a4 != 1 {
		y = ac
		goto i
	}
	ad = ac
	goto h
t:
	if X == 34 {
		goto U
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto Y
	}
	Y = 2
Z:
	*(*int32)(unsafe.Add(a, uint32(l0+aY)+8)) = Y
	return l1 + 28
Y:
	Y = 3
	goto Z
u:
	return l1 + 56
v:
	*(*int32)(unsafe.Add(a, _consts[129])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto w
V:
	return l1 + 56
W:
	*(*int32)(unsafe.Add(a, _consts[129])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto X
}
func Fn11362(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, F, n, o, G, p, H, e, f, q, r, s, c, t, d, u int32
	var g, v, I, w, J, K, L, x, N, y, h, z, O, P, i, Q int32
	var A, R, j, B, S, C, T, U, k, V, W, X, D, Y, b, l int32
	var Z int32
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < 0 {
		goto h
	}
	n = 1
	if l0 == l1 {
		b = n
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o&8 != 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto e
	}
	if o&131072 == 0 {
		goto j
	}
	w = g
k:
	J = Fn11362(m, w, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		b = n
		goto b
	}
e:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if L != 0 {
		goto l
	}
f:
	b = 0
b:
	l = b
g:
	Z = m.G0
	m.G0 = Z + 32
	return l
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if G&1 != 0 {
		goto m
	}
	s = l0
n:
	c = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = base.B2i32(c == l1)
	if c == l1 {
		d = t
		goto c
	}
	if c != 0 {
		s = c
		goto n
	}
	d = t
c:
	u = d
o:
	l = u
	goto g
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if p == 0 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	e = H
	f = p - 1
q:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	r = base.B2i32(q == l1)
	if q == l1 {
		d = r
		goto c
	}
	if f != 0 {
		e = e + 4
		f = f - 1
		goto q
	}
	d = r
	goto c
p:
	u = 0
	goto o
j:
	v = Fn10043(m, g, 0, 1152)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if v == 0 {
		goto e
	}
	w = v
	goto k
a:
	return 0
l:
	x = 4
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if N&x != 0 {
		goto r
	}
	j = x
	B = 0
s:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	C = S + j
	T = *(*int32)(unsafe.Add(a, uint32(C-4)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	k = Fn10043(m, T, U, 1152)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	if l0 == k {
		goto d
	}
	W = Fn11362(m, k, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto d
	}
	l = 1
	goto g
r:
	y = 0
	h = y
	z = y
t:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	P = *(*int32)(unsafe.Add(a, uint32(O+h)))
	i = Fn11362(m, P, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if i != 0 {
		b = i
		goto b
	}
	A = z + 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if uint32(A) < uint32(R) {
		h = h + 4
		z = A
		goto t
	}
	b = i
	goto b
d:
	D = B + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if uint32(D) < uint32(Y) {
		j = j + 8
		B = D
		goto s
	}
	goto f
	goto f
}
func Fn11376(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, b, O, P, Q, r, R, i, s, S, c, t, T, U, V, W int32
	var X, j, u, n, v, w, o, f, Y, d, Z, e, aa, g, ab, x int32
	var ac, ad, y, z, A, B, ae, C, k, af, ag, ah, ai, D, E, F int32
	var aj, ak, al, G, am, H, h, I, an, ao, p, J, ap, aq, ar, K int32
	var as, L, at, au, q, l, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	_ = ac
	N = m.G0
	b = N - 32
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if O != 0 {
		goto f
	}
g:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	if r != 0 {
		goto h
	}
i:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if A != 0 {
		goto j
	}
k:
	F = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Fn11277(m, l0+88, aj+ak, F)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	if G != 0 {
		goto l
	}
m:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if as&1 != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+252))
	if L == 0 {
		goto b
	}
	at = m.T0[L].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q&2 != 0 {
		goto n
	}
	if q&1 != 0 {
		goto o
	}
	if q&268435456 != 0 {
		goto p
	}
	l = 8514493
c:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	Fn11874(m, 16, 9037655, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn11370(m, l0, l1)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		goto g
	}
a:
	return
h:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	i = R
	s = r * 24
q:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if S == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(i+20)))
	T = Fn11368(m, l0, c, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if V != 11 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = W&-16781313 | 16777216
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if X&128 == 0 {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, _consts[131]))
	u = *(*int32)(unsafe.Add(a, uint32(j)+4))
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	if 40 <= uint32(u-n) {
		goto t
	}
	v = 56
	w = u - j
	if uint32(w) <= uint32(v) {
		goto u
	}
	o = w
v:
	f = Fn9490(m, o)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, _consts[131])) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + o
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 56
	d = f + 16
w:
	ay = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aC
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Z | 8
	e = d
e:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aa != 1 {
		goto x
	}
	g = Fn9441(m, 40)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(g))) = aH
	x = g
y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	ac = Fn11293(m, l0+132, t, b+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
	y = 24
	z = s - y
	if z != 0 {
		i = i + y
		s = z
		goto q
	}
	goto i
r:
	e = c
	goto e
s:
	e = c
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(j))) = n + 40
	d = n
	goto w
u:
	o = v
	goto v
x:
	x = e
	goto y
j:
	if Q&1 != 0 {
		goto z
	}
	B = 109
A:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	C = A * 24
	k = ae
B:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if af != 0 {
		goto C
	}
D:
	D = 24
	E = C - D
	if E != 0 {
		C = E
		k = k + D
		goto B
	}
	goto k
z:
	B = 77
	goto A
C:
	ag = *(*int32)(unsafe.Add(a, uint32(k+20)))
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11369(m, ag, ah, l0, 1, B)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto D
l:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	H = G
	h = am
	I = F
E:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+96)))
	if an&4 != 0 {
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)+20))
	p = ao
	J = h + 24
G:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ap != 0 {
		goto H
	}
I:
	K = H - 1
	if K != 0 {
		H = K
		h = J
		I = p
		goto E
	}
	goto m
F:
	p = I
	J = h + 16
	goto G
H:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11367(m, aq, p, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto I
b:
	m.G0 = b + 32
	return
n:
	l = 8477682
	goto c
o:
	l = 8876335
	goto c
p:
	l = 8693426
	goto c
}
func Fn11610(m *base.Module, l0 int32) int32 {
	a := m.M
	var U, V, W, X, g, x, Y, Z, aa, y, ab, ac, ad, j, z, ae int32
	var af, ag, A, ah, B, ai, C, D, k, aj, ak, E, p, l, al, d int32
	var q, h, am, n, F, r, s, G, an, H, ao, I, J, e, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, t, aA, u, i, aB, aC, b int32
	var aD, K, aE, aF, L, aG, aH, o, v, N, w, O, P, Q, R, c int32
	var f, S, aI, T, aJ int32
	var aK, aL, aM, aN, aO, aP int64
	_, _, _ = ad, av, ay
	U = m.G0
	m.G0 = U - 32
	V = m.G0
	if V < 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 1073741824 <= uint32(W) {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b = Fn9490(m, (aB-int32(uint32(aC^-1)>>30)&1)<<4+48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 34359738369
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	aE = *(*int32)(unsafe.Add(a, uint32(i)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE
	Fn11599(m, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+19)))
	if aG&64 != 0 {
		goto i
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(L)+24))
	if o == 0 {
		goto c
	}
	v = b + 32
	N = o & 7
	if N != 0 {
		goto k
	}
	R = v
l:
	if uint32((o-1)&268435455) < 7 {
		goto c
	}
	c = R
m:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c+120))) = f
	*(*int32)(unsafe.Add(a, uint32(c+104))) = f
	*(*int32)(unsafe.Add(a, uint32(c+88))) = f
	*(*int32)(unsafe.Add(a, uint32(c+72))) = f
	*(*int32)(unsafe.Add(a, uint32(c+56))) = f
	*(*int32)(unsafe.Add(a, uint32(c+40))) = f
	*(*int32)(unsafe.Add(a, uint32(c+24))) = f
	*(*int32)(unsafe.Add(a, uint32(c+8))) = f
	S = c + 128
	if S != v+o<<4 {
		c = S
		goto m
	}
c:
	Fn11608(m, b, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	T = b
n:
	aJ = m.G0
	m.G0 = aJ + 32
	return T
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	X = m.G0
	g = X - 16
	m.G0 = g
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x < 0 {
		goto o
	}
	y = x
p:
	if y&1073741824 == 0 {
		goto q
	}
	ad = 25638692
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = 0
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if ae&4 != 0 {
		goto r
	}
	B = *(*int32)(unsafe.Add(a, _consts[133]))
	ai = *(*int32)(unsafe.Add(a, _consts[134]))
	C = *(*int32)(unsafe.Add(a, uint32(B+(ai|j)<<2)))
	if C == -1 {
		p = z
		goto b
	}
	D = C
s:
	k = D + B
	aj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aj != j {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if ak != 0 {
		goto d
	}
	l = k
e:
	if l != 0 {
		goto t
	}
	d = 0
u:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = Fn11606(m, q)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if 0 < n {
		goto v
	}
w:
	e = Fn9467(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aP
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = Fn11610(m, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = at
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	av = Fn11307(m, 25638692, au, g)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	u = h
f:
	m.G0 = g + 16
	T = u
	goto n
x:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = Fn9574(m, g, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aA | 256
	u = t
	goto f
o:
	Y = Fn11500(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = aa
	goto p
a:
	return 0
q:
	ab = Fn11610(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	u = ab
	goto f
b:
	l = p
	goto e
r:
	af = *(*int32)(unsafe.Add(a, _consts[135]))
	if uint32(j) < uint32(af) {
		goto y
	}
z:
	l = 0
	goto e
y:
	ag = *(*int32)(unsafe.Add(a, _consts[133]))
	A = ag + j<<4
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if ah != 0 {
		p = A
		goto b
	}
	goto z
A:
	p = z
	goto b
d:
	E = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if E != -1 {
		D = E
		goto s
	}
	goto A
t:
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	d = al
	goto u
v:
	F = 4
	r = n<<2 - F
	s = n<<(uint(F)%32) + h + 28
	G = n + 1
B:
	*(*int64)(unsafe.Add(a, uint32(s-4))) = 0
	an = *(*int32)(unsafe.Add(a, uint32(q)+184))
	H = *(*int32)(unsafe.Add(a, uint32(an+r)))
	if H != 0 {
		goto C
	}
D:
	I = 1
	J = G - I
	if uint32(I) < uint32(J) {
		r = r - 4
		s = s - 16
		G = J
		goto B
	}
	goto w
C:
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(h+32+(ao-32)&-16)+12)) = 5
	goto D
i:
	aH = *(*int32)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(b+aH<<4+40))) = 0
	goto j
k:
	w = v
	O = N
E:
	*(*int32)(unsafe.Add(a, uint32(w+8))) = 0
	P = w + 16
	Q = O - 1
	if Q != 0 {
		w = P
		O = Q
		goto E
	}
	R = P
	goto l
}
func Fn12233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var ag, f, o, G, e, H, g, ah, ai, aj, ak, al, am, h, i, j int32
	var I, an, k, ao, J, ap, aq, ar, as, p, q, r, s, at, au, K int32
	var av, L, N, O, t, u, P, aw, Q, ax, ay, v, w, x, y, R int32
	var az, S, l, T, z, aA, U, A, aB, n, V, B, aC, c, aD, W int32
	var aE, aF, aG, aH, C, X, aI, Y, aJ, Z, aa, ab, D, ac, aK, aL int32
	var ad, ae, d, af, aM, aN, aO, aP, E, F, b int32
	ag = m.G0
	f = ag - 16
	m.G0 = f
	if l7 != 0 {
		goto l
	}
m:
	o = 115
	if l0 == 0 {
		b = o
		goto a
	}
	if l2 == 0 {
		b = o
		goto a
	}
	if l1 != 0 {
		goto n
	}
	G = 44
o:
	e = *(*int32)(unsafe.Add(a, uint32(l0+G)))
	if e == 0 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	switch l3 - 1 {
	case 0, 1, 2:
		goto q
	case 3, 4:
		goto r
	default:
		b = o
	}
a:
	m.G0 = f + 16
	return b
l:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 0
	goto m
n:
	G = 48
	goto o
p:
	b = 522
	goto a
d:
	V = 2
	B = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aC = *(*int32)(unsafe.Add(a, _consts[136]))
	c = m.T0[aC].(func(*base.Module, int32) int32)(m, 80)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if c != 0 {
		goto s
	}
	ae = 0
t:
	d = ae
u:
	if d == 0 {
		b = V
		goto a
	}
	af = Fn12289(m, n, l2, d)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if af < 0 {
		goto v
	}
	if af == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	aP = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aP
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if E == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = d
y:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	F = 0
	if l7 == F {
		b = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = d
	b = F
	goto a
r:
	U = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if U != 0 {
		n = U
		goto d
	}
	A = Fn12286(m, 0, H)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = A
	if A != 0 {
		n = A
		goto d
	}
	b = 2
	goto a
q:
	g = 0
	if l2 == g {
		h = g
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch ah - 97 {
	case 0:
		goto z
	default:
		h = g
	case 6:
		goto A
	case 11:
		goto B
	case 16:
		goto C
	}
c:
	i = h
e:
	if i == 0 {
		goto g
	}
	j = 117
	if l3 != 1 {
		b = j
		goto a
	}
	if l6 == 0 {
		b = j
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l6))))
	an = *(*int32)(unsafe.Add(a, uint32(i)+40))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if I != k {
		goto h
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+1)))
	if ao != 0 {
		goto h
	}
	J = k - 34
	if 28 < uint32(J) {
		goto h
	}
	if int32(1)<<(uint(J)%32)&268435489 != 0 {
		goto g
	}
h:
	if I != 38 {
		b = j
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+1)))
	if ap != 35 {
		b = j
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+2)))
	if aq == 120 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 3878960
	u = 10
	P = base.I32_div_u_s(k&255, u)
	aw = base.I32_rem_u_s(P, u)
	Q = 48
	ax = aw | Q
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(ax)
	ay = k - P*u | Q
	*(*uint8)(unsafe.Add(a, uint32(f)+9)) = uint8(ay)
	v = l6 + 2
	w = f + 8
	if v == w {
		goto E
	}
	if v == 0 {
		goto F
	}
	if w == 0 {
		goto G
	}
	x = v
	y = w
H:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if R != az {
		goto I
	}
	S = 1
	if R != 0 {
		x = x + S
		y = y + S
		goto H
	}
	l = 1
f:
	if l == 0 {
		b = j
		goto a
	}
g:
	T = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if T != 0 {
		n = T
		goto d
	}
	z = Fn12286(m, 0, H)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = z
	if z != 0 {
		n = z
		goto d
	}
	b = 2
	goto a
C:
	am = Fn12692(m, l2, 8454078)
	a = m.M
	if am == 0 {
		h = g
		goto c
	}
	h = 25498320
	goto c
z:
	ak = Fn12692(m, l2, 8628297)
	a = m.M
	if ak != 0 {
		goto J
	}
	al = Fn12692(m, l2, 8523330)
	a = m.M
	if al == 0 {
		h = g
		goto c
	}
	i = 25498240
	goto e
A:
	aj = Fn12692(m, l2, 8479061)
	a = m.M
	if aj == 0 {
		h = g
		goto c
	}
	i = 25498080
	goto e
B:
	ai = Fn12692(m, l2, 8473308)
	a = m.M
	if ai == 0 {
		h = g
		goto c
	}
	i = 25498000
	goto e
J:
	i = 25498160
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 3878960
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k&15)+uint32(_consts[137]))))
	*(*uint8)(unsafe.Add(a, uint32(f)+13)) = uint8(ar)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>4))+uint32(_consts[137]))))
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(as)
	p = l6 + 3
	q = f + 12
	if p != q {
		goto K
	}
L:
	O = 0
M:
	t = O
j:
	if t == 0 {
		goto g
	}
	b = j
	goto a
K:
	if p == 0 {
		goto N
	}
	if q == 0 {
		goto O
	}
	r = p
	s = q
P:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[138]))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[138]))))
	L = au - av
	if L != 0 {
		O = L
		goto M
	}
	N = 1
	if K != 0 {
		r = r + N
		s = s + N
		goto P
	}
	goto L
N:
	t = -1
	goto j
O:
	t = 1
	goto j
E:
	l = 1
	goto f
F:
	l = 0
	goto f
G:
	l = 0
	goto f
I:
	l = 0
	goto f
b:
	return 0
s:
	base.MemoryFill(m, c, int32(0), int32(80))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B
	if B != 0 {
		goto Q
	}
R:
	aE = Fn12689(m, l2)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	C = aE
S:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	if C == 0 {
		goto i
	}
	if l4 != 0 {
		goto T
	}
U:
	if l5 != 0 {
		goto V
	}
W:
	if l6 == 0 {
		goto X
	}
	if l6 == 0 {
		goto Y
	}
	Z = Fn28022(m, l6)
	a = m.M
	aa = 0
	if aa < Z {
		goto Z
	}
	ab = aa
aa:
	D = ab
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = D
	ac = Fn12688(m, l6, D)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ac
	if ac != 0 {
		goto k
	}
i:
	Fn12232(m, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	d = 0
	goto u
ac:
	aG = Fn12225(m, W, l2, -1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	C = aG
	goto S
Q:
	W = *(*int32)(unsafe.Add(a, uint32(B)+80))
	if W != 0 {
		goto ac
	}
	goto R
k:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ad
	ae = c
	goto t
X:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	goto k
T:
	X = Fn12689(m, l4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = X
	if X == 0 {
		goto i
	}
	goto U
V:
	Y = Fn12689(m, l5)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Y
	if Y == 0 {
		goto i
	}
	goto W
Y:
	D = 0
	goto ab
Z:
	ab = Z
	goto aa
v:
	Fn12232(m, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	b = V
	goto a
w:
	Fn12232(m, d)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	b = 107
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	goto y
}
func Fn12457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, K, d, e, L, N, O, P, Q, c, n, R, S, o, g, T int32
	var h, v, i, w, U, x, j, y, k, V, z, A, p, B, W, q int32
	var X, Y, Z, C, aa, ab, r, s, ac, ad, ae, af, b, ag, ah, ai int32
	var aj, ak, al, D, am, f, t, an, E, F, G, H, l, I, u, ao int32
	var ap, aq int32
	J = m.G0
	m.G0 = J - 32
	K = m.G0
	if K < 0 {
		goto i
	}
	if l0 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if e == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if L != l3 {
		goto e
	}
	if l3 == 3 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if N != 0 {
		goto f
	}
j:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ae = Fn12503(m, ad, l1, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	b = ae
k:
	if b == 0 {
		goto l
	}
	if e == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch ah - 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if D != 0 {
		f = D
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = am
c:
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if t == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if an == 3 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if E == 0 {
		goto d
	}
	F = 65535
	G = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if uint32(F) <= uint32(G) {
		goto r
	}
	H = G
s:
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(H)
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = l2 + 1
	l = b
t:
	if l3 != 3 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if I == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(I)+28))
	if uint32(u) <= 65534 {
		goto u
	}
	ao = 65535
	*(*uint16)(unsafe.Add(a, uint32(l)+56)) = uint16(ao)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if ap&64 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = u
a:
	aq = m.G0
	m.G0 = aq + 32
	return
i:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if c != 0 {
		goto v
	}
w:
	Fn12396(m, l0, 1, 8460384)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
e:
	if l3 != 3 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+32))
	P = Fn12453(m, l0, O, l1, l2)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		b = P
		goto k
	}
b:
	return
x:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if S&8 != 0 {
		goto y
	}
	o = 10000000
z:
	if l2 <= o {
		goto A
	}
B:
	Fn12396(m, l0, 114, 9115263)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto a
v:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if 0 < n {
		goto x
	}
	goto w
C:
	h = l2 + g
	if h < n {
		goto D
	}
	if 1073741823 < uint32(h) {
		goto E
	}
	v = h << 1
F:
	if uint32(h) < 21 {
		goto G
	}
	i = v
H:
	w = e + 44
	if w != c {
		goto I
	}
J:
	W = *(*int32)(unsafe.Add(a, _consts[136]))
	q = m.T0[W].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if q == 0 {
		goto K
	}
	if g != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	r = q
N:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = i
	s = r
O:
	if l2 != 0 {
		goto P
	}
Q:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(s+h))) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = h
	l = e
	goto t
y:
	o = 1000000000
	goto z
A:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if g <= o-l2 {
		goto C
	}
	goto B
D:
	s = c
	goto O
E:
	v = 2147483647
	goto F
G:
	i = 40
	goto H
g:
	Z = *(*int32)(unsafe.Add(a, _consts[139]))
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, i)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if C != 0 {
		r = C
		goto N
	}
	Fn12391(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto a
I:
	if n != g+1 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	x = -1
	if c == 0 {
		p = x
		goto h
	}
	j = U
R:
	if j == 0 {
		p = x
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if y != 0 {
		goto S
	}
T:
	A = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if A != 0 {
		j = A
		goto R
	}
	p = 0
h:
	B = p
U:
	if B == 0 {
		goto g
	}
	goto J
S:
	k = y
V:
	if uint32(c) < uint32(k+20) {
		goto W
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if !(uint32(V) < uint32(c)) {
		B = 1
		goto U
	}
W:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if z != 0 {
		k = z
		goto V
	}
	goto T
K:
	Fn12391(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
L:
	base.MemoryCopy(m, q, c, g)
	goto M
P:
	base.MemoryCopy(m, s+g, l1, l2)
	goto Q
l:
	Fn12391(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	goto d
o:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+48))
	f = al
	goto c
n:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+44))
	f = aj
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	goto q
r:
	H = F
	goto s
u:
	*(*uint16)(unsafe.Add(a, uint32(l)+56)) = uint16(u)
	goto a
}
func Fn12636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bp, b, k, ac, ad, ae, bq, af, ag, ah, br, r, bs, ai, aj, ak int32
	var al, bt, am, an, ao, bu, s, t, bv, bw, ap, bx, u, by, bz, v int32
	var bA, aq, d, ar, as, w, o, at, au, bB, av, aw, ax, ay, bC, az int32
	var aA, aB, bD, x, y, bE, bF, bG, z, bH, bI, p, B, C, aC, bJ int32
	var aD, l, g, aE, aF, aG, aH, aI, aJ, D, aK, aL, E, aM, aN, F int32
	var aO, aP, aQ, aR, G, H, I, J, aS, aT, K, aU, aV, aW, e, aX int32
	var L, aY, bK, bL, bM, bN, bO, bP, aZ, N, O, a0, bQ, h, a1, n int32
	var i, a2, a3, a4, a5, a6, a7, P, a8, a9, Q, ba, bb, R, bc, bd int32
	var be, bf, S, T, U, V, bg, bh, W, bi, bj, bk, f, bl, X, bm int32
	var bR, bS, bT, bU, bV, bW, bn, Y, Z, bo, bX, j, A, bY, bZ, b0 int32
	var b1, b2, aa, b3, b4, b5, q, b6, ab, b7, b8, c int32
	_, _, _, _, _ = bv, by, bE, bH, bY
	bp = m.G0
	b = bp - 80
	m.G0 = b
	k = 1
	switch l3 - 5 {
	case 0:
		goto y
	case 1:
		goto z
	default:
		c = k
	case 5:
		goto A
	}
a:
	m.G0 = b + 80
	return c
h:
	b7 = *(*int32)(unsafe.Add(a, _consts[140]))
	m.T0[b7].(func(*base.Module, int32))(m, v)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	c = ab
	goto a
B:
	if l0 != 0 {
		goto C
	}
	q = 0
	Fn12269(m, q, q, q, 23, q)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	c = q
	goto a
A:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aD == 0 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(aD)+36))
	if l == 0 {
		goto m
	}
	g = 0
	if l == g {
		h = g
		goto c
	}
	if l4 == 0 {
		h = g
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aE == 0 {
		h = g
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aG = base.I32_rotl(aF, int32(15))
	aH = aF ^ 15104
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if aI != 0 {
		goto D
	}
	F = aH
	aO = aG
E:
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	aQ = F * 81
	aR = 7
	G = 5
	H = base.I32_rotl(aQ+base.I32_rotl(aO+F*9, aR)*G, aR) * G
	I = H ^ aQ + base.I32_rotl(H, int32(14))
	J = I ^ H + base.I32_rotl(I, int32(26))
	aS = J ^ I + base.I32_rotl(J, G)
	aT = aS ^ J + base.I32_rotl(aS, int32(24))
	K = aE - 1
	aU = aT & K
	aV = aP + aU*20
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW == 0 {
		h = g
		goto c
	}
	e = aV
	aX = aW
	L = 0
F:
	if aX != aT|-2147483648 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bK == 0 {
		goto j
	}
	if l4 != aY {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bL != 0 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bM == 0 {
		goto n
	}
j:
	bN = Fn28015(m, aY, l4)
	a = m.M
	if bN != 0 {
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bO != 0 {
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bP == 0 {
		goto n
	}
i:
	aZ = L + (aU + 1)
	if aZ&K != 0 {
		goto G
	}
	N = aP
H:
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == 0 {
		h = g
		goto c
	}
	a0 = L + 1
	if uint32(a0) <= uint32((aZ-O)&K) {
		e = N
		aX = O
		L = a0
		goto F
	}
	h = g
c:
	if h != 0 {
		c = k
		goto a
	}
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if a1 == 0 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(a1)+36))
	if n == 0 {
		goto o
	}
	i = 0
	if n == i {
		j = i
		goto d
	}
	if l4 == 0 {
		j = i
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if a2 == 0 {
		j = i
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a4 = base.I32_rotl(a3, int32(15))
	a5 = a3 ^ 15104
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if a6 != 0 {
		goto I
	}
	R = a5
	bc = a4
J:
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	be = R * 81
	bf = 7
	S = 5
	T = base.I32_rotl(be+base.I32_rotl(bc+R*9, bf)*S, bf) * S
	U = T ^ be + base.I32_rotl(T, int32(14))
	V = U ^ T + base.I32_rotl(U, int32(26))
	bg = V ^ U + base.I32_rotl(V, S)
	bh = bg ^ V + base.I32_rotl(bg, int32(24))
	W = a2 - 1
	bi = bh & W
	bj = bd + bi*20
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if bk == 0 {
		j = i
		goto d
	}
	f = bj
	bl = bk
	X = 0
K:
	if bl != bh|-2147483648 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bR == 0 {
		goto l
	}
	if l4 != bm {
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bS != 0 {
		goto l
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bT == 0 {
		goto p
	}
l:
	bU = Fn28015(m, bm, l4)
	a = m.M
	if bU != 0 {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bV != 0 {
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bW == 0 {
		goto p
	}
k:
	bn = X + (bi + 1)
	if bn&W != 0 {
		goto L
	}
	Y = bd
M:
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z == 0 {
		j = i
		goto d
	}
	bo = X + 1
	if uint32(bo) <= uint32((bn-Z)&W) {
		f = Y
		bl = Z
		X = bo
		goto K
	}
	j = i
d:
	if j != 0 {
		c = k
		goto a
	}
o:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	bY = Fn12600(m, l0, l1, 537, 2, l2, l4, A, A, 9348857, b)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	c = A
	goto a
z:
	v = Fn12689(m, l4)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	if v == 0 {
		goto B
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aq == 0 {
		goto N
	}
	d = v
	ar = aq
	as = k
O:
	w = ar
	o = d
P:
	at = w & 255
	switch at {
	case 0, 9, 10, 13, 32:
		goto Q
	default:
	}
	au = o + 1
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	w = bB
	o = au
	goto P
y:
	if l1 == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ac == 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+48))
	if ad == 0 {
		goto q
	}
	ae = Fn12297(m, ad, l4)
	a = m.M
	if ae != 0 {
		r = ae
		goto r
	}
q:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if bq == 1 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if af == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)+48))
	if ag == 0 {
		goto e
	}
	ah = Fn12297(m, ag, l4)
	a = m.M
	if ah != 0 {
		r = ah
		goto r
	}
e:
	br = Fn12234(m, l4)
	a = m.M
	r = br
r:
	if r != 0 {
		ap = r
		goto s
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if bs == 1 {
		goto R
	}
S:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	bv = Fn12600(m, l0, l1, 535, 2, l2, l4, t, t, 9348379, b+48)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	c = t
	goto a
s:
	bx = *(*int32)(unsafe.Add(a, uint32(ap)+48))
	if bx == 3 {
		c = k
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	by = Fn12600(m, l0, l1, 511, 2, l2, l4, u, u, 9321706, b - -64)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	c = u
	goto a
R:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = ai
	if l1 == ai {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aj == 0 {
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+48))
	if ak == 0 {
		goto t
	}
	al = Fn12297(m, ak, l4)
	a = m.M
	if al != 0 {
		s = al
		goto u
	}
t:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if bt == 1 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if am == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)+48))
	if an == 0 {
		goto f
	}
	ao = Fn12297(m, an, l4)
	a = m.M
	if ao != 0 {
		s = ao
		goto u
	}
f:
	bu = Fn12234(m, l4)
	a = m.M
	s = bu
u:
	if s != 0 {
		ap = s
		goto s
	}
	goto S
b:
	return 0
N:
	ab = k
	goto h
T:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(av)
	if l1 == av {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aw == 0 {
		goto v
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+48))
	if ax == 0 {
		goto v
	}
	ay = Fn12297(m, ax, d)
	a = m.M
	if ay != 0 {
		x = ay
		goto w
	}
v:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if bC == 1 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if az == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)+48))
	if aA == 0 {
		goto g
	}
	aB = Fn12297(m, aA, d)
	a = m.M
	if aB != 0 {
		x = aB
		goto w
	}
g:
	bD = Fn12234(m, d)
	a = m.M
	x = bD
w:
	if x == 0 {
		goto U
	}
	bG = *(*int32)(unsafe.Add(a, uint32(x)+48))
	if bG == 3 {
		p = as
		goto x
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	bH = Fn12600(m, l0, l1, 511, 2, l2, d, z, z, 9321766, b+32)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	p = z
x:
	if at == 0 {
		ab = p
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(w)
	B = o
	C = w
V:
	switch C & 255 {
	case 0:
		ab = p
		goto h
	default:
		d = B
		ar = C
		as = p
		goto O
	case 9, 10, 13, 32:
		goto W
	}
Q:
	goto T
U:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bE = Fn12600(m, l0, l1, 535, 2, l2, d, y, y, 9348433, b+16)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	p = y
	goto x
W:
	aC = B + 1
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	B = aC
	C = bJ
	goto V
D:
	aJ = aI
	D = l4 + 1
	aK = aH
	aL = aG
X:
	E = (aK + aJ&255) * 9
	aM = base.I32_rotl(E+aL, int32(7)) * 5
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aN != 0 {
		aJ = aN
		D = D + 1
		aK = E
		aL = aM
		goto X
	}
	F = E
	aO = aM
	goto E
Y:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	h = bQ
	goto c
n:
	goto Y
G:
	N = e + 20
	goto H
I:
	a7 = a6
	P = l4 + 1
	a8 = a5
	a9 = a4
Z:
	Q = (a8 + a7&255) * 9
	ba = base.I32_rotl(Q+a9, int32(7)) * 5
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bb != 0 {
		a7 = bb
		P = P + 1
		a8 = Q
		a9 = ba
		goto Z
	}
	R = Q
	bc = ba
	goto J
aa:
	bX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	j = bX
	goto d
p:
	goto aa
L:
	Y = f + 20
	goto M
C:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if b0&2 != 0 {
		goto ab
	}
	aa = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, aa, b3, b4, 23, aa)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	c = aa
	goto a
ab:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12391(m, b1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	c = 0
	goto a
}
func Fn13243(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, Z, j, aa, b, ab, y, o, ac, c, p, z, ad, k, ae, af int32
	var ag, ah, q, r, s, t, A, ai, B, h, C, e, aj, D, E, F int32
	var G, u, ak, al, H, am, an, v, ao, ap, d, aq, I, J, ar, K int32
	var L, as, at, au, av, aw, ax, N, O, P, w, Q, i, ay, f, az int32
	var R, aA, S, aB, aC, T, aD, aE, aF, aG, aH, g, U, aI, V, aJ int32
	var aK, aL, aM, l, W, aN, X, aO, Y int32
	var x int64
	n = 0
	if l0 == n {
		goto l
	}
	b = l0
m:
	if l1 == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ab <= 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	o = n
n:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(ac+o<<2)))
	if base.B2i32(y <= 0) == 0 {
		goto o
	}
p:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if e <= aj {
		goto q
	}
r:
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if an != 18 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v == 0 {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ao == 18 {
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, _consts[136]))
	d = m.T0[ap].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = x
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 18
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if I != 0 {
		goto v
	}
w:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if K == 0 {
		goto i
	}
	L = Fn12689(m, K)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	if L != 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	au = *(*int32)(unsafe.Add(a, _consts[140]))
	m.T0[au].(func(*base.Module, int32))(m, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
x:
	aw = *(*int32)(unsafe.Add(a, _consts[140]))
	m.T0[aw].(func(*base.Module, int32))(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if N != 0 {
		goto y
	}
z:
	aL = *(*int32)(unsafe.Add(a, _consts[140]))
	m.T0[aL].(func(*base.Module, int32))(m, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	return 0
j:
	return Y
l:
	Z = *(*int32)(unsafe.Add(a, _consts[136]))
	j = m.T0[Z].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if j == 0 {
		Y = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	b = j
	goto m
a:
	return 0
e:
	Y = b
	goto j
g:
	X = o + 1
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if X < aO {
		o = X
		goto n
	}
	goto e
o:
	p = 0
	z = y
A:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(ad+p)))
	if k == c {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ae != 18 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if af != 18 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag != ah {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q == r {
		goto B
	}
	if q == 0 {
		goto C
	}
	if r == 0 {
		goto D
	}
	s = q
	t = r
E:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if A != ai {
		goto F
	}
	B = 1
	if A != 0 {
		s = s + B
		t = t + B
		goto E
	}
	h = 1
b:
	if h != 0 {
		goto g
	}
h:
	C = z - 1
	if C != 0 {
		p = p + 4
		z = C
		goto A
	}
	goto p
B:
	h = 1
	goto b
C:
	h = 0
	goto b
D:
	h = 0
	goto b
F:
	h = 0
	goto b
c:
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 1
	aN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aN+W<<2))) = l
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	l = d
	goto c
q:
	if e <= 0 {
		goto G
	}
	if 9999999 < uint32(e) {
		goto f
	}
	D = 10000000
	E = 1
	F = int32(uint32(e+E) >> (uint(E) % 32))
	if uint32(D-F) < uint32(e) {
		goto H
	}
	G = F + e
I:
	u = G
J:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	al = *(*int32)(unsafe.Add(a, _consts[139]))
	H = m.T0[al].(func(*base.Module, int32, int32) int32)(m, ak, u<<2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if H == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	goto r
G:
	u = 10
	goto J
H:
	G = D
	goto I
s:
	l = c
	goto c
t:
	l = c
	goto c
u:
	l = c
	goto c
v:
	J = Fn12689(m, I)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	if J == 0 {
		goto x
	}
	goto w
y:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < O {
		goto K
	}
	V = N
L:
	aJ = *(*int32)(unsafe.Add(a, _consts[140]))
	m.T0[aJ].(func(*base.Module, int32))(m, V)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto z
K:
	P = 0
	w = P
	Q = P
	i = O
M:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = *(*int32)(unsafe.Add(a, uint32(ay+w)))
	if f == 0 {
		g = i
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if az != 18 {
		g = i
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if R == 0 {
		g = i
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if aA == 18 {
		g = i
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if S != 0 {
		goto N
	}
O:
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if T != 0 {
		goto P
	}
k:
	aF = *(*int32)(unsafe.Add(a, _consts[140]))
	m.T0[aF].(func(*base.Module, int32))(m, f)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	g = aH
d:
	U = Q + 1
	if U < g {
		w = w + 4
		Q = U
		i = g
		goto M
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = aI
	goto L
N:
	aB = *(*int32)(unsafe.Add(a, _consts[140]))
	m.T0[aB].(func(*base.Module, int32))(m, S)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto O
P:
	aD = *(*int32)(unsafe.Add(a, _consts[140]))
	m.T0[aD].(func(*base.Module, int32))(m, T)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn13289(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, D, d, E, F, n, G, o, H, I, J, u, g, h, K, L int32
	var N, O, b, P, Q, R, S, p, T, U, V, W, X, q, Y, v int32
	var w, x, Z, y, z, i, A, aa, ab, r, ac, ad, ae, af, B, j int32
	var k, ag, ah, C, ai, c, aj, ak, al, s, am, an, ao, l, ap int32
	var e, f int64
	t = 0
	D = m.G0
	d = D - 48
	m.G0 = d
	if l0 == t {
		goto b
	}
	switch l1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 8503873
	Fn13230(m, l0, 12, 9315432, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = d + 48
	return
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if q <= 0 {
		goto h
	}
	v = 1
	w = q - v
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != v {
		goto i
	}
	y = t
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y
	z = x + w<<2
	i = *(*int32)(unsafe.Add(a, uint32(z)))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if i == A {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if ab == 4 {
		l = i
		goto c
	}
	r = Fn13238(m, i)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if r == 0 {
		goto l
	}
m:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, ae, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if B == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(B)+200))
	if j == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 4
	ag = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = r
	ah = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ah - 1
	l = k
c:
	Fn13234(m, l0, l)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	n = Fn12523(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if n == 0 {
		goto n
	}
o:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(u)+200))
	if g == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 4
	K = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = n
	L = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = L - 1
	Fn13234(m, l0, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
d:
	O = *(*int32)(unsafe.Add(a, _consts[136]))
	b = m.T0[O].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if b != 0 {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, _consts[140]))
	m.T0[R].(func(*base.Module, int32))(m, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p != 0 {
		goto q
	}
r:
	Fn13234(m, l0, 0)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		goto b
	}
a:
	return
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)+132))
	I = *(*int32)(unsafe.Add(a, uint32(o)+128))
	Fn12269(m, H, 0, I, 12, o+136)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto o
p:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	Fn13234(m, l0, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
q:
	T = *(*int32)(unsafe.Add(a, uint32(p)+132))
	U = *(*int32)(unsafe.Add(a, uint32(p)+128))
	Fn12269(m, T, 0, U, 12, p+136)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto r
h:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8592135
	Fn13230(m, l0, 23, 9315432, d+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
i:
	Z = *(*int32)(unsafe.Add(a, uint32(x+q<<2-8)))
	y = Z
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8885386
	Fn13230(m, l0, 10, 9315432, d+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
l:
	Fn13228(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto m
e:
	C = 0
	ai = *(*int32)(unsafe.Add(a, _consts[136]))
	c = m.T0[ai].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if c != 0 {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, _consts[140]))
	m.T0[ak].(func(*base.Module, int32))(m, r)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if s == 0 {
		l = C
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)+132))
	an = *(*int32)(unsafe.Add(a, uint32(s)+128))
	Fn12269(m, am, 0, an, 12, s+136)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	l = C
	goto c
s:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	l = c
	goto c
}
func Fn13700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var d, B, b, C, D, s, E, j, t, F, n, G, u, H, f, o int32
	var v, I, w, x, p, g, h, q, y, J, k, l, z, A, K, L int32
	var N, O, P, Q, e, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, c, ag, ah, ai, aj, ak, al, r int32
	var i int64
	d = 0
	B = m.G0
	b = B - 80
	m.G0 = b
	if l0 == d {
		goto h
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = i
	j = 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	t = Fn15810(m, j, 2, 8989007, 1760)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	if t == 0 {
		c = d
		goto b
	}
	n = Fn15810(m, 32, 4, 8989007, 1763)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	if n == 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	u = Fn15810(m, 32, 2, 8989007, 1767)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	if u == 0 {
		c = d
		goto b
	}
	f = l7
i:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(o-9) < 5 {
		goto e
	}
	if o == 32 {
		goto e
	}
	if o == 0 {
		goto c
	}
	v = Fn14712(m, f, 47, 1, 9145, b+28)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	switch v + 1 {
	case 0:
		goto j
	case 1:
		c = v
		goto b
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if w == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	p = x
	g = d
	h = 1
	q = w
l:
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if y == 0 {
		k = q
		l = g
		goto f
	}
	if h-1 == g {
		k = q
		l = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(x+g<<2))) = y
	J = *(*int32)(unsafe.Add(a, uint32(b)+48))
	k = J
	l = g + 1
f:
	if uint32(h) < uint32(k) {
		p = p + 4
		g = l
		h = h + 1
		q = k
		goto l
	}
	z = l
m:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 5 <= uint32(A) {
		goto n
	}
	if A != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if O == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Q = 0
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
c:
	e = 1
	if l6 == 0 {
		c = e
		goto b
	}
	if l4 == 0 {
		c = e
		goto b
	}
	if l2 == 0 {
		c = e
		goto b
	}
	if l1 == 0 {
		c = e
		goto b
	}
	if l3 == 0 {
		c = e
		goto b
	}
	if l5 == 0 {
		c = e
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn15908(m, R, 8989007, 1839)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	U = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l2))) = U
	V = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn15908(m, V, 8989007, 1842)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l3))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l4))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l5)))
	Fn15908(m, Z, 8989007, 1845)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l5))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l6))) = ac
	r = e
g:
	m.G0 = b + 80
	return r
h:
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8989007, 1749, 8441698)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	s = 0
	Fn15028(m, 20, 786690, s, s)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		r = d
		goto g
	}
a:
	return 0
b:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn15908(m, ag, 8989007, 1852)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn15908(m, ai, 8989007, 1853)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn15908(m, ak, 8989007, 1854)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	r = c
	goto g
e:
	f = f + 1
	goto i
d:
	c = 0
	goto b
j:
	Fn15026(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn15027(m, 8989007, 1785, 8441698)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	Fn15028(m, 20, 524550, 9264936, b+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto d
k:
	z = d
	goto m
n:
	Fn15026(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15027(m, 8989007, 1806, 8441698)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn15028(m, 20, 524550, 9244384, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn14059(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, p, X, i, q, r, f, g, Y, Z, aa, s, ab, t, j, ac int32
	var ad, ae, af, ag, u, v, ah, ai, aj, ak, al, am, w, x, b, h int32
	var c, y, z, A, B, an, C, D, ao, ap, aq, E, F, ar, k, as int32
	var at, au, av, G, H, I, aw, J, K, l, L, N, O, ax, n, ay int32
	var e, P, az, Q, aA, aB, R, S, o, T, aC, d, U, aD, aE, V int32
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(W)))
	if p == 65536 {
		goto i
	}
	if p != 131071 {
		goto j
	}
	i = 23328560
k:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if q == 0 {
		goto f
	}
	if l1 == 256 {
		goto l
	}
	r = l1
m:
	f = q
	g = i
n:
	if l1 != f {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ab != 0 {
		goto p
	}
	t = 4
q:
	j = *(*int32)(unsafe.Add(a, uint32(g+t)))
	if j == 0 {
		goto b
	}
	ac = m.T0[j].(func(*base.Module) int32)(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto e
	}
	ae = Fn14038(m, l0, ac)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto e
	}
	if ae != 0 {
		goto b
	}
	if l1 != 772 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ag == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	if v == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u)+336))
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v)+336))
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+1976))
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+1980))
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	am = *(*int32)(unsafe.Add(a, uint32(al)+52))
	if am != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if w == 0 {
		goto b
	}
	x = 0
	b = x
	h = x
	c = w
r:
	if int32(1)<<(uint(b)%32)&116 != 0 {
		goto s
	}
	y = 0
t:
	if y != 0 {
		d = c
		goto c
	}
	if b < 0 {
		d = c
		goto c
	}
	if c <= b {
		d = c
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if z != 0 {
		goto u
	}
	A = 4160
v:
	B = *(*int32)(unsafe.Add(a, uint32(l0+A)))
	if B == 0 {
		goto w
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	if z != 0 {
		goto x
	}
	D = 4164
y:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+D)))
	ap = Fn28008(m, B, 2, ao)
	a = m.M
	if ap == 0 {
		E = C
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(C)+20))
	k = aq
z:
	as = *(*int32)(unsafe.Add(a, uint32(k+h+4)))
	if as == 0 {
		d = c
		goto c
	}
	if b != 3 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)+64))
	au = Fn13712(m, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	H = *(*int32)(unsafe.Add(a, uint32(G)+36))
	if H != 0 {
		goto A
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(I)+972))
	J = I + 964
	K = aw
B:
	l = 0
	L = *(*int32)(unsafe.Add(a, uint32(J)))
	if L == l {
		o = l
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+960))
	if O == 0 {
		o = l
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(N)+968))
	n = 0
C:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(K+n<<1))))
	e = ax + 36
	P = O
D:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(e-28))))
	if ay != az {
		goto E
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if aA == 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e-16)))
	if aB != 408 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e-4)))
	if R == 0 {
		goto d
	}
	if R != au {
		goto d
	}
	o = 1
h:
	T = o
F:
	if T != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	d = aC
c:
	U = b + 1
	if uint32(U) < uint32(d) {
		b = U
		h = h + 20
		c = d
		goto r
	}
b:
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if V != 0 {
		f = V
		g = g + 12
		goto n
	}
f:
	return 0
i:
	i = 23328496
	goto k
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	return base.B2i32(l1 == X)
l:
	r = 65280
	goto m
o:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+116))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+40)))
	if aa&8 == 0 {
		goto G
	}
	if f == 256 {
		goto H
	}
	s = f
I:
	if r <= s {
		goto f
	}
	goto b
G:
	if l1 < f {
		goto b
	}
	goto f
H:
	s = 65280
	goto I
p:
	t = 8
	goto q
e:
	return 0
a:
	if l2 != 0 {
		goto J
	}
K:
	return 1
s:
	y = base.B2i32(uint32(b) <= 6)
	goto t
g:
	F = *(*int32)(unsafe.Add(a, uint32(E)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(F+h)))
	if ar == 0 {
		d = c
		goto c
	}
	k = F
	goto z
u:
	A = 4168
	goto v
w:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	E = an
	goto g
x:
	D = 4172
	goto y
A:
	J = G + 40
	K = H
	goto B
L:
	T = 0
	goto F
d:
	S = n + 1
	if S != L {
		n = S
		goto C
	}
	goto L
E:
	Q = P - 1
	if Q != 0 {
		e = e + 60
		P = Q
		goto D
	}
	goto d
J:
	aD = m.T0[j].(func(*base.Module) int32)(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aD
	goto K
}
func Fn14716(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, H, e, I, J, K, L, N, O, P, f, v, Q, R, w, S int32
	var x, T, U, V, c, n, h, W, X, b, y, z, A, Y, k, Z int32
	var aa, ab, o, p, ac, ad, q, l, ae, af, ag, ah, ai, i, aj, ak int32
	var r, s, t, al, B, g, am, an, ao, ap, aq, C, ar, D, E, as int32
	var at, F, au, av, G, u, aw, ax, j int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	d = 0
	H = m.G0
	e = H - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch I + 1 {
	case 0:
		f = d
		goto b
	case 1:
		goto i
	default:
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = base.B2i32(P != 0)
b:
	v = f
j:
	if v == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = V
m:
	if c < 0 {
		goto n
	}
	if l1 == 0 {
		j = c
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n != 0 {
		goto o
	}
	h = Fn15905(m, c, 8978033, 227)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	if h == 0 {
		u = d
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = h
	y = X
	z = h
	A = h
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	if y != 0 {
		goto q
	}
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Y)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ay = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+25)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+17)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+9)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+1)) = aB
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+31)))
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(aC)
	aD = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(aD)
	aE = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	aF = int64(uint64(aE) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(aF)
	aG = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+28)))
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(aG)
	aH = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	aI = int64(uint64(aH) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+37)) = uint8(aI)
	aJ = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	aK = int64(uint64(aJ) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+38)) = uint8(aK)
	aL = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	aM = int64(uint64(aL) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+39)) = uint8(aM)
	aN = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(aN)
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aa = int32(uint32(Z) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(ab)
	o = b + 43
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if p != 0 {
		goto r
	}
s:
	q = e + 12
	l = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ae != 0 {
		i = l
		goto d
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if af != 4 {
		i = l
		goto d
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if ag&253 != 1 {
		i = l
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ah == 0 {
		i = l
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	i = base.B2i32(ai != 0)
d:
	if i == 0 {
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aj != 0 {
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = ak + 4
	if q == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	if s != 0 {
		goto v
	}
	t = Fn15905(m, r, 8978033, 180)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if t == 0 {
		goto g
	}
	B = t
	g = t
w:
	*(*int32)(unsafe.Add(a, uint32(q))) = B
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ap = int32(uint32(ao) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(aq)
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if C == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	base.MemoryCopy(m, g+4, ar, C)
f:
	G = r
x:
	if 0 < G {
		j = c
		goto c
	}
	u = A
e:
	Fn15908(m, u, 8978033, 251)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
n:
	j = -1
c:
	m.G0 = e + 16
	return j
q:
	if c == 0 {
		j = c
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, b, ax, c)
	j = c
	goto c
i:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if J == 0 {
		f = d
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if K != 4 {
		f = d
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if L&253 != 1 {
		f = d
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if N == 0 {
		f = d
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	v = base.B2i32(O != 0)
	goto j
k:
	Fn15026(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15027(m, 8978033, 204, 9029943)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 50, 106, w, w)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		u = d
		goto e
	}
a:
	return 0
l:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	c = T + U + 47
	goto m
o:
	b = n
	y = x
	z = n + c
	A = 0
	goto p
r:
	if p != 0 {
		goto y
	}
z:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o + ad
	goto s
y:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	base.MemoryCopy(m, o, ac, p)
	goto z
g:
	Fn15908(m, 0, 8978033, 194)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	G = -1
	goto x
h:
	Fn15026(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn15027(m, 8978033, E, 8803399)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	F = 0
	Fn15028(m, 50, D, F, F)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto g
t:
	D = 107
	E = 159
	goto h
u:
	D = 103
	E = 164
	goto h
v:
	B = s + r
	g = s
	goto w
}
func Fn15716(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, d, b, S, j, n, T, o, p, U, V, q, r, W, X, k int32
	var Y, Z, e, f, aa, s, t, u, ab, v, ac, w, ad, ae, g, af int32
	var x, y, z, ag, A, ah, B, ai, aj, h, ak, C, D, E, al, F int32
	var am, G, an, ao, i, ap, H, I, J, aq, K, ar, L, as, at, l int32
	var N, au, O, av, P, aw, ax, ay, az, Q, aA, aB, aC, aD, aE, c int32
	R = m.G0
	d = R - 16
	m.G0 = d
	b = Fn15906(m, 80, 8988734, 273)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if b != 0 {
		goto e
	}
f:
	c = 0
c:
	m.G0 = d + 16
	return c
b:
	return 0
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j != 0 {
		goto g
	}
	o = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != 0 {
		goto i
	}
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto k
	}
l:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e&2048 != 0 {
		goto m
	}
	if e&49648 != 0 {
		goto n
	}
	if e&1536 != 0 {
		goto o
	}
	if e&12288 != 0 {
		goto p
	}
	if e&6 != 0 {
		goto a
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if l != 0 {
		goto q
	}
	O = 0
r:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	if p != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = av
	P = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if P == 0 {
		c = b
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ay = Fn15659(m, P, aw, d+12, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = aA + 1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15528(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	c = b
	goto c
a:
	Fn15712(m, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	goto f
g:
	n = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = n + 1
	if base.B2i32(0 < n) == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	o = T
	goto h
i:
	r = Fn15919(m, q, 8988734, 286)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	if r == 0 {
		goto a
	}
	goto j
k:
	Y = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = Y + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	goto l
m:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f != 0 {
		goto s
	}
t:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if s == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if t == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+40))
	if u == 0 {
		goto u
	}
	v = m.T0[u].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	w = v
v:
	if w != 0 {
		c = b
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15491(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	aa = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aa + 1
	goto t
u:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = ab
	goto v
n:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g != 0 {
		goto w
	}
x:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if x == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if y == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+108))
	if z == 0 {
		goto y
	}
	A = m.T0[z].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	B = A
z:
	if B != 0 {
		c = b
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15733(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	af = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = af + 1
	goto x
y:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
	B = ag
	goto z
o:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h != 0 {
		goto A
	}
B:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if C == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if D == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+44))
	if E == 0 {
		goto C
	}
	F = m.T0[E].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	G = F
D:
	if G != 0 {
		c = b
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15050(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	ak = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ak + 1
	goto B
C:
	al = *(*int32)(unsafe.Add(a, uint32(b)+24))
	G = al
	goto D
p:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i != 0 {
		goto E
	}
F:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if H == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if I == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+44))
	if J == 0 {
		goto G
	}
	K = m.T0[J].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	L = K
H:
	if L != 0 {
		c = b
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15508(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	ap = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ap + 1
	goto F
G:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	L = aq
	goto H
q:
	N = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = N + 1
	if base.B2i32(0 < N) == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	O = au
	goto r
}
func Fn16977(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, H, ae, aD, I, af, aE, c, J, j, aF, aG, aH, k, l int32
	var K, n, aI, aJ, aK, o, g, aL, ag, aM, L, ah, aN, h, aO, ai int32
	var aP, aQ, N, aj, O, ak, P, p, aR, aS, aT, Q, al, aU, aV, aW int32
	var am, aX, q, an, aY, r, d, R, s, aZ, a0, a1, t, a2, S, u int32
	var a3, a4, a5, v, a6, a7, ao, a8, a9, ap, e, T, w, ba, bb, bc int32
	var x, bd, U, y, be, bf, bg, z, bh, bi, aq, bj, bk, ar, as, at int32
	var au, V, A, bl, bm, bn, W, av, aw, bo, bp, bq, X, br, Y, f int32
	var Z, B, bs, bt, bu, C, bv, aa, D, bw, bx, by, E, ax, bz, ay int32
	var bA, bB, az, aA, ab, aB, ac, F, bC, bD, bE, ad, aC, bF, bG, bH int32
	var G int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if H == 0 {
		goto b
	}
	ae = b + 80
	if H == 0 {
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aD
s:
	af = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if af != 0 {
		goto t
	}
u:
	if I <= 0 {
		goto b
	}
	c = 0
v:
	J = *(*int32)(unsafe.Add(a, uint32(b)+44))
	j = 0
	if J == j {
		k = j
		goto c
	}
	if c < 0 {
		k = j
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	if aF <= c {
		k = j
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+c<<2)))
	k = aH
c:
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	n = 0
	if K == n {
		o = n
		goto d
	}
	if c < 0 {
		o = n
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	if aI <= c {
		o = n
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+c<<2)))
	o = aK
d:
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ag = -2
	if g == 0 {
		N = ag
		goto n
	}
	if l == 0 {
		goto w
	}
	L = 1
	if l == L {
		goto x
	}
	ah = l - L
y:
	aN = Fn28008(m, g, 0, ah)
	a = m.M
	if aN != 0 {
		N = ag
		goto n
	}
	h = l
z:
	if 2 <= uint32(h) {
		goto A
	}
	ai = h
B:
	aP = Fn16865(m, i, g, ai, aL, 2, 0, ae)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	N = aP
n:
	if 0 < N {
		goto b
	}
	aj = c + 1
	if I != aj {
		c = aj
		goto v
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = O
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ak == O {
		goto C
	}
	al = ak
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 62
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = al
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aV = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		G = O
		goto e
	}
b:
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if am == 0 {
		goto E
	}
	aX = *(*int32)(unsafe.Add(a, uint32(am)))
	q = aX
F:
	an = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if an == 0 {
		goto G
	}
	aY = *(*int32)(unsafe.Add(a, uint32(an)))
	r = aY
H:
	if 0 < q {
		goto I
	}
J:
	if 0 < r {
		goto K
	}
L:
	as = 0
	if base.B2i32(q <= as)&base.B2i32(r <= as) != 0 {
		goto f
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if au == at {
		goto M
	}
	av = au
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 63
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = av
	aw = 0
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bp = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, aw, l0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		G = aw
		goto e
	}
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X == 0 {
		goto g
	}
	if X == 0 {
		goto O
	}
	br = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = br
P:
	if Y <= 0 {
		goto g
	}
	f = 0
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	B = 0
	if Z == B {
		C = B
		goto h
	}
	if f < 0 {
		C = B
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bs <= f {
		C = B
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+f<<2)))
	C = bu
h:
	bv = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+52))
	D = 0
	if aa == D {
		E = D
		goto i
	}
	if f < 0 {
		E = D
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bw <= f {
		E = D
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	by = *(*int32)(unsafe.Add(a, uint32(bx+f<<2)))
	E = by
i:
	ax = *(*int32)(unsafe.Add(a, uint32(E)))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ax == 0 {
		az = -2
		goto R
	}
	ay = 0
	bA = Fn16865(m, i, ax, bv, bz, 7, ay, ay)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	az = bA
R:
	if 0 < az {
		goto g
	}
	aA = f + 1
	if Y != aA {
		f = aA
		goto Q
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = ab
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aB == ab {
		goto S
	}
	aC = aB
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 64
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aC
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bG = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		G = ab
		goto e
	}
g:
	G = 1
e:
	return G
r:
	I = -1
	goto s
t:
	Fn15908(m, af, 8974116, 933)
	a = m.M
	aE = m.ExcPending
	if aE == 0 {
		*(*int32)(unsafe.Add(a, uint32(ae))) = 0
		goto u
	}
a:
	return 0
w:
	aM = Fn28022(m, g)
	a = m.M
	h = aM
	goto z
x:
	ah = L
	goto y
A:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(h+g-1))))
	ai = h - base.B2i32(aO == 0)
	goto B
C:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	p = 0
	if P == p {
		Q = p
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(P)))
	if aR <= p {
		Q = p
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+0)))
	Q = aT
o:
	al = Q
	goto D
E:
	q = -1
	goto F
G:
	r = -1
	goto H
I:
	d = 0
U:
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = 0
	if R == s {
		t = s
		goto j
	}
	if d < 0 {
		t = s
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if aZ <= d {
		t = s
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+d<<2)))
	t = a1
j:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	u = 0
	if S == u {
		v = u
		goto k
	}
	if d < 0 {
		v = u
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if a3 <= d {
		v = u
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+d<<2)))
	v = a5
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ao = 0
	a8 = Fn16865(m, i, a6, a2, a7, 1, ao, ao)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 1 {
		goto f
	}
	ap = d + 1
	if q != ap {
		d = ap
		goto U
	}
	goto J
K:
	e = 0
V:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	w = 0
	if T == w {
		x = w
		goto l
	}
	if e < 0 {
		x = w
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(T)))
	if ba <= e {
		x = w
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+e<<2)))
	x = bc
l:
	bd = *(*int32)(unsafe.Add(a, uint32(x)+4))
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	y = 0
	if U == y {
		z = y
		goto m
	}
	if e < 0 {
		z = y
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(U)))
	if be <= e {
		z = y
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+e<<2)))
	z = bg
m:
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aq = 0
	bj = Fn16865(m, i, bh, bd, bi, aq, 1208, aq)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 1 {
		goto f
	}
	ar = e + 1
	if r != ar {
		e = ar
		goto V
	}
	goto L
M:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	A = 0
	if V == A {
		W = A
		goto p
	}
	bl = *(*int32)(unsafe.Add(a, uint32(V)))
	if bl <= A {
		W = A
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+0)))
	W = bn
p:
	av = W
	goto N
O:
	Y = -1
	goto P
S:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	F = 0
	if ac == F {
		ad = F
		goto q
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bC <= F {
		ad = F
		goto q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+0)))
	ad = bE
q:
	aC = ad
	goto T
}
func Fn17986(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, L, N, o, O, p, P, Q, R, i, S, T, j, U, u, V int32
	var W, v, e, X, w, Y, f, x, Z, q, r, s, h, t, aa, y int32
	var z, ab, A, B, C, D, E, F, ac, G, ad, ae, k, af, b, H int32
	var I, J, ag, ah, ai, aj, l, ak, al, am, an, n, ao, K, ap, g int32
	var c, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int64
	d = 0
	if l2 == d {
		g = d
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if L != 0 {
		g = d
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if N != 0 {
		g = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	O = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if l1 != O {
		g = d
		goto b
	}
	p = Fn15082(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if p == 0 {
		g = d
		goto b
	}
	Fn17975(m, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)+16))
	i = Fn15905(m, R, 8981648, 1895)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)+8))
	j = Fn15905(m, T, 8981648, 1896)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if j != 0 {
		goto e
	}
	u = 0
f:
	if u == 0 {
		goto g
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = l2 + 88
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = l2 + 56
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+40))
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+112)) = c
	w = X << 9
	*(*int32)(unsafe.Add(a, uint32(l2)+44)) = j + w
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = w + i
	Y = m.G0
	f = Y - 32
	m.G0 = f
	x = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if v < x {
		goto h
	}
i:
	F = 0
	ac = *(*int32)(unsafe.Add(a, uint32(e)+24))
	G = l0 + ac
	ad = Fn17984(m, G, p, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		n = F
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	aq = *(*int64)(unsafe.Add(a, uint32(k)))
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = G + af
	ar = *(*int64)(unsafe.Add(a, uint32(b)))
	H = 8
	as = *(*int64)(unsafe.Add(a, uint32(k+H)))
	at = *(*int64)(unsafe.Add(a, uint32(b+H)))
	I = 16
	au = *(*int64)(unsafe.Add(a, uint32(k+I)))
	av = *(*int64)(unsafe.Add(a, uint32(b+I)))
	J = 24
	aw = *(*int64)(unsafe.Add(a, uint32(k+J)))
	ax = *(*int64)(unsafe.Add(a, uint32(b+J)))
	if aq^ar|(as^at)|(au^av|(aw^ax)) != 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l))) = aB
	n = 1
c:
	m.G0 = f + 32
	if n != 0 {
		K = 1
		goto k
	}
l:
	Fn17975(m, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	K = 0
k:
	Fn15083(m, p)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	g = K
b:
	return g
a:
	return 0
e:
	u = i
	goto f
g:
	Fn15908(m, i, 8981648, 1587)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15908(m, j, 8981648, 1588)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto l
d:
	Fn15026(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn15027(m, 8981648, 1339, 8405351)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = am
	Fn15028(m, 57, 158, 8584811, f+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	n = 0
	goto c
h:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	q = l0
	r = x
	s = Z
m:
	h = q
	t = 0
n:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	y = t + s
	z = 2
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(h+z))))
	A = 4
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	C = ab<<(uint(A)%32) | int32(uint32(B)>>(uint(A)%32))
	*(*uint16)(unsafe.Add(a, uint32(y+z))) = uint16(C)
	D = aa | B<<8&3840
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(D)
	if 3328 < uint32(D) {
		goto d
	}
	if 3328 < uint32(C) {
		goto d
	}
	E = t + 4
	if E != 512 {
		h = h + 3
		t = E
		goto n
	}
	if 1 < r {
		q = q + 384
		r = r - 1
		s = s + 512
		goto m
	}
	goto i
j:
	Fn15026(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn15027(m, 8981648, 1352, 8405351)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	Fn15028(m, 57, 158, 8743026, f)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	n = F
	goto c
}
func Fn19296(m *base.Module, l0 int32) int32 {
	a := m.M
	var S, c, v, T, d, n, w, U, V, W, x, X, Y, y, Z, aa int32
	var ab, o, ac, ad, ae, af, z, A, B, C, g, D, ag, ah, p, E int32
	var F, ai, aj, ak, G, q, H, al, h, i, b, I, am, an, ao, ap int32
	var aq, r, ar, as, at, au, J, s, e, av, aw, f, K, ax, ay, k int32
	var l, az, L, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, j, N, aK int32
	var aL, aM, O, t, P, aN, aO, aP, Q, R, u int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	_, _, _, _ = V, ac, aF, aJ
	S = m.G0
	c = S - 288
	m.G0 = c
	v = Fn16374(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if v == 0 {
		goto d
	}
	d = v
	n = 3
k:
	if n <= 0 {
		goto d
	}
	w = Fn16377(m, l0, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn15030(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[141]))
	if x == 0 {
		goto l
	}
	aa = m.T0[x].(func(*base.Module, int32) int32)(m, 8400438)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	o = aa
m:
	ac = Fn15031(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if o != 0 {
		goto n
	}
	if 256 < uint32(d) {
		A = 29
		goto f
	}
	z = Fn27788(m, w, d)
	a = m.M
	if z != 0 {
		A = z
		goto f
	}
	B = 0
o:
	C = B
p:
	if C != 0 {
		goto q
	}
	g = d
r:
	if 0 < g {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, _consts[61]))
	if ah != 27 {
		goto d
	}
	p = d
	E = n - 1
t:
	if p != 0 {
		d = p
		n = E
		goto k
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(ai) <= uint32(F) {
		goto u
	}
	q = 0
v:
	if q != 0 {
		u = q
		goto g
	}
	H = Fn16374(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if H == 0 {
		goto h
	}
	h = H
	i = 0
w:
	b = i * 40
	I = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	if I == -1 {
		goto c
	}
	am = Fn12044(m, I, c+144)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == -1 {
		goto c
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	aR = *(*int64)(unsafe.Add(a, uint32(c)+144))
	if aQ != aR {
		goto c
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	aT = *(*int64)(unsafe.Add(a, uint32(c)+152))
	if aS != aT {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+168))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	if 512 <= uint32(ao^ap) {
		goto c
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	aV = *(*int64)(unsafe.Add(a, uint32(c)+184))
	if aU == aV {
		goto x
	}
c:
	aq = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[147])))
	r = Fn12042(m, aq, 67108864, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = r
	if r == -1 {
		j = h
		goto e
	}
	as = Fn12044(m, r, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == -1 {
		goto y
	}
	aW = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = aX
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = au
	aY = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = aY
x:
	J = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	if J == -1 {
		j = h
		goto e
	}
	s = 2
	e = h
z:
	av = Fn16377(m, l0, e)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	f = Fn12026(m, J, av, e)
	a = m.M
	if 0 < f {
		goto A
	}
	if f == 0 {
		k = s
		l = e
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, _consts[61]))
	if ay != 27 {
		goto j
	}
	k = s
	l = e
i:
	if l != 0 {
		goto B
	}
C:
	if f < 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, _consts[148]))
	if az != 0 {
		goto D
	}
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	if L == -1 {
		goto b
	}
	aA = Fn12044(m, L, c+144)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == -1 {
		goto b
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+144))
	if aZ != a0 {
		goto b
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	a2 = *(*int64)(unsafe.Add(a, uint32(c)+152))
	if a1 != a2 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+168))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	if 512 <= uint32(aC^aD) {
		goto b
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+184))
	if a3 != a4 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	aF = Fn12030(m, aE)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = -1
D:
	aG = Fn16374(m, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	j = aG
e:
	if j == 0 {
		goto h
	}
	if uint32(i) < 3 {
		h = j
		i = i + 1
		goto w
	}
h:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(aK) <= uint32(N) {
		goto E
	}
	t = 0
F:
	if t != 0 {
		u = t
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(aN) <= uint32(P) {
		goto G
	}
	R = 0
H:
	u = R
g:
	m.G0 = c + 288
	return u
a:
	return 0
l:
	Fn15026(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15027(m, 8988570, 325, 8625203)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = 0
	Fn15028(m, 37, 108, y, y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	o = 0
	goto m
n:
	ae = m.T0[o].(func(*base.Module, int32, int32) int32)(m, w, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	C = ae
	goto p
f:
	*(*int32)(unsafe.Add(a, _consts[61])) = A
	B = -1
	goto o
q:
	g = -1
	goto r
s:
	D = 3
	Fn16378(m, l0, g, g<<(uint(D)%32))
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	p = d - g
	E = D
	goto t
u:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(ak) <= uint32(aj) {
		goto I
	}
	G = 0
J:
	q = G
	goto v
I:
	G = F
	goto J
y:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	aJ = Fn12030(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = -1
	j = h
	goto e
A:
	K = 3
	Fn16378(m, l0, f, f<<(uint(K)%32))
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	k = K
	l = e - f
	goto i
B:
	if 0 < k {
		s = k - 1
		e = l
		goto z
	}
	goto C
E:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(aM) <= uint32(aL) {
		goto K
	}
	O = 0
L:
	t = O
	goto F
K:
	O = N
	goto L
G:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(aP) <= uint32(aO) {
		goto M
	}
	Q = 0
N:
	R = Q
	goto H
M:
	Q = P
	goto N
}
func Fn19870(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, W, D, I, c, d, e, f, g, h, i, q, r, s, t, u int32
	var X, Y, Z, aa, J, K, ab, F, ac, ad, C, ae, af, ag, v, w int32
	var x, y, z, j, k, l, n, o, L, N, A, B, E, G, H, O int32
	var ah, P, ai, aj, ak, al, am, Q, an, R, ao, ap, S, aq, ar, as int32
	var at, au, T, av, U, aw, ax, V, ay, az, aA, aB, p int32
	b = 0
	W = m.G0
	D = W - 16
	m.G0 = D
	if l0 == b {
		goto k
	}
	if l1 == 0 {
		A = b
		B = b
		E = b
		G = b
		H = b
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I == 0 {
		A = b
		B = b
		E = b
		G = b
		H = b
		goto h
	}
	c = l1
	d = I
	e = b
	f = b
	g = b
	h = b
	i = b
	q = b
	r = b
	s = b
	t = b
	u = b
l:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch X - 100 {
	case 0:
		goto m
	default:
		v = e
		w = f
		x = g
		y = h
		z = i
		j = q
		k = r
		l = s
		n = t
		o = u
	case 5:
		goto n
	case 12:
		goto o
	case 15:
		goto p
	}
c:
	L = c + 20
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N != 0 {
		c = L
		d = N
		e = v
		f = w
		g = x
		h = y
		i = z
		q = j
		r = k
		s = l
		t = n
		u = o
		goto l
	}
	A = j
	B = k
	E = l
	G = n
	H = o
h:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O == 0 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(O)+4))
	P = ah
r:
	ai = Fn17141(m, l0+4, G, H, P)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto s
	}
	if A == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15910(m, ak, al, 8990345, 169)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	Q = l0 + 12
	an = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if an == 0 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if ap == 0 {
		goto f
	}
	S = 0
	aq = Fn15993(m, A, Q, S, l0+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		p = S
		goto b
	}
f:
	if B == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15910(m, as, at, 8990345, 169)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	T = l0 + 20
	av = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if av == 0 {
		goto u
	}
	ax = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if ax == 0 {
		goto g
	}
	V = 0
	ay = Fn15993(m, B, T, V, l0+24)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		p = V
		goto b
	}
g:
	if E != 0 {
		goto v
	}
i:
	p = 1
b:
	m.G0 = D + 16
	return p
k:
	p = 0
	goto b
d:
	Fn15026(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn15027(m, 8968965, C, 8613221)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = d
	Fn15028(m, 57, 252, 8909657, D)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	p = 0
	goto b
w:
	if i == 0 {
		v = e
		w = f
		x = g
		y = h
		z = c
		j = q
		k = c
		l = s
		n = t
		o = u
		goto c
	}
	C = 99
	goto d
e:
	v = e
	w = f
	x = g
	y = h
	z = i
	j = q
	k = r
	l = s
	n = t
	o = u
	goto c
p:
	ad = Fn28015(m, 8473307, d+1)
	a = m.M
	if ad == 0 {
		goto w
	}
	goto e
o:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch aa - 97 {
	case 0:
		goto x
	default:
		v = e
		w = f
		x = g
		y = h
		z = i
		j = q
		k = r
		l = s
		n = t
		o = u
		goto c
	case 17:
		goto y
	}
n:
	Z = Fn28015(m, 8602518, d+1)
	a = m.M
	if Z != 0 {
		goto e
	}
	if f == 0 {
		v = e
		w = c
		x = g
		y = h
		z = i
		j = q
		k = r
		l = c
		n = t
		o = u
		goto c
	}
	C = 61
	goto d
m:
	Y = Fn28015(m, 8445725, d+1)
	a = m.M
	if Y != 0 {
		goto e
	}
	if e == 0 {
		v = c
		w = f
		x = g
		y = h
		z = i
		j = q
		k = r
		l = s
		n = c
		o = u
		goto c
	}
	C = 50
	goto d
y:
	ac = Fn28015(m, 8549722, d+2)
	a = m.M
	if ac != 0 {
		goto e
	}
	if h == 0 {
		v = e
		w = f
		x = g
		y = c
		z = i
		j = q
		k = r
		l = s
		n = t
		o = c
		goto c
	}
	C = 87
	goto d
x:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if J != 115 {
		goto z
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if K != 115 {
		goto A
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	F = ab
j:
	if F != 0 {
		goto e
	}
	if g == 0 {
		v = e
		w = f
		x = c
		y = h
		z = i
		j = c
		k = r
		l = s
		n = t
		o = u
		goto c
	}
	C = 76
	goto d
z:
	F = 115 - J
	goto j
A:
	F = 115 - K
	goto j
a:
	return 0
q:
	P = 0
	goto r
s:
	p = 0
	goto b
t:
	R = Fn15905(m, 1, 8990345, 174)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto f
	}
	p = 0
	goto b
u:
	U = Fn15905(m, 1, 8990345, 174)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto g
	}
	p = 0
	goto b
v:
	aA = Fn15985(m, E, l0+32)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		p = 0
		goto b
	}
	goto i
	goto i
}
func Fn20339(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, b, j, s, e, F, g, G, H, I, J, t, k, l, K, f int32
	var L, h, N, O, P, Q, u, n, v, o, R, w, S, p, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, x, ae, y, af, ag, z, ah int32
	var ai, aj, A, ak, i, al, am, an, B, ao, d, q, ap, aq, ar, as int32
	var at, au, C, av, aw, ax, r, ay, D, az, aA, aB, c int32
	_, _ = X, Z
	E = m.G0
	b = E - 32
	m.G0 = b
	j = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	if 0 <= j {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if o == 0 {
		goto f
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 3 <= uint32(w) {
		goto g
	}
	y = o
h:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	z = Fn20362(m, af, y, l0+116, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if z != 0 {
		goto i
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(aj)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(ak)
	i = A
j:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if al != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 78835
	*(*int32)(unsafe.Add(a, uint32(b))) = 8646157
	B = 11
	Fn19918(m, B, 9006668, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	c = B
b:
	m.G0 = b + 32
	return c
c:
	c = 16
	goto b
d:
	q = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(q)
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(q)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	aq = ap & 241
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aq)
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	if ar != 0 {
		goto m
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if at == 0 {
		goto n
	}
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aB)
	goto c
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if j == 0 {
		i = s
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(s)+72))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if F&32 != 0 {
		goto o
	}
	Fn19977(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	t = J
p:
	k = t - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(k)
	if k&255 != 0 {
		goto q
	}
r:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = v
	d = v
	goto d
o:
	g = *(*int32)(unsafe.Add(a, uint32(e)+20))
	G = *(*int32)(unsafe.Add(a, uint32(g)+144))
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = G
	H = *(*int32)(unsafe.Add(a, uint32(g)+128))
	*(*int32)(unsafe.Add(a, uint32(g)+128)) = H - 1
	t = j
	goto p
a:
	return 0
q:
	l = k
s:
	K = *(*int32)(unsafe.Add(a, uint32(l0+120+base.I32_extend8_s(l)<<2)))
	f = *(*int32)(unsafe.Add(a, uint32(K)+72))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if L&32 != 0 {
		goto t
	}
	Fn19977(m, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	u = Q
u:
	n = u - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(n)
	if n&255 != 0 {
		l = n
		goto s
	}
	goto r
t:
	h = *(*int32)(unsafe.Add(a, uint32(f)+20))
	N = *(*int32)(unsafe.Add(a, uint32(h)+144))
	*(*int32)(unsafe.Add(a, uint32(h)+144)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = N
	O = *(*int32)(unsafe.Add(a, uint32(h)+128))
	*(*int32)(unsafe.Add(a, uint32(h)+128)) = O - 1
	u = l
	goto u
f:
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(R)
	goto c
g:
	if w == 4 {
		goto v
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p != 0 {
		goto w
	}
	x = o
x:
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	y = x
	goto h
v:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = S
	goto b
w:
	T = *(*int32)(unsafe.Add(a, _consts[149]))
	if T != 0 {
		goto y
	}
z:
	ab = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[ab].(func(*base.Module, int32))(m, p)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	x = ad
	goto x
y:
	U = *(*int32)(unsafe.Add(a, _consts[151]))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 25704416
	Y = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[152])) = Y - V
	Z = 25704452
	aa = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = aa - 1
	goto z
i:
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ai)
	c = z
	goto b
k:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if am == base.B2i32(an == 0) {
		d = i
		goto d
	}
	goto l
m:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(as)
	c = q
	goto b
n:
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if au != 1 {
		goto A
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	r = *(*int32)(unsafe.Add(a, uint32(aw+ax)+8))
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ay)
	D = 8
	az = Fn20355(m, l0, int32(uint32((r^base.I32_rotr(r, int32(16)))&-16711936)>>(uint(D)%32))^base.I32_rotr(r, D))
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	c = az
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78847
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8646157
	C = 11
	Fn19918(m, C, 9006668, b+16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	c = C
	goto b
}
func Fn20548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, R, j, d, S, T, U, k, l, n, o, p, F, V, W, G int32
	var X, e, q, r, s, t, u, v, w, h, i, Y, f, g, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, H, x, y, z, I, A, J, B, C int32
	var D, K, ai, aj, L, N, O, E, ak, al, P, am, b int32
	var Q int64
	c = 0
	R = m.G0
	j = R - 16
	m.G0 = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int64)(unsafe.Add(a, uint32(d)+32))
	if Q&268435457 == 1 {
		b = c
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+182)))
	if S&6 != 0 {
		b = c
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, _consts[154])))
	if T == 0 {
		b = c
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+181)))
	if U != 0 {
		goto j
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if X == 0 {
		goto k
	}
l:
	if Q&268435456 == 0 {
		b = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+404))
	if ab != 0 {
		b = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+200))
	if ac != 0 {
		b = c
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+384))
	if 0 < ad {
		goto m
	}
n:
	af = Fn20554(m, d, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto e
	}
	if af == 0 {
		b = c
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(j))) = l1
	Fn19984(m, l0, 8573971, j)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto e
	}
o:
	b = 1
a:
	m.G0 = j + 16
	return b
c:
	Fn19984(m, l0, 9357320, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto e
	}
	goto o
h:
	H = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if H == 0 {
		goto c
	}
	x = l1
	y = H
p:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if z == I {
		goto q
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[155]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[155]))))
	if ak != al {
		goto c
	}
r:
	P = 1
	x = x + P
	y = y + P
	goto p
j:
	k = *(*int32)(unsafe.Add(a, uint32(d)+184))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l2 == 0 {
		goto s
	}
	if l == 0 {
		goto c
	}
	n = l2
	o = l
t:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if p == F {
		goto u
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[155]))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[155]))))
	if V != W {
		goto c
	}
v:
	G = 1
	n = n + G
	o = o + G
	goto t
s:
	if l == 0 {
		goto h
	}
	goto c
u:
	if p != 0 {
		goto v
	}
	goto h
k:
	e = 0
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if q == e {
		goto w
	}
	if q&223 != 83 {
		goto x
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if r == 0 {
		goto y
	}
	if r&223 != 81 {
		goto z
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if s == 0 {
		goto A
	}
	if s&223 != 76 {
		goto B
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if t == 0 {
		goto C
	}
	if t&223 != 73 {
		goto D
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if u == 0 {
		goto E
	}
	if u&223 != 84 {
		goto F
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if v == 0 {
		goto G
	}
	if v&223 != 69 {
		goto H
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if w == 0 {
		goto I
	}
	if w == 95 {
		goto g
	}
	h = w + 23764176
	i = 9006373
d:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = Y
	g = i
b:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[155]))))
	if f == aa {
		goto g
	}
	goto l
w:
	f = e
	g = 9006367
	goto b
x:
	h = q + 23764176
	i = 9006367
	goto d
y:
	f = e
	g = 9006368
	goto b
z:
	h = r + 23764176
	i = 9006368
	goto d
A:
	f = e
	g = 9006369
	goto b
B:
	h = s + 23764176
	i = 9006369
	goto d
C:
	f = e
	g = 9006370
	goto b
D:
	h = t + 23764176
	i = 9006370
	goto d
E:
	f = e
	g = 9006371
	goto b
F:
	h = u + 23764176
	i = 9006371
	goto d
G:
	f = e
	g = 9006372
	goto b
H:
	h = v + 23764176
	i = 9006372
	goto d
I:
	f = e
	g = 9006373
	goto b
m:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+408))
	if ae == 0 {
		b = c
		goto a
	}
	goto n
e:
	return 0
q:
	if z != 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l3 == 0 {
		goto J
	}
	if A == 0 {
		goto K
	}
	B = l3
	C = A
L:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if D == K {
		goto M
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[155]))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[155]))))
	L = ai - aj
	if L != 0 {
		O = L
		goto i
	}
N:
	N = 1
	B = B + N
	C = C + N
	goto L
f:
	if E != 0 {
		goto c
	}
	b = c
	goto a
i:
	E = O
	goto f
J:
	if A != 0 {
		goto O
	}
	J = 0
P:
	O = J
	goto i
O:
	J = -1
	goto P
K:
	E = 1
	goto f
M:
	if D != 0 {
		goto N
	}
	E = 0
	goto f
}
func Fn20625(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, e, u, U, v, V, W, X, Y, b, w, f, g, Z, k, l int32
	var x, y, d, aa, ab, ac, ad, h, ae, af, ag, z, ah, A, i, n int32
	var B, C, o, D, E, F, p, G, ai, aj, H, I, J, K, L, N int32
	var O, j, ak, al, q, r, s, P, am, an, Q, R, t, ao, ap, aq int32
	var S, c, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH int32
	_, _ = aC, aE
	T = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if T != 0 {
		goto b
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+55)))
	if U&8 != 0 {
		goto h
	}
	X = Fn20634(m, u, e, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	b = X
i:
	if b == 0 {
		goto b
	}
	if e != 0 {
		goto j
	}
k:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if ah == 0 {
		goto l
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+55)))
	if A&256 != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if B == 0 {
		goto m
	}
	C = B
	o = n + 1
	D = 0
n:
	E = (D + C&223) * -1640531535
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if F != 0 {
		C = F
		o = o + 1
		D = E
		goto n
	}
	p = E
o:
	G = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if G != 0 {
		goto p
	}
	I = i + 28
	J = i + 32
q:
	K = 25704900
	L = *(*int32)(unsafe.Add(a, uint32(I)))
	if L == 0 {
		t = K
		goto d
	}
	N = J
	O = L
r:
	j = *(*int32)(unsafe.Add(a, uint32(N)))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if p != ak {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	q = al
	r = n
s:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if s == P {
		goto t
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[155]))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[155]))))
	if am != an {
		goto f
	}
u:
	Q = 1
	q = q + Q
	r = r + Q
	goto s
b:
	return 0
h:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+50)))
	V = Fn20634(m, u, v, e-v)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		b = V
		goto i
	}
a:
	return 0
j:
	w = 0
	f = w
	g = w
v:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = *(*int32)(unsafe.Add(a, uint32(Z+f)))
	if k == 23767616 {
		h = 0
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+84)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+181)))
	d = Fn20180(m, l, x, k, y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if y != 0 {
		h = d
		goto e
	}
	if d != 0 {
		goto w
	}
x:
	ac = Fn20480(m, l0, x, d, k)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	h = ac
e:
	*(*int32)(unsafe.Add(a, uint32(f+(b+20)))) = h
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+g))))
	*(*uint8)(unsafe.Add(a, uint32(ae+g))) = uint8(ag)
	z = g + 1
	if e != z {
		f = f + 4
		g = z
		goto v
	}
	goto k
w:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ab != 0 {
		h = d
		goto e
	}
	goto x
l:
	return b
c:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	S = aq - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(ar) <= uint32(b) {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(as) <= uint32(b) {
		goto y
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(b) < uint32(au) {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = b
	return 0
m:
	p = 0
	goto o
p:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aj = base.I32_rem_u_s(p, ai)
	H = G + aj<<3
	I = H
	J = H + 4
	goto q
d:
	ao = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ao == 0 {
		goto c
	}
	ap = A | 256
	*(*uint16)(unsafe.Add(a, uint32(l1)+55)) = uint16(ap)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 513
	goto c
z:
	t = K
	goto d
f:
	R = O - 1
	if R != 0 {
		N = j
		O = R
		goto r
	}
	goto z
t:
	if s != 0 {
		goto u
	}
	t = j
	goto d
g:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if aw != 0 {
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, _consts[149]))
	if ay != 0 {
		goto B
	}
C:
	aG = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[aG].(func(*base.Module, int32))(m, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
y:
	at = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = b
	return 0
A:
	Fn19923(m, c, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	return 0
B:
	az = *(*int32)(unsafe.Add(a, _consts[151]))
	aA = m.T0[az].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = 25704416
	aD = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[152])) = aD - aA
	aE = 25704452
	aF = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = aF - 1
	goto C
}
func Fn20688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, g, c, R, u, S, T, U, V, W, X, Y, Z, aa, ab, v int32
	var ac, ad, ae, h, af, ag, ah, ai, aj, k, ak, al, am, l, an, ao int32
	var ap, aq, n, b, ar, as, w, x, y, o, p, q, at, au, z, A int32
	var r, s, i, av, aw, d, ax, B, C, D, t, ay, az, E, F, G int32
	var aA, H, aB, aC, j, aD, I, e, aE int32
	var J, K, L, N, f, O, P int64
	_ = al
	Q = l1
	g = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if R != 0 {
		e = g
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if u != 0 {
		goto h
	}
	if c == 0 {
		goto i
	}
e:
	Y = Fn19943(m, c, 44)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	n = Y
j:
	if n == 0 {
		e = g
		goto b
	}
	b = n
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	ar = Fn20689(m, c, l2, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	w = 1
	x = l4 - l3 + w
	y = l3 - w
k:
	o = 1
	p = x - o
	q = y + o
	at = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[156]))))
	if au&o != 0 {
		x = p
		y = q
		goto k
	}
	z = 1
	A = p + z
	r = l4 - z
	O = base.I64_extend_i32_s(p) + 2
l:
	P = O - 1
	s = 1
	i = A - s
	av = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[156]))))
	if aw&s != 0 {
		A = i
		r = r - s
		O = P
		goto l
	}
	d = Fn19943(m, c, P)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	if i != 0 {
		goto m
	}
n:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(i+d))) = uint8(B)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if C == B {
		goto g
	}
	D = C
	t = d
o:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(D&255)+uint32(_consts[156]))))
	if ay&1 != 0 {
		goto p
	}
q:
	E = t + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if F != 0 {
		D = F
		t = E
		goto o
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if G == 0 {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if uint32(aA) < 2 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if H == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(G)+8))
	j = H
r:
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if aB == aD {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if I != 0 {
		j = I
		goto r
	}
c:
	e = b
b:
	Fn20386(m, c, l2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	return e
i:
	aa = *(*int32)(unsafe.Add(a, _consts[149]))
	if aa != 0 {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, _consts[157]))
	ap = m.T0[ao].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	n = ap
	goto j
h:
	S = *(*int32)(unsafe.Add(a, uint32(u)+20))
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+28))
	if S == U {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	if V == 0 {
		goto e
	}
	Fn19984(m, l0, 8520240, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn20386(m, c, l2)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		return 0
	}
a:
	return 0
t:
	ab = *(*int32)(unsafe.Add(a, _consts[158]))
	v = m.T0[ab].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[159]))
	if uint32(ad) <= 43 {
		goto u
	}
v:
	J = *(*int64)(unsafe.Add(a, _consts[160]))
	if J <= 0 {
		goto d
	}
	K = base.I64_extend_i32_s(v)
	L = int64(*(*uint32)(unsafe.Add(a, _consts[152])))
	if J-K <= L {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[161])) = 0
d:
	ae = *(*int32)(unsafe.Add(a, _consts[157]))
	h = m.T0[ae].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if h == 0 {
		e = g
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[151]))
	ah = m.T0[ag].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[152]))
	k = ah + aj
	*(*int32)(unsafe.Add(a, _consts[152])) = k
	ak = *(*int32)(unsafe.Add(a, _consts[162]))
	if uint32(ak) < uint32(k) {
		goto x
	}
y:
	al = 25704452
	am = *(*int32)(unsafe.Add(a, _consts[153]))
	l = am + 1
	*(*int32)(unsafe.Add(a, _consts[153])) = l
	an = *(*int32)(unsafe.Add(a, _consts[163]))
	if uint32(l) <= uint32(an) {
		b = h
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[163])) = l
	b = h
	goto f
u:
	*(*int32)(unsafe.Add(a, _consts[159])) = 44
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[161])) = 1
	N = *(*int64)(unsafe.Add(a, _consts[164]))
	if N == 0 {
		goto d
	}
	if L < N-K {
		goto d
	}
	e = g
	goto b
x:
	*(*int32)(unsafe.Add(a, _consts[162])) = k
	goto y
m:
	base.MemoryCopy(m, d, q, i)
	goto n
p:
	az = 32
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(az)
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	goto c
}
func Fn21567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, T, e, y, z, h, U, l, r, A, s, V, B, C, f, t int32
	var n, u, D, E, F, G, i, c, W, X, Y, b, Z, j, H, aa int32
	var ab, I, k, J, ac, g, K, L, o, N, ad, O, ae, P, p, v int32
	var Q, af, R, ag, ah, ai, aj, d, ak, S, al, am, an, ao, w, ap int32
	var aq, ar, as, x int32
	q = 0
	T = m.G0
	e = T - 16
	m.G0 = e
	y = 4
	if l2&12 == y {
		goto l
	}
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w == 0 {
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, w, l2, l3, l4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	x = ar
d:
	m.G0 = e + 16
	return x
l:
	if l2&16 != 0 {
		h = y
		goto e
	}
	if l2&32 != 0 {
		h = 8
		goto e
	}
	if l2&64 != 0 {
		goto o
	}
	z = 1
p:
	h = z
e:
	U = m.G0
	l = U - 16
	m.G0 = l
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	switch r - 10 {
	case 0, 3:
		d = q
		goto a
	default:
	}
	if l4 == 0 {
		f = q
		goto f
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l3+l4-1))))
	if A == 10 {
		goto q
	}
	B = l4
	C = A
r:
	f = B - base.B2i32(C&255 == 13)
f:
	t = 8
	if l4 == f {
		d = t
		goto a
	}
	if base.B2i32(r != 32)&base.B2i32(r != 9) != 0 {
		G = l3
		i = f
		goto g
	}
	if f == 0 {
		d = t
		goto a
	}
	n = l3
	u = f
s:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(D != 32)&base.B2i32(D != 9) != 0 {
		G = n
		i = u
		goto g
	}
	E = 1
	F = u - E
	if F != 0 {
		n = n + E
		u = F
		goto s
	}
	d = t
a:
	m.G0 = l + 16
	if l0 == 0 {
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ak&8 == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if S != 0 {
		goto t
	}
	an = *(*int32)(unsafe.Add(a, _consts[165]))
	if an <= 0 {
		goto c
	}
u:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	Fn21524(m, l0, 8961452, e)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
c:
	if d != 0 {
		x = d
		goto d
	}
	goto m
o:
	z = 2
	goto p
q:
	s = l4 - 1
	if s == 0 {
		f = q
		goto f
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l3+s-1))))
	B = s
	C = V
	goto r
g:
	c = l0 + 1956
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 5000 <= uint32(W) {
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, _consts[166]))
	b = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, 1, i+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if b == 0 {
		goto w
	}
	j = b + 29
	if i != 0 {
		goto x
	}
y:
	H = i + j
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(aa)
	if h == 16 {
		goto z
	}
	I = j
A:
	k = I
B:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if J == 0 {
		goto h
	}
	if J != 58 {
		goto C
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ac)
	g = k + 1
D:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(K != 32)&base.B2i32(K != 9) == 0 {
		goto E
	}
	L = H - 1
	if uint32(L) <= uint32(g) {
		goto i
	}
	o = L
F:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(N != 32)&base.B2i32(N != 9) != 0 {
		goto i
	}
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ad)
	O = o - 1
	if uint32(g) < uint32(O) {
		o = O
		goto F
	}
i:
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+1584))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if P == 0 {
		goto G
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = p + 12
	if p != 0 {
		goto H
	}
	Q = c
I:
	af = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	if p != 0 {
		goto J
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c))) = b
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P + 1
	d = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l))) = 5000
	Fn21514(m, l0, 8421313, l)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		d = 100
		goto a
	}
b:
	return 0
w:
	d = 27
	goto a
x:
	base.MemoryCopy(m, j, G, i)
	goto y
h:
	Fn21514(m, l0, 8616970, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, _consts[167]))
	m.T0[ai].(func(*base.Module, int32))(m, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	d = 43
	goto a
z:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ab != 58 {
		goto h
	}
	I = b + 30
	goto A
C:
	k = k + 1
	goto B
E:
	g = g + 1
	goto D
G:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	goto j
H:
	Q = v
	goto I
k:
	*(*int32)(unsafe.Add(a, uint32(v))) = b
	goto j
K:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	goto k
J:
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	if R == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = b
	goto k
t:
	al = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if al <= 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, _consts[165]))
	if 0 < am {
		goto u
	}
	goto c
n:
	x = 23
	goto d
}
func Fn22294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, d, s, ak, D, al, am, z, an, e, ao, N, O, ap, P, aq int32
	var ar, o, as, at, au, av, Q, R, S, E, b, f, aw, T, U, t int32
	var V, j, W, g, k, F, X, ax, ay, az, aA, Y, Z, aa, G, c int32
	var h, aB, ab, ac, u, ad, l, ae, i, n, aC, aD, aE, aF, af, v int32
	var w, A, aG, x, aH, p, aI, ag, aJ, aK, H, B, aL, y, aM, q int32
	var aN, ah, aO, aP, I, J, C, aQ, aR, K, L, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, ai, a0, a1, a2, r int32
	_ = a0
	aj = m.G0
	d = aj - 16
	m.G0 = d
	s = l2 + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+792))
	if uint32(ak) < uint32(s) {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	if D != 0 {
		goto o
	}
p:
	z = Fn22250(m, l0, s)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if z == 0 {
		goto j
	}
	if s != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+824)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+820)) = z
	e = z
s:
	Fn22254(m, l0, e, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if l2 == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	O = 768
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if ap&32 != 0 {
		goto t
	}
	P = base.B2i32(N&2048 == 0)
u:
	if P == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	ar = Fn13342(m, aq, e, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = ar
k:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+e))) = uint8(o)
	as = Fn22261(m, l0, o, o)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		r = o
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if 2 <= uint32((au-1)&255) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	Q = d + 8
	R = d + 12
	S = *(*int32)(unsafe.Add(a, uint32(Q)))
	E = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(l2) <= uint32(E) {
		g = S
		k = E
		goto b
	}
	b = S
	f = E
w:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e+f))))
	T = aw - 43
	U = T & 255
	if 58 < uint32(U) {
		g = b
		k = f
		goto b
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(288230376218853357))>>(uint(base.I64_extend_i32_u(T))%64)))&1 == 0 {
		g = b
		k = f
		goto b
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[168]))))
	switch t&60 | b&3 - 4 {
	case 0:
		goto x
	default:
		g = b
		k = f
	case 2:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto B
	case 12:
		goto C
	case 28:
		goto D
	case 29:
		goto E
	}
b:
	*(*int32)(unsafe.Add(a, uint32(R))) = k
	*(*int32)(unsafe.Add(a, uint32(Q))) = g
	if int32(uint32(g)>>3)&1 == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(l2) <= uint32(F) {
		goto l
	}
	X = F + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = X
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e+F))))
	if ax == 0 {
		goto F
	}
l:
	Fn22242(m, l0, 8494805)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	r = o
f:
	m.G0 = d + 16
	return r
j:
	ai = 0
	a0 = Fn22261(m, l0, l2, ai)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn22242(m, l0, 8397351)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	r = ai
	goto f
o:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+824))
	if uint32(s) <= uint32(al) {
		e = D
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+820)) = 0
	Fn22247(m, l0, D)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		goto p
	}
a:
	return 0
q:
	base.MemoryFill(m, z, int32(0), s)
	goto r
t:
	P = base.B2i32(N&O != O)
	goto u
v:
	Fn22242(m, l0, 8473638)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	r = o
	goto f
F:
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if az&392 != 264 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	Y = d + 8
	Z = d + 12
	aa = *(*int32)(unsafe.Add(a, uint32(Y)))
	G = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(l2) <= uint32(G) {
		i = aa
		n = G
		goto c
	}
	c = aa
	h = G
H:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e+h))))
	ab = aB - 43
	ac = ab & 255
	if 58 < uint32(ac) {
		i = c
		n = h
		goto c
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(288230376218853357))>>(uint(base.I64_extend_i32_u(ab))%64)))&1 == 0 {
		i = c
		n = h
		goto c
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1)+uint32(_consts[168]))))
	switch u&60 | c&3 - 4 {
	case 0:
		goto I
	default:
		i = c
		n = h
	case 2:
		goto J
	case 4:
		goto K
	case 5:
		goto L
	case 6:
		goto M
	case 12:
		goto N
	case 28:
		goto O
	case 29:
		goto P
	}
c:
	*(*int32)(unsafe.Add(a, uint32(Z))) = n
	*(*int32)(unsafe.Add(a, uint32(Y))) = i
	if int32(uint32(i)>>3)&1 != 0 {
		goto Q
	}
R:
	Fn22242(m, l0, 8494556)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	r = o
	goto f
S:
	g = j
	k = l2
	goto b
d:
	W = f + 1
	if l2 != W {
		b = j
		f = W
		goto w
	}
	goto S
B:
	j = b | 72
	goto d
y:
	if b&60 != 0 {
		g = b
		k = f
		goto b
	}
	j = b | 4
	goto d
E:
	if b&8 == 0 {
		g = b
		k = f
		goto b
	}
	j = b&448 | 2
	goto d
A:
	j = b | t | 64
	goto d
D:
	if b&8 == 0 {
		g = b
		k = f
		goto b
	}
	j = b&448 | 2
	goto d
z:
	if b&16 != 0 {
		goto T
	}
	V = b
U:
	j = V | t | 64
	goto d
C:
	if b&16 != 0 {
		g = b
		k = f
		goto b
	}
	if b&8 != 0 {
		j = b | t
		goto d
	}
	j = b&448 | t | 1
	goto d
x:
	if b&60 != 0 {
		g = b
		k = f
		goto b
	}
	j = b | t
	goto d
T:
	V = b&384 | 17
	goto U
G:
	Fn22242(m, l0, 8738354)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	r = o
	goto f
V:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aE&392 != 264 {
		goto W
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	v = e + 1
	w = e + X
	if l0 == 0 {
		goto g
	}
	if l1 == 0 {
		goto g
	}
	if 4294967293 < uint32(af-3) {
		goto X
	}
	Fn22232(m, l0, 8473651)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	i = l
	n = l2
	goto c
e:
	ae = h + 1
	if l2 != ae {
		c = l
		h = ae
		goto H
	}
	goto Y
M:
	l = c | 72
	goto e
J:
	if c&60 != 0 {
		i = c
		n = h
		goto c
	}
	l = c | 4
	goto e
P:
	if c&8 == 0 {
		i = c
		n = h
		goto c
	}
	l = c&448 | 2
	goto e
L:
	l = c | u | 64
	goto e
O:
	if c&8 == 0 {
		i = c
		n = h
		goto c
	}
	l = c&448 | 2
	goto e
K:
	if c&16 != 0 {
		goto Z
	}
	ad = c
aa:
	l = ad | u | 64
	goto e
N:
	if c&16 != 0 {
		i = c
		n = h
		goto c
	}
	if c&8 != 0 {
		l = c | u
		goto e
	}
	l = c&448 | u | 1
	goto e
I:
	if c&60 != 0 {
		i = c
		n = h
		goto c
	}
	l = c | u
	goto e
Z:
	ad = c&384 | 17
	goto aa
Q:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aC == l2 {
		goto V
	}
	goto R
W:
	Fn22242(m, l0, 8478803)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	r = o
	goto f
g:
	r = 3
	goto f
h:
	Fn22232(m, l0, 8478823)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn22232(m, l0, 8738373)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	if v == 0 {
		goto i
	}
	A = Fn28022(m, v)
	a = m.M
	if A == 0 {
		goto i
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aG == 45 {
		goto i
	}
	x = 0
	aH = m.G0
	p = aH - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = x
	aI = Fn22224(m, v, A, p+12, p+8)
	a = m.M
	if aI == x {
		H = x
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if A != ag {
		goto ab
	}
ac:
	aK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	H = aK
m:
	m.G0 = p + 16
	if H == 0 {
		goto i
	}
	if w == 0 {
		goto h
	}
	B = Fn28022(m, w)
	a = m.M
	if B == 0 {
		goto h
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aL == 45 {
		goto h
	}
	y = 0
	aM = m.G0
	q = aM - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = y
	aN = Fn22224(m, w, B, q+12, q+8)
	a = m.M
	if aN == y {
		I = y
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if B != ah {
		goto ad
	}
ae:
	aP = *(*int32)(unsafe.Add(a, uint32(q)+12))
	I = aP
n:
	m.G0 = q + 16
	if I == 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(l1)+220)) = uint8(af)
	J = A + 1
	C = Fn22252(m, l0, J)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+224)) = C
	if C == 0 {
		goto af
	}
	if J != 0 {
		goto ag
	}
ah:
	K = B + 1
	L = Fn22252(m, l0, K)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+228)) = L
	if L == 0 {
		goto ai
	}
	if K != 0 {
		goto aj
	}
ak:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = aV | 256
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aW | 16384
	goto g
ab:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(v+ag))))
	if aJ != 0 {
		H = x
		goto m
	}
	goto ac
ad:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(w+ah))))
	if aO != 0 {
		I = y
		goto n
	}
	goto ae
af:
	Fn22234(m, l0, 9085828)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto g
ag:
	base.MemoryCopy(m, C, v, J)
	goto ah
ai:
	Fn22247(m, l0, C)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+224)) = 0
	Fn22234(m, l0, 9085828)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto g
aj:
	base.MemoryCopy(m, L, w, K)
	goto ak
}
func Fn22480(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, N, O, b, c, P, l, Q, R, S, T, U, V, n, o, d int32
	var p, W, j, X, q, Y, e, r, s, Z, aa, t, ab, u, ac, ad int32
	var v, f, w, ae, g, x, af, ag, ah, y, z, ai, aj, A, ak, B int32
	var C, al, h, D, E, am, an, k, F, ao, ap, aq, G, H, ar, as int32
	var I, at, J, K, au, av, aw int32
	var L int64
	i = 0
	N = m.G0
	m.G0 = N - 32
	O = m.G0
	if O < i {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if P == 0 {
		goto e
	}
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15084
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15085
	Q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Q != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 1000)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
c:
	if l1 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15087
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if ad <= 0 {
		goto b
	}
	v = b + 108
	if c != 0 {
		goto h
	}
	h = 248
	D = 0
i:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(h+b-196))) = E
	am = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if am == E {
		goto j
	}
k:
	K = D + 1
	au = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if K < au {
		h = h + 4
		D = K
		goto i
	}
b:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	aw = m.G0
	m.G0 = aw + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15080
	if c != 0 {
		goto l
	}
	l = 15082
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	goto c
l:
	l = 15081
	goto m
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15083
	goto c
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15086
	V = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if V <= 0 {
		goto b
	}
	n = base.B2i32(c == 0)
	o = b + 92
	if c != 0 {
		goto n
	}
	e = 248
	r = 0
o:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(e+b-196))) = s
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if Z == s {
		goto p
	}
q:
	u = r + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if u < ac {
		e = e + 4
		r = u
		goto o
	}
	goto b
n:
	d = 248
	p = i
r:
	*(*int32)(unsafe.Add(a, uint32(d+b-196))) = 0
	W = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	j = *(*int32)(unsafe.Add(a, uint32(W)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	Fn22401(m, l0, n, j, o+j<<2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	q = p + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if q < Y {
		d = d + 4
		p = q
		goto r
	}
	goto b
p:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	t = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	Fn22401(m, l0, n, t, o+t<<2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto q
h:
	f = 248
	w = i
s:
	*(*int32)(unsafe.Add(a, uint32(f+b-196))) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	g = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	if 4 <= uint32(g) {
		goto t
	}
u:
	y = v + g<<2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto v
	}
	B = z
w:
	base.MemoryFill(m, B, int32(0), int32(1028))
	C = w + 1
	al = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if C < al {
		f = f + 4
		w = C
		goto s
	}
	goto b
t:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = 50
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	m.T0[ag].(func(*base.Module, int32))(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto u
v:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	A = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 1028)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = A
	B = A
	goto w
j:
	an = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	k = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if 4 <= uint32(k) {
		goto x
	}
y:
	G = v + k<<2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == 0 {
		goto z
	}
	J = H
A:
	base.MemoryFill(m, J, int32(0), int32(1028))
	goto k
x:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = 50
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.T0[ap].(func(*base.Module, int32))(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto y
z:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	I = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 1028)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = I
	J = I
	goto A
}
func Fn22569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, g, h, i, j, k, an, ao, ap, aq, t, u, v, w, x, y int32
	var z, A, l, ar, e, B, as, f, P, at, au, Q, av, aw, R, ax int32
	var ay, az, aA, aB, C, D, E, F, n, S, o, p, q, G, T, aC int32
	var c, H, aD, d, U, aE, aF, V, aG, I, aH, r, W, aI, aJ, J int32
	var X, aK, aL, aM, K, aN, Y, aO, aP, Z, aQ, aR, aS, aT, aU, aV int32
	var L, aa, ab, ac, ad, ae, af, ag, ah, ai, aW, aj, ak, aX, aY, al int32
	var aZ, s, a0, N, a1, am, a2, a3, a4, a5, a6, O int32
	if 0 < l4 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+324))
		g = *(*int32)(unsafe.Add(a, uint32(l0)+456))
		h = *(*int32)(unsafe.Add(a, uint32(g)+32))
		i = *(*int32)(unsafe.Add(a, uint32(g)+28))
		j = *(*int32)(unsafe.Add(a, uint32(g)+24))
		k = *(*int32)(unsafe.Add(a, uint32(g)+20))
		an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ap = *(*int32)(unsafe.Add(a, uint32(l1)))
		aq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		t = l2
		u = l3
		v = l4
		w = aq
		for {
			x = t << 2
			y = *(*int32)(unsafe.Add(a, uint32(an+x)))
			z = *(*int32)(unsafe.Add(a, uint32(x+ao)))
			A = *(*int32)(unsafe.Add(a, uint32(x+ap)))
			l = *(*int32)(unsafe.Add(a, uint32(u)))
			if l&3 != 0 {
				ar = int32(*(*int16)(unsafe.Add(a, uint32(A))))
				e = 1
				B = ar << (uint(e) % 32)
				as = int32(*(*int16)(unsafe.Add(a, uint32(y))))
				f = 2
				P = as << (uint(f) % 32)
				at = *(*int32)(unsafe.Add(a, uint32(i+P)))
				au = int32(*(*int16)(unsafe.Add(a, uint32(z))))
				Q = au << (uint(f) % 32)
				av = *(*int32)(unsafe.Add(a, uint32(h+Q)))
				aw = int32(*(*uint16)(unsafe.Add(a, uint32(B+(b+(at+av)>>16<<(uint(e)%32))))))
				R = 3
				ax = *(*int32)(unsafe.Add(a, uint32(k+P)))
				ay = int32(*(*uint16)(unsafe.Add(a, uint32(b+ax<<(uint(e)%32)+B))))
				az = *(*int32)(unsafe.Add(a, uint32(Q+j)))
				aA = int32(*(*int16)(unsafe.Add(a, uint32(b+az<<(uint(e)%32)+B))))
				aB = aw<<(uint(R)%32)&2016 | ay<<8&63488 | int32(uint32(aA)>>(uint(R)%32))
				*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aB)
				C = y + f
				D = z + f
				E = A + f
				F = l + 4
				n = w - e
			} else {
				C = y
				D = z
				E = A
				F = l
				n = w
			}
			S = int32(uint32(n) >> 1)
			if S != 0 {
				o = C
				p = D
				q = E
				G = F
				T = S
				for {
					aC = int32(*(*int16)(unsafe.Add(a, uint32(q))))
					c = 1
					H = aC << (uint(c) % 32)
					aD = int32(*(*int16)(unsafe.Add(a, uint32(o))))
					d = 2
					U = aD << (uint(d) % 32)
					aE = *(*int32)(unsafe.Add(a, uint32(i+U)))
					aF = int32(*(*int16)(unsafe.Add(a, uint32(p))))
					V = aF << (uint(d) % 32)
					aG = *(*int32)(unsafe.Add(a, uint32(h+V)))
					I = 16
					aH = int32(*(*uint16)(unsafe.Add(a, uint32(H+(b+(aE+aG)>>(uint(I)%32)<<(uint(c)%32))))))
					r = 3
					W = 2016
					aI = *(*int32)(unsafe.Add(a, uint32(U+k)))
					aJ = int32(*(*uint16)(unsafe.Add(a, uint32(b+aI<<(uint(c)%32)+H))))
					J = 8
					X = 63488
					aK = *(*int32)(unsafe.Add(a, uint32(j+V)))
					aL = int32(*(*int16)(unsafe.Add(a, uint32(b+aK<<(uint(c)%32)+H))))
					aM = int32(*(*int16)(unsafe.Add(a, uint32(q+d))))
					K = aM << (uint(c) % 32)
					aN = int32(*(*int16)(unsafe.Add(a, uint32(o+d))))
					Y = aN << (uint(d) % 32)
					aO = *(*int32)(unsafe.Add(a, uint32(i+Y)))
					aP = int32(*(*int16)(unsafe.Add(a, uint32(p+d))))
					Z = aP << (uint(d) % 32)
					aQ = *(*int32)(unsafe.Add(a, uint32(h+Z)))
					aR = int32(*(*uint16)(unsafe.Add(a, uint32(K+(b+(aO+aQ)>>(uint(I)%32)<<(uint(c)%32))))))
					aS = *(*int32)(unsafe.Add(a, uint32(Y+k)))
					aT = int32(*(*uint16)(unsafe.Add(a, uint32(b+aS<<(uint(c)%32)+K))))
					aU = *(*int32)(unsafe.Add(a, uint32(j+Z)))
					aV = int32(*(*int16)(unsafe.Add(a, uint32(b+aU<<(uint(c)%32)+K))))
					*(*int32)(unsafe.Add(a, uint32(G))) = aH<<(uint(r)%32)&W | aJ<<(uint(J)%32)&X | int32(uint32(aL)>>(uint(r)%32)) | (aR<<(uint(r)%32)&W|aT<<(uint(J)%32)&X|int32(uint32(aV)>>(uint(r)%32)))<<(uint(I)%32)
					L = 4
					aa = o + L
					ab = p + L
					ac = q + L
					ad = G + J
					ae = T - c
					if ae != 0 {
						o = aa
						p = ab
						q = ac
						G = ad
						T = ae
						continue
					}
					break
					break
				}
				af = aa
				ag = ab
				ah = ac
				ai = ad
			} else {
				af = C
				ag = D
				ah = E
				ai = F
			}
			if n&1 != 0 {
				aW = int32(*(*int16)(unsafe.Add(a, uint32(af))))
				aj = 2
				ak = aW << (uint(aj) % 32)
				aX = *(*int32)(unsafe.Add(a, uint32(i+ak)))
				aY = int32(*(*int16)(unsafe.Add(a, uint32(ag))))
				al = aY << (uint(aj) % 32)
				aZ = *(*int32)(unsafe.Add(a, uint32(h+al)))
				s = 1
				a0 = int32(*(*int16)(unsafe.Add(a, uint32(ah))))
				N = a0 << (uint(s) % 32)
				a1 = int32(*(*uint16)(unsafe.Add(a, uint32(b+(aX+aZ)>>16<<(uint(s)%32)+N))))
				am = 3
				a2 = *(*int32)(unsafe.Add(a, uint32(ak+k)))
				a3 = int32(*(*uint16)(unsafe.Add(a, uint32(b+a2<<(uint(s)%32)+N))))
				a4 = *(*int32)(unsafe.Add(a, uint32(al+j)))
				a5 = int32(*(*int16)(unsafe.Add(a, uint32(b+a4<<(uint(s)%32)+N))))
				a6 = a1<<(uint(am)%32)&2016 | a3<<8&63488 | int32(uint32(a5)>>(uint(am)%32))
				*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(a6)
			} else {
			}
			O = 1
			if uint32(O) < uint32(v) {
				t = t + O
				u = u + 4
				v = v - O
				w = n
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, ao, D, ap, E, aq, F, G, H, r, s, e, i, I, J, K int32
	var L, N, O, j, k, l, t, u, P, ar, f, Q, as, at, R, au int32
	var av, b, aw, n, v, ax, d, o, ay, p, az, S, q, T, w, aA int32
	var U, aB, aC, V, W, c, x, aD, aE, aF, y, aG, aH, aI, X, Y int32
	var z, Z, aa, ab, aJ, ac, ad, g, h, ae, af, ag, aK, ah, ai, aL int32
	var aM, aj, aN, aO, aP, ak, A, aQ, al, aR, am, aS, an, B, aT, aU int32
	var aV int32
	C = l2 << 2
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(C+ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ap+C)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = aq + l2<<3
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	H = *(*int32)(unsafe.Add(a, uint32(F)))
	r = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	I = *(*int32)(unsafe.Add(a, uint32(i)+52))
	J = *(*int32)(unsafe.Add(a, uint32(i)+48))
	K = *(*int32)(unsafe.Add(a, uint32(i)+44))
	L = *(*int32)(unsafe.Add(a, uint32(i)+40))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	O = int32(uint32(N) >> 1)
	if O != 0 {
		j = 0
		k = G
		l = H
		t = D
		u = E
		P = O
		for {
			ar = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
			f = 2
			Q = ar << (uint(f) % 32)
			as = *(*int32)(unsafe.Add(a, uint32(K+Q)))
			at = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
			R = at << (uint(f) % 32)
			au = *(*int32)(unsafe.Add(a, uint32(J+R)))
			av = *(*int32)(unsafe.Add(a, uint32(Q+I)))
			b = j + s
			aw = *(*int32)(unsafe.Add(a, uint32(R+L)))
			n = e + aw
			v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
			ax = int32(*(*uint8)(unsafe.Add(a, uint32(n+v))))
			*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(ax)
			d = 1
			o = e + (au+av)>>16
			ay = int32(*(*uint8)(unsafe.Add(a, uint32(v+o))))
			*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(ay)
			p = as + e
			az = int32(*(*uint8)(unsafe.Add(a, uint32(v+p))))
			S = 3
			q = 255
			*(*uint8)(unsafe.Add(a, uint32(b+S))) = uint8(q)
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(az)
			T = 6
			w = int32(*(*uint8)(unsafe.Add(a, uint32(l+d))))
			aA = int32(*(*uint8)(unsafe.Add(a, uint32(n+w))))
			*(*uint8)(unsafe.Add(a, uint32(b+T))) = uint8(aA)
			U = 5
			aB = int32(*(*uint8)(unsafe.Add(a, uint32(w+o))))
			*(*uint8)(unsafe.Add(a, uint32(b+U))) = uint8(aB)
			aC = int32(*(*uint8)(unsafe.Add(a, uint32(w+p))))
			V = 7
			*(*uint8)(unsafe.Add(a, uint32(b+V))) = uint8(q)
			W = 4
			*(*uint8)(unsafe.Add(a, uint32(b+W))) = uint8(aC)
			c = j + r
			x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
			aD = int32(*(*uint8)(unsafe.Add(a, uint32(n+x))))
			*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(aD)
			aE = int32(*(*uint8)(unsafe.Add(a, uint32(x+o))))
			*(*uint8)(unsafe.Add(a, uint32(c+d))) = uint8(aE)
			aF = int32(*(*uint8)(unsafe.Add(a, uint32(x+p))))
			*(*uint8)(unsafe.Add(a, uint32(c+S))) = uint8(q)
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aF)
			y = int32(*(*uint8)(unsafe.Add(a, uint32(k+d))))
			aG = int32(*(*uint8)(unsafe.Add(a, uint32(n+y))))
			*(*uint8)(unsafe.Add(a, uint32(c+T))) = uint8(aG)
			aH = int32(*(*uint8)(unsafe.Add(a, uint32(y+o))))
			*(*uint8)(unsafe.Add(a, uint32(c+U))) = uint8(aH)
			aI = int32(*(*uint8)(unsafe.Add(a, uint32(y+p))))
			*(*uint8)(unsafe.Add(a, uint32(c+V))) = uint8(q)
			*(*uint8)(unsafe.Add(a, uint32(c+W))) = uint8(aI)
			X = k + f
			Y = l + f
			z = j + 8
			Z = t + d
			aa = u + d
			ab = P - d
			if ab != 0 {
				j = z
				k = X
				l = Y
				t = Z
				u = aa
				P = ab
				continue
			}
			break
			break
		}
		aJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		ac = X
		ad = Y
		g = z + r
		h = z + s
		ae = Z
		af = aa
		ag = aJ
	} else {
		ac = G
		ad = H
		g = r
		h = s
		ae = D
		af = E
		ag = N
	}
	if ag&1 != 0 {
		aK = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
		ah = 2
		ai = aK << (uint(ah) % 32)
		aL = *(*int32)(unsafe.Add(a, uint32(K+ai)))
		aM = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
		aj = aM << (uint(ah) % 32)
		aN = *(*int32)(unsafe.Add(a, uint32(J+aj)))
		aO = *(*int32)(unsafe.Add(a, uint32(ai+I)))
		aP = *(*int32)(unsafe.Add(a, uint32(aj+L)))
		ak = e + aP
		A = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
		aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ak+A))))
		*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(aQ)
		al = e + (aO+aN)>>16
		aR = int32(*(*uint8)(unsafe.Add(a, uint32(A+al))))
		*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(aR)
		am = aL + e
		aS = int32(*(*uint8)(unsafe.Add(a, uint32(A+am))))
		an = 255
		*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(an)
		*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aS)
		B = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
		aT = int32(*(*uint8)(unsafe.Add(a, uint32(ak+B))))
		*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(aT)
		aU = int32(*(*uint8)(unsafe.Add(a, uint32(B+al))))
		*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(aU)
		aV = int32(*(*uint8)(unsafe.Add(a, uint32(B+am))))
		*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(an)
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aV)
	} else {
	}
	return
}
func Fn22673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, ao, D, ap, E, aq, F, G, H, r, s, e, i, I, J, K int32
	var L, N, O, j, k, l, t, u, P, ar, f, Q, as, at, R, au int32
	var av, b, S, aw, n, v, ax, o, ay, p, az, q, d, T, w, aA int32
	var U, aB, aC, V, W, c, x, aD, aE, aF, y, aG, aH, aI, X, Y int32
	var z, Z, aa, ab, aJ, ac, ad, g, h, ae, af, ag, aK, ah, ai, aL int32
	var aM, aj, aN, aO, aP, ak, A, aQ, al, aR, am, aS, an, B, aT, aU int32
	var aV int32
	C = l2 << 2
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(C+ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ap+C)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = aq + l2<<3
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	H = *(*int32)(unsafe.Add(a, uint32(F)))
	r = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	I = *(*int32)(unsafe.Add(a, uint32(i)+52))
	J = *(*int32)(unsafe.Add(a, uint32(i)+48))
	K = *(*int32)(unsafe.Add(a, uint32(i)+44))
	L = *(*int32)(unsafe.Add(a, uint32(i)+40))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	O = int32(uint32(N) >> 1)
	if O != 0 {
		j = 0
		k = G
		l = H
		t = D
		u = E
		P = O
		for {
			ar = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
			f = 2
			Q = ar << (uint(f) % 32)
			as = *(*int32)(unsafe.Add(a, uint32(K+Q)))
			at = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
			R = at << (uint(f) % 32)
			au = *(*int32)(unsafe.Add(a, uint32(J+R)))
			av = *(*int32)(unsafe.Add(a, uint32(Q+I)))
			b = j + s
			S = 3
			aw = *(*int32)(unsafe.Add(a, uint32(R+L)))
			n = e + aw
			v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
			ax = int32(*(*uint8)(unsafe.Add(a, uint32(n+v))))
			*(*uint8)(unsafe.Add(a, uint32(b+S))) = uint8(ax)
			o = e + (au+av)>>16
			ay = int32(*(*uint8)(unsafe.Add(a, uint32(v+o))))
			*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(ay)
			p = as + e
			az = int32(*(*uint8)(unsafe.Add(a, uint32(v+p))))
			q = 255
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(q)
			d = 1
			*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(az)
			T = 7
			w = int32(*(*uint8)(unsafe.Add(a, uint32(l+d))))
			aA = int32(*(*uint8)(unsafe.Add(a, uint32(n+w))))
			*(*uint8)(unsafe.Add(a, uint32(b+T))) = uint8(aA)
			U = 6
			aB = int32(*(*uint8)(unsafe.Add(a, uint32(w+o))))
			*(*uint8)(unsafe.Add(a, uint32(b+U))) = uint8(aB)
			aC = int32(*(*uint8)(unsafe.Add(a, uint32(w+p))))
			V = 4
			*(*uint8)(unsafe.Add(a, uint32(b+V))) = uint8(q)
			W = 5
			*(*uint8)(unsafe.Add(a, uint32(b+W))) = uint8(aC)
			c = j + r
			x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
			aD = int32(*(*uint8)(unsafe.Add(a, uint32(n+x))))
			*(*uint8)(unsafe.Add(a, uint32(c+S))) = uint8(aD)
			aE = int32(*(*uint8)(unsafe.Add(a, uint32(x+o))))
			*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(aE)
			aF = int32(*(*uint8)(unsafe.Add(a, uint32(x+p))))
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(q)
			*(*uint8)(unsafe.Add(a, uint32(c+d))) = uint8(aF)
			y = int32(*(*uint8)(unsafe.Add(a, uint32(k+d))))
			aG = int32(*(*uint8)(unsafe.Add(a, uint32(n+y))))
			*(*uint8)(unsafe.Add(a, uint32(c+T))) = uint8(aG)
			aH = int32(*(*uint8)(unsafe.Add(a, uint32(y+o))))
			*(*uint8)(unsafe.Add(a, uint32(c+U))) = uint8(aH)
			aI = int32(*(*uint8)(unsafe.Add(a, uint32(y+p))))
			*(*uint8)(unsafe.Add(a, uint32(c+V))) = uint8(q)
			*(*uint8)(unsafe.Add(a, uint32(c+W))) = uint8(aI)
			X = k + f
			Y = l + f
			z = j + 8
			Z = t + d
			aa = u + d
			ab = P - d
			if ab != 0 {
				j = z
				k = X
				l = Y
				t = Z
				u = aa
				P = ab
				continue
			}
			break
			break
		}
		aJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		ac = X
		ad = Y
		g = z + r
		h = z + s
		ae = Z
		af = aa
		ag = aJ
	} else {
		ac = G
		ad = H
		g = r
		h = s
		ae = D
		af = E
		ag = N
	}
	if ag&1 != 0 {
		aK = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
		ah = 2
		ai = aK << (uint(ah) % 32)
		aL = *(*int32)(unsafe.Add(a, uint32(K+ai)))
		aM = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
		aj = aM << (uint(ah) % 32)
		aN = *(*int32)(unsafe.Add(a, uint32(J+aj)))
		aO = *(*int32)(unsafe.Add(a, uint32(ai+I)))
		aP = *(*int32)(unsafe.Add(a, uint32(aj+L)))
		ak = e + aP
		A = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
		aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ak+A))))
		*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(aQ)
		al = e + (aO+aN)>>16
		aR = int32(*(*uint8)(unsafe.Add(a, uint32(A+al))))
		*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(aR)
		am = aL + e
		aS = int32(*(*uint8)(unsafe.Add(a, uint32(A+am))))
		an = 255
		*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(an)
		*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(aS)
		B = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
		aT = int32(*(*uint8)(unsafe.Add(a, uint32(ak+B))))
		*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(aT)
		aU = int32(*(*uint8)(unsafe.Add(a, uint32(B+al))))
		*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(aU)
		aV = int32(*(*uint8)(unsafe.Add(a, uint32(B+am))))
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(an)
		*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(aV)
	} else {
	}
	return
}
func Fn22674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, ao, D, ap, E, aq, F, G, H, r, s, e, i, I, J, K int32
	var L, N, O, j, k, l, t, u, P, ar, f, Q, as, at, R, au int32
	var av, b, d, aw, n, v, ax, o, ay, p, az, q, S, T, w, aA int32
	var U, aB, aC, V, W, c, x, aD, aE, aF, y, aG, aH, aI, X, Y int32
	var z, Z, aa, ab, aJ, ac, ad, g, h, ae, af, ag, aK, ah, ai, aL int32
	var aM, aj, aN, aO, aP, ak, A, aQ, al, aR, am, aS, an, B, aT, aU int32
	var aV int32
	C = l2 << 2
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(C+ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ap+C)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = aq + l2<<3
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	H = *(*int32)(unsafe.Add(a, uint32(F)))
	r = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	I = *(*int32)(unsafe.Add(a, uint32(i)+52))
	J = *(*int32)(unsafe.Add(a, uint32(i)+48))
	K = *(*int32)(unsafe.Add(a, uint32(i)+44))
	L = *(*int32)(unsafe.Add(a, uint32(i)+40))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	O = int32(uint32(N) >> 1)
	if O != 0 {
		j = 0
		k = G
		l = H
		t = D
		u = E
		P = O
		for {
			ar = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
			f = 2
			Q = ar << (uint(f) % 32)
			as = *(*int32)(unsafe.Add(a, uint32(K+Q)))
			at = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
			R = at << (uint(f) % 32)
			au = *(*int32)(unsafe.Add(a, uint32(J+R)))
			av = *(*int32)(unsafe.Add(a, uint32(Q+I)))
			b = j + s
			d = 1
			aw = *(*int32)(unsafe.Add(a, uint32(R+L)))
			n = e + aw
			v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
			ax = int32(*(*uint8)(unsafe.Add(a, uint32(n+v))))
			*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(ax)
			o = e + (au+av)>>16
			ay = int32(*(*uint8)(unsafe.Add(a, uint32(v+o))))
			*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(ay)
			p = as + e
			az = int32(*(*uint8)(unsafe.Add(a, uint32(v+p))))
			q = 255
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(q)
			S = 3
			*(*uint8)(unsafe.Add(a, uint32(b+S))) = uint8(az)
			T = 5
			w = int32(*(*uint8)(unsafe.Add(a, uint32(l+d))))
			aA = int32(*(*uint8)(unsafe.Add(a, uint32(n+w))))
			*(*uint8)(unsafe.Add(a, uint32(b+T))) = uint8(aA)
			U = 6
			aB = int32(*(*uint8)(unsafe.Add(a, uint32(w+o))))
			*(*uint8)(unsafe.Add(a, uint32(b+U))) = uint8(aB)
			aC = int32(*(*uint8)(unsafe.Add(a, uint32(w+p))))
			V = 4
			*(*uint8)(unsafe.Add(a, uint32(b+V))) = uint8(q)
			W = 7
			*(*uint8)(unsafe.Add(a, uint32(b+W))) = uint8(aC)
			c = j + r
			x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
			aD = int32(*(*uint8)(unsafe.Add(a, uint32(n+x))))
			*(*uint8)(unsafe.Add(a, uint32(c+d))) = uint8(aD)
			aE = int32(*(*uint8)(unsafe.Add(a, uint32(x+o))))
			*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(aE)
			aF = int32(*(*uint8)(unsafe.Add(a, uint32(x+p))))
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(q)
			*(*uint8)(unsafe.Add(a, uint32(c+S))) = uint8(aF)
			y = int32(*(*uint8)(unsafe.Add(a, uint32(k+d))))
			aG = int32(*(*uint8)(unsafe.Add(a, uint32(n+y))))
			*(*uint8)(unsafe.Add(a, uint32(c+T))) = uint8(aG)
			aH = int32(*(*uint8)(unsafe.Add(a, uint32(y+o))))
			*(*uint8)(unsafe.Add(a, uint32(c+U))) = uint8(aH)
			aI = int32(*(*uint8)(unsafe.Add(a, uint32(y+p))))
			*(*uint8)(unsafe.Add(a, uint32(c+V))) = uint8(q)
			*(*uint8)(unsafe.Add(a, uint32(c+W))) = uint8(aI)
			X = k + f
			Y = l + f
			z = j + 8
			Z = t + d
			aa = u + d
			ab = P - d
			if ab != 0 {
				j = z
				k = X
				l = Y
				t = Z
				u = aa
				P = ab
				continue
			}
			break
			break
		}
		aJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		ac = X
		ad = Y
		g = z + r
		h = z + s
		ae = Z
		af = aa
		ag = aJ
	} else {
		ac = G
		ad = H
		g = r
		h = s
		ae = D
		af = E
		ag = N
	}
	if ag&1 != 0 {
		aK = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
		ah = 2
		ai = aK << (uint(ah) % 32)
		aL = *(*int32)(unsafe.Add(a, uint32(K+ai)))
		aM = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
		aj = aM << (uint(ah) % 32)
		aN = *(*int32)(unsafe.Add(a, uint32(J+aj)))
		aO = *(*int32)(unsafe.Add(a, uint32(ai+I)))
		aP = *(*int32)(unsafe.Add(a, uint32(aj+L)))
		ak = e + aP
		A = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
		aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ak+A))))
		*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(aQ)
		al = e + (aO+aN)>>16
		aR = int32(*(*uint8)(unsafe.Add(a, uint32(A+al))))
		*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(aR)
		am = aL + e
		aS = int32(*(*uint8)(unsafe.Add(a, uint32(A+am))))
		an = 255
		*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(an)
		*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(aS)
		B = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
		aT = int32(*(*uint8)(unsafe.Add(a, uint32(ak+B))))
		*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(aT)
		aU = int32(*(*uint8)(unsafe.Add(a, uint32(B+al))))
		*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(aU)
		aV = int32(*(*uint8)(unsafe.Add(a, uint32(B+am))))
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(an)
		*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(aV)
	} else {
	}
	return
}
func Fn22900(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, ai, b, aj, ak, al, A, am, an, ao, B, ap, C, D, E, aq int32
	var ar, as, at, F, au, G, e, c, j, H, k, l, n, o, I, p int32
	var J, q, K, L, N, O, g, P, Q, R, S, av, T, r, aw, ax int32
	var ay, az, aA, aB, aC, U, aD, V, f, d, s, W, t, u, v, w int32
	var X, x, Y, y, Z, aa, ab, ac, h, ad, ae, af, ag, aE, ah, z int32
	var aF, aG, aH int32
	i = 0
	ai = m.G0
	b = ai - 16
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i < aj {
		goto a
	}
	if 24 <= uint32(l1) {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	A = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+84))
	B = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	C = l0 + l1<<2
	D = C + 4
	E = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if A < E {
		goto d
	}
	if B <= E {
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if az&8 != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(D))) = B
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if U == 127 {
		goto g
	}
	z = U
h:
	aF = z + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(l0+l1)+100)) = uint8(z)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	aH = aG & 244
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(aH)
a:
	m.G0 = b + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
b:
	return
d:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aq&8 != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(D))) = A
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if F == 127 {
		goto k
	}
	r = F
l:
	aw = r + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(l0+l1)+100)) = uint8(r)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	ay = ax & 244
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(ay)
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+128))
	m.T0[as].(func(*base.Module, int32, int32))(m, l0, b+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	goto j
k:
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(au)
	G = i
m:
	e = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	c = 0
	j = 127
	H = -1
n:
	k = l0 + c
	l = int32(*(*int8)(unsafe.Add(a, uint32(k+102))))
	n = int32(*(*int8)(unsafe.Add(a, uint32(k+101))))
	o = int32(*(*int8)(unsafe.Add(a, uint32(k+100))))
	I = base.B2i32(e < o) & base.B2i32(o < j)
	if I != 0 {
		goto o
	}
	p = j
p:
	J = base.B2i32(e < n) & base.B2i32(n < p)
	if J != 0 {
		goto q
	}
	q = p
r:
	K = base.B2i32(e < l) & base.B2i32(l < q)
	if K != 0 {
		goto s
	}
	L = q
t:
	if I != 0 {
		goto u
	}
	N = H
v:
	if J != 0 {
		goto w
	}
	O = N
x:
	if K != 0 {
		goto y
	}
	g = O
z:
	P = c + 3
	if P != 24 {
		c = P
		j = L
		H = g
		goto n
	}
	if g < 0 {
		T = e
		goto A
	}
	Q = 1
	R = e + Q
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(g+(l0+100)))) = uint8(R)
	S = G + Q
	if S != 24 {
		G = S
		goto m
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	T = av
A:
	r = T + 1
	goto l
o:
	p = o
	goto p
q:
	q = n
	goto r
s:
	L = l
	goto t
u:
	N = c
	goto v
w:
	O = c + 1
	goto x
y:
	g = c + 2
	goto z
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+128))
	m.T0[aB].(func(*base.Module, int32, int32))(m, l0, b+12)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	goto f
g:
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(aD)
	V = i
B:
	f = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	d = 0
	s = 127
	W = -1
C:
	t = l0 + d
	u = int32(*(*int8)(unsafe.Add(a, uint32(t+102))))
	v = int32(*(*int8)(unsafe.Add(a, uint32(t+101))))
	w = int32(*(*int8)(unsafe.Add(a, uint32(t+100))))
	X = base.B2i32(f < w) & base.B2i32(w < s)
	if X != 0 {
		goto D
	}
	x = s
E:
	Y = base.B2i32(f < v) & base.B2i32(v < x)
	if Y != 0 {
		goto F
	}
	y = x
G:
	Z = base.B2i32(f < u) & base.B2i32(u < y)
	if Z != 0 {
		goto H
	}
	aa = y
I:
	if X != 0 {
		goto J
	}
	ab = W
K:
	if Y != 0 {
		goto L
	}
	ac = ab
M:
	if Z != 0 {
		goto N
	}
	h = ac
O:
	ad = d + 3
	if ad != 24 {
		d = ad
		s = aa
		W = h
		goto C
	}
	if h < 0 {
		ah = f
		goto P
	}
	ae = 1
	af = f + ae
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(h+(l0+100)))) = uint8(af)
	ag = V + ae
	if ag != 24 {
		V = ag
		goto B
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	ah = aE
P:
	z = ah + 1
	goto h
D:
	x = w
	goto E
F:
	y = v
	goto G
H:
	aa = u
	goto I
J:
	ab = d
	goto K
L:
	ac = d + 1
	goto M
N:
	h = d + 2
	goto O
}
func Fn23115(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e int32
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+2116)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2114)) = uint8(d)
	b = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+2052)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1988)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1924)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1860)) = uint16(b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1850)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1788)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1724)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1660)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1596)) = uint16(b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1586)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1524)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1460)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1396)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1332)) = uint16(b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1322)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1260)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1196)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1132)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1068)) = uint16(b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1058)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+996)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+932)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+868)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+804)) = uint16(b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+794)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+732)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+668)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+604)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+540)) = uint16(b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+530)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+468)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+404)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+340)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+276)) = uint16(b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+266)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+204)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+140)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+76)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(b)
	c = 24309316
	*(*int32)(unsafe.Add(a, uint32(l0)+2048)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1984)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1856)) = c
	e = 23912400
	*(*int32)(unsafe.Add(a, uint32(l0)+1852)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+1784)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1720)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1656)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1592)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1588)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+1520)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1456)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1392)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1328)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1324)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+1256)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1192)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1064)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+992)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+928)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+864)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+800)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+796)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+728)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+664)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+400)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23912544
	return
}
func Fn23676(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aH, b, z, aI, c, aJ, e, A, B, C, aK, Y, o, p, D, q int32
	var E, F, Z, h, r, s, t, aL, aa, ab, ac, ad, i, ae, G, af int32
	var ag, aM, ah, l, j, aN, ai, aj, f, aO, g, aP, aQ, aR, ak, al int32
	var am, aS, k, H, I, J, K, aT, d, L, an, ao, N, ap, aU, u int32
	var O, aq, n, ar, aV, aW, as, P, Q, v, aX, aY, at, R, au, S int32
	var w, aZ, x, av, T, U, a0, V, aw, ax, W, ay, az, aA, aB, X int32
	var aC, aD, a1, a2 int32
	var a3, aE, aF, aG int64
	var y float64
	aH = m.G0
	b = aH - 80
	m.G0 = b
	z = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = z
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aI
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aJ <= c {
		ao = z
		goto i
	}
	e = l1 + 12
	A = c
	B = z
	C = -1
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = A + 1
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(aK+A))))
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if o == 0 {
		goto m
	}
	p = o + 1
	D = int32(uint32(Y)>>23)&256 + Y
	q = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 <= E {
		goto n
	}
	if 16 <= uint32(q) {
		goto o
	}
	af = q
	ag = p
p:
	aM = Fn25425(m, e, ag, af, D)
	a = m.M
	j = aM
c:
	switch j {
	case 0:
		d = B
		L = C
		goto j
	case 1:
		goto q
	default:
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aj = 1
	f = ai + aj
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	g = int32(uint32(aO) >> (uint(aj) % 32))
	if g <= 80 {
		goto r
	}
	if uint32(g) <= 107 {
		goto s
	}
	if uint32(g) <= 125 {
		goto t
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if g == 126 {
		goto u
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	k = aS | (al<<16 | am<<24 | ak<<8)
d:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 2 {
		d = k
		L = H
		goto j
	}
	I = H
	J = k
	K = H
v:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I < aT {
		A = I
		B = J
		C = K
		goto l
	}
	d = J
	L = K
j:
	if d < 0 {
		ao = d
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(d)
	if uint32(d) < 128 {
		goto w
	}
	if uint32(d) < 192 {
		goto x
	}
	if uint32(d) < 256 {
		goto y
	}
	if uint32(d) < 512 {
		goto z
	}
	if uint32(d) < 51200 {
		goto A
	}
	an = 7
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = an
a:
	m.G0 = b + 80
	return
i:
	N = b + 28
	ap = 9227324
	*(*int32)(unsafe.Add(a, uint32(N))) = ap
	aU = Fn28022(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aU
	a3 = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	u = l1 + 4
	O = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aq = b + 8
	n = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if O|n == 0 {
		S = 0
		goto f
	}
	ar = -1
	if O <= c {
		S = ar
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	aW = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = c
	P = c + n
	Q = aV + c
C:
	if n <= 0 {
		w = c
		goto k
	}
	v = 0
D:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(v+Q))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(v+aW))))
	if aX != aY {
		goto E
	}
	at = v + 1
	if n != at {
		v = at
		goto D
	}
	w = P - n
k:
	if w == -1 {
		goto F
	}
	x = w
G:
	if x <= c {
		goto H
	}
	T = b + 16
	U = x - c
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	V = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if c < V {
		goto I
	}
	aw = V
J:
	ax = 0
	if ax <= c {
		goto K
	}
	W = ax
L:
	*(*int32)(unsafe.Add(a, uint32(T))) = a0 + W
	ay = V - W
	if U < ay {
		goto M
	}
	az = ay
N:
	aA = 0
	if aA <= U {
		goto O
	}
	aB = aA
P:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	X = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X
	aE = *(*int64)(unsafe.Add(a, uint32(T)))
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(X)
	aC = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = base.I32_wrap_i64(int64(uint64(aE) >> 32))
	y = Fn23590(m, b+40, base.I32_wrap_i64(aE), aD, b+36)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a1 != aD {
		goto e
	}
	if base.F64_gt(y, float64(9.223372036854776e+18)) != 0 {
		goto e
	}
	if base.F64_lt(y, float64(1)) != 0 {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < a2 {
		goto e
	}
	aG = base.I64_trunc_sat_f64_u(y)
	if base.F64_gt(base.F64_abs(base.F64_sub(y, base.F64_convert_i64_u(aG))), float64(1e-09)) == 0 {
		goto Q
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
q:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = aN
	J = B
	K = C
	goto v
m:
	j = 0
	goto c
b:
	j = l
	goto c
g:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ah
	l = ah
	goto b
n:
	if q != D {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	F = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E - F
	if E != 0 {
		l = F
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if uint32(Z) < 32 {
		l = F
		goto b
	}
	j = Z&1 ^ 3
	goto c
o:
	h = q
	r = o
	s = p
R:
	t = h & 255
	if uint32(t) <= 31 {
		goto S
	}
	if h&1 != 0 {
		goto g
	}
	if uint32(t) < 162 {
		i = s
		goto h
	}
	if uint32(t) <= 215 {
		i = r + 2
		goto h
	}
	if uint32(t) <= 251 {
		i = r + 3
		goto h
	}
	ad = 1
	i = s + int32(uint32(h)>>(uint(ad)%32))&ad + 3
h:
	ae = i + 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if 16 <= uint32(G) {
		h = G
		r = i
		s = ae
		goto R
	}
	af = G
	ag = ae
	goto p
S:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if D != aL {
		goto g
	}
	aa = r + 2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h - 17
	ab = 1
	if h&255 != 16 {
		l = ab
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if uint32(ac) < 32 {
		l = ab
		goto b
	}
	j = ac&1 ^ 3
	goto c
r:
	k = g - 16
	goto d
s:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	k = aP | g<<8 - 20736
	goto d
t:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	k = aQ | (g<<16 | aR<<8) - 7077888
	goto d
u:
	k = al<<8 | am<<16 | ak
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	goto a
A:
	an = 5
	goto B
f:
	w = S
	goto k
T:
	S = ar
	goto f
E:
	R = 1
	au = as + R
	if au < O {
		as = au
		P = P + R
		Q = Q + R
		goto C
	}
	goto T
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = aZ
	goto G
H:
	av = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(l2))) = av
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_s(ao)
	goto a
I:
	aw = c
	goto J
K:
	W = aw
	goto L
M:
	az = U
	goto N
O:
	aB = az
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto a
}
func Fn23840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, c, b, v, e, r, w, x, y, z, q, k, A, B, C, D int32
	var E, F, G, H, l, f, I, n, J, K, L, N, O, s, P, Q int32
	var R, S, i, T, U, V, W, X, Y, Z, aa, ab, ac, o, g, ad int32
	var p, ae, af, ag, ah, ai, aj, ak, al, am, j, an, t, h int32
	var d int64
	_, _ = N, ah
	u = m.G0
	c = u - 48
	m.G0 = c
	b = Fn25472(m, 164)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = d
	e = 23912688
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = 23914156
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+36))
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, r, -8, c+44)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 34359738371
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 23912688
	V = Fn23839(m, l0, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 34359738369
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = V
	X = Fn23839(m, l0, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 34359738370
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X
	Z = Fn23839(m, l0, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Z
	ab = Fn23839(m, l0, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	o = b + 104
	g = c + 4
	ad = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ad
	p = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	af = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	ag = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = p
	ah = Fn23778(m, c+4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aj {
		goto e
	}
	j = Fn25472(m, 16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if j == 0 {
		goto f
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(j))) = 23913904
	h = j
b:
	m.G0 = c + 48
	return h
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	h = 0
	goto b
d:
	q = -24
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = 3
	k = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 23912688
	A = Fn23839(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = A
	C = Fn23839(m, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C
	E = Fn23839(m, l0, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	G = Fn23839(m, l0, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	l = b + 4 + k*20
	f = c + 24
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = I
	n = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	L = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	N = Fn23778(m, c+24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	s = q + 4
	if s != 0 {
		q = s
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < P {
		goto h
	}
	i = Fn25472(m, 16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if i == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(i))) = 23913904
	h = i
	goto b
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	m.T0[R].(func(*base.Module, int32))(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = 0
	goto b
i:
	h = 0
	goto b
e:
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	m.T0[al].(func(*base.Module, int32))(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = 0
	goto b
f:
	h = 0
	goto b
}
func Fn23946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aV, aW, T, aX, aY, aZ, a0, U, f, y, V, z, a1, W, X, A int32
	var Y, B, a2, Z, a3, a4, aa, a5, ab, ac, a6, a7, ad, a8, a9, ae int32
	var ba, bb, C, bc, r, bd, be, af, g, ag, ah, ai, bf, aj, bg, bh int32
	var bi, ak, al, bj, am, c, D, an, E, bk, ao, ap, h, F, G, aq int32
	var ar, bl, bm, bn, as, at, au, bo, bp, bq, br, av, bs, bt, bu, bv int32
	var i, s, b, bw, H, aw, j, k, bx, l, ax, I, J, n, K, ay int32
	var by, bz, d, az, bA, aA, aB, bB, t, L, aC, aD, N, aE, u, aF int32
	var O, v, o, p, aG, bC, bD, aH, aI, aJ, e, aK, bE, aL, aM, bF int32
	var w, P, aN, q, aO, aP, x, bG, Q, R, aQ, aR, S, aS, aT, aU int32
	_ = bx
	if l2 == 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch aV {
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
	default:
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = a0 | 64
	return
e:
	b = l0 + 9
	if i <= 49 {
		goto w
	}
	H = i
x:
	aw = 23917284
	j = l0 + 10
	k = H + b
	bx = base.B2i32(uint32(k) < uint32(j))
	if uint32(k) < uint32(j) {
		goto y
	}
	l = k
z:
	ax = 0
	if uint32(k) < uint32(j) {
		goto A
	}
	I = j
B:
	if uint32(b) < uint32(I) {
		goto C
	}
	aE = aw
	u = b
	aF = b
	O = ax
D:
	if uint32(u) < uint32(l) {
		goto E
	}
	aN = u
	q = O
F:
	if q != 0 {
		goto G
	}
c:
	return
h:
	i = f
	s = 1
	goto e
a:
	return
d:
	am = 9
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = l0 + am
	if 2 <= uint32(c) {
		goto H
	}
	h = D
	F = c
	G = am
I:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ar = F << 2
	bl = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[170])))
	if aq != bl {
		goto J
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[171]))))
	bn = bm - 1
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bn)
	if G < 10 {
		goto i
	}
	as = G - 9
	if as == 0 {
		goto i
	}
	base.MemoryFill(m, D, int32(9), as)
i:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	au = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = at - au
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	if at != bo-bp+au {
		goto a
	}
	if F == 0 {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bq != 1 {
		goto j
	}
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(br)
K:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bu + 1
	bv = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bv | 14368
	goto a
t:
	if 0 <= l2 {
		goto a
	}
	goto d
b:
	U = 9
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = l0 + U
	if 2 <= uint32(f) {
		goto L
	}
	A = U
	Y = f
	B = y
M:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Z = Y << 2
	a3 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[171])))
	if a2 != a3-1 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[170])))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(a4)
	if A < 10 {
		goto k
	}
	aa = A - 9
	if aa == 0 {
		goto k
	}
	base.MemoryFill(m, y, int32(0), aa)
k:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = 1
	ac = a5 + ab
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a6+ac <= a7+ab {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if a8 != 0 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a9 != 1 {
		goto f
	}
	if ad&112 != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if ba != 0 {
		goto N
	}
	C = ae
O:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bc <= C {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	al = 1024
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = al | bj
P:
	return
s:
	if l2 <= 5 {
		goto a
	}
	goto b
u:
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(l0)+8)))
	if 0 <= aZ {
		goto R
	}
	if 0 < l2 {
		goto b
	}
	goto a
o:
	aY = int32(*(*int8)(unsafe.Add(a, uint32(l0)+8)))
	if aY < 0 {
		goto S
	}
	if 0 < l2 {
		goto b
	}
	goto a
p:
	if 0 < l2 {
		goto b
	}
	goto a
q:
	if 4 < l2 {
		goto b
	}
	goto a
r:
	if 5 < l2 {
		goto b
	}
	if l2 != 5 {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if aX&1 != 0 {
		goto b
	}
	goto a
v:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	T = base.I32_rem_u_s(aW, int32(5))
	if base.B2i32(T != 1)&base.B2i32(l2 < 0) != 0 {
		goto d
	}
	if l2 <= 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	goto a
S:
	if l2 < 0 {
		goto d
	}
	goto a
R:
	if l2 < 0 {
		goto d
	}
	goto a
L:
	V = f + 8
	z = 0
T:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(z+y))))
	if a1 != 9 {
		goto h
	}
	W = 1
	X = z + W
	if f-1 != X {
		z = X
		goto T
	}
	A = V
	Y = W
	B = l0 + V
	goto M
f:
	r = ad & -128
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(bd)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch be {
	case 0:
		goto U
	default:
	case 5, 7:
		goto g
	case 6:
		goto V
	}
l:
	ak = r | 64
W:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ak)
	al = 2592
	goto Q
N:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = ae - bb + 1
	goto O
g:
	af = l0 + 9
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if 2 <= g {
		goto X
	}
	ah = g
	ai = af
Y:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ah<<2)+uint32(_consts[171]))))
	aj = 1
	bg = bf - aj
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(bg)
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bh - bi + aj
	ak = r
	goto W
U:
	if r&255 != 0 {
		goto g
	}
	goto l
V:
	if r&255 != 0 {
		goto l
	}
	goto g
X:
	ag = g - 1
	if ag != 0 {
		goto Z
	}
aa:
	ah = 1
	ai = l0 + g + 8
	goto Y
Z:
	base.MemoryFill(m, af, int32(9), ag)
	goto aa
H:
	an = c + 8
	E = 0
ab:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(E+D))))
	if bk != 0 {
		i = c
		s = -1
		goto e
	}
	ao = 1
	ap = E + ao
	if c-1 != ap {
		E = ap
		goto ab
	}
	h = l0 + an
	F = ao
	G = an
	goto I
J:
	i = c
	s = -1
	goto e
j:
	av = 1
	bs = aq - av
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bs)
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bt - av
	goto K
w:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[172]))))
	H = bw
	goto x
y:
	l = j
	goto z
A:
	I = k
	goto B
C:
	J = aw
	n = b
	K = b
	ay = ax
ac:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	d = ay + by + s*bz
	if uint32(d) <= 9 {
		goto ad
	}
	if 0 <= d {
		goto ae
	}
	aA = d + 100
	aB = int32(uint32(int32(uint32(aA)>>1)*26215) >> 17)
	bB = aB*246 + aA
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(bB)
	t = aB - 10
m:
	L = 1
	aC = J + L
	aD = K + L
	N = n + L
	if uint32(N) < uint32(I) {
		J = aC
		n = N
		K = aD
		ay = t
		goto ac
	}
	aE = aC
	u = N
	aF = aD
	O = t
	goto D
ad:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(d)
	t = 0
	goto m
ae:
	az = int32(uint32(int32(uint32(d)>>1)*26215) >> 17)
	bA = az*246 + d
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(bA)
	t = az
	goto m
E:
	v = aE
	o = u
	p = aF
	aG = O
af:
	if uint32(p) < uint32(b+H) {
		goto ag
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aH = v + 1
	aI = p
	aJ = s * bD
ah:
	e = aG + aJ
	if uint32(e) <= 9 {
		goto ai
	}
	if 0 <= e {
		goto aj
	}
	aL = e + 100
	aM = int32(uint32(int32(uint32(aL)>>1)*26215) >> 17)
	bF = aM*246 + aL
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bF)
	w = aM - 10
n:
	P = o + 1
	if uint32(P) < uint32(l) {
		v = aH
		o = P
		p = aI
		aG = w
		goto af
	}
	aN = P
	q = w
	goto F
ag:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aH = v
	aI = p + 1
	aJ = bC
	goto ah
ai:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(e)
	w = 0
	goto n
aj:
	aK = int32(uint32(int32(uint32(e)>>1)*26215) >> 17)
	bE = aK*246 + e
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bE)
	w = aK
	goto n
ak:
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(q)
	goto c
G:
	if 0 < q {
		goto ak
	}
	aO = 1
	if uint32(b) < uint32(l) {
		goto al
	}
	aS = aO
	aT = b
am:
	aU = aS + (q ^ -1)
	if aU == 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(aU)
	goto c
al:
	aP = aO
	x = b
an:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	Q = 9
	R = aP - bG + Q
	aQ = base.B2i32(Q < R)
	if Q < R {
		goto ao
	}
	aR = R
ap:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(aR)
	S = x + 1
	if uint32(S) < uint32(l) {
		aP = aQ
		x = S
		goto an
	}
	aS = aQ
	aT = S
	goto am
ao:
	aR = 0
	goto ap
	goto c
}
func Fn24167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aQ, e, aR, aS, aT, aU, W, aV, b, y, c, aW, X, g, Y, aX int32
	var Z, aY, aa, ab, aZ, ac, z, a0, ad, j, A, ae, a1, B, af, ag int32
	var ah, C, ai, k, a2, aj, ak, l, h, a3, a4, al, a5, am, an, a6 int32
	var a7, n, D, a8, E, F, G, a9, ao, ba, f, H, bb, I, ap, J int32
	var aq, ar, o, bc, bd, d, be, K, bf, p, as, at, bg, bh, bi, bj int32
	var bk, bl, bm, au, q, r, L, s, bn, N, bo, t, av, aw, O, ax int32
	var ay, az, aA, aB, aC, aD, aE, bp, aF, aG, u, P, aH, bq, Q, v int32
	var aI, aJ, R, aK, w, br, aL, aM, aN, aO, bs, S, T, aP, bt, i int32
	var x, U, bu, bv, bw, bx int32
	var V int64
	_, _, _, _ = a6, bc, bg, bi
	aQ = m.G0
	e = aQ - 80
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = 0
	aR = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(aR)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 24309316
	aS = Fn25472(m, 40)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = V
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = V
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = V
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+122)) = uint8(aU)
	W = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+120)) = uint16(W)
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = 42949672960
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aS
	aV = *(*int32)(unsafe.Add(a, uint32(l4)))
	if W < aV {
		goto a
	}
	b = l2 + l3<<6
	y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if uint32(y) <= 31 {
		goto i
	}
	c = l0 + 4
	aW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = base.I32_extend16_s(y)
	if X < 0 {
		goto j
	}
	g = X >> 5
k:
	if g == 0 {
		goto c
	}
	Y = b + 6
	aX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if y&2 != 0 {
		goto l
	}
	Z = aX
m:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if aY != 37 {
		goto c
	}
	aa = 58
	ab = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if ac&2 != 0 {
		goto n
	}
	z = aZ
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = base.I32_extend16_s(ac)
	if ad < 0 {
		goto p
	}
	j = ad >> 5
q:
	if ab < j {
		goto r
	}
	A = j
s:
	ae = 0
	a1 = m.G0
	B = a1 - 16
	m.G0 = B
	*(*uint16)(unsafe.Add(a, uint32(B)+14)) = uint16(aa)
	af = j - A
	if g < af {
		goto t
	}
	ag = af
u:
	ah = 0
	if ah <= g {
		goto v
	}
	C = ah
w:
	if C <= 0 {
		l = ae
		goto d
	}
	ai = C << 1
	k = z + A<<1
x:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if aa == a2 {
		goto y
	}
	aj = 2
	ak = ai - aj
	if ak != 0 {
		ai = ak
		k = k + aj
		goto x
	}
	l = ae
d:
	m.G0 = B + 16
	if l != 0 {
		goto z
	}
	h = -1
A:
	if h <= 1 {
		goto B
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a3&1 != 0 {
		goto C
	}
D:
	al = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if am < al {
		goto E
	}
	an = am >> 5
F:
	a6 = Fn26751(m, c, al, an, b, 0, h)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	n = h
	D = h<<1 + 2
G:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if E < 0 {
		goto H
	}
	F = E >> 5
I:
	if n < F {
		goto J
	}
	J = n
K:
	if J == 2147483647 {
		goto L
	}
	o = 0
	bc = Fn26711(m, b, o, J, o, o, o)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
M:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if 31 < uint32(bl) {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9
a:
	m.G0 = e + 80
	return l0
b:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9
	goto a
N:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if au < 0 {
		goto P
	}
	q = au >> 5
Q:
	r = q & (q >> 31)
	L = q - r
	s = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if s&1 != 0 {
		aD = -1
		goto R
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if s&2 != 0 {
		goto S
	}
	N = bn
T:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s < 0 {
		goto U
	}
	t = s >> 5
V:
	if r < t {
		goto W
	}
	av = t
X:
	aw = 0
	if aw <= r {
		goto Y
	}
	O = aw
Z:
	ax = t - O
	if L < ax {
		goto aa
	}
	ay = ax
ab:
	az = 0
	if az <= L {
		goto ac
	}
	aA = az
ad:
	aB = Fn26957(m, N+O<<1, aA, 23922960, 2)
	a = m.M
	if aB != 0 {
		goto ae
	}
	aC = -1
af:
	aD = aC
R:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+121)) = uint8(base.B2i32(aD != aE))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if aF < aE {
		goto ag
	}
	aG = aF >> 5
ah:
	u = 8
	P = aG - u
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if aH&1 != 0 {
		goto ai
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = base.I32_extend16_s(aH)
	if Q < 0 {
		goto aj
	}
	v = Q >> 5
ak:
	if P < v {
		goto al
	}
	aI = v
am:
	aJ = 0
	if aJ <= P {
		goto an
	}
	R = aJ
ao:
	aK = v - R
	if u < aK {
		goto ap
	}
	w = aK
aq:
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aL = 23922976
	if u != w {
		goto ar
	}
	aM = 1
	if w == 0 {
		S = aM
		goto e
	}
	if Q&2 != 0 {
		goto as
	}
	aN = br
at:
	aO = R<<1 + aN
	if aO == aL {
		S = aM
		goto e
	}
	bs = Fn26970(m, aO, aL, w)
	a = m.M
	S = base.B2i32(bs == 0)
e:
	T = S
f:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 23922976
	if T == 0 {
		goto a
	}
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+122)) = uint8(aP)
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if i < aP {
		goto au
	}
	x = i >> 5
av:
	U = x - 8
	if U != 0 {
		goto g
	}
	if i&1 == 0 {
		goto g
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bu&1 != 0 {
		goto aw
	}
ax:
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 23922942
	d = e + 16
	be = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(be)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
	K = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if K == 0 {
		goto ay
	}
	p = Fn26959(m, K)
	a = m.M
	as = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if p <= 1023 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	at = as | -32
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p + 1
aB:
	bg = Fn26708(m, c, d, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	bi = Fn26714(m, d)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bk
	goto M
j:
	g = aW
	goto k
l:
	Z = Y
	goto m
n:
	z = b + 6
	goto o
p:
	j = a0
	goto q
r:
	A = ab
	goto s
t:
	ag = g
	goto u
v:
	C = ag
	goto w
y:
	l = k
	goto d
z:
	h = (l - z) >> 1
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9
	goto a
C:
	a4 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(a4)
	goto D
E:
	an = a5
	goto F
H:
	F = a8
	goto I
J:
	G = n + 1
	if uint32(G) < uint32(F) {
		goto aC
	}
	f = 65535
aD:
	H = 0
	if f < H {
		I = H
		goto h
	}
	if uint32(f) <= 255 {
		goto aE
	}
	if 27 < uint32(f-8206) {
		I = H
		goto h
	}
	I = base.B2i32(uint32(f-8232) < 4294967272)
h:
	ap = I
aF:
	if ap != 0 {
		n = G
		D = D + 2
		goto G
	}
	J = G
	goto K
aC:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if E&2 != 0 {
		goto aG
	}
	ao = a9
aH:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(ao+D))))
	f = ba
	goto aD
aG:
	ao = Y
	goto aH
aE:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[173]))))
	ap = int32(uint32(bb)>>2) & 1
	goto aF
L:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if aq&1 != 0 {
		goto aI
	}
	ar = aq & 30
aJ:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ar)
	goto O
aI:
	ar = 2
	goto aJ
ay:
	bf = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bf)
	goto aB
az:
	at = as&31 | p<<5
	goto aA
P:
	q = bm
	goto Q
S:
	N = l0 + 10
	goto T
U:
	t = bo
	goto V
W:
	av = r
	goto X
Y:
	O = av
	goto Z
aa:
	ay = L
	goto ab
ac:
	aA = ay
	goto ad
ae:
	aC = (aB - N) >> 1
	goto af
ag:
	aG = bp
	goto ah
ai:
	T = 0
	goto f
aj:
	v = bq
	goto ak
al:
	aI = P
	goto am
an:
	R = aI
	goto ao
ap:
	w = u
	goto aq
ar:
	T = 0
	goto f
as:
	aN = l0 + 10
	goto at
g:
	if uint32(x) < 8 {
		goto a
	}
	if x <= 1031 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = U
	bx = i | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(bx)
	goto a
au:
	x = bt
	goto av
aw:
	bv = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bv)
	goto ax
aK:
	bw = i&31 | U<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(bw)
	goto a
}
func Fn24326(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, J, q, t, K, L, e, u, N, b, O, P, g, d, f, Q int32
	var h, v, l, w, i, R, x, S, y, c, j, z, k, A, n, B int32
	var o, T, C, U, V, p, D, W, X, Y, Z, r, E, s, aa, F int32
	var G, ab, ac, ad, ae, H, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao int64
	I = m.G0
	m.G0 = I - 32
	J = m.G0
	if J < 0 {
		goto j
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = -4294967296
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23929704
	t = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = t
	if q < t {
		goto e
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ao
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if L != 0 {
		goto k
	}
l:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+20)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ae == 0 {
		goto e
	}
	H = Fn25472(m, 36)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if H == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ah = Fn24326(m, H, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ah
c:
	an = m.G0
	m.G0 = an + 32
	return l0
j:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 30064771072
	goto c
e:
	goto c
o:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am <= 0 {
		goto n
	}
	goto e
p:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	m.T0[ak].(func(*base.Module, int32))(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto c
k:
	e = l0 + 32
	u = Fn25472(m, 20)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if u == 0 {
		goto o
	}
	b = Fn27087(m, u, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < P {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if base.B2i32(0 <= d)&base.B2i32(d <= f) != 0 {
		c = d
		j = f
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < Q {
		goto b
	}
	if d < 0 {
		goto g
	}
	if d <= f {
		c = d
		j = f
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h <= 0 {
		goto i
	}
	if d <= h {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 15
b:
	goto l
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto b
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c <= z {
		goto h
	}
	if j < c {
		goto q
	}
	p = z
r:
	if c <= p {
		goto h
	}
	D = (c - p) << 2
	if D == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryFill(m, W+p<<2, int32(0), D)
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
d:
	X = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if X <= 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = Y
	E = 0
	s = Z
s:
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	F = 4
	G = E + 1
	ab = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if G < ab {
		r = r + F
		E = G
		s = s + F
		goto s
	}
	goto b
i:
	if 1073741823 < f {
		goto g
	}
	v = f << 1
	if d < v {
		goto t
	}
	l = d
u:
	if l < h {
		goto v
	}
	w = h
w:
	if 0 < h {
		goto x
	}
	i = l
y:
	if 536870911 < i {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = Fn25473(m, R, i<<2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if x == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if y < 0 {
		goto b
	}
	c = y
	j = i
	goto f
t:
	l = v
	goto u
v:
	w = l
	goto w
x:
	i = w
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	goto b
q:
	if 1073741823 < j {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.B2i32(0 < k)&base.B2i32(k < c) != 0 {
		goto d
	}
	A = j << 1
	if c < A {
		goto A
	}
	n = c
B:
	if n < k {
		goto C
	}
	B = k
D:
	if 0 < k {
		goto E
	}
	o = n
F:
	if 536870911 < o {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = Fn25473(m, T, o<<2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if C == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = V
	goto r
A:
	n = A
	goto B
C:
	B = n
	goto D
E:
	o = B
	goto F
}
func Fn24778(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, ah, b, ai, E, aj, h, ak, al, am, i, j, an, F, k, c int32
	var ao, G, ap, aq, ar, as, at, au, av, q, r, aw, H, l, n, I int32
	var ax, s, o, t, J, K, L, f, ay, N, az, u, v, O, P, w int32
	var Q, x, R, S, T, U, V, g, aA, aB, aC, aD, aE, W, aF, aG int32
	var aH, X, aI, Y, y, aJ, z, Z, aa, aK, ab, aL, aM, ac, aN, aO int32
	var aP, aQ, aR, aS, A, B, ad, C, ae, aT, aU, d, aV, aW, af, aX int32
	var aY, e, aZ, ag, a0, p, a1 int32
	_, _, _, _, _, _ = aD, aG, aO, aT, aV, aX
	D = 0
	ah = m.G0
	b = ah - 144
	m.G0 = b
	Fn24990(m, 20, 16947)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	E = Fn26872(m, 0, 9182195, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = Fn26859(m, E, 8547178, E, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < al {
		goto b
	}
	if h == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)+108))
	i = am
j:
	j = Fn25472(m, i<<2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if j != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
b:
	Fn26834(m, h)
	a = m.M
	a1 = m.ExcPending
	if a1 == 0 {
		m.G0 = b + 144
		return
	}
a:
	return
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aZ {
		goto b
	}
	ag = Fn25473(m, j, e<<2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if ag != 0 {
		goto l
	}
	p = j
m:
	switch l0 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
		goto b
	}
f:
	aX = Fn26714(m, b+76)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	e = c
	goto e
i:
	i = 0
	goto j
k:
	if i <= 0 {
		e = D
		goto e
	}
	F = 1
	k = 0
	c = D
q:
	ao = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	G = Fn26849(m, h, k, b+12, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aq <= 0 {
		goto r
	}
	Fn26696(m, b+76)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
s:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < av {
		goto f
	}
	q = b + 76
	r = 0
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	H = int32(*(*int16)(unsafe.Add(a, uint32(b)+80)))
	if H < r {
		goto t
	}
	l = H >> 5
u:
	n = 11
	I = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if I&1 != 0 {
		g = 255
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)+8))
	s = base.I32_extend16_s(I)
	if s < 0 {
		goto v
	}
	o = s >> 5
w:
	if r < o {
		goto x
	}
	t = o
y:
	J = o - t
	if l < J {
		goto z
	}
	K = J
A:
	L = 0
	if L <= l {
		goto B
	}
	f = L
C:
	ay = *(*int32)(unsafe.Add(a, uint32(q)+16))
	N = 23940576
	az = base.B2i32(f < n)
	u = base.B2i32(n < f) - az
	if f < n {
		goto D
	}
	v = n
E:
	if v <= 0 {
		g = u
		goto d
	}
	if s&2 != 0 {
		goto F
	}
	O = ay
G:
	P = t<<1 + O
	if P == N {
		g = u
		goto d
	}
	w = P
	Q = v + 1
	x = N
H:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if R == S {
		goto I
	}
	g = int32(uint32(R-S)>>15) | 1
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = 23940576
	if base.I32_extend8_s(g) == 0 {
		d = c
		goto c
	}
	if uint32(F) < uint32(l0-F) {
		goto g
	}
	aA = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24309316
	Fn25390(m, b+76, b+12, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aC {
		goto J
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if W&1 != 0 {
		goto K
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(b)+80)))
	if X&1 != 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Y = base.I32_extend16_s(W)
	if Y < 0 {
		goto L
	}
	y = Y >> 5
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	z = base.I32_extend16_s(X)
	if z < 0 {
		goto N
	}
	Z = z >> 5
O:
	if y != Z {
		goto h
	}
	aa = b + 12
	aK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if z&2 != 0 {
		goto P
	}
	ab = aK
Q:
	aL = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+4)))
	if aM&2 != 0 {
		goto R
	}
	ac = aL
S:
	aN = Fn28009(m, ac, ab, y<<1)
	a = m.M
	aO = Fn26714(m, b+12)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if base.B2i32(aN == 0) == 0 {
		d = c
		goto c
	}
T:
	if l0 != 2 {
		goto g
	}
	aQ = Fn24782(m, b+76, l1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aS {
		goto f
	}
	A = aQ
	B = 23940730
U:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if C == 0 {
		goto V
	}
	ae = 2
	if ad == C {
		A = A + ae
		B = B + ae
		goto U
	}
V:
	if C-ad == 0 {
		d = c
		goto c
	}
g:
	*(*int32)(unsafe.Add(a, uint32(j+c<<2))) = k
	d = c + 1
c:
	aV = Fn26714(m, b+76)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	af = k + 1
	if i != af {
		k = af
		c = d
		goto q
	}
	e = d
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = G
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn26706(m, b+76, 1, b+140, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	goto s
t:
	l = aw
	goto u
v:
	o = ax
	goto w
x:
	t = r
	goto y
z:
	K = l
	goto A
B:
	f = K
	goto C
D:
	v = f
	goto E
F:
	O = b + 82
	goto G
I:
	T = 2
	U = 1
	V = Q - U
	if U < V {
		w = w + T
		Q = V
		x = x + T
		goto H
	}
	g = u
	goto d
h:
	aT = Fn26714(m, b+12)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	d = c
	goto c
J:
	aD = Fn26714(m, b+12)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto f
K:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+80)))
	aG = Fn26714(m, b+12)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aF&1 != 0 {
		goto T
	}
	d = c
	goto c
L:
	y = aI
	goto M
N:
	Z = aJ
	goto O
P:
	ab = b + 82
	goto Q
R:
	ac = b + 18
	goto S
l:
	p = ag
	goto m
p:
	*(*int32)(unsafe.Add(a, _consts[174])) = e
	*(*int32)(unsafe.Add(a, _consts[175])) = p
	goto b
o:
	*(*int32)(unsafe.Add(a, _consts[176])) = e
	*(*int32)(unsafe.Add(a, _consts[177])) = p
	goto b
n:
	*(*int32)(unsafe.Add(a, _consts[178])) = e
	*(*int32)(unsafe.Add(a, _consts[179])) = p
	goto b
}
func Fn26248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var d, H, ab, ac, ad, ae, I, J, y, af, ag, ah, l, K, L, N int32
	var ai, aj, z, j, k, s, t, O, P, u, b, c, v, Q, R, S int32
	var A, B, T, p, q, U, g, V, h, C, ak, W, X, al, D, am int32
	var E, F, an, w, x, Y, e, n, ao, r, Z, i, f, G, aa, o int32
	_ = an
	d = 0
	if l0 == d {
		o = d
		goto b
	}
	H = l1 >> 10
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ab <= H {
		o = d
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = l0 + ae
	J = 3
	y = 1
	af = int32(*(*uint16)(unsafe.Add(a, uint32(I+H<<(uint(y)%32)))))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(I+int32(uint32(l1)>>(uint(J)%32))&126+af<<(uint(y)%32)))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l0+ad+ag<<(uint(J)%32)+l1&15<<(uint(y)%32)))))
	l = *(*int32)(unsafe.Add(a, uint32(l0+ac+ah<<2)))
	if l == 0 {
		o = d
		goto b
	}
	if uint32(l) <= 2031615 {
		goto f
	}
	if l&536870912 != 0 {
		o = d
		goto b
	}
	if base.B2i32(l7 == 0)&(base.B2i32(uint32(l) < 1073741824)&base.B2i32(uint32(l1-63744) < 4294960896))&base.B2i32(uint32(l1-1114112) < 4294836224) != 0 {
		o = d
		goto b
	}
	G = l
	aa = 2
g:
	if G == -2147483647 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = G
	o = aa
b:
	return o
a:
	if f != 0 {
		G = i
		aa = f
		goto g
	}
	return 0
i:
	if l8 != 0 {
		i = b
		f = c
		goto a
	}
	Z = j + k
	if 19 < Z {
		i = b
		f = c
		goto a
	}
	return -2 - Z
f:
	K = base.B2i32(l7 == 0)
	L = l1 - 63744
	N = l1 - 1114112
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = l
	j = d
	k = d
	s = d
	t = d
j:
	O = l0 + aj + z<<1
	P = l0 + ai + z<<2
	u = *(*int32)(unsafe.Add(a, uint32(P)))
	if u == 0 {
		b = s
		c = t
		goto d
	}
	if u&536870912 != 0 {
		b = s
		c = t
		goto d
	}
	if base.B2i32(uint32(u) < 1073741824)&(K&(base.B2i32(uint32(L) < 4294960896)&base.B2i32(uint32(N) < 4294836224))) != 0 {
		b = s
		c = t
		goto d
	}
	b = u
	c = j + k + 2
d:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if j < l3 {
		goto k
	}
	if l5 <= k {
		goto i
	}
	R = 1
	S = l4 + k<<(uint(R)%32)
	A = j
	B = k + R
l:
	T = 2
	p = O + T
	q = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	U = 0
	if uint32(v) < uint32(T) {
		e = U
		n = v
		goto c
	}
	g = U
	V = v
	h = v
m:
	if uint32(V) <= 4 {
		goto n
	}
	E = base.I32_div_s(g+h, int32(2))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(p+E<<1))))
	an = base.B2i32(uint32(q&65535) < uint32(F))
	if uint32(q&65535) < uint32(F) {
		goto o
	}
	w = h
p:
	if uint32(q&65535) < uint32(F) {
		goto q
	}
	x = E
r:
	Y = w - x
	if 1 < Y {
		g = x
		V = Y
		h = w
		goto m
	}
	e = x
	n = w
c:
	if n <= e {
		i = b
		f = c
		goto a
	}
	if e < 0 {
		i = b
		f = c
		goto a
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(p+e<<1))))
	if ao != q&65535 {
		i = b
		f = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(P+4+e<<2)))
	if uint32(r) < 16777216 {
		z = r
		j = A
		k = B
		s = b
		t = c
		goto j
	}
	if r&536870912 != 0 {
		i = b
		f = c
		goto a
	}
	if base.B2i32(uint32(r) < 1073741824)&base.B2i32(uint32(L) < 4294960896)&K&base.B2i32(uint32(N) < 4294836224) != 0 {
		i = b
		f = c
		goto a
	}
	i = r
	f = A + B + 2
	goto a
k:
	Q = 1
	S = l2 + j<<(uint(Q)%32)
	A = j + Q
	B = k
	goto l
n:
	C = q & 65535
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(p+g<<1))))
	if uint32(C) <= uint32(ak) {
		e = g
		n = h
		goto c
	}
	W = 1
	X = g + W
	al = int32(*(*uint16)(unsafe.Add(a, uint32(p+X<<(uint(W)%32)))))
	if uint32(C) <= uint32(al) {
		goto s
	}
	D = g + 2
	if h <= D {
		goto e
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(p+D<<1))))
	if uint32(am) < uint32(C) {
		goto e
	}
	e = D
	n = h
	goto c
s:
	e = X
	n = h
	goto c
e:
	e = g + 3
	n = h
	goto c
o:
	w = E
	goto p
q:
	x = g
	goto r
h:
	return 1
}
func Fn26265(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, f, c, e, g, d, h, n, o, p, q, r, i, s, J, t int32
	var u, K, v, j, L, w, x, N, O, y, P, Q, z, A, B, R int32
	var S, T, U, V, C, D, k, W, X, l, E, F, Y, G, H, Z int32
	var aa, ab, ac, b int32
	_ = J
	I = m.G0
	f = I - 16
	m.G0 = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(e) <= uint32(c) {
		goto d
	}
	g = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 31 < base.I32_extend8_s(d) {
		b = d
		goto a
	}
	h = d & 255
	if 25 < uint32(h) {
		goto c
	}
	if int32(1)<<(uint(h)%32)&33564161 != 0 {
		b = d
		goto a
	}
	if h != 15 {
		goto e
	}
	o = c + 2
	if uint32(e) < uint32(o) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	p = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	q = p & 255
	if p < 0 {
		goto g
	}
	r = q - 32
h:
	b = r
a:
	m.G0 = f + 16
	return b
b:
	b = 65535
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l1))) = 11
	goto b
c:
	if uint32(h) <= 32 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(V)+8))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+80)))
	k = *(*int32)(unsafe.Add(a, uint32(C+D<<2)))
	if 16 <= uint32(D) {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)+36))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab+d<<2))))
	b = ac
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c + 2
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	J = base.B2i32(i == 246)
	if i == 246 {
		goto l
	}
	t = i
m:
	if i == 246 {
		goto n
	}
	u = s
o:
	b = t&255<<8 | u&255
	goto a
e:
	if h != 20 {
		goto c
	}
	n = c + 3
	if uint32(n) <= uint32(e) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l1))) = 11
	goto b
g:
	r = q
	goto h
l:
	t = s
	goto m
n:
	u = 0
	goto o
i:
	if uint32(d&255) <= 19 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10
	b = 0
	goto a
r:
	if 16 <= uint32(d&255) {
		goto s
	}
	z = c + 2
	if uint32(e) < uint32(z) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	B = base.I32_extend8_s(A)
	if B < 0 {
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(f)+14)) = uint8(d)
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	U = Fn26355(m, T, f+14, 2)
	a = m.M
	b = U
	goto a
p:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(K)+8))
	j = *(*int32)(unsafe.Add(a, uint32(v+d<<2)))
	if j != 0 {
		goto r
	}
	goto q
s:
	if uint32(e) < uint32(c+3) {
		goto v
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if d == L {
		goto w
	}
	y = 2
	P = Fn26355(m, j, g, y)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q + y
	b = P
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l1))) = 11
	goto b
w:
	w = c + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	x = 1
	N = Fn26355(m, j, w, x)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O + x
	b = N
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l1))) = 11
	goto b
u:
	R = *(*int32)(unsafe.Add(a, uint32(j)+36))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R+A<<2))))
	b = S
	goto a
j:
	W = *(*int32)(unsafe.Add(a, uint32(k)+36))
	X = *(*int32)(unsafe.Add(a, uint32(W+base.I32_extend8_s(d)&255<<2)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if int32(uint32(X^-1)>>31) == 0 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(G) < uint32(l+1) {
		goto y
	}
	H = 1
	Z = Fn26355(m, k, l-H, 2)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa + H
	b = Z
	goto a
x:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if !(uint32(E) < uint32(l)) {
		F = 1
		Y = Fn26355(m, k, l-F, F)
		a = m.M
		b = Y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1))) = 11
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l1))) = 11
	goto b
}
func Fn26317(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, x, F, G, b, H, I, y, Z, aa, J, K, L, N, z int32
	var c, A, d, s, k, i, j, f, t, B, u, C, O, ab, ac, D int32
	var P, E, l, v, n, ad, w, g, e, h, Q, R, S, T, ae, U int32
	var V, W, af, X, Y, o, p, ag int32
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	I = int32(*(*int8)(unsafe.Add(a, uint32(b)+36)))
	if I <= q {
		goto d
	}
	if uint32(r) <= uint32(F) {
		goto d
	}
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(y)
	Z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	aa = *(*int32)(unsafe.Add(a, uint32(b)+48))
	J = q
	K = aa
	L = Z
	N = y
k:
	z = N
	c = F
	A = J
	d = K
	s = L
	k = G
	i = I
e:
	if z == 0 {
		goto l
	}
	g = c
	e = A
m:
	if uint32(x) <= uint32(e) {
		o = g
		p = e
		goto a
	}
	if uint32(r) <= uint32(g) {
		o = g
		p = e
		goto a
	}
	h = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= h {
		goto n
	}
	Q = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+37)) = uint8(h)
	R = 1
	if uint32((h+62)&Q) <= 50 {
		goto o
	}
	T = 0
p:
	z = 0
	c = g
	A = e
	d = T
	s = h & Q
	k = e + R
	i = R
	goto e
d:
	J = G
	K = q
	L = q
	N = 1
	goto k
a:
	if uint32(x) <= uint32(p) {
		goto c
	}
	if uint32(o) < uint32(r) {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ag {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	return
f:
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(Y)
	o = c
	p = X
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	X = B
	Y = t
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	X = n
	Y = l
	goto f
r:
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(af)
	*(*uint16)(unsafe.Add(a, uint32(b)+116)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	o = V
	p = n
	goto a
h:
	z = 1
	c = W
	A = n
	s = v
	goto e
s:
	ae = int32(uint32(w)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ae)
	U = w&1023 | -9216
	V = c + 2
	if uint32(r) <= uint32(V) {
		goto r
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(U)
	W = c + 4
	goto h
l:
	if d <= i {
		goto t
	}
	j = 0
	f = s
u:
	t = j + i
	B = j + k
	if uint32(x) <= uint32(B) {
		goto q
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(j+(b+i+37)))) = uint8(u)
	C = base.I32_extend8_s(u)
	O = 0
	if base.B2i32(base.B2i32(uint32(d) < 3) == O)&base.B2i32(uint32(t) < 2) == O {
		D = base.B2i32(C < -64)
		goto i
	}
	if d == 3 {
		goto v
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>4))+uint32(_consts[180]))))
	D = ac & (int32(1) << (uint(f&7) % 32))
i:
	if D == 0 {
		goto w
	}
x:
	P = f<<6 + u
	E = j + 1
	if i-d+E != 0 {
		j = E
		f = P
		goto u
	}
	l = d
	v = P
	n = E + k
j:
	if d != l {
		goto g
	}
	if base.B2i32(H == 24294588)&base.B2i32(3 < l) != 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[181])))
	w = v - ad
	if 65535 < uint32(w) {
		goto s
	}
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(w)
	W = c + 2
	goto h
t:
	l = i
	v = s
	n = k
	goto j
b:
	l = t
	v = f
	n = j + k
	goto j
v:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f&15)+uint32(_consts[182]))))
	D = ab & (int32(1) << (uint(int32(uint32(C&224)>>5)) % 32))
	goto i
w:
	if H != 24294588 {
		goto b
	}
	if t-1 != 0 {
		goto b
	}
	if f != 237 {
		goto b
	}
	if -65 < C {
		goto b
	}
	goto x
n:
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(h)
	g = g + 2
	e = e + 1
	goto m
o:
	if 4294967279 < uint32(h) {
		goto y
	}
	S = 2
z:
	T = base.B2i32(4294967263 < uint32(h)) + S
	goto p
y:
	S = 3
	goto z
}
func Fn26416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var r, F, d, s, n, t, h, G, o, H, I, f, J, i, K, L int32
	var N, O, P, j, Q, R, S, T, U, p, k, V, W, g, X, l int32
	var e, Y, Z, aa, ab, ac, ad, ae, u, af, ag, b, ah, ai, v, aj int32
	var ak, w, al, am, x, an, ao, y, ap, aq, z, ar, as, A, at, au int32
	var B, av, aw, C, ax, ay, D, az, aA, E, aB, aC, aD, aE, aF, aG int32
	var aH, c int32
	var q, aI, aJ, aK int64
	r = 0
	F = m.G0
	d = F - 32
	m.G0 = d
	if l0 != 0 {
		goto j
	}
	s = -1
k:
	n = s
	t = r
h:
	h = Fn26419(m, l2, n, l7)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l7)))
	if h == 0 {
		p = o
		goto e
	}
	if 0 < o {
		p = o
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	f = m.T0[I].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, l1, d+4, l7)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	i = 0
	K = *(*int32)(unsafe.Add(a, uint32(l8)))
	if i < K {
		c = i
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if L != 218 {
		goto g
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if N != 39 {
		goto g
	}
	if l5 != 0 {
		goto l
	}
m:
	j = Fn26422(m, l8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < R {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f
	if j == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = S
	c = j
c:
	m.G0 = d + 32
	return c
j:
	s = r
	goto k
n:
	aH = *(*int32)(unsafe.Add(a, _consts[183]))
	Fn27846(m, aH)
	a = m.M
	c = k
	goto c
a:
	return 0
e:
	if p == 7 {
		goto o
	}
	k = 0
	if l0 == k {
		c = k
		goto c
	}
	if h != 0 {
		goto p
	}
	if t != 0 {
		c = k
		goto c
	}
	Fn26561(m, 25709784)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[184]))
	if W == 0 {
		goto q
	}
r:
	ab = Fn26412(m, l7)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < ad {
		goto d
	}
	Fn26561(m, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	u = Fn26443(m, ab, 8719953)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, _consts[185]))
	Fn27846(m, ag)
	a = m.M
	if u == 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if b == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < ah {
		goto d
	}
	Fn26561(m, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[186]))
	if v != 0 {
		goto s
	}
t:
	w = *(*int32)(unsafe.Add(a, _consts[187]))
	if w != 0 {
		goto u
	}
v:
	x = *(*int32)(unsafe.Add(a, _consts[188]))
	if x != 0 {
		goto w
	}
x:
	y = *(*int32)(unsafe.Add(a, _consts[189]))
	if y != 0 {
		goto y
	}
z:
	z = *(*int32)(unsafe.Add(a, _consts[190]))
	if z != 0 {
		goto A
	}
B:
	A = *(*int32)(unsafe.Add(a, _consts[191]))
	if A != 0 {
		goto C
	}
D:
	B = *(*int32)(unsafe.Add(a, _consts[192]))
	if B != 0 {
		goto E
	}
F:
	C = *(*int32)(unsafe.Add(a, _consts[193]))
	if C != 0 {
		goto G
	}
H:
	D = *(*int32)(unsafe.Add(a, _consts[194]))
	if D != 0 {
		goto I
	}
J:
	E = *(*int32)(unsafe.Add(a, _consts[195]))
	if E != 0 {
		goto K
	}
i:
	aD = *(*int32)(unsafe.Add(a, _consts[185]))
	Fn27846(m, aD)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, _consts[183]))
	Fn27846(m, aE)
	a = m.M
	c = 0
	goto c
f:
	U = *(*int32)(unsafe.Add(a, uint32(l7)))
	p = U
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 3
	T = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < T {
		c = i
		goto c
	}
	goto f
l:
	O = m.T0[l5].(func(*base.Module, int32, int32, int32, int32) int32)(m, l6, l3, l4, f+4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto g
	}
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 7
	c = 0
	goto c
p:
	n = n + 1
	goto h
q:
	g = Fn26419(m, 8719953, -1, l7)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = d + 4
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l))) = q
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = -1
	if g != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, _consts[184])) = 1
	goto r
L:
	e = d + 4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	aI = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aK
	Z = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Z
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	Fn26410(m, d+4, l7)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto M
d:
	goto n
b:
	aF = *(*int32)(unsafe.Add(a, _consts[185]))
	Fn27846(m, aF)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, _consts[183]))
	Fn27846(m, aG)
	a = m.M
	t = 1
	goto h
s:
	aj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aj == ak {
		goto b
	}
	goto t
u:
	al = *(*int32)(unsafe.Add(a, uint32(w)+4))
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if al == am {
		goto b
	}
	goto v
w:
	an = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if an == ao {
		goto b
	}
	goto x
y:
	ap = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ap == aq {
		goto b
	}
	goto z
A:
	ar = *(*int32)(unsafe.Add(a, uint32(z)+4))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ar == as {
		goto b
	}
	goto B
C:
	at = *(*int32)(unsafe.Add(a, uint32(A)+4))
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if at == au {
		goto b
	}
	goto D
E:
	av = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if av == aw {
		goto b
	}
	goto F
G:
	ax = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ax == ay {
		goto b
	}
	goto H
I:
	az = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if az == aA {
		goto b
	}
	goto J
K:
	aB = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aB == aC {
		goto b
	}
	goto i
	goto i
}
func Fn26536(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, P, b, Q, R, o, p, q, x, S, y, T, z, U, V, W int32
	var A, f, B, X, Y, C, g, D, Z, E, aa, ab, ac, h, ad, r int32
	var i, j, F, ae, af, ag, s, G, e, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, c, ar, H, as, at, au, t, k, I, av, aw, J, K int32
	var ax, L, ay, az, aA, u, l, N, aB, aC, v, O, n, d int32
	w = 0
	if l2 < w {
		goto n
	}
	b = l2
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch Q + 1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto d
	case 4, 5:
		goto b
	default:
		n = w
	case 7:
		goto s
	}
e:
	return n
n:
	P = Fn28022(m, l1)
	a = m.M
	b = P
	goto o
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	return 1
f:
	d = -1
	goto a
s:
	if b < 0 {
		goto t
	}
	L = b
u:
	if L != 2 {
		goto h
	}
	ay = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(uint32((ay&223-65)&255) < 26) == 0 {
		goto h
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((az-48)&255) < 10 {
		goto f
	}
h:
	if b < 0 {
		goto v
	}
	u = b
w:
	if 5 < uint32(u-3) {
		goto x
	}
	l = l1
	N = u
y:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if uint32((aB&223-65)&255) < 26 {
		goto i
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32((aC-48)&255) <= 9 {
		goto i
	}
	return 0
p:
	if b < 0 {
		goto z
	}
	t = b
A:
	if 5 < uint32(t-3) {
		goto B
	}
	k = l1
	I = t
C:
	av = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if uint32((av&223-65)&255) < 26 {
		goto j
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if uint32((aw-48)&255) <= 9 {
		goto j
	}
	return 0
b:
	if 0 <= b {
		r = b
		i = b
		goto k
	}
	h = Fn28022(m, l1)
	a = m.M
	if 0 <= h {
		goto D
	}
	ad = Fn28022(m, l1)
	a = m.M
	r = h
	i = ad
k:
	if 3 < uint32(i-5) {
		goto l
	}
	j = l1
	F = i
E:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	af = Fn25475(m, ae)
	a = m.M
	if af == 0 {
		goto F
	}
G:
	s = 1
	G = F - s
	if G != 0 {
		j = j + s
		F = G
		goto E
	}
	c = s
c:
	if c != 0 {
		d = 4
		goto a
	}
	if b < 0 {
		goto H
	}
	H = b
I:
	if H != 2 {
		goto J
	}
	as = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(uint32((as&223-65)&255) < 26) == 0 {
		goto K
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((at-48)&255) < 10 {
		goto f
	}
	n = 0
	goto e
d:
	if b < 0 {
		goto L
	}
	C = b
M:
	switch C - 2 {
	case 0:
		goto N
	case 1:
		goto O
	default:
		goto b
	}
r:
	if b < 0 {
		goto P
	}
	A = b
Q:
	if A != 4 {
		goto d
	}
	f = 0
R:
	B = int32(*(*int8)(unsafe.Add(a, uint32(l1+f))))
	X = base.B2i32(uint32((B&223-65)&255) < 26)
	if uint32((B&223-65)&255) < 26 {
		goto S
	}
T:
	if X == 0 {
		goto d
	}
	d = 2
	goto a
q:
	if b < 0 {
		goto U
	}
	o = b
V:
	if 6 < uint32(o-2) {
		goto g
	}
	p = o - 1
	q = l1
W:
	x = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	S = base.B2i32(uint32((x&223-65)&255) < 26)
	if uint32((x&223-65)&255) < 26 {
		goto X
	}
Y:
	if S == 0 {
		goto g
	}
	if b == 4 {
		goto g
	}
	d = 1
	goto a
U:
	R = Fn28022(m, l1)
	a = m.M
	o = R
	goto V
g:
	if b < 0 {
		goto Z
	}
	z = b
aa:
	if z != 2 {
		goto ab
	}
	U = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(uint32((U&223-65)&255) < 26) == 0 {
		goto ac
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if 10 <= uint32((V-48)&255) {
		n = 0
		goto e
	}
	goto f
X:
	y = 1
	if p != 0 {
		p = p - y
		q = q + y
		goto W
	}
	goto Y
Z:
	T = Fn28022(m, l1)
	a = m.M
	z = T
	goto aa
ab:
	return 0
ac:
	return 0
P:
	W = Fn28022(m, l1)
	a = m.M
	A = W
	goto Q
S:
	if f != 3 {
		f = f + 1
		goto R
	}
	goto T
O:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 9 < uint32((aa-48)&255) {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if 9 < uint32((ab-48)&255) {
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if 10 <= uint32((ac-48)&255) {
		goto b
	}
	d = 3
	goto a
N:
	g = 0
ad:
	D = int32(*(*int8)(unsafe.Add(a, uint32(l1+g))))
	Z = base.B2i32(uint32((D&223-65)&255) < 26)
	if uint32((D&223-65)&255) < 26 {
		goto ae
	}
af:
	if Z == 0 {
		goto b
	}
	d = 3
	goto a
L:
	Y = Fn28022(m, l1)
	a = m.M
	C = Y
	goto M
ae:
	E = 1
	if g != E {
		g = g + E
		goto ad
	}
	goto af
l:
	e = 0
	if r != 4 {
		c = e
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 9 < uint32((ah-48)&255) {
		c = e
		goto c
	}
	ai = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	aj = Fn25475(m, ai)
	a = m.M
	if aj == 0 {
		goto ag
	}
ah:
	al = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
	am = Fn25475(m, al)
	a = m.M
	if am == 0 {
		goto ai
	}
aj:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(l1)+3)))
	ap = Fn25475(m, ao)
	a = m.M
	if ap == 0 {
		goto ak
	}
al:
	c = 1
	goto c
D:
	r = h
	i = h
	goto k
F:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 9 < uint32((ag-48)&255) {
		goto l
	}
	goto G
ag:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if 9 < uint32((ak-48)&255) {
		c = e
		goto c
	}
	goto ah
ai:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if 9 < uint32((an-48)&255) {
		c = e
		goto c
	}
	goto aj
ak:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if 9 < uint32((aq-48)&255) {
		c = e
		goto c
	}
	goto al
H:
	ar = Fn28022(m, l1)
	a = m.M
	H = ar
	goto I
J:
	return 0
K:
	return 0
z:
	au = Fn28022(m, l1)
	a = m.M
	t = au
	goto A
B:
	return 0
am:
	d = 6
	goto a
j:
	J = 1
	K = I - J
	if K != 0 {
		k = k + J
		I = K
		goto C
	}
	goto am
t:
	ax = Fn28022(m, l1)
	a = m.M
	L = ax
	goto u
v:
	aA = Fn28022(m, l1)
	a = m.M
	u = aA
	goto w
x:
	return 0
m:
	n = v
	goto e
i:
	v = 1
	O = N - v
	if O != 0 {
		l = l + v
		N = O
		goto y
	}
	goto m
	goto m
}
func Fn26590(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, y, k, c, z, af, h, f, r, l, A, ag, B, s, d, C int32
	var ah, D, E, ai, F, aj, G, ak, H, t, n, I, al, J, K, u int32
	var i, am, L, an, N, ao, O, ap, P, v, o, Q, p, w, j, aq int32
	var R, ar, S, as, T, at, U, g, V, W, e, X, au, Y, Z, av int32
	var aa, aw, ab, ax, x, ac, q, ad, ay, ae int32
	b = l1 & 63
	y = 1
	k = l1 >> 6
	c = y << (uint(k) % 32)
	if l2 == l1+y {
		goto b
	}
	h = l2 & 63
	f = l2 >> 6
	if f == k {
		goto c
	}
	if b != 0 {
		goto d
	}
	v = k
e:
	if v < f {
		goto f
	}
g:
	if h == 0 {
		goto a
	}
	if f == 32 {
		goto h
	}
	g = int32(1) << (uint(f) % 32)
i:
	V = l2 & 3
	W = 0
	if 4 <= uint32(h) {
		goto j
	}
	ac = W
k:
	q = l0 + ac<<2
	ad = V
l:
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ay | g
	ae = ad - 1
	if ae != 0 {
		q = q + 4
		ad = ae
		goto l
	}
a:
	return
b:
	z = l0 + b<<2
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = int32(int64(af) | int64(c))
	return
c:
	if uint32(h) <= uint32(b) {
		goto a
	}
	r = (l2 - l1) & 3
	if r != 0 {
		goto m
	}
	s = b
n:
	if 4294967292 < uint32(b-h) {
		goto a
	}
	d = l0 + s<<2
	C = h - s
o:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = int32(int64(ah) | int64(c))
	D = 4
	E = d + D
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = int32(int64(ai) | int64(c))
	F = d + 8
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = int32(int64(aj) | int64(c))
	G = d + 12
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = int32(int64(ak) | int64(c))
	H = C - D
	if H != 0 {
		d = d + 16
		C = H
		goto o
	}
	goto a
m:
	l = l0 + b<<2
	A = r
p:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = int32(int64(ag) | int64(c))
	B = A - 1
	if B != 0 {
		l = l + 4
		A = B
		goto p
	}
	s = b + r
	goto n
d:
	t = (0 - l1) & 3
	if t != 0 {
		goto q
	}
	K = b
r:
	if 3 <= uint32(b^63) {
		goto s
	}
t:
	v = k + 1
	goto e
q:
	n = l0 + b<<2
	I = t
u:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = int32(int64(al) | int64(c))
	J = I - 1
	if J != 0 {
		n = n + 4
		I = J
		goto u
	}
	K = b + t
	goto r
s:
	u = K << 2
v:
	i = l0 + u
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = int32(int64(am) | int64(c))
	L = i + 4
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = int32(int64(an) | int64(c))
	N = i + 8
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = int32(int64(ao) | int64(c))
	O = i + 12
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = int32(int64(ap) | int64(c))
	P = u + 16
	if P != 256 {
		u = P
		goto v
	}
	goto t
f:
	o = -1
	if 32 <= f {
		goto w
	}
	Q = int32(int64(o<<(uint(f)%32)) ^ int64(o))
x:
	p = o << (uint(v) % 32) & Q
	w = 0
y:
	j = l0 + w
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aq | p
	R = j + 4
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ar | p
	S = j + 8
	as = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = as | p
	T = j + 12
	at = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = at | p
	U = w + 16
	if U != 256 {
		w = U
		goto y
	}
	goto g
w:
	Q = o
	goto x
h:
	g = -2147483648
	goto i
j:
	e = l0
	X = W
z:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = au | g
	Y = 4
	Z = e + Y
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = av | g
	aa = e + 8
	aw = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aw | g
	ab = e + 12
	ax = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ax | g
	x = X + Y
	if l2&60 != x {
		e = e + 16
		X = x
		goto z
	}
	if V == 0 {
		goto a
	}
	ac = x
	goto k
}
func Fn26667(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, W, c, X, Y, D, E, j, Z, b, aa, ab, ac, ad, ae, F int32
	var af, d, ag, ah, r, s, k, G, t, ai, aj, ak, al, am, an, l int32
	var H, I, ao, J, ap, aq, ar, as, at, K, au, av, u, e, v, aw int32
	var L, ax, ay, N, w, n, az, aA, O, aB, P, x, f, o, aC, aD int32
	var Q, aE, aF, p, q, R, aG, aH, aI, aJ, y, z, S, T, aK, aL int32
	var aM, g, h, U, V, aN, A, B int32
	var C int64
	_, _, _, _, _ = ah, au, aE, aG, aI
	i = 0
	W = m.G0
	c = W - 32
	m.G0 = c
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i < X {
		A = i
		B = c
		goto d
	}
	if 76 <= uint32(l0) {
		goto i
	}
	Fn26561(m, 25711196)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	D = l0 << 2
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[196])))
	if E == 0 {
		goto j
	}
	U = E
	V = c
k:
	aN = *(*int32)(unsafe.Add(a, _consts[197]))
	Fn27846(m, aN)
	a = m.M
	A = U
	B = V
d:
	m.G0 = B + 32
	return A
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	A = i
	B = c
	goto d
a:
	return 0
j:
	j = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j < Z {
		g = j
		h = c
		goto b
	}
	b = Fn25472(m, 152)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if b == 0 {
		goto l
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309032
	if 6 < uint32(l0-65) {
		goto m
	}
	ac = Fn26658(m, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ae {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 18101
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 18102
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 18103
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	F = c + 8
	af = m.G0
	d = af - 112
	m.G0 = d
	if uint32(l0-72) < 4294967289 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ag {
		goto c
	}
	ah = base.B2i32(l0 == 71)
	if l0 == 71 {
		goto o
	}
	r = l0
p:
	if l0 == 71 {
		goto q
	}
	s = l0
r:
	if uint32(s) < uint32(r) {
		goto c
	}
	k = r
s:
	G = *(*int32)(unsafe.Add(a, uint32(ac-252+k<<2)))
	if G != 0 {
		goto t
	}
u:
	if k != s {
		k = k + 1
		goto s
	}
c:
	m.G0 = d + 112
	K = l0 - 65
	switch K {
	case 0, 6:
		u = b
		goto v
	default:
	}
	au = Fn26648(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	u = 0
v:
	switch K {
	case 0, 6:
		e = u
		goto e
	default:
		y = b
		z = u
	}
w:
	if z == 0 {
		g = y
		h = c
		goto b
	}
	S = z
	T = y
x:
	aK = Fn26607(m, S)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn24939(m, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	g = T
	h = c
b:
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[196]))) = g
	U = g
	V = h
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	g = j
	h = c
	goto b
e:
	v = Fn26661(m, l0, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	L = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	if L < ax {
		y = L
		z = e
		goto w
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)+16))
	N = base.I32_div_s(ay, int32(2))
	if N <= 0 {
		goto f
	}
	w = -1
	n = i
y:
	az = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(az+n<<3+4)))
	O = aA - 1
	aB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	P = *(*int32)(unsafe.Add(a, uint32(aB+n<<3)))
	if P <= O {
		goto z
	}
	q = w
A:
	R = n + 1
	if R != N {
		w = q
		n = R
		goto y
	}
	if q < 0 {
		goto f
	}
	aG = Fn26597(m, e, q, 1114111)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
f:
	aI = Fn26648(m, e)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	g = e
	h = c
	goto b
m:
	e = b
	goto e
n:
	S = b
	T = j
	goto x
o:
	r = 65
	goto p
q:
	s = 70
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	t = Fn26159(m, d+12, d+8, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aj
	ak = Fn26161(m, t, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto g
	}
B:
	Fn26160(m, t)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto u
g:
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	an = *(*int32)(unsafe.Add(a, uint32(d)+52))
	l = int32(*(*int16)(unsafe.Add(a, uint32(d)+40)))
	if l&2 != 0 {
		goto C
	}
	H = an
D:
	if l&17 != 0 {
		goto E
	}
	I = H
F:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if l < 0 {
		goto G
	}
	J = l >> 5
H:
	ap = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.T0[ap].(func(*base.Module, int32, int32, int32))(m, am, I, J)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn26161(m, t, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto g
	}
	goto B
C:
	H = d + 42
	goto D
E:
	I = 0
	goto F
G:
	J = ao
	goto H
z:
	x = P - 1
	f = w
I:
	o = x + 1
	aC = Fn26776(m, o, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto J
	}
	if f < 0 {
		p = f
		goto h
	}
	aE = Fn26597(m, e, f, x)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	p = -1
h:
	if o != O {
		x = o
		f = p
		goto I
	}
	q = p
	goto A
J:
	if f < 0 {
		goto K
	}
	Q = f
L:
	p = Q
	goto h
K:
	Q = o
	goto L
}
func Fn27479(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, ah, ai, aj, ak, al, am, an, ao, g, c, h, d, i, b, j int64
	var e, ap, k, l, n, o, f, p, aq, q, r, ar, s, t, u, v int64
	var w, x, y, z, as, at, A, B, C, D, au, E, F, av, aw, G int64
	var H, ax, ay int64
	var I, J, K, L, N, O, P int32
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(l1+31))))
	R = int64(*(*uint8)(unsafe.Add(a, uint32(l1+30))))
	S = int64(*(*uint8)(unsafe.Add(a, uint32(l1+29))))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(l1+6))))
	U = int64(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	I = 4
	V = int64(*(*uint8)(unsafe.Add(a, uint32(l1+I))))
	W = int64(*(*uint8)(unsafe.Add(a, uint32(l1+9))))
	J = 8
	X = int64(*(*uint8)(unsafe.Add(a, uint32(l1+J))))
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(l1+7))))
	K = 12
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(l1+K))))
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(l1+11))))
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(l1+10))))
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(l1+15))))
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(l1+14))))
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(l1+13))))
	L = 28
	af = int64(*(*uint8)(unsafe.Add(a, uint32(l1+L))))
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(l1+27))))
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(l1+26))))
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(l1+25))))
	N = 24
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(l1+N))))
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(l1+23))))
	al = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	am = int64(*(*uint8)(unsafe.Add(a, uint32(l1+21))))
	O = 20
	an = int64(*(*uint8)(unsafe.Add(a, uint32(l1+O))))
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(l1+22))))
	P = 16
	g = int64(*(*uint32)(unsafe.Add(a, uint32(l1+P))))
	c = 16777216
	h = g + c
	d = 25
	i = am<<15 | an<<7 | ao<<23 + int64(uint64(h)>>(uint(d)%64))
	b = 33554432
	j = i + b
	e = 4227858432
	ap = i - j&e
	*(*uint32)(unsafe.Add(a, uint32(l0+N))) = uint32(ap)
	k = 13
	l = 5
	n = 21
	o = aj<<(uint(k)%64) | ak<<(uint(l)%64) | ai<<(uint(n)%64)
	f = 26
	p = o + c
	aq = o + int64(uint64(j)>>(uint(f)%64)) - p&1040187392
	*(*uint32)(unsafe.Add(a, uint32(l0+L))) = uint32(aq)
	q = ag<<12 | ah<<4 | af<<20 + int64(uint64(p)>>(uint(d)%64))
	r = q + b
	ar = q - r&e
	*(*uint32)(unsafe.Add(a, uint32(l0+32))) = uint32(ar)
	s = 10
	t = 2
	u = 18
	v = 19
	w = aa<<11 | ab<<3 | Z<<(uint(v)%64)
	x = w + c
	y = ad<<(uint(s)%64) | ae<<(uint(t)%64) | ac<<(uint(u)%64) + int64(uint64(x)>>(uint(d)%64))
	z = y + b
	as = g - h&4261412864 + int64(uint64(z)>>(uint(f)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0+O))) = uint32(as)
	at = y - z&e
	*(*uint32)(unsafe.Add(a, uint32(l0+P))) = uint32(at)
	A = U<<14 | V<<6 | T<<22
	B = A + c
	C = X<<(uint(k)%64) | Y<<(uint(l)%64) | W<<(uint(n)%64) + int64(uint64(B)>>(uint(d)%64))
	D = C + b
	au = C - D&e
	*(*uint32)(unsafe.Add(a, uint32(l0+J))) = uint32(au)
	E = Q<<(uint(u)%64)&33292288 | (R<<(uint(s)%64) | S<<(uint(t)%64))
	F = E + c
	av = E + int64(uint64(r)>>(uint(f)%64)) - F&b
	*(*uint32)(unsafe.Add(a, uint32(l0+36))) = uint32(av)
	aw = int64(uint64(D)>>(uint(f)%64)) + w - x&234881024
	*(*uint32)(unsafe.Add(a, uint32(l0+K))) = uint32(aw)
	G = al + int64(uint64(F)>>(uint(d)%64))*v
	H = G + b
	ax = A - B&2113929216 + int64(uint64(H)>>(uint(f)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0+I))) = uint32(ax)
	ay = G - H&e
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(ay)
	return
}
