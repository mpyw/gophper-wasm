//go:build !arm64 && !amd64

package p155

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p154"
	"math"
	"unsafe"
)

func Fn189(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, I, b, t, u, J, f, K, L, v, N, O, g, P, Q, w int32
	var R, S, h, T, U, x, V, W, i, j, y, z, A, B, X, Y int32
	var k, Z, C, c, aa, ab, D, l, ac, n, ad int32
	var E, e, ae, af, o, p, d, ag, q, F, G, r, H int64
	s = 0
	I = m.G0
	b = I - 16
	m.G0 = b
	t = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u&-2 != 2 {
		goto e
	}
	f = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 4 {
		goto f
	}
	v = 1
	N = Fn9548(m, f, b+12, v)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		i = f
		j = v
		goto c
	}
g:
	g = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P == 4 {
		goto h
	}
	w = 2
	R = Fn9548(m, g, b+8, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		i = g
		j = w
		goto c
	}
i:
	if u == 2 {
		goto b
	}
	h = l0 + 80
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if T == 4 {
		goto j
	}
	x = 3
	V = Fn9548(m, h, b+4, x)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto b
	}
	i = h
	j = x
c:
	y = i
	z = j
	A = 9
k:
	B = 0
	Fn9525(m, A, z, B, B, y)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
l:
	m.G0 = b + 16
	return
b:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = Fn83(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	C = k - 8
	c = *(*int32)(unsafe.Add(a, uint32(C)))
	if c == 0 {
		goto m
	}
	E = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = E
	e = int64(*(*int32)(unsafe.Add(a, uint32(b)+12)))
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	ae = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	af = int64(*(*int32)(unsafe.Add(a, uint32(b)+4)))
	base.MemoryFill(m, c+72, int32(0), int32(104))
	o = base.I64_rem_s(e, int64(100))
	p = base.I64_rem_s(e, int64(400))
	if e&3 == 0 {
		goto n
	}
o:
	l = 9365792
d:
	d = 7
	ag = int64(*(*int32)(unsafe.Add(a, uint32(l)+4)))
	q = 63
	F = o>>(uint(q)%64)&100 + o
	ac = base.I32_div_u_s(base.I32_wrap_i64(p>>(uint(q)%64)&400+p)&65535, int32(100))
	G = base.I64_rem_s(ag+(F+int64(uint64(F)>>2)-base.I64_extend_i32_u(ac<<1))+d, d)
	r = G>>(uint(q)%64)&d + G
	if 4 < r {
		goto p
	}
	H = r
q:
	n = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(n)+196)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+88)) = ae*d + af - H - 7
	Fn338(m, n, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	goto l
e:
	Fn9524(m, 2, 3)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		y = s
		z = s
		A = t
		goto k
	}
a:
	return
f:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	goto g
h:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	goto i
j:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	goto b
m:
	aa = *(*int32)(unsafe.Add(a, uint32(k)+16))
	Fn146(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto r
n:
	D = 9365728
	if o != 0 {
		l = D
		goto d
	}
	if p == 0 {
		l = D
		goto d
	}
	goto o
p:
	H = r - d
	goto q
}
func Fn243(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	var k, l, n, o, p, q, r, s int64
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch d - 3 {
	case 0:
		goto b
	default:
		b = c
	case 2:
		goto c
	case 4:
		goto d
	case 5:
		goto e
	case 8:
		goto f
	case 13:
		goto g
	case 15:
		goto h
	}
a:
	return b
g:
	r = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int64)(unsafe.Add(a, uint32(l0+24)))
	b = base.B2i32(r^6874010861743337065|(s^7310575178854198885) == 0)
	goto a
h:
	o = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int64)(unsafe.Add(a, uint32(l0+24)))
	q = int64(*(*uint16)(unsafe.Add(a, uint32(l0+32))))
	return base.B2i32(o^6874010861743337065|(p^7017839073089909875)|(q^25972) == 0)
f:
	l = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int64)(unsafe.Add(a, uint32(l0+19)))
	if l^7954890152741135730|(n^8315161612809040501) != 0 {
		b = c
		goto a
	}
	return 1
e:
	k = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if k != 7809653462537629289 {
		b = c
		goto a
	}
	return 1
b:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	if i^28261|(j^100) != 0 {
		b = c
		goto a
	}
	return 1
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0+19)))
	if g^1920103779|(h^1953391986) != 0 {
		b = c
		goto a
	}
	return 1
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if e^1918989427|(f^116) != 0 {
		b = c
		goto a
	}
	return 1
}
func Fn415(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, y, b, h, i, z, e, A, B, j, k, C, d, l, f, n int32
	var o, p, D, q, r, s, t, u, v, w, E, F, c, x, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W int32
	g = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h-3) <= 4294967293 {
		goto e
	}
	e = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto f
	}
	j = 1
	k = Fn9542(m, e, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if k != 0 {
		d = k
		goto d
	}
	q = e
	r = j
	s = 4
g:
	t = 9
	u = s
	v = q
	w = r
h:
	Fn9525(m, t, w, 0, u, v)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x == 0 {
		goto i
	}
	if 257 <= uint32(x) {
		goto j
	}
	if c != 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9650(m, R, S, 8719629, 3, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9646(m, U, V, 8392534, 8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
l:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	c = F
	goto c
e:
	i = 1
	Fn9524(m, i, 2)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		t = i
		u = 0
		v = g
		w = g
		goto h
	}
a:
	return
d:
	l = 0
	if h == 1 {
		c = l
		goto c
	}
	f = l0 - -64
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if n == 6 {
		goto l
	}
	if n == 1 {
		c = l
		goto c
	}
	o = 2
	p = Fn9542(m, f, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if p != 0 {
		c = p
		goto c
	}
	q = f
	r = o
	s = 5
	goto g
f:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	d = B
	goto d
i:
	Fn9538(m, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = 256
	Fn9533(m, 1, 8541642, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
k:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 129 <= uint32(I) {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9650(m, K, L, 8719629, 3, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9650(m, O, P, 8392534, 8, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 128
	Fn9533(m, 2, 8541642, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var k, b, l, i, e, j, n, o, p, c, d, f, g, q, r, s int32
	var t, u, v, w, x, h int32
	k = m.G0
	b = k - 96
	m.G0 = b
	if l1 == 0 {
		goto e
	}
	if l4 != 0 {
		goto f
	}
	e = l0
	j = l1
g:
	n = Fn27955(m, e)
	a = m.M
	if n != j {
		goto h
	}
	o = Fn8905(m, e, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto i
	}
	c = 8738233
	d = 2
j:
	if l3 == 0 {
		goto k
	}
	if l5 == 0 {
		goto c
	}
	if l6 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l6
	Fn443(m, l3, d, 8566809, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	h = 0
d:
	m.G0 = b + 96
	return h
e:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(l)
	h = 1
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn8924(m, 0, 2, 8564073, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
i:
	v = Fn8907(m, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
	h = 1
	goto d
f:
	if uint32(l1) < 8 {
		goto b
	}
	i = 7
	e = l0 + i
	j = l1 - i
	goto g
h:
	c = 8540414
	d = 1
	goto j
a:
	return 0
k:
	if l5 != 0 {
		goto m
	}
	f = 8646311
n:
	if l6 != 0 {
		goto o
	}
	g = 8640610
p:
	if l7 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	Fn9216(m, l7, 0, 2, 1, 19, 8564073, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
m:
	f = 8698227
	goto n
o:
	g = l6
	goto p
c:
	if l5 != 0 {
		goto q
	}
	if l6 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	Fn443(m, l3, d, 8580213, b+80)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	Fn443(m, l3, d, 8566819, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l6
	Fn443(m, l3, d, 8564127, b - -64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, e, t, f, u, v, j, w, b, g, k, h, x, y, z, l int32
	var A, c, B, C, D, n, E, F, G, H, I, J, K, L, N, i int32
	var O, P, o, Q, p, R, q, S, r, T, d int32
	s = m.G0
	e = s - 16
	m.G0 = e
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if t == 6 {
		goto f
	}
	j = Fn11641(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if j == 0 {
		d = -1
		goto b
	}
	b = j
d:
	g = -1
	k = b + 16
	h = Fn16067(m, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if h == 0 {
		goto g
	}
	c = Fn14131(m, 23564780)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
i:
	Fn14046(m, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = 0
e:
	if i == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q&64 != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	r = S - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto c
	}
	if q&128 != 0 {
		goto k
	}
	Fn9438(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	d = 0
b:
	m.G0 = e + 16
	return d
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if u&64 != 0 {
		b = f
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
	b = f
	goto d
a:
	return 0
g:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8985054, 276, 9120592)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 11, 109, l, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = 0
	goto e
l:
	Fn14046(m, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn16954(m, l1, c, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn16983(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = K
	goto e
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn14046(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = Fn16084(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto m
	}
n:
	Fn16983(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto i
m:
	F = Fn16955(m, c, 4096, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto l
	}
	goto n
j:
	Fn441(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	Fn8924(m, 0, 2, 9239275, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o&64 != 0 {
		d = g
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	p = Q - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		d = g
		goto b
	}
	if o&128 != 0 {
		goto o
	}
	Fn9438(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = g
	goto b
o:
	Fn27978(m, b)
	a = m.M
	d = g
	goto b
k:
	Fn27978(m, b)
	a = m.M
	goto c
}
func Fn537(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, v, f, g, w, x, h, y, k, l, z, A, B, i, C, n int32
	var o, D, E, c, F, G, H, b, I, J, K, L, N, p, O, P int32
	var Q, R, q, r, s, S, T, U, t, u, d, e, V, W, X, Y int32
	_ = T
	j = 0
	v = m.G0
	f = v - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	g = Fn15889(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	if g == 0 {
		d = j
		e = j
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = Fn11250(m, x, 8406805, 8)
	a = m.M
	if h == 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if y != 6 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l == 0 {
		goto c
	}
	z = Fn15898(m, g, 8426733, k+16, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto e
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = Fn11250(m, B, 8407647, 7)
	a = m.M
	if i == 0 {
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if C != 6 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if o == 0 {
		goto d
	}
	D = Fn15898(m, g, 8990353, n+16, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto e
	}
d:
	c = Fn15899(m, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	b = Fn15643(m, G, l1, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if c == 0 {
		d = b
		e = c
		goto b
	}
	if b == 0 {
		d = b
		e = c
		goto b
	}
	if i|h != 0 {
		goto f
	}
	O = Fn15634(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O <= 0 {
		d = b
		e = c
		goto b
	}
	Q = Fn15638(m, b, f+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q <= 0 {
		d = b
		e = c
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q == 0 {
		d = b
		e = c
		goto b
	}
	r = q
	s = 1
g:
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	T = Fn9569(m, l0, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(t-4))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(t-8))) = r
	d = b
	e = c
b:
	Fn441(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15645(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15947(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15890(m, g)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		m.G0 = f + 16
		return
	}
a:
	return
e:
	u = 0
	d = u
	e = u
	goto b
f:
	J = Fn15639(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J <= 0 {
		d = b
		e = c
		goto b
	}
	L = Fn15640(m, b, f+12, 135, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L <= 0 {
		d = b
		e = c
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if p == 0 {
		d = b
		e = c
		goto b
	}
	r = p
	s = base.B2i32(h != 0)
	goto g
}
func Fn608(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, d, c, h, i, e, f, j, k, l, n, o, p, q, r, s int32
	var g, t, u, v int32
	a = l0
a:
	d = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	switch d - 4 {
	case 0, 1, 165, 166:
		goto d
	default:
	case 114, 141, 142, 143, 144, 145, 146:
		goto c
	case 115:
		goto e
	case 124, 125, 126, 128:
		goto f
	case 135, 140:
		goto g
	case 150, 152, 154, 156, 158:
		goto h
	case 163:
		goto i
	}
b:
	return a
h:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[4]))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	a = u + (a + v)
	goto a
g:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	if q != 149 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	g = r + (a + s<<8)
	t = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if t != 121 {
		goto b
	}
	a = g + 3
	goto a
i:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	a = o + (a + p<<8) + 4
	goto a
e:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(a)+6)))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(a)+5)))
	a = l + (a + n<<8)
	goto a
c:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[4]))))
	a = a + k
	goto a
d:
	if l1 == 0 {
		goto b
	}
	goto c
f:
	if l1 == 0 {
		goto b
	}
	c = a
j:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	e = h + (c + i<<8)
	f = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if f == 120 {
		c = e
		goto j
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[4]))))
	a = e + j
	goto a
}
func Fn652(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, d, x, j, y, z, A, p, B, q, r, C, D, e, k int32
	var f, E, l, F, G, H, s, I, t, J, K, g, n, c, L, N int32
	var h, O, P, i, u, v, Q, o, R int32
	w = m.G0
	b = w - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if x == 6 {
		e = l1
		k = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	if j&65280 != 0 {
		goto f
	}
	p = j
g:
	if p&255 == 6 {
		goto h
	}
	q = b + 16
	r = Fn9554(m, q, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if r != 0 {
		e = q
		k = r
		goto b
	}
	Fn9530(m, 1, 4, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	u = b + 16
	v = l2
i:
	Fn11796(m, u)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = v
j:
	if o == b {
		goto k
	}
d:
	m.G0 = b + 32
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if E == 6 {
		g = l2
		n = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	if l&65280 != 0 {
		goto l
	}
	s = l
m:
	if s&255 == 6 {
		goto n
	}
	t = Fn9554(m, b, 2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if t != 0 {
		g = b
		n = t
		goto c
	}
	Fn9530(m, 2, 4, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = b
e:
	if e != b+16 {
		o = i
		goto j
	}
	u = e
	v = i
	goto i
f:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	p = A
	goto g
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = b + 16
	k = B
	goto b
a:
	return
c:
	c = Fn640(m, k, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if c == 0 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N + 1
	h = 0
	Fn646(m, c, n, l0, h, h, h, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P - 1
	i = g
	goto e
l:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	s = H
	goto m
n:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	g = b
	n = I
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	i = g
	goto e
k:
	Fn11796(m, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1146(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, O, f, q, P, r, Q, h, R, S, s, t, T, u, v, w int32
	var x, U, y, i, j, z, V, W, X, k, d, l, Y, A, Z, B int32
	var e, C, D, E, F, c, G, aa, H, b, ab, I, g, ac, ad, ae int32
	var af, J, ag, K, n, L, o, N, ah int32
	p = 0
	O = m.G0
	f = O - 16
	m.G0 = f
	q = 1
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != q {
		goto j
	}
	h = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R == 6 {
		goto k
	}
	s = 1
	t = Fn9542(m, h, s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if t != 0 {
		y = t
		goto d
	}
	u = h
	v = 9
	w = s
	x = 4
l:
	Fn9525(m, v, w, 0, x, u)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
a:
	m.G0 = f + 16
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = i - 16
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if z == 0 {
		goto m
	}
	k = y + 16
	d = *(*int32)(unsafe.Add(a, uint32(z)))
	l = *(*int32)(unsafe.Add(a, uint32(i-12)))
	if l == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)+8))
	A = 2
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if Z == A {
		goto n
	}
	B = A
o:
	if uint32(B) < uint32(Y) {
		goto e
	}
	e = 0
	if d == e {
		c = e
		goto c
	}
	if k == 0 {
		c = e
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if C == 0 {
		c = e
		goto c
	}
	D = Fn12230(m, C, k)
	a = m.M
	if D == 0 {
		c = e
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if E != 0 {
		goto p
	}
	F = d
q:
	c = F
c:
	if c == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if G == 0 {
		goto a
	}
	Fn1506(m, G, l1, j)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto a
j:
	r = 1
	Fn9524(m, r, r)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		u = p
		v = q
		w = p
		x = 0
		goto l
	}
b:
	return
k:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	y = S
	goto d
m:
	V = *(*int32)(unsafe.Add(a, uint32(i)+16))
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	Fn11869(m, 0, 9034556, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto a
e:
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if H == 0 {
		goto a
	}
	b = H
f:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ab != 1 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if I != 0 {
		goto r
	}
s:
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if K != 0 {
		b = K
		goto f
	}
g:
	n = b
t:
	L = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if L != 0 {
		b = L
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if o == d {
		goto a
	}
	if o != 0 {
		n = o
		goto t
	}
	N = 0
	Fn11869(m, N, 9223788, N)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	goto a
n:
	B = 1
	goto o
p:
	F = E
	goto q
r:
	g = I
u:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if ac != 2 {
		goto h
	}
	ad = Fn1084(m, g, k)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if ad == 0 {
		goto h
	}
	Fn1506(m, b, l1, j)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
i:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ag != 1 {
		goto g
	}
	goto s
h:
	J = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if J != 0 {
		g = J
		goto u
	}
	goto i
	goto i
}
func Fn1364(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, g, i, v, c, w, e, x, j, f, y, k, z, A, B int32
	var C, b, D, l, n, o, E, F, G, H, I, J, p, q, K, L int32
	var N, O, P, h, Q, r, s, R int32
	var d int64
	_ = K
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto h
	}
	g = 0
	if l0 == g {
		c = g
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		c = g
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	c = v
d:
	if c == 0 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 8 < uint32(e) {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if x == 1 {
		goto j
	}
	j = l1
k:
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	if int32(1)<<(uint(e)%32)&408 == 0 {
		goto l
	}
m:
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn12474(m, c, f+16, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	r = Q + 1
	if r == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
e:
	s = 0
n:
	R = m.G0
	m.G0 = R + 32
	return s
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn1201(m, 11, 1)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		s = -1
		goto n
	}
a:
	return 0
j:
	j = 25641172
	goto k
l:
	if e == 1 {
		goto c
	}
	if e != 2 {
		goto b
	}
	Fn1078(m, l0, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if z != 2 {
		goto c
	}
	Fn1555(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	b = m.T0[C].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if b != 0 {
		goto o
	}
	p = 0
p:
	q = p
q:
	K = Fn12447(m, c, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
c:
	Fn1555(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto m
o:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23247712
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
	n = f + 16
	if n == l {
		goto f
	}
	o = Fn12621(m, n, B)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	if o != 0 {
		goto f
	}
	Fn12410(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = 0
	goto q
f:
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	if G == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	if H == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, _consts[7]))
	m.T0[I].(func(*base.Module, int32))(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
g:
	p = b
	goto p
}
func Fn1690(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, d, o, w, x, k, l, f, p, y, g, e, n, q, j int32
	var z, A, h, r, s, t, B, C, D, E, F, u, G, H, v, I int32
	var c int32
	b = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if i == b {
		c = b
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if uint32(d) < 4 {
		c = b
		goto a
	}
	o = 2
	w = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i+o))))
	if w^55551|(x^255) == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if G != 0 {
		c = b
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if H != 0 {
		c = b
		goto a
	}
	v = 0
	Fn1686(m, v, l0, 2, 8849213, v)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	return 0
a:
	return c
e:
	k = o
	l = b
c:
	f = k + l
	if uint32(d) <= uint32(f) {
		c = b
		goto a
	}
	if uint32(d) <= uint32(f+1) {
		c = b
		goto a
	}
	p = f + i
	y = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if y != 255 {
		c = b
		goto a
	}
	g = -8
f:
	e = g + p
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	if n != 255 {
		goto d
	}
	if g == 0 {
		goto d
	}
	q = g + 1
	if uint32(f+q+12) < uint32(d) {
		g = q
		goto f
	}
	c = b
	goto a
g:
	if uint32(h) < 8 {
		c = b
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e+14))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e+13))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e+15))))
	u = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = E | F<<(uint(u)%32)
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = C | D<<(uint(u)%32)
	c = 1
	goto a
h:
	t = 0
	Fn1686(m, t, l0, 2, 8712761, t)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	return 0
i:
	if n == 255 {
		c = b
		goto a
	}
	j = g + f + 10
	if uint32(d) <= uint32(j) {
		c = b
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e+11))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e+10))))
	h = z | A<<8
	if uint32(d) < uint32(h) {
		c = b
		goto a
	}
	if uint32(d-h) <= uint32(j) {
		c = b
		goto a
	}
	r = n - 192
	if 26 < uint32(r) {
		k = h
		l = j
		goto c
	}
	s = int32(1) << (uint(r) % 32)
	if s&61167 != 0 {
		goto g
	}
	if s&100663296 == 0 {
		k = h
		l = j
		goto c
	}
	goto h
d:
	goto i
b:
	return 0
}
func Fn1811(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, B, b, n, r, C, o, p, D, s, e, t, E, u, F, G int32
	var H, q, v, w, x, y, z, A, I, d, c, J, K, f, g, L int32
	var h, i, j, k, N int32
	l = 0
	B = m.G0
	b = B - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 516
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-4) <= 4294967292 {
		goto g
	}
	o = l0 + 48
	p = 9
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D != 7 {
		goto h
	}
	s = 1
	if n == s {
		goto i
	}
	e = l0 - -64
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if t != 7 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	q = H
k:
	v = 1
	if n != 3 {
		d = v
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if w == 3 {
		d = v
		goto e
	}
	x = 2
	if w != x {
		goto l
	}
	d = 0
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q != 0 {
		goto m
	}
	if uint32(c-512) < 12 {
		f = c
		g = d
		goto b
	}
	if c == 1024 {
		f = c
		g = d
		goto b
	}
	if uint32(c-256) < 22 {
		f = c
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn8924(m, 0, 2, 8958707, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
c:
	m.G0 = b + 16
	return
d:
	Fn9525(m, k, j, 0, i, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
g:
	r = 1
	Fn9524(m, r, 3)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		h = l
		i = l
		j = l
		k = r
		goto d
	}
a:
	return
h:
	h = o
	i = 6
	j = 1
	k = p
	goto d
b:
	Fn1810(m, o, 0, f, l1, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
i:
	f = 516
	g = s
	goto b
f:
	q = 0
	goto k
j:
	if t == 4 {
		goto n
	}
	u = 2
	F = Fn9548(m, e, b+12, u)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto f
	}
	h = e
	i = 8
	j = u
	k = p
	goto d
n:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	goto f
l:
	y = 3
	z = l0 + 80
	A = Fn9545(m, z, y)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if A == 2 {
		h = z
		i = x
		j = y
		k = p
		goto d
	}
	d = base.B2i32(A != 0)
	goto e
m:
	Fn1810(m, o, q, c, l1, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1849(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s int32
	c = m.G0
	b = c - 192
	m.G0 = b
	Fn7596(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 8928772
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 8447669
	Fn7598(m, 2, b+176)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 9237643
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 8670990
	Fn7598(m, 2, b+160)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 8928772
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 8447414
	Fn7598(m, 2, b+144)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 8928772
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 8447323
	Fn7598(m, 2, b+128)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 8928772
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 8447630
	Fn7598(m, 2, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 8993283
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8670951
	Fn7598(m, 2, b+96)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 8928772
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8447618
	Fn7598(m, 2, b+80)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9162212
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8670936
	Fn7598(m, 2, b - -64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8928772
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8447506
	Fn7598(m, 2, b+48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8928772
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8447531
	Fn7598(m, 2, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8928772
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8447507
	Fn7598(m, 2, b+16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8928772
	*(*int32)(unsafe.Add(a, uint32(b))) = 8447431
	Fn7598(m, 2, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn7599(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn9028(m, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = b + 192
		return
	}
a:
	return
}
func Fn1915(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, D, p, E, d, F, e, c, G, H, f, I, q, J, i int32
	var j, r, s, t, g, u, h, v, K, k, L, l, N, O, P, Q int32
	var w, R, S, T, n, U, V, W, X, x, Y, o, Z, y, z, aa int32
	var ab, A, ac, ad, B, ae, af, ag, ah int32
	C = m.G0
	b = C - 16
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 4 {
		goto g
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 8 {
		goto h
	}
	k = c
i:
	if k != 0 {
		goto j
	}
	Fn9525(m, 9, 1, 0, 18, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
g:
	p = 4
	Fn9524(m, p, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	return
e:
	n = l0 + 80
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if U == 4 {
		goto k
	}
	W = Fn9548(m, n, b+8, 3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto f
	}
	x = 0
	Fn9525(m, 9, 3, x, x, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
j:
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn9525(m, 3, 1, S+16, 0, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
c:
	l = l0 - -64
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if N == 4 {
		goto l
	}
	P = Fn9548(m, l, b+12, 2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto e
	}
	w = 0
	Fn9525(m, 9, 2, w, w, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
h:
	if c == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if f == c {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if I&1 != 0 {
		goto m
	}
	t = f
n:
	g = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(g == c)
	if g == c {
		h = u
		goto d
	}
	if g != 0 {
		t = g
		goto n
	}
	h = u
d:
	v = h
o:
	if v != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	k = K
	goto i
m:
	q = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if q == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+288))
	i = J
	j = q - 1
q:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	s = base.B2i32(r == c)
	if r == c {
		h = s
		goto d
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto q
	}
	h = s
	goto d
p:
	v = 0
	goto o
l:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	goto e
f:
	o = l0 + 96
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if Z == 4 {
		goto r
	}
	z = 4
	aa = Fn9548(m, o, b+z, z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = ad
t:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(ae-8)))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn2115(m, af, ag, ah, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
k:
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	goto f
r:
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	B = y
	goto t
s:
	A = 0
	Fn9525(m, 9, 4, A, A, o)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1923(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, D, p, E, d, F, e, c, G, H, f, I, q, J, i int32
	var j, r, s, t, g, u, h, v, K, k, L, l, N, O, P, Q int32
	var w, R, S, T, n, U, V, W, X, x, Y, o, Z, y, z, aa int32
	var ab, A, ac, ad, B, ae, af, ag, ah, ai int32
	C = m.G0
	b = C - 16
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 4 {
		goto g
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 8 {
		goto h
	}
	k = c
i:
	if k != 0 {
		goto j
	}
	Fn9525(m, 9, 1, 0, 18, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
g:
	p = 4
	Fn9524(m, p, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	return
e:
	n = l0 + 80
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if U == 4 {
		goto k
	}
	W = Fn9548(m, n, b+8, 3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto f
	}
	x = 0
	Fn9525(m, 9, 3, x, x, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
j:
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn9525(m, 3, 1, S+16, 0, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
c:
	l = l0 - -64
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if N == 4 {
		goto l
	}
	P = Fn9548(m, l, b+12, 2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto e
	}
	w = 0
	Fn9525(m, 9, 2, w, w, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
h:
	if c == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if f == c {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if I&1 != 0 {
		goto m
	}
	t = f
n:
	g = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(g == c)
	if g == c {
		h = u
		goto d
	}
	if g != 0 {
		t = g
		goto n
	}
	h = u
d:
	v = h
o:
	if v != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	k = K
	goto i
m:
	q = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if q == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+288))
	i = J
	j = q - 1
q:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	s = base.B2i32(r == c)
	if r == c {
		h = s
		goto d
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto q
	}
	h = s
	goto d
p:
	v = 0
	goto o
l:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	goto e
f:
	o = l0 + 96
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if Z == 4 {
		goto r
	}
	z = 4
	aa = Fn9548(m, o, b+z, z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = ad
t:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(ae-8)))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn2129(m, af, ag, ah, B)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
k:
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	goto f
r:
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	B = y
	goto t
s:
	A = 0
	Fn9525(m, 9, 4, A, A, o)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2255(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bb, p, dM, dN, bc, bd, W, be, dO, q, bf, dP, r, X, Y, Z int32
	var bg, s, aa, ab, bh, ac, bi, bj, bk, dQ, ad, dR, j, bl, bm, dS int32
	var t, bn, dT, u, ae, af, ag, bo, v, ah, ai, bp, aj, bq, br, bs int32
	var dU, ak, dV, bt, w, bu, dW, b, dX, bv, al, bw, dY, x, bx, dZ int32
	var y, am, an, ao, by, z, ap, aq, bz, ar, bA, bB, bC, d0, bD, as int32
	var bE, d1, A, bF, d2, B, at, au, av, bG, C, aw, ax, bH, ay, bI int32
	var bJ, bK, d3, e, D, az, aA, E, bL, d4, k, bM, F, G, bN, H int32
	var aB, bO, bP, I, f, bQ, bR, bS, bT, bU, bV, aC, bW, bX, bY, aD int32
	var aE, bZ, b0, b1, b2, b3, aF, aG, b4, b5, b6, J, K, aH, b7, b8 int32
	var b9, ca, cb, cc, cd, ce, cf, aI, cg, ch, ci, aJ, cj, ck, cl, cm int32
	var cn, co, aK, aL, cp, cq, aM, cr, g, cs, c, d5, d, ct, L, N int32
	var cu, O, aN, cv, cw, P, h, cx, cy, cz, cA, cB, cC, aO, cD, cE int32
	var cF, aP, aQ, cG, cH, cI, cJ, cK, aR, aS, cL, cM, cN, Q, R, aT int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, aU, cX, cY, cZ, aV, c0, c1 int32
	var c2, c3, c4, c5, aW, aX, c6, c7, S, l, aY, c8, c9, da, db, dc int32
	var dd, de, df, dg, aZ, dh, di, dj, a0, dk, dl, dm, dn, do, dp, a1 int32
	var a2, dq, dr, n, ds, T, U, a3, a4, a5, V, i, dt, du, dv, dw int32
	var dx, dy, dz, a6, dA, dB, dC, a7, dD, dE, dF, dG, dH, dI, dJ, a8 int32
	var a9, o, dK, d6, dL, ba int32
	_, _, _, _ = dP, dT, dZ, d2
	bb = 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+216)))
	if p == 0 {
		ak = bb
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	if dM != 0 {
		ak = bb
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	bc = 3
	bd = int32(uint32(dN) >> (uint(bc) % 32))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	be = l1 + W&-8
	dO = *(*int32)(unsafe.Add(a, uint32(be)))
	q = W & 7
	bf = q << (uint(bc) % 32)
	dP = base.B2i32(uint32(q) < 4)
	if uint32(q) < 4 {
		goto f
	}
	r = 0
g:
	X = (int32(uint32(r)>>1)^r)&572662306*3 ^ r
	Y = (int32(uint32(X)>>2)^X)&202116108*5 ^ X
	Z = (int32(uint32(Y)>>4)^Y)&15728880*17 ^ Y
	bg = (int32(uint32(Z)>>8)^Z)&65280*257 ^ Z
	if uint32(q) < 4 {
		goto h
	}
	s = p << (uint(bf-32) % 32)
i:
	aa = (int32(uint32(s)>>1)^s)&572662306*3 ^ s
	ab = (int32(uint32(aa)>>2)^aa)&202116108*5 ^ aa
	bh = 4
	ac = (int32(uint32(ab)>>(uint(bh)%32))^ab)&15728880*17 ^ ab
	bi = (int32(uint32(ac)>>8)^ac)&65280*257 ^ ac
	bj = 16
	*(*int32)(unsafe.Add(a, uint32(be))) = dO ^ (bg&65535 | bi<<(uint(bj)%32))
	bk = l1 + (W|bh)&-4
	dQ = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = dQ ^ (bi&-65536 | int32(uint32(bg)>>(uint(bj)%32)))
	if 0 <= base.I32_extend8_s(p) {
		goto j
	}
	ad = bd - 1
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	if ad != dR {
		j = ad
		goto c
	}
	Fn2147(m, l1)
	a = m.M
	j = ad
c:
	bl = 128
	bm = l1 + j&-8
	dS = *(*int32)(unsafe.Add(a, uint32(bm)))
	t = j & 7
	bn = t << 3
	dT = base.B2i32(uint32(t) < 4)
	if uint32(t) < 4 {
		goto k
	}
	u = 0
l:
	ae = (int32(uint32(u)>>1)^u)&572662306*3 ^ u
	af = (int32(uint32(ae)>>2)^ae)&202116108*5 ^ ae
	ag = (int32(uint32(af)>>4)^af)&15728880*17 ^ af
	bo = (int32(uint32(ag)>>8)^ag)&65280*257 ^ ag
	if uint32(t) < 4 {
		goto m
	}
	v = bl << (uint(bn-32) % 32)
n:
	ah = (int32(uint32(v)>>1)^v)&572662306*3 ^ v
	ai = (int32(uint32(ah)>>2)^ah)&202116108*5 ^ ah
	bp = 4
	aj = (int32(uint32(ai)>>(uint(bp)%32))^ai)&15728880*17 ^ ai
	bq = (int32(uint32(aj)>>8)^aj)&65280*257 ^ aj
	br = 16
	*(*int32)(unsafe.Add(a, uint32(bm))) = dS ^ (bo&65535 | bq<<(uint(br)%32))
	bs = l1 + (j|bp)&-4
	dU = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = dU ^ (bq&-65536 | int32(uint32(bo)>>(uint(br)%32)))
	Fn2147(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l1)+204)) = 4294967296
	ak = 0
b:
	if ak != 0 {
		goto d
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	bt = 3
	w = int32(uint32(dV) >> (uint(bt) % 32))
	bu = 0
	dW = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	b = int32(uint32(dW) >> (uint(bt) % 32))
	dX = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	if dX == bu {
		goto o
	}
p:
	if w != 0 {
		goto q
	}
d:
	return
f:
	r = p << (uint(bf) % 32)
	goto g
h:
	s = 0
	goto i
j:
	j = bd - 1
	goto c
k:
	u = bl << (uint(bn) % 32)
	goto l
m:
	v = 0
	goto n
o:
	bv = 1
	al = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	bw = l1 + al&-8
	dY = *(*int32)(unsafe.Add(a, uint32(bw)))
	x = al & 7
	bx = x << 3
	dZ = base.B2i32(uint32(x) < 4)
	if uint32(x) < 4 {
		goto r
	}
	y = 0
s:
	am = (int32(uint32(y)>>1)^y)&572662306*3 ^ y
	an = (int32(uint32(am)>>2)^am)&202116108*5 ^ am
	ao = (int32(uint32(an)>>4)^an)&15728880*17 ^ an
	by = (int32(uint32(ao)>>8)^ao)&65280*257 ^ ao
	if uint32(x) < 4 {
		goto t
	}
	z = bv << (uint(bx-32) % 32)
u:
	ap = (int32(uint32(z)>>1)^z)&572662306*3 ^ z
	aq = (int32(uint32(ap)>>2)^ap)&202116108*5 ^ ap
	bz = 4
	ar = (int32(uint32(aq)>>(uint(bz)%32))^aq)&15728880*17 ^ aq
	bA = (int32(uint32(ar)>>8)^ar)&65280*257 ^ ar
	bB = 16
	*(*int32)(unsafe.Add(a, uint32(bw))) = dY ^ (by&65535 | bA<<(uint(bB)%32))
	bC = l1 + (al|bz)&-4
	d0 = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = d0 ^ (bA&-65536 | int32(uint32(by)>>(uint(bB)%32)))
	bD = 128
	as = b - 1
	bE = l1 + as&-8
	d1 = *(*int32)(unsafe.Add(a, uint32(bE)))
	A = as & 7
	bF = A << 3
	d2 = base.B2i32(uint32(A) < 4)
	if uint32(A) < 4 {
		goto v
	}
	B = 0
w:
	at = (int32(uint32(B)>>1)^B)&572662306*3 ^ B
	au = (int32(uint32(at)>>2)^at)&202116108*5 ^ at
	av = (int32(uint32(au)>>4)^au)&15728880*17 ^ au
	bG = (int32(uint32(av)>>8)^av)&65280*257 ^ av
	if uint32(A) < 4 {
		goto x
	}
	C = bD << (uint(bF-32) % 32)
y:
	aw = (int32(uint32(C)>>1)^C)&572662306*3 ^ C
	ax = (int32(uint32(aw)>>2)^aw)&202116108*5 ^ aw
	bH = 4
	ay = (int32(uint32(ax)>>(uint(bH)%32))^ax)&15728880*17 ^ ax
	bI = (int32(uint32(ay)>>8)^ay)&65280*257 ^ ay
	bJ = 16
	*(*int32)(unsafe.Add(a, uint32(bE))) = d1 ^ (bG&65535 | bI<<(uint(bJ)%32))
	bK = l1 + (as|bH)&-4
	d3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = d3 ^ (bI&-65536 | int32(uint32(bG)>>(uint(bJ)%32)))
	Fn2147(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l1)+204)) = 4294967296
	goto p
r:
	y = bv << (uint(bx) % 32)
	goto s
t:
	z = 0
	goto u
v:
	B = bD << (uint(bF) % 32)
	goto w
x:
	C = 0
	goto y
q:
	e = l0
	D = bu
z:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	aA = w - D
	if uint32(aA) < uint32(b) {
		goto e
	}
	if b != az {
		goto e
	}
	E = e
	bL = 0 - D
A:
	Fn2147(m, l1)
	a = m.M
	d4 = m.G0
	k = d4 - 16
	m.G0 = k
	bM = int32(uint32(b) >> 3)
	if 0 <= bM-1 {
		goto B
	}
C:
	b5 = b & -8
	b6 = l1 + b5
	J = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	K = 8
	aH = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = 16
	b8 = int32(uint32(aH) >> (uint(b7) % 32))
	b9 = 65280
	ca = (int32(uint32(J)>>(uint(K)%32)) ^ b8) & b9
	cb = ca<<(uint(K)%32) ^ (J&-65536 | b8)
	cc = cb ^ ca
	cd = 4
	ce = 15728880
	cf = 17
	aI = (int32(uint32(cc)>>(uint(cd)%32))^cb)&ce*cf ^ cc
	cg = 2
	ch = 202116108
	ci = 5
	aJ = (int32(uint32(aI)>>(uint(cg)%32))^aI)&ch*ci ^ aI
	cj = 1
	ck = 572662306
	cl = 3
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = (int32(uint32(aJ)>>(uint(cj)%32))^aJ)&ck*cl ^ aJ
	cm = (aH ^ J<<(uint(K)%32)) & b9
	cn = aH&65535 | J<<(uint(b7)%32) ^ cm<<(uint(K)%32)
	co = cn ^ cm
	aK = (int32(uint32(co)>>(uint(cd)%32))^cn)&ce*cf ^ co
	aL = (int32(uint32(aK)>>(uint(cg)%32))^aK)&ch*ci ^ aK
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = (int32(uint32(aL)>>(uint(cj)%32))^aL)&ck*cl ^ aL
	cp = b & 7
	if cp == 0 {
		goto D
	}
	base.MemoryCopy(m, E+b5, k+8, cp)
D:
	m.G0 = k + 16
	cq = E + b
	aM = bL - b
	if uint32(b) <= uint32(w+aM) {
		E = cq
		bL = aM
		goto A
	}
	dL = cq
	ba = 0 - aM
E:
	if uint32(ba) < uint32(w) {
		e = dL
		D = ba
		goto z
	}
	goto d
e:
	if b == az {
		goto F
	}
	g = az
G:
	cs = b - g
	if uint32(aA) < uint32(cs) {
		goto H
	}
	c = cs
I:
	d5 = m.G0
	d = d5 - 16
	m.G0 = d
	if g == 0 {
		goto J
	}
	if c == 0 {
		goto a
	}
	c7 = l1 + g&-8
	S = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	l = 8
	aY = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = 16
	c9 = int32(uint32(aY) >> (uint(c8) % 32))
	da = 65280
	db = (int32(uint32(S)>>(uint(l)%32)) ^ c9) & da
	dc = db<<(uint(l)%32) ^ (S&-65536 | c9)
	dd = dc ^ db
	de = 4
	df = 15728880
	dg = 17
	aZ = (int32(uint32(dd)>>(uint(de)%32))^dc)&df*dg ^ dd
	dh = 2
	di = 202116108
	dj = 5
	a0 = (int32(uint32(aZ)>>(uint(dh)%32))^aZ)&di*dj ^ aZ
	dk = 1
	dl = 572662306
	dm = 3
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = (int32(uint32(a0)>>(uint(dk)%32))^a0)&dl*dm ^ a0
	dn = (aY ^ S<<(uint(l)%32)) & da
	do = aY&65535 | S<<(uint(c8)%32) ^ dn<<(uint(l)%32)
	dp = do ^ dn
	a1 = (int32(uint32(dp)>>(uint(de)%32))^do)&df*dg ^ dp
	a2 = (int32(uint32(a1)>>(uint(dh)%32))^a1)&di*dj ^ a1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = (int32(uint32(a2)>>(uint(dk)%32))^a2)&dl*dm ^ a2
	dq = g & 7
	dr = l - dq
	if uint32(dr) < uint32(c) {
		goto K
	}
	n = c
L:
	if n != 0 {
		goto M
	}
N:
	ds = c - n
	if ds == 0 {
		goto a
	}
	T = g&-8 + l1 + 12
	U = ds
	a3 = e + n
O:
	a4 = 4
	a5 = *(*int32)(unsafe.Add(a, uint32(T-a4)))
	V = *(*int32)(unsafe.Add(a, uint32(T)))
	i = 8
	dt = 65280
	du = (a5 ^ V<<(uint(i)%32)) & dt
	dv = 16
	dw = du<<(uint(i)%32) ^ (a5&65535 | V<<(uint(dv)%32))
	dx = dw ^ du
	dy = 15728880
	dz = 17
	a6 = (int32(uint32(dx)>>(uint(a4)%32))^dw)&dy*dz ^ dx
	dA = 2
	dB = 202116108
	dC = 5
	a7 = (int32(uint32(a6)>>(uint(dA)%32))^a6)&dB*dC ^ a6
	dD = 1
	dE = 572662306
	dF = 3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = (int32(uint32(a7)>>(uint(dD)%32))^a7)&dE*dF ^ a7
	dG = int32(uint32(a5) >> (uint(dv) % 32))
	dH = (dG ^ int32(uint32(V)>>(uint(i)%32))) & dt
	dI = dH<<(uint(i)%32) ^ (V&-65536 | dG)
	dJ = dI ^ dH
	a8 = (int32(uint32(dJ)>>(uint(a4)%32))^dI)&dy*dz ^ dJ
	a9 = (int32(uint32(a8)>>(uint(dA)%32))^a8)&dB*dC ^ a8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = (int32(uint32(a9)>>(uint(dD)%32))^a9)&dE*dF ^ a9
	if uint32(i) <= uint32(U) {
		goto P
	}
	o = U
Q:
	if o != 0 {
		goto R
	}
S:
	dK = U - o
	if dK != 0 {
		T = T + 8
		U = dK
		a3 = o + a3
		goto O
	}
a:
	m.G0 = d + 16
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	*(*int32)(unsafe.Add(a, uint32(l1)+204)) = d6 + c
	dL = e + c
	ba = D + c
	goto E
B:
	F = l1
	G = E
	bN = bM
T:
	H = 4
	aB = *(*int32)(unsafe.Add(a, uint32(F)))
	bO = 16
	bP = int32(uint32(aB) >> (uint(bO) % 32))
	I = *(*int32)(unsafe.Add(a, uint32(F+H)))
	f = 8
	bQ = 65280
	bR = (bP ^ int32(uint32(I)>>(uint(f)%32))) & bQ
	bS = bR<<(uint(f)%32) ^ (I&-65536 | bP)
	bT = bS ^ bR
	bU = 15728880
	bV = 17
	aC = (int32(uint32(bT)>>(uint(H)%32))^bS)&bU*bV ^ bT
	bW = 2
	bX = 202116108
	bY = 5
	aD = (int32(uint32(aC)>>(uint(bW)%32))^aC)&bX*bY ^ aC
	aE = 1
	bZ = 572662306
	b0 = 3
	*(*int32)(unsafe.Add(a, uint32(G+H))) = (int32(uint32(aD)>>(uint(aE)%32))^aD)&bZ*b0 ^ aD
	b1 = (aB ^ I<<(uint(f)%32)) & bQ
	b2 = aB&65535 | I<<(uint(bO)%32) ^ b1<<(uint(f)%32)
	b3 = b2 ^ b1
	aF = (int32(uint32(b3)>>(uint(H)%32))^b2)&bU*bV ^ b3
	aG = (int32(uint32(aF)>>(uint(bW)%32))^aF)&bX*bY ^ aF
	*(*int32)(unsafe.Add(a, uint32(G))) = (int32(uint32(aG)>>(uint(aE)%32))^aG)&bZ*b0 ^ aG
	b4 = bN - aE
	if b4 != 0 {
		F = F + f
		G = G + f
		bN = b4
		goto T
	}
	goto C
F:
	Fn2147(m, l1)
	a = m.M
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+204)) = cr
	g = cr
	goto G
H:
	c = aA
	goto I
J:
	ct = int32(uint32(c) >> 3)
	if 0 <= ct-1 {
		goto U
	}
V:
	cM = c & -8
	cN = l1 + cM
	Q = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	R = 8
	aT = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = 16
	cP = int32(uint32(aT) >> (uint(cO) % 32))
	cQ = 65280
	cR = (int32(uint32(Q)>>(uint(R)%32)) ^ cP) & cQ
	cS = cR<<(uint(R)%32) ^ (Q&-65536 | cP)
	cT = cS ^ cR
	cU = 4
	cV = 15728880
	cW = 17
	aU = (int32(uint32(cT)>>(uint(cU)%32))^cS)&cV*cW ^ cT
	cX = 2
	cY = 202116108
	cZ = 5
	aV = (int32(uint32(aU)>>(uint(cX)%32))^aU)&cY*cZ ^ aU
	c0 = 1
	c1 = 572662306
	c2 = 3
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = (int32(uint32(aV)>>(uint(c0)%32))^aV)&c1*c2 ^ aV
	c3 = (aT ^ Q<<(uint(R)%32)) & cQ
	c4 = aT&65535 | Q<<(uint(cO)%32) ^ c3<<(uint(R)%32)
	c5 = c4 ^ c3
	aW = (int32(uint32(c5)>>(uint(cU)%32))^c4)&cV*cW ^ c5
	aX = (int32(uint32(aW)>>(uint(cX)%32))^aW)&cY*cZ ^ aW
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = (int32(uint32(aX)>>(uint(c0)%32))^aX)&c1*c2 ^ aX
	c6 = c & 7
	if c6 == 0 {
		goto a
	}
	base.MemoryCopy(m, e+cM, d+8, c6)
	goto a
U:
	L = l1
	N = e
	cu = ct
W:
	O = 4
	aN = *(*int32)(unsafe.Add(a, uint32(L)))
	cv = 16
	cw = int32(uint32(aN) >> (uint(cv) % 32))
	P = *(*int32)(unsafe.Add(a, uint32(L+O)))
	h = 8
	cx = 65280
	cy = (cw ^ int32(uint32(P)>>(uint(h)%32))) & cx
	cz = cy<<(uint(h)%32) ^ (P&-65536 | cw)
	cA = cz ^ cy
	cB = 15728880
	cC = 17
	aO = (int32(uint32(cA)>>(uint(O)%32))^cz)&cB*cC ^ cA
	cD = 2
	cE = 202116108
	cF = 5
	aP = (int32(uint32(aO)>>(uint(cD)%32))^aO)&cE*cF ^ aO
	aQ = 1
	cG = 572662306
	cH = 3
	*(*int32)(unsafe.Add(a, uint32(N+O))) = (int32(uint32(aP)>>(uint(aQ)%32))^aP)&cG*cH ^ aP
	cI = (aN ^ P<<(uint(h)%32)) & cx
	cJ = aN&65535 | P<<(uint(cv)%32) ^ cI<<(uint(h)%32)
	cK = cJ ^ cI
	aR = (int32(uint32(cK)>>(uint(O)%32))^cJ)&cB*cC ^ cK
	aS = (int32(uint32(aR)>>(uint(cD)%32))^aR)&cE*cF ^ aR
	*(*int32)(unsafe.Add(a, uint32(N))) = (int32(uint32(aS)>>(uint(aQ)%32))^aS)&cG*cH ^ aS
	cL = cu - aQ
	if cL != 0 {
		L = L + h
		N = N + h
		cu = cL
		goto W
	}
	goto V
K:
	n = dr
	goto L
M:
	base.MemoryCopy(m, e, d+8+dq, n)
	goto N
P:
	o = i
	goto Q
R:
	base.MemoryCopy(m, a3, d+8, o)
	goto S
}
func Fn2415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, f, b, G, d, H, I, J, c, K, e, L, l, N, v int32
	var w, O, x, y, P, Q, R, S, z, T, U, A, V, i, n, W int32
	var B, X, o, p, q, r, C, Y, Z, aa, s, t, u, ab, k, j int32
	var ac, ad, D, E, ae, F int32
	g = 0
	h = m.G0
	f = h + -64
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = 1
	b = Fn2399(m, l1, h+-16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if b == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 1
	d = Fn2399(m, l2, h+-32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if I != 6 {
		i = g
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if J != 6 {
		i = g
		goto b
	}
	c = Fn2400(m, b, h+-48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if c != b {
		goto j
	}
	l = g
k:
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = 16
	O = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = 1
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Q = Fn24316(m, N, v+w, int32(uint32(O)>>(uint(x)%32)), y+w, int32(uint32(P)>>(uint(x)%32)))
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
	if c != 0 {
		s = g
		t = c
		u = l
		goto c
	}
	k = g
	j = l
d:
	if j != 0 {
		goto l
	}
e:
	Fn11796(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	D = d
	E = k
m:
	Fn11796(m, D)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	F = E
n:
	m.G0 = f - -64
	return F
a:
	return 0
h:
	F = -1
	goto n
i:
	D = b
	E = -1
	goto m
c:
	Fn11796(m, t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	k = s
	j = u
	goto d
f:
	C = Fn11675(m, l0, o, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn11796(m, o)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn11796(m, r)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if p == 0 {
		k = C
		j = q
		goto d
	}
	s = C
	t = p
	u = q
	goto c
g:
	o = c
	p = c
	q = e
	r = e
	goto f
b:
	n = Fn2403(m, b, h+-48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if n == 0 {
		goto o
	}
	B = Fn2403(m, d, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if B != 0 {
		o = n
		p = 0
		q = i
		r = B
		goto f
	}
	s = -1
	t = n
	u = i
	goto c
p:
	if c == 0 {
		i = e
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if S != 0 {
		goto q
	}
r:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if U == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
	goto g
j:
	e = Fn2400(m, d, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if d != e {
		goto p
	}
	l = e
	goto k
q:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
	goto r
o:
	k = -1
	j = i
	goto d
l:
	Fn11796(m, j)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, t, b, u, v, i, w, x, y, z, A, d, j, B, k, l int32
	var n, C, D, E, F, o, G, f, H, e, g, p, I, c, J, K int32
	var L, N, O, P, Q, q, R, S, T, U, V, W, X, Y, Z, r int32
	var aa, ab, s int32
	var ac int64
	_, _ = R, aa
	h = 0
	t = m.G0
	b = t - 112
	m.G0 = b
	u = int32(*(*uint16)(unsafe.Add(a, _consts[10])))
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(u)
	ac = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	switch l0 - 1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
		e = h
		g = h
	}
b:
	p = Fn26638(m, b+28, e, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = Fn24697(m, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn24691(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	q = 0
	R = Fn11843(m, b+92, q, 8893638, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn2377(m, l3, 1, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9438(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	m.T0[Y].(func(*base.Module, int32))(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	r = q
h:
	aa = Fn26647(m, p)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	s = r
i:
	m.G0 = b + 112
	return s
c:
	H = Fn27955(m, f)
	a = m.M
	e = f
	g = H
	goto b
e:
	if l2 != 0 {
		goto j
	}
	o = l1 + 16
k:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	f = G
	goto c
d:
	if l2 != 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = A
m:
	if uint32(d+86399) <= 172798 {
		goto n
	}
	Fn2377(m, l3, 1, 8843612)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	s = 0
	goto i
f:
	if l2 != 0 {
		goto o
	}
	i = l1 + 8
p:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto c
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = v - -64
	goto p
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+56))
	d = z
	goto m
n:
	j = base.I32_div_s(d, int32(3600))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	B = base.I32_div_s(d, int32(60))
	k = j*-60 + B
	l = k >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k ^ l - l
	n = b + 96
	C = Fn9109(m, n, 10, 8949223, b+16)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		e = n
		g = C
		goto b
	}
a:
	return 0
j:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = F + 60
	goto k
g:
	r = c
	goto h
}
func Fn2486(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, w, b, x, y, z, A, o, B, C, D, h, i, E, p, q int32
	var r, F, c, e, G, j, k, s, t, l, H, I, u, J, v, K int32
	var L, f, g, d, N, O, P, Q, R, S, T, U int32
	n = 0
	w = m.G0
	b = w - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	Fn2371(m, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	A = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if z == 8 {
		goto d
	}
	o = 0
e:
	B = Fn9561(m, y, o, 9067766, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = *(*int32)(unsafe.Add(a, uint32(D)))
	i = h - 32
	Fn2371(m, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = h - 24
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		goto f
	}
	c = h - 28
	e = Fn24947(m, q, b+16, 64, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = b + 16
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 15 {
		f = e
		g = k
		d = j
		goto c
	}
	if uint32(e) < 64 {
		f = e
		g = k
		d = j
		goto c
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	t = e + 1
	l = Fn9488(m, t, 2, s)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	u = Fn24947(m, I, l, t, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v <= 0 {
		goto g
	}
	Fn9438(m, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	f = u
	g = L
	d = j
c:
	*(*int32)(unsafe.Add(a, _consts[13])) = g
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < N {
		goto h
	}
	P = Fn2365(m, d, f, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if b+16 != d {
		goto i
	}
j:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[13])) = S
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < T {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
b:
	m.G0 = b + 144
	return
a:
	return
d:
	o = l0 + 16
	goto e
f:
	r = 0
	Fn11869(m, r, 8597651, r)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
g:
	f = u
	g = v
	d = l
	goto c
h:
	Fn2379(m, i, 8642053)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	Fn9438(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto j
k:
	Fn2379(m, i, 9163981)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var o, b, e, p, q, r, g, s, t, u, v, w, d, x, y, z int32
	var A, f, B, h, i, C, j, k, l, D, n, E, c int32
	_, _ = q, y
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if l2 != 0 {
		goto e
	}
	if l0 != 0 {
		goto f
	}
	switch l1 + 16 {
	case 0, 17:
		goto g
	default:
	case 16:
		goto h
	}
	Fn2377(m, l4, 1, 8490546)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
i:
	h = -1
	i = l1 + 16
	if 17 < uint32(i) {
		c = h
		goto b
	}
	if int32(1)<<(uint(i)%32)&196609 == 0 {
		c = h
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l5)))
	j = C
j:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j != 0 {
		goto d
	}
	if 0 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7
k:
	Fn2377(m, l4, 1, 8621693)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = -1
b:
	m.G0 = b + 16
	return c
d:
	if 0 < k {
		goto k
	}
	c = 0
	goto b
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = l
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = -1
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l7))) = uint8(n)
	c = n
	goto b
e:
	e = Fn25405(m, 256)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e != 0 {
		goto m
	}
n:
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(l7))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l5))) = e
	*(*int32)(unsafe.Add(a, uint32(l6))) = g
	j = e
	goto j
a:
	return 0
m:
	q = Fn23249(m, e, l3, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto n
c:
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l7))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l5))) = f
	*(*int32)(unsafe.Add(a, uint32(l6))) = l1
	goto i
g:
	d = Fn25405(m, 256)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d != 0 {
		goto o
	}
p:
	if l1 != -16 {
		f = d
		goto c
	}
	Fn23256(m, d, math.Float64frombits(uint64(0xfff0000000000000)), b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = d
	goto c
h:
	t = Fn24703(m, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn22807(m, t, l3, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = v
	goto c
o:
	y = Fn23249(m, d, l3, b+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto p
l:
	Fn2377(m, l4, 1, 8490779)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = -1
	goto b
}
func Fn2662(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, w, b, x, y, z, A, o, B, C, D, h, i, E, p, q int32
	var r, F, c, e, G, j, k, s, t, l, H, I, u, J, v, K int32
	var L, f, g, d, N, O, P, Q, R, S, T, U int32
	n = 0
	w = m.G0
	b = w - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	Fn2371(m, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	A = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if z == 8 {
		goto d
	}
	o = 0
e:
	B = Fn9561(m, y, o, 9067766, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = *(*int32)(unsafe.Add(a, uint32(D)))
	i = h - 16
	Fn2371(m, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = h - 8
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		goto f
	}
	c = h - 12
	e = Fn24995(m, q, b+16, 64, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = b + 16
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 15 {
		f = e
		g = k
		d = j
		goto c
	}
	if uint32(e) < 64 {
		f = e
		g = k
		d = j
		goto c
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	t = e + 1
	l = Fn9488(m, t, 2, s)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	u = Fn24995(m, I, l, t, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v <= 0 {
		goto g
	}
	Fn9438(m, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	f = u
	g = L
	d = j
c:
	*(*int32)(unsafe.Add(a, _consts[13])) = g
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < N {
		goto h
	}
	P = Fn2365(m, d, f, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if b+16 != d {
		goto i
	}
j:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[13])) = S
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < T {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
b:
	m.G0 = b + 144
	return
a:
	return
d:
	o = l0 + 16
	goto e
f:
	r = 0
	Fn11869(m, r, 8597536, r)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
g:
	f = u
	g = v
	d = l
	goto c
h:
	Fn2379(m, i, 8642053)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	Fn9438(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto j
k:
	Fn2379(m, i, 9163981)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2800(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, G, c, H, v, I, w, J, g, K, x, y, L, N, k, z int32
	var l, A, O, n, o, p, q, P, Q, R, S, T, U, V, W, X int32
	var b, Y, Z, h, r, s, B, t, d, e, u, aa, ab, C, D, E int32
	var i, j, ac, ad, ae, F, af, ag, ah, ai, aj, ak int32
	_ = Q
	f = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	Fn2371(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	v = 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I != v {
		goto g
	}
	g = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K != 6 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	k = N
i:
	z = 16
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	A = k + z
	O = Fn27955(m, A)
	a = m.M
	if l == O {
		goto j
	}
	n = 9
	o = g
	p = 1
	q = z
e:
	Fn9525(m, n, p, 0, q, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
a:
	return
j:
	if 157 <= uint32(l) {
		goto k
	}
	if l == 0 {
		goto l
	}
	b = A
m:
	Y = Fn11253(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	h = 0
	r = 8689042
n:
	s = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if B == s {
		i = r
		j = s
		goto c
	}
	t = b + 1
	d = r
	e = B
o:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if u == 0 {
		goto p
	}
	if e == u {
		goto f
	}
	aa = Fn27806(m, e)
	a = m.M
	ab = Fn27806(m, u)
	a = m.M
	if aa == ab {
		goto f
	}
	i = d
	j = e
c:
	ac = Fn27806(m, j)
	a = m.M
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ae = Fn27806(m, ad)
	a = m.M
	if ac-ae != 0 {
		goto q
	}
	if h&131072 != 0 {
		goto d
	}
	Fn9577(m, l1, 8918268, 13, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
g:
	w = 1
	Fn9524(m, w, w)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = v
	o = f
	p = f
	q = f
	goto e
h:
	x = 1
	y = Fn9542(m, g, x)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if y != 0 {
		k = y
		goto i
	}
	n = 9
	o = g
	p = x
	q = 16
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = 156
	Q = Fn11843(m, c+12, 0, 8517996, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn2376(m, 1, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn9438(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
l:
	W = Fn2382(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	b = W
	goto m
d:
	Fn2801(m, b, l1, 8846710)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn2801(m, b, l1, 8453634)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn2801(m, b, l1, 8672761)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn2801(m, b, l1, 8470609)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn2801(m, b, l1, 8788201)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
r:
	i = D
	j = s
	goto c
p:
	i = d
	j = e
	goto c
f:
	C = 1
	D = d + C
	E = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if E != 0 {
		t = t + C
		d = D
		e = E
		goto o
	}
	goto r
q:
	F = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	if F != 0 {
		h = h + 4
		r = F
		goto n
	}
	goto d
	goto d
}
func Fn2864(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, w, b, x, l, n, y, f, z, A, o, B, C, g, D, E int32
	var p, F, G, h, H, I, q, J, K, i, j, r, s, t, u, L int32
	var N, O, P, k, c, d, Q, v, R, S int32
	e = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	Fn2371(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n&-2 != 2 {
		goto e
	}
	f = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 4 {
		goto f
	}
	o = 1
	B = Fn9548(m, f, b+12, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		i = f
		j = o
		goto c
	}
g:
	g = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 4 {
		goto h
	}
	p = 2
	F = Fn9548(m, g, b+8, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		i = g
		j = p
		goto c
	}
i:
	if n == 2 {
		goto b
	}
	h = l0 + 80
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if H == 4 {
		goto j
	}
	q = 3
	J = Fn9548(m, h, b+4, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto b
	}
	i = h
	j = q
c:
	r = i
	s = j
	t = 9
k:
	u = 0
	Fn9525(m, t, s, u, u, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return
a:
	return
b:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = Fn25711(m, N, O, P)
	a = m.M
	if k != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 1
	Fn2372(m, 0, 8825094)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
e:
	Fn9524(m, 2, 3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	r = e
	s = e
	t = l
	goto k
f:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	goto g
h:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	goto i
j:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	goto b
l:
	c = Fn27955(m, k)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	v = d + 16
	if c != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(c+v))) = uint8(R)
	goto d
m:
	base.MemoryCopy(m, v, k, c)
	goto n
}
func Fn3082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var G, g, e, k, H, r, s, d, c, l, t, u, h, v, n, w int32
	var x, f, y, i, z, A, B, C, o, p, q, a, I, D, E, F int32
	var J, K, j int32
	G = m.G0
	g = G - 16
	m.G0 = g
	e = l2 + 1
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = e
	if uint32(l3) <= uint32(e) {
		goto g
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if k == 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[16]))))
	if H != 0 {
		goto a
	}
	r = base.I32_extend8_s(k)
	if r != 92 {
		goto h
	}
	E = l2 + 2
	if uint32(l3) <= uint32(E) {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if 13 < uint32(F) {
		goto a
	}
	if int32(1)<<(uint(F)%32)&13312 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+12)) = 35
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 12
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = 1
	j = e
d:
	m.G0 = g + 16
	return j
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+12)) = 35
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 12
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = 1
	j = e
	goto d
a:
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 4
	J = Fn3083(m, l0, l1, e, l3)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto i
	}
	j = J
	goto d
h:
	if r < 0 {
		goto j
	}
	D = e
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+12)) = 35
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 12
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = 1
	j = D
	goto d
j:
	s = g + 12
	d = *(*int32)(unsafe.Add(b, uint32(s)))
	c = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if uint32(c) <= 223 {
		goto l
	}
	if uint32(c) <= 239 {
		goto m
	}
	f = 2097151
	if 244 < uint32(c) {
		a = f
		goto b
	}
	y = d + 3
	if uint32(l3) <= uint32(y) {
		a = f
		goto b
	}
	i = int32(*(*int8)(unsafe.Add(b, uint32(d)+1)))
	switch c - 240 {
	case 0:
		goto n
	default:
	case 4:
		goto o
	}
	if -65 < i {
		a = f
		goto b
	}
e:
	z = int32(*(*int8)(unsafe.Add(b, uint32(d)+2)))
	if -65 < z {
		a = f
		goto b
	}
	A = int32(*(*int8)(unsafe.Add(b, uint32(y))))
	if -65 < A {
		a = f
		goto b
	}
	B = 6
	C = 63
	o = A
	p = 4
	q = (c<<(uint(B)%32)&448|i&C)<<12 | z&C<<(uint(B)%32)
f:
	*(*int32)(unsafe.Add(b, uint32(s))) = p + d
	a = q | o&63
b:
	if a == 2097151 {
		goto a
	}
	if uint32(a) <= 12271 {
		goto p
	}
	if uint32(a) < 12289 {
		goto c
	}
	if uint32(a) <= 64975 {
		goto q
	}
	if uint32(a) < 65008 {
		goto c
	}
	if uint32(a) < 65534 {
		goto a
	}
	if uint32(a-65536) < 1048576 {
		goto a
	}
c:
	if uint32(a-8204) < 2 {
		goto a
	}
	if uint32(a-8255) < 2 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(g)+12))
	D = I
	goto k
l:
	l = 2097151
	if uint32(c) < 194 {
		a = l
		goto b
	}
	t = d + 1
	if uint32(l3) <= uint32(t) {
		a = l
		goto b
	}
	u = int32(*(*int8)(unsafe.Add(b, uint32(t))))
	if -65 < u {
		a = l
		goto b
	}
	o = u
	p = 2
	q = c << 6 & 1984
	goto f
m:
	h = 2097151
	v = d + 2
	if uint32(l3) <= uint32(v) {
		a = h
		goto b
	}
	n = int32(*(*int8)(unsafe.Add(b, uint32(d)+1)))
	if c == 224 {
		goto r
	}
	if -65 < n {
		a = h
		goto b
	}
s:
	w = int32(*(*int8)(unsafe.Add(b, uint32(v))))
	if -65 < w {
		a = h
		goto b
	}
	x = 6
	o = w
	p = 3
	q = (c<<(uint(x)%32)&960 | n&63) << (uint(x) % 32)
	goto f
r:
	if 224 <= uint32((n - -64)&255) {
		goto s
	}
	a = h
	goto b
o:
	if i <= -113 {
		goto e
	}
	a = f
	goto b
n:
	if 208 <= uint32((i - -64)&255) {
		goto e
	}
	a = f
	goto b
p:
	if uint32(a) <= 8191 {
		goto t
	}
	if uint32(a) < 8304 {
		goto c
	}
	if uint32(a-11264) < 4294964624 {
		goto a
	}
	goto c
t:
	if 894 < uint32(a) {
		goto a
	}
	if uint32(a-248) < 645 {
		goto a
	}
	goto c
q:
	if 4294960896 <= uint32(a-63744) {
		goto c
	}
	goto a
i:
	return 0
}
func Fn3113(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, s, t, b, u, v, d, i, e, w, x, g, y, j, z, k int32
	var A, B, l, n, C, c, D, E, f, F, o, G, p, H, I, q int32
	var J, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn2963(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v == 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	c = s
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if uint32(h) <= uint32(c) {
		goto i
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	E = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[17])))
	f = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b, c, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if f == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	p = f - G
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = p + o
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 9 {
		goto k
	}
b:
	return b
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	goto e
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if 10 <= uint32(i-1) {
		goto l
	}
	e = d
m:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	g = Fn2981(m, w, x+1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if g == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = z + 1
	if k != 0 {
		goto o
	}
p:
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	l = 0
q:
	n = l
r:
	if n != 0 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(C)+68)) = b
	goto g
l:
	if i != 11 {
		l = 0
		goto q
	}
	e = d + 32
	goto m
n:
	j = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j
	n = j
	goto r
o:
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	base.MemoryCopy(m, g, A, k)
	goto p
s:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 27
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	r = c - J
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = r + q
	return b
j:
	return 0
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I != 1 {
		c = f
		goto h
	}
	goto b
	goto b
}
func Fn3729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, h, t, u, i, v, o, e, j, f, p, I, w, x, J, K int32
	var y, z, A, B, C, b, k, g, D, c, d, l, q, E, F, G int32
	var H, r, n int32
	s = base.B2i32(l3 != 0)
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = h + t
	i = u - 1
	if t < 2 {
		goto d
	}
	if l3 == 0 {
		goto e
	}
	v = l2 + l3<<2
	o = l2
	e = h
f:
	j = e + 1
	f = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	p = f & 255
	if 0 <= f {
		goto g
	}
	if uint32((f+95)&255) <= 62 {
		goto h
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	w = e + 2
	x = 1
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<(uint(x)%32))+uint32(_consts[18]))))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(p<<(uint(x)%32))+uint32(_consts[19]))))
	y = J + K
	if uint32(y) <= 7807 {
		goto i
	}
	if f&-33 == -128 {
		goto j
	}
	B = w
k:
	if 4294967279 < uint32(f) {
		goto l
	}
	C = B
m:
	b = C
	k = -1
a:
	*(*int32)(unsafe.Add(a, uint32(o))) = k
	g = o + 4
	D = base.B2i32(uint32(g) < uint32(v))
	if uint32(i) <= uint32(b) {
		c = g
		d = b
		l = D
		goto b
	}
	if uint32(g) < uint32(v) {
		o = g
		e = b
		goto f
	}
	c = g
	d = b
	l = D
b:
	if d != i {
		goto n
	}
	if l == 0 {
		goto o
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	E = 255
	F = q & E
	if 63 <= uint32((q+95)&E) {
		goto p
	}
	G = F + 65216
q:
	if q < 0 {
		goto r
	}
	H = F
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	r = c + 4
	n = u
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	*(*int32)(unsafe.Add(a, uint32(l1))) = i - n + 1
	return (r - l2) >> 2
d:
	c = l2
	d = h
	l = s
	goto b
e:
	c = l2
	d = h
	l = s
	goto b
g:
	b = j
	k = p
	goto a
h:
	b = j
	k = p + 65216
	goto a
i:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[20]))))
	if z != 0 {
		goto t
	}
	A = -1
u:
	b = w
	k = A
	goto a
t:
	A = z
	goto u
j:
	B = j
	goto k
l:
	C = j
	goto m
n:
	r = c
	n = d
	goto c
o:
	r = c
	n = d
	goto c
p:
	G = -1
	goto q
r:
	H = G
	goto s
}
func Fn3943(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, f, r, s, t, d, e, u, v, w, x, y int32
	var z, A, c, g, B, C, D, h, E, F, G, H, I, J, K, i int32
	var L, N, O, P, Q, j, R, S, T, U, V, k, W, X, Y, Z int32
	var aa, l, ab, ac, ad, ae, af int32
	n = m.G0
	b = n - 80
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 75
	if p == 8 {
		goto d
	}
	f = 0
e:
	r = Fn9561(m, o, f, 8993276, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(x) <= 1 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+75)))
	F = *(*int32)(unsafe.Add(a, uint32(h)+856))
	G = *(*int32)(unsafe.Add(a, uint32(F)+192))
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, h, E)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 80
	return
d:
	f = l0 + 16
	goto e
a:
	return
f:
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	Fn11869(m, 0, 8914978, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
h:
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	Fn11869(m, 0, 8893983, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
i:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if J&1 == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(i)+856))
	N = *(*int32)(unsafe.Add(a, uint32(L)+68))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(j)+856))
	S = *(*int32)(unsafe.Add(a, uint32(R)+76))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(k)+856))
	X = *(*int32)(unsafe.Add(a, uint32(W)+68))
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+856))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn4094(m, T, Y, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4040(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, g, p, q, r, d, e, s, t, u, v, w int32
	var x, y, z, A, h, B, c, C, D, E, F, G, H, I, f, J int32
	var K, L, N, O, P, Q, i, R, j, S, T int32
	var U int64
	_ = K
	k = m.G0
	b = k - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 72
	if n == 8 {
		goto d
	}
	g = 0
e:
	p = Fn9561(m, l, g, 8701677, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(v) <= 1 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(z-4) <= 4294967292 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	U = m.T0[C].(func(*base.Module, int32) int64)(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11256(m, base.I32_wrap_i64(U))
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4132(m, b+56, c, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if I == 7 {
		goto i
	}
c:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if Q == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	j = R - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11795(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
d:
	g = l0 + 16
	goto e
a:
	return
f:
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	Fn11869(m, 0, 8914978, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
g:
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if A == 8 {
		goto j
	}
	h = 2
k:
	Fn9533(m, h, 9089484, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
j:
	h = 1
	goto k
i:
	f = 0
l:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = Fn11302(m, J, f, b+56)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4132(m, b+56, c, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if P == 7 {
		f = f + 1
		goto l
	}
	goto c
	goto c
}
func Fn4044(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, v, w, x, n, y, z, A, e, f, B, C, D, E, F int32
	var G, H, g, I, o, J, K, L, N, O, p, q, r, h, i, d int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, s, j, t int32
	var k, u, l int32
	_ = X
	b = m.G0
	c = b + -64
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	x = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b + -4
	if w == 8 {
		goto d
	}
	n = 0
e:
	y = Fn9561(m, v, n, 9067766, b+-32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+60))
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if E == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	o = *(*int32)(unsafe.Add(a, uint32(I)))
	if o == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)+80))
	if J == 0 {
		goto c
	}
	K = Fn11253(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	p = *(*int32)(unsafe.Add(a, uint32(O)+80))
	q = b + -8
	if q != 0 {
		goto h
	}
	r = p + 548
i:
	h = *(*int32)(unsafe.Add(a, uint32(p+524)))
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	if h != 0 {
		goto j
	}
	i = 0
k:
	if i == 0 {
		goto b
	}
	d = i
l:
	P = Fn11253(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = P
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn9572(m, b+-24, 8633510, 5, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn9577(m, b+-24, 8788324, 8, d+4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn9577(m, b+-24, 8592375, 5, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = Fn11300(m, W, b+-24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+80))
	s = b + -8
	if s != 0 {
		goto m
	}
	j = ab + 548
n:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if t == 0 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto p
	}
	u = 0
q:
	l = u
r:
	if l != 0 {
		d = l
		goto l
	}
b:
	m.G0 = c - -64
	return
d:
	n = l0 + 16
	goto e
a:
	return
f:
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	Fn11869(m, 0, 8914978, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
g:
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	Fn11869(m, 0, 8893983, b+-48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	goto b
h:
	r = q
	goto i
j:
	i = h + 8
	goto k
m:
	j = s
	goto n
o:
	l = 0
	goto r
p:
	u = k + 8
	goto q
}
func Fn4440(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, b, u, d, v, w, h, x, e, i, y, f, z, j, A int32
	var k, B, C, l, D, E, F, g, G, H, I, J, K, L, n, N int32
	var o, O, P, Q, R, p, S, T, U, V, W, X, Y, Z, aa, q int32
	var r, ab, ac, ad, ae, af, ag, ah, ai, aj, c, ak int32
	_ = H
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d != 0 {
		goto e
	}
f:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	K = J & 253
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if L != 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	q = *(*int32)(unsafe.Add(a, uint32(aa)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(q)+856))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, q, r+16, ab)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto h
	}
	ai = Fn4442(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = ai
b:
	ak = m.G0
	m.G0 = ak + 32
	return c
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if v != 0 {
		goto i
	}
	g = d
j:
	G = *(*int32)(unsafe.Add(a, uint32(g)+108))
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, g, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto f
i:
	w = *(*int32)(unsafe.Add(a, uint32(d)+60))
	h = m.T0[w].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if h != 0 {
		goto k
	}
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9438(m, D)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		F = *(*int32)(unsafe.Add(a, uint32(b)+4))
		g = F
		goto j
	}
a:
	return 0
k:
	e = 0
	i = h
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	f = y + e
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	if z == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	k = A - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11795(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	l = i - 1
	if l != 0 {
		e = e + 16
		i = l
		goto m
	}
	goto l
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n != 0 {
		goto n
	}
	o = 0
o:
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(o) < uint32(O) {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(R)+28))
	S = *(*int32)(unsafe.Add(a, uint32(p)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto q
	}
	Y = Fn4441(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = Y
	goto b
n:
	N = *(*int32)(unsafe.Add(a, uint32(n)+24))
	o = N
	goto o
p:
	P = int32(*(*uint16)(unsafe.Add(a, _consts[25])))
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(P)
	Q = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	c = 0
	goto b
q:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4423(m, W, l0, 8975526, 293)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = 0
	goto b
h:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4423(m, ag, l0, 8975526, 327)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	c = 0
	goto b
}
func Fn4634(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, I, e, J, f, s, l, b, g, K, t, L, n, o, u, v int32
	var w, h, x, i, y, N, p, z, A, O, P, B, C, Q, R, S int32
	var D, E, T, U, j, F, V, W, k, X, q, c, d, Y, G, Z int32
	var H, aa int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(r) {
		goto g
	}
	if r == 0 {
		goto c
	}
	f = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 8 {
		goto h
	}
	B = s
i:
	if B&255 == 1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[27]))
	if C == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Fn9525(m, 4, 1, R+16, 0, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return
g:
	Fn9524(m, 0, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = 0
	Fn9525(m, 1, e, e, e, e)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		return
	}
a:
	return
k:
	H = 0
	Fn11869(m, H, 8479551, H)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return
d:
	F = -1
	if j == 0 {
		k = F
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)+256))
	if V != 0 {
		k = F
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)+584))
	k = W
e:
	if 41 < uint32(k) {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(k<<3)+uint32(_consts[28])))
	q = X
m:
	c = Fn27955(m, q)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	G = d + 16
	if c != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(c+G))) = uint8(Z)
	return
c:
	D = *(*int32)(unsafe.Add(a, _consts[29]))
	E = 0
	Fn8924(m, E, 8192, 8910371, E)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if D == 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(D-16)))
	j = U
	goto d
h:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	b = *(*int32)(unsafe.Add(a, _consts[27]))
	if b == 0 {
		p = l
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if g == b {
		p = l
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if K&1 != 0 {
		goto p
	}
	w = g
q:
	h = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = base.B2i32(h == b)
	if h == b {
		i = x
		goto b
	}
	if h != 0 {
		w = h
		goto q
	}
	i = x
b:
	y = i
r:
	if y == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	p = N
f:
	z = *(*int32)(unsafe.Add(a, uint32(p-16)))
	if z != 0 {
		j = z
		goto d
	}
	A = 0
	Fn11869(m, A, 8915501, A)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
s:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	B = P
	goto i
p:
	t = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if t == 0 {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+288))
	n = L
	o = t - 1
u:
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	v = base.B2i32(u == b)
	if u == b {
		i = v
		goto b
	}
	if o != 0 {
		n = n + 4
		o = o - 1
		goto u
	}
	i = v
	goto b
t:
	y = 0
	goto r
j:
	Fn9525(m, 9, 1, 0, 19, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
l:
	q = 9355702
	goto m
n:
	base.MemoryCopy(m, G, q, c)
	goto o
}
func Fn4647(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, c, F, t, G, g, H, h, b, I, J, i, K, u, L, n int32
	var o, v, w, x, j, y, k, z, N, p, O, P, Q, q, R, S int32
	var T, U, A, V, W, r, B, s, C, l, X, d, e, f, Y, D int32
	var Z int32
	E = m.G0
	c = E - 16
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != 2 {
		goto g
	}
	h = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[30]))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 8 {
		goto h
	}
	p = b
i:
	if p == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn9525(m, 3, 1, P+16, 0, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	return
g:
	t = 2
	Fn9524(m, t, t)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	g = 0
	Fn9525(m, 1, g, g, g, g)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto a
	}
b:
	return
c:
	q = l0 - -64
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if R == 4 {
		goto k
	}
	T = Fn9548(m, q, c+12, 2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T != 0 {
		goto e
	}
	A = 0
	Fn9525(m, 9, 2, A, A, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
h:
	if b == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if i == b {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if K&1 != 0 {
		goto l
	}
	x = i
m:
	j = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = base.B2i32(j == b)
	if j == b {
		k = y
		goto d
	}
	if j != 0 {
		x = j
		goto m
	}
	k = y
d:
	z = k
n:
	if z != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[30]))
	p = N
	goto i
l:
	u = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if u == 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+288))
	n = L
	o = u - 1
p:
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	w = base.B2i32(v == b)
	if v == b {
		k = w
		goto d
	}
	if o != 0 {
		n = n + 4
		o = o - 1
		goto p
	}
	k = w
	goto d
o:
	z = 0
	goto n
j:
	Fn9525(m, 9, 1, 0, 18, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto a
e:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(W-12)))
	if r == 0 {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B&127 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
k:
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
r:
	s = 0
	if r == s {
		d = s
		goto f
	}
	C = r + 132
s:
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	if l == 0 {
		d = s
		goto f
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(l)+4)))
	if B != X {
		C = l
		goto s
	}
	d = l + 5
f:
	if d == 0 {
		goto t
	}
	e = Fn27955(m, d)
	a = m.M
	f = Fn9485(m, e&-8+24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	D = f + 16
	if e != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(e+D))) = uint8(Z)
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
u:
	base.MemoryCopy(m, D, d, e)
	goto v
}
func Fn4652(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, d, F, p, G, e, H, f, b, I, j, g, J, q, K, k int32
	var l, r, s, t, h, u, i, v, L, n, c, w, N, O, o, P int32
	var Q, R, S, T, x, U, V, W, X, Y, y, z, Z, A, aa, B int32
	var ab, C, ac, ad, ae, af, D, ag int32
	_ = V
	E = m.G0
	d = E - 272
	m.G0 = d
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != 1 {
		goto f
	}
	f = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[27]))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 8 {
		goto g
	}
	o = b
h:
	if o == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Fn9525(m, 3, 1, Q+16, 0, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = d + 272
	return
f:
	p = 1
	Fn9524(m, p, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = 0
	Fn9525(m, 1, e, e, e, e)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto b
	}
a:
	return
j:
	S = Fn27124(m, c, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto k
	}
	if l2 == 1 {
		goto l
	}
	z = Fn27036(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	A = Fn27037(m, z, d+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if A != 0 {
		goto m
	}
	B = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	if A == 0 {
		goto o
	}
c:
	C = Fn27096(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if C != 0 {
		goto p
	}
	Fn27978(m, z)
	a = m.M
q:
	ae = Fn27124(m, c, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto b
	}
	D = 0
	Fn8924(m, D, 8, 8853225, D)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
g:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if b == 0 {
		n = j
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if g == b {
		n = j
		goto e
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if J&1 != 0 {
		goto r
	}
	t = g
s:
	h = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(h == b)
	if h == b {
		i = u
		goto d
	}
	if h != 0 {
		t = h
		goto s
	}
	i = u
d:
	v = i
t:
	if v == 0 {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	n = L
e:
	c = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if c != 0 {
		goto j
	}
	w = 0
	Fn11869(m, w, 8915501, w)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
u:
	O = *(*int32)(unsafe.Add(a, _consts[27]))
	o = O
	goto h
r:
	q = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if q == 0 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+288))
	k = K
	l = q - 1
w:
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	s = base.B2i32(r == b)
	if r == b {
		i = s
		goto d
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto w
	}
	i = s
	goto d
v:
	v = 0
	goto t
i:
	Fn9525(m, 9, 1, 0, 18, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
k:
	x = 0
	Fn8924(m, x, 8, 8853183, x)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	V = Fn27094(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn27095(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto x
	}
	y = 2
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	goto q
x:
	y = 3
	goto y
m:
	B = 3
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 16
	Fn11863(m, 2, 8569492, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
p:
	Fn27076(m, C)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4800(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, g, s, t, e, c, u, h, v, w, x, y, z int32
	var A, B, C, D, i, E, F, d, G, H, j, I, J, K, L, N int32
	var O, P, Q, R, k, S, l, T, U, V, W, X, Y, n, Z, aa int32
	var ab, f, ac, ad, o, ae int32
	_, _, _, _, _ = v, C, O, X, Z
	p = m.G0
	b = p - 48
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(g)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	e = g - t
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+106)))
	if x&8 != 0 {
		goto e
	}
	i = Fn4869(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if i == 0 {
		goto f
	}
	d = i
g:
	G = Fn4882(m, d, b+44, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto h
	}
	k = Fn4871(m, d, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if k == 0 {
		goto i
	}
	n = 0
	Z = Fn4873(m, d, n, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	f = Fn9252(m, k, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if f != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ae = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
b:
	m.G0 = b + 48
	return
c:
	Fn9523(m)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto b
	}
a:
	return
d:
	u = *(*int32)(unsafe.Add(a, _consts[31]))
	h = 0
	v = Fn10001(m, u, h, 8490946, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
e:
	y = *(*int32)(unsafe.Add(a, uint32(c)+88))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	B = *(*int32)(unsafe.Add(a, _consts[31]))
	C = Fn10001(m, B, 0, 8396264, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	d = F
	goto g
h:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(j)+88))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(j)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	L = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int32)(unsafe.Add(a, _consts[31]))
	O = Fn10001(m, N, 0, 8578563, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9438(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
i:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(l)+88))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(l)+48))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	W = *(*int32)(unsafe.Add(a, _consts[31]))
	X = Fn10001(m, W, 0, 9283406, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ad&64 != 0 {
		goto k
	}
	o = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	goto b
k:
	o = 6
	goto l
}
func Fn5384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var l, a, n, o, p, c, d, e, f, g, h, i, q, r, s, t int32
	var u, j, k int32
	l = m.G0
	a = l - 128
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+112)) = 0
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a+92))) = a + 96
	*(*int32)(unsafe.Add(b, uint32(a+88))) = a + 112
	*(*int32)(unsafe.Add(b, uint32(a+84))) = a + 100
	*(*int32)(unsafe.Add(b, uint32(a+80))) = a + 116
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = a + 104
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = a + 120
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = a + 108
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = a + 124
	o = Fn9560(m, n, 8495949, a - -64)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != -1 {
		goto b
	}
	k = -1
c:
	m.G0 = a + 128
	return k
a:
	return 0
b:
	c = *(*int32)(unsafe.Add(b, uint32(a)+100))
	d = *(*int32)(unsafe.Add(b, uint32(a)+116))
	e = *(*int32)(unsafe.Add(b, uint32(a)+104))
	f = *(*int32)(unsafe.Add(b, uint32(a)+120))
	g = *(*int32)(unsafe.Add(b, uint32(a)+108))
	h = *(*int32)(unsafe.Add(b, uint32(a)+124))
	i = *(*int32)(unsafe.Add(b, uint32(a)+112))
	if i != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(a+20))) = c
	*(*int32)(unsafe.Add(b, uint32(a+16))) = d
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(a))) = h
	t = Fn5471(m, l1, l4, l2, 9019549, 8509586, a)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = t
e:
	*(*int32)(unsafe.Add(b, uint32(l3))) = j
	k = 0
	goto c
d:
	*(*int32)(unsafe.Add(b, uint32(a+48))) = d
	*(*int32)(unsafe.Add(b, uint32(a+52))) = c
	*(*int32)(unsafe.Add(b, uint32(a+56))) = i
	q = *(*int32)(unsafe.Add(b, uint32(a)+96))
	*(*int32)(unsafe.Add(b, uint32(a+60))) = q
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = h
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = e
	r = Fn5471(m, l1, l4, l2, 9019549, 8509547, a+32)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = r
	goto e
}
func Fn5587(m *base.Module, l0 int32) {
	a := m.M
	var g, h, v, w, x, y, z, d, e, i, A, f, B, j, C, k int32
	var D, E, F, c, l, G, n, H, o, I, J, K, L, N, O, p int32
	var P, q, Q, R, S, r, T, s, U, V, b, t, W, u, X, Y int32
	var Z, aa, ab, ac int32
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if h != 0 {
		goto g
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < z {
		goto i
	}
j:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn9438(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn9438(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if O == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	q = P - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn11795(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+49)))
	if S == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	s = T - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn11795(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t&64 != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	u = W - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto b
	}
	if t&128 != 0 {
		goto k
	}
	Fn9438(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn11312(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn9482(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn9438(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	return
g:
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn9438(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn9438(m, x)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto h
	}
a:
	return
i:
	d = 0
	e = g
	i = g
l:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = A + d
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	if B == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	k = C - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11795(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(F+e)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l&64 != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	n = G - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto c
	}
	if l&128 != 0 {
		goto m
	}
	Fn9438(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	o = i + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o < I {
		d = d + 16
		e = e + 4
		i = o
		goto l
	}
	goto j
m:
	Fn27978(m, c)
	a = m.M
	goto c
k:
	Fn27978(m, b)
	a = m.M
	goto b
}
func Fn5631(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, e, A, j, B, C, D, l, E, n, F, G, H, c, o int32
	var I, f, J, K, L, p, N, q, O, r, s, h, P, Q, t, k int32
	var d, g, R, S, u, v, T, w, i, U, V, x, W, y, X, Y int32
	_ = B
	z = m.G0
	b = z - 32
	m.G0 = b
	e = Fn9459(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1128618053
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	B = Fn10029(m, l0, b+16, b, j, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if D == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	n = E - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11795(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
d:
	if l1 == 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if H != 7 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if l2 != 0 {
		goto i
	}
	f = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if J&4 != 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q+(O|f)<<2)))
	if r == -1 {
		k = f
		goto c
	}
	s = r
k:
	h = s + q
	P = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if P != f {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if Q != 0 {
		goto e
	}
	d = h
f:
	if d == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if R != 10 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	w = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	if w&65280 == 0 {
		goto a
	}
	i = v
g:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
a:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if V == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	y = W - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
h:
	m.G0 = b + 32
	return
b:
	return
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if o&65280 != 0 {
		i = c
		goto g
	}
	goto a
c:
	d = k
	goto f
j:
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(f) < uint32(K) {
		goto m
	}
n:
	d = 0
	goto f
m:
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = L + 0
	N = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if N != 0 {
		k = p
		goto c
	}
	goto n
o:
	k = f
	goto c
e:
	t = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if t != -1 {
		s = t
		goto k
	}
	goto o
l:
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if u&65280 != 0 {
		i = g
		goto g
	}
	goto a
	goto a
}
func Fn5818(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, S, l, y, T, U, n, o, i, z, V, A, B, W, e, X int32
	var f, j, g, Y, C, D, p, k, Z, aa, E, ab, ac, F, G, H int32
	var q, r, I, h, s, t, J, ad, ae, K, af, ag, u, v, L, ah int32
	var ai, N, aj, ak, w, x, O, b, c, P, Q, R, al, am, an, ao int32
	d = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(S-17760)))
	y = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if y == d {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l)+16))
	n = d
	o = d
	i = U
	z = y
d:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if V == 0 {
		b = n
		c = o
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	W = *(*int32)(unsafe.Add(a, uint32(B)+168))
	e = W + o
	X = *(*int32)(unsafe.Add(a, uint32(B)+164))
	f = X + n
	j = *(*int32)(unsafe.Add(a, uint32(A)+40))
	if j == 0 {
		b = f
		c = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if g == 0 {
		b = f
		c = e
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	C = 1
	D = Y << (uint(C) % 32) & 8
	p = D ^ 24
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if g&C != 0 {
		goto e
	}
	H = k
	q = f
	r = e
	I = g
f:
	if g == 1 {
		b = q
		c = r
		goto a
	}
	h = H
	s = q
	t = r
	J = I
g:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if ad != 0 {
		goto h
	}
	u = s
	v = t
i:
	L = h + (0 - D)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(L+32))))
	if ah != 0 {
		goto j
	}
	w = u
	x = v
k:
	O = J - 2
	if O != 0 {
		h = h + p + p
		s = w
		t = x
		J = O
		goto g
	}
	b = w
	c = x
a:
	P = z - 1
	if P != 0 {
		n = b
		o = c
		i = i + (T<<1&8 ^ 24)
		z = P
		goto d
	}
	Q = b
	R = c
l:
	al = Fn11253(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = al
	Fn9586(m, l1, Q)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	Fn9586(m, l1, R)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	return
c:
	Q = d
	R = d
	goto l
e:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if Z != 0 {
		goto m
	}
	F = f
	G = e
n:
	H = k + p
	q = F
	r = G
	I = g - 1
	goto f
m:
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	E = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)+168))
	ac = *(*int32)(unsafe.Add(a, uint32(E)+164))
	F = ac + f
	G = ab + e
	goto n
h:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(K)+168))
	ag = *(*int32)(unsafe.Add(a, uint32(K)+164))
	u = ag + s
	v = af + t
	goto i
j:
	ai = *(*int32)(unsafe.Add(a, uint32(L+24)))
	N = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(N)+168))
	ak = *(*int32)(unsafe.Add(a, uint32(N)+164))
	w = ak + u
	x = aj + v
	goto k
b:
	return
}
func Fn5835(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, f, H, I, j, J, K, L, g, b, k, l, h, e, N, n int32
	var o, p, q, r, c, s, O, t, u, v, w, P, x, y, z, A int32
	var B, C, D, E, i, F, Q, G int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = d - 83312
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H)+120)))
	if I != 1 {
		goto g
	}
	K = Fn5925(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K < 0 {
		goto h
	}
i:
	D = d - 17756
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E != 0 {
		goto j
	}
b:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = G
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = G
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
g:
	j = 0
	Fn8924(m, j, 2, 8853972, j)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		return
	}
a:
	return
h:
	g = *(*int32)(unsafe.Add(a, uint32(d-17760)))
	b = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if b == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	l = 1
	h = k<<(uint(l)%32)&8 ^ 24
	e = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if b&l != 0 {
		goto k
	}
	q = e
	r = b
l:
	if b == 1 {
		goto c
	}
	c = q
	s = r
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if O == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = 0
	*(*uint16)(unsafe.Add(a, uint32(u)+120)) = uint16(v)
	*(*uint8)(unsafe.Add(a, uint32(u)+69)) = uint8(v)
d:
	w = c + (0 - k<<1&8)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(w+32))))
	if P == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(w+24)))
	if x == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = 0
	*(*uint16)(unsafe.Add(a, uint32(y)+120)) = uint16(z)
	*(*uint8)(unsafe.Add(a, uint32(y)+69)) = uint8(z)
e:
	A = s - 2
	if A != 0 {
		c = c + h + h
		s = A
		goto m
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = 0
	*(*uint16)(unsafe.Add(a, uint32(B)+120)) = uint16(C)
	*(*uint8)(unsafe.Add(a, uint32(B)+69)) = uint8(C)
	goto i
k:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if N == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+120)) = uint16(p)
	*(*uint8)(unsafe.Add(a, uint32(o)+69)) = uint8(p)
f:
	q = e + h
	r = b - 1
	goto l
j:
	i = E
n:
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn9438(m, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if F != 0 {
		i = F
		goto n
	}
	goto b
	goto b
}
func Fn5968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, e, q, r, s, t, u, v, w, h, x, i, c int32
	var d, y, j, z, A, B, C, f, D, g, E, k, F, G, H, I int32
	var J int32
	var l, K int64
	_ = I
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[33])))
	if o != 36 {
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[34])))
	if l <= 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[35])))
	e = Fn5452(m, p, base.I32_wrap_i64(l))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r)+120)))
	if s != 1 {
		goto e
	}
	Fn9588(m, l2+81952, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
d:
	if l3 == -559038242 {
		goto f
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[34])))
	d = Fn9485(m, c&-8+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if c != 0 {
		goto h
	}
i:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = d
j:
	Fn9438(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B)+120)))
	if C != 1 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[36])))
	I = Fn11300(m, H, b)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		goto b
	}
a:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[34])))
	v = Fn2930(m, b, e, u, 1, 512)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto l
	}
	i = 0
m:
	if i == 0 {
		goto j
	}
	goto g
l:
	h = 0
	Fn8924(m, h, 2, 8542427, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = -1
	goto m
h:
	base.MemoryCopy(m, j, e, c)
	goto i
k:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if D != 10 {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	k = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if k&65280 != 0 {
		goto o
	}
p:
	Fn11796(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
n:
	K = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto b
o:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = F + 1
	goto p
}
func Fn5974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, c, i, r, s, t, j, f, u, v, w, x, y, z, A int32
	var B, k, C, D, l, E, F, G, d, e, H, g, I, n, J, K int32
	var L, N, O, P, Q, R, S int32
	var h, o, p, T int64
	_, _ = y, O
	q = m.G0
	b = q - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[35])))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = r
	s = *(*int32)(unsafe.Add(a, uint32(i)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[33])))
	if t != 42 {
		goto c
	}
	h = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[34])))
	if h == -1 {
		goto c
	}
	if h == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = h
e:
	f = Fn5458(m, c, b+28)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if f != 0 {
		goto f
	}
	Fn9588(m, j, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
g:
	p = o - 1
	if p != 0 {
		o = p
		goto e
	}
b:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+8)))
	if E != 0 {
		goto h
	}
i:
	Fn9438(m, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.G0 = b + 32
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = k - 1
	if k == 0 {
		goto b
	}
j:
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn9588(m, C, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = l - 1
	if l != 0 {
		goto j
	}
	goto b
a:
	return
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5459(m, c, f, v, b+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	y = Fn11300(m, x, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn9438(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto g
h:
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F)+120)))
	if G != 1 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[36])))
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	O = Fn11300(m, L, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn9438(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto i
k:
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H != 10 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 != 0 {
		goto m
	}
n:
	Fn11796(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto d
l:
	T = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto d
m:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
	goto n
}
func Fn6007(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, c, s, t, u, i, j, v, w, k, x, y, h, z, A, b int32
	var d, B, C, D, e, E, F, f, G, l, n, o, p, H, I, J int32
	var g, K, q int32
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(u-16)))
	if i == 0 {
		goto f
	}
	Fn6008(m, c+8, i, 0, 9355702)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h != 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, _consts[32]))
	g = J
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if K&64 != 0 {
		goto h
	}
	q = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
c:
	m.G0 = c + 16
	return
e:
	Fn9523(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto c
	}
a:
	return
f:
	j = *(*int32)(unsafe.Add(a, _consts[37]))
	if j != 0 {
		goto j
	}
k:
	k = 0
	Fn11869(m, k, 8491073, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
j:
	v = *(*int32)(unsafe.Add(a, uint32(j)+16))
	w = *(*int32)(unsafe.Add(a, _consts[38]))
	if v == w {
		goto c
	}
	goto k
g:
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(h+z)+16)) = uint8(A)
	b = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(B) <= uint32(d) {
		goto l
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if C&64 != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if D != 1 {
		goto d
	}
	e = Fn9490(m, b, 1, d, 24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F & -513
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	g = e
	goto b
l:
	g = b
	goto b
d:
	f = Fn9485(m, d&-8+24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(l) {
		goto m
	}
	n = l
n:
	o = n + 1
	if o != 0 {
		goto o
	}
p:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if H&64 == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	g = f
	goto b
m:
	n = d
	goto n
o:
	p = 16
	base.MemoryCopy(m, f+p, b+p, o)
	goto p
q:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = I - 1
	goto r
h:
	q = 6
	goto i
}
func Fn6015(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, e, s, h, t, u, i, v, w, x, b, y, z, f, A int32
	var B, g, C, D, j, E, k, l, F, n, G, d, o, H, c, I int32
	var J, K, L, N, O, p, P, Q int32
	_ = L
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(e-16)))
	if s == 0 {
		goto f
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e-24))))
	if w == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(e-32)))
	b = x + 48
	if b == 0 {
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if y != 2 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z != 0 {
		goto h
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	return
e:
	Fn9523(m)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return
	}
a:
	return
b:
	return
f:
	h = *(*int32)(unsafe.Add(a, _consts[37]))
	if h != 0 {
		goto i
	}
j:
	i = 0
	Fn11869(m, i, 8491073, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
i:
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	u = *(*int32)(unsafe.Add(a, _consts[38]))
	if t == u {
		goto b
	}
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	return
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if f&1 != 0 {
		goto k
	}
	g = f
l:
	if g == 0 {
		goto m
	}
	C = Fn11253(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	j = *(*int32)(unsafe.Add(a, uint32(b)+68))
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = 28
	l = E * k
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = F << 17 >> 31 & k
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j+l+n)+24)))
	if G != 183 {
		goto b
	}
	d = n + l + j + 52
n:
	o = *(*int32)(unsafe.Add(a, uint32(d-36)))
	if o&6 == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = H + o&-8
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if I == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	L = Fn11284(m, J, K, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if O == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = P + 1
c:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Q == 183 {
		d = d + 28
		goto n
	}
	goto b
k:
	A = *(*int32)(unsafe.Add(a, _consts[39]))
	B = *(*int32)(unsafe.Add(a, uint32(A+f)))
	g = B
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	return
}
func Fn6078(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, c, t, u, i, j, k, v, w, l, x, y, z, h, A, B int32
	var b, d, C, D, E, e, F, G, f, H, n, o, p, q, I, J int32
	var K, g, L, r int32
	s = m.G0
	c = s - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if j == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(i-12)))
	Fn6008(m, c+8, j, y, 9355702)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h != 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, _consts[32]))
	g = K
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if L&64 != 0 {
		goto h
	}
	r = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
c:
	m.G0 = c + 16
	return
e:
	Fn9523(m)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto c
	}
a:
	return
f:
	k = *(*int32)(unsafe.Add(a, _consts[37]))
	if k != 0 {
		goto j
	}
k:
	l = 0
	Fn11869(m, l, 8491073, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
j:
	v = *(*int32)(unsafe.Add(a, uint32(k)+16))
	w = *(*int32)(unsafe.Add(a, _consts[38]))
	if v == w {
		goto c
	}
	goto k
g:
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(h+A)+16)) = uint8(B)
	b = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(C) <= uint32(d) {
		goto l
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if D&64 != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if E != 1 {
		goto d
	}
	e = Fn9490(m, b, 1, d, 24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G & -513
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	g = e
	goto b
l:
	g = b
	goto b
d:
	f = Fn9485(m, d&-8+24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(n) {
		goto m
	}
	o = n
n:
	p = o + 1
	if p != 0 {
		goto o
	}
p:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if I&64 == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	g = f
	goto b
m:
	o = d
	goto n
o:
	q = 16
	base.MemoryCopy(m, f+q, b+q, p)
	goto p
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J - 1
	goto r
h:
	r = 6
	goto i
}
func Fn6128(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, k, x, c, l, y, z, d, h, A, n, o, B, C, i int32
	var p, D, E, F, e, G, j, q, H, f, g, I, r, s, t, J int32
	var K, L, N, O, P, Q, R, u, v int32
	_ = Q
	w = m.G0
	b = w - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if k == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = x
	l = k * 24
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if y == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+20)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h&4 != 0 {
		goto g
	}
h:
	n = h & 16
	if l1 == base.B2i32(n == 0) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if n != 0 {
		goto i
	}
	if h&512 != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)+32))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	e = E + (F-32)&-16
j:
	if e == 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	j = e
	q = G
k:
	switch q & 255 {
	case 0:
		goto a
	default:
		f = j
	case 10:
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if r&65280 == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if s&15 != 8 {
		goto n
	}
	t = 0
o:
	if t == 0 {
		goto p
	}
	Fn11800(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
d:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if L == 11 {
		goto q
	}
e:
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = Fn11285(m, P, z, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
a:
	u = 24
	v = l - u
	if v != 0 {
		c = c + u
		l = v
		goto f
	}
c:
	m.G0 = b + 16
	return
g:
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if A != l0 {
		goto a
	}
	goto h
i:
	B = *(*int32)(unsafe.Add(a, uint32(o)+36))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	i = B + C<<4
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if p != 12 {
		j = i
		q = p
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	e = D
	goto j
l:
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	f = H + 8
	goto m
n:
	t = s & 128
	goto o
p:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
	goto d
b:
	return
q:
	N = Fn10028(m, b, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N != 0 {
		goto c
	}
	goto e
	goto e
}
func Fn6190(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, c, s, t, u, h, j, v, w, k, x, y, z, A, i, B int32
	var C, b, d, D, E, F, e, G, H, f, I, l, n, o, p, J int32
	var K, L, g, N, q int32
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(u-16)))
	if h == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn6131(m, c+8, y, z, 9355702)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, _consts[32]))
	g = L
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if N&64 != 0 {
		goto h
	}
	q = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
c:
	m.G0 = c + 16
	return
e:
	Fn9523(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto c
	}
a:
	return
f:
	j = *(*int32)(unsafe.Add(a, _consts[37]))
	if j != 0 {
		goto j
	}
k:
	k = 0
	Fn11869(m, k, 8491073, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
j:
	v = *(*int32)(unsafe.Add(a, uint32(j)+16))
	w = *(*int32)(unsafe.Add(a, _consts[38]))
	if v == w {
		goto c
	}
	goto k
g:
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(i+B)+16)) = uint8(C)
	b = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(D) <= uint32(d) {
		goto l
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if E&64 != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if F != 1 {
		goto d
	}
	e = Fn9490(m, b, 1, d, 24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = H & -513
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	g = e
	goto b
l:
	g = b
	goto b
d:
	f = Fn9485(m, d&-8+24)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(l) {
		goto m
	}
	n = l
n:
	o = n + 1
	if o != 0 {
		goto o
	}
p:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if J&64 == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	g = f
	goto b
m:
	n = d
	goto n
o:
	p = 16
	base.MemoryCopy(m, f+p, b+p, o)
	goto p
q:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = K - 1
	goto r
h:
	q = 6
	goto i
}
func Fn6289(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, c, s, t, u, h, j, v, w, k, x, y, z, i, A, B int32
	var b, d, C, D, E, e, F, G, f, H, l, n, o, p, I, J int32
	var K, g, L, q int32
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(u-16)))
	if h == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Fn6231(m, c+8, y, h, 9355702)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, _consts[32]))
	g = K
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if L&64 != 0 {
		goto h
	}
	q = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
c:
	m.G0 = c + 16
	return
e:
	Fn9523(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto c
	}
a:
	return
f:
	j = *(*int32)(unsafe.Add(a, _consts[37]))
	if j != 0 {
		goto j
	}
k:
	k = 0
	Fn11869(m, k, 8491073, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
j:
	v = *(*int32)(unsafe.Add(a, uint32(j)+16))
	w = *(*int32)(unsafe.Add(a, _consts[38]))
	if v == w {
		goto c
	}
	goto k
g:
	A = *(*int32)(unsafe.Add(a, uint32(i)+12))
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(i+A)+16)) = uint8(B)
	b = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(C) <= uint32(d) {
		goto l
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if D&64 != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if E != 1 {
		goto d
	}
	e = Fn9490(m, b, 1, d, 24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G & -513
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	g = e
	goto b
l:
	g = b
	goto b
d:
	f = Fn9485(m, d&-8+24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(l) {
		goto m
	}
	n = l
n:
	o = n + 1
	if o != 0 {
		goto o
	}
p:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if I&64 == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	g = f
	goto b
m:
	n = d
	goto n
o:
	p = 16
	base.MemoryCopy(m, f+p, b+p, o)
	goto p
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J - 1
	goto r
h:
	q = 6
	goto i
}
func Fn6295(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, u, b, c, h, i, v, w, x, y, j, z, A, k, B, C int32
	var D, l, n, d, o, E, F, G, H, I, J, K, p, L, N, q int32
	var r, e, s, t, O, f, P, Q int32
	var R int64
	_ = C
	g = 0
	u = m.G0
	b = u - 192
	m.G0 = b
	c = g
	h = -1
	i = g
d:
	if h != 1 {
		goto e
	}
	d = c
	o = i
f:
	if o == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = 1
	*(*int32)(unsafe.Add(a, _consts[41])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	Fn11853(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 192
	return
a:
	N = int32(m.ExcTag)
	R = int64(m.ExcVals[0])
	m.ExcPending = 0
	if N == 0 {
		goto h
	}
	m.ExcPending = 1
i:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 180
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 184
	w = Fn9560(m, v, 9039558, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[40]))
	if y != 2 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, _consts[42]))
	if A == 0 {
		goto k
	}
	C = 25636280
	D = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = b + 16
	l = b + 16
	n = b + 12
	if n == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	d = D
	o = 0
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	j = 0
	Fn11869(m, j, 8775793, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	k = 0
	Fn11869(m, k, 8604325, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
l:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	E = *(*int32)(unsafe.Add(a, uint32(b)+184))
	F = *(*int32)(unsafe.Add(a, uint32(b)+180))
	G = *(*int32)(unsafe.Add(a, _consts[42]))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, 25549620, E, F)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = d
	if I != 0 {
		goto m
	}
	K = 1
	*(*uint8)(unsafe.Add(a, _consts[43])) = uint8(K)
	p = 3
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	goto b
m:
	p = 2
	goto n
h:
	q = int32(R)
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(q+4)))
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	s = b + 12
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if t == 0 {
		goto c
	}
	if s == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if O == s {
		goto o
	}
	f = 0
p:
	if f != 0 {
		goto q
	}
	Fn12098(m, e, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	f = t
	goto p
q:
	P = *(*int32)(unsafe.Add(a, uint32(b)+188))
	c = P
	h = f
	i = r
	goto d
}
func Fn6377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, b, C, p, D, E, F, f, q, r, s, G, j, k, t, u int32
	var H, g, h, v, w, x, I, J, K, y, L, z, N, O, P, i int32
	var l, n, c, Q, d, e, R, A, S, T, U, V, o int32
	_ = U
	B = m.G0
	b = B - 16
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if C == 0 {
		goto e
	}
	f = l1 + 16
f:
	q = 384
	r = 59
	s = Fn27947(m, f, r)
	a = m.M
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if G == r {
		goto g
	}
	j = 0
h:
	if j == 0 {
		goto i
	}
	k = j + 1
	t = 59
	u = Fn27947(m, k, t)
	a = m.M
	H = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if H == t {
		goto j
	}
	g = 0
k:
	if g != 0 {
		goto l
	}
	h = k
	v = b + 4
m:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
	w = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = w
	x = Fn27940(m, f, w, 10)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[44]))
	if J == 68 {
		goto n
	}
	if g == 0 {
		i = h
		l = q
		n = x
		goto b
	}
	y = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = y
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = Fn27940(m, L, y, 8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[44]))
	if base.B2i32(O != 68)&base.B2i32(uint32(z) < 4096) != 0 {
		i = h
		l = z
		n = x
		goto b
	}
	Fn11863(m, 2, 8890783, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
o:
	o = -1
c:
	m.G0 = b + 16
	return o
e:
	p = Fn9045(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn8907(m, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		f = p
		goto f
	}
	o = -1
	goto c
a:
	return 0
b:
	c = Fn9493(m, 1, 24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = -1
	d = Fn27955(m, i)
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
	A = e + 16
	if d != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(d+A))) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if T != 0 {
		goto r
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	o = 0
	goto c
g:
	j = s
	goto h
i:
	i = f
	l = q
	n = 0
	goto b
j:
	g = u
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	h = g + 1
	v = b + 8
	goto m
n:
	Fn11863(m, 2, 8890731, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto o
p:
	base.MemoryCopy(m, A, i, d)
	goto q
r:
	U = Fn6378(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, b, e, j, k, f, l, n, g, h, o, c, p, q, r, s int32
	var t, u, v, d, w, x, y, z, A, B, C, D, E, F, G, H int32
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	e = 6
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if j&64 != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
	f = 262
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if l&64 != 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = n + 1
	g = 262
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	h = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	o = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if o != 0 {
		goto i
	}
	if h&1 != 0 {
		goto j
	}
	x = 1
	*(*uint8)(unsafe.Add(a, _consts[45])) = uint8(x)
	y = Fn10029(m, 0, 25549736, b, 2, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto k
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if B != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
c:
	C = 0
	*(*uint8)(unsafe.Add(a, _consts[45])) = uint8(C)
b:
	Fn11796(m, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn11796(m, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn6390(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.G0 = b + 48
	return F
e:
	f = e
	goto f
g:
	g = e
	goto h
i:
	if h&1 != 0 {
		goto l
	}
	q = 1
	*(*uint8)(unsafe.Add(a, _consts[45])) = uint8(q)
	r = Fn10029(m, 0, 25549816, b, 2, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto m
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if u != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
d:
	v = 0
	*(*uint8)(unsafe.Add(a, _consts[45])) = uint8(v)
	goto b
l:
	c = 0
	*(*uint8)(unsafe.Add(a, _consts[45])) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Fn8924(m, c, 2, 8602861, c)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto b
	}
a:
	return 0
m:
	Fn11796(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto d
j:
	d = 0
	*(*uint8)(unsafe.Add(a, _consts[45])) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	Fn8924(m, d, 2, 8602861, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
k:
	Fn11796(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto c
}
func Fn6508(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var av, b, aw, ax, ay, az, aA, z, aB, aC, aD, aE, aF, aG, aH, aI int32
	var i, aJ, T, U, k, d, aK, c, V, aL, W, aM, X, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, A, B, n, o, p, q, Y, C, Z int32
	var aa, ab, ac, D, ad, ae, af, ag, e, r, f, E, g, ah, s, F int32
	var ai, h, G, t, H, u, I, J, aj, ak, K, al, L, N, v, O int32
	var am, an, P, w, x, ao, ap, Q, R, S, aq, ar, as, at, aX, aY int32
	var aZ, l, j, a0, y, a1, a2, a3, au, a4, a5, a6, a7, a8, a9 int32
	var ba int64
	_ = a6
	av = m.G0
	b = av - 48
	m.G0 = b
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 36
	ax = Fn9560(m, aw, 8509582, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == -1 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if z <= 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aD != 24 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aG != 32 {
		goto f
	}
	i = Fn9485(m, z&2147483640+24)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	T = 16
	U = i + T
	ba = int64(*(*int32)(unsafe.Add(a, uint32(b)+36)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aK = m.G0
	c = aK - 32
	m.G0 = c
	V = 12
	aL = *(*int32)(unsafe.Add(a, uint32(k+V)))
	W = 8
	aM = *(*int32)(unsafe.Add(a, uint32(k+W)))
	X = 4
	aN = *(*int32)(unsafe.Add(a, uint32(k+X)))
	aO = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aP = *(*int32)(unsafe.Add(a, uint32(d+24)))
	aQ = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aR = *(*int32)(unsafe.Add(a, uint32(d+T)))
	aS = *(*int32)(unsafe.Add(a, uint32(d+V)))
	aT = *(*int32)(unsafe.Add(a, uint32(d+W)))
	aU = *(*int32)(unsafe.Add(a, uint32(d+X)))
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	A = aV
	B = aW
	n = 1797285236
	o = 2036477234
	p = 857760878
	q = 1634760805
	Y = aN
	C = aR
	Z = aM
	aa = aS
	ab = aT
	ac = aU
	D = aQ
	ad = aL
	ae = aP
	af = aO
	ag = 22
g:
	e = 7
	r = base.I32_rotl(q+D, e) ^ aa
	f = 9
	E = base.I32_rotl(r+q, f) ^ Z
	g = 13
	ah = base.I32_rotl(E+r, g) ^ D
	s = base.I32_rotl(n+C, e) ^ ab
	F = base.I32_rotl(s+n, f) ^ Y
	ai = base.I32_rotl(F+s, g) ^ C
	h = 18
	G = base.I32_rotl(ai+F, h) ^ n
	t = af ^ base.I32_rotl(A+o, e)
	H = ah ^ base.I32_rotl(G+t, e)
	u = ad ^ base.I32_rotl(B+p, e)
	I = ae ^ base.I32_rotl(u+p, f)
	J = base.I32_rotl(H+G, f) ^ I
	aj = base.I32_rotl(J+H, g) ^ t
	ak = base.I32_rotl(aj+J, h) ^ G
	K = base.I32_rotl(o+t, f) ^ ac
	al = base.I32_rotl(t+K, g) ^ A
	L = base.I32_rotl(al+K, h) ^ o
	N = base.I32_rotl(L+u, e) ^ ai
	v = base.I32_rotl(N+L, f) ^ E
	O = base.I32_rotl(v+N, g) ^ u
	am = base.I32_rotl(O+v, h) ^ L
	an = base.I32_rotl(u+I, g) ^ B
	P = base.I32_rotl(I+an, h) ^ p
	w = base.I32_rotl(P+r, e) ^ al
	x = base.I32_rotl(w+P, f) ^ F
	ao = base.I32_rotl(x+w, g) ^ r
	ap = base.I32_rotl(ao+x, h) ^ P
	Q = base.I32_rotl(E+ah, h) ^ q
	R = base.I32_rotl(Q+s, e) ^ an
	S = base.I32_rotl(R+Q, f) ^ K
	aq = base.I32_rotl(S+R, g) ^ s
	ar = base.I32_rotl(aq+S, h) ^ Q
	as = 2
	at = ag - as
	if uint32(as) < uint32(at) {
		A = w
		B = R
		n = ak
		o = am
		p = ap
		q = ar
		Y = x
		C = N
		Z = v
		aa = ao
		ab = aq
		ac = S
		D = H
		ad = O
		ae = J
		af = aj
		ag = at
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	*(*int32)(unsafe.Add(a, uint32(c+28))) = O
	*(*int32)(unsafe.Add(a, uint32(c+24))) = v
	*(*int32)(unsafe.Add(a, uint32(c+20))) = x
	*(*int32)(unsafe.Add(a, uint32(c+16))) = w
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ak
	*(*int32)(unsafe.Add(a, uint32(c+8))) = am
	*(*int32)(unsafe.Add(a, uint32(c+4))) = ap
	aX = Fn27459(m, U, ba, k+16, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = m.G0
	l = aZ - 16
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	j = 0
h:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(a0+j))) = uint8(y)
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(a1+j+1))) = uint8(y)
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(a2+j+2))) = uint8(y)
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(a3+j+3))) = uint8(y)
	au = j + 4
	if 32 != au {
		j = au
		goto h
	}
	m.G0 = c + 32
	if aX != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(U+a8))) = uint8(a9)
b:
	m.G0 = b + 48
	return
a:
	return
c:
	az = *(*int32)(unsafe.Add(a, _consts[37]))
	Fn6476(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
d:
	aB = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn9536(m, aB, 1, 9211844, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
e:
	aE = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn9536(m, aE, 2, 8748924, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
f:
	aH = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn9536(m, aH, 3, 8746697, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
i:
	Fn9438(m, i)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[47]))
	a6 = Fn9980(m, a5, 8590594, 0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6541(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, F, az, aA int32
	var aB, aC, aD, aE, G, aF, aG, H, w, f, aH, I, J, o, x, K int32
	var g, y, L, aI, aJ, N, aK, O, aL, h, d, aM, p, aN, aO, aP int32
	var P, Q, z, i, aQ, R, S, q, A, T, j, B, U, aR, aS, V int32
	var aT, W, X, aU, C, k, aV, Y, Z, r, D, aa, l, E, ab, aW int32
	var aX, ac, aY, ad, aZ, a0, a1, n, e, a2, s, a3, a4, a5, ae, a6 int32
	var a7, a8, a9 int32
	var t, af, ag, ba, ah, u, ai, aj, bb, ak, v, al, am, bc, an int64
	_, _, _ = aD, aF, aZ
	c = m.G0
	b = (c - 576) & -64
	m.G0 = b
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 152
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 156
	ap = Fn9560(m, ao, 8514385, b+48)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == -1 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if at != 64 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw != 32 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+156))
	az = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aA = Fn27442(m, b+160, F, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto e
	}
	G = 0
	aF = Fn27351(m, b+192, G, G, 64)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	H = b + 192
	w = b + 288
	f = b + 544
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	I = H - -64
	J = b + 264
	o = b + 160
	t = 32
	x = aH
f:
	K = w + x
	g = 256 - x
	af = base.I64_extend_i32_u(g)
	if uint64(t) <= uint64(af) {
		goto g
	}
	if g != 0 {
		goto h
	}
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ + g
	ag = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(I))) = ag + 128
	ba = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(J))) = ba + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(ag)))
	Fn27348(m, H, w)
	a = m.M
	N = 128
	base.MemoryCopy(m, w, b+416, N)
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	O = aK - N
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	ah = t - af
	if ah != 0 {
		o = o + g
		t = ah
		x = O
		goto f
	}
j:
	aL = m.G0
	h = aL - 16
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b + 160
	d = 0
k:
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(aM+d))) = uint8(p)
	aN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(aN+d+1))) = uint8(p)
	aO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(aO+d+2))) = uint8(p)
	aP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(aP+d+3))) = uint8(p)
	P = d + 4
	if 32 != P {
		d = P
		goto k
	}
	Q = b + 192
	z = b + 288
	i = b + 544
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	R = Q - -64
	S = b + 264
	q = F + 32
	u = 32
	A = aQ
l:
	T = z + A
	j = 256 - A
	ai = base.I64_extend_i32_u(j)
	if uint64(u) <= uint64(ai) {
		goto m
	}
	if j != 0 {
		goto n
	}
o:
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aS + j
	aj = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(R))) = aj + 128
	bb = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(S))) = bb + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(aj)))
	Fn27348(m, Q, z)
	a = m.M
	V = 128
	base.MemoryCopy(m, z, b+416, V)
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	W = aT - V
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	ak = u - ai
	if ak != 0 {
		q = q + j
		u = ak
		A = W
		goto l
	}
p:
	X = b + 192
	aU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	C = b + 288
	k = b + 544
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	Y = X - -64
	Z = b + 264
	r = aU
	v = 32
	D = aV
q:
	aa = C + D
	l = 256 - D
	al = base.I64_extend_i32_u(l)
	if uint64(v) <= uint64(al) {
		goto r
	}
	if l != 0 {
		goto s
	}
t:
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aX + l
	am = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = am + 128
	bc = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = bc + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(am)))
	Fn27348(m, X, C)
	a = m.M
	ac = 128
	base.MemoryCopy(m, C, b+416, ac)
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	ad = aY - ac
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	an = v - al
	if an != 0 {
		r = r + l
		v = an
		D = ad
		goto q
	}
u:
	aZ = Fn27353(m, b+192, b+80, 64)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = m.G0
	n = a1 - 16
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b + 192
	e = 0
v:
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(a2+e))) = uint8(s)
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(a3+e+1))) = uint8(s)
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(a4+e+2))) = uint8(s)
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(a5+e+3))) = uint8(s)
	ae = e + 4
	if 384 != ae {
		e = ae
		goto v
	}
	a6 = Fn11253(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a6
	Fn9593(m, l1, b+80, 32)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn9593(m, l1, b+112, 32)
	a = m.M
	a9 = m.ExcPending
	if a9 == 0 {
		m.G0 = c
		return
	}
a:
	return
b:
	ar = *(*int32)(unsafe.Add(a, _consts[37]))
	Fn6476(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.G0 = c
	return
c:
	au = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn9536(m, au, 1, 8748215, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.G0 = c
	return
d:
	ax = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn9536(m, ax, 2, 8747662, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.G0 = c
	return
e:
	aC = *(*int32)(unsafe.Add(a, _consts[47]))
	aD = Fn9980(m, aC, 8590594, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.G0 = c
	return
g:
	y = base.I32_wrap_i64(t)
	if y != 0 {
		goto w
	}
x:
	L = b + 544
	aI = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aI + y
	goto j
w:
	base.MemoryCopy(m, K, o, y)
	goto x
h:
	base.MemoryCopy(m, K, o, g)
	goto i
m:
	B = base.I32_wrap_i64(u)
	if B != 0 {
		goto y
	}
z:
	U = b + 544
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aR + B
	goto p
y:
	base.MemoryCopy(m, T, q, B)
	goto z
n:
	base.MemoryCopy(m, T, q, j)
	goto o
r:
	E = base.I32_wrap_i64(v)
	if E != 0 {
		goto A
	}
B:
	ab = b + 544
	aW = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aW + E
	goto u
A:
	base.MemoryCopy(m, aa, r, E)
	goto B
s:
	base.MemoryCopy(m, aa, r, l)
	goto t
}
func Fn6542(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, F, az, aA int32
	var aB, aC, aD, aE, G, aF, aG, H, w, f, aH, I, J, o, x, K int32
	var g, y, L, aI, aJ, N, aK, O, aL, h, d, aM, p, aN, aO, aP int32
	var P, Q, aQ, z, i, aR, R, S, q, A, T, j, B, U, aS, aT int32
	var V, aU, W, X, C, k, aV, Y, Z, r, D, aa, l, E, ab, aW int32
	var aX, ac, aY, ad, aZ, a0, a1, n, e, a2, s, a3, a4, a5, ae, a6 int32
	var a7, a8, a9 int32
	var t, af, ag, ba, ah, u, ai, aj, bb, ak, v, al, am, bc, an int64
	_, _, _ = aD, aF, aZ
	c = m.G0
	b = (c - 576) & -64
	m.G0 = b
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 152
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 156
	ap = Fn9560(m, ao, 8514385, b+48)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == -1 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if at != 64 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw != 32 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+156))
	az = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aA = Fn27442(m, b+160, F, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto e
	}
	G = 0
	aF = Fn27351(m, b+192, G, G, 64)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	H = b + 192
	w = b + 288
	f = b + 544
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	I = H - -64
	J = b + 264
	o = b + 160
	t = 32
	x = aH
f:
	K = w + x
	g = 256 - x
	af = base.I64_extend_i32_u(g)
	if uint64(t) <= uint64(af) {
		goto g
	}
	if g != 0 {
		goto h
	}
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ + g
	ag = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(I))) = ag + 128
	ba = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(J))) = ba + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(ag)))
	Fn27348(m, H, w)
	a = m.M
	N = 128
	base.MemoryCopy(m, w, b+416, N)
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	O = aK - N
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	ah = t - af
	if ah != 0 {
		o = o + g
		t = ah
		x = O
		goto f
	}
j:
	aL = m.G0
	h = aL - 16
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b + 160
	d = 0
k:
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(aM+d))) = uint8(p)
	aN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(aN+d+1))) = uint8(p)
	aO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(aO+d+2))) = uint8(p)
	aP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(aP+d+3))) = uint8(p)
	P = d + 4
	if 32 != P {
		d = P
		goto k
	}
	Q = b + 192
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	z = b + 288
	i = b + 544
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	R = Q - -64
	S = b + 264
	q = aQ
	u = 32
	A = aR
l:
	T = z + A
	j = 256 - A
	ai = base.I64_extend_i32_u(j)
	if uint64(u) <= uint64(ai) {
		goto m
	}
	if j != 0 {
		goto n
	}
o:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aT + j
	aj = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(R))) = aj + 128
	bb = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(S))) = bb + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(aj)))
	Fn27348(m, Q, z)
	a = m.M
	V = 128
	base.MemoryCopy(m, z, b+416, V)
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	W = aU - V
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	ak = u - ai
	if ak != 0 {
		q = q + j
		u = ak
		A = W
		goto l
	}
p:
	X = b + 192
	C = b + 288
	k = b + 544
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	Y = X - -64
	Z = b + 264
	r = F + 32
	v = 32
	D = aV
q:
	aa = C + D
	l = 256 - D
	al = base.I64_extend_i32_u(l)
	if uint64(v) <= uint64(al) {
		goto r
	}
	if l != 0 {
		goto s
	}
t:
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aX + l
	am = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = am + 128
	bc = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = bc + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(am)))
	Fn27348(m, X, C)
	a = m.M
	ac = 128
	base.MemoryCopy(m, C, b+416, ac)
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	ad = aY - ac
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	an = v - al
	if an != 0 {
		r = r + l
		v = an
		D = ad
		goto q
	}
u:
	aZ = Fn27353(m, b+192, b+80, 64)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = m.G0
	n = a1 - 16
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b + 192
	e = 0
v:
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(a2+e))) = uint8(s)
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(a3+e+1))) = uint8(s)
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(a4+e+2))) = uint8(s)
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(a5+e+3))) = uint8(s)
	ae = e + 4
	if 384 != ae {
		e = ae
		goto v
	}
	a6 = Fn11253(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a6
	Fn9593(m, l1, b+112, 32)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn9593(m, l1, b+80, 32)
	a = m.M
	a9 = m.ExcPending
	if a9 == 0 {
		m.G0 = c
		return
	}
a:
	return
b:
	ar = *(*int32)(unsafe.Add(a, _consts[37]))
	Fn6476(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.G0 = c
	return
c:
	au = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn9536(m, au, 1, 8748215, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.G0 = c
	return
d:
	ax = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn9536(m, ax, 2, 8747662, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.G0 = c
	return
e:
	aC = *(*int32)(unsafe.Add(a, _consts[47]))
	aD = Fn9980(m, aC, 8590594, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.G0 = c
	return
g:
	y = base.I32_wrap_i64(t)
	if y != 0 {
		goto w
	}
x:
	L = b + 544
	aI = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aI + y
	goto j
w:
	base.MemoryCopy(m, K, o, y)
	goto x
h:
	base.MemoryCopy(m, K, o, g)
	goto i
m:
	B = base.I32_wrap_i64(u)
	if B != 0 {
		goto y
	}
z:
	U = b + 544
	aS = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aS + B
	goto p
y:
	base.MemoryCopy(m, T, q, B)
	goto z
n:
	base.MemoryCopy(m, T, q, j)
	goto o
r:
	E = base.I32_wrap_i64(v)
	if E != 0 {
		goto A
	}
B:
	ab = b + 544
	aW = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aW + E
	goto u
A:
	base.MemoryCopy(m, aa, r, E)
	goto B
s:
	base.MemoryCopy(m, aa, r, l)
	goto t
}
func Fn6705(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, o, p, q, r, s, t, g, u, v, w, f, x, h, y int32
	var i, z, A, j, d, B, C, D, k, E, F, e, l, G, n, H int32
	var I int32
	var J, K int64
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1 & 8190
	if l1&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1 | 16
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -4
	s = Fn9560(m, r, 9066092, c+-48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = s
f:
	if g == -1 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if v == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(f-4160)))
	if x != 0 {
		goto h
	}
	i = f - 4168
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(f-4144))) = z
	A = *(*int32)(unsafe.Add(a, _consts[48]))
	j = c + -16
	if j != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[49])) = A
	*(*int32)(unsafe.Add(a, _consts[50])) = 1
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if l1&2 == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 7 <= uint32(B) {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	k = Fn11845(m, 0, 9030768, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	Fn6706(m, i, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if l&64 != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	n = G - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto b
	}
	if l&128 != 0 {
		goto m
	}
	Fn9438(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	K = *(*int64)(unsafe.Add(a, uint32(c+-16)))
	*(*int64)(unsafe.Add(a, _consts[49])) = base.I64_rotl(K, int64(32))
c:
	m.G0 = b - -64
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -4
	p = Fn9560(m, o, 8701671, c+-32)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		g = p
		goto f
	}
a:
	return
g:
	Fn9538(m, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
h:
	h = 0
	Fn11869(m, h, 8894019, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
i:
	J = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_rotl(J, int64(32))
	goto j
d:
	Fn6706(m, i, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
k:
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = *(*int32)(unsafe.Add(a, uint32(d+19)))
	if C^1651469415|(D^791624290) == 0 {
		goto d
	}
	goto l
m:
	Fn27978(m, e)
	a = m.M
	goto b
}
func Fn7147(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, b, r, g, s, c, h, t, u, K, i, L, N, d, v, j int32
	var w, x, O, k, y, l, z, n, e, A, B, P, o, Q, R, C int32
	var f, p, D, E, S, q, T, U, F, G, H, I int32
	J = m.G0
	b = J - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if r != 0 {
		k = r + 16
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if g < 0 {
			s = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(s)
			c = s - g
			h = b + 30
			for {
				t = 10
				u = base.I32_div_u_s(c, t)
				K = c - u*t | 48
				*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(K)
				i = h - 1
				if 9 < uint32(c) {
					c = u
					h = i
					continue
				}
				break
				break
			}
			L = 45
			*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(L)
			k = i
		} else {
			N = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(N)
			d = g
			v = b + 31
			for {
				j = v - 1
				w = 10
				x = base.I32_div_u_s(d, w)
				O = d - x*w | 48
				*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(O)
				if 9 < uint32(d) {
					d = x
					v = j
					continue
				}
				break
				break
			}
			k = j
		}
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if y != 0 {
		q = y + 16
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if l < 0 {
			z = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(z)
			n = b + 18
			e = z - l
			for {
				A = 10
				B = base.I32_div_u_s(e, A)
				P = e - B*A | 48
				*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(P)
				o = n - 1
				if 9 < uint32(e) {
					n = o
					e = B
					continue
				}
				break
				break
			}
			Q = 45
			*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(Q)
			q = o
		} else {
			R = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(R)
			C = b + 19
			f = l
			for {
				p = C - 1
				D = 10
				E = base.I32_div_u_s(f, D)
				S = f - E*D | 48
				*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(S)
				if 9 < uint32(f) {
					C = p
					f = E
					continue
				}
				break
				break
			}
			q = p
		}
	}
	T = *(*int32)(unsafe.Add(a, _consts[51]))
	if T == 0 {
		*(*int32)(unsafe.Add(a, _consts[51])) = 25709480
	} else {
	}
	U = Fn27948(m, k, q)
	a = m.M
	m.G0 = b + 32
	F = 0 - U
	if F != 0 {
		I = F
	} else {
		G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		I = base.B2i32(uint32(H) < uint32(G)) - base.B2i32(uint32(G) < uint32(H))
	}
	return I
}
func Fn7307(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, f, p, q, r, s, t, u, c, g, v, w int32
	var h, x, y, z, A, B, d, C, D, i, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, j, R, e, S, T, U, V, W, X int32
	_, _, _, _, _ = t, A, H, O, W
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[52]))
	if o == 0 {
		goto b
	}
	f = Fn11253(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	q = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	r = *(*int32)(unsafe.Add(a, _consts[54]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	t = Fn11284(m, f, s, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	g = 6
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if v&64 != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
	h = 262
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, _consts[54]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+112))
	A = Fn11284(m, x, z, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if C&64 != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
	i = 262
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, _consts[54]))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = Fn11284(m, E, G, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	J = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, _consts[54]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	O = Fn11284(m, K, N, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if Q == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	R = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	e = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if j&65280 != 0 {
		goto h
	}
i:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, _consts[54]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+124))
	W = Fn11284(m, T, V, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	Fn9523(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	return
d:
	h = g
	goto e
f:
	i = g
	goto g
h:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = S + 1
	goto i
}
func Fn7373(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, g, h, i, B, j, k, l, C, e, D, E, F, G, n int32
	var o, p, q, r, s, t, u, H, v, w, I, x, J, K, f, L int32
	var N, O, P, c, d, Q, y, R, z int32
	A = m.G0
	b = A - 4112
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(g) {
		goto f
	}
	if g == 0 {
		goto b
	}
	k = l0 + 48
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if l != 9 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, _consts[60]))
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if C == D {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[61]))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if E == F {
		goto d
	}
	Fn9532(m, 1, 8868169, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
h:
	n = 1
	o = *(*int32)(unsafe.Add(a, _consts[37]))
	if o != 0 {
		goto i
	}
	p = 9
j:
	if o != 0 {
		goto k
	}
	q = 15
l:
	r = p
	s = n
	t = k
	u = q
m:
	Fn9525(m, r, s, 0, u, t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	m.G0 = b + 4112
	return
e:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+84)))
	if L&64 == 0 {
		goto n
	}
	O = Fn9263(m, f, b+15)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto o
	}
	z = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	goto c
b:
	w = 0
	Fn8924(m, w, 8192, 8934267, w)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[62]))
	if x == 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(x)+16))
	f = K
	goto e
d:
	v = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if v != 0 {
		f = v
		goto e
	}
	goto b
f:
	h = 1
	i = 0
	Fn9524(m, i, h)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		j = 0
		r = h
		s = i
		t = j
		u = j
		goto m
	}
a:
	return
g:
	if l != 1 {
		goto h
	}
	goto b
i:
	p = n
	goto j
k:
	q = 0
	goto l
q:
	Fn11871(m, 8929876, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
n:
	Fn9532(m, 1, 8868024, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
o:
	c = Fn27955(m, b+15)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	y = d + 16
	if c != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(c+y))) = uint8(R)
	z = 262
	goto p
r:
	base.MemoryCopy(m, y, b+15, c)
	goto s
}
func Fn7634(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, p, q, I, J, r, s, t, u, K, j, v, L, N, c, k int32
	var w, O, x, e, b, P, y, Q, l, n, z, A, B, f, C, g int32
	var D, R, E, S, h, F, T, d, U, V, W, X, Y, Z, G, aa int32
	var o, ab, H, ac int32
	_ = Y
	i = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(p-3) <= 4294967293 {
		goto f
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 7 {
		goto g
	}
	r = 9
	s = l0 + 48
	t = 1
	u = 6
h:
	Fn9525(m, r, t, 0, u, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	v = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if v == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+8))
	N = *(*int32)(unsafe.Add(a, uint32(j)+16))
	c = N
	k = i
	w = v
i:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	switch O {
	case 0:
		h = k
		goto e
	default:
	case 8:
		goto j
	}
b:
	Fn9532(m, 1, 8527940, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return
f:
	q = 1
	Fn9524(m, q, 2)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		r = q
		s = i
		t = i
		u = 0
		goto h
	}
a:
	return
k:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = Fn7635(m, d-56, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if p == 1 {
		goto c
	}
	if U != 0 {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d-24))))
	if W == 0 {
		goto l
	}
	G = d - 40
	Fn11796(m, G)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(d-32))) = H
	*(*int32)(unsafe.Add(a, uint32(d-36))) = ab
	*(*int32)(unsafe.Add(a, uint32(G))) = o
	if H&65280 == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ac + 1
c:
	return
m:
	if h != 0 {
		goto k
	}
	goto b
e:
	F = w - 1
	if F != 0 {
		c = c + (L<<1&8 ^ 24)
		k = h
		w = F
		goto i
	}
	goto m
j:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(x)+16))
	b = *(*int32)(unsafe.Add(a, _consts[63]))
	if e != b {
		goto n
	}
	E = x
o:
	S = *(*int32)(unsafe.Add(a, uint32(E-8)))
	h = int32(int64(k) | int64(int32(1)<<(uint(S-1)%32)))
	goto e
n:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if P&1 != 0 {
		goto p
	}
	B = e
q:
	f = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = base.B2i32(f == b)
	if f == b {
		g = C
		goto d
	}
	if f != 0 {
		B = f
		goto q
	}
	g = C
d:
	D = g
r:
	if D == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	E = R
	goto o
p:
	y = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if y == 0 {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+288))
	l = Q
	n = y - 1
t:
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	A = base.B2i32(z == b)
	if z == b {
		g = A
		goto d
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto t
	}
	g = A
	goto d
s:
	D = 0
	goto r
l:
	X = *(*int32)(unsafe.Add(a, _consts[64]))
	Y = Fn9980(m, X, 8607596, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return
}
func Fn7753(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, x, b, k, y, i, z, A, l, n, B, o, c, p, q, C int32
	var r, D, E, F, j, s, G, d, e, f, g, H, I, t, J, K int32
	var u, L, N, O, v, P, Q, w, R int32
	h = 0
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k&-2 != 2 {
		goto g
	}
	i = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto h
	}
	l = 1
	n = Fn9542(m, i, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if n != 0 {
		o = n
		goto d
	}
	d = 4
	e = i
	f = l
	g = 9
c:
	Fn9525(m, g, f, 0, d, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = Fn7751(m, J, K, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if u == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = m.T0[O].(func(*base.Module, int32, int32) int32)(m, o, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if v == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	goto b
k:
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	t = I
	goto e
g:
	Fn9524(m, 2, 3)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		d = 0
		e = h
		f = h
		g = 1
		goto c
	}
a:
	return
d:
	c = l0 - -64
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if p != 6 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
m:
	j = 0
f:
	if k == 2 {
		t = 0
		goto e
	}
	s = l0 + 80
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if G == 7 {
		goto k
	}
	d = 6
	e = s
	f = 3
	g = 9
	goto c
h:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	o = A
	goto d
l:
	switch p - 1 {
	case 0:
		goto n
	default:
	case 3:
		goto o
	}
	r = 2
	D = Fn9555(m, c, b+12, b+8, r)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto m
	}
	d = 29
	e = c
	f = r
	g = 9
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	j = 1
	goto f
o:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	j = q
	goto f
i:
	Fn9533(m, 2, 8696525, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
j:
	Q = *(*int32)(unsafe.Add(a, _consts[37]))
	if Q != 0 {
		goto b
	}
	w = 0
	Fn11869(m, w, 8643796, w)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7762(m *base.Module, l0 int32) {
	a := m.M
	var i, z, c, b, o, A, e, p, j, q, f, B, C, r, D, k int32
	var s, t, E, F, G, H, I, u, g, J, l, K, L, d, v, n int32
	var w, x, N, O, P, Q, h, R, S, y, T, U int32
	i = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i < o {
		goto g
	}
h:
	E = *(*int32)(unsafe.Add(a, _consts[65]))
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if F == 1 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	u = Fn12045(m, I, c+12, base.B2i32(E == 0))
	a = m.M
	if u <= 0 {
		l = u
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g&127 != 0 {
		d = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(J)
	d = g
c:
	if d&127 != 0 {
		n = d
		goto d
	}
	v = int32(uint32(d)>>8) & 255
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	n = v
d:
	*(*int32)(unsafe.Add(a, _consts[66])) = n
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if x != 0 {
		goto k
	}
l:
	if w != 0 {
		goto m
	}
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9438(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if R&64 != 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	y = S - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		goto f
	}
	Fn9438(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
f:
	Fn9438(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.G0 = c + 16
	return
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = i
	p = o
	j = A
	q = i
n:
	f = *(*int32)(unsafe.Add(a, uint32(e+j)))
	if f != 0 {
		goto o
	}
	k = p
	s = j
p:
	t = q + 1
	if t < k {
		e = e + 4
		p = k
		j = s
		q = t
		goto n
	}
	goto h
o:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B - 1
	Fn11499(m, f)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(r+e))) = 0
		D = *(*int32)(unsafe.Add(a, uint32(b)+4))
		k = D
		s = r
		goto p
	}
a:
	return
q:
	if l <= 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = L
	goto c
b:
	if l == -1 {
		goto s
	}
t:
	goto q
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	l = H
	goto b
s:
	K = *(*int32)(unsafe.Add(a, _consts[44]))
	if K == 27 {
		goto i
	}
	goto t
r:
	n = -1
	goto d
k:
	Fn9438(m, x)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto l
m:
	Fn9438(m, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn7775(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, D, d, s, E, t, F, u, n, G, H, v, w, I, x, y int32
	var z, A, J, o, B, j, c, k, f, p, g, K, l, b, h, e int32
	var q, C, i, L, N, O int32
	r = 0
	D = m.G0
	d = D - 16
	m.G0 = d
	s = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != s {
		goto f
	}
	n = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 6 {
		goto g
	}
	v = 1
	w = Fn9542(m, n, v)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if w != 0 {
		o = w
		goto c
	}
	x = v
	y = n
	z = 9
	A = 4
h:
	Fn9525(m, z, x, 0, A, y)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
i:
	m.G0 = d + 16
	return
c:
	B = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if B == 0 {
		goto j
	}
	j = 16
	c = 0
	k = -1
	f = r
k:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j+o))))
	if uint32(p-97) < 26 {
		goto l
	}
	g = p
m:
	if 25 < uint32(g-65) {
		b = c
		h = k
		e = f
		goto a
	}
	if c == 0 {
		goto n
	}
	l = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[67]))))
	if k == l {
		b = c
		h = k
		e = f
		goto a
	}
	if l == 0 {
		goto o
	}
	*(*uint8)(unsafe.Add(a, uint32(d+8+c))) = uint8(l)
	b = c + 1
	h = l
	e = f
a:
	if uint32(j-15) < uint32(B) {
		goto p
	}
d:
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(e)
	if 3 < uint32(b) {
		goto e
	}
	q = b
q:
	C = 4 - q
	if C == 0 {
		goto e
	}
	base.MemoryFill(m, d+8+q, int32(48), C)
e:
	i = Fn9459(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = O
	goto i
f:
	t = 1
	Fn9524(m, t, t)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		u = 0
		x = u
		y = r
		z = s
		A = u
		goto h
	}
b:
	return
g:
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	o = H
	goto c
j:
	q = 0
	goto q
l:
	g = p & 95
	goto m
n:
	K = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[67]))))
	b = 1
	h = K
	e = g
	goto a
o:
	b = c
	h = 0
	e = f
	goto a
p:
	if uint32(b) < 4 {
		j = j + 1
		c = b
		k = h
		f = e
		goto k
	}
	goto d
	goto d
}
func Fn7865(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, aw, O, ax, u, ay, az, P, Q, aA, v, w, aB, aC, R, S int32
	var aD, T, U, V, W, X, Y, aE, q, Z, i, n, g, b, aF, aG int32
	var r, x, aa, ab, ac, aH, ad, aI, y, o, aJ, z, A, B, ae, af int32
	var ag, C, ah, D, ai, E, aK, c, aj, d, F, e, ak, al, am, j int32
	var G, s, aL, k, an, aM, aN, ao, aO, ap, H, I, J, K, aq, aP int32
	var L, ar, N, h, p, aQ, aR, as, at, aS, aT, au, l, f, av int32
	t = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aw != 2 {
		goto g
	}
	u = l0 + 48
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ay == 6 {
		goto h
	}
	P = 1
	Q = Fn9542(m, u, P)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	if Q == 0 {
		T = u
		U = P
		goto i
	}
	v = Q
j:
	w = l0 - -64
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aB == 6 {
		goto k
	}
	R = 2
	S = Fn9542(m, w, R)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	if S != 0 {
		q = S
		goto d
	}
	T = w
	U = R
i:
	V = T
	W = U
	X = 4
	Y = 9
l:
	Fn9525(m, Y, W, 0, X, V)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	return
d:
	Z = 16
	i = q + Z
	n = *(*int32)(unsafe.Add(a, uint32(v)+12))
	g = v + Z
	b = *(*int32)(unsafe.Add(a, uint32(q)+12))
	switch b {
	case 0:
		f = g
		goto a
	case 1:
		goto m
	default:
	}
	r = 0
	if uint32(n) < uint32(b) {
		f = r
		goto a
	}
	x = g + n
	if base.B2i32(1023 < uint32(n))&base.B2i32(9 <= uint32(b)) == 0 {
		goto n
	}
	E = 0
	aK = m.G0
	c = aK - 1024
	m.G0 = c
	aj = b - 1
	if uint32(x-g) <= uint32(aj) {
		goto o
	}
	d = b + 1
	F = -1024
p:
	e = c + F
	*(*int32)(unsafe.Add(a, uint32(e+1052))) = d
	*(*int32)(unsafe.Add(a, uint32(e+1048))) = d
	*(*int32)(unsafe.Add(a, uint32(e+1044))) = d
	*(*int32)(unsafe.Add(a, uint32(e+1040))) = d
	*(*int32)(unsafe.Add(a, uint32(e+1036))) = d
	*(*int32)(unsafe.Add(a, uint32(e+1032))) = d
	*(*int32)(unsafe.Add(a, uint32(e+1028))) = d
	*(*int32)(unsafe.Add(a, uint32(e+1024))) = d
	ak = F + 32
	if ak != 0 {
		F = ak
		goto p
	}
	al = 3
	am = b & al
	if uint32(al) <= uint32(aj) {
		goto q
	}
	I = E
r:
	J = b - I
	K = i + I
	aq = am
s:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*int32)(unsafe.Add(a, uint32(c+aP<<2))) = J
	L = 1
	ar = aq - L
	if ar != 0 {
		J = J - L
		K = K + L
		aq = ar
		goto s
	}
t:
	N = x - b
	if uint32(N) < uint32(g) {
		goto u
	}
	h = g
v:
	p = 0
w:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(i+p))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(h+p))))
	if aQ != aR {
		goto x
	}
	as = p + 1
	if b != as {
		p = as
		goto w
	}
	l = h
b:
	m.G0 = c + 1024
	f = l
a:
	if f != 0 {
		goto y
	}
	av = 2
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = av
	return
g:
	O = 2
	Fn9524(m, O, O)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		V = t
		W = t
		X = t
		Y = 1
		goto l
	}
c:
	return
h:
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	v = az
	goto j
k:
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	q = aC
	goto d
m:
	aF = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	aG = Fn27941(m, g, aF, n)
	a = m.M
	f = aG
	goto a
n:
	if n-b < 0 {
		f = r
		goto a
	}
	aa = b - 2
	ab = x - b
	ac = 1
	aH = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	ad = b - ac
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i+ad))))
	y = g
A:
	o = Fn27941(m, y, aH, ab+ac-y)
	a = m.M
	if o == 0 {
		f = r
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(o+ad))))
	if aI != aJ {
		goto e
	}
	z = 0
	if aa == z {
		D = z
		goto f
	}
	A = q + 17
	B = o + 1
	ae = aa
B:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if af == ag {
		goto C
	}
	D = af - ag
f:
	if D != 0 {
		goto e
	}
	f = o
	goto a
D:
	f = r
	goto a
e:
	ai = o + 1
	if uint32(ai) <= uint32(ab) {
		y = ai
		goto A
	}
	goto D
C:
	C = 1
	ah = ae - C
	if ah != 0 {
		A = A + C
		B = B + C
		ae = ah
		goto B
	}
	D = z
	goto f
o:
	l = E
	goto b
q:
	j = b
	G = E
E:
	s = i + G
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	k = 2
	*(*int32)(unsafe.Add(a, uint32(c+aL<<(uint(k)%32)))) = j
	an = 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(s+an))))
	*(*int32)(unsafe.Add(a, uint32(c+aM<<(uint(k)%32)))) = j - an
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(s+k))))
	*(*int32)(unsafe.Add(a, uint32(c+aN<<(uint(k)%32)))) = j - k
	ao = 3
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(s+ao))))
	*(*int32)(unsafe.Add(a, uint32(c+aO<<(uint(k)%32)))) = j - ao
	ap = 4
	H = G + ap
	if b&-4 != H {
		j = j - ap
		G = H
		goto E
	}
	if am == 0 {
		goto t
	}
	I = H
	goto r
u:
	l = 0
	goto b
F:
	l = at
	goto b
x:
	if b == p {
		goto G
	}
	at = 0
	if h == N {
		l = at
		goto b
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(h+b))))
	aT = *(*int32)(unsafe.Add(a, uint32(c+aS<<2)))
	au = h + aT
	if uint32(au) <= uint32(N) {
		h = au
		goto v
	}
	goto F
G:
	l = h
	goto b
y:
	av = 3
	goto z
}
func Fn7870(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, b, c, J, i, K, L, N, t, O, u, v, P, Q, d, e int32
	var f, R, j, S, T, U, w, V, x, W, X, k, g, y, h, z int32
	var l, n, o, A, B, C, p, D, q, E, F, r, G, H, Y, s int32
	var Z int32
	I = m.G0
	b = I - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if J == 6 {
		d = l1
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	if i&65280 != 0 {
		goto f
	}
	t = i
g:
	if t&255 == 6 {
		goto h
	}
	u = b + 16
	v = Fn9554(m, u, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if v != 0 {
		d = u
		e = v
		goto b
	}
	Fn9530(m, 1, 4, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	G = b + 16
	H = l2
i:
	Fn11796(m, G)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = H
j:
	if s == b {
		goto k
	}
d:
	m.G0 = b + 32
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if R == 6 {
		k = l2
		g = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	S = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if j&65280 != 0 {
		goto l
	}
	w = j
m:
	if w&255 == 6 {
		goto n
	}
	x = Fn9554(m, b, 2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if x != 0 {
		k = b
		g = x
		goto c
	}
	Fn9530(m, 2, 4, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = b
o:
	if d != b+16 {
		s = r
		goto j
	}
	G = d
	H = r
	goto i
f:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	t = N
	goto g
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = b + 16
	e = O
	goto b
a:
	return
c:
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(h) <= uint32(y) {
		goto p
	}
	F = 2
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	r = k
	goto o
l:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = T + 1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	w = U
	goto m
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	k = b
	g = V
	goto c
p:
	z = 16
	l = 0
	if h == l {
		q = l
		goto e
	}
	n = y + e - h + z
	o = g + z
	A = h
r:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if B == C {
		goto s
	}
	q = B - C
e:
	if q != 0 {
		goto t
	}
	E = 3
u:
	F = E
	goto q
s:
	p = 1
	D = A - p
	if D != 0 {
		n = n + p
		o = o + p
		A = D
		goto r
	}
	q = l
	goto e
t:
	E = 2
	goto u
k:
	Fn11796(m, s)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7899(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, B, ap, C, aq, ar, K, L, as, q, D, at, au, N, O, av int32
	var r, i, s, j, aw, ax, ay, P, Q, R, S, az, aA, k, t, l int32
	var u, f, E, F, v, T, U, V, n, w, W, x, y, G, H, z int32
	var g, X, aB, aC, Y, A, b, c, d, o, Z, aa, ab, aD, h, ac int32
	var ad, ae, af, ag, I, ah, ai, e, aE, p, aF, aG, aH, aI, aJ, aj int32
	var ak, al, am, an, ao, aK int32
	J = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B&-2 != 2 {
		goto j
	}
	C = l0 + 48
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aq == 6 {
		goto k
	}
	K = 1
	L = Fn9542(m, C, K)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if L == 0 {
		aj = C
		ak = K
		goto e
	}
	q = L
l:
	D = l0 - -64
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if at == 6 {
		goto m
	}
	N = 2
	O = Fn9542(m, D, N)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if O == 0 {
		aj = D
		ak = N
		goto e
	}
	r = O
n:
	i = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if i == 0-s {
		goto o
	}
	P = 16
	Q = q + P
	R = r + P
	S = 0
	az = m.G0
	m.G0 = az - 32
	aA = m.G0
	if aA < S {
		goto p
	}
	if i == 0 {
		goto q
	}
	k = Q
	t = i
	l = R
	u = s
	f = S
	E = Q + i
	F = R + s
r:
	if u == 0 {
		goto s
	}
	v = 0
	T = v
	U = v
	V = v
	n = k
	w = t
	W = v
t:
	x = T
	y = l
	G = U
	H = V
	z = W
u:
	if uint32(E) <= uint32(n) {
		b = x
		c = G
		d = H
		o = z
		goto f
	}
	g = 0
v:
	X = g + y
	if uint32(F) <= uint32(X) {
		A = g
		goto g
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g+n))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aB != aC {
		A = g
		goto g
	}
	Y = g + 1
	if w != Y {
		g = Y
		goto v
	}
	A = w
g:
	if uint32(A) <= uint32(x) {
		b = x
		c = G
		d = H
		o = z
		goto f
	}
	b = A
	c = n - k
	d = y - l
	o = z + 1
f:
	Z = y + 1
	if uint32(Z) < uint32(F) {
		x = b
		y = Z
		G = c
		H = d
		z = o
		goto u
	}
	aa = 1
	ab = n + aa
	if uint32(ab) < uint32(E) {
		T = b
		U = c
		V = d
		n = ab
		w = w - aa
		W = o
		goto t
	}
	if b != 0 {
		goto w
	}
	ai = f
x:
	e = ai
b:
	aE = m.G0
	m.G0 = aE + 32
	if uint32(B) < 3 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aF = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if aF != 0 {
		goto y
	}
	Fn11797(m, p+8)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 5
	*(*float64)(unsafe.Add(a, uint32(p)+8)) = base.F64_div(base.F64_mul(base.F64_convert_i32_u(e), float64(200)), base.F64_convert_i32_u(aI+aJ))
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	return
h:
	Fn9525(m, al, an, 0, ao, am)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	return
j:
	Fn9524(m, 2, 3)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		al = 1
		am = J
		an = J
		ao = 0
		goto h
	}
a:
	return
e:
	al = 9
	am = aj
	an = ak
	ao = 4
	goto h
k:
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	q = ar
	goto l
m:
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	r = au
	goto n
o:
	if uint32(B) < 3 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if aw != 0 {
		goto z
	}
	Fn11797(m, j+8)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 5
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	return
z:
	Fn9635(m, j, float64(0))
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto i
p:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	e = 0
	goto b
s:
	e = f
	goto b
w:
	if c == 0 {
		h = b
		goto d
	}
	if d == 0 {
		h = b
		goto d
	}
	if uint32(o) < 2 {
		h = b
		goto d
	}
	aD = Fn7900(m, k, c, l, d)
	a = m.M
	h = aD + b
d:
	ac = b + c
	if uint32(t) <= uint32(ac) {
		goto A
	}
	ad = b + d
	if uint32(u) <= uint32(ad) {
		goto B
	}
	ae = l + d + b
	af = u - ad
	ag = k + c + b
	I = t - ac
	ah = h + f
	if I != 0 {
		k = ag
		t = I
		l = ae
		u = af
		f = ah
		E = ag + I
		F = ae + af
		goto r
	}
	ai = ah
	goto x
A:
	e = h + f
	goto b
B:
	e = h + f
	goto b
y:
	Fn9635(m, p, base.F64_div(base.F64_mul(base.F64_convert_i32_u(e), float64(200)), base.F64_convert_i32_u(i+s)))
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	x := m.M
	var Z, aH, aI, g, y, h, z, i, P, Q, A, aa, ab, ac, p, B int32
	var ad, C, D, R, S, E, j, ae, aJ, aK, af, F, a, c, d, q int32
	var ag, ah, ai, aj, aL, aM, r, G, s, H, k, T, U, I, ak, al int32
	var am, t, J, an, K, L, V, W, N, l, ao, aN, aO, ap, O, b int32
	var e, f, u, aq, ar, as, aP, n, at, au, av, aw, ax, X, ay, az int32
	var v, aQ, o, aA, aB, aC, aD, aE, Y, aF, aG, w, aR int32
	Z = 0
	aH = m.G0
	m.G0 = aH - 32
	aI = m.G0
	if aI < Z {
		goto i
	}
	if l1 == 0 {
		goto j
	}
	g = l0
	y = l1
	h = l2
	z = l3
	i = Z
	P = l0 + l1
	Q = l2 + l3
k:
	if z == 0 {
		goto l
	}
	A = 0
	aa = A
	ab = A
	ac = A
	p = g
	B = y
	ad = A
m:
	C = aa
	D = h
	R = ab
	S = ac
	E = ad
n:
	if uint32(P) <= uint32(p) {
		a = C
		c = R
		d = S
		q = E
		goto e
	}
	j = 0
o:
	ae = j + D
	if uint32(Q) <= uint32(ae) {
		F = j
		goto f
	}
	aJ = int32(*(*uint8)(unsafe.Add(x, uint32(j+p))))
	aK = int32(*(*uint8)(unsafe.Add(x, uint32(ae))))
	if aJ != aK {
		F = j
		goto f
	}
	af = j + 1
	if B != af {
		j = af
		goto o
	}
	F = B
f:
	if uint32(F) <= uint32(C) {
		a = C
		c = R
		d = S
		q = E
		goto e
	}
	a = F
	c = p - g
	d = D - h
	q = E + 1
e:
	ag = D + 1
	if uint32(ag) < uint32(Q) {
		C = a
		D = ag
		R = c
		S = d
		E = q
		goto n
	}
	ah = 1
	ai = p + ah
	if uint32(ai) < uint32(P) {
		aa = a
		ab = c
		ac = d
		p = ai
		B = B - ah
		ad = q
		goto m
	}
	if a != 0 {
		goto p
	}
	aG = i
q:
	w = aG
a:
	aR = m.G0
	m.G0 = aR + 32
	return w
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	w = 0
	goto a
l:
	w = i
	goto a
p:
	if c == 0 {
		o = a
		goto c
	}
	if d == 0 {
		o = a
		goto c
	}
	if uint32(q) < 2 {
		o = a
		goto c
	}
	aj = 0
	aL = m.G0
	m.G0 = aL - 32
	aM = m.G0
	if aM < aj {
		goto r
	}
	if c == 0 {
		goto s
	}
	r = g
	G = c
	s = h
	H = d
	k = aj
	T = g + c
	U = h + d
t:
	if H == 0 {
		goto u
	}
	I = 0
	ak = I
	al = I
	am = I
	t = r
	J = G
	an = I
v:
	K = ak
	L = s
	V = al
	W = am
	N = an
w:
	if uint32(T) <= uint32(t) {
		b = K
		e = V
		f = W
		u = N
		goto g
	}
	l = 0
x:
	ao = l + L
	if uint32(U) <= uint32(ao) {
		O = l
		goto h
	}
	aN = int32(*(*uint8)(unsafe.Add(x, uint32(l+t))))
	aO = int32(*(*uint8)(unsafe.Add(x, uint32(ao))))
	if aN != aO {
		O = l
		goto h
	}
	ap = l + 1
	if J != ap {
		l = ap
		goto x
	}
	O = J
h:
	if uint32(O) <= uint32(K) {
		b = K
		e = V
		f = W
		u = N
		goto g
	}
	b = O
	e = t - r
	f = L - s
	u = N + 1
g:
	aq = L + 1
	if uint32(aq) < uint32(U) {
		K = b
		L = aq
		V = e
		W = f
		N = u
		goto w
	}
	ar = 1
	as = t + ar
	if uint32(as) < uint32(T) {
		ak = b
		al = e
		am = f
		t = as
		J = J - ar
		an = u
		goto v
	}
	if b != 0 {
		goto y
	}
	az = k
z:
	v = az
b:
	aQ = m.G0
	m.G0 = aQ + 32
	o = v + a
c:
	aA = a + c
	if uint32(y) <= uint32(aA) {
		goto A
	}
	aB = a + d
	if uint32(z) <= uint32(aB) {
		goto B
	}
	aC = h + d + a
	aD = z - aB
	aE = g + c + a
	Y = y - aA
	aF = o + i
	if Y != 0 {
		g = aE
		y = Y
		h = aC
		z = aD
		i = aF
		P = aE + Y
		Q = aC + aD
		goto k
	}
	aG = aF
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	v = 0
	goto b
u:
	v = k
	goto b
y:
	if e == 0 {
		n = b
		goto d
	}
	if f == 0 {
		n = b
		goto d
	}
	if uint32(u) < 2 {
		n = b
		goto d
	}
	aP = Fn7900(m, r, e, s, f)
	x = m.M
	n = aP + b
d:
	at = b + e
	if uint32(G) <= uint32(at) {
		goto C
	}
	au = b + f
	if uint32(H) <= uint32(au) {
		goto D
	}
	av = s + f + b
	aw = H - au
	ax = r + e + b
	X = G - at
	ay = n + k
	if X != 0 {
		r = ax
		G = X
		s = av
		H = aw
		k = ay
		T = ax + X
		U = av + aw
		goto t
	}
	az = ay
	goto z
C:
	v = n + k
	goto b
D:
	v = n + k
	goto b
A:
	w = o + i
	goto a
B:
	w = o + i
	goto a
}
func Fn8903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, w, b, k, l, x, n, y, h, o, z, A, p, d, i, B int32
	var q, c, C, D, E, F, G, H, I, J, K, L, N, O, P, Q int32
	var r, s, t, e, R, S, T, U, V, W, u, v, X, j, f int32
	_, _ = D, G
	g = 0
	w = m.G0
	b = w - 4112
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k == g {
		f = g
		goto c
	}
	l = Fn27955(m, l0)
	a = m.M
	if k == 47 {
		goto g
	}
	if l2 != 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, _consts[70]))
	h = *(*int32)(unsafe.Add(a, _consts[71]))
	if b == 0 {
		goto i
	}
	z = Fn27955(m, h)
	a = m.M
	if 4096 < uint32(z+1) {
		goto j
	}
	A = Fn27949(m, b, h)
	a = m.M
	p = A
k:
	d = p
d:
	if d != 0 {
		goto e
	}
	if l0 == y {
		goto e
	}
	i = Fn12033(m, l0, 67108864, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if i != -1 {
		goto l
	}
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(H)
b:
	J = Fn9494(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = J
	L = Fn27955(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = L
	N = Fn11805(m, b+4104, l0, l4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto m
	}
	if l1 != 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	T = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	U = Fn9495(m, S, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	u = W
	v = U
o:
	Fn9438(m, u)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	j = v
f:
	f = j
c:
	m.G0 = b + 4112
	return f
g:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(x)
	goto b
h:
	if 4095 < uint32(l3) {
		f = g
		goto c
	}
	n = l3 + 1
	if n == 0 {
		goto b
	}
	base.MemoryCopy(m, b, l2, n)
	goto b
e:
	if d != 0 {
		goto b
	}
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(I)
	goto b
i:
	o = Fn27951(m, h)
	a = m.M
	if o != 0 {
		p = o
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = 48
	d = 0
	goto d
j:
	*(*int32)(unsafe.Add(a, _consts[44])) = 68
	d = 0
	goto d
a:
	return 0
l:
	q = 4095
	if uint32(q) <= uint32(l) {
		goto p
	}
	c = l
q:
	if l1 != 0 {
		goto r
	}
	E = Fn9495(m, l0, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn12021(m, i)
	a = m.M
	j = E
	goto f
p:
	c = q
	goto q
r:
	if c != 0 {
		goto s
	}
t:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+c))) = uint8(C)
	D = Fn12021(m, i)
	a = m.M
	j = l1
	goto f
s:
	base.MemoryCopy(m, l1, l0, c)
	goto t
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	Fn9438(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = 0
	goto c
n:
	r = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	s = 4095
	t = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	if uint32(s) <= uint32(t) {
		goto u
	}
	e = t
v:
	if e != 0 {
		goto w
	}
x:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+e))) = uint8(R)
	u = r
	v = l1
	goto o
u:
	e = s
	goto v
w:
	base.MemoryCopy(m, l1, r, e)
	goto x
}
func Fn8986(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, q, b, r, f, s, t, g, u, v, d, h, w, x, y, i int32
	var j, z, A, B, C, D, E, F, G, H, I, k, J, K, l, L int32
	var n, N, O, o, P int32
	var c, p int64
	_, _, _, _ = t, x, G, I
	e = 0
	q = m.G0
	b = q - 48
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, _consts[72]))
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if r == e {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[73]))
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	if 2 <= f {
		goto h
	}
	t = 25633856
	g = *(*int32)(unsafe.Add(a, _consts[73]))
	if g <= 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, _consts[74]))
	v = *(*int32)(unsafe.Add(a, _consts[75]))
	d = u + v*(g-1)
j:
	if d == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if w&32 != 0 {
		goto e
	}
	x = Fn8988(m, h, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if z == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if A == 0 {
		goto c
	}
	Fn8980(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if C&2 != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	E = *(*int32)(unsafe.Add(a, uint32(b)+40))
	F = *(*int32)(unsafe.Add(a, _consts[77]))
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, D, E)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 25633888
	k = *(*int32)(unsafe.Add(a, _consts[76]))
	if k&1 != 0 {
		goto k
	}
	l = k
l:
	*(*int32)(unsafe.Add(a, _consts[76])) = l | 8
c:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if L&1 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if n == 0 {
		goto f
	}
	Fn9438(m, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
f:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if O&1 == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if o == 0 {
		goto g
	}
	Fn9438(m, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
g:
	m.G0 = b + 48
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	goto b
h:
	Fn11751(m, 0, 7146, b+12)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto b
	}
a:
	return
e:
	i = b + 16
	p = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = p
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	goto b
i:
	d = 0
	goto j
k:
	Fn9101(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[76]))
	l = K
	goto l
}
func Fn9115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, V, b, A, e, k, W, X, r, Y, f, s, l, n, B, C int32
	var D, h, o, E, F, G, Z, H, aa, t, u, I, ab, J, K, ac int32
	var p, ad, q, ae, L, N, af, i, ag, O, v, w, x, ah, j, ai int32
	var y, P, z, Q, R, c, d int32
	var S, T, aj, ak, U int64
	g = 0
	V = m.G0
	b = V - 65552
	m.G0 = b
	if l2 == g {
		goto i
	}
	A = g
	e = g
	k = l2
j:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if W != 2 {
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if X&1 == 0 {
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if S == -1 {
		goto k
	}
	T = 1000
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ak = base.I64_div_s(aj, T)
	r = base.I32_wrap_i64(S*T + ak)
c:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	s = b + 65544
	l = s
	n = 1
l:
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 0 <= B {
		goto m
	}
	if uint32(n) < uint32(f) {
		goto d
	}
n:
	ac = Fn12024(m, s, f, r)
	a = m.M
	p = ac
e:
	ad = int32(*(*int16)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))))
	if 0 < p {
		goto o
	}
	q = p
p:
	if q != -1 {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, _consts[44]))
	if ae == 27 {
		goto c
	}
q:
	if q == 0 {
		goto r
	}
	if 0 <= q {
		goto b
	}
	c = -1
	d = e
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	m.G0 = b + 65552
	return c
i:
	c = g
	d = g
	goto a
s:
	c = z
	d = y
	goto a
b:
	L = 65536
	if uint32(L) <= uint32(k) {
		goto t
	}
	N = k
f:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = Fn12017(m, af, b, N)
	a = m.M
	if i < 0 {
		goto u
	}
v:
	O = -1
	if i < 0 {
		c = O
		d = e
		goto a
	}
	if i == 0 {
		goto w
	}
	v = b
	w = e
	x = i
g:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn12018(m, ah, v, x)
	a = m.M
	if j < 0 {
		goto x
	}
y:
	if j <= 0 {
		c = O
		d = w
		goto a
	}
	y = j + w
	P = x - j
	if P != 0 {
		v = j + v
		w = y
		x = P
		goto g
	}
	z = 0
	if l2 != -1 {
		goto z
	}
	Q = z
A:
	R = k - Q
	if R != 0 {
		A = z
		e = y
		k = R
		goto j
	}
	goto s
k:
	r = -1
	goto c
d:
	l = l + 8
	n = n + 1
	goto l
h:
	if C == D {
		goto n
	}
	h = Fn27977(m, 8)
	a = m.M
	if h != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = 48
	p = -1
	goto e
m:
	C = Fn12031(m, B)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(f) <= uint32(n) {
		goto h
	}
	if C != D {
		goto h
	}
	goto d
B:
	o = 0
	E = f
C:
	F = o + h
	U = *(*int64)(unsafe.Add(a, uint32(s+o)))
	*(*int64)(unsafe.Add(a, uint32(F))) = U
	G = base.I32_wrap_i64(U)
	if 0 <= G {
		goto D
	}
E:
	H = E - 1
	if H != 0 {
		o = o + 8
		E = H
		goto C
	}
	aa = Fn12024(m, h, f, r)
	a = m.M
	t = h + 6
	u = b + 65550
	I = 1
F:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(ab)
	J = 8
	K = I - 1
	if K != 0 {
		t = t + J
		u = u + J
		I = K
		goto F
	}
	Fn27978(m, h)
	a = m.M
	p = aa
	goto e
D:
	Z = Fn12031(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F))) = Z
	goto E
o:
	q = ad
	goto p
r:
	c = A
	d = e
	goto a
t:
	N = L
	goto f
u:
	ag = *(*int32)(unsafe.Add(a, _consts[44]))
	if ag == 27 {
		goto f
	}
	goto v
w:
	c = 0
	d = e
	goto a
x:
	ai = *(*int32)(unsafe.Add(a, _consts[44]))
	if ai == 27 {
		goto g
	}
	goto y
z:
	Q = i
	goto A
}
func Fn9251(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, F, G, H, t, u, I, J, K, L, b, v, N, O, P int32
	var Q, l, R, e, n, S, w, x, y, o, T, z, A, h, i, p int32
	var q, U, V, W, X, j, Y, Z, B, r, aa, ab, s, k, ac, ad int32
	var d, f, C, D, E int32
	_, _, _ = U, W, aa
	g = m.G0
	c = g + -8192
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if t == 0 {
		goto b
	}
	u = 0
	I = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 9, u, u)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	L = m.G0
	b = L - 16
	m.G0 = b
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	N = Fn9238(m, l0, 9, 1, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto e
	}
	l = 0
f:
	m.G0 = b + 16
	if l == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
	e = 0
	n = R
g:
	S = *(*int32)(unsafe.Add(a, _consts[82]))
	if S != 0 {
		p = e
		q = n
		goto d
	}
	w = 2147483647
	x = n - e
	if uint32(w) <= uint32(x) {
		goto h
	}
	y = x
i:
	o = Fn8985(m, e+l, y)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	z = 0
	if z < o {
		goto j
	}
	A = z
k:
	h = A + e
	i = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
	if o <= 0 {
		p = h
		q = i
		goto d
	}
	if uint32(h) < uint32(i) {
		e = h
		n = i
		goto g
	}
	p = h
	q = i
d:
	U = Fn9248(m, l0, q, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn9238(m, l0, 9, 2, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	E = p
l:
	m.G0 = c - -8192
	return E
b:
	j = Fn9235(m, l0, c, 8192)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if j <= 0 {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, _consts[82]))
	if Z != 0 {
		goto n
	}
	B = 0
	r = j
o:
	aa = Fn8985(m, c, r)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	s = B + r
	k = Fn9235(m, l0, c, 8192)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if k <= 0 {
		d = s
		f = k
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, _consts[82]))
	if ad == 0 {
		B = s
		r = k
		goto o
	}
	d = s
	f = k
c:
	if d != 0 {
		goto p
	}
	C = f
q:
	if f < 0 {
		goto r
	}
	D = d
s:
	E = D
	goto l
a:
	return 0
e:
	if c != 0 {
		goto t
	}
u:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = Q
	goto f
t:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81]))) = P
	goto u
h:
	y = w
	goto i
j:
	A = o
	goto k
m:
	d = 0
	f = j
	goto c
n:
	d = 0
	f = j
	goto c
p:
	C = d
	goto q
r:
	D = C
	goto s
}
func Fn9733(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, K, d, v, w, L, x, y, N, e, z, O, f, g, h, i int32
	var P, Q, j, A, k, l, n, R, B, b, o, S, T, U, V, c int32
	var C, W, D, E, p, q, F, r, G, H, s, X, Y, I, Z, J int32
	var aa, ab, ac, ad, ae, af, ag, t int32
	u = 0
	K = m.G0
	d = K - 32
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(v-3) <= 4294967293 {
		goto h
	}
	x = l0 + 48
	y = 9
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N != 8 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	if v == 1 {
		j = 23159960
		goto d
	}
	z = l0 - -64
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if O == 7 {
		goto j
	}
	f = z
	g = 6
	h = y
	i = 2
e:
	Fn9525(m, h, i, 0, g, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	return
d:
	A = *(*int32)(unsafe.Add(a, _consts[83]))
	if A != 0 {
		goto k
	}
l:
	b = 0
f:
	o = *(*int32)(unsafe.Add(a, uint32(e)+16))
	S = *(*int32)(unsafe.Add(a, uint32(e)+20))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if T == 0 {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if c == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if C&1 != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W == b {
		goto c
	}
	if C&4 == 0 {
		goto n
	}
o:
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn11573(m, c, X, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
j:
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	j = Q
	goto d
h:
	w = 1
	Fn9524(m, w, 2)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		f = u
		g = u
		h = w
		i = 0
		goto e
	}
a:
	return
i:
	f = x
	g = 18
	h = y
	i = 1
	goto e
k:
	k = A
p:
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l != 0 {
		goto q
	}
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if B != 0 {
		k = B
		goto p
	}
	goto l
q:
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if R != 1 {
		b = n
		goto f
	}
	if n != 0 {
		b = n
		goto f
	}
	goto r
m:
	U = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	Fn11869(m, 0, 9033107, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
c:
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if Z != 0 {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(I)+12))
	af = m.T0[ae].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	t = af
t:
	if t == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	goto b
n:
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D != 0 {
		goto u
	}
	E = c
v:
	p = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if p != 0 {
		goto w
	}
x:
	if b == 0 {
		goto y
	}
	r = b
z:
	G = base.B2i32(p == r)
	if G == 0 {
		goto A
	}
B:
	s = G
g:
	if s != 0 {
		goto c
	}
	goto o
u:
	E = D
	goto v
w:
	q = p
C:
	if b == q {
		goto D
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if F != 0 {
		q = F
		goto C
	}
	goto x
D:
	s = 1
	goto g
y:
	s = 0
	goto g
A:
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H != 0 {
		r = H
		goto z
	}
	goto B
s:
	J = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if J == 0 {
		goto E
	}
	ac = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, e, b, j)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	t = ac
	goto t
E:
	aa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aa
	Fn11869(m, 0, 8899575, d+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, n, o, F, f, G, H, p, q, I, b, g, r, s, t, u int32
	var J, h, i, j, k, K, c, L, N, v, O, w, x, y, z, A int32
	var B, P, Q, R, S, T, U, V, W, d, C, D, E, l int32
	e = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-3) <= 4294967293 {
		goto h
	}
	f = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 6 {
		goto i
	}
	p = 1
	q = Fn9542(m, f, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if q != 0 {
		b = q
		goto d
	}
	h = 9
	i = f
	j = 4
	k = p
e:
	Fn9525(m, h, k, 0, j, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
b:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if L&32 == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[84]))
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(N) <= uint32(int32(uint32(v-1)>>2)) {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[39]))
	w = *(*int32)(unsafe.Add(a, uint32(O+v)))
	if w == 0 {
		goto c
	}
	x = 2
	y = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if y&l3 != 0 {
		goto j
	}
	z = 3
k:
	if y&l2 != l2 {
		goto l
	}
	A = z
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	return
n:
	c = base.B2i32(u != 0)
	goto b
o:
	c = 0
	goto b
h:
	o = 1
	Fn9524(m, o, 2)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		h = o
		i = e
		j = e
		k = e
		goto e
	}
a:
	return
d:
	g = 1
	if n == g {
		c = g
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if r == 3 {
		c = g
		goto b
	}
	s = 2
	if r == s {
		goto o
	}
	t = l0 - -64
	u = Fn9545(m, t, 2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if u != 2 {
		goto n
	}
	h = 9
	i = t
	j = s
	k = 2
	goto e
i:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	b = H
	goto d
c:
	if c == 0 {
		goto p
	}
	V = Fn10037(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = V
f:
	C = 2
	if d == 0 {
		l = C
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if D&l2 != l2 {
		l = C
		goto g
	}
	if D&l3 != 0 {
		goto q
	}
	E = 3
r:
	l = E
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	return
j:
	z = x
	goto k
l:
	A = x
	goto m
p:
	B = *(*int32)(unsafe.Add(a, _consts[85]))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if P == 92 {
		goto s
	}
	T = Fn11251(m, B, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = T
	goto f
s:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = Fn11249(m, B, b+17, Q-1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = R
	goto f
q:
	E = 2
	goto r
}
func Fn9871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, I, n, g, h, x, o, ag, J, p, K, b, q, y, i, ah int32
	var ai, aj, ak, al, am, an, ao, j, ap, aq, ar, as, at, c, k, au int32
	var e, L, N, av, aw, z, A, ax, O, B, P, r, s, ay, Q, az int32
	var aA, R, C, S, D, t, f, E, T, U, aB, aC, l, F, u, aD int32
	var aE, V, W, X, aF, Y, aG, G, Z, aa, aH, ab, v, aI, w, aJ int32
	var ac, H, ad, ae, aK, aL, d int32
	var aM int64
	_ = av
	af = m.G0
	I = 16
	n = af - I
	m.G0 = n
	g = l1 + I
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l2 != 0 {
		b = g
		q = h
		goto f
	}
	x = 0
	if h == x {
		p = x
		goto g
	}
	o = h
n:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o+(g-1)))))
	if 92 != ag {
		goto o
	}
	p = g + o - 1
g:
	if p == 0 {
		b = g
		q = h
		goto f
	}
	K = p + 1
	b = K
	q = g + h - K
f:
	if q&-2 != 4 {
		goto h
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if q == 4 {
		goto p
	}
	j = 0
	if y|32 != 102 {
		c = j
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ap|32 != 97 {
		c = j
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aq|32 != 108 {
		c = j
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if ar|32 != 115 {
		c = j
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if as|32 != 101 {
		c = j
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[86]))
	c = at
a:
	k = c
i:
	if k == 0 {
		goto h
	}
	aM = *(*int64)(unsafe.Add(a, uint32(k)))
	au = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	d = 1
b:
	m.G0 = n + 16
	return d
o:
	J = o - 1
	if J != 0 {
		o = J
		goto n
	}
	p = x
	goto g
h:
	e = 0
	L = *(*int32)(unsafe.Add(a, _consts[87]))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N == e {
		goto q
	}
	z = N
r:
	A = *(*int32)(unsafe.Add(a, uint32(L)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = *(*int32)(unsafe.Add(a, uint32(A+(ax|z)<<2)))
	if O == -1 {
		goto s
	}
	B = O + A
	P = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if P == l1 {
		D = B
		goto j
	}
	r = B
	s = P
t:
	ay = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if ay != z {
		goto c
	}
	if s == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(s)+12))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if Q != az {
		goto c
	}
	aA = Fn27942(m, s+16, l1+16, Q)
	a = m.M
	if aA == 0 {
		D = r
		goto j
	}
c:
	R = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if R == -1 {
		goto u
	}
	C = R + A
	S = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if S != l1 {
		r = C
		s = S
		goto t
	}
	D = C
j:
	t = D
k:
	if t == 0 {
		d = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if E&4 != 0 {
		d = e
		goto b
	}
	if E&1 == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, _consts[88]))
	if T&256 != 0 {
		goto l
	}
	if E&2 == 0 {
		goto d
	}
	if T&4096 == 0 {
		goto d
	}
l:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if uint32(U) <= 6 {
		goto v
	}
	if U != 7 {
		d = e
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if aC&64 != 0 {
		d = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 50
	F = n + 12
	u = 0
	aD = m.G0
	m.G0 = aD - 32
	aE = m.G0
	if aE < u {
		goto w
	}
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	W = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if uint32(V) < uint32(W) {
		v = u
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V - W
	X = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if X != 0 {
		goto x
	}
y:
	v = 1
e:
	aI = m.G0
	m.G0 = aI + 32
	if v == 0 {
		d = e
		goto b
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	H = 1
	if ac&65280 == 0 {
		d = H
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if ad&15 != 8 {
		goto z
	}
	ae = 0
A:
	if ae == 0 {
		goto B
	}
	Fn11800(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto C
	}
	d = H
	goto b
p:
	i = 0
	switch y - 78 {
	case 0, 32:
		goto D
	default:
		c = i
		goto a
	case 6, 38:
	}
E:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if al|32 != 114 {
		c = i
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if am|32 != 117 {
		c = i
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if an|32 != 101 {
		c = i
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[89]))
	k = ao
	goto i
D:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ah|32 != 117 {
		goto m
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ai|32 != 108 {
		goto m
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if aj|32 == 108 {
		ak = *(*int32)(unsafe.Add(a, _consts[90]))
		k = ak
		goto i
	}
m:
	if y != 84 {
		c = i
		goto a
	}
	goto E
q:
	av = Fn11765(m, l1)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = aw
	goto r
s:
	t = 0
	goto k
u:
	t = 0
	goto k
v:
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if aB&64 == 0 {
		goto d
	}
	d = e
	goto b
w:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Y = 8
	aG = *(*int32)(unsafe.Add(a, uint32(l)+16))
	G = aG + Y
	Z = X
F:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if 7 <= uint32(aa) {
		goto G
	}
H:
	ab = Z - 1
	if ab != 0 {
		G = G + (aF<<1&Y ^ 24)
		Z = ab
		goto F
	}
	goto y
G:
	if aa != 7 {
		v = u
		goto e
	}
	aH = Fn9893(m, l, F)
	a = m.M
	if aH == 0 {
		v = u
		goto e
	}
	goto H
z:
	ae = ad & 128
	goto A
B:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aK + 1
	d = H
	goto b
C:
	return 0
}
func Fn10027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, r, c, s, b, t, u, v, f, w, x, h, y, i, z, A int32
	var g, B, j, k, l, C, D, n, E, F, G, H, I, J, K, o int32
	var L, N, p, O, q, P, Q, R, d int32
	var S int64
	e = 0
	r = m.G0
	c = r - 32
	m.G0 = c
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if s != 11 {
		d = e
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if t == 65 {
		goto g
	}
	n = b + 8
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if E&64 != 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 1
	I = Fn9680(m, c+16, n, l1, c+15, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	o = K - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o == 0 {
		goto i
	}
d:
	if I != 0 {
		goto c
	}
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if N == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	q = O - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn11795(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	R = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	d = e
b:
	m.G0 = c + 32
	return d
c:
	d = -1
	goto b
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	f = Fn9958(m, u, l1, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if x == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	i = y - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn11795(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if j&65280 == 0 {
		d = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if k&15 != 8 {
		goto k
	}
	l = 0
l:
	if l == 0 {
		goto m
	}
	Fn11800(m, l0)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		d = e
		goto b
	}
a:
	return 0
k:
	l = k & 128
	goto l
m:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
	d = e
	goto b
h:
	F = Fn9680(m, c+16, n, l1, c+15, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto j
	}
	goto c
i:
	Fn11795(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn10059(m *base.Module, l0 int32) {
	a := m.M
	var J, b, o, h, K, L, N, O, d, p, i, P, e, Q, R, q int32
	var S, r, s, t, T, u, v, U, w, x, V, W, X, y, c, g int32
	var j, z, k, Y, l, Z, aa, A, ab, B, n, C, D, E, ac, F int32
	var G, ad, ae, H, af, ag, ah, f, ai, aj, I, ak int32
	_, _, _ = Q, Z, ag
	J = m.G0
	b = J - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	h = 8
	K = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if K != 0 {
		e = h
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if base.B2i32(o == 0)&base.B2i32(L == 6) != 0 {
		e = h
		goto c
	}
	N = Fn11742(m, b+8, l0, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if N == 0 {
		goto e
	}
	if d == 0 {
		e = h
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = p + 8
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(i) < uint32(P) {
		r = d
		s = i
		t = p
		goto f
	}
	e = i
c:
	Q = Fn11736(m, b+8, e, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = q
	s = e
	t = S
f:
	*(*int64)(unsafe.Add(a, uint32(r+t)+16)) = 2334395648803104367
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = s
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if u == 10 {
		goto g
	}
	w = l0
	x = u
h:
	switch x&255 - 2 {
	case 0, 1, 16:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	case 8, 9, 13, 15:
		goto p
	case 10:
		goto q
	case 11:
		goto r
	case 12:
		goto s
	case 14:
		goto t
	case 17:
		goto u
	default:
		y = 8710061
	}
v:
	c = y
a:
	g = Fn27955(m, c)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j != 0 {
		goto w
	}
	l = g
x:
	Z = Fn11736(m, b+8, l, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = A
	n = l
	C = ab
y:
	if g != 0 {
		goto z
	}
A:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = n
	F = D
	G = n
B:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(F+G)+16)) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = ae
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	af = *(*int32)(unsafe.Add(a, _consts[93]))
	ag = Fn10001(m, af, 0, 9034723, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		goto d
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ai&64 != 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	I = aj - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto d
	}
	Fn9438(m, f)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
d:
	m.G0 = b + 16
	return
e:
	E = 0
	if d == E {
		H = E
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = d
	G = ac
	goto B
b:
	return
i:
	y = 8704188
	goto v
p:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	c = 8493834
	goto a
t:
	c = 8894789
	goto a
s:
	c = 8890053
	goto a
m:
	c = 8414624
	goto a
r:
	c = 8837936
	goto a
q:
	c = 8838188
	goto a
o:
	c = 8868385
	goto a
l:
	c = 8757634
	goto a
k:
	c = 8493975
	goto a
j:
	c = 8459706
	goto a
n:
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	c = X + 16
	goto a
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = v + 8
	x = U
	goto h
w:
	z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = z + g
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(k) < uint32(Y) {
		B = j
		n = k
		C = z
		goto y
	}
	l = k
	goto x
z:
	base.MemoryCopy(m, B+C+16, c, g)
	goto A
}
func Fn10216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, s, b, t, u, c, d, v, w, x, f, y, g, z, A, B int32
	var C, h, D, i, E, F, G, H, j, I, k, J, K, l, n, L int32
	var N, O, o, p, P, q, Q, R, e int32
	_, _ = J, N
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto f
	}
	b = l2
g:
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t == 0 {
		goto h
	}
	c = l3
i:
	d = Fn11676(m, b, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if x == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	g = y - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if B&6 == 0 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if C == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	i = D - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11795(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	G = *(*int32)(unsafe.Add(a, _consts[37]))
	if G != 0 {
		goto j
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto k
	}
	if d == 0 {
		goto l
	}
	J = 25491588
	K = *(*int32)(unsafe.Add(a, _consts[94]))
	l = K - 1
	*(*int32)(unsafe.Add(a, _consts[94])) = l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if l == 0 {
		goto m
	}
n:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if L == 1 {
		q = n
		goto d
	}
	e = n
e:
	return e
f:
	Fn10091(m, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		b = 25636024
		goto g
	}
a:
	return 0
h:
	Fn10093(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = 25636024
	goto i
j:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	return H
d:
	Q = Fn10119(m, l0, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = Q
	goto e
o:
	if d != 0 {
		goto p
	}
	N = 25491588
	O = *(*int32)(unsafe.Add(a, _consts[94]))
	o = O - 1
	*(*int32)(unsafe.Add(a, _consts[94])) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if o == 0 {
		goto q
	}
r:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if P != 1 {
		e = p
		goto e
	}
	q = p
	goto d
k:
	if j == 34 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto s
	}
	k = 3
t:
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = k
	return l1 + 28
s:
	k = 2
	goto t
l:
	return l1 + 56
m:
	*(*int32)(unsafe.Add(a, _consts[94])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto n
p:
	return l1 + 56
q:
	*(*int32)(unsafe.Add(a, _consts[94])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto r
}
func Fn10233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, s, b, t, u, c, d, v, w, x, f, y, g, z, A, B int32
	var C, h, D, i, E, F, G, H, j, I, k, J, K, l, n, L int32
	var N, O, o, p, P, q, Q, R, e int32
	_, _ = J, N
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto f
	}
	b = l2
g:
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t == 0 {
		goto h
	}
	c = l3
i:
	d = Fn11676(m, b, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if x == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	g = y - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if B&6 == 0 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if C == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	i = D - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11795(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	G = *(*int32)(unsafe.Add(a, _consts[37]))
	if G != 0 {
		goto j
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto k
	}
	if d != 0 {
		goto l
	}
	J = 25491588
	K = *(*int32)(unsafe.Add(a, _consts[94]))
	l = K - 1
	*(*int32)(unsafe.Add(a, _consts[94])) = l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if l == 0 {
		goto m
	}
n:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if L == 1 {
		q = n
		goto d
	}
	e = n
e:
	return e
f:
	Fn10091(m, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		b = 25636024
		goto g
	}
a:
	return 0
h:
	Fn10093(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = 25636024
	goto i
j:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	return H
d:
	Q = Fn10119(m, l0, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = Q
	goto e
o:
	if d == 0 {
		goto p
	}
	N = 25491588
	O = *(*int32)(unsafe.Add(a, _consts[94]))
	o = O - 1
	*(*int32)(unsafe.Add(a, _consts[94])) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if o == 0 {
		goto q
	}
r:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if P != 1 {
		e = p
		goto e
	}
	q = p
	goto d
k:
	if j == 34 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto s
	}
	k = 2
t:
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = k
	return l1 + 28
s:
	k = 3
	goto t
l:
	return l1 + 56
m:
	*(*int32)(unsafe.Add(a, _consts[94])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto n
p:
	return l1 + 56
q:
	*(*int32)(unsafe.Add(a, _consts[94])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto r
}
func Fn10274(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, z, A, h, B, C, b, f, p, D, E, i, F, G, H int32
	var j, I, J, K, L, q, N, k, O, e, r, s, t, g, l, u int32
	var P, n, Q, d, R, v, S, T, U, V, o, W, w, X, x, Y int32
	var Z, aa int32
	y = m.G0
	c = y - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if B == 12 {
		goto e
	}
	b = h
f:
	f = l0 + z
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if D == p {
		e = b
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if E == 10 {
		goto g
	}
	k = b
h:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	e = k
c:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	g = r
	l = t
	u = s
i:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + P
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	if l&65280 != 0 {
		goto j
	}
k:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	v = R - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if T&-1008 != 0 {
		goto a
	}
	Fn11207(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
a:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if W == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	x = X - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11795(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
d:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return aa + 28
e:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	b = C
	goto f
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if F != 0 {
		goto m
	}
	q = i + 8
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if N == 0 {
		e = q
		goto c
	}
	k = q
	goto h
m:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	j = Fn10099(m, b, f, 2, int32(uint32(H)>>31), c+12)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(j)+4))
		K = *(*int32)(unsafe.Add(a, uint32(j)+8))
		L = *(*int32)(unsafe.Add(a, uint32(j)))
		g = L
		l = K
		u = J
		goto i
	}
b:
	return 0
j:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto k
l:
	Fn11795(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10282(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, c, o, p, w, x, f, y, q, d, z, A, i, B, C, D int32
	var E, F, r, G, j, H, b, I, J, h, k, K, s, L, g, l int32
	var N, O, n, t, P, e, Q, u, R, S, T, U int32
	v = m.G0
	c = v - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + o
	w = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if w == 0 {
		goto e
	}
	f = p
f:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	d = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if z == q {
		b = d
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if A == 10 {
		goto g
	}
	j = d
h:
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	b = j
c:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if I == 10 {
		goto i
	}
	h = f
j:
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	s = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if s&65280 == 0 {
		g = b
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = L + 1
	g = b
d:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + O
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if t&65280 != 0 {
		goto k
	}
l:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	u = Q - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u == 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if S&-1008 != 0 {
		goto a
	}
	Fn11207(m, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
a:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return U + 28
e:
	Fn10097(m, o, l0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		f = 25636024
		goto f
	}
b:
	return 0
g:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if B != 0 {
		goto n
	}
	r = i + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if G == 0 {
		b = r
		goto c
	}
	j = r
	goto h
n:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	E = Fn10099(m, d, f, 8, int32(uint32(D)>>31), c+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	g = E
	goto d
i:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	h = J + 8
	goto j
k:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
	goto l
m:
	Fn11795(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10380(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, y, n, g, o, d, z, A, p, B, h, e, q, C int32
	var D, r, b, f, E, i, F, G, j, s, H, I, t, J, u, K int32
	var v, L, w, x, N, O int32
	var P int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + n
	if l == 10 {
		goto e
	}
	o = g
f:
	d = Fn9460(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	P = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = P
	h = d
	e = o
	q = 2
g:
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if C != 0 {
		goto h
	}
	r = 0
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	b = r
	f = e
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if E == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + G
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	if s&65280 == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = H + 1
c:
	if b == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	t = I - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if u == 26 {
		goto l
	}
	w = b
	x = u
m:
	if x&-1008 != 0 {
		goto a
	}
	Fn11207(m, w)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
a:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	return O + 28
e:
	if k == n {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	h = p
	e = g
	q = B + 1
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + y
	goto f
b:
	return 0
n:
	b = 0
	f = g
	goto j
h:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	r = D
	goto i
k:
	Fn11795(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if K&2 == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = v
	x = L
	goto m
}
func Fn10718(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, t, c, l, n, o, u, v, h, p, w, f, x, q, y, d int32
	var i, b, z, A, j, B, C, D, e, E, F, g, G, H, I, J int32
	var K, r, L, N, s, O, P int32
	var Q int64
	k = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + l
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if o == k {
		goto d
	}
	h = n
	p = o
e:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p&255 == 6 {
		goto f
	}
	q = Fn11646(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	d = q
	i = q
g:
	b = l0 + w
	z = *(*int32)(unsafe.Add(a, uint32(f)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+36))
	j = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, i, 5, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if j == 0 {
		goto h
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch K {
	case 0:
		goto i
	default:
		r = j
	case 15:
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = r
a:
	if d == 0 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if L&64 != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	s = N - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto c
	}
	Fn9438(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return P + 28
d:
	Fn10097(m, l, l0)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
		h = 25636024
		p = v
		goto e
	}
b:
	return 0
f:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	d = k
	i = x
	goto g
h:
	C = *(*int32)(unsafe.Add(a, uint32(f)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	e = m.T0[D].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, i, 5, c, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if b == e {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, _consts[37]))
	if J == 0 {
		r = e
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
l:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if F != 10 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if G != 1 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(g)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(e))) = Q
	Fn9481(m, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
}
func Fn10870(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, t, b, u, e, l, n, v, w, d, o, p, x, q, g, y int32
	var z, A, B, h, C, D, c, i, E, F, f, G, H, I, j, J int32
	var K, r, L, N, O, P, s, Q, R int32
	k = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + u
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + l
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if v == k {
		goto e
	}
	d = n
f:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if o != 8 {
		goto g
	}
	q = e
h:
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if y != 6 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	c = 0
	i = z
j:
	E = *(*int32)(unsafe.Add(a, uint32(g)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+36))
	f = m.T0[F].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, i, 2, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f != 0 {
		goto k
	}
	Fn10862(m, g, i, b, l1, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	if c == 0 {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if O&64 != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	s = P - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 16
	return R + 28
e:
	Fn10097(m, l, l0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		d = 25636024
		goto f
	}
a:
	return 0
i:
	h = Fn11641(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if h != 0 {
		c = h
		i = h
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = 0
	goto b
d:
	Fn10314(m, e, d, l1, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
l:
	Fn10091(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
g:
	switch o {
	case 0:
		goto l
	default:
		goto d
	case 10:
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if x != 8 {
		goto d
	}
	q = p + 8
	goto h
k:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if H == 15 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if K&33554431 != 0 {
		goto o
	}
	r = 0
p:
	Fn10428(m, f, r, l1, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
m:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = 1
	goto c
n:
	Fn10428(m, f, 0, l1, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
o:
	r = j
	goto p
}
func Fn10877(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, d, C, D, E, l, n, F, G, h, H, I, J, b, K, e int32
	var L, o, N, i, j, p, q, r, f, s, g, t, O, P, c, Q int32
	var R, u, S, v, T, U, w, x, V, W, X, y, z, Y, A, Z int32
	var aa, k int32
	_, _ = T, W
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + B
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch C {
	case 0:
		goto h
	default:
	case 8:
		goto i
	case 10:
		goto j
	}
c:
	c = 0
d:
	Q = *(*int32)(unsafe.Add(a, _consts[37]))
	if Q != 0 {
		goto k
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if u != 18 {
		goto l
	}
	if c != 0 {
		goto m
	}
	T = 25491588
	U = *(*int32)(unsafe.Add(a, _consts[94]))
	w = U - 1
	*(*int32)(unsafe.Add(a, _consts[94])) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if w == 0 {
		goto n
	}
o:
	V = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if V == 1 {
		A = x
		goto e
	}
	k = x
f:
	return k
h:
	Fn10091(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
j:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	d = O + 8
	goto g
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = *(*int32)(unsafe.Add(a, uint32(D+E)))
	if l == 0 {
		goto p
	}
	b = l
q:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if b == e {
		c = 1
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if L&1 != 0 {
		goto r
	}
	r = e
s:
	f = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(f == b)
	if f == b {
		g = s
		goto b
	}
	if f != 0 {
		r = f
		goto s
	}
	g = s
b:
	t = g
t:
	c = t
	goto d
p:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	G = *(*int32)(unsafe.Add(a, uint32(n)+16))
	h = Fn10036(m, F, G, 128)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(I+J))) = h
	b = h
	goto q
a:
	return 0
r:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = N
	j = o - 1
v:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = base.B2i32(p == b)
	if p == b {
		g = q
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto v
	}
	g = q
	goto b
u:
	t = 0
	goto t
k:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	return R
e:
	Z = Fn10119(m, l0, A)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	k = Z
	goto f
w:
	if c == 0 {
		goto x
	}
	W = 25491588
	X = *(*int32)(unsafe.Add(a, _consts[94]))
	y = X - 1
	*(*int32)(unsafe.Add(a, _consts[94])) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if y == 0 {
		goto y
	}
z:
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if Y != 1 {
		k = z
		goto f
	}
	A = z
	goto e
l:
	if u == 34 {
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto A
	}
	v = 2
B:
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = v
	return l1 + 28
A:
	v = 3
	goto B
m:
	return l1 + 56
n:
	*(*int32)(unsafe.Add(a, _consts[94])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
x:
	return l1 + 56
y:
	*(*int32)(unsafe.Add(a, _consts[94])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto z
}
func Fn11017(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, g, u, c, v, w, x, y, z, b, A, d, B, h, C, i int32
	var D, E, F, e, G, j, H, k, I, J, K, L, l, N, n, O int32
	var P, o, p, Q, R, S, q, r, T, s, U, V, f int32
	_, _ = O, R
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v == 7 {
		goto f
	}
	Fn11013(m, c, g, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = 0
g:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if B == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	i = C - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11795(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if G == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	k = H - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11795(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	K = *(*int32)(unsafe.Add(a, _consts[37]))
	if K != 0 {
		goto h
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if l != 18 {
		goto i
	}
	if b != 0 {
		goto j
	}
	O = 25491588
	P = *(*int32)(unsafe.Add(a, _consts[94]))
	o = P - 1
	*(*int32)(unsafe.Add(a, _consts[94])) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if o == 0 {
		goto k
	}
l:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if Q == 1 {
		s = p
		goto d
	}
	f = p
e:
	return f
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = Fn11012(m, w, g, l0)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		b = x
		goto g
	}
a:
	return 0
h:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	return L
d:
	U = Fn10119(m, l0, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = U
	goto e
m:
	if b == 0 {
		goto n
	}
	R = 25491588
	S = *(*int32)(unsafe.Add(a, _consts[94]))
	q = S - 1
	*(*int32)(unsafe.Add(a, _consts[94])) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if q == 0 {
		goto o
	}
p:
	T = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if T != 1 {
		f = r
		goto e
	}
	s = r
	goto d
i:
	if l == 34 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto q
	}
	n = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = n
	return l1 + 28
q:
	n = 3
	goto r
j:
	return l1 + 56
k:
	*(*int32)(unsafe.Add(a, _consts[94])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
n:
	return l1 + 56
o:
	*(*int32)(unsafe.Add(a, _consts[94])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
}
func Fn11275(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, b, f, E, F, j, ac, G, ad, H, ae, af, ag, I, J, K int32
	var c, k, L, N, ah, l, n, O, ai, aj, ak, o, al, p, q, am int32
	var P, r, an, ao, Q, ap, aq, R, S, T, d, s, U, V, ar, t int32
	var u, W, as, at, au, v, av, w, x, aw, X, y, ax, ay, i, Y int32
	var az, Z, aA, g, e, aB, aC, z, A, aD, aa, aE, B, C, aF, ab int32
	var h, aG int32
	var aH int64
	D = *(*int32)(unsafe.Add(a, _consts[97]))
	b = D + l0*12
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if l1 != f {
		goto i
	}
j:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	return aG
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l0 != E {
		goto k
	}
	i = f
l:
	if 4294967293 < uint32(i-1) {
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
	if Y == 255 {
		goto b
	}
	az = Y - 1
	*(*uint8)(unsafe.Add(a, uint32(i)+10)) = uint8(az)
b:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if Z != 255 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aB&4 != 0 {
		goto o
	}
	if uint32(g) <= uint32(e) {
		h = e
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = e
	C = aE + e*24 + 8
p:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aF != 0 {
		h = B
		goto a
	}
	ab = B + 1
	if g != ab {
		B = ab
		C = C + 24
		goto p
	}
c:
	h = g
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	goto j
k:
	F = E
q:
	j = D + F*12
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if l1 == ac {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if Q != l0 {
		F = Q
		goto q
	}
	ap = m.G0
	m.G0 = ap - 32
	aq = m.G0
	if aq < 0 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, _consts[97]))
	S = R + l0*12
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if l0 != T {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = l0
	ax = m.G0
	m.G0 = ax + 32
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	i = ay
	goto l
r:
	if 4294967293 < uint32(f-1) {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if G == 255 {
		goto d
	}
	ad = G - 1
	*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(ad)
d:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if H != 255 {
		goto v
	}
w:
	aH = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	af = m.G0
	m.G0 = af - 32
	ag = m.G0
	if ag < 0 {
		goto x
	}
	I = *(*int32)(unsafe.Add(a, _consts[97]))
	J = I + l0*12
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if l0 != K {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = l0
	an = m.G0
	m.G0 = an + 32
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	return ao
v:
	ae = H + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(ae)
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	c = K
A:
	k = c * 12
	L = I + k
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = c
	ah = *(*int32)(unsafe.Add(a, _consts[97]))
	l = ah + k
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 4294967293 < uint32(n-1) {
		goto e
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n)+10)))
	if O == 255 {
		goto e
	}
	ai = O - 1
	*(*uint8)(unsafe.Add(a, uint32(n)+10)) = uint8(ai)
e:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if c != aj {
		goto B
	}
C:
	ak = *(*int32)(unsafe.Add(a, _consts[98]))
	if ak-1 == c {
		goto D
	}
E:
	if N != l0 {
		c = N
		goto A
	}
	goto z
B:
	Fn11276(m, c)
	a = m.M
	goto C
D:
	o = 0
	if c == o {
		r = o
		goto f
	}
	al = *(*int32)(unsafe.Add(a, _consts[97]))
	p = c
	q = al + k - 12
F:
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if am != 0 {
		goto G
	}
	P = p - 1
	if P != 0 {
		p = P
		q = q - 12
		goto F
	}
	r = o
f:
	*(*int32)(unsafe.Add(a, _consts[98])) = r
	goto E
G:
	r = p
	goto f
s:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	d = T
H:
	s = d * 12
	U = R + s
	V = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = d
	ar = *(*int32)(unsafe.Add(a, _consts[97]))
	t = ar + s
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if 4294967293 < uint32(u-1) {
		goto g
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(u)+10)))
	if W == 255 {
		goto g
	}
	as = W - 1
	*(*uint8)(unsafe.Add(a, uint32(u)+10)) = uint8(as)
g:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	at = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if d != at {
		goto I
	}
J:
	au = *(*int32)(unsafe.Add(a, _consts[98]))
	if au-1 == d {
		goto K
	}
L:
	if V != l0 {
		d = V
		goto H
	}
	goto u
I:
	Fn11276(m, d)
	a = m.M
	goto J
K:
	v = 0
	if d == v {
		y = v
		goto h
	}
	av = *(*int32)(unsafe.Add(a, _consts[97]))
	w = d
	x = av + s - 12
M:
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if aw != 0 {
		goto N
	}
	X = w - 1
	if X != 0 {
		w = X
		x = x - 12
		goto M
	}
	y = v
h:
	*(*int32)(unsafe.Add(a, _consts[98])) = y
	goto L
N:
	y = w
	goto h
m:
	aA = Z + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(aA)
	goto n
o:
	if uint32(g) <= uint32(e) {
		h = e
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	z = e
	A = aC + e<<4 + 8
O:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aD != 0 {
		h = z
		goto a
	}
	aa = z + 1
	if g != aa {
		z = aa
		A = A + 16
		goto O
	}
	goto c
	goto c
}
func Fn11283(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, G, H, I, o, J, K, f, p, L, q, r, s, g, d, N int32
	var h, O, i, j, k, t, u, v, l, w, n, x, y, z, P, Q int32
	var R, S, T, U, V, W, X, A, B, Y, C, D, b, E, Z, F int32
	var aa, ab, e int32
	var ac int64
	_, _, _ = J, P, T
	c = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if G == c {
		goto g
	}
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o&12 != 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(f+(p|L)<<2)))
	if q == -1 {
		goto a
	}
	r = q + f
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if s == l1 {
		e = c
		goto b
	}
	g = r
	d = s
j:
	N = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if N != p {
		goto c
	}
	if d == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h != O {
		goto c
	}
	i = 0
	if h == i {
		n = i
		goto e
	}
	j = d + 16
	k = l1 + 16
	t = h
k:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if u == v {
		goto l
	}
	n = u - v
e:
	if n == 0 {
		e = c
		goto b
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if x == -1 {
		goto a
	}
	y = x + f
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if z != l1 {
		g = y
		d = z
		goto j
	}
	e = c
b:
	return e
g:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = Fn11766(m, l1+16, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	goto h
d:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if V&64 == 0 {
		goto m
	}
n:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A + B
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Y + B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = A * 24
	b = C + D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = C + (E|Z)<<2
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(F))) = D
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	e = b
	goto b
a:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(R) < uint32(S) {
		goto d
	}
	T = Fn11287(m, l0, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto f
	}
	goto d
o:
	P = Fn11266(m, l0, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto f
	}
	goto a
i:
	if o&8 == 0 {
		goto o
	}
	J = Fn11265(m, l0, 0)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		goto d
	}
f:
	return 0
l:
	l = 1
	w = t - l
	if w != 0 {
		j = j + l
		k = k + l
		t = w
		goto k
	}
	n = i
	goto e
m:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = W + 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X & -17
	goto n
}
func Fn11373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, e, f, g, h, o, F, b, p, G, H, q, I, r, s, J int32
	var K, L, N, t, u, i, v, O, P, Q, w, R, j, k, l, x int32
	var S, c, y, T, U, z, V, A, B, W, X, Y, C, D, Z, d int32
	var E int32
	n = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if l2 != 0 {
		goto g
	}
	if e == 0 {
		goto b
	}
	j = e
	k = n
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1+k<<2)))
	if l == 0 {
		d = j
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)+64))
	if x == 0 {
		d = j
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+60))
	c = S
	y = x * 24
i:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if T == 0 {
		goto d
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = int32(uint32(V) >> 6)
	B = 1
	W = U | A&B
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(W)
	if (l4^A)&B != 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+20)))
	Fn11372(m, X, z, l0, 0, l3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	C = 24
	D = y - C
	if D != 0 {
		c = c + C
		y = D
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	d = Z
c:
	E = k + 1
	if uint32(E) < uint32(d) {
		j = d
		k = E
		goto h
	}
b:
	return
g:
	if e == 0 {
		goto b
	}
	f = n
j:
	g = f << 2
	h = *(*int32)(unsafe.Add(a, uint32(l1+g)))
	if h == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+64))
	if o != 0 {
		goto k
	}
l:
	i = l2 + g
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if v == 0 {
		goto e
	}
	Fn11312(m, v)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn9482(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
e:
	w = f + 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if uint32(w) < uint32(R) {
		f = w
		goto j
	}
	goto b
k:
	F = *(*int32)(unsafe.Add(a, uint32(h)+60))
	b = F
	p = o * 24
m:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if G == 0 {
		goto f
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = int32(uint32(I) >> 6)
	s = 1
	J = H | r&s
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(J)
	if (l4^r)&s != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(b+20)))
	L = *(*int32)(unsafe.Add(a, uint32(l2+g)))
	Fn11372(m, K, q, l0, L, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
f:
	t = 24
	u = p - t
	if u != 0 {
		b = b + t
		p = u
		goto m
	}
	goto l
a:
	return
}
func Fn11468(m *base.Module, l0 int32) {
	a := m.M
	var f, g, h, i, j, k, l, n, o, p, q, r, s int64
	var t, u, d, v, w, x, y, z, A, B, C, c, D, E, F, G int32
	var H, b, I, J, e, K int32
	f = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, _consts[99])) = f
	g = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, _consts[100])) = g
	h = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, _consts[101])) = h
	Fn11750(m, 25640724)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	*(*int64)(unsafe.Add(a, _consts[102])) = i
	j = *(*int64)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, _consts[103])) = j
	Fn11750(m, 25640760)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, _consts[104])) = k
	l = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, _consts[105])) = l
	d = 25640740
	Fn11735(m, d, 8524, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn11734(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, _consts[106])) = x
	n = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	*(*int64)(unsafe.Add(a, _consts[107])) = n
	o = *(*int64)(unsafe.Add(a, uint32(l0)+44))
	*(*int64)(unsafe.Add(a, _consts[108])) = o
	y = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, _consts[109])) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, _consts[110])) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, _consts[111])) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Fn9836(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[112]))
	if c == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if c == D {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	p = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	*(*int64)(unsafe.Add(a, _consts[113])) = p
	F = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, _consts[114])) = F
	q = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	*(*int64)(unsafe.Add(a, _consts[115])) = q
	r = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	*(*int64)(unsafe.Add(a, _consts[116])) = r
	s = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, _consts[117])) = s
	G = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, _consts[118])) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, _consts[119])) = H
	b = *(*int32)(unsafe.Add(a, _consts[120]))
	if b != 0 {
		goto d
	}
e:
	return
a:
	return
d:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if I&64 != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	e = J - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto c
	}
	Fn9438(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, _consts[120])) = 0
	goto e
}
func Fn12083(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, e, h, b, i, j, k, l, f, w, x, g, n, y int64
	var c, o, p, z, A, q, r, s, B, C, d, t, u, D, E, F int32
	_ = D
	if l2 == 0 {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, _consts[121]))
	base.MemoryFill(m, l2, int32(0), int32(128))
	e = 1
	c = 8
c:
	h = int64(uint64(v) >> (uint(e) % 64))
	if base.I32_wrap_i64(h&1) != 0 {
		goto d
	}
e:
	if e == 63 {
		goto b
	}
	if h&2 != 0 {
		goto f
	}
g:
	e = e + 2
	c = c + 2
	goto c
b:
	if l1 == 0 {
		goto h
	}
	b = 1
	d = 9
	i = 0
i:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1+int32(uint32(d-8)>>3)))))
	u = 1
	if int32(uint32(t)>>(uint((d-u)&7)%32))&u != 0 {
		goto j
	}
	j = 0
k:
	k = j | i
	if base.B2i32(b == 63) == 0 {
		goto l
	}
	f = k & -524801
	switch l0 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		g = f
		goto a
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = 28
	return -1
d:
	o = 7
	p = l2 + int32(uint32(c-o)>>3)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	A = int32(int64(z) | int64(int32(1)<<(uint(c&o)%32)))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(A)
	goto e
f:
	q = 7
	r = c - q
	s = l2 + int32(uint32(r)>>3)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	C = int32(int64(B) | int64(int32(1)<<(uint(r&q)%32)))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(C)
	goto g
h:
	return 0
j:
	j = int64(1) << (uint(b) % 64)
	goto k
l:
	if int32(uint32(t)>>(uint(d&7)%32))&1 != 0 {
		goto o
	}
	l = 0
p:
	b = b + 2
	d = d + 2
	i = l | k
	goto i
o:
	l = int64(2) << (uint(b) % 64)
	goto p
a:
	*(*int64)(unsafe.Add(a, _consts[121])) = g
	n = m.Gophper.Sig_take(m)
	a = m.M
	if n != 0 {
		goto q
	}
r:
	Fn12077(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto s
	}
	return 0
n:
	x = *(*int64)(unsafe.Add(a, _consts[121]))
	g = x & (f ^ -1)
	goto a
m:
	w = *(*int64)(unsafe.Add(a, _consts[121]))
	g = w | f
	goto a
q:
	D = 25686040
	y = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, _consts[122])) = y | n
	Fn12077(m)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto r
	}
s:
	return 0
}
func Fn12259(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, f, g, x, d, h, y, i, j, k, v, z, A, l, n, o int32
	var B, p, q, r, w, C, D, s, t, e, u, a int32
	_ = x
	if l1 == 0 {
		goto e
	}
	switch l0 - 47 {
	case 0, 15:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto f
	default:
	}
	if l0 == 32 {
		goto b
	}
f:
	if l0 <= 255 {
		goto g
	}
	g = 1
	x = 23246836
	d = 0
	if uint32(l0) <= 65535 {
		goto h
	}
	o = *(*int32)(unsafe.Add(c, _consts[123]))
	if o == 0 {
		e = d
		goto c
	}
	if o <= 0 {
		e = d
		goto c
	}
	B = *(*int32)(unsafe.Add(c, _consts[124]))
	p = o - 1
	q = d
i:
	r = int32(uint32(p+q) >> 1)
	w = B + r<<3
	C = *(*int32)(unsafe.Add(c, uint32(w)))
	if uint32(l0) < uint32(C) {
		goto j
	}
	D = *(*int32)(unsafe.Add(c, uint32(w)+4))
	if uint32(l0) <= uint32(D) {
		goto k
	}
	s = p
	t = r + 1
l:
	if t <= s {
		p = s
		q = t
		goto i
	}
m:
	e = 0
c:
	u = e
d:
	if u != 0 {
		a = g
		goto a
	}
	if l0 == 12295 {
		a = g
		goto a
	}
	if uint32(l0-19968) < 20902 {
		a = g
		goto a
	}
	if uint32(l0-12321) < 9 {
		a = g
		goto a
	}
b:
	a = 0
a:
	return a
e:
	switch l0 - 47 {
	case 0, 15:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto n
	default:
	}
	if l0 == 32 {
		goto b
	}
n:
	b = 1
	if uint32(l0&-33-65) < 26 {
		a = b
		goto a
	}
	if l0 == 58 {
		a = b
		goto a
	}
	if l0 == 95 {
		a = b
		goto a
	}
	if uint32(l0-65536) < 917504 {
		a = b
		goto a
	}
	if uint32(l0-65008) < 526 {
		a = b
		goto a
	}
	if uint32(l0-63744) < 1232 {
		a = b
		goto a
	}
	if uint32(l0-12289) < 43007 {
		a = b
		goto a
	}
	if uint32(l0-11264) < 1008 {
		a = b
		goto a
	}
	if uint32(l0-8304) < 288 {
		a = b
		goto a
	}
	if l0&-2 == 8204 {
		a = b
		goto a
	}
	if uint32(l0-895) < 7297 {
		a = b
		goto a
	}
	if uint32(l0-880) < 14 {
		a = b
		goto a
	}
	if uint32(l0-248) < 520 {
		a = b
		goto a
	}
	if uint32(l0-192) < 23 {
		a = b
		goto a
	}
	if 31 <= uint32(l0-216) {
		goto b
	}
	a = b
	goto a
g:
	f = 1
	if uint32(l0-192) < 23 {
		a = f
		goto a
	}
	if uint32(l0&-33-65) < 26 {
		a = f
		goto a
	}
	if 247 < l0 {
		a = f
		goto a
	}
	if uint32(l0-216) < 31 {
		a = f
		goto a
	}
	return base.B2i32(l0 == 95) | base.B2i32(l0 == 58)
h:
	h = *(*int32)(unsafe.Add(c, _consts[125]))
	if h == 0 {
		e = d
		goto c
	}
	if h <= 0 {
		e = d
		goto c
	}
	y = *(*int32)(unsafe.Add(c, _consts[126]))
	i = h - 1
	j = d
o:
	k = int32(uint32(i+j) >> 1)
	v = y + k<<2
	z = int32(*(*uint16)(unsafe.Add(c, uint32(v))))
	if l0 < z {
		goto p
	}
	A = int32(*(*uint16)(unsafe.Add(c, uint32(v)+2)))
	if uint32(l0&65535) <= uint32(A) {
		goto q
	}
	l = i
	n = k + 1
r:
	if n <= l {
		i = l
		j = n
		goto o
	}
	goto m
p:
	l = k - 1
	n = j
	goto r
q:
	u = 1
	goto d
j:
	s = r - 1
	t = q
	goto l
k:
	u = 1
	goto d
}
func Fn12504(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, p, f, z, g, A, b, h, i, q, c, l, B, d, r, s int32
	var t, e, j, u, v, n, w, x, y, C, o int32
	k = 0
	if l0 == k {
		goto e
	}
	if l1 <= 0 {
		goto f
	}
	f = l1
g:
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	g = m.T0[z].(func(*base.Module, int32) int32)(m, f+1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto h
	}
	if g == 0 {
		o = k
		goto c
	}
	if f != 0 {
		goto i
	}
	y = g
j:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(C)
	o = g
c:
	return o
e:
	return 0
f:
	p = Fn27955(m, l0)
	a = m.M
	if p < 0 {
		o = k
		goto c
	}
	f = p
	goto g
h:
	return 0
i:
	b = l0
	h = f
	i = g
k:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(h) < 3 {
		goto a
	}
	if q != 37 {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	l = c - 48
	B = base.B2i32(uint32(l&255) < 10)
	if B == 0 {
		goto l
	}
m:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	r = d - 48
	s = r & 255
	if 10 <= uint32(s) {
		goto n
	}
o:
	if uint32(l&255) < 10 {
		e = l
		goto d
	}
	if uint32((c-97)&255) <= 5 {
		goto p
	}
	if uint32((c-65)&255) < 6 {
		goto q
	}
	t = 0
r:
	e = t
d:
	if uint32(s) <= 9 {
		goto s
	}
	if uint32((d-97)&255) <= 5 {
		goto t
	}
	if 5 < uint32((d-65)&255) {
		j = e
		goto b
	}
	j = d + e<<4 - 55
b:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(j)
	u = 3
	n = h - u
	w = b + u
u:
	x = i + 1
	if n != 0 {
		b = w
		h = n
		i = x
		goto k
	}
	y = x
	goto j
a:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(q)
	v = 1
	n = h - v
	w = b + v
	goto u
l:
	if uint32((c&-33-71)&255) < 250 {
		goto a
	}
	goto m
n:
	if uint32((d&-33-71)&255) < 250 {
		goto a
	}
	goto o
p:
	e = c - 87
	goto d
q:
	t = c - 55
	goto r
s:
	j = e<<4 | r
	goto b
t:
	j = d + e<<4 - 87
	goto b
}
func Fn12829(m *base.Module, l0 int32) {
	a := m.M
	var A, g, d, h, B, C, b, i, j, k, e, l, n, D, c, o int32
	var E, F, p, G, H, I, J, K, f, q, L, r, N, O, s, P int32
	var Q, R, t, S, u, v, T, w, U, V, x, W, X, y, Y, Z int32
	var z, aa, ab, ac int32
	if l0 != 0 {
		goto e
	}
f:
	return
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A != 7 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.T0[h].(func(*base.Module, int32, int32))(m, B, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 19 {
		goto g
	}
	u = b
	v = i
h:
	if v != 17 {
		goto c
	}
	Fn12220(m, u, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w != 0 {
		goto i
	}
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x != 0 {
		goto k
	}
l:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y != 0 {
		goto m
	}
n:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if z != 0 {
		goto o
	}
d:
	ab = *(*int32)(unsafe.Add(a, _consts[127]))
	m.T0[ab].(func(*base.Module, int32))(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		goto f
	}
a:
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j != 0 {
		goto p
	}
q:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s != 0 {
		goto r
	}
s:
	Q = *(*int32)(unsafe.Add(a, _consts[127]))
	m.T0[Q].(func(*base.Module, int32))(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if t == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = t
	v = S
	goto h
p:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < k {
		goto t
	}
	r = j
u:
	N = *(*int32)(unsafe.Add(a, _consts[127]))
	m.T0[N].(func(*base.Module, int32))(m, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto q
t:
	e = 0
	l = k
	n = 0
v:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = *(*int32)(unsafe.Add(a, uint32(D+e)))
	if c != 0 {
		goto w
	}
	f = l
x:
	q = n + 1
	if q < f {
		e = e + 4
		l = f
		n = q
		goto v
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = L
	goto u
w:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o != 0 {
		goto y
	}
z:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p != 0 {
		goto A
	}
B:
	I = *(*int32)(unsafe.Add(a, _consts[127]))
	m.T0[I].(func(*base.Module, int32))(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	f = K
	goto x
y:
	E = *(*int32)(unsafe.Add(a, _consts[127]))
	m.T0[E].(func(*base.Module, int32))(m, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto z
A:
	G = *(*int32)(unsafe.Add(a, _consts[127]))
	m.T0[G].(func(*base.Module, int32))(m, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto B
r:
	Fn12220(m, s, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto s
i:
	U = *(*int32)(unsafe.Add(a, _consts[127]))
	m.T0[U].(func(*base.Module, int32))(m, w)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto j
k:
	W = *(*int32)(unsafe.Add(a, _consts[127]))
	m.T0[W].(func(*base.Module, int32))(m, x)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto l
m:
	Y = *(*int32)(unsafe.Add(a, _consts[127]))
	m.T0[Y].(func(*base.Module, int32))(m, y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto n
o:
	Fn12801(m, z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn12885(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, aS, aT, b, c, Z, aa, aU, u, ab, v, w, ac, aV, ad, j int32
	var aW, x, ae, y, z, af, aX, ag, k, aY, aZ, a0, A, ah, B, C int32
	var ai, a1, aj, l, a2, D, ak, E, F, al, a3, am, n, d, a4, an int32
	var o, ao, a5, ap, f, aq, ar, G, as, a6, g, p, H, I, J, at int32
	var a7, au, av, aw, K, a8, L, N, ax, a9, ay, h, ba, bb, az, bc int32
	var bd, be, bf, O, aA, P, Q, aB, bg, aC, q, bh, R, aD, S, T int32
	var aE, bi, aF, r, U, aG, aH, V, aI, W, X, aJ, bj, aK, s, aL int32
	var aM, t, bk, aN, aO, bl, bm, bn, aP, i, bo, bp, bq, aQ, e, aR int32
	var br int32
	Y = 0
	aS = m.G0
	m.G0 = aS - 32
	aT = m.G0
	if aT < Y {
		goto s
	}
	if l0 == 0 {
		goto t
	}
	b = l0
	c = Y
u:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if l1 == 0 {
		goto v
	}
	if Z == 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a0 != 1 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = 8818714
	if A == ah {
		goto w
	}
	if A == 0 {
		goto x
	}
	B = A
	C = ah
y:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ai != a1 {
		goto z
	}
	aj = 1
	if ai != 0 {
		B = B + aj
		C = C + aj
		goto y
	}
	l = 1
f:
	if l == 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	D = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	ak = 9210462
	if D == ak {
		goto A
	}
	if D == 0 {
		goto B
	}
	E = D
	F = ak
C:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if al != a3 {
		goto D
	}
	am = 1
	if al != 0 {
		E = E + am
		F = F + am
		goto C
	}
	n = 1
g:
	if n == 0 {
		goto a
	}
	d = Fn12484(m, b, 8826753)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	an = 0
	if d == an {
		goto h
	}
	o = an
E:
	ao = d + o
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	ap = a5 - 9
	if 23 < uint32(ap) {
		goto o
	}
	if int32(1)<<(uint(ap)%32)&8388627 == 0 {
		goto o
	}
	o = o + 1
	goto E
s:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	br = m.G0
	m.G0 = br + 32
	return aR
t:
	aR = 0
	goto p
F:
	aR = e
	goto p
c:
	if aa != 0 {
		b = aa
		c = e
		goto u
	}
	goto F
a:
	be = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if be == 0 {
		e = c
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bf != 1 {
		e = c
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = 8850552
	if O == aA {
		goto G
	}
	if O == 0 {
		goto H
	}
	P = O
	Q = aA
I:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aB != bg {
		goto J
	}
	aC = 1
	if aB != 0 {
		P = P + aC
		Q = Q + aC
		goto I
	}
	q = 1
i:
	if q == 0 {
		e = c
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	R = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	aD = 9210462
	if R == aD {
		goto K
	}
	if R == 0 {
		goto L
	}
	S = R
	T = aD
M:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aE != bi {
		goto N
	}
	aF = 1
	if aE != 0 {
		S = S + aF
		T = T + aF
		goto M
	}
	r = 1
j:
	if r == 0 {
		e = c
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U == 0 {
		i = c
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if aG == 0 {
		i = c
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if aH == 0 {
		i = c
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aI = 8620173
	if V == aI {
		goto O
	}
	if V == 0 {
		goto P
	}
	W = V
	X = aI
Q:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aJ != bj {
		goto R
	}
	aK = 1
	if aJ != 0 {
		W = W + aK
		X = X + aK
		goto Q
	}
	s = 1
k:
	if s == 0 {
		i = c
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if aL == 0 {
		goto q
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if aM == 0 {
		goto q
	}
	t = aM
S:
	bk = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bk == 1 {
		goto T
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if aN != 0 {
		t = aN
		goto S
	}
q:
	aO = 0
U:
	bl = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	bm = Fn12885(m, bl, l1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	if bm != 0 {
		goto V
	}
	aP = c
W:
	i = aP
d:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bp = Fn12885(m, bo, l1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	if bp != 0 {
		goto X
	}
	aQ = i
Y:
	e = aQ
	goto c
v:
	if Z == 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aU != 1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ab = 8450371
	if u == ab {
		goto Z
	}
	if u == 0 {
		goto aa
	}
	v = u
	w = ab
ab:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ac != aV {
		goto ac
	}
	ad = 1
	if ac != 0 {
		v = v + ad
		w = w + ad
		goto ab
	}
	j = 1
l:
	if j == 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	x = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	ae = 9210462
	if x == ae {
		goto ad
	}
	if x == 0 {
		goto ae
	}
	y = x
	z = ae
af:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if af != aX {
		goto ag
	}
	ag = 1
	if af != 0 {
		y = y + ag
		z = z + ag
		goto af
	}
	k = 1
m:
	if k == 0 {
		goto a
	}
	Fn12449(m, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	Fn12410(m, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	e = 1
	goto c
Z:
	j = 1
	goto l
aa:
	j = 0
	goto l
ac:
	j = 0
	goto l
ad:
	k = 1
	goto m
ae:
	k = 0
	goto m
ag:
	k = 0
	goto m
b:
	return 0
w:
	l = 1
	goto f
x:
	l = 0
	goto f
z:
	l = 0
	goto f
A:
	n = 1
	goto g
B:
	n = 0
	goto g
D:
	n = 0
	goto g
ah:
	if d == 0 {
		e = c
		goto c
	}
	if l1 == d {
		goto ai
	}
	if l1 == 0 {
		goto aj
	}
	if d == 0 {
		goto ak
	}
	L = l1
	N = d
al:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ax != a9 {
		goto am
	}
	ay = 1
	if ax != 0 {
		L = L + ay
		N = N + ay
		goto al
	}
	h = 1
e:
	if h != 0 {
		goto an
	}
	az = c
ao:
	bc = *(*int32)(unsafe.Add(a, _consts[127]))
	m.T0[bc].(func(*base.Module, int32))(m, d)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	e = az
	goto c
h:
	goto ah
ap:
	if o == 0 {
		goto aq
	}
	g = d
	p = ao
ar:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch H {
	case 0:
		K = g
		goto n
	default:
		au = H
		av = p
	case 9, 10, 13, 32:
		goto as
	}
at:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(au)
	aw = 1
	g = g + aw
	p = av + aw
	goto ar
o:
	goto ap
n:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(a8)
	goto h
aq:
	f = d
r:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch aq {
	case 0:
		goto h
	default:
	case 9, 10, 13, 32:
		goto au
	}
	f = f + 1
	goto r
au:
	ar = aq
	G = f
av:
	switch ar & 255 {
	case 0:
		K = f
		goto n
	default:
	case 9, 10, 13, 32:
		goto aw
	}
	f = G
	goto r
aw:
	as = G + 1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	ar = a6
	G = as
	goto av
as:
	I = H
	J = p
ax:
	switch I & 255 {
	case 0:
		K = g
		goto n
	default:
		au = I
		av = J
		goto at
	case 9, 10, 13, 32:
	}
	at = J + 1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	I = a7
	J = at
	goto ax
ai:
	h = 1
	goto e
aj:
	h = 0
	goto e
ak:
	h = 0
	goto e
am:
	h = 0
	goto e
an:
	Fn12449(m, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	Fn12410(m, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	az = 1
	goto ao
G:
	q = 1
	goto i
H:
	q = 0
	goto i
J:
	q = 0
	goto i
K:
	r = 1
	goto j
L:
	r = 0
	goto j
N:
	r = 0
	goto j
O:
	s = 1
	goto k
P:
	s = 0
	goto k
R:
	s = 0
	goto k
T:
	aO = t
	goto U
V:
	aP = 1
	goto W
X:
	aQ = 1
	goto Y
}
func Fn13327(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, E, b, F, G, c, l, H, I, J, K, L, n, N, o, p int32
	var O, P, d, Q, q, R, S, T, f, g, r, s, U, h, V, W int32
	var i, X, Y, t, Z, aa, ab, ac, ad, ae, e int32
	var af, ag, u, v, w, ah, x, y, z, A, B, j, C, D int64
	_ = Z
	k = 0
	E = m.G0
	b = E - 16
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	af = *(*int64)(unsafe.Add(a, uint32(F)+360))
	if af == 0 {
		e = k
		goto b
	}
	ag = Fn16051(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	u = *(*int64)(unsafe.Add(a, uint32(c)+360))
	v = u - ag
	if uint64(v) <= uint64(u) {
		goto e
	}
	w = 0
f:
	if 15000000 < uint64(w) {
		e = k
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if l != 0 {
		goto g
	}
	n = 60000000
	N = *(*int32)(unsafe.Add(a, uint32(c)+368))
	o = N << 1
	if uint32(n) <= uint32(o) {
		goto h
	}
	p = o
i:
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = p
j:
	O = Fn13328(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O < 0 {
		goto k
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	ah = *(*int64)(unsafe.Add(a, uint32(d)+360))
	if ah != 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if q != 0 {
		goto m
	}
	f = d
	g = 1000000
n:
	*(*int32)(unsafe.Add(a, uint32(f)+368)) = g
	r = f
	s = g
o:
	x = Fn16051(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = x + base.I64_extend_i32_u(s)*1000
	if uint64(y) < uint64(x) {
		goto p
	}
	z = y
q:
	*(*int64)(unsafe.Add(a, uint32(r)+360)) = z
	h = 0
	if l0 == h {
		i = h
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if V != 0 {
		i = h
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i = W
c:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	A = *(*int64)(unsafe.Add(a, uint32(X)+360))
	B = A + 999
	if uint64(B) < uint64(A) {
		goto r
	}
	j = B
s:
	C = 1000000000
	D = base.I64_div_u_s(j, C)
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	Y = base.I32_div_u_s(base.I32_wrap_i64(j-D*C), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(Y)
	t = 0
	Z = Fn14237(m, i, 45, t, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if ab == 3 {
		goto t
	}
d:
	ad = Fn13965(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	e = ad
b:
	m.G0 = b + 16
	return e
a:
	return 0
e:
	w = v
	goto f
g:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	I = *(*int32)(unsafe.Add(a, uint32(c)+368))
	J = m.T0[l].(func(*base.Module, int32, int32) int32)(m, H, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	*(*int32)(unsafe.Add(a, uint32(L)+368)) = J
	goto j
h:
	p = n
	goto i
k:
	e = -1
	goto b
l:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+368))
	r = d
	s = Q
	goto o
m:
	R = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	f = T
	g = R
	goto n
p:
	z = -1
	goto q
r:
	j = -1
	goto s
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if ac != 0 {
		e = t
		goto b
	}
	goto d
	goto d
}
func Fn13574(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, f, s, t, u, b, v, w, x, g, y, z, A, B, C int32
	var D, E, h, F, G, H, d, I, J, K, i, L, N, O, P, Q int32
	var R, j, S, T, U, k, V, W, X, Y, l, c, Z, aa, n, ab int32
	var ac, ad, o, ae, af, ag, ah, ai, p, aj, e, ak, al int32
	_, _, _, _, _, _ = t, z, G, T, ac, ak
	if l1 == 0 {
		goto d
	}
	b = Fn14229(m, 23329300)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	B = Fn14237(m, b, 108, 3, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B <= 0 {
		goto f
	}
	switch l2 - 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	Fn14959(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn14960(m, 8987616, 208, 8830106)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 20, 124, j, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn14230(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return 0
d:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8987616, 177, 8830106)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 20, 786690, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn14230(m, 0)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		return 0
	}
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8987616, 183, 8830106)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 20, 524295, g, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn14230(m, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
f:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8987616, 188, 8830106)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 20, 524290, h, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn14230(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return 0
b:
	ak = Fn14230(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	return e
c:
	if c == 0 {
		goto i
	}
	o = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ae == o {
		goto j
	}
	p = o
k:
	Fn15598(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = p
	goto b
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	W = *(*int32)(unsafe.Add(a, uint32(k)+672))
	X = Fn16964(m, b, V, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	l = 524301
	c = X
	goto c
g:
	d = 0
	if l0 == d {
		e = d
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I != 0 {
		e = d
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4084))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4088))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(i)+672))
	O = Fn16148(m, b, J, K, L, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = 524297
	c = O
	goto c
i:
	Fn14959(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn14960(m, 8987616, 212, 8830106)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 20, l, n, n)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn14230(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return 0
j:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = Fn13573(m, af, c, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	p = ah
	goto k
}
func Fn13679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, u, b, v, w, k, x, c, y, z, f, d, l, A, n, e int32
	var g, B, C, D, E, F, G, H, I, o, p, J, K, h, L, N int32
	var O, P, Q, i, R, S, q, T, U, V, W, r, X, Y, Z, s int32
	var t, aa, ab int64
	j = 0
	u = m.G0
	b = u - 176
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = Fn13382(m, l0)
	a = m.M
	k = w & 255
	if uint32(k) <= 14 {
		goto e
	}
	c = j
f:
	y = Fn15109(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if c != 0 {
		goto g
	}
	s = j
h:
	m.G0 = b + 176
	return s
e:
	x = *(*int32)(unsafe.Add(a, uint32(v+k<<2)+840))
	c = x
	goto f
a:
	return 0
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(f)+672))
	if d != 0 {
		goto i
	}
	e = b
j:
	g = b + 112
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(g))) = t
	B = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = B
	aa = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(e))) = ab
	C = Fn13530(m, l0, b+112, 64, b+40)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E)+116))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if G == l1 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if H != 0 {
		goto l
	}
c:
	i = l0 + 1272
d:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(f)+672))
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	T = Fn15495(m, R, S, y, b, i, q, b+112, q, l3, 128, b+44)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto b
	}
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14960(m, 8986401, 314, 8972025)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
m:
	r = 0
	Fn13931(m, l0, 80, 786691, r, r)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	Fn15844(m, b+48, 64)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	s = Z
	goto h
i:
	l = 0
	if d == l {
		n = l
		goto n
	}
	A = Fn27955(m, d)
	a = m.M
	n = A
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = 8549431
	e = b + 20
	goto j
k:
	i = l0 + 1336
	goto d
o:
	o = b + 48
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	K = *(*int32)(unsafe.Add(a, uint32(p)+672))
	h = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	N = Fn13674(m, J, K, c, l0+1528, 23324124, 8, h, h, o, L, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		i = o
		goto d
	}
	Fn14959(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn14960(m, 8986401, 117, 8884203)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto m
l:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if I != 0 {
		goto o
	}
	goto c
	goto c
}
func Fn13857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, c, y, z, h, i, A, B, j, k, C, l, n, D, E, o int32
	var F, G, H, p, I, J, q, r, s, b, K, t, L, N, u, O int32
	var d, g, P, Q, R, e, S, v, T, w, U, V, x, W int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(f) < 2 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	h = 2
	i = f - h
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + h
	if y|z<<8 != h {
		goto b
	}
	if uint32(i) < 2 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	j = 4
	k = f - j
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + j
	if k == 0 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = 5
	n = f - l
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + l
	if n == 0 {
		goto g
	}
b:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2053, 8625247)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	Fn13931(m, l0, 50, 353, o, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return 0
g:
	if C&255 != 0 {
		goto h
	}
	if l0 == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+2600))
	if q != 0 {
		b = q
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+596))
	if s != 0 {
		b = s
		goto e
	}
c:
	b = 0
e:
	if b != 0 {
		goto i
	}
	Fn14959(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2066, 8625247)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	u = 0
	Fn13931(m, l0, 50, 359, u, u)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		return 0
	}
a:
	return 0
h:
	Fn14959(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2059, 8625247)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = 0
	Fn13931(m, l0, 47, 352, p, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return 0
f:
	Fn14959(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2084, 8625247)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	x = 0
	Fn13931(m, l0, 50, 353, x, x)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return 0
j:
	d = 0
k:
	g = 0
	if b == g {
		e = g
		goto d
	}
	if d < 0 {
		e = g
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if P <= d {
		e = g
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q+d<<2)))
	e = R
d:
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if B<<8|A != S {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2604)) = e
	return 1
i:
	if b == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	t = K
n:
	if t <= 0 {
		goto f
	}
	goto j
m:
	t = -1
	goto n
l:
	v = d + 1
	if b == 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	w = T
p:
	if v < w {
		d = v
		goto k
	}
	goto f
o:
	w = -1
	goto p
}
func Fn13888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, w, x, y, o, i, p, z, q, A, T, B, r, s, f, U int32
	var C, D, E, b, F, V, G, g, j, H, W, X, c, k, Y, Z int32
	var aa, h, ab, I, t, J, K, L, N, l, u, n, O, P, Q, d int32
	var e, ac, ad, v, ae, R int32
	if l0 == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	if S != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+2600))
	if w != 0 {
		o = w
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if x == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+596))
	if y != 0 {
		o = y
		goto f
	}
b:
	o = 0
f:
	if o == 0 {
		goto i
	}
	i = 353
	p = 512
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(z) < 2 {
		d = p
		e = i
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	B = 2
	r = z - B
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	s = q + B
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	if A&1 != 0 {
		d = p
		e = i
		goto a
	}
	f = T<<8 | A
	if uint32(r) < uint32(f) {
		d = p
		e = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r - f
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + f
	if l0 == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if U != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+2600))
	if C != 0 {
		b = C
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if D == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+596))
	if E != 0 {
		b = E
		goto g
	}
c:
	b = 0
g:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2604)) = F
	if b == F {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	G = V
k:
	if f != 0 {
		goto l
	}
m:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	u = 1
	n = L - u
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	O = N + u
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	P = 352
	Q = 554
	if uint32(n) < uint32(l) {
		d = Q
		e = P
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n - l
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + O
	if l == n {
		R = u
		goto o
	}
	d = Q
	e = P
a:
	Fn14959(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	Fn14960(m, 8977694, d, 8625195)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	v = 0
	Fn13931(m, l0, 50, e, v, v)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	R = v
o:
	return R
i:
	return 1
j:
	G = -1
	goto k
l:
	g = G
	j = s
	H = f
p:
	if g <= 0 {
		t = g
		goto h
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	c = 0
q:
	k = 0
	if b == k {
		h = k
		goto e
	}
	if c < 0 {
		h = k
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if Y <= c {
		h = k
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+c<<2)))
	h = aa
e:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if W|X<<8 == ab {
		goto r
	}
	I = c + 1
	if g != I {
		c = I
		goto q
	}
	t = g
h:
	J = 2
	K = H - J
	if K != 0 {
		g = t
		j = j + J
		H = K
		goto p
	}
	goto m
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+2604)) = h
	t = c
	goto h
n:
	d = 548
	e = i
	goto a
d:
	return 0
}
func Fn13956(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, c, d, k, l, n, t, u, v, o, w, p, x, y, e, z int32
	var A, B, C, f, D, E, F, G, g, H, q, I, J, r, K, L int32
	var N, O, P, Q, h, R, i, S, T, j, U, b int32
	s = m.G0
	c = s - 16
	m.G0 = c
	d = 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if l&171 == 0 {
		b = d
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)+16))
	t = Fn13977(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = Fn13424(m, t, c+12, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if o != 0 {
		goto f
	}
g:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8975438, 4410, 8695759)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = 0
	Fn13931(m, l0, 40, 221, e, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = e
b:
	m.G0 = c + 16
	return b
h:
	if n&65 == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if A == 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8975438, 4416, 8695759)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = 0
	Fn13931(m, l0, 40, 169, f, f)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		b = f
		goto b
	}
a:
	return 0
f:
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p&l != 0 {
		goto h
	}
	goto g
c:
	if n&2 == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+932))
	if E != 0 {
		goto d
	}
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8975438, 4421, 8695759)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = 0
	Fn13931(m, l0, 80, 786691, g, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	b = g
	goto b
d:
	if p&8 == 0 {
		b = d
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	I = *(*int32)(unsafe.Add(a, uint32(q)+668))
	if I != 0 {
		b = d
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)+672))
	r = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+20)))
	if L&8 == 0 {
		i = r
		goto e
	}
	N = Fn16731(m, J)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N&128 != 0 {
		i = r
		goto e
	}
	Fn14959(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn14960(m, 8987124, 4898, 8764798)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 20, 318, h, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	i = h
e:
	if i != 0 {
		b = d
		goto b
	}
	Fn14959(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn14960(m, 8975438, 4432, 8695759)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	j = 0
	Fn13931(m, l0, 40, 304, j, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	b = j
	goto b
}
func Fn14073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, f, g, o, p, q, r, s, d, e int32
	var c int32
	if l1 <= 0 {
		goto c
	}
	h = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	b = h & 255
	if 0 <= h {
		d = b
		e = 1
		goto b
	}
	if b&224 == 192 {
		goto d
	}
	if b&240 == 224 {
		goto e
	}
	if b&248 != 240 {
		goto f
	}
	if uint32(l1) < 4 {
		goto g
	}
	g = -3
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if o&192 != 128 {
		c = g
		goto a
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	if -65 < p {
		c = g
		goto a
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(l0)+3)))
	if -65 < q {
		c = g
		goto a
	}
	r = o<<12&258048 | b<<18&1835008
	if uint32(r-1114112) < 4293918720 {
		goto h
	}
	s = 63
	d = q&s | p&s<<6 | r
	e = 4
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	c = e
a:
	return c
c:
	return 0
d:
	if l1 == 1 {
		goto i
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if i&192 != 128 {
		goto j
	}
	j = b << 6 & 1984
	if uint32(j) < 128 {
		goto k
	}
	d = i&63 | j
	e = 2
	goto b
i:
	return -1
j:
	return -3
k:
	return -4
e:
	if uint32(l1) < 3 {
		goto l
	}
	k = -3
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if l&192 != 128 {
		c = k
		goto a
	}
	n = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	if -65 < n {
		c = k
		goto a
	}
	f = l<<6&4032 | b<<12&61440
	if uint32(f) < 2048 {
		goto m
	}
	if f&63488 != 55296 {
		goto n
	}
	return -2
l:
	return -1
m:
	return -4
n:
	d = f | n&63
	e = 3
	goto b
f:
	return -2
g:
	return -1
h:
	return -4
}
func Fn14630(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, b, O, P, y, f, l, Q, R, S, g, n, c, T, d, z int32
	var o, p, U, A, q, B, V, C, r, h, D, E, W, F, G, e int32
	var s, H, X, I, i, Y, Z, t, u, v, aa, ab, ac, J, K, ad int32
	var L, j, k, ae, af, w, ag, x int32
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = Fn14623(m, l1, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	if b == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	y = P
h:
	if y <= 0 {
		x = 1
		goto d
	}
	f = 0
i:
	l = 0
	if b == l {
		g = l
		goto c
	}
	if f < 0 {
		g = l
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if Q <= f {
		g = l
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R+f<<2)))
	g = S
c:
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = *(*int32)(unsafe.Add(a, uint32(g)+8))
	T = Fn27955(m, c)
	a = m.M
	d = Fn27943(m, c, 44, T+1)
	a = m.M
	if d == 0 {
		goto j
	}
	z = d + 1
	if d == c {
		goto k
	}
	o = 171
	p = 38
	U = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if U == 0 {
		j = o
		k = p
		goto b
	}
	A = d
l:
	q = A + 1
	B = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if uint32(B) <= 127 {
		goto m
	}
	C = 0
n:
	if C != 0 {
		A = q
		goto l
	}
	r = d - c
	h = c
o:
	D = 1
	E = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if uint32(E) <= 127 {
		goto p
	}
	F = 0
q:
	if F != 0 {
		r = r - D
		h = h + D
		goto o
	}
	G = d
	e = r
r:
	s = G - 1
	H = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if uint32(H) <= 127 {
		goto s
	}
	I = 0
t:
	if I != 0 {
		goto u
	}
	i = Fn15838(m, e+1, 8985847, 90)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if i == 0 {
		j = o
		k = p
		goto b
	}
	if e != 0 {
		goto v
	}
w:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(i+e))) = uint8(Z)
	t = q
	u = i
	v = i
e:
	aa = Fn16080(m, t, n, u)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15841(m, v, 8985847, 99)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if aa != 0 {
		goto x
	}
	j = 171
	k = 38
b:
	Fn14959(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn14960(m, 8985847, k, 8474613)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 13, j, w, w)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	x = w
d:
	return x
a:
	return 0
f:
	j = 172
	k = 32
	goto b
g:
	y = -1
	goto h
j:
	t = c
	u = n
	v = 0
	goto e
k:
	t = z
	u = n
	v = 0
	goto e
m:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[128]))))
	C = base.B2i32(8&V != 0)
	goto n
p:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[128]))))
	F = base.B2i32(8&W != 0)
	goto q
s:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[128]))))
	I = base.B2i32(8&X != 0)
	goto t
u:
	if h != s {
		G = s
		e = e - 1
		goto r
	}
	j = o
	k = p
	goto b
v:
	base.MemoryCopy(m, i, h, e)
	goto w
x:
	J = 1
	K = f + J
	if b == 0 {
		goto y
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	L = ad
z:
	if L <= K {
		x = J
		goto d
	}
	f = K
	goto i
y:
	L = -1
	goto z
}
func Fn15484(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, k, s, t, l, u, c, v, w, d, x, y, f, z, n int32
	var g, A, B, C, D, E, o, h, F, p, q, i, G, H, I, J int32
	var j, K, L, N, O, P, Q, R, S, T, U, V, e int32
	_, _ = G, S
	r = m.G0
	b = r - 32
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k&2048 != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v != 256 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if w == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if d != 0 {
		goto f
	}
c:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8978150, 511, 8717629)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 6, 134, f, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = f
b:
	m.G0 = b + 32
	return e
e:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8978150, 503, 8717629)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 6, 188, l, l)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		e = 0
		goto b
	}
a:
	return 0
f:
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n != 0 {
		goto g
	}
	g = 9355702
h:
	A = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if A == 0 {
		goto i
	}
	o = 0
	if k&512 == o {
		goto j
	}
	q = c
	i = o
k:
	G = Fn14963(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+24))
	J = *(*int32)(unsafe.Add(a, uint32(d)+96))
	j = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, I, l1, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if j != 0 {
		goto d
	}
	L = Fn14965(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto d
	}
	Fn14959(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn14960(m, 8978150, 533, 8717629)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	Fn14961(m, 6, 234, 8561219, b+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	S = Fn14966(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if i == 0 {
		goto l
	}
	Fn15645(m, i)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = j
	goto b
g:
	g = n
	goto h
i:
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8978150, 518, 8717629)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	Fn14961(m, 6, 237, 8561219, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = 0
	goto b
j:
	h = Fn15649(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if h != 0 {
		goto m
	}
	p = c
n:
	q = p
	i = h
	goto k
m:
	p = h
	goto n
l:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U | 2048
	e = j
	goto b
}
func Fn15514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var p, d, e, q, r, s, h, t, j, u, v, w, x, y, z, A int32
	var B, k, C, D, E, F, G, H, I, l, J, f, K, L, N, O int32
	var P, i, Q, R, S, g, T, U, V, W, X, Y, Z, aa, n, ab int32
	var ac, ad, o, ae, af, ag, b, c, ah, ai int32
	_, _ = L, R
	p = m.G0
	d = p - 96
	m.G0 = d
	e = Fn14072(m, 23348920, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	j = 0
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = Fn16077(m, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn15124(m, 2, w, 0, d+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = Fn16076(m, d+16, 80, E, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F <= 0 {
		goto e
	}
	f = Fn15078(m, l7, d+16, l8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	R = Fn14964(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = 0
	T = Fn15060(m, l0, f, g, g, l6)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		b = g
		c = f
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	X = Fn15097(m, l0, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X <= 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	o = 0
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, ad, o, o, l6, l7, l8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	b = af
	c = f
b:
	Fn15057(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn14126(m, e, 23348920)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		m.G0 = d + 96
		return b
	}
a:
	return 0
c:
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8988456, 128, 8419888)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 6, 114, h, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = 0
	c = h
	goto b
d:
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8988456, 135, 8419888)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 6, 124, k, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = 0
	c = j
	goto b
e:
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8988456, 143, 8419888)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 6, 107, l, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	b = 0
	c = j
	goto b
f:
	L = Fn14966(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn14960(m, 8988456, 151, 8419888)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 6, 107, i, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	b = 0
	c = i
	goto b
g:
	Fn14959(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn14960(m, 8988456, 160, 8419888)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 6, 122, n, n)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	b = g
	c = f
	goto b
}
func Fn15766(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, b, e, f, i, j, c, p, k, q, w, x, y, d, g, z int32
	var A, B, C, D, r, E, F, G, H, I, l, J, K, L, s, N int32
	var t, O, P, Q, n, R, S, T, U, u, V, o, h int32
	_ = T
	v = m.G0
	b = v - 16
	m.G0 = b
	e = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(f) <= uint32(e) {
		goto g
	}
	i = f
h:
	if f != 0 {
		goto i
	}
	j = 22
j:
	if j < i {
		h = e
		goto b
	}
	c = i
	p = e
k:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if q == k {
		d = k
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	x = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, w, c, b+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
l:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, g, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	F = m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, c, g, E, b+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if H != 0 {
		goto d
	}
	n = 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
o:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15993(m, l0, c, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if u < 0 {
		goto p
	}
	if u != 0 {
		goto q
	}
	o = 0
r:
	if c != j {
		c = c + 1
		p = o
		goto k
	}
	h = o
b:
	m.G0 = b + 16
	return h
g:
	i = e
	goto h
i:
	j = f
	goto j
a:
	return 0
m:
	Fn15993(m, l0, c, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = 0
	goto b
c:
	n = -1
	goto e
d:
	if d == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if I == 0 {
		goto f
	}
	l = d
s:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.T0[K].(func(*base.Module, int32, int32, int32, int32))(m, l0, l, g, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = l + 16
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N != 0 {
		l = s
		goto s
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if t == 0 {
		n = 1
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	P = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, c, g, O, b+12)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto o
	}
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	goto d
p:
	h = 0
	goto b
q:
	o = p
	goto r
}
func Fn15909(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, n, d, o, p, k, q, c, e, f, r, s, t, g, u, v int32
	var w, l, x, y, z, h, A, B, C, i, D, b int32
	j = 0
	n = m.G0
	d = n - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	if l0 == j {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c = 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == c {
		goto e
	}
	if l1 < 0 {
		goto c
	}
	if e != 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		b = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch u - 4 {
	case 0:
		goto f
	default:
	case 4:
		goto g
	}
	v = Fn15910(m, l0, d+12, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	b = v
a:
	m.G0 = d + 16
	return b
d:
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	Fn14960(m, 8977195, 476, 9191550)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	k = 0
	Fn14961(m, 15, 786690, k, k)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = j
		goto a
	}
b:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		b = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch r - 4 {
	case 0:
		goto h
	default:
	case 4:
		goto i
	}
	s = Fn15910(m, l0, d+12, 4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	b = s
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 8
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_s(l1)
	b = c
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	b = c
	goto a
c:
	if e == 3 {
		goto j
	}
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	Fn14960(m, 8977195, 537, 9191550)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	i = 0
	Fn14961(m, 15, 129, i, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	b = i
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 8
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(l1)
	b = c
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	b = c
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 8
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == 0 {
		b = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x == 8 {
		goto k
	}
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	Fn14960(m, 8977195, 533, 9191550)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	h = 0
	Fn14961(m, 15, 130, h, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	b = h
	goto a
k:
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_s(l1)
	b = c
	goto a
}
func Fn15975(m *base.Module, l0 int32) {
	a := m.M
	var i, j, k, e, l, f, n, o, p, b, q, r, s, g, t, u int32
	var c, v, w, x, h, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, d, N, O, P, Q, R, S, T, U, V, W, X int32
	_ = w
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto e
	}
	if l0 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = k - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	if e == 0 {
		goto f
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if V&1 == 0 {
		goto c
	}
	Fn15965(m, l0, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	X = m.G0
	m.G0 = X + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l&1 != 0 {
		goto g
	}
h:
	Fn15834(m, l0, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn14661(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15841(m, I, 8984816, 780)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15841(m, K, 8984816, 781)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if d != 0 {
		goto i
	}
j:
	Fn16460(m, d, 10122)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Fn16043(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn16043(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn16043(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15841(m, l0, 8984816, 787)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if f == 0 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if n&1 != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	m.T0[f].(func(*base.Module, int32))(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b != 0 {
		goto k
	}
l:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Fn15841(m, B, 8984816, 765)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
		D = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		E = D & 254
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(E)
		goto h
	}
a:
	return
k:
	q = Fn16044(m, 25696060, 9750)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[129]))
	if s == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[130]))
	if g != 0 {
		goto m
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn15841(m, z, 8984816, 760)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	goto l
m:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.B2i32(t == 1) == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u != 0 {
		goto n
	}
o:
	goto b
n:
	c = b
p:
	v = *(*int32)(unsafe.Add(a, _consts[131]))
	w = Fn15737(m, v, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = c + 8
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if y != 0 {
		c = h
		goto p
	}
	goto o
i:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 10121
	goto j
}
func Fn16176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, b, r, H, I, k, J, K, s, L, N, O, P, Q, R, S int32
	var T, h, U, V, W, t, X, u, Y, Z, aa, d, ab, l, c, ac int32
	var i, ad, ae, af, ag, v, ah, ai, aj, ak, al, am, n, an, ao, ap int32
	var aq, w, ar, f, as, at, x, au, y, g, j, z, A, av, B, aw int32
	var C, ax, ay, o, p, q, D, az, aA, E, F, e int32
	G = m.G0
	b = G - 80
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	s = b + 4
	if s != 0 {
		goto g
	}
h:
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if b != 0 {
		goto i
	}
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = Fn16077(m, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 162 {
		goto k
	}
	aj = Fn16175(m, l0, l1, l2, b+16, b+12, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn14960(m, 8980704, 348, 8971949)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 35, 109, n, n)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	e = n
c:
	m.G0 = b + 80
	return e
f:
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8980704, 321, 8971949)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 35, 108, k, k)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		e = k
		goto c
	}
a:
	return 0
g:
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	goto h
i:
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	goto j
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	w = b + 8
	if w != 0 {
		goto l
	}
m:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if f != at {
		e = 0
		goto c
	}
	x = b + 16
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = *(*int32)(unsafe.Add(a, uint32(au)+8))
	g = 0
	if f == g {
		goto n
	}
	if f != 1 {
		goto o
	}
	q = g
	D = g
p:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(x+q))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(y+q))))
	E = D | (az ^ aA)
q:
	F = E
r:
	e = base.B2i32(F == 0)
	goto c
s:
	Fn14573(m, h)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto e
k:
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	h = Fn14072(m, 23349120, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if h == 0 {
		goto t
	}
	u = b + 8
	Y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if u != 0 {
		goto u
	}
v:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = Fn16077(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	l = 0
	if d <= 987 {
		goto w
	}
	switch d - 1102 {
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
	switch d - 988 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	switch d - 1193 {
	case 0:
		goto D
	case 1:
		goto E
	default:
		i = l
	}
d:
	ad = Fn16175(m, l0, l1, l2, b+16, b+12, i)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto s
	}
	Fn14959(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn14960(m, 8980704, 341, 8971949)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 35, 109, v, v)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn14573(m, h)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	e = 0
	goto c
t:
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14960(m, 8980704, 334, 8971949)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 35, 524556, t, t)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = 0
	goto c
u:
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(u))) = Z
	goto v
b:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	i = ac
	goto d
E:
	c = 23372160
	goto b
D:
	c = 23372152
	goto b
A:
	c = 23372144
	goto b
z:
	c = 23372136
	goto b
y:
	c = 23372128
	goto b
x:
	c = 23372120
	goto b
C:
	c = 23372112
	goto b
B:
	c = 23372104
	goto b
F:
	c = 23372096
	goto b
G:
	c = 23372088
	goto b
H:
	c = 23372080
	goto b
I:
	c = 23372072
	goto b
J:
	c = 23372064
	goto b
K:
	c = 23372056
	goto b
w:
	switch d - 797 {
	case 0:
		goto K
	case 1:
		goto J
	case 2:
		goto I
	case 3:
		goto H
	case 4:
		goto G
	case 5, 6, 7, 8, 9, 10, 11, 12:
		i = l
		goto d
	case 13:
		goto F
	default:
	}
	if d == 163 {
		c = 23372048
		goto b
	}
	i = l
	goto d
l:
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	goto m
n:
	F = 0
	goto r
o:
	j = g
	z = g
L:
	A = x + j
	av = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	B = y + j
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	C = 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(A+C))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(B+C))))
	o = z | (av ^ aw) | (ax ^ ay)
	p = j + 2
	if f&-2 != p {
		j = p
		z = o
		goto L
	}
	if f&1 == 0 {
		E = o
		goto q
	}
	q = p
	D = o
	goto p
}
func Fn16469(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, c, h, i, F, n, j, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, o, p, q, b, g, r, k, U, s, t, u, v int32
	var w, x, V, l, y, z, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, d, A, aj, B, ak, al, am, e, C, D, an, f int32
	E = m.G0
	c = E - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 1
	h = l0 + 40
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto d
	}
	if i == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	n = F
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if n == 0 {
		goto k
	}
	if j != 0 {
		b = j
		goto l
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if H != 0 {
		goto m
	}
n:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = S
o:
	p = 0
	if o != 0 {
		f = p
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if q == 0 {
		goto p
	}
	b = q
l:
	g = 0
	if b == g {
		l = g
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r == 0 {
		l = g
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	s = 1
	t = r - s
	if t != 0 {
		goto q
	}
	w = s
	x = g
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w | base.B2i32(V != 0)
	l = U
e:
	d = l
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if A == 0 {
		goto g
	}
	if d == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, d, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
	Fn15950(m, h)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	e = B
s:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if C == 0 {
		f = e
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(D) < 2 {
		f = e
		goto b
	}
	if C == D {
		f = e
		goto b
	}
	Fn16468(m, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto c
t:
	m.G0 = c + 16
	return f
b:
	goto t
p:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if y == 0 {
		goto h
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = *(*int32)(unsafe.Add(a, uint32(y)+80))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, W, 10383, c+8, 9714, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto u
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aa == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = ab
	goto f
i:
	n = -1
	goto j
k:
	Fn16448(m, j)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		goto d
	}
a:
	return 0
m:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+84))
	L = m.T0[K].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if O != 0 {
		o = L
		goto o
	}
	goto n
q:
	u = t << 2
	if u != 0 {
		goto v
	}
w:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = base.B2i32(v < 3)
	x = v - 1
	goto r
v:
	base.MemoryCopy(m, k, k+4, u)
	goto w
h:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+24))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, ac, ad, ae)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = ah
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 1
	f = p
	goto b
g:
	Fn15950(m, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if d != 0 {
		e = d
		goto s
	}
	f = 0
	goto b
}
func Fn16573(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, b, f, g, c, t, u, v, h, w, x, y, i, j, z, A int32
	var B, C, D, k, E, F, l, G, n, H, I, J, o, K, p, d int32
	var L, N, O, q, P, Q, R, S, T, U, r, V, W, e int32
	s = m.G0
	b = s - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != 0 {
		goto d
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l != 0 {
		goto f
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p != 0 {
		goto h
	}
i:
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = U
c:
	m.G0 = b + 16
	return e
b:
	r = 0
	if l2 != 0 {
		e = r
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn16460(m, V, 9587)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = r
	goto c
d:
	g = 0
	c = Fn16756(m, g, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if x != 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y != 0 {
		goto l
	}
	i = 0
m:
	j = i
n:
	z = Fn16786(m, j, c, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto o
	}
	Fn15841(m, c, 8985915, 58)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto e
	}
a:
	return 0
j:
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8985915, 49, 9120316)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 34, 524301, h, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = g
	goto c
k:
	j = 8889473
	goto n
l:
	i = 8889473
	goto m
o:
	Fn15841(m, c, 8985915, 54)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8985915, 55, 9120316)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 34, 524299, k, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = Fn16745(m, 0, l, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if n != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
		goto g
	}
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8985915, 63, 9120316)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 34, 524299, o, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
h:
	d = Fn16791(m, 0, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if d == 0 {
		goto p
	}
	Q = Fn16786(m, 8718168, d, b+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto q
	}
	Fn15841(m, d, 8985915, 79)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto i
p:
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8985915, 72, 9120316)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 34, 524301, q, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
q:
	Fn15841(m, d, 8985915, 76)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, f, i, j, F, k, l, d, n, o, G, H, p, q, r, s int32
	var t, u int32
	var I, J, g, h, K, v, b, L, c, N, e, O, w, P, Q, x int64
	var R, y, S, z, T, A, U, B, V, C, W, D, X, Y, Z, aa int64
	var ab, ac, ad, ae int64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	f = l2
	i = l3
	j = E
	for {
		F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
		k = F ^ j&255
		l = l1 + k&15<<4
		I = *(*int64)(unsafe.Add(a, uint32(l)+8))
		J = *(*int64)(unsafe.Add(a, uint32(l)))
		d = 14
		g = J
		n = k
		h = I
		for {
			o = l1 + n&-16
			K = *(*int64)(unsafe.Add(a, uint32(o)+8))
			v = 4
			b = K ^ (g<<60 | int64(uint64(h)>>(uint(v)%64)))
			L = *(*int64)(unsafe.Add(a, uint32(o)))
			c = L ^ int64(uint64(g)>>(uint(v)%64))
			N = int64(*(*uint32)(unsafe.Add(a, uint32(base.I32_wrap_i64(h)&15<<2)+uint32(_consts[132]))))
			e = c ^ N<<32
			if base.B2i32(d == -1) == 0 {
				G = int32(*(*uint8)(unsafe.Add(a, uint32(f+d))))
				H = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
				p = G ^ H
				q = 15
				r = l1 + p&q<<4
				O = *(*int64)(unsafe.Add(a, uint32(r)+8))
				w = 4
				P = *(*int64)(unsafe.Add(a, uint32(r)))
				Q = int64(*(*uint32)(unsafe.Add(a, uint32(base.I32_wrap_i64(b)&q<<2)+uint32(_consts[132]))))
				d = d - 1
				g = P ^ int64(uint64(e)>>(uint(w)%64)) ^ Q<<32
				n = p
				h = O ^ (c<<60 | int64(uint64(b)>>(uint(w)%64)))
				continue
			}
			break
			break
		}
		*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(c)
		s = base.I32_wrap_i64(b)
		*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(s)
		x = 8
		R = int64(uint64(b) >> (uint(x) % 64))
		*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(R)
		y = 16
		S = int64(uint64(b) >> (uint(y) % 64))
		*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(S)
		z = 24
		T = int64(uint64(b) >> (uint(z) % 64))
		*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(T)
		A = 32
		U = int64(uint64(b) >> (uint(A) % 64))
		*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(U)
		B = 40
		V = int64(uint64(b) >> (uint(B) % 64))
		*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(V)
		C = 48
		W = int64(uint64(b) >> (uint(C) % 64))
		*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(W)
		D = 56
		X = int64(uint64(b) >> (uint(D) % 64))
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(X)
		Y = int64(uint64(c) >> (uint(x) % 64))
		*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(Y)
		Z = int64(uint64(c) >> (uint(y) % 64))
		*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(Z)
		aa = int64(uint64(c) >> (uint(z) % 64))
		*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aa)
		ab = int64(uint64(e) >> (uint(A) % 64))
		*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(ab)
		ac = int64(uint64(e) >> (uint(B) % 64))
		*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(ac)
		ad = int64(uint64(e) >> (uint(C) % 64))
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ad)
		ae = int64(uint64(e) >> (uint(D) % 64))
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ae)
		t = 16
		u = i - t
		if u != 0 {
			f = f + t
			i = u
			j = s
			continue
		}
		break
		break
	}
	return
}
func Fn17215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, b, h, L, i, j, k, N, O, P, Q, R, S, T, l, U int32
	var V, n, W, o, X, p, Y, q, Z, r, aa, s, ab, ac, ad, t int32
	var d, c, e, u, ae, v, f, af, w, ag, x, ah, y, ai, z, aj int32
	var A, ak, B, al, C, am, D, an, E, ao, F, ap, G, aq, H, ar int32
	var I, as, at, au, av, aw, ax, g int32
	var J, ay, az, aA, aB int64
	K = m.G0
	b = K - 80
	m.G0 = b
	h = -1
	if uint32(l2-16) < 4294967281 {
		g = h
		goto a
	}
	if uint32(l3-17) < 4294967280 {
		g = h
		goto a
	}
	base.MemoryFill(m, l0+72, int32(0), int32(80))
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1)) = J
	L = l3 << 4
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	i = b - l2
	if l2 != 0 {
		goto b
	}
c:
	j = 1
	k = i + 15
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	O = N | j
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(O)
	ay = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	Q = P & 192
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.T0[S].(func(*base.Module, int32, int32, int32))(m, b+48, b - -64, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	V = l ^ U
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(V)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	W = l ^ n
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(W)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	X = n ^ o
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(X)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	Y = o ^ p
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(Y)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	Z = p ^ q
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(Z)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+70)))
	aa = q ^ r
	*(*uint8)(unsafe.Add(a, uint32(b)+37)) = uint8(aa)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+71)))
	ab = r ^ s
	*(*uint8)(unsafe.Add(a, uint32(b)+38)) = uint8(ab)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	ad = s ^ ac
	*(*uint8)(unsafe.Add(a, uint32(b)+39)) = uint8(ad)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	d = b + 16 | int32(uint32(t&56)>>3)
	c = t & 7
	e = l0 + 120
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	ae = u << (uint(c) % 32)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(ae)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	f = 8 - c
	af = int32(int64(v<<(uint(c)%32)) | int64(int32(uint32(u)>>(uint(f)%32))))
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(af)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	ag = int32(int64(w<<(uint(c)%32)) | int64(int32(uint32(v)>>(uint(f)%32))))
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(ag)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	ah = int32(int64(x<<(uint(c)%32)) | int64(int32(uint32(w)>>(uint(f)%32))))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(ah)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	ai = int32(int64(y<<(uint(c)%32)) | int64(int32(uint32(x)>>(uint(f)%32))))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(ai)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	aj = int32(int64(z<<(uint(c)%32)) | int64(int32(uint32(y)>>(uint(f)%32))))
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(aj)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	ak = int32(int64(A<<(uint(c)%32)) | int64(int32(uint32(z)>>(uint(f)%32))))
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(ak)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	al = int32(int64(B<<(uint(c)%32)) | int64(int32(uint32(A)>>(uint(f)%32))))
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(al)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	am = int32(int64(C<<(uint(c)%32)) | int64(int32(uint32(B)>>(uint(f)%32))))
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(am)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	an = int32(int64(D<<(uint(c)%32)) | int64(int32(uint32(C)>>(uint(f)%32))))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(an)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	ao = int32(int64(E<<(uint(c)%32)) | int64(int32(uint32(D)>>(uint(f)%32))))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(ao)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	ap = int32(int64(F<<(uint(c)%32)) | int64(int32(uint32(E)>>(uint(f)%32))))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(ap)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	aq = int32(int64(G<<(uint(c)%32)) | int64(int32(uint32(F)>>(uint(f)%32))))
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(aq)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ar = int32(int64(H<<(uint(c)%32)) | int64(int32(uint32(G)>>(uint(f)%32))))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(ar)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	as = int32(int64(I<<(uint(c)%32)) | int64(int32(uint32(H)>>(uint(f)%32))))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(as)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	au = int32(int64(at<<(uint(c)%32)) | int64(int32(uint32(I)>>(uint(f)%32))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+135)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ax = av | int32(uint32(aw&int32(base.Ui32(int32(65280))>>(uint(c)%32)))>>(uint(8-c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+135)) = uint8(ax)
	g = j
a:
	m.G0 = b + 80
	return g
b:
	base.MemoryCopy(m, i+16, l1, l2)
	goto c
d:
	return 0
}
func Fn17922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var q, B, r, g, C, D, h, i, a, j, k, d, n, o, e, b int32
	var s, t, u, l, E, v, w, F, f, x, p, y, G, z, H, A int32
	var I int32
	q = 0
	B = m.G0
	r = 192
	g = B - r
	m.G0 = g
	C = Fn17933(m, g, r, l1, l2, l3)
	c = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	h = g
	i = q
c:
	a = 1
	j = l0 + i
	k = 2
	d = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	n = 6
	o = 7
	e = int32(*(*uint8)(unsafe.Add(c, uint32(h+a))))
	b = 31
	s = 30
	t = 28
	u = int32(uint32(d)>>(uint(n)%32))&a + int32(uint32(d)>>(uint(o)%32)) + e&a + e<<29>>(uint(b)%32) + e<<(uint(s)%32)>>(uint(b)%32) + e<<(uint(t)%32)>>(uint(b)%32)
	l = 3329
	E = u>>(uint(b)%32)&l + u
	*(*uint16)(unsafe.Add(c, uint32(j+k))) = uint16(E)
	v = 26
	w = d&a + d<<27>>(uint(b)%32) + d<<(uint(t)%32)>>(uint(b)%32) + d<<(uint(v)%32)>>(uint(b)%32) + int32(uint32(d)>>(uint(a)%32))&a + int32(uint32(d)>>(uint(k)%32))&a
	F = w>>(uint(b)%32)&l + w
	*(*uint16)(unsafe.Add(c, uint32(j))) = uint16(F)
	f = int32(*(*uint8)(unsafe.Add(c, uint32(h+k))))
	x = 3
	p = 4
	y = int32(uint32(f)>>(uint(x)%32))&a - int32(uint32(f)>>(uint(o)%32)) + int32(uint32(f)>>(uint(k)%32))&a + int32(uint32(f)>>(uint(p)%32))&a + f<<25>>(uint(b)%32) + f<<(uint(v)%32)>>(uint(b)%32)
	G = y>>(uint(b)%32)&l + y
	*(*uint16)(unsafe.Add(c, uint32(j+n))) = uint16(G)
	z = int32(uint32(e)>>5)&a - int32(uint32(e)>>(uint(o)%32)) + int32(uint32(e)>>(uint(p)%32))&a + int32(uint32(e)>>(uint(n)%32))&a - f&a + f<<(uint(s)%32)>>(uint(b)%32)
	H = z>>(uint(b)%32)&l + z
	*(*uint16)(unsafe.Add(c, uint32(j+p))) = uint16(H)
	if uint32(i) < 504 {
		h = h + x
		i = i + 8
		goto c
	}
	A = a
d:
	Fn15844(m, g, 192)
	c = m.M
	I = m.ExcPending
	if I == 0 {
		m.G0 = g + 192
		return A
	}
a:
	return 0
b:
	A = q
	goto d
}
func Fn18848(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, l, c, n, o, p, d, q, r, b, s, t, u, e, v int32
	var f, g, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, h, Y, Z int32
	var i int32
	if l0 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = Fn15371(m, j, k, 0, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if r&3 == 0 {
		h = c
		goto h
	}
	b = Fn15373(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w&-2 == 2 {
		goto c
	}
	x = Fn18699(m, c, b, f, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto f
	}
c:
	Fn15372(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	h = 0
h:
	i = h
j:
	return i
b:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	Z = Y | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(Z)
	i = c
	goto j
a:
	return 0
g:
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8975800, 707, 8687403)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 57, 524304, d, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto d
i:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8975800, 716, 8687403)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 524304, e, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch D {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	default:
		goto b
	}
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+72))
	B = Fn16289(m, z, b, A, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B <= 0 {
		goto c
	}
	goto f
m:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = Fn15339(m, T, c+9, b, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto b
	}
	goto c
n:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = Fn15370(m, P, c+9, b, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto c
	}
	goto b
l:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	K = J & 252
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	N = L | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+55)) = uint8(N)
	Fn15367(m, c+9, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
k:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	F = E & 248
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	H = G&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(H)
	Fn15340(m, c+9, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, s, b, t, u, v, h, w, x, y, z, A, d, B, i, j int32
	var C, D, E, F, G, H, I, k, e, c, l, J, K, n, L, o int32
	var p, q, N, O, P, Q, R, S, T, U, V, r, W, X, f int32
	var Y int64
	g = 0
	if l0 == g {
		f = g
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn15839(m, 32, 8975701, 68)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if x&3 != 0 {
		goto e
	}
f:
	f = b
b:
	return f
a:
	return 0
d:
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8975701, 491, 8687446)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 57, 524345, h, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if y == 0 {
		goto g
	}
	k = 16
	e = b + k
	c = l0 + k
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l != 0 {
		goto h
	}
	n = 0
i:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	o = 1
j:
	if o == 0 {
		goto k
	}
	Fn17068(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto f
g:
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8975701, 500, 8687446)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 57, 158, d, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i - j
	if j < i {
		f = d
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15848(m, C, D, 8975701, 93)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn15841(m, F, 8975701, 94)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn17068(m, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15841(m, b, 8975701, 97)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return 0
h:
	J = Fn15062(m, l)
	a = m.M
	if J != 0 {
		K = *(*int32)(unsafe.Add(a, uint32(c)+4))
		n = K
		goto i
	}
	o = 0
	goto j
k:
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p - q
	if p <= q {
		goto l
	}
c:
	Fn14959(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn14960(m, 8975701, 513, 8687446)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 57, 786691, r, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return 0
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15848(m, N, O, 8975701, 93)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn15841(m, Q, 8975701, 94)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn17068(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15841(m, b, 8975701, 97)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn19129(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, B, s, u, c, g, h, i, j, l, n, o, C, D, E, F int32
	var t, G, H, I, p, q, r, d, e, f, v, w, J, K, L, x int32
	var y, N, O, z, A, P, Q, k int32
	b = 0
	B = m.G0
	s = B - 16
	m.G0 = s
	if l0 == b {
		k = b
		goto b
	}
	if l1 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u == 0 {
		goto c
	}
	c = l1
	g = u
	h = b
	i = b
	j = b
	l = b
	n = b
	o = b
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch C - 99 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		p = h
		q = i
		r = j
		d = l
		e = n
		f = o
	case 16:
		goto k
	}
d:
	v = c + 20
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != 0 {
		c = v
		g = w
		h = p
		i = q
		j = r
		l = d
		n = e
		o = f
		goto h
	}
	if f == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)+44))
	K = Fn15914(m, f, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto g
	}
	k = 0
b:
	m.G0 = s + 16
	return k
c:
	k = 1
	goto b
e:
	Fn14959(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn14960(m, 8963622, t, 8613079)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	Fn14961(m, 57, 252, 8908320, s)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = 0
	goto b
l:
	if h == 0 {
		p = c
		q = i
		r = j
		d = l
		e = n
		f = c
		goto d
	}
	t = 68
	goto e
f:
	p = h
	q = i
	r = j
	d = l
	e = n
	f = o
	goto d
k:
	F = Fn27948(m, 8774342, g+1)
	a = m.M
	if F == 0 {
		goto l
	}
	goto f
j:
	E = Fn27948(m, 8553447, g+1)
	a = m.M
	if E != 0 {
		goto f
	}
	if i == 0 {
		p = h
		q = c
		r = j
		d = l
		e = c
		f = o
		goto d
	}
	t = 57
	goto e
i:
	D = Fn27948(m, 8553447, g+1)
	a = m.M
	if D != 0 {
		goto f
	}
	if j == 0 {
		p = h
		q = i
		r = c
		d = c
		e = n
		f = o
		goto d
	}
	t = 46
	goto e
a:
	return 0
g:
	if d == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if x != 0 {
		goto n
	}
	y = 2
o:
	N = Fn15914(m, d, y)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		k = 0
		goto b
	}
m:
	if e == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if z != 0 {
		goto p
	}
	A = 4
q:
	P = Fn15914(m, e, A)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto c
	}
	k = 0
	goto b
n:
	y = x
	goto o
p:
	A = z
	goto q
}
func Fn19249(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, A, s, u, b, g, h, i, j, l, n, o, B, C, D, E int32
	var t, F, G, H, p, q, r, d, e, f, v, w, x, y, z, I int32
	var J, K, L, N, O, P, k int32
	c = 0
	A = m.G0
	s = A - 16
	m.G0 = s
	if l0 == c {
		goto h
	}
	if l1 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u == 0 {
		goto c
	}
	b = l1
	g = u
	h = c
	i = c
	j = c
	l = c
	n = c
	o = c
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch B - 97 {
	case 0:
		goto j
	default:
		p = h
		q = i
		r = j
		d = l
		e = n
		f = o
	case 3:
		goto k
	case 13:
		goto l
	}
d:
	v = b + 20
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != 0 {
		b = v
		g = w
		h = p
		i = q
		j = r
		l = d
		n = e
		o = f
		goto i
	}
	if d != 0 {
		goto m
	}
n:
	if e == 0 {
		goto g
	}
	K = Fn15927(m, e, l0+284)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto g
	}
	k = 0
b:
	m.G0 = s + 16
	return k
h:
	k = 0
	goto b
c:
	k = 1
	goto b
e:
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8966238, t, 8613819)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	Fn14961(m, 57, 252, 8908320, s)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 0
	goto b
o:
	if h == 0 {
		p = b
		q = i
		r = j
		d = l
		e = n
		f = b
		goto d
	}
	t = 87
	goto e
f:
	p = h
	q = i
	r = j
	d = l
	e = n
	f = o
	goto d
l:
	E = Fn27948(m, 8808750, g+1)
	a = m.M
	if E == 0 {
		goto o
	}
	goto f
k:
	D = Fn27948(m, 8445567, g+1)
	a = m.M
	if D != 0 {
		goto f
	}
	if i == 0 {
		p = h
		q = b
		r = j
		d = l
		e = b
		f = o
		goto d
	}
	t = 63
	goto e
j:
	C = Fn27948(m, 8893004, g+1)
	a = m.M
	if C != 0 {
		goto f
	}
	if j == 0 {
		p = h
		q = i
		r = b
		d = b
		e = n
		f = o
		goto d
	}
	t = 52
	goto e
a:
	return 0
m:
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if y != 0 {
		goto p
	}
	z = x
q:
	I = Fn15929(m, d, z, y)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		k = x
		goto b
	}
	goto n
p:
	z = l0 + 24
	goto q
g:
	if f == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	O = Fn15914(m, f, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto c
	}
	k = 0
	goto b
}
func Fn19719(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, s, t, u, v, w, x, y, z, A, b, g, f, c, l int32
	var B, N, O, d, P, e, h, i, C, D, Q, n, o, E, F, G int32
	var H, p, I, j, k, R, S, J, T, K, U, L int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = 16
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = s
	u = q
	v = int32(uint32(s) >> (uint(r) % 32))
	w = l1 + 252
	x = int32(uint32(q) >> (uint(r) % 32))
	y = 3
	z = 5
	for {
		A = 65535
		b = t & A
		g = u & A
		f = v
		c = w
		l = x
		B = z
		for {
			N = *(*int32)(unsafe.Add(a, uint32(c-8)))
			O = *(*int32)(unsafe.Add(a, uint32(c)))
			d = l<<11 | int32(uint32(l)>>5) - (O + ((b^f)&g ^ b))
			P = *(*int32)(unsafe.Add(a, uint32(c-4)))
			e = g<<13 | int32(uint32(g)>>3) - (P + (d ^ (b^d)&f))
			h = f<<14 | int32(uint32(f)>>2) - (N + ((d^e)&b ^ e))
			i = 65535
			C = h & i
			D = 1
			Q = *(*int32)(unsafe.Add(a, uint32(c-12)))
			n = d & i
			o = b<<15 | int32(uint32(b)>>(uint(D)%32)) - (Q + (h&(n^-1) | d&e))
			E = o & i
			F = e & i
			G = c - 16
			H = B - D
			if H != 0 {
				b = E
				g = F
				f = C
				c = G
				l = n
				B = H
				continue
			}
			break
			break
		}
		p = y - 1
		if p != 0 {
			if p == 2 {
				I = 6
			} else {
				I = 5
			}
			j = 63
			k = 2
			R = *(*int32)(unsafe.Add(a, uint32(l1+h&j<<(uint(k)%32))))
			S = *(*int32)(unsafe.Add(a, uint32(l1+o&j<<(uint(k)%32))))
			J = 65535
			T = *(*int32)(unsafe.Add(a, uint32(l1+e&j<<(uint(k)%32))))
			K = d - T
			U = *(*int32)(unsafe.Add(a, uint32(l1+K&j<<(uint(k)%32))))
			t = o - U
			u = e - R
			v = (h - S) & J
			w = G
			x = K & J
			y = p
			z = I
			continue
		}
		break
		break
	}
	L = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F | n<<(uint(L)%32)
	*(*int32)(unsafe.Add(a, uint32(l0))) = E | C<<(uint(L)%32)
	return
}
func Fn20088(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, p, q, r, i, s, t, u, j, v, k, w, x, y, z, l int32
	var A, B, C, h, d, b, D, g, E, e, F, G, H, n, I, J int32
	var K, L, N, c, o, O int32
	var P int64
	f = 0
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < f {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if r != 0 {
		c = f
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if i != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = t + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if u != 0 {
		goto i
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if y&8 == 0 {
		goto j
	}
k:
	l = Fn19960(m, l0, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if l != 0 {
		e = l
		goto c
	}
l:
	B = Fn19961(m, l0, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	h = B
m:
	if h != 0 {
		e = h
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l1 == D {
		goto n
	}
o:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if g == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = d
	if d != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
e:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+28)))
	H = G&65520 | 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+28)) = uint16(H)
	n = 0
	P = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if P != 0 {
		c = n
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if I == 0 {
		c = n
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, _consts[133]))
	m.T0[L].(func(*base.Module, int32, int32, int32))(m, J, K, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	o = 0
q:
	O = m.G0
	m.G0 = O + 32
	return o
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = c
	goto q
g:
	if i&3 != 0 {
		c = f
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if s&8 != 0 {
		c = f
		goto a
	}
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = g
	goto e
c:
	switch e&255 - 10 {
	case 0, 3:
		goto r
	default:
		c = e
		goto a
	}
i:
	j = Fn19946(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if j != 0 {
		e = j
		goto c
	}
	k = 0
	w = Fn19958(m, l0, l1, k, k)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		h = w
		goto m
	}
b:
	return 0
j:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if z != 3 {
		goto l
	}
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	goto o
s:
	E = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if d == 0 {
		goto s
	}
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = 14037
	F = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e
	c = e
	goto a
}
func Fn20190(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, x, y, z, f, A, h, k, B, C, c, D, E, e, F, b int32
	var d, G, g, H, l, I, p, J, K, L, N, n, O, P, Q, R int32
	var S, T, U, i, r, q, s int32
	var V, t, W, u, j, X, v, Y, Z, w, aa int64
	o = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	y = *(*int32)(unsafe.Add(a, uint32(x)+52))
	z = *(*int32)(unsafe.Add(a, _consts[134]))
	f = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, y, l1, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if f == 0 {
		i = o
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	k = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if B != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = C
g:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 48
	E = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	e = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if F == 0 {
		c = e
		goto g
	}
	X = *(*int64)(unsafe.Add(a, uint32(h)+16))
	v = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = X + v
	Y = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = Y + v
	if e == 0 {
		i = o
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(e)+32))
	b = e
	w = Z
h:
	if w == 1 {
		goto i
	}
	p = Fn20186(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if p == 0 {
		goto j
	}
k:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if N&32 != 0 {
		goto l
	}
	Fn19910(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = p
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if r != 0 {
		goto m
	}
d:
	return i
a:
	return 0
f:
	V = *(*int64)(unsafe.Add(a, uint32(h)+16))
	t = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = V + t
	W = *(*int64)(unsafe.Add(a, uint32(k)+32))
	u = W + t
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = u
	b = k
	w = u
	goto h
c:
	aa = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aa - 1
	R = *(*int32)(unsafe.Add(a, uint32(d)+52))
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, _consts[133]))
	m.T0[T].(func(*base.Module, int32, int32, int32))(m, R, S, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = 0
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = l
	goto c
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if G&2 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b == H {
		goto n
	}
o:
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if l == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = g
	if g != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	goto o
q:
	I = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+41)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	if g == 0 {
		goto q
	}
	goto e
j:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	m.T0[K].(func(*base.Module, int32))(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto k
l:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(n)+144))
	*(*int32)(unsafe.Add(a, uint32(n)+144)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int32)(unsafe.Add(a, uint32(n)+128))
	*(*int32)(unsafe.Add(a, uint32(n)+128)) = P - 1
	i = p
	goto b
m:
	q = r
r:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = 1
	s = *(*int32)(unsafe.Add(a, uint32(q)+48))
	if s != 0 {
		q = s
		goto r
	}
	goto d
	goto d
}
func Fn20197(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, C, d, c, x, D, y, z, e, E, F, G, H, A, I int32
	var f, J, K int32
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	b = l1 + B
	g = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	h = g & 255
	if 0 <= g {
		d = b
		c = h
	} else {
		i = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
		j = h<<7&16256 | i&127
		if 0 <= i {
			d = b + 1
			c = j
		} else {
			k = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
			l = k&127 | j<<7
			if 0 <= k {
				d = b + 2
				c = l
			} else {
				n = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
				o = n&127 | l<<7
				if 0 <= n {
					d = b + 3
					c = o
				} else {
					p = int32(*(*int8)(unsafe.Add(a, uint32(b)+4)))
					q = p&127 | o<<7
					if 0 <= p {
						d = b + 4
						c = q
					} else {
						r = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
						s = r&127 | q<<7
						if 0 <= r {
							d = b + 5
							c = s
						} else {
							t = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
							u = t&127 | s<<7
							if 0 <= t {
								d = b + 6
								c = u
							} else {
								v = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
								w = v&127 | u<<7
								if 0 <= v {
									d = b + 7
									c = w
								} else {
									C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
									d = b + 8
									c = C&127 | w<<7
								}
							}
						}
					}
				}
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(c)
	x = d + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = x
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if uint32(c) <= uint32(D) {
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(c)
		y = x - l1 + c
		if y&65532 != 0 {
			z = y
		} else {
			z = 4
		}
		*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(z)
		return
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	G = *(*int32)(unsafe.Add(a, uint32(F)+40))
	H = base.I32_rem_u_s(E-e, G-4)
	A = e + H
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if I < A {
		f = e
	} else {
		f = A
	}
	*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(f)
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	K = J + f - l1 + 4
	*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(K)
	return
}
func Fn20228(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, c, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, e, B, f, C, D, E, F, d, g, G, H, I int32
	var J, K, L, N, O, P, Q int32
	var h int64
	_, _, _, _ = v, x, K, N
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != 0 {
		goto g
	}
h:
	return
g:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if c == 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(j) <= uint32(c) {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(k) <= uint32(c) {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(c) < uint32(n) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == 0 {
		goto j
	}
	B = Fn27955(m, e)
	a = m.M
	f = B + 1
	h = base.I64_extend_i32_u(f)
	if b != 0 {
		goto k
	}
	E = Fn19863(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = E
l:
	if d == 0 {
		goto e
	}
	if f == 0 {
		goto e
	}
	base.MemoryCopy(m, d, e, f)
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[135]))
	if G != 0 {
		goto m
	}
n:
	P = *(*int32)(unsafe.Add(a, _consts[136]))
	m.T0[P].(func(*base.Module, int32))(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	goto h
c:
	r = *(*int32)(unsafe.Add(a, _consts[135]))
	if r != 0 {
		goto o
	}
p:
	z = *(*int32)(unsafe.Add(a, _consts[136]))
	m.T0[z].(func(*base.Module, int32))(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if p == 0 {
		goto c
	}
	Fn19856(m, b, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
i:
	l = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	goto b
a:
	return
o:
	s = *(*int32)(unsafe.Add(a, _consts[137]))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 25702016
	w = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = w - t
	x = 25702052
	y = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = y - 1
	goto p
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	goto f
k:
	C = Fn19876(m, b, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = C
	goto l
m:
	H = *(*int32)(unsafe.Add(a, _consts[137]))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 25702016
	L = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = L - I
	N = 25702052
	O = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = O - 1
	goto n
}
func Fn20293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, b, q, r, s, t, u, v, e, f, w, x, y, z, A, B int32
	var C, D, E, F, G, H, I int32
	var J, K, L, N, d, g, h, i, j, k, l, n, O, c, o int64
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	b = l1 + p&63
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	switch q {
	case 0, 7:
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
	case 8:
		c = 0
		goto a
	case 9:
		goto j
	default:
	}
	A = Fn20265(m, l0, l1, l2, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	return A
a:
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c < o {
		goto k
	}
	if o < c {
		goto l
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+20)))
	if 2 <= uint32(E) {
		goto m
	}
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+26)) = uint8(H)
	I = int32(*(*int8)(unsafe.Add(a, uint32(l2)+22)))
	return I
d:
	O = int64(*(*int8)(unsafe.Add(a, uint32(b))))
	c = O
	goto a
c:
	y = Fn20265(m, l0, l1, l2, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	return y
j:
	c = 1
	goto a
i:
	d = *(*int64)(unsafe.Add(a, uint32(b)))
	g = 56
	h = 65280
	i = 40
	j = 16711680
	k = 24
	l = 4278190080
	n = 8
	c = d<<(uint(g)%64) | d&h<<(uint(i)%64) | (d&j<<(uint(k)%64) | d&l<<(uint(n)%64)) | (int64(uint64(d)>>(uint(n)%64))&l | int64(uint64(d)>>(uint(k)%64))&j | (int64(uint64(d)>>(uint(i)%64))&h | int64(uint64(d)>>(uint(g)%64))))
	goto a
h:
	J = int64(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	K = int64(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	L = int64(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	N = int64(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	x = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	c = J | (K<<16 | L<<24 | N<<8) | base.I64_extend_i32_u(w|x<<8)<<32
	goto a
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = 8
	c = base.I64_extend_i32_s(int32(uint32((e^base.I32_rotr(e, int32(16)))&-16711936)>>(uint(f)%32)) ^ base.I32_rotr(e, f))
	goto a
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	v = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	c = base.I64_extend_i32_s(t | (u<<8 | v<<16))
	goto a
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	s = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	c = base.I64_extend_i32_s(r | s<<8)
	goto a
b:
	return 0
k:
	C = int32(*(*int8)(unsafe.Add(a, uint32(l2)+24)))
	return C
l:
	D = int32(*(*int8)(unsafe.Add(a, uint32(l2)+25)))
	return D
m:
	F = Fn20265(m, l0, l1, l2, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	return F
}
func Fn20370(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, d, k, l, n, o, p, q, r, s, t, u, v, b int32
	var c, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, e int32
	var f, g int64
	_, _, _, _ = p, r, H, J
	Fn20375(m, l0+168)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if i != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	d = j - 8
	f = *(*int64)(unsafe.Add(a, uint32(d)))
	if 2 <= uint64(f) {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, _consts[135]))
	if k != 0 {
		goto g
	}
h:
	t = *(*int32)(unsafe.Add(a, _consts[136]))
	m.T0[t].(func(*base.Module, int32))(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 100
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l0 + 66
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if c == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(w) <= uint32(b) {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(x) <= uint32(b) {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(b) < uint32(z) {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = b
b:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = g
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	return
a:
	return
f:
	*(*int64)(unsafe.Add(a, uint32(d))) = f - 1
	goto c
g:
	l = *(*int32)(unsafe.Add(a, _consts[137]))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 25702016
	q = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = q - n
	r = 25702052
	s = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = s - 1
	goto h
d:
	D = *(*int32)(unsafe.Add(a, _consts[135]))
	if D != 0 {
		goto j
	}
k:
	L = *(*int32)(unsafe.Add(a, _consts[136]))
	m.T0[L].(func(*base.Module, int32))(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
e:
	B = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if B == 0 {
		goto d
	}
	Fn19856(m, c, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
i:
	y = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = b
	goto b
j:
	E = *(*int32)(unsafe.Add(a, _consts[137]))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 25702016
	I = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = I - F
	J = 25702052
	K = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = K - 1
	goto k
}
func Fn20497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, k, B, C, l, D, f, b, E, F, G, H, n, g, o, p int32
	var e, c, q, r, I, J, K, s, L, N, O, h, t, u, v, i int32
	var w, x, P, Q, R, d, y, z, j, S, T int32
	_ = B
	A = l3
	k = 0
	B = Fn20477(m, l0, 151, l1, k, k, l2, -7)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if 0 < l {
		goto c
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if 0 < b {
		goto e
	}
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(y)+120))
	if z != 0 {
		goto g
	}
	j = y
h:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(j)+27)))
	T = S | 2
	*(*uint16)(unsafe.Add(a, uint32(j)+27)) = uint16(T)
	return
b:
	return
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*uint16)(unsafe.Add(a, uint32(D+l*20-18))) = uint16(A)
	goto d
e:
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	if G != 0 {
		goto i
	}
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if b == 1 {
		goto k
	}
	g = n | 3
	o = 2
	if b == o {
		d = g
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if b != 3 {
		goto l
	}
	v = g
	i = o
m:
	w = int32(1) << (uint(i) % 32)
	x = int32(int64(v) | int64(w))
	P = *(*int32)(unsafe.Add(a, uint32(p+i<<4)+4))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+9)))
	if Q == 0 {
		d = x
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = int32(int64(R) | int64(w))
	d = x
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = d
	goto f
i:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = H | 1
	goto j
k:
	d = n | 1
	goto a
l:
	e = p + 52
	c = 2
	q = g
n:
	r = int32(1) << (uint(c) % 32)
	I = *(*int32)(unsafe.Add(a, uint32(e-16)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+9)))
	if J != 0 {
		goto o
	}
p:
	s = int32(2) << (uint(c) % 32)
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	if N != 0 {
		goto q
	}
r:
	h = int32(int64(s) | int64(int32(int64(r)|int64(q))))
	t = 2
	u = c + t
	if c-t != b&2147483646-4 {
		e = e + 32
		c = u
		q = h
		goto n
	}
	if b&1 == 0 {
		d = h
		goto a
	}
	v = h
	i = u
	goto m
o:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = int32(int64(K) | int64(r))
	goto p
q:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = int32(int64(O) | int64(s))
	goto r
g:
	j = z
	goto h
}
func Fn21000(m *base.Module, l0 int32) {
	a := m.M
	var f, k, l, n, c, g, o, p, h, q, b, r, d, i, s, t int32
	var j, u, e, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa int32
	_, _, _, _, _, _ = z, B, J, L, U, W
	f = 0
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < f {
		goto b
	}
	if l0 != 0 {
		goto c
	}
d:
	aa = m.G0
	m.G0 = aa + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 < n {
		goto e
	}
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b != 0 {
		goto g
	}
h:
	Q = *(*int32)(unsafe.Add(a, _consts[135]))
	if Q != 0 {
		goto i
	}
j:
	Y = *(*int32)(unsafe.Add(a, _consts[136]))
	m.T0[Y].(func(*base.Module, int32))(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto d
e:
	c = l0 + 40
	g = f
k:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn21000(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = g + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h < q {
		c = c + 4
		g = h
		goto k
	}
	goto f
a:
	return
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < r {
		goto l
	}
m:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e != 0 {
		goto n
	}
o:
	F = *(*int32)(unsafe.Add(a, _consts[135]))
	if F != 0 {
		goto p
	}
q:
	O = *(*int32)(unsafe.Add(a, _consts[136]))
	m.T0[O].(func(*base.Module, int32))(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto h
l:
	d = b + 12
	i = 0
r:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn21058(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = i + 1
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j < u {
		d = d + 4
		i = j
		goto r
	}
	goto m
n:
	v = *(*int32)(unsafe.Add(a, _consts[135]))
	if v != 0 {
		goto s
	}
t:
	D = *(*int32)(unsafe.Add(a, _consts[136]))
	m.T0[D].(func(*base.Module, int32))(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto o
s:
	w = *(*int32)(unsafe.Add(a, _consts[137]))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 25702016
	A = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = A - x
	B = 25702052
	C = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = C - 1
	goto t
p:
	G = *(*int32)(unsafe.Add(a, _consts[137]))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 25702016
	K = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = K - H
	L = 25702052
	N = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = N - 1
	goto q
i:
	R = *(*int32)(unsafe.Add(a, _consts[137]))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 25702016
	V = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = V - S
	W = 25702052
	X = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = X - 1
	goto j
}
func Fn21142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, aC, n, v, c, P, w, Q, R, S, d, x, T, U, V, y int32
	var W, j, X, o, Y, z, Z, aa, A, p, ab, ac, ad, ae, af, ag int32
	var aD, ah, e, aE, q, r, aF, ai, B, aj, ak, al, C, am, aG, an int32
	var ao, aH, aI, b, aJ, h, aK, aL, aM, k, l, D, s, aN, E, F int32
	var aO, aP, ap, aq, i, G, t, ar, aQ, as, at, aR, aS, aT, au, u int32
	var av, aw, H, I, ax, aU, J, ay, K, g, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, az, L, aA, a3 int32
	var f, N, aB int64
	O = 0
	aC = m.G0
	n = aC - 16
	m.G0 = n
	if O < l3 {
		goto e
	}
f:
	m.G0 = n + 16
	return
e:
	v = O
g:
	c = l2 + v
	P = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	w = P & 255
	if 0 <= P {
		q = w
		r = 1
		goto b
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	R = Q & 255
	if 0 <= Q {
		goto h
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if 0 <= S {
		goto i
	}
	d = n + 8
	x = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= x {
		goto j
	}
	T = 255
	U = x & T
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	y = V & T
	if 0 <= V {
		goto k
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	j = (W&127 | U<<14) & 2080895
	if 0 <= W {
		goto l
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	o = (y<<14 | X&127) & 2080895
	if 0 <= X {
		goto m
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	z = Y | j<<14
	Z = base.I32_extend8_s(Y)
	if 0 <= Z {
		goto n
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	A = aa&255 | o<<14
	p = o | j<<7
	if 0 <= aa {
		goto o
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	ac = ab&255 | z<<14
	if 0 <= ab {
		goto p
	}
	ae = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	af = ae&255 | A<<14
	ag = ac & 2080895
	if 0 <= ae {
		goto q
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	ah = 15
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(af<<8&532709120|(aD|ag<<(uint(ah)%32))) | base.I64_extend_i32_u(int32(uint32(Z)>>3)&ah|p<<4)<<32
	e = 9
a:
	aE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	q = aE & 2147483647
	r = e
b:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = aF + q
	B = ai - 2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	aj = r + v
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al <= 0 {
		goto c
	}
	C = ak + 4
	am = al
r:
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	if B != aG {
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ao)))
	aI = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	b = aH + aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = ai - aJ
	if uint32(h) <= 127 {
		goto t
	}
	if uint32(h) <= 16383 {
		goto u
	}
	f = base.I64_extend_i32_s(h)
	if uint64(f) <= 72057594037927935 {
		goto v
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(f)
	K = base.I32_wrap_i64(f)
	g = 128
	aV = int32(uint32(K)>>8) | g
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(aV)
	aW = int32(uint32(K)>>15) | g
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(aW)
	aX = int32(uint32(K)>>22) | g
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(aX)
	aY = base.I32_wrap_i64(int64(uint64(f)>>29)) | g
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(aY)
	aZ = base.I32_wrap_i64(int64(uint64(f)>>36)) | g
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(aZ)
	a0 = base.I32_wrap_i64(int64(uint64(f)>>43)) | g
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(a0)
	a1 = base.I32_wrap_i64(int64(uint64(f)>>50)) | g
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a1)
	a2 = base.I32_wrap_i64(int64(uint64(f)>>57)) | g
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a2)
	az = 9
w:
	L = az
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = B
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = a3 + L
c:
	if aj < l3 {
		v = aj
		goto g
	}
	goto f
h:
	q = w<<7&16256 | R
	r = 2
	goto b
i:
	q = R<<7&16256 | w<<14&2080768 | S
	r = 3
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(x) & 255
	e = 1
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(U<<7&16256 | y)
	e = 2
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(j | y<<7&16256)
	e = 3
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(o | j<<7)
	e = 4
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(z|o<<7) | base.I64_extend_i32_u(int32(uint32(j)>>18))<<32
	e = 5
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(A|z<<7&266354560) | base.I64_extend_i32_u(int32(uint32(p)>>18))<<32
	e = 6
	goto a
p:
	ad = 7
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ac&-266354561|A<<(uint(ad)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(p)>>11))<<32
	e = ad
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(af&-266354561|ag<<7) | base.I64_extend_i32_u(int32(uint32(p)>>4))<<32
	e = 8
	goto a
s:
	an = am - 1
	if an != 0 {
		C = C + 4
		am = an
		goto r
	}
	goto c
t:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(h)
	L = 1
	goto d
u:
	aK = h & 127
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aK)
	aL = int32(uint32(h)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aL)
	L = 2
	goto d
v:
	aM = m.G0
	k = aM - 16
	N = f
	l = 1
	D = k + 3
	s = 0
x:
	aN = base.I32_wrap_i64(N) | 128
	*(*uint8)(unsafe.Add(a, uint32(s+(k+6)))) = uint8(aN)
	E = 1
	F = s + E
	aB = int64(uint64(N) >> 7)
	if aB != 0 {
		N = aB
		l = l + E
		D = D + E
		s = F
		goto x
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(k)+6)))
	aP = aO & 127
	*(*uint8)(unsafe.Add(a, uint32(k)+6)) = uint8(aP)
	ap = l & 3
	aq = 0
	if 4 <= uint32(l) {
		goto y
	}
	av = s
	aw = aq
z:
	H = b + aw
	I = k + 6 + av
	ax = ap
A:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(aU)
	J = 1
	ay = ax - J
	if ay != 0 {
		H = H + J
		I = I - J
		ax = ay
		goto A
	}
B:
	az = F
	goto w
y:
	i = D
	G = aq
C:
	t = b + G
	ar = 3
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(i+ar))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aQ)
	as = 1
	at = 2
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(i+at))))
	*(*uint8)(unsafe.Add(a, uint32(t+as))) = uint8(aR)
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(i+as))))
	*(*uint8)(unsafe.Add(a, uint32(t+at))) = uint8(aS)
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(t+ar))) = uint8(aT)
	au = 4
	u = G + au
	if l&-4 != u {
		i = i - au
		G = u
		goto C
	}
	if ap == 0 {
		goto B
	}
	av = u ^ -1 + F
	aw = u
	goto z
}
func Fn21267(m *base.Module, l0 int32) {
	a := m.M
	var h, q, i, j, c, k, l, r, d, s, t, u, v, w, x, y int32
	var z, A, B, C, e, n, o, f, D, E, F, G, H, I, J, K int32
	var L, N, p, g, O, P, Q, R, S, T, U, V, W, X int32
	var b int64
	_, _, _, _, _, _ = w, y, H, J, S, U
	h = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == h {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 < j {
		goto c
	}
	f = i
d:
	D = *(*int32)(unsafe.Add(a, _consts[135]))
	if D != 0 {
		goto e
	}
f:
	L = *(*int32)(unsafe.Add(a, _consts[136]))
	m.T0[L].(func(*base.Module, int32))(m, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto g
	}
h:
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	return
c:
	c = 12
	k = h
	l = j
i:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(r+c)))
	if d != 0 {
		goto j
	}
	e = l
k:
	n = k + 1
	if n < e {
		c = c + 24
		k = n
		l = e
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == 0 {
		goto b
	}
	f = o
	goto d
j:
	s = *(*int32)(unsafe.Add(a, _consts[135]))
	if s != 0 {
		goto l
	}
m:
	A = *(*int32)(unsafe.Add(a, _consts[136]))
	m.T0[A].(func(*base.Module, int32))(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = C
	goto k
l:
	t = *(*int32)(unsafe.Add(a, _consts[137]))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = 25702016
		x = *(*int32)(unsafe.Add(a, _consts[138]))
		*(*int32)(unsafe.Add(a, _consts[138])) = x - u
		y = 25702052
		z = *(*int32)(unsafe.Add(a, _consts[139]))
		*(*int32)(unsafe.Add(a, _consts[139])) = z - 1
		goto m
	}
a:
	return
e:
	E = *(*int32)(unsafe.Add(a, _consts[137]))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 25702016
	I = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = I - F
	J = 25702052
	K = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = K - 1
	goto f
g:
	O = *(*int32)(unsafe.Add(a, _consts[135]))
	if O != 0 {
		goto n
	}
o:
	W = *(*int32)(unsafe.Add(a, _consts[136]))
	m.T0[W].(func(*base.Module, int32))(m, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto h
n:
	P = *(*int32)(unsafe.Add(a, _consts[137]))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 25702016
	T = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = T - Q
	U = 25702052
	V = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = V - 1
	goto o
}
func Fn21346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, C, d, n, o, g, k, l, p, D, q, e, h, r, E, s int32
	var i, t, F, u, G, H, v, w, j, I, x, J, K, L, N, f int32
	var O, y, P, Q, R, S, T, U, z, V, W, X, Y, Z, A, aa int32
	var ab, ac, ad, B, b int32
	c = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(c)
	if n == c {
		b = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+80))
	if o == -1 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 513
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	g = d + 8
	k = 1
	if g == 0 {
		goto d
	}
	l = g
	p = k
h:
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if D == -1 {
		goto i
	}
	e = Fn12023(m, g, k, base.I32_wrap_i64(int64(0)))
	a = m.M
	if e <= 0 {
		goto j
	}
	h = g
	r = k
k:
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if E == -1 {
		goto e
	}
	s = h + 6
	i = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if i&12288 == 0 {
		goto e
	}
	if i&4096 != 0 {
		goto l
	}
	t = int32(uint32(i)>>13) & 1
m:
	F = i | t
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(F)
e:
	u = r - 1
	if u != 0 {
		h = h + 8
		r = u
		goto k
	}
	j = e
f:
	if j < 0 {
		goto n
	}
	if j == 0 {
		goto o
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if T&114 != 0 {
		goto p
	}
	if l1 == 0 {
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if Z&8 == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if A != 0 {
		goto q
	}
g:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if ac <= 0 {
		goto b
	}
	Fn21452(m, l1, l0, 8778193, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
b:
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(B)
	b = B
a:
	m.G0 = d + 16
	return b
j:
	H = *(*int32)(unsafe.Add(a, _consts[44]))
	if H != 27 {
		goto r
	}
	v = 0
s:
	if e == -1 {
		goto t
	}
	w = e
u:
	j = w
	goto f
d:
	G = Fn22137(m, 0)
	a = m.M
	j = G
	goto f
i:
	q = p - 1
	if q != 0 {
		l = l + 8
		p = q
		goto h
	}
	goto d
l:
	t = 3
	goto m
r:
	v = e
	goto s
t:
	w = v
	goto u
n:
	if l1 == 0 {
		b = c
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if I&8 == 0 {
		b = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if x != 0 {
		goto v
	}
w:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if L <= 0 {
		b = c
		goto a
	}
	Fn21452(m, l1, l0, 8948300, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	b = c
	goto a
v:
	J = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if J <= 0 {
		b = c
		goto a
	}
	goto w
c:
	return 0
o:
	f = 1
	if l1 == 0 {
		b = f
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if O&8 == 0 {
		b = f
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if y != 0 {
		goto x
	}
y:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if R <= 0 {
		b = f
		goto a
	}
	Fn21452(m, l1, l0, 8778311, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	b = f
	goto a
x:
	P = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if P <= 0 {
		b = f
		goto a
	}
	goto y
p:
	if l1 == 0 {
		b = c
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if U&8 == 0 {
		b = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if z != 0 {
		goto z
	}
A:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if X <= 0 {
		b = c
		goto a
	}
	Fn21452(m, l1, l0, 8948258, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	b = c
	goto a
z:
	V = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if V <= 0 {
		b = c
		goto a
	}
	goto A
q:
	aa = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if aa <= 0 {
		goto b
	}
	goto g
	goto g
}
func Fn21513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, C, f, D, g, E, F, G, b, H, h, r, s, t, i, c int32
	var j, I, J, K, k, l, u, L, N, n, o, v, p, O, d, P int32
	var w, Q, x, R, S, T, y, z, A, B, U, V, W, e int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q != 0 {
		goto d
	}
e:
	f = 27
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = l2 + l4
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(D) < uint32(g+E) {
		e = f
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = *(*int32)(unsafe.Add(a, _consts[140]))
	b = m.T0[G].(func(*base.Module, int32, int32) int32)(m, 1, g+18)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if b == 0 {
		e = f
		goto a
	}
	h = b + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if l2 != 0 {
		goto f
	}
g:
	r = l2 + h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	if l4 != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	if F&1 != 0 {
		goto j
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = l + 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) < uint32(L) {
		goto l
	}
	n = l + 16
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(n) < uint32(o) {
		goto m
	}
	v = o
n:
	if o != 0 {
		goto o
	}
	p = n
p:
	O = *(*int32)(unsafe.Add(a, _consts[140]))
	d = m.T0[O].(func(*base.Module, int32, int32) int32)(m, p, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if d == 0 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = y
	A = y + 1
	B = d
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(B+z<<2))) = b
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g + U
	return 0
a:
	return e
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(q) <= uint32(C) {
		e = 27
		goto a
	}
	goto e
b:
	return 0
f:
	base.MemoryCopy(m, h, l1, l2)
	goto g
h:
	base.MemoryCopy(m, r, l3, l4)
	goto i
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t == 0 {
		goto c
	}
	i = s
	c = s
	j = t - 1
u:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[141]))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(J)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if K == 0 {
		goto c
	}
	k = 1
	if j != 0 {
		i = i + k
		c = c + k
		j = j - k
		goto u
	}
c:
	goto k
q:
	V = *(*int32)(unsafe.Add(a, _consts[142]))
	m.T0[V].(func(*base.Module, int32))(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	e = f
	goto a
l:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = l
	A = u
	B = N
	goto t
m:
	v = n
	goto n
o:
	p = v
	goto p
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = Q << 2
	if x != 0 {
		goto v
	}
w:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, _consts[142]))
	m.T0[S].(func(*base.Module, int32))(m, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto s
v:
	base.MemoryCopy(m, d, w, x)
	goto w
}
func Fn21686(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, d, x, j, k, l, n, y, z, c, o, e, A, b, B int32
	var C, D, E, F, G, p, H, q, I, r, J, s, f, K, L, t int32
	var u, N, O, v, w, P, g int32
	h = 2
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		g = h
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto e
	}
f:
	j = 1
	k = d + j
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != l {
		goto g
	}
	n = 0
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if y == z {
		goto i
	}
	c = k
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o != 0 {
		goto k
	}
	e = 0
l:
	A = *(*int32)(unsafe.Add(a, _consts[140]))
	b = m.T0[A].(func(*base.Module, int32, int32) int32)(m, j, c+l+e+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto m
	}
	if b == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+44)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+46)))
	p = F&-5 | G<<2
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(p)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+47)))
	q = H | p&-2
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(q)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	r = 1
	J = q&253 | I<<(uint(r)%32)
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	s = b + 23
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto b
	}
	if f == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s, K, f)
b:
	if c == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = b + L + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, t, N, u)
c:
	if e == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = b + O + c + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if w == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	base.MemoryCopy(m, v, P, w)
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	g = 0
a:
	return g
e:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	if x&16 == 0 {
		g = h
		goto a
	}
	goto f
g:
	n = k
	goto h
i:
	c = n
	goto j
k:
	e = o + 1
	goto l
m:
	return 0
n:
	return 27
}
func Fn21748(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, ab, b, ac, ad, t, d, ae, f, u, v, w, h, e, c, x int32
	var y, z, af, A, B, C, ag, ah, i, D, E, ai, j, k, F, aj int32
	var G, l, H, I, J, K, ak, L, N, O, al, am, n, P, Q, an int32
	var o, p, R, ao, S, q, T, ap, U, V, W, X, r, aq, Y, ar int32
	var as, at, Z, au, aa, av, aw, ax, ay, az, aA, s int32
	g = 0
	ab = m.G0
	b = ab - 48
	m.G0 = b
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1018)))
	if ac != 2 {
		h = g
		e = g
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ad == 0 {
		goto g
	}
	t = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	ae = Fn27955(m, d)
	a = m.M
	f = Fn27943(m, d, 47, ae+t)
	a = m.M
	if f == d {
		goto h
	}
	u = f - d
i:
	if f != 0 {
		goto j
	}
	v = 0
k:
	if f != 0 {
		goto l
	}
	w = 0
m:
	h = v
	e = w
c:
	c = l0 + 780
	x = 28
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+62)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[143]))))
	B = A & x
	C = *(*int32)(unsafe.Add(a, uint32(z+B<<2)))
	if C == y {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = B
	D = C
	E = y
o:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i+ag))))
	if ai == x {
		l = D
		goto d
	}
	j = 0
	k = (i + 1) & A
	F = *(*int32)(unsafe.Add(a, uint32(z+k<<2)))
	if F == j {
		l = j
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(k+ah))))
	G = E + 1
	if uint32(G&255) <= uint32(aj) {
		i = k
		D = F
		E = G
		goto o
	}
	l = j
d:
	H = l
p:
	if H != 0 {
		goto q
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2077)))
	if ap&64 != 0 {
		goto r
	}
	U = 9019544
s:
	V = U
t:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	if e != 0 {
		goto u
	}
	W = 9355702
v:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W
	if e != 0 {
		goto w
	}
	X = 9355702
x:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	r = Fn21620(m, 8557559, b+32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if r == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	Y = Fn21717(m, l0, l1, 8580213, b+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, _consts[142]))
	m.T0[as].(func(*base.Module, int32))(m, r)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if Y != 0 {
		s = Y
		goto e
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if Z == 33 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if au&8 == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if aa != 0 {
		goto z
	}
	ax = *(*int32)(unsafe.Add(a, _consts[144]))
	if ax <= 0 {
		goto a
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9019544
	ay = *(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	Fn21459(m, l0, 9005384, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
a:
	aA = 33
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(aA)
	s = 0
e:
	m.G0 = b + 48
	return s
g:
	h = g
	e = 0
	goto c
h:
	u = t
	goto i
j:
	v = u
	goto k
l:
	w = d
	goto m
n:
	H = 0
	goto p
q:
	I = 28
	J = 0
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+62)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[143]))))
	N = L & I
	O = *(*int32)(unsafe.Add(a, uint32(K+N<<2)))
	if O == J {
		goto B
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = N
	P = O
	Q = J
C:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(n+al))))
	if an == I {
		q = P
		goto f
	}
	o = 0
	p = (n + 1) & L
	R = *(*int32)(unsafe.Add(a, uint32(K+p<<2)))
	if R == o {
		q = o
		goto f
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(p+am))))
	S = Q + 1
	if uint32(S&255) <= uint32(ao) {
		n = p
		P = R
		Q = S
		goto C
	}
	q = o
f:
	T = q
D:
	V = T
	goto t
B:
	T = 0
	goto D
r:
	U = 9019365
	goto s
u:
	W = e
	goto v
w:
	X = 9298503
	goto x
b:
	return 0
y:
	s = 27
	goto e
z:
	av = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if av <= 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[144]))
	if 0 < aw {
		goto A
	}
	goto a
	goto a
}
func Fn21946(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bR, n, ar, a6, d, bS, bT, t, as, bU, at, au, a7, bV, a8, a9 int32
	var ba, av, aw, bW, ax, bb, ay, az, bc, bX, D, E, bY, K, F, bd int32
	var bZ, be, aA, aB, bf, L, N, O, q, bg, aC, b0, b1, bh, b2, b3 int32
	var P, bi, r, b4, e, aD, bj, Q, bk, aE, R, u, v, G, bl, bm int32
	var S, bn, aF, aG, aH, aI, T, aJ, bo, b5, U, b6, bp, c, aK, k int32
	var f, bq, br, h, g, b7, aL, V, bs, b8, aM, W, bt, b9, aN, X int32
	var bu, ca, bv, aO, aP, bw, Y, H, cb, aQ, Z, cc, aR, aa, cd, aS int32
	var ab, ce, bx, aT, by, ac, ad, w, x, y, cf, bz, bA, i, j, l int32
	var I, cg, aU, bB, aV, bC, z, A, ae, af, ag, bD, ah, bE, ai, aW int32
	var aX, aj, aY, aZ, bF, ch, o, ak, B, J, ci, s, C, a0, bG, a1 int32
	var al, am, an, bH, bI, cj, ao, bJ, ck, bK, cl, bL, cm, a2, a3, a4 int32
	var bM, ap, cn, co, a5, bN, b, cp, cq, bO, cr, bP, cs, p int32
	var aq, bQ, ct, cu int64
	_ = bS
	bR = m.G0
	n = bR - 16
	m.G0 = n
	ar = 22
	if uint32(l2) < 4 {
		p = ar
		goto c
	}
	a6 = l2 - 2
	d = l1 + 1
	bS = 9224232
	bT = m.G0
	t = bT - 32
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = aq
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = aq
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(t))) = aq
	as = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
	if as == 0 {
		goto w
	}
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if bU != 0 {
		goto x
	}
	az = 0
y:
	bc = az + 1
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(d+az))))
	if bX == as {
		az = bc
		goto y
	}
	D = bc - 1
m:
	if a6 != D {
		goto z
	}
	P = a6
	bi = ar
A:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(P+d))) = uint8(r)
	b4 = m.G0
	e = b4 - 16
	m.G0 = e
	switch int32(1) {
	case 0:
		goto B
	case 1:
		goto C
	default:
		b = -1
	}
a:
	m.G0 = e + 16
	if b != 1 {
		p = bi
		goto c
	}
	cp = Fn22108(m, 2, n, d, P+1)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto n
	}
	if cp == 0 {
		goto D
	}
	bP = P
E:
	cs = 93
	*(*uint8)(unsafe.Add(a, uint32(bP+d))) = uint8(cs)
	p = 0
c:
	m.G0 = n + 16
	return p
w:
	D = 0
	goto m
x:
	at = 9224233
	au = as
F:
	a7 = t + int32(uint32(au)>>3)&28
	bV = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = int32(int64(bV) | int64(a8<<(uint(au)%32)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if a9 != 0 {
		at = at + a8
		au = a9
		goto F
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ba == 0 {
		ay = d
		goto o
	}
	av = d
	aw = ba
G:
	bW = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(aw)>>3)&28)))
	if int32(uint32(bW)>>(uint(aw)%32))&1 == 0 {
		ay = av
		goto o
	}
	ax = av + 1
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bb != 0 {
		av = ax
		aw = bb
		goto G
	}
	ay = ax
o:
	D = ay - d
	goto m
z:
	E = d + D
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bY != 37 {
		p = ar
		goto c
	}
	K = 50
	F = E + 1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bd != K {
		goto H
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(E+2))))
	if bZ != 53 {
		L = K
		N = F
		goto h
	}
	be = E + 3
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if aA == 0 {
		L = K
		N = F
		goto h
	}
	if aA == 93 {
		L = K
		N = F
		goto h
	}
	aB = aA
	bf = be
I:
	if aB != 0 {
		L = aB
		N = bf
		goto h
	}
	p = 22
	goto c
h:
	O = L
	q = 0
J:
	if O&255 == 93 {
		goto p
	}
	if 14 < uint32(q) {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(q+n))) = uint8(O)
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(q+(N+1)))))
	if bg != 0 {
		O = bg
		q = q + 1
		goto J
	}
	p = 22
	goto c
H:
	aB = bd
	bf = F
	goto I
p:
	aC = 22
	if q == 0 {
		p = aC
		goto c
	}
	if O&255 != 93 {
		p = aC
		goto c
	}
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(q+n))) = uint8(b0)
	b1 = *(*int32)(unsafe.Add(a, _consts[148]))
	bh = m.T0[b1].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bh
	if bh == 0 {
		goto K
	}
	b3 = 93
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(b3)
	P = D
	bi = aC
	goto A
n:
	return 0
K:
	p = 7
	goto c
C:
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bQ
	*(*int64)(unsafe.Add(a, uint32(e))) = bQ
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if U == 0 {
		b = U
		goto a
	}
	if U == 58 {
		goto L
	}
	bp = d
M:
	c = bp
	aK = U
	k = r
	f = r
N:
	bq = 255
	br = aK & bq
	h = k + e
	if uint32((aK-48)&bq) < 10 {
		goto q
	}
	g = 0
	switch br - 46 {
	case 0:
		i = g
		j = c
		l = f
		goto b
	default:
		b = g
		goto a
	case 12:
		goto O
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto q
	}
B:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aD)
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bj == aD {
		b = aD
		goto a
	}
	Q = bj
	bk = r
	aE = l1 + 2
	R = r
	u = e
	v = r
P:
	if uint32((Q-48)&255) <= 9 {
		goto Q
	}
	aF = 0
	if Q&255 != 46 {
		b = aF
		goto a
	}
	if R == 0 {
		b = aF
		goto a
	}
	if v == 4 {
		b = aF
		goto a
	}
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(aG)
	aH = aG
	aI = u + 1
	T = v
	aJ = aG
r:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if bo != 0 {
		Q = bo
		bk = aH
		aE = aE + 1
		R = aJ
		u = aI
		v = T
		goto P
	}
	if T < 4 {
		b = 0
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b5
	b = 1
	goto a
Q:
	G = 0
	bl = bk & 255
	if base.B2i32(bl == G)&base.B2i32(R != G) != 0 {
		b = G
		goto a
	}
	bm = 255
	S = bl*10 + Q&bm - 48
	if uint32(bm) < uint32(S) {
		b = G
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(S)
	if R != 0 {
		aH = S
		aI = u
		T = v
		aJ = 1
		goto r
	}
	if 3 < v {
		b = G
		goto a
	}
	bn = 1
	aH = S
	aI = u
	T = v + bn
	aJ = bn
	goto r
i:
	ct = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(n))) = cu
	b = 1
	goto a
e:
	b = 0
	goto a
L:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if b6 != 58 {
		goto e
	}
	bp = l1 + 2
	goto M
j:
	if C != 0 {
		goto R
	}
	if s == 16 {
		goto i
	}
	goto e
S:
	s = k
	C = k + e
	goto j
f:
	if 14 < uint32(k) {
		goto e
	}
	ci = int32(uint32(B) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ci)
	*(*uint8)(unsafe.Add(a, uint32(h+1))) = uint8(B)
	s = k + 2
	C = J
	goto j
k:
	B = ak
	J = h
	goto f
b:
	if 12 < uint32(k) {
		b = i
		goto a
	}
	I = 0
	cg = m.G0
	aU = cg - 16
	*(*uint8)(unsafe.Add(a, uint32(aU)+12)) = uint8(I)
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bB == I {
		o = I
		goto d
	}
	aV = j + 1
	bC = I
	z = I
	A = aU + 12
	ae = r
	af = bB
T:
	if uint32((af-48)&255) <= 9 {
		goto U
	}
	ai = 0
	if ae == ai {
		o = ai
		goto d
	}
	if af != 46 {
		o = ai
		goto d
	}
	if z == 4 {
		o = ai
		goto d
	}
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+1)) = uint8(aW)
	aX = aW
	aj = z
	aY = A + 1
	aZ = aW
s:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if bF != 0 {
		aV = aV + 1
		bC = aX
		z = aj
		A = aY
		ae = aZ
		af = bF
		goto T
	}
	if aj < 4 {
		o = 0
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	*(*int32)(unsafe.Add(a, uint32(h))) = ch
	o = 1
d:
	if o == 0 {
		b = i
		goto a
	}
	s = k + 4
	C = l
	goto j
V:
	if by != 46 {
		b = g
		goto a
	}
	i = g
	j = H
	l = h
	goto b
g:
	if 14 < uint32(k) {
		goto e
	}
	cf = int32(uint32(w) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(cf)
	*(*uint8)(unsafe.Add(a, uint32(h+1))) = uint8(w)
	bz = k + 2
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bA != 0 {
		c = x
		aK = bA
		k = bz
		f = y
		goto N
	}
	s = bz
	C = y
	goto j
O:
	if f != 0 {
		b = g
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if Y == 0 {
		goto S
	}
	H = c + 1
	if uint32((Y-48)&255) < 10 {
		goto t
	}
	switch Y&255 - 46 {
	case 0:
		i = g
		j = H
		l = h
		goto b
	default:
		b = g
		goto a
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto t
	}
q:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[149]))))
	aL = b7 & 15
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if V == 0 {
		B = aL
		J = f
		goto f
	}
	if uint32((V-48)&255) < 10 {
		goto W
	}
	bs = 0
	switch V&255 - 46 {
	case 0:
		i = bs
		j = c
		l = f
		goto b
	default:
		b = bs
		goto a
	case 12:
		w = aL
		x = c + 2
		y = f
		goto g
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
W:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[149]))))
	aM = b8&15 | aL<<4
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if W == 0 {
		B = aM
		J = f
		goto f
	}
	if uint32((W-48)&255) < 10 {
		goto X
	}
	bt = 0
	switch W&255 - 46 {
	case 0:
		i = bt
		j = c
		l = f
		goto b
	default:
		b = bt
		goto a
	case 12:
		w = aM
		x = c + 3
		y = f
		goto g
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
X:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[149]))))
	aN = b9&15 | aM<<4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if X == 0 {
		B = aN
		J = f
		goto f
	}
	if uint32((X-48)&255) < 10 {
		goto Y
	}
	bu = 0
	switch X&255 - 46 {
	case 0:
		i = bu
		j = c
		l = f
		goto b
	default:
		b = bu
		goto a
	case 12:
		w = aN
		x = c + 4
		y = f
		goto g
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
Y:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[149]))))
	bv = ca&15 | aN<<4
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aO == 0 {
		B = bv
		J = f
		goto f
	}
	aP = 0
	if uint32((aO-48)&255) < 10 {
		b = aP
		goto a
	}
	bw = aO & 255
	if bw == 58 {
		goto Z
	}
	if bw == 46 {
		i = aP
		j = c
		l = f
		goto b
	}
	b = aP
	goto a
Z:
	w = bv
	x = c + 5
	y = f
	goto g
t:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[149]))))
	aQ = cb & 15
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if Z == 0 {
		ak = aQ
		goto k
	}
	if uint32((Z-48)&255) < 10 {
		goto u
	}
	switch Z&255 - 46 {
	case 0:
		i = g
		j = H
		l = h
		goto b
	default:
		b = g
		goto a
	case 12:
		goto aa
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto u
	}
l:
	w = ac
	x = ad
	y = h
	goto g
aa:
	ac = aQ
	ad = c + 3
	goto l
u:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[149]))))
	aR = cc&15 | aQ<<4
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if aa == 0 {
		ak = aR
		goto k
	}
	if uint32((aa-48)&255) < 10 {
		goto ab
	}
	switch aa&255 - 46 {
	case 0:
		i = g
		j = H
		l = h
		goto b
	default:
		b = g
		goto a
	case 12:
		goto ac
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
ab:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[149]))))
	aS = cd&15 | aR<<4
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ab == 0 {
		ak = aS
		goto k
	}
	if uint32((ab-48)&255) < 10 {
		goto v
	}
	switch ab&255 - 46 {
	case 0:
		i = g
		j = H
		l = h
		goto b
	default:
		b = g
		goto a
	case 12:
		goto ad
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto v
	}
ac:
	ac = aR
	ad = c + 4
	goto l
v:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[149]))))
	bx = ce&15 | aS<<4
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if aT == 0 {
		ak = bx
		goto k
	}
	if uint32((aT-48)&255) < 10 {
		b = g
		goto a
	}
	by = aT & 255
	if by != 58 {
		goto V
	}
	ac = bx
	ad = c + 6
	goto l
ad:
	ac = aS
	ad = c + 5
	goto l
U:
	ag = 0
	bD = bC & 255
	if ae&base.B2i32(bD == ag) != 0 {
		o = ag
		goto d
	}
	ah = af + bD*10 - 48
	if 255 < uint32(ah) {
		o = ag
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(ah)
	if ae != 0 {
		aX = ah
		aj = z
		aY = A
		aZ = 1
		goto s
	}
	if 3 < z {
		o = ag
		goto d
	}
	bE = 1
	aX = ah
	aj = z + bE
	aY = A
	aZ = bE
	goto s
R:
	if s == 16 {
		goto e
	}
	a0 = s + e - C
	if a0 <= 0 {
		goto i
	}
	bG = a0 & 3
	a1 = s + e
	if uint32(C-a1) <= 4294967292 {
		goto ae
	}
	a3 = 1
af:
	a4 = e - a3 + 16
	bM = bG
	ap = a1 - a3
ag:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(cn)
	co = 0
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(co)
	a5 = 1
	bN = bM - a5
	if bN != 0 {
		a4 = a4 - a5
		bM = bN
		ap = ap - a5
		goto ag
	}
	goto i
ae:
	al = -1
ah:
	am = al + e
	an = al + (a1 - 4)
	bH = 4
	bI = an + bH
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	*(*uint8)(unsafe.Add(a, uint32(am+16))) = uint8(cj)
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(ao)
	bJ = an + 3
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	*(*uint8)(unsafe.Add(a, uint32(am+15))) = uint8(ck)
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(ao)
	bK = an + 2
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	*(*uint8)(unsafe.Add(a, uint32(am+14))) = uint8(cl)
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(ao)
	bL = an + 1
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	*(*uint8)(unsafe.Add(a, uint32(am+13))) = uint8(cm)
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(ao)
	a2 = al - bH
	if a0&2147483644+a2 != -1 {
		al = a2
		goto ah
	}
	if bG == 0 {
		goto i
	}
	a3 = 0 - a2
	goto af
D:
	bO = Fn27955(m, d)
	a = m.M
	cr = 0
	*(*uint8)(unsafe.Add(a, uint32(d+bO+1))) = uint8(cr)
	bP = bO
	goto E
}
func Fn22081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var at, b, bm, au, c, bn, bo, bp, bq, br, bs, bt, h, i, j, av int32
	var bu, bv, bw, bx, d, k, l, n, aw, by, bz, bA, bB, e, o, p int32
	var q, ax, bC, bD, bE, bF, f, r, s, t, ay, bG, bH, bI, bJ, g int32
	var G, H, bK, az, I, J, bL, aA, K, L, bM, aB, N, O, bN, aC int32
	var u, v, aD, P, Q, aE, bO, bP, bQ, aF, aG, aH, aI, bR, R, w int32
	var x, aJ, S, T, aK, bS, bT, bU, aL, aM, aN, aO, bV, U, y, z int32
	var aP, V, W, aQ, bW, bX, bY, aR, aS, aT, aU, bZ, X, A, B, aV int32
	var Y, Z, aW, b0, b1, b2, aX, aY, aZ, a0, b3, aa, ab, ac, b4, a1 int32
	var ad, ae, b5, a2, C, D, a3, af, ag, a4, b6, b7, b8, a5, a6, a7 int32
	var a8, b9, ah, ai, aj, ca, a9, E, F, ba, ak, al, bb, cb, cc, cd int32
	var bc, bd, be, bf, ce, am, an, ao, bg, ap, aq, bh, bi, bj, ar, bk int32
	var as, bl int32
	if l2 != 0 {
		goto A
	}
	at = 520
B:
	b = l0 + at
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+77)))
	if l2 != 0 {
		goto C
	}
	au = 272
D:
	c = l1 + au
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+77)))
	if bm != bn {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if bo != bp {
		goto a
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if bq != br {
		goto a
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+78)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+78)))
	if (bs^bt)&15 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if h|i == 0 {
		d = 1
		goto b
	}
	j = 0
	if h == j {
		d = j
		goto b
	}
	if i == 0 {
		d = j
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if av != bu {
		d = j
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	bx = Fn27942(m, bv, bw, av)
	a = m.M
	d = base.B2i32(bx == 0)
b:
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if k|l == 0 {
		e = 1
		goto c
	}
	n = 0
	if k == n {
		e = n
		goto c
	}
	if l == 0 {
		e = n
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	by = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aw != by {
		e = n
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	bB = Fn27942(m, bz, bA, aw)
	a = m.M
	e = base.B2i32(bB == 0)
c:
	if e == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if o|p == 0 {
		f = 1
		goto d
	}
	q = 0
	if o == q {
		f = q
		goto d
	}
	if p == 0 {
		f = q
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ax != bC {
		f = q
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	bF = Fn27942(m, bD, bE, ax)
	a = m.M
	f = base.B2i32(bF == 0)
d:
	if f == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	s = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if r|s == 0 {
		g = 1
		goto e
	}
	t = 0
	if r == t {
		g = t
		goto e
	}
	if s == 0 {
		g = t
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if ay != bG {
		g = t
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(r)))
	bI = *(*int32)(unsafe.Add(a, uint32(s)))
	bJ = Fn27942(m, bH, bI, ay)
	a = m.M
	g = base.B2i32(bJ == 0)
e:
	if g == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if G == 0 {
		goto f
	}
	if H == 0 {
		goto f
	}
	bK = Fn27948(m, G, H)
	a = m.M
	az = base.B2i32(bK == 0)
E:
	if az == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if I == 0 {
		goto g
	}
	if J == 0 {
		goto g
	}
	bL = Fn27948(m, I, J)
	a = m.M
	aA = base.B2i32(bL == 0)
F:
	if aA == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if K == 0 {
		goto h
	}
	if L == 0 {
		goto h
	}
	bM = Fn27948(m, K, L)
	a = m.M
	aB = base.B2i32(bM == 0)
G:
	if aB == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N == 0 {
		goto i
	}
	if O == 0 {
		goto i
	}
	bN = Fn27948(m, N, O)
	a = m.M
	aC = base.B2i32(bN == 0)
H:
	if aC == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u == 0 {
		goto j
	}
	if v == 0 {
		goto j
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aD != 0 {
		goto I
	}
	aI = v
J:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	R = base.B2i32(bR == 0)
k:
	if R == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if w == 0 {
		goto l
	}
	if x == 0 {
		goto l
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aJ != 0 {
		goto K
	}
	aO = x
L:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	U = base.B2i32(bV == 0)
m:
	if U == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	z = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if y == 0 {
		goto n
	}
	if z == 0 {
		goto n
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aP != 0 {
		goto M
	}
	aU = z
N:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	X = base.B2i32(bZ == 0)
o:
	if X == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if A == 0 {
		goto p
	}
	if B == 0 {
		goto p
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aV != 0 {
		goto O
	}
	a0 = B
P:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	aa = base.B2i32(b3 == 0)
q:
	if aa == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ab == 0 {
		goto r
	}
	if ac == 0 {
		goto r
	}
	b4 = Fn27948(m, ab, ac)
	a = m.M
	a1 = base.B2i32(b4 == 0)
Q:
	if a1 == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ad == 0 {
		goto s
	}
	if ae == 0 {
		goto s
	}
	b5 = Fn27948(m, ad, ae)
	a = m.M
	a2 = base.B2i32(b5 == 0)
R:
	if a2 == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+36))
	D = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if C == 0 {
		goto t
	}
	if D == 0 {
		goto t
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if a3 != 0 {
		goto S
	}
	a8 = D
T:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	ah = base.B2i32(b9 == 0)
u:
	if ah == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ai == 0 {
		goto v
	}
	if aj == 0 {
		goto v
	}
	ca = Fn27948(m, ai, aj)
	a = m.M
	a9 = base.B2i32(ca == 0)
U:
	if a9 == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	F = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if E == 0 {
		goto w
	}
	if F == 0 {
		goto w
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ba != 0 {
		goto V
	}
	bf = F
W:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	am = base.B2i32(ce == 0)
x:
	if am == 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bg = 0
	if an == bg {
		goto y
	}
	if ao == 0 {
		goto y
	}
	ap = an
	aq = ao
	bh = bg
X:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	ar = bh | base.I32_extend8_s(bi^bj)
	if bj == 0 {
		as = ar
		goto z
	}
	bk = 1
	if bi != 0 {
		ap = ap + bk
		aq = aq + bk
		bh = ar
		goto X
	}
	as = ar
z:
	if as != 0 {
		goto a
	}
	bl = 1
Y:
	return bl
a:
	bl = 0
	goto Y
A:
	at = 616
	goto B
C:
	au = 352
	goto D
f:
	az = base.B2i32(G|H == 0)
	goto E
g:
	aA = base.B2i32(I|J == 0)
	goto F
h:
	aB = base.B2i32(K|L == 0)
	goto G
i:
	aC = base.B2i32(N|O == 0)
	goto H
j:
	R = base.B2i32(u|v == 0)
	goto k
I:
	P = u + 1
	Q = v
	aE = aD
Z:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[150]))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[150]))))
	if bO != bQ {
		goto aa
	}
	aF = 1
	aG = Q + aF
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aH != 0 {
		P = P + aF
		Q = aG
		aE = aH
		goto Z
	}
	aI = aG
	goto J
aa:
	R = 0
	goto k
l:
	U = base.B2i32(w|x == 0)
	goto m
K:
	S = w + 1
	T = x
	aK = aJ
ab:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[150]))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[150]))))
	if bS != bU {
		goto ac
	}
	aL = 1
	aM = T + aL
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aN != 0 {
		S = S + aL
		T = aM
		aK = aN
		goto ab
	}
	aO = aM
	goto L
ac:
	U = 0
	goto m
n:
	X = base.B2i32(y|z == 0)
	goto o
M:
	V = y + 1
	W = z
	aQ = aP
ad:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[150]))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[150]))))
	if bW != bY {
		goto ae
	}
	aR = 1
	aS = W + aR
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aT != 0 {
		V = V + aR
		W = aS
		aQ = aT
		goto ad
	}
	aU = aS
	goto N
ae:
	X = 0
	goto o
p:
	aa = base.B2i32(A|B == 0)
	goto q
O:
	Y = A + 1
	Z = B
	aW = aV
af:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[150]))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+uint32(_consts[150]))))
	if b0 != b2 {
		goto ag
	}
	aX = 1
	aY = Z + aX
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aZ != 0 {
		Y = Y + aX
		Z = aY
		aW = aZ
		goto af
	}
	a0 = aY
	goto P
ag:
	aa = 0
	goto q
r:
	a1 = base.B2i32(ab|ac == 0)
	goto Q
s:
	a2 = base.B2i32(ad|ae == 0)
	goto R
t:
	ah = base.B2i32(C|D == 0)
	goto u
S:
	af = C + 1
	ag = D
	a4 = a3
ah:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[150]))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+uint32(_consts[150]))))
	if b6 != b8 {
		goto ai
	}
	a5 = 1
	a6 = ag + a5
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if a7 != 0 {
		af = af + a5
		ag = a6
		a4 = a7
		goto ah
	}
	a8 = a6
	goto T
ai:
	ah = 0
	goto u
v:
	a9 = base.B2i32(ai|aj == 0)
	goto U
w:
	am = base.B2i32(E|F == 0)
	goto x
V:
	ak = E + 1
	al = F
	bb = ba
aj:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[150]))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[150]))))
	if cb != cd {
		goto ak
	}
	bc = 1
	bd = al + bc
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if be != 0 {
		ak = ak + bc
		al = bd
		bb = be
		goto aj
	}
	bf = bd
	goto W
ak:
	am = 0
	goto x
y:
	as = base.B2i32(an|ao != 0)
	goto z
}
func Fn22205(m *base.Module, l0 int32) {
	a := m.M
	var s, g, t, u, v, h, w, x, d, y, z, c, b, e, A, i int32
	var j, f, B, C, k, D, l, n, E, o, F, p, q, G, H, r int32
	var I, J, K int32
	_ = J
	s = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	g = s + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = g
	t = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	if uint32(g) < uint32(t) {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+436)))
	if u != 0 {
		goto e
	}
f:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if E&8 != 0 {
		goto b
	}
	o = 0
	Fn22204(m, l0, o, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if p&8 != 0 {
		goto b
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = p | q
	G = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = G | q
b:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if H != 1229209940 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+228)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	J = Fn22194(m, l0, I, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
a:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	h = v + 1
	if h != 0 {
		goto g
	}
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+437)))
	d = x + 1
	if uint32(d&255) <= 6 {
		goto i
	}
	n = d
j:
	*(*uint8)(unsafe.Add(a, uint32(l0)+437)) = uint8(n)
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	base.MemoryFill(m, w, int32(0), h)
	goto h
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	c = d
k:
	b = c & 255
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))))
	i = z + e + (A ^ -1)
	j = base.I32_div_u_s(i, e)
	if y&2 != 0 {
		goto d
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))))
	k = f + B + (C ^ -1)
	D = base.I32_div_u_s(k, f)
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = D
	if base.B2i32(uint32(f) <= uint32(k))&base.B2i32(uint32(e) <= uint32(i)) != 0 {
		goto d
	}
	l = c + 1
	if uint32(b) <= 5 {
		c = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = j
	n = l
	goto j
l:
	*(*uint8)(unsafe.Add(a, uint32(l0)+437)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = j
	return
d:
	goto l
c:
	return
}
func Fn22208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, x, y, h, i, z, j, A, B, k, C, D, E, l, F int32
	var n, G, H, I, e, o, p, c, q, r, d, s, J, K, L, t int32
	var f, u, g, v, N, O, P int32
	_ = C
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = x | 1
	Fn22187(m, l0, b+3, 13)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	i = 768
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if z&32 != 0 {
		goto b
	}
	j = base.B2i32(h&2048 == 0)
c:
	if j == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	B = Fn13275(m, A, b+3, 13)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = B
d:
	k = 0
	C = Fn22194(m, l0, k, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	l = E << 24
	if 0 <= l {
		goto e
	}
	Fn22165(m, l0, 8844989)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	j = base.B2i32(h&i != i)
	goto c
f:
	Fn22165(m, l0, 8844989)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	n = F << 24
	if n < 0 {
		goto f
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+440)) = uint8(e)
	o = 16
	p = 8
	c = I | H<<(uint(o)%32) | G<<(uint(p)%32) | l
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = c
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+776)) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+748)) = uint8(r)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+439)) = uint8(d)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+436)) = uint8(s)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	t = J | K<<(uint(o)%32) | L<<(uint(p)%32) | n
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = t
	if 7 <= uint32(d) {
		goto g
	}
	f = base.I32_wrap_i64(int64(base.Ui64(int64(1127008025379073)) >> (uint(base.I64_extend_i32_u(d)<<3) % 64)))
h:
	*(*uint8)(unsafe.Add(a, uint32(l0)+443)) = uint8(f)
	u = f * e
	*(*uint8)(unsafe.Add(a, uint32(l0)+442)) = uint8(u)
	g = u & 255
	if 8 <= uint32(g) {
		goto i
	}
	v = int32(uint32(g*c+7) >> 3)
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = v
	Fn22235(m, l0, l1, c, t, e, d, s, q, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.G0 = b + 16
	return 3
g:
	f = 1
	goto h
i:
	v = int32(uint32(g)>>3) * c
	goto j
}
func Fn22217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, d, x, e, i, y, j, k, z, l, A, B, n, o, C int32
	var p, f, D, E, q, F, c, r, G, s, H, g, I, t, u, J int32
	var K, L, v, N, O, P, h int32
	_ = N
	w = m.G0
	b = w - 528
	m.G0 = b
	if l2&1 != 0 {
		goto c
	}
	if 513 < uint32(l2) {
		goto c
	}
	d = int32(uint32(l2) >> 1)
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+424)))
	if d != x {
		goto c
	}
	if d != 0 {
		goto f
	}
g:
	f = 0
	D = Fn22194(m, l0, f, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		h = f
		goto d
	}
	q = b + 16
	F = m.G0
	c = F - 512
	m.G0 = c
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	if q == 0 {
		goto b
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+20)))
	if uint32((r-257)&65535) <= 65279 {
		goto h
	}
	s = r << 1 & 65534
	if s != 0 {
		goto i
	}
j:
	Fn22150(m, l0, l1, 8, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = Fn22185(m, l0, 512)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+172)) = g
	if g != 0 {
		goto k
	}
	Fn22167(m, l0, 8996929)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = c + 512
	h = 3
d:
	m.G0 = b + 528
	return h
c:
	v = 0
	N = Fn22194(m, l0, l2, v)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn22175(m, l0, 8891348)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = v
	goto d
f:
	e = b + 16
	i = d
l:
	Fn22187(m, l0, b+14, 2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	k = 768
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if z&32 != 0 {
		goto m
	}
	l = base.B2i32(j&2048 == 0)
n:
	if l == 0 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	B = Fn13275(m, A, b+14, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = B
o:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	o = 8
	C = n<<(uint(o)%32) | int32(uint32(n)>>(uint(o)%32))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(C)
	p = i - 1
	if p != 0 {
		e = e + 2
		i = p
		goto l
	}
	goto g
a:
	return 0
m:
	l = base.B2i32(j&k != k)
	goto n
h:
	Fn22167(m, l0, 8919111)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
i:
	base.MemoryCopy(m, c, q, s)
	goto j
k:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+20)))
	if t == 0 {
		goto e
	}
	u = t << 1
	if u == 0 {
		goto e
	}
	base.MemoryCopy(m, g, c, u)
e:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = J | 8
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K | 64
	goto b
}
func Fn22313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, x, e, y, z, A, B, f, g, h, d, C, D, E, F, G int32
	var i, j, c, k, l, u, H, b, I, J, K, n, o, p, L, q int32
	var N, r, O, s, P, Q, R, S, T, U, V, W, X, v, w int32
	if l4 <= 0 {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if t == 0 {
		} else {
			x = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			e = *(*int32)(unsafe.Add(a, uint32(x)+20))
			y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
			z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
			A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
			B = *(*int32)(unsafe.Add(a, uint32(l2)))
			f = l1
			g = l3
			h = l4
			for {
				d = g << 2
				C = *(*int32)(unsafe.Add(a, uint32(y+d)))
				D = *(*int32)(unsafe.Add(a, uint32(d+z)))
				E = *(*int32)(unsafe.Add(a, uint32(d+A)))
				F = *(*int32)(unsafe.Add(a, uint32(d+B)))
				G = *(*int32)(unsafe.Add(a, uint32(f)))
				i = D
				j = C
				c = G
				k = E
				l = F
				u = t
				for {
					H = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
					b = 2
					I = int32(*(*uint16)(unsafe.Add(a, uint32(c+b))))
					J = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
					K = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
					*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(K)
					n = -1
					o = 4095
					p = e + (H^n)&o<<(uint(b)%32)
					L = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[155])))
					q = e + (I^n)&o<<(uint(b)%32)
					N = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[156])))
					r = e + (J^n)&o<<(uint(b)%32)
					O = *(*int32)(unsafe.Add(a, uint32(r)))
					s = 16
					P = int32(uint32(L+(N+O)) >> (uint(s) % 32))
					*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(P)
					Q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[157])))
					R = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[158])))
					S = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[159])))
					T = int32(uint32(Q+(R+S)) >> (uint(s) % 32))
					*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(T)
					U = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[160])))
					V = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[161])))
					W = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[157])))
					X = int32(uint32(U+(V+W)) >> (uint(s) % 32))
					*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(X)
					v = u - 1
					if v != 0 {
						i = i + b
						j = j + b
						c = c + 8
						k = k + b
						l = l + b
						u = v
						continue
					}
					break
					break
				}
				w = 1
				if 2 <= h {
					f = f + 4
					g = g + w
					h = h - w
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, p, b, q, r, d, e, f, s, t, c, u, v, w, x, g int32
	var y, z, A, B, h, C, D, i, E, F, G, H, I, J, K, L int32
	var N, j, O, P, k, Q, l, R, n, S int32
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if uint32(r) <= uint32(q) {
		goto a
	}
	d = b + 32
	e = b + 20
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if t != 0 {
		goto e
	}
	c = 8
f:
	if uint32(f) < uint32(c) {
		goto g
	}
	g = f
h:
	if g != c {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if A == 0 {
		goto i
	}
	if h != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = D + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	E = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if uint32(E) <= uint32(i) {
		goto a
	}
l:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, l1, l2, l3, d, e, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if I != c {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if L == 0 {
		goto m
	}
	if j != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = P + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if uint32(k) < uint32(Q) {
		goto l
	}
a:
	S = m.G0
	m.G0 = S + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = 1
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.T0[v].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, l1, l2, l3, d, e, c)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(e)))
		g = x
		goto h
	}
b:
	return
c:
	if l == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = R - n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	goto a
i:
	l = base.B2i32(h == 0)
	goto c
j:
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = C + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto k
m:
	l = base.B2i32(j == 0)
	goto c
n:
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = O + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto o
}
func Fn22388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, p, b, q, r, d, e, f, s, t, c, u, v, w, x, g int32
	var y, z, A, B, h, C, D, i, E, F, G, H, I, J, K, L int32
	var N, j, O, P, k, Q, l, R, n, S int32
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if uint32(r) <= uint32(q) {
		goto a
	}
	d = b + 32
	e = b + 20
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if t != 0 {
		goto e
	}
	c = 8
f:
	if uint32(f) < uint32(c) {
		goto g
	}
	g = f
h:
	if g != c {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if A == 0 {
		goto i
	}
	if h != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = D + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	E = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if uint32(E) <= uint32(i) {
		goto a
	}
l:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, l1, l2, l3, d, e, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if I != c {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if L == 0 {
		goto m
	}
	if j != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = P + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if uint32(k) < uint32(Q) {
		goto l
	}
a:
	S = m.G0
	m.G0 = S + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = 1
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	m.T0[v].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, l1, l2, l3, d, e, c)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(e)))
		g = x
		goto h
	}
b:
	return
c:
	if l == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = R - n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	goto a
i:
	l = base.B2i32(h == 0)
	goto c
j:
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = C + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto k
m:
	l = base.B2i32(j == 0)
	goto c
n:
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = O + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto o
}
func Fn22390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, p, b, q, r, d, e, f, s, t, c, u, v, w, x, g int32
	var y, z, A, B, h, C, D, i, E, F, G, H, I, J, K, L int32
	var N, j, O, P, k, Q, l, R, n, S int32
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if uint32(r) <= uint32(q) {
		goto a
	}
	d = b + 32
	e = b + 20
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if t != 0 {
		goto e
	}
	c = 8
f:
	if uint32(f) < uint32(c) {
		goto g
	}
	g = f
h:
	if g != c {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if A == 0 {
		goto i
	}
	if h != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = D + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	E = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if uint32(E) <= uint32(i) {
		goto a
	}
l:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, l1, l2, l3, d, e, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if I != c {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if L == 0 {
		goto m
	}
	if j != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = P + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if uint32(k) < uint32(Q) {
		goto l
	}
a:
	S = m.G0
	m.G0 = S + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = 1
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.T0[v].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, l1, l2, l3, d, e, c)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(e)))
		g = x
		goto h
	}
b:
	return
c:
	if l == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = R - n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	goto a
i:
	l = base.B2i32(h == 0)
	goto c
j:
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = C + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto k
m:
	l = base.B2i32(j == 0)
	goto c
n:
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = O + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto o
}
func Fn22392(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, z, A, f, B, C, b, g, h, D, E, i, F, G, H, j int32
	var I, J, c, k, l, K, n, L, N, O, o, P, Q, d, p, q int32
	var r, R, S, s, T, U, V, t, W, X, e, u, v, Y, w, Z int32
	var aa, ab, x, ac, ad, ae int32
	y = l1
	z = m.G0
	m.G0 = z - 32
	A = m.G0
	if A < 0 {
		goto f
	}
	if 65534 <= uint32(l2) {
		goto g
	}
h:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + h
	D = 255
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = E - h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if i != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = m.T0[F].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 24
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	m.T0[I].(func(*base.Module, int32))(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k + l
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(y)
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = K - l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	if n != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 24
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	m.T0[P].(func(*base.Module, int32))(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p + q
	r = l2 + 2
	R = int32(uint32(r) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = S - q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
	if s != 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = 24
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	m.T0[W].(func(*base.Module, int32))(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = u + v
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(r)
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = Y - v
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
	if w != 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = 24
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	m.T0[ac].(func(*base.Module, int32))(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	ae = m.G0
	m.G0 = ae + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 11
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	m.T0[B].(func(*base.Module, int32))(m, l0)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto h
	}
a:
	return
}
func Fn22456(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, F, G, n, g, H, I, J, K, L, h, o, p, q, r, N int32
	var c, i, s, O, P, Q, R, S, T, t, j, u, v, w, U, x int32
	var y, k, z, V, W, X, Y, Z, A, l, B, d, e, f, C, aa int32
	var ab, D, E, ac, ad, ae, af, ag int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	n = G
	g = F
b:
	if g == 0 {
		goto c
	}
	h = n
	o = g
d:
	p = 1
	q = h + p
	r = o - p
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if N != 255 {
		goto e
	}
	x = r
	y = q
f:
	k = x
	z = y
g:
	if k != 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = m.T0[V].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = Y
	l = Z
j:
	B = 1
	d = l + B
	e = A - B
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if f == 255 {
		k = e
		z = d
		goto g
	}
	if f == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	D = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	if D != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = f
	return 1
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	h = L
	o = K
	goto d
a:
	return 0
n:
	return 0
e:
	c = r
	i = q
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	s = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	O = *(*int32)(unsafe.Add(a, uint32(s)+24))
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = O + 1
	if c != 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	t = S
	j = T
r:
	u = 1
	v = j + u
	w = t - u
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if U != 255 {
		c = w
		i = v
		goto o
	}
	x = w
	y = v
	goto f
p:
	t = c
	j = i
	goto r
q:
	return 0
h:
	A = k
	l = z
	goto j
i:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	C = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	aa = *(*int32)(unsafe.Add(a, uint32(C)+24))
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = aa + 2
	n = d
	g = e
	goto b
l:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = 116
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = f
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	m.T0[ae].(func(*base.Module, int32, int32))(m, l0, -1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = 0
	goto m
}
func Fn22509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, g, d, x, y, z, A, B, C, D, E, h, i, j, e, F int32
	var G, H, I, J, k, l, c, n, o, s, K, p, q, L, b, t int32
	var N, f, O, P, u, Q, R, S, T, U, v, w int32
	if l4 <= 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if r == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l0)+324))
			d = *(*int32)(unsafe.Add(a, uint32(l0)+456))
			x = *(*int32)(unsafe.Add(a, uint32(d)+32))
			y = *(*int32)(unsafe.Add(a, uint32(d)+28))
			z = *(*int32)(unsafe.Add(a, uint32(d)+24))
			A = *(*int32)(unsafe.Add(a, uint32(d)+20))
			B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
			C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			E = *(*int32)(unsafe.Add(a, uint32(l1)))
			h = l2
			i = l3
			j = l4
			for {
				e = h << 2
				F = *(*int32)(unsafe.Add(a, uint32(B+e)))
				G = *(*int32)(unsafe.Add(a, uint32(e+C)))
				H = *(*int32)(unsafe.Add(a, uint32(e+D)))
				I = *(*int32)(unsafe.Add(a, uint32(e+E)))
				J = *(*int32)(unsafe.Add(a, uint32(i)))
				k = G
				l = F
				c = J
				n = H
				o = I
				s = r
				for {
					K = int32(*(*int16)(unsafe.Add(a, uint32(n))))
					p = 4095
					q = int32(*(*int16)(unsafe.Add(a, uint32(o))))
					L = int32(*(*int16)(unsafe.Add(a, uint32(k))))
					b = 2
					t = L << (uint(b) % 32)
					N = *(*int32)(unsafe.Add(a, uint32(A+t)))
					f = 1
					O = int32(*(*uint16)(unsafe.Add(a, uint32(g+(p-(q+N))<<(uint(f)%32)))))
					*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(O)
					P = *(*int32)(unsafe.Add(a, uint32(y+t)))
					u = K << (uint(b) % 32)
					Q = *(*int32)(unsafe.Add(a, uint32(x+u)))
					R = int32(*(*uint16)(unsafe.Add(a, uint32(g+(p-(q+(P+Q)>>16))<<(uint(f)%32)))))
					*(*uint16)(unsafe.Add(a, uint32(c+b))) = uint16(R)
					S = *(*int32)(unsafe.Add(a, uint32(u+z)))
					T = int32(*(*uint16)(unsafe.Add(a, uint32(g+(p-(q+S))<<(uint(f)%32)))))
					*(*uint16)(unsafe.Add(a, uint32(c+4))) = uint16(T)
					U = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
					*(*uint16)(unsafe.Add(a, uint32(c+6))) = uint16(U)
					v = s - f
					if v != 0 {
						k = k + b
						l = l + b
						c = c + 8
						n = n + b
						o = o + b
						s = v
						continue
					}
					break
					break
				}
				w = 1
				if 2 <= j {
					h = h + w
					i = i + 4
					j = j - w
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, A, B, C, j, k, l, n, q, r, s, t, u, f, g, b int32
	var v, h, D, c, E, F, w, i, G, H, I, x, o, d, y, p int32
	var J, K, L, N, z int32
	if l4 <= 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = l2
	k = l3
	l = l4
b:
	n = j << 2
	q = *(*int32)(unsafe.Add(a, uint32(A+n)))
	r = *(*int32)(unsafe.Add(a, uint32(n+B)))
	s = *(*int32)(unsafe.Add(a, uint32(n+C)))
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	u = 0
	if e != 1 {
		goto c
	}
	d = t
	y = u
d:
	p = y << 1
	J = int32(*(*uint16)(unsafe.Add(a, uint32(s+p))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(J)
	K = int32(*(*uint16)(unsafe.Add(a, uint32(p+r))))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(K)
	L = int32(*(*uint16)(unsafe.Add(a, uint32(p+q))))
	N = 4095
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(N)
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(L)
e:
	z = 1
	if 2 <= l {
		j = j + z
		k = k + 4
		l = l - z
		goto b
	}
a:
	return
c:
	f = r
	g = q
	b = t
	v = u
	h = s
f:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(D)
	c = 2
	E = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(b+c))) = uint16(E)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	w = 4095
	*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(w)
	i = 4
	*(*uint16)(unsafe.Add(a, uint32(b+i))) = uint16(F)
	G = int32(*(*uint16)(unsafe.Add(a, uint32(h+c))))
	*(*uint16)(unsafe.Add(a, uint32(b+8))) = uint16(G)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(f+c))))
	*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(H)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(g+c))))
	*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(w)
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(I)
	x = b + 16
	o = v + c
	if e&-2 != o {
		f = f + i
		g = g + i
		b = x
		v = o
		h = h + i
		goto f
	}
	if e&1 == 0 {
		goto e
	}
	d = x
	y = o
	goto d
}
func Fn22514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, A, B, C, j, k, l, n, q, r, s, t, u, f, g, b int32
	var v, h, i, D, c, E, F, w, G, H, I, x, o, d, y, p int32
	var J, K, L, N, z int32
	if l4 <= 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = l2
	k = l3
	l = l4
b:
	n = j << 2
	q = *(*int32)(unsafe.Add(a, uint32(A+n)))
	r = *(*int32)(unsafe.Add(a, uint32(n+B)))
	s = *(*int32)(unsafe.Add(a, uint32(n+C)))
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	u = 0
	if e != 1 {
		goto c
	}
	d = t
	y = u
d:
	p = y << 1
	J = int32(*(*uint16)(unsafe.Add(a, uint32(s+p))))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(J)
	K = int32(*(*uint16)(unsafe.Add(a, uint32(p+r))))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(K)
	L = int32(*(*uint16)(unsafe.Add(a, uint32(p+q))))
	N = 4095
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(N)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(L)
e:
	z = 1
	if 2 <= l {
		j = j + z
		k = k + 4
		l = l - z
		goto b
	}
a:
	return
c:
	f = r
	g = q
	b = t
	v = u
	h = s
f:
	i = 4
	D = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	*(*uint16)(unsafe.Add(a, uint32(b+i))) = uint16(D)
	c = 2
	E = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(b+c))) = uint16(E)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	w = 4095
	*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(w)
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(F)
	G = int32(*(*uint16)(unsafe.Add(a, uint32(h+c))))
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(G)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(f+c))))
	*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(H)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(g+c))))
	*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(w)
	*(*uint16)(unsafe.Add(a, uint32(b+8))) = uint16(I)
	x = b + 16
	o = v + c
	if e&-2 != o {
		f = f + i
		g = g + i
		b = x
		v = o
		h = h + i
		goto f
	}
	if e&1 == 0 {
		goto e
	}
	d = x
	y = o
	goto d
}
func Fn22515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, A, B, C, j, k, l, n, q, r, s, t, u, f, g, b int32
	var v, h, D, i, E, F, w, c, G, H, I, x, o, d, y, p int32
	var J, K, L, N, z int32
	if l4 <= 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = l2
	k = l3
	l = l4
b:
	n = j << 2
	q = *(*int32)(unsafe.Add(a, uint32(A+n)))
	r = *(*int32)(unsafe.Add(a, uint32(n+B)))
	s = *(*int32)(unsafe.Add(a, uint32(n+C)))
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	u = 0
	if e != 1 {
		goto c
	}
	d = t
	y = u
d:
	p = y << 1
	J = int32(*(*uint16)(unsafe.Add(a, uint32(s+p))))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(J)
	K = int32(*(*uint16)(unsafe.Add(a, uint32(p+r))))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(K)
	L = int32(*(*uint16)(unsafe.Add(a, uint32(p+q))))
	N = 4095
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(N)
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(L)
e:
	z = 1
	if 2 <= l {
		j = j + z
		k = k + 4
		l = l - z
		goto b
	}
a:
	return
c:
	f = r
	g = q
	b = t
	v = u
	h = s
f:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(D)
	i = 4
	E = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(b+i))) = uint16(E)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	w = 4095
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(w)
	c = 2
	*(*uint16)(unsafe.Add(a, uint32(b+c))) = uint16(F)
	G = int32(*(*uint16)(unsafe.Add(a, uint32(h+c))))
	*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(G)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(f+c))))
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(H)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(g+c))))
	*(*uint16)(unsafe.Add(a, uint32(b+8))) = uint16(w)
	*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(I)
	x = b + 16
	o = v + c
	if e&-2 != o {
		f = f + i
		g = g + i
		b = x
		v = o
		h = h + i
		goto f
	}
	if e&1 == 0 {
		goto e
	}
	d = x
	y = o
	goto d
}
func Fn22516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, A, B, C, j, k, l, n, q, r, s, t, u, f, g, b int32
	var v, h, c, D, i, E, F, w, G, H, I, x, o, d, y, p int32
	var J, K, L, N, z int32
	if l4 <= 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = l2
	k = l3
	l = l4
b:
	n = j << 2
	q = *(*int32)(unsafe.Add(a, uint32(A+n)))
	r = *(*int32)(unsafe.Add(a, uint32(n+B)))
	s = *(*int32)(unsafe.Add(a, uint32(n+C)))
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	u = 0
	if e != 1 {
		goto c
	}
	d = t
	y = u
d:
	p = y << 1
	J = int32(*(*uint16)(unsafe.Add(a, uint32(s+p))))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(J)
	K = int32(*(*uint16)(unsafe.Add(a, uint32(p+r))))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(K)
	L = int32(*(*uint16)(unsafe.Add(a, uint32(p+q))))
	N = 4095
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(N)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(L)
e:
	z = 1
	if 2 <= l {
		j = j + z
		k = k + 4
		l = l - z
		goto b
	}
a:
	return
c:
	f = r
	g = q
	b = t
	v = u
	h = s
f:
	c = 2
	D = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	*(*uint16)(unsafe.Add(a, uint32(b+c))) = uint16(D)
	i = 4
	E = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(b+i))) = uint16(E)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	w = 4095
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(w)
	*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(F)
	G = int32(*(*uint16)(unsafe.Add(a, uint32(h+c))))
	*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(G)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(f+c))))
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(H)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(g+c))))
	*(*uint16)(unsafe.Add(a, uint32(b+8))) = uint16(w)
	*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(I)
	x = b + 16
	o = v + c
	if e&-2 != o {
		f = f + i
		g = g + i
		b = x
		v = o
		h = h + i
		goto f
	}
	if e&1 == 0 {
		goto e
	}
	d = x
	y = o
	goto d
}
func Fn22719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, K, g, r, L, s, N, O, h, i, P, e, c, j, t, b int32
	var u, Q, k, v, l, n, w, x, y, z, A, o, B, d, p, C int32
	var D, q, E, F, G, H, I, f, R int32
	J = m.G0
	m.G0 = J - 32
	K = m.G0
	if K < 0 {
		goto c
	}
	g = l2 << 7
	r = base.I32_div_u_s(int32(999999988), g)
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 999999989 <= uint32(g) {
		goto d
	}
e:
	if r < l3 {
		goto f
	}
	h = l3
g:
	*(*int32)(unsafe.Add(a, uint32(L)+80)) = h
	i = Fn22722(m, l0, l1, l3<<2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if l3 != 0 {
		goto h
	}
i:
	R = m.G0
	m.G0 = R + 32
	return i
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = 70
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	m.T0[N].(func(*base.Module, int32))(m, l0)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		goto e
	}
a:
	return 0
f:
	h = r
	goto g
h:
	e = l2 << 7
	c = 0
	j = h
j:
	t = l3 - c
	if uint32(j) < uint32(t) {
		goto k
	}
	b = t
l:
	u = Fn22721(m, l0, l1, g*b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if b == 0 {
		f = c
		goto b
	}
	k = b & 3
	if k == 0 {
		goto m
	}
	v = c + k
	l = i + c<<2
	n = u
	w = k
n:
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	x = n + e
	y = w - 1
	if y != 0 {
		l = l + 4
		n = x
		w = y
		goto n
	}
	z = v
	A = x
	o = v
	B = b & -4
o:
	if uint32(b) < 4 {
		f = z
		goto b
	}
	d = i + o<<2
	p = A
	C = 0 - o
	D = B
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	q = 4
	E = p + e
	*(*int32)(unsafe.Add(a, uint32(d+q))) = E
	F = E + e
	*(*int32)(unsafe.Add(a, uint32(d+8))) = F
	G = F + e
	*(*int32)(unsafe.Add(a, uint32(d+12))) = G
	H = C - q
	I = D - q
	if I != 0 {
		d = d + 16
		p = G + e
		C = H
		D = I
		goto p
	}
	f = 0 - H
b:
	if uint32(f) < uint32(l3) {
		c = f
		j = b
		goto j
	}
	goto i
k:
	b = j
	goto l
m:
	z = c
	A = u
	o = c
	B = b
	goto o
}
func Fn22859(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, h, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, b, x, y, z, A, B, C, D, E, F, G, c, H, I, J int32
	var K, L, N, O, P, Q, R, d, S, T, U, V, W, X, Y, Z int32
	var aa, e, ab int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < h {
		goto a
	}
	if 23 < uint32(l1) {
		goto b
	}
	switch l1 - 5 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	case 3:
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+56))
	U = m.T0[T].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+64))
	Y = m.T0[X].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aa {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+4))
	if e < U {
		goto b
	}
	if e <= Y {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
a:
	ab = m.G0
	m.G0 = ab + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if H == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+56))
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l0, 8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+64))
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, 8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < R {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if d < K {
		goto b
	}
	if P < d {
		goto b
	}
	goto a
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+172))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < B {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+168))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l0, z, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < G {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c <= 0 {
		goto b
	}
	if E < c {
		goto b
	}
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+172))
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < n {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+140))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+164))
	u = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, k, q, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < w {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b <= 0 {
		goto b
	}
	if u < b {
		goto b
	}
	goto a
c:
	return
}
func Fn23462(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, F, b, o, G, p, H, q, c, g, r, s, t, h, i, u int32
	var I, v, d, w, j, J, K, x, L, k, N, y, z, O, A, P int32
	var B, C, e, l, D, E, Q, R, S, T, n int32
	f = 0
	F = m.G0
	b = F - 16
	m.G0 = b
	if l1 == f {
		goto b
	}
	if l2 < 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if o != 0 {
		goto d
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if p != 0 {
		goto f
	}
g:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	if l2 == q {
		goto b
	}
	c = f
	g = f
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if c != 0 {
		goto i
	}
	h = 0
j:
	i = r + h<<4 + 16
	u = h
k:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	v = 1
	d = u + v
	switch I - v {
	case 0:
	default:
		i = i + 16
		u = d
		goto k
	case 4:
		goto l
	}
b:
	m.G0 = b + 16
	return
d:
	Fn26386(m, o)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto e
	}
a:
	return
f:
	Fn26386(m, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto g
m:
	if B <= 0 {
		goto b
	}
	e = l0 + 112
	l = 0
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+95)) = l
	D = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	if D&1 != 0 {
		goto n
	}
	E = D & 30
o:
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(E)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	Fn26371(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	Fn26371(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+232)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = n
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(r+c<<4)+12))
	if c < s {
		goto p
	}
	t = c
q:
	h = t
	goto j
p:
	t = s
	goto q
l:
	if d-1 <= -2 {
		goto b
	}
	w = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1+g<<2)))
	if j == w {
		k = w
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+16))
	x = m.T0[K].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if x != 0 {
		k = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7
	k = 0
c:
	Fn23458(m, l0, d, k, b+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if y == 0 {
		goto r
	}
	A = y
s:
	Fn26383(m, A, d, 1, b+12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = g + 1
	if base.B2i32(B <= 0)&base.B2i32(C < l2) != 0 {
		c = d
		g = C
		goto h
	}
	goto m
r:
	z = Fn26366(m, 15598, 15599, 0, b+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = z
	A = z
	goto s
n:
	E = 2
	goto o
}
func Fn23495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, y, b, d, c, i, l, n, z, j, k, A, o, B, C, p int32
	var q, D, r, s, E, F, t, u, g, G, H, I, J, v, w, K int32
	var L, x, h, f int32
	var N, O int64
	_ = K
	e = 0
	y = m.G0
	b = y - 96
	m.G0 = b
	d = e
	c = e
	i = e
	l = e
	n = e
d:
	if d != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if r < 0 {
		goto f
	}
	s = r >> 5
g:
	if s <= 0 {
		f = c
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	N = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn23494(m, b+16, b, l0, l2)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < E {
		f = c
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if g == -15 {
		goto h
	}
	if g < 0 {
		goto i
	}
	if uint32(t) < 65536 {
		goto j
	}
	x = 2
k:
	h = x + c
c:
	if 0 <= u {
		d = u
		c = h
		i = F
		l = g
		n = t
		goto d
	}
	f = h
b:
	m.G0 = b + 96
	return f
e:
	switch i {
	case 0:
	default:
		goto a
	case 2:
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if p < 0 {
		goto m
	}
	q = p >> 5
n:
	if d < q {
		goto a
	}
	f = c
	goto b
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if j < 0 {
		goto o
	}
	k = j >> 5
p:
	if uint32(k) <= uint32(d) {
		goto a
	}
	if d != k-1 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j&2 != 0 {
		goto q
	}
	o = A
r:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1+o))))
	if B != 39 {
		goto a
	}
	f = c
	goto b
o:
	k = z
	goto p
q:
	o = l0 + 6
	goto r
m:
	q = C
	goto n
f:
	s = D
	goto g
h:
	h = c + 1
	goto c
i:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	m.T0[H].(func(*base.Module, int32, int32, int32))(m, b+16, l1, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	v = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if v < 0 {
		goto t
	}
	w = v >> 5
u:
	K = Fn26647(m, b+16)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		h = w + c
		goto c
	}
s:
	return 0
t:
	w = J
	goto u
j:
	x = 1
	goto k
}
func Fn23584(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, d, o, e, p, f, g, q, h, r, i, s, j, t, u, k int32
	var v, w, l, x, y, z, A, B, b, c, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V int64
	_, _, _, _, _, _ = v, F, H, J, L, O
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	S = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = S
	d = 16
	Fn23429(m, l0+d, l1+d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 28
	Fn23429(m, l0+e, l1+e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 40
	base.MemoryCopy(m, l0+f, l1+f, int32(69))
	g = 112
	Fn23853(m, l0+g, l1+g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(l1)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = U
	h = 136
	Fn23743(m, l0+h, l1+h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 148
	Fn23860(m, l0+i, l1+i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 160
	Fn23860(m, l0+j, l1+j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = u
	V = *(*int64)(unsafe.Add(a, uint32(l1)+172))
	*(*int64)(unsafe.Add(a, uint32(l0)+172)) = V
	k = 184
	v = Fn25531(m, l0+k, l1+k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if l != 0 {
		goto c
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	if A != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = 0
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if b != 0 {
		goto g
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+236))
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = R
	*(*int32)(unsafe.Add(a, uint32(l1)+236)) = 0
	return
a:
	return
c:
	x = Fn23583(m, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn24872(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = -2147483648
	B = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = B
	*(*int64)(unsafe.Add(a, uint32(l1)+224)) = 0
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+2388))
	if c != 0 {
		goto i
	}
b:
	F = Fn23050(m, b+268)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23910368
	H = Fn26647(m, b+200)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn26647(m, b+136)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn26647(m, b+72)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn26647(m, b+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn24872(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto h
i:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.T0[D].(func(*base.Module, int32))(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23617(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, F, b, G, H, k, I, J, l, d, n, o, c, p, q, e int32
	var K, r, s, L, t, N, u, O, f, v, g, w, x, P, y, Q int32
	var R, S, T, z, A, h, B, C, U, D, V, W, i, E, X, Y int32
	var Z int32
	var aa int64
	j = 0
	F = m.G0
	b = F + -64
	m.G0 = b
	Fn23611(m, b, l1, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if aa != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn24872(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d <= l {
		goto b
	}
	n = d & 3
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 4 <= uint32(d) {
		goto e
	}
	v = j
f:
	g = o + v<<2
	w = n
g:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0 - P
	y = w - 1
	if y != 0 {
		g = g + 4
		w = y
		goto g
	}
b:
	Fn23595(m, b, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn23431(m, l0, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
h:
	S = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn24872(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < z {
		goto i
	}
j:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if X != 0 {
		goto k
	}
c:
	m.G0 = b - -64
	return
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	H = 17
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(H)
	k = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23903124
	goto h
e:
	c = o
	p = j
l:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = 0
	K = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = e - K
	r = 4
	s = *(*int32)(unsafe.Add(a, uint32(c+r)))
	L = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = e - L
	t = *(*int32)(unsafe.Add(a, uint32(c+8)))
	N = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = e - N
	u = *(*int32)(unsafe.Add(a, uint32(c+12)))
	O = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = e - O
	f = p + r
	if d&2147483644 != f {
		c = c + 16
		p = f
		goto l
	}
	if n == 0 {
		goto b
	}
	v = f
	goto f
i:
	A = 0
	h = A
	B = z
	C = A
m:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = *(*int32)(unsafe.Add(a, uint32(U+h)))
	if D != 0 {
		goto n
	}
	i = B
o:
	E = C + 1
	if E < i {
		h = h + 4
		B = i
		C = E
		goto m
	}
	goto j
n:
	Fn24872(m, D)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = W
	goto o
k:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25407(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn24336(m *base.Module, l0 int32) int32 {
	a := m.M
	var I, b, c, J, h, K, e, o, p, q, L, r, N, s, i, O int32
	var j, t, P, u, Q, R, v, S, w, T, U, V, W, X, Y, d int32
	var Z, k, aa, f, x, y, z, ab, A, B, ac, C, l, ad, n, D int32
	var ae, E, af, ag, F, ah, g, ai, aj, ak, G, H int32
	_, _, _ = T, W, ai
	I = m.G0
	b = I - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 23932278
	c = b + 32
	J = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	h = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if h == 0 {
		goto e
	}
	e = Fn26892(m, h)
	a = m.M
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if e <= 1023 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	p = o | -32
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 1
h:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if q&1 != 0 {
		goto i
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if r&1 != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = base.I32_extend16_s(q)
	if s < 0 {
		goto j
	}
	i = s >> 5
k:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = base.I32_extend16_s(r)
	if j < 0 {
		goto l
	}
	t = j >> 5
m:
	if i != t {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j&2 != 0 {
		goto n
	}
	u = P
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if R&2 != 0 {
		goto p
	}
	v = Q
q:
	S = Fn27942(m, v, u, i<<1)
	a = m.M
	w = base.B2i32(base.B2i32(S == 0) != 0)
r:
	T = Fn26647(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	if w&1 == 0 {
		goto d
	}
	H = 17
s:
	m.G0 = b + 96
	return H
e:
	K = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(K)
	goto h
f:
	p = o&31 | e<<5
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23932072
	d = b + 32
	Z = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	k = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if k == 0 {
		goto t
	}
	f = Fn26892(m, k)
	a = m.M
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if f <= 1023 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	y = x | -32
v:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f + 1
w:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if z&1 != 0 {
		goto x
	}
	A = 0
	B = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if B&1 != 0 {
		g = A
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = base.I32_extend16_s(z)
	if C < 0 {
		goto y
	}
	l = C >> 5
z:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = base.I32_extend16_s(B)
	if n < 0 {
		goto A
	}
	D = n >> 5
B:
	if l != D {
		g = A
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if n&2 != 0 {
		goto C
	}
	E = ae
D:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if ag&2 != 0 {
		goto E
	}
	F = af
F:
	ah = Fn27942(m, F, E, l<<1)
	a = m.M
	g = base.B2i32(base.B2i32(ah == 0) != 0)
b:
	ai = Fn26647(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	if g&1 != 0 {
		goto G
	}
	G = -1
H:
	H = G
	goto s
c:
	W = Fn26647(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	goto d
i:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	w = L
	goto r
j:
	i = N
	goto k
l:
	t = O
	goto m
n:
	u = b + 38
	goto o
p:
	v = l0 + 6
	goto q
a:
	return 0
t:
	aa = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aa)
	goto w
u:
	y = x&31 | f<<5
	goto v
x:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	g = ab
	goto b
y:
	l = ac
	goto z
A:
	D = ad
	goto B
C:
	E = b + 38
	goto D
E:
	F = l0 + 6
	goto F
G:
	G = 16
	goto H
}
func Fn25149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, u, b, i, v, w, x, c, j, y, k, l, z, A, B, C int32
	var D, d, n, o, e, p, E, F, q, r, f, G, H, I, J, K int32
	var L, N, s, O, g, t, P, Q, R, S, T, U, V, W, X int32
	_, _, _, _ = B, R, U, W
	h = 0
	u = m.G0
	b = u - 144
	m.G0 = b
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if i&1 != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = base.I32_extend16_s(i)
	if c < 0 {
		goto e
	}
	j = c >> 5
f:
	if j == 0 {
		goto b
	}
	y = c & 30
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(y)
b:
	k = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(k)
	l = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if 0 < z {
		goto g
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	if d < 0 {
		goto i
	}
	n = d >> 5
j:
	if 0 < n {
		goto k
	}
l:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if 0 < P {
		goto m
	}
c:
	Fn26966(m, l1, -1, 1, l2, b+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn26647(m, b+12)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn26647(m, b+76)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.G0 = b + 144
	return l1
d:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if v&1 != 0 {
		goto n
	}
o:
	goto b
n:
	w = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(w)
	goto o
e:
	j = x
	goto f
g:
	A = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+142)) = uint16(A)
	B = Fn26628(m, l1, b+142, 0, 1)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto h
	}
a:
	return 0
i:
	n = D
	goto j
k:
	o = d
	e = h
	p = h
p:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o&2 != 0 {
		goto q
	}
	q = F
r:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q+e))))
	f = Fn25123(m, E, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f == 0 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, f, b+76, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn26967(m, l1, K, l2, b+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
t:
	s = p + 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	if g < 0 {
		goto u
	}
	t = g >> 5
v:
	if s < t {
		o = g
		e = e + 2
		p = s
		goto p
	}
	goto l
q:
	q = l0 + 18
	goto r
s:
	Fn26966(m, l1, r, 0, l2, b+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto t
u:
	t = O
	goto v
m:
	Q = 41
	*(*uint16)(unsafe.Add(a, uint32(b)+142)) = uint16(Q)
	R = Fn26628(m, l1, b+142, 0, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn25335(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, u, h, v, w, x, y, z, i, A, B, c, b, C, j, D int32
	var E, F, G, k, H, I, J, K, e, L, p, f, N, O, P, Q int32
	var R, S, T, U, l, d, V, W, g, X, Y, Z, aa, q, r, s int32
	var t, ab, ac, ad, ae, af, ag, ah, n int32
	_, _, _ = I, Q, ae
	o = 0
	u = m.G0
	h = u - 48
	m.G0 = h
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o < v {
		n = o
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[162]))
	if w == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[162]))
	if x == 2 {
		goto e
	}
	y = Fn26496(m, 25705712)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto e
	}
	i = Fn25405(m, 192)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if i != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[163])) = i
	Fn26125(m, 2, 17400)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn26497(m, 25705712)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	U = *(*int32)(unsafe.Add(a, _consts[163]))
	if U == 0 {
		goto d
	}
	l = 0
	d = Fn25527(m, h+12, 9355702, l, l, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[163]))
	g = Fn25919(m, W, l0, l1, d, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < Y {
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	switch Z {
	case 0:
		s = 9355702
		goto f
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = h + 48
	return n
d:
	ag = Fn25337(m, l0, l1, l2)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		n = ag
		goto c
	}
a:
	return 0
i:
	B = m.G0
	c = B - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 23948524
	b = c + 16
	C = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	j = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if j == 0 {
		goto m
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(j+28))))
	if E != 0 {
		goto n
	}
	G = 456
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15
g:
	k = Fn25917(m, i, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn26647(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(k))) = 23948380
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	e = Fn25405(m, 136)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if e != 0 {
		goto o
	}
p:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+36))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, k, e, c+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.G0 = c + 80
	goto j
m:
	D = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(D)
	goto g
n:
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(F)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto g
o:
	p = 0
	base.MemoryFill(m, e, p, int32(136))
	f = Fn25909(m, e, p)
	a = m.M
	N = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+76)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(f))) = 24041648
	*(*int32)(unsafe.Add(a, uint32(f))) = 23948288
	goto p
b:
	ae = Fn25523(m, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	n = g
	goto c
h:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ab == 0 {
		goto b
	}
	Fn25530(m, g+4, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn25530(m, g+40, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
f:
	t = s
	goto h
k:
	s = d + 19
	goto f
l:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+28))
	q = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if q != 0 {
		goto q
	}
	r = 9355702
r:
	t = r
	goto h
q:
	r = q
	goto r
}
func Fn25460(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, b, r, f, s, t, u, g, v, w, c, x, h, y, z int32
	var A, i, B, j, C, d, D, k, E, F, G, e, H int32
	var l, n, o int64
	p = Fn27948(m, l0, 8967906)
	a = m.M
	if p == 0 {
		goto d
	}
	v = Fn27948(m, l0, 8771407)
	a = m.M
	if v == 0 {
		goto e
	}
	B = Fn27948(m, l0, 8771375)
	a = m.M
	if B != 0 {
		goto f
	}
	j = 0
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j < C {
		e = j
		goto c
	}
	d = Fn25405(m, 64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = o
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = 23949540
	Fn25459(m, d, 8771375, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn25620(m, d, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = F
c:
	*(*int32)(unsafe.Add(a, _consts[165])) = e
b:
	Fn26125(m, 14, 17480)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q <= 0 {
		goto h
	}
	g = 0
i:
	*(*int32)(unsafe.Add(a, _consts[164])) = g
	goto b
h:
	b = Fn25405(m, 64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		goto j
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = l
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = 23949540
	Fn25459(m, b, 8967906, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn25620(m, b, l1)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		g = t
		goto i
	}
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	*(*int32)(unsafe.Add(a, _consts[164])) = 0
	goto b
e:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w <= 0 {
		goto k
	}
	i = 0
l:
	*(*int32)(unsafe.Add(a, _consts[166])) = i
	goto b
k:
	c = Fn25405(m, 64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto m
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = n
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = 23949540
	Fn25459(m, c, 8771407, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn25620(m, c, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = z
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	*(*int32)(unsafe.Add(a, _consts[166])) = 0
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	e = 0
	goto c
}
func Fn25626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var u, N, b, O, c, v, P, Q, R, k, S, T, U, V, W, B int32
	var C, X, Y, Z, D, f, aa, l, n, ab, E, i, ac, j, o, ad int32
	var w, x, F, p, G, ae, d, y, af, q, ag, ah, ai, aj, ak, g int32
	var r, H, al, am, an, ao, ap, aq, ar, I, as, s, e, at, h, au int32
	var z, av, t, aw, J, K, ax, ay, az, A int32
	var L int64
	_, _, _ = ao, aq, ay
	u = 0
	N = m.G0
	b = N - 144
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l5)))
	if u < O {
		A = u
		goto f
	}
	if l1 == 0 {
		goto p
	}
	if l2 < -1 {
		goto c
	}
q:
	if l3 == 0 {
		goto r
	}
	if l4 < 0 {
		goto c
	}
s:
	if l1 == 0 {
		goto g
	}
	if l1 != l3 {
		goto g
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	A = u
f:
	m.G0 = b + 144
	return A
g:
	c = b + 80
	v = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	if l3 == v {
		goto t
	}
	if l4 < v {
		goto u
	}
	if 0 <= l4 {
		goto v
	}
u:
	Q = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(Q)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
h:
	if l2 == 0 {
		goto a
	}
	if l0 == 0 {
		goto i
	}
	k = Fn12103(m, l0, 23968064, 23968100, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if k == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	T = *(*int32)(unsafe.Add(a, uint32(k)+4))
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(U)
	V = Fn25670(m, b+16, l2, l5)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V != 0 {
		goto w
	}
x:
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if D == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	l = (aa - D) >> 1
	if l < -1 {
		goto a
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if n&16 == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = n & 2
	if E != 0 {
		goto y
	}
	i = ab
z:
	if l == -1 {
		goto A
	}
	if l < i {
		goto B
	}
	F = i
C:
	p = F
D:
	if p <= 1023 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	G = n | -32
F:
	ae = G & 65519
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ae)
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	I = b + 8
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if s < 0 {
		goto G
	}
	e = s >> 5
H:
	at = *(*int32)(unsafe.Add(a, uint32(l5)))
	if at <= 0 {
		goto I
	}
	J = e
J:
	K = J
K:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	ay = Fn26647(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	A = K
	goto f
p:
	if l2 == 0 {
		goto q
	}
	goto c
r:
	if l4 == 0 {
		goto s
	}
	goto c
t:
	P = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(P)
	goto h
v:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	d = b + 16
	y = int32(uint32(l2) >> 31)
	af = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	q = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if q == 0 {
		goto L
	}
	if l2 < -1 {
		goto d
	}
	if base.B2i32(y == 0)&base.B2i32(l2 == -1) != 0 {
		goto d
	}
	if y == 0 {
		goto j
	}
	if l2 == -1 {
		goto j
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(q+l2<<1))))
	if ah != 0 {
		goto d
	}
	g = l2
	r = 8
k:
	if g <= 1023 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	H = r | -32
N:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g + base.B2i32(y != 0)
l:
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ao = m.T0[an].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, c, l5)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = Fn26647(m, d)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		goto a
	}
b:
	return 0
w:
	B = 0
	if B <= l2 {
		goto O
	}
	C = B
P:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+72))
	m.T0[Y].(func(*base.Module, int32, int32, int32, int32, int32))(m, k, l1, C, b+16, l5)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto x
O:
	C = l1 + l2<<1
	goto P
y:
	i = 29
	goto z
A:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if E != 0 {
		goto Q
	}
	j = ac
R:
	if i <= 0 {
		x = j
		goto m
	}
	o = j
S:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if ad == 0 {
		x = o
		goto m
	}
	w = o + 2
	if uint32(w) < uint32(j+i<<1) {
		o = w
		goto S
	}
	x = w
m:
	p = (x - j) >> 1
	goto D
Q:
	j = f + 6
	goto R
B:
	F = l
	goto C
E:
	G = n&31 | p<<5
	goto F
L:
	ag = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ag)
	goto l
j:
	if l2 != -1 {
		g = l2
		r = 8
		goto k
	}
	aj = Fn26892(m, q)
	a = m.M
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	g = aj
	r = ak
	goto k
d:
	ai = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ai)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto l
M:
	H = r&31 | g<<5
	goto N
G:
	e = as
	goto H
I:
	if l4 < 0 {
		goto n
	}
	if s&1 != 0 {
		goto n
	}
	h = *(*int32)(unsafe.Add(a, uint32(I)))
	if l4 == 0 {
		goto o
	}
	if h != 0 {
		goto o
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	K = e
	goto K
o:
	if e <= 0 {
		t = h
		goto e
	}
	if l4 < e {
		t = h
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if s&2 != 0 {
		goto T
	}
	z = au
U:
	if z == h {
		t = h
		goto e
	}
	Fn26902(m, h, z, e)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	t = av
e:
	aw = Fn26906(m, t, l4, e, l5)
	a = m.M
	J = aw
	goto J
T:
	z = b + 86
	goto U
}
func Fn25859(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, K, j, v, d, w, k, L, N, O, b, P, e, f, x, l int32
	var Q, R, S, c, T, n, o, y, U, z, A, B, V, C, g, p int32
	var q, W, D, X, E, r, s, F, G, H, t, I, J, h, i int32
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(K)+4))
	v = j - 1
	if v <= u {
		i = 0
		goto a
	}
	d = u
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = 0
	if d < k {
		b = k
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if L <= d {
		b = k
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(w)+12))
	O = *(*int32)(unsafe.Add(a, uint32(N+d<<2)))
	b = O
c:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = P + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e
	if j <= e {
		h = e
		goto g
	}
	f = e
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = 0
	if f < l {
		c = l
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if Q <= f {
		c = l
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(x)+12))
	S = *(*int32)(unsafe.Add(a, uint32(R+f<<2)))
	c = S
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if n < 0 {
		goto i
	}
	o = n >> 5
j:
	if o <= 0 {
		i = 1
		goto a
	}
	y = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	A = base.I32_extend16_s(z)
	if A < y {
		goto k
	}
	B = A >> 5
l:
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if n&2 != 0 {
		goto m
	}
	C = V
n:
	g = y
	p = 0
o:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(g+C))))
	if uint32(p) < uint32(B) {
		goto p
	}
	E = 65535
q:
	r = E & 65535
	if q == r {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q != s {
		goto r
	}
e:
	if r == s {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if G == r {
		goto b
	}
	H = G
s:
	t = H + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = t
	if t < j {
		f = t
		goto h
	}
	h = s + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if h < v {
		d = h
		goto f
	}
	i = 0
a:
	return i
t:
	i = I
	goto a
i:
	o = T
	goto j
k:
	B = U
	goto l
m:
	C = b + 6
	goto n
b:
	I = 1
	J = p + I
	if o != J {
		g = g + 2
		p = J
		goto o
	}
	goto t
p:
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z&2 != 0 {
		goto u
	}
	D = W
v:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(D+g))))
	E = X
	goto q
u:
	D = c + 6
	goto v
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q != F {
		H = F
		goto s
	}
	goto e
	goto e
}
func Fn26789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, u, b, v, w, n, c, x, g, y, z, A, B, C, D, h int32
	var E, o, i, d, F, G, H, I, J, K, p, e, L, N, q, f int32
	var O, r, P, s, t, j, Q, R, S, T, k, U, V, W int32
	l = 0
	u = m.G0
	b = u - 240
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l < v {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = n + 20
	c = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if c != 0 {
		goto g
	}
	g = l
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	m.T0[B].(func(*base.Module, int32, int32, int32, int32, int32))(m, l2, z, l1, g^1, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	base.MemoryFill(m, b+128, int32(0), int32(112))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = D
	h = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	*(*uint8)(unsafe.Add(a, uint32(b)+220)) = uint8(base.B2i32(E == 0))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+221)) = uint8(o)
	i = c + 20
	d = h & 268435455
	switch int32(uint32(h) >> 28) {
	case 0, 1, 3, 6, 7, 14:
		p = o
		goto i
	case 2:
		goto j
	case 4, 8:
		goto k
	case 5, 9:
		goto l
	default:
	}
d:
	p = 0
i:
	e = p
b:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	Fn26494(m, 25708868)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = N + 1
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q != 0 {
		goto m
	}
e:
	P = *(*int32)(unsafe.Add(a, _consts[167]))
	Fn27779(m, P)
	a = m.M
	base.MemoryFill(m, b+16, int32(0), int32(112))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	t = b + 128
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == s {
		k = t
		goto f
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if Q == 0 {
		k = t
		goto f
	}
	R = Fn26786(m, b+128, j, b+16, b+12)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < T {
		goto n
	}
	k = R
f:
	Fn26789(m, k, l1, l2, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
n:
	Fn26767(m, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn26767(m, b+128)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	m.G0 = b + 240
	return
g:
	x = *(*int32)(unsafe.Add(a, uint32(c)+68))
	g = base.B2i32(x <= 0)
	goto h
a:
	return
l:
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J+d<<1))))
	e = K
	goto b
j:
	if d == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H+d<<2))))
	e = I
	goto b
k:
	if d == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F+d<<2)))
	e = G
	goto b
m:
	f = q
o:
	O = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = O + 1
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if r != 0 {
		f = r
		goto o
	}
	goto e
	goto e
}
func Fn27115(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, K, L, l, c, w, N, n, o, O, P, x, y, Q, p, b int32
	var z, d, h, g, q, A, R, i, B, C, D, E, j, k, r, F int32
	var G, s, H, I, S, t, u, T, U, J, v, e int32
	f = -1
	if l0 == 0 {
		e = f
		goto a
	}
	if l1 == 0 {
		e = f
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if K == 0 {
		e = f
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if L == 0 {
		e = f
		goto a
	}
	l = l1
f:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if c == 34 {
		goto b
	}
	if c == 0 {
		goto g
	}
	if uint32((c-65)&255) < 26 {
		goto h
	}
	y = c
i:
	if y == base.I32_extend8_s(c) {
		l = l + 1
		goto f
	}
b:
	Q = Fn27955(m, l1)
	a = m.M
	p = Q + 1
	b = Fn27977(m, p)
	a = m.M
	if b == 0 {
		goto c
	}
	if p == 0 {
		goto c
	}
	base.MemoryCopy(m, b, l1, p)
c:
	if b == 0 {
		e = f
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if z != 0 {
		goto j
	}
	G = b
k:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(s)
	H = -1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if I <= s {
		v = H
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = S
	u = s
l:
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	U = Fn27948(m, b, T)
	a = m.M
	if U == 0 {
		goto m
	}
	J = u + 1
	if I != J {
		t = t + 28
		u = J
		goto l
	}
	v = H
d:
	Fn27978(m, b)
	a = m.M
	e = v
a:
	return e
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w <= 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = N
	o = 0
n:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	P = Fn27948(m, l1, O)
	a = m.M
	if P == 0 {
		goto o
	}
	x = o + 1
	if w != x {
		n = n + 28
		o = x
		goto n
	}
	goto b
o:
	return o
h:
	y = c | 32
	goto i
j:
	d = b
	h = z
	g = b
	q = 0
p:
	if q&1 != 0 {
		goto q
	}
	i = h & 255
	if i == 34 {
		goto r
	}
	if uint32((i-65)&255) < 26 {
		goto s
	}
	B = i
t:
	C = B
u:
	D = C
	E = d
v:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(D)
	j = E
	k = g + 1
	r = q
e:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if F != 0 {
		d = j + 1
		h = F
		g = k
		q = r
		goto p
	}
	G = k
	goto k
q:
	if h&255 != 34 {
		C = h
		goto u
	}
	A = 34
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if R == A {
		D = A
		E = d + 1
		goto v
	}
	j = d
	k = g
	r = 0
	goto e
r:
	j = d
	k = g
	r = 1
	goto e
s:
	B = i | 32
	goto t
m:
	v = u
	goto d
}
func Fn27444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32 {
	a := m.M
	var aQ, b, ab, aR, ac, aS, ad, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, E, F, o, p, q, r, ae, G, af, ag, ah, ai, H, aj, ak int32
	var al, am, c, s, d, I, e, an, t, J, ao, f, K, u, L, v int32
	var N, O, ap, aq, P, ar, Q, R, w, S, as, at, T, x, y, au int32
	var av, U, V, W, aw, ax, ay, az, aA, aB, X, aC, aD, aE, aF, aG int32
	var Y, aH, a3, aI, a4, j, g, a5, z, a6, a7, a8, aJ, aK, a9, ba int32
	var k, h, bb, A, bc, bd, be, aL, bf, bg, bh, l, i, bi, B, bj int32
	var bk, bl, aM int32
	var C, aN, aO, D, aP, Z, aa, n int64
	_ = a9
	aQ = m.G0
	b = aQ - 352
	m.G0 = b
	ab = 12
	aR = *(*int32)(unsafe.Add(a, uint32(l4+ab)))
	ac = 8
	aS = *(*int32)(unsafe.Add(a, uint32(l4+ac)))
	ad = 4
	aT = *(*int32)(unsafe.Add(a, uint32(l4+ad)))
	aU = *(*int32)(unsafe.Add(a, uint32(l5+28)))
	aV = *(*int32)(unsafe.Add(a, uint32(l5+24)))
	aW = *(*int32)(unsafe.Add(a, uint32(l5+20)))
	aX = *(*int32)(unsafe.Add(a, uint32(l5+16)))
	aY = *(*int32)(unsafe.Add(a, uint32(l5+ab)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l5+ac)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l5+ad)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l5)))
	E = a1
	F = a2
	o = 1797285236
	p = 2036477234
	q = 857760878
	r = 1634760805
	ae = aT
	G = aX
	af = aS
	ag = aY
	ah = aZ
	ai = a0
	H = aW
	aj = aR
	ak = aV
	al = aU
	am = 22
d:
	c = 7
	s = base.I32_rotl(r+H, c) ^ ag
	d = 9
	I = base.I32_rotl(s+r, d) ^ af
	e = 13
	an = base.I32_rotl(I+s, e) ^ H
	t = base.I32_rotl(o+G, c) ^ ah
	J = base.I32_rotl(t+o, d) ^ ae
	ao = base.I32_rotl(J+t, e) ^ G
	f = 18
	K = base.I32_rotl(ao+J, f) ^ o
	u = al ^ base.I32_rotl(E+p, c)
	L = an ^ base.I32_rotl(K+u, c)
	v = aj ^ base.I32_rotl(F+q, c)
	N = ak ^ base.I32_rotl(v+q, d)
	O = base.I32_rotl(L+K, d) ^ N
	ap = base.I32_rotl(O+L, e) ^ u
	aq = base.I32_rotl(ap+O, f) ^ K
	P = base.I32_rotl(p+u, d) ^ ai
	ar = base.I32_rotl(u+P, e) ^ E
	Q = base.I32_rotl(ar+P, f) ^ p
	R = base.I32_rotl(Q+v, c) ^ ao
	w = base.I32_rotl(R+Q, d) ^ I
	S = base.I32_rotl(w+R, e) ^ v
	as = base.I32_rotl(S+w, f) ^ Q
	at = base.I32_rotl(v+N, e) ^ F
	T = base.I32_rotl(N+at, f) ^ q
	x = base.I32_rotl(T+s, c) ^ ar
	y = base.I32_rotl(x+T, d) ^ J
	au = base.I32_rotl(y+x, e) ^ s
	av = base.I32_rotl(au+y, f) ^ T
	U = base.I32_rotl(I+an, f) ^ r
	V = base.I32_rotl(U+t, c) ^ at
	W = base.I32_rotl(V+U, d) ^ P
	aw = base.I32_rotl(W+V, e) ^ t
	ax = base.I32_rotl(aw+W, f) ^ U
	ay = 2
	az = am - ay
	if uint32(ay) < uint32(az) {
		E = x
		F = V
		o = aq
		p = as
		q = av
		r = ax
		ae = y
		G = R
		af = w
		ag = au
		ah = aw
		ai = W
		H = L
		aj = S
		ak = O
		al = ap
		am = az
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	*(*int32)(unsafe.Add(a, uint32(b+28))) = S
	*(*int32)(unsafe.Add(a, uint32(b+24))) = w
	*(*int32)(unsafe.Add(a, uint32(b+20))) = y
	*(*int32)(unsafe.Add(a, uint32(b+16))) = x
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aq
	*(*int32)(unsafe.Add(a, uint32(b+8))) = as
	*(*int32)(unsafe.Add(a, uint32(b+4))) = av
	if base.B2i32(uint32(l2) < uint32(l0))&base.B2i32(uint64(base.I64_extend_i32_u(l0-l2)) < uint64(l3)) == 0 {
		goto e
	}
f:
	aA = base.I32_wrap_i64(l3)
	if aA != 0 {
		goto g
	}
h:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	aN = 32
	if uint64(aN) <= uint64(l3) {
		goto i
	}
	aO = l3
j:
	X = l0
	aC = base.B2i32(32 < uint64(l3))
	aa = aO
k:
	aD = base.I32_wrap_i64(aa)
	if aD != 0 {
		goto l
	}
m:
	aE = X
	aF = aC
	n = aa
	aG = 0
n:
	Y = b + 32
	aH = l4 + 16
	Fn27461(m, Y, Y, n+32, aH, b)
	a = m.M
	Fn27387(m, b+96, Y)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if aG != 0 {
		goto b
	}
	aI = base.I32_wrap_i64(n)
	if aI == 0 {
		goto b
	}
	base.MemoryCopy(m, l0, b - -64, aI)
b:
	a4 = m.G0
	j = a4 - 16
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b + 32
	g = 0
o:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(a5+g))) = uint8(z)
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(a6+g+1))) = uint8(z)
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(a7+g+2))) = uint8(z)
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(a8+g+3))) = uint8(z)
	aJ = g + 4
	if 64 != aJ {
		g = aJ
		goto o
	}
	if aF != 0 {
		goto p
	}
q:
	ba = m.G0
	k = ba - 16
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
	h = 0
r:
	bb = *(*int32)(unsafe.Add(a, uint32(k)+12))
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(bb+h))) = uint8(A)
	bc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(bc+h+1))) = uint8(A)
	bd = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(bd+h+2))) = uint8(A)
	be = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(be+h+3))) = uint8(A)
	aL = h + 4
	if 32 != aL {
		h = aL
		goto r
	}
	Fn27388(m, b+96, l0, l3)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn27389(m, b+96, l1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = m.G0
	l = bh - 16
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b + 96
	i = 0
s:
	bi = *(*int32)(unsafe.Add(a, uint32(l)+12))
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(bi+i))) = uint8(B)
	bj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(bj+i+1))) = uint8(B)
	bk = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(bk+i+2))) = uint8(B)
	bl = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(bl+i+3))) = uint8(B)
	aM = i + 4
	if 256 != aM {
		i = aM
		goto s
	}
	m.G0 = b + 352
	return 0
c:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	aP = 32
	if uint64(aP) <= uint64(l3) {
		goto t
	}
	Z = l3
u:
	aB = base.B2i32(32 < uint64(l3))
	if l3 != 0 {
		X = l2
		aC = aB
		aa = Z
		goto k
	}
	aE = l2
	aF = aB
	n = Z
	aG = 1
	goto n
e:
	if uint32(l2) <= uint32(l0) {
		goto c
	}
	if uint64(l3) <= uint64(base.I64_extend_i32_u(l2-l0)) {
		goto c
	}
	goto f
g:
	base.MemoryCopy(m, l0, l2, aA)
	goto h
i:
	aO = aN
	goto j
t:
	Z = aP
	goto u
l:
	base.MemoryCopy(m, b - -64, X, aD)
	goto m
a:
	return 0
p:
	aK = base.I32_wrap_i64(n)
	a9 = Fn27460(m, l0+aK, aE+aK, l3-n, aH, 1, b)
	a = m.M
	goto q
}
func Fn27893(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, ae, af, ag, u, b, v, E, F, o, G, H, d, I, w, J int32
	var c, ah, e, K, ai, aj, ak, al, L, am, an, ao, p, N, g, O int32
	var P, Q, R, h, S, ap, T, q, i, j, U, V, x, y, f, aq int32
	var r, s, z, ar, as, t, W, X, at, Y, au, A, Z, B, C, aa int32
	var k, av, l, ab, n, ac, D int32
	_ = an
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	if 0 <= ad {
		goto i
	}
	O = 1
	if O < l1 {
		T = O
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = P - 1 | P
g:
	if l1 != 1 {
		D = 0
		goto c
	}
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ap)
	return l0
c:
	return D
f:
	q = l0
	i = l1 - 1
j:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == U {
		t = q
		W = i
		goto h
	}
	V = U - j
	x = Fn27941(m, j, 10, V)
	a = m.M
	if x != 0 {
		goto k
	}
	y = V
l:
	if uint32(y) < uint32(i) {
		goto m
	}
	f = i
n:
	if f != 0 {
		goto o
	}
p:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	r = aq + f
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = r
	s = q + f
	if x != 0 {
		k = s
		goto b
	}
	z = i - f
	if z == 0 {
		k = s
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == ar {
		t = s
		W = z
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = r + 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	A = s
	Z = z
	B = as
q:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(B)
	C = A + 1
	if B&255 == 10 {
		k = C
		goto b
	}
	aa = Z - 1
	if aa != 0 {
		q = C
		i = aa
		goto j
	}
	k = C
b:
	if l0 == 0 {
		goto r
	}
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(av)
	l = l0
d:
	if T != 0 {
		D = l
		goto c
	}
	ab = l2 + 68
s:
	n = *(*int32)(unsafe.Add(a, uint32(ab)))
	if n != n {
		goto t
	}
	ac = 0
u:
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if n != n {
		goto s
	}
	D = l
	goto c
v:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = Q - 1 | Q
	if g == 0 {
		goto g
	}
	R = l2 + 68
w:
	h = *(*int32)(unsafe.Add(a, uint32(R)))
	if h != h {
		goto x
	}
	S = 0
y:
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if h != h {
		goto w
	}
	goto g
i:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	af = 25709512
	ag = *(*int32)(unsafe.Add(a, _consts[168]))
	if ag != af {
		goto z
	}
A:
	u = *(*int32)(unsafe.Add(a, _consts[169]))
	if ae&-1073741825 == u {
		g = 0
		goto e
	}
	b = l2 + 68
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if v != 0 {
		goto B
	}
	E = u
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	F = 1
	if v == 0 {
		g = F
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	G = u | 1073741824
	if o != 0 {
		goto D
	}
	H = G
E:
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if o == 0 {
		g = F
		goto e
	}
	d = o
F:
	if d&1073741824 == 0 {
		goto G
	}
	c = d
H:
	ah = m.G0
	e = ah - 16
	m.G0 = e
	K = -100
I:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if ak != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if al != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	L = K + 4
	if L != 0 {
		K = L
		goto I
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if am != c {
		goto a
	}
J:
	an = Fn27966(m, b, c, 0)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if ao == c {
		goto J
	}
a:
	m.G0 = e + 16
K:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p != 0 {
		goto L
	}
	N = G
M:
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if p != 0 {
		d = p
		goto F
	}
	g = 1
e:
	if l1 < 2 {
		goto v
	}
	T = base.B2i32(g == 0)
	goto f
z:
	Fn27768(m)
	a = m.M
	goto A
B:
	E = v
	goto C
D:
	H = o
	goto E
G:
	I = d | 1073741824
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == w {
		goto N
	}
	J = w
O:
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if d != w {
		goto K
	}
	c = I
	goto H
N:
	J = I
	goto O
L:
	N = p
	goto M
x:
	S = h
	goto y
h:
	X = Fn27891(m, l2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto P
	}
	if 0 <= X {
		A = t
		Z = W
		B = X
		goto q
	}
	Y = 0
	if l0 == t {
		l = Y
		goto d
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if au&16 == 0 {
		l = Y
		goto d
	}
	k = t
	goto b
k:
	y = x - j + 1
	goto l
m:
	f = y
	goto n
o:
	base.MemoryCopy(m, q, j, f)
	goto p
P:
	return 0
r:
	l = 0
	goto d
t:
	ac = n
	goto u
}
func Fn27984(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, j, d, b, h, e, k, l, n, o, f, p, q int32
	var i int64
	c = l1
	if 33 <= uint32(l2) {
		goto b
	}
	if l2 == 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(c)
	g = l0 + l2
	*(*uint8)(unsafe.Add(a, uint32(g-1))) = uint8(c)
	if uint32(l2) < 3 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(g-3))) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(g-2))) = uint8(c)
	if uint32(l2) < 7 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(g-4))) = uint8(c)
	if uint32(l2) < 9 {
		goto a
	}
	j = (0 - l0) & 3
	d = l0 + j
	b = c & 255 * 16843009
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	h = (l2 - j) & 60
	e = d + h
	*(*int32)(unsafe.Add(a, uint32(e-4))) = b
	if uint32(h) < 9 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(e-8))) = b
	*(*int32)(unsafe.Add(a, uint32(e-12))) = b
	if uint32(h) < 25 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(e-16))) = b
	*(*int32)(unsafe.Add(a, uint32(e-20))) = b
	k = 24
	*(*int32)(unsafe.Add(a, uint32(e-k))) = b
	*(*int32)(unsafe.Add(a, uint32(e-28))) = b
	l = d&4 | k
	n = h - l
	if uint32(n) < 32 {
		goto a
	}
	i = base.I64_extend_i32_u(b) * 4294967297
	o = n
	f = l + d
c:
	*(*int64)(unsafe.Add(a, uint32(f))) = i
	*(*int64)(unsafe.Add(a, uint32(f+24))) = i
	*(*int64)(unsafe.Add(a, uint32(f+16))) = i
	*(*int64)(unsafe.Add(a, uint32(f+8))) = i
	p = 32
	q = o - p
	if 31 < uint32(q) {
		o = q
		f = f + p
		goto c
	}
a:
	return l0
b:
	if l2 == 0 {
		goto a
	}
	base.MemoryFill(m, l0, c, l2)
	return l0
}
