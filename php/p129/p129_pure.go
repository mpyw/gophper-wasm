//go:build !arm64 && !amd64

package p129

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p128"
	"unsafe"
)

func Fn109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, l, n, o, p, q, r, s, b, c, t, u, v, e, w, x int32
	var y, z, A, B, C, D, f, E, F, G, H, I, J, K, L, g int32
	var N, O, P, Q, R, S, h, T, U, V, i, W, X, Y, Z, aa int32
	var j, ab, k, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int64
	_, _, _, _ = x, F, O, U
	d = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch l - 3 {
	case 0:
		goto e
	default:
		b = d
	case 2:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 8:
		goto i
	case 13:
		goto j
	case 15:
		goto k
	}
c:
	c = b
d:
	if c == 0 {
		goto a
	}
	switch l2 {
	case 0, 3:
		goto l
	default:
	}
	Fn10061(m, 8878646, l1+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	return 25636024
a:
	ad = Fn11550(m, l0, l1, l2, l3, l4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	return ad
j:
	al = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	am = *(*int64)(unsafe.Add(a, uint32(l1+24)))
	b = base.B2i32(al^6874010861743337065|(am^7310575178854198885) == 0)
	goto c
k:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aj = *(*int64)(unsafe.Add(a, uint32(l1+24)))
	ak = int64(*(*uint16)(unsafe.Add(a, uint32(l1+32))))
	c = base.B2i32(ai^6874010861743337065|(aj^7017839073089909875)|(ak^25972) == 0)
	goto d
i:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int64)(unsafe.Add(a, uint32(l1+19)))
	if ag^7954890152741135730|(ah^8315161612809040501) != 0 {
		b = d
		goto c
	}
	c = 1
	goto d
h:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if af != 7809653462537629289 {
		b = d
		goto c
	}
	c = 1
	goto d
e:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1+18))))
	if r^28261|(s^100) != 0 {
		b = d
		goto c
	}
	c = 1
	goto d
g:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l1+19)))
	if p^1920103779|(q^1953391986) != 0 {
		b = d
		goto c
	}
	c = 1
	goto d
f:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1+20))))
	if n^1918989427|(o^116) != 0 {
		b = d
		goto c
	}
	c = 1
	goto d
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch t - 3 {
	case 0:
		goto m
	default:
		goto a
	case 2:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 8:
		goto q
	case 13:
	case 15:
		goto r
	}
	at = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	au = *(*int64)(unsafe.Add(a, uint32(l1+24)))
	if at^6874010861743337065|(au^7310575178854198885) != 0 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0-6))))
	if ab != 0 {
		goto s
	}
	k = 2
t:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = k
	return l4
r:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	ar = *(*int64)(unsafe.Add(a, uint32(l1+24)))
	as = int64(*(*uint16)(unsafe.Add(a, uint32(l1+32))))
	if aq^6874010861743337065|(ar^7017839073089909875)|(as^25972) != 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0-7))))
	if aa != 0 {
		goto u
	}
	j = 2
v:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = j
	return l4
q:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	ap = *(*int64)(unsafe.Add(a, uint32(l1+19)))
	if ao^7954890152741135730|(ap^8315161612809040501) != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l4))) = Z
	return l4
p:
	an = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if an != 7809653462537629289 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	if h != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 1
	return l4
m:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1+18))))
	if K^28261|(L^100) != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0-20)))
	if g != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 1
	return l4
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l1+19)))
	if C^1920103779|(D^1953391986) != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	if f != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 1
	return l4
n:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1+20))))
	if u^1918989427|(v^116) != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 1
		return l4
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	x = Fn9569(m, l4, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	A = Fn322(m, e)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		*(*int32)(unsafe.Add(a, uint32(z-8))) = A
		return l4
	}
b:
	return 0
y:
	E = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	F = Fn9569(m, l4, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l4)))
	I = Fn322(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(H-8))) = I
	return l4
x:
	N = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	O = Fn9569(m, l4, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l4)))
	R = Fn322(m, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(Q-8))) = R
	return l4
w:
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	U = Fn9569(m, l4, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	W = Fn325(m, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(i-8))) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(i-16))) = W
	return l4
u:
	j = 3
	goto v
s:
	k = 3
	goto t
}
func Fn300(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, L, N, g, O, h, P, i, Q, j, R, k, S, l, T, n int32
	var U, c, o, V, d, p, W int32
	var q, X, r, s, t, Y, u, v, w, Z, x, y, z, aa, A, B int64
	var C, ab, D, E, F, ac, G, H, I, ad, J, K, e, ae, f int64
	b = Fn302(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch N - 1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	case 8:
		goto k
	default:
	}
a:
	return
b:
	return
j:
	d = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = p
	if l4 == 0 {
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = l1
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = W
	goto a
i:
	c = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = o
	if l4 == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = l2
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = V
	ae = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = ae + (l1-base.I64_extend_i32_u(base.B2i32(0 < l1)))*7
	return
h:
	n = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	I = *(*int64)(unsafe.Add(a, uint32(n)+72))
	ad = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	J = l1 * ad
	K = I + J
	*(*int64)(unsafe.Add(a, uint32(n)+72)) = K
	if base.B2i32(J < 0) == base.B2i32(K < I) {
		goto a
	}
	Fn289(m, l3, 550, 8845023)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	return
g:
	l = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	F = *(*int64)(unsafe.Add(a, uint32(l)+80))
	ac = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	G = l1 * ac
	H = F + G
	*(*int64)(unsafe.Add(a, uint32(l)+80)) = H
	if base.B2i32(G < 0) == base.B2i32(H < F) {
		goto a
	}
	Fn289(m, l3, 550, 8845023)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	C = *(*int64)(unsafe.Add(a, uint32(k)+88))
	ab = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	D = l1 * ab
	E = C + D
	*(*int64)(unsafe.Add(a, uint32(k)+88)) = E
	if base.B2i32(D < 0) == base.B2i32(E < C) {
		goto a
	}
	Fn289(m, l3, 550, 8845023)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	z = *(*int64)(unsafe.Add(a, uint32(j)+96))
	aa = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	A = l1 * aa
	B = z + A
	*(*int64)(unsafe.Add(a, uint32(j)+96)) = B
	if base.B2i32(A < 0) == base.B2i32(B < z) {
		goto a
	}
	Fn289(m, l3, 550, 8845023)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	w = *(*int64)(unsafe.Add(a, uint32(i)+104))
	Z = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	x = l1 * Z
	y = w + x
	*(*int64)(unsafe.Add(a, uint32(i)+104)) = y
	if base.B2i32(x < 0) == base.B2i32(y < w) {
		goto a
	}
	Fn289(m, l3, 550, 8845023)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	t = *(*int64)(unsafe.Add(a, uint32(h)+112))
	Y = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	u = l1 * Y
	v = t + u
	*(*int64)(unsafe.Add(a, uint32(h)+112)) = v
	if base.B2i32(u < 0) == base.B2i32(v < t) {
		goto a
	}
	Fn289(m, l3, 550, 8845023)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	return
k:
	g = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	q = *(*int64)(unsafe.Add(a, uint32(g)+120))
	X = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	r = l1 * X
	s = q + r
	*(*int64)(unsafe.Add(a, uint32(g)+120)) = s
	if base.B2i32(r < 0) == base.B2i32(s < q) {
		goto a
	}
	Fn289(m, l3, 550, 8845023)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	return
n:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	goto o
l:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = f
	goto m
}
func Fn521(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, F, b, h, G, H, I, o, s, J, K, j, t, e, f, u int32
	var v, L, N, k, O, P, c, Q, p, R, S, q, w, T, x, U int32
	var V, y, W, X, Y, Z, aa, z, ab, A, ac, ad, ae, af, B, ag int32
	var ah, ai, aj, ak, g, d, C, l, D, al, am, an, ao, r, E, ap int32
	var aq, ar, as, n int32
	i = 0
	F = m.G0
	b = F - 4288
	m.G0 = b
	base.MemoryFill(m, b+4144, i, int32(144))
	h = Fn16853(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if h == 0 {
		goto i
	}
	if l0 == 0 {
		l = i
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if I != 7 {
		l = i
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if s == 0 {
		l = i
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)+8))
	K = *(*int32)(unsafe.Add(a, uint32(o)+16))
	j = K
	t = s
	e = i
	f = i
j:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	if u != 6 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if O&64 != 0 {
		c = k
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
	c = k
f:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = 0
	R = Fn442(m, c+16, Q, b+48, l1, p, 1, p, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = q & 64
	if R == 0 {
		goto l
	}
	if w != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	y = V - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto e
	}
	if q&128 != 0 {
		goto m
	}
	Fn9438(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	X = Fn12064(m, b+48, b+4144)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == -1 {
		goto n
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))))
	if aa&128 != 0 {
		goto o
	}
	B = Fn16860(m, h, 25508688)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if B != 0 {
		goto p
	}
q:
	Fn441(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 48
	Fn8924(m, 0, 2, 8563257, b+16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	g = e
	d = f
b:
	C = t - 1
	if C != 0 {
		j = j + (J<<1&8 ^ 24)
		t = C
		e = g
		f = d
		goto j
	}
	if g != 0 {
		r = d
		goto g
	}
	l = d
d:
	D = Fn16860(m, h, 25508736)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if D != 0 {
		goto r
	}
s:
	Fn441(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	r = l
g:
	if r != 0 {
		n = h
		goto c
	}
	E = Fn16860(m, h, 25508688)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if E != 0 {
		goto t
	}
h:
	Fn441(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	n = h
c:
	m.G0 = b + 4288
	return n
a:
	return 0
i:
	Fn441(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = 0
	goto c
k:
	if u == 0 {
		g = e
		d = f
		goto b
	}
	v = Fn11641(m, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if v != 0 {
		c = v
		goto f
	}
	Fn16858(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = 0
	goto c
l:
	if w != 0 {
		g = e
		d = f
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	x = T - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		g = e
		d = f
		goto b
	}
	if q&128 != 0 {
		goto u
	}
	Fn9438(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = e
	d = f
	goto b
u:
	Fn27978(m, c)
	a = m.M
	g = e
	d = f
	goto b
m:
	Fn27978(m, c)
	a = m.M
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 48
	Fn8924(m, 0, 2, 8563535, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	g = e
	d = f
	goto b
o:
	z = Fn16860(m, h, 25508736)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if z != 0 {
		goto v
	}
w:
	Fn441(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 48
	Fn8924(m, 0, 2, 8568056, b+32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = e
	d = f
	goto b
x:
	g = e + 1
	d = f
	goto b
v:
	A = 1
	ac = Fn16852(m, z, A, b+48, A)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto x
	}
	goto w
y:
	g = e
	d = f + 1
	goto b
p:
	ah = Fn16852(m, B, 2, b+48, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto y
	}
	goto q
r:
	am = Fn16852(m, D, 1, 0, 3)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		r = l
		goto g
	}
	goto s
t:
	aq = Fn16852(m, E, 2, 0, 3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		n = h
		goto c
	}
	goto h
	goto h
}
func Fn660(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, Q, b, f, R, g, u, S, v, w, T, U, x, n, o, y int32
	var V, W, z, A, B, C, h, X, D, Y, E, F, Z, aa, G, p int32
	var q, r, H, ab, ac, ad, ae, s, af, I, J, ag, ah, ai, t, aj int32
	var K, ak, e, al, am, an, ao, ap, aq, L, N, O, P, i, j, k int32
	var l, ar, as int32
	var c int64
	_ = ap
	d = 0
	Q = m.G0
	b = Q - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if uint32(f-7) <= 4294967291 {
		goto h
	}
	g = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u != 6 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	x = U
j:
	n = x
	o = 0
k:
	y = l0 - -64
	V = Fn9627(m, y, b+40, b+16, b+12)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto l
	}
	h = l0 + 80
	Fn9622(m, b+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if D != 6 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	G = aa
n:
	p = G
	q = 0
o:
	if f == 3 {
		goto d
	}
	r = l0 + 96
	H = 4
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ab == H {
		goto p
	}
	ad = Fn9548(m, r, b+92, 4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		L = r
		N = H
		goto e
	}
q:
	if uint32(f) < 5 {
		goto d
	}
	if f != 6 {
		goto r
	}
	s = l0 + 128
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if af == 4 {
		goto s
	}
	J = 6
	ag = Fn9548(m, s, b+88, J)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		L = s
		N = J
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	t = ai
f:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	K = Fn661(m, l1, n, o, b+40, b+16, p, q, aj, t)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	al = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if al != 0 {
		goto t
	}
	Fn11797(m, e+8)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
b:
	m.G0 = b + 96
	return
c:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9525(m, i, k, ar, l, j)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
h:
	Fn9524(m, 3, 6)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		i = 1
		j = d
		k = d
		l = 0
		goto c
	}
a:
	return
g:
	i = 9
	j = O
	k = P
	l = 26
	goto c
i:
	if u == 7 {
		goto u
	}
	v = 1
	w = Fn9542(m, g, v)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if w != 0 {
		x = w
		goto j
	}
	O = g
	P = v
	goto g
u:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	n = d
	o = S
	goto k
l:
	z = 2
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if A != 0 {
		goto v
	}
	B = 9
w:
	if A != 0 {
		goto x
	}
	C = 12
y:
	i = B
	j = y
	k = z
	l = C
	goto c
v:
	B = z
	goto w
x:
	C = 0
	goto y
m:
	if D == 7 {
		goto z
	}
	E = 3
	F = Fn9542(m, h, E)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if F == 0 {
		O = h
		P = E
		goto g
	}
	G = F
	goto n
z:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	p = d
	q = Y
	goto o
e:
	i = 9
	j = L
	k = N
	l = 0
	goto c
d:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ap = Fn661(m, l1, n, o, b+40, b+16, p, q, ao, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
p:
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	goto q
r:
	t = 0
	goto f
s:
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	t = I
	goto f
t:
	Fn9634(m, e, K)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn846(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, ab, b, r, ac, g, ad, ae, s, t, af, h, i, ag, ah, u int32
	var v, ai, j, w, k, x, y, z, aj, ak, A, al, B, am, l, C int32
	var n, an, D, ao, E, ap, aq, ar, F, as, G, at, au, av, d, aw int32
	var ax, e, H, ay, o, p, I, J, K, L, N, O, q, az, P, f int32
	var Q, aA, aB, aC, aD, aE, R, aF, aG, aH, aI, aJ, aK, aL, aM, S int32
	var T, U, V, W, X, Y, Z, aa, aN int32
	c = 0
	ab = m.G0
	b = ab - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r&-2 != 2 {
		goto j
	}
	g = l0 + 48
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ad == 6 {
		goto k
	}
	s = 1
	t = Fn9542(m, g, s)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if t == 0 {
		S = g
		T = s
		goto d
	}
	h = t
l:
	i = l0 - -64
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ag == 6 {
		goto m
	}
	u = 2
	v = Fn9542(m, i, u)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if v == 0 {
		S = i
		T = u
		goto d
	}
	j = v
n:
	w = 25531780
	if r == 2 {
		l = w
		goto c
	}
	k = l0 + 80
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if x != 4 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = A
	B = A
p:
	if 0 <= B {
		l = b + 284
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9533(m, 3, 8958312, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	m.G0 = b + 288
	return
f:
	Fn9525(m, aa, Y, 0, Z, X)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto e
j:
	Fn9524(m, 2, 3)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		X = c
		Y = c
		Z = 0
		aa = 1
		goto f
	}
a:
	return
g:
	X = U
	Y = V
	Z = W
	aa = 9
	goto f
d:
	U = S
	V = T
	W = 4
	goto g
k:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	h = ae
	goto l
m:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	j = ah
	goto n
c:
	*(*int32)(unsafe.Add(a, _consts[2])) = b + 16
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(b+272))) = n
	an = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = an + 1
	D = h + 16
	ao = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = 0
	ap = Fn905(m, b+280, D, D+ao, E, E, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto q
	}
	F = j + 16
	as = *(*int32)(unsafe.Add(a, uint32(j)+12))
	G = 0
	at = Fn905(m, b+276, F, F+as, G, G, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto r
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+276))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aw != 0 {
		goto s
	}
	e = 0
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if H != 0 {
		goto t
	}
	q = e
u:
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if az != 0 {
		goto v
	}
	P = q
w:
	f = P
h:
	if f != 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+276))
	aA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(aA) <= 1 {
		goto x
	}
y:
	Fn9533(m, 2, 8843647, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
b:
	Fn890(m, b+280)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn890(m, b+276)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn890(m, b+272)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[2])) = 0
	goto e
z:
	al = *(*int32)(unsafe.Add(a, uint32(b)+284))
	B = al
	goto p
o:
	y = 1
	if x == y {
		goto A
	}
	z = 3
	aj = Fn9548(m, k, b+284, z)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto z
	}
	U = k
	V = z
	W = y
	goto g
A:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	l = w
	goto c
q:
	Fn9533(m, 1, 8922241, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
r:
	Fn9533(m, 2, 8922241, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
s:
	Fn9533(m, 2, 8450576, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
i:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+280))
	R = Fn897(m, aE, f, b+272, C)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if R != 0 {
		goto B
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+272))
	aI = Fn896(m, aH, C)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = aI
	goto b
t:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = e
	p = ay
	I = H
C:
	if 214748364 < o {
		f = e
		goto h
	}
	J = o * 10
	K = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if K^2147483647 < J {
		f = e
		goto h
	}
	L = 1
	N = J + K
	O = I - L
	if O != 0 {
		o = N
		p = p + L
		I = O
		goto C
	}
	q = N
	goto u
v:
	P = 0 - q
	goto w
x:
	aB = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if aC == 0 {
		goto i
	}
	goto y
B:
	Fn847(m, R, 2)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn918(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, B, C, D, E, n, F, G, e, H, o, p, I, q, J int32
	var K, L, N, f, O, i, P, r, s, Q, R, h, S, T, t, U int32
	var V, u, W, X, Y, Z, aa, j, ab, v, ac, ad, ae, k, af, l int32
	var ag, ah, ai, w, x, aj, y, z, ak, al, am, A, c, an, ao, ap int32
	var g, aq, ar, as int32
	_ = ad
	d = m.G0
	b = d + -64
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d + -12
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + -4
	C = Fn9560(m, B, 8496025, d+-32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E != 1 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch F - 114 {
	case 0, 5:
		goto i
	default:
	}
h:
	Fn9533(m, 2, 9272601, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	m.G0 = b - -64
	return
a:
	return
i:
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch H - 6 {
	case 0:
		goto j
	default:
	case 3:
		goto k
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if w == 10 {
		goto l
	}
	y = e
	z = w
m:
	switch z&255 - 2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto s
	case 6:
		goto t
	case 7:
		goto u
	case 8, 9, 13, 15:
		goto v
	case 10:
		goto w
	case 11:
		goto x
	case 12:
		goto y
	case 14:
		goto z
	case 16:
		goto A
	case 17:
		goto B
	default:
		A = 8710061
	}
C:
	c = A
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn9532(m, 1, 8681103, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto c
f:
	if g != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
E:
	ao = Fn916(m, b, q, n, 8, 0, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	g = ao
	goto f
k:
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	f = Fn11504(m, e, 8701267, L, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	i = f + 66
	P = Fn27955(m, i)
	a = m.M
	switch P - 1 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	Fn8924(m, 0, 2, 9264332, d+-48)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
j:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if p == 0 {
		goto I
	}
	q = o + 16
	J = Fn27955(m, q)
	a = m.M
	if J == p {
		goto E
	}
	Fn9532(m, 1, 8540704, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
I:
	Fn9538(m, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
J:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+56))
	k = Fn9457(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	l = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
	ah = Fn9228(m, 9899568, k, 0, ae)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = ah
	goto f
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if T == 114 {
		goto K
	}
	V = Fn27941(m, 8420866, base.I32_extend8_s(h), 4)
	a = m.M
	if V != 0 {
		goto g
	}
	u = 0
	Fn8924(m, u, 2, 8852662, u)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto d
F:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	h = R
	goto e
G:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+67)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+66)))
	if s == 98 {
		goto L
	}
	if r&255 == 98 {
		h = s
		goto e
	}
	goto H
L:
	h = r
	goto e
g:
	X = Fn9138(m, f, 1, d+-16, 8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == -1 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+48))
	j = Fn12034(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if j == -1 {
		goto d
	}
	v = Fn12130(m, j, Z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if v != 0 {
		goto J
	}
	ad = Fn12021(m, j)
	a = m.M
	goto d
K:
	if h&255 == 114 {
		goto g
	}
	t = 0
	Fn8924(m, t, 2, 8852610, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
A:
	A = 8704188
	goto C
o:
	c = 8779819
	goto b
n:
	c = 8799752
	goto b
v:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	c = 8493834
	goto b
z:
	c = 8894789
	goto b
y:
	c = 8890053
	goto b
s:
	c = 8414624
	goto b
x:
	c = 8837936
	goto b
w:
	c = 8838188
	goto b
u:
	c = 8868385
	goto b
r:
	c = 8757634
	goto b
q:
	c = 8493975
	goto b
p:
	c = 8459706
	goto b
t:
	ak = *(*int32)(unsafe.Add(a, uint32(y)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	c = am + 16
	goto b
l:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	y = x + 8
	z = aj
	goto m
D:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = aq
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(g)+64)))
	as = ar | 16
	*(*uint16)(unsafe.Add(a, uint32(g)+64)) = uint16(as)
	goto c
}
func Fn1265(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ai, n, aj, K, ak, o, al, p, c, am, w, q, an, L, ao, x int32
	var y, N, O, P, r, Q, s, R, ap, z, A, S, aq, ar, as, B int32
	var at, au, av, T, aw, ax, C, D, t, U, ay, az, aA, b, aB, E int32
	var V, aC, f, W, g, X, aD, i, F, G, Y, aE, aF, Z, aG, d int32
	var aa, H, ab, I, J, ac, aH, ad, u, ae, aI, aJ, aK, aL, aM, af int32
	var aN, v, aO, aP, ag, aQ, j, k, l, e, aR, ah, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, h, a3 int32
	_, _, _ = aT, aX, a0
	ai = m.G0
	n = ai - 16
	m.G0 = n
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aj != 2 {
		goto l
	}
	p = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[6]))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if am == 8 {
		goto m
	}
	B = c
n:
	if B == 0 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Fn9525(m, 3, 1, au+16, 0, p)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	m.G0 = n + 16
	return
l:
	K = 2
	Fn9524(m, K, K)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	o = 0
	Fn9525(m, 1, o, o, o, o)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		goto b
	}
a:
	return
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = D - 16
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if U == 0 {
		goto p
	}
	b = *(*int32)(unsafe.Add(a, uint32(U)))
	if S&-2 == 2 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if E == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(E)+4))
	switch V - 9 {
	case 0, 4:
		goto h
	default:
		f = E
		W = V
	}
r:
	if W != 1 {
		goto i
	}
	g = 0
	X = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if X == g {
		d = g
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aD != 13 {
		d = g
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if i == 0 {
		d = g
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+16))
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	if F == G {
		goto s
	}
	if F&1 != 0 {
		goto t
	}
	Y = F
u:
	if Y != 0 {
		d = g
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aF = Fn12625(m, aE, G)
	a = m.M
	if aF == 0 {
		d = g
		goto c
	}
	Z = 1
	aG = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aG != 0 {
		d = Z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = G
	d = Z
c:
	aa = d
v:
	if aa != 0 {
		goto w
	}
x:
	ae = Fn1331(m, t, f, C)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if ae == 0 {
		goto b
	}
	j = f
	k = ae
	l = 0
y:
	e = *(*int32)(unsafe.Add(a, uint32(D-12)))
	if e == 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = aR + 1
	if ah == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ah
j:
	switch S - 2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aT = Fn1488(m, e, k, aS, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if l != 0 {
		h = j
		goto d
	}
	goto b
C:
	T = Fn9542(m, A, 2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if T != 0 {
		C = T
		goto g
	}
	Fn9525(m, 9, 2, 0, 4, A)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
m:
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if c == 0 {
		z = w
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if q == c {
		z = w
		goto k
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if an&1 != 0 {
		goto D
	}
	P = q
E:
	r = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Q = base.B2i32(r == c)
	if r == c {
		s = Q
		goto e
	}
	if r != 0 {
		P = r
		goto E
	}
	s = Q
e:
	R = s
F:
	if R == 0 {
		goto G
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	z = ap
k:
	A = l0 - -64
	S = *(*int32)(unsafe.Add(a, uint32(z-8)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aq != 6 {
		goto C
	}
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	C = ar
	goto g
G:
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	B = as
	goto n
D:
	L = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if L == 0 {
		goto H
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)+288))
	x = ao
	y = L - 1
I:
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	O = base.B2i32(N == c)
	if N == c {
		s = O
		goto e
	}
	if y != 0 {
		x = x + 4
		y = y - 1
		goto I
	}
	s = O
	goto e
H:
	R = 0
	goto F
o:
	Fn9525(m, 9, 1, 0, 18, p)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
p:
	ay = *(*int32)(unsafe.Add(a, uint32(D)+16))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	Fn11869(m, 0, 9034556, n)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
q:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = b
	W = aB
	goto r
h:
	Fn1201(m, 7, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
d:
	Fn12410(m, h)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aL = Fn1342(m, aK+8)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	af = 0
	aN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	v = Fn12429(m, aN, aL, 8411934, af)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if v == 0 {
		goto J
	}
	ag = Fn1331(m, t, v, C)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if ag == 0 {
		goto K
	}
	j = v
	k = ag
	l = 1
	goto y
s:
	aa = 1
	goto v
t:
	Y = 0
	goto u
w:
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = 8708661
	if H == ab {
		goto L
	}
	if H == 0 {
		goto M
	}
	I = H
	J = ab
N:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ac != aH {
		goto O
	}
	ad = 1
	if ac != 0 {
		I = I + ad
		J = J + ad
		goto N
	}
	u = 1
f:
	if u != 0 {
		goto i
	}
	goto x
L:
	u = 1
	goto f
M:
	u = 0
	goto f
O:
	u = 0
	goto f
J:
	Fn1201(m, 11, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	h = af
	goto d
K:
	h = v
	goto d
A:
	Fn1490(m, e, k, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	h = j
	goto d
z:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a0 = Fn1488(m, e, k, b, aZ)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if l != 0 {
		h = j
		goto d
	}
	goto b
B:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aX = Fn1488(m, e, k, aV, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if l != 0 {
		h = j
		goto d
	}
	goto b
	goto b
}
func Fn1506(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ae, h, y, i, af, o, z, ag, c, A, B, ah, C, ai, p, j int32
	var e, q, D, aj, ak, E, al, f, F, G, H, am, I, an, J, ao int32
	var K, ap, L, aq, N, ar, O, as, P, at, Q, au, R, av, aw, ax int32
	var S, ay, b, T, U, V, r, d, W, az, aA, s, t, aB, X, u int32
	var Y, k, l, aC, Z, aD, aE, aa, v, ab, w, n, aF, g, aG, aH int32
	var ac, x, ad, aI, aJ, aK int32
	_, _ = az, aG
	ae = m.G0
	h = ae - 16
	m.G0 = h
	if l0 == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if i == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = af + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 16
g:
	m.G0 = h + 16
	return
e:
	o = 0
	if l2 == o {
		c = o
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if z == 0 {
		c = o
		goto h
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(z)+24)))
	c = base.B2i32(ag == 2)
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch A - 1 {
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
	default:
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9, 13:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 14, 16:
		goto w
	case 17:
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	Fn11869(m, 0, 8960978, h)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto g
a:
	if l2 == 0 {
		g = b
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if T == 0 {
		g = b
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if U != 0 {
		goto y
	}
	V = 9908232
z:
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if r == 0 {
		g = b
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if W == 0 {
		goto A
	}
	s = W
B:
	t = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(r)+12))
	X = *(*int32)(unsafe.Add(a, uint32(t+(aB|s)<<2)))
	if X == -1 {
		goto C
	}
	u = X + t
	Y = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if Y == d {
		w = u
		goto i
	}
	k = u
	l = Y
D:
	aC = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aC != s {
		goto f
	}
	if l == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Z != aD {
		goto f
	}
	aE = Fn27942(m, l+16, d+16, Z)
	a = m.M
	if aE == 0 {
		w = k
		goto i
	}
f:
	aa = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aa == -1 {
		goto E
	}
	v = aa + t
	ab = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if ab != d {
		k = v
		l = ab
		goto D
	}
	w = v
i:
	n = w
j:
	if n == 0 {
		g = b
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	g = aF
c:
	aG = Fn9569(m, l1, g)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = ac - 16
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ad != 0 {
		goto F
	}
G:
	Fn392(m, x, l0, x)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	goto g
r:
	if c&1 != 0 {
		goto H
	}
	S = 25533900
I:
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	b = ay
	goto a
x:
	aw = *(*int32)(unsafe.Add(a, _consts[8]))
	b = aw
	goto a
u:
	if c&1 != 0 {
		goto J
	}
	R = 25534612
K:
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	b = av
	goto a
t:
	if c&1 != 0 {
		goto L
	}
	Q = 25533756
M:
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	b = au
	goto a
n:
	if c&1 != 0 {
		goto N
	}
	P = 25534508
O:
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	b = at
	goto a
w:
	if c&1 != 0 {
		goto P
	}
	O = 25534708
Q:
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	b = as
	goto a
o:
	if c&1 != 0 {
		goto R
	}
	N = 25534804
S:
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	b = ar
	goto a
p:
	if c&1 != 0 {
		goto T
	}
	L = 25534900
U:
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	b = aq
	goto a
q:
	if c&1 != 0 {
		goto V
	}
	K = 25534500
W:
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	b = ap
	goto a
m:
	if c&1 != 0 {
		goto X
	}
	J = 25534404
Y:
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	b = ao
	goto a
l:
	if c&1 != 0 {
		goto Z
	}
	I = 25534208
aa:
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	b = an
	goto a
k:
	if c != 0 {
		goto ab
	}
	H = 25534304
ac:
	am = *(*int32)(unsafe.Add(a, uint32(H)))
	b = am
	goto a
s:
	if c&1 != 0 {
		goto ad
	}
	C = 25534516
ae:
	ai = *(*int32)(unsafe.Add(a, uint32(C)))
	b = ai
	goto a
v:
	if c&1 != 0 {
		goto af
	}
	B = 25533900
ag:
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	b = ah
	goto a
af:
	B = 25533948
	goto ag
ad:
	C = 25534564
	goto ae
ab:
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	j = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == j {
		f = j
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if p == q {
		goto ah
	}
	if q&1 != 0 {
		goto ai
	}
	D = q
aj:
	if D != 0 {
		f = j
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = Fn12625(m, aj, p)
	a = m.M
	if ak == 0 {
		f = j
		goto d
	}
	E = 1
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if al != 0 {
		f = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	f = E
d:
	F = f
ak:
	if F != 0 {
		goto al
	}
	G = 25534352
am:
	H = G
	goto ac
ah:
	F = 1
	goto ak
ai:
	D = 0
	goto aj
al:
	G = 25534400
	goto am
Z:
	I = 25534256
	goto aa
X:
	J = 25534452
	goto Y
V:
	K = 25534504
	goto W
T:
	L = 25534948
	goto U
R:
	N = 25534852
	goto S
P:
	O = 25534756
	goto Q
N:
	P = 25534512
	goto O
L:
	Q = 25533804
	goto M
J:
	R = 25534660
	goto K
b:
	return
H:
	S = 25533952
	goto I
y:
	V = U
	goto z
A:
	az = Fn11765(m, d)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = aA
	goto B
C:
	n = 0
	goto j
E:
	n = 0
	goto j
F:
	if l2 != 0 {
		goto an
	}
ao:
	Fn394(m, x, ad)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	goto G
an:
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(ac-12))) = aI
	goto ao
}
func Fn2264(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cQ, q, i, j, b, V, r, W, s, X, t, Y, u, Z, v, aa int32
	var w, ab, x, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, y, az, aA, aB, k, l int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, z, A int32
	var aQ, c, d, aR, aS, aT, aU, aV, e, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, B, bh int32
	var bi, C, bj, bk, D, bl, bm, E, bn, bo, F, bp, bq, br, G, H int32
	var bs, I, bt, bu, bv, bw, cR, cS, cT, cU, cV, cW, cX, cY, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, J, bT, bU, bV, n, o, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, K, L, ca, f, g, cb, cc, cd int32
	var ce, cf, h, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, N, cB, cC, O, cD, cE, P, cF int32
	var cG, Q, cH, cI, R, cJ, cK, cL, S, T, cM, U, cN, cO, cP, cZ int32
	var c0, c1, p, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int32
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int32
	var dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD int64
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+72)))
	if cQ != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(l1)+73))
		i = 16
		j = -16711936
		b = 8
		V = int32(uint32((q^base.I32_rotr(q, i))&j)>>(uint(b)%32)) ^ base.I32_rotr(q, b)
		*(*int32)(unsafe.Add(a, uint32(l1)+32)) = V
		r = *(*int32)(unsafe.Add(a, uint32(l1)+77))
		W = int32(uint32((r^base.I32_rotr(r, i))&j)>>(uint(b)%32)) ^ base.I32_rotr(r, b)
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = W
		s = *(*int32)(unsafe.Add(a, uint32(l1)+81))
		X = int32(uint32((s^base.I32_rotr(s, i))&j)>>(uint(b)%32)) ^ base.I32_rotr(s, b)
		*(*int32)(unsafe.Add(a, uint32(l1)+40)) = X
		t = *(*int32)(unsafe.Add(a, uint32(l1)+85))
		Y = int32(uint32((t^base.I32_rotr(t, i))&j)>>(uint(b)%32)) ^ base.I32_rotr(t, b)
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = Y
		u = *(*int32)(unsafe.Add(a, uint32(l1)+89))
		Z = int32(uint32((u^base.I32_rotr(u, i))&j)>>(uint(b)%32)) ^ base.I32_rotr(u, b)
		*(*int32)(unsafe.Add(a, uint32(l1)+48)) = Z
		v = *(*int32)(unsafe.Add(a, uint32(l1)+93))
		aa = int32(uint32((v^base.I32_rotr(v, i))&j)>>(uint(b)%32)) ^ base.I32_rotr(v, b)
		*(*int32)(unsafe.Add(a, uint32(l1)+52)) = aa
		w = *(*int32)(unsafe.Add(a, uint32(l1)+97))
		ab = int32(uint32((w^base.I32_rotr(w, i))&j)>>(uint(b)%32)) ^ base.I32_rotr(w, b)
		*(*int32)(unsafe.Add(a, uint32(l1)+56)) = ab
		x = *(*int32)(unsafe.Add(a, uint32(l1)+101))
		ac = int32(uint32((x^base.I32_rotr(x, i))&j)>>(uint(b)%32)) ^ base.I32_rotr(x, b)
		*(*int32)(unsafe.Add(a, uint32(l1)+60)) = ac
		ad = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		ae = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		af = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ak = *(*int32)(unsafe.Add(a, uint32(l1)))
		al = ab
		am = aa
		an = Z
		ao = Y
		ap = X
		aq = W
		ar = V
		as = ad
		at = ae
		au = af
		av = ag
		aw = ah
		ax = ai
		ay = ac
		y = 0
		az = ak
		aA = aj
		for {
			aB = y << 11
			k = aB + 20769120
			l = aB + 20768096
			aC = al
			aD = am
			aE = an
			aF = ao
			aG = ap
			aH = aq
			aI = ar
			aJ = as
			aK = at
			aL = au
			aM = av
			aN = aw
			aO = ax
			aP = ay
			z = az
			A = -16
			aQ = aA
			for {
				c = 255
				d = 2
				aR = *(*int32)(unsafe.Add(a, uint32(l+z&c<<(uint(d)%32))))
				aS = aR ^ aQ
				aT = *(*int32)(unsafe.Add(a, uint32(l+aS&c<<(uint(d)%32))))
				aU = aT ^ aO
				aV = *(*int32)(unsafe.Add(a, uint32(k+aU&c<<(uint(d)%32))))
				e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9])))
				aW = base.I32_rotr(aV^aS, e)
				aX = aV ^ aN
				aY = *(*int32)(unsafe.Add(a, uint32(k+aX&c<<(uint(d)%32))))
				aZ = base.I32_rotr(aY^aU, e)
				a0 = aY ^ aM
				a1 = *(*int32)(unsafe.Add(a, uint32(l+a0&c<<(uint(d)%32))))
				a2 = base.I32_rotr(a1^aX, e)
				a3 = a1 ^ aL
				a4 = *(*int32)(unsafe.Add(a, uint32(l+a3&c<<(uint(d)%32))))
				a5 = base.I32_rotr(a4^a0, e)
				a6 = a4 ^ aK
				a7 = *(*int32)(unsafe.Add(a, uint32(k+a6&c<<(uint(d)%32))))
				a8 = base.I32_rotr(a7^a3, e)
				a9 = a7 ^ aJ
				ba = *(*int32)(unsafe.Add(a, uint32(k+a9&c<<(uint(d)%32))))
				bb = base.I32_rotr(ba^a6, e)
				bc = ba ^ aI
				bd = *(*int32)(unsafe.Add(a, uint32(l+bc&c<<(uint(d)%32))))
				be = base.I32_rotr(bd^a9, e)
				bf = bd ^ aH
				bg = *(*int32)(unsafe.Add(a, uint32(l+bf&c<<(uint(d)%32))))
				B = base.I32_rotr(bg^bc, e)
				bh = bg ^ aG
				bi = *(*int32)(unsafe.Add(a, uint32(k+bh&c<<(uint(d)%32))))
				C = base.I32_rotr(bi^bf, e)
				bj = bi ^ aF
				bk = *(*int32)(unsafe.Add(a, uint32(k+bj&c<<(uint(d)%32))))
				D = base.I32_rotr(bk^bh, e)
				bl = bk ^ aE
				bm = *(*int32)(unsafe.Add(a, uint32(l+bl&c<<(uint(d)%32))))
				E = base.I32_rotr(bm^bj, e)
				bn = bm ^ aD
				bo = *(*int32)(unsafe.Add(a, uint32(l+bn&c<<(uint(d)%32))))
				F = base.I32_rotr(bo^bl, e)
				bp = bo ^ aC
				bq = *(*int32)(unsafe.Add(a, uint32(k+bp&c<<(uint(d)%32))))
				br = aR ^ aP ^ bq
				G = base.I32_rotr(br, e)
				H = base.I32_rotr(bn^bq, e)
				bs = *(*int32)(unsafe.Add(a, uint32(k+br&c<<(uint(d)%32))))
				I = base.I32_rotr(bs^bp, e)
				bt = base.I32_rotr(z^aT^bs, e)
				bu = A + 4
				if bu != 0 {
					aC = I
					aD = H
					aE = F
					aF = E
					aG = D
					aH = C
					aI = B
					aJ = be
					aK = bb
					aL = a8
					aM = a5
					aN = a2
					aO = aZ
					aP = G
					z = bt
					A = bu
					aQ = aW
					continue
				}
				break
				break
			}
			bv = y + 1
			if bv != 8 {
				al = I
				am = H
				an = F
				ao = E
				ap = D
				aq = C
				ar = B
				as = be
				at = bb
				au = a8
				av = a5
				aw = a2
				ax = aZ
				ay = G
				y = bv
				az = bt
				aA = aW
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(a, uint32(l1)+28)) = B ^ ad
		*(*int32)(unsafe.Add(a, uint32(l1)+24)) = C ^ ae
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = D ^ af
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = E ^ ag
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = F ^ ah
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H ^ ai
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = I ^ aj
		*(*int32)(unsafe.Add(a, uint32(l1))) = G ^ ak
		bw = 32
		base.MemoryFill(m, l1+bw, int32(0), bw)
	} else {
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = dD
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	by = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = cS
	bG = cT
	bH = cU
	bI = cV
	bJ = cW
	bK = cX
	bL = cY
	bM = bx
	bN = by
	bO = bz
	bP = bA
	bQ = bB
	bR = bC
	bS = cR
	J = 0
	bT = bE
	bU = bD
	for {
		bV = J << 11
		n = bV + 20769120
		o = bV + 20768096
		bW = bF
		bX = bG
		bY = bH
		bZ = bI
		b0 = bJ
		b1 = bK
		b2 = bL
		b3 = bM
		b4 = bN
		b5 = bO
		b6 = bP
		b7 = bQ
		b8 = bR
		b9 = bS
		K = bT
		L = -16
		ca = bU
		for {
			f = 255
			g = 2
			cb = *(*int32)(unsafe.Add(a, uint32(o+K&f<<(uint(g)%32))))
			cc = cb ^ ca
			cd = *(*int32)(unsafe.Add(a, uint32(o+cc&f<<(uint(g)%32))))
			ce = cd ^ b8
			cf = *(*int32)(unsafe.Add(a, uint32(n+ce&f<<(uint(g)%32))))
			h = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[9])))
			cg = base.I32_rotr(cf^cc, h)
			ch = cf ^ b7
			ci = *(*int32)(unsafe.Add(a, uint32(n+ch&f<<(uint(g)%32))))
			cj = base.I32_rotr(ci^ce, h)
			ck = ci ^ b6
			cl = *(*int32)(unsafe.Add(a, uint32(o+ck&f<<(uint(g)%32))))
			cm = base.I32_rotr(cl^ch, h)
			cn = cl ^ b5
			co = *(*int32)(unsafe.Add(a, uint32(o+cn&f<<(uint(g)%32))))
			cp = base.I32_rotr(co^ck, h)
			cq = co ^ b4
			cr = *(*int32)(unsafe.Add(a, uint32(n+cq&f<<(uint(g)%32))))
			cs = base.I32_rotr(cr^cn, h)
			ct = cr ^ b3
			cu = *(*int32)(unsafe.Add(a, uint32(n+ct&f<<(uint(g)%32))))
			cv = base.I32_rotr(cu^cq, h)
			cw = cu ^ b2
			cx = *(*int32)(unsafe.Add(a, uint32(o+cw&f<<(uint(g)%32))))
			cy = base.I32_rotr(cx^ct, h)
			cz = cx ^ b1
			cA = *(*int32)(unsafe.Add(a, uint32(o+cz&f<<(uint(g)%32))))
			N = base.I32_rotr(cA^cw, h)
			cB = cA ^ b0
			cC = *(*int32)(unsafe.Add(a, uint32(n+cB&f<<(uint(g)%32))))
			O = base.I32_rotr(cC^cz, h)
			cD = cC ^ bZ
			cE = *(*int32)(unsafe.Add(a, uint32(n+cD&f<<(uint(g)%32))))
			P = base.I32_rotr(cE^cB, h)
			cF = cE ^ bY
			cG = *(*int32)(unsafe.Add(a, uint32(o+cF&f<<(uint(g)%32))))
			Q = base.I32_rotr(cG^cD, h)
			cH = cG ^ bX
			cI = *(*int32)(unsafe.Add(a, uint32(o+cH&f<<(uint(g)%32))))
			R = base.I32_rotr(cI^cF, h)
			cJ = cI ^ bW
			cK = *(*int32)(unsafe.Add(a, uint32(n+cJ&f<<(uint(g)%32))))
			cL = cb ^ b9 ^ cK
			S = base.I32_rotr(cL, h)
			T = base.I32_rotr(cH^cK, h)
			cM = *(*int32)(unsafe.Add(a, uint32(n+cL&f<<(uint(g)%32))))
			U = base.I32_rotr(cM^cJ, h)
			cN = base.I32_rotr(K^cd^cM, h)
			cO = L + 4
			if cO != 0 {
				bW = U
				bX = T
				bY = R
				bZ = Q
				b0 = P
				b1 = O
				b2 = N
				b3 = cy
				b4 = cv
				b5 = cs
				b6 = cp
				b7 = cm
				b8 = cj
				b9 = S
				K = cN
				L = cO
				ca = cg
				continue
			}
			break
			break
		}
		cP = J + 1
		if cP != 8 {
			bF = U
			bG = T
			bH = R
			bI = Q
			bJ = P
			bK = O
			bL = N
			bM = cy
			bN = cv
			bO = cs
			bP = cp
			bQ = cm
			bR = cj
			bS = S
			J = cP
			bT = cN
			bU = cg
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = N ^ bx
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = O ^ by
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = P ^ bz
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = Q ^ bA
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = R ^ bB
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T ^ bC
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = U ^ bD
	*(*int32)(unsafe.Add(a, uint32(l1))) = S ^ bE
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cZ)
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(c0)
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = 8
	c2 = int32(uint32(c1) >> (uint(p) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(c2)
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(c3)
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(c4)
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(c5)
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c7 = int32(uint32(c6) >> (uint(p) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(c7)
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(c8)
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(c9)
	da = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(da)
	db = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dc = int32(uint32(db) >> (uint(p) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(dc)
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(dd)
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(de)
	df = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(df)
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dh = int32(uint32(dg) >> (uint(p) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(dh)
	di = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(di)
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(dj)
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(dk)
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dm = int32(uint32(dl) >> (uint(p) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(dm)
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(dn)
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(do)
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+22)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(dp)
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dr = int32(uint32(dq) >> (uint(p) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(dr)
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(ds)
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(dt)
	du = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+26)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(du)
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dw = int32(uint32(dv) >> (uint(p) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(dw)
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(dx)
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+31)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(dy)
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+30)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(dz)
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dB = int32(uint32(dA) >> (uint(p) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(dB)
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*uint8)(unsafe.Add(a, uint32(l0)+31)) = uint8(dC)
	base.MemoryFill(m, l1, int32(0), int32(108))
	return
}
func Fn2466(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, h, j, s, k, t, i, u, v, l, w, x, n, o, p, q int32
	var y, z, A, b, B, C, D, c, E, F, d, G, H, e, I, J int32
	var K, f, L, N, O, g, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab int64
	r = m.G0
	h = r - 16
	m.G0 = h
	j = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != j {
		goto d
	}
	i = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 4 {
		goto e
	}
	l = 1
	w = Fn9548(m, i, h+12, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto c
	}
	n = l
	o = i
	p = 9
f:
	q = 0
	Fn9525(m, p, n, q, q, o)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = h + 16
	return
c:
	Fn2371(m, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	switch A {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	default:
	}
	Fn9533(m, 1, 8470134, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	k = 1
	Fn9524(m, k, k)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		n = 0
		o = 0
		p = j
		goto f
	}
a:
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	goto c
l:
	g = Fn9460(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	ab = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ab
	R = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = R
	goto b
k:
	f = Fn9460(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	aa = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aa
	O = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = O
	goto b
j:
	e = Fn9460(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	Z = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Z
	K = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = K
	goto b
i:
	d = Fn9461(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	X = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = X
	Y = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Y
	goto b
h:
	c = Fn9460(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 60129542144
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	V = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = V
	W = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(c)+22)) = W
	goto b
g:
	b = Fn9461(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 73014444032
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	T = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	D = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(D)
	goto b
}
func Fn2689(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, J, b, K, L, o, N, i, O, P, p, q, Q, j, k, r int32
	var R, S, s, t, T, u, v, w, x, y, z, U, l, V, W, X int32
	var Y, Z, aa, A, g, e, f, ab, n, ac, ad, ae, af, B, ag, ah int32
	var C, D, ai, aj, ak, al, am, an, h, ao, ap, E, aq, F, ar, c int32
	var G, as, at, au, av, H, aw, ax, ay, az, aA, aB, aC, aD, I int32
	_, _ = V, as
	d = 0
	J = m.G0
	b = J - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	Fn2371(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L != 2 {
		goto e
	}
	i = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 6 {
		goto f
	}
	p = 1
	q = Fn9542(m, i, p)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if q == 0 {
		u = i
		v = p
		goto g
	}
	j = q
h:
	k = l0 - -64
	r = *(*int32)(unsafe.Add(a, uint32(j)+12))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if R == 6 {
		goto i
	}
	s = 2
	t = Fn9542(m, k, s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if t != 0 {
		l = t
		goto d
	}
	u = k
	v = s
g:
	w = u
	x = 4
	y = v
	z = 9
j:
	Fn9525(m, z, y, 0, x, w)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	I = -1
k:
	m.G0 = b + 112
	return I
a:
	return 0
d:
	if 157 <= uint32(r) {
		goto l
	}
	A = l + 16
	g = *(*int32)(unsafe.Add(a, uint32(l)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = e - 32
	Fn2371(m, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if g != 0 {
		goto m
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
n:
	if r != 0 {
		goto o
	}
	ag = Fn2382(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	C = ag
p:
	D = e - 20
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	if ai != 0 {
		goto q
	}
r:
	ak = Fn9495(m, A, g)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e-16))) = g
	*(*int32)(unsafe.Add(a, uint32(D))) = ak
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	an = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = e - 28
	ao = Fn24970(m, am, an, C, b+32, h)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e-24))) = ao
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E != 0 {
		goto s
	}
t:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if F == 65799 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = F
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if aC <= 0 {
		I = 0
		goto k
	}
	Fn2379(m, f, 8924341)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
e:
	o = 2
	Fn9524(m, o, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = d
	x = d
	y = d
	z = 1
	goto j
f:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	j = P
	goto h
i:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	l = S
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = 156
	V = Fn11843(m, b+32, 0, 8517996, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn2376(m, 1, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9438(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
m:
	n = e - 28
	Fn2363(m, b+108, b+104, A, g, n)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, _consts[23])) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if ae <= 0 {
		goto n
	}
	Fn2379(m, f, 9172919)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
o:
	C = j + 16
	goto p
q:
	Fn2681(m, f)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto r
s:
	Fn9438(m, E)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn2381(m, b+20, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto v
	}
	G = 8589145
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	as = Fn11843(m, b+28, 0, 9232614, b+16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if au&64 != 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	H = av - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
c:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, _consts[23])) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn2379(m, f, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9438(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
v:
	G = c + 16
	goto w
}
func Fn2801(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, aA, b, aB, S, h, T, U, V, W, X, j, Y, Z, aa, ab int32
	var k, E, ac, x, y, F, aC, ad, l, n, aD, ae, aE, f, aF, i int32
	var af, ag, ah, ai, aj, o, ak, al, am, an, p, G, g, aG, aH, c int32
	var aI, aJ, ao, aK, ap, H, aq, ar, z, as, I, aL, q, aM, at, aN int32
	var J, aO, aP, A, aQ, K, e, aR, aS, aT, aU, aV, au, B, L, aW int32
	var r, aX, av, aY, N, aZ, a0, s, O, P, a1, a2, a3, a4, a5, aw int32
	var C, Q, a6, t, a7, ax, a8, R, a9, ba, u, v, D, bb, bc, ay int32
	var bd, w, be, bf, bg, bh, bi, az, bj int32
	_, _ = aS, a2
	d = 0
	aA = m.G0
	b = aA - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	aB = Fn27948(m, l2, 8788201)
	a = m.M
	if aB == d {
		goto t
	}
	aG = Fn2783(m, l0, l2, b+24, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	c = aG
u:
	aI = Fn27948(m, l2, 8788201)
	a = m.M
	if aI == 0 {
		goto v
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aK = Fn27948(m, l2, 8470609)
	a = m.M
	if aK != 0 {
		goto w
	}
	ap = ao
x:
	H = 0
	if c == H {
		v = H
		goto h
	}
	if ap <= 0 {
		v = H
		goto h
	}
	aq = c + 16
	ar = 9005074
	z = b + 28
	if aq != 0 {
		I = aq
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	if as != 0 {
		I = as
		goto o
	}
	A = 0
i:
	aQ = Fn27955(m, l2)
	a = m.M
	K = aQ + 12
	e = Fn9485(m, K)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	aS = Fn9111(m, e, K, 8949507, b+16)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn27955(m, e)
	a = m.M
	Fn9577(m, l1, e, aU, A)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	au = 9005074
	B = b + 28
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if L != 0 {
		goto y
	}
	s = 0
j:
	if s == 0 {
		D = e
		goto z
	}
	O = s
	P = 1
A:
	a1 = Fn27955(m, O)
	a = m.M
	if uint32(a1) < 2 {
		v = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	a2 = Fn9111(m, e, K, 8949507, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn27955(m, e)
	a = m.M
	Fn9577(m, l1, e, a4, O)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	aw = 9005074
	C = b + 28
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if Q != 0 {
		goto B
	}
	u = 0
k:
	if u != 0 {
		O = u
		P = P + 1
		goto A
	}
	v = e
h:
	if c == 0 {
		w = v
		goto l
	}
	D = v
z:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bb&64 != 0 {
		w = D
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = bc - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		w = D
		goto l
	}
	Fn9438(m, c)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	w = D
l:
	if w == 0 {
		goto b
	}
	Fn9438(m, w)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
t:
	if l0 == 0 {
		g = d
		goto c
	}
	S = Fn27955(m, l0)
	a = m.M
	if S == 0 {
		g = d
		goto c
	}
	if l0 == 0 {
		goto d
	}
	h = Fn27955(m, l0)
	a = m.M
	if h == 0 {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if base.B2i32(T != 95)&base.B2i32(T != 45) != 0 {
		goto p
	}
	if uint32(h) < 3 {
		goto p
	}
	U = 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if V == 45 {
		k = U
		goto f
	}
	if V != 95 {
		goto q
	}
	k = U
f:
	E = k
C:
	if E < 0 {
		g = d
		goto c
	}
	ac = l0
	x = E
	y = S
D:
	F = ac + x
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aC|32 == 120 {
		goto E
	}
	if uint32(y) <= uint32(x+1) {
		g = d
		goto c
	}
	f = F + 1
	aF = Fn27955(m, f)
	a = m.M
	if f == 0 {
		goto e
	}
	i = Fn27955(m, f)
	a = m.M
	if i == 0 {
		goto e
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(af != 95)&base.B2i32(af != 45) != 0 {
		goto r
	}
	if uint32(i) < 3 {
		goto r
	}
	ag = 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if ah == 45 {
		p = ag
		goto g
	}
	if ah != 95 {
		goto s
	}
	p = ag
g:
	G = p
F:
	if 0 <= G {
		ac = f
		x = G
		y = aF
		goto D
	}
	g = d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	c = g
	goto u
d:
	k = -1
	goto f
q:
	W = 0
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if X == 45 {
		k = W
		goto f
	}
	if X == 95 {
		k = W
		goto f
	}
	if h == 2 {
		goto d
	}
	j = 2
G:
	Y = l0 + j
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if base.B2i32(Z != 95)&base.B2i32(Z != 45) != 0 {
		goto m
	}
	if uint32(h) <= uint32(j+2) {
		goto m
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Y+2))))
	if base.B2i32(aa != 95)&base.B2i32(aa != 45) != 0 {
		goto m
	}
	E = j + 1
	goto C
p:
	if h == 1 {
		goto d
	}
	goto q
m:
	ab = j + 1
	if h != ab {
		j = ab
		goto G
	}
	goto d
E:
	ad = x + 2
	if y == ad {
		g = d
		goto c
	}
	l = y - ad
	n = Fn9485(m, l&-8+24)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	ae = n + 16
	if l != 0 {
		goto H
	}
I:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l+ae))) = uint8(aE)
	g = n
	goto c
a:
	return
H:
	base.MemoryCopy(m, ae, F+2, l)
	goto I
e:
	p = -1
	goto g
s:
	ai = 0
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if aj == 45 {
		p = ai
		goto g
	}
	if aj == 95 {
		p = ai
		goto g
	}
	if i == 2 {
		goto e
	}
	o = 2
J:
	ak = f + o
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if base.B2i32(al != 95)&base.B2i32(al != 45) != 0 {
		goto n
	}
	if uint32(i) <= uint32(o+2) {
		goto n
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(ak+2))))
	if base.B2i32(am != 95)&base.B2i32(am != 45) != 0 {
		goto n
	}
	G = o + 1
	goto F
r:
	if i == 1 {
		goto e
	}
	goto s
n:
	an = o + 1
	if i != an {
		o = an
		goto J
	}
	goto e
w:
	if ao == 1 {
		goto K
	}
	if c == 0 {
		goto b
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bh&64 != 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	az = bi - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ap = aJ
	goto x
o:
	aL = Fn27962(m, I, ar)
	a = m.M
	q = aL + I
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aM == 0 {
		goto L
	}
	aN = Fn27950(m, q, ar)
	a = m.M
	J = aN + q
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aO != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	A = q
	goto i
L:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = at
	A = at
	goto i
M:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
	A = q
	goto i
y:
	aW = Fn27962(m, L, au)
	a = m.M
	r = aW + L
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aX == 0 {
		goto N
	}
	aY = Fn27950(m, r, au)
	a = m.M
	N = aY + r
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aZ != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	s = r
	goto j
N:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = av
	s = av
	goto j
O:
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
	s = r
	goto j
B:
	a6 = Fn27962(m, Q, aw)
	a = m.M
	t = a6 + Q
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if a7 == 0 {
		goto P
	}
	a8 = Fn27950(m, t, aw)
	a = m.M
	R = a8 + t
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if a9 != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	u = t
	goto k
P:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = ax
	u = ax
	goto k
Q:
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
	u = t
	goto k
K:
	bf = Fn27955(m, l2)
	a = m.M
	Fn9576(m, l1, l2, bf, c)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2917(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, b, J, c, K, d, L, e, N, f, O, g, P, h, Q, i int32
	var R, j, S, k, T, l, U, n, V, o, W, p, X, q, Y, r int32
	var Z, s, aa, t, ab, u, ac, v, ad, w, ae, x, af, y, ag, z int32
	var ah, A, ai, B, aj, C, ak, D, al, E, am, F, an, G, ao, H int32
	var ap, aq int32
	switch l0 - 3 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	default:
	case 16:
		goto j
	case 17:
		goto k
	case 20:
		goto l
	case 21:
		goto m
	case 22:
		goto n
	case 25:
		goto o
	case 26:
		goto p
	case 27:
		goto q
	case 28:
		goto r
	}
a:
	return
b:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11795(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto s
	}
	goto a
r:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if an == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ao - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto a
	}
	goto b
q:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if al == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	F = am - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F == 0 {
		goto b
	}
	goto a
p:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if aj == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ak - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D == 0 {
		goto b
	}
	goto a
o:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ah == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ai - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B == 0 {
		goto b
	}
	goto a
n:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if af == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ag - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z == 0 {
		goto b
	}
	goto a
m:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ad == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ae - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x == 0 {
		goto b
	}
	goto a
l:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ab == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	v = ac - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v == 0 {
		goto b
	}
	goto a
k:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if Z == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	t = aa - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t == 0 {
		goto b
	}
	goto a
j:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if X == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	r = Y - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r == 0 {
		goto b
	}
	goto a
i:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if V == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	p = W - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p == 0 {
		goto b
	}
	goto a
h:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if T == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	n = U - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n == 0 {
		goto b
	}
	goto a
g:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if R == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	k = S - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k == 0 {
		goto b
	}
	goto a
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if P == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	i = Q - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i == 0 {
		goto b
	}
	goto a
e:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if N == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	g = O - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g == 0 {
		goto b
	}
	goto a
d:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if K == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	e = L - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e == 0 {
		goto b
	}
	goto a
c:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if I == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	c = J - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if c == 0 {
		goto b
	}
	goto a
s:
	return
}
func Fn3235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, c, f, z, A, g, B, C, D, h, E, F, G, H, i int32
	var q, I, J, r, K, L, b, d, e, j, s, N, k, t, O, P int32
	var Q, R, l, u, S, v, w, x, T, y, U, V, W, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(o) < uint32(l2) {
		goto d
	}
e:
	return 0
d:
	p = o
f:
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(c) <= 127 {
		goto g
	}
	if c != 8254 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == E {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = 126
	*(*uint8)(unsafe.Add(a, uint32(F+h))) = uint8(G)
a:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = W + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	if uint32(n) < uint32(l2) {
		p = n
		goto f
	}
	goto e
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != z {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
		A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*uint8)(unsafe.Add(a, uint32(A+f))) = uint8(c)
		goto a
	}
	return 15
j:
	if uint32(c-65377) <= 62 {
		goto k
	}
	if c == 8722 {
		goto l
	}
	b = c
m:
	if 65510 < uint32(b) {
		goto b
	}
	if uint32(b) <= 13261 {
		goto n
	}
	if uint32(b) < 19968 {
		goto b
	}
	if uint32(b) < 40865 {
		goto o
	}
	if uint32(b) < 63785 {
		goto b
	}
	if b == 65510 {
		goto b
	}
	d = 25473984
	e = -127570
c:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(e+(d+b<<1)))))
	if j != 65535 {
		goto p
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(N) < uint32(k+t) {
		goto r
	}
	if k != 0 {
		goto s
	}
t:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = P + Q
	goto a
h:
	if c != 165 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g != B {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
		C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		D = 92
		*(*uint8)(unsafe.Add(a, uint32(C+g))) = uint8(D)
		goto a
	}
	return 15
i:
	return 15
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if !(uint32(H) < uint32(i+2)) {
		q = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + q
		I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		J = 142
		*(*uint8)(unsafe.Add(a, uint32(I+i))) = uint8(J)
		r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r + q
		K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		L = c - -64
		*(*uint8)(unsafe.Add(a, uint32(r+K))) = uint8(L)
		goto a
	}
	return 15
p:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(R) < uint32(l+2) {
		goto u
	}
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l + u
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = 94
	w = base.I32_div_u_s(j&65535, v)
	x = 95
	T = w - x
	*(*uint8)(unsafe.Add(a, uint32(S+l))) = uint8(T)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y + u
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = j - w*v - x
	*(*uint8)(unsafe.Add(a, uint32(y+U))) = uint8(V)
	goto a
l:
	b = 65293
	goto m
n:
	if uint32(b-167) < 939 {
		goto v
	}
	if uint32(b) <= 8207 {
		goto b
	}
	d = 25422064
	e = -16416
	goto c
v:
	d = 25420176
	e = -334
	goto c
o:
	d = 25432176
	e = -39936
	goto c
q:
	return 1
r:
	return 15
s:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, O+t, s, k)
	goto t
u:
	return 15
}
func Fn3298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, w, x, l, n, o, p, y, z, A, B, S, q, r, T, U int32
	var s, c, e, d, f, g, V, h, C, i, j, t, u, W, v, k int32
	var D, E, F, X, G, H, I, J, K, L, Y, N, O, P, Q, Z int32
	var R, aa int32
	b = l3
	if uint32(b) <= 127 {
		goto f
	}
	if b == 58853 {
		goto g
	}
	if 65510 < uint32(b) {
		goto a
	}
	if uint32(b) <= 40891 {
		goto h
	}
	if uint32(b) < 57344 {
		goto a
	}
	if b == 65510 {
		goto a
	}
	l = -114688
	n = 25403840
c:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n+b<<1+l))))
	if o == 65535 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(p+2) {
		goto i
	}
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + y
	z = 65535
	A = 190
	B = base.I32_div_u_s(o&z, A)
	S = B - 127
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(S)
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + y
	r = o - B*A
	if uint32(r&z) <= 62 {
		goto j
	}
	U = r + 65
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(U)
	return 2
f:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = w + x
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(b)
	return x
g:
	return -1
a:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(s+4) {
		goto k
	}
	if b != 59335 {
		goto l
	}
	v = 7457
m:
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + k
	D = 12600
	E = base.I32_div_u_s(v, D)
	F = 127
	X = E - F
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(X)
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G + k
	H = v - E*D
	I = 65535
	J = 1260
	K = base.I32_div_u_s(H&I, J)
	L = 48
	Y = K | L
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(Y)
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N + k
	O = H - K*J
	P = 10
	Q = base.I32_div_u_s(O&I, P)
	Z = Q - F
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(Z)
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = R + k
	aa = O - Q*P | L
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(aa)
	return 4
h:
	if uint32(b-164) < 942 {
		goto n
	}
	if uint32(b) <= 7742 {
		goto a
	}
	l = -15486
	n = 25337536
	goto c
n:
	l = -328
	n = 25335648
	goto c
i:
	return -2
j:
	T = r | 64
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(T)
	return 2
k:
	return -2
l:
	c = 207
	e = 0
o:
	d = int32(uint32(c-e)>>1) + e
	f = *(*int32)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[24])))
	if uint32(f) < uint32(b) {
		goto p
	}
	if uint32(f) <= uint32(b) {
		goto b
	}
	h = d - 1
	if h == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[24])))
	if uint32(C) <= uint32(b) {
		t = h
		u = C
		goto d
	}
	i = h
	j = e
e:
	if uint32(j) < uint32(i) {
		c = i
		e = j
		goto o
	}
	t = d
	u = f
d:
	W = *(*int32)(unsafe.Add(a, uint32(t<<3)+uint32(_consts[25])))
	v = W + (b - u)
	goto m
q:
	t = d
	u = f
	goto d
b:
	goto q
p:
	g = d + 1
	if uint32(c) <= uint32(g) {
		i = c
		j = g
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(g<<3)+uint32(_consts[24])))
	if uint32(b) < uint32(V) {
		goto b
	}
	i = c
	j = g
	goto e
}
func Fn3393(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, s, t, u, h, v, w, x, i, y, z, c, A, B, C int32
	var D, E, F, G, H, I, J, K, L, N, O, P, Q, R, S, T int32
	var g, U, j, V, W, k, X, l, n, Y, Z, o, aa, ab, d, ac int32
	var ad, ae, af, ag, p, ah, b, ai int32
	var e, f int64
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch s {
	case 0:
		goto d
	default:
	case 9, 10, 12, 13, 32:
		goto e
	case 34:
		goto f
	case 39:
		goto g
	case 62:
		goto h
	}
i:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, af, l1, 27)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2533
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+44))
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = ah | 4
	b = l1
b:
	ai = m.G0
	m.G0 = ai + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if Q != 1 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3114(m, R, S, 14)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	U = *(*int32)(unsafe.Add(a, uint32(g)+44))
	j = U | 4
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = j
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if V&16 != 0 {
		goto j
	}
	Fn3365(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	X = *(*int32)(unsafe.Add(a, uint32(k)+44))
	l = k
	n = X
k:
	if n&1 != 0 {
		goto l
	}
	o = l
m:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, l0, o, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto n
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ae
	b = l2
	goto b
g:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if J&16 == 0 {
		goto o
	}
p:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	O = Fn3352(m, L, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2539
	b = l1 + 1
	goto b
f:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if D&16 == 0 {
		goto r
	}
s:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	H = Fn3352(m, F, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2538
	b = l1 + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if t&16 == 0 {
		goto u
	}
v:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+44)))
	if v&1 != 0 {
		goto w
	}
	i = h
x:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c == 0 {
		goto y
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	C = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = C
	b = l1 + 1
	goto b
e:
	b = l1 + 1
	goto b
u:
	Fn3365(m, l0)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto v
	}
a:
	return 0
w:
	Fn3366(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = x
	goto x
y:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if B == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto b
	}
	b = l2
	goto b
r:
	Fn3365(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
o:
	Fn3365(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
j:
	l = g
	n = j
	goto k
l:
	Fn3366(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = Z
	goto m
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ad == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto b
	}
	b = l2
	goto b
}
func Fn3509(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, aI, N, O, P, f, aJ, g, Q, h, R, S, aK, T, U, i int32
	var V, W, X, j, aL, Y, k, aM, aN, Z, aa, ab, aO, aP, ac, aQ int32
	var ad, aR, aS, aT, ae, c, l, aU, n, o, af, aV, aW, ag, d, p int32
	var aX, q, r, aY, s, ah, t, aZ, u, ai, v, aj, ak, a0, al, am int32
	var an, ao, ap, aq, w, a1, x, ar, y, z, a2, as, a3, at, au, av int32
	var a4, A, aw, ax, ay, B, a5, az, C, a6, a7, aA, aB, aC, a8, a9 int32
	var D, ba, bb, bc, bd, E, F, be, G, H, aD, bf, bg, aE, aF, e int32
	var I, bh, J, K, bi, L, aG, aH, bj, bk, bl int32
	_, _ = aN, a7
	b = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if aI&1 != 0 {
		goto s
	}
	an = b - 179
	if int32(1)<<(uint(an)%32)&1251 != 0 {
		goto t
	}
	ao = 0
u:
	if ao == 0 {
		goto v
	}
w:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if w == 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	x = a1 + w<<2 - 4
	ar = w
x:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	switch z - 180 {
	case 0, 5:
		goto y
	default:
	}
z:
	as = 64
	if 197 < uint32(z) {
		at = as
		goto A
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z<<5)+uint32(_consts[26])))
	at = base.B2i32(a3&as != 0)
A:
	if at&1 != 0 {
		goto f
	}
	au = ar - 1
	if au != 0 {
		x = x - 4
		ar = au
		goto x
	}
f:
	av = 0
B:
	if av != 0 {
		goto g
	}
	Fn3467(m, l0, l1, 25)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	return 1
b:
	Fn3467(m, l0, l1, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	return 1
e:
	bj = Fn3505(m, l0, l1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	return bj
h:
	aG = b - 31
	if int32(1)<<(uint(aG)%32)&1553 != 0 {
		goto C
	}
	aH = 0
D:
	if aH != 0 {
		goto b
	}
	if b == 101 {
		goto b
	}
	goto e
g:
	A = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if ax == A {
		goto c
	}
	ay = ax
	B = aw
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	az = *(*int32)(unsafe.Add(a, uint32(a5+ay<<2-4)))
	C = *(*int32)(unsafe.Add(a, uint32(az)+4))
	switch C - 113 {
	case 0, 29, 30, 32, 41, 42, 43, 44:
		goto i
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 31, 33, 34, 35, 36, 37, 38, 39, 40:
		goto c
	default:
	}
	switch C - 44 {
	case 0, 9:
		goto i
	default:
	}
c:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	D = *(*int32)(unsafe.Add(a, uint32(a8+a9<<2-4)))
	ba = *(*int32)(unsafe.Add(a, uint32(D)+4))
	switch ba - 180 {
	case 0:
		goto F
	default:
	case 5:
		goto G
	}
j:
	Fn3467(m, l0, l1, 23)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
k:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if F != 0 {
		goto H
	}
I:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if I != 0 {
		goto J
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2610
	return 0
s:
	N = b - 178
	if 11 < uint32(N) {
		goto h
	}
	O = int32(1) << (uint(N) % 32)
	if O&2371 == 0 {
		goto K
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if t == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	u = aZ + t<<2 - 4
	ai = t
L:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	aj = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if base.B2i32(b == ak)&base.B2i32(aj == 2) != 0 {
		am = v
		goto M
	}
	a0 = Fn3350(m, ak, aj, 64)
	a = m.M
	if a0 != 0 {
		goto m
	}
	al = ai - 1
	if al != 0 {
		u = u - 4
		ai = al
		goto L
	}
m:
	am = 0
M:
	if am == 0 {
		goto b
	}
	goto g
K:
	if O&132 == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if f == 0 {
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(P)))
	g = aJ + f<<2 - 4
	Q = f
N:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if base.B2i32(b == S)&base.B2i32(R == 2) != 0 {
		U = h
		goto O
	}
	aK = Fn3350(m, S, R, 64)
	a = m.M
	if aK != 0 {
		goto n
	}
	T = Q - 1
	if T != 0 {
		g = g - 4
		Q = T
		goto N
	}
n:
	U = 0
O:
	if U == 0 {
		goto b
	}
	i = 0
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if W == i {
		goto d
	}
	X = W
	j = V
P:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = *(*int32)(unsafe.Add(a, uint32(aL+X<<2-4)))
	k = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	switch k - 113 {
	case 0, 29, 30, 32, 41, 42, 43, 44:
		goto o
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 31, 33, 34, 35, 36, 37, 38, 39, 40:
		goto d
	default:
	}
	switch k - 44 {
	case 0, 9:
		goto o
	default:
	}
d:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(ab)))
	aP = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(aO+aP<<2-4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if aQ == ad {
		goto Q
	}
R:
	Fn3467(m, l0, l1, 23)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ae = aT
S:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l == 0 {
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	n = aU + l<<2 - 4
	o = l
T:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	aV = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if aV != ae {
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if aW != 2 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o - 1
p:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p != 0 {
		goto U
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2610
	return 1
o:
	if i == k {
		goto V
	}
W:
	aN = Fn2952(m, j)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if aa != 0 {
		X = aa
		j = Z
		goto P
	}
	goto d
V:
	aM = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if aM == i {
		goto d
	}
	goto W
Q:
	aR = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if aR == 2 {
		ae = ad
		goto S
	}
	goto R
a:
	return 0
X:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto p
q:
	ag = o - 1
	if ag != 0 {
		n = n - 4
		o = ag
		goto T
	}
	goto X
U:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	q = aX + p<<2 - 4
	r = p
Y:
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if aY != 25538056 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r - 1
	goto r
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	goto r
Z:
	s = r - 1
	if s != 0 {
		q = q - 4
		r = s
		goto Y
	}
	goto aa
t:
	ao = base.B2i32(uint32(an) <= 10)
	goto u
v:
	ap = b - 35
	if 6 < uint32(ap) {
		goto e
	}
	if int32(1)<<(uint(ap)%32)&97 == 0 {
		goto e
	}
	goto w
y:
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if a2 == 2 {
		av = y
		goto B
	}
	goto z
i:
	if A == C {
		goto ab
	}
ac:
	a7 = Fn2952(m, B)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if aB != 0 {
		ay = aB
		B = aA
		goto E
	}
	goto c
ab:
	a6 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if a6 == A {
		goto c
	}
	goto ac
G:
	bc = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if bc == 2 {
		goto k
	}
	goto j
F:
	bb = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if bb != 2 {
		goto j
	}
	goto k
H:
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	G = be + F<<2 - 4
	H = F - 1
ad:
	aD = *(*int32)(unsafe.Add(a, uint32(G)))
	bf = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	switch bf - 180 {
	case 0, 5:
		goto ae
	default:
	}
af:
	aE = H - 1
	if aE != -1 {
		G = G - 4
		H = aE
		goto ad
	}
	aF = 0
ag:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aF
	goto I
ae:
	bg = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if bg == 2 {
		aF = H
		goto ag
	}
	goto af
J:
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	J = bh + I<<2 - 4
	K = I
ah:
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if bi != 25538056 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K - 1
	goto l
aj:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	goto l
ai:
	L = K - 1
	if L != 0 {
		J = J - 4
		K = L
		goto ah
	}
	goto aj
C:
	aH = base.B2i32(uint32(aG) <= 10)
	goto D
}
func Fn3673(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, aq, d, i, P, ar, r, as, at, Q, R, au, S, s, t, av int32
	var aw, T, U, ax, n, V, W, u, ay, az, X, Y, aA, j, v, aB int32
	var aC, Z, aa, aD, w, x, y, z, aE, aF, ab, aG, aH, ac, ad, ae int32
	var e, f, g, o, aI, af, aJ, aK, p, q, ag, ah, ai, aj, aL, A int32
	var B, C, c, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var ak, b, aZ, al, D, E, a0, am, F, a1, an, G, H, a2, ao, I int32
	var a3, a4, J, K, k, l, L, a5, a6, N, a7, a8, O, a9, ba, ap int32
	h = 0
	aq = m.G0
	d = aq - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-6) <= 4294967290 {
		goto l
	}
	r = l0 + 48
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if as == 6 {
		goto m
	}
	Q = 1
	R = Fn9542(m, r, Q)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if R == 0 {
		p = r
		q = Q
		goto d
	}
	S = R
n:
	s = 1
	if i == s {
		goto o
	}
	t = l0 - -64
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if av == 6 {
		goto p
	}
	T = 2
	U = Fn9542(m, t, T)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if U == 0 {
		p = t
		q = T
		goto d
	}
	n = U
q:
	V = 2
	W = 9350794
	if uint32(i) < 3 {
		goto r
	}
	u = l0 + 80
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ay == 6 {
		goto s
	}
	X = 3
	Y = Fn9542(m, u, X)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if Y == 0 {
		p = u
		q = X
		goto d
	}
	j = Y
t:
	if i == 3 {
		e = V
		f = j
		g = W
		goto c
	}
	v = l0 + 96
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aB == 6 {
		goto u
	}
	Z = 4
	aa = Fn9542(m, v, Z)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if aa == 0 {
		p = v
		q = Z
		goto d
	}
	w = aa
v:
	x = w + 16
	y = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if i != 5 {
		e = y
		f = j
		g = x
		goto c
	}
	z = l0 + 112
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aE == 4 {
		goto w
	}
	ab = 5
	aG = Fn9548(m, z, d+12, ab)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if aG != 0 {
		e = y
		f = j
		g = x
		goto c
	}
	ac = 9
	ad = z
	ae = ab
x:
	ag = ac
	ah = ad
	ai = ae
	aj = 0
y:
	Fn9525(m, ag, ai, 0, aj, ah)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
e:
	m.G0 = d + 16
	return
f:
	if k == 0 {
		N = l
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if a5 == 0 {
		N = l
		goto h
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	N = base.B2i32(a6&223 != 81) & l
h:
	a7 = *(*int32)(unsafe.Add(a, _consts[27]))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = Fn3663(m, S, a7, J, N, L, K, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	if O == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	ba = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if ba&64 != 0 {
		goto z
	}
	ap = 262
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ap
	goto e
i:
	c = *(*int32)(unsafe.Add(a, _consts[28]))
	aM = *(*int32)(unsafe.Add(a, _consts[29]))
	if c == aM {
		goto B
	}
	aN = *(*int32)(unsafe.Add(a, _consts[30]))
	if c == aN {
		goto C
	}
	aO = *(*int32)(unsafe.Add(a, _consts[31]))
	if c == aO {
		goto D
	}
	aP = *(*int32)(unsafe.Add(a, _consts[32]))
	if c == aP {
		goto E
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[33]))
	if c == aQ {
		goto F
	}
	aR = *(*int32)(unsafe.Add(a, _consts[34]))
	if c == aR {
		goto G
	}
	aS = *(*int32)(unsafe.Add(a, _consts[35]))
	if c == aS {
		goto H
	}
	aT = *(*int32)(unsafe.Add(a, _consts[36]))
	if c == aT {
		goto I
	}
	aU = *(*int32)(unsafe.Add(a, _consts[37]))
	if c == aU {
		goto J
	}
	aV = *(*int32)(unsafe.Add(a, _consts[38]))
	if c == aV {
		goto K
	}
	aW = *(*int32)(unsafe.Add(a, _consts[39]))
	if c == aW {
		goto L
	}
	aX = 22737204
	aY = *(*int32)(unsafe.Add(a, _consts[40]))
	if aY == c {
		goto M
	}
	ak = 0
N:
	b = ak
a:
	if b == 0 {
		goto O
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	al = *(*int32)(unsafe.Add(a, _consts[41]))
	if al == 0 {
		goto P
	}
	D = al
	E = 25486388
Q:
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a0 == aZ {
		goto R
	}
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	if am != 0 {
		D = am
		E = E + 4
		goto Q
	}
	F = 0
j:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	an = *(*int32)(unsafe.Add(a, _consts[41]))
	if an == 0 {
		goto S
	}
	G = an
	H = 25486388
T:
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a2 == a1 {
		goto U
	}
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	if ao != 0 {
		G = ao
		H = H + 4
		goto T
	}
	I = 0
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	J = F
	K = A
	k = B
	l = base.B2i32(a4&223 != 81)
	L = C
	goto f
d:
	ag = 9
	ah = p
	ai = q
	aj = 4
	goto y
c:
	if n == 0 {
		A = e
		B = f
		C = g
		goto i
	}
	o = Fn3616(m, n, 2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if o == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if af == 0 {
		goto g
	}
	if o == 22722512 {
		goto g
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if aJ == 0 {
		goto g
	}
	J = o
	K = e
	k = f
	l = s
	L = g
	goto f
l:
	P = 1
	Fn9524(m, P, 5)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		ac = P
		ad = h
		ae = h
		goto x
	}
b:
	return
m:
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	S = at
	goto n
o:
	A = 2
	B = h
	C = 9350794
	goto i
p:
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	n = aw
	goto q
r:
	e = V
	f = h
	g = W
	goto c
s:
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	j = az
	goto t
u:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aC
	goto v
w:
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aF
	e = y
	f = j
	g = x
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 16
	Fn9533(m, 2, 8762239, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	goto e
B:
	b = 22737260
	goto a
C:
	b = 22737148
	goto a
D:
	b = 22737176
	goto a
E:
	b = 22737288
	goto a
F:
	b = 22737316
	goto a
G:
	b = 22737120
	goto a
H:
	b = 22737092
	goto a
I:
	b = 22737232
	goto a
J:
	b = 22737400
	goto a
K:
	b = 22737344
	goto a
L:
	b = 22737372
	goto a
M:
	ak = aX
	goto N
O:
	J = 22736532
	K = A
	k = B
	l = s
	L = C
	goto f
P:
	F = 0
	goto j
R:
	F = D
	goto j
S:
	I = 0
	goto k
U:
	I = G
	goto k
z:
	ap = 6
	goto A
}
func Fn3740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, C, j, h, b, f, c, D, q, r, O, E, P, Q, g, s int32
	var t, u, F, G, v, w, H, I, R, S, x, y, J, z, K, A int32
	var B, k, T, L, l, n, N, d, e, i, o int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = p + C
	if C == 0 {
		goto d
	}
	if uint32(l3) < 2 {
		goto d
	}
	h = p
	b = l2
g:
	f = h + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	D = base.I32_extend8_s(c)
	if 0 <= D {
		goto h
	}
	if uint32((D+95)&255) <= 62 {
		goto i
	}
	if f == j {
		goto j
	}
	r = h + 2
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	E = 1
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<(uint(E)%32))+uint32(_consts[42]))))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c<<(uint(E)%32))+uint32(_consts[43]))))
	g = P + Q
	if uint32(g-368) <= 641 {
		goto k
	}
l:
	if 11280 <= uint32(g) {
		goto e
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[44]))))
	if H == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	d = r
	e = b + 4
a:
	if uint32(j) <= uint32(d) {
		i = d
		o = e
		goto b
	}
	if uint32(e) < uint32(l2+l3<<2-4) {
		h = d
		b = e
		goto g
	}
	i = d
	o = e
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = j - i
	return (o - l2) >> 2
d:
	i = p
	o = l2
	goto b
h:
	q = b + 4
	if c != 126 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8254
	d = f
	e = q
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	d = f
	e = q
	goto a
m:
	if c != 92 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 165
	d = f
	e = q
	goto a
f:
	d = N
	e = b + 4
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 65216
	N = f
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	i = j
	o = b + 4
	goto b
e:
	x = 302
	y = 0
o:
	J = x + y
	z = int32(uint32(J) >> 1)
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J&-2)+uint32(_consts[45]))))
	if uint32(g) < uint32(K) {
		goto p
	}
	if uint32(g) <= uint32(K) {
		goto q
	}
	A = x
	B = z + 1
r:
	if B <= A {
		x = A
		y = B
		goto o
	}
	k = -1
	if uint32(c-253) < 3 {
		l = f
		n = k
		goto c
	}
	if c == 160 {
		l = f
		n = k
		goto c
	}
	if c == 128 {
		l = f
		n = k
		goto c
	}
	L = k
s:
	l = r
	n = L
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	N = l
	goto f
t:
	I = u << 1 & -4
	R = int32(*(*uint16)(unsafe.Add(a, uint32(I)+uint32(_consts[46]))))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	S = int32(*(*uint16)(unsafe.Add(a, uint32(I)+uint32(_consts[47]))))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	d = r
	e = b + 8
	goto a
k:
	s = 24
	t = 0
u:
	u = s + t
	F = int32(uint32(u) >> 1)
	G = int32(*(*uint16)(unsafe.Add(a, uint32(u&-2)+uint32(_consts[48]))))
	if uint32(g) < uint32(G) {
		goto v
	}
	if uint32(g) <= uint32(G) {
		goto t
	}
	v = s
	w = F + 1
w:
	if w <= v {
		s = v
		t = w
		goto u
	}
	goto l
v:
	v = F - 1
	w = t
	goto w
q:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[49]))))
	L = T | 131072
	goto s
p:
	A = z - 1
	B = y
	goto r
}
func Fn3850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, x, y, z, A, B, C, t, aa, ab, D, E, F, G, u int32
	var H, d, k, c, b, g, h, ac, ad, ae, af, I, ag, o, p, J int32
	var K, L, N, O, P, v, ah, ai, Q, R, q, aj, ak, r, s, S int32
	var T, U, V, W, X, w, al, am, Y, Z, e, f, l, n int32
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(i-j) < uint32(l1) {
		goto f
	}
	if l1 == 0 {
		l = j
		n = i
		goto c
	}
	F = j
	G = i
g:
	u = l0
	H = l1
	d = F
	k = G
h:
	c = H - 1
	b = *(*int32)(unsafe.Add(a, uint32(u)))
	if 256 <= uint32(b) {
		goto i
	}
	if b == 157 {
		goto d
	}
	if b == 144 {
		goto d
	}
	if b&253 == 141 {
		goto d
	}
	if b == 129 {
		goto d
	}
	if 4294967263 < uint32(b-160) {
		goto j
	}
d:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(b)
	e = d + 1
	f = k
a:
	if c != 0 {
		u = u + 4
		H = c
		d = e
		k = f
		goto h
	}
	l = e
	n = f
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	y = 1
	z = i - x - 16
	A = int32(uint32(z) >> (uint(y) % 32))
	if uint32(l1) < uint32(A) {
		goto k
	}
	B = l1
l:
	C = B + z
	t = Fn9502(m, x, y, C, 17)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if t == 0 {
		l = j
		n = i
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	D = 16
	E = t + D
	F = E + (j - ab) - D
	G = E + C
	goto g
k:
	B = A
	goto l
b:
	return
i:
	g = 22727504
	h = 3
m:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if b == ac {
		goto n
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(g+2))))
	if b == ad {
		goto o
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(g+4))))
	if b == ae {
		goto p
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(g+6))))
	if b == af {
		q = h
		goto e
	}
	I = h + 4
	if I != 35 {
		g = g + 8
		h = I
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	Fn3932(m, b, 2865, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(c) <= uint32(o-p) {
		e = p
		f = o
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	K = 1
	L = o - J - 16
	N = int32(uint32(L) >> (uint(K) % 32))
	if uint32(c) < uint32(N) {
		goto q
	}
	O = c
r:
	P = O + L
	v = Fn9502(m, J, K, P, 17)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if v == 0 {
		l = p
		n = o
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = v
	Q = 16
	R = v + Q
	e = R + (p - ai) - Q
	f = R + P
	goto a
e:
	aj = q | 128
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aj)
	e = d + 1
	f = k
	goto a
p:
	q = h - 1
	goto e
o:
	q = h - 2
	goto e
n:
	q = h - 3
	goto e
q:
	O = N
	goto r
j:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	Fn3932(m, b, 2865, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(c) <= uint32(r-s) {
		e = s
		f = r
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	T = 1
	U = r - S - 16
	V = int32(uint32(U) >> (uint(T) % 32))
	if uint32(c) < uint32(V) {
		goto s
	}
	W = c
t:
	X = W + U
	w = Fn9502(m, S, T, X, 17)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if w == 0 {
		l = s
		n = r
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = w
	Y = 16
	Z = w + Y
	e = Z + (s - am) - Y
	f = Z + X
	goto a
s:
	W = V
	goto t
}
func Fn4051(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, y, z, A, h, B, C, D, e, f, E, F, G, H, I int32
	var J, K, b, i, L, N, O, j, P, Q, R, S, T, U, k, V int32
	var W, X, Y, Z, l, aa, ab, ac, ad, ae, n, af, ag, ah, ai, aj int32
	var o, ak, al, am, an, ao, ap, p, aq, ar, as, at, au, q, av, r int32
	var aw, ax, s, ay, az, aA, t, aB, aC, aD, aE, aF, u, aG, aH, aI int32
	var aJ, aK, v, aL, aM, aN, aO, aP, w, aQ, aR, aS, aT, aU, g, aV int32
	var aW, x, aX int32
	d = m.G0
	c = d + -64
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	A = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d + -4
	if z == 8 {
		goto f
	}
	h = 0
g:
	B = Fn9561(m, y, h, 9067766, d+-16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+60))
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(H) <= 1 {
		goto i
	}
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(j)+856))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+20))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 1 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(p)+856))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+132))
	as = m.T0[ar].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch au {
	case 0:
		q = 28
		goto c
	case 1:
		goto m
	default:
	}
n:
	az = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if az&1 == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(t)+856))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+68))
	aD = m.T0[aC].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(u)+856))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+76))
	aI = m.T0[aH].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(v)+856))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+68))
	aN = m.T0[aM].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+856))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	aS = m.T0[aR].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn4094(m, aI, aN, aS)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c - -64
	return
f:
	h = l0 + 16
	goto g
a:
	return
h:
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	Fn11869(m, 0, 8914978, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
i:
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	Fn11869(m, 0, 8893983, d+-48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
j:
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = N
	Fn11869(m, 0, 8893983, d+-32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
k:
	T = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if T&1 == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(k)+856))
	W = *(*int32)(unsafe.Add(a, uint32(V)+68))
	X = m.T0[W].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+856))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+76))
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(n)+856))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+68))
	ah = m.T0[ag].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+856))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	am = m.T0[al].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn4094(m, ac, ah, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
o:
	g = Fn9493(m, 1, 12)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	aW = *(*int32)(unsafe.Add(a, _consts[52]))
	x = Fn4117(m, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	*(*int32)(unsafe.Add(a, uint32(x-8))) = g
	goto b
c:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(r)+856))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+q)))
	s = m.T0[ax].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if s != 0 {
		goto o
	}
	goto n
m:
	q = 24
	goto c
}
func Fn4222(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, ad, b, e, f, g, D, ae, af, q, h, E, i, r, F, G int32
	var ag, ah, H, I, ai, aj, J, s, j, t, u, K, L, ak, al, N int32
	var O, P, am, v, Q, k, an, w, R, ao, ap, x, y, l, S, n int32
	var o, z, T, U, aq, ar, V, W, as, at, X, A, p, B, C, Y int32
	var Z, au, av, aa, ab, ac, aw, c int32
	d = 0
	ad = m.G0
	b = ad - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[53]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = (l0 + 7) & -8
	if uint32(g) <= uint32(f) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	Fn4139(m, 2, 9237997, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[53]))
	h = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if h <= 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if h != 1 {
		goto g
	}
	u = d
	K = d
h:
	L = *(*int32)(unsafe.Add(a, uint32(E+K<<2)))
	ak = *(*int32)(unsafe.Add(a, uint32(L)+4))
	al = *(*int32)(unsafe.Add(a, uint32(L)+8))
	N = ak - al
	if uint32(u) < uint32(N) {
		goto i
	}
	O = u
j:
	P = O
k:
	if uint32(P) <= 65535 {
		goto c
	}
	c = 0
a:
	m.G0 = b + 32
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	Fn4139(m, 2, 9237997, b+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[53]))
	l = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if l <= x {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	n = 0
	if l != 1 {
		goto l
	}
	C = n
	Y = n
m:
	Z = *(*int32)(unsafe.Add(a, uint32(S+Y<<2)))
	au = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	av = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	aa = au - av
	if uint32(C) < uint32(aa) {
		goto n
	}
	ab = C
o:
	ac = ab
p:
	if uint32(ac) <= 65535 {
		goto e
	}
	c = x
	goto a
q:
	v = ae
	Q = D
r:
	k = *(*int32)(unsafe.Add(a, uint32(v)))
	an = *(*int32)(unsafe.Add(a, uint32(k)+4))
	w = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(an-w) < uint32(g) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = g + w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f - g
	ao = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c = ao + w
	goto a
f:
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if D <= 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	goto q
b:
	return 0
c:
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(am)
	c = 0
	goto a
g:
	i = E
	r = d
	F = d
t:
	G = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = ag - ah
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	ai = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = ai - aj
	if uint32(r) < uint32(J) {
		goto u
	}
	s = r
v:
	if uint32(s) < uint32(H) {
		goto w
	}
	j = s
x:
	t = F + 2
	if h&2147483646 != t {
		i = i + 8
		r = j
		F = t
		goto t
	}
	if h&1 == 0 {
		P = j
		goto k
	}
	u = j
	K = t
	goto h
u:
	s = J
	goto v
w:
	j = H
	goto x
i:
	O = N
	goto j
s:
	R = Q - 1
	if R != 0 {
		v = v + 4
		Q = R
		goto r
	}
	goto d
e:
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+16)) = uint8(aw)
	c = x
	goto a
l:
	o = S
	z = n
	T = n
y:
	U = *(*int32)(unsafe.Add(a, uint32(o+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(U)+8))
	V = aq - ar
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	as = *(*int32)(unsafe.Add(a, uint32(W)+4))
	at = *(*int32)(unsafe.Add(a, uint32(W)+8))
	X = as - at
	if uint32(z) < uint32(X) {
		goto z
	}
	A = z
A:
	if uint32(A) < uint32(V) {
		goto B
	}
	p = A
C:
	B = T + 2
	if l&2147483646 != B {
		o = o + 8
		z = p
		T = B
		goto y
	}
	if l&1 == 0 {
		ac = p
		goto p
	}
	C = p
	Y = B
	goto m
z:
	A = X
	goto A
B:
	p = V
	goto C
n:
	ab = aa
	goto o
}
func Fn4312(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, Q, b, g, w, R, x, k, S, T, h, l, U, V, y, W int32
	var X, n, Y, Z, z, aa, ab, o, p, q, A, B, C, D, ac, f int32
	var ad, ae, r, af, s, ag, ah, c, t, ai, aj, E, d, ak, F, i int32
	var G, H, I, J, al, am, an, ao, K, L, u, ap, v int32
	var N, aq, O, P, j int64
	e = 0
	Q = m.G0
	b = Q - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g-5) <= 4294967291 {
		goto g
	}
	x = l0 + 48
	k = 9
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S != 7 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	if g == 1 {
		f = e
		goto b
	}
	h = l0 - -64
	if uint32(g) < 3 {
		f = h
		goto b
	}
	l = l0 + 80
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if U == 4 {
		goto i
	}
	y = 3
	W = Fn9548(m, l, b+204, y)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		o = l
		p = y
		q = k
		goto d
	}
j:
	if g != 4 {
		f = h
		goto b
	}
	n = l0 + 96
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if Y == 4 {
		goto k
	}
	z = 4
	aa = Fn9548(m, n, b+200, z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		f = h
		goto b
	}
	o = n
	p = z
	q = k
d:
	A = o
	B = p
	C = q
	D = 0
l:
	Fn9525(m, C, B, 0, D, A)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	m.G0 = b + 208
	return
b:
	ad = Fn4310(m, T, b+72, 1, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if r < 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if 1000000000 <= uint32(s) {
		goto o
	}
	if r|s == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(r)
	c = b + 32
	t = b + 16
	if t != 0 {
		goto q
	}
	E = -1
r:
	d = Fn12086(m, b+72, E)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	if d <= 0 {
		goto e
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
e:
	if d == -1 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if K != 0 {
		goto t
	}
	L = d
u:
	if d != 0 {
		goto v
	}
	u = L
w:
	Fn4308(m, u, b+32, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	v = 4
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	goto c
g:
	w = 1
	Fn9524(m, w, 4)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		o = e
		p = e
		q = w
		goto d
	}
a:
	return
h:
	A = x
	B = 1
	C = k
	D = 6
	goto l
i:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = V
	goto j
k:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Z
	f = h
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
n:
	Fn9533(m, 3, 9211118, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
o:
	Fn9533(m, 4, 9158365, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto c
p:
	Fn11873(m, 9211753, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto c
q:
	N = 2147483647
	ai = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aj = base.I32_div_s(ai, int32(1000000))
	aq = *(*int64)(unsafe.Add(a, uint32(t)))
	O = base.I64_extend_i32_s(aj) + aq*1000
	if N <= O {
		goto x
	}
	P = O
y:
	E = base.I32_wrap_i64(P)
	goto r
x:
	P = N
	goto y
s:
	F = 2
	i = *(*int32)(unsafe.Add(a, _consts[54]))
	if i == 6 {
		v = F
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = i
	G = *(*int32)(unsafe.Add(a, _consts[56]))
	if G == 0 {
		goto z
	}
	I = G
A:
	if uint32(i) <= 76 {
		goto B
	}
	J = 0
C:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[57]))))
	am = *(*int32)(unsafe.Add(a, uint32(I)+20))
	an = Fn27816(m, al+24457136, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	Fn8924(m, 0, 2, 8580213, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	v = F
	goto f
z:
	H = 25709480
	*(*int32)(unsafe.Add(a, _consts[56])) = H
	I = H
	goto A
B:
	J = i
	goto C
t:
	L = K
	goto u
v:
	u = d
	goto w
}
func Fn4389(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, j, c, I, J, K, e, L, N, O, P, k, Q int32
	var R, S, p, T, U, V, W, X, q, l, Y, Z, aa, r, ab, ac int32
	var ad, ae, af, s, t, ag, u, ah, g, v, ai, w, d, h, x, y int32
	var aj, ak, al, z, f, A, B, am, n, C, an, ao, ap, i, aq, o int32
	var D, ar, E, as, at int32
	var au int64
	_, _, _, _, _ = U, W, ac, ae, as
	F = m.G0
	b = F - 128
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != 0 {
		goto e
	}
	j = 0
	c = Fn9264(m, 8436597, 8425703, j, j, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(e-24)))
	if L == 0 {
		goto g
	}
	if c == 0 {
		goto h
	}
	k = e - 12
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	Fn9247(m, c, 9293377, b+112)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	T = *(*int32)(unsafe.Add(a, uint32(p)+12))
	U = Fn9240(m, c, p+16, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn9240(m, c, 9355080, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	q = e - 8
	l = *(*int32)(unsafe.Add(a, uint32(q)))
	if l == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == Y {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	Fn9247(m, c, 9293372, b+96)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ac = Fn9240(m, c, r+16, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn9240(m, c, 9355080, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	s = e - 72
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != 0 {
		goto i
	}
	u = 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	Fn9247(m, c, 9325789, b+80)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	if g == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if v == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+16))
	w = 0
	d = ai
	h = w
	x = w
	y = v
k:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aj&4 != 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = al
	f = ak
	A = h
	B = d + 24
m:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if am != 0 {
		goto n
	}
o:
	E = y - 1
	if E != 0 {
		d = B
		h = A
		x = f
		y = E
		goto k
	}
d:
	as = Fn9230(m, c, 3)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	m.G0 = b + 128
	return
e:
	Fn9523(m)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto b
	}
a:
	return
f:
	Fn9523(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
g:
	N = *(*int32)(unsafe.Add(a, uint32(e)+16))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 16
	Fn11869(m, 0, 8893807, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	ag = *(*int32)(unsafe.Add(a, uint32(t)+24))
	u = ag
	goto j
l:
	z = h
	f = x
	A = h + 1
	B = d + 16
	goto m
n:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9247(m, c, 9336553, b+48)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
q:
	ap = *(*int32)(unsafe.Add(a, uint32(n)+32))
	i = *(*int32)(unsafe.Add(a, uint32(n)+36))
	if i != 0 {
		goto r
	}
	o = 0
s:
	au = *(*int64)(unsafe.Add(a, uint32(n)+52))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = base.I64_rotl(au, int64(32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	if i != 0 {
		goto t
	}
	D = 9355702
u:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	Fn9247(m, c, 9324634, b+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto o
p:
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	Fn9247(m, c, 9307942, b - -64)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto q
r:
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = aq
	goto s
t:
	D = i + 16
	goto u
}
func Fn4494(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, c, b, J, r, K, L, N, O, s, P, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, t, ad, l, e, ae, u, v, f int32
	var af, n, ag, w, ah, x, y, ai, z, aj, ak, al, A, am, an, B int32
	var ao, g, ap, h, aq, i, C, j, ar, D, E, k, as, o, at, F int32
	var au, p, av, q, aw, G, ax, H, d int32
	_, _, _ = K, N, S
	I = m.G0
	c = I - 48
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if J != 0 {
		goto g
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+51)))
	if ai != 1 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = *(*int32)(unsafe.Add(a, uint32(z)+56))
	if aj != b {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+40))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if ak < al {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if A != 0 {
		goto h
	}
	B = z
i:
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	g = Fn27096(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	if g == 0 {
		goto j
	}
	if g == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)+28))
	i = aq
l:
	if int32(1)<<(uint(i)%32)&4614 != 0 {
		goto m
	}
	C = 0
n:
	if C == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if F == 0 {
		goto p
	}
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	p = au
q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = p
	if p != 0 {
		goto d
	}
	Fn4492(m, b, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
d:
	q = 0
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aw == q {
		d = q
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if ax <= G {
		d = q
		goto b
	}
	H = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G + H
	d = H
b:
	m.G0 = c + 48
	return d
g:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = r
	switch l1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	default:
		d = 0
		goto b
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s != 0 {
		goto x
	}
y:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	S = Fn11843(m, c+40, 0, 8569208, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if l1&-2 == 4 {
		goto z
	}
A:
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Z = Fn27097(m, X, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	ab = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Fn9438(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == 0 {
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)+28))
	l = ad
C:
	if uint32(l-3) <= 4294967293 {
		goto D
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if w == 0 {
		goto E
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ah
F:
	if x == 0 {
		goto G
	}
	y = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	d = y
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	N = Fn11843(m, c+44, 0, 8958683, c+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	K = Fn11843(m, c+44, 0, 8958695, c+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 9020015
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 9018885
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 9118524
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 9018149
	goto c
a:
	return 0
x:
	Fn27076(m, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto y
z:
	U = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Fn9438(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto A
B:
	l = 7
	goto C
D:
	e = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if u == e {
		n = e
		goto e
	}
	v = u + 132
H:
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	if f == 0 {
		n = e
		goto e
	}
	af = int32(*(*int8)(unsafe.Add(a, uint32(f)+4)))
	if 67 != af {
		v = f
		goto H
	}
	n = f + 5
e:
	Fn4465(m, ae, l0, l, n, 0, 8975566, 664)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = e
	goto b
E:
	x = 0
	goto F
G:
	d = 0
	goto b
h:
	Fn27076(m, A)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	B = an
	goto i
j:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+51)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	d = h
	goto b
k:
	i = 7
	goto l
m:
	C = base.B2i32(uint32(i) <= 12)
	goto n
o:
	j = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if D == j {
		o = j
		goto f
	}
	E = D + 132
I:
	k = *(*int32)(unsafe.Add(a, uint32(E)))
	if k == 0 {
		o = j
		goto f
	}
	as = int32(*(*int8)(unsafe.Add(a, uint32(k)+4)))
	if 67 != as {
		E = k
		goto I
	}
	o = k + 5
f:
	Fn4465(m, ar, l0, i, o, 0, 8975566, 696)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = j
	goto b
p:
	p = 0
	goto q
}
func Fn4866(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, e, i, f, g, j, H, I, J, K, L, N, x, c, O, k int32
	var P, Q, y, R, q, S, T, U, z, V, W, r, s, X, A, t int32
	var B, l, n, Y, C, Z, aa, D, u, E, v, o, ab, ac, ad, ae int32
	var w, F, af, ag, ah, ai, aj, ak, al, am, an, ao, b, p, ap, aq int32
	var ar, as, h int32
	var at, au, av, aw, ax, d int64
	_, _, _ = S, V, al
	G = m.G0
	e = G - 48
	m.G0 = e
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+48))
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(j) < 15 {
		goto e
	}
	at = *(*int64)(unsafe.Add(a, uint32(g)+16))
	au = *(*int64)(unsafe.Add(a, uint32(g+23)))
	if at^7867277767369846830|(au^7022344802737087853) != 0 {
		goto e
	}
	if j == 19 {
		goto i
	}
	if uint32(j) < 31 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+88))
	L = Fn11250(m, K+36, g+32, j-30)
	a = m.M
	if L != 0 {
		goto c
	}
	h = 1
b:
	m.G0 = e + 48
	return h
e:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+106)))
	if N&2 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	x = 0
	c = Fn11845(m, x, 8674967, e+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = f + 24
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if P != 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+16))
	y = base.B2i32(Q != 0)
l:
	R = *(*int32)(unsafe.Add(a, uint32(f)+88))
	q = R + 36
	if y == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z == 0 {
		goto n
	}
	r = z
o:
	s = *(*int32)(unsafe.Add(a, uint32(q)+16))
	X = *(*int32)(unsafe.Add(a, uint32(q)+12))
	A = *(*int32)(unsafe.Add(a, uint32(s+(X|r)<<2)))
	if A == -1 {
		goto p
	}
	t = A + s
	B = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if B == c {
		v = t
		goto f
	}
	l = t
	n = B
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if Y != r {
		goto d
	}
	if n == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C != Z {
		goto d
	}
	aa = Fn27942(m, n+16, c+16, C)
	a = m.M
	if aa == 0 {
		v = l
		goto f
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if D == -1 {
		goto r
	}
	u = D + s
	E = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if E != c {
		l = u
		n = E
		goto q
	}
	v = u
f:
	o = v
g:
	if o != 0 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	F = Fn11283(m, w+36, c, e+32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if F != 0 {
		goto t
	}
	Fn9438(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(e))) = ak + 16
	al = Fn11843(m, i, 0, 9279805, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = 2
	goto b
c:
	h = 0
	goto b
i:
	av = *(*int64)(unsafe.Add(a, uint32(g)+16))
	aw = *(*int64)(unsafe.Add(a, uint32(g+24)))
	ax = *(*int64)(unsafe.Add(a, uint32(g+27)))
	if av^7867277767369846830|(aw^3342080360130376805)|(ax^7955998168069726564) != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+88))
	I = Fn4865(m, H+200, f, i)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		h = I
		goto b
	}
a:
	return 0
j:
	h = 0
	goto b
k:
	y = 1
	goto l
m:
	S = Fn11308(m, q, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = x
	goto b
n:
	V = Fn11765(m, c)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = W
	goto o
p:
	o = 0
	goto g
r:
	o = 0
	goto g
s:
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	ac = Fn4865(m, k, ab, i)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	h = ac
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(F))) = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = d
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+97)) = d
	ap = 48
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+105)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	aq = 64
	*(*uint16)(unsafe.Add(a, uint32(b)+106)) = uint16(aq)
	ar = Fn4865(m, k, b, i)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	h = ar
	goto b
u:
	an = Fn9467(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	b = an
	goto h
t:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(w)+40)))
	if ag&128 == 0 {
		goto u
	}
	ah = Fn9436(m, 112)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	b = ah
	goto h
}
func Fn5248(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, c, I, J, b, K, t, L, g, N, O, P, Q, R, S, T int32
	var d, i, U, u, V, v, W, X, Y, n, w, Z, aa, ab, ac, x int32
	var ad, ae, af, j, ag, y, z, o, e, p, h, A, q, B, C, k int32
	var l, D, E, ah, ai, aj, r, ak, al, f, am, an, F, ao, s, ap int32
	var G, aq int32
	_ = ae
	H = m.G0
	c = H - 16
	m.G0 = c
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if I == 8 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = c + 16
	return
h:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if K != 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if g != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	P = Fn5545(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P < 0 {
		goto k
	}
	S = Fn5306(m, l0, l1, b, 9066653, c, c+4, 0, c+8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == -1 {
		goto l
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if U&2 != 0 {
		goto m
	}
	Z = Fn5446(m, b, i, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if 0 <= Z {
		goto d
	}
	Fn9438(m, i)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
f:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(J-8)))
	if b != 0 {
		goto h
	}
	goto g
i:
	t = 0
	Fn8924(m, t, 1, 9288428, t)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto a
	}
b:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if N&64 == 0 {
		O = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = O + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
k:
	Fn5012(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
d:
	Fn9438(m, i)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if x == 0 {
		goto n
	}
	if x&2 != 0 {
		goto e
	}
	j = Fn5458(m, b, c+12)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if j != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if u != 0 {
		goto q
	}
r:
	Fn11741(m, b+136, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+140))
	n = Y
	w = X
s:
	if d != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + n
	goto d
q:
	V = *(*int32)(unsafe.Add(a, uint32(b)+144))
	v = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(V-v) {
		n = v
		w = u
		goto s
	}
	goto r
t:
	base.MemoryCopy(m, n+w, i, d)
	goto u
n:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = Fn5514(m, l0, l1, b, 0, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
e:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = Fn5549(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(r))) = 3859
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(al)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if am != 10 {
		goto v
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	G = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	if G&65280 == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aq + 1
	goto a
o:
	y = 9121617
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if z == 0 {
		goto w
	}
	o = j + 1
	e = y
	p = 6
	h = z
x:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h != A {
		k = e
		l = h
		goto c
	}
	if A == 0 {
		k = e
		l = h
		goto c
	}
	if p == 0 {
		k = e
		l = h
		goto c
	}
	q = 1
	B = e + q
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if C != 0 {
		o = o + q
		e = B
		p = p - q
		h = C
		goto x
	}
	k = B
	l = 0
c:
	D = k
	E = l
y:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	Fn9438(m, j)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if E-ah == 0 {
		goto e
	}
	goto p
w:
	D = y
	E = 0
	goto y
v:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if F&65280 == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
	goto a
}
func Fn5249(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, c, I, J, b, K, t, L, g, N, O, P, Q, R, S, T int32
	var d, i, U, u, V, v, W, X, Y, n, w, Z, aa, ab, ac, x int32
	var ad, ae, af, j, ag, y, z, o, e, p, h, A, q, B, C, k int32
	var l, D, E, ah, ai, aj, r, ak, al, f, am, an, F, ao, s, ap int32
	var G, aq int32
	_ = ae
	H = m.G0
	c = H - 16
	m.G0 = c
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if I == 8 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = c + 16
	return
h:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if K != 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if g != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	P = Fn5545(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P < 0 {
		goto k
	}
	S = Fn5306(m, l0, l1, b, 9066653, c, c+4, 0, c+8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == -1 {
		goto l
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if U&2 != 0 {
		goto m
	}
	Z = Fn5446(m, b, i, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if 0 <= Z {
		goto d
	}
	Fn9438(m, i)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
f:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(J-8)))
	if b != 0 {
		goto h
	}
	goto g
i:
	t = 0
	Fn8924(m, t, 1, 9288376, t)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto a
	}
b:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if N&64 == 0 {
		O = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = O + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
k:
	Fn5012(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
d:
	Fn9438(m, i)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if x == 0 {
		goto n
	}
	if x&2 != 0 {
		goto e
	}
	j = Fn5458(m, b, c+12)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if j != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if u != 0 {
		goto q
	}
r:
	Fn11741(m, b+136, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+140))
	n = Y
	w = X
s:
	if d != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + n
	goto d
q:
	V = *(*int32)(unsafe.Add(a, uint32(b)+144))
	v = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(V-v) {
		n = v
		w = u
		goto s
	}
	goto r
t:
	base.MemoryCopy(m, n+w, i, d)
	goto u
n:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = Fn5517(m, l0, l1, b, 0, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
e:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = Fn5549(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(r))) = 3860
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(al)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if am != 10 {
		goto v
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	G = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	if G&65280 == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aq + 1
	goto a
o:
	y = 9121617
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if z == 0 {
		goto w
	}
	o = j + 1
	e = y
	p = 6
	h = z
x:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h != A {
		k = e
		l = h
		goto c
	}
	if A == 0 {
		k = e
		l = h
		goto c
	}
	if p == 0 {
		k = e
		l = h
		goto c
	}
	q = 1
	B = e + q
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if C != 0 {
		o = o + q
		e = B
		p = p - q
		h = C
		goto x
	}
	k = B
	l = 0
c:
	D = k
	E = l
y:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	Fn9438(m, j)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if E-ah == 0 {
		goto e
	}
	goto p
w:
	D = y
	E = 0
	goto y
v:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if F&65280 == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
	goto a
}
func Fn5574(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, c, t, l, b, N, O, n, u, v, w, j, o, e, P, Q int32
	var R, S, T, k, U, x, p, y, V, z, W, A, X, Y, Z, aa int32
	var ab, ac, d, B, ad, C, ae, q, r, af, D, f, E, g, ag, F int32
	var G, ah, ai, aj, h, H, ak, I, al, J, am, K, an, s, ao, ap int32
	var aq, i int32
	L = m.G0
	c = L - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	if t != 0 {
		goto h
	}
	ap = Fn6305(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	i = ap
b:
	m.G0 = c + 16
	return i
h:
	l = 2
i:
	b = Fn6305(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	v = base.I32_rem_u_s(O, u)
	w = n
	j = 0
	o = u
j:
	e = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(v) < uint32(j) {
		k = o
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(P+j) <= uint32(v) {
		k = o
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	R = Fn5545(m, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	k = T
f:
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = U + j
	if uint32(x) < uint32(k) {
		w = e
		j = x
		o = k
		goto j
	}
l:
	y = 0
	Fn8924(m, y, 8, 8838658, y)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if z&64 != 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	A = W - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto g
	}
	if z&128 != 0 {
		goto m
	}
	Fn9438(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
g:
	aa = Fn6305(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	i = aa
	goto b
n:
	s = 0
	Fn8924(m, s, 2, 8892462, s)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		i = s
		goto b
	}
a:
	return 0
o:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if d == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B&64 != 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	C = ad - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto c
	}
	if B&128 != 0 {
		goto p
	}
	Fn9438(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(p)+108))
	if r == 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)+12))
	D = r + 16
	f = af
r:
	E = q + f
	g = Fn9485(m, E&-8+24)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	F = g + 16
	if f != 0 {
		goto s
	}
t:
	if q != 0 {
		goto u
	}
v:
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = g
	ah = Fn5571(m, p, G+12)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		i = b
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if H&64 != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	I = ak - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto d
	}
	if H&128 != 0 {
		goto w
	}
	Fn9438(m, h)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if J&64 != 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	K = am - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		goto e
	}
	if J&128 != 0 {
		goto x
	}
	Fn9438(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	if l != 0 {
		l = l - 1
		goto i
	}
	goto n
k:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if p != 0 {
		goto o
	}
	goto l
m:
	Fn27978(m, b)
	a = m.M
	X = Fn6305(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	i = X
	goto b
p:
	Fn27978(m, d)
	a = m.M
	goto c
q:
	D = 22812912
	f = 17
	goto r
s:
	base.MemoryCopy(m, F, D, f)
	goto t
u:
	base.MemoryCopy(m, f+F, b+16, q)
	goto v
w:
	Fn27978(m, h)
	a = m.M
	goto d
x:
	Fn27978(m, b)
	a = m.M
	goto e
}
func Fn6066(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, B, C, D, e, q, E, F, r, G, j, H, I, J, K int32
	var L, N, O, P, d, k, Q, f, l, R, g, S, n, T, s, U int32
	var t, V, W, h, o, i, X, Y, c, Z, aa, ab, ac, u, v, ad int32
	var ae, w, af, ag, ah, p, ai, x, aj, y, ak, al, am, z, an, ao int32
	var ap int64
	_ = an
	A = m.G0
	b = A - 16
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(D-16)))
	if e == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if H == 1 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(j)+68))
	d = P
k:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d+24))))
	if base.B2i32(2 <= uint32(k-63))&base.B2i32(k != 164) == 0 {
		goto l
	}
m:
	d = d + 28
	goto k
a:
	m.G0 = b + 16
	return
h:
	Fn9523(m)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto a
	}
b:
	return
i:
	q = *(*int32)(unsafe.Add(a, _consts[58]))
	if q != 0 {
		goto n
	}
o:
	r = 0
	Fn11869(m, r, 8491073, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
n:
	E = *(*int32)(unsafe.Add(a, uint32(q)+16))
	F = *(*int32)(unsafe.Add(a, _consts[59]))
	if E == F {
		goto a
	}
	goto o
c:
	am = *(*int32)(unsafe.Add(a, _consts[59]))
	z = 0
	an = Fn10001(m, am, z, 8780831, z)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto a
d:
	if n&255 != 11 {
		goto p
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	if o != 2 {
		goto q
	}
	c = Fn9460(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	ap = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(ab)
e:
	p = 262
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ai == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	y = aj - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	goto a
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j)+7)))
	if I&4 != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = Fn9660(m, b, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == -1 {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	n = N
	goto d
r:
	if k != 64 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if f == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if g&65280 == 0 {
		n = g
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = S + 1
	n = g
	goto d
l:
	Q = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if Q == O+1 {
		goto r
	}
	goto m
p:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if T == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	t = U - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
s:
	ac = *(*int32)(unsafe.Add(a, uint32(h)+16))
	u = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	v = 16
	ad = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+20))
	w = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	af = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ag = Fn11779(m, u+v, ad, 9158084, 2, w+v, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag
	goto e
q:
	if o == 517 {
		goto s
	}
	if o != 65 {
		p = 1
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if X&64 != 0 {
		p = 6
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	goto e
}
func Fn6838(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, p, B, C, D, E, i, q, r, f, s, d, j, t, F int32
	var u, G, H, I, v, J, K, w, x, k, L, N, l, O, P, Q int32
	var R, S, T, y, z, U, V, g, W, X, Y, Z, aa, h, e, ab int32
	var n, o, ac, A, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	_ = al
	c = m.G0
	b = c + -64
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -4
	C = Fn9560(m, B, 8580241, c+-48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto b
	}
	i = p - 24
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 0 < r {
		goto e
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	L = Fn8012(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	l = Fn8017(m, c+-12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Q = Fn8018(m, l, c+-32, k+P, c+-12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if S != 4 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(p-12))) = T
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if z != 58 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 1
	g = Fn8017(m, c+-12)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Y = Fn8018(m, g, c+-32, k+X, c+-12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto c
	}
	Fn8016(m, c+-12, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(i)))
	e = Fn9459(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	if A&65280 != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 1
	if n != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = e
l:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	ae = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ae + 1
	goto g
b:
	m.G0 = b - -64
	return
a:
	return
e:
	f = q
	s = r
m:
	d = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if d == 0 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
p:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	t = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s - t
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	v = I - t
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = v
	if v != 0 {
		goto d
	}
	Fn9438(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	Fn11796(m, c+-32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if 0 < x {
		f = w
		s = x
		goto m
	}
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	goto p
c:
	af = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn8013(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai - aj
	ak = *(*int32)(unsafe.Add(a, _consts[62]))
	al = Fn10001(m, ak, 0, 8540904, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
h:
	if z != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn8013(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
i:
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ad + 1
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = e
	goto l
}
func Fn7226(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, aq, b, C, D, E, F, r, s, ar, as, G, at, g, t, au int32
	var H, I, av, J, K, aw, ax, ay, L, c, az, N, aA, aB, aC, u int32
	var O, aD, P, Q, d, k, aE, aF, aG, h, e, R, S, aH, T, aI int32
	var U, f, V, v, W, aJ, X, w, Y, aK, Z, x, aa, l, n, aL int32
	var ab, aM, aN, ac, y, ad, z, o, aO, aP, ae, aQ, aR, af, aS, aT int32
	var aU, aV, A, ag, aW, i, ah, aX, aY, aZ, ai, a0, aj, a1, ak, al int32
	var p, a2, a3, am, B, q, a4, a5, an, a6, a7, ao, a8, a9, ba, bb int32
	var ap int32
	_, _ = aU, ba
	j = 0
	aq = m.G0
	b = aq - 48
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	switch l2 {
	case 0:
		goto k
	case 1:
		F = 8772081
		r = 5645
		s = j
		goto l
	default:
	}
	D = 1
	E = 0
m:
	F = 9225998
	r = E
	s = D
l:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25552272
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25552224
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 40
	ar = Fn9560(m, C, F, b+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if ar == -1 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if G != 0 {
		goto n
	}
o:
	aA = Fn11253(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aA
	aC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	u = *(*int32)(unsafe.Add(a, uint32(aC)))
	O = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if O == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)+16))
	P = j
	Q = O
	d = aD
	k = j
p:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if aE&4 != 0 {
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = aG
	e = aF
	R = k
	S = d + 24
r:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch aH {
	case 0:
		goto c
	default:
		f = d
	case 10:
		goto s
	}
t:
	V = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if e != 0 {
		goto u
	}
	if 2 <= uint32(V) {
		goto v
	}
w:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if a7 != 0 {
		goto x
	}
y:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = Fn11299(m, a9, h, f)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
c:
	ap = Q - 1
	if ap != 0 {
		P = e
		Q = ap
		d = S
		k = R
		goto p
	}
d:
	m.G0 = b + 48
	return
k:
	D = j
	E = 5646
	goto m
b:
	return
n:
	at = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g = at
	t = 0
z:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if au != 7 {
		goto A
	}
	N = t + 1
	if G != N {
		g = g + 16
		t = N
		goto z
	}
	goto o
A:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if H == 10 {
		goto B
	}
	J = g
	K = H
C:
	switch K&255 - 2 {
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
	case 5:
		goto I
	case 6:
		goto J
	case 7:
		goto K
	case 8, 9, 13, 15:
		goto L
	case 10:
		goto M
	case 11:
		goto N
	case 12:
		goto O
	case 14:
		goto P
	case 16:
		goto Q
	case 17:
		goto R
	default:
		L = 8710061
	}
S:
	c = L
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn9532(m, t+1, 8677769, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto d
Q:
	L = 8704188
	goto S
E:
	c = 8779819
	goto a
D:
	c = 8799752
	goto a
L:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	c = 8493834
	goto a
P:
	c = 8894789
	goto a
O:
	c = 8890053
	goto a
I:
	c = 8414624
	goto a
N:
	c = 8837936
	goto a
M:
	c = 8838188
	goto a
K:
	c = 8868385
	goto a
H:
	c = 8757634
	goto a
G:
	c = 8493975
	goto a
F:
	c = 8459706
	goto a
J:
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	c = ay + 16
	goto a
B:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	J = I + 8
	K = av
	goto C
q:
	h = k
	e = P
	R = k + 1
	S = d + 16
	goto r
s:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = *(*int32)(unsafe.Add(a, uint32(T)))
	if aI == 1 {
		goto T
	}
	U = d
U:
	f = U
	goto t
T:
	U = T + 8
	goto U
u:
	if 2 <= uint32(V) {
		goto V
	}
W:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aR != 0 {
		goto X
	}
Y:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = Fn11284(m, aT, e, f)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	goto c
V:
	v = 16
	W = 1
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	X = *(*int32)(unsafe.Add(a, uint32(aJ+v)))
	w = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(w+(Y|aK)<<2)))
	if Z == -1 {
		goto aa
	}
	x = Z + w
	aa = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if aa == e {
		z = x
		goto g
	}
	l = x
	n = aa
ab:
	aL = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aL != Y {
		goto e
	}
	if n == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ab != aM {
		goto e
	}
	aN = Fn27942(m, n+16, e+16, ab)
	a = m.M
	if aN == 0 {
		z = l
		goto g
	}
e:
	ac = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ac == -1 {
		goto ac
	}
	y = ac + w
	ad = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if ad != e {
		l = y
		n = ad
		goto ab
	}
	z = y
g:
	o = z
h:
	if o == 0 {
		goto c
	}
	if s == 0 {
		goto ad
	}
ae:
	ae = W + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(ae) < uint32(aQ) {
		v = v + 16
		W = ae
		goto Z
	}
	goto W
aa:
	o = 0
	goto h
ac:
	o = 0
	goto h
ad:
	aO = m.T0[r].(func(*base.Module, int32, int32) int32)(m, f, o)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if aO != 0 {
		goto c
	}
	goto ae
X:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	aS = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aS + 1
	goto Y
v:
	A = 16
	ag = 1
af:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	i = *(*int32)(unsafe.Add(a, uint32(aW+A)))
	ah = 0
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aX&4 != 0 {
		goto ag
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+(a1|h)<<2)))
	if ak == -1 {
		B = ah
		goto f
	}
	al = ak
ah:
	p = al + aj
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a2 != h {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if a3 != 0 {
		goto i
	}
	q = p
j:
	if q == 0 {
		goto c
	}
	if s == 0 {
		goto ai
	}
aj:
	an = ag + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(an) < uint32(a6) {
		A = A + 16
		ag = an
		goto af
	}
	goto w
f:
	q = B
	goto j
ag:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(h) < uint32(aY) {
		goto ak
	}
al:
	q = 0
	goto j
ak:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ai = aZ + h<<4
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+8)))
	if a0 != 0 {
		B = ai
		goto f
	}
	goto al
am:
	B = ah
	goto f
i:
	am = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if am != -1 {
		al = am
		goto ah
	}
	goto am
ai:
	a4 = m.T0[r].(func(*base.Module, int32, int32) int32)(m, f, q)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	if a4 != 0 {
		goto c
	}
	goto aj
x:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = a8 + 1
	goto y
}
func Fn7269(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, Y, b, B, Z, q, r, aa, s, ab, ac, C, ad, ae, D, E int32
	var F, G, H, af, g, t, ag, ah, f, I, J, ai, h, aj, K, ak int32
	var al, am, u, L, an, v, c, i, N, j, O, ao, ap, aq, k, P int32
	var Q, R, ar, as, at, au, av, aw, ax, ay, S, az, aA, aB, aC, aD int32
	var aE, aF, d, aG, e, w, aH, x, aI, T, aJ, y, z, U, aK, V int32
	var W, X, l, n, o, p, aL int32
	_ = ax
	A = 0
	Y = m.G0
	b = Y - 32
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B&-2 != 2 {
		goto i
	}
	q = l0 + 48
	r = 9
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aa != 7 {
		goto j
	}
	s = l0 - -64
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ab == 4 {
		goto k
	}
	C = 2
	ad = Fn9548(m, s, b+28, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto e
	}
	l = s
	n = 0
	o = C
	p = r
c:
	Fn9525(m, p, o, 0, n, l)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
i:
	Fn9524(m, 2, 3)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		l = A
		n = 0
		o = A
		p = 1
		goto c
	}
a:
	return
j:
	l = q
	n = 6
	o = 1
	p = r
	goto c
e:
	if B == 2 {
		g = 0
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if D == 3 {
		g = 1
		goto d
	}
	E = 2
	if D != E {
		goto l
	}
	g = 0
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if t <= 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	f = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	if f < t {
		goto n
	}
	I = t
o:
	J = 1
	ai = base.I32_div_s(f-J, I)
	h = Fn11257(m, ai+J)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if h == 0 {
		goto p
	}
	K = 1
	ak = Fn11261(m, h, K, K)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == -1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if L == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)+16))
	v = 0
	c = an
	i = v
	N = v
	j = v
	O = L
r:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if ao&4 != 0 {
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = ap
	P = j
	Q = aq
	R = c + 24
t:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ar != 0 {
		goto u
	}
	W = i
v:
	X = O - 1
	if X != 0 {
		c = R
		i = W
		N = k
		j = P
		O = X
		goto r
	}
	goto b
k:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	goto e
l:
	F = 3
	G = l0 + 80
	H = Fn9545(m, G, F)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if H == 2 {
		l = G
		n = E
		o = F
		p = r
		goto c
	}
	g = base.B2i32(H != 0)
	goto d
m:
	Fn9533(m, 2, 9211844, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
n:
	if f != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
		I = f
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
q:
	Fn9438(m, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
s:
	k = N
	P = j + 1
	Q = j
	R = c + 16
	goto t
u:
	if i == 0 {
		goto w
	}
x:
	if g != 0 {
		goto y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aE = Fn11300(m, aD, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	d = aE
f:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aG == 0 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aH != 10 {
		goto z
	}
	if w != 1 {
		goto A
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if T&65280 == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	y = aJ
	z = x
h:
	*(*int32)(unsafe.Add(a, uint32(z))) = y + 1
g:
	U = i + 1
	aK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if U != aK {
		goto B
	}
	V = 0
C:
	W = V
	goto v
w:
	as = *(*int32)(unsafe.Add(a, _consts[63]))
	if as != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+28))
	au = Fn11256(m, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = Fn11300(m, aw, b+8)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto x
y:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k != 0 {
		goto D
	}
	aB = Fn11299(m, S, Q, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	d = aB
	goto f
D:
	az = Fn11284(m, S, k, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	d = az
	goto f
z:
	y = w
	z = e
	goto h
A:
	y = w
	z = e
	goto h
B:
	V = U
	goto C
}
func Fn7547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var b, n, f, o, G, g, z, p, q, A, r, h, s, H, i, B int32
	var t, u, C, e, j, D, v, k, w, I, l, E, x, y, F, c int32
	var a int32
	b = -1
	switch l1 - 1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		e = 23011696
		j = 127
		goto c
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	case 8, 9, 10:
		goto k
	case 11, 12:
		goto l
	default:
		a = b
	}
a:
	return a
b:
	*(*int32)(unsafe.Add(d, uint32(l2))) = c
	a = 0
	goto a
k:
	if 93 < uint32(l0-32) {
		a = b
		goto a
	}
	c = l0
	goto b
l:
	if l0 == 92 {
		a = b
		goto a
	}
	if 4294967202 <= uint32(l0-126) {
		c = l0
		goto b
	}
	a = b
	goto a
c:
	if uint32(l0) < 128 {
		c = l0
		goto b
	}
	if 65535 < uint32(l0) {
		a = b
		goto a
	}
	D = e + j<<2 - 4
	if uint32(D) < uint32(e) {
		a = b
		goto a
	}
	v = D
	k = e
m:
	w = 2
	I = base.I32_div_s((v-k)>>(uint(w)%32), w)
	l = k + I<<(uint(w)%32)
	E = int32(*(*uint16)(unsafe.Add(d, uint32(l))))
	if l0 < E {
		goto n
	}
	if uint32(l0) <= uint32(E) {
		goto o
	}
	x = v
	y = l + 4
p:
	if uint32(y) <= uint32(x) {
		v = x
		k = y
		goto m
	}
	a = b
	goto a
h:
	e = 23012720
	j = 128
	goto c
j:
	e = 23012208
	j = 128
	goto c
i:
	if l0 == 127 {
		a = b
		goto a
	}
	e = 23011184
	j = 128
	goto c
e:
	if uint32(l0) < 128 {
		c = l0
		goto b
	}
	if uint32(l0-160) < 96 {
		c = l0
		goto b
	}
	if 65535 < uint32(l0) {
		a = b
		goto a
	}
	r = 23011176
	h = 23011072
q:
	s = 2
	H = base.I32_div_s((r-h)>>(uint(s)%32), s)
	i = h + H<<(uint(s)%32)
	B = int32(*(*uint16)(unsafe.Add(d, uint32(i))))
	if l0 < B {
		goto r
	}
	if uint32(l0) <= uint32(B) {
		goto s
	}
	t = r
	u = i + 4
t:
	if uint32(u) <= uint32(t) {
		r = t
		h = u
		goto q
	}
	a = b
	goto a
f:
	if uint32(l0) < 164 {
		c = l0
		goto b
	}
	if uint32(l0-191) < 65 {
		c = l0
		goto b
	}
	if 65535 < uint32(l0) {
		a = b
		goto a
	}
	n = 23011064
	f = 23010960
u:
	o = 2
	G = base.I32_div_s((n-f)>>(uint(o)%32), o)
	g = f + G<<(uint(o)%32)
	z = int32(*(*uint16)(unsafe.Add(d, uint32(g))))
	if l0 < z {
		goto v
	}
	if uint32(l0) <= uint32(z) {
		goto w
	}
	p = n
	q = g + 4
x:
	if uint32(q) <= uint32(p) {
		n = p
		f = q
		goto u
	}
	a = b
	goto a
g:
	if uint32(l0) < 161 {
		c = l0
		goto b
	}
	if l0 == 173 {
		c = l0
		goto b
	}
	if l0 == 8470 {
		goto y
	}
	if l0 == 167 {
		goto z
	}
	if 94 < uint32(l0-1025) {
		a = b
		goto a
	}
	switch l0 - 1104 {
	case 0, 13:
		a = b
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto A
	default:
	}
	if l0 == 1037 {
		a = b
		goto a
	}
A:
	c = l0 - 864
	goto b
d:
	if uint32(l0) <= 255 {
		c = l0
		goto b
	}
	a = b
	goto a
y:
	c = 240
	goto b
z:
	c = 253
	goto b
w:
	A = int32(*(*uint8)(unsafe.Add(d, uint32(g)+2)))
	if A != 0 {
		c = A
		goto b
	}
	a = b
	goto a
v:
	p = g - 4
	q = f
	goto x
s:
	C = int32(*(*uint8)(unsafe.Add(d, uint32(i)+2)))
	if C != 0 {
		c = C
		goto b
	}
	a = b
	goto a
r:
	t = i - 4
	u = h
	goto t
o:
	F = int32(*(*uint8)(unsafe.Add(d, uint32(l)+2)))
	if F != 0 {
		c = F
		goto b
	}
	a = b
	goto a
n:
	x = l - 4
	y = k
	goto p
}
func Fn7580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, P, f, Q, R, o, s, S, t, T, U, g, V, W, X, Y int32
	var u, v, w, x, y, j, Z, z, aa, ab, p, k, l, b, A, ac int32
	var B, ad, C, ae, D, af, ag, E, F, G, ah, H, ai, I, J, K int32
	var aj, L, ak, al, am, an, ao, ap, aq, ar, as, at, au, d, N, h int32
	var i, O, q, r, av, n, aw, ax, e int32
	c = 0
	P = m.G0
	f = P - 16
	m.G0 = f
	Q = Fn9235(m, l0, f+12, 4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 4 {
		e = c
		goto c
	}
	if l1 != 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	t = S
h:
	T = Fn9248(m, l0, t-8, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		e = c
		goto c
	}
	g = Fn9457(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn9235(m, l0, g, 2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 2 {
		goto i
	}
	u = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g+base.B2i32(l1 != u)))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g+base.B2i32(l1 == u)))))
	x = v | w<<8
	y = x * 12
	j = Fn9486(m, g, y+6)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = y + 4
	aa = Fn9235(m, l0, j+2, z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == z {
		goto j
	}
	Fn9438(m, j)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	e = c
c:
	m.G0 = f + 16
	return e
a:
	return 0
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = 8
	t = int32(uint32((o^base.I32_rotr(o, int32(16)))&-16711936)>>(uint(s)%32)) ^ base.I32_rotr(o, s)
	goto h
i:
	Fn9438(m, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = c
	goto c
j:
	if x != 0 {
		goto k
	}
	q = c
	r = c
l:
	Fn9438(m, j)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if q == 0 {
		e = c
		goto c
	}
	if r == 0 {
		e = c
		goto c
	}
	n = Fn9493(m, 1, 24)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = q
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = r
	e = n
	goto c
k:
	p = 0
	k = c
	l = c
m:
	b = p + j
	if l1 != 0 {
		goto n
	}
	A = 3
o:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b+A))))
	if l1 != 0 {
		goto p
	}
	B = 2
q:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b+B))))
	if l1 != 0 {
		goto r
	}
	C = 4
s:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b+C))))
	if l1 != 0 {
		goto t
	}
	D = 5
u:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b+D))))
	switch ae | af<<8 - 1 {
	case 0, 5:
		goto v
	default:
		h = k
		i = l
	case 2:
		goto w
	case 3:
		goto x
	case 7:
		goto y
	case 8:
		goto z
	}
d:
	O = p + 12
	if w*3072+v*12 != O {
		p = O
		k = h
		l = i
		goto m
	}
	q = h
	r = i
	goto l
n:
	A = 2
	goto o
p:
	B = 3
	goto q
b:
	N = (ac<<8 | ad) & 65535
	switch N - 256 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	switch N - 40962 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		h = k
		i = l
		goto d
	}
z:
	if l1 != 0 {
		goto A
	}
	au = *(*int32)(unsafe.Add(a, uint32(b+10)))
	d = au
	goto b
x:
	if l1 != 0 {
		goto B
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b+10)))
	d = ap
	goto b
y:
	I = b + 10
	J = b + 11
	if l1 != 0 {
		goto C
	}
	K = J
D:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if l1 != 0 {
		goto E
	}
	L = I
F:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	d = base.I32_extend16_s(aj<<8 | ak)
	goto b
w:
	E = b + 10
	F = b + 11
	if l1 != 0 {
		goto G
	}
	G = F
H:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if l1 != 0 {
		goto I
	}
	H = E
J:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	d = ah<<8 | ai
	goto b
v:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	d = ag
	goto b
r:
	C = 5
	goto s
t:
	D = 4
	goto u
G:
	G = E
	goto H
I:
	H = F
	goto J
C:
	K = I
	goto D
E:
	L = J
	goto F
B:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	d = al | (am<<16 | an<<24 | ao<<8)
	goto b
A:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	d = aq | (ar<<16 | as<<24 | at<<8)
	goto b
f:
	h = k
	i = d
	goto d
e:
	h = d
	i = l
	goto d
}
func Fn7776(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, F, b, r, G, g, H, I, s, J, K, h, L, N, t, O int32
	var P, i, Q, R, u, S, T, v, w, x, y, e, U, V, W, X int32
	var z, Y, Z, aa, ab, ac, ad, ae, A, B, af, c, ag, d, ah, ai int32
	var aj, ak, al, am, C, an, ao, f, ap, aq, ar, as, at, au, D, av int32
	var aw, ax, ay, E, az, aA, aB, aC, aD, aE, aF, aG, j, k, l, n int32
	var o, p, aH int32
	_, _, _, _ = aj, al, aq, at
	q = 0
	F = m.G0
	b = F - 304
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(r-5) <= 4294967293 {
		goto g
	}
	g = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 4 {
		goto h
	}
	s = 1
	J = Fn9548(m, g, b+300, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		j = g
		k = s
		goto c
	}
i:
	h = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 4 {
		goto j
	}
	t = 2
	O = Fn9548(m, h, b+296, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		j = h
		k = t
		goto c
	}
k:
	i = l0 + 80
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if Q == 4 {
		goto l
	}
	u = 3
	S = Fn9548(m, i, b+292, u)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		j = i
		k = u
		goto c
	}
m:
	v = 0
	if r == 3 {
		e = v
		goto d
	}
	w = l0 + 96
	x = 9
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if y == x {
		goto n
	}
	if y == 1 {
		e = v
		goto d
	}
	l = w
	n = 4
	o = x
	p = 15
e:
	Fn9525(m, o, n, 0, p, l)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
b:
	m.G0 = b + 304
	return
g:
	Fn9524(m, 3, 4)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		l = q
		n = q
		o = 1
		p = 0
		goto e
	}
a:
	return
c:
	l = j
	n = k
	o = 9
	p = 0
	goto e
h:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = I
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = N
	goto k
l:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = R
	goto m
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+300))
	V = *(*int32)(unsafe.Add(a, uint32(b)+296))
	W = Fn12003(m, U, V, b+284)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto o
	}
	Fn9208(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if e != 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, _consts[64]))
	if A != 0 {
		c = A
		goto f
	}
	B = Fn9266(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = B
	c = B
f:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+284))
	d = Fn8973(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if d == 0 {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+288))
	f = Fn8973(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if f == 0 {
		goto r
	}
	aw = Fn11253(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aw
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(d)+64)))
	E = 16
	az = ay | E
	*(*uint16)(unsafe.Add(a, uint32(d)+64)) = uint16(az)
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(f)+64)))
	aB = aA | E
	*(*uint16)(unsafe.Add(a, uint32(f)+64)) = uint16(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(d)+88))
	Fn9589(m, l1, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)+88))
	Fn9589(m, l1, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn9209(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
n:
	e = w
	goto d
o:
	z = *(*int32)(unsafe.Add(a, _consts[54]))
	Y = Fn8972(m, z, b+16, 256)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	Fn8924(m, 0, 2, 8577381, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	ac = *(*int32)(unsafe.Add(a, _consts[65]))
	ad = Fn11503(m, e, 8435288, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = ad
	goto f
q:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+284))
	aj = Fn12021(m, ai)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+288))
	al = Fn12021(m, ak)
	a = m.M
	Fn9209(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	C = 0
	Fn8924(m, C, 2, 8594712, C)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	aq = Fn9230(m, d, 3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+288))
	at = Fn12021(m, as)
	a = m.M
	Fn9209(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	D = 0
	Fn8924(m, D, 2, 8594712, D)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn7840(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, b, j, Q, q, R, S, T, w, U, x, y, V, W, k, c int32
	var l, X, r, Y, Z, aa, z, ab, A, ac, ad, s, n, B, C, f int32
	var g, t, D, ae, o, E, af, F, G, ag, p, H, ah, ai, I, J int32
	var d, e, aj, ak, al, am, h, an, K, ao, i, ap, L, u, N, O int32
	var aq, v, ar int32
	P = m.G0
	b = P - 288
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Q == 6 {
		k = l1
		c = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	if q&65280 != 0 {
		goto g
	}
	w = q
h:
	if w&255 == 6 {
		goto i
	}
	x = b + 16
	y = Fn9554(m, x, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if y != 0 {
		k = x
		c = y
		goto c
	}
	Fn9530(m, 1, 4, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	N = b + 16
	O = l2
j:
	Fn11796(m, N)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	v = O
k:
	if v == b {
		goto l
	}
f:
	m.G0 = b + 288
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if X == 6 {
		s = l2
		n = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if r&65280 != 0 {
		goto m
	}
	z = r
n:
	if z&255 == 6 {
		goto o
	}
	A = Fn9554(m, b, 2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if A != 0 {
		s = b
		n = A
		goto d
	}
	Fn9530(m, 2, 4, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	u = b
p:
	if k != b+16 {
		v = u
		goto k
	}
	N = k
	O = u
	goto j
g:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	w = T
	goto h
i:
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = b + 16
	c = U
	goto c
a:
	return
d:
	B = 16
	C = n + B
	f = c + B
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = f + g
	D = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if D == 1 {
		goto q
	}
	Fn7831(m, C, D, b+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if g == 0 {
		d = f
		goto b
	}
	p = f
	H = g
r:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+(b+32)))))
	if ai == 0 {
		d = p
		goto b
	}
	I = 1
	J = H - I
	if J != 0 {
		p = p + I
		H = J
		goto r
	}
s:
	d = t
b:
	e = t - d
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == aj {
		goto t
	}
	if d == t {
		goto u
	}
	h = Fn9485(m, e&-8+24)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	K = h + 16
	if e != 0 {
		goto v
	}
w:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(K+e))) = uint8(ao)
	i = h
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ap&64 != 0 {
		goto x
	}
	L = 262
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	u = s
	goto p
m:
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Z + 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	z = aa
	goto n
o:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	s = b
	n = ab
	goto d
q:
	if g == 0 {
		d = f
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	o = f
	E = g
z:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if af != ae {
		d = o
		goto b
	}
	F = 1
	G = E - F
	if G != 0 {
		o = o + F
		E = G
		goto z
	}
	goto s
t:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ak&64 != 0 {
		i = c
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
	i = c
	goto e
u:
	am = *(*int32)(unsafe.Add(a, _consts[66]))
	i = am
	goto e
v:
	base.MemoryCopy(m, K, d, e)
	goto w
x:
	L = 6
	goto y
l:
	Fn11796(m, v)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn8006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, B, b, C, k, l, i, n, D, E, F, o, G, d, H, I int32
	var J, K, L, N, O, P, Q, R, p, q, r, j, e, S, s, t int32
	var T, U, V, W, X, Y, u, Z, f, v, aa, ab, ac, ad, w, ae int32
	var x, af, c, y, ag, ah, ai, z, aj, A, ak, al, am, an, ao, ap int32
	var g int32
	h = 0
	B = m.G0
	b = B - 112
	m.G0 = b
	C = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if C != 0 {
		g = h
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	l = 128
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = k | l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	i = l1 + 8
	n = k & l
	D = Fn8007(m, l0, i, b+12, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto e
	}
	d = Fn9459(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = J
	K = int32(*(*uint16)(unsafe.Add(a, _consts[69])))
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	L = *(*int32)(unsafe.Add(a, _consts[70]))
	N = Fn11500(m, l2, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 265
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	P = *(*int32)(unsafe.Add(a, _consts[70]))
	Q = Fn11500(m, l3, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 265
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	if l4 != 0 {
		goto f
	}
	q = l3
	r = 1
g:
	j = 0
	e = Fn9460(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	s = 2
	if l5&s != 0 {
		goto h
	}
	t = s
i:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	T = Fn10029(m, i, b+96, b+80, 4, b+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn11796(m, b+96)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	switch T + 1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
		f = j
	}
d:
	v = b + 48
	if l4 != 0 {
		goto l
	}
m:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ae != 0 {
		goto n
	}
o:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	ag = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn9646(m, ag, y, c+16, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z&64 != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	A = aj - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto b
	}
	if z&128 != 0 {
		goto p
	}
	Fn9438(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	Fn11796(m, b - -64)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn11796(m, v)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn11796(m, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn11796(m, b+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ap&-129 | n
	g = f
c:
	m.G0 = b + 112
	return g
a:
	return 0
e:
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if F == 0 {
		g = h
		goto c
	}
	o = 0
	Fn8924(m, o, 2, 8867786, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = h
	goto c
f:
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	q = p
	r = 4
	goto g
h:
	t = 3
	goto i
j:
	u = 0
	Fn8924(m, u, 2, 8651922, u)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = j
	goto d
k:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if W == 0 {
		f = j
		goto d
	}
	Fn11632(m, b+80)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = Y
	goto d
l:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if aa == 4 {
		goto q
	}
	ac = Fn11633(m, v, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	w = ac
r:
	*(*int32)(unsafe.Add(a, uint32(l4))) = w
	goto m
q:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+48))
	w = ab
	goto r
n:
	x = 0
	Fn8924(m, x, 2, 8867786, x)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto o
p:
	Fn27978(m, c)
	a = m.M
	goto b
}
func Fn8356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var R, s, t, u, c, S, T, U, V, W, X, Y, Z, aa, ab, v int32
	var w, ac, x, ad, ae, af, ag, ah, y, ai, z, d, j, h, aj, A int32
	var B, ak, C, g, al, D, k, i, E, b, F, am, an, ao, ap, aq int32
	var ar, G, H, as, at, au, av, I, l, aw, ax, J, K, L, n, e int32
	var o, ay, az, aA, N, p, aB, aC, O, q, aD, aE, f, aF, P, Q int32
	var r, aG, aH, aI, aJ, aK, aL, aM, aN int32
	if l4 <= 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if R == 0 {
		goto b
	}
	if l4 != 1 {
		goto e
	}
	w = 0
f:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = l5 + w<<2
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	ae = *(*int32)(unsafe.Add(a, uint32(x)+4))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.T0[af].(func(*base.Module, int32, int32, int32))(m, ac, ad, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ah == 0 {
		goto g
	}
	B = Fn8357(m, l0, l1, l3)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if l8 == 0 {
		goto h
	}
	g = Fn9488(m, l6, 8, 4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	D = 0
	if D < l6 {
		goto i
	}
	n = D
j:
	*(*int32)(unsafe.Add(a, uint32(g+n<<2))) = 0
	e = g
	o = n
k:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.T0[az].(func(*base.Module, int32, int32, int32))(m, ay, B, e)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if e == 0 {
		goto l
	}
	if o <= 0 {
		q = e
		goto d
	}
	N = o
	p = e
m:
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn9438(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	O = N - 1
	if O != 0 {
		N = O
		p = p + 4
		goto m
	}
	q = e
d:
	Fn9438(m, q)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
l:
	Fn9438(m, B)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
n:
	return
e:
	s = 1
	t = l4 & 2147483646
	u = t
	c = l5
o:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(c+4)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.T0[V].(func(*base.Module, int32, int32, int32))(m, S, T, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Z = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.T0[aa].(func(*base.Module, int32, int32, int32))(m, X, Y, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	v = u - 2
	if v != 0 {
		u = v
		c = c + 16
		goto o
	}
	if l4&s == 0 {
		goto b
	}
	w = t << (uint(s) % 32)
	goto f
a:
	return
c:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aF == 47 {
		goto p
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.T0[y].(func(*base.Module, int32, int32, int32))(m, aM, f, d-f+1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	return
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if y == 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(ai)+36))
	d = *(*int32)(unsafe.Add(a, uint32(z)+16))
	j = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if uint32(d) <= uint32(j) {
		f = d
		goto c
	}
	h = d
q:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aj == 60 {
		f = h
		goto c
	}
	A = h - 1
	if uint32(j) < uint32(A) {
		h = A
		goto q
	}
	f = j
	goto c
h:
	C = 0
	e = C
	o = C
	goto k
i:
	k = 2
	i = g
	E = l6
	b = l8
r:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	am = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if am != 0 {
		goto s
	}
	aq = Fn9494(m, F)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	G = aq
t:
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	H = *(*int32)(unsafe.Add(a, uint32(b+12)))
	as = *(*int32)(unsafe.Add(a, uint32(b+16)))
	at = Fn9495(m, H, as-H)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = at
	av = *(*int32)(unsafe.Add(a, _consts[63]))
	if av != 0 {
		goto u
	}
	K = k + 2
	L = E - 1
	if L != 0 {
		k = K
		i = i + 8
		E = L
		b = b + 20
		goto r
	}
	n = K - 2
	goto j
s:
	an = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ao = Fn8357(m, l0, F, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	G = ao
	goto t
u:
	I = k
	l = g
v:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn9438(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	J = I - 1
	if J != 0 {
		I = J
		l = l + 4
		goto v
	}
	q = g
	goto d
p:
	P = d - f
	Q = P + 1
	r = Fn9495(m, f, Q)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = 62
	*(*uint8)(unsafe.Add(a, uint32(r+P))) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.T0[aJ].(func(*base.Module, int32, int32, int32))(m, aI, r, Q)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn9438(m, r)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	return
}
func Fn9327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, l, n, g, F, G, o, p, H, i, I, J, d, j, K, L int32
	var q, r, N, O, s, t, k, h, f, u, P, Q, R, S, T, U int32
	var v, w, x, V, e, W, X, y, Y, Z, z, aa, ab, ac, A, ad int32
	var ae, B, af, C, ag, ah, D, ai, aj, E, ak, b int32
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	n = l + l2*36
	g = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if g < c {
		b = c
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+l3*24)+1)))
	if G&4 != 0 {
		b = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	p = o + l3<<5
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p)+28)))
	if H&12 != 0 {
		b = c
		goto a
	}
	i = o + g<<5
	I = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if I != 0 {
		b = c
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if J != 0 {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if d < 0 {
		b = c
		goto a
	}
	j = l + d*36
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if g != K {
		goto c
	}
	r = 24
d:
	N = *(*int32)(unsafe.Add(a, uint32(j+r)))
	if 0 <= N {
		b = c
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	t = s + d*28
	k = int32(*(*uint8)(unsafe.Add(a, uint32(t)+24)))
	switch k - 65 {
	case 0, 5:
		b = c
		goto a
	case 1, 2, 3, 4:
		goto b
	default:
	}
	switch k - 116 {
	case 0, 8:
		b = c
		goto a
	case 1, 2, 3, 4, 5, 6, 7:
		goto b
	default:
	}
	if k == 160 {
		b = c
		goto a
	}
b:
	if uint32(d) <= uint32(l2) {
		b = c
		goto a
	}
	h = O<<4 + 48
	f = t
	u = d
e:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f+25))))
	if P == 8 {
		goto f
	}
g:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f+26))))
	if R == 8 {
		goto h
	}
i:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f+27))))
	if T == 8 {
		goto j
	}
k:
	v = u - 1
	if l2 < v {
		f = f - 28
		u = v
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = -1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = -1
	w = s + l2*28
	x = 0
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = x
	*(*uint8)(unsafe.Add(a, uint32(w)+27)) = uint8(x)
	V = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	e = V + d*36
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == W {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if g == ab {
		goto m
	}
	C = 1
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ag != g {
		b = C
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l3
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	D = ah + l3<<5
	ai = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	E = aj + d*28
	ak = 8
	*(*uint8)(unsafe.Add(a, uint32(E)+27)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = h
	b = C
a:
	return b
c:
	L = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if L == g {
		goto n
	}
	q = 32
o:
	r = q
	goto d
n:
	q = 28
	goto o
f:
	Q = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if Q == h {
		b = c
		goto a
	}
	goto g
h:
	S = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if S == h {
		b = c
		goto a
	}
	goto i
j:
	U = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if U == h {
		b = c
		goto a
	}
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(e))) = l3
	X = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	y = X + l3<<5
	Y = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	z = Z + d*28
	aa = 8
	*(*uint8)(unsafe.Add(a, uint32(z)+25)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	return 1
m:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	A = ac + l3<<5
	ad = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	B = ae + d*28
	af = 8
	*(*uint8)(unsafe.Add(a, uint32(B)+26)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = h
	return 1
}
func Fn9569(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, U, i, h, V, r, o, W, X, Y, s, t, Z, j, aa, u int32
	var ab, ac, v, p, k, w, ad, e, f, x, ae, q, y, z, af, A int32
	var ag, B, C, D, l, E, n, F, G, H, I, J, K, b, c, L int32
	var N, O, P, Q, R, S, T, ah, ai, d int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as int64
	g = 0
	U = m.G0
	i = U - 16
	m.G0 = i
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h&268435539 != 0 {
		goto f
	}
	if h&4096 != 0 {
		goto c
	}
	X = Fn9565(m, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	d = -1
a:
	m.G0 = i + 16
	return d
f:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if h&1 != 0 {
		o = 9036245
		goto d
	}
	if h&2 != 0 {
		o = 9032539
		goto d
	}
	if h&268435456 != 0 {
		goto g
	}
	r = 9032753
h:
	o = r
d:
	Fn11869(m, 0, o, i)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	d = -1
	goto a
g:
	r = 9034357
	goto h
b:
	return 0
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+252))
	if s == 0 {
		goto i
	}
	ah = m.T0[s].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = ah
	d = g
	goto a
i:
	t = Fn11597(m, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	j = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if j == 0 {
		d = g
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if aa&2 == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if u == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, _consts[71]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+u)))
	v = ac
j:
	p = t + 32
	k = *(*int32)(unsafe.Add(a, uint32(v)))
	w = k + j<<4
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ad != 1 {
		goto k
	}
	D = j & 3
	if D != 0 {
		goto l
	}
	J = p
	K = k
m:
	if uint32((j-1)&268435455) < 3 {
		d = g
		goto a
	}
	b = J
	c = K
n:
	al = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	L = 24
	an = *(*int64)(unsafe.Add(a, uint32(c+L)))
	*(*int64)(unsafe.Add(a, uint32(b+L))) = an
	N = 16
	ao = *(*int64)(unsafe.Add(a, uint32(c+N)))
	*(*int64)(unsafe.Add(a, uint32(b+N))) = ao
	O = 40
	ap = *(*int64)(unsafe.Add(a, uint32(c+O)))
	*(*int64)(unsafe.Add(a, uint32(b+O))) = ap
	P = 32
	aq = *(*int64)(unsafe.Add(a, uint32(c+P)))
	*(*int64)(unsafe.Add(a, uint32(b+P))) = aq
	Q = 48
	ar = *(*int64)(unsafe.Add(a, uint32(c+Q)))
	*(*int64)(unsafe.Add(a, uint32(b+Q))) = ar
	R = 56
	as = *(*int64)(unsafe.Add(a, uint32(c+R)))
	*(*int64)(unsafe.Add(a, uint32(b+R))) = as
	S = -64
	T = c - S
	if T != w {
		b = b - S
		c = T
		goto n
	}
	d = g
	goto a
e:
	v = l1 + 32
	goto j
k:
	e = p
	f = k
o:
	x = 4
	ae = *(*int32)(unsafe.Add(a, uint32(f+x)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	y = 8
	z = *(*int32)(unsafe.Add(a, uint32(f+y)))
	*(*int32)(unsafe.Add(a, uint32(e+y))) = z
	*(*int32)(unsafe.Add(a, uint32(e+x))) = ae
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if z&65280 != 0 {
		goto p
	}
q:
	A = 12
	ag = *(*int32)(unsafe.Add(a, uint32(f+A)))
	*(*int32)(unsafe.Add(a, uint32(e+A))) = ag
	B = 16
	C = f + B
	if C != w {
		e = e + B
		f = C
		goto o
	}
	d = g
	goto a
p:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = af + 1
	goto q
l:
	l = p
	E = D
	n = k
r:
	aj = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l))) = ak
	F = 16
	G = l + F
	H = n + F
	I = E - 1
	if I != 0 {
		l = G
		E = I
		n = H
		goto r
	}
	J = G
	K = H
	goto m
}
func Fn9642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, c, R, u, S, v, d, w, x, y, h, i, z, T, A, U int32
	var B, j, C, k, V, D, E, F, l, n, G, W, H, X, I, o int32
	var J, p, q, K, r, Y, Z, aa, ab, ac, ad, ae, af, f, L, s int32
	var N, O, t, e, ag, b, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, P, at, au, av, Q, aw int32
	var ax, ay int64
	g = m.G0
	c = g + -64
	m.G0 = c
	if l3&1 == 0 {
		goto j
	}
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, _consts[72]))
	v = *(*int32)(unsafe.Add(a, uint32(S)+12))
	d = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if u == d {
		goto l
	}
	D = u
m:
	if D != 9 {
		goto c
	}
	E = l1 + 16
	F = 8873965
	if E == F {
		goto n
	}
	l = E
	n = F
	G = 9
o:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[73]))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[73]))))
	if H == I {
		goto p
	}
	p = H - I
d:
	if p != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q&2 != 0 {
		r = 8476942
		goto e
	}
	if q&1 != 0 {
		r = 8874930
		goto e
	}
	if q&268435456 != 0 {
		goto q
	}
	K = 8513853
r:
	r = K
e:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	Fn11863(m, 8192, 8912847, g+-32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if Z != 6 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	if ab&64 != 0 {
		goto f
	}
	Fn9838(m, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ad == 1 {
		goto s
	}
	f = *(*int32)(unsafe.Add(a, _consts[74]))
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 40 <= uint32(L-s) {
		goto t
	}
	N = 56
	O = L - f
	if uint32(O) <= uint32(N) {
		goto u
	}
	t = O
v:
	e = Fn9485(m, t)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, _consts[74])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + t
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 56
	b = e + 16
g:
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ay
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ai != 11 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aj&-16781313 | 16777216
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ak != 1 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if al != 0 {
		goto b
	}
	am = Fn11877(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = am
b:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b
	ao = Fn11283(m, l0+132, l1, g+-16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		m.G0 = c - -64
		return b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = av
	if au == 1 {
		goto w
	}
	Q = 64
x:
	Fn11865(m, Q, 9030387, g+-48)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if as == 1 {
		goto z
	}
	P = 64
A:
	Fn11865(m, P, 8761067, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	Fn11865(m, 64, 8968821, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R&1 != 0 {
		goto B
	}
	goto k
l:
	w = 16
	x = l1 + w
	y = v + w
	if x == y {
		goto C
	}
	if d == 0 {
		goto h
	}
	h = x
	i = y
	z = d
D:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[73]))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[73]))))
	if A == B {
		goto E
	}
	k = A - B
i:
	if k == 0 {
		goto y
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = V
	goto m
C:
	k = 0
	goto i
h:
	k = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto i
E:
	j = 1
	C = z - j
	if C != 0 {
		h = h + j
		i = i + j
		z = C
		goto D
	}
	goto h
n:
	p = 0
	goto d
F:
	p = 0
	goto d
p:
	o = 1
	J = G - o
	if J != 0 {
		l = l + o
		n = n + o
		G = J
		goto o
	}
	goto F
q:
	K = 8690490
	goto r
a:
	return 0
s:
	ae = Fn9436(m, 40)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	b = ae
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 40
	b = s
	goto g
u:
	t = N
	goto v
z:
	P = 16
	goto A
w:
	Q = 16
	goto x
}
func Fn9929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, J, t, l, e, u, o, n, K, v, c, L, w, f, g, N int32
	var x, O, P, h, i, Q, y, R, j, p, q, S, T, z, U, A int32
	var b, V, W, X, Y, Z, aa, B, C, ab, k, r, s, ac, ad, D int32
	var ae, E, d, af, ag, ah, F, G, H, ai, aj, ak, al int32
	_, _ = ai, ak
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if I != 1 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if J != 6 {
		goto b
	}
	t = l1 + 8
	l = *(*int32)(unsafe.Add(a, uint32(t)))
	e = l + 16
	u = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = 0
	if u == o {
		c = o
		goto c
	}
	n = u
f:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(n+(e-1)))))
	if 58 != K {
		goto g
	}
	c = e + n - 1
c:
	if uint32(c) <= uint32(e) {
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c-1))))
	if L != 58 {
		goto d
	}
	w = c - e
	f = w - 1
	g = Fn9485(m, f&-8+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	x = g + 16
	if f != 0 {
		goto h
	}
i:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(f+x))) = uint8(O)
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	h = P + (w ^ -1)
	i = Fn9485(m, h&-8+24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	y = i + 16
	if h != 0 {
		goto j
	}
k:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(h+y))) = uint8(R)
	j = *(*int32)(unsafe.Add(a, _consts[75]))
	p = *(*int32)(unsafe.Add(a, uint32(j)+64))
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = p + 1
	q = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(p) < uint32(q) {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = q << 2
	T = *(*int32)(unsafe.Add(a, uint32(j)+68))
	z = Fn9486(m, T, q*112)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = z
	A = z
m:
	b = A + p*28
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 369
	V = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	W = Fn9917(m, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	Z = Fn9917(m, i)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	B = *(*int32)(unsafe.Add(a, _consts[75]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+56))
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = C + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	Fn11796(m, t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	ak = Fn9931(m, l0, l2, 0, l3, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	return
b:
	H = 0
	ai = Fn9860(m, H, 128, H, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto e
d:
	k = *(*int32)(unsafe.Add(a, _consts[75]))
	r = *(*int32)(unsafe.Add(a, uint32(k)+64))
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = r + 1
	s = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(r) < uint32(s) {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = s << 2
	ad = *(*int32)(unsafe.Add(a, uint32(k)+68))
	D = Fn9486(m, ad, s*112)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = D
	E = D
o:
	d = E + r*28
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 65595
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 4294967295
	af = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = af
	ag = Fn9917(m, l)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	F = *(*int32)(unsafe.Add(a, _consts[75]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+56))
	*(*int32)(unsafe.Add(a, uint32(F)+56)) = G + 4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	goto e
g:
	v = n - 1
	if v != 0 {
		n = v
		goto f
	}
	c = o
	goto c
a:
	return
h:
	base.MemoryCopy(m, x, e, f)
	goto i
j:
	base.MemoryCopy(m, y, c+1, h)
	goto k
l:
	S = *(*int32)(unsafe.Add(a, uint32(j)+68))
	A = S
	goto m
n:
	ac = *(*int32)(unsafe.Add(a, uint32(k)+68))
	E = ac
	goto o
}
func Fn10000(m *base.Module, l0 int32) int32 {
	a := m.M
	var aG, b, c, aH, K, o, x, aI, L, aJ, aK, N, p, O, aL, g int32
	var h, P, aM, y, Q, R, aN, S, aO, T, U, V, q, W, r, X int32
	var Y, Z, aa, ab, ac, d, e, ad, ae, af, ag, ah, ai, aj, ak, aP int32
	var al, aQ, aR, i, f, aS, am, aT, z, A, an, ao, ap, s, aq, t int32
	var ar, as, aU, aV, B, C, aW, at, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var j, au, D, av, E, F, a5, aw, a6, k, G, l, n, a7, ax, a8 int32
	var ay, a9, ba, bb, bc, bd, be, bf, az, H, aA, u, I, bg, aB, v int32
	var bh, bi, bj, bk, aC, J, bl, w, aD, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, aE, bv, bw, bx, by, aF, bz, bA, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int64
	aG = m.G0
	b = aG - 32
	m.G0 = b
	c = Fn11597(m, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == K {
		goto b
	}
	x = c + 32
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if aI&2 == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if L == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[71]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+L)))
	N = aK
j:
	p = *(*int32)(unsafe.Add(a, uint32(N)))
	O = p + o<<4
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aL != 1 {
		goto k
	}
	V = o & 3
	if V != 0 {
		goto l
	}
	ab = x
	ac = p
m:
	if uint32((o-1)&268435455) < 3 {
		goto b
	}
	d = ab
	e = ac
n:
	bE = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bF
	ad = 24
	bG = *(*int64)(unsafe.Add(a, uint32(e+ad)))
	*(*int64)(unsafe.Add(a, uint32(d+ad))) = bG
	ae = 16
	bH = *(*int64)(unsafe.Add(a, uint32(e+ae)))
	*(*int64)(unsafe.Add(a, uint32(d+ae))) = bH
	af = 40
	bI = *(*int64)(unsafe.Add(a, uint32(e+af)))
	*(*int64)(unsafe.Add(a, uint32(d+af))) = bI
	ag = 32
	bJ = *(*int64)(unsafe.Add(a, uint32(e+ag)))
	*(*int64)(unsafe.Add(a, uint32(d+ag))) = bJ
	ah = 48
	bK = *(*int64)(unsafe.Add(a, uint32(e+ah)))
	*(*int64)(unsafe.Add(a, uint32(d+ah))) = bK
	ai = 56
	bL = *(*int64)(unsafe.Add(a, uint32(e+ai)))
	*(*int64)(unsafe.Add(a, uint32(d+ai))) = bL
	aj = -64
	ak = e - aj
	if ak != O {
		d = d - aj
		e = ak
		goto n
	}
b:
	aP = *(*int32)(unsafe.Add(a, _consts[78]))
	if aP != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(b))) = 23159960
p:
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = *(*int32)(unsafe.Add(a, _consts[79]))
	if i != f {
		goto q
	}
	B = i
	C = f
r:
	aW = *(*int32)(unsafe.Add(a, uint32(B)+280))
	if aW != 0 {
		goto s
	}
	Fn11797(m, c+112)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = a2
	bM = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = bM
t:
	a3 = *(*int32)(unsafe.Add(a, _consts[80]))
	if a3 != l0 {
		goto u
	}
v:
	j = *(*int32)(unsafe.Add(a, _consts[81]))
	if j != 0 {
		goto w
	}
x:
	au = *(*int32)(unsafe.Add(a, _consts[82]))
	if au != 0 {
		k = au
		goto c
	}
	D = 0
	av = *(*int32)(unsafe.Add(a, _consts[78]))
	if av == D {
		k = D
		goto c
	}
	E = av
y:
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if F != 0 {
		goto z
	}
A:
	aw = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if aw != 0 {
		E = aw
		goto y
	}
	k = D
c:
	if k != 0 {
		goto B
	}
	G = 9005694
C:
	l = Fn27955(m, G)
	a = m.M
	n = Fn9485(m, l&-8+24)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	ax = n + 16
	if l != 0 {
		goto D
	}
E:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l+ax))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(ay)+280))
	if a9 != 0 {
		goto F
	}
	Fn11797(m, c+80)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bf
	bN = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = bN
G:
	az = *(*int32)(unsafe.Add(a, _consts[83]))
	if az != -1 {
		w = az
		goto d
	}
	H = 0
	aA = *(*int32)(unsafe.Add(a, _consts[78]))
	if aA == H {
		w = H
		goto d
	}
	u = aA
H:
	I = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if I != 0 {
		goto I
	}
J:
	aB = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if aB != 0 {
		u = aB
		goto H
	}
	w = H
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(aD)+280))
	if bm != 0 {
		goto K
	}
	Fn11797(m, c+96)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bs
	bO = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = bO
h:
	m.G0 = b + 32
	return c
a:
	return 0
g:
	N = l0 + 32
	goto j
k:
	g = x
	h = p
L:
	P = 4
	aM = *(*int32)(unsafe.Add(a, uint32(h+P)))
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = 8
	R = *(*int32)(unsafe.Add(a, uint32(h+Q)))
	*(*int32)(unsafe.Add(a, uint32(g+Q))) = R
	*(*int32)(unsafe.Add(a, uint32(g+P))) = aM
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if R&65280 != 0 {
		goto M
	}
N:
	S = 12
	aO = *(*int32)(unsafe.Add(a, uint32(h+S)))
	*(*int32)(unsafe.Add(a, uint32(g+S))) = aO
	T = 16
	U = h + T
	if U != O {
		g = g + T
		h = U
		goto L
	}
	goto b
M:
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aN + 1
	goto N
l:
	q = x
	W = V
	r = p
O:
	bC = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(q))) = bD
	X = 16
	Y = q + X
	Z = r + X
	aa = W - 1
	if aa != 0 {
		q = Y
		W = aa
		r = Z
		goto O
	}
	ab = Y
	ac = Z
	goto m
o:
	al = 0
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	Fn9800(m, b, al, aQ<<1&2, al)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto p
q:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aS&1 != 0 {
		goto P
	}
	ap = i
Q:
	s = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aq = base.B2i32(s == f)
	if s == f {
		t = aq
		goto e
	}
	if s != 0 {
		ap = s
		goto Q
	}
	t = aq
e:
	ar = t
R:
	if ar&1 != 0 {
		goto S
	}
	as = 25637984
T:
	aU = *(*int32)(unsafe.Add(a, uint32(as)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = aV
	C = aU
	goto r
P:
	am = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if am == 0 {
		goto U
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)+288))
	z = aT
	A = am - 1
V:
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	ao = base.B2i32(an == f)
	if an == f {
		t = ao
		goto e
	}
	if A != 0 {
		z = z + 4
		A = A - 1
		goto V
	}
	t = ao
	goto e
U:
	ar = 0
	goto R
S:
	as = 25637860
	goto T
s:
	if C != 0 {
		goto W
	}
	at = B
X:
	aX = *(*int32)(unsafe.Add(a, _consts[72]))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+124))
	Fn9644(m, at, c, aY, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto t
W:
	at = C
	goto X
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bt&64 != 0 {
		goto Y
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bu + 1
	aE = 262
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aE
	bv = *(*int32)(unsafe.Add(a, _consts[72]))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	Fn9983(m, c, 3, bw, b+16)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, _consts[77]))
	aF = 4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = by
	bz = *(*int32)(unsafe.Add(a, _consts[72]))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	Fn9983(m, c, aF, bA, b+16)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto h
u:
	a4 = *(*int32)(unsafe.Add(a, _consts[85]))
	if l0 != a4 {
		goto x
	}
	goto v
aa:
	a6 = *(*int32)(unsafe.Add(a, uint32(F)+104))
	k = a6
	goto c
z:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if a5 != 1 {
		goto aa
	}
	goto A
B:
	G = k + 16
	goto C
D:
	base.MemoryCopy(m, ax, G, l)
	goto E
F:
	ba = *(*int32)(unsafe.Add(a, _consts[72]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	Fn9644(m, ay, c, bb, b+16)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn11796(m, b+16)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto G
ab:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == 0 {
		goto ac
	}
	bi = *(*int32)(unsafe.Add(a, _consts[58]))
	if bi == 0 {
		goto f
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(v)+24)))
	if bj != 149 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if bk != 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, _consts[86]))
	if aC != 0 {
		J = aC
		goto i
	}
f:
	J = v
i:
	bl = *(*int32)(unsafe.Add(a, uint32(J)+20))
	w = bl
	goto d
I:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bg != 1 {
		goto ab
	}
	goto J
ac:
	bh = *(*int32)(unsafe.Add(a, uint32(I)+68))
	J = bh
	goto i
K:
	bn = *(*int32)(unsafe.Add(a, _consts[72]))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	Fn9644(m, aD, c, bo, b+16)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn11796(m, b+16)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto h
Y:
	aE = 6
	goto Z
}
func Fn10066(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, t, aY, aZ, Q, R, l, a0, a1, a2, a3, e, a4, a5, S, a6 int32
	var T, U, V, W, f, X, Y, Z, u, v, aa, a7, ab, a8, ac, w int32
	var ad, x, a9, ba, b, ae, af, bb, ag, ah, ai, y, z, aj, bc, ak int32
	var bd, al, A, am, B, be, bf, bg, o, g, an, bh, ao, bi, C, D int32
	var ap, aq, ar, p, as, q, at, au, bj, av, aw, E, c, bk, bl, ax int32
	var bm, ay, bn, bo, az, aA, aB, h, aC, aD, aE, F, G, aF, bp, aG int32
	var bq, aH, H, aI, I, br, bs, d, aJ, aK, bt, aL, aM, aN, J, K int32
	var aO, bu, aP, bv, aQ, L, aR, N, bw, bx, by, n, i, bz, aS, bA int32
	var O, P, aT, aU, aV, r, aW, s, aX, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k&4194304 != 0 {
		goto r
	}
	if k&32768 != 0 {
		goto s
	}
	aw = 0
t:
	if aw != 0 {
		j = 1
		goto a
	}
	E = 0
	if k&16777216 == E {
		j = E
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bk&32 != 0 {
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = *(*int32)(unsafe.Add(a, _consts[72]))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+260))
	h = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if az == h {
		goto v
	}
	d = az
	aJ = aA
w:
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+264))
	bt = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if bt != d {
		goto g
	}
	aL = 16
	aM = c + aL
	aN = aK + aL
	if aM == aN {
		goto x
	}
	if d == 0 {
		goto h
	}
	J = aM
	K = aN
	aO = d
y:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[73]))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[73]))))
	if aP == aQ {
		goto z
	}
	N = aP - aQ
i:
	if N != 0 {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = bw
d:
	if n == 0 {
		j = E
		goto a
	}
	i = n
A:
	if i == l2 {
		j = 1
		goto a
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if bz&1 != 0 {
		goto B
	}
	aV = l2
C:
	r = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	aW = base.B2i32(r == i)
	if r == i {
		s = aW
		goto e
	}
	if r != 0 {
		aV = r
		goto C
	}
	s = aW
e:
	aX = s
D:
	j = aX
a:
	return j
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k&524288 != 0 {
		goto E
	}
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if Q != 0 {
		goto F
	}
	av = k
G:
	return int32(uint32(av&32768)>>15) & base.B2i32(l0 == l2)
E:
	aY = Fn11172(m, l0, t, l2)
	a = m.M
	aZ = m.ExcPending
	if aZ == 0 {
		return aY
	}
b:
	return 0
F:
	R = t + 4
	l = R
H:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l+6))))
	if a0&8 != 0 {
		goto I
	}
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a4&32 != 0 {
		goto J
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, _consts[72]))
	W = *(*int32)(unsafe.Add(a, uint32(V)+260))
	f = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if U == f {
		goto K
	}
	b = U
	ae = V
L:
	af = *(*int32)(unsafe.Add(a, uint32(ae)+264))
	bb = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if b != bb {
		goto c
	}
	ag = 16
	ah = e + ag
	ai = af + ag
	if ah == ai {
		goto M
	}
	if b == 0 {
		goto j
	}
	y = ah
	z = ai
	aj = b
N:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[73]))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[73]))))
	if ak == al {
		goto O
	}
	B = ak - al
k:
	if B != 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = be
l:
	if o == 0 {
		goto m
	}
	g = o
P:
	an = 1
	if l2 == g {
		j = an
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if bh&1 != 0 {
		goto Q
	}
	ar = l2
R:
	p = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	as = base.B2i32(p == g)
	if p == g {
		q = as
		goto f
	}
	if p != 0 {
		ar = p
		goto R
	}
	q = as
f:
	at = q
S:
	if at != 0 {
		j = an
		goto a
	}
m:
	au = l + 8
	if uint32(au) < uint32(R+Q<<3) {
		l = au
		goto H
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = bj
	goto G
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	a2 = Fn11172(m, l0, a1, l2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if a2 == 0 {
		goto m
	}
	return 1
c:
	bf = Fn10036(m, e, 0, 128)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	o = bf
	goto l
J:
	a5 = *(*int32)(unsafe.Add(a, _consts[87]))
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(a5) <= uint32(int32(uint32(S-1)>>2)) {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[71]))
	T = *(*int32)(unsafe.Add(a, uint32(a6+S)))
	if T != 0 {
		g = T
		goto P
	}
	goto c
K:
	X = 16
	Y = e + X
	Z = W + X
	if Y == Z {
		goto T
	}
	if f == 0 {
		goto n
	}
	u = Y
	v = Z
	aa = f
U:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[73]))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[73]))))
	if ab == ac {
		goto V
	}
	x = ab - ac
o:
	if x == 0 {
		o = l0
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[72]))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = ba
	ae = a9
	goto L
T:
	x = 0
	goto o
n:
	x = base.B2i32(uint32(f) < uint32(f)) - base.B2i32(uint32(f) < uint32(f))
	goto o
V:
	w = 1
	ad = aa - w
	if ad != 0 {
		u = u + w
		v = v + w
		aa = ad
		goto U
	}
	goto n
M:
	B = 0
	goto k
j:
	B = base.B2i32(uint32(b) < uint32(b)) - base.B2i32(uint32(b) < uint32(b))
	goto k
O:
	A = 1
	am = aj - A
	if am != 0 {
		y = y + A
		z = z + A
		aj = am
		goto N
	}
	goto j
Q:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+272))
	if ao == 0 {
		goto W
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+288))
	C = bi
	D = ao - 1
X:
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	aq = base.B2i32(ap == g)
	if ap == g {
		q = aq
		goto f
	}
	if D != 0 {
		C = C + 4
		D = D - 1
		goto X
	}
	q = aq
	goto f
W:
	at = 0
	goto S
s:
	aw = base.B2i32(l0 == l2)
	goto t
u:
	bl = *(*int32)(unsafe.Add(a, _consts[87]))
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(int32(uint32(ax-1)>>2)) < uint32(bl) {
		goto Y
	}
Z:
	bn = Fn10036(m, c, 0, 128)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	n = bn
	goto d
Y:
	bm = *(*int32)(unsafe.Add(a, _consts[71]))
	ay = *(*int32)(unsafe.Add(a, uint32(bm+ax)))
	if ay != 0 {
		i = ay
		goto A
	}
	goto Z
g:
	bx = Fn10036(m, c, 0, 128)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	n = bx
	goto d
v:
	aC = 16
	aD = c + aC
	aE = aB + aC
	if aD == aE {
		goto aa
	}
	if h == 0 {
		goto p
	}
	F = aD
	G = aE
	aF = h
ab:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[73]))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[73]))))
	if aG == aH {
		goto ac
	}
	I = aG - aH
q:
	if I == 0 {
		n = l0
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bs = *(*int32)(unsafe.Add(a, _consts[72]))
	d = br
	aJ = bs
	goto w
aa:
	I = 0
	goto q
p:
	I = base.B2i32(uint32(h) < uint32(h)) - base.B2i32(uint32(h) < uint32(h))
	goto q
ac:
	H = 1
	aI = aF - H
	if aI != 0 {
		F = F + H
		G = G + H
		aF = aI
		goto ab
	}
	goto p
x:
	N = 0
	goto i
h:
	N = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto i
z:
	L = 1
	aR = aO - L
	if aR != 0 {
		J = J + L
		K = K + L
		aO = aR
		goto y
	}
	goto h
B:
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+272))
	if aS == 0 {
		goto ad
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+288))
	O = bA
	P = aS - 1
ae:
	aT = *(*int32)(unsafe.Add(a, uint32(O)))
	aU = base.B2i32(aT == i)
	if aT == i {
		s = aU
		goto e
	}
	if P != 0 {
		O = O + 4
		P = P - 1
		goto ae
	}
	s = aU
	goto e
ad:
	aX = 0
	goto D
}
func Fn10113(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, y, U, f, j, V, k, W, g, z, X, l, Y, A, Z, n int32
	var b, aa, B, o, ab, C, ac, d, D, ad, E, ae, af, ag, c, ah int32
	var p, q, F, ai, aj, ak, r, al, G, s, t, am, H, u, an, I int32
	var v, ao, J, ap, aq, e, K, ar, h, as, at, L, au, N, w, O int32
	var i, av, aw, P, ax, Q, ay, R, S, T, az int32
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = *(*int32)(unsafe.Add(a, uint32(y)+88))
	if U == x {
		goto e
	}
	f = y
	j = x
i:
	V = *(*int32)(unsafe.Add(a, uint32(f)+96))
	k = V + j*12
	W = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(l1) < uint32(W) {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(g) <= uint32(l1) {
		goto a
	}
	if base.B2i32(l2 != 0)&base.B2i32(uint32(l2) < uint32(g)) != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if l2 == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+68))
	l = X + g*28
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if Y&1 == 0 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if base.B2i32(A != 127)&base.B2i32(A != 70) != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(l2) < uint32(Z+g) {
		goto a
	}
c:
	n = z & -8
	b = l0 + n
	switch z & 7 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	default:
	}
a:
	S = j + 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	az = *(*int32)(unsafe.Add(a, uint32(T)+88))
	if uint32(S) < uint32(az) {
		f = T
		j = S
		goto i
	}
e:
	return
l:
	ay = *(*int32)(unsafe.Add(a, _consts[88]))
	if ay&-4438 != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if R&-4438 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = R
	goto a
m:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+68))
	e = aq + l1*28
o:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e+24))))
	if K&254 == 54 {
		goto p
	}
q:
	e = e - 28
	goto o
k:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ag == 7 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == -1 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, _consts[89]))
	p = ah + c*12
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 4294967293 < uint32(q-1) {
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(q)+10)))
	if F == 255 {
		goto f
	}
	ai = F - 1
	*(*uint8)(unsafe.Add(a, uint32(q)+10)) = uint8(ai)
f:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if c != aj {
		goto r
	}
s:
	ak = *(*int32)(unsafe.Add(a, _consts[90]))
	if ak-1 == c {
		goto t
	}
d:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	if an<<8 == I {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	J = ao - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = J
	if J != 0 {
		goto a
	}
	Fn11795(m, v)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto a
n:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D | 256
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	E = ad - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E == 0 {
		goto u
	}
	if D&-1008 != 0 {
		goto a
	}
	Fn11207(m, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
j:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	if aa<<8 == B {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	C = ab - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
		goto a
	}
	Fn11795(m, o)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		goto a
	}
b:
	return
u:
	Fn11591(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto a
r:
	Fn11276(m, c)
	a = m.M
	goto s
t:
	r = 0
	if c == r {
		u = r
		goto g
	}
	al = *(*int32)(unsafe.Add(a, _consts[89]))
	G = 12
	s = c
	t = al + c*G - G
v:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if am != 0 {
		goto w
	}
	H = s - 1
	if H != 0 {
		s = H
		t = t - 12
		goto v
	}
	u = r
g:
	*(*int32)(unsafe.Add(a, _consts[90])) = u
	goto d
w:
	u = s
	goto g
x:
	if K == 54 {
		goto y
	}
	N = *(*int32)(unsafe.Add(a, uint32(e+16)))
	w = l0 + (n + N<<2)
	O = N + 1
z:
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if av&64 != 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	P = aw - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto h
	}
	Fn9438(m, i)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
h:
	Q = O - 1
	if Q != 0 {
		w = w - 4
		O = Q
		goto z
	}
	goto a
p:
	ar = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ar == n {
		goto x
	}
	goto q
y:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if as&64 != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	L = at - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto a
	}
	Fn9438(m, h)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10322(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, R, S, T, f, n, o, U, d, p, q, r, V, s, t, u int32
	var v, w, W, X, g, x, Y, y, z, Z, aa, A, ab, ac, h, ad int32
	var ae, i, af, B, ag, C, ah, ai, aj, ak, b, D, al, am, E, an int32
	var ao, ap, F, aq, ar, c, G, H, I, as, j, J, at, e, au, K int32
	var av, aw, k, ax, L, ay, N, az, aA, aB, l, aC, O, aD, P, aE int32
	var aF, aG, aH int32
	var aI int64
	Q = m.G0
	m.G0 = Q - 32
	R = m.G0
	if R < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + T
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if n == 12 {
		goto j
	}
	d = f
	p = n
k:
	q = p & 255
	if q != 8 {
		goto l
	}
	s = d
m:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l0 + u
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if w == 0 {
		goto n
	}
	g = v
	x = w
o:
	if x&255 != 6 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	b = 0
	D = Y
q:
	al = *(*int32)(unsafe.Add(a, uint32(t)+20))
	am = *(*int32)(unsafe.Add(a, uint32(al)+24))
	E = m.T0[am].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, D, l0+S, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ao&64 != 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	F = ap - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto c
	}
	Fn9438(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
c:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ar == 0 {
		goto d
	}
	if E == 0 {
		goto d
	}
	c = E
r:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G&65280 == 0 {
		e = c
		goto e
	}
	if G&255 == 10 {
		goto s
	}
	j = c
t:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = at + 1
	e = j
e:
	aI = *(*int64)(unsafe.Add(a, uint32(e)))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = l0 + au
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(K))) = aI
d:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = l0 + aw
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ax == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	N = ay - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11795(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
b:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if aC == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	aD = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aD - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11795(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
f:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = m.G0
	m.G0 = aH + 32
	return aG + 56
i:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	h = Fn11641(m, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if h != 0 {
		b = h
		D = h
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if af == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ag - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11795(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
g:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj&6 == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ak)+8)) = 0
	goto b
h:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = l0 + y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if Z != 0 {
		goto u
	}
	Fn10097(m, y, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	A = 25636024
v:
	Fn10314(m, d, A, l1, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ac == 0 {
		goto d
	}
	c = 25636024
	goto r
j:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	d = o
	p = U
	goto k
l:
	if q != 10 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if V != 8 {
		goto h
	}
	s = r + 8
	goto m
n:
	Fn10097(m, u, l0)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		X = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
		g = 25636024
		x = X
		goto o
	}
a:
	return 0
u:
	A = z
	goto v
s:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = H + 8
	as = int32(*(*uint8)(unsafe.Add(a, uint32(H)+17)))
	if as == 0 {
		e = I
		goto e
	}
	j = I
	goto t
}
func Fn10447(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, f, g, B, C, D, E, b, F, G, j, H, q, I, r, J int32
	var K, L, N, h, k, O, s, P, l, Q, R, S, T, U, i, t int32
	var V, u, W, X, Y, n, Z, aa, ab, o, v, ac, w, ad, ae, d int32
	var af, ag, x, ah, ai, aj, p, c, ak, al, am, y, an, ao, z, ap int32
	var e int32
	var aq, ar, as, at, au int64
	A = m.G0
	f = A - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = l0 + 4
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = Fn10116(m, g, C, f+12, D+E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(N)+12))
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(k) <= 12 {
		goto h
	}
	i = k - 1
	t = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(t) <= uint32(i) {
		goto i
	}
	u = i
j:
	W = *(*int32)(unsafe.Add(a, uint32(h)+28))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+u*20)+11)))
	if X&6 == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + Y
	ar = *(*int64)(unsafe.Add(a, uint32(n)))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aa != 10 {
		goto k
	}
l:
	e = l1 + 28
b:
	m.G0 = f + 16
	return e
a:
	return 0
g:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if H == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	r = I - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11795(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = L
	goto b
d:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + aj
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if ak == 10 {
		goto m
	}
	au = *(*int64)(unsafe.Add(a, uint32(p)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(b))) = c
c:
	e = l1 + 28
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = Fn9460(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149697
	as = *(*int64)(unsafe.Add(a, uint32(b)))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ag
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn11863(m, 8, 8870537, x)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = ai + 28
	goto b
h:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	s = k << 1
	if int32(uint32(O)>>(uint(s)%32))&192 == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + P
	aq = *(*int64)(unsafe.Add(a, uint32(l)))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if R != 10 {
		goto n
	}
o:
	e = l1 + 28
	goto b
n:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if int32(uint32(U)>>(uint(s)%32))&128 == 0 {
		goto e
	}
	goto o
i:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if V&64 == 0 {
		goto d
	}
	u = t
	goto j
k:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	o = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	v = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(v) <= uint32(i) {
		goto p
	}
	w = i
q:
	ad = *(*int32)(unsafe.Add(a, uint32(o)+28))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+w*20)+11)))
	if ae&4 == 0 {
		goto e
	}
	goto l
p:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	if ac&64 == 0 {
		goto e
	}
	w = v
	goto q
m:
	at = *(*int64)(unsafe.Add(a, uint32(c)+8))
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	y = am - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y == 0 {
		goto r
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ao == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ap + 1
	goto c
r:
	Fn9481(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10458(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, H, g, I, c, i, o, J, k, K, L, N, O, P, p, e int32
	var Q, q, l, R, r, S, s, t, u, v, d, w, T, U, V, h int32
	var W, X, b, x, Y, Z, aa, y, ab, z, ac, ad, A, ae, B, f int32
	var af, C, n, ag, D, ah, ai, aj, E, ak, al, F, am, an, G int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if I == 6 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if w != 6 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if W&64 != 0 {
		b = h
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
	b = h
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = ae + x
	f = Fn9485(m, B&-8+24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	C = f + 16
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n != 0 {
		goto g
	}
h:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = ag + 1
	if D != 0 {
		goto i
	}
j:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = l0 + aj
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ai&ah&512 | 22
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ak&64 != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	F = al - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto b
	}
k:
	Fn9438(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = an
l:
	return G + 28
d:
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	o = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if o == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = P + o
	e = Fn9485(m, p&-8+24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	q = e + 16
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l != 0 {
		goto n
	}
o:
	R = *(*int32)(unsafe.Add(a, uint32(i)+12))
	r = R + 1
	if r != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N&O&512 | 22
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + S
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	t = s
r:
	u = t
	v = 262
s:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = v
	G = l1
	goto l
m:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + J
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if K&64 != 0 {
		u = k
		v = 6
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
	t = k
	goto r
a:
	return 0
n:
	base.MemoryCopy(m, q, c+16, l)
	goto o
p:
	base.MemoryCopy(m, q+l, i+16, r)
	goto q
e:
	if w == 0 {
		goto t
	}
u:
	U = Fn11646(m, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	b = U
	goto c
t:
	Fn10093(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto u
f:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if Y != 0 {
		goto v
	}
w:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + aa
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ab&64 != 0 {
		goto x
	}
	z = 262
y:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = z
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ac&64 != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	A = ad - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A == 0 {
		goto k
	}
	goto b
v:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
	goto w
x:
	z = 6
	goto y
g:
	base.MemoryCopy(m, C, d+16, n)
	goto h
i:
	base.MemoryCopy(m, C+n, b+16, D)
	goto j
}
func Fn10462(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, H, g, I, c, i, o, J, k, K, L, N, O, P, p, e int32
	var Q, q, l, R, r, S, s, t, u, v, w, T, U, V, h, W int32
	var X, b, d, x, Y, Z, aa, y, ab, z, ac, ad, A, ae, B, f int32
	var af, C, n, ag, D, ah, ai, aj, E, ak, al, F, am, an, G int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if I == 6 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if w != 6 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if W&64 != 0 {
		b = h
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
	b = h
c:
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = ae + x
	f = Fn9485(m, B&-8+24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	C = f + 16
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n != 0 {
		goto g
	}
h:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = ag + 1
	if D != 0 {
		goto i
	}
j:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = l0 + aj
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ah&ai&512 | 22
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ak&64 != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	F = al - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto b
	}
k:
	Fn9438(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = an
l:
	return G + 28
d:
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	o = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if o == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = P + o
	e = Fn9485(m, p&-8+24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	q = e + 16
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l != 0 {
		goto n
	}
o:
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = R + 1
	if r != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N&O&512 | 22
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + S
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	t = s
r:
	u = t
	v = 262
s:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = v
	G = l1
	goto l
m:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + J
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if K&64 != 0 {
		u = k
		v = 6
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
	t = k
	goto r
a:
	return 0
n:
	base.MemoryCopy(m, q, i+16, l)
	goto o
p:
	base.MemoryCopy(m, q+l, c+16, r)
	goto q
e:
	if w == 0 {
		goto t
	}
u:
	U = Fn11646(m, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	b = U
	goto c
t:
	Fn10091(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto u
f:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if Y != 0 {
		goto v
	}
w:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + aa
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ab&64 != 0 {
		goto x
	}
	z = 262
y:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = z
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ac&64 != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	A = ad - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A == 0 {
		goto k
	}
	goto b
v:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
	goto w
x:
	z = 6
	goto y
g:
	base.MemoryCopy(m, C, b+16, n)
	goto h
i:
	base.MemoryCopy(m, C+n, d+16, D)
	goto j
}
func Fn10512(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, e, c, W, y, X, Y, g, z, f, o, l, Z, p, q, j int32
	var A, r, B, s, C, t, D, E, F, u, aa, G, v, H, I, n int32
	var ab, h, ac, ad, ae, af, ag, J, ah, K, ai, aj, ak, al, k, am int32
	var an, ao, ap, aq, ar, i, as, at, L, au, av, aw, ax, ay, N, az int32
	var O, aA, aB, d, P, aC, aD, aE, aF, aG, w, aH, Q, aI, R, aJ int32
	var aK, aL, S int32
	var b, T, x, U float64
	_, _ = ao, aE
	V = m.G0
	e = V - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if W != 0 {
		goto i
	}
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + Y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if z != 6 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	o = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < o {
		k = f
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o <= 47 {
		goto l
	}
m:
	p = f + 16
	q = e + 12
	j = 0
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	r = base.B2i32(A == 45)
	B = p + r
	s = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	if base.B2i32(s == 48)&base.B2i32(2 <= uint32(l)) != 0 {
		h = j
		goto c
	}
	C = l - r
	if 10 < C {
		h = j
		goto c
	}
	if base.B2i32(C == 10)&base.B2i32(51 <= s) != 0 {
		h = j
		goto c
	}
	t = s - 48
	*(*int32)(unsafe.Add(a, uint32(q))) = t
	if A == 45 {
		goto n
	}
	D = 1
o:
	if l != D {
		goto p
	}
	n = t
q:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ab == 45 {
		goto r
	}
	if n < 0 {
		h = j
		goto c
	}
s:
	h = 1
c:
	if h == 0 {
		k = f
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = ac
t:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(l0+aC)))
	aE = Fn11302(m, aD, P, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
e:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = l0 + aG
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aH == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	aI = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aI - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn11795(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
f:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = aL + 28
u:
	m.G0 = e + 16
	return S
i:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = X + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	P = d
	goto t
v:
	Fn10540(m, g)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if ay == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	az = *(*int32)(unsafe.Add(a, uint32(N)))
	O = az - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11795(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto e
w:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	L = *(*int32)(unsafe.Add(a, uint32(at)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	Fn11863(m, 2, 9241943, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+8))
	d = aw
	goto b
x:
	d = 1
	goto b
y:
	d = 0
	goto b
z:
	b = *(*float64)(unsafe.Add(a, uint32(g)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(b)<<1) {
		goto A
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto B
	}
	i = base.I32_trunc_sat_f64_s(b)
g:
	if base.F64_lt(b, float64(-2.147483648e+09)) != 0 {
		d = i
		goto b
	}
	if base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		d = i
		goto b
	}
	if base.F64_eq(b, base.F64_convert_i32_s(i)) != 0 {
		d = i
		goto b
	}
	Fn11643(m, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = i
	goto b
d:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(l0+am)))
	ao = Fn11285(m, an, k, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto e
C:
	Fn11863(m, 8192, 8940111, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[58]))
	if af != 0 {
		goto D
	}
	al = *(*int32)(unsafe.Add(a, _consts[66]))
	k = al
	goto d
E:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	d = ad
	goto b
k:
	switch z - 1 {
	case 0:
		goto C
	case 1:
		goto y
	case 2:
		goto x
	case 3:
		goto E
	case 4:
		goto z
	default:
		goto v
	case 8:
		goto w
	}
l:
	if o != 45 {
		k = f
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((Z-58)&255) < 246 {
		k = f
		goto d
	}
	goto m
n:
	D = 2
	goto o
p:
	E = r ^ -1 + l
	F = t
	u = B + 1
F:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	G = (aa - 48) & 255
	if 9 < uint32(G) {
		h = j
		goto c
	}
	v = F*10 + G
	*(*int32)(unsafe.Add(a, uint32(q))) = v
	H = 1
	I = E - H
	if I != 0 {
		E = I
		F = v
		u = u + H
		goto F
	}
	n = v
	goto q
r:
	if n-1 < 0 {
		h = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0 - n
	goto s
a:
	return 0
D:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if ag == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	K = ah - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11795(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
h:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = ak
	goto u
A:
	Fn11644(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	i = 0
	goto g
B:
	Fn11644(m, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	T = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), T)), b)
	if base.F64_lt(x, float64(0)) != 0 {
		goto G
	}
	U = x
H:
	i = base.I32_trunc_sat_f64_u(U)
	goto g
G:
	U = base.F64_add(base.F64_ceil(x), T)
	goto H
}
func Fn11168(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, o, c, g, h, H, I, i, p, J, v, K, L, w, N, x int32
	var O, P, Q, R, j, q, S, y, T, U, z, V, A, W, X, Y int32
	var b, B, Z, d, aa, ab, r, ac, ad, ae, af, C, ag, e, f, ah int32
	var ai, k, s, aj, D, ak, al, E, am, an, ao, l, ap, aq, n, t int32
	var ar, F, as, at, u int32
	_, _ = K, T
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = l0 + G
	c = *(*int32)(unsafe.Add(a, uint32(o)+12))
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+20))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if H&4 != 0 {
		goto f
	}
	if uint32(c) < uint32(h) {
		goto g
	}
h:
	T = 25491588
	U = *(*int32)(unsafe.Add(a, _consts[92]))
	z = U - 1
	*(*int32)(unsafe.Add(a, _consts[92])) = z
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if z == 0 {
		goto i
	}
j:
	A = l1 + V
	W = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if W != 1 {
		u = A
		goto c
	}
	X = Fn10119(m, l0, A)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return X
c:
	return u
d:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = B
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aa == 0 {
		l = d
		goto e
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ab == 10 {
		goto k
	}
	e = d
l:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ah == 10 {
		goto m
	}
	k = b
n:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	D = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if D&65280 != 0 {
		goto o
	}
p:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	E = al - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if an&-1008 != 0 {
		goto b
	}
	Fn11207(m, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = at + 28
	goto c
r:
	b = i
	B = p + 1
	goto d
f:
	if uint32(c) < uint32(h) {
		goto s
	}
t:
	K = 25491588
	L = *(*int32)(unsafe.Add(a, _consts[92]))
	w = L - 1
	*(*int32)(unsafe.Add(a, _consts[92])) = w
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if w == 0 {
		goto u
	}
v:
	x = l1 + N
	O = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if O != 1 {
		u = x
		goto c
	}
	P = Fn10119(m, l0, x)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return P
s:
	I = *(*int32)(unsafe.Add(a, uint32(g)+16))
	i = I + c<<4
	p = c
w:
	J = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if J != 0 {
		goto r
	}
	v = p + 1
	if h != v {
		i = i + 16
		p = v
		goto w
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, _consts[92])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto v
a:
	return 0
x:
	b = j
	B = q + 1
	goto d
g:
	R = *(*int32)(unsafe.Add(a, uint32(g)+16))
	j = R + c*24
	q = c
y:
	S = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if S != 0 {
		goto x
	}
	y = q + 1
	if h != y {
		j = j + 24
		q = y
		goto y
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, _consts[92])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto j
e:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ap == 10 {
		goto z
	}
	n = b
A:
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+4))
	F = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	if F&65280 == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = as + 1
	goto b
k:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if ac != 0 {
		goto B
	}
	C = r + 8
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if ag == 0 {
		l = C
		goto e
	}
	e = C
	goto l
B:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	Fn10100(m, d, b, 8, int32(uint32(ae)>>31))
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
m:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	k = ai + 8
	goto n
o:
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ak + 1
	goto p
q:
	Fn11795(m, f)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
z:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	n = aq + 8
	goto A
}
func Fn11174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, f, k, F, c, o, G, h, H, I, J, K, L, l, p, q int32
	var r, s, t, n, u, N, v, g, O, b, d, P, w, Q, x, R int32
	var S, T, U, V, i, y, W, z, X, Y, Z, aa, j, A, ab, B int32
	var C, ac, D, e, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am int64
	_, _ = S, X
	E = m.G0
	f = E - 16
	m.G0 = f
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l1 != 0 {
		goto g
	}
	c = f
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if o&65280 != 0 {
		goto i
	}
j:
	h = l0 + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if H&1 == 0 {
		goto k
	}
	Fn11695(m, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if K != 5 {
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if L != 4 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l == 0 {
		goto e
	}
	if l&1 == 0 {
		goto m
	}
	p = l & -2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		goto e
	}
	r = p + 8
	s = r
	t = r + q<<2
n:
	n = s
o:
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(u)+28)))
	if N&32 == 0 {
		g = u
		goto p
	}
	v = n + 4
	if uint32(v) < uint32(t) {
		n = v
		goto o
	}
e:
	g = 0
p:
	if g == 0 {
		goto c
	}
	O = m.G0
	b = O - 48
	m.G0 = b
	am = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	d = Fn9850(m, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	x = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if R&1 == 0 {
		goto q
	}
	X = Fn9852(m, w, b+44, b+40, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn11871(m, 8782071, b+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	j = -2147483648
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if A&64 != 0 {
		e = j
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	B = ab - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		e = j
		goto b
	}
	if A&128 != 0 {
		D = j
		goto f
	}
	C = j
r:
	Fn9438(m, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	e = C
b:
	m.G0 = b + 48
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
c:
	m.G0 = f + 16
	return
g:
	c = l1
	goto h
i:
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = G + 1
	goto j
k:
	Fn11693(m, h)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto l
	}
a:
	return
d:
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	af = Fn10098(m, l0, h, int32(uint32(ae)>>31))
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto s
	}
	if c != f {
		goto c
	}
	Fn11796(m, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto c
m:
	s = l0 + 24
	t = l0 + 28
	goto n
f:
	Fn27978(m, d)
	a = m.M
	e = D
	goto b
q:
	S = Fn9852(m, w, b+44, b+40, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	Fn11871(m, 8781911, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	i = 2147483647
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y&64 != 0 {
		e = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	z = W - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		e = i
		goto b
	}
	if y&128 == 0 {
		C = i
		goto r
	}
	D = i
	goto f
s:
	Fn11796(m, h)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto c
}
func Fn11363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, f, h, q, b, r, s, G, H, t, u, c, d, v, w, I int32
	var x, y, z, J, A, k, K, L, B, N, g, C, l, D, E, n int32
	var e, O, o, P, Q, R, p, S, i, T, U, j, V, W, X, Y int32
	var Z, aa, ab, ac int32
	F = m.G0
	f = F - 16
	m.G0 = f
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if h != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if t == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(t+l3<<2)))
	if u == 0 {
		goto a
	}
	c = 0
	d = u
h:
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v&268435456 == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w&512 == 0 {
		goto i
	}
j:
	if h == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(h+l3<<2)))
	if I == 0 {
		goto c
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v & -268435457
c:
	if c == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if x != 0 {
		goto k
	}
	y = c
l:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z&4 == 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J | 8
a:
	m.G0 = f + 16
	return
n:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	Fn11865(m, 64, 9256051, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if z&32 != 0 {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn11365(m, d, W, c, X, l0, 0, 124)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
f:
	if B == 0 {
		goto o
	}
p:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if P == 1 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p != 0 {
		goto r
	}
s:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i == 0 {
		j = b
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if T&64 != 0 {
		j = b
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
	j = b
d:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(V+l3<<2))) = j
	goto a
t:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if A&512 == 0 {
		goto u
	}
v:
	k = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if k != 0 {
		goto w
	}
x:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = L | 16
	B = k
	goto f
g:
	q = l3 << 2
	b = *(*int32)(unsafe.Add(a, uint32(h+q)))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if r != 0 {
		goto y
	}
z:
	if b == 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if G&64 != 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	B = H
	goto f
y:
	s = *(*int32)(unsafe.Add(a, uint32(q+r)))
	if s != 0 {
		c = b
		d = s
		goto h
	}
	goto z
i:
	if l3 == 0 {
		goto e
	}
	if w&128 == 0 {
		goto e
	}
	goto j
k:
	y = x
	goto l
u:
	if l3 == 0 {
		goto a
	}
	if A&128 == 0 {
		goto a
	}
	goto v
w:
	K = *(*int32)(unsafe.Add(a, uint32(k+l3<<2)))
	if K != 0 {
		goto a
	}
	goto x
o:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = N + 1
	g = *(*int32)(unsafe.Add(a, _consts[74]))
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 8 <= uint32(C-l) {
		goto A
	}
	D = 24
	E = C - g
	if uint32(E) <= uint32(D) {
		goto B
	}
	n = E
C:
	e = Fn9485(m, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, _consts[74])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + n
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 24
	o = e + 16
D:
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = o
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	goto p
A:
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 8
	o = l
	goto D
B:
	n = D
	goto C
b:
	return
q:
	Q = Fn11366(m, b, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	j = Q
	goto d
r:
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = S + 1
	goto s
}
func Fn12035(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, G, k, l, n, H, b, h, I, J, o, K, L, p, f, N int32
	var c, O, q, g, P, r, Q, j, s, t, u, v, R, w, i, x int32
	var y, S int32
	var d, T, U, V, W, z, e, A, B, C, D, E, X, Y, Z int64
	F = base.B2i32(l0 < 0)
	if l0 < 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[97]))
	if G <= l0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, _consts[98]))
	if k == 0 {
		goto h
	}
	l = k + l0*20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 0 <= n {
		b = n
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if H != 1 {
		b = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = 8
	return -1
a:
	h = 0
	if b < h {
		f = h
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[94]))
	if I <= b {
		f = h
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[95]))
	o = J + b*12
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if K != 1 {
		f = h
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if L != 0 {
		goto i
	}
	p = 1
j:
	f = p
b:
	if f == 0 {
		goto k
	}
	base.MemoryFill(m, l1, int32(0), int32(144))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 4096
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = 1
	if f == 2 {
		goto l
	}
	w = 49536
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = w
c:
	return 0
e:
	if F == 0 {
		b = l0
		goto a
	}
	return -1
h:
	b = l0
	goto a
d:
	if s <= i {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[98]))
	if x == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(x+i*20)+12))
	if y == 0 {
		goto c
	}
	Fn12063(m, y, l1, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto n
	}
	return 0
f:
	i = b
	goto d
i:
	p = 2
	goto j
k:
	N = m.G0
	c = N + -64
	m.G0 = c
	O = m.Wasi_snapshot_preview1.Fd_filestat_get(m, b, c)
	a = m.M
	q = O & 65535
	if q != 0 {
		goto o
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = d
	T = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = V
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = d
	W = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = W
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = d
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = g
	z = *(*int64)(unsafe.Add(a, uint32(c)+56))
	e = 1000000000
	A = base.I64_div_u_s(z, e)
	*(*int64)(unsafe.Add(a, uint32(l1)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(c)+48))
	C = base.I64_div_u_s(B, e)
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(c)+40))
	E = base.I64_div_u_s(D, e)
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = E
	X = D - E*e
	*(*uint32)(unsafe.Add(a, uint32(l1)+80)) = uint32(X)
	Y = B - C*e
	*(*uint32)(unsafe.Add(a, uint32(l1)+96)) = uint32(Y)
	Z = z - A*e
	*(*uint32)(unsafe.Add(a, uint32(l1)+112)) = uint32(Z)
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = g
	*(*int64)(unsafe.Add(a, uint32(l1)+132)) = d
	*(*int64)(unsafe.Add(a, uint32(l1)+124)) = d
	*(*int64)(unsafe.Add(a, uint32(l1)+116)) = d
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	r = (P - 2) & 255
	if 5 < uint32(r) {
		j = g
		goto g
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[96]))))
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = Q
	j = g
g:
	m.G0 = c - -64
	if j != 0 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, _consts[97]))
	if s <= b {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[98]))
	if t == 0 {
		goto f
	}
	u = t + b*20
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if 0 <= v {
		i = v
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if R != 1 {
		i = b
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = 8
	return 0
o:
	*(*int32)(unsafe.Add(a, _consts[54])) = q
	j = -1
	goto g
p:
	return -1
l:
	w = 4480
	goto m
n:
	return 0
}
func Fn12087(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, g, s int64
	var N, b, h, O, t, u, P, Q, R, S, v, T, U, V, w, W int32
	var x, y, z, A, i, X, j, Y, k, Z, aa, ab, d, B, ac, C int32
	var l, ad, ae, af, D, ag, E, F, ah, G, ai, aj, e, ak, al, H int32
	var am, an, n, ao, ap, I, aq, J, ar, o, f, as, at, K, au, p int32
	var c, av, aw, q, L, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI int32
	_, _, _, _, _, _, _ = P, U, Z, ae, aw, ay, aG
	r = 0
	N = m.G0
	b = N - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	u = 1
	P = Fn11736(m, b+8, u, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = 97
	*(*uint8)(unsafe.Add(a, uint32(R+16))) = uint8(S)
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 1
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(T) <= 5 {
		goto f
	}
	x = v
	y = u
g:
	*(*int32)(unsafe.Add(a, uint32(y+x)+16)) = h
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 5
	if h != 0 {
		goto h
	}
	n = z
i:
	ao = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(n+ao)+16)) = uint8(ap)
	I = 16
	aq = *(*int32)(unsafe.Add(a, uint32(t)+12))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(J)+12))
	o = m.Gophper.Fn_call(m, t+I, aq, J+I, ar)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	p = o>>31 ^ o
	c = Fn9485(m, p+1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = m.Gophper.Fn_take(m, c, p)
	a = m.M
	q = c + p
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(L)
	if o < L {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	aA = Fn12089(m, b+4, q, l1, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto m
	}
c:
	Fn11796(m, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	Fn9438(m, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, _consts[99]))
	aG = Fn9980(m, aF, 8652030, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
f:
	U = Fn11736(m, b+8, 5, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = w
	y = W
	goto g
h:
	A = l0 + 32
	g = r
n:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i != 0 {
		goto o
	}
	k = 1
p:
	Z = Fn11736(m, b+8, k, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = k
	B = ab
q:
	ac = 105
	*(*uint8)(unsafe.Add(a, uint32(d+B+15))) = uint8(ac)
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = d
	l = d + 8
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ad) <= uint32(l) {
		goto r
	}
	E = C
	F = d
s:
	*(*int64)(unsafe.Add(a, uint32(F+E)+16)) = g
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = l
	G = A + 16
	ai = Fn12088(m, b+8, G, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto t
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == 0 {
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ak&64 != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	H = al - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto b
	}
	Fn9438(m, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
u:
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = an
	goto i
o:
	X = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = X + 1
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(j) < uint32(Y) {
		d = j
		B = i
		goto q
	}
	k = j
	goto p
r:
	ae = Fn11736(m, b+8, l, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = D
	F = ag
	goto s
t:
	s = g + 1
	if base.I64_extend_i32_u(h) == s {
		goto u
	}
	A = G
	g = s
	goto n
j:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if as&64 != 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	K = at - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto d
	}
	Fn9438(m, f)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto k
e:
	Fn9438(m, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
l:
	ax = *(*int32)(unsafe.Add(a, _consts[99]))
	ay = Fn9980(m, ax, c, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto e
m:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aC == q {
		goto e
	}
	goto c
	goto c
}
func Fn12313(m *base.Module, l0 int32) {
	a := m.M
	var h, i, d, j, k, l, I, n, o, p, q, J, r, e, s, c int32
	var t, u, K, v, w, L, N, x, O, P, y, Q, R, z, S, T int32
	var A, U, V, B, W, b, C, X, f, D, Y, E, Z, F, aa, G int32
	var ab, ac int32
	var H, g int64
	h = 0
	if l0 == h {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i <= 0 {
		goto d
	}
	d = i
f:
	j = 1
	k = d - j
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if d != j {
		goto g
	}
	n = h
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n
	o = l + k<<2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	if p == q {
		goto d
	}
	Fn12343(m, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 0 < r {
		d = r
		goto f
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if e != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = e
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = H
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = H
	c = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	if c == s {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 9223372032559808512
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u == t {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = K << 3
	if v == 0 {
		goto b
	}
	base.MemoryFill(m, u, int32(0), v)
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if w != 0 {
		goto k
	}
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if x != 0 {
		goto m
	}
n:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if y != 0 {
		goto o
	}
p:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if z != 0 {
		goto q
	}
r:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if A != 0 {
		goto s
	}
t:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if B != 0 {
		goto u
	}
v:
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = b
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+212)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+468)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+444)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = g
	X = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = base.B2i32(X != b)
	f = l0 + 72
	if f != 0 {
		goto w
	}
x:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if D != 0 {
		goto y
	}
z:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if E != 0 {
		goto A
	}
B:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	if F != 0 {
		goto C
	}
e:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = G
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if ab == G {
		goto c
	}
	Fn12204(m, l0+384)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	return
g:
	I = *(*int32)(unsafe.Add(a, uint32(l+d<<2-8)))
	n = I
	goto h
a:
	return
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	goto j
k:
	L = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[L].(func(*base.Module, int32))(m, w)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto l
m:
	O = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[O].(func(*base.Module, int32))(m, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto n
o:
	Q = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[Q].(func(*base.Module, int32))(m, y)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 0
	goto p
q:
	S = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[S].(func(*base.Module, int32))(m, z)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = 0
	goto r
s:
	U = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[U].(func(*base.Module, int32))(m, A)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = 0
	goto t
u:
	Fn12417(m, B)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto x
y:
	Fn12220(m, D, 8810)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = 0
	goto z
A:
	Fn12220(m, E, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = 0
	goto B
C:
	Fn12668(m, F)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn12386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, w, x, y, j, z, A, b, B, C, e, f, D, g, E, F int32
	var G, k, H, I, J, K, l, n, o, L, p, h, q, N, r, s int32
	var t, O, u, P, Q, R, S, i, v, T, U, V, W, X, Y, Z int32
	var aa int32
	var c int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	if d != 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, _consts[101]))
	j = m.T0[y].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if j != 0 {
		b = j
		goto e
	}
	Fn12324(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if C == 0 {
		goto b
	}
	e = l2 + l3
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if 7 < l3 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if D&1 != 0 {
		goto k
	}
	if 3 < l3 {
		goto c
	}
	switch f - 34 {
	case 0, 5:
		goto f
	default:
	case 26:
		goto l
	}
c:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	n = l - 9
	if int32(1)<<(uint(n)%32)&8388611 != 0 {
		goto m
	}
	o = 0
n:
	if o == 0 {
		goto o
	}
	if 59 < l3 {
		goto b
	}
	if f != 60 {
		goto b
	}
p:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if L == 33 {
		goto b
	}
	if 2 <= l3 {
		goto q
	}
g:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	u = Fn12158(m, O, l2, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if u != 0 {
		i = u
		goto d
	}
	Fn12324(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[R].(func(*base.Module, int32))(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return 0
j:
	w = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+372)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = x - 1
	b = d
	goto e
a:
	return 0
h:
	X = *(*int32)(unsafe.Add(a, _consts[102]))
	if X == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, _consts[103]))
	if Y == 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, _consts[103]))
	m.T0[Z].(func(*base.Module, int32))(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
i:
	return b
b:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23247712
	v = Fn12621(m, l2, l3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	if v != 0 {
		goto h
	}
	Fn12324(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[V].(func(*base.Module, int32))(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23247712
	goto h
k:
	g = b + 44
	if l3 != 0 {
		goto r
	}
s:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+g))) = uint8(E)
	i = g
	goto d
r:
	base.MemoryCopy(m, g, l2, l3)
	goto s
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	k = Fn12158(m, G, l2, l3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if k != 0 {
		i = k
		goto d
	}
	Fn12324(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[J].(func(*base.Module, int32))(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 0
l:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if F == 33 {
		goto c
	}
	goto f
m:
	o = base.B2i32(uint32(n) <= 23)
	goto n
o:
	if 59 < l3 {
		goto b
	}
	if l != 13 {
		goto b
	}
	if f == 60 {
		goto p
	}
	goto b
q:
	p = 1
	h = l2 + p
	q = l3 - p
t:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	r = N - 9
	if 23 < uint32(r) {
		goto b
	}
	if int32(1)<<(uint(r)%32)&8388627 == 0 {
		goto b
	}
	s = 1
	t = q - s
	if t != 0 {
		h = h + s
		q = t
		goto t
	}
	goto g
	goto g
}
func Fn12396(m *base.Module, l0 int32) {
	a := m.M
	var q, I, J, K, L, e, N, b, f, r, s, O, P, Q, g, t int32
	var R, S, T, h, u, U, v, w, V, W, i, x, y, j, k, l int32
	var z, X, Y, Z, aa, ab, ac, n, o, A, ad, ae, B, af, ag, C int32
	var ah, D, ai, c, E, d, F, aj, G, ak, al, am, p, an, ao, ap int32
	var aq, ar, as, at, H, au int32
	q = 0
	I = m.G0
	m.G0 = I - 32
	J = m.G0
	if J < q {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[100]))
	if K == 2633 {
		goto c
	}
d:
	au = m.G0
	m.G0 = au + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if L != 0 {
		goto e
	}
f:
	goto d
e:
	e = *(*int32)(unsafe.Add(a, _consts[105]))
	if e != 0 {
		goto g
	}
h:
	i = *(*int32)(unsafe.Add(a, _consts[106]))
	if i != 0 {
		goto i
	}
j:
	af = *(*int32)(unsafe.Add(a, _consts[107]))
	if af != 0 {
		goto k
	}
l:
	C = *(*int32)(unsafe.Add(a, _consts[108]))
	if C != 0 {
		goto m
	}
n:
	D = *(*int32)(unsafe.Add(a, _consts[109]))
	if D != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, _consts[109])) = 0
	c = *(*int32)(unsafe.Add(a, _consts[110]))
	if c != 0 {
		goto q
	}
r:
	p = 0
	*(*int32)(unsafe.Add(a, _consts[107])) = p
	*(*int32)(unsafe.Add(a, _consts[110])) = p
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(p)
	Fn13089(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn13089(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if ap != 0 {
		goto s
	}
t:
	Fn12204(m, 25695100)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	H = 0
	*(*uint8)(unsafe.Add(a, _consts[113])) = uint8(H)
	*(*uint8)(unsafe.Add(a, _consts[104])) = uint8(H)
	goto f
g:
	N = *(*int32)(unsafe.Add(a, _consts[114]))
	if 0 < N {
		goto u
	}
	v = e
v:
	w = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = w
	*(*int32)(unsafe.Add(a, _consts[114])) = w
	V = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[V].(func(*base.Module, int32))(m, v)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = 0
	goto h
u:
	b = 4
	f = e
	r = q
w:
	s = *(*int32)(unsafe.Add(a, uint32(b+f-4)))
	if s != 0 {
		goto x
	}
	g = f
y:
	t = *(*int32)(unsafe.Add(a, uint32(b+g)))
	if t != 0 {
		goto z
	}
	h = g
A:
	u = r + 1
	U = *(*int32)(unsafe.Add(a, _consts[114]))
	if u < U {
		b = b + 8
		f = h
		r = u
		goto w
	}
	v = h
	goto v
x:
	O = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[O].(func(*base.Module, int32))(m, s)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		Q = *(*int32)(unsafe.Add(a, _consts[105]))
		g = Q
		goto y
	}
a:
	return
z:
	R = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[R].(func(*base.Module, int32))(m, t)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[105]))
	h = T
	goto A
i:
	x = *(*int32)(unsafe.Add(a, _consts[116]))
	if 0 < x {
		goto B
	}
	A = i
C:
	ad = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[ad].(func(*base.Module, int32))(m, A)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	B = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = B
	*(*int32)(unsafe.Add(a, _consts[106])) = B
	goto j
B:
	y = x
	j = i
D:
	k = y - 1
	*(*int32)(unsafe.Add(a, _consts[116])) = k
	l = *(*int32)(unsafe.Add(a, uint32(j+k<<2)))
	if l != 0 {
		goto E
	}
	n = k
	o = j
F:
	if 0 < n {
		y = n
		j = o
		goto D
	}
	A = o
	goto C
E:
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if z != 0 {
		goto G
	}
H:
	Z = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[Z].(func(*base.Module, int32))(m, l)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[106]))
	ac = *(*int32)(unsafe.Add(a, _consts[116]))
	n = ac
	o = ab
	goto F
G:
	X = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[X].(func(*base.Module, int32))(m, z)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto H
k:
	Fn12658(m, 9314730, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto l
m:
	Fn12220(m, C, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = 0
	goto n
o:
	Fn12220(m, D, 8850)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto p
q:
	E = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if E != 0 {
		goto I
	}
J:
	G = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if G != 0 {
		goto K
	}
L:
	al = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[al].(func(*base.Module, int32))(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto r
I:
	d = E
M:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn12657(m, d, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if F != 0 {
		d = F
		goto M
	}
	goto J
K:
	Fn12220(m, G, 8851)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto L
s:
	aq = *(*int32)(unsafe.Add(a, _consts[117]))
	Fn12220(m, aq, 8872)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = 0
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(as)
	goto t
}
func Fn12566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, as, b, d, at, S, T, au, g, av, U, u, V, l, aw, v int32
	var ax, ay, W, az, aA, aB, aC, h, X, w, Y, n, aD, x, aE, aF int32
	var Z, aG, aH, aI, aJ, i, y, z, aK, aL, aM, H, aa, A, ab, ac int32
	var o, aN, B, aO, aP, ad, aQ, aR, aS, aT, j, ae, C, af, ag, p int32
	var aU, D, aV, aW, ah, aX, aY, aZ, a0, k, I, J, a1, e, a2, ai int32
	var K, aj, E, q, F, ak, G, L, al, am, a3, N, an, a4, ao, a5 int32
	var O, P, ap, a6, aq, r, ar, Q, a7, a8, a9, ba, bb, R, bc, bd int32
	var be, s, bf, f, bg, bh, bi, t int32
	_ = a7
	c = 0
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	if l1 == c {
		t = c
		goto c
	}
	if l2 == 0 {
		t = c
		goto c
	}
	if l3 == 0 {
		t = c
		goto c
	}
	if l4 == 0 {
		t = c
		goto c
	}
	d = Fn12400(m, l3, b+76)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if d == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if S == 0 {
		H = c
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if T == 0 {
		H = c
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	g = Fn12397(m, au, T, b+16, 50)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if g == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if U != 0 {
		goto o
	}
p:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if X == 0 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(X)+44))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	n = 0
	aD = m.G0
	x = aD - 16
	m.G0 = x
	if w == n {
		i = n
		goto d
	}
	if d == 0 {
		i = n
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aE == 0 {
		i = n
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)+16))
	Z = 0
	aG = Fn12224(m, aF, d, Y, g, Z)
	a = m.M
	aH = Fn12225(m, w, d, Y, g, aG, x+12)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aI == Z {
		i = n
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	i = aJ
d:
	m.G0 = x + 16
	y = i
	z = base.B2i32(i != 0)
k:
	if g == b+16 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g == aK {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[aL].(func(*base.Module, int32))(m, g)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
l:
	if y != 0 {
		I = y
		J = z
		goto m
	}
	H = z
j:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aa != 0 {
		goto r
	}
s:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ae == 0 {
		f = c
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(ae)+44))
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	p = 0
	aU = m.G0
	D = aU - 16
	m.G0 = D
	if C == p {
		k = p
		goto e
	}
	if d == 0 {
		k = p
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if aV == 0 {
		k = p
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ah = 0
	aX = Fn12224(m, aW, d, af, ag, ah)
	a = m.M
	aY = Fn12225(m, C, d, af, ag, aX, D+12)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aZ == ah {
		k = p
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	k = a0
e:
	m.G0 = D + 16
	if k == 0 {
		f = c
		goto a
	}
	I = k
	J = 1
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(I)+40))
	if a1 == 1 {
		f = c
		goto a
	}
	e = Fn12622(m, l4)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if e == 0 {
		goto i
	}
	ai = e - 1
t:
	K = ai + 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aj == 32 {
		ai = K
		goto t
	}
	E = K
	q = aj
	F = e
n:
	ak = q & 255
	if ak != 32 {
		goto u
	}
	G = E
	L = q
v:
	al = L & 255
	if base.B2i32(al != 32) == 0 {
		goto w
	}
	if al == 0 {
		E = G
		q = L
		goto n
	}
	N = G
	an = 32
x:
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(an)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	E = N
	q = a4
	F = F + 1
	goto n
c:
	m.G0 = b + 80
	return t
a:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bh = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[bh].(func(*base.Module, int32))(m, bg)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	t = f
	goto c
i:
	if l0 != 0 {
		goto y
	}
	s = 0
	Fn12202(m, s, s, s, 23, s)
	a = m.M
	bf = m.ExcPending
	if bf == 0 {
		f = s
		goto a
	}
b:
	return 0
o:
	u = *(*int32)(unsafe.Add(a, uint32(U)+44))
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l = 0
	aw = m.G0
	v = aw - 16
	m.G0 = v
	if u == l {
		h = l
		goto f
	}
	if d == 0 {
		h = l
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ax == 0 {
		h = l
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)+16))
	W = 0
	az = Fn12224(m, ay, d, V, g, W)
	a = m.M
	aA = Fn12225(m, u, d, V, g, az, v+12)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if aB == W {
		h = l
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	h = aC
f:
	m.G0 = v + 16
	if h != 0 {
		y = h
		z = c
		goto k
	}
	goto p
q:
	y = 0
	z = c
	goto k
r:
	A = *(*int32)(unsafe.Add(a, uint32(aa)+44))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	o = 0
	aN = m.G0
	B = aN - 16
	m.G0 = B
	if A == o {
		j = o
		goto g
	}
	if d == 0 {
		j = o
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if aO == 0 {
		j = o
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ad = 0
	aQ = Fn12224(m, aP, d, ab, ac, ad)
	a = m.M
	aR = Fn12225(m, A, d, ab, ac, aQ, B+12)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if aS == ad {
		j = o
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	j = aT
g:
	m.G0 = B + 16
	if j != 0 {
		I = j
		J = H
		goto m
	}
	goto s
z:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ao)
	if J == ao {
		f = e
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if a5 == 0 {
		f = e
		goto a
	}
	if l4 == e {
		goto A
	}
	if l4 == 0 {
		goto B
	}
	if e == 0 {
		goto C
	}
	O = l4
	P = e
D:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if ap != a6 {
		goto E
	}
	aq = 1
	if ap != 0 {
		O = O + aq
		P = P + aq
		goto D
	}
	r = 1
h:
	if r != 0 {
		f = e
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	a7 = Fn12533(m, l0, l2, 530, 2, l3, ar, Q, Q, 9315396, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	f = e
	goto a
u:
	if ak == 0 {
		goto z
	}
	N = E + 1
	an = q
	goto x
w:
	am = G + 1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	G = am
	L = a3
	goto v
A:
	r = 1
	goto h
B:
	r = 0
	goto h
C:
	r = 0
	goto h
E:
	r = 0
	goto h
y:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if a9&2 != 0 {
		goto F
	}
	R = 0
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12202(m, R, bc, bd, 23, R)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	f = R
	goto a
F:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12324(m, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	f = 0
	goto a
}
func Fn13269(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, W, X, Y, Z, aa, ab, b, l, i, n, u, ac, ad, v, w int32
	var x, y, j, ae, af, o, ag, ah, ai, z, p, q, A, B, C, D int32
	var aj, E, F, G, r, H, g, ak, c, al, I, am, J, an, ao, K int32
	var ap, aq, ar, as, at, d, L, au, N, av, aw, O, ax, ay, P, Q int32
	var s, h, az, e, aA, R, aB, S, aC, aD, T, aE, aF, aG, aH, aI int32
	var f, U, t, V, aJ int32
	k = 0
	W = m.G0
	m.G0 = W - 32
	X = m.G0
	if X < k {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Y <= 0 {
		t = l0
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = Z
	l = aa
	i = k
	n = ab
	u = k
h:
	ac = *(*int32)(unsafe.Add(a, uint32(i+n)))
	if l < b {
		goto i
	}
	if b <= 0 {
		goto j
	}
	if 9999999 < uint32(b) {
		goto e
	}
	v = 10000000
	w = 1
	x = int32(uint32(b+w) >> (uint(w) % 32))
	if uint32(v-x) < uint32(b) {
		goto k
	}
	y = x + b
l:
	j = y
m:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = *(*int32)(unsafe.Add(a, _consts[118]))
	o = m.T0[af].(func(*base.Module, int32, int32) int32)(m, ae, j<<2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = j
	p = ah
	q = ai
	A = o
n:
	*(*int32)(unsafe.Add(a, uint32(A+p<<2))) = ac
	B = 1
	C = p + B
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	*(*int32)(unsafe.Add(a, uint32(i+q))) = 0
	D = u + B
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if D < aj {
		b = z
		l = C
		i = i + 4
		n = q
		u = D
		goto h
	}
	t = l0
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	V = t
o:
	aJ = m.G0
	m.G0 = aJ + 32
	return V
g:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if E != 0 {
		goto p
	}
q:
	O = 0
	ax = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[ax].(func(*base.Module, int32))(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if P <= 0 {
		V = O
		goto o
	}
	Q = 0
	s = O
	h = P
r:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(az+s)))
	if e == 0 {
		f = h
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aA != 18 {
		f = h
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if R == 0 {
		f = h
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if aB == 18 {
		f = h
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if S != 0 {
		goto s
	}
t:
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if T != 0 {
		goto u
	}
f:
	aG = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[aG].(func(*base.Module, int32))(m, e)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = aI
b:
	U = Q + 1
	if U < f {
		Q = U
		s = s + 4
		h = f
		goto r
	}
	t = 0
	goto d
i:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = b
	p = l
	q = n
	A = ad
	goto n
j:
	j = 10
	goto m
k:
	y = v
	goto l
a:
	return 0
p:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < F {
		goto v
	}
	N = E
w:
	av = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[av].(func(*base.Module, int32))(m, N)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto q
v:
	G = 0
	r = G
	H = G
	g = F
x:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(ak+r)))
	if c == 0 {
		d = g
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if al != 18 {
		d = g
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I == 0 {
		d = g
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if am == 18 {
		d = g
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J != 0 {
		goto y
	}
z:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if K != 0 {
		goto A
	}
B:
	ar = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[ar].(func(*base.Module, int32))(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = at
c:
	L = H + 1
	if L < d {
		r = r + 4
		H = L
		g = d
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = au
	goto w
y:
	an = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[an].(func(*base.Module, int32))(m, J)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto z
A:
	ap = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[ap].(func(*base.Module, int32))(m, K)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto B
s:
	aC = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[aC].(func(*base.Module, int32))(m, S)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto t
u:
	aE = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[aE].(func(*base.Module, int32))(m, T)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn13277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, A, B, C, d, n, o, p, q, D, r, s, e, t, u, f int32
	var E, b, F, v, g, w, h, i, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, x, W, X, j, Y, k, Z, aa, ab int32
	var ac, ad, ae, af, y, ag, c, z, ah int32
	_ = ad
	l = 0
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < l {
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if C != 49 {
		c = -6
		goto a
	}
	d = -2
	if l0 == 0 {
		c = d
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if o == n {
		goto e
	}
	q = o
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if D == 0 {
		goto g
	}
h:
	if l3 < 0 {
		goto i
	}
	if uint32(l3) < 16 {
		goto j
	}
	r = 2
	s = l3 - 16
k:
	e = s
	t = r
	u = 1
l:
	if 4 < uint32(l5) {
		c = d
		goto a
	}
	if l1 == -1 {
		goto m
	}
	f = l1
n:
	if 9 < uint32(f) {
		c = d
		goto a
	}
	if l2 != 8 {
		c = d
		goto a
	}
	if uint32(l4-10) < 4294967287 {
		c = d
		goto a
	}
	if uint32(e-16) < 4294967288 {
		c = d
		goto a
	}
	if base.B2i32(e == 8)&u != 0 {
		c = d
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, E, 1, 5836)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if b == 0 {
		c = -4
		goto a
	}
	v = 8
	base.MemoryFill(m, b+v, int32(0), int32(5828))
	if e == v {
		goto o
	}
	g = e
p:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 42
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l4 + 7
	w = int32(128) << (uint(l4) % 32)
	h = 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w - h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	i = h << (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	G = base.I32_div_u_s((l4+9)&255, int32(3))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i - h
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, H, i, 2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	L = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	N = *(*int32)(unsafe.Add(a, uint32(b)+44))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, L, N, 2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, S, 2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	x = int32(64) << (uint(l4) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = x
	W = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, W, x, 4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k << 2
	Z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Z == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aa == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		goto c
	}
	if j != 0 {
		goto q
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 666
	ac = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ac
	ad = Fn13278(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	z = -4
r:
	ah = m.G0
	m.G0 = ah + 32
	return z
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	z = c
	goto r
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	p = 8967
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	q = p
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 8968
	goto h
i:
	if uint32(l3) < 4294967281 {
		c = d
		goto a
	}
	r = l
	s = 0 - l3
	goto k
j:
	e = l3
	t = 1
	u = 0
	goto l
m:
	f = 6
	goto n
b:
	return 0
o:
	g = 9
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	af = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = k + j
	y = 3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = k*y - y
	ag = Fn13279(m, l0)
	a = m.M
	c = ag
	goto a
}
func Fn13453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, an, n, w, O, x, ao, y, z, P, Q, R, q, ap, S, A int32
	var g, B, r, e, s, o, h, T, C, t, aq, ar, as, b, at, D int32
	var U, au, V, u, W, av, aw, ax, ay, X, E, az, Y, F, Z, f int32
	var aA, aa, v, G, aB, ab, aC, aD, ac, H, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, I, J, K, aN, ad, aO, aP, ae, af, aQ, i, j, k int32
	var l, ag, ah, p, ai, aj, L, ak, aR, al, aS, aT, am, N, aU, aV int32
	var d int32
	_ = ap
	c = 0
	an = m.G0
	n = an - 16
	m.G0 = n
	if l0 == c {
		d = c
		goto a
	}
	if l2 == 0 {
		d = c
		goto a
	}
	if l1 == 0 {
		d = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if w == 0 {
		d = c
		goto a
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == O {
		d = c
		goto a
	}
	if x == 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ao
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+2292))
	if z != 0 {
		goto m
	}
	Q = 0
	R = c
n:
	if y <= 0 {
		d = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+2288))
	ap = base.B2i32(q == 1)
	if q == 1 {
		goto o
	}
	S = z
p:
	if q == 1 {
		goto q
	}
	A = R
r:
	if q == 1 {
		goto s
	}
	g = Q
t:
	B = 0
	r = B
	e = c
	s = c
	o = B
	h = c
u:
	if r == 0 {
		goto f
	}
	if s == 0 {
		goto f
	}
	T = 1
	ah = T
	p = e
	ai = T
	aj = h
v:
	L = 0
	ak = base.B2i32(ai == L) | base.B2i32(ah == L)
	if A == L {
		goto g
	}
	if p == 0 {
		goto g
	}
	if ak == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)+20))
	al = aR + aj*6
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(al)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aT
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	N = p
w:
	aU = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if aU == 0 {
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(N)+12))
	d = base.B2i32(aV != 0)
a:
	m.G0 = n + 16
	return d
k:
	y = -1
	goto l
m:
	P = Fn27955(m, z)
	a = m.M
	Q = P
	R = base.B2i32(P != 0)
	goto n
o:
	S = 0
	goto p
q:
	A = 1
	goto r
s:
	g = 0
	goto t
f:
	C = *(*int32)(unsafe.Add(a, uint32(w)))
	t = 0
	if C == t {
		b = t
		goto d
	}
	if o < 0 {
		b = t
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	if aq <= o {
		b = t
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(C)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar+o<<2)))
	b = as
d:
	if b == 0 {
		i = r
		j = e
		k = s
		l = h
		goto b
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if at != 65037 {
		i = r
		j = e
		k = s
		l = h
		goto b
	}
	if A&base.B2i32(g == B) != 0 {
		f = 1
		goto c
	}
	if g != 0 {
		goto y
	}
z:
	f = 1
c:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aA != 0 {
		goto A
	}
B:
	i = 0
	j = e
	k = f
	l = h
b:
	ag = o + 1
	if ag != y {
		r = i
		e = j
		s = k
		o = ag
		h = l
		goto u
	}
	ah = i
	p = j
	ai = k
	aj = l
	goto v
y:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if D == 0 {
		goto C
	}
	U = 0
	au = Fn27955(m, D)
	a = m.M
	if au != g {
		f = U
		goto c
	}
	V = 0
	if g == V {
		goto D
	}
	u = V
E:
	W = S + u
	av = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	aw = Fn15801(m, av)
	a = m.M
	ax = int32(*(*int8)(unsafe.Add(a, uint32(D+u))))
	ay = Fn15801(m, ax)
	a = m.M
	X = aw - ay
	if X != 0 {
		F = X
		goto i
	}
	E = 0
	az = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if az == E {
		F = E
		goto i
	}
	Y = u + 1
	if uint32(Y) < uint32(g) {
		u = Y
		goto E
	}
	F = E
i:
	Z = F
F:
	if Z != 0 {
		f = U
		goto c
	}
	goto z
C:
	f = 0
	goto c
D:
	Z = 0
	goto F
A:
	aa = 0
	v = aa
	G = aa
G:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ab = aB + v
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+4)))
	*(*uint16)(unsafe.Add(a, uint32(n)+12)) = uint16(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aD
	ac = 0
	H = n + 8
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(H)+4)))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(H)+2)))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	aH = Fn15724(m, aG)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto e
	}
	if aH == 0 {
		I = ac
		goto j
	}
	aJ = Fn15725(m, aF)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto e
	}
	if aJ == 0 {
		I = ac
		goto j
	}
	aL = Fn15726(m, aE)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto e
	}
	I = base.B2i32(aL != 0)
j:
	if I != 0 {
		goto H
	}
	af = G + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if af != aQ {
		v = v + 6
		G = af
		goto G
	}
	goto B
e:
	return 0
H:
	if e != 0 {
		goto I
	}
	J = G
J:
	if e != 0 {
		goto K
	}
	K = b
L:
	if f == 0 {
		goto M
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ad = aN + v
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(aO)
	aP = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aP
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	ae = 1
	i = ae
	j = K
	k = ae
	l = J
	goto b
I:
	J = h
	goto J
K:
	K = e
	goto L
M:
	i = 1
	j = K
	k = f
	l = J
	goto b
h:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	if am != 0 {
		N = am
		goto w
	}
	d = 0
	goto a
g:
	if ak == 0 {
		goto h
	}
	d = 0
	goto a
x:
	d = 0
	goto a
}
func Fn14075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ah, ai, w, aj, k, o, x, y, z, l, A, f, B, p, C, D int32
	var E, g, F, G, q, n, r, h, i, b, c, s, ak, H, I, J int32
	var K, L, d, N, al, am, an, O, P, ao, Q, R, S, t, T, U int32
	var V, ap, W, X, Y, Z, aa, j, e, u, ab, v, ac, ad, aq, ar int32
	var ae, as, af, at, au, ag, av int32
	if l4 <= 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	x = 31
	y = o & x
	if y == x {
		goto e
	}
	E = l4 - 1
	if E == 0 {
		goto a
	}
	g = k + 1
	F = y
	G = E
f:
	q = o & 32
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	*(*int32)(unsafe.Add(a, uint32(l3))) = o & 192
	n = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if n != -128 {
		goto g
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	if q == u {
		goto a
	}
	ab = 1
	v = g + ab
	ac = u
	ad = ab
h:
	if l4+k-v < ac {
		goto i
	}
	af = q
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	return ad | af
d:
	Fn14959(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	Fn14960(m, 8987468, 56, 8489780)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	w = 0
	Fn14961(m, 13, 224, w, w)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		return 128
	}
b:
	return 0
a:
	Fn14959(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	Fn14960(m, 8987468, 105, 8489780)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	ag = 0
	Fn14961(m, 13, 123, ag, ag)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	return 128
e:
	if l4 == 1 {
		goto a
	}
	z = 2
	l = k + z
	A = 0
	f = l4 - z
k:
	B = A << 7
	p = int32(*(*int8)(unsafe.Add(a, uint32(l-1))))
	if 0 <= p {
		goto l
	}
	if f == 0 {
		goto a
	}
	C = 1
	D = B | p&127
	if D <= 16777215 {
		l = l + C
		A = D
		f = f - C
		goto k
	}
	goto a
l:
	if f == 0 {
		goto a
	}
	g = l
	F = B | p
	G = f
	goto f
g:
	r = g + 1
	h = n & 127
	if 0 <= n {
		goto m
	}
	if uint32(G) <= uint32(h) {
		goto a
	}
	i = 0
	if h == i {
		j = r
		e = i
		goto c
	}
	b = h
	c = r
	s = n
n:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ak != 0 {
		goto o
	}
	H = 1
	I = b - H
	if I != 0 {
		b = I
		c = c + H
		s = s + 3
		goto n
	}
	j = h + g + 1
	e = i
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	v = j
	ac = e
	ad = 0
	goto h
m:
	j = r
	e = h
	goto c
o:
	if 4 < uint32(b) {
		goto a
	}
	if b == 0 {
		j = c
		e = i
		goto c
	}
	if uint32(0-b) <= 4294967292 {
		goto p
	}
	R = c
	S = i
q:
	t = R
	T = S
	U = s & 3
r:
	V = T << 8
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	W = V | ap
	X = 1
	Y = U - X
	if Y != 0 {
		t = t + X
		T = W
		U = Y
		goto r
	}
	Z = V
	aa = W
s:
	if Z < 0 {
		goto a
	}
	j = b + c
	e = aa
	goto c
p:
	J = c
	K = b & 4
t:
	L = 4
	d = J + L
	N = K - L
	if N != 0 {
		J = d
		K = N
		goto t
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d-2))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d-4))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d-3))))
	O = 8
	P = (al | (am<<16 | an<<(uint(O)%32))) << (uint(O) % 32)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d-1))))
	Q = P | ao
	if b&3 == 0 {
		Z = P
		aa = Q
		goto s
	}
	R = d
	S = Q
	goto q
i:
	Fn14959(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	Fn14960(m, 8987468, 95, 8489780)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	ae = 0
	Fn14961(m, 13, 155, ae, ae)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	af = q | 128
	goto j
}
func Fn14833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var y, j, aZ, a0, ag, a1, z, a2, a3, ah, a4, A, ai, aj, a5, B int32
	var a6, a7, ak, a8, a9, al, ba, bb, bc, am, bd, e, C, D, b, be int32
	var k, bf, n, bg, q, c, bh, d, E, F, G, bi, an, bj, H, r int32
	var ao, ap, aq, I, ar, as, J, K, at, au, L, N, av, O, P, aw int32
	var Q, R, ax, ay, az, aA, aB, aC, aD, aE, bk, S, aF, aG, T, aH int32
	var U, V, aI, W, X, aJ, Y, Z, aK, aL, l, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, aa, ab, bx, i, by, s, ac, bz, t int32
	var aM, ad, aN, aO, u, ae, aP, bA, v, aQ, bB, w, af, aR, aS, aT int32
	var bC, x, o, aU, bD, bE, bF, bG, bH, bI, bJ, bK, bL, aV, f, g int32
	var h, bM, bN, aW, bO, p, bP, bQ, bR, bS, bT, bU, aX, aY, bV, bW int32
	var bX int32
	y = 0
	if l0 != 0 {
		goto k
	}
l:
	Fn14959(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn14960(m, 8980841, 148, 8623919)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ag = 0
	Fn14961(m, 16, 786690, ag, ag)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	return 0
m:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto n
	}
	A = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ai == A {
		B = A
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj == 0 {
		B = A
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	B = int32(uint32(a5^-1)>>2) & 1
e:
	if B == 0 {
		goto o
	}
	if l1 != 0 {
		e = l1
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	al = Fn14312(m, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if al != 0 {
		e = al
		goto f
	}
	Fn14959(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn14960(m, 8980841, 163, 8623919)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	am = 0
	Fn14961(m, 16, 524291, am, am)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	return 0
k:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j != 0 {
		goto m
	}
	goto l
a:
	return 0
n:
	Fn14959(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn14960(m, 8980841, 152, 8623919)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ah = 0
	Fn14961(m, 16, 125, ah, ah)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	return 0
o:
	Fn14959(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn14960(m, 8980841, 157, 8623919)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ak = 0
	Fn14961(m, 16, 159, ak, ak)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	return 0
f:
	C = 524291
	D = 172
	b = Fn14341(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	k = Fn14340(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	n = Fn14340(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if b == 0 {
		f = D
		g = C
		h = y
		goto b
	}
	if k == 0 {
		f = D
		g = C
		h = y
		goto b
	}
	if n == 0 {
		f = D
		g = C
		h = y
		goto b
	}
	q = 524304
	c = Fn14790(m, j)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if c == 0 {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if d == 0 {
		goto q
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = F - 1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if bi&4 != 0 {
		goto r
	}
	if F == 0 {
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(bk+G<<2)))
	aF = 0
	aG = 16
	T = int32(uint32(S) >> (uint(aG) % 32))
	if T != 0 {
		goto t
	}
	aH = aF
u:
	if T != 0 {
		goto v
	}
	U = S
w:
	V = int32(uint32(U) >> 8)
	if V != 0 {
		goto x
	}
	aI = 0
y:
	if V != 0 {
		goto z
	}
	W = U
A:
	X = int32(uint32(W) >> 4)
	if X != 0 {
		goto B
	}
	aJ = 0
C:
	if X != 0 {
		goto D
	}
	Y = W
E:
	Z = int32(uint32(Y) >> 2)
	if Z != 0 {
		goto F
	}
	aK = 0
G:
	if Z != 0 {
		goto H
	}
	aL = Y
I:
	l = G<<5 | base.B2i32(S != aF) | aH | aI | aJ | aK + base.B2i32(1 < uint32(aL))
g:
	if l < 64 {
		p = c
		goto c
	}
	bl = Fn14359(m, b, l)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		p = c
		goto c
	}
	bn = Fn14359(m, k, l)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		p = c
		goto c
	}
	bp = Fn14359(m, n, l)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		p = c
		goto c
	}
h:
	if l4 != 0 {
		goto J
	}
	bv = Fn14682(m, b, d, e)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aa = bv
i:
	if aa == 0 {
		goto K
	}
	ab = 0
	bx = m.G0
	i = bx - 16
	by = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if by != 0 {
		o = ab
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		o = ab
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	bz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bz == ab {
		goto L
	}
	t = 0
M:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t ^ -1
	aM = 1
	ad = t & aM
	if s < 2 {
		o = ad
		goto d
	}
	if s != 2 {
		goto N
	}
	aS = ad
	aT = aM
O:
	bC = *(*int32)(unsafe.Add(a, uint32(ac+aT<<2)))
	if bC != 0 {
		goto P
	}
	x = -1
Q:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x ^ -1
	o = x & aS
d:
	if o != 0 {
		goto h
	}
	aU = 0
	bD = Fn14812(m, j, c, b, aU, aU, e)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == 0 {
		goto R
	}
	bF = Fn14807(m, j, c, n, 0, e)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		goto S
	}
	bH = Fn14384(m, k, n, d, e)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		aV = 231
		goto T
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bJ == 0 {
		goto h
	}
	bK = Fn14814(m, j, b, b, e)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != 0 {
		goto U
	}
	aV = 238
T:
	f = aV
	g = 524291
	h = c
b:
	Fn14959(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn14960(m, 8980841, f, 8623919)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aW = 0
	Fn14961(m, 16, g, aW, aW)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	p = h
c:
	Fn14337(m, b)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn14337(m, k)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aX = p
	aY = 0
V:
	if l1 != e {
		goto W
	}
j:
	Fn14787(m, aX)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Fn14337(m, n)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	return aY
U:
	bR = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn14337(m, bR)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn14337(m, bT)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	aX = c
	aY = 1
	goto V
p:
	f = 176
	g = q
	h = 0
	goto b
q:
	f = 181
	g = q
	h = c
	goto b
r:
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < an {
		goto X
	}
	aD = E
Y:
	if F != 0 {
		goto Z
	}
	aE = 0
aa:
	l = aE
	goto g
X:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	H = bj
	r = G
	ao = E
	ap = an
	aq = E
ab:
	if r != 0 {
		goto ac
	}
	I = -1
ad:
	ar = 0
	as = 16
	J = *(*int32)(unsafe.Add(a, uint32(H)))
	K = int32(uint32(J) >> (uint(as) % 32))
	if K != 0 {
		goto ae
	}
	at = ar
af:
	au = 0
	if K != 0 {
		goto ag
	}
	L = J
ah:
	N = int32(uint32(L) >> 8)
	if N != 0 {
		goto ai
	}
	av = au
aj:
	if N != 0 {
		goto ak
	}
	O = L
al:
	P = int32(uint32(O) >> 4)
	if P != 0 {
		goto am
	}
	aw = 0
an:
	if P != 0 {
		goto ao
	}
	Q = O
ap:
	R = int32(uint32(Q) >> 2)
	if R != 0 {
		goto aq
	}
	ax = 0
ar:
	if R != 0 {
		goto as
	}
	ay = Q
at:
	if r != 0 {
		goto au
	}
	az = at | base.B2i32(J != au) | av | aw | ax + base.B2i32(1 < uint32(ay))
av:
	aA = (I^-1)&32 + ao + az
	aB = 1
	aC = ap - aB
	if aC != 0 {
		H = H + 4
		r = r - aB
		ao = aA
		ap = aC
		aq = I
		goto ab
	}
	aD = aA
	goto Y
ac:
	I = aq
	goto ad
ae:
	at = as
	goto af
ag:
	L = K
	goto ah
ai:
	av = 8
	goto aj
ak:
	O = N
	goto al
am:
	aw = 4
	goto an
ao:
	Q = P
	goto ap
aq:
	ax = 2
	goto ar
as:
	ay = R
	goto at
au:
	az = ar
	goto av
Z:
	aE = aD
	goto aa
s:
	l = 0
	goto g
t:
	aH = aG
	goto u
v:
	U = T
	goto w
x:
	aI = 8
	goto y
z:
	W = V
	goto A
B:
	aJ = 4
	goto C
D:
	Y = X
	goto E
F:
	aK = 2
	goto G
H:
	aL = Z
	goto I
J:
	if base.B2i32(l6 != 1) == 0 {
		goto aw
	}
	bt = Fn14683(m, b, d, z, l4, l5, e)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aa = bt
	goto i
aw:
	br = Fn15803(m, b, d, z, l4, l5, l7, l8, l9)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aa = br
	goto i
K:
	f = 214
	g = 158
	h = c
	goto b
L:
	t = -1
	goto M
N:
	aN = 1
	aO = s - aN
	u = ac + 8
	ae = 0
	aP = ad
ax:
	bA = *(*int32)(unsafe.Add(a, uint32(u-4)))
	if bA != 0 {
		goto ay
	}
	v = -1
az:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	aQ = -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v ^ aQ
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	if bB != 0 {
		goto aA
	}
	w = aQ
aB:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w ^ -1
	af = w & (aP & v)
	aR = ae + 2
	if aO&-2 != aR {
		u = u + 8
		ae = aR
		aP = af
		goto ax
	}
	if aO&aN == 0 {
		o = af
		goto d
	}
	aS = af
	aT = ae + 3
	goto O
ay:
	v = 0
	goto az
aA:
	w = 0
	goto aB
P:
	x = 0
	goto Q
R:
	f = 221
	g = q
	h = c
	goto b
S:
	f = 226
	g = q
	h = c
	goto b
W:
	Fn14316(m, e)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn15591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, d, r, X, A, B, e, k, b, c, Y, Z, aa, ab, ac, C int32
	var ad, ae, D, af, E, ag, s, ah, F, G, t, l, u, n, g, h int32
	var H, I, J, K, L, N, O, ai, aj, v, j, P, ak, al, am, an int32
	var Q, ao, ap, aq, ar, as, at, o, w, x, y, au, R, S, av, aw int32
	var ax, T, U, ay, z, p, i, q, V, az, aA, aB, f int32
	W = m.G0
	d = W - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if X == 0 {
		goto o
	}
	if r == 0 {
		goto e
	}
	A = 0
	if l1 != 0 {
		goto p
	}
	B = A
q:
	if B == 0 {
		j = base.B2i32(l0|l1 == A)
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if b == c {
		n = b
		g = e
		h = k
		goto d
	}
	if b == 0 {
		goto k
	}
	if c == 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = Fn15464(m, b, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto l
	}
	Fn14959(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn14960(m, 8986732, 387, 8742382)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	C = 0
	Fn14961(m, 6, 101, C, C)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	j = -1
c:
	f = j
b:
	m.G0 = d + 16
	return f
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Q == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ao != 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aq = Fn16069(m, Q)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn15464(m, ap, aq)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto f
	}
	f = -1
	goto b
r:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P == 0 {
		goto e
	}
	ak = Fn16069(m, P)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn15464(m, r, ak)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto e
	}
	f = -1
	goto b
o:
	if r != 0 {
		goto r
	}
	f = -2
	goto b
p:
	B = l0
	goto q
g:
	j = v
	goto c
s:
	v = 1
	goto g
m:
	O = 0
	if N != 0 {
		v = O
		goto g
	}
	if L != 0 {
		v = O
		goto g
	}
	ai = Fn15471(m, I, J, K, l2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	j = ai
	goto c
d:
	if g|h == 0 {
		goto s
	}
	H = 0
	I = n
	J = h
	K = g
	L = base.B2i32(g == H)
	N = base.B2i32(h == H)
	goto m
h:
	if b == 0 {
		goto t
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ag == 0 {
		t = c
		l = b
		u = e
		goto n
	}
	if e == 0 {
		goto u
	}
	s = Fn15449(m, l1, b, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if s != 0 {
		goto v
	}
	F = c
w:
	if s != 0 {
		goto x
	}
	G = e
y:
	t = F
	l = b
	u = G
n:
	if t == l {
		n = l
		g = u
		h = k
		goto d
	}
	j = -2
	goto c
l:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if ae == 0 {
		goto h
	}
	if k == 0 {
		goto z
	}
	D = Fn15449(m, l0, c, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if D == 0 {
		goto h
	}
	E = 0
	I = c
	J = D
	K = e
	L = base.B2i32(e == E)
	N = E
	goto m
k:
	if c == 0 {
		goto h
	}
	goto l
a:
	return 0
z:
	n = c
	g = e
	h = 0
	goto d
t:
	t = c
	l = 0
	u = e
	goto n
u:
	n = b
	g = 0
	h = k
	goto d
v:
	F = b
	goto w
x:
	G = s
	goto y
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	w = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if w == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)+104))
	if au == 0 {
		goto i
	}
	R = 0
	S = Fn15592(m, l0, R, d+8, R)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if S == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = S
	i = aw
	q = x
j:
	V = -2
	if i == 0 {
		f = V
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != az {
		f = V
		goto b
	}
	aA = Fn15471(m, i, p, q, l2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	f = aA
	goto b
i:
	if o == 0 {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)+104))
	if ax == 0 {
		goto B
	}
	T = 0
	U = Fn15592(m, l1, T, d+12, T)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if U == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	p = y
	i = z
	q = U
	goto j
A:
	f = -2
	goto b
B:
	p = y
	i = o
	q = x
	goto j
C:
	p = y
	i = z
	q = x
	goto j
}
func Fn15592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, Q, c, R, S, B, T, U, C, o, V, D, r, E, W, s int32
	var F, b, g, t, X, Y, Z, aa, ab, ac, ad, ae, G, af, H, u int32
	var ag, p, ah, I, v, ai, aj, ak, al, J, j, am, an, ao, ap, aq int32
	var ar, as, w, at, au, av, K, i, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, L, aO, N, x, aP, q int32
	var aQ, O, y, aR, aS, aT, aU, P, k, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, f, d, e, z, A, a7, l int32
	var n int64
	h = 0
	Q = m.G0
	c = Q - 48
	m.G0 = c
	if l0 == h {
		l = h
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if R == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)+144))
	if T == 0 {
		l = h
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(B)+148))
	if U == 0 {
		l = h
		goto c
	}
l:
	if l2 != 0 {
		goto m
	}
n:
	o = Fn15646(m, l1, l0, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if o == 0 {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(o)+16))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = E
	Fn15645(m, o)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	s = 0
	if r == s {
		f = E
		d = s
		e = h
		goto b
	}
	F = s
	b = r
	g = r
p:
	t = l0 + 12
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	if X != 0 {
		goto q
	}
	a5 = Fn15449(m, l0, b, 135)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	f = b
	d = a5
	e = g
b:
	if l2 == 0 {
		A = e
		goto d
	}
	if d != 0 {
		goto r
	}
	z = 0
s:
	if z == 0 {
		A = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = z
	A = 0
d:
	Fn15461(m, A)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	l = d
c:
	m.G0 = c + 48
	return l
k:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if S != 0 {
		goto l
	}
	l = h
	goto c
m:
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	if C != 0 {
		F = h
		b = C
		g = h
		goto p
	}
	goto n
a:
	return 0
o:
	D = 0
	f = D
	d = D
	e = h
	goto b
q:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = n
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+144))
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if aa == ac {
		goto t
	}
u:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = Fn16069(m, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn15464(m, b, ap)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto v
	}
	w = 0
	at = *(*int32)(unsafe.Add(a, uint32(b)+20))
	au = *(*int32)(unsafe.Add(a, uint32(at)+20))
	av = Fn27948(m, au, 8472682)
	a = m.M
	if av != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 7
	*(*int32)(unsafe.Add(a, uint32(c))) = 8490035
	K = c
x:
	i = Fn15466(m, b, K)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if i == 0 {
		f = b
		d = w
		e = g
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if i == ax {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+148))
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, i, ay, l1, l3)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto e
	}
	Fn15467(m, b, i)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	f = b
	d = w
	e = g
	goto b
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if base.B2i32(ae == 1) == 0 {
		f = b
		d = F
		e = g
		goto b
	}
	G = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	H = Fn16461(m, af)
	a = m.M
	if G < H {
		goto y
	}
z:
	j = 0
f:
	if j == 0 {
		goto A
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if am != 0 {
		an = *(*int32)(unsafe.Add(a, uint32(j)+4))
		f = b
		d = an
		e = g
		goto b
	}
A:
	goto u
y:
	u = G
B:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	p = Fn16462(m, ag, u)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(p)+8))
	I = 135
	if ah&I != I {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == v {
		j = p
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ai != aj {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	al = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if ak == al {
		j = p
		goto f
	}
g:
	J = u + 1
	if H != J {
		u = J
		goto B
	}
	goto z
v:
	f = b
	d = 0
	e = g
	goto b
w:
	K = 0
	goto x
e:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aE + 1
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aG == 1 {
		goto C
	}
D:
	f = b
	d = i
	e = g
	goto b
C:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+144))
	aJ = m.T0[aI].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if aJ != aL {
		goto E
	}
F:
	Fn15461(m, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	L = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	N = Fn16461(m, aO)
	a = m.M
	if L < N {
		goto G
	}
H:
	k = 0
h:
	if k == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if aV == 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn15467(m, b, i)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	f = b
	d = aW
	e = g
	goto b
E:
	Fn15450(m, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto F
i:
	aY = Fn15451(m, l0, b, i, 135)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto I
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+144))
	a3 = m.T0[a2].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = a3
	goto D
G:
	x = L
J:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	q = Fn16462(m, aP, x)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	O = 135
	if aQ&O != O {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	if b == y {
		k = q
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aR != aS {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if aT == aU {
		k = q
		goto h
	}
j:
	P = x + 1
	if N != P {
		x = P
		goto J
	}
	goto H
I:
	Fn15467(m, b, i)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	f = b
	d = w
	e = g
	goto b
r:
	z = f
	goto s
}
func Fn15644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, o, C, D, d, p, E, q, h, i, F, G, j, r, s, k int32
	var e, t, l, H, I, J, K, c, f, u, L, N, v, O, P, Q int32
	var R, w, S, x, b, T, y, U, V, n, W, z, A, X, B int32
	g = 0
	if l4 != -1 {
		i = l4
		goto c
	}
	if l1 != 0 {
		goto l
	}
	d = l2
m:
	if d == 0 {
		goto d
	}
	p = Fn15610(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if p != 0 {
		q = d
		h = p
		goto e
	}
	k = d
	e = -1
	t = 1
n:
	if l1 == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if l == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = H + 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	c = I
o:
	if c == 0 {
		B = g
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if base.B2i32(f == 0)|t != 0 {
		goto p
	}
	if e == f {
		x = e
		goto h
	}
	Fn14959(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn14960(m, 8987182, 145, 8424825)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 6, 786691, v, v)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15461(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return 0
g:
	return B
i:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if l1 == z {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = A + 1
	if 0 < A {
		goto j
	}
	Fn15645(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return 0
b:
	Fn15461(m, n)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return 0
h:
	b = Fn15839(m, 80, 8987182, 158)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if b == 0 {
		n = c
		goto b
	}
	if l3 == 0 {
		goto i
	}
	y = Fn15852(m, l3, 8987182, 166)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	if y != 0 {
		goto i
	}
	Fn15841(m, b, 8987182, 168)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	n = c
	goto b
d:
	Fn14959(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn14960(m, 8987182, 156, 8424825)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 6, 156, w, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	n = g
	goto b
k:
	if j == 0 {
		goto d
	}
	k = j
	e = r
	t = s
	goto n
c:
	F = Fn16069(m, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = F
	r = i
	s = g
	goto k
e:
	if h != -1 {
		i = h
		goto c
	}
	j = q
	r = -1
	s = 1
	goto k
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if o != 0 {
		D = *(*int32)(unsafe.Add(a, uint32(o)+12))
		d = D
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = l2
	h = C
	goto e
a:
	return 0
f:
	J = Fn15463(m, l0, k, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = J
	goto o
p:
	if f != 0 {
		goto q
	}
	u = e
r:
	x = u
	goto h
q:
	u = f
	goto r
j:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	B = b
	goto g
}
func Fn15681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, aQ, b, I, j, J, aR, K, L, g, aS, c, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, N, d, a7, a8, O, k int32
	var P, a9, Q, R, l, S, n, T, ba, U, V, o, W, p, X, bb int32
	var Y, Z, q, bc, bd, be, bf, bg, bh, aa, r, ab, bi, ac, ad, s int32
	var bj, bk, bl, ae, t, af, bm, ag, ah, u, bn, bo, bp, ai, v, aj int32
	var bq, ak, al, w, br, bs, am, x, an, bt, ao, ap, y, bu, bv, bw int32
	var aq, z, ar, bx, as, at, f, by, bz, bA, bB, bC, au, A, av, bD int32
	var aw, ax, B, bE, bF, bG, bH, bI, ay, C, az, bJ, aA, aB, D, bK int32
	var bL, bM, bN, bO, aC, E, aD, bP, aE, aF, F, bQ, bR, bS, bT, bU int32
	var aG, G, aH, bV, aI, aJ, h, bW, aK, H, aL, bX, aM, aN, i, bY int32
	var bZ, aO, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, aP int32
	e = 0
	aQ = m.G0
	b = aQ - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if l1 == e {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I == 0 {
		goto d
	}
	j = l1
	J = I
r:
	aR = Fn27948(m, 8624315, J)
	a = m.M
	if aR == 0 {
		goto s
	}
	K = j + 20
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L != 0 {
		j = K
		J = L
		goto r
	}
d:
	g = 0
t:
	if g != 0 {
		goto u
	}
v:
	if l1 == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if O == 0 {
		goto e
	}
	k = l1
	P = O
w:
	a9 = Fn27948(m, 8631466, P)
	a = m.M
	if a9 == 0 {
		goto x
	}
	Q = k + 20
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R != 0 {
		k = Q
		P = R
		goto w
	}
e:
	l = 0
y:
	if l1 == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if S == 0 {
		goto f
	}
	n = l1
	T = S
z:
	ba = Fn27948(m, 8767588, T)
	a = m.M
	if ba == 0 {
		goto A
	}
	U = n + 20
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V != 0 {
		n = U
		T = V
		goto z
	}
f:
	o = 0
B:
	if l1 == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	if W == 0 {
		goto g
	}
	p = l1
	X = W
C:
	bb = Fn27948(m, 8623630, X)
	a = m.M
	if bb == 0 {
		goto D
	}
	Y = p + 20
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z != 0 {
		p = Y
		X = Z
		goto C
	}
g:
	q = 0
E:
	if l != 0 {
		goto F
	}
G:
	if q != 0 {
		goto H
	}
I:
	if o != 0 {
		goto J
	}
K:
	if l1 == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aa == 0 {
		goto h
	}
	r = l1
	ab = aa
L:
	bi = Fn27948(m, 8418361, ab)
	a = m.M
	if bi == 0 {
		goto M
	}
	ac = r + 20
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad != 0 {
		r = ac
		ab = ad
		goto L
	}
h:
	s = 0
N:
	if s != 0 {
		goto O
	}
P:
	if l1 == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ae == 0 {
		goto i
	}
	t = l1
	af = ae
Q:
	bm = Fn27948(m, 8598469, af)
	a = m.M
	if bm == 0 {
		goto R
	}
	ag = t + 20
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah != 0 {
		t = ag
		af = ah
		goto Q
	}
i:
	u = 0
S:
	if u != 0 {
		goto T
	}
U:
	if l1 == 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ai == 0 {
		goto j
	}
	v = l1
	aj = ai
V:
	bq = Fn27948(m, 8725924, aj)
	a = m.M
	if bq == 0 {
		goto W
	}
	ak = v + 20
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al != 0 {
		v = ak
		aj = al
		goto V
	}
j:
	w = 0
X:
	if w != 0 {
		goto Y
	}
Z:
	if l1 == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	if am == 0 {
		goto k
	}
	x = l1
	an = am
aa:
	bt = Fn27948(m, 8418354, an)
	a = m.M
	if bt == 0 {
		goto ab
	}
	ao = x + 20
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap != 0 {
		x = ao
		an = ap
		goto aa
	}
k:
	y = 0
ac:
	if y != 0 {
		goto ad
	}
ae:
	if l1 == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aq == 0 {
		goto l
	}
	z = l1
	ar = aq
af:
	bx = Fn27948(m, 8933146, ar)
	a = m.M
	if bx == 0 {
		goto ag
	}
	as = z + 20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at != 0 {
		z = as
		ar = at
		goto af
	}
l:
	f = 0
ah:
	if f != 0 {
		goto ai
	}
aj:
	if l1 == 0 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	if au == 0 {
		goto m
	}
	A = l1
	av = au
ak:
	bD = Fn27948(m, 8622813, av)
	a = m.M
	if bD == 0 {
		goto al
	}
	aw = A + 20
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax != 0 {
		A = aw
		av = ax
		goto ak
	}
m:
	B = 0
am:
	if B != 0 {
		goto an
	}
ao:
	if l1 == 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ay == 0 {
		goto n
	}
	C = l1
	az = ay
ap:
	bJ = Fn27948(m, 8767564, az)
	a = m.M
	if bJ == 0 {
		goto aq
	}
	aA = C + 20
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aB != 0 {
		C = aA
		az = aB
		goto ap
	}
n:
	D = 0
ar:
	if D != 0 {
		goto as
	}
at:
	if l1 == 0 {
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aC == 0 {
		goto o
	}
	E = l1
	aD = aC
au:
	bP = Fn27948(m, 8412795, aD)
	a = m.M
	if bP == 0 {
		goto av
	}
	aE = E + 20
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF != 0 {
		E = aE
		aD = aF
		goto au
	}
o:
	F = 0
aw:
	if F != 0 {
		goto ax
	}
ay:
	if l1 == 0 {
		goto p
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aG == 0 {
		goto p
	}
	G = l1
	aH = aG
az:
	bV = Fn27948(m, 8445505, aH)
	a = m.M
	if bV == 0 {
		goto aA
	}
	aI = G + 20
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ != 0 {
		G = aI
		aH = aJ
		goto az
	}
p:
	h = 0
aB:
	if h != 0 {
		goto aC
	}
aD:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15691(m, l0, b1, b2, b3)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15693(m, l0, b5)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aP = 1
aE:
	m.G0 = b + 32
	return aP
b:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn14339(m, b7)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn14339(m, b9)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn14339(m, cb)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn14339(m, cd)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aP = 0
	goto aE
s:
	g = j
	goto t
u:
	aS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aS != 4 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if c == 0 {
		goto b
	}
	aT = Fn15864(m, 9162314, c)
	a = m.M
	if aT == 0 {
		goto aF
	}
	aU = Fn15864(m, 9190864, c)
	a = m.M
	if aU == 0 {
		goto aG
	}
	aV = Fn15864(m, 9166641, c)
	a = m.M
	if aV == 0 {
		goto aH
	}
	aW = Fn15864(m, 9181039, c)
	a = m.M
	if aW == 0 {
		goto aI
	}
	aX = Fn15864(m, 9190640, c)
	a = m.M
	if aX == 0 {
		goto aJ
	}
	aY = Fn15864(m, 9172288, c)
	a = m.M
	if aY == 0 {
		goto aK
	}
	aZ = Fn15864(m, 9162324, c)
	a = m.M
	if aZ == 0 {
		goto aL
	}
	a0 = Fn15864(m, 9190874, c)
	a = m.M
	if a0 == 0 {
		goto aM
	}
	a1 = Fn15864(m, 9166651, c)
	a = m.M
	if a1 == 0 {
		goto aN
	}
	a2 = Fn15864(m, 9181049, c)
	a = m.M
	if a2 == 0 {
		goto aO
	}
	a3 = Fn15864(m, 9190650, c)
	a = m.M
	if a3 == 0 {
		goto aP
	}
	a4 = Fn15864(m, 9207578, c)
	a = m.M
	if a4 == 0 {
		goto aQ
	}
	a5 = Fn15864(m, 9181356, c)
	a = m.M
	if a5 == 0 {
		goto aR
	}
	a6 = Fn15864(m, 9167592, c)
	a = m.M
	if a6 != 0 {
		goto aS
	}
	N = 23445692
aT:
	d = N
c:
	if d == 0 {
		goto b
	}
	a7 = Fn15684(m, l0, d)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		goto b
	}
	goto v
aF:
	d = 23445328
	goto c
aG:
	d = 23445356
	goto c
aH:
	d = 23445384
	goto c
aI:
	d = 23445412
	goto c
aJ:
	d = 23445440
	goto c
aK:
	d = 23445468
	goto c
aL:
	d = 23445496
	goto c
aM:
	d = 23445524
	goto c
aN:
	d = 23445552
	goto c
aO:
	d = 23445580
	goto c
aP:
	d = 23445608
	goto c
aQ:
	d = 23445636
	goto c
aR:
	d = 23445664
	goto c
aS:
	N = 0
	goto aT
a:
	return 0
x:
	l = k
	goto y
A:
	o = n
	goto B
D:
	q = p
	goto E
F:
	bc = Fn15921(m, l, b+28)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		goto b
	}
	goto G
H:
	be = Fn15921(m, q, b+24)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		goto b
	}
	goto I
J:
	bg = Fn15921(m, o, b+20)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		goto b
	}
	goto K
M:
	s = r
	goto N
O:
	bj = Fn15907(m, s, b+12)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bl
	goto P
R:
	u = t
	goto S
T:
	bn = Fn15907(m, u, b+12)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bp
	goto U
W:
	w = v
	goto X
Y:
	br = Fn15921(m, w, b+16)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		goto b
	}
	goto Z
ab:
	y = x
	goto ac
ad:
	bu = Fn15907(m, y, b+12)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bw
	goto ae
ag:
	f = z
	goto ah
ai:
	by = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if by != 5 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bB = Fn15694(m, l0, bz, bA)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 0 {
		goto b
	}
	goto aj
al:
	B = A
	goto am
an:
	bE = Fn15907(m, B, b+12)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bG != 0 {
		goto aU
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bI & -2
aV:
	goto ao
aU:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bH | 1
	goto aV
aq:
	D = C
	goto ar
as:
	bK = Fn15907(m, D, b+12)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK == 0 {
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bM != 0 {
		goto aW
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bO & -3
aX:
	goto at
aW:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bN | 2
	goto aX
av:
	F = E
	goto aw
ax:
	bQ = Fn15907(m, F, b+12)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bS != 0 {
		goto aY
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bU & -5
aZ:
	goto ay
aY:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bT | 4
	goto aZ
aA:
	h = G
	goto aB
aC:
	bW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bW != 4 {
		goto b
	}
	if l1 == 0 {
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aK == 0 {
		goto q
	}
	H = l1
	aL = aK
a0:
	bX = Fn27948(m, 8549431, aL)
	a = m.M
	if bX == 0 {
		goto a1
	}
	aM = H + 20
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN != 0 {
		H = aM
		aL = aN
		goto a0
	}
q:
	i = 0
a2:
	if i != 0 {
		goto a3
	}
	aO = 0
a4:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b0
	goto aD
a1:
	i = H
	goto a2
a3:
	bY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bY != 4 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aO = bZ
	goto a4
}
func Fn15790(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, b, B, k, l, n, o, p, C, D, U, q, E, V, F, W int32
	var G, r, s, f, X, Y, Z, e, g, aa, h, i, ab, ac, ad, H int32
	var ae, af, ag, I, ah, t, j, J, u, v, w, x, K, y, L, ai int32
	var z, N, aj, O, ak, al, am, P, Q, an, R, ao, S, ap, A int32
	var c, d int64
	T = m.G0
	b = T - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	B = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	k = 64
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	l = Fn27955(m, l2)
	a = m.M
	if uint32(k) <= uint32(l) {
		goto j
	}
	n = l
k:
	if l == 0 {
		goto d
	}
	o = l2
	p = B
	C = n
l:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if D == 0 {
		goto d
	}
	U = D & 223
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(U)
	q = 1
	E = C - q
	if E != 0 {
		o = o + q
		p = p + q
		C = E
		goto l
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = Fn15783(m, V, b+20)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if F != 0 {
		goto m
	}
n:
	if 0 < l1 {
		goto o
	}
	g = Fn16444(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if g != 0 {
		goto p
	}
q:
	if g == 0 {
		goto b
	}
	h = g
r:
	i = Fn15852(m, l2, 8978862, 239)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	ac = Fn16457(m, h, i)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto e
	}
	H = 0
	if l1 <= H {
		goto s
	}
	j = l1
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	J = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	u = 64
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	v = Fn27955(m, l2)
	a = m.M
	if uint32(u) <= uint32(v) {
		goto u
	}
	w = v
v:
	if v == 0 {
		goto f
	}
	x = l2
	K = w
	y = J
w:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if L == 0 {
		goto f
	}
	ai = L & 223
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(ai)
	z = 1
	N = K - z
	if N != 0 {
		x = x + z
		K = N
		y = y + z
		goto w
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = Fn15779(m, aj, b+20, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if 0 < O {
		A = j
		goto g
	}
	Fn14959(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn14960(m, 8978862, 288, 8824507)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if O != 0 {
		goto x
	}
	P = 786691
y:
	Q = 0
	Fn14961(m, 15, P, Q, Q)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	A = 0
g:
	m.G0 = b + 96
	return A
j:
	n = k
	goto k
a:
	return 0
m:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G != 0 {
		A = G
		goto g
	}
	goto n
o:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = l1 - 1
	f = 0
	if r == f {
		e = f
		goto c
	}
	if s < 0 {
		e = f
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if X <= s {
		e = f
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+s<<2)))
	e = Z
c:
	if e != 0 {
		h = e
		goto r
	}
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 10084
	goto q
h:
	Fn15841(m, S, 8978862, 256)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
i:
	Fn16460(m, h, 10081)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	S = R
	goto h
e:
	if 0 < l1 {
		S = i
		goto h
	}
	R = i
	goto i
s:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = Fn16457(m, ae, h)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		R = H
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I == 0 {
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	t = ah
A:
	if t == 0 {
		goto b
	}
	j = t
	goto t
z:
	t = -1
	goto A
u:
	w = u
	goto v
x:
	P = 132
	goto y
}
func Fn16437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, aN, b, aO, c, aP, e, aQ, f, aR, d, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, g, ba, bb int32
	var Z, bc, bd, be, j, bf, bg, bh, bi, bj, k, h, q, r, bk, aa int32
	var bl, s, l, ab, ac, ad, t, ae, af, u, v, ag, ah, w, x, ai int32
	var y, z, aj, A, B, ak, al, am, an, ao, ap, aq, ar, bm, C, as int32
	var at, D, au, E, F, av, G, H, aw, I, J, ax, ay, K, az, L int32
	var bn, aA, bo, bp, bq, br, aB, N, bs, O, bt, bu, bv, bw, bx, aC int32
	var P, by, Q, bz, bA, bB, bC, bD, bE, bF, n, bG, bH, bI, bJ, bK int32
	var bL, bM, aD, bN, R, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, aE, b0, b1, b2, b3, b4, aF, b5, aG, S, b6, o, aH, p, T int32
	var U, aI, aJ, b7, b8, V, W, X, aK, b9, ca, Y, cb, cc, aL, aM int32
	i = 0
	Fn14317(m, l3)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	b = Fn14319(m, l3)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	c = Fn14319(m, l3)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	e = Fn14319(m, l3)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	f = Fn14319(m, l3)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	d = Fn14319(m, l3)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT | 4
	aU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aU | 4
	aV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aV | 4
	aW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aW | 4
	aX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aX | 4
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a0 = Fn14383(m, b, aZ, 23344248)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		g = i
		goto c
	}
	a2 = Fn14383(m, c, aY, 23344248)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		g = i
		goto c
	}
	a4 = Fn14413(m, f, b, c, l3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		g = i
		goto c
	}
	a6 = Fn14397(m, d, b, c, l3)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		g = i
		goto c
	}
	a8 = Fn14329(m, e, 0, f, d, l3)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	g = base.B2i32(a8 != 0)
c:
	if g == 0 {
		goto b
	}
	if l2 != 0 {
		goto i
	}
j:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aB == 0 {
		goto k
	}
	O = aB
l:
	bt = *(*int32)(unsafe.Add(a, uint32(O)+16))
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = bt | 4
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bw = Fn14329(m, 0, bu, bv, b, l3)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aC == 0 {
		goto m
	}
	Q = aC
n:
	bz = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = bz | 4
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bC = Fn14329(m, 0, bA, bB, c, l3)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn14339(m, bE)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	n = Fn14341(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = n
	if n == 0 {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bH | 4
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bL = Fn14396(m, bI, bJ, bK, l3)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		R = -1
		goto d
	}
	aD = 1
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = bN + aD
	aE = aD
o:
	Fn14346(m, b)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn14346(m, c)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn14346(m, e)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Fn14346(m, f)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Fn14346(m, d)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if l3 != 0 {
		goto p
	}
e:
	return aE
a:
	return 0
d:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn14339(m, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn14339(m, bQ)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn14339(m, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn14339(m, bU)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn14339(m, bW)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn14339(m, bY)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	aE = R
	goto o
b:
	R = -1
	goto d
i:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn14339(m, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Z = Fn14343(m, l2)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Z
	if Z == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn14337(m, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	j = Fn14341(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	if j == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bg | 4
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bi = Fn14396(m, bh, l2, e, l3)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		goto b
	}
	k = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r = q - 1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bk&4 != 0 {
		goto q
	}
	if q == 0 {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(bm+r<<2)))
	as = 0
	at = 16
	D = int32(uint32(C) >> (uint(at) % 32))
	if D != 0 {
		goto s
	}
	au = as
t:
	if D != 0 {
		goto u
	}
	E = C
v:
	F = int32(uint32(E) >> 8)
	if F != 0 {
		goto w
	}
	av = 0
x:
	if F != 0 {
		goto y
	}
	G = E
z:
	H = int32(uint32(G) >> 4)
	if H != 0 {
		goto A
	}
	aw = 0
B:
	if H != 0 {
		goto C
	}
	I = G
D:
	J = int32(uint32(I) >> 2)
	if J != 0 {
		goto E
	}
	ax = 0
F:
	if J != 0 {
		goto G
	}
	ay = I
H:
	K = r<<5 | base.B2i32(C != as) | au | av | aw | ax + base.B2i32(1 < uint32(ay))
f:
	if K <= l1>>1 {
		R = k
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if az == 0 {
		goto I
	}
	aA = az
J:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bq = Fn14413(m, aA, bo, bp, l3)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		goto b
	}
	goto j
q:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 0 < aa {
		goto K
	}
	aq = k
L:
	if q != 0 {
		goto M
	}
	ar = 0
N:
	K = ar
	goto f
K:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	s = bl
	l = r
	ab = k
	ac = aa
	ad = k
O:
	if l != 0 {
		goto P
	}
	t = -1
Q:
	ae = 0
	af = 16
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	v = int32(uint32(u) >> (uint(af) % 32))
	if v != 0 {
		goto R
	}
	ag = ae
S:
	ah = 0
	if v != 0 {
		goto T
	}
	w = u
U:
	x = int32(uint32(w) >> 8)
	if x != 0 {
		goto V
	}
	ai = ah
W:
	if x != 0 {
		goto X
	}
	y = w
Y:
	z = int32(uint32(y) >> 4)
	if z != 0 {
		goto Z
	}
	aj = 0
aa:
	if z != 0 {
		goto ab
	}
	A = y
ac:
	B = int32(uint32(A) >> 2)
	if B != 0 {
		goto ad
	}
	ak = 0
ae:
	if B != 0 {
		goto af
	}
	al = A
ag:
	if l != 0 {
		goto ah
	}
	am = ag | base.B2i32(u != ah) | ai | aj | ak + base.B2i32(1 < uint32(al))
ai:
	an = (t^-1)&32 + ab + am
	ao = 1
	ap = ac - ao
	if ap != 0 {
		s = s + 4
		l = l - ao
		ab = an
		ac = ap
		ad = t
		goto O
	}
	aq = an
	goto L
P:
	t = ad
	goto Q
R:
	ag = af
	goto S
T:
	w = v
	goto U
V:
	ai = 8
	goto W
X:
	y = x
	goto Y
Z:
	aj = 4
	goto aa
ab:
	A = z
	goto ac
ad:
	ak = 2
	goto ae
af:
	al = B
	goto ag
ah:
	am = ae
	goto ai
M:
	ar = aq
	goto N
r:
	K = 0
	goto f
s:
	au = at
	goto t
u:
	E = D
	goto v
w:
	av = 8
	goto x
y:
	G = F
	goto z
A:
	aw = 4
	goto B
C:
	I = H
	goto D
E:
	ax = 2
	goto F
G:
	ay = J
	goto H
I:
	L = Fn14340(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = L
	if L == 0 {
		goto b
	}
	aA = L
	goto J
k:
	N = Fn14341(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = N
	if N == 0 {
		goto b
	}
	O = N
	goto l
m:
	P = Fn14341(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = P
	if P == 0 {
		goto b
	}
	Q = P
	goto n
p:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if aF != 0 {
		goto aj
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	aG = b5 - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = aG
	S = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	o = *(*int32)(unsafe.Add(a, uint32(b6+aG<<2)))
	if uint32(S) <= uint32(o) {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	p = S - o
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = aH - p
	T = 1
	U = (aH - T) & 15
	if p&T == 0 {
		V = p
		W = U
		goto h
	}
	aI = 1
	aJ = p - aI
	if U != 0 {
		V = aJ
		W = U - aI
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = b8
	V = aJ
	W = 15
h:
	if S == o+T {
		goto g
	}
	X = W
	aK = V
ak:
	if X == 0 {
		goto al
	}
	Y = X - 1
am:
	if Y != 0 {
		goto an
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cc
	aL = 15
ao:
	aM = aK - 2
	if aM != 0 {
		X = aL
		aK = aM
		goto ak
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = o
	goto e
aj:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = aF - 1
	goto e
al:
	b9 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ca
	Y = 15
	goto am
an:
	aL = Y - 1
	goto ao
}
func Fn16762(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, X, d, Y, z, f, r, Z, aa, ab, g, v, ac, e, ad, ae int32
	var af, A, ag, s, h, ah, ai, B, aj, C, ak, al, D, am, E, F int32
	var t, an, ao, ap, aq, b, G, ar, H, i, w, u, as, at, au, j int32
	var I, av, J, x, aw, K, L, N, O, P, Q, ax, R, ay, az, aA int32
	var S, aB, aC, aD, T, c, aE, aF, aG, aH, aI, aJ, aK, k, l, n int32
	var o, aL, aM, U, aN, aO, aP, aQ, aR, aS, p, V, aT, W, aU, aV int32
	var aW, aX, y int32
	q = 0
	X = m.G0
	d = X - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	if l2 == q {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = Y
l:
	if z <= 0 {
		y = q
		goto g
	}
	f = q
m:
	r = 0
	if l2 == r {
		g = r
		goto d
	}
	if f < 0 {
		g = r
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Z <= f {
		g = r
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+f<<2)))
	g = ab
d:
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = Fn16792(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if e == 0 {
		goto n
	}
	s = 0
	h = d + 12
	if h == s {
		goto h
	}
	if e == 0 {
		goto h
	}
	if v != 0 {
		goto o
	}
h:
	Fn14959(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn14960(m, 8976449, 167, 9059720)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	B = 0
	Fn14961(m, 34, 107, B, B)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	p = 0
b:
	if p != 0 {
		goto p
	}
	Fn14084(m, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
q:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn14126(m, aV, 23560328)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	y = 0
g:
	m.G0 = d + 16
	return y
k:
	z = -1
	goto l
r:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = aX
	goto g
a:
	return 0
n:
	Fn14959(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn14960(m, 8976449, 125, 8962180)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	A = 0
	Fn14961(m, 34, 131, A, A)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto q
o:
	C = Fn27955(m, v)
	a = m.M
	if 65 <= C {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if E != 0 {
		b = E
		goto i
	}
	F = 524301
	t = Fn14131(m, 23560328)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if t == 0 {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	ap = Fn14032(m, ao, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		b = t
		goto i
	}
	k = s
	l = t
	n = F
	o = 182
c:
	Fn14959(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn14960(m, 8976449, o, 9059720)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	U = 0
	Fn14961(m, 34, n, U, U)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn14126(m, k, 23560248)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if aP != 0 {
		goto j
	}
	Fn14126(m, l, 23560328)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
j:
	p = 0
	goto b
s:
	Fn14959(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn14960(m, 8976449, 173, 9059720)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	D = 0
	Fn14961(m, 34, 132, D, D)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	p = 0
	goto b
u:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn14084(m, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	p = 1
	goto b
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if G == 0 {
		goto v
	}
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ar
w:
	if H <= 0 {
		goto e
	}
	i = s
x:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = 0
	if w == u {
		j = u
		goto f
	}
	if i < 0 {
		j = u
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if as <= i {
		j = u
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at+i<<2)))
	j = au
f:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	av = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = 256
	x = av & J
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x != aw&J {
		goto y
	}
	L = Fn14088(m, I, e)
	a = m.M
	if x != 0 {
		goto z
	}
	N = L
A:
	O = N
B:
	if O != 0 {
		goto C
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ay == 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn14960(m, 8976449, 188, 9059720)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	S = 0
	Fn14961(m, 34, 133, S, S)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if aC != 0 {
		goto j
	}
	Fn14126(m, b, 23560328)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	p = 0
	goto b
t:
	k = s
	l = 0
	n = F
	o = 178
	goto c
e:
	T = 524301
	c = Fn14131(m, 23560248)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if c == 0 {
		goto D
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = Fn14081(m, aF, v, C)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		k = c
		l = b
		n = T
		o = 200
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aJ = Fn16457(m, aI, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto u
	}
	k = c
	l = b
	n = 524303
	o = 204
	goto c
v:
	H = -1
	goto w
y:
	if x != 0 {
		goto E
	}
	K = 1
F:
	O = K
	goto B
E:
	K = -1
	goto F
z:
	N = 0 - L
	goto A
C:
	P = i + 1
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Q == 0 {
		goto G
	}
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = ax
H:
	if P < R {
		i = P
		goto x
	}
	goto e
G:
	R = -1
	goto H
D:
	k = 0
	l = b
	n = T
	o = 195
	goto c
p:
	V = f + 1
	if l2 == 0 {
		goto I
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l2)))
	W = aT
J:
	if W <= V {
		goto r
	}
	f = V
	goto m
I:
	W = -1
	goto J
}
func Fn16934(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, C, b, i, j, D, E, F, d, p, G, q, r, s, H, I int32
	var t, J, K, L, N, h, O, P, Q, R, S, T, k, U, u, V int32
	var W, X, v, w, x, Y, Z, aa, ab, l, c, ac, ad, ae, af, ag int32
	var ah, ai, aj, n, ak, al, am, y, an, z, ao, ap, aq, o, A, ar int32
	var as, at, f, g, au, av, aw, B int32
	_ = V
	e = 0
	C = m.G0
	b = C - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if i == e {
		d = e
		goto c
	}
	if j < 0 {
		d = e
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if D <= j {
		d = e
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E+j<<2)))
	d = F
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = 0
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = d
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+133)))
	if G&36 == p {
		goto h
	}
	B = 1
i:
	m.G0 = b + 32
	return B
h:
	q = e
j:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if r != 0 {
		goto k
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	O = *(*int32)(unsafe.Add(a, uint32(d)+28))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = Fn16939(m, l0, b+16, b+12, b+28, b+24, b+20, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto l
	}
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if v != 0 {
		x = v
		goto d
	}
	w = 0
	l = w
	c = w
e:
	if l == 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ae = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, l0, ac)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto o
	}
	if c == 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ah = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	n = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, l0, c, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	switch n {
	case 0:
		f = c
		g = n
		goto b
	default:
	case 2:
		z = n
		goto f
	}
p:
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	y = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, l0, al, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if y != 0 {
		z = y
		goto f
	}
	f = c
	g = 0
b:
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn16973(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn16973(m, f)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	B = g
	goto i
r:
	f = 0
	g = z
	goto b
k:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	H = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l0, b+8, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t != 0 {
		goto s
	}
t:
	l = H
	c = 0
	goto e
a:
	return 0
s:
	J = Fn16938(m, l0, b+28, b+24, t, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = J
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = N
	goto t
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = 1
	c = ab
	goto e
l:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	k = m.T0[T].(func(*base.Module, int32, int32) int32)(m, l0, O)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if k == 0 {
		goto u
	}
v:
	V = Fn16939(m, l0, b+16, b+12, b+28, b+24, b+20, k)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn16460(m, k, 221)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto m
u:
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if u != 0 {
		x = u
		goto d
	}
	goto v
w:
	if o != 32895 {
		q = o
		goto j
	}
	goto r
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 3
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	as = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	f = A
	g = as
	goto b
n:
	A = c
	goto g
o:
	f = c
	g = 0
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn16973(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn16973(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if q != o {
		goto w
	}
	A = e
	goto g
q:
	f = c
	g = 0
	goto b
}
func Fn17196(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, K, b, y, z, f, j, g, n, k, l, o, p, L, N, O int32
	var A, B, P, t, u, Q, R, S, q, c, r, s, h, i, C, D int32
	var T, U, V, W, v, X, E, F, Y, Z, aa, ab, ac, w, ad, ae int32
	var af, G, ag, H, ah, ai, aj, ak, I, J, al, am, x, an, d int32
	var ao, ap int64
	e = 0
	K = m.G0
	b = K - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l0 == e {
		d = e
		goto b
	}
	y = 1
	if l1 == 0 {
		d = y
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
		d = y
		goto b
	}
	f = l1
	j = 0
	g = z
	n = e
	k = e
	l = e
	o = e
	p = e
h:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch L - 107 {
	case 0:
		goto i
	default:
		q = j
		c = n
		r = k
		s = l
		h = o
		i = p
	case 8:
		goto j
	case 9:
		goto k
	}
c:
	C = f + 20
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D != 0 {
		f = C
		j = q
		g = D
		n = c
		k = r
		l = s
		o = h
		p = i
		goto h
	}
	if c == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if T == 5 {
		goto l
	}
m:
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14960(m, 8974729, 224, 8529121)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 57, 103, v, v)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = v
b:
	m.G0 = b + 16
	return d
e:
	Fn14959(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn14960(m, 8964196, u, 8610789)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn14961(m, 57, 252, 8908320, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = 0
	goto b
n:
	if l == 0 {
		q = j
		c = f
		r = k
		s = f
		h = o
		i = p
		goto c
	}
	u = 148
	goto e
f:
	q = j
	c = n
	r = k
	s = l
	h = o
	i = p
	goto c
k:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if A != 97 {
		goto o
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if B != 103 {
		goto p
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	t = 0 - P
g:
	if t == 0 {
		goto n
	}
	goto f
j:
	O = Fn27948(m, 8933177, g+1)
	a = m.M
	if O != 0 {
		goto f
	}
	if k == 0 {
		q = j
		c = n
		r = f
		s = l
		h = o
		i = f
		goto c
	}
	u = 137
	goto e
i:
	N = Fn27948(m, 8685434, g+1)
	a = m.M
	if N != 0 {
		goto f
	}
	if j == 0 {
		q = f
		c = n
		r = k
		s = l
		h = f
		i = p
		goto c
	}
	u = 126
	goto e
o:
	t = 97 - A
	goto g
p:
	t = 103 - B
	goto g
a:
	return 0
d:
	if i != 0 {
		goto q
	}
r:
	H = 1
	if h == 0 {
		d = H
		goto b
	}
	ah = Fn15912(m, h, b+8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto s
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aj == ak {
		d = H
		goto b
	}
	I = 250
	J = 105
t:
	Fn14959(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn14960(m, 8974729, I, 8529121)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 57, J, x, x)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	d = x
	goto b
u:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+408)))
	if E&1 != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+132)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(l0)+124)) = ap
	Y = E | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+408)) = uint8(Y)
	goto d
l:
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if U == 16 {
		goto u
	}
	goto m
q:
	Z = Fn15912(m, i, b+12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto v
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+408)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if af != 0 {
		goto w
	}
	G = 0
x:
	ag = ae&223 | G
	*(*uint8)(unsafe.Add(a, uint32(l0)+408)) = uint8(ag)
	goto r
v:
	Fn14959(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn14960(m, 8974729, 235, 8529121)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 57, 103, w, w)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = w
	goto b
w:
	G = 32
	goto x
s:
	I = 245
	J = 103
	goto t
}
func Fn17216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, aj, c, i, k, z, l, A, n, g, o, p, B, ak, C, al int32
	var q, D, am, b, an, d, e, E, ao, F, f, ap, G, aq, H, ar int32
	var I, as, J, at, K, au, L, av, N, aw, O, ax, P, ay, Q, az int32
	var R, aA, S, aB, T, aC, aD, aE, U, aF, aG, V, r, W, X, aH int32
	var aI, aJ, Y, Z, h, aa, ab, aK, aL, aM, aN, s int32
	var t, ac, u, ad, v, j, w, x, aO, aP, ae, aQ, aR, af, aS, aT int64
	var aU, aV, aW, aX, ag, aY, aZ, ah, a0, a1, ai, a2, a3, a4, a5, a6 int64
	var a7 int64
	y = 0
	aj = m.G0
	c = aj - 16
	m.G0 = c
	t = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	ac = t + 1
	u = t + base.I64_extend_i32_u(int32(uint32(l2)>>4))
	if uint64(ac) <= uint64(u) {
		goto d
	}
	Z = l1
e:
	h = l2 & 15
	if h != 0 {
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = u
	s = 1
b:
	m.G0 = c + 16
	return s
d:
	k = l1
	v = t
	w = ac
	i = k
	ad = v
	j = w
h:
	if ad&1 == 0 {
		r = 0
		goto c
	}
	z = 0
	l = -1
	x = j
i:
	A = 1
	n = z - A
	if x&2 == 0 {
		z = n
		l = l - A
		x = int64(uint64(x) >> 1)
		goto i
	}
	g = 0 - n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(g) <= uint32(o) {
		r = g
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(p) <= uint32(g) {
		goto j
	}
k:
	q = o << 4
	D = l + o
l:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	b = am + q
	an = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	d = 1
	e = b + 16
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	ao = E << (uint(d) % 32)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(ao)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	f = 7
	ap = F<<(uint(d)%32) | int32(uint32(E)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(ap)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	aq = G<<(uint(d)%32) | int32(uint32(F)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(aq)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	ar = H<<(uint(d)%32) | int32(uint32(G)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(ar)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	as = I<<(uint(d)%32) | int32(uint32(H)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(as)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	at = J<<(uint(d)%32) | int32(uint32(I)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(at)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	au = K<<(uint(d)%32) | int32(uint32(J)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(au)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	av = L<<(uint(d)%32) | int32(uint32(K)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(av)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	aw = N<<(uint(d)%32) | int32(uint32(L)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(aw)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	ax = O<<(uint(d)%32) | int32(uint32(N)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(ax)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	ay = P<<(uint(d)%32) | int32(uint32(O)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(ay)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	az = Q<<(uint(d)%32) | int32(uint32(P)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(az)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aA = R<<(uint(d)%32) | int32(uint32(Q)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(aA)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aB = S<<(uint(d)%32) | int32(uint32(R)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aB)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aC = T<<(uint(d)%32) | int32(uint32(S)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aC)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aE = aD<<(uint(d)%32) | int32(uint32(T)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aE)
	U = b + 31
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aG = aF ^ int32(uint32(an)>>7)&135
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aG)
	V = D + 1
	if V != 0 {
		q = q + 16
		D = V
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	r = g
c:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if W == 0 {
		goto m
	}
	X = W + r<<4
	aO = *(*int64)(unsafe.Add(a, uint32(X)))
	aP = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	ae = aO ^ aP
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = ae
	aQ = *(*int64)(unsafe.Add(a, uint32(X)+8))
	aR = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	af = aQ ^ aR
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = af
	aS = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aS ^ ae
	aT = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aT ^ af
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.T0[aI].(func(*base.Module, int32, int32, int32))(m, c, c, aH)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	aV = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = aU ^ aV
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	aX = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = aW ^ aX
	Y = i + 16
	ag = j + 1
	if uint64(ag) <= uint64(u) {
		k = Y
		v = j
		w = ag
		i = k
		ad = v
		j = w
		goto h
	}
	Z = Y
	goto e
j:
	B = p + (0-(n+p))&-4 + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = B
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	C = Fn15746(m, ak, B, 16, 8987899, 113)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if C == 0 {
		s = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = C
	goto k
a:
	return 0
m:
	s = y
	goto b
f:
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	ah = aY ^ aZ
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = ah
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	ai = a0 ^ a1
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = ai
	aa = h + c
	ab = 16 - h
	if ab != 0 {
		goto n
	}
o:
	if h != 0 {
		goto p
	}
q:
	aK = 128
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aK)
	a2 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = a2 ^ ah
	a3 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a3 ^ ai
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.T0[aM].(func(*base.Module, int32, int32, int32))(m, c, c, aL)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	a5 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = a4 ^ a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = a6 ^ a7
	goto g
n:
	base.MemoryFill(m, aa, int32(0), ab)
	goto o
p:
	base.MemoryCopy(m, c, Z, h)
	goto q
}
func Fn19132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var e, t, J, K, f, u int64
	var L, c, N, v, O, w, P, Q, R, S, g, T, h, U, V, W int32
	var x, X, Y, i, Z, aa, ab, j, ac, ad, ae, af, k, ag, ah, ai int32
	var aj, l, ak, al, am, an, n, ao, ap, o, y, aq, z, p, A, B int32
	var C, q, ar, as, at, au, D, E, d, av, aw, ax, ay, F, az, G int32
	var H, aA, aB, aC, aD, aE, r, aF, I, aG, b, aH, s int32
	_, _, _ = N, Q, U
	e = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	if e <= 0 {
		goto e
	}
	L = m.G0
	c = L - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	t = 1000000000
	N = Fn27713(m, 0, t, c+8)
	a = m.M
	J = *(*int64)(unsafe.Add(a, uint32(c)+8))
	K = base.I64_div_u_s(J, t)
	m.G0 = c + 16
	f = K
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v != 0 {
		goto g
	}
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	switch w - 1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		g = w
	}
k:
	if g != 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	h = 0
	U = Fn19133(m, l0, T, h, h, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	x = W
m:
	switch x {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
i:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(ad) < uint32(l3) {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(ah) < uint32(l2) {
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if uint32(al) < uint32(l6) {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ap != 42 {
		goto s
	}
	o = 0
t:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if y != 0 {
		goto u
	}
	p = o
v:
	if 0 < e {
		goto w
	}
	q = p
x:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ar != 0 {
		goto y
	}
	E = q
z:
	if E|l4 == 0 {
		goto A
	}
	d = 0
	av = Fn19135(m, l0, l4, d, d, l5, l6)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		G = 0
		H = d
		goto c
	}
	Fn14959(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn14960(m, 8983602, 691, 8789338)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	F = 0
	Fn14961(m, 57, 197, F, F)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	b = d
b:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aH == 0 {
		s = b
		goto d
	}
	s = b
d:
	return s
e:
	f = 0
	goto f
g:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if base.B2i32(O == 1) == 0 {
		s = 0
		goto d
	}
	goto h
j:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		S = *(*int32)(unsafe.Add(a, uint32(l0)+136))
		g = S
		goto k
	}
a:
	return 0
n:
	Fn14959(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn14960(m, 8983602, 652, 8789338)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 193, j, j)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	b = j
	goto b
o:
	Fn14959(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn14960(m, 8983602, 648, 8789338)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 192, i, i)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	b = i
	goto b
l:
	x = g
	goto m
p:
	Fn14959(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn14960(m, 8983602, 657, 8789338)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 57, 181, k, k)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	b = k
	goto b
q:
	Fn14959(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn14960(m, 8983602, 662, 8789338)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 57, 196, l, l)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	b = l
	goto b
r:
	Fn14959(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn14960(m, 8983602, 666, 8789338)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 57, 184, n, n)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	b = n
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 42
	o = 1
	goto t
u:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(y) <= uint32(aq) {
		goto B
	}
	z = o
C:
	p = z
	goto v
B:
	z = 1
	goto C
w:
	A = 1
	u = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	if e <= f-u {
		goto D
	}
	B = p
E:
	if f < u {
		goto F
	}
	C = B
G:
	q = C
	goto x
D:
	B = A
	goto E
F:
	C = A
	goto G
c:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, G, H)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto H
	}
	I = 1
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = aG + I
	b = I
	goto b
y:
	as = Fn19134(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if as != au {
		goto I
	}
	D = q
J:
	E = D
	goto z
I:
	D = 1
	goto J
A:
	G = l5
	H = l6
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 2
	Fn14959(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn14960(m, 8983602, 700, 8789338)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 57, 191, r, r)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	b = r
	goto b
}
func Fn19300(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, C, b, u, v, j, k, c, l, n, o, p, D, E, F, G int32
	var H, I, w, J, K, L, N, t, O, P, Q, q, e, f, g, h int32
	var x, y, R, S, s, z, T, U, V, W, X, Y, A, Z, aa, B int32
	var ab, ac, d int32
	var r int64
	i = 0
	C = m.G0
	b = C - 352
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = i
	if l0 == i {
		d = i
		goto a
	}
	u = 1
	if l1 == 0 {
		d = u
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v == 0 {
		d = u
		goto a
	}
	j = l1
	k = 0
	c = v
	l = i
	n = i
	o = i
	p = i
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch D - 100 {
	case 0:
		goto i
	default:
		q = k
		e = l
		f = n
		g = o
		h = p
	case 10:
		goto j
	case 12:
		goto k
	}
d:
	x = j + 20
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		j = x
		k = q
		c = y
		l = e
		n = f
		o = g
		p = h
		goto h
	}
	if e == 0 {
		goto f
	}
	R = Fn15912(m, e, l0+360)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	if R != 0 {
		goto f
	}
	d = 0
a:
	m.G0 = b + 352
	return d
b:
	q = k
	e = l
	f = n
	g = o
	h = p
	goto d
e:
	Fn14959(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	Fn14960(m, 8966085, t, 8612318)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn14961(m, 57, 252, 8908320, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	d = 0
	goto a
k:
	N = Fn27948(m, 8549525, c+1)
	a = m.M
	if N != 0 {
		goto b
	}
	if n == 0 {
		q = k
		e = l
		f = j
		g = o
		h = p
		goto d
	}
	t = 323
	goto e
j:
	L = Fn27948(m, 8808750, c+1)
	a = m.M
	if L != 0 {
		goto b
	}
	if l == 0 {
		q = k
		e = j
		f = n
		g = o
		h = p
		goto d
	}
	t = 312
	goto e
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if E != 105 {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if F != 103 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if G != 101 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if H != 115 {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if I != 116 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if w != 0 {
		goto l
	}
	if o == 0 {
		q = k
		e = l
		f = n
		g = j
		h = p
		goto d
	}
	t = 264
	goto e
l:
	if w != 45 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if J != 115 {
		goto b
	}
	K = Fn27948(m, 8774342, c+8)
	a = m.M
	if K != 0 {
		goto b
	}
	if k == 0 {
		q = j
		e = l
		f = n
		g = o
		h = j
		goto d
	}
	t = 254
	goto e
c:
	return 0
f:
	if g == 0 {
		goto m
	}
	s = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+336)) = uint16(s)
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = b + 288
	z = b + 16
	base.MemoryFill(m, z, s, int32(256))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	T = Fn15924(m, g, b+284, 50)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	if T == 0 {
		d = s
		goto a
	}
	if f != 0 {
		goto n
	}
o:
	X = Fn19318(m, l0, b+288, b+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	if X == 0 {
		d = s
		goto a
	}
m:
	if h == 0 {
		d = 1
		goto a
	}
	A = 0
	Z = Fn15912(m, h, b+348)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	if Z == 0 {
		d = A
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+348))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if ab&2 == 0 {
		goto p
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = B
	d = 1
	goto a
n:
	V = Fn15924(m, f, b+12, 256)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if V == 0 {
		d = s
		goto a
	}
	goto o
p:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if B != ac {
		d = A
		goto a
	}
	goto g
	goto g
}
func Fn20042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, p, q, L, j, N, O, r, s, t, P, Q, b, u, k, d int32
	var f, R, ai, v, w, g, e, l, aj, x, c, n, ak, S, y, z int32
	var A, T, U, V, i, B, W, al, am, X, h, Y, o, C, D, E int32
	var an, ao, F, Z, aa, G int32
	var ab, H, ac, I, ad, J, ae, af, ag, ah int64
	K = 0
	ab = 0
	p = 1
	if l3 == p {
		goto i
	}
	q = 3 - l3
	L = l2 & -2
	if L <= q {
		s = q
		t = K
		goto b
	}
	j = q
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0+j))))
	O = base.B2i32(N != 0)
	if N != 0 {
		s = j
		t = O
		goto b
	}
	r = j + 2
	if r < L {
		j = r
		goto j
	}
	s = r
	t = O
b:
	P = 1
	Q = s ^ P
	b = 2
	u = t
	k = l0 + l3&P
k:
	d = l0 + Q
	if uint32(d) <= uint32(k) {
		g = k
		e = p
		goto c
	}
	f = k
l:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[125]))))
	if ai&1 != 0 {
		goto m
	}
	switch R - 43 {
	case 0:
		goto n
	default:
		w = f
	case 2:
		goto o
	}
d:
	g = w
	e = p
c:
	if uint32(d) <= uint32(g) {
		c = g
		goto e
	}
	l = g
p:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aj != 48 {
		c = l
		goto e
	}
	x = l + b
	if uint32(x) < uint32(d) {
		l = x
		goto p
	}
	c = x
e:
	if uint32(d) <= uint32(c) {
		goto q
	}
	n = 0
	H = ab
r:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(n+c))))
	S = ak - 48
	if 9 < uint32(S) {
		z = n
		I = H
		A = u
		goto s
	}
	ac = base.I64_extend_i32_u(S) + H*10
	y = n + b
	if uint32(c+y) < uint32(d) {
		n = y
		H = ac
		goto r
	}
	z = y
	I = ac
	A = 1
s:
	if 0 <= I {
		T = A
		U = z
		J = I
		goto f
	}
	if e != 0 {
		goto t
	}
	ad = int64(-9223372036854775807 - 1)
u:
	V = A
	i = z
	af = ad
v:
	*(*int64)(unsafe.Add(a, uint32(l1))) = af
	if i != 0 {
		goto g
	}
	if g != c {
		goto g
	}
	h = -1
a:
	Y = b * 19
	if uint32(i) < uint32(Y) {
		G = h
		goto h
	}
	if uint32(Y) < uint32(i) {
		goto w
	}
	o = 0
	C = c
x:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[126]))))
	an = base.B2i32(D != E)
	if an == 0 {
		goto y
	}
z:
	if D != E {
		goto A
	}
	ao = int32(*(*int8)(unsafe.Add(a, uint32(c+b*18))))
	F = ao - 56
B:
	if F < 0 {
		G = h
		goto h
	}
	if e != 0 {
		goto C
	}
	ag = int64(-9223372036854775807 - 1)
D:
	*(*int64)(unsafe.Add(a, uint32(l1))) = ag
	if e != 0 {
		goto E
	}
	Z = h
F:
	if F != 0 {
		goto G
	}
	aa = Z
H:
	G = aa
h:
	return G
i:
	Q = l2
	b = 1
	u = K
	k = l0
	goto k
m:
	v = f + b
	if uint32(v) < uint32(d) {
		f = v
		goto l
	}
	w = v
	goto d
n:
	w = f + b
	goto d
o:
	g = f + b
	e = 0
	goto c
f:
	if e != 0 {
		goto I
	}
	ae = 0 - J
J:
	V = T
	i = U
	af = ae
	goto v
q:
	T = 1
	U = 0
	J = ab
	goto f
t:
	ad = 9223372036854775807
	goto u
I:
	ae = J
	goto J
g:
	if V != 0 {
		h = u
		goto a
	}
	B = i + c
K:
	W = 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[125]))))
	if am&W == 0 {
		h = W
		goto a
	}
	X = B + b
	if uint32(X) < uint32(d) {
		B = X
		goto K
	}
	h = 0
	goto a
w:
	if e != 0 {
		goto L
	}
	ah = int64(-9223372036854775807 - 1)
M:
	*(*int64)(unsafe.Add(a, uint32(l1))) = ah
	return 2
y:
	if uint32(o) < 17 {
		o = o + 1
		C = C + b
		goto x
	}
	goto z
A:
	F = (base.I32_extend8_s(D) - base.I32_extend8_s(E)) * 10
	goto B
C:
	ag = 9223372036854775807
	goto D
E:
	Z = 3
	goto F
G:
	aa = 2
	goto H
L:
	ah = 9223372036854775807
	goto M
}
func Fn20246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, y, l, z, A, B, C, D, n, f, E, F, G, H, I int32
	var c, J, K, L, g, N, O, P, o, j, Q, R, p, S, T, h int32
	var U, q, r, V, W, X, s, Y, Z, aa, t, u, ab, ac, ad, ae int32
	var af, v int32
	var w, ag, ah, d, ai, x int64
	var k, aj, ak, i float64
	_ = H
	e = l2
	w = 0
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if b&1 != 0 {
		goto a
	}
	switch l1 - 65 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	}
	O = int32(uint32(b)>>3)&2 | b
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(O)
	Fn20245(m, l0, 66, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	j = o & -1085
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(j)
	if e != 1 {
		goto k
	}
l:
	if o&2 == 0 {
		goto m
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if e == R {
		h = j
		goto e
	}
	p = Fn19998(m, l0, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if p != 0 {
		v = p
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	h = T
e:
	if h&25090 != 2 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if U != 1 {
		goto a
	}
	if h&4096 != 0 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ab <= u {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(ac+u))) = uint8(ad)
f:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	af = ae | 512
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(af)
a:
	v = 0
n:
	return v
j:
	if b&8 != 0 {
		goto p
	}
	if b&36 != 0 {
		goto q
	}
	if b&18 == 0 {
		goto r
	}
	ak = Fn19869(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	g = L
	i = ak
d:
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	N = g&62016 | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(N)
	goto a
i:
	if b&36 != 0 {
		goto s
	}
	if b&8 != 0 {
		goto t
	}
	if b&18 == 0 {
		c = b
		d = w
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if C == 0 {
		c = b
		d = w
		goto c
	}
	D = m.G0
	n = 16
	f = D - n
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	H = Fn20042(m, E, f+8, F, G)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, uint32(f)+8))
	m.G0 = f + n
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	c = I
	d = ah
c:
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	J = c&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(J)
	goto a
h:
	Fn20286(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto a
g:
	if b&16 != 0 {
		A = b & 62032
		*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(A)
		goto a
	}
	Fn20245(m, l0, 66, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if l&2 == 0 {
		goto a
	}
	z = l&62016 | 16
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(z)
	goto a
b:
	return 0
s:
	ag = *(*int64)(unsafe.Add(a, uint32(l0)))
	c = b
	d = ag
	goto c
t:
	k = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_lt(k, float64(-9.223372036854775e+18)) != 0 {
		goto u
	}
	if base.F64_gt(k, float64(9.223372036854775e+18)) != 0 {
		goto v
	}
	c = b
	d = base.I64_trunc_sat_f64_s(k)
	goto c
u:
	c = b
	d = int64(-9223372036854775807 - 1)
	goto c
v:
	c = b
	d = 9223372036854775807
	goto c
p:
	aj = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = b
	i = aj
	goto d
q:
	ai = *(*int64)(unsafe.Add(a, uint32(l0)))
	g = b
	i = base.F64_convert_i64_s(ai)
	goto d
r:
	g = b
	i = float64(0)
	goto d
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Q & -2
	goto l
m:
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(e)
	h = j
	goto e
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if q == 14029 {
		goto w
	}
	t = q
x:
	if t == 14030 {
		goto f
	}
	goto a
w:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r != 0 {
		goto y
	}
	x = 0
z:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint64(base.I64_extend_i32_s(s+1)) <= uint64(x) {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	t = aa
	goto x
y:
	V = *(*int32)(unsafe.Add(a, _consts[127]))
	W = m.T0[V].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	x = base.I64_extend_i32_s(W)
	goto z
A:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+s))) = uint8(Z)
	goto f
}
func Fn20300(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, K, x, L, y, N, f, O, u, P, Q, z, v, A, R int32
	var d, B, C, S, D, T, w, E, U, F, G, V, W, X, g, Y int32
	var k, p, Z, aa, c, ab, ac, h, ad, q, e, ae, af, ag, r, ah int32
	var ai, H, aj, ak, al, s, i, am, t, an, ao, ap, aq, ar, l, as int32
	var n int32
	var at, I, au, o, av, J, aw int64
	j = m.G0
	b = j + -64
	m.G0 = b
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+18)))
	x = l1 + K
	L = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if uint32(L) < uint32(x) {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	O = *(*int32)(unsafe.Add(a, uint32(f)+40))
	u = O - 4
	P = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+16)))
	z = u + P + (Q ^ -1)
	if uint32(u) <= uint32(z) {
		goto f
	}
g:
	n = 0
b:
	m.G0 = b - -64
	return n
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 80221
	*(*int32)(unsafe.Add(a, uint32(b))) = 8645452
	y = 11
	Fn19851(m, y, 9005116, b)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		n = y
		goto b
	}
a:
	return 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(x-4)))
	A = 8
	R = base.I32_div_u_s(z, u)
	d = int32(uint32((v^base.I32_rotr(v, int32(16)))&-16711936)>>(uint(A)%32)) ^ base.I32_rotr(v, A)
	B = R
h:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	if 2 <= uint32(d) {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80238
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8645452
	D = 11
	Fn19851(m, D, 9005116, j+-48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = D
	goto b
k:
	w = B - 1
	if w != 0 {
		goto l
	}
m:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(G)+228))
	W = *(*int32)(unsafe.Add(a, uint32(V)+52))
	X = *(*int32)(unsafe.Add(a, _consts[128]))
	g = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, W, d, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(G)+228))
	p = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if Z != 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aa
o:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = o
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 48
	ac = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if ad == 0 {
		c = h
		goto o
	}
	av = *(*int64)(unsafe.Add(a, uint32(k)+16))
	J = 1
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = av + J
	aw = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = aw + J
	if h == 0 {
		goto d
	}
	q = h
p:
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ae != d {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	r = e
s:
	ah = *(*int32)(unsafe.Add(a, uint32(r)+72))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	if ai != 1 {
		goto t
	}
	ak = Fn20264(m, f, r, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	s = ak
u:
	i = *(*int32)(unsafe.Add(a, uint32(r)+72))
	if i == 0 {
		l = s
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i)+28)))
	if am&32 != 0 {
		goto v
	}
	Fn19910(m, i)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	l = s
c:
	if l != 0 {
		n = l
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w != 0 {
		d = as
		B = w
		goto h
	}
	goto g
i:
	S = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if uint32(d) <= uint32(S) {
		goto k
	}
	goto j
d:
	aq = Fn20264(m, f, 0, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	l = aq
	goto c
l:
	E = Fn20214(m, f, d, j+-8, j+-4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if E != 0 {
		n = E
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F != 0 {
		r = F
		goto s
	}
	goto m
n:
	at = *(*int64)(unsafe.Add(a, uint32(k)+16))
	I = 1
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = at + I
	au = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = au + I
	q = p
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = f
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	ag = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ag
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 80258
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8645452
	H = 11
	Fn19851(m, H, 9005116, j+-32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	s = H
	goto u
v:
	t = *(*int32)(unsafe.Add(a, uint32(i)+20))
	an = *(*int32)(unsafe.Add(a, uint32(t)+144))
	*(*int32)(unsafe.Add(a, uint32(t)+144)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(t)+128))
	*(*int32)(unsafe.Add(a, uint32(t)+128)) = ao - 1
	l = s
	goto c
}
func Fn20402(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, s, t, b, u, v, d, w, j, k int64
	var x, y, z, i, c, A, B, C, D, E, F, G, H, I, l, n int32
	var J, K, L, e, o, p, N, O, P, Q, f, R, S, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, q, r, ae, af, ag, ah, ai, g int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	_, _, _, _, _ = V, X, af, an, ap
	h = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if uint64(s) <= uint64(h) {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(y+base.I32_wrap_i64(h)))) = uint8(z)
g:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if i == 0 {
		goto h
	}
	if i&1 != 0 {
		goto i
	}
	if i&6 != 2 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = r
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	af = Fn19921(m, ae, 9068794, -1, r, -1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ah != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = ai - 8
	k = *(*int64)(unsafe.Add(a, uint32(g)))
	if 2 <= uint64(k) {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, _consts[129]))
	if aj != 0 {
		goto k
	}
l:
	ar = *(*int32)(unsafe.Add(a, _consts[130]))
	m.T0[ar].(func(*base.Module, int32))(m, g)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
d:
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(at)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0 + 26
	return
f:
	Fn20404(m, l0, 0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto g
	}
a:
	return
h:
	t = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	b = t - 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if B&16 != 0 {
		goto m
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if D != 0 {
		goto n
	}
	if l1 == 0 {
		e = c
		d = b
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	if G != 0 {
		e = c
		d = b
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H == 0 {
		e = c
		d = b
		goto c
	}
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+36)) = uint8(I)
	*(*uint32)(unsafe.Add(a, uint32(l1)+20)) = uint32(b)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = l
	n = l - 8
	u = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(n))) = u + 1
	J = Fn20408(m, l2, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 7 {
		goto o
	}
	v = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = L
	d = v
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = o - 8
	w = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(p))) = w + 1
	Fn20004(m, e, o, d, 14030, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
m:
	Fn20407(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
n:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn20004(m, c, E, b, -1, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
o:
	Fn19997(m, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if P != 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = Q - 8
	j = *(*int64)(unsafe.Add(a, uint32(f)))
	if 2 <= uint64(j) {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, _consts[129]))
	if R != 0 {
		goto q
	}
r:
	Z = *(*int32)(unsafe.Add(a, _consts[130]))
	m.T0[Z].(func(*base.Module, int32))(m, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
e:
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0 + 26
	return
p:
	*(*int64)(unsafe.Add(a, uint32(f))) = j - 1
	goto e
q:
	S = *(*int32)(unsafe.Add(a, _consts[127]))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 25702016
	W = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = W - T
	X = 25702052
	Y = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, _consts[132])) = Y - 1
	goto r
i:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn19997(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(g))) = k - 1
	goto d
k:
	ak = *(*int32)(unsafe.Add(a, _consts[127]))
	al = m.T0[ak].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 25702016
	ao = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = ao - al
	ap = 25702052
	aq = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, _consts[132])) = aq - 1
	goto l
}
func Fn20684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, i, n, o, f, s, t, u, v, w, x, e, y, j int32
	var z, h, A, d, B, C, D, k, E, c, F, G, H, I, p, J int32
	var K int32
	var l, g, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad int64
	_, _ = w, J
	q = m.G0
	b = q - 96
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	if r != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l1+l2<<4+8)))
	if n != 0 {
		goto f
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if v != 0 {
		goto b
	}
	e = 0
d:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if y != 114 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j == 0 {
		goto h
	}
	z = Fn27955(m, j)
	a = m.M
	h = z & 1073741823
	if h == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn19876(m, A, base.I64_extend_i32_u(h+53))
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	C = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+34)) = uint16(C)
	D = 114
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(D)
	k = d + 52
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	if h != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(h+k))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8704
	c = d
c:
	F = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	L = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	G = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = G
	S = *(*int64)(unsafe.Add(a, uint32(l3)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c))) = X
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l3)+48)) = H
	Y = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ad
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+7)))
	if I&1 == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if p == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = l3
e:
	J = Fn20515(m, l0, 14106, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
m:
	w = Fn20461(m, b - -64, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = f
	goto d
f:
	o = 0
	f = Fn20498(m, i, n, o, o)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if t != 0 {
		goto n
	}
	if l4 <= 0 {
		e = f
		goto d
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 14134
	if f != 0 {
		goto m
	}
	e = 0
	goto d
a:
	return
n:
	if f == 0 {
		goto b
	}
	Fn19857(m, i, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
g:
	c = e
	goto c
h:
	c = e
	goto c
i:
	c = e
	goto c
j:
	c = e
	goto c
k:
	base.MemoryCopy(m, k, j, h)
	goto l
}
func Fn20735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var v, w, f, x, e, y, z, A, k, b, B, C, D, o, E, c int32
	var F, G, p, H, I, J, q, K, L, N, O, P, d, Q, R, r int32
	var S, T, U, s, t, u, V, l, W, X, Y, n, Z, aa, ab int32
	var g, h, i, j int64
	v = l4
	w = m.G0
	f = w - 16
	m.G0 = f
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	z = Fn20569(m, l2, f+12, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b = Fn19876(m, y, 52)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if z == 0 {
		goto d
	}
	if k < 0 {
		goto d
	}
	if b == 0 {
		goto b
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(C)
	D = 156
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(D)
	if k != 0 {
		goto f
	}
	o = 545261568
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	c = Fn19876(m, E, 52)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn19857(m, K, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	return
a:
	return
i:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn19857(m, aa, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
c:
	W = Fn20705(m, l0, l, 3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = Y + W*48
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = l3
	*(*uint8)(unsafe.Add(a, uint32(n)+15)) = uint8(v)
	Z = 64
	*(*uint16)(unsafe.Add(a, uint32(n)+12)) = uint16(Z)
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	Fn19917(m, e, 9242617, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = u
	goto c
d:
	if b == 0 {
		goto b
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	N = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(N)
	O = 176
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	d = Fn19876(m, P, 52)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = j
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R & 4194824
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r + 1
	S = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+34)) = uint16(S)
	T = 47
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(U)+132))
	if r < s {
		l = d
		goto c
	}
	t = s
	u = d
	goto e
f:
	o = 276826112
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G & 4194824
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p + 1
	H = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+34)) = uint16(H)
	I = 47
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(J)+132))
	if q <= p {
		t = q
		u = c
		goto e
	}
	l = c
	goto c
}
func Fn20741(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, h, z, A, B, C, i, j, D, c, E, k, l, F, G int32
	var H, I, d, J, e, f, n, K, o, L, N, O, g, P, p, q int32
	var Q, R, S, r, T, U, V, s, W, t, u, X, Y, Z, aa, v int32
	var ab, w, ac, ad, ae, af, ag, x, ah, ai, aj, ak int32
	_ = aj
	y = m.G0
	b = y - 176
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+64)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+172)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 4294967296000000100
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = B
	i = 48
	j = z + A*i + 8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b + i
	Fn19872(m, b+152, 9258731, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if E&1 != 0 {
		goto f
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c)+46)))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if uint32(J) <= uint32(d) {
		goto b
	}
	e = d
	f = d << 1
g:
	n = *(*int32)(unsafe.Add(a, uint32(c)+32))
	K = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(K+f))))
	switch o - 65534 {
	case 0:
		g = 9138445
		goto d
	case 1:
		goto h
	default:
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)+12))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N+base.I32_extend16_s(o)*12)))
	g = O
d:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c)+46)))
	if uint32(e) <= uint32(P) {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+168))
	q = p + 5
	Q = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if uint32(Q) <= uint32(q) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = q
	S = *(*int32)(unsafe.Add(a, uint32(b)+156))
	r = S + p
	T = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(T)
	U = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, uint32(r))) = U
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn19872(m, b+152, 9137635, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	s = e + 1
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if uint32(s) < uint32(W) {
		e = s
		f = f + 2
		goto g
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+168))
	u = t + 1
	X = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if uint32(X) <= uint32(u) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = u
	Z = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aa = 41
	*(*uint8)(unsafe.Add(a, uint32(Z+t))) = uint8(aa)
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if v == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+168))
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(v+ab))) = uint8(w)
	ac = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ac == w {
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+173)))
	if ad&4 != 0 {
		goto c
	}
	ae = Fn19879(m, b+152)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	x = ae
l:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+108))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	aj = Fn20477(m, h, 190, ah, ai, 0, x, -7)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		m.G0 = b + 176
		return
	}
a:
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(k)+32)))
	if 0 <= l {
		goto m
	}
	Fn19872(m, b+152, 9137685, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
m:
	F = *(*int32)(unsafe.Add(a, uint32(k)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F+l*12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	Fn19872(m, b+152, 9137635, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
h:
	g = 8889594
	goto d
i:
	Fn19867(m, b+152, 9294935, 5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto e
j:
	Fn19867(m, b+152, 9258561, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto k
c:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+156))
	x = ag
	goto l
}
func Fn21039(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, w, x, c, y int64
	var z, g, A, i, e, j, B, C, p, h, D, E, F, G, H, q int32
	var d, r, I, s, J, K, k, L, N, O, P, Q, R, S, T, U int32
	var V, W, b, X, Y, l, Z, t, aa, u, ab, ac, ad, ae, af, f int32
	var v, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var n float64
	_, _, _, _, _, _ = G, Q, S, ah, an, ap
	o = 0
	z = m.G0
	g = z - 16
	m.G0 = g
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(A)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if j&36 != 0 {
		goto f
	}
	if j&8 != 0 {
		goto g
	}
	if j&18 == 0 {
		c = o
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if B == 0 {
		c = o
		goto b
	}
	C = m.G0
	p = 16
	h = C - p
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	G = Fn20042(m, D, h+8, E, F)
	a = m.M
	x = *(*int64)(unsafe.Add(a, uint32(h)+8))
	m.G0 = h + p
	c = x
b:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	q = *(*int32)(unsafe.Add(a, uint32(H)+52))
	if q == 0 {
		goto c
	}
	d = q
h:
	y = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if c != y {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+24))
	switch I {
	case 0, 3:
		goto c
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = i
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32))(m, 23787220, d, l0, l1-1, l2+4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if k != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
l:
	m.G0 = g + 16
	return
f:
	w = *(*int64)(unsafe.Add(a, uint32(e)))
	c = w
	goto b
g:
	n = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(n, float64(-9.223372036854775e+18)) != 0 {
		goto m
	}
	if base.F64_gt(n, float64(9.223372036854775e+18)) != 0 {
		goto n
	}
	c = base.I64_trunc_sat_f64_s(n)
	goto b
m:
	c = int64(-9223372036854775807 - 1)
	goto b
n:
	c = 9223372036854775807
	goto b
c:
	*(*int64)(unsafe.Add(a, uint32(g))) = c
	W = m.G0
	b = W - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	X = Fn19861(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		f = 0
		goto e
	}
	l = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	Fn19866(m, b+8, 8886031, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(t+aa))) = uint8(u)
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ab == u {
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	if ac&4 != 0 {
		goto d
	}
	ad = Fn19879(m, b+8)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = ad
e:
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = Fn19921(m, ag, f, -1, v, -1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if f != 0 {
		goto o
	}
p:
	m.G0 = b + 112
	goto l
i:
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if r != 0 {
		d = r
		goto h
	}
	goto c
a:
	return
j:
	L = *(*int32)(unsafe.Add(a, _consts[129]))
	if L != 0 {
		goto q
	}
r:
	U = *(*int32)(unsafe.Add(a, _consts[130]))
	m.T0[U].(func(*base.Module, int32))(m, k)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto k
q:
	N = *(*int32)(unsafe.Add(a, _consts[127]))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 25702016
	R = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = R - O
	S = 25702052
	T = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, _consts[132])) = T - 1
	goto r
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = af
	goto e
o:
	aj = *(*int32)(unsafe.Add(a, _consts[129]))
	if aj != 0 {
		goto s
	}
t:
	ar = *(*int32)(unsafe.Add(a, _consts[130]))
	m.T0[ar].(func(*base.Module, int32))(m, f)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto p
s:
	ak = *(*int32)(unsafe.Add(a, _consts[127]))
	al = m.T0[ak].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 25702016
	ao = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = ao - al
	ap = 25702052
	aq = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, _consts[132])) = aq - 1
	goto t
}
func Fn21124(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, e, A, B, f, C, D, E, h, F, G, l, n, i, j, o int32
	var H, I, J, p, K, k, q, L, N, O, r, P, s, Q, R, b int32
	var S, T, U, V, t, u, W, v, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, w, x, aj, ak, g, al, am, an int32
	var c, d, ao, y int64
	_, _ = ab, ad
	z = m.G0
	e = z - 16
	m.G0 = e
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+120))
	base.MemoryFill(m, l1, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l2
	f = B + 20
	C = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if C != 0 {
		goto c
	}
	D = Fn19861(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
c:
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = i
	*(*uint8)(unsafe.Add(a, uint32(l1)+58)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(f) <= uint32(j) {
		goto d
	}
	if j != 0 {
		goto j
	}
	o = 64
k:
	c = base.I64_extend_i32_s(o)
l:
	if uint64(c) < uint64(base.I64_extend_i32_u(f)) {
		c = c << 1
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = Fn19861(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto e
	}
	p = Fn19865(m, H, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if p == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = p
	*(*uint32)(unsafe.Add(a, uint32(l1)+32)) = uint32(c)
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(f) <= uint32(k) {
		goto f
	}
	if k != 0 {
		goto m
	}
	q = 64
n:
	d = base.I64_extend_i32_s(q)
o:
	if uint64(d) < uint64(base.I64_extend_i32_u(f)) {
		d = d << 1
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = Fn19861(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto g
	}
	r = Fn19865(m, L, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = r
	*(*uint32)(unsafe.Add(a, uint32(l1)+20)) = uint32(d)
f:
	s = l0 - -64
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if Q == 0 {
		goto p
	}
q:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ah != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(ai))) = w
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 4
	y = int64(*(*int32)(unsafe.Add(a, uint32(l1))))
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	aj = Fn20025(m, x, w)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(x)+100))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if al&144 != 0 {
		goto r
	}
	an = 4
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(an)
	*(*int64)(unsafe.Add(a, uint32(g))) = y
b:
	m.G0 = e + 16
	return
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	l = G << 5
	n = 32 - l
	if n != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = h
	goto c
a:
	return
h:
	h = Fn19865(m, 0, 32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if h != 0 {
		goto s
	}
	goto i
t:
	base.MemoryFill(m, h+l, int32(0), n)
	goto u
j:
	o = j
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	goto d
m:
	q = k
	goto n
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	goto f
p:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = ao
	b = Fn19881(m, 9246680, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if T == 0 {
		goto v
	}
	if b == 0 {
		goto b
	}
w:
	X = *(*int32)(unsafe.Add(a, _consts[129]))
	if X != 0 {
		goto x
	}
y:
	af = *(*int32)(unsafe.Add(a, _consts[130]))
	m.T0[af].(func(*base.Module, int32))(m, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto q
v:
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	t = 0
	u = Fn19904(m, V, b, -1, 133, t, s, t)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if u == 1 {
		goto z
	}
	v = u
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = v
	goto w
z:
	v = 11
	goto A
x:
	Y = *(*int32)(unsafe.Add(a, _consts[127]))
	Z = m.T0[Y].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = 25702016
	ac = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = ac - Z
	ad = 25702052
	ae = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, _consts[132])) = ae - 1
	goto y
r:
	Fn19920(m, g, y)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21372(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, d, b, i, c, j, x, y, k, z, A, l, f, e, B, C int32
	var n, D, E, o, p, F, q, G, H, r, s, I, J, K, t, u int32
	var L, N, O, g, h, P, v, Q, R, S, T, U, V int32
	w = m.G0
	d = w - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	if i&5 == 1 {
		goto g
	}
h:
	m.G0 = d + 16
	return
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2067)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2066)))
	if j&x == 0 {
		goto b
	}
	switch j - 1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	case 3:
		goto k
	}
b:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2065)))
	if c == 32 {
		goto c
	}
	if f&4 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+113)))
	if B&2 != 0 {
		goto l
	}
	n = 4
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+113)))
	E = D | 2
	*(*uint8)(unsafe.Add(a, uint32(e)+113)) = uint8(E)
	o = n
m:
	if o != 0 {
		goto c
	}
	p = 8526504
n:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 32
	F = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(F)
	q = 9185628
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	H = G & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(H)
	g = p
	h = q
d:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if P&8 == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if v != 0 {
		goto o
	}
p:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if S <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	Fn21452(m, l1, l0, 8566781, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto q
	}
a:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	V = U | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+113)) = uint8(V)
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	u = 9200380
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	O = N & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(O)
	g = t
	h = u
	goto d
r:
	if c == 16 {
		goto a
	}
	if f&1 == 0 {
		goto a
	}
	t = 8526504
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 16
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	s = 9189308
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	K = J & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(K)
	g = r
	h = s
	goto d
c:
	switch c - 8 {
	case 0, 8:
		goto a
	default:
	}
	if f&2 == 0 {
		goto r
	}
	r = 8526504
	goto f
i:
	if (c-8)&-9 == 0 {
		goto b
	}
	t = 8669580
	goto e
j:
	if c == 16 {
		goto b
	}
	r = 8669580
	goto f
k:
	if i&2 != 0 {
		goto s
	}
	k = 4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	A = z | 2
	*(*uint8)(unsafe.Add(a, uint32(b)+113)) = uint8(A)
	l = k
t:
	if c == 32 {
		goto b
	}
	if l != 0 {
		goto b
	}
	p = 8669580
	goto n
s:
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = y
	goto t
l:
	C = *(*int32)(unsafe.Add(a, uint32(e)+28))
	o = C
	goto m
o:
	Q = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if Q <= 0 {
		goto a
	}
	goto p
q:
	return
}
func Fn21668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, c, b, Q, i, q, r, s, R, t, u, v, w, S, T, x int32
	var U, V, W, y, z, A, B, X, j, C, D, E, k, Y, Z, F int32
	var aa, ab, ac, G, H, ad, l, n, I, e, o, ae, J, K, L, N int32
	var af, ag, ah, ai, aj, O, p, f, ak, al, am, an, ao, P, g, ap int32
	var aq, ar, d int32
	var as int64
	h = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if Q == h {
		d = h
		goto a
	}
	if l4 == l5 {
		d = h
		goto a
	}
	i = 1
	q = l5 & i
	r = l4 & i
	if r != 0 {
		goto i
	}
	if q == 0 {
		goto g
	}
	s = i
j:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = R + s
g:
	t = 2
	u = l5 & t
	v = l4 & t
	if v != 0 {
		goto k
	}
	if u == 0 {
		goto h
	}
	w = 1
l:
	S = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = w + S
h:
	if l1 == 0 {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if T&8 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if x != 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, _consts[135]))
	if W <= 0 {
		goto b
	}
n:
	as = *(*int64)(unsafe.Add(a, uint32(l2)+60))
	*(*int64)(unsafe.Add(a, uint32(c+-28))) = as
	if l5&2 != 0 {
		goto o
	}
	y = 9355702
p:
	*(*int32)(unsafe.Add(a, uint32(c+-32))) = y
	if r != 0 {
		goto q
	}
	z = 9355702
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if v != 0 {
		goto s
	}
	A = 9355702
t:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	if l5&1 != 0 {
		goto u
	}
	B = 9355702
v:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	Fn21455(m, l1, 9227750, c+-48)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
b:
	j = 0
	C = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	if D != 0 {
		goto w
	}
	E = j
x:
	k = base.B2i32(C != j) | E
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	if k == Y {
		d = j
		goto a
	}
	if l1 == 0 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if Z&8 == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if F != 0 {
		goto y
	}
	ac = *(*int32)(unsafe.Add(a, _consts[135]))
	if ac <= 0 {
		goto c
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	if D != 0 {
		goto A
	}
	G = 9355702
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	if C != 0 {
		goto C
	}
	H = 9355702
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	Fn21455(m, l1, 9231888, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
c:
	l = c + -8
	n = 0
	I = 16408
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(n)
	if l0 == n {
		goto e
	}
	if l0 == 0 {
		goto e
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+84)))
	if e == 0 {
		goto E
	}
	o = e << 1
F:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(o+(l0+84)))))
	if I == ae {
		goto e
	}
	J = o - 2
	if J != 0 {
		o = J
		goto F
	}
	if 14 < uint32(e) {
		goto e
	}
	K = e
G:
	L = 1
	*(*uint16)(unsafe.Add(a, uint32(l0+K<<(uint(L)%32))+86)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(l))) = l0
	N = e + L
	*(*uint16)(unsafe.Add(a, uint32(l0)+84)) = uint16(N)
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(N)
e:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l3, k, af, ag)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	O = c + -8
	p = int32(*(*uint16)(unsafe.Add(a, uint32(O)+4)))
	if p == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	if f == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if ak != 764702 {
		goto f
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(f)+84)))
	if uint32(al) < uint32(p) {
		goto f
	}
	am = p - 1
	*(*uint16)(unsafe.Add(a, uint32(f)+84)) = uint16(am)
f:
	if ai == -1 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l3
	if l3 == -1 {
		goto I
	}
	P = 0
	g = Fn21484(m, l0+256, c+-8, 4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto d
	}
	if g == 0 {
		d = P
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = k
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+68)))
	ar = aq | 1
	*(*uint8)(unsafe.Add(a, uint32(g)+68)) = uint8(ar)
	d = P
a:
	m.G0 = b - -64
	return d
i:
	if q == 0 {
		s = -1
		goto j
	}
	goto g
k:
	if u != 0 {
		goto h
	}
	w = -1
	goto l
m:
	U = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if U <= 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[135]))
	if 0 < V {
		goto n
	}
	goto b
o:
	y = 9018713
	goto p
q:
	z = 9073400
	goto r
s:
	A = 9018713
	goto t
u:
	B = 9073400
	goto v
d:
	return 0
w:
	E = 2
	goto x
y:
	aa = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if aa <= 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[135]))
	if 0 < ab {
		goto z
	}
	goto c
A:
	G = 9018713
	goto B
C:
	H = 9073400
	goto D
E:
	K = n
	goto G
H:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+488)))
	ao = an | 16
	*(*uint16)(unsafe.Add(a, uint32(l0)+488)) = uint16(ao)
	d = 11
	goto a
I:
	d = 0
	goto a
}
func Fn22211(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, b, p, N, q, O, P, Q, r, s, t, u, R, S, T, U int32
	var v, w, V, x, W, X, c, Y, Z, y, z, j, A, k, B, aa int32
	var ab, l, ac, ad, ae, C, n, D, af, E, ag, F, ah, ai, aj, G int32
	var ak, al, H, I, J, am, o, an, ao, ap, aq, K, ar, e, f, g int32
	var h, i, as, at, d int32
	var au int64
	_, _ = O, R
	L = m.G0
	b = L - 16
	m.G0 = b
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if p == 3 {
		goto j
	}
	r = 2
	if p&r != 0 {
		goto k
	}
	s = r
l:
	t = s
m:
	if t != l2 {
		goto n
	}
	Fn22187(m, l0, b+10, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if l2 == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	w = 768
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if V&32 != 0 {
		goto o
	}
	x = base.B2i32(v&2048 == 0)
p:
	if x == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	X = Fn13275(m, W, b+10, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = X
e:
	c = 0
	Y = Fn22194(m, l0, c, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		d = c
		goto b
	}
	y = b + 6
	z = b + 2
	j = b + 8
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if A == 3 {
		goto q
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if A&2 == 0 {
		goto r
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if 9 <= uint32(n) {
		goto s
	}
	if F&255 != 0 {
		goto f
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if aj != 0 {
		goto f
	}
	G = 0
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	if ak == G {
		H = c
		I = G
		goto g
	}
f:
	Fn22175(m, l0, 8593507)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = c
b:
	m.G0 = b + 16
	return d
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+216)))
	if N&2 != 0 {
		t = 1
		goto m
	}
	q = 0
	O = Fn22194(m, l0, l2, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn22175(m, l0, 8874738)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		d = q
		goto b
	}
a:
	return 0
k:
	s = 6
	goto l
n:
	u = 0
	R = Fn22194(m, l0, l2, u)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn22175(m, l0, 8891348)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = u
	goto b
o:
	x = base.B2i32(v&w != w)
	goto p
c:
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(i)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(g)
	if l0 == 0 {
		goto d
	}
	if l1 == 0 {
		goto d
	}
	if b == 0 {
		goto d
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+138)) = uint16(as)
	au = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1)+130)) = au
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = at | 32
d:
	d = 3
	goto b
q:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(k)
	if l1 == 0 {
		goto h
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+20)))
	if B == 0 {
		goto h
	}
	if uint32(B) <= uint32(k) {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	l = ab + k*3
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	f = y
	g = ae
	h = j
	i = 0
	goto c
h:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	f = z
	g = c
	h = j
	i = C
	goto c
t:
	Fn22175(m, l0, 8418631)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	d = c
	goto b
i:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ar)
	e = K&255 | D<<8
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(e)
	f = b + 4
	g = e
	h = z
	i = e
	goto c
r:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if 9 <= uint32(n) {
		goto u
	}
	if D&255 == 0 {
		goto v
	}
w:
	Fn22175(m, l0, 8713484)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = c
	goto b
u:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	K = af
	goto i
v:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if int32(uint32(E)>>(uint(n)%32)) == 0 {
		K = E
		goto i
	}
	goto w
g:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(J)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	o = 8
	an = am | F<<(uint(o)%32)
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(an)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	ap = ao | I<<(uint(o)%32)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	f = y
	g = aq | H<<(uint(o)%32)
	h = j
	i = J
	goto c
s:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	H = ah
	I = ai
	goto g
}
func Fn22919(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, B, i, C, c, D, E, F, G, H, I, J, K, j, k int32
	var l, n, o, p, q, L, N, O, e, f, r, P, s, Q, g, t int32
	var R, S, T, u, U, V, W, X, v, Y, Z, aa, ab, w, ac, ad int32
	var ae, af, ag, x, ah, y, ai, z, d, aj, h, ak, al int32
	A = m.G0
	b = A - 48
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < B {
		goto a
	}
	i = l1 + -2440588
	*(*int32)(unsafe.Add(a, uint32(b+44))) = i
	if 1^base.B2i32(i < l1) != 0 {
		goto e
	}
	C = int32(*(*int8)(unsafe.Add(a, uint32(l0)+156)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+232))
	m.T0[E].(func(*base.Module, int32, int32, int32))(m, b+32, l0, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < G {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn22910(m, b+16, b+32, c, H, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < J {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+232)) = uint8(K)
	j = c + -1
	*(*int32)(unsafe.Add(a, uint32(b+12))) = j
	if 1^base.B2i32(j < c) == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
a:
	m.G0 = b + 48
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
b:
	return
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if base.B2i32(C <= 5)&base.B2i32(10 < l) != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = n + 1
	*(*int32)(unsafe.Add(a, uint32(b+12))) = o
	if 0^base.B2i32(o < n) == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
f:
	k = c + 2636
	*(*int32)(unsafe.Add(a, uint32(b+8))) = k
	if 0^base.B2i32(k < c) == 0 {
		goto h
	}
	goto g
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(b)+44))
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = O - 1
	f = 60
	r = b + 4
	if 0 <= e {
		goto k
	}
	s = 1
	Q = base.I32_div_s(e+s, f)
	g = Q - s
l:
	if r != 0 {
		goto m
	}
n:
	t = Fn22909(m, b+32, c, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < S {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if T < t {
		goto o
	}
	v = t
p:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y + 1
	Z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+152))
	w = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, l0, 19, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ad < w {
		goto q
	}
r:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+152))
	x = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, l0, 19, 3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if y <= x {
		z = y
		goto d
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if int32(uint32(ai)>>4)&1 != 0 {
		z = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = p + 1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = q
	if 0^base.B2i32(q < p) == 0 {
		goto c
	}
	goto j
k:
	P = base.I32_div_s(e, f)
	g = P
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(r))) = e - f*g
	goto n
o:
	u = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if 1^base.B2i32(u < c) != 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = Fn22909(m, b+32, U, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < X {
		goto a
	}
	v = V
	goto p
s:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
q:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if int32(uint32(ae)>>4)&1 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
d:
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+102)) = uint8(d)
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = aj
	h = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+122)) = uint16(h)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ak
	*(*uint8)(unsafe.Add(a, uint32(l0)+119)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g + d
	*(*uint16)(unsafe.Add(a, uint32(l0)+100)) = uint16(h)
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = N - L + d
	*(*uint16)(unsafe.Add(a, uint32(l0)+105)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Z - v + d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l - d
	goto a
}
func Fn24544(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, B, g, j, C, v, D, E, l, F, b, i, G, w, p, H int32
	var I, x, J, d, e, K, q, L, y, h, N, O, P, Q, r, R int32
	var S, T, U, z, V, W, X, s, Y, Z, aa, ab, ac, ad, ae, af int32
	var A, t, ag, ah, ai, aj, ak, c, al, am, n, an, ao, ap, aq, ar int32
	var k int32
	var o, u int64
	_, _, _, _ = S, Y, aa, ac
	f = 0
	B = m.G0
	g = B - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = *(*int32)(unsafe.Add(a, uint32(j)+156))
	if C == 2 {
		goto c
	}
	v = j + 156
	D = Fn26496(m, v)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+16))
	F = m.G0
	b = F - 672
	m.G0 = b
	i = g + 12
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < G {
		t = f
		goto d
	}
	w = 15599
	p = Fn26366(m, 15598, w, w, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < I {
		t = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = 23927108
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 660
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(J)
	d = b + 28
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = o
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 24307056
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307000
	e = b + 180
	u = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = u
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(K)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 232
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 24307056
	*(*int32)(unsafe.Add(a, uint32(e))) = 24307000
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = q
	L = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+336)) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 24307284
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if y <= q {
		goto g
	}
h:
	Y = Fn26647(m, b+332)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn26540(m, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn26540(m, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if ae <= 0 {
		goto i
	}
	Fn26371(m, p)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	A = f
j:
	t = A
d:
	m.G0 = b + 672
	*(*int32)(unsafe.Add(a, uint32(j)+152)) = t
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = ag
	Fn26497(m, v)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ai <= 0 {
		goto e
	}
	k = f
b:
	m.G0 = g + 16
	return k
e:
	c = Fn25405(m, 88)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if c == 0 {
		k = f
		goto b
	}
	am = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(am)
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(c))) = 23927040
	Fn24200(m, c, l1, g+12)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ao <= 0 {
		goto k
	}
	ap = Fn24195(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn24872(m, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	k = f
	goto b
c:
	aj = *(*int32)(unsafe.Add(a, uint32(j)+160))
	if 0 < aj {
		k = f
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 0 < ak {
		k = f
		goto b
	}
	goto e
a:
	return 0
g:
	h = b + 8
	*(*int32)(unsafe.Add(a, uint32(h)+640)) = y
	N = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if N != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn26974(m, P, 0, 16581, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+640))
	R = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if R == 0 {
		s = r
		goto f
	}
	if 0 < r {
		s = r
		goto f
	}
	S = Fn26581(m, b+28)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(U)
	z = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn26974(m, V, 0, 16581, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)+640))
	s = X
f:
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	goto h
l:
	O = 255
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(O)
	goto m
i:
	A = p
	goto j
k:
	k = c
	goto b
}
func Fn25070(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, Q, g, d, l, R, S, T, i, f, t, u, U, v, w, V int32
	var x, W, y, z, X, Y, A, Z, aa, B, ab, n, C, ac, ad, D int32
	var ae, E, af, ag, b, F, ah, G, o, ai, H, p, aj, I, J, K int32
	var ak, q, al, L, am, N, e, r, s, c, an, h, ao, ap, aq, ar int32
	var O, as, at, au, P, av, aw, j, ax int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if k == Q {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = k + 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(g+k))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	l = base.I32_extend8_s(d)
	if 0 <= l {
		goto f
	}
	i = l0 + 380
	f = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if l&-16 == -32 {
		goto g
	}
	if 29 < uint32((l+62)&255) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if B == f {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(B+g))))
	n = (ab ^ -128) & 255
	if 63 < uint32(n) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	D = 1
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad+d<<(uint(D)%32))+3776)))
	E = 2
	af = *(*int32)(unsafe.Add(a, uint32(ac+ae<<(uint(E)%32)+n<<(uint(E)%32))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d<<6&1984 | n
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = ag + D
	return af
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	return 192
f:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	T = *(*int32)(unsafe.Add(a, uint32(S+d<<2)))
	return T
b:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if 244 < d {
		e = b
		goto a
	}
	if f == b {
		e = b
		goto a
	}
	if 240 <= d {
		goto h
	}
	if 224 <= d {
		goto i
	}
	if d < 194 {
		e = b
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g+b))))
	N = (am ^ -128) & 255
	if 63 < uint32(N) {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b + 1
	c = d<<6 + N - 12288
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(c) <= 55295 {
		goto k
	}
	if uint32(c) <= 65535 {
		goto l
	}
	if 1114111 < uint32(c) {
		j = 128
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if at <= c {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(P+int32(uint32(c)>>10)&4194302)+uint32(_consts[136]))))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(P+int32(uint32(c)>>4)&126+av<<1))))
	j = c&31 + aw<<2
c:
	ax = *(*int32)(unsafe.Add(a, uint32(ao+j<<2)))
	return ax
g:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.B2i32(f <= t+1)&base.B2i32(0 <= f) != 0 {
		goto b
	}
	u = d & 15
	U = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[137]))))
	v = t + g
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if int32(uint32(U)>>(uint(int32(uint32(w)>>5))%32))&1 == 0 {
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	x = (V ^ -128) & 255
	if 63 < uint32(x) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w<<6&4032 | u<<12 | x
	W = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	y = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = W + y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(z)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y+A>>5<<1))))
	aa = *(*int32)(unsafe.Add(a, uint32(X+Z<<4+A&31<<(uint(y)%32))))
	return aa
d:
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	c = r
	goto j
n:
	r = 65533
	s = e
	goto d
a:
	goto n
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g+b))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>4))+uint32(_consts[138]))))
	G = d & 7
	if int32(uint32(ah)>>(uint(G)%32))&1 == 0 {
		e = b
		goto a
	}
	o = b + 1
	if f == o {
		goto o
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g+o))))
	H = ai ^ 128
	if 63 < uint32(H) {
		e = o
		goto a
	}
	p = b + 2
	if f == p {
		e = f
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(p+g))))
	I = (aj ^ -128) & 255
	if 63 < uint32(I) {
		e = p
		goto a
	}
	r = H<<6 | I | (F<<12&258048 | G<<18)
	s = b + 3
	goto d
o:
	e = f
	goto a
i:
	J = d & 15
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g+b))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[137]))))
	if int32(uint32(ak)>>(uint(int32(uint32(K)>>5))%32))&1 == 0 {
		e = b
		goto a
	}
	q = b + 1
	if q == f {
		e = f
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q+g))))
	L = (al ^ -128) & 255
	if 63 < uint32(L) {
		e = q
		goto a
	}
	r = K<<6&4032 | J<<12 | L
	s = b + 2
	goto d
k:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap+int32(uint32(c)>>4)&268435454))))
	j = c&31 + aq<<2
	goto c
l:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(c) < 56320 {
		goto p
	}
	O = 0
q:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar+O+int32(uint32(c)>>4)&268435454))))
	j = c&31 + as<<2
	goto c
p:
	O = 640
	goto q
m:
	au = *(*int32)(unsafe.Add(a, uint32(h)+36))
	j = au
	goto c
}
func Fn25133(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, K, b, v, L, N, O, g, w, P, Q, d, R, x, y, S int32
	var z, c, A, h, i, j, k, e, l, T, U, V, W, f, n, B int32
	var C, X, D, Y, o, Z, p, aa, ab, ac, ad, ae, af, ag, ah, q int32
	var ai, aj, ak, al, am, an, ao, ap, E, F, r, s, t, aq, G, H int32
	var ar, I, J, as, at, au, av int32
	_, _, _, _, _ = af, ai, al, ao, au
	u = 0
	K = m.G0
	b = K - 144
	m.G0 = b
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if v&1 != 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = base.I32_extend16_s(v)
	if g < 0 {
		goto h
	}
	w = g >> 5
i:
	if w == 0 {
		goto b
	}
	P = g & 30
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(P)
b:
	Q = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 24307284
	d = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if R == 0 {
		goto j
	}
	if 0 <= d {
		goto k
	}
	x = d
l:
	y = 1
	Fn26966(m, l1, 64, y, l2, b+76)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	z = x + 1
	if z != 0 {
		x = z
		goto l
	}
	c = y
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if h < 0 {
		goto m
	}
	i = h >> 5
n:
	if 0 < i {
		goto o
	}
	t = i
p:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if aq == 0 {
		goto d
	}
	if c <= t {
		goto d
	}
	G = c - t
	if 0 < G {
		goto q
	}
e:
	Fn26966(m, l1, 124, 1, l2, b+76)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
d:
	Fn26966(m, l1, -1, 1, l2, b+76)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn26647(m, b+76)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.G0 = b + 144
	return l1
g:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if L&1 != 0 {
		goto r
	}
s:
	goto b
r:
	N = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(N)
	goto s
h:
	w = O
	goto i
j:
	c = d
	goto c
k:
	c = d
	goto c
a:
	return 0
m:
	i = A
	goto n
o:
	j = h
	k = A
	e = u
	l = u
t:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if T == 0 {
		f = j
		n = k
		goto f
	}
	if c != e {
		f = j
		n = k
		goto f
	}
	Fn26966(m, l1, 124, 1, l2, b+76)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	f = W
	n = V
f:
	B = base.I32_extend16_s(f)
	if B < 0 {
		goto u
	}
	C = B >> 5
v:
	if uint32(e) < uint32(C) {
		goto w
	}
	o = 65535
x:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	p = Fn25124(m, Z, o)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if p == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24307284
	ac = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, p, b+12, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 32
	*(*uint16)(unsafe.Add(a, uint32(b)+142)) = uint16(ah)
	q = 0
	ai = Fn26644(m, b+12, q, q, b+142, q, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = 32
	*(*uint16)(unsafe.Add(a, uint32(b)+142)) = uint16(ak)
	al = Fn26628(m, b+12, b+142, 0, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn26967(m, l1, b+12, l2, b+76)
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
z:
	E = e + 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if r < 0 {
		goto A
	}
	s = r >> 5
B:
	if E < s {
		j = r
		k = F
		e = E
		l = l + 2
		goto t
	}
	t = s
	goto p
u:
	C = n
	goto v
w:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f&2 != 0 {
		goto C
	}
	D = X
D:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(D+l))))
	o = Y
	goto x
C:
	D = l0 + 14
	goto D
y:
	Fn26966(m, l1, o, 0, l2, b+76)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto z
A:
	s = F
	goto B
q:
	H = G + 1
E:
	Fn26966(m, l1, 64, 1, l2, b+76)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	I = 1
	J = H - I
	if uint32(I) < uint32(J) {
		H = J
		goto E
	}
	goto e
	goto e
}
func Fn25775(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, T, b, H, U, v, V, q, r, W, X, I, s, i, Y, Z int32
	var aa, e, J, K, L, ab, w, t, ac, N, j, O, c, x, u, ad int32
	var y, ae, af, ag, ah, k, z, P, ai, aj, ak, al, am, l, d, an int32
	var A, ao, ap, aq, ar, n, B, Q, as, at, au, av, aw, ax, ay, az int32
	var o, aA, aB, C, D, aC, f, R, aD, aE, S, aF, aG, g, aH, aI int32
	var p, aJ, aK, E, h, aL, aM, aN, aO, aP, aQ, F int32
	_, _, _, _ = ai, ak, as, au
	G = 0
	T = m.G0
	b = T - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = G
	H = Fn26784(m, 8581250, 9355702, b+204)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	v = Fn26786(m, H, 8550489, H, b+204)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = q
	if 212 < uint32(l1) {
		s = q
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[139])))
	if r == 0 {
		s = q
		goto c
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[140]))))
	if W <= 0 {
		s = q
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[141]))))
	if X != 0 {
		goto m
	}
	I = 0
n:
	s = I
c:
	i = Fn26785(m, v, s, b+200, b+204)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if 0 < Z {
		goto o
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	J = 40
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J
	*(*uint16)(unsafe.Add(a, uint32(b)+152)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 153
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 97
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(e)
	K = 46
	L = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ab = m.G0
	w = ab - 16
	m.G0 = w
	*(*uint16)(unsafe.Add(a, uint32(w)+14)) = uint16(K)
	if L <= e {
		j = e
		goto d
	}
	t = L << 1
p:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(t+(i-2)))))
	if K != ac {
		goto q
	}
	j = i + t - 2
d:
	m.G0 = w + 16
	O = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if j == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 2
	c = b + 24
	x = (j - i) >> 1
	u = O + (x ^ -1)
	ad = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	y = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if y == 0 {
		goto s
	}
	if u < -1 {
		goto e
	}
	if 1&base.B2i32(u == -1) != 0 {
		goto e
	}
	if u != -1 {
		k = u
		z = 8
		goto t
	}
	ag = Fn26892(m, y)
	a = m.M
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = ag
	z = ah
t:
	if k <= 1023 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	P = z | -32
v:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + 0
f:
	ai = Fn25403(m, b+88, c, b+204)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn26647(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = x
	l = x
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	d = b + 24
	an = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	A = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if A == 0 {
		goto x
	}
	if l < -1 {
		goto g
	}
	if 1&base.B2i32(l == -1) != 0 {
		goto g
	}
	if l != -1 {
		n = l
		B = 8
		goto y
	}
	aq = Fn26892(m, A)
	a = m.M
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	n = aq
	B = ar
y:
	if n <= 1023 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	Q = B | -32
A:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n + 0
h:
	as = Fn25403(m, b+144, d, b+204)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn26647(m, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn26767(m, v)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	az = *(*int32)(unsafe.Add(a, uint32(b)+144))
	o = Fn26346(m, ay, az, b+204)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if aB <= 0 {
		goto B
	}
	E = 0
	if i == E {
		h = E
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	h = E
b:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if aL != 0 {
		goto C
	}
i:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if aO == 0 {
		F = h
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn25407(m, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	F = h
j:
	m.G0 = b + 208
	return F
a:
	return 0
m:
	I = r + 24011729
	goto n
o:
	Fn26767(m, v)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	F = G
	goto j
q:
	N = t - 2
	if N != 0 {
		t = N
		goto p
	}
	j = e
	goto d
r:
	l = O
	goto w
s:
	ae = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ae)
	goto f
e:
	af = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(af)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto f
u:
	P = z&31 | k<<5
	goto v
x:
	ao = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ao)
	goto h
g:
	ap = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ap)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto h
z:
	Q = B&31 | n<<5
	goto A
B:
	C = 0
	if o == C {
		f = C
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if D == 0 {
		f = C
		goto k
	}
	aC = Fn26336(m, D)
	a = m.M
	f = aC + D
k:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = *(*int32)(unsafe.Add(a, _consts[142]))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	S = aD & aE
	aF = *(*int32)(unsafe.Add(a, _consts[143]))
	if S == aF {
		goto D
	}
	aI = *(*int32)(unsafe.Add(a, _consts[144]))
	if S != aI {
		goto l
	}
	p = Fn25405(m, 12)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if p != 0 {
		*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
		*(*int32)(unsafe.Add(a, uint32(p)+4)) = f + R
		*(*int32)(unsafe.Add(a, uint32(p))) = 24038388
		h = p
		goto b
	}
l:
	Fn26356(m, o)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	h = 0
	goto b
D:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	g = Fn25405(m, 16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if g == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + R
	*(*int32)(unsafe.Add(a, uint32(g))) = 24038412
	h = g
	goto b
C:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn25407(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn26180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var f, af, ag, H, I, J, K, L, N, v, w, j, k, O, x, y int32
	var z, P, Q, R, b, c, S, A, B, p, g, ah, C, q, T, ai int32
	var U, V, n, h, i, W, aj, X, ak, D, al, Y, E, F, am, s int32
	var t, Z, o, l, aa, ab, r, G, ac, ad, ae, d, e, u int32
	_ = am
	f = 0
	if l0 == f {
		u = f
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if af <= 0 {
		u = f
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 == 0 {
		goto f
	}
	K = l5
	L = l7
g:
	N = 0
	v = f
	w = f
	j = f
	k = f
h:
	O = l0 + ag + N<<2
	x = *(*int32)(unsafe.Add(a, uint32(O)))
	y = x & 16777215
	if y == 0 {
		b = v
		c = w
		goto d
	}
	z = j + k
	if l1 < 0 {
		goto i
	}
	P = base.B2i32(l1 == 0) ^ base.B2i32(z != 1)
	if P != 0 {
		goto j
	}
	Q = v
k:
	if P != 0 {
		goto l
	}
	R = w
m:
	b = Q
	c = R
d:
	if j < l3 {
		goto n
	}
	if K <= k {
		goto o
	}
	S = l4 + k
	A = j
	B = k + 1
p:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	g = O + 4
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	C = int32(uint32(ah) >> 24)
	if uint32(p) < uint32(C) {
		d = b
		e = c
		goto a
	}
	q = int32(uint32(x) >> 24)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g+q<<2-1))))
	if uint32(T) < uint32(p) {
		d = b
		e = c
		goto a
	}
	if q != T-C+1 {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g+(p-C)<<2)))
	ab = ai
r:
	r = ab & 16777215
	if r == 0 {
		d = b
		e = c
		goto a
	}
	if uint32(r) < 2031616 {
		N = r
		v = b
		w = c
		j = A
		k = B
		goto h
	}
	G = A + B
	if l1 < 0 {
		goto s
	}
	ac = base.B2i32(l1 == 0) ^ base.B2i32(G != 1)
	if ac != 0 {
		goto t
	}
	ad = b
u:
	if ac != 0 {
		goto v
	}
	ae = c
w:
	d = ad
	e = ae
a:
	if d == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = e & -8388609
	u = d
c:
	return u
f:
	H = 1
	if H < l3 {
		u = f
		goto c
	}
	if 0 < l5 {
		goto y
	}
	I = l5
z:
	if l3 != 1 {
		goto A
	}
	J = 0
B:
	K = J
	L = H
	goto g
y:
	I = 1
	goto z
A:
	J = I
	goto B
i:
	b = z
	c = y
	goto d
j:
	Q = z
	goto k
l:
	R = y
	goto m
q:
	V = 0
	if uint32(x) < 33554432 {
		o = q
		l = V
		goto b
	}
	n = p << 24
	h = q
	i = V
	W = q
C:
	if uint32(W) <= 4 {
		goto D
	}
	Y = 2
	E = base.I32_div_s(h+i, Y)
	F = *(*int32)(unsafe.Add(a, uint32(g+E<<(uint(Y)%32))))
	am = base.B2i32(uint32(n|16777215) < uint32(F))
	if uint32(n|16777215) < uint32(F) {
		goto E
	}
	s = h
F:
	if uint32(n|16777215) < uint32(F) {
		goto G
	}
	t = E
H:
	Z = s - t
	if 1 < Z {
		h = s
		i = t
		W = Z
		goto C
	}
	o = s
	l = t
b:
	if o <= l {
		d = b
		e = c
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g+l<<2)))
	if int32(uint32(aa)>>24) != p {
		d = b
		e = c
		goto a
	}
	ab = aa
	goto r
o:
	if L != 0 {
		d = b
		e = c
		goto a
	}
	U = j + k
	if 31 < U {
		d = b
		e = c
		goto a
	}
	return 0 - U
n:
	S = l2 + j
	A = j + 1
	B = k
	goto p
D:
	aj = *(*int32)(unsafe.Add(a, uint32(g+i<<2)))
	if uint32(n) <= uint32(aj) {
		o = h
		l = i
		goto b
	}
	X = i + 1
	ak = *(*int32)(unsafe.Add(a, uint32(g+X<<2)))
	if uint32(n) <= uint32(ak) {
		goto I
	}
	D = i + 2
	if h <= D {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(g+D<<2)))
	if uint32(al) < uint32(n) {
		goto e
	}
	o = h
	l = D
	goto b
I:
	o = h
	l = X
	goto b
e:
	o = h
	l = i + 3
	goto b
E:
	s = E
	goto F
G:
	t = i
	goto H
s:
	d = G
	e = r
	goto a
t:
	ad = G
	goto u
v:
	ae = r
	goto w
x:
	return 0
}
func Fn26283(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, ar, as, v, g, w, at, h, x, d, y, i, j, b, c, z int32
	var A, B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, o, af int32
	var ag, ah, ai, p, q, r, k, l, aj, ak, n, al, am, an, e, f int32
	var au, ao, ap, aq, s, t int32
	u = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = int32(*(*int8)(unsafe.Add(a, uint32(ar)+36)))
	if u < as {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = v - g
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = at - h
	if w < x {
		goto c
	}
	d = x
d:
	if d < 16 {
		goto e
	}
	y = int32(uint32(d) >> 4)
	i = u
	j = y
f:
	b = i + h
	c = i + g
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(z)
	A = 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c+A))))
	*(*uint8)(unsafe.Add(a, uint32(b+A))) = uint8(B)
	C = 2
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c+C))))
	*(*uint8)(unsafe.Add(a, uint32(b+C))) = uint8(D)
	E = 3
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c+E))))
	*(*uint8)(unsafe.Add(a, uint32(b+E))) = uint8(F)
	G = 4
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c+G))))
	*(*uint8)(unsafe.Add(a, uint32(b+G))) = uint8(H)
	I = 5
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c+I))))
	*(*uint8)(unsafe.Add(a, uint32(b+I))) = uint8(J)
	K = 6
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c+K))))
	*(*uint8)(unsafe.Add(a, uint32(b+K))) = uint8(L)
	N = 7
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c+N))))
	*(*uint8)(unsafe.Add(a, uint32(b+N))) = uint8(O)
	P = 8
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c+P))))
	*(*uint8)(unsafe.Add(a, uint32(b+P))) = uint8(Q)
	R = 9
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c+R))))
	*(*uint8)(unsafe.Add(a, uint32(b+R))) = uint8(S)
	T = 10
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c+T))))
	*(*uint8)(unsafe.Add(a, uint32(b+T))) = uint8(U)
	V = 11
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c+V))))
	*(*uint8)(unsafe.Add(a, uint32(b+V))) = uint8(W)
	X = 12
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c+X))))
	*(*uint8)(unsafe.Add(a, uint32(b+X))) = uint8(Y)
	Z = 13
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c+Z))))
	*(*uint8)(unsafe.Add(a, uint32(b+Z))) = uint8(aa)
	ab = 14
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c+ab))))
	*(*uint8)(unsafe.Add(a, uint32(b+ab))) = uint8(ac)
	ad = 15
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c+ad))))
	*(*uint8)(unsafe.Add(a, uint32(b+ad))) = uint8(ae)
	if base.I32_extend8_s(ae|(ac|(aa|(Y|(W|(U|(S|(Q|(O|(L|(J|(H|(F|(D|(z|B))))))))))))))) < 0 {
		ag = c
		ah = b
		ai = j
		goto g
	}
	o = i + 16
	af = 1
	if af < j {
		i = o
		j = j - af
		goto f
	}
	ag = o + g
	ah = o + h
	ai = 0
g:
	p = ag
	q = ah
	r = (ai-y)<<4 + d
h:
	if 0 < r {
		goto i
	}
	e = p
	f = q
j:
	if uint32(v) <= uint32(e) {
		s = e
		t = f
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(f) < uint32(au) {
		s = e
		t = f
		goto a
	}
	ao = e
	ap = f
	aq = 15
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aq
	s = ao
	t = ap
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = -127
	return
c:
	d = w
	goto d
e:
	p = g
	q = h
	r = d
	goto h
i:
	k = p
	l = q
	aj = r + 1
l:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if ak < 0 {
		ao = k
		ap = l
		aq = -127
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ak)
	n = 1
	al = l + n
	am = k + n
	an = aj - n
	if n < an {
		k = am
		l = al
		aj = an
		goto l
	}
	e = am
	f = al
	goto j
}
func Fn26674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, ab, d, ac, J, u, K, ad, b, ae, e, af, L, N, v, i int32
	var ag, f, O, P, w, j, k, l, n, Q, R, o, p, x, q, S int32
	var y, ah, z, r, A, B, g, s, C, D, t, T, U, V, E, F int32
	var G, H, I, h, W, X, Y, Z, ai, aa int32
	c = 0
	ab = m.G0
	d = ab - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	ac = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ac <= c {
		goto i
	}
	aa = c
j:
	m.G0 = d + 16
	return aa
i:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	u = base.I32_extend16_s(J)
	K = d + 12
	if J&17 != 0 {
		b = 0
		goto d
	}
	if u&2 != 0 {
		b = l0 + 6
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = ad
d:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 0 {
		goto k
	}
	e = u >> 5
l:
	af = *(*int32)(unsafe.Add(a, uint32(l3)))
	if af <= 0 {
		goto m
	}
e:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = ai
	goto j
k:
	e = ae
	goto l
m:
	if l2 < 0 {
		goto a
	}
	if e < -1 {
		goto a
	}
	L = 0
	if base.B2i32(b == L)&base.B2i32(e != L) != 0 {
		goto a
	}
	N = 0
	if base.B2i32(l1 == N)&base.B2i32(l2 != N) != 0 {
		goto a
	}
	if l1 != 0 {
		goto n
	}
	v = 0
o:
	if e < 0 {
		goto p
	}
	if b != 0 {
		goto q
	}
	R = 0
r:
	z = l1
	r = R
	A = b
	B = c
s:
	if uint32(r) <= uint32(A) {
		H = z
		I = B
		goto f
	}
	g = z
	s = A
	C = B
t:
	D = s + 2
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if t&63488 == 55296 {
		goto u
	}
	U = t
v:
	V = U
	E = D
w:
	if uint32(g) < uint32(v) {
		goto x
	}
	F = g
	G = C + 1
y:
	if uint32(E) < uint32(r) {
		g = F
		s = E
		C = G
		goto t
	}
	H = F
	I = G
f:
	h = (H-l1)>>2 + I
	if K != 0 {
		goto z
	}
A:
	if l3 == 0 {
		goto b
	}
	if h < 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < W {
		goto b
	}
	if h < l2 {
		goto B
	}
	if l2 == h {
		goto C
	}
	Y = 15
D:
	Z = Y
E:
	*(*int32)(unsafe.Add(a, uint32(l3))) = Z
b:
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto e
n:
	v = l1 + l2<<2
	goto o
c:
	if x != 0 {
		H = o
		I = q
		goto f
	}
	S = p
F:
	y = S + 2
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if ah != 0 {
		S = y
		goto F
	}
	z = o
	r = y
	A = p
	B = q
	goto s
g:
	o = l1
	p = b
	x = ag
	q = c
	goto c
p:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	ag = base.B2i32(i == 0)
	if i == 0 {
		goto g
	}
	if i&63488 == 55296 {
		goto g
	}
	f = l1
	O = i
	P = b
	w = c
G:
	if uint32(f) < uint32(v) {
		goto H
	}
	j = f
	k = w + 1
I:
	l = P + 2
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	Q = base.B2i32(n == 0)
	if n == 0 {
		o = j
		p = l
		x = Q
		q = k
		goto c
	}
	if n&63488 != 55296 {
		f = j
		O = n
		P = l
		w = k
		goto G
	}
	o = j
	p = l
	x = Q
	q = k
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	j = f + 4
	k = w
	goto I
q:
	R = b + e<<1
	goto r
u:
	if t&1024 != 0 {
		goto h
	}
	if uint32(r) <= uint32(D) {
		goto h
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if T&64512 == 56320 {
		V = t<<10 + T - 56613888
		E = s + 4
		goto w
	}
h:
	U = 65533
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	F = g + 4
	G = C
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(K))) = h
	goto A
B:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(l1+h<<2))) = X
	if W == -124 {
		Z = X
		goto E
	}
	goto b
C:
	Y = -124
	goto D
}
func Fn26718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, aE, b, aF, j, aG, aH, aI, x, L, aJ, N, aK, aL, aM, k int32
	var l, O, g, P, c, Q, R, y, S, T, U, V, aN, W, aO, aP int32
	var z, X, Y, Z, aQ, aa, aR, aS, n, ab, d, A, e, aT, aU, aV int32
	var aW, aX, p, aY, ac, aZ, ad, ae, B, af, ag, a0, C, ah, ai, a1 int32
	var aj, a2, ak, a3, q, a4, al, D, a5, a6, a7, r, am, E, an, ao int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, ap, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, F, s, aq, ar, bq, as, br, at, G, bs, H, au, bt int32
	var av, bu, t, u, aw, I, ax, ay, J, az, bv, v, f, bw, h, bx int32
	var K, by, w, bz, aA, aB, bA, aC, bB, bC, bD, bE, bF, bG, aD, bH int32
	var bI, o int32
	_, _, _, _, _, _ = bf, bn, bB, bD, bF, bH
	i = 0
	aE = m.G0
	b = aE - 288
	m.G0 = b
	if l3 == i {
		o = i
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aF {
		o = i
		goto c
	}
	if 0 <= l2 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	o = i
c:
	m.G0 = b + 288
	return o
m:
	j = Fn25462(m, l3)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aH {
		o = i
		goto c
	}
	aI = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 24307284
	x = b + 220
	L = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = L
	if uint32(l0) <= 55295 {
		goto t
	}
	if uint32(l0) <= 65535 {
		goto u
	}
	if 1114111 < uint32(l0) {
		k = 3596
		goto d
	}
	if 919551 < uint32(l0) {
		k = 13540
		goto d
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[145]))))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+aL<<1)+uint32(_consts[146]))))
	k = l0&31 + aM<<2
d:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[146]))))
	if l&8 == 0 {
		goto v
	}
	O = int32(uint32(l)>>3) & 8190
	g = O + 24075186
	P = int32(*(*int16)(unsafe.Add(a, uint32(O)+uint32(_consts[147]))))
	c = P & 65535
	if P < 0 {
		goto w
	}
	if c&128 == 0 {
		goto f
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c&127)+uint32(_consts[148]))))
	R = 2
	if c&256 != 0 {
		goto x
	}
	y = g + Q<<1
y:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	T = int32(uint32(S)>>4) & 15
	if T == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = y + S&15<<1 + 2
	d = T
b:
	if d < 0 {
		goto z
	}
	if 32 <= uint32(d) {
		goto A
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = a9
	Fn26639(m, b+224, 0, b+216, d)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bb
n:
	bc = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+156)) = uint16(bc)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 24307284
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	bf = m.T0[be].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, b+224, b+152, l3)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ap = Fn26640(m, b+88, b+152)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = Fn26701(m, ap)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(bk)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24307284
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	bn = m.T0[bm].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, bi, b+24, l3)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bp <= 0 {
		goto B
	}
C:
	u = 0
	if l3 == u {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aw {
		goto g
	}
	if u < l2 {
		goto D
	}
	if l2 == u {
		goto E
	}
	ax = 15
F:
	ay = ax
G:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ay
g:
	aC = u
H:
	bB = Fn26647(m, b+24)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = Fn26647(m, ap)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = Fn26647(m, b+152)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aD = aC
I:
	bH = Fn26647(m, b+224)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	o = aD
	goto c
r:
	if l1 != 0 {
		goto m
	}
	if l2 == 0 {
		goto m
	}
	goto s
a:
	return 0
J:
	d = l0 ^ -1
	goto b
e:
	if n == l0 {
		goto K
	}
	ab = L
L:
	d = ab ^ n
	goto b
t:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[146]))))
	k = l0&31 + aJ<<2
	goto d
u:
	if uint32(l0) < 56320 {
		goto M
	}
	N = 0
N:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+N)+uint32(_consts[146]))))
	k = l0&31 + aK<<2
	goto d
M:
	N = 640
	goto N
v:
	if l&2 == 0 {
		n = l0
		goto e
	}
	n = l0 + base.I32_extend16_s(l)>>7
	goto e
f:
	if c&512 != 0 {
		goto O
	}
	if l&2 == 0 {
		goto o
	}
	if c&16 == 0 {
		goto o
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c&15)+uint32(_consts[148]))))
	V = 0
	if c&256 == V {
		goto P
	}
	W = g + U<<2
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(W)+2)))
	z = aO<<16 | aP
Q:
	if c&1024 != 0 {
		goto R
	}
	X = z
S:
	d = X + l0
	goto b
w:
	if l0 == 73 {
		goto T
	}
	if l0 != 304 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 24073536
	d = 2
	goto b
T:
	d = 105
	goto b
x:
	y = g + Q<<(uint(R)%32) + R
	goto y
O:
	d = l0 ^ -1
	goto b
o:
	if c&2 != 0 {
		goto U
	}
	if c&1 == 0 {
		goto J
	}
	Y = 0
V:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(Y)%32))^int64(int32(-1)))&c)+uint32(_consts[148]))))
	if c&256 == 0 {
		goto W
	}
	aa = g + Z<<2
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+2)))
	n = aR<<16 | aS
	goto e
P:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(g+U<<1))))
	z = aN
	goto Q
R:
	X = V - z
	goto S
U:
	Y = 1
	goto V
W:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(g+Z<<1))))
	n = aQ
	goto e
K:
	ab = -1
	goto L
z:
	A = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if l0&-1024 != 55296 {
		goto X
	}
	al = 1
Y:
	D = al & 65535
	if 65025 < uint32(D) {
		goto h
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(A)+14)))
	if uint32(D) < uint32(a5) {
		goto h
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(A)+26)))
	if uint32(a6) <= uint32(D) {
		goto h
	}
	Fn26719(m, b+224, l0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto n
h:
	r = 0
	if l3 == r {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < am {
		goto i
	}
	if r < l2 {
		goto Z
	}
	if l2 == r {
		goto aa
	}
	an = 15
ab:
	ao = an
ac:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ao
i:
	aD = r
	goto I
X:
	e = *(*int32)(unsafe.Add(a, uint32(A)+32))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(l0) <= 65535 {
		goto ad
	}
	if uint32(l0) <= 1114111 {
		goto ae
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = a3 - 1
j:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(aT+q<<1))))
	al = a4
	goto Y
ad:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aU+int32(uint32(l0)>>5)&134217726))))
	q = aV + l0&63
	goto j
ae:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aW <= l0 {
		goto af
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+22)))
	if aY != 0 {
		goto ag
	}
	ac = 2040
ah:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(p+l0>>14<<1+ac))))
	ad = int32(*(*int16)(unsafe.Add(a, uint32(p+int32(uint32(l0)>>8)&62+aZ<<1))))
	ae = ad & 65535
	B = int32(uint32(l0) >> 4)
	af = B & 31
	if 0 <= ad {
		goto ai
	}
	C = 1
	ah = 2
	ai = p + ae&32767<<(uint(C)%32) + B&24<<(uint(C)%32) + int32(uint32(af)>>(uint(ah)%32))&6
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	aj = B & 7 << (uint(C) % 32)
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(ai+aj)+2)))
	ak = a1<<(uint(aj+ah)%32)&196608 | a2
aj:
	q = ak + l0&15
	goto j
af:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = aX - 2
	goto j
ag:
	ac = 128
	goto ah
ai:
	ag = 1
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(p+af<<(uint(ag)%32)+ae<<(uint(ag)%32)))))
	ak = a0
	goto aj
Z:
	E = 0
	*(*uint16)(unsafe.Add(a, uint32(l1+E))) = uint16(E)
	if am == -124 {
		ao = E
		goto ac
	}
	goto i
aa:
	an = -124
	goto ab
A:
	Fn26719(m, b+224, d)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto n
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	J = b + 24
	az = b + 20
	bv = *(*int32)(unsafe.Add(a, uint32(J)+8))
	v = int32(*(*int16)(unsafe.Add(a, uint32(J)+4)))
	if v < 0 {
		goto al
	}
	f = v >> 5
am:
	bw = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bw <= 0 {
		goto an
	}
	aA = f
ao:
	aB = aA
ap:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bA
	aC = aB
	goto H
B:
	F = b + 152
	s = b + 24
	aq = 0
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	if ar&1 != 0 {
		goto aq
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	if as&1 != 0 {
		t = aq
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(F)+8))
	at = base.I32_extend16_s(ar)
	if at < 0 {
		goto ar
	}
	G = at >> 5
as:
	bs = *(*int32)(unsafe.Add(a, uint32(s)+8))
	H = base.I32_extend16_s(as)
	if H < 0 {
		goto at
	}
	au = H >> 5
au:
	if G != au {
		t = aq
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if H&2 != 0 {
		goto av
	}
	av = bt
aw:
	bu = Fn26659(m, F, av, G)
	a = m.M
	t = base.B2i32(bu != 0)
k:
	if t&1 == 0 {
		goto ak
	}
	goto C
aq:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	t = bq
	goto k
ar:
	G = br
	goto as
at:
	au = bs
	goto au
av:
	av = b + 30
	goto aw
D:
	I = 0
	*(*uint16)(unsafe.Add(a, uint32(l1+I))) = uint16(I)
	if aw == -124 {
		ay = I
		goto G
	}
	goto g
E:
	ax = -124
	goto F
al:
	f = bv
	goto am
an:
	if l2 < 0 {
		goto p
	}
	if v&1 != 0 {
		goto p
	}
	h = *(*int32)(unsafe.Add(a, uint32(az)))
	if l2 == 0 {
		goto q
	}
	if h != 0 {
		goto q
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	aB = f
	goto ap
q:
	if f <= 0 {
		w = h
		goto l
	}
	if l2 < f {
		w = h
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if v&2 != 0 {
		goto ax
	}
	K = bx
ay:
	if K == h {
		w = h
		goto l
	}
	Fn26902(m, h, K, f)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(az)))
	w = by
l:
	bz = Fn26906(m, w, l2, f, l3)
	a = m.M
	aA = bz
	goto ao
ax:
	K = b + 30
	goto ay
}
func Fn26957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, i, b, l, n, o, C, p, k, g, c, j, D, f, q, r int32
	var s, t, u, E, v, w, x, F, y, z, d, A, B, e int32
	if l2&192 != 128 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h <= 0 {
		goto a
	}
	i = h - 1
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0+i))))
	if uint32((b+62)&255) <= 50 {
		goto d
	}
	if i <= 0 {
		goto a
	}
	if -65 < base.I32_extend8_s(b) {
		goto a
	}
	k = l2 & 63
	g = h - 2
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0+g))))
	if uint32((c+32)&255) <= 20 {
		goto e
	}
	if g <= 0 {
		goto a
	}
	if -65 < base.I32_extend8_s(c) {
		goto a
	}
	w = h - 3
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0+w))))
	if 4 < uint32((x+16)&255) {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>4))+uint32(_consts[138]))))
	y = x & 7
	if int32(uint32(F)>>(uint(y)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	z = c<<12&258048 | y<<18
	d = z | (b<<6&4032 | k)
	if l3 <= 0 {
		e = d
		goto b
	}
	if uint32(d) < 64976 {
		e = d
		goto b
	}
	if 65008 <= uint32(d) {
		goto f
	}
g:
	return 1114111
b:
	return e
c:
	if l3 == -3 {
		goto h
	}
	B = -1
i:
	e = B
	goto b
a:
	if l3 < 0 {
		goto c
	}
	return 21
d:
	if uint32(b) <= 223 {
		goto j
	}
	if uint32(b) <= 239 {
		goto k
	}
	n = b & 7
	o = int32(uint32(l2)>>4)&11 + 24328617
l:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if int32(uint32(C)>>(uint(n)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	if 0 <= l3 {
		goto m
	}
	if l3 == -3 {
		goto n
	}
	p = -1
o:
	return p
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	return l2&63 | b<<6 - 12288
k:
	l = 5
	n = int32(uint32(l2)>>(uint(l)%32)) & l
	o = b&15 + 9209741
	goto l
m:
	return 159
n:
	p = 65533
	goto o
e:
	if uint32(c) <= 239 {
		goto p
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>4))+uint32(_consts[138]))))
	if int32(uint32(E)>>(uint(c&7)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if 0 <= l3 {
		goto q
	}
	if l3 == -3 {
		goto r
	}
	v = -1
s:
	return v
p:
	j = c & 15
	if l3 != -2 {
		goto t
	}
	u = b & 63
	if base.B2i32(j == 0)&base.B2i32(uint32(u) < 32) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return j<<12 | u<<6 | k
t:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[137]))))
	if int32(uint32(D)>>(uint(int32(uint32(b)>>5))%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	f = b<<6&4032 | j<<12 | k
	if l3 <= 0 {
		e = f
		goto b
	}
	if uint32(f) < 64976 {
		e = f
		goto b
	}
	q = 65535
	r = 65534
	if f&r == r {
		goto u
	}
	s = f
v:
	if uint32(f) < 65008 {
		goto w
	}
	t = s
x:
	return t
u:
	s = q
	goto v
w:
	t = q
	goto x
q:
	return 65535
r:
	v = 65533
	goto s
f:
	A = 65534
	if d&A != A {
		e = d
		goto b
	}
	if 1114111 < uint32(z) {
		e = d
		goto b
	}
	goto g
h:
	B = 65533
	goto i
}
func Fn27058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, X, b, g, Y, y, Z, h, z, e, r, s, A, B, aa, C int32
	var D, c, i, ab, t, E, u, d, v, f, F, w, G, H, j, k int32
	var I, J, ac, K, L, ad, N, ae, O, P, af, l, ag, ah, ai, Q int32
	var R, aj, S, n, ak, T, U, al, am, x, o, an, ao, ap, V, aq int32
	var p, ar, as, at, W int32
	_ = ar
	q = 0
	X = m.G0
	b = X - 1104
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(q)
	g = Fn27895(m, l0, 8622652)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if g != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	Fn27166(m, l3, 8880517, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	W = 1
m:
	m.G0 = b + 1104
	return W
a:
	return 0
l:
	y = Fn27893(m, b+80, 1024, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if y == 0 {
		p = q
		goto c
	}
	h = y
	z = q
n:
	e = z + 1
	r = Fn27955(m, h)
	a = m.M
	if uint32(r) <= 1022 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	Fn27166(m, l3, 9280177, b+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	p = 2
c:
	ar = Fn27885(m, g)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	W = p
	goto m
p:
	p = 0
	goto c
g:
	goto p
b:
	V = Fn27893(m, b+80, 1024, g)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if V != 0 {
		h = V
		z = e
		goto n
	}
	goto g
o:
	if r == 0 {
		goto h
	}
	s = r + 1
q:
	A = s + h - 2
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if base.B2i32(5 <= uint32(B-9))&base.B2i32(B != 32) != 0 {
		goto h
	}
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aa)
	C = 1
	D = s - C
	if C < D {
		s = D
		goto q
	}
h:
	c = h
r:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(i-9) < 5 {
		goto i
	}
	switch i - 32 {
	case 0:
		goto i
	case 1, 2:
		goto j
	case 3:
		goto b
	default:
	}
	if i == 0 {
		goto b
	}
	if i != 91 {
		goto j
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if ab != 0 {
		goto g
	}
	t = Fn27955(m, l1)
	a = m.M
	if t == 0 {
		goto s
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if E == 0 {
		goto t
	}
	u = c + 2
	d = l1
	v = t - 1
	f = E
u:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if f != F {
		j = d
		k = f
		goto d
	}
	if F == 0 {
		j = d
		k = f
		goto d
	}
	if v == 0 {
		j = d
		k = f
		goto d
	}
	w = 1
	G = d + w
	H = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if H != 0 {
		u = u + w
		d = G
		v = v - w
		f = H
		goto u
	}
	j = G
	k = 0
d:
	I = j
	J = k
v:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	K = J - ac
w:
	if K == 0 {
		goto x
	}
y:
	N = 0
z:
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(N)
	goto b
i:
	c = c + 1
	goto r
j:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if ae != 1 {
		goto b
	}
	O = 61
	P = Fn27947(m, c, O)
	a = m.M
	af = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if af == O {
		goto A
	}
	l = 0
B:
	if l == 0 {
		goto C
	}
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ah)
	ai = Fn27948(m, c, 8872269)
	a = m.M
	if ai != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	Fn27166(m, l3, 8957291, b+48)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
e:
	p = 3
	goto c
s:
	K = 0
	goto w
t:
	I = l1
	J = 0
	goto v
x:
	L = 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c+t+L))))
	if ad == 93 {
		N = L
		goto z
	}
	goto y
A:
	l = P
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	Fn27166(m, l3, 8957248, b+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	Fn27166(m, l3, 8957248, b - -64)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto e
E:
	S = Q
	n = l2 + 28
F:
	ak = Fn27948(m, S, c)
	a = m.M
	if ak != 0 {
		goto G
	}
	U = n - 16
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	if al != 0 {
		goto b
	}
	am = Fn27955(m, R)
	a = m.M
	x = am + 1
	o = Fn27977(m, x)
	a = m.M
	if o == 0 {
		goto k
	}
	if x == 0 {
		goto k
	}
	base.MemoryCopy(m, o, R, x)
k:
	*(*int32)(unsafe.Add(a, uint32(U))) = o
	if o != 0 {
		goto b
	}
	Fn27166(m, l3, 8397341, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
D:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Q == 0 {
		goto f
	}
	R = l + 1
	goto E
G:
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if T != 0 {
		S = T
		n = n + 28
		goto F
	}
	goto f
	goto f
}
