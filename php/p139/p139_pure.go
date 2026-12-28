//go:build !arm64 && !amd64

package p139

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p138"
	"math"
	"unsafe"
)

func Fn156(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, o, G, H, p, I, J, q, K, L, N, O, h, P int32
	var Q, r, d, e, R, s, S, i, j, k, t, c, T, u, v, w int32
	var l, x, y, U, z, A, B, V, W, C, f, g, X, D, Y, n int32
	var Z, aa int32
	_, _, _ = I, N, Z
	E = m.G0
	b = E - 32
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = Fn120(m, 8430211, 13, F, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	H = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if H&64 != 0 {
		goto c
	}
	p = 262
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	I = Fn11292(m, l1, 8793099, 4, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(q)+212))
	if K != 0 {
		goto e
	}
f:
	m.G0 = b + 32
	return
a:
	return
c:
	p = 6
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	L = *(*int32)(unsafe.Add(a, uint32(q)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	N = Fn11292(m, l1, 8808426, 13, b+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(h)+216))
	switch P - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
j:
	Z = Fn11292(m, l1, 8816709, 8, b+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	goto j
h:
	C = *(*int32)(unsafe.Add(a, uint32(h)+60))
	f = Fn27955(m, C)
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
	D = g + 16
	if f != 0 {
		goto k
	}
l:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(f+D))) = uint8(Y)
	n = g
	goto b
g:
	i = *(*int32)(unsafe.Add(a, uint32(h)+56))
	j = base.I32_rem_s(i, int32(60))
	if j != 0 {
		goto m
	}
	k = 7
n:
	t = k - 1
	c = Fn9485(m, t&8+24)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	v = 31
	w = j >> (uint(v) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j ^ w - w
	l = base.I32_div_s(i, int32(3600))
	x = l >> (uint(v) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l ^ x - x
	if i < u {
		goto o
	}
	y = 43
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	U = base.I32_div_s(base.I32_extend16_s(i-l*3600), int32(60))
	z = base.I32_extend16_s(U)
	A = z >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z ^ A - A
	if j != 0 {
		goto q
	}
	B = 8949266
r:
	V = Fn9111(m, c+16, k, B, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	n = c
	goto b
i:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+64))
	r = *(*int32)(unsafe.Add(a, uint32(Q)))
	d = Fn27955(m, r)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	s = e + 16
	if d != 0 {
		goto s
	}
t:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(d+s))) = uint8(S)
	n = e
	goto b
s:
	base.MemoryCopy(m, s, r, d)
	goto t
m:
	k = 10
	goto n
o:
	y = 45
	goto p
q:
	B = 8949278
	goto r
k:
	base.MemoryCopy(m, D, C, f)
	goto l
}
func Fn600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, E, F, e, q, G, b, i, H, I, J, K, L, N, O, P int32
	var r, Q, R, S, s, j, t, T, U, V, k, W, l, u, v, X int32
	var h, Y, Z, n, aa, c, o, ab, ac, ad, ae, af, ag, ah, ai, w int32
	var aj, ak, al, am, p, d, an, x, ao, ap, y, z, aq, ar, as, at int32
	var f, au, av, aw, A, ax, ay, B, az, g, C, aA int32
	D = m.G0
	m.G0 = D - 32
	E = m.G0
	if E < 0 {
		goto i
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	e = l0
	q = F
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[0]))))
	b = e + G
b:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch i - 4 {
	case 0, 1, 165, 166:
	default:
	case 114, 141, 142, 143, 144, 145, 146:
		goto k
	case 115:
		goto l
	case 124, 125, 126, 128:
	case 135, 140:
		goto m
	case 150, 152, 154, 156, 158:
		goto n
	case 163:
		goto o
	}
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if s == 139 {
		goto p
	}
	p = s
	d = b
q:
	switch p&255 - 85 {
	case 0, 1, 9:
		goto r
	default:
	case 42, 46:
		goto s
	case 48:
		goto t
	case 50, 51, 55, 56:
		goto u
	case 52, 53, 57, 58:
		goto v
	}
	if uint32((p-29)&255) < 254 {
		goto a
	}
c:
	A = 120
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	B = ax + (e + ay<<8)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if az == A {
		e = B
		q = A
		goto j
	}
	C = 1
w:
	aA = m.G0
	m.G0 = aA + 32
	return C
i:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = g
	goto w
a:
	g = 0
	goto d
n:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[0]))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	b = R + (b + S)
	goto b
m:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if N != 149 {
		goto f
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	r = O + (b + P<<8)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if Q != 121 {
		goto f
	}
	b = r + 3
	goto b
o:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	b = K + (b + L<<8) + 4
	goto b
l:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	b = I + (b + J<<8)
	goto b
k:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[0]))))
	b = b + H
	goto b
p:
	j = b + 3
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	switch t - 118 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		l = j
		u = t
	}
z:
	v = (u + 111) & 255
	if base.B2i32(uint32(v) < 19)&(int32(base.Ui32(int32(262207))>>(uint(v)%32))&1) != 0 {
		goto a
	}
	X = Fn600(m, l, l1, l2, l3, 1)
	a = m.M
	if X == 0 {
		goto a
	}
	h = l
A:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	n = Y + (h + Z<<8)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aa == 120 {
		h = n
		goto A
	}
	c = n + 3
e:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch o - 4 {
	case 0, 1, 165, 166:
	default:
	case 114, 141, 142, 143, 144, 145, 146:
		goto B
	case 115:
		goto C
	case 124, 125, 126, 128:
	case 135, 140:
		goto D
	case 150, 152, 154, 156, 158:
		goto E
	case 163:
		goto F
	}
g:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	p = am
	d = c
	goto q
h:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	l = k
	u = W
	goto z
y:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	k = U + (j + V<<8)
	goto h
x:
	T = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	k = j + T
	goto h
E:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[0]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	c = ak + (c + al)
	goto e
D:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if ag != 149 {
		goto g
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	w = ah + (c + ai<<8)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aj != 121 {
		goto g
	}
	c = w + 3
	goto e
F:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	c = ae + (c + af<<8) + 4
	goto e
C:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	c = ac + (c + ad<<8)
	goto e
B:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[0]))))
	c = c + ab
	goto e
r:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if at != 12 {
		goto a
	}
	f = 0
	if f < l3 {
		g = f
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if au&l1 != 0 {
		g = f
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if av|l4 != 0 {
		g = f
		goto d
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+105)))
	if aw&128 == 0 {
		goto c
	}
	g = f
	goto d
t:
	as = Fn600(m, d, l1, l2, l3+1, l4)
	a = m.M
	if as != 0 {
		goto c
	}
	goto a
s:
	ar = Fn600(m, d, l1, l2, l3, 1)
	a = m.M
	if ar != 0 {
		goto c
	}
	goto a
v:
	x = 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	y = ao | ap<<8
	if 32 <= uint32(y) {
		goto G
	}
	z = x << (uint(y) % 32)
H:
	aq = Fn600(m, d, z|l1, l2, l3, l4)
	a = m.M
	if aq != 0 {
		goto c
	}
	goto a
u:
	an = Fn600(m, d, l1, l2, l3, l4)
	a = m.M
	if an != 0 {
		goto c
	}
	goto a
G:
	z = x
	goto H
}
func Fn760(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, c, b, u, v, w, k, x, y, l, z, A, n, B, C, D int32
	var E, o, g, F, p, G, H, I, J, K, d, L, N, q, O, P int32
	var h, r, Q, R, e, f, S, s, t, T, U, V int32
	var i int64
	_, _, _, _ = z, B, D, O
	j = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + -12
	v = Fn9560(m, u, 8702431, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
	k = Fn761(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if y&1 != 0 {
		goto f
	}
g:
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if o == 0 {
		goto h
	}
	p = o
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	J = Fn764(m, p, c+-48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if J != 0 {
		goto j
	}
	if d != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
b:
	m.G0 = b - -64
	return
a:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	switch k - 15 {
	case 0:
		goto l
	default:
	case 16:
		goto m
	}
c:
	D = Fn9095(m, 8762997, 21, 1, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
l:
	n = 1
	B = Fn9095(m, 8790845, 25, n, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
m:
	l = 1
	z = Fn9095(m, 8627999, 22, l, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
h:
	g = Fn9493(m, 1, 136)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = 435
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 436
	*(*int32)(unsafe.Add(a, _consts[2])) = g
	p = g
	goto i
j:
	if d == 0 {
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if L&1 == 0 {
		goto d
	}
	Fn9438(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if q != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	O = Fn13278(m, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if h != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, _consts[2])) = 0
	goto o
p:
	r = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if r != 0 {
		goto r
	}
s:
	Fn9438(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto q
r:
	Fn9438(m, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto s
k:
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	f = Fn9485(m, e&-8+24)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	s = f + 16
	if e != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(e+s))) = uint8(t)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if T&1 == t {
		goto b
	}
	Fn9438(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
t:
	base.MemoryCopy(m, s, d, e)
	goto u
}
func Fn816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, Y, l, b, y, z, A, B, t, C, f, Z, D, n, o, p int32
	var aa, ab, E, F, g, ac, ad, u, ae, af, G, ag, H, ah, ai, aj int32
	var ak, al, I, am, an, J, K, L, ao, N, ap, aq, c, ar, q, O int32
	var v, w, r, h, as, P, Q, i, R, S, at, au, T, av, aw, U int32
	var V, ax, W, ay, az, d, aA, s, X, x, aB, j, k int32
	var aC, aD int64
	_ = aj
	e = 0
	Y = m.G0
	l = Y - 16
	m.G0 = l
	if l1 == e {
		k = e
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b == 0 {
		k = e
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if y == 0 {
		goto g
	}
	z = 2
	A = l5 & z
	B = y
	t = 1
	C = e
h:
	f = Fn9145(m, B)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if D == 0 {
		goto i
	}
	n = 0
	o = D
	p = t
j:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+77)))
	if aa != 0 {
		r = o
		h = p
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	if ab != 0 {
		r = o
		h = p
		goto c
	}
	E = o - n
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(E) < uint32(F) {
		goto k
	}
	g = F
l:
	if g != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	u = Fn13291(m, b, A+z)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	switch u + 5 {
	case 0, 5:
		I = p
		goto e
	default:
	case 6:
		goto o
	}
	Fn9147(m, f)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	ag = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if uint32(u-3) < 4294967287 {
		goto p
	}
	H = 2 - u
q:
	ah = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	Fn8924(m, 0, 8, 8577210, l)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	k = G
b:
	m.G0 = l + 16
	return k
f:
	if S == 0 {
		j = i
		goto d
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+77)))
	if at&1 != 0 {
		j = i
		goto d
	}
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	if au != 0 {
		j = i
		goto d
	}
	T = i
r:
	av = Fn13291(m, b, 4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(V) < uint32(U) {
		goto s
	}
	x = T
t:
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	if av|aB == 0 {
		T = x
		goto r
	}
	j = x
d:
	if l4 == 0 {
		k = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = R
	k = j
	goto b
g:
	i = 1
	R = e
	S = l5 & 2
	goto f
u:
	i = h
	R = P
	S = A
	goto f
c:
	Fn9147(m, f)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	P = r + C
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Q != 0 {
		B = Q
		t = h
		C = P
		goto h
	}
	goto u
a:
	return 0
i:
	r = 0
	h = t
	goto c
v:
	r = w
	h = v
	goto c
k:
	g = E
	goto l
m:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, ac, ad+n, g)
	goto n
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	J = n + g - am
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(L) < uint32(K) {
		goto w
	}
	v = I
x:
	w = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if uint32(J) < uint32(w) {
		n = J
		o = w
		p = v
		goto j
	}
	goto v
o:
	aj = Fn13293(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+77)) = uint8(al)
	I = 2
	goto e
p:
	H = 9
	goto q
w:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+64))
	N = K - L
	ap = Fn9495(m, ao, N)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	c = Fn9144(m, l0, ap, N, 1, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if c != q {
		goto y
	}
z:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aC
	v = 2
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	if q != 0 {
		goto A
	}
	O = l3
B:
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = c
	goto z
A:
	O = q
	goto B
s:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+64))
	W = U - V
	ay = Fn9495(m, ax, W)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	d = Fn9144(m, l0, ay, W, 1, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if d != s {
		goto C
	}
D:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aD
	x = 2
	goto t
C:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
	if s != 0 {
		goto E
	}
	X = l3
F:
	*(*int32)(unsafe.Add(a, uint32(X))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = d
	goto D
E:
	X = s
	goto F
}
func Fn1312(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, B, C, k, l, n, D, E, F, h, o, p, q int32
	var G, H, I, r, J, K, s, L, N, i, j, O, c, d, P, Q int32
	var R, f, S, T, g, U, t, u, v, w, V, W, X, e, Y, x int32
	_ = L
	y = m.G0
	b = y - 96
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 92
	B = Fn9560(m, z, 9289602, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = k - 16
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if o == 0 {
		s = h
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p-16)))
	if q == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	J = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if J == h {
		s = r
		goto d
	}
	Fn1201(m, 4, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
a:
	return
f:
	D = *(*int32)(unsafe.Add(a, uint32(k)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	Fn11869(m, 0, 9034556, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 722
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 80
	L = Fn1307(m, b+48, l, h, s)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i != 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	e = X
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Y&64 != 0 {
		goto i
	}
	x = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	goto b
g:
	G = *(*int32)(unsafe.Add(a, uint32(p)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	Fn11869(m, 0, 9034556, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
h:
	j = 0
	O = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(i+O)+16)) = uint8(j)
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if c == j {
		e = j
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(P) <= uint32(d) {
		goto k
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Q&64 != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R != 1 {
		goto e
	}
	f = Fn9490(m, c, 1, d, 24)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = T & -513
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	e = f
	goto c
k:
	e = c
	goto c
e:
	g = Fn9485(m, d&-8+24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(d) < uint32(t) {
		goto l
	}
	u = t
m:
	v = u + 1
	if v != 0 {
		goto n
	}
o:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if V&64 == 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	e = g
	goto c
l:
	u = d
	goto m
n:
	w = 16
	base.MemoryCopy(m, g+w, c+w, v)
	goto o
p:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = W - 1
	goto q
i:
	x = 6
	goto j
}
func Fn1356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, c, b, R, S, T, f, U, q, r, V, W, X, A, g, d int32
	var Y, s, h, B, t, u, v, C, Z, D, i, aa, E, w, j, ab int32
	var ac, ad, ae, af, ag, ah, F, G, H, x, k, ai, I, J, l, K int32
	var L, e, n, N, aj, ak, o, al, am, y, O, P, z, Q, an, ao int32
	var ap int32
	_, _ = W, ag
	p = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(R)
	Fn11252(m, c+-60, p, p, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn11264(m, c+-60)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = l2
h:
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if U != 1 {
		goto f
	}
	if l3 != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if q == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		goto d
	}
	V = Fn27955(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	W = Fn11290(m, c+-60, r, V, c+-16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if A == 0 {
		goto f
	}
	g = A
i:
	d = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if d == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Y == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = *(*int32)(unsafe.Add(a, _consts[7]))
	if s == h {
		goto g
	}
	if s&1 != 0 {
		goto j
	}
	B = s
k:
	if B != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t == h {
		goto l
	}
	if t == 0 {
		goto m
	}
	if h == 0 {
		goto n
	}
	u = t
	v = h
o:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if C != Z {
		goto p
	}
	D = 1
	if C != 0 {
		u = u + D
		v = v + D
		goto o
	}
	i = 1
c:
	if i == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aa != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
g:
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if E == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(E)+40))
	if w == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ab = Fn27955(m, j)
	a = m.M
	ac = Fn27955(m, w)
	a = m.M
	ad = Fn1347(m, l1, j, ab, w, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn27955(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	ag = Fn11290(m, c+-60, j, af, c+-16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if F != 0 {
		g = F
		goto i
	}
f:
	G = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if G != 0 {
		f = G
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	x = 0
	k = Fn9488(m, H, 4, x)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if I == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = 24
	K = I*l - l
	L = base.I32_div_u_s(K, l)
	if uint32(l) <= uint32(K) {
		goto q
	}
	z = J
	Q = x
r:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if an == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(k+Q<<2))) = ao
e:
	Fn11312(m, c+-60)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		m.G0 = b - -64
		return
	}
a:
	return
j:
	B = 0
	goto k
l:
	i = 1
	goto c
m:
	i = 0
	goto c
n:
	i = 0
	goto c
p:
	i = 0
	goto c
q:
	e = J
	n = x
	N = (L + 1) & 536870910
s:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if aj != 0 {
		goto t
	}
	o = n
u:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e+32))))
	if al != 0 {
		goto v
	}
	y = o
w:
	O = e + 48
	P = N - 2
	if P != 0 {
		e = O
		n = y
		N = P
		goto s
	}
	if L&1 != 0 {
		goto e
	}
	z = O
	Q = y
	goto r
t:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(k+n<<2))) = ak
	o = n + 1
	goto u
v:
	am = *(*int32)(unsafe.Add(a, uint32(e+24)))
	*(*int32)(unsafe.Add(a, uint32(k+o<<2))) = am
	y = o + 1
	goto w
}
func Fn1486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, E, f, h, F, o, i, p, G, j, H, q, I, J, b, K int32
	var k, r, l, L, s, n, t, N, c, O, P, Q, R, S, T, u int32
	var d, v, U, V, w, W, x, X, e, Y, Z, y, g, z, aa, ab int32
	var ac, ad, ae, af, A, B, C, ag int32
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch D - 9 {
	case 0, 4:
		f = l1
		goto f
	default:
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = E
f:
	if l3 == 1 {
		goto g
	}
	b = Fn12432(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if b == 0 {
		goto h
	}
	if l3 != 0 {
		goto i
	}
j:
	C = b
k:
	return C
h:
	Fn1200(m, 13, 8551592, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	return 0
g:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if F == 8 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	q = Fn12435(m, f, h+16, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if q != 0 {
		C = q
		goto k
	}
	Fn1200(m, 13, 8551592, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return 0
l:
	o = h - 16
	i = 0
	if o == i {
		j = i
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		j = i
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	j = G
c:
	return j
a:
	return 0
i:
	k = 0
m:
	r = l2 + k<<4
	l = *(*int32)(unsafe.Add(a, uint32(r)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if L == 8 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)+12))
	e = Fn12435(m, f, l+16, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if e != 0 {
		goto o
	}
	Fn1200(m, 13, 8551592, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if y != 0 {
		goto p
	}
q:
	ad = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[ad].(func(*base.Module, int32))(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	return 0
b:
	B = k + 1
	if B != l3 {
		k = B
		goto m
	}
	goto j
o:
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if af == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = A
s:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	goto b
n:
	s = l - 16
	n = 0
	if s == n {
		c = n
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		c = n
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	c = N
e:
	if c == 0 {
		goto t
	}
	P = Fn1487(m, l0, b, c, 0, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if R != 0 {
		goto u
	}
v:
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if T == 11 {
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if W == 0 {
		goto x
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = x
y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	goto b
t:
	Fn1201(m, 11, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
u:
	Fn12449(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto v
w:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u == 0 {
		goto b
	}
	d = u
z:
	v = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Fn12449(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if V == 0 {
		goto A
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = w
B:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if v != 0 {
		d = v
		goto z
	}
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	goto B
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	goto y
p:
	g = y
C:
	z = *(*int32)(unsafe.Add(a, uint32(g)+24))
	Fn12449(m, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if ab == 0 {
		goto D
	}
E:
	if z != 0 {
		g = z
		goto C
	}
	goto q
D:
	Fn12410(m, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto E
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	goto s
}
func Fn1714(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, d, G, H, I, e, J, k, r, K, L, N, O, P, s, Q int32
	var l, g, b, R, t, S, T, U, V, W, n, X, Y, o, Z, aa int32
	var u, v, ab, w, ac, ad, ae, x, af, ag, y, ah, ai, aj, p, ak int32
	var al, q, am, an, ao, j, h, i, ap, z, aq, A, ar, B, C, as int32
	var D, E, at, au, av, F, c, aw int32
	_, _ = af, an
	f = m.G0
	d = f + -64
	m.G0 = d
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = f + -4
	H = Fn9560(m, G, 8389964, f+-16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == -1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+60))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch J - 6 {
	case 0:
		goto i
	default:
	case 3:
		goto j
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if B == 10 {
		goto k
	}
	D = e
	E = B
l:
	switch E&255 - 2 {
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
	case 16:
		goto z
	case 17:
		goto A
	default:
		F = 8710061
	}
B:
	c = F
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	Fn9532(m, 1, 8680510, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
c:
	m.G0 = d - -64
	return
a:
	return
d:
	b = Fn1717(m, 16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if b == 0 {
		goto C
	}
	T = Fn1762(m, b, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == -1 {
		goto D
	}
	if l != 0 {
		goto E
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+104))
	x = 0
	af = Fn9248(m, g, x, x)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	y = Fn1763(m, b, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if y == 0 {
		goto F
	}
G:
	an = Fn9248(m, g, ae, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	j = y
H:
	if j != 0 {
		goto I
	}
	A = 2
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	Fn1761(m, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto c
j:
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	s = Fn11504(m, e, 8701267, O, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
	l = 0
	g = s
	goto d
i:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if r == 0 {
		goto K
	}
	L = Fn27955(m, k+16)
	a = m.M
	if L == r {
		goto L
	}
	Fn9532(m, 1, 8540414, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
K:
	Fn9538(m, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
L:
	l = k
	g = 0
	goto d
C:
	t = 0
	Fn8924(m, t, 2, 8801344, t)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
D:
	if b == 0 {
		goto M
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if V&1 == 0 {
		goto N
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+36))
	n = W
e:
	if b == 0 {
		goto O
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if X&1 == 0 {
		goto P
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = Y
f:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	Fn8924(m, 0, 2, 8561717, f+-48)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn1761(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
M:
	n = 28
	goto e
N:
	n = 0
	goto e
O:
	o = 8684992
	goto f
P:
	o = 0
	goto f
E:
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	if u == 0 {
		goto Q
	}
	w = u
R:
	ac = Fn1712(m, b, l, w)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	j = ac
	goto H
Q:
	v = Fn9266(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = v
	w = v
	goto R
F:
	if b == 0 {
		goto S
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if ai&1 == 0 {
		goto T
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	p = aj
g:
	if b == 0 {
		goto U
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if ak&1 == 0 {
		goto V
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = al
h:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = p
	Fn8924(m, 0, 2, 8561717, f+-32)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto G
S:
	p = 28
	goto g
T:
	p = 0
	goto g
U:
	q = 8684992
	goto h
V:
	q = 0
	goto h
I:
	h = Fn27955(m, j)
	a = m.M
	i = Fn9485(m, h&-8+24)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	z = i + 16
	if h != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(h+z))) = uint8(aq)
	A = 262
	goto J
W:
	base.MemoryCopy(m, z, j, h)
	goto X
z:
	F = 8704188
	goto B
n:
	c = 8779819
	goto b
m:
	c = 8799752
	goto b
u:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	c = 8493834
	goto b
y:
	c = 8894789
	goto b
x:
	c = 8890053
	goto b
r:
	c = 8414624
	goto b
w:
	c = 8837936
	goto b
v:
	c = 8838188
	goto b
t:
	c = 8868385
	goto b
q:
	c = 8757634
	goto b
p:
	c = 8493975
	goto b
o:
	c = 8459706
	goto b
s:
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+16))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	c = av + 16
	goto b
k:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	D = C + 8
	E = as
	goto l
}
func Fn2204(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var dx, at, dd, de, u, df, v, dg, dh, dy, au, d, ce, cf, cg, ch int32
	var di, w, bh, av, k, aw, ci, bi, ax, o, ay, bj, az, aA, cj, ck int32
	var cl, cm, aB, aC, aD, aE, cn, co, cp, cq, aF, aG, aH, aI, cr, cs int32
	var ct, aJ, x, y, e, z, bk, A, p, B, bl, C, D, E, F, G int32
	var H, I, J, K, L, aK, cu, cv, dj, f, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, cw, dk, b, cx, cy, cz, cA, dl int32
	var N, bA, aL, l, aM, cB, bB, aN, q, aO, bC, aP, aQ, cC, cD, cE int32
	var cF, aR, aS, aT, aU, cG, cH, cI, cJ, aV, aW, aX, aY, cK, cL, cM int32
	var aZ, O, P, g, Q, bD, R, r, S, bE, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, a0, cN, cO, dm, h, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, cP, dn, do, dp, cQ, dq, c, dr, cR int32
	var dz, bT, cS, cT, cU, cV, cW, ds, ad, bU, a1, n, a2, cX, bV, a3 int32
	var s, a4, bW, a5, a6, cY, cZ, c0, c1, a7, a8, a9, ba, c2, c3, c4 int32
	var c5, bb, bc, bd, be, c6, c7, c8, bf, ae, af, i, ag, bX, ah, t int32
	var ai, bY, aj, ak, al, am, an, ao, ap, aq, ar, as, bg, c9, da, dt int32
	var j, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, db int32
	var du, dc, dv, dw, dA, dB, cd, dC, dD, dE, dF, dG, dH, dI, dJ, dK int32
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT int32
	var dU int64
	dx = m.G0
	at = dx - 16
	m.G0 = at
	dU = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	dd = 56
	de = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = int32(uint32(de)>>3) & 63
	if uint32(u) < uint32(dd) {
		df = dd
	} else {
		df = 120
	}
	v = df - u
	dg = v << 3
	dh = dg + de
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = dh
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = dy + int32(uint32(v)>>29) + base.B2i32(uint32(dh) < uint32(dg))
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = dU
	au = 64 - u
	if uint32(au) <= uint32(v) {
		d = l1 + 24
		if au != 0 {
			base.MemoryCopy(m, d+u, int32(20764880), au)
		} else {
		}
		ce = *(*int32)(unsafe.Add(a, uint32(d)+12))
		cf = *(*int32)(unsafe.Add(a, uint32(d)+4))
		cg = *(*int32)(unsafe.Add(a, uint32(d)+8))
		ch = *(*int32)(unsafe.Add(a, uint32(d)))
		di = *(*int32)(unsafe.Add(a, uint32(l1)))
		w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		bh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		k = 3
		aw = base.I32_rotl(ch+di+(w&(bh^av)^bh), k)
		ci = *(*int32)(unsafe.Add(a, uint32(d)+16))
		bi = 7
		ax = base.I32_rotl(bh+cf+(aw&(w^av)^av), bi)
		o = 11
		ay = base.I32_rotl(av+cg+(ax&(aw^w)^w), o)
		bj = 19
		az = base.I32_rotl(w+ce+(ay&(aw^ax)^aw), bj)
		aA = base.I32_rotl(aw+ci+(az&(ax^ay)^ax), k)
		cj = *(*int32)(unsafe.Add(a, uint32(d)+32))
		ck = *(*int32)(unsafe.Add(a, uint32(d)+28))
		cl = *(*int32)(unsafe.Add(a, uint32(d)+24))
		cm = *(*int32)(unsafe.Add(a, uint32(d)+20))
		aB = base.I32_rotl(ax+cm+(aA&(az^ay)^ay), bi)
		aC = base.I32_rotl(ay+cl+(aB&(az^aA)^az), o)
		aD = base.I32_rotl(az+ck+(aC&(aB^aA)^aA), bj)
		aE = base.I32_rotl(aA+cj+(aD&(aC^aB)^aB), k)
		cn = *(*int32)(unsafe.Add(a, uint32(d)+48))
		co = *(*int32)(unsafe.Add(a, uint32(d)+44))
		cp = *(*int32)(unsafe.Add(a, uint32(d)+40))
		cq = *(*int32)(unsafe.Add(a, uint32(d)+36))
		aF = base.I32_rotl(aB+cq+(aE&(aC^aD)^aC), bi)
		aG = base.I32_rotl(aC+cp+(aF&(aD^aE)^aD), o)
		aH = base.I32_rotl(aD+co+(aG&(aF^aE)^aE), bj)
		aI = base.I32_rotl(aE+cn+(aH&(aF^aG)^aF), k)
		cr = *(*int32)(unsafe.Add(a, uint32(d)+60))
		cs = *(*int32)(unsafe.Add(a, uint32(d)+56))
		ct = *(*int32)(unsafe.Add(a, uint32(d)+52))
		aJ = base.I32_rotl(aF+ct+(aI&(aG^aH)^aG), bi)
		x = base.I32_rotl(aG+cs+(aJ&(aH^aI)^aH), o)
		y = base.I32_rotl(aH+cr+(x&(aI^aJ)^aI), bj)
		e = 1518500249
		z = base.I32_rotl(ch+aI+(y&(x|aJ)|x&aJ)+e, k)
		bk = 5
		A = base.I32_rotl(aJ+ci+(z&(x|y)|x&y)+e, bk)
		p = 9
		B = base.I32_rotl(x+cj+(A&(y|z)|y&z)+e, p)
		bl = 13
		C = base.I32_rotl(y+cn+(B&(A|z)|A&z)+e, bl)
		D = base.I32_rotl(cf+z+(C&(A|B)|A&B)+e, k)
		E = base.I32_rotl(A+cm+(D&(B|C)|B&C)+e, bk)
		F = base.I32_rotl(B+cq+(E&(C|D)|C&D)+e, p)
		G = base.I32_rotl(C+ct+(F&(E|D)|E&D)+e, bl)
		H = base.I32_rotl(cg+D+(G&(E|F)|E&F)+e, k)
		I = base.I32_rotl(E+cl+(H&(F|G)|F&G)+e, bk)
		J = base.I32_rotl(F+cp+(I&(G|H)|G&H)+e, p)
		K = base.I32_rotl(G+cs+(J&(I|H)|I&H)+e, bl)
		L = base.I32_rotl(ce+H+(K&(I|J)|I&J)+e, k)
		aK = base.I32_rotl(I+ck+(L&(J|K)|J&K)+e, bk)
		cu = base.I32_rotl(J+co+(aK&(K|L)|K&L)+e, p)
		cv = base.I32_rotl(K+cr+(cu&(aK|L)|aK&L)+e, bl)
		dj = cv ^ cu
		f = 1859775393
		bm = base.I32_rotl(ch+L+(dj^aK)+f, k)
		bn = base.I32_rotl(aK+cj+(bm^dj)+f, p)
		bo = base.I32_rotl(cu+ci+(bn^(bm^cv))+f, o)
		bp = 15
		bq = base.I32_rotl(cv+cn+(bn^bm^bo)+f, bp)
		br = base.I32_rotl(cg+bm+(bo^bn^bq)+f, k)
		bs = base.I32_rotl(bn+cp+(bq^bo^br)+f, p)
		bt = base.I32_rotl(bo+cl+(bs^(bq^br))+f, o)
		bu = base.I32_rotl(bq+cs+(bs^br^bt)+f, bp)
		bv = base.I32_rotl(cf+br+(bt^bs^bu)+f, k)
		bw = base.I32_rotl(bs+cq+(bu^bt^bv)+f, p)
		bx = base.I32_rotl(bt+cm+(bw^(bu^bv))+f, o)
		by = base.I32_rotl(bu+ct+(bw^bv^bx)+f, bp)
		bz = base.I32_rotl(ce+bv+(bx^bw^by)+f, k)
		*(*int32)(unsafe.Add(a, uint32(l1))) = bz + di
		cw = base.I32_rotl(bw+co+(by^bx^bz)+f, p)
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bh + cw
		dk = base.I32_rotl(bx+ck+(by^bz^cw)+f, o)
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = av + dk
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = w + base.I32_rotl(by+cr+(cw^bz^dk)+f, bp)
		if uint32(u^127) < uint32(v) {
			b = au
			for {
				cx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
				cy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
				cz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
				cA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
				dl = *(*int32)(unsafe.Add(a, uint32(l1)))
				N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				bA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
				aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				l = 3
				aM = base.I32_rotl(cA+dl+(N&(bA^aL)^bA), l)
				cB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
				bB = 7
				aN = base.I32_rotl(bA+cy+(aM&(N^aL)^aL), bB)
				q = 11
				aO = base.I32_rotl(aL+cz+(aN&(aM^N)^N), q)
				bC = 19
				aP = base.I32_rotl(N+cx+(aO&(aM^aN)^aM), bC)
				aQ = base.I32_rotl(aM+cB+(aP&(aN^aO)^aN), l)
				cC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
				cD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
				cE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
				cF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
				aR = base.I32_rotl(aN+cF+(aQ&(aP^aO)^aO), bB)
				aS = base.I32_rotl(aO+cE+(aR&(aP^aQ)^aP), q)
				aT = base.I32_rotl(aP+cD+(aS&(aR^aQ)^aQ), bC)
				aU = base.I32_rotl(aQ+cC+(aT&(aS^aR)^aR), l)
				cG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
				cH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
				cI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
				cJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
				aV = base.I32_rotl(aR+cJ+(aU&(aS^aT)^aS), bB)
				aW = base.I32_rotl(aS+cI+(aV&(aT^aU)^aT), q)
				aX = base.I32_rotl(aT+cH+(aW&(aV^aU)^aU), bC)
				aY = base.I32_rotl(aU+cG+(aX&(aV^aW)^aV), l)
				cK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
				cL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
				cM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
				aZ = base.I32_rotl(aV+cM+(aY&(aW^aX)^aW), bB)
				O = base.I32_rotl(aW+cL+(aZ&(aX^aY)^aX), q)
				P = base.I32_rotl(aX+cK+(O&(aY^aZ)^aY), bC)
				g = 1518500249
				Q = base.I32_rotl(cA+aY+(P&(O|aZ)|O&aZ)+g, l)
				bD = 5
				R = base.I32_rotl(aZ+cB+(Q&(O|P)|O&P)+g, bD)
				r = 9
				S = base.I32_rotl(O+cC+(R&(P|Q)|P&Q)+g, r)
				bE = 13
				T = base.I32_rotl(P+cG+(S&(R|Q)|R&Q)+g, bE)
				U = base.I32_rotl(cy+Q+(T&(R|S)|R&S)+g, l)
				V = base.I32_rotl(R+cF+(U&(S|T)|S&T)+g, bD)
				W = base.I32_rotl(S+cJ+(V&(T|U)|T&U)+g, r)
				X = base.I32_rotl(T+cM+(W&(V|U)|V&U)+g, bE)
				Y = base.I32_rotl(cz+U+(X&(V|W)|V&W)+g, l)
				Z = base.I32_rotl(V+cE+(Y&(W|X)|W&X)+g, bD)
				aa = base.I32_rotl(W+cI+(Z&(X|Y)|X&Y)+g, r)
				ab = base.I32_rotl(X+cL+(aa&(Z|Y)|Z&Y)+g, bE)
				ac = base.I32_rotl(cx+Y+(ab&(Z|aa)|Z&aa)+g, l)
				a0 = base.I32_rotl(Z+cD+(ac&(aa|ab)|aa&ab)+g, bD)
				cN = base.I32_rotl(aa+cH+(a0&(ab|ac)|ab&ac)+g, r)
				cO = base.I32_rotl(ab+cK+(cN&(a0|ac)|a0&ac)+g, bE)
				dm = cO ^ cN
				h = 1859775393
				bF = base.I32_rotl(cA+ac+(dm^a0)+h, l)
				bG = base.I32_rotl(a0+cC+(bF^dm)+h, r)
				bH = base.I32_rotl(cN+cB+(bG^(bF^cO))+h, q)
				bI = 15
				bJ = base.I32_rotl(cO+cG+(bG^bF^bH)+h, bI)
				bK = base.I32_rotl(cz+bF+(bH^bG^bJ)+h, l)
				bL = base.I32_rotl(bG+cI+(bJ^bH^bK)+h, r)
				bM = base.I32_rotl(bH+cE+(bL^(bJ^bK))+h, q)
				bN = base.I32_rotl(bJ+cL+(bL^bK^bM)+h, bI)
				bO = base.I32_rotl(cy+bK+(bM^bL^bN)+h, l)
				bP = base.I32_rotl(bL+cJ+(bN^bM^bO)+h, r)
				bQ = base.I32_rotl(bM+cF+(bP^(bN^bO))+h, q)
				bR = base.I32_rotl(bN+cM+(bP^bO^bQ)+h, bI)
				bS = base.I32_rotl(cx+bO+(bQ^bP^bR)+h, l)
				*(*int32)(unsafe.Add(a, uint32(l1))) = bS + dl
				cP = base.I32_rotl(bP+cH+(bR^bQ^bS)+h, r)
				*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bA + cP
				dn = base.I32_rotl(bQ+cD+(bR^bS^cP)+h, q)
				*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aL + dn
				*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N + base.I32_rotl(bR+cK+(cP^bS^dn)+h, bI)
				do = b - -64
				if uint32(b+127) < uint32(v) {
					b = do
					continue
				}
				break
				break
			}
			dp = do
		} else {
			dp = au
		}
		cQ = dp
		dq = 0
	} else {
		cQ = 0
		dq = u
	}
	c = l1 + 24
	dr = v - cQ
	if dr != 0 {
		base.MemoryCopy(m, dq+c, cQ+20764880, dr)
	} else {
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = cR - -64
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = dz + base.B2i32(4294967231 < uint32(cR))
	bT = int32(uint32(cR)>>3) & 63
	if 56 <= uint32(bT) {
		cS = 64 - bT
		if cS != 0 {
			base.MemoryCopy(m, bT+c, at+8, cS)
		} else {
		}
		cT = *(*int32)(unsafe.Add(a, uint32(c)+12))
		cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
		cV = *(*int32)(unsafe.Add(a, uint32(c)+8))
		cW = *(*int32)(unsafe.Add(a, uint32(c)))
		ds = *(*int32)(unsafe.Add(a, uint32(l1)))
		ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		bU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		n = 3
		a2 = base.I32_rotl(cW+ds+(ad&(bU^a1)^bU), n)
		cX = *(*int32)(unsafe.Add(a, uint32(c)+16))
		bV = 7
		a3 = base.I32_rotl(bU+cU+(a2&(ad^a1)^a1), bV)
		s = 11
		a4 = base.I32_rotl(a1+cV+(a3&(a2^ad)^ad), s)
		bW = 19
		a5 = base.I32_rotl(ad+cT+(a4&(a2^a3)^a2), bW)
		a6 = base.I32_rotl(a2+cX+(a5&(a3^a4)^a3), n)
		cY = *(*int32)(unsafe.Add(a, uint32(c)+32))
		cZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
		c0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
		c1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
		a7 = base.I32_rotl(a3+c1+(a6&(a5^a4)^a4), bV)
		a8 = base.I32_rotl(a4+c0+(a7&(a5^a6)^a5), s)
		a9 = base.I32_rotl(a5+cZ+(a8&(a7^a6)^a6), bW)
		ba = base.I32_rotl(a6+cY+(a9&(a8^a7)^a7), n)
		c2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
		c3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
		c4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
		c5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
		bb = base.I32_rotl(a7+c5+(ba&(a8^a9)^a8), bV)
		bc = base.I32_rotl(a8+c4+(bb&(a9^ba)^a9), s)
		bd = base.I32_rotl(a9+c3+(bc&(bb^ba)^ba), bW)
		be = base.I32_rotl(ba+c2+(bd&(bb^bc)^bb), n)
		c6 = *(*int32)(unsafe.Add(a, uint32(c)+60))
		c7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
		c8 = *(*int32)(unsafe.Add(a, uint32(c)+52))
		bf = base.I32_rotl(bb+c8+(be&(bc^bd)^bc), bV)
		ae = base.I32_rotl(bc+c7+(bf&(bd^be)^bd), s)
		af = base.I32_rotl(bd+c6+(ae&(be^bf)^be), bW)
		i = 1518500249
		ag = base.I32_rotl(cW+be+(af&(ae|bf)|ae&bf)+i, n)
		bX = 5
		ah = base.I32_rotl(bf+cX+(ag&(ae|af)|ae&af)+i, bX)
		t = 9
		ai = base.I32_rotl(ae+cY+(ah&(af|ag)|af&ag)+i, t)
		bY = 13
		aj = base.I32_rotl(af+c2+(ai&(ah|ag)|ah&ag)+i, bY)
		ak = base.I32_rotl(cU+ag+(aj&(ah|ai)|ah&ai)+i, n)
		al = base.I32_rotl(ah+c1+(ak&(ai|aj)|ai&aj)+i, bX)
		am = base.I32_rotl(ai+c5+(al&(aj|ak)|aj&ak)+i, t)
		an = base.I32_rotl(aj+c8+(am&(al|ak)|al&ak)+i, bY)
		ao = base.I32_rotl(cV+ak+(an&(al|am)|al&am)+i, n)
		ap = base.I32_rotl(al+c0+(ao&(am|an)|am&an)+i, bX)
		aq = base.I32_rotl(am+c4+(ap&(an|ao)|an&ao)+i, t)
		ar = base.I32_rotl(an+c7+(aq&(ap|ao)|ap&ao)+i, bY)
		as = base.I32_rotl(cT+ao+(ar&(ap|aq)|ap&aq)+i, n)
		bg = base.I32_rotl(ap+cZ+(as&(aq|ar)|aq&ar)+i, bX)
		c9 = base.I32_rotl(aq+c3+(bg&(ar|as)|ar&as)+i, t)
		da = base.I32_rotl(ar+c6+(c9&(bg|as)|bg&as)+i, bY)
		dt = da ^ c9
		j = 1859775393
		bZ = base.I32_rotl(cW+as+(dt^bg)+j, n)
		b0 = base.I32_rotl(bg+cY+(bZ^dt)+j, t)
		b1 = base.I32_rotl(c9+cX+(b0^(bZ^da))+j, s)
		b2 = 15
		b3 = base.I32_rotl(da+c2+(b0^bZ^b1)+j, b2)
		b4 = base.I32_rotl(cV+bZ+(b1^b0^b3)+j, n)
		b5 = base.I32_rotl(b0+c4+(b3^b1^b4)+j, t)
		b6 = base.I32_rotl(b1+c0+(b5^(b3^b4))+j, s)
		b7 = base.I32_rotl(b3+c7+(b5^b4^b6)+j, b2)
		b8 = base.I32_rotl(cU+b4+(b6^b5^b7)+j, n)
		b9 = base.I32_rotl(b5+c5+(b7^b6^b8)+j, t)
		ca = base.I32_rotl(b6+c1+(b9^(b7^b8))+j, s)
		cb = base.I32_rotl(b7+c8+(b9^b8^ca)+j, b2)
		cc = base.I32_rotl(cT+b8+(ca^b9^cb)+j, n)
		*(*int32)(unsafe.Add(a, uint32(l1))) = cc + ds
		db = base.I32_rotl(b9+c3+(cb^ca^cc)+j, t)
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bU + db
		du = base.I32_rotl(ca+cZ+(cb^cc^db)+j, s)
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a1 + du
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ad + base.I32_rotl(cb+c6+(db^cc^du)+j, b2)
		dc = cS
		dv = 0
	} else {
		dc = 0
		dv = bT
	}
	dw = 8 - dc
	if dw != 0 {
		base.MemoryCopy(m, dv+c, at+8+dc, dw)
	} else {
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(dA)
	dB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cd = 8
	dC = int32(uint32(dB) >> (uint(cd) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(dC)
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(dD)
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(dE)
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(dF)
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dH = int32(uint32(dG) >> (uint(cd) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(dH)
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(dI)
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(dJ)
	dK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(dK)
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dM = int32(uint32(dL) >> (uint(cd) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(dM)
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(dN)
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(dO)
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(dP)
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dR = int32(uint32(dQ) >> (uint(cd) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(dR)
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(dS)
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(dT)
	base.MemoryFill(m, l1, int32(0), int32(88))
	m.G0 = at + 16
	return
}
func Fn2220(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, n, s, t, u, v, w, o, x, y, z, A, p, B, e, C int64
	var D, E, F, G, H, I, b, f, g, h, i, j, k, l, c int64
	var N, J, d, O, K, q, L int32
	r = 0
	N = m.G0
	J = 16
	d = N - J
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(d))) = r
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	K = l1 + J
	t = *(*int64)(unsafe.Add(a, uint32(K)+8))
	q = base.I32_wrap_i64(t) & 15
	if q != 0 {
		L = q << 3
		u = *(*int64)(unsafe.Add(a, uint32(K)))
		if 9 <= uint32(q) {
			v = int64(uint64(t) >> (uint(base.I64_extend_i32_u(128-L)) % 64))
			w = (int64(uint64(v*5545529020109919103)>>31)|v*5659660229084708864)*-8663945395140668459 ^ n
			o = u
		} else {
			w = n
			o = int64(uint64(u) >> (uint(base.I64_extend_i32_u(64-L)) % 64))
		}
		x = w
		y = (o*-8601547726154366976|int64(uint64(o*-8663945395140668459)>>33))*5545529020109919103 ^ s
	} else {
		x = n
		y = s
	}
	z = base.I64_extend_i32_u(O)
	A = x ^ z
	p = y ^ z + A
	B = p + A
	e = 33
	C = -49064778989728563
	D = (int64(uint64(B)>>(uint(e)%64)) ^ B) * C
	E = -4265267296055464877
	F = (int64(uint64(D)>>(uint(e)%64)) ^ D) * E
	G = int64(uint64(F)>>(uint(e)%64)) ^ F
	H = (int64(uint64(p)>>(uint(e)%64)) ^ p) * C
	I = (int64(uint64(H)>>(uint(e)%64)) ^ H) * E
	b = G + (int64(uint64(I)>>(uint(e)%64)) ^ I)
	*(*int64)(unsafe.Add(a, uint32(d))) = b
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = G + b
	f = 56
	g = 65280
	h = 40
	i = 16711680
	j = 24
	k = 4278190080
	l = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = b<<(uint(f)%64) | b&g<<(uint(h)%64) | (b&i<<(uint(j)%64) | b&k<<(uint(l)%64)) | (int64(uint64(b)>>(uint(l)%64))&k | int64(uint64(b)>>(uint(j)%64))&i | (int64(uint64(b)>>(uint(h)%64))&g | int64(uint64(b)>>(uint(f)%64))))
	c = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c<<(uint(f)%64) | c&g<<(uint(h)%64) | (c&i<<(uint(j)%64) | c&k<<(uint(l)%64)) | (int64(uint64(c)>>(uint(l)%64))&k | int64(uint64(c)>>(uint(j)%64))&i | (int64(uint64(c)>>(uint(h)%64))&g | int64(uint64(c)>>(uint(f)%64))))
	m.G0 = d + 16
	return
}
func Fn2312(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, b, u, Q, d, R, e, c, S, k, f, T, v, U, l, n int32
	var w, x, y, g, z, h, A, V, i, B, W, X, o, Y, Z, aa int32
	var ab, C, D, E, F, ac, ad, p, ae, af, ag, ah, q, ai, aj, ak int32
	var al, G, am, H, an, ao, I, r, s, J, K, j, ap, aq, ar, as int32
	var at, au, t, L, N, O int32
	P = m.G0
	b = P - 1040
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = -1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u&-2 != 2 {
		goto g
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[28]))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S == 8 {
		goto h
	}
	p = c
i:
	if p == 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn9525(m, 3, 1, af+16, 0, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.G0 = b + 1040
	return
g:
	Fn9524(m, 2, 3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto b
	}
a:
	return
e:
	ah = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if u == 2 {
		goto c
	}
	q = l0 + 80
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ai == 4 {
		goto k
	}
	ak = Fn9548(m, q, b+1036, 3)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto c
	}
	G = 0
	Fn9525(m, 9, 3, G, G, q)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
h:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		i = k
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if f == c {
		i = k
		goto f
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if T&1 != 0 {
		goto l
	}
	y = f
m:
	g = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = base.B2i32(g == c)
	if g == c {
		h = z
		goto d
	}
	if g != 0 {
		y = g
		goto m
	}
	h = z
d:
	A = h
n:
	if A == 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	i = V
f:
	B = l0 - -64
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if W == 9 {
		goto p
	}
q:
	C = *(*int32)(unsafe.Add(a, _consts[29]))
	if C != 0 {
		goto r
	}
	D = 9
s:
	E = 0
	if C != 0 {
		goto t
	}
	F = 14
u:
	Fn9525(m, D, 2, E, F, B)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
o:
	ad = *(*int32)(unsafe.Add(a, _consts[28]))
	p = ad
	goto i
l:
	v = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if v == 0 {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+288))
	l = U
	n = v - 1
w:
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	x = base.B2i32(w == c)
	if w == c {
		h = x
		goto d
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto w
	}
	h = x
	goto d
v:
	A = 0
	goto n
p:
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	o = *(*int32)(unsafe.Add(a, uint32(B)))
	Y = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if X == Y {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if Z == aa {
		goto e
	}
	Fn9532(m, 2, 8868169, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto q
r:
	D = 1
	goto s
t:
	F = E
	goto u
j:
	Fn9525(m, 9, 1, 0, 18, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
c:
	H = i - 12
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	if an == 0 {
		goto x
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+1036))
	if I == 0 {
		goto y
	}
	r = I
	s = 0
z:
	J = 1024
	if uint32(J) <= uint32(r) {
		goto A
	}
	K = r
B:
	j = Fn9235(m, ah, b, K)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if j <= 0 {
		goto C
	}
	aq = *(*int32)(unsafe.Add(a, uint32(H)))
	ar = *(*int32)(unsafe.Add(a, uint32(i-16)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	m.T0[as].(func(*base.Module, int32, int32, int32))(m, aq, b, j)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+1036))
	t = au - j
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = t
	L = s + j
	if t != 0 {
		r = t
		s = L
		goto z
	}
	N = L
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	O = N
E:
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	goto b
k:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = aj
	goto c
x:
	Fn9532(m, 1, 8435162, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
y:
	N = 0
	goto D
A:
	K = J
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	O = s
	goto E
}
func Fn2441(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var N, b, O, c, s, f, P, Q, n, R, S, T, U, t, u, V int32
	var W, X, Y, Z, aa, ab, ac, g, d, ad, v, ae, o, p, w, x int32
	var y, h, z, i, A, af, ag, ah, B, j, e, ai, C, aj, q, r int32
	var D, E, F, k, G, l, H, ak, I, J, al, am, K, an, ao, ap int32
	var aq int32
	var ar, as, at, au, L float64
	_, _ = V, ag
	N = m.G0
	b = N - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9221120237041090560
	if l1 != 0 {
		goto f
	}
g:
	c = l0
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if s != 10 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	c = ap + 8
	goto h
e:
	m.G0 = b + 32
	return L
f:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < O {
		L = math.Float64frombits(uint64(0x7ff8000000000000))
		goto e
	}
	goto g
a:
	au = *(*float64)(unsafe.Add(a, uint32(b)+24))
	L = au
	goto e
j:
	Fn2377(m, l1, 1, 8792928)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto a
i:
	switch s - 4 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	case 4:
		goto n
	}
	goto j
n:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	d = *(*int32)(unsafe.Add(a, _consts[30]))
	if g != d {
		goto o
	}
p:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = Fn2440(m, af, b+24, 0, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	goto a
l:
	as = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = base.F64_mul(as, float64(1000))
	goto a
k:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = base.F64_mul(base.F64_convert_i32_s(ab), float64(1000))
	goto a
m:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	P = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if P <= 57 {
		goto q
	}
	t = f
r:
	u = 16
	*(*int32)(unsafe.Add(a, uint32(b))) = t + u
	V = Fn11843(m, b+u, 0, 8793026, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn2377(m, l1, 1, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9438(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto a
q:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n = 0
	R = Fn11629(m, f+16, Q, b+20, b+24, n, n, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	switch R - 4 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	t = U
	goto r
s:
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = base.F64_mul(base.F64_convert_i32_s(T), float64(1000))
	goto a
t:
	ar = *(*float64)(unsafe.Add(a, uint32(b)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = base.F64_mul(ar, float64(1000))
	goto a
b:
	return float64(0)
u:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(B)+16))
	e = *(*int32)(unsafe.Add(a, _consts[31]))
	if j != e {
		goto v
	}
	I = B
w:
	J = *(*int32)(unsafe.Add(a, uint32(I-8)))
	if J == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	at = Fn22818(m, J, b+20)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = at
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if K <= 0 {
		goto a
	}
	Fn2377(m, l1, K, 8923303)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto a
o:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ad&1 != 0 {
		goto y
	}
	y = g
z:
	h = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = base.B2i32(h == d)
	if h == d {
		i = z
		goto c
	}
	if h != 0 {
		y = h
		goto z
	}
	i = z
c:
	A = i
A:
	if A == 0 {
		goto u
	}
	goto p
y:
	v = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if v == 0 {
		goto B
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+288))
	o = ae
	p = v - 1
C:
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	x = base.B2i32(w == d)
	if w == d {
		i = x
		goto c
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto C
	}
	i = x
	goto c
B:
	A = 0
	goto A
D:
	Fn2377(m, l1, 1, 9239000)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto a
v:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ai&1 != 0 {
		goto E
	}
	F = j
F:
	k = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.B2i32(k == e)
	if k == e {
		l = G
		goto d
	}
	if k != 0 {
		F = k
		goto F
	}
	l = G
d:
	H = l
G:
	if H == 0 {
		goto D
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	I = ak
	goto w
E:
	C = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if C == 0 {
		goto H
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)+288))
	q = aj
	r = C - 1
I:
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	E = base.B2i32(D == e)
	if D == e {
		l = E
		goto d
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto I
	}
	l = E
	goto d
H:
	H = 0
	goto G
x:
	Fn2377(m, l1, 1, 8905048)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn2695(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, x, b, y, f, p, z, A, q, B, C, D, E, F, G, H int32
	var r, I, s, J, d, t, K, u, L, N, O, e, k, P, l, c int32
	var n, Q, h, R, S, T, U, V, g, i, v, W, X, Y, Z, aa int32
	var ab, ac, o, w, ad, ae, af, ag int32
	_ = ab
	j = 0
	x = m.G0
	b = x - 48
	m.G0 = b
	Fn2371(m, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	p = 16
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	if z == 8 {
		goto h
	}
	q = f
i:
	B = Fn9561(m, A, q, 8701594, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	switch D - 4 {
	case 0, 4, 12, 28, 44:
		goto j
	default:
	}
	Fn9533(m, 2, 8693718, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
h:
	q = l0 + p
	goto i
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn2363(m, b+32, b+28, F, G, b+24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 0 < r {
		goto k
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	K = *(*int32)(unsafe.Add(a, uint32(b)+40))
	u = Fn2694(m, K, b+24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if N <= 0 {
		goto l
	}
	w = 1
m:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9438(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 0 < af {
		goto n
	}
	if w == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	*(*int32)(unsafe.Add(a, _consts[32])) = r
	Fn2372(m, 0, 9224394)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if s != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	Fn9438(m, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto q
l:
	O = m.G0
	e = O - 80
	m.G0 = e
	k = b + 24
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < P {
		o = j
		goto d
	}
	if -1 <= d {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	o = j
d:
	m.G0 = e + 80
	w = base.B2i32(o == 0)
	goto m
t:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	c = e + 16
	n = int32(uint32(d) >> 31)
	Q = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	h = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if h == 0 {
		goto u
	}
	if d < -1 {
		goto c
	}
	if base.B2i32(n == 0)&base.B2i32(d == -1) != 0 {
		goto c
	}
	if n == 0 {
		goto e
	}
	if d == -1 {
		goto e
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(h+d<<1))))
	if S != 0 {
		goto c
	}
	g = d
	i = 8
f:
	if g <= 1023 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	v = i | -32
w:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g + base.B2i32(n != 0)
g:
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = W
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+44))
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, u, c, k)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn26647(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	o = Z
	goto d
r:
	l = 0
	if base.B2i32(t == l)&base.B2i32(d != l) == l {
		goto t
	}
	goto s
u:
	R = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(R)
	goto g
e:
	if d != -1 {
		g = d
		i = 8
		goto f
	}
	U = Fn26892(m, h)
	a = m.M
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	g = U
	i = V
	goto f
c:
	T = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(T)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto g
v:
	v = i&31 | g<<5
	goto w
n:
	Fn2372(m, 0, 9218450)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
}
func Fn2802(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, an, b, ao, N, O, ap, P, aq, l, ar, Q, R, as, S, at int32
	var n, T, U, au, w, x, y, z, av, A, V, W, aw, ax, X, o int32
	var ay, az, aA, aB, aC, aD, aE, aF, p, B, C, Y, D, d, e, E int32
	var aG, aH, Z, aa, ab, q, r, aI, aJ, aK, ac, c, aL, aM, ad, ae int32
	var s, af, F, aN, f, aO, ag, aP, G, aQ, aR, g, aS, aT, ah, t int32
	var H, aU, h, aV, ai, aW, I, aX, aY, i, J, aj, aZ, ak, u, K int32
	var a0, j, a1, al, a2, L, a3, a4, k, a5, a6, am, a7 int32
	_ = ay
	v = 0
	an = m.G0
	b = an - 16
	m.G0 = b
	Fn2371(m, v)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	O = 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ap != O {
		goto l
	}
	l = l0 + 48
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ar != 6 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if S != 0 {
		n = S
		goto i
	}
	at = *(*int32)(unsafe.Add(a, 12))
	A = at
	V = 0
n:
	if A != 0 {
		goto o
	}
	W = Fn2382(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn27955(m, W)
	a = m.M
	X = ax
	o = W
p:
	if 157 <= uint32(X) {
		goto q
	}
	aE = Fn11253(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aE
	p = 0
	B = 8689042
r:
	C = 0
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if Y == C {
		q = B
		r = C
		goto c
	}
	D = o + 1
	d = B
	e = Y
s:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if E == 0 {
		goto t
	}
	if e == E {
		goto j
	}
	aG = Fn27806(m, e)
	a = m.M
	aH = Fn27806(m, E)
	a = m.M
	if aG == aH {
		goto j
	}
	q = d
	r = e
c:
	aI = Fn27806(m, r)
	a = m.M
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aK = Fn27806(m, aJ)
	a = m.M
	if aI-aK != 0 {
		goto u
	}
	if p&131072 == 0 {
		goto b
	}
v:
	c = Fn2783(m, o, 8470609, b+12, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aM <= 0 {
		goto d
	}
	ad = c + 16
	ae = 9005074
	s = b + 8
	if ad != 0 {
		F = ad
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if af != 0 {
		F = af
		goto k
	}
	g = 0
e:
	aS = Fn27955(m, g)
	a = m.M
	Fn9593(m, l1, g, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ah = 9005074
	t = b + 8
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if H != 0 {
		goto w
	}
	i = 0
f:
	if i == 0 {
		goto x
	}
	J = i
y:
	aj = Fn27955(m, J)
	a = m.M
	if uint32(aj) < 2 {
		goto d
	}
	Fn9593(m, l1, J, aj)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ak = 9005074
	u = b + 8
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if K != 0 {
		goto z
	}
	k = 0
g:
	if k != 0 {
		J = k
		goto y
	}
d:
	if c == 0 {
		goto b
	}
x:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a5&64 != 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	am = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
h:
	Fn9525(m, x, w, 0, z, y)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
l:
	P = 1
	Fn9524(m, P, P)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	w = 0
	x = O
	y = v
	z = v
	goto h
i:
	T = 16
	U = *(*int32)(unsafe.Add(a, uint32(n)+12))
	au = Fn27955(m, n+T)
	a = m.M
	if U == au {
		A = U
		V = n
		goto n
	}
	w = 1
	x = 9
	y = l
	z = T
	goto h
m:
	Q = 1
	R = Fn9542(m, l, Q)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if R != 0 {
		n = R
		goto i
	}
	w = Q
	x = 9
	y = l
	z = 16
	goto h
o:
	X = A
	o = V + 16
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = 156
	ay = Fn11843(m, b+4, 0, 8517996, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2376(m, 1, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9438(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
A:
	q = aa
	r = C
	goto c
t:
	q = d
	r = e
	goto c
j:
	Z = 1
	aa = d + Z
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ab != 0 {
		D = D + Z
		d = aa
		e = ab
		goto s
	}
	goto A
u:
	ac = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33])))
	if ac != 0 {
		p = p + 4
		B = ac
		goto r
	}
	goto v
k:
	aN = Fn27962(m, F, ae)
	a = m.M
	f = aN + F
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aO == 0 {
		goto B
	}
	aP = Fn27950(m, f, ae)
	a = m.M
	G = aP + f
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aQ != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	g = f
	goto e
B:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = ag
	g = ag
	goto e
C:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
	g = f
	goto e
w:
	aU = Fn27962(m, H, ah)
	a = m.M
	h = aU + H
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aV == 0 {
		goto D
	}
	aW = Fn27950(m, h, ah)
	a = m.M
	I = aW + h
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aX != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	i = h
	goto f
D:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	i = ai
	goto f
E:
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
	i = h
	goto f
z:
	a0 = Fn27962(m, K, ak)
	a = m.M
	j = a0 + K
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if a1 == 0 {
		goto F
	}
	a2 = Fn27950(m, j, ak)
	a = m.M
	L = a2 + j
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if a3 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	k = j
	goto g
F:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	k = al
	goto g
G:
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
	k = j
	goto g
}
func Fn2956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, i, u, v, w, x, b, j, d, e, y, z, A, B, C, D int32
	var E, F, G, f, k, l, c, n, H, I, J, g, o, K, L, N int32
	var O, P, h, p, q, r, s, Q, R int32
	var S, T, U, V, W, X int64
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t - 1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 0 {
		goto g
	}
	if b != 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if o == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	V = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = W
	X = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = X
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn2964(m, O, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = l1
j:
	p = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if p != 0 {
		goto k
	}
l:
	q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = h
	return j
f:
	u = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = u
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn2964(m, w, i)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return v
	}
a:
	return 0
b:
	return j
g:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if b == 0 {
		goto m
	}
	if e == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	S = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = U
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn2964(m, F, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = l1
o:
	k = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if k != 0 {
		goto p
	}
q:
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = f
	return j
m:
	if e != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn2964(m, A, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return j
r:
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l1 == y {
		goto s
	}
t:
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if z != l1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	goto t
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn2964(m, C, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = E
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = f
	goto q
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn2964(m, Q, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	goto c
u:
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = g
	if g == 0 {
		goto c
	}
	s = r
	goto e
h:
	c = b
v:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n != 0 {
		c = n
		goto v
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if c != b {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = g
	if g != 0 {
		s = l1
		goto e
	}
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn2964(m, K, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = N
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = h
	goto l
}
func Fn4019(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, v, b, w, x, y, h, z, A, B, i, j, C, D, E, d int32
	var e, F, G, H, I, J, K, L, c, k, N, O, P, l, Q, R int32
	var n, S, o, T, p, U, V, W, X, Y, q, Z, aa, ab, ac, ad int32
	var r, ae, af, ag, ah, ai, s, aj, ak, al, am, an, ao, t, ap, aq int32
	var ar, as, at, f, au, av, u, aw int32
	g = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	y = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 72
	if x == 8 {
		goto e
	}
	h = g
f:
	z = Fn9561(m, w, h, 8701677, b+48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = 0
	if base.B2i32(base.B2i32(B == 8)&base.B2i32(i == 1) == j)&base.B2i32(i != 2) == j {
		goto g
	}
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(E)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(I) <= 1 {
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+856))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	n = m.T0[R].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[35]))
	if n == 0 {
		goto l
	}
	if o&4 != 0 {
		goto m
	}
c:
	f = Fn9493(m, 1, 12)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	av = *(*int32)(unsafe.Add(a, _consts[36]))
	u = Fn4117(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	*(*int32)(unsafe.Add(a, uint32(u-8))) = f
b:
	m.G0 = b + 80
	return
e:
	h = l0 + 16
	goto f
a:
	return
g:
	Fn11863(m, 8192, 9204344, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[29]))
	if D != 0 {
		goto b
	}
	goto h
i:
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	Fn11869(m, 0, 8914978, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
j:
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
k:
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	Fn11869(m, 0, 8893983, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
l:
	if o&1 == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(p)+856))
	V = *(*int32)(unsafe.Add(a, uint32(U)+68))
	W = m.T0[V].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(q)+856))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+76))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(r)+856))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+68))
	ag = m.T0[af].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(s)+856))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	al = m.T0[ak].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn4094(m, ab, ag, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(t)+856))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+136))
	ar = m.T0[aq].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn4095(m, 8399337, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var z, A, n, B, C, o, D, b, p, E, q, F, G, r, d, g int32
	var h, H, I, s, e, J, c, i, K, f, L, t, N, O, l, j int32
	var P, u, k, v, Q, w, R, x, S, T, y, U, V, W, X int32
	z = m.G0
	m.G0 = z - 32
	A = m.G0
	if A < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l4
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n&8 != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if uint32(p) <= uint32(b) {
		goto f
	}
g:
	q = *(*int32)(unsafe.Add(a, _consts[37]))
	F = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if uint32(F) <= uint32(b) {
		goto h
	}
i:
	if b != 0 {
		goto j
	}
	d = 0
k:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n&4 != 0 {
		goto l
	}
	if g == 0 {
		goto a
	}
	e = d
m:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if J != 0 {
		goto n
	}
o:
	y = e + 24
	if uint32(y) < uint32(d+g*24) {
		e = y
		goto m
	}
a:
	X = m.G0
	m.G0 = X + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	B = *(*int32)(unsafe.Add(a, _consts[37]))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if C != 0 {
		goto p
	}
	o = B + 100
q:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o - D<<2
	goto a
p:
	o = 22752092
	goto q
r:
	Fn4236(m, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[39]))
	Fn12098(m, V, -1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(b) <= uint32(p+E) {
		goto a
	}
	goto g
h:
	G = *(*int32)(unsafe.Add(a, uint32(q)+132))
	if uint32(b) < uint32(G) {
		goto a
	}
	goto i
j:
	r = l2 + b
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	d = r
	goto k
l:
	if g == 0 {
		goto a
	}
	h = d
s:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if H != 0 {
		goto t
	}
u:
	s = h + 16
	if uint32(s) < uint32(d+g<<4) {
		h = s
		goto s
	}
	goto a
t:
	m.T0[l3].(func(*base.Module, int32, int32, int32))(m, h, l1, l2)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto u
	}
b:
	return
n:
	c = e + 20
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto c
	}
	if i&1 != 0 {
		goto v
	}
	k = i + l2
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	v = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if Q == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v | 64
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = R & -257
x:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = S & -33
c:
	m.T0[l3].(func(*base.Module, int32, int32, int32))(m, e, l1, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto o
v:
	K = *(*int32)(unsafe.Add(a, _consts[40]))
	f = K + i&-2
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if L != 0 {
		goto y
	}
	t = Fn4238(m, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if f == t {
		goto z
	}
	u = t
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	goto c
z:
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	l = O + 17
	j = Fn4222(m, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if j == 0 {
		goto r
	}
	if l != 0 {
		goto B
	}
C:
	*(*int64)(unsafe.Add(a, uint32(j))) = 2018634629121
	u = j
	goto A
B:
	base.MemoryCopy(m, j, f, l)
	goto C
w:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v | 320
	goto x
}
func Fn4309(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, F, b, r, G, i, H, I, s, J, K, L, j, k, l, n int32
	var N, O, P, t, h, Q, R, S, T, U, V, o, u, v, w, x int32
	var W, X, Y, Z, p, y, q, aa, ab, c, ac, d, ad, ae, af, ag int32
	var z, A, ah, ai, e, B, C, aj, D, ak, E, al, f, am int32
	g = 0
	F = m.G0
	b = F - 288
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r&-2 != 2 {
		goto g
	}
	i = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 4 {
		goto h
	}
	s = 1
	J = Fn9548(m, i, b+284, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto d
	}
	j = i
	k = g
	l = s
	n = 9
e:
	Fn9525(m, n, l, 0, k, j)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	m.G0 = b + 288
	return
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if uint32(O) <= 2 {
		goto j
	}
	Fn9533(m, 1, 9084889, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
g:
	Fn9524(m, 2, 3)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		j = g
		k = g
		l = g
		n = 1
		goto e
	}
a:
	return
d:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 7 {
		goto i
	}
	j = l0 - -64
	k = 6
	l = 2
	n = 9
	goto e
h:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = I
	goto d
j:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	t = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = t
	base.MemoryFill(m, b+156, t, int32(128))
	h = 2
	Q = *(*int32)(unsafe.Add(a, uint32(b)+284))
	R = Fn4310(m, P, b+28, h, base.B2i32(Q == h))
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		f = h
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+284))
	U = Fn12083(m, T, b+28, b+156)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto k
	}
	p = 3
	if r == 2 {
		f = p
		goto b
	}
	y = l0 + 80
	q = Fn11253(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ab == 10 {
		goto l
	}
	d = y
m:
	Fn11797(m, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	z = d
	A = q
n:
	Fn11262(m, A)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = int32(*(*uint16)(unsafe.Add(a, _consts[42])))
	if uint32(ai) < 2 {
		f = p
		goto b
	}
	e = 1
o:
	if uint32(e-1025) <= 4294966271 {
		goto p
	}
	B = 1
	C = e - B
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b+156+int32(uint32(C)>>3)))))
	D = int32(uint32(aj)>>(uint(C&7)%32)) & B
q:
	if D == 1 {
		goto r
	}
f:
	E = e + 1
	al = int32(*(*uint16)(unsafe.Add(a, _consts[42])))
	if uint32(E) < uint32(al) {
		e = E
		goto o
	}
	f = p
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	goto c
k:
	o = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[43])) = o
	u = *(*int32)(unsafe.Add(a, _consts[44]))
	if u == 0 {
		goto s
	}
	w = u
t:
	if uint32(o) <= 76 {
		goto u
	}
	x = 0
v:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[45]))))
	X = *(*int32)(unsafe.Add(a, uint32(w)+20))
	Y = Fn27816(m, W+24457136, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	Fn8924(m, 0, 2, 8580213, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = h
	goto b
s:
	v = 25709480
	*(*int32)(unsafe.Add(a, _consts[44])) = v
	w = v
	goto t
u:
	x = o
	goto v
w:
	ae = Fn9640(m, c, q)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == -1 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = c + 8
	A = ag
	goto n
l:
	c = *(*int32)(unsafe.Add(a, uint32(y)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ac != 0 {
		goto w
	}
	d = c + 8
	goto m
p:
	*(*int32)(unsafe.Add(a, _consts[41])) = 28
	D = -1
	goto q
r:
	Fn9586(m, z, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn4591(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ae, e, G, af, l, ag, n, d, ah, ai, o, aj, H, ak, s, t int32
	var I, J, K, p, L, q, N, al, u, am, an, v, ao, ap, O, aq int32
	var ar, P, Q, R, S, as, T, at, U, au, b, av, w, c, aw, ax int32
	var ay, x, y, az, V, W, z, A, aA, X, Y, h, i, j, f, aB int32
	var Z, aC, B, C, aD, aa, aE, D, E, aF, ab, r, ac, g, k, aG int32
	var F, aH, ad, aI, aJ, aK, aL, aM, aN, aO, aP int32
	ae = m.G0
	e = ae - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(G-3) <= 4294967293 {
		goto j
	}
	n = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[46]))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ah == 8 {
		goto k
	}
	u = d
l:
	if u == 0 {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)+4))
	P = 1
	Q = n
	R = 3
	S = an + 16
n:
	Fn9525(m, R, P, S, 0, Q)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
a:
	m.G0 = e + 16
	return
j:
	Fn9524(m, 1, 2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	l = 0
	Fn9525(m, 1, l, l, l, l)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		goto a
	}
b:
	return
e:
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	at = *(*int32)(unsafe.Add(a, uint32(T-16)))
	if at == 0 {
		goto o
	}
	b = *(*int32)(unsafe.Add(a, uint32(T-8)))
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	switch av - 1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
	Fn9533(m, 2, 9062269, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	goto a
f:
	if G == 1 {
		goto e
	}
	v = l0 - -64
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ao == 4 {
		goto s
	}
	O = 2
	aq = Fn9548(m, v, e+12, O)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if aq != 0 {
		goto e
	}
	P = O
	Q = v
	R = 9
	S = 0
	goto n
k:
	if d == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if o == d {
		goto f
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aj&1 != 0 {
		goto t
	}
	K = o
u:
	p = *(*int32)(unsafe.Add(a, uint32(K)+8))
	L = base.B2i32(p == d)
	if p == d {
		q = L
		goto g
	}
	if p != 0 {
		K = p
		goto u
	}
	q = L
g:
	N = q
v:
	if N != 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, _consts[46]))
	u = al
	goto l
t:
	H = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if H == 0 {
		goto w
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)+288))
	s = ak
	t = H - 1
x:
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	J = base.B2i32(I == d)
	if I == d {
		q = J
		goto g
	}
	if t != 0 {
		s = s + 4
		t = t - 1
		goto x
	}
	q = J
	goto g
w:
	N = 0
	goto v
m:
	Fn9525(m, 9, 1, 0, 18, n)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto a
s:
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ap
	goto e
o:
	U = 0
	Fn11869(m, U, 8915501, U)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto a
r:
	if b != 0 {
		goto y
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
q:
	if b != 0 {
		goto z
	}
	aM = Fn11253(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aM
	goto a
p:
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
		aJ = *(*int32)(unsafe.Add(a, _consts[3]))
		*(*int32)(unsafe.Add(a, uint32(l1))) = aJ
		goto a
	}
	w = b + 32
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aw&4 != 0 {
		goto A
	}
	if c == 0 {
		h = c
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = ay + c*24 - 16
	A = 1 - c
B:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aA == 0 {
		goto C
	}
	h = 0 - A
d:
	*(*int32)(unsafe.Add(a, uint32(w))) = h
D:
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Z = aB & 4
	if Z != 0 {
		goto E
	}
	if uint32(j) <= uint32(f) {
		g = i
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = f
	E = aE + f*24 + 8
F:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aF != 0 {
		r = D
		goto i
	}
	ab = D + 1
	if j != ab {
		D = ab
		E = E + 24
		goto F
	}
	g = i
c:
	k = g
G:
	if k == 0 {
		goto H
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	if ad&65280 == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aI + 1
	goto a
I:
	x = ax + c<<4 - 8
	y = 1 - c
J:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if az == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0 - y
	goto D
A:
	if c == 0 {
		h = c
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto I
K:
	V = 1
	W = y + V
	if W != V {
		x = x - 16
		y = W
		goto J
	}
	h = c
	goto d
C:
	X = 1
	Y = A + X
	if Y != X {
		z = z - 24
		A = Y
		goto B
	}
	h = c
	goto d
i:
	if uint32(j) <= uint32(r) {
		g = i
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Z != 0 {
		goto L
	}
	g = ac + r*24
	goto c
E:
	if uint32(j) <= uint32(f) {
		g = i
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = f
	C = aC + f<<4 + 8
M:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aD != 0 {
		r = B
		goto i
	}
	aa = B + 1
	if j != aa {
		B = aa
		C = C + 16
		goto M
	}
	g = i
	goto c
L:
	k = ac + r<<4
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	aG = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aG
	goto a
z:
	aK = Fn11278(m, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aK
	goto a
y:
	Fn11315(m, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	goto h
	goto h
}
func Fn4641(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, c, t, n, N, O, u, P, Q, v, R, f, S, g, b, T int32
	var U, h, V, w, W, o, p, x, y, z, i, A, j, B, X, q int32
	var Y, Z, aa, r, ab, ac, C, ad, ae, D, af, E, F, ag, k, G int32
	var H, ah, ai, s, I, aj, ak, al, J, am, an, ao, ap, l, aq, ar int32
	var as, d, e, at, K, au int32
	L = m.G0
	c = L - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	switch t {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	if uint32(t) < 3 {
		goto k
	}
i:
	v = 2
	Fn9524(m, v, v)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = 0
	Fn9525(m, 1, f, f, f, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
e:
	if l == 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = as - 1
	e = Fn9485(m, d&-8+24)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	K = e + 16
	if d != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(d+K))) = uint8(au)
	Fn27978(m, l)
	a = m.M
	goto b
o:
	J = 0
	am = *(*int32)(unsafe.Add(a, uint32(k)+12))
	an = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	ao = Fn27133(m, J, k+16, am, c+12, an, J)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	l = ao
	goto e
f:
	aj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ak = Fn27132(m, I, s+16, aj, c+12)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	l = ak
	goto e
g:
	G = *(*int32)(unsafe.Add(a, _consts[48]))
	H = 0
	Fn8924(m, H, 8192, 8910371, H)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if G == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(G-16)))
	s = k
	I = ai
	goto f
k:
	g = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[46]))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T == 8 {
		goto p
	}
	q = b
q:
	if q == 0 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Fn9525(m, 3, 1, Z+16, 0, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
j:
	n = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 6 {
		goto s
	}
	u = Fn9542(m, n, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if u != 0 {
		k = u
		goto g
	}
	Fn9525(m, 9, 1, 0, 4, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
s:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	k = O
	goto g
a:
	return
c:
	r = l0 - -64
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ab == 6 {
		goto t
	}
	C = Fn9542(m, r, 2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if C != 0 {
		D = C
		goto h
	}
	Fn9525(m, 9, 2, 0, 4, r)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
p:
	if b == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if h == b {
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if V&1 != 0 {
		goto u
	}
	z = h
v:
	i = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(i == b)
	if i == b {
		j = A
		goto d
	}
	if i != 0 {
		z = i
		goto v
	}
	j = A
d:
	B = j
w:
	if B != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, _consts[46]))
	q = X
	goto q
u:
	w = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if w == 0 {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)+288))
	o = W
	p = w - 1
y:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	y = base.B2i32(x == b)
	if x == b {
		j = y
		goto d
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto y
	}
	j = y
	goto d
x:
	B = 0
	goto w
r:
	Fn9525(m, 9, 1, 0, 18, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
h:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(af-16)))
	if E != 0 {
		s = D
		I = E
		goto f
	}
	F = 0
	Fn11869(m, F, 8915501, F)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
t:
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	D = ac
	goto h
l:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn9533(m, aq, 8804905, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
m:
	base.MemoryCopy(m, K, l, d)
	goto n
}
func Fn4669(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, c, r, J, d, K, e, b, L, N, f, O, s, P, j, k int32
	var t, u, v, g, w, h, x, Q, l, R, S, T, n, U, y, z int32
	var V, A, i, B, W, X, o, C, Y, Z, p, aa, ab, ac, ad, D int32
	var ae, af, ag, ah, ai, aj, q, E, ak, al, am, F, an, ao, ap, aq int32
	var ar, as, at, au, G, H, av int32
	I = m.G0
	c = I - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(r-5) <= 4294967293 {
		goto i
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[46]))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 8 {
		goto j
	}
	l = b
k:
	if l == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9525(m, 3, 1, S+16, 0, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
i:
	Fn9524(m, 3, 4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		goto b
	}
a:
	return
c:
	n = l0 - -64
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if U != 6 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if A != 0 {
		i = A
		goto f
	}
	o = 0
n:
	C = l0 + 80
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if Y != 7 {
		goto o
	}
	if r == 3 {
		goto d
	}
	p = l0 + 96
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aa == 4 {
		goto p
	}
	ac = Fn9548(m, p, c+12, 4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto d
	}
	D = 0
	Fn9525(m, 9, 4, D, D, p)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
j:
	if b == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if f == b {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if O&1 != 0 {
		goto q
	}
	v = f
r:
	g = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = base.B2i32(g == b)
	if g == b {
		h = w
		goto e
	}
	if g != 0 {
		v = g
		goto r
	}
	h = w
e:
	x = h
s:
	if x != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, _consts[46]))
	l = Q
	goto k
q:
	s = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if s == 0 {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+288))
	j = P
	k = s - 1
u:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	u = base.B2i32(t == b)
	if t == b {
		h = u
		goto e
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto u
	}
	h = u
	goto e
t:
	x = 0
	goto s
l:
	Fn9525(m, 9, 1, 0, 18, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
g:
	Fn9525(m, 9, G, 0, H, n)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
f:
	B = 16
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = Fn27955(m, i+B)
	a = m.M
	if W == X {
		o = i
		goto n
	}
	G = 2
	H = B
	goto g
m:
	y = 2
	z = Fn9542(m, n, y)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if z != 0 {
		i = z
		goto f
	}
	G = y
	H = 16
	goto g
o:
	Fn9525(m, 9, 3, 0, 6, C)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
d:
	af = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if af == 0 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ah&-15 != 0 {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(aj-16)))
	if q == 0 {
		goto x
	}
	al = Fn4670(m, q)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto y
	}
h:
	ao = Fn11253(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ao
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = Fn4667(m, q, o, C, l1, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != -1 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11314(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	goto d
v:
	Fn9538(m, 2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
w:
	Fn9533(m, 4, 9080390, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
x:
	E = 0
	Fn11869(m, E, 8915501, E)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
y:
	F = 0
	Fn8924(m, F, 8, 8653862, F)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn5415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, al, b, E, am, f, an, ao, F, G, ap, g, h, aq, ar, H int32
	var as, at, i, I, J, K, au, j, k, l, L, N, O, P, av, Q int32
	var c, aw, d, R, n, o, S, ax, T, ay, U, p, V, q, az, W int32
	var r, s, X, aA, Y, aB, Z, t, aa, u, aC, ab, v, w, ac, aD int32
	var ad, aE, ae, x, af, y, aF, ag, z, A, ah, aG, ai, aH, aj, B int32
	var ak, C, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var D int32
	e = 0
	al = m.G0
	b = al - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E&-2 != 2 {
		goto p
	}
	f = l0 + 48
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if an == 6 {
		goto q
	}
	F = 1
	G = Fn9542(m, f, F)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if G != 0 {
		g = G
		goto e
	}
	j = f
	k = F
	l = 4
f:
	L = j
	N = l
	O = k
	P = 9
r:
	Fn9525(m, P, O, 0, N, L)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	D = -1
g:
	m.G0 = b + 32
	return D
h:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aV
	D = 0
	goto g
d:
	aP = Fn27955(m, l2)
	a = m.M
	Fn5440(m, b+16, 2, l2, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn5481(m, b+16, g, l1, l5)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5476(m, b+16, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto h
i:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aw != 2 {
		goto b
	}
	d = c + 16
	R = 9012780
	if d == R {
		goto s
	}
	n = d
	o = R
	S = 2
t:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[49]))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[49]))))
	if T == U {
		goto u
	}
	q = T - U
j:
	if q == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if az != 2 {
		goto b
	}
	W = 9012560
	if d == W {
		goto v
	}
	r = d
	s = W
	X = 2
w:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[49]))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[49]))))
	if Y == Z {
		goto x
	}
	u = Y - Z
k:
	if u == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aC != 2 {
		goto b
	}
	ab = 9025857
	if d == ab {
		goto y
	}
	v = d
	w = ab
	ac = 2
z:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[49]))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[49]))))
	if ad == ae {
		goto A
	}
	y = ad - ae
l:
	if y == 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aF != 2 {
		goto b
	}
	ag = 9027084
	if d == ag {
		goto B
	}
	z = d
	A = ag
	ah = 2
C:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[49]))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[49]))))
	if ai == aj {
		goto D
	}
	C = ai - aj
m:
	if C == 0 {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 16
	Fn8924(m, 0, 2, 9262408, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	D = -1
	goto g
E:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if Q == 0 {
		goto d
	}
	c = Q
	goto i
p:
	Fn9524(m, 2, 3)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		L = e
		N = e
		O = e
		P = 1
		goto r
	}
a:
	return 0
e:
	h = l0 - -64
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aq == 4 {
		goto F
	}
	H = 2
	as = Fn9548(m, h, b+12, H)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto n
	}
	j = h
	k = H
	l = 0
	goto f
q:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	g = ao
	goto e
n:
	if E == 2 {
		goto d
	}
	i = l0 + 80
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if I == 6 {
		goto E
	}
	if I == 1 {
		goto d
	}
	J = 3
	K = Fn9542(m, i, J)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if K != 0 {
		c = K
		goto i
	}
	j = i
	k = J
	l = 5
	goto f
F:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	goto n
c:
	aJ = Fn27955(m, l2)
	a = m.M
	Fn5440(m, b+16, 3, l2, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn5481(m, b+16, g, l1, l5)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5476(m, b+16, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn5479(m, b+16, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto h
s:
	q = 0
	goto j
G:
	q = 0
	goto j
u:
	p = 1
	V = S - p
	if V != 0 {
		n = n + p
		o = o + p
		S = V
		goto t
	}
	goto G
v:
	u = 0
	goto k
H:
	u = 0
	goto k
x:
	t = 1
	aa = X - t
	if aa != 0 {
		r = r + t
		s = s + t
		X = aa
		goto w
	}
	goto H
y:
	y = 0
	goto l
I:
	y = 0
	goto l
A:
	x = 1
	af = ac - x
	if af != 0 {
		v = v + x
		w = w + x
		ac = af
		goto z
	}
	goto I
B:
	C = 0
	goto m
o:
	C = 0
	goto m
D:
	B = 1
	ak = ah - B
	if ak != 0 {
		z = z + B
		A = A + B
		ah = ak
		goto C
	}
	goto o
	goto o
}
func Fn5441(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, b, s, N, t, O, P, Q, f, u, R, v, w, d, g, x int32
	var y, S, h, T, U, e, z, i, A, B, V, j, c, C, W, D int32
	var X, Y, Z, k, E, l, F, aa, ab, ac, ad, n, G, ae, o, H int32
	var af, ag, ah, ai, p, I, q, J, aj, ak, al, am, r, K, an int32
	L = m.G0
	b = L - 32
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s != 0 {
		goto c
	}
d:
	Fn11741(m, l0, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = Q
	u = P
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f + 1
	R = 36
	*(*uint8)(unsafe.Add(a, uint32(f+u))) = uint8(R)
	v = b + 31
	if l2 < 0 {
		goto f
	}
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(U)
	e = l2
	z = v
g:
	i = z - 1
	A = 10
	B = base.I32_div_u_s(e, A)
	V = e - B*A | 48
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(V)
	if 9 < uint32(e) {
		e = B
		z = i
		goto g
	}
	j = i
h:
	c = v - j
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C != 0 {
		goto i
	}
j:
	Fn11741(m, l0, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = Z
	E = Y
k:
	if c != 0 {
		goto l
	}
m:
	l = c + k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F != 0 {
		goto n
	}
o:
	Fn11741(m, l0, 2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = ad
	G = ac
p:
	ae = 2573
	*(*uint16)(unsafe.Add(a, uint32(n+G))) = uint16(ae)
	o = n + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H != 0 {
		goto q
	}
r:
	Fn11741(m, l0, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = ai
	I = ah
s:
	if l2 != 0 {
		goto t
	}
u:
	q = l2 + p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J != 0 {
		goto v
	}
b:
	Fn11741(m, l0, 2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = am
	K = al
w:
	an = 2573
	*(*uint16)(unsafe.Add(a, uint32(r+K))) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r + 2
	m.G0 = b + 32
	return
c:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1 < uint32(N-t) {
		f = t
		u = s
		goto e
	}
	goto d
a:
	return
f:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(w)
	d = w - l2
	g = b + 30
x:
	x = 10
	y = base.I32_div_u_s(d, x)
	S = d - y*x | 48
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(S)
	h = g - 1
	if 9 < uint32(d) {
		d = y
		g = h
		goto x
	}
	T = 45
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(T)
	j = h
	goto h
i:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(c) < uint32(W-D) {
		k = D
		E = C
		goto k
	}
	goto j
l:
	base.MemoryCopy(m, k+E, j, c)
	goto m
n:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 2 < uint32(aa-l) {
		n = l
		G = F
		goto p
	}
	goto o
q:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l2) < uint32(af-o) {
		p = o
		I = H
		goto s
	}
	goto r
t:
	base.MemoryCopy(m, p+I, l1, l2)
	goto u
v:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 2 < uint32(aj-q) {
		r = q
		K = J
		goto w
	}
	goto b
	goto b
}
func Fn5576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, b, g, F, G, p, H, l, q, r, h, s, n, d, I, J int32
	var K, L, N, i, O, t, e, u, P, o, Q, v, f, w, c, R int32
	var x, y, S, z, T, A, U, V, B, W, C, X, Y, Z, aa, j int32
	var ab, D, ac, ad, ae, af, ag, ah, ai, aj, ak, k int32
	E = m.G0
	b = E - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g == 0 {
		k = -1
		goto b
	}
	F = Fn11410(m, 8739309, 27)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		k = 0
		goto b
	}
	p = l1 + 16
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	r = base.I32_rem_u_s(H, q)
	h = 0
	s = l
	n = q
g:
	d = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(r) < uint32(h) {
		i = n
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(I+h) <= uint32(r) {
		i = n
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = Fn5545(m, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	i = N
e:
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = O + h
	if uint32(t) < uint32(i) {
		h = t
		s = d
		n = i
		goto g
	}
i:
	u = 0
	Fn8924(m, u, 2, 8838658, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	k = -1
b:
	m.G0 = b + 16
	return k
a:
	return 0
j:
	o = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if o == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	v = o + 16
	f = Q
l:
	w = g + f
	c = Fn9485(m, w&-8+24)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	x = c + 16
	if f != 0 {
		goto m
	}
n:
	if g != 0 {
		goto o
	}
p:
	y = Fn11410(m, 8819475, 22)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if y <= 0 {
		goto q
	}
	A = y
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	U = Fn5471(m, e, 0, b+12, 9107009, 8948478, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if B&64 != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	C = W - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto d
	}
	if B&128 != 0 {
		goto s
	}
	Fn9438(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = Fn5446(m, e, Y, U)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if 0 <= Z {
		goto t
	}
u:
	D = 0
	Fn8924(m, D, 2, 8596023, D)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
h:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto j
	}
	goto i
k:
	v = 22812912
	f = 17
	goto l
m:
	base.MemoryCopy(m, x, v, f)
	goto n
o:
	base.MemoryCopy(m, f+x, p, g)
	goto p
q:
	z = 0
	Fn8924(m, z, 8, 8553716, z)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	A = 1440
	goto r
s:
	Fn27978(m, c)
	a = m.M
	goto d
v:
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ah != 2 {
		goto f
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ai != 58 {
		goto f
	}
	Fn9438(m, j)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	k = 0
	goto b
t:
	j = Fn5458(m, e, b+8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if j != 0 {
		goto v
	}
	goto u
f:
	Fn9438(m, j)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5606(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, x, j, y, z, k, A, B, c, d, C, D, E int32
	var e, f, F, l, G, H, I, J, g, h, i, n, K, L, N, O int32
	var o, P, Q, p, R, S, q, T, r, U, V, W, s, X, t, Y int32
	var Z int32
	_ = L
	u = m.G0
	b = u - 96
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	x = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	if w == 8 {
		goto e
	}
	j = 0
f:
	y = Fn9561(m, v, j, 8556645, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if A == 8 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 96
	return
e:
	j = l0 + 16
	goto f
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	d = Fn9459(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1398359371
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = Fn9485(m, e&-8+24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	l = f + 16
	if e != 0 {
		goto k
	}
l:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(e+l))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	H = Fn11253(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < J {
		goto m
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	r = T - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11795(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if W == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	t = X - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11795(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
h:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	c = *(*int32)(unsafe.Add(a, uint32(B-8)))
	if c != 0 {
		goto j
	}
	goto i
k:
	base.MemoryCopy(m, l, E, e)
	goto l
m:
	g = 0
	h = g
	i = g
	n = g
n:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = Fn10029(m, K+h, b+56, b+80, 1, b+32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(O+i)))
	P = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn9579(m, l1, o+16, P, b+80)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	p = n + 1
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if p < R {
		h = h + 16
		i = i + 4
		n = p
		goto n
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if S == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn6345(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, i, j, k, c, l, n, o, p, q, r, s, d, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, e, f int32
	var J, K, L, N, g, O, P, Q, R int32
	_, _, _, _ = o, L, O, Q
	h = m.G0
	b = h - 352
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[51]))
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, 9071337, 8, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn9855(m, j, c, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = l1
	*(*int32)(unsafe.Add(a, _consts[53])) = l1
	*(*int32)(unsafe.Add(a, _consts[54])) = 1
	Fn11404(m, 22849968, l1, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 25634144
	p = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[56])) = p
	*(*int32)(unsafe.Add(a, _consts[55])) = 4835
	base.MemoryFill(m, b+20, int32(0), int32(332))
	q = *(*int32)(unsafe.Add(a, _consts[51]))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, 8875011, 23, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = 22851120
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	d = Fn9619(m, b+20)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+252)) = 4836
	base.MemoryFill(m, b+20, int32(0), int32(332))
	u = *(*int32)(unsafe.Add(a, _consts[51]))
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, 8875137, 18, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = 22851552
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	x = Fn9619(m, b+20)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = x
	base.MemoryFill(m, b+20, int32(0), int32(332))
	z = *(*int32)(unsafe.Add(a, _consts[51]))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, 8874972, 38, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = 22851632
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	C = Fn9619(m, b+20)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = C
	E = *(*int32)(unsafe.Add(a, _consts[57]))
	F = *(*int32)(unsafe.Add(a, _consts[58]))
	base.MemoryFill(m, b+20, int32(0), int32(332))
	G = *(*int32)(unsafe.Add(a, _consts[51]))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, 8604361, 14, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = 22851728
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	e = 0
	f = Fn9617(m, b+20, e, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	Fn9618(m, f, 2, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = f
	L = Fn9949(m, 9123806, 20, 0, 1, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = 1
	O = Fn9949(m, 9108537, 16, g, g, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn9949(m, 9102095, 18, 2, 1, l1)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		m.G0 = b + 352
		return 0
	}
a:
	return 0
}
func Fn6359(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ao, b, ap, I, aq, ar, g, as, at, au, av, J, aw, ax, ay, az int32
	var aA, aB, aC, h, aD, i, aE, aF, aG, aH, aI, aJ, d, c, t, j int32
	var aK, u, f, K, v, L, w, N, x, O, P, Q, y, aL, R, z int32
	var S, T, k, aM, e, l, U, aN, aO, aP, V, aQ, W, aR, X, Y int32
	var n, aS, aT, Z, A, B, aa, aU, aV, C, D, aW, ab, E, ac, o int32
	var p, aX, ad, aY, aZ, ae, F, af, G, H, q, r, a0, a1, ag, a2 int32
	var s, a3, a4, ah, a5, ai, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, aj, bf, bg float64
	var ak, al, am, an, bh, bi int64
	_, _, _, _ = as, aU, a9, bb
	ao = m.G0
	b = ao - 16
	m.G0 = b
	if l1 == 0 {
		goto n
	}
o:
	ax = 1
	*(*uint8)(unsafe.Add(a, _consts[61])) = uint8(ax)
	ay = Fn6318(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	if ay != -1 {
		goto p
	}
q:
	aB = 0
	*(*uint8)(unsafe.Add(a, _consts[61])) = uint8(aB)
d:
	m.G0 = b + 16
	return
n:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	I = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I < aq {
		goto d
	}
	be = *(*float64)(unsafe.Add(a, _consts[62]))
	if base.F64_gt(be, float64(0)) != 0 {
		goto r
	}
	J = I
s:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = J + aw
	goto o
r:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	ar = m.G0
	g = ar - 16
	m.G0 = g
	if b != 0 {
		goto t
	}
u:
	m.G0 = g + 16
	bh = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bi = *(*int64)(unsafe.Add(a, uint32(b)))
	aj = base.F64_add(base.F64_div(base.F64_convert_i64_s(bh), float64(1e+06)), base.F64_convert_i64_s(bi))
	bf = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	if base.F64_lt(aj, bf) != 0 {
		goto d
	}
	bg = *(*float64)(unsafe.Add(a, _consts[62]))
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = base.F64_add(aj, bg)
	au = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	J = av
	goto s
t:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	as = Fn27713(m, 0, 1000, g+8)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(g)+8))
	am = 1000000000
	an = base.I64_div_u_s(al, am)
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	at = base.I32_div_u_s(base.I32_wrap_i64(al-an*am), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(at)
	goto u
v:
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if aC != 10 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, _consts[64]))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if aD != 7 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aE) < 2 {
		goto i
	}
	aF = Fn11278(m, i)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aF
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aH&64 != 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aI - 1
i:
	aJ = *(*int32)(unsafe.Add(a, _consts[64]))
	d = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	if 57 < t {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t <= 47 {
		goto w
	}
x:
	u = c + 16
	f = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	v = base.B2i32(K == 45)
	L = u + v
	w = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	if base.B2i32(w == 48)&base.B2i32(2 <= uint32(j)) != 0 {
		e = f
		goto a
	}
	N = j - v
	if 10 < N {
		e = f
		goto a
	}
	if base.B2i32(N == 10)&base.B2i32(51 <= w) != 0 {
		e = f
		goto a
	}
	x = w - 48
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if K == 45 {
		goto y
	}
	O = 1
z:
	if j != O {
		goto A
	}
	k = x
B:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aM == 45 {
		goto C
	}
	if k < 0 {
		e = f
		goto a
	}
D:
	e = 1
a:
	if e == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	U = 0
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aN&4 != 0 {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(W+(aR|l)<<2)))
	if X == -1 {
		A = U
		goto e
	}
	Y = X
F:
	n = Y + W
	aS = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aS != l {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if aT != 0 {
		goto j
	}
	B = n
k:
	q = B
G:
	r = 0
	if q == r {
		s = r
		goto f
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if a0 != 7 {
		s = r
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	ag = Fn11250(m, a1, 8936804, 13)
	a = m.M
	if ag == 0 {
		s = r
		goto f
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+8)))
	s = base.B2i32(a2 == 3)
f:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	a4 = a3 | s
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(a4)
	ah = l0 + 48
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if a5 != 0 {
		goto H
	}
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a9 = Fn11285(m, a7, a8, ah)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
h:
	bb = Fn6321(m)
	a = m.M
	bc = m.ExcPending
	if bc == 0 {
		bd = 0
		*(*uint8)(unsafe.Add(a, _consts[61])) = uint8(bd)
		goto d
	}
c:
	return
p:
	aA = *(*int32)(unsafe.Add(a, _consts[54]))
	if aA == 2 {
		goto v
	}
	goto q
b:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aa == 0 {
		goto J
	}
	C = aa
K:
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(D+(aW|C)<<2)))
	if ab == -1 {
		goto L
	}
	E = ab + D
	ac = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if ac == c {
		G = E
		goto l
	}
	o = E
	p = ac
M:
	aX = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aX != C {
		goto g
	}
	if p == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ad != aY {
		goto g
	}
	aZ = Fn27942(m, p+16, c+16, ad)
	a = m.M
	if aZ == 0 {
		G = o
		goto l
	}
g:
	ae = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ae == -1 {
		goto N
	}
	F = ae + D
	af = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if af != c {
		o = F
		p = af
		goto M
	}
	G = F
l:
	H = G
m:
	q = H
	goto G
w:
	if t != 45 {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if uint32((aK-58)&255) < 246 {
		goto b
	}
	goto x
y:
	O = 2
	goto z
A:
	P = v ^ -1 + j
	Q = x
	y = L + 1
O:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	R = (aL - 48) & 255
	if 9 < uint32(R) {
		e = f
		goto a
	}
	z = Q*10 + R
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	S = 1
	T = P - S
	if T != 0 {
		P = T
		Q = z
		y = y + S
		goto O
	}
	k = z
	goto B
C:
	if k-1 < 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0 - k
	goto D
e:
	B = A
	goto k
E:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(l) < uint32(aO) {
		goto P
	}
Q:
	B = 0
	goto k
P:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	V = aP + l<<4
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if aQ != 0 {
		A = V
		goto e
	}
	goto Q
R:
	A = U
	goto e
j:
	Z = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if Z != -1 {
		Y = Z
		goto F
	}
	goto R
J:
	aU = Fn11765(m, c)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = aV
	goto K
L:
	H = 0
	goto m
N:
	H = 0
	goto m
H:
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = a6 + 1
	goto I
}
func Fn6598(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, e, K, L, N, O, P, Q, R, S, d, T, p, j, U, b int32
	var w, x, V, c, W, y, q, A, z, B, C, r, X, D, E, Y int32
	var Z, aa, ab, ac, k, f, ad, s, ae, af, ag, F, ah, l, g, ai int32
	var t, aj, ak, al, G, am, n, h, an, u, ao, ap, aq, H, ar, o int32
	var i, as, v, at, au, av, I, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var aN, aO, aP, aQ int64
	_, _, _ = Y, Z, aa
	J = m.G0
	e = J - 16
	m.G0 = e
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	L = Fn9560(m, K, 8580241, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == -1 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Q != 32 {
		goto d
	}
	d = Fn9476(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 5360119185408
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	p = d + 16
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = m.G0
	b = U - 3808
	m.G0 = b
	w = 0
	x = base.I32_wrap_i64(int64(32))
	V = m.G0
	c = V - 240
	m.G0 = c
	Fn2143(m, c)
	a = m.M
	W = 7936
	*(*uint16)(unsafe.Add(a, uint32(c)+228)) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = w
	if x != 0 {
		goto e
	}
f:
	Y = Fn27470(m, c, b+3712, 96)
	a = m.M
	m.G0 = c + 240
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	Z = Fn27377(m, b+2464, b - -64, b+3648)
	a = m.M
	aa = Fn27443(m, b+32, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = m.G0
	k = ac - 16
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b + 3712
	f = 0
g:
	ad = *(*int32)(unsafe.Add(a, uint32(k)+12))
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+f))) = uint8(s)
	ae = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(ae+f+1))) = uint8(s)
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(af+f+2))) = uint8(s)
	ag = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(ag+f+3))) = uint8(s)
	F = f + 4
	if 96 != F {
		f = F
		goto g
	}
	ah = m.G0
	l = ah - 16
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b + 3648
	g = 0
h:
	ai = *(*int32)(unsafe.Add(a, uint32(l)+12))
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(ai+g))) = uint8(t)
	aj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(aj+g+1))) = uint8(t)
	ak = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(ak+g+2))) = uint8(t)
	al = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(al+g+3))) = uint8(t)
	G = g + 4
	if 64 != G {
		g = G
		goto h
	}
	base.MemoryCopy(m, d+48, b+2464, int32(1184))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(d+1256))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(d+1248))) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(d+1240))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(d+1232))) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(p))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aQ
	am = m.G0
	n = am - 16
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b - -64
	h = 0
i:
	an = *(*int32)(unsafe.Add(a, uint32(n)+12))
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(an+h))) = uint8(u)
	ao = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(ao+h+1))) = uint8(u)
	ap = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(ap+h+2))) = uint8(u)
	aq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(aq+h+3))) = uint8(u)
	H = h + 4
	if 2400 != H {
		h = H
		goto i
	}
	ar = m.G0
	o = ar - 16
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b
	i = 0
j:
	as = *(*int32)(unsafe.Add(a, uint32(o)+12))
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(as+i))) = uint8(v)
	at = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*uint8)(unsafe.Add(a, uint32(at+i+1))) = uint8(v)
	au = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*uint8)(unsafe.Add(a, uint32(au+i+2))) = uint8(v)
	av = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*uint8)(unsafe.Add(a, uint32(av+i+3))) = uint8(v)
	I = i + 4
	if 32 != I {
		i = I
		goto j
	}
	m.G0 = b + 3808
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+1264)) = uint8(aw)
b:
	m.G0 = e + 16
	return
a:
	return
c:
	O = *(*int32)(unsafe.Add(a, _consts[29]))
	Fn6476(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
d:
	R = *(*int32)(unsafe.Add(a, _consts[65]))
	Fn9536(m, R, 1, 8749177, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
e:
	y = w
	q = w
k:
	if y == 136 {
		goto l
	}
	z = y
m:
	B = 136 - z
	C = x - q
	if uint32(B) < uint32(C) {
		goto n
	}
	r = C
o:
	Fn27369(m, c, j+q, z, r)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)+224))
	D = X + r
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = D
	E = r + q
	if uint32(E) < uint32(x) {
		y = D
		q = E
		goto k
	}
	goto f
l:
	Fn27368(m, c)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = A
	z = A
	goto m
n:
	r = B
	goto o
}
func Fn6803(m *base.Module, l0 int32) {
	a := m.M
	var x, y, h, i, z, A, b, j, B, k, C, c, l, D, n, E int32
	var F, d, o, G, p, H, e, q, I, r, J, f, s, K, t, L int32
	var u, g, N, O, v, P, w, Q, R, S int32
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0-4164)))
	if h == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto g
	}
	m.T0[i].(func(*base.Module, int32))(m, l0-4168)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
g:
	Fn11595(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0-4160)))
	if b == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j&64 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	k = B - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto c
	}
	if j&128 != 0 {
		goto j
	}
	Fn9438(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0-4152)))
	if c == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l&64 != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	n = D - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto d
	}
	if l&128 != 0 {
		goto k
	}
	Fn9438(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(l0-4148)))
	switch F - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
b:
	S = m.G0
	m.G0 = S + 32
	return
i:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	Fn27978(m, b)
	a = m.M
	goto c
k:
	Fn27978(m, c)
	a = m.M
	goto d
m:
	e = *(*int32)(unsafe.Add(a, uint32(l0-4116)))
	if e == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q&64 != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	r = I - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto e
	}
	if q&128 != 0 {
		goto n
	}
	Fn9438(m, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0-4156)))
	if f == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if s&64 != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	t = K - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	if s&128 != 0 {
		goto o
	}
	Fn9438(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	u = l0 - 4096
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	if g != 0 {
		goto p
	}
q:
	w = l0 - 4104
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if Q == 0 {
		goto b
	}
	Fn11796(m, l0-4112)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	goto b
l:
	d = *(*int32)(unsafe.Add(a, uint32(l0-4124)))
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o&64 != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	p = G - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	if o&128 != 0 {
		goto r
	}
	Fn9438(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
r:
	Fn27978(m, d)
	a = m.M
	goto b
n:
	Fn27978(m, e)
	a = m.M
	goto e
o:
	Fn27978(m, f)
	a = m.M
	goto f
p:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if N&64 != 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	v = O - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto h
	}
	Fn9438(m, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	goto q
}
func Fn7064(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, W, b, X, B, Y, Z, aa, ab, ac, ad, C, d, D, ae, af int32
	var t, u, ag, E, v, F, i, j, ah, G, ai, aj, H, w, I, x int32
	var k, l, J, ak, al, am, K, an, L, ao, N, O, n, ap, aq, P int32
	var y, o, Q, ar, c, as, z, at, R, au, av, aw, S, ax, T, p int32
	var A, ay, q, r, s, U, az, aA, aB, aC, aD, e, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, f, aN, aO, aP, V, aQ, g int32
	var aR int64
	_ = ae
	h = 0
	W = m.G0
	b = W - 32
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, _consts[66]))
	if X != 0 {
		goto m
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if Z&2 == 0 {
		goto n
	}
	ac = Fn7066(m, b+8, l0, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == -1 {
		g = h
		goto b
	}
	C = b + 8
	d = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if d != 0 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	J = 0
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ak&4 != 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(L+(ao|l)<<2)))
	if N == -1 {
		y = J
		goto c
	}
	O = N
q:
	n = O + L
	ap = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ap != l {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if aq != 0 {
		goto e
	}
	o = n
f:
	if o != 0 {
		Q = o
		goto g
	}
	c = 0
h:
	if c != 0 {
		goto r
	}
	S = 1
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax + S
	if l2 == 0 {
		q = S
		r = h
		s = h
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A&65280 == 0 {
		q = A
		r = p
		s = T
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ay + 1
	q = A
	r = p
	s = T
i:
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if U != 0 {
		goto s
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aI&128 != 0 {
		goto t
	}
	aL = Fn9459(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	f = aL
u:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	aN = Fn11302(m, l0, aH, b+16)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aN)))
	V = aP
v:
	Fn7067(m, b+8)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	g = V
b:
	m.G0 = b + 32
	return g
m:
	B = 0
	Fn11869(m, B, 8904367, B)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		g = h
		goto b
	}
a:
	return 0
n:
	aa = Fn7065(m, l0, l1, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = aa
	goto b
g:
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	c = ar
	goto h
o:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D == 0 {
		goto w
	}
	t = D
x:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(u+(ag|t)<<2)))
	if E == -1 {
		goto y
	}
	v = E + u
	F = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if F == d {
		x = v
		goto j
	}
	i = v
	j = F
z:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ah != t {
		goto d
	}
	if j == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if G != ai {
		goto d
	}
	aj = Fn27942(m, j+16, d+16, G)
	a = m.M
	if aj == 0 {
		x = i
		goto j
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if H == -1 {
		goto A
	}
	w = H + u
	I = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if I != d {
		i = w
		j = I
		goto z
	}
	x = w
j:
	k = x
k:
	if k != 0 {
		Q = k
		goto g
	}
	c = 0
	goto h
w:
	ae = Fn11765(m, d)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = af
	goto x
y:
	k = 0
	goto k
A:
	k = 0
	goto k
c:
	o = y
	goto f
p:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l) < uint32(al) {
		goto B
	}
C:
	o = 0
	goto f
B:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = am + l<<4
	an = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if an != 0 {
		y = K
		goto c
	}
	goto C
D:
	y = J
	goto c
e:
	P = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if P != -1 {
		O = P
		goto q
	}
	goto D
r:
	aR = *(*int64)(unsafe.Add(a, uint32(c)+8))
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	if l2 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
l:
	Fn7067(m, b+8)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn11796(m, b+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	g = c
	goto b
E:
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	at = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	if R&65280 == 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = au + 1
	goto l
s:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if az&128 != 0 {
		goto F
	}
	aC = Fn9459(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	e = aC
G:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	aE = Fn11285(m, l0, U, b+16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aE)))
	V = aG
	goto v
F:
	aA = Fn9436(m, 24)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	e = aA
	goto G
t:
	aJ = Fn9436(m, 24)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	f = aJ
	goto u
}
func Fn7165(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aG, s, R, aH, S, aI, T, U, aJ, aK, d, V, i, aL, aM, aN int32
	var aO, aP, W, X, Y, Z, aa, ab, aQ, aR, w, x, y, ac, ad, aS int32
	var aT, aU, ae, aV, z, af, ag, ah, ai, aW, A, aj, aX, t, j, ak int32
	var aY, aZ, a0, a1, a2, a3, a4, b, a5, k, c, a6, a7, a8, B, C int32
	var a9, al, am, D, E, ba, an, ao, l, F, bb, bc, bd, be, ap, n int32
	var o, f, bf, aq, bg, G, H, bh, ar, bi, I, J, bj, as, u, at int32
	var g, p, au, av, bk, q, aw, e, r, bl, bm, bn, K, L, bo, ax int32
	var ay, N, O, bp, az, aA, h, aB, aC, aD, aE, bq, P, aF, br, v int32
	var bs, Q int32
	var bt int64
	aG = m.G0
	s = aG - 16
	m.G0 = s
	R = 1
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aH != R {
		goto o
	}
	U = l0 + 48
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aJ == 10 {
		goto p
	}
	d = U
q:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if V == 7 {
		goto r
	}
	X = V
s:
	if X == 8 {
		goto t
	}
	Y = 1
	Z = d
	aa = 9
	ab = 6
u:
	Fn9525(m, aa, Y, 0, ab, Z)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
e:
	m.G0 = s + 16
	return
h:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a5 == 0 {
		goto v
	}
	k = b + 32
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a6&4 != 0 {
		goto w
	}
	if c == 0 {
		l = c
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = a8 + c*24 - 16
	E = 1 - c
x:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ba == 0 {
		goto y
	}
	l = 0 - E
d:
	*(*int32)(unsafe.Add(a, uint32(k))) = l
z:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if F == 0 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if bc == 1 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+27)))
	if be == 0 {
		goto e
	}
f:
	ap = 2
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aq = bf & 4
	if aq != 0 {
		goto A
	}
	if uint32(o) <= uint32(f) {
		g = n
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = f
	J = bi + f*24 + 8
B:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bj != 0 {
		u = I
		goto i
	}
	as = I + 1
	if o != as {
		I = as
		J = J + 24
		goto B
	}
	g = n
b:
	p = g
C:
	if p == 0 {
		Q = ap
		goto j
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if au == 12 {
		goto D
	}
	q = p
	aw = au
E:
	if aw&255 == 0 {
		goto F
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aC&65280 == 0 {
		v = q
		goto k
	}
	if aC&255 == 10 {
		goto G
	}
	P = q
H:
	aF = *(*int32)(unsafe.Add(a, uint32(P)))
	br = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = br + 1
	v = P
k:
	bs = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bt = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bt
	Q = bs
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Q
	goto e
t:
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[67]))
	if x == w {
		A = w
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ac == 1 {
		ai = y
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+24)))
	if aS&252 == 204 {
		goto I
	}
	z = y
	af = ac
J:
	switch af - 1 {
	case 0:
		ai = z
		goto m
	case 1:
		goto K
	default:
		A = w
	}
l:
	aj = A
L:
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	Fn8924(m, 0, 8192, 8909445, s)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if j == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(ak) < 2 {
		goto n
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aY&64 == 0 {
		goto M
	}
N:
	aZ = Fn11278(m, j)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = aZ
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+56))
	a3 = m.T0[a2].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	b = a3
	goto h
g:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	b = aR
	goto h
o:
	S = 1
	Fn9524(m, S, S)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		T = 0
		Y = T
		Z = 0
		aa = R
		ab = T
		goto u
	}
a:
	return
p:
	aK = *(*int32)(unsafe.Add(a, uint32(U)))
	d = aK + 8
	goto q
r:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aL) < 2 {
		goto g
	}
	aM = Fn11278(m, i)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aO&64 != 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aP - 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if W == 7 {
		goto g
	}
	X = W
	goto s
m:
	aW = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	A = aW + 16
	goto l
K:
	ag = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if ag != 0 {
		goto O
	}
	ah = 8675452
P:
	aj = ah
	goto L
I:
	aT = *(*int32)(unsafe.Add(a, _consts[68]))
	aU = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(aT+aU<<2)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	z = ae
	af = aV
	goto J
O:
	ah = ag + 16
	goto P
M:
	*(*int32)(unsafe.Add(a, uint32(j))) = ak - 1
	goto N
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
Q:
	B = a7 + c<<4 - 8
	C = 1 - c
R:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if a9 == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0 - C
	goto z
w:
	if c == 0 {
		l = c
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto Q
S:
	al = 1
	am = C + al
	if am != al {
		B = B - 16
		C = am
		goto R
	}
	l = c
	goto d
y:
	an = 1
	ao = E + an
	if ao != an {
		D = D - 24
		E = ao
		goto x
	}
	l = c
	goto d
i:
	if uint32(o) <= uint32(u) {
		g = n
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aq != 0 {
		goto T
	}
	g = at + u*24
	goto b
A:
	if uint32(o) <= uint32(f) {
		g = n
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = f
	H = bg + f<<4 + 8
U:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bh != 0 {
		u = G
		goto i
	}
	ar = G + 1
	if o != ar {
		G = ar
		H = H + 16
		goto U
	}
	g = n
	goto b
T:
	p = at + u<<4
	goto C
D:
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(av)+8)))
	q = av
	aw = bk
	goto E
F:
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(e) < uint32(r) {
		goto V
	}
	aB = -1
W:
	if aB == 0 {
		goto f
	}
	Q = ap
	goto j
V:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bl&4 != 0 {
		goto X
	}
	if e == 0 {
		h = r
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = bn + e*24 - 16
	O = 1 - e
Y:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bp == 0 {
		goto Z
	}
	h = 0 - O
c:
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	aB = 0
	goto W
aa:
	K = bm + e<<4 - 8
	L = 1 - e
ab:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bo == 0 {
		goto ac
	}
	h = 0 - L
	goto c
X:
	if e == 0 {
		h = r
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto aa
ac:
	ax = 1
	ay = L + ax
	if ay != ax {
		K = K - 16
		L = ay
		goto ab
	}
	h = r
	goto c
Z:
	az = 1
	aA = O + az
	if aA != az {
		N = N - 24
		O = aA
		goto Y
	}
	h = r
	goto c
G:
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	aE = aD + 8
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+17)))
	if bq == 0 {
		v = aE
		goto k
	}
	P = aE
	goto H
}
func Fn7166(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aH, t, S, aI, T, aJ, U, V, aK, aL, c, W, j, aM, aN, aO int32
	var aP, aQ, X, Y, Z, aa, ab, ac, aR, aS, x, y, z, ad, ae, aT int32
	var aU, aV, af, aW, A, ag, ah, ai, aj, aX, B, ak, aY, u, k, al int32
	var aZ, a0, a1, a2, a3, a4, a5, b, a6, l, d, n, a7, a8, a9, C int32
	var D, ba, am, an, E, F, bb, ao, ap, f, G, bc, bd, be, bf, aq int32
	var o, p, g, bg, ar, bh, H, I, bi, as, bj, J, K, bk, at, v int32
	var au, h, q, av, aw, bl, r, ax, e, s, bm, bn, bo, L, N, bp int32
	var ay, az, O, P, bq, aA, aB, i, aC, aD, aE, aF, br, Q, aG, bs int32
	var w, bt, R int32
	var bu int64
	aH = m.G0
	t = aH - 16
	m.G0 = t
	S = 1
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aI != S {
		goto o
	}
	V = l0 + 48
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aK == 10 {
		goto p
	}
	c = V
q:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if W == 7 {
		goto r
	}
	Y = W
s:
	if Y == 8 {
		goto t
	}
	Z = 1
	aa = c
	ab = 9
	ac = 6
u:
	Fn9525(m, ab, Z, 0, ac, aa)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
e:
	m.G0 = t + 16
	return
h:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a6 == 0 {
		goto v
	}
	l = b + 32
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(d) < uint32(n) {
		goto w
	}
x:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if G == 0 {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if bd == 1 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be)+27)))
	if bf == 0 {
		goto e
	}
f:
	aq = 2
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ar = bg & 4
	if ar != 0 {
		goto y
	}
	if uint32(p) <= uint32(g) {
		h = o
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = g
	K = bj + g*24 + 8
z:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bk != 0 {
		v = J
		goto i
	}
	at = J + 1
	if p != at {
		J = at
		K = K + 24
		goto z
	}
	h = o
b:
	q = h
A:
	if q == 0 {
		R = aq
		goto j
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if av == 12 {
		goto B
	}
	r = q
	ax = av
C:
	if ax&255 == 0 {
		goto D
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if aD&65280 == 0 {
		w = r
		goto k
	}
	if aD&255 == 10 {
		goto E
	}
	Q = r
F:
	aG = *(*int32)(unsafe.Add(a, uint32(Q)))
	bs = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bs + 1
	w = Q
k:
	bt = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bu = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bu
	R = bt
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	goto e
t:
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[67]))
	if y == x {
		B = x
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ad == 1 {
		aj = z
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(y)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+24)))
	if aT&252 == 204 {
		goto G
	}
	A = z
	ag = ad
H:
	switch ag - 1 {
	case 0:
		aj = A
		goto m
	case 1:
		goto I
	default:
		B = x
	}
l:
	ak = B
J:
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	Fn8924(m, 0, 8192, 8909445, t)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if k == 0 {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(al) < 2 {
		goto n
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aZ&64 == 0 {
		goto K
	}
L:
	a0 = Fn11278(m, k)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = a0
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+56))
	a4 = m.T0[a3].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b = a4
	goto h
g:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	b = aS
	goto h
o:
	T = 1
	Fn9524(m, T, T)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		U = 0
		Z = U
		aa = 0
		ab = S
		ac = U
		goto u
	}
a:
	return
p:
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	c = aL + 8
	goto q
r:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aM) < 2 {
		goto g
	}
	aN = Fn11278(m, j)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aP&64 != 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ - 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if X == 7 {
		goto g
	}
	Y = X
	goto s
m:
	aX = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	B = aX + 16
	goto l
I:
	ah = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if ah != 0 {
		goto M
	}
	ai = 8675452
N:
	ak = ai
	goto J
G:
	aU = *(*int32)(unsafe.Add(a, _consts[68]))
	aV = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	af = *(*int32)(unsafe.Add(a, uint32(aU+aV<<2)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	A = af
	ag = aW
	goto H
M:
	ai = ah + 16
	goto N
K:
	*(*int32)(unsafe.Add(a, uint32(k))) = al - 1
	goto L
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
w:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a7&4 != 0 {
		goto O
	}
	if d == 0 {
		f = n
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = a9 + d*24 - 16
	F = 1 - d
P:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bb == 0 {
		goto Q
	}
	f = 0 - F
c:
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	goto x
R:
	C = a8 + d<<4 - 8
	D = 1 - d
S:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ba == 0 {
		goto T
	}
	f = 0 - D
	goto c
O:
	if d == 0 {
		f = n
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto R
T:
	am = 1
	an = D + am
	if an != am {
		C = C - 16
		D = an
		goto S
	}
	f = n
	goto c
Q:
	ao = 1
	ap = F + ao
	if ap != ao {
		E = E - 24
		F = ap
		goto P
	}
	f = n
	goto c
i:
	if uint32(p) <= uint32(v) {
		h = o
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ar != 0 {
		goto U
	}
	h = au + v*24
	goto b
y:
	if uint32(p) <= uint32(g) {
		h = o
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	H = g
	I = bh + g<<4 + 8
V:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bi != 0 {
		v = H
		goto i
	}
	as = H + 1
	if p != as {
		H = as
		I = I + 16
		goto V
	}
	h = o
	goto b
U:
	q = au + v<<4
	goto A
B:
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+8)))
	r = aw
	ax = bl
	goto C
D:
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(e) < uint32(s) {
		goto W
	}
	aC = -1
X:
	if aC == 0 {
		goto f
	}
	R = aq
	goto j
W:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bm&4 != 0 {
		goto Y
	}
	if e == 0 {
		i = s
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = bo + e*24 - 16
	P = 1 - e
Z:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bq == 0 {
		goto aa
	}
	i = 0 - P
d:
	*(*int32)(unsafe.Add(a, uint32(l))) = i
	aC = 0
	goto X
ab:
	L = bn + e<<4 - 8
	N = 1 - e
ac:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bp == 0 {
		goto ad
	}
	i = 0 - N
	goto d
Y:
	if e == 0 {
		i = s
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto ab
ad:
	ay = 1
	az = N + ay
	if az != ay {
		L = L - 16
		N = az
		goto ac
	}
	i = s
	goto d
aa:
	aA = 1
	aB = P + aA
	if aB != aA {
		O = O - 24
		P = aB
		goto Z
	}
	i = s
	goto d
E:
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	aF = aE + 8
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+17)))
	if br == 0 {
		w = aF
		goto k
	}
	Q = aF
	goto F
}
func Fn7167(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aY, w, af, aZ, ag, a0, ah, ai, a1, a2, e, aj, p, a3, a4, a5 int32
	var a6, a7, ak, al, am, an, ao, ap, a8, a9, A, B, C, aq, ar, ba int32
	var bb, bc, as, bd, D, at, au, av, aw, be, E, ax, bf, x, q, ay int32
	var bg, bh, bi, bj, bk, bl, bm, b, bn, r, c, h, bo, az, bp, F int32
	var G, bq, aA, br, H, I, bs, aB, f, aC, bt, bu, J, K, bv, aD int32
	var L, N, bw, aE, i, O, bx, by, bz, bA, aF, s, t, j, bB, aG int32
	var bC, P, Q, bD, aH, bE, R, S, bF, aI, y, aJ, k, u, aK, aL int32
	var bG, v, aM, d, l, bH, aN, T, bI, U, V, bJ, aO, W, bK, X int32
	var Y, bL, aP, g, aQ, aR, bM, bN, Z, aa, bO, aS, ab, ac, bP, aT int32
	var n, o, aU, aV, aW, bQ, ad, aX, bR, z, bS, ae int32
	var bT int64
	aY = m.G0
	w = aY - 16
	m.G0 = w
	af = 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aZ != af {
		goto s
	}
	ai = l0 + 48
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a1 == 10 {
		goto t
	}
	e = ai
u:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aj == 7 {
		goto v
	}
	al = aj
w:
	if al == 8 {
		goto x
	}
	am = 1
	an = e
	ao = 9
	ap = 6
y:
	Fn9525(m, ao, am, 0, ap, an)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
g:
	m.G0 = w + 16
	return
j:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bn == 0 {
		goto z
	}
	r = b + 32
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	az = bo & 4
	if az != 0 {
		goto A
	}
	if uint32(c) <= uint32(h) {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+16))
	H = h
	I = br + h*24 + 8
B:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bs != 0 {
		f = H
		goto k
	}
	aB = H + 1
	if c != aB {
		H = aB
		I = I + 24
		goto B
	}
b:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if O == 0 {
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, uint32(O)+12))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if by == 1 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+27)))
	if bA == 0 {
		goto g
	}
h:
	aF = 2
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = *(*int32)(unsafe.Add(a, uint32(r)))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aG = bB & 4
	if aG != 0 {
		goto C
	}
	if uint32(t) <= uint32(j) {
		k = s
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	R = j
	S = bE + j*24 + 8
D:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bF != 0 {
		y = R
		goto l
	}
	aI = R + 1
	if t != aI {
		R = aI
		S = S + 24
		goto D
	}
	k = s
c:
	u = k
E:
	if u == 0 {
		ae = aF
		goto m
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if aK == 12 {
		goto F
	}
	v = u
	aM = aK
G:
	if aM&255 == 0 {
		goto H
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if aU&65280 == 0 {
		z = v
		goto n
	}
	if aU&255 == 10 {
		goto I
	}
	ad = v
J:
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	bR = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = bR + 1
	z = ad
n:
	bS = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bT = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bT
	ae = bS
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae
	goto g
x:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[67]))
	if B == A {
		E = A
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aq == 1 {
		aw = C
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+24)))
	if ba&252 == 204 {
		goto K
	}
	D = C
	at = aq
L:
	switch at - 1 {
	case 0:
		aw = D
		goto p
	case 1:
		goto M
	default:
		E = A
	}
o:
	ax = E
N:
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	Fn8924(m, 0, 8192, 8909445, w)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if q == 0 {
		goto q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(ay) < 2 {
		goto q
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if bg&64 == 0 {
		goto O
	}
P:
	bh = Fn11278(m, q)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = bh
q:
	bj = *(*int32)(unsafe.Add(a, uint32(x)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+56))
	bl = m.T0[bk].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	b = bl
	goto j
i:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	b = a9
	goto j
s:
	ag = 1
	Fn9524(m, ag, ag)
	a = m.M
	a0 = m.ExcPending
	if a0 == 0 {
		ah = 0
		am = ah
		an = 0
		ao = af
		ap = ah
		goto y
	}
a:
	return
t:
	a2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	e = a2 + 8
	goto u
v:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(a3) < 2 {
		goto i
	}
	a4 = Fn11278(m, p)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if a6&64 != 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = a7 - 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ak == 7 {
		goto i
	}
	al = ak
	goto w
p:
	be = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	E = be + 16
	goto o
M:
	au = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if au != 0 {
		goto Q
	}
	av = 8675452
R:
	ax = av
	goto N
K:
	bb = *(*int32)(unsafe.Add(a, _consts[68]))
	bc = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	as = *(*int32)(unsafe.Add(a, uint32(bb+bc<<2)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	D = as
	at = bd
	goto L
Q:
	av = au + 16
	goto R
O:
	*(*int32)(unsafe.Add(a, uint32(q))) = ay - 1
	goto P
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
k:
	if uint32(c) <= uint32(f) {
		goto b
	}
	aC = c - 1
	if az != 0 {
		goto S
	}
	if f == aC {
		i = c
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = bu + f*24 + 32
	N = f + 1
T:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bw == 0 {
		goto U
	}
	i = N
d:
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	goto b
A:
	if uint32(c) <= uint32(h) {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = h
	G = bp + h<<4 + 8
V:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bq != 0 {
		f = F
		goto k
	}
	aA = F + 1
	if c != aA {
		F = aA
		G = G + 16
		goto V
	}
	goto b
W:
	J = bt + f<<4 + 24
	K = f + 1
X:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bv == 0 {
		goto Y
	}
	i = K
	goto d
S:
	if f == aC {
		i = c
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto W
Y:
	aD = K + 1
	if aD != c {
		J = J + 16
		K = aD
		goto X
	}
	i = c
	goto d
U:
	aE = N + 1
	if aE != c {
		L = L + 24
		N = aE
		goto T
	}
	i = c
	goto d
l:
	if uint32(t) <= uint32(y) {
		k = s
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aG != 0 {
		goto Z
	}
	k = aJ + y*24
	goto c
C:
	if uint32(t) <= uint32(j) {
		k = s
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	P = j
	Q = bC + j<<4 + 8
aa:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bD != 0 {
		y = P
		goto l
	}
	aH = P + 1
	if t != aH {
		P = aH
		Q = Q + 16
		goto aa
	}
	k = s
	goto c
Z:
	u = aJ + y<<4
	goto E
F:
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+8)))
	v = aL
	aM = bG
	goto G
H:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = *(*int32)(unsafe.Add(a, uint32(r)))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aN = bH & 4
	if aN != 0 {
		goto ab
	}
	W = -1
	if uint32(d) <= uint32(l) {
		o = W
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	X = l
	Y = bK + l*24 + 8
ac:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bL != 0 {
		g = X
		aQ = W
		goto r
	}
	aP = X + 1
	if d != aP {
		X = aP
		Y = Y + 24
		goto ac
	}
	o = W
e:
	if o == 0 {
		goto h
	}
	ae = aF
	goto m
r:
	if uint32(d) <= uint32(g) {
		o = aQ
		goto e
	}
	aR = d - 1
	if aN != 0 {
		goto ad
	}
	if g == aR {
		n = d
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = bN + g*24 + 32
	ac = g + 1
ae:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bP == 0 {
		goto af
	}
	n = ac
f:
	*(*int32)(unsafe.Add(a, uint32(r))) = n
	o = 0
	goto e
ab:
	T = -1
	if uint32(d) <= uint32(l) {
		o = T
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	U = l
	V = bI + l<<4 + 8
ag:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bJ != 0 {
		g = U
		aQ = T
		goto r
	}
	aO = U + 1
	if d != aO {
		U = aO
		V = V + 16
		goto ag
	}
	o = T
	goto e
ah:
	Z = bM + g<<4 + 24
	aa = g + 1
ai:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bO == 0 {
		goto aj
	}
	n = aa
	goto f
ad:
	if g == aR {
		n = d
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto ah
aj:
	aS = aa + 1
	if aS != d {
		Z = Z + 16
		aa = aS
		goto ai
	}
	n = d
	goto f
af:
	aT = ac + 1
	if aT != d {
		ab = ab + 24
		ac = aT
		goto ae
	}
	n = d
	goto f
I:
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	aW = aV + 8
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+17)))
	if bQ == 0 {
		z = aW
		goto n
	}
	ad = aW
	goto J
}
func Fn7168(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aO, t, Z, aP, aa, aQ, ab, ac, aR, aS, d, ad, l, aT, aU, aV int32
	var aW, aX, ae, af, ag, ah, ai, aj, aY, aZ, x, y, z, ak, al, a0 int32
	var a1, a2, am, a3, A, an, ao, ap, aq, a4, B, ar, a5, u, n, as int32
	var a6, a7, a8, a9, ba, bb, bc, b, bd, f, o, be, bf, C, D, bg int32
	var at, bh, E, F, bi, au, G, H, bj, bk, bl, bm, av, p, q, g int32
	var bn, aw, bo, I, J, bp, ax, bq, K, L, br, ay, v, az, h, r int32
	var aA, aB, bs, s, aC, c, i, bt, aD, N, bu, O, P, bv, aE, Q int32
	var bw, R, S, bx, aF, e, aG, aH, by, bz, T, U, bA, aI, V, W int32
	var bB, aJ, j, k, aK, aL, aM, bC, X, aN, bD, w, bE, Y int32
	var bF int64
	aO = m.G0
	t = aO - 16
	m.G0 = t
	Z = 1
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aP != Z {
		goto s
	}
	ac = l0 + 48
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aR == 10 {
		goto t
	}
	d = ac
u:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ad == 7 {
		goto v
	}
	af = ad
w:
	if af == 8 {
		goto x
	}
	ag = 1
	ah = d
	ai = 9
	aj = 6
y:
	Fn9525(m, ai, ag, 0, aj, ah)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
e:
	m.G0 = t + 16
	return
i:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bd == 0 {
		goto z
	}
	f = b + 32
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if be&4 != 0 {
		goto A
	}
	if o != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
j:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if H == 0 {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if bk == 1 {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(H)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+27)))
	if bm == 0 {
		goto e
	}
f:
	av = 2
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aw = bn & 4
	if aw != 0 {
		goto C
	}
	if uint32(q) <= uint32(g) {
		h = p
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = g
	L = bq + g*24 + 8
D:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if br != 0 {
		v = K
		goto k
	}
	ay = K + 1
	if q != ay {
		K = ay
		L = L + 24
		goto D
	}
	h = p
b:
	r = h
E:
	if r == 0 {
		Y = av
		goto l
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if aA == 12 {
		goto F
	}
	s = r
	aC = aA
G:
	if aC&255 == 0 {
		goto H
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aK&65280 == 0 {
		w = s
		goto m
	}
	if aK&255 == 10 {
		goto I
	}
	X = s
J:
	aN = *(*int32)(unsafe.Add(a, uint32(X)))
	bD = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = bD + 1
	w = X
m:
	bE = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bF
	Y = bE
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Y
	goto e
x:
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[67]))
	if y == x {
		B = x
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ak == 1 {
		aq = z
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+24)))
	if a0&252 == 204 {
		goto K
	}
	A = z
	an = ak
L:
	switch an - 1 {
	case 0:
		aq = A
		goto o
	case 1:
		goto M
	default:
		B = x
	}
n:
	ar = B
N:
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	Fn8924(m, 0, 8192, 8909445, t)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if n == 0 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(as) < 2 {
		goto p
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if a6&64 == 0 {
		goto O
	}
P:
	a7 = Fn11278(m, n)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = a7
p:
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+56))
	bb = m.T0[ba].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	b = bb
	goto i
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	b = aZ
	goto i
s:
	aa = 1
	Fn9524(m, aa, aa)
	a = m.M
	aQ = m.ExcPending
	if aQ == 0 {
		ab = 0
		ag = ab
		ah = 0
		ai = Z
		aj = ab
		goto y
	}
a:
	return
t:
	aS = *(*int32)(unsafe.Add(a, uint32(ac)))
	d = aS + 8
	goto u
v:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(aT) < 2 {
		goto g
	}
	aU = Fn11278(m, l)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if aW&64 != 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aX - 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ae == 7 {
		goto g
	}
	af = ae
	goto w
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	B = a4 + 16
	goto n
M:
	ao = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if ao != 0 {
		goto Q
	}
	ap = 8675452
R:
	ar = ap
	goto N
K:
	a1 = *(*int32)(unsafe.Add(a, _consts[68]))
	a2 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	am = *(*int32)(unsafe.Add(a, uint32(a1+a2<<2)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	A = am
	an = a3
	goto L
Q:
	ap = ao + 16
	goto R
O:
	*(*int32)(unsafe.Add(a, uint32(n))) = as - 1
	goto P
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	goto j
q:
	G = o
	goto h
B:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = 0
	F = bh + 8
S:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bi != 0 {
		G = E
		goto h
	}
	au = E + 1
	if o != au {
		E = au
		F = F + 24
		goto S
	}
	goto q
T:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = 0
	D = bf + 8
U:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bg != 0 {
		G = C
		goto h
	}
	at = C + 1
	if o != at {
		C = at
		D = D + 16
		goto U
	}
	goto q
A:
	if o != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto j
k:
	if uint32(q) <= uint32(v) {
		h = p
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aw != 0 {
		goto V
	}
	h = az + v*24
	goto b
C:
	if uint32(q) <= uint32(g) {
		h = p
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = g
	J = bo + g<<4 + 8
W:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bp != 0 {
		v = I
		goto k
	}
	ax = I + 1
	if q != ax {
		I = ax
		J = J + 16
		goto W
	}
	h = p
	goto b
V:
	r = az + v<<4
	goto E
F:
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+8)))
	s = aB
	aC = bs
	goto G
H:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aD = bt & 4
	if aD != 0 {
		goto X
	}
	Q = -1
	if uint32(c) <= uint32(i) {
		k = Q
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	R = i
	S = bw + i*24 + 8
Y:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bx != 0 {
		e = R
		aG = Q
		goto r
	}
	aF = R + 1
	if c != aF {
		R = aF
		S = S + 24
		goto Y
	}
	k = Q
c:
	if k == 0 {
		goto f
	}
	Y = av
	goto l
r:
	if uint32(c) <= uint32(e) {
		k = aG
		goto c
	}
	aH = c - 1
	if aD != 0 {
		goto Z
	}
	if e == aH {
		j = c
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	V = bz + e*24 + 32
	W = e + 1
aa:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bB == 0 {
		goto ab
	}
	j = W
d:
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	k = 0
	goto c
X:
	N = -1
	if uint32(c) <= uint32(i) {
		k = N
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = i
	P = bu + i<<4 + 8
ac:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bv != 0 {
		e = O
		aG = N
		goto r
	}
	aE = O + 1
	if c != aE {
		O = aE
		P = P + 16
		goto ac
	}
	k = N
	goto c
ad:
	T = by + e<<4 + 24
	U = e + 1
ae:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bA == 0 {
		goto af
	}
	j = U
	goto d
Z:
	if e == aH {
		j = c
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto ad
af:
	aI = U + 1
	if aI != c {
		T = T + 16
		U = aI
		goto ae
	}
	j = c
	goto d
ab:
	aJ = W + 1
	if aJ != c {
		V = V + 24
		W = aJ
		goto aa
	}
	j = c
	goto d
I:
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	aM = aL + 8
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+17)))
	if bC == 0 {
		w = aM
		goto m
	}
	X = aM
	goto J
}
func Fn7258(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b, i, K, j, L, k, l, N, n, o, p, q, O, f, P int32
	var r, s, Q, R, c, t, u, v, S, g, h, w, x, T, U, V int32
	var W, X, y, z, Y, A, B, Z, aa, ab, C, d, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, D, E, ap, F, G, aq, ar int32
	var as, H, e, at, I int32
	_, _, _ = ad, al, an
	J = m.G0
	b = J - 48
	m.G0 = b
	i = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != i {
		goto h
	}
	l = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 7 {
		goto i
	}
	n = 1
	o = 9
	p = l
	q = 6
j:
	Fn9525(m, o, n, 0, q, p)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
e:
	m.G0 = b + 48
	return
i:
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if P == r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if s == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = R
	t = s
k:
	u = c + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if v != 4 {
		goto l
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if S != 4 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = h + g
	if base.B2i32(g < 0) != base.B2i32(w < h) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
d:
	I = t - 1
	if I != 0 {
		c = c + (Q<<1&8 ^ 24)
		t = I
		goto k
	}
	goto e
h:
	j = 1
	Fn9524(m, j, j)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		k = 0
		n = k
		o = i
		p = 0
		q = k
		goto j
	}
c:
	return
f:
	af = Fn11647(m, l1, l1, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	if af != -1 {
		goto d
	}
	Fn9978(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	switch ai - 6 {
	case 0:
		goto n
	default:
	case 3:
		goto o
	}
g:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D == 10 {
		goto p
	}
	F = c
	G = D
q:
	switch G&255 - 2 {
	case 0, 1, 16:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto v
	case 6:
		goto w
	case 7:
		goto x
	case 8, 9, 13, 15:
		goto y
	case 10:
		goto z
	case 11:
		goto A
	case 12:
		goto B
	case 14:
		goto C
	case 17:
		goto D
	default:
		H = 8710061
	}
E:
	e = H
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = 8650978
	Fn8924(m, 0, 2, 8567502, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	goto d
F:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(x)+20))
	U = *(*int32)(unsafe.Add(a, uint32(T)+72))
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, x, b+32, 19)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if V != -1 {
		goto G
	}
H:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if y == 10 {
		goto I
	}
	A = c
	B = y
J:
	switch B&255 - 2 {
	case 0, 1, 16:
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
	case 7:
		goto Q
	case 8, 9, 13, 15:
		goto R
	case 10:
		goto S
	case 11:
		goto T
	case 12:
		goto U
	case 14:
		goto V
	case 17:
		goto W
	default:
		C = 8710061
	}
X:
	d = C
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8650978
	Fn8924(m, 0, 2, 8567502, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	goto d
l:
	switch v {
	case 0:
		goto d
	default:
		goto f
	case 8:
		goto F
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_add(base.F64_convert_i32_s(h), base.F64_convert_i32_s(g))
	goto d
Y:
	ad = Fn11647(m, l1, l1, b+32)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	goto d
G:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if X&254 == 4 {
		goto Y
	}
	goto H
K:
	C = 8704188
	goto X
R:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	d = 8493834
	goto b
V:
	d = 8894789
	goto b
U:
	d = 8890053
	goto b
O:
	d = 8414624
	goto b
T:
	d = 8837936
	goto b
S:
	d = 8838188
	goto b
Q:
	d = 8868385
	goto b
N:
	d = 8757634
	goto b
M:
	d = 8493975
	goto b
L:
	d = 8459706
	goto b
P:
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	d = ab + 16
	goto b
I:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	A = z + 8
	B = Y
	goto J
n:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	an = Fn11647(m, l1, l1, b+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	goto g
o:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	al = Fn11647(m, l1, l1, b+32)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	goto g
r:
	H = 8704188
	goto E
y:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	e = 8493834
	goto a
C:
	e = 8894789
	goto a
B:
	e = 8890053
	goto a
v:
	e = 8414624
	goto a
A:
	e = 8837936
	goto a
z:
	e = 8838188
	goto a
x:
	e = 8868385
	goto a
u:
	e = 8757634
	goto a
t:
	e = 8493975
	goto a
s:
	e = 8459706
	goto a
w:
	aq = *(*int32)(unsafe.Add(a, uint32(F)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	e = as + 16
	goto a
p:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	F = E + 8
	G = ap
	goto q
}
func Fn7259(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b, g, K, h, L, i, j, N, k, l, n, o, O, f, P int32
	var p, Q, R, c, q, r, s, S, t, u, v, w, T, U, V, W int32
	var X, x, y, Y, z, A, Z, aa, ab, B, d, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, C, D, ap, E, F, aq, ar, as int32
	var G, e, at, H int32
	var I int64
	_, _, _ = ad, al, an
	J = m.G0
	b = J - 48
	m.G0 = b
	g = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != g {
		goto h
	}
	j = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 7 {
		goto i
	}
	k = 6
	l = 9
	n = j
	o = 1
j:
	Fn9525(m, l, o, 0, k, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
e:
	m.G0 = b + 48
	return
i:
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	P = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	if P == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if p == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = R
	q = p
k:
	r = c + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if s != 4 {
		goto l
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if S != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	I = base.I64_extend_i32_s(t) * base.I64_extend_i32_s(u)
	v = base.I32_wrap_i64(I)
	if base.I32_wrap_i64(int64(uint64(I)>>32)) != v>>31 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
d:
	H = q - 1
	if H != 0 {
		c = c + (Q<<1&8 ^ 24)
		q = H
		goto k
	}
	goto e
h:
	h = 1
	Fn9524(m, h, h)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		i = 0
		k = i
		l = g
		n = 0
		o = i
		goto j
	}
c:
	return
f:
	af = Fn11652(m, l1, l1, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	if af != -1 {
		goto d
	}
	Fn9978(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	switch ai - 6 {
	case 0:
		goto n
	default:
	case 3:
		goto o
	}
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if C == 10 {
		goto p
	}
	E = c
	F = C
q:
	switch F&255 - 2 {
	case 0, 1, 16:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto v
	case 6:
		goto w
	case 7:
		goto x
	case 8, 9, 13, 15:
		goto y
	case 10:
		goto z
	case 11:
		goto A
	case 12:
		goto B
	case 14:
		goto C
	case 17:
		goto D
	default:
		G = 8710061
	}
E:
	e = G
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = 8663992
	Fn8924(m, 0, 2, 8567502, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	goto d
F:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(w)+20))
	U = *(*int32)(unsafe.Add(a, uint32(T)+72))
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, w, b+32, 19)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if V != -1 {
		goto G
	}
H:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if x == 10 {
		goto I
	}
	z = c
	A = x
J:
	switch A&255 - 2 {
	case 0, 1, 16:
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
	case 7:
		goto Q
	case 8, 9, 13, 15:
		goto R
	case 10:
		goto S
	case 11:
		goto T
	case 12:
		goto U
	case 14:
		goto V
	case 17:
		goto W
	default:
		B = 8710061
	}
X:
	d = B
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8663992
	Fn8924(m, 0, 2, 8567502, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	goto d
l:
	switch s {
	case 0:
		goto d
	default:
		goto f
	case 8:
		goto F
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_mul(base.F64_convert_i32_s(t), base.F64_convert_i32_s(u))
	goto d
Y:
	ad = Fn11652(m, l1, l1, b+32)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	goto d
G:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if X&254 == 4 {
		goto Y
	}
	goto H
K:
	B = 8704188
	goto X
R:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	d = 8493834
	goto b
V:
	d = 8894789
	goto b
U:
	d = 8890053
	goto b
O:
	d = 8414624
	goto b
T:
	d = 8837936
	goto b
S:
	d = 8838188
	goto b
Q:
	d = 8868385
	goto b
N:
	d = 8757634
	goto b
M:
	d = 8493975
	goto b
L:
	d = 8459706
	goto b
P:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	d = ab + 16
	goto b
I:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	z = y + 8
	A = Y
	goto J
n:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	an = Fn11652(m, l1, l1, b+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	goto g
o:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	al = Fn11652(m, l1, l1, b+32)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	goto g
r:
	G = 8704188
	goto E
y:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	e = 8493834
	goto a
C:
	e = 8894789
	goto a
B:
	e = 8890053
	goto a
v:
	e = 8414624
	goto a
A:
	e = 8837936
	goto a
z:
	e = 8838188
	goto a
x:
	e = 8868385
	goto a
u:
	e = 8757634
	goto a
t:
	e = 8493975
	goto a
s:
	e = 8459706
	goto a
w:
	aq = *(*int32)(unsafe.Add(a, uint32(E)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	e = as + 16
	goto a
p:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	E = D + 8
	F = ap
	goto q
}
func Fn7268(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bu, j, aj, bv, ak, bw, al, bx, am, an, ao, ap, by, b, bz, bA int32
	var bB, bC, k, aq, bD, bE, bF, ar, bG, as, bH, at, au, l, bI, bJ int32
	var av, A, B, aw, C, ax, bK, bL, bM, ay, bN, az, bO, aA, aB, n int32
	var bP, bQ, aC, D, E, aD, i, bR, bS, bT, aE, bU, aF, bV, aG, aH int32
	var o, bW, bX, aI, F, G, aJ, bY, bZ, e, b0, aK, b1, b2, b3, aL int32
	var b4, aM, b5, aN, aO, p, b6, b7, aP, H, I, aQ, b8, f, aR, b9 int32
	var ca, J, K, cb, aS, L, aT, q, r, cc, aU, cd, ce, aV, N, aW int32
	var O, P, aX, s, aY, cf, cg, ch, aZ, ci, a0, cj, a1, a2, t, ck int32
	var cl, a3, Q, R, a4, d, S, u, cm, T, U, h, a5, V, a6, W int32
	var a7, X, a8, a9, ba, Y, cn, bb, Z, bc, bd, v, co, g, w, be int32
	var cp, cq, cr, bf, cs, bg, ct, bh, bi, x, cu, cv, bj, aa, ab, bk int32
	var cw, cx, ac, ad, cy, bl, ae, bm, y, z, cz, bn, cA, cB, bo, af int32
	var bp, ag, ah, bq, br int32
	var c, bs, ai, bt float64
	_, _ = b9, cw
	bu = m.G0
	j = bu - 16
	m.G0 = j
	aj = 2
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bv != aj {
		goto E
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bx == 7 {
		goto F
	}
	am = 6
	an = aj
	ao = l0 - -64
	ap = 9
G:
	Fn9525(m, ap, an, 0, am, ao)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
a:
	m.G0 = j + 16
	return
F:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch bz - 1 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto L
	case 5:
		goto M
	default:
	case 8:
		goto N
	}
	Fn9532(m, 1, 8810398, 0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	goto a
E:
	ak = 2
	Fn9524(m, ak, ak)
	a = m.M
	bw = m.ExcPending
	if bw == 0 {
		al = 0
		am = al
		an = al
		ao = 0
		ap = 1
		goto G
	}
b:
	return
M:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	S = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < S {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if S <= 47 {
		goto O
	}
P:
	T = d + 16
	U = j + 12
	h = 0
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	V = base.B2i32(a5 == 45)
	a6 = T + V
	W = int32(*(*int8)(unsafe.Add(a, uint32(a6))))
	if base.B2i32(W == 48)&base.B2i32(2 <= uint32(u)) != 0 {
		g = h
		goto c
	}
	a7 = u - V
	if 10 < a7 {
		g = h
		goto c
	}
	if base.B2i32(a7 == 10)&base.B2i32(51 <= W) != 0 {
		g = h
		goto c
	}
	X = W - 48
	*(*int32)(unsafe.Add(a, uint32(U))) = X
	if a5 == 45 {
		goto Q
	}
	a8 = 1
R:
	if u != a8 {
		goto S
	}
	v = X
T:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if co == 45 {
		goto U
	}
	if v < 0 {
		g = h
		goto c
	}
V:
	g = 1
c:
	if g == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)+12))
	be = 0
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if cp&4 != 0 {
		goto W
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+(ct|w)<<2)))
	if bh == -1 {
		aa = be
		goto e
	}
	bi = bh
X:
	x = bi + bg
	cu = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if cu != w {
		goto n
	}
	cv = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if cv != 0 {
		goto n
	}
	ab = x
o:
	bq = ab
Y:
	if bq != 0 {
		goto Z
	}
	br = 2
aa:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = br
	goto a
K:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aY = 0
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if cf&4 != 0 {
		goto ab
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+(cj|s)<<2)))
	if a1 == -1 {
		Q = aY
		goto f
	}
	a2 = a1
ac:
	t = a2 + a0
	ck = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if ck != s {
		goto p
	}
	cl = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if cl != 0 {
		goto p
	}
	R = t
q:
	if R != 0 {
		goto ad
	}
	a4 = 2
ae:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a4
	goto a
H:
	Fn11863(m, 8192, 8940184, 0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aR == 0 {
		goto af
	}
	J = aR
ag:
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(K+(cb|J)<<2)))
	if aS == -1 {
		goto ah
	}
	L = aS + K
	aT = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if aT == f {
		O = L
		goto r
	}
	q = L
	r = aT
ai:
	cc = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if cc != J {
		goto g
	}
	if r == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aU != cd {
		goto g
	}
	ce = Fn27942(m, r+16, f+16, aU)
	a = m.M
	if ce == 0 {
		O = q
		goto r
	}
g:
	aV = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aV == -1 {
		goto aj
	}
	N = aV + K
	aW = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if aW != f {
		q = N
		r = aW
		goto ai
	}
	O = N
r:
	P = O
s:
	if P != 0 {
		goto ak
	}
	aX = 2
al:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aX
	goto a
L:
	c = *(*float64)(unsafe.Add(a, uint32(l0)+48))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(c)<<1) {
		goto am
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto an
	}
	e = base.I32_trunc_sat_f64_s(c)
t:
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		goto h
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto h
	}
	if base.F64_eq(c, base.F64_convert_i32_s(e)) != 0 {
		goto h
	}
	Fn11643(m, c)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
h:
	aK = 0
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if b1&4 != 0 {
		goto ao
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+(b5|e)<<2)))
	if aN == -1 {
		H = aK
		goto i
	}
	aO = aN
ap:
	p = aO + aM
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if b6 != e {
		goto u
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if b7 != 0 {
		goto u
	}
	I = p
v:
	if I != 0 {
		goto aq
	}
	aQ = 2
ar:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aQ
	goto a
I:
	i = 0
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bR&4 != 0 {
		goto as
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+(bV|i)<<2)))
	if aG == -1 {
		F = i
		goto j
	}
	aH = aG
at:
	o = aH + aF
	bW = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bW != i {
		goto w
	}
	bX = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if bX != 0 {
		goto w
	}
	G = o
x:
	if G != 0 {
		goto au
	}
	aJ = 2
av:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aJ
	goto a
J:
	C = 1
	ax = 0
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bK&4 != 0 {
		goto aw
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(az+(bO|C)<<2)))
	if aA == -1 {
		D = ax
		goto k
	}
	aB = aA
ax:
	n = aB + az
	bP = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if bP != C {
		goto y
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if bQ != 0 {
		goto y
	}
	E = n
z:
	if E != 0 {
		goto ay
	}
	aD = 2
az:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aD
	goto a
N:
	Fn10087(m, l0+48)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	k = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	aq = 0
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bD&4 != 0 {
		goto aA
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	at = *(*int32)(unsafe.Add(a, uint32(as+(bH|k)<<2)))
	if at == -1 {
		A = aq
		goto l
	}
	au = at
aB:
	l = au + as
	bI = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bI != k {
		goto A
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if bJ != 0 {
		goto A
	}
	B = l
B:
	if B != 0 {
		goto aC
	}
	aw = 2
aD:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aw
	goto a
l:
	B = A
	goto B
aA:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(k) < uint32(bE) {
		goto aE
	}
aF:
	B = 0
	goto B
aE:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ar = bF + k<<4
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+8)))
	if bG != 0 {
		A = ar
		goto l
	}
	goto aF
aG:
	A = aq
	goto l
A:
	av = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if av != -1 {
		au = av
		goto aB
	}
	goto aG
aC:
	aw = 3
	goto aD
k:
	E = D
	goto z
aw:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(C) < uint32(bL) {
		goto aH
	}
aI:
	E = 0
	goto z
aH:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ay = bM + 16
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+8)))
	if bN != 0 {
		D = ay
		goto k
	}
	goto aI
aJ:
	D = ax
	goto k
y:
	aC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aC != -1 {
		aB = aC
		goto ax
	}
	goto aJ
ay:
	aD = 3
	goto az
j:
	G = F
	goto x
as:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(i) < uint32(bS) {
		goto aK
	}
aL:
	G = 0
	goto x
aK:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aE = bT + 0
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+8)))
	if bU != 0 {
		F = aE
		goto j
	}
	goto aL
aM:
	F = i
	goto j
w:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aI != -1 {
		aH = aI
		goto at
	}
	goto aM
au:
	aJ = 3
	goto av
am:
	Fn11644(m, c)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	e = 0
	goto t
an:
	Fn11644(m, c)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	bs = float64(4.294967296e+09)
	ai = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), bs)), c)
	if base.F64_lt(ai, float64(0)) != 0 {
		goto aN
	}
	bt = ai
aO:
	e = base.I32_trunc_sat_f64_u(bt)
	goto t
aN:
	bt = base.F64_add(base.F64_ceil(ai), bs)
	goto aO
i:
	I = H
	goto v
ao:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(e) < uint32(b2) {
		goto aP
	}
aQ:
	I = 0
	goto v
aP:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aL = b3 + e<<4
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+8)))
	if b4 != 0 {
		H = aL
		goto i
	}
	goto aQ
aR:
	H = aK
	goto i
u:
	aP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aP != -1 {
		aO = aP
		goto ap
	}
	goto aR
aq:
	aQ = 3
	goto ar
af:
	b9 = Fn11765(m, f)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = ca
	goto ag
ah:
	P = 0
	goto s
aj:
	P = 0
	goto s
ak:
	aX = 3
	goto al
f:
	R = Q
	goto q
ab:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(s) < uint32(cg) {
		goto aS
	}
aT:
	R = 0
	goto q
aS:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aZ = ch + s<<4
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+8)))
	if ci != 0 {
		Q = aZ
		goto f
	}
	goto aT
aU:
	Q = aY
	goto f
p:
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if a3 != -1 {
		a2 = a3
		goto ac
	}
	goto aU
ad:
	a4 = 3
	goto ae
d:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bk == 0 {
		goto aV
	}
	ac = bk
aW:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(ad+(cy|ac)<<2)))
	if bl == -1 {
		goto aX
	}
	ae = bl + ad
	bm = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if bm == d {
		ag = ae
		goto C
	}
	y = ae
	z = bm
aY:
	cz = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if cz != ac {
		goto m
	}
	if z == 0 {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bn != cA {
		goto m
	}
	cB = Fn27942(m, z+16, d+16, bn)
	a = m.M
	if cB == 0 {
		ag = y
		goto C
	}
m:
	bo = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if bo == -1 {
		goto aZ
	}
	af = bo + ad
	bp = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if bp != d {
		y = af
		z = bp
		goto aY
	}
	ag = af
C:
	ah = ag
D:
	bq = ah
	goto Y
O:
	if S != 45 {
		goto d
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((cm-58)&255) < 246 {
		goto d
	}
	goto P
Q:
	a8 = 2
	goto R
S:
	a9 = V ^ -1 + u
	ba = X
	Y = a6 + 1
a0:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bb = (cn - 48) & 255
	if 9 < uint32(bb) {
		g = h
		goto c
	}
	Z = ba*10 + bb
	*(*int32)(unsafe.Add(a, uint32(U))) = Z
	bc = 1
	bd = a9 - bc
	if bd != 0 {
		a9 = bd
		ba = Z
		Y = Y + bc
		goto a0
	}
	v = Z
	goto T
U:
	if v-1 < 0 {
		g = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 0 - v
	goto V
e:
	ab = aa
	goto o
W:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(w) < uint32(cq) {
		goto a1
	}
a2:
	ab = 0
	goto o
a1:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bf = cr + w<<4
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+8)))
	if cs != 0 {
		aa = bf
		goto e
	}
	goto a2
a3:
	aa = be
	goto e
n:
	bj = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if bj != -1 {
		bi = bj
		goto X
	}
	goto a3
aV:
	cw = Fn11765(m, d)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = cx
	goto aW
aX:
	ah = 0
	goto D
aZ:
	ah = 0
	goto D
Z:
	br = 3
	goto aa
}
func Fn7657(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, P, e, r, Q, s, R, t, k, S, T, u, v, U, w, x int32
	var y, z, V, g, b, h, A, W, X, B, l, C, i, c, D, d int32
	var Y, Z, aa, E, F, ab, ac, ad, G, H, n, I, ae, o, p, J int32
	var af, ag, ah, K, ai, L, N, aj, j, ak, al, am, an, ao, O, f int32
	_ = af
	q = 0
	P = m.G0
	e = P - 32
	m.G0 = e
	r = 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Q != r {
		goto g
	}
	k = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S == 6 {
		goto h
	}
	u = 1
	v = Fn9542(m, k, u)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if v != 0 {
		g = v
		goto c
	}
	w = u
	x = 9
	y = k
	z = 4
i:
	Fn9525(m, x, w, 0, z, y)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	m.G0 = e + 32
	return
c:
	b = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if b == 0 {
		goto j
	}
	h = 0
k:
	A = h + g
	W = int32(*(*uint8)(unsafe.Add(a, uint32(A+16))))
	if W == 28 {
		goto l
	}
m:
	B = h + 1
	if b != B {
		h = B
		goto k
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
g:
	s = 1
	Fn9524(m, s, s)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		t = 0
		w = t
		x = r
		y = q
		z = t
		goto i
	}
a:
	return
h:
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	g = T
	goto c
f:
	if uint32(b) <= uint32(l) {
		goto e
	}
	C = g + 16
	i = l
	c = q
n:
	D = i + 5
	if uint32(b) <= uint32(D) {
		f = c
		goto b
	}
	d = i + C
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Y != 28 {
		f = c
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	E = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	if E < 0 {
		goto o
	}
	H = E << 8
	n = D
	I = 4
p:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(I+d))))
	o = ae | H
	if uint32(b) < uint32(o) {
		f = c
		goto b
	}
	p = o + n
	if uint32(b) < uint32(p) {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	J = 16
	af = Fn9111(m, e+J, J, 8948845, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if c != 0 {
		goto q
	}
	K = Fn11253(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	L = K
r:
	N = e + 16
	aj = Fn27955(m, N)
	a = m.M
	j = Fn11294(m, L, N, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if al == 1 {
		goto s
	}
t:
	Fn9593(m, j, n+C, o)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	O = c + 1
	if uint32(p) < uint32(b) {
		i = p
		c = O
		goto n
	}
	f = O
b:
	if f != 0 {
		goto d
	}
	goto e
j:
	l = 0
	goto f
l:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(A+17))))
	if uint32((X-1)&255) < 2 {
		l = h
		goto f
	}
	goto m
o:
	F = i + 9
	if uint32(b) <= uint32(F) {
		f = c
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	G = 8
	H = ab<<16 | ac<<24 | ad<<(uint(G)%32)
	n = F
	I = G
	goto p
q:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = ah
	goto r
s:
	am = Fn11253(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	goto t
}
func Fn7902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, i, c, v, q, w, j, l, b, e, x, y, n, z, A, B int32
	var C, D, E, F, r, o, G, H, I, d, s, p, J, f, K, L int32
	var h, N, O, g, P, t, Q, R, k int32
	u = m.G0
	i = u - 256
	m.G0 = i
	c = Fn9488(m, 4, l1, 24)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	q = l1 << 2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	Fn7831(m, l2, l3, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	j = c + 16
	if l1 != 0 {
		goto e
	}
	p = j
f:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(J)
	f = p - j
	if uint32(q) <= uint32(f) {
		goto g
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if K&64 != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L != 1 {
		goto d
	}
	h = Fn9490(m, c, 1, f, 24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = O & -513
	k = h
c:
	m.G0 = i + 256
	return k
b:
	return 0
e:
	l = l0
	b = j
h:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i+e))))
	if x != 0 {
		goto i
	}
	n = b
j:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(e)
	d = n + 1
a:
	s = l + 1
	if uint32(s) < uint32(l0+l1) {
		l = s
		b = d
		goto h
	}
	p = d
	goto f
k:
	switch e - 7 {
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
	case 6:
		goto r
	default:
	}
	r = 7
	o = 48
	G = e&r | o
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(G)
	H = int32(uint32(e)>>6) | o
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(H)
	I = int32(uint32(e)>>3)&r | o
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(I)
	d = b + 4
	goto a
i:
	y = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(y)
	if uint32((e-127)&255) <= 160 {
		goto k
	}
	n = b + 1
	goto j
q:
	F = 102
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(F)
	d = b + 2
	goto a
m:
	E = 98
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(E)
	d = b + 2
	goto a
p:
	D = 118
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(D)
	d = b + 2
	goto a
l:
	C = 97
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(C)
	d = b + 2
	goto a
r:
	B = 114
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(B)
	d = b + 2
	goto a
n:
	A = 116
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(A)
	d = b + 2
	goto a
o:
	z = 110
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(z)
	d = b + 2
	goto a
g:
	k = c
	goto c
d:
	g = Fn9485(m, f&-8+24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	t = f + 1
	if t != 0 {
		goto s
	}
t:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Q&64 != 0 {
		k = g
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = R - 1
	k = g
	goto c
s:
	base.MemoryCopy(m, g+16, j, t)
	goto t
}
func Fn7922(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, J, d, K, q, L, j, N, O, r, s, P, b, k, Q, t int32
	var u, R, S, v, w, x, y, z, A, B, T, U, e, V, l, W int32
	var X, Y, c, Z, C, f, aa, D, E, g, n, o, ab, F, h, G int32
	var H, i, I, ac int32
	p = 0
	J = m.G0
	d = J - 16
	m.G0 = d
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != 2 {
		goto g
	}
	j = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 6 {
		goto h
	}
	r = 1
	s = Fn9542(m, j, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if s != 0 {
		b = s
		goto d
	}
	y = 9
	z = j
	A = r
	B = 4
i:
	Fn9525(m, y, A, 0, B, z)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
a:
	m.G0 = d + 16
	return
e:
	if e < 0 {
		goto j
	}
	if e != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	goto a
m:
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = U
	goto e
f:
	y = x
	z = v
	A = w
	B = 0
	goto i
g:
	q = 2
	Fn9524(m, q, q)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		v = p
		w = p
		x = 1
		goto f
	}
b:
	return
d:
	k = l0 - -64
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Q == 4 {
		goto n
	}
	u = 2
	R = Fn9548(m, k, d+12, u)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R != 0 {
		goto m
	}
	v = k
	w = u
	x = 9
	goto f
h:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	b = O
	goto d
n:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	e = t
	goto e
j:
	Fn9533(m, 2, 9211118, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
o:
	if e == 1 {
		goto p
	}
	c = Fn9499(m, l, e, 24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e * l
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa&512 | 22
	D = 16
	E = b + D
	g = c + D
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = f * n
	if f == C {
		goto q
	}
	if f != 0 {
		goto r
	}
s:
	if uint32(o) <= uint32(f) {
		goto c
	}
	F = g + o
	h = f + g
t:
	G = h - g
	H = F - h
	if G < H {
		goto u
	}
	i = H
v:
	if i != 0 {
		goto w
	}
x:
	I = h + i
	if uint32(I) < uint32(F) {
		h = I
		goto t
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(c+o)+16)) = uint8(ac)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l != 0 {
		goto o
	}
	goto l
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if X&64 == 0 {
		Y = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = Y + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
q:
	if n == 0 {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	base.MemoryFill(m, g, ab, n)
	goto c
r:
	base.MemoryCopy(m, g, E, f)
	goto s
u:
	i = G
	goto v
w:
	base.MemoryCopy(m, h, g, i)
	goto x
}
func Fn8433(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, r, e, K, L, N, s, O, P, Q, R, b, t, S, u, T int32
	var h, v, U, V, l, c, W, X, n, d, Y, o, Z, w, aa, x int32
	var ab, i, y, ac, ad, j, ae, p, af, ag, z, ah, ai, aj, A, ak int32
	var B, al, f, C, am, an, q, k, ao, ap, D, aq, E, F, G, ar int32
	var H, g, I int32
	_ = W
	J = m.G0
	r = 16
	e = J - r
	m.G0 = e
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	N = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	if L == 8 {
		goto h
	}
	s = 0
i:
	O = Fn9561(m, K, s, 9067766, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == -1 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	b = *(*int32)(unsafe.Add(a, uint32(R-8)))
	if b == 0 {
		goto j
	}
	u = 0
	T = m.G0
	h = T - 16
	m.G0 = h
	if b != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 9348680
	c = 0
	W = Fn12213(m, c, c, c, c, c, 25, 1, 3, c, c, c, c, c, 8580213, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	g = -1
c:
	m.G0 = h + 16
	if g == -1 {
		goto l
	}
	I = 3
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
f:
	m.G0 = e + 16
	return
h:
	s = l0 + r
	goto i
a:
	return
j:
	t = 0
	Fn11869(m, t, 8490453, t)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto f
g:
	g = H + E
	goto c
e:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ao == 0 {
		goto n
	}
	E = k
o:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if F == 0 {
		goto p
	}
	G = Fn12597(m, F)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if 0 <= G {
		H = G
		goto g
	}
	goto b
q:
	n = l
	d = u
r:
	if n == 0 {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)+8))
	o = Y
t:
	if o == 0 {
		k = d
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)+4))
	switch Z - 1 {
	case 0, 1, 2:
		goto u
	case 3, 4:
		goto v
	case 5:
		goto w
	case 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto x
	case 15:
		goto y
	default:
		f = d
	}
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if C == 0 {
		goto z
	}
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	q = an
A:
	if q != 0 {
		n = q
		d = f
		goto r
	}
	k = f
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v == 0 {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	l = V
C:
	if l != 0 {
		goto q
	}
	k = u
	goto e
B:
	l = 0
	goto C
s:
	o = 0
	goto t
y:
	B = Fn13128(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if B < 0 {
		goto b
	}
	f = B + d
	goto d
x:
	A = Fn13127(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if A < 0 {
		goto b
	}
	f = A + d
	goto d
w:
	i = -1
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if y == 0 {
		goto D
	}
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	j = ad
E:
	if j == 0 {
		g = i
		goto c
	}
	if j == 0 {
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)+8))
	p = ae
G:
	if p == 0 {
		g = i
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if af != 6 {
		g = i
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	z = Fn12618(m, ag, 9154432)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if z < 0 {
		g = i
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn12525(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = d + z
	goto d
v:
	x = Fn13126(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if x < 0 {
		goto b
	}
	f = x + d
	goto d
u:
	w = Fn13125(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if w < 0 {
		goto b
	}
	f = w + d
	goto d
D:
	j = 0
	goto E
F:
	p = 0
	goto G
z:
	q = 0
	goto A
n:
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	D = Fn12618(m, ap, 9355080)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if D < 0 {
		goto b
	}
	E = D + k
	goto o
p:
	H = 0
	goto g
l:
	I = 2
	goto m
}
func Fn8681(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, p, q, r, e, s, d, f, t, u, v int32
	var w, c, g, x, y, h, i, z, A, B int32
	var C, D, E, F, G, H, I, J, K, L, N, O, P int64
	_, _, _ = q, x, A
	j = m.G0
	b = j - 128
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != 0 {
		goto d
	}
e:
	m.G0 = b + 128
	return 0
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l&640 != 512 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	q = m.T0[o].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 409, 8983058, 0, 9297557, 8960415, b+112)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if e == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d = s
	f = e * 24
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if t != 0 {
		goto g
	}
c:
	h = 24
	i = f - h
	if i != 0 {
		d = d + h
		f = i
		goto f
	}
a:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = Fn9230(m, z, 3)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		goto e
	}
b:
	return 0
g:
	u = *(*int32)(unsafe.Add(a, uint32(d+20)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int64)(unsafe.Add(a, uint32(c)))
	D = *(*int64)(unsafe.Add(a, uint32(c)+32))
	E = *(*int64)(unsafe.Add(a, uint32(c)+64))
	F = *(*int64)(unsafe.Add(a, uint32(c)+96))
	G = *(*int64)(unsafe.Add(a, uint32(c)+8))
	H = *(*int64)(unsafe.Add(a, uint32(c)+16))
	I = *(*int64)(unsafe.Add(a, uint32(c)+24))
	J = *(*int64)(unsafe.Add(a, uint32(c)+40))
	K = *(*int64)(unsafe.Add(a, uint32(c)+48))
	L = *(*int64)(unsafe.Add(a, uint32(c)+56))
	N = *(*int64)(unsafe.Add(a, uint32(c)+72))
	O = *(*int64)(unsafe.Add(a, uint32(c)+80))
	P = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(b+104))) = P
	*(*int64)(unsafe.Add(a, uint32(b+96))) = O
	*(*int64)(unsafe.Add(a, uint32(b+88))) = N
	*(*int64)(unsafe.Add(a, uint32(b+80))) = L
	*(*int64)(unsafe.Add(a, uint32(b+72))) = K
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = J
	*(*int64)(unsafe.Add(a, uint32(b+56))) = I
	*(*int64)(unsafe.Add(a, uint32(b+48))) = H
	*(*int64)(unsafe.Add(a, uint32(b+40))) = G
	*(*int64)(unsafe.Add(a, uint32(b+32))) = F
	*(*int64)(unsafe.Add(a, uint32(b+24))) = E
	g = 16
	*(*int64)(unsafe.Add(a, uint32(b+g))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(b))) = u + g
	x = m.T0[w].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 412, 8983058, -1, 9297557, 8429006, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn9083(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, I, ah, o, ai, J, K, aj, L, N, p, O, ak, al, k int32
	var am, an, P, ao, Q, c, d, q, r, e, s, f, t, u, v, w int32
	var x, R, S, T, y, U, z, A, V, W, l, n, B, C, D, E int32
	var X, Y, Z, F, aa, G, ab, ac, ad, g, H, ae, b, af, ap, aq int32
	var ag, ar, h, as, at int32
	var au, av int64
	_ = ao
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 5119 < uint32(i) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		o = j
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if I == j {
		o = j
		goto b
	}
	if i != 0 {
		goto h
	}
i:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = ah
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if ai&1 != 0 {
		goto j
	}
	J = 300
k:
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[71])))
	if 0 < K {
		goto l
	}
m:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = aj - L
	if N <= 0 {
		goto a
	}
	p = N
	O = L
n:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, _consts[72]))
	k = m.T0[al].(func(*base.Module, int32, int32) int32)(m, ak+O, p)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto o
	}
	if k <= 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = an + k
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = P
	ao = 25634432
	av = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, _consts[73])) = av + base.I64_extend_i32_u(k)
	Q = p - k
	if 0 < Q {
		p = Q
		O = P
		goto n
	}
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = Fn27941(m, d, r, e)
	a = m.M
	if s == 0 {
		goto p
	}
	f = s
q:
	t = d - f + e
	if c < t {
		goto r
	}
	u = t
s:
	v = 0
	if u == v {
		z = v
		goto c
	}
	w = q
	x = f
	R = u
t:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if S == T {
		goto u
	}
	z = S - T
c:
	if z != 0 {
		goto v
	}
	W = 0
	if l2 == W {
		goto d
	}
	l = s
w:
	n = d - l + e
	if c < n {
		goto x
	}
	B = n
y:
	C = 0
	if B == C {
		G = C
		goto e
	}
	D = q
	E = l
	X = B
z:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if Y == Z {
		goto A
	}
	G = Y - Z
e:
	ab = 0
	if base.B2i32(G == ab)&base.B2i32(c <= n) == ab {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
d:
	g = f - d
	H = W
f:
	if g == 0 {
		goto C
	}
	ae = 5119
	if uint32(ae) <= uint32(g) {
		goto D
	}
	b = g
E:
	if b != 0 {
		goto F
	}
G:
	af = l1 + b
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(ap)
	if H != 0 {
		h = b
		goto g
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(af-1))))
	if aq != 13 {
		h = b
		goto g
	}
	ag = b - 1
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+ag))) = uint8(ar)
	h = ag
g:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = as - h
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = at + h
	return h
h:
	base.MemoryCopy(m, j, I, i)
	goto i
j:
	J = 408
	goto k
l:
	au = *(*int64)(unsafe.Add(a, _consts[73]))
	if base.I64_extend_i32_u(K) < au {
		goto a
	}
	goto m
o:
	return 0
p:
	g = e
	H = 1
	goto f
r:
	u = c
	goto s
u:
	y = 1
	U = R - y
	if U != 0 {
		w = w + y
		x = x + y
		R = U
		goto t
	}
	z = v
	goto c
v:
	A = 1
	V = Fn27941(m, f+A, r, t-A)
	a = m.M
	if V != 0 {
		f = V
		goto q
	}
	g = e
	H = A
	goto f
x:
	B = c
	goto y
A:
	F = 1
	aa = X - F
	if aa != 0 {
		D = D + F
		E = E + F
		X = aa
		goto z
	}
	G = C
	goto e
B:
	ac = 1
	ad = Fn27941(m, l+ac, r, n-ac)
	a = m.M
	if ad != 0 {
		l = ad
		goto w
	}
	goto d
C:
	return 0
D:
	b = ae
	goto E
F:
	base.MemoryCopy(m, l1, d, b)
	goto G
}
func Fn9274(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, c, h, i, j, k, l, d int32
	_ = i
	e = m.G0
	b = e - 16
	m.G0 = b
	f = Fn27955(m, l0)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[51]))
	c = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	i = Fn11285(m, 25634988, c, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if k&64 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	d = l - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d != 0 {
		goto b
	}
	Fn27978(m, c)
	a = m.M
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn9349(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, x, f, y, g, z, A, d, B, h, C, D, i, E, j int32
	var F, G, k, H, I, J, l, K, n, L, N, o, p, O, P, q int32
	var Q, R, S, T, U, r, V, s, W, X, e, Y, t, Z, u, aa int32
	var ab, ac, ad, ae, af, ag, v, ah, w, ai, aj int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if b == 254 {
		goto b
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if c == 255 {
		goto b
	}
	if b == 255 {
		goto k
	}
	if c == 254 {
		goto l
	}
	k = 253
	if base.B2i32(b != k)&base.B2i32(c != k) == 0 {
		goto m
	}
	o = 252
	if base.B2i32(b != o)&base.B2i32(c != o) == 0 {
		goto n
	}
	ac = Fn9352(m, l0, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto b
	}
	ae = Fn9351(m, l0, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != -1 {
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if ag == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ah - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn11795(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 254
b:
	return
k:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if x == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	g = y - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn11795(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if h&65280 == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
	return
a:
	return
l:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if D == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	j = E - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn11795(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 254
	return
m:
	H = Fn9351(m, l0, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != -1 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if J == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	n = K - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn11795(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 254
	return
n:
	if l2 == 0 {
		goto o
	}
g:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if Y == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	u = Z - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn11795(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 254
	return
o:
	p = -1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if O != 252 {
		e = p
		goto i
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if P != 252 {
		e = p
		goto i
	}
	q = Fn11253(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9353(m, q, R, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if U == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	s = V - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn11795(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 508
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	e = 0
i:
	if e != -1 {
		goto b
	}
	goto g
	goto g
}
func Fn9406(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, e, G, f, H, I, J, g, h, i, j, d int32
	var K, L, N, O, P, Q, R, S, k, b, l, n, o, p, q, r int64
	var s, t, u, c, v, w, x, y, z, A, B, C, D, E int64
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch F - 7 {
	case 0:
		goto c
	default:
		d = 0
	case 4:
		goto d
	case 5:
		goto e
	case 6:
		goto f
	case 9:
		goto g
	}
a:
	return d
b:
	return 0
h:
	k = 7382928537225225588
	b = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	l = 56
	n = 65280
	o = 40
	p = 16711680
	q = 24
	r = 4278190080
	s = 8
	t = b<<(uint(l)%64) | b&n<<(uint(o)%64) | (b&p<<(uint(q)%64) | b&r<<(uint(s)%64)) | (int64(uint64(b)>>(uint(s)%64))&r | int64(uint64(b)>>(uint(q)%64))&p | (int64(uint64(b)>>(uint(o)%64))&n | int64(uint64(b)>>(uint(l)%64))))
	if t == k {
		goto i
	}
	D = t
	E = k
j:
	if uint64(D) < uint64(E) {
		goto k
	}
	h = 1
l:
	i = h
m:
	if i != 0 {
		goto n
	}
	j = 4
o:
	d = j
	goto a
e:
	R = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	S = int64(*(*uint32)(unsafe.Add(a, uint32(l0+24))))
	if R^8387223540435154278|(S^1735549279) == 0 {
		goto p
	}
	g = 0
q:
	return g
f:
	P = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int64)(unsafe.Add(a, uint32(l0+21)))
	if P^7887331678378423654|(Q^8315740999501313390) != 0 {
		goto h
	}
	return 4
d:
	N = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int64)(unsafe.Add(a, uint32(l0+19)))
	return base.B2i32(N^7162263159186809444|(O^7310597164893758815) == 0)
g:
	K = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int64)(unsafe.Add(a, uint32(l0+24)))
	if K^7594869303379518823|(L^8318818622741177710) != 0 {
		goto b
	}
	return 1
c:
	e = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = l0 + 19
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if G^1920235621|(H^1952670066) == 0 {
		d = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if I^1886220131|(J^1952670064) == 0 {
		d = e
		goto a
	}
	goto b
p:
	g = 4
	goto q
i:
	u = 7450489111559956339
	c = *(*int64)(unsafe.Add(a, uint32(l0+21)))
	v = 56
	w = 65280
	x = 40
	y = 16711680
	z = 24
	A = 4278190080
	B = 8
	C = c<<(uint(v)%64) | c&w<<(uint(x)%64) | (c&y<<(uint(z)%64) | c&A<<(uint(B)%64)) | (int64(uint64(c)>>(uint(B)%64))&A | int64(uint64(c)>>(uint(z)%64))&y | (int64(uint64(c)>>(uint(x)%64))&w | int64(uint64(c)>>(uint(v)%64))))
	if C == u {
		i = 0
		goto m
	}
	D = C
	E = u
	goto j
k:
	h = -1
	goto l
n:
	j = 0
	goto o
}
func Fn9864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, w, x, g, f, l, y, n, h, z, A, d, B, C, D, i int32
	var o, j, E, F, e, G, H, p, q, I, J, K, L, N, O, k int32
	var P, Q, R, S, T, U, V, W, r, X, Y, Z, aa, ab, ac, ad int32
	var ae, s, b int32
	var af, ag, t, ah, ai, u, aj, ak, v float64
	c = 0
	if base.B2i32(l0 != 53)&base.B2i32(l0 != 8) == c {
		goto g
	}
	if 12 < uint32(l0) {
		b = c
		goto a
	}
	if int32(1)<<(uint(l0)%32)&7934 == 0 {
		b = c
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if g != 7 {
		goto h
	}
	if l0 != 1 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if y != 7 {
		goto c
	}
	b = c
a:
	return b
d:
	return 0
c:
	b = 1
	goto a
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if w == 7 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	return base.B2i32(x == 7)
e:
	if i == 6 {
		goto i
	}
j:
	p = l0 & 14
	if base.B2i32(p != 6)&base.B2i32(2 < uint32(l)) == 0 {
		goto k
	}
l:
	switch l0 - 4 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	case 8:
		goto o
	}
	if p != 6 {
		goto d
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ab == 4 {
		goto p
	}
	ad = Fn11633(m, l2, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	s = ad
q:
	if 0 <= s {
		goto d
	}
	goto c
f:
	n = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = int32(*(*int8)(unsafe.Add(a, uint32(h)+16)))
	if 57 < z {
		b = n
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d = 0
	B = Fn11629(m, h+16, A, d, d, d, d, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == 0 {
		b = n
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	i = D
	goto e
r:
	if g != 6 {
		i = f
		goto e
	}
	goto f
h:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if f == 7 {
		goto c
	}
	l = l0 - 9
	if 2 < uint32(l) {
		goto r
	}
	if g != 6 {
		i = f
		goto e
	}
	if f != 6 {
		goto f
	}
	b = c
	goto a
b:
	return 0
i:
	o = 1
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = int32(*(*int8)(unsafe.Add(a, uint32(j)+16)))
	if 57 < E {
		b = o
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e = 0
	G = Fn11629(m, j+16, F, e, e, e, e, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G == 0 {
		b = o
		goto a
	}
	goto j
k:
	q = 1
	I = Fn9863(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == 0 {
		b = q
		goto a
	}
	K = Fn9863(m, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		b = q
		goto a
	}
	goto l
o:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if X == 5 {
		goto s
	}
	ai = Fn11645(m, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	u = ai
t:
	if base.F64_ne(u, float64(0)) != 0 {
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if Z == 5 {
		goto u
	}
	ak = Fn11645(m, l2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	v = ak
v:
	if base.F64_lt(v, float64(0)) == 0 {
		goto d
	}
	goto c
n:
	k = 1
	P = Fn9863(m, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == 0 {
		b = k
		goto a
	}
	R = Fn9863(m, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R == 0 {
		b = k
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if T == 4 {
		goto w
	}
	V = Fn11633(m, l2, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	r = V
x:
	if r == 0 {
		b = k
		goto a
	}
	goto d
m:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if N == 5 {
		goto y
	}
	ag = Fn11645(m, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	t = ag
z:
	if base.F64_ne(t, float64(0)) != 0 {
		goto d
	}
	goto c
y:
	af = *(*float64)(unsafe.Add(a, uint32(l2)))
	t = af
	goto z
w:
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = U
	goto x
s:
	ah = *(*float64)(unsafe.Add(a, uint32(l1)))
	u = ah
	goto t
u:
	aj = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = aj
	goto v
p:
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = ac
	goto q
}
func Fn10321(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, N, O, P, f, k, l, Q, d, n, o, p, R, q, r, s int32
	var t, u, S, T, g, v, U, w, x, V, W, y, X, Y, h, Z int32
	var aa, ab, b, z, ac, ad, A, ae, af, ag, B, ah, ai, c, C, D int32
	var E, aj, i, F, ak, e, al, G, H, I, am, j, an, J, ao, K int32
	var ap, aq, ar, as int32
	var at int64
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + P
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if k == 12 {
		goto h
	}
	d = f
	n = k
i:
	o = n & 255
	if o != 8 {
		goto j
	}
	q = d
k:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + s
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if u == 0 {
		goto l
	}
	g = t
	v = u
m:
	if v&255 != 6 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	b = 0
	z = U
o:
	ac = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	A = m.T0[ad].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, z, O, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if af&64 != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	B = ag - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto c
	}
	Fn9438(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ai == 0 {
		goto b
	}
	if A == 0 {
		goto b
	}
	c = A
p:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C&65280 == 0 {
		e = c
		goto d
	}
	if C&255 == 10 {
		goto q
	}
	i = c
r:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ak + 1
	e = i
d:
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0+G))) = at
	H = al
	I = G
s:
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = H
b:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if an == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	K = ao - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11795(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
e:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = m.G0
	m.G0 = as + 32
	return ar + 56
g:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	h = Fn11641(m, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if h != 0 {
		b = h
		z = h
		goto o
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa&6 == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = 0
	I = ab
	goto s
f:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + w
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if V != 0 {
		goto t
	}
	Fn10097(m, w, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	y = 25636024
u:
	Fn10314(m, d, y, l1, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Y == 0 {
		goto b
	}
	c = 25636024
	goto p
h:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	d = l
	n = Q
	goto i
j:
	if o != 10 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if R != 8 {
		goto f
	}
	q = p + 8
	goto k
l:
	Fn10097(m, s, l0)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		T = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
		g = 25636024
		v = T
		goto m
	}
a:
	return 0
t:
	y = x
	goto u
q:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = D + 8
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D)+17)))
	if aj == 0 {
		e = E
		goto d
	}
	i = E
	goto r
}
func Fn10408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, D, E, F, G, g, t, b, h, H, i, j, I, o, p, c int32
	var J, K, L, N, O, d, P, Q, R, u, S, k, v, T, U, l int32
	var q, w, r, V, W, e, s, x, y, X, Y, f, n, z, A, B int32
	var Z int64
	C = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	E = Fn10101(m, l0, l2, int32(uint32(D)>>31), 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto e
	}
	B = 25636024
f:
	return B
a:
	return 0
e:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if G != 10 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if t&1 == 0 {
		goto g
	}
	b = t & -2
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 1 {
		goto h
	}
	i = b + 8
	if h == 0 {
		p = i
		goto c
	}
	j = i
i:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if I == l0 {
		p = j
		goto c
	}
	o = j + 4
	if uint32(o) < uint32(i+h<<2) {
		j = o
		goto i
	}
	p = o
c:
	c = h - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	J = *(*int32)(unsafe.Add(a, uint32(i+c<<2)))
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	if uint32(c) < 4 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if K != c<<2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c << 1
	L = Fn9486(m, b, c<<3+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = L | 1
b:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if O != 10 {
		goto j
	}
	if l1 == l2 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	k = u
	v = S + 1
l:
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if T != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	l = k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if q != 0 {
		goto p
	}
	A = l0
q:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = A
	B = l1
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	goto b
h:
	Fn9438(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	goto b
j:
	d = Fn9460(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 778
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Z
	k = d
	v = 2
	goto l
k:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = R
	goto o
m:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = U
	goto n
p:
	w = 1
	if q&w == 0 {
		goto r
	}
	e = q & -2
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if s != x {
		f = e
		n = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s << 1
	y = Fn9486(m, e, s<<3+8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	f = y
	n = Y
d:
	z = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = n + z
	*(*int32)(unsafe.Add(a, uint32(f+n<<2)+8)) = l0
	A = f | z
	goto q
r:
	r = Fn9459(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(r))) = 17179869185
	f = r
	n = w
	goto d
}
func Fn10437(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, i, j, x, y, z, A, k, l, B, b, n, C, D, o, p int32
	var d, E, F, G, H, I, J, K, L, N, O, c, P, e, Q, q int32
	var R, r, S, T, U, s, V, f, W, X, Y, Z, t, aa, ab, u int32
	var ac, ad, g int32
	var h, ae, v float64
	_, _ = z, Y
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + w
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j == 3 {
		goto g
	}
	if uint32(j) <= 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = i
i:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if n != 10 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	b = ab + 8
	goto i
g:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = 3
	return l1 + 28
c:
	return g
e:
	ac = Fn10119(m, l0, u)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	g = ac
	goto c
h:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+y)+8)) = 2
	z = 25491588
	A = *(*int32)(unsafe.Add(a, _consts[75]))
	k = A - 1
	*(*int32)(unsafe.Add(a, _consts[75])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto k
	}
l:
	B = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if B == 1 {
		u = l
		goto e
	}
	g = l
	goto c
k:
	*(*int32)(unsafe.Add(a, _consts[75])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
m:
	u = f
	goto e
j:
	switch n - 3 {
	case 0:
		goto b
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
t:
	c = 0
a:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if Q == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	r = R - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11795(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
f:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + U
	if c != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 2
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = V
v:
	W = *(*int32)(unsafe.Add(a, _consts[29]))
	if W != 0 {
		goto w
	}
	Y = 25491588
	Z = *(*int32)(unsafe.Add(a, _consts[75]))
	t = Z - 1
	*(*int32)(unsafe.Add(a, _consts[75])) = t
	if t == 0 {
		goto x
	}
y:
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if aa != 1 {
		g = f
		goto c
	}
	goto m
s:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	c = base.B2i32(O != 0)
	goto a
r:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+72))
	if J == 3283 {
		goto z
	}
	K = Fn11660(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	c = K
	goto a
q:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	c = base.B2i32(G != 0)
	goto a
b:
	c = 1
	goto a
p:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if 1 < uint32(p) {
		goto b
	}
	d = 0
	if p == d {
		c = d
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if E == 48 {
		c = d
		goto a
	}
	goto b
o:
	h = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(h, h) != 0 {
		goto A
	}
	v = h
B:
	if base.F64_ne(v, float64(0)) != 0 {
		goto b
	}
	goto t
n:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	c = base.B2i32(C != 0)
	goto a
A:
	Fn11636(m, 18)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		ae = *(*float64)(unsafe.Add(a, uint32(b)))
		v = ae
		goto B
	}
d:
	return 0
z:
	c = 1
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 3
	f = l1 + 28
	goto v
w:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	return X
x:
	*(*int32)(unsafe.Add(a, _consts[75])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto y
}
func Fn10440(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, i, j, x, y, z, k, l, A, B, b, n, C, D, o, p int32
	var d, E, F, G, H, I, J, K, L, N, O, c, P, e, Q, q int32
	var R, r, S, T, U, s, V, f, W, X, Y, Z, t, aa, ab, u int32
	var ac, ad, g int32
	var h, ae, v float64
	_, _ = y, Y
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + w
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j == 3 {
		goto g
	}
	if uint32(j) <= 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = i
i:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if n != 10 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	b = ab + 8
	goto i
c:
	return g
e:
	ac = Fn10119(m, l0, u)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	g = ac
	goto c
g:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = 3
	y = 25491588
	z = *(*int32)(unsafe.Add(a, _consts[75]))
	k = z - 1
	*(*int32)(unsafe.Add(a, _consts[75])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto k
	}
l:
	A = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if A == 1 {
		u = l
		goto e
	}
	g = l
	goto c
k:
	*(*int32)(unsafe.Add(a, _consts[75])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
h:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+B)+8)) = 2
	return l1 + 28
m:
	u = f
	goto e
j:
	switch n - 3 {
	case 0:
		goto b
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
t:
	c = 0
a:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if Q == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	r = R - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11795(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
f:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + U
	if c != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 2
	f = l1 + 28
v:
	W = *(*int32)(unsafe.Add(a, _consts[29]))
	if W != 0 {
		goto w
	}
	Y = 25491588
	Z = *(*int32)(unsafe.Add(a, _consts[75]))
	t = Z - 1
	*(*int32)(unsafe.Add(a, _consts[75])) = t
	if t == 0 {
		goto x
	}
y:
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if aa != 1 {
		g = f
		goto c
	}
	goto m
s:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	c = base.B2i32(O != 0)
	goto a
r:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+72))
	if J == 3283 {
		goto z
	}
	K = Fn11660(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	c = K
	goto a
q:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	c = base.B2i32(G != 0)
	goto a
b:
	c = 1
	goto a
p:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if 1 < uint32(p) {
		goto b
	}
	d = 0
	if p == d {
		c = d
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if E == 48 {
		c = d
		goto a
	}
	goto b
o:
	h = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(h, h) != 0 {
		goto A
	}
	v = h
B:
	if base.F64_ne(v, float64(0)) != 0 {
		goto b
	}
	goto t
n:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	c = base.B2i32(C != 0)
	goto a
A:
	Fn11636(m, 18)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		ae = *(*float64)(unsafe.Add(a, uint32(b)))
		v = ae
		goto B
	}
d:
	return 0
z:
	c = 1
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 3
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = V
	goto v
w:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	return X
x:
	*(*int32)(unsafe.Add(a, _consts[75])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto y
}
func Fn10585(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ao, c, ap, K, aq, s, ar, d, h, L, as, e, t, k, at, u int32
	var v, i, N, w, O, x, P, y, Q, R, S, z, au, T, A, U int32
	var V, l, av, g, aw, ax, ay, az, aA, aB, b, W, aC, aD, B, C int32
	var aE, X, D, Y, n, o, aF, Z, aG, aH, aa, E, ab, F, p, aI int32
	var j, aJ, aK, aL, ac, aM, ad, aN, ae, af, q, aO, aP, ag, G, aQ int32
	var H, aR, f, ah, ai, aj, aS, I, ak, aT, r, aU, al, aV, aW, J int32
	var aX, am, aY, an, aZ, a0, a1 int32
	var a2 int64
	_ = aC
	ao = m.G0
	c = ao - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = l0 + ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if ar == 7 {
		goto m
	}
	Fn10583(m, s, K, l1, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
n:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = l0 + aW
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	if aX == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	aY = *(*int32)(unsafe.Add(a, uint32(am)))
	an = aY - 1
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	if an != 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn11795(m, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return a1 + 28
c:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ah&65280 == 0 {
		r = f
		goto h
	}
	if ah&255 == 10 {
		goto o
	}
	I = f
p:
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	aT = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aT + 1
	r = I
h:
	a2 = *(*int64)(unsafe.Add(a, uint32(r)))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = l0 + aU
	aV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(al))) = a2
	goto n
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aJ&4 != 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+(aN|j)<<2)))
	if ae != -1 {
		goto r
	}
s:
	G = 0
t:
	if G != 0 {
		f = G
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = aQ
i:
	Fn10080(m, H)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	f = 25636024
	goto c
j:
	f = 25636024
	goto c
d:
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if W == 0 {
		goto u
	}
	B = W
v:
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(C+(aE|B)<<2)))
	if X == -1 {
		goto w
	}
	D = X + C
	Y = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if Y == b {
		F = D
		goto k
	}
	n = D
	o = Y
x:
	aF = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aF != B {
		goto f
	}
	if o == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Z != aG {
		goto f
	}
	aH = Fn27942(m, o+16, b+16, Z)
	a = m.M
	if aH == 0 {
		F = n
		goto k
	}
f:
	aa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aa == -1 {
		goto y
	}
	E = aa + C
	ab = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if ab != b {
		n = E
		o = ab
		goto x
	}
	F = E
k:
	p = F
l:
	if p != 0 {
		f = p
		goto c
	}
	Fn10082(m, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	goto j
m:
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	h = K
z:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if L != 4 {
		goto A
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = as
	goto e
B:
	ax = Fn10089(m, d, h, c, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	switch ax - 4 {
	case 0:
		goto C
	default:
		goto j
	case 2:
		goto D
	}
E:
	goto B
F:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	h = aw + 8
	goto z
G:
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	t = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < t {
		b = e
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t <= 47 {
		goto H
	}
I:
	u = e + 16
	v = c + 12
	i = 0
	N = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	w = base.B2i32(N == 45)
	O = u + w
	x = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	if base.B2i32(x == 48)&base.B2i32(2 <= uint32(k)) != 0 {
		g = i
		goto a
	}
	P = k - w
	if 10 < P {
		g = i
		goto a
	}
	if base.B2i32(P == 10)&base.B2i32(51 <= x) != 0 {
		g = i
		goto a
	}
	y = x - 48
	*(*int32)(unsafe.Add(a, uint32(v))) = y
	if N == 45 {
		goto J
	}
	Q = 1
K:
	if k != Q {
		goto L
	}
	l = y
M:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if av == 45 {
		goto N
	}
	if l < 0 {
		g = i
		goto a
	}
O:
	g = 1
a:
	if g != 0 {
		goto e
	}
	b = e
	goto d
A:
	switch L - 6 {
	case 0:
		goto G
	default:
		goto E
	case 4:
		goto F
	}
H:
	if t != 45 {
		b = e
		goto d
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((at-58)&255) < 246 {
		b = e
		goto d
	}
	goto I
J:
	Q = 2
	goto K
L:
	R = w ^ -1 + k
	S = y
	z = O + 1
P:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	T = (au - 48) & 255
	if 9 < uint32(T) {
		g = i
		goto a
	}
	A = S*10 + T
	*(*int32)(unsafe.Add(a, uint32(v))) = A
	U = 1
	V = R - U
	if V != 0 {
		R = V
		S = A
		z = z + U
		goto P
	}
	l = A
	goto M
N:
	if l-1 < 0 {
		g = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0 - l
	goto O
C:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aA
	goto e
D:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	b = az
	goto d
b:
	return 0
u:
	aC = Fn11765(m, b)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = aD
	goto v
w:
	p = 0
	goto l
y:
	p = 0
	goto l
q:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aK) <= uint32(j) {
		H = j
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ac = aL + j<<4
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+8)))
	if aM == 0 {
		H = j
		goto i
	}
	f = ac
	goto c
r:
	af = ae
Q:
	q = af + ad
	aO = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aO != j {
		goto R
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if aP == 0 {
		G = q
		goto t
	}
R:
	ag = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ag != -1 {
		af = ag
		goto Q
	}
	goto s
o:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = ai + 8
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+17)))
	if aS == 0 {
		r = aj
		goto h
	}
	I = aj
	goto p
}
func Fn10780(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, O, P, Q, c, R, k, u, v, S, l, w, x, T, U, V int32
	var W, X, y, Y, Z, aa, ab, b, ac, ad, ae, af, ag, n, ah, ai int32
	var z, aj, ak, al, A, B, f, am, C, an, o, p, D, E, F, g int32
	var G, h, H, ao, q, i, j, ap, I, aq, ar, J, K, L, r, as int32
	var s, at, au, d, N, av, aw, ax, e, ay int32
	t = 0
	O = m.G0
	m.G0 = O - 32
	P = m.G0
	if P < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0+Q)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + R
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if u != 6 {
		goto i
	}
	l = k
j:
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if x == 0 {
		goto k
	}
	T = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, w)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	b = T
l:
	if b == 0 {
		goto m
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ag != 2 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if n&1 != 0 {
		goto n
	}
	z = n
o:
	if z != 0 {
		goto e
	}
	Fn10109(m, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
e:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ak&16 != 0 {
		q = c
		i = t
		goto f
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if al != 8 {
		goto g
	}
	A = 776
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if c == f {
		goto p
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if am&1 != 0 {
		goto q
	}
	F = f
r:
	g = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.B2i32(g == c)
	if g == c {
		h = G
		goto c
	}
	if g != 0 {
		F = g
		goto r
	}
	h = G
c:
	H = h
s:
	if H == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = ao
	i = A
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+44))
	I = j + ap + 3
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aq != 1 {
		goto t
	}
	L = I
u:
	r = L << 4
	as = *(*int32)(unsafe.Add(a, _consts[77]))
	s = *(*int32)(unsafe.Add(a, _consts[78]))
	if uint32(as-s) < uint32(r) {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = s + r
	d = s
	N = i
w:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = av
	e = l1 + 28
b:
	ay = m.G0
	m.G0 = ay + 32
	return e
h:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aa = Fn11576(m, c, w, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	b = aa
	goto l
d:
	y = 0
	Fn11869(m, y, 8757181, y)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = Z
	goto b
x:
	Fn10093(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[29]))
	if W == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = X
	goto b
i:
	switch u {
	case 0:
		goto x
	default:
		goto d
	case 10:
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if S != 6 {
		goto d
	}
	l = v + 8
	goto j
a:
	return 0
m:
	ac = *(*int32)(unsafe.Add(a, _consts[29]))
	if ac == 0 {
		goto y
	}
z:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = af
	goto b
y:
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn10083(m, c, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto z
n:
	ah = *(*int32)(unsafe.Add(a, _consts[79]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+n)))
	z = ai
	goto o
g:
	Fn10084(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = ax
	goto b
p:
	q = B
	i = A
	goto f
q:
	C = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if C == 0 {
		goto A
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)+288))
	o = an
	p = C - 1
B:
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	E = base.B2i32(D == c)
	if D == c {
		h = E
		goto c
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto B
	}
	h = E
	goto c
A:
	H = 0
	goto s
t:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(J) < uint32(j) {
		goto C
	}
	K = j
D:
	L = ar + I - K
	goto u
C:
	K = J
	goto D
v:
	at = Fn10053(m, r)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	d = at
	N = i | 262144
	goto w
}
func Fn11539(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, b, j, p, F, G, d, H, q, I, J, K, f, r, L, N int32
	var O, s, P, t, Q, u, v, g, R, S, w, k, l, T, U, h int32
	var V, W, X, Y, Z, x, i, aa, y, e, z, ab, ac, n, o, A int32
	var ad, ae, af, B, C, ag, ah, ai, aj, ak, al, am, an, D, ao, ap int32
	var aq, ar, as, at, au, av, c int32
	var aw int64
	_, _ = K, W
	E = m.G0
	b = E - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(j)+228))
	if p == 0 {
		goto g
	}
	i = 0
	Fn10032(m, p, l0, j, b+16, i, i, i, i)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if y == 10 {
		goto h
	}
	B = y
i:
	C = B & 255
	if C != 7 {
		goto j
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if ak == 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(ao) <= 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	Fn11796(m, b+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = aq
b:
	m.G0 = b + 32
	return c
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	at = *(*int32)(unsafe.Add(a, uint32(as)+56))
	au = m.T0[at].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	c = au
	goto b
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(F) < 1073741824 {
		goto m
	}
	G = m.G0
	d = G - 16
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if H&-1073741824 == 1073741824 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	Y = Fn11537(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	x = Y
o:
	m.G0 = d + 16
	c = x
	goto b
n:
	q = Fn11253(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if J&64 != 0 {
		goto p
	}
	h = l0
q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = V + 1
	W = Fn11290(m, q, 8871603, 8, d)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 1
		x = q
		goto o
	}
a:
	return 0
p:
	K = 25636660
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	L = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if L&4 != 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, _consts[81]))
	Q = *(*int32)(unsafe.Add(a, _consts[82]))
	u = *(*int32)(unsafe.Add(a, uint32(t+(Q|f)<<2)))
	if u == -1 {
		k = r
		goto c
	}
	v = u
s:
	g = v + t
	R = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if R != f {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if S != 0 {
		goto d
	}
	l = g
e:
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	h = U
	goto q
c:
	l = k
	goto e
r:
	N = *(*int32)(unsafe.Add(a, _consts[83]))
	if uint32(f) < uint32(N) {
		goto t
	}
u:
	l = 0
	goto e
t:
	O = *(*int32)(unsafe.Add(a, _consts[81]))
	s = O + f<<4
	P = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if P != 0 {
		k = s
		goto c
	}
	goto u
v:
	k = r
	goto c
d:
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if w != -1 {
		v = w
		goto s
	}
	goto v
w:
	Fn11865(m, 1, 8414330, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z == 1 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z - 1
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	A = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	ad = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	if A&65280 == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ae + 1
f:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	B = af
	goto i
x:
	aw = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	Fn9481(m, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto f
j:
	if C != 1 {
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	Fn11863(m, 8192, 8937604, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	ai = Fn11253(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = ai
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	am = Fn11278(m, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c = am
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	c = D
	goto b
}
func Fn11587(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, i, P, s, c, Q, R, S, T, U, V, W, t, X, u, v int32
	var Y, Z, w, aa, ab, f, ac, ad, ae, af, x, d, ag, ah, ai, aj int32
	var ak, al, j, am, y, z, A, an, ao, B, ap, aq, ar, p, g, as int32
	var at, au, av, k, C, aw, ax, ay, D, az, E, aA, F, G, l, aB int32
	var aC, H, q, r, aD, aE, aF, I, e, aG, aH, aI, aJ, aK, aL, n int32
	var aM, J, K, L, aN, aO, N, aP, aQ, aR, aS, aT, aU, aV, o, h int32
	var aW, aX, b int32
	_, _, _ = ap, av, aP
	O = m.G0
	i = O - 16
	m.G0 = i
	switch l1 - 1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2, 3, 4:
		goto d
	default:
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(P)+80))
	if s == 0 {
		goto d
	}
	c = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l0, i+12)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if c == 0 {
		b = c
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if R != 0 {
		b = c
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if S&64 != 0 {
		b = c
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
	b = c
a:
	m.G0 = i + 16
	return b
m:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(au) < 1073741824 {
		goto e
	}
	av = 25636660
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = 0
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if aw&4 != 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, _consts[81]))
	aA = *(*int32)(unsafe.Add(a, _consts[82]))
	F = *(*int32)(unsafe.Add(a, uint32(E+(aA|k)<<2)))
	if F == -1 {
		q = C
		goto c
	}
	G = F
o:
	l = G + E
	aB = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aB != k {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if aC != 0 {
		goto f
	}
	r = l
g:
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+40)))
	if aE&8 == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = *(*int32)(unsafe.Add(a, uint32(aF)+56))
	if I == 2075 {
		goto p
	}
	K = l0
	L = I
q:
	aN = m.T0[L].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	o = aN
h:
	if o != 0 {
		h = o
		goto i
	}
	b = 0
	goto a
l:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = *(*int32)(unsafe.Add(a, uint32(af)+56))
	if x == 2075 {
		goto r
	}
	z = l0
	A = x
s:
	an = m.T0[A].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	p = an
t:
	if p != 0 {
		g = p
		goto j
	}
	b = 0
	goto a
d:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U)+280))
	if V != 0 {
		goto u
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	f = m.T0[ab].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if f == 0 {
		goto v
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ad&64 != 0 {
		b = f
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
	b = f
	goto a
b:
	return 0
u:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(W) < 1073741824 {
		u = l0
		goto k
	}
	t = Fn11492(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if t != 0 {
		u = t
		goto k
	}
	w = 23159960
w:
	b = w
	goto a
k:
	v = 0
	Y = Fn11723(m, u, v, v, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	w = Y
	goto w
v:
	b = 0
	goto a
j:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if as&64 != 0 {
		b = g
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = at + 1
	b = g
	goto a
x:
	B = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if B != 0 {
		g = B
		goto j
	}
	ap = Fn11534(m, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+24))
	p = ar
	goto t
r:
	d = l0
y:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ag&-1073741824 != 1073741824 {
		goto x
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if ah&64 != 0 {
		goto z
	}
	j = d
A:
	am = *(*int32)(unsafe.Add(a, uint32(j)+20))
	y = *(*int32)(unsafe.Add(a, uint32(am)+56))
	if y == 2075 {
		d = j
		goto y
	}
	z = j
	A = y
	goto s
z:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = Fn11325(m, 25636660, ai)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	j = al
	goto A
i:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aW&64 != 0 {
		b = h
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aX + 1
	b = h
	goto a
e:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+56))
	aU = m.T0[aT].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	o = aU
	goto h
c:
	r = q
	goto g
n:
	ax = *(*int32)(unsafe.Add(a, _consts[83]))
	if uint32(k) < uint32(ax) {
		goto B
	}
C:
	r = 0
	goto g
B:
	ay = *(*int32)(unsafe.Add(a, _consts[81]))
	D = ay + k<<4
	az = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if az != 0 {
		q = D
		goto c
	}
	goto C
D:
	q = C
	goto c
f:
	H = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if H != -1 {
		G = H
		goto o
	}
	goto D
E:
	N = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if N != 0 {
		h = N
		goto i
	}
	aP = Fn11534(m, e)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+24))
	o = aR
	goto h
p:
	e = l0
F:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aG&-1073741824 != 1073741824 {
		goto E
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if aH&64 != 0 {
		goto G
	}
	n = e
H:
	aM = *(*int32)(unsafe.Add(a, uint32(n)+20))
	J = *(*int32)(unsafe.Add(a, uint32(aM)+56))
	if J == 2075 {
		e = n
		goto F
	}
	K = n
	L = J
	goto q
G:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = Fn11325(m, 25636660, aI)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	n = aL
	goto H
}
func Fn11600(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, E, F, G, H, b, I, J, i, K, p, d, q, r, L, N int32
	var O, j, s, P, Q, t, R, u, c, k, f, v, S, T, U, w int32
	var g, x, y, V, z, W, l, e, X, Y, Z, aa, ab, ac, ad, A int32
	var ae, af, ag, ah, ai, aj, B, ak, n, al, am, h, C, an, D, ao int32
	var ap int32
	_, _, _ = P, aa, ah
	o = 0
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < o {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	b = m.T0[H].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[29]))
	if J != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	if K&32 == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if p == 0 {
		goto e
	}
	d = b + 44
	q = p
	r = o
g:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d-4))))
	if L != 0 {
		goto h
	}
	j = q
i:
	s = r + 1
	if uint32(s) < uint32(j) {
		d = d + 16
		q = j
		r = s
		goto g
	}
e:
	P = 25636348
	Q = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, _consts[84])) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if t == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	u = 0
	c = R
	k = t - 1
	f = u
	v = u
j:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if S&4 != 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = U
	g = T
	x = f
	y = c + 24
l:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch V {
	case 0:
		goto m
	default:
		l = c
	case 10:
		goto n
	}
o:
	if g == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+24))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, g, l, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
d:
	aj = *(*int32)(unsafe.Add(a, _consts[29]))
	if aj != 0 {
		goto c
	}
m:
	if k == 0 {
		goto c
	}
	c = y
	k = k - 1
	f = x
	v = g
	goto j
f:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ap = m.G0
	m.G0 = ap + 32
	return b
a:
	return 0
b:
	goto q
h:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = N | 2
	O = *(*int32)(unsafe.Add(a, uint32(i)+24))
	j = O
	goto i
c:
	*(*int32)(unsafe.Add(a, _consts[84])) = Q
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n)+18)))
	if al&32 == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if am == 0 {
		goto b
	}
	h = b + 44
	C = 0
r:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = an & -3
	D = C + 1
	ao = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if uint32(D) < uint32(ao) {
		h = h + 16
		C = D
		goto r
	}
	goto b
s:
	B = 0
	Fn11869(m, B, 8549184, B)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
k:
	w = f
	g = v
	x = f + 1
	y = c + 16
	goto l
n:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if W != 1 {
		goto s
	}
	l = z + 8
	goto o
p:
	e = Fn11639(m, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, e, l, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ac&64 != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	A = ad - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto d
	}
	Fn9438(m, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn11772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, g, w, x, b, y, z, Y, Z, aa, ab, ac, ad, ae, af, e int32
	var A, B, C, h, D, c, d, ag, i, E, ah, j, F, ai, k, G int32
	var aj, l, H, ak, n, I, al, J, K, am, o, L, N, an, O, P int32
	var p, ao, q, ap, r, s, t, Q, R, S, u, T, v, U, f, aq int32
	var V, ar, as, at, W int32
	_ = as
	X = m.G0
	g = X - 16
	m.G0 = g
	w = 5381
	if 8 <= uint32(l1) {
		goto j
	}
	D = l1
	c = l0
	d = w
k:
	switch D - 1 {
	case 0:
		J = c
		K = d
		goto a
	case 1:
		n = c
		I = d
		goto b
	case 2:
		l = c
		H = d
		goto c
	case 3:
		k = c
		G = d
		goto d
	case 4:
		j = c
		F = d
		goto e
	case 5:
		i = c
		E = d
		goto f
	case 6:
		goto l
	default:
		o = d
	}
m:
	L = o | -2147483648
	N = *(*int32)(unsafe.Add(a, _consts[85]))
	an = *(*int32)(unsafe.Add(a, _consts[86]))
	O = *(*int32)(unsafe.Add(a, uint32(N+(o|an)<<2)))
	if O != -1 {
		goto n
	}
o:
	f = Fn9436(m, l1&-8+24)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	V = f + 16
	if l1 != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = L
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+V))) = uint8(ar)
	*(*int64)(unsafe.Add(a, uint32(f))) = 2018634629121
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	as = Fn11284(m, 25641180, f, g)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto g
	}
	W = f
r:
	m.G0 = g + 16
	return W
j:
	x = l1
	b = l0
	y = w
s:
	z = 7
	Y = int32(*(*int8)(unsafe.Add(a, uint32(b+z))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(b+6))))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(b+5))))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(b+4))))
	ac = int32(*(*int8)(unsafe.Add(a, uint32(b+3))))
	ad = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	ae = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	af = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	e = 33
	A = Y + (Z+(aa+(ab+(ac+(ad+(ae+(af+y*e)*e)*e)*e)*e)*e)*e)*e
	B = 8
	C = b + B
	h = x - B
	if uint32(z) < uint32(h) {
		x = h
		b = C
		y = A
		goto s
	}
	D = h
	c = C
	d = A
	goto k
a:
	am = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	o = am + K*33
	goto m
b:
	al = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	J = n + 1
	K = al + I*33
	goto a
c:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	n = l + 1
	I = ak + H*33
	goto b
d:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	l = k + 1
	H = aj + G*33
	goto c
e:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	k = j + 1
	G = ai + F*33
	goto d
f:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	j = i + 1
	F = ah + E*33
	goto e
l:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	i = c + 1
	E = ag + d*33
	goto f
n:
	P = O
t:
	p = P + N
	ao = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if ao != L {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ap != l1 {
		goto h
	}
	r = 0
	if l1 == r {
		v = r
		goto i
	}
	s = q + 16
	t = l0
	Q = l1
u:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if R == S {
		goto v
	}
	v = R - S
i:
	if v == 0 {
		W = q
		goto r
	}
h:
	U = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if U != -1 {
		P = U
		goto t
	}
	goto o
v:
	u = 1
	T = Q - u
	if T != 0 {
		s = s + u
		t = t + u
		Q = T
		goto u
	}
	v = r
	goto i
g:
	return 0
p:
	base.MemoryCopy(m, V, l0, l1)
	goto q
}
func Fn11805(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, b, c, C, f, q, j, r, D, k, E, s, F, l, n, t int32
	var d, g, u, G, o, H, v, p, I, w, J, e, x, K, L, h int32
	var N, O, y, P, Q, z, i int32
	var A int64
	B = m.G0
	b = B - 4112
	m.G0 = b
	c = Fn27955(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if uint32(c-4095) <= 4294963201 {
		goto f
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if C != 47 {
		goto g
	}
	n = 1
	t = c + n
	if t == 0 {
		d = c
		g = n
		goto a
	}
	base.MemoryCopy(m, b+16, l1, t)
	d = c
	g = n
a:
	if l2 == 2 {
		o = 0
		goto c
	}
	u = 0
	if d == u {
		o = u
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d+b+15))))
	o = base.B2i32(G == 47)
c:
	H = *(*int32)(unsafe.Add(a, _consts[87]))
	if H != 0 {
		goto h
	}
	A = -1
i:
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	v = 0
	p = Fn11806(m, b+16, g, d, b+12, b, l2, v, v)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	if p == -1 {
		goto j
	}
	w = 0
	if g|base.B2i32(p != w) == w {
		goto k
	}
	e = p
l:
	if base.B2i32(e == 0)|(o^1) != 0 {
		h = e
		goto e
	}
	x = b + 16 + e
	K = int32(*(*uint8)(unsafe.Add(a, uint32(x-1))))
	if K == 47 {
		h = e
		goto e
	}
	if 4094 < uint32(e) {
		i = -1
		goto b
	}
	L = 47
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(L)
	h = e + 1
e:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(b+16+h))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = Fn9486(m, O, h+1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = Q + 1
	if z != 0 {
		goto m
	}
n:
	i = 0
b:
	m.G0 = b + 4112
	return i
f:
	*(*int32)(unsafe.Add(a, _consts[41])) = 28
	i = 1
	goto b
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto o
	}
	j = 1
	r = c + f
	if uint32(r+j) <= 4094 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = 37
	i = j
	goto b
o:
	q = c + 1
	if q != 0 {
		goto q
	}
r:
	d = c
	g = 0
	goto a
q:
	base.MemoryCopy(m, b+16, l1, q)
	goto r
p:
	if f != 0 {
		goto s
	}
t:
	k = b + 16 + f
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k-1))))
	if E == 47 {
		goto u
	}
	F = 47
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(F)
	l = c + 1
	if l != 0 {
		goto v
	}
w:
	d = l + f
	g = j
	goto a
s:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, b+16, D, f)
	goto t
u:
	s = c + 1
	if s != 0 {
		goto x
	}
y:
	d = r
	g = j
	goto a
x:
	base.MemoryCopy(m, k, l1, s)
	goto y
v:
	base.MemoryCopy(m, k+1, l1, l)
	goto w
h:
	A = 0
	goto i
d:
	return 0
j:
	*(*int32)(unsafe.Add(a, _consts[41])) = 44
	i = 1
	goto b
k:
	J = 46
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(J)
	e = 1
	goto l
m:
	base.MemoryCopy(m, y, b+16, z)
	goto n
}
func Fn12115(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, T, U, V, p, q, W, X, Y, r, Z, s, e, f, b, t int32
	var g, aa, u, v, ab, ac, ad, w, ae, x, h, y, z, c, A, B int32
	var i, af, C, D, ag, ah, ai, E, aj, F, j, G, H, I, d, J int32
	var K, k, ak, L, N, al, am, an, O, ao, P, l, Q, R, S, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	if o <= 7 {
		T = *(*int32)(unsafe.Add(a, uint32(l0)+600))
		b = o + 8
		t = T
	} else {
		U = *(*int32)(unsafe.Add(a, uint32(l0)+76))
		V = *(*int32)(unsafe.Add(a, uint32(l0)+600))
		p = V
		q = U
		for {
			W = *(*int32)(unsafe.Add(a, uint32(l0)+44))
			X = int32(uint32(p) >> 24)
			*(*uint8)(unsafe.Add(a, uint32(W+q))) = uint8(X)
			Y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
			r = Y + 1
			*(*int32)(unsafe.Add(a, uint32(l0)+76)) = r
			Z = *(*int32)(unsafe.Add(a, uint32(l0)+600))
			s = 8
			e = Z << (uint(s) % 32)
			*(*int32)(unsafe.Add(a, uint32(l0)+600)) = e
			f = *(*int32)(unsafe.Add(a, uint32(l0)+604))
			*(*int32)(unsafe.Add(a, uint32(l0)+604)) = f - s
			if 15 < f {
				p = e
				q = r
				continue
			}
			break
			break
		}
		b = f
		t = e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+604)) = b
	g = int32(int64(int32(uint32(l1)>>24)<<(uint(32-b)%32)) | int64(t))
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = g
	if 8 <= b {
		aa = *(*int32)(unsafe.Add(a, uint32(l0)+76))
		u = g
		v = aa
		for {
			ab = *(*int32)(unsafe.Add(a, uint32(l0)+44))
			ac = int32(uint32(u) >> 24)
			*(*uint8)(unsafe.Add(a, uint32(ab+v))) = uint8(ac)
			ad = *(*int32)(unsafe.Add(a, uint32(l0)+76))
			w = ad + 1
			*(*int32)(unsafe.Add(a, uint32(l0)+76)) = w
			ae = *(*int32)(unsafe.Add(a, uint32(l0)+600))
			x = 8
			h = ae << (uint(x) % 32)
			*(*int32)(unsafe.Add(a, uint32(l0)+600)) = h
			y = *(*int32)(unsafe.Add(a, uint32(l0)+604))
			z = y - x
			*(*int32)(unsafe.Add(a, uint32(l0)+604)) = z
			if 15 < y {
				u = h
				v = w
				continue
			}
			break
			break
		}
		c = z
		A = h
	} else {
		c = b
		A = g
	}
	B = c + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+604)) = B
	i = int32(int64(int32(uint32(l1)>>16)&255<<(uint(24-c)%32)) | int64(A))
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = i
	if 0 <= c {
		af = *(*int32)(unsafe.Add(a, uint32(l0)+76))
		C = af
		D = i
		for {
			ag = *(*int32)(unsafe.Add(a, uint32(l0)+44))
			ah = int32(uint32(D) >> 24)
			*(*uint8)(unsafe.Add(a, uint32(ag+C))) = uint8(ah)
			ai = *(*int32)(unsafe.Add(a, uint32(l0)+76))
			E = ai + 1
			*(*int32)(unsafe.Add(a, uint32(l0)+76)) = E
			aj = *(*int32)(unsafe.Add(a, uint32(l0)+600))
			F = 8
			j = aj << (uint(F) % 32)
			*(*int32)(unsafe.Add(a, uint32(l0)+600)) = j
			G = *(*int32)(unsafe.Add(a, uint32(l0)+604))
			H = G - F
			*(*int32)(unsafe.Add(a, uint32(l0)+604)) = H
			if 15 < G {
				C = E
				D = j
				continue
			}
			break
			break
		}
		I = j
		d = H
	} else {
		I = i
		d = B
	}
	J = 8
	K = d + J
	*(*int32)(unsafe.Add(a, uint32(l0)+604)) = K
	k = int32(int64(int32(uint32(l1)>>(uint(J)%32))&255<<(uint(24-d)%32)) | int64(I))
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = k
	if 0 <= d {
		ak = *(*int32)(unsafe.Add(a, uint32(l0)+76))
		L = k
		N = ak
		for {
			al = *(*int32)(unsafe.Add(a, uint32(l0)+44))
			am = int32(uint32(L) >> 24)
			*(*uint8)(unsafe.Add(a, uint32(al+N))) = uint8(am)
			an = *(*int32)(unsafe.Add(a, uint32(l0)+76))
			O = an + 1
			*(*int32)(unsafe.Add(a, uint32(l0)+76)) = O
			ao = *(*int32)(unsafe.Add(a, uint32(l0)+600))
			P = 8
			l = ao << (uint(P) % 32)
			*(*int32)(unsafe.Add(a, uint32(l0)+600)) = l
			Q = *(*int32)(unsafe.Add(a, uint32(l0)+604))
			R = Q - P
			*(*int32)(unsafe.Add(a, uint32(l0)+604)) = R
			if 15 < Q {
				L = l
				N = O
				continue
			}
			break
			break
		}
		S = l
		n = R
	} else {
		S = k
		n = K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+604)) = n + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = int32(int64(l1&255<<(uint(24-n)%32)) | int64(S))
	return
}
func Fn12122(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e, l, f, n, o, g, C, p, h, D, i, q, j, E int32
	var r, s, F, G, H, I, J, K, t, u, L, N, O, P, Q, k int32
	var v, R, S, w, T, U, x, d, V, W, X, y, Y, Z, z, aa int32
	var ab, A, ac, ad, B, ae, af, ag, ah int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if c <= 0 {
		goto a
	}
	e = b & 255
	l = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	if c != 1 {
		goto b
	}
	j = l
c:
	E = *(*int32)(unsafe.Add(a, uint32((int32(uint32(j)>>24)^e)<<2)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(l0)+608)) = E ^ j<<8
a:
	r = l0 + 88
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(r+b))) = uint8(s)
	switch c - s {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
	x = 4
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(r+c-x))) = uint8(d)
	V = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*uint8)(unsafe.Add(a, uint32(V+W))) = uint8(b)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	y = X + d
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = y
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*uint8)(unsafe.Add(a, uint32(Y+y))) = uint8(b)
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	z = Z + d
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*uint8)(unsafe.Add(a, uint32(aa+z))) = uint8(b)
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	A = ab + d
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = A
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*uint8)(unsafe.Add(a, uint32(ac+A))) = uint8(b)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	B = ad + d
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = B
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	ag = af - x
	*(*uint8)(unsafe.Add(a, uint32(ae+B))) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ah + d
	return
b:
	f = l
	n = c & 2147483646
g:
	o = 24
	g = 2
	C = *(*int32)(unsafe.Add(a, uint32((int32(uint32(f)>>(uint(o)%32))^e)<<(uint(g)%32))+uint32(_consts[88])))
	p = 8
	h = C ^ f<<(uint(p)%32)
	*(*int32)(unsafe.Add(a, uint32(l0)+608)) = h
	D = *(*int32)(unsafe.Add(a, uint32((int32(uint32(h)>>(uint(o)%32))^e)<<(uint(g)%32))+uint32(_consts[88])))
	i = D ^ h<<(uint(p)%32)
	*(*int32)(unsafe.Add(a, uint32(l0)+608)) = i
	q = n - g
	if q != 0 {
		f = i
		n = q
		goto g
	}
	if c&1 == 0 {
		goto a
	}
	j = i
	goto c
f:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*uint8)(unsafe.Add(a, uint32(O+P))) = uint8(b)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	k = 1
	v = Q + k
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = v
	R = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*uint8)(unsafe.Add(a, uint32(R+v))) = uint8(b)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	w = S + k
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = w
	T = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*uint8)(unsafe.Add(a, uint32(T+w))) = uint8(b)
	U = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = U + k
	return
e:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*uint8)(unsafe.Add(a, uint32(I+J))) = uint8(b)
	K = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	t = 1
	u = K + t
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = u
	L = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*uint8)(unsafe.Add(a, uint32(L+u))) = uint8(b)
	N = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = N + t
	return
d:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*uint8)(unsafe.Add(a, uint32(F+G))) = uint8(b)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = H + 1
	return
}
func Fn12735(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, O, e, t, P, Q, R, l, S, T, U, V, W, X, u, v int32
	var n, w, Y, c, x, y, o, z, h, A, i, Z, B, C, p, D int32
	var aa, E, ab, ac, ad, ae, b, F, af, ag, d, f, G, j, H, k int32
	var ah, I, J, q, K, ai, L, aj, ak, al, r, g, N, am, an, ao int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s != 0 {
		goto l
	}
	e = 0
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch t - 2 {
	case 0:
		goto n
	default:
	case 12:
		goto o
	case 16:
		goto p
	}
	if t == 5 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if l1 == S {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
d:
	U = *(*int32)(unsafe.Add(a, _consts[89]))
	if U == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, _consts[90]))
	if V == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, _consts[90]))
	m.T0[W].(func(*base.Module, int32))(m, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 20 < uint32(u) {
		goto b
	}
	if int32(1)<<(uint(u)%32)&1572866 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if v == 0 {
		goto b
	}
	n = v
s:
	w = *(*int32)(unsafe.Add(a, uint32(n)+24))
	Fn12738(m, l0, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if w != 0 {
		n = w
		goto s
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if c == l1+44 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = 1
	o = x - y
	if base.B2i32(uint32(o) <= 19)&(int32(base.Ui32(int32(786449))>>(uint(o)%32))&y) != 0 {
		goto t
	}
	if c == 0 {
		b = x
		goto g
	}
	if e != 0 {
		goto u
	}
	E = c
v:
	ab = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[ab].(func(*base.Module, int32))(m, E)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = ad
g:
	if 20 < uint32(b) {
		d = b
		goto c
	}
	if int32(1)<<(uint(b)%32)&1572866 == 0 {
		d = b
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if F == 0 {
		d = b
		goto c
	}
	Fn12407(m, F)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = ag
c:
	switch d - 3 {
	case 0, 5:
		r = d
		goto h
	default:
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 0 {
		r = d
		goto h
	}
	if e != 0 {
		goto w
	}
	L = f
x:
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[aj].(func(*base.Module, int32))(m, L)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
y:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = al
h:
	switch r - 1 {
	case 0, 2:
		goto z
	default:
	}
i:
	an = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[an].(func(*base.Module, int32))(m, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	return
l:
	O = *(*int32)(unsafe.Add(a, uint32(s)+296))
	e = O
	goto m
n:
	Fn12738(m, l0, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
p:
	Fn12405(m, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
o:
	Fn12409(m, l1)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		return
	}
a:
	return
q:
	Fn12739(m, l0, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto r
t:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[91]))))
	b = ae
	goto g
u:
	z = -1
	if c == 0 {
		p = z
		goto j
	}
	h = e
A:
	if h == 0 {
		p = z
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if A != 0 {
		goto B
	}
C:
	C = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if C != 0 {
		h = C
		goto A
	}
	p = 0
j:
	D = p
D:
	if D != 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	E = aa
	goto v
B:
	i = A
E:
	if uint32(c) < uint32(i+20) {
		goto F
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if !(uint32(Z) < uint32(c)) {
		D = 1
		goto D
	}
F:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if B != 0 {
		i = B
		goto E
	}
	goto C
w:
	G = -1
	if f == 0 {
		q = G
		goto k
	}
	j = e
G:
	if j == 0 {
		q = G
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if H != 0 {
		goto H
	}
I:
	J = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if J != 0 {
		j = J
		goto G
	}
	q = 0
k:
	K = q
J:
	if K != 0 {
		goto y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = ai
	goto x
H:
	k = H
K:
	if uint32(f) < uint32(k+20) {
		goto L
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if !(uint32(ah) < uint32(f)) {
		K = 1
		goto J
	}
L:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if I != 0 {
		k = I
		goto K
	}
	goto I
z:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+368))
	if 99 < N {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)+372))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(g)+372)) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+368)) = N + 1
	return
}
func Fn12743(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, B, c, C, r, D, E, F, G, b, H, I, J, K, L, s int32
	var t, d, N, O, P, u, v, w, f, Q, R, S, j, T, U, k int32
	var V, W, X, l, n, Y, Z, o, x, g, aa, p, ab, ac, q, ad int32
	var ae, h, af, ag, y, e, z, ah, ai, aj, ak, al, am, an, ao, A int32
	var ap int64
	_ = V
	i = 0
	if l0 == i {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, _consts[92]))
	c = m.T0[B].(func(*base.Module, int32) int32)(m, 200)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	A = 0
g:
	return A
e:
	return 0
a:
	return 0
f:
	base.MemoryFill(m, c, int32(0), int32(200))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0
	r = Fn12132(m, 50)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = r
	if r == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, _consts[92]))
	b = m.T0[G].(func(*base.Module, int32) int32)(m, 128)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	if b == 0 {
		goto i
	}
	if b == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 8813
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 8814
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 8796
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8795
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = -554844497
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 8803
	*(*int32)(unsafe.Add(a, uint32(b))) = 8781
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8801
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8786
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8785
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8784
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8783
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8782
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8790
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8789
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8787
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 8802
	s = 8798
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8797
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8794
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8793
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 8792
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8791
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 8788
	t = 8779
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 8778
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8800
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 8799
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
j:
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ap = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 8857
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 8858
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ap
	N = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if N == -554844497 {
		goto k
	}
	u = i
	v = i
l:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = u
	w = 8861
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	Q = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(d)+100))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = 8862
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if j == f {
		k = f
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j)+20)))
	if T&3 != 0 {
		k = f
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	k = U
b:
	if uint32(k) <= 3 {
		goto m
	}
n:
	X = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = *(*int32)(unsafe.Add(a, uint32(X)+16))
	n = 0
	if l == n {
		o = n
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+20)))
	if Y&3 != 0 {
		o = n
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	o = Z
c:
	x = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if 4 <= uint32(o) {
		goto o
	}
	h = 0
	af = Fn12310(m, x, h, h, h, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	y = h
	e = af
p:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = y
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	if e == z {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+364)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+272)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+436)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+172)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(e)+296))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ao
	A = c
	goto g
h:
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[E].(func(*base.Module, int32))(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return 0
i:
	I = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Fn12135(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[K].(func(*base.Module, int32))(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return 0
k:
	O = *(*int32)(unsafe.Add(a, uint32(d)+116))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = 8859
	P = *(*int32)(unsafe.Add(a, uint32(d)+120))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = 8860
	u = O
	v = P
	goto l
m:
	V = Fn12616(m, l0, 4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto n
o:
	g = 0
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	p = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if p == g {
		q = g
		goto d
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p)+20)))
	if ab&3 != 0 {
		q = g
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	q = ac
d:
	ad = Fn12310(m, x, g, q, 4, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	y = 4
	e = ad
	goto p
q:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Fn12135(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ak = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[ak].(func(*base.Module, int32))(m, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[am].(func(*base.Module, int32))(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	return 0
}
func Fn12778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, k, b, v, g, c, l, h, w, n, S, o, T, d, x, e int32
	var i, U, V, p, y, j, W, q, z, A, B, C, X, D, r, E int32
	var F, G, Y, H, I, J, Z, K, aa, ab, ac, ad, s, t, L, ae int32
	var N, O, af, ag, P, ah, ai, Q, f, R, aj int32
	_ = V
	u = 0
	k = -1
	if l1 == u {
		f = k
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if b == 0 {
		f = k
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if v == 0 {
		f = k
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if l2 == 0 {
		goto f
	}
	if c <= 0 {
		goto c
	}
	l = c + 1
	h = u
g:
	w = h << 2
	n = *(*int32)(unsafe.Add(a, uint32(b+l*g<<2+w+4)))
	if n <= 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if S < n {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(w+v)))
	if l2 != o {
		goto h
	}
i:
	H = n - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I == 0 {
		s = b
		t = l
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if J == 0 {
		s = b
		t = l
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = 2
	aa = *(*int32)(unsafe.Add(a, uint32(J+c*g<<(uint(K)%32)+h<<(uint(K)%32))))
	m.T0[I].(func(*base.Module, int32, int32, int32, int32))(m, Z, l2, aa, l3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	s = ad
	t = ac + 1
e:
	L = 2
	ae = *(*int32)(unsafe.Add(a, uint32(s+H*t<<(uint(L)%32))))
	switch ae - L {
	case 0:
		f = 1
		goto b
	default:
	case 2:
		goto c
	}
	return 0
f:
	R = 2
	aj = *(*int32)(unsafe.Add(a, uint32(b+(c+1)*g<<(uint(R)%32))))
	return base.B2i32(aj == R)
b:
	return f
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = g
	O = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if O != 0 {
		goto j
	}
k:
	P = Fn12622(m, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = P
	if P != 0 {
		goto l
	}
	Q = -5
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
	f = Q
	goto b
a:
	N = h + 1
	if N != c {
		h = N
		goto g
	}
	goto c
h:
	if o == 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	d = o
	x = T
	e = l2
m:
	i = x & 255
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if i != U {
		goto n
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	D = d
	r = X
	E = e + 1
o:
	F = D + 1
	if r&255 != 0 {
		d = F
		x = r
		e = E
		goto m
	}
	G = F
p:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if Y != 0 {
		goto a
	}
	goto i
n:
	V = base.B2i32(i == 42)
	if i == 42 {
		goto q
	}
	p = e
r:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if y == 0 {
		goto a
	}
	if i == 42 {
		goto s
	}
	j = d
t:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if W != 42 {
		goto a
	}
	q = p
	z = y
u:
	A = 124
	if z&255 == A {
		D = j
		r = A
		E = q
		goto o
	}
	B = q + 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if C != 0 {
		q = B
		z = C
		goto u
	}
	G = j + 1
	goto p
q:
	p = d
	goto r
s:
	j = e
	goto t
d:
	return 0
j:
	af = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[af].(func(*base.Module, int32))(m, O)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	goto k
l:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	return ai
}
func Fn12824(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, h, b, s, i, l, t, n, d, o, u, p, e, q, v, r int32
	var f, j, w, x, y, z, c, B, C, k, D, g int32
	A = m.G0
	h = A - 16
	m.G0 = h
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32((i-48)&255) < 10 {
		l = -48
		goto c
	}
	if uint32((i-65)&255) < 6 {
		l = -55
		goto c
	}
	if 6 <= uint32((i-97)&255) {
		goto g
	}
	l = -87
c:
	t = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	n = (i + l) << 4
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if 10 <= uint32((d-48)&255) {
		goto h
	}
	o = d + n - 48
d:
	u = b + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	p = o << 4
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if 10 <= uint32((e-48)&255) {
		goto i
	}
	q = e + p - 48
e:
	v = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + v
	r = q << (uint(v) % 32)
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if 10 <= uint32((f-48)&255) {
		goto j
	}
	g = r + f - 48
a:
	m.G0 = h + 16
	return g
b:
	w = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = 8476069
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	z = -1
	c = 0
	B = Fn12213(m, c, c, c, c, c, 14, w, 3, c, y, x, c, j-x+1, 9312576, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto f
	}
	if 0 <= B {
		g = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	k = 0
	Fn12202(m, k, k, k, 14, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto f
	}
	g = z
	goto a
g:
	j = b
	goto b
h:
	if !(6 <= uint32((d-65)&255)) {
		o = d + n - 55
		goto d
	}
	if 5 < uint32((d-97)&255) {
		j = s
		goto b
	}
	o = d + n - 87
	goto d
i:
	if !(6 <= uint32((e-65)&255)) {
		q = e + p - 55
		goto e
	}
	if 5 < uint32((e-97)&255) {
		j = t
		goto b
	}
	q = e + p - 87
	goto e
j:
	if !(6 <= uint32((f-65)&255)) {
		g = r + f - 55
		goto a
	}
	if 5 < uint32((f-97)&255) {
		j = u
		goto b
	}
	g = r + f - 87
	goto a
f:
	return 0
}
func Fn12888(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, L, c, N, p, e, q, O, b, P, w, r, s, x, Q, y int32
	var h, z, R, S, A, t, u, B, T, C, i, U, V, W, X, f int32
	var Y, Z, aa, ab, j, D, E, ac, d, ad, F, g, k, l, ae, af int32
	var n, ag, ah, o, G, H, ai, I, aj, ak, J, al, K, am, an, ao int32
	var ap, aq, ar, as int32
	_ = am
	v = 0
	L = m.G0
	c = L - 48
	m.G0 = c
	N = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if N == v {
		goto b
	}
	p = l0
	e = -1
	q = v
g:
	O = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b = Fn12484(m, O, 8818763)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if b != 0 {
		goto h
	}
	if q != 0 {
		goto i
	}
j:
	j = e
	D = 1
k:
	E = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if E != 0 {
		p = E
		e = j
		q = D
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn12850(m, l1, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	if j == 1 {
		goto l
	}
	F = 19
m:
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	g = l0
	k = 0
n:
	l = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if l != 0 {
		goto o
	}
	G = k
p:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = d
	H = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if H != 0 {
		g = H
		k = G
		goto n
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	if j == 1 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if ai != 0 {
		goto f
	}
	I = Fn12218(m, 10)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = I
	if I != 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = 0
	Fn12845(m, l1, ak, 1046, 9321100, J, J)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	return
a:
	return
h:
	w = 8873102
	if b == w {
		goto r
	}
	if b == 0 {
		goto s
	}
	r = b
	s = w
t:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if x != Q {
		goto u
	}
	y = 1
	if x != 0 {
		r = r + y
		s = s + y
		goto t
	}
	h = 1
d:
	if h != 0 {
		goto v
	}
	A = 8779666
	if b == A {
		goto w
	}
	if b == 0 {
		goto x
	}
	t = b
	u = A
y:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if B != T {
		goto z
	}
	C = 1
	if B != 0 {
		t = t + C
		u = u + C
		goto y
	}
	i = 1
e:
	if i != 0 {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12845(m, l1, W, 1114, 9346646, l2, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = e
c:
	Y = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[Y].(func(*base.Module, int32))(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	j = f
	D = q
	goto k
r:
	h = 1
	goto d
s:
	h = 0
	goto d
u:
	h = 0
	goto d
v:
	if e != 0 {
		goto B
	}
	z = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12845(m, l1, R, 1010, 9345904, l2, z)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = z
	goto c
B:
	f = 1
	goto c
w:
	i = 1
	goto e
x:
	i = 0
	goto e
z:
	i = 0
	goto e
A:
	if e != 1 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12845(m, l1, U, 1010, 9345904, l2, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = 1
	goto c
C:
	f = 0
	goto c
i:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12845(m, l1, aa, 1054, 9319457, l2, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto j
l:
	F = 17
	goto m
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if ae != 0 {
		goto D
	}
	o = l
E:
	if k == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = o
G:
	G = o
	goto p
D:
	af = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = Fn12850(m, l1, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if n == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 18
	ah = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ah
	o = n
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	goto G
f:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = K + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	am = Fn27917(m, c+16, 32, 8949546, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	ap = Fn12227(m, ao, c+16, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if 0 <= ap {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12845(m, l1, ar, 1046, 9321141, c+16, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12991(m *base.Module, l0 int32) int32 {
	a := m.M
	var n int64
	var o, p, q, c, D, E, F, G, H, k, I, J, r, d, K, L int32
	var N, s, t, u, e, f, v, w, x, h, g, y, b, O, i, P int32
	var Q, R, S, T, U, z, j, V, W, l, X, A, B, Y, Z, C int32
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = n
	o = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = n
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p == 0 {
		goto d
	}
	B = p
e:
	Y = *(*int32)(unsafe.Add(a, uint32(B)+48))
	Fn12233(m, Y, 8882, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	C = 0
f:
	return C
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if q != 0 {
		b = q
		goto b
	}
	c = Fn12920(m, 9226329)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = c
	if c == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = c
h:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s
	f = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if f == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	v = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if v != 0 {
		e = v
		goto h
	}
i:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = c
j:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = x
	g = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if g == 0 {
		b = c
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	y = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if y != 0 {
		h = y
		goto j
	}
	b = c
b:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	O = *(*int32)(unsafe.Add(a, _consts[92]))
	i = m.T0[O].(func(*base.Module, int32) int32)(m, 84)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if i == 0 {
		goto k
	}
	z = 0
	base.MemoryFill(m, i, z, int32(84))
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = j
	if j == z {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = V + 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
	W = *(*int32)(unsafe.Add(a, uint32(b)+80))
	l = Fn12941(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	B = A
	goto e
a:
	return 0
g:
	E = Fn12622(m, 9297755)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn12636(m, E, 8434021)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = Fn12636(m, G, 9343065)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch J - 1 {
	case 0:
		goto n
	case 1:
		r = 1818
		goto c
	default:
	}
o:
	if k == 0 {
		C = -1
		goto f
	}
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[L].(func(*base.Module, int32))(m, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return -1
c:
	d = 0
	Fn12930(m, l0, 2, r, d, d, k, 8433286, d, d, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto o
n:
	r = 3069
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q + 1
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn12202(m, R, S, T, 16, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	return -1
m:
	return -1
}
func Fn13200(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, D, c, E, k, F, p, q, r, G, s, t, d, h, H, I int32
	var u, J, n, v, w, x, y, e, K, L, z, i, f, N, O, A int32
	var P, b, Q, l, R, S, T, j, U int32
	var B, C float64
	var g int64
	o = 0
	D = m.G0
	c = D - 48
	m.G0 = c
	if l0 == o {
		goto c
	}
	if l1 != 1 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k <= 0 {
		goto g
	}
	p = 1
	q = k - p
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != p {
		goto h
	}
	s = o
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	t = r + q<<2
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	if d == h {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	switch I - 1 {
	case 0, 8:
		goto k
	case 1:
		j = d
		goto d
	case 2:
		goto l
	case 3:
		goto m
	default:
		e = h
	}
b:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, K, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(z)+200))
	if i == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	N = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = O - 1
	j = f
d:
	Fn13167(m, l0, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8503715
	Fn13163(m, l0, 12, 9313814, c+32)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto c
	}
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8591548
	Fn13163(m, l0, 23, 9313814, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
h:
	G = *(*int32)(unsafe.Add(a, uint32(r+k<<2-8)))
	s = G
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8884158
	Fn13163(m, l0, 10, 9313814, c+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
l:
	B = *(*float64)(unsafe.Add(a, uint32(d)+16))
	C = float64(0)
	e = base.F64_gt(B, C) | base.F64_lt(B, C)
	goto b
m:
	n = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if n == 0 {
		e = h
		goto b
	}
	if n == 0 {
		goto n
	}
	v = Fn27955(m, n)
	a = m.M
	w = 0
	if w < v {
		goto o
	}
	x = w
p:
	y = x
q:
	e = base.B2i32(y != 0)
	goto b
k:
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u == 0 {
		e = h
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	e = base.B2i32(J != 0)
	goto b
n:
	y = 0
	goto q
o:
	x = v
	goto p
e:
	A = 0
	P = *(*int32)(unsafe.Add(a, _consts[92]))
	b = m.T0[P].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if b != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l == 0 {
		j = A
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)+132))
	S = *(*int32)(unsafe.Add(a, uint32(l)+128))
	Fn12202(m, R, 0, S, 12, l+136)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	j = A
	goto d
r:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	j = b
	goto d
}
func Fn13225(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, F, c, G, l, H, I, g, n, o, p, J, q, r, b, s int32
	var K, i, L, N, t, u, O, P, h, v, w, x, y, Q, z, A int32
	var d, B, R, j, S, T, U, V, W, X, Y, C, Z, e, D, aa int32
	var ab, ac, ad, k, ae, af, E, ag int32
	f = 0
	F = m.G0
	c = F - 32
	m.G0 = c
	if l0 == f {
		goto b
	}
	if l1 <= 1 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if H == 4 {
		goto c
	}
	Fn13222(m, l0, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g <= 0 {
		goto i
	}
	n = 1
	o = g - n
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != n {
		goto j
	}
	q = f
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	r = p + o<<2
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if b == s {
		i = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K == 4 {
		goto l
	}
	i = b
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, L, i)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8503715
	Fn13163(m, l0, 12, 9313814, c)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto b
	}
a:
	return
l:
	t = l1 + 1
m:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	if O == 4 {
		goto e
	}
	Fn13222(m, l0, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h <= 0 {
		goto n
	}
	v = 1
	w = h - v
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	y = 0
	if h != v {
		goto o
	}
	z = y
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = z
	A = x + w<<2
	d = *(*int32)(unsafe.Add(a, uint32(A)))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if d == B {
		j = y
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if R == 4 {
		goto q
	}
	j = d
f:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, S, j)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, U, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8813760
	Fn13163(m, l0, 11, 9313814, c+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
i:
	i = f
	goto d
j:
	J = *(*int32)(unsafe.Add(a, uint32(p+g<<2-8)))
	q = J
	goto k
r:
	Fn13167(m, l0, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
q:
	X = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	C = Fn12636(m, X, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if C != 0 {
		k = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	D = 0
	if e == D {
		k = D
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+132))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+128))
	Fn12202(m, aa, 0, ab, 12, e+136)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = ad
g:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	Fn13168(m, k, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	E = t - 1
	if 2 < uint32(E) {
		t = E
		goto m
	}
	goto r
n:
	j = 0
	goto f
o:
	Q = *(*int32)(unsafe.Add(a, uint32(x+h<<2-8)))
	z = Q
	goto p
}
func Fn13317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, T, U, V, W, o, X, d, p, q, Y, r, s, e, f, t int32
	var u, v, w, Z, aa, ab, ac, ad, g, ae, x, y, af, ag, ah, ai int32
	var b, z, A, B, h, C, D, aj, E, F, G, H, i, I, J, K int32
	var L, ak, al, am, an, ao, j, N, ap, k, O, P, c, Q, aq, ar int32
	var R, S, l int32
	_ = ah
	n = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T == n {
		goto d
	}
e:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if W != 0 {
		goto f
	}
	y = l0 + 112
	af = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if af != 0 {
		goto g
	}
h:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	b = ai
	z = n
i:
	if b != 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(B) < uint32(A) {
		goto l
	}
	k = b
m:
	if k != 0 {
		c = k
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	c = O
b:
	Q = Fn13281(m, y, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if Q == -2 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if c != R {
		b = R
		z = Q
		goto i
	}
	S = 0
	if l1 != 4 {
		l = S
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 1
	l = S
c:
	return l
d:
	U = Fn13315(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == -1 {
		l = -1
		goto c
	}
	goto e
a:
	return 0
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if o == 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d = o
	p = X
p:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = q
	*(*int32)(unsafe.Add(a, _consts[41])) = q
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = 1073741824
	if uint32(r) <= uint32(d) {
		goto q
	}
	s = d
r:
	e = Fn12018(m, Y, p, s)
	a = m.M
	if e < 0 {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	g = ad - e
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = g
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	x = ae + e
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = x
	if g != 0 {
		d = g
		p = x
		goto p
	}
	return 0
o:
	return 0
q:
	s = r
	goto r
s:
	f = *(*int32)(unsafe.Add(a, _consts[41]))
	if f == 6 {
		goto t
	}
u:
	t = *(*int32)(unsafe.Add(a, _consts[44]))
	if t == 0 {
		goto v
	}
	v = t
w:
	if uint32(f) <= 76 {
		goto x
	}
	w = 0
y:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[45]))))
	aa = *(*int32)(unsafe.Add(a, uint32(v)+20))
	ab = Fn27816(m, Z+24457136, aa)
	a = m.M
	Fn13308(m, l0, -1, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	return -1
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto u
v:
	u = 25709480
	*(*int32)(unsafe.Add(a, _consts[44])) = u
	v = u
	goto w
x:
	w = f
	goto y
g:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if ag|l1 != 0 {
		ah = Fn13279(m, y)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
		goto h
	}
	return 0
j:
	if l1 == 0 {
		c = b
		goto b
	}
	if base.B2i32(l1 != 4)|base.B2i32(z == 1) == 0 {
		c = b
		goto b
	}
	goto k
l:
	h = B
	C = A
z:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = D
	*(*int32)(unsafe.Add(a, _consts[41])) = D
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = 1073741824
	F = C - h
	if E <= F {
		goto A
	}
	G = F
B:
	H = Fn12018(m, aj, h, G)
	a = m.M
	if H < 0 {
		goto C
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = ao + H
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	N = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if uint32(j) < uint32(N) {
		h = j
		C = N
		goto z
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	k = ap
	goto m
A:
	G = E
	goto B
C:
	i = *(*int32)(unsafe.Add(a, _consts[41]))
	if i == 6 {
		goto D
	}
E:
	I = *(*int32)(unsafe.Add(a, _consts[44]))
	if I == 0 {
		goto F
	}
	K = I
G:
	if uint32(i) <= 76 {
		goto H
	}
	L = 0
I:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[45]))))
	al = *(*int32)(unsafe.Add(a, uint32(K)+20))
	am = Fn27816(m, ak+24457136, al)
	a = m.M
	Fn13308(m, l0, -1, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	return -1
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto E
F:
	J = 25709480
	*(*int32)(unsafe.Add(a, _consts[44])) = J
	K = J
	goto G
H:
	L = i
	goto I
n:
	Fn13308(m, l0, -2, 8452835)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	return -1
}
func Fn13666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, I, e, J, p, l, b, f, K, d, q, r, L, N, O, P int32
	var s, Q, t, h, R, u, v, w, x, S, T, U, V, W, y, X int32
	var z, A, B, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, i, C, D, am, an, ao, ap, j, E, aq, ar, F, as, k, at int32
	var au, av, aw, ax, ay, c, n, az, g, aA, G, H int32
	o = 0
	I = m.G0
	e = I + -64
	m.G0 = e
	J = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[93])))
	if J != 0 {
		goto f
	}
	H = 0
g:
	m.G0 = e - -64
	return H
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = o
	b = -1
	f = o
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[94])))
	d = *(*int32)(unsafe.Add(a, uint32(K+l)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q == 64 {
		c = b
		goto a
	}
	if q == 675 {
		c = b
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if r == 6 {
		c = b
		goto a
	}
	if r == 116 {
		c = b
		goto a
	}
	L = Fn13644(m, l0, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		c = b
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if O != 0 {
		goto i
	}
j:
	if l2 == 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = Fn13424(m, l2, e, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if ag == 0 {
		c = b
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ai != aj {
		c = b
		goto a
	}
	ak = Fn13669(m, l0, d, l1, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak == 0 {
		c = b
		goto a
	}
	i = l2
l:
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if C != 912 {
		goto m
	}
	if i == 0 {
		c = b
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aq == 0 {
		c = b
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+16))
	F = ar & 255
	if uint32(F) <= 14 {
		goto n
	}
	k = 0
o:
	if k == 0 {
		c = b
		goto a
	}
	at = Fn15111(m, k)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if at <= 0 {
		c = b
		goto a
	}
	av = Fn15623(m, i)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	ax = Fn15111(m, k)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax<<1+2 <= av {
		g = f
		goto c
	}
	c = b
a:
	n = f + 1
	az = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[93])))
	if uint32(n) < uint32(az) {
		l = l + 4
		b = c
		f = n
		goto h
	}
	g = n
c:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[93])))
	if g != aA {
		goto p
	}
	G = 0
q:
	H = G
	goto g
b:
	return 0
i:
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = P & 255
	if uint32(s) <= 14 {
		goto r
	}
	t = 0
s:
	if t == 0 {
		c = b
		goto a
	}
	goto j
r:
	Q = *(*int32)(unsafe.Add(a, uint32(p+s<<2)+840))
	t = Q
	goto s
k:
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h < 0 {
		c = b
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if R <= h {
		c = b
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if u != 0 {
		goto t
	}
	v = 4160
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0+v)))
	if w == 0 {
		goto d
	}
	if u != 0 {
		goto v
	}
	x = 4164
w:
	S = *(*int32)(unsafe.Add(a, uint32(l0+x)))
	T = Fn27941(m, w, 2, S)
	a = m.M
	if T == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	z = V
x:
	A = z + h*20
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if B == 0 {
		c = b
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	Z = Fn13669(m, l0, d, Y, B)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z == 0 {
		c = b
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(ac+ad*20)+4))
	i = ae
	goto l
d:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	y = *(*int32)(unsafe.Add(a, uint32(W)+20))
	X = *(*int32)(unsafe.Add(a, uint32(y+h*20)))
	if X == 0 {
		c = b
		goto a
	}
	z = y
	goto x
t:
	v = 4168
	goto u
v:
	x = 4172
	goto w
m:
	if C != 408 {
		g = f
		goto c
	}
	if b != -1 {
		j = b
		goto e
	}
	D = 0
	am = Fn15616(m, i, e, 50, D)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if am <= 0 {
		j = D
		goto e
	}
	ao = Fn16078(m, e)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	j = ao
e:
	E = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if E == 0 {
		g = f
		goto c
	}
	if E != j {
		c = j
		goto a
	}
	g = f
	goto c
n:
	as = *(*int32)(unsafe.Add(a, uint32(p+F<<2)+840))
	k = as
	goto o
p:
	G = d
	goto q
}
func Fn13811(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, v, w, e, f, x, y, z, g, A, B, C, D, h, E int32
	var F, G, H, I, J, K, i, L, j, k, N, l, n, O, P, Q int32
	var o, p, R, S, T, U, V, q, W, r, s, X, t, Y, Z, aa int32
	var ab, u, ac, b int32
	c = 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(d)+116))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+40)))
	if w&8 != 0 {
		b = c
		goto b
	}
	if l1&2048 != 0 {
		b = c
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e < 772 {
		b = c
		goto b
	}
	if e == 65536 {
		b = c
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if f|l2 != 0 {
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2224)))
	if x&1 == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if B != 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8977024, 1658, 8807021)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = 0
	Fn13931(m, l0, 109, 101, h, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return 0
b:
	return b
e:
	if f != 0 {
		goto j
	}
	if l2 != 0 {
		b = c
		goto b
	}
	t = 0
	Y = Fn13677(m, l0, t, t)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		b = c
		goto b
	}
	Fn14959(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn14960(m, 8977024, 1764, 8807021)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	u = 0
	Fn13931(m, l0, 80, 786691, u, u)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	b = 0
	goto b
i:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8977024, 1654, 8807021)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = 0
	Fn13931(m, l0, 47, 101, g, g)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return 0
	}
a:
	return 0
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+932))
	if F != 0 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if l2 == 0 {
		goto d
	}
	if k != 0 {
		goto d
	}
	if j != 0 {
		goto l
	}
m:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+936)))
	if l == 0 {
		goto d
	}
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+1856)) = n
	*(*uint16)(unsafe.Add(a, uint32(l0)+930)) = uint16(l)
	return n
c:
	s = 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if X != s {
		b = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1856)) = 2
	return 1
f:
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+1856)) = r
	return r
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+225)))
	if G&8 == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+2248))
	if H != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if I == 0 {
		goto f
	}
	Fn14959(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14960(m, 8977024, 1707, 8807021)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = 0
	Fn13931(m, l0, 80, 786691, i, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return 0
n:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+225)))
	if S&8 == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+2248))
	if T != 0 {
		goto c
	}
	if k == 0 {
		goto f
	}
	Fn14959(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn14960(m, 8977024, 1743, 8807021)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	q = 0
	Fn13931(m, l0, 80, 786691, q, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return 0
g:
	Fn14959(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn14960(m, 8977024, 1731, 8807021)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if l2 != 0 {
		goto o
	}
	o = 109
p:
	p = 0
	Fn13931(m, l0, o, 101, p, p)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return 0
h:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2224)))
	if O&1 != 0 {
		goto n
	}
	goto g
d:
	if j == 0 {
		goto g
	}
	goto h
l:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2224)))
	if N&2 == 0 {
		goto h
	}
	goto m
o:
	o = 40
	goto p
}
func Fn13975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, f, p, q, g, b, r, s, t, h, u, i, j, v, w int32
	var k, x, y, l, z, A, B, n, C, e int32
	var c, D, E, F, G, H, I, J, K int64
	o = m.G0
	d = o - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(f)+116))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+40)))
	if q&8 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g < 772 {
		goto b
	}
	if g == 65536 {
		goto b
	}
	c = 2314885530818453536
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l1))) = c
	b = l1 - -64
	r = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(r-43) <= 1 {
		goto e
	}
	t = int32(*(*uint16)(unsafe.Add(a, _consts[95])))
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(t)
	H = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
f:
	h = l1 + 98
	u = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	switch u - 33 {
	case 0, 10:
		goto g
	default:
	}
	j = d + 12
	v = Fn13530(m, l0, h, 64, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto c
	}
	k = j
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l1
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = x + 98
	e = 1
d:
	m.G0 = d + 16
	return e
c:
	e = 0
	goto d
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	l = Fn14237(m, y, 3, 0, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if 0 < l {
		goto i
	}
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8987079, 305, 8995406)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = 0
	Fn13931(m, l0, 80, 786691, n, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
e:
	s = int32(*(*uint16)(unsafe.Add(a, _consts[100])))
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(s)
	D = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	G = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	goto f
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+1852))
	if i != 0 {
		goto j
	}
k:
	k = l0 + 1852
	goto h
j:
	base.MemoryCopy(m, h, l0+1788, i)
	goto k
a:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	e = 1
	goto d
}
func Fn14426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, hY, hZ, d, cH, cI, cJ, aD, aE, cK, cL, aF, aG, aH, cM, cN int32
	var aI, aJ, cO, cP, aK, cQ, cR, cS, cT, aL, aM, cU, cV, aN, aO, aP int32
	var cW, cX, aQ, aR, aS, aT, cY, cZ, aU, aV, aW, aX, aY, c0, c1, aZ int32
	var a0, a1, a2, a3, a4, c2, c3, a5, a6, a7, a8, a9, ba, bb, c4, c5 int32
	var bc, bd, be, bf, bg, bh, c6, c7, bi, bj, bk, bl, bm, c8, c9, bn int32
	var bo, bp, bq, da, db, br, bs, bt, dc, dd, bu, bv, de, df, bw, dg int32
	var g, dh, di, dj, dk, dl, bx, by, dm, dn, do, dp, dq, dr, J, bz int32
	var bA, h, i, j, ds, bB, dt, du, dv, dw, K, dx, bC, dy, bD, dz int32
	var bE, dA, bF, dB, bG, dC, dD, bH, dE, dF, dG, L, N, O, P, y int32
	var Q, dH, dI, dJ, bI, dK, dL, dM, dN, dO, R, S, T, bJ, dP, dQ int32
	var dR, dS, bK, dT, dU, dV, dW, bL, dX, bM, k, l, n, dY, bN, dZ int32
	var d0, d1, d2, U, d3, bO, d4, bP, d5, bQ, d6, bR, d7, bS, d8, d9 int32
	var bT, ea, eb, ec, V, W, X, Y, z, Z, ed, ee, ef, bU, eg, eh int32
	var ei, ej, ek, aa, ab, ac, bV, el, em, en, eo, bW, ep, eq, er, es int32
	var bX, et, eu, bY, bZ, b0, b1, ev, o, p, q, ew, A, b2, b3, b4 int32
	var ex, ey, ez, ad, b5, b6, b7, b8, B, eA, ae, b9, eB, eC, C, af int32
	var ag, ah, ai, ca, cb, eD, eE, r, cc, s, t, u, eF, cd, eG, eH int32
	var eI, eJ, aj, eK, ce, eL, cf, eM, cg, eN, ch, eO, ci, eP, cj, ck int32
	var eQ, eR, eS, ak, al, am, an, D, ao, eT, eU, eV, cl, eW, eX, eY int32
	var cm, eZ, ap, aq, ar, cn, e0, e1, e2, e3, co, e4, e5, e6, e7, e8 int32
	var cp, e9, cq, fa, E, fb, v, w, x, fc, F, cr, cs, ct, fd, fe int32
	var ff, as, cu, cv, cw, cx, G, fg, at, cy, fh, fi, H, au, av, aw int32
	var ax, cz, cA, fj, fk, fl, fm, fn, fo, fp, ay, h0, fq, h1 int32
	var fr, fs, h2, h3, ft, e, fu, f, fv, fw, fx, h4, h5, fy, fz, fA int64
	var h6, h7, fB, fC, fD, h8, h9, fE, fF, fG, fH, fI, ia, ib, fJ, fK int64
	var fL, ic, id, fM, fN, fO, fP, fQ, fR, fS, ie, ig, fT, b, fU, c int64
	var fV, fW, fX, ih, ii, fY, fZ, f0, ij, ik, f1, f2, f3, il, im, f4 int64
	var f5, f6, f7, f8, in, io, f9, ga, gb, ip, iq, gc, gd, ge, ir, is int64
	var gf, gg, gh, it, iu, gi, gj, gk, iv, iw, gl, gm, gn, gp, gq, ix int64
	var iy, gr, gs, gt, iz, iA, gu, gv, gw, iB, iC, gx, gy, gz, iD, iE int64
	var gA, gB, gC, iF, iG, gD, gE, gF, iH, iI, gG, gH, gI, iJ, iK, gJ int64
	var gK, gL, gM, gN, iL, iM, gO, gP, gQ, iN, iO, gR, gS, gT, iP, iQ int64
	var gU, gV, gW, iR, iS, gX, gY, gZ, iT, iU, g0, g1, g2, iV, iW, g3 int64
	var g4, g5, g6, g7, iX, iY, g8, g9, ha, iZ, i0, hb, hc, hd, i1, i2 int64
	var he, hf, hg, i3, i4, hh, hi, hj, hk, hl, i5, i6, hm, hn, ho, i7 int64
	var i8, hp, hq, hr, hs, ht, hu, hv, i9, ja, hw, jb, jc, az, hx, jd int64
	var je, hy, jf, jg, hz, cB, hA, hB, jh, ji, hC, cC, hD, jj, jk, hE int64
	var jl, jm, aA, hF, jn, jo, hG, jp, jq, hH, hI, cD, hJ, hK, jr, js int64
	var hL, jt, ju, aB, hM, jv, jw, hN, jx, jy, hO, cE, hP, hQ, jz, jA int64
	var hR, cF, hS, jB, jC, hT, jD, jE, aC, hU, jF, jG, hV, jH, jI, hW int64
	var hX, cG int64
	I = 0
	hY = m.G0
	m.G0 = hY - 32
	hZ = m.G0
	if hZ < I {
		goto h
	}
	d = base.I32_div_s(l2, int32(2))
	switch l2 - 4 {
	case 0:
		goto i
	default:
	case 4:
		goto j
	}
	if l2 <= 15 {
		goto k
	}
	g = l1 + d<<2
	if d == 0 {
		J = I
		goto c
	}
	dh = d<<2 - 4
	di = *(*int32)(unsafe.Add(a, uint32(l1+dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(g+dh)))
	if di != dj {
		goto l
	}
	if d < 2 {
		J = I
		goto c
	}
	dl = d<<2 - 8
	bx = l1 + dl
	by = g + dl
	dm = d - 1
m:
	dn = *(*int32)(unsafe.Add(a, uint32(bx)))
	do = *(*int32)(unsafe.Add(a, uint32(by)))
	if dn == do {
		goto n
	}
	if uint32(do) < uint32(dn) {
		goto o
	}
	dr = -1
p:
	J = dr
c:
	bz = J
q:
	if 0 < bz {
		goto r
	}
	if 0 <= bz {
		goto s
	}
	bM = 0
	if d <= bM {
		goto b
	}
	if 4 <= uint32(d) {
		goto t
	}
	W = l3
	X = g
	Y = l1
	z = d
	Z = bM
u:
	if z&1 != 0 {
		goto v
	}
	eg = W
	eh = X
	ei = Y
	ej = Z
	ek = z
w:
	if z == 1 {
		goto b
	}
	aa = eg
	ab = eh
	ac = ei
	bV = ej
	el = ek
x:
	em = *(*int32)(unsafe.Add(a, uint32(ab)))
	en = em - bV
	eo = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = en - eo
	bW = 4
	ep = *(*int32)(unsafe.Add(a, uint32(ab+bW)))
	eq = base.B2i32(uint32(en) < uint32(eo)) + base.B2i32(uint32(em) < uint32(bV))
	er = ep - eq
	es = *(*int32)(unsafe.Add(a, uint32(ac+bW)))
	*(*int32)(unsafe.Add(a, uint32(aa+bW))) = er - es
	bX = 8
	et = el - 2
	if et != 0 {
		aa = aa + bX
		ab = ab + bX
		ac = ac + bX
		bV = base.B2i32(uint32(er) < uint32(es)) + base.B2i32(uint32(ep) < uint32(eq))
		el = et
		goto x
	}
b:
	eu = l3 + l2<<3
	Fn14426(m, l3+l2<<2, l3, d, eu)
	a = m.M
	bZ = eu
y:
	Fn14426(m, l0, l1, d, bZ)
	a = m.M
	b0 = l2 << 2
	b1 = l0 + b0
	Fn14426(m, b1, g, d, bZ)
	a = m.M
	hu = 0
	ev = 0
	if l2 <= ev {
		goto z
	}
	if 4 <= uint32(l2) {
		goto A
	}
	b5 = l3
	b6 = l0
	b7 = b1
	b8 = l2
	hA = hu
B:
	hB = hA
	B = ev
	eA = b8
C:
	jh = int64(*(*uint32)(unsafe.Add(a, uint32(b7+B))))
	ji = int64(*(*uint32)(unsafe.Add(a, uint32(b6+B))))
	hC = jh + (hB + ji)
	*(*uint32)(unsafe.Add(a, uint32(b5+B))) = uint32(hC)
	cC = int64(uint64(hC) >> 32)
	ae = B + 4
	b9 = eA - 1
	if b9 != 0 {
		hB = cC
		B = ae
		eA = b9
		goto C
	}
	if uint32(b8) < 4 {
		cD = cC
		goto e
	}
	eB = 0
	eC = eB
	hD = cC
	C = eB
D:
	af = C + (b5 + ae)
	ag = C + (b7 + ae)
	jj = int64(*(*uint32)(unsafe.Add(a, uint32(ag))))
	ah = C + (b6 + ae)
	jk = int64(*(*uint32)(unsafe.Add(a, uint32(ah))))
	hE = jj + (hD + jk)
	*(*uint32)(unsafe.Add(a, uint32(af))) = uint32(hE)
	ai = 4
	jl = int64(*(*uint32)(unsafe.Add(a, uint32(ag+ai))))
	jm = int64(*(*uint32)(unsafe.Add(a, uint32(ah+ai))))
	aA = 32
	hF = jl + (jm + int64(uint64(hE)>>(uint(aA)%64)))
	*(*uint32)(unsafe.Add(a, uint32(af+ai))) = uint32(hF)
	ca = 8
	jn = int64(*(*uint32)(unsafe.Add(a, uint32(ag+ca))))
	jo = int64(*(*uint32)(unsafe.Add(a, uint32(ah+ca))))
	hG = jn + (jo + int64(uint64(hF)>>(uint(aA)%64)))
	*(*uint32)(unsafe.Add(a, uint32(af+ca))) = uint32(hG)
	cb = 12
	jp = int64(*(*uint32)(unsafe.Add(a, uint32(ag+cb))))
	jq = int64(*(*uint32)(unsafe.Add(a, uint32(ah+cb))))
	hH = jp + (jq + int64(uint64(hG)>>(uint(aA)%64)))
	*(*uint32)(unsafe.Add(a, uint32(af+cb))) = uint32(hH)
	hI = int64(uint64(hH) >> (uint(aA) % 64))
	eD = eC + ai
	if b9 != eD {
		eC = eD
		hD = hI
		C = C + 16
		goto D
	}
	cD = hI
e:
	eE = base.I32_wrap_i64(cD)
E:
	r = l3 + b0
	cc = 0
	if l2 <= cc {
		goto F
	}
	if 4 <= uint32(l2) {
		goto G
	}
	al = r
	am = l3
	an = r
	D = l2
	ao = cc
H:
	if D&1 != 0 {
		goto I
	}
	eW = al
	eX = am
	eY = an
	cm = ao
	eZ = D
J:
	if D == 1 {
		cq = cm
		goto f
	}
	ap = eW
	aq = eX
	ar = eY
	cn = cm
	e0 = eZ
K:
	e1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	e2 = e1 - cn
	e3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = e2 - e3
	co = 4
	e4 = *(*int32)(unsafe.Add(a, uint32(aq+co)))
	e5 = base.B2i32(uint32(e2) < uint32(e3)) + base.B2i32(uint32(e1) < uint32(cn))
	e6 = e4 - e5
	e7 = *(*int32)(unsafe.Add(a, uint32(ar+co)))
	*(*int32)(unsafe.Add(a, uint32(ap+co))) = e6 - e7
	e8 = base.B2i32(uint32(e6) < uint32(e7)) + base.B2i32(uint32(e4) < uint32(e5))
	cp = 8
	e9 = e0 - 2
	if e9 != 0 {
		ap = ap + cp
		aq = aq + cp
		ar = ar + cp
		cn = e8
		e0 = e9
		goto K
	}
	cq = e8
f:
	fa = cq
L:
	E = l0 + d<<2
	hJ = 0
	fb = 0
	if l2 <= fb {
		goto M
	}
	if 4 <= uint32(l2) {
		goto N
	}
	cu = E
	cv = E
	cw = r
	cx = l2
	hP = hJ
O:
	hQ = hP
	G = fb
	fg = cx
P:
	jz = int64(*(*uint32)(unsafe.Add(a, uint32(cw+G))))
	jA = int64(*(*uint32)(unsafe.Add(a, uint32(cv+G))))
	hR = jz + (hQ + jA)
	*(*uint32)(unsafe.Add(a, uint32(cu+G))) = uint32(hR)
	cF = int64(uint64(hR) >> 32)
	at = G + 4
	cy = fg - 1
	if cy != 0 {
		hQ = cF
		G = at
		fg = cy
		goto P
	}
	if uint32(cx) < 4 {
		cG = cF
		goto g
	}
	fh = 0
	fi = fh
	hS = cF
	H = fh
Q:
	au = H + (cu + at)
	av = H + (cw + at)
	jB = int64(*(*uint32)(unsafe.Add(a, uint32(av))))
	aw = H + (cv + at)
	jC = int64(*(*uint32)(unsafe.Add(a, uint32(aw))))
	hT = jB + (hS + jC)
	*(*uint32)(unsafe.Add(a, uint32(au))) = uint32(hT)
	ax = 4
	jD = int64(*(*uint32)(unsafe.Add(a, uint32(av+ax))))
	jE = int64(*(*uint32)(unsafe.Add(a, uint32(aw+ax))))
	aC = 32
	hU = jD + (jE + int64(uint64(hT)>>(uint(aC)%64)))
	*(*uint32)(unsafe.Add(a, uint32(au+ax))) = uint32(hU)
	cz = 8
	jF = int64(*(*uint32)(unsafe.Add(a, uint32(av+cz))))
	jG = int64(*(*uint32)(unsafe.Add(a, uint32(aw+cz))))
	hV = jF + (jG + int64(uint64(hU)>>(uint(aC)%64)))
	*(*uint32)(unsafe.Add(a, uint32(au+cz))) = uint32(hV)
	cA = 12
	jH = int64(*(*uint32)(unsafe.Add(a, uint32(av+cA))))
	jI = int64(*(*uint32)(unsafe.Add(a, uint32(aw+cA))))
	hW = jH + (jI + int64(uint64(hV)>>(uint(aC)%64)))
	*(*uint32)(unsafe.Add(a, uint32(au+cA))) = uint32(hW)
	hX = int64(uint64(hW) >> (uint(aC) % 64))
	fj = fi + ax
	if cy != fj {
		fi = fj
		hS = hX
		H = H + 16
		goto Q
	}
	cG = hX
g:
	fk = base.I32_wrap_i64(cG)
R:
	fl = eE - fa + fk
	if fl == 0 {
		goto a
	}
	fm = E + b0
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = fn + fl
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo
	if uint32(fn) <= uint32(fo) {
		goto a
	}
	fp = 2
	ay = d<<(uint(fp)%32) + l2<<(uint(fp)%32) + l0 + 4
S:
	h0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	fq = h0 + 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fq
	if fq == 0 {
		ay = ay + 4
		goto S
	}
a:
	h1 = m.G0
	m.G0 = h1 + 32
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fR = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	fS = fR * fR
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(fS)
	ie = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	ig = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	fT = ie * ig
	b = 32
	fU = fT + int64(uint64(fS)>>(uint(b)%64))
	c = 4294967295
	fV = fU&c + fT
	*(*uint32)(unsafe.Add(a, uint32(l0)+4)) = uint32(fV)
	cR = base.I32_wrap_i64(int64(uint64(fV) >> (uint(b) % 64)))
	cS = cR + base.I32_wrap_i64(int64(uint64(fU)>>(uint(b)%64)))
	fW = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	fX = base.I64_extend_i32_u(cS) + fW*fW
	ih = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	ii = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	fY = ih * ii
	fZ = fX&c + fY
	f0 = fZ&c + fY
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(f0)
	ij = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	ik = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	f1 = ij * ik
	cT = base.I32_wrap_i64(int64(uint64(fX) >> (uint(b) % 64)))
	aL = cT + base.B2i32(uint32(cS) < uint32(cR))
	aM = aL + base.I32_wrap_i64(int64(uint64(fZ)>>(uint(b)%64)))
	cU = aM + base.I32_wrap_i64(int64(uint64(f0)>>(uint(b)%64)))
	f2 = f1 + base.I64_extend_i32_u(cU)
	f3 = f2&c + f1
	il = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	im = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	f4 = il * im
	f5 = f3&c + f4
	f6 = f5&c + f4
	*(*uint32)(unsafe.Add(a, uint32(l0)+12)) = uint32(f6)
	cV = base.B2i32(uint32(aL) < uint32(cT)) + base.B2i32(uint32(aM) < uint32(aL)) + base.B2i32(uint32(cU) < uint32(aM))
	aN = cV + base.I32_wrap_i64(int64(uint64(f2)>>(uint(b)%64)))
	aO = aN + base.I32_wrap_i64(int64(uint64(f3)>>(uint(b)%64)))
	aP = aO + base.I32_wrap_i64(int64(uint64(f5)>>(uint(b)%64)))
	cW = aP + base.I32_wrap_i64(int64(uint64(f6)>>(uint(b)%64)))
	f7 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	f8 = base.I64_extend_i32_u(cW) + f7*f7
	in = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	io = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	f9 = in * io
	ga = f8&c + f9
	gb = ga&c + f9
	ip = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	iq = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	gc = ip * iq
	gd = gb&c + gc
	ge = gd&c + gc
	*(*uint32)(unsafe.Add(a, uint32(l0)+16)) = uint32(ge)
	ir = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	is = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	gf = ir * is
	cX = base.B2i32(uint32(aN) < uint32(cV)) + base.B2i32(uint32(aO) < uint32(aN)) + base.B2i32(uint32(aP) < uint32(aO)) + base.B2i32(uint32(cW) < uint32(aP))
	aQ = cX + base.I32_wrap_i64(int64(uint64(f8)>>(uint(b)%64)))
	aR = aQ + base.I32_wrap_i64(int64(uint64(ga)>>(uint(b)%64)))
	aS = aR + base.I32_wrap_i64(int64(uint64(gb)>>(uint(b)%64)))
	aT = aS + base.I32_wrap_i64(int64(uint64(gd)>>(uint(b)%64)))
	cY = aT + base.I32_wrap_i64(int64(uint64(ge)>>(uint(b)%64)))
	gg = gf + base.I64_extend_i32_u(cY)
	gh = gg&c + gf
	it = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	iu = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	gi = it * iu
	gj = gh&c + gi
	gk = gj&c + gi
	iv = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	iw = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	gl = iv * iw
	gm = gk&c + gl
	gn = gm&c + gl
	*(*uint32)(unsafe.Add(a, uint32(l0)+20)) = uint32(gn)
	cZ = base.B2i32(uint32(aQ) < uint32(cX)) + base.B2i32(uint32(aR) < uint32(aQ)) + base.B2i32(uint32(aS) < uint32(aR)) + base.B2i32(uint32(aT) < uint32(aS)) + base.B2i32(uint32(cY) < uint32(aT))
	aU = cZ + base.I32_wrap_i64(int64(uint64(gg)>>(uint(b)%64)))
	aV = aU + base.I32_wrap_i64(int64(uint64(gh)>>(uint(b)%64)))
	aW = aV + base.I32_wrap_i64(int64(uint64(gj)>>(uint(b)%64)))
	aX = aW + base.I32_wrap_i64(int64(uint64(gk)>>(uint(b)%64)))
	aY = aX + base.I32_wrap_i64(int64(uint64(gm)>>(uint(b)%64)))
	c0 = aY + base.I32_wrap_i64(int64(uint64(gn)>>(uint(b)%64)))
	gp = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	gq = base.I64_extend_i32_u(c0) + gp*gp
	ix = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	iy = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	gr = ix * iy
	gs = gq&c + gr
	gt = gs&c + gr
	iz = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	iA = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	gu = iz * iA
	gv = gt&c + gu
	gw = gv&c + gu
	iB = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	iC = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	gx = iB * iC
	gy = gw&c + gx
	gz = gy&c + gx
	*(*uint32)(unsafe.Add(a, uint32(l0)+24)) = uint32(gz)
	iD = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	iE = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	gA = iD * iE
	c1 = base.B2i32(uint32(aU) < uint32(cZ)) + base.B2i32(uint32(aV) < uint32(aU)) + base.B2i32(uint32(aW) < uint32(aV)) + base.B2i32(uint32(aX) < uint32(aW)) + base.B2i32(uint32(aY) < uint32(aX)) + base.B2i32(uint32(c0) < uint32(aY))
	aZ = c1 + base.I32_wrap_i64(int64(uint64(gq)>>(uint(b)%64)))
	a0 = aZ + base.I32_wrap_i64(int64(uint64(gs)>>(uint(b)%64)))
	a1 = a0 + base.I32_wrap_i64(int64(uint64(gt)>>(uint(b)%64)))
	a2 = a1 + base.I32_wrap_i64(int64(uint64(gv)>>(uint(b)%64)))
	a3 = a2 + base.I32_wrap_i64(int64(uint64(gw)>>(uint(b)%64)))
	a4 = a3 + base.I32_wrap_i64(int64(uint64(gy)>>(uint(b)%64)))
	c2 = a4 + base.I32_wrap_i64(int64(uint64(gz)>>(uint(b)%64)))
	gB = gA + base.I64_extend_i32_u(c2)
	gC = gB&c + gA
	iF = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	iG = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	gD = iF * iG
	gE = gC&c + gD
	gF = gE&c + gD
	iH = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	iI = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	gG = iH * iI
	gH = gF&c + gG
	gI = gH&c + gG
	iJ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	iK = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	gJ = iJ * iK
	gK = gI&c + gJ
	gL = gK&c + gJ
	*(*uint32)(unsafe.Add(a, uint32(l0)+28)) = uint32(gL)
	c3 = base.B2i32(uint32(aZ) < uint32(c1)) + base.B2i32(uint32(a0) < uint32(aZ)) + base.B2i32(uint32(a1) < uint32(a0)) + base.B2i32(uint32(a2) < uint32(a1)) + base.B2i32(uint32(a3) < uint32(a2)) + base.B2i32(uint32(a4) < uint32(a3)) + base.B2i32(uint32(c2) < uint32(a4))
	a5 = c3 + base.I32_wrap_i64(int64(uint64(gB)>>(uint(b)%64)))
	a6 = a5 + base.I32_wrap_i64(int64(uint64(gC)>>(uint(b)%64)))
	a7 = a6 + base.I32_wrap_i64(int64(uint64(gE)>>(uint(b)%64)))
	a8 = a7 + base.I32_wrap_i64(int64(uint64(gF)>>(uint(b)%64)))
	a9 = a8 + base.I32_wrap_i64(int64(uint64(gH)>>(uint(b)%64)))
	ba = a9 + base.I32_wrap_i64(int64(uint64(gI)>>(uint(b)%64)))
	bb = ba + base.I32_wrap_i64(int64(uint64(gK)>>(uint(b)%64)))
	c4 = bb + base.I32_wrap_i64(int64(uint64(gL)>>(uint(b)%64)))
	gM = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	gN = base.I64_extend_i32_u(c4) + gM*gM
	iL = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	iM = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	gO = iL * iM
	gP = gN&c + gO
	gQ = gP&c + gO
	iN = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	iO = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	gR = iN * iO
	gS = gQ&c + gR
	gT = gS&c + gR
	iP = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	iQ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	gU = iP * iQ
	gV = gT&c + gU
	gW = gV&c + gU
	*(*uint32)(unsafe.Add(a, uint32(l0)+32)) = uint32(gW)
	iR = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	iS = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	gX = iR * iS
	c5 = base.B2i32(uint32(a5) < uint32(c3)) + base.B2i32(uint32(a6) < uint32(a5)) + base.B2i32(uint32(a7) < uint32(a6)) + base.B2i32(uint32(a8) < uint32(a7)) + base.B2i32(uint32(a9) < uint32(a8)) + base.B2i32(uint32(ba) < uint32(a9)) + base.B2i32(uint32(bb) < uint32(ba)) + base.B2i32(uint32(c4) < uint32(bb))
	bc = c5 + base.I32_wrap_i64(int64(uint64(gN)>>(uint(b)%64)))
	bd = bc + base.I32_wrap_i64(int64(uint64(gP)>>(uint(b)%64)))
	be = bd + base.I32_wrap_i64(int64(uint64(gQ)>>(uint(b)%64)))
	bf = be + base.I32_wrap_i64(int64(uint64(gS)>>(uint(b)%64)))
	bg = bf + base.I32_wrap_i64(int64(uint64(gT)>>(uint(b)%64)))
	bh = bg + base.I32_wrap_i64(int64(uint64(gV)>>(uint(b)%64)))
	c6 = bh + base.I32_wrap_i64(int64(uint64(gW)>>(uint(b)%64)))
	gY = gX + base.I64_extend_i32_u(c6)
	gZ = gY&c + gX
	iT = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	iU = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	g0 = iT * iU
	g1 = gZ&c + g0
	g2 = g1&c + g0
	iV = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	iW = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	g3 = iV * iW
	g4 = g2&c + g3
	g5 = g4&c + g3
	*(*uint32)(unsafe.Add(a, uint32(l0)+36)) = uint32(g5)
	c7 = base.B2i32(uint32(bc) < uint32(c5)) + base.B2i32(uint32(bd) < uint32(bc)) + base.B2i32(uint32(be) < uint32(bd)) + base.B2i32(uint32(bf) < uint32(be)) + base.B2i32(uint32(bg) < uint32(bf)) + base.B2i32(uint32(bh) < uint32(bg)) + base.B2i32(uint32(c6) < uint32(bh))
	bi = c7 + base.I32_wrap_i64(int64(uint64(gY)>>(uint(b)%64)))
	bj = bi + base.I32_wrap_i64(int64(uint64(gZ)>>(uint(b)%64)))
	bk = bj + base.I32_wrap_i64(int64(uint64(g1)>>(uint(b)%64)))
	bl = bk + base.I32_wrap_i64(int64(uint64(g2)>>(uint(b)%64)))
	bm = bl + base.I32_wrap_i64(int64(uint64(g4)>>(uint(b)%64)))
	c8 = bm + base.I32_wrap_i64(int64(uint64(g5)>>(uint(b)%64)))
	g6 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	g7 = base.I64_extend_i32_u(c8) + g6*g6
	iX = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	iY = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	g8 = iX * iY
	g9 = g7&c + g8
	ha = g9&c + g8
	iZ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	i0 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	hb = iZ * i0
	hc = ha&c + hb
	hd = hc&c + hb
	*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(hd)
	i1 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	i2 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	he = i1 * i2
	c9 = base.B2i32(uint32(bi) < uint32(c7)) + base.B2i32(uint32(bj) < uint32(bi)) + base.B2i32(uint32(bk) < uint32(bj)) + base.B2i32(uint32(bl) < uint32(bk)) + base.B2i32(uint32(bm) < uint32(bl)) + base.B2i32(uint32(c8) < uint32(bm))
	bn = c9 + base.I32_wrap_i64(int64(uint64(g7)>>(uint(b)%64)))
	bo = bn + base.I32_wrap_i64(int64(uint64(g9)>>(uint(b)%64)))
	bp = bo + base.I32_wrap_i64(int64(uint64(ha)>>(uint(b)%64)))
	bq = bp + base.I32_wrap_i64(int64(uint64(hc)>>(uint(b)%64)))
	da = bq + base.I32_wrap_i64(int64(uint64(hd)>>(uint(b)%64)))
	hf = he + base.I64_extend_i32_u(da)
	hg = hf&c + he
	i3 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	i4 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	hh = i3 * i4
	hi = hg&c + hh
	hj = hi&c + hh
	*(*uint32)(unsafe.Add(a, uint32(l0)+44)) = uint32(hj)
	db = base.B2i32(uint32(bn) < uint32(c9)) + base.B2i32(uint32(bo) < uint32(bn)) + base.B2i32(uint32(bp) < uint32(bo)) + base.B2i32(uint32(bq) < uint32(bp)) + base.B2i32(uint32(da) < uint32(bq))
	br = db + base.I32_wrap_i64(int64(uint64(hf)>>(uint(b)%64)))
	bs = br + base.I32_wrap_i64(int64(uint64(hg)>>(uint(b)%64)))
	bt = bs + base.I32_wrap_i64(int64(uint64(hi)>>(uint(b)%64)))
	dc = bt + base.I32_wrap_i64(int64(uint64(hj)>>(uint(b)%64)))
	hk = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	hl = base.I64_extend_i32_u(dc) + hk*hk
	i5 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	i6 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	hm = i5 * i6
	hn = hl&c + hm
	ho = hn&c + hm
	*(*uint32)(unsafe.Add(a, uint32(l0)+48)) = uint32(ho)
	i7 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	i8 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	hp = i7 * i8
	dd = base.B2i32(uint32(br) < uint32(db)) + base.B2i32(uint32(bs) < uint32(br)) + base.B2i32(uint32(bt) < uint32(bs)) + base.B2i32(uint32(dc) < uint32(bt))
	bu = dd + base.I32_wrap_i64(int64(uint64(hl)>>(uint(b)%64)))
	bv = bu + base.I32_wrap_i64(int64(uint64(hn)>>(uint(b)%64)))
	de = bv + base.I32_wrap_i64(int64(uint64(ho)>>(uint(b)%64)))
	hq = hp + base.I64_extend_i32_u(de)
	hr = hq&c + hp
	*(*uint32)(unsafe.Add(a, uint32(l0)+52)) = uint32(hr)
	hs = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	df = base.B2i32(uint32(bu) < uint32(dd)) + base.B2i32(uint32(bv) < uint32(bu)) + base.B2i32(uint32(de) < uint32(bv))
	bw = df + base.I32_wrap_i64(int64(uint64(hq)>>(uint(b)%64)))
	dg = bw + base.I32_wrap_i64(int64(uint64(hr)>>(uint(b)%64)))
	ht = hs*hs + base.I64_extend_i32_u(dg)
	*(*uint32)(unsafe.Add(a, uint32(l0)+56)) = uint32(ht)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = base.I32_wrap_i64(int64(uint64(ht)>>(uint(b)%64))) + (base.B2i32(uint32(bw) < uint32(df)) + base.B2i32(uint32(dg) < uint32(bw)))
	goto a
i:
	fr = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	fs = fr * fr
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(fs)
	h2 = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	h3 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	ft = h2 * h3
	e = 32
	fu = ft + int64(uint64(fs)>>(uint(e)%64))
	f = 4294967295
	fv = fu&f + ft
	*(*uint32)(unsafe.Add(a, uint32(l0)+4)) = uint32(fv)
	cH = base.I32_wrap_i64(int64(uint64(fv) >> (uint(e) % 64)))
	cI = cH + base.I32_wrap_i64(int64(uint64(fu)>>(uint(e)%64)))
	fw = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	fx = base.I64_extend_i32_u(cI) + fw*fw
	h4 = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	h5 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	fy = h4 * h5
	fz = fx&f + fy
	fA = fz&f + fy
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(fA)
	h6 = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	h7 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	fB = h6 * h7
	cJ = base.I32_wrap_i64(int64(uint64(fx) >> (uint(e) % 64)))
	aD = cJ + base.B2i32(uint32(cI) < uint32(cH))
	aE = aD + base.I32_wrap_i64(int64(uint64(fz)>>(uint(e)%64)))
	cK = aE + base.I32_wrap_i64(int64(uint64(fA)>>(uint(e)%64)))
	fC = fB + base.I64_extend_i32_u(cK)
	fD = fC&f + fB
	h8 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	h9 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	fE = h8 * h9
	fF = fD&f + fE
	fG = fF&f + fE
	*(*uint32)(unsafe.Add(a, uint32(l0)+12)) = uint32(fG)
	cL = base.B2i32(uint32(aD) < uint32(cJ)) + base.B2i32(uint32(aE) < uint32(aD)) + base.B2i32(uint32(cK) < uint32(aE))
	aF = cL + base.I32_wrap_i64(int64(uint64(fC)>>(uint(e)%64)))
	aG = aF + base.I32_wrap_i64(int64(uint64(fD)>>(uint(e)%64)))
	aH = aG + base.I32_wrap_i64(int64(uint64(fF)>>(uint(e)%64)))
	cM = aH + base.I32_wrap_i64(int64(uint64(fG)>>(uint(e)%64)))
	fH = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	fI = base.I64_extend_i32_u(cM) + fH*fH
	ia = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	ib = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	fJ = ia * ib
	fK = fI&f + fJ
	fL = fK&f + fJ
	*(*uint32)(unsafe.Add(a, uint32(l0)+16)) = uint32(fL)
	ic = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	id = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	fM = ic * id
	cN = base.B2i32(uint32(aF) < uint32(cL)) + base.B2i32(uint32(aG) < uint32(aF)) + base.B2i32(uint32(aH) < uint32(aG)) + base.B2i32(uint32(cM) < uint32(aH))
	aI = cN + base.I32_wrap_i64(int64(uint64(fI)>>(uint(e)%64)))
	aJ = aI + base.I32_wrap_i64(int64(uint64(fK)>>(uint(e)%64)))
	cO = aJ + base.I32_wrap_i64(int64(uint64(fL)>>(uint(e)%64)))
	fN = fM + base.I64_extend_i32_u(cO)
	fO = fN&f + fM
	*(*uint32)(unsafe.Add(a, uint32(l0)+20)) = uint32(fO)
	fP = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	cP = base.B2i32(uint32(aI) < uint32(cN)) + base.B2i32(uint32(aJ) < uint32(aI)) + base.B2i32(uint32(cO) < uint32(aJ))
	aK = cP + base.I32_wrap_i64(int64(uint64(fN)>>(uint(e)%64)))
	cQ = aK + base.I32_wrap_i64(int64(uint64(fO)>>(uint(e)%64)))
	fQ = fP*fP + base.I64_extend_i32_u(cQ)
	*(*uint32)(unsafe.Add(a, uint32(l0)+24)) = uint32(fQ)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = base.I32_wrap_i64(int64(uint64(fQ)>>(uint(e)%64))) + (base.B2i32(uint32(aK) < uint32(cP)) + base.B2i32(uint32(cQ) < uint32(aK)))
	goto a
k:
	Fn14425(m, l0, l1, l2, l3)
	a = m.M
	goto a
s:
	bY = l2 << 2
	if bY != 0 {
		goto T
	}
U:
	bZ = l3 + l2<<3
	goto y
l:
	if uint32(dj) < uint32(di) {
		goto V
	}
	dk = -1
W:
	bz = dk
	goto q
V:
	dk = 1
	goto W
n:
	dp = 4
	dq = dm - 1
	if 0 < dq {
		bx = bx - dp
		by = by - dp
		dm = dq
		goto m
	}
	J = I
	goto c
o:
	dr = 1
	goto p
r:
	bA = 0
	if d <= bA {
		goto d
	}
	if 4 <= uint32(d) {
		goto X
	}
	N = l3
	O = l1
	P = g
	y = d
	Q = bA
Y:
	if y&1 != 0 {
		goto Z
	}
	dK = N
	dL = O
	dM = P
	dN = Q
	dO = y
aa:
	if y == 1 {
		goto d
	}
	R = dK
	S = dL
	T = dM
	bJ = dN
	dP = dO
ab:
	dQ = *(*int32)(unsafe.Add(a, uint32(S)))
	dR = dQ - bJ
	dS = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(R))) = dR - dS
	bK = 4
	dT = *(*int32)(unsafe.Add(a, uint32(S+bK)))
	dU = base.B2i32(uint32(dR) < uint32(dS)) + base.B2i32(uint32(dQ) < uint32(bJ))
	dV = dT - dU
	dW = *(*int32)(unsafe.Add(a, uint32(T+bK)))
	*(*int32)(unsafe.Add(a, uint32(R+bK))) = dV - dW
	bL = 8
	dX = dP - 2
	if dX != 0 {
		R = R + bL
		S = S + bL
		T = T + bL
		bJ = base.B2i32(uint32(dV) < uint32(dW)) + base.B2i32(uint32(dT) < uint32(dU))
		dP = dX
		goto ab
	}
d:
	goto b
X:
	h = l3
	i = l1
	j = g
	ds = d
	bB = bA
ac:
	dt = *(*int32)(unsafe.Add(a, uint32(i)))
	du = dt - bB
	dv = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(h))) = du - dv
	if uint32(dt) < uint32(bB) {
		goto ad
	}
	dw = 0
ae:
	K = 4
	dx = *(*int32)(unsafe.Add(a, uint32(i+K)))
	bC = dw - base.B2i32(uint32(du) < uint32(dv)) + dx
	dy = *(*int32)(unsafe.Add(a, uint32(j+K)))
	*(*int32)(unsafe.Add(a, uint32(h+4))) = bC - dy
	bD = 8
	dz = *(*int32)(unsafe.Add(a, uint32(i+bD)))
	bE = dz - base.B2i32(uint32(bC) < uint32(dy)) - base.B2i32(uint32(dx) < uint32(bC))
	dA = *(*int32)(unsafe.Add(a, uint32(j+bD)))
	*(*int32)(unsafe.Add(a, uint32(h+bD))) = bE - dA
	bF = 12
	dB = *(*int32)(unsafe.Add(a, uint32(i+bF)))
	bG = dB - base.B2i32(uint32(bE) < uint32(dA)) - base.B2i32(uint32(dz) < uint32(bE))
	dC = *(*int32)(unsafe.Add(a, uint32(j+bF)))
	*(*int32)(unsafe.Add(a, uint32(h+bF))) = bG - dC
	dD = base.B2i32(uint32(bG) < uint32(dC)) + base.B2i32(uint32(dB) < uint32(bG))
	bH = 16
	dE = h + bH
	dF = j + bH
	dG = i + bH
	L = ds - K
	if uint32(K) <= uint32(L) {
		h = dE
		i = dG
		j = dF
		ds = L
		bB = dD
		goto ac
	}
	if L == 0 {
		goto d
	}
	N = dE
	O = dG
	P = dF
	y = L
	Q = dD
	goto Y
ad:
	dw = -1
	goto ae
Z:
	dH = *(*int32)(unsafe.Add(a, uint32(O)))
	dI = dH - Q
	dJ = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(N))) = dI - dJ
	bI = 4
	dK = N + bI
	dL = O + bI
	dM = P + bI
	dN = base.B2i32(uint32(dI) < uint32(dJ)) + base.B2i32(uint32(dH) < uint32(Q))
	dO = y - 1
	goto aa
t:
	k = l3
	l = g
	n = l1
	dY = d
	bN = bM
af:
	dZ = *(*int32)(unsafe.Add(a, uint32(l)))
	d0 = dZ - bN
	d1 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d0 - d1
	if uint32(dZ) < uint32(bN) {
		goto ag
	}
	d2 = 0
ah:
	U = 4
	d3 = *(*int32)(unsafe.Add(a, uint32(l+U)))
	bO = d2 - base.B2i32(uint32(d0) < uint32(d1)) + d3
	d4 = *(*int32)(unsafe.Add(a, uint32(n+U)))
	*(*int32)(unsafe.Add(a, uint32(k+4))) = bO - d4
	bP = 8
	d5 = *(*int32)(unsafe.Add(a, uint32(l+bP)))
	bQ = d5 - base.B2i32(uint32(bO) < uint32(d4)) - base.B2i32(uint32(d3) < uint32(bO))
	d6 = *(*int32)(unsafe.Add(a, uint32(n+bP)))
	*(*int32)(unsafe.Add(a, uint32(k+bP))) = bQ - d6
	bR = 12
	d7 = *(*int32)(unsafe.Add(a, uint32(l+bR)))
	bS = d7 - base.B2i32(uint32(bQ) < uint32(d6)) - base.B2i32(uint32(d5) < uint32(bQ))
	d8 = *(*int32)(unsafe.Add(a, uint32(n+bR)))
	*(*int32)(unsafe.Add(a, uint32(k+bR))) = bS - d8
	d9 = base.B2i32(uint32(bS) < uint32(d8)) + base.B2i32(uint32(d7) < uint32(bS))
	bT = 16
	ea = k + bT
	eb = n + bT
	ec = l + bT
	V = dY - U
	if uint32(U) <= uint32(V) {
		k = ea
		l = ec
		n = eb
		dY = V
		bN = d9
		goto af
	}
	if V == 0 {
		goto b
	}
	W = ea
	X = ec
	Y = eb
	z = V
	Z = d9
	goto u
ag:
	d2 = -1
	goto ah
v:
	ed = *(*int32)(unsafe.Add(a, uint32(X)))
	ee = ed - Z
	ef = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(W))) = ee - ef
	bU = 4
	eg = W + bU
	eh = X + bU
	ei = Y + bU
	ej = base.B2i32(uint32(ee) < uint32(ef)) + base.B2i32(uint32(ed) < uint32(Z))
	ek = z - 1
	goto w
T:
	base.MemoryFill(m, l3+bY, int32(0), bY)
	goto U
z:
	eE = 0
	goto E
A:
	o = l3
	p = l0
	q = b1
	ew = l2
	hv = hu
ai:
	i9 = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
	ja = int64(*(*uint32)(unsafe.Add(a, uint32(p))))
	hw = i9 + (hv + ja)
	*(*uint32)(unsafe.Add(a, uint32(o))) = uint32(hw)
	A = 4
	jb = int64(*(*uint32)(unsafe.Add(a, uint32(q+A))))
	jc = int64(*(*uint32)(unsafe.Add(a, uint32(p+A))))
	az = 32
	hx = jb + jc + int64(uint64(hw)>>(uint(az)%64))
	*(*uint32)(unsafe.Add(a, uint32(o+A))) = uint32(hx)
	b2 = 8
	jd = int64(*(*uint32)(unsafe.Add(a, uint32(q+b2))))
	je = int64(*(*uint32)(unsafe.Add(a, uint32(p+b2))))
	hy = jd + je + int64(uint64(hx)>>(uint(az)%64))
	*(*uint32)(unsafe.Add(a, uint32(o+b2))) = uint32(hy)
	b3 = 12
	jf = int64(*(*uint32)(unsafe.Add(a, uint32(q+b3))))
	jg = int64(*(*uint32)(unsafe.Add(a, uint32(p+b3))))
	hz = jf + jg + int64(uint64(hy)>>(uint(az)%64))
	*(*uint32)(unsafe.Add(a, uint32(o+b3))) = uint32(hz)
	cB = int64(uint64(hz) >> (uint(az) % 64))
	b4 = 16
	ex = o + b4
	ey = q + b4
	ez = p + b4
	ad = ew - A
	if uint32(A) <= uint32(ad) {
		o = ex
		p = ez
		q = ey
		ew = ad
		hv = cB
		goto ai
	}
	if ad == 0 {
		cD = cB
		goto e
	}
	b5 = ex
	b6 = ez
	b7 = ey
	b8 = ad
	hA = cB
	goto B
F:
	fa = 0
	goto L
G:
	s = r
	t = l3
	u = r
	eF = l2
	cd = cc
aj:
	eG = *(*int32)(unsafe.Add(a, uint32(t)))
	eH = eG - cd
	eI = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(s))) = eH - eI
	if uint32(eG) < uint32(cd) {
		goto ak
	}
	eJ = 0
al:
	aj = 4
	eK = *(*int32)(unsafe.Add(a, uint32(t+aj)))
	ce = eJ - base.B2i32(uint32(eH) < uint32(eI)) + eK
	eL = *(*int32)(unsafe.Add(a, uint32(u+aj)))
	*(*int32)(unsafe.Add(a, uint32(s+4))) = ce - eL
	cf = 8
	eM = *(*int32)(unsafe.Add(a, uint32(t+cf)))
	cg = eM - base.B2i32(uint32(ce) < uint32(eL)) - base.B2i32(uint32(eK) < uint32(ce))
	eN = *(*int32)(unsafe.Add(a, uint32(u+cf)))
	*(*int32)(unsafe.Add(a, uint32(s+cf))) = cg - eN
	ch = 12
	eO = *(*int32)(unsafe.Add(a, uint32(t+ch)))
	ci = eO - base.B2i32(uint32(cg) < uint32(eN)) - base.B2i32(uint32(eM) < uint32(cg))
	eP = *(*int32)(unsafe.Add(a, uint32(u+ch)))
	*(*int32)(unsafe.Add(a, uint32(s+ch))) = ci - eP
	cj = base.B2i32(uint32(ci) < uint32(eP)) + base.B2i32(uint32(eO) < uint32(ci))
	ck = 16
	eQ = s + ck
	eR = u + ck
	eS = t + ck
	ak = eF - aj
	if uint32(aj) <= uint32(ak) {
		s = eQ
		t = eS
		u = eR
		eF = ak
		cd = cj
		goto aj
	}
	if ak == 0 {
		cq = cj
		goto f
	}
	al = eQ
	am = eS
	an = eR
	D = ak
	ao = cj
	goto H
ak:
	eJ = -1
	goto al
I:
	eT = *(*int32)(unsafe.Add(a, uint32(am)))
	eU = eT - ao
	eV = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(al))) = eU - eV
	cl = 4
	eW = al + cl
	eX = am + cl
	eY = an + cl
	cm = base.B2i32(uint32(eU) < uint32(eV)) + base.B2i32(uint32(eT) < uint32(ao))
	eZ = D - 1
	goto J
M:
	fk = 0
	goto R
N:
	v = E
	w = E
	x = r
	fc = l2
	hK = hJ
am:
	jr = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
	js = int64(*(*uint32)(unsafe.Add(a, uint32(w))))
	hL = jr + (hK + js)
	*(*uint32)(unsafe.Add(a, uint32(v))) = uint32(hL)
	F = 4
	jt = int64(*(*uint32)(unsafe.Add(a, uint32(x+F))))
	ju = int64(*(*uint32)(unsafe.Add(a, uint32(w+F))))
	aB = 32
	hM = jt + ju + int64(uint64(hL)>>(uint(aB)%64))
	*(*uint32)(unsafe.Add(a, uint32(v+F))) = uint32(hM)
	cr = 8
	jv = int64(*(*uint32)(unsafe.Add(a, uint32(x+cr))))
	jw = int64(*(*uint32)(unsafe.Add(a, uint32(w+cr))))
	hN = jv + jw + int64(uint64(hM)>>(uint(aB)%64))
	*(*uint32)(unsafe.Add(a, uint32(v+cr))) = uint32(hN)
	cs = 12
	jx = int64(*(*uint32)(unsafe.Add(a, uint32(x+cs))))
	jy = int64(*(*uint32)(unsafe.Add(a, uint32(w+cs))))
	hO = jx + jy + int64(uint64(hN)>>(uint(aB)%64))
	*(*uint32)(unsafe.Add(a, uint32(v+cs))) = uint32(hO)
	cE = int64(uint64(hO) >> (uint(aB) % 64))
	ct = 16
	fd = v + ct
	fe = x + ct
	ff = w + ct
	as = fc - F
	if uint32(F) <= uint32(as) {
		v = fd
		w = ff
		x = fe
		fc = as
		hK = cE
		goto am
	}
	if as == 0 {
		cG = cE
		goto g
	}
	cu = fd
	cv = ff
	cw = fe
	cx = as
	hP = cE
	goto O
}
func Fn14496(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, G, c, w, H, I, o, J, p, K, L, N, q, O, d, P int32
	var h, Q, x, R, S, T, U, y, V, r, z, e, s, f, i, t int32
	var j, A, k, l, B, W, X, C, Y, Z, D, u, aa, ab, ac, ad int32
	var g, E, ae, b, F, af, ag, ah, ai, aj, ak, v int32
	_, _ = ah, aj
	n = 0
	G = m.G0
	c = G - 1024
	m.G0 = c
	if l1 != 0 {
		goto h
	}
	w = n
i:
	if w == 0 {
		goto j
	}
	p = Fn14229(m, 23329132)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if p == 0 {
		goto k
	}
	d = Fn14252(m, p, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if l2&128 != 0 {
		goto e
	}
	if l2&1 != 0 {
		goto l
	}
m:
	y = Fn14246(m, l0, c, 1024)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if y <= 0 {
		b = 1
		goto b
	}
	r = l2 & 524288
	z = y
	e = n
n:
	s = 0
	f = z
o:
	i = 1
	t = 0
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c+f-i))))
	if j == 10 {
		k = i
		l = t
		goto d
	}
	if s != 0 {
		goto p
	}
	if j != 13 {
		goto f
	}
	k = 0
	l = 1
d:
	B = 1
	if B < f {
		s = k
		f = f - B
		goto o
	}
	if r != 0 {
		goto q
	}
	if l != 0 {
		g = e
		goto c
	}
	W = Fn14245(m, d, 9350794)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W < 0 {
		b = 0
		goto b
	}
	g = e
c:
	E = Fn14246(m, l0, c, 1024)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if 0 < E {
		z = E
		e = g
		goto n
	}
	b = 1
b:
	F = 0
	af = Fn14237(m, d, 11, F, F)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn14253(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn14230(m, p)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	v = b & base.B2i32(0 < af)
g:
	m.G0 = c + 1024
	return v
h:
	w = l0
	goto i
j:
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8985010, 538, 8400613)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 13, 786690, o, o)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		v = o
		goto g
	}
a:
	return 0
k:
	Fn14959(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn14960(m, 8985010, 548, 8400613)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 13, 524320, q, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	v = q
	goto g
e:
	h = Fn14239(m, l0, c, 1024)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	x = base.B2i32(h <= 0)
	if h <= 0 {
		b = x
		goto b
	}
	R = Fn14242(m, d, c, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == h {
		goto e
	}
	b = x
	goto b
l:
	T = Fn14245(m, d, 9350757)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T < 0 {
		b = n
		goto b
	}
	goto m
f:
	if r != 0 {
		goto r
	}
	u = e
s:
	aa = Fn14242(m, d, c, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != f {
		goto t
	}
	if s == 0 {
		g = u
		goto c
	}
	ac = Fn14245(m, d, 9350794)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac < 0 {
		b = 0
		goto b
	}
	g = u
	goto c
p:
	if j == 13 {
		k = i
		l = t
		goto d
	}
	A = 0
	if base.B2i32(r == A)|base.B2i32(j != 32) == A {
		k = i
		l = t
		goto d
	}
	goto f
q:
	g = e + 1
	goto c
r:
	if 0 < e {
		goto u
	}
v:
	u = 0
	goto s
u:
	C = e
w:
	Y = Fn14245(m, d, 9350794)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y < 0 {
		b = 0
		goto b
	}
	D = C - 1
	if D != 0 {
		C = D
		goto w
	}
	goto v
t:
	b = 0
	goto b
}
func Fn14875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, r, s, t, d, e, f, h, g, u, v, w, x, y, z, A int32
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var i, j, k, ay, az, l, aA, aB, aC, aD, aE, n, o, aF, aG, aH int32
	var aI, p, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, q, c int32
	var aV int32
	b = 0
	r = m.G0
	m.G0 = r - 32
	s = m.G0
	if s < b {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if t == 0 {
		c = b
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+132))
	x = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, u, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		c = b
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	B = Fn14390(m, e, g, z, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == 0 {
		c = b
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+132))
	F = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, e, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		c = b
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+128))
	L = m.T0[K].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, d, H, I, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		c = b
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	P = Fn14394(m, d, d, 3, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == 0 {
		c = b
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	T = Fn14390(m, R, e, d, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T == 0 {
		c = b
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	X = Fn14387(m, h, g, V, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X == 0 {
		c = b
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, Z, h, l4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac == 0 {
		c = b
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ag = Fn14387(m, f, ae, f, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if ag == 0 {
		c = b
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ak = Fn14394(m, ai, f, 2, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak == 0 {
		c = b
		goto a
	}
d:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ao = Fn14681(m, am, an, l4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao == 0 {
		c = b
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if ar == 0 {
		goto d
	}
e:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	au = Fn14681(m, as, at, l4)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if au == 0 {
		c = b
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if ax == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+144))
	if j != 0 {
		goto f
	}
	n = i
g:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+128))
	aH = m.T0[aG].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, o, o, aF, l4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if aH == 0 {
		c = b
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+128))
	aM = m.T0[aL].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, p, p, aJ, l4)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if aM == 0 {
		c = b
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+128))
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, aO, aP, aQ, l4)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if aT == 0 {
		c = b
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = q
	c = 1
a:
	aV = m.G0
	m.G0 = aV + 32
	return c
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, k, k, l4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay == 0 {
		c = b
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+144))
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l, l, l4)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if aC == 0 {
		c = b
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = aE
	goto g
}
func Fn15166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, dI, dJ, k, C, D, E, dK, br, dL, F, q, bs, bt, bu, G int32
	var bv, bw, H, I, bx, by, J, K, bz, L, N, bA, O, P, bB, bC int32
	var bD, bE, bF, bG, bH, bI, dM, Q, bJ, bK, R, bL, S, T, bM, U int32
	var V, bN, W, X, bO, bP, Y, dN, dO, bQ, dP, h, Z, aa, ab, dQ int32
	var bR, dR, ac, r, bS, bT, bU, ad, bV, bW, ae, af, bX, bY, ag, ah int32
	var bZ, ai, aj, b0, ak, al, b1, b2, b3, b4, b5, b6, b7, b8, dS, am int32
	var b9, ca, an, cb, ao, ap, cc, aq, ar, cd, as, at, ce, cf, au, dT int32
	var dU, av, dV, l, aw, ax, ay, dW, cg, dX, az, s, ch, ci, cj, aA int32
	var ck, cl, aB, aC, cm, cn, aD, aE, co, aF, aG, cp, aH, aI, cq, cr int32
	var cs, ct, cu, cv, cw, cx, dY, aJ, cy, cz, aK, cA, aL, aM, cB, aN int32
	var aO, cC, aP, aQ, cD, cE, aR, dZ, d0, cF, d1, i, d2, d, d3, d4 int32
	var g, d5, c, d6, cG, d7, d8, cH, d9, ea, eb, ec, cI, ed, cJ, ee int32
	var ef, cK, cL, eg, eh, ei, ej, ek, el, em, cM, en, eo, ep, eq, er int32
	var es, et, cN, aS, t, eu, n, cO, cP, cQ, ev, ew, aT, aU, cR, cS int32
	var cT, cU, cV, u, v, cW, cX, aV, w, ex, o, cY, cZ, c0, ey, ez int32
	var aW, aX, c1, c2, c3, c4, c5, x, y, eA, eB, c6, eC, p, aY, aZ int32
	var a0, eD, c7, eE, a1, z, c8, c9, da, a2, db, dc, a3, a4, dd, de int32
	var a5, a6, df, a7, a8, dg, a9, ba, dh, di, dj, dk, dl, dm, dn, do int32
	var eF, bb, dp, dq, bc, dr, bd, be, ds, bf, bg, dt, bh, bi, du, dv int32
	var bj, dw, eG, dx, dy, b, e, f, eH, dz, eI, dA, bk, eJ, A, dB int32
	var B, bl, bm, dC, dD, eK, eL, bn, bo, bp, dE, eM, eN, bq, eO, eP int32
	var dF, dG, eQ, dH, eR int32
	_ = et
	j = 0
	dI = m.G0
	m.G0 = dI - 32
	dJ = m.G0
	if dJ < j {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(k)+4))
	E = D - 1
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if dK&4 != 0 {
		goto s
	}
	if D == 0 {
		goto t
	}
	dM = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = *(*int32)(unsafe.Add(a, uint32(dM+E<<2)))
	bJ = 0
	bK = 16
	R = int32(uint32(Q) >> (uint(bK) % 32))
	if R != 0 {
		goto u
	}
	bL = bJ
v:
	if R != 0 {
		goto w
	}
	S = Q
x:
	T = int32(uint32(S) >> 8)
	if T != 0 {
		goto y
	}
	bM = 0
z:
	if T != 0 {
		goto A
	}
	U = S
B:
	V = int32(uint32(U) >> 4)
	if V != 0 {
		goto C
	}
	bN = 0
D:
	if V != 0 {
		goto E
	}
	W = U
F:
	X = int32(uint32(W) >> 2)
	if X != 0 {
		goto G
	}
	bO = 0
H:
	if X != 0 {
		goto I
	}
	bP = W
J:
	Y = E<<5 | base.B2i32(Q != bJ) | bL | bM | bN | bO + base.B2i32(1 < uint32(bP))
h:
	if 10001 <= Y {
		goto K
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if h == 0 {
		goto i
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ab = aa - 1
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if dQ&4 != 0 {
		goto L
	}
	if aa == 0 {
		goto M
	}
	dS = *(*int32)(unsafe.Add(a, uint32(h)))
	am = *(*int32)(unsafe.Add(a, uint32(dS+ab<<2)))
	b9 = 0
	ca = 16
	an = int32(uint32(am) >> (uint(ca) % 32))
	if an != 0 {
		goto N
	}
	cb = b9
O:
	if an != 0 {
		goto P
	}
	ao = am
Q:
	ap = int32(uint32(ao) >> 8)
	if ap != 0 {
		goto R
	}
	cc = 0
S:
	if ap != 0 {
		goto T
	}
	aq = ao
U:
	ar = int32(uint32(aq) >> 4)
	if ar != 0 {
		goto V
	}
	cd = 0
W:
	if ar != 0 {
		goto X
	}
	as = aq
Y:
	at = int32(uint32(as) >> 2)
	if at != 0 {
		goto Z
	}
	ce = 0
aa:
	if at != 0 {
		goto ab
	}
	cf = as
ac:
	au = ab<<5 | base.B2i32(am != b9) | cb | cc | cd | ce + base.B2i32(1 < uint32(cf))
j:
	if au < 10001 {
		goto i
	}
	Fn14959(m)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	Fn14960(m, 8972880, 54, 8407132)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	av = 0
	Fn14961(m, 5, 130, av, av)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dy = av
ad:
	b = dy
	e = j
	f = -1
b:
	Fn14346(m, e)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if b != 0 {
		goto ae
	}
k:
	Fn14316(m, b)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	dH = f
af:
	eR = m.G0
	m.G0 = eR + 32
	return dH
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	br = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 0 < br {
		goto ag
	}
	bH = C
ah:
	if D != 0 {
		goto ai
	}
	bI = 0
aj:
	Y = bI
	goto h
ag:
	dL = *(*int32)(unsafe.Add(a, uint32(k)))
	F = dL
	q = E
	bs = C
	bt = br
	bu = C
ak:
	if q != 0 {
		goto al
	}
	G = -1
am:
	bv = 0
	bw = 16
	H = *(*int32)(unsafe.Add(a, uint32(F)))
	I = int32(uint32(H) >> (uint(bw) % 32))
	if I != 0 {
		goto an
	}
	bx = bv
ao:
	by = 0
	if I != 0 {
		goto ap
	}
	J = H
aq:
	K = int32(uint32(J) >> 8)
	if K != 0 {
		goto ar
	}
	bz = by
as:
	if K != 0 {
		goto at
	}
	L = J
au:
	N = int32(uint32(L) >> 4)
	if N != 0 {
		goto av
	}
	bA = 0
aw:
	if N != 0 {
		goto ax
	}
	O = L
ay:
	P = int32(uint32(O) >> 2)
	if P != 0 {
		goto az
	}
	bB = 0
aA:
	if P != 0 {
		goto aB
	}
	bC = O
aC:
	if q != 0 {
		goto aD
	}
	bD = bx | base.B2i32(H != by) | bz | bA | bB + base.B2i32(1 < uint32(bC))
aE:
	bE = (G^-1)&32 + bs + bD
	bF = 1
	bG = bt - bF
	if bG != 0 {
		F = F + 4
		q = q - bF
		bs = bE
		bt = bG
		bu = G
		goto ak
	}
	bH = bE
	goto ah
al:
	G = bu
	goto am
an:
	bx = bw
	goto ao
ap:
	J = I
	goto aq
ar:
	bz = 8
	goto as
at:
	L = K
	goto au
av:
	bA = 4
	goto aw
ax:
	O = N
	goto ay
az:
	bB = 2
	goto aA
aB:
	bC = P
	goto aC
aD:
	bD = bv
	goto aE
ai:
	bI = bH
	goto aj
t:
	Y = 0
	goto h
u:
	bL = bK
	goto v
w:
	S = R
	goto x
y:
	bM = 8
	goto z
A:
	U = T
	goto B
C:
	bN = 4
	goto D
E:
	W = V
	goto F
G:
	bO = 2
	goto H
I:
	bP = X
	goto J
K:
	Fn14959(m)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	Fn14960(m, 8972880, 48, 8407132)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	bQ = 0
	Fn14961(m, 5, 103, bQ, bQ)
	a = m.M
	dP = m.ExcPending
	if dP == 0 {
		dy = j
		goto ad
	}
a:
	return 0
i:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ay = ax - 1
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if dW&4 != 0 {
		goto aF
	}
	if ax == 0 {
		goto aG
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l)))
	aJ = *(*int32)(unsafe.Add(a, uint32(dY+ay<<2)))
	cy = 0
	cz = 16
	aK = int32(uint32(aJ) >> (uint(cz) % 32))
	if aK != 0 {
		goto aH
	}
	cA = cy
aI:
	if aK != 0 {
		goto aJ
	}
	aL = aJ
aK:
	aM = int32(uint32(aL) >> 8)
	if aM != 0 {
		goto aL
	}
	cB = 0
aM:
	if aM != 0 {
		goto aN
	}
	aN = aL
aO:
	aO = int32(uint32(aN) >> 4)
	if aO != 0 {
		goto aP
	}
	cC = 0
aQ:
	if aO != 0 {
		goto aR
	}
	aP = aN
aS:
	aQ = int32(uint32(aP) >> 2)
	if aQ != 0 {
		goto aT
	}
	cD = 0
aU:
	if aQ != 0 {
		goto aV
	}
	cE = aP
aW:
	aR = ay<<5 | base.B2i32(aJ != cy) | cA | cB | cC | cD + base.B2i32(1 < uint32(cE))
l:
	if aR <= 511 {
		goto aX
	}
	i = -1
	d2 = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	d = Fn14312(m, d2)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if d == 0 {
		goto aY
	}
	Fn14317(m, d)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	g = Fn14319(m, d)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	c = Fn14319(m, d)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if c == 0 {
		goto aZ
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if cG == 0 {
		goto a0
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+76)))
	if ea&1 != 0 {
		goto a1
	}
	cK = j
	cL = cG
a2:
	eg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	ej = m.T0[ei].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l2, c, l1, cL, eg, d, cK)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ej == 0 {
		goto a3
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ep = Fn14344(m, g, eo)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if ep == 0 {
		goto e
	}
	er = Fn14430(m, g, 1)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if er == 0 {
		goto e
	}
	et = 23344248
	if c == 0 {
		goto a4
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aS != 0 {
		goto a5
	}
	t = 1
a6:
	eu = *(*int32)(unsafe.Add(a, _consts[105]))
	if aS != eu {
		u = t
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = *(*int32)(unsafe.Add(a, _consts[106]))
	if cO < n {
		u = t
		goto c
	}
	if aS != 0 {
		goto a7
	}
	cP = -1
a8:
	if n < cO {
		goto m
	}
	if n <= 0 {
		goto a9
	}
	cQ = n<<2 - 4
	ev = *(*int32)(unsafe.Add(a, uint32(c)))
	ew = *(*int32)(unsafe.Add(a, _consts[107]))
	aT = cQ + ev
	aU = ew + cQ
	cR = n + 1
ba:
	cS = *(*int32)(unsafe.Add(a, uint32(aT)))
	cT = *(*int32)(unsafe.Add(a, uint32(aU)))
	if uint32(cT) < uint32(cS) {
		u = t
		goto c
	}
	if uint32(cS) < uint32(cT) {
		goto m
	}
	cU = 4
	cV = cR - 1
	if 2 <= cV {
		aT = aT - cU
		aU = aU - cU
		cR = cV
		goto ba
	}
	v = 0
f:
	if v <= 0 {
		goto e
	}
	if g != 0 {
		goto bb
	}
	cW = 0
bc:
	if cW == 0 {
		goto bd
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aV != 0 {
		goto be
	}
	w = 1
bf:
	ex = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aV != ex {
		x = w
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cY < o {
		x = w
		goto d
	}
	if aV != 0 {
		goto bg
	}
	cZ = -1
bh:
	if o < cY {
		goto n
	}
	if o <= 0 {
		goto bi
	}
	c0 = o<<2 - 4
	ey = *(*int32)(unsafe.Add(a, uint32(c)))
	ez = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = c0 + ey
	aX = ez + c0
	c1 = o + 1
bj:
	c2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	c3 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if uint32(c3) < uint32(c2) {
		x = w
		goto d
	}
	if uint32(c2) < uint32(c3) {
		goto n
	}
	c4 = 4
	c5 = c1 - 1
	if 2 <= c5 {
		aW = aW - c4
		aX = aX - c4
		c1 = c5
		goto bj
	}
	y = 0
g:
	if y != 0 {
		goto bk
	}
e:
	Fn14959(m)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	Fn14960(m, 8972880, 97, 8407132)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	c6 = 0
	Fn14961(m, 5, 128, c6, c6)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	b = d
	e = c
	f = i
	goto b
L:
	bR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 0 < bR {
		goto bl
	}
	b7 = Z
bm:
	if aa != 0 {
		goto bn
	}
	b8 = 0
bo:
	au = b8
	goto j
bl:
	dR = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = dR
	r = ab
	bS = Z
	bT = bR
	bU = Z
bp:
	if r != 0 {
		goto bq
	}
	ad = -1
br:
	bV = 0
	bW = 16
	ae = *(*int32)(unsafe.Add(a, uint32(ac)))
	af = int32(uint32(ae) >> (uint(bW) % 32))
	if af != 0 {
		goto bs
	}
	bX = bV
bt:
	bY = 0
	if af != 0 {
		goto bu
	}
	ag = ae
bv:
	ah = int32(uint32(ag) >> 8)
	if ah != 0 {
		goto bw
	}
	bZ = bY
bx:
	if ah != 0 {
		goto by
	}
	ai = ag
bz:
	aj = int32(uint32(ai) >> 4)
	if aj != 0 {
		goto bA
	}
	b0 = 0
bB:
	if aj != 0 {
		goto bC
	}
	ak = ai
bD:
	al = int32(uint32(ak) >> 2)
	if al != 0 {
		goto bE
	}
	b1 = 0
bF:
	if al != 0 {
		goto bG
	}
	b2 = ak
bH:
	if r != 0 {
		goto bI
	}
	b3 = bX | base.B2i32(ae != bY) | bZ | b0 | b1 + base.B2i32(1 < uint32(b2))
bJ:
	b4 = (ad^-1)&32 + bS + b3
	b5 = 1
	b6 = bT - b5
	if b6 != 0 {
		ac = ac + 4
		r = r - b5
		bS = b4
		bT = b6
		bU = ad
		goto bp
	}
	b7 = b4
	goto bm
bq:
	ad = bU
	goto br
bs:
	bX = bW
	goto bt
bu:
	ag = af
	goto bv
bw:
	bZ = 8
	goto bx
by:
	ai = ah
	goto bz
bA:
	b0 = 4
	goto bB
bC:
	ak = aj
	goto bD
bE:
	b1 = 2
	goto bF
bG:
	b2 = al
	goto bH
bI:
	b3 = bV
	goto bJ
bn:
	b8 = b7
	goto bo
M:
	au = 0
	goto j
N:
	cb = ca
	goto O
P:
	ao = an
	goto Q
R:
	cc = 8
	goto S
T:
	aq = ap
	goto U
V:
	cd = 4
	goto W
X:
	as = ar
	goto Y
Z:
	ce = 2
	goto aa
ab:
	cf = at
	goto ac
aF:
	cg = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 0 < cg {
		goto bK
	}
	cw = aw
bL:
	if ax != 0 {
		goto bM
	}
	cx = 0
bN:
	aR = cx
	goto l
bK:
	dX = *(*int32)(unsafe.Add(a, uint32(l)))
	az = dX
	s = ay
	ch = aw
	ci = cg
	cj = aw
bO:
	if s != 0 {
		goto bP
	}
	aA = -1
bQ:
	ck = 0
	cl = 16
	aB = *(*int32)(unsafe.Add(a, uint32(az)))
	aC = int32(uint32(aB) >> (uint(cl) % 32))
	if aC != 0 {
		goto bR
	}
	cm = ck
bS:
	cn = 0
	if aC != 0 {
		goto bT
	}
	aD = aB
bU:
	aE = int32(uint32(aD) >> 8)
	if aE != 0 {
		goto bV
	}
	co = cn
bW:
	if aE != 0 {
		goto bX
	}
	aF = aD
bY:
	aG = int32(uint32(aF) >> 4)
	if aG != 0 {
		goto bZ
	}
	cp = 0
b0:
	if aG != 0 {
		goto b1
	}
	aH = aF
b2:
	aI = int32(uint32(aH) >> 2)
	if aI != 0 {
		goto b3
	}
	cq = 0
b4:
	if aI != 0 {
		goto b5
	}
	cr = aH
b6:
	if s != 0 {
		goto b7
	}
	cs = cm | base.B2i32(aB != cn) | co | cp | cq + base.B2i32(1 < uint32(cr))
b8:
	ct = (aA^-1)&32 + ch + cs
	cu = 1
	cv = ci - cu
	if cv != 0 {
		az = az + 4
		s = s - cu
		ch = ct
		ci = cv
		cj = aA
		goto bO
	}
	cw = ct
	goto bL
bP:
	aA = cj
	goto bQ
bR:
	cm = cl
	goto bS
bT:
	aD = aC
	goto bU
bV:
	co = 8
	goto bW
bX:
	aF = aE
	goto bY
bZ:
	cp = 4
	goto b0
b1:
	aH = aG
	goto b2
b3:
	cq = 2
	goto b4
b5:
	cr = aI
	goto b6
b7:
	cs = ck
	goto b8
bM:
	cx = cw
	goto bN
aG:
	aR = 0
	goto l
aH:
	cA = cz
	goto aI
aJ:
	aL = aK
	goto aK
aL:
	cB = 8
	goto aM
aN:
	aN = aM
	goto aO
aP:
	cC = 4
	goto aQ
aR:
	aP = aO
	goto aS
aT:
	cD = 2
	goto aU
aV:
	cE = aQ
	goto aW
aX:
	Fn14959(m)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	Fn14960(m, 8972880, 59, 8407132)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	cF = 0
	Fn14961(m, 5, 126, cF, cF)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	dH = 0
	goto af
aY:
	b = 0
	e = j
	f = i
	goto b
aZ:
	b = d
	e = 0
	f = i
	goto b
a0:
	Fn14959(m)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	Fn14960(m, 8972880, 73, 8407132)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	cH = 0
	Fn14961(m, 5, 100, cH, cH)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	b = d
	e = c
	f = i
	goto b
a1:
	eb = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	ec = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cI = Fn14408(m, l2+80, eb, ec, d)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	ee = *(*int32)(unsafe.Add(a, uint32(cJ)+16))
	*(*int32)(unsafe.Add(a, uint32(cJ)+16)) = ee | 4
	if cI == 0 {
		b = d
		e = c
		f = i
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	cK = cI
	cL = ef
	goto a2
a3:
	Fn14959(m)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	Fn14960(m, 8972880, 88, 8407132)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	cM = 0
	Fn14961(m, 5, 524291, cM, cM)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	b = d
	e = c
	f = i
	goto b
bk:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a0 = aZ - 1
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if eD&4 != 0 {
		goto b9
	}
	if aZ == 0 {
		goto ca
	}
	eF = *(*int32)(unsafe.Add(a, uint32(p)))
	bb = *(*int32)(unsafe.Add(a, uint32(eF+a0<<2)))
	dp = 0
	dq = 16
	bc = int32(uint32(bb) >> (uint(dq) % 32))
	if bc != 0 {
		goto cb
	}
	dr = dp
cc:
	if bc != 0 {
		goto cd
	}
	bd = bb
ce:
	be = int32(uint32(bd) >> 8)
	if be != 0 {
		goto cf
	}
	ds = 0
cg:
	if be != 0 {
		goto ch
	}
	bf = bd
ci:
	bg = int32(uint32(bf) >> 4)
	if bg != 0 {
		goto cj
	}
	dt = 0
ck:
	if bg != 0 {
		goto cl
	}
	bh = bf
cm:
	bi = int32(uint32(bh) >> 2)
	if bi != 0 {
		goto cn
	}
	du = 0
co:
	if bi != 0 {
		goto cp
	}
	dv = bh
cq:
	bj = a0<<5 | base.B2i32(bb != dp) | dr | ds | dt | du + base.B2i32(1 < uint32(dv))
o:
	dw = base.I32_div_s(bj+7, int32(8))
	if dw < 0 {
		goto cr
	}
	eG = Fn14352(m, c, l0, dw, 0, 1)
	a = m.M
	dx = eG
cs:
	b = d
	e = c
	f = dx
	goto b
a4:
	if c != 0 {
		goto ct
	}
	cN = 1
cu:
	v = cN
	goto f
ct:
	cN = -1
	goto cu
a5:
	t = -1
	goto a6
c:
	v = u
	goto f
a7:
	cP = 1
	goto a8
m:
	u = cP
	goto c
a9:
	v = 0
	goto f
bb:
	cW = c
	goto bc
bd:
	if c != 0 {
		goto cv
	}
	cX = base.B2i32(g != 0)
cw:
	y = cX
	goto g
cv:
	cX = -1
	goto cw
be:
	w = -1
	goto bf
d:
	y = x
	goto g
bg:
	cZ = 1
	goto bh
n:
	x = cZ
	goto d
bi:
	y = 0
	goto g
b9:
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 0 < c7 {
		goto cx
	}
	dn = aY
cy:
	if aZ != 0 {
		goto cz
	}
	do = 0
cA:
	bj = do
	goto o
cx:
	eE = *(*int32)(unsafe.Add(a, uint32(p)))
	a1 = eE
	z = a0
	c8 = aY
	c9 = c7
	da = aY
cB:
	if z != 0 {
		goto cC
	}
	a2 = -1
cD:
	db = 0
	dc = 16
	a3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a4 = int32(uint32(a3) >> (uint(dc) % 32))
	if a4 != 0 {
		goto cE
	}
	dd = db
cF:
	de = 0
	if a4 != 0 {
		goto cG
	}
	a5 = a3
cH:
	a6 = int32(uint32(a5) >> 8)
	if a6 != 0 {
		goto cI
	}
	df = de
cJ:
	if a6 != 0 {
		goto cK
	}
	a7 = a5
cL:
	a8 = int32(uint32(a7) >> 4)
	if a8 != 0 {
		goto cM
	}
	dg = 0
cN:
	if a8 != 0 {
		goto cO
	}
	a9 = a7
cP:
	ba = int32(uint32(a9) >> 2)
	if ba != 0 {
		goto cQ
	}
	dh = 0
cR:
	if ba != 0 {
		goto cS
	}
	di = a9
cT:
	if z != 0 {
		goto cU
	}
	dj = dd | base.B2i32(a3 != de) | df | dg | dh + base.B2i32(1 < uint32(di))
cV:
	dk = (a2^-1)&32 + c8 + dj
	dl = 1
	dm = c9 - dl
	if dm != 0 {
		a1 = a1 + 4
		z = z - dl
		c8 = dk
		c9 = dm
		da = a2
		goto cB
	}
	dn = dk
	goto cy
cC:
	a2 = da
	goto cD
cE:
	dd = dc
	goto cF
cG:
	a5 = a4
	goto cH
cI:
	df = 8
	goto cJ
cK:
	a7 = a6
	goto cL
cM:
	dg = 4
	goto cN
cO:
	a9 = a8
	goto cP
cQ:
	dh = 2
	goto cR
cS:
	di = ba
	goto cT
cU:
	dj = db
	goto cV
cz:
	do = dn
	goto cA
ca:
	bj = 0
	goto o
cb:
	dr = dq
	goto cc
cd:
	bd = bc
	goto ce
cf:
	ds = 8
	goto cg
ch:
	bf = be
	goto ci
cj:
	dt = 4
	goto ck
cl:
	bh = bg
	goto cm
cn:
	du = 2
	goto co
cp:
	dv = bi
	goto cq
cr:
	dx = -1
	goto cs
ae:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dz != 0 {
		goto cW
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dA = eI - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dA
	bk = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = *(*int32)(unsafe.Add(a, uint32(eJ+dA<<2)))
	if uint32(bk) <= uint32(A) {
		goto p
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = bk - A
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dB - B
	bl = 1
	bm = (dB - bl) & 15
	if B&bl == 0 {
		bn = B
		bo = bm
		goto q
	}
	dC = 1
	dD = B - dC
	if bm != 0 {
		bn = dD
		bo = bm - dC
		goto q
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eL
	bn = dD
	bo = 15
q:
	if bk == A+bl {
		goto p
	}
	bp = bo
	dE = bn
cX:
	if bp == 0 {
		goto cY
	}
	bq = bp - 1
cZ:
	if bq != 0 {
		goto c0
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eP
	dF = 15
c1:
	dG = dE - 2
	if dG != 0 {
		bp = dF
		dE = dG
		goto cX
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	goto k
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dz - 1
	goto k
cY:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eN
	bq = 15
	goto cZ
c0:
	dF = bq - 1
	goto c1
}
func Fn16197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, C, D, E, F, l, n, G, H, o, I, p, q, J, K int32
	var L, r, s, N, O, t, P, u, v, Q, R, S, w, x, T, U int32
	var y, V, W, X, Y, Z, aa, z, ab, h, ac, f, ad, ae, af, ag int32
	var ah, ai, aj, i, ak, al, g, A, c, d, am, j, e, an, ao, B int32
	var ap, aq, ar, as, at int32
	k = 0
	switch l0 - 10 {
	case 0:
		goto i
	case 1, 3:
		goto j
	case 2:
		goto f
	default:
	}
g:
	return 1
j:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	as = Fn16205(m, aq, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if 0 < as {
		goto g
	}
	return 0
f:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	B = Fn16202(m, an, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = B
	if B != 0 {
		goto g
	}
	return 0
i:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = Fn16077(m, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	switch D - 21 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	default:
		j = k
	}
h:
	e = j
b:
	if 0 < e {
		goto f
	}
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = d + 8
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = am | 16
	j = 1
	goto h
c:
	if c == 0 {
		j = k
		goto h
	}
	d = c
	goto d
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if w != 0 {
		goto o
	}
p:
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8987398, 755, 8700175)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = 0
	Fn14961(m, 33, 122, y, y)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = 0
	goto b
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if r != 0 {
		goto q
	}
r:
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8987398, 743, 8700175)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 33, 122, t, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = 0
	goto b
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if l != 0 {
		goto s
	}
t:
	Fn14959(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn14960(m, 8987398, 731, 8700175)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 33, 122, o, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = 0
	goto b
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = F
	goto c
a:
	return 0
u:
	p = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if p != 0 {
		d = p
		goto d
	}
	q = Fn14086(m, 4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = q
	c = q
	goto c
s:
	n = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if n != 0 {
		goto u
	}
	goto t
v:
	u = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if u != 0 {
		d = u
		goto d
	}
	v = Fn14086(m, 4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = v
	c = v
	goto c
q:
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s != 0 {
		goto v
	}
	goto r
w:
	W = *(*int32)(unsafe.Add(a, uint32(x)+16))
	X = Fn16077(m, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 21 {
		goto x
	}
	h = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ae = Fn16077(m, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 21 {
		goto y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ai = Fn16077(m, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if uint32(ai-21) < 6 {
		g = h
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if i == 0 {
		g = h
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if ak != 4 {
		g = h
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = al
e:
	A = g
z:
	c = A
	goto c
o:
	x = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if x != 0 {
		goto w
	}
	goto p
x:
	Fn14959(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn14960(m, 8987398, 760, 8700175)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	z = 0
	Fn14961(m, 33, 112, z, z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = 0
	goto b
y:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+20))
	A = ag
	goto z
}
func Fn16359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, ap, b, D, q, E, aq, F, G, g, H, r, I, ar, J, K int32
	var d, L, s, N, as, O, P, c, Q, t, R, at, S, T, e, U int32
	var u, V, au, W, X, h, av, aw, i, ax, Y, ay, Z, az, aa, aA int32
	var aB, aC, ab, j, v, aD, w, aE, ac, ad, aF, ae, x, aG, af, aH int32
	var aI, aJ, ag, k, aK, aL, aM, ah, y, ai, z, A, aN, aj, aO, aP int32
	var aQ, ak, l, aR, aS, aT, al, B, am, aU, aV, aW, an, C, n, o int32
	var p, aX, aY, ao int32
	var aZ, a0 int64
	f = 0
	ap = m.G0
	b = ap - 16
	m.G0 = b
	if l0 == f {
		goto b
	}
	if l2 == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if D == 0 {
		goto e
	}
	q = l2
	E = D
o:
	aq = Fn27948(m, 8549431, E)
	a = m.M
	if aq == 0 {
		goto p
	}
	F = q + 20
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G != 0 {
		q = F
		E = G
		goto o
	}
e:
	g = 0
q:
	if l2 == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if H == 0 {
		goto f
	}
	r = l2
	I = H
r:
	ar = Fn27948(m, 8445505, I)
	a = m.M
	if ar == 0 {
		goto s
	}
	J = r + 20
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K != 0 {
		r = J
		I = K
		goto r
	}
f:
	d = 0
t:
	if l2 == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if L == 0 {
		goto g
	}
	s = l2
	N = L
u:
	as = Fn27948(m, 8770321, N)
	a = m.M
	if as == 0 {
		goto v
	}
	O = s + 20
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P != 0 {
		s = O
		N = P
		goto u
	}
g:
	c = 0
w:
	if l2 == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Q == 0 {
		goto h
	}
	t = l2
	R = Q
x:
	at = Fn27948(m, 8445217, R)
	a = m.M
	if at == 0 {
		goto y
	}
	S = t + 20
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T != 0 {
		t = S
		R = T
		goto x
	}
h:
	e = 0
z:
	if l2 == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	if U == 0 {
		goto i
	}
	u = l2
	V = U
A:
	au = Fn27948(m, 8685762, V)
	a = m.M
	if au == 0 {
		goto B
	}
	W = u + 20
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X != 0 {
		u = W
		V = X
		goto A
	}
i:
	h = 0
C:
	if g == 0 {
		i = f
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if av != 4 {
		i = f
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	i = aw
j:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ax == 0 {
		goto D
	}
E:
	if c != 0 {
		goto F
	}
G:
	x = 0
	if d != 0 {
		goto H
	}
	z = x
I:
	if e == 0 {
		am = f
		goto k
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aN == 4 {
		goto J
	}
	aO = Fn15932(m, c, b+12)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		B = A
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ak = aQ
K:
	l = Fn15034(m, l3, ak, i)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if l == 0 {
		B = A
		goto l
	}
	aS = Fn16430(m, l)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if l0 == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aS
	al = 1
M:
	if al != 0 {
		am = l
		goto k
	}
	B = l
l:
	n = B
	o = 0
	p = z
c:
	Fn15012(m, p)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn15012(m, n)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ao = o
N:
	m.G0 = b + 16
	return ao
b:
	ao = 0
	goto N
p:
	g = q
	goto q
s:
	d = r
	goto t
v:
	c = s
	goto w
y:
	e = t
	goto z
B:
	h = u
	goto C
D:
	if d != 0 {
		goto d
	}
	if c != 0 {
		goto d
	}
	if e != 0 {
		goto d
	}
	if h == 0 {
		Y = 0
		n = Y
		o = 1
		p = Y
		goto c
	}
d:
	if l0 == 0 {
		goto O
	}
	ay = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ay
	aZ = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	Z = 1
P:
	if Z == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto E
O:
	Z = 0
	goto P
F:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if az == 4 {
		goto Q
	}
	aA = Fn15932(m, c, b+12)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = aC
R:
	j = ab
	v = 9201365
S:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	w = Fn15801(m, aD)
	a = m.M
	aE = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	ac = Fn15801(m, aE)
	a = m.M
	if w != ac {
		ae = ac
		goto T
	}
	ad = 1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aF != 0 {
		j = j + ad
		v = v + ad
		goto S
	}
	ae = w
T:
	if w-ae != 0 {
		goto b
	}
	goto G
Q:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	ab = aa
	goto R
a:
	return 0
H:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aG == 4 {
		goto U
	}
	aH = Fn15932(m, c, b+12)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		y = x
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = aJ
V:
	k = Fn15034(m, l3, ag, i)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if k == 0 {
		y = x
		goto m
	}
	aL = Fn16430(m, k)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if l0 == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aL
	ah = 1
X:
	if ah != 0 {
		goto Y
	}
	y = k
m:
	ai = 0
	n = ai
	o = ai
	p = y
	goto c
Y:
	z = k
	goto I
U:
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	ag = af
	goto V
W:
	ah = 0
	goto X
k:
	if h == 0 {
		C = 1
		goto n
	}
	aU = Fn15907(m, h, b+12)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		C = 0
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l0 == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aW
	an = 1
aa:
	C = base.B2i32(an != 0)
n:
	n = am
	o = C
	p = z
	goto c
J:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	ak = aj
	goto K
L:
	al = 0
	goto M
Z:
	an = 0
	goto aa
}
func Fn16694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, u, G, H, I, v, d, J, K, L, k, w, N, O int32
	var l, P, Q, R, n, S, x, e, y, f, o, T, U, p, V, W int32
	var X, Y, Z, aa, z, c, ab, ac, g, ad, ae, af, h, ag, ah, q int32
	var ai, r, aj, A, i, B, j, s, ak, al, t, am, an, ao, ap, aq int32
	var ar, as, C, at, D int32
	_, _, _, _, _, _, _, _ = G, N, Q, W, ab, ag, an, ar
	E = m.G0
	b = E - 80
	m.G0 = b
	if l0 == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = F
h:
	if 0 < u {
		goto i
	}
j:
	if l0 == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = I
l:
	if v <= 0 {
		goto c
	}
	d = 0
	if l0 == d {
		k = d
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J <= d {
		k = d
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K+0)))
	k = L
d:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9355702
	w = l2 + 2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	N = Fn14268(m, l1, 8558177, b+48)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if P != 7 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	S = *(*int32)(unsafe.Add(a, uint32(n)+8))
	x = 4
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	if x <= e {
		goto n
	}
	y = e
o:
	if 16 <= e {
		goto p
	}
	f = y
q:
	o = Fn16807(m, S, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)+8))
	p = Fn16807(m, U+f, e-f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
	if p == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	W = Fn14268(m, l1, 8561855, b+32)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	Fn15841(m, o, 8977097, 247)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn15841(m, p, 8977097, 248)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
r:
	if l0 == 0 {
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = aa
t:
	if z < 2 {
		goto c
	}
	c = 1
u:
	ab = Fn14245(m, l1, 9355080)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = 0
	if l0 == g {
		h = g
		goto b
	}
	if c < 0 {
		h = g
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ad <= c {
		h = g
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae+c<<2)))
	h = af
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	ag = Fn14268(m, l1, 8558177, b+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if ai == 7 {
		goto v
	}
	ar = Fn16751(m, l1, q)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
w:
	C = c + 1
	if l0 == 0 {
		goto x
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = at
y:
	if C < D {
		c = C
		goto u
	}
c:
	m.G0 = b + 80
	return
g:
	u = -1
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	G = Fn14268(m, l1, 9337070, b - -64)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto j
	}
a:
	return
k:
	v = -1
	goto l
m:
	Q = Fn16751(m, l1, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto r
n:
	y = x
	goto o
p:
	f = 16
	goto q
s:
	z = -1
	goto t
v:
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	A = 4
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	if A <= i {
		goto z
	}
	B = i
A:
	if 16 <= i {
		goto B
	}
	j = B
C:
	s = Fn16807(m, aj, j)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)+8))
	t = Fn16807(m, al+j, i-j)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	if t == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	an = Fn14268(m, l1, 8561855, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
f:
	Fn15841(m, s, 8977097, 247)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn15841(m, t, 8977097, 248)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto w
z:
	B = A
	goto A
B:
	j = 16
	goto C
x:
	D = -1
	goto y
}
func Fn16939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var j, an, d, E, ao, ap, F, h, r, i, s, t, w, aq, ar, as int32
	var k, at, x, au, G, H, I, av, b, J, aw, ax, K, ay, az, A int32
	var aA, l, L, aB, aC, N, y, u, aD, aE, aF, aG, c, e, n, o int32
	var O, aH, P, Q, R, aI, aJ, aK, aL, S, aM, aN, aO, aP, aQ, aR int32
	var T, v, z, aS, aT, aU, f, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, U, V, a5, W, B, a6, X, Y, Z, aa, C, ab, a7, ac, D int32
	var a8, ad, ae, af, ag, ah, a9, ba, bb, ai, bc, aj, g, ak int32
	var bd, p, be, q, bf, bg, al, am, bh int64
	_, _ = bd, be
	j = 0
	an = m.G0
	d = an - 16
	m.G0 = d
	E = *(*int32)(unsafe.Add(a, uint32(l4)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	if l6 == j {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l6)))
	F = ap
m:
	if F <= 0 {
		g = E
		goto b
	}
	h = j
	r = j
	i = E
	s = j
	t = j
n:
	w = 0
	if l6 == w {
		k = w
		goto f
	}
	if r < 0 {
		k = w
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l6)))
	if aq <= r {
		k = w
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar+r<<2)))
	k = as
f:
	at = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = at
	x = Fn16938(m, l0, d+8, d+12, k, ao)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	if x < i {
		c = h
		e = i
		n = s
		o = t
		goto d
	}
	if x == 0 {
		c = h
		e = i
		n = s
		o = t
		goto d
	}
	if i != x {
		goto g
	}
	if h == 0 {
		goto g
	}
	G = d + 4
	H = *(*int32)(unsafe.Add(a, uint32(h)+16))
	I = *(*int32)(unsafe.Add(a, uint32(k)+16))
	av = m.G0
	b = av - 112
	m.G0 = b
	if H == 0 {
		goto o
	}
	ax = Fn14522(m, b+56, H)
	a = m.M
	if ax != 0 {
		goto j
	}
	u = 0
e:
	m.G0 = b + 112
	if u == 0 {
		c = h
		e = i
		n = s
		o = t
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 0 < aD {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if aE <= 0 {
		c = h
		e = i
		n = s
		o = t
		goto d
	}
g:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = k
	e = x
	n = aF
	o = aG
d:
	O = r + 1
	if l6 == 0 {
		goto p
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l6)))
	P = aH
q:
	if O < P {
		h = c
		r = O
		i = e
		s = n
		t = o
		goto n
	}
	if c == 0 {
		g = e
		goto b
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = R + 1
	if base.B2i32(Q < R) == 0 {
		ak = Q
		goto r
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn16973(m, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = e
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	*(*int32)(unsafe.Add(a, uint32(l5))) = n
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn16973(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = S
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+21)))
	if aN&32 == S {
		g = e
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+132))
	if (aO|aQ)&4096 == 0 {
		g = e
		goto b
	}
	if l6 == 0 {
		goto s
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l6)))
	T = aR
t:
	if 0 < T {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	g = e
b:
	ak = base.B2i32(447 < g)
r:
	m.G0 = d + 16
	return ak
l:
	F = -1
	goto m
c:
	return 0
j:
	if I == 0 {
		goto w
	}
	az = Fn14522(m, b+8, I)
	a = m.M
	if az != 0 {
		goto k
	}
	u = 0
	goto e
o:
	J = b + 8
	bd = Fn27709(m, J)
	a = m.M
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	aw = Fn14515(m, J, b+56)
	a = m.M
	if aw != 0 {
		goto j
	}
	u = 0
	goto e
k:
	A = 0
	aA = m.G0
	l = aA - 16
	m.G0 = l
	L = 8
	aB = Fn14513(m, b+L, l+L)
	a = m.M
	if aB == A {
		y = A
		goto h
	}
	aC = Fn14513(m, b+56, l)
	a = m.M
	if aC == 0 {
		y = A
		goto h
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(l)))
	al = bf - bg
	am = base.I64_div_s(al, int64(86400))
	if d != 0 {
		goto x
	}
y:
	N = 1
	if G == 0 {
		y = N
		goto h
	}
	*(*uint32)(unsafe.Add(a, uint32(G))) = uint32(am)
	y = N
h:
	m.G0 = l + 16
	u = y
	goto e
w:
	K = b + 104
	be = Fn27709(m, K)
	a = m.M
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	ay = Fn14515(m, K, b+8)
	a = m.M
	if ay != 0 {
		goto k
	}
	u = 0
	goto e
x:
	bh = al - am*86400
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(bh)
	goto y
p:
	P = -1
	goto q
s:
	T = -1
	goto t
u:
	v = 0
z:
	z = 0
	if l6 == z {
		f = z
		goto i
	}
	if v < 0 {
		f = z
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l6)))
	if aS <= v {
		f = z
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+v<<2)))
	f = aU
i:
	aV = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if aV == 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if aW == 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aZ = Fn16823(m, aX, aY)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto c
	}
	if aZ != 0 {
		goto a
	}
	a1 = Fn16919(m, f, c, 90)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto c
	}
	if a1 == 0 {
		goto a
	}
	a3 = Fn16919(m, f, c, 770)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto c
	}
	if a3 == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+96))
	V = *(*int32)(unsafe.Add(a, uint32(c)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	W = 256
	B = a5 & W
	a6 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if B != a6&W {
		goto A
	}
	Y = Fn14088(m, U, V)
	a = m.M
	if B != 0 {
		goto B
	}
	Z = Y
C:
	aa = Z
D:
	if 0 < aa {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if C == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+92))
	a7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ac = 256
	D = a7 & ac
	a8 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if D != a8&ac {
		goto E
	}
	ae = Fn14088(m, C, ab)
	a = m.M
	if D != 0 {
		goto F
	}
	af = ae
G:
	ag = af
H:
	if ag <= 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+68))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = ah + 1
	if base.B2i32(0 < ah) == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	a9 = Fn16916(m, l0, f, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	if a9 == 0 {
		g = e
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bb | 2
	g = e
	goto b
a:
	ai = v + 1
	if l6 == 0 {
		goto J
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l6)))
	aj = bc
K:
	if ai < aj {
		v = ai
		goto z
	}
	goto v
A:
	if B != 0 {
		goto L
	}
	X = 1
M:
	aa = X
	goto D
L:
	X = -1
	goto M
B:
	Z = 0 - Y
	goto C
E:
	if D != 0 {
		goto N
	}
	ad = 1
O:
	ag = ad
	goto H
N:
	ad = -1
	goto O
F:
	af = 0 - ae
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	g = e
	goto b
J:
	aj = -1
	goto K
}
func Fn17224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, G, b, H, I, J, K, L, N, j, s, k, t, d, O, l int32
	var h, u, v, w, f, P, Q, R, S, T, x, U, V, W, n, X int32
	var y, Y, Z, aa, ab, o, ac, z, A, p, i, e, B, ad, ae, q int32
	var af, ag, ah, ai, aj, ak, r, al, am, an, C, ao, D, E, ap, aq int32
	var ar, F, c int32
	g = 0
	G = m.G0
	b = G - 16
	m.G0 = b
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+780)))
	if H&1 == g {
		c = g
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+776))
	switch I {
	case 0, 3:
		c = g
		goto b
	case 1:
		goto d
	default:
	}
e:
	if l5 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	if l1 != 0 {
		goto g
	}
	j = 10965
h:
	if l1 != 0 {
		goto i
	}
	s = 828
j:
	k = l0 + s
	if l1 != 0 {
		goto k
	}
	t = 792
l:
	d = l0 + t
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if O == 0 {
		goto m
	}
	l = b + 12
	h = b + 8
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = 16 - v
	if uint32(u) < uint32(w) {
		goto n
	}
	f = w
o:
	if f != 0 {
		goto p
	}
q:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Q - f
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = R + f
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = S + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	x = T & -16
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U != 16 {
		p = l1
		i = 0
		e = x
		goto c
	}
	if uint32(l3) <= 15 {
		goto r
	}
	y = 16
	Y = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, k, l1, y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto s
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if l1 != 0 {
		goto t
	}
	A = z
u:
	p = A
	i = y
	e = x
c:
	if e != 0 {
		goto v
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = ao
	E = i
w:
	if D != 0 {
		goto x
	}
	F = 1
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	c = F
b:
	m.G0 = b + 16
	return c
d:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	L = Fn17215(m, l0+624, l0+32, J, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 1 {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+776)) = 2
	goto e
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	c = 1
	goto b
g:
	j = 10964
	goto h
i:
	s = 812
	goto j
k:
	t = 788
	goto l
m:
	p = l1
	i = 0
	e = l5 & -16
	goto c
n:
	f = u
	goto o
p:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	base.MemoryCopy(m, k+v, P, f)
	goto q
r:
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14960(m, 8987504, 174, 8716676)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 57, 106, n, n)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = n
	goto b
s:
	Fn14959(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn14960(m, 8987504, 178, 8716676)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 57, 102, o, o)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	c = o
	goto b
t:
	A = l1 + 16
	goto u
v:
	B = i + e
	if uint32(l3) < uint32(B) {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, ag, p, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto A
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am + e
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = an - e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	D = C
	E = B
	goto w
z:
	Fn14959(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn14960(m, 8987504, 189, 8716676)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 57, 106, q, q)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	c = q
	goto b
A:
	Fn14959(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn14960(m, 8987504, 193, 8716676)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 57, 102, r, r)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = r
	goto b
x:
	ap = Fn19828(m, k, d, 16, b+12, b+8)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
		F = base.B2i32(ar == 0)
		goto y
	}
	c = 0
	goto b
}
func Fn17272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, s, t, u, v, h, w, x, y, i, z, c, A, B, j, C int32
	var D, E, k, F, l, n, G, H, I, o, J, K, L, p, N, O int32
	var P, e, Q, R, S, q, T, U, V, r, W, f, g, b, X int32
	d = 0
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < d {
		goto h
	}
	if l5 == 0 {
		goto i
	}
	if uint32(l3) < uint32(l5) {
		goto j
	}
	if l4 == 0 {
		g = d
		goto c
	}
	if l5 < 0 {
		goto k
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if c&2 == 0 {
		goto l
	}
	if l5&7 == 0 {
		goto e
	}
	if c&1 != 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8978565, 192, 8716439)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 57, 230, k, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	b = 0
b:
	X = m.G0
	m.G0 = X + 32
	return b
h:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = g
	goto b
f:
	g = 1
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto f
j:
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8978565, 266, 8607068)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 57, 106, h, h)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		b = 0
		goto b
	}
a:
	return 0
k:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8978565, 180, 8716439)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 230, i, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = 0
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	goto f
m:
	f = l5 - 8
	goto d
g:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if G != 0 {
		goto n
	}
	if c&8 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	e = m.T0[P].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0+128, (l0+32)&(c<<29>>31), l1, l4, l5, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if e == 0 {
		goto p
	}
	if 0 <= e {
		f = e
		goto d
	}
	Fn14959(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn14960(m, 8978565, 234, 8716439)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 57, 217, r, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	b = 0
	goto b
e:
	if l1 != 0 {
		goto g
	}
	if c&1 != 0 {
		goto q
	}
	l = l5
r:
	n = l + 8
	if n <= 0 {
		g = d
		goto c
	}
	f = n
	goto d
s:
	if l1 == 0 {
		goto m
	}
	goto g
l:
	if base.B2i32(l5&7 == 0)&base.B2i32(16 <= uint32(l5)) != 0 {
		goto s
	}
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8978565, 186, 8716439)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 230, j, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = 0
	goto b
q:
	l = (l5 + 7) & -8
	goto r
n:
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8978565, 218, 8716439)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 57, 240, o, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	b = 0
	goto b
o:
	Fn14959(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn14960(m, 8978565, 222, 8716439)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 57, 114, p, p)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	b = 0
	goto b
p:
	Fn14959(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn14960(m, 8978565, 230, 8716439)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 57, 102, q, q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	b = 0
	goto b
}
func Fn18051(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, D, y, z, c, V, q, b, W, E, e, X, F, f, Y, A int32
	var s, B, G, Z, g, aa, ab, r, ac, H, t, ad, ae, af, ag, u int32
	var v, I, w, ah, ai, aj, ak, J, al, x, am, an, C, K, L, N int32
	var O, P, Q, R, S, T, h, i, j, k, l, n, o, p, ao, ap int32
	var U, aq, ar, as, at, au, av, aw, ax int32
	d = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = 524298
	z = 431
	c = Fn15254(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	K = z
	L = y
	N = d
g:
	O = d
	P = 0
	Q = K
	R = L
	S = N
h:
	T = 0
	h = T
	i = T
	j = O
	k = P
	l = Q
	n = R
	o = S
	p = d
b:
	Fn14959(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn14960(m, 8976176, l, 8615788)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	U = 0
	Fn14961(m, 9, n, U, U)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn15255(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn14339(m, o)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn14339(m, j)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn14339(m, k)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn14339(m, i)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn14339(m, h)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn14316(m, p)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		return 0
	}
a:
	return 0
f:
	q = int32(uint32(l1+7) >> 3)
	b = Fn14354(m, D, q, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	E = D + q
	e = Fn14354(m, E, 20, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	F = E + 20
	f = Fn14354(m, F, q, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if f == 0 {
		goto i
	}
	s = F + q
	if l2 != 0 {
		goto j
	}
	g = Fn14354(m, s, 20, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if g == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ab | 4
	r = Fn14340(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if r != 0 {
		goto l
	}
	H = g
m:
	h = H
	i = 0
	j = e
	k = f
	l = 434
	n = 524291
	o = b
	p = d
	goto b
d:
	K = 434
	L = 524291
	N = b
	goto g
i:
	A = 0
	h = A
	i = A
	j = e
	k = A
	l = 434
	n = 524291
	o = b
	p = d
	goto b
e:
	w = 0
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b|ah == w {
		x = w
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e|ai == 0 {
		x = w
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f|aj == 0 {
		x = w
		goto c
	}
	Fn15691(m, c+8, b, e, f)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	J = 1
	al = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = al + J
	x = J
c:
	if x == 0 {
		goto n
	}
	am = Fn15258(m, c, v, u)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	return c
l:
	t = Fn14313(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if t == 0 {
		goto p
	}
	ae = Fn14330(m, r, f, g, b, t)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto q
	}
	Fn14316(m, t)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	u = g
	v = r
	I = s + 20
	goto e
j:
	B = 0
	G = Fn14354(m, s, q, B)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if G == 0 {
		H = B
		goto m
	}
	u = B
	v = G
	I = s + q
	goto e
k:
	O = e
	P = f
	Q = 434
	R = 524291
	S = b
	goto h
p:
	h = g
	i = r
	j = e
	k = f
	l = 434
	n = 524291
	o = b
	p = d
	goto b
q:
	h = g
	i = r
	j = e
	k = f
	l = 434
	n = 524291
	o = b
	p = t
	goto b
n:
	h = u
	i = v
	j = e
	k = f
	l = z
	n = y
	o = b
	p = d
	goto b
o:
	C = 0
	h = u
	i = v
	j = C
	k = C
	l = z
	n = y
	o = C
	p = d
	goto b
}
func Fn18582(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, K, w, D, c, e, d, f, g, h, n, o, p, q, L, N int32
	var O, P, E, F, Q, A, R, x, S, T, U, r, s, t, u, i int32
	var j, k, l, G, H, y, z, B, C, I, V, J, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, v int32
	b = 0
	K = m.G0
	w = K - 16
	m.G0 = w
	if l0 == b {
		v = b
		goto c
	}
	if l1 == 0 {
		y = b
		z = b
		B = b
		C = b
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if D == 0 {
		y = b
		z = b
		B = b
		C = b
		goto f
	}
	c = l1
	e = b
	d = D
	f = b
	g = b
	h = b
	n = b
	o = b
	p = b
	q = b
i:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch L - 99 {
	case 0:
		goto j
	default:
		r = e
		s = f
		t = g
		u = h
		i = n
		j = o
		k = p
		l = q
	case 8:
		goto k
	case 13:
		goto l
	}
b:
	G = c + 20
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H != 0 {
		c = G
		e = r
		d = H
		f = s
		g = t
		h = u
		n = i
		o = j
		p = k
		q = l
		goto i
	}
	y = i
	z = j
	B = k
	C = l
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I == 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = V
n:
	W = Fn17070(m, l0+4, B, C, J)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		v = b
		goto c
	}
	if z != 0 {
		goto o
	}
p:
	if y != 0 {
		goto q
	}
g:
	v = 1
c:
	m.G0 = w + 16
	return v
d:
	Fn14959(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn14960(m, 8966718, x, 8611927)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	Fn14961(m, 57, 252, 8908320, w)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	v = b
	goto c
r:
	if h == 0 {
		r = e
		s = f
		t = g
		u = c
		i = n
		j = o
		k = p
		l = c
		goto b
	}
	x = 86
	goto d
e:
	r = e
	s = f
	t = g
	u = h
	i = n
	j = o
	k = p
	l = q
	goto b
l:
	R = Fn27948(m, 8549525, d+1)
	a = m.M
	if R == 0 {
		goto r
	}
	goto e
k:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if E != 101 {
		goto s
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if F != 121 {
		goto t
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	A = Q
h:
	if A != 0 {
		goto e
	}
	if g == 0 {
		r = e
		s = f
		t = c
		u = h
		i = n
		j = c
		k = p
		l = q
		goto b
	}
	x = 75
	goto d
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch N - 105 {
	case 0:
		goto u
	default:
		r = e
		s = f
		t = g
		u = h
		i = n
		j = o
		k = p
		l = q
		goto b
	case 6:
	}
	P = Fn27948(m, 8470433, d+2)
	a = m.M
	if P != 0 {
		goto e
	}
	if f == 0 {
		r = e
		s = c
		t = g
		u = h
		i = c
		j = o
		k = p
		l = q
		goto b
	}
	x = 63
	goto d
u:
	O = Fn27948(m, 8607508, d+2)
	a = m.M
	if O != 0 {
		goto e
	}
	if e == 0 {
		r = c
		s = f
		t = g
		u = h
		i = n
		j = o
		k = c
		l = q
		goto b
	}
	x = 52
	goto d
s:
	A = 101 - E
	goto h
t:
	A = 121 - F
	goto h
a:
	return 0
m:
	J = 0
	goto n
o:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15843(m, Y, Z, 8984290, 99)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	ab = Fn15926(m, z, l0+12, 0, l0+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		v = b
		goto c
	}
	goto p
q:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15843(m, ad, ae, 8984290, 99)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	ag = Fn15926(m, y, l0+20, 0, l0+24)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		v = b
		goto c
	}
	goto g
	goto g
}
func Fn18846(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, I, s, z, c, h, l, i, j, k, n, o, J, K, L, N int32
	var u, O, P, Q, b, p, q, r, d, e, A, B, R, C, S, T int32
	var t, v, U, w, V, D, E, W, F, X, Y, x, Z, G, aa, ab int32
	var ac, ad, H, ae, af, ag, ah, ai, y, aj, ak, g int32
	f = 0
	I = m.G0
	s = I - 16
	m.G0 = s
	if l0 == f {
		goto k
	}
	if l1 == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
		goto b
	}
	c = l1
	h = z
	l = f
	i = f
	j = f
	k = f
	n = f
	o = f
l:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch J - 100 {
	case 0:
		goto m
	default:
		b = l
		p = i
		q = j
		r = k
		d = n
		e = o
	case 3:
		goto n
	case 12:
		goto o
	}
d:
	A = c + 20
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != 0 {
		c = A
		h = B
		l = b
		i = p
		j = q
		k = r
		n = d
		o = e
		goto l
	}
	if d == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch R {
	case 0:
		C = 9158971
		goto h
	case 1:
		goto p
	default:
	}
i:
	Fn14959(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn14960(m, 8975800, 596, 8530737)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 57, 524550, x, x)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	g = x
c:
	m.G0 = s + 16
	return g
k:
	g = 0
	goto c
b:
	g = 1
	goto c
e:
	Fn14959(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn14960(m, 8964398, u, 8614202)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	Fn14961(m, 57, 252, 8908320, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = 0
	goto c
q:
	if k == 0 {
		b = l
		p = i
		q = j
		r = c
		d = n
		e = c
		goto d
	}
	u = 552
	goto e
f:
	b = l
	p = i
	q = j
	r = k
	d = n
	e = o
	goto d
o:
	N = Fn27948(m, 8549525, h+1)
	a = m.M
	if N == 0 {
		goto q
	}
	goto f
n:
	L = Fn27948(m, 8624469, h+1)
	a = m.M
	if L != 0 {
		goto f
	}
	if j == 0 {
		b = l
		p = i
		q = c
		r = k
		d = c
		e = o
		goto d
	}
	u = 541
	goto e
m:
	K = Fn27948(m, 8695094, h+1)
	a = m.M
	if K != 0 {
		goto f
	}
	if i == 0 {
		b = c
		p = c
		q = j
		r = k
		d = n
		e = o
		goto d
	}
	u = 530
	goto e
a:
	return 0
g:
	if e != 0 {
		goto r
	}
j:
	if b == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if af == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ag == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15841(m, ah, 8975800, 612)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y
	aj = Fn15926(m, b, l0+16, y, l0+20)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		g = y
		goto c
	}
	goto b
h:
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if S != 4 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = T
	v = C
s:
	U = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	w = Fn15801(m, U)
	a = m.M
	V = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	D = Fn15801(m, V)
	a = m.M
	if w != D {
		F = D
		goto t
	}
	E = 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if W != 0 {
		t = t + E
		v = v + E
		goto s
	}
	F = w
t:
	if w-F == 0 {
		goto g
	}
	goto i
p:
	C = 9162240
	goto h
r:
	G = 0
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aa != 4 {
		g = G
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15841(m, ab, 8975800, 604)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = Fn15852(m, ad, 8975800, 605)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	if H == 0 {
		g = G
		goto c
	}
	goto j
	goto j
}
func Fn19957(m *base.Module, l0 int32) int32 {
	a := m.M
	var an, b, l, n, o, i, N, O, p, q, r, P, f, s, Q, t int32
	var R, u, ao, v, w, c, x, ap, S, T, U, V, W, X, aq, g int32
	var y, Y, z, Z, A, ar, B, C, d, D, as, aa, ab, ac, ad, at int32
	var au, ae, af, j, E, F, h, G, ag, H, ah, I, av, J, K, e int32
	var L, aw, ai, aj, ak, al, ax, k, am int32
	an = m.G0
	b = an - 176
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 0 {
		goto b
	}
	ae = 0
	base.MemoryFill(m, b, ae, int32(128))
	af = ae
c:
	j = af
	E = 1
d:
	F = *(*int32)(unsafe.Add(a, uint32(b+E<<2)))
	if F == 0 {
		k = j
		goto a
	}
	if j == 0 {
		goto e
	}
	G = j
	H = b + 128
	I = F
	h = G
	ag = H
	ah = I
f:
	av = *(*int32)(unsafe.Add(a, uint32(h)+24))
	K = ag
	L = ah
	J = K
	e = L
g:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(av) < uint32(aw) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = e
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aj != 0 {
		K = e
		L = aj
		J = K
		e = L
		goto g
	}
	ak = h
	al = e
i:
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = ak
	ax = *(*int32)(unsafe.Add(a, uint32(b)+144))
	k = ax
a:
	am = E + 1
	if am != 32 {
		j = k
		E = am
		goto d
	}
	m.G0 = b + 176
	return k
b:
	n = l
j:
	o = *(*int32)(unsafe.Add(a, uint32(n)+40))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = o
	if o != 0 {
		n = o
		goto j
	}
	base.MemoryFill(m, b, int32(0), int32(128))
	i = l
k:
	N = *(*int32)(unsafe.Add(a, uint32(i)+16))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = O
	p = i
	q = O
l:
	r = b + q<<2
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	if P == 0 {
		goto m
	}
	s = P
	t = b + 128
	u = p
	f = s
	Q = t
	R = u
n:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+24))
	w = Q
	x = R
	v = w
	c = x
o:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(ao) < uint32(ap) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = c
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if T != 0 {
		w = c
		x = T
		v = w
		c = x
		goto o
	}
	U = f
	V = c
q:
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = U
	W = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	X = q + 1
	if X != 31 {
		p = W
		q = X
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	y = aq
	z = b + 128
	A = W
	g = y
	Y = z
	Z = A
r:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+24))
	C = Y
	D = Z
	B = C
	d = D
s:
	as = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(ar) < uint32(as) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = d
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ab != 0 {
		C = d
		D = ab
		B = C
		d = D
		goto s
	}
	ac = g
	ad = d
u:
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = ac
	at = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = at
v:
	if N != 0 {
		i = N
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	af = au
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(r))) = p
	goto v
p:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = f
	S = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if S != 0 {
		s = S
		t = f
		u = c
		f = s
		Q = t
		R = u
		goto n
	}
	U = c
	V = f
	goto q
t:
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = g
	aa = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aa != 0 {
		y = aa
		z = g
		A = d
		g = y
		Y = z
		Z = A
		goto r
	}
	ac = d
	ad = g
	goto u
e:
	k = F
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = h
	ai = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ai != 0 {
		G = ai
		H = h
		I = e
		h = G
		ag = H
		ah = I
		goto f
	}
	ak = e
	al = h
	goto i
}
func Fn20432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var C, g, h, D, E, q, F, d, G, H, b, I, r, J, s, K int32
	var e, l, t, c, L, u, n, N, i, j, k, v, w, O, x, y int32
	var z, P, o, Q, R, S, T, U, V, W, X, Y, Z, A, aa, B int32
	var ab, p, ac, f int32
	C = m.G0
	g = C - 16
	m.G0 = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 != 0 {
		goto d
	}
	if l6 == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l6)))
	if D != 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	if E == 0 {
		goto d
	}
	q = 9094450
i:
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	Fn19917(m, l0, 8567466, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
j:
	A = *(*int32)(unsafe.Add(a, uint32(l6)))
	if A != 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	if B == 0 {
		goto b
	}
	Fn19858(m, h, B)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	p = 0
	if l5 == p {
		f = p
		goto c
	}
	Fn20320(m, h, l5, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	f = p
c:
	m.G0 = g + 16
	return f
d:
	d = Fn20438(m, l0, l1, l2, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if d != 0 {
		goto l
	}
	if l6 == 0 {
		goto b
	}
	goto j
h:
	q = 9072494
	goto i
a:
	return 0
l:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	b = d + H*48 - 40
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if uint32(I) < 2 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r == 0 {
		goto f
	}
	if l3 != 0 {
		goto m
	}
n:
	s = l2
o:
	Fn20439(m, l0, r, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if e != 0 {
		goto p
	}
q:
	if l5 == 0 {
		goto e
	}
	Q = Fn20526(m, l0, b, l5, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto e
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+5)))
	if S&8 == 0 {
		goto e
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(b)+13)))
	U = T | 16384
	*(*uint16)(unsafe.Add(a, uint32(b)+13)) = uint16(U)
e:
	if l6 == 0 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	if V != 0 {
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	f = d
	goto c
m:
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	if J != 0 {
		s = l3
		goto o
	}
	goto n
p:
	l = 0
	t = *(*int32)(unsafe.Add(a, uint32(l4)))
	if t == l {
		o = l
		goto g
	}
	c = Fn19876(m, h, base.I64_extend_i32_u(e)+1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if c == 0 {
		o = l
		goto g
	}
	if e != 0 {
		goto t
	}
u:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(e+c))) = uint8(u)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	N = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[111]))))
	if N < u {
		goto v
	}
w:
	o = c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	goto q
t:
	base.MemoryCopy(m, c, t, e)
	goto u
v:
	if n == 91 {
		goto x
	}
	i = n
y:
	j = 1
	k = c
z:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j+c))))
	if i == v {
		goto A
	}
	x = j
	y = v
B:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(y)
	z = 1
	j = x + z
	k = k + z
	goto z
x:
	i = 93
	goto y
C:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(P)
	goto w
A:
	w = j + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c+w))))
	if i != O {
		goto C
	}
	x = w
	y = i
	goto B
r:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	f = d
	goto c
s:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(b)+13)))
	X = W | 2048
	*(*uint16)(unsafe.Add(a, uint32(b)+13)) = uint16(X)
	Y = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	f = d
	goto c
k:
	Fn19857(m, h, A)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var b, l, E, F, e, n, o, f, G, g, H, h, i, j, p, I int32
	var J, q, r, s, K, t, u, L, N, O, P, Q, R, S, k, d int32
	var v, w, c, T, U, x, y, V, W, z, X, Y, Z, A, aa, B int32
	var ab, ac, ad, C, ae, af, ag, D int32
	_ = ac
	if l1 != 0 {
		goto e
	}
f:
	return
e:
	b = l1
g:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if l != l2 {
		goto h
	}
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if l4 != F {
		goto a
	}
	if l3 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	if n <= 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o <= 0 {
		goto a
	}
	f = 0
j:
	G = *(*int32)(unsafe.Add(a, uint32(l3+f<<4)+12))
	g = 0
k:
	H = *(*int32)(unsafe.Add(a, uint32(e+4+g<<2)))
	h = H
	i = G
l:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if j == p {
		goto m
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[112]))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[112]))))
	if I != J {
		goto n
	}
o:
	q = 1
	h = h + q
	i = i + q
	goto l
a:
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if D != 0 {
		b = D
		goto g
	}
	goto f
h:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if E == 0 {
		goto a
	}
	if l2 != 130 {
		goto a
	}
	if l != 128 {
		goto a
	}
	goto i
b:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if K == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if af != 0 {
		goto a
	}
	Fn20771(m, l0, b, l5, l6)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	goto a
q:
	s = f + 1
	if s != n {
		f = s
		goto j
	}
	goto a
n:
	r = g + 1
	if r != o {
		g = r
		goto k
	}
	goto q
m:
	if j != 0 {
		goto o
	}
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u == 0 {
		goto r
	}
	k = t
	d = u
s:
	if k != 0 {
		goto t
	}
	v = l0
u:
	w = *(*int32)(unsafe.Add(a, uint32(v)+128))
	if w != 0 {
		goto v
	}
w:
	y = Fn20769(m, l0, b, l5, l7)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(W)+68)) = -1
	if y == 0 {
		goto a
	}
	z = y
x:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if X != 0 {
		goto y
	}
	A = 0
z:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	B = aa + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = B
	ab = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ac = Fn20477(m, d, 50, l6, l8, B, ab, -4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if C <= 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*uint16)(unsafe.Add(a, uint32(ae+C*20-18))) = uint16(A)
	goto a
r:
	if t != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+80)))
	if N&8 != 0 {
		goto d
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	P = O | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(P)
d:
	Q = Fn20048(m, l0)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		S = *(*int32)(unsafe.Add(a, uint32(l0)+120))
		k = S
		d = Q
		goto s
	}
c:
	return
t:
	v = k
	goto u
v:
	c = w
A:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == T {
		goto B
	}
C:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x != 0 {
		c = x
		goto A
	}
	goto w
B:
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if U == l7 {
		z = c
		goto x
	}
	goto C
y:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+33)))
	A = base.B2i32(Z&32 == 0)
	goto z
}
func Fn20627(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, Z, d, aa, c, t, u, e, i, v, w, x, ab, y, f, z int32
	var ac, ad, A, B, C, D, j, E, ae, af, k, F, G, H, l, I int32
	var J, n, K, ag, ah, L, N, O, P, Q, R, S, g, ai, aj, o int32
	var p, q, T, ak, al, U, V, r, h, W, X, am, Y, an, ao, b int32
	s = 0
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if Z != 1 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		goto f
	}
	aa = Fn27955(m, d)
	a = m.M
	c = aa & 1073741823
	if l2 != 0 {
		goto g
	}
	t = c
h:
	if d != 0 {
		goto i
	}
	u = 0
j:
	C = t
	D = u
k:
	if D == 0 {
		j = C
		goto b
	}
	return 0
e:
	return 0
a:
	return b
b:
	E = l2 + j
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ae != 95 {
		b = 0
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	k = *(*int32)(unsafe.Add(a, uint32(af)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if F == 0 {
		goto l
	}
	G = 0
	H = F
	l = k + 1
m:
	I = (G + H&223) * -1640531535
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if J != 0 {
		G = I
		H = J
		l = l + 1
		goto m
	}
	n = I
n:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if K != 0 {
		goto o
	}
	N = l0 + 392
	O = l0 + 396
p:
	P = 25702500
	Q = *(*int32)(unsafe.Add(a, uint32(N)))
	if Q == 0 {
		r = P
		goto c
	}
	R = O
	S = Q
q:
	g = *(*int32)(unsafe.Add(a, uint32(R)))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if n != ai {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	o = aj
	p = k
r:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if q == T {
		goto s
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[112]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[112]))))
	if ak != al {
		goto d
	}
t:
	U = 1
	o = o + U
	p = p + U
	goto r
g:
	if c == 0 {
		goto u
	}
	e = d
	i = l2
	v = c + 1
v:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if w != 0 {
		goto w
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[112]))))
	A = 0
	B = ad
x:
	C = c
	D = A - B&255
	goto k
f:
	if l2 == 0 {
		t = s
		goto h
	}
	b = s
	goto a
i:
	u = -1
	goto j
u:
	j = 0
	goto b
w:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[112]))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[112]))))
	if x != y {
		A = x
		B = y
		goto x
	}
	f = 1
	z = v - f
	if uint32(f) < uint32(z) {
		e = e + f
		i = i + f
		v = z
		goto v
	}
	j = c
	goto b
l:
	n = 0
	goto n
o:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	ah = base.I32_rem_u_s(n, ag)
	L = K + ah<<3
	N = L
	O = L + 4
	goto p
c:
	h = 0
	W = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if W == h {
		b = h
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	am = *(*int32)(unsafe.Add(a, uint32(X)))
	if am < 3 {
		b = h
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+92))
	if Y == 0 {
		b = h
		goto a
	}
	an = m.T0[Y].(func(*base.Module, int32) int32)(m, E+1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto y
	}
	b = an
	goto a
z:
	r = P
	goto c
d:
	V = S - 1
	if V != 0 {
		R = g
		S = V
		goto q
	}
	goto z
s:
	if q != 0 {
		goto t
	}
	r = g
	goto c
y:
	return 0
}
func Fn20698(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, e, b, H, I, J, s, K, h, L, N, O, d, P int32
	var i, o, p, t, u, Q, R, v, S, T, U, V, j, w, x, y int32
	var k, q, z, W, X, A, r, B, Y, C, Z, l, aa, D, E, F int32
	var ab, ac, ad int32
	var n, G int64
	_ = U
	f = 0
	g = m.G0
	c = g + -64
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if e == f {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+20))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if I&64 != 0 {
		d = f
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	s = Fn20668(m, J, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if s == 0 {
		d = f
		goto d
	}
	h = Fn20515(m, b, 14109, s)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if h == 0 {
		d = f
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if N == 0 {
		goto g
	}
h:
	d = h
d:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < P {
		goto i
	}
j:
	if d == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if ac != d {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ad
b:
	m.G0 = c - -64
	return
a:
	return
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h
	goto h
i:
	i = g + -60
	o = g + -20
	p = f
k:
	t = e + 12 + p*24
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	n = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(i))) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	if d != 0 {
		goto l
	}
	v = b
m:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if T != 0 {
		goto b
	}
	U = Fn20504(m, l0, u)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if j == 0 {
		goto c
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = w
	G = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(o))) = G
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 14085
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if x <= w {
		goto c
	}
	y = j + 8
	k = x
	q = y
n:
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if z != 0 {
		goto o
	}
	if k < 2 {
		goto e
	}
p:
	k = k - 1
	q = q + 16
	goto n
l:
	Fn20516(m, b, u, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	v = R
	goto m
c:
	F = p + 1
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if F < ab {
		p = F
		goto k
	}
	goto j
q:
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if A <= 0 {
		goto c
	}
	r = 0
r:
	B = y + r<<4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if Y&3 != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if C == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(B)+4))
	l = C
s:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if Z == aa {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if D != 0 {
		l = D
		goto s
	}
f:
	E = r + 1
	if E != A {
		r = E
		goto r
	}
	goto c
e:
	goto q
o:
	W = Fn20461(m, g+-28, z)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto e
	}
	if 1 < k {
		goto p
	}
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	goto f
}
func Fn20750(m *base.Module, l0 int32) {
	a := m.M
	var n, o, g, p, q, c, r, d, h, i, f, j, s, t, e, b int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, k, l, ae int32
	_, _, _, _ = G, I, Y, aa
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < g {
		goto i
	}
j:
	ae = m.G0
	m.G0 = ae + 32
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = r
	h = g * 48
k:
	i = d + 10
	f = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if f&1 == 0 {
		e = f
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		e = f
		goto c
	}
	Fn19857(m, c, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	e = t
c:
	if e&48 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(d+24)))
	Fn20750(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if e&16 != 0 {
		goto l
	}
	if b == 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(N) <= uint32(b) {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(O) <= uint32(b) {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(b) < uint32(Q) {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = b
a:
	k = 48
	l = h - k
	if l != 0 {
		d = d + k
		h = l
		goto k
	}
	goto j
b:
	return
l:
	if b == 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(v) <= uint32(b) {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(w) <= uint32(b) {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(b) < uint32(y) {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = b
	goto a
f:
	C = *(*int32)(unsafe.Add(a, _consts[113]))
	if C != 0 {
		goto o
	}
p:
	K = *(*int32)(unsafe.Add(a, _consts[114]))
	m.T0[K].(func(*base.Module, int32))(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto a
g:
	A = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if A == 0 {
		goto f
	}
	Fn19856(m, c, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto a
n:
	x = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = b
	goto a
o:
	D = *(*int32)(unsafe.Add(a, _consts[115]))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = 25702016
	H = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = H - E
	I = 25702052
	J = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = J - 1
	goto p
d:
	U = *(*int32)(unsafe.Add(a, _consts[113]))
	if U != 0 {
		goto q
	}
r:
	ac = *(*int32)(unsafe.Add(a, _consts[114]))
	m.T0[ac].(func(*base.Module, int32))(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto a
e:
	S = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if S == 0 {
		goto d
	}
	Fn19856(m, c, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto a
m:
	P = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = b
	goto a
q:
	V = *(*int32)(unsafe.Add(a, _consts[115]))
	W = m.T0[V].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = 25702016
	Z = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = Z - W
	aa = 25702052
	ab = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = ab - 1
	goto r
}
func Fn20804(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, e, q, g, h, i, r, s, t, u, f, j, v, w, x int32
	var y, k, l, n, z, A, B, C, D, o, E, F, G, H, I, J int32
	var c, d, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab int32
	_, _, _ = H, W, Y
	p = m.G0
	b = p - 48
	m.G0 = b
	if l1 <= 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(q)+20))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	i = 514
	if h&i != i {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if r != 1 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = s
g:
	if f == 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	v = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l2 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1 - 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	w = *(*int32)(unsafe.Add(a, uint32(g)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 36
	Fn19872(m, b+12, f, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	switch y {
	case 0:
		goto h
	default:
	case 7:
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = Fn19921(m, G, 8765921, -1, 1, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
j:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if J&4 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(K) <= uint32(c) {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+348))
	if uint32(L) <= uint32(c) {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if uint32(c) < uint32(O) {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = c
a:
	m.G0 = b + 48
	return
d:
	if h&1 != 0 {
		goto a
	}
	t = Fn19870(m, e, 1)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		f = t
		goto g
	}
b:
	return
i:
	Fn19997(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto j
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l == 0 {
		goto c
	}
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(k+l))) = uint8(n)
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if z == n {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if A&4 != 0 {
		goto c
	}
	B = Fn19879(m, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	o = B
l:
	Fn19995(m, l0, o, k, 1, 14031)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = D
	goto l
e:
	S = *(*int32)(unsafe.Add(a, _consts[113]))
	if S != 0 {
		goto m
	}
n:
	aa = *(*int32)(unsafe.Add(a, _consts[114]))
	m.T0[aa].(func(*base.Module, int32))(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto a
f:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+528))
	if Q == 0 {
		goto e
	}
	Fn19856(m, d, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
k:
	N = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = c
	goto a
m:
	T = *(*int32)(unsafe.Add(a, _consts[115]))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = 25702016
	X = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = X - U
	Y = 25702052
	Z = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = Z - 1
	goto n
}
func Fn20860(m *base.Module, l0 int32) {
	a := m.M
	var b, e, k, l, n, o, f, p, q, h, r, g, s, t, u, v int32
	var d, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, i, c, j, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af int32
	_, _, _, _, _ = l, H, J, Z, ab
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto i
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if p == 0 {
		goto k
	}
l:
	Fn19853(m, b, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	if g != 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	Fn19852(m, b, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto b
	}
	if b == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(w) <= uint32(d) {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(x) <= uint32(d) {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(d) < uint32(z) {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if i != 0 {
		goto o
	}
p:
	Fn19936(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return
i:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+151)))
	if k != 0 {
		goto q
	}
r:
	Fn19854(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto j
q:
	l = Fn19915(m, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto r
	}
a:
	return
k:
	q = *(*int32)(unsafe.Add(a, uint32(f)+24))
	h = q - 1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = h
	if h != 0 {
		goto c
	}
	goto l
m:
	s = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = s
	Fn20259(m, b, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
e:
	D = *(*int32)(unsafe.Add(a, _consts[113]))
	if D != 0 {
		goto s
	}
t:
	L = *(*int32)(unsafe.Add(a, _consts[114]))
	m.T0[L].(func(*base.Module, int32))(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if B == 0 {
		goto e
	}
	Fn19856(m, b, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = d
	goto b
s:
	E = *(*int32)(unsafe.Add(a, _consts[115]))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 25702016
	I = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = I - F
	J = 25702052
	K = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = K - 1
	goto t
o:
	c = i
u:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(O) <= uint32(c) {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(P) <= uint32(c) {
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(c) < uint32(R) {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c
d:
	if j != 0 {
		c = j
		goto u
	}
	goto p
g:
	V = *(*int32)(unsafe.Add(a, _consts[113]))
	if V != 0 {
		goto w
	}
x:
	ad = *(*int32)(unsafe.Add(a, _consts[114]))
	m.T0[ad].(func(*base.Module, int32))(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto d
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if T == 0 {
		goto g
	}
	Fn19856(m, b, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
v:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	goto d
w:
	W = *(*int32)(unsafe.Add(a, _consts[115]))
	X = m.T0[W].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 25702016
	aa = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = aa - X
	ab = 25702052
	ac = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = ac - 1
	goto x
}
func Fn21047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, v, w, h, x, y, z, A, l, B, C, D, d, E, F, G int32
	var H, I, i, J, K, L, j, N, O, n, P, b, Q, o, R, p int32
	var S, q, T, U, V, W, X, Y, Z, aa, ab, ac, ad, e, f, k int32
	var ae int32
	var r, s, t, u, g, af, ag, ah int64
	_, _, _ = K, Y, aa
	c = 0
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < c {
		goto f
	}
	h = 7
	x = Fn19861(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		e = c
		f = h
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[113]))
	if z != 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[119]))
	n = m.T0[O].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if n == 0 {
		e = c
		f = h
		goto b
	}
	b = n
d:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	af = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o != 0 {
		goto h
	}
	p = 12
i:
	S = *(*int32)(unsafe.Add(a, uint32(l0+p)))
	q = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, R, l1, l2, b+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if q == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, _consts[113]))
	if U != 0 {
		goto k
	}
l:
	ac = *(*int32)(unsafe.Add(a, _consts[114]))
	m.T0[ac].(func(*base.Module, int32))(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = 0
	f = q
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	k = f
e:
	ae = m.G0
	m.G0 = ae + 32
	return k
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	A = *(*int32)(unsafe.Add(a, _consts[118]))
	l = m.T0[A].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[120]))
	if uint32(C) <= 35 {
		goto m
	}
n:
	r = *(*int64)(unsafe.Add(a, _consts[121]))
	if r <= 0 {
		goto c
	}
	s = base.I64_extend_i32_s(l)
	t = int64(*(*uint32)(unsafe.Add(a, _consts[116])))
	if r-s <= t {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[122])) = 0
c:
	D = *(*int32)(unsafe.Add(a, _consts[119]))
	d = m.T0[D].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d == 0 {
		e = c
		f = h
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[115]))
	G = m.T0[F].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[116]))
	i = G + I
	*(*int32)(unsafe.Add(a, _consts[116])) = i
	J = *(*int32)(unsafe.Add(a, _consts[123]))
	if uint32(J) < uint32(i) {
		goto p
	}
q:
	K = 25702052
	L = *(*int32)(unsafe.Add(a, _consts[117]))
	j = L + 1
	*(*int32)(unsafe.Add(a, _consts[117])) = j
	N = *(*int32)(unsafe.Add(a, _consts[124]))
	if uint32(j) <= uint32(N) {
		b = d
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[124])) = j
	b = d
	goto d
m:
	*(*int32)(unsafe.Add(a, _consts[120])) = 36
	goto n
o:
	*(*int32)(unsafe.Add(a, _consts[122])) = 1
	u = *(*int64)(unsafe.Add(a, _consts[125]))
	if u == 0 {
		goto c
	}
	if t < u-s {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	k = 7
	goto e
p:
	*(*int32)(unsafe.Add(a, _consts[123])) = i
	goto q
h:
	p = 28
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	k = 0
	goto e
k:
	V = *(*int32)(unsafe.Add(a, _consts[115]))
	W = m.T0[V].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 25702016
	Z = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = Z - W
	aa = 25702052
	ab = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = ab - 1
	goto l
}
func Fn21428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, b, n, J, d, K, L, h, f, o, p, N, O, P, q, r int32
	var s, t, i, u, j, k, v, e, w, l, x, y, Q, z, R, S int32
	var A, T, U, g, V, W, X, B, C, D, Y, Z, aa, E, ab, ac int32
	var F, ad, G, ae, H, af, ag, ah, ai, c int32
	_ = K
	I = m.G0
	b = I - 16
	m.G0 = b
	n = 3
	if l0 == 0 {
		c = n
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J != 2115074590 {
		c = n
		goto a
	}
	d = l0 + 12
	K = Fn27777(m, d)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = 0
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	o = f & 128
	p = f & 15
	if p == h {
		j = h
		k = h
		goto f
	}
	N = 25709512
	O = *(*int32)(unsafe.Add(a, _consts[126]))
	if O != N {
		goto j
	}
k:
	P = *(*int32)(unsafe.Add(a, _consts[127]))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if P != q&1073741823 {
		goto g
	}
	if f&3 != 1 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r - 1
l:
	if 1 < uint32(L) {
		c = 2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	l = 1
	switch l1 - l {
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
		c = l
	}
a:
	m.G0 = b + 16
	return c
g:
	goto l
f:
	v = l0 + 16
r:
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	if e == e {
		goto s
	}
	w = e
t:
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if e != e {
		goto r
	}
	if p == 0 {
		goto i
	}
	if o == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k)+80)) = 0
i:
	goto g
j:
	Fn27768(m)
	a = m.M
	goto k
h:
	if o != 0 {
		goto u
	}
v:
	s = q << 1 & (f << 29) >> 31 & 2147483647
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	u = 25709512
	if i == 25709584 {
		j = s
		k = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i-4))) = t
	j = s
	k = u
	goto f
u:
	*(*int32)(unsafe.Add(a, _consts[128])) = l0 + 28
	goto v
s:
	w = j
	goto t
e:
	c = 0
	goto a
b:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = int32(int64(ai) | int64(int32(1)<<(uint(y)%32)))
	goto e
w:
	ag = Fn22089(m, 25, l0+160)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	if ag == 0 {
		goto b
	}
	c = 4
	goto a
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 4
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = af
	goto e
p:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 4
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ae
	goto e
o:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 4
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ad
	goto e
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	switch C - 2 {
	case 0:
		goto x
	case 1, 3:
		goto c
	case 2:
		goto y
	default:
		c = l
		goto a
	case 5:
		goto z
	}
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 4
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	switch y - 2 {
	case 0:
		goto A
	case 1:
		goto b
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		c = 5
		goto a
	case 5:
		goto D
	default:
	}
	c = 1
	goto a
B:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if X == 0 {
		goto w
	}
	goto b
C:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if U&2 != 0 {
		goto b
	}
	g = l0 + 56
	Fn21480(m, g, 103, 14600, 14601, 14602)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = l0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+68)))
	W = V | 2
	*(*uint8)(unsafe.Add(a, uint32(g)+68)) = uint8(W)
	goto b
D:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if S != 0 {
		goto b
	}
	A = Fn21491(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = A
	if A != 0 {
		goto b
	}
	c = 4
	goto a
A:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if Q != 0 {
		goto b
	}
	z = Fn21419(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = z
	if z != 0 {
		goto b
	}
	c = 4
	goto a
d:
	return 0
c:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac & base.I32_rotl(int32(-2), C)
	goto e
y:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if E == 0 {
		goto c
	}
	Fn22090(m, E)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = 0
	goto c
z:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if Z == 0 {
		goto c
	}
	Fn21492(m, l0+156)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	goto c
x:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if D == 0 {
		goto c
	}
	Fn21423(m, D)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	goto c
}
func Fn21972(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, h, k, o, r, u, x, A, D, G, J, N, Q, T, W, Z
	c = m.G0
	b = c - 256
	m.G0 = b
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = d
	e = Fn21616(m, l1, 3, 8421885, b+240)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = g
	h = Fn21616(m, l1+2, 3, 8421885, b+224)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = j
	k = Fn21616(m, l1+4, 3, 8421885, b+208)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = n
	o = Fn21616(m, l1+6, 3, 8421885, b+192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = q
	r = Fn21616(m, l1+8, 3, 8421885, b+176)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = t
	u = Fn21616(m, l1+10, 3, 8421885, b+160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = w
	x = Fn21616(m, l1+12, 3, 8421885, b+144)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	A = Fn21616(m, l1+14, 3, 8421885, b+128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	D = Fn21616(m, l1+16, 3, 8421885, b+112)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = Fn21616(m, l1+18, 3, 8421885, b+96)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	J = Fn21616(m, l1+20, 3, 8421885, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	N = Fn21616(m, l1+22, 3, 8421885, b - -64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	Q = Fn21616(m, l1+24, 3, 8421885, b+48)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	T = Fn21616(m, l1+26, 3, 8421885, b+32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	W = Fn21616(m, l1+28, 3, 8421885, b+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	Z = Fn21616(m, l1+30, 3, 8421885, b)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		m.G0 = b + 256
		return
	}
a:
	return
}
func Fn22352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, b, p, q, r, f, i, j, s, t, c, u, d, J, K, L int32
	var N, O, P, Q, R, S, T, k, l, e, n, U, V, W, X, Y int32
	var v, w, g, x, Z, y, z, aa, o, A, B, C, D, E, F, ab int32
	var G, H, I int32
	h = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if p != 0 {
		goto d
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if f <= 0 {
		goto a
	}
	if f != 1 {
		goto f
	}
	l = h
g:
	e = 2
	n = b + 192 + l*12
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	V = *(*int32)(unsafe.Add(a, uint32(l1+U<<(uint(e)%32))))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(V+l2<<(uint(e)%32)+W<<(uint(e)%32))))
	Y = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b+148+l<<(uint(e)%32)))) = X + Y*l3<<(uint(e)%32)
a:
	if l4 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if v <= 0 {
		goto b
	}
	w = 0
h:
	g = b + 312
	x = 0
i:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	y = b + 148 + Z<<2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = z + 4
	aa = *(*int32)(unsafe.Add(a, uint32(g-204)))
	o = *(*int32)(unsafe.Add(a, uint32(z)))
	if o&32768 != 0 {
		goto j
	}
	C = o & 32767
	if C != 0 {
		D = C
		goto c
	}
	E = 0
k:
	F = aa + E<<2
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + G
	H = x + G
	if H < v {
		g = g + 4
		x = H
		goto i
	}
	I = w + 1
	if I != l4 {
		w = I
		goto h
	}
b:
	return l4
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if q != 0 {
		goto l
	}
	r = p
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r - 1
	goto e
l:
	r = q
	goto m
f:
	i = h
	j = 0
	s = h
n:
	t = b + j
	c = 2
	u = l2 << (uint(c) % 32)
	d = i + b
	J = *(*int32)(unsafe.Add(a, uint32(d+192)))
	K = *(*int32)(unsafe.Add(a, uint32(l1+J<<(uint(c)%32))))
	L = *(*int32)(unsafe.Add(a, uint32(d+196)))
	N = *(*int32)(unsafe.Add(a, uint32(u+K+L<<(uint(c)%32))))
	O = *(*int32)(unsafe.Add(a, uint32(d+200)))
	*(*int32)(unsafe.Add(a, uint32(t+148))) = N + O*l3<<(uint(c)%32)
	P = *(*int32)(unsafe.Add(a, uint32(d+204)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1+P<<(uint(c)%32))))
	R = *(*int32)(unsafe.Add(a, uint32(d+208)))
	S = *(*int32)(unsafe.Add(a, uint32(Q+u+R<<(uint(c)%32))))
	T = *(*int32)(unsafe.Add(a, uint32(d+212)))
	*(*int32)(unsafe.Add(a, uint32(t+152))) = S + T*l3<<(uint(c)%32)
	k = s + c
	if f&2147483646 != k {
		i = i + 24
		j = j + 8
		s = k
		goto n
	}
	if f&1 == 0 {
		goto a
	}
	l = k
	goto g
c:
	E = 32 - base.I32_clz(D)
	goto k
j:
	A = (0 - o) & 32767
	if A != 0 {
		goto o
	}
	B = 32768
p:
	D = B
	goto c
o:
	B = A
	goto p
}
func Fn23467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, aL, aM, aN, r, U, s, aO, o, V, aP, t, u, b, aQ, aR int32
	var aS, v, W, w, aT, x, j, aU, y, z, X, Y, Z, aa, ab, A int32
	var B, e, ac, ad, aV, C, D, ae, af, f, p, E, c, ag, ah, ai int32
	var F, g, aj, ak, d, al, aW, aX, aY, am, aZ, G, H, a0, I, J int32
	var a1, k, an, K, ao, a2, L, q, ap, aq, N, ar, as, at, h, a3 int32
	var au, O, a4, l, a5, P, Q, av, aw, R, ax, S, ay, az, aA, aB int32
	var aC, n, aD, a6, a7, a8, i, a9, ba, bb, bc, bd, aE, aF, be, bf int32
	var bg, bh, bi, bj, aG, bk, aH, aI, bl, aJ, bm, aK, bn int32
	_ = aV
	T = 0
	aL = m.G0
	m.G0 = aL - 32
	aM = m.G0
	if aM < T {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aN {
		goto b
	}
	r = 0
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	s = base.I32_extend16_s(U)
	if U&17 != 0 {
		o = r
		goto f
	}
	if s&2 != 0 {
		o = l1 + 6
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = aO
f:
	V = -2
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s < 0 {
		goto o
	}
	t = s >> 5
p:
	if t <= 0 {
		w = r
		goto g
	}
	u = o
q:
	b = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if uint32(b) <= 255 {
		goto r
	}
	if uint32(b) < 8206 {
		goto h
	}
	if uint32(b) <= 12336 {
		goto s
	}
	if 264 < uint32((b+706)&65535) {
		goto h
	}
	v = base.B2i32(uint32((b+443)&65535) < 65275)
i:
	if v != 0 {
		w = r
		goto g
	}
h:
	W = u + 2
	if uint32(W) < uint32(o+t<<1) {
		u = W
		goto q
	}
	w = 1
g:
	if w == 0 {
		f = V
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if x < 0 {
		goto t
	}
	j = x >> 5
u:
	if j <= 0 {
		f = V
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if x&2 != 0 {
		goto v
	}
	y = aU
w:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if z == 48 {
		goto x
	}
	if 8 < uint32((z-49)&65535) {
		f = -1
		goto c
	}
	Z = z - 48
	if j == 1 {
		f = Z
		goto c
	}
	aa = Z
	ab = 0
y:
	A = j - 1
	B = y + 2
	e = aa
	ac = ab
z:
	if A == 0 {
		goto A
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if 9 < uint32((ad-48)&65535) {
		goto B
	}
	aV = base.B2i32(214748363 < e)
	if 214748363 < e {
		goto C
	}
	C = e*10 + ad - 48
D:
	if 214748363 < e {
		goto E
	}
	D = ac
F:
	ae = A - 1
	if ae != 0 {
		A = ae
		B = B + 2
		e = C
		ac = D
		goto z
	}
	if D&255 != 0 {
		goto G
	}
	af = C
H:
	f = af
c:
	p = f
j:
	if p < -1 {
		goto I
	}
	E = l0 + 120
	c = T
d:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if c != 0 {
		goto J
	}
	F = 0
K:
	g = ag + F<<4
	aj = F
L:
	ak = 1
	d = aj + ak
	al = g + 16
	aW = *(*int32)(unsafe.Add(a, uint32(al)))
	switch aW - ak {
	case 0:
		goto b
	default:
		g = al
		aj = d
		goto L
	case 4:
		goto M
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bn = m.G0
	m.G0 = bn + 32
	return
b:
	goto N
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aK
	goto b
o:
	t = aP
	goto p
r:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))))
	v = aQ & 1
	goto i
s:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+-8192)>>5))+uint32(_consts[130]))))
	aS = *(*int32)(unsafe.Add(a, uint32(aR<<2)+uint32(_consts[131])))
	v = int32(uint32(aS)>>(uint(b)%32)) & 1
	goto i
t:
	j = aT
	goto u
v:
	y = l1 + 6
	goto w
x:
	X = 1
	Y = 0
	if j != X {
		aa = Y
		ab = X
		goto y
	}
	f = Y
	goto c
A:
	p = -1
	goto j
B:
	p = -1
	goto j
C:
	C = e
	goto D
E:
	D = 1
	goto F
G:
	af = -2
	goto H
I:
	aK = 1
	goto k
J:
	ah = *(*int32)(unsafe.Add(a, uint32(ag+c<<4)+12))
	if c < ah {
		goto O
	}
	ai = c
P:
	F = ai
	goto K
O:
	ai = ah
	goto P
M:
	if d-1 < -1 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aX {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if aY == 8 {
		goto Q
	}
	a6 = int32(*(*int16)(unsafe.Add(a, uint32(g+42))))
	if p != a6 {
		c = d
		goto d
	}
l:
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	i = m.T0[a8].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if i == 0 {
		goto R
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ba {
		goto S
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if aE != 0 {
		goto T
	}
	aF = Fn26366(m, 15598, 15599, 16049, l3)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = aF
	bf = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bf {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+20)) = 15796
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	aG = bj
V:
	Fn26381(m, aG, d, i, l3)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
m:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if aH == 0 {
		goto W
	}
	aJ = aH
X:
	Fn26383(m, aJ, d, 1, l3)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c = d
	goto d
Q:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if am&1 != 0 {
		goto Y
	}
	G = *(*int32)(unsafe.Add(a, uint32(g+36)))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(g+40))))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = base.I32_extend16_s(am)
	if I&2 != 0 {
		goto Z
	}
	J = a0
aa:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I < 0 {
		goto ab
	}
	k = I >> 5
ac:
	an = 0
	if an < k {
		goto ad
	}
	K = an
ae:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(E)+4)))
	if ao&1 != 0 {
		n = 255
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	L = base.I32_extend16_s(ao)
	if L < 0 {
		goto af
	}
	q = L >> 5
ag:
	if G < q {
		goto ah
	}
	ap = q
ai:
	aq = 0
	if aq <= G {
		goto aj
	}
	N = aq
ak:
	ar = q - N
	if H < ar {
		goto al
	}
	as = ar
am:
	at = 0
	if at <= H {
		goto an
	}
	h = at
ao:
	if J == 0 {
		goto ap
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	au = k & (k >> 31) << 1
	O = J + au
	if K < 0 {
		goto aq
	}
	l = K
ar:
	a5 = base.B2i32(h < l)
	P = base.B2i32(l < h) - a5
	if h < l {
		goto as
	}
	Q = l
at:
	if Q <= 0 {
		n = P
		goto e
	}
	if L&2 != 0 {
		goto au
	}
	av = a3
av:
	aw = N<<1 + av
	if aw == O {
		n = P
		goto e
	}
	R = aw
	ax = Q + 1
	S = O
aw:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if ay == az {
		goto ax
	}
	n = int32(uint32(ay-az)>>15) | 1
e:
	aD = base.I32_extend8_s(n)
ay:
	if aD != 0 {
		c = d
		goto d
	}
	goto l
Y:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if (aZ^-1)&1 != 0 {
		c = d
		goto d
	}
	goto l
Z:
	J = l1 + 6
	goto aa
ab:
	k = a1
	goto ac
ad:
	K = k
	goto ae
af:
	q = a2
	goto ag
ah:
	ap = G
	goto ai
aj:
	N = ap
	goto ak
al:
	as = H
	goto am
an:
	h = as
	goto ao
ap:
	aD = base.I32_extend8_s(base.B2i32(h != 0))
	goto ay
aq:
	a4 = Fn26892(m, O+au)
	a = m.M
	l = a4
	goto ar
as:
	Q = h
	goto at
au:
	av = l0 + 126
	goto av
ax:
	aA = 2
	aB = 1
	aC = ax - aB
	if aB < aC {
		R = R + aA
		ax = aC
		S = S + aA
		goto aw
	}
	n = P
	goto e
a:
	return
R:
	aK = 7
	goto k
S:
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	m.T0[bc].(func(*base.Module, int32))(m, i)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto m
T:
	aG = aE
	goto V
U:
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	m.T0[bh].(func(*base.Module, int32))(m, i)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto m
W:
	aI = Fn26366(m, 15598, 15599, 0, l3)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = aI
	aJ = aI
	goto X
}
func Fn23625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, c, aX, aY, aZ, a0, h, ad, a1, ae, i, af, F, a2, a3, v int32
	var a4, ag, G, a5, a6, j, w, ah, H, ai, a7, aj, a8, a9, ak, al int32
	var am, ba, bb, d, bc, an, bd, be, bf, bg, k, ao, bh, ap, l, aq int32
	var I, bi, bj, x, bk, ar, J, bl, bm, n, y, as, K, at, bn, au int32
	var bo, bp, av, aw, ax, z, ay, bq, br, az, L, bs, aA, bt, bu, bv int32
	var bw, aB, bx, by, N, O, aC, P, aD, Q, bz, aE, R, o, aF, bA int32
	var A, aG, aH, aI, g, p, e, S, bB, aJ, q, aK, T, bC, bD, B int32
	var bE, U, bF, bG, r, C, aL, V, aM, bH, aN, bI, bJ, aO, W, aP int32
	var bK, aQ, bL, X, bM, bN, s, f, Y, bO, aR, t, aS, Z, bP, bQ int32
	var D, bR, aa, bS, bT, u, E, aT, ab, aU, bU, aV, bV, bW, aW, ac int32
	b = m.G0
	c = b + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l1
	aX = *(*int32)(unsafe.Add(a, uint32(l2)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+44))
	m.T0[aY].(func(*base.Module, int32, int32, int32))(m, b+-28, l2, l4)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < a0 {
		goto a
	}
	h = b + -28
	ad = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if a1 <= ad {
		al = ad
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if ae != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ag = 0
	G = *(*int32)(unsafe.Add(a, uint32(a4+ag)))
	if ag <= G {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = v
	w = a6 + G&2147483647
d:
	*(*int32)(unsafe.Add(a, uint32(b+-4))) = w
	ah = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ah != 0 {
		goto p
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+0)))
	ak = a9
q:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = ak
	al = 1
m:
	if al == 0 {
		goto a
	}
	am = 0
r:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bb = Fn27955(m, ba)
	a = m.M
	d = base.I32_extend8_s(bb - 1)
	if 19 < d {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(bc+d+676))))
	bd = *(*int32)(unsafe.Add(a, uint32(l2)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+44))
	m.T0[be].(func(*base.Module, int32, int32, int32))(m, b+-52, l2, l4)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bg {
		goto a
	}
	k = b + -52
	ao = 0
	bh = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if bh <= ao {
		aw = ao
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if ap != 0 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ar = 0
	J = *(*int32)(unsafe.Add(a, uint32(bk+ar)))
	if ar <= J {
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, uint32(x)+12))
	n = x
	y = bm + J&2147483647
e:
	*(*int32)(unsafe.Add(a, uint32(b+-4))) = y
	as = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if as != 0 {
		goto v
	}
	bo = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+0)))
	av = bp
w:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = av
	aw = 1
s:
	if aw != 0 {
		goto x
	}
	aP = an
y:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = bK + d + 676
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if bL != 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(aP)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bM = int32(*(*int8)(unsafe.Add(a, uint32(X)+697)))
	if bM < d {
		goto z
	}
A:
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(X)+698)) = uint8(bN)
h:
	s = b + -28
	f = am + 1
	Y = 0
	if f < Y {
		ac = Y
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if bO <= f {
		ac = Y
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if aR != 0 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bR+f<<2)))
	if 0 <= aa {
		goto C
	}
	bT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	u = D
	E = bT + aa&2147483647
f:
	*(*int32)(unsafe.Add(a, uint32(b+-4))) = E
	aT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aT != 0 {
		goto D
	}
	bV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+f<<2)))
	aW = bW
E:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aW
	ac = 1
i:
	if ac != 0 {
		am = f
		goto r
	}
a:
	m.G0 = c - -64
	return
c:
	return
n:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	af = *(*int32)(unsafe.Add(a, uint32(i)+20))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(ae+0))))
	if !(F < af) {
		a3 = *(*int32)(unsafe.Add(a, uint32(i)+12))
		j = i
		w = a3 + F - af
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = i
	w = a2 + F
	goto d
o:
	a5 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j = v
	w = a5 + G
	goto d
p:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(ah+0))))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if ai <= H {
		goto F
	}
	aj = H
G:
	ak = aj | 1610612736
	goto q
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	aj = a7 + (H - ai)
	goto G
t:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+20))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(ap+0))))
	if !(I < aq) {
		bj = *(*int32)(unsafe.Add(a, uint32(l)+12))
		n = l
		y = bj + I - aq
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = l
	y = bi + I
	goto e
u:
	bl = *(*int32)(unsafe.Add(a, uint32(x)+4))
	n = x
	y = bl + J
	goto e
v:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(as+0))))
	at = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if at <= K {
		goto H
	}
	au = K
I:
	av = au | 1610612736
	goto w
H:
	bn = *(*int32)(unsafe.Add(a, uint32(n)+28))
	au = bn + (K - at)
	goto I
x:
	ax = d ^ -1
	z = an
	ay = 0
J:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	br = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < br {
		L = 5
		goto j
	}
	az = Fn24663(m, bq)
	a = m.M
	if 0 <= az {
		L = az
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	L = 5
j:
	bs = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bs {
		goto a
	}
	aA = (L + d<<3) << 2
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aA+bt+4)))
	if bu != 0 {
		g = z
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l2)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	aB = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+-56, l4)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < by {
		goto a
	}
	N = aB
	O = 23909384
K:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if P == 0 {
		goto L
	}
	aD = 2
	if aC == P {
		N = N + aD
		O = O + aD
		goto K
	}
L:
	if P-aC == 0 {
		goto M
	}
	Q = aB
N:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bz+aA+4))) = Q
	if z&255 != 0 {
		g = z
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aE <= 0 {
		goto O
	}
	R = Q
	o = 0
	aF = aE
P:
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if bA == 48 {
		goto Q
	}
	if o <= 0 {
		A = o
		goto k
	}
	g = o + ax
b:
	p = b + -52
	e = ay + 1
	S = 0
	if e < S {
		W = S
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bB <= e {
		W = S
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if aJ != 0 {
		goto R
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	U = *(*int32)(unsafe.Add(a, uint32(bE+e<<2)))
	if 0 <= U {
		goto S
	}
	bG = *(*int32)(unsafe.Add(a, uint32(B)+12))
	r = B
	C = bG + U&2147483647
g:
	*(*int32)(unsafe.Add(a, uint32(b+-4))) = C
	aL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aL != 0 {
		goto T
	}
	bI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+e<<2)))
	aO = bJ
U:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aO
	W = 1
l:
	if W != 0 {
		z = g
		ay = e
		goto J
	}
	aP = g
	goto y
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	Q = 23909614
	goto N
O:
	g = 0
	goto b
V:
	aH = 0
	if aH < A {
		goto W
	}
	aI = aH
X:
	g = aI
	goto b
k:
	aG = aF - 1
	if aG != 0 {
		R = R + 2
		o = A
		aF = aG
		goto P
	}
	goto V
Q:
	A = o + 1
	goto k
W:
	aI = A + ax
	goto X
R:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+20))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(aJ+e<<1))))
	if !(T < aK) {
		bD = *(*int32)(unsafe.Add(a, uint32(q)+12))
		r = q
		C = bD + T - aK
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = q
	C = bC + T
	goto g
S:
	bF = *(*int32)(unsafe.Add(a, uint32(B)+4))
	r = B
	C = bF + U
	goto g
T:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(aL+e<<1))))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if aM <= V {
		goto Y
	}
	aN = V
Z:
	aO = aN | 1610612736
	goto U
Y:
	bH = *(*int32)(unsafe.Add(a, uint32(r)+28))
	aN = bH + (V - aM)
	goto Z
z:
	*(*uint8)(unsafe.Add(a, uint32(X)+697)) = uint8(d)
	goto A
B:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(t)+20))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(aR+f<<1))))
	if !(Z < aS) {
		bQ = *(*int32)(unsafe.Add(a, uint32(t)+12))
		u = t
		E = bQ + Z - aS
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = t
	E = bP + Z
	goto f
C:
	bS = *(*int32)(unsafe.Add(a, uint32(D)+4))
	u = D
	E = bS + aa
	goto f
D:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aT+f<<1))))
	aU = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if aU <= ab {
		goto aa
	}
	aV = ab
ab:
	aW = aV | 1610612736
	goto E
aa:
	bU = *(*int32)(unsafe.Add(a, uint32(u)+28))
	aV = bU + (ab - aU)
	goto ab
}
func Fn23653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, b, D, E, j, k, l, n, c, F, G, H, o, d, p, I int32
	var J, K, L, N, O, g, q, P, h, r, Q, s, t, R, S, T int32
	var U, e, u, V, W, X, Y, Z, v, w, aa, ab, ac, ad, ae, af int32
	var i, ag, x, ah, f, y, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, z, A, at, au, av, aw, ax, ay, az, aA int32
	var B int64
	_, _, _, _, _, _, _ = L, T, Y, aa, al, an, av
	C = m.G0
	b = C - 112
	m.G0 = b
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	switch D {
	case 0:
		l = 9355702
		goto b
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = Fn26784(m, 8473429, n, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < G {
		goto j
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 65
	d = b + 48
	p = 8507061
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	I = Fn27955(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = I
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = Fn25397(m, b+56, J, K, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch O {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
m:
	e = b + 24
	u = 9212547
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	V = Fn27955(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = V
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = Fn25397(m, b+56, W, X, l4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	v = base.I32_wrap_i64(B)
	w = base.I32_wrap_i64(int64(uint64(B) >> 32))
	aa = Fn25397(m, b+56, v, w, l4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = Fn26785(m, c, ad, b+16, b+20)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if i <= 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ag == 1 {
		goto d
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	ah = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(x)
	f = b + 8
	y = 9212537
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	ai = Fn27955(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	al = Fn25397(m, b+56, aj, ak, l4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn25397(m, b+56, v, w, l4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aq = Fn26785(m, c, ap, b+16, l4)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l4)))
	z = as
	A = aq
n:
	if 0 < z {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	av = Fn26634(m, l0, A, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
p:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if ax == 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn25407(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
e:
	if c != 0 {
		goto q
	}
f:
	m.G0 = b + 112
	return
b:
	n = l
	goto c
h:
	l = l2 + 19
	goto b
i:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	j = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if j != 0 {
		goto r
	}
	k = 9355702
s:
	n = k
	goto c
r:
	k = j
	goto s
a:
	return
j:
	H = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	goto e
g:
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	T = Fn25397(m, b+56, R, S, l4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto m
l:
	h = b + 32
	r = 8448655
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	Q = Fn27955(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Q
	s = b + 36
	t = h
	goto g
k:
	g = b + 40
	q = 8423026
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	P = Fn27955(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = P
	s = b + 44
	t = g
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = i
	z = i
	A = ae
	goto n
o:
	at = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	goto p
q:
	Fn26767(m, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn23882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, I, l, J, v, w, x, b, i, y, c, K, L, k, z, N int32
	var A, n, o, O, B, C, d, P, D, p, q, Q, E, F, r, j int32
	var e, R, s, t, G, S, T, U, H, f, V, u, g, W, X int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if h&16 != 0 {
		goto d
	}
	if l2 == 0 {
		b = l1
		i = h
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if l&16 != 0 {
		goto e
	}
	v = h & 32
	if v != 0 {
		goto f
	}
	w = l
g:
	if v != 0 {
		goto h
	}
	x = l2
i:
	b = x
	i = w
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	if y <= c {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(i)
	d = l0 + 9
	if c <= 49 {
		goto k
	}
	D = c
l:
	p = d
	q = b + 9
m:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(Q)
	E = 1
	F = p + E
	if uint32(F) < uint32(d+D) {
		p = F
		q = q + E
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 49 < r {
		g = r
		goto a
	}
	j = r
n:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[132]))))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	if e <= j {
		goto b
	}
	if j <= 0 {
		goto o
	}
	s = 1
	t = e + d - s
	G = j - e + s
	if G != s {
		goto p
	}
q:
	if uint32(t) < uint32(d) {
		goto r
	}
	H = l0 + 8
	f = e
s:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f+H))))
	if V != 0 {
		g = f
		goto a
	}
	if f == 1 {
		g = f
		goto a
	}
	u = f - 1
	if uint32(d) <= uint32(H+u) {
		f = u
		goto s
	}
	g = u
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	X = W&207 | 32
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(X)
	return
d:
	I = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = I | 1073741952
	b = l1
	i = h
	goto c
e:
	J = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = J | 1073741952
	b = l2
	i = l
	goto c
f:
	w = h
	goto g
h:
	x = l1
	goto i
j:
	if l0 == b {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(L)
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k < 2 {
		goto b
	}
	z = 10
	if uint32(k) <= 49 {
		goto t
	}
	A = k
u:
	n = b + z
	o = l0 + z
v:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(O)
	B = 1
	C = n + B
	if uint32(C) < uint32(A+(b+9)) {
		n = C
		o = o + B
		goto v
	}
	goto b
t:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[132]))))
	A = N
	goto u
k:
	if c == 0 {
		j = c
		goto n
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[132]))))
	D = P
	goto l
o:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(R)
	g = 1
	goto a
p:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	T = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[133])))
	U = base.I32_rem_u_s(S, T)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(U)
	goto q
r:
	g = e
	goto a
}
func Fn24200(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, z, A, B, k, C, d, D, E, l, f, n, c, F, G, o int32
	var g, p, H, q, I, r, b, J, K, s, e, t, L, h, N, u int32
	var v, w, O, P, x, i, Q, R, S, y int32
	_ = A
	j = 0
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if z <= j {
		goto e
	}
f:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	return
e:
	A = Fn26653(m, l0+24, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	if k&17 != 0 {
		d = j
		goto c
	}
	if k&2 != 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = C
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	l = *(*int32)(unsafe.Add(a, uint32(E)+16))
	f = 1
	n = int32(uint32(l)>>(uint(f)%32)) & f
	if l&f == 0 {
		goto h
	}
	b = Fn25405(m, 480)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l0)+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+372)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 0
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(e)
	t = 40
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = 23942832
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	if s < e {
		goto i
	}
	u = s >> 5
j:
	v = 1
	w = d + u<<(uint(v)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 24307284
	*(*uint8)(unsafe.Add(a, uint32(b)+472)) = uint8(v)
	O = *(*int32)(unsafe.Add(a, uint32(h)+24))
	P = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+412)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = O
	x = b
k:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 0 {
		goto l
	}
d:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	goto f
a:
	return
g:
	d = l0 + 30
	goto c
h:
	c = Fn25405(m, 392)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = int32(*(*int16)(unsafe.Add(a, uint32(l0)+28)))
	*(*uint8)(unsafe.Add(a, uint32(c)+372)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = 0
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(g)
	p = 40
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + p
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = 23942760
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	if o < g {
		goto m
	}
	r = o >> 5
n:
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = d + r<<1
	x = c
	goto k
m:
	r = G
	goto n
i:
	u = K
	goto j
l:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	m.T0[R].(func(*base.Module, int32))(m, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn24334(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, S, r, s, T, u, v, w, x, t, G, H, U, I, V, j int32
	var y, W, z, J, l, A, X, B, C, k, c, Y, D, b, K, d int32
	var Z, g, aa, L, ab, n, N, ac, o, E, ad, O, P, e, f, ae int32
	var F, af, Q, R, h, i, p int32
	_, _ = ad, af
	q = -1
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < S {
		p = q
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = *(*int32)(unsafe.Add(a, uint32(s)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(s)+4)))
	if u < 0 {
		goto f
	}
	v = u >> 5
g:
	if v <= r {
		k = s
		c = r
		goto d
	}
	w = s
	x = r << 1
	t = r
	G = v
	H = u
h:
	if uint32(t) < uint32(G) {
		goto i
	}
	j = 65535
j:
	y = 0
	if j < y {
		z = y
		goto e
	}
	if uint32(j) <= 255 {
		goto k
	}
	if 27 < uint32(j-8206) {
		z = y
		goto e
	}
	z = base.B2i32(uint32(j-8232) < 4294967272)
e:
	J = z
l:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if J == 0 {
		k = l
		c = t
		goto d
	}
	A = t + 1
	X = *(*int32)(unsafe.Add(a, uint32(l)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if B < 0 {
		goto m
	}
	C = B >> 5
n:
	if A < C {
		w = l
		x = x + 2
		t = A
		G = C
		H = B
		goto h
	}
	k = l
	c = A
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	Y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if D < 0 {
		goto o
	}
	b = D >> 5
p:
	if b <= c {
		p = q
		goto c
	}
	if uint32(b) <= uint32(c) {
		p = q
		goto c
	}
	K = 1
	d = c + K
	Z = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if D&2 != 0 {
		goto q
	}
	g = Z
r:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(g+c<<1))))
	switch aa - 44 {
	case 0:
		goto s
	default:
		p = q
	case 15:
		h = d
		i = K
		goto a
	case 16:
		goto t
	case 17:
		goto u
	}
c:
	return p
f:
	v = T
	goto g
i:
	U = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if H&2 != 0 {
		goto v
	}
	I = U
w:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(I+x))))
	j = V
	goto j
v:
	I = w + 6
	goto w
k:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[129]))))
	J = int32(uint32(W)>>2) & 1
	goto l
m:
	C = X
	goto n
o:
	b = Y
	goto p
a:
	p = (h-c)<<8 | i
	goto c
u:
	if base.B2i32(b <= d)|base.B2i32(uint32(b) <= uint32(d)) != 0 {
		h = d
		i = 15
		goto a
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(g+d<<1))))
	af = base.B2i32(F == 42)
	if F == 42 {
		goto x
	}
	Q = d
y:
	if F == 42 {
		goto z
	}
	R = 15
A:
	h = Q
	i = R
	goto a
s:
	h = d
	i = 2
	goto a
t:
	L = 0
	if base.B2i32(b <= d)|base.B2i32(uint32(b) <= uint32(d)) != 0 {
		e = d
		f = L
		goto b
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(g+d<<1))))
	if ab != 60 {
		e = d
		f = L
		goto b
	}
	n = c + 2
	if base.B2i32(b <= n)|base.B2i32(uint32(b) <= uint32(n)) != 0 {
		goto B
	}
	N = 1
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(g+n<<(uint(N)%32)))))
	if ac != 60 {
		e = n
		f = N
		goto b
	}
	o = c + 3
	if base.B2i32(b <= o)|base.B2i32(uint32(b) <= uint32(o)) != 0 {
		e = o
		f = 2
		goto b
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(g+o<<1))))
	ad = base.B2i32(E == 60)
	if E == 60 {
		goto C
	}
	O = o
D:
	if E == 60 {
		goto E
	}
	P = 2
F:
	e = O
	f = P
b:
	if base.B2i32(b <= e)|base.B2i32(uint32(b) <= uint32(e)) != 0 {
		h = e
		i = f
		goto a
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(g+e<<1))))
	if ae != 42 {
		h = e
		i = f
		goto a
	}
	h = e + 1
	i = f | 16
	goto a
q:
	g = k + 6
	goto r
B:
	e = n
	f = 1
	goto b
C:
	O = c + 4
	goto D
E:
	P = 3
	goto F
x:
	Q = c + 2
	goto y
z:
	R = 31
	goto A
}
func Fn24415(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, v, f, w, b, x, l, y, z, d, A, B, c, C, D, E int32
	var n, g, h, i, o, p, q, F, G, H, I, r, J, K, L, N int32
	var O, P, e, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, j, aj, ak, al, am, s, an int32
	var t, k, ao, ap int64
	_, _ = y, Y
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < 0 {
		goto b
	}
	f = Fn25405(m, 268)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
d:
	an = m.G0
	m.G0 = an + 32
	return f
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	b = Fn23896(m, f, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = 23932984
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	l = 128
	y = Fn25528(m, b+l, l0+l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = k
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+262)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+260)) = uint16(d)
	A = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+200)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 24307284
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+184)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 7
	B = m.G0
	c = B - 144
	m.G0 = c
	if l0 != b {
		goto e
	}
f:
	m.G0 = c + 144
	goto d
e:
	if l0 != b {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	Fn24412(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = 128
	Fn25530(m, b+r, l0+r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	*(*uint8)(unsafe.Add(a, uint32(b)+184)) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+200))
	m.T0[O].(func(*base.Module, int32, int32))(m, b, L)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if e != 0 {
		goto i
	}
j:
	Fn24407(m, b, l0+196, e, c+68, c+140)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+192))
	m.T0[T].(func(*base.Module, int32, int32))(m, c+4, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+188))
	m.T0[W].(func(*base.Module, int32, int32, int32))(m, b, c+4, c+140)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn26647(m, c+4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+136))
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+140))
	m.T0[af].(func(*base.Module, int32, int32))(m, b, ac)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+260)))
	*(*uint16)(unsafe.Add(a, uint32(b)+260)) = uint16(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+262)))
	*(*uint8)(unsafe.Add(a, uint32(b)+262)) = uint8(ai)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if j != 0 {
		goto k
	}
	s = 0
l:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	goto f
g:
	Fn23200(m, b, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(D)
	ao = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(E)
	n = 98
	g = b + n
	h = l0 + n
	i = 3
m:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(o)
	if o == 0 {
		goto n
	}
	p = 2
	q = 1
	if uint32(q) < uint32(i) {
		g = g + p
		h = h + p
		i = i - q
		goto m
	}
n:
	F = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+97)))
	*(*uint8)(unsafe.Add(a, uint32(b)+97)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto h
i:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Q + 1
	goto j
k:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	al = m.T0[ak].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	s = al
	goto l
}
func Fn24587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, j, B, C, k, D, E, o, F, G, f, H, e, p, h, I int32
	var g, q, r, i, J, s, t, u, b, c, d, v, w, l, n, K int32
	var L, x, y, z, N, O int32
	_, _ = K, N
	A = m.G0
	j = A + -64
	m.G0 = j
	B = *(*int32)(unsafe.Add(a, uint32(l4)))
	if B <= 0 {
		goto d
	}
e:
	m.G0 = j - -64
	return
d:
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	k = Fn26638(m, j, C, -1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = Fn26376(m, E, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if o != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
b:
	N = Fn26647(m, k)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		goto e
	}
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	f = Fn26376(m, G, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = f + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if 67108863 < uint32(e) {
		goto h
	}
	p = e<<6 | 4
i:
	h = Fn25405(m, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if h == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	g = h + 4
	if e == 0 {
		goto j
	}
	q = (f + 1) & 7
	if q != 0 {
		goto k
	}
	u = g
l:
	if 7 <= uint32(f&67108863) {
		goto m
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if f <= 0 {
		goto b
	}
	w = f + 1
	l = o
	n = h + 68
n:
	K = Fn26653(m, n, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	x = -64
	y = 1
	z = w - y
	if uint32(y) < uint32(z) {
		w = z
		l = l - x
		n = n - x
		goto n
	}
	goto b
h:
	p = -1
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	goto b
k:
	r = q
	i = g
o:
	J = 2
	*(*uint16)(unsafe.Add(a, uint32(i+4))) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(i))) = 24307284
	s = i - -64
	t = r - 1
	if t != 0 {
		r = t
		i = s
		goto o
	}
	u = s
	goto l
m:
	b = u
p:
	c = 2
	*(*uint16)(unsafe.Add(a, uint32(b+452))) = uint16(c)
	d = 24307284
	*(*int32)(unsafe.Add(a, uint32(b+448))) = d
	*(*uint16)(unsafe.Add(a, uint32(b+388))) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b+384))) = d
	*(*uint16)(unsafe.Add(a, uint32(b+324))) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b+320))) = d
	*(*uint16)(unsafe.Add(a, uint32(b+260))) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b+256))) = d
	*(*uint16)(unsafe.Add(a, uint32(b+196))) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b+192))) = d
	*(*uint16)(unsafe.Add(a, uint32(b+132))) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b+128))) = d
	*(*uint16)(unsafe.Add(a, uint32(b+68))) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = d
	*(*uint16)(unsafe.Add(a, uint32(b+4))) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	v = b + 512
	if v != g+e<<6 {
		b = v
		goto p
	}
	goto c
	goto c
}
func Fn24611(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, am, d, an, ao, ap, aq, ar, f, as, j, at, au, av, aw, k int32
	var ax, ay, az, aA, aB, aC, aD, F, G, aE, aF, H, I, J, K, r int32
	var aG, L, s, c, aH, b, aI, N, O, P, t, Q, R, S, u, T int32
	var v, U, w, V, W, g, i, l, X, Y, Z, x, aa, ab, y, n int32
	var ac, z, o, p, A, ad, ae, af, ag, aJ, aK, aL, B, aM, aN, C int32
	var aO, aP, ah, D, ai, aQ, h, aj, aR, q, aS, aT, aU, aV, aW, aX int32
	var aY, ak, aZ, al, e int32
	_ = aS
	E = 0
	am = m.G0
	d = am - 224
	m.G0 = d
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E < an {
		e = E
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, _consts[134]))
	if ao == 2 {
		goto g
	}
	ap = Fn26496(m, 25704364)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto g
	}
	ar = m.G0
	f = ar - 128
	m.G0 = f
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < as {
		goto h
	}
	j = Fn25405(m, 12)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if j != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, _consts[135])) = j
	au = Fn26366(m, 15808, 15809, 0, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(aw))) = au
	k = Fn26805(m, 0, 8553170, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = 23936968
	Fn26790(m, k, 8547149, f+124, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 23936896
	base.MemoryFill(m, f+12, int32(0), int32(100))
	Fn26790(m, k, 9355702, f+8, l1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn24923(m, 25, 16882)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if k == 0 {
		goto h
	}
	Fn26767(m, k)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
h:
	m.G0 = f + 128
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, _consts[136])) = aC
	Fn26497(m, 25704364)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
o:
	G = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if G < aE {
		e = G
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch aF {
	case 0:
		s = 9355702
		goto e
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 224
	return e
g:
	F = *(*int32)(unsafe.Add(a, _consts[136]))
	if F <= 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	e = 0
	goto b
a:
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto n
i:
	aH = Fn27955(m, c)
	a = m.M
	if uint32(aH) <= 156 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	e = 0
	goto b
e:
	c = s
	goto i
p:
	s = l0 + 19
	goto e
q:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if I != 0 {
		s = I
		goto e
	}
	J = 9355702
	K = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if K != 0 {
		goto s
	}
	r = J
t:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aG == 64 {
		goto u
	}
	L = r
v:
	c = L
	goto i
s:
	r = K
	goto t
u:
	L = J
	goto v
r:
	b = d - -64
	if (c^b)&3 != 0 {
		goto w
	}
	if c&3 == 0 {
		g = c
		i = b
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(N)
	if N == 0 {
		goto c
	}
	O = 1
	P = b + O
	t = c + O
	if t&3 == 0 {
		goto x
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(Q)
	if Q == 0 {
		goto c
	}
	R = 2
	S = b + R
	u = c + R
	if u&3 == 0 {
		goto y
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(T)
	if T == 0 {
		goto c
	}
	v = 3
	U = b + v
	w = c + v
	if w&v == 0 {
		goto z
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(V)
	if V == 0 {
		goto c
	}
	W = 4
	g = c + W
	i = b + W
d:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	X = -2139062144
	if (16843008-l|l)&X != X {
		z = g
		o = l
		p = i
		goto j
	}
	Y = g
	Z = l
	x = i
A:
	*(*int32)(unsafe.Add(a, uint32(x))) = Z
	aa = 4
	ab = x + aa
	y = Y + aa
	n = *(*int32)(unsafe.Add(a, uint32(y)))
	ac = -2139062144
	if (16843008-n|n)&ac == ac {
		Y = y
		Z = n
		x = ab
		goto A
	}
	z = y
	o = n
	p = ab
j:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(o)
	if o&255 == 0 {
		goto c
	}
	A = z + 1
	ad = p
B:
	ae = 1
	af = ad + ae
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(ag)
	if ag != 0 {
		A = A + ae
		ad = af
		goto B
	}
c:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aJ == 0 {
		goto C
	}
k:
	B = 0
	aM = *(*int32)(unsafe.Add(a, _consts[135]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	C = Fn26376(m, aN, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if C != 0 {
		goto D
	}
	Fn26438(m, d+8, b, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if ah != 0 {
		goto E
	}
F:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aT != 0 {
		goto G
	}
H:
	if ah == 0 {
		e = B
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aW != 0 {
		goto k
	}
	e = B
	goto b
w:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	z = c
	o = aI
	p = b
	goto j
x:
	g = t
	i = P
	goto d
y:
	g = u
	i = S
	goto d
z:
	g = w
	i = U
	goto d
C:
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[137])))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(aK)
	aL = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	goto k
D:
	if C <= 0 {
		e = B
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, _consts[135]))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ak = aY + C*100
	aZ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if aZ != -1 {
		goto I
	}
	al = 0
J:
	e = al
	goto b
E:
	D = d + 8
	ai = 157
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aQ {
		goto l
	}
	if b != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
l:
	goto F
K:
	h = *(*int32)(unsafe.Add(a, uint32(D)+52))
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	if aj == b {
		q = h
		goto f
	}
	if h <= 0 {
		q = h
		goto f
	}
	if ai < h {
		q = h
		goto f
	}
	if h != 0 {
		goto L
	}
M:
	aR = *(*int32)(unsafe.Add(a, uint32(D)+52))
	q = aR
f:
	aS = Fn26907(m, b, ai, q, l1)
	a = m.M
	goto l
L:
	base.MemoryCopy(m, b, aj, h)
	goto M
G:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn25407(m, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto H
I:
	al = ak
	goto J
}
func Fn25011(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, g, l, x, y, j, z, b, A, e, c, B, C, D, E, F int32
	var G, H, n, I, o, p, J, K, h, q, f, r, L, N, k, i int32
	var O, P, Q, s, t, R, S, T, U, V, W, X, Y, u, Z, v int32
	var aa, ab, d int32
	w = m.G0
	g = w - 16
	m.G0 = g
	l = -1
	if l0 == 0 {
		d = l
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < x {
		d = l
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	j = Fn24197(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(A)
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e < j {
		goto h
	}
	c = j | j>>31
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if B != 0 {
		goto j
	}
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(I)
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if o != -1 {
		d = o
		goto b
	}
c:
	p = -1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < J {
		d = p
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 0 < s {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c - 1
f:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if U != 0 {
		goto m
	}
	Fn25012(m, l0, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < X {
		d = p
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if u == -1 {
		goto n
	}
	v = u
o:
	Fn25006(m, Y, v, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = ab
b:
	m.G0 = g + 16
	return d
a:
	return 0
h:
	c = -1
	goto i
j:
	if c != e {
		goto p
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	Fn25006(m, F, e, g+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < H {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if n <= 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
g:
	d = -1
	goto b
p:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if C != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if D == -1 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if E+c <= e {
		goto c
	}
	goto q
k:
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if h != -1 {
		goto r
	}
	k = c
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	i = k
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	Fn25006(m, O, i, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Q != e {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -1
	goto d
r:
	q = 1
	f = h + q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(r+h<<(uint(q)%32)))))
	if L&64512 != 55296 {
		i = f
		goto e
	}
	if f == e {
		i = f
		goto e
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(r+f<<1))))
	if N&64512 != 56320 {
		i = f
		goto e
	}
	k = h + 2
	goto s
l:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if R != 0 {
		goto t
	}
	Fn25006(m, t, c+s, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto f
t:
	Fn25006(m, t, c+1, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto f
m:
	Fn25012(m, l0, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
n:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = Z
	goto o
}
func Fn25211(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, j, t, c, f, g, d, u, v, w, x, k, y, h, z int32
	var l, A, B, C, i, D, E, F, G, H, I, J, K, n, o, L int32
	var p, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var q, r, ac, ad, ae, af, ag int32
	var e int64
	_, _, _, _, _, _, _, _ = v, O, Q, U, X, Z, ac, af
	s = m.G0
	b = s - 144
	m.G0 = b
	j = Fn26640(m, l0+4, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = c
	f = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+200)) = uint16(f)
	g = 24307284
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = g
	*(*uint16)(unsafe.Add(a, uint32(l0)+136)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = g
	*(*uint16)(unsafe.Add(a, uint32(l0)+72)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	d = Fn25527(m, b+104, 9355702, c, c, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn25588(m, l1, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if x == 0 {
		goto b
	}
	k = Fn25405(m, 12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	h = Fn25862(m, k, 8475862, d, b+140)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = h
	l = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if base.B2i32(l <= 0)&base.B2i32(l != -127) != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.T0[B].(func(*base.Module, int32))(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = 0
b:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 9
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(i)
	D = Fn25403(m, b, l1, b+140)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(D)))
	G = Fn26844(m, F, b - -64, 10, b+140)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if I != 0 {
		goto f
	}
g:
	n = l0 + 196
	if G <= 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if o == -1 {
		goto c
	}
	L = Fn25711(m, 4106, o, 1)
	a = m.M
	p = Fn26638(m, b, L, -1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn26655(m, n, p)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn26647(m, p)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if S != 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+200)))
	if q < 0 {
		goto i
	}
	r = q >> 5
j:
	if r == 0 {
		goto d
	}
	ac = Fn26653(m, j, n)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
	Fn25212(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
k:
	af = Fn25523(m, d)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		m.G0 = b + 144
		return l0
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = 0
	goto k
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn25407(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto g
h:
	T = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	U = Fn25589(m, d, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if W&1 == 0 {
		goto l
	}
m:
	Z = Fn26647(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto d
l:
	X = Fn26653(m, j, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto m
i:
	r = ab
	goto j
}
func Fn25701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, i, f, u, O, P, v, Q, h, w, x, g, R, S, j, T int32
	var y, U, z, A, o, B, C, V, p, D, E, W, F, X, G, Y int32
	var q, Z, k, l, c, n, aa, ab, b, ac, H, I, ad, J, ae, af int32
	var ag, ah, ai, aj, K, r, ak, L, N, s, al, t, e int32
	if uint32(l2) <= uint32(l1) {
		e = l1
		goto a
	}
	d = l1
c:
	i = d + 2
	f = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if f&63488 != 55296 {
		goto g
	}
	v = 0
	if base.B2i32(f&1024 == v)&base.B2i32(l2 != i) == v {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if w&64512 != 56320 {
		q = h
		goto d
	}
	x = d + 4
	g = f<<10 + w - 56613888
	R = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if R <= g {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+22)))
	if T != 0 {
		goto j
	}
	y = 2040
k:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(j+g>>14<<1+y))))
	z = int32(*(*int16)(unsafe.Add(a, uint32(j+int32(uint32(g)>>8)&62+U<<1))))
	A = z & 65535
	o = int32(uint32(g) >> 4)
	B = o & 31
	if 0 <= z {
		goto l
	}
	p = 1
	D = 2
	E = j + A&32767<<(uint(p)%32) + o&24<<(uint(p)%32) + int32(uint32(B)>>(uint(D)%32))&6
	W = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	F = o & 7 << (uint(p) % 32)
	X = int32(*(*uint16)(unsafe.Add(a, uint32(E+F)+2)))
	G = W<<(uint(F+D)%32)&196608 | X
m:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = g
	l = Y
	c = x
	n = G + g&15
b:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if uint32(k) < uint32(aa) {
		e = d
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b = int32(*(*uint16)(unsafe.Add(a, uint32(ab+n<<1))))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if uint32(b) < uint32(ac) {
		e = d
		goto a
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	I = base.B2i32(uint32(H) <= uint32(b))
	if I == 0 {
		goto n
	}
	if uint32(b) < 64513 {
		e = d
		goto a
	}
	if b == 65024 {
		e = d
		goto a
	}
o:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(b) <= uint32(ag) {
		goto p
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if ah|1 == b {
		goto q
	}
	if I == 0 {
		goto r
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(aj) <= uint32(b) {
		t = base.B2i32(b == 65024) | base.B2i32(uint32(b) < 64513)
		goto e
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(K) <= uint32(b) {
		r = K
		goto f
	}
	t = base.B2i32(uint32(b&6) < 3)
e:
	if t != 0 {
		goto s
	}
	if uint32(c) < uint32(l2) {
		d = c
		goto c
	}
	e = c
a:
	return e
t:
	e = c
	goto a
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O+int32(uint32(f)>>5)&2046))))
	k = f
	l = u
	c = i
	n = P + f&63
	goto b
d:
	Z = *(*int32)(unsafe.Add(a, uint32(q)+12))
	k = f
	l = q
	c = i
	n = Z - 1
	goto b
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	q = Q
	goto d
i:
	S = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k = g
	l = h
	c = x
	n = S - 2
	goto b
j:
	y = 128
	goto k
l:
	C = 1
	V = int32(*(*uint16)(unsafe.Add(a, uint32(j+B<<(uint(C)%32)+A<<(uint(C)%32)))))
	G = V
	goto m
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	J = ad + b&65534
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ae&128 == 0 {
		e = d
		goto a
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(J-2))))
	if 256 <= uint32(af) {
		goto o
	}
	e = d
	goto a
p:
	return c
q:
	return c
u:
	if uint32(c) < uint32(l2) {
		d = c
		goto c
	}
	goto t
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(b) < uint32(r&65535) {
		goto v
	}
	L = b + H - r
w:
	N = ak + L&65534
	s = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if 511 < uint32(s) {
		goto u
	}
	if uint32(s) < 256 {
		goto x
	}
	if s&128 == 0 {
		goto y
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(N-2))))
	t = base.B2i32(uint32(al) < 256)
	goto e
r:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	r = ai
	goto f
v:
	L = b
	goto w
x:
	return c
y:
	return c
s:
	return c
}
func Fn25800(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, e, O, P, Q, R, s, S, T, t, b, c, u, U, V, f int32
	var d, v, w, g, x, y, h, i, z, A, B, C, D, k, W, j int32
	var l, E, F, X, Y, n, Z, o, aa, G, ab, ac, ad, p, H, ae int32
	var af, ag, I, q, J, K, L, ah, ai, aj, r int32
	var ak int64
	_ = W
	N = m.G0
	e = N - 16
	m.G0 = e
	if l1 < 0 {
		goto g
	}
	s = l0 + 112
	Fn26919(m, s, base.I64_extend_i32_u(l1))
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ak = Fn26918(m, s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	b = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	c = base.I32_wrap_i64(ak)
	u = e + 12
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	if t < U {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c == V {
		goto c
	}
	f = b + 24
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = f + d<<2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if c < w {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = f + g<<2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y < c {
		goto d
	}
	if c == w {
		goto h
	}
	if c == y {
		goto i
	}
	if d != g {
		goto j
	}
	E = d
k:
	F = (E - 1) & 127
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	n = f + F<<2
e:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+288)) = uint8(aa)
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if G == ab {
		goto l
	}
	I = 1
	q = (G + I) & 127
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	J = *(*int32)(unsafe.Add(a, uint32(b+q<<2)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+232)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	K = o
	L = b + q<<(uint(I)%32) + 536
m:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	*(*int32)(unsafe.Add(a, uint32(K)+236)) = ah
b:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+288)))
	if ai != 0 {
		r = -1
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	r = aj
f:
	m.G0 = e + 16
	return r
g:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+40))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		r = Q
		goto f
	}
a:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	n = x
	goto e
d:
	X = Fn25819(m, b, c, u)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto b
	}
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	n = v
	goto e
j:
	h = d
	i = g
n:
	if i < h {
		goto o
	}
	z = 0
p:
	A = 2
	B = base.I32_div_s(h+i+z, A)
	C = 127
	D = B & C
	k = *(*int32)(unsafe.Add(a, uint32(f+D<<(uint(A)%32))))
	W = base.B2i32(c < k)
	if c < k {
		goto q
	}
	j = (B + 1) & C
r:
	if c < k {
		goto s
	}
	l = i
t:
	if j != l {
		h = j
		i = l
		goto n
	}
	E = j
	goto k
o:
	z = 128
	goto p
q:
	j = h
	goto r
s:
	l = D
	goto t
l:
	ac = Fn25820(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = 1
	ae = ac ^ H
	*(*uint8)(unsafe.Add(a, uint32(p)+288)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+232)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = p
	L = b + ag<<(uint(H)%32) + 536
	goto m
}
func Fn25828(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, r, s, b, t, u, v, w, g, x, y, z, A, B, C int32
	var e, D, E, F, f, G, H, I, c, J, K, L, N, O, P, Q int32
	var R, S, T, U, h, i, V, W, X, Y, Z, j, k, aa, ab, ac int32
	var ad, ae, af, ag, ah, l, ai, n, o, d, aj int32
	var ak, al int64
	_, _, _, _ = x, E, H, K
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < r {
		goto b
	}
	if 3501 <= l2 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch s - 1 {
	case 0:
		o = l0
		goto h
	case 1:
		goto i
	default:
	}
	b = Fn25405(m, 120)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b != 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < U {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
b:
	o = 0
h:
	d = o
c:
	aj = m.G0
	m.G0 = aj + 32
	return d
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 31
	goto b
i:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = Fn25828(m, af, l1, l2+1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	l = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ai <= l {
		goto k
	}
	n = l
l:
	d = n
	goto c
m:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		goto n
	}
o:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		goto p
	}
	k = Fn25828(m, j, l1, l2+1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ab {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b
	d = b
	goto c
a:
	return 0
j:
	u = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24307284
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < v {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	g = 24
	x = Fn26653(m, b+g, l0+g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+105)) = uint8(z)
	al = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+106)))
	*(*uint8)(unsafe.Add(a, uint32(b)+106)) = uint8(C)
	e = Fn25405(m, 24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if e != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	f = Fn25405(m, 24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	c = Fn25405(m, 24)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if c != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < N {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if O == 0 {
		goto e
	}
	if c == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if P != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Q <= 0 {
		goto m
	}
	R = Fn25826(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn24872(m, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
r:
	E = Fn26996(m, e, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto s
t:
	H = Fn26996(m, f, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto u
v:
	K = Fn26996(m, c, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto w
n:
	i = Fn25828(m, h, l1, l2+1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	if !(0 < W) {
		*(*int32)(unsafe.Add(a, uint32(i)+4)) = b
		goto o
	}
	X = Fn25826(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn24872(m, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
p:
	d = b
	goto c
q:
	ac = Fn25826(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn24872(m, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
k:
	n = ag
	goto l
}
func Fn25832(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, N, z, A, O, P, Q, i, B, d, R, S, T, C, j, U int32
	var V, W, g, k, X, Y, Z, e, D, h, E, l, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, c, F, n, aj, o, f, p, ak, al, am, b int32
	var q, an, ao, ap, r, aq, ar, as, s, at, au, av, aw, G, t, ax int32
	var u, ay, az, aA, v, aB, aC, aD, w, aE, aF, aG, aH, H, aI, aJ int32
	var aK, I, aL, aM, aN, J, aO, aP, aQ, K, aR, aS, aT, x, aU, aV int32
	var aW, y, aX, aY, aZ, a0, a1, a2 int32
	_ = a0
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24039168
	z = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	A = 0
	O = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if O <= A {
		i = A
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(P+0)))
	i = Q
f:
	if i != 0 {
		goto g
	}
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if k != 0 {
		goto i
	}
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e != 0 {
		goto k
	}
l:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if c != 0 {
		goto m
	}
n:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if H != 0 {
		goto o
	}
p:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if I != 0 {
		goto q
	}
r:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if J != 0 {
		goto s
	}
t:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if K != 0 {
		goto u
	}
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if x != 0 {
		goto w
	}
x:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if y != 0 {
		goto y
	}
b:
	a0 = Fn26647(m, l0+20)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = m.G0
	m.G0 = a2 + 32
	return l0
e:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	B = i
	d = 1
z:
	R = Fn25826(m, B)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn24872(m, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	j = 0
	if d < j {
		g = j
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if U <= d {
		g = j
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(C)+12))
	W = *(*int32)(unsafe.Add(a, uint32(V+d<<2)))
	g = W
c:
	if g != 0 {
		B = g
		d = d + 1
		goto z
	}
	goto h
a:
	return 0
i:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	m.T0[Y].(func(*base.Module, int32))(m, k)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto j
k:
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if D != 0 {
		goto A
	}
B:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn25407(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn26479(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn24872(m, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto l
A:
	h = D
C:
	E = *(*int32)(unsafe.Add(a, uint32(h)+20))
	l = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if l != 0 {
		goto D
	}
E:
	Fn24872(m, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if E != 0 {
		h = E
		goto C
	}
	goto B
D:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	m.T0[ab].(func(*base.Module, int32))(m, l)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto E
m:
	F = 0
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if F < aj {
		goto F
	}
	u = n
G:
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	m.T0[az].(func(*base.Module, int32))(m, u)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if v != 0 {
		goto H
	}
I:
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if w != 0 {
		goto J
	}
K:
	Fn24872(m, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto n
F:
	o = n
	f = F
L:
	p = 0
	if f < p {
		b = p
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ak <= f {
		b = p
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+12))
	am = *(*int32)(unsafe.Add(a, uint32(al+f<<2)))
	b = am
d:
	if b != 0 {
		goto M
	}
N:
	G = f + 1
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if G < ax {
		o = t
		f = G
		goto L
	}
	u = t
	goto G
M:
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if q != 0 {
		goto O
	}
P:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r != 0 {
		goto Q
	}
R:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s != 0 {
		goto S
	}
T:
	Fn24872(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto N
O:
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	m.T0[ao].(func(*base.Module, int32))(m, q)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto P
Q:
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	m.T0[ar].(func(*base.Module, int32))(m, r)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto R
S:
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	m.T0[au].(func(*base.Module, int32))(m, s)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto T
H:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	m.T0[aC].(func(*base.Module, int32))(m, v)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto I
J:
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	m.T0[aF].(func(*base.Module, int32))(m, w)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto K
o:
	aI = Fn25826(m, H)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn24872(m, aI)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto p
q:
	aL = Fn25826(m, I)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn24872(m, aL)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto r
s:
	aO = Fn25826(m, J)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn24872(m, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto t
u:
	aR = Fn25826(m, K)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn24872(m, aR)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto v
w:
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	m.T0[aV].(func(*base.Module, int32))(m, x)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto x
y:
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	m.T0[aY].(func(*base.Module, int32))(m, y)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn26131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, E, b, F, n, o, e, G, H, I, p, J, K, q, L, i int32
	var r, N, j, s, t, u, v, f, O, P, w, x, y, Q, R, z int32
	var A, k, l, c, g, S, B, T, C, D, h int32
	var U, V, W int64
	d = 0
	E = m.G0
	b = E - 1040
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = l1
	if l5 == d {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < F {
		h = d
		goto c
	}
	if l0 == 0 {
		goto a
	}
	if l2 < 0 {
		goto a
	}
	n = 0
	if base.B2i32(l1 == n)&base.B2i32(l2 != n) != 0 {
		goto a
	}
	if l4 < -1 {
		goto a
	}
	if l3 != 0 {
		goto e
	}
	if l4 == 0 {
		goto e
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	h = d
c:
	m.G0 = b + 1040
	return h
g:
	h = d
	goto c
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o != 17868 {
		goto h
	}
i:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+253)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = -1
	*(*uint16)(unsafe.Add(a, uint32(l0)+63)) = uint16(p)
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	K = *(*int32)(unsafe.Add(a, uint32(J)+20))
	q = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if q != 0 {
		goto j
	}
k:
	if l4 == -1 {
		goto l
	}
	j = l4
m:
	if j <= 0 {
		goto n
	}
	s = l3 + j<<1
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = 0
	if l2 != 0 {
		goto o
	}
	f = d
p:
	Fn26132(m, l0, b+1032, l1+f, b+1028, s, 1, b+1036)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	w = P - l1
	x = *(*int32)(unsafe.Add(a, uint32(b)+1036))
	if x == 15 {
		goto q
	}
	k = w
	l = x
r:
	if l <= 0 {
		c = k
		g = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = l
	c = k
	g = f
f:
	if l5 == 0 {
		goto b
	}
	if c < 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < S {
		goto b
	}
	if c < g {
		goto s
	}
	if g == c {
		goto t
	}
	C = 15
u:
	D = C
v:
	*(*int32)(unsafe.Add(a, uint32(l5))) = D
b:
	h = c
	goto c
h:
	U = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = e
	G = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	V = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.T0[o].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, H, b, e, e, e, 3, b+1036)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto i
	}
d:
	return 0
j:
	m.T0[q].(func(*base.Module, int32, int32))(m, l0, 2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	goto k
l:
	i = 0
w:
	r = i + 2
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l3+i))))
	if N != 0 {
		i = r
		goto w
	}
	j = (r - 2) >> 1
	goto m
n:
	c = 0
	g = l2
	goto f
o:
	if 2147483648 < uint32(l1) {
		goto x
	}
	t = l1 + 2147483647
y:
	u = t - l1
	if l2 < u {
		goto z
	}
	v = u
A:
	f = v
	goto p
x:
	t = -1
	goto y
z:
	v = l2
	goto A
q:
	y = w
B:
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = b
	Fn26132(m, l0, b+1032, b+1024, b+1028, s, 1, b+1036)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	z = R - b + y
	A = *(*int32)(unsafe.Add(a, uint32(b)+1036))
	if A == 15 {
		y = z
		goto B
	}
	k = z
	l = A
	goto r
s:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+c))) = uint8(B)
	T = *(*int32)(unsafe.Add(a, uint32(l5)))
	if T == -124 {
		D = B
		goto v
	}
	goto b
t:
	C = -124
	goto u
}
func Fn26315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, t, d, i, e, f, j, u, c, k, v, w, x, b, y, o int32
	var p, z, l, q, g, h, A, B, C, n, r int32
	s = *(*int32)(unsafe.Add(a, uint32(l4)))
	if s <= 0 {
		goto e
	}
	r = 0
f:
	return r
e:
	if l3 <= 0 {
		goto a
	}
	if uint32(l1-3) < 4294967292 {
		goto a
	}
	if uint32(l0-2) < 4294967293 {
		goto a
	}
	if l2&3 == 0 {
		goto g
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	return 0
g:
	if uint32(l3) <= 15 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if t != 1416784179 {
		goto i
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if d&56 != 0 {
		goto b
	}
	i = int32(uint32(d)>>6) & 3
	if 1 < uint32(i) {
		goto b
	}
	e = d & 7
	if uint32(e) < 3 {
		goto j
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	return 0
j:
	f = 0
	if base.B2i32(base.B2i32(l1 != e)&base.B2i32(f <= l1) == f)&(base.B2i32(l0 == i)|base.B2i32(l0 < f)) == f {
		goto k
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+6)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+8)))
	c = u | d<<4&983040
	switch e {
	case 0:
		goto l
	case 1:
		goto m
	default:
		k = c
	}
c:
	if uint32(l3) < uint32(k+(j<<1+16)) {
		goto n
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+14)))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+12)))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+10)))
	b = Fn25405(m, 40)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto o
	}
	if b == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(i)
	p = v << 9
	z = int32(uint32(p+3584) >> 12)
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(o)
	l = d<<8&983040 | w
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(x)
	q = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	g = q + j<<1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	if uint32(l) < uint32(c) {
		goto q
	}
	h = c - 2
r:
	switch e - 1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(g+h<<1))))
	n = A
d:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	r = b
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	return 0
m:
	k = c << 2
	goto c
l:
	k = c << 1
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	return 0
o:
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	return 0
q:
	h = l
	goto r
t:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h+g))))
	n = C
	goto d
s:
	B = *(*int32)(unsafe.Add(a, uint32(g+h<<2)))
	n = B
	goto d
}
func Fn26971(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, n, g, o, p, q, r, s, t, d, u, h, v, w, x int32
	var i, y, z, A, j, B, C, e, D, E, b, F, G, H, I, J int32
	var K, k, f, L, N int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)))
		if uint32(l1) <= 55295 {
			n = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(l1)>>4)&268435454))))
			d = l1&31 + n<<2
		} else {
			if uint32(l1) <= 65535 {
				if uint32(l1) < 56320 {
					g = 640
				} else {
					g = 0
				}
				o = int32(*(*uint16)(unsafe.Add(a, uint32(c+g+int32(uint32(l1)>>4)&268435454))))
				d = l1&31 + o<<2
			} else {
				if 1114112 <= uint32(l1) {
					p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
					d = p + 128
				} else {
					q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
					if q <= l1 {
						r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
						d = r
					} else {
						s = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(l1)>>10)&4194302)+uint32(_consts[143]))))
						t = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(l1)>>4)&126+s<<1))))
						d = l1&31 + t<<2
					}
				}
			}
		}
		u = int32(*(*uint16)(unsafe.Add(a, uint32(c+d<<1))))
		return u
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		if uint32(l1) <= 55295 {
			v = *(*int32)(unsafe.Add(a, uint32(l0)))
			w = int32(*(*uint16)(unsafe.Add(a, uint32(v+int32(uint32(l1)>>4)&268435454))))
			e = l1&31 + w<<2
		} else {
			if uint32(l1) <= 65535 {
				x = *(*int32)(unsafe.Add(a, uint32(l0)))
				if uint32(l1) < 56320 {
					i = 640
				} else {
					i = 0
				}
				y = int32(*(*uint16)(unsafe.Add(a, uint32(x+i+int32(uint32(l1)>>4)&268435454))))
				e = l1&31 + y<<2
			} else {
				if 1114111 < uint32(l1) {
					e = 128
				} else {
					z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
					if z <= l1 {
						A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
						e = A
					} else {
						j = *(*int32)(unsafe.Add(a, uint32(l0)))
						B = int32(*(*uint16)(unsafe.Add(a, uint32(j+int32(uint32(l1)>>10)&4194302)+uint32(_consts[143]))))
						C = int32(*(*uint16)(unsafe.Add(a, uint32(j+int32(uint32(l1)>>4)&126+B<<1))))
						e = l1&31 + C<<2
					}
				}
			}
		}
		D = *(*int32)(unsafe.Add(a, uint32(h+e<<2)))
		return D
	}
	if 1114112 <= uint32(l1) {
		E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		return E
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	F = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	if F <= l1 {
		G = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
		H = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
		I = *(*int32)(unsafe.Add(a, uint32(G+H<<2-16)))
		return I
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	if l1&2096128 == 55296 {
		k = int32(uint32(l1)>>5) + 320
	} else {
		K = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l1)>>9)&8388604)))
		k = K + int32(uint32(l1)>>5)&63
	}
	f = 2
	L = *(*int32)(unsafe.Add(a, uint32(b+k<<(uint(f)%32)+2176)))
	N = *(*int32)(unsafe.Add(a, uint32(J+L<<(uint(f)%32)+l1&31<<(uint(f)%32))))
	return N
}
func Fn27237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var P, c, o, b, Q, R, S, T, U, V, W, X, Y, p, q, r int32
	var s, t, u, v, w, x, y, Z, aa, ab, ac, ad, ae, h, e, d int32
	var af, f, ag, ah, z, A, ai, aj, ak, B, C, al, am, an, D, E int32
	var ao, ap, aq, i, j, g, F, k, ar, as, at, l, G, H, au, I int32
	var J, K, L, N, O, av, n int32
	P = m.G0
	c = P - 80
	m.G0 = c
	o = Fn27955(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 16777216
	b = Fn27297(m, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	R = Fn27298(m, b, l0, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R < 0 {
		goto b
	}
	T = Fn27299(m, b, l3, l4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T < 0 {
		goto b
	}
	V = Fn27299(m, b, c+76, 4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V < 0 {
		goto b
	}
	X = Fn27300(m, b, c, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if 0 <= X {
		goto g
	}
b:
	if b == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p != 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == 1 {
		goto j
	}
	r = 8511821
k:
	if q == 2 {
		goto l
	}
	s = r
m:
	t = s
n:
	u = t
o:
	*(*int32)(unsafe.Add(a, uint32(l7))) = u
p:
	Fn27301(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	n = -1
d:
	m.G0 = c + 80
	return n
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 8397341
	n = -1
	goto d
g:
	v = 0
	w = base.B2i32(l2 == v)
	if w == v {
		goto q
	}
r:
	if 2 <= l5 {
		goto s
	}
t:
	Fn27301(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	n = 0
	goto d
h:
	u = 8397341
	goto o
i:
	t = p
	goto n
j:
	r = 8711214
	goto k
l:
	s = 8805110
	goto m
q:
	base.MemoryCopy(m, l6, c, l2)
	goto r
c:
	if b == 0 {
		goto u
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if I != 0 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if J == 1 {
		goto w
	}
	K = 8511821
x:
	if J == 2 {
		goto y
	}
	L = K
z:
	N = L
A:
	O = N
B:
	*(*int32)(unsafe.Add(a, uint32(l7))) = O
	goto p
s:
	x = l2 & 3
	y = 1
C:
	Z = Fn27298(m, b, l0, o)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z < 0 {
		goto c
	}
	ab = Fn27299(m, b, c, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab < 0 {
		goto c
	}
	ad = Fn27300(m, b, c+32, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad < 0 {
		goto c
	}
	if l2 <= 0 {
		goto e
	}
	h = 0
	if base.B2i32(uint32(l2) < 4) == h {
		goto D
	}
	j = h
E:
	g = j + l6
	F = x
	k = c + 32 + j
F:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	at = ar ^ as
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(at)
	l = 1
	G = F - l
	if G != 0 {
		g = g + l
		F = G
		k = k + l
		goto F
	}
e:
	if w == 0 {
		goto G
	}
H:
	H = y + 1
	if H != l5 {
		y = H
		goto C
	}
	goto t
D:
	e = h
I:
	d = e + l6
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	f = c + 32 + e
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ah = af ^ ag
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ah)
	z = 1
	A = d + z
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f+z))))
	ak = ai ^ aj
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(ak)
	B = 2
	C = d + B
	al = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f+B))))
	an = al ^ am
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(an)
	D = 3
	E = d + D
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f+D))))
	aq = ao ^ ap
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aq)
	i = e + 4
	if l2&2147483644 != i {
		e = i
		goto I
	}
	if x == 0 {
		goto e
	}
	j = i
	goto E
G:
	base.MemoryCopy(m, c, c+32, l2)
	goto H
u:
	O = 8397341
	goto B
v:
	N = I
	goto A
w:
	K = 8711214
	goto x
y:
	L = 8805110
	goto z
}
func Fn27857(m *base.Module, l0 float32) float32 {
	var h, c, n, i, b, o int32
	var p, f, g, q, a, j, r, e, s, t, u, d, v, w, k, x float32
	var y, z, l float32
	h = base.I32_reinterpret_f32(l0)
	c = h & 2147483647
	if 1100331076 <= uint32(c) {
		goto d
	}
	if uint32(c) < 1051816473 {
		goto e
	}
	if 1065686417 < uint32(c) {
		goto a
	}
	if 0 <= h {
		goto f
	}
	i = -1
	f = float32(-9.058001e-06)
	g = base.F32_add(l0, float32(0.6931381))
b:
	q = base.F32_sub(g, f)
	a = q
	b = i
	j = base.F32_sub(base.F32_sub(g, q), f)
g:
	r = base.F32_mul(a, float32(0.5))
	e = base.F32_mul(a, r)
	s = base.F32_add(base.F32_mul(e, base.F32_add(base.F32_mul(e, float32(0.001580717)), float32(-0.033333212))), float32(1))
	t = base.F32_sub(float32(3), base.F32_mul(s, r))
	u = base.F32_mul(e, base.F32_div(base.F32_sub(s, t), base.F32_sub(float32(6), base.F32_mul(a, t))))
	if b == 0 {
		goto h
	}
	d = base.F32_sub(base.F32_sub(base.F32_mul(a, base.F32_sub(u, j)), j), e)
	switch b + 1 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	o = b << 23
	w = base.F32_reinterpret_i32(o + 1065353216)
	if 57 <= uint32(b) {
		goto k
	}
	y = base.F32_reinterpret_i32(1065353216 - o)
	if uint32(b) <= 22 {
		goto l
	}
	z = base.F32_add(base.F32_sub(a, base.F32_add(d, y)), float32(1))
m:
	l = base.F32_mul(z, w)
c:
	return l
e:
	if uint32(c) < 855638016 {
		l = l0
		goto c
	}
	a = l0
	b = 0
	j = float32(0)
	goto g
a:
	n = base.I32_trunc_sat_f32_s(base.F32_add(base.F32_mul(l0, float32(1.442695)), base.F32_copysign(float32(0.5), l0)))
	p = base.F32_convert_i32_s(n)
	i = n
	f = base.F32_mul(p, float32(9.058001e-06))
	g = base.F32_add(l0, base.F32_mul(p, float32(-0.6931381)))
	goto b
d:
	if 2139095040 < uint32(c) {
		l = l0
		goto c
	}
	if h < 0 {
		goto n
	}
	if uint32(c) < 1118925336 {
		goto a
	}
	return base.F32_mul(l0, float32(1.7014118e+38))
n:
	return float32(-1)
f:
	i = 1
	f = float32(9.058001e-06)
	g = base.F32_add(l0, float32(-0.6931381))
	goto b
h:
	return base.F32_sub(a, base.F32_sub(base.F32_mul(a, u), e))
j:
	if base.F32_lt(a, float32(-0.25)) != 0 {
		goto o
	}
	v = base.F32_sub(a, d)
	return base.F32_add(base.F32_add(v, v), float32(1))
i:
	return base.F32_add(base.F32_mul(base.F32_sub(a, d), float32(0.5)), float32(-0.5))
o:
	return base.F32_mul(base.F32_sub(d, base.F32_add(a, float32(0.5))), float32(-2))
k:
	k = base.F32_add(base.F32_sub(a, d), float32(1))
	if b == 128 {
		goto p
	}
	x = base.F32_mul(k, w)
q:
	return base.F32_add(x, float32(-1))
p:
	x = base.F32_mul(base.F32_add(k, k), float32(1.7014118e+38))
	goto q
l:
	z = base.F32_add(base.F32_sub(float32(1), y), base.F32_sub(a, d))
	goto m
}
func Fn27876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, ax, b, w, G, ay, H, I, J, q, K, r, az, c, l, aA int32
	var L, n, x, y, N, O, P, aB, Q, R, S, T, z, aC, U, V int32
	var W, aD, X, o, i, Y, s, Z, A, aa, k, ab, aE, t, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, d, aU, ac int32
	var aV, aW, aX, aY, ad, aZ, a0, a1, a2, ae, a3, a4, a5, af, f, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, e, bj, ag, bk int32
	var bl, bm, bn, ah, bo, bp, bq, br, ai, bs, bt, bu, aj, g, ak, h int32
	var B, C, al, am, an, bv, ao, ap, aq, ar, D, bw, as, at, au, bx int32
	var av, p, j, by, E, aw, u, v int32
	F = 0
	ax = m.G0
	b = ax - 32
	m.G0 = b
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if w == 94 {
		goto q
	}
	if w == 33 {
		goto q
	}
	G = 1
	H = w
	I = G
	J = F
	q = l0 + G
v:
	K = H & 255
	if K != 45 {
		goto w
	}
	if l1 == 45 {
		goto g
	}
	r = q + 1
r:
	az = int32(*(*int8)(unsafe.Add(a, uint32(r-1))))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = az
	c = r
s:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch l - 91 {
	case 0:
		goto x
	case 1:
		goto t
	case 2:
		v = J
		goto l
	default:
	}
	if l != 45 {
		goto t
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aA == 93 {
		goto m
	}
	L = 0
	n = c + 1
	if n == L {
		goto y
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	y = base.I32_extend8_s(x)
	if 0 <= y {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, _consts[44]))
	if N != 0 {
		goto A
	}
	O = 25709480
	*(*int32)(unsafe.Add(a, _consts[44])) = O
	P = O
B:
	aB = *(*int32)(unsafe.Add(a, uint32(P)))
	if aB == 0 {
		goto C
	}
	Q = x - 194
	if 50 < uint32(Q) {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[147])))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	T = int32(uint32(S) >> 3)
	if 7 < uint32(T-16|(T+R>>26)) {
		goto n
	}
	z = S - 128 | R<<6
	if 0 <= z {
		goto D
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	U = aC - 128
	if 63 < uint32(U) {
		goto n
	}
	V = z << 6
	W = U | V
	if 0 <= V {
		goto E
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	X = aD - 128
	if 63 < uint32(X) {
		goto n
	}
	if b == 0 {
		o = 4
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = X | W<<6
	i = 4
h:
	if i < 0 {
		v = L
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if s <= Y {
		goto F
	}
G:
	c = c + i
	goto s
q:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	H = ay
	I = F
	J = 1
	q = l0 + 2
	goto v
l:
	m.G0 = b + 32
	return v
g:
	v = I
	goto l
w:
	if K != 93 {
		r = q
		goto r
	}
	if l1 == 93 {
		goto g
	}
	r = q + 1
	goto r
o:
	c = u + 1
	goto s
u:
	if E == l1 {
		goto g
	}
	if E == l2 {
		goto g
	}
	u = aw
	goto o
H:
	ak = 0
	h = b + 28
	if c == ak {
		goto I
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	C = base.I32_extend8_s(B)
	if 0 <= C {
		goto J
	}
	al = *(*int32)(unsafe.Add(a, _consts[44]))
	if al != 0 {
		goto K
	}
	am = 25709480
	*(*int32)(unsafe.Add(a, _consts[44])) = am
	an = am
L:
	bv = *(*int32)(unsafe.Add(a, uint32(an)))
	if bv == 0 {
		goto M
	}
	ao = B - 194
	if 50 < uint32(ao) {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao<<2)+uint32(_consts[147])))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ar = int32(uint32(aq) >> 3)
	if 7 < uint32(ar-16|(ar+ap>>26)) {
		goto p
	}
	D = aq - 128 | ap<<6
	if 0 <= D {
		goto N
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	as = bw - 128
	if 63 < uint32(as) {
		goto p
	}
	at = D << 6
	au = as | at
	if 0 <= at {
		goto O
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	av = bx - 128
	if 63 < uint32(av) {
		goto p
	}
	if h == 0 {
		p = 4
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = av | au<<6
	j = 4
i:
	if j < 0 {
		v = ak
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+28))
	E = by
	aw = j + c - 1
	goto u
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	E = l
	aw = c
	goto u
t:
	if base.I32_extend8_s(l) < 0 {
		goto H
	}
	goto m
x:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aa = A - 46
	if 15 < uint32(aa) {
		goto m
	}
	if int32(1)<<(uint(aa)%32)&36865 == 0 {
		goto m
	}
	k = 0
P:
	ab = k + c
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ab+2))))
	if A == aE {
		goto Q
	}
R:
	k = k + 1
	goto P
y:
	i = 0
	goto h
j:
	i = o
	goto h
n:
	*(*int32)(unsafe.Add(a, _consts[41])) = 25
	o = -1
	goto j
z:
	if b != 0 {
		goto S
	}
T:
	i = base.B2i32(y != 0)
	goto h
S:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	goto T
A:
	P = N
	goto B
C:
	if b == 0 {
		o = 1
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = y & 57343
	i = 1
	goto h
D:
	if b == 0 {
		o = 2
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	i = 2
	goto h
E:
	if b == 0 {
		o = 3
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	i = 3
	goto h
F:
	Z = Y - s
	if uint32(l1-s) <= uint32(Z) {
		goto g
	}
	if uint32(l2-s) <= uint32(Z) {
		goto g
	}
	goto G
U:
	if A != 58 {
		u = t
		goto o
	}
	if 15 < k {
		u = t
		goto o
	}
	if k != 0 {
		goto V
	}
W:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(k+b))) = uint8(aG)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch aH - 97 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	default:
	case 6:
		goto ab
	case 11:
		goto ac
	case 15:
		goto ad
	case 18:
		goto ae
	case 20:
		goto af
	case 23:
		goto ag
	}
e:
	d = 0
a:
	switch d - 1 {
	case 0:
		goto ah
	case 1:
		goto ai
	case 2:
		goto aj
	case 3:
		goto ak
	case 4:
		goto al
	case 5:
		goto am
	case 6:
		goto an
	case 7:
		goto ao
	case 8:
		goto ap
	case 9:
		goto aq
	case 10:
		goto ar
	case 11:
		goto as
	default:
		af = 0
	}
at:
	f = af
c:
	if f != 0 {
		goto g
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch a6 - 97 {
	case 0:
		goto au
	case 1:
		goto av
	case 2:
		goto aw
	case 3:
		goto ax
	default:
	case 6:
		goto ay
	case 11:
		goto az
	case 15:
		goto aA
	case 18:
		goto aB
	case 20:
		goto aC
	case 23:
		goto aD
	}
f:
	e = 0
b:
	switch e - 1 {
	case 0:
		goto aE
	case 1:
		goto aF
	case 2:
		goto aG
	case 3:
		goto aH
	case 4:
		goto aI
	case 5:
		goto aJ
	case 6:
		goto aK
	case 7:
		goto aL
	case 8:
		goto aM
	case 9:
		goto aN
	case 10:
		goto aO
	case 11:
		goto aP
	default:
		aj = 0
	}
aQ:
	g = aj
d:
	if g != 0 {
		goto g
	}
	u = t
	goto o
Q:
	t = ab + 3
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aF == 93 {
		goto U
	}
	goto R
V:
	base.MemoryCopy(m, b, c+2, k)
	goto W
ag:
	aT = Fn27948(m, b, 24628594)
	a = m.M
	if aT != 0 {
		goto e
	}
	d = 12
	goto a
af:
	aS = Fn27948(m, b, 24628588)
	a = m.M
	if aS != 0 {
		goto e
	}
	d = 11
	goto a
ae:
	aR = Fn27948(m, b, 24628582)
	a = m.M
	if aR != 0 {
		goto e
	}
	d = 10
	goto a
ad:
	aP = Fn27948(m, b, 24628570)
	a = m.M
	if aP == 0 {
		goto aR
	}
	aQ = Fn27948(m, b, 24628576)
	a = m.M
	if aQ != 0 {
		goto e
	}
	d = 9
	goto a
ac:
	aO = Fn27948(m, b, 24628564)
	a = m.M
	if aO != 0 {
		goto e
	}
	d = 7
	goto a
ab:
	aN = Fn27948(m, b, 24628558)
	a = m.M
	if aN != 0 {
		goto e
	}
	d = 6
	goto a
aa:
	aM = Fn27948(m, b, 24628552)
	a = m.M
	if aM != 0 {
		goto e
	}
	d = 5
	goto a
Z:
	aL = Fn27948(m, b, 24628546)
	a = m.M
	if aL != 0 {
		goto e
	}
	d = 4
	goto a
Y:
	aK = Fn27948(m, b, 24628540)
	a = m.M
	if aK != 0 {
		goto e
	}
	d = 3
	goto a
X:
	aI = Fn27948(m, b, 24628528)
	a = m.M
	if aI == 0 {
		goto aS
	}
	aJ = Fn27948(m, b, 24628534)
	a = m.M
	if aJ != 0 {
		goto e
	}
	d = 2
	goto a
aS:
	d = 1
	goto a
aR:
	d = 8
	goto a
as:
	a5 = Fn27805(m, l1)
	a = m.M
	af = a5
	goto at
ar:
	a4 = Fn27865(m, l1)
	a = m.M
	f = base.B2i32(a4 != l1)
	goto c
aq:
	a3 = Fn27869(m, l1)
	a = m.M
	f = a3
	goto c
ap:
	if uint32(l1) <= 131071 {
		goto aT
	}
	ae = 0
aU:
	f = ae
	goto c
ao:
	a0 = Fn27870(m, l1)
	a = m.M
	f = a0
	goto c
an:
	aZ = Fn27867(m, l1)
	a = m.M
	f = base.B2i32(aZ != l1)
	goto c
am:
	aX = Fn27869(m, l1)
	a = m.M
	if aX != 0 {
		goto aV
	}
	aY = Fn27870(m, l1)
	a = m.M
	ad = base.B2i32(aY != 0)
aW:
	f = ad
	goto c
al:
	f = base.B2i32(uint32(l1-48) < 10)
	goto c
ak:
	f = base.B2i32(uint32(l1) < 32) | base.B2i32(uint32(l1-127) < 33) | base.B2i32(l1&-2 == 8232) | base.B2i32(uint32(l1-65529) < 3)
	goto c
aj:
	aW = Fn27798(m, l1)
	a = m.M
	f = aW
	goto c
ai:
	aV = Fn27868(m, l1)
	a = m.M
	f = aV
	goto c
ah:
	if 10 <= uint32(l1-48) {
		goto aX
	}
	ac = 1
aY:
	f = ac
	goto c
aX:
	aU = Fn27868(m, l1)
	a = m.M
	ac = base.B2i32(aU != 0)
	goto aY
aV:
	ad = 0
	goto aW
aT:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1)>>8))+uint32(_consts[148]))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1)>>3)&31|a1<<5)+uint32(_consts[148]))))
	ae = int32(uint32(a2)>>(uint(l1&7)%32)) & 1
	goto aU
aD:
	bi = Fn27948(m, b, 24628594)
	a = m.M
	if bi != 0 {
		goto f
	}
	e = 12
	goto b
aC:
	bh = Fn27948(m, b, 24628588)
	a = m.M
	if bh != 0 {
		goto f
	}
	e = 11
	goto b
aB:
	bg = Fn27948(m, b, 24628582)
	a = m.M
	if bg != 0 {
		goto f
	}
	e = 10
	goto b
aA:
	be = Fn27948(m, b, 24628570)
	a = m.M
	if be == 0 {
		goto aZ
	}
	bf = Fn27948(m, b, 24628576)
	a = m.M
	if bf != 0 {
		goto f
	}
	e = 9
	goto b
az:
	bd = Fn27948(m, b, 24628564)
	a = m.M
	if bd != 0 {
		goto f
	}
	e = 7
	goto b
ay:
	bc = Fn27948(m, b, 24628558)
	a = m.M
	if bc != 0 {
		goto f
	}
	e = 6
	goto b
ax:
	bb = Fn27948(m, b, 24628552)
	a = m.M
	if bb != 0 {
		goto f
	}
	e = 5
	goto b
aw:
	ba = Fn27948(m, b, 24628546)
	a = m.M
	if ba != 0 {
		goto f
	}
	e = 4
	goto b
av:
	a9 = Fn27948(m, b, 24628540)
	a = m.M
	if a9 != 0 {
		goto f
	}
	e = 3
	goto b
au:
	a7 = Fn27948(m, b, 24628528)
	a = m.M
	if a7 == 0 {
		goto a0
	}
	a8 = Fn27948(m, b, 24628534)
	a = m.M
	if a8 != 0 {
		goto f
	}
	e = 2
	goto b
a0:
	e = 1
	goto b
aZ:
	e = 8
	goto b
aP:
	bu = Fn27805(m, l2)
	a = m.M
	aj = bu
	goto aQ
aO:
	bt = Fn27865(m, l2)
	a = m.M
	g = base.B2i32(bt != l2)
	goto d
aN:
	bs = Fn27869(m, l2)
	a = m.M
	g = bs
	goto d
aM:
	if uint32(l2) <= 131071 {
		goto a1
	}
	ai = 0
a2:
	g = ai
	goto d
aL:
	bp = Fn27870(m, l2)
	a = m.M
	g = bp
	goto d
aK:
	bo = Fn27867(m, l2)
	a = m.M
	g = base.B2i32(bo != l2)
	goto d
aJ:
	bm = Fn27869(m, l2)
	a = m.M
	if bm != 0 {
		goto a3
	}
	bn = Fn27870(m, l2)
	a = m.M
	ah = base.B2i32(bn != 0)
a4:
	g = ah
	goto d
aI:
	g = base.B2i32(uint32(l2-48) < 10)
	goto d
aH:
	g = base.B2i32(uint32(l2) < 32) | base.B2i32(uint32(l2-127) < 33) | base.B2i32(l2&-2 == 8232) | base.B2i32(uint32(l2-65529) < 3)
	goto d
aG:
	bl = Fn27798(m, l2)
	a = m.M
	g = bl
	goto d
aF:
	bk = Fn27868(m, l2)
	a = m.M
	g = bk
	goto d
aE:
	if 10 <= uint32(l2-48) {
		goto a5
	}
	ag = 1
a6:
	g = ag
	goto d
a5:
	bj = Fn27868(m, l2)
	a = m.M
	ag = base.B2i32(bj != 0)
	goto a6
a3:
	ah = 0
	goto a4
a1:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l2)>>8))+uint32(_consts[148]))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l2)>>3)&31|bq<<5)+uint32(_consts[148]))))
	ai = int32(uint32(br)>>(uint(l2&7)%32)) & 1
	goto a2
I:
	j = 0
	goto i
k:
	j = p
	goto i
p:
	*(*int32)(unsafe.Add(a, _consts[41])) = 25
	p = -1
	goto k
J:
	if h != 0 {
		goto a7
	}
a8:
	j = base.B2i32(C != 0)
	goto i
a7:
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	goto a8
K:
	an = al
	goto L
M:
	if h == 0 {
		p = 1
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C & 57343
	j = 1
	goto i
N:
	if h == 0 {
		p = 2
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	j = 2
	goto i
O:
	if h == 0 {
		p = 3
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	j = 3
	goto i
}
func Fn27969(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, t, f, g, h, i, j, u, k, l, v, n, w int32
	var o, p, q, x, r, y, s, z int32
	var A, B, C, D, E, F, G, H, I, J, K, L, N, O, P int64
	var Q float64
	switch l1 - 9 {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 6:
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
	case 12:
		goto m
	case 13:
		goto n
	case 14:
		goto o
	case 15:
		goto p
	case 16:
		goto q
	case 17:
		goto r
	default:
	}
s:
	return
a:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = s + 4
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	goto s
r:
	Fn27971(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = (x + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = r + 8
	Q = *(*float64)(unsafe.Add(a, uint32(r)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = Q
	return
p:
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = q + 4
	P = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	return
o:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = p + 4
	O = int64(*(*int32)(unsafe.Add(a, uint32(p))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	return
n:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = (w + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = o + 8
	N = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	return
m:
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = (v + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = n + 8
	L = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	return
l:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l + 4
	K = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	return
k:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = (u + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = k + 8
	J = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	return
j:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = j + 4
	I = int64(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	return
i:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = i + 4
	H = int64(*(*int8)(unsafe.Add(a, uint32(i))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	return
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 4
	G = int64(*(*uint16)(unsafe.Add(a, uint32(h))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	return
g:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 4
	F = int64(*(*int16)(unsafe.Add(a, uint32(g))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	return
d:
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = (t + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 8
	E = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = e + 4
	D = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	return
e:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + 4
	C = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = c + 4
	B = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 4
	A = int64(*(*int32)(unsafe.Add(a, uint32(b))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	return
t:
	return
}
