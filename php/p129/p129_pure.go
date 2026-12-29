//go:build !arm64 && !amd64

package p129

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p128"
	"unsafe"
)

func Fn114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn10068(m, 8879812, l1+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	return 25638056
a:
	ad = Fn11558(m, l0, l1, l2, l3, l4)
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
	x = Fn9574(m, l4, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	A = Fn327(m, e)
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
	F = Fn9574(m, l4, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l4)))
	I = Fn327(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(H-8))) = I
	return l4
x:
	N = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	O = Fn9574(m, l4, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l4)))
	R = Fn327(m, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(Q-8))) = R
	return l4
w:
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	U = Fn9574(m, l4, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	W = Fn330(m, h)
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
func Fn526(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn16920(m)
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
	R = Fn447(m, c+16, Q, b+48, l1, p, 1, p, p)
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
	Fn9443(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	X = Fn12073(m, b+48, b+4144)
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
	B = Fn16927(m, h, 25510720)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if B != 0 {
		goto p
	}
q:
	Fn446(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 48
	Fn8929(m, 0, 2, 8563479, b+16)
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
	D = Fn16927(m, h, 25510768)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if D != 0 {
		goto r
	}
s:
	Fn446(m)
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
	E = Fn16927(m, h, 25510720)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if E != 0 {
		goto t
	}
h:
	Fn446(m)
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
	Fn446(m)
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
	v = Fn11650(m, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if v != 0 {
		c = v
		goto f
	}
	Fn16925(m, h)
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
	Fn9443(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = e
	d = f
	goto b
u:
	Fn28045(m, c)
	a = m.M
	g = e
	d = f
	goto b
m:
	Fn28045(m, c)
	a = m.M
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 48
	Fn8929(m, 0, 2, 8563757, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	g = e
	d = f
	goto b
o:
	z = Fn16927(m, h, 25510768)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if z != 0 {
		goto v
	}
w:
	Fn446(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 48
	Fn8929(m, 0, 2, 8568327, b+32)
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
	ac = Fn16919(m, z, A, b+48, A)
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
	ah = Fn16919(m, B, 2, b+48, 1)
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
	am = Fn16919(m, D, 1, 0, 3)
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
	aq = Fn16919(m, E, 2, 0, 3)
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
func Fn604(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, I, d, J, r, K, s, b, j, g, L, N, k, t, O, P int32
	var Q, R, S, T, U, V, W, u, X, Y, Z, l, v, w, x, aa int32
	var ab, y, e, h, ac, ad, z, ae, f, c, n, i, af, ag, o, A int32
	var ah, ai, aj, ak, al, am, an, ao, ap, B, aq, ar, as, p, at, C int32
	var D, au, E, F, av, aw, G, ax, H int32
	q = 0
	I = m.G0
	d = I - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = -2
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	r = (J + 119) & 255
	if uint32(r) <= 6 {
		goto n
	}
	s = q
o:
	b = s + l0 + 3
b:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch j - 4 {
	case 0, 1, 165, 166:
		goto f
	default:
	case 114, 141, 142, 143, 144, 145, 146:
		goto f
	case 115:
		goto p
	case 124, 125, 126, 128:
		goto q
	case 135, 140:
		goto r
	case 150, 152, 154, 156, 158:
		goto s
	case 163:
		goto t
	}
g:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch l - 29 {
	case 0, 6, 7, 14:
		x = b
		goto h
	case 1, 19, 20, 27:
		v = b
		goto i
	default:
	case 12:
		goto u
	case 25:
		goto v
	case 98, 102, 104, 105, 106, 107, 108, 109, 113, 114:
		goto w
	}
a:
	H = 0
x:
	m.G0 = d + 16
	return H
d:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	z = ac + (l0 + ad<<8)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ae == 120 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	H = e
	goto x
w:
	ab = Fn604(m, b, d+12, l2+(base.B2i32(l == 127)|base.B2i32(l == 131)))
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 4294967293 < uint32(y) {
		goto a
	}
	e = ab
	h = y
	goto d
h:
	if l2 == 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	e = aa
	h = q
	goto d
u:
	x = b + 2
	goto h
i:
	if l2 == 0 {
		goto a
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(v)+1)))
	if w < 0 {
		goto a
	}
	e = w
	h = 1
	goto d
v:
	v = b + 2
	goto i
n:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[2]))))
	s = K
	goto o
s:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[3]))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	b = Y + (b + Z)
	goto b
r:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if U != 149 {
		goto g
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	u = V + (b + W<<8)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if X != 121 {
		goto g
	}
	b = u + 3
	goto b
t:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	b = S + (b + T<<8) + 4
	goto b
p:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	b = Q + (b + R<<8)
	goto b
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[3]))))
	b = b + P
	goto b
q:
	g = b
A:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	k = L + (g + N<<8)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if t == 120 {
		g = k
		goto A
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[3]))))
	b = k + O
	goto b
y:
	f = z
B:
	c = f + 3
c:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch n - 4 {
	case 0, 1, 165, 166:
		goto j
	default:
	case 114, 141, 142, 143, 144, 145, 146:
		goto j
	case 115:
		goto C
	case 124, 125, 126, 128:
		goto D
	case 135, 140:
		goto E
	case 150, 152, 154, 156, 158:
		goto F
	case 163:
		goto G
	}
k:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch p - 29 {
	case 0, 6, 7, 14:
		D = c
		goto l
	case 1, 19, 20, 27:
		E = c
		goto m
	default:
		goto a
	case 12:
		goto H
	case 25:
		goto I
	case 98, 102, 104, 105, 106, 107, 108, 109, 113, 114:
		goto J
	}
K:
	goto z
e:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	G = av + (f + aw<<8)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ax == 120 {
		f = G
		goto B
	}
	goto K
m:
	if l2 == 0 {
		goto a
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(E)+1)))
	if F < 0 {
		goto a
	}
	if e != F&255 {
		goto a
	}
	goto e
I:
	E = c + 2
	goto m
l:
	if l2 == 0 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if e != au {
		goto a
	}
	goto e
H:
	D = c + 2
	goto l
J:
	at = Fn604(m, c, d+12, l2+(base.B2i32(p == 127)|base.B2i32(p == 131)))
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 4294967293 < uint32(C) {
		goto a
	}
	if at != e {
		goto a
	}
	if C == h {
		goto e
	}
	goto a
F:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[3]))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	c = ar + (c + as)
	goto c
E:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if an != 149 {
		goto k
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	B = ao + (c + ap<<8)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aq != 121 {
		goto k
	}
	c = B + 3
	goto c
G:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	c = al + (c + am<<8) + 4
	goto c
C:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	c = aj + (c + ak<<8)
	goto c
j:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[3]))))
	c = c + ai
	goto c
D:
	i = c
L:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	o = af + (i + ag<<8)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if A == 120 {
		i = o
		goto L
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[3]))))
	c = o + ah
	goto c
}
func Fn665(m *base.Module, l0 int32, l1 int32) {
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
	V = Fn9633(m, y, b+40, b+16, b+12)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto l
	}
	h = l0 + 80
	Fn9628(m, b+16)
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
	ad = Fn9553(m, r, b+92, 4)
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
	ag = Fn9553(m, s, b+88, J)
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
	K = Fn666(m, l1, n, o, b+40, b+16, p, q, aj, t)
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
	Fn11806(m, e+8)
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
	Fn9530(m, i, k, ar, l, j)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
h:
	Fn9529(m, 3, 6)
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
	w = Fn9547(m, g, v)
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
	F = Fn9547(m, h, E)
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
	ap = Fn666(m, l1, n, o, b+40, b+16, p, q, ao, 0)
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
	Fn9640(m, e, K)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn851(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn9547(m, g, s)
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
	v = Fn9547(m, i, u)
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
	w = 25533812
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
	Fn9538(m, 3, 8959838, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	m.G0 = b + 288
	return
f:
	Fn9530(m, aa, Y, 0, Z, X)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto e
j:
	Fn9529(m, 2, 3)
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
	*(*int32)(unsafe.Add(a, _consts[4])) = b + 16
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(b+272))) = n
	an = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = an + 1
	D = h + 16
	ao = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = 0
	ap = Fn910(m, b+280, D, D+ao, E, E, 1)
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
	at = Fn910(m, b+276, F, F+as, G, G, 1)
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
	Fn9538(m, 2, 8844813, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
b:
	Fn895(m, b+280)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn895(m, b+276)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn895(m, b+272)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[4])) = 0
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
	aj = Fn9553(m, k, b+284, z)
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
	Fn9538(m, 1, 8923640, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
r:
	Fn9538(m, 2, 8923640, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
s:
	Fn9538(m, 2, 8450734, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
i:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+280))
	R = Fn902(m, aE, f, b+272, C)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if R != 0 {
		goto B
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+272))
	aI = Fn901(m, aH, C)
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
	Fn852(m, R, 2)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn923(m *base.Module, l0 int32, l1 int32) {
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
	C = Fn9565(m, B, 8496183, d+-32)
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
	Fn9538(m, 2, 9274219, 0)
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
		A = 8710982
	}
C:
	c = A
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn9537(m, 1, 8681884, b)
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
	ao = Fn921(m, b, q, n, 8, 0, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	g = ao
	goto f
k:
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	f = Fn11512(m, e, 8702188, L, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	i = f + 66
	P = Fn28022(m, i)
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
	Fn8929(m, 0, 2, 9265950, d+-48)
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
	J = Fn28022(m, q)
	a = m.M
	if J == p {
		goto E
	}
	Fn9537(m, 1, 8540900, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
I:
	Fn9543(m, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
J:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+56))
	k = Fn9462(m)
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
	ah = Fn9233(m, 9901184, k, 0, ae)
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
	V = Fn28008(m, 8420927, base.I32_extend8_s(h), 4)
	a = m.M
	if V != 0 {
		goto g
	}
	u = 0
	Fn8929(m, u, 2, 8853828, u)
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
	X = Fn9143(m, f, 1, d+-16, 8)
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
	j = Fn12043(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if j == -1 {
		goto d
	}
	v = Fn12197(m, j, Z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if v != 0 {
		goto J
	}
	ad = Fn12030(m, j)
	a = m.M
	goto d
K:
	if h&255 == 114 {
		goto g
	}
	t = 0
	Fn8929(m, t, 2, 8853776, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
A:
	A = 8705109
	goto C
o:
	c = 8780740
	goto b
n:
	c = 8800673
	goto b
v:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	c = 8493992
	goto b
z:
	c = 8896023
	goto b
y:
	c = 8891287
	goto b
s:
	c = 8414685
	goto b
x:
	c = 8839066
	goto b
w:
	c = 8839331
	goto b
u:
	c = 8869551
	goto b
r:
	c = 8758555
	goto b
q:
	c = 8494133
	goto b
p:
	c = 8459864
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
func Fn1270(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn9530(m, 3, 1, au+16, 0, p)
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
	Fn9529(m, K, K)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	o = 0
	Fn9530(m, 1, o, o, o, o)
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
	G = *(*int32)(unsafe.Add(a, _consts[9]))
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
	aF = Fn12692(m, aE, G)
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
	ae = Fn1336(m, t, f, C)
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
	aT = Fn1493(m, e, k, aS, b)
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
	T = Fn9547(m, A, 2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if T != 0 {
		C = T
		goto g
	}
	Fn9530(m, 9, 2, 0, 4, A)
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
	as = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn9530(m, 9, 1, 0, 18, p)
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
	Fn11878(m, 0, 9036108, n)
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
	Fn1206(m, 7, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
d:
	Fn12477(m, h)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aL = Fn1347(m, aK+8)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	af = 0
	aN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	v = Fn12496(m, aN, aL, 8411944, af)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if v == 0 {
		goto J
	}
	ag = Fn1336(m, t, v, C)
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
	ab = 8709582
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
	Fn1206(m, 11, 1)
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
	Fn1495(m, e, k, b)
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
	a0 = Fn1493(m, e, k, b, aZ)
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
	aX = Fn1493(m, e, k, aV, aW)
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
func Fn1511(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn11878(m, 0, 8962504, h)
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
	V = 9909848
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
	aE = Fn28009(m, l+16, d+16, Z)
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
	aG = Fn9574(m, l1, g)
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
	Fn397(m, x, l0, x)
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
	S = 25535932
I:
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	b = ay
	goto a
x:
	aw = *(*int32)(unsafe.Add(a, _consts[10]))
	b = aw
	goto a
u:
	if c&1 != 0 {
		goto J
	}
	R = 25536644
K:
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	b = av
	goto a
t:
	if c&1 != 0 {
		goto L
	}
	Q = 25535788
M:
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	b = au
	goto a
n:
	if c&1 != 0 {
		goto N
	}
	P = 25536540
O:
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	b = at
	goto a
w:
	if c&1 != 0 {
		goto P
	}
	O = 25536740
Q:
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	b = as
	goto a
o:
	if c&1 != 0 {
		goto R
	}
	N = 25536836
S:
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	b = ar
	goto a
p:
	if c&1 != 0 {
		goto T
	}
	L = 25536932
U:
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	b = aq
	goto a
q:
	if c&1 != 0 {
		goto V
	}
	K = 25536532
W:
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	b = ap
	goto a
m:
	if c&1 != 0 {
		goto X
	}
	J = 25536436
Y:
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	b = ao
	goto a
l:
	if c&1 != 0 {
		goto Z
	}
	I = 25536240
aa:
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	b = an
	goto a
k:
	if c != 0 {
		goto ab
	}
	H = 25536336
ac:
	am = *(*int32)(unsafe.Add(a, uint32(H)))
	b = am
	goto a
s:
	if c&1 != 0 {
		goto ad
	}
	C = 25536548
ae:
	ai = *(*int32)(unsafe.Add(a, uint32(C)))
	b = ai
	goto a
v:
	if c&1 != 0 {
		goto af
	}
	B = 25535932
ag:
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	b = ah
	goto a
af:
	B = 25535980
	goto ag
ad:
	C = 25536596
	goto ae
ab:
	p = *(*int32)(unsafe.Add(a, _consts[9]))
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
	ak = Fn12692(m, aj, p)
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
	G = 25536384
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
	G = 25536432
	goto am
Z:
	I = 25536288
	goto aa
X:
	J = 25536484
	goto Y
V:
	K = 25536536
	goto W
T:
	L = 25536980
	goto U
R:
	N = 25536884
	goto S
P:
	O = 25536788
	goto Q
N:
	P = 25536544
	goto O
L:
	Q = 25535836
	goto M
J:
	R = 25536692
	goto K
b:
	return
H:
	S = 25535984
	goto I
y:
	V = U
	goto z
A:
	az = Fn11774(m, d)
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
	Fn399(m, x, ad)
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
func Fn2269(m *base.Module, l0 int32, l1 int32) {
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
			k = aB + 20770736
			l = aB + 20769712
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
				e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[11])))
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
		n = bV + 20770736
		o = bV + 20769712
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
			h = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[11])))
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
func Fn2694(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2376(m, d)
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
	q = Fn9547(m, i, p)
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
	t = Fn9547(m, k, s)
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
	Fn9530(m, z, y, 0, x, w)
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
	Fn2376(m, f)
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
	ag = Fn2387(m)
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
	ak = Fn9500(m, A, g)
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
	ao = Fn25037(m, am, an, C, b+32, h)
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
	*(*int32)(unsafe.Add(a, _consts[12])) = F
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if aC <= 0 {
		I = 0
		goto k
	}
	Fn2384(m, f, 8925826)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
e:
	o = 2
	Fn9529(m, o, o)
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
	V = Fn11852(m, b+32, 0, 8518154, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn2381(m, 1, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9443(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
m:
	n = e - 28
	Fn2368(m, b+108, b+104, A, g, n)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, _consts[12])) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if ae <= 0 {
		goto n
	}
	Fn2384(m, f, 9174471)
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
	Fn2686(m, f)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto r
s:
	Fn9443(m, E)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn2386(m, b+20, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto v
	}
	G = 8589732
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	as = Fn11852(m, b+28, 0, 9234166, b+16)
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
	Fn9443(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
c:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, _consts[12])) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn2384(m, f, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9443(m, aA)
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
func Fn2698(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, c, j, x, y, k, z, A, B, g, C, D, E, l int32
	var F, n, G, H, I, h, d, J, K, L, N, O, P, o, p, Q int32
	var q, r, s, R, S, T, U, e, V, f, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, i, t, am, an, u, ao int32
	var ap, aq, ar, as int32
	v = m.G0
	b = v - 48
	m.G0 = b
	Fn2376(m, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	j = 16
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	if x == 8 {
		goto f
	}
	k = c
g:
	z = Fn9566(m, y, k, 8702515, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g = B - 4
	if 45 <= uint32(g) {
		goto c
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(17592454483985))>>(uint(base.I64_extend_i32_u(g))%64)))&1 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn2368(m, b+32, b+28, C, D, b+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 0 < l {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[13]))))
	h = H * I
	d = Fn9504(m, h+1, 2, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	O = Fn2699(m, N, b+24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 0 < o {
		goto i
	}
	p = Fn25693(m, O, L, K, d, h, b+24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if q <= 0 {
		e = p
		goto d
	}
	r = p
	s = q
j:
	if s == 15 {
		e = r
		goto d
	}
	Fn2377(m, 0, 8757076)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9443(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 48
	return
a:
	return
f:
	k = l0 + j
	goto g
c:
	Fn9538(m, 2, 8694576, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, _consts[12])) = l
	Fn2377(m, 0, 9174582)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if n != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	Fn9443(m, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto l
d:
	if e <= h {
		i = d
		t = e
		goto e
	}
	Fn9443(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = Fn9504(m, e+1, 2, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if f == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ac = Fn2699(m, ab, b+24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ae <= 0 {
		goto n
	}
o:
	Fn2377(m, 0, 8757076)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9443(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	r = -1
	s = o
	goto j
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9443(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	u = Fn2370(m, i, t, b+24)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn9443(m, i)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if u == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto b
m:
	X = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9443(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
n:
	af = Fn25693(m, ac, Z, aa, f, e, b+24)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ah <= 0 {
		i = f
		t = af
		goto e
	}
	goto o
p:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn2381(m, aq, 9165308)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2922(m *base.Module, l0 int32, l1 int32) {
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
	Fn11804(m, ap)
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
func Fn3240(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = 25476016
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
	d = 25424096
	e = -16416
	goto c
v:
	d = 25422208
	e = -334
	goto c
o:
	d = 25434208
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
func Fn3260(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, b, g, A, B, h, C, D, E, i, F, G, H, j, I int32
	var J, K, c, d, e, f, k, r, L, l, s, N, O, P, Q, n int32
	var R, t, u, v, w, S, x, T, y, z, U, V, o int32
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(p) < uint32(l2) {
		goto e
	}
f:
	return 0
e:
	q = p
g:
	b = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(b) <= 128 {
		goto h
	}
	if uint32(b-65377) <= 62 {
		goto i
	}
	if b == 8722 {
		goto j
	}
	if b != 8254 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == I {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = 126
	*(*uint8)(unsafe.Add(a, uint32(J+j))) = uint8(K)
b:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = V + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	if uint32(o) < uint32(l2) {
		q = o
		goto g
	}
	goto f
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g != A {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
		B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*uint8)(unsafe.Add(a, uint32(B+g))) = uint8(b)
		goto b
	}
	return 15
i:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != C {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 1
		D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		E = b - -64
		*(*uint8)(unsafe.Add(a, uint32(D+h))) = uint8(E)
		goto b
	}
	return 15
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(Q) < uint32(n+2) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n + 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = k & 65535
	if uint32(t) < 5828 {
		goto o
	}
	u = 193
p:
	v = 188
	w = base.I32_div_u_s(t, v)
	S = u + w
	*(*uint8)(unsafe.Add(a, uint32(R+n))) = uint8(S)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = k - w*v
	if uint32(y&65535) < 63 {
		goto q
	}
	z = 65
r:
	U = z + y
	*(*uint8)(unsafe.Add(a, uint32(x+T))) = uint8(U)
	goto b
a:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(L) < uint32(l+s) {
		goto t
	}
	if l != 0 {
		goto u
	}
v:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O + P
	goto b
c:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(f+(e+d<<1)))))
	if uint32(k) < 8836 {
		goto m
	}
	goto a
d:
	if uint32(c) < 63785 {
		goto a
	}
	if c == 65510 {
		goto a
	}
	d = c
	e = 25476016
	f = -127570
	goto c
j:
	c = 65293
	goto d
w:
	if 65510 < uint32(b) {
		goto a
	}
	if uint32(b) <= 13261 {
		goto x
	}
	if uint32(b) < 19968 {
		goto a
	}
	if 40865 <= uint32(b) {
		c = b
		goto d
	}
	d = b
	e = 25434208
	f = -39936
	goto c
k:
	if b != 165 {
		goto w
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != F {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
		G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		H = 92
		*(*uint8)(unsafe.Add(a, uint32(G+i))) = uint8(H)
		goto b
	}
	return 15
l:
	return 15
x:
	if uint32(b-167) < 939 {
		goto y
	}
	if uint32(b) <= 8207 {
		goto a
	}
	d = b
	e = 25424096
	f = -16416
	goto c
y:
	d = b
	e = 25422208
	f = -334
	goto c
s:
	return 1
t:
	return 15
u:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, N+s, r, l)
	goto v
n:
	return 15
o:
	u = 129
	goto p
q:
	z = 64
	goto r
}
func Fn3303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = 25405872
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
	n = 25339568
	goto c
n:
	l = -328
	n = 25337680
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
	f = *(*int32)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[14])))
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
	C = *(*int32)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[14])))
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
	W = *(*int32)(unsafe.Add(a, uint32(t<<3)+uint32(_consts[15])))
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
	V = *(*int32)(unsafe.Add(a, uint32(g<<3)+uint32(_consts[14])))
	if uint32(b) < uint32(V) {
		goto b
	}
	i = c
	j = g
	goto e
}
func Fn3514(m *base.Module, l0 int32, l1 int32) int32 {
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
	a3 = *(*int32)(unsafe.Add(a, uint32(z<<5)+uint32(_consts[16])))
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
	Fn3472(m, l0, l1, 25)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	return 1
b:
	Fn3472(m, l0, l1, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	return 1
e:
	bj = Fn3510(m, l0, l1)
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
	Fn3472(m, l0, l1, 23)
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
	a0 = Fn3355(m, ak, aj, 64)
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
	aK = Fn3355(m, S, R, 64)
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
	Fn3472(m, l0, l1, 23)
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
	aN = Fn2957(m, j)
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
	if aY != 25540088 {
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
	a7 = Fn2957(m, B)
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
	if bi != 25540088 {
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
func Fn3678(m *base.Module, l0 int32, l1 int32) {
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
	R = Fn9547(m, r, Q)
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
	U = Fn9547(m, t, T)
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
	W = 9352412
	if uint32(i) < 3 {
		goto r
	}
	u = l0 + 80
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ay == 6 {
		goto s
	}
	X = 3
	Y = Fn9547(m, u, X)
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
	aa = Fn9547(m, v, Z)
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
	aG = Fn9553(m, z, d+12, ab)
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
	Fn9530(m, ag, ai, 0, aj, ah)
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
	a7 = *(*int32)(unsafe.Add(a, _consts[17]))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = Fn3668(m, S, a7, J, N, L, K, a8)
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
	c = *(*int32)(unsafe.Add(a, _consts[18]))
	aM = *(*int32)(unsafe.Add(a, _consts[19]))
	if c == aM {
		goto B
	}
	aN = *(*int32)(unsafe.Add(a, _consts[20]))
	if c == aN {
		goto C
	}
	aO = *(*int32)(unsafe.Add(a, _consts[21]))
	if c == aO {
		goto D
	}
	aP = *(*int32)(unsafe.Add(a, _consts[22]))
	if c == aP {
		goto E
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[23]))
	if c == aQ {
		goto F
	}
	aR = *(*int32)(unsafe.Add(a, _consts[24]))
	if c == aR {
		goto G
	}
	aS = *(*int32)(unsafe.Add(a, _consts[25]))
	if c == aS {
		goto H
	}
	aT = *(*int32)(unsafe.Add(a, _consts[26]))
	if c == aT {
		goto I
	}
	aU = *(*int32)(unsafe.Add(a, _consts[27]))
	if c == aU {
		goto J
	}
	aV = *(*int32)(unsafe.Add(a, _consts[28]))
	if c == aV {
		goto K
	}
	aW = *(*int32)(unsafe.Add(a, _consts[29]))
	if c == aW {
		goto L
	}
	aX = 22738868
	aY = *(*int32)(unsafe.Add(a, _consts[30]))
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
	al = *(*int32)(unsafe.Add(a, _consts[31]))
	if al == 0 {
		goto P
	}
	D = al
	E = 25488420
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
	an = *(*int32)(unsafe.Add(a, _consts[31]))
	if an == 0 {
		goto S
	}
	G = an
	H = 25488420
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
	o = Fn3621(m, n, 2)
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
	if o == 22724176 {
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
	Fn9529(m, P, 5)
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
	C = 9352412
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
	Fn9538(m, 2, 8763160, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	goto e
B:
	b = 22738924
	goto a
C:
	b = 22738812
	goto a
D:
	b = 22738840
	goto a
E:
	b = 22738952
	goto a
F:
	b = 22738980
	goto a
G:
	b = 22738784
	goto a
H:
	b = 22738756
	goto a
I:
	b = 22738896
	goto a
J:
	b = 22739064
	goto a
K:
	b = 22739008
	goto a
L:
	b = 22739036
	goto a
M:
	ak = aX
	goto N
O:
	J = 22738196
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
func Fn4225(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, U, i, y, b, V, W, z, X, p, q, c, Y, Z, A, aa int32
	var ab, j, ac, d, ad, r, k, ae, af, B, ag, ah, s, ai, aj, ak int32
	var al, am, g, an, C, ao, D, ap, E, aq, ar, F, G, as, H, at int32
	var I, au, t, u, e, av, aw, J, ax, ay, l, az, f, aA, v, n int32
	var aB, aC, K, aD, aE, w, aF, aG, aH, aI, aJ, h, aK, L, aL, N int32
	var aM, O, aN, aO, P, Q, aP, R, S, aQ, x, T int32
	_, _ = U, aQ
	if l1 == 0 {
		goto i
	}
	o = l0 << 2
	U = 25546036
	i = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = i + (o+7)&-8
	if o != 0 {
		goto j
	}
k:
	if l0 != 0 {
		goto l
	}
m:
	return i
i:
	return 0
j:
	base.MemoryCopy(m, i, l1, o)
	goto k
l:
	y = l0
	b = i
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	z = Fn11333(m, 25545976, base.I32_rotl(W, int32(29)))
	a = m.M
	if z == 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	p = X
p:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	c = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if p != 0 {
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = Fn4231(m, c, ac+17)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ae&64 != 0 {
		s = r
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	B = af - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	if B != 0 {
		s = r
		goto b
	}
	Fn9443(m, k)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	s = ah
b:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ai == 0 {
		goto r
	}
	g = d
s:
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = an & 512
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if ao == 0 {
		goto t
	}
u:
	E = 86
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = E
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	F = ar
	G = C | E
v:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = G
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	H = as
w:
	at = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = Fn11333(m, 25545976, base.I32_rotl(at, int32(29)))
	a = m.M
	if I == 0 {
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	t = au
y:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if t != 0 {
		goto z
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = Fn4231(m, e, az+17)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aB&64 != 0 {
		w = v
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	K = aC - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	if K != 0 {
		w = v
		goto c
	}
	Fn9443(m, n)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	w = aE
c:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = f
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aF == 0 {
		goto A
	}
	h = f
B:
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	aK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = aK & 512
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if aL == 0 {
		goto C
	}
d:
	O = 86
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = O
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	P = aO
	Q = L | O
D:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = Q
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	R = aP
E:
	S = 16
	aQ = 25546036
	x = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = x + S
	base.MemoryCopy(m, x, R, S)
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	T = y - 1
	if T != 0 {
		y = T
		b = b + 4
		goto n
	}
	goto m
o:
	p = 0
	goto p
q:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Y&64 != 0 {
		j = q
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = Z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		j = q
		goto e
	}
	Fn9443(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	j = ab
e:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	H = j
	goto w
a:
	return 0
r:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = Fn11775(m, d+16, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+8))
	g = am
	goto s
f:
	F = g
	G = C | 342
	goto v
t:
	D = *(*int32)(unsafe.Add(a, _consts[34]))
	if D == 0 {
		goto f
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(D)+264)))
	if ap != 1 {
		goto f
	}
	goto u
x:
	t = 0
	goto y
z:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if av&64 != 0 {
		l = u
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	J = aw - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		l = u
		goto g
	}
	Fn9443(m, e)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	l = ay
g:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	R = l
	goto E
A:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aH = Fn11775(m, f+16, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	h = aJ
	goto B
h:
	P = h
	Q = L | 342
	goto D
C:
	N = *(*int32)(unsafe.Add(a, _consts[34]))
	if N == 0 {
		goto h
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(N)+264)))
	if aM != 1 {
		goto h
	}
	goto d
	goto d
}
func Fn4317(m *base.Module, l0 int32, l1 int32) {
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
	W = Fn9553(m, l, b+204, y)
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
	aa = Fn9553(m, n, b+200, z)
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
	Fn9530(m, C, B, 0, D, A)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	m.G0 = b + 208
	return
b:
	ad = Fn4315(m, T, b+72, 1, 0)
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
	*(*int32)(unsafe.Add(a, _consts[35])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(r)
	c = b + 32
	t = b + 16
	if t != 0 {
		goto q
	}
	E = -1
r:
	d = Fn12095(m, b+72, E)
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
	Fn4313(m, u, b+32, f)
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
	Fn9529(m, w, 4)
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
	Fn9538(m, 3, 9212670, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
o:
	Fn9538(m, 4, 9159917, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto c
p:
	Fn11882(m, 9213305, 0)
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
	i = *(*int32)(unsafe.Add(a, _consts[35]))
	if i == 6 {
		v = F
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = i
	G = *(*int32)(unsafe.Add(a, _consts[37]))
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
	al = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[38]))))
	am = *(*int32)(unsafe.Add(a, uint32(I)+20))
	an = Fn27883(m, al+24459168, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	Fn8929(m, 0, 2, 8580673, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	v = F
	goto f
z:
	H = 25711880
	*(*int32)(unsafe.Add(a, _consts[37])) = H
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
func Fn4394(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn9269(m, 8436705, 8425811, j, j, j)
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
	Fn9252(m, c, 9294995, b+112)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	T = *(*int32)(unsafe.Add(a, uint32(p)+12))
	U = Fn9245(m, c, p+16, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn9245(m, c, 9356698, 1)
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
	Fn9252(m, c, 9294990, b+96)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ac = Fn9245(m, c, r+16, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn9245(m, c, 9356698, 1)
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
	Fn9252(m, c, 9327407, b+80)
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
	as = Fn9235(m, c, 3)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	m.G0 = b + 128
	return
e:
	Fn9528(m)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto b
	}
a:
	return
f:
	Fn9528(m)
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
	Fn11878(m, 0, 8895041, b)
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
	Fn9252(m, c, 9338171, b+48)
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
	D = 9357320
u:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	Fn9252(m, c, 9326252, b+16)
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
	Fn9252(m, c, 9309560, b - -64)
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
func Fn4499(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = Fn27163(m, ao)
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
	Fn4497(m, b, 0)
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
	S = Fn11852(m, c+40, 0, 8569544, c)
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
	Z = Fn27164(m, X, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	ab = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Fn9443(m, ab)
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
	N = Fn11852(m, c+44, 0, 8960209, c+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	K = Fn11852(m, c+44, 0, 8960221, c+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 9021567
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 9020437
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 9120076
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 9019701
	goto c
a:
	return 0
x:
	Fn27143(m, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto y
z:
	U = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Fn9443(m, U)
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
	Fn4470(m, ae, l0, l, n, 0, 8977092, 664)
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
	Fn27143(m, A)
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
	Fn4470(m, ar, l0, i, o, 0, 8977092, 696)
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
func Fn4770(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, z, A, g, B, C, c, e, D, h, E, F, G, H int32
	var I, i, J, K, d, L, N, j, O, P, Q, R, k, S, T, U int32
	var l, V, W, X, Y, n, Z, aa, ab, ac, o, p, ad, ae, q, af int32
	var ag, r, ah, ai, aj, s, ak, al, am, an, t, u, ao, f, ap, aq int32
	var ar, as, at, v, au, av, aw, ax, ay, w, az, aA, aB, aC, aD int32
	_, _, _, _, _, _, _, _, _, _, _, _ = E, J, O, S, V, Z, ad, af, am, aq, ax, aA
	x = m.G0
	b = x - 80
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b - -64
	z = Fn9565(m, y, 8720096, b+48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(g)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	c = g - C
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto f
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if G != 1 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+228)))
	if H&128 != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[39]))
	i = 0
	J = Fn10008(m, I, i, 8668135, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
a:
	return
f:
	D = *(*int32)(unsafe.Add(a, _consts[39]))
	h = 0
	E = Fn10008(m, D, h, 8490653, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if d != 8192 {
		goto g
	}
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if Q != 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[39]))
	k = 0
	S = Fn10008(m, R, k, 8728443, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
d:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+228)))
	if X&64 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 1
	Fn11326(m, e+36, 3603, b+68)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ac == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(r)+229)))
	if ah&1 == 0 {
		t = r
		goto e
	}
	ai = Fn4885(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai != -1 {
		t = s
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int32)(unsafe.Add(a, _consts[42]))
	am = Fn10008(m, al, 0, 8787984, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
j:
	U = *(*int32)(unsafe.Add(a, _consts[39]))
	l = 0
	V = Fn10008(m, U, l, 9191391, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
g:
	if d != 4096 {
		goto j
	}
	L = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if L != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[39]))
	j = 0
	O = Fn10008(m, N, j, 8728299, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
h:
	Y = *(*int32)(unsafe.Add(a, _consts[39]))
	n = 0
	Z = Fn10008(m, Y, n, 8780131, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
i:
	o = *(*int32)(unsafe.Add(a, _consts[39]))
	if d == 4096 {
		goto k
	}
	q = 0
	af = Fn10008(m, o, q, 8914756, q)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
k:
	p = 0
	ad = Fn10008(m, o, p, 8914940, p)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	u = t + 36
	Fn11326(m, u, 3604, b+68)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if f != 0 {
		goto l
	}
	Fn11326(m, u, 3605, b+76)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(v)+228)))
	av = au | 2
	*(*uint16)(unsafe.Add(a, uint32(v)+228)) = uint16(av)
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = Fn4823(m, aw, b+68)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	az = *(*int32)(unsafe.Add(a, _consts[39]))
	aA = Fn10008(m, az, 0, 8580673, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn9443(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	ap = *(*int32)(unsafe.Add(a, _consts[39]))
	aq = Fn10008(m, ap, 0, 8580673, b+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5253(m *base.Module, l0 int32, l1 int32) {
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
	P = Fn5550(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P < 0 {
		goto k
	}
	S = Fn5311(m, l0, l1, b, 9068205, c, c+4, 0, c+8)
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
	Z = Fn5451(m, b, i, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if 0 <= Z {
		goto d
	}
	Fn9443(m, i)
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
	Fn8929(m, t, 1, 9290046, t)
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
	Fn5017(m, b)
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
	Fn9443(m, i)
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
	j = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ae = Fn5519(m, l0, l1, b, 0, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
e:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = Fn5554(m, b)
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
	y = 9123169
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
	Fn9443(m, j)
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
func Fn5254(m *base.Module, l0 int32, l1 int32) {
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
	P = Fn5550(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P < 0 {
		goto k
	}
	S = Fn5311(m, l0, l1, b, 9068205, c, c+4, 0, c+8)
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
	Z = Fn5451(m, b, i, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if 0 <= Z {
		goto d
	}
	Fn9443(m, i)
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
	Fn8929(m, t, 1, 9289994, t)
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
	Fn5017(m, b)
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
	Fn9443(m, i)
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
	j = Fn5463(m, b, c+12)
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
	Fn11750(m, b+136, d)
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
	ae = Fn5522(m, l0, l1, b, 0, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
e:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = Fn5554(m, b)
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
	y = 9123169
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
	Fn9443(m, j)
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
func Fn5313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, aM, g, L, N, O, h, i, P, aN, Q, aO, R, j, S, k int32
	var T, aP, l, n, U, V, o, p, W, aQ, X, aR, Y, q, Z, r int32
	var aa, aS, s, t, ab, ac, u, v, ad, aT, ae, aU, af, w, ag, x int32
	var ah, aV, ai, aj, ak, al, y, z, am, aW, an, aX, ao, A, ap, B int32
	var aY, aZ, aq, e, a0, f, a1, a2, a3, a4, d, a5, a6, ar, a7, as int32
	var a8, at, a9, ba, bb, bc, bd, be, bf, au, bg, bh, bi, C, av, aw int32
	var ax, D, E, ay, bj, az, bk, aA, F, aB, G, aC, bl, aD, aE, aF int32
	var aG, H, I, aH, bm, aI, bn, aJ, J, aK, K, bo, bp, aL, bq, br int32
	var bs, bt, b int32
	c = 0
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aM != 6 {
		b = c
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if L == 4 {
		goto m
	}
	l = L
	n = g
n:
	if l == 5 {
		goto o
	}
	s = l
	t = n
p:
	if s == 4 {
		goto q
	}
	ai = t
	aj = s
r:
	if aj != 6 {
		b = c
		goto b
	}
	ak = ai + 16
	al = 8501267
	if ak == al {
		goto s
	}
	y = ak
	z = al
	am = 6
t:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[44]))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[44]))))
	if an == ao {
		goto u
	}
	B = an - ao
e:
	if l1 < 2 {
		b = c
		goto b
	}
	if B != 0 {
		b = c
		goto b
	}
	Fn5445(m, l0, l1, 9023495, 6)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn5446(m, l0, 9038984, 6)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	aq = l1 - 1
	e = l2 + 16
v:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if a0 == 6 {
		goto w
	}
	a3 = Fn11655(m, e)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	d = a3
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn5446(m, l0, d+16, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ar&64 != 0 {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	as = a7 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto d
	}
	if ar&128 != 0 {
		goto x
	}
	Fn9443(m, d)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
d:
	at = aq - 1
	if at != 0 {
		aq = at
		e = e + 16
		goto v
	}
c:
	b = l0
b:
	return b
y:
	if 2 <= l1 {
		goto z
	}
	Fn5445(m, l0, l1, 9023495, 6)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn5446(m, l0, 9092288, 5)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto c
A:
	if l1 < 2 {
		b = c
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if bb != 6 {
		b = c
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if bd == 0 {
		b = c
		goto b
	}
	Fn5445(m, l0, l1, 9023495, 6)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn5446(m, l0, 9126529, 4)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(au)+12))
	Fn5446(m, l0, au+16, bg)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto c
B:
	Fn5445(m, l0, l1, 9023495, 6)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn5446(m, l0, 9082797, 4)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto c
m:
	N = g + 16
	O = 8711526
	if N == O {
		goto C
	}
	h = N
	i = O
	P = 4
D:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[44]))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[44]))))
	if Q == R {
		goto E
	}
	k = Q - R
g:
	if k == 0 {
		goto B
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	aP = *(*int32)(unsafe.Add(a, uint32(T)+12))
	l = aP
	n = T
	goto n
C:
	k = 0
	goto g
F:
	k = 0
	goto g
E:
	j = 1
	S = P - j
	if S != 0 {
		h = h + j
		i = i + j
		P = S
		goto D
	}
	goto F
o:
	U = n + 16
	V = 8740090
	if U == V {
		goto G
	}
	o = U
	p = V
	W = 5
H:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[44]))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[44]))))
	if X == Y {
		goto I
	}
	r = X - Y
h:
	if r == 0 {
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	aS = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	s = aS
	t = aa
	goto p
G:
	r = 0
	goto h
J:
	r = 0
	goto h
I:
	q = 1
	Z = W - q
	if Z != 0 {
		o = o + q
		p = p + q
		W = Z
		goto H
	}
	goto J
q:
	ab = t + 16
	ac = 8938594
	if ab == ac {
		goto K
	}
	u = ab
	v = ac
	ad = 4
L:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[44]))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[44]))))
	if ae == af {
		goto M
	}
	x = ae - af
i:
	if x == 0 {
		goto A
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	aV = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = ah
	aj = aV
	goto r
K:
	x = 0
	goto i
N:
	x = 0
	goto i
M:
	w = 1
	ag = ad - w
	if ag != 0 {
		u = u + w
		v = v + w
		ad = ag
		goto L
	}
	goto N
s:
	B = 0
	goto e
O:
	B = 0
	goto e
u:
	A = 1
	ap = am - A
	if ap != 0 {
		y = y + A
		z = z + A
		am = ap
		goto t
	}
	goto O
a:
	return 0
w:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a1&64 != 0 {
		d = f
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = a2 + 1
	d = f
	goto f
x:
	Fn28045(m, d)
	a = m.M
	goto d
z:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if bi != 6 {
		b = c
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	av = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if av == 4 {
		goto P
	}
	aD = C
	aE = av
Q:
	if aE != 5 {
		b = c
		goto b
	}
	aF = aD + 16
	aG = 8964766
	if aF == aG {
		goto R
	}
	H = aF
	I = aG
	aH = 5
S:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[44]))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[44]))))
	if aI == aJ {
		goto T
	}
	K = aI - aJ
j:
	if K != 0 {
		b = c
		goto b
	}
U:
	Fn5445(m, l0, l1, 9023495, 6)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn5446(m, l0, 9092288, 5)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	Fn5446(m, l0, aL+16, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto c
P:
	aw = C + 16
	ax = 8964767
	if aw == ax {
		goto V
	}
	D = aw
	E = ax
	ay = 4
W:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[44]))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[44]))))
	if az == aA {
		goto X
	}
	G = az - aA
k:
	if G == 0 {
		goto U
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aD = aC
	aE = bl
	goto Q
V:
	G = 0
	goto k
Y:
	G = 0
	goto k
X:
	F = 1
	aB = ay - F
	if aB != 0 {
		D = D + F
		E = E + F
		ay = aB
		goto W
	}
	goto Y
R:
	K = 0
	goto j
l:
	K = 0
	goto j
T:
	J = 1
	aK = aH - J
	if aK != 0 {
		H = H + J
		I = I + J
		aH = aK
		goto S
	}
	goto l
	goto l
}
func Fn5354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, bb, b, bc, bd, be, ap, N, aq, O, ar, bf, as, at, i, h int32
	var j, k, bg, bh, f, au, P, bi, w, bj, av, aw, ax, Q, l, R int32
	var n, S, bk, bl, T, ay, az, aA, y, z, bm, bn, bo, aB, aC, U int32
	var o, V, p, W, bp, bq, X, aD, aE, aF, A, B, br, bs, bt, aG int32
	var aH, aI, Y, q, Z, r, aa, bu, bv, ab, aJ, aK, aL, C, D, bw int32
	var bx, by, aM, aN, ac, s, ad, t, ae, bz, bA, af, aO, aP, aQ, E int32
	var F, bB, bC, bD, aR, bE, bF, aS, bG, bH, aT, aU, ag, u, ah, v int32
	var ai, bI, bJ, aj, aV, aW, aX, G, H, bK, bL, bM, aY, bN, aZ, a0 int32
	var ak, al, a1, bO, a2, bP, a3, am, a4, an, a5, bQ, bR, c, d, e int32
	var a6, a7, bS, a8, a9, ba, I, J, x, K, L, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, ao int32
	g = 0
	bb = m.G0
	b = bb - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	bd = Fn9565(m, bc, 8994925, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	if bd == -1 {
		ao = -1
		goto k
	}
	ap = 1
	N = -1
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aq == 0 {
		I = ap
		J = g
		x = g
		K = N
		L = g
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if ar == 0 {
		I = ap
		J = g
		x = g
		K = N
		L = g
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(O)+16))
	as = g
	at = ar
	i = g
	h = N
	j = g
	k = bf
n:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if bg&4 != 0 {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)+20))
	f = bh
	au = k + 24
p:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if P == 0 {
		c = i
		d = h
		e = j
		goto a
	}
	if f != 0 {
		goto q
	}
	if P != 6 {
		c = i
		d = h
		e = j
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	bN = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if bN != 7 {
		c = i
		d = h
		e = j
		goto a
	}
	aZ = aY + 16
	a0 = 9020930
	if aZ == a0 {
		goto r
	}
	ak = aZ
	al = a0
	a1 = 7
s:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+uint32(_consts[44]))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[44]))))
	if a2 == a3 {
		goto t
	}
	an = a2 - a3
l:
	if an != 0 {
		c = i
		d = h
		e = j
		goto a
	}
	a5 = k
u:
	bQ = Fn11668(m, a5)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	c = 0
	d = h
	e = bQ
a:
	a6 = at - 1
	if a6 != 0 {
		as = f
		at = a6
		i = c
		h = d
		j = e
		k = au
		goto n
	}
	if c == 0 {
		goto m
	}
	if 0 < d {
		goto m
	}
	a7 = 0
	Fn8929(m, a7, 2, 9207737, a7)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	ao = -1
k:
	m.G0 = b + 48
	return ao
b:
	return 0
c:
	Fn5445(m, b+32, I, 9014823, 5)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn5485(m, b+32, bU, bV, l1, l4)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	if J != 0 {
		goto v
	}
	if L&1 == 0 {
		goto e
	}
	Fn5446(m, b+32, 9020930, 7)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
e:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l2))) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l3))) = b2
	ao = 0
	goto k
o:
	f = as
	au = k + 16
	goto p
q:
	if P == 10 {
		goto w
	}
	w = k
x:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	switch bj - 2 {
	case 0:
		goto y
	default:
		c = i
		d = h
		e = j
		goto a
	case 2:
		goto z
	case 5:
		goto A
	}
w:
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	w = bi + 8
	goto x
A:
	aT = 9020930
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	if aU != 0 {
		goto B
	}
	aX = aT
C:
	G = aX
	H = 0
f:
	bK = Fn27873(m, H)
	a = m.M
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	bM = Fn27873(m, bL)
	a = m.M
	if bK-bM == 0 {
		a5 = w
		goto u
	}
	c = i
	d = h
	e = j
	goto a
d:
	aR = f + 16
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if bE == 4 {
		goto D
	}
	aS = 0
	bG = Fn11642(m, w, aS)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	c = aR
	d = bG
	e = aS
	goto a
z:
	aG = f + 16
	aH = 9030824
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if aI != 0 {
		goto E
	}
	aL = aH
F:
	C = aL
	D = 0
g:
	bw = Fn27873(m, D)
	a = m.M
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	by = Fn27873(m, bx)
	a = m.M
	if bw-by == 0 {
		goto d
	}
	aM = 9030819
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if aN != 0 {
		goto G
	}
	aQ = aM
H:
	E = aQ
	F = 0
h:
	bB = Fn27873(m, F)
	a = m.M
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	bD = Fn27873(m, bC)
	a = m.M
	if bB-bD != 0 {
		c = i
		d = h
		e = j
		goto a
	}
	goto d
y:
	av = f + 16
	aw = 9015224
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if ax != 0 {
		goto I
	}
	aA = aw
J:
	y = aA
	z = 0
i:
	bm = Fn27873(m, z)
	a = m.M
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	bo = Fn27873(m, bn)
	a = m.M
	if bm-bo == 0 {
		goto d
	}
	aB = 9014252
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if aC != 0 {
		goto K
	}
	aF = aB
L:
	A = aF
	B = 0
j:
	br = Fn27873(m, B)
	a = m.M
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	bt = Fn27873(m, bs)
	a = m.M
	if br-bt == 0 {
		goto d
	}
	c = i
	d = h
	e = j
	goto a
I:
	Q = f + 17
	l = aw
	R = 1
	n = ax
M:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if S == 0 {
		y = l
		z = n
		goto i
	}
	if R == 0 {
		y = l
		z = n
		goto i
	}
	if n != S {
		goto N
	}
O:
	T = 1
	ay = l + T
	az = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if az != 0 {
		Q = Q + T
		l = ay
		R = R - T
		n = az
		goto M
	}
	aA = ay
	goto J
N:
	bk = Fn27873(m, n)
	a = m.M
	bl = Fn27873(m, S)
	a = m.M
	if bk != bl {
		y = l
		z = n
		goto i
	}
	goto O
K:
	U = f + 17
	o = aB
	V = 1
	p = aC
P:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if W == 0 {
		A = o
		B = p
		goto j
	}
	if V == 0 {
		A = o
		B = p
		goto j
	}
	if p != W {
		goto Q
	}
R:
	X = 1
	aD = o + X
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aE != 0 {
		U = U + X
		o = aD
		V = V - X
		p = aE
		goto P
	}
	aF = aD
	goto L
Q:
	bp = Fn27873(m, p)
	a = m.M
	bq = Fn27873(m, W)
	a = m.M
	if bp != bq {
		A = o
		B = p
		goto j
	}
	goto R
E:
	Y = f + 17
	q = aH
	Z = 3
	r = aI
S:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aa == 0 {
		C = q
		D = r
		goto g
	}
	if Z == 0 {
		C = q
		D = r
		goto g
	}
	if r != aa {
		goto T
	}
U:
	ab = 1
	aJ = q + ab
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aK != 0 {
		Y = Y + ab
		q = aJ
		Z = Z - ab
		r = aK
		goto S
	}
	aL = aJ
	goto F
T:
	bu = Fn27873(m, r)
	a = m.M
	bv = Fn27873(m, aa)
	a = m.M
	if bu != bv {
		C = q
		D = r
		goto g
	}
	goto U
G:
	ac = f + 17
	s = aM
	ad = 3
	t = aN
V:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ae == 0 {
		E = s
		F = t
		goto h
	}
	if ad == 0 {
		E = s
		F = t
		goto h
	}
	if t != ae {
		goto W
	}
X:
	af = 1
	aO = s + af
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aP != 0 {
		ac = ac + af
		s = aO
		ad = ad - af
		t = aP
		goto V
	}
	aQ = aO
	goto H
W:
	bz = Fn27873(m, t)
	a = m.M
	bA = Fn27873(m, ae)
	a = m.M
	if bz != bA {
		E = s
		F = t
		goto h
	}
	goto X
D:
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	c = aR
	d = bF
	e = 0
	goto a
B:
	ag = f + 17
	u = aT
	ah = 6
	v = aU
Y:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ai == 0 {
		G = u
		H = v
		goto f
	}
	if ah == 0 {
		G = u
		H = v
		goto f
	}
	if v != ai {
		goto Z
	}
aa:
	aj = 1
	aV = u + aj
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if aW != 0 {
		ag = ag + aj
		u = aV
		ah = ah - aj
		v = aW
		goto Y
	}
	aX = aV
	goto C
Z:
	bI = Fn27873(m, v)
	a = m.M
	bJ = Fn27873(m, ai)
	a = m.M
	if bI != bJ {
		G = u
		H = v
		goto f
	}
	goto aa
r:
	an = 0
	goto l
ab:
	an = 0
	goto l
t:
	am = 1
	a4 = a1 - am
	if a4 != 0 {
		ak = ak + am
		al = al + am
		a1 = a4
		goto s
	}
	goto ab
m:
	if c != 0 {
		I = 3
		J = 1
		x = c
		K = d
		L = e
		goto c
	}
	a8 = 1
	if e&a8 != 0 {
		goto ac
	}
	a9 = a8
ad:
	ba = 0
	I = a9
	J = ba
	x = ba
	K = d
	L = e
	goto c
ac:
	a9 = 2
	goto ad
v:
	bX = Fn28022(m, x)
	a = m.M
	Fn5446(m, b+32, x, bX)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	Fn5481(m, b+32, K)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn6843(m *base.Module, l0 int32, l1 int32) {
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
	C = Fn9565(m, B, 8580701, c+-48)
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
	L = Fn8017(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	l = Fn8022(m, c+-12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Q = Fn8023(m, l, c+-32, k+P, c+-12)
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
	g = Fn8022(m, c+-12)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Y = Fn8023(m, g, c+-32, k+X, c+-12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto c
	}
	Fn8021(m, c+-12, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(i)))
	e = Fn9464(m)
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
	Fn9443(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	Fn11805(m, c+-32)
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
	Fn8018(m, af)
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
	ak = *(*int32)(unsafe.Add(a, _consts[45]))
	al = Fn10008(m, ak, 0, 8541100, b)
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
	Fn8018(m, U)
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
func Fn7198(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, C, W, D, X, E, Y, Z, b, F, G, H, aa, g, ab, I int32
	var ac, ad, ae, af, ag, d, ah, e, ai, aj, ak, J, k, f, al, K int32
	var L, am, n, an, ao, N, ap, O, c, aq, P, Q, ar, l, as, R int32
	var at, au, o, av, h, p, i, aw, ax, q, r, ay, S, az, s, t int32
	var aA, T, u, aB, j, U, aC, aD, v, w, aE, V, aF, x, y, z int32
	var A, aG int32
	var aH, aI, aJ int64
	B = 0
	C = 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if W != C {
		goto h
	}
	E = l0 + 48
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y == 10 {
		goto i
	}
	b = E
j:
	F = 1
	G = 6
	H = 9
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aa != 7 {
		x = G
		y = b
		z = H
		A = F
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 2 <= uint32(ab) {
		goto k
	}
l:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	d = ag
m:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ah == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ai&4 != 0 {
		goto n
	}
	if e == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = 24
	O = e
	c = ak + e*J - J
o:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if aq == 0 {
		goto p
	}
	aI = *(*int64)(unsafe.Add(a, uint32(c)))
	Q = c + 8
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(l1))) = aI
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	as = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if as != 0 {
		o = l
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+16)))
	at = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if R != at-1 {
		o = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = R
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	o = au
e:
	Fn11315(m, o, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
q:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	p = h + 32
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aw&4 != 0 {
		goto r
	}
	if i != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
f:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aB != 10 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if U == 1 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U - 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(v)+12))
	V = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	if V&65280 == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aF + 1
a:
	return
c:
	Fn9530(m, z, A, 0, x, y)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	return
h:
	D = 1
	Fn9529(m, D, D)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		x = 0
		y = B
		z = C
		A = B
		goto c
	}
b:
	return
i:
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	b = Z + 8
	goto j
k:
	I = Fn11286(m, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ad&64 != 0 {
		d = I
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ae - 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if af != 7 {
		x = G
		y = b
		z = H
		A = F
		goto c
	}
	goto l
u:
	k = e
	f = aj + e<<4 - 16
v:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if al == 0 {
		goto w
	}
	aH = *(*int64)(unsafe.Add(a, uint32(f)))
	L = f + 8
	am = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(l1))) = aH
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	an = *(*int32)(unsafe.Add(a, uint32(n)+36))
	if k == an {
		goto x
	}
	N = n
y:
	Fn11314(m, N, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto q
n:
	if e == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	goto u
w:
	K = k - 1
	if K != 0 {
		k = K
		f = f - 16
		goto v
	}
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = k - 1
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	N = ao
	goto y
p:
	P = O - 1
	if P != 0 {
		O = P
		c = c - 24
		goto o
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(p))) = u
	goto f
g:
	u = i
	goto d
s:
	az = *(*int32)(unsafe.Add(a, uint32(h)+16))
	s = 0
	t = az + 8
z:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aA != 0 {
		u = s
		goto d
	}
	T = s + 1
	if i != T {
		s = T
		t = t + 24
		goto z
	}
	goto g
A:
	ax = *(*int32)(unsafe.Add(a, uint32(h)+16))
	q = 0
	r = ax + 8
B:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ay != 0 {
		u = q
		goto d
	}
	S = q + 1
	if i != S {
		q = S
		r = r + 16
		goto B
	}
	goto g
r:
	if i != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto f
t:
	aJ = *(*int64)(unsafe.Add(a, uint32(j)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(l1))) = aJ
	Fn9486(m, j)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	return
}
func Fn7231(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		F = 8773002
		r = 5645
		s = j
		goto l
	default:
	}
	D = 1
	E = 0
m:
	F = 9227550
	r = E
	s = D
l:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25554304
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25554256
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 40
	ar = Fn9565(m, C, F, b+16)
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
	aA = Fn11261(m)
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
	ba = Fn11307(m, a9, h, f)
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
		L = 8710982
	}
S:
	c = L
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn9537(m, t+1, 8678550, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto d
Q:
	L = 8705109
	goto S
E:
	c = 8780740
	goto a
D:
	c = 8800673
	goto a
L:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	c = 8493992
	goto a
P:
	c = 8896023
	goto a
O:
	c = 8891287
	goto a
I:
	c = 8414685
	goto a
N:
	c = 8839066
	goto a
M:
	c = 8839331
	goto a
K:
	c = 8869551
	goto a
H:
	c = 8758555
	goto a
G:
	c = 8494133
	goto a
F:
	c = 8459864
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
	aU = Fn11292(m, aT, e, f)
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
	aN = Fn28009(m, n+16, e+16, ab)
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
func Fn7552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		e = 23013360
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
	e = 23014384
	j = 128
	goto c
j:
	e = 23013872
	j = 128
	goto c
i:
	if l0 == 127 {
		a = b
		goto a
	}
	e = 23012848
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
	r = 23012840
	h = 23012736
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
	n = 23012728
	f = 23012624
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
func Fn7754(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, aa, c, x, ab, y, ac, n, ad, ae, z, A, af, B, C, D int32
	var E, ag, d, ah, ai, aj, ak, al, e, F, G, am, o, f, b, an int32
	var H, I, ao, J, ap, aq, p, q, ar, K, r, L, j, k, as, N int32
	var at, au, O, s, P, t, g, av, l, Q, aw, ax, R, ay, S, az int32
	var aA, aB, aC, T, aD, U, V, aE, u, h, i, aF, W, aG, v, aH int32
	var X, aI, Y, aJ, aK, aL, Z, aM, aN, aO int32
	_, _, _ = ao, ap, aM
	w = 0
	aa = m.G0
	c = aa - 16
	m.G0 = c
	x = 1
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ab != x {
		goto m
	}
	n = l0 + 48
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ad == 6 {
		goto n
	}
	z = 1
	A = Fn9547(m, n, z)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if A != 0 {
		d = A
		goto f
	}
	B = n
	C = 9
	D = z
	E = 4
o:
	Fn9530(m, C, D, 0, E, B)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	return
f:
	ah = Fn11261(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	aj = Fn11261(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if d == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(al) < 3 {
		goto b
	}
	e = d + 17
	F = 36
	G = Fn28014(m, e, F)
	a = m.M
	am = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if am == F {
		goto p
	}
	o = 0
q:
	if o == 0 {
		goto b
	}
	f = o - e
	b = Fn9490(m, f&-8+24)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	H = b + 16
	if f != 0 {
		goto r
	}
s:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(f+H))) = uint8(I)
	ao = 25564048
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if J == I {
		goto t
	}
	p = J
u:
	q = *(*int32)(unsafe.Add(a, _consts[46]))
	ar = *(*int32)(unsafe.Add(a, _consts[47]))
	K = *(*int32)(unsafe.Add(a, uint32(q+(ar|p)<<2)))
	if K == -1 {
		goto v
	}
	r = K + q
	L = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if L == b {
		t = r
		goto h
	}
	j = r
	k = L
w:
	as = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if as != p {
		goto c
	}
	if k == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if N != at {
		goto c
	}
	au = Fn28009(m, k+16, b+16, N)
	a = m.M
	if au == 0 {
		t = j
		goto h
	}
c:
	O = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if O == -1 {
		goto x
	}
	s = O + q
	P = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if P != b {
		j = s
		k = P
		goto w
	}
	t = s
h:
	g = t
i:
	if g == 0 {
		goto d
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if av != 13 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if Q == 0 {
		goto j
	}
	aw = m.T0[Q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto j
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if R&64 != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	S = ay - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto b
	}
	if R&128 != 0 {
		goto y
	}
	Fn9443(m, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	Fn9578(m, l1, 8635665, 4)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn9582(m, l1, 8828486, 8, 8641315)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn9584(m, l1, 8524441, 7, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto g
m:
	y = 1
	Fn9529(m, y, y)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		B = w
		C = x
		D = w
		E = 0
		goto o
	}
a:
	return
n:
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	d = ae
	goto f
j:
	T = 0
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(aD) < 3 {
		v = T
		goto k
	}
	U = 36
	V = Fn28014(m, e, U)
	a = m.M
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aE == U {
		goto z
	}
	u = 0
A:
	if u == 0 {
		v = T
		goto k
	}
	h = u - e
	i = Fn9490(m, h&-8+24)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	W = i + 16
	if h != 0 {
		goto B
	}
C:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(h+W))) = uint8(aG)
	v = i
k:
	Fn9581(m, l1, 8635665, 4, v)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if X&64 != 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = aI - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		goto e
	}
	if X&128 != 0 {
		goto D
	}
	Fn9443(m, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
e:
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn9582(m, l1, 8828486, 8, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if Z != 0 {
		goto E
	}
l:
	Fn9584(m, l1, 8524441, 7, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto g
p:
	o = G
	goto q
r:
	base.MemoryCopy(m, H, e, f)
	goto s
t:
	ap = Fn11774(m, b)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = aq
	goto u
v:
	g = 0
	goto i
x:
	g = 0
	goto i
y:
	Fn28045(m, b)
	a = m.M
	goto b
z:
	u = V
	goto A
B:
	base.MemoryCopy(m, W, e, h)
	goto C
D:
	Fn28045(m, b)
	a = m.M
	goto e
E:
	aM = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn7895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, g, N, y, z, n, o, p, A, B, C, q, D, r, h, O int32
	var E, P, d, Q, F, G, i, R, H, S, b, T, s, t, c, e int32
	var U, u, v, I, J, w, x, V, j, W, X, k, Y, Z, f, aa int32
	var K, ab, ac, L int32
	if 1 < uint32(l1) {
		goto e
	}
	if l1 != 0 {
		goto f
	}
g:
	h = Fn9490(m, l1&-8+24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	E = h + 16
	if l1 != 0 {
		goto h
	}
i:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+E))) = uint8(P)
	return h
b:
	return L
j:
	if g == 0 {
		goto k
	}
	b = Fn9493(m, g, 11, l1&-8+24)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g*11 + l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	s = l0 + l1
	t = b + 16
	c = l0
	e = t
l:
	U = int32(*(*int8)(unsafe.Add(a, _consts[48])))
	u = Fn28008(m, c, U, s-c)
	a = m.M
	if u != 0 {
		goto m
	}
	if uint32(c) < uint32(s) {
		goto n
	}
	x = e
o:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(V)
	j = x - t
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if W&64 != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if X != 1 {
		goto c
	}
	k = Fn9495(m, b, 1, j, 24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	Z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = Z & -513
	return k
e:
	l = l0
	g = 0
p:
	N = int32(*(*int8)(unsafe.Add(a, _consts[48])))
	y = Fn28008(m, l, N, l0+l1-l)
	a = m.M
	if y == 0 {
		goto j
	}
	z = 1
	l = y + z
	g = g + z
	goto p
q:
	d = Fn9490(m, 32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	F = 12
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F
	G = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	base.MemoryCopy(m, d+16, int32(9273714), F)
	*(*uint8)(unsafe.Add(a, uint32(d+28))) = uint8(G)
	L = d
	goto b
f:
	n = 0
	if l1 == n {
		r = n
		goto d
	}
	o = l0
	p = 23084315
	A = l1
r:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if B == C {
		goto s
	}
	r = B - C
d:
	if r == 0 {
		goto q
	}
	goto g
s:
	q = 1
	D = A - q
	if D != 0 {
		o = o + q
		p = p + q
		A = D
		goto r
	}
	r = n
	goto d
a:
	return 0
h:
	base.MemoryCopy(m, E, l0, l1)
	goto i
k:
	i = Fn9490(m, l1&-8+24)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	H = i + 16
	if l1 != 0 {
		goto t
	}
u:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+H))) = uint8(S)
	return i
t:
	base.MemoryCopy(m, H, l0, l1)
	goto u
m:
	v = u - c
	if v != 0 {
		goto v
	}
w:
	I = e + v
	J = 12
	base.MemoryCopy(m, I, int32(9273714), J)
	c = u + 1
	e = I + J
	goto l
v:
	base.MemoryCopy(m, e, c, v)
	goto w
n:
	w = s - c
	if w != 0 {
		goto x
	}
y:
	x = e + w
	goto o
x:
	base.MemoryCopy(m, e, c, w)
	goto y
c:
	f = Fn9490(m, j&-8+24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	K = j + 1
	if K != 0 {
		goto z
	}
A:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ab&64 != 0 {
		L = f
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac - 1
	return f
z:
	base.MemoryCopy(m, f+16, t, K)
	goto A
}
func Fn8011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	C = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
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
	D = Fn8012(m, l0, i, b+12, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto e
	}
	d = Fn9464(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = J
	K = int32(*(*uint16)(unsafe.Add(a, _consts[51])))
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	L = *(*int32)(unsafe.Add(a, _consts[52]))
	N = Fn11508(m, l2, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 265
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	P = *(*int32)(unsafe.Add(a, _consts[52]))
	Q = Fn11508(m, l3, P)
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
	e = Fn9465(m)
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
	T = Fn10036(m, i, b+96, b+80, 4, b+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn11805(m, b+96)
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
	Fn9652(m, ag, y, c+16, ah)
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
	Fn9443(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	Fn11805(m, b - -64)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn11805(m, v)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn11805(m, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn11805(m, b+16)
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
	Fn8929(m, o, 2, 8868952, o)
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
	Fn8929(m, u, 2, 8652627, u)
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
	Fn11641(m, b+80)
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
	ac = Fn11642(m, v, 0)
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
	Fn8929(m, x, 2, 8868952, x)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto o
p:
	Fn28045(m, c)
	a = m.M
	goto b
}
func Fn8911(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a4, b, a5, a6, ae, L, af, a7, a8, ag, N, u, O, ah, ai, aj int32
	var v, ak, al, am, w, an, ao, ap, aq, x, ar, d, c, e, o, a9 int32
	var y, z, P, Q, as, R, at, au, S, p, q, r, h, i, j, A int32
	var B, av, aw, T, ax, ay, az, C, D, ba, bb, U, bc, aA, bd, be int32
	var aB, aC, bf, bg, E, bh, bi, V, aD, aE, bj, bk, bl, bm, W, aF int32
	var aG, bn, bo, bp, F, aH, aI, bq, br, bs, aJ, X, aK, bt, bu, bv int32
	var aL, bw, f, G, bx, aM, by, bz, aN, bA, k, aO, aP, Y, l, Z int32
	var s, aQ, aa, aR, aS, H, I, aT, aU, bB, aV, bC, bD, aW, aX, ab int32
	var n, ac, t, aY, ad, aZ, a0, J, K, a1, a2, bE, a3, g int32
	_ = bb
	a4 = m.G0
	b = a4 - 16432
	m.G0 = b
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a5 != 46 {
		goto k
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if a6 != 0 {
		goto k
	}
	ae = b + 4112
	L = *(*int32)(unsafe.Add(a, _consts[53]))
	if ae == 0 {
		goto n
	}
	a7 = Fn28022(m, L)
	a = m.M
	if 4096 < uint32(a7+1) {
		goto o
	}
	a8 = Fn28016(m, ae, L)
	a = m.M
	ag = a8
p:
	N = ag
l:
	if N != 0 {
		goto q
	}
k:
	u = b + 4112
	O = 4095
	if (u^l0)&3 != 0 {
		goto r
	}
	if l0&3 == 0 {
		goto s
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = uint8(ah)
	if ah == 0 {
		goto t
	}
	ai = b + 4113
	aj = 4094
	v = l0 + 1
	if v&3 == 0 {
		d = ai
		c = v
		e = aj
		o = 1
		goto e
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = uint8(ak)
	if ak == 0 {
		h = ai
		i = v
		j = aj
		goto b
	}
	al = b + 4114
	am = 4093
	w = l0 + 2
	if w&3 == 0 {
		d = al
		c = w
		e = am
		o = 1
		goto e
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint8(an)
	if an == 0 {
		h = al
		i = w
		j = am
		goto b
	}
	ao = 3
	ap = b + 4115
	aq = 4092
	x = l0 + ao
	if x&ao == 0 {
		d = ap
		c = x
		e = aq
		o = 1
		goto e
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uint8(ar)
	if ar == 0 {
		h = ap
		i = x
		j = aq
		goto b
	}
	d = b + 4116
	c = l0 + 4
	e = 4091
	o = 1
e:
	if o == 0 {
		C = d
		D = c
		goto f
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a9 == 0 {
		p = d
		q = c
		r = e
		goto g
	}
	if uint32(e) < 4 {
		p = d
		q = c
		r = e
		goto g
	}
	y = d
	z = c
	P = e
u:
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	as = -2139062144
	if (16843008-Q|Q)&as != as {
		h = y
		i = z
		j = P
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q
	R = 4
	at = y + R
	au = z + R
	S = P - R
	if 3 < uint32(S) {
		y = at
		z = au
		P = S
		goto u
	}
	p = at
	q = au
	r = S
g:
	if r == 0 {
		C = p
		D = q
		goto f
	}
	h = p
	i = q
	j = r
b:
	A = h
	B = i
	av = j
v:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aw)
	if aw == 0 {
		C = A
		D = B
		goto f
	}
	T = 1
	ax = A + T
	ay = B + T
	az = av - T
	if az != 0 {
		A = ax
		B = ay
		av = az
		goto v
	}
	C = ax
	D = ay
f:
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(ba)
	bb = Fn28022(m, D)
	a = m.M
q:
	U = -1
	bc = Fn28022(m, l1)
	a = m.M
	if 4095 < uint32(bc) {
		g = U
		goto a
	}
	aA = 0
	bd = Fn8908(m, l1, b+12320, aA, aA, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto c
	}
	if bd == 0 {
		g = U
		goto a
	}
	aB = Fn28022(m, b+12320)
	a = m.M
	aC = aB + 1
	if aC != 0 {
		goto w
	}
x:
	bf = Fn11816(m, b, b+12320)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto c
	}
	if bf == 0 {
		goto y
	}
	aH = aB
z:
	aI = 0
	bq = Fn8908(m, b+4112, b+8208, aI, aI, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto c
	}
	if bq == 0 {
		g = U
		goto a
	}
	bs = Fn28022(m, l0)
	a = m.M
	aJ = b + 8208
	X = Fn28022(m, aJ)
	a = m.M
	aK = X + aJ
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bs-1))))
	if bt == 47 {
		goto A
	}
B:
	bv = 47
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(bv)
	aL = X + 1
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(aL+(b+8208)))) = uint8(bw)
	f = aL
C:
	G = Fn28022(m, b+12320)
	a = m.M
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b+aH-1))))
	if bx != 47 {
		k = G
		goto m
	}
	aM = b + 12320 + G
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aM-1))))
	if by == 47 {
		k = G
		goto m
	}
	bz = 47
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(bz)
	aN = G + 1
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(aN+(b+12320)))) = uint8(bA)
	k = aN
m:
	aO = b + 12320
	if f == 0 {
		goto D
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))))
	if aP == 0 {
		goto E
	}
	Y = b + 8209
	l = aO
	Z = f - 1
	s = aP
F:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if s != aQ {
		H = l
		I = s
		goto h
	}
	if aQ == 0 {
		H = l
		I = s
		goto h
	}
	if Z == 0 {
		H = l
		I = s
		goto h
	}
	aa = 1
	aR = l + aa
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aS != 0 {
		Y = Y + aa
		l = aR
		Z = Z - aa
		s = aS
		goto F
	}
	H = aR
	I = 0
h:
	aT = H
	aU = I
G:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	aV = aU - bB
H:
	if aV == 0 {
		goto I
	}
	if f != k+1 {
		goto d
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(f+b)+uint32(_consts[59]))))
	if bD != 47 {
		goto d
	}
	aW = b + 12320
	if k == 0 {
		goto J
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))))
	if aX == 0 {
		goto K
	}
	ab = b + 8209
	n = aW
	ac = k - 1
	t = aX
L:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if t != aY {
		J = n
		K = t
		goto i
	}
	if aY == 0 {
		J = n
		K = t
		goto i
	}
	if ac == 0 {
		J = n
		K = t
		goto i
	}
	ad = 1
	aZ = n + ad
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if a0 != 0 {
		ab = ab + ad
		n = aZ
		ac = ac - ad
		t = a0
		goto L
	}
	J = aZ
	K = 0
i:
	a1 = J
	a2 = K
M:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	a3 = a2 - bE
N:
	if a3 != 0 {
		goto d
	}
	g = 0
a:
	m.G0 = b + 16432
	return g
n:
	af = Fn28018(m, L)
	a = m.M
	if af != 0 {
		ag = af
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = 48
	N = 0
	goto l
o:
	*(*int32)(unsafe.Add(a, _consts[35])) = 68
	N = 0
	goto l
r:
	p = u
	q = l0
	r = O
	goto g
s:
	d = u
	c = l0
	e = O
	o = 1
	goto e
t:
	h = u
	i = l0
	j = O
	goto b
c:
	return 0
w:
	base.MemoryCopy(m, b, b+12320, aC)
	goto x
d:
	g = -1
	goto a
y:
	E = Fn27808(m, b, b+8208, 4095)
	a = m.M
	if E != -1 {
		goto O
	}
P:
	bi = Fn28022(m, b)
	a = m.M
	V = Fn28010(m, b, 47, bi+1)
	a = m.M
	if V == 0 {
		goto d
	}
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(aD)
	aE = V - b
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bj == aD {
		F = aE
		goto j
	}
	bk = Fn11816(m, b, b+12320)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto c
	}
	if bk != 0 {
		F = aE
		goto j
	}
Q:
	bm = Fn28022(m, b)
	a = m.M
	W = Fn28010(m, b, 47, bm+1)
	a = m.M
	if W == 0 {
		goto d
	}
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aF)
	aG = W - b
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bn == aF {
		F = aG
		goto j
	}
	bo = Fn11816(m, b, b+12320)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto c
	}
	if bo == 0 {
		goto Q
	}
	F = aG
j:
	aH = F + 1
	goto z
O:
	if E != 0 {
		goto R
	}
S:
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(E+b))) = uint8(bh)
	goto P
R:
	base.MemoryCopy(m, b, b+8208, E)
	goto S
A:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aK-1))))
	if bu == 47 {
		f = X
		goto C
	}
	goto B
D:
	aV = 0
	goto H
E:
	aT = aO
	aU = 0
	goto G
I:
	if uint32(f) < uint32(k) {
		goto T
	}
U:
	g = 0
	goto a
T:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(f+b)+uint32(_consts[60]))))
	if bC != 47 {
		g = -1
		goto a
	}
	goto U
J:
	a3 = 0
	goto N
K:
	a1 = aW
	a2 = 0
	goto M
}
func Fn9332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn9402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = Fn9881(m, l0, l1, l2)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a - 1
}
func Fn9574(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = Fn9570(m, l1)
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
		o = 9037797
		goto d
	}
	if h&2 != 0 {
		o = 9034091
		goto d
	}
	if h&268435456 != 0 {
		goto g
	}
	r = 9034305
h:
	o = r
d:
	Fn11878(m, 0, o, i)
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
	r = 9035909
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
	t = Fn11606(m, l1)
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
	ab = *(*int32)(unsafe.Add(a, _consts[61]))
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
func Fn9930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, d, P, Q, g, R, h, i, S, v, j, k, l, w, x, y int32
	var n, z, o, e, p, q, T, U, A, V, B, c, W, C, D, E int32
	var X, F, G, Y, Z, r, aa, ab, ac, f, s, t, ad, ae, H, af int32
	var I, b, ag, J, K, L, ah, N, ai, aj, ak, al, u int32
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if O != 256 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if P != 64 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if Q != 6 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, _consts[62]))
	h = *(*int32)(unsafe.Add(a, uint32(R)+88))
	if g != h {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(a, _consts[63]))
	p = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = p + 1
	q = *(*int32)(unsafe.Add(a, _consts[64]))
	if uint32(p) < uint32(q) {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = q << 2
	U = *(*int32)(unsafe.Add(a, uint32(e)+68))
	A = Fn9491(m, U, q*112)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = A
	B = A
i:
	c = B + p*28
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 184
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967295
	W = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = W
	if l0 != 0 {
		goto j
	}
k:
	switch l2 {
	case 0, 3:
		goto l
	default:
	}
m:
	G = *(*int32)(unsafe.Add(a, _consts[63]))
	Y = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = Y | 131072
	return c
d:
	return u
a:
	ai = Fn9912(m, l0, l1, l2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai != -1 {
		u = 0
		goto d
	}
	ak = Fn9914(m, l0, l1, l2, l3)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	u = ak
	goto d
c:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if Z != 6 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aa != 7 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(r+19)))
	if ab^1112493127|(ac^1397506370) != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[63]))
	s = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = s + 1
	t = *(*int32)(unsafe.Add(a, _consts[64]))
	if uint32(s) < uint32(t) {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = t << 2
	ae = *(*int32)(unsafe.Add(a, uint32(f)+68))
	H = Fn9491(m, ae, t*112)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = H
	I = H
o:
	b = I + s*28
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 200
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967295
	ag = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	if l0 != 0 {
		goto p
	}
q:
	switch l2 {
	case 0, 3:
		goto r
	default:
		u = b
		goto d
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(g)+12))
	S = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i != S {
		goto c
	}
	v = 16
	j = 0
	if i == j {
		o = j
		goto e
	}
	k = g + v
	l = h + v
	w = i
s:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if x == y {
		goto t
	}
	o = x - y
e:
	if o != 0 {
		goto c
	}
	goto g
t:
	n = 1
	z = w - n
	if z != 0 {
		k = k + n
		l = l + n
		w = z
		goto s
	}
	o = j
	goto e
h:
	T = *(*int32)(unsafe.Add(a, uint32(e)+68))
	B = T
	goto i
b:
	return 0
j:
	C = *(*int32)(unsafe.Add(a, _consts[63]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+44))
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = D + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	E = 4
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(E)
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X
	goto k
l:
	F = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(F)
	goto m
n:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+68))
	I = ad
	goto o
p:
	J = *(*int32)(unsafe.Add(a, _consts[63]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+44))
	*(*int32)(unsafe.Add(a, uint32(J)+44)) = K + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	L = 4
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(L)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ah
	goto q
r:
	N = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(N)
	return b
}
func Fn9935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	g = Fn9490(m, f&-8+24)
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
	i = Fn9490(m, h&-8+24)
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
	j = *(*int32)(unsafe.Add(a, _consts[63]))
	p = *(*int32)(unsafe.Add(a, uint32(j)+64))
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = p + 1
	q = *(*int32)(unsafe.Add(a, _consts[64]))
	if uint32(p) < uint32(q) {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = q << 2
	T = *(*int32)(unsafe.Add(a, uint32(j)+68))
	z = Fn9491(m, T, q*112)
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
	V = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	W = Fn9923(m, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	Z = Fn9923(m, i)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	B = *(*int32)(unsafe.Add(a, _consts[63]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+56))
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = C + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	Fn11805(m, t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	ak = Fn9937(m, l0, l2, 0, l3, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	return
b:
	H = 0
	ai = Fn9866(m, H, 128, H, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto e
d:
	k = *(*int32)(unsafe.Add(a, _consts[63]))
	r = *(*int32)(unsafe.Add(a, uint32(k)+64))
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = r + 1
	s = *(*int32)(unsafe.Add(a, _consts[64]))
	if uint32(r) < uint32(s) {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = s << 2
	ad = *(*int32)(unsafe.Add(a, uint32(k)+68))
	D = Fn9491(m, ad, s*112)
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
	af = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = af
	ag = Fn9923(m, l)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	F = *(*int32)(unsafe.Add(a, _consts[63]))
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
func Fn10075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, N, w, aB, d, x, y, j, z, aC, aD, aE, aF, O, P, h int32
	var aG, aH, aI, aJ, aK, aL, k, aM, aN, Q, aO, R, S, aP, T, aQ int32
	var e, aR, l, aS, U, aT, A, B, V, W, X, n, Y, o, Z, aa int32
	var p, aU, aV, ab, aW, ac, ad, aX, ae, aY, f, aZ, q, a0, af, a1 int32
	var C, D, ag, ah, ai, r, aj, s, ak, E, al, am, F, a2, a3, a4 int32
	var an, i, G, a5, a6, H, a7, a8, ao, ap, g, a9, t, ba, aq, bb int32
	var I, J, ar, as, at, u, au, v, av, aw, bc, ax, bd, K, ay, az int32
	var aA, be, L, bf, bg, b int32
	c = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if N == 10 {
		goto n
	}
	d = l1
	x = N
	y = 0
o:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if int32(uint32(j)>>(uint(x)%32))&1 != 0 {
		b = c
		goto a
	}
	if j&29360128 == 0 {
		goto c
	}
	if x&255 != 8 {
		goto c
	}
	if j&4194304 != 0 {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if aU&32 != 0 {
		goto q
	}
	ae = Fn10051(m, p, 388)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if ae == 0 {
		goto c
	}
	f = ae
j:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	if q == f {
		b = c
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if a0&1 != 0 {
		goto r
	}
	ai = q
s:
	r = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aj = base.B2i32(r == f)
	if r == f {
		s = aj
		goto d
	}
	if r != 0 {
		ai = r
		goto s
	}
	s = aj
d:
	ak = s
t:
	if ak != 0 {
		b = c
		goto a
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if E&4096 != 0 {
		goto u
	}
v:
	if E&32768 == 0 {
		goto e
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if a4 != 8 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, _consts[66]))
	if an == 0 {
		goto f
	}
	i = an
w:
	G = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	if a5 == 8 {
		goto x
	}
	if G != 0 {
		ap = G
		goto y
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if H != 0 {
		goto z
	}
A:
	ao = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if ao != 0 {
		i = ao
		goto w
	}
f:
	ap = 0
y:
	g = ap
B:
	if g == 0 {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	if t == g {
		b = c
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if ba&1 != 0 {
		goto C
	}
	at = t
D:
	u = *(*int32)(unsafe.Add(a, uint32(at)+8))
	au = base.B2i32(u == g)
	if u == g {
		v = au
		goto g
	}
	if u != 0 {
		at = u
		goto D
	}
	v = au
g:
	av = v
E:
	if av != 0 {
		b = c
		goto a
	}
e:
	if y != 0 {
		goto F
	}
	if l2 == 0 {
		goto k
	}
	if l3 != 0 {
		b = 0
		goto a
	}
k:
	ax = *(*int32)(unsafe.Add(a, _consts[66]))
	if l2 != 0 {
		goto G
	}
	K = 0
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+32))
	if ay == K {
		L = K
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if az == 0 {
		L = K
		goto l
	}
	aA = az
H:
	be = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	L = int32(uint32(be) >> 31)
l:
	bf = Fn10064(m, E, d, L, l3)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	b = bf
a:
	return b
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	d = w + 8
	x = aB
	y = w
	goto o
p:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j&524288 != 0 {
		goto I
	}
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if O == 0 {
		goto c
	}
	P = z + 4
	h = P
J:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(h+6))))
	if aG&8 != 0 {
		goto K
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aM&32 != 0 {
		goto L
	}
	T = Fn10051(m, k, 388)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if T == 0 {
		goto h
	}
	e = T
m:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	if l == e {
		b = c
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aS&1 != 0 {
		goto M
	}
	X = l
N:
	n = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Y = base.B2i32(n == e)
	if n == e {
		o = Y
		goto i
	}
	if n != 0 {
		X = n
		goto N
	}
	o = Y
i:
	Z = o
O:
	if Z != 0 {
		b = c
		goto a
	}
h:
	aa = h + 8
	if uint32(aa) < uint32(P+O<<3) {
		h = aa
		goto J
	}
	goto c
I:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	aE = Fn10076(m, z, aD)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		return aE
	}
b:
	return 0
K:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	aK = Fn10076(m, aH, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if aK == 0 {
		goto h
	}
	b = c
	goto a
L:
	aN = *(*int32)(unsafe.Add(a, _consts[67]))
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(int32(uint32(Q-1)>>2)) < uint32(aN) {
		goto P
	}
Q:
	S = Fn10043(m, k, 0, 128)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if S != 0 {
		e = S
		goto m
	}
	goto h
P:
	aO = *(*int32)(unsafe.Add(a, _consts[61]))
	R = *(*int32)(unsafe.Add(a, uint32(aO+Q)))
	if R != 0 {
		e = R
		goto m
	}
	goto Q
M:
	U = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if U == 0 {
		goto R
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)+288))
	A = aT
	B = U - 1
S:
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	W = base.B2i32(V == e)
	if V == e {
		o = W
		goto i
	}
	if B != 0 {
		A = A + 4
		B = B - 1
		goto S
	}
	o = W
	goto i
R:
	Z = 0
	goto O
q:
	aV = *(*int32)(unsafe.Add(a, _consts[67]))
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(int32(uint32(ab-1)>>2)) < uint32(aV) {
		goto T
	}
U:
	ad = Fn10043(m, p, 0, 128)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if ad != 0 {
		f = ad
		goto j
	}
	goto c
T:
	aW = *(*int32)(unsafe.Add(a, _consts[61]))
	ac = *(*int32)(unsafe.Add(a, uint32(aW+ab)))
	if ac != 0 {
		f = ac
		goto j
	}
	goto U
r:
	af = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if af == 0 {
		goto V
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+288))
	C = a1
	D = af - 1
W:
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	ah = base.B2i32(ag == f)
	if ag == f {
		s = ah
		goto d
	}
	if D != 0 {
		C = C + 4
		D = D - 1
		goto W
	}
	s = ah
	goto d
V:
	ak = 0
	goto t
u:
	al = 0
	if l3 != 0 {
		goto X
	}
	am = al
Y:
	F = 0
	a2 = Fn9632(m, d, al, am, F, F, F)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if a2 != 0 {
		b = c
		goto a
	}
	goto v
X:
	am = 2
	goto Y
x:
	a6 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	g = a6
	goto B
z:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if a7 != 1 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if a8 != 0 {
		goto f
	}
	goto A
C:
	aq = *(*int32)(unsafe.Add(a, uint32(t)+272))
	if aq == 0 {
		goto Z
	}
	bb = *(*int32)(unsafe.Add(a, uint32(t)+288))
	I = bb
	J = aq - 1
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	as = base.B2i32(ar == g)
	if ar == g {
		v = as
		goto g
	}
	if J != 0 {
		I = I + 4
		J = J - 1
		goto aa
	}
	v = as
	goto g
Z:
	av = 0
	goto E
F:
	aw = 0
	if l2&l3 != 0 {
		b = aw
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if bc == 0 {
		goto k
	}
	b = aw
	goto a
G:
	bd = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	aA = bd
	goto H
}
func Fn10330(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn9443(m, b)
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
	Fn11804(m, az)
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
	Fn11804(m, aE)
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
	h = Fn11650(m, g)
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
	Fn11804(m, ah)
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
	Fn10105(m, y, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	A = 25638056
v:
	Fn10322(m, d, A, l1, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ac == 0 {
		goto d
	}
	c = 25638056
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
	Fn10105(m, u, l0)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		X = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
		g = 25638056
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
func Fn10378(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, D, c, E, i, g, u, v, F, G, b, j, H, I, k, J int32
	var K, L, d, l, N, O, h, P, Q, R, S, n, w, T, U, e int32
	var o, V, W, X, Y, Z, aa, f, ab, p, ac, ad, q, x, ae, af int32
	var ag, ah, y, ai, aj, ak, r, al, z, am, A, an, ao, ap, s, aq int32
	var B, ar, C, as, at, au int32
	_ = Z
	t = 0
	D = m.G0
	c = D - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + E
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if u&6 != 0 {
		goto j
	}
	switch u - 1 {
	case 0:
		goto k
	default:
		b = t
	case 7:
		goto l
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if H == 6 {
		goto m
	}
	k = Fn11650(m, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if k != 0 {
		d = k
		l = k
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if K&6 == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = 0
b:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aj&6 == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if al == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	A = am - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn11804(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l0 + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aq == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ar - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11804(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
g:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return au + 56
j:
	b = l0 + g
	goto d
l:
	v = l0 + g
	F = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if F != 0 {
		b = v
		goto d
	}
	Fn10105(m, g, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	b = 25638056
	goto d
k:
	b = g
	goto d
a:
	return 0
f:
	N = *(*int32)(unsafe.Add(a, uint32(j)+20))
	O = *(*int32)(unsafe.Add(a, uint32(N)+36))
	h = m.T0[O].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, l, 2, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if h != 0 {
		goto n
	}
	Fn10374(m, j, l, c, b, l1, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	if d == 0 {
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ag&64 != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	y = ah - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto b
	}
	Fn9443(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
m:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	d = 0
	l = I
	goto f
n:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch Q - 10 {
	case 0:
		goto o
	default:
		e = h
	case 5:
		goto p
	}
q:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if V&33554431 == 0 {
		goto h
	}
	Fn10373(m, o, e, b, l1, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = e
i:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + ad
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	if x&65280 == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ae + 1
	goto c
o:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	w = n + 8
	T = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if T == 0 {
		e = w
		goto q
	}
	Fn10354(m, n, b, l1, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = w
	goto i
p:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if R == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 1
	goto c
h:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[69])))
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, e, e, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = e
	goto i
}
func Fn10455(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn10124(m, g, C, f+12, D+E)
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
	Fn11804(m, J)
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
	d = Fn9465(m)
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
	Fn11872(m, 8, 8871703, x)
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
	Fn9486(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10466(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn9490(m, B&-8+24)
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
	Fn9443(m, b)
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
	e = Fn9490(m, p&-8+24)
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
	U = Fn11655(m, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	b = U
	goto c
t:
	Fn10101(m, l0)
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
func Fn10470(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn9490(m, B&-8+24)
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
	Fn9443(m, b)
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
	e = Fn9490(m, p&-8+24)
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
	U = Fn11655(m, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	b = U
	goto c
t:
	Fn10099(m, l0)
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
func Fn10520(m *base.Module, l0 int32, l1 int32) int32 {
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
	aE = Fn11310(m, aD, P, c)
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
	Fn11804(m, aJ)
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
	Fn10548(m, g)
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
	Fn11804(m, aA)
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
	Fn11872(m, 2, 9243495, e)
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
	Fn11652(m, b)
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
	ao = Fn11293(m, an, k, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto e
C:
	Fn11872(m, 8192, 8941596, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[70]))
	if af != 0 {
		goto D
	}
	al = *(*int32)(unsafe.Add(a, _consts[71]))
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
	Fn11804(m, ai)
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
	Fn11653(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	i = 0
	goto g
B:
	Fn11653(m, b)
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
func Fn10624(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, S, T, b, B, d, U, V, o, e, W, p, f, X, c, C int32
	var D, Y, q, Z, aa, ab, ac, ad, r, ae, s, af, E, ag, ah, ai int32
	var aj, F, ak, g, G, al, H, am, t, i, u, I, an, J, v, K int32
	var j, k, ao, L, ap, aq, N, w, O, x, l, P, ar, as, y, at int32
	var au, av, h, aw, ax, n, ay, az, aA, aB, aC, z, Q, A, aD, aE int32
	var aF, aG int32
	var aH int64
	R = m.G0
	m.G0 = R - 32
	S = m.G0
	if S < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + T
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = V + o&-4
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if U == W {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
c:
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+20))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+36))
	y = m.T0[as].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, P, 1, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if y == 0 {
		goto l
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if aC != 15 {
		z = y
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
a:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = m.G0
	m.G0 = aG + 32
	return aF + 28
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 16 <= p {
		goto m
	}
	if 0 < p {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if g == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 2 <= uint32(G) {
		goto n
	}
	t = g
o:
	i = *(*int32)(unsafe.Add(a, uint32(B)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	an = *(*int32)(unsafe.Add(a, uint32(t)+12))
	J = *(*int32)(unsafe.Add(a, uint32(u+(I|an)<<2)))
	if J == -1 {
		goto p
	}
	v = J + u
	K = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if K == i {
		x = v
		goto f
	}
	j = v
	k = K
q:
	ao = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ao != I {
		goto d
	}
	if k == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if L != ap {
		goto d
	}
	aq = Fn28009(m, k+16, i+16, L)
	a = m.M
	if aq == 0 {
		x = j
		goto f
	}
d:
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if N == -1 {
		goto r
	}
	w = N + u
	O = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if O != i {
		j = w
		k = O
		goto q
	}
	x = w
f:
	l = x
g:
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	goto a
m:
	f = p + d
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if X == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if C&7296 == 0 {
		goto h
	}
	if C&128 == 0 {
		goto s
	}
t:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ae == 8 {
		goto u
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ah&128 != 0 {
		goto v
	}
	Fn10071(m, c, 8405036)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
h:
	F = o & 3
	if F == 0 {
		goto a
	}
	Fn10104(m, b, f, c, F)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto a
s:
	D = *(*int32)(unsafe.Add(a, _consts[72]))
	if D == 0 {
		goto x
	}
	q = D
y:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if q == Z {
		goto z
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if aa&8 == 0 {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	ad = Fn11551(m, ac, q)
	a = m.M
	r = ad
i:
	if r != 0 {
		goto h
	}
	goto t
x:
	Y = Fn10033(m)
	a = m.M
	q = Y
	goto y
z:
	r = 1
	goto i
A:
	r = 0
	goto i
u:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if E&65280 == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ag + 1
	goto a
v:
	Fn10069(m, c)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		goto w
	}
b:
	return 0
n:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if al&64 == 0 {
		goto B
	}
C:
	H = Fn11286(m, g)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = H
	t = H
	goto o
B:
	*(*int32)(unsafe.Add(a, uint32(g))) = G - 1
	goto C
p:
	l = 0
	goto g
r:
	l = 0
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	Q = o & 3
	if Q == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if A == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)+28))
	if aD&33554431 == 0 {
		goto a
	}
	Fn10104(m, b, z, A, Q)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	goto a
l:
	au = *(*int32)(unsafe.Add(a, uint32(d)+20))
	av = *(*int32)(unsafe.Add(a, uint32(au)+20))
	h = m.T0[av].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, P, 1, e, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if b == h {
		goto D
	}
	aB = *(*int32)(unsafe.Add(a, _consts[70]))
	if aB == 0 {
		z = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
D:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ax != 10 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if ay != 1 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(n)+8))
	az = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(h))) = aH
	Fn9486(m, n)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10850(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, e, b, B, C, D, E, F, G, j, H, I, k, f, l, J int32
	var n, K, o, L, N, p, g, O, P, Q, c, q, R, r, s, S int32
	var T, U, t, V, W, X, Y, Z, d, aa, u, ab, v, ac, w, ad int32
	var x, y, ae, af, h, ag, z, i int32
	var ah int64
	_, _, _, _ = F, Q, S, W
	A = m.G0
	e = A - 16
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, _consts[66])) = b
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	D = *(*int32)(unsafe.Add(a, uint32(B)+56))
	m.T0[D].(func(*base.Module, int32, int32))(m, b, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 25493620
	G = *(*int32)(unsafe.Add(a, _consts[73]))
	j = G - 1
	*(*int32)(unsafe.Add(a, _consts[73])) = j
	if j == 0 {
		goto g
	}
h:
	H = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if H == 1 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[66])) = l0
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if k != 0 {
		goto k
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g&134479872 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = b
b:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if Z == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	u = aa - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u == 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v == 26 {
		goto o
	}
	x = d
	y = v
p:
	if y&-1008 != 0 {
		goto c
	}
	Fn11215(m, x)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	af = *(*int32)(unsafe.Add(a, _consts[70]))
	if af != 0 {
		goto q
	}
	i = l1 + 28
d:
	m.G0 = e + 16
	return i
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, _consts[73])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto h
i:
	Fn10114(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto j
k:
	f = b + 48
	l = k
r:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	if J == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	o = K - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11804(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	p = l - 1
	if p != 0 {
		f = f + 16
		l = p
		goto r
	}
	goto l
m:
	if g&134217728 != 0 {
		goto s
	}
t:
	if g&262144 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = b
	goto b
s:
	O = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10122(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto t
u:
	Q = 25638368
	c = *(*int32)(unsafe.Add(a, _consts[76]))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[76])) = q
	ah = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, _consts[75])) = ah
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = R - c
	if r == 16384 {
		goto v
	}
	t = *(*int32)(unsafe.Add(a, _consts[77]))
	if 31 < uint32(t) {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, _consts[78]))
	if r != V {
		goto f
	}
	W = 25639492
	X = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	*(*int32)(unsafe.Add(a, _consts[77])) = t + 1
	*(*int32)(unsafe.Add(a, _consts[79])) = c
	goto b
v:
	s = *(*int32)(unsafe.Add(a, _consts[80]))
	if uint32(s) <= 31 {
		goto w
	}
	Fn9443(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
w:
	S = 25639500
	T = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	*(*int32)(unsafe.Add(a, _consts[80])) = s + 1
	*(*int32)(unsafe.Add(a, _consts[81])) = c
	goto b
f:
	Fn9443(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
n:
	Fn11804(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
o:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if ac&2 == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = w
	y = ad
	goto p
q:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if ag == 149 {
		i = h
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = h
	z = 25638744
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	i = z
	goto d
}
func Fn11176(m *base.Module, l0 int32, l1 int32) int32 {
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
	T = 25493620
	U = *(*int32)(unsafe.Add(a, _consts[73]))
	z = U - 1
	*(*int32)(unsafe.Add(a, _consts[73])) = z
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if z == 0 {
		goto i
	}
j:
	A = l1 + V
	W = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if W != 1 {
		u = A
		goto c
	}
	X = Fn10127(m, l0, A)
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
	Fn11215(m, f)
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
	K = 25493620
	L = *(*int32)(unsafe.Add(a, _consts[73]))
	w = L - 1
	*(*int32)(unsafe.Add(a, _consts[73])) = w
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if w == 0 {
		goto u
	}
v:
	x = l1 + N
	O = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if O != 1 {
		u = x
		goto c
	}
	P = Fn10127(m, l0, x)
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
	*(*int32)(unsafe.Add(a, _consts[73])) = 65536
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
	*(*int32)(unsafe.Add(a, _consts[73])) = 65536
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
	Fn10108(m, d, b, 8, int32(uint32(ae)>>31))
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
	Fn11804(m, f)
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
func Fn11182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn11704(m, h)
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
	d = Fn9856(m, b+32)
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
	X = Fn9858(m, w, b+44, b+40, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn11880(m, 8782992, b+16)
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
	Fn9443(m, d)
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
	Fn11702(m, h)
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
	af = Fn10106(m, l0, h, int32(uint32(ae)>>31))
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
	Fn11805(m, f)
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
	Fn28045(m, d)
	a = m.M
	e = D
	goto b
q:
	S = Fn9858(m, w, b+44, b+40, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	Fn11880(m, 8782832, b)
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
	Fn11805(m, h)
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
func Fn11242(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, v, W, h, X, d, c, Y, Z, i, aa, w, ab, o, p, x int32
	var y, z, j, A, k, B, ac, q, ad, ae, af, ag, C, ah, b, ai int32
	var aj, ak, al, am, an, ao, D, E, e, F, G, H, r, ap, aq, ar int32
	var f, as, at, I, au, av, J, K, aw, ax, ay, az, L, N, g, O int32
	var P, Q, s, aA, aB, aC, l, aD, t, R, S, T, aE, u, U, aF int32
	var n, aG, aH int32
	var aI int64
	_ = av
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V != 1 {
		goto h
	}
	d = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[83]))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y == 8 {
		goto i
	}
	q = c
j:
	if q == 0 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Fn9530(m, 3, 1, ae+16, 0, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return
h:
	v = 1
	Fn9529(m, v, v)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = 0
	Fn9530(m, 1, h, h, h, h)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		return
	}
a:
	return
b:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if ag != 0 {
		goto l
	}
m:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if ai != 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aj == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ak != 0 {
		goto c
	}
	Fn11235(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	an = am | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(an)
c:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ao != 0 {
		goto n
	}
	Fn10011(m, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
o:
	return
i:
	if c == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if i == c {
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aa&1 != 0 {
		goto p
	}
	z = i
q:
	j = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(j == c)
	if j == c {
		k = A
		goto d
	}
	if j != 0 {
		z = j
		goto q
	}
	k = A
d:
	B = k
r:
	if B != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[83]))
	q = ac
	goto j
p:
	w = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if w == 0 {
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+288))
	o = ab
	p = w - 1
t:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	y = base.B2i32(x == c)
	if x == c {
		k = y
		goto d
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto t
	}
	k = y
	goto d
s:
	B = 0
	goto r
k:
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return
l:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ah + 1
	goto m
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if D == 0 {
		f = b
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if E == 0 {
		goto u
	}
	r = E
v:
	ap = *(*int32)(unsafe.Add(a, uint32(r)+48))
	if ap != 0 {
		f = r
		goto e
	}
	aq = Fn11234(m, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	f = aq
e:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+196)))
	if as&1 != 0 {
		goto w
	}
	av = 25638376
	J = *(*int32)(unsafe.Add(a, _consts[66]))
	K = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, _consts[66])) = K
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = J
	Fn10011(m, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+120)))
	if ax != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, _consts[66])) = J
	Fn11235(m, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if L == 0 {
		l = b
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if N == 0 {
		goto z
	}
	s = N
A:
	aA = *(*int32)(unsafe.Add(a, uint32(s)+48))
	if aA != 0 {
		l = s
		goto f
	}
	aB = Fn11234(m, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	l = aB
f:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aD == 0 {
		goto o
	}
	t = l + 56
	R = *(*int32)(unsafe.Add(a, uint32(l)+64))
	if R&65280 == 0 {
		n = t
		goto g
	}
	if R&255 == 10 {
		goto B
	}
	u = t
C:
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	aF = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aF + 1
	n = u
g:
	aI = *(*int64)(unsafe.Add(a, uint32(n)))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(l1))) = aI
	return
u:
	e = D
D:
	F = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if F != 0 {
		e = F
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if G != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	r = e
	goto v
E:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(G)+140)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = H
	goto F
w:
	Fn11805(m, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	I = 0
	Fn11878(m, I, 8587302, I)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	return
x:
	Fn11805(m, f+112)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = 0
	goto y
z:
	g = L
G:
	O = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if O != 0 {
		g = O
		goto G
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if P != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	s = g
	goto A
H:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(P)+140)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = Q
	goto I
B:
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	T = S + 8
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(S)+17)))
	if aE == 0 {
		n = T
		goto g
	}
	u = T
	goto C
}
func Fn11371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn11874(m, 64, 9257669, f)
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
	Fn11373(m, d, W, c, X, l0, 0, 124)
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
	g = *(*int32)(unsafe.Add(a, _consts[84]))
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
	e = Fn9490(m, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, _consts[84])) = e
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
	Q = Fn11374(m, b, l0)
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
func Fn11472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, R, e, A, B, S, T, h, C, D, E, q, F, G, j, l int32
	var f, U, V, d, H, g, b, c, W, I, J, r, s, K, X, Y int32
	var Z, aa, t, L, n, ab, N, O, ac, i, o, p, u, P, ad, v int32
	var ae, af, ag, ah, Q, w, x, y, k int32
	z = 0
	R = m.G0
	e = R - 32
	m.G0 = e
	A = 8588996
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if B == -2 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = int32(*(*int16)(unsafe.Add(a, uint32(S))))
	h = int32(*(*int16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[85]))))
	if h == -953 {
		goto c
	}
	C = (0 - h) & (h >> 31)
	D = 185
	E = 11086 - h
	if D <= E {
		goto k
	}
	q = E
l:
	if q <= C {
		goto c
	}
	F = 0
	if F < h {
		goto m
	}
	G = F
n:
	j = C
	l = G << 1
	f = z
o:
	if j == 1 {
		d = f
		goto d
	}
	U = int32(*(*int16)(unsafe.Add(a, uint32(l)+uint32(_consts[86]))))
	if j != U {
		d = f
		goto d
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[87]))))
	if V == 64929 {
		d = f
		goto d
	}
	if f == 4 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e|4+f<<2))) = j
	d = f + 1
d:
	H = j + 1
	if H < q {
		j = H
		l = l + 2
		f = d
		goto o
	}
	switch d + 2 {
	case 0:
		k = d
		goto b
	default:
	case 2:
		goto c
	}
	g = d + 1
	switch d + 3 {
	case 0:
		k = g
		goto b
	default:
		b = g
		c = A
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
	}
a:
	W = Fn28022(m, c)
	a = m.M
	I = 1
	J = W - b<<(uint(I)%32) + I
	if b <= 0 {
		goto u
	}
	r = J
	s = e
	K = b
v:
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	Y = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[88])))
	Z = Fn11474(m, 0, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto f
	}
	t = Z + r
	if r <= t {
		goto w
	}
	k = -2
b:
	m.G0 = e + 32
	return k
j:
	b = z
	c = A
	goto a
e:
	b = 1
	c = 8568746
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = -2
	goto e
k:
	q = D
	goto l
m:
	G = h
	goto n
t:
	b = g
	c = 8565202
	goto a
s:
	b = g
	c = 8565262
	goto a
r:
	b = g
	c = 8565316
	goto a
q:
	b = g
	c = 8567263
	goto a
p:
	b = g
	c = 8568746
	goto a
g:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ab < n {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = 0
	o = ac
	p = c
y:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(u)
	if u != 37 {
		goto z
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if ad != 115 {
		goto h
	}
	if b <= i {
		goto h
	}
	v = 2
	ae = *(*int32)(unsafe.Add(a, uint32(e+i<<(uint(v)%32))))
	af = *(*int32)(unsafe.Add(a, uint32(ae<<(uint(v)%32))+uint32(_consts[88])))
	ag = Fn11474(m, o, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto f
	}
	w = i + 1
	x = ag
	y = v
i:
	i = w
	o = o + x
	p = p + y
	goto y
u:
	n = J
	goto g
f:
	return 0
w:
	L = K - 1
	if L != 0 {
		r = t
		s = s + 4
		K = L
		goto v
	}
	n = t
	goto g
x:
	N = n << 1
	if N < n {
		goto A
	}
	O = N
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	k = -1
	goto b
A:
	O = 2147483647
	goto B
z:
	P = 1
	if u != 0 {
		w = i
		x = P
		y = P
		goto i
	}
	k = 0
	goto b
h:
	Q = 1
	w = i
	x = Q
	y = Q
	goto i
}
func Fn12380(m *base.Module, l0 int32) {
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
	Fn12410(m, p)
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
	Fn12271(m, l0+384)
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
	L = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[L].(func(*base.Module, int32))(m, w)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto l
m:
	O = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[O].(func(*base.Module, int32))(m, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto n
o:
	Q = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[Q].(func(*base.Module, int32))(m, y)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 0
	goto p
q:
	S = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[S].(func(*base.Module, int32))(m, z)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = 0
	goto r
s:
	U = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[U].(func(*base.Module, int32))(m, A)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = 0
	goto t
u:
	Fn12484(m, B)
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
	Fn12287(m, D, 8833)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = 0
	goto z
A:
	Fn12287(m, E, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = 0
	goto B
C:
	Fn12735(m, F)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn12453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	y = *(*int32)(unsafe.Add(a, _consts[90]))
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
	Fn12391(m, l0)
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
	u = Fn12225(m, O, l2, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if u != 0 {
		i = u
		goto d
	}
	Fn12391(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[89]))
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
	X = *(*int32)(unsafe.Add(a, _consts[91]))
	if X == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, _consts[92]))
	if Y == 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, _consts[92]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23249744
	v = Fn12688(m, l2, l3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	if v != 0 {
		goto h
	}
	Fn12391(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[89]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23249744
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
	k = Fn12225(m, G, l2, l3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if k != 0 {
		i = k
		goto d
	}
	Fn12391(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[89]))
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
func Fn12463(m *base.Module, l0 int32) {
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
	K = *(*int32)(unsafe.Add(a, _consts[89]))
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
	L = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if L != 0 {
		goto e
	}
f:
	goto d
e:
	e = *(*int32)(unsafe.Add(a, _consts[94]))
	if e != 0 {
		goto g
	}
h:
	i = *(*int32)(unsafe.Add(a, _consts[95]))
	if i != 0 {
		goto i
	}
j:
	af = *(*int32)(unsafe.Add(a, _consts[96]))
	if af != 0 {
		goto k
	}
l:
	C = *(*int32)(unsafe.Add(a, _consts[97]))
	if C != 0 {
		goto m
	}
n:
	D = *(*int32)(unsafe.Add(a, _consts[98]))
	if D != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, _consts[98])) = 0
	c = *(*int32)(unsafe.Add(a, _consts[99]))
	if c != 0 {
		goto q
	}
r:
	p = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = p
	*(*int32)(unsafe.Add(a, _consts[99])) = p
	*(*uint8)(unsafe.Add(a, _consts[100])) = uint8(p)
	Fn13156(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn13156(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if ap != 0 {
		goto s
	}
t:
	Fn12271(m, 25697500)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	H = 0
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(H)
	*(*uint8)(unsafe.Add(a, _consts[93])) = uint8(H)
	goto f
g:
	N = *(*int32)(unsafe.Add(a, _consts[103]))
	if 0 < N {
		goto u
	}
	v = e
v:
	w = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = w
	*(*int32)(unsafe.Add(a, _consts[103])) = w
	V = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[V].(func(*base.Module, int32))(m, v)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 0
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
	U = *(*int32)(unsafe.Add(a, _consts[103]))
	if u < U {
		b = b + 8
		f = h
		r = u
		goto w
	}
	v = h
	goto v
x:
	O = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[O].(func(*base.Module, int32))(m, s)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		Q = *(*int32)(unsafe.Add(a, _consts[94]))
		g = Q
		goto y
	}
a:
	return
z:
	R = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[R].(func(*base.Module, int32))(m, t)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[94]))
	h = T
	goto A
i:
	x = *(*int32)(unsafe.Add(a, _consts[105]))
	if 0 < x {
		goto B
	}
	A = i
C:
	ad = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[ad].(func(*base.Module, int32))(m, A)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	B = 0
	*(*int32)(unsafe.Add(a, _consts[105])) = B
	*(*int32)(unsafe.Add(a, _consts[95])) = B
	goto j
B:
	y = x
	j = i
D:
	k = y - 1
	*(*int32)(unsafe.Add(a, _consts[105])) = k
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
	Z = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[Z].(func(*base.Module, int32))(m, l)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[95]))
	ac = *(*int32)(unsafe.Add(a, _consts[105]))
	n = ac
	o = ab
	goto F
G:
	X = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[X].(func(*base.Module, int32))(m, z)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto H
k:
	Fn12725(m, 9316348, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto l
m:
	Fn12287(m, C, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = 0
	goto n
o:
	Fn12287(m, D, 8873)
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
	al = *(*int32)(unsafe.Add(a, _consts[89]))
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
	Fn12724(m, d, d)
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
	Fn12287(m, G, 8874)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto L
s:
	aq = *(*int32)(unsafe.Add(a, _consts[106]))
	Fn12287(m, aq, 8895)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = 0
	*(*uint8)(unsafe.Add(a, _consts[101])) = uint8(as)
	goto t
}
func Fn12633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = Fn12467(m, l3, b+76)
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
	g = Fn12464(m, au, T, b+16, 50)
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
	aG = Fn12291(m, aF, d, Y, g, Z)
	a = m.M
	aH = Fn12292(m, w, d, Y, g, aG, x+12)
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
	aL = *(*int32)(unsafe.Add(a, _consts[89]))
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
	aX = Fn12291(m, aW, d, af, ag, ah)
	a = m.M
	aY = Fn12292(m, C, d, af, ag, aX, D+12)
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
	e = Fn12689(m, l4)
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
	bh = *(*int32)(unsafe.Add(a, _consts[89]))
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
	Fn12269(m, s, s, s, 23, s)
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
	az = Fn12291(m, ay, d, V, g, W)
	a = m.M
	aA = Fn12292(m, u, d, V, g, az, v+12)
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
	aQ = Fn12291(m, aP, d, ab, ac, ad)
	a = m.M
	aR = Fn12292(m, A, d, ab, ac, aQ, B+12)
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
	a7 = Fn12600(m, l0, l2, 530, 2, l3, ar, Q, Q, 9317014, b)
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
	Fn12269(m, R, bc, bd, 23, R)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	f = R
	goto a
F:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12391(m, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	f = 0
	goto a
}
func Fn13336(m *base.Module, l0 int32, l1 int32) int32 {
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
	af = *(*int32)(unsafe.Add(a, _consts[107]))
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
	ax = *(*int32)(unsafe.Add(a, _consts[89]))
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
	aG = *(*int32)(unsafe.Add(a, _consts[89]))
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
	av = *(*int32)(unsafe.Add(a, _consts[89]))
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
	ar = *(*int32)(unsafe.Add(a, _consts[89]))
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
	an = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[an].(func(*base.Module, int32))(m, J)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto z
A:
	ap = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[ap].(func(*base.Module, int32))(m, K)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto B
s:
	aC = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[aC].(func(*base.Module, int32))(m, S)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto t
u:
	aE = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[aE].(func(*base.Module, int32))(m, T)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn13520(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	P = Fn28022(m, z)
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
	au = Fn28022(m, D)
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
	aw = Fn15868(m, av)
	a = m.M
	ax = int32(*(*int8)(unsafe.Add(a, uint32(D+u))))
	ay = Fn15868(m, ax)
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
	aH = Fn15791(m, aG)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto e
	}
	if aH == 0 {
		I = ac
		goto j
	}
	aJ = Fn15792(m, aF)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto e
	}
	if aJ == 0 {
		I = ac
		goto j
	}
	aL = Fn15793(m, aE)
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
func Fn14142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn15026(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	Fn15027(m, 8989020, 56, 8489938)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	w = 0
	Fn15028(m, 13, 224, w, w)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		return 128
	}
b:
	return 0
a:
	Fn15026(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	Fn15027(m, 8989020, 105, 8489938)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	ag = 0
	Fn15028(m, 13, 123, ag, ag)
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
	Fn15026(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	Fn15027(m, 8989020, 95, 8489938)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	ae = 0
	Fn15028(m, 13, 155, ae, ae)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	af = q | 128
	goto j
}
func Fn14900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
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
	Fn15026(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn15027(m, 8982367, 148, 8624506)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ag = 0
	Fn15028(m, 16, 786690, ag, ag)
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
	al = Fn14379(m, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if al != 0 {
		e = al
		goto f
	}
	Fn15026(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn15027(m, 8982367, 163, 8624506)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	am = 0
	Fn15028(m, 16, 524291, am, am)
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
	Fn15026(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn15027(m, 8982367, 152, 8624506)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ah = 0
	Fn15028(m, 16, 125, ah, ah)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	return 0
o:
	Fn15026(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn15027(m, 8982367, 157, 8624506)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ak = 0
	Fn15028(m, 16, 159, ak, ak)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	return 0
f:
	C = 524291
	D = 172
	b = Fn14408(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	k = Fn14407(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	n = Fn14407(m)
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
	c = Fn14857(m, j)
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
	bl = Fn14426(m, b, l)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		p = c
		goto c
	}
	bn = Fn14426(m, k, l)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		p = c
		goto c
	}
	bp = Fn14426(m, n, l)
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
	bv = Fn14749(m, b, d, e)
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
	bD = Fn14879(m, j, c, b, aU, aU, e)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == 0 {
		goto R
	}
	bF = Fn14874(m, j, c, n, 0, e)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		goto S
	}
	bH = Fn14451(m, k, n, d, e)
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
	bK = Fn14881(m, j, b, b, e)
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
	Fn15026(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn15027(m, 8982367, f, 8624506)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aW = 0
	Fn15028(m, 16, g, aW, aW)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	p = h
c:
	Fn14404(m, b)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn14404(m, k)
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
	Fn14854(m, aX)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Fn14404(m, n)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	return aY
U:
	bR = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn14404(m, bR)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn14404(m, bT)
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
	bt = Fn14750(m, b, d, z, l4, l5, e)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aa = bt
	goto i
aw:
	br = Fn15870(m, b, d, z, l4, l5, l7, l8, l9)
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
	Fn14383(m, e)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn15445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var A, h, k, p, B, C, D, q, E, r, F, G, s, H, f, t int32
	var i, I, J, l, K, b, u, n, d, L, N, O, o, P, c, Q int32
	var v, w, g, j, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var x, y, ad, ae, z, af, ag, e int32
	A = m.G0
	h = A - 16
	m.G0 = h
	if l4 == 2 {
		b = l3
		goto h
	}
	if l0 == 0 {
		f = l3
		goto e
	}
	k = h + 12
	if k == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(k))) = B
i:
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if C != -1 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = Fn16144(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l3 == 0 {
		goto n
	}
	if q == l3 {
		f = l3
		goto e
	}
	r = 169
o:
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8987148, r, 8626999)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = 0
	Fn15028(m, 16, 102, s, s)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = 0
b:
	m.G0 = h + 16
	return e
h:
	switch b - 1034 {
	case 0:
		goto p
	case 1:
		n = 1
		goto j
	default:
	}
	if b != 1087 {
		goto q
	}
p:
	if b != 1034 {
		goto r
	}
	u = 0
s:
	n = u
j:
	d = Fn15438(m, l5, n, 1, l6)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if d == 0 {
		goto t
	}
	if l4 == 0 {
		goto u
	}
	c = Fn15440(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if c == 0 {
		goto v
	}
	if l4 == 2 {
		goto w
	}
	w = 32
	switch b - 1034 {
	case 0:
		g = w
		goto f
	case 1:
		goto x
	default:
	}
	if b == 1087 {
		g = w
		goto f
	}
	g = 57
f:
	if g == 0 {
		goto c
	}
	base.MemoryCopy(m, c, l1, g)
c:
	ab = Fn15442(m, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		e = d
		goto b
	}
	x = 212
	y = 166
y:
	Fn15026(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn15027(m, 8987148, x, 8626999)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	z = 0
	Fn15028(m, 16, y, z, z)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
z:
	Fn15439(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = 0
	goto b
e:
	if l1 == 0 {
		goto k
	}
	if f == 0 {
		goto k
	}
	t = 32
	switch f - 1034 {
	case 0:
		i = t
		goto g
	case 1:
		goto A
	default:
	}
	if f == 1087 {
		i = t
		goto g
	}
	i = 57
g:
	if l2 == i {
		b = f
		goto h
	}
k:
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8987148, 175, 8626999)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 16, 102, l, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = l
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(k))) = -1
	goto i
m:
	r = 163
	goto o
a:
	return 0
n:
	f = q
	goto e
A:
	i = 56
	goto g
q:
	n = 3
	goto j
r:
	u = 2
	goto s
t:
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8987148, 182, 8626999)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 16, 524304, o, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = o
	goto b
u:
	if l2 == 0 {
		e = d
		goto b
	}
	base.MemoryCopy(m, d+9, l1, l2)
	e = d
	goto b
v:
	x = 192
	y = 524304
	goto y
d:
	R = Fn16356(m, l5, c, j, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R <= 0 {
		goto z
	}
	if b == 1034 {
		goto B
	}
	if b != 1035 {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Y = X & 252
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	aa = Z | 128
	*(*uint8)(unsafe.Add(a, uint32(c)+55)) = uint8(aa)
	goto c
C:
	j = 56
	goto d
w:
	v = 32
	switch b - 1034 {
	case 0:
		j = v
		goto d
	case 1:
		goto C
	default:
	}
	if b == 0 {
		goto c
	}
	if b == 1087 {
		j = v
		goto d
	}
	j = 57
	goto d
x:
	g = 56
	goto f
B:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	U = T & 248
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	W = V&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(W)
	goto c
}
func Fn15658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Z = Fn15531(m, b, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto l
	}
	Fn15026(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15027(m, 8988284, 387, 8743303)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	C = 0
	Fn15028(m, 6, 101, C, C)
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
	aq = Fn16136(m, Q)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn15531(m, ap, aq)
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
	ak = Fn16136(m, P)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn15531(m, r, ak)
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
	ai = Fn15538(m, I, J, K, l2)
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
	s = Fn15516(m, l1, b, l2)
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
	D = Fn15516(m, l0, c, l2)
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
	S = Fn15659(m, l0, R, d+8, R)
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
	aA = Fn15538(m, i, p, q, l2)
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
	U = Fn15659(m, l1, T, d+12, T)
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
func Fn15659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	o = Fn15713(m, l1, l0, l3)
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
	Fn15712(m, o)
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
	a5 = Fn15516(m, l0, b, 135)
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
	Fn15528(m, A)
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
	ap = Fn16136(m, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn15531(m, b, ap)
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
	av = Fn28015(m, au, 8472840)
	a = m.M
	if av != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 7
	*(*int32)(unsafe.Add(a, uint32(c))) = 8490193
	K = c
x:
	i = Fn15533(m, b, K)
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
	Fn15534(m, b, i)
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
	H = Fn16528(m, af)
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
	p = Fn16529(m, ag, u)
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
	Fn15528(m, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	L = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	N = Fn16528(m, aO)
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
	Fn15534(m, b, i)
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
	Fn15517(m, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto F
i:
	aY = Fn15518(m, l0, b, i, 135)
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
	q = Fn16529(m, aP, x)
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
	Fn15534(m, b, i)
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
func Fn15857(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = Fn28022(m, l2)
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
	F = Fn15850(m, V, b+20)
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
	g = Fn16511(m)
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
	i = Fn15919(m, l2, 8980388, 239)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	ac = Fn16524(m, h, i)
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
	v = Fn28022(m, l2)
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
	O = Fn15846(m, aj, b+20, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if 0 < O {
		A = j
		goto g
	}
	Fn15026(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn15027(m, 8980388, 288, 8825428)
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
	Fn15028(m, 15, P, Q, Q)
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
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 10107
	goto q
h:
	Fn15908(m, S, 8980388, 256)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
i:
	Fn16527(m, h, 10104)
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
	af = Fn16524(m, ae, h)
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
func Fn17001(m *base.Module, l0 int32) int32 {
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
	R = Fn17006(m, l0, b+16, b+12, b+28, b+24, b+20, Q)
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
	Fn17040(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn17040(m, f)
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
	J = Fn17005(m, l0, b+28, b+24, t, d)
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
	V = Fn17006(m, l0, b+16, b+12, b+28, b+24, b+20, k)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn16527(m, k, 221)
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
	Fn17040(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn17040(m, c)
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
func Fn17263(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15027(m, 8976255, 224, 8529317)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 57, 103, v, v)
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
	Fn15026(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15027(m, 8965722, u, 8611376)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn15028(m, 57, 252, 8909657, b)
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
	O = Fn28015(m, 8934662, g+1)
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
	N = Fn28015(m, 8686215, g+1)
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
	ah = Fn15979(m, h, b+8)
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
	Fn15026(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn15027(m, 8976255, I, 8529317)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 57, J, x, x)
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
	Z = Fn15979(m, i, b+12)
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
	Fn15026(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15027(m, 8976255, 235, 8529317)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 57, 103, w, w)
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
func Fn17283(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	C = Fn15813(m, ak, B, 16, 8989451, 113)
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
func Fn17324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, Q, b, R, i, S, r, T, U, s, t, V, W, u, v, X int32
	var Y, Z, aa, ab, ac, o, ad, w int32
	var ae, af, ag, ah, x, c, d, y, e, j, f, k, g, l, z, A int64
	var B, C, D, h, E, F, p, G, H, I, J, K, L, N, O, q int64
	var P, ai, aj int64
	n = 0
	Q = m.G0
	b = Q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i = Fn15555(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if i != 0 {
		goto d
	}
	w = n
e:
	m.G0 = b + 32
	return w
a:
	return 0
d:
	if 16 <= uint32(l3) {
		goto f
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	if l3 != 0 {
		goto g
	}
h:
	u = 16
	v = b + u
	X = 128
	*(*uint8)(unsafe.Add(a, uint32(v+l3))) = uint8(X)
	c = *(*int64)(unsafe.Add(a, uint32(l0)))
	d = 56
	y = c << (uint(d) % 64)
	e = 65280
	j = 40
	f = 16711680
	k = 24
	g = 4278190080
	l = 8
	z = c&f<<(uint(k)%64) | c&g<<(uint(l)%64)
	A = y | c&e<<(uint(j)%64) | z
	B = A | (int64(uint64(c)>>(uint(l)%64))&g | int64(uint64(c)>>(uint(k)%64))&f | (int64(uint64(c)>>(uint(j)%64))&e | int64(uint64(c)>>(uint(d)%64))))
	C = 1
	D = B << (uint(C) % 64)
	h = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	E = h << (uint(d) % 64)
	F = 63
	p = D | int64(uint64(E)>>(uint(F)%64))
	G = 7
	H = 23
	I = 39
	J = p<<(uint(d)%64) | p&e<<(uint(j)%64) | (p&f<<(uint(k)%64) | p&g<<(uint(l)%64)) | (int64(uint64(B)>>(uint(G)%64))&g | int64(uint64(z)>>(uint(H)%64))&f | (int64(uint64(A)>>(uint(I)%64))&e | int64(uint64(D)>>(uint(d)%64))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	K = h&f<<(uint(k)%64) | h&g<<(uint(l)%64)
	L = K | (E | h&e<<(uint(j)%64))
	N = L | (int64(uint64(h)>>(uint(l)%64))&g | int64(uint64(h)>>(uint(k)%64))&f | (int64(uint64(h)>>(uint(j)%64))&e | int64(uint64(h)>>(uint(d)%64))))
	O = N << (uint(C) % 64)
	q = O ^ y>>(uint(F)%64)&135
	P = q<<(uint(d)%64) | q&e<<(uint(j)%64) | (q&f<<(uint(k)%64) | q&g<<(uint(l)%64)) | (int64(uint64(N)>>(uint(G)%64))&g | int64(uint64(K)>>(uint(H)%64))&f | (int64(uint64(L)>>(uint(I)%64))&e | int64(uint64(O)>>(uint(d)%64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai ^ J
	aj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj ^ P
	Y = Fn15558(m, i, v, u)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto c
	}
	o = n
b:
	Fn15554(m, i)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	w = o
	goto e
c:
	aa = Fn15559(m, i, l1, b+12, 16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = base.B2i32(aa != 0) & base.B2i32(ac == 16)
	goto b
f:
	r = l3 - 16
	T = Fn15558(m, i, l2, r)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		o = n
		goto b
	}
	s = l2 + r
	ae = *(*int64)(unsafe.Add(a, uint32(s)))
	af = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae ^ af
	ag = *(*int64)(unsafe.Add(a, uint32(s)+8))
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag ^ ah
	t = 16
	V = Fn15558(m, i, b+t, t)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		o = n
		goto b
	}
	goto c
g:
	base.MemoryCopy(m, b+16, l2, l3)
	goto h
}
func Fn19199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	N = Fn27780(m, 0, t, c+8)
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
	U = Fn19200(m, l0, T, h, h, h)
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
	av = Fn19202(m, l0, l4, d, d, l5, l6)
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
	Fn15026(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn15027(m, 8985154, 691, 8790259)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	F = 0
	Fn15028(m, 57, 197, F, F)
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
	Fn15026(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn15027(m, 8985154, 652, 8790259)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 193, j, j)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	b = j
	goto b
o:
	Fn15026(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15027(m, 8985154, 648, 8790259)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 57, 192, i, i)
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
	Fn15026(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn15027(m, 8985154, 657, 8790259)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 57, 181, k, k)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	b = k
	goto b
q:
	Fn15026(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn15027(m, 8985154, 662, 8790259)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 57, 196, l, l)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	b = l
	goto b
r:
	Fn15026(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn15027(m, 8985154, 666, 8790259)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 57, 184, n, n)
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
	as = Fn19201(m, l0)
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
	Fn15026(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn15027(m, 8985154, 700, 8790259)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 57, 191, r, r)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	b = r
	goto b
}
func Fn19367(m *base.Module, l0 int32, l1 int32) int32 {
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
	R = Fn15979(m, e, l0+360)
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
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	Fn15027(m, 8967611, t, 8612905)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn15028(m, 57, 252, 8909657, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	d = 0
	goto a
k:
	N = Fn28015(m, 8549721, c+1)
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
	L = Fn28015(m, 8809671, c+1)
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
	K = Fn28015(m, 8775263, c+8)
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
	T = Fn15991(m, g, b+284, 50)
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
	X = Fn19385(m, l0, b+288, b+16)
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
	Z = Fn15979(m, h, b+348)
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
	V = Fn15991(m, f, b+12, 256)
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
func Fn19506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, U, q, s, V, W, t, X, u, Y, Z, v, aa, ab, ac, ad int32
	var ae, af, w, r, d, ag, ah, x, ai, l, aj, n, ak, g, e, al int32
	var h, f, am, i, an, ao, ap, aq, ar, as, y, z, j, A, B, C int32
	var o, D, E, F, at, au, av, aw, ax, G, H, k, I, J, K, p int32
	var L, N, O, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, P, aU, aV, Q, aW, R, S int32
	var aX, aY, aZ, a0, T, a1, c int32
	var a2, a3, a4, a5 int64
	b = 0
	U = m.G0
	q = U - 16
	m.G0 = q
	if l0 == b {
		c = b
		goto b
	}
	if l1 == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = u + 1
	if base.B2i32(0 < u) == 0 {
		c = b
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn16445(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	v = l1
g:
	aa = Fn17146(m, v, l4, q+12)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		c = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l4
	*(*int64)(unsafe.Add(a, uint32(l0)+148)) = -4
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	ad = ac | 56
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+88))
	w = af & 61440
	if w != 4096 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 6
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = r + 48
	if d == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r+64)))
	ah = *(*int32)(unsafe.Add(a, _consts[108]))
	a2 = *(*int64)(unsafe.Add(a, uint32(d)))
	a3 = *(*int64)(unsafe.Add(a, _consts[109]))
	a4 = *(*int64)(unsafe.Add(a, uint32(r+56)))
	a5 = *(*int64)(unsafe.Add(a, _consts[110]))
	x = base.B2i32(base.I64_extend_i32_u(ag^ah)|(a2^a3|(a4^a5)) == 0)
j:
	if x != 0 {
		goto e
	}
	if d == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	l = ai
l:
	if d == 0 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = aj
n:
	if d == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = ak
p:
	switch l - 672 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	default:
	}
	switch l - 1094 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	if l == 64 {
		e = 23547664
		goto c
	}
	h = 0
w:
	switch n - 672 {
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
	switch n - 1094 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	if n == 64 {
		f = 23547664
		goto d
	}
	i = 0
D:
	if h == 0 {
		goto E
	}
	if i == 0 {
		goto F
	}
	y = l0 + 32
	z = 49
	j = 0
G:
	A = y + j
	B = h + j
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if C == 0 {
		goto H
	}
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(C)
	o = j + 1
	if z != o {
		j = o
		goto G
	}
	D = y + o
	E = h + o
	F = z
I:
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(at)
	au = Fn28022(m, E)
	a = m.M
	if 50 <= uint32(au+F) {
		goto J
	}
	G = l0 + 96
	H = 49
	k = 0
K:
	I = G + k
	J = i + k
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if K == 0 {
		goto L
	}
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(K)
	p = k + 1
	if H != p {
		k = p
		goto K
	}
	L = G + p
	N = i + p
	O = H
M:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(ay)
	az = Fn28022(m, N)
	a = m.M
	if 50 <= uint32(az+O) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = g
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = Fn19527(m, l0, i, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		c = b
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = Fn19528(m, l0, h, aG)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		c = b
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aJ == 6 {
		goto O
	}
	R = 1
P:
	S = R
Q:
	if S == 0 {
		c = b
		goto b
	}
e:
	aX = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l0, l3)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	c = base.B2i32(aX != 0)
b:
	m.G0 = q + 16
	return c
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s != 0 {
		v = s
		goto g
	}
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15027(m, 8984821, 526, 8473827)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	t = 0
	Fn15028(m, 57, 114, t, t)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		c = b
		goto b
	}
a:
	return 0
R:
	Fn15026(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn15027(m, 8984821, 605, 8473827)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	T = 0
	Fn15028(m, 57, 178, T, T)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	c = b
	goto b
h:
	if w != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 1
	goto e
i:
	x = 1
	goto j
k:
	l = 64
	goto l
m:
	n = 64
	goto n
o:
	g = 20
	goto p
c:
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = al
	goto w
v:
	e = 23547712
	goto c
u:
	e = 23547704
	goto c
s:
	e = 23547696
	goto c
r:
	e = 23547688
	goto c
q:
	e = 23547680
	goto c
t:
	e = 23547672
	goto c
d:
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = am
	goto D
C:
	f = 23547712
	goto d
B:
	f = 23547704
	goto d
z:
	f = 23547696
	goto d
y:
	f = 23547688
	goto d
x:
	f = 23547680
	goto d
A:
	f = 23547672
	goto d
E:
	Fn15026(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn15027(m, 8984821, 569, 8473827)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn15028(m, 57, 122, 8697304, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	c = b
	goto b
F:
	Fn15026(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn15027(m, 8984821, 574, 8473827)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn15028(m, 57, 122, 8697341, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	c = b
	goto b
H:
	D = A
	E = B
	F = j
	goto I
J:
	Fn15026(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn15027(m, 8984821, 582, 8473827)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn15028(m, 57, 122, 8751738, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	c = b
	goto b
L:
	L = I
	N = J
	O = k
	goto M
N:
	Fn15026(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn15027(m, 8984821, 589, 8473827)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn15028(m, 57, 122, 8751733, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	c = b
	goto b
O:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	aM = Fn14403(m, aL)
	a = m.M
	aN = base.I32_div_s(aM+7, int32(8))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aP = Fn15178(m, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	aT = Fn14403(m, aS)
	a = m.M
	P = 0
	if g < P {
		goto S
	}
	if !(aN-aP-base.B2i32(aT&7 == 1) < g) {
		*(*int32)(unsafe.Add(a, uint32(l0)+152)) = g
		S = 1
		goto Q
	}
S:
	Fn15026(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn15027(m, 8984821, 224, 8516602)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Q = 0
	Fn15028(m, 57, 112, Q, Q)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	R = P
	goto P
}
func Fn19702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, u, aH, f, aI, aJ, s, ae, ar, af, as, aK, at, t, au, a8 int32
	var aL, a9, r, aM, ba, ag, ah, av, aw, aN, ax, aO, aP, v, ay, ai int32
	var b, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, w, g, d, br, h, bs, i, bt, j, k, bu, bv, bw, x, bx int32
	var by, bz, bA, y, bB, bC, bD, bE, z, bF, bG, bH, bI, A, bJ, bK int32
	var bL, bM, B, bN, bO, bP, bQ, C, bR, bS, bT, bU, D, bV, bW, bX int32
	var bY, E, bZ, b0, b1, b2, F, b3, b4, b5, b6, G, b7, b8, b9, ca int32
	var H, cb, cc, cd, ce, I, cf, cg, ch, ci, J, cj, ck, cl, cm, K int32
	var cn, co, cp, cq, L, cr, cs, ct, cu, cv, cw, az, aQ, aR, aj, aA int32
	var aS, cx, cy, aT, ak, aU, aV, al, aB, aC, aW, aD, aX, aY, N, aE int32
	var am, c, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int32
	var cN, cO, O, l, e, cP, n, cQ, o, cR, p, q, cS, cT, cU, P int32
	var cV, cW, cX, cY, Q, cZ, c0, c1, c2, R, c3, c4, c5, c6, S, c7 int32
	var c8, c9, da, T, db, dc, dd, de, U, df, dg, dh, di, V, dj, dk int32
	var dl, dm, W, dn, do, dp, dq, X, dr, ds, dt, du, Y, dv, dw, dx int32
	var dy, Z, dz, dA, dB, dC, aa, dD, dE, dF, dG, ab, dH, dI, dJ, dK int32
	var ac, dL, dM, dN, dO, ad, dP, dQ, dR, dS, dT, dU, aF, aZ, a0, an int32
	var aG, a1, dV, a2, dW, ao, a3, a4, ap, aq, a5, dX, a6 int32
	a7 = m.G0
	u = a7 - 16
	m.G0 = u
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aH
	if l3 != 0 {
		f = l0 + 128
		aI = 1073741824
		if uint32(aI) <= uint32(l3) {
			aJ = aI
		} else {
			aJ = l3
		}
		s = l0 + 32
		ar = l1
		as = l2
		at = l3
		au = aJ
		ae = ar
		af = as
		aK = at
		t = au
		for {
			a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			aL = 1
			a9 = m.G0
			r = a9 - 16
			m.G0 = r
			aM = u + 12
			ba = *(*int32)(unsafe.Add(a, uint32(aM)))
			ag = ba & 7
			if int32(uint32(a8)>>(uint(aL)%32))&aL != 0 {
				if t == 0 {
					ap = ag
				} else {
					ah = ag
					av = af
					aw = ae
					aN = t
					for {
						if ah == 0 {
							ax = *(*int32)(unsafe.Add(a, uint32(s)))
							aO = 16
							aP = -16711936
							v = 8
							*(*int32)(unsafe.Add(a, uint32(r)+8)) = int32(uint32((ax^base.I32_rotr(ax, aO))&aP)>>(uint(v)%32)) ^ base.I32_rotr(ax, v)
							ay = *(*int32)(unsafe.Add(a, uint32(s)+4))
							*(*int32)(unsafe.Add(a, uint32(r)+12)) = int32(uint32((ay^base.I32_rotr(ay, aO))&aP)>>(uint(v)%32)) ^ base.I32_rotr(ay, v)
							ai = r + v
							b = l0 + 200
							bb = *(*int32)(unsafe.Add(a, uint32(f)+60))
							bc = *(*int32)(unsafe.Add(a, uint32(f)+56))
							bd = *(*int32)(unsafe.Add(a, uint32(f)+52))
							be = *(*int32)(unsafe.Add(a, uint32(f)+48))
							bf = *(*int32)(unsafe.Add(a, uint32(f)+44))
							bg = *(*int32)(unsafe.Add(a, uint32(f)+40))
							bh = *(*int32)(unsafe.Add(a, uint32(f)+36))
							bi = *(*int32)(unsafe.Add(a, uint32(f)+32))
							bj = *(*int32)(unsafe.Add(a, uint32(f)+28))
							bk = *(*int32)(unsafe.Add(a, uint32(f)+24))
							bl = *(*int32)(unsafe.Add(a, uint32(f)+20))
							bm = *(*int32)(unsafe.Add(a, uint32(f)+16))
							bn = *(*int32)(unsafe.Add(a, uint32(f)+12))
							bo = *(*int32)(unsafe.Add(a, uint32(f)+8))
							bp = *(*int32)(unsafe.Add(a, uint32(f)))
							bq = *(*int32)(unsafe.Add(a, uint32(ai)))
							w = bp ^ bq
							g = 14
							d = 1020
							br = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(g)%32))&d)+1024))
							h = 22
							bs = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(h)%32))&d)))
							i = 6
							bt = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(i)%32))&d)+2048))
							j = 255
							k = 2
							bu = *(*int32)(unsafe.Add(a, uint32(b+w&j<<(uint(k)%32))+3072))
							bv = *(*int32)(unsafe.Add(a, uint32(f)+4))
							bw = *(*int32)(unsafe.Add(a, uint32(ai)+4))
							x = br + bs ^ bt + bu ^ (bv ^ bw)
							bx = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(g)%32))&d)+1024))
							by = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(h)%32))&d)))
							bz = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(i)%32))&d)+2048))
							bA = *(*int32)(unsafe.Add(a, uint32(b+x&j<<(uint(k)%32))+3072))
							y = bo ^ (bx + by ^ bz + bA) ^ w
							bB = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(g)%32))&d)+1024))
							bC = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(h)%32))&d)))
							bD = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(i)%32))&d)+2048))
							bE = *(*int32)(unsafe.Add(a, uint32(b+y&j<<(uint(k)%32))+3072))
							z = bn ^ (bB + bC ^ bD + bE) ^ x
							bF = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(z)>>(uint(g)%32))&d)+1024))
							bG = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(z)>>(uint(h)%32))&d)))
							bH = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(z)>>(uint(i)%32))&d)+2048))
							bI = *(*int32)(unsafe.Add(a, uint32(b+z&j<<(uint(k)%32))+3072))
							A = bm ^ (bF + bG ^ bH + bI) ^ y
							bJ = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(A)>>(uint(g)%32))&d)+1024))
							bK = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(A)>>(uint(h)%32))&d)))
							bL = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(A)>>(uint(i)%32))&d)+2048))
							bM = *(*int32)(unsafe.Add(a, uint32(b+A&j<<(uint(k)%32))+3072))
							B = bl ^ (bJ + bK ^ bL + bM) ^ z
							bN = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(B)>>(uint(g)%32))&d)+1024))
							bO = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(B)>>(uint(h)%32))&d)))
							bP = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(B)>>(uint(i)%32))&d)+2048))
							bQ = *(*int32)(unsafe.Add(a, uint32(b+B&j<<(uint(k)%32))+3072))
							C = bk ^ (bN + bO ^ bP + bQ) ^ A
							bR = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(C)>>(uint(g)%32))&d)+1024))
							bS = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(C)>>(uint(h)%32))&d)))
							bT = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(C)>>(uint(i)%32))&d)+2048))
							bU = *(*int32)(unsafe.Add(a, uint32(b+C&j<<(uint(k)%32))+3072))
							D = bj ^ (bR + bS ^ bT + bU) ^ B
							bV = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(D)>>(uint(g)%32))&d)+1024))
							bW = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(D)>>(uint(h)%32))&d)))
							bX = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(D)>>(uint(i)%32))&d)+2048))
							bY = *(*int32)(unsafe.Add(a, uint32(b+D&j<<(uint(k)%32))+3072))
							E = bi ^ (bV + bW ^ bX + bY) ^ C
							bZ = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(E)>>(uint(g)%32))&d)+1024))
							b0 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(E)>>(uint(h)%32))&d)))
							b1 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(E)>>(uint(i)%32))&d)+2048))
							b2 = *(*int32)(unsafe.Add(a, uint32(b+E&j<<(uint(k)%32))+3072))
							F = bh ^ (bZ + b0 ^ b1 + b2) ^ D
							b3 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(F)>>(uint(g)%32))&d)+1024))
							b4 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(F)>>(uint(h)%32))&d)))
							b5 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(F)>>(uint(i)%32))&d)+2048))
							b6 = *(*int32)(unsafe.Add(a, uint32(b+F&j<<(uint(k)%32))+3072))
							G = bg ^ (b3 + b4 ^ b5 + b6) ^ E
							b7 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(G)>>(uint(g)%32))&d)+1024))
							b8 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(G)>>(uint(h)%32))&d)))
							b9 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(G)>>(uint(i)%32))&d)+2048))
							ca = *(*int32)(unsafe.Add(a, uint32(b+G&j<<(uint(k)%32))+3072))
							H = bf ^ (b7 + b8 ^ b9 + ca) ^ F
							cb = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(H)>>(uint(g)%32))&d)+1024))
							cc = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(H)>>(uint(h)%32))&d)))
							cd = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(H)>>(uint(i)%32))&d)+2048))
							ce = *(*int32)(unsafe.Add(a, uint32(b+H&j<<(uint(k)%32))+3072))
							I = be ^ (cb + cc ^ cd + ce) ^ G
							cf = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(I)>>(uint(g)%32))&d)+1024))
							cg = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(I)>>(uint(h)%32))&d)))
							ch = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(I)>>(uint(i)%32))&d)+2048))
							ci = *(*int32)(unsafe.Add(a, uint32(b+I&j<<(uint(k)%32))+3072))
							J = bd ^ (cf + cg ^ ch + ci) ^ H
							cj = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(J)>>(uint(g)%32))&d)+1024))
							ck = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(J)>>(uint(h)%32))&d)))
							cl = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(J)>>(uint(i)%32))&d)+2048))
							cm = *(*int32)(unsafe.Add(a, uint32(b+J&j<<(uint(k)%32))+3072))
							K = bc ^ (cj + ck ^ cl + cm) ^ I
							cn = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(K)>>(uint(g)%32))&d)+1024))
							co = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(K)>>(uint(h)%32))&d)))
							cp = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(K)>>(uint(i)%32))&d)+2048))
							cq = *(*int32)(unsafe.Add(a, uint32(b+K&j<<(uint(k)%32))+3072))
							L = bb ^ (cn + co ^ cp + cq) ^ J
							cr = *(*int32)(unsafe.Add(a, uint32(b+L&j<<(uint(k)%32))+3072))
							cs = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(L)>>(uint(i)%32))&d)+2048))
							ct = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(L)>>(uint(g)%32))&d)+1024))
							cu = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(L)>>(uint(h)%32))&d)))
							cv = *(*int32)(unsafe.Add(a, uint32(f)+64))
							cw = *(*int32)(unsafe.Add(a, uint32(f)+68))
							*(*int32)(unsafe.Add(a, uint32(ai))) = cw ^ L
							*(*int32)(unsafe.Add(a, uint32(ai)+4)) = cv ^ (cr + (cs ^ (cu + ct))) ^ K
							az = *(*int32)(unsafe.Add(a, uint32(r)+8))
							aQ = 16
							aR = -16711936
							aj = 8
							*(*int32)(unsafe.Add(a, uint32(s))) = int32(uint32((az^base.I32_rotr(az, aQ))&aR)>>(uint(aj)%32)) ^ base.I32_rotr(az, aj)
							aA = *(*int32)(unsafe.Add(a, uint32(r)+12))
							*(*int32)(unsafe.Add(a, uint32(s)+4)) = int32(uint32((aA^base.I32_rotr(aA, aQ))&aR)>>(uint(aj)%32)) ^ base.I32_rotr(aA, aj)
						} else {
						}
						aS = s + ah
						cx = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
						cy = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
						aT = cx ^ cy
						*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(aT)
						*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(aT)
						ak = 1
						aU = (ah + ak) & 7
						aV = aN - ak
						if aV != 0 {
							ah = aU
							av = av + ak
							aw = aw + ak
							aN = aV
							continue
						}
						break
						break
					}
					ap = aU
				}
			} else {
				if t == 0 {
					ap = ag
				} else {
					al = ag
					aB = af
					aC = ae
					aW = t
					for {
						if al == 0 {
							aD = *(*int32)(unsafe.Add(a, uint32(s)))
							aX = 16
							aY = -16711936
							N = 8
							*(*int32)(unsafe.Add(a, uint32(r)+8)) = int32(uint32((aD^base.I32_rotr(aD, aX))&aY)>>(uint(N)%32)) ^ base.I32_rotr(aD, N)
							aE = *(*int32)(unsafe.Add(a, uint32(s)+4))
							*(*int32)(unsafe.Add(a, uint32(r)+12)) = int32(uint32((aE^base.I32_rotr(aE, aX))&aY)>>(uint(N)%32)) ^ base.I32_rotr(aE, N)
							am = r + N
							c = l0 + 200
							cz = *(*int32)(unsafe.Add(a, uint32(f)+60))
							cA = *(*int32)(unsafe.Add(a, uint32(f)+56))
							cB = *(*int32)(unsafe.Add(a, uint32(f)+52))
							cC = *(*int32)(unsafe.Add(a, uint32(f)+48))
							cD = *(*int32)(unsafe.Add(a, uint32(f)+44))
							cE = *(*int32)(unsafe.Add(a, uint32(f)+40))
							cF = *(*int32)(unsafe.Add(a, uint32(f)+36))
							cG = *(*int32)(unsafe.Add(a, uint32(f)+32))
							cH = *(*int32)(unsafe.Add(a, uint32(f)+28))
							cI = *(*int32)(unsafe.Add(a, uint32(f)+24))
							cJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
							cK = *(*int32)(unsafe.Add(a, uint32(f)+16))
							cL = *(*int32)(unsafe.Add(a, uint32(f)+12))
							cM = *(*int32)(unsafe.Add(a, uint32(f)+8))
							cN = *(*int32)(unsafe.Add(a, uint32(f)))
							cO = *(*int32)(unsafe.Add(a, uint32(am)))
							O = cN ^ cO
							l = 14
							e = 1020
							cP = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(O)>>(uint(l)%32))&e)+1024))
							n = 22
							cQ = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(O)>>(uint(n)%32))&e)))
							o = 6
							cR = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(O)>>(uint(o)%32))&e)+2048))
							p = 255
							q = 2
							cS = *(*int32)(unsafe.Add(a, uint32(c+O&p<<(uint(q)%32))+3072))
							cT = *(*int32)(unsafe.Add(a, uint32(f)+4))
							cU = *(*int32)(unsafe.Add(a, uint32(am)+4))
							P = cP + cQ ^ cR + cS ^ (cT ^ cU)
							cV = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(P)>>(uint(l)%32))&e)+1024))
							cW = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(P)>>(uint(n)%32))&e)))
							cX = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(P)>>(uint(o)%32))&e)+2048))
							cY = *(*int32)(unsafe.Add(a, uint32(c+P&p<<(uint(q)%32))+3072))
							Q = cM ^ (cV + cW ^ cX + cY) ^ O
							cZ = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(Q)>>(uint(l)%32))&e)+1024))
							c0 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(Q)>>(uint(n)%32))&e)))
							c1 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(Q)>>(uint(o)%32))&e)+2048))
							c2 = *(*int32)(unsafe.Add(a, uint32(c+Q&p<<(uint(q)%32))+3072))
							R = cL ^ (cZ + c0 ^ c1 + c2) ^ P
							c3 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(R)>>(uint(l)%32))&e)+1024))
							c4 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(R)>>(uint(n)%32))&e)))
							c5 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(R)>>(uint(o)%32))&e)+2048))
							c6 = *(*int32)(unsafe.Add(a, uint32(c+R&p<<(uint(q)%32))+3072))
							S = cK ^ (c3 + c4 ^ c5 + c6) ^ Q
							c7 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(S)>>(uint(l)%32))&e)+1024))
							c8 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(S)>>(uint(n)%32))&e)))
							c9 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(S)>>(uint(o)%32))&e)+2048))
							da = *(*int32)(unsafe.Add(a, uint32(c+S&p<<(uint(q)%32))+3072))
							T = cJ ^ (c7 + c8 ^ c9 + da) ^ R
							db = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(T)>>(uint(l)%32))&e)+1024))
							dc = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(T)>>(uint(n)%32))&e)))
							dd = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(T)>>(uint(o)%32))&e)+2048))
							de = *(*int32)(unsafe.Add(a, uint32(c+T&p<<(uint(q)%32))+3072))
							U = cI ^ (db + dc ^ dd + de) ^ S
							df = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(U)>>(uint(l)%32))&e)+1024))
							dg = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(U)>>(uint(n)%32))&e)))
							dh = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(U)>>(uint(o)%32))&e)+2048))
							di = *(*int32)(unsafe.Add(a, uint32(c+U&p<<(uint(q)%32))+3072))
							V = cH ^ (df + dg ^ dh + di) ^ T
							dj = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(V)>>(uint(l)%32))&e)+1024))
							dk = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(V)>>(uint(n)%32))&e)))
							dl = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(V)>>(uint(o)%32))&e)+2048))
							dm = *(*int32)(unsafe.Add(a, uint32(c+V&p<<(uint(q)%32))+3072))
							W = cG ^ (dj + dk ^ dl + dm) ^ U
							dn = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(W)>>(uint(l)%32))&e)+1024))
							do = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(W)>>(uint(n)%32))&e)))
							dp = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(W)>>(uint(o)%32))&e)+2048))
							dq = *(*int32)(unsafe.Add(a, uint32(c+W&p<<(uint(q)%32))+3072))
							X = cF ^ (dn + do ^ dp + dq) ^ V
							dr = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(X)>>(uint(l)%32))&e)+1024))
							ds = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(X)>>(uint(n)%32))&e)))
							dt = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(X)>>(uint(o)%32))&e)+2048))
							du = *(*int32)(unsafe.Add(a, uint32(c+X&p<<(uint(q)%32))+3072))
							Y = cE ^ (dr + ds ^ dt + du) ^ W
							dv = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(Y)>>(uint(l)%32))&e)+1024))
							dw = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(Y)>>(uint(n)%32))&e)))
							dx = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(Y)>>(uint(o)%32))&e)+2048))
							dy = *(*int32)(unsafe.Add(a, uint32(c+Y&p<<(uint(q)%32))+3072))
							Z = cD ^ (dv + dw ^ dx + dy) ^ X
							dz = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(Z)>>(uint(l)%32))&e)+1024))
							dA = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(Z)>>(uint(n)%32))&e)))
							dB = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(Z)>>(uint(o)%32))&e)+2048))
							dC = *(*int32)(unsafe.Add(a, uint32(c+Z&p<<(uint(q)%32))+3072))
							aa = cC ^ (dz + dA ^ dB + dC) ^ Y
							dD = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aa)>>(uint(l)%32))&e)+1024))
							dE = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aa)>>(uint(n)%32))&e)))
							dF = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aa)>>(uint(o)%32))&e)+2048))
							dG = *(*int32)(unsafe.Add(a, uint32(c+aa&p<<(uint(q)%32))+3072))
							ab = cB ^ (dD + dE ^ dF + dG) ^ Z
							dH = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ab)>>(uint(l)%32))&e)+1024))
							dI = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ab)>>(uint(n)%32))&e)))
							dJ = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ab)>>(uint(o)%32))&e)+2048))
							dK = *(*int32)(unsafe.Add(a, uint32(c+ab&p<<(uint(q)%32))+3072))
							ac = cA ^ (dH + dI ^ dJ + dK) ^ aa
							dL = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ac)>>(uint(l)%32))&e)+1024))
							dM = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ac)>>(uint(n)%32))&e)))
							dN = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ac)>>(uint(o)%32))&e)+2048))
							dO = *(*int32)(unsafe.Add(a, uint32(c+ac&p<<(uint(q)%32))+3072))
							ad = cz ^ (dL + dM ^ dN + dO) ^ ab
							dP = *(*int32)(unsafe.Add(a, uint32(c+ad&p<<(uint(q)%32))+3072))
							dQ = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ad)>>(uint(o)%32))&e)+2048))
							dR = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ad)>>(uint(l)%32))&e)+1024))
							dS = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ad)>>(uint(n)%32))&e)))
							dT = *(*int32)(unsafe.Add(a, uint32(f)+64))
							dU = *(*int32)(unsafe.Add(a, uint32(f)+68))
							*(*int32)(unsafe.Add(a, uint32(am))) = dU ^ ad
							*(*int32)(unsafe.Add(a, uint32(am)+4)) = dT ^ (dP + (dQ ^ (dS + dR))) ^ ac
							aF = *(*int32)(unsafe.Add(a, uint32(r)+8))
							aZ = 16
							a0 = -16711936
							an = 8
							*(*int32)(unsafe.Add(a, uint32(s))) = int32(uint32((aF^base.I32_rotr(aF, aZ))&a0)>>(uint(an)%32)) ^ base.I32_rotr(aF, an)
							aG = *(*int32)(unsafe.Add(a, uint32(r)+12))
							*(*int32)(unsafe.Add(a, uint32(s)+4)) = int32(uint32((aG^base.I32_rotr(aG, aZ))&a0)>>(uint(an)%32)) ^ base.I32_rotr(aG, an)
						} else {
						}
						a1 = s + al
						dV = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
						a2 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
						*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(a2)
						dW = a2 ^ dV
						*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(dW)
						ao = 1
						a3 = (al + ao) & 7
						a4 = aW - ao
						if a4 != 0 {
							al = a3
							aB = aB + ao
							aC = aC + ao
							aW = a4
							continue
						}
						break
						break
					}
					ap = a3
				}
			}
			*(*int32)(unsafe.Add(a, uint32(aM))) = ap
			m.G0 = r + 16
			aq = aK - t
			if uint32(aq) < uint32(t) {
				a5 = aq
			} else {
				a5 = t
			}
			if aq != 0 {
				ar = ae + t
				as = af + t
				at = aq
				au = a5
				ae = ar
				af = as
				aK = at
				t = au
				continue
			}
			break
			break
		}
		dX = *(*int32)(unsafe.Add(a, uint32(u)+12))
		a6 = dX
	} else {
		a6 = aH
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = a6
	m.G0 = u + 16
	return 1
}
func Fn19717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bR, u, aV, b, aW, aX, s, x, aB, y, aC, aY, aD, t, aE, bS int32
	var aZ, bT, e, a0, bU, z, A, aF, aG, a1, aH, a2, a3, v, aI, B int32
	var bV, bW, bX, bY, bZ, a4, b0, b1, C, f, g, b2, h, c, b3, i int32
	var b4, j, b5, a5, b6, b7, D, b8, b9, ca, cb, a6, cc, E, cd, ce int32
	var cf, cg, a7, ch, ci, F, cj, ck, cl, cm, a8, cn, co, G, cp, cq int32
	var cr, cs, a9, ct, H, cu, cv, cw, cx, ba, cy, cz, I, cA, cB, cC int32
	var cD, bb, cE, cF, J, cG, cH, cI, cJ, bc, cK, K, cL, cM, cN, cO int32
	var bd, cP, cQ, L, cR, cS, cT, cU, be, cV, cW, N, cX, cY, cZ, c0 int32
	var aJ, c1, O, c2, c3, c4, c5, aK, c6, c7, c8, c9, P, Q, R, da int32
	var S, k, db, T, dc, U, dd, bf, de, df, V, dg, dh, di, dj, bg int32
	var dk, W, dl, dm, dn, do, bh, dp, dq, X, dr, ds, dt, du, bi, bj int32
	var aL, bk, bl, Y, aM, bm, dv, dw, bn, Z, bo, bp, aa, aN, aO, bq int32
	var aP, br, bs, w, aQ, ab, dx, dy, dz, dA, dB, bt, dC, dD, ac, l int32
	var n, dE, o, d, dF, p, dG, q, dH, bu, dI, dJ, ad, dK, dL, dM int32
	var dN, bv, dO, ae, dP, dQ, dR, dS, bw, dT, dU, af, dV, dW, dX, dY int32
	var bx, dZ, d0, ag, d1, d2, d3, d4, by, d5, ah, d6, d7, d8, d9, bz int32
	var ea, eb, ai, ec, ed, ee, ef, bA, eg, eh, aj, ei, ej, ek, el, bB int32
	var em, ak, en, eo, ep, eq, bC, er, es, al, et, eu, ev, ew, bD, ex int32
	var ey, am, ez, eA, eB, eC, aR, eD, an, eE, eF, eG, eH, aS, eI, eJ int32
	var eK, eL, ao, ap, aq, eM, ar, r, eN, as, eO, at, eP, bE, eQ, eR int32
	var au, eS, eT, eU, eV, bF, eW, av, eX, eY, eZ, e0, bG, e1, e2, aw int32
	var e3, e4, e5, e6, bH, bI, aT, bJ, bK, ax, aU, bL, e7, bM, e8, ay int32
	var bN, bO, az, aA, bP, e9, bQ int32
	bR = m.G0
	u = bR - 16
	m.G0 = u
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aV
	if l3 != 0 {
		b = l0 + 128
		aW = 1073741824
		if uint32(aW) <= uint32(l3) {
			aX = aW
		} else {
			aX = l3
		}
		s = l0 + 32
		aB = l1
		aC = l2
		aD = l3
		aE = aX
		x = aB
		y = aC
		aY = aD
		t = aE
		for {
			bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			aZ = 1
			bT = m.G0
			e = bT - 16
			m.G0 = e
			a0 = u + 12
			bU = *(*int32)(unsafe.Add(a, uint32(a0)))
			z = bU & 7
			if int32(uint32(bS)>>(uint(aZ)%32))&aZ != 0 {
				if t == 0 {
					az = z
				} else {
					A = z
					aF = y
					aG = x
					a1 = t
					for {
						if A == 0 {
							aH = *(*int32)(unsafe.Add(a, uint32(s)))
							a2 = 16
							a3 = -16711936
							v = 8
							*(*int32)(unsafe.Add(a, uint32(e)+8)) = int32(uint32((aH^base.I32_rotr(aH, a2))&a3)>>(uint(v)%32)) ^ base.I32_rotr(aH, v)
							aI = *(*int32)(unsafe.Add(a, uint32(s)+4))
							*(*int32)(unsafe.Add(a, uint32(e)+12)) = int32(uint32((aI^base.I32_rotr(aI, a2))&a3)>>(uint(v)%32)) ^ base.I32_rotr(aI, v)
							B = e + v
							bV = *(*int32)(unsafe.Add(a, uint32(b)+88))
							bW = *(*int32)(unsafe.Add(a, uint32(b)+64))
							bX = *(*int32)(unsafe.Add(a, uint32(b)+40))
							bY = *(*int32)(unsafe.Add(a, uint32(b)+16))
							bZ = *(*int32)(unsafe.Add(a, uint32(B)))
							a4 = *(*int32)(unsafe.Add(a, uint32(B)+4))
							b0 = *(*int32)(unsafe.Add(a, uint32(b)))
							b1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
							C = base.I32_rotl(a4+b0, b1)
							f = 255
							g = 2
							b2 = *(*int32)(unsafe.Add(a, uint32(C&f<<(uint(g)%32))+uint32(_consts[111])))
							h = 6
							c = 1020
							b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(h)%32))&c)+uint32(_consts[112])))
							i = 22
							b4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(i)%32))&c)+uint32(_consts[113])))
							j = 14
							b5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(j)%32))&c)+uint32(_consts[114])))
							a5 = bZ ^ (b2 ^ b3 - b4 + b5)
							b6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
							b7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
							D = base.I32_rotl(a5^b6, b7)
							b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(j)%32))&c)+uint32(_consts[114])))
							b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(i)%32))&c)+uint32(_consts[113])))
							ca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(h)%32))&c)+uint32(_consts[112])))
							cb = *(*int32)(unsafe.Add(a, uint32(D&f<<(uint(g)%32))+uint32(_consts[111])))
							a6 = b8 ^ (b9 + (ca - cb)) ^ a4
							cc = *(*int32)(unsafe.Add(a, uint32(b)+20))
							E = base.I32_rotl(bY-a6, cc)
							cd = *(*int32)(unsafe.Add(a, uint32(E&f<<(uint(g)%32))+uint32(_consts[111])))
							ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(h)%32))&c)+uint32(_consts[112])))
							cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(i)%32))&c)+uint32(_consts[113])))
							cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(j)%32))&c)+uint32(_consts[114])))
							a7 = cd + ce ^ cf - cg ^ a5
							ch = *(*int32)(unsafe.Add(a, uint32(b)+24))
							ci = *(*int32)(unsafe.Add(a, uint32(b)+28))
							F = base.I32_rotl(a7+ch, ci)
							cj = *(*int32)(unsafe.Add(a, uint32(F&f<<(uint(g)%32))+uint32(_consts[111])))
							ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(h)%32))&c)+uint32(_consts[112])))
							cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(i)%32))&c)+uint32(_consts[113])))
							cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(j)%32))&c)+uint32(_consts[114])))
							a8 = cj ^ ck - cl + cm ^ a6
							cn = *(*int32)(unsafe.Add(a, uint32(b)+32))
							co = *(*int32)(unsafe.Add(a, uint32(b)+36))
							G = base.I32_rotl(a8^cn, co)
							cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(j)%32))&c)+uint32(_consts[114])))
							cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(i)%32))&c)+uint32(_consts[113])))
							cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(h)%32))&c)+uint32(_consts[112])))
							cs = *(*int32)(unsafe.Add(a, uint32(G&f<<(uint(g)%32))+uint32(_consts[111])))
							a9 = cp ^ (cq + (cr - cs)) ^ a7
							ct = *(*int32)(unsafe.Add(a, uint32(b)+44))
							H = base.I32_rotl(bX-a9, ct)
							cu = *(*int32)(unsafe.Add(a, uint32(H&f<<(uint(g)%32))+uint32(_consts[111])))
							cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(h)%32))&c)+uint32(_consts[112])))
							cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(i)%32))&c)+uint32(_consts[113])))
							cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(j)%32))&c)+uint32(_consts[114])))
							ba = cu + cv ^ cw - cx ^ a8
							cy = *(*int32)(unsafe.Add(a, uint32(b)+48))
							cz = *(*int32)(unsafe.Add(a, uint32(b)+52))
							I = base.I32_rotl(ba+cy, cz)
							cA = *(*int32)(unsafe.Add(a, uint32(I&f<<(uint(g)%32))+uint32(_consts[111])))
							cB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(h)%32))&c)+uint32(_consts[112])))
							cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(i)%32))&c)+uint32(_consts[113])))
							cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(j)%32))&c)+uint32(_consts[114])))
							bb = cA ^ cB - cC + cD ^ a9
							cE = *(*int32)(unsafe.Add(a, uint32(b)+56))
							cF = *(*int32)(unsafe.Add(a, uint32(b)+60))
							J = base.I32_rotl(bb^cE, cF)
							cG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(j)%32))&c)+uint32(_consts[114])))
							cH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(i)%32))&c)+uint32(_consts[113])))
							cI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(h)%32))&c)+uint32(_consts[112])))
							cJ = *(*int32)(unsafe.Add(a, uint32(J&f<<(uint(g)%32))+uint32(_consts[111])))
							bc = cG ^ (cH + (cI - cJ)) ^ ba
							cK = *(*int32)(unsafe.Add(a, uint32(b)+68))
							K = base.I32_rotl(bW-bc, cK)
							cL = *(*int32)(unsafe.Add(a, uint32(K&f<<(uint(g)%32))+uint32(_consts[111])))
							cM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(h)%32))&c)+uint32(_consts[112])))
							cN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(i)%32))&c)+uint32(_consts[113])))
							cO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(j)%32))&c)+uint32(_consts[114])))
							bd = cL + cM ^ cN - cO ^ bb
							cP = *(*int32)(unsafe.Add(a, uint32(b)+72))
							cQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
							L = base.I32_rotl(bd+cP, cQ)
							cR = *(*int32)(unsafe.Add(a, uint32(L&f<<(uint(g)%32))+uint32(_consts[111])))
							cS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(h)%32))&c)+uint32(_consts[112])))
							cT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(i)%32))&c)+uint32(_consts[113])))
							cU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(j)%32))&c)+uint32(_consts[114])))
							be = cR ^ cS - cT + cU ^ bc
							cV = *(*int32)(unsafe.Add(a, uint32(b)+80))
							cW = *(*int32)(unsafe.Add(a, uint32(b)+84))
							N = base.I32_rotl(be^cV, cW)
							cX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(j)%32))&c)+uint32(_consts[114])))
							cY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(i)%32))&c)+uint32(_consts[113])))
							cZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(h)%32))&c)+uint32(_consts[112])))
							c0 = *(*int32)(unsafe.Add(a, uint32(N&f<<(uint(g)%32))+uint32(_consts[111])))
							aJ = cX ^ (cY + (cZ - c0)) ^ bd
							c1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
							O = base.I32_rotl(bV-aJ, c1)
							c2 = *(*int32)(unsafe.Add(a, uint32(O&f<<(uint(g)%32))+uint32(_consts[111])))
							c3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(h)%32))&c)+uint32(_consts[112])))
							c4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(i)%32))&c)+uint32(_consts[113])))
							c5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(j)%32))&c)+uint32(_consts[114])))
							aK = c2 + c3 ^ c4 - c5 ^ be
							c6 = *(*int32)(unsafe.Add(a, uint32(b)+128))
							if c6 != 0 {
								bi = aJ
								bj = aK
							} else {
								c7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
								c8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
								c9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
								P = base.I32_rotl(c8+aK, c9)
								Q = 255
								R = 2
								da = *(*int32)(unsafe.Add(a, uint32(P&Q<<(uint(R)%32))+uint32(_consts[111])))
								S = 6
								k = 1020
								db = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(S)%32))&k)+uint32(_consts[112])))
								T = 22
								dc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(T)%32))&k)+uint32(_consts[113])))
								U = 14
								dd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(U)%32))&k)+uint32(_consts[114])))
								bf = da ^ db - dc + dd ^ aJ
								de = *(*int32)(unsafe.Add(a, uint32(b)+104))
								df = *(*int32)(unsafe.Add(a, uint32(b)+108))
								V = base.I32_rotl(bf^de, df)
								dg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(U)%32))&k)+uint32(_consts[114])))
								dh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(T)%32))&k)+uint32(_consts[113])))
								di = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(S)%32))&k)+uint32(_consts[112])))
								dj = *(*int32)(unsafe.Add(a, uint32(V&Q<<(uint(R)%32))+uint32(_consts[111])))
								bg = dg ^ (dh + (di - dj)) ^ aK
								dk = *(*int32)(unsafe.Add(a, uint32(b)+116))
								W = base.I32_rotl(c7-bg, dk)
								dl = *(*int32)(unsafe.Add(a, uint32(W&Q<<(uint(R)%32))+uint32(_consts[111])))
								dm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(S)%32))&k)+uint32(_consts[112])))
								dn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(T)%32))&k)+uint32(_consts[113])))
								do = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(U)%32))&k)+uint32(_consts[114])))
								bh = dl + dm ^ dn - do ^ bf
								dp = *(*int32)(unsafe.Add(a, uint32(b)+120))
								dq = *(*int32)(unsafe.Add(a, uint32(b)+124))
								X = base.I32_rotl(bh+dp, dq)
								dr = *(*int32)(unsafe.Add(a, uint32(X&Q<<(uint(R)%32))+uint32(_consts[111])))
								ds = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(S)%32))&k)+uint32(_consts[112])))
								dt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(T)%32))&k)+uint32(_consts[113])))
								du = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(U)%32))&k)+uint32(_consts[114])))
								bi = bh
								bj = dr ^ ds - dt + du ^ bg
							}
							*(*int32)(unsafe.Add(a, uint32(B))) = bj
							*(*int32)(unsafe.Add(a, uint32(B)+4)) = bi
							aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
							bk = 16
							bl = -16711936
							Y = 8
							*(*int32)(unsafe.Add(a, uint32(s))) = int32(uint32((aL^base.I32_rotr(aL, bk))&bl)>>(uint(Y)%32)) ^ base.I32_rotr(aL, Y)
							aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
							*(*int32)(unsafe.Add(a, uint32(s)+4)) = int32(uint32((aM^base.I32_rotr(aM, bk))&bl)>>(uint(Y)%32)) ^ base.I32_rotr(aM, Y)
						} else {
						}
						bm = s + A
						dv = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
						dw = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
						bn = dv ^ dw
						*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(bn)
						*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(bn)
						Z = 1
						bo = (A + Z) & 7
						bp = a1 - Z
						if bp != 0 {
							A = bo
							aF = aF + Z
							aG = aG + Z
							a1 = bp
							continue
						}
						break
						break
					}
					az = bo
				}
			} else {
				if t == 0 {
					az = z
				} else {
					aa = z
					aN = y
					aO = x
					bq = t
					for {
						if aa == 0 {
							aP = *(*int32)(unsafe.Add(a, uint32(s)))
							br = 16
							bs = -16711936
							w = 8
							*(*int32)(unsafe.Add(a, uint32(e)+8)) = int32(uint32((aP^base.I32_rotr(aP, br))&bs)>>(uint(w)%32)) ^ base.I32_rotr(aP, w)
							aQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
							*(*int32)(unsafe.Add(a, uint32(e)+12)) = int32(uint32((aQ^base.I32_rotr(aQ, br))&bs)>>(uint(w)%32)) ^ base.I32_rotr(aQ, w)
							ab = e + w
							dx = *(*int32)(unsafe.Add(a, uint32(b)+88))
							dy = *(*int32)(unsafe.Add(a, uint32(b)+64))
							dz = *(*int32)(unsafe.Add(a, uint32(b)+40))
							dA = *(*int32)(unsafe.Add(a, uint32(b)+16))
							dB = *(*int32)(unsafe.Add(a, uint32(ab)))
							bt = *(*int32)(unsafe.Add(a, uint32(ab)+4))
							dC = *(*int32)(unsafe.Add(a, uint32(b)))
							dD = *(*int32)(unsafe.Add(a, uint32(b)+4))
							ac = base.I32_rotl(bt+dC, dD)
							l = 255
							n = 2
							dE = *(*int32)(unsafe.Add(a, uint32(ac&l<<(uint(n)%32))+uint32(_consts[111])))
							o = 6
							d = 1020
							dF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(o)%32))&d)+uint32(_consts[112])))
							p = 22
							dG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(p)%32))&d)+uint32(_consts[113])))
							q = 14
							dH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(q)%32))&d)+uint32(_consts[114])))
							bu = dB ^ (dE ^ dF - dG + dH)
							dI = *(*int32)(unsafe.Add(a, uint32(b)+8))
							dJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
							ad = base.I32_rotl(bu^dI, dJ)
							dK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(q)%32))&d)+uint32(_consts[114])))
							dL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(p)%32))&d)+uint32(_consts[113])))
							dM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(o)%32))&d)+uint32(_consts[112])))
							dN = *(*int32)(unsafe.Add(a, uint32(ad&l<<(uint(n)%32))+uint32(_consts[111])))
							bv = dK ^ (dL + (dM - dN)) ^ bt
							dO = *(*int32)(unsafe.Add(a, uint32(b)+20))
							ae = base.I32_rotl(dA-bv, dO)
							dP = *(*int32)(unsafe.Add(a, uint32(ae&l<<(uint(n)%32))+uint32(_consts[111])))
							dQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(o)%32))&d)+uint32(_consts[112])))
							dR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(p)%32))&d)+uint32(_consts[113])))
							dS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(q)%32))&d)+uint32(_consts[114])))
							bw = dP + dQ ^ dR - dS ^ bu
							dT = *(*int32)(unsafe.Add(a, uint32(b)+24))
							dU = *(*int32)(unsafe.Add(a, uint32(b)+28))
							af = base.I32_rotl(bw+dT, dU)
							dV = *(*int32)(unsafe.Add(a, uint32(af&l<<(uint(n)%32))+uint32(_consts[111])))
							dW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(o)%32))&d)+uint32(_consts[112])))
							dX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(p)%32))&d)+uint32(_consts[113])))
							dY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(q)%32))&d)+uint32(_consts[114])))
							bx = dV ^ dW - dX + dY ^ bv
							dZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
							d0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
							ag = base.I32_rotl(bx^dZ, d0)
							d1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(q)%32))&d)+uint32(_consts[114])))
							d2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(p)%32))&d)+uint32(_consts[113])))
							d3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(o)%32))&d)+uint32(_consts[112])))
							d4 = *(*int32)(unsafe.Add(a, uint32(ag&l<<(uint(n)%32))+uint32(_consts[111])))
							by = d1 ^ (d2 + (d3 - d4)) ^ bw
							d5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
							ah = base.I32_rotl(dz-by, d5)
							d6 = *(*int32)(unsafe.Add(a, uint32(ah&l<<(uint(n)%32))+uint32(_consts[111])))
							d7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(o)%32))&d)+uint32(_consts[112])))
							d8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(p)%32))&d)+uint32(_consts[113])))
							d9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(q)%32))&d)+uint32(_consts[114])))
							bz = d6 + d7 ^ d8 - d9 ^ bx
							ea = *(*int32)(unsafe.Add(a, uint32(b)+48))
							eb = *(*int32)(unsafe.Add(a, uint32(b)+52))
							ai = base.I32_rotl(bz+ea, eb)
							ec = *(*int32)(unsafe.Add(a, uint32(ai&l<<(uint(n)%32))+uint32(_consts[111])))
							ed = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(o)%32))&d)+uint32(_consts[112])))
							ee = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(p)%32))&d)+uint32(_consts[113])))
							ef = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(q)%32))&d)+uint32(_consts[114])))
							bA = ec ^ ed - ee + ef ^ by
							eg = *(*int32)(unsafe.Add(a, uint32(b)+56))
							eh = *(*int32)(unsafe.Add(a, uint32(b)+60))
							aj = base.I32_rotl(bA^eg, eh)
							ei = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(q)%32))&d)+uint32(_consts[114])))
							ej = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(p)%32))&d)+uint32(_consts[113])))
							ek = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(o)%32))&d)+uint32(_consts[112])))
							el = *(*int32)(unsafe.Add(a, uint32(aj&l<<(uint(n)%32))+uint32(_consts[111])))
							bB = ei ^ (ej + (ek - el)) ^ bz
							em = *(*int32)(unsafe.Add(a, uint32(b)+68))
							ak = base.I32_rotl(dy-bB, em)
							en = *(*int32)(unsafe.Add(a, uint32(ak&l<<(uint(n)%32))+uint32(_consts[111])))
							eo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(o)%32))&d)+uint32(_consts[112])))
							ep = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(p)%32))&d)+uint32(_consts[113])))
							eq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(q)%32))&d)+uint32(_consts[114])))
							bC = en + eo ^ ep - eq ^ bA
							er = *(*int32)(unsafe.Add(a, uint32(b)+72))
							es = *(*int32)(unsafe.Add(a, uint32(b)+76))
							al = base.I32_rotl(bC+er, es)
							et = *(*int32)(unsafe.Add(a, uint32(al&l<<(uint(n)%32))+uint32(_consts[111])))
							eu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(o)%32))&d)+uint32(_consts[112])))
							ev = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(p)%32))&d)+uint32(_consts[113])))
							ew = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(q)%32))&d)+uint32(_consts[114])))
							bD = et ^ eu - ev + ew ^ bB
							ex = *(*int32)(unsafe.Add(a, uint32(b)+80))
							ey = *(*int32)(unsafe.Add(a, uint32(b)+84))
							am = base.I32_rotl(bD^ex, ey)
							ez = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(q)%32))&d)+uint32(_consts[114])))
							eA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(p)%32))&d)+uint32(_consts[113])))
							eB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(o)%32))&d)+uint32(_consts[112])))
							eC = *(*int32)(unsafe.Add(a, uint32(am&l<<(uint(n)%32))+uint32(_consts[111])))
							aR = ez ^ (eA + (eB - eC)) ^ bC
							eD = *(*int32)(unsafe.Add(a, uint32(b)+92))
							an = base.I32_rotl(dx-aR, eD)
							eE = *(*int32)(unsafe.Add(a, uint32(an&l<<(uint(n)%32))+uint32(_consts[111])))
							eF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(o)%32))&d)+uint32(_consts[112])))
							eG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(p)%32))&d)+uint32(_consts[113])))
							eH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(q)%32))&d)+uint32(_consts[114])))
							aS = eE + eF ^ eG - eH ^ bD
							eI = *(*int32)(unsafe.Add(a, uint32(b)+128))
							if eI != 0 {
								bH = aR
								bI = aS
							} else {
								eJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
								eK = *(*int32)(unsafe.Add(a, uint32(b)+96))
								eL = *(*int32)(unsafe.Add(a, uint32(b)+100))
								ao = base.I32_rotl(eK+aS, eL)
								ap = 255
								aq = 2
								eM = *(*int32)(unsafe.Add(a, uint32(ao&ap<<(uint(aq)%32))+uint32(_consts[111])))
								ar = 6
								r = 1020
								eN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(ar)%32))&r)+uint32(_consts[112])))
								as = 22
								eO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(as)%32))&r)+uint32(_consts[113])))
								at = 14
								eP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(at)%32))&r)+uint32(_consts[114])))
								bE = eM ^ eN - eO + eP ^ aR
								eQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
								eR = *(*int32)(unsafe.Add(a, uint32(b)+108))
								au = base.I32_rotl(bE^eQ, eR)
								eS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(at)%32))&r)+uint32(_consts[114])))
								eT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(as)%32))&r)+uint32(_consts[113])))
								eU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(ar)%32))&r)+uint32(_consts[112])))
								eV = *(*int32)(unsafe.Add(a, uint32(au&ap<<(uint(aq)%32))+uint32(_consts[111])))
								bF = eS ^ (eT + (eU - eV)) ^ aS
								eW = *(*int32)(unsafe.Add(a, uint32(b)+116))
								av = base.I32_rotl(eJ-bF, eW)
								eX = *(*int32)(unsafe.Add(a, uint32(av&ap<<(uint(aq)%32))+uint32(_consts[111])))
								eY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(ar)%32))&r)+uint32(_consts[112])))
								eZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(as)%32))&r)+uint32(_consts[113])))
								e0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(at)%32))&r)+uint32(_consts[114])))
								bG = eX + eY ^ eZ - e0 ^ bE
								e1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
								e2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
								aw = base.I32_rotl(bG+e1, e2)
								e3 = *(*int32)(unsafe.Add(a, uint32(aw&ap<<(uint(aq)%32))+uint32(_consts[111])))
								e4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(ar)%32))&r)+uint32(_consts[112])))
								e5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(as)%32))&r)+uint32(_consts[113])))
								e6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(at)%32))&r)+uint32(_consts[114])))
								bH = bG
								bI = e3 ^ e4 - e5 + e6 ^ bF
							}
							*(*int32)(unsafe.Add(a, uint32(ab))) = bI
							*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bH
							aT = *(*int32)(unsafe.Add(a, uint32(e)+8))
							bJ = 16
							bK = -16711936
							ax = 8
							*(*int32)(unsafe.Add(a, uint32(s))) = int32(uint32((aT^base.I32_rotr(aT, bJ))&bK)>>(uint(ax)%32)) ^ base.I32_rotr(aT, ax)
							aU = *(*int32)(unsafe.Add(a, uint32(e)+12))
							*(*int32)(unsafe.Add(a, uint32(s)+4)) = int32(uint32((aU^base.I32_rotr(aU, bJ))&bK)>>(uint(ax)%32)) ^ base.I32_rotr(aU, ax)
						} else {
						}
						bL = s + aa
						e7 = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
						bM = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
						*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(bM)
						e8 = bM ^ e7
						*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(e8)
						ay = 1
						bN = (aa + ay) & 7
						bO = bq - ay
						if bO != 0 {
							aa = bN
							aN = aN + ay
							aO = aO + ay
							bq = bO
							continue
						}
						break
						break
					}
					az = bN
				}
			}
			*(*int32)(unsafe.Add(a, uint32(a0))) = az
			m.G0 = e + 16
			aA = aY - t
			if uint32(aA) < uint32(t) {
				bP = aA
			} else {
				bP = t
			}
			if aA != 0 {
				aB = x + t
				aC = y + t
				aD = aA
				aE = bP
				x = aB
				y = aC
				aY = aD
				t = aE
				continue
			}
			break
			break
		}
		e9 = *(*int32)(unsafe.Add(a, uint32(u)+12))
		bQ = e9
	} else {
		bQ = aV
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bQ
	m.G0 = u + 16
	return 1
}
func Fn19991(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, z, g, c, A, n, B, o, C, h, D, E, F, G, p, H int32
	var q, I, r, s, i, J, t, u, b, k, K, L, N, O, P, Q int32
	var R, S, T, U, V, j, v, W, e, X, d, Y, Z, aa, w, x int32
	var ab, y, ac, ad, ae, af, f int32
	var ag, ah, ai, aj, ak, al, am, an, ao int64
	_ = ad
	l = 0
	z = m.G0
	g = z - 240
	m.G0 = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l0 != 0 {
		goto d
	}
	n = l
e:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+150)))
	o = Fn19971(m, c, n, -1, B, l0, g+4, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	switch o {
	case 0:
		goto f
	default:
		f = o
	case 7:
		goto g
	}
a:
	m.G0 = g + 240
	return f
f:
	u = g + 8
	b = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = 232
	base.MemoryCopy(m, u, b, k)
	base.MemoryCopy(m, b, l0, k)
	base.MemoryCopy(m, l0, u, k)
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+150)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+150)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = P
	ag = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(l0)+164)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(l0)+172)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+180))
	*(*int64)(unsafe.Add(a, uint32(l0)+180)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(l0)+188)) = aj
	T = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = U + 1
	V = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	if 0 < V {
		goto h
	}
i:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+151)))
	if ac != 0 {
		goto j
	}
c:
	Fn19921(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	f = y
	goto a
g:
	h = 7
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if D != 0 {
		f = h
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if E != 0 {
		f = h
		goto a
	}
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+87)) = uint8(F)
	G = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if 0 < G {
		goto k
	}
l:
	p = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+308)) = uint16(p)
	H = *(*int32)(unsafe.Add(a, uint32(c)+304))
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = H + 1
	q = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if q == p {
		f = h
		goto a
	}
	Fn19984(m, q, 8397351, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 7
	s = *(*int32)(unsafe.Add(a, uint32(r)+168))
	if s == 0 {
		f = h
		goto a
	}
	i = s
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 7
	J = *(*int32)(unsafe.Add(a, uint32(i)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = J + 1
	t = *(*int32)(unsafe.Add(a, uint32(i)+168))
	if t != 0 {
		i = t
		goto m
	}
	f = h
	goto a
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	n = A
	goto e
b:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = 1
	goto l
h:
	j = 0
	v = l
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = W + j
	X = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	d = X + j
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d+17))))
	if Y&144 == 0 {
		goto o
	}
p:
	Fn20049(m, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
q:
	ak = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ao
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 0
	w = 1
	*(*uint16)(unsafe.Add(a, uint32(e+16))) = uint16(w)
	x = v + w
	ab = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	if x < ab {
		j = j + 40
		v = x
		goto n
	}
	goto i
o:
	Z = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if Z == 0 {
		goto q
	}
	goto p
j:
	ad = Fn19982(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn20109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[115]))))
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
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[116]))))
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
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[115]))))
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
func Fn20313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn20312(m, l0, 66, e)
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
	p = Fn20065(m, l0, e)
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
	ak = Fn19936(m, l0)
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
	H = Fn20109(m, E, f+8, F, G)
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
	Fn20353(m, l0)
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
	Fn20312(m, l0, 66, e)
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
	if q == 14052 {
		goto w
	}
	t = q
x:
	if t == 14053 {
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
	V = *(*int32)(unsafe.Add(a, _consts[117]))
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
func Fn20367(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 80221
	*(*int32)(unsafe.Add(a, uint32(b))) = 8646157
	y = 11
	Fn19918(m, y, 9006668, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80238
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8646157
	D = 11
	Fn19918(m, D, 9006668, j+-48)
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
	X = *(*int32)(unsafe.Add(a, _consts[118]))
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
	ak = Fn20331(m, f, r, d)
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
	Fn19977(m, i)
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
	aq = Fn20331(m, f, 0, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	l = aq
	goto c
l:
	E = Fn20281(m, f, d, j+-8, j+-4)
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
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 80258
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8646157
	H = 11
	Fn19918(m, H, 9006668, j+-32)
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
func Fn20802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	z = Fn20636(m, l2, f+12, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b = Fn19943(m, y, 52)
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
	c = Fn19943(m, E, 52)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn19924(m, K, b)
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
	Fn19924(m, aa, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
c:
	W = Fn20772(m, l0, l, 3)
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
	Fn19984(m, e, 9244169, f)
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
	d = Fn19943(m, P, 52)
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
func Fn21158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, k, C, b, U, D, V, W, X, e, E, Y, Z, aa, F, ab int32
	var n, ac, r, ad, G, ae, af, H, s, ag, ah, ai, aj, ak, al, a5 int32
	var am, f, a6, l, t, u, c, an, I, ao, ap, aq, g, J, ar, as int32
	var at, K, au, o, av, v, aw, L, ax, ay, N, w, az, aA, aB, aC int32
	var aD, aE, a7, aF, h, a8, x, y, aG, d, aH, O, aI, aJ, aK, i int32
	var P, aL, aM, aN, Q, aO, p, aP, z, aQ, R, aR, aS, S, A, aT int32
	var aU, aV, aW, aX, aY, a9, aZ, j, ba, q, B, a0, a1, T int32
	var a2, a3 int64
	a4 = m.G0
	k = a4 - 16
	m.G0 = k
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l1 <= C {
		goto h
	}
	b = l0 + C
	U = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	D = U & 255
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	if 0 <= U {
		goto i
	}
	V = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	W = V & 255
	if 0 <= V {
		goto j
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if 0 <= X {
		goto k
	}
	e = k + 8
	E = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= E {
		goto l
	}
	Y = 255
	Z = E & Y
	aa = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	F = aa & Y
	if 0 <= aa {
		goto m
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	n = (ab&127 | Z<<14) & 2080895
	if 0 <= ab {
		goto n
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	r = (F<<14 | ac&127) & 2080895
	if 0 <= ac {
		goto o
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	G = ad | n<<14
	ae = base.I32_extend8_s(ad)
	if 0 <= ae {
		goto p
	}
	af = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	H = af&255 | r<<14
	s = r | n<<7
	if 0 <= af {
		goto q
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	ah = ag&255 | G<<14
	if 0 <= ag {
		goto r
	}
	aj = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	ak = aj&255 | H<<14
	al = ah & 2080895
	if 0 <= aj {
		goto s
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	am = 15
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(ak<<8&532709120|(a5|al<<(uint(am)%32))) | base.I64_extend_i32_u(int32(uint32(ae)>>3)&am|s<<4)<<32
	f = 9
a:
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = a6 & 2147483647
	t = f
d:
	u = t + C
	if uint32(l) <= 1 {
		goto t
	}
	a1 = u
	a3 = (a2+base.I64_extend_i32_u(l+2147483646))&2147483647 | a2&9223372032559808512
u:
	*(*int32)(unsafe.Add(a, uint32(l2))) = a1
	*(*int64)(unsafe.Add(a, uint32(l3))) = a3
v:
	T = 0
g:
	m.G0 = k + 16
	return T
h:
	*(*int64)(unsafe.Add(a, uint32(l3))) = -1
	T = 1
	goto g
i:
	l = D
	t = 1
	goto d
j:
	l = D<<7&16256 | W
	t = 2
	goto d
k:
	l = W<<7&16256 | D<<14&2080768 | X
	t = 3
	goto d
l:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(E) & 255
	f = 1
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(Z<<7&16256 | F)
	f = 2
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(n | F<<7&16256)
	f = 3
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(r | n<<7)
	f = 4
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(G|r<<7) | base.I64_extend_i32_u(int32(uint32(n)>>18))<<32
	f = 5
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(H|G<<7&266354560) | base.I64_extend_i32_u(int32(uint32(s)>>18))<<32
	f = 6
	goto a
r:
	ai = 7
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(ah&-266354561|H<<(uint(ai)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(s)>>11))<<32
	f = ai
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(ak&-266354561|al<<7) | base.I64_extend_i32_u(int32(uint32(s)>>4))<<32
	f = 8
	goto a
t:
	if l == 0 {
		goto w
	}
	c = l0 + u
	an = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	I = an & 255
	if 0 <= an {
		goto x
	}
	ao = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	ap = ao & 255
	if 0 <= ao {
		goto y
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if 0 <= aq {
		goto z
	}
	g = k + 8
	J = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= J {
		goto A
	}
	ar = 255
	as = J & ar
	at = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	K = at & ar
	if 0 <= at {
		goto B
	}
	au = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	o = (au&127 | as<<14) & 2080895
	if 0 <= au {
		goto C
	}
	av = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	v = (K<<14 | av&127) & 2080895
	if 0 <= av {
		goto D
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	L = aw | o<<14
	ax = base.I32_extend8_s(aw)
	if 0 <= ax {
		goto E
	}
	ay = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	N = ay&255 | v<<14
	w = v | o<<7
	if 0 <= ay {
		goto F
	}
	az = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	aA = az&255 | L<<14
	if 0 <= az {
		goto G
	}
	aC = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	aD = aC&255 | N<<14
	aE = aA & 2080895
	if 0 <= aC {
		goto H
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	aF = 15
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(aD<<8&532709120|(a7|aE<<(uint(aF)%32))) | base.I64_extend_i32_u(int32(uint32(ax)>>3)&aF|w<<4)<<32
	h = 9
b:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	x = h
	y = a8 & 2147483647
e:
	aG = x + u
	d = l0 + aG
	aH = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	O = aH & 255
	if 0 <= aH {
		q = O
		B = 1
		goto f
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	aJ = aI & 255
	if 0 <= aI {
		goto I
	}
	aK = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if 0 <= aK {
		goto J
	}
	i = k + 8
	P = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if 0 <= P {
		goto K
	}
	aL = 255
	aM = P & aL
	aN = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	Q = aN & aL
	if 0 <= aN {
		goto L
	}
	aO = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	p = (aO&127 | aM<<14) & 2080895
	if 0 <= aO {
		goto M
	}
	aP = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	z = (Q<<14 | aP&127) & 2080895
	if 0 <= aP {
		goto N
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	R = aQ | p<<14
	aR = base.I32_extend8_s(aQ)
	if 0 <= aR {
		goto O
	}
	aS = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	S = aS&255 | z<<14
	A = z | p<<7
	if 0 <= aS {
		goto P
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	aU = aT&255 | R<<14
	if 0 <= aT {
		goto Q
	}
	aW = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	aX = aW&255 | S<<14
	aY = aU & 2080895
	if 0 <= aW {
		goto R
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	aZ = 15
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aX<<8&532709120|(a9|aY<<(uint(aZ)%32))) | base.I64_extend_i32_u(int32(uint32(aR)>>3)&aZ|A<<4)<<32
	j = 9
c:
	ba = *(*int32)(unsafe.Add(a, uint32(k)+8))
	q = ba & 2147483647
	B = j
f:
	a0 = 1
	if uint32(q) <= uint32(a0) {
		goto S
	}
	a1 = B + aG
	a3 = base.I64_extend_i32_u((q+2147483646)&2147483647) | base.I64_extend_i32_u(y)<<32
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	goto v
x:
	x = 1
	y = I
	goto e
y:
	x = 2
	y = I<<7&16256 | ap
	goto e
z:
	x = 3
	y = ap<<7&16256 | I<<14&2080768 | aq
	goto e
A:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(J) & 255
	h = 1
	goto b
B:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(as<<7&16256 | K)
	h = 2
	goto b
C:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(o | K<<7&16256)
	h = 3
	goto b
D:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(v | o<<7)
	h = 4
	goto b
E:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(L|v<<7) | base.I64_extend_i32_u(int32(uint32(o)>>18))<<32
	h = 5
	goto b
F:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(N|L<<7&266354560) | base.I64_extend_i32_u(int32(uint32(w)>>18))<<32
	h = 6
	goto b
G:
	aB = 7
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(aA&-266354561|N<<(uint(aB)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(w)>>11))<<32
	h = aB
	goto b
H:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(aD&-266354561|aE<<7) | base.I64_extend_i32_u(int32(uint32(w)>>4))<<32
	h = 8
	goto b
I:
	q = O<<7&16256 | aJ
	B = 2
	goto f
J:
	q = aJ<<7&16256 | O<<14&2080768 | aK
	B = 3
	goto f
K:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(P) & 255
	j = 1
	goto c
L:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aM<<7&16256 | Q)
	j = 2
	goto c
M:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(p | Q<<7&16256)
	j = 3
	goto c
N:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(z | p<<7)
	j = 4
	goto c
O:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(R|z<<7) | base.I64_extend_i32_u(int32(uint32(p)>>18))<<32
	j = 5
	goto c
P:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(S|R<<7&266354560) | base.I64_extend_i32_u(int32(uint32(A)>>18))<<32
	j = 6
	goto c
Q:
	aV = 7
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aU&-266354561|S<<(uint(aV)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(A)>>11))<<32
	j = aV
	goto c
R:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aX&-266354561|aY<<7) | base.I64_extend_i32_u(int32(uint32(A)>>4))<<32
	j = 8
	goto c
S:
	*(*int64)(unsafe.Add(a, uint32(l3))) = -1
	T = a0
	goto g
}
func Fn21191(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	D = Fn19928(m)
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
	I = Fn19928(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto e
	}
	p = Fn19932(m, H, c)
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
	N = Fn19928(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto g
	}
	r = Fn19932(m, L, d)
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
	aj = Fn20092(m, x, w)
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
	h = Fn19932(m, 0, 32)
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
	b = Fn19948(m, 9248232, e)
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
	X = *(*int32)(unsafe.Add(a, _consts[119]))
	if X != 0 {
		goto x
	}
y:
	af = *(*int32)(unsafe.Add(a, _consts[120]))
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
	u = Fn19971(m, V, b, -1, 133, t, s, t)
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
	Y = *(*int32)(unsafe.Add(a, _consts[117]))
	Z = m.T0[Y].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = 25704416
	ac = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = ac - Z
	ad = 25704452
	ae = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = ae - 1
	goto y
r:
	Fn19987(m, g, y)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21336(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, j, x, y, z, k, A, b, B, l, C, D, E, F, G, H int32
	var I, J, c, K, L, N, d, O, P, Q, e, R, S, T, f, U int32
	var V, W, X, g, Y, Z, aa, h, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, i, ak, al, am int32
	var n, o, p, q, r, s, t, u, v int64
	switch l2 {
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
	case 9:
		goto l
	case 10:
		goto m
	default:
	}
	v = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if ak&144 != 0 {
		goto n
	}
	am = 4
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(i))) = v
b:
	return 0
m:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(ag+ah<<4)))
	Fn20062(m, l1, ai, -1, 1, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	return 0
l:
	u = *(*int64)(unsafe.Add(a, uint32(l0)+1352))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if ab&144 != 0 {
		goto o
	}
	ad = 4
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(ad)
	*(*int64)(unsafe.Add(a, uint32(h))) = u
	return 0
k:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if X != 0 {
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(l0)+1344))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if Y&144 != 0 {
		goto p
	}
	aa = 4
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(aa)
	*(*int64)(unsafe.Add(a, uint32(g))) = t
	return 0
j:
	s = int64(*(*int32)(unsafe.Add(a, uint32(l0)+1324)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if U&144 != 0 {
		goto q
	}
	W = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(W)
	*(*int64)(unsafe.Add(a, uint32(f))) = s
	return 0
i:
	r = *(*int64)(unsafe.Add(a, uint32(l0)+1328))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if R&144 != 0 {
		goto r
	}
	T = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(T)
	*(*int64)(unsafe.Add(a, uint32(e))) = r
	return 0
h:
	q = *(*int64)(unsafe.Add(a, uint32(l0)+1336))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if O&144 != 0 {
		goto s
	}
	Q = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(Q)
	*(*int64)(unsafe.Add(a, uint32(d))) = q
	return 0
g:
	p = int64(*(*int32)(unsafe.Add(a, uint32(l0)+1320)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if K&144 != 0 {
		goto t
	}
	N = 4
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(N)
	*(*int64)(unsafe.Add(a, uint32(c))) = p
	return 0
f:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+1312))
	Fn20062(m, l1, I, -1, 1, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	l = B & -28672
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if C != 0 {
		goto u
	}
	o = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+1300)))
	if l&65535 != 0 {
		goto v
	}
	G = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(G)
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	return 0
d:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+1308))
	k = -1
	Fn20062(m, l1, z, k, 1, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+1304))
	j = -1
	Fn20062(m, l1, w, j, 1, j)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return 0
	}
a:
	return 0
u:
	n = int64(*(*int32)(unsafe.Add(a, uint32(l0)+1316)))
	if l&65535 == 0 {
		E = 4
		*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(E)
		*(*int64)(unsafe.Add(a, uint32(b))) = n
		return 0
	}
	Fn19987(m, b, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 0
v:
	Fn19987(m, b, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return 0
t:
	Fn19987(m, c, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return 0
s:
	Fn19987(m, d, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return 0
r:
	Fn19987(m, e, r)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return 0
q:
	Fn19987(m, f, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return 0
p:
	Fn19987(m, g, t)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return 0
o:
	Fn19987(m, h, u)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	return 0
n:
	Fn19987(m, i, v)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	return 0
}
func Fn21735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	W = *(*int32)(unsafe.Add(a, _consts[123]))
	if W <= 0 {
		goto b
	}
n:
	as = *(*int64)(unsafe.Add(a, uint32(l2)+60))
	*(*int64)(unsafe.Add(a, uint32(c+-28))) = as
	if l5&2 != 0 {
		goto o
	}
	y = 9357320
p:
	*(*int32)(unsafe.Add(a, uint32(c+-32))) = y
	if r != 0 {
		goto q
	}
	z = 9357320
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if v != 0 {
		goto s
	}
	A = 9357320
t:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	if l5&1 != 0 {
		goto u
	}
	B = 9357320
v:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	Fn21522(m, l1, 9229302, c+-48)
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
	ac = *(*int32)(unsafe.Add(a, _consts[123]))
	if ac <= 0 {
		goto c
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	if D != 0 {
		goto A
	}
	G = 9357320
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	if C != 0 {
		goto C
	}
	H = 9357320
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	Fn21522(m, l1, 9233440, b)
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
	g = Fn21551(m, l0+256, c+-8, 4)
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
	V = *(*int32)(unsafe.Add(a, _consts[123]))
	if 0 < V {
		goto n
	}
	goto b
o:
	y = 9020265
	goto p
q:
	z = 9074952
	goto r
s:
	A = 9020265
	goto t
u:
	B = 9074952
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
	ab = *(*int32)(unsafe.Add(a, _consts[123]))
	if 0 < ab {
		goto z
	}
	goto c
A:
	G = 9020265
	goto B
C:
	H = 9074952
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
func Fn22278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn22254(m, l0, b+10, l2)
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
	X = Fn13342(m, W, b+10, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = X
e:
	c = 0
	Y = Fn22261(m, l0, c, c)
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
	Fn22242(m, l0, 8594094)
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
	O = Fn22261(m, l0, l2, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn22242(m, l0, 8875904)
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
	R = Fn22261(m, l0, l2, u)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn22242(m, l0, 8892582)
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
	Fn22242(m, l0, 8418692)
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
	Fn22242(m, l0, 8714405)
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
func Fn22471(m *base.Module, l0 int32) {
	a := m.M
	var h, n, Q, w, e, f, x, g, i, y, j, k, z, R, l, S int32
	var T, A, U, o, B, C, p, D, q, V, E, F, W, X, r, G int32
	var Y, Z, aa, ab, ac, b, H, I, c, d, J, K, s, t, u, v int32
	var L, N, ad, ae, O, P int32
	var af int64
	h = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if 5 <= r {
		goto d
	}
	b = r
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = b
	if b <= 0 {
		goto a
	}
	H = b & 3
	I = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if 4 <= uint32(b) {
		goto f
	}
	t = h
g:
	u = t<<2 + l0 + 248
	v = I + t*84
	L = H
h:
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	N = L - 1
	if N != 0 {
		u = u + 4
		v = v + 84
		L = N
		goto h
	}
a:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if ae != 0 {
		goto i
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = O
	*(*int64)(unsafe.Add(a, uint32(l0)+316)) = 270582939648
	P = O
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = P
i:
	return
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	w = *(*int32)(unsafe.Add(a, uint32(Q)+44))
	e = n + w*36
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = f
	if f <= 0 {
		goto b
	}
	x = f & 3
	g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if 4 <= uint32(f) {
		goto k
	}
	B = h
l:
	C = B << 2
	p = C + w*36 + n + 4
	D = x
	q = l0 + C + 248
m:
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = g + V*84
	E = 4
	F = D - 1
	if F != 0 {
		p = p + E
		D = F
		q = q + E
		goto m
	}
b:
	W = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = W
	af = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+320)) = af
	X = *(*int32)(unsafe.Add(a, uint32(e)+32))
	P = X
	goto j
k:
	i = 0
	y = h
n:
	j = l0 + i
	k = i + e
	z = 4
	R = *(*int32)(unsafe.Add(a, uint32(k+z)))
	l = 84
	*(*int32)(unsafe.Add(a, uint32(j+248))) = g + R*l
	S = *(*int32)(unsafe.Add(a, uint32(k+8)))
	*(*int32)(unsafe.Add(a, uint32(j+252))) = g + S*l
	T = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(j+256))) = g + T*l
	A = 16
	U = *(*int32)(unsafe.Add(a, uint32(k+A)))
	*(*int32)(unsafe.Add(a, uint32(j+260))) = g + U*l
	o = y + z
	if f&2147483644 != o {
		i = i + A
		y = o
		goto n
	}
	if x == 0 {
		goto b
	}
	B = o
	goto l
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = 26
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(Y)+28)) = 4
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.T0[aa].(func(*base.Module, int32))(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		ac = *(*int32)(unsafe.Add(a, uint32(l0)+60))
		b = ac
		goto e
	}
	return
f:
	c = I + 252
	d = l0 + 260
	J = h
o:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	K = 4
	*(*int32)(unsafe.Add(a, uint32(d-K))) = c - 84
	*(*int32)(unsafe.Add(a, uint32(d-8))) = c - 168
	*(*int32)(unsafe.Add(a, uint32(d-12))) = c - 252
	s = J + K
	if b&2147483644 != s {
		c = c + 336
		d = d + 16
		J = s
		goto o
	}
	if H == 0 {
		goto a
	}
	t = s
	goto g
}
func Fn22738(m *base.Module, l0 int32) {
	a := m.M
	var d, b, j, k, l, n, o, p, q, r, e, c, s, t, u, v int32
	var w, x, y, z, A int32
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P, f, Q float32
	var R, g, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af float32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, h, aq, ar, i, as, at float32
	var au, av, aw, ax, ay, az, aA, aB float32
	d = 0
	for {
		b = l0 + d
		j = b + 16
		B = *(*float32)(unsafe.Add(a, uint32(b)))
		k = b + 28
		C = *(*float32)(unsafe.Add(a, uint32(k)))
		D = base.F32_add(B, C)
		l = b + 12
		E = *(*float32)(unsafe.Add(a, uint32(l)))
		F = *(*float32)(unsafe.Add(a, uint32(j)))
		G = base.F32_add(E, F)
		H = base.F32_add(D, G)
		n = b + 4
		I = *(*float32)(unsafe.Add(a, uint32(n)))
		o = b + 24
		J = *(*float32)(unsafe.Add(a, uint32(o)))
		K = base.F32_add(I, J)
		p = b + 8
		L = *(*float32)(unsafe.Add(a, uint32(p)))
		q = b + 20
		N = *(*float32)(unsafe.Add(a, uint32(q)))
		O = base.F32_add(L, N)
		P = base.F32_add(K, O)
		*(*float32)(unsafe.Add(a, uint32(j))) = base.F32_sub(H, P)
		*(*float32)(unsafe.Add(a, uint32(b))) = base.F32_add(P, H)
		f = base.F32_sub(D, G)
		Q = float32(0.70710677)
		R = base.F32_mul(base.F32_add(f, base.F32_sub(K, O)), Q)
		*(*float32)(unsafe.Add(a, uint32(o))) = base.F32_sub(f, R)
		*(*float32)(unsafe.Add(a, uint32(p))) = base.F32_add(f, R)
		g = base.F32_sub(B, C)
		S = base.F32_sub(I, J)
		T = base.F32_sub(L, N)
		U = base.F32_mul(base.F32_add(S, T), Q)
		V = base.F32_sub(g, U)
		W = base.F32_add(T, base.F32_sub(E, F))
		X = base.F32_add(g, S)
		Y = base.F32_mul(base.F32_sub(W, X), float32(0.38268343))
		Z = base.F32_add(base.F32_mul(W, float32(0.5411961)), Y)
		*(*float32)(unsafe.Add(a, uint32(q))) = base.F32_add(V, Z)
		*(*float32)(unsafe.Add(a, uint32(l))) = base.F32_sub(V, Z)
		aa = base.F32_add(g, U)
		ab = base.F32_add(base.F32_mul(X, float32(1.306563)), Y)
		*(*float32)(unsafe.Add(a, uint32(k))) = base.F32_sub(aa, ab)
		*(*float32)(unsafe.Add(a, uint32(n))) = base.F32_add(aa, ab)
		r = d + 32
		if r != 256 {
			d = r
			continue
		}
		break
		break
	}
	e = 0
	for {
		c = l0 + e
		s = c + 128
		ac = *(*float32)(unsafe.Add(a, uint32(c)))
		t = c + 224
		ad = *(*float32)(unsafe.Add(a, uint32(t)))
		ae = base.F32_add(ac, ad)
		u = c + 96
		af = *(*float32)(unsafe.Add(a, uint32(u)))
		ag = *(*float32)(unsafe.Add(a, uint32(s)))
		ah = base.F32_add(af, ag)
		ai = base.F32_add(ae, ah)
		v = 32
		w = c + v
		aj = *(*float32)(unsafe.Add(a, uint32(w)))
		x = c + 192
		ak = *(*float32)(unsafe.Add(a, uint32(x)))
		al = base.F32_add(aj, ak)
		y = c - -64
		am = *(*float32)(unsafe.Add(a, uint32(y)))
		z = c + 160
		an = *(*float32)(unsafe.Add(a, uint32(z)))
		ao = base.F32_add(am, an)
		ap = base.F32_add(al, ao)
		*(*float32)(unsafe.Add(a, uint32(s))) = base.F32_sub(ai, ap)
		*(*float32)(unsafe.Add(a, uint32(c))) = base.F32_add(ap, ai)
		h = base.F32_sub(ae, ah)
		aq = float32(0.70710677)
		ar = base.F32_mul(base.F32_add(h, base.F32_sub(al, ao)), aq)
		*(*float32)(unsafe.Add(a, uint32(x))) = base.F32_sub(h, ar)
		*(*float32)(unsafe.Add(a, uint32(y))) = base.F32_add(h, ar)
		i = base.F32_sub(ac, ad)
		as = base.F32_sub(aj, ak)
		at = base.F32_sub(am, an)
		au = base.F32_mul(base.F32_add(as, at), aq)
		av = base.F32_sub(i, au)
		aw = base.F32_add(at, base.F32_sub(af, ag))
		ax = base.F32_add(i, as)
		ay = base.F32_mul(base.F32_sub(aw, ax), float32(0.38268343))
		az = base.F32_add(base.F32_mul(aw, float32(0.5411961)), ay)
		*(*float32)(unsafe.Add(a, uint32(z))) = base.F32_add(av, az)
		*(*float32)(unsafe.Add(a, uint32(u))) = base.F32_sub(av, az)
		aA = base.F32_add(i, au)
		aB = base.F32_add(base.F32_mul(ax, float32(1.306563)), ay)
		*(*float32)(unsafe.Add(a, uint32(t))) = base.F32_sub(aA, aB)
		*(*float32)(unsafe.Add(a, uint32(w))) = base.F32_add(aA, aB)
		A = e + 4
		if A != v {
			e = A
			continue
		}
		break
		break
	}
	return
}
func Fn23094(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, f, g, h, i, j, k, d, e, l int32
	_, _ = h, j
	c = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+1864)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1800)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1736)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1672)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1608)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1544)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1480)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1416)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1352)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1288)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1224)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1160)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1096)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1032)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+968)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+904)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+840)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+776)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+712)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+648)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+584)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+520)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+456)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+392)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+328)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+264)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+200)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+136)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+72)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(c)
	b = 24309316
	*(*int32)(unsafe.Add(a, uint32(l0)+1860)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+1796)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+1732)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+1668)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+1604)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+1540)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+1476)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+1412)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+1348)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+1284)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+1220)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+1156)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+1092)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+1028)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+964)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+900)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+836)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+772)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+708)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+580)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+452)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23893360
	f = Fn25595(m, l0+1928, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn25592(m, l0+1964)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn25592(m, l0+2000)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+2426)) = 0
	d = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+2364)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+2360)) = b
	*(*uint16)(unsafe.Add(a, uint32(l0)+2300)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+2296)) = b
	*(*uint16)(unsafe.Add(a, uint32(l0)+2236)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+2232)) = b
	*(*uint16)(unsafe.Add(a, uint32(l0)+2172)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+2168)) = b
	*(*uint16)(unsafe.Add(a, uint32(l0)+2108)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+2104)) = b
	*(*uint16)(unsafe.Add(a, uint32(l0)+2044)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+2040)) = b
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2036)) = e
	*(*uint8)(unsafe.Add(a, uint32(l0)+2434)) = uint8(e)
	Fn23091(m, l0, f, l2, e, e)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return l0
	}
a:
	return 0
}
func Fn23245(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, F, G, p, c, H, q, g, I, d, r, h, s, J, K, t int32
	var u, v, b, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, w, i, x, j, ac, ad, y, z, k, ae, af, ag, ah int32
	var A, ai, aj, ak, al, am, l, an, ao, ap, aq, ar, e, as, at, B int32
	var n, f, C, au, o, av, aw, ax, ay int32
	var D, az int64
	var aA, aB float64
	_, _, _, _, _, _, _, _, _, _, _, _ = J, L, O, Q, S, U, W, Y, aa, ac, ag, ap
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < 0 {
		goto f
	}
	if l0 == l1 {
		goto d
	}
	Fn23244(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	switch p {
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
	}
b:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if am != 0 {
		goto m
	}
n:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ar == 0 {
		goto d
	}
	e = Fn25472(m, 4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = *(*int32)(unsafe.Add(a, uint32(at)))
	if B != 0 {
		goto o
	}
	n = 9357320
p:
	f = Fn28022(m, n)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if f == C {
		goto c
	}
	Fn24939(m, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	o = Fn25472(m, f+1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o == 0 {
		goto c
	}
	if f != 0 {
		goto q
	}
r:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(aw+f))) = uint8(ax)
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
d:
	ay = m.G0
	m.G0 = ay + 32
	return l0
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ak = m.T0[aj].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ak
	goto b
g:
	aB = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = aB
	goto b
i:
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	goto b
h:
	aA = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = aA
	goto b
j:
	k = Fn25472(m, 64)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if k != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	goto b
k:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = base.I64_extend_i32_u(c) * 96
	if base.I32_wrap_i64(int64(uint64(D)>>32)) != 0 {
		goto u
	}
	q = base.I32_wrap_i64(D) | 8
v:
	g = Fn25472(m, q)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if g == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	d = g + 8
	if c == 0 {
		goto e
	}
	r = c & 7
	if r != 0 {
		goto x
	}
	v = d
y:
	if 7 <= uint32((c-1)&134217727) {
		goto z
	}
A:
	if c <= 0 {
		goto e
	}
	i = d
	x = c
	j = H
B:
	ac = Fn23245(m, i, j)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = 96
	z = x - 1
	if z != 0 {
		i = i + y
		x = z
		j = j + y
		goto B
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	goto b
u:
	q = -1
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto b
x:
	h = d
	s = r
C:
	J = Fn23241(m, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	t = h + 96
	u = s - 1
	if u != 0 {
		h = t
		s = u
		goto C
	}
	v = t
	goto y
z:
	b = v
D:
	L = Fn23241(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn23241(m, b+96)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn23241(m, b+192)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn23241(m, b+288)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn23241(m, b+384)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn23241(m, b+480)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn23241(m, b+576)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn23241(m, b+672)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	w = b + 768
	if w != d+c*96 {
		b = w
		goto D
	}
	goto A
s:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = Fn26707(m, k, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto t
m:
	l = Fn25472(m, 64)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if l != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	goto n
E:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ap = Fn23599(m, l, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto F
o:
	n = B
	goto p
q:
	base.MemoryCopy(m, o, n, f)
	goto r
}
func Fn23634(m *base.Module, l0 int32) {
	a := m.M
	var f, i, s, g, t, u, K, v, L, j, k, w, l, N, x int64
	var O, c, P, Q, R, S, T, n, y, z, U, b, A, h, V, B int32
	var W, d, C, o, X, D, E, Y, p, F, q, e, Z, aa, G, ab int32
	var ac, ad, ae, H, I, r, af, ag, ah, J, ai int32
	var aj float64
	f = 0
	O = m.G0
	c = O - 48
	m.G0 = c
	P = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aj = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	Fn23595(m, aj, c+16, 18, c+15, c+8, c+4)
	a = m.M
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Q == 1 {
		goto d
	}
e:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = n
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = i
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = i
	y = 16
	z = c + y
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b <= y {
		goto f
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b <= d {
		goto a
	}
	C = b << 1
	o = Fn25472(m, C)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if d != 0 {
		goto h
	}
i:
	E = b - d
	if E != 0 {
		goto j
	}
k:
	Fn25474(m, D)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = o
a:
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(p)
	F = b + z
	q = F - p
	e = 0
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	G = 48
	ab = aa - G
	*(*uint8)(unsafe.Add(a, uint32(Z+e))) = uint8(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(F+(e^-2)))))
	ae = ad - G
	*(*uint8)(unsafe.Add(a, uint32(ac+e+1))) = uint8(ae)
	H = 2
	I = q - H
	r = e + H
	if b&2147483646 != r {
		q = I
		e = r
		goto l
	}
	if b&p == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ah = ag - 48
	*(*uint8)(unsafe.Add(a, uint32(af+r))) = uint8(ah)
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	J = U - b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+57)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J + P
	m.G0 = c + 48
	return
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn25474(m, R)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		T = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(T)
		goto e
	}
b:
	return
f:
	if b <= 0 {
		goto m
	}
	A = b + z
	if b != 1 {
		goto n
	}
	w = f
	l = f
o:
	N = int64(*(*int8)(unsafe.Add(a, uint32(A+(base.I32_wrap_i64(l)^-1)))))
	x = (N-48)<<(uint(l<<2)%64) | w
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = x
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto c
n:
	s = base.I64_extend_i32_u(b)
	h = A - 2
	g = 4
	t = f
	u = f
q:
	K = int64(*(*int8)(unsafe.Add(a, uint32(h+1))))
	v = 48
	L = int64(*(*int8)(unsafe.Add(a, uint32(h))))
	j = (K-v)<<(uint(g-4)%64) | t | (L-v)<<(uint(g)%64)
	k = u + 2
	if s&2147483646 != k {
		h = h - 2
		g = g + 8
		t = j
		u = k
		goto q
	}
	if s&1 == 0 {
		x = j
		goto p
	}
	w = j
	l = k
	goto o
g:
	B = Fn25472(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = B
	if b == 0 {
		goto a
	}
	base.MemoryFill(m, B, int32(0), b)
	goto a
h:
	base.MemoryCopy(m, o, D, d)
	goto i
j:
	base.MemoryFill(m, d+o, int32(0), E)
	goto k
}
func Fn24200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var o, O, b, P, Q, R, d, S, c, t, T, A, B, h, u, i int32
	var U, V, W, j, X, Y, k, Z, aa, ab, ac, ad, p, ae, af, ag int32
	var ah, ai, l, f, aj, C, q, ak, D, al, r, am, an, v, ao, w int32
	var E, F, ap, G, aq, s, ar, as, at, au, x, H, e, g, av, aw int32
	var ax, I, J, ay, az, aA, aB, y, K, L, aC, z, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, N int32
	var n int64
	var aT, aU float64
	_, _, _, _, _, _ = am, ar, av, aK, aP, aR
	o = 0
	O = m.G0
	b = O - 256
	m.G0 = b
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if P == o {
		goto g
	}
	d = Fn26707(m, b+192, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = -4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 23990908
	c = b + 112
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(t)
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(t)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = n
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23910404
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if A < 0 {
		goto h
	}
	B = A >> 5
i:
	if B <= 0 {
		y = o
		goto e
	}
	h = o
	u = o
j:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	i = Fn23241(m, b+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn24176(m, V, d, b+180, float64(10), l6, l7, i)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	j = Fn23251(m, i, b+12)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if l5 == 0 {
		l = j
		f = h
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if Y != 0 {
		C = j
		q = h
		goto k
	}
	if h != 0 {
		p = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	k = Fn23981(m, b+12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < aa {
		goto l
	}
	if k != 0 {
		p = k
		goto f
	}
	l = j
	f = 0
b:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aj == 0 {
		e = f
		g = u
		goto c
	}
	C = l
	q = f
k:
	Fn23639(m, c, base.I32_extend8_s(C), 0, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+184))
	al = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = D + al
	r = 0
	am = Fn26711(m, d, r, D, r, r, r)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	v = u + 1
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if w < 0 {
		goto m
	}
	E = w >> 5
n:
	if E <= 0 {
		e = q
		g = v
		goto c
	}
	F = w
o:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if F&2 != 0 {
		goto p
	}
	G = ap
q:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if aq != 32 {
		e = q
		g = v
		goto c
	}
	s = 0
	ar = Fn26711(m, d, s, 1, s, s, s)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = at + 1
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if x < 0 {
		goto r
	}
	H = x >> 5
s:
	if 0 < H {
		F = x
		goto o
	}
	e = q
	g = v
c:
	av = Fn23248(m, i)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if I < 0 {
		goto t
	}
	J = I >> 5
u:
	if 0 < J {
		goto v
	}
w:
	if e == 0 {
		y = g
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	m.T0[aA].(func(*base.Module, int32))(m, e)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	y = g
e:
	K = 0
	L = K - y
	aC = m.G0
	z = aC - 16
	m.G0 = z
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aD == K {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aF = Fn25788(m, aE, L, b+120)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aH = Fn25788(m, aG, L, b+144)
	a = m.M
	if (aF|aH)&255 != 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aK = Fn25788(m, aI, aJ, z+12)
	a = m.M
d:
	m.G0 = z + 16
	aT = Fn23620(m, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+44))
	aU = m.T0[aN].(func(*base.Module, int32, float64, float64) float64)(m, l0, aT, l3)
	a = m.M
	Fn23254(m, l8, aU)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn23597(m, c)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = Fn26714(m, d)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	N = 1
x:
	m.G0 = b + 256
	return N
g:
	Q = Fn24188(m, l0, l1, l2, l3, float64(0), l5, l6, l7, l8)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		N = Q
		goto x
	}
a:
	return 0
h:
	B = T
	goto i
f:
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+80))
	m.T0[af].(func(*base.Module, int32, int32, int32, int32))(m, p, d, i, b+180)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn23251(m, i, b+12)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	l = ah
	f = p
	goto b
l:
	if k == 0 {
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	m.T0[ac].(func(*base.Module, int32))(m, k)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	l = j
	f = 0
	goto b
y:
	l = j
	f = 0
	goto b
m:
	E = ao
	goto n
p:
	G = d + 6
	goto q
r:
	H = au
	goto s
t:
	J = ax
	goto u
v:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if ay != 0 {
		h = e
		u = g
		goto j
	}
	goto w
	goto d
}
func Fn24611(m *base.Module, l0 int32, l1 int32) int32 {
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
	D = Fn26563(m, v)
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
	w = 15622
	p = Fn26433(m, 15621, w, w, i)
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
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = 23929140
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309032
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
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309032
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = q
	L = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+336)) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 24309316
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if y <= q {
		goto g
	}
h:
	Y = Fn26714(m, b+332)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn26607(m, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn26607(m, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if ae <= 0 {
		goto i
	}
	Fn26438(m, p)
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
	Fn26564(m, v)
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
	c = Fn25472(m, 88)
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(c))) = 23929072
	Fn24267(m, c, l1, g+12)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ao <= 0 {
		goto k
	}
	ap = Fn24262(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn24939(m, ap)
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
	Fn27041(m, P, 0, 16604, h)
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
	S = Fn26648(m, b+28)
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
	Fn27041(m, V, 0, 16604, h)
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
func Fn25129(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, aw, ax, ay, j, V, W, f, g, c, az, aA, X, Y, n, d int32
	var o, aB, aC, aD, aE, aF, aG, aH, F, x, aI, P, aJ, p, aK, aL int32
	var Z, q, aM, aN, r, aO, aP, aQ, aR, aS, aT, G, aU, k, aa, ab int32
	var aV, aW, aX, aY, ac, ad, ae, af, ag, aZ, y, s, ah, H, I, a0 int32
	var h, b, ai, i, a1, a2, aj, z, ak, J, e, t, a3, a4, a5, a6 int32
	var a7, a8, a9, K, A, ba, Q, bb, u, bc, bd, al, v, be, bf, w int32
	var bg, bh, bi, bj, bk, bl, L, bm, l, am, an, bn, bo, bp, bq, ao int32
	var ap, aq, ar, as, br, B, R, bs, C, S, bt, at, bu, N, bv, D int32
	var bw, au, E, T, av, bx, U int32
	O = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if O < aw {
		U = O
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	j = ay
	V = ax
	W = O
u:
	f = j + 2
	g = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if uint32(g) < uint32(az) {
		goto v
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(g)>>8)))))
	if X == 0 {
		goto w
	}
	if int32(1)<<(uint(int32(uint32(g)>>5)&7)%32)&X == 0 {
		goto x
	}
	if g&64512 != 55296 {
		n = f
		d = g
		goto f
	}
	if f == V {
		n = f
		d = g
		goto f
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if Y&64512 != 56320 {
		n = f
		d = g
		goto f
	}
	n = j + 4
	d = g<<10 + Y - 56613888
f:
	if d&-1024 != 55296 {
		goto y
	}
	P = 1
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	if uint32(P) < uint32(aJ) {
		k = P
		goto c
	}
	p = P
z:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+30)))
	if uint32(aK) <= uint32(p) {
		y = 0
		goto a
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	if uint32(aL) <= uint32(p) {
		k = p
		goto c
	}
	Z = p & 6
	if 3 <= uint32(Z) {
		goto A
	}
	s = int32(uint32(Z) >> 1)
n:
	ah = int32(uint32(s) >> 8)
	if ah != 0 {
		goto B
	}
	H = n
	I = s
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if j == a0 {
		E = H
		T = I
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = j
p:
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+472)) = uint8(bx)
	U = 1
m:
	return U
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = E
	goto p
o:
	if T&255 != 0 {
		goto D
	}
q:
	goto C
B:
	if uint32(ah) < uint32(W&255) {
		goto r
	}
	switch s - 33154 {
	case 0, 2:
		goto r
	default:
		E = n
		T = s
		goto o
	}
v:
	H = f
	I = 0
	goto g
w:
	H = f
	I = 0
	goto g
x:
	H = f
	I = 0
	goto g
a:
	s = y
	goto n
c:
	aa = 0
	ab = k & 65535
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	if uint32(ab) <= uint32(aV) {
		y = aa
		goto a
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	if ab == aW|1 {
		y = aa
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	if uint32(k&65535) < uint32(ac) {
		goto E
	}
	ad = aY + (k - ac)
F:
	ae = aX + ad&65534
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	ag = int32(uint32(af) >> 8)
	if af&128 == 0 {
		y = ag
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ae-1))))
	y = aZ<<8 | ag
	goto a
y:
	o = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(d) <= 65535 {
		goto G
	}
	if uint32(d) <= 1114111 {
		goto H
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)+12))
	F = aH - 1
h:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(aB+F<<1))))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	if uint32(x) < uint32(aI) {
		k = x
		goto c
	}
	if uint32(x) < 64512 {
		p = x
		goto z
	}
	s = int32(uint32(x)>>1) & 255 * 257
	goto n
G:
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC+int32(uint32(d)>>5)&134217726))))
	F = aD + d&63
	goto h
H:
	aE = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if !(aE <= d) {
		aG = Fn26383(m, o, d)
		a = m.M
		F = aG
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)+12))
	F = aF - 2
	goto h
A:
	q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	r = d + int32(uint32(p)>>3) - aN
	if uint32(r) <= 65535 {
		goto I
	}
	if uint32(r) <= 1114111 {
		goto J
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)+12))
	G = aT - 1
i:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aM+G<<1))))
	k = aU
	goto c
I:
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO+int32(uint32(r)>>5)&134217726))))
	G = aP + r&63
	goto i
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if !(aQ <= r) {
		aS = Fn26383(m, q, r)
		a = m.M
		G = aS
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)+12))
	G = aR - 2
	goto i
E:
	ad = k
	goto F
r:
	h = n
K:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if h == ai {
		C = b
		goto d
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if uint32(i) < uint32(a1) {
		C = b
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(i)>>8)))))
	if aj == 0 {
		C = b
		goto d
	}
	if int32(1)<<(uint(int32(uint32(i)>>5)&7)%32)&aj == 0 {
		C = b
		goto d
	}
	z = h + 2
	if i&64512 != 55296 {
		J = z
		e = i
		goto j
	}
	if z == ai {
		J = z
		e = i
		goto j
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if ak&64512 != 56320 {
		J = z
		e = i
		goto j
	}
	J = h + 4
	e = i<<10 + ak - 56613888
j:
	if e&-1024 != 55296 {
		goto L
	}
	Q = 1
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	if uint32(Q) < uint32(bb) {
		l = Q
		goto e
	}
	u = Q
M:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(b)+30)))
	if uint32(bc) <= uint32(u) {
		B = 0
		goto b
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	if uint32(bd) <= uint32(u) {
		l = u
		goto e
	}
	al = u & 6
	if 3 <= uint32(al) {
		goto N
	}
	R = int32(uint32(al) >> 1)
s:
	if 255 < uint32(R) {
		h = J
		goto K
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	C = bs
d:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	Fn25754(m, C, S, h, l0+408, (h-S)>>1, l1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto O
	}
	at = 0
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	if at < bu {
		U = at
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = S
	N = int32(*(*int16)(unsafe.Add(a, uint32(l0)+412)))
	if N&17 != 0 {
		D = 0
		goto t
	}
	if N&2 != 0 {
		D = l0 + 414
		goto t
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	D = bv
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = D
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if N < 0 {
		goto P
	}
	au = N >> 5
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = D + au<<1
	goto p
b:
	R = B
	goto s
e:
	am = 0
	an = l & 65535
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	if uint32(an) <= uint32(bn) {
		B = am
		goto b
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	if an == bo|1 {
		B = am
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	if uint32(l&65535) < uint32(ao) {
		goto R
	}
	ap = bq + (l - ao)
S:
	aq = bp + ap&65534
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	as = int32(uint32(ar) >> 8)
	if ar&128 == 0 {
		B = as
		goto b
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aq-1))))
	B = br<<8 | as
	goto b
L:
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if uint32(e) <= 65535 {
		goto T
	}
	if uint32(e) <= 1114111 {
		goto U
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	K = a9 - 1
k:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(a3+K<<1))))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	if uint32(A) < uint32(ba) {
		l = A
		goto e
	}
	if uint32(A) < 64512 {
		u = A
		goto M
	}
	R = int32(uint32(A)>>1) & 255 * 257
	goto s
T:
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4+int32(uint32(e)>>5)&134217726))))
	K = a5 + e&63
	goto k
U:
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if !(a6 <= e) {
		a8 = Fn26383(m, t, e)
		a = m.M
		K = a8
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	K = a7 - 2
	goto k
N:
	v = *(*int32)(unsafe.Add(a, uint32(b)+32))
	be = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	w = e + int32(uint32(u)>>3) - bf
	if uint32(w) <= 65535 {
		goto V
	}
	if uint32(w) <= 1114111 {
		goto W
	}
	bl = *(*int32)(unsafe.Add(a, uint32(v)+12))
	L = bl - 1
l:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(be+L<<1))))
	l = bm
	goto e
V:
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bg+int32(uint32(w)>>5)&134217726))))
	L = bh + w&63
	goto l
W:
	bi = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if !(bi <= w) {
		bk = Fn26383(m, v, w)
		a = m.M
		L = bk
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(v)+12))
	L = bj - 2
	goto l
R:
	ap = l
	goto S
O:
	return 0
P:
	au = bw
	goto Q
D:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if E != av {
		j = E
		V = av
		W = T
		goto u
	}
	goto q
	goto q
}
func Fn25200(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 24309316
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
	Fn27033(m, l1, 64, y, l2, b+76)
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
	Fn27033(m, l1, 124, 1, l2, b+76)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
d:
	Fn27033(m, l1, -1, 1, l2, b+76)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn26714(m, b+76)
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
	Fn27033(m, l1, 124, 1, l2, b+76)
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
	p = Fn25191(m, Z, o)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if p == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24309316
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
	ai = Fn26711(m, b+12, q, q, b+142, q, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = 32
	*(*uint16)(unsafe.Add(a, uint32(b)+142)) = uint16(ak)
	al = Fn26695(m, b+12, b+142, 0, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn27034(m, l1, b+12, l2, b+76)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn26714(m, b+12)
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
	Fn27033(m, l1, o, 0, l2, b+76)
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
	Fn27033(m, l1, 64, 1, l2, b+76)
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
func Fn26247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
func Fn26350(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn26442(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, b, g, o, p, A, O, P, q, Q, B, h, R, r, i, C int32
	var D, S, s, E, c, j, F, G, H, t, u, k, v, d, w, l int32
	var T, I, U, V, W, x, e, f, J, X, y, K, z, n, Y, Z int32
	var aa, ab, ac int32
	var ad, L, ae float32
	N = m.G0
	b = N - 16
	m.G0 = b
	g = int32(*(*int8)(unsafe.Add(a, uint32(l0)+48)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if O < A {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if P <= A {
		goto a
	}
	if g <= 0 {
		goto a
	}
	q = g - 1
g:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < Q {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(q)
	B = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = B
	h = Fn25472(m, B*12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if h == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 0 < r {
		goto i
	}
j:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = D
	ad = *(*float32)(unsafe.Add(a, uint32(l0)+44))
	L = base.F32_convert_i32_s(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = base.I32_trunc_sat_f32_s(base.F32_mul(ad, L))
	ae = *(*float32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(ae, L))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if D < S {
		goto b
	}
	if 0 < o {
		goto k
	}
l:
	Fn25474(m, p)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
a:
	m.G0 = b + 16
	return
f:
	if 27 < g {
		goto a
	}
	q = g + 1
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	goto a
c:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto b
i:
	i = h
m:
	*(*int64)(unsafe.Add(a, uint32(i))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 0
	C = i + 12
	if uint32(C) < uint32(h+r*12) {
		i = C
		goto m
	}
	goto j
n:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	s = o
o:
	E = s - 1
	c = p + E*12
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 <= j {
		goto p
	}
q:
	if 1 < s {
		s = E
		goto o
	}
	goto l
p:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = base.I32_rem_s(j^67108864, H)
	u = H
	k = t
	v = 0
	d = -1
r:
	w = G + k*12
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if j == l {
		goto s
	}
	if 0 <= l {
		e = u
		f = d
		goto d
	}
	if d < 0 {
		goto t
	}
	x = d
u:
	if l == -2147483647 {
		z = x
		goto e
	}
	e = u
	f = x
d:
	if v == 0 {
		goto v
	}
	y = v
w:
	K = base.I32_rem_s(k+y, e)
	if K != t {
		u = e
		k = K
		v = y
		d = f
		goto r
	}
	if 0 <= f {
		z = f
		goto e
	}
	if l != -2147483647 {
		goto n
	}
	z = t
e:
	n = G + z*12
x:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ab + 1
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	U = m.T0[T].(func(*base.Module, int32, int32) int32)(m, b+4, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if U != 0 {
		n = w
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = W
	f = d
	goto d
t:
	x = k
	goto u
v:
	J = 1
	X = base.I32_rem_s(j, e-J)
	y = X + J
	goto w
}
func Fn26741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn27024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>4))+uint32(_consts[125]))))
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
	o = int32(uint32(l2)>>4)&11 + 24330649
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
	o = b&15 + 9211293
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
	E = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>4))+uint32(_consts[125]))))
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
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[126]))))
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
func Fn27125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	g = Fn27962(m, l0, 8623239)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if g != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	Fn27233(m, l3, 8881704, b)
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
	y = Fn27960(m, b+80, 1024, g)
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
	r = Fn28022(m, h)
	a = m.M
	if uint32(r) <= 1022 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	Fn27233(m, l3, 9281795, b+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	p = 2
c:
	ar = Fn27952(m, g)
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
	V = Fn27960(m, b+80, 1024, g)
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
	t = Fn28022(m, l1)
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
	P = Fn28014(m, c, O)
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
	ai = Fn28015(m, c, 8873435)
	a = m.M
	if ai != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	Fn27233(m, l3, 8958817, b+48)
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
	Fn27233(m, l3, 8958774, b+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	Fn27233(m, l3, 8958774, b - -64)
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
	ak = Fn28015(m, S, c)
	a = m.M
	if ak != 0 {
		goto G
	}
	U = n - 16
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	if al != 0 {
		goto b
	}
	am = Fn28022(m, R)
	a = m.M
	x = am + 1
	o = Fn28044(m, x)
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
	Fn27233(m, l3, 8397351, 0)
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
func Fn27748(m *base.Module, l0 int32) int64 {
	a := m.M
	var N, b, O, P, Q, R, t, S, u, d, T, U, f, v, V, e int32
	var W, h, X, Y, Z, aa, ab, g, ac, ad, ae, c, w, x, k, y int32
	var af, l, z, ag, n, A, ah, o, B, p, C, D, i, E, j, ai int32
	var aj, F, ak, al, am, an, ao, q, r, G, ap, s, aq, ar, as, H int32
	var at, I int32
	var J, au, av, aw, K, L int64
	_, _, _, _, _, _ = T, ac, ae, aj, am, aq
	N = m.G0
	b = N - 176
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = Fn12073(m, O, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = Fn28022(m, t)
	a = m.M
	u = S + 13
	d = Fn28044(m, u)
	a = m.M
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	T = Fn27984(m, d, u, 8450622, b+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if P != 0 {
		goto f
	}
	f = R
g:
	if f == -1 {
		goto h
	}
	v = f
i:
	V = Fn28022(m, d)
	a = m.M
	e = V + d
j:
	W = m.G0
	h = W - 16
	m.G0 = h
	X = Fn27756(m, h+12, 4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto k
	}
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if aa == 0 {
		goto l
	}
m:
	ae = 25712360
	aw = *(*int64)(unsafe.Add(a, _consts[128]))
	K = aw*6364136223846793005 + 1
	*(*int64)(unsafe.Add(a, _consts[128])) = K
	c = base.I32_wrap_i64(int64(uint64(K) >> 33))
n:
	m.G0 = h + 16
	w = 36
	x = base.I32_div_u_s(c, w)
	k = base.I32_rem_u_s(x, w)
	if uint32(k) < 10 {
		goto o
	}
	y = k + 87
p:
	*(*uint8)(unsafe.Add(a, uint32(e-10))) = uint8(y)
	af = base.I32_div_u_s(c, int32(1296))
	l = base.I32_rem_u_s(af, int32(36))
	if uint32(l) < 10 {
		goto q
	}
	z = l + 87
r:
	*(*uint8)(unsafe.Add(a, uint32(e-9))) = uint8(z)
	ag = base.I32_div_u_s(c, int32(46656))
	n = base.I32_rem_u_s(ag, int32(36))
	if uint32(n) < 10 {
		goto s
	}
	A = n + 87
t:
	*(*uint8)(unsafe.Add(a, uint32(e-8))) = uint8(A)
	ah = base.I32_div_u_s(c, int32(1679616))
	o = base.I32_rem_u_s(ah, int32(36))
	if uint32(o) < 10 {
		goto u
	}
	B = o + 87
v:
	*(*uint8)(unsafe.Add(a, uint32(e-7))) = uint8(B)
	p = c - x*36
	if uint32(p) < 10 {
		goto w
	}
	C = p + 87
x:
	*(*uint8)(unsafe.Add(a, uint32(e-11))) = uint8(C)
	D = base.I32_div_u_s(c, int32(60466176))
	if uint32(c) < 2176782336 {
		goto y
	}
	i = D - 36
z:
	if uint32(i) < 10 {
		goto A
	}
	E = i + 87
B:
	*(*uint8)(unsafe.Add(a, uint32(e-6))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	j = Fn12042(m, d, 335564800, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if 0 <= j {
		goto C
	}
	I = *(*int32)(unsafe.Add(a, _consts[35]))
	if I == 20 {
		goto j
	}
	if l0 != 0 {
		goto D
	}
E:
	Fn28045(m, d)
	a = m.M
c:
	L = -1
F:
	m.G0 = b + 176
	return L
a:
	return 0
e:
	if l0 != 0 {
		goto G
	}
H:
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto H
f:
	f = -1
	goto g
h:
	v = 438
	goto i
k:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = Z
	goto n
l:
	ab = m.G0
	g = ab - 16
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	J = 1000000000
	ac = Fn27780(m, 0, J, g+8)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(g)+8))
	av = base.I64_div_u_s(au, J)
	m.G0 = g + 16
	*(*int64)(unsafe.Add(a, _consts[128])) = base.I64_extend_i32_u(base.I32_wrap_i64(av) - 1)
	ad = 1
	*(*uint8)(unsafe.Add(a, _consts[127])) = uint8(ad)
	goto m
o:
	y = k | 48
	goto p
q:
	z = l | 48
	goto r
s:
	A = n | 48
	goto t
u:
	B = o | 48
	goto v
w:
	C = p | 48
	goto x
y:
	i = D
	goto z
A:
	E = i | 48
	goto B
C:
	if f != -1 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = d
	F = Fn27944(m, j, 8994880)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = F
	if F != 0 {
		L = 0
		goto F
	}
	al = *(*int32)(unsafe.Add(a, _consts[35]))
	if l0 != 0 {
		goto K
	}
L:
	am = Fn12030(m, j)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ao = m.G0
	q = ao - 16
	m.G0 = q
	r = Fn27799(m, an, q+12, 25711556, 25711560, 1)
	a = m.M
	if r == -1 {
		goto M
	}
	G = *(*int32)(unsafe.Add(a, _consts[129]))
	ap = Fn27795(m, r, G)
	a = m.M
	if ap == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[35]))
	switch s - 44 {
	case 0, 19:
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto b
	default:
	}
	if s == 31 {
		goto d
	}
	if s != 2 {
		goto b
	}
d:
	aq = Fn27796(m, r, G)
	a = m.M
	ar = 25711524
	as = *(*int32)(unsafe.Add(a, _consts[35]))
	if as != 54 {
		goto b
	}
	H = ar
N:
	*(*int32)(unsafe.Add(a, uint32(H))) = 44
b:
	m.G0 = q + 16
	at = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	Fn28045(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = 0
	goto c
I:
	aj = Fn12077(m, j, f)
	a = m.M
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(l0))) = 12
	goto L
M:
	H = 25711524
	goto N
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l0))) = 12
	goto E
}
