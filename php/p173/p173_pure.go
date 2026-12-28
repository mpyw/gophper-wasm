//go:build !arm64 && !amd64

package p173

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p172"
	"unsafe"
)

func Fn103(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, V, W, b, X, h, Y, q, i, o, Z, r, aa, ab, s, j int32
	var t, ac, f, g, u, ad, p, v, w, ae, x, af, y, z, A, k int32
	var B, l, C, D, E, F, G, H, c, d, I, J, K, L, N, O int32
	var P, Q, ag, ah, ai, aj, ak, R, al, am, S, an, ao, T, ap, aq int32
	var U, ar, as int32
	var n, at, au, av, aw, ax, ay, az, aA, aB, aC int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(e)+24))
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b = Fn9485(m, (V-int32(uint32(W^-1)>>30)&1)<<4+80)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	h = b + 32
	Fn11593(m, h, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = q
	i = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if i == q {
		goto b
	}
	o = b + 64
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if Z&2 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if r == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+r)))
	s = ab
d:
	j = *(*int32)(unsafe.Add(a, uint32(s)))
	t = j + i<<4
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ac != 1 {
		goto e
	}
	A = i & 3
	if A != 0 {
		goto f
	}
	G = o
	H = j
g:
	if uint32((i-1)&268435455) < 3 {
		goto b
	}
	c = G
	d = H
h:
	av = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aw
	I = 24
	ax = *(*int64)(unsafe.Add(a, uint32(d+I)))
	*(*int64)(unsafe.Add(a, uint32(c+I))) = ax
	J = 16
	ay = *(*int64)(unsafe.Add(a, uint32(d+J)))
	*(*int64)(unsafe.Add(a, uint32(c+J))) = ay
	K = 40
	az = *(*int64)(unsafe.Add(a, uint32(d+K)))
	*(*int64)(unsafe.Add(a, uint32(c+K))) = az
	L = 32
	aA = *(*int64)(unsafe.Add(a, uint32(d+L)))
	*(*int64)(unsafe.Add(a, uint32(c+L))) = aA
	N = 48
	aB = *(*int64)(unsafe.Add(a, uint32(d+N)))
	*(*int64)(unsafe.Add(a, uint32(c+N))) = aB
	O = 56
	aC = *(*int64)(unsafe.Add(a, uint32(d+O)))
	*(*int64)(unsafe.Add(a, uint32(c+O))) = aC
	P = -64
	Q = d - P
	if Q != t {
		c = c - P
		d = Q
		goto h
	}
b:
	Fn11599(m, h, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0-8))))
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l0-7))))
	*(*uint16)(unsafe.Add(a, uint32(b)+25)) = uint16(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	R = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	if R != 0 {
		goto i
	}
j:
	S = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	if S != 0 {
		goto k
	}
l:
	T = *(*int32)(unsafe.Add(a, uint32(l0-20)))
	if T != 0 {
		goto m
	}
n:
	U = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	if U != 0 {
		goto o
	}
p:
	return h
a:
	return 0
c:
	s = e + 32
	goto d
e:
	f = o
	g = j
q:
	u = 4
	ad = *(*int32)(unsafe.Add(a, uint32(g+u)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	v = 8
	w = *(*int32)(unsafe.Add(a, uint32(g+v)))
	*(*int32)(unsafe.Add(a, uint32(f+v))) = w
	*(*int32)(unsafe.Add(a, uint32(f+u))) = ad
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if w&65280 != 0 {
		goto r
	}
s:
	x = 12
	af = *(*int32)(unsafe.Add(a, uint32(g+x)))
	*(*int32)(unsafe.Add(a, uint32(f+x))) = af
	y = 16
	z = g + y
	if z != t {
		f = f + y
		g = z
		goto q
	}
	goto b
r:
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ae + 1
	goto s
f:
	k = o
	B = A
	l = j
t:
	at = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(k))) = au
	C = 16
	D = k + C
	E = l + C
	F = B - 1
	if F != 0 {
		k = D
		B = F
		l = E
		goto t
	}
	G = D
	H = E
	goto g
i:
	al = Fn322(m, R)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	goto j
k:
	an = Fn322(m, S)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	goto l
m:
	ap = Fn322(m, T)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	goto n
o:
	ar = Fn325(m, U)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar
	goto p
}
func Fn193(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, r, b, g, s, h, t, d, u, i, j, v, w, k, l, n int32
	var o, x, y, c, z, A, p, q, B, C, e, D int32
	f = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	g = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != g {
		goto d
	}
	d = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 4 {
		goto e
	}
	j = 1
	v = Fn9548(m, d, b+12, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto f
	}
	k = d
	l = 9
	n = j
g:
	o = 0
	Fn9525(m, l, n, o, o, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	if 1000000 <= uint32(c) {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p-8)))
	if q == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = base.I64_extend_i32_u(c)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = D + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto b
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = y
	goto c
d:
	h = 1
	Fn9524(m, h, h)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		k = f
		l = g
		n = f
		goto g
	}
a:
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = i
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn9536(m, z, 1, 8682736, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
i:
	B = *(*int32)(unsafe.Add(a, uint32(p)+16))
	Fn146(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn197(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, r, b, j, s, k, t, c, u, l, n, v, o, d, p, w int32
	var x, f, g, h, i, y, q, z, A, B, C, D, E, F, G, H int32
	var I, J int32
	_ = A
	e = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	j = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != j {
		goto e
	}
	c = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u != 6 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != 0 {
		d = o
		goto c
	}
	q = 0
g:
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = Fn9569(m, l1, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = Fn198(m, C-24, q, b+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	Fn8924(m, 0, 2, 8580213, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn11796(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.G0 = b + 16
	return
b:
	Fn9525(m, g, i, 0, h, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
e:
	k = 1
	Fn9524(m, k, k)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		f = e
		g = j
		h = e
		i = e
		goto b
	}
a:
	return
c:
	p = 16
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = Fn27955(m, d+p)
	a = m.M
	if w == x {
		q = d
		goto g
	}
	f = c
	g = 9
	h = p
	i = 1
	goto b
f:
	l = 1
	n = Fn9542(m, c, l)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if n != 0 {
		d = n
		goto c
	}
	f = c
	g = 9
	h = 16
	i = l
	goto b
}
func Fn297(m *base.Module, l0 int32, l1 int64) int64 {
	a := m.M
	var e, g, v, c, h, i, w, b, j, k, l, n, x, f, d, o int32
	var y, p, q int32
	var r, s, t, u int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	v = Fn27941(m, 8631343, g, 5)
	a = m.M
	if v == 0 {
		c = e + 1
		for {
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			h = int32(*(*int8)(unsafe.Add(a, uint32(c))))
			i = c + 1
			w = Fn27941(m, 8631343, h, 5)
			a = m.M
			if w == 0 {
				c = i
				continue
			}
			break
			break
		}
		b = i - 1
		j = h
	} else {
		b = e
		j = g
	}
	if (j|32)&255 == 97 {
		if l1 == 12 {
			r = -12
		} else {
			r = 0
		}
		u = r
	} else {
		s = 12
		if l1 != s {
			t = s
		} else {
			t = 0
		}
		u = t
	}
	k = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if l == 46 {
		n = b + 2
		*(*int32)(unsafe.Add(a, uint32(l0))) = n
		x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
		f = x
		d = n
	} else {
		f = l
		d = k
	}
	if (f|32)&255 != 109 {
		p = d
		q = f
	} else {
		o = d + 1
		*(*int32)(unsafe.Add(a, uint32(l0))) = o
		y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
		p = o
		q = y
	}
	if q&255 == 46 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = p + 1
	} else {
	}
	return u
}
func Fn315(m *base.Module, l0 int32, l1 int64, l2 int32) {
	a := m.M
	var U, aS, aT, s, V, t, W, X, Y, l, u, v, aU, aV, aW, Z int64
	var aX, aY, w, aa, aZ, a0, x, ab, y, ac, ad, ae, n, z, a1, a2 int64
	var A, a3, a4, a5, a6 int64
	var af, e, ag, ah, b, c, h, a7, ai, a8, a9, i, B, ba, aj, bb int32
	var ak, bc, bd, be, al, C, am, D, o, E, bf, an, ao, F, ap, aq int32
	var G, H, ar, as, at, au, f, av, bg, p, bh, aw, bi, bj, I, ax int32
	var ay, J, bk, az, d, j, bl, aA, bm, bn, k, K, bo, aB, bp, aC int32
	var bq, br, bs, aD, L, aE, N, q, O, bt, aF, aG, P, aH, aI, Q int32
	var R, aJ, aK, aL, aM, g, aN, bu, r, bv, aO, bw, bx, S, aP, aQ int32
	var T, by, aR int32
	U = 0
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = l2 + af<<3
	ag = e + 56
	ah = e + 8
	b = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	c = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if l1&3 != U {
		h = 0
		goto c
	}
	aS = base.I64_rem_s(l1, int64(100))
	if aS != 0 {
		h = 1
		goto c
	}
	aT = base.I64_rem_s(l1, int64(400))
	h = base.B2i32(aT == 0)
c:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	switch a7 - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
		l = U
	}
a:
	u = l
d:
	v = l1 - 1
	aU = base.I64_div_s(v, int64(4))
	aV = base.I64_div_s(v, int64(-100))
	aW = base.I64_div_s(v, int64(400))
	Z = (l1*365+aU+aV+aW)*86400 - 62167132800
	aX = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	w = u + Z + aX - aY
	d = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aa = 0
	if l1&3 != aa {
		j = 0
		goto e
	}
	aZ = base.I64_rem_s(l1, int64(100))
	if aZ != 0 {
		j = 1
		goto e
	}
	a0 = base.I64_rem_s(l1, int64(400))
	j = base.B2i32(a0 == 0)
e:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bl - 1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
		n = aa
	}
b:
	z = n
f:
	a1 = int64(*(*int32)(unsafe.Add(a, uint32(d)+16)))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	A = z + Z + a1 - a2
	if w < A {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(ah))) = A
	*(*int64)(unsafe.Add(a, uint32(e+16))) = w
	a5 = int64(*(*int32)(unsafe.Add(a, uint32(b)+44)))
	*(*int64)(unsafe.Add(a, uint32(e+64))) = a5
	a6 = int64(*(*int32)(unsafe.Add(a, uint32(b)+40)))
	*(*int64)(unsafe.Add(a, uint32(ag))) = a6
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = af + 2
	return
k:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = base.I32_wrap_i64(l1 - base.I64_extend_i32_u(base.B2i32(i < 3)))
	ba = base.I32_div_s(B, int32(400))
	aj = base.I32_rem_s(B, int32(100))
	bb = base.I32_div_s(B, int32(-100))
	ak = 1
	bc = base.I32_rem_s(i+9, int32(12))
	bd = base.I32_div_s(base.I32_extend16_s(bc*26+24), int32(10))
	be = base.I32_div_s(base.I32_extend8_s(aj), int32(4))
	al = 7
	C = base.I32_rem_s(ba+aj+bb<<(uint(ak)%32)+base.I32_extend16_s(bd+ak)+base.I32_extend8_s(be), al)
	if C < 0 {
		goto q
	}
	am = C
r:
	D = a9 - am
	if D < 0 {
		goto s
	}
	o = D
t:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E < 2 {
		G = o
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h*48+i<<2)+uint32(_consts[3])))
	an = 7
	ao = E - 1
	F = o
u:
	ap = F + 7
	if bf <= ap {
		G = F
		goto g
	}
	aq = ao - 1
	if aq != 0 {
		ao = aq
		F = ap
		goto u
	}
	G = o + E*an - an
g:
	s = base.I64_extend_i32_s(G * 86400)
	H = i - 1
	if H <= 0 {
		l = s
		goto a
	}
	ar = 3
	as = H & ar
	at = h * 48
	au = 0
	if uint32(ar) <= uint32(i-2) {
		goto v
	}
	ax = au
	W = s
w:
	ay = as
	J = at + ax<<2 + 9748272
	X = W
x:
	bk = *(*int32)(unsafe.Add(a, uint32(J)))
	Y = X + base.I64_extend_i32_s(bk*86400)
	az = ay - 1
	if az != 0 {
		ay = az
		J = J + 4
		X = Y
		goto x
	}
	l = Y
	goto a
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = base.I64_extend_i32_s(a8 * 86400)
	goto d
i:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = (base.I64_extend_i32_u(h&base.B2i32(59 < ai)) + base.I64_extend_i32_s(ai-1)) * 86400
	goto d
q:
	am = C + al
	goto r
s:
	o = D + 7
	goto t
v:
	f = at + 9748272
	av = au
	V = s
y:
	bg = *(*int32)(unsafe.Add(a, uint32(f+12)))
	p = 86400
	bh = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aw = 4
	bi = *(*int32)(unsafe.Add(a, uint32(f+aw)))
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	t = base.I64_extend_i32_s(bg*p) + (base.I64_extend_i32_s(bh*p) + (base.I64_extend_i32_s(bi*p) + (V + base.I64_extend_i32_s(bj*p))))
	I = av + aw
	if H&2147483644 != I {
		f = f + 16
		av = I
		V = t
		goto y
	}
	if as == 0 {
		l = t
		goto a
	}
	ax = I
	W = t
	goto w
n:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = base.I32_wrap_i64(l1 - base.I64_extend_i32_u(base.B2i32(k < 3)))
	bo = base.I32_div_s(K, int32(400))
	aB = base.I32_rem_s(K, int32(100))
	bp = base.I32_div_s(K, int32(-100))
	aC = 1
	bq = base.I32_rem_s(k+9, int32(12))
	br = base.I32_div_s(base.I32_extend16_s(bq*26+24), int32(10))
	bs = base.I32_div_s(base.I32_extend8_s(aB), int32(4))
	aD = 7
	L = base.I32_rem_s(bo+aB+bp<<(uint(aC)%32)+base.I32_extend16_s(br+aC)+base.I32_extend8_s(bs), aD)
	if L < 0 {
		goto z
	}
	aE = L
A:
	N = bn - aE
	if N < 0 {
		goto B
	}
	q = N
C:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if O < 2 {
		Q = q
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j*48+k<<2)+uint32(_consts[3])))
	aF = 7
	aG = O - 1
	P = q
D:
	aH = P + 7
	if bt <= aH {
		Q = P
		goto h
	}
	aI = aG - 1
	if aI != 0 {
		aG = aI
		P = aH
		goto D
	}
	Q = q + O*aF - aF
h:
	x = base.I64_extend_i32_s(Q * 86400)
	R = k - 1
	if R <= 0 {
		n = x
		goto b
	}
	aJ = 3
	aK = R & aJ
	aL = j * 48
	aM = 0
	if uint32(aJ) <= uint32(k-2) {
		goto E
	}
	aP = aM
	ac = x
F:
	aQ = aK
	T = aL + aP<<2 + 9748272
	ad = ac
G:
	by = *(*int32)(unsafe.Add(a, uint32(T)))
	ae = ad + base.I64_extend_i32_s(by*86400)
	aR = aQ - 1
	if aR != 0 {
		aQ = aR
		T = T + 4
		ad = ae
		goto G
	}
	n = ae
	goto b
m:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = base.I64_extend_i32_s(bm * 86400)
	goto f
l:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = (base.I64_extend_i32_u(j&base.B2i32(59 < aA)) + base.I64_extend_i32_s(aA-1)) * 86400
	goto f
z:
	aE = L + aD
	goto A
B:
	q = N + 7
	goto C
E:
	g = aL + 9748272
	aN = aM
	ab = x
H:
	bu = *(*int32)(unsafe.Add(a, uint32(g+12)))
	r = 86400
	bv = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aO = 4
	bw = *(*int32)(unsafe.Add(a, uint32(g+aO)))
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	y = base.I64_extend_i32_s(bu*r) + (base.I64_extend_i32_s(bv*r) + (base.I64_extend_i32_s(bw*r) + (ab + base.I64_extend_i32_s(bx*r))))
	S = aN + aO
	if R&2147483644 != S {
		g = g + 16
		aN = S
		ab = y
		goto H
	}
	if aK == 0 {
		n = y
		goto b
	}
	aP = S
	ac = y
	goto F
o:
	*(*int64)(unsafe.Add(a, uint32(ah))) = w
	*(*int64)(unsafe.Add(a, uint32(e+16))) = A
	a3 = int64(*(*int32)(unsafe.Add(a, uint32(b)+44)))
	*(*int64)(unsafe.Add(a, uint32(ag))) = a3
	a4 = int64(*(*int32)(unsafe.Add(a, uint32(b)+40)))
	*(*int64)(unsafe.Add(a, uint32(e+64))) = a4
	goto p
}
func Fn676(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, c, p, d, e, j, f, k, b, q, r, l, s, n, t int32
	var o, u, v, w, x, g int32
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	if h != 0 {
		goto d
	}
e:
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn617(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 0
	Fn11796(m, 25531080)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn11796(m, 25531096)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = g
	*(*int32)(unsafe.Add(a, _consts[7])) = g
	return g
d:
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	c = i
f:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if j != -1 {
		goto g
	}
h:
	Fn9438(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
c:
	o = c + 24
	if o != i+h*24 {
		c = o
		goto f
	}
	goto e
g:
	f = e
	k = j + 1
i:
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	if b == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if q&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	l = r - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	n = k - 1
	if n != 0 {
		f = f + 4
		k = n
		goto i
	}
	goto h
a:
	return 0
}
func Fn703(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, f, n, e, o, c, d, p, g, q, r, s int32
	var h, t, u, v int32
	_ = t
	i = m.G0
	b = i - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	k = Fn9560(m, j, 9066092, b+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
b:
	m.G0 = b + 32
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 16
	e = Fn19881(m, 8623548, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	h = 0
	t = Fn10001(m, s, h, 8756264, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
d:
	c = Fn27955(m, e)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c+g))) = uint8(q)
	Fn19864(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
e:
	base.MemoryCopy(m, g, e, c)
	goto f
}
func Fn769(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, e, l, c, n, f, o, d, p, q, g int32
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	j = Fn9560(m, i, 8701645, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(e-10) <= 4294967284 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch c - 15 {
	case 0, 16:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto e
	default:
	}
	if c == -15 {
		goto c
	}
e:
	Fn9533(m, 2, 9104650, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
d:
	Fn9533(m, 3, 9159669, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = Fn770(m, f+16, o, c, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q&64 != 0 {
		goto g
	}
	g = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	g = 6
	goto h
}
func Fn773(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, e, l, c, n, f, o, d, p, q, g int32
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -15
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	j = Fn9560(m, i, 8709047, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(e-10) <= 4294967284 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch c - 15 {
	case 0, 16:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto e
	default:
	}
	if c == -15 {
		goto c
	}
e:
	Fn9533(m, 3, 9104650, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
d:
	Fn9533(m, 2, 9159669, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = Fn770(m, f+16, o, c, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q&64 != 0 {
		goto g
	}
	g = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	g = 6
	goto h
}
func Fn774(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, e, l, c, n, f, o, d, p, q, g int32
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 31
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	j = Fn9560(m, i, 8709047, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(e-10) <= 4294967284 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch c - 15 {
	case 0, 16:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto e
	default:
	}
	if c == -15 {
		goto c
	}
e:
	Fn9533(m, 3, 9104650, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
d:
	Fn9533(m, 2, 9159669, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = Fn770(m, f+16, o, c, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q&64 != 0 {
		goto g
	}
	g = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	g = 6
	goto h
}
func Fn775(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, e, l, c, n, f, o, d, p, q, g int32
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	j = Fn9560(m, i, 8709047, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(e-10) <= 4294967284 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch c - 15 {
	case 0, 16:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto e
	default:
	}
	if c == -15 {
		goto c
	}
e:
	Fn9533(m, 3, 9104650, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
d:
	Fn9533(m, 2, 9159669, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = Fn770(m, f+16, o, c, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q&64 != 0 {
		goto g
	}
	g = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	g = 6
	goto h
}
func Fn1125(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, h, n, e, o, g, c, d, p, i, j, k, q, b, r, l int32
	var s int32
	var t int64
	f = 0
	if l0 == f {
		e = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		e = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	e = n
a:
	if e == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if g != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if q != 2 {
		goto b
	}
	b = Fn9460(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	t = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	s = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+23)) = s
	return l
d:
	Fn1201(m, 11, 1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return -1
	}
c:
	return 0
e:
	c = Fn27955(m, g)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(j)
	return j
f:
	base.MemoryCopy(m, i, g, c)
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return 0
}
func Fn1264(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, o, y, c, z, d, b, A, h, e, B, p, C, i, j, q int32
	var r, s, f, t, g, u, D, k, l, E, F, G, H, n, I, J int32
	var K, v, L, N, w, O int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 2 {
		goto e
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[13]))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 8 {
		goto f
	}
	n = b
g:
	if n == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9525(m, 3, 1, J+16, 0, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
e:
	o = 2
	Fn9524(m, o, o)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return
	}
a:
	return
c:
	Fn1263(m, l0, E, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
i:
	v = Fn9542(m, l, 2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if v != 0 {
		w = v
		goto c
	}
	Fn9525(m, 9, 2, 0, 4, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return
f:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		k = h
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if e == b {
		k = h
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if B&1 != 0 {
		goto j
	}
	s = e
k:
	f = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = base.B2i32(f == b)
	if f == b {
		g = t
		goto b
	}
	if f != 0 {
		s = f
		goto k
	}
	g = t
b:
	u = g
l:
	if u == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	k = D
d:
	l = l0 - -64
	E = *(*int32)(unsafe.Add(a, uint32(k-8)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F != 6 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	w = G
	goto c
m:
	H = *(*int32)(unsafe.Add(a, _consts[13]))
	n = H
	goto g
j:
	p = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if p == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = C
	j = p - 1
o:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = base.B2i32(q == b)
	if q == b {
		g = r
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto o
	}
	g = r
	goto b
n:
	u = 0
	goto l
h:
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
}
func Fn1298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, c, d, j, e, k, l, f, n int32
	g = m.G0
	b = g - 48
	m.G0 = b
	if l2 != 1 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if h != 1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i == 4 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(l4) <= 1 {
		goto d
	}
	if uint32(c) <= 35 {
		goto e
	}
	f = 8589549
f:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l3 + l4 - 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	Fn373(m, d, l2, l3, 9302460, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
b:
	m.G0 = b + 48
	return
d:
	if uint32(c) <= 35 {
		goto g
	}
	e = 8589549
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn373(m, d, l2, l3, 9302559, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	goto b
g:
	j = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[14])))
	e = j
	goto h
c:
	return
e:
	l = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[14])))
	f = l
	goto f
}
func Fn1349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, l, n, e, g, o, b, p, h, f, q, r, s, i, t int32
	var u, c, d, v, w, x int32
	var y, z, A, B int64
	j = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if j != 0 {
		goto c
	}
	e = 8527451
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		c = g
		d = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[15]))
	b = Fn9462(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 124554051584
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(h)
	y = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+37)) = B
	f = Fn1343(m, l0, h, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if r&64 != 0 {
		c = f
		d = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	i = s - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		c = f
		d = e
		goto a
	}
	Fn9438(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = u
	d = e
a:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	w = Fn12467(m, l1, c, d, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	return w
c:
	k = Fn1347(m, l0, 8527451, 5, 9212347, 29)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l2)+12))
		c = k
		d = n
		goto a
	}
b:
	return 0
}
func Fn1471(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, u, b, l, n, v, c, w, o, p, e, x, q, y, i, j int32
	var k, f, d, z, r, s, g, t, A, B, C, D int32
	h = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == h {
		c = h
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		c = h
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	c = v
b:
	if l1 < 0 {
		goto a
	}
	if c == 0 {
		goto a
	}
	Fn1453(m, b+8, l0, c, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o != 0 {
		i = o
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p != 0 {
		goto f
	}
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
h:
	m.G0 = b + 16
	return
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn1506(m, g, l2, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	Fn1454(m, l0, g, l1, l2)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto h
	}
c:
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < j {
		goto j
	}
	g = i
	t = j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if A == 1 {
		goto i
	}
	goto a
f:
	e = p
l:
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x == 1 {
		i = e
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if q != 0 {
		e = q
		goto l
	}
	goto g
j:
	k = i
	f = j
e:
	d = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if d == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z != 1 {
		k = d
		goto e
	}
	r = 1
	s = f - r
	if r < f {
		k = d
		f = s
		goto e
	}
	g = d
	t = s
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f - 1
	goto a
}
func Fn1492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, e, d, f, F, G, g, H, n, I, k, l, o, p, q, h int32
	var r, i, s, J, t, u, K, v, w, L, N, O, x, b, P, Q int32
	var R, S, T, y, z, U, A, B, V, W, X, C, c, Y, D, j int32
	E = m.G0
	e = E - 48
	m.G0 = e
	if l1 != 0 {
		goto g
	}
h:
	j = 0
c:
	m.G0 = e + 48
	return j
g:
	d = l0
	f = 0
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	switch F - 6 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if y == 10 {
		goto l
	}
	A = d
	B = y
m:
	switch B&255 - 2 {
	case 0, 1, 16:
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
	case 7:
		goto t
	case 8, 9, 13, 15:
		goto u
	case 10:
		goto v
	case 11:
		goto w
	case 12:
		goto x
	case 14:
		goto y
	case 17:
		goto z
	default:
		C = 8710061
	}
A:
	c = C
a:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	Fn9532(m, f+1, 8680552, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	j = -1
	goto c
e:
	D = f + 1
	if l1 != D {
		d = d + 16
		f = D
		goto i
	}
	goto h
j:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if 0 <= R {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 2147483647
	Fn9533(m, f+1, 8746096, e+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	j = -1
	goto c
k:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	g = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if g == l2 {
		goto e
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if H&1 != 0 {
		goto B
	}
	q = g
C:
	h = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = base.B2i32(h == l2)
	if h == l2 {
		i = r
		goto f
	}
	if h != 0 {
		q = h
		goto C
	}
	i = r
f:
	s = i
D:
	if s != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if t == 10 {
		goto E
	}
	v = d
	w = t
F:
	switch w&255 - 2 {
	case 0, 1, 16:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto J
	case 5:
		goto K
	case 6:
		goto L
	case 7:
		goto M
	case 8, 9, 13, 15:
		goto N
	case 10:
		goto O
	case 11:
		goto P
	case 12:
		goto Q
	case 14:
		goto R
	case 17:
		goto S
	default:
		x = 8710061
	}
T:
	b = x
b:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = J
	Fn9532(m, f+1, 8680552, e+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	j = -1
	goto c
B:
	n = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if n == 0 {
		goto U
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+288))
	k = I
	l = n - 1
V:
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	p = base.B2i32(o == l2)
	if o == l2 {
		i = p
		goto f
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto V
	}
	i = p
	goto f
U:
	s = 0
	goto D
G:
	x = 8704188
	goto T
N:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	b = 8493834
	goto b
R:
	b = 8894789
	goto b
Q:
	b = 8890053
	goto b
K:
	b = 8414624
	goto b
P:
	b = 8837936
	goto b
O:
	b = 8838188
	goto b
M:
	b = 8868385
	goto b
J:
	b = 8757634
	goto b
I:
	b = 8493975
	goto b
H:
	b = 8459706
	goto b
L:
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+16))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	b = O + 16
	goto b
E:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	v = u + 8
	w = K
	goto F
d:
	return 0
n:
	C = 8704188
	goto A
u:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	c = 8493834
	goto a
y:
	c = 8894789
	goto a
x:
	c = 8890053
	goto a
r:
	c = 8414624
	goto a
w:
	c = 8837936
	goto a
v:
	c = 8838188
	goto a
t:
	c = 8868385
	goto a
q:
	c = 8757634
	goto a
p:
	c = 8493975
	goto a
o:
	c = 8459706
	goto a
s:
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	c = X + 16
	goto a
l:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	A = z + 8
	B = U
	goto m
}
func Fn1514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, b, o, d, z, p, q, A, B, i, j, C, r, k, s, e int32
	var f, D, t, E, F, u, l, v, n, g, G, h, H, w, I, J int32
	var K, L, N, O, P, x, Q, R, S, c int32
	_ = A
	y = m.G0
	b = y - 16
	m.G0 = b
	o = l0 - 8
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	if d == 0 {
		goto d
	}
	if l3 == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	if z != d {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if p != 0 {
		w = p
		goto h
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q == 0 {
		goto i
	}
	i = q
j:
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = *(*int32)(unsafe.Add(a, uint32(j+(C|i)<<2)))
	if r == -1 {
		goto k
	}
	k = r + j
	s = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if s == l1 {
		n = k
		goto f
	}
	e = k
	f = s
l:
	D = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if D != i {
		goto c
	}
	if f == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if t != E {
		goto c
	}
	F = Fn27942(m, f+16, l1+16, t)
	a = m.M
	if F == 0 {
		n = e
		goto f
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if u == -1 {
		goto m
	}
	l = u + j
	v = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if v != l1 {
		e = l
		f = v
		goto l
	}
	n = l
f:
	g = n
g:
	if g != 0 {
		goto n
	}
	h = 0
o:
	if l3 != 0 {
		goto p
	}
q:
	if h == 0 {
		goto d
	}
	w = h
h:
	if l2 == 2 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l0-16, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	default:
		x = 0
	}
v:
	Fn11796(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = x
b:
	m.G0 = b + 16
	return c
d:
	R = Fn11584(m, l0, l1, l2, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = base.B2i32(R != 0)
	goto b
i:
	A = Fn11765(m, l1)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = B
	goto j
k:
	g = 0
	goto g
m:
	g = 0
	goto g
n:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	h = G
	goto o
p:
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l3))) = H
	goto q
r:
	c = 1
	goto b
a:
	return 0
s:
	c = 0
	goto b
t:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	x = base.B2i32(P != 1)
	goto v
u:
	L = Fn11659(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = L
	goto b
}
func Fn1537(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, n, d, o, f, p, g, h, q, i, j, r, s, t, k int32
	var e int32
	var b float64
	l = m.G0
	c = l - 16
	m.G0 = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch n - 4 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	s = Fn11633(m, l0, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	k = s
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
a:
	e = 0
c:
	m.G0 = c + 16
	return e
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = r
	goto f
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 58 <= o {
		goto g
	}
	f = 1
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = 0
	h = Fn11629(m, d+16, p, l1, c+8, f, g, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if h == 5 {
		goto h
	}
	if h != 0 {
		goto a
	}
	e = f
	goto c
g:
	e = 1
	goto c
b:
	return 0
h:
	b = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if uint64(base.I64_reinterpret_f64(b)<<1) <= 18437736874454810623 {
		goto i
	}
	j = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	goto a
i:
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) == 0 {
		j = base.I32_trunc_sat_f64_s(b)
		goto j
	}
	if base.F64_gt(b, float64(0)) != 0 {
		goto k
	}
	i = -2147483648
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto a
k:
	i = 2147483647
	goto l
}
func Fn1663(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, n, e, z, i, c, b, o, p, L, A, B, q, r, s int32
	var N, C, O, D, t, E, P, F, j, k, u, G, l, d, H, v int32
	var w, x, Q, I, R, J, y, K, S, f int32
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(h) < uint32(n) {
		f = g
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = e + h
	if h != 0 {
		goto d
	}
	l = e
	d = n
e:
	if z-l != d {
		f = g
		goto a
	}
	if d == 0 {
		f = g
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 != 0 {
		goto f
	}
	S = Fn27942(m, l, H, d)
	a = m.M
	f = base.B2i32(S == 0)
a:
	return f
d:
	i = e
	c = e
	b = n
	o = h
	p = e
g:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	A = L - 9
	if 23 < uint32(A) {
		j = c
		k = b
		goto b
	}
	if int32(1)<<(uint(A)%32)&8388635 == 0 {
		j = c
		k = b
		goto b
	}
	if p-c != b {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 != 0 {
		goto h
	}
	P = Fn27942(m, c, B, b)
	a = m.M
	if base.B2i32(P == 0) == 0 {
		goto c
	}
	return 1
i:
	l = j
	d = k
	goto e
b:
	u = 1
	G = i + u
	if uint32(G) < uint32(z) {
		i = G
		c = j
		b = k
		o = o - u
		p = p + u
		goto g
	}
	goto i
c:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(o) < uint32(F) {
		f = g
		goto a
	}
	j = i + 1
	k = F
	goto b
h:
	if b == 0 {
		goto j
	}
	q = c
	r = B
	s = b - 1
k:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[20]))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[20]))))
	if C != D {
		goto l
	}
	t = 1
	if s != 0 {
		q = q + t
		r = r + t
		s = s - t
		goto k
	}
l:
	E = base.B2i32(C == D)
m:
	if E == 0 {
		goto c
	}
	return 1
j:
	E = 1
	goto m
f:
	if d == 0 {
		goto n
	}
	v = l
	w = H
	x = d - 1
o:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[20]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[20]))))
	if I != J {
		goto p
	}
	y = 1
	if x != 0 {
		v = v + y
		w = w + y
		x = x - y
		goto o
	}
p:
	K = base.B2i32(I == J)
q:
	return K
n:
	K = 1
	goto q
}
func Fn1757(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q, r, d, e, c, f, g, h int32
	var s, t int32
	_ = s
	i = m.G0
	b = i - 48
	m.G0 = b
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+11)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+13)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+14)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+15)))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+6)))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = 8
	g = 8
	h = 8
	*(*int32)(unsafe.Add(a, uint32(b+40))) = r
	*(*int32)(unsafe.Add(a, uint32(b+36))) = q
	*(*int32)(unsafe.Add(a, uint32(b+32))) = p
	*(*int32)(unsafe.Add(a, uint32(b+28))) = o
	*(*int32)(unsafe.Add(a, uint32(b+24))) = n
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l
	*(*int32)(unsafe.Add(a, uint32(b+16))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = (d<<(uint(h)%32) | int32(uint32(d)>>(uint(h)%32))) & 65535
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = (e<<(uint(g)%32) | int32(uint32(e)>>(uint(g)%32))) & 65535
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32((c^base.I32_rotr(c, int32(16)))&-16711936)>>(uint(f)%32)) ^ base.I32_rotr(c, f)
	s = Fn9111(m, l0, l1, 9012424, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1812(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b != 0 {
		goto b
	}
	d = Fn11253(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	Fn9592(m, l1, 8459706)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn9592(m, l1, 8688814)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn9592(m, l1, 8493975)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn9592(m, l1, 8623661)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn9592(m, l1, 8675127)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn9592(m, l1, 8702677)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn9592(m, l1, 8712848)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn9592(m, l1, 8629206)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn9592(m, l1, 8972064)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9592(m, l1, 8757634)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn9592(m, l1, 8918964)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn9592(m, l1, 8933627)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn9592(m, l1, 8521549)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn9592(m, l1, 8521544)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn9592(m, l1, 8425616)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn9592(m, l1, 8712870)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn9592(m, l1, 8702719)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn9592(m, l1, 8458935)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn9592(m, l1, 8493887)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn9592(m, l1, 8550982)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn9592(m, l1, 8725258)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
b:
	Fn9523(m)
	a = m.M
	c = m.ExcPending
	if c == 0 {
		return
	}
a:
	return
}
func Fn1861(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, l, y, c, z, d, b, A, B, e, C, n, D, h, i, o int32
	var p, q, f, r, g, s, E, j, F, t, u, v, G, w, H, I int32
	var J, k, K, L int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 2 {
		goto e
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[21]))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 8 {
		goto f
	}
	j = b
g:
	if j != 0 {
		goto h
	}
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
e:
	l = 2
	Fn9524(m, l, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return
	}
a:
	return
b:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(K-8)))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[22]))) = k
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
i:
	k = 0
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Fn9525(m, 3, 1, I+16, 0, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if t == 3 {
		k = 1
		goto b
	}
	if t == 2 {
		goto i
	}
	u = l0 - -64
	v = Fn9545(m, u, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if v == 2 {
		goto j
	}
	k = base.B2i32(v != 0)
	goto b
f:
	if b == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if e == b {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if C&1 != 0 {
		goto k
	}
	q = e
l:
	f = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = base.B2i32(f == b)
	if f == b {
		g = r
		goto d
	}
	if f != 0 {
		q = f
		goto l
	}
	g = r
d:
	s = g
m:
	if s != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[21]))
	j = E
	goto g
k:
	n = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if n == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+288))
	h = D
	i = n - 1
o:
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	p = base.B2i32(o == b)
	if o == b {
		g = p
		goto d
	}
	if i != 0 {
		h = h + 4
		i = i - 1
		goto o
	}
	g = p
	goto d
n:
	s = 0
	goto m
j:
	w = 2
	Fn9525(m, 9, w, 0, w, u)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
}
func Fn1862(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, l, y, c, z, d, b, A, B, e, C, n, D, h, i, o int32
	var p, q, f, r, g, s, E, j, F, t, u, v, G, w, H, I int32
	var J, k, K, L int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 2 {
		goto e
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[21]))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 8 {
		goto f
	}
	j = b
g:
	if j != 0 {
		goto h
	}
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
e:
	l = 2
	Fn9524(m, l, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return
	}
a:
	return
b:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(K-8)))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[23]))) = k
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
i:
	k = 0
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Fn9525(m, 3, 1, I+16, 0, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if t == 3 {
		k = 1
		goto b
	}
	if t == 2 {
		goto i
	}
	u = l0 - -64
	v = Fn9545(m, u, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if v == 2 {
		goto j
	}
	k = base.B2i32(v != 0)
	goto b
f:
	if b == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if e == b {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if C&1 != 0 {
		goto k
	}
	q = e
l:
	f = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = base.B2i32(f == b)
	if f == b {
		g = r
		goto d
	}
	if f != 0 {
		q = f
		goto l
	}
	g = r
d:
	s = g
m:
	if s != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[21]))
	j = E
	goto g
k:
	n = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if n == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+288))
	h = D
	i = n - 1
o:
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	p = base.B2i32(o == b)
	if o == b {
		g = p
		goto d
	}
	if i != 0 {
		h = h + 4
		i = i - 1
		goto o
	}
	g = p
	goto d
n:
	s = 0
	goto m
j:
	w = 2
	Fn9525(m, 9, w, 0, w, u)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
}
func Fn2395(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, j, b, k, l, n, o, g, p, q, r, e, h, s, c, t int32
	var u, i, v, w, x, d, y, z, A int32
	f = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn2371(m, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if n == 8 {
		goto d
	}
	g = 0
e:
	p = Fn9561(m, l, g, 8719011, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	h = e - 16
	Fn2371(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if c == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	x = m.G0
	d = x - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	if c != 0 {
		goto g
	}
c:
	m.G0 = d + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 32
	return
a:
	return
d:
	g = l0 + 16
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(e-12)))
	*(*int32)(unsafe.Add(a, _consts[25])) = t
	Fn2379(m, h, 8894106)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	Fn11869(m, i, 8894106, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+92))
	m.T0[z].(func(*base.Module, int32, int32, int32, int32))(m, c, 5, w, d+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2401(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, i, d, j, k, l, n, e, o, p, f, c, q, r int32
	var s int32
	var t float64
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if h != 6 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = Fn2409(m, d+16, int32(uint32(j)>>1), b+12, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	switch k {
	case 0:
		goto f
	default:
	case 4:
		goto g
	case 5:
		goto h
	}
i:
	if l0 != l1 {
		goto j
	}
	c = l1
a:
	Fn11796(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	m.G0 = b + 16
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if r == 4 {
		goto k
	}
l:
	return l1
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	goto i
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	f = 4
	goto c
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	c = l0
	goto a
e:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if i != 0 {
		goto d
	}
	c = l0
	goto a
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if n == 0 {
		c = l0
		goto a
	}
	goto d
h:
	t = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l1))) = t
	f = 5
	goto c
b:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_s(s)
	goto l
}
func Fn2544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.M
	var p, a, b, c, d, q, r, D, f, g, E, s, t, u, v, h int32
	var i, j, k, l, w, x, y, n, z, o, A, B, C int32
	if 0 <= l4 {
		goto c
	}
	p = l0 + l1
	if uint32(0-l4) < uint32(l3) {
		goto d
	}
	a = l0
	b = p + l4
e:
	if l3 == 1 {
		goto f
	}
	c = a
	d = b
g:
	if uint32(c) <= uint32(d) {
		goto h
	}
	return -1
a:
	return C
h:
	u = 0
	if u < l4 {
		goto i
	}
	v = u
j:
	h = d
	i = d + v - c
k:
	j = 0
	if l3 == j {
		o = j
		goto b
	}
	k = h
	l = l2
	w = l3
l:
	x = int32(*(*uint8)(unsafe.Add(e, uint32(k))))
	y = int32(*(*uint8)(unsafe.Add(e, uint32(l))))
	if x == y {
		goto m
	}
	o = x - y
b:
	if o == 0 {
		goto n
	}
	A = 1
	B = h - A
	if uint32(c) <= uint32(B) {
		h = B
		i = i - A
		goto k
	}
	C = -1
	goto a
f:
	if uint32(b) < uint32(a) {
		goto o
	}
	q = 0
	if q < l4 {
		goto p
	}
	r = q
q:
	D = int32(*(*uint8)(unsafe.Add(e, uint32(l2))))
	f = b
	g = b + r - a
r:
	E = int32(*(*uint8)(unsafe.Add(e, uint32(f))))
	if D == E {
		goto s
	}
	s = 1
	t = f - s
	if uint32(a) <= uint32(t) {
		f = t
		g = g - s
		goto r
	}
	C = -1
	goto a
c:
	a = l0 + l4
	b = l0 + l1 - l3
	goto e
d:
	c = l0
	d = p - l3
	goto g
o:
	return -1
p:
	r = l4
	goto q
s:
	return g
i:
	v = l4
	goto j
m:
	n = 1
	z = w - n
	if z != 0 {
		k = k + n
		l = l + n
		w = z
		goto l
	}
	o = j
	goto b
n:
	return i
}
func Fn2567(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, o, b, p, f, q, g, r, d, s, t, h, i, u, j, k int32
	var l, n, v, e, w, x, y, z, A, B, C, D, E, F, G int32
	_ = F
	c = 0
	o = m.G0
	b = o - 80
	m.G0 = b
	Fn2371(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != f {
		goto c
	}
	d = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 6 {
		goto d
	}
	h = 1
	i = Fn9542(m, d, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if i != 0 {
		e = i
		goto b
	}
	j = d
	k = h
	l = 9
	n = 4
e:
	Fn9525(m, l, k, 0, n, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
f:
	m.G0 = b + 80
	return
a:
	return
b:
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	x = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24307284
	y = Fn2390(m, b+12, e+16, w, b+76)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto g
	}
	C = Fn24697(m, b+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2557(m, C, l1, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
h:
	F = Fn26647(m, b+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto f
c:
	g = 1
	Fn9524(m, g, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = c
	k = c
	l = f
	n = 0
	goto e
d:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	e = t
	goto b
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn2376(m, A, 9173265)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto h
}
func Fn2606(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, v, g, w, h, x, e, f, i, y, j, k, z, l, n, o int32
	var p, A, B, c, d, q, r, C, s, D, t, E, u, F, G, H int32
	b = 0
	Fn2371(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != g {
		goto c
	}
	e = l0 + 48
	f = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if i == 8 {
		goto d
	}
	switch i - 1 {
	case 0:
		c = f
		d = b
		goto b
	default:
	case 5:
		goto e
	}
	j = 1
	k = Fn9542(m, e, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if k != 0 {
		c = f
		d = k
		goto b
	}
	l = 9
	n = e
	o = j
	p = 35
f:
	Fn9525(m, l, o, 0, p, n)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return
	}
a:
	return
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = q - 16
	Fn2371(m, r)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = q - 8
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if D == 0 {
		goto g
	}
	if c|d == 0 {
		goto h
	}
	u = Fn2559(m, c, d, r, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if u == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn22813(m, G, u)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
d:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	c = B
	d = b
	goto b
c:
	h = 1
	Fn9524(m, h, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = g
	n = b
	o = b
	p = 0
	goto f
e:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	c = f
	d = y
	goto b
g:
	t = 0
	Fn11869(m, t, 8621991, t)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
}
func Fn2631(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, l, b, n, o, p, e, f, q, r, s, t, g, u, v, h int32
	var w, x, i, y, c, j, z, A, B, C, D, E, k int32
	d = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn2371(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	e = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if p == 8 {
		goto c
	}
	f = 0
d:
	q = Fn9561(m, o, f, 9066408, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	g = t - 8
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if u == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	Fn2371(m, i-16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(i-8)))
	if c == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto g
	}
	k = 2
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
b:
	m.G0 = b + 32
	return
a:
	return
c:
	f = l0 + 16
	goto d
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if v == 8 {
		goto i
	}
	h = 2
j:
	Fn9536(m, 0, h, 8893817, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
i:
	h = 1
	goto j
f:
	j = 0
	Fn11869(m, j, 8621991, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	k = 3
	goto h
}
func Fn2724(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, u, b, e, f, v, g, w, h, x, d, y, z, i, A, B int32
	var j, k, l, n, C, o, D, p, q, E, r, s, F, G, H, t int32
	var I, J int32
	c = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn2371(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if w != g {
		goto d
	}
	d = l1 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if y == 4 {
		goto e
	}
	i = 1
	A = Fn9548(m, d, b+12, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto b
	}
	j = d
	k = i
	l = 9
f:
	n = 0
	Fn9525(m, l, k, n, n, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
a:
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn2371(m, o-40)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(o-32)))
	if p == 0 {
		goto g
	}
	r = 1
	s = p + e>>(uint(r)%32)
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e&r != 0 {
		goto h
	}
	t = f
i:
	I = m.T0[t].(func(*base.Module, int32, int32) int32)(m, s, F)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = I
	goto c
d:
	h = 1
	Fn9524(m, h, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = c
	k = c
	l = g
	goto f
e:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	goto b
g:
	q = 0
	Fn11869(m, q, 8586021, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
h:
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	H = *(*int32)(unsafe.Add(a, uint32(G+f)))
	t = H
	goto i
}
func Fn2737(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, d, h, q, e, i, r, s, t, u, v, f int32
	var w, x, c, y, j, g, z, k int32
	l = m.G0
	b = l - 16
	m.G0 = b
	Fn2371(m, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = d - 40
	Fn2371(m, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d-32)))
	if e == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+100))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, e, b+12)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 2147483647 <= uint32(f) {
		goto e
	}
	c = Fn9485(m, f&2147483640+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	j = c + 16
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(g+j))) = uint8(z)
	k = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
b:
	m.G0 = b + 16
	return
a:
	return
c:
	Fn9523(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
d:
	i = 0
	Fn11869(m, i, 8586021, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
e:
	w = *(*int32)(unsafe.Add(a, uint32(d-36)))
	Fn2377(m, h, w, 8843827)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 2
	goto h
f:
	base.MemoryCopy(m, j, u, g)
	goto g
}
func Fn2873(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, d, j, k, l, a, n, e, o, p, q, c, f, r, g, h int32
	i = m.G0
	d = i - 16
	m.G0 = d
	Fn2371(m, 0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = Fn2847(m, l0, d+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		goto c
	}
	a = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(a) <= 55295 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	if 1114111 < uint32(a) {
		c = 3596
		goto a
	}
	if 919551 < uint32(a) {
		c = 13540
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[27]))))
	q = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[28]))))
	c = a&31 + q<<2
a:
	f = 1
	r = int32(*(*uint16)(unsafe.Add(b, uint32(c<<(uint(f)%32))+uint32(_consts[28]))))
	if r&3 == f {
		goto f
	}
	g = 2
g:
	h = g
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	m.G0 = d + 16
	return
b:
	return
c:
	h = 1
	goto h
d:
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[28]))))
	c = a&31 + n<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	e = 0
j:
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[28]))))
	c = a&31 + o<<2
	goto a
i:
	e = 640
	goto j
f:
	g = 3
	goto g
}
func Fn2874(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, d, i, j, k, a, l, e, n, o, p, c, q, f, g int32
	h = m.G0
	d = h - 16
	m.G0 = d
	Fn2371(m, 0)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = Fn2847(m, l0, d+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == -1 {
		goto c
	}
	a = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(a) <= 55295 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	if 1114111 < uint32(a) {
		c = 3596
		goto a
	}
	if 919551 < uint32(a) {
		c = 13540
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[27]))))
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+o<<1)+uint32(_consts[28]))))
	c = a&31 + p<<2
a:
	q = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[28]))))
	if q&3 == 2 {
		goto f
	}
	f = 2
g:
	g = f
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
	m.G0 = d + 16
	return
b:
	return
c:
	g = 1
	goto h
d:
	l = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[28]))))
	c = a&31 + l<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	e = 0
j:
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[28]))))
	c = a&31 + n<<2
	goto a
i:
	e = 640
	goto j
f:
	f = 3
	goto g
}
func Fn3055(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, e, f, j, k, l, b, n, o, p, q, r, s, t, u, c int32
	var v, w, x, y, z, A, B, C, D, E, F, d, G, H, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if i != 18 {
		goto d
	}
	Fn3067(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = Fn3066(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	switch r - 1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	case 17:
		goto h
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 12
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+51)) = uint8(g)
	h = g
i:
	return h
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	k = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	return 1
a:
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+52))
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = p
	return 1
b:
	switch d {
	case 0:
		h = 1
		goto i
	default:
		goto c
	case 2:
		goto j
	}
g:
	E = Fn3058(m, l0, b, 2141)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = E
	goto b
h:
	Fn3067(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = Fn3066(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+56))
	switch z - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
		goto c
	}
f:
	s = Fn3054(m, l0, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
	goto b
k:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+52))
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = x
	return 1
m:
	C = Fn3057(m, l0, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = C
	goto b
l:
	A = Fn3056(m, l0, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = A
	goto b
j:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	return 1
}
func Fn3072(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, i, j, d, k, l, f, n, g, o, e, h, p, q, r, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if uint32(c) < uint32(i) {
		b = l1
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = j + c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	k = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if d == k {
		goto d
	}
e:
	switch d - 2 {
	case 0, 21:
		goto f
	default:
		b = l1
	case 19:
		e = 22
		goto b
	case 20, 22, 24:
		goto g
	case 23:
		goto h
	case 25:
		goto c
	}
a:
	return b
c:
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+49)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2145
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = c
	b = l0 + 48
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if l == 0 {
		goto c
	}
	goto e
b:
	h = Fn3011(m, l0, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto i
	}
	if h != 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = q + 1
	return l1
f:
	e = 24
	goto b
g:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if f == 0 {
		b = l1
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	g = n - 4
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if o != d {
		b = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = f - 1
	return l1
h:
	e = 26
	goto b
i:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = h
	return 0
}
func Fn3196(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, o, j, d, e, f, k, b, l, n, g, h, c int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = j + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	e = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	f = base.I32_extend8_s(e)
	if 0 <= f {
		goto e
	}
	if uint32((f+1)&255) < 130 {
		c = 2097151
		goto a
	}
	if l2 != d {
		k = f
		b = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = e
	c = 3145727
a:
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	n = l - 65
	if 189 < uint32(n) {
		goto c
	}
	g = k&255*190 + n - 24510
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	if 23749 < uint32(g) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	if h != 2097151 {
		c = h
		goto a
	}
c:
	if base.I32_extend8_s(l) < 0 {
		c = 2097151
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 2097151
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = i
	b = o
	goto b
e:
	return e
}
func Fn3271(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, c, k, l, d, n, o, i, p, e, j, q, r, s int32
	var t, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(g) < uint32(l2) {
		goto b
	}
c:
	return 0
b:
	h = g
d:
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(b) <= 127 {
		goto e
	}
	if b&-128 == 63360 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(p) < uint32(e+j) {
		goto h
	}
	if e != 0 {
		goto i
	}
j:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r + s
a:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = t + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if uint32(f) < uint32(l2) {
		h = f
		goto d
	}
	goto c
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != k {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 1
		l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*uint8)(unsafe.Add(a, uint32(l+c))) = uint8(b)
		goto a
	}
	return 15
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != n {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 1
		o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*uint8)(unsafe.Add(a, uint32(o+d))) = uint8(b)
		goto a
	}
	return 15
g:
	return 1
h:
	return 15
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, q+j, i, e)
	goto j
}
func Fn3598(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, b, f, k, g, l, d, c, n, o, h, p int32
	var i int64
	e = *(*int32)(unsafe.Add(a, _consts[30]))
	if e != 0 {
		goto d
	}
e:
	i = 0
	*(*int64)(unsafe.Add(a, _consts[31])) = i
	*(*int64)(unsafe.Add(a, _consts[32])) = i
	*(*int32)(unsafe.Add(a, _consts[33])) = 0
	b = *(*int32)(unsafe.Add(a, _consts[34]))
	if b != 0 {
		goto f
	}
g:
	d = 0
	*(*uint8)(unsafe.Add(a, _consts[35])) = uint8(d)
	*(*uint16)(unsafe.Add(a, _consts[36])) = uint16(d)
	*(*int32)(unsafe.Add(a, _consts[37])) = d
	*(*uint8)(unsafe.Add(a, _consts[38])) = uint8(d)
	c = *(*int32)(unsafe.Add(a, _consts[39]))
	if c != 0 {
		goto h
	}
i:
	return 0
d:
	Fn9438(m, e)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*(*int64)(unsafe.Add(a, _consts[30])) = 0
		goto e
	}
b:
	return 0
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f&64 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	g = k - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto a
	}
	if f&128 != 0 {
		goto j
	}
	Fn9438(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
	goto g
j:
	Fn27978(m, b)
	a = m.M
	goto a
h:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	h = o - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	Fn11314(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[39])) = 0
	goto i
}
func Fn3939(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, b int32
	c = *(*int32)(unsafe.Add(a, _consts[40]))
	if l0 == c {
		return 22737260
	}
	d = *(*int32)(unsafe.Add(a, _consts[41]))
	if l0 == d {
		return 22737148
	}
	e = *(*int32)(unsafe.Add(a, _consts[42]))
	if l0 == e {
		return 22737176
	}
	f = *(*int32)(unsafe.Add(a, _consts[43]))
	if l0 == f {
		return 22737288
	}
	g = *(*int32)(unsafe.Add(a, _consts[44]))
	if l0 == g {
		return 22737316
	}
	h = *(*int32)(unsafe.Add(a, _consts[45]))
	if l0 == h {
		return 22737120
	}
	i = *(*int32)(unsafe.Add(a, _consts[46]))
	if l0 == i {
		return 22737092
	}
	j = *(*int32)(unsafe.Add(a, _consts[47]))
	if l0 == j {
		return 22737232
	}
	k = *(*int32)(unsafe.Add(a, _consts[48]))
	if l0 == k {
		return 22737400
	}
	l = *(*int32)(unsafe.Add(a, _consts[49]))
	if l0 == l {
		return 22737344
	}
	n = *(*int32)(unsafe.Add(a, _consts[50]))
	if l0 == n {
		return 22737372
	}
	o = 22737204
	p = *(*int32)(unsafe.Add(a, _consts[51]))
	if p == l0 {
		b = o
	} else {
		b = 0
	}
	return b
}
func Fn3940(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, b, B, c int32
	d = 22737260
	e = *(*int32)(unsafe.Add(a, _consts[40]))
	if l0 == e {
		b = d
		goto a
	}
	f = 22737148
	g = *(*int32)(unsafe.Add(a, _consts[41]))
	if l0 == g {
		b = f
		goto a
	}
	h = 22737176
	i = *(*int32)(unsafe.Add(a, _consts[42]))
	if l0 == i {
		b = h
		goto a
	}
	j = 22737288
	k = *(*int32)(unsafe.Add(a, _consts[43]))
	if l0 == k {
		b = j
		goto a
	}
	l = 22737316
	n = *(*int32)(unsafe.Add(a, _consts[44]))
	if l0 == n {
		b = l
		goto a
	}
	o = 22737120
	p = *(*int32)(unsafe.Add(a, _consts[45]))
	if l0 == p {
		b = o
		goto a
	}
	q = 22737092
	r = *(*int32)(unsafe.Add(a, _consts[46]))
	if l0 == r {
		b = q
		goto a
	}
	s = 22737232
	t = *(*int32)(unsafe.Add(a, _consts[47]))
	if l0 == t {
		b = s
		goto a
	}
	u = 22737400
	v = *(*int32)(unsafe.Add(a, _consts[48]))
	if l0 == v {
		b = u
		goto a
	}
	w = 22737344
	x = *(*int32)(unsafe.Add(a, _consts[49]))
	if l0 == x {
		b = w
		goto a
	}
	y = 22737372
	z = *(*int32)(unsafe.Add(a, _consts[50]))
	if l0 == z {
		b = y
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[51]))
	if A != l0 {
		c = 9355702
		goto b
	}
	b = 22737204
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = B
b:
	return c
}
func Fn4280(m *base.Module, l0 int32) {
	a := m.M
	var i, s, b, j, t, g, u, v, w, k, l, x, n, y, c, o int32
	var z, p, d, e, A, B, C, D, h, f, E, F, G, q, r int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if i != 0 {
		goto f
	}
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if x == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if n == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = y
	o = n * 24
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if z == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		h = d
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if A&16 != 0 {
		h = d
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+84))
	Fn4231(m, B, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+36))
	h = D
d:
	f = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if f == 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if E&16 != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+84))
	Fn4231(m, F, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
a:
	q = 24
	r = o - q
	if r != 0 {
		c = c + q
		o = r
		goto h
	}
c:
	return
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	b = s
	j = i * 24
i:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if t == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if u&16 != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+84))
	Fn4231(m, v, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
e:
	k = 24
	l = j - k
	if l != 0 {
		b = b + k
		j = l
		goto i
	}
	goto g
b:
	return
}
func Fn4320(m *base.Module, l0 int32) {
	a := m.M
	var e, u, b, i, v, w, x, j, y, c, d, k, l, z, A, B int32
	var C, D, E, n, f, g, o, p, q, h, r, F, s, t, G, H int32
	_ = C
	e = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	i = Fn9494(m, 9355702)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn7596(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8928772
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8446941
	Fn7598(m, 2, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[52]))
	if j != 0 {
		goto b
	}
	q = i
	h = e
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8516011
	if h != 0 {
		goto d
	}
	r = 9355702
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	Fn7598(m, 2, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if s != 0 {
		goto f
	}
	t = q
g:
	Fn9438(m, t)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn7599(m)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		m.G0 = b + 48
		return
	}
a:
	return
b:
	y = *(*int32)(unsafe.Add(a, _consts[53]))
	c = y
	d = i
	k = e
	l = j * 24
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if z != 0 {
		goto i
	}
	f = d
	g = k
j:
	o = 24
	p = l - o
	if p != 0 {
		c = c + o
		d = f
		k = g
		l = p
		goto h
	}
	q = f
	h = g
	goto c
i:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	C = Fn11843(m, b+44, 0, 8578963, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn9438(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	f = n
	g = n
	goto j
d:
	r = h + 2
	goto e
f:
	t = s
	goto g
}
func Fn4483(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, b, e, i, j, k, l, n, o, p, q, f, r, s, t int32
	var u, g, v, c int32
	d = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l1 - 1 {
	case 0:
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		c = d
		goto a
	case 19:
		goto e
	default:
	}
	switch l1 - 1000 {
	case 0:
		goto f
	default:
		c = d
	case 2:
		goto g
	}
a:
	m.G0 = b + 16
	return c
c:
	c = 1
	goto a
g:
	t = Fn4338(m, b+8, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = g
	goto c
d:
	p = Fn4339(m, b+15, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 0
	f = 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	s = r ^ f
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(s)
	c = f
	goto a
f:
	l = Fn4339(m, b+15, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		c = d
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	*(*uint8)(unsafe.Add(a, uint32(e)+33)) = uint8(o)
	goto c
e:
	i = Fn4339(m, b+15, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == 0 {
		c = d
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(k)
	goto c
b:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn11873(m, 8958183, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	c = d
	goto a
}
func Fn4924(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, e, q, f, r, d, s, g, h, t, u, i, j, k, l int32
	var v, w, n, x, c, y, z, o, A, B, C, D int32
	p = m.G0
	b = p - 16
	m.G0 = b
	e = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != e {
		goto d
	}
	d = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 4 {
		goto e
	}
	h = 1
	t = Fn9548(m, d, b+12, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	i = h
	j = d
	k = 9
g:
	l = 0
	Fn9525(m, k, i, l, l, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	x = m.G0
	c = x - 16
	m.G0 = c
	y = Fn12056(m, 3, n, 0, c+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = y
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.G0 = c + 16
	if o == 0 {
		goto h
	}
	B = Fn11253(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	Fn4923(m, o, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = w
	goto c
d:
	f = 1
	Fn9524(m, f, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		i = 0
		j = 0
		k = e
		goto g
	}
a:
	return
e:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	n = g
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	A = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[55])) = A
	goto b
}
func Fn4983(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, s, b, t, g, u, c, v, w, h, x, y, d, z, i, j int32
	var A, B, k, l, n, o, p, q, C, D, e, r, E, F, G, H int32
	f = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 2 {
		goto d
	}
	c = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 4 {
		goto e
	}
	h = 1
	x = Fn9548(m, c, b+12, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		k = c
		l = h
		goto f
	}
g:
	d = l0 - -64
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if z == 4 {
		goto h
	}
	j = 2
	A = Fn9548(m, d, b+8, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto i
	}
	k = d
	l = j
f:
	n = k
	o = l
	p = 9
j:
	q = 0
	Fn9525(m, p, o, q, q, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e < r {
		goto k
	}
	F = Fn4937(m, r, e, b+4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	goto b
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = D
	goto c
d:
	g = 2
	Fn9524(m, g, g)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		n = f
		o = f
		p = 1
		goto j
	}
a:
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	goto g
h:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	e = i
	goto c
k:
	Fn9533(m, 1, 9227453, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5241(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, f, b, o, p, q, g, h, r, s, i, t, u, e, v, w int32
	var x, j, c, k, y, l, z, d int32
	_ = w
	n = m.G0
	f = 16
	b = n - f
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	g = 2
	if p == 8 {
		goto d
	}
	h = 0
e:
	r = Fn9561(m, o, h, 9067766, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		d = g
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if t == 8 {
		goto f
	}
g:
	v = *(*int32)(unsafe.Add(a, _consts[57]))
	w = Fn9980(m, v, 8413189, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = g
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	m.G0 = b + 16
	return
d:
	h = l0 + f
	goto e
a:
	return
h:
	j = 3
	c = *(*int32)(unsafe.Add(a, uint32(e)+148))
	if c == 0 {
		d = j
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k&64 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	l = y - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto c
	}
	if k&128 != 0 {
		goto i
	}
	Fn9438(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = 0
	d = j
	goto b
f:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	e = *(*int32)(unsafe.Add(a, uint32(u-8)))
	if e != 0 {
		goto h
	}
	goto g
i:
	Fn27978(m, c)
	a = m.M
	goto c
}
func Fn5316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, s, b, t, f, u, d, v, w, g, x, y, e, z, h, i int32
	var A, B, j, k, l, n, o, p, C, D, q, E, F, G, r int32
	c = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 2 {
		goto c
	}
	d = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 4 {
		goto d
	}
	g = 1
	x = Fn9548(m, d, b+12, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		j = d
		k = g
		goto e
	}
f:
	e = l0 - -64
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if z == 4 {
		goto g
	}
	i = 2
	A = Fn9548(m, e, b+8, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto h
	}
	j = e
	k = i
e:
	l = j
	n = k
	o = 9
i:
	p = 0
	Fn9525(m, o, n, p, p, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	r = -1
j:
	m.G0 = b + 16
	return r
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	F = Fn5471(m, l1, 0, l3, l2, 8712409, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = F
	r = 0
	goto j
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = D
	goto b
c:
	f = 2
	Fn9524(m, f, f)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		l = c
		n = c
		o = 1
		goto i
	}
a:
	return 0
d:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	goto f
g:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	q = h
	goto b
}
func Fn5451(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, b, D, E, F, j, G, k, f, H, l, I, J, K, L, N int32
	var d, c, g, n, o, p, O, q, r, s, t, u, h, v, w, x int32
	var y, P, z, i, A, Q, R, S, B, e int32
	_ = R
	C = m.G0
	b = C - 272
	m.G0 = b
	D = Fn5443(m, l0, 1, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = Fn9241(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 255
	f = j & k
	if f != k {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_extend8_s(j)
	l = f - 36
	if 22 < uint32(l) {
		goto c
	}
	if int32(1)<<(uint(l)%32)&4194369 == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = Fn9244(m, I, b, 255, b+268)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	N = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = L + N
	d = b
e:
	c = d + 1
	g = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	n = g & 255
	if n == 32 {
		d = c
		goto e
	}
	if 4294967290 < uint32(g-14) {
		d = c
		goto e
	}
	o = 1
	switch n - 43 {
	case 0:
		p = o
		goto f
	default:
	case 2:
		goto j
	}
	q = c - 1
	r = g
	s = o
k:
	t = 0
	u = r - 48
	if uint32(u) <= 9 {
		goto l
	}
	i = t
m:
	if s != 0 {
		goto n
	}
	A = i
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	e = 0
b:
	m.G0 = b + 272
	return e
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	e = -1
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = H + 1
	goto i
p:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	e = B
	goto b
d:
	e = -1
	goto b
c:
	if f != 255 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, _consts[57]))
	R = Fn9980(m, Q, 8484470, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto d
f:
	O = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	q = c
	r = O
	s = p
	goto k
j:
	p = 0
	goto f
l:
	h = q + 1
	v = u
	w = t
q:
	x = 10
	y = w*x - v
	P = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	z = P - 48
	if uint32(z) < uint32(x) {
		h = h + 1
		v = z
		w = y
		goto q
	}
	i = y
	goto m
n:
	A = 0 - i
	goto o
}
func Fn5492(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, c, r, i, s, k, z, e, A, t, B, l, C, D, f, E int32
	var F, b, G, u, v, H, d, n, I, J, o, K, L, N, O, P int32
	var Q, R, w, j, p, S, g, T, x, U, q, V, W, h int32
	var X float64
	y = m.G0
	c = y - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	r = 9350794
	i = c + 12
	if l0 != 0 {
		k = l0
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if s != 0 {
		k = s
		goto e
	}
	f = 0
c:
	if f != 0 {
		goto f
	}
g:
	m.G0 = c + 16
	return
e:
	z = Fn27962(m, k, r)
	a = m.M
	e = z + k
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if A == 0 {
		goto h
	}
	B = Fn27950(m, e, r)
	a = m.M
	l = B + e
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if C != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	f = e
	goto c
h:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	f = t
	goto c
i:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(i))) = l + 1
	f = e
	goto c
f:
	E = Fn11253(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	b = f
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if G == 35 {
		goto b
	}
	u = 58
	v = Fn27947(m, b, u)
	a = m.M
	H = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if H == u {
		goto k
	}
	d = 0
l:
	if d != 0 {
		goto m
	}
	Fn9592(m, l1, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	w = 9350794
	j = c + 12
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	if p != 0 {
		goto n
	}
	h = 0
d:
	if h != 0 {
		b = h
		goto j
	}
	goto g
a:
	return
k:
	d = v
	goto l
m:
	n = d + 1
	I = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if 57 < I {
		goto o
	}
	J = Fn27955(m, n)
	a = m.M
	o = 0
	K = Fn11629(m, n, J, c+8, c, o, o, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	switch K - 4 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
o:
	Fn9577(m, l1, b, d-b, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
q:
	X = *(*float64)(unsafe.Add(a, uint32(c)))
	Fn9575(m, l1, b, d-b, X)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
p:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn9572(m, l1, b, d-b, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
n:
	S = Fn27962(m, p, w)
	a = m.M
	g = S + p
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if T == 0 {
		goto r
	}
	U = Fn27950(m, g, w)
	a = m.M
	q = U + g
	V = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if V != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	h = g
	goto d
r:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	h = x
	goto d
s:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(j))) = q + 1
	h = g
	goto d
}
func Fn5523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, h, i, d, j, k, l, n, o, p, q, r, s, t, u int32
	var e, v, f, w, x, y, z, c int32
	var A int64
	_ = s
	g = m.G0
	b = g - 32
	m.G0 = b
	h = Fn5456(m, l2, b+12)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != -1 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+158)))
	if j != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
e:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if p == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	s = Fn11301(m, r, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = 0
d:
	m.G0 = b + 32
	return c
b:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if y == 0 {
		goto g
	}
	Fn9588(m, l3, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
h:
	c = -1
	goto d
a:
	return 0
i:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if u == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	f = v - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11795(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
c:
	k = Fn11253(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	n = Fn5522(m, l2, d, b+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n < 0 {
		goto i
	}
	goto e
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	A = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = A
	c = 0
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto h
}
func Fn5532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, h, i, d, j, k, l, n, o, p, q, r, s, t, u int32
	var v, e, w, f, x, y, z, A, c int32
	var B int64
	_, _ = l, t
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	h = Fn5456(m, l2, b+28)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h < 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if d < 0 {
		goto d
	}
	o = Fn5531(m, l2, b+8, base.I64_extend_i32_u(d), l4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if v == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	f = w - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn11795(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if z == 0 {
		goto f
	}
	Fn9588(m, l3, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	c = -1
b:
	m.G0 = b + 32
	return c
a:
	return 0
d:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if j == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	l = Fn11301(m, k, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	c = 0
	goto b
e:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if q == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	t = Fn11301(m, s, b+8)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = 0
	goto b
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	B = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = B
	c = 0
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
}
func Fn5547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, c, n, o, f, d, p, q, r, s, t int32
	var g, u, v, w, x, y, e int32
	var z float64
	var A int64
	_ = x
	h = m.G0
	b = h - 32
	m.G0 = b
	i = Fn5456(m, l2, b+28)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i < 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c <= 0 {
		goto d
	}
	n = Fn11256(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	f = c
e:
	d = Fn5458(m, l2, b+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	z = Fn27926(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn9590(m, b+8, z)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn9438(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
g:
	g = f - 1
	if g != 0 {
		f = g
		goto e
	}
h:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if u == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	x = Fn11301(m, w, b+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
j:
	e = 0
b:
	m.G0 = b + 32
	return e
a:
	return 0
c:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if k == 0 {
		goto k
	}
	Fn9588(m, l3, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = -1
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	e = -1
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23159960
	goto h
f:
	Fn9588(m, b+8, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto g
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	A = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = A
	goto j
}
func Fn5558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, R, c, S, T, t, U, b, u, v, w, f, g, x, V, y int32
	var W, z, h, A, i, X, j, B, C, k, l, D, Y, E, Z, F int32
	var n, G, o, aa, H, I, J, p, q, K, ab, L, ac, N, r, O int32
	var s, e, P, ad, Q, ae int32
	d = Fn11250(m, l0, l1, l2)
	a = m.M
	if d == 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if R == 6 {
		goto h
	}
	t = Fn11646(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	if t == 0 {
		goto a
	}
	b = t
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if u == 4 {
		goto i
	}
	j = u
j:
	if j == 3 {
		goto k
	}
	H = j
l:
	if H != 1 {
		e = 0
		goto b
	}
	I = b + 16
	J = 9206203
	if I == J {
		goto m
	}
	p = I
	q = J
	K = 1
n:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[58]))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[58]))))
	if L == N {
		goto o
	}
	s = L - N
e:
	e = base.B2i32(s == 0)
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if P&64 != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = ad - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		goto a
	}
	if P&128 != 0 {
		goto p
	}
	Fn9438(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
a:
	return
h:
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if S&64 != 0 {
		b = c
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
	b = c
	goto d
c:
	return
i:
	v = b + 16
	w = 8779819
	if v == w {
		goto q
	}
	f = v
	g = w
	x = 4
r:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[58]))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[58]))))
	if y == z {
		goto s
	}
	i = y - z
f:
	if i == 0 {
		e = 1
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = X
	goto j
q:
	i = 0
	goto f
t:
	i = 0
	goto f
s:
	h = 1
	A = x - h
	if A != 0 {
		f = f + h
		g = g + h
		x = A
		goto r
	}
	goto t
k:
	B = b + 16
	C = 8537793
	if B == C {
		goto u
	}
	k = B
	l = C
	D = 3
v:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[58]))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[58]))))
	if E == F {
		goto w
	}
	o = E - F
g:
	if o == 0 {
		e = 1
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = aa
	goto l
u:
	o = 0
	goto g
x:
	o = 0
	goto g
w:
	n = 1
	G = D - n
	if G != 0 {
		k = k + n
		l = l + n
		D = G
		goto v
	}
	goto x
m:
	s = 0
	goto e
y:
	s = 0
	goto e
o:
	r = 1
	O = K - r
	if O != 0 {
		p = p + r
		q = q + r
		K = O
		goto n
	}
	goto y
p:
	Fn27978(m, b)
	a = m.M
	return
}
func Fn6074(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, d, e, r, s, f, t, u, v, g, h, i int32
	var c, j, w, x, y, z, k int32
	var l, A int64
	_ = y
	n = m.G0
	b = n - 32
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(q-16)))
	if d == 0 {
		goto d
	}
	u = Fn11253(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto b
	}
	i = g + 4
	c = i
e:
	l = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	j = base.I32_wrap_i64(int64(uint64(l) >> 32))
	if j&2097152 != 0 {
		goto f
	}
g:
	A = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn6054(m, b, b+16, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = Fn11300(m, x, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = c + 8
	if uint32(k) < uint32(i+h<<3) {
		c = k
		goto e
	}
b:
	m.G0 = b + 32
	return
c:
	Fn9523(m)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto b
	}
a:
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[59]))
	if e != 0 {
		goto h
	}
i:
	f = 0
	Fn11869(m, f, 8491073, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
h:
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	s = *(*int32)(unsafe.Add(a, _consts[60]))
	if r == s {
		goto b
	}
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j & -2097153
	goto g
}
func Fn6144(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, C, g, h, o, D, E, p, F, q, c, r, G int32
	var H, i, j, I, s, k, t, d, e, J, u, K, L, v, l, w int32
	var n, f, x, N, O, P, y, Q, R, S, T, U int32
	_ = G
	z = m.G0
	b = z - 16
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	B = Fn9560(m, A, 9051863, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == -1 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g-16)))
	if h == 0 {
		goto h
	}
	q = h + 88
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r == 0 {
		goto i
	}
	i = r
j:
	j = *(*int32)(unsafe.Add(a, uint32(q)+16))
	I = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = *(*int32)(unsafe.Add(a, uint32(j+(I|i)<<2)))
	if s == -1 {
		goto k
	}
	k = s + j
	t = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if t == c {
		n = k
		goto d
	}
	d = k
	e = t
l:
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if J != i {
		goto c
	}
	if e == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u != K {
		goto c
	}
	L = Fn27942(m, e+16, c+16, u)
	a = m.M
	if L == 0 {
		n = d
		goto d
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v == -1 {
		goto m
	}
	l = v + j
	w = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if w != c {
		d = l
		e = w
		goto l
	}
	n = l
d:
	f = n
e:
	if f == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if N&4 != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
a:
	m.G0 = b + 16
	return
b:
	return
h:
	o = *(*int32)(unsafe.Add(a, _consts[59]))
	if o != 0 {
		goto p
	}
q:
	p = 0
	Fn11869(m, p, 8491073, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
p:
	D = *(*int32)(unsafe.Add(a, uint32(o)+16))
	E = *(*int32)(unsafe.Add(a, _consts[60]))
	if D == E {
		goto a
	}
	goto q
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g-24))))
	if P == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(g-32)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = *(*int32)(unsafe.Add(a, uint32(y)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+40))
	T = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, y, Q, 2, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
i:
	G = Fn11765(m, c)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = H
	goto j
k:
	f = 0
	goto e
m:
	f = 0
	goto e
n:
	O = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if O != h {
		goto f
	}
	goto o
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
}
func Fn6153(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, d, c, f, o, p, g, q, r, h, s, t, u int32
	var v, w, i, x, y, e, z, A, B, j, C int32
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if c == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r&268435539 != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if h != 0 {
		goto f
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d-24))))
	if t != 0 {
		goto g
	}
	x = Fn9569(m, b, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = z | 256
	A = *(*int32)(unsafe.Add(a, uint32(e)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if B != 0 {
		goto h
	}
	j = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	Fn11796(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
c:
	Fn9523(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto a
	}
b:
	return
d:
	f = *(*int32)(unsafe.Add(a, _consts[59]))
	if f != 0 {
		goto j
	}
k:
	g = 0
	Fn11869(m, g, 8491073, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
j:
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = *(*int32)(unsafe.Add(a, _consts[60]))
	if o == p {
		goto a
	}
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s&1 | 2
	goto a
g:
	u = *(*int32)(unsafe.Add(a, uint32(d-32)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w != 0 {
		goto l
	}
	i = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	goto a
l:
	i = 3
	goto m
h:
	j = 3
	goto i
}
func Fn6183(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, o, d, f, p, q, g, r, s, e, t, u, v, h, i int32
	var j, b, c, w, k, x int32
	_ = u
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(o-16)))
	if d == 0 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if s != 1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+324))
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[61]))
	u = Fn9569(m, l1, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(h-16))) = e
	*(*int64)(unsafe.Add(a, uint32(h-12))) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b = Fn27955(m, j)
	a = m.M
	c = Fn9485(m, b&-8+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	k = c + 16
	if b != 0 {
		goto e
	}
f:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(b+k))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = c
a:
	return
c:
	Fn9523(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
b:
	return
d:
	f = *(*int32)(unsafe.Add(a, _consts[59]))
	if f != 0 {
		goto g
	}
h:
	g = 0
	Fn11869(m, g, 8491073, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	return
g:
	p = *(*int32)(unsafe.Add(a, uint32(f)+16))
	q = *(*int32)(unsafe.Add(a, _consts[60]))
	if p == q {
		goto a
	}
	goto h
e:
	base.MemoryCopy(m, k, j, b)
	goto f
}
func Fn6252(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, b, N, O, v, P, Q, R, S, T, U, V, W, h, c, w int32
	var p, i, x, q, y, X, j, f, z, k, A, B, C, r, D, d int32
	var s, l, E, t, F, Y, n, g, G, o, H, I, J, u, K, e int32
	var Z, aa, ab int32
	var ac, ad int64
	_ = R
	L = m.G0
	b = L - 112
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v-24))))
	if P != 10 {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if T == 0 {
		goto e
	}
f:
	h = b + 20
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 3285377520
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(h))) = -1167088121787636991
	c = b + 20
	w = 32
	p = v - w
	i = 4
	x = 0
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	y = q + w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = X + base.B2i32(uint32(y) < uint32(q)) + x
	j = int32(uint32(q)>>3) & 63
	f = 64 - j
	if uint32(f) <= uint32(i) {
		goto g
	}
	C = j
	r = x
h:
	D = i - r
	if D != 0 {
		goto i
	}
j:
	d = b + 20
	s = 25549353
	l = 16
	E = 0
	t = *(*int32)(unsafe.Add(a, uint32(d)+20))
	F = t + 128
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = F
	Y = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y + base.B2i32(uint32(F) < uint32(t)) + E
	n = int32(uint32(t)>>3) & 63
	g = 64 - n
	if uint32(g) <= uint32(l) {
		goto k
	}
	J = n
	u = E
l:
	K = l - u
	if K != 0 {
		goto m
	}
n:
	Fn7772(m, b, b+20)
	a = m.M
	e = Fn9461(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	ac = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ad
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ab
b:
	m.G0 = b + 112
	return
c:
	Fn9523(m)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		goto b
	}
a:
	return
d:
	Q = *(*int32)(unsafe.Add(a, _consts[60]))
	R = Fn9980(m, Q, 8491911, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
e:
	U = Fn4936(m, 25549353, 16, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == -1 {
		goto b
	}
	W = 1
	*(*uint8)(unsafe.Add(a, _consts[62])) = uint8(W)
	goto f
g:
	z = b + 48
	if f != 0 {
		goto o
	}
p:
	Fn7771(m, c, z)
	a = m.M
	if uint32(j^127) < uint32(i) {
		goto q
	}
	B = f
r:
	C = 0
	r = B
	goto h
o:
	base.MemoryCopy(m, z+j, p, f)
	goto p
q:
	k = f
s:
	Fn7771(m, c, p+k)
	a = m.M
	A = k - -64
	if uint32(k+127) < uint32(i) {
		k = A
		goto s
	}
	B = A
	goto r
i:
	base.MemoryCopy(m, c+C+28, p+r, D)
	goto j
k:
	G = b + 48
	if g != 0 {
		goto t
	}
u:
	Fn7771(m, d, G)
	a = m.M
	if uint32(n^127) < uint32(l) {
		goto v
	}
	I = g
w:
	J = 0
	u = I
	goto l
t:
	base.MemoryCopy(m, G+n, s, g)
	goto u
v:
	o = g
x:
	Fn7771(m, d, s+o)
	a = m.M
	H = o - -64
	if uint32(o+127) < uint32(l) {
		o = H
		goto x
	}
	I = H
	goto w
m:
	base.MemoryCopy(m, d+J+28, s+u, K)
	goto n
}
func Fn6270(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, d, c, e, n, o, p, q, r, s, t, u, v int32
	var f, g, h, w, i, x, y, z, A, B, C int32
	_, _ = t, B
	j = m.G0
	b = j - 32
	m.G0 = b
	Fn6105(m, l0, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[59]))
	if l != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if c == 0 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if o&64 != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+32))
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	s = *(*int32)(unsafe.Add(a, _consts[60]))
	t = Fn10001(m, s, 0, 8800962, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	v = *(*int32)(unsafe.Add(a, _consts[59]))
	if v != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f-16)))
	if g == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+24))
	x = *(*int32)(unsafe.Add(a, uint32(i)+308))
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+32))
	z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	A = *(*int32)(unsafe.Add(a, _consts[60]))
	B = Fn10001(m, A, 0, 8800922, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
d:
	e = 0
	Fn11869(m, e, 8491073, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
e:
	h = 0
	Fn11869(m, h, 8491073, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6272(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, n, x, c, y, d, b, z, e, A, f, B, o, C, i, j int32
	var p, q, r, g, s, h, t, D, k, E, F, G, u, v, H, I int32
	var l, J, K int32
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 1 {
		goto e
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[63]))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 8 {
		goto f
	}
	k = b
g:
	if k == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn9525(m, 3, 1, F+16, 0, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
e:
	n = 1
	Fn9524(m, n, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return
	}
a:
	return
b:
	u = e - 32
	v = e - 12
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if H != 0 {
		goto i
	}
d:
	*(*int32)(unsafe.Add(a, uint32(e-8))) = 3
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
	*(*int32)(unsafe.Add(a, uint32(e-24))) = 776
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	K = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(v))) = K
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if f == b {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if B&1 != 0 {
		goto j
	}
	r = f
k:
	g = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(g == b)
	if g == b {
		h = s
		goto c
	}
	if g != 0 {
		r = g
		goto k
	}
	h = s
c:
	t = h
l:
	if t != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[63]))
	k = D
	goto g
j:
	o = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if o == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+288))
	i = C
	j = o - 1
n:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = base.B2i32(p == b)
	if p == b {
		h = q
		goto c
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto n
	}
	h = q
	goto c
m:
	t = 0
	goto l
h:
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
i:
	Fn11796(m, u)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, e, b, j, f, k, l, n, o, p, d, q, r, g, s, h int32
	var t, c int32
	i = m.G0
	e = 16
	b = i - e
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if l5 != e {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if j&1 == 0 {
		goto c
	}
	f = 0
	Fn11869(m, f, 8689123, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	l = *(*int32)(unsafe.Add(a, _consts[64]))
	if l == 2 {
		goto f
	}
	if l5 == 8 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if o&1 == 0 {
		goto d
	}
	Fn6315(m, 8462013)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		c = -1
		goto b
	}
a:
	return 0
f:
	Fn6317(m, 2, 8775968)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = -1
	goto b
d:
	d = Fn27940(m, l1+16, b+12, 10)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d != 32 {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		goto e
	}
	if uint32(d-257) < 4294967061 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if s == 0 {
		goto i
	}
e:
	h = 0
	Fn8924(m, h, 2, 9171863, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = -1
	goto b
g:
	Fn8924(m, 8659263, 8192, 8911092, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, _consts[67])) = d
	c = 0
	goto b
}
func Fn6375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, e, b, j, f, k, l, n, o, p, d, q, r, g, s, h int32
	var t, c int32
	i = m.G0
	e = 16
	b = i - e
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if l5 != e {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if j&1 == 0 {
		goto c
	}
	f = 0
	Fn11869(m, f, 8689123, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	l = *(*int32)(unsafe.Add(a, _consts[64]))
	if l == 2 {
		goto f
	}
	if l5 == 8 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if o&1 == 0 {
		goto d
	}
	Fn6315(m, 8462013)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		c = -1
		goto b
	}
a:
	return 0
f:
	Fn6317(m, 2, 8775968)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = -1
	goto b
d:
	d = Fn27940(m, l1+16, b+12, 10)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d != 4 {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		goto e
	}
	if uint32(d-7) < 4294967293 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if s == 0 {
		goto i
	}
e:
	h = 0
	Fn8924(m, h, 2, 9174486, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = -1
	goto b
g:
	Fn8924(m, 8659263, 8192, 8910855, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, _consts[68])) = d
	c = 0
	goto b
}
func Fn6411(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, b, r, s, t, u, d, v, f, g, w, h, i, j, x int32
	var k, l, c, y, n, e, o, z, A, B, C, D, E int32
	p = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(p)
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 14
	t = Fn9560(m, s, 8993176, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	if v == 1 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(d-72)))
	if h != 0 {
		goto f
	}
g:
	j = 0
	Fn11869(m, j, 8893834, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	z = *(*int32)(unsafe.Add(a, uint32(d-68)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+24)))
	B = Fn11253(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	Fn6412(m, o, D, base.B2i32(A == 2), l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l == 0 {
		goto d
	}
	c = l
j:
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y == 1 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if n != 0 {
		c = n
		goto j
	}
d:
	e = 0
l:
	if e != 0 {
		o = e
		goto c
	}
	goto h
e:
	f = *(*int32)(unsafe.Add(a, uint32(d-68)))
	if f != 0 {
		goto i
	}
	g = 0
	Fn11869(m, g, 8893834, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i != 0 {
		o = i
		goto c
	}
	goto g
k:
	e = c
	goto l
}
func Fn6537(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o, p, c, q, d, r, e, s int32
	var t, u, v, w, x, y, z, A, B, f int32
	_, _ = s, y
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	i = Fn9560(m, h, 8580241, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 32 {
		goto d
	}
	c = Fn9466(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = c + 16
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = 0
	s = Fn27350(m, d, 32, r, 32, e, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn27443(m, c+48, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if B&64 != 0 {
		goto f
	}
	f = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
b:
	m.G0 = b + 16
	return
a:
	return
c:
	k = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn6476(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	o = *(*int32)(unsafe.Add(a, _consts[69]))
	Fn9536(m, o, 1, 8749083, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	Fn9438(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[69]))
	y = Fn9980(m, x, 8590594, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
f:
	f = 6
	goto g
}
func Fn6553(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aN, b, aO, aP, aQ, aR, aS, aT, aU, aV, c, u, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, v, h, w, x, y, z, A int32
	var i, j, k, B, C, D, E, F, G, H, I, d, J, K, e, L int32
	var N, f, O, P, g, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, l, n, an, ao int32
	var ap, aq, ar, as, at, au, o, p, av, aw, ax, ay, az, aA, aB, q int32
	var r, aC, aD, aE, aF, aG, aH, s, t, aI, aJ, a9, ba, bb, bc, aK int32
	var aL, aM int32
	var bd int64
	aN = m.G0
	b = aN - 96
	m.G0 = b
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	aP = Fn9560(m, aO, 8580241, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == -1 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aT != 32 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = b + 16
	Fn27474(m, u, 24)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aK = 28
	aX = *(*int32)(unsafe.Add(a, uint32(b+aK)))
	aL = 24
	aY = *(*int32)(unsafe.Add(a, uint32(b+aL)))
	aM = 20
	aZ = *(*int32)(unsafe.Add(a, uint32(b+aM)))
	a0 = *(*int32)(unsafe.Add(a, uint32(c+aK)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c+aL)))
	a2 = *(*int32)(unsafe.Add(a, uint32(c+aM)))
	a3 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	a5 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	a6 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	v = a7
	h = a8
	w = 857760878
	x = 1634760805
	y = 2036477234
	z = aX
	A = aZ
	i = a4
	j = a5
	k = a6
	B = a0
	C = a1
	D = a3
	E = 1797285236
	F = aY
	G = a2
	H = 10
e:
	I = h + x
	d = 16
	J = base.I32_rotl(v^I, d)
	K = J + D
	e = 12
	L = base.I32_rotl(K^h, e)
	N = L + I
	f = 8
	O = base.I32_rotl(N^J, f)
	P = O + K
	g = 7
	Q = base.I32_rotl(P^L, g)
	R = i + E
	S = base.I32_rotl(z^R, d)
	T = S + B
	U = base.I32_rotl(T^i, e)
	V = U + R
	W = Q + V
	X = y + j
	Y = base.I32_rotl(F^X, d)
	Z = Y + C
	aa = base.I32_rotl(Z^j, e)
	ab = aa + X
	ac = base.I32_rotl(ab^Y, f)
	ad = base.I32_rotl(W^ac, d)
	ae = w + k
	af = base.I32_rotl(A^ae, d)
	ag = af + G
	ah = base.I32_rotl(ag^k, e)
	ai = ah + ae
	aj = base.I32_rotl(ai^af, f)
	ak = aj + ag
	al = ad + ak
	am = base.I32_rotl(al^Q, e)
	l = am + W
	n = base.I32_rotl(l^ad, f)
	an = n + al
	ao = base.I32_rotl(S^V, f)
	ap = ao + T
	aq = base.I32_rotl(ap^U, g)
	ar = aq + ab
	as = base.I32_rotl(ar^aj, d)
	at = as + P
	au = base.I32_rotl(at^aq, e)
	o = au + ar
	p = base.I32_rotl(o^as, f)
	av = p + at
	aw = Z + ac
	ax = base.I32_rotl(aw^aa, g)
	ay = ax + ai
	az = base.I32_rotl(ay^O, d)
	aA = az + ap
	aB = base.I32_rotl(aA^ax, e)
	q = aB + ay
	r = base.I32_rotl(q^az, f)
	aC = r + aA
	aD = base.I32_rotl(ah^ak, g)
	aE = aD + N
	aF = base.I32_rotl(aE^ao, d)
	aG = aF + aw
	aH = base.I32_rotl(aG^aD, e)
	s = aH + aE
	t = base.I32_rotl(s^aF, f)
	aI = t + aG
	aJ = H - 1
	if aJ != 0 {
		v = r
		h = base.I32_rotl(an^am, g)
		w = q
		x = s
		y = o
		z = t
		A = p
		i = base.I32_rotl(av^au, g)
		j = base.I32_rotl(aC^aB, g)
		k = base.I32_rotl(aI^aH, g)
		B = aC
		C = aI
		D = av
		E = l
		F = n
		G = an
		H = aJ
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+44))) = s
	*(*int32)(unsafe.Add(a, uint32(b+72))) = t
	*(*int32)(unsafe.Add(a, uint32(b+68))) = n
	*(*int32)(unsafe.Add(a, uint32(b+64))) = p
	*(*int32)(unsafe.Add(a, uint32(b+60))) = r
	*(*int32)(unsafe.Add(a, uint32(b+56))) = l
	*(*int32)(unsafe.Add(a, uint32(b+52))) = o
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b+76))) = 1
	bd = *(*int64)(unsafe.Add(a, uint32(b+32)))
	*(*int64)(unsafe.Add(a, uint32(b+88))) = 0
	*(*int64)(unsafe.Add(a, uint32(b+80))) = bd
	a9 = Fn11253(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a9
	Fn9593(m, l1, b+44, 52)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn9593(m, l1, b+16, 24)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
a:
	return
c:
	aR = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn6476(m, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
d:
	aU = *(*int32)(unsafe.Add(a, _consts[69]))
	Fn9536(m, aU, 1, 8747260, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6579(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cI, d, cJ, cK, cL, cM, cN, cO, ax, b, ay, e, c, cP, cQ, X int32
	var cR, cS, bd, be, cT, Y, G, Z, az, bf, bg, cU, aA, aa, aB, aC int32
	var cV, bh, ab, bi, aD, i, j, bj, bk, cW, cX, bl, bm, cY, cZ, bn int32
	var bo, H, c0, c1, bp, I, ac, J, aE, ad, bq, br, c2, aF, ae, aG int32
	var aH, c3, bs, af, bt, aI, k, l, bu, c4, bv, bw, c5, c6, bx, c7 int32
	var by, bz, K, c8, c9, bA, L, ag, N, aJ, ah, bB, bC, da, aK, ai int32
	var aL, aM, db, bD, aj, bE, aN, n, o, bF, dc, bG, bH, dd, de, bI int32
	var df, bJ, bK, O, dg, dh, bL, P, ak, Q, aO, al, bM, bN, di, aP int32
	var am, aQ, aR, dj, bO, an, bP, aS, p, q, bQ, dk, bR, bS, dl, dm int32
	var bT, dn, bU, bV, aT, aU, bW, bX, aV, r, ao, s, do, dp, dq, bY int32
	var bZ, b0, t, aW, u, ap, dr, ds, dt, b1, b2, b3, v, aX, w, aq int32
	var du, dv, dw, b4, b5, b6, x, aY, y, ar, dx, dy, dz, b7, b8, b9 int32
	var z, aZ, A, as, dA, dB, dC, ca, cb, cc, B, a0, C, at, dD, dE int32
	var dF, cd, ce, cf, R, cg, S, ch, dG, ci, a1, au, cj, g, h, dH int32
	var dI, f, a2, ck, D, av, a3, cl, cm, cn, a4, co, cp, cq, cr, T int32
	var U, cs, ct, a5, a6, cu, dJ, a7, cv, cw, cx, a8, cy, E, F, cz int32
	var dK, cA, cB, dL, dM, cC, dN, cD, cE, aw, a9, cF, ba, bb, cG, dO int32
	var bc, dP, dQ, dR, V, W, dS, cH, dT int32
	var dU, dV int64
	_, _, _, _, _, _, _, _ = dq, dt, dw, dz, dC, dF, dG, dQ
	cI = m.G0
	d = cI - 80
	m.G0 = d
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 72
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 76
	cK = Fn9560(m, cJ, 8580241, d)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK == -1 {
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if cM != 16 {
		goto m
	}
	ax = d + 16
	b = *(*int32)(unsafe.Add(a, uint32(d)+76))
	ay = 0
	e = m.G0
	c = e + -64
	dU = *(*int64)(unsafe.Add(a, uint32(b)))
	dV = int64(*(*uint32)(unsafe.Add(a, uint32(b+8))))
	if dU|(dV^4294901760) != 0 {
		goto n
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	Y = cT
	G = ay
	Z = c
	az = 1
o:
	bf = 10
	bg = base.I32_div_u_s(Y, bf)
	cU = Y - bg*bf | 48
	*(*uint8)(unsafe.Add(a, uint32(G+(e+-4)))) = uint8(cU)
	aA = 1
	aa = G + aA
	if 9 < uint32(Y) {
		Y = bg
		G = aa
		Z = Z + aA
		az = az + aA
		goto o
	}
	if 2147483646 < uint32(G) {
		H = c
		goto d
	}
	if (Z+1)&3 != 0 {
		goto p
	}
	bi = aa
	aD = c
q:
	if uint32(G) < 3 {
		H = aD
		goto d
	}
	i = bi + c + 56
	j = aD
r:
	bj = 3
	bk = j + bj
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(cW)
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(i+bj))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(cX)
	bl = 1
	bm = 2
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(i+bm))))
	*(*uint8)(unsafe.Add(a, uint32(j+bl))) = uint8(cY)
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(i+bl))))
	*(*uint8)(unsafe.Add(a, uint32(j+bm))) = uint8(cZ)
	bn = 4
	bo = j + bn
	if bk != Z {
		i = i - bn
		j = bo
		goto r
	}
	H = bo
d:
	c0 = 46
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(c0)
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	bp = 1
	I = H + bp
	ac = c1
	J = 0
	aE = bp
	ad = I
s:
	bq = 10
	br = base.I32_div_u_s(ac, bq)
	c2 = ac - br*bq | 48
	*(*uint8)(unsafe.Add(a, uint32(J+(e+-4)))) = uint8(c2)
	aF = 1
	ae = J + aF
	if 9 < uint32(ac) {
		ac = br
		J = ae
		aE = aE + aF
		ad = ad + aF
		goto s
	}
	if 2147483646 < uint32(J) {
		K = I
		goto e
	}
	if (ad-H)&3 != 0 {
		goto t
	}
	bt = ae
	aI = I
u:
	if uint32(J) < 3 {
		K = aI
		goto e
	}
	k = bt + c + 56
	l = aI
v:
	bu = 3
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(k+bu))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(c4)
	bv = 1
	bw = 2
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(k+bw))))
	*(*uint8)(unsafe.Add(a, uint32(l+bv))) = uint8(c5)
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(k+bv))))
	*(*uint8)(unsafe.Add(a, uint32(l+bw))) = uint8(c6)
	bx = l + bu
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(c7)
	by = 4
	bz = l + by
	if bx != ad {
		k = k - by
		l = bz
		goto v
	}
	K = bz
e:
	c8 = 46
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(c8)
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	bA = 1
	L = K + bA
	ag = c9
	N = 0
	aJ = bA
	ah = L
w:
	bB = 10
	bC = base.I32_div_u_s(ag, bB)
	da = ag - bC*bB | 48
	*(*uint8)(unsafe.Add(a, uint32(N+(e+-4)))) = uint8(da)
	aK = 1
	ai = N + aK
	if 9 < uint32(ag) {
		ag = bC
		N = ai
		aJ = aJ + aK
		ah = ah + aK
		goto w
	}
	if 2147483646 < uint32(N) {
		O = L
		goto f
	}
	if (ah-K)&3 != 0 {
		goto x
	}
	bE = ai
	aN = L
y:
	if uint32(N) < 3 {
		O = aN
		goto f
	}
	n = bE + c + 56
	o = aN
z:
	bF = 3
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(n+bF))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(dc)
	bG = 1
	bH = 2
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(n+bH))))
	*(*uint8)(unsafe.Add(a, uint32(o+bG))) = uint8(dd)
	de = int32(*(*uint8)(unsafe.Add(a, uint32(n+bG))))
	*(*uint8)(unsafe.Add(a, uint32(o+bH))) = uint8(de)
	bI = o + bF
	df = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(df)
	bJ = 4
	bK = o + bJ
	if bI != ah {
		n = n - bJ
		o = bK
		goto z
	}
	O = bK
f:
	dg = 46
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(dg)
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	bL = 1
	P = O + bL
	ak = dh
	Q = 0
	aO = bL
	al = P
A:
	bM = 10
	bN = base.I32_div_u_s(ak, bM)
	di = ak - bN*bM | 48
	*(*uint8)(unsafe.Add(a, uint32(Q+(e+-4)))) = uint8(di)
	aP = 1
	am = Q + aP
	if 9 < uint32(ak) {
		ak = bN
		Q = am
		aO = aO + aP
		al = al + aP
		goto A
	}
	if 2147483646 < uint32(Q) {
		aT = P
		goto g
	}
	if (al-O)&3 != 0 {
		goto B
	}
	bP = am
	aS = P
C:
	if uint32(Q) < 3 {
		aT = aS
		goto g
	}
	p = bP + c + 56
	q = aS
D:
	bQ = 3
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(p+bQ))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dk)
	bR = 1
	bS = 2
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(p+bS))))
	*(*uint8)(unsafe.Add(a, uint32(q+bR))) = uint8(dl)
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(p+bR))))
	*(*uint8)(unsafe.Add(a, uint32(q+bS))) = uint8(dm)
	bT = q + bQ
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(dn)
	bU = 4
	bV = q + bU
	if al != bT {
		p = p - bU
		q = bV
		goto D
	}
	aT = bV
g:
	aU = aT - c
	if uint32(aU) < 46 {
		goto E
	}
	bc = 0
h:
	if bc == 0 {
		goto F
	}
	V = Fn27955(m, d+16)
	a = m.M
	W = Fn9485(m, V&-8+24)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(W))) = 94489280513
	cH = W + 16
	if V != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	dT = 0
	*(*uint8)(unsafe.Add(a, uint32(V+cH))) = uint8(dT)
b:
	m.G0 = d + 80
	return
a:
	return
m:
	cN = *(*int32)(unsafe.Add(a, _consts[69]))
	Fn9536(m, cN, 1, 8749601, 0)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto b
i:
	if bb != 0 {
		goto I
	}
J:
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(ax+cG))) = uint8(dO)
	bc = ax
	goto h
E:
	bb = aU + 1
	cG = aU
	goto i
j:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if do|dp != 0 {
		goto K
	}
	if ao < 0 {
		goto L
	}
	b0 = ao
M:
	t = s
	aW = aV
	u = r + 1
	ap = b0
N:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if dr|ds != 0 {
		goto O
	}
	if ap < 0 {
		goto P
	}
	b3 = ap
Q:
	v = t
	aX = aW
	w = u + 1
	aq = b3
R:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if du|dv != 0 {
		goto S
	}
	if aq < 0 {
		goto T
	}
	b6 = aq
U:
	x = v
	aY = aX
	y = w + 1
	ar = b6
V:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	if dx|dy != 0 {
		goto W
	}
	if ar < 0 {
		goto X
	}
	b9 = ar
Y:
	z = x
	aZ = aY
	A = y + 1
	as = b9
Z:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if dA|dB != 0 {
		goto aa
	}
	if as < 0 {
		goto ab
	}
	cc = as
ac:
	B = z
	a0 = aZ
	C = A + 1
	at = cc
ad:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	if dD|dE != 0 {
		goto ae
	}
	if at < 0 {
		goto af
	}
	cf = at
ag:
	R = B
	cg = a0
	S = C + 1
	ch = cf
ah:
	dG = base.B2i32(uint32(R) < uint32(S))
	if uint32(R) < uint32(S) {
		goto ai
	}
	ci = cg
aj:
	if uint32(R) < uint32(S) {
		goto ak
	}
	a1 = R
al:
	if uint32(a1) < 2 {
		goto am
	}
	au = ci
an:
	cj = au + a1
	g = c
	h = ay
ao:
	if au == h {
		goto ap
	}
	if h == 0 {
		f = g
		goto k
	}
	if base.B2i32(h == cj)&base.B2i32(0 <= au) != 0 {
		f = g
		goto k
	}
	dI = 58
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dI)
	f = g + 1
k:
	a2 = 1
	ck = b + h<<(uint(a2)%32)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(ck+a2))))
	a3 = av & 15
	if uint32(a3) < 10 {
		goto aq
	}
	cl = a3 + 87
ar:
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(cl)
	if uint32(av|D<<8) < 16 {
		T = a2
		U = f
		goto c
	}
	cm = int32(uint32(av) >> 4)
	if uint32(av) < 160 {
		goto as
	}
	cn = cm + 87
at:
	*(*uint8)(unsafe.Add(a, uint32(c)+61)) = uint8(cn)
	if D == 0 {
		goto au
	}
	a4 = D & 15
	if uint32(a4) < 10 {
		goto av
	}
	co = a4 + 87
aw:
	*(*uint8)(unsafe.Add(a, uint32(c)+62)) = uint8(co)
	if uint32(D) < 16 {
		goto ax
	}
	cp = 4
	cq = int32(uint32(D) >> (uint(cp) % 32))
	if uint32(D) < 160 {
		goto ay
	}
	cr = cq + 87
az:
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(cr)
	T = cp
	U = f + 3
c:
	cs = U - f
	ct = (cs + 1) & 3
	if ct != 0 {
		goto aA
	}
	a8 = f
	cy = T
aB:
	if uint32(cs) < 3 {
		aw = a8
		a9 = h
		goto l
	}
	E = a8
	F = cy + (e + -8)
aC:
	cz = 3
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(F+cz))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(dK)
	cA = 1
	cB = 2
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(F+cB))))
	*(*uint8)(unsafe.Add(a, uint32(E+cA))) = uint8(dL)
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(F+cA))))
	*(*uint8)(unsafe.Add(a, uint32(E+cB))) = uint8(dM)
	cC = E + cz
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(cC))) = uint8(dN)
	cD = 4
	cE = E + cD
	if cC != U {
		E = cE
		F = F - cD
		goto aC
	}
	aw = cE
	a9 = h
l:
	cF = a9 + 1
	if cF < 8 {
		g = aw
		h = cF
		goto ao
	}
	ba = aw - c
	if uint32(ba) < 46 {
		bb = ba
		cG = ba
		goto i
	}
	bc = 0
	goto h
aD:
	if X != 0 {
		goto aE
	}
	bW = 2
aF:
	bX = 0
	aV = -1
	r = bW
	ao = base.B2i32(X != bX)
	s = bX
	goto j
n:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	X = cP | cQ
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if cR|cS == 0 {
		goto aD
	}
	bd = -1
	if X != 0 {
		goto aG
	}
	be = 0
aH:
	aV = be
	r = ay
	ao = bd
	s = base.B2i32(X == 0)
	goto j
aG:
	be = bd
	goto aH
p:
	aB = 0
	aC = e + -5
aI:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aa+aC))))
	*(*uint8)(unsafe.Add(a, uint32(aB+c))) = uint8(cV)
	bh = 1
	ab = aB + bh
	if az&3 != ab {
		aB = ab
		aC = aC - bh
		goto aI
	}
	bi = aa - ab
	aD = ab + c
	goto q
t:
	aG = 0
	aH = e + -5
aJ:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(ae+aH))))
	*(*uint8)(unsafe.Add(a, uint32(aG+I))) = uint8(c3)
	bs = 1
	af = aG + bs
	if aE&3 != af {
		aG = af
		aH = aH - bs
		goto aJ
	}
	bt = ae - af
	aI = af + I
	goto u
x:
	aL = 0
	aM = e + -5
aK:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(ai+aM))))
	*(*uint8)(unsafe.Add(a, uint32(aL+L))) = uint8(db)
	bD = 1
	aj = aL + bD
	if aJ&3 != aj {
		aL = aj
		aM = aM - bD
		goto aK
	}
	bE = ai - aj
	aN = aj + L
	goto y
B:
	aQ = 0
	aR = e + -5
aL:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(am+aR))))
	*(*uint8)(unsafe.Add(a, uint32(aQ+P))) = uint8(dj)
	bO = 1
	an = aQ + bO
	if aO&3 != an {
		aQ = an
		aR = aR - bO
		goto aL
	}
	bP = am - an
	aS = an + P
	goto C
aE:
	bW = 1
	goto aF
K:
	dq = base.B2i32(uint32(s) < uint32(r))
	if uint32(s) < uint32(r) {
		goto aM
	}
	bY = s
aN:
	if uint32(s) < uint32(r) {
		goto aO
	}
	bZ = aV
aP:
	t = bY
	aW = bZ
	u = 0
	ap = -1
	goto N
aM:
	bY = r
	goto aN
aO:
	bZ = ao
	goto aP
L:
	b0 = 2
	goto M
O:
	dt = base.B2i32(uint32(t) < uint32(u))
	if uint32(t) < uint32(u) {
		goto aQ
	}
	b1 = t
aR:
	if uint32(t) < uint32(u) {
		goto aS
	}
	b2 = aW
aT:
	v = b1
	aX = b2
	w = 0
	aq = -1
	goto R
aQ:
	b1 = u
	goto aR
aS:
	b2 = ap
	goto aT
P:
	b3 = 3
	goto Q
S:
	dw = base.B2i32(uint32(v) < uint32(w))
	if uint32(v) < uint32(w) {
		goto aU
	}
	b4 = v
aV:
	if uint32(v) < uint32(w) {
		goto aW
	}
	b5 = aX
aX:
	x = b4
	aY = b5
	y = 0
	ar = -1
	goto V
aU:
	b4 = w
	goto aV
aW:
	b5 = aq
	goto aX
T:
	b6 = 4
	goto U
W:
	dz = base.B2i32(uint32(x) < uint32(y))
	if uint32(x) < uint32(y) {
		goto aY
	}
	b7 = x
aZ:
	if uint32(x) < uint32(y) {
		goto a0
	}
	b8 = aY
a1:
	z = b7
	aZ = b8
	A = 0
	as = -1
	goto Z
aY:
	b7 = y
	goto aZ
a0:
	b8 = ar
	goto a1
X:
	b9 = 5
	goto Y
aa:
	dC = base.B2i32(uint32(z) < uint32(A))
	if uint32(z) < uint32(A) {
		goto a2
	}
	ca = z
a3:
	if uint32(z) < uint32(A) {
		goto a4
	}
	cb = aZ
a5:
	B = ca
	a0 = cb
	C = 0
	at = -1
	goto ad
a2:
	ca = A
	goto a3
a4:
	cb = as
	goto a5
ab:
	cc = 6
	goto ac
ae:
	dF = base.B2i32(uint32(B) < uint32(C))
	if uint32(B) < uint32(C) {
		goto a6
	}
	cd = B
a7:
	if uint32(B) < uint32(C) {
		goto a8
	}
	ce = a0
a9:
	R = cd
	cg = ce
	S = 0
	ch = -1
	goto ah
a6:
	cd = C
	goto a7
a8:
	ce = at
	goto a9
af:
	cf = 7
	goto ag
ai:
	ci = ch
	goto aj
ak:
	a1 = S
	goto al
am:
	au = -1
	goto an
ap:
	dH = 14906
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(dH)
	aw = g + 2
	a9 = cj - 1
	goto l
aq:
	cl = a3 | 48
	goto ar
as:
	cn = cm | 48
	goto at
au:
	T = 2
	U = f + 1
	goto c
av:
	co = a4 | 48
	goto aw
ax:
	T = 3
	U = f + 2
	goto c
ay:
	cr = cq | 48
	goto az
aA:
	a5 = f
	a6 = T
	cu = ct
ba:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(a6+(e+-5)))))
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(dJ)
	a7 = 1
	cv = a5 + a7
	cw = a6 - a7
	cx = cu - a7
	if cx != 0 {
		a5 = cv
		a6 = cw
		cu = cx
		goto ba
	}
	a8 = cv
	cy = cw
	goto aB
I:
	base.MemoryCopy(m, ax, c, bb)
	goto J
F:
	dP = *(*int32)(unsafe.Add(a, _consts[69]))
	dQ = Fn9980(m, dP, 8590594, 0)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto b
G:
	base.MemoryCopy(m, cH, d+16, V)
	goto H
}
func Fn6659(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, v, w, h, i, j, k, l, n, o, e, x, p, y, z, b int32
	var q, c, r, A, f, s, B, C, D, E, d, t, F, u int32
	g = 0
	v = Fn6635(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h&33554432 != 0 {
		goto d
	}
	n = l0
	o = h
e:
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	if o&16777216 == 0 {
		goto f
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if p == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b = z
	q = p
	c = g
	r = g
i:
	if y&4 != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = A
	s = b + 24
k:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch B {
	case 0:
		d = c
		goto a
	default:
	case 12:
		goto l
	}
b:
	d = c + 1
a:
	t = q - 1
	if t != 0 {
		b = s
		q = t
		c = d
		r = f
		goto i
	}
	u = d
m:
	return u
c:
	return 0
d:
	i = l0
n:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = j - 56
	l = *(*int32)(unsafe.Add(a, uint32(j-32)))
	if l&33554432 != 0 {
		i = k
		goto n
	}
	n = k
	o = l
	goto e
o:
	F = *(*int32)(unsafe.Add(a, uint32(e)+24))
	u = F
	goto m
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if x != 8 {
		goto o
	}
	goto g
h:
	return 0
j:
	f = r
	s = b + 16
	goto k
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if D == 0 {
		d = c
		goto a
	}
	if f == 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if E == 0 {
		d = c
		goto a
	}
	goto b
	goto b
}
func Fn6745(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, c, k, l, b, n, o, p, q, r, f, g, h, s, t, d int32
	var e, u, i, v int32
	j = m.G0
	c = j - 4096
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(b-4148)))
	if n != 1 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b-4152)))
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b-4104))))
	if p == 0 {
		goto a
	}
	q = Fn6721(m, b-4168)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == -1 {
		goto c
	}
a:
	f = *(*int32)(unsafe.Add(a, uint32(b-4156)))
	if f == 0 {
		goto f
	}
	h = f
g:
	s = Fn11807(m, h+16, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		goto d
	}
	d = Fn27955(m, c)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	i = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(d+i))) = uint8(v)
c:
	m.G0 = c + 4096
	return
e:
	Fn9523(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
b:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
f:
	g = *(*int32)(unsafe.Add(a, uint32(b-4152)))
	if g == 0 {
		goto d
	}
	h = g
	goto g
h:
	base.MemoryCopy(m, i, c, d)
	goto i
}
func Fn6776(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, b, p, e, q, f, g, d, h, r, s, t, i, c, u int32
	var v, j, w, k, x, y, z, A, B, l, C int32
	_ = A
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(b-4128)))
	if p == 0 {
		goto f
	}
	f = l0 + 16
	g = b - 4168
	d = b - 4096
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == 0 {
		goto g
	}
	c = h
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if u&64 != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	j = v - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
c:
	k = b - 4104
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if x != 0 {
		goto i
	}
j:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b-4144))))
	if z&2 != 0 {
		goto k
	}
d:
	l = b - 4088
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = C + 1
l:
	return
e:
	Fn9523(m)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return
	}
a:
	return
f:
	e = 0
	Fn11869(m, e, 8894106, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
g:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b-4104))))
	if r != 0 {
		goto c
	}
	s = Fn6768(m, f, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i == 0 {
		goto c
	}
	c = i
	goto h
i:
	Fn11796(m, b-4112)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto j
k:
	A = Fn6768(m, f, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6790(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, d, k, l, n, e, o, f, p, g, c, q, r, h, s int32
	var i, t, u, v, w, x, y, z int32
	j = m.G0
	b = j - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	l = Fn9560(m, k, 8701652, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	e = d - 4128
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == 0 {
		goto d
	}
	g = d - 4096
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c != 0 {
		goto e
	}
f:
	i = d - 4104
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if t != 0 {
		goto g
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = Fn9248(m, v, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
b:
	m.G0 = b + 16
	return
a:
	return
d:
	f = 0
	Fn11869(m, f, 8894106, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if q&64 != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto f
g:
	Fn11796(m, d-4112)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto h
}
func Fn6814(m *base.Module, l0 int32) {
	a := m.M
	var b, k, e, f, l, n, d, c, g, o, h, p, i, q, r, s int32
	var t, j, u, v, w int32
	_ = l
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if e != 0 {
		goto e
	}
f:
	d = b - -64
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c != 0 {
		goto g
	}
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if i != 0 {
		goto i
	}
j:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(s)
k:
	if k&4096 == 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if t != 46 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if j == 0 {
		goto d
	}
	if j != 46 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	if u == 0 {
		goto d
	}
a:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if v != 0 {
		goto l
	}
m:
	return
e:
	f = 0
	l = Fn9248(m, e, f, f)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto f
	}
b:
	return
g:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g&64 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	h = o - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	if g&128 != 0 {
		goto n
	}
	Fn9438(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto h
n:
	Fn27978(m, c)
	a = m.M
	goto c
i:
	q = Fn9263(m, i, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		goto k
	}
	goto j
l:
	Fn11796(m, l0+72)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	goto m
}
func Fn6866(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, h, i, j, k, l, n, d, o, p, q, r, s, b, t, f int32
	var u, v, w, c, x, g, y, z, A, B int32
	var C, D int64
	_ = q
	if l1 == 0 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if i == 4 {
		goto d
	}
	k = Fn6863(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[59]))
	if n != 0 {
		goto b
	}
	d = k
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(o) <= uint32(d) {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = s + d<<4
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if t != 0 {
		goto g
	}
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if v != 0 {
		goto i
	}
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(b))) = D
b:
	return
c:
	e = 0
	Fn11869(m, e, 8414791, e)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = j
	goto e
f:
	p = *(*int32)(unsafe.Add(a, _consts[70]))
	q = Fn9980(m, p, 8844935, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
g:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u + 1
	goto h
i:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = C
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	g = x - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z&-1008 != 0 {
		goto b
	}
	Fn11207(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
j:
	Fn11795(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
}
func Fn7191(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, q, c, j, r, k, s, l, t, u, b, n, o, p, v, d int32
	var w, x, y, z, A, B, e, f, g, h, C, D, E, F int32
	var G int64
	i = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	j = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != j {
		goto d
	}
	l = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 10 {
		goto e
	}
	b = l
f:
	n = 1
	o = 6
	p = 9
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if v != 7 {
		e = o
		f = b
		g = p
		h = n
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(w) < 2 {
		goto b
	}
	x = Fn11278(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if z&64 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A - 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if B == 7 {
		goto b
	}
	e = o
	f = b
	g = p
	h = n
c:
	Fn9525(m, g, h, 0, e, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	return
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 22788336
	D = Fn4972(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	G = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = G
	Fn7190(m, c, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto g
d:
	k = 1
	Fn9524(m, k, k)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		e = 0
		f = i
		g = j
		h = i
		goto c
	}
a:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	b = u + 8
	goto f
}
func Fn7290(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, y, k, z, e, A, B, l, n, C, o, p, q, r, D int32
	var s, t, f, g, h, E, u, b, c, F, d, G, v, w, x, H int32
	var I, J, K, L int32
	_ = K
	i = 0
	j = 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != j {
		goto f
	}
	e = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto g
	}
	l = 1
	n = Fn9542(m, e, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if n != 0 {
		s = n
		goto b
	}
	o = e
	p = 9
	q = l
	r = 4
h:
	Fn9525(m, p, q, 0, r, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
b:
	t = *(*int32)(unsafe.Add(a, _consts[71]))
	if t != 0 {
		goto i
	}
j:
	b = 0
c:
	c = Fn9958(m, s, b, 512)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if v&65280 == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w&15 != 8 {
		goto k
	}
	x = 0
l:
	if x == 0 {
		goto m
	}
	Fn11800(m, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
e:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if J != 11 {
		goto d
	}
	K = Fn10028(m, l1, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	return
f:
	k = 1
	Fn9524(m, k, k)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		o = i
		p = j
		q = i
		r = 0
		goto h
	}
a:
	return
g:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	s = B
	goto b
i:
	f = t
n:
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != 0 {
		goto o
	}
p:
	u = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if u != 0 {
		f = u
		goto n
	}
	goto j
o:
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if E != 1 {
		b = h
		goto c
	}
	if h != 0 {
		b = h
		goto c
	}
	goto p
k:
	x = w & 128
	goto l
m:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
	goto e
}
func Fn7597(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, i, b, j, k, l, d, g, e, n, c, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, h, D, E, F int32
	_, _, _, _, _, _, _, _ = k, p, s, u, x, z, B, E
	f = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[72]))
	if j == f {
		goto d
	}
e:
	if 0 < l0 {
		goto f
	}
g:
	D = *(*int32)(unsafe.Add(a, _consts[72]))
	if D == 0 {
		goto h
	}
b:
	m.G0 = b + 16
	return
d:
	k = Fn8985(m, 9154821, 14)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto e
	}
a:
	return
f:
	d = f
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 4
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e != 0 {
		goto j
	}
k:
	c = 9298503
l:
	o = *(*int32)(unsafe.Add(a, _consts[72]))
	if o == 0 {
		goto m
	}
	w = Fn27955(m, c)
	a = m.M
	x = Fn8985(m, c, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d < l0-1 {
		goto n
	}
	B = Fn8985(m, 9355080, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	h = d + 1
	if l0 != h {
		d = h
		goto i
	}
	goto g
j:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if n != 0 {
		c = e
		goto l
	}
	goto k
m:
	p = Fn8985(m, 9139360, 4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn27955(m, c)
	a = m.M
	s = Fn8985(m, c, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn8985(m, 9139365, 5)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
n:
	z = Fn8985(m, 9295112, 4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
h:
	E = Fn8985(m, 9328695, 6)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7674(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, f, q, g, r, h, c, s, i, t, u, j, k, l, n int32
	var v, w, d, x, e, o int32
	var y float64
	p = m.G0
	b = p - 16
	m.G0 = b
	f = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != f {
		goto d
	}
	c = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s&254 == 4 {
		goto e
	}
	i = 1
	t = Fn9552(m, c, b+12, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t != 0 {
		goto f
	}
	j = i
	k = c
	l = 9
	n = 22
g:
	Fn9525(m, l, j, 0, n, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
c:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if x == 4 {
		goto h
	}
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_abs(y)
	goto a
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = w
	goto c
d:
	g = 1
	Fn9524(m, g, g)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		h = 0
		j = h
		k = 0
		l = f
		n = h
		goto g
	}
b:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = c
	goto c
h:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != -2147483648 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		o = e >> 31
		*(*int32)(unsafe.Add(a, uint32(l1))) = e ^ o - o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4746794007248502784
	goto a
}
func Fn7748(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, E, j, r, s, F, k, d, b, G, t, u, H, v, I, J int32
	var l, n, K, w, o, x, g, h, L, y, N, O, z, p, A, q int32
	var e, P, Q, f, B, R, C, S, D, T, U, c int32
	_, _ = H, I
	i = 0
	if l0 == i {
		c = l1
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(E) < 3 {
		c = l1
		goto a
	}
	j = l0 + 17
	r = 36
	s = Fn27947(m, j, r)
	a = m.M
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if F == r {
		goto i
	}
	k = 0
j:
	if k == 0 {
		c = l1
		goto a
	}
	d = k - j
	b = Fn9485(m, d&-8+24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	t = b + 16
	if d != 0 {
		goto k
	}
l:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(d+t))) = uint8(u)
	H = 25562016
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v == u {
		goto m
	}
	l = v
n:
	n = *(*int32)(unsafe.Add(a, _consts[73]))
	K = *(*int32)(unsafe.Add(a, _consts[74]))
	w = *(*int32)(unsafe.Add(a, uint32(n+(K|l)<<2)))
	if w == -1 {
		goto o
	}
	o = w + n
	x = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if x == b {
		q = o
		goto e
	}
	g = o
	h = x
p:
	L = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if L != l {
		goto c
	}
	if h == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if y != N {
		goto c
	}
	O = Fn27942(m, h+16, b+16, y)
	a = m.M
	if O == 0 {
		q = g
		goto e
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if z == -1 {
		goto q
	}
	p = z + n
	A = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if A != b {
		g = p
		h = A
		goto p
	}
	q = p
e:
	e = q
f:
	if e == 0 {
		f = i
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if P != 13 {
		f = i
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	f = Q
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if B&64 != 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	C = R - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto d
	}
	if B&128 != 0 {
		goto r
	}
	Fn9438(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
d:
	if f == 0 {
		c = l1
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if D != 0 {
		goto s
	}
h:
	c = f
a:
	return c
i:
	k = s
	goto j
b:
	return 0
k:
	base.MemoryCopy(m, t, j, d)
	goto l
m:
	I = Fn11765(m, b)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = J
	goto n
o:
	e = 0
	goto f
q:
	e = 0
	goto f
r:
	Fn27978(m, b)
	a = m.M
	goto d
s:
	T = m.T0[D].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T == 0 {
		c = l1
		goto a
	}
	goto h
	goto h
}
func Fn7802(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, e, r, f, s, g, h, i, t, j, k, l, n, u, c int32
	var v, w, x, y, d, z, A, B, C, o, D, p, E, F int32
	q = m.G0
	b = q - 16
	m.G0 = b
	e = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != e {
		goto d
	}
	h = l0 + 48
	i = 9
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == i {
		goto e
	}
	j = 14
	k = i
	l = h
	n = 1
f:
	Fn9525(m, k, n, 0, j, l)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
e:
	c = Fn7794(m, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	x = Fn11253(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z != 6337 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn9628(m, A, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn9579(m, l1, 8664091, 12, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	o = c + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if D != 0 {
		goto h
	}
i:
	Fn9579(m, l1, 8524245, 7, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
d:
	f = 1
	Fn9524(m, f, f)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		g = 0
		j = g
		k = e
		l = 0
		n = g
		goto f
	}
a:
	return
g:
	Fn9532(m, 1, 8433560, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
h:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
	goto i
}
func Fn7805(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, u, v, w, n, f, o, p, x, g, q, r, s, t, h int32
	var i, j, k, y, z, b, c, A, B, C, D, E, l, F int32
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(e) {
		goto g
	}
	if e == 0 {
		goto h
	}
	n = l0 + 48
	f = 7
	o = 9
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p != f {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	g = x
j:
	q = 2
	r = 0
	if e != q {
		b = r
		goto b
	}
	s = l0 - -64
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if t == 7 {
		goto k
	}
	if t == 1 {
		b = r
		goto b
	}
	h = s
	i = f
	j = q
	k = o
e:
	Fn9525(m, k, j, 0, i, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
c:
	return
d:
	F = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	goto c
b:
	c = Fn9266(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if g != 0 {
		goto l
	}
f:
	if b == 0 {
		l = c
		goto d
	}
	D = Fn7799(m, c, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto c
	}
	l = c
	goto d
k:
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	b = z
	goto b
g:
	Fn9524(m, 0, 2)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		h = d
		i = d
		j = d
		k = 1
		goto e
	}
a:
	return
h:
	v = Fn9266(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = v
	goto d
i:
	if p == 1 {
		g = 0
		goto j
	}
	h = n
	i = f
	j = 1
	k = o
	goto e
l:
	B = Fn7796(m, c, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto c
	}
	goto f
	goto f
}
func Fn7855(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, y, b, z, A, i, j, B, c, C, k, d, D, E int32
	var l, n, F, e, G, o, p, q, H, I, r, s, t, u, v, w int32
	var x, J int32
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g-3) <= 4294967293 {
		goto d
	}
	b = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto e
	}
	i = 1
	j = Fn9542(m, b, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if j == 0 {
		s = b
		t = i
		goto b
	}
	c = j
f:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 1 {
		goto g
	}
	d = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 6 {
		goto h
	}
	l = 2
	n = Fn9542(m, d, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if n == 0 {
		s = d
		t = l
		goto b
	}
	e = n
i:
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	o = e + 16
	p = G
j:
	q = Fn7854(m, c+16, C, o, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	I = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if I&64 != 0 {
		goto k
	}
	r = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	return
c:
	Fn9525(m, u, w, 0, x, v)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
d:
	h = 1
	Fn9524(m, h, 2)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		u = h
		v = f
		w = f
		x = 0
		goto c
	}
a:
	return
b:
	u = 9
	v = s
	w = t
	x = 4
	goto c
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	c = A
	goto f
g:
	k = 0
	o = k
	p = k
	goto j
h:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	e = E
	goto i
k:
	r = 6
	goto l
}
func Fn8071(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, h, u, i, v, e, w, j, k, x, y, l, n, o, p int32
	var z, A, q, r, B, f, g, c, d, C, s, D int32
	t = m.G0
	b = t - 16
	m.G0 = b
	h = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != h {
		goto c
	}
	e = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 4 {
		goto d
	}
	k = 1
	x = Fn9548(m, e, b+12, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto e
	}
	l = k
	n = e
	o = 9
f:
	p = 0
	Fn9525(m, o, l, p, p, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
g:
	m.G0 = b + 16
	return
b:
	r = q - 260
	if uint32(r) <= 151 {
		goto h
	}
	f = 0
i:
	if f != 0 {
		goto j
	}
	g = 9067942
k:
	c = Fn27955(m, g)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	s = d + 16
	if c != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(c+s))) = uint8(D)
	goto g
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = A
	goto b
c:
	i = 1
	Fn9524(m, i, i)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		l = 0
		n = 0
		o = h
		goto f
	}
a:
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	q = j
	goto b
h:
	B = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[75])))
	f = B
	goto i
j:
	g = f
	goto k
l:
	base.MemoryCopy(m, s, g, c)
	goto m
}
func Fn8236(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, n, f, o, p, q, r, h, i, g, s, j, t, d, u, v int32
	var w, x, e, y, z, A, B, k, l, c int32
	b = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if n == b {
		c = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
		c = b
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o != 0 {
		c = b
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p != 0 {
		c = b
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q != 0 {
		c = b
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		c = b
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(i) <= uint32(h) {
		c = b
		goto a
	}
	g = h
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if s != 58 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l1, 16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if d != 0 {
		goto e
	}
	l = 0
f:
	c = l
a:
	return c
d:
	j = g + 1
	if i != j {
		g = j
		goto c
	}
	c = b
	goto a
b:
	return 0
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if w == 1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 9225379
	*(*int32)(unsafe.Add(a, uint32(d))) = 9225378
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d
	k = 1
i:
	l = k
	goto f
g:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l1, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if e != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.T0[A].(func(*base.Module, int32, int32))(m, l1, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	k = 0
	goto i
j:
	z = 46
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	goto h
}
func Fn8317(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, h, p, q, i, r, s, t, j, d, k, u, c, v, w int32
	var e, x, y, f, z, A, g, B, C, l, D, n, E, F int32
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 280
	if l1 != 0 {
		goto d
	}
	d = h
	k = 2
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if u&4 == 0 {
		f = d
		goto c
	}
	c = Fn9469(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	base.MemoryCopy(m, c, w, int32(156))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if x&64 != 0 {
		f = c
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
	f = c
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	g = 0
	Fn10032(m, f, z, A, g, 2, b, g, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if C == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	n = D - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9438(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	return
d:
	p = Fn27955(m, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = Fn8306(m, l1, p, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	s = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if t&64 != 0 {
		goto f
	}
	j = 262
g:
	d = s
	k = j
	goto e
b:
	return
f:
	j = 6
	goto g
}
func Fn8434(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, i, j, k, e, l, n, o, p, f, g, q, r, s int32
	var t, u, v, h int32
	d = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c+-48))) = c + -8
	*(*int32)(unsafe.Add(a, uint32(c+-44))) = c + -20
	*(*int32)(unsafe.Add(a, uint32(c+-40))) = c + -12
	*(*int32)(unsafe.Add(a, uint32(c+-36))) = c + -24
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -16
	if j == 8 {
		goto c
	}
	e = d
d:
	l = Fn9561(m, i, e, 9287293, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	f = *(*int32)(unsafe.Add(a, uint32(p-8)))
	if f == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	u = Fn13143(m, f, r, s, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto f
	}
	h = 3
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
b:
	m.G0 = b - -64
	return
c:
	e = l0 + 16
	goto d
a:
	return
e:
	g = 0
	Fn11869(m, g, 8490453, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	h = 2
	goto g
}
func Fn8480(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, i, j, k, l, n, o, b, p, f, q, d, r, s, t int32
	var u, v, w, x, y, g, z, A, B, C, D, e int32
	var E, F, G, H, I int64
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	j = Fn9560(m, i, 8622652, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, _consts[77]))
	b = Fn11502(m, n, 8396871, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	f = 2
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q == 0 {
		e = f
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+8))
	F = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(F) <= uint64(E) {
		e = f
		goto b
	}
	d = Fn9465(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int64)(unsafe.Add(a, uint32(b)+8))
	t = Fn27664(m, s, G, 0, d+8)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int64)(unsafe.Add(a, uint32(b)+8))
	g = Fn27577(m, y, H, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if g == 0 {
		goto d
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I + 1
	A = *(*int32)(unsafe.Add(a, _consts[78]))
	B = Fn11500(m, d, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	e = 265
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
c:
	m.G0 = c + 16
	return
a:
	return
d:
	Fn9438(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = f
	goto b
}
func Fn8511(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, n, b, o, p, q, r, h, f, s, i, j, k, t, u, e int32
	var c, d, v, l, w int32
	var x int64
	g = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 12
	p = Fn9560(m, o, 8701652, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(r-32)))
	if h != 0 {
		goto c
	}
d:
	Fn11873(m, 8490889, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
e:
	x = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = f + 8
	k = Fn27541(m, f, x, i, j)
	a = m.M
	if k == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)+48))
	u = Fn27671(m, t, 0, i, j)
	a = m.M
	e = u
g:
	if e != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
c:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if f != 0 {
		goto e
	}
	goto d
f:
	e = 0
	goto g
h:
	c = Fn27955(m, e)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	l = d + 16
	if c != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(c+l))) = uint8(w)
	goto b
i:
	base.MemoryCopy(m, l, e, c)
	goto j
}
func Fn8526(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, z, A, B, C, D, h, c, E, F, l, G, H, I int32
	var J, d, K, L, N, n, o, O, p, P, f, i, Q, q, R, S int32
	var r, j, e, s, T, t, g, u, v int32
	var k, w, U int64
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	z = Fn9560(m, y, 8701611, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if B == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(D-32)))
	if h != 0 {
		goto g
	}
h:
	Fn11873(m, 8490889, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
f:
	Fn9538(m, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	if F == 1 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = Fn27593(m, c, H, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if k < 0 {
		goto k
	}
	w = int64(*(*int32)(unsafe.Add(a, uint32(b)+20)))
	J = m.G0
	d = J - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = w
	K = Fn27542(m, w, d+4, c+8)
	a = m.M
	if K < 0 {
		goto l
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	n = d + 8
	o = 0
	O = Fn27541(m, c, k, o, o)
	a = m.M
	if O != 0 {
		goto m
	}
	t = -1
n:
	g = t
c:
	u = g
o:
	m.G0 = d + 16
	if u != 0 {
		goto p
	}
	v = 3
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c != 0 {
		goto i
	}
	goto h
j:
	l = 0
	Fn11869(m, l, 8915667, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	u = -1
	goto o
m:
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if p&2 != 0 {
		goto r
	}
	if p&8 != 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+64))
	f = P + base.I32_wrap_i64(k)<<4
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i == 0 {
		goto d
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(i)+84)))
	if Q != 1 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if q != 0 {
		goto t
	}
u:
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if S != 0 {
		goto d
	}
	Fn27552(m, c+8, 28, 0)
	a = m.M
	g = -1
	goto c
r:
	Fn27552(m, c+8, 25, 0)
	a = m.M
	g = -1
	goto c
s:
	Fn27552(m, c+8, 34, 0)
	a = m.M
	g = -1
	goto c
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if r != 0 {
		e = r
		goto e
	}
	j = Fn27535(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	if j != 0 {
		e = j
		goto e
	}
	Fn27552(m, c+8, 14, 0)
	a = m.M
	g = -1
	goto c
t:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if R&64 != 0 {
		goto d
	}
	goto u
e:
	*(*uint16)(unsafe.Add(a, uint32(e)+22)) = uint16(N)
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(L)
	if n != 0 {
		goto v
	}
	s = 0
w:
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(s)
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = T | 32
	t = 0
	goto n
v:
	U = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = U
	s = 1
	goto w
p:
	v = 2
	goto q
}
func Fn8531(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, k, c, d, l, n, e, o, p, q, r, s int32
	var t, u, v, w, x, y, f int32
	var z int64
	g = m.G0
	b = g - 96
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	i = Fn9560(m, h, 8514385, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(k-32)))
	if c != 0 {
		goto c
	}
d:
	Fn11873(m, 8490889, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
a:
	return
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if n == 1 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if p == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if r == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	u = Fn27663(m, d, t, 0, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto i
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	x = Fn27571(m, d, z, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto j
	}
	f = 3
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	goto b
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto e
	}
	goto d
f:
	e = 0
	Fn11869(m, e, 8915667, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
g:
	Fn9538(m, 2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
h:
	Fn9538(m, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	f = 2
	goto k
}
func Fn8563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, x, y, z, A, b, o, p, c, q, r, f, g, s int32
	var h, i, t, u, d, v, B, j, k, C, w int32
	var D int64
	e = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if e != 0 {
		goto c
	}
	l = 1
d:
	n = l + l1
	if l2 != 0 {
		goto e
	}
	z = Fn9485(m, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	b = z
g:
	if b != 0 {
		goto h
	}
	o = 0
i:
	if e != 0 {
		goto j
	}
	p = 0
k:
	c = p + b
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if q == 0 {
		d = c
		goto b
	}
	if l1 == 0 {
		d = c
		goto b
	}
	r = 1
	f = l0 + r
	g = c
	s = q
	h = l1 - r
l:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(s)
	i = g + 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if t == 0 {
		d = i
		goto b
	}
	u = 1
	if h != 0 {
		f = f + u
		g = i
		s = t
		h = h - u
		goto l
	}
	d = i
b:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(v)
	if e == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	B = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if B != 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[81]))
	if j == 0 {
		goto a
	}
	if l2 != 0 {
		goto m
	}
	k = 81
n:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == C {
		goto a
	}
	w = j + k<<3
	D = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = D + 1
a:
	return c
c:
	l = 9
	goto d
e:
	x = Fn9436(m, n)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		b = x
		goto g
	}
f:
	return 0
h:
	o = 8
	goto i
j:
	p = o
	goto k
m:
	k = 82
	goto n
}
func Fn8583(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, b, h, n, o, p, q, r, s, i, t, u, v, w, x int32
	var y, f, z, A, c, d, B, j, C, D, k, E, g int32
	e = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	r = *(*int32)(unsafe.Add(a, uint32(q)+180))
	s = *(*int32)(unsafe.Add(a, uint32(h)+72))
	i = m.T0[s].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, h, 9, e, e, e, l0+692, n, o, p, r, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if i != 0 {
		g = i
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(u)+48))
	m.T0[v].(func(*base.Module, int32))(m, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l0, b+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if k == 0 {
		g = f
		goto b
	}
	m.T0[k].(func(*base.Module, int32))(m, b+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = f
b:
	m.G0 = b + 32
	return g
a:
	return 0
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = Fn9485(m, c&-8+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(C)
	goto d
e:
	base.MemoryCopy(m, j, A, c)
	goto f
}
func Fn8845(m *base.Module, l0 int32) {
	a := m.M
	var r, s, b, f, g, t, u, h, c, i, v, w, j, d, k, x int32
	var y, l, e, n, z, A, o, p, q, B, C, D, E int32
	r = m.G0
	m.G0 = r - 32
	s = m.G0
	if s < 0 {
		goto b
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if g != 0 {
		goto c
	}
	c = f
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if i != 0 {
		goto e
	}
	d = c
f:
	k = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if k != 0 {
		goto g
	}
	e = d
h:
	n = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if n != 0 {
		goto i
	}
	p = e
j:
	q = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if q != 0 {
		goto k
	}
l:
	E = m.G0
	m.G0 = E + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[t].(func(*base.Module, int32, int32))(m, g, b&1)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
		c = h
		goto d
	}
a:
	return
e:
	v = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[v].(func(*base.Module, int32, int32))(m, i, b&1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
	d = j
	goto f
g:
	x = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[x].(func(*base.Module, int32, int32))(m, k, b&1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = 0
	e = l
	goto h
i:
	z = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[z].(func(*base.Module, int32, int32))(m, n, b&1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = 0
	p = o
	goto j
k:
	B = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[B].(func(*base.Module, int32, int32))(m, q, b&1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = 0
	goto l
}
func Fn8877(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, n, o, f, g, c, p, q, r, s, t, u, d, b int32
	var e, v, h, w, x, i, y, z, A, B, C, D, E, F int32
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = f + 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(g) <= uint32(p) {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[84]))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = u
	b = s
e:
	e = b + 4
	if d != 0 {
		goto f
	}
	h = e
g:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(w)+52))
	i = m.T0[x].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c, n, b, h-b-4, l, o)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z != b {
		goto h
	}
i:
	if i == 0 {
		goto j
	}
b:
	F = m.G0
	m.G0 = F + 32
	return i
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	d = f
	b = q
	goto e
a:
	return 0
f:
	if d != 0 {
		goto k
	}
l:
	h = d + e
	goto g
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	base.MemoryCopy(m, e, v, d)
	goto l
h:
	A = *(*int32)(unsafe.Add(a, _consts[83]))
	m.T0[A].(func(*base.Module, int32))(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto i
j:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.T0[D].(func(*base.Module, int32, int32))(m, l0+692, 6)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9014(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, c, k, l, e, b, n, d, o, f, p, q, g, h, r, s int32
	var i, t, u, v int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[85]))
	if e == 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if b != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	g = q
	h = 6
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	r = Fn8990(m, 16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[85]))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 16
	Fn8924(m, 8703817, 8, 9241171, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
c:
	Fn9523(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d = Fn9485(m, b&-8+24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	if b != 0 {
		goto g
	}
h:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(p)
	g = d
	h = 262
	goto f
g:
	base.MemoryCopy(m, f, n, b)
	goto h
}
func Fn9188(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, o, g, p, q, r, i, s, c, j, k, t, h, l, u int32
	var v, d, w, x, n, y, e, z, A int32
	_ = v
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = -4294967296
	e = 0
c:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if z&1 != 0 {
		goto f
	}
	Fn9438(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return e
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f != 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i == -1 {
		goto h
	}
	s = Fn12021(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	c = s
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if j == 0 {
		e = c
		goto c
	}
	k = 16
	t = m.G0
	h = t - k
	m.G0 = h
	l = Fn27732(m, j+k, h+12, 25709156, 25709160, 1)
	a = m.M
	if l == -1 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, _consts[86]))
	v = Fn27728(m, l, u)
	a = m.M
j:
	m.G0 = h + 16
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if w&64 != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	n = x - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto d
	}
	Fn9438(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	e = c
	goto c
g:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if o&1 != 0 {
		goto k
	}
	q = Fn27885(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	c = q
	goto b
k:
	*(*int32)(unsafe.Add(a, _consts[54])) = 0
	g = Fn12049(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g&127 != 0 {
		c = g
		goto b
	}
	c = int32(uint32(g)>>8) & 255
	goto b
a:
	return 0
h:
	return 0
i:
	*(*int32)(unsafe.Add(a, _consts[54])) = 44
	goto j
f:
	Fn27978(m, b)
	a = m.M
	return e
}
func Fn9344(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, h, i, ag, ah, c, b, q, j, ai, r, s, e, I, t, J int32
	var u, K, v, L, N, O, w, aj, P, x, Q, R, k, ak, d, l int32
	var S, al, am, an, T, ao, U, ap, V, W, n, aq, ar, X, y, z int32
	var Y, as, at, A, B, au, Z, C, aa, o, p, av, ab, aw, ax, ac int32
	var D, ad, E, F, f, ay, G, az, ae, H, aA, g int32
	_ = as
	af = m.G0
	h = af - 16
	m.G0 = h
	i = -1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ag != 252 {
		g = i
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ah != 6 {
		g = i
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = int32(*(*int8)(unsafe.Add(a, uint32(b)+16)))
	if 57 < q {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q <= 47 {
		goto j
	}
k:
	r = b + 16
	s = h + 12
	e = 0
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	t = base.B2i32(I == 45)
	J = r + t
	u = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	if base.B2i32(u == 48)&base.B2i32(2 <= uint32(j)) != 0 {
		d = e
		goto a
	}
	K = j - t
	if 10 < K {
		d = e
		goto a
	}
	if base.B2i32(K == 10)&base.B2i32(51 <= u) != 0 {
		d = e
		goto a
	}
	v = u - 48
	*(*int32)(unsafe.Add(a, uint32(s))) = v
	if I == 45 {
		goto l
	}
	L = 1
m:
	if j != L {
		goto n
	}
	k = v
o:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ak == 45 {
		goto p
	}
	if k < 0 {
		d = e
		goto a
	}
q:
	d = 1
a:
	if d == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = 0
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if al&4 != 0 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = *(*int32)(unsafe.Add(a, uint32(U+(ap|l)<<2)))
	if V == -1 {
		y = S
		goto d
	}
	W = V
s:
	n = W + U
	aq = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aq != l {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ar != 0 {
		goto f
	}
	z = n
g:
	f = z
t:
	if f == 0 {
		g = i
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ay == 254 {
		g = i
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	H = 0
	if ae&65280 == H {
		g = H
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aA + 1
	g = H
b:
	m.G0 = h + 16
	return g
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Y == 0 {
		goto u
	}
	A = Y
v:
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(B+(au|A)<<2)))
	if Z == -1 {
		goto w
	}
	C = Z + B
	aa = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if aa == b {
		E = C
		goto h
	}
	o = C
	p = aa
x:
	av = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if av != A {
		goto e
	}
	if p == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ab != aw {
		goto e
	}
	ax = Fn27942(m, p+16, b+16, ab)
	a = m.M
	if ax == 0 {
		E = o
		goto h
	}
e:
	ac = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ac == -1 {
		goto y
	}
	D = ac + B
	ad = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ad != b {
		o = D
		p = ad
		goto x
	}
	E = D
h:
	F = E
i:
	f = F
	goto t
j:
	if q != 45 {
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if uint32((ai-58)&255) < 246 {
		goto c
	}
	goto k
l:
	L = 2
	goto m
n:
	N = t ^ -1 + j
	O = v
	w = J + 1
z:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	P = (aj - 48) & 255
	if 9 < uint32(P) {
		d = e
		goto a
	}
	x = O*10 + P
	*(*int32)(unsafe.Add(a, uint32(s))) = x
	Q = 1
	R = N - Q
	if R != 0 {
		N = R
		O = x
		w = w + Q
		goto z
	}
	k = x
	goto o
p:
	if k-1 < 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0 - k
	goto q
d:
	z = y
	goto g
r:
	am = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(l) < uint32(am) {
		goto A
	}
B:
	z = 0
	goto g
A:
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = an + l<<4
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if ao != 0 {
		y = T
		goto d
	}
	goto B
C:
	y = S
	goto d
f:
	X = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if X != -1 {
		W = X
		goto s
	}
	goto C
u:
	as = Fn11765(m, b)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = at
	goto v
w:
	F = 0
	goto i
y:
	F = 0
	goto i
}
func Fn9367(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, b, i, j, k, l, n, d, o, p, q, r, s int32
	var t, u, e, v, w, x, y int32
	_, _, _, _, _, _, _ = i, l, o, q, t, v, x
	f = m.G0
	c = f - 32
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if g == 1 {
		goto d
	}
e:
	b = *(*int32)(unsafe.Add(a, _consts[87]))
	i = Fn27911(m, 9006237, 7, 1, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if k == 1 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == -2147483648 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	q = Fn27900(m, b, 9224812, c+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if s == 1 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 2147483647 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	x = Fn27900(m, b, 9006004, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
d:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if h != 0 {
		goto b
	}
	goto e
a:
	return
f:
	l = Fn27911(m, 9224908, 4, 1, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
g:
	o = Fn27911(m, 9224817, 5, 1, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
h:
	t = Fn27911(m, 9006106, 3, 1, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
i:
	v = Fn27911(m, 9006029, 4, 1, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9430(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, D, E, i, b, F, G, H, j, I, J, K, k, f, L, l int32
	var N, O, d, n, o, p, g, q, r, P, Q, R, s, c, S, T int32
	var U, t, V, W, X, u, h, Y, v, Z, aa, e, w, x, y, z int32
	var A, B, ab, ac int32
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i = *(*int32)(unsafe.Add(a, uint32(E+l1<<5)+20))
	if i != 0 {
		goto d
	}
e:
	ac = m.G0
	m.G0 = ac + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b = i
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if F < 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	d = J
a:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	o = 24
	p = *(*int32)(unsafe.Add(a, uint32(n+l1*o)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	q = n + g*o
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if p&(r^-1) != 0 {
		goto h
	}
i:
	if d != 0 {
		b = d
		goto f
	}
	goto e
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	k = j
	f = 0
k:
	L = *(*int32)(unsafe.Add(a, uint32(f+K)))
	if L == l1 {
		goto l
	}
	l = k - 1
	if l != 0 {
		k = l
		f = f + 4
		goto k
	}
	d = 0
	goto a
g:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(b)+48))
	j = *(*int32)(unsafe.Add(a, uint32(G+H*56)+20))
	if j != 0 {
		goto j
	}
	d = 0
	goto a
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N+f)))
	d = O
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(q))) = p | r
	P = m.G0
	m.G0 = P - 32
	Q = m.G0
	if Q < 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = *(*int32)(unsafe.Add(a, uint32(R+g<<5)+20))
	if s != 0 {
		goto n
	}
o:
	ab = m.G0
	m.G0 = ab + 32
	goto i
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	c = s
p:
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if S < 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+56))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	e = W
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	x = 24
	y = *(*int32)(unsafe.Add(a, uint32(w+g*x)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+44))
	A = w + z*x
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if y&(B^-1) != 0 {
		goto r
	}
s:
	if e != 0 {
		c = e
		goto p
	}
	goto o
t:
	X = *(*int32)(unsafe.Add(a, uint32(c)+64))
	u = t
	h = 0
u:
	Y = *(*int32)(unsafe.Add(a, uint32(h+X)))
	if Y == g {
		goto v
	}
	v = u - 1
	if v != 0 {
		u = v
		h = h + 4
		goto u
	}
	e = 0
	goto b
q:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = *(*int32)(unsafe.Add(a, uint32(c)+48))
	t = *(*int32)(unsafe.Add(a, uint32(T+U*56)+20))
	if t != 0 {
		goto t
	}
	e = 0
	goto b
v:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+h)))
	e = aa
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(A))) = y | B
	Fn9430(m, l0, z)
	a = m.M
	goto s
}
func Fn9599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, c, d, k, e, l, b, n, f, g, h, o, p, q, r, s int32
	var t, i, u, v int32
	_ = q
	j = m.G0
	c = j - 16
	m.G0 = c
	d = Fn9485(m, l4&-8+24)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	e = d + 16
	if l4 != 0 {
		goto c
	}
d:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l4+e))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	b = Fn9485(m, l2&-8+24)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	f = b + 16
	if l2 != 0 {
		goto e
	}
f:
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+f))) = uint8(g)
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(h)+20))
	p = *(*int32)(unsafe.Add(a, uint32(o)+24))
	q = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, b, c, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if s&64 != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	i = t - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	Fn11796(m, c)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = c + 16
		return
	}
a:
	return
c:
	base.MemoryCopy(m, e, l3, l4)
	goto d
e:
	base.MemoryCopy(m, f, l1, l2)
	goto f
}
func Fn9709(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, f, b, g, r, h, s, i, t, u, v, c, n, w, o, j int32
	var x, y, k, z, d, A, B, C, e, l, D, p, E int32
	_, _ = t, A
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if q != 0 {
		goto d
	}
e:
	return
d:
	f = 0
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f+(l1+16)))))
	if base.B2i32(g != 92)&base.B2i32(g != 39) == 0 {
		goto g
	}
	if b == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = y + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) < uint32(z) {
		e = k
		l = b
		goto a
	}
	d = k
b:
	A = Fn11736(m, l0, d, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = d
	l = C
a:
	*(*uint8)(unsafe.Add(a, uint32(e+l+15))) = uint8(g)
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = e
	p = f + 1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(p) < uint32(E) {
		f = p
		goto f
	}
	goto e
g:
	if b == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) < uint32(s) {
		c = h
		n = b
		goto j
	}
	i = h
k:
	t = Fn11736(m, l0, i, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = i
	n = v
j:
	w = 92
	*(*uint8)(unsafe.Add(a, uint32(c+n+15))) = uint8(w)
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c
	j = c + 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(x) <= uint32(j) {
		d = j
		goto b
	}
	e = j
	l = o
	goto a
i:
	i = 1
	goto k
c:
	return
h:
	d = 1
	goto b
}
func Fn9752(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, q, e, f, r, s, b, g, h, i, t, j, d, u, k int32
	var v, l, w, x, y, n, c, z, A int32
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q | 32
	e = 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == 0 {
		c = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = s
	g = f
d:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	switch h {
	case 0:
		goto a
	default:
		j = h
		d = b
	case 10:
		goto e
	}
f:
	if j&255 != 7 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if u == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if v&32 != 0 {
		goto g
	}
	x = Fn9752(m, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto h
	}
	if x != 0 {
		goto a
	}
	c = 0
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z & -33
	A = m.G0
	m.G0 = A + 32
	return c
c:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c = e
	goto b
a:
	n = g - 1
	if n != 0 {
		b = b + (r<<1&8 ^ 24)
		g = n
		goto d
	}
	goto i
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	j = t
	d = i + 8
	goto f
g:
	l = 0
	Fn9533(m, 2, 8414405, l)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		c = l
		goto b
	}
h:
	return 0
}
func Fn9757(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, p, z, b, q, r, s, t, A, u, B, C, v, e, f int32
	var g, D, w, c, E, x, F, h, i, j, k, G, l, y, d, H int32
	var I int32
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(o) {
		goto f
	}
	if o != 0 {
		goto g
	}
h:
	Fn11863(m, 8192, 8909528, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[59]))
	if C != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[71]))
	if v != 0 {
		goto i
	}
j:
	c = 0
d:
	if c == 0 {
		goto k
	}
	l = c
e:
	y = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if y != 0 {
		goto l
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
c:
	return
l:
	d = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if H&64 != 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto c
b:
	Fn9525(m, i, k, 0, j, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
f:
	p = 1
	Fn9524(m, 0, p)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		h = 0
		i = p
		j = n
		k = n
		goto b
	}
a:
	return
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	x = Fn10037(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if x != 0 {
		l = x
		goto e
	}
	h = b
	i = r
	j = q
	k = s
	goto b
g:
	b = l0 + 48
	q = 32
	r = 9
	s = 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 6 {
		goto n
	}
	if t != 8 {
		h = b
		i = r
		j = q
		k = s
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if u != 0 {
		l = u
		goto e
	}
	goto h
i:
	e = v
o:
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != 0 {
		goto p
	}
q:
	w = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if w != 0 {
		e = w
		goto o
	}
	goto j
p:
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if D != 1 {
		c = g
		goto d
	}
	if g != 0 {
		c = g
		goto d
	}
	goto q
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn9812(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, k, l, v, w, x, n, o, p, y, q, d, r, s, f, z int32
	var t, u, A, g, h, i, j, B, C, b, c, D int32
	e = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(k-3) <= 4294967293 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[88]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+84))
	n = l0 + 48
	o = 9
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p != 8 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	q = y
f:
	if k == 1 {
		goto g
	}
	d = l0 - -64
	r = 0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if s == 8 {
		goto h
	}
	f = 0
	switch s - 1 {
	case 0:
		b = f
		c = r
		goto a
	default:
	case 5:
		goto i
	}
	t = 2
	u = Fn9542(m, d, t)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if u != 0 {
		b = f
		c = u
		goto a
	}
	g = t
	h = d
	i = o
	j = 35
c:
	Fn9525(m, i, g, 0, j, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	return
a:
	Fn9811(m, l1, l0+16, q, b, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	return
h:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	b = C
	c = r
	goto a
d:
	l = 1
	Fn9524(m, l, 2)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		g = e
		h = e
		i = l
		j = 0
		goto c
	}
b:
	return
e:
	if p == 1 {
		q = e
		goto f
	}
	g = 1
	h = n
	i = o
	j = 19
	goto c
g:
	b = 0
	c = x
	goto a
i:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	b = f
	c = z
	goto a
}
func Fn9823(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, h, i, d, e, j, u, k, v, l, f, n, g, c, b, w int32
	var o, p, q, r, x, s, y, z, A, B, C int32
	var D, E, F, G, H, I, J int64
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if t != 8 {
		goto a
	}
	h = l1 + 16
	i = 8841448
	if h == i {
		goto d
	}
	d = h
	e = i
	j = 8
e:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[58]))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[58]))))
	if k == l {
		goto f
	}
	g = k - l
b:
	if g != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn9469(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(c)+52))
	q = p & 30720
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q | 786433
	r = 0
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if base.B2i32(p&67108864 == r)&base.B2i32(x == o) == r {
		goto g
	}
h:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 7392
	y = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	z = *(*int32)(unsafe.Add(a, _consts[88]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	return b
a:
	B = Fn11575(m, l0, l1, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	return B
d:
	g = 0
	goto b
i:
	g = 0
	goto b
f:
	f = 1
	n = j - f
	if n != 0 {
		d = d + f
		e = e + f
		j = n
		goto e
	}
	goto i
c:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q | 67895297
	goto h
}
func Fn10355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, f, c, q, D, E, F, G, H, I, J, b, k, r, K, s int32
	var l, t, g, h, L, u, N, O, v, n, w, o, i, P, Q, d int32
	var R, S, T, x, U, y, V, z, A, j, W, X, B, p, Y, Z int32
	var e int32
	C = m.G0
	f = C - 16
	m.G0 = f
	c = l1
i:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q != 4 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	d = D
k:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if R&4 != 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(y+(V|d)<<2)))
	if z != -1 {
		goto m
	}
d:
	p = 0
n:
	if p != 0 {
		e = p
		goto a
	}
e:
	Y = Fn10079(m, l0, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	e = Y
a:
	m.G0 = f + 16
	return e
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(k+(r|K)<<2)))
	if s == -1 {
		goto o
	}
	l = s + k
	t = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if t == b {
		o = l
		goto g
	}
	g = l
	h = t
p:
	L = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if L != r {
		goto c
	}
	if h == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+12))
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if u != N {
		goto c
	}
	O = Fn27942(m, h+16, b+16, u)
	a = m.M
	if O == 0 {
		o = g
		goto g
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if v == -1 {
		goto q
	}
	n = v + k
	w = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if w != b {
		g = n
		h = w
		goto p
	}
	o = n
g:
	i = o
h:
	if i != 0 {
		e = i
		goto a
	}
	P = Fn10081(m, l0, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	e = P
	goto a
r:
	G = Fn10090(m, l0, c, f+8, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	switch G - 4 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	}
	e = 0
	goto a
u:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	c = F + 8
	goto i
v:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	b = E
	goto f
j:
	switch q - 6 {
	case 0:
		goto v
	default:
		goto r
	case 4:
		goto u
	}
s:
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d = J
	goto k
t:
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b = I
	goto f
b:
	return 0
o:
	i = 0
	goto h
q:
	i = 0
	goto h
l:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(S) <= uint32(d) {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = T + d<<4
	U = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if U == 0 {
		goto e
	}
	e = x
	goto a
m:
	A = z
w:
	j = A + y
	W = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if W != d {
		goto x
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if X == 0 {
		p = j
		goto n
	}
x:
	B = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if B != -1 {
		A = B
		goto w
	}
	goto d
	goto d
}
func Fn10388(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, q, r, g, s, t, c, u, v, h, w, x, d, y, i int32
	var z, j, A, B, C, e, D, k, E, l, F, G, H, f, I, n int32
	var J, o, K, L, N int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q == 12 {
		goto e
	}
	g = b
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u == 12 {
		goto g
	}
	h = c
h:
	Fn10389(m, g, l0+s, h, l1, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if y == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	j = z - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11795(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if D == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	l = E - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11795(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if I == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	o = J - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11795(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	return N + 56
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	g = r
	goto f
g:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	h = v
	goto h
a:
	return 0
}
func Fn10481(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, B, C, q, r, D, c, g, s, E, t, h, u, e, f, F int32
	var v, G, H, w, i, x, j, k, d, I, l, J, K, y, L, N int32
	var O, z, P, n, Q, o, R, S, b, A, T int32
	p = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = *(*int32)(unsafe.Add(a, uint32(B+C)))
	if q == p {
		goto f
	}
	z = q
g:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, _consts[90]))
	o = *(*int32)(unsafe.Add(a, _consts[91]))
	if uint32(Q-o) < uint32(n) {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = o + n
	b = o
	A = p
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	return l1 + 28
f:
	r = *(*int32)(unsafe.Add(a, _consts[92]))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(D)))
	g = *(*int32)(unsafe.Add(a, uint32(r)+16))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = *(*int32)(unsafe.Add(a, uint32(g+(s|E)<<2)))
	if t == -1 {
		goto j
	}
	h = t + g
	u = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if u == c {
		j = h
		goto b
	}
	e = h
	f = u
k:
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if F != s {
		goto a
	}
	if f == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v != G {
		goto a
	}
	H = Fn27942(m, f+16, c+16, v)
	a = m.M
	if H == 0 {
		j = e
		goto b
	}
a:
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if w == -1 {
		goto l
	}
	i = w + g
	x = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if x != c {
		e = i
		f = x
		goto k
	}
	j = i
b:
	k = j
c:
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if I != 2 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if l&1 != 0 {
		goto m
	}
	y = l
n:
	if y != 0 {
		goto d
	}
	Fn10109(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto e
	}
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(N+O))) = d
	z = d
	goto g
j:
	k = 0
	goto c
l:
	k = 0
	goto c
m:
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*int32)(unsafe.Add(a, uint32(J+l)))
	y = K
	goto n
e:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = Fn10053(m, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	b = R
	A = 262144
	goto i
}
func Fn10502(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, d, j, k, l, n, e, o, p, q, b, r, f, s, t, c int32
	var u, v, g, h int32
	var w int64
	i = m.G0
	d = i - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = Fn10116(m, l0+4, k, d+12, l+n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch r {
	case 0:
		goto c
	default:
	case 10:
		goto d
	}
e:
	c = Fn9460(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	w = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	g = c
f:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	h = l1 + 28
g:
	m.G0 = d + 16
	return h
a:
	return 0
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = p
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto e
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	g = t
	goto f
}
func Fn10890(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, d, l, n, o, e, f, p, q, r, g, h, s, c int32
	var i, t, u int32
	_, _ = n, q
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, _consts[59]))
	if j != 0 {
		c = l1
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = k & 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if d != 18 {
		goto b
	}
	if b != 0 {
		goto c
	}
	n = 25491588
	o = *(*int32)(unsafe.Add(a, _consts[93]))
	e = o - 1
	*(*int32)(unsafe.Add(a, _consts[93])) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if e == 0 {
		goto d
	}
e:
	p = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if p != 1 {
		c = f
		goto a
	}
	i = f
f:
	t = Fn10119(m, l0, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto g
	}
	return t
a:
	return c
h:
	if b == 0 {
		goto i
	}
	q = 25491588
	r = *(*int32)(unsafe.Add(a, _consts[93]))
	g = r - 1
	*(*int32)(unsafe.Add(a, _consts[93])) = g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if g == 0 {
		goto j
	}
k:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if s == 1 {
		i = h
		goto f
	}
	c = h
	goto a
b:
	if d == 34 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+l)+8)) = b | 2
	return l1 + 28
c:
	return l1 + 56
d:
	*(*int32)(unsafe.Add(a, _consts[93])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto e
i:
	return l1 + 56
j:
	*(*int32)(unsafe.Add(a, _consts[93])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
g:
	return 0
}
func Fn10976(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, f, s, t, u, g, v, h, i, w, j, b, k, l int32
	var n, x, e, o, y, c, z, p, A, B int32
	var C int64
	q = m.G0
	d = q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = r & -4
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if s != 1 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch t {
	case 0:
		goto d
	case 1:
		goto b
	default:
	}
a:
	i = Fn10095(m, d+12, f, 3, l1, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	if i != 0 {
		goto f
	}
	j = 25636024
g:
	b = j
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k&65280 == 0 {
		c = b
		goto c
	}
	if k&255 == 10 {
		goto i
	}
	e = b
j:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
	c = e
c:
	C = *(*int64)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + z
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(p))) = C
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	return B + 28
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	h = *(*int32)(unsafe.Add(a, uint32(v+f+4)))
	if h != 0 {
		b = h
		goto h
	}
	goto a
d:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = 1
	if uint32(g) < uint32(u&15-g) {
		goto a
	}
	goto b
e:
	return 0
f:
	j = i
	goto g
i:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	n = l + 8
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if x == 0 {
		c = n
		goto c
	}
	e = n
	goto j
}
func Fn10993(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, j, z, k, l, n, A, b, d, o, B, C, D, p, E int32
	var q, F, r, s, e, G, H, t, h, f, I, J, K, u, v, L int32
	var N, O, w, P, x, Q, y, R, S, i int32
	_, _ = J, N
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if g == 4 {
		n = c
		goto b
	}
	if g == 10 {
		goto f
	}
	k = c
	l = g
g:
	if l&255 == 4 {
		n = k
		goto b
	}
	return l1 + 28
b:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(A)))
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	o = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if B&4 != 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q+(F|d)<<2)))
	if r == -1 {
		h = o
		goto a
	}
	s = r
i:
	e = s + q
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if G != d {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if H != 0 {
		goto c
	}
	f = e
d:
	if f != 0 {
		goto j
	}
	N = 25491588
	O = *(*int32)(unsafe.Add(a, _consts[93]))
	w = O - 1
	*(*int32)(unsafe.Add(a, _consts[93])) = w
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if w == 0 {
		goto k
	}
l:
	x = l1 + P
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if Q != 1 {
		i = x
		goto e
	}
	y = x
m:
	R = Fn10119(m, l0, y)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto n
	}
	i = R
e:
	return i
f:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	l = z
	goto g
a:
	f = h
	goto d
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(d) < uint32(C) {
		goto o
	}
p:
	f = 0
	goto d
o:
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = D + d<<4
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if E != 0 {
		h = p
		goto a
	}
	goto p
q:
	h = o
	goto a
c:
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t != -1 {
		s = t
		goto i
	}
	goto q
j:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = 25491588
	K = *(*int32)(unsafe.Add(a, _consts[93]))
	u = K - 1
	*(*int32)(unsafe.Add(a, _consts[93])) = u
	if u == 0 {
		goto r
	}
s:
	v = l1 + I
	L = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if L == 1 {
		y = v
		goto m
	}
	i = v
	goto e
r:
	*(*int32)(unsafe.Add(a, _consts[93])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto s
k:
	*(*int32)(unsafe.Add(a, _consts[93])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
n:
	return 0
}
func Fn11031(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, n, b, d, e, o, f, p, g, q, h, i, r, s, t, u int32
	var v, w, x, j, k, y, z, A, l int32
	_ = w
	c = 2
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + n
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if uint32(c) <= uint32(d) {
		goto d
	}
	f = b
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = q & 3
	if h != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if s&4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10091(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[59]))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = v
g:
	return l
a:
	w = 25491588
	x = *(*int32)(unsafe.Add(a, _consts[93]))
	j = x - 1
	*(*int32)(unsafe.Add(a, _consts[93])) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j == 0 {
		goto h
	}
i:
	y = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if y != 1 {
		l = k
		goto g
	}
	z = Fn10119(m, l0, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	return z
c:
	return l1 + 28
d:
	if d != 10 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if 2 <= uint32(o) {
		goto c
	}
	f = e + 8
	goto e
f:
	if h != 1 {
		goto j
	}
	i = c
k:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	goto a
j:
	i = 3
	goto k
b:
	return 0
h:
	*(*int32)(unsafe.Add(a, _consts[93])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto i
}
func Fn11038(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, c, d, n, e, f, b, o, p, g, q, h, r, s int32
	var t, u, v, w, x, y, i, z, A, B, C int32
	_ = x
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + l
	d = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	n = *(*int32)(unsafe.Add(a, _consts[95]))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = *(*int32)(unsafe.Add(a, uint32(n+e<<2)))
	b = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if b&d != 0 {
		goto d
	}
	g = b
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if q == 1 {
		goto f
	}
	h = 25641160
g:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, uint32(g+r<<2)))
	if s != 3 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, _consts[96]))
	v = *(*int32)(unsafe.Add(a, uint32(u+e<<2)))
	m.T0[v].(func(*base.Module, int32))(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
i:
	x = 25491588
	y = *(*int32)(unsafe.Add(a, _consts[93]))
	i = y - 1
	*(*int32)(unsafe.Add(a, _consts[93])) = i
	if i == 0 {
		goto j
	}
k:
	z = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if z == 1 {
		goto l
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = m.G0
	m.G0 = C + 32
	return B + 28
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, uint32(o+b)))
	g = p
	goto e
f:
	h = 25641164
	goto g
h:
	Fn10071(m, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto i
	}
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, _consts[93])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
l:
	Fn10106(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11095(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, l, n, e, o, p, q, b, r, s, t, h, i, u int32
	var v, f, w, j, x, k, y, z, A int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if g&6 != 0 {
		goto c
	}
	e = l0 + c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch o {
	case 0:
		goto d
	default:
		b = e
	case 10:
		goto e
	}
a:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r == 7 {
		goto f
	}
	i = 2
g:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if u&6 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if w == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	k = x - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11795(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
b:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+A)+8)) = i
	return l1 + 28
c:
	if g == 2 {
		goto i
	}
	d = l0 + c
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if l != 10 {
		b = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	b = n + 8
	goto a
i:
	b = l0 + c
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	b = q + 8
	goto a
d:
	Fn10097(m, c, l0)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		b = 25636024
		goto a
	}
h:
	return 0
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != 0 {
		goto j
	}
	h = 3
k:
	i = h
	goto g
j:
	h = 2
	goto k
}
func Fn11098(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, l, n, e, o, p, q, b, r, s, t, h, i, u int32
	var v, f, w, j, x, k, y, z, A int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if g&6 != 0 {
		goto c
	}
	e = l0 + c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch o {
	case 0:
		goto d
	default:
		b = e
	case 10:
		goto e
	}
a:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r == 7 {
		goto f
	}
	i = 3
g:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if u&6 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if w == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	k = x - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11795(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
b:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+A)+8)) = i
	return l1 + 28
c:
	if g == 2 {
		goto i
	}
	d = l0 + c
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if l != 10 {
		b = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	b = n + 8
	goto a
i:
	b = l0 + c
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	b = q + 8
	goto a
d:
	Fn10097(m, c, l0)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		b = 25636024
		goto a
	}
h:
	return 0
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != 0 {
		goto j
	}
	h = 2
k:
	i = h
	goto g
j:
	h = 3
	goto k
}
func Fn11284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, l, c, n, o, p, q, r, s, t, u, v, w, x, d int32
	var e, y, f, g, b, h, z, i, A, B int32
	var C int64
	_, _, _ = n, p, t
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j == 0 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c&12 != 0 {
		goto e
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(r) < uint32(s) {
		goto a
	}
	t = Fn11287(m, l0, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
a:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if v&64 == 0 {
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y + e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = d * 24
	b = f + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = f + (h|z)<<2
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	return b
c:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = Fn11766(m, l1+16, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	goto d
e:
	if c&8 != 0 {
		goto i
	}
	p = Fn11266(m, l0, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto f
i:
	n = Fn11265(m, l0, 0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto a
	}
b:
	return 0
g:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w + 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x & -17
	goto h
}
func Fn11445(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, q, r, d, b, h, s, t, u, v, i, w, x, y, e int32
	var z, A, c, B, j, k, l, C, g, n, D, f, E, F int32
	var G int64
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if b == 0 {
		goto g
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if t != 0 {
		e = b
		goto c
	}
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+52)) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	i = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if i == 0 {
		e = b
		goto c
	}
	m.T0[i].(func(*base.Module, int32))(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[59]))
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+48))
	e = y
c:
	z = *(*int32)(unsafe.Add(a, uint32(e)+64))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c = m.T0[A].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j&65280 == 0 {
		f = c
		goto d
	}
	if j&255 == 10 {
		goto h
	}
	g = c
i:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = D + 1
	f = g
d:
	G = *(*int64)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l1))) = G
a:
	F = m.G0
	m.G0 = F + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn9523(m)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto a
	}
b:
	return
g:
	h = 0
	Fn11869(m, h, 8893921, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
h:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = k + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if C == 0 {
		f = l
		goto d
	}
	g = l
	goto i
}
func Fn11562(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, e, f, g, h, i, o, d, j, p, c, q, r, s, k int32
	var t, u, v, w, l, x, y, z, A, B, C int32
	n = m.G0
	b = n - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(e)+248))
	if f != 0 {
		goto e
	}
	Fn11561(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
e:
	if l1 != 0 {
		goto f
	}
	k = 1
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn10033(m, u, l0, b, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = w - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	if l == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z&-1008 == 0 {
		goto i
	}
c:
	Fn11796(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g&65280 == 0 {
		c = l1
		goto d
	}
	if g&255 == 10 {
		goto j
	}
	d = l1
k:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = p + 1
	c = d
d:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = s
	goto g
j:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = h + 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if o == 0 {
		c = i
		goto d
	}
	d = i
	goto k
a:
	return
h:
	Fn11591(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
i:
	Fn11207(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn11611(m *base.Module, l0 int32) {
	a := m.M
	var b, i, j, e, k, l, f, n, o, c, p, q, g, r, s, t int32
	var d, u, v, h, w int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if i == 2 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if k&64 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	f = l - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto c
	}
	Fn27978(m, e)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n != 0 {
		goto d
	}
	Fn11613(m, b, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if c == 0 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if p&64 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	g = q - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	Fn11312(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if s&128 != 0 {
		goto g
	}
	Fn9438(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if d != 0 {
		goto h
	}
i:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if w&2 == 0 {
		goto j
	}
k:
	return
f:
	Fn11612(m, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
g:
	Fn27978(m, c)
	a = m.M
	goto b
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u&64 != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	h = v - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto e
	}
	Fn27978(m, d)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto i
j:
	Fn27978(m, b)
	a = m.M
	goto k
}
func Fn11739(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) {
	a := m.M
	var w, b, i, j, x, y, c, e, k, f, z, g, A, B, l, C int32
	var d, n, o, p, q, r, D, s, h, E, F, G, t, H, u, v int32
	var I, J int32
	_, _, _ = x, A, F
	w = m.G0
	b = w - 1088
	m.G0 = b
	i = 1
	if uint32(l2) <= uint32(i) {
		goto c
	}
	j = l2
d:
	x = Fn11793(m, l1, j, 46, 69, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = Fn27955(m, b)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto e
	}
	g = c
f:
	A = Fn11736(m, l0, g, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(l)+12))
	d = g
	n = l
	o = C
g:
	if c != 0 {
		goto h
	}
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = d
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(l1)<<1) {
		goto b
	}
	if l3 == 0 {
		goto b
	}
	q = 46
	r = Fn27947(m, b, q)
	a = m.M
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if D == q {
		goto j
	}
	s = 0
k:
	if s != 0 {
		goto b
	}
	h = d + 2
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(E) <= uint32(h) {
		goto l
	}
	u = p
	v = d
m:
	I = 12334
	*(*uint16)(unsafe.Add(a, uint32(u+v)+16)) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = h
b:
	m.G0 = b + 1088
	return
c:
	j = i
	goto d
a:
	return
e:
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = k + c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(f) < uint32(z) {
		d = f
		n = e
		o = k
		goto g
	}
	g = f
	goto f
h:
	base.MemoryCopy(m, n+o+16, b, c)
	goto i
j:
	s = r
	goto k
l:
	F = Fn11736(m, l0, h, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = t
	v = H
	goto m
}
func Fn12028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, b, e, f, g, n, o, h, i, j, p, k, q, r, s, d int32
	var t, u, c int32
	_, _, _ = n, r, t
	l = m.G0
	b = l - 80
	m.G0 = b
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	switch e - 1 {
	case 0:
		f = 4
		g = e
		goto d
	case 1:
		goto f
	default:
		c = -6
	}
a:
	m.G0 = b + 80
	return c
d:
	n = Fn27766(m, g, l0+f, b+32, 46)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	i = 8
	if l1 == 0 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	if l5&1 != 0 {
		goto e
	}
	j = b + 32
	p = Fn27955(m, j)
	a = m.M
	k = m.Gophper.Dns_reverse(m, j, p, l1, l2-1)
	a = m.M
	if k < 0 {
		goto e
	}
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+k))) = uint8(q)
c:
	d = 0
	if l3 == d {
		c = d
		goto a
	}
	if l4 == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = (h<<(uint(i)%32) | int32(uint32(h)>>(uint(i)%32))) & 65535
	t = Fn27917(m, l3, l4, 8961680, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	c = d
	goto a
f:
	f = 8
	g = 2
	goto d
b:
	return 0
e:
	if l5&8 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 32
	r = Fn27917(m, l1, l2, 8580213, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto c
g:
	c = -2
	goto a
}
func Fn12244(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, N, O, v, i, j, f, w, x, g, k, y, z, d, l, n int32
	var o, A, B, p, e, C, D, E, F, G, H, q, r, P, Q, h int32
	var R, I, s, J, K, L, t, u, S, T, U, b int32
	_ = R
	c = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if l1 == N {
		b = c
		goto a
	}
	if l1 != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if L == 2147483647 {
		b = c
		goto a
	}
	t = K
	u = L
e:
	S = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if u < S {
		b = c
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	U = *(*int32)(unsafe.Add(a, uint32(T+u*20)))
	b = U
a:
	return b
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	v = *(*int32)(unsafe.Add(a, uint32(O)+24))
	i = base.I32_rotl(v, int32(15))
	j = v ^ 15104
	f = 0
f:
	w = l1 + f
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if x == 0 {
		d = i
		l = j
		goto b
	}
	g = (j + x) * 9
	k = base.I32_rotl(g+i, int32(7)) * 5
	if f == -2 {
		d = k
		l = g
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	if y == 0 {
		d = k
		l = g
		goto b
	}
	z = (g + y) * 9
	i = base.I32_rotl(z+k, int32(7)) * 5
	j = z
	f = f + 2
	goto f
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	e = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if e == 0 {
		b = c
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)+12))
	D = (e - 1) & B
	E = C + D<<3
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == 0 {
		b = c
		goto a
	}
	G = D
	H = F
	q = E
h:
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if r == 2147483647 {
		goto c
	}
	if H != B {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	Q = *(*int32)(unsafe.Add(a, uint32(P+r<<3)))
	if Q == l1 {
		t = p
		u = r
		goto e
	}
c:
	h = G + 1
	R = base.B2i32(h == e)
	if h == e {
		goto i
	}
	I = h
j:
	if h == e {
		goto k
	}
	s = q + 8
l:
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if J != 0 {
		G = I
		H = J
		q = s
		goto h
	}
	b = c
	goto a
m:
	n = d ^ l + base.I32_rotl(d, int32(14))
	o = n ^ d + base.I32_rotl(n, int32(26))
	A = o ^ n + base.I32_rotl(o, int32(5))
	B = A ^ o + base.I32_rotl(A, int32(24)) | -2147483648
	goto g
b:
	goto m
i:
	I = 0
	goto j
k:
	s = C
	goto l
}
func Fn12285(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o, p, q, r, s, t, c, u int32
	var v, w, x, d, y, e, z, A, f int32
	if l0 != 0 {
		goto e
	}
f:
	return
e:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+361)))
	if g&2 != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if h != -554844497 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if i != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = 1
a:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	o = Fn12158(m, n, 8708488, 3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = o
	q = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	r = Fn12158(m, q, 8527451, 5)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = r
	t = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	c = Fn12158(m, t, 8873668, 36)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if v == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if w == 0 {
		goto d
	}
	if c != 0 {
		goto g
	}
d:
	Fn12324(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if y&524288 != 0 {
		goto h
	}
	e = 100000000
i:
	if d == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e
j:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if A != 0 {
		goto k
	}
	f = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = z&-5 | f
	goto f
b:
	return
h:
	e = 0
	goto i
k:
	f = 4
	goto l
}
func Fn12379(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, f, d, o, e, p, q, b, r, s, t, u, v, c int32
	var w, g, x, h, i, j, y, z, A, B int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto e
	}
	if l0 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if n != 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = Fn12416(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	if b == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = int32(uint32(s)>>15) & 4
	t = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if v == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	if c == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if x != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i == 0 {
		goto a
	}
	j = Fn12516(m, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+72)) = j
	if j != 0 {
		goto a
	}
d:
	Fn12324(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
a:
	B = m.G0
	m.G0 = B + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto g
	}
	e = f
h:
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = 128
	p = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = p
	goto c
g:
	d = Fn12675(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	if d == 0 {
		goto d
	}
	e = d
	goto h
b:
	return
	goto c
}
func Fn12408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, b, i, d, j, e, k, f, l, n, o, p, q, r int32
	var c int64
	if l0 != 0 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, _consts[97]))
	b = m.T0[h].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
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
		goto f
	}
g:
	if l2 != 0 {
		goto h
	}
i:
	if l3 != 0 {
		goto j
	}
k:
	if l0 != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	n = *(*int32)(unsafe.Add(a, _consts[98]))
	if n == 0 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, _consts[99]))
	if o == 0 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[p].(func(*base.Module, int32))(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return b
b:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g != 0 {
		goto b
	}
	goto e
a:
	return 0
c:
	Fn12409(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	d = Fn12622(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if d == 0 {
		goto c
	}
	goto g
h:
	e = Fn12622(m, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	if e == 0 {
		goto c
	}
	goto i
j:
	f = Fn12622(m, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	if f == 0 {
		goto c
	}
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b
	goto m
n:
	return b
o:
	return b
}
func Fn12474(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, t, h, i, u, v, w, x, y, z, A, e, j, b, k, l int32
	var n, c, o, d, B, p, q, f, r, C, g, D, E, F int32
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < 0 {
		goto i
	}
	if l0 == 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 11 < uint32(h) {
		goto a
	}
	i = int32(1) << (uint(h) % 32)
	if i&408 == 0 {
		goto k
	}
	if l1 == 0 {
		goto l
	}
	if l2 < 0 {
		goto m
	}
	z = Fn12621(m, l1, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	e = z
n:
	if e != 0 {
		j = e
		goto e
	}
c:
	F = m.G0
	m.G0 = F + 32
	return
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto c
a:
	goto c
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b == 0 {
		goto d
	}
	if b == l0+44 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if k == 0 {
		g = b
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+80))
	if l == 0 {
		g = b
		goto f
	}
	n = -1
	if b == 0 {
		f = n
		goto g
	}
	c = l
o:
	if c == 0 {
		f = n
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o != 0 {
		goto p
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if q != 0 {
		c = q
		goto o
	}
	f = 0
g:
	r = f
q:
	if r != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	g = C
f:
	D = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[D].(func(*base.Module, int32))(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = j
	goto a
k:
	if i&2054 == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = Fn12418(m, u, l0, l1, l2|l2>>31)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if 0 <= v {
		goto a
	}
	goto c
b:
	return
l:
	j = 0
	goto e
m:
	x = Fn12622(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = x
	goto n
p:
	d = o
r:
	if uint32(b) < uint32(d+20) {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if !(uint32(B) < uint32(b)) {
		r = 1
		goto q
	}
s:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p != 0 {
		d = p
		goto r
	}
	goto h
	goto h
}
func Fn12548(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, p, q, r, b, s, e, f, t, g, h, u, i, j, v, k int32
	var w, x, l, y, z, n, A, B, C, D, o, c, E int32
	d = 0
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < d {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, _consts[97]))
	b = m.T0[r].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
	o = d
h:
	c = o
c:
	E = m.G0
	m.G0 = E + 32
	return c
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto k
	}
l:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == 0 {
		goto m
	}
	j = Fn12622(m, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if j == 0 {
		goto d
	}
	c = b
	goto c
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l != 0 {
		goto n
	}
o:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 0 {
		goto p
	}
e:
	C = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[C].(func(*base.Module, int32))(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = 0
	goto h
i:
	f = Fn12622(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f == 0 {
		goto b
	}
	goto j
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[w].(func(*base.Module, int32))(m, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
k:
	h = Fn12622(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if h == 0 {
		goto d
	}
	goto l
m:
	c = b
	goto c
n:
	y = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[y].(func(*base.Module, int32))(m, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto o
p:
	A = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[A].(func(*base.Module, int32))(m, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn12576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, k, g, d, l, n, e, o, p, q, r, s, t, u, h int32
	var v, w, x, i, y, z, A, B, j, c int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f < b {
		goto c
	}
	if b <= 0 {
		goto d
	}
	if 536870911 < uint32(b) {
		goto e
	}
	g = 1
	d = int32(uint32(b+g)>>(uint(g)%32)) + b
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(a, _consts[101]))
	e = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l, d<<2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e != 0 {
		goto g
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if p&2 == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12324(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return -1
b:
	*(*int32)(unsafe.Add(a, uint32(j+c<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	return c
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = k
	c = f
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = e
	c = B
	goto b
h:
	i = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12202(m, i, y, z, 23, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return -1
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if s&2 != 0 {
		goto i
	}
	h = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12202(m, h, v, w, 23, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return -1
d:
	d = 4
	goto f
a:
	return 0
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12324(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return -1
}
func Fn12681(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, e, f, o, x, p, c, y, q, r, g, h, s, z, t int32
	var d, u, b, A, v, i, B, C, j, D, E, F, k, w, G int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l <= 2 {
		goto e
	}
	q = l
f:
	if 9 < q {
		goto d
	}
g:
	r = 8411934
	if l1 == r {
		goto h
	}
	if l1 == 0 {
		goto i
	}
	g = l1
	h = r
j:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if s != z {
		goto k
	}
	t = 1
	if s != 0 {
		g = g + t
		h = h + t
		goto j
	}
	d = 1
a:
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 10
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if u < b {
		goto l
	}
	if b <= 0 {
		goto m
	}
	if 536870911 < uint32(b) {
		goto n
	}
	v = 1
	i = int32(uint32(b+v)>>(uint(v)%32)) + b
o:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	C = *(*int32)(unsafe.Add(a, _consts[101]))
	j = m.T0[C].(func(*base.Module, int32, int32) int32)(m, B, i<<2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if j == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = j
	F = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	k = F
	w = j
q:
	*(*int32)(unsafe.Add(a, uint32(w+k<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = k + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = l1
	return
e:
	n = 8948223
	if l1 == n {
		goto r
	}
	if l1 == 0 {
		goto s
	}
	e = l1
	f = n
t:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if o != x {
		goto u
	}
	p = 1
	if o != 0 {
		e = e + p
		f = f + p
		goto t
	}
	c = 1
c:
	if c != 0 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	q = y
	goto f
r:
	c = 1
	goto c
s:
	c = 0
	goto c
u:
	c = 0
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 3
	goto g
h:
	d = 1
	goto a
i:
	d = 0
	goto a
k:
	d = 0
	goto a
n:
	Fn12324(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	return
l:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	k = u
	w = A
	goto q
m:
	i = 10
	goto o
b:
	return
p:
	Fn12324(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	return
}
func Fn12693(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, n, o, K, as, L, b, at, N, p, q, O, au, P, c, av int32
	var Q, r, s, R, aw, S, d, ax, T, t, u, U, ay, V, e, az int32
	var W, v, w, X, aA, Y, f, aB, Z, x, y, aa, aC, ab, g, aD int32
	var ac, z, A, ad, aE, ae, h, aF, af, B, C, ag, aG, ah, i, aH int32
	var ai, D, E, aj, aI, ak, j, aJ, al, F, G, am, aK, an, k, aL int32
	var ao, H, I, ap, aM, aq, l, ar, aN int32
	J = 8426781
	if J == l0 {
		goto l
	}
	if l0 == 0 {
		goto m
	}
	n = J
	o = l0
n:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if K != as {
		goto o
	}
	L = 1
	if K != 0 {
		n = n + L
		o = o + L
		goto n
	}
	b = 1
a:
	if b != 0 {
		goto p
	}
	N = 8876155
	if N == l0 {
		goto q
	}
	if l0 == 0 {
		goto r
	}
	p = N
	q = l0
s:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if O != au {
		goto t
	}
	P = 1
	if O != 0 {
		p = p + P
		q = q + P
		goto s
	}
	c = 1
b:
	if c != 0 {
		goto u
	}
	Q = 8738749
	if Q == l0 {
		goto v
	}
	if l0 == 0 {
		goto w
	}
	r = Q
	s = l0
x:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if R != aw {
		goto y
	}
	S = 1
	if R != 0 {
		r = r + S
		s = s + S
		goto x
	}
	d = 1
c:
	if d != 0 {
		goto z
	}
	T = 8581536
	if T == l0 {
		goto A
	}
	if l0 == 0 {
		goto B
	}
	t = T
	u = l0
C:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if U != ay {
		goto D
	}
	V = 1
	if U != 0 {
		t = t + V
		u = u + V
		goto C
	}
	e = 1
d:
	if e != 0 {
		goto E
	}
	W = 8948211
	if W == l0 {
		goto F
	}
	if l0 == 0 {
		goto G
	}
	v = W
	w = l0
H:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if X != aA {
		goto I
	}
	Y = 1
	if X != 0 {
		v = v + Y
		w = w + Y
		goto H
	}
	f = 1
e:
	if f != 0 {
		goto J
	}
	Z = 8411384
	if Z == l0 {
		goto K
	}
	if l0 == 0 {
		goto L
	}
	x = Z
	y = l0
M:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aa != aC {
		goto N
	}
	ab = 1
	if aa != 0 {
		x = x + ab
		y = y + ab
		goto M
	}
	g = 1
f:
	if g != 0 {
		goto O
	}
	ac = 8454274
	if ac == l0 {
		goto P
	}
	if l0 == 0 {
		goto Q
	}
	z = ac
	A = l0
R:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ad != aE {
		goto S
	}
	ae = 1
	if ad != 0 {
		z = z + ae
		A = A + ae
		goto R
	}
	h = 1
g:
	if h != 0 {
		goto T
	}
	af = 8837524
	if af == l0 {
		goto U
	}
	if l0 == 0 {
		goto V
	}
	B = af
	C = l0
W:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ag != aG {
		goto X
	}
	ah = 1
	if ag != 0 {
		B = B + ah
		C = C + ah
		goto W
	}
	i = 1
h:
	if i != 0 {
		goto Y
	}
	ai = 8948223
	if ai == l0 {
		goto Z
	}
	if l0 == 0 {
		goto aa
	}
	D = ai
	E = l0
ab:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aj != aI {
		goto ac
	}
	ak = 1
	if aj != 0 {
		D = D + ak
		E = E + ak
		goto ab
	}
	j = 1
i:
	if j != 0 {
		goto ad
	}
	al = 8411934
	if al == l0 {
		goto ae
	}
	if l0 == 0 {
		goto af
	}
	F = al
	G = l0
ag:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if am != aK {
		goto ah
	}
	an = 1
	if am != 0 {
		F = F + an
		G = G + an
		goto ag
	}
	k = 1
j:
	if k != 0 {
		goto ai
	}
	ao = 8708661
	if ao == l0 {
		goto aj
	}
	if l0 == 0 {
		goto ak
	}
	H = ao
	I = l0
al:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ap != aM {
		goto am
	}
	aq = 1
	if ap != 0 {
		H = H + aq
		I = I + aq
		goto al
	}
	l = 1
k:
	if l != 0 {
		goto an
	}
	ar = 23283272
ao:
	aN = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	return aN
l:
	b = 1
	goto a
m:
	b = 0
	goto a
o:
	b = 0
	goto a
p:
	at = *(*int32)(unsafe.Add(a, _consts[102]))
	return at
q:
	c = 1
	goto b
r:
	c = 0
	goto b
t:
	c = 0
	goto b
u:
	av = *(*int32)(unsafe.Add(a, _consts[103]))
	return av
v:
	d = 1
	goto c
w:
	d = 0
	goto c
y:
	d = 0
	goto c
z:
	ax = *(*int32)(unsafe.Add(a, _consts[104]))
	return ax
A:
	e = 1
	goto d
B:
	e = 0
	goto d
D:
	e = 0
	goto d
E:
	az = *(*int32)(unsafe.Add(a, _consts[105]))
	return az
F:
	f = 1
	goto e
G:
	f = 0
	goto e
I:
	f = 0
	goto e
J:
	aB = *(*int32)(unsafe.Add(a, _consts[106]))
	return aB
K:
	g = 1
	goto f
L:
	g = 0
	goto f
N:
	g = 0
	goto f
O:
	aD = *(*int32)(unsafe.Add(a, _consts[107]))
	return aD
P:
	h = 1
	goto g
Q:
	h = 0
	goto g
S:
	h = 0
	goto g
T:
	aF = *(*int32)(unsafe.Add(a, _consts[108]))
	return aF
U:
	i = 1
	goto h
V:
	i = 0
	goto h
X:
	i = 0
	goto h
Y:
	aH = *(*int32)(unsafe.Add(a, _consts[109]))
	return aH
Z:
	j = 1
	goto i
aa:
	j = 0
	goto i
ac:
	j = 0
	goto i
ad:
	aJ = *(*int32)(unsafe.Add(a, _consts[110]))
	return aJ
ae:
	k = 1
	goto j
af:
	k = 0
	goto j
ah:
	k = 0
	goto j
ai:
	aL = *(*int32)(unsafe.Add(a, _consts[111]))
	return aL
aj:
	l = 1
	goto k
ak:
	l = 0
	goto k
am:
	l = 0
	goto k
an:
	ar = 23283264
	goto ao
}
func Fn12823(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, c, g, r, d, i, s, j, t, k, u, v, h, l, n, o int32
	var p, b, w, x, e, y, f int32
	q = m.G0
	c = q - 16
	m.G0 = c
	g = Fn12824(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g&-1024 != 55296 {
		f = g
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if s != 92 {
		h = i
		goto c
	}
	j = d + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if t != 117 {
		h = j
		goto c
	}
	k = Fn12824(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if k&-1024 == 56320 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = v
c:
	l = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 8473443
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = -1
	b = 0
	w = Fn12213(m, b, b, b, b, b, 14, l, 3, b, o, n, b, h-n, 9312576, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 0 <= w {
		f = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	e = 0
	Fn12202(m, e, e, e, 14, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = p
b:
	m.G0 = c + 16
	return f
a:
	return 0
d:
	f = g<<10 + k - 56613888
	goto b
}
func Fn12901(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var af, ag, j, r, s, t, N, ah, O, e, f, u, ai, v, w, x int32
	var y, P, aj, Q, g, k, l, ak, R, h, al, am, S, an, ao, z int32
	var A, ap, B, aq, ar, n, o, as, T, C, at, U, V, D, au, W int32
	var b, E, av, X, Y, i, aw, ax, Z, ay, az, F, G, aA, H, aB int32
	var aC, p, q, aD, aa, I, aE, ab, ac, J, aF, ad, c, K, aG, ae int32
	var d, L, aH int32
	af = m.G0
	m.G0 = af - 32
	ag = m.G0
	if ag < 0 {
		goto r
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j == r {
		goto s
	}
	if j == 0 {
		goto t
	}
	if r == 0 {
		goto u
	}
	s = j
	t = r
v:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if N != ah {
		goto w
	}
	O = 1
	if N != 0 {
		s = s + O
		t = t + O
		goto v
	}
	e = 1
e:
	if e != 0 {
		goto i
	}
	L = 0
j:
	aH = m.G0
	m.G0 = aH + 32
	return L
r:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ai == 0 {
		goto x
	}
	v = 0
	if u == v {
		d = v
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if f == w {
		goto y
	}
	if f == 0 {
		goto z
	}
	if w == 0 {
		goto A
	}
	x = f
	y = w
B:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if P != aj {
		goto C
	}
	Q = 1
	if P != 0 {
		x = x + Q
		y = y + Q
		goto B
	}
	g = 1
f:
	if g == 0 {
		d = v
		goto a
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if k == 0 {
		goto g
	}
	l = 0
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	switch ak - 2 {
	case 0:
		goto D
	default:
		d = l
	case 15:
		goto E
	}
a:
	L = d
	goto j
s:
	e = 1
	goto e
t:
	e = 0
	goto e
u:
	e = 0
	goto e
w:
	e = 0
	goto e
x:
	if u == 0 {
		goto k
	}
	L = 0
	goto j
y:
	g = 1
	goto f
z:
	g = 0
	goto f
A:
	g = 0
	goto f
C:
	g = 0
	goto f
g:
	d = 1
	goto a
E:
	Y = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if Y == 0 {
		d = l
		goto a
	}
	i = Y
F:
	aw = m.G0
	m.G0 = aw - 32
	ax = m.G0
	if ax < 0 {
		goto G
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if Z == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = Fn12625(m, Z, ay)
	a = m.M
	if az != 0 {
		goto l
	}
	K = 0
m:
	aG = m.G0
	m.G0 = aG + 32
	if K != 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if ae != 0 {
		i = ae
		goto F
	}
	d = l
	goto a
D:
	R = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if R == 0 {
		goto g
	}
	h = R
H:
	al = m.G0
	m.G0 = al - 32
	am = m.G0
	if am < 0 {
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if S == 0 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = Fn12625(m, S, an)
	a = m.M
	if ao != 0 {
		goto n
	}
	E = 0
o:
	av = m.G0
	m.G0 = av + 32
	if E != 0 {
		d = l
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if X != 0 {
		h = X
		goto H
	}
	goto g
I:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if z == 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ap == 0 {
		goto J
	}
	B = 0
	if A == B {
		b = B
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ar = Fn12625(m, z, aq)
	a = m.M
	if ar == 0 {
		b = B
		goto b
	}
p:
	n = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if n == 0 {
		goto h
	}
	o = 0
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	switch as - 2 {
	case 0:
		goto K
	default:
		b = o
	case 15:
		goto L
	}
b:
	E = b
	goto o
J:
	if A == 0 {
		goto p
	}
	E = 0
	goto o
h:
	b = 1
	goto b
L:
	V = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if V == 0 {
		b = o
		goto b
	}
	D = V
M:
	au = Fn12901(m, D, l1)
	a = m.M
	if au != 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(D)+32))
	if W != 0 {
		D = W
		goto M
	}
	b = o
	goto b
K:
	T = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if T == 0 {
		goto h
	}
	C = T
N:
	at = Fn12901(m, C, l1)
	a = m.M
	if at != 0 {
		b = o
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(C)+32))
	if U != 0 {
		C = U
		goto N
	}
	goto h
G:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if F == 0 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aA == 0 {
		goto O
	}
	H = 0
	if G == H {
		c = H
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aC = Fn12625(m, F, aB)
	a = m.M
	if aC == 0 {
		c = H
		goto c
	}
q:
	p = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if p == 0 {
		goto d
	}
	q = 0
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	switch aD - 2 {
	case 0:
		goto P
	default:
		c = q
	case 15:
		goto Q
	}
c:
	K = c
	goto m
O:
	if G == 0 {
		goto q
	}
	K = 0
	goto m
d:
	c = 1
	goto c
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if ac == 0 {
		c = q
		goto c
	}
	J = ac
R:
	aF = Fn12901(m, J, l1)
	a = m.M
	if aF != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(J)+32))
	if ad != 0 {
		J = ad
		goto R
	}
	c = q
	goto c
P:
	aa = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if aa == 0 {
		goto d
	}
	I = aa
S:
	aE = Fn12901(m, I, l1)
	a = m.M
	if aE != 0 {
		c = q
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if ab != 0 {
		I = ab
		goto S
	}
	goto d
	goto d
}
func Fn12946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var c, o, d, p, q, g, r, s, t, e, h, f, u, v, i, j int32
	var b, w, x, y, z, A, B, k, l, n, C int32
	c = 0
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 != 0 {
		goto c
	}
	e = c
	h = c
	f = 0
d:
	if f|e == 0 {
		goto e
	}
	i = f
	j = h
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l8
	b = 0
	w = Fn12205(m, e, i, j, l0, l1, 16, l2, l3, b, b, l4, l5, l6, b, b, l7, l8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 0 <= w {
		goto b
	}
	if l0 != 0 {
		goto g
	}
	k = 0
	l = c
	n = 0
h:
	Fn12202(m, n, l, k, 16, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 2 {
		goto b
	}
	if l3 != 1 {
		goto i
	}
	g = 12
j:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	e = r
	h = s
	f = t
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q + 1
	g = 8
	goto j
e:
	u = *(*int32)(unsafe.Add(a, _consts[112]))
	v = *(*int32)(unsafe.Add(a, _consts[113]))
	i = v
	j = u
	goto f
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = z
	l = A
	n = B
	goto h
}
func Fn12953(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, p, b, q, r, c, s, i, j, k, t, u, v, w, l, x int32
	var y, z, A, B, n, C, D, d, e, f, g, E, o, F, G, H int32
	var I int32
	h = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn12939(m, b+12, l0, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i != 0 {
		goto f
	}
	if c != 0 {
		e = h
		f = c
		goto b
	}
	A = Fn12636(m, 0, 9245950)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = A
c:
	e = d
	f = d
b:
	g = 0
	Fn12930(m, l0, 2, 3035, l1, g, 9341735, s, f, g, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o != 0 {
		goto g
	}
h:
	if e != 0 {
		goto i
	}
d:
	m.G0 = b + 16
	return
a:
	return
e:
	C = Fn12636(m, n, 9245950)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = C
	goto c
f:
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j == 0 {
		goto j
	}
	t = Fn12622(m, 8389264)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn12636(m, t, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = Fn12636(m, v, 8389010)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		n = l
		goto e
	}
	y = Fn12636(m, l, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = y
	goto c
j:
	k = 0
	if c != 0 {
		e = k
		f = c
		goto b
	}
	n = k
	goto e
g:
	F = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[F].(func(*base.Module, int32))(m, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto h
i:
	H = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[H].(func(*base.Module, int32))(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn12975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var o, c, p, q, g, b, h, r, i, s, t, u, v, j, w, x int32
	var y, k, z, A, e, l, f, d, B, n, C, D, E, F int32
	_ = p
	o = m.G0
	c = o - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	p = Fn12938(m, c+28, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if l7 == 0 {
		goto e
	}
	h = l7
f:
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if l5 == 0 {
		goto g
	}
	s = Fn12622(m, 8389264)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = Fn12636(m, s, l5)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	j = Fn12636(m, u, 8389010)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if l4 == 0 {
		k = j
		goto c
	}
	x = Fn12636(m, j, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = x
h:
	l = e
	f = e
i:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c+16))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	Fn12946(m, l0, l2, 3004, 2, d, d, d, 9339701, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if n != 0 {
		goto j
	}
k:
	if f != 0 {
		goto l
	}
d:
	m.G0 = c + 32
	return
b:
	return
e:
	switch l6 - 1 {
	case 0, 3:
		g = 8649970
		goto m
	case 1:
		goto n
	case 2, 8, 9, 10, 11, 12, 18, 19, 20:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	case 6:
		goto r
	case 7:
		goto s
	case 13:
		goto t
	case 14:
		goto u
	case 15:
		goto v
	case 16:
		goto w
	case 17:
		goto x
	case 21:
		goto y
	case 22:
		goto z
	case 23:
		goto A
	case 24:
		goto B
	case 25:
		goto C
	default:
	}
	switch l6 - 2000 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
o:
	g = 8463208
m:
	b = g
a:
	h = b
	goto f
E:
	b = 8650987
	goto a
D:
	b = 8870899
	goto a
n:
	b = 9227063
	goto a
A:
	b = 8458210
	goto a
z:
	b = 8458186
	goto a
y:
	b = 8458237
	goto a
B:
	b = 8835241
	goto a
s:
	b = 9235731
	goto a
r:
	b = 9238243
	goto a
q:
	b = 9238220
	goto a
x:
	b = 8660708
	goto a
v:
	b = 8649575
	goto a
w:
	b = 8649552
	goto a
u:
	b = 8660729
	goto a
C:
	b = 8797076
	goto a
t:
	b = 8660688
	goto a
p:
	b = 8649684
	goto a
c:
	z = Fn12636(m, k, 9245950)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	e = z
	goto h
g:
	i = 0
	if l4 != 0 {
		l = l4
		f = i
		goto i
	}
	k = i
	goto c
j:
	C = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[C].(func(*base.Module, int32))(m, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto k
l:
	E = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[E].(func(*base.Module, int32))(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn13084(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, p, b, q, r, g, s, h, d, j, t, u, v, w, k, x int32
	var y, z, l, c, A, n, B, C, e, i, D, E, F, o, G, H int32
	f = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	Fn12939(m, b+12, l0, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = Fn12636(m, r, 9341737)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = 0
	if l2 == h {
		l = f
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if j == 0 {
		goto f
	}
	t = Fn12622(m, 8389264)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn12636(m, t, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = Fn12636(m, v, 8389010)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		n = k
		goto c
	}
	y = Fn12636(m, k, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = y
g:
	i = 0
	Fn12930(m, l0, 2, l1, h, h, g, e, i, i, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[E].(func(*base.Module, int32))(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o != 0 {
		goto h
	}
e:
	m.G0 = b + 16
	return
a:
	return
c:
	B = Fn12636(m, n, 9245950)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = B
	goto g
b:
	c = 0
	Fn12930(m, l0, 2, l1, c, c, g, l, c, c, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
f:
	if d != 0 {
		l = d
		goto b
	}
	n = 0
	goto c
h:
	G = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[G].(func(*base.Module, int32))(m, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn13127(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, j, o, p, e, q, f, r, s, k, t, g, u, h, v int32
	var w, x, y, z, l, n, A, B, C, D, E, F, G, H, I, J int32
	var c, d int32
	i = 0
	if l0 == i {
		goto d
	}
	b = i
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	e = p
g:
	if e == 0 {
		goto h
	}
	if e == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = q
j:
	if f == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch r - 7 {
	case 0:
		g = b
		goto c
	case 1:
		goto l
	case 2, 3:
		goto m
	case 4, 5:
		goto n
	case 6, 7, 8:
		goto o
	case 9:
		goto p
	default:
	}
	return b
d:
	return -1
q:
	return -1
f:
	e = 0
	goto g
h:
	return b
i:
	f = 0
	goto j
k:
	return b
b:
	if 0 <= c {
		b = c + d
		goto e
	}
	goto q
p:
	I = Fn13128(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = I
	d = b
	goto b
o:
	G = Fn13132(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = G
	d = b
	goto b
n:
	E = Fn13131(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = E
	d = b
	goto b
m:
	C = Fn13130(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = C
	d = b
	goto b
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = Fn12618(m, u, 9154849)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w != 0 {
		goto r
	}
	l = h
	n = g
s:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12525(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = l
	d = n
	goto b
l:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = Fn12618(m, s, 9006167)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if k < 0 {
		goto t
	}
	g = k + b
	goto c
a:
	return 0
t:
	return -1
r:
	if h < 0 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = Fn12618(m, x, 9355080)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = y
	n = h + g
	goto s
u:
	return -1
}
func Fn13134(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, s, i, t, u, d, v, e, w, j, x, y, f, z, g int32
	var A, k, B, l, C, n, D, o, E, F, p, G, H, q, I, J int32
	var r, K, b int32
	h = 0
	c = -1
	if l0 == h {
		b = c
		goto a
	}
	if l1 == 0 {
		b = c
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if s == 0 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
e:
	if d == 0 {
		b = c
		goto a
	}
	if d == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = v
g:
	if e == 0 {
		b = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch w - 1 {
	case 0:
		n = h
		goto c
	case 1:
		goto h
	default:
		b = c
	}
a:
	return b
d:
	d = 0
	goto e
f:
	e = 0
	goto g
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = Fn12618(m, D, 9298503)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if o < 0 {
		b = c
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = Fn12618(m, F, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if p < 0 {
		b = c
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = Fn12618(m, H, 9155399)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if q < 0 {
		b = c
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = Fn12586(m, J, 1, l0+28)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if r < 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 2
	b = n + o + p + q + r
	goto a
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
j:
	if f == 0 {
		b = c
		goto a
	}
	if f == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = z
l:
	if g == 0 {
		b = c
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if A != 2 {
		b = c
		goto a
	}
	k = 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = Fn12586(m, B, k, l0+28)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if l < 0 {
		b = c
		goto a
	}
	n = l
	goto c
i:
	f = 0
	goto j
k:
	g = 0
	goto l
b:
	return 0
}
func Fn13273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, c, s, b, t, f, g, u, v, h, w, x, i, j, e, k int32
	var y, z, l, n, o, p, q, d, A, B, C int32
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
		goto c
	}
	Fn12204(m, b+136)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 13
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = Fn12622(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = h
	if h == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = x - i
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(e)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = k
	y = *(*int32)(unsafe.Add(a, uint32(e)+128))
	z = *(*int32)(unsafe.Add(a, uint32(e)+132))
	l = y
	n = i
	o = j
	p = k
	q = z
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	d = 0
	A = Fn12213(m, q, d, l, d, p, 13, l1, 2, d, l3, n, d, o, l2, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if 0 <= A {
		goto b
	}
d:
	Fn13161(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = 0
	l = g
	n = f
	o = t - f
	p = 0
	q = g
	goto e
a:
	return
}
func Fn13330(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, P, c, Q, r, R, S, d, s, t, T, U, u, v, w int32
	var b, V, x, W, X, e, y, z, Y, Z, aa, f, ab, A, ac, ad int32
	var g, B, C, D, ae, af, h, ag, E, ah, ai, i, F, G, aj, ak int32
	var j, al, H, am, an, k, I, J, ao, ap, aq, l, ar, K, as, at int32
	var n, L, au, av, aw, ax, N int32
	var O, ay, o int64
	_ = aw
	p = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	q = *(*int32)(unsafe.Add(a, uint32(p)+280))
	if q == 0 {
		goto j
	}
	c = 0
	if l0 == c {
		d = c
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Q != 0 {
		d = c
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if r != 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	d = S
b:
	s = d
l:
	t = 0
	T = Fn14237(m, s, 49, t, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	v = q - T
	*(*int32)(unsafe.Add(a, uint32(u)+284)) = v
	*(*int32)(unsafe.Add(a, uint32(u)+280)) = 0
	w = v
m:
	b = 0
	if l0 == b {
		e = b
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if V != 0 {
		e = b
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if x != 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	e = X
c:
	y = e
o:
	z = 0
	Y = Fn14237(m, y, 49, z, z)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if uint32(256-Y) <= uint32(w) {
		goto d
	}
	O = 0
	if l0 == 0 {
		o = O
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aa != 0 {
		o = O
		goto e
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l0)+2008))
	o = ay
e:
	if o&4096 != 0 {
		N = b
		goto p
	}
	f = 0
	if l0 == f {
		g = f
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ab != 0 {
		g = f
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if A != 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	g = ad
f:
	B = g
r:
	C = 0
	D = Fn14237(m, B, 40, C, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	*(*int32)(unsafe.Add(a, uint32(af)+284)) = D
	h = 0
	if l0 == h {
		i = h
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ag != 0 {
		i = h
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if E != 0 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	i = ai
g:
	F = i
t:
	G = 0
	aj = Fn14237(m, F, 49, G, G)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if uint32(256-aj) <= uint32(D) {
		goto d
	}
	j = 0
	if l0 == j {
		k = j
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if al != 0 {
		k = j
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if H != 0 {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	k = an
h:
	I = k
v:
	J = 0
	ao = Fn14237(m, I, 49, J, J)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	*(*int32)(unsafe.Add(a, uint32(aq)+284)) = 256 - ao
	l = 0
	if l0 == l {
		n = l
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ar != 0 {
		n = l
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if K != 0 {
		goto w
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	n = at
i:
	L = n
x:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	av = *(*int32)(unsafe.Add(a, uint32(au)+284))
	aw = Fn14237(m, L, 42, av, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
d:
	N = 1
p:
	return N
j:
	P = *(*int32)(unsafe.Add(a, uint32(p)+284))
	w = P
	goto m
k:
	R = Fn14255(m, r)
	a = m.M
	s = R
	goto l
a:
	return 0
n:
	W = Fn14255(m, x)
	a = m.M
	y = W
	goto o
q:
	ac = Fn14255(m, A)
	a = m.M
	B = ac
	goto r
s:
	ah = Fn14255(m, E)
	a = m.M
	F = ah
	goto t
u:
	am = Fn14255(m, H)
	a = m.M
	I = am
	goto v
w:
	as = Fn14255(m, K)
	a = m.M
	L = as
	goto x
}
func Fn13371(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	switch l1 - 6 {
	case 0:
		goto b
	default:
		b = 0
	case 47:
		goto c
	case 57:
		goto d
	case 66:
		goto e
	case 69:
		goto f
	case 70:
		goto g
	case 71:
		goto h
	case 73:
		goto i
	}
j:
	return b
a:
	b = 1
	goto j
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = l2
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+528)) = l2
	f = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	*(*int32)(unsafe.Add(a, uint32(l0)+576)) = f | 32
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = l2
	e = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	*(*int32)(unsafe.Add(a, uint32(l0)+576)) = e | 32
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+524)) = l2
	d = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	*(*int32)(unsafe.Add(a, uint32(l0)+576)) = d | 32
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = l2
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+372)) = l2
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l2
	goto a
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	goto a
}
func Fn13548(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, v, w, j, x, y, k, b, z, l, A, B, c, C, n, D int32
	var E, F, G, H, o, p, e, q, g, I, J, K, h, L, r, s int32
	var N, t, O, P, i, Q, d, u, R int32
	f = 0
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < f {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != 0 {
		goto e
	}
	k = 1
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b != 0 {
		goto g
	}
	u = k
h:
	R = m.G0
	m.G0 = R + 32
	return base.B2i32(0 < u)
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	x = Fn13501(m, j, l1)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		k = x
		goto f
	}
a:
	return 0
g:
	if b == 0 {
		d = f
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if z != 0 {
		d = f
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = *(*int32)(unsafe.Add(a, uint32(b)+1008))
	B = *(*int32)(unsafe.Add(a, uint32(b)+1784))
	c = Fn13436(m, l, A, b+1000, b+1004, l1, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c == 0 {
		d = f
		goto b
	}
	n = 1
	D = *(*int32)(unsafe.Add(a, uint32(l)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+104))
	F = m.T0[E].(func(*base.Module) int32)(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F <= 0 {
		d = n
		goto b
	}
	if c == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	o = H
j:
	if 0 < o {
		goto k
	}
l:
	Fn14959(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn14960(m, 8987124, 3587, 8441877)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 20, 185, i, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = i
b:
	u = d
	goto h
i:
	o = -1
	goto j
k:
	p = 0
	e = p
	q = p
m:
	g = 0
	if c == g {
		h = g
		goto c
	}
	if e < 0 {
		h = g
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I <= e {
		h = g
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J+e<<2)))
	h = K
c:
	L = *(*int32)(unsafe.Add(a, uint32(h)+32))
	r = q + base.B2i32(L < 772)
	s = e + 1
	if c == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	t = N
o:
	if s < t {
		e = s
		q = r
		goto m
	}
	if r != 0 {
		d = n
		goto b
	}
	goto l
n:
	t = -1
	goto o
}
func Fn13553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, i, p, j, q, r, s, t, u, v, w, x, c, k, b int32
	var l, n, f, e, d, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto f
	}
	i = h + 8
g:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	q = Fn27948(m, 8817694, l1)
	a = m.M
	if q == 0 {
		c = 23319520
		goto a
	}
	r = Fn27948(m, 9183418, l1)
	a = m.M
	if r == 0 {
		c = 23319528
		goto a
	}
	s = Fn27948(m, 9195841, l1)
	a = m.M
	if s == 0 {
		c = 23319536
		goto a
	}
	t = Fn27948(m, 9205061, l1)
	a = m.M
	if t == 0 {
		c = 23319544
		goto a
	}
	u = Fn27948(m, 9195100, l1)
	a = m.M
	if u == 0 {
		c = 23319552
		goto a
	}
	v = Fn27948(m, 9187633, l1)
	a = m.M
	if v == 0 {
		c = 23319560
		goto a
	}
	w = Fn27948(m, 9195840, l1)
	a = m.M
	if w == 0 {
		c = 23319568
		goto a
	}
	x = Fn27948(m, 9195099, l1)
	a = m.M
	if x != 0 {
		goto h
	}
	c = 23319576
a:
	k = 0
	b = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k <= b {
		goto i
	}
	o = k
j:
	return o
e:
	i = g + 4
	goto g
f:
	return 0
h:
	return 0
i:
	l = 0
	if b == l {
		goto k
	}
	n = b - 769
	if uint32(b-65277) < 3 {
		goto d
	}
	if uint32(n) < 4 {
		goto d
	}
	if b != 256 {
		d = l
		goto b
	}
d:
	f = 1
	if j != 131071 {
		goto l
	}
	if uint32(b-65277) < 3 {
		e = b
		goto c
	}
	if b != 256 {
		d = f
		goto b
	}
	e = b
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	d = 1
b:
	o = d
	goto j
k:
	e = 0
	goto c
l:
	if j != 65536 {
		d = f
		goto b
	}
	if uint32(n) < 4 {
		e = b
		goto c
	}
	d = f
	goto b
}
func Fn13694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, n, b, o, p, q, f, r, g, h, s, i, t, u, d, v int32
	var w, x, y, z, j, k, A, B, C, D, E, e, F, c int32
	l = l1
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if 0 < o {
		goto e
	}
f:
	if l3 == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if g == 0 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+768)))
	if 3 < uint32((h-1)&255) {
		goto c
	}
	i = int32(256) << (uint(h) % 32)
h:
	if uint32(i) < uint32(l3) {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == 131071 {
		goto j
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	j = z
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	k = 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+2732))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+2724))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, b, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = Fn13698(m, l0, k, D, 8988833, 664)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if e <= 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = l3
	c = e
b:
	m.G0 = b + 16
	return c
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)+80))
	f = m.T0[q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f <= 0 {
		c = f
		goto b
	}
	goto f
a:
	return 0
g:
	c = 0
	goto b
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+2044))
	i = s
	goto h
i:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8988833, 645, 8787037)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	Fn13931(m, l0, 80, 194, d, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = d
	goto b
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if y != 256 {
		j = 65279
		goto k
	}
	goto d
	goto d
}
func Fn13738(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, l, n, o, f, c, p, q, r, g, h, i, s, d, t int32
	var u, j, v, w, x, k, y, z, A int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+2492))
	if e != 0 {
		goto c
	}
	j = b
d:
	if 16385 <= uint32(j) {
		goto e
	}
	k = 1
f:
	return k
b:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8979225, 1024, 8877435)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn13731(m, l0, 30, 107)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
c:
	if 17409 <= uint32(b) {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if f == 0 {
		goto h
	}
	g = b
	h = f
	i = e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d = Fn14599(m, i, h, s, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	u = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = u
	j = d
	goto d
g:
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8979225, 1019, 8877435)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn13731(m, l0, 22, 140)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return 0
	}
a:
	return 0
h:
	c = Fn15838(m, 17728, 8979225, 995)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+2492))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = r
	h = c
	i = q
	goto i
e:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8979225, 1030, 8877435)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn13731(m, l0, 22, 146)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	goto f
}
func Fn13739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var j, k, c, g, l, n, o, p, q, r, h, s, b, t, d, e int32
	var u, v, w, x, y, z, f, i, A int32
	var B int64
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+2432))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+2428))
	if uint32(g) <= uint32(c) {
		goto e
	}
	b = l0 + c*44
	t = *(*int32)(unsafe.Add(a, uint32(b)+1020))
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+2432)) = c + d
	e = b + 1020
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	u = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(b)+1036))
	w = *(*int32)(unsafe.Add(a, uint32(b)+1028))
	*(*int32)(unsafe.Add(a, uint32(l5))) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+1040))
	*(*int32)(unsafe.Add(a, uint32(l4))) = v + x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if y == 0 {
		f = d
		goto b
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(e)+32)))
	*(*uint16)(unsafe.Add(a, uint32(l6))) = uint16(z)
	B = *(*int64)(unsafe.Add(a, uint32(e)+34))
	*(*int64)(unsafe.Add(a, uint32(l7))) = B
	f = d
b:
	i = f
f:
	A = m.G0
	m.G0 = A + 32
	return i
c:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	if g != l {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	h = m.T0[r].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h == 1 {
		goto d
	}
	f = h
	goto b
g:
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8979225, 1083, 8877627)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 321)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		i = -2
		goto f
	}
a:
	return 0
}
func Fn13827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, b, k, t, h, u, v, w, x, i, j, l, y, z, n, A int32
	var B, o, C, D, E, F, p, G, f, g, H, I, J, K, q, L int32
	var N, O, P, Q, R, c, d, S, T, r, U, e int32
	s = m.G0
	b = s - 16
	m.G0 = b
	k = Fn13972(m, l0, b+4, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if k != 0 {
		c = 270
		d = k
		goto b
	}
	h = 2
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = Fn13828(m, l0, h, u, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		e = h
		goto c
	}
	i = b + 12
	j = b + 8
	l = *(*int32)(unsafe.Add(a, uint32(l0)+2144))
	if l != 0 {
		goto f
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2012)))
	if z&16 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 23321599
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C == 0 {
		e = h
		goto c
	}
	if l2 != 128 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if D != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if E == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	if F != 0 {
		goto d
	}
	p = Fn13781(m, l0, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if uint32(p) < 2 {
		e = p
		goto c
	}
d:
	f = 786691
	g = 289
	H = Fn15882(m, l1, 11, 2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		c = g
		d = f
		goto b
	}
	J = Fn15871(m, l1, 2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		c = g
		d = f
		goto b
	}
	q = 1
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = Fn15885(m, l1, L, N, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		c = g
		d = f
		goto b
	}
	Q = Fn15872(m, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		e = q
		goto c
	}
	c = g
	d = f
b:
	Fn14959(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn14960(m, 8975409, c, 8509120)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = 0
	Fn13931(m, l0, 80, d, r, r)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = 0
c:
	m.G0 = b + 16
	return e
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	y = *(*int32)(unsafe.Add(a, uint32(l0)+2140))
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(i))) = 23321596
	n = 3
	A = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+18)))
	if B&n != 0 {
		goto h
	}
	o = n
i:
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	goto e
h:
	o = 2
	goto i
}
func Fn13884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, b, g, e, l, n, c, o, h, p, q, f, r, s, t, i int32
	var u, v, w, x, j, y, d int32
	k = m.G0
	b = k - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(g) < 2 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	c = l<<8 | n
	if g-2 != c {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	h = e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if c != 0 {
		goto e
	}
c:
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8977694, 317, 8536716)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn13931(m, l0, 50, 110, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = f
b:
	m.G0 = b + 16
	return d
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if t == 0 {
		goto d
	}
	d = 1
	goto b
a:
	return 0
d:
	i = 0
	u = Fn13660(m, l0, b+4, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto f
	}
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8977694, 328, 8536716)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	Fn13931(m, l0, 50, 110, j, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = i
	goto b
f:
	d = 1
	goto b
}
func Fn13917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, b, e, t, u, f, v, w, x, g, h, i, y, z, A, j int32
	var B, C, D, c, k, E, F, l, G, H, I, n, o, p, J, K int32
	var L, N, O, P, Q, R, q, S, T, U, V, W, X, d, Y, r int32
	var Z int64
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2281)))
	if s != 2 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+1952))
	if b&1 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(e)+116))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+40)))
	if u&8 != 0 {
		goto c
	}
	if b&8 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f < 772 {
		goto c
	}
	if f == 65536 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if v != 3 {
		goto b
	}
c:
	if b&4 != 0 {
		goto j
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	g = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if g&80 != 0 {
		goto b
	}
	h = 1
	if base.B2i32(g&4 == 0)|int32(uint32(b&2)>>(uint(h)%32)) != 0 {
		i = h
		goto l
	}
b:
	i = 0
l:
	if i == 0 {
		goto m
	}
n:
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8977694, 2297, 8807791)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	Fn13931(m, l0, 43, 110, j, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 0
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2280)))
	if C == 0 {
		goto o
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+1952))
	if c&1 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(k)+116))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+40)))
	if F&8 != 0 {
		goto e
	}
	if c&8 == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l < 772 {
		goto e
	}
	if l == 65536 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if G != 3 {
		goto d
	}
e:
	if c&4 != 0 {
		goto p
	}
q:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	n = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if n&80 != 0 {
		goto d
	}
	o = 1
	if base.B2i32(n&4 == 0)|int32(uint32(c&2)>>(uint(o)%32)) != 0 {
		p = o
		goto r
	}
d:
	p = 0
r:
	if p == 0 {
		goto s
	}
h:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2281)))
	if K != 1 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if L != 0 {
		goto t
	}
i:
	N = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2280)) = uint16(N)
	return 2
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+2632))
	if 0 < w {
		goto b
	}
	goto k
m:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if y != 2 {
		goto g
	}
	goto n
a:
	return 0
o:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+2281)) = uint8(D)
	return 2
t:
	O = Fn15882(m, l1, 19, 2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto f
	}
	Q = Fn15871(m, l1, 2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto f
	}
	q = 1
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+2280)))
	S = Fn15882(m, l1, Z, q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto f
	}
	U = Fn15872(m, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		r = q
		goto u
	}
f:
	Fn14959(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn14960(m, 8977694, 2323, 8807791)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = 0
	Fn13931(m, l0, 80, 786691, d, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	r = d
u:
	return r
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+2632))
	if 0 < H {
		goto d
	}
	goto q
s:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if J != 2 {
		goto i
	}
	goto h
	goto h
}
func Fn14013(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, i, j, c, k, d, l, n, e, o, p, q, r, f, s, t int32
	var u, v, w, x, g, y, z, A, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+720))
	if b == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(d)+116))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+40)))
	if n&8 != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e < 772 {
		goto b
	}
	if e == 65536 {
		goto b
	}
	o = Fn15882(m, l1, 0, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8977723, 4176, 8793340)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn13931(m, l0, 80, 786691, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
e:
	Fn14959(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn14960(m, 8977723, 4167, 8793340)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	Fn13931(m, l0, 80, 786691, c, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return 0
	}
a:
	return 0
b:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2282)))
	switch t {
	case 0:
		goto f
	default:
	case 2:
		goto g
	}
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8977723, 4193, 8793340)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	Fn13931(m, l0, 80, 786691, g, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
c:
	return h
d:
	h = 1
	goto c
f:
	z = Fn13987(m, l0, l1, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		h = 0
		goto c
	}
	goto d
g:
	u = Fn13986(m, l0, l1, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto d
	}
	return 0
}
func Fn14529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, c, e, n, o, h, f, p, q, i, d, j, g, k, r, s int32
	var t, u, v, w, x, y, b int32
	l = m.G0
	c = l - 16
	m.G0 = c
	if 21 <= l1 {
		goto e
	}
	f = l1
f:
	p = Fn14242(m, l0, 23348896, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != f {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	d = 0
	j = base.B2i32(i&64 == d) & base.B2i32(l2 != d)
	g = base.B2i32(i&256 == d) & base.B2i32(l3 != d)
	if g != 0 {
		goto d
	}
	if j != 0 {
		goto d
	}
	b = 1
b:
	m.G0 = c + 16
	return b
e:
	e = l1
h:
	n = Fn14242(m, l0, 23348896, 20)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 20 {
		goto i
	}
	h = e - 20
	if 40 < e {
		e = h
		goto h
	}
	f = h
	goto f
a:
	return 0
i:
	b = 0
	goto b
g:
	b = 0
	goto b
d:
	if j != 0 {
		goto j
	}
	if g == 0 {
		goto c
	}
	v = Fn14245(m, l0, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if !(0 < v) {
		b = 0
		goto b
	}
c:
	x = Fn14242(m, l0, 9297678, 2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = base.B2i32(x == 2)
	goto b
j:
	k = 0
	r = Fn14245(m, l0, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r <= 0 {
		b = k
		goto b
	}
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	t = Fn14268(m, l0, 9233376, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if 0 < t {
		goto c
	}
	b = k
	goto b
}
func Fn14659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, o, b, p, q, g, r, h, s, i, t, c, j, u, v, w int32
	var x, k, l, n, y, d, e, z, A, B, C int32
	f = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	g = Fn15034(m, p, 9171683, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h != 0 {
		goto e
	}
f:
	i = Fn15838(m, 32, 8973294, 229)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if i != 0 {
		c = i
		goto c
	}
	d = 0
	e = f
b:
	Fn15012(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15841(m, d, 8973294, 252)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, B, 8973294, 253)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		m.G0 = b + 16
		return e
	}
a:
	return 0
d:
	d = 0
	e = f
	goto b
c:
	j = Fn17001(m, l1, b+12)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if j <= 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = Fn15032(m, v, j, c, b+8, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto h
	}
	k = 1
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c == n {
		d = l
		e = k
		goto b
	}
	Fn15841(m, n, 8973294, 243)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 32
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	d = l
	e = k
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 31 < uint32(s) {
		c = h
		goto c
	}
	goto f
g:
	d = c
	e = f
	goto b
h:
	d = c
	e = f
	goto b
}
func Fn14682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bx, by, ai, bz, bA, bB, bC, bD, aj, bE, z, A, B, bF, ak, bG int32
	var C, k, al, am, an, D, ao, ap, E, F, aq, ar, G, H, as, I int32
	var J, at, K, L, au, av, aw, ax, ay, az, aA, aB, bH, N, aC, aD int32
	var O, aE, P, Q, aF, R, S, aG, T, U, aH, aI, d, aJ, bI, aK int32
	var V, bJ, bK, aL, bL, bM, aM, bN, l, bO, aN, bP, aO, bQ, aP, W int32
	var bR, b, aQ, aR, n, o, bS, bT, f, g, c, X, aS, Y, aT, h int32
	var i, aU, aV, Z, aW, aX, aa, aY, aZ, a0, a1, a2, p, bU, a3, ab int32
	var a4, ac, a5, ad, a6, a7, a8, a9, ba, q, bb, bV, r, bc, bd, ae int32
	var af, s, be, bf, bW, t, bg, bh, bX, u, bi, bj, bk, bl, j, bm int32
	var bY, v, bn, ag, ah, w, bo, bp, bZ, x, bq, br, b0, y, bs, bt int32
	var bu, e, bv, bw int32
	if l0 == 0 {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bA == 0 {
		goto g
	}
h:
	Fn14959(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn14960(m, 8985738, 253, 8626057)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aj = 0
	Fn14961(m, 3, 115, aj, aj)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	return 0
f:
	Fn14959(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn14960(m, 8985738, 248, 8626057)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ai = 0
	Fn14961(m, 3, 786690, ai, ai)
	a = m.M
	bz = m.ExcPending
	if bz == 0 {
		return 0
	}
a:
	return 0
i:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = A - 1
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bF&4 != 0 {
		goto j
	}
	if A == 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(bH+B<<2)))
	aC = 0
	aD = 16
	O = int32(uint32(N) >> (uint(aD) % 32))
	if O != 0 {
		goto l
	}
	aE = aC
m:
	if O != 0 {
		goto n
	}
	P = N
o:
	Q = int32(uint32(P) >> 8)
	if Q != 0 {
		goto p
	}
	aF = 0
q:
	if Q != 0 {
		goto r
	}
	R = P
s:
	S = int32(uint32(R) >> 4)
	if S != 0 {
		goto t
	}
	aG = 0
u:
	if S != 0 {
		goto v
	}
	T = R
w:
	U = int32(uint32(T) >> 2)
	if U != 0 {
		goto x
	}
	aH = 0
y:
	if U != 0 {
		goto z
	}
	aI = T
A:
	d = B<<5 | base.B2i32(N != aC) | aE | aF | aG | aH + base.B2i32(1 < uint32(aI))
d:
	if d == 1 {
		goto B
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bI | 4
	aK = -100
C:
	V = 0
	bJ = Fn14679(m, 2, l0, d+1, V, V, l2)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		bw = V
		goto D
	}
	aL = aK + 1
	if aL == 0 {
		goto E
	}
	if d < 0 {
		goto c
	}
	l = int32(uint32(d) >> 5)
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bO <= l {
		goto c
	}
	aN = d & 31
	if aN == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l + 1
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = bP + l<<2
	bQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = bQ & int32(int64(aP<<(uint(aN)%32))^int64(aP))
c:
	W = 0
	bR = m.G0
	b = bR - 16
	if l1 != 0 {
		goto G
	}
	aQ = W
H:
	if aQ == 0 {
		goto I
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if bS&4 == 0 {
		goto J
	}
K:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f < g {
		goto L
	}
	c = g
M:
	if c <= 0 {
		q = W
		goto N
	}
	X = o
	aS = W
	Y = n
	aT = c
O:
	h = *(*int32)(unsafe.Add(a, uint32(X)))
	i = *(*int32)(unsafe.Add(a, uint32(Y)))
	aU = h ^ i
	aV = 31
	Z = (h - i ^ i | aU ^ h) >> (uint(aV) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	aW = -1
	aX = Z ^ aW
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	aa = (i ^ (h ^ (i - h) | aU)) >> (uint(aV) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	aY = aa ^ aW
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY
	aZ = 1
	a0 = aY&(Z|aS&aX) | aa&aZ
	a1 = 4
	a2 = aT - aZ
	if a2 != 0 {
		X = X + a1
		aS = a0
		Y = Y + a1
		aT = a2
		goto O
	}
	q = a0
N:
	if f <= g {
		j = q
		goto e
	}
	bb = f - c
	if bb&1 != 0 {
		goto P
	}
	ae = q
	af = c
Q:
	if bb == 1 {
		j = ae
		goto e
	}
	s = o + af<<2
	be = f - af
	bf = ae
R:
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	if bW != 0 {
		goto S
	}
	t = -1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	bg = -1
	bh = t ^ bg
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bh
	bX = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bX != 0 {
		goto U
	}
	u = bg
V:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	bi = u ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi
	bj = 1
	bk = bi&bj | u&(bh&bj|bf&t)
	bl = be - 2
	if bl != 0 {
		s = s + 8
		be = bl
		bf = bk
		goto R
	}
	j = bk
e:
	if g <= f {
		e = j
		goto b
	}
	bm = g - c
	if bm&1 != 0 {
		goto W
	}
	ag = j
	ah = c
X:
	if bm == 1 {
		e = ag
		goto b
	}
	w = n + ah<<2
	bo = g - ah
	bp = ag
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if bZ != 0 {
		goto Z
	}
	x = -1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	bq = -1
	br = x ^ bq
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = br
	b0 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if b0 != 0 {
		goto ab
	}
	y = bq
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	bs = y ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bs
	bt = bs | y&(br|bp&x)
	bu = bo - 2
	if bu != 0 {
		w = w + 8
		bo = bu
		bp = bt
		goto Y
	}
	e = bt
b:
	bv = e
ad:
	if 0 <= bv {
		aK = aL
		goto C
	}
	bw = 1
D:
	return bw
g:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(bB == 0) == 0 {
		goto i
	}
	goto h
j:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < ak {
		goto ae
	}
	aA = z
af:
	if A != 0 {
		goto ag
	}
	aB = 0
ah:
	d = aB
	goto d
ae:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = bG
	k = B
	al = z
	am = ak
	an = z
ai:
	if k != 0 {
		goto aj
	}
	D = -1
ak:
	ao = 0
	ap = 16
	E = *(*int32)(unsafe.Add(a, uint32(C)))
	F = int32(uint32(E) >> (uint(ap) % 32))
	if F != 0 {
		goto al
	}
	aq = ao
am:
	ar = 0
	if F != 0 {
		goto an
	}
	G = E
ao:
	H = int32(uint32(G) >> 8)
	if H != 0 {
		goto ap
	}
	as = ar
aq:
	if H != 0 {
		goto ar
	}
	I = G
as:
	J = int32(uint32(I) >> 4)
	if J != 0 {
		goto at
	}
	at = 0
au:
	if J != 0 {
		goto av
	}
	K = I
aw:
	L = int32(uint32(K) >> 2)
	if L != 0 {
		goto ax
	}
	au = 0
ay:
	if L != 0 {
		goto az
	}
	av = K
aA:
	if k != 0 {
		goto aB
	}
	aw = aq | base.B2i32(E != ar) | as | at | au + base.B2i32(1 < uint32(av))
aC:
	ax = (D^-1)&32 + al + aw
	ay = 1
	az = am - ay
	if az != 0 {
		C = C + 4
		k = k - ay
		al = ax
		am = az
		an = D
		goto ai
	}
	aA = ax
	goto af
aj:
	D = an
	goto ak
al:
	aq = ap
	goto am
an:
	G = F
	goto ao
ap:
	as = 8
	goto aq
ar:
	I = H
	goto as
at:
	at = 4
	goto au
av:
	K = J
	goto aw
ax:
	au = 2
	goto ay
az:
	av = L
	goto aA
aB:
	aw = ao
	goto aC
ag:
	aB = aA
	goto ah
k:
	d = 0
	goto d
l:
	aE = aD
	goto m
n:
	P = O
	goto o
p:
	aF = 8
	goto q
r:
	R = Q
	goto s
t:
	aG = 4
	goto u
v:
	T = S
	goto w
x:
	aH = 2
	goto y
z:
	aI = U
	goto A
B:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aJ
	return 1
E:
	Fn14959(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn14960(m, 8985738, 271, 8626057)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aM = 0
	Fn14961(m, 3, 113, aM, aM)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	return 0
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	goto c
G:
	aQ = l0
	goto H
I:
	aR = 0
	bv = base.B2i32(l1 == aR) - base.B2i32(l0 == aR)
	goto ad
aD:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = p - bU
	if a3 != 0 {
		e = a3
		goto b
	}
	ab = 0
	if p <= ab {
		e = ab
		goto b
	}
	a4 = p<<2 - 4
	ac = a4 + n
	a5 = p + 1
	ad = o + a4
aE:
	a6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if a6 == a7 {
		goto aF
	}
	if uint32(a7) < uint32(a6) {
		goto aG
	}
	ba = -1
aH:
	e = ba
	goto b
J:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bT&4 == 0 {
		goto aD
	}
	goto K
L:
	c = f
	goto M
aF:
	a8 = 4
	a9 = a5 - 1
	if 2 <= a9 {
		ac = ac - a8
		a5 = a9
		ad = ad - a8
		goto aE
	}
	e = ab
	goto b
aG:
	ba = 1
	goto aH
P:
	bV = *(*int32)(unsafe.Add(a, uint32(o+c<<2)))
	if bV != 0 {
		goto aI
	}
	r = -1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	bc = r ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	bd = 1
	ae = bc&bd | r&q
	af = c + bd
	goto Q
aI:
	r = 0
	goto aJ
S:
	t = 0
	goto T
U:
	u = 0
	goto V
W:
	bY = *(*int32)(unsafe.Add(a, uint32(n+c<<2)))
	if bY != 0 {
		goto aK
	}
	v = -1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	bn = v ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bn
	ag = bn | v&j
	ah = c + 1
	goto X
aK:
	v = 0
	goto aL
Z:
	x = 0
	goto aa
ab:
	y = 0
	goto ac
}
func Fn14684(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, B, b, C, D, E, d, F, G, H, I, i, s, j, k int32
	var J, K, l, n, L, e, t, u, N, O, o, v, p, P, w, x int32
	var y, c, Q, f, q, R, z, r, A int32
	_ = B
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	B = base.B2i32(g < h)
	if g < h {
		goto a
	}
	b = l1
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = Fn14345(m, l0, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if D == 0 {
		goto d
	}
	if g < h {
		goto e
	}
	d = l2
f:
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F <= 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	i = G
	s = 0
	j = H
	k = I
h:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(i))) = J ^ K
	l = 4
	n = s + 1
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n < L {
		i = i + l
		s = n
		j = j + l
		k = k + l
		goto h
	}
	e = n
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e < t {
		goto j
	}
	c = t
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	if 0 < c {
		goto l
	}
	A = c
m:
	if A == 0 {
		goto n
	}
o:
	return 1
a:
	b = l2
	goto b
c:
	return 0
d:
	return 0
e:
	d = l1
	goto f
g:
	e = 0
	goto i
j:
	u = e << 2
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = u + N
	v = e
	p = O + u
p:
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	w = 4
	x = v + 1
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if x < y {
		o = o + w
		v = x
		p = p + w
		goto p
	}
	c = y
	goto k
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = c
	q = Q + c<<2 - 4
q:
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if R != 0 {
		r = f
		goto r
	}
	z = 1
	if z < f {
		f = f - z
		q = q - 4
		goto q
	}
	r = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	A = r
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto o
}
func Fn14734(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, f, l, e, c, n, o, p, g, q, r, s, t, u int32
	var b, v, w, x, y, z, d, A, h, B, C int32
	if l1 != 0 {
		goto c
	}
d:
	Fn14959(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14960(m, 8988728, 1105, 8517443)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 16, 786690, f, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
e:
	if l0 != 0 {
		goto f
	}
g:
	c = Fn14756(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	r = Fn14730(m, c+8, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		b = c
		goto b
	}
	if l0 == 0 {
		h = c
		goto i
	}
	d = c
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A == d {
		goto k
	}
	h = d
i:
	Fn14757(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 0
c:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i != 0 {
		goto e
	}
	goto d
a:
	return 0
k:
	C = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = C + 1
	return 0
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if w == 1172 {
		goto l
	}
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z + 1
	if l0 != 0 {
		goto n
	}
o:
	return b
p:
	t = Fn14730(m, e+8, l1, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		d = e
		goto j
	}
	b = e
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto p
	}
	goto g
h:
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8988728, 1111, 8517443)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 16, 524304, g, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x | 4
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y + 1
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	goto o
}
func Fn14860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, i, j, k, l, c, n, o, p, f, q, d, g, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, e, L, b, N int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto h
	}
	if l1 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = Fn14344(m, l1, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto d
	}
	b = 0
b:
	N = m.G0
	m.G0 = N + 32
	return b
h:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = 0
	if l2|l3 == c {
		e = c
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+148))
	if o != 0 {
		goto i
	}
	if l2 == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	E = Fn14344(m, l2, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto e
	}
	Fn14316(m, 0)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		b = 0
		goto b
	}
a:
	return 0
c:
	Fn14316(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	b = 1
	goto b
i:
	if l4 != 0 {
		d = c
		g = l4
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	f = Fn14312(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f != 0 {
		d = f
		g = f
		goto f
	}
	b = 0
	goto b
f:
	if l2 == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+148))
	u = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l2, r, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto g
	}
	Fn14316(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = 0
	goto b
g:
	if l3 == 0 {
		e = d
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+148))
	A = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l3, x, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		e = d
		goto c
	}
	Fn14316(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = 0
	goto b
e:
	if l3 == 0 {
		e = c
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	I = Fn14344(m, l3, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		e = c
		goto c
	}
	Fn14316(m, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = 0
	goto b
}
func Fn14989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, d, s, t, g, u, e, h, b, i, j, k, c, v, l, w int32
	var x, y, z, A, n, B, C, o, p, q, D, E, r, F int32
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	d = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(f) < uint32(d) {
		goto b
	}
	e = f - d
	if e != 0 {
		goto c
	}
	h = 1
d:
	if h != 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8988253, 129, 8608958)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 32, 786691, r, r)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return -1
b:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8988253, 123, 8608958)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 32, 786691, g, g)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		return -1
	}
a:
	return 0
c:
	h = l2
	goto d
e:
	if e != 0 {
		goto f
	}
g:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = q
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	return 1
f:
	b = e
	i = d
h:
	j = 2147483647
	if uint32(j) <= uint32(b) {
		goto i
	}
	k = b
j:
	c = Fn14242(m, l1, l2+i, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c <= 0 {
		goto k
	}
	if uint32(b) < uint32(c) {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	o = C + c
	*(*int32)(unsafe.Add(a, uint32(l4))) = o
	p = b - c
	if p != 0 {
		b = p
		i = o
		goto h
	}
	goto g
i:
	k = j
	goto j
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	w = *(*int32)(unsafe.Add(a, uint32(l)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	y = *(*int32)(unsafe.Add(a, uint32(l)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x | y&15
	return c
l:
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8988253, 143, 8608958)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 32, 786691, n, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return -1
}
func Fn15039(m *base.Module, l0 int32) int32 {
	e := m.M
	var c, a, d, b int32
	c = 0
	if l0 <= 987 {
		goto c
	}
	switch l0 - 1102 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	default:
	}
	switch l0 - 988 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	switch l0 - 1193 {
	case 0:
		goto j
	case 1:
		goto k
	default:
		b = c
	}
b:
	return b
a:
	d = *(*int32)(unsafe.Add(e, uint32(a)))
	b = d
	goto b
k:
	a = 23372160
	goto a
j:
	a = 23372152
	goto a
g:
	a = 23372144
	goto a
f:
	a = 23372136
	goto a
e:
	a = 23372128
	goto a
d:
	a = 23372120
	goto a
i:
	a = 23372112
	goto a
h:
	a = 23372104
	goto a
l:
	a = 23372096
	goto a
m:
	a = 23372088
	goto a
n:
	a = 23372080
	goto a
o:
	a = 23372072
	goto a
p:
	a = 23372064
	goto a
q:
	a = 23372056
	goto a
c:
	switch l0 - 797 {
	case 0:
		goto q
	case 1:
		goto p
	case 2:
		goto o
	case 3:
		goto n
	case 4:
		goto m
	case 5, 6, 7, 8, 9, 10, 11, 12:
		b = c
		goto b
	case 13:
		goto l
	default:
	}
	if l0 == 163 {
		a = 23372048
		goto a
	}
	b = c
	goto b
}
func Fn15043(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, n, f, o, p, q, c, e, r, g, s, t, u int32
	var h, v, w, d int32
	var i, x, y int64
	j = m.G0
	b = j - 80
	m.G0 = b
	if l0 != 0 {
		goto c
	}
d:
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8981004, 26, 8533894)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 6, 147, f, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = -2
b:
	m.G0 = b + 80
	return d
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto f
	}
g:
	c = b + 32
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(c))) = 8695044
	e = b + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(e))) = i
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	x = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = y
	g = Fn15654(m, l0, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	switch g + 2 {
	case 0:
		goto h
	default:
		d = g
		goto b
	case 3:
		goto i
	}
c:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if k&8 != 0 {
		goto e
	}
	goto d
a:
	return 0
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if q != 408 {
		d = -1
		goto b
	}
	goto g
i:
	Fn15841(m, l1, 8981004, 234)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 1
	goto b
h:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8981004, 231, 8694984)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 6, 147, h, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = -2
	goto b
}
func Fn15045(m *base.Module, l0 int32) int32 {
	e := m.M
	var c, a, d, b int32
	c = 0
	switch l0 - 713 {
	case 0:
		goto c
	case 1, 4, 5, 6, 7, 9, 11, 12, 15:
		b = c
		goto b
	case 2:
		goto d
	case 3:
		goto e
	case 8:
		goto f
	case 10:
		a = 23374192
		goto a
	case 13:
		goto g
	case 14:
		goto h
	case 16:
		goto i
	case 17:
		goto j
	case 18:
		goto k
	case 19:
		goto l
	case 20:
		goto m
	case 21:
		goto n
	default:
	}
	switch l0 - 409 {
	case 0:
		goto o
	default:
		b = c
	case 6:
		goto p
	}
b:
	return b
a:
	d = *(*int32)(unsafe.Add(e, uint32(a)))
	b = d
	goto b
e:
	a = 23374304
	goto a
d:
	a = 23374296
	goto a
p:
	a = 23374288
	goto a
c:
	a = 23374280
	goto a
o:
	a = 23374272
	goto a
m:
	a = 23374264
	goto a
k:
	a = 23374256
	goto a
i:
	a = 23374248
	goto a
g:
	a = 23374240
	goto a
f:
	a = 23374232
	goto a
n:
	a = 23374224
	goto a
l:
	a = 23374216
	goto a
j:
	a = 23374208
	goto a
h:
	a = 23374200
	goto a
}
func Fn15099(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, n, b, e, g, h, o, p, q, i, r, s, j, t, u, v int32
	var w, x, k, l, c int32
	var d int64
	f = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == f {
		c = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if 0 <= g {
		c = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	o = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if o != 0 {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if v&8 == 0 {
		goto b
	}
	w = Fn15074(m, l0, 37, 0, b+44)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if 0 < w {
		goto b
	}
	c = -1
a:
	m.G0 = b + 48
	return c
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l
	c = l
	goto a
e:
	k = -1
	if i != k {
		c = k
		goto a
	}
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = 8685447
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	i = Fn15422(m, p, q, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if i <= 0 {
		goto e
	}
	if b == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = base.B2i32(s != -1)
g:
	if j == 0 {
		goto b
	}
	t = Fn15907(m, b, b+44)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	if t != 0 {
		goto b
	}
	c = -1
	goto a
c:
	return 0
f:
	j = 0
	goto g
}
func Fn15297(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, o, b, e, p, q, r, s, h, t, i, u, c, v, j, w int32
	var f, x, y, z, k, A, B, C, l, n, D, E, F, g int32
	d = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	p = Fn15298(m, b+8, b+12, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto e
	}
	i = Fn14735(m, e, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if i <= 0 {
		f = d
		goto b
	}
	c = Fn15838(m, i, 8982176, 83)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	j = Fn14735(m, e, b+4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 < j {
		goto f
	}
	f = c
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = x
	n = f
g:
	if l == 16 {
		goto h
	}
c:
	Fn15841(m, n, 8982176, 96)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = 0
d:
	m.G0 = b + 16
	return g
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8982176, 77, 8864373)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 16, 524304, h, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = d
	goto d
f:
	y = Fn16067(m, 408)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = Fn17010(m, l0, y, k, A, c, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		g = 1
		goto d
	}
	l = k
	n = c
	goto g
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn14084(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn15339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, c, G, aH, T, aI, aJ, aK, aL, aM, aN, aO, aP, H, d, U int32
	var V, W, X, Y, Z, aa, ab, ac, I, J, e, f, j, ad, aQ, ae int32
	var aR, k, aS, K, aT, af, C, L, aU, l, ag, aV, N, aW, aX, n int32
	var aY, aZ, ah, a0, o, ai, a1, aj, a2, a3, p, a4, a5, a6, q, a7 int32
	var a8, ak, a9, r, ba, bb, bc, s, bd, al, be, bf, D, bg, bh, bi int32
	var bj, b, g, am, an, ao, ap, aq, ar, as, at, au, O, P, h, i int32
	var t, av, bk, aw, bl, u, bm, Q, bn, ax, E, R, bo, v, ay, bp int32
	var S, bq, br, w, bs, bt, az, bu, x, aA, bv, aB, bw, bx, y, by int32
	var bz, bA, z, bB, bC, aC, bD, A, bE, bF, bG, B, bH, aD, bI, bJ int32
	var F, bK, bL, bM, bN, bO, bP, bQ, aE, bR, aF int32
	aG = m.G0
	c = aG - 400
	m.G0 = c
	G = Fn15034(m, l0, 9193169, l3)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	T = 0
	aI = Fn15032(m, l2, 32, c+160, T, G)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn15012(m, G)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aI != 0 {
		goto c
	}
	aE = T
d:
	Fn15844(m, c+160, 64)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aF = aE
e:
	m.G0 = c + 400
	return aF
a:
	return 0
b:
	aF = 0
	goto e
c:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	aM = aL & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(aM)
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+191)))
	aO = aN&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(c)+191)) = uint8(aO)
	Fn15326(m, c, c+160)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	H = c + 320
	Fn15333(m, H, c+80)
	a = m.M
	Fn15331(m, c+272, c, H)
	a = m.M
	d = c + 224
	Fn15331(m, d, c+40, H)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+32))
	V = *(*int32)(unsafe.Add(a, uint32(d)+28))
	W = *(*int32)(unsafe.Add(a, uint32(d)+24))
	X = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(d)+36))
	J = 19
	e = 25
	f = 26
	j = ((U+(V+(W+(X+(Y+(Z+(aa+(ab+(ac+(I*J+16777216)>>(uint(e)%32))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32))>>(uint(e)%32))>>(uint(f)%32)+I)>>(uint(e)%32)*J + ac
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(j)
	ad = 16
	aQ = int32(uint32(j) >> (uint(ad) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(aQ)
	ae = 8
	aR = int32(uint32(j) >> (uint(ae) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(aR)
	k = ab + j>>(uint(f)%32)
	aS = int32(uint32(k) >> 14)
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(aS)
	K = 6
	aT = int32(uint32(k) >> (uint(K) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(aT)
	af = 24
	C = 3
	L = 2
	aU = int32(uint32(j)>>(uint(af)%32))&C | k<<(uint(L)%32)
	*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(aU)
	l = aa + k>>(uint(e)%32)
	ag = 13
	aV = int32(uint32(l) >> (uint(ag) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(aV)
	N = 5
	aW = int32(uint32(l) >> (uint(N) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(aW)
	aX = l<<(uint(C)%32) | int32(uint32(k&29360128)>>22)
	*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(aX)
	n = Z + l>>(uint(f)%32)
	aY = int32(uint32(n) >> 11)
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(aY)
	aZ = int32(uint32(n) >> (uint(C) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(aZ)
	ah = 21
	a0 = n<<(uint(N)%32) | int32(uint32(l&65011712)>>(uint(ah)%32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(a0)
	o = Y + n>>(uint(e)%32)
	ai = 18
	a1 = int32(uint32(o) >> (uint(ai) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(a1)
	aj = 10
	a2 = int32(uint32(o) >> (uint(aj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(a2)
	a3 = int32(uint32(o) >> (uint(L) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(a3)
	p = X + o>>(uint(f)%32)
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(p)
	a4 = o<<(uint(K)%32) | int32(uint32(n&33030144)>>(uint(J)%32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(a4)
	a5 = int32(uint32(p) >> (uint(ad) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(a5)
	a6 = int32(uint32(p) >> (uint(ae) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+17)) = uint8(a6)
	q = W + p>>(uint(e)%32)
	a7 = int32(uint32(q) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(l1)+21)) = uint8(a7)
	a8 = int32(uint32(q) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(a8)
	ak = 1
	a9 = int32(uint32(p)>>(uint(af)%32))&ak | q<<(uint(ak)%32)
	*(*uint8)(unsafe.Add(a, uint32(l1)+19)) = uint8(a9)
	r = V + q>>(uint(f)%32)
	ba = int32(uint32(r) >> (uint(ag) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(ba)
	bb = int32(uint32(r) >> (uint(N) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+23)) = uint8(bb)
	bc = r<<(uint(C)%32) | int32(uint32(q&58720256)>>23)
	*(*uint8)(unsafe.Add(a, uint32(l1)+22)) = uint8(bc)
	s = U + r>>(uint(e)%32)
	bd = int32(uint32(s) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(l1)+27)) = uint8(bd)
	al = 4
	be = int32(uint32(s) >> (uint(al) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+26)) = uint8(be)
	bf = s<<(uint(al)%32) | int32(uint32(r&31457280)>>(uint(ah)%32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+25)) = uint8(bf)
	D = I + s>>(uint(f)%32)
	bg = int32(uint32(D) >> (uint(aj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(bg)
	bh = int32(uint32(D) >> (uint(L) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+29)) = uint8(bh)
	bi = int32(uint32(D&33292288) >> (uint(ai) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+31)) = uint8(bi)
	bj = D<<(uint(K)%32) | int32(uint32(s&66060288)>>20)
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(bj)
	b = c + 368
	g = c + 272
	am = *(*int32)(unsafe.Add(a, uint32(g)+32))
	an = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(g)+4))
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(g)+36))
	P = 19
	h = 25
	i = 26
	t = ((am+(an+(ao+(ap+(aq+(ar+(as+(at+(au+(O*P+16777216)>>(uint(h)%32))>>(uint(i)%32))>>(uint(h)%32))>>(uint(i)%32))>>(uint(h)%32))>>(uint(i)%32))>>(uint(h)%32))>>(uint(i)%32))>>(uint(h)%32))>>(uint(i)%32)+O)>>(uint(h)%32)*P + au
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(t)
	av = 16
	bk = int32(uint32(t) >> (uint(av) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(bk)
	aw = 8
	bl = int32(uint32(t) >> (uint(aw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bl)
	u = at + t>>(uint(i)%32)
	bm = int32(uint32(u) >> 14)
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(bm)
	Q = 6
	bn = int32(uint32(u) >> (uint(Q) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(bn)
	ax = 24
	E = 3
	R = 2
	bo = int32(uint32(t)>>(uint(ax)%32))&E | u<<(uint(R)%32)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(bo)
	v = as + u>>(uint(h)%32)
	ay = 13
	bp = int32(uint32(v) >> (uint(ay) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(bp)
	S = 5
	bq = int32(uint32(v) >> (uint(S) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(bq)
	br = v<<(uint(E)%32) | int32(uint32(u&29360128)>>22)
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(br)
	w = ar + v>>(uint(i)%32)
	bs = int32(uint32(w) >> 11)
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(bs)
	bt = int32(uint32(w) >> (uint(E) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(bt)
	az = 21
	bu = w<<(uint(S)%32) | int32(uint32(v&65011712)>>(uint(az)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(bu)
	x = aq + w>>(uint(h)%32)
	aA = 18
	bv = int32(uint32(x) >> (uint(aA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(bv)
	aB = 10
	bw = int32(uint32(x) >> (uint(aB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(bw)
	bx = int32(uint32(x) >> (uint(R) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(bx)
	y = ap + x>>(uint(i)%32)
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(y)
	by = x<<(uint(Q)%32) | int32(uint32(w&33030144)>>(uint(P)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(by)
	bz = int32(uint32(y) >> (uint(av) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(bz)
	bA = int32(uint32(y) >> (uint(aw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(bA)
	z = ao + y>>(uint(h)%32)
	bB = int32(uint32(z) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(bB)
	bC = int32(uint32(z) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(bC)
	aC = 1
	bD = int32(uint32(y)>>(uint(ax)%32))&aC | z<<(uint(aC)%32)
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(bD)
	A = an + z>>(uint(i)%32)
	bE = int32(uint32(A) >> (uint(ay) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(bE)
	bF = int32(uint32(A) >> (uint(S) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(bF)
	bG = A<<(uint(E)%32) | int32(uint32(z&58720256)>>23)
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(bG)
	B = am + A>>(uint(h)%32)
	bH = int32(uint32(B) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(bH)
	aD = 4
	bI = int32(uint32(B) >> (uint(aD) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(bI)
	bJ = B<<(uint(aD)%32) | int32(uint32(A&31457280)>>(uint(az)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(bJ)
	F = O + B>>(uint(i)%32)
	bK = int32(uint32(F) >> (uint(aB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(bK)
	bL = int32(uint32(F) >> (uint(R) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(bL)
	bM = int32(uint32(F&33292288) >> (uint(aA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(bM)
	bN = F<<(uint(Q)%32) | int32(uint32(B&66060288)>>20)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(bN)
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+31)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+368)))
	bQ = bO ^ bP<<7
	*(*uint8)(unsafe.Add(a, uint32(l1)+31)) = uint8(bQ)
	aE = 1
	goto d
}
func Fn15345(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, aQ, d, h, aa, ab, ac, ad, ae, f, i, q, r, s, af int32
	var ag, aR, aS, aT, aU, aV, aW, aX, aY, ah, c, ai, aj, b, ak, t int64
	var al, g, am, e, an, ao, u, v, ap, aq, ar, w, x, as, at, au int64
	var y, z, av, aw, aZ, ax, A, ay, B, az, aA, aB, C, D, aC, aD int64
	var aE, E, F, aF, aG, G, H, I, j, J, aH, K, L, aI, N, O int64
	var aJ, P, Q, aK, R, S, aL, T, U, aM, V, W, k, l, n, aN int64
	var aO, X, Y, a0, a1, o, p, aP int64
	Z = 0
	ag = 0
	aQ = m.G0
	d = aQ - 80
	m.G0 = d
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aY
	h = d + 16
	ah = *(*int64)(unsafe.Add(a, uint32(h)+56))
	c = 56
	ai = int64(uint64(ah) >> (uint(c) % 64))
	aj = *(*int64)(unsafe.Add(a, uint32(h)))
	b = 72057594037927935
	ak = ai + aj&b
	t = ak - b
	al = t & b
	g = 1
	am = base.I64_extend_i32_u(base.B2i32(uint64(t) < uint64(ak))) - g
	e = 8
	an = am<<(uint(e)%64) | int64(uint64(t)>>(uint(c)%64))
	aa = d + 24
	ao = *(*int64)(unsafe.Add(a, uint32(aa)))
	u = an + (ao&b + int64(uint64(aj)>>(uint(c)%64)))
	v = u - b
	ap = am + base.I64_extend_i32_u(base.B2i32(uint64(u) < uint64(an))) + base.I64_extend_i32_u(base.B2i32(uint64(v) < uint64(u))) - g
	aq = ap<<(uint(e)%64) | int64(uint64(v)>>(uint(c)%64))
	ab = d + 32
	ar = *(*int64)(unsafe.Add(a, uint32(ab)))
	w = aq + (int64(uint64(ao)>>(uint(c)%64)) + ar&b)
	x = w - b
	as = ap>>(uint(c)%64) + base.I64_extend_i32_u(base.B2i32(uint64(w) < uint64(aq))) + base.I64_extend_i32_u(base.B2i32(uint64(x) < uint64(w))) - g
	at = as<<(uint(e)%64) | int64(uint64(x)>>(uint(c)%64))
	ac = d + 40
	au = *(*int64)(unsafe.Add(a, uint32(ac)))
	y = at + (au&b + int64(uint64(ar)>>(uint(c)%64)))
	z = y - b
	av = as>>(uint(c)%64) + base.I64_extend_i32_u(base.B2i32(uint64(y) < uint64(at))) + base.I64_extend_i32_u(base.B2i32(uint64(z) < uint64(y))) - g
	aw = av<<(uint(e)%64) | int64(uint64(z)>>(uint(c)%64))
	aZ = *(*int64)(unsafe.Add(a, uint32(h)+32))
	ax = aZ + ai
	A = aw + (int64(uint64(au)>>(uint(c)%64)) + ax&b)
	ay = 72057594037927934
	B = A - ay
	az = av>>(uint(c)%64) + base.I64_extend_i32_u(base.B2i32(uint64(A) < uint64(aw))) + base.I64_extend_i32_u(base.B2i32(uint64(B) < uint64(A))) - g
	aA = az<<(uint(e)%64) | int64(uint64(B)>>(uint(c)%64))
	ad = d + 56
	aB = *(*int64)(unsafe.Add(a, uint32(ad)))
	C = aA + (int64(uint64(ax)>>(uint(c)%64)) + aB&b)
	D = C - b
	aC = az>>(uint(c)%64) + base.I64_extend_i32_u(base.B2i32(uint64(C) < uint64(aA))) + base.I64_extend_i32_u(base.B2i32(uint64(D) < uint64(C))) - g
	aD = aC<<(uint(e)%64) | int64(uint64(D)>>(uint(c)%64))
	ae = d + 64
	aE = *(*int64)(unsafe.Add(a, uint32(ae)))
	E = aD + (aE&b + int64(uint64(aB)>>(uint(c)%64)))
	F = E - b
	aF = aC>>(uint(c)%64) + base.I64_extend_i32_u(base.B2i32(uint64(E) < uint64(aD))) + base.I64_extend_i32_u(base.B2i32(uint64(F) < uint64(E))) - g
	aG = aF<<(uint(e)%64) | int64(uint64(F)>>(uint(c)%64))
	G = aG + (ah&b + int64(uint64(aE)>>(uint(c)%64)))
	H = G - b
	I = (aF>>(uint(c)%64)+base.I64_extend_i32_u(base.B2i32(uint64(G) < uint64(aG)))+base.I64_extend_i32_u(base.B2i32(uint64(H) < uint64(G))))<<(uint(e)%64) | int64(uint64(H)>>(uint(c)%64)) - 256
	j = I & b
	J = al + j
	*(*int64)(unsafe.Add(a, uint32(h))) = J & b
	aH = base.I64_extend_i32_u(base.B2i32(uint64(J) < uint64(al)))<<(uint(e)%64) | int64(uint64(J)>>(uint(c)%64))
	K = aH + v&b
	L = K + j
	*(*int64)(unsafe.Add(a, uint32(aa))) = L & b
	aI = (base.I64_extend_i32_u(base.B2i32(uint64(K) < uint64(aH)))+base.I64_extend_i32_u(base.B2i32(uint64(L) < uint64(K))))<<(uint(e)%64) | int64(uint64(L)>>(uint(c)%64))
	N = aI + x&b
	O = N + j
	*(*int64)(unsafe.Add(a, uint32(ab))) = O & b
	aJ = (base.I64_extend_i32_u(base.B2i32(uint64(N) < uint64(aI)))+base.I64_extend_i32_u(base.B2i32(uint64(O) < uint64(N))))<<(uint(e)%64) | int64(uint64(O)>>(uint(c)%64))
	P = aJ + z&b
	Q = P + j
	*(*int64)(unsafe.Add(a, uint32(ac))) = Q & b
	aK = (base.I64_extend_i32_u(base.B2i32(uint64(P) < uint64(aJ)))+base.I64_extend_i32_u(base.B2i32(uint64(Q) < uint64(P))))<<(uint(e)%64) | int64(uint64(Q)>>(uint(c)%64))
	R = aK + B&b
	S = R + I&ay
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = S & b
	aL = (base.I64_extend_i32_u(base.B2i32(uint64(R) < uint64(aK)))+base.I64_extend_i32_u(base.B2i32(uint64(S) < uint64(R))))<<(uint(e)%64) | int64(uint64(S)>>(uint(c)%64))
	T = aL + D&b
	U = T + j
	*(*int64)(unsafe.Add(a, uint32(ad))) = U & b
	aM = (base.I64_extend_i32_u(base.B2i32(uint64(T) < uint64(aL)))+base.I64_extend_i32_u(base.B2i32(uint64(U) < uint64(T))))<<(uint(e)%64) | int64(uint64(U)>>(uint(c)%64))
	V = aM + F&b
	W = V + j
	*(*int64)(unsafe.Add(a, uint32(ae))) = W & b
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = ((base.I64_extend_i32_u(base.B2i32(uint64(V) < uint64(aM)))+base.I64_extend_i32_u(base.B2i32(uint64(W) < uint64(V))))<<(uint(e)%64) | int64(uint64(W)>>(uint(c)%64)) + H + I) & b
	f = 0
	k = ag
	l = ag
	i = Z
	q = Z
	for {
		if 7 < uint32(f) {
			r = f
			o = k
			p = l
			s = i
		} else {
			if 7 < uint32(i) {
				r = f
				o = k
				p = l
				s = i
			} else {
				n = *(*int64)(unsafe.Add(a, uint32(d+16+i<<3)))
				aN = 0
				if f&64 != 0 {
					X = 0
					Y = n << (uint(base.I64_extend_i32_u(f+-64)) % 64)
				} else {
					if f == 0 {
						X = n
						Y = aN
					} else {
						aO = base.I64_extend_i32_u(f)
						X = n << (uint(aO) % 64)
						Y = aN<<(uint(aO)%64) | int64(uint64(n)>>(uint(base.I64_extend_i32_u(64-f))%64))
					}
				}
				*(*int64)(unsafe.Add(a, uint32(d))) = X
				*(*int64)(unsafe.Add(a, uint32(d)+8)) = Y
				a0 = *(*int64)(unsafe.Add(a, uint32(d)+8))
				a1 = *(*int64)(unsafe.Add(a, uint32(d)))
				r = f | 56
				o = a0 | k
				p = a1 | l
				s = i + 1
			}
		}
		*(*uint8)(unsafe.Add(a, uint32(l0+q))) = uint8(p)
		aP = 8
		af = q + 1
		if af != 56 {
			f = r - 8
			k = int64(uint64(o) >> (uint(aP) % 64))
			l = o<<56 | int64(uint64(p)>>(uint(aP)%64))
			i = s
			q = af
			continue
		}
		break
		break
	}
	m.G0 = d + 80
	return
}
func Fn15381(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, n, g, b, d, o, p, q, r, s, h, t, i, c, u int32
	var v, w, j, k, x, y, l, z int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e == 0 {
		goto d
	}
	f = 32
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	switch g - 1034 {
	case 0:
		b = f
		goto b
	case 1:
		goto e
	default:
	}
	if g == 1087 {
		b = f
		goto b
	}
	b = 57
b:
	d = Fn15855(m, e+9, b, 8982276, 41)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = Fn16067(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 32
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	switch i - 1034 {
	case 0:
		c = h
		goto c
	case 1:
		goto g
	default:
	}
	if i == 1087 {
		c = h
		goto c
	}
	c = 57
c:
	u = Fn17010(m, l0, r, -1, 0, d, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto h
	}
	Fn15841(m, d, 8982276, 47)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 48
	k = 524299
i:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8982276, j, 8864390)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 16, k, l, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
d:
	j = 37
	k = 116
	goto i
e:
	b = 56
	goto b
a:
	return 0
f:
	return 0
g:
	c = 56
	goto c
h:
	return 1
}
func Fn15526(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, b, p, q, e, i, r, f, j, c, k, l, n, L, s, t int32
	var N, O, P, u, v, Q, w, R, x, S, T, y, U, V, W, z int32
	var A, B, C, X, D, Y, E, o, d, F, G, Z, aa, H, ab, I int32
	var J, g int32
	var h int64
	K = m.G0
	b = K - 144
	m.G0 = b
	p = 1
	if l1 == 0 {
		g = p
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == 0 {
		g = p
		goto b
	}
	e = b + 4
	i = l1
	r = q
j:
	f = 0
	base.MemoryFill(m, b+40, f, int32(104))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = f
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	j = 23443536
	c = f
	k = f
k:
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115])))
	n = -1
	L = base.B2i32(l == n)
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[116])))
	if L == base.B2i32(s != n) {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[117])))
	if t != -1 {
		goto l
	}
m:
	if l == n {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if O == l {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if P != s {
		goto a
	}
f:
	u = j + k*40
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if v != 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if w != 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if B == 0 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	if C != 0 {
		goto q
	}
r:
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119])))
	if D == 0 {
		goto s
	}
	Y = Fn15864(m, B, D)
	a = m.M
	if Y == 0 {
		o = u
		goto c
	}
a:
	E = c + 40
	if 1680 != E {
		c = E
		k = k + 1
		goto k
	}
	d = 0
d:
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F
	if F != 1 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if G == 0 {
		goto e
	}
	Z = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, 0, d, b+40)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if H != 0 {
		goto t
	}
h:
	I = i + 20
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J != 0 {
		i = I
		r = J
		goto j
	}
	g = Z
b:
	m.G0 = b + 144
	return g
u:
	g = -2
	goto b
e:
	goto u
c:
	d = o
	goto d
s:
	o = j + c
	goto c
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if N&t == 0 {
		goto a
	}
	goto m
n:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[120])))
	if v != Q {
		goto a
	}
	o = u
	goto c
o:
	R = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	switch R {
	case 0, 2:
	default:
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[121])))
	if x == 0 {
		goto i
	}
	S = Fn15864(m, w, x)
	a = m.M
	if S != 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = 0
	A = T
v:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	d = j + c
	goto d
i:
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122])))
	if y == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = Fn15864(m, U, y)
	a = m.M
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	z = W
	A = 0
	goto v
p:
	d = 0
	goto d
q:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if X != C {
		goto a
	}
	goto r
g:
	return 0
t:
	Fn15841(m, H, 8984482, 719)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto g
	}
	goto h
	goto h
}
func Fn15611(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o int32
	if l0 <= 1033 {
		goto b
	}
	switch l0 - 1034 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	switch l0 - 1087 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	if l0 == 1172 {
		goto g
	}
a:
	n = Fn16069(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto h
	}
	return n
i:
	l = *(*int32)(unsafe.Add(a, _consts[127]))
	return l
j:
	k = *(*int32)(unsafe.Add(a, _consts[124]))
	return k
g:
	j = *(*int32)(unsafe.Add(a, _consts[128]))
	return j
d:
	i = *(*int32)(unsafe.Add(a, _consts[129]))
	return i
c:
	h = *(*int32)(unsafe.Add(a, _consts[130]))
	return h
f:
	g = *(*int32)(unsafe.Add(a, _consts[131]))
	return g
e:
	f = *(*int32)(unsafe.Add(a, _consts[132]))
	return f
k:
	if l0 != 408 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[133]))
	return e
l:
	d = *(*int32)(unsafe.Add(a, _consts[126]))
	return d
b:
	if l0 <= 407 {
		goto m
	}
	switch l0 - 912 {
	case 0:
		goto l
	case 1, 2, 3, 4, 5, 6, 7:
		goto a
	case 8:
		goto i
	default:
		goto k
	}
m:
	if l0 == 6 {
		goto n
	}
	if l0 == 28 {
		goto j
	}
	if l0 != 116 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[125]))
	return c
n:
	b = *(*int32)(unsafe.Add(a, _consts[123]))
	return b
h:
	return 0
}
func Fn15661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, b, n, o, p, h, q, r, s, f, t, u, v, w, x, y int32
	var z, A, c, B, C, e, i, D, j, g, E, F, G, d int32
	var k, H, I int64
	_, _, _ = r, u, w
	l = m.G0
	b = l - 80
	m.G0 = b
	if l0 != 0 {
		goto c
	}
d:
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8987182, 699, 8884961)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 6, 147, h, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = -2
b:
	m.G0 = b + 80
	return d
e:
	if l2 != 0 {
		goto f
	}
	c = b + 32
	if l1 != 0 {
		goto g
	}
	e = 9355702
h:
	i = 0
	if e == i {
		j = i
		goto i
	}
	D = Fn27955(m, e)
	a = m.M
	j = D
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = 8445505
	g = b + 12
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(g))) = k
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	H = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = I
	F = Fn15651(m, l0, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = F
	goto b
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n&l3 != 0 {
		goto e
	}
	goto d
a:
	return 0
f:
	r = Fn14963(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = Fn15659(m, l0, -1, l3, l4, l1, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f == -2 {
		goto j
	}
	w = Fn14966(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if f <= 0 {
		d = f
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y == 0 {
		d = 1
		goto b
	}
k:
	z = Fn15657(m, l0, -1, l3, l4, 0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
	goto b
j:
	u = Fn14964(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto k
g:
	B = Fn15109(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = B
	goto h
}
func Fn15730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, i, s, t, u, j, v, c, w, x, d, l, y, n, g int32
	var e, o, z, p, A, h, k, B, C, D, E, f int32
	var F, G, q, H, I int64
	r = m.G0
	b = r - 96
	m.G0 = b
	i = Fn15434(m, l2, l0, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if i == 0 {
		goto c
	}
	c = Fn15430(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15436(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l1 == 0 {
		f = c
		goto b
	}
	if c == 0 {
		f = c
		goto b
	}
	d = b + 32
	l = 0
	if l1 == l {
		n = l
		goto d
	}
	y = Fn27955(m, l1)
	a = m.M
	n = y
d:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 8445505
	g = b + 52
	if l3 != 0 {
		goto e
	}
	h = g
f:
	k = b + 12
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	q = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(k))) = q
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = B
	H = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(h))) = I
	C = Fn15433(m, c, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 0 < C {
		f = c
		goto b
	}
	Fn15431(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = 0
b:
	m.G0 = b + 96
	return f
a:
	return 0
c:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8981337, 401, 8791373)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 15, 524557, j, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = j
	goto b
e:
	e = b + 12
	o = 0
	if l3 == o {
		p = o
		goto g
	}
	z = Fn27955(m, l3)
	a = m.M
	p = z
g:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(e))) = 8549431
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = A
	F = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(g))) = G
	h = b + 72
	goto f
}
func Fn15738(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t, f, g, u, v, w, x, c, y, h, z, A, B, i int32
	var C, j, k, b, d, l, e, D, n, E, F, G, H, I, J, K int32
	var L, o, p, N, q, O int32
	r = m.G0
	m.G0 = r - 32
	s = m.G0
	if s < 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if t != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto h
	}
	w = m.T0[f].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	h = base.I32_rem_u_s(c, y)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(h) < uint32(z) {
		goto j
	}
	i = h
k:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = C + i<<2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto c
	}
	d = k
	e = j
	b = d
	l = e
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if D != c {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n != 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, I, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o != 0 {
		d = o
		e = b + 4
		b = d
		l = e
		goto l
	}
c:
	q = 0
n:
	O = m.G0
	m.G0 = O + 32
	return q
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	goto g
h:
	u = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l1, f)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		c = u
		goto i
	}
a:
	return 0
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	B = base.I32_rem_u_s(c, A)
	i = B
	goto k
o:
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if p == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	q = N
	goto n
b:
	goto o
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, E, l1, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn15764(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, s, t, u, v, w, x, f, y, g, c, h, i, z, j int32
	var k, l, A, B, C, D, E, F, n, G, o, b, H, p, q, r int32
	d = 0
	if l0 == d {
		goto d
	}
	if l0 == 25696076 {
		goto e
	}
	A = Fn16044(m, 25696244, 10066)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		b = d
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[135]))
	if C == 0 {
		b = d
		goto b
	}
	D = Fn16044(m, 25696252, 10067)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		b = d
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[136]))
	if F == 0 {
		b = d
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[137]))
	if uint32(n) <= 255 {
		goto f
	}
	o = 0
g:
	b = o
b:
	H = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	if H&1 != 0 {
		goto h
	}
	p = b
i:
	if b != 0 {
		goto j
	}
	q = p
k:
	if l0 == q {
		goto l
	}
	r = 8433606
m:
	return r
d:
	e = 0
	s = Fn16044(m, 25696244, 10066)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		c = e
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[135]))
	if u == 0 {
		c = e
		goto c
	}
	v = Fn16044(m, 25696252, 10067)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		c = e
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[136]))
	if x == 0 {
		c = e
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[137]))
	if uint32(f) <= 255 {
		goto n
	}
	g = 0
o:
	c = g
c:
	h = 8433671
	i = 8433634
	z = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	if z&1 != 0 {
		goto p
	}
	j = i
q:
	if c != 0 {
		goto r
	}
	k = j
s:
	if c == 25696076 {
		goto t
	}
	l = k
u:
	return l
a:
	return 0
n:
	y = *(*int32)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[138])))
	g = y
	goto o
p:
	j = h
	goto q
r:
	k = i
	goto s
t:
	l = h
	goto u
e:
	return 8433671
f:
	G = *(*int32)(unsafe.Add(a, uint32(n<<3)+uint32(_consts[138])))
	o = G
	goto g
h:
	p = 25696076
	goto i
j:
	q = b
	goto k
l:
	r = 8433634
	goto m
}
func Fn15860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, c, d, f, j, k, t, u, l, v, n, w, g, o, x int32
	var h, y, z, p, A, q, i, r, B, C, s, D, E int32
	b = l0
	e = l3
	c = 0
b:
	d = e
c:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if f == 0 {
		goto d
	}
	j = d + 1
	if f == 58 {
		d = j
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if k == 0 {
		goto e
	}
	n = (k - 48) & 255
	if uint32(n) <= 54 {
		goto f
	}
	g = -1
g:
	o = (f - 48) & 255
	if uint32(o) <= 54 {
		goto h
	}
	h = -1
i:
	if g|h < 0 {
		goto j
	}
	q = d + 2
	i = c + 1
	r = 0
	if b == r {
		b = r
		e = q
		c = i
		goto b
	}
	if uint32(l1) < uint32(i) {
		goto k
	}
	E = h<<4 | g
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(E)
	b = b + 1
	e = q
	c = i
	goto b
d:
	if l2 != 0 {
		goto l
	}
m:
	return 1
e:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8977817, 229, 8629511)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 15, 103, l, l)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		return 0
	}
a:
	return 0
f:
	w = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[139])))
	g = w
	goto g
h:
	x = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[139])))
	h = x
	goto i
j:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8977817, 235, 8629511)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 15, 102, p, p)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
k:
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8977817, 241, 8629511)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = 0
	Fn14961(m, 15, 116, s, s)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	goto m
}
func Fn15868(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, t, u, k, d, e, f, l, n, o, v, w, p, g, q, r int32
	var h, x, y, z, A, i, s, B, j, b int32
	c = 0
	if l1 == c {
		b = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if t == 0 {
		b = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u-k) < uint32(l1) {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(l1) <= uint32(e-k) {
		goto b
	}
	if uint32(e) < uint32(l1) {
		goto d
	}
	f = e
e:
	l = f << 1
	if uint32(l) <= 256 {
		goto f
	}
	n = l
g:
	if f < 0 {
		goto h
	}
	o = n
i:
	v = Fn14434(m, d, o)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto j
	}
	if v == 0 {
		b = c
		goto a
	}
b:
	if l2 == 0 {
		b = 1
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p == 0 {
		goto k
	}
	h = p
l:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if x&1 != 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = h + A
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	s = 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if B&s == 0 {
		b = s
		goto a
	}
	j = i - l1
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	b = 1
a:
	return b
d:
	f = l1
	goto e
f:
	n = 256
	goto g
h:
	o = -1
	goto i
j:
	return 0
k:
	g = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q == g {
		j = g
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if r == 0 {
		j = g
		goto c
	}
	h = r
	goto l
m:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = h + y - z
	goto n
}
func Fn16071(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, d, u, P, v, Q, w, R, S, T, U, V, l, W, f, b int32
	var X, x, y, z, A, B, n, C, h, i, Y, o, p, Z, g, D int32
	var q, E, F, c, G, aa, H, r, s, I, t, J, K, j, k, L int32
	var N, ab, ac, ad, ae, af, ag, e int32
	_ = ac
	O = m.G0
	d = O - 16
	m.G0 = d
	if l1 != 0 {
		goto c
	}
	u = Fn16072(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if u == 0 {
		goto e
	}
	w = u
f:
	R = Fn16067(m, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = R
b:
	m.G0 = d + 16
	return e
c:
	f = 0
	b = Fn14041(m, f, f, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if b <= 0 {
		e = f
		goto b
	}
	if b < 0 {
		goto g
	}
	x = 2
	if uint32(b) < 128 {
		n = x
		goto h
	}
	y = x
	z = b
i:
	A = y + 1
	B = int32(uint32(z) >> 8)
	if B != 0 {
		y = A
		z = B
		goto i
	}
	n = A
h:
	if b^2147483647 <= n {
		goto j
	}
	C = b + n
k:
	h = C
l:
	if h < 0 {
		e = f
		goto b
	}
	i = Fn15838(m, h, 8976608, 378)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if i == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	o = d + 12
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = 6
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(Z)
	g = p + 1
	if 128 <= b {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(o))) = p + 2
n:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = Fn14041(m, ab, b, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	ae = Fn14044(m, 0, d+8, h)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn15841(m, i, 8976608, 389)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = ae
	goto b
o:
	T = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	if uint32(T-48) < 10 {
		goto c
	}
	Fn14959(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn14960(m, 8976608, 363, 8725868)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 8, 103, l, l)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		e = l
		goto b
	}
a:
	return 0
e:
	v = Fn16073(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if v == 0 {
		goto o
	}
	w = v
	goto f
g:
	h = -1
	goto l
j:
	C = -1
	goto k
m:
	D = 0
	q = 1
	E = b
p:
	F = 1
	c = D + F
	G = int32(uint32(E) >> 8)
	if G != 0 {
		D = c
		q = q + F
		E = G
		goto p
	}
	aa = c | 128
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aa)
	if c&3 != 0 {
		goto q
	}
	J = b
	K = c
r:
	if 3 <= uint32(c-1) {
		goto s
	}
d:
	*(*int32)(unsafe.Add(a, uint32(o))) = c + g + 1
	goto n
q:
	H = 0
	r = b
	s = H
t:
	*(*uint8)(unsafe.Add(a, uint32(s+(c+g)))) = uint8(r)
	I = int32(uint32(r) >> 8)
	t = s - 1
	if H-q&3 != t {
		r = I
		s = t
		goto t
	}
	J = I
	K = c + t
	goto r
s:
	j = J
	k = K - 3
u:
	L = 8
	*(*int32)(unsafe.Add(a, uint32(k+g))) = int32(uint32((j^base.I32_rotr(j, int32(16)))&-16711936)>>(uint(L)%32)) ^ base.I32_rotr(j, L)
	N = 4
	if N < k+3 {
		j = 0
		k = k - N
		goto u
	}
	goto d
	goto d
}
func Fn16072(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, i, b, f, j, k, l, n, o, p, q, r, s, t, u, v int32
	var c, w, x, g, y, z, A, h, d int32
	_ = n
	e = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
	f = Fn16063(m, b+20, 23516304, 1493, 4, 10210, e, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	n = Fn15816(m, 64)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn16044(m, 25699264, 10203)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[141]))
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[142]))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 1 {
		goto e
	}
b:
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8976608, 599, 8890314)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 8, 786703, c, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = c
c:
	m.G0 = b + 48
	return d
a:
	return 0
d:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	l = *(*int32)(unsafe.Add(a, uint32(k*24)+uint32(_consts[140])))
	d = l
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 24
	x = *(*int32)(unsafe.Add(a, _consts[143]))
	g = Fn15738(m, x, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if g != 0 {
		goto f
	}
	h = 0
g:
	d = h
	goto c
f:
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	h = A
	goto g
}
func Fn16073(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, i, b, f, j, k, l, n, o, p, q, r, s, t, u, v int32
	var c, w, x, g, y, z, A, h, d int32
	_ = n
	e = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
	f = Fn16063(m, b+20, 23510320, 1493, 4, 10211, e, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	n = Fn15816(m, 64)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn16044(m, 25699264, 10203)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[141]))
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[142]))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 1 {
		goto e
	}
b:
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8976608, 574, 8890325)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 8, 786703, c, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = c
c:
	m.G0 = b + 48
	return d
a:
	return 0
d:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	l = *(*int32)(unsafe.Add(a, uint32(k*24)+uint32(_consts[140])))
	d = l
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 24
	x = *(*int32)(unsafe.Add(a, _consts[143]))
	g = Fn15738(m, x, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if g != 0 {
		goto f
	}
	h = 0
g:
	d = h
	goto c
f:
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	h = A
	goto g
}
func Fn16200(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, n, o, p, j, q, r, s, t, u, k, v, h, c, w int32
	var x, y, z, A, B, C, d, e, f, D, E, i, F, G, H, l int32
	g = 0
	b = Fn14131(m, 23328664)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14046(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn16067(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if 0 < l2 {
		goto d
	}
e:
	B = Fn16457(m, l0, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		l = 1
		goto f
	}
	d = 524303
	e = g
	f = 89
b:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8977748, f, 8630963)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 33, d, i, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14084(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn14172(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = i
f:
	return l
a:
	return 0
c:
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8977748, 66, 8630963)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 33, 524301, j, j)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
d:
	k = Fn14131(m, 23328344)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	h = 524301
	if k == 0 {
		d = h
		e = g
		f = 73
		goto b
	}
	c = Fn14086(m, 2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c == 0 {
		d = h
		e = g
		f = 77
		goto b
	}
	x = Fn14032(m, c, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		z = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(z)+4)) = c
		A = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(A))) = 2
		goto e
	}
	d = h
	e = c
	f = 81
	goto b
}
func Fn16274(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, l, d, n, b, o, p, q, r, s, e, f, t, g, u int32
	var h, i, v, w, x, y, j, z, A, B, C, D int32
	c = 0
	if l0 == c {
		goto b
	}
	b = Fn15839(m, 20, 8985716, 350)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
d:
	return 0
b:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8985716, 346, 8425229)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 6, 218, d, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	if l1 == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = p + 1
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = r
	f = s
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+108))
	h = u
h:
	i = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, h, f, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if i != 0 {
		goto i
	}
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8985716, 371, 8425229)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 6, 524294, j, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.T0[A].(func(*base.Module, int32))(m, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15841(m, b, 8985716, 374)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn16275(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
e:
	e = c
	f = 0
	goto f
g:
	h = 0
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w + 1
	return b
}
func Fn16358(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, r, s, l, t, e, u, f, v, g, w, n, b, x, o, h int32
	var c, y, p, i, d, z, q, j, A, B, C, D, E, F, G, H int32
	var I, J, K, L int64
	k = 0
	if l0 == k {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	s = *(*int32)(unsafe.Add(a, _consts[144]))
	I = *(*int64)(unsafe.Add(a, uint32(l0)))
	J = *(*int64)(unsafe.Add(a, _consts[145]))
	K = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	L = *(*int64)(unsafe.Add(a, _consts[146]))
	l = base.B2i32(base.I64_extend_i32_u(r^s)|(I^J|(K^L)) == 0)
i:
	if l != 0 {
		goto e
	}
	if l0 == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = t
k:
	if l0 == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = u
m:
	if l0 == 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = v
o:
	if l0 == 0 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = w
q:
	if e != 64 {
		goto r
	}
	h = 0
s:
	if f != 911 {
		goto t
	}
	i = k
u:
	if g != 64 {
		goto v
	}
	j = 0
w:
	if h == 0 {
		goto f
	}
	A = Fn15901(m, l1, l2, 8445505, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	if A != 0 {
		goto f
	}
	return 0
e:
	return 1
h:
	l = 1
	goto i
j:
	e = 64
	goto k
l:
	f = 911
	goto m
n:
	g = 64
	goto o
p:
	n = 20
	goto q
r:
	switch e - 672 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	default:
	}
	switch e - 1094 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	if e == 64 {
		b = 23545632
		goto a
	}
	o = 0
D:
	h = o
	goto s
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = x
	goto D
C:
	b = 23545680
	goto a
B:
	b = 23545672
	goto a
z:
	b = 23545664
	goto a
y:
	b = 23545656
	goto a
x:
	b = 23545648
	goto a
A:
	b = 23545640
	goto a
t:
	switch f - 672 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	default:
	}
	switch f - 1094 {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
	if f == 64 {
		c = 23545632
		goto b
	}
	p = 0
K:
	i = p
	goto u
b:
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = y
	goto K
J:
	c = 23545680
	goto b
I:
	c = 23545672
	goto b
G:
	c = 23545664
	goto b
F:
	c = 23545656
	goto b
E:
	c = 23545648
	goto b
H:
	c = 23545640
	goto b
v:
	switch g - 672 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	default:
	}
	switch g - 1094 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
	if g == 64 {
		d = 23545632
		goto c
	}
	q = 0
R:
	j = q
	goto w
c:
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = z
	goto R
Q:
	d = 23545680
	goto c
P:
	d = 23545672
	goto c
N:
	d = 23545664
	goto c
M:
	d = 23545656
	goto c
L:
	d = 23545648
	goto c
O:
	d = 23545640
	goto c
f:
	if i == 0 {
		goto g
	}
	C = Fn15901(m, l1, l2, 8770321, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	if C != 0 {
		goto g
	}
	return 0
d:
	return 0
g:
	if j == 0 {
		goto S
	}
	E = Fn15901(m, l1, l2, 8445217, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	if E == 0 {
		return 0
	}
S:
	G = Fn15900(m, l1, l2, 8685762, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	if G != 0 {
		goto e
	}
	return 0
}
func Fn16836(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, d, p, q, r, e, s, f, t, u, v, g int32
	var w, x, y, h, z, A, B, i, C, j, b int32
	if l0 != 0 {
		goto c
	}
d:
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8978652, 400, 8407328)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 11, 108, d, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
e:
	if c == 0 {
		goto f
	}
	f = Fn15599(m, c, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	switch f + 2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		j = f
		goto j
	default:
	}
k:
	j = 0
j:
	b = j
b:
	return b
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = Fn17005(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	goto d
a:
	return 0
f:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8978652, 409, 8407269)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 11, 786690, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = 0
	goto b
g:
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8978652, 422, 8407269)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 11, 117, i, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto k
h:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8978652, 419, 8407269)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 11, 115, h, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = 0
	goto b
i:
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8978652, 416, 8407269)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 11, 116, g, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = 0
	goto b
}
func Fn16912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, f, b, r, g, h, s, t, u, v, w, x, y, z, A int32
	var B, e, C, D, i, c, E, j, k, l, n, F, o, G, d, H int32
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	b = Fn15839(m, 8, 8974803, 637)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
f:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if b == g {
		goto g
	}
	h = Fn16861(m, l1, 1, f, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h == 1 {
		goto h
	}
	o = h
i:
	Fn16856(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = o
b:
	H = m.G0
	m.G0 = H + 32
	return d
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto f
g:
	d = -1
	goto b
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = Fn16913(m, l1, x, -1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	Fn16856(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = 1
	goto b
c:
	e = Fn16866(m, l1, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e == 0 {
		goto j
	}
	i = 0
	c = Fn16914(m, l1, i, e, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if c != 0 {
		goto k
	}
	n = i
l:
	Fn16528(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = n
	goto i
j:
	Fn16856(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = -1
	goto b
k:
	j = 1
	k = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = k + j
	if 0 < k {
		goto m
	}
	l = -1
n:
	n = l
	goto l
m:
	l = j
	goto n
}
func Fn17163(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, c, d, e, v, f, g, h, w, i, j, k, x, l, n int32
	var y, o, p, z, q, r, A, s, t, B, C int32
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	b = u + l1&255
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(b)
	c = 8
	d = int32(uint32(l1) >> (uint(c) % 32))
	e = int32(uint32(b) >> (uint(c) % 32))
	if d|e == 0 {
	} else {
		v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
		f = v + (e + d&255)
		*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(f)
		g = int32(uint32(l1) >> 16)
		h = int32(uint32(f) >> 8)
		if g|h == 0 {
		} else {
			w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
			i = w + (h + g&255)
			*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(i)
			j = int32(uint32(l1) >> 24)
			k = int32(uint32(i) >> 8)
			if j|k == 0 {
			} else {
				x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
				l = x + (j + k)
				*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(l)
				n = int32(uint32(l) >> 8)
				if n == 0 {
				} else {
					y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
					o = n + y
					*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(o)
					p = int32(uint32(o) >> 8)
					if p == 0 {
					} else {
						z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
						q = p + z
						*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(q)
						r = int32(uint32(q) >> 8)
						if r == 0 {
						} else {
							A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
							s = r + A
							*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(s)
							t = int32(uint32(s) >> 8)
							if t == 0 {
							} else {
								B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
								C = B + t
								*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(C)
							}
						}
					}
				}
			}
		}
	}
	return
}
func Fn17270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var V, W, aE, X, Y, Z, aF, aG, aH, b, d, aa, ab, t, l, n int32
	var e, o, u, v, w, x, y, z, A, ac, B, f, aI, k, C, aJ int32
	var aK, ad, aL, aM, D, aN, ae, aO, af, ag, E, ah, ai, p, F, aj int32
	var q, h, ak, al, am, an, G, g, aP, H, aQ, aR, aS, aT, I, J int32
	var K, L, aU, ao, ap, N, aq, ar, r, O, as, s, i, at, au, av int32
	var aw, P, c, aV, Q, aW, aX, aY, aZ, R, S, T, j, a0, a1, U int32
	var a2, a3, a4, ax, a5, ay, a6, az, aA, a7, aB, a8, a9, ba, bb, aC int32
	var bc, bd, aD, be int32
	_ = a7
	V = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	aE = W&253 | l6<<1
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(aE)
	if l6 != 0 {
		goto f
	}
	X = 11007
g:
	if l6 != 0 {
		goto h
	}
	Y = 11009
i:
	if W&1 != 0 {
		goto j
	}
	Z = Y
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = Z
	if l3 != 0 {
		goto l
	}
m:
	if l1 != 0 {
		goto n
	}
o:
	ba = Fn17277(m, l0, l5)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aC = ba
p:
	return aC
f:
	X = 11006
	goto g
h:
	Y = 11008
	goto i
j:
	Z = X
	goto k
q:
	Fn14959(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn14960(m, 8978565, 124, 8474033)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aD = 0
	Fn14961(m, 57, 105, aD, aD)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	return 0
l:
	aF = Fn17550(m, l0, l3, l4)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		aC = V
		goto p
	}
	goto m
a:
	return 0
n:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l2 != aH {
		goto q
	}
	b = l0 + 128
	d = l2 << 3
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	ab = 0
	if base.B2i32(aa&64 == ab)^int32(uint32(aa&2)>>1) == ab {
		goto r
	}
	a7 = Fn17159(m, l1, d, b)
	a = m.M
	aB = 10956
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aB
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	a9 = a8 | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(a9)
	goto o
r:
	if l1 == 0 {
		goto b
	}
	if b == 0 {
		goto b
	}
	if d == 128 {
		goto c
	}
	if d == 256 {
		goto c
	}
	if d == 192 {
		goto c
	}
t:
	aB = 10896
	goto s
b:
	goto t
c:
	if d == 128 {
		goto u
	}
	if d == 192 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 14
d:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = 16
	n = -16711936
	e = 8
	o = int32(uint32((t^base.I32_rotr(t, l))&n)>>(uint(e)%32)) ^ base.I32_rotr(t, e)
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = int32(uint32((u^base.I32_rotr(u, l))&n)>>(uint(e)%32)) ^ base.I32_rotr(u, e)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = int32(uint32((w^base.I32_rotr(w, l))&n)>>(uint(e)%32)) ^ base.I32_rotr(w, e)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = int32(uint32((y^base.I32_rotr(y, l))&n)>>(uint(e)%32)) ^ base.I32_rotr(y, e)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	if d == 128 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = 16
	ai = -16711936
	p = 8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = int32(uint32((E^base.I32_rotr(E, ah))&ai)>>(uint(p)%32)) ^ base.I32_rotr(E, p)
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aj = int32(uint32((F^base.I32_rotr(F, ah))&ai)>>(uint(p)%32)) ^ base.I32_rotr(F, p)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	if d == 192 {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aq = 16
	ar = -16711936
	r = 8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = int32(uint32((N^base.I32_rotr(N, aq))&ar)>>(uint(r)%32)) ^ base.I32_rotr(N, r)
	O = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	as = int32(uint32((O^base.I32_rotr(O, aq))&ar)>>(uint(r)%32)) ^ base.I32_rotr(O, r)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as
	if d != 256 {
		goto b
	}
	s = -192
	i = as
	at = z
	au = o
	av = v
	aw = x
	P = 23601072
y:
	c = s + b
	aV = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = 1020
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>22)&Q)+uint32(_consts[147]))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>14)&Q)+uint32(_consts[148]))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&Q)+uint32(_consts[149]))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(i&255<<2)+uint32(_consts[150]))))
	R = aV ^ (aW ^ (aX<<24 ^ au ^ aY<<16 ^ aZ<<8))
	*(*int32)(unsafe.Add(a, uint32(c+224))) = R
	S = R ^ av
	*(*int32)(unsafe.Add(a, uint32(c+228))) = S
	T = S ^ aw
	*(*int32)(unsafe.Add(a, uint32(c+232))) = T
	j = at ^ T
	*(*int32)(unsafe.Add(a, uint32(c+236))) = j
	if s == 0 {
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(j&255<<2)+uint32(_consts[147]))))
	a1 = *(*int32)(unsafe.Add(a, uint32(c+208)))
	U = 1020
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>22)&U)+uint32(_consts[148]))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>14)&U)+uint32(_consts[149]))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&U)+uint32(_consts[150]))))
	ax = a0 ^ (a1 ^ a2<<24 ^ a3<<16 ^ a4<<8)
	*(*int32)(unsafe.Add(a, uint32(c+240))) = ax
	a5 = *(*int32)(unsafe.Add(a, uint32(c+212)))
	ay = a5 ^ ax
	*(*int32)(unsafe.Add(a, uint32(c+244))) = ay
	a6 = *(*int32)(unsafe.Add(a, uint32(c+216)))
	az = a6 ^ ay
	*(*int32)(unsafe.Add(a, uint32(c+248))) = az
	aA = i ^ az
	*(*int32)(unsafe.Add(a, uint32(c+252))) = aA
	s = s + 32
	i = aA
	at = j
	au = R
	av = S
	aw = T
	P = P + 4
	goto y
u:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 10
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 12
	goto d
e:
	goto b
w:
	A = -160
	ac = o
	B = 23601072
z:
	f = b + A
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	k = *(*int32)(unsafe.Add(a, uint32(f+172)))
	C = 1020
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>14)&C)+uint32(_consts[148]))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&C)+uint32(_consts[149]))))
	ad = 16
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(k&255<<2)+uint32(_consts[150]))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>22)&C)+uint32(_consts[147]))))
	D = aI ^ (aJ<<24 ^ ac ^ aK<<(uint(ad)%32) ^ aL<<8 ^ aM)
	*(*int32)(unsafe.Add(a, uint32(f+176))) = D
	aN = *(*int32)(unsafe.Add(a, uint32(f+164)))
	ae = aN ^ D
	*(*int32)(unsafe.Add(a, uint32(f+180))) = ae
	aO = *(*int32)(unsafe.Add(a, uint32(f+168)))
	af = aO ^ ae
	*(*int32)(unsafe.Add(a, uint32(f+184))) = af
	*(*int32)(unsafe.Add(a, uint32(f+188))) = k ^ af
	ag = A + ad
	if ag != 0 {
		A = ag
		ac = D
		B = B + 4
		goto z
	}
	goto e
x:
	q = -168
	h = aj
	ak = z
	al = o
	am = v
	an = x
	G = 23601072
A:
	g = q + b
	aP = *(*int32)(unsafe.Add(a, uint32(G)))
	H = 1020
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>22)&H)+uint32(_consts[147]))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>14)&H)+uint32(_consts[148]))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>6)&H)+uint32(_consts[149]))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(h&255<<2)+uint32(_consts[150]))))
	I = aP ^ (aQ ^ (aR<<24 ^ al ^ aS<<16 ^ aT<<8))
	*(*int32)(unsafe.Add(a, uint32(g+192))) = I
	J = I ^ am
	*(*int32)(unsafe.Add(a, uint32(g+196))) = J
	K = J ^ an
	*(*int32)(unsafe.Add(a, uint32(g+200))) = K
	L = ak ^ K
	*(*int32)(unsafe.Add(a, uint32(g+204))) = L
	if q == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g+184)))
	ao = aU ^ L
	*(*int32)(unsafe.Add(a, uint32(g+208))) = ao
	ap = h ^ ao
	*(*int32)(unsafe.Add(a, uint32(g+212))) = ap
	q = q + 24
	h = ap
	ak = L
	al = I
	am = J
	an = K
	G = G + 4
	goto A
}
func Fn17311(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, p, b, j, d, g, h, k, q, l, e, n, o, r, s, t int32
	var u, i, v, w, x, y, z, A, c int32
	f = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	if l0 == f {
		goto d
	}
	if l1 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 0 {
		goto b
	}
	d = l1
	g = j
	h = f
	k = f
e:
	q = Fn27948(m, 8685433, g)
	a = m.M
	if q != 0 {
		goto f
	}
	if h != 0 {
		goto g
	}
	l = d
	e = d
h:
	n = d + 20
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o != 0 {
		d = n
		g = o
		h = l
		k = e
		goto e
	}
	if e == 0 {
		goto b
	}
	r = Fn15912(m, e, b+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if w == x {
		goto b
	}
	c = 0
c:
	m.G0 = b + 16
	return c
d:
	c = 0
	goto c
g:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8964695, 38, 8610928)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn14961(m, 57, 252, 8908320, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = 0
	goto c
b:
	c = 1
	goto c
f:
	l = h
	e = k
	goto h
a:
	return 0
i:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8976633, 261, 8529171)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 103, i, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = i
	goto c
}
func Fn17605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, b, e, k, l, f, n, g, h, o, i, p, j, q int32
	if l2 == 0 {
		goto d
	}
	c = l3 << 3
	if c == 0 {
		b = 1
		goto a
	}
	if uint32(c) < 256 {
		b = 1
		goto a
	}
	if uint32(c) < 65536 {
		b = 2
		goto a
	}
	if uint32(c) < 16777216 {
		goto e
	}
	d = 4
f:
	b = d
a:
	e = b + l3 + 1
	if 516 < uint32(e) {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(b)
	g = l0 + b
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(c)
	h = b - 1
	if h == 0 {
		goto b
	}
	o = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l0+h))) = uint8(o)
	i = b - 2
	if i == 0 {
		goto b
	}
	p = int32(uint32(c) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(l0+i))) = uint8(p)
	j = b - 3
	if j == 0 {
		goto b
	}
	q = int32(uint32(c) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l0+j))) = uint8(q)
b:
	if l3 != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	return 1
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	return 1
e:
	d = 3
	goto f
g:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	Fn14960(m, 8985313, 92, 8754632)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	f = 0
	Fn14961(m, 57, 202, f, f)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
c:
	return 0
h:
	base.MemoryCopy(m, g+1, l2, l3)
	goto i
}
func Fn17672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, i, j, k, l, f, n, d, o, g, e, p, q, h, r, s int32
	var t, u, c int32
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if i != 0 {
		c = b
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if j != 0 {
		c = b
		goto a
	}
	if l5 != 0 {
		goto e
	}
f:
	if l4 != 32 {
		goto g
	}
	f = 0
h:
	if f != 0 {
		c = b
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if n != 0 {
		c = b
		goto a
	}
	if l5 == 0 {
		goto d
	}
	d = Fn15838(m, l6, 8972953, 52)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = d
	g = 0
	if d == g {
		h = g
		goto i
	}
	if l6 == 0 {
		goto d
	}
	base.MemoryCopy(m, d, l5, l6)
d:
	if l3 == 0 {
		goto c
	}
	e = Fn15838(m, l4, 8972953, 59)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = e
	if e != 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	h = q
i:
	Fn15848(m, h, l6, 8972953, 69)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	Fn15848(m, s, l4, 8972953, 70)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+148)) = 0
	return 0
a:
	return c
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if l6 != l {
		c = b
		goto a
	}
	goto f
g:
	f = l3
	goto h
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = (u | l1) & (l2 ^ -1)
	c = 1
	goto a
j:
	if l4 == 0 {
		goto c
	}
	base.MemoryCopy(m, e, l3, l4)
	goto c
b:
	return 0
}
func Fn17875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, i, e, j, k, c, l, d, n, f, o, p, q, r, s, g int32
	var h int32
	var t int64
	_ = r
	b = Fn15839(m, 400, 8988415, 337)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
c:
	if b != 0 {
		goto d
	}
	h = 0
e:
	return h
a:
	return 0
b:
	e = 0
	base.MemoryFill(m, b, e, int32(200))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = 4294967295
	j = 31
	*(*uint8)(unsafe.Add(a, uint32(b)+380)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 136
	t = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	k = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = k
	goto c
d:
	c = Fn15855(m, b, 400, 8982681, 436)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = Fn15838(m, 400, 8982681, 437)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
	f = 0
g:
	if f == 0 {
		goto h
	}
	r = Fn17787(m, c, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 400
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	h = 1
	goto e
f:
	f = c
	goto g
h:
	Fn15841(m, b, 8982681, 439)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15841(m, c, 8982681, 440)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15841(m, d, 8982681, 441)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
}
func Fn18670(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, f, e, n, d, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, g, B, h, C, D, i, E, j, F, G, H, I, b int32
	var k int32
	c = 0
	l = m.G0
	f = 16
	e = l - f
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	n = m.G0
	d = n - f
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	if c <= l1 {
		goto c
	}
d:
	q = Fn15881(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		b = c
		goto a
	}
	s = Fn18671(m, l0, e+12, d+4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		b = c
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u&128 != 0 {
		goto e
	}
f:
	x = Fn15872(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		b = c
		goto a
	}
	z = Fn15882(m, l0, 2, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		b = c
		goto a
	}
	if l1 < 0 {
		goto g
	}
	g = d + 12
	if g == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	h = 1
i:
	if h == 0 {
		b = c
		goto a
	}
	C = Fn15872(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == 0 {
		b = c
		goto a
	}
	i = d + 8
	if i == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	j = 1
k:
	if j == 0 {
		b = c
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F == G {
		b = 1
		goto a
	}
	H = Fn15882(m, l0, base.I64_extend_i32_u(l1|160), 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	b = base.B2i32(H != 0)
a:
	k = 16
	m.G0 = d + k
	m.G0 = e + k
	return b
c:
	if 30 < uint32(l1) {
		b = c
		goto a
	}
	o = Fn15881(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		b = c
		goto a
	}
	goto d
b:
	return 0
e:
	v = Fn15882(m, l0, 0, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v == 0 {
		b = c
		goto a
	}
	goto f
g:
	b = 1
	goto a
h:
	h = 0
	goto i
j:
	j = 0
	goto k
}
func Fn18789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, o, c, d, p, h, q, i, j, k, r, s, l, t, u, n int32
	var v, w, g, x, y, z, A, e, B, f int32
	b = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	if l1&7 == b {
		f = b
		goto d
	}
	if l0 == 0 {
		f = b
		goto d
	}
	d = Fn15889(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		f = b
		goto d
	}
	if l1&132 != 0 {
		goto f
	}
	if l1&3 == 0 {
		goto b
	}
g:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	j = c + 8
	k = c + 12
	if j != 0 {
		goto h
	}
i:
	if k != 0 {
		goto j
	}
k:
	if l1&1 == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l == 0 {
		goto e
	}
	t = Fn15903(m, d, 0, 8426733, l)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto l
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == 0 {
		goto b
	}
	v = Fn15903(m, d, 0, 8990353, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
l:
	e = b
c:
	Fn15890(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = e
d:
	m.G0 = c + 16
	return f
a:
	return 0
b:
	g = Fn15899(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g == 0 {
		e = b
		goto c
	}
	y = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, g, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15948(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = y
	goto c
f:
	h = Fn15701(m, l0+8, d, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if l1&3 != 0 {
		goto m
	}
	if h == 0 {
		e = b
		goto c
	}
	goto b
m:
	if h == 0 {
		e = b
		goto c
	}
	goto g
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	goto i
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	goto k
}
func Fn18872(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, t, d, k, e, f, l, g, u, h, n, o, p, i, q, r int32
	var v, w, x, s, j, y, z, A, B, C, D, E, c int32
	b = 0
	t = m.G0
	d = t - 16
	m.G0 = d
	if l0 == b {
		goto e
	}
	if l1 == 0 {
		i = b
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		i = b
		goto c
	}
	e = l1
	f = k
	l = b
	g = b
f:
	u = Fn27948(m, 8426733, f)
	a = m.M
	if u != 0 {
		goto g
	}
	if g != 0 {
		goto h
	}
	h = e
	n = e
i:
	o = e + 20
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != 0 {
		e = o
		f = p
		l = h
		g = n
		goto f
	}
	i = h
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != 0 {
		goto j
	}
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s != 0 {
		goto l
	}
d:
	c = 1
b:
	m.G0 = d + 16
	return c
e:
	c = 0
	goto b
h:
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8964295, 181, 8614686)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	Fn14961(m, 57, 252, 8908320, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = 0
	goto b
g:
	h = l
	n = g
	goto i
j:
	r = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = Fn15902(m, r, i, 8426733, q, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		c = r
		goto b
	}
	goto k
a:
	return 0
l:
	j = 0
	y = Fn15108(m, s)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn15901(m, j, j, 8607473, y)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		c = j
		goto b
	}
	goto d
	goto d
}
func Fn19124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, p, q, b, i, c, j, d, k, l, n, e, f int32
	var r, s, t, u, v, w, x, y, o, g, z, A, B, C, D, E int64
	var F, G int64
	h = 0
	p = Fn19125(m, l0, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		f = h
		goto a
	}
	if l1 == 0 {
		goto c
	}
	if l2 != 16 {
		f = h
		goto a
	}
	b = l0 + 8
	i = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if i != 0 {
		goto d
	}
	c = 2
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if j != 0 {
		goto f
	}
	d = 4
g:
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto h
	}
	k = 4
i:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	if c != 0 {
		goto j
	}
	l = 2
k:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if n != 0 {
		goto l
	}
	e = 16
m:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o ^ 8317987319222330741
	if e == 16 {
		goto n
	}
o:
	z = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = G
	f = 1
a:
	return f
b:
	return 0
c:
	r = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	return 1
d:
	c = i
	goto e
f:
	d = j
	goto g
h:
	k = d
	goto i
j:
	l = c
	goto k
l:
	e = n
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g ^ 7237128888997146499
	goto o
}
func Fn19183(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, k, p, e, f, q, r, s, l, g, h, t, u, v, n int32
	var i, j, w, x, y, o, b, z int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == c {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	if p != 1 {
		return 0
	}
c:
	e = 0
d:
	f = e + d
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	if q != 0 {
		b = c
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f+17))))
	if r != 0 {
		b = c
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f+18))))
	if s != 0 {
		b = c
		goto a
	}
	l = e + 3
	if l != 111 {
		e = l
		goto d
	}
	g = 0
e:
	h = g + d
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h+127))))
	if t != 0 {
		b = c
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h+128))))
	if u != 0 {
		b = c
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h+129))))
	if v != 0 {
		b = c
		goto a
	}
	n = g + 3
	if n != 111 {
		g = n
		goto e
	}
	i = 0
f:
	j = i + d
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j+238))))
	if w != 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j+239))))
	if x != 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j+240))))
	if y != 0 {
		goto b
	}
	o = i + 3
	if o != 111 {
		i = o
		goto f
	}
	b = 1
a:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z == 0 {
	}
g:
	return b
h:
	b = 0
	goto a
b:
	goto h
	goto g
}
func Fn19891(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x int32
	var c, y, z int64
	d = m.G0
	b = d - 352
	m.G0 = b
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if e&128 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, _consts[153]))
	h = m.T0[g].(func(*base.Module, int32, int32) int32)(m, f, b - -64)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h != 0 {
		goto d
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if uint64(c) <= 1 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	Fn19851(m, 28, 8574342, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	m.G0 = b + 352
	return
b:
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	Fn19851(m, 28, 8568117, b+48)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = *(*int32)(unsafe.Add(a, _consts[154]))
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, r, b+208)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		goto g
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	Fn19851(m, 28, 8572762, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
e:
	if base.I32_wrap_i64(c) == 1 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	Fn19851(m, 28, 8572790, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
g:
	y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int64)(unsafe.Add(a, uint32(v)+8))
	if y == z {
		goto a
	}
	goto c
	goto c
}
func Fn20062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, r, h, s, t, u, i, j, v, k, c, d, b, l, n, w int32
	var o, e, x, y, z, f, p, A, q int32
	g = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if r < h+l1 {
		goto b
	}
	i = h
c:
	j = 20
	v = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	k = v + i*j
	c = l2
	d = g
d:
	b = k + d
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	n = 1
	w = int32(*(*int8)(unsafe.Add(a, uint32(c+n))))
	*(*int32)(unsafe.Add(a, uint32(b+4))) = w
	o = b + 8
	e = int32(*(*int8)(unsafe.Add(a, uint32(c+2))))
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[155]))))
	if x&n == 0 {
		goto a
	}
	if e <= 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(o))) = y + e
a:
	z = int32(*(*int8)(unsafe.Add(a, uint32(c+3))))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = z
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = f
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(b+2))) = uint16(f)
	p = d + 20
	if l1*j != p {
		c = c + 4
		d = p
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = A + l1
	q = k
e:
	return q
b:
	s = Fn20050(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	if s != 0 {
		q = g
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	i = u
	goto c
f:
	return 0
}
func Fn20123(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, X, Y, Z, l, aa, q, ab, r, ac, s, ad, ae, af, ag int64
	var aF, aG, t, ah, j, u, aH, v, w, x, y, ai, aI, aj, ak, aJ int32
	var aK, aL, f, z, aM, A, B, al, aN, am, an, ao, C, D, aO, E int32
	var ap, F, G, aq, aP, H, ar, aQ, I, as, c, d, g, at, aR, J int32
	var K, h, e, n, aS, L, b, o, aT, au, N, O, P, av, aw, ax int32
	var k, Q, ay, aU, aV, az, i, aA, p, R, S, T, aW, aX, U, aB int32
	var aC, V, aD, aE int32
	_ = aK
	W = 0
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aF != 48 {
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if aG|32 != 120 {
		goto b
	}
	t = 1
l:
	ah = 1
	j = t + ah
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+t+ah))))
	if u == 48 {
		t = j
		goto l
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[156]))))
	if aH&8 == 0 {
		goto m
	}
	v = u
	w = j
	X = W
n:
	x = 1
	Y = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(v<<(uint(x)%32)))>>7)&9+v)&15) | X<<4
	y = w + x
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0+w+x))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[156]))))
	if aI&8 != 0 {
		v = ai
		w = y
		X = Y
		goto n
	}
	aj = y
	Z = Y
	ak = l0 + y
o:
	*(*int64)(unsafe.Add(a, uint32(l1))) = Z
	if 16 < aj-j {
		aE = 2
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	return base.B2i32(aJ != 0)
c:
	return aE
b:
	aK = 9158554
	aL = m.G0
	f = aL - 32
	l = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(f))) = l
	z = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if z == 0 {
		goto p
	}
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	if aM != 0 {
		goto q
	}
	G = 0
r:
	aq = G + 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+G))))
	if aP == z {
		G = aq
		goto r
	}
	H = aq - 1
d:
	ar = H & 1073741823
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ar))))
	I = 0
	as = 1
	aa = 0
	c = 1
	d = l0 + (ar + base.B2i32(aQ != I))
	if uint32(d) <= uint32(l0) {
		h = l0
		e = as
		goto e
	}
	g = l0
s:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[156]))))
	if aR&1 != 0 {
		goto t
	}
	switch at - 43 {
	case 0:
		goto u
	default:
		K = g
	case 2:
		goto v
	}
f:
	h = K
	e = as
e:
	if uint32(d) <= uint32(h) {
		b = h
		goto g
	}
	n = h
w:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aS != 48 {
		b = n
		goto g
	}
	L = n + c
	if uint32(L) < uint32(d) {
		n = L
		goto w
	}
	b = L
g:
	if uint32(d) <= uint32(b) {
		goto x
	}
	o = 0
	q = aa
y:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(o+b))))
	au = aT - 48
	if 9 < uint32(au) {
		O = o
		r = q
		P = I
		goto z
	}
	ab = base.I64_extend_i32_u(au) + q*10
	N = o + c
	if uint32(b+N) < uint32(d) {
		o = N
		q = ab
		goto y
	}
	O = N
	r = ab
	P = 1
z:
	if 0 <= r {
		av = P
		aw = O
		s = r
		goto h
	}
	if e != 0 {
		goto A
	}
	ac = int64(-9223372036854775807 - 1)
B:
	ax = P
	k = O
	ae = ac
C:
	*(*int64)(unsafe.Add(a, uint32(l1))) = ae
	if k != 0 {
		goto i
	}
	if h != b {
		goto i
	}
	i = -1
a:
	aA = 19
	if uint32(k) < uint32(aA) {
		V = i
		goto j
	}
	if uint32(aA) < uint32(k) {
		goto D
	}
	p = 0
	R = b
E:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[159]))))
	aW = base.B2i32(S != T)
	if aW == 0 {
		goto F
	}
G:
	if S != T {
		goto H
	}
	aX = int32(*(*int8)(unsafe.Add(a, uint32(b+18))))
	U = aX - 56
I:
	if U < 0 {
		V = i
		goto j
	}
	if e != 0 {
		goto J
	}
	af = int64(-9223372036854775807 - 1)
K:
	*(*int64)(unsafe.Add(a, uint32(l1))) = af
	if e != 0 {
		goto L
	}
	aB = i
M:
	if U != 0 {
		goto N
	}
	aC = aB
O:
	V = aC
j:
	aD = V
P:
	aE = aD
	goto c
m:
	aj = j
	Z = W
	ak = l0 + j
	goto o
p:
	H = 0
	goto d
q:
	A = 9158555
	B = z
Q:
	al = f + int32(uint32(B)>>3)&28
	aN = *(*int32)(unsafe.Add(a, uint32(al)))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(al))) = int32(int64(aN) | int64(am<<(uint(B)%32)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if an != 0 {
		A = A + am
		B = an
		goto Q
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ao == 0 {
		F = l0
		goto k
	}
	C = l0
	D = ao
R:
	aO = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(D)>>3)&28)))
	if int32(uint32(aO)>>(uint(D)%32))&1 == 0 {
		F = C
		goto k
	}
	E = C + 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ap != 0 {
		C = E
		D = ap
		goto R
	}
	F = E
k:
	H = F - l0
	goto d
t:
	J = g + c
	if uint32(J) < uint32(d) {
		g = J
		goto s
	}
	K = J
	goto f
u:
	K = g + c
	goto f
v:
	h = g + c
	e = 0
	goto e
h:
	if e != 0 {
		goto S
	}
	ad = 0 - s
T:
	ax = av
	k = aw
	ae = ad
	goto C
x:
	av = 1
	aw = 0
	s = aa
	goto h
A:
	ac = 9223372036854775807
	goto B
S:
	ad = s
	goto T
i:
	if ax != 0 {
		i = I
		goto a
	}
	Q = k + b
U:
	ay = 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[156]))))
	if aV&ay == 0 {
		i = ay
		goto a
	}
	az = Q + c
	if uint32(az) < uint32(d) {
		Q = az
		goto U
	}
	i = 0
	goto a
D:
	if e != 0 {
		goto V
	}
	ag = int64(-9223372036854775807 - 1)
W:
	*(*int64)(unsafe.Add(a, uint32(l1))) = ag
	aD = 2
	goto P
F:
	if uint32(p) < 17 {
		p = p + 1
		R = R + c
		goto E
	}
	goto G
H:
	U = (base.I32_extend8_s(S) - base.I32_extend8_s(T)) * 10
	goto I
J:
	af = 9223372036854775807
	goto K
L:
	aB = 3
	goto M
N:
	aC = 2
	goto O
V:
	ag = 9223372036854775807
	goto W
}
func Fn20131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var s, t, h, d, c, i, u, v, l, n, o, w, e, x, y, b int32
	var z, p, A, q, j, r, f, B int32
	var k, C, g int64
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < 0 {
		goto h
	}
	h = l1
	d = l2
	k = l3
i:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
j:
	i = 0
	u = base.B2i32(c < i)
	if c < i {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[160]))
	if v <= c {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, _consts[161]))
	if l == 0 {
		goto k
	}
	n = l + c*20
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 0 <= o {
		e = o
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if w != 1 {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = 8
	g = -1
c:
	if g < 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, _consts[162]))
	b = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, c, h, d&131071)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, _consts[54]))
	if base.B2i32(b < 0)&base.B2i32(p == 27) != 0 {
		goto j
	}
	if b < 0 {
		q = b
		j = p
		goto e
	}
	if d <= b {
		goto f
	}
	if b == 0 {
		goto f
	}
	h = h + b
	d = d - b
	k = k + base.I64_extend_i32_u(b)
	goto i
h:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = m.G0
	m.G0 = B + 32
	return f
n:
	f = 778
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	f = 13
	goto b
o:
	if j != 51 {
		goto n
	}
	r = l0 + 20
	goto g
f:
	if b < d {
		r = l0 + 20
		goto g
	}
	f = 0
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	if q < d {
		goto o
	}
	f = 0
	goto b
l:
	A = *(*int32)(unsafe.Add(a, _consts[54]))
	q = -1
	j = A
	goto e
a:
	x = Fn12000(m, e)
	a = m.M
	if x != 0 {
		goto p
	}
	C = Fn27710(m, e, k, i)
	a = m.M
	g = C
	goto c
d:
	if u == 0 {
		e = c
		goto a
	}
	g = -1
	goto c
k:
	e = c
	goto a
p:
	*(*int32)(unsafe.Add(a, _consts[54])) = 70
	g = -1
	goto c
m:
	return 0
}
func Fn20323(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, f, d, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y int32
	_, _ = t, v
	if l1 != 0 {
		goto d
	}
e:
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < e {
		goto f
	}
g:
	if l0 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(h) <= uint32(l1) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(i) <= uint32(l1) {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l1) < uint32(k) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l1
	return
f:
	b = l1 + 12
	c = 0
i:
	Fn20322(m, l0, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = c + 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < g {
		b = b + 24
		c = d
		goto i
	}
	goto g
a:
	return
b:
	p = *(*int32)(unsafe.Add(a, _consts[163]))
	if p != 0 {
		goto j
	}
k:
	x = *(*int32)(unsafe.Add(a, _consts[164]))
	m.T0[x].(func(*base.Module, int32))(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if n == 0 {
		goto b
	}
	Fn19856(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	return
j:
	q = *(*int32)(unsafe.Add(a, _consts[165]))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 25702016
	u = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, _consts[166])) = u - r
	v = 25702052
	w = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = w - 1
	goto k
}
func Fn20509(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, i, c, j, k, g, l, d, n, o, p, q, r, s, t, h int32
	var e, u, v int32
	var f, w int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b != 0 {
		goto c
	}
	c = 1
d:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if j&4 != 0 {
		goto e
	}
	g = c
f:
	if l2 != 0 {
		goto g
	}
	d = 1
h:
	f = base.I64_extend_i32_u(g) + base.I64_extend_i32_u(d)
	if b == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(p) <= uint32(b) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(q) <= uint32(b) {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(r) {
		goto a
	}
	w = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+310)))
	if uint64(f) <= uint64(w) {
		e = b
		goto b
	}
a:
	s = Fn19877(m, l0, b, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto k
	}
	h = s
l:
	if h == 0 {
		goto m
	}
	e = h
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if d != 0 {
		goto n
	}
o:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	v = u | 512
	*(*uint16)(unsafe.Add(a, uint32(l1)+10)) = uint16(v)
m:
	return
c:
	i = Fn27955(m, b)
	a = m.M
	c = i&1073741823 + 1
	goto d
e:
	k = Fn27955(m, b+c)
	a = m.M
	g = c + k&1073741823 + 1
	goto f
g:
	l = Fn27955(m, l2)
	a = m.M
	d = l&1073741823 + 1
	goto h
i:
	n = Fn19876(m, l0, f)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		h = n
		goto l
	}
k:
	return
j:
	if 129 <= uint64(f) {
		goto a
	}
	e = b
	goto b
n:
	base.MemoryCopy(m, e+g, l2, d)
	goto o
}
func Fn20516(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s int32
	_, _, _, _ = h, k, o, r
	c = m.G0
	b = c - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if e != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if f&128 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14112
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if g&4 != 0 {
		goto c
	}
d:
	j = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14114
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14115
	k = Fn20504(m, b+4, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14107
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14108
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	o = Fn20504(m, b+4, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14116
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14090
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14112
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	r = Fn20504(m, b+4, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14113
	h = Fn20504(m, b+4, l1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto d
	}
b:
	return
}
func Fn20585(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, g, h, b, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B int32
	_, _, _ = g, v, x
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(e)+28))
	g = Fn20100(m, f+40, l1+100, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b != 0 {
		goto e
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(j) <= uint32(l1) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(k) <= uint32(l1) {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l1) < uint32(n) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l1
b:
	B = m.G0
	m.G0 = B + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	Fn20066(m, l0, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto f
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if p != 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, _consts[163]))
	if r != 0 {
		goto i
	}
j:
	z = *(*int32)(unsafe.Add(a, _consts[164]))
	m.T0[z].(func(*base.Module, int32))(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	goto b
h:
	Fn19856(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, _consts[165]))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 25702016
	w = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, _consts[166])) = w - t
	x = 25702052
	y = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = y - 1
	goto j
}
func Fn20617(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, f, e, b, l, n, g, o, p, d, q, r, h, s, t int32
	var i, u, v, w, x, y, z, c, A int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	e = 10 - f
	b = Fn20237(m, j, k, base.I64_extend_i32_u(e<<2))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = b
	if b == 0 {
		goto d
	}
	if -90 < f {
		c = b
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	g = 100
	o = base.I32_div_s(n, g)
	p = base.I32_div_u_s(e, g)
	if p <= o {
		c = b
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+296))
	if q != 0 {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if h == 0 {
		c = b
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if s == 9 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	i = t + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i
	u = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(i) < uint32(u) {
		c = b
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+376))
	w = m.T0[h].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 9
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = y + 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	c = z
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e
	A = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	*(*int32)(unsafe.Add(a, uint32(c+l2<<2))) = A
	return
b:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 9
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = r + 1
	goto f
}
func Fn20717(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, p, q, c int64
	var f, r, d, l, s, t, u, b, n, g, v, w, o, e, x, y int32
	var z, A, h, i, B int32
	var j float64
	_, _ = t, A
	k = 0
	f = 0
	r = m.G0
	d = r - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	if l1 == f {
		h = f
		i = f
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l)+84)))
	t = Fn20087(m, l, l1, s, 67, d+12)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b == 0 {
		goto d
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if g&36 != 0 {
		goto e
	}
	if g&8 != 0 {
		goto f
	}
	if g&18 == 0 {
		c = k
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v == 0 {
		c = k
		goto a
	}
	w = m.G0
	o = 16
	e = w - o
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	A = Fn20042(m, x, e+8, y, z)
	a = m.M
	q = *(*int64)(unsafe.Add(a, uint32(e)+8))
	m.G0 = e + o
	c = q
a:
	h = b
	i = base.B2i32(0 < base.I32_wrap_i64(c))
b:
	Fn19980(m, h)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		m.G0 = d + 16
		return i
	}
c:
	return 0
d:
	n = 0
	h = n
	i = n
	goto b
e:
	p = *(*int64)(unsafe.Add(a, uint32(b)))
	c = p
	goto a
f:
	j = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_lt(j, float64(-9.223372036854775e+18)) != 0 {
		goto g
	}
	if base.F64_gt(j, float64(9.223372036854775e+18)) != 0 {
		goto h
	}
	c = base.I64_trunc_sat_f64_s(j)
	goto a
g:
	c = int64(-9223372036854775807 - 1)
	goto a
h:
	c = 9223372036854775807
	goto a
}
func Fn20728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, H, I, J, b, d, j, k, l, n, o, p, K, L, N, q int32
	var r, O, s, e, f, t, P, Q, R, c, g, u, v, w, x, y int32
	var z, S, T, U, A, B, V, C, h, W, D, E, X, Y, F, G int32
	var Z, aa int32
	i = 0
	H = m.G0
	m.G0 = H - 32
	I = m.G0
	if I < i {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < J {
		goto e
	}
f:
	aa = m.G0
	m.G0 = aa + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b = l2 + 8
	d = i
g:
	if l3 == d {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(b)+13)))
	if k&128 != 0 {
		goto h
	}
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = n + 1
	o = 2
	p = 4
	*(*int32)(unsafe.Add(a, uint32(l1+j<<(uint(o)%32)+p))) = n
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = *(*int32)(unsafe.Add(a, uint32(l1+K<<(uint(o)%32)+p)))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(b)+13)))
	q = N
	r = L
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	if q&4 == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+44))
	s = *(*int32)(unsafe.Add(a, uint32(O)))
	if s == 0 {
		goto a
	}
	e = s
k:
	f = *(*int32)(unsafe.Add(a, uint32(e)+24))
	t = 0
	P = m.G0
	m.G0 = P - 32
	Q = m.G0
	if Q < t {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < R {
		goto m
	}
n:
	Y = m.G0
	m.G0 = Y + 32
	F = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if F != 0 {
		e = F
		goto k
	}
a:
	G = d + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if G < Z {
		b = b + 48
		d = G
		goto g
	}
	goto f
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1+j<<2+4)))
	if l != 0 {
		q = k
		r = l
		goto j
	}
	goto i
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	c = f + 8
	g = t
o:
	if -1 == g {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c)+13)))
	if v&128 != 0 {
		goto p
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = x + 1
	y = 2
	z = 4
	*(*int32)(unsafe.Add(a, uint32(l1+u<<(uint(y)%32)+z))) = x
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = *(*int32)(unsafe.Add(a, uint32(l1+S<<(uint(y)%32)+z)))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c)+13)))
	A = U
	B = T
q:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	if A&4 == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+44))
	C = *(*int32)(unsafe.Add(a, uint32(V)))
	if C == 0 {
		goto b
	}
	h = C
r:
	W = *(*int32)(unsafe.Add(a, uint32(h)+24))
	Fn20728(m, l0, l1, W, -1)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if D != 0 {
		h = D
		goto r
	}
b:
	E = g + 1
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if E < X {
		c = c + 48
		g = E
		goto o
	}
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1+u<<2+4)))
	if w != 0 {
		A = v
		B = w
		goto q
	}
	goto c
	goto c
}
func Fn20732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, d, F, q, f, r, g, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, s, X, h, Y, Z, i, aa int32
	var t, ab, ac, u, ad, ae, j, v, w, af, ag, ah, x, c, ai, e int32
	var aj, y, k, z, l, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, A, aA, n, aB, aC, o, aD, B, aE, aF, aG int32
	var p, aH, aI, C int32
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if D&32 != 0 {
		goto a
	}
	b = l2
b:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	d = E
o:
	switch d - 139 {
	case 0:
		goto p
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto d
	case 29:
		goto q
	case 31:
		goto r
	case 33:
		goto s
	case 38:
		goto f
	case 39:
		goto t
	default:
	}
	if d == 36 {
		goto u
	}
d:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(b)+5)))
	if V&1056 != 0 {
		goto v
	}
	if d == 176 {
		goto w
	}
x:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	h = X
g:
	i = base.I32_extend8_s(h)
h:
	if i != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = Fn20085(m, aa, l3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto i
	}
	if t != 0 {
		goto y
	}
z:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < u {
		goto A
	}
B:
	c = l1
c:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	e = ai
C:
	switch e - 139 {
	case 0:
		goto D
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto e
	case 29:
		goto E
	case 31:
		goto F
	case 33:
		goto G
	case 38:
		goto j
	case 39:
		goto H
	default:
	}
	if e == 36 {
		goto I
	}
e:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c)+5)))
	if ay&1056 != 0 {
		goto J
	}
	if e == 176 {
		goto K
	}
L:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	n = aA
k:
	o = base.I32_extend8_s(n)
l:
	if o <= 65 {
		goto M
	}
N:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = aD + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = Fn20237(m, aF, aG, base.I64_extend_i32_u(B<<3))
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	if p == 0 {
		goto O
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = p + aI<<3
	*(*int32)(unsafe.Add(a, uint32(C-4))) = l2
	*(*int32)(unsafe.Add(a, uint32(C-8))) = l1
a:
	return
u:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Z = Fn20414(m, Y, 0)
	a = m.M
	i = base.I32_extend8_s(Z)
	goto h
f:
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = *(*int32)(unsafe.Add(a, uint32(T+8)))
	b = U
	goto b
s:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if S != 88 {
		goto d
	}
	goto f
t:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(N)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+20))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<4+8)))
	b = R
	goto b
p:
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(J)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K+8)))
	b = L
	goto b
m:
	r = 68
	g = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	if g < 0 {
		h = r
		goto g
	}
	G = int32(*(*int16)(unsafe.Add(a, uint32(f)+34)))
	if G <= g {
		h = r
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+g*12)+5)))
	i = base.I32_extend8_s(I)
	goto h
r:
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if q == 0 {
		goto d
	}
	f = q
	goto m
q:
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	f = F
	goto m
v:
	W = *(*int32)(unsafe.Add(a, uint32(b+12)))
	b = W
	goto b
w:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if s != 176 {
		d = s
		goto o
	}
	goto x
i:
	return
y:
	ac = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ac != 14047 {
		goto a
	}
	goto z
A:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = ae
	v = u
P:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	af = *(*int32)(unsafe.Add(a, uint32(w)+28))
	if ad == af {
		goto Q
	}
R:
	x = v - 1
	if x != 0 {
		j = j + 8
		v = x
		goto P
	}
	goto B
Q:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(w)+32)))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	if ag == ah {
		goto a
	}
	goto R
I:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = Fn20414(m, aB, 0)
	a = m.M
	o = base.I32_extend8_s(aC)
	goto l
j:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	c = ax
	goto c
G:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if av != 88 {
		goto e
	}
	goto j
H:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	at = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	au = *(*int32)(unsafe.Add(a, uint32(as+at<<4+8)))
	c = au
	goto c
D:
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	c = ap
	goto c
n:
	z = 68
	l = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if l < 0 {
		n = z
		goto k
	}
	ak = int32(*(*int16)(unsafe.Add(a, uint32(k)+34)))
	if ak <= l {
		n = z
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+4))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+l*12)+5)))
	o = base.I32_extend8_s(am)
	goto l
F:
	y = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if y == 0 {
		goto e
	}
	k = y
	goto n
E:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+44))
	k = aj
	goto n
J:
	az = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c = az
	goto c
K:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if A != 176 {
		e = A
		goto C
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	return
}
func Fn20757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, n, o, p, i, q, f, r, s, t, g, u, h, v, w, c int32
	var j, d, x, y, z, A, B, C, D, k, E, e, l, F int32
	b = 0
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < b {
		goto d
	}
	if l1&64 != 0 {
		e = b
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(p)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if q == 44 {
		goto e
	}
	h = l3
f:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if v <= 0 {
		e = b
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	c = w
	j = b
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if x&1 != 0 {
		goto h
	}
	if l1&32 != 0 {
		goto a
	}
i:
	z = Fn20654(m, i, d, h, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z == 0 {
		goto a
	}
	B = Fn20654(m, i, d, h, -1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if B != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	if D&128 != 0 {
		goto a
	}
	e = 1
b:
	l = e
j:
	F = m.G0
	m.G0 = F + 32
	return l
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = l3
k:
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = Fn20757(m, l0, l1, l2, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if s == 0 {
		e = b
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+16))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if u == 44 {
		f = g
		goto k
	}
	h = g
	goto f
c:
	return 0
l:
	l = 0
	goto j
a:
	k = j + 1
	E = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if k < E {
		c = c + 48
		j = k
		goto g
	}
	goto l
h:
	y = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if y == l0 {
		goto i
	}
	goto a
	goto a
}
func Fn20770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, o, p, q, r, s, t, u, c, e, f, g, b, v, w, h int32
	var i, x, y, j, z, A, B, k, C, l, D, E, F, n, G int32
	_ = E
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto d
	}
	c = d
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if e != 0 {
		goto f
	}
	f = l0
g:
	g = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if g != 0 {
		goto h
	}
i:
	i = Fn20769(m, l0, l1, l2, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(y)+68)) = -1
	if i == 0 {
		goto b
	}
	j = i
j:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z != 0 {
		goto k
	}
	k = 0
l:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	l = C + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l
	D = *(*int32)(unsafe.Add(a, uint32(j)+8))
	E = Fn20477(m, c, 50, l3, l5, l, D, -4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if n <= 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*uint16)(unsafe.Add(a, uint32(G+n*20-18))) = uint16(k)
b:
	return
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if o != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+80)))
	if q&8 != 0 {
		goto c
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	s = r | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(s)
c:
	t = Fn20048(m, l0)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		c = t
		goto e
	}
a:
	return
f:
	f = e
	goto g
h:
	b = g
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if l1 == v {
		goto n
	}
o:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h != 0 {
		b = h
		goto m
	}
	goto i
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w == l4 {
		j = b
		goto j
	}
	goto o
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+33)))
	k = base.B2i32(B&32 == 0)
	goto l
}
func Fn20789(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, s, b, t, c, u, d, v, g, w, h, x, y, e, i, z int32
	var A, j, B, C int32
	var D, k, l, n, o, p, q, r int64
	f = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = Fn19983(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g = 100
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v*g + g
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if w != 0 {
		goto b
	}
	h = 16
c:
	D = *(*int64)(unsafe.Add(a, uint32(c+h)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	Fn19872(m, b+24, 8429339, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 0 < y {
		goto d
	}
e:
	Fn20790(m, l0, b+24)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		m.G0 = b + 48
		return
	}
a:
	return
b:
	h = 8
	goto c
d:
	e = f
	i = f
f:
	k = 1
	l = *(*int64)(unsafe.Add(a, uint32(c)+16))
	z = *(*int32)(unsafe.Add(a, uint32(c)+40))
	n = *(*int64)(unsafe.Add(a, uint32(z+e)))
	o = n + k
	if uint64(o*11) < uint64(l*10) {
		goto g
	}
	p = k
h:
	q = base.I64_div_u_s(l+n, o)
	if q == 2 {
		goto i
	}
	r = q
j:
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn19872(m, b+24, 8429338, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = i + 1
	B = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if j < B {
		e = e + 8
		i = j
		goto f
	}
	goto e
g:
	p = 2
	goto h
i:
	r = p
	goto j
}
func Fn20817(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, o, p, b, j, e, q int64
	var c, f, r, s, k, d, t, u, v, w, l, x, y, z, g, A int32
	var B, n, C, D int32
	var h float64
	_, _ = w, y
	i = 0
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if f&36 != 0 {
		goto c
	}
	if f&8 != 0 {
		goto d
	}
	if f&18 == 0 {
		b = i
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r == 0 {
		b = i
		goto a
	}
	s = m.G0
	k = 16
	d = s - k
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	w = Fn20042(m, t, d+8, u, v)
	a = m.M
	p = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + k
	b = p
a:
	j = 1
	if b <= j {
		goto e
	}
	e = b
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(l)+20))
	q = int64(*(*int32)(unsafe.Add(a, uint32(x)+120)))
	if q < e {
		goto g
	}
	g = Fn19863(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if g == 0 {
		goto h
	}
	n = base.I32_wrap_i64(e)
	Fn19883(m, n, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	Fn19995(m, l0, g, n, 0, 14029)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	return
c:
	o = *(*int64)(unsafe.Add(a, uint32(c)))
	b = o
	goto a
d:
	h = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_lt(h, float64(-9.223372036854775e+18)) != 0 {
		goto i
	}
	if base.F64_gt(h, float64(9.223372036854775e+18)) != 0 {
		goto j
	}
	b = base.I64_trunc_sat_f64_s(h)
	goto a
i:
	b = int64(-9223372036854775807 - 1)
	goto a
j:
	b = 9223372036854775807
	goto a
e:
	e = j
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	y = Fn19921(m, l, 8765921, -1, 1, 0)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return
	}
b:
	return
h:
	Fn19997(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	return
}
func Fn20847(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, l, n, o, p, c, g, q, d, h, r, s, t, b, u int32
	var v, w, x int32
	var y, z, e, A, B, f, i float64
	var C, D int64
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = Fn20040(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if uint32(k-3) < 4294967294 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = Fn20040(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if uint32(o-3) < 4294967294 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if g&8 != 0 {
		goto f
	}
	if g&36 != 0 {
		goto g
	}
	if g&18 == 0 {
		e = float64(0)
		goto c
	}
	z = Fn19869(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = z
c:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if h&8 != 0 {
		goto h
	}
	if h&36 != 0 {
		goto i
	}
	if h&18 == 0 {
		f = float64(0)
		goto d
	}
	B = Fn19869(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = B
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	i = m.T0[t].(func(*base.Module, float64, float64) float64)(m, e, f)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if u&144 != 0 {
		goto j
	}
	w = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(w)
e:
	if base.F64_ne(i, i) != 0 {
		goto b
	}
	x = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(x)
	*(*float64)(unsafe.Add(a, uint32(b))) = i
b:
	return
a:
	return
f:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	e = y
	goto c
g:
	C = *(*int64)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i64_s(C)
	goto c
h:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	f = A
	goto d
i:
	D = *(*int64)(unsafe.Add(a, uint32(d)))
	f = base.F64_convert_i64_s(D)
	goto d
j:
	Fn19922(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn20947(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, d, b, k, l, c, n, o, e, p, f, g, q, h, r, s int32
	var i int32
	j = *(*int32)(unsafe.Add(a, _consts[168]))
	d = j*52 + 68
	b = Fn19863(m, base.I64_extend_i32_u(d))
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	i = 0
c:
	return i
a:
	return 0
b:
	if d != 0 {
		goto d
	}
e:
	l = *(*int32)(unsafe.Add(a, _consts[168]))
	if l != 0 {
		goto f
	}
	c = 25702384
g:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c)+34)))
	if n == 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = base.B2i32(l2 != 0)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + l1 + 32
	Fn20948(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if l2 != 0 {
		goto j
	}
	h = b + 40
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r != 0 {
		goto l
	}
	Fn20949(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	goto c
d:
	base.MemoryFill(m, b, int32(0), d)
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 10
	c = b + 68
	goto g
h:
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+34)) = uint16(o)
	e = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e
	goto i
j:
	f = 10
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g + f
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q - g
	h = c + 16
	goto k
l:
	return b
}
func Fn21105(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, e, f, g, l, c, d, h, n, o, p, i, q int32
	var b int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if f == 1 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if g == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l == 0 {
		goto f
	}
	if f == 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if c <= 100 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = 14183
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = 14178
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = 14179
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = 14180
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = 14181
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = 14182
	d = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if uint32(c) <= uint32(d) {
		goto a
	}
	if d != 0 {
		goto i
	}
	h = 64
j:
	b = base.I64_extend_i32_s(h)
k:
	if uint64(b) < uint64(base.I64_extend_i32_u(c)) {
		b = b << 1
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = Fn19861(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o != 0 {
		goto c
	}
	i = Fn19865(m, n, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = i
	*(*uint32)(unsafe.Add(a, uint32(l1)+40)) = uint32(b)
	return
i:
	h = d
	goto j
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	return
b:
	return
}
func Fn21222(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, d, e, c, j, k, l, n, o, f, h, p, q, r, s int32
	var t, u, v, w, x, y, z, A, g int32
	_, _, _ = l, u, w
	i = m.G0
	b = i - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = e
	*(*int32)(unsafe.Add(a, uint32(b+16))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	c = Fn19881(m, 9156223, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	l = Fn20067(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = 0
	h = Fn19908(m, o, c, f, f, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[163]))
	if q != 0 {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, _consts[164]))
	m.T0[y].(func(*base.Module, int32))(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if h != 0 {
		g = h
		goto b
	}
	Fn21221(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 0
b:
	m.G0 = b + 32
	return g
a:
	return 0
c:
	g = 7
	goto b
d:
	r = *(*int32)(unsafe.Add(a, _consts[165]))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 25702016
	v = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, _consts[166])) = v - s
	w = 25702052
	x = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = x - 1
	goto e
}
func Fn21485(m *base.Module, l0 int32) {
	a := m.M
	var g, q, r, h, i, j, c, s, d, k, b, t, u, e, l, v int32
	var w, x, y, z, A, n, B, f, o, C, p, D, E, F int32
	g = 0
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < g {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	F = m.G0
	m.G0 = F + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i != 0 {
		goto e
	}
	p = h
f:
	D = *(*int32)(unsafe.Add(a, _consts[169]))
	m.T0[D].(func(*base.Module, int32))(m, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto d
e:
	j = i
	c = g
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = s + c<<2
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		goto h
	}
	f = j
i:
	o = c + 1
	if uint32(o) < uint32(f) {
		j = f
		c = o
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = C
	goto f
h:
	b = k
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u - 1
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e != 0 {
		goto k
	}
l:
	z = *(*int32)(unsafe.Add(a, _consts[169]))
	m.T0[z].(func(*base.Module, int32))(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n != 0 {
		b = n
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = B
	goto i
k:
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l != 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.T0[x].(func(*base.Module, int32))(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto l
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.T0[l].(func(*base.Module, int32, int32, int32))(m, b+16, v, e)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto n
	}
a:
	return
}
func Fn21571(m *base.Module, l0 int32) {
	a := m.M
	var d, g, h, b, i, j, k, e, l, n, o, p, q, r, s, t int32
	var u, v, w, x int32
	var c, f int64
	if l0 != 0 {
		goto c
	}
d:
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto e
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i & -5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn21869(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = l0 + 72
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if l&1 != 0 {
		goto g
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	q = *(*int32)(unsafe.Add(a, _consts[169]))
	m.T0[q].(func(*base.Module, int32))(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, _consts[169]))
	m.T0[t].(func(*base.Module, int32))(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	w = *(*int32)(unsafe.Add(a, _consts[169]))
	m.T0[w].(func(*base.Module, int32))(m, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.MemoryFill(m, l0, int32(0), int32(368))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = f
	goto d
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.T0[d].(func(*base.Module, int32))(m, g)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto f
	}
a:
	return
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn21869(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, ar, d, as, A, e, f, B, at, au, av, C, D, E, F, aw int32
	var g, ax, ay, az, G, h, i, H, aA, aB, aC, I, J, K, L, aD int32
	var j, aE, aF, N, k, l, O, aG, aH, aI, P, Q, R, S, aJ, n int32
	var aK, aL, T, o, p, U, aM, aN, aO, V, W, X, Y, aP, q, aQ int32
	var aR, Z, r, s, aa, aS, aT, aU, ab, ac, ad, ae, aV, t, aW, af int32
	var u, v, ag, aX, aY, aZ, ah, ai, aj, ak, a0, w, a1, a2, al, x int32
	var y, am, a3, a4, a5, an, ao, ap, aq, a6, z, a7, a8, a9, c int32
	b = 0
	ar = m.G0
	d = ar - 16
	m.G0 = d
	if l1 == b {
		c = b
		goto a
	}
	as = 8522692
	if l1 == 0 {
		goto i
	}
	A = int32(*(*uint8)(unsafe.Add(a, _consts[170])))
	if A != 0 {
		goto j
	}
	F = l1
k:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	g = base.B2i32(aw == 0)
b:
	if g != 0 {
		goto l
	}
	az = 8744576
	if l1 == 0 {
		goto m
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	if G != 0 {
		goto n
	}
	L = l1
o:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	j = base.B2i32(aD == 0)
c:
	if j != 0 {
		goto p
	}
	aF = 9174649
	if l1 == 0 {
		goto q
	}
	N = int32(*(*uint8)(unsafe.Add(a, _consts[172])))
	if N != 0 {
		goto r
	}
	S = l1
s:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	n = base.B2i32(aJ == 0)
d:
	if n != 0 {
		goto t
	}
	aL = 9004338
	if l1 == 0 {
		goto u
	}
	T = int32(*(*uint8)(unsafe.Add(a, _consts[173])))
	if T != 0 {
		goto v
	}
	Y = l1
w:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	q = base.B2i32(aP == 0)
e:
	if q != 0 {
		goto x
	}
	aR = 9177205
	if l1 == 0 {
		goto y
	}
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[174])))
	if Z != 0 {
		goto z
	}
	ae = l1
A:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	t = base.B2i32(aV == 0)
f:
	if t == 0 {
		goto B
	}
C:
	a1 = 4
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(a1)
	c = b
a:
	m.G0 = d + 16
	return c
i:
	g = base.B2i32(as|l1 == 0)
	goto b
j:
	e = 8522693
	f = l1
	B = A
D:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[175]))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[175]))))
	if at != av {
		goto E
	}
	C = 1
	D = f + C
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if E != 0 {
		e = e + C
		f = D
		B = E
		goto D
	}
	F = D
	goto k
E:
	g = 0
	goto b
l:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch ax - 3 {
	case 0, 5:
		c = b
		goto a
	default:
	}
	ay = 2
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ay)
	c = b
	goto a
m:
	j = base.B2i32(az|l1 == 0)
	goto c
n:
	h = 8744577
	i = l1
	H = G
F:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[175]))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[175]))))
	if aA != aC {
		goto G
	}
	I = 1
	J = i + I
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if K != 0 {
		h = h + I
		i = J
		H = K
		goto F
	}
	L = J
	goto o
G:
	j = 0
	goto c
p:
	aE = 7
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aE)
	c = b
	goto a
q:
	n = base.B2i32(aF|l1 == 0)
	goto d
r:
	k = 9174650
	l = l1
	O = N
H:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[175]))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[175]))))
	if aG != aI {
		goto I
	}
	P = 1
	Q = l + P
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if R != 0 {
		k = k + P
		l = Q
		O = R
		goto H
	}
	S = Q
	goto s
I:
	n = 0
	goto d
t:
	aK = 5
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aK)
	c = b
	goto a
u:
	q = base.B2i32(aL|l1 == 0)
	goto e
v:
	o = 9004339
	p = l1
	U = T
J:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[175]))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[175]))))
	if aM != aO {
		goto K
	}
	V = 1
	W = p + V
	X = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if X != 0 {
		o = o + V
		p = W
		U = X
		goto J
	}
	Y = W
	goto w
K:
	q = 0
	goto e
x:
	aQ = 6
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aQ)
	c = b
	goto a
L:
	a2 = 8625147
	if l1 == 0 {
		goto M
	}
	al = int32(*(*uint8)(unsafe.Add(a, _consts[176])))
	if al != 0 {
		goto N
	}
	aq = l1
O:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	z = base.B2i32(a6 == 0)
g:
	if z != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l3
	Fn21447(m, l0, 9262277, d)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto Q
	}
	c = 7
	goto a
y:
	t = base.B2i32(aR|l1 == 0)
	goto f
z:
	r = 9177206
	s = l1
	aa = Z
R:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[175]))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[175]))))
	if aS != aU {
		goto S
	}
	ab = 1
	ac = s + ab
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ad != 0 {
		r = r + ab
		s = ac
		aa = ad
		goto R
	}
	ae = ac
	goto A
S:
	t = 0
	goto f
B:
	aW = 8533820
	if l1 == 0 {
		goto T
	}
	af = int32(*(*uint8)(unsafe.Add(a, _consts[177])))
	if af != 0 {
		goto U
	}
	ak = l1
V:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	w = base.B2i32(a0 == 0)
h:
	if w == 0 {
		goto L
	}
	goto C
T:
	w = base.B2i32(aW|l1 == 0)
	goto h
U:
	u = 8533821
	v = l1
	ag = af
W:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[175]))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[175]))))
	if aX != aZ {
		goto X
	}
	ah = 1
	ai = v + ah
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aj != 0 {
		u = u + ah
		v = ai
		ag = aj
		goto W
	}
	ak = ai
	goto V
X:
	w = 0
	goto h
M:
	z = base.B2i32(a2|l1 == 0)
	goto g
N:
	x = 8625148
	y = l1
	am = al
Y:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[175]))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[175]))))
	if a3 != a5 {
		goto Z
	}
	an = 1
	ao = y + an
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ap != 0 {
		x = x + an
		y = ao
		am = ap
		goto Y
	}
	aq = ao
	goto O
Z:
	z = 0
	goto g
P:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if a7 == 1 {
		c = b
		goto a
	}
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(a8)
	c = b
	goto a
Q:
	return 0
}
func Fn21707(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, e, h, l, c, n, o, p, q, d, r, s, t, i, u, v int32
	var b int32
	var w, j, x, y, z, A, B, C, f, g, D int64
	k = m.G0
	e = k - 16
	m.G0 = e
	h = Fn21694(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if h != 0 {
		b = h
		goto a
	}
	c = 0
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+277)))
	if n&2 != 0 {
		b = c
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1010)))
	if o == 0 {
		b = c
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(l0)+456))
	if w == 0 {
		b = c
		goto a
	}
	p = Fn21772(m, l0+1216)
	a = m.M
	if p != 0 {
		b = c
		goto a
	}
	q = Fn21772(m, l0+1112)
	a = m.M
	if q != 0 {
		b = c
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(l0)+1304))
	if j < 0 {
		goto c
	}
	d = l0 + 1544
	x = *(*int64)(unsafe.Add(a, uint32(l0)+456))
	if j < x {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
c:
	Fn21655(m, l0, 5, 1000, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	b = c
a:
	m.G0 = e + 16
	return b
b:
	return 0
e:
	y = *(*int64)(unsafe.Add(a, uint32(d)))
	if y == 0 {
		goto f
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	C = *(*int64)(unsafe.Add(a, uint32(d)))
	f = B - C
	if 9223372036854774 < f {
		goto g
	}
	if f < -9223372036854774 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = base.I32_div_s(r-s, int32(1000))
	g = base.I64_extend_i32_s(t) + f*1000
d:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1010)))
	if g < base.I64_extend_i32_u(i*1000) {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l0)+456))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(e))) = D
	Fn21447(m, l0, 8553639, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	b = 28
	goto a
f:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = A
	goto c
g:
	g = 9223372036854775807
	goto d
h:
	g = int64(-9223372036854775807 - 1)
	goto d
}
func Fn21723(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, b, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+108))
	f = *(*int32)(unsafe.Add(a, _consts[169]))
	m.T0[f].(func(*base.Module, int32))(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	*(*uint16)(unsafe.Add(a, uint32(l2)+148)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l2)+108)) = b
	h = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	i = *(*int32)(unsafe.Add(a, _consts[169]))
	m.T0[i].(func(*base.Module, int32))(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+100)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	l = *(*int32)(unsafe.Add(a, _consts[169]))
	m.T0[l].(func(*base.Module, int32))(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+88)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	p = *(*int32)(unsafe.Add(a, _consts[169]))
	m.T0[p].(func(*base.Module, int32))(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+92)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	s = *(*int32)(unsafe.Add(a, _consts[169]))
	m.T0[s].(func(*base.Module, int32))(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+96)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	v = *(*int32)(unsafe.Add(a, _consts[169]))
	m.T0[v].(func(*base.Module, int32))(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	y = *(*int32)(unsafe.Add(a, _consts[169]))
	m.T0[y].(func(*base.Module, int32))(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+120)) = 0
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+80)))
	if A&1 != 0 {
		goto c
	}
d:
	D = *(*int32)(unsafe.Add(a, _consts[169]))
	m.T0[D].(func(*base.Module, int32))(m, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = m.G0
	m.G0 = F + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	Fn21905(m, l2+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn21905(m, l2+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.MemoryFill(m, l2, int32(0), int32(88))
	goto d
}
func Fn22011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, V, am, W, an, X, f, ao, b, ap, i, C, D, E, Y, aq int32
	var ar, as, Z, F, G, j, aa, k, l, n, at, au, av, ab, o, aw int32
	var ac, H, ax, ay, e, I, p, az, ad, J, q, K, L, N, ae, aA int32
	var aB, aC, af, O, P, r, ag, s, t, u, aD, aE, aF, ah, v, g int32
	var h, w, Q, R, S, ai, aG, aH, aI, aj, T, U, x, ak, y, z int32
	var A, aJ, aK, aL, al, B, d int32
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	if l2 == 0 {
		d = c
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if V == 0 {
		d = c
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if am == 0 {
		d = c
		goto a
	}
	W = 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l1-W))))
	X = 46
	f = l1 - base.B2i32(an == X)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l2+l3-W))))
	b = l3 - base.B2i32(ao == X)
	if V&255 == 42 {
		goto l
	}
m:
	if f != b {
		d = c
		goto a
	}
	if l2 == 0 {
		goto h
	}
	if l0 == 0 {
		goto h
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if b == 0 {
		goto n
	}
	if i == 0 {
		goto o
	}
	C = l2 + 1
	D = l0
	E = b
	Y = i
p:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[175]))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[175]))))
	if aq != as {
		goto q
	}
	Z = 1
	F = D + Z
	G = E - Z
	j = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if j == 0 {
		k = F
		l = j
		n = G
		goto b
	}
	aa = 1
	if E != aa {
		C = C + aa
		D = F
		E = G
		Y = j
		goto p
	}
	k = F
	l = j
	n = G
b:
	if n == 0 {
		goto r
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[175]))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[175]))))
	o = base.B2i32(at == av)
c:
	return base.B2i32(o != 0)
a:
	return d
s:
	aw = m.G0
	ac = 16
	H = aw - ac
	m.G0 = H
	ax = Fn22109(m, 1, l2, H+12)
	a = m.M
	m.G0 = H + ac
	if 0 < ax {
		d = c
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ay == 46 {
		d = c
		goto a
	}
	e = Fn27941(m, l0, 46, f)
	a = m.M
	if e != 0 {
		goto t
	}
u:
	if f != b {
		d = c
		goto a
	}
	if l2 == 0 {
		goto i
	}
	if l0 == 0 {
		goto i
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if b == 0 {
		goto v
	}
	if q == 0 {
		goto w
	}
	K = l2 + 1
	L = l0
	N = b
	ae = q
x:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[175]))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[175]))))
	if aA != aC {
		goto y
	}
	af = 1
	O = L + af
	P = N - af
	r = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if r == 0 {
		s = O
		t = r
		u = P
		goto d
	}
	ag = 1
	if N != ag {
		K = K + ag
		L = O
		N = P
		ae = r
		goto x
	}
	s = O
	t = r
	u = P
d:
	if u == 0 {
		goto z
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[175]))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[175]))))
	v = base.B2i32(aD == aF)
e:
	return base.B2i32(v != 0)
l:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ap == 46 {
		goto s
	}
	goto m
h:
	ab = 0
	o = base.B2i32(l2|l0 == ab) & base.B2i32(b != ab)
	goto c
n:
	k = l0
	l = i
	n = b
	goto b
o:
	k = l0
	l = i
	n = b
	goto b
q:
	o = 0
	goto c
r:
	o = 1
	goto c
A:
	g = Fn27941(m, l2, 46, b)
	a = m.M
	if g == 0 {
		d = c
		goto a
	}
	h = l2 - g + b
	if h != l0+f-e {
		d = c
		goto a
	}
	if g == 0 {
		goto j
	}
	if e == 0 {
		goto j
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if h == 0 {
		goto B
	}
	if w == 0 {
		goto C
	}
	Q = g + 1
	R = e
	S = h
	ai = w
D:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[175]))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[175]))))
	if aG != aI {
		goto E
	}
	aj = 1
	T = R + aj
	U = S - aj
	x = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if x == 0 {
		y = T
		z = x
		A = U
		goto f
	}
	ak = 1
	if S != ak {
		Q = Q + ak
		R = T
		S = U
		ai = x
		goto D
	}
	y = T
	z = x
	A = U
f:
	if A == 0 {
		goto F
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[175]))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[175]))))
	B = base.B2i32(aJ == aL)
g:
	d = base.B2i32(B != 0)
	goto a
t:
	I = 0
	if f == I {
		J = I
		goto k
	}
	p = l0 + f - 1
G:
	if uint32(p) < uint32(l0) {
		J = I
		goto k
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ad = p - 1
	if az != 46 {
		p = ad
		goto G
	}
	J = ad + 1
k:
	if J != e {
		goto A
	}
	goto u
i:
	ah = 0
	v = base.B2i32(l2|l0 == ah) & base.B2i32(b != ah)
	goto e
v:
	s = l0
	t = q
	u = b
	goto d
w:
	s = l0
	t = q
	u = b
	goto d
y:
	v = 0
	goto e
z:
	v = 1
	goto e
j:
	al = 0
	B = base.B2i32(g|e == al) & base.B2i32(h != al)
	goto g
B:
	y = e
	z = w
	A = h
	goto f
C:
	y = e
	z = w
	A = h
	goto f
E:
	B = 0
	goto g
F:
	B = 1
	goto g
}
func Fn22045(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, n, e, h, o, p, f, q, r, c, s, t, i, u, v, w int32
	var d, x, y, j, z, A, B, k, l, C, b int32
	g = 0
	n = m.G0
	e = n - 16
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(h)+120))
	if o == g {
		b = g
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = Fn21326(m, p, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if f == -1 {
		b = g
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+120)))
	if r&2 != 0 {
		goto d
	}
	d = Fn21798(m, l1, l2, f, 1, 2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if l1 == 0 {
		b = d
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if y&8 == 0 {
		b = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if j != 0 {
		goto e
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B <= 0 {
		b = d
		goto a
	}
	k = d
	l = 8951401
f:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	Fn21452(m, l1, l0, l, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	b = k
a:
	m.G0 = e + 16
	return b
b:
	return 0
d:
	c = Fn21798(m, l1, l2, f, 2, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if l1 == 0 {
		b = c
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if t&8 == 0 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if i != 0 {
		goto g
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if w <= 0 {
		b = c
		goto a
	}
	k = c
	l = 8951329
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if u <= 0 {
		b = c
		goto a
	}
	goto h
e:
	z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if z <= 0 {
		b = d
		goto a
	}
	goto c
	goto c
}
func Fn22257(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, g, h, i, j, d, e, c, f, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A int32
	_ = i
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto b
	}
	Fn22149(m, b, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+220)))
	if h&2 != 0 {
		goto d
	}
e:
	d = b + 288
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto f
	}
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+396))
	Fn22180(m, b, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Fn22180(m, b, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+400))
	Fn22180(m, b, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+404))
	Fn22180(m, b, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+728))
	Fn22180(m, b, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)+580))
	Fn22180(m, b, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(b)+420))
	Fn22180(m, b, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = 0
	Fn22179(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	return
a:
	return
d:
	i = Fn13278(m, b+232)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	c = e
g:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn22180(m, b, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f != 0 {
		c = f
		goto g
	}
	goto c
	goto c
}
func Fn22542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, k, l, e, E, n, o, f, p, q, r, s, t, u, g, v int32
	var w, b, c, d, x, h, y, F, z, A, G, B, C, i, D int32
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	l = (j + k) & 65535
	*(*int32)(unsafe.Add(a, uint32(l4))) = l
	e = l5 - 1
	if e == 0 {
	} else {
		if e&1 != 0 {
			E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
			n = *(*int32)(unsafe.Add(a, uint32(l3)+4))
			o = (E + (j + n)) & 65535
			*(*int32)(unsafe.Add(a, uint32(l4)+4)) = o
			f = 4
			p = n
			q = o
			r = l2 + f
			s = l3 + f
			t = l4 + f
			u = l5 - 2
		} else {
			p = k
			q = l
			r = l2
			s = l3
			t = l4
			u = e
		}
		if l5 == 2 {
		} else {
			g = 8
			v = p
			w = q
			b = r + g
			c = s + g
			d = t + g
			x = u
			for {
				h = 4
				y = w - v
				F = *(*int32)(unsafe.Add(a, uint32(c-h)))
				z = *(*int32)(unsafe.Add(a, uint32(b-h)))
				A = 65535
				*(*int32)(unsafe.Add(a, uint32(d-h))) = (y + F + z) & A
				G = *(*int32)(unsafe.Add(a, uint32(b)))
				B = *(*int32)(unsafe.Add(a, uint32(c)))
				C = (G + (y + z + B)) & A
				*(*int32)(unsafe.Add(a, uint32(d))) = C
				i = 8
				D = x - 2
				if D != 0 {
					v = B
					w = C
					b = b + i
					c = c + i
					d = d + i
					x = D
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22561(m *base.Module, l0 int32) {
	a := m.M
	var j, k, l, n, o, p, c, d, q, e, r, s, t, u, v, w int32
	var x, f, g, y, b, z, h, A, B, C, i, D int32
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	m.T0[o].(func(*base.Module, int32))(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	q = base.I32_rem_u_s(c, d)
	if q != 0 {
		goto d
	}
	f = c
	g = d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	y = base.I32_div_u_s(f, g)
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = y
	b = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if 2 <= z {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if A != 1 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
b:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	D = m.G0
	m.G0 = D + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 129
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	f = x
	g = w
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	goto b
g:
	B = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto b
}
func Fn22565(m *base.Module, l0 int32) {
	a := m.M
	var j, k, l, n, o, p, c, d, q, e, r, s, t, u, v, w int32
	var x, f, g, y, b, z, h, A, B, C, i, D int32
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	m.T0[o].(func(*base.Module, int32))(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	q = base.I32_rem_u_s(c, d)
	if q != 0 {
		goto d
	}
	f = c
	g = d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	y = base.I32_div_u_s(f, g)
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = y
	b = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if 2 <= z {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if A != 1 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
b:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	D = m.G0
	m.G0 = D + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 127
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	f = x
	g = w
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	goto b
g:
	B = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto b
}
func Fn22591(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, h, i, j, k, l, e, n, o, p, d, q, r, s, t int32
	var u, v, f, w, x, y, b int32
	c = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != 0 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if i != 0 {
		b = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if j != 0 {
		b = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if k != 3 {
		b = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l != 3 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(e-6) < 10 {
		goto b
	}
	switch e - 2 {
	case 0:
		goto b
	default:
		b = c
	case 14:
		goto d
	}
a:
	return b
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q != 2 {
		b = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if r != 1 {
		b = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if s != 1 {
		b = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 2 < t {
		b = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if u != 1 {
		b = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if v != 1 {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+36))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if f != w {
		b = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if x != f {
		b = c
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+204))
	b = base.B2i32(y == f)
	goto a
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	p = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[178])))
	if o != p {
		b = c
		goto a
	}
	goto c
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if n == 3 {
		goto c
	}
	b = c
	goto a
}
func Fn22635(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, i, j, k, l, n, o, p, q, r, s, c, t int32
	var u, v, d, w, x, e, y, z, A int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	switch l1 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	case 3:
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 4
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
a:
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	A = m.G0
	m.G0 = A + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if v == 0 {
		goto h
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15376
	goto a
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if s == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15375
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if h == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(l0)+452))
		r = *(*int32)(unsafe.Add(a, uint32(q)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15374
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+28))
	o = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, j, 0, k, 1)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
		goto a
	}
b:
	return
i:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 4
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.T0[t].(func(*base.Module, int32))(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto j
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 4
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	m.T0[w].(func(*base.Module, int32))(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn22639(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, i, j, k, l, n, o, p, q, r, s, c, t int32
	var u, v, d, w, x, e, y, z, A int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	switch l1 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	case 3:
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 4
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
a:
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	A = m.G0
	m.G0 = A + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if v == 0 {
		goto h
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15380
	goto a
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if s == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15379
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if h == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(l0)+452))
		r = *(*int32)(unsafe.Add(a, uint32(q)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15378
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+28))
	o = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, j, 0, k, 1)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
		goto a
	}
b:
	return
i:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 4
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.T0[t].(func(*base.Module, int32))(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto j
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 4
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	m.T0[w].(func(*base.Module, int32))(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn22817(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, q, b, r, s, t, u, v, w, x, y, d, g, h, z, i int32
	var A, B, C, D, e, j, k, E, l, n, o, f int32
	var F, G, p float64
	c = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		f = c
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if v&1 == 0 {
		goto d
	}
	i = c
e:
	F = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	if A&1 == 0 {
		goto f
	}
	l = i
g:
	G = *(*float64)(unsafe.Add(a, uint32(l1)+128))
	n = l
	p = G
h:
	if base.F64_eq(F, p) != 0 {
		o = n
		goto c
	}
	f = 0
b:
	m.G0 = b + 16
	return f
a:
	return 0
c:
	f = base.B2i32(o <= 0)
	goto b
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+124))
	m.T0[x].(func(*base.Module, int32, int32))(m, l0, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < d {
		o = d
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if g&20 == 4 {
		goto i
	}
	h = -12
j:
	z = h&g | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(z)
	i = d
	goto e
i:
	h = -10
	goto j
f:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+124))
	m.T0[C].(func(*base.Module, int32, int32))(m, l1, b+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < e {
		n = e
		p = float64(0)
		goto h
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	if j&20 == 4 {
		goto k
	}
	k = -12
l:
	E = k&j | 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+140)) = uint8(E)
	l = e
	goto g
k:
	k = -10
	goto l
}
func Fn22965(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, E, b, F, G, c, H, u, I, J, e, d, v, K, w, f int32
	var L, l, n, N, o, x, O, P, p, y, Q, R, q, z, S, T int32
	var g, h, A, i, U, B, j, V, C, r, D, k, s, W, X int32
	var Y int64
	t = 0
	E = m.G0
	b = E - 32
	m.G0 = b
	F = 17
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(F)
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23903124
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23890380
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < G {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		goto a
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if H == 0 {
		goto a
	}
	u = 1
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if I == 0 {
		n = u
		goto b
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if J == 0 {
		n = u
		goto b
	}
	e = c
	d = 3
d:
	if d < 0 {
		goto e
	}
	if d == 0 {
		goto f
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	w = d - 1
	f = K
g:
	if uint32(f) <= 127 {
		goto h
	}
i:
	l = 0
c:
	if l != 0 {
		goto j
	}
	n = 26
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 377962889304
k:
	g = l0 + 12
	h = b + 28
	A = 6
l:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(i) <= 127 {
		goto m
	}
n:
	B = 0
o:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(B)
	j = int32(*(*uint16)(unsafe.Add(a, uint32(g+2))))
	if uint32(j) <= 127 {
		goto p
	}
q:
	C = 0
r:
	*(*uint8)(unsafe.Add(a, uint32(h+1))) = uint8(C)
	r = 2
	D = A - r
	if r < D {
		g = g + 4
		h = h + r
		A = D
		goto l
	}
	k = b + 20
	s = b + 28
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	if s == 0 {
		goto s
	}
	W = Fn27955(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = W
t:
	Y = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn23440(m, l0, b+8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto u
	}
	m.G0 = b + 32
	return l0
j:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if uint32((o-97)&65535) < 26 {
		goto v
	}
	x = o
w:
	O = x & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(O)
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(P)+2)))
	if uint32((p-97)&65535) < 26 {
		goto x
	}
	y = p
y:
	Q = y & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(R)+4)))
	if uint32((q-97)&65535) < 26 {
		goto z
	}
	z = q
A:
	S = z & 65535
	T = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(T)
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(S)
	goto k
e:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if v != 0 {
		w = d
		f = v
		goto g
	}
	l = 1
	goto c
f:
	l = 1
	goto c
h:
	L = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>3)&8188)+uint32(_consts[179])))
	if int32(uint32(L)>>(uint(f)%32))&1 != 0 {
		e = e + 2
		d = w
		goto d
	}
	goto i
v:
	x = o - 32
	goto w
x:
	y = p - 32
	goto y
z:
	z = q - 32
	goto A
m:
	U = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>3)&8188)+uint32(_consts[179])))
	if int32(uint32(U)>>(uint(i)%32))&1 != 0 {
		B = i
		goto o
	}
	goto n
p:
	V = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>3)&8188)+uint32(_consts[179])))
	if int32(uint32(V)>>(uint(j)%32))&1 != 0 {
		C = j
		goto r
	}
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	goto t
u:
	return 0
}
func Fn23131(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, o, b, p, q, r, s, e, f, t, u, g, h, i, j, v int32
	var w, k, l, n, x, y, z, A, B, C, c int32
	var D int64
	_, _ = q, v
	d = 0
	o = m.G0
	b = o - 352
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = d
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(d)
	q = Fn25397(m, l1, 23892400, -1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < s {
		goto b
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = e
	f = 23892433
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch t {
	case 0:
		i = 9355702
		goto c
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	m.G0 = b + 352
	return
d:
	v = Fn26808(m, b+80, 258, e, f, f, j, 0, b+348)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+337)) = uint8(k)
	l = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if l <= k {
		goto h
	}
	c = l
i:
	if c <= 0 {
		goto b
	}
	if c == 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	goto b
c:
	j = i
	goto d
f:
	i = l0 + 19
	goto c
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if g != 0 {
		goto j
	}
	h = 9355702
k:
	j = h
	goto d
j:
	h = g
	goto k
h:
	n = 8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23892433
	D = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn26427(m, b+24, b+80, b+n, b+348)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn25392(m, l1, b+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if z != 0 {
		goto l
	}
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+348))
	c = C
	goto i
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn25407(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn23233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, b, g, p, c, q, h, i, e, f, j, k, r, s, t, u int32
	var l, n, d, v int32
	o = *(*int32)(unsafe.Add(a, uint32(l5)))
	if o <= 0 {
		goto d
	}
e:
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	return
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if b != g {
		goto f
	}
	if b <= 0 {
		goto a
	}
	c = Fn25405(m, b<<5)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if b < i {
		goto g
	}
	e = i
h:
	f = b << 1
	if e < f {
		goto i
	}
	j = f
j:
	k = j << 4
	if k != 0 {
		goto k
	}
l:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+148)))
	if r != 0 {
		goto m
	}
c:
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+148)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	l = u
	n = c
n:
	d = n + l<<4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = v + 1
	goto e
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	l = g
	n = p
	goto n
b:
	return
g:
	e = b
	goto h
i:
	j = e
	goto j
k:
	base.MemoryCopy(m, c, h, k)
	goto l
m:
	Fn25407(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn23268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, u, l, v, w, x, b, y, z, A, B, C, D, f, g, n int32
	var c, E, F, G, H, I, J, o, p, K, L, h, N, O, d, i int32
	var P, Q, R, S, T, q, j, U int32
	var e, r, s, k float64
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto f
	}
	if l1 == 1 {
		goto g
	}
	S = Fn22870(m, l0, l1, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	q = S
h:
	j = q
c:
	U = m.G0
	m.G0 = U + 32
	return j
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	l = 0
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l < v {
		q = l
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b = m.T0[x].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if b == 0 {
		goto i
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	A = z&239 | 16
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(A)
	B = Fn22823(m, b, 0, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = Fn22818(m, b, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = 1
	g = 140743
j:
	n = 1
	c = int32(uint32(f+g) >> (uint(n) % 32))
	Fn22825(m, b, n, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn22823(m, b, 1, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != c {
		goto d
	}
	H = Fn22823(m, b, 0, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != B {
		goto d
	}
	d = c
	i = g
k:
	if uint32(d+1) < uint32(i) {
		f = d
		g = i
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	m.T0[Q].(func(*base.Module, int32))(m, b)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		j = d
		goto c
	}
a:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	j = 0
	goto c
d:
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if J <= 0 {
		goto l
	}
b:
	d = f
	i = c
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
l:
	r = float64(1.838821689216e+17)
	if base.F64_gt(e, r) != 0 {
		goto n
	}
	s = float64(-1.84303902528e+17)
	if base.F64_lt(e, s) != 0 {
		goto o
	}
	K = Fn25718(m, e)
	a = m.M
	if K != 0 {
		goto m
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	k = e
	h = L
e:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = k
	N = h&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(N)
	base.MemoryFill(m, b+4, int32(0), int32(120))
	O = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(O)
	goto b
n:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if o&16 != 0 {
		k = r
		h = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
o:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if p&16 != 0 {
		k = s
		h = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
}
func Fn23509(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, v, b, j, k, c, d, l, e, w, n, x, o, y, f, z int32
	var p, q, r, g, h, s, A, t, u int32
	i = 0
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(v)
	b = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	if b <= i {
		goto a
	}
	if 4 <= uint32(b) {
		goto b
	}
	q = i
c:
	r = q<<2 + 4
	g = l1 + r
	h = l0 + r
	s = b & 3
d:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	t = 4
	u = s - 1
	if u != 0 {
		g = g + t
		h = h + t
		s = u
		goto d
	}
a:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(b)
	return
b:
	j = 2
	k = int32(uint32(b)>>(uint(j)%32)) & 8191
	c = 0
e:
	d = l0 + c
	l = 4
	e = l1 + c
	w = *(*int32)(unsafe.Add(a, uint32(e+l)))
	*(*int32)(unsafe.Add(a, uint32(d+l))) = w
	n = 8
	x = *(*int32)(unsafe.Add(a, uint32(e+n)))
	*(*int32)(unsafe.Add(a, uint32(d+n))) = x
	o = 12
	y = *(*int32)(unsafe.Add(a, uint32(e+o)))
	*(*int32)(unsafe.Add(a, uint32(d+o))) = y
	f = 16
	z = *(*int32)(unsafe.Add(a, uint32(e+f)))
	*(*int32)(unsafe.Add(a, uint32(d+f))) = z
	p = c + f
	if k<<4 != p {
		c = p
		goto e
	}
	if b&3 == 0 {
		goto a
	}
	q = k << (uint(j) % 32)
	goto c
}
func Fn23518(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, p, a, d, u, h, i, j, b, k, l, q, n, v, e, w int32
	var f, r, o, s, t int32
	g = int32(*(*int16)(unsafe.Add(c, uint32(l0)+2)))
	p = int32(*(*int16)(unsafe.Add(c, uint32(l0))))
	a = g + p
	d = int32(*(*int16)(unsafe.Add(c, uint32(l1)+2)))
	u = int32(*(*int16)(unsafe.Add(c, uint32(l1))))
	h = d + u
	if a < h {
		goto c
	}
	if h < a {
		goto d
	}
	if d < g {
		goto e
	}
	i = g
f:
	if a <= i {
		goto g
	}
	j = 2
	b = a
	k = l1 + (a<<(uint(j)%32) - d<<(uint(j)%32))
	l = l0 + p<<(uint(j)%32)
	q = 0
h:
	n = 0
	if b <= g {
		e = n
		goto a
	}
	if a < b {
		e = 0
		goto a
	}
	v = *(*int32)(unsafe.Add(c, uint32(l)))
	e = v
a:
	if b <= d {
		f = n
		goto b
	}
	if h < b {
		f = n
		goto b
	}
	w = *(*int32)(unsafe.Add(c, uint32(k)))
	f = w
b:
	if uint32(f) < uint32(e) {
		goto i
	}
	r = q
j:
	if uint32(e) < uint32(f) {
		goto k
	}
	o = r
l:
	if e != f {
		goto m
	}
	s = 4
	t = b - 1
	if i < t {
		b = t
		k = k - s
		l = l - s
		q = o
		goto h
	}
	return 0
c:
	return -1
d:
	return 1
e:
	i = d
	goto f
g:
	return 0
m:
	return o
i:
	r = 1
	goto j
k:
	o = -1
	goto l
}
func Fn23610(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, e, w, f, x, g, y, k, c, z, A, B, C int32
	var D, d, E, l, h, F, i, n, o, j, p, q, r, s, G, H int32
	var I, J, K, L, N int32
	_, _ = C, I
	t = m.G0
	b = t - 16
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < u {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = v - 51200
	if 0 <= e {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
a:
	m.G0 = b + 16
	return
e:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = f
	x = *(*int32)(unsafe.Add(a, _consts[181]))
	g = *(*int32)(unsafe.Add(a, uint32(x+e<<2)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(f)
	k = l0 + 28
	c = b + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g == f {
		goto f
	}
	z = Fn27955(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
g:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = Fn25397(m, k, A, B, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < E {
		goto h
	}
i:
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < K {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N
	goto a
c:
	w = *(*int32)(unsafe.Add(a, _consts[180]))
	if e < w {
		goto e
	}
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto g
b:
	return
h:
	l = l0 + 4
	h = *(*int32)(unsafe.Add(a, _consts[182]))
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	i = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if d < i {
		goto j
	}
	n = i
k:
	o = 0
	if o <= d {
		goto l
	}
	j = o
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = F + j
	p = i - j
	if h < p {
		goto n
	}
	q = p
o:
	r = 0
	if r <= h {
		goto p
	}
	s = r
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = Fn25397(m, k, G, H, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto i
j:
	n = d
	goto k
l:
	j = n
	goto m
n:
	q = h
	goto o
p:
	s = q
	goto q
}
func Fn23885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, l, b, h, e, i, n, o, p, q, r, c, s, t, u, v int32
	var w, f, j, x, y, z, A, B, d, C, D, E, F, G, H, I int32
	var J, K, k, L, N, O int32
	_, _, _, _ = q, v, A, F
	g = 0
	l = m.G0
	b = l - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	h = 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 49
	e = b + 32
	i = 9212313
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	n = Fn27955(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = Fn25397(m, b+h, o, p, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = b + 24
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	if l1 == 0 {
		goto c
	}
	s = Fn27955(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = Fn25397(m, b+40, t, u, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = b + 16
	j = 9212336
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	x = Fn27955(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A = Fn25397(m, b+40, y, z, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = b + 8
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	if l2 == 0 {
		goto e
	}
	C = Fn27955(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
f:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = Fn25397(m, b+40, D, E, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	if H <= 0 {
		goto g
	}
	k = 23915264
h:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if L != 0 {
		goto i
	}
b:
	m.G0 = b + 96
	return k
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto f
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+40))
	J = Fn26785(m, l0, I, 0, l4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = J
	goto h
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn25407(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23963(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, y, c, z, h, A, e, l, n, B, C, d, D, i, E int32
	var f, o, p, F, q, G, r, s, H, t, j, I, k, u, J, v int32
	var K, L, w, N, g, O, P, Q, R int32
	_, _ = O, Q
	x = m.G0
	b = x - 144
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	c = b + 76
	z = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	h = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if h == 0 {
		goto c
	}
	e = Fn26892(m, h)
	a = m.M
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if e <= 1023 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	n = l | -32
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 1
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = C
	d = b + 12
	D = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	i = *(*int32)(unsafe.Add(a, uint32(b+140)))
	if i == 0 {
		goto g
	}
	f = Fn26892(m, i)
	a = m.M
	o = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if f <= 1023 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	p = o | -32
i:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f + 1
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if q&1 != 0 {
		goto k
	}
	r = 0
	s = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if s&1 != 0 {
		g = r
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = base.I32_extend16_s(q)
	if t < 0 {
		goto l
	}
	j = t >> 5
m:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = base.I32_extend16_s(s)
	if k < 0 {
		goto n
	}
	u = k >> 5
o:
	if j != u {
		g = r
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if k&2 != 0 {
		goto p
	}
	v = J
q:
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if L&2 != 0 {
		goto r
	}
	w = K
s:
	N = Fn27942(m, w, v, j<<1)
	a = m.M
	g = base.B2i32(base.B2i32(N == 0) != 0)
a:
	O = Fn26647(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = Fn26647(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	m.G0 = b + 144
	return g & 1
c:
	A = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(A)
	goto f
d:
	n = l&31 | e<<5
	goto e
g:
	E = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(E)
	goto j
h:
	p = o&31 | f<<5
	goto i
k:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	g = G
	goto a
l:
	j = H
	goto m
n:
	u = I
	goto o
p:
	v = b + 18
	goto q
r:
	w = b + 82
	goto s
b:
	return 0
}
func Fn23978(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p int64
	var b, q, r, c, s, t, u, d, v, w, e, x, y, f, z, A int32
	var g, B, C, h, D, E, i, F, G, j, H, I, k, J, K, l int32
	var L, N, n, O, P, o, Q int32
	_, _, _, _, _, _, _, _, _, _, _, _ = q, s, v, x, z, B, D, F, H, J, L, O
	p = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = p
	b = 12
	q = Fn26655(m, l0+b, l1+b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 76
	s = Fn26655(m, l0+c, l1+c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(u)
	d = 144
	v = Fn26655(m, l0+d, l1+d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 208
	x = Fn26655(m, l0+e, l1+e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = 272
	z = Fn26655(m, l0+f, l1+f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 336
	B = Fn26655(m, l0+g, l1+g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = 400
	D = Fn26655(m, l0+h, l1+h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = 464
	F = Fn26655(m, l0+i, l1+i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = 528
	H = Fn26655(m, l0+j, l1+j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = 592
	J = Fn26655(m, l0+k, l1+k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = 656
	L = Fn26655(m, l0+l, l1+l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = 720
	O = Fn26655(m, l0+n, l1+n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = 784
	Fn25392(m, l0+o, l1+o)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		return l0
	}
a:
	return 0
}
func Fn23979(m *base.Module, l0 int32) {
	a := m.M
	var b, j, k, f, g, c, h, l, d, n, o, p, q, e, i, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	_, _, _, _, _, _ = u, w, y, A, C, E
	b = 0
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < b {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+1216))
	if 0 < f {
		goto d
	}
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1228)))
	if r != 0 {
		goto f
	}
b:
	u = Fn23982(m, l0+376)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = 23917532
	w = Fn26647(m, l0+308)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = 23917532
	y = Fn26647(m, l0+236)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 23917532
	A = Fn26647(m, l0+160)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 23917532
	C = Fn26647(m, l0+84)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 23917532
	E = Fn26647(m, l0+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = m.G0
	m.G0 = G + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = f
	c = b
	h = b
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+1220))
	d = *(*int32)(unsafe.Add(a, uint32(l+c)))
	if d != 0 {
		goto h
	}
	e = g
i:
	i = h + 1
	if i < e {
		g = e
		c = c + 4
		h = i
		goto g
	}
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.T0[o].(func(*base.Module, int32))(m, d)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(l0)+1216))
		e = q
		goto i
	}
a:
	return
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+1220))
	Fn25407(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24062(m *base.Module, l0 int32) {
	a := m.M
	var b, r, s, t, c, u, v, w, d, x, y, z, e, A, B, C int32
	var j, k, f, l, n, D, g, E, F, G, H, h, o, I, p, J int32
	var q int32
	var i int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if b != 0 {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if c != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if d != 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if e != 0 {
		goto h
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if j != 0 {
		goto j
	}
k:
	q = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+140)) = uint16(q)
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+132)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = i
	*(*uint16)(unsafe.Add(a, uint32(l0)+128)) = uint16(q)
	return
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.T0[s].(func(*base.Module, int32))(m, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto c
	}
a:
	return
d:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.T0[v].(func(*base.Module, int32))(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto e
f:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.T0[y].(func(*base.Module, int32))(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto g
h:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.T0[B].(func(*base.Module, int32))(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
j:
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+140)))
	if 0 < k {
		goto l
	}
	p = j
m:
	Fn25407(m, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto k
l:
	f = 0
	l = k
	n = 0
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	g = *(*int32)(unsafe.Add(a, uint32(D+f)))
	if g != 0 {
		goto o
	}
	h = l
p:
	o = n + 1
	if o < h {
		f = f + 4
		l = h
		n = o
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	p = I
	goto m
o:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.T0[F].(func(*base.Module, int32))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*int16)(unsafe.Add(a, uint32(l0)+140)))
	h = H
	goto p
}
func Fn24257(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, S, j, T, t, f, g, u, U, k, h, l, v, w, x, c int32
	var V, y, W, n, o, z, A, p, B, q, C, D, E, F, G, d int32
	var H, b, I, J, X, K, Y, L, r, Z, s, N, O, aa, P, ab int32
	var ac, Q, ad, R, i int32
	e = 0
	S = m.G0
	j = S - 16
	m.G0 = j
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if t < e {
		goto e
	}
	f = t >> 5
f:
	g = 5
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if u&1 != 0 {
		d = 255
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_extend16_s(u)
	if k < 0 {
		goto g
	}
	h = k >> 5
h:
	if e < h {
		goto i
	}
	l = h
j:
	v = h - l
	if f < v {
		goto k
	}
	w = v
l:
	x = 0
	if x <= f {
		goto m
	}
	c = x
n:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	y = 23927650
	W = base.B2i32(c < g)
	n = base.B2i32(g < c) - W
	if c < g {
		goto o
	}
	o = g
p:
	if o <= 0 {
		d = n
		goto a
	}
	if k&2 != 0 {
		goto q
	}
	z = V
r:
	A = l<<1 + z
	if A == y {
		d = n
		goto a
	}
	p = A
	B = o + 1
	q = y
s:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if C == D {
		goto t
	}
	d = int32(uint32(C-D)>>15) | 1
a:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 23927650
	if base.I32_extend8_s(d) == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if H == 0 {
		i = e
		goto b
	}
	b = H
u:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if I&1 != 0 {
		goto v
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if K&1 != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = base.I32_extend16_s(I)
	if L < 0 {
		goto w
	}
	r = L >> 5
x:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = base.I32_extend16_s(K)
	if s < 0 {
		goto y
	}
	N = s >> 5
z:
	if r != N {
		goto c
	}
	O = b + 4
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if s&2 != 0 {
		goto A
	}
	P = aa
B:
	ab = *(*int32)(unsafe.Add(a, uint32(O)+16))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(O)+4)))
	if ac&2 != 0 {
		goto C
	}
	Q = ab
D:
	ad = Fn27942(m, Q, P, r<<1)
	a = m.M
	if ad == 0 {
		goto d
	}
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if R != 0 {
		b = R
		goto u
	}
	i = 0
b:
	m.G0 = j + 16
	return i
e:
	f = T
	goto f
g:
	h = U
	goto h
i:
	l = e
	goto j
k:
	w = f
	goto l
m:
	c = w
	goto n
o:
	o = c
	goto p
q:
	z = l1 + 6
	goto r
t:
	E = 2
	F = 1
	G = B - F
	if F < G {
		p = p + E
		B = G
		q = q + E
		goto s
	}
	d = n
	goto a
d:
	i = 1
	goto b
v:
	J = 1
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if X&J != 0 {
		i = J
		goto b
	}
	goto c
w:
	r = Y
	goto x
y:
	N = Z
	goto z
A:
	P = l1 + 6
	goto B
C:
	Q = b + 10
	goto D
}
func Fn24306(m *base.Module, l0 int32) {
	a := m.M
	var q, k, r, l, s, b, t, u, e, v, w, c, f, x, g, h int32
	var i, n, o, y, d, z, A, B, p, C, D, E, j, F, G, H int32
	var I, J int32
	q = m.G0
	k = q - 32
	m.G0 = k
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < r {
		goto b
	}
	l = Fn25405(m, 164)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if l == 0 {
		goto f
	}
	b = Fn24292(m, l, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if u != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	m.T0[I].(func(*base.Module, int32))(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = k + 32
	return
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto b
g:
	e = Fn26350(m, 8710446, 8429849, 8995004, 16641, b+124, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	if 0 < w {
		goto c
	}
	c = 0
	if e == c {
		g = c
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		g = c
		goto e
	}
	x = Fn26336(m, f)
	a = m.M
	g = x + f
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+136))
	i = -1
	if h == 0 {
		d = i
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if n == 0 {
		d = i
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if o < 0 {
		d = i
		goto d
	}
	y = Fn26336(m, n)
	a = m.M
	d = o - y
d:
	Fn24303(m, c, g, d, b, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < A {
		goto c
	}
	Fn24923(m, 31, 16642)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = Fn25405(m, 56)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if p == 0 {
		goto c
	}
	D = Fn25541(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = Fn24308(m, p, D, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = G + 1
	*(*int32)(unsafe.Add(a, _consts[183])) = j
	goto b
}
func Fn24408(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, p, q, b, r, f, s, d, g, h, t, u, e, v, i int32
	var w, j, k, x, y, z, A, l, B, C, n, D, E, F, G, H int32
	var I, J int32
	_, _, _ = x, z, I
	o = m.G0
	c = o - 144
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < p {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 23933336
	b = c + 80
	r = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	f = *(*int32)(unsafe.Add(a, uint32(c+76)))
	if f == 0 {
		goto d
	}
	d = Fn26892(m, f)
	a = m.M
	g = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if d <= 1023 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	h = g | -32
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 1
g:
	t = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	e = Fn26640(m, c+12, u+900)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if j < i {
		goto h
	}
	k = j >> 5
i:
	x = Fn26686(m, b, e, i, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn26647(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = Fn25405(m, 96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l == 0 {
		goto j
	}
	n = Fn24203(m, l, l0, b, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 0 {
		goto k
	}
	F = Fn24207(m, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn24872(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	I = Fn26647(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	m.G0 = c + 144
	return
d:
	s = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(s)
	goto g
e:
	h = g&31 | d<<5
	goto f
a:
	return
h:
	k = w
	goto i
j:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < C {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = n
	goto b
}
func Fn24409(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, p, q, b, r, f, s, d, g, h, t, u, e, v, i int32
	var w, j, k, x, y, z, A, l, B, C, n, D, E, F, G, H int32
	var I, J int32
	_, _, _ = x, z, I
	o = m.G0
	c = o - 144
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < p {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 23933348
	b = c + 80
	r = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	f = *(*int32)(unsafe.Add(a, uint32(c+76)))
	if f == 0 {
		goto d
	}
	d = Fn26892(m, f)
	a = m.M
	g = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if d <= 1023 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	h = g | -32
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 1
g:
	t = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	e = Fn26640(m, c+12, u+964)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if j < i {
		goto h
	}
	k = j >> 5
i:
	x = Fn26686(m, b, e, i, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn26647(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = Fn25405(m, 96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l == 0 {
		goto j
	}
	n = Fn24203(m, l, l0, b, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 0 {
		goto k
	}
	F = Fn24207(m, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn24872(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	I = Fn26647(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	m.G0 = c + 144
	return
d:
	s = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(s)
	goto g
e:
	h = g&31 | d<<5
	goto f
a:
	return
h:
	k = w
	goto i
j:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < C {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = n
	goto b
}
func Fn24467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, z, A, i, t, u, j, d, v, k, B, C, D, l, e, n int32
	var f, b, w, x, o, g, y, p, E, F, G, q, r, s, H, h int32
	c = 0
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if z <= c {
		goto e
	}
f:
	return
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if t == 0 {
		f = i
		b = c
		goto a
	}
	if i <= 0 {
		f = i
		b = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if u <= 0 {
		f = i
		b = c
		goto a
	}
	j = l2
	d = c
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	k = 0
	if d < k {
		l = k
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if B <= d {
		l = k
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(v)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C+d<<2)))
	l = D
c:
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	e = d + 1
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	if n <= e {
		f = n
		b = e
		goto a
	}
	if e < u {
		j = j + 4
		d = e
		goto g
	}
	f = n
	b = e
a:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if w == 0 {
		goto h
	}
	if f <= b {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x <= 0 {
		goto j
	}
	o = l2 + b<<2
	g = 0
k:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	p = 0
	if g < p {
		q = p
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if E <= g {
		q = p
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(y)+12))
	G = *(*int32)(unsafe.Add(a, uint32(F+g<<2)))
	q = G
d:
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	r = g + 1
	s = r + b
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	if H <= s {
		h = s
		goto b
	}
	if r < x {
		o = o + 4
		g = r
		goto k
	}
	h = s
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	goto f
h:
	h = b
	goto b
i:
	h = b
	goto b
j:
	h = b
	goto b
}
func Fn24579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, g, d, h, j, e, k, b, l, c, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, f int32
	_, _, _ = o, r, t
	i = m.G0
	g = 256
	d = i - g
	m.G0 = d
	h = l0 + 12
	Fn22816(m, h, d, g, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e < k {
		f = e
		goto b
	}
	b = Fn25405(m, 580)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 23935456
	c = b + 16
	n = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+168)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(c))) = 23935476
	o = Fn25525(m, b+332)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+356)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = 24307284
	r = Fn25525(m, b+508)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn25525(m, b+544)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn24582(m, c, h, d, l2, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < w {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A + 1
	f = b
b:
	m.G0 = d + 256
	return f
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	f = e
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.T0[y].(func(*base.Module, int32))(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = e
	goto b
}
func Fn24635(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, z, e, i, A, j, B, b, k, l, c, C, n, o, p int32
	var q, f, g, D, r, E, s, t, u, v, w int32
	var x, y int64
	d = 0
	if l1 <= d {
		return 0
	}
	h = l1 - 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if e < 0 {
		i = z
	} else {
		i = e >> 5
	}
	if uint32(h) < uint32(i) {
		A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if e&2 != 0 {
			j = l0 + 6
		} else {
			j = A
		}
		B = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1+j))))
		b = B
	} else {
		b = 65535
	}
	if uint32(b) <= 127 {
		k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))))
		if k == 255 {
			l = 38
		} else {
			l = k
		}
		c = base.I32_extend8_s(l)
	} else {
		c = 38
	}
	if c != 38 {
		C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
		o = base.I32_extend16_s(n)
		if o < 0 {
			p = C
		} else {
			p = o >> 5
		}
		q = 2
		f = l1<<1 - 4
		g = d
		for {
			if uint32(g+(l1-q)) < uint32(p) {
				D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				if n&q != 0 {
					r = l0 + 6
				} else {
					r = D
				}
				E = int32(*(*uint16)(unsafe.Add(a, uint32(r+f))))
				s = E
			} else {
				s = 65535
			}
			t = g - 1
			if s&65535 == b {
				f = f - 2
				g = t
				continue
			}
			break
			break
		}
		u = 0
		if c != 38 {
			x = int64(1) << (uint(base.I64_extend_i32_u(c)) % 64)
			y = 0
			v = base.B2i32(x&17187585530 != y) | base.B2i32(u-t < 3)&base.B2i32(x&503840772 != y)
		} else {
			v = u
		}
		w = base.B2i32(v == 0)
	} else {
		w = d
	}
	return w
}
func Fn25041(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, i, r, s, e, f, j, g, t, d, u, c, h, k, v int32
	var w, x, l, n, y, z, A, o, p, B, C int32
	_, _, _ = v, y, B
	q = m.G0
	b = q - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+16))
	e = 0
	f = s
c:
	j = 2
	g = base.I32_div_s(e+f, j)
	t = *(*int32)(unsafe.Add(a, uint32(i+g<<(uint(j)%32))))
	d = t & 16777215
	u = base.B2i32(l1 < d)
	if l1 < d {
		goto d
	}
	c = g
e:
	if u|base.B2i32(uint32(d) < uint32(l1)) == 0 {
		goto f
	}
	if l1 < d {
		goto g
	}
	h = f
h:
	if 1 < h-c {
		e = c
		f = h
		goto c
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(i+c<<2)))
	if l1 != k&16777215 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(x+c<<1))))
	n = int32(uint32(k) >> 24)
	if n == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = 1
	p = A + l<<(uint(o)%32)
	B = Fn26628(m, l2, p, 0, n+o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
a:
	m.G0 = b + 16
	return
d:
	c = e
	goto e
g:
	h = g
	goto h
i:
	v = Fn26658(m, l2, l1)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto a
	}
b:
	return
j:
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(l)
	y = Fn26628(m, l2, b+14, 0, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn25213(m *base.Module, l0 int32) {
	a := m.M
	var y, z, c, A, B, g, C, l, d, n, D, h, i, E, e, j int32
	var o, p, q, r, s, t, b, F, f, u, G, H, I, J, K, v int32
	var w, L, N, O, k, x, P int32
	_, _ = A, J
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+261)) = uint8(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+260)))
	if z != 0 {
		goto b
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+136)))
	if v&1 != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	k = base.I32_extend16_s(v)
	if k < 0 {
		goto d
	}
	x = k >> 5
e:
	if x != 0 {
		goto f
	}
g:
	return
b:
	c = l0 + 132
	A = Fn26653(m, c, l0+68)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto h
	}
	g = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l0)+136)))
	if l < g {
		goto i
	}
	d = l >> 5
j:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if n&1 != 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = base.I32_extend16_s(n)
	if h&2 != 0 {
		goto l
	}
	i = D
m:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h < 0 {
		goto n
	}
	e = h >> 5
o:
	if g < e {
		goto p
	}
	j = e
q:
	o = e - j
	if d < o {
		goto r
	}
	p = o
s:
	q = 0
	if q <= d {
		goto t
	}
	r = q
u:
	s = Fn26895(m, i+j<<1, 95, r)
	a = m.M
	if s != 0 {
		goto v
	}
	t = -1
w:
	b = t
x:
	if 0 < b {
		goto y
	}
	J = Fn26653(m, c, l0+196)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		return
	}
h:
	return
i:
	d = C
	goto j
k:
	b = -1
	goto x
l:
	i = l0 + 138
	goto m
n:
	e = E
	goto o
p:
	j = g
	goto q
r:
	p = d
	goto s
t:
	r = p
	goto u
v:
	t = (s - i) >> 1
	goto w
y:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l0)+136)))
	if f < 0 {
		goto z
	}
	u = f >> 5
A:
	if uint32(u) <= uint32(b) {
		goto a
	}
	if uint32(b) <= 1023 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = b
	H = f | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+136)) = uint16(H)
a:
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+261)) = uint8(I)
	return
z:
	u = F
	goto A
B:
	G = f&31 | b<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+136)) = uint16(G)
	goto a
c:
	w = l0 + 132
	L = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if L&1 != 0 {
		goto C
	}
D:
	return
C:
	N = 2
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(N)
	goto D
d:
	x = O
	goto e
f:
	P = k & 30
	*(*uint16)(unsafe.Add(a, uint32(l0)+136)) = uint16(P)
	goto g
}
func Fn25575(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, r, s, t, u, c, g, h, d, i, v, w, j, x int32
	var y, z, e, k, l, f, n, A, B, o, C, D, E, F, G, H int32
	var I int32
	_ = D
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn26767(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if c != 0 {
		goto e
	}
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	Fn25407(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if e != 0 {
		goto g
	}
h:
	D = Fn23371(m, l0+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn26371(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn26371(m, H)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		return l0
	}
a:
	return 0
c:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 0 {
		goto i
	}
j:
	Fn24872(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn25407(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto j
e:
	g = c - 4
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h != 0 {
		goto k
	}
l:
	Fn24872(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto f
k:
	d = h * 28
m:
	i = d + c
	v = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if v != 0 {
		goto n
	}
o:
	j = d - 28
	if j != 0 {
		d = j
		goto m
	}
	goto l
n:
	Fn25594(m, i-28)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto o
g:
	k = e - 4
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != 0 {
		goto p
	}
q:
	Fn24872(m, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto h
p:
	f = l * 28
r:
	n = f + e
	A = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if A != 0 {
		goto s
	}
b:
	o = f - 28
	if o != 0 {
		f = o
		goto r
	}
	goto q
s:
	Fn25594(m, n-28)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25621(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, d, i, j, k, l, n, o, p, q, r, s, t, e int32
	var u, v, w, x, y, z, A, c, B, C, f, D, E, F, G int32
	_ = i
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g <= 0 {
		goto b
	}
c:
	return 0
b:
	b = Fn25405(m, 56)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = 23988796
	i = 23951840
	j = *(*int32)(unsafe.Add(a, _consts[185]))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(j)
	k = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(k)
	l = *(*int32)(unsafe.Add(a, _consts[187]))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(l)
	n = *(*int32)(unsafe.Add(a, _consts[188]))
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(n)
	o = *(*int32)(unsafe.Add(a, _consts[189]))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(o)
	p = *(*int32)(unsafe.Add(a, _consts[190]))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(p)
	q = *(*int32)(unsafe.Add(a, _consts[191]))
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(q)
	r = *(*int32)(unsafe.Add(a, _consts[192]))
	*(*uint16)(unsafe.Add(a, uint32(b)+18)) = uint16(r)
	s = *(*int32)(unsafe.Add(a, _consts[193]))
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(s)
	t = *(*int32)(unsafe.Add(a, _consts[194]))
	*(*uint16)(unsafe.Add(a, uint32(b)+22)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 23951928
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 23951968
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 23967808
	e = int32(*(*uint16)(unsafe.Add(a, _consts[195])))
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(e)
	u = *(*int32)(unsafe.Add(a, _consts[196]))
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(u)
	v = *(*int32)(unsafe.Add(a, _consts[197]))
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(v)
	w = int32(uint32(e)>>3) - 65
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < x {
		goto e
	}
	c = Fn25405(m, 44)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.T0[F].(func(*base.Module, int32))(m, b)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto c
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	return 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.T0[z].(func(*base.Module, int32))(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(C)
	f = 23968292
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 23968152
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 23968432
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	return c
}
func Fn25628(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, C, c, D, E, F, G, H, I, J, K, r, s, L, b, N int32
	var O, P, t, e, Q, R, S, T, U, V, W, n, j, X, p, Y int32
	var f, Z, aa, u, g, ab, ac, h, ad, ae, af, ag, ah, ai, o, aj int32
	var d, v, w, ak, al, am, an, x, y, z, A, B, ao, k, q, l int32
	i = 0
	C = m.G0
	c = C - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	D = *(*int32)(unsafe.Add(a, _consts[198]))
	if D == 2 {
		goto g
	}
	E = Fn26496(m, 25706084)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 0 {
		goto g
	}
	G = Fn25621(m, c+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[200])) = G
	Fn26125(m, 15, 17544)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[199])) = J
	Fn26497(m, 25706084)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
h:
	s = *(*int32)(unsafe.Add(a, _consts[200]))
	if s != 0 {
		goto j
	}
	b = 0
k:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < N {
		l = i
		goto c
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if l0 < O {
		l = i
		goto c
	}
	if uint32(l0) <= 65535 {
		goto l
	}
m:
	if l0&-1024 != 55296 {
		goto n
	}
	p = 1
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	if uint32(p) < uint32(Y) {
		d = p
		goto d
	}
	f = p
o:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+30)))
	if uint32(Z) <= uint32(f) {
		k = 0
		goto a
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	if uint32(aa) <= uint32(f) {
		d = f
		goto d
	}
	u = f & 6
	if 3 <= uint32(u) {
		goto p
	}
	q = int32(uint32(u) >> 1)
i:
	l = q
c:
	m.G0 = c + 16
	return l
g:
	r = *(*int32)(unsafe.Add(a, _consts[199]))
	if r <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	goto h
b:
	return 0
j:
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	b = L
	goto k
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+40))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(l0)>>8)))))
	if t == 0 {
		l = i
		goto c
	}
	if int32(1)<<(uint(int32(uint32(l0)>>5)&7)%32)&t == 0 {
		l = i
		goto c
	}
	goto m
a:
	q = k
	goto i
d:
	v = 0
	w = d & 65535
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	if uint32(w) <= uint32(ak) {
		k = v
		goto a
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	if w == al|1 {
		k = v
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+36))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	if uint32(d&65535) < uint32(x) {
		goto q
	}
	y = an + (d - x)
r:
	z = am + y&65534
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	B = int32(uint32(A) >> 8)
	if A&128 == 0 {
		k = B
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(z-1))))
	k = ao<<8 | B
	goto a
n:
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(l0) <= 65535 {
		goto s
	}
	if uint32(l0) <= 1114111 {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = W - 1
e:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(Q+n<<1))))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	if uint32(j) < uint32(X) {
		d = j
		goto d
	}
	if uint32(j) < 64512 {
		f = j
		goto o
	}
	q = int32(uint32(j)>>1) & 255 * 257
	goto i
s:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R+int32(uint32(l0)>>5)&134217726))))
	n = S + l0&63
	goto e
t:
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if !(T <= l0) {
		V = Fn26316(m, e, l0)
		a = m.M
		n = V
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = U - 2
	goto e
p:
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	h = l0 + int32(uint32(f)>>3) - ac
	if uint32(h) <= 65535 {
		goto u
	}
	if uint32(h) <= 1114111 {
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	o = ai - 1
f:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ab+o<<1))))
	d = aj
	goto d
u:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad+int32(uint32(h)>>5)&134217726))))
	o = ae + h&63
	goto f
v:
	af = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if !(af <= h) {
		ah = Fn26316(m, g, h)
		a = m.M
		o = ah
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	o = ag - 2
	goto f
q:
	y = d
	goto r
}
func Fn25947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, h, b, r, i, s, t, u, v, w, x, y, z, A, j, B int32
	var k, C, l, e, D, f, n, o, E, p, F, G, q, H, I, J int32
	var K, L, N, d, O, P, g int32
	_, _ = z, O
	c = 0
	h = m.G0
	b = h + -64
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c < r {
		g = c
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if i != -1 {
		goto d
	}
e:
	w = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l1, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+80)))
	if j&1 != 0 {
		goto f
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if k&1 != 0 {
		d = c
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	l = base.I32_extend16_s(j)
	if l < 0 {
		goto g
	}
	e = l >> 5
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = base.I32_extend16_s(k)
	if f < 0 {
		goto i
	}
	n = f >> 5
j:
	if e != n {
		d = c
		goto b
	}
	o = l0 + 76
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f&2 != 0 {
		goto k
	}
	p = E
l:
	F = *(*int32)(unsafe.Add(a, uint32(o)+16))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if G&2 != 0 {
		goto m
	}
	q = F
n:
	H = Fn27942(m, q, p, e<<1)
	a = m.M
	if base.B2i32(H == 0) == 0 {
		d = c
		goto b
	}
o:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+56))
	L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, l2, I)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
b:
	O = Fn26647(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = d
c:
	m.G0 = b - -64
	return g
d:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+40))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != i {
		g = c
		goto c
	}
	goto e
a:
	return 0
f:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if B&1 != 0 {
		goto o
	}
	d = c
	goto b
g:
	e = C
	goto h
i:
	n = D
	goto j
k:
	p = h + -58
	goto l
m:
	q = l0 + 82
	goto n
}
func Fn26050(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, e, g, h, i, b, j, c int32
	d = 1
	if uint32(l0) <= 55295 {
		goto d
	}
	if uint32(l0) <= 65535 {
		goto e
	}
	if 1114111 < uint32(l0) {
		b = 4756
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[202]))))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+h<<1)+uint32(_consts[201]))))
	b = l0&31 + i<<2
a:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[201]))))
	if d<<(uint(j)%32)&28672 != 0 {
		goto f
	}
	if 22 < uint32(l0-9) {
		c = 0
		goto b
	}
	c = base.B2i32(uint32(l0-28) < 4294967282)
b:
	return c
d:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[201]))))
	b = l0&31 + f<<2
	goto a
e:
	if uint32(l0) < 56320 {
		goto g
	}
	e = 0
h:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+e)+uint32(_consts[201]))))
	b = l0&31 + g<<2
	goto a
g:
	e = 640
	goto h
f:
	if l0 == 160 {
		goto c
	}
	if l0 == 8239 {
		goto c
	}
	if l0 != 8199 {
		c = d
		goto b
	}
c:
	return 0
}
func Fn26398(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, e, f, h, v, i, j, k, l, n, o, p, b, c, q, w int32
	var r, x, s, y, t, z, d, A, B, C, D, u int32
	if l2 <= 0 {
	} else {
		g = l2 & 7
		if g == 0 {
			n = l0
			o = l1
			p = l2
		} else {
			e = l0
			f = l1
			h = g
			for {
				v = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
				*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(v)
				i = f + 2
				j = 1
				k = e + j
				l = h - j
				if l != 0 {
					e = k
					f = i
					h = l
					continue
				}
				break
				break
			}
			n = k
			o = i
			p = l2 & -8
		}
		if uint32(l2) < 8 {
		} else {
			b = n
			c = o
			q = p + 8
			for {
				w = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
				*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(w)
				r = 2
				x = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
				*(*uint16)(unsafe.Add(a, uint32(c+r))) = uint16(x)
				s = 4
				y = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
				*(*uint16)(unsafe.Add(a, uint32(c+s))) = uint16(y)
				t = 6
				z = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
				*(*uint16)(unsafe.Add(a, uint32(c+t))) = uint16(z)
				d = 8
				A = int32(*(*uint8)(unsafe.Add(a, uint32(b+s))))
				*(*uint16)(unsafe.Add(a, uint32(c+d))) = uint16(A)
				B = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
				*(*uint16)(unsafe.Add(a, uint32(c+10))) = uint16(B)
				C = int32(*(*uint8)(unsafe.Add(a, uint32(b+t))))
				*(*uint16)(unsafe.Add(a, uint32(c+12))) = uint16(C)
				D = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
				*(*uint16)(unsafe.Add(a, uint32(c+14))) = uint16(D)
				u = q - d
				if d < u {
					b = b + d
					c = c + 16
					q = u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn26399(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, r, h, i, j, k, l, c, d, n, e, s, o, f, t, p int32
	var g, q int32
	if l2 <= 0 {
		goto a
	}
	if l2&1 != 0 {
		goto c
	}
	j = l0
	k = l1
	l = l2
d:
	if l2 == 1 {
		goto a
	}
	c = j
	d = k
	n = l + 2
e:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if uint32(e) <= 127 {
		goto f
	}
g:
	o = 0
h:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(o)
	f = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if uint32(f) <= 127 {
		goto i
	}
b:
	p = 0
j:
	*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(p)
	g = 2
	q = n - g
	if g < q {
		c = c + 4
		d = d + g
		n = q
		goto e
	}
a:
	return
c:
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(b) <= 127 {
		goto k
	}
l:
	h = 0
m:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(h)
	i = 1
	j = l0 + 2
	k = l1 + i
	l = l2 - i
	goto d
k:
	r = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b)>>3)&8188)+uint32(_consts[179])))
	if int32(uint32(r)>>(uint(b)%32))&1 != 0 {
		h = b
		goto m
	}
	goto l
f:
	s = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>3)&8188)+uint32(_consts[179])))
	if int32(uint32(s)>>(uint(e)%32))&1 != 0 {
		o = e
		goto h
	}
	goto g
i:
	t = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>3)&8188)+uint32(_consts[179])))
	if int32(uint32(t)>>(uint(f)%32))&1 != 0 {
		p = f
		goto j
	}
	goto b
	goto b
}
func Fn26463(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, g, e, f, i, l, n, h, j, c, o, p, q, r, s int32
	var t, u, b int32
	if 0 <= l1 {
		g = l1
		e = l1
		goto b
	}
	d = Fn27955(m, l0)
	a = m.M
	if 0 <= d {
		goto e
	}
	k = Fn27955(m, l0)
	a = m.M
	g = d
	e = k
b:
	if 3 < uint32(e-5) {
		goto c
	}
	f = l0
	i = e
f:
	l = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(uint32((l&223-65)&255) < 26) == 0 {
		goto g
	}
h:
	h = 1
	j = i - h
	if j != 0 {
		f = f + h
		i = j
		goto f
	}
	b = h
a:
	return b
c:
	c = 0
	if g != 4 {
		b = c
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 9 < uint32((o-48)&255) {
		b = c
		goto a
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(l0)+1)))
	if base.B2i32(uint32((p&223-65)&255) < 26) == 0 {
		goto i
	}
j:
	r = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	if base.B2i32(uint32((r&223-65)&255) < 26) == 0 {
		goto k
	}
l:
	t = int32(*(*int8)(unsafe.Add(a, uint32(l0)+3)))
	if base.B2i32(uint32((t&223-65)&255) < 26) == 0 {
		goto m
	}
d:
	b = 1
	goto a
e:
	g = d
	e = d
	goto b
g:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 9 < uint32((n-48)&255) {
		goto c
	}
	goto h
i:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if 9 < uint32((q-48)&255) {
		b = c
		goto a
	}
	goto j
k:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if 9 < uint32((s-48)&255) {
		b = c
		goto a
	}
	goto l
m:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if 9 < uint32((u-48)&255) {
		b = c
		goto a
	}
	goto d
	goto d
}
func Fn26518(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, I, q, f, r, d, s, t, u, v, J, w, g, l, K, x int32
	var h, y, z, A, B, L, C, i, n, N, D, j, e, o, E, O int32
	var P, Q, R, S, c, T, U, V, k, F, W, X, Y, Z, aa, b int32
	var G, H int32
	p = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if q <= p {
		goto f
	}
	f = l0 + 8
	r = q
	d = p
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = t + 1
	v = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if v <= u {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	w = 12
	g = J + t*w + w
	l = u
i:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 <= K {
		goto j
	}
	x = l + 1
	if x < v {
		g = g + 12
		l = x
		goto i
	}
	h = 0
b:
	if h == 0 {
		goto k
	}
	e = h
l:
	if l1 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if O == 0 {
		goto m
	}
n:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if Q == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if R != 1 {
		b = d
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if S != 0 {
		b = d
		goto a
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn26387(m, T, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = 1
	F = V - k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	if F != 0 {
		b = k
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = W - 1
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if X == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	b = k
a:
	G = r - 1
	if G != 0 {
		r = G
		d = b
		goto g
	}
	H = b
p:
	return base.I32_extend8_s(H)
f:
	return 0
h:
	h = 0
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	h = g
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = z + 1
	B = *(*int32)(unsafe.Add(a, uint32(y)+28))
	if B <= A {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	C = 12
	i = L + z*C + C
	n = A
r:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 <= N {
		goto s
	}
	D = n + 1
	if D < B {
		i = i + 12
		n = D
		goto r
	}
	j = 0
e:
	if j == 0 {
		H = d
		goto p
	}
	e = j
	goto l
q:
	j = 0
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	j = i
	goto e
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if o == P {
		b = d
		goto a
	}
	goto n
d:
	return 0
o:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	m.T0[Z].(func(*base.Module, int32))(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	b = k
	goto a
}
func Fn26546(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, i, j, e, k, l, n, b, o, p, z, A, B, q, C, D int32
	var E, F, G, f, g, r, s, d, t, u, H, I, v, w, h, x int32
	var J, y int32
	c = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = 2
	e = base.I32_div_s(i, j)
	if i < j {
		h = c
		goto a
	}
	k = 3
	l = e & k
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(k) <= uint32(e-1) {
		goto b
	}
	r = c
	s = c
c:
	d = n + s<<3
	t = r
	u = l
d:
	H = *(*int32)(unsafe.Add(a, uint32(d+4)))
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	v = H + t - I
	w = u - 1
	if w != 0 {
		d = d + 8
		t = v
		u = w
		goto d
	}
	h = v
a:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if x != 0 {
		goto e
	}
	y = c
f:
	return y + h
b:
	b = n
	o = c
	p = c
g:
	z = *(*int32)(unsafe.Add(a, uint32(b+28)))
	A = *(*int32)(unsafe.Add(a, uint32(b+20)))
	B = *(*int32)(unsafe.Add(a, uint32(b+12)))
	q = 4
	C = *(*int32)(unsafe.Add(a, uint32(b+q)))
	D = *(*int32)(unsafe.Add(a, uint32(b+24)))
	E = *(*int32)(unsafe.Add(a, uint32(b+16)))
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(b+8)))
	f = z + (A + (B + (C + o))) - (D + (E + (F + G)))
	g = p + q
	if e&1073741820 != g {
		b = b + 32
		o = f
		p = g
		goto g
	}
	if l == 0 {
		h = f
		goto a
	}
	r = f
	s = g
	goto c
e:
	J = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = J
	goto f
}
func Fn26921(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, c, f, b, g, s, t, u, v, w int32
	var x, y, z, A, h, B, C, D, E, F, d, i, j int32
	var G, k int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if e == l {
		goto b
	}
	c = e
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = int32(*(*uint16)(unsafe.Add(a, uint32(f+c<<1))))
	if b&64512 != 55296 {
		goto d
	}
	g = c + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g < s {
		goto e
	}
	k = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	w = m.T0[v].(func(*base.Module, int32, int64, int32) int32)(m, l0, k, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
	h = 0
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	D = m.T0[C].(func(*base.Module, int32, int64, int32) int32)(m, l0, k, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = F - 1
	if D == 0 {
		j = -1
		goto h
	}
	d = h
i:
	if d&64512 == 56320 {
		goto j
	}
	i = b
k:
	j = i
h:
	return j
b:
	G = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(n)+24))
	p = m.T0[o].(func(*base.Module, int32, int64, int32) int32)(m, l0, G, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = r
	goto c
a:
	return 0
l:
	return -1
d:
	return b
e:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(f+g<<1))))
	d = t
	goto i
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(y+z<<1))))
	h = A
	goto g
j:
	i = b<<10 + d - 56613888
	goto k
}
func Fn27075(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, n, e, d, o, g, b, h, z, i, p, A, q, r, s, B int32
	var j, f, k, t, C, u, v, D, E, w, x, y, F, l int32
	c = 0
	if l0 == c {
		l = c
		goto a
	}
	n = l1 * 20
	e = Fn27977(m, n)
	a = m.M
	if e == 0 {
		l = c
		goto a
	}
	d = c
	o = n
	g = c
d:
	b = d + e
	h = l0 + d
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(b+16))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b+12))) = i
	p = 8
	A = *(*int32)(unsafe.Add(a, uint32(h+p)))
	*(*int32)(unsafe.Add(a, uint32(b+p))) = A
	q = 4
	r = h + q
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	B = Fn27955(m, s)
	a = m.M
	j = B + 1
	f = Fn27977(m, j)
	a = m.M
	if f == i {
		goto b
	}
	if j == 0 {
		goto b
	}
	base.MemoryCopy(m, f, s, j)
b:
	*(*int32)(unsafe.Add(a, uint32(b+q))) = f
	if f == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	E = Fn27955(m, D)
	a = m.M
	w = 1
	x = E + o + w
	y = g + w
	if l1 != y {
		d = d + 20
		o = x
		g = y
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F + x
	l = e
a:
	return l
e:
	if d != 0 {
		goto f
	}
c:
	Fn27978(m, e)
	a = m.M
	return 0
f:
	k = b - 16
	t = g + 1
g:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn27978(m, C)
	a = m.M
	u = 1
	v = t - u
	if u < v {
		k = k - 20
		t = v
		goto g
	}
	goto c
	goto c
}
func Fn27108(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, f, o, b, i, p, q, r, s, d, t, j, c, u, v int32
	var w, x, y, g, z, e, h, k int32
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	if l0 != 0 {
		goto d
	}
	k = -2
e:
	return k
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if 2 <= uint32(l-5) {
		goto f
	}
	f = Fn27174(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f < 0 {
		e = f
		goto b
	}
	b = f
g:
	if b == 0 {
		goto h
	}
	if 5 <= uint32(b) {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	Fn27155(m, l0, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
j:
	g = Fn27174(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if 0 <= g {
		b = g
		goto g
	}
	e = g
b:
	h = e
c:
	k = h
	goto e
f:
	Fn27161(m, l0, 8510573, 0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return -2
	}
a:
	return 0
h:
	i = -2
	p = Fn27163(m, 1, 0, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		e = i
		goto b
	}
	r = Fn27159(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if 0 <= r {
		goto j
	}
	e = i
	goto b
i:
	d = Fn27977(m, b-3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if d == 0 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	c = b - 4
	if c != 0 {
		goto l
	}
m:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(c+d))) = uint8(v)
	Fn27155(m, l0, j+c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = c
	goto c
k:
	Fn27161(m, l0, 8397341, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = -2
	goto c
l:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	base.MemoryCopy(m, d, u+j, c)
	goto m
}
func Fn27222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, w, X, Y, x, Z, l, b, aa, n, c, ab, y, o, f, ac int32
	var z, A, p, B, C, q, D, E, F, r, G, d, e, h, H, I int32
	var J, s, K, L, t, i, N, u, j, k, v, O, P, Q, R, ad int32
	var S, ae, af, T, U, ag, ah, g, V int32
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	W = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if W == 3 {
		goto g
	}
	if l0 != 0 {
		goto h
	}
	U = 0
i:
	ag = Fn12026(m, U, l1, l2, l3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto j
	}
	g = ag
b:
	return g
g:
	w = -4
	X = Fn27955(m, l1)
	a = m.M
	if 107 < uint32(X) {
		g = w
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if Y != 3 {
		g = w
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	l = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(32)))
	b = Fn27977(m, l)
	a = m.M
	if b == 0 {
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b-4))))
	if aa&3 == 0 {
		goto d
	}
	if l == 0 {
		goto d
	}
	base.MemoryFill(m, b, int32(0), l)
d:
	if b == 0 {
		g = -10
		goto b
	}
	n = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(112)))
	c = Fn27977(m, n)
	a = m.M
	if c == 0 {
		goto e
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c-4))))
	if ab&3 == 0 {
		goto e
	}
	if n == 0 {
		goto e
	}
	base.MemoryFill(m, c, int32(0), n)
e:
	if c == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	if x != 0 {
		goto l
	}
	y = 6
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	o = 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 112
	f = c + 2
	if (l1^f)&o != 0 {
		goto n
	}
	if l1&3 == 0 {
		d = l1
		e = f
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(z)
	if z == 0 {
		goto a
	}
	V = 3
	A = c + V
	p = l1 + 1
	if p&V == 0 {
		goto o
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(B)
	if B == 0 {
		goto a
	}
	C = c + 4
	q = l1 + 2
	if q&3 == 0 {
		goto p
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(D)
	if D == 0 {
		goto a
	}
	E = 3
	F = c + 5
	r = l1 + E
	if r&E == 0 {
		goto q
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(G)
	if G == 0 {
		goto a
	}
	d = l1 + 4
	e = c + 6
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	H = -2139062144
	if (16843008-h|h)&H != H {
		u = d
		j = h
		k = e
		goto f
	}
	I = d
	J = h
	s = e
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = J
	K = 4
	L = s + K
	t = I + K
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	N = -2139062144
	if (16843008-i|i)&N == N {
		I = t
		J = i
		s = L
		goto r
	}
	u = t
	j = i
	k = L
f:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(j)
	if j&255 == 0 {
		goto a
	}
	v = u + 1
	O = k
s:
	P = 1
	Q = O + P
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(R)
	if R != 0 {
		v = v + P
		O = Q
		goto s
	}
a:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ad != 64 {
		g = 0
		goto b
	}
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(S)
	ae = Fn27955(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae + 2
	return S
k:
	Fn27978(m, b)
	a = m.M
	return -10
l:
	y = x
	goto m
n:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	u = l1
	j = ac
	k = f
	goto f
o:
	d = p
	e = A
	goto c
p:
	d = q
	e = C
	goto c
q:
	d = r
	e = F
	goto c
h:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if af != 0 {
		goto t
	}
	T = 0
u:
	U = T
	goto i
t:
	T = l0
	goto u
j:
	return 0
}
func Fn27225(m *base.Module, l0 int32) {
	a := m.M
	var f, n, c, g, b, h, o, p, d, i, q, r, s, t, j, u int32
	var e, k, v, w, x, l, y, z, A, B, C, D, E, F, G int32
	f = 0
	if l0 == f {
		goto a
	}
	if l0 == 25708988 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if n&2 != 0 {
		goto c
	}
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if b != 0 {
		goto e
	}
f:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if o == 1 {
		goto g
	}
h:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if G&1 != 0 {
		goto i
	}
	base.MemoryFill(m, l0, int32(0), int32(68))
a:
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if c != 0 {
		goto j
	}
k:
	goto d
j:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g != 24330144 {
		goto l
	}
m:
	Fn27978(m, c)
	a = m.M
	goto k
l:
	Fn27978(m, g)
	a = m.M
	goto m
e:
	if b != 0 {
		goto n
	}
o:
	goto f
n:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h != 24330144 {
		goto p
	}
q:
	Fn27978(m, b)
	a = m.M
	goto o
p:
	Fn27978(m, h)
	a = m.M
	goto q
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = p + 4
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i != 24330144 {
		goto r
	}
s:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 24330144
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn27978(m, q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn27978(m, s)
	a = m.M
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if t&4 == 0 {
		goto b
	}
	j = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if u < j {
		goto b
	}
	e = j
	k = f
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = *(*int32)(unsafe.Add(a, uint32(w+e)))
	Fn27978(m, x)
	a = m.M
	l = k + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l <= y {
		e = e + 4
		k = l
		goto t
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn27978(m, A)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	Fn27978(m, C)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	Fn27978(m, E)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn27978(m, F)
	a = m.M
	goto h
r:
	Fn27978(m, i)
	a = m.M
	goto s
i:
	Fn27978(m, l0)
	a = m.M
	return
}
func Fn27250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var l, n, a, c, e, d, f, t, u, o, v, p, w, i, j, k int32
	var q, r, s, g, h int32
	l = 0
	if l2 <= l {
		goto c
	}
	a = l0
	c = l1
	e = l2
	d = l
d:
	f = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	switch f - 142 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	if f == 0 {
		g = c
		h = d
		goto a
	}
	if base.I32_extend8_s(f) < 0 {
		goto g
	}
	i = f
	j = -1
	k = a + 1
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	q = d + 1
	r = c + 4
	s = e + j
	if 0 < s {
		a = k
		c = r
		e = s
		d = q
		goto d
	}
	g = r
	h = q
a:
	*(*int32)(unsafe.Add(b, uint32(g))) = 0
	return h
c:
	n = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	return n
f:
	if uint32(e) < 3 {
		g = c
		h = d
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	o = u<<8 | 9371648
	*(*int32)(unsafe.Add(b, uint32(c))) = o
	v = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	i = o | v
	j = -3
	k = a + 3
	goto b
e:
	if e == 1 {
		g = c
		h = d
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	i = t | 36352
	j = -2
	k = a + 2
	goto b
g:
	if e == 1 {
		g = c
		h = d
		goto a
	}
	p = f << 8
	*(*int32)(unsafe.Add(b, uint32(c))) = p
	w = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	i = p | w
	j = -2
	k = a + 2
	goto b
}
func Fn27393(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var o, p, q, b, ac, ad, ae, af, r, ag, ah, ai, c, s, k, aj int32
	var t, ak, u, v, al, am, an, ao, w, e, x, y, l, z, A, f int32
	var B, C, D, E, F, G, H, I, J, K, L, g, N, h, O, P int32
	var ap, Q, R, S, T, aq, d, i, ar, as, U, at, au, V, av, aw int32
	var ax, W, ay, az, aA, X, aB, aC, Y, aD, aE, aF, aG, aH int32
	var j, aI, n, aJ, aK, aL, Z, aa, ab, aM int64
	o = 0
	p = m.G0
	q = -64
	b = (p - 192) & q
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	ac = *(*int32)(unsafe.Add(a, uint32(l3+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	aI = *(*int64)(unsafe.Add(a, uint32(l3+20)))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = aI
	ad = *(*int32)(unsafe.Add(a, uint32(l3+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae & 67108863
	af = *(*int32)(unsafe.Add(a, uint32(l3+3)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = int32(uint32(af)>>2) & 67108611
	r = 6
	ag = *(*int32)(unsafe.Add(a, uint32(l3+r)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = int32(uint32(ag)>>4) & 67092735
	ah = *(*int32)(unsafe.Add(a, uint32(l3+9)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = int32(uint32(ah)>>(uint(r)%32)) & 66076671
	ai = *(*int32)(unsafe.Add(a, uint32(l3+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = int32(uint32(ai)>>8) & 1048575
	c = b - q
	Fn27391(m, c, l1, l2)
	a = m.M
	n = *(*int64)(unsafe.Add(a, uint32(c+56)))
	if n != j {
		s = c - -64
		k = base.I32_wrap_i64(n)
		aj = 1
		*(*uint8)(unsafe.Add(a, uint32(s+k))) = uint8(aj)
		if 15 < uint64(n+1) {
		} else {
			t = 15 - k
			if t == 0 {
			} else {
				base.MemoryFill(m, c+k+65, int32(0), t)
			}
		}
		ak = 1
		*(*uint8)(unsafe.Add(a, uint32(c+80))) = uint8(ak)
		Fn27397(m, c, s, 16)
		a = m.M
	} else {
	}
	u = 52
	aJ = int64(*(*uint32)(unsafe.Add(a, uint32(c+u))))
	aK = int64(*(*uint32)(unsafe.Add(a, uint32(c+48))))
	aL = int64(*(*uint32)(unsafe.Add(a, uint32(c+44))))
	v = 20
	al = *(*int32)(unsafe.Add(a, uint32(c+v)))
	am = *(*int32)(unsafe.Add(a, uint32(c+36)))
	an = *(*int32)(unsafe.Add(a, uint32(c+32)))
	ao = *(*int32)(unsafe.Add(a, uint32(c+28)))
	w = *(*int32)(unsafe.Add(a, uint32(c+24)))
	e = 26
	x = ao + int32(uint32(w)>>(uint(e)%32))
	y = an + int32(uint32(x)>>(uint(e)%32))
	l = am + int32(uint32(y)>>(uint(e)%32))
	z = 5
	A = al + int32(uint32(l)>>(uint(e)%32))*z
	f = 67108863
	B = A & f
	C = B + z
	D = w&f + int32(uint32(A)>>(uint(e)%32))
	E = int32(uint32(C)>>(uint(e)%32)) + D
	F = x & f
	G = int32(uint32(E)>>(uint(e)%32)) + F
	H = y & f
	I = int32(uint32(G)>>(uint(e)%32)) + H
	J = int32(uint32(I)>>(uint(e)%32)) + l&f
	K = J - 67108864
	L = 31
	g = K >> (uint(L) % 32)
	N = int32(uint32(K)>>(uint(L)%32)) - 1
	h = N & f
	O = g&D | h&E
	P = O<<(uint(e)%32) | (h&C | g&B)
	ap = *(*int32)(unsafe.Add(a, uint32(c+40)))
	Q = P + ap
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	R = g&F | h&G
	Z = base.I64_extend_i32_u(base.B2i32(uint32(Q) < uint32(P))) + (aL + base.I64_extend_i32_u(int32(uint32(O)>>6)|R<<(uint(v)%32)))
	*(*uint32)(unsafe.Add(a, uint32(b+u))) = uint32(Z)
	S = g&H | h&I
	aa = 32
	ab = aK + base.I64_extend_i32_u(S<<14|int32(uint32(R)>>12)) + int64(uint64(Z)>>(uint(aa)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+56))) = uint32(ab)
	aM = aJ + base.I64_extend_i32_u((N&J|g&l)<<8|int32(uint32(S)>>18)) + int64(uint64(ab)>>(uint(aa)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+60))) = uint32(aM)
	Fn27483(m, c, 88)
	a = m.M
	T = 0
	aq = m.G0
	d = aq - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 48
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(T)
	i = T
	for {
		ar = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
		as = *(*int32)(unsafe.Add(a, uint32(d)+12))
		U = as + i
		at = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
		au = *(*int32)(unsafe.Add(a, uint32(d)+8))
		V = au + i
		av = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
		aw = ar | (at ^ av)
		*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aw)
		ax = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
		W = 1
		ay = int32(*(*uint8)(unsafe.Add(a, uint32(U+W))))
		az = int32(*(*uint8)(unsafe.Add(a, uint32(V+W))))
		aA = ax | (ay ^ az)
		*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aA)
		X = i + 2
		if X != 16 {
			i = X
			continue
		}
		break
		break
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aB)
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	Y = 1
	aD = aC - Y
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aD)
	aE = int32(*(*uint16)(unsafe.Add(a, _consts[203])))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	aG = int32(uint32(aE)>>2) ^ int32(uint32(aF)>>15)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aG)
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	m.G0 = p
	return aH - Y
}
func Fn27394(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, d, l, e, f, n, g, o, p, h, i, j, q, r, s int32
	var t int32
	var c int64
	b = 0
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k & 67108863
	d = 4
	l = *(*int32)(unsafe.Add(a, uint32(l1+3)))
	*(*int32)(unsafe.Add(a, uint32(l0+d))) = int32(uint32(l)>>2) & 67108611
	e = 8
	f = 6
	n = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	*(*int32)(unsafe.Add(a, uint32(l0+e))) = int32(uint32(n)>>(uint(d)%32)) & 67092735
	g = 12
	o = *(*int32)(unsafe.Add(a, uint32(l1+9)))
	*(*int32)(unsafe.Add(a, uint32(l0+g))) = int32(uint32(o)>>(uint(f)%32)) & 66076671
	p = *(*int32)(unsafe.Add(a, uint32(l1+g)))
	h = 20
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0+h))) = c
	i = 28
	*(*int64)(unsafe.Add(a, uint32(l0+i))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = b
	j = 16
	*(*int32)(unsafe.Add(a, uint32(l0+j))) = int32(uint32(p)>>(uint(e)%32)) & 1048575
	q = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1+i)))
	*(*uint8)(unsafe.Add(a, uint32(l0+80))) = uint8(b)
	*(*int64)(unsafe.Add(a, uint32(l0+56))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+52))) = t
	return b
}
func Fn27705(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, c, d, e int32
	var f, g, h, k int64
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn27713(m, j, 1, b+8)
	a = m.M
	if c != 0 {
		*(*int32)(unsafe.Add(a, _consts[54])) = c
		e = -1
	} else {
		d = 0
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d
		f = *(*int64)(unsafe.Add(a, uint32(b)+8))
		g = 1000000000
		h = base.I64_div_u_s(f, g)
		*(*int64)(unsafe.Add(a, uint32(l1))) = h
		k = f - h*g
		*(*uint32)(unsafe.Add(a, uint32(l1)+8)) = uint32(k)
		e = d
	}
	m.G0 = b + 16
	return e
}
func Fn27789(m *base.Module, l0 int32) int32 {
	d := m.M
	var b, j, k, c, p, q, e, r, f, g, s, t, l, n, u, v int32
	var w, h, i, o, x, y, a int32
	b = 53
	j = *(*int32)(unsafe.Add(d, uint32(l0)+28))
	k = *(*int32)(unsafe.Add(d, uint32(l0)+24))
	c = 7
	p = base.I32_rem_u_s(k+6, c)
	q = base.I32_div_u_s(j-p+c, c)
	e = k - j
	r = base.I32_rem_u_s(e+369, c)
	f = q + base.B2i32(uint32(r) < 3)
	if f != b {
		goto d
	}
	w = base.I32_rem_u_s(e+371, int32(7))
	switch w - 3 {
	case 0:
		goto e
	case 1:
		a = b
		goto a
	default:
	}
b:
	a = 1
a:
	return a
d:
	if f != 0 {
		a = f
		goto a
	}
	g = 52
	s = base.I32_rem_u_s(e+6, int32(7))
	switch s - 4 {
	case 0:
	case 1:
		goto f
	default:
		a = g
		goto a
	}
c:
	return 53
f:
	t = *(*int32)(unsafe.Add(d, uint32(l0)+20))
	l = base.I32_rem_s(t, int32(400))
	if l&3 != 1 {
		a = g
		goto a
	}
	n = (l + 1899) & 65535
	u = base.I32_rem_u_s(n, int32(400))
	v = base.I32_rem_u_s(n, int32(100))
	if v != 0 {
		goto c
	}
	if u != 0 {
		a = g
		goto a
	}
	goto c
e:
	h = *(*int32)(unsafe.Add(d, uint32(l0)+20))
	if 2147481747 < h {
		goto g
	}
	i = h
h:
	if i&3 != 0 {
		goto b
	}
	o = i + 1900
	x = base.I32_rem_s(o, int32(400))
	y = base.I32_rem_s(o, int32(100))
	if y != 0 {
		a = b
		goto a
	}
	if x == 0 {
		a = b
		goto a
	}
	goto b
g:
	i = h - 2000
	goto h
}
