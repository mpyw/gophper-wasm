//go:build !arm64 && !amd64

package p191

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p190"
	"math"
	"unsafe"
)

func Fn79(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, b, z, l, A, h, i, n, o, p, d, q, e, r, c, B int32
	var s, C, j, k, t, u, v, f, w, g, x, D int32
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if y != 2 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	if l1 == b {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if z&1 != 0 {
		goto d
	}
	p = l1
e:
	d = *(*int32)(unsafe.Add(a, uint32(p)+8))
	q = base.B2i32(d == b)
	if d == b {
		e = q
		goto b
	}
	if d != 0 {
		p = d
		goto e
	}
	e = q
b:
	r = e
f:
	if r != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	if l1 == c {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if B&1 != 0 {
		goto g
	}
	v = l1
h:
	f = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = base.B2i32(f == c)
	if f == c {
		g = w
		goto c
	}
	if f != 0 {
		v = f
		goto h
	}
	g = w
c:
	x = g
i:
	if x != 0 {
		goto a
	}
	Fn11865(m, 1, 8543779, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if l == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	h = A
	i = l - 1
l:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	o = base.B2i32(n == b)
	if n == b {
		e = o
		goto b
	}
	if i != 0 {
		h = h + 4
		i = i - 1
		goto l
	}
	e = o
	goto b
k:
	r = 0
	goto f
g:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if s == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	j = C
	k = s - 1
n:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	u = base.B2i32(t == c)
	if t == c {
		g = u
		goto c
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto n
	}
	g = u
	goto c
m:
	x = 0
	goto i
j:
	return 0
}
func Fn86(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, f, S, k, T, p, g, l, U, q, V, W, r, h, s int32
	var X, d, e, t, Y, n, u, v, Z, w, aa, x, y, z, i, A int32
	var j, B, C, D, E, F, G, b, c, H, I, J, K, L, N, O int32
	var P int32
	var o, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = Fn9485(m, (Q-int32(uint32(R^-1)>>30)&1)<<4+72)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(f))) = o
	k = f + 24
	Fn11593(m, k, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = p
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == p {
		goto a
	}
	l = f + 56
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if U&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	W = *(*int32)(unsafe.Add(a, uint32(V+q)))
	r = W
d:
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	s = h + g<<4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if X != 1 {
		goto e
	}
	z = g & 3
	if z != 0 {
		goto f
	}
	F = l
	G = h
g:
	if uint32((g-1)&268435455) < 3 {
		goto a
	}
	b = F
	c = G
h:
	ad = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	H = 24
	af = *(*int64)(unsafe.Add(a, uint32(c+H)))
	*(*int64)(unsafe.Add(a, uint32(b+H))) = af
	I = 16
	ag = *(*int64)(unsafe.Add(a, uint32(c+I)))
	*(*int64)(unsafe.Add(a, uint32(b+I))) = ag
	J = 40
	ah = *(*int64)(unsafe.Add(a, uint32(c+J)))
	*(*int64)(unsafe.Add(a, uint32(b+J))) = ah
	K = 32
	ai = *(*int64)(unsafe.Add(a, uint32(c+K)))
	*(*int64)(unsafe.Add(a, uint32(b+K))) = ai
	L = 48
	aj = *(*int64)(unsafe.Add(a, uint32(c+L)))
	*(*int64)(unsafe.Add(a, uint32(b+L))) = aj
	N = 56
	ak = *(*int64)(unsafe.Add(a, uint32(c+N)))
	*(*int64)(unsafe.Add(a, uint32(b+N))) = ak
	O = -64
	P = c - O
	if P != s {
		b = b - O
		c = P
		goto h
	}
a:
	return k
b:
	return 0
c:
	r = l0 + 32
	goto d
e:
	d = l
	e = h
i:
	t = 4
	Y = *(*int32)(unsafe.Add(a, uint32(e+t)))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	u = 8
	v = *(*int32)(unsafe.Add(a, uint32(e+u)))
	*(*int32)(unsafe.Add(a, uint32(d+u))) = v
	*(*int32)(unsafe.Add(a, uint32(d+t))) = Y
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if v&65280 != 0 {
		goto j
	}
k:
	w = 12
	aa = *(*int32)(unsafe.Add(a, uint32(e+w)))
	*(*int32)(unsafe.Add(a, uint32(d+w))) = aa
	x = 16
	y = e + x
	if y != s {
		d = d + x
		e = y
		goto i
	}
	goto a
j:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Z + 1
	goto k
f:
	i = l
	A = z
	j = h
l:
	ab = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = ac
	B = 16
	C = i + B
	D = j + B
	E = A - 1
	if E != 0 {
		i = C
		A = E
		j = D
		goto l
	}
	F = C
	G = D
	goto g
}
func Fn92(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, f, S, k, T, o, g, l, U, p, V, W, q, h, r int32
	var X, d, e, s, Y, n, t, u, Z, v, aa, w, x, y, i, z int32
	var j, A, B, C, D, E, F, b, c, G, H, I, J, K, L, N int32
	var O int32
	var P, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = Fn9485(m, (Q-int32(uint32(R^-1)>>30)&1)<<4 - -64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	P = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(f))) = P
	k = f + 16
	Fn11593(m, k, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = o
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == o {
		goto a
	}
	l = f + 48
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if U&2 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if p == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	W = *(*int32)(unsafe.Add(a, uint32(V+p)))
	q = W
d:
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	r = h + g<<4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if X != 1 {
		goto e
	}
	y = g & 3
	if y != 0 {
		goto f
	}
	E = l
	F = h
g:
	if uint32((g-1)&268435455) < 3 {
		goto a
	}
	b = E
	c = F
h:
	ad = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	G = 24
	af = *(*int64)(unsafe.Add(a, uint32(c+G)))
	*(*int64)(unsafe.Add(a, uint32(b+G))) = af
	H = 16
	ag = *(*int64)(unsafe.Add(a, uint32(c+H)))
	*(*int64)(unsafe.Add(a, uint32(b+H))) = ag
	I = 40
	ah = *(*int64)(unsafe.Add(a, uint32(c+I)))
	*(*int64)(unsafe.Add(a, uint32(b+I))) = ah
	J = 32
	ai = *(*int64)(unsafe.Add(a, uint32(c+J)))
	*(*int64)(unsafe.Add(a, uint32(b+J))) = ai
	K = 48
	aj = *(*int64)(unsafe.Add(a, uint32(c+K)))
	*(*int64)(unsafe.Add(a, uint32(b+K))) = aj
	L = 56
	ak = *(*int64)(unsafe.Add(a, uint32(c+L)))
	*(*int64)(unsafe.Add(a, uint32(b+L))) = ak
	N = -64
	O = c - N
	if O != r {
		b = b - N
		c = O
		goto h
	}
a:
	return k
b:
	return 0
c:
	q = l0 + 32
	goto d
e:
	d = l
	e = h
i:
	s = 4
	Y = *(*int32)(unsafe.Add(a, uint32(e+s)))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(e+t)))
	*(*int32)(unsafe.Add(a, uint32(d+t))) = u
	*(*int32)(unsafe.Add(a, uint32(d+s))) = Y
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if u&65280 != 0 {
		goto j
	}
k:
	v = 12
	aa = *(*int32)(unsafe.Add(a, uint32(e+v)))
	*(*int32)(unsafe.Add(a, uint32(d+v))) = aa
	w = 16
	x = e + w
	if x != r {
		d = d + w
		e = x
		goto i
	}
	goto a
j:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Z + 1
	goto k
f:
	i = l
	z = y
	j = h
l:
	ab = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = ac
	A = 16
	B = i + A
	C = j + A
	D = z - 1
	if D != 0 {
		i = B
		z = D
		j = C
		goto l
	}
	E = B
	F = C
	goto g
}
func Fn99(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if b != 8 {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if c != 8 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f = *(*int32)(unsafe.Add(a, uint32(e)+96))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+20))
	i = *(*int32)(unsafe.Add(a, uint32(h)+96))
	if f == i {
		goto b
	}
a:
	j = Fn11582(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return j
b:
	Fn11863(m, 2, 8508737, 0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return 1
	}
c:
	return 0
}
func Fn104(m *base.Module, l0 int32) {
	a := m.M
	var b, e, c, f, d, g, h, i, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	if b != 0 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0-20)))
	if d != 0 {
		goto g
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	Fn324(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn11595(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
c:
	Fn320(m, b)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto d
	}
a:
	return
e:
	Fn320(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	goto f
g:
	Fn320(m, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn110(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, f, e, g, h, i, j, k, l, n, b, c, o, p, q, r int32
	var s, t, u, v, w, x, y, z int64
	d = 0
	f = m.G0
	e = f - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch g - 3 {
	case 0:
		goto c
	default:
		b = d
	case 2:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 8:
		goto g
	case 13:
		goto h
	case 15:
		goto i
	}
a:
	c = b
b:
	if c != 0 {
		goto j
	}
	Fn11565(m, l0, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto k
	}
l:
	m.G0 = e + 16
	return
h:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	z = *(*int64)(unsafe.Add(a, uint32(l1+24)))
	b = base.B2i32(y^6874010861743337065|(z^7310575178854198885) == 0)
	goto a
i:
	v = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int64)(unsafe.Add(a, uint32(l1+24)))
	x = int64(*(*uint16)(unsafe.Add(a, uint32(l1+32))))
	c = base.B2i32(v^6874010861743337065|(w^7017839073089909875)|(x^25972) == 0)
	goto b
g:
	t = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	u = *(*int64)(unsafe.Add(a, uint32(l1+19)))
	if t^7954890152741135730|(u^8315161612809040501) != 0 {
		b = d
		goto a
	}
	c = 1
	goto b
f:
	s = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if s != 7809653462537629289 {
		b = d
		goto a
	}
	c = 1
	goto b
c:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1+18))))
	if l^28261|(n^100) != 0 {
		b = d
		goto a
	}
	c = 1
	goto b
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l1+19)))
	if j^1920103779|(k^1953391986) != 0 {
		b = d
		goto a
	}
	c = 1
	goto b
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1+20))))
	if h^1918989427|(i^116) != 0 {
		b = d
		goto a
	}
	c = 1
	goto b
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	Fn11869(m, 0, 9032026, e)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto l
	}
k:
	return
}
func Fn116(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, c, g int32
	b = *(*int32)(unsafe.Add(a, _consts[3]))
	if b != 0 {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	if c != 0 {
		goto d
	}
e:
	return 0
b:
	Fn11312(m, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn9482(m, e)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(a, _consts[3])) = 0
		goto c
	}
a:
	return 0
d:
	Fn329(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 0
	goto e
}
func Fn121(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var b, A, B, C, D, d, h, i, E, F, G, H, I, J int32
	var e, j, k, l, n, o, f, p, q, r, c, K, L, s, N, g int64
	var O, P, t, u, v, w, x, y, z, Q int64
	b = Fn319(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l3 != 0 {
		goto b
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	e = 86400
	j = base.I64_div_s(l2, e)
	k = l2 - j*e
	l = k >> 63
	n = l&e + k
	h = base.I32_wrap_i64(n)
	i = 60
	E = base.I32_rem_u_s(h, i)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(E)
	F = base.I32_div_u_s(h, int32(3600))
	o = base.I64_extend_i32_u(F)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	G = base.I32_div_s(base.I32_wrap_i64(o*4294963696+n), i)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_s(G)
	f = j + l
	p = f + 719468
	if f < -719468 {
		goto c
	}
	q = p
d:
	r = base.I64_div_s(q, int64(146097))
	c = r*-146097 + p
	K = base.I64_div_u_s(c, int64(36524))
	L = base.I64_div_u_s(c, int64(146096))
	s = 1460
	N = base.I64_div_u_s(c, s)
	g = c + K - (L + N)
	O = base.I64_div_u_s(g, s)
	P = base.I64_div_u_s(g, int64(36500))
	t = base.I64_div_u_s(g, int64(365))
	u = c - O + P + t*-365
	v = u*5 + 2
	if uint64(v) < 1530 {
		goto e
	}
	w = -9
f:
	x = 153
	y = base.I64_div_u_s(v, x)
	z = w + y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Q = base.I64_div_u_s(y*x+2, int64(5))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u - Q + 1
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(base.B2i32(z < 3)) + (t + r*400)
g:
	H = Fn120(m, l0, l1, b, l3)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn320(m, b)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		return H
	}
a:
	return 0
b:
	B = Fn117(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	Fn342(m, b, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto g
c:
	q = f + 573372
	goto d
e:
	w = 3
	goto f
}
func Fn195(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, c, f, g int32
	var h int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(b-8)))
	if c == 0 {
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(h)
	return
a:
	Fn9523(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
c:
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn146(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	return
}
func Fn216(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, b, g, h, i, j, k, l int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = *(*int32)(unsafe.Add(a, uint32(g)+56))
	i = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn212(m, b-16, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	l = m.G0
	m.G0 = l + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn9523(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto d
	}
a:
	return
}
func Fn227(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, c, g, h, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		Fn9523(m)
		a = m.M
		f = m.ExcPending
		if f != 0 {
			return
		}
		return
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(b-12)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b-6))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b-7))))
	d = (g + h) & 3
	if c != d {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = c - d
	} else {
	}
	return
}
func Fn277(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	f := m.M
	var b, a int32
	var c, d, e int64
	if l0&3 == 0 {
		goto c
	}
a:
	a = 9365536
b:
	e = int64(*(*int32)(unsafe.Add(f, uint32(a+base.I32_wrap_i64(l1)<<2))))
	return l2 + e - 1
c:
	b = 9365472
	c = base.I64_rem_s(l0, int64(100))
	if c != 0 {
		a = b
		goto b
	}
	d = base.I64_rem_s(l0, int64(400))
	if d == 0 {
		a = b
		goto b
	}
	goto a
	goto a
}
func Fn283(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	if 9223372035 < uint64(l1) {
		return 10
	}
	if 999999999 < uint32(l2) {
		return 11
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0))) = l1
	b = 0
	c = (base.B2i32(l2 != b) | base.B2i32(l1 != 0)) & l3
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(c)
	return b
}
func Fn312(m *base.Module, l0 int32) {
	a := m.M
	var b, f, c, g, d, h, e, i, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e != 0 {
		goto i
	}
b:
	Fn9438(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
c:
	Fn9438(m, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto d
	}
a:
	return
e:
	Fn9438(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto f
g:
	Fn9438(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto h
i:
	Fn9438(m, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn321(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int64
	var f, g, h int32
	b = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	c = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	if b == c {
		goto a
	}
	if b < c {
		goto b
	}
	g = 1
c:
	h = g
d:
	return h
a:
	d = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	e = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	if d == e {
		h = 0
		goto d
	}
	if d < e {
		goto e
	}
	f = 1
f:
	return f
e:
	f = -1
	goto f
b:
	g = -1
	goto c
}
func Fn374(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, h, c, g, d, i, j, e, f, k int32
	b = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	if l0 == b {
		e = b
		f = b
	} else {
		g = 0
		d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		if d == g {
			e = b
			f = g
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(d)+32))
			j = *(*int32)(unsafe.Add(a, uint32(d)+28))
			e = i
			f = j
		}
	}
	Fn372(m, 1, l0, l1, l2, f, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	m.G0 = c + 16
	return
}
func Fn375(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, h, c, g, d, i, j, e, f, k int32
	b = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	if l0 == b {
		e = b
		f = b
	} else {
		g = 0
		d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		if d == g {
			e = b
			f = g
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(d)+32))
			j = *(*int32)(unsafe.Add(a, uint32(d)+28))
			e = i
			f = j
		}
	}
	Fn372(m, 2, l0, l1, l2, f, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	m.G0 = c + 16
	return
}
func Fn391(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, v, w, x, f, o, y, b, p, z, A, g, h, B, q, i int32
	var r, c, d, C, s, D, E, t, j, u, k, e, F, G, H, l int32
	_, _ = y, z
	n = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if v != 8 {
		l = n
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	f = x
e:
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if o != 0 {
		f = o
		goto e
	}
	y = 25526288
	b = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p == 0 {
		goto f
	}
	g = p
g:
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	q = *(*int32)(unsafe.Add(a, uint32(h+(B|g)<<2)))
	if q == -1 {
		goto h
	}
	i = q + h
	r = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if r == b {
		k = i
		goto c
	}
	c = i
	d = r
i:
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if C != g {
		goto a
	}
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s != D {
		goto a
	}
	E = Fn27942(m, d+16, b+16, s)
	a = m.M
	if E == 0 {
		k = c
		goto c
	}
a:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t == -1 {
		goto j
	}
	j = t + h
	u = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if u != b {
		c = j
		d = u
		goto i
	}
	k = j
c:
	e = k
d:
	if e == 0 {
		l = n
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = m.T0[F].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto k
	}
	l = G
b:
	return l
f:
	z = Fn11765(m, b)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = A
	goto g
h:
	e = 0
	goto d
j:
	e = 0
	goto d
k:
	return 0
}
func Fn413(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, b, g, h, d, i, j, k, e int32
	c = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn9654(m, g, h, 8719629, 3, c, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j == 6 {
		k = *(*int32)(unsafe.Add(a, uint32(d)))
		e = k
	} else {
		e = c
	}
	m.G0 = b + 16
	return e
}
func Fn414(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, b, g, h, d, i, j, k, e int32
	c = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn9654(m, g, h, 8392534, 8, c, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j == 6 {
		k = *(*int32)(unsafe.Add(a, uint32(d)))
		e = k
	} else {
		e = c
	}
	m.G0 = b + 16
	return e
}
func Fn420(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, b, g, h, i, c int32
	var j, k int64
	_ = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if b == 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+688))
	k = base.I64_div_u_s(j, int64(1000000000))
	c = base.I32_wrap_i64(k)
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return
a:
	Fn9523(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
e:
	return
b:
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	h = Fn9980(m, g, 8891476, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	return
c:
	c = 0
	goto d
}
func Fn421(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, b, g, h, i int32
	var j, k, c int64
	_ = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if b == 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+696))
	k = base.I64_div_u_s(j, int64(1000000000))
	c = k
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(c)
	return
a:
	Fn9523(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
e:
	return
b:
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	h = Fn9980(m, g, 8891476, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	return
c:
	c = 0
	goto d
}
func Fn531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, e, b, f, g, d, h, i, c int32
	a = 0
	e = m.G0
	b = e - 4096
	m.G0 = b
	f = Fn442(m, l0, l1, b, l2, a, a, a, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		c = a
		goto b
	}
	d = Fn14281(m, b, l3)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d != 0 {
		c = d
		goto b
	}
	Fn441(m)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
b:
	m.G0 = b + 4096
	return c
a:
	return 0
}
func Fn540(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = 0
	if 10 < uint32(l0) {
		b = c
		goto a
	}
	if int32(1)<<(uint(l0)%32)&49 != 0 {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[9])))
	e = Fn16055(m, d, 1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e != 0 {
		b = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	h = *(*int32)(unsafe.Add(a, _consts[11]))
	i = Fn15034(m, g, d, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	b = i
a:
	return b
b:
	return 0
}
func Fn546(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, j, b, c, k, g, e, f, l, n, h, i, o, p int32
	d = Fn15108(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = Fn27955(m, d)
	a = m.M
	c = Fn9485(m, b&-8+24)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	g = c + 16
	if b != 0 {
		goto c
	}
b:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(g+b))) = uint8(o)
	Fn9591(m, l1, c)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		return
	}
a:
	return
c:
	e = d
	f = g
d:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[12]))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(n)
	h = 1
	i = e + h
	if uint32(i) < uint32(d+b) {
		e = i
		f = f + h
		goto d
	}
	goto b
	goto b
}
func Fn548(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, i, f, d, e, j, k, g, h, l, n int32
	b = Fn27955(m, l0)
	a = m.M
	c = Fn9485(m, b&-8+24)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	f = c + 16
	if b != 0 {
		goto c
	}
a:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(f+b))) = uint8(l)
	Fn9591(m, l1, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
b:
	return
c:
	d = l0
	e = f
d:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[12]))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(k)
	g = 1
	h = d + g
	if uint32(h) < uint32(l0+b) {
		d = h
		e = e + g
		goto d
	}
	goto a
	goto a
}
func Fn621(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, e, c, f, a, h, i int32
	d = 65535
	g = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+104)))
	e = g + 1
	if uint32(d) <= uint32(e) {
		c = d
	} else {
		c = e
	}
	if l1 != 0 {
		f = l1
	} else {
		f = l0
	}
	a = Fn613(m, c<<3+56, f)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if a != 0 {
		i = 0
		*(*uint8)(unsafe.Add(b, uint32(a)+49)) = uint8(i)
		*(*uint16)(unsafe.Add(b, uint32(a)+50)) = uint16(c)
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = 0
	} else {
	}
	return a
}
func Fn622(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n int32
	if l0 != 0 {
		goto c
	}
d:
	return
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b != 0 {
		goto e
	}
f:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+49)))
	if f&1 != 0 {
		goto g
	}
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[l].(func(*base.Module, int32, int32))(m, l0, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto d
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[d].(func(*base.Module, int32, int32))(m, b, c)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto f
	}
b:
	return
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[i].(func(*base.Module, int32, int32))(m, g, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn632(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	i := m.M
	var a, b, d, e, f, g, c, h int32
	if l2 != 0 {
		goto a
	}
b:
	return 0
a:
	a = l0
	b = l1
	d = l2
c:
	e = int32(*(*uint8)(unsafe.Add(i, uint32(a))))
	f = int32(*(*uint8)(unsafe.Add(i, uint32(b))))
	if e != f {
		goto d
	}
	c = 1
	h = d - c
	if h != 0 {
		a = a + c
		b = b + c
		d = h
		goto c
	}
	goto b
d:
	if uint32(f) < uint32(e) {
		goto e
	}
	g = -1
f:
	return g
e:
	g = 1
	goto f
}
func Fn634(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, i, d, j int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if e != 0 {
		b = l1 + 1
		c = l0
		f = e
		for {
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(f)
			g = 1
			h = c + g
			i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
			if i != 0 {
				b = b + g
				c = h
				f = i
				continue
			}
			break
			break
		}
		d = h
	} else {
		d = l0
	}
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(j)
	return d - l0
}
func Fn695(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g int32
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
	Fn9577(m, l1, 8757858, 13, 23761888)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn9572(m, l1, 8617920, 13, 3053004)
	a = m.M
	g = m.ExcPending
	if g != 0 {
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
func Fn696(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h int32
	var i int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b-72))))
	if f == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b-68)))
	i = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(i)
	return
a:
	Fn9523(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
c:
	return
b:
	c = 0
	Fn11869(m, c, 8915167, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	return
}
func Fn702(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b-72))))
	if f == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b-68)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	return
a:
	Fn9523(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
c:
	return
b:
	c = 0
	Fn11869(m, c, 8915167, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	return
}
func Fn798(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, b, d, h, i, e int32
	_ = f
	c = *(*int32)(unsafe.Add(a, _consts[13]))
	if c != 0 {
		goto c
	}
d:
	e = 0
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(e)
	return e
c:
	f = Fn13278(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[13]))
	if b != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, _consts[13])) = 0
	goto d
a:
	return 0
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if d != 0 {
		goto g
	}
b:
	Fn9438(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto f
g:
	Fn9438(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn823(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, f, S, k, T, o, g, l, U, p, V, W, q, h, r int32
	var X, d, e, s, Y, n, t, u, Z, v, aa, w, x, y, i, z int32
	var j, A, B, C, D, E, F, b, c, G, H, I, J, K, L, N int32
	var O int32
	var P, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = Fn9485(m, (Q-int32(uint32(R^-1)>>30)&1)<<4 - -64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	P = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(f))) = P
	k = f + 16
	Fn11593(m, k, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = o
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == o {
		goto a
	}
	l = f + 48
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if U&2 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if p == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	W = *(*int32)(unsafe.Add(a, uint32(V+p)))
	q = W
d:
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	r = h + g<<4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if X != 1 {
		goto e
	}
	y = g & 3
	if y != 0 {
		goto f
	}
	E = l
	F = h
g:
	if uint32((g-1)&268435455) < 3 {
		goto a
	}
	b = E
	c = F
h:
	ad = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	G = 24
	af = *(*int64)(unsafe.Add(a, uint32(c+G)))
	*(*int64)(unsafe.Add(a, uint32(b+G))) = af
	H = 16
	ag = *(*int64)(unsafe.Add(a, uint32(c+H)))
	*(*int64)(unsafe.Add(a, uint32(b+H))) = ag
	I = 40
	ah = *(*int64)(unsafe.Add(a, uint32(c+I)))
	*(*int64)(unsafe.Add(a, uint32(b+I))) = ah
	J = 32
	ai = *(*int64)(unsafe.Add(a, uint32(c+J)))
	*(*int64)(unsafe.Add(a, uint32(b+J))) = ai
	K = 48
	aj = *(*int64)(unsafe.Add(a, uint32(c+K)))
	*(*int64)(unsafe.Add(a, uint32(b+K))) = aj
	L = 56
	ak = *(*int64)(unsafe.Add(a, uint32(c+L)))
	*(*int64)(unsafe.Add(a, uint32(b+L))) = ak
	N = -64
	O = c - N
	if O != r {
		b = b - N
		c = O
		goto h
	}
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 1
	return k
b:
	return 0
c:
	q = l0 + 32
	goto d
e:
	d = l
	e = h
i:
	s = 4
	Y = *(*int32)(unsafe.Add(a, uint32(e+s)))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(e+t)))
	*(*int32)(unsafe.Add(a, uint32(d+t))) = u
	*(*int32)(unsafe.Add(a, uint32(d+s))) = Y
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if u&65280 != 0 {
		goto j
	}
k:
	v = 12
	aa = *(*int32)(unsafe.Add(a, uint32(e+v)))
	*(*int32)(unsafe.Add(a, uint32(d+v))) = aa
	w = 16
	x = e + w
	if x != r {
		d = d + w
		e = x
		goto i
	}
	goto a
j:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Z + 1
	goto k
f:
	i = l
	z = y
	j = h
l:
	ab = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = ac
	A = 16
	B = i + A
	C = j + A
	D = z - 1
	if D != 0 {
		i = B
		z = D
		j = C
		goto l
	}
	E = B
	F = C
	goto g
}
func Fn930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, d, e, c, f, g, h int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if a == 0 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(a)+66)))
	if d == 1 {
		goto b
	}
c:
	c = 0
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c
	*(*uint8)(unsafe.Add(b, uint32(a)+66)) = uint8(c)
	f = *(*int32)(unsafe.Add(b, uint32(a)+48))
	*(*int32)(unsafe.Add(b, uint32(a))) = f
	g = *(*int32)(unsafe.Add(b, uint32(a)+52))
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = g
	h = *(*int32)(unsafe.Add(b, uint32(a)+60))
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = h
	return c
a:
	return -1
b:
	Fn12127(m, a)
	b = m.M
	e = m.ExcPending
	if e == 0 {
		goto c
	}
	return 0
}
func Fn1078(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, i, b, d, e, j, c, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if g == 2 {
		goto a
	}
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto c
	}
d:
	return
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn12556(m, h, l1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+40)) = 2
		goto b
	}
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = 2
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if j == e {
		goto e
	}
	c = 3
f:
	if uint32(c) < uint32(d) {
		goto g
	}
	f = c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	goto d
e:
	c = e
	goto f
g:
	f = d
	goto h
}
func Fn1084(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, d, j, e, f, g, k, h, b, l, n, o int32
	i = m.G0
	c = i - 16
	m.G0 = c
	d = Fn398(m, l0, c+15)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if d == l1 {
		goto d
	}
	if d == 0 {
		goto e
	}
	if l1 == 0 {
		goto f
	}
	e = d
	f = l1
g:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if g != k {
		goto h
	}
	h = 1
	if g != 0 {
		e = e + h
		f = f + h
		goto g
	}
	b = 1
a:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if l == 1 {
		goto i
	}
c:
	m.G0 = c + 16
	return base.B2i32(b != 0)
b:
	return 0
d:
	b = 1
	goto a
e:
	b = 0
	goto a
f:
	b = 0
	goto a
h:
	b = 0
	goto a
i:
	n = *(*int32)(unsafe.Add(a, _consts[15]))
	m.T0[n].(func(*base.Module, int32))(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn1328(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, g, b, h, d, i, j, f int32
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		b = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	b = g
a:
	if b == 0 {
		goto b
	}
	d = Fn1329(m, l0, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j&64 != 0 {
		goto e
	}
	f = 262
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	return 0
b:
	Fn1201(m, 11, 1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return -1
	}
c:
	return 0
d:
	return -1
e:
	f = 6
	goto f
}
func Fn1351(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, i, e, f, g, j, n, k, b, l, o, c int32
	h = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l1 == d {
		goto c
	}
	if d&1 != 0 {
		goto d
	}
	i = d
e:
	if i != 0 {
		c = h
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == l1 {
		goto f
	}
	if e == 0 {
		goto g
	}
	if l1 == 0 {
		goto h
	}
	f = e
	g = l1
i:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if j != n {
		goto j
	}
	k = 1
	if j != 0 {
		f = f + k
		g = g + k
		goto i
	}
	b = 1
a:
	if b == 0 {
		c = h
		goto b
	}
	l = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o != 0 {
		c = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	c = l
b:
	return c
c:
	return 1
d:
	i = 0
	goto e
f:
	b = 1
	goto a
g:
	b = 0
	goto a
h:
	b = 0
	goto a
j:
	b = 0
	goto a
}
func Fn1365(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, f, b, g, e int32
	c = 0
	if l0 == c {
		b = c
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		if d == 0 {
			b = c
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			b = f
		}
	}
	if b == 0 {
		Fn1201(m, 11, 1)
		a = m.M
		g = m.ExcPending
		if g != 0 {
			return 0
		}
		return -1
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e == 14 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = 10
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	return 0
}
func Fn1436(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, c, d, e, f, g, l, h, i, j, n, b, o, p int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 5 {
		goto d
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	return p
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if f == 0 {
		goto b
	}
	g = Fn12230(m, f, d)
	a = m.M
	if g != 0 {
		b = g
		goto c
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if l == 1 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if i == 0 {
		goto a
	}
	j = Fn12230(m, i, d)
	a = m.M
	if j != 0 {
		b = j
		goto c
	}
a:
	n = Fn12167(m, d)
	a = m.M
	b = n
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	if b == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = o
g:
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto g
}
func Fn1456(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, e, d, f, g, h, i, j, k, l int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != 0 {
		d = c
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = Fn1543(m, b, d, f, g, h, l1, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l + 1
	return
}
func Fn1472(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, g, f, b, c, h, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = g + 12
c:
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b
	if b == 0 {
		goto a
	}
	c = b
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h == 1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	if d != 0 {
		c = d
		goto d
	}
a:
	return
b:
	f = e + 24
	goto c
}
func Fn1484(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, k, c, l, f, d, g, n, h, i, j int32
	b = 0
	if l0 == b {
		c = b
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)))
		if e == 0 {
			c = b
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(e)))
			c = k
		}
	}
	if c == 0 {
		Fn1201(m, 11, 1)
		a = m.M
		l = m.ExcPending
		if l != 0 {
			return 0
		}
		return -1
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f != 0 {
		d = f
		g = b
		for {
			n = *(*int32)(unsafe.Add(a, uint32(d)+4))
			h = g + base.B2i32(n == 1)
			i = *(*int32)(unsafe.Add(a, uint32(d)+24))
			if i != 0 {
				d = i
				g = h
				continue
			}
			break
			break
		}
		j = h
	} else {
		j = b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	return 0
}
func Fn1516(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, e, b, g, h, c, i, j int32
	d = Fn1515(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	e = d - 16
	b = e - -64
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if g != 0 {
		goto b
	}
c:
	c = Fn1213(m, e, 0)
	a = m.M
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if i != 0 {
		goto d
	}
e:
	return d
a:
	return 0
b:
	Fn11796(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto c
d:
	Fn11796(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto e
}
func Fn1531(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, f, S, o, k, T, p, g, l, U, q, V, W, r, h int32
	var s, X, d, e, t, Y, n, u, v, Z, w, aa, x, y, z, i int32
	var A, j, B, C, D, E, F, G, b, c, H, I, J, K, L, N int32
	var O, P int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = Fn9485(m, (Q-int32(uint32(R^-1)>>30)&1)<<4+120)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	o = 72
	base.MemoryFill(m, f, int32(0), o)
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 25535156
	k = f + o
	Fn11593(m, k, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = p
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == p {
		goto a
	}
	l = f + 104
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if U&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	W = *(*int32)(unsafe.Add(a, uint32(V+q)))
	r = W
d:
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	s = h + g<<4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if X != 1 {
		goto e
	}
	z = g & 3
	if z != 0 {
		goto f
	}
	F = l
	G = h
g:
	if uint32((g-1)&268435455) < 3 {
		goto a
	}
	b = F
	c = G
h:
	ad = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	H = 24
	af = *(*int64)(unsafe.Add(a, uint32(c+H)))
	*(*int64)(unsafe.Add(a, uint32(b+H))) = af
	I = 16
	ag = *(*int64)(unsafe.Add(a, uint32(c+I)))
	*(*int64)(unsafe.Add(a, uint32(b+I))) = ag
	J = 40
	ah = *(*int64)(unsafe.Add(a, uint32(c+J)))
	*(*int64)(unsafe.Add(a, uint32(b+J))) = ah
	K = 32
	ai = *(*int64)(unsafe.Add(a, uint32(c+K)))
	*(*int64)(unsafe.Add(a, uint32(b+K))) = ai
	L = 48
	aj = *(*int64)(unsafe.Add(a, uint32(c+L)))
	*(*int64)(unsafe.Add(a, uint32(b+L))) = aj
	N = 56
	ak = *(*int64)(unsafe.Add(a, uint32(c+N)))
	*(*int64)(unsafe.Add(a, uint32(b+N))) = ak
	O = -64
	P = c - O
	if P != s {
		b = b - O
		c = P
		goto h
	}
a:
	return k
b:
	return 0
c:
	r = l0 + 32
	goto d
e:
	d = l
	e = h
i:
	t = 4
	Y = *(*int32)(unsafe.Add(a, uint32(e+t)))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	u = 8
	v = *(*int32)(unsafe.Add(a, uint32(e+u)))
	*(*int32)(unsafe.Add(a, uint32(d+u))) = v
	*(*int32)(unsafe.Add(a, uint32(d+t))) = Y
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if v&65280 != 0 {
		goto j
	}
k:
	w = 12
	aa = *(*int32)(unsafe.Add(a, uint32(e+w)))
	*(*int32)(unsafe.Add(a, uint32(d+w))) = aa
	x = 16
	y = e + x
	if y != s {
		d = d + x
		e = y
		goto i
	}
	goto a
j:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Z + 1
	goto k
f:
	i = l
	A = z
	j = h
l:
	ab = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = ac
	B = 16
	C = i + B
	D = j + B
	E = A - 1
	if E != 0 {
		i = C
		A = E
		j = D
		goto l
	}
	F = C
	G = D
	goto g
}
func Fn1542(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, c int32
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != e {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f == 9 {
		goto b
	}
	b = l0
c:
	if b == l1 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		b = c
		goto c
	}
a:
	return 0
b:
	return -1
d:
	return -1
}
func Fn1633(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, b, c, g, h, i, j, k int32
	_ = h
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto c
	}
	Fn11595(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = l0 - 16
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c != 0 {
		goto d
	}
b:
	Fn1628(m, l0-40)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = m.G0
	m.G0 = k + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	Fn13187(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn395(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var e, a, b, f, c, d int32
	e = 0
	if l2 == e {
		goto b
	}
	a = e
c:
	b = Fn9235(m, l0, l1+a, l2-a)
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	switch b + 1 {
	case 0:
		d = b
		goto a
	case 1:
		goto e
	default:
	}
	c = a + b
	if uint32(c) < uint32(l2) {
		a = c
		goto c
	}
	d = c
a:
	return d
b:
	return 0
e:
	d = a
	goto a
d:
	return 0
}
func Fn1709(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g int32
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(b, _consts[16]))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 12
	f = Fn9560(m, d, 9067766, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	if f != -1 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	} else {
	}
	m.G0 = a + 16
	return
}
func Fn1738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	h := m.M
	var a, b, c, d, e, f, g int32
	if l2 != 0 {
		goto a
	}
b:
	return 0
a:
	a = l0
	b = l1
	c = l2
c:
	d = int32(*(*int8)(unsafe.Add(h, uint32(a))))
	e = int32(*(*uint16)(unsafe.Add(h, uint32(b))))
	if d != e {
		goto d
	}
	f = 1
	g = c - f
	if g != 0 {
		a = a + f
		b = b + 2
		c = g
		goto c
	}
	goto b
d:
	return d&255 - e
}
func Fn1821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, g, d, b, e, h, i, j, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l1&128 != 0 {
		goto b
	}
	d = 3
c:
	b = 0
	e = Fn7548(m, c+16, g, 1, d, b, b, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn11796(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if j&64 != 0 {
		goto d
	}
	f = 262
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	return 0
b:
	d = 0
	goto c
a:
	return 0
d:
	f = 6
	goto e
}
func Fn1887(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e, f, g, d, h, i, j int32
	_, _ = e, h
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b != 0 {
		goto b
	}
c:
	Fn9438(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c != 0 {
		goto d
	}
	d = b
e:
	h = Fn9230(m, d, 3)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto c
d:
	e = Fn9240(m, b, l0+36, c)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		d = g
		goto e
	}
a:
	return
}
func Fn1978(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, f, b, g, c, h, i int32
	var e, j, k int64
	_ = h
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	e = 1000000000
	h = Fn27713(m, d, e, c+8)
	a = m.M
	j = *(*int64)(unsafe.Add(a, uint32(c)+8))
	k = base.I64_div_u_s(j, e)
	m.G0 = c + 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = base.I32_wrap_i64(k) * 42
	i = Fn1979(m, l0, b+12)
	a = m.M
	m.G0 = b + 32
	return i
}
func Fn2021(m *base.Module, l0 float64, l1 float64) float64 {
	a := m.M
	var o, d, p, h, i, q, r, s, t, b, e, u, j, k, v, w float64
	var x, y, c, z float64
	var A, f, l, B, C, g, n, D int32
	o = base.F64_div(l0, l1)
	d = base.F64_mul(o, float64(6.283185307179586))
	A = m.G0
	f = A - 16
	m.G0 = f
	l = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d))>>32)) & 2147483647
	if uint32(l) <= 1072243195 {
		if uint32(l) < 1044816030 {
			b = float64(1)
		} else {
			p = Fn27827(m, d, float64(0))
			a = m.M
			b = p
		}
	} else {
		if 2146435072 <= uint32(l) {
			b = base.F64_sub(d, d)
		} else {
			B = Fn27828(m, d, f)
			a = m.M
			h = *(*float64)(unsafe.Add(a, uint32(f)+8))
			i = *(*float64)(unsafe.Add(a, uint32(f)))
			switch B&3 - 1 {
			case 0:
				r = Fn27829(m, i, h, 1)
				a = m.M
				b = base.F64_neg(r)
			case 1:
				s = Fn27827(m, i, h)
				a = m.M
				b = base.F64_neg(s)
			case 2:
				t = Fn27829(m, i, h, 1)
				a = m.M
				b = t
			default:
				q = Fn27827(m, i, h)
				a = m.M
				b = q
			}
		}
	}
	m.G0 = f + 16
	e = base.F64_mul(o, float64(3.141592653589793))
	C = m.G0
	g = C - 16
	m.G0 = g
	n = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if uint32(n) <= 1072243195 {
		if uint32(n) < 1044816030 {
			c = float64(1)
		} else {
			u = Fn27827(m, e, float64(0))
			a = m.M
			c = u
		}
	} else {
		if 2146435072 <= uint32(n) {
			c = base.F64_sub(e, e)
		} else {
			D = Fn27828(m, e, g)
			a = m.M
			j = *(*float64)(unsafe.Add(a, uint32(g)+8))
			k = *(*float64)(unsafe.Add(a, uint32(g)))
			switch D&3 - 1 {
			case 0:
				w = Fn27829(m, k, j, 1)
				a = m.M
				c = base.F64_neg(w)
			case 1:
				x = Fn27827(m, k, j)
				a = m.M
				c = base.F64_neg(x)
			case 2:
				y = Fn27829(m, k, j, 1)
				a = m.M
				c = y
			default:
				v = Fn27827(m, k, j)
				a = m.M
				c = v
			}
		}
	}
	m.G0 = g + 16
	z = Fn2004(m, l0, l0)
	a = m.M
	return base.F64_mul(base.F64_add(base.F64_mul(b, float64(0.07999999821186066)), base.F64_add(base.F64_mul(c, float64(0.5)), float64(0.41999998688697815))), z)
}
func Fn2025(m *base.Module, l0 float64, l1 float64) float64 {
	a := m.M
	var c, i, e, f, j, k, l, n, b, h float64
	var o, d, g, p int32
	if base.F64_le(base.F64_abs(l0), float64(1)) != 0 {
		c = base.F64_mul(l0, float64(3.141592653589793))
		o = m.G0
		d = o - 16
		m.G0 = d
		g = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
		if uint32(g) <= 1072243195 {
			if uint32(g) < 1044816030 {
				b = float64(1)
			} else {
				i = Fn27827(m, c, float64(0))
				a = m.M
				b = i
			}
		} else {
			if 2146435072 <= uint32(g) {
				b = base.F64_sub(c, c)
			} else {
				p = Fn27828(m, c, d)
				a = m.M
				e = *(*float64)(unsafe.Add(a, uint32(d)+8))
				f = *(*float64)(unsafe.Add(a, uint32(d)))
				switch p&3 - 1 {
				case 0:
					k = Fn27829(m, f, e, 1)
					a = m.M
					b = base.F64_neg(k)
				case 1:
					l = Fn27827(m, f, e)
					a = m.M
					b = base.F64_neg(l)
				case 2:
					n = Fn27829(m, f, e, 1)
					a = m.M
					b = n
				default:
					j = Fn27827(m, f, e)
					a = m.M
					b = j
				}
			}
		}
		m.G0 = d + 16
		h = base.F64_mul(base.F64_add(b, float64(1)), float64(0.5))
	} else {
		h = float64(0)
	}
	return h
}
func Fn2029(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, i, d int32
	e = -1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c < 0 {
		d = e
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if f <= c {
			d = e
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(b)+4))
			if g <= c {
				d = e
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b)))
				i = int32(*(*uint8)(unsafe.Add(a, uint32(h+c))))
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + 1
				d = i
			}
		}
	}
	return d
}
func Fn2045(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.T0[b].(func(*base.Module, int32, int32))(m, l1, int32(uint32(l0)>>24))
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.T0[d].(func(*base.Module, int32, int32))(m, l1, int32(uint32(l0)>>16)&255)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.T0[f].(func(*base.Module, int32, int32))(m, l1, int32(uint32(l0)>>8)&255)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.T0[h].(func(*base.Module, int32, int32))(m, l1, l0&255)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
a:
	return
}
func Fn2048(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, d, g, h, e, i, j, b int32
	c = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = m.T0[f].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d == -1 {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d << 8
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = m.T0[h].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e == -1 {
		b = c
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + e
	b = 1
b:
	return b
a:
	return 0
}
func Fn2049(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, h, i, e, j, f, k, b int32
	c = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = m.T0[g].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if d == -1 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = m.T0[i].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if e == -1 {
		b = c
		goto a
	}
	f = 1
	if l0 == 0 {
		b = f
		goto a
	}
	k = e<<8 | d
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(k)
	b = f
a:
	return b
b:
	return 0
}
func Fn2068(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h, i float64
	d = *(*float64)(unsafe.Add(a, uint32(l2)+32))
	b = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	f = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(d, base.F64_add(base.F64_mul(b, e), base.F64_mul(c, f)))
	g = *(*float64)(unsafe.Add(a, uint32(l2)+40))
	h = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	i = *(*float64)(unsafe.Add(a, uint32(l2)+24))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_add(g, base.F64_add(base.F64_mul(b, h), base.F64_mul(c, i)))
	return 1
}
func Fn2085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var b, c, d, a int32
	b = 0
	if l0|l1|l2 < b {
		return 1
	}
	if l0 == 0 {
		a = b
	} else {
		if l1 == 0 {
			a = b
		} else {
			if l2 == 0 {
				a = b
			} else {
				c = base.I32_div_u_s(int32(2147483647), l1)
				if c < l0 {
					a = 1
				} else {
					d = base.I32_div_u_s(c, l2)
					a = base.B2i32(d < l0)
				}
			}
		}
	}
	return a
}
func Fn2102(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k int32
	_ = h
	c = m.G0
	b = c - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	d = Fn11842(m, b+12, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, j)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn2158(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = c ^ -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	d = int32(uint32(b) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(d)
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = int32(uint32(f) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(g)
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	return
}
func Fn2159(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = c ^ -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	d = int32(uint32(b) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(d)
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = int32(uint32(f) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(g)
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	return
}
func Fn2229(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 81985529216486895
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -81985529216486896
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1167088121787636991
	return
}
func Fn2237(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4942790177982912921
	return
}
func Fn2241(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = -4685344894838272089
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 7518782744944446257
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -644479594506691305
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3926247204440088280
	return
}
func Fn2251(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b int32
	var e, f, g, h int64
	d = m.G0
	c = -64
	b = d + c
	m.G0 = b
	Fn2250(m, b, l1)
	a = m.M
	e = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
	f = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b - c
	return
}
func Fn2252(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e int32
	var f, g, h int64
	d = m.G0
	c = -64
	b = d + c
	m.G0 = b
	Fn2250(m, b, l1)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	f = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b - c
	return
}
func Fn2257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, f, g, e, b int32
	if l1 != 101 {
		b = -1
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		d = Fn2301(m, l0, l2, 9130077)
		a = m.M
		if d != 0 {
			b = d
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(c)+204))
			g = *(*int32)(unsafe.Add(a, uint32(c)+200))
			if uint32(int32(uint32(g)>>3)) <= uint32(f) {
				e = -2000
			} else {
				e = 0
			}
			b = e
		}
	}
	return b
}
func Fn2266(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	base.MemoryFill(m, l0+24, int32(0), int32(80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -1110518062304271993
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -81985529216486896
	*(*int64)(unsafe.Add(a, uint32(l0))) = 81985529216486895
	b = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+100)) = uint8(b)
	return
}
func Fn2355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, e, b, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(d) <= 63 {
		goto a
	}
	c = -1
b:
	return c
a:
	if l5&20 != 0 {
		goto c
	}
d:
	if l1 != 0 {
		goto e
	}
	b = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l2+l3))) = b
	c = 0
	goto b
c:
	Fn8924(m, 8426250, 8192, 8911436, 0)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto d
	}
	return 0
e:
	b = l1 + 16
	goto f
}
func Fn2356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, e, b, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(d) <= 63 {
		goto a
	}
	c = -1
b:
	return c
a:
	if l5&20 != 0 {
		goto c
	}
d:
	if l1 != 0 {
		goto e
	}
	b = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l2+l3))) = b
	c = 0
	goto b
c:
	Fn8924(m, 8426250, 8192, 8911393, 0)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto d
	}
	return 0
e:
	b = l1 + 16
	goto f
}
func Fn2357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, e, b, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(d) <= 63 {
		goto a
	}
	c = -1
b:
	return c
a:
	if l5&20 != 0 {
		goto c
	}
d:
	if l1 != 0 {
		goto e
	}
	b = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l2+l3))) = b
	c = 0
	goto b
c:
	Fn8924(m, 8426250, 8192, 8911478, 0)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto d
	}
	return 0
e:
	b = l1 + 16
	goto f
}
func Fn2371(m *base.Module, l0 int32) {
	a := m.M
	var c, b, e, f, d, g int32
	if l0 != 0 {
		goto b
	}
	c = 25536356
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b != 0 {
		goto d
	}
e:
	return
b:
	c = l0
	goto c
d:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if e&64 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	d = f - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto f
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto e
f:
	return
}
func Fn2397(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, S, d, T, o, k, U, p, g, l, V, q, W, X, r, h int32
	var s, Y, e, f, t, Z, n, u, v, aa, w, ab, x, y, z, i int32
	var A, j, B, C, D, E, F, G, b, c, H, I, J, K, L, N int32
	var O, P int32
	var Q, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn9485(m, (R-int32(uint32(S^-1)>>30)&1)<<4 - -64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(d))) = Q
	if d != 0 {
		goto d
	}
	o = 25536356
e:
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	k = d + 16
	Fn11593(m, k, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = p
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == p {
		goto a
	}
	l = d + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if V&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	X = *(*int32)(unsafe.Add(a, uint32(W+q)))
	r = X
f:
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	s = h + g<<4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Y != 1 {
		goto g
	}
	z = g & 3
	if z != 0 {
		goto h
	}
	F = l
	G = h
i:
	if uint32((g-1)&268435455) < 3 {
		goto a
	}
	b = F
	c = G
j:
	ae = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	H = 24
	ag = *(*int64)(unsafe.Add(a, uint32(c+H)))
	*(*int64)(unsafe.Add(a, uint32(b+H))) = ag
	I = 16
	ah = *(*int64)(unsafe.Add(a, uint32(c+I)))
	*(*int64)(unsafe.Add(a, uint32(b+I))) = ah
	J = 40
	ai = *(*int64)(unsafe.Add(a, uint32(c+J)))
	*(*int64)(unsafe.Add(a, uint32(b+J))) = ai
	K = 32
	aj = *(*int64)(unsafe.Add(a, uint32(c+K)))
	*(*int64)(unsafe.Add(a, uint32(b+K))) = aj
	L = 48
	ak = *(*int64)(unsafe.Add(a, uint32(c+L)))
	*(*int64)(unsafe.Add(a, uint32(b+L))) = ak
	N = 56
	al = *(*int64)(unsafe.Add(a, uint32(c+N)))
	*(*int64)(unsafe.Add(a, uint32(b+N))) = al
	O = -64
	P = c - O
	if P != s {
		b = b - O
		c = P
		goto j
	}
a:
	return k
b:
	return 0
d:
	o = d
	goto e
c:
	r = l0 + 32
	goto f
g:
	e = l
	f = h
k:
	t = 4
	Z = *(*int32)(unsafe.Add(a, uint32(f+t)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	u = 8
	v = *(*int32)(unsafe.Add(a, uint32(f+u)))
	*(*int32)(unsafe.Add(a, uint32(e+u))) = v
	*(*int32)(unsafe.Add(a, uint32(e+t))) = Z
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if v&65280 != 0 {
		goto l
	}
m:
	w = 12
	ab = *(*int32)(unsafe.Add(a, uint32(f+w)))
	*(*int32)(unsafe.Add(a, uint32(e+w))) = ab
	x = 16
	y = f + x
	if y != s {
		e = e + x
		f = y
		goto k
	}
	goto a
l:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
	goto m
h:
	i = l
	A = z
	j = h
n:
	ac = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = ad
	B = 16
	C = i + B
	D = j + B
	E = A - 1
	if E != 0 {
		i = C
		A = E
		j = D
		goto n
	}
	F = C
	G = D
	goto i
}
func Fn2406(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	_, _, _ = b, e, g
	b = 25536368
	c = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	d = 1
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(d)
	e = 25536364
	f = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = 0
	g = Fn2405(m, l0, l0+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = f
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(c)
	return
}
func Fn2421(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j int32
	b = m.G0
	m.G0 = b - 32
	c = m.G0
	if c < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	e = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.T0[e].(func(*base.Module, int32))(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.T0[g].(func(*base.Module, int32))(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn11796(m, l0+88)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	j = m.G0
	m.G0 = j + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn2433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, b, d, h, i, j int32
	_, _ = e, h
	if l2 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if b == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	return b
a:
	c = 0
	e = Fn9980(m, c, 8899809, c)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return 0
	}
c:
	return 0
b:
	d = 0
	h = Fn9980(m, d, 8905174, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	return 0
}
func Fn2434(m *base.Module, l0 int32) {
	a := m.M
	var c, b, e, d, f, g, h int32
	c = l0 - 8
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b != 0 {
		goto b
	}
c:
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	d = e - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g&-1008 != 0 {
		goto a
	}
	Fn11207(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto e
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto c
d:
	Fn11591(m, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto a
	}
e:
	return
}
func Fn2500(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	_, _, _ = b, e, g
	b = 25536368
	c = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	d = 1
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(d)
	e = 25536364
	f = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = 0
	g = Fn2499(m, l0, l0+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = f
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(c)
	return
}
func Fn2515(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	_, _, _ = b, e, g
	b = 25536368
	c = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	d = 1
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(d)
	e = 25536364
	f = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = 0
	g = Fn2514(m, l0, l0+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = f
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(c)
	return
}
func Fn2520(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, f, S, T, k, U, o, g, l, V, p, W, X, q, h int32
	var r, Y, d, e, s, Z, n, t, u, aa, v, ab, w, x, y, i int32
	var z, j, A, B, C, D, E, F, b, c, G, H, I, J, K, L int32
	var N, O int32
	var P, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = Fn9485(m, (Q-int32(uint32(R^-1)>>30)&1)<<4 - -64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	P = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(f))) = P
	Fn2501(m, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = f + 16
	Fn11593(m, k, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = o
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == o {
		goto b
	}
	l = f + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if V&2 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if p == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	X = *(*int32)(unsafe.Add(a, uint32(W+p)))
	q = X
d:
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	r = h + g<<4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Y != 1 {
		goto e
	}
	y = g & 3
	if y != 0 {
		goto f
	}
	E = l
	F = h
g:
	if uint32((g-1)&268435455) < 3 {
		goto b
	}
	b = E
	c = F
h:
	ae = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	G = 24
	ag = *(*int64)(unsafe.Add(a, uint32(c+G)))
	*(*int64)(unsafe.Add(a, uint32(b+G))) = ag
	H = 16
	ah = *(*int64)(unsafe.Add(a, uint32(c+H)))
	*(*int64)(unsafe.Add(a, uint32(b+H))) = ah
	I = 40
	ai = *(*int64)(unsafe.Add(a, uint32(c+I)))
	*(*int64)(unsafe.Add(a, uint32(b+I))) = ai
	J = 32
	aj = *(*int64)(unsafe.Add(a, uint32(c+J)))
	*(*int64)(unsafe.Add(a, uint32(b+J))) = aj
	K = 48
	ak = *(*int64)(unsafe.Add(a, uint32(c+K)))
	*(*int64)(unsafe.Add(a, uint32(b+K))) = ak
	L = 56
	al = *(*int64)(unsafe.Add(a, uint32(c+L)))
	*(*int64)(unsafe.Add(a, uint32(b+L))) = al
	N = -64
	O = c - N
	if O != r {
		b = b - N
		c = O
		goto h
	}
b:
	return k
a:
	return 0
c:
	q = l0 + 32
	goto d
e:
	d = l
	e = h
i:
	s = 4
	Z = *(*int32)(unsafe.Add(a, uint32(e+s)))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(e+t)))
	*(*int32)(unsafe.Add(a, uint32(d+t))) = u
	*(*int32)(unsafe.Add(a, uint32(d+s))) = Z
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if u&65280 != 0 {
		goto j
	}
k:
	v = 12
	ab = *(*int32)(unsafe.Add(a, uint32(e+v)))
	*(*int32)(unsafe.Add(a, uint32(d+v))) = ab
	w = 16
	x = e + w
	if x != r {
		d = d + w
		e = x
		goto i
	}
	goto b
j:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
	goto k
f:
	i = l
	z = y
	j = h
l:
	ac = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = ad
	A = 16
	B = i + A
	C = j + A
	D = z - 1
	if D != 0 {
		i = B
		z = D
		j = C
		goto l
	}
	E = B
	F = C
	goto g
}
func Fn2540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, a, f, c, d, g, h int32
	e = m.G0
	a = e - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	Fn26020(m, l0, l1, l2, a+12)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = -1
b:
	d = c + 1
	g = Fn26023(m, l0)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != -1 {
		c = d
		goto b
	}
	m.G0 = a + 16
	return d
a:
	return 0
}
func Fn2542(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var b, a, c, d, g, e int32
	b = 0
	if l1 == b {
		goto c
	}
	a = b
d:
	c = l0 + a
	d = int32(*(*int8)(unsafe.Add(f, uint32(c))))
	if d < 0 {
		goto a
	}
	if d == 13 {
		goto e
	}
b:
	e = a + 1
	if l1 != e {
		a = e
		goto d
	}
	return l1
c:
	return l1
a:
	return -1
e:
	g = int32(*(*uint8)(unsafe.Add(f, uint32(c+1))))
	if g == 10 {
		goto a
	}
	goto b
	goto b
}
func Fn2556(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, c, f, g, h, i, j, k int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	b = l0 - 8
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c != 0 {
		goto c
	}
d:
	Fn2371(m, l0-16)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn11595(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = m.G0
	m.G0 = k + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = Fn24037(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn24872(m, f)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 0
		goto d
	}
a:
	return
}
func Fn2650(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_, _ = c, e
	c = 25536368
	d = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	b = 1
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(b)
	e = 25536364
	f = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = 0
	Fn2648(m, l0, l0+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = f
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(d)
	return
}
func Fn2669(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	_, _, _ = b, e, g
	b = 25536368
	c = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	d = 1
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(d)
	e = 25536364
	f = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = 0
	g = Fn2668(m, l0, l0+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = f
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(c)
	return
}
func Fn2690(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	_, _, _ = b, e, g
	b = 25536368
	c = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	d = 1
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(d)
	e = 25536364
	f = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = 0
	g = Fn2689(m, l0, l0+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = f
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(c)
	return
}
func Fn2765(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, S, d, T, k, U, o, g, l, V, p, W, X, q, h, r int32
	var Y, e, f, s, Z, n, t, u, aa, v, ab, w, x, y, i, z int32
	var j, A, B, C, D, E, F, b, c, G, H, I, J, K, L, N int32
	var O, P int32
	var Q, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn9485(m, (R-int32(uint32(S^-1)>>30)&1)<<4 - -64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(d))) = Q
	k = d + 16
	Fn11593(m, k, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = o
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == o {
		goto a
	}
	l = d + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if V&2 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if p == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	X = *(*int32)(unsafe.Add(a, uint32(W+p)))
	q = X
d:
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	r = h + g<<4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Y != 1 {
		goto e
	}
	y = g & 3
	if y != 0 {
		goto f
	}
	E = l
	F = h
g:
	if uint32((g-1)&268435455) < 3 {
		goto a
	}
	b = E
	c = F
h:
	ae = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	G = 24
	ag = *(*int64)(unsafe.Add(a, uint32(c+G)))
	*(*int64)(unsafe.Add(a, uint32(b+G))) = ag
	H = 16
	ah = *(*int64)(unsafe.Add(a, uint32(c+H)))
	*(*int64)(unsafe.Add(a, uint32(b+H))) = ah
	I = 40
	ai = *(*int64)(unsafe.Add(a, uint32(c+I)))
	*(*int64)(unsafe.Add(a, uint32(b+I))) = ai
	J = 32
	aj = *(*int64)(unsafe.Add(a, uint32(c+J)))
	*(*int64)(unsafe.Add(a, uint32(b+J))) = aj
	K = 48
	ak = *(*int64)(unsafe.Add(a, uint32(c+K)))
	*(*int64)(unsafe.Add(a, uint32(b+K))) = ak
	L = 56
	al = *(*int64)(unsafe.Add(a, uint32(c+L)))
	*(*int64)(unsafe.Add(a, uint32(b+L))) = al
	N = -64
	O = c - N
	if O != r {
		b = b - N
		c = O
		goto h
	}
a:
	if d != 0 {
		goto i
	}
	P = 25536356
j:
	*(*int64)(unsafe.Add(a, uint32(P))) = 0
	return k
b:
	return 0
c:
	q = l0 + 32
	goto d
e:
	e = l
	f = h
k:
	s = 4
	Z = *(*int32)(unsafe.Add(a, uint32(f+s)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(f+t)))
	*(*int32)(unsafe.Add(a, uint32(e+t))) = u
	*(*int32)(unsafe.Add(a, uint32(e+s))) = Z
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if u&65280 != 0 {
		goto l
	}
m:
	v = 12
	ab = *(*int32)(unsafe.Add(a, uint32(f+v)))
	*(*int32)(unsafe.Add(a, uint32(e+v))) = ab
	w = 16
	x = f + w
	if x != r {
		e = e + w
		f = x
		goto k
	}
	goto a
l:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
	goto m
f:
	i = l
	z = y
	j = h
n:
	ac = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = ad
	A = 16
	B = i + A
	C = j + A
	D = z - 1
	if D != 0 {
		i = B
		z = D
		j = C
		goto n
	}
	E = B
	F = C
	goto g
i:
	P = d
	goto j
}
func Fn2811(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	_, _, _ = b, e, g
	b = 25536368
	c = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	d = 1
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(d)
	e = 25536364
	f = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = 0
	g = Fn2812(m, l0, l0+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = f
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(c)
	return
}
func Fn2891(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, a, g, h, i, c, d, e int32
	f = m.G0
	a = f - 16
	m.G0 = a
	Fn2371(m, 0)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn2847(m, l0, a+12)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if base.B2i32(uint32(c) < 160)&base.B2i32(uint32(c-127) < 4294967201) != 0 {
		goto c
	}
	d = 2
d:
	e = d
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
	m.G0 = a + 16
	return
a:
	return
b:
	e = 1
	goto e
c:
	d = 3
	goto d
}
func Fn2966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, f, c, d int32
	if uint32(l3) < 17 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = Fn2981(m, e, l3+1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	if b != 0 {
		c = b
		goto a
	}
	return 2
a:
	if l3 != 0 {
		goto d
	}
e:
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(c+l3))) = uint8(d)
	return d
b:
	c = l1
	goto a
c:
	return 0
d:
	base.MemoryCopy(m, c, l2, l3)
	goto e
}
func Fn2972(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, b, j, k, c, l, n int32
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = Fn2962(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = Fn2980(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto c
	}
	c = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	l = Fn3532(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return l
b:
	return 0
a:
	return 0
c:
	j = Fn3532(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = j
	goto d
}
func Fn2980(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, i, j, k, l, c, n, o, d int32
	if l0 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = Fn2977(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto c
	}
	c = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	if l1 != 0 {
		goto e
	}
	d = l0
f:
	return d
b:
	return 0
a:
	return 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	i = Fn2962(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	k = Fn3532(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
	goto d
e:
	n = Fn3532(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
	goto f
}
func Fn2991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, a, e, f, d int32
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	a = Fn2981(m, l1, l3+1)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if a == 0 {
		d = c
		goto a
	}
	if l3 != 0 {
		goto c
	}
d:
	f = 0
	*(*uint8)(unsafe.Add(b, uint32(a+l3))) = uint8(f)
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l3
	*(*int32)(unsafe.Add(b, uint32(l0))) = a
	d = a
a:
	return d
b:
	return 0
c:
	base.MemoryCopy(m, a, l2, l3)
	goto d
}
func Fn2994(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, b, h, c, i, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l2^-1) < uint32(f) {
		d = e
		goto a
	}
	g = l2 + f
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(b-4)))
	if uint32(g) <= uint32(h) {
		goto b
	}
	c = Fn2983(m, l1, b, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	if c == 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	d = c
a:
	return d
b:
	return b
c:
	return 0
}
func Fn3108(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, d, e, h, f, b, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = g - c
	e = 52
	h = base.I32_div_s(d, e)
	f = (h + 1025) * e
	b = Fn3530(m, c, f)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	if b == 0 {
		return 2
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + b
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + f
	return 0
}
func Fn3123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, o, p, q, r, g, s, t, h, i, b, j, k, u, v, l int32
	var n, f, w, x, c, y, d int32
	e = 0
	if l1 == e {
		d = e
		goto a
	}
	if l2 == 0 {
		d = e
		goto a
	}
	o = 20859936
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2-1))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[19]))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[19]))))
	s = *(*int32)(unsafe.Add(a, _consts[20]))
	t = base.I32_rem_u_s(q*(g*g)+l2, s)
	h = t << 4
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	if i == 0 {
		goto b
	}
	b = h + 20859952
	j = i
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l2 == k {
		goto d
	}
	if uint32(l2) < uint32(k) {
		goto b
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = v << 4
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[22])))
	if n != 0 {
		b = o + l
		j = n
		goto c
	}
b:
	f = 0
f:
	if f != 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, _consts[23]))
	c = Fn2973(m, l0, x, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto h
	}
	if c == 0 {
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c
	d = c
a:
	return d
d:
	u = Fn3001(m, j, l1, l2)
	a = m.M
	if u == 0 {
		goto e
	}
	f = b
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	return w
h:
	return 0
}
func Fn3132(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h int32
	var i, j int64
	d = m.G0
	b = d - 16
	m.G0 = b
	i = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(e)+88))
	Fn3143(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2992(m, b+8, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2992(m, b, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = b + 16
		return 0
	}
a:
	return 0
}
func Fn3141(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, c, g, h, i, j, k, l, n, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	b = Fn2982(m, e, 52)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	h = Fn3142(m, b, l1, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto c
	}
	d = b
d:
	return d
a:
	return 0
b:
	return 0
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j)+76))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
	goto d
}
func Fn3143(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k, l int32
	_, _ = g, j
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c != 0 {
		goto b
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	j = Fn2984(m, i, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	l = m.G0
	m.G0 = l + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = m.T0[c].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto c
	}
d:
	return
}
func Fn3337(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, e, f, g, a, h, i, j int32
	if l0 != 0 {
		goto b
	}
	f = Fn3531(m, 1, 152)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	a = f
c:
	if a != 0 {
		goto d
	}
e:
	return 0
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	d = Fn2982(m, c, 152)
	b = m.M
	e = m.ExcPending
	if e == 0 {
		a = d
		goto c
	}
a:
	return 0
d:
	h = Fn3133(m, a, l0, 2505, 2506, 2507, 1, 2)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	Fn3135(m, a)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto e
f:
	return a
}
func Fn3354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, i, j, d int32
	_ = g
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = e - f
	g = Fn2990(m, l1, l2, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		return 2
	}
	if b != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		base.MemoryCopy(m, c, i, b)
	} else {
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(j+b))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = b
	return d
}
func Fn3366(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, b, i, j, k, l int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d != 0 {
		goto b
	}
	b = c
c:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if i&2 != 0 {
		goto d
	}
a:
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn3114(m, e, f, 8)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		b = h
		goto c
	}
e:
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn3114(m, j, k, 10)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn3407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch b - 33 {
	case 0:
		*(*int32)(unsafe.Add(a, uint32(l0))) = 2557
		return l1 + 1
	default:
		*(*int32)(unsafe.Add(a, uint32(l0))) = 2554
		return l1
	case 14:
		*(*int32)(unsafe.Add(a, uint32(l0))) = 2556
		return l1 + 1
	}
}
func Fn3430(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, b, c int32
	var g int64
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if d != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		c = e
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = f
		b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		*(*int32)(unsafe.Add(a, uint32(b))) = l1
		g = *(*int64)(unsafe.Add(a, uint32(l0)+84))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
		c = b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2581
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	return l1
}
func Fn3437(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, c, b int32
	var g int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if e != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		c = f
	} else {
		c = l1
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2588
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	g = *(*int64)(unsafe.Add(a, uint32(l0)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	return l1
}
func Fn3546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, g, c, p, d, q, r, s, t, u, v, w, x, h int32
	var e, f, i, y, j, b, z, A, B, C, k, D int32
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[24])))
	c = 0
	p = m.G0
	d = p - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	if g&4 != 0 {
		goto f
	}
	if uint32(l1) < 4 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u|32 != 120 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v|32 != 110 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w != 45 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x != 45 {
		goto b
	}
	b = c
a:
	m.G0 = d + 16
	if b != 0 {
		goto g
	}
	k = 11
h:
	D = m.G0
	m.G0 = D + 32
	return k
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = 1
	goto a
b:
	h = l1 << 2
	if h == 0 {
		goto c
	}
	e = l0
i:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e + 4
	f = 0
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 46 {
		b = f
		goto a
	}
	y = Fn3553(m, i)
	a = m.M
	switch y - 1 {
	case 0:
		goto j
	default:
		b = f
		goto a
	case 4:
		goto d
	}
f:
	if 5 <= uint32(l1) {
		goto k
	}
	if l1 == 0 {
		goto c
	}
l:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s == 45 {
		b = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+l1<<2-4)))
	if t != 45 {
		goto b
	}
	b = c
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q == 45 {
		b = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r != 45 {
		goto l
	}
	b = c
	goto a
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(j) < uint32(l0+h) {
		e = j
		goto i
	}
	goto c
j:
	if g&32 != 0 {
		b = f
		goto a
	}
	goto d
g:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, z, 0)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		k = B
		goto h
	}
	return 0
}
func Fn3555(m *base.Module) {
	a := m.M
	var c, d, e, f, g, h, i, j, b, k, l int32
	_, _ = c, g
	c = 25632220
	d = *(*int32)(unsafe.Add(a, _consts[25]))
	e = Fn2986(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = e
	g = 25632224
	h = *(*int32)(unsafe.Add(a, _consts[26]))
	i = Fn3539(m, h, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = i
	b = *(*int32)(unsafe.Add(a, _consts[27]))
	if b != 0 {
		goto b
	}
c:
	return
a:
	return
b:
	k = Fn3532(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = k
	goto c
}
func Fn3559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, i, d int32
	c = Fn3557(m, 25632212, l0, l1, l2, l3, l4, 27)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[28]))
	if b == l0 {
		goto b
	}
	if b != 0 {
		goto c
	}
	d = 0
d:
	*(*int32)(unsafe.Add(a, _consts[28])) = d
b:
	return c
a:
	return 0
c:
	Fn3558(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = Fn2984(m, g, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = h
	goto d
}
func Fn3936(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, a, b, f, e int32
	d = *(*int32)(unsafe.Add(c, _consts[29]))
	if d == 0 {
		goto a
	}
	a = d
	b = 25486388
b:
	f = *(*int32)(unsafe.Add(c, uint32(a)))
	if f == l0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(c, uint32(b)))
	if e != 0 {
		a = e
		b = b + 4
		goto b
	}
	return 0
a:
	return 0
c:
	return a
}
func Fn3952(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f int32
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 8
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 12
	e = Fn9560(m, d, 8580241, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	if e != -1 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	} else {
	}
	m.G0 = a + 16
	return
}
func Fn4062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	var e, f int64
	b = Fn9460(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 55834574848
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	c = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	e = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	f = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+21)) = f
	return c
}
func Fn4082(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, h, i, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto b
	}
c:
	if l2 != 0 {
		e = -1
		goto a
	}
	c = 0
	Fn11869(m, c, 8479398, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	return -1
a:
	return e
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.B2i32(i != d)
	e = d
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 < uint32(f) {
		goto e
	}
	goto c
d:
	return 0
}
func Fn4093(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g int32
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 12
	e = Fn9560(m, d, 8719175, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	if e != -1 {
		g = *(*int32)(unsafe.Add(b, uint32(a)+12))
		*(*int32)(unsafe.Add(b, _consts[32])) = g
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	} else {
	}
	m.G0 = a + 16
	return
}
func Fn4111(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, g, h, c, i, d, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+48))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, b, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	c = 0
	Fn8924(m, c, 2, 8467293, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != 0 {
		goto d
	}
c:
	Fn9438(m, l0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
d:
	Fn9438(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4129(m *base.Module, l0 int32) {
	a := m.M
	var b int64
	var c int32
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = -1
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 3
	c = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 65536
	return
}
func Fn4469(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	_, _ = h, n
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(c-8)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l1 != 0 {
		goto b
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(e)+36))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = Fn11311(m, j, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = Fn27137(m, f, g)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto c
	}
a:
	return 0
}
func Fn4480(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, o, f, g, h, p, i, d, j, c, q, e, r int32
	var s int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	b = Fn27097(m, l, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = o
d:
	g = base.B2i32(f == 1)
	if g == 0 {
		goto e
	}
f:
	Fn27076(m, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return g
	}
a:
	return 0
c:
	f = 7
	goto d
e:
	h = 0
	if b == h {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = p
h:
	d = 0
	if b == d {
		e = d
		goto b
	}
	j = b + 132
i:
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	if c == 0 {
		e = d
		goto b
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(c)+4)))
	if 67 != q {
		j = c
		goto i
	}
	e = c + 5
b:
	Fn4465(m, l1, h, i, e, 0, 8978074, 646)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto f
g:
	i = 7
	goto h
}
func Fn4687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, c, f, j, g, a, h, i, d int32
	e = -1
	if 5 < uint32(l1) {
		d = e
	} else {
		if int32(1)<<(uint(l1)%32)&46 == 0 {
			d = e
		} else {
			c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
			if c == 0 {
				a = -1
			} else {
				f = *(*int32)(unsafe.Add(b, uint32(c)+512))
				if f == -1 {
					j = *(*int32)(unsafe.Add(b, uint32(c)+332))
					g = j
				} else {
					g = f
				}
				a = g
			}
			if l2 == 0 {
			} else {
				if a == -1 {
				} else {
					*(*int32)(unsafe.Add(b, uint32(l2))) = a
				}
			}
			h = -1
			if a == h {
				i = h
			} else {
				i = 0
			}
			d = i
		}
	}
	return d
}
func Fn4755(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, c, g, h, b, i, d, j, k, l, n int32
	_ = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	b = *(*int32)(unsafe.Add(a, uint32(c-h)))
	if b == 0 {
		goto b
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(b)+228)))
	n = l | 16
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(n)
	return
a:
	Fn9523(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
c:
	return
b:
	i = *(*int32)(unsafe.Add(a, _consts[33]))
	d = 0
	j = Fn10001(m, i, d, 8490495, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return
}
func Fn4793(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, i, c, j, d, k, l, n, e int32
	_ = k
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	c = *(*int32)(unsafe.Add(a, uint32(b-i)))
	if c == 0 {
		goto b
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c)+106)))
	if n&1 != 0 {
		goto c
	}
	e = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	return
a:
	Fn9523(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
e:
	return
b:
	j = *(*int32)(unsafe.Add(a, _consts[33]))
	d = 0
	k = Fn10001(m, j, d, 8490946, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	return
c:
	e = 3
	goto d
}
func Fn4890(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, g, h, i, d, b int32
	c = -1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if e != 0 {
		b = c
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+229)))
	if f&1 != 0 {
		b = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = Fn11308(m, 25545332, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h != 0 {
		b = c
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[34])) = 0
	d = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = d
	b = d
a:
	return b
b:
	return 0
}
func Fn5216(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = f
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if c == 8 {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(a, _consts[36]))
	f = Fn9980(m, e, 8413189, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
d:
	Fn5427(m, l0, l1, b, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if b != 0 {
		goto d
	}
	goto c
a:
	return
}
func Fn5217(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = f
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if c == 8 {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(a, _consts[36]))
	f = Fn9980(m, e, 8413189, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
d:
	Fn5428(m, l0, l1, b, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if b != 0 {
		goto d
	}
	goto c
a:
	return
}
func Fn5233(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = f
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if c == 8 {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(a, _consts[36]))
	f = Fn9980(m, e, 8413189, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
d:
	Fn5429(m, l0, l1, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if b != 0 {
		goto d
	}
	goto c
a:
	return
}
func Fn5234(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = f
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if c == 8 {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(a, _consts[36]))
	f = Fn9980(m, e, 8413189, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
d:
	Fn5430(m, l0, l1, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if b != 0 {
		goto d
	}
	goto c
a:
	return
}
func Fn5235(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = f
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if c == 8 {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(a, _consts[36]))
	f = Fn9980(m, e, 8413189, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
d:
	h = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn5431(m, l0, l1, b, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if b != 0 {
		goto d
	}
	goto c
a:
	return
}
func Fn5237(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = f
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if c == 8 {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(a, _consts[36]))
	f = Fn9980(m, e, 8413189, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
d:
	h = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn5433(m, l0, l1, b, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if b != 0 {
		goto d
	}
	goto c
a:
	return
}
func Fn5238(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = f
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if c == 8 {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(a, _consts[36]))
	f = Fn9980(m, e, 8413189, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
d:
	Fn5434(m, l0, l1, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if b != 0 {
		goto d
	}
	goto c
a:
	return
}
func Fn5239(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = f
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if c == 8 {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(a, _consts[36]))
	f = Fn9980(m, e, 8413189, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
d:
	Fn5435(m, l0, l1, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if b != 0 {
		goto d
	}
	goto c
a:
	return
}
func Fn5559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, e, b, f, g, h, i, d int32
	c = Fn11250(m, l0, l1, l2)
	a = m.M
	if c != 0 {
		goto b
	}
c:
	return
b:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if e == 6 {
		goto d
	}
	h = Fn11646(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	d = h
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	goto c
d:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if f&64 != 0 {
		d = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
	d = b
	goto a
e:
	return
}
func Fn6038(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, b, g, h, i, j, k int32
	_ = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(e-32)))
	b = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if b == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	return
a:
	Fn9523(m)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		return
	}
c:
	return
b:
	g = *(*int32)(unsafe.Add(a, _consts[37]))
	h = Fn9980(m, g, 8587271, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	return
}
func Fn6348(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b int32
	Fn11406(m, l1, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = 0
	d = *(*int32)(unsafe.Add(a, _consts[39]))
	if d == 4835 {
		*(*int32)(unsafe.Add(a, _consts[39])) = 0
	} else {
	}
	b = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = b
	base.MemoryFill(m, int32(25488616), b, int32(120))
	return b
}
func Fn6403(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, g, e, h, i, f, j, k int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto b
	}
c:
	d = 0
	Fn11869(m, d, 8893834, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(e) <= 3 {
		goto e
	}
	f = b
f:
	j = Fn6401(m, l0, f, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
b:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b != 0 {
		goto d
	}
	goto c
a:
	return 0
e:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[41]))))
	i = *(*int32)(unsafe.Add(a, uint32(b+h)))
	f = i
	goto f
}
func Fn6446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var g, a, h, c, d, e, i, f int32
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a))) = l1
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if h&64 != 0 {
		c = 6
	} else {
		c = 262
	}
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c
	d = 0
	e = Fn6456(m, l0, a, l2, d, d)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	m.G0 = a + 16
	if e == 25636040 {
		f = 25636024
	} else {
		f = e
	}
	return f
}
func Fn6612(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, i, c int32
	var j int64
	d = m.G0
	a = d - 16
	m.G0 = a
	e = Fn6613(m, l1, a+8, a+12)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == -1 {
		goto b
	}
	j = int64(*(*uint32)(unsafe.Add(b, uint32(a)+12)))
	g = *(*int32)(unsafe.Add(b, uint32(a)+8))
	h = Fn27411(m, l0+16, j, g)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = base.B2i32(h != 0)
c:
	m.G0 = a + 16
	return c
a:
	return 0
b:
	c = 1
	goto c
}
func Fn6644(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h, i int32
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 12
	e = Fn9560(m, d, 8389964, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != -1 {
		goto c
	}
b:
	m.G0 = a + 16
	return
a:
	return
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(a)+12))
	Fn6645(m, 0, g, h)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6708(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(b-4128)))
	if f == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b-4120)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	return
a:
	Fn9523(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
c:
	return
b:
	c = 0
	Fn11869(m, c, 8894106, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	return
}
func Fn6709(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(b-4128)))
	if f == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return
a:
	Fn9523(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
c:
	return
b:
	c = 0
	Fn11869(m, c, 8894106, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	return
}
func Fn6727(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h, i int32
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 12
	e = Fn9560(m, d, 9066092, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != -1 {
		goto c
	}
b:
	m.G0 = a + 16
	return
a:
	return
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(a)+12))
	Fn6728(m, g-4168, h)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6867(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h, i int32
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 12
	e = Fn9560(m, d, 8389964, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != -1 {
		goto c
	}
b:
	m.G0 = a + 16
	return
a:
	return
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(a)+12))
	Fn6868(m, g-16, h)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h int32
	if l2 != 0 {
		goto b
	}
	b = Fn9465(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn11458(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 22873952
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	return b
b:
	d = 0
	Fn11869(m, d, 8870425, d)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
}
func Fn6871(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, f, e, g, c, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, _consts[42]))
	if b == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+248))
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if d == g {
		goto a
	}
	c = 0
	Fn10032(m, e, l0, b, c, 1, l1, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	return
a:
	Fn6868(m, l0-16, l1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
b:
	return
}
func Fn6886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, e, b, f, g, h, i, j, d, k int32
	_ = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = Fn9851(m, c+16, e, l1, l2, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn11285(m, l3, b, l4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if i&64 != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	d = j - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn6959(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, b, i, c, j, d, k, l, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = h - 88
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == 0 {
		goto c
	}
	d = Fn6960(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l&64 != 0 {
		goto d
	}
	e = 262
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	return
b:
	Fn9523(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
c:
	c = 0
	Fn11869(m, c, 8922423, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
d:
	e = 6
	goto e
}
func Fn6989(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(b-48)))
	if f == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b-24)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	return
a:
	Fn9523(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
c:
	return
b:
	c = 0
	Fn11869(m, c, 8922423, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	return
}
func Fn6991(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(b-48)))
	if f == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b-40)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	return
a:
	Fn9523(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
c:
	return
b:
	c = 0
	Fn11869(m, c, 8922423, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	return
}
func Fn6993(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(b-48)))
	if f == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b-36)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	return
a:
	Fn9523(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
c:
	return
b:
	c = 0
	Fn11869(m, c, 8922423, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	return
}
func Fn7004(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, c, g, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(b-48)))
	if f == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b-56)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	return
a:
	Fn9523(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
c:
	return
b:
	c = 0
	Fn11869(m, c, 8922423, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	return
}
func Fn7008(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, c, h, i, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(b-48)))
	if g == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b-40)))
	if i&65536 != 0 {
		goto c
	}
	d = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	return
a:
	Fn9523(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
e:
	return
b:
	c = 0
	Fn11869(m, c, 8922423, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto e
	}
	return
c:
	d = 3
	goto d
}
func Fn7055(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, f, S, o, k, T, p, g, l, U, q, V, W, r, h int32
	var s, X, d, e, t, Y, n, u, v, Z, w, aa, x, y, z, i int32
	var A, j, B, C, D, E, F, G, b, c, H, I, J, K, L, N int32
	var O, P int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = Fn9485(m, (Q-int32(uint32(R^-1)>>30)&1)<<4+168)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	o = 120
	base.MemoryFill(m, f, int32(0), o)
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = -1
	k = f + o
	Fn11593(m, k, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = p
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == p {
		goto a
	}
	l = f + 152
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if U&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	W = *(*int32)(unsafe.Add(a, uint32(V+q)))
	r = W
d:
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	s = h + g<<4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if X != 1 {
		goto e
	}
	z = g & 3
	if z != 0 {
		goto f
	}
	F = l
	G = h
g:
	if uint32((g-1)&268435455) < 3 {
		goto a
	}
	b = F
	c = G
h:
	ad = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	H = 24
	af = *(*int64)(unsafe.Add(a, uint32(c+H)))
	*(*int64)(unsafe.Add(a, uint32(b+H))) = af
	I = 16
	ag = *(*int64)(unsafe.Add(a, uint32(c+I)))
	*(*int64)(unsafe.Add(a, uint32(b+I))) = ag
	J = 40
	ah = *(*int64)(unsafe.Add(a, uint32(c+J)))
	*(*int64)(unsafe.Add(a, uint32(b+J))) = ah
	K = 32
	ai = *(*int64)(unsafe.Add(a, uint32(c+K)))
	*(*int64)(unsafe.Add(a, uint32(b+K))) = ai
	L = 48
	aj = *(*int64)(unsafe.Add(a, uint32(c+L)))
	*(*int64)(unsafe.Add(a, uint32(b+L))) = aj
	N = 56
	ak = *(*int64)(unsafe.Add(a, uint32(c+N)))
	*(*int64)(unsafe.Add(a, uint32(b+N))) = ak
	O = -64
	P = c - O
	if P != s {
		b = b - O
		c = P
		goto h
	}
a:
	return k
b:
	return 0
c:
	r = l0 + 32
	goto d
e:
	d = l
	e = h
i:
	t = 4
	Y = *(*int32)(unsafe.Add(a, uint32(e+t)))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	u = 8
	v = *(*int32)(unsafe.Add(a, uint32(e+u)))
	*(*int32)(unsafe.Add(a, uint32(d+u))) = v
	*(*int32)(unsafe.Add(a, uint32(d+t))) = Y
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if v&65280 != 0 {
		goto j
	}
k:
	w = 12
	aa = *(*int32)(unsafe.Add(a, uint32(e+w)))
	*(*int32)(unsafe.Add(a, uint32(d+w))) = aa
	x = 16
	y = e + x
	if y != s {
		d = d + x
		e = y
		goto i
	}
	goto a
j:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Z + 1
	goto k
f:
	i = l
	A = z
	j = h
l:
	ab = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = ac
	B = 16
	C = i + B
	D = j + B
	E = A - 1
	if E != 0 {
		i = C
		A = E
		j = D
		goto l
	}
	F = C
	G = D
	goto g
}
func Fn7059(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, i, j, k, l int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
		f = *(*int32)(unsafe.Add(a, uint32(b-88)))
		g = *(*int32)(unsafe.Add(a, uint32(b-84)))
		c = *(*int32)(unsafe.Add(a, uint32(f+g*40)))
		h = *(*int32)(unsafe.Add(a, uint32(c)+64))
		i = *(*int32)(unsafe.Add(a, uint32(h)+8))
		j = m.T0[i].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		k = m.ExcPending
		if k != 0 {
			return 0
		}
		l = m.G0
		m.G0 = l + 32
		return j
	}
}
func Fn7091(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h int32
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 1
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 12
	e = Fn9560(m, d, 8701689, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	if e != -1 {
		g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		h = *(*int32)(unsafe.Add(b, uint32(a)+12))
		*(*int32)(unsafe.Add(b, uint32(g-12))) = h
	} else {
	}
	m.G0 = a + 16
	return
}
func Fn7107(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k int32
	_ = j
	c = *(*int32)(unsafe.Add(a, _consts[43]))
	if c != 0 {
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if e == 8 {
		goto d
	}
a:
	Fn11566(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	return
c:
	b = 0
	Fn11869(m, b, 8904367, b)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		return
	}
b:
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j = Fn11311(m, l0+-64, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	return
d:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0-12))))
	if f&4 == 0 {
		goto e
	}
	goto a
	goto a
}
func Fn7275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, e, j, k, c, f, l, n, g, h, o, p, b, i, q int32
	if l1 == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d == 4 {
		goto e
	}
	c = d
f:
	if c == 3 {
		goto g
	}
	g = c
h:
	if g != 2 {
		goto c
	}
	h = 2
	o = Fn11669(m, l1+16, h, 8673057, h)
	a = m.M
	if o != 0 {
		goto c
	}
	b = 1
a:
	*(*uint8)(unsafe.Add(a, uint32(l2+l3))) = uint8(b)
	switch l5 - 2 {
	case 0, 6:
		goto b
	case 1, 2, 3, 4, 5:
		goto i
	default:
	}
	if l5 == 64 {
		goto b
	}
i:
	if b != 0 {
		goto b
	}
	i = 0
	Fn8924(m, i, 8192, 8911178, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto j
	}
b:
	return 0
d:
	b = 0
	goto a
e:
	e = 4
	j = Fn11669(m, l1+16, e, 8779819, e)
	a = m.M
	if j != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		c = k
		goto f
	}
	b = 1
	goto a
c:
	p = Fn27927(m, l1+16)
	a = m.M
	b = base.B2i32(p != 0)
	goto a
g:
	f = 3
	l = Fn11669(m, l1+16, f, 8537793, f)
	a = m.M
	if l != 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		g = n
		goto h
	}
	b = 1
	goto a
j:
	return 0
}
func Fn7276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, e, j, k, c, f, l, n, g, h, o, p, b, i, q int32
	if l1 == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d == 4 {
		goto e
	}
	c = d
f:
	if c == 3 {
		goto g
	}
	g = c
h:
	if g != 2 {
		goto c
	}
	h = 2
	o = Fn11669(m, l1+16, h, 8673057, h)
	a = m.M
	if o != 0 {
		goto c
	}
	b = 1
a:
	*(*uint8)(unsafe.Add(a, uint32(l2+l3))) = uint8(b)
	switch l5 - 2 {
	case 0, 6:
		goto b
	case 1, 2, 3, 4, 5:
		goto i
	default:
	}
	if l5 == 64 {
		goto b
	}
i:
	if b == 0 {
		goto b
	}
	i = 0
	Fn8924(m, i, 8192, 8910955, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto j
	}
b:
	return 0
d:
	b = 0
	goto a
e:
	e = 4
	j = Fn11669(m, l1+16, e, 8779819, e)
	a = m.M
	if j != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		c = k
		goto f
	}
	b = 1
	goto a
c:
	p = Fn27927(m, l1+16)
	a = m.M
	b = base.B2i32(p != 0)
	goto a
g:
	f = 3
	l = Fn11669(m, l1+16, f, 8537793, f)
	a = m.M
	if l != 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		g = n
		goto h
	}
	b = 1
	goto a
j:
	return 0
}
func Fn7277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, e, j, k, c, f, l, n, g, h, o, p, b, i, q int32
	if l1 == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d == 4 {
		goto e
	}
	c = d
f:
	if c == 3 {
		goto g
	}
	g = c
h:
	if g != 2 {
		goto c
	}
	h = 2
	o = Fn11669(m, l1+16, h, 8673057, h)
	a = m.M
	if o != 0 {
		goto c
	}
	b = 1
a:
	*(*uint8)(unsafe.Add(a, uint32(l2+l3))) = uint8(b)
	switch l5 - 2 {
	case 0, 6:
		goto b
	case 1, 2, 3, 4, 5:
		goto i
	default:
	}
	if l5 == 64 {
		goto b
	}
i:
	if b != 0 {
		goto b
	}
	i = 0
	Fn8924(m, i, 8192, 8911137, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto j
	}
b:
	return 0
d:
	b = 0
	goto a
e:
	e = 4
	j = Fn11669(m, l1+16, e, 8779819, e)
	a = m.M
	if j != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		c = k
		goto f
	}
	b = 1
	goto a
c:
	p = Fn27927(m, l1+16)
	a = m.M
	b = base.B2i32(p != 0)
	goto a
g:
	f = 3
	l = Fn11669(m, l1+16, f, 8537793, f)
	a = m.M
	if l != 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		g = n
		goto h
	}
	b = 1
	goto a
j:
	return 0
}
func Fn7279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, e, j, k, c, f, l, n, g, h, o, p, b, i, q int32
	if l1 == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d == 4 {
		goto e
	}
	c = d
f:
	if c == 3 {
		goto g
	}
	g = c
h:
	if g != 2 {
		goto c
	}
	h = 2
	o = Fn11669(m, l1+16, h, 8673057, h)
	a = m.M
	if o != 0 {
		goto c
	}
	b = 1
a:
	*(*uint8)(unsafe.Add(a, uint32(l2+l3))) = uint8(b)
	switch l5 - 2 {
	case 0, 6:
		goto b
	case 1, 2, 3, 4, 5:
		goto i
	default:
	}
	if l5 == 64 {
		goto b
	}
i:
	if b != 0 {
		goto b
	}
	i = 0
	Fn8924(m, i, 8192, 8910912, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto j
	}
b:
	return 0
d:
	b = 0
	goto a
e:
	e = 4
	j = Fn11669(m, l1+16, e, 8779819, e)
	a = m.M
	if j != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		c = k
		goto f
	}
	b = 1
	goto a
c:
	p = Fn27927(m, l1+16)
	a = m.M
	b = base.B2i32(p != 0)
	goto a
g:
	f = 3
	l = Fn11669(m, l1+16, f, 8537793, f)
	a = m.M
	if l != 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		g = n
		goto h
	}
	b = 1
	goto a
j:
	return 0
}
func Fn7320(m *base.Module, l0 int32) {
	a := m.M
	var B, g, C, h, D, i, b, j, E, k, F, l, G, n, c, o int32
	var H, p, I, q, J, r, d, s, K, t, L, u, N, v, e, w int32
	var O, x, P, y, Q, z, f, A int32
	B = *(*int32)(unsafe.Add(a, _consts[44]))
	g = Fn11250(m, B, 8465696, 17)
	a = m.M
	if g != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(g)))
		h = *(*int32)(unsafe.Add(a, uint32(C+20)))
		D = *(*int32)(unsafe.Add(a, _consts[45]))
		if h != 0 {
			i = h
		} else {
			i = D
		}
		b = i
	} else {
		b = 0
	}
	if b != 0 {
		j = b + 16
	} else {
		j = 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	E = *(*int32)(unsafe.Add(a, _consts[44]))
	k = Fn11250(m, E, 8472285, 17)
	a = m.M
	if k != 0 {
		F = *(*int32)(unsafe.Add(a, uint32(k)))
		l = *(*int32)(unsafe.Add(a, uint32(F+20)))
		G = *(*int32)(unsafe.Add(a, _consts[45]))
		if l != 0 {
			n = l
		} else {
			n = G
		}
		c = n
	} else {
		c = 0
	}
	if c != 0 {
		o = c + 16
	} else {
		o = 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	H = *(*int32)(unsafe.Add(a, _consts[44]))
	p = Fn11250(m, H, 8708651, 14)
	a = m.M
	if p != 0 {
		I = *(*int32)(unsafe.Add(a, uint32(p)))
		q = *(*int32)(unsafe.Add(a, uint32(I+20)))
		J = *(*int32)(unsafe.Add(a, _consts[45]))
		if q != 0 {
			r = q
		} else {
			r = J
		}
		d = r
	} else {
		d = 0
	}
	if d != 0 {
		s = d + 16
	} else {
		s = 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	K = *(*int32)(unsafe.Add(a, _consts[44]))
	t = Fn11250(m, K, 8876303, 17)
	a = m.M
	if t != 0 {
		L = *(*int32)(unsafe.Add(a, uint32(t)))
		u = *(*int32)(unsafe.Add(a, uint32(L+20)))
		N = *(*int32)(unsafe.Add(a, _consts[45]))
		if u != 0 {
			v = u
		} else {
			v = N
		}
		e = v
	} else {
		e = 0
	}
	if e != 0 {
		w = e + 16
	} else {
		w = 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w
	O = *(*int32)(unsafe.Add(a, _consts[44]))
	x = Fn11250(m, O, 8754928, 16)
	a = m.M
	if x != 0 {
		P = *(*int32)(unsafe.Add(a, uint32(x)))
		y = *(*int32)(unsafe.Add(a, uint32(P+20)))
		Q = *(*int32)(unsafe.Add(a, _consts[45]))
		if y != 0 {
			z = y
		} else {
			z = Q
		}
		f = z
	} else {
		f = 0
	}
	if f != 0 {
		A = f + 16
	} else {
		A = 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = A
	return
}
func Fn7352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, e, f, g, b, c int32
	switch l5 - 1 {
	case 0:
		c = 0
		goto a
	default:
	case 3:
		goto b
	}
	c = -1
a:
	return c
b:
	d = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if d != 0 {
		goto c
	}
d:
	f = Fn11807(m, l1+16, 25552976)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto e
	}
	if f != 0 {
		goto f
	}
	b = -1
g:
	return b
c:
	Fn7353(m, 25552960, 0)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto d
	}
e:
	return 0
f:
	b = 0
	goto g
}
func Fn7408(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, b, f, g, h, i, j int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != 0 {
		goto b
	}
	Fn9208(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn9183(m, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn9211(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
b:
	Fn9523(m)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
	j = i | 16
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(j)
	return
}
func Fn7507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, d, k, l, i, b, c, j, r, s, n, o, p, e, f, t int32
	var u, v, w, x, y, z, g, A, B, q int32
	h = l2
	d = 0
	k = 8720668
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l == d {
		e = k
		f = d
		goto a
	}
	i = l0 + 1
	b = k
	c = l
d:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if j == 0 {
		goto e
	}
	if c == j {
		goto b
	}
	r = Fn27806(m, c)
	a = m.M
	s = Fn27806(m, j)
	a = m.M
	if r == s {
		goto b
	}
	e = b
	f = c
a:
	t = Fn27806(m, f)
	a = m.M
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	v = Fn27806(m, u)
	a = m.M
	if t-v != 0 {
		goto f
	}
	if h != 0 {
		goto g
	}
	y = Fn9493(m, 1, 12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	g = y
h:
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	A = Fn9150(m, 22920156, g, h, 1, 3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	q = A
i:
	return q
j:
	e = o
	f = d
	goto a
e:
	e = b
	f = c
	goto a
b:
	n = 1
	o = b + n
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if p != 0 {
		i = i + n
		b = o
		c = p
		goto d
	}
	goto j
f:
	q = d
	goto i
g:
	w = Fn9514(m, 1, 12)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		g = w
		goto h
	}
c:
	return 0
}
func Fn7592(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, e, g, b, h, i, c int32
	d = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == d {
		c = d
	} else {
		e = Fn11250(m, f, 8828034, 27)
		a = m.M
		if e == 0 {
			c = d
		} else {
			g = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
			if g != 6 {
				c = d
			} else {
				b = *(*int32)(unsafe.Add(a, uint32(e)))
				h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
				if h&64 != 0 {
					c = b
				} else {
					i = *(*int32)(unsafe.Add(a, uint32(b)))
					*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
					c = b
				}
			}
		}
	}
	return c
}
func Fn7603(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	_, _, _ = d, f, h
	Fn7596(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[47]))
	if l0 != 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	h = Fn8985(m, 9355080, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
d:
	return
a:
	return
b:
	if b != 0 {
		goto d
	}
	d = Fn8985(m, 9329726, 19)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return
c:
	f = Fn8985(m, 9329706, 19)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return
}
func Fn7609(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, e, f, g, h, d, i int32
	_ = g
	c = 0
	b = Fn7548(m, l0, l1, c, 3, 9163696, 1, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = Fn8985(m, b+16, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d&64 == 0 {
		goto b
	}
c:
	return
a:
	return
b:
	if d&128 != 0 {
		goto d
	}
	Fn9438(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto c
d:
	Fn27978(m, b)
	a = m.M
	return
}
func Fn7624(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, c, b, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(f-4)))
	if c != 0 {
		goto c
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
b:
	Fn9523(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return
c:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn7625(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, g, h, b, i, j, k, l, c, n int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = h - 8
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if k != 0 {
		goto d
	}
	c = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c
f:
	n = m.G0
	m.G0 = n + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn9523(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto f
	}
c:
	return
d:
	c = 3
	goto e
}
func Fn7627(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, b, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != 0 {
		Fn9523(m)
		a = m.M
		d = m.ExcPending
		if d != 0 {
			return
		}
		return
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(e-56)))
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
		return
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 8
	return
}
func Fn7742(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, c int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = Fn27955(m, l0)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[48]))
	g = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	i = Fn11283(m, 25562016, g, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.G0 = b + 16
	if i != 0 {
		goto b
	}
	c = -1
c:
	return c
a:
	return 0
b:
	c = 0
	goto c
}
func Fn7845(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, c, d, e, h, i, s, t, u, j, v, f, k, l int32
	var n, o, w, g, p, x, y, z, A int32
	q = m.G0
	b = q - 16
	m.G0 = b
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if r != 7 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, _consts[45]))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn7843(m, y, z, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	m.G0 = b + 16
	return
d:
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[49]))
	if d == c {
		g = c
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h == 1 {
		o = e
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	if s&252 == 204 {
		goto f
	}
	f = e
	k = h
g:
	switch k - 1 {
	case 0:
		o = f
		goto c
	case 1:
		goto h
	default:
		g = c
	}
b:
	p = g
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	Fn11871(m, 8681369, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
c:
	w = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = w + 16
	goto b
h:
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l != 0 {
		goto j
	}
	n = 8675452
k:
	p = n
	goto i
f:
	t = *(*int32)(unsafe.Add(a, _consts[50]))
	u = *(*int32)(unsafe.Add(a, uint32(i)+16))
	j = *(*int32)(unsafe.Add(a, uint32(t+u<<2)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	f = j
	k = v
	goto g
j:
	n = l + 16
	goto k
a:
	return
}
func Fn8191(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, c, f, g, h int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[51]))
	c = Fn9980(m, e, l0, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(b))) = 23159960
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn9645(m, g, c, 8515591, 6, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn8227(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = d - e
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l2, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if c == 0 {
		return 0
	}
	if b != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l1)))
		base.MemoryCopy(m, c, h, b)
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c + b
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return 1
}
func Fn8353(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, c, d, g, h, i int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b == 0 {
		goto b
	}
	d = b
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.T0[d].(func(*base.Module, int32, int32, int32))(m, g, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
e:
	i = m.G0
	m.G0 = i + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if c == 0 {
		goto e
	}
	d = c
	goto c
d:
	return
}
func Fn8365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, d, e, f, g, c int32
	a = Fn11575(m, l0, l1, l2)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if a == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(a)+4)))
	if e&16 == 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if f != 1 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	switch g - 3 {
	case 0:
		c = 25632860
		goto c
	case 1:
		goto d
	default:
	}
a:
	c = a
c:
	return c
b:
	return 0
d:
	return 25632768
}
func Fn8384(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, b, c, i, d, j, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if b == 0 {
		goto c
	}
	d = Fn12729(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == -1 {
		goto d
	}
	if d != 0 {
		goto e
	}
	e = 2
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	return
b:
	Fn9523(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
c:
	c = 0
	Fn11869(m, c, 8764439, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
e:
	e = 3
	goto f
}
func Fn8450(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, c, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	Fn9438(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
c:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if d&64 != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	c = e - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if c != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto d
a:
	return 0
}
func Fn8460(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, b, c, h, i, d, j, k int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto c
	}
	Fn11596(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = l0 - 32
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		goto b
	}
	h = Fn8457(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if h == d {
		goto b
	}
	Fn11853(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = m.G0
	m.G0 = k + 32
	return
a:
	return
b:
	goto d
}
func Fn8474(m *base.Module, l0 int32) {
	a := m.M
	var b, c, f, g, d, h, i, e, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b != 0 {
		goto c
	}
d:
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c != 0 {
		goto e
	}
	e = b
f:
	Fn9438(m, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto d
e:
	f = Fn27526(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = i
	goto f
a:
	return
g:
	d = 0
	Fn8924(m, d, 2, 8434093, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	i = *(*int32)(unsafe.Add(a, uint32(h)+180))
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, b, 17, c, d, l2, l0+692, e, f, g, i, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	return k
}
func Fn8590(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	i = *(*int32)(unsafe.Add(a, uint32(h)+180))
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, b, 22, c, d, 0, l0+692, e, f, g, i, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	return k
}
func Fn8591(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	i = *(*int32)(unsafe.Add(a, uint32(h)+180))
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, b, 23, c, d, 0, l0+692, e, f, g, i, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	return k
}
func Fn8592(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	i = *(*int32)(unsafe.Add(a, uint32(h)+180))
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, b, 28, c, d, 0, l0+692, e, f, g, i, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	return k
}
func Fn8594(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	i = *(*int32)(unsafe.Add(a, uint32(h)+180))
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, b, 24, c, d, 0, l0+692, e, f, g, i, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	return k
}
func Fn8621(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e, f, g int32
	var h int64
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
	d = *(*int32)(unsafe.Add(b, uint32(l0)+852))
	e = *(*int32)(unsafe.Add(b, uint32(d)+8))
	h = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	m.G0 = a + 16
	return f
}
func Fn8671(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	_ = g
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+856))
	f = *(*int32)(unsafe.Add(a, uint32(e)+168))
	g = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	j = *(*int32)(unsafe.Add(a, _consts[52]))
	m.T0[j].(func(*base.Module, int32, int32))(m, l0, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = m.G0
	m.G0 = l + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn8675(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, c, d, e, f, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b == 0 {
		return 1
	}
	if l1 != 0 {
		d = 8993246
	} else {
		g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
		if g&64 != 0 {
			c = 8993246
		} else {
			c = 8989422
		}
		d = c
	}
	e = 0
	f = Fn9264(m, b, d, 8, e, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	return base.B2i32(f == 0)
}
func Fn8714(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = e
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	if l0 != 0 {
		goto b
	}
c:
	i = m.G0
	m.G0 = i + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, _consts[53]))
	m.T0[g].(func(*base.Module, int32))(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto f
	}
	goto c
d:
	e = Fn9230(m, b, 3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		goto e
	}
f:
	return
}
func Fn8715(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c, e int32
	var f, g int64
	if l0 != 0 {
		b = l0 + 8
		d = Fn27955(m, b)
		a = m.M
		c = d + 1
		if c != 0 {
			base.MemoryCopy(m, l1, b, c)
		} else {
		}
		e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		return e
	}
	f = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(l1)+6)) = f
	g = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(l1))) = g
	return 2000
}
func Fn8716(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e int32
	var f, g int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn9235(m, c, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if b < 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2000
		e = *(*int32)(unsafe.Add(a, _consts[56]))
		*(*int32)(unsafe.Add(a, uint32(l0)+23)) = e
		f = *(*int64)(unsafe.Add(a, _consts[57]))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f
		g = *(*int64)(unsafe.Add(a, _consts[58]))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	} else {
	}
	return b
}
func Fn8736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e int32
	var f float64
	if uint32(l2-1) <= 6 {
		b = 0
		Fn8924(m, b, 2, 8485387, b)
		a = m.M
		c = m.ExcPending
		if c != 0 {
			return
		}
		*(*int32)(unsafe.Add(a, uint32(l3))) = 0
		return
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = e + 8
	return
}
func Fn8756(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.M
	var f, g, c, e, d, h, i, j, a, k int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto b
	}
	c = 1
	if l0 == 0 {
		a = c
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e == 0 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(e)+16))
	if d == 0 {
		a = c
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+68))
	i = m.T0[h].(func(*base.Module, int32, int64) int32)(m, d, l1)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	a = i
a:
	k = m.G0
	m.G0 = k + 32
	return a
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn8770(m *base.Module, l0 int32) int64 {
	b := m.M
	var c, f, a int64
	var g, h, e, d, i, j, k int32
	c = 0
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto b
	}
	if l0 == 0 {
		a = c
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e == 0 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(e)+16))
	if d == 0 {
		a = c
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+56))
	f = m.T0[i].(func(*base.Module, int32) int64)(m, d)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	a = f
a:
	k = m.G0
	m.G0 = k + 32
	return a
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn8777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = 1
	if l0 == 0 {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		b = c
		goto a
	}
	switch l1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		b = c
	}
a:
	return b
b:
	b = 0
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	goto b
c:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+644)))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(e)
	goto b
}
func Fn8779(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, d, g, h, i, j, c, k int32
	b = 0
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < b {
		goto b
	}
	if l0 == 0 {
		c = b
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		c = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+24))
	h = *(*int32)(unsafe.Add(a, _consts[59]))
	i = m.T0[h].(func(*base.Module, int32, int32) int32)(m, g, 24)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	c = i
a:
	k = m.G0
	m.G0 = k + 32
	return c
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn8780(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, d, g, h, i, j, c, k int32
	b = 0
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < b {
		goto b
	}
	if l0 == 0 {
		c = b
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		c = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h = *(*int32)(unsafe.Add(a, _consts[59]))
	i = m.T0[h].(func(*base.Module, int32, int32) int32)(m, g, 24)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	c = i
a:
	k = m.G0
	m.G0 = k + 32
	return c
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn8787(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto b
	}
c:
	k = m.G0
	m.G0 = k + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, _consts[53]))
	m.T0[f].(func(*base.Module, int32))(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, _consts[53]))
	m.T0[i].(func(*base.Module, int32))(m, h)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		goto c
	}
d:
	return
}
func Fn8825(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	b = l0 + 52
	f = *(*int32)(unsafe.Add(a, uint32(b)+556))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	m.T0[g].(func(*base.Module, int32))(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c != 0 {
		goto c
	}
d:
	k = m.G0
	m.G0 = k + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[53]))
	m.T0[i].(func(*base.Module, int32))(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto d
}
func Fn8827(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, c, f, g, h int32
	_ = g
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(e)+20))
	f = Fn27955(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	g = Fn11290(m, 25633336, c, f, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn8996(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, d, f int32
	var g int64
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = e
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = -2
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = c & d
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = f&d | c&1
	return b
}
func Fn9038(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g int32
	c = Fn27955(m, l0)
	a = m.M
	b = Fn11250(m, 25634036, l0, c)
	a = m.M
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 0
		return -1
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if d == 4 {
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = e
		return 0
	}
	f = Fn11633(m, b, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	return 0
}
func Fn9060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, f, g, h, i, c, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = *(*int32)(unsafe.Add(a, _consts[48]))
	b = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn11286(m, d, b, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if h&64 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	c = i - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if c != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn9079(m *base.Module, l0 int32, l1 int32) int32 {
	var e, a, f, b, c, d int32
	e = Fn27955(m, l1)
	a = Fn27943(m, l1, 92, e+1)
	f = Fn27955(m, l1)
	b = Fn27943(m, l1, 47, f+1)
	if a == 0 {
		goto a
	}
	if b == 0 {
		goto a
	}
	if uint32(b) < uint32(a) {
		goto b
	}
	c = b
c:
	return c + 1
a:
	if a != 0 {
		goto d
	}
	if b != 0 {
		goto e
	}
	d = l1
f:
	return d
b:
	c = a
	goto c
d:
	return a + 1
e:
	d = b + 1
	goto f
}
func Fn9095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, a, d, e, f int32
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	d = Fn9096(m, l3^1, a+4)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if l2 == 0 {
		goto c
	}
b:
	m.G0 = a + 16
	return d
a:
	return 0
c:
	Fn9438(m, l0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, d, h, e, b, f, i int32
	g = 0
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = c + d
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = 3
	b = h + c<<(uint(e)%32)
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(g)
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = f<<10&12288 | f&e
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(i)
	return d
}
func Fn9125(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, b int32
	c = 0
	if l0 == -1 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if d == 0 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[61]))
	if e == 0 {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[62]))
	if f != l0 {
		b = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[63]))
	h = m.T0[g].(func(*base.Module) int32)(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	b = h
a:
	return b
b:
	return 1
c:
	return 0
}
func Fn9129(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	_ = g
	b = m.G0
	m.G0 = b - 32
	c = m.G0
	if c < 0 {
		goto a
	}
	if 0 <= l1 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
d:
	i = m.G0
	m.G0 = i + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+24))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto f
	}
	goto d
b:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if d&1 != 0 {
		goto e
	}
	goto c
f:
	return
}
func Fn9135(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, g, d, e, h, i, b, j int32
	a = 0
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < a {
		goto b
	}
	if l0 == 0 {
		b = a
		goto a
	}
	d = *(*int32)(unsafe.Add(c, uint32(l0)))
	if d == 0 {
		b = a
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(d)))
	if e == 0 {
		b = a
		goto a
	}
	h = m.T0[e].(func(*base.Module, int32) int32)(m, l0)
	c = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	b = base.B2i32(h != -1)
a:
	j = m.G0
	m.G0 = j + 32
	return b
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn9136(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, c, d, g, h, i int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto c
	}
	b = l0 - 8
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == 0 {
		goto a
	}
	m.T0[d].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	Fn11595(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = m.G0
	m.G0 = i + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn9153(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int32
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = b
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = l0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c + 1
	return
}
func Fn9155(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, b, c, d, h int32
	e = Fn9154(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	if e != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(l0)))
		if l1 == g {
			b = 0
			*(*int32)(unsafe.Add(a, uint32(l0))) = b
			d = b
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
			*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
			d = c
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
		h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h - 1
	} else {
	}
	return
}
func Fn9158(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, i, a, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+56))
	if d == 0 {
		goto a
	}
	if l1 == 0 {
		g = d
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+60))
	e = i
	f = d
c:
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	g = f
b:
	h = g
d:
	return h
a:
	a = 0
	if l1 == a {
		h = a
		goto d
	}
	e = a
	f = a
	goto c
}
func Fn9178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, f, g, h, i, d, j, k, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 == 11 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto b
	}
	j = Fn9238(m, d, l1, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	e = j
d:
	return e
a:
	c = 0
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if f == c {
		e = c
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11320(m, g, h, 1894)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return 0
	}
c:
	return 0
b:
	return -2
}
func Fn9249(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, e, j int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if b != 0 {
		goto b
	}
c:
	e = -2
d:
	j = m.G0
	m.G0 = j + 32
	return e
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if l1 != 0 {
		goto e
	}
	c = 1
f:
	d = m.T0[b].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 14, c, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto g
	}
	if d != -2 {
		e = d
		goto d
	}
	goto c
e:
	c = 2
	goto f
g:
	return 0
}
func Fn9250(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, a, g, c, d, h, e int32
	f = m.G0
	a = f - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = *(*int32)(unsafe.Add(b, uint32(g)+32))
	if c != 0 {
		goto a
	}
b:
	e = -2
c:
	m.G0 = a + 16
	return e
a:
	d = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 10, 1, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	if d != -2 {
		e = d
		goto c
	}
	goto b
d:
	return 0
}
func Fn9265(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, g, b, c, h, f, i, j int32
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if e != 0 {
		goto a
	}
	b = d
b:
	if l1 != 0 {
		goto c
	}
	f = d
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = f
	if b != 0 {
		goto e
	}
f:
	return
a:
	g = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b = g
	goto b
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	f = c
	goto d
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn11497(m, i)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto f
	}
	return
}
func Fn9308(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	_ = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto b
	}
c:
	return 0
b:
	if l1 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == -1 {
		goto a
	}
	d = Fn12021(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
a:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if e&1 != 0 {
		goto d
	}
	Fn9438(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto e
	}
	goto c
d:
	Fn27978(m, b)
	a = m.M
	return 0
e:
	return 0
}
func Fn9347(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, i, c, d int32
	var e float64
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if b != 5 {
		goto c
	}
	e = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_eq(e, e) != 0 {
		goto a
	}
	return -1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	return 0
a:
	h = Fn11659(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	if h != 0 {
		goto e
	}
	c = 2
f:
	d = c
	goto b
c:
	if b != 253 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if g != 0 {
		d = 3
		goto b
	}
	return -1
d:
	return 0
e:
	c = 3
	goto f
}
func Fn9433(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d, e, f, g, h, i int32
	_ = g
	c = m.G0
	a = c - 1040
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+1036)) = l2
	if l0 != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+1036))
	g = Fn27923(m, a, 1024, l1, f)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn9435(m, a)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = *(*int32)(unsafe.Add(b, uint32(a)+1036))
	Fn9434(m, l1, d)
	b = m.M
	e = m.ExcPending
	if e == 0 {
		m.G0 = a + 1040
		return
	}
a:
	return
}
func Fn9517(m *base.Module) {
	a := m.M
	var E, b, c, e, f, n, o, F, G, H, p, I, q, r, s, t int32
	var g, u, J, v, d, K, h, i, j, w, x, L, N, O, y, P int32
	var k, z, A, B, C, Q, l, D, R int32
	E = m.G0
	b = E - 16
	m.G0 = b
	c = b + 12
	e = *(*int32)(unsafe.Add(a, _consts[49]))
	if e == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if n != 1 {
		goto f
	}
	t = f
g:
	g = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if c != 0 {
		goto h
	}
i:
	if g == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = J + 16
a:
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[49]))
	if i == h {
		l = h
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if w == 1 {
		C = j
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(x)+24)))
	if L&252 == 204 {
		goto k
	}
	k = j
	z = w
l:
	switch z - 1 {
	case 0:
		C = k
		goto c
	case 1:
		goto m
	default:
		l = h
	}
b:
	D = l
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn11872(m, 9252123, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto o
	}
	m.G0 = b + 16
	return
d:
	v = 9355702
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	d = v
	goto a
e:
	if c != 0 {
		goto d
	}
	d = 9355702
	goto a
p:
	if c != 0 {
		goto d
	}
	d = 9355702
	goto a
f:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if F&252 == 204 {
		goto q
	}
	q = f
	r = n
r:
	s = 1
	if uint32(s) < uint32((r-s)&255) {
		goto p
	}
	t = q
	goto g
q:
	G = *(*int32)(unsafe.Add(a, _consts[50]))
	H = *(*int32)(unsafe.Add(a, uint32(o)+16))
	p = *(*int32)(unsafe.Add(a, uint32(G+H<<2)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = p
	r = I
	goto r
h:
	if g != 0 {
		goto s
	}
	u = 9355702
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	goto i
s:
	u = 9158084
	goto t
j:
	d = 9355702
	goto a
c:
	Q = *(*int32)(unsafe.Add(a, uint32(C)+8))
	l = Q + 16
	goto b
m:
	A = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if A != 0 {
		goto u
	}
	B = 8675452
v:
	D = B
	goto n
k:
	N = *(*int32)(unsafe.Add(a, _consts[50]))
	O = *(*int32)(unsafe.Add(a, uint32(x)+16))
	y = *(*int32)(unsafe.Add(a, uint32(N+O<<2)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	k = y
	z = P
	goto l
u:
	B = A + 16
	goto v
o:
	return
}
func Fn9531(m *base.Module) {
	a := m.M
	var E, b, c, e, f, n, o, F, G, H, p, I, q, r, s, t int32
	var g, u, J, v, d, K, h, i, j, w, x, L, N, O, y, P int32
	var k, z, A, B, C, Q, l, D, R int32
	E = m.G0
	b = E - 16
	m.G0 = b
	c = b + 12
	e = *(*int32)(unsafe.Add(a, _consts[49]))
	if e == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if n != 1 {
		goto f
	}
	t = f
g:
	g = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if c != 0 {
		goto h
	}
i:
	if g == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = J + 16
a:
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[49]))
	if i == h {
		l = h
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if w == 1 {
		C = j
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(x)+24)))
	if L&252 == 204 {
		goto k
	}
	k = j
	z = w
l:
	switch z - 1 {
	case 0:
		C = k
		goto c
	case 1:
		goto m
	default:
		l = h
	}
b:
	D = l
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn11872(m, 8503948, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto o
	}
	m.G0 = b + 16
	return
d:
	v = 9355702
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	d = v
	goto a
e:
	if c != 0 {
		goto d
	}
	d = 9355702
	goto a
p:
	if c != 0 {
		goto d
	}
	d = 9355702
	goto a
f:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if F&252 == 204 {
		goto q
	}
	q = f
	r = n
r:
	s = 1
	if uint32(s) < uint32((r-s)&255) {
		goto p
	}
	t = q
	goto g
q:
	G = *(*int32)(unsafe.Add(a, _consts[50]))
	H = *(*int32)(unsafe.Add(a, uint32(o)+16))
	p = *(*int32)(unsafe.Add(a, uint32(G+H<<2)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = p
	r = I
	goto r
h:
	if g != 0 {
		goto s
	}
	u = 9355702
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	goto i
s:
	u = 9158084
	goto t
j:
	d = 9355702
	goto a
c:
	Q = *(*int32)(unsafe.Add(a, uint32(C)+8))
	l = Q + 16
	goto b
m:
	A = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if A != 0 {
		goto u
	}
	B = 8675452
v:
	D = B
	goto n
k:
	N = *(*int32)(unsafe.Add(a, _consts[50]))
	O = *(*int32)(unsafe.Add(a, uint32(x)+16))
	y = *(*int32)(unsafe.Add(a, uint32(N+O<<2)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	k = y
	z = P
	goto l
u:
	B = A + 16
	goto v
o:
	return
}
func Fn9536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, c, f, j, d, k, g, l, n, o, p, e, h, q int32
	i = m.G0
	b = i - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[49]))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if j != 1 {
		d = *(*int32)(unsafe.Add(a, uint32(c)+12))
		k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		if k == 1 {
			e = d
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(c)))
			l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
			if l&252 != 204 {
				e = d
			} else {
				n = *(*int32)(unsafe.Add(a, _consts[50]))
				o = *(*int32)(unsafe.Add(a, uint32(g)+16))
				p = *(*int32)(unsafe.Add(a, uint32(n+o<<2)))
				e = p
			}
		}
		h = e
	} else {
		h = f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	Fn9534(m, l0, h, l1, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn9551(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var d, e, f, b, c, g, h int32
	var i float64
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if d == 4 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[49]))
	b = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 <= g {
		goto a
	}
	return math.Float64frombits(uint64(0x7ff8000000000000))
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	return base.F64_convert_i32_s(e)
a:
	i = Fn9550(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return i
	}
	return float64(0)
}
func Fn9737(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = m.G0
	m.G0 = b - 32
	c = m.G0
	if c < 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[64]))
	g = m.T0[f].(func(*base.Module) int32)(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
d:
	i = m.G0
	m.G0 = i + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn9523(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto d
	}
c:
	return
}
func Fn9802(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, a, e, f, g, h, i, j, c int32
	d = m.G0
	a = d - 16
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 12
	f = Fn9560(m, e, 9051863, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != -1 {
		goto b
	}
c:
	m.G0 = a + 16
	return
a:
	return
b:
	h = *(*int32)(unsafe.Add(b, uint32(a)+12))
	i = Fn11251(m, 25635220, h)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto d
	}
	c = 2
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = c
	goto c
d:
	c = 3
	goto e
}
func Fn9809(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		e = *(*int32)(unsafe.Add(a, uint32(b)+164))
		m.T0[e].(func(*base.Module, int32, int32))(m, l0, l1)
		a = m.M
		f = m.ExcPending
		if f != 0 {
			return
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b - 48
		g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g | 2097152
		h = m.G0
		m.G0 = h + 32
		return
	}
}
func Fn9830(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, d, h, c, i, j int32
	var k int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(e)+120))
	if b&1 != 0 {
		f = *(*int32)(unsafe.Add(a, _consts[2]))
		g = *(*int32)(unsafe.Add(a, uint32(f+b)))
		d = g
	} else {
		d = b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c = h + l1
	Fn11796(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	return
}
func Fn9832(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e int32
	var c int64
	d = 25635740
	base.MemoryCopy(m, l0, d, int32(68))
	b = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = b
	c = 0
	*(*int64)(unsafe.Add(a, _consts[66])) = c
	*(*int64)(unsafe.Add(a, _consts[67])) = c
	*(*uint16)(unsafe.Add(a, _consts[68])) = uint16(b)
	Fn11252(m, 25635764, 8, b, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn9842(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d, e int32
	_ = d
	if l1&64 != 0 {
		a = 8513282
		goto a
	}
	if l1&32 != 0 {
		a = 8513337
		goto a
	}
	if l0&l1&65536 == 0 {
		goto b
	}
	a = 8895758
a:
	c = *(*int32)(unsafe.Add(b, _consts[69]))
	d = Fn9980(m, c, a, 0)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	return 0
b:
	return l0 | l1
c:
	return 0
}
func Fn9903(m *base.Module) int32 {
	a := m.M
	var b, c, f, e, g, h, d int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[70]))
	if c == b {
		d = b
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if f&64 != 0 {
		d = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[71]))
	if e == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	d = base.B2i32(h&2 == 0)
a:
	return d
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	return base.B2i32(g != 0)
}
func Fn9950(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) {
	b := m.M
	var d, a, c, e, f, g, h, i int32
	_ = h
	d = m.G0
	a = d - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 5
	*(*float64)(unsafe.Add(b, uint32(a))) = l2
	c = 1
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l3<<8 | c
	e = *(*int32)(unsafe.Add(b, _consts[48]))
	f = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, c)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = f
	h = Fn9946(m, a)
	b = m.M
	i = m.ExcPending
	if i == 0 {
		m.G0 = a + 32
		return
	}
a:
	return
}
func Fn9954(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, h, k, i, l, e, c, n, o, p, q, r, s, t, u, d int32
	var v, w, x, y, z, b, f, g int32
	j = *(*int32)(unsafe.Add(a, _consts[72]))
	h = Fn11250(m, j, l0, l1)
	a = m.M
	if h != 0 {
		goto f
	}
	i = Fn9955(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto g
	}
	if i != 0 {
		g = i
		goto b
	}
	if l1&-2 != 4 {
		g = 0
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l1 == 4 {
		goto h
	}
	d = 0
	if e|32 != 102 {
		b = d
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if v|32 != 97 {
		b = d
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if w|32 != 108 {
		b = d
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if x|32 != 115 {
		b = d
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if y|32 != 101 {
		b = d
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[73]))
	b = z
a:
	f = b
c:
	g = f
b:
	return g
f:
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	return k
g:
	return 0
h:
	c = 0
	switch e - 78 {
	case 0, 32:
		goto i
	default:
		b = c
		goto a
	case 6, 38:
	}
d:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if r|32 != 114 {
		b = c
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if s|32 != 117 {
		b = c
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if t|32 != 101 {
		b = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[74]))
	f = u
	goto c
i:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if n|32 != 117 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if o|32 != 108 {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if p|32 == 108 {
		q = *(*int32)(unsafe.Add(a, _consts[75]))
		f = q
		goto c
	}
e:
	if e != 84 {
		b = c
		goto a
	}
	goto d
	goto d
}
func Fn9959(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h int32
	d = m.G0
	c = 16
	b = d - c
	m.G0 = b
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if e&c != 0 {
		m.G0 = b + 16
		return 0
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn11865(m, 1, 9035964, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, f, b, g, h int32
	var i int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if d != 0 {
		goto b
	}
	b = l0 + l1<<4
	Fn11797(m, b+32)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(l3)))
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	return
b:
	Fn9644(m, c, l0, l2, l3)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn11796(m, l3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
}
func Fn10026(m *base.Module) int32 {
	a := m.M
	var f, b, c, d, h, g, e int32
	f = *(*int32)(unsafe.Add(a, _consts[49]))
	if f != 0 {
		goto c
	}
d:
	e = 0
a:
	return e
c:
	b = f
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
		goto f
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if g != 0 {
		b = g
		goto e
	}
	goto d
f:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if h != 1 {
		e = d
		goto a
	}
	if d != 0 {
		e = d
		goto a
	}
	goto b
	goto b
}
func Fn10031(m *base.Module) {
	a := m.M
	var e, f, b, c, d, g int32
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*uint8)(unsafe.Add(a, _consts[76])) = uint8(e)
	c = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if c == 1 {
		d = 9355702
	} else {
		d = 8580241
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	Fn11865(m, 1, 8934865, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10039(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, c, g, h, d int32
	if l0 == 0 {
		goto a
	}
	b = l0
c:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if e == 8 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
		goto e
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if d != 0 {
		b = d
		goto c
	}
a:
	return 0
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	return f
e:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if g != 1 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var a, d, e, b, f, g int32
	if l2 != 0 {
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+8)))
	if e != 1 {
		goto a
	}
	b = base.B2i32(l0&124 != 0) & l3
b:
	return b
a:
	f = Fn10058(m, l0, l1)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	return f
c:
	a = 0
	if l0&32 == a {
		b = a
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+8)))
	if d != 4 {
		b = a
		goto b
	}
	goto a
d:
	return 0
}
func Fn10084(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	g = *(*int32)(unsafe.Add(a, _consts[78]))
	Fn11869(m, g, 8403111, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn10088(m *base.Module) {
	b := m.M
	var f, a, c, d, e, g int32
	f = m.G0
	a = f - 16
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, _consts[79]))
	d = *(*int32)(unsafe.Add(b, _consts[80]))
	if uint32(d) < uint32(c) {
		e = c - d
	} else {
		e = 0
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	Fn11869(m, 0, 9136916, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn10106(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, b, g, h int32
	c = 0
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(c)
	d = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if d != 1 {
		goto c
	}
	Fn10031(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *(*int32)(unsafe.Add(a, _consts[82]))
	if e != 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[83]))
	if b != 0 {
		goto e
	}
b:
	return
d:
	Fn9513(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
e:
	m.T0[b].(func(*base.Module, int32))(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10125(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g int32
	c = m.G0
	b = c - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn11865(m, 1, 9223717, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10139(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, g, d, h, i, j, k int32
	_ = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if f == 0 {
		goto a
	}
	d = c
b:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = Fn11655(m, l0+h, e, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	return k + 28
a:
	Fn10097(m, b, l0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		d = 25636024
		goto b
	}
c:
	return 0
}
func Fn10143(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, d, g, h, i, j, k int32
	_ = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + b
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if e == 0 {
		goto a
	}
	d = c
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = Fn11655(m, l0+g, d, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	return k + 28
a:
	Fn10097(m, b, l0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		d = 25636024
		goto b
	}
c:
	return 0
}
func Fn10184(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, g, d, h, i, j, k int32
	_ = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if f == 0 {
		goto a
	}
	d = c
b:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = Fn11653(m, l0+h, e, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	return k + 28
a:
	Fn10097(m, b, l0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		d = 25636024
		goto b
	}
c:
	return 0
}
func Fn10188(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, d, g, h, i, j, k int32
	_ = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + b
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if e == 0 {
		goto a
	}
	d = c
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = Fn11653(m, l0+g, d, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	return k + 28
a:
	Fn10097(m, b, l0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		d = 25636024
		goto b
	}
c:
	return 0
}
func Fn10193(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + d
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == 4 {
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		c = l0 + g
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(c))) = f ^ -1
		return l1 + 28
	}
	h = Fn10192(m, l0, l1, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	return h
}
func Fn10200(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, d, g, h, i, j, k int32
	_ = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + b
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if e == 0 {
		goto a
	}
	d = c
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = Fn11658(m, l0+g, d, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	return k + 28
a:
	Fn10097(m, b, l0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		d = 25636024
		goto b
	}
c:
	return 0
}
func Fn10395(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b = l0 + d
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	} else {
	}
	Fn10394(m, l0+16, c, b, l1, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	return g + 56
}
func Fn10402(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b = l0 + e
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if f == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	} else {
	}
	Fn10386(m, l0+d, c, b, l1, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	return h + 56
}
func Fn10429(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, c, g, h, i, d int32
	_ = e
	e = 25491588
	f = *(*int32)(unsafe.Add(a, _consts[84]))
	b = f - 1
	*(*int32)(unsafe.Add(a, _consts[84])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b == 0 {
		goto a
	}
b:
	g = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if g == 1 {
		goto c
	}
	d = c
d:
	return d
a:
	*(*int32)(unsafe.Add(a, _consts[84])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto b
c:
	h = Fn10119(m, l0, c)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		d = h
		goto d
	}
	return 0
}
func Fn10508(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, d, h, e, i, j, k, c int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + f
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if g == 0 {
		c = l1
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	e = h - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		c = l1
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = k
a:
	return c + 28
b:
	return 0
}
func Fn10509(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = Fn11256(m, int32(uint32(e)>>2))
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = l0 + d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if g&2 != 0 {
		goto c
	}
b:
	i = Fn10510(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return i
	}
a:
	return 0
c:
	Fn11264(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10511(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = Fn11256(m, int32(uint32(e)>>2))
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = l0 + d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if g&2 != 0 {
		goto c
	}
b:
	i = Fn10512(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return i
	}
a:
	return 0
c:
	Fn11264(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10514(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = Fn11256(m, int32(uint32(e)>>2))
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = l0 + d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if g&2 != 0 {
		goto c
	}
b:
	i = Fn10515(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return i
	}
a:
	return 0
c:
	Fn11264(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10516(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = Fn11256(m, int32(uint32(e)>>2))
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = l0 + d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if g&2 != 0 {
		goto c
	}
b:
	i = Fn10517(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return i
	}
a:
	return 0
c:
	Fn11264(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10518(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = Fn11256(m, int32(uint32(e)>>2))
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = l0 + d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if g&2 != 0 {
		goto c
	}
b:
	i = Fn10519(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return i
	}
a:
	return 0
c:
	Fn11264(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10521(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = Fn11256(m, int32(uint32(e)>>2))
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = l0 + d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if g&2 != 0 {
		goto c
	}
b:
	i = Fn10522(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return i
	}
a:
	return 0
c:
	Fn11264(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10523(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = Fn11256(m, int32(uint32(e)>>2))
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = l0 + d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if g&2 != 0 {
		goto c
	}
b:
	i = Fn10524(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return i
	}
a:
	return 0
c:
	Fn11264(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10525(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = Fn11256(m, int32(uint32(e)>>2))
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = l0 + d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if g&2 != 0 {
		goto c
	}
b:
	i = Fn10526(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return i
	}
a:
	return 0
c:
	Fn11264(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10527(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = Fn11256(m, int32(uint32(e)>>2))
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = l0 + d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if g&2 != 0 {
		goto c
	}
b:
	i = Fn10528(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return i
	}
a:
	return 0
c:
	Fn11264(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10529(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = Fn11256(m, int32(uint32(e)>>2))
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = l0 + d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if g&2 != 0 {
		goto c
	}
b:
	i = Fn10530(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return i
	}
a:
	return 0
c:
	Fn11264(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10532(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = Fn11256(m, int32(uint32(e)>>2))
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = l0 + d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if g&2 != 0 {
		goto c
	}
b:
	i = Fn10533(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return i
	}
a:
	return 0
c:
	Fn11264(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10534(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = Fn11256(m, int32(uint32(e)>>2))
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = l0 + d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if g&2 != 0 {
		goto c
	}
b:
	i = Fn10535(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return i
	}
a:
	return 0
c:
	Fn11264(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10536(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = Fn11256(m, int32(uint32(e)>>2))
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = l0 + d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if g&2 != 0 {
		goto c
	}
b:
	i = Fn10537(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return i
	}
a:
	return 0
c:
	Fn11264(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10538(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = Fn11256(m, int32(uint32(e)>>2))
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = l0 + d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if g&2 != 0 {
		goto c
	}
b:
	i = Fn10539(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return i
	}
a:
	return 0
c:
	Fn11264(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10548(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, b, j, k int32
	_ = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if e&10 != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if f&16 == 0 {
		goto b
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b = i
d:
	Fn11309(m, b, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	return k + 28
a:
	b = 25636192
	goto d
b:
	g = Fn10050(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto c
	}
e:
	return 0
}
func Fn10591(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, g, d, h, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if f != 0 {
		goto b
	}
	Fn10097(m, b, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 25636024
c:
	Fn9518(m, e, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+i)+8)) = 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	return j + 28
b:
	d = c
	goto c
a:
	return 0
}
func Fn10750(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var j, c, d, k, e, f, l, g, h, n, o, p, i, a, q, r int32
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	*(*int32)(unsafe.Add(b, uint32(l0+k)+8)) = 0
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if e == 10 {
		goto b
	}
	g = d
	h = e
c:
	switch h&255 - 2 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	case 8, 9, 13, 15:
		goto l
	case 10:
		goto m
	case 11:
		goto n
	case 12:
		goto o
	case 14:
		goto p
	case 16:
		goto q
	case 17:
		goto r
	default:
		i = 8710061
	}
s:
	a = i
a:
	*(*int32)(unsafe.Add(b, uint32(c))) = a
	Fn11871(m, 8679079, c)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto t
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.G0 = c + 16
	return r
q:
	i = 8704188
	goto s
e:
	a = 8779819
	goto a
d:
	a = 8799752
	goto a
l:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	a = 8493834
	goto a
p:
	a = 8894789
	goto a
o:
	a = 8890053
	goto a
i:
	a = 8414624
	goto a
n:
	a = 8837936
	goto a
m:
	a = 8838188
	goto a
k:
	a = 8868385
	goto a
h:
	a = 8757634
	goto a
g:
	a = 8493975
	goto a
f:
	a = 8459706
	goto a
j:
	n = *(*int32)(unsafe.Add(b, uint32(g)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+16))
	p = *(*int32)(unsafe.Add(b, uint32(o)+4))
	a = p + 16
	goto a
b:
	f = *(*int32)(unsafe.Add(b, uint32(d)))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	g = f + 8
	h = l
	goto c
t:
	return 0
}
func Fn10916(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h int32
	var i int64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + d
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if e != 10 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 1 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	Fn9481(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	return l1 + 28
b:
	return 0
}
func Fn10946(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, b, e, f, g int32
	var h int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + d
	h = *(*int64)(unsafe.Add(a, uint32(c)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[49])) = f
	Fn11220(m, b, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return 1
}
func Fn10963(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, g, d, h, i, j, k int32
	_ = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if f == 0 {
		goto a
	}
	d = c
b:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = Fn11675(m, l0+h, e, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	return k + 28
a:
	Fn10097(m, b, l0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		d = 25636024
		goto b
	}
c:
	return 0
}
func Fn10967(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, d, g, h, i, j, k int32
	_ = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + b
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if e == 0 {
		goto a
	}
	d = c
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = Fn11675(m, l0+g, d, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	return k + 28
a:
	Fn10097(m, b, l0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		d = 25636024
		goto b
	}
c:
	return 0
}
func Fn11143(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + e
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = c + 1
	if d < c {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
		*(*int64)(unsafe.Add(a, uint32(b))) = 4746794007248502784
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d
	}
	return l1 + 28
}
func Fn11147(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + e
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = c - 1
	if c <= d {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
		*(*int64)(unsafe.Add(a, uint32(b))) = -4476578029604175872
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d
	}
	return l1 + 28
}
func Fn11217(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, g, c, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = d - b
	if b == d {
		f = 64
	} else {
		f = int32(uint32(e) >> 3)
	}
	g = f << 4
	c = Fn9486(m, b, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c + g
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + e
	return
}
func Fn11225(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, a, c, d, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	a = f
	for {
		c = *(*int32)(unsafe.Add(b, uint32(a)+128))
		if c != 0 {
			a = c
			continue
		}
		break
		break
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)+140))
	if d != 0 {
		e = 0
		*(*int32)(unsafe.Add(b, uint32(d)+140)) = e
		*(*int32)(unsafe.Add(b, uint32(a)+140)) = e
	} else {
	}
	*(*int32)(unsafe.Add(b, uint32(a)+140)) = l0
	*(*int32)(unsafe.Add(b, uint32(l0)+140)) = a
	return a
}
func Fn11232(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if g != 0 {
		goto a
	}
	Fn11227(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	j = i | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(j)
a:
	Fn11227(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	return
c:
	Fn9523(m)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		return
	}
b:
	return
}
func Fn11248(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, g, h, i, j, c, k, l int32
	_ = k
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if f != 0 {
		goto a
	}
	Fn11227(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	i = h | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(i)
a:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if j&4 == 0 {
		goto d
	}
c:
	return
b:
	return
d:
	c = 0
	k = Fn9980(m, c, 8641274, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn11253(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = Fn9462(m)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = 1104
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = -2147483648
	*(*int64)(unsafe.Add(b, uint32(a)+20)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 23159960
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = -8589934584
	*(*int64)(unsafe.Add(b, uint32(a))) = 30064771073
	*(*int64)(unsafe.Add(b, uint32(a)+28)) = 8
	return a
}
func Fn11255(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = Fn9462(m)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = 1104
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = -2147483648
	*(*int64)(unsafe.Add(b, uint32(a)+20)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 23159960
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = -8589934584
	*(*int64)(unsafe.Add(b, uint32(a))) = 30064771073
	*(*int64)(unsafe.Add(b, uint32(a)+28)) = 1
	return a
}
func Fn11271(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, d, x, e, p, y, z, I, J, K, L, q, r, A, b, k int32
	var N, O, P, f, Q, R, S, l, B, g, T, U, h, C, i, s int32
	var D, E, V, W, X, Y, t, u, F, c, n, Z, aa, ab, j, ac int32
	var ad, ae, o, G, v, af, H int32
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w&32 != 0 {
		goto i
	}
	U = 25636192
	if U == l0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = af
k:
	return H
i:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if x == 0 {
		g = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = 24
	y = x * p
	z = y - p
	I = base.I32_div_u_s(z, p)
	if I&1 != 0 {
		goto l
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if J != 12 {
		q = d
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if L != 0 {
		q = d
		goto b
	}
	q = d - 1
b:
	r = q
	A = e + 24
m:
	if uint32(z) < 24 {
		g = r
		goto a
	}
	b = A
	k = r
n:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if N != 12 {
		f = k
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if P != 0 {
		f = k
		goto c
	}
	f = k - 1
c:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b+32))))
	if Q != 12 {
		l = f
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(b+24)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if S != 0 {
		l = f
		goto d
	}
	l = f - 1
d:
	B = b + 48
	if B != e+y {
		b = B
		k = l
		goto n
	}
	g = l
a:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g != T {
		H = g
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w & -33
	return g
l:
	r = d
	A = e
	goto m
j:
	h = *(*int32)(unsafe.Add(a, _consts[85]))
	C = *(*int32)(unsafe.Add(a, _consts[86]))
	if C == 0 {
		v = h
		goto e
	}
	i = *(*int32)(unsafe.Add(a, _consts[87]))
	s = 24
	D = C * s
	E = D - s
	V = base.I32_div_u_s(E, s)
	if V&1 != 0 {
		goto o
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if W != 12 {
		t = h
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if Y != 0 {
		t = h
		goto f
	}
	t = h - 1
f:
	u = t
	F = i + 24
p:
	if uint32(E) < 24 {
		v = u
		goto e
	}
	c = F
	n = u
q:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if Z != 12 {
		j = n
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if ab != 0 {
		j = n
		goto g
	}
	j = n - 1
g:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c+32))))
	if ac != 12 {
		o = j
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+24)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	if ae != 0 {
		o = j
		goto h
	}
	o = j - 1
h:
	G = c + 48
	if G != i+D {
		c = G
		n = o
		goto q
	}
	v = o
e:
	return v
o:
	u = h
	F = i
	goto p
}
func Fn11350(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d, e, f, g int32
	_ = d
	c = m.G0
	a = c - 32
	m.G0 = a
	d = Fn9852(m, l2, a+28, a+24, 0)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l1
	f = *(*int32)(unsafe.Add(b, uint32(a)+24))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = f
	Fn11865(m, 64, 8808790, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn11374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, l, n, o, p, w, x, f, g, y, q, h, r, c, d, z int32
	var s, A, B, t, i, u, j, k, v, C, e int32
	_ = w
	if l0 != l4 {
		e = l4
		goto a
	}
	if l2 == 0 {
		e = l4
		goto a
	}
	b = l1
	l = l2
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		goto f
	}
g:
	v = l - 1
	if v != 0 {
		b = b + 4
		l = v
		goto e
	}
	e = l4
a:
	return e
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	e = C
	goto a
f:
	o = n + 88
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p == 0 {
		goto i
	}
	f = p
j:
	g = *(*int32)(unsafe.Add(a, uint32(o)+16))
	y = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = *(*int32)(unsafe.Add(a, uint32(g+(y|f)<<2)))
	if q == -1 {
		goto k
	}
	h = q + g
	r = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if r == l3 {
		j = h
		goto c
	}
	c = h
	d = r
l:
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z != f {
		goto b
	}
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if s != A {
		goto b
	}
	B = Fn27942(m, d+16, l3+16, s)
	a = m.M
	if B == 0 {
		j = c
		goto c
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t == -1 {
		goto m
	}
	i = t + g
	u = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if u != l3 {
		c = i
		d = u
		goto l
	}
	j = i
c:
	k = j
d:
	if k != 0 {
		goto h
	}
	goto g
i:
	w = Fn11765(m, l3)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	f = x
	goto j
k:
	k = 0
	goto d
m:
	k = 0
	goto d
}
func Fn11406(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, a, c, d, f int32
	e = m.G0
	a = e - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0
	if l1 == 2 {
		c = 25636632
	} else {
		c = 25640212
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, _consts[88])) = d
	Fn11318(m, d, 8495, a+12)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn11462(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, c, h, i, b, d, j int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	c = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if c != 0 {
		goto b
	}
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	d = b
c:
	j = m.G0
	m.G0 = j + 32
	return d
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = m.T0[c].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		d = h
		goto c
	}
	return 0
}
func Fn11544(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var f, a, c, d, e, g, h int32
	f = m.G0
	a = f - 16
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c&4 != 0 {
		d = 8788201
	} else {
		d = 8905830
	}
	if c&1 != 0 {
		e = 8968932
	} else {
		e = d
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	Fn11869(m, 0, 9031305, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn11552(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, c, d, h, e, i int32
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g&64 != 0 {
		c = 6
	} else {
		c = 262
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(d)+200))
	e = 0
	Fn10032(m, h, l0, d, l2, 1, b, e, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn11650(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, d, q, e, f, r, g, h, s, t, u, i, b, j, k, v int32
	var l, n, w, x, y, o, c, z int32
	p = m.G0
	d = p - 16
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, _consts[89]))
	if q == 0 {
		goto c
	}
d:
	m.G0 = d + 16
	return
c:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if e == 10 {
		goto e
	}
	g = l1
	h = e
f:
	switch h&255 - 2 {
	case 0, 1, 16:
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
	case 8, 9, 13, 15:
		goto n
	case 10:
		goto o
	case 11:
		goto p
	case 12:
		goto q
	case 14:
		goto r
	case 17:
		goto s
	default:
		i = 8710061
	}
t:
	b = i
a:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if j == 10 {
		goto u
	}
	l = l2
	n = j
v:
	switch n&255 - 2 {
	case 0, 1, 16:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto B
	case 7:
		goto C
	case 8, 9, 13, 15:
		goto D
	case 10:
		goto E
	case 11:
		goto F
	case 12:
		goto G
	case 14:
		goto H
	case 17:
		goto I
	default:
		o = 8710061
	}
J:
	c = o
b:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn11871(m, 8564091, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto K
	}
	goto d
g:
	i = 8704188
	goto t
n:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	b = 8493834
	goto a
r:
	b = 8894789
	goto a
q:
	b = 8890053
	goto a
k:
	b = 8414624
	goto a
p:
	b = 8837936
	goto a
o:
	b = 8838188
	goto a
m:
	b = 8868385
	goto a
j:
	b = 8757634
	goto a
i:
	b = 8493975
	goto a
h:
	b = 8459706
	goto a
l:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b = u + 16
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	g = f + 8
	h = r
	goto f
w:
	o = 8704188
	goto J
D:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	c = 8493834
	goto b
H:
	c = 8894789
	goto b
G:
	c = 8890053
	goto b
A:
	c = 8414624
	goto b
F:
	c = 8837936
	goto b
E:
	c = 8838188
	goto b
C:
	c = 8868385
	goto b
z:
	c = 8757634
	goto b
y:
	c = 8493975
	goto b
x:
	c = 8459706
	goto b
B:
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = y + 16
	goto b
u:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	l = k + 8
	n = v
	goto v
K:
	return
}
func Fn11674(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, i, d, e int32
	var j, k, b, l, n, c float64
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if f == 5 {
		goto b
	}
	k = Fn11645(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = k
c:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if h == 5 {
		goto d
	}
	n = Fn11645(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = n
e:
	if base.F64_lt(b, c) != 0 {
		goto f
	}
	d = 1
g:
	if base.F64_ne(b, c) != 0 {
		goto h
	}
	e = 0
i:
	return e
b:
	j = *(*float64)(unsafe.Add(a, uint32(l0)))
	b = j
	goto c
a:
	return 0
d:
	l = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = l
	goto e
f:
	d = -1
	goto g
h:
	e = d
	goto i
}
func Fn11698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, f, g, d, e, h int32
	if l2 != 0 {
		b = l1
		c = l0
		for {
			f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
			g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[12]))))
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(g)
			d = 1
			e = b + d
			if uint32(e) < uint32(l1+l2) {
				b = e
				c = c + d
				continue
			}
			break
			break
		}
	} else {
	}
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+l2))) = uint8(h)
	return l0
}
func Fn11729(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, c, f int32
	Fn11727(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	if c&65280 != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = f + 1
	} else {
	}
	return
}
func Fn11755(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	var c, d int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if c&64 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	return
}
func Fn11767(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, e, g, h, d, i, j, f int32
	if l2 != 0 {
		b = l0
		c = l1
		e = l2
		for {
			g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
			h = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>4))+uint32(_consts[90]))))
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(h)
			d = 1
			i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
			j = int32(*(*uint8)(unsafe.Add(a, uint32(i&15)+uint32(_consts[90]))))
			*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(j)
			f = e - d
			if f != 0 {
				b = b + 2
				c = c + d
				e = f
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn11777(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, g, d int32
	e = *(*int32)(unsafe.Add(a, _consts[91]))
	if l0 != 0 {
		b = e
	} else {
		b = 8595
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = b
	f = *(*int32)(unsafe.Add(a, _consts[93]))
	if l0 != 0 {
		c = f
	} else {
		c = 8594
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = c
	g = *(*int32)(unsafe.Add(a, _consts[94]))
	if l0 != 0 {
		d = g
	} else {
		d = 8596
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = d
	return
}
func Fn11846(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, a, f, c, g, h, i, d int32
	e = m.G0
	a = e - 16
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 0
	Fn11847(m, a+8, l0, 0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	c = *(*int32)(unsafe.Add(b, uint32(a)+8))
	if c != 0 {
		g = *(*int32)(unsafe.Add(b, uint32(c)+12))
		h = 0
		*(*uint8)(unsafe.Add(b, uint32(c+g)+16)) = uint8(h)
		i = *(*int32)(unsafe.Add(b, uint32(a)+8))
		d = i
	} else {
		d = 0
	}
	m.G0 = a + 16
	return d
}
func Fn11860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, c, d, e, j, k, l, n, o, p, f, q, g, r, s int32
	var t, h, u int32
	i = m.G0
	b = i - 16
	m.G0 = b
	if l1 == 0 {
		goto c
	}
	h = l1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	Fn11862(m, l0, h, l2, l3, l4)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto e
	}
	m.G0 = b + 16
	return
c:
	c = b + 12
	d = b + 4
	if base.I32_popcnt(l0) != 1 {
		goto a
	}
	e = base.I32_ctz(l0)
	if 14 < uint32(e) {
		goto a
	}
	if int32(1)<<(uint(e)%32)&30671 == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if j != 0 {
		goto f
	}
	n = Fn10016(m)
	a = m.M
	if n == 0 {
		goto a
	}
	o = Fn10024(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = Fn10025(m)
	a = m.M
	f = p
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q == 0 {
		goto b
	}
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = t
	goto d
b:
	r = *(*int32)(unsafe.Add(a, _consts[96]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+44))
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	goto h
a:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	goto b
f:
	k = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	l = *(*int32)(unsafe.Add(a, _consts[99]))
	f = l
	goto g
e:
	return
}
func Fn11872(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, c, h, i, j int32
	_, _ = e, h
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn11842(m, b+8, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[100]))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = Fn9980(m, g, c, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn11883(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	_, _ = f, h
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[101]))
	e = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if e != 0 {
		goto b
	}
	h = m.T0[b].(func(*base.Module, int32, int32) int32)(m, 8770718, 3)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
d:
	j = m.G0
	m.G0 = j + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = m.T0[b].(func(*base.Module, int32, int32) int32)(m, 8689213, 2)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto d
	}
c:
	return
}
func Fn11886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, b, d, e int32
	if l1 == 0 {
		*(*int32)(unsafe.Add(a, _consts[103])) = 1048576
		return 0
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn11419(m, l1, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if 0 <= b {
		goto b
	}
	Fn11863(m, 2, 8617565, 0)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return -1
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, _consts[103])) = b
	return 0
}
func Fn11909(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j int32
	_ = g
	b = m.G0
	m.G0 = b - 32
	c = m.G0
	if c < 0 {
		goto b
	}
	if l0 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d < 0 {
		goto c
	}
	f = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if f != 0 {
		goto a
	}
	g = Fn9097(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	i = 1
	*(*uint8)(unsafe.Add(a, _consts[104])) = uint8(i)
a:
	j = m.G0
	m.G0 = j + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8945(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto a
	}
d:
	return
}
func Fn11952(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, c, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if d != 0 {
		b = d
		for {
			e = *(*int32)(unsafe.Add(a, uint32(b)+4))
			Fn27978(m, b)
			a = m.M
			if e != 0 {
				b = e
				continue
			}
			break
			break
		}
	} else {
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
	if f != 0 {
		c = f
		for {
			g = *(*int32)(unsafe.Add(a, uint32(c)+8))
			Fn27978(m, c)
			a = m.M
			if g != 0 {
				c = g
				continue
			}
			break
			break
		}
	} else {
	}
	Fn27978(m, l0)
	a = m.M
	return
}
func Fn11974(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	_, _ = d, f
	b = 15
	c = 0
	d = Fn12078(m, b, 25663920, c)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[107]))
	f = Fn12047(m, c-e, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if h != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if i&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[110])) = 1
	return
b:
	return
a:
	Fn27720(m, 0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11979(m *base.Module) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l int32
	b = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if b != 1 {
		goto a
	}
	c = Fn11950(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[112]))
	j = Fn27888(m, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != -1 {
		goto a
	}
d:
	Fn8945(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return 0
b:
	return 0
c:
	e = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[113]))
	g = Fn11958(m, f, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g == 0 {
		goto d
	}
	goto a
	goto a
}
func Fn12051(m *base.Module) int32 {
	a := m.M
	var g, c, d, h, e, b, f, i int32
	g = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if g == 0 {
		c = 64
		d = m.Gophper.User_ids(m, int32(25665104), c)
		a = m.M
		h = 1
		*(*uint8)(unsafe.Add(a, _consts[114])) = uint8(h)
		e = 0
		if e < d {
			b = d
		} else {
			b = e
		}
		if 64 <= b {
			f = c
		} else {
			f = b
		}
		*(*int32)(unsafe.Add(a, _consts[115])) = f
	} else {
	}
	i = *(*int32)(unsafe.Add(a, _consts[116]))
	return i
}
func Fn12052(m *base.Module) int32 {
	a := m.M
	var g, c, d, h, e, b, f, i int32
	g = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if g == 0 {
		c = 64
		d = m.Gophper.User_ids(m, int32(25665104), c)
		a = m.M
		h = 1
		*(*uint8)(unsafe.Add(a, _consts[114])) = uint8(h)
		e = 0
		if e < d {
			b = d
		} else {
			b = e
		}
		if 64 <= b {
			f = c
		} else {
			f = b
		}
		*(*int32)(unsafe.Add(a, _consts[115])) = f
	} else {
	}
	i = *(*int32)(unsafe.Add(a, _consts[117]))
	return i
}
func Fn12113(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = 1
	if uint32(l0) <= uint32(b) {
		goto b
	}
	c = l0
a:
	d = Fn27977(m, c)
	a = m.M
	if d == 0 {
		goto c
	}
	return d
b:
	c = b
	goto a
d:
	Fn12100(m, 8852832, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *(*int32)(unsafe.Add(a, _consts[118]))
	if e == 0 {
		goto d
	}
	m.T0[e].(func(*base.Module))(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto a
	}
e:
	return 0
}
func Fn12135(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j int32
	b = m.G0
	m.G0 = b - 32
	c = m.G0
	if c < 0 {
		goto a
	}
	if l0 != 0 {
		goto b
	}
c:
	j = m.G0
	m.G0 = j + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if d&4 == 0 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, _consts[15]))
	m.T0[h].(func(*base.Module, int32))(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto f
	}
	goto c
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, _consts[15]))
	m.T0[f].(func(*base.Module, int32))(m, e)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto e
	}
f:
	return
}
func Fn12141(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, d, e, f, i, b int32
	c = -1
	if l0 == 0 {
		b = c
	} else {
		g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
		if g&7 != 0 {
			b = c
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			if uint32(h-d) < uint32(l1) {
				b = c
			} else {
				e = l1 + d
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
				f = 0
				i = *(*int32)(unsafe.Add(a, uint32(l0)))
				*(*uint8)(unsafe.Add(a, uint32(i+e))) = uint8(f)
				b = f
			}
		}
	}
	return b
}
func Fn12148(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		if l1 == 0 {
		} else {
			b = *(*int32)(unsafe.Add(a, uint32(l0)))
			*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b
			*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l2 + b
			c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b + c
		}
	}
	return
}
func Fn12193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var P, Q, x, p, q, r, y, z, R, s, a, c, g, S, A, T int32
	var B, C, j, D, E, t, u, k, F, h, i, G, H, U, V, I int32
	var J, K, L, l, v, n, w, d, e, f, N, O, o int32
	_ = T
	if l3 == 0 {
		goto d
	}
	q = -1
	if l1 == 0 {
		o = q
		goto b
	}
	if l2 == 0 {
		o = q
		goto b
	}
	if l4 == 0 {
		o = q
		goto b
	}
	if l3 == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(b, uint32(l4)))
	if y <= 0 {
		n = l1
		w = l3
		goto c
	}
	z = y + l3
	R = *(*int32)(unsafe.Add(b, uint32(l2)))
	s = l1 + R&-2
	a = l1
	c = l3
f:
	g = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	if 0 <= g {
		goto g
	}
	A = g & 255
	if uint32(g) <= 4294967263 {
		goto h
	}
	T = base.B2i32(uint32(g) < 4294967280)
	if uint32(g) < 4294967280 {
		goto i
	}
	B = 65536
j:
	if uint32(g) < 4294967280 {
		goto k
	}
	C = 4
l:
	j = C
	D = B
	E = A & 15
m:
	if z-c < j {
		n = a
		w = c
		goto c
	}
	t = E
	u = 1
n:
	k = -2
	F = int32(*(*uint8)(unsafe.Add(b, uint32(u+c))))
	if F&192 != 128 {
		d = a
		e = c
		f = k
		goto a
	}
	h = t << 6
	i = h | F&63
	G = u + 1
	if j != G {
		t = i
		u = G
		goto n
	}
	if uint32(i) < uint32(D) {
		d = a
		e = c
		f = k
		goto a
	}
	if 1114111 < uint32(h) {
		d = a
		e = c
		f = k
		goto a
	}
	if t&67108832 == 864 {
		d = a
		e = c
		f = k
		goto a
	}
	if uint32(h) <= 65535 {
		goto o
	}
	if s-a < 4 {
		goto p
	}
	*(*uint8)(unsafe.Add(b, uint32(a)+2)) = uint8(i)
	H = i - 65536
	U = int32(uint32(H) >> 10)
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(U)
	V = int32(uint32(H)>>18) | 216
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(V)
	I = 3
	J = I
	K = int32(uint32(h)>>8)&I | -36
	L = 4
q:
	*(*uint8)(unsafe.Add(b, uint32(a+J))) = uint8(K)
	l = c + j
	v = a + L
r:
	if uint32(l) < uint32(z) {
		a = v
		c = l
		goto f
	}
	n = v
	w = l
c:
	d = n
	e = w
	f = n - l1
a:
	*(*int32)(unsafe.Add(b, uint32(l2))) = d - l1
	N = f
	O = e - l3
s:
	*(*int32)(unsafe.Add(b, uint32(l4))) = O
	o = N
b:
	return o
d:
	P = *(*int32)(unsafe.Add(b, uint32(l2)))
	if !(2 <= P) {
		p = 0
		*(*int32)(unsafe.Add(b, uint32(l2))) = p
		*(*int32)(unsafe.Add(b, uint32(l4))) = p
		return p
	}
	Q = 65279
	*(*uint16)(unsafe.Add(b, uint32(l1))) = uint16(Q)
	x = 2
	*(*int32)(unsafe.Add(b, uint32(l2))) = x
	*(*int32)(unsafe.Add(b, uint32(l4))) = 0
	return x
e:
	r = 0
	*(*int32)(unsafe.Add(b, uint32(l2))) = r
	N = r
	O = r
	goto s
g:
	if !(uint32(s) <= uint32(a)) {
		S = 0
		*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(S)
		*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(g)
		l = c + 1
		v = a + 2
		goto r
	}
	d = a
	e = c
	f = -3
	goto a
h:
	if !(uint32(g) < 4294967234) {
		j = 2
		D = 128
		E = A & 31
		goto m
	}
	d = a
	e = c
	f = -2
	goto a
i:
	B = 2048
	goto j
k:
	C = 3
	goto l
o:
	if !(uint32(s) <= uint32(a)) {
		*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(i)
		J = 1
		K = int32(uint32(h) >> 8)
		L = 2
		goto q
	}
	d = a
	e = c
	f = -3
	goto a
p:
	d = a
	e = c
	f = -3
	goto a
}
func Fn12198(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h int32
	_ = g
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[119]))
	if d == 0 {
		e = *(*int32)(unsafe.Add(a, _consts[120]))
		*(*int32)(unsafe.Add(a, _consts[119])) = e
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	f = *(*int32)(unsafe.Add(a, _consts[119]))
	g = Fn27967(m, f, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn12213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32 {
	c := m.M
	var b, d, a, e, f int32
	b = 0
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l14
	e = Fn12205(m, l0, l1, l2, l3, l4, l5, l6, l7, l8, b, l9, l10, l11, l12, b, l13, l14)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn12405(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, c, f, g, h, i int32
	if l0 != 0 {
		goto c
	}
d:
	return
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto e
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		goto g
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[15]))
	m.T0[h].(func(*base.Module, int32))(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto d
e:
	d = *(*int32)(unsafe.Add(a, _consts[15]))
	m.T0[d].(func(*base.Module, int32))(m, b)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto f
	}
b:
	return
g:
	f = *(*int32)(unsafe.Add(a, _consts[15]))
	m.T0[f].(func(*base.Module, int32))(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn12484(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, k, c int32
	d = 0
	b = Fn12482(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		c = d
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch f - 2 {
	case 0:
		goto c
	default:
		c = d
	case 14:
		goto d
	}
b:
	return c
a:
	return 0
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+48))
	j = Fn12622(m, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = j
	goto b
c:
	g = Fn12456(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
}
func Fn12485(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, e, f, g, h, i, j, k, d int32
	c = 0
	b = Fn12444(m, l0, l1, c, 1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		d = c
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch f - 2 {
	case 0:
		goto c
	default:
		d = c
	case 14:
		goto d
	}
b:
	return d
a:
	return 0
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+48))
	j = Fn12622(m, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = j
	goto b
c:
	g = Fn12456(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
}
func Fn12486(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, k, c int32
	d = 0
	b = Fn12444(m, l0, l1, l2, 1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		c = d
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch f - 2 {
	case 0:
		goto c
	default:
		c = d
	case 14:
		goto d
	}
b:
	return c
a:
	return 0
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+48))
	j = Fn12622(m, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = j
	goto b
c:
	g = Fn12456(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
}
func Fn12540(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h int32
	d = *(*int32)(unsafe.Add(a, _consts[121]))
	b = m.T0[d].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
c:
	return 0
a:
	return 0
b:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	if l0 == 0 {
		goto d
	}
	c = Fn12622(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if c != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, _consts[15]))
	m.T0[g].(func(*base.Module, int32))(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto c
d:
	return b
e:
	return b
}
func Fn12591(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, g, h, i, j, k, l, c, n, d, e, o int32
	b = 0
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < b {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		i = Fn12021(m, h)
		a = m.M
		j = *(*int32)(unsafe.Add(a, _consts[15]))
		m.T0[j].(func(*base.Module, int32))(m, l0)
		a = m.M
		k = m.ExcPending
		if k != 0 {
			return 0
		}
		if i < 0 {
			l = *(*int32)(unsafe.Add(a, _consts[122]))
			c = l - 2
			if uint32(c) <= 73 {
				n = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[123]))))
				d = n
			} else {
				d = 1500
			}
			e = d
		} else {
			e = b
		}
		o = m.G0
		m.G0 = o + 32
		return e
	}
}
func Fn12604(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b, k int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[124]))
	if e != 0 {
		goto b
	}
	i = Fn12601(m, l0, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	b = i
d:
	k = m.G0
	m.G0 = k + 32
	return b
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = *(*int32)(unsafe.Add(a, _consts[124]))
	g = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = g
		goto d
	}
c:
	return 0
}
func Fn12607(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, i, h, j, k, d, e, l, n, f, c int32
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		c = b
		goto a
	}
	d = g
d:
	e = 0
	if d == e {
		f = e
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if l&3 != 0 {
		f = e
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	f = n
b:
	c = f
a:
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h == 0 {
		c = b
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		c = b
		goto a
	}
	d = h
	goto d
}
func Fn12608(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, i, h, j, k, d, e, l, n, f, c int32
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		c = b
		goto a
	}
	d = g
d:
	e = 0
	if d == e {
		f = e
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if l&3 != 0 {
		f = e
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = n
b:
	c = f
a:
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h == 0 {
		c = b
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		c = b
		goto a
	}
	d = h
	goto d
}
func Fn12625(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, b, c, f, d int32
	if l0 == l1 {
		goto a
	}
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	a = l0
	b = l1
d:
	c = int32(*(*uint8)(unsafe.Add(e, uint32(a))))
	f = int32(*(*uint8)(unsafe.Add(e, uint32(b))))
	if c != f {
		goto e
	}
	d = 1
	if c != 0 {
		a = a + d
		b = b + d
		goto d
	}
	return 1
a:
	return 1
b:
	return 0
c:
	return 0
e:
	return 0
}
func Fn12655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, g, h, i, j, d, k, e, f int32
	if l1 == 0 {
		goto a
	}
	b = l1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = m.T0[c].(func(*base.Module, int32, int32, int32) int32)(m, g, b, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i != 0 {
		goto a
	}
	d = Fn12483(m, b, l2, 8873668)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if d != 0 {
		f = d
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if e != 0 {
		b = e
		goto c
	}
a:
	f = 0
d:
	return f
b:
	return 0
}
func Fn12667(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, e, d, g, f, h int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		goto d
	}
	f = c
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	Fn12657(m, l0, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto c
d:
	b = c
f:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn12657(m, b, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d != 0 {
		b = d
		goto f
	}
	f = d
	goto e
a:
	return
}
func Fn12732(m *base.Module, l0 int32) {
	a := m.M
	var b, e, d, f, c, g int32
	if l0 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d != 0 {
		goto d
	}
	c = 0
	Fn12202(m, c, c, c, 1, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	return
c:
	b = 0
	Fn12202(m, b, b, b, 1, b)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
a:
	return
d:
	Fn12324(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12752(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, g, f, h, b, i, c int32
	d = 0
	if l1 == d {
		c = d
		goto b
	}
	e = Fn12622(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f != 0 {
		goto d
	}
	b = 0
	Fn12202(m, b, b, b, 1, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	c = 0
b:
	return c
a:
	return 0
d:
	Fn12324(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12765(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, b, h, i, j, c int32
	d = 0
	if l0 == d {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if e == 0 {
		c = d
		goto a
	}
	f = 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if g != 0 {
		goto d
	}
	b = e
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h == 1 {
		goto f
	}
b:
	c = 0
a:
	return c
c:
	return -1
d:
	b = g
	goto e
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if i != 0 {
		c = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if j != 0 {
		c = f
		goto a
	}
	goto b
	goto b
}
func Fn12831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var b, d, g, c, h, e, f, a int32
	b = -1
	if l1 == 0 {
		a = b
		goto a
	}
	if l2 == 0 {
		a = b
		goto a
	}
	d = Fn13095(m, l1, 9001877)
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if d == 0 {
		a = b
		goto a
	}
	c = Fn13098(m, d, l2, l3, l4)
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	switch c {
	case 0:
		goto c
	default:
	case 2:
		a = c
		goto a
	}
	e = 0
	if c <= e {
		goto d
	}
	f = e
e:
	a = f
a:
	return a
b:
	return 0
c:
	return 1
d:
	f = -1
	goto e
}
func Fn12840(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	if l0 != 0 {
		goto b
	}
c:
	i = m.G0
	m.G0 = i + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, _consts[15]))
	m.T0[g].(func(*base.Module, int32))(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto f
	}
	goto c
d:
	e = *(*int32)(unsafe.Add(a, _consts[15]))
	m.T0[e].(func(*base.Module, int32))(m, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto e
	}
f:
	return
}
func Fn12841(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h int32
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[121]))
	b = m.T0[d].(func(*base.Module, int32) int32)(m, 160)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	base.MemoryFill(m, b, int32(0), int32(160))
	g = Fn12622(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	return b
b:
	return 0
a:
	return 0
c:
	c = 0
	Fn12202(m, c, c, c, 18, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
}
func Fn12989(m *base.Module, l0 int32) {
	a := m.M
	var b, f, g, h, i, c, d, e, j int32
	b = 0
	if l0 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
		f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = f + 1
		g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		c = i
		d = h
		e = g
	} else {
		c = b
		d = b
		e = b
	}
	Fn12202(m, d, c, e, 17, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return
	}
	return
}
func Fn13003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, c, f, g, h int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.T0[c].(func(*base.Module, int32, int32, int32, int32))(m, f, l1, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
a:
	h = m.G0
	m.G0 = h + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn13004(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, g, d, e, h, i, j, b, k int32
	a = 0
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < a {
		goto b
	}
	if l0 == 0 {
		b = a
		goto a
	}
	d = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if d == 0 {
		b = a
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(d)+4))
	if e == 0 {
		b = a
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	i = m.T0[e].(func(*base.Module, int32) int32)(m, h)
	c = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	b = i
a:
	k = m.G0
	m.G0 = k + 32
	return b
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn13005(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, g, d, e, h, i, j, b, k int32
	a = 0
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < a {
		goto b
	}
	if l0 == 0 {
		b = a
		goto a
	}
	d = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if d == 0 {
		b = a
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(d)+8))
	if e == 0 {
		b = a
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	i = m.T0[e].(func(*base.Module, int32) int32)(m, h)
	c = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	b = i
a:
	k = m.G0
	m.G0 = k + 32
	return b
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn13006(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, g, d, e, h, i, j, b, k int32
	a = 0
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < a {
		goto b
	}
	if l0 == 0 {
		b = a
		goto a
	}
	d = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if d == 0 {
		b = a
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(d)+12))
	if e == 0 {
		b = a
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	i = m.T0[e].(func(*base.Module, int32) int32)(m, h)
	c = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	b = i
a:
	k = m.G0
	m.G0 = k + 32
	return b
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn13007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, f, g, d, e, h, i, j, b, k int32
	a = 0
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < a {
		goto b
	}
	if l0 == 0 {
		b = a
		goto a
	}
	d = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if d == 0 {
		b = a
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(d)+16))
	if e == 0 {
		b = a
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	i = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, h, l1, l2)
	c = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	b = i
a:
	k = m.G0
	m.G0 = k + 32
	return b
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn13008(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, f, g, d, e, h, i, j, b, k int32
	a = 0
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < a {
		goto b
	}
	if l0 == 0 {
		b = a
		goto a
	}
	d = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if d == 0 {
		b = a
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(d)+20))
	if e == 0 {
		b = a
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	i = m.T0[e].(func(*base.Module, int32, int32) int32)(m, h, l1)
	c = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	b = i
a:
	k = m.G0
	m.G0 = k + 32
	return b
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn13009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, e, b, c, f, g, h int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, f, l1, l2, l3, l4, l5)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
a:
	h = m.G0
	m.G0 = h + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn13010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, c, f, g, h int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.T0[c].(func(*base.Module, int32, int32, int32, int32))(m, f, l1, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
a:
	h = m.G0
	m.G0 = h + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn13012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, c, f, g, h int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.T0[c].(func(*base.Module, int32, int32, int32, int32))(m, f, l1, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
a:
	h = m.G0
	m.G0 = h + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn13013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, e, b, c, f, g, h int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, f, l1, l2, l3, l4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
a:
	h = m.G0
	m.G0 = h + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn13014(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, c, f, g, h int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.T0[c].(func(*base.Module, int32, int32))(m, f, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
a:
	h = m.G0
	m.G0 = h + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn13015(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, c, f, g, h int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.T0[c].(func(*base.Module, int32))(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
a:
	h = m.G0
	m.G0 = h + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn13016(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, c, f, g, h int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.T0[c].(func(*base.Module, int32))(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
a:
	h = m.G0
	m.G0 = h + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn13017(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, c, f, g, h int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.T0[c].(func(*base.Module, int32, int32, int32))(m, f, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
a:
	h = m.G0
	m.G0 = h + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn13018(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, c, f, g, h int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.T0[c].(func(*base.Module, int32, int32))(m, f, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
a:
	h = m.G0
	m.G0 = h + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn13019(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, f, g, d, e, h, i, j, b, k int32
	a = 0
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < a {
		goto b
	}
	if l0 == 0 {
		b = a
		goto a
	}
	d = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if d == 0 {
		b = a
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(d)+96))
	if e == 0 {
		b = a
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	i = m.T0[e].(func(*base.Module, int32, int32) int32)(m, h, l1)
	c = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	b = i
a:
	k = m.G0
	m.G0 = k + 32
	return b
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn13020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, c, f, g, h int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.T0[c].(func(*base.Module, int32, int32, int32, int32))(m, f, l1, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
a:
	h = m.G0
	m.G0 = h + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn13026(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, c, f, g, h int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.T0[c].(func(*base.Module, int32, int32))(m, f, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
a:
	h = m.G0
	m.G0 = h + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn13029(m *base.Module, l0 int32) {
	a := m.M
	var b, f, g, h, i, c, d, e, j int32
	b = 0
	if l0 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
		f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 1
		g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		c = i
		d = h
		e = g
	} else {
		c = b
		d = b
		e = b
	}
	Fn12202(m, d, c, e, 16, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return
	}
	return
}
func Fn13093(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, e int32
	var c int64
	d = *(*int32)(unsafe.Add(b, _consts[121]))
	a = m.T0[d].(func(*base.Module, int32) int32)(m, 32)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		c = 0
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
		*(*int64)(unsafe.Add(b, uint32(a))) = c
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
		*(*int32)(unsafe.Add(b, uint32(a))) = 21
	} else {
	}
	return a
}
func Fn13118(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, b, c, g, h, i, j, k int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto a
	}
	if l0 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = f
c:
	if b != 0 {
		goto d
	}
e:
	k = m.G0
	m.G0 = k + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = 0
	goto c
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c != 0 {
		goto f
	}
g:
	i = *(*int32)(unsafe.Add(a, _consts[15]))
	m.T0[i].(func(*base.Module, int32))(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto h
	}
	goto e
f:
	g = *(*int32)(unsafe.Add(a, _consts[15]))
	m.T0[g].(func(*base.Module, int32))(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto g
	}
h:
	return
}
func Fn13122(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var e, b, f, d, a, g, h int32
	_ = g
	e = m.G0
	b = e - 16
	m.G0 = b
	if l0 != 0 {
		f = *(*int32)(unsafe.Add(c, uint32(l0)+32))
		d = f
	} else {
		d = 0
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = l2
	a = 0
	g = Fn12213(m, a, a, a, d, a, 25, l1, 3, a, a, a, a, a, 8580213, b)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn13212(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, e, d, f, g, h, i, b int32
	a = 0
	if l0 == a {
		b = a
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	if e == 0 {
		b = a
		goto a
	}
	d = *(*int32)(unsafe.Add(c, uint32(e)+4))
	if d == 0 {
		b = a
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(d)+4))
	if f != 1 {
		b = a
		goto a
	}
	if l1 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(c, uint32(l1)+24))
	b = i
a:
	return b
b:
	g = *(*int32)(unsafe.Add(c, uint32(e)))
	if d == g {
		b = a
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(d)+44))
	return h
}
func Fn13352(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e, f, g int32
	var h, i, j, k int64
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto a
	}
	a = c
b:
	d = 0
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if e == d {
		f = d
		goto c
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)))
	i = *(*int64)(unsafe.Add(b, uint32(l1)))
	if h != i {
		a = e
		goto b
	}
	f = a
c:
	j = *(*int64)(unsafe.Add(b, uint32(a)))
	k = *(*int64)(unsafe.Add(b, uint32(l1)))
	if j == k {
		goto d
	}
	g = f
e:
	return g
a:
	return 0
d:
	g = a
	goto e
}
func Fn13395(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15841(m, d, 8988693, 233)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	if l1 == b {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = Fn15853(m, f, g, 8988693, 237)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
		return base.B2i32(c != 0)
	}
a:
	return 0
b:
	return 1
}
func Fn13446(m *base.Module) {
	a := m.M
	var b, c, d, e, f, g int32
	_ = b
	b = Fn13429(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn27931(m, 25496672, 9, 64, 9019)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn27931(m, 25497248, 167, 64, 9019)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn27931(m, 25507936, 2, 64, 9019)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		g = 1
		*(*uint8)(unsafe.Add(a, _consts[125])) = uint8(g)
		return
	}
a:
	return
}
func Fn13468(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e int32
	if 33 <= uint32(l2) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = l2
	if l2 != 0 {
		goto c
	}
d:
	return
b:
	Fn14959(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8987124, 1039, 8433502)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 20, 273, b, b)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
a:
	return
c:
	base.MemoryCopy(m, l0+244, l1, l2)
	goto d
}
func Fn13484(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, f, d, a, g, h, i, j, c, k int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto b
	}
	d = -1
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if a == 0 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(a)))
	if g != 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)+56))
	i = m.T0[h].(func(*base.Module, int32) int32)(m, a)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	c = i
a:
	k = m.G0
	m.G0 = k + 32
	return c
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn13503(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, c, e int32
	if l0 != 0 {
		goto a
	}
b:
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+908))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if c == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+912))
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	return
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto c
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	return
}
func Fn13505(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, a, f, b, e, g int32
	d = l0 + 588
	a = *(*int32)(unsafe.Add(c, uint32(l0)+584))
	if uint32(a) <= 3 {
		f = m.G0
		b = f - 16
		*(*int32)(unsafe.Add(c, uint32(b)+12)) = 0
		if a != 0 {
			base.MemoryCopy(m, b+12, d, a)
		} else {
		}
		e = b + 12
	} else {
		e = d
	}
	g = *(*int32)(unsafe.Add(c, uint32(e)))
	return g
}
func Fn13522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, i, j, k, c int32
	b = 0
	if l1|l2 == b {
		c = b
		goto a
	}
	if l1 != 0 {
		goto d
	}
e:
	if l2 != 0 {
		goto f
	}
b:
	c = 1
a:
	return c
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	g = Fn16840(m, d, l1, e, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if g == 0 {
		c = b
		goto a
	}
	goto e
c:
	return 0
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = Fn16841(m, i, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if j == 0 {
		c = b
		goto a
	}
	goto b
	goto b
}
func Fn13543(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, i, c, d, j, k, e, f int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if g&32 != 0 {
		goto a
	}
	f = -2
b:
	return f
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b != 0 {
		goto c
	}
	c = 1
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto e
	}
	e = c
f:
	f = base.B2i32(0 < e)
	goto b
c:
	h = Fn13577(m, b, l1, 1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		c = h
		goto d
	}
g:
	return 0
e:
	j = Fn13574(m, d, l1, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto g
	}
	e = j
	goto f
}
func Fn13567(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, g, b, f, d, h, i, j, k, l int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if e != 0 {
		b = e
		goto a
	}
	c = Fn16444(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	f = 9045
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d == f {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h < 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	i = Fn13418(m, b, l1, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k == d {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l < 2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	return i
b:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 9075
	goto f
}
func Fn13624(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var b, e, h, a, f, i, g, c int32
	b = 0
	e = *(*int32)(unsafe.Add(d, uint32(l0)+980))
	if e == b {
		c = b
		goto a
	}
	h = *(*int32)(unsafe.Add(d, uint32(l0)+976))
	a = h
	f = e
b:
	i = int32(*(*uint16)(unsafe.Add(d, uint32(a+16))))
	if l1 != i {
		goto c
	}
	c = a
a:
	return c
c:
	g = f - 1
	if g != 0 {
		a = a + 40
		f = g
		goto b
	}
	c = b
	goto a
}
func Fn13629(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, b, e, i, c, f, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	b = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	c = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	if b != c {
		return base.B2i32(uint32(b) < uint32(c)) - base.B2i32(uint32(c) < uint32(b))
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	return base.B2i32(uint32(g) < uint32(f)) - base.B2i32(uint32(f) < uint32(g))
}
func Fn13638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, c, h, b, d, e int32
	if l1 != 0 {
		goto b
	}
c:
	e = 0
d:
	return e
a:
	if l2 == 0 {
		e = 1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	return 1
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = g & 255
	if uint32(c) <= 14 {
		goto f
	}
	b = 0
g:
	if b != 0 {
		d = b
		goto a
	}
	goto c
e:
	d = 0
	goto a
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0+c<<2)+840))
	b = h
	goto g
}
func Fn13639(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, b, g, h, i, j, e, k, c int32
	d = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = Fn13424(m, l1, b+12, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		c = d
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = Fn13640(m, l0, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e == 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+740)) = e
	c = 1
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn13693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, b, e, f, g int32
	if 16385 <= uint32(l3) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 1
	f = Fn13694(m, l0, l1, l2, l3, l4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
b:
	Fn14959(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8988833, 617, 8539588)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn13931(m, l0, 80, 786691, b, b)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return -1
	}
a:
	return 0
}
func Fn13795(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if c != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+2120))
	Fn15841(m, d, 8977024, 1411)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+2120)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+2128))
	if b != 0 {
		goto c
	}
d:
	Fn16460(m, b, 9022)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2128)) = 0
	return 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+2096)) = -1
	return 1
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9199
	goto d
}
func Fn13895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != 0 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2008)))
	if g&1 == 0 {
		goto c
	}
d:
	return 1
b:
	Fn14959(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1252, 8528680)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn13931(m, l0, 50, 110, b, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return 0
	}
a:
	return 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = h | 512
	goto d
}
func Fn13927(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+124)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+2720))
	if c == b {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+2728))
	m.T0[d].(func(*base.Module, int32, int32))(m, e, 1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	return
b:
	return
}
func Fn13947(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	switch c - 3 {
	case 0, 4:
		goto b
	default:
	}
	Fn14959(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn14960(m, 8975438, 4533, 8995126)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn13931(m, l0, 80, 786689, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 7
	return 1
a:
	return 0
}
func Fn13973(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, i, b, c, d, e, f int32
	if l1 != l2 {
		goto a
	}
	f = 0
b:
	return f
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(g)+116))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+40)))
	if i&8 == 0 {
		goto c
	}
	if l1 == 256 {
		goto d
	}
	c = l1
e:
	if l2 == 256 {
		goto f
	}
	d = l2
g:
	if d < c {
		goto h
	}
	e = 1
i:
	f = e
	goto b
c:
	if l1 < l2 {
		goto j
	}
	b = 1
k:
	return b
j:
	b = -1
	goto k
d:
	c = 65280
	goto e
f:
	d = 65280
	goto g
h:
	e = -1
	goto i
}
func Fn14084(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e int32
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&16 == 0 {
		goto b
	}
c:
	if b&128 != 0 {
		goto a
	}
	Fn15841(m, l0, 8987468, 369)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto d
	}
a:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15841(m, c, 8987468, 367)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		goto c
	}
d:
	return
}
func Fn14105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
	if l0 != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(l4)+4))
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
	} else {
	}
	if l1 != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l4)+8))
		e = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(l1))) = e
		f = *(*int32)(unsafe.Add(a, uint32(l4)+8))
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = g
	} else {
	}
	if l3 != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l4)+4))
		*(*int32)(unsafe.Add(a, uint32(l3))) = h
	} else {
	}
	return 1
}
func Fn14108(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, d, f, e, g, b int32
	a = 0
	if l1 < a {
		b = a
	} else {
		if l0 == 0 {
			b = a
		} else {
			d = int32(uint32(l1) >> 3)
			f = *(*int32)(unsafe.Add(c, uint32(l0)))
			if f <= d {
				b = a
			} else {
				e = *(*int32)(unsafe.Add(c, uint32(l0)+8))
				if e == 0 {
					b = a
				} else {
					g = int32(*(*uint8)(unsafe.Add(c, uint32(e+d))))
					b = base.B2i32(g&int32(base.Ui32(int32(128))>>(uint(l1&7)%32)) != 0)
				}
			}
		}
	}
	return b
}
func Fn14175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e int32
	if l0 != 0 {
		goto b
	}
c:
	if l1 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if b == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if l2 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
a:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	return
}
func Fn14180(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, c, j, k, l, b, n, d int32
	if l0 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = Fn16077(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn16069(m, f)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = Fn15505(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	d = c
d:
	return d
b:
	return 23438188
a:
	return 0
c:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8977966, 168, 8884981)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 13, 229, b, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = b
	goto d
}
func Fn14259(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, d, c, e, f int32
	a = Fn15839(m, 56, 8982453, 39)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a != 0 {
		goto c
	}
b:
	Fn15841(m, a, 8982453, 43)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(a))) = l0
	return a
a:
	return 0
c:
	c = Fn15852(m, l1, 8982453, 42)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c
	if c != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn14288(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, c int32
	_ = f
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d != 0 {
		goto c
	}
d:
	return 1
b:
	return 0
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b == 0 {
		goto a
	}
	f = Fn27885(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto e
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto d
e:
	return 0
}
func Fn14307(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h int32
	_ = f
	if l0 == 0 {
		return 0
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if e != 0 {
			b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
			if 0 <= b {
				f = Fn12021(m, b)
				a = m.M
			} else {
			}
		} else {
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	} else {
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn15841(m, g, 8981501, 101)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	return 1
}
func Fn14544(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, c, g, h, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch e {
	case 0:
		b = l0
		c = 24
		goto a
	case 1:
		goto b
	default:
		d = 0
	case 5:
		goto c
	}
d:
	return d
a:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g+c)))
	d = h
	goto d
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = f
	c = 36
	goto a
b:
	b = l0
	c = 20
	goto a
}
func Fn14546(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 != 0 {
		goto c
	}
d:
	return 1
b:
	Fn14959(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn14960(m, 8974657, 477, 8536788)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 46, 124, b, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return 0
	}
a:
	return 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	goto d
}
func Fn14599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, c, b, e, f, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if c == 0 {
		return -1
	}
	b = m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, 16384, l2, l3)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if 0 < b {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + l3
		g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g + b
	} else {
	}
	return b
}
func Fn14600(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var b, g, a, e, f, h, i, c int32
	b = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	if l0 == b {
		c = b
		goto a
	}
	if l1 == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(d, uint32(a)+4)) = l1
	e = 0
	*(*int32)(unsafe.Add(d, uint32(a)+8)) = e
	f = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if f == e {
		c = b
		goto a
	}
	h = Fn15738(m, f, a+4)
	d = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	c = h
a:
	m.G0 = a + 16
	return c
b:
	return 0
}
func Fn14627(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h int32
	d = *(*int32)(unsafe.Add(a, _consts[126]))
	b = m.T0[d].(func(*base.Module, int32) int32)(m, 25508156)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	return b
a:
	return 0
b:
	Fn14959(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn14960(m, 8987224, 191, 8419157)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 14, 524302, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return b
}
func Fn14640(m *base.Module) {
	a := m.M
	var b, e, f, g, c, h, d int32
	b = Fn16035(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = b
	if b != 0 {
		goto b
	}
	Fn14959(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn14960(m, 8985552, 68, 8722800)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 14, 524303, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
c:
	*(*int32)(unsafe.Add(a, _consts[128])) = d
	return
a:
	return
b:
	d = 1
	goto c
}
func Fn14654(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15841(m, b, 8976488, 39)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn15841(m, d, 8976488, 40)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn15841(m, f, 8976488, 41)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15841(m, h, 8976488, 42)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15841(m, l0, 8976488, 43)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto c
	}
a:
	return
}
func Fn14696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j int32
	if l1 == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = Fn14344(m, l1, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		return 0
	}
c:
	if l2 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	f = Fn14344(m, l2, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto b
	}
	return 0
a:
	return 0
b:
	if l3 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	i = Fn14344(m, l3, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		return 0
	}
d:
	return 1
}
func Fn14716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, o, x, d, y, z, A, B, C, e, p, D, q, f, E, b int32
	var r, c, g, h, s, t, F, G, i, j, k, u, H, I, l, J int32
	var K, v, w int32
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn14317(m, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = Fn14319(m, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d == 0 {
		e = n
		goto b
	}
	z = Fn14690(m, d, l3, o, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		e = n
		goto b
	}
	B = Fn14689(m, l1, l2, d, o, l4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = base.B2i32(B != 0)
b:
	if l4 != 0 {
		goto f
	}
c:
	return e
a:
	return 0
f:
	p = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if p != 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	q = D - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = q
	f = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	E = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	b = *(*int32)(unsafe.Add(a, uint32(E+q<<2)))
	if uint32(f) <= uint32(b) {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	c = f - b
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = r - c
	g = 1
	h = (r - g) & 15
	if c&g == 0 {
		i = c
		j = h
		goto e
	}
	s = 1
	t = c - s
	if h != 0 {
		i = t
		j = h - s
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = G
	i = t
	j = 15
e:
	if f == b+g {
		goto d
	}
	k = j
	u = i
h:
	if k == 0 {
		goto i
	}
	l = k - 1
j:
	if l != 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = K
	v = 15
l:
	w = u - 2
	if w != 0 {
		k = v
		u = w
		goto h
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = b
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = p - 1
	goto c
i:
	H = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = I
	l = 15
	goto j
k:
	v = l - 1
	goto l
}
func Fn14761(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, b, h, i, j int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		f = *(*int32)(unsafe.Add(a, uint32(e)))
		g = *(*int32)(unsafe.Add(a, uint32(f)+168))
		b = m.T0[g].(func(*base.Module, int32) int32)(m, l0)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return 0
		}
		if b == 1 {
			i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
			*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i + 1
		} else {
		}
		j = m.G0
		m.G0 = j + 32
		return b
	}
}
func Fn14787(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, g, h int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	if l0 != 0 {
		goto b
	}
c:
	h = m.G0
	m.G0 = h + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if b != 0 {
		goto d
	}
e:
	Fn15841(m, l0, 8987316, 780)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto f
	}
	goto c
d:
	m.T0[b].(func(*base.Module, int32))(m, l0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto e
	}
f:
	return
}
func Fn14799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if b == 0 {
		goto b
	}
	h = m.T0[b].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return h
b:
	Fn14959(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn14960(m, 8987316, 589, 8774741)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 16, 786689, c, c)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return 0
	}
a:
	return 0
}
func Fn14800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if b == 0 {
		goto b
	}
	h = m.T0[b].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return h
b:
	Fn14959(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn14960(m, 8987316, 599, 8774760)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 16, 786689, c, c)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return 0
	}
a:
	return 0
}
func Fn14815(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, g, h, i, j, k, d, b int32
	c = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f != 407 {
		b = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if j == 0 {
		b = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if k != 0 {
		goto c
	}
	d = 683
d:
	b = d
a:
	return b
b:
	return 682
c:
	d = 0
	goto d
}
func Fn14858(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, b int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	f = Fn14344(m, d, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		b = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	j = Fn14344(m, h, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		b = c
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	o = Fn14344(m, l, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		b = c
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = q
	b = 1
b:
	return b
a:
	return 0
}
func Fn14882(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn15841(m, d, 8983848, 79)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn15841(m, f, 8983848, 80)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	return 1
b:
	return 0
a:
	return 0
}
func Fn14886(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = g
	c = Fn14281(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	b = Fn15838(m, 8, 8978884, 25)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	return b
a:
	return 0
b:
	return 0
c:
	Fn15841(m, 0, 8978884, 28)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn14230(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
}
func Fn14887(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = g
	c = Fn14289(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	b = Fn15838(m, 8, 8978884, 25)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	return b
a:
	return 0
b:
	return 0
c:
	Fn15841(m, 0, 8978884, 28)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn14230(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
}
func Fn14928(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j int32
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b - c
	if c < b {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15841(m, d, 8982417, 70)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn16256(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15975(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15841(m, l0, 8982417, 74)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn14939(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b != 0 {
		goto d
	}
e:
	Fn16460(m, b, 9746)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15841(m, d, 8972736, 210)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15841(m, f, 8972736, 211)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15841(m, l0, 8972736, 212)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9741
	goto e
a:
	return
}
func Fn14945(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, h, b, i, j, k, c, l int32
	_ = j
	d = Fn14942(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[129]))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 1 {
		goto d
	}
e:
	return
a:
	return
c:
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto f
	}
b:
	goto e
f:
	b = l0
g:
	i = *(*int32)(unsafe.Add(a, _consts[130]))
	j = Fn15736(m, i, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = b + 8
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l != 0 {
		b = c
		goto g
	}
	goto b
	goto b
}
func Fn14983(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b - c
	if c < b {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15841(m, d, 8978202, 454)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15975(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15841(m, l0, 8978202, 457)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn14999(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, f, g, h, e, d int32
	b = 0
	if l0 == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c == 0 {
		d = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn15059(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	Fn15843(m, c, 8512, 8986296, 102)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	d = 1
a:
	return d
b:
	return 0
}
func Fn15002(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, a, c, g, h, i, j, k, d, e int32
	f = m.G0
	a = f - 16
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	g = Fn15113(m, c)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g <= l2 {
		goto b
	}
	e = 0
c:
	m.G0 = a + 16
	return e
a:
	return 0
b:
	i = Fn15025(m, c, l1, a+12)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if i <= 0 {
		goto d
	}
	d = k
e:
	e = d
	goto c
d:
	d = -1
	goto e
}
func Fn15012(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e, f, g, h, i int32
	if l0 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b - c
	if c < b {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15841(m, e, 8975110, 1011)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn15975(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn15841(m, l0, 8975110, 1014)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn15035(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, h, i, d, e, j, f, k, l, n, c, o int32
	b = 0
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < b {
		goto b
	}
	if l0 == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if i == 0 {
		c = b
		goto a
	}
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == d {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+108))
	f = j
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, d, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = l
a:
	o = m.G0
	m.G0 = o + 32
	return c
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = 0
	goto d
e:
	return 0
}
func Fn15037(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, h, i, d, e, j, f, k, l, n, c, o int32
	b = 0
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < b {
		goto b
	}
	if l0 == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if i == 0 {
		c = b
		goto a
	}
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == d {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+108))
	f = j
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, d, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = l
a:
	o = m.G0
	m.G0 = o + 32
	return c
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = 0
	goto d
e:
	return 0
}
func Fn15054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, f, r, G, ah, b, c, g, H, ai, s, h, I, aj, e, i int32
	var t, u, l, J, n, K, ak, v, L, al, w, N, O, am, x, P int32
	var an, y, z, Q, ao, R, ap, aq, S, A, d, j, T, U, V, ar int32
	var B, W, as, C, X, Y, at, o, Z, au, p, aa, ab, ac, ad, ae int32
	var af, ag, D, av, aw, ax, k, q, E int32
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == F {
		E = 1
		goto c
	}
	r = l0 + 4
	G = 0
	if l0 != 0 {
		goto h
	}
i:
	b = 23375472
j:
	if f <= 0 {
		goto k
	}
	c = f
	g = r
l:
	H = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if H < 0 {
		goto d
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(H+b))))
	if ai != 224 {
		goto d
	}
	s = 1
	if s < c {
		c = c - s
		g = g + s
		goto l
	}
	q = 0
e:
	if q < 0 {
		E = -1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	E = 1
c:
	return E
h:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ah&2 != 0 {
		b = 23375344
		goto j
	}
	goto i
a:
	q = k
	goto e
b:
	t = -1
	if e&3 != 0 {
		k = t
		goto a
	}
	if e == 0 {
		goto m
	}
	if 5 <= e {
		goto n
	}
	d = l1
	j = i
	T = 3
o:
	U = 255
	V = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if 0 <= V {
		goto p
	}
	B = U
q:
	W = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	if 0 <= W {
		goto r
	}
	C = U
s:
	X = 255
	Y = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	if 0 <= Y {
		goto t
	}
	o = X
u:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	if 0 <= Z {
		goto v
	}
	p = X
w:
	if base.I32_extend8_s(B|C|o|p) < 0 {
		k = t
		goto a
	}
	aa = 255
	ab = C&aa<<12 | B&aa<<18
	ac = o << 6 & 16320
	ad = 255
	ae = 61
	af = base.B2i32(p&ad == ae) + base.B2i32(o&ad == ae)
	ag = ab | ac
	D = int32(uint32(ab) >> 16)
	switch af - 1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(D)
	aw = p | ac
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(aw)
	ax = int32(uint32(ag) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(ax)
f:
	k = T - af
	goto a
k:
	e = f
	i = r
	goto b
d:
	if uint32(c) < 4 {
		goto z
	}
	h = 0
A:
	I = int32(*(*int8)(unsafe.Add(a, uint32(r+f-1+h))))
	if I < 0 {
		goto g
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(I+b))))
	if aj&236 != 224 {
		goto g
	}
	if 4 < c+h {
		h = h - 1
		goto A
	}
	k = -1
	goto a
z:
	e = c
	i = g
	goto b
B:
	e = c + h
	i = g
	goto b
g:
	goto B
m:
	q = 0
	goto e
n:
	u = G
	l = G
C:
	J = 255
	n = i + u
	K = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if 0 <= K {
		goto D
	}
	v = J
E:
	L = int32(*(*int8)(unsafe.Add(a, uint32(n+1))))
	if 0 <= L {
		goto F
	}
	w = J
G:
	N = 255
	O = int32(*(*int8)(unsafe.Add(a, uint32(n+2))))
	if 0 <= O {
		goto H
	}
	x = N
I:
	P = int32(*(*int8)(unsafe.Add(a, uint32(n+3))))
	if 0 <= P {
		goto J
	}
	y = N
K:
	if base.I32_extend8_s(v|w|x|y) < 0 {
		k = t
		goto a
	}
	z = l1 + l
	Q = x << 6
	ao = y | Q
	*(*uint8)(unsafe.Add(a, uint32(z+2))) = uint8(ao)
	R = w << 12
	ap = int32(uint32(R|Q&16128) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(z+1))) = uint8(ap)
	aq = int32(uint32(R&983040|v<<18) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aq)
	S = l + 3
	A = u + 4
	if A < e-4 {
		u = A
		l = S
		goto C
	}
	d = l1 + S
	j = i + A
	T = l + 6
	goto o
D:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(K+b))))
	v = ak
	goto E
F:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(L+b))))
	w = al
	goto G
H:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b+O))))
	x = am
	goto I
J:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(P+b))))
	y = an
	goto K
p:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(V+b))))
	B = ar
	goto q
r:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(W+b))))
	C = as
	goto s
t:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b+Y))))
	o = at
	goto u
v:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(Z+b))))
	p = au
	goto w
x:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(D)
	av = int32(uint32(ag) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(av)
	goto f
y:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(D)
	goto f
}
func Fn15057(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e, f, g, h, i int32
	if l0 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b - c
	if c < b {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15841(m, e, 8986275, 1569)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn15975(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn15841(m, l0, 8986275, 1572)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn15076(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, c, i, d, e, j, k, l int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if f&2 != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if c == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d = i
d:
	e = Fn15107(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e <= 0 {
		goto e
	}
	k = Fn16289(m, d, l1, e, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return base.B2i32(0 < k)
b:
	g = Fn15074(m, l0, 6, 0, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	d = 0
	goto d
e:
	return 0
}
func Fn15080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.M
	var c, e, a, f, g, d, h int32
	c = 0
	e = m.G0
	a = e - 48
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	f = Fn15081(m, a+8, c, l1, l2, l3, l4, l5, l6)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)+28))
	if d != 0 {
		goto c
	}
b:
	m.G0 = a + 48
	return f
a:
	return 0
c:
	Fn16227(m, d)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15101(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, c, d, i, j, k, e, l, n int32
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if b != 0 {
		goto c
	}
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = Fn16069(m, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = j
e:
	l = Fn15087(m, c, c, e, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return l
b:
	return 0
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = Fn15087(m, b, f, 0, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
d:
	e = d
	goto e
}
func Fn15135(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j int32
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b - c
	if c < b {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15841(m, d, 8982381, 71)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn16256(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15975(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15841(m, l0, 8982381, 75)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn15144(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j int32
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b - c
	if c < b {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15841(m, d, 8982381, 71)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn16256(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15975(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15841(m, l0, 8982381, 75)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn15152(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, j, k, e, l, n int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		if b == 0 {
			c = 0
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(b)))
			c = h
		}
		if b == 0 {
			d = 0
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(b)+4))
			d = i
		}
		j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		k = *(*int32)(unsafe.Add(a, uint32(c)+56))
		e = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, d, j, l0)
		a = m.M
		l = m.ExcPending
		if l != 0 {
			return 0
		}
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = e
		n = m.G0
		m.G0 = n + 32
		return base.B2i32(e != 0)
	}
}
func Fn15199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, f, g, h, bf, ae, bg, i, d, af, ag, ah, j, ai, aj, k int32
	var l, ak, al, n, o, am, p, q, an, r, s, ao, ap, aq, ar, as int32
	var at, au, av, bh, t, aw, ax, u, ay, v, w, az, x, y, aA, z int32
	var A, aB, aC, B, aD, bi, C, aE, D, E, aF, aG, aH, bj, aI, F int32
	var c, G, aJ, aK, bk, bl, aL, aM, aN, aO, aP, H, I, J, bm, aQ int32
	var bn, K, e, aR, aS, aT, L, aU, aV, N, O, aW, aX, P, Q, aY int32
	var R, S, aZ, T, U, a0, a1, a2, a3, a4, a5, a6, a7, bo, V, a8 int32
	var a9, W, ba, X, Y, bb, Z, aa, bc, ab, ac, bd, be, ad, bp int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto d
	}
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = g - 1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bf&4 != 0 {
		goto e
	}
	if g == 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(bh+h<<2)))
	aw = 0
	ax = 16
	u = int32(uint32(t) >> (uint(ax) % 32))
	if u != 0 {
		goto g
	}
	ay = aw
h:
	if u != 0 {
		goto i
	}
	v = t
j:
	w = int32(uint32(v) >> 8)
	if w != 0 {
		goto k
	}
	az = 0
l:
	if w != 0 {
		goto m
	}
	x = v
n:
	y = int32(uint32(x) >> 4)
	if y != 0 {
		goto o
	}
	aA = 0
p:
	if y != 0 {
		goto q
	}
	z = x
r:
	A = int32(uint32(z) >> 2)
	if A != 0 {
		goto s
	}
	aB = 0
t:
	if A != 0 {
		goto u
	}
	aC = z
v:
	B = h<<5 | base.B2i32(t != aw) | ay | az | aA | aB + base.B2i32(1 < uint32(aC))
b:
	aD = B & 7
	if l1 != 0 {
		goto w
	}
x:
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = I - 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bm&4 != 0 {
		goto y
	}
	if I == 0 {
		goto z
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(bo+J<<2)))
	a8 = 0
	a9 = 16
	W = int32(uint32(V) >> (uint(a9) % 32))
	if W != 0 {
		goto A
	}
	ba = a8
B:
	if W != 0 {
		goto C
	}
	X = V
D:
	Y = int32(uint32(X) >> 8)
	if Y != 0 {
		goto E
	}
	bb = 0
F:
	if Y != 0 {
		goto G
	}
	Z = X
H:
	aa = int32(uint32(Z) >> 4)
	if aa != 0 {
		goto I
	}
	bc = 0
J:
	if aa != 0 {
		goto K
	}
	ab = Z
L:
	ac = int32(uint32(ab) >> 2)
	if ac != 0 {
		goto M
	}
	bd = 0
N:
	if ac != 0 {
		goto O
	}
	be = ab
P:
	ad = J<<5 | base.B2i32(V != a8) | ba | bb | bc | bd + base.B2i32(1 < uint32(be))
c:
	bp = base.I32_div_s(ad+7, int32(8))
	return bp + base.B2i32(aD == 0)
d:
	return -1
e:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < ae {
		goto Q
	}
	au = f
R:
	if g != 0 {
		goto S
	}
	av = 0
T:
	B = av
	goto b
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	i = bg
	d = h
	af = f
	ag = ae
	ah = f
U:
	if d != 0 {
		goto V
	}
	j = -1
W:
	ai = 0
	aj = 16
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	l = int32(uint32(k) >> (uint(aj) % 32))
	if l != 0 {
		goto X
	}
	ak = ai
Y:
	al = 0
	if l != 0 {
		goto Z
	}
	n = k
aa:
	o = int32(uint32(n) >> 8)
	if o != 0 {
		goto ab
	}
	am = al
ac:
	if o != 0 {
		goto ad
	}
	p = n
ae:
	q = int32(uint32(p) >> 4)
	if q != 0 {
		goto af
	}
	an = 0
ag:
	if q != 0 {
		goto ah
	}
	r = p
ai:
	s = int32(uint32(r) >> 2)
	if s != 0 {
		goto aj
	}
	ao = 0
ak:
	if s != 0 {
		goto al
	}
	ap = r
am:
	if d != 0 {
		goto an
	}
	aq = ak | base.B2i32(k != al) | am | an | ao + base.B2i32(1 < uint32(ap))
ao:
	ar = (j^-1)&32 + af + aq
	as = 1
	at = ag - as
	if at != 0 {
		i = i + 4
		d = d - as
		af = ar
		ag = at
		ah = j
		goto U
	}
	au = ar
	goto R
V:
	j = ah
	goto W
X:
	ak = aj
	goto Y
Z:
	n = l
	goto aa
ab:
	am = 8
	goto ac
ad:
	p = o
	goto ae
af:
	an = 4
	goto ag
ah:
	r = q
	goto ai
aj:
	ao = 2
	goto ak
al:
	ap = s
	goto am
an:
	aq = ai
	goto ao
S:
	av = au
	goto T
f:
	B = 0
	goto b
g:
	ay = ax
	goto h
i:
	v = u
	goto j
k:
	az = 8
	goto l
m:
	x = w
	goto n
o:
	aA = 4
	goto p
q:
	z = y
	goto r
s:
	aB = 2
	goto t
u:
	aC = A
	goto v
w:
	if aD != 0 {
		goto ap
	}
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bi)
	C = l1 + 1
aq:
	aE = 0
	D = Fn14336(m, b)
	a = m.M
	E = base.I32_div_s(D+7, int32(8))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aF == aE {
		goto ar
	}
	if uint32(D+14) < 15 {
		goto a
	}
	aG = 1
	aH = 0
	bj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = 2
	F = aH - bj<<(uint(aI)%32)
	c = aH
	G = E
	aJ = aE
as:
	aK = 31
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+c&-4)))
	aL = 255
	aM = F >> (uint(aK) % 32) & int32(uint32(bl)>>(uint(c<<3)%32)) & aL
	aN = aM + aJ
	*(*uint8)(unsafe.Add(a, uint32(G+(C-aG)))) = uint8(aN)
	aO = 1
	aP = G - aO
	if aP != 0 {
		F = F + aO
		c = int32(uint32(c+(aG-aF<<(uint(aI)%32)))>>(uint(aK)%32)) + c
		G = aP
		aJ = base.B2i32(uint32(aN&aL) < uint32(aM))
		goto as
	}
a:
	goto x
ap:
	C = l1
	goto aq
ar:
	if uint32(D+14) < 15 {
		goto a
	}
	if E == 0 {
		goto a
	}
	base.MemoryFill(m, C, int32(0), E)
	goto a
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < aQ {
		goto at
	}
	a6 = H
au:
	if I != 0 {
		goto av
	}
	a7 = 0
aw:
	ad = a7
	goto c
at:
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	K = bn
	e = J
	aR = H
	aS = aQ
	aT = H
ax:
	if e != 0 {
		goto ay
	}
	L = -1
az:
	aU = 0
	aV = 16
	N = *(*int32)(unsafe.Add(a, uint32(K)))
	O = int32(uint32(N) >> (uint(aV) % 32))
	if O != 0 {
		goto aA
	}
	aW = aU
aB:
	aX = 0
	if O != 0 {
		goto aC
	}
	P = N
aD:
	Q = int32(uint32(P) >> 8)
	if Q != 0 {
		goto aE
	}
	aY = aX
aF:
	if Q != 0 {
		goto aG
	}
	R = P
aH:
	S = int32(uint32(R) >> 4)
	if S != 0 {
		goto aI
	}
	aZ = 0
aJ:
	if S != 0 {
		goto aK
	}
	T = R
aL:
	U = int32(uint32(T) >> 2)
	if U != 0 {
		goto aM
	}
	a0 = 0
aN:
	if U != 0 {
		goto aO
	}
	a1 = T
aP:
	if e != 0 {
		goto aQ
	}
	a2 = aW | base.B2i32(N != aX) | aY | aZ | a0 + base.B2i32(1 < uint32(a1))
aR:
	a3 = (L^-1)&32 + aR + a2
	a4 = 1
	a5 = aS - a4
	if a5 != 0 {
		K = K + 4
		e = e - a4
		aR = a3
		aS = a5
		aT = L
		goto ax
	}
	a6 = a3
	goto au
ay:
	L = aT
	goto az
aA:
	aW = aV
	goto aB
aC:
	P = O
	goto aD
aE:
	aY = 8
	goto aF
aG:
	R = Q
	goto aH
aI:
	aZ = 4
	goto aJ
aK:
	T = S
	goto aL
aM:
	a0 = 2
	goto aN
aO:
	a1 = U
	goto aP
aQ:
	a2 = aU
	goto aR
av:
	a7 = a6
	goto aw
z:
	ad = 0
	goto c
A:
	ba = a9
	goto B
C:
	X = W
	goto D
E:
	bb = 8
	goto F
G:
	Z = Y
	goto H
I:
	bc = 4
	goto J
K:
	ab = aa
	goto L
M:
	bd = 2
	goto N
O:
	be = ac
	goto P
}
func Fn15226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, b, h, i, j, k, l int32
	_ = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 23381612 {
		goto b
	}
	f = Fn15203(m, 0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
c:
	if b == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = Fn15603(m, l0, j, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 1
b:
	d = Fn15205(m, 0, l1, l2)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		b = d
		goto c
	}
a:
	return 0
d:
	return 0
}
func Fn15240(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, g, b, h, e, i, j, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == 0 {
		goto b
	}
	d = Fn15213(m, c, 135)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	b = d
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = Fn15603(m, l0, h, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e != 0 {
		f = e
		goto e
	}
	Fn15176(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	f = 0
e:
	return f
b:
	b = 0
	goto d
a:
	return 0
}
func Fn15245(m *base.Module, l0 int32) int32 {
	b := m.M
	var h, a, c, d, i, e, f, g int32
	h = m.G0
	a = h - 16
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c != 0 {
		goto a
	}
	g = -1
b:
	m.G0 = a + 16
	return g
a:
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn14739(m, a+8, 0)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	e = 0
	if e < d {
		goto d
	}
	f = e
e:
	g = f
	goto b
c:
	return 0
d:
	f = d
	goto e
}
func Fn15283(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, h, d, e, i, j, k, f, l, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		d = c
		goto a
	}
	b = Fn15254(m, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	if b != 0 {
		d = b
		goto a
	}
	return 0
a:
	e = 8
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = Fn15699(m, d+e, i+e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(f)+104))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = l + g
	return g
b:
	return 0
c:
	return 0
}
func Fn15289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, i, j int32
	_ = i
	b = Fn15261(m, 0, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h + 1
	i = Fn15603(m, l0, 116, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 1
	}
a:
	return 0
b:
	Fn14959(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn14960(m, 8982220, 361, 8864790)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 10, 524298, c, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
}
func Fn15392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, i, d, e, f, j, k, g, l, n, o, p, q, h int32
	_ = p
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if b != 0 {
		goto b
	}
	e = 0
c:
	f = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	g = Fn15378(m, f, l1, l2, k, 1, e, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	h = 0
e:
	return h
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d = i
g:
	e = d
	goto c
f:
	d = 0
	goto g
a:
	return 0
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = Fn15603(m, l0, o, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 1
	goto e
}
func Fn15393(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, i, e, f, b, j, k, g, l, n, o, p, q, h int32
	_ = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c != 0 {
		goto b
	}
	f = 0
c:
	b = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	g = Fn15378(m, b, l1, l2, k, b, f, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	h = 0
e:
	return h
b:
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if d == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+40))
	e = i
g:
	f = e
	goto c
f:
	e = 0
	goto g
a:
	return 0
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = Fn15603(m, l0, o, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 1
	goto e
}
func Fn15399(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, g, b, h, e, i, j, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == 0 {
		goto b
	}
	d = Fn15377(m, c, 135)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	b = d
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = Fn15603(m, l0, h, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e != 0 {
		f = e
		goto e
	}
	Fn15372(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	f = 0
e:
	return f
b:
	b = 0
	goto d
a:
	return 0
}
func Fn15414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, c, d, e int32
	if l4 == 0 {
		return
	}
	if l0 != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(l4)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
	} else {
	}
	if l1 != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l4)+4))
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
	} else {
	}
	if l2 != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l4)+8))
		*(*int32)(unsafe.Add(a, uint32(l2))) = d
	} else {
	}
	if l3 != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l4)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = e
	} else {
	}
	return
}
func Fn15422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h, i int32
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if d == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if b == 0 {
		goto d
	}
	h = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return h
b:
	return 0
c:
	return -1
d:
	Fn14959(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn14960(m, 8977335, 65, 8581689)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 6, 197, c, c)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return 0
	}
a:
	return 0
}
func Fn15423(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h, i int32
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if d == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if b == 0 {
		goto d
	}
	h = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return h
b:
	return 0
c:
	return -1
d:
	Fn14959(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn14960(m, 8977335, 70, 8581682)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 6, 198, c, c)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return 0
	}
a:
	return 0
}
func Fn15424(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b - c
	if c < b {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15841(m, d, 8985245, 170)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15975(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15841(m, l0, 8985245, 173)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn15431(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k int32
	b = m.G0
	m.G0 = b - 32
	c = m.G0
	if c < 0 {
		goto b
	}
	if l0 != 0 {
		goto c
	}
d:
	k = m.G0
	m.G0 = k + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.T0[f].(func(*base.Module, int32))(m, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15436(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15841(m, l0, 8987247, 53)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto d
	}
a:
	return
}
func Fn15436(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b - c
	if c < b {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15841(m, d, 8982475, 40)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15975(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15841(m, l0, 8982475, 43)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn15441(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b - c
	if c < b {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15841(m, d, 8980224, 443)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15975(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15841(m, l0, 8980224, 446)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn15461(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b - c
	if c < b {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15841(m, d, 8982324, 312)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15975(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15841(m, l0, 8982324, 315)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn15487(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k int32
	b = m.G0
	m.G0 = b - 32
	c = m.G0
	if c < 0 {
		goto b
	}
	if l0 != 0 {
		goto c
	}
d:
	k = m.G0
	m.G0 = k + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.T0[f].(func(*base.Module, int32))(m, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15498(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15841(m, l0, 8987335, 47)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto d
	}
a:
	return
}
func Fn15498(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b - c
	if c < b {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15841(m, d, 8982523, 39)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15975(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15841(m, l0, 8982523, 42)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn15527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, d, f, g, h, b int32
	c = Fn15523(m, l0, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if c <= 0 {
		b = c
	} else {
		d = 0
		switch l0 - 2 {
		case 0, 3:
			f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
			if f != 1 {
				b = d
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l2)+24))
				h = *(*int32)(unsafe.Add(a, uint32(l2)+28))
				*(*int32)(unsafe.Add(a, uint32(g))) = h
				b = 1
			}
		default:
			b = d
		}
	}
	return b
}
func Fn15665(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k int32
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b - c
	if c < b {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15677(m, d, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15679(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn16043(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15841(m, l0, 8986799, 225)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn15666(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b - c
	if c < b {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15841(m, d, 8984631, 464)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15975(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15841(m, l0, 8984631, 467)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn15679(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b - c
	if c < b {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15841(m, d, 8982297, 169)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15975(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15841(m, l0, 8982297, 172)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn15689(m *base.Module, l0 int32) {
	a := m.M
	var b int64
	var c int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 3
	c = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	return
}
func Fn15716(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	_, _, _ = c, f, i
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn15013(m, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = Fn15013(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = Fn15013(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15016(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15016(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15016(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15841(m, l0, 8986610, 199)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto c
	}
a:
	return
}
func Fn15743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a int64
	var b, e, f, c, g, h, i, d int32
	a = base.I64_extend_i32_u(l0) * base.I64_extend_i32_u(l1)
	if int64(uint64(a)>>32) != 0 {
		goto b
	}
	h = Fn15838(m, base.I32_wrap_i64(a), l2, l3)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = h
c:
	return d
b:
	if l2 == 0 {
		goto d
	}
e:
	Fn14959(m)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn14960(m, l2, l3, 0)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 15, 127, c, c)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
d:
	b = 0
	if l3 == b {
		d = b
		goto c
	}
	goto e
a:
	return 0
}
func Fn15759(m *base.Module) int32 {
	a := m.M
	var c, f, g, h, i, j, k, d, e, b int32
	c = 0
	f = Fn16044(m, 25696244, 10066)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		b = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[131]))
	if h == 0 {
		b = c
		goto b
	}
	i = Fn16044(m, 25696252, 10067)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[132]))
	if k != 0 {
		goto c
	}
	d = 0
d:
	if i != 0 {
		goto e
	}
	e = 0
f:
	b = e
b:
	return b
a:
	return 0
c:
	d = 25696076
	goto d
e:
	e = d
	goto f
}
func Fn15793(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, l, g, h, d, n, o, p, b, e, q, r, s, i, j int32
	var f int32
	c = 0
	if l0 == c {
		f = c
	} else {
		if l1 <= 0 {
			f = c
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			l = *(*int32)(unsafe.Add(a, uint32(k)))
			if base.B2i32(l == 1) == 0 {
				f = c
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				h = l1 - 1
				d = 0
				if g == d {
					b = d
				} else {
					if h < 0 {
						b = d
					} else {
						n = *(*int32)(unsafe.Add(a, uint32(g)))
						if n <= h {
							b = d
						} else {
							o = *(*int32)(unsafe.Add(a, uint32(g)+4))
							p = *(*int32)(unsafe.Add(a, uint32(o+h<<2)))
							b = p
						}
					}
				}
				if b != 0 {
					e = 0
					if b == e {
						i = e
					} else {
						q = *(*int32)(unsafe.Add(a, uint32(b)))
						if q <= e {
							i = e
						} else {
							r = *(*int32)(unsafe.Add(a, uint32(b)+4))
							s = *(*int32)(unsafe.Add(a, uint32(r+0)))
							i = s
						}
					}
					j = i
				} else {
					j = 0
				}
				f = j
			}
		}
	}
	return f
}
func Fn15797(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, d, a, f, c, g, h, i int32
	_ = h
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(a))) = l1
	f = m.G0
	c = f - d
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = a
	g = *(*int32)(unsafe.Add(b, _consts[120]))
	h = Fn27967(m, g, 9312255, a)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = c + 16
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn15813(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, d int32
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == c {
		d = e
		goto a
	}
	if b == 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f == g {
		d = e
		goto a
	}
	if g < f {
		goto d
	}
	h = 1
e:
	d = h
a:
	return d
b:
	return 1
c:
	return -1
d:
	h = -1
	goto e
}
func Fn15841(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[133]))
	if b != 10109 {
		goto b
	}
	Fn27978(m, l0)
	a = m.M
c:
	f = m.G0
	m.G0 = f + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.T0[b].(func(*base.Module, int32, int32, int32))(m, l0, l1, l2)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto c
	}
	return
}
func Fn15850(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h int32
	if l0 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn27978(m, e)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn27978(m, f)
	a = m.M
	Fn27978(m, b)
	a = m.M
	g = Fn12021(m, d)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn27978(m, h)
	a = m.M
	switch g + 1 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
a:
	*(*int32)(unsafe.Add(a, _consts[122])) = 28
c:
	return
b:
	return
}
func Fn15864(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.M
	var a, c, d, b, e, f, h, j, i int32
	a = l0
	c = l1
a:
	d = int32(*(*int8)(unsafe.Add(g, uint32(a))))
	if uint32(d-65) < 26 {
		goto b
	}
	b = d
c:
	e = int32(*(*int8)(unsafe.Add(g, uint32(c))))
	if uint32(e-65) < 26 {
		goto d
	}
	f = e
e:
	if b != f {
		i = f
		goto f
	}
	h = 1
	j = int32(*(*uint8)(unsafe.Add(g, uint32(a))))
	if j != 0 {
		a = a + h
		c = c + h
		goto a
	}
	i = b
f:
	return b - i
b:
	b = d ^ 32
	goto c
d:
	f = e ^ 32
	goto e
}
func Fn15865(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.M
	var g, a, h, b, i, c, j, k, d, n, l, e int32
	g = 0
	if l2 == g {
		goto b
	}
	a = g
c:
	h = l0 + a
	b = int32(*(*int8)(unsafe.Add(f, uint32(h))))
	if uint32(b-65) < 26 {
		goto d
	}
	i = b
e:
	c = int32(*(*int8)(unsafe.Add(f, uint32(l1+a))))
	if uint32(c-65) < 26 {
		goto f
	}
	j = c
g:
	k = i - j
	if k != 0 {
		e = k
		goto a
	}
	d = 0
	n = int32(*(*uint8)(unsafe.Add(f, uint32(h))))
	if n == d {
		e = d
		goto a
	}
	l = a + 1
	if uint32(l) < uint32(l2) {
		a = l
		goto c
	}
	e = d
a:
	return e
b:
	return 0
d:
	i = b ^ 32
	goto e
f:
	j = c ^ 32
	goto g
}
func Fn15873(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, c, h, i, j, k, d int32
	b = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == b {
		goto b
	}
	c = e
c:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if h&1 != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = c + k
a:
	return d
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		d = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		d = b
		goto a
	}
	c = g
	goto c
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	return c + i - j
}
func Fn15876(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e int32
	if l1 == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = -4294967296
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	d = c & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(d)
	b = Fn15839(m, 20, 8976472, 110)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	return base.B2i32(b != 0)
}
func Fn15877(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, c, f int32
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	e = d & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	c = Fn15839(m, 20, 8976472, 110)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	return base.B2i32(c != 0)
}
func Fn15881(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, d int32
	c = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == c {
		d = c
		goto a
	}
	b = Fn15839(m, 20, 8976472, 380)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if b == 0 {
		d = c
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = 1
a:
	return d
b:
	return 0
}
func Fn15927(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h, i int32
	if l1 != 0 {
		goto b
	}
	b = 0
c:
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	g = Fn27955(m, l1)
	a = m.M
	h = Fn15928(m, l0, l1, g, 4)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return h
b:
	b = l0
	goto c
d:
	Fn14959(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn14960(m, 8977195, 1443, 8754789)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 15, 786690, c, c)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return 0
	}
a:
	return 0
}
func Fn16081(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, j, s, t, c, d, e, k, l, n, f, o int32
	var g, p int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(h)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = q * 24
	r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[134])))
	j = b - r
	if j != 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+16))
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[135])))
	c = 0
	if b == c {
		g = c
		goto a
	}
	d = s
	e = t
	k = b
d:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if l == n {
		goto e
	}
	g = l - n
a:
	p = g
f:
	return p
b:
	p = j
	goto f
c:
	return 0
e:
	f = 1
	o = k - f
	if o != 0 {
		d = d + f
		e = e + f
		k = o
		goto d
	}
	g = c
	goto a
}
func Fn16118(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, e, G, q, H, I, J, r, f, s, g, h, i, K, t int32
	var L, N, u, O, P, b, v, j, k, l, Q, w, R, S, x, T int32
	var U, c, y, z, A, V, B, n, W, C, D, E, F, d int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(o)+12))
	G = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = e - G
	if q != 0 {
		goto d
	}
	if e == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)+16))
	I = *(*int32)(unsafe.Add(a, uint32(p)+16))
	J = Fn27942(m, H, I, e)
	a = m.M
	r = J
f:
	f = r
g:
	if f != 0 {
		d = f
		goto a
	}
	s = 8
	g = l0 + s
	h = l1 + s
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	t = i - K
	if t != 0 {
		b = t
		goto b
	}
	if i != 0 {
		goto h
	}
i:
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = O - P
b:
	if b != 0 {
		d = b
		goto a
	}
	v = 24
	j = l0 + v
	k = l1 + v
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	w = l - Q
	if w != 0 {
		c = w
		goto c
	}
	if l != 0 {
		goto j
	}
k:
	T = *(*int32)(unsafe.Add(a, uint32(j)+4))
	U = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = T - U
c:
	if c != 0 {
		d = c
		goto a
	}
	y = 40
	z = l0 + y
	A = l1 + y
	V = *(*int32)(unsafe.Add(a, uint32(z)+4))
	B = 256
	n = V & B
	W = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if n != W&B {
		goto l
	}
	D = Fn14088(m, z, A)
	a = m.M
	if n != 0 {
		goto m
	}
	E = D
n:
	F = E
o:
	d = F
a:
	return d
d:
	r = q
	goto f
e:
	f = 0
	goto g
h:
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	u = Fn27942(m, L, N, i)
	a = m.M
	if u != 0 {
		b = u
		goto b
	}
	goto i
j:
	R = *(*int32)(unsafe.Add(a, uint32(j)+8))
	S = *(*int32)(unsafe.Add(a, uint32(k)+8))
	x = Fn27942(m, R, S, l)
	a = m.M
	if x != 0 {
		c = x
		goto c
	}
	goto k
l:
	if n != 0 {
		goto p
	}
	C = 1
q:
	F = C
	goto o
p:
	C = -1
	goto q
m:
	E = 0 - D
	goto n
}
func Fn16123(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, c, f, h, d, i, e, j, k, l, n, o int32
	b = Fn15147(m, l1, 134, 9076920, 8638432)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	if b == c {
		d = c
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		d = c
		goto b
	}
	h = Fn16461(m, f)
	a = m.M
	d = h
b:
	if d == 0 {
		goto c
	}
	l = Fn15127(m, b, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15139(m, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return l
	}
a:
	return 0
c:
	Fn15139(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	j = Fn16133(m, 10239, 9011543, l0, l1, e, e, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
}
func Fn16183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, c, h, i, d, e, f, j, k int32
	b = 0
	if l0 == b {
		d = b
		e = b
		goto a
	}
	g = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == g {
		d = b
		e = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	i = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = h
	e = i
a:
	f = Fn14111(m, l0, l1, l2, 23541256, d, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if f != 0 {
		goto d
	}
c:
	return f
b:
	return 0
d:
	Fn16214(m, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn16212(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b, h, i, j, k int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn16077(m, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	switch d - 22 {
	case 0, 2:
		goto b
	default:
	}
	Fn14959(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn14960(m, 8987398, 271, 8793501)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 33, 113, b, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = Fn16829(m, i+8, l1, 1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
a:
	return 0
}
func Fn16228(m *base.Module, l0 int64, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k int32
	_ = j
	if l1 != 0 {
		goto c
	}
d:
	if l2 != 0 {
		goto e
	}
b:
	return
c:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b != 0 {
		goto f
	}
g:
	Fn16460(m, b, 10288)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn15739(m, d, 10289)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn15734(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15841(m, l1, 8972464, 250)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10287
	goto g
a:
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = Fn16030(m, i, l0, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16234(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, f, c, d, e, g, h, b int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = Fn27948(m, i, j)
	a = m.M
	if f != 0 {
		b = f
	} else {
		c = 0
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		if d == c {
			b = c
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l1)))
			if e == 0 {
				b = c
			} else {
				if uint32(e) < uint32(d) {
					g = -1
				} else {
					g = 0
				}
				if uint32(d) < uint32(e) {
					h = 1
				} else {
					h = g
				}
				b = h
			}
		}
	}
	return b
}
func Fn16273(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b - c
	if c < b {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15841(m, d, 8985716, 73)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15975(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15841(m, l0, 8985716, 76)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn16335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, i, j, k, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = Fn16077(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 912 {
		goto b
	}
	j = Fn16317(m, l0, 0, l3, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if 0 < j {
		goto c
	}
	c = -1
d:
	return c
a:
	return 0
b:
	Fn14959(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn14960(m, 8982197, 639, 8404570)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 4, 155, b, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return -1
c:
	c = 2
	goto d
}
func Fn16343(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, g, b, h, e, i, j, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == 0 {
		goto b
	}
	d = Fn16360(m, c, 135)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	b = d
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = Fn15603(m, l0, h, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e != 0 {
		f = e
		goto e
	}
	Fn16378(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	f = 0
e:
	return f
b:
	b = 0
	goto d
a:
	return 0
}
func Fn16380(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, E, F, bO, aj, bP, G, j, ak, al, am, H, an, ao, I int32
	var J, ap, aq, K, L, ar, N, O, as, P, Q, at, au, av, aw, ax int32
	var ay, az, aA, bQ, R, aB, aC, S, aD, T, U, aE, V, W, aF, X int32
	var Y, aG, aH, b, bR, aI, bS, Z, aJ, aa, ab, aK, aL, bT, aM, bU int32
	var aN, bV, aO, bW, aP, bX, aQ, bY, aR, bZ, aS, b0, aT, b1, aU, b2 int32
	var aV, b3, aW, b4, aX, b5, aY, b6, aZ, b7, a0, b8, a1, b9, a2, ca int32
	var cb, a3, a4, ac, a5, cc, k, ad int32
	var a6, d, ae, a7, g, a8, h, a9, ba, l, bb, bc, n, bd, be, o int64
	var bf, bg, p, bh, bi, q, bj, bk, r, bl, bm, s, bn, bo, t, bp int64
	var bq, u, br, bs, v, bt, bu, w, bv, bw, x, bx, by, y, bz, bA int64
	var z, bB, bC, af, bD, c, ag, i, bE, bF, bG, A, ah, bH, bI, bJ int64
	var B, bK, C, bL, bM, D, bN, ai, cd int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8
	_, _, _ = b9, ca, cb
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = E - 1
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bO&4 != 0 {
		goto e
	}
	if E == 0 {
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(bQ+F<<2)))
	aB = 0
	aC = 16
	S = int32(uint32(R) >> (uint(aC) % 32))
	if S != 0 {
		goto g
	}
	aD = aB
h:
	if S != 0 {
		goto i
	}
	T = R
j:
	U = int32(uint32(T) >> 8)
	if U != 0 {
		goto k
	}
	aE = 0
l:
	if U != 0 {
		goto m
	}
	V = T
n:
	W = int32(uint32(V) >> 4)
	if W != 0 {
		goto o
	}
	aF = 0
p:
	if W != 0 {
		goto q
	}
	X = V
r:
	Y = int32(uint32(X) >> 2)
	if Y != 0 {
		goto s
	}
	aG = 0
t:
	if Y != 0 {
		goto u
	}
	aH = X
v:
	b = F<<5 | base.B2i32(R != aB) | aD | aE | aF | aG + base.B2i32(1 < uint32(aH))
b:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bR == 1 {
		goto w
	}
x:
	ab = base.I32_rotl(b-2048, int32(23))
	if base.B2i32(uint32(ab) <= 26)&(int32(base.Ui32(int32(67115285))>>(uint(ab)%32))&1) == 0 {
		goto y
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[136]))))
	k = cc
a:
	ad = k & 65535
c:
	return ad
e:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 0 < aj {
		goto z
	}
	az = e
A:
	if E != 0 {
		goto B
	}
	aA = 0
C:
	b = aA
	goto b
z:
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	G = bP
	j = F
	ak = e
	al = aj
	am = e
D:
	if j != 0 {
		goto E
	}
	H = -1
F:
	an = 0
	ao = 16
	I = *(*int32)(unsafe.Add(a, uint32(G)))
	J = int32(uint32(I) >> (uint(ao) % 32))
	if J != 0 {
		goto G
	}
	ap = an
H:
	aq = 0
	if J != 0 {
		goto I
	}
	K = I
J:
	L = int32(uint32(K) >> 8)
	if L != 0 {
		goto K
	}
	ar = aq
L:
	if L != 0 {
		goto M
	}
	N = K
N:
	O = int32(uint32(N) >> 4)
	if O != 0 {
		goto O
	}
	as = 0
P:
	if O != 0 {
		goto Q
	}
	P = N
R:
	Q = int32(uint32(P) >> 2)
	if Q != 0 {
		goto S
	}
	at = 0
T:
	if Q != 0 {
		goto U
	}
	au = P
V:
	if j != 0 {
		goto W
	}
	av = ap | base.B2i32(I != aq) | ar | as | at + base.B2i32(1 < uint32(au))
X:
	aw = (H^-1)&32 + ak + av
	ax = 1
	ay = al - ax
	if ay != 0 {
		G = G + 4
		j = j - ax
		ak = aw
		al = ay
		am = H
		goto D
	}
	az = aw
	goto A
E:
	H = am
	goto F
G:
	ap = ao
	goto H
I:
	K = J
	goto J
K:
	ar = 8
	goto L
M:
	N = L
	goto N
O:
	as = 4
	goto P
Q:
	P = O
	goto R
S:
	at = 2
	goto T
U:
	au = Q
	goto V
W:
	av = an
	goto X
B:
	aA = az
	goto C
f:
	b = 0
	goto b
g:
	aD = aC
	goto h
i:
	T = S
	goto j
k:
	aE = 8
	goto l
m:
	V = U
	goto n
o:
	aF = 4
	goto p
q:
	X = W
	goto r
s:
	aG = 2
	goto t
u:
	aH = Y
	goto v
w:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if aI == 0 {
		goto Y
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aI)))
	Z = bS
Z:
	if Z <= 0 {
		ad = e
		goto c
	}
	if b < 1024 {
		goto aa
	}
	if uint32(b) < 4096 {
		goto ab
	}
	if uint32(b) < 8192 {
		goto ac
	}
	aJ = 5
ad:
	aa = aJ
d:
	if aa < Z+2 {
		ad = e
		goto c
	}
	goto x
Y:
	Z = -1
	goto Z
aa:
	aa = 2
	goto d
ab:
	aa = 3
	goto d
ac:
	aJ = 4
	goto ad
y:
	if 687736 < b {
		k = 1200
		goto a
	}
	if b < 8 {
		k = 0
		goto a
	}
	a6 = base.I64_extend_i32_u(b) * 181704
	d = a6
	aK = 0
ae:
	aL = aK + 262144
	ae = int64(uint64(d) >> 1)
	if 1048575 < uint64(d) {
		d = ae
		aK = aL
		goto ae
	}
	bT = base.B2i32(741455 < uint64(d))
	if 741455 < uint64(d) {
		goto af
	}
	aM = 0
ag:
	if 741455 < uint64(d) {
		goto ah
	}
	a7 = 18
ai:
	g = int64(uint64(ae*ae) >> (uint(a7) % 64))
	bU = base.B2i32(370727 < uint64(g))
	if 370727 < uint64(g) {
		goto aj
	}
	aN = 0
ak:
	if 370727 < uint64(g) {
		goto al
	}
	a8 = 18
am:
	h = int64(uint64(g*g) >> (uint(a8) % 64))
	bV = base.B2i32(370727 < uint64(h))
	if 370727 < uint64(h) {
		goto an
	}
	aO = 0
ao:
	if 370727 < uint64(h) {
		goto ap
	}
	a9 = 18
aq:
	ba = int64(uint64(h*h) >> (uint(a9) % 64))
	l = ba * ba
	bW = base.B2i32(137438953471 < uint64(l))
	if 137438953471 < uint64(l) {
		goto ar
	}
	aP = 0
as:
	if 137438953471 < uint64(l) {
		goto at
	}
	bb = 18
au:
	bc = int64(uint64(l) >> (uint(bb) % 64))
	n = bc * bc
	bX = base.B2i32(137438953471 < uint64(n))
	if 137438953471 < uint64(n) {
		goto av
	}
	aQ = 0
aw:
	if 137438953471 < uint64(n) {
		goto ax
	}
	bd = 18
ay:
	be = int64(uint64(n) >> (uint(bd) % 64))
	o = be * be
	bY = base.B2i32(137438953471 < uint64(o))
	if 137438953471 < uint64(o) {
		goto az
	}
	aR = 0
aA:
	if 137438953471 < uint64(o) {
		goto aB
	}
	bf = 18
aC:
	bg = int64(uint64(o) >> (uint(bf) % 64))
	p = bg * bg
	bZ = base.B2i32(137438953471 < uint64(p))
	if 137438953471 < uint64(p) {
		goto aD
	}
	aS = 0
aE:
	if 137438953471 < uint64(p) {
		goto aF
	}
	bh = 18
aG:
	bi = int64(uint64(p) >> (uint(bh) % 64))
	q = bi * bi
	b0 = base.B2i32(137438953471 < uint64(q))
	if 137438953471 < uint64(q) {
		goto aH
	}
	aT = 0
aI:
	if 137438953471 < uint64(q) {
		goto aJ
	}
	bj = 18
aK:
	bk = int64(uint64(q) >> (uint(bj) % 64))
	r = bk * bk
	b1 = base.B2i32(137438953471 < uint64(r))
	if 137438953471 < uint64(r) {
		goto aL
	}
	aU = 0
aM:
	if 137438953471 < uint64(r) {
		goto aN
	}
	bl = 18
aO:
	bm = int64(uint64(r) >> (uint(bl) % 64))
	s = bm * bm
	b2 = base.B2i32(137438953471 < uint64(s))
	if 137438953471 < uint64(s) {
		goto aP
	}
	aV = 0
aQ:
	if 137438953471 < uint64(s) {
		goto aR
	}
	bn = 18
aS:
	bo = int64(uint64(s) >> (uint(bn) % 64))
	t = bo * bo
	b3 = base.B2i32(137438953471 < uint64(t))
	if 137438953471 < uint64(t) {
		goto aT
	}
	aW = 0
aU:
	if 137438953471 < uint64(t) {
		goto aV
	}
	bp = 18
aW:
	bq = int64(uint64(t) >> (uint(bp) % 64))
	u = bq * bq
	b4 = base.B2i32(137438953471 < uint64(u))
	if 137438953471 < uint64(u) {
		goto aX
	}
	aX = 0
aY:
	if 137438953471 < uint64(u) {
		goto aZ
	}
	br = 18
a0:
	bs = int64(uint64(u) >> (uint(br) % 64))
	v = bs * bs
	b5 = base.B2i32(137438953471 < uint64(v))
	if 137438953471 < uint64(v) {
		goto a1
	}
	aY = 0
a2:
	if 137438953471 < uint64(v) {
		goto a3
	}
	bt = 18
a4:
	bu = int64(uint64(v) >> (uint(bt) % 64))
	w = bu * bu
	b6 = base.B2i32(137438953471 < uint64(w))
	if 137438953471 < uint64(w) {
		goto a5
	}
	aZ = 0
a6:
	if 137438953471 < uint64(w) {
		goto a7
	}
	bv = 18
a8:
	bw = int64(uint64(w) >> (uint(bv) % 64))
	x = bw * bw
	b7 = base.B2i32(137438953471 < uint64(x))
	if 137438953471 < uint64(x) {
		goto a9
	}
	a0 = 0
ba:
	if 137438953471 < uint64(x) {
		goto bb
	}
	bx = 18
bc:
	by = int64(uint64(x) >> (uint(bx) % 64))
	y = by * by
	b8 = base.B2i32(137438953471 < uint64(y))
	if 137438953471 < uint64(y) {
		goto bd
	}
	a1 = 0
be:
	if 137438953471 < uint64(y) {
		goto bf
	}
	bz = 18
bg:
	bA = int64(uint64(y) >> (uint(bz) % 64))
	z = bA * bA
	b9 = base.B2i32(137438953471 < uint64(z))
	if 137438953471 < uint64(z) {
		goto bh
	}
	a2 = 0
bi:
	if 137438953471 < uint64(z) {
		goto bj
	}
	bB = 18
bk:
	bC = int64(uint64(z) >> (uint(bB) % 64))
	af = 18
	bD = base.I64_div_u_s(base.I64_extend_i32_u(aL|(aM|aN|aO|aP|aQ|aR)+aS+aT+aU+aV+aW+aX+aY+aZ+a0+a1+a2+base.B2i32(137438953471 < uint64(bC*bC)))<<(uint(af)%64), int64(378193))
	c = 63
	ag = 0
	i = int64(uint64(int64(uint64(bD*a6)>>(uint(af)%64))*bD) >> (uint(af) % 64))
bl:
	bE = 1
	bF = ag << (uint(bE) % 64)
	bG = bF | bE
	A = ag * bG * 6
	ca = base.B2i32(uint64(A) < uint64(int64(uint64(i)>>(uint(c)%64))))
	if uint64(A) < uint64(int64(uint64(i)>>(uint(c)%64))) {
		goto bm
	}
	ah = bF
bn:
	bH = 1
	bI = ah << (uint(bH) % 64)
	bJ = bI | bH
	B = ah * bJ * 6
	bK = -1
	C = c - 3
	bL = 0
	if uint64(A) < uint64(int64(uint64(i)>>(uint(c)%64))) {
		goto bo
	}
	bM = bL
bp:
	D = bM + i
	cb = base.B2i32(uint64(B) < uint64(int64(uint64(D)>>(uint(C)%64))))
	if uint64(B) < uint64(int64(uint64(D)>>(uint(C)%64))) {
		goto bq
	}
	bN = bL
br:
	if uint64(B) < uint64(int64(uint64(D)>>(uint(C)%64))) {
		goto bs
	}
	ai = bI
bt:
	if 5 < c {
		c = c - 6
		ag = ai
		i = bN + D
		goto bl
	}
	cd = base.I64_div_u_s(int64(uint64(ai*2064801792)>>18)-1229455, int64(181704))
	a3 = (base.I32_wrap_i64(cd) + 4) & 65528
	if uint32(b) < 15361 {
		goto bu
	}
	a4 = 1200
bv:
	if uint32(b) < 7681 {
		goto bw
	}
	ac = a4
bx:
	if uint32(a3) < uint32(ac) {
		goto by
	}
	a5 = ac
bz:
	k = a5
	goto a
af:
	aM = 131072
	goto ag
ah:
	a7 = 19
	goto ai
aj:
	aN = 65536
	goto ak
al:
	a8 = 19
	goto am
an:
	aO = 32768
	goto ao
ap:
	a9 = 19
	goto aq
ar:
	aP = 16384
	goto as
at:
	bb = 19
	goto au
av:
	aQ = 8192
	goto aw
ax:
	bd = 19
	goto ay
az:
	aR = 4096
	goto aA
aB:
	bf = 19
	goto aC
aD:
	aS = 2048
	goto aE
aF:
	bh = 19
	goto aG
aH:
	aT = 1024
	goto aI
aJ:
	bj = 19
	goto aK
aL:
	aU = 512
	goto aM
aN:
	bl = 19
	goto aO
aP:
	aV = 256
	goto aQ
aR:
	bn = 19
	goto aS
aT:
	aW = 128
	goto aU
aV:
	bp = 19
	goto aW
aX:
	aX = 64
	goto aY
aZ:
	br = 19
	goto a0
a1:
	aY = 32
	goto a2
a3:
	bt = 19
	goto a4
a5:
	aZ = 16
	goto a6
a7:
	bv = 19
	goto a8
a9:
	a0 = 8
	goto ba
bb:
	bx = 19
	goto bc
bd:
	a1 = 4
	goto be
bf:
	bz = 19
	goto bg
bh:
	a2 = 2
	goto bi
bj:
	bB = 19
	goto bk
bm:
	ah = bG
	goto bn
bo:
	bM = (A ^ bK) << (uint(c) % 64)
	goto bp
bq:
	bN = (B ^ bK) << (uint(C) % 64)
	goto br
bs:
	ai = bJ
	goto bt
bu:
	a4 = 256
	goto bv
bw:
	ac = 192
	goto bx
by:
	a5 = a3
	goto bz
}
func Fn16386(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, k, e, f, b, g, c, l, n, o, d, p, j int32
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if i == h {
		e = -1
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(i)))
		e = k
	}
	if e <= 0 {
		return 0
	}
	f = l1
	b = h
	for {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
		c = 0
		if g == c {
			d = c
		} else {
			if b < 0 {
				d = c
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(g)))
				if l <= b {
					d = c
				} else {
					n = *(*int32)(unsafe.Add(a, uint32(g)+4))
					o = *(*int32)(unsafe.Add(a, uint32(n+b<<2)))
					d = o
				}
			}
		}
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(f))) = p
		j = b + 1
		if e != j {
			f = f + 4
			b = j
			continue
		}
		break
		break
	}
	return 1
}
func Fn16436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, d, e, f, af, A, ag, g, b, B, C, D int32
	var h, E, F, i, j, G, H, k, l, I, n, o, J, p, q, K int32
	var L, N, O, P, Q, R, S, ah, r, T, U, s, V, t, u, W int32
	var v, w, X, x, y, Y, Z, z, c int32
	aa = Fn14383(m, l0, l1, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa == 0 {
		c = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ac == 0 {
		c = 0
		goto a
	}
	ad = Fn14430(m, l0, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if ad == 0 {
		c = -1
		goto a
	}
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e - 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if af&4 != 0 {
		goto d
	}
	if e == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(ah+f<<2)))
	T = 0
	U = 16
	s = int32(uint32(r) >> (uint(U) % 32))
	if s != 0 {
		goto f
	}
	V = T
g:
	if s != 0 {
		goto h
	}
	t = r
i:
	u = int32(uint32(t) >> 8)
	if u != 0 {
		goto j
	}
	W = 0
k:
	if u != 0 {
		goto l
	}
	v = t
m:
	w = int32(uint32(v) >> 4)
	if w != 0 {
		goto n
	}
	X = 0
o:
	if w != 0 {
		goto p
	}
	x = v
q:
	y = int32(uint32(x) >> 2)
	if y != 0 {
		goto r
	}
	Y = 0
s:
	if y != 0 {
		goto t
	}
	Z = x
u:
	z = f<<5 | base.B2i32(r != T) | V | W | X | Y + base.B2i32(1 < uint32(Z))
c:
	c = base.B2i32(l3>>1-100 < z)
a:
	return c
b:
	return 0
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < A {
		goto v
	}
	R = d
w:
	if e != 0 {
		goto x
	}
	S = 0
y:
	z = S
	goto c
v:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = ag
	b = f
	B = d
	C = A
	D = d
z:
	if b != 0 {
		goto A
	}
	h = -1
B:
	E = 0
	F = 16
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	j = int32(uint32(i) >> (uint(F) % 32))
	if j != 0 {
		goto C
	}
	G = E
D:
	H = 0
	if j != 0 {
		goto E
	}
	k = i
F:
	l = int32(uint32(k) >> 8)
	if l != 0 {
		goto G
	}
	I = H
H:
	if l != 0 {
		goto I
	}
	n = k
J:
	o = int32(uint32(n) >> 4)
	if o != 0 {
		goto K
	}
	J = 0
L:
	if o != 0 {
		goto M
	}
	p = n
N:
	q = int32(uint32(p) >> 2)
	if q != 0 {
		goto O
	}
	K = 0
P:
	if q != 0 {
		goto Q
	}
	L = p
R:
	if b != 0 {
		goto S
	}
	N = G | base.B2i32(i != H) | I | J | K + base.B2i32(1 < uint32(L))
T:
	O = (h^-1)&32 + B + N
	P = 1
	Q = C - P
	if Q != 0 {
		g = g + 4
		b = b - P
		B = O
		C = Q
		D = h
		goto z
	}
	R = O
	goto w
A:
	h = D
	goto B
C:
	G = F
	goto D
E:
	k = j
	goto F
G:
	I = 8
	goto H
I:
	n = l
	goto J
K:
	J = 4
	goto L
M:
	p = o
	goto N
O:
	K = 2
	goto P
Q:
	L = q
	goto R
S:
	N = E
	goto T
x:
	S = R
	goto y
e:
	z = 0
	goto c
f:
	V = U
	goto g
h:
	t = s
	goto i
j:
	W = 8
	goto k
l:
	v = u
	goto m
n:
	X = 4
	goto o
p:
	x = w
	goto q
r:
	Y = 2
	goto s
t:
	Z = y
	goto u
}
func Fn16440(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, g, c, h, i, j, k, f, l, n, d int32
	a = 0
	if l0 == a {
		d = a
		goto b
	}
	if l1 == 0 {
		d = a
		goto b
	}
	e = Fn14313(m)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if e == 0 {
		d = a
		goto b
	}
	c = Fn14340(m)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		f = a
		goto c
	}
	i = Fn14384(m, c, l0, l1, e)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		f = a
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	f = base.B2i32(base.B2i32(k == 0) == 0)
c:
	Fn14316(m, e)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14339(m, c)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = f
b:
	return d
a:
	return 0
}
func Fn16459(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, g, h, d int32
	b = 0
	if l0 == b {
		d = b
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)))
		if c == 0 {
			d = b
		} else {
			e = c - 1
			*(*int32)(unsafe.Add(a, uint32(l0))) = e
			f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = base.B2i32(f != 0) | base.B2i32(c < 3)
			g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			h = *(*int32)(unsafe.Add(a, uint32(g+e<<2)))
			d = h
		}
	}
	return d
}
func Fn16472(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g int32
	b = Fn15839(m, 12, 8987268, 616)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	Fn14959(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn14960(m, 8987268, 657, 9042814)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 44, 524332, c, c)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return b
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	return b
}
func Fn16473(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g int32
	b = Fn15839(m, 12, 8987268, 616)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	Fn14959(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn14960(m, 8987268, 666, 9009910)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 44, 524332, c, c)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return b
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	return b
}
func Fn16474(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g int32
	b = Fn15839(m, 12, 8987268, 616)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	Fn14959(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn14960(m, 8987268, 675, 9009684)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 44, 524332, c, c)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return b
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	return b
}
func Fn16475(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g int32
	b = Fn15839(m, 12, 8987268, 616)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	Fn14959(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn14960(m, 8987268, 684, 9020928)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 44, 524332, c, c)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return b
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 5
	return b
}
func Fn16568(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e, f, g, h int32
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	Fn16789(m, 9136002, d, a+12)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	Fn16793(m, 8685900, f, a+12)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		h = *(*int32)(unsafe.Add(b, uint32(a)+12))
		m.G0 = a + 16
		return h
	}
a:
	return 0
}
func Fn16591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, c int32
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 9355702
	*(*int32)(unsafe.Add(b, uint32(a))) = l3
	e = Fn14268(m, l2, 8558177, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e <= 0 {
		goto b
	}
	g = Fn14519(m, l2, l1)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = base.B2i32(g != 0)
c:
	m.G0 = a + 16
	return c
a:
	return 0
b:
	c = 0
	goto c
}
func Fn16592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, c int32
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 9355702
	*(*int32)(unsafe.Add(b, uint32(a))) = l3
	e = Fn14268(m, l2, 8558177, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e <= 0 {
		goto b
	}
	g = Fn14043(m, l2, l1)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = base.B2i32(0 < g)
c:
	m.G0 = a + 16
	return c
a:
	return 0
b:
	c = 0
	goto c
}
func Fn16639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, c int32
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 9355702
	*(*int32)(unsafe.Add(b, uint32(a))) = l3
	e = Fn14268(m, l2, 8558177, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e <= 0 {
		goto b
	}
	g = Fn16634(m, l2, l1)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = base.B2i32(0 < g)
c:
	m.G0 = a + 16
	return c
a:
	return 0
b:
	c = 0
	goto c
}
func Fn16665(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e, f, g, h int32
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	Fn16789(m, 8393059, d, a+12)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	Fn16793(m, 8685900, f, a+12)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		h = *(*int32)(unsafe.Add(b, uint32(a)+12))
		m.G0 = a + 16
		return h
	}
a:
	return 0
}
func Fn16693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	_ = f
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn16694(m, b, l2, l3, 8898051)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e == 0 {
		goto b
	}
	f = Fn14245(m, l2, 9355080)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn16694(m, h, l2, l3, 8933202)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return 1
	}
a:
	return 0
}
func Fn16709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e, f, g, h int32
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	Fn16793(m, 8412539, d, a+12)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	Fn16793(m, 8758605, f, a+12)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		h = *(*int32)(unsafe.Add(b, uint32(a)+12))
		m.G0 = a + 16
		return h
	}
a:
	return 0
}
func Fn16788(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15841(m, b, 8980752, 108)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15841(m, d, 8980752, 109)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15841(m, f, 8980752, 110)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15841(m, l0, 8980752, 111)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto c
	}
a:
	return
}
func Fn16873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c int32
	if l0 == 0 {
		goto b
	}
	g = Fn16819(m, l0+24, l1, l2, l3, l4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	return c
b:
	Fn14959(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn14960(m, 8978439, 281, 9120566)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 11, 786690, b, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn16881(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, f, j, q, g, b, c, r, s, t, d, k, h, u, l, v int32
	var w, x, n, o, p, e int32
	i = 0
	f = -1
	if l0 == i {
		e = f
		goto a
	}
	j = 0
	if l0 == j {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = q
d:
	if g <= j {
		e = f
		goto a
	}
	b = i
e:
	c = 0
	if l0 == c {
		d = c
		goto b
	}
	if b < 0 {
		d = c
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r <= b {
		d = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s+b<<2)))
	d = t
b:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	h = *(*int32)(unsafe.Add(a, uint32(k)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = h - u
	if l != 0 {
		goto f
	}
	if h == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = Fn27942(m, v, w, h)
	a = m.M
	n = x
h:
	o = n
i:
	if o != 0 {
		goto j
	}
	e = b
a:
	return e
c:
	g = -1
	goto d
f:
	n = l
	goto h
g:
	o = 0
	goto i
j:
	p = b + 1
	if p < g {
		b = p
		goto e
	}
	e = f
	goto a
}
func Fn16905(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, i, j int32
	c = Fn16834(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	h = Fn16721(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+133)))
	if j&32 == 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	Fn14959(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn14960(m, 8972590, 107, 8921442)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 11, 108, b, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return -1
c:
	return -1
d:
	return 0
}
func Fn16917(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, e, c, g, h, i, d, j, k, l int32
	if l1 < 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+96))
		b = f
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = l1
		b = l1
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	c = 0
	if e == c {
		d = c
	} else {
		if b < 0 {
			d = c
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(e)))
			if g <= b {
				d = c
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(e)+4))
				i = *(*int32)(unsafe.Add(a, uint32(h+b<<2)))
				d = i
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = d
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = l2
	} else {
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	return k
}
func Fn16991(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn14433(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn16460(m, e, 10474)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, g, 8985033, 126)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15841(m, b, 8985033, 127)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
b:
	return
a:
	return
}
func Fn17011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, b, e, f, g int32
	if l0 != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l4)))
		d = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
	} else {
	}
	if l1 != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(l4)+4))
		e = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l1))) = e
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
	} else {
	}
	if l3 != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(l4)))
		*(*int32)(unsafe.Add(a, uint32(l3))) = g
	} else {
	}
	return 1
}
func Fn17063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, c, i int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = *(*int32)(unsafe.Add(a, _consts[137]))
	if b == 0 {
		goto b
	}
	g = m.T0[b].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, l1, l2, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	c = g
d:
	i = m.G0
	m.G0 = i + 32
	return c
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = -1
	goto d
c:
	return 0
}
func Fn17105(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, b, g, h, i, j, d, k int32
	c = 0
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < c {
		goto b
	}
	b = Fn15838(m, 384, 8977454, 43)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	d = c
d:
	k = m.G0
	m.G0 = k + 32
	return d
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.T0[i].(func(*base.Module, int32, int32))(m, b, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = b
	goto d
}
func Fn17165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, u, n, o, e, p, v, w, x, y, z, A, B, Y, C int32
	var f, ax, l, D, ay, az, Z, aA, aB, E, aC, aa, aD, ab, ac, F int32
	var ad, ae, q, G, af, r, h, ag, ah, ai, aj, H, g, aE, I, aF int32
	var aG, aH, aI, J, K, L, N, aJ, ak, al, O, am, an, s, P, ao int32
	var t, i, ap, aq, ar, as, Q, c, aK, R, aL, aM, aN, aO, S, T int32
	var U, j, aP, aQ, V, aR, aS, aT, at, aU, au, aV, av, aw, W, k int32
	var aW, aX, aY, aZ, a0 int32
	var X int64
	d = l2 << 3
	b = l0 + 128
	if l1 == 0 {
		goto a
	}
	if b == 0 {
		goto a
	}
	if d == 128 {
		goto b
	}
	if d == 256 {
		goto b
	}
	if d == 192 {
		goto b
	}
e:
	W = 56
	k = l0 + W
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = X
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = 10896
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = X
	aY = (aX-1)&7 | (aW<<2+W)&W
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	a0 = aZ | 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a0)
	return 1
a:
	goto e
b:
	if d == 128 {
		goto f
	}
	if d == 192 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 14
c:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = 16
	o = -16711936
	e = 8
	p = int32(uint32((u^base.I32_rotr(u, n))&o)>>(uint(e)%32)) ^ base.I32_rotr(u, e)
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = int32(uint32((v^base.I32_rotr(v, n))&o)>>(uint(e)%32)) ^ base.I32_rotr(v, e)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = int32(uint32((x^base.I32_rotr(x, n))&o)>>(uint(e)%32)) ^ base.I32_rotr(x, e)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = int32(uint32((z^base.I32_rotr(z, n))&o)>>(uint(e)%32)) ^ base.I32_rotr(z, e)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	if d == 128 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = 16
	ae = -16711936
	q = 8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = int32(uint32((F^base.I32_rotr(F, ad))&ae)>>(uint(q)%32)) ^ base.I32_rotr(F, q)
	G = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	af = int32(uint32((G^base.I32_rotr(G, ad))&ae)>>(uint(q)%32)) ^ base.I32_rotr(G, q)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af
	if d == 192 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	am = 16
	an = -16711936
	s = 8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = int32(uint32((O^base.I32_rotr(O, am))&an)>>(uint(s)%32)) ^ base.I32_rotr(O, s)
	P = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ao = int32(uint32((P^base.I32_rotr(P, am))&an)>>(uint(s)%32)) ^ base.I32_rotr(P, s)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ao
	if d != 256 {
		goto a
	}
	t = -192
	i = ao
	ap = A
	aq = p
	ar = w
	as = y
	Q = 23601072
j:
	c = t + b
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = 1020
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>22)&R)+uint32(_consts[138]))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>14)&R)+uint32(_consts[139]))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&R)+uint32(_consts[140]))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(i&255<<2)+uint32(_consts[141]))))
	S = aK ^ (aL ^ (aM<<24 ^ aq ^ aN<<16 ^ aO<<8))
	*(*int32)(unsafe.Add(a, uint32(c+224))) = S
	T = S ^ ar
	*(*int32)(unsafe.Add(a, uint32(c+228))) = T
	U = T ^ as
	*(*int32)(unsafe.Add(a, uint32(c+232))) = U
	j = ap ^ U
	*(*int32)(unsafe.Add(a, uint32(c+236))) = j
	if t == 0 {
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(j&255<<2)+uint32(_consts[138]))))
	aQ = *(*int32)(unsafe.Add(a, uint32(c+208)))
	V = 1020
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>22)&V)+uint32(_consts[139]))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>14)&V)+uint32(_consts[140]))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&V)+uint32(_consts[141]))))
	at = aP ^ (aQ ^ aR<<24 ^ aS<<16 ^ aT<<8)
	*(*int32)(unsafe.Add(a, uint32(c+240))) = at
	aU = *(*int32)(unsafe.Add(a, uint32(c+212)))
	au = aU ^ at
	*(*int32)(unsafe.Add(a, uint32(c+244))) = au
	aV = *(*int32)(unsafe.Add(a, uint32(c+216)))
	av = aV ^ au
	*(*int32)(unsafe.Add(a, uint32(c+248))) = av
	aw = i ^ av
	*(*int32)(unsafe.Add(a, uint32(c+252))) = aw
	t = t + 32
	i = aw
	ap = j
	aq = S
	ar = T
	as = U
	Q = Q + 4
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 10
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 12
	goto c
d:
	goto a
h:
	B = -160
	Y = p
	C = 23601072
k:
	f = b + B
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	l = *(*int32)(unsafe.Add(a, uint32(f+172)))
	D = 1020
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>14)&D)+uint32(_consts[139]))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>6)&D)+uint32(_consts[140]))))
	Z = 16
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l&255<<2)+uint32(_consts[141]))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>22)&D)+uint32(_consts[138]))))
	E = ax ^ (ay<<24 ^ Y ^ az<<(uint(Z)%32) ^ aA<<8 ^ aB)
	*(*int32)(unsafe.Add(a, uint32(f+176))) = E
	aC = *(*int32)(unsafe.Add(a, uint32(f+164)))
	aa = aC ^ E
	*(*int32)(unsafe.Add(a, uint32(f+180))) = aa
	aD = *(*int32)(unsafe.Add(a, uint32(f+168)))
	ab = aD ^ aa
	*(*int32)(unsafe.Add(a, uint32(f+184))) = ab
	*(*int32)(unsafe.Add(a, uint32(f+188))) = l ^ ab
	ac = B + Z
	if ac != 0 {
		B = ac
		Y = E
		C = C + 4
		goto k
	}
	goto d
i:
	r = -168
	h = af
	ag = A
	ah = p
	ai = w
	aj = y
	H = 23601072
l:
	g = r + b
	aE = *(*int32)(unsafe.Add(a, uint32(H)))
	I = 1020
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>22)&I)+uint32(_consts[138]))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>14)&I)+uint32(_consts[139]))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>6)&I)+uint32(_consts[140]))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(h&255<<2)+uint32(_consts[141]))))
	J = aE ^ (aF ^ (aG<<24 ^ ah ^ aH<<16 ^ aI<<8))
	*(*int32)(unsafe.Add(a, uint32(g+192))) = J
	K = J ^ ai
	*(*int32)(unsafe.Add(a, uint32(g+196))) = K
	L = K ^ aj
	*(*int32)(unsafe.Add(a, uint32(g+200))) = L
	N = ag ^ L
	*(*int32)(unsafe.Add(a, uint32(g+204))) = N
	if r == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g+184)))
	ak = aJ ^ N
	*(*int32)(unsafe.Add(a, uint32(g+208))) = ak
	al = h ^ ak
	*(*int32)(unsafe.Add(a, uint32(g+212))) = al
	r = r + 24
	h = al
	ag = N
	ah = J
	ai = K
	aj = L
	H = H + 4
	goto l
}
func Fn17192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, i int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = 0
		f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		g = *(*int32)(unsafe.Add(a, uint32(f)+4))
		c = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, b, b)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return 0
		}
		if l2 == 0 {
		} else {
			if c == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = 0
			}
		}
		i = m.G0
		m.G0 = i + 32
		return base.B2i32(c != 0)
	}
}
func Fn17241(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, c, d int32
	a = Fn15839(m, 88, 8974678, 39)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a))) = 65540
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = 68719476768
		*(*int32)(unsafe.Add(b, uint32(a)+80)) = 23607808
		if l0 == 0 {
			c = 0
		} else {
			f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
			c = f
		}
		*(*int32)(unsafe.Add(b, uint32(a)+84)) = c
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn17248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, d, c, k int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = 0
		g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		h = *(*int32)(unsafe.Add(a, uint32(g)+4))
		i = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, b, b)
		a = m.M
		j = m.ExcPending
		if j != 0 {
			return 0
		}
		if i == 0 {
			c = b
		} else {
			d = 1
			if l2 == 0 {
				c = d
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = 0
				c = d
			}
		}
		k = m.G0
		m.G0 = k + 32
		return c
	}
}
func Fn17253(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, c, d int32
	a = Fn15839(m, 88, 8974678, 39)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a))) = 65540
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = 68719476784
		*(*int32)(unsafe.Add(b, uint32(a)+80)) = 23607808
		if l0 == 0 {
			c = 0
		} else {
			f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
			c = f
		}
		*(*int32)(unsafe.Add(b, uint32(a)+84)) = c
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn17255(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, c, d int32
	a = Fn15839(m, 88, 8974678, 39)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a))) = 65540
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = 68719476800
		*(*int32)(unsafe.Add(b, uint32(a)+80)) = 23607808
		if l0 == 0 {
			c = 0
		} else {
			f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
			c = f
		}
		*(*int32)(unsafe.Add(b, uint32(a)+84)) = c
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn17268(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, f, c, d, g, h, i, j, k, e int32
	a = Fn15839(m, 384, 8978565, 58)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+112)) = 0
		*(*int32)(unsafe.Add(b, uint32(a)+56)) = 65538
		c = 8
		*(*int32)(unsafe.Add(b, uint32(a)+64)) = c
		d = 32
		*(*int32)(unsafe.Add(b, uint32(a)+60)) = d
		*(*int32)(unsafe.Add(b, uint32(a)+68)) = c
		g = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		h = g | int32(uint32(base.I32_wrap_i64(int64(2)))>>3)&d | 1
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(h)
		i = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		j = *(*int32)(unsafe.Add(b, uint32(a)+64))
		k = i&254 | base.B2i32(j == 4)
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(k)
		e = a
	} else {
		e = 0
	}
	return e
}
func Fn17279(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, c, f, g, h, i, j, d int32
	a = Fn15839(m, 384, 8978565, 58)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+112)) = 0
		*(*int32)(unsafe.Add(b, uint32(a)+56)) = 65538
		c = 8
		*(*int32)(unsafe.Add(b, uint32(a)+64)) = c
		*(*int32)(unsafe.Add(b, uint32(a)+60)) = 24
		*(*int32)(unsafe.Add(b, uint32(a)+68)) = c
		f = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		g = f | int32(uint32(base.I32_wrap_i64(int64(2)))>>3)&32 | 1
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(g)
		h = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		i = *(*int32)(unsafe.Add(b, uint32(a)+64))
		j = h&254 | base.B2i32(i == 4)
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(j)
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn17281(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, c, f, g, h, i, j, d int32
	a = Fn15839(m, 384, 8978565, 58)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+112)) = 0
		*(*int32)(unsafe.Add(b, uint32(a)+56)) = 65538
		c = 8
		*(*int32)(unsafe.Add(b, uint32(a)+64)) = c
		*(*int32)(unsafe.Add(b, uint32(a)+60)) = 16
		*(*int32)(unsafe.Add(b, uint32(a)+68)) = c
		f = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		g = f | int32(uint32(base.I32_wrap_i64(int64(2)))>>3)&32 | 1
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(g)
		h = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		i = *(*int32)(unsafe.Add(b, uint32(a)+64))
		j = h&254 | base.B2i32(i == 4)
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(j)
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn17283(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, c, f, g, h, i, j, d int32
	a = Fn15839(m, 384, 8978565, 58)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+112)) = 0
		*(*int32)(unsafe.Add(b, uint32(a)+56)) = 65538
		*(*int32)(unsafe.Add(b, uint32(a)+64)) = 4
		c = 32
		*(*int32)(unsafe.Add(b, uint32(a)+60)) = c
		*(*int32)(unsafe.Add(b, uint32(a)+68)) = 8
		f = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		g = f | int32(uint32(base.I32_wrap_i64(int64(2)))>>3)&c | 1
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(g)
		h = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		i = *(*int32)(unsafe.Add(b, uint32(a)+64))
		j = h&254 | base.B2i32(i == 4)
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(j)
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn17285(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, e, f, g, h, i, c int32
	a = Fn15839(m, 384, 8978565, 58)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+112)) = 0
		*(*int32)(unsafe.Add(b, uint32(a)+56)) = 65538
		*(*int32)(unsafe.Add(b, uint32(a)+64)) = 4
		*(*int32)(unsafe.Add(b, uint32(a)+60)) = 24
		*(*int32)(unsafe.Add(b, uint32(a)+68)) = 8
		e = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		f = e | int32(uint32(base.I32_wrap_i64(int64(2)))>>3)&32 | 1
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(f)
		g = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		h = *(*int32)(unsafe.Add(b, uint32(a)+64))
		i = g&254 | base.B2i32(h == 4)
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(i)
		c = a
	} else {
		c = 0
	}
	return c
}
func Fn17287(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, e, f, g, h, i, c int32
	a = Fn15839(m, 384, 8978565, 58)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+112)) = 0
		*(*int32)(unsafe.Add(b, uint32(a)+56)) = 65538
		*(*int32)(unsafe.Add(b, uint32(a)+64)) = 4
		*(*int32)(unsafe.Add(b, uint32(a)+60)) = 16
		*(*int32)(unsafe.Add(b, uint32(a)+68)) = 8
		e = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		f = e | int32(uint32(base.I32_wrap_i64(int64(2)))>>3)&32 | 1
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(f)
		g = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		h = *(*int32)(unsafe.Add(b, uint32(a)+64))
		i = g&254 | base.B2i32(h == 4)
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(i)
		c = a
	} else {
		c = 0
	}
	return c
}
func Fn17289(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, f, g, h, c, d, i, j, k, l, n, e int32
	a = Fn15839(m, 384, 8978565, 58)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if a != 0 {
		g = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		h = g | 64
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(h)
		*(*int32)(unsafe.Add(b, uint32(a)+112)) = 0
		*(*int32)(unsafe.Add(b, uint32(a)+56)) = 65538
		c = 8
		*(*int32)(unsafe.Add(b, uint32(a)+64)) = c
		d = 32
		*(*int32)(unsafe.Add(b, uint32(a)+60)) = d
		*(*int32)(unsafe.Add(b, uint32(a)+68)) = c
		i = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		j = i | int32(uint32(base.I32_wrap_i64(int64(514)))>>3)&d | 1
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(j)
		k = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		l = *(*int32)(unsafe.Add(b, uint32(a)+64))
		n = k&254 | base.B2i32(l == 4)
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(n)
		e = a
	} else {
		e = 0
	}
	return e
}
func Fn17291(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, g, c, h, i, j, k, l, d int32
	a = Fn15839(m, 384, 8978565, 58)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		f = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		g = f | 64
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(g)
		*(*int32)(unsafe.Add(b, uint32(a)+112)) = 0
		*(*int32)(unsafe.Add(b, uint32(a)+56)) = 65538
		c = 8
		*(*int32)(unsafe.Add(b, uint32(a)+64)) = c
		*(*int32)(unsafe.Add(b, uint32(a)+60)) = 24
		*(*int32)(unsafe.Add(b, uint32(a)+68)) = c
		h = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		i = h | int32(uint32(base.I32_wrap_i64(int64(514)))>>3)&32 | 1
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(i)
		j = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		k = *(*int32)(unsafe.Add(b, uint32(a)+64))
		l = j&254 | base.B2i32(k == 4)
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(l)
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn17293(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, g, c, h, i, j, k, l, d int32
	a = Fn15839(m, 384, 8978565, 58)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		f = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		g = f | 64
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(g)
		*(*int32)(unsafe.Add(b, uint32(a)+112)) = 0
		*(*int32)(unsafe.Add(b, uint32(a)+56)) = 65538
		c = 8
		*(*int32)(unsafe.Add(b, uint32(a)+64)) = c
		*(*int32)(unsafe.Add(b, uint32(a)+60)) = 16
		*(*int32)(unsafe.Add(b, uint32(a)+68)) = c
		h = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		i = h | int32(uint32(base.I32_wrap_i64(int64(514)))>>3)&32 | 1
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(i)
		j = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		k = *(*int32)(unsafe.Add(b, uint32(a)+64))
		l = j&254 | base.B2i32(k == 4)
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(l)
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn17295(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, g, c, h, i, j, k, l, d int32
	a = Fn15839(m, 384, 8978565, 58)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		f = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		g = f | 64
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(g)
		*(*int32)(unsafe.Add(b, uint32(a)+112)) = 0
		*(*int32)(unsafe.Add(b, uint32(a)+56)) = 65538
		*(*int32)(unsafe.Add(b, uint32(a)+64)) = 4
		c = 32
		*(*int32)(unsafe.Add(b, uint32(a)+60)) = c
		*(*int32)(unsafe.Add(b, uint32(a)+68)) = 8
		h = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		i = h | int32(uint32(base.I32_wrap_i64(int64(514)))>>3)&c | 1
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(i)
		j = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		k = *(*int32)(unsafe.Add(b, uint32(a)+64))
		l = j&254 | base.B2i32(k == 4)
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(l)
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn17297(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, e, f, g, h, i, j, k, c int32
	a = Fn15839(m, 384, 8978565, 58)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if a != 0 {
		e = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		f = e | 64
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(f)
		*(*int32)(unsafe.Add(b, uint32(a)+112)) = 0
		*(*int32)(unsafe.Add(b, uint32(a)+56)) = 65538
		*(*int32)(unsafe.Add(b, uint32(a)+64)) = 4
		*(*int32)(unsafe.Add(b, uint32(a)+60)) = 24
		*(*int32)(unsafe.Add(b, uint32(a)+68)) = 8
		g = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		h = g | int32(uint32(base.I32_wrap_i64(int64(514)))>>3)&32 | 1
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(h)
		i = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		j = *(*int32)(unsafe.Add(b, uint32(a)+64))
		k = i&254 | base.B2i32(j == 4)
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(k)
		c = a
	} else {
		c = 0
	}
	return c
}
func Fn17299(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, e, f, g, h, i, j, k, c int32
	a = Fn15839(m, 384, 8978565, 58)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if a != 0 {
		e = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		f = e | 64
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(f)
		*(*int32)(unsafe.Add(b, uint32(a)+112)) = 0
		*(*int32)(unsafe.Add(b, uint32(a)+56)) = 65538
		*(*int32)(unsafe.Add(b, uint32(a)+64)) = 4
		*(*int32)(unsafe.Add(b, uint32(a)+60)) = 16
		*(*int32)(unsafe.Add(b, uint32(a)+68)) = 8
		g = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		h = g | int32(uint32(base.I32_wrap_i64(int64(514)))>>3)&32 | 1
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(h)
		i = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		j = *(*int32)(unsafe.Add(b, uint32(a)+64))
		k = i&254 | base.B2i32(j == 4)
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(k)
		c = a
	} else {
		c = 0
	}
	return c
}
func Fn17319(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, b, g, h, i, j, d, k int32
	c = 0
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < c {
		goto b
	}
	b = Fn15838(m, 408, 8987655, 35)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	d = c
d:
	k = m.G0
	m.G0 = k + 32
	return d
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.T0[i].(func(*base.Module, int32, int32))(m, b, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = b
	goto d
}
func Fn17347(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, b, aJ, bz, bA, N, aK, Q, aL, aq, bB, D, y, P, s, bC int32
	var R, S, t, bD, T, bE, U, bF, V, bG, aM, bH, aN, aO, ar, bI int32
	var z, bJ, W, bK, bL, bM, bN, aP, aQ, bO, aR, aS, as, bP, A, bQ int32
	var X, bR, bS, bT, bU, aT, aU, aV, bV, aW, aX, at, bW, B, bX, Y int32
	var bY, bZ, b0, b1, aY, au, aZ, a0, a1, av, a2, a3, aw, ax, b2, ay int32
	var a4, a5, Z, a6, az, a7, aA, a8, a9, aa, aB, e, aC, f, aD, g int32
	var d, h, i, j, k, l, n, b3, ab, E, c, b4, F, b5, G, b6 int32
	var H, I, b7, ba, b8, ac, b9, ca, cb, cc, bb, bc, cd, ad, ce, cf int32
	var cg, ch, bd, aE, ae, af, J, ci, ag, cj, ck, cl, cm, be, bf, bg int32
	var bh, bi, bj, o, bk, bl, bm, bn, p, q, r, cn, ah, co, cp, cq int32
	var cr, bo, cs, ai, ct, cu, cv, cw, bp, bq, cx, aj, cy, cz, cA, cB int32
	var br, bs, cC, ak, cD, cE, cF, cG, bt, aF, bu, bv, bw, u, al, aG int32
	var bx, v, by, w, x, K, L, am, an, ao, ap, aH, O, cH, cI, cJ int32
	var cK, cL int32
	var aI int64
	_ = b2
	C = l2 << 3
	b = l0 + 112
	aJ = 0
	bz = base.I32_div_s(C+256, int32(32))
	if l1 == aJ {
		goto a
	}
	if b == 0 {
		goto a
	}
	if C == 128 {
		goto b
	}
	if C == 256 {
		goto b
	}
	if C != 192 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bz
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	N = 16
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	Q = 24
	aL = bA<<(uint(N)%32) | aK<<(uint(Q)%32)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	D = 8
	y = aL | (aq | bB<<(uint(D)%32))
	P = 2
	s = int32(uint32(C-128) >> (uint(P) % 32))
	bC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[142])))
	R = y ^ bC
	S = 14
	t = 1020
	bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(S)%32))&t)+uint32(_consts[143])))
	T = 22
	bE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(T)%32))&t)+uint32(_consts[144])))
	U = 6
	bF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(U)%32))&t)+uint32(_consts[145])))
	V = 255
	bG = *(*int32)(unsafe.Add(a, uint32(R&V<<(uint(P)%32))+uint32(_consts[146])))
	aM = bD ^ bE ^ bF ^ bG
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	aO = bH<<(uint(N)%32) | aN<<(uint(Q)%32)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	z = aO | (ar | bI<<(uint(D)%32))
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[147])))
	W = z ^ bJ
	bK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(S)%32))&t)+uint32(_consts[143])))
	bL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(T)%32))&t)+uint32(_consts[144])))
	bM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(U)%32))&t)+uint32(_consts[145])))
	bN = *(*int32)(unsafe.Add(a, uint32(W&V<<(uint(P)%32))+uint32(_consts[146])))
	aP = bK ^ bL ^ bM ^ bN
	aQ = aM ^ aP
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aS = bO<<(uint(N)%32) | aR<<(uint(Q)%32)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	A = aS | (as | bP<<(uint(D)%32))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[148])))
	X = A ^ bQ
	bR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(S)%32))&t)+uint32(_consts[143])))
	bS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(T)%32))&t)+uint32(_consts[144])))
	bT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(U)%32))&t)+uint32(_consts[145])))
	bU = *(*int32)(unsafe.Add(a, uint32(X&V<<(uint(P)%32))+uint32(_consts[146])))
	aT = bR ^ bS ^ bT ^ bU
	aU = aQ ^ aT
	aV = -16711936
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	aX = bV<<(uint(N)%32) | aW<<(uint(Q)%32)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	B = aX | (at | bW<<(uint(D)%32))
	bX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[149])))
	Y = B ^ bX
	bY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(S)%32))&t)+uint32(_consts[143])))
	bZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(T)%32))&t)+uint32(_consts[144])))
	b0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(U)%32))&t)+uint32(_consts[145])))
	b1 = *(*int32)(unsafe.Add(a, uint32(Y&V<<(uint(P)%32))+uint32(_consts[146])))
	aY = bY ^ bZ ^ b0 ^ b1 ^ aP
	au = aY ^ aT
	aZ = base.I32_rotl(aQ^au, N)
	a0 = aU<<(uint(D)%32)&aV | int32(uint32(aU)>>(uint(D)%32))&16711935 ^ aZ
	a1 = a0 ^ au
	av = aY ^ aM
	a2 = int32(uint32((av^base.I32_rotr(av, N))&aV)>>(uint(D)%32)) ^ base.I32_rotr(av, D)
	a3 = aZ ^ a2
	aw = a1 ^ a3
	ax = a0 ^ a2
	b2 = base.B2i32(uint32(C) < 129)
	if uint32(C) < 129 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a4 = 16
	a5 = -16711936
	Z = 8
	a6 = int32(uint32((ay^base.I32_rotr(ay, a4))&a5)>>(uint(Z)%32)) ^ base.I32_rotr(ay, Z)
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a7 = int32(uint32((az^base.I32_rotr(az, a4))&a5)>>(uint(Z)%32)) ^ base.I32_rotr(az, Z)
	if uint32(C) < 193 {
		e = aw
		aC = a7
		f = ax
		aD = a6
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a8 = 16
	a9 = -16711936
	aa = 8
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	e = int32(uint32((aB^base.I32_rotr(aB, a8))&a9)>>(uint(aa)%32)) ^ base.I32_rotr(aB, aa) ^ aw
	aC = a7
	f = int32(uint32((aA^base.I32_rotr(aA, a8))&a9)>>(uint(aa)%32)) ^ base.I32_rotr(aA, aa) ^ ax
	aD = a6
c:
	g = 31
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e<<(uint(g)%32) | int32(uint32(f)>>(uint(d)%32)) ^ z
	h = 29
	i = 3
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e<<(uint(h)%32) | int32(uint32(f)>>(uint(i)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e<<(uint(d)%32) | int32(uint32(f)>>(uint(g)%32)) ^ y
	j = 13
	k = 19
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e<<(uint(j)%32) | int32(uint32(f)>>(uint(k)%32)) ^ y
	l = aC ^ a1
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f<<(uint(g)%32) | int32(uint32(l)>>(uint(d)%32)) ^ y
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f<<(uint(h)%32) | int32(uint32(l)>>(uint(i)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f<<(uint(d)%32) | int32(uint32(l)>>(uint(g)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b))) = f<<(uint(j)%32) | int32(uint32(l)>>(uint(k)%32)) ^ A
	n = aD ^ au ^ a3
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n<<(uint(g)%32) | int32(uint32(e)>>(uint(d)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l<<(uint(g)%32) | int32(uint32(n)>>(uint(d)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l<<(uint(h)%32) | int32(uint32(n)>>(uint(i)%32)) ^ y
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = n<<(uint(h)%32) | int32(uint32(e)>>(uint(i)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n<<(uint(d)%32) | int32(uint32(e)>>(uint(g)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l<<(uint(d)%32) | int32(uint32(n)>>(uint(g)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n<<(uint(j)%32) | int32(uint32(e)>>(uint(k)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l<<(uint(j)%32) | int32(uint32(n)>>(uint(k)%32)) ^ B
	b3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[150])))
	ab = b3 ^ f
	E = 14
	c = 1020
	b4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(E)%32))&c)+uint32(_consts[146])))
	F = 22
	b5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(F)%32))&c)+uint32(_consts[145])))
	G = 6
	b6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(G)%32))&c)+uint32(_consts[144])))
	H = 255
	I = 2
	b7 = *(*int32)(unsafe.Add(a, uint32(ab&H<<(uint(I)%32))+uint32(_consts[143])))
	ba = b4 ^ b5 ^ b6 ^ b7
	b8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[151])))
	ac = b8 ^ e
	b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(E)%32))&c)+uint32(_consts[146])))
	ca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(F)%32))&c)+uint32(_consts[145])))
	cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(G)%32))&c)+uint32(_consts[144])))
	cc = *(*int32)(unsafe.Add(a, uint32(ac&H<<(uint(I)%32))+uint32(_consts[143])))
	bb = b9 ^ ca ^ cb ^ cc
	bc = ba ^ bb
	cd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[152])))
	ad = cd ^ l
	ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(E)%32))&c)+uint32(_consts[146])))
	cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(F)%32))&c)+uint32(_consts[145])))
	cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(G)%32))&c)+uint32(_consts[144])))
	ch = *(*int32)(unsafe.Add(a, uint32(ad&H<<(uint(I)%32))+uint32(_consts[143])))
	bd = ce ^ cf ^ cg ^ ch
	aE = bc ^ bd
	ae = 16
	af = -16711936
	J = 8
	ci = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[153])))
	ag = ci ^ n
	cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(E)%32))&c)+uint32(_consts[146])))
	ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(F)%32))&c)+uint32(_consts[145])))
	cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(G)%32))&c)+uint32(_consts[144])))
	cm = *(*int32)(unsafe.Add(a, uint32(ag&H<<(uint(I)%32))+uint32(_consts[143])))
	be = cj ^ ck ^ cl ^ cm ^ bb
	bf = be ^ bd
	bg = bc ^ bf
	bh = int32(uint32((aE^base.I32_rotr(aE, ae))&af)>>(uint(J)%32)) ^ base.I32_rotr(aE, J) ^ bg
	bi = base.I32_rotl(bf, ae)
	bj = bh ^ bi
	o = bj ^ A
	bk = ba ^ be
	bl = 16711935
	bm = bk<<(uint(J)%32)&af | int32(uint32(bk)>>(uint(J)%32))&bl
	bn = bm ^ bg
	p = bn ^ (bi ^ B)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = o<<(uint(h)%32) | int32(uint32(p)>>(uint(i)%32)) ^ f
	q = bh ^ y ^ bm
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = q<<(uint(h)%32) | int32(uint32(o)>>(uint(i)%32)) ^ e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o<<(uint(d)%32) | int32(uint32(p)>>(uint(g)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q<<(uint(d)%32) | int32(uint32(o)>>(uint(g)%32)) ^ l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o<<(uint(j)%32) | int32(uint32(p)>>(uint(k)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q<<(uint(j)%32) | int32(uint32(o)>>(uint(k)%32)) ^ l
	r = z ^ bj ^ bn
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = r<<(uint(h)%32) | int32(uint32(q)>>(uint(i)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = p<<(uint(h)%32) | int32(uint32(r)>>(uint(i)%32)) ^ l
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r<<(uint(d)%32) | int32(uint32(q)>>(uint(g)%32)) ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p<<(uint(d)%32) | int32(uint32(r)>>(uint(g)%32)) ^ e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r<<(uint(j)%32) | int32(uint32(q)>>(uint(k)%32)) ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p<<(uint(j)%32) | int32(uint32(r)>>(uint(k)%32)) ^ e
	cn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[154])))
	ah = q ^ cn
	co = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(E)%32))&c)+uint32(_consts[143])))
	cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(F)%32))&c)+uint32(_consts[144])))
	cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(G)%32))&c)+uint32(_consts[145])))
	cr = *(*int32)(unsafe.Add(a, uint32(ah&H<<(uint(I)%32))+uint32(_consts[146])))
	bo = co ^ cp ^ cq ^ cr
	cs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[155])))
	ai = r ^ cs
	ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(E)%32))&c)+uint32(_consts[143])))
	cu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(F)%32))&c)+uint32(_consts[144])))
	cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(G)%32))&c)+uint32(_consts[145])))
	cw = *(*int32)(unsafe.Add(a, uint32(ai&H<<(uint(I)%32))+uint32(_consts[146])))
	bp = ct ^ cu ^ cv ^ cw
	bq = bo ^ bp
	cx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[156])))
	aj = o ^ cx
	cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(E)%32))&c)+uint32(_consts[143])))
	cz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(F)%32))&c)+uint32(_consts[144])))
	cA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(G)%32))&c)+uint32(_consts[145])))
	cB = *(*int32)(unsafe.Add(a, uint32(aj&H<<(uint(I)%32))+uint32(_consts[146])))
	br = cy ^ cz ^ cA ^ cB
	bs = bq ^ br
	cC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[157])))
	ak = p ^ cC
	cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(E)%32))&c)+uint32(_consts[143])))
	cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(F)%32))&c)+uint32(_consts[144])))
	cF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(G)%32))&c)+uint32(_consts[145])))
	cG = *(*int32)(unsafe.Add(a, uint32(ak&H<<(uint(I)%32))+uint32(_consts[146])))
	bt = cD ^ cE ^ cF ^ cG ^ bp
	aF = bt ^ br
	bu = base.I32_rotl(bq^aF, ae)
	bv = bs<<(uint(J)%32)&af | int32(uint32(bs)>>(uint(J)%32))&bl ^ bu
	bw = bv ^ aF
	u = bw ^ l
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = u ^ (at<<(uint(h)%32) | int32(uint32(z)>>(uint(i)%32)))
	al = 7
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u ^ (y<<(uint(d)%32) | int32(uint32(aR)>>(uint(al)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u ^ (y<<(uint(j)%32) | int32(uint32(aS)>>(uint(k)%32)))
	aG = bo ^ bt
	bx = int32(uint32((aG^base.I32_rotr(aG, ae))&af)>>(uint(J)%32)) ^ base.I32_rotr(aG, J)
	v = bv ^ (bx ^ f)
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = v ^ (as<<(uint(h)%32) | int32(uint32(B)>>(uint(i)%32)))
	by = bx ^ bu
	w = by ^ (n ^ aF)
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = w ^ (ar<<(uint(h)%32) | int32(uint32(y)>>(uint(i)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v ^ (z<<(uint(d)%32) | int32(uint32(aK)>>(uint(al)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w ^ (A<<(uint(d)%32) | int32(uint32(aW)>>(uint(al)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v ^ (z<<(uint(j)%32) | int32(uint32(aL)>>(uint(k)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w ^ (A<<(uint(j)%32) | int32(uint32(aX)>>(uint(k)%32)))
	x = e ^ by ^ bw
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = x ^ (aq<<(uint(h)%32) | int32(uint32(A)>>(uint(i)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x ^ (B<<(uint(d)%32) | int32(uint32(aN)>>(uint(al)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x ^ (B<<(uint(j)%32) | int32(uint32(aO)>>(uint(k)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = u<<(uint(h)%32) | int32(uint32(w)>>(uint(i)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = v<<(uint(h)%32) | int32(uint32(u)>>(uint(i)%32)) ^ r
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u<<(uint(d)%32) | int32(uint32(w)>>(uint(g)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v<<(uint(d)%32) | int32(uint32(u)>>(uint(g)%32)) ^ o
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u<<(uint(j)%32) | int32(uint32(w)>>(uint(k)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v<<(uint(j)%32) | int32(uint32(u)>>(uint(k)%32)) ^ o
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = x<<(uint(h)%32) | int32(uint32(v)>>(uint(i)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = w<<(uint(h)%32) | int32(uint32(x)>>(uint(i)%32)) ^ o
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x<<(uint(d)%32) | int32(uint32(v)>>(uint(g)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w<<(uint(d)%32) | int32(uint32(x)>>(uint(g)%32)) ^ r
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x<<(uint(j)%32) | int32(uint32(v)>>(uint(k)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w<<(uint(j)%32) | int32(uint32(x)>>(uint(k)%32)) ^ r
	if uint32(C) < 129 {
		goto a
	}
	K = 31
	L = 1
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = v<<(uint(K)%32) | int32(uint32(u)>>(uint(L)%32)) ^ q
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = x<<(uint(K)%32) | int32(uint32(v)>>(uint(L)%32)) ^ r
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = w<<(uint(K)%32) | int32(uint32(x)>>(uint(L)%32)) ^ p
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = u<<(uint(K)%32) | int32(uint32(w)>>(uint(L)%32)) ^ o
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = q<<(uint(K)%32) | int32(uint32(o)>>(uint(L)%32)) ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = r<<(uint(K)%32) | int32(uint32(q)>>(uint(L)%32)) ^ e
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = p<<(uint(K)%32) | int32(uint32(r)>>(uint(L)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = o<<(uint(K)%32) | int32(uint32(p)>>(uint(L)%32)) ^ l
	if uint32(C) < 193 {
		goto a
	}
	am = 19
	an = 13
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = f<<(uint(am)%32) | int32(uint32(l)>>(uint(an)%32)) ^ y
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = e<<(uint(am)%32) | int32(uint32(f)>>(uint(an)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = n<<(uint(am)%32) | int32(uint32(e)>>(uint(an)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = l<<(uint(am)%32) | int32(uint32(n)>>(uint(an)%32)) ^ A
	ao = 31
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = v ^ (aq<<(uint(ao)%32) | int32(uint32(A)>>(uint(ap)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = x ^ (ar<<(uint(ao)%32) | int32(uint32(y)>>(uint(ap)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = w ^ (at<<(uint(ao)%32) | int32(uint32(z)>>(uint(ap)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = u ^ (as<<(uint(ao)%32) | int32(uint32(B)>>(uint(ap)%32)))
a:
	aH = 56
	O = l0 + aH
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(O))) = aI
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(O)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(O)+40)) = 11111
	*(*int64)(unsafe.Add(a, uint32(O)+32)) = aI
	cJ = (cI-1)&7 | (cH<<2+aH)&aH
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(cJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	cL = cK | 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cL)
	return 1
d:
	e = aw
	aC = 0
	f = ax
	aD = aJ
	goto c
}
func Fn17358(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, b, g, h, i, j, d, k int32
	c = 0
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < c {
		goto b
	}
	b = Fn15838(m, 408, 8987703, 41)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	d = c
d:
	k = m.G0
	m.G0 = k + 32
	return d
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.T0[i].(func(*base.Module, int32, int32))(m, b, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = b
	goto d
}
func Fn17426(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, w, f, x, l, n, y, o, c, g, z, h, A, p, q int32
	var B, r, d, i, C, j, D, s, t, E, u, k, F, v int32
	b = l0
	e = 9201252
b:
	w = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	f = Fn15801(m, w)
	a = m.M
	x = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	l = Fn15801(m, x)
	a = m.M
	if f != l {
		o = l
		goto c
	}
	n = 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if y != 0 {
		b = b + n
		e = e + n
		goto b
	}
	o = f
c:
	if f-o == 0 {
		k = 23626352
		goto a
	}
	c = l0
	g = 9190082
d:
	z = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	h = Fn15801(m, z)
	a = m.M
	A = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	p = Fn15801(m, A)
	a = m.M
	if h != p {
		r = p
		goto e
	}
	q = 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if B != 0 {
		c = c + q
		g = g + q
		goto d
	}
	r = h
e:
	if h-r == 0 {
		k = 23626360
		goto a
	}
	d = l0
	i = 9185971
f:
	C = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	j = Fn15801(m, C)
	a = m.M
	D = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	s = Fn15801(m, D)
	a = m.M
	if j != s {
		u = s
		goto g
	}
	t = 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if E != 0 {
		d = d + t
		i = i + t
		goto f
	}
	u = j
g:
	if j-u != 0 {
		v = -1
		goto h
	}
	k = 23626368
a:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	v = F
h:
	return v
}
func Fn17440(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, b, g, h, i, j, d, k int32
	c = 0
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < c {
		goto b
	}
	b = Fn15838(m, 256, 8988137, 35)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	d = c
d:
	k = m.G0
	m.G0 = k + 32
	return d
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.T0[i].(func(*base.Module, int32, int32))(m, b, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = b
	goto d
}
func Fn17456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, O, P, G, H, v, j, k, e, w, x, y, g, h, l, z int32
	var I, J, n, Q, o, c, b, R, f, S, d, T, U, A, p, q int32
	var i, K, V, r, W, X, Y, Z, B, s, aa, t, ab, ac, ad, ae int32
	var C, D, af, u, ag, ah, ai, aj, E, L, N int32
	F = l0 + 128
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = F
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if O&2 == 0 {
		P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if uint32(P-1) < 2 {
			G = 11255
		} else {
			G = 11247
		}
		H = G
	} else {
		H = 11247
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = 16
	k = -16711936
	e = 8
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = 0
	h = int32(uint32((v^base.I32_rotr(v, j))&k)>>(uint(e)%32)) ^ base.I32_rotr(v, e) ^ -1301273892
	l = int32(uint32((w^base.I32_rotr(w, j))&k)>>(uint(e)%32)) ^ base.I32_rotr(w, e) ^ 1736282519
	z = int32(uint32((x^base.I32_rotr(x, j))&k)>>(uint(e)%32)) ^ base.I32_rotr(x, e) ^ 1453994832
	I = int32(uint32((y^base.I32_rotr(y, j))&k)>>(uint(e)%32)) ^ base.I32_rotr(y, e) ^ -1548633402
	J = -4
	for {
		n = g + F
		Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[158])))
		o = h ^ Q ^ l ^ z
		c = 16
		b = 255
		R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(c)%32))&b)+uint32(_consts[159]))))
		f = 24
		S = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(f)%32)))+uint32(_consts[159]))))
		d = 8
		T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(d)%32))&b)+uint32(_consts[159]))))
		U = int32(*(*uint8)(unsafe.Add(a, uint32(o&b)+uint32(_consts[159]))))
		A = R<<(uint(c)%32) | S<<(uint(f)%32) | T<<(uint(d)%32) | U
		p = 13
		q = 23
		i = I ^ base.I32_rotl(A, p) ^ base.I32_rotl(A, q) ^ A
		*(*int32)(unsafe.Add(a, uint32(n))) = i
		K = 4
		V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[160])))
		r = h ^ V ^ l ^ i
		W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(c)%32))&b)+uint32(_consts[159]))))
		X = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(f)%32)))+uint32(_consts[159]))))
		Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(d)%32))&b)+uint32(_consts[159]))))
		Z = int32(*(*uint8)(unsafe.Add(a, uint32(r&b)+uint32(_consts[159]))))
		B = W<<(uint(c)%32) | X<<(uint(f)%32) | Y<<(uint(d)%32) | Z
		s = base.I32_rotl(B, p) ^ base.I32_rotl(B, q) ^ z ^ B
		*(*int32)(unsafe.Add(a, uint32(n+K))) = s
		aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[161])))
		t = h ^ aa ^ i ^ s
		ab = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(c)%32))&b)+uint32(_consts[159]))))
		ac = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(f)%32)))+uint32(_consts[159]))))
		ad = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(d)%32))&b)+uint32(_consts[159]))))
		ae = int32(*(*uint8)(unsafe.Add(a, uint32(t&b)+uint32(_consts[159]))))
		C = ab<<(uint(c)%32) | ac<<(uint(f)%32) | ad<<(uint(d)%32) | ae
		D = base.I32_rotl(C, p) ^ base.I32_rotl(C, q) ^ l ^ C
		*(*int32)(unsafe.Add(a, uint32(n+d))) = D
		af = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[162])))
		u = i ^ af ^ s ^ D
		ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(c)%32))&b)+uint32(_consts[159]))))
		ah = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(f)%32)))+uint32(_consts[159]))))
		ai = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(d)%32))&b)+uint32(_consts[159]))))
		aj = int32(*(*uint8)(unsafe.Add(a, uint32(u&b)+uint32(_consts[159]))))
		E = ag<<(uint(c)%32) | ah<<(uint(f)%32) | ai<<(uint(d)%32) | aj
		L = base.I32_rotl(E, p) ^ base.I32_rotl(E, q) ^ h ^ E
		*(*int32)(unsafe.Add(a, uint32(n+12))) = L
		N = J + K
		if uint32(N) < 28 {
			g = g + c
			h = L
			l = D
			z = s
			I = i
			J = N
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = H
	return 1
}
func Fn17477(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, b, g, h, i, j, d, k int32
	c = 0
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < c {
		goto b
	}
	b = Fn15838(m, 520, 8979257, 47)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	d = c
d:
	k = m.G0
	m.G0 = k + 32
	return d
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.T0[i].(func(*base.Module, int32, int32))(m, b, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = b
	goto d
}
func Fn17564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, b int32
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = 6
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = -4294967284
	*(*int32)(unsafe.Add(a, uint32(l1)+204)) = l3
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = int32(uint32(l2) >> 3)
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	d = c | 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+52)) = uint8(d)
	if l0 == 0 {
		b = 0
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		b = e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = b
	return
}
func Fn17575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c int32
	if uint32(l3) < uint32(l5) {
		goto b
	}
	g = Fn17573(m, l0, l1, l2, l4, l5)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
	c = 0
d:
	return c
b:
	Fn14959(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn14960(m, 8980292, 397, 8607084)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 106, b, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return 0
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l5
	c = 1
	goto d
}
func Fn17579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	if l3 == 0 {
		goto b
	}
	if uint32(l3) < uint32(b) {
		goto c
	}
	g = Fn17604(m, l1, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
b:
	return 1
c:
	Fn14959(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn14960(m, 8974421, 192, 8717140)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 57, 218, c, c)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return 0
	}
a:
	return 0
}
func Fn17590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	if l3 == 0 {
		goto b
	}
	if uint32(l3) < uint32(b) {
		goto c
	}
	g = Fn17600(m, l1, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
b:
	return 1
c:
	Fn14959(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn14960(m, 8974421, 193, 8717166)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 57, 218, c, c)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return 0
	}
a:
	return 0
}
func Fn17596(m *base.Module, l0 int32) {
	a := m.M
	var b int64
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 16842816
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	return
}
func Fn17647(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, f, e, g, k, h, i, b, l, n, o, p, q, c int32
	if l0 == 0 {
		goto c
	}
	d = 1
	if l1 == 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 0 {
		c = d
		goto a
	}
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f == 0 {
		goto b
	}
	e = l1
	g = f
d:
	k = Fn27948(m, 8531833, g)
	a = m.M
	if k == 0 {
		goto e
	}
	h = e + 20
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i != 0 {
		e = h
		g = i
		goto d
	}
b:
	b = 0
f:
	if b == 0 {
		c = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l != 5 {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = Fn17638(m, l0, n, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	c = p
a:
	return c
c:
	return 0
e:
	b = e
	goto f
g:
	return 0
}
func Fn17689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var a, d, e, f, g, b int32
	a = 0
	if l1 == a {
		goto c
	}
	if l3 == 0 {
		goto b
	}
	if uint32(l3) < 64 {
		b = a
		goto a
	}
	d = *(*int32)(unsafe.Add(c, uint32(l0)+356))
	if d != 0 {
		b = a
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	f = Fn17682(m, e, l1)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	if f == 0 {
		b = a
		goto a
	}
b:
	*(*int32)(unsafe.Add(c, uint32(l2))) = 64
	b = 1
a:
	return b
c:
	if l2 != 0 {
		goto b
	}
	b = a
	goto a
d:
	return 0
}
func Fn17788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, i, c, j int32
	b = 0
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < b {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if f != 2 {
		goto b
	}
	c = b
c:
	j = m.G0
	m.G0 = j + 32
	return c
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+396)) = 3
		c = h
		goto c
	}
	return 0
}
func Fn17828(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, c, g, d int32
	var h int64
	a = Fn15839(m, 400, 8974375, 767)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		f = 31
		c = 0
		base.MemoryFill(m, a, c, int32(200))
		*(*int32)(unsafe.Add(b, uint32(a)+396)) = c
		*(*int32)(unsafe.Add(b, uint32(a)+376)) = c
		*(*uint8)(unsafe.Add(b, uint32(a)+380)) = uint8(f)
		*(*int32)(unsafe.Add(b, uint32(a)+368)) = 168
		*(*int32)(unsafe.Add(b, uint32(a)+372)) = c
		*(*int32)(unsafe.Add(b, uint32(a)+372)) = -1
		h = *(*int64)(unsafe.Add(b, _consts[163]))
		*(*int64)(unsafe.Add(b, uint32(a)+384)) = h
		g = *(*int32)(unsafe.Add(b, _consts[164]))
		*(*int32)(unsafe.Add(b, uint32(a)+392)) = g
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn17838(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, c, g, d int32
	var h int64
	a = Fn15839(m, 400, 8974375, 769)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		f = 31
		c = 0
		base.MemoryFill(m, a, c, int32(200))
		*(*int32)(unsafe.Add(b, uint32(a)+396)) = c
		*(*int32)(unsafe.Add(b, uint32(a)+376)) = c
		*(*uint8)(unsafe.Add(b, uint32(a)+380)) = uint8(f)
		*(*int32)(unsafe.Add(b, uint32(a)+368)) = 136
		*(*int32)(unsafe.Add(b, uint32(a)+372)) = c
		*(*int32)(unsafe.Add(b, uint32(a)+372)) = -1
		h = *(*int64)(unsafe.Add(b, _consts[163]))
		*(*int64)(unsafe.Add(b, uint32(a)+384)) = h
		g = *(*int32)(unsafe.Add(b, _consts[164]))
		*(*int32)(unsafe.Add(b, uint32(a)+392)) = g
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn17842(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, c, g, d int32
	var h int64
	a = Fn15839(m, 400, 8974375, 771)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		f = 4
		c = 0
		base.MemoryFill(m, a, c, int32(200))
		*(*int32)(unsafe.Add(b, uint32(a)+396)) = c
		*(*int32)(unsafe.Add(b, uint32(a)+376)) = c
		*(*uint8)(unsafe.Add(b, uint32(a)+380)) = uint8(f)
		*(*int32)(unsafe.Add(b, uint32(a)+368)) = 168
		*(*int32)(unsafe.Add(b, uint32(a)+372)) = 32
		g = *(*int32)(unsafe.Add(b, _consts[164]))
		*(*int32)(unsafe.Add(b, uint32(a)+392)) = g
		h = *(*int64)(unsafe.Add(b, _consts[163]))
		*(*int64)(unsafe.Add(b, uint32(a)+384)) = h
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn17846(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, c, g, d int32
	var h int64
	a = Fn15839(m, 400, 8974375, 773)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		f = 4
		c = 0
		base.MemoryFill(m, a, c, int32(200))
		*(*int32)(unsafe.Add(b, uint32(a)+396)) = c
		*(*int32)(unsafe.Add(b, uint32(a)+376)) = c
		*(*uint8)(unsafe.Add(b, uint32(a)+380)) = uint8(f)
		*(*int32)(unsafe.Add(b, uint32(a)+368)) = 136
		*(*int32)(unsafe.Add(b, uint32(a)+372)) = 64
		g = *(*int32)(unsafe.Add(b, _consts[164]))
		*(*int32)(unsafe.Add(b, uint32(a)+392)) = g
		h = *(*int64)(unsafe.Add(b, _consts[163]))
		*(*int64)(unsafe.Add(b, uint32(a)+384)) = h
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn17857(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	base.MemoryFill(m, l0+32, int32(0), int32(76))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = -5693941571891892659
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 1599121648331468988
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -2699338429197172009
	*(*int64)(unsafe.Add(a, uint32(l0))) = 5266030373879420527
	return 1
}
func Fn17878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, e, c, b, f, g, h, i, j, k, l int32
	_, _, _ = g, i, k
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+144))
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, b, f, int32(400))
	g = Fn17787(m, b, l3, 32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn17787(m, b, l2, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn17788(m, b, l4, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return 1
	}
a:
	return 0
}
func Fn17880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, i, j, k, l int32
	_, _, _ = g, i, k
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+144))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, b, f, int32(400))
	g = Fn17787(m, b, l2, 32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn17787(m, b, l3, l4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn17788(m, b, l5, e)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return 1
	}
a:
	return 0
}
func Fn17886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, e, c, b, f, g, h, i, j int32
	_, _, _ = g, h, i
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+144))
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, b, f, int32(112))
	g = Fn17712(m, b, l3, 22)
	a = m.M
	h = Fn17712(m, b, l2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	i = Fn17714(m, l4, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	return 1
}
func Fn17888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j int32
	_, _, _ = d, e, i
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, b, c, int32(112))
	d = Fn17712(m, b, l2, 22)
	a = m.M
	e = Fn17712(m, b, l3, l4)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+144))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	i = Fn17714(m, l5, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	return 1
}
func Fn17900(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	Fn15841(m, b, 8972980, 25)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	Fn15012(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	Fn15012(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	Fn15498(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+156)) = 0
	Fn15844(m, l0, 64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15841(m, l0, 8972980, 130)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto c
	}
a:
	return
}
func Fn18037(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, f, g, h, i, j, k, b int32
	c = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d = e & 61440
	if d != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+260))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i != 6 {
		b = c
		goto a
	}
c:
	j = Fn16394(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	b = base.B2i32(j != 0)
a:
	return b
b:
	if d != 4096 {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+260))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g == 912 {
		goto c
	}
	b = c
	goto a
d:
	return 0
}
func Fn18049(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = int32(uint32(l0+7) >> 3)
	if l1 != 0 {
		if l2 != 0 {
			return a*3 + 44
		}
		return a<<1 - -64
	}
	if l2 != 0 {
		return a + 4
	}
	b = 4
	return int32(uint32(l0+15)>>(uint(b)%32))*5 + a<<1 + b
}
func Fn18410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17066(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn18411(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14230(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8974891, 709, 8854816)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17066(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn18411(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14230(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8974891, 710, 8854598)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17066(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn18416(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14230(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8974891, 716, 8855014)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17066(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn18416(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14230(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8974891, 718, 8855248)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17066(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn18420(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14230(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8974891, 721, 8855080)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17066(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn18420(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14230(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8974891, 722, 8855140)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17066(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn18420(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14230(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8974891, 723, 8855061)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17066(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn18420(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14230(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8974891, 724, 8855123)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17066(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn18474(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14230(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8974891, 728, 8855264)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17066(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn18474(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14230(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8974891, 729, 8855100)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17066(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn18474(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14230(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8974891, 730, 8855224)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17066(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn18434(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14230(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8974891, 732, 8855029)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17066(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn18434(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14230(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8974891, 733, 8854614)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17066(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn18473(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14230(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8974891, 736, 8855202)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17066(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn18473(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14230(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8974891, 737, 8855180)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17066(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn18473(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14230(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8974891, 738, 8855158)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17066(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn17907(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14230(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8974891, 742, 8854664)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17066(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn17907(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14230(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8974891, 743, 8854862)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17066(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn17907(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14230(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8974891, 744, 8854786)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17066(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn17907(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14230(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8974891, 745, 8854984)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17066(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn17907(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14230(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8974891, 746, 8854725)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17066(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn17907(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14230(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8974891, 747, 8854923)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17066(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn17907(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14230(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8974891, 748, 8854633)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17066(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn17907(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14230(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8974891, 749, 8854831)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17066(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn17907(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14230(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8974891, 750, 8854755)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17066(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn17907(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14230(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8974891, 751, 8854953)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17066(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn17907(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14230(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8974891, 752, 8854694)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17066(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn17907(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14230(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8974891, 753, 8854892)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18481(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn15841(m, b, 8982879, 289)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15176(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15176(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15012(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15843(m, j, k, 8982879, 293)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15841(m, l0, 8982879, 295)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
a:
	return
}
func Fn18487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, d, f, g, h, i, c int32
	b = 0
	if l1 == b {
		c = b
		goto a
	}
	if l0 == 0 {
		c = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == 0 {
		c = b
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d + 1
	if base.B2i32(0 < d) == 0 {
		c = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn14757(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	h = Fn18488(m, l0, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	c = h
a:
	return c
b:
	return 0
}
func Fn18604(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, f, d, a, g, e int32
	c = 0
	if l0 == c {
		d = 0
	} else {
		f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		d = f
	}
	a = Fn15839(m, 64, 8975237, 68)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if a != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = 1074790400
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = 8
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = 1048576
		*(*int32)(unsafe.Add(b, uint32(a))) = d
		e = a
	} else {
		e = c
	}
	return e
}
func Fn18671(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, h, i, e, b, f, g, j, k int32
	var l int64
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == c {
		goto a
	}
	e = c
	b = d
b:
	f = e + 1
	g = int32(uint32(b) >> 8)
	if g != 0 {
		e = f
		b = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	l = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	j = Fn15882(m, l0, l, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return j
a:
	h = Fn15882(m, l0, 0, 1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return h
	}
c:
	return 0
}
func Fn18751(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Fn15841(m, b, 8975895, 872)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn15841(m, d, 8975895, 873)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15843(m, f, g, 8975895, 874)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15841(m, l0, 8975895, 875)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto c
	}
a:
	return
}
func Fn18761(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var b, c, d, g, e, f, h, i, a int32
	b = 0
	if l1&7 == b {
		a = b
		goto a
	}
	if l0 == 0 {
		a = b
		goto a
	}
	c = l1 & 3
	d = Fn15209(m, l0, l2)
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	e = 0
	f = base.B2i32(c == 0) & base.B2i32(d != e)
	if c == e {
		a = f
		goto a
	}
	if d == 0 {
		a = f
		goto a
	}
	h = Fn15210(m, l0, l2, l1&1)
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	a = base.B2i32(h != 0)
a:
	return a
b:
	return 0
}
func Fn18780(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn15841(m, b, 8976130, 713)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn15841(m, d, 8976130, 714)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15843(m, f, g, 8976130, 715)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15841(m, l0, 8976130, 716)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto c
	}
a:
	return
}
func Fn18787(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var b, c, d, g, e, f, h, i, a int32
	b = 0
	if l1&7 == b {
		a = b
		goto a
	}
	if l0 == 0 {
		a = b
		goto a
	}
	c = l1 & 3
	d = Fn15260(m, l0, l2)
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	e = 0
	f = base.B2i32(c == 0) & base.B2i32(d != e)
	if c == e {
		a = f
		goto a
	}
	if d == 0 {
		a = f
		goto a
	}
	h = Fn15267(m, l0, l2, l1&1)
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	a = base.B2i32(h != 0)
a:
	return a
b:
	return 0
}
func Fn19061(m *base.Module) int32 {
	b := m.M
	var a, e, c, f, g, d int32
	a = Fn15838(m, 136, 8986629, 59)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	d = 0
c:
	return d
a:
	return 0
b:
	c = Fn15058(m)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = c
	if c != 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+132)) = -1
		d = a
		goto c
	}
	Fn15841(m, a, 8986629, 63)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
}
func Fn19068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, c, d, h, i, j, k, b, l, n, e int32
	f = Fn19069(m, l0, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto b
	}
	e = 0
c:
	return e
a:
	return 0
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 != 0 {
		goto d
	}
	b = 0
	l = Fn19063(m, c, b, b, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = l
	goto c
d:
	d = l0 + 8
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = Fn19063(m, c, l1, l2, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn17068(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return i
}
func Fn19114(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, p, h, q, b, d, i, j, c, e, f, g, k, l int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	if l2 != 0 {
		goto d
	}
e:
	return 1
c:
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8974238, 119, 8792293)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 57, 114, h, h)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return 0
	}
a:
	return 0
d:
	b = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if d != 0 {
		goto f
	}
	e = l1
	f = l2
g:
	g = f & 15
	if 16 <= uint32(f) {
		goto h
	}
	l = e
i:
	if g != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
b:
	goto e
j:
	if g != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = g
	goto b
m:
	if l2 != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l2 + d
	goto b
f:
	i = l0 + 224
	j = i + d
	c = 16 - d
	if uint32(l2) < uint32(c) {
		goto m
	}
	if c != 0 {
		goto p
	}
q:
	Fn17418(m, b, i, 16, 1)
	a = m.M
	e = l1 + c
	f = l2 - c
	goto g
p:
	base.MemoryCopy(m, j, l1, c)
	goto q
h:
	k = f & -16
	Fn17418(m, b, e, k, 1)
	a = m.M
	l = e + k
	goto i
n:
	base.MemoryCopy(m, j, l1, l2)
	goto o
k:
	base.MemoryCopy(m, l0+224, l, g)
	goto l
}
func Fn19115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, b, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	Fn17419(m, l0+16, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	return 1
b:
	Fn14959(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn14960(m, 8974238, 139, 8717482)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 114, b, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return 0
	}
a:
	return 0
}
func Fn19194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var a, c, f, g, d, h, i, e int32
	a = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	f = Fn19187(m, c, a, l1, l2, l3, l4, a, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto b
	}
	e = a
c:
	return e
a:
	return 0
b:
	if l2|l4 == 0 {
		goto d
	}
	d = 0
	h = Fn19187(m, c, 1, l1, l2, l3, l4, d, d)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = h
	goto c
d:
	return 1
}
func Fn19205(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, c, f, b, g int32
	if l1 != 0 {
		goto b
	}
	b = Fn15839(m, 8, 8986164, 57)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	return b
b:
	Fn14959(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn14960(m, 8986164, 53, 8425134)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 57, 229, c, c)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn19222(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, e, g, h, i, d, j, b int32
	c = 1
	if l0 == 0 {
		b = c
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f != 0 {
		b = c
		goto b
	}
	e = Fn16041(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = e
	if e != 0 {
		b = c
		goto b
	}
	Fn14959(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8983139, 289, 8760536)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 57, 180, d, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = d
b:
	return b
a:
	return 0
}
func Fn19247(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	Fn15016(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	Fn15012(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	Fn15841(m, f, 8983510, 630)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15841(m, h, 8983510, 631)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15255(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15841(m, l0, 8983510, 633)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
}
func Fn19366(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, h, d, i, j, k, l, b int32
	c = 0
	e = Fn19367(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		b = c
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+76))
	if h != 2 {
		b = c
		goto b
	}
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	j = i&224 | d
	*(*uint8)(unsafe.Add(a, uint32(l0)+272)) = uint8(j)
	k = Fn19368(m, l0, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = k
b:
	return b
a:
	return 0
}
func Fn19374(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, b int32
	c = 0
	d = Fn19367(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		b = c
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if g != 2 {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = 1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	i = h&224 | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+272)) = uint8(i)
	j = Fn19368(m, l0, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = j
b:
	return b
a:
	return 0
}
func Fn19382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, b int32
	c = 0
	d = Fn19367(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		b = c
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if g != 2 {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = 3
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	i = h&224 | 13
	*(*uint8)(unsafe.Add(a, uint32(l0)+272)) = uint8(i)
	j = Fn19368(m, l0, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = j
b:
	return b
a:
	return 0
}
func Fn19383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, b int32
	c = 0
	d = Fn19367(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		b = c
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if g != 2 {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = 3
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	i = h&224 | 15
	*(*uint8)(unsafe.Add(a, uint32(l0)+272)) = uint8(i)
	j = Fn19368(m, l0, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = j
b:
	return b
a:
	return 0
}
func Fn19386(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, b int32
	c = 0
	d = Fn19367(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		b = c
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if g != 2 {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = 2
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	i = h&224 | 21
	*(*uint8)(unsafe.Add(a, uint32(l0)+272)) = uint8(i)
	j = Fn19368(m, l0, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = j
b:
	return b
a:
	return 0
}
func Fn19387(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, b int32
	c = 0
	d = Fn19367(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		b = c
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if g != 3 {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = 4
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	i = h&228 | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+272)) = uint8(i)
	j = Fn19368(m, l0, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = j
b:
	return b
a:
	return 0
}
func Fn19392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, b int32
	c = 0
	d = Fn19367(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		b = c
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if g != 3 {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = 4
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	i = h&228 | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+272)) = uint8(i)
	j = Fn19368(m, l0, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = j
b:
	return b
a:
	return 0
}
func Fn19396(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, b int32
	c = 0
	d = Fn19367(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		b = c
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if g != 3 {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = 5
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	i = h&228 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+272)) = uint8(i)
	j = Fn19368(m, l0, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = j
b:
	return b
a:
	return 0
}
func Fn19397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, b int32
	c = 0
	d = Fn19367(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		b = c
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if g != 3 {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = 5
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	i = h&228 | 11
	*(*uint8)(unsafe.Add(a, uint32(l0)+272)) = uint8(i)
	j = Fn19368(m, l0, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = j
b:
	return b
a:
	return 0
}
func Fn19589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, g, h, c, d, e, i, f int32
	a = Fn19592(m, l0, l1, l2)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	f = 0
c:
	return f
a:
	return 0
b:
	h = *(*int32)(unsafe.Add(b, uint32(a)+12))
	c = 16
	d = h - c
	if int32(1)<<(uint(d)%32)&65793 != 0 {
		goto d
	}
	e = 0
e:
	if e == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 2
	f = a
	goto c
d:
	e = base.B2i32(uint32(d) <= uint32(c))
	goto e
f:
	Fn19591(m, a)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
}
func Fn19603(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, c, h, i, j, k, l, n, b int32
	d = 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if e != 0 {
		b = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch f {
	case 0:
		goto c
	case 1:
		goto d
	default:
		b = d
	}
a:
	return b
c:
	c = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = Fn14237(m, h, 10, c, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i != 0 {
		b = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = Fn14248(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	b = base.B2i32(l != 0)
	goto a
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	return g
b:
	return 0
}
func Fn19655(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, b, g, h, i, j, d, k int32
	c = 0
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < c {
		goto b
	}
	b = Fn15838(m, 264, 8977407, 55)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	d = c
d:
	k = m.G0
	m.G0 = k + 32
	return d
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.T0[i].(func(*base.Module, int32, int32))(m, b, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = b
	goto d
}
func Fn19746(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, S, e, b, c, l, r, s, f, T, g, U, h, V, W, X int32
	var t, n, i, u, d, v, Y, w, x, y, Z, z, A, o, aa, B int32
	var C, D, ab, E, F, G, p, ac, H, I, J, ad, K, q, ae, L int32
	var N, O, af, P, Q, j, R int32
	k = l0 + 128
	S = 0
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(S)
	e = l0 + 130
	b = 4
	for {
		c = k + b
		l = 3
		r = b + l
		*(*uint8)(unsafe.Add(a, uint32(c+5))) = uint8(r)
		s = 4
		f = 2
		T = b + f
		*(*uint8)(unsafe.Add(a, uint32(c+s))) = uint8(T)
		g = 1
		U = b + g
		*(*uint8)(unsafe.Add(a, uint32(c+l))) = uint8(U)
		*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(b)
		h = b - s
		V = h + l
		*(*uint8)(unsafe.Add(a, uint32(c+g))) = uint8(V)
		W = h + f
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(W)
		X = h + g
		*(*uint8)(unsafe.Add(a, uint32(c-g))) = uint8(X)
		*(*uint8)(unsafe.Add(a, uint32(c-f))) = uint8(h)
		if r != 255 {
			b = b + 8
			continue
		}
		break
		break
	}
	t = 0
	n = t
	i = 5
	u = t
	for {
		d = k + i
		v = d - 3
		Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+n))))
		w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
		x = Y + (u + w)
		y = e + x&255
		Z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
		*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(Z)
		*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(w)
		z = d - 2
		A = n + 1
		if l2 != A {
			o = A
		} else {
			o = 0
		}
		aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1+o))))
		B = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
		C = aa + (x + B)
		D = e + C&255
		ab = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
		*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ab)
		*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(B)
		E = 1
		F = d - E
		G = o + E
		if l2 != G {
			p = G
		} else {
			p = 0
		}
		ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1+p))))
		H = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
		I = ac + (C + H)
		J = e + I&255
		ad = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
		*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ad)
		*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(H)
		K = p + 1
		if l2 != K {
			q = K
		} else {
			q = 0
		}
		ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1+q))))
		L = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		N = (ae + (L + I)) & 255
		O = e + N
		af = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(af)
		*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(L)
		P = q + 1
		if l2 != P {
			Q = P
		} else {
			Q = 0
		}
		if uint32(i-5) < 252 {
			n = Q
			i = i + 4
			u = N
			continue
		}
		break
		break
	}
	j = l0 + 392
	base.MemoryFill(m, l0+408, int32(0), int32(76))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(j))) = -1167088121787636991
	R = 92
	base.MemoryCopy(m, l0+484, j, R)
	base.MemoryCopy(m, l0+576, j, R)
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = -1
	return 1
}
func Fn19782(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c int32
	var e, f, g, h int64
	b = Fn15838(m, 32, 8974469, 56)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if b != 0 {
		e = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
		f = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
		g = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
		h = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b))) = h
		c = b
	} else {
		c = 0
	}
	return c
}
func Fn19811(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	Fn17071(m, l0+20)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15841(m, c, 8984087, 62)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15843(m, e, f, 8984087, 63)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15844(m, l0, 28)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15841(m, l0, 8984087, 73)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto c
	}
a:
	return
}
func Fn19841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn19761(m, l2, l1, l3, e, l0+32, b+12, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = h
	m.G0 = b + 16
	return 1
}
func Fn19843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	c = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn19765(m, l2, l1, l3, f, l0+32, int32(uint32(g)>>(uint(c)%32))&c, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = j
	m.G0 = b + 16
	return 1
}
func Fn19898(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, d, b, j, c, k, l int32
	var e, f, g, n, h, o, p int64
	_ = k
	i = m.G0
	d = 16
	b = i - d
	m.G0 = b
	j = m.G0
	c = j - d
	m.G0 = c
	if b != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		k = Fn27713(m, 0, 1000, c+8)
		a = m.M
		e = *(*int64)(unsafe.Add(a, uint32(c)+8))
		f = 1000000000
		g = base.I64_div_u_s(e, f)
		*(*int64)(unsafe.Add(a, uint32(b))) = g
		l = base.I32_div_u_s(base.I32_wrap_i64(e-g*f), int32(1000))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(l)
	} else {
	}
	m.G0 = c + 16
	n = *(*int64)(unsafe.Add(a, uint32(b)))
	h = 1000
	o = *(*int64)(unsafe.Add(a, uint32(b)+8))
	p = base.I64_div_s(o, h)
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_div(base.F64_convert_i64_s(n*h+p+210866760000000), float64(8.64e+07))
	m.G0 = b + 16
	return 0
}
func Fn19985(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, i, c int32
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	e = 514
	if d&e != e {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if f != 1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	return g
a:
	return c
b:
	if d&1 != 0 {
		c = b
		goto a
	}
	h = Fn19870(m, l0, 1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		c = h
		goto a
	}
	return 0
}
func Fn20068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, f, g, c, h, i, j, b int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if d == 0 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if g == 1 {
		b = 4
		goto a
	}
	c = Fn20073(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if c != 0 {
		b = c
		goto a
	}
	i = Fn20070(m, l0, l1, l2, l3, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	b = i
a:
	return b
c:
	e = Fn20070(m, l0, l1, l2, l3, 0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return e
	}
b:
	return 0
}
func Fn20115(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, h, f, g int32
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if c&512 != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		d = Fn27955(m, b)
		a = m.M
		if c&4 != 0 {
			e = b + d + 1
			h = Fn27955(m, e)
			a = m.M
			f = h + e
		} else {
			f = b + d
		}
		g = f + 1
	} else {
		g = 0
	}
	return g
}
func Fn20162(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, f, c int32
	var g int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int64)(unsafe.Add(a, uint32(b)))
	if g < l1+base.I64_extend_i32_s(l2) {
		c = 0
	} else {
		d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
		if d&2 != 0 {
			c = 0
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(b)+32))
			*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 1
			f = *(*int32)(unsafe.Add(a, uint32(b)+24))
			c = f + base.I32_wrap_i64(l1)
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	return 0
}
func Fn20169(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j int32
	_ = f
	b = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if d == 0 {
		goto b
	}
c:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if h == 5 {
		goto a
	}
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(i)
a:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(j)
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b, 1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto c
	}
	return
}
func Fn20179(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var a, c, f, d, g, e int32
	a = l0
b:
	c = *(*int32)(unsafe.Add(b, uint32(a)+32))
	if 6 < uint32(c) {
		goto a
	}
	if int32(1)<<(uint(c)%32)&97 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+20))
	if uint32(f) <= uint32(l1) {
		goto a
	}
	d = Fn19941(m, a, l1, l2, 1)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = d
a:
	e = *(*int32)(unsafe.Add(b, uint32(a)+48))
	if e != 0 {
		a = e
		goto b
	}
	return
c:
	return
}
func Fn20202(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, e, f, g, h, d, i, c, j, k int32
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	g = *(*int32)(unsafe.Add(a, uint32(f)+40))
	h = base.I32_rem_u_s(e-b, g-4)
	d = b + h
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if i < d {
		c = b
	} else {
		c = d
	}
	*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(c)
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	k = j + c - l1 + 4
	*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(k)
	return
}
func Fn20210(m *base.Module, l0 int32) {
	a := m.M
	var b, d, c, e, f, g int32
	if l0 != 0 {
		goto a
	}
b:
	return
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if d&32 != 0 {
		goto c
	}
	Fn19910(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	goto b
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	f = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = f - 1
	return
d:
	return
}
func Fn20285(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var b, j, t int64
	var u, G, H, I, e, f, k, g, J, l, n, K, L, v, w, d int32
	var o, h, x, N, y, z, O, P, Q, A, i, B, C, p, q, D int32
	var R, r, E, s, c, S, T, U, V, W, X, Y, Z, F int32
	b = l1
	if uint64(b) <= 127 {
		goto a
	}
	if uint64(b) <= 16383 {
		goto b
	}
	if uint64(b) <= 72057594037927935 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(b)
	s = base.I32_wrap_i64(b)
	c = 128
	S = int32(uint32(s)>>8) | c
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(S)
	T = int32(uint32(s)>>15) | c
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(T)
	U = int32(uint32(s)>>22) | c
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(U)
	V = base.I32_wrap_i64(int64(uint64(b)>>29)) | c
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(V)
	W = base.I32_wrap_i64(int64(uint64(b)>>36)) | c
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(W)
	X = base.I32_wrap_i64(int64(uint64(b)>>43)) | c
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(X)
	Y = base.I32_wrap_i64(int64(uint64(b)>>50)) | c
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(Y)
	Z = base.I32_wrap_i64(int64(uint64(b)>>57)) | c
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Z)
	F = 9
d:
	return F
a:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(b)
	return 1
b:
	u = base.I32_wrap_i64(b)
	G = u & 127
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(G)
	H = int32(uint32(u)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(H)
	return 2
c:
	I = m.G0
	e = I - 16
	j = b
	f = 1
	k = e + 3
	g = 0
e:
	J = base.I32_wrap_i64(j) | 128
	*(*uint8)(unsafe.Add(a, uint32(g+(e+6)))) = uint8(J)
	l = 1
	n = g + l
	t = int64(uint64(j) >> 7)
	if t != 0 {
		j = t
		f = f + l
		k = k + l
		g = n
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	L = K & 127
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(L)
	v = f & 3
	w = 0
	if 4 <= uint32(f) {
		goto f
	}
	B = g
	C = w
g:
	p = l0 + C
	q = e + 6 + B
	D = v
h:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(R)
	r = 1
	E = D - r
	if E != 0 {
		p = p + r
		q = q - r
		D = E
		goto h
	}
i:
	F = n
	goto d
f:
	d = k
	o = w
j:
	h = l0 + o
	x = 3
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d+x))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(N)
	y = 1
	z = 2
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d+z))))
	*(*uint8)(unsafe.Add(a, uint32(h+y))) = uint8(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d+y))))
	*(*uint8)(unsafe.Add(a, uint32(h+z))) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(h+x))) = uint8(Q)
	A = 4
	i = o + A
	if f&-4 != i {
		d = d - A
		o = i
		goto j
	}
	if v == 0 {
		goto i
	}
	B = i ^ -1 + n
	C = i
	goto g
}
func Fn20317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if f&2 != 0 {
		goto b
	}
a:
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(base.B2i32(l1 == 2))
	c = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(base.B2i32(l1 != c))
	d = c
c:
	return d
b:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if g != base.B2i32(l1 != 0) {
		d = 8
		goto c
	}
	goto a
	goto a
}
func Fn20405(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, c, e int64
	var f, g int32
	d = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	b = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	c = base.I64_extend_i32_u(l2)
	if uint64(d) <= uint64(b+c) {
		Fn20377(m, l0, l1, l2)
		a = m.M
		f = m.ExcPending
		if f != 0 {
			return
		}
		return
	}
	if l2 != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		base.MemoryCopy(m, g+base.I32_wrap_i64(b), l1, l2)
	} else {
	}
	e = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e + c
	return
}
func Fn20442(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d int32
	a = Fn19876(m, l0, 72)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(a)+12)) = 0
	*(*int64)(unsafe.Add(b, uint32(a))) = 17179869185
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
c:
	return a
a:
	return 0
b:
	if l1 == 0 {
		goto c
	}
	Fn19857(m, l0, l1)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return a
}
func Fn20520(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if d != 169 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn19917(m, f, 9252412, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return 0
b:
	return 0
}
func Fn20879(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, e, f, g, h, b int32
	var i, d, j int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = int32(*(*int16)(unsafe.Add(a, uint32(c)+16)))
	if 0 <= e {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b = h
c:
	if b == 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+8))
	d = i + 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	j = *(*int64)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = d
a:
	return
b:
	f = Fn20016(m, l0, 24)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		b = f
		goto c
	}
	return
}
func Fn20891(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, e, f, g, h, b, i, d, j, k int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = int32(*(*int16)(unsafe.Add(a, uint32(c)+16)))
	if 0 <= e {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b = h
c:
	if b == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = i - 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if d != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn19980(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
a:
	return
b:
	f = Fn20016(m, l0, 8)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		b = f
		goto c
	}
d:
	return
}
func Fn20894(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, e, f, g, h, b, i, j, d, k, l int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = int32(*(*int16)(unsafe.Add(a, uint32(c)+16)))
	if 0 <= e {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b = h
d:
	if b == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = Fn19992(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if d != 0 {
		goto a
	}
	Fn19997(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return
c:
	f = Fn20016(m, l0, 16)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		b = f
		goto d
	}
b:
	return
}
func Fn20945(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = 0
	base.MemoryFill(m, int32(25702384), b, int32(100))
	*(*int32)(unsafe.Add(a, _consts[165])) = 1
	*(*int32)(unsafe.Add(a, _consts[166])) = 10
	c = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[168])) = base.B2i32(c == b)
	e = *(*int32)(unsafe.Add(a, _consts[169]))
	if c != 0 {
		d = b
	} else {
		d = e
	}
	*(*int32)(unsafe.Add(a, _consts[170])) = d
	return 0
}
func Fn20968(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, d, e, f, g, h, i, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if d&4031 != 2561 {
	} else {
		e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
		if e != 112 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			g = *(*int32)(unsafe.Add(a, uint32(f)+8))
			h = *(*int32)(unsafe.Add(a, uint32(b)))
			i = Fn27948(m, h, 8581200)
			a = m.M
			if i != 0 {
			} else {
				c = *(*int32)(unsafe.Add(a, uint32(b)+8))
				if c == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(c))) = g
				}
			}
		}
	}
	return
}
func Fn21008(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h int32
	var i, j, k, b int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 3 {
		b = 0
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if d != 0 {
		goto b
	}
	if 5 <= c {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	k = *(*int64)(unsafe.Add(a, uint32(h)+24))
	b = k
a:
	*(*int64)(unsafe.Add(a, uint32(l1))) = b
	return 0
b:
	i = *(*int64)(unsafe.Add(a, uint32(d)+8))
	b = i
	goto a
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	j = Fn19906(m, e, 0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		b = j
		goto a
	}
	return 0
}
func Fn21072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, d, k int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = m.T0[g].(func(*base.Module, int32, int32, int32, int64) int32)(m, l0, b, l2, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	d = c
d:
	k = m.G0
	m.G0 = k + 32
	return d
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	i = Fn21080(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = i
	goto d
}
func Fn21160(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, h, b, i, f, g, c int32
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if e == d {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	b = e
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if h != i {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l1 == 0 {
		c = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	c = g
a:
	return c
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != 0 {
		b = f
		goto b
	}
	c = d
	goto a
}
func Fn21273(m *base.Module, l0 int32) {
	a := m.M
	var e, h, b, c, f, d, g int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		c = e
		d = h
		b = c
		f = d
		for {
			g = *(*int32)(unsafe.Add(a, uint32(b)))
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if g != 0 {
				c = g
				d = b
				b = c
				f = d
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	return
}
func Fn21276(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, g, e, f, h, i, b int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == c {
		b = c
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if g != 0 {
			b = c
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			if uint32(e) < uint32(f) {
				b = c
			} else {
				if uint32(f) < uint32(e) {
					b = 1
				} else {
					h = *(*int32)(unsafe.Add(a, uint32(d)+12))
					i = *(*int32)(unsafe.Add(a, uint32(d)+4))
					b = base.B2i32(uint32(i) <= uint32(h))
				}
			}
		}
	}
	return b
}
func Fn21288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, c, j int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	c = 56
c:
	j = m.G0
	m.G0 = j + 32
	return c
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+32))
	h = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, b, l1, l2, l3, l4, l5)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		c = h
		goto c
	}
	return 0
}
func Fn21289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, c, j int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	c = 55
c:
	j = m.G0
	m.G0 = j + 32
	return c
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+36))
	h = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, l1, l2, l3, l4)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		c = h
		goto c
	}
	return 0
}
func Fn21294(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto b
	}
c:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	b = c
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.T0[f].(func(*base.Module, int32, int32))(m, b, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[171]))
	m.T0[h].(func(*base.Module, int32))(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d != 0 {
		b = d
		goto d
	}
	goto c
a:
	return
}
func Fn21299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, c, k int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	c = 56
c:
	k = m.G0
	m.G0 = k + 32
	return c
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+36))
	i = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, f, l1, l2, l3)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		c = i
		goto c
	}
	return 0
}
func Fn21300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var e, a, c, f, g, d int32
	e = m.G0
	a = e - 16
	m.G0 = a
	if l1 != 0 {
		goto a
	}
	c = 0
b:
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
	f = Fn21283(m, l2, a+8, l3)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	d = f
e:
	m.G0 = a + 16
	return d
a:
	c = l0
	goto b
c:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 0
	d = 43
	goto e
d:
	return 0
}
func Fn21301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, c, k int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	c = 55
c:
	k = m.G0
	m.G0 = k + 32
	return c
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+32))
	i = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, b, f, l1, l2, 0, l3)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		c = i
		goto c
	}
	return 0
}
func Fn21304(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, b, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = l1
	for {
		*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
		c = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if c != 0 {
			b = c
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	return
}
func Fn21310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.M
	var e, a, f, j, g, b, k, c, h, i int32
	e = 0
	if l0 == e {
		goto b
	}
	a = l0
	f = e
c:
	j = *(*int32)(unsafe.Add(d, uint32(a)))
	g = *(*int32)(unsafe.Add(d, uint32(j)+40))
	if g == 14560 {
		c = f
		goto a
	}
	b = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, a, l1, l3, l4, l5)
	d = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	if l2 != 0 {
		c = b
		goto a
	}
	if b != 0 {
		i = b
		goto e
	}
	c = b
a:
	h = *(*int32)(unsafe.Add(d, uint32(a)+4))
	if h != 0 {
		a = h
		f = c
		goto c
	}
	i = c
e:
	return i
b:
	return 0
d:
	return 0
}
func Fn21314(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, g, d, i, e, f, h, a int32
	b = 0
	if l0 == b {
		a = b
		goto a
	}
	if 1 < uint32(l1) {
		a = b
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(l0+l1<<2)+192))
	if g == 0 {
		a = b
		goto a
	}
	d = g
b:
	i = *(*int32)(unsafe.Add(c, uint32(d)))
	e = *(*int32)(unsafe.Add(c, uint32(i)+4))
	f = base.B2i32(e&10 == 2)
	if e&10 == 2 {
		a = f
		goto a
	}
	if e&1 != 0 {
		a = f
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(d)+4))
	if h != 0 {
		d = h
		goto b
	}
	a = f
a:
	return a
}
func Fn21326(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, a, f, g, h, i, j, c, d int32
	e = m.G0
	a = e - 16
	m.G0 = a
	if l0 != 0 {
		goto a
	}
	d = -1
b:
	m.G0 = a + 16
	return d
a:
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = *(*int32)(unsafe.Add(b, uint32(f)+52))
	h = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, 3, 0, a+12)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if h != 0 {
		goto d
	}
	c = j
e:
	d = c
	goto b
c:
	return 0
d:
	c = -1
	goto e
}
func Fn21383(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var c, j, d, k, l, e, b, i, f int64
	var g, h, n, o, p int32
	c = 0
	g = l1 + l2<<4 + 224
	j = *(*int64)(unsafe.Add(a, uint32(g)))
	if j == c {
		f = c
	} else {
		d = *(*int64)(unsafe.Add(a, uint32(l1)+256))
		if d <= 0 {
			f = c
		} else {
			h = l0 + 1056
			Fn22133(m, h)
			a = m.M
			k = *(*int64)(unsafe.Add(a, uint32(h)))
			l = *(*int64)(unsafe.Add(a, uint32(g)))
			e = k - l
			if 9223372036854774 < e {
				b = 9223372036854775807
			} else {
				if e < -9223372036854774 {
					b = int64(-9223372036854775807 - 1)
				} else {
					n = *(*int32)(unsafe.Add(a, uint32(h)+8))
					o = *(*int32)(unsafe.Add(a, uint32(g)+8))
					p = base.I32_div_s(n-o, int32(1000))
					b = base.I64_extend_i32_s(p) + e*1000
				}
			}
			if b == d {
				i = -1
			} else {
				i = d - b
			}
			f = i
		}
	}
	return f
}
func Fn21388(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, f, g, h, a int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+168))
	if c != 0 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+180))
	if d != 0 {
		a = d
		goto a
	}
	if l1 == 1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if f != 0 {
		a = f
		goto a
	}
	g = 12
c:
	h = *(*int32)(unsafe.Add(b, uint32(g+l0)))
	a = h
a:
	return a
b:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if e != 0 {
		a = e
		goto a
	}
	g = 20
	goto c
}
func Fn21409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, e, f, g, h, d, i, j, b int32
	c = 0
	e = *(*int32)(unsafe.Add(a, uint32(l2)+444))
	if e != 0 {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+440))
	if f&1048580 == 0 {
		goto c
	}
d:
	d = 1
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + d
	Fn21406(m, l0, l1, l2, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	b = d
a:
	return b
c:
	g = Fn21411(m, l2, l1, l3+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		b = c
		goto a
	}
	goto d
b:
	return 0
}
func Fn21413(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.M
	var b, a, e, d, c int32
	b = 0
	if l2 == b {
		c = b
		goto a
	}
	a = l0 + l2 - 1
b:
	if uint32(a) < uint32(l0) {
		c = b
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(f, uint32(a))))
	d = a - 1
	if e != l1&255 {
		a = d
		goto b
	}
	c = d + 1
a:
	return c
}
func Fn21419(m *base.Module) int32 {
	a := m.M
	var g, b, h, c, d, e, f int32
	g = *(*int32)(unsafe.Add(a, _consts[172]))
	b = m.T0[g].(func(*base.Module, int32, int32) int32)(m, 1, 1032)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if b != 0 {
		c = 0
		for {
			d = b + c
			e = 0
			*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
			*(*int64)(unsafe.Add(a, uint32(d))) = 0
			f = c + 16
			if f != 1008 {
				c = f
				continue
			}
			break
			break
		}
		*(*int64)(unsafe.Add(a, uint32(b)+1008)) = 9223372036854775807
	} else {
	}
	return b
}
func Fn21436(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, i, j, e, c, k, l, n, o, d, p int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	if b == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = base.B2i32(uint32(j) <= uint32(i))
d:
	if e == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+28))
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto g
	}
	d = n
a:
	p = m.G0
	m.G0 = p + 32
	return d
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = 1
	goto d
e:
	d = 1
	goto a
f:
	d = 0
	goto a
g:
	return 0
}
func Fn21558(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto c
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn22114(m, b, e+36)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[171]))
	m.T0[g].(func(*base.Module, int32))(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	return
c:
	d = c - 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d != 0 {
		goto a
	}
	goto d
b:
	return
}
func Fn21583(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	_ = e
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if b != 0 {
		goto b
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, _consts[171]))
	m.T0[h].(func(*base.Module, int32))(m, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = m.G0
	m.G0 = j + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = Fn27885(m, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		goto c
	}
d:
	return
}
func Fn21590(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, d, i, e, j, c int32
	b = 0
	if l0 == b {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	g = *(*int32)(unsafe.Add(a, _consts[171]))
	m.T0[g].(func(*base.Module, int32))(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d
	if l1 == d {
		c = b
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[173]))
	e = m.T0[i].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e
	if e != 0 {
		c = b
		goto b
	}
	c = 27
b:
	return c
c:
	return 43
a:
	return 0
}
func Fn21591(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, d, i, e, j, c int32
	b = 0
	if l0 == b {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	g = *(*int32)(unsafe.Add(a, _consts[171]))
	m.T0[g].(func(*base.Module, int32))(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d
	if l1 == d {
		c = b
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[173]))
	e = m.T0[i].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e
	if e != 0 {
		c = b
		goto b
	}
	c = 27
b:
	return c
c:
	return 43
a:
	return 0
}
func Fn21592(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, d, i, e, j, c int32
	b = 0
	if l0 == b {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	g = *(*int32)(unsafe.Add(a, _consts[171]))
	m.T0[g].(func(*base.Module, int32))(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	if l1 == d {
		c = b
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[173]))
	e = m.T0[i].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	if e != 0 {
		c = b
		goto b
	}
	c = 27
b:
	return c
c:
	return 43
a:
	return 0
}
func Fn21675(m *base.Module, l0 int32) {
	a := m.M
	var c, b, e, f, g, d, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if c != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = 0
	Fn21905(m, l0+288)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return
b:
	b = c
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = e
	f = *(*int32)(unsafe.Add(a, _consts[171]))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if d != 0 {
		b = d
		goto d
	}
	goto c
a:
	return
}
func Fn21784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, a, c, e, f, g, h int32
	d = m.G0
	a = d - 16
	m.G0 = a
	c = Fn21835(m, l0, l1, l2, l3, a+15)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if c != 0 {
	} else {
		f = int32(*(*uint8)(unsafe.Add(b, uint32(a)+15)))
		if f&1 == 0 {
		} else {
			g = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+277)))
			h = g | 32
			*(*uint16)(unsafe.Add(b, uint32(l0)+277)) = uint16(h)
		}
	}
	m.G0 = a + 16
	return c
}
func Fn21787(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, f, k, c, d, g, e, h, l, n, o, p, q, r, i int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+278)))
	if j&1 != 0 {
		goto a
	}
	b = l0 + 212
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	n = l | 512
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(n)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+199)))
	p = o & 253
	*(*uint8)(unsafe.Add(a, uint32(l0)+199)) = uint8(p)
	q = Fn21782(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	i = q
e:
	return i
a:
	i = 0
	goto e
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = f
	e = k
	c = d
	g = e
f:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if h != 0 {
		d = h
		e = c
		c = d
		g = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto c
d:
	return 0
}
func Fn21796(m *base.Module) int32 {
	b := m.M
	var c, a, d, e int32
	c = *(*int32)(unsafe.Add(b, _consts[172]))
	a = m.T0[c].(func(*base.Module, int32, int32) int32)(m, 1, 28)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if a != 0 {
		e = 0
		*(*uint16)(unsafe.Add(b, uint32(a)+24)) = uint16(e)
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = -1
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = 8589934592
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 24
		*(*int32)(unsafe.Add(b, uint32(a))) = a + 16
	} else {
	}
	return a
}
func Fn21855(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var f, b, k, d, g, h, i, c, j, l, e int32
	f = 26
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k != 0 {
		e = f
		goto a
	}
	d = -1
	if 0 <= l2 {
		goto b
	}
	i = 0
c:
	c = i
d:
	if c != 0 {
		goto e
	}
f:
	e = 0
a:
	return e
b:
	if 4294967295 < uint64(l2) {
		goto g
	}
	g = base.I32_wrap_i64(l2)
	if uint32(g) < uint32(d) {
		goto h
	}
	h = d
i:
	i = h
	goto c
g:
	c = d
	goto d
h:
	h = g
	goto i
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(j) < uint32(c) {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j - c
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + c
	goto f
}
func Fn21866(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, d, c, e, f int32
	g = *(*int32)(unsafe.Add(a, _consts[174]))
	b = m.T0[g].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	f = 0
c:
	return f
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if l0 == d {
		goto d
	}
	c = l0
e:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e != 0 {
		c = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	f = l0
	goto c
d:
	return b
}
func Fn21882(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d, f, g, h, e int32
	if l2 == 0 {
		goto a
	}
	c = l0
	a = l1
	d = l2 - 1
b:
	f = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[175]))))
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(g)
	h = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if h == 0 {
		goto a
	}
	e = 1
	if d != 0 {
		c = c + e
		a = a + e
		d = d - e
		goto b
	}
a:
	return
}
func Fn21883(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d, f, g, h, e int32
	if l2 == 0 {
		goto a
	}
	c = l0
	a = l1
	d = l2 - 1
b:
	f = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[176]))))
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(g)
	h = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if h == 0 {
		goto a
	}
	e = 1
	if d != 0 {
		c = c + e
		a = a + e
		d = d - e
		goto b
	}
a:
	return
}
func Fn21891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, b, c, d, j, k, l, q, x, y, z, r, n, o, e, s int32
	var f, g, h, A, B, C, t, i, u, D, v, w int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if p != 0 {
		goto e
	}
f:
	w = 0
g:
	return w
e:
	b = p
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		goto c
	}
	if l1 == 0 {
		goto c
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l2 == 0 {
		goto i
	}
	if d == 0 {
		goto j
	}
	j = c + 1
	k = l1
	l = l2
	q = d
k:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[175]))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[175]))))
	if x != z {
		goto l
	}
	r = 1
	n = k + r
	o = l - r
	e = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if e == 0 {
		f = n
		g = e
		h = o
		goto a
	}
	s = 1
	if l != s {
		j = j + s
		k = n
		l = o
		q = e
		goto k
	}
	f = n
	g = e
	h = o
a:
	if h == 0 {
		goto m
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[175]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[175]))))
	i = base.B2i32(A == C)
b:
	if i != 0 {
		goto n
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v != 0 {
		b = v
		goto h
	}
	goto f
c:
	t = 0
	i = base.B2i32(c|l1 == t) & base.B2i32(l2 != t)
	goto b
i:
	f = l1
	g = d
	h = l2
	goto a
j:
	f = l1
	g = d
	h = l2
	goto a
l:
	i = 0
	goto b
m:
	i = 1
	goto b
n:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(u+l2))))
	if D&254 == 58 {
		w = u
		goto g
	}
	goto d
	goto d
}
func Fn21907(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, c, f int32
	var g int64
	b = int32(uint32(l1) >> 6)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(d) <= uint32(b) {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)))
		c = e + b<<3
		g = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(c))) = g | int64(1)<<(uint(base.I64_extend_i32_u(l1))%64)
		f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if uint32(f) <= uint32(b) {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
		}
	}
	return
}
func Fn21968(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, c, j, b, k, l, n, o, f, i, p, g, h, d, q, t int32
	var r, e, u, v int32
	_ = u
	s = m.G0
	c = s - 96
	m.G0 = c
	j = c + 4
	base.MemoryFill(m, c+20, int32(0), int32(76))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(j))) = -1167088121787636991
	b = c + 4
	if l2 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = l + l2<<3
	if uint32(n) < uint32(l) {
		goto b
	}
	o = k
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o + int32(uint32(l2)>>29)
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if f != 0 {
		goto d
	}
	h = l1
	d = l2
e:
	q = int32(uint32(d) >> 6)
	if q != 0 {
		goto f
	}
	r = h
	e = d
g:
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, c+28, r, e)
a:
	u = Fn17628(m, l0, c+4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto h
	}
	m.G0 = c + 96
	return 0
b:
	o = k + 1
	goto c
f:
	Fn17626(m, b, h, q)
	a = m.M
	r = h + d&-64
	e = d & 63
	goto g
i:
	if l2 != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t + l2
	goto a
d:
	i = c + 28
	p = i + f
	if uint32(l2+f|l2) < 64 {
		goto i
	}
	g = 64 - f
	if g != 0 {
		goto l
	}
m:
	Fn17626(m, b, i, 1)
	a = m.M
	base.MemoryFill(m, i, int32(0), int32(68))
	h = l1 + g
	d = l2 - g
	goto e
l:
	base.MemoryCopy(m, p, l1, g)
	goto m
j:
	base.MemoryCopy(m, p, l1, l2)
	goto k
h:
	return 0
}
func Fn21969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, d, e, f, g, h, i, j, k, l, b, c int32
	a = Fn15015(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	e = Fn15022(m, a, 23438636)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	h = Fn15023(m, a, l1, l2)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn15025(m, a, l0, 0)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15016(m, a)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if j != 0 {
		goto d
	}
	b = 43
e:
	if h != 0 {
		goto f
	}
	c = 43
g:
	return c
a:
	return 0
b:
	return 27
c:
	Fn15016(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 2
d:
	b = 0
	goto e
f:
	c = b
	goto g
}
func Fn21974(m *base.Module, l0 int32, l1 int32) {
	d := m.M
	var f, a, b, c, g, h, i, e int32
	_ = h
	f = m.G0
	a = f - 16
	m.G0 = a
	b = l1
	c = 0
a:
	g = int32(*(*uint8)(unsafe.Add(d, uint32(l0+c))))
	*(*int32)(unsafe.Add(d, uint32(a))) = g
	h = Fn21616(m, b, 3, 8421885, a)
	d = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	e = c + 1
	if e != 32 {
		b = b + 2
		c = e
		goto a
	}
	m.G0 = a + 16
	return
b:
	return
}
func Fn21993(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, g, h, i, j int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = e - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	if b == 0 {
		goto b
	}
c:
	j = m.G0
	m.G0 = j + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn21359(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, _consts[171]))
	m.T0[h].(func(*base.Module, int32))(m, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto c
	}
d:
	return
}
func Fn22013(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if b != 0 {
		goto c
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, _consts[171]))
	m.T0[g].(func(*base.Module, int32))(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[171]))
	m.T0[i].(func(*base.Module, int32))(m, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = m.G0
	m.G0 = k + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn16858(m, b)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto d
	}
a:
	return
}
func Fn22039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, d, e, f, g, h, i, b, j, k, c, l int32
	a = Fn15015(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	e = Fn15022(m, a, 23438412)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	h = Fn15023(m, a, l0, l1)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto e
	}
b:
	c = 43
f:
	Fn15016(m, a)
	l = m.ExcPending
	if l == 0 {
		return c
	}
a:
	return 0
c:
	return 27
d:
	Fn15016(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 2
e:
	b = 0
	j = Fn15025(m, a, l2, b)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		c = b
		goto f
	}
	goto b
	goto b
}
func Fn22082(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, o, p, q, e, f, g, j, k, l, h, n, i, b int32
	if l0|l1 == 0 {
		b = 1
		goto a
	}
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	if l1 == 0 {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d != o {
		b = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = 0
	if d == e {
		i = e
		goto b
	}
	f = p
	g = q
	j = d
c:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if k == l {
		goto d
	}
	i = k - l
b:
	b = base.B2i32(i == 0)
a:
	return b
d:
	h = 1
	n = j - h
	if n != 0 {
		f = f + h
		g = g + h
		j = n
		goto c
	}
	i = e
	goto b
}
func Fn22113(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, e, f, c int32
	if l1 == -1 {
		return 0
	}
	d = *(*int32)(unsafe.Add(b, _consts[174]))
	a = m.T0[d].(func(*base.Module, int32) int32)(m, l1+1)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		if l1 == 0 {
		} else {
			if l1 == 0 {
			} else {
				base.MemoryCopy(m, a, l0, l1)
			}
		}
		f = 0
		*(*uint8)(unsafe.Add(b, uint32(l1+a))) = uint8(f)
		c = a
	} else {
		c = 0
	}
	return c
}
func Fn22142(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	o := m.M
	var h, a, i, b, c, d, e, j, k, l, f, n, g int32
	h = 8
	if uint32(h) < uint32(l2) {
		a = h
		goto a
	}
	if l2 != 0 {
		a = l2
		goto a
	}
	return -1
a:
	if 7 < uint32(l1) {
		goto c
	}
	i = 8
	if uint32(i) < uint32(l1+a) {
		goto d
	}
	b = a
e:
	c = 0
	if b == c {
		g = c
		goto b
	}
	d = l0 + l1
	e = l1 + 23809175
	j = b
f:
	k = int32(*(*uint8)(unsafe.Add(o, uint32(d))))
	l = int32(*(*uint8)(unsafe.Add(o, uint32(e))))
	if k == l {
		goto g
	}
	g = k - l
b:
	return g
c:
	return -1
d:
	b = i - l1
	goto e
g:
	f = 1
	n = j - f
	if n != 0 {
		d = d + f
		e = e + f
		j = n
		goto f
	}
	g = c
	goto b
}
func Fn22146(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, X, a8, Y, a9, h, y, ba, bb, G, Z, aa, ab, bc, H, bd int32
	var I, ac, ad, be, bf, J, ae, af, ag, bg, bh, ah, o, r, s, K int32
	var ai, aj, p, ak, al, am, an, ao, bi, z, t, e, bj, u, bk, v int32
	var bl, w, x, bm, ap, bn, A, bo, bp, bq, br, aq, bs, B, bt, bu int32
	var bv, bw, ar, bx, C, by, bz, bA, bB, as, bC, D, bD, bE, bF, bG int32
	var at, au, av, q, aw, ax, ay, az, aA, bH, bI, bJ, bK, bL, aB, b int32
	var c, d, bM, aC, bN, aD, bO, aE, bP, aF, bQ, aG, bR, aH, bS, aI int32
	var bT, aJ, bU, aK, bV, aL, bW, aM, bX, aN, bY, aO, bZ, aP, b0, aQ int32
	var b1, aR, b2, aS, b3, aT, b4, aU, b5, L, E, N, f, aV, O, b6 int32
	var j, i, b7, g, aW, b8, b9, aX, ca, cb, aY, cc, cd, aZ, ce, cf int32
	var a0, cg, ch, a1, ci, cj, a2, a3, ck, cl, a4, a5, P, k, l, F int32
	var cm, cn, Q, co, a6, cp, R, cq, cr, S, cs, ct, T, cu, cv, U int32
	var cw, cx, V, cy, cz, n, a7 int32
	if l2 == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	X = 768
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if a8&32 != 0 {
		goto g
	}
	Y = base.B2i32(W&2048 == 0)
h:
	if Y == 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	h = 0
	if l1 == h {
		goto i
	}
	y = a9 ^ -1
	if 23 <= uint32(l2) {
		goto j
	}
	L = l1
	E = l2
	N = y
k:
	if 8 <= uint32(E) {
		goto l
	}
	k = L
	l = E
	F = N
m:
	if l == 0 {
		n = F
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	cn = *(*int32)(unsafe.Add(a, uint32((cm^F)&255<<2)+uint32(_consts[177])))
	Q = cn ^ int32(uint32(F)>>8)
	if l == 1 {
		n = Q
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	a6 = 2
	cp = *(*int32)(unsafe.Add(a, uint32((co^Q)&255<<(uint(a6)%32))+uint32(_consts[177])))
	R = cp ^ int32(uint32(Q)>>8)
	if l == a6 {
		n = R
		goto a
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	cr = *(*int32)(unsafe.Add(a, uint32((cq^R)&255<<2)+uint32(_consts[177])))
	S = cr ^ int32(uint32(R)>>8)
	if l == 3 {
		n = S
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	ct = *(*int32)(unsafe.Add(a, uint32((cs^S)&255<<2)+uint32(_consts[177])))
	T = ct ^ int32(uint32(S)>>8)
	if l == 4 {
		n = T
		goto a
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	cv = *(*int32)(unsafe.Add(a, uint32((cu^T)&255<<2)+uint32(_consts[177])))
	U = cv ^ int32(uint32(T)>>8)
	if l == 5 {
		n = U
		goto a
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	cx = *(*int32)(unsafe.Add(a, uint32((cw^U)&255<<2)+uint32(_consts[177])))
	V = cx ^ int32(uint32(U)>>8)
	if l == 6 {
		n = V
		goto a
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(k)+6)))
	cz = *(*int32)(unsafe.Add(a, uint32((cy^V)&255<<2)+uint32(_consts[177])))
	n = cz ^ int32(uint32(V)>>8)
a:
	a7 = n ^ -1
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = a7
c:
	return
g:
	Y = base.B2i32(W&X != X)
	goto h
i:
	a7 = 0
	goto n
j:
	if l1&3 == 0 {
		o = l1
		r = l2
		s = y
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bb = *(*int32)(unsafe.Add(a, uint32((ba^y)&255<<2)+uint32(_consts[177])))
	G = bb ^ int32(uint32(y)>>8)
	Z = 1
	aa = l1 + Z
	ab = l2 - Z
	if ab == 0 {
		goto d
	}
	if aa&3 == 0 {
		goto d
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	H = 2
	bd = *(*int32)(unsafe.Add(a, uint32((bc^G)&255<<(uint(H)%32))+uint32(_consts[177])))
	I = bd ^ int32(uint32(G)>>8)
	ac = l1 + H
	ad = l2 - H
	if ad == 0 {
		goto e
	}
	if ac&3 == 0 {
		goto e
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	bf = *(*int32)(unsafe.Add(a, uint32((be^I)&255<<2)+uint32(_consts[177])))
	J = bf ^ int32(uint32(I)>>8)
	ae = 3
	af = l1 + ae
	ag = l2 - ae
	if ag == 0 {
		goto f
	}
	if af&3 == 0 {
		goto f
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	bh = *(*int32)(unsafe.Add(a, uint32((bg^J)&255<<2)+uint32(_consts[177])))
	ah = 4
	o = l1 + ah
	r = l2 - ah
	s = bh ^ int32(uint32(J)>>8)
b:
	K = base.I32_div_u_s(r, int32(20))
	ai = K - 1
	if ai == 0 {
		goto o
	}
	aj = s
	p = o
	ak = h
	al = h
	am = h
	an = h
	ao = ai
p:
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	z = bi ^ aj
	t = 22
	e = 1020
	bj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(t)%32))&e)+uint32(_consts[178])))
	u = 14
	bk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(u)%32))&e)+uint32(_consts[179])))
	v = 6
	bl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(v)%32))&e)+uint32(_consts[180])))
	w = 255
	x = 2
	bm = *(*int32)(unsafe.Add(a, uint32(z&w<<(uint(x)%32))+uint32(_consts[181])))
	ap = bj ^ (bk ^ (bl ^ bm))
	bn = *(*int32)(unsafe.Add(a, uint32(p+16)))
	A = bn ^ an
	bo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(t)%32))&e)+uint32(_consts[178])))
	bp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(u)%32))&e)+uint32(_consts[179])))
	bq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(v)%32))&e)+uint32(_consts[180])))
	br = *(*int32)(unsafe.Add(a, uint32(A&w<<(uint(x)%32))+uint32(_consts[181])))
	aq = bo ^ (bp ^ (bq ^ br))
	bs = *(*int32)(unsafe.Add(a, uint32(p+12)))
	B = bs ^ am
	bt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(t)%32))&e)+uint32(_consts[178])))
	bu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(u)%32))&e)+uint32(_consts[179])))
	bv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(v)%32))&e)+uint32(_consts[180])))
	bw = *(*int32)(unsafe.Add(a, uint32(B&w<<(uint(x)%32))+uint32(_consts[181])))
	ar = bt ^ (bu ^ (bv ^ bw))
	bx = *(*int32)(unsafe.Add(a, uint32(p+8)))
	C = bx ^ ak
	by = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(t)%32))&e)+uint32(_consts[178])))
	bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(u)%32))&e)+uint32(_consts[179])))
	bA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(v)%32))&e)+uint32(_consts[180])))
	bB = *(*int32)(unsafe.Add(a, uint32(C&w<<(uint(x)%32))+uint32(_consts[181])))
	as = by ^ (bz ^ (bA ^ bB))
	bC = *(*int32)(unsafe.Add(a, uint32(p+4)))
	D = bC ^ al
	bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(t)%32))&e)+uint32(_consts[178])))
	bE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(u)%32))&e)+uint32(_consts[179])))
	bF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(v)%32))&e)+uint32(_consts[180])))
	bG = *(*int32)(unsafe.Add(a, uint32(D&w<<(uint(x)%32))+uint32(_consts[181])))
	at = bD ^ (bE ^ (bF ^ bG))
	au = ao - 1
	if au != 0 {
		aj = ap
		p = p + 20
		ak = as
		al = at
		am = ar
		an = aq
		ao = au
		goto p
	}
	av = 20
	q = o + K*av - av
	aw = ap
	ax = as
	ay = at
	az = ar
	aA = aq
q:
	bH = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	aB = bL ^ aw
	b = 8
	c = 255
	d = 2
	bM = *(*int32)(unsafe.Add(a, uint32(aB&c<<(uint(d)%32))+uint32(_consts[177])))
	aC = int32(uint32(aB)>>(uint(b)%32)) ^ bM
	bN = *(*int32)(unsafe.Add(a, uint32(aC&c<<(uint(d)%32))+uint32(_consts[177])))
	aD = int32(uint32(aC)>>(uint(b)%32)) ^ bN
	bO = *(*int32)(unsafe.Add(a, uint32(aD&c<<(uint(d)%32))+uint32(_consts[177])))
	aE = int32(uint32(aD)>>(uint(b)%32)) ^ bO
	bP = *(*int32)(unsafe.Add(a, uint32(aE&c<<(uint(d)%32))+uint32(_consts[177])))
	aF = bK ^ (bP ^ ay) ^ int32(uint32(aE)>>(uint(b)%32))
	bQ = *(*int32)(unsafe.Add(a, uint32(aF&c<<(uint(d)%32))+uint32(_consts[177])))
	aG = int32(uint32(aF)>>(uint(b)%32)) ^ bQ
	bR = *(*int32)(unsafe.Add(a, uint32(aG&c<<(uint(d)%32))+uint32(_consts[177])))
	aH = int32(uint32(aG)>>(uint(b)%32)) ^ bR
	bS = *(*int32)(unsafe.Add(a, uint32(aH&c<<(uint(d)%32))+uint32(_consts[177])))
	aI = int32(uint32(aH)>>(uint(b)%32)) ^ bS
	bT = *(*int32)(unsafe.Add(a, uint32(aI&c<<(uint(d)%32))+uint32(_consts[177])))
	aJ = bJ ^ (bT ^ ax) ^ int32(uint32(aI)>>(uint(b)%32))
	bU = *(*int32)(unsafe.Add(a, uint32(aJ&c<<(uint(d)%32))+uint32(_consts[177])))
	aK = int32(uint32(aJ)>>(uint(b)%32)) ^ bU
	bV = *(*int32)(unsafe.Add(a, uint32(aK&c<<(uint(d)%32))+uint32(_consts[177])))
	aL = int32(uint32(aK)>>(uint(b)%32)) ^ bV
	bW = *(*int32)(unsafe.Add(a, uint32(aL&c<<(uint(d)%32))+uint32(_consts[177])))
	aM = int32(uint32(aL)>>(uint(b)%32)) ^ bW
	bX = *(*int32)(unsafe.Add(a, uint32(aM&c<<(uint(d)%32))+uint32(_consts[177])))
	aN = bI ^ (bX ^ az) ^ int32(uint32(aM)>>(uint(b)%32))
	bY = *(*int32)(unsafe.Add(a, uint32(aN&c<<(uint(d)%32))+uint32(_consts[177])))
	aO = int32(uint32(aN)>>(uint(b)%32)) ^ bY
	bZ = *(*int32)(unsafe.Add(a, uint32(aO&c<<(uint(d)%32))+uint32(_consts[177])))
	aP = int32(uint32(aO)>>(uint(b)%32)) ^ bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(aP&c<<(uint(d)%32))+uint32(_consts[177])))
	aQ = int32(uint32(aP)>>(uint(b)%32)) ^ b0
	b1 = *(*int32)(unsafe.Add(a, uint32(aQ&c<<(uint(d)%32))+uint32(_consts[177])))
	aR = bH ^ (b1 ^ aA) ^ int32(uint32(aQ)>>(uint(b)%32))
	b2 = *(*int32)(unsafe.Add(a, uint32(aR&c<<(uint(d)%32))+uint32(_consts[177])))
	aS = int32(uint32(aR)>>(uint(b)%32)) ^ b2
	b3 = *(*int32)(unsafe.Add(a, uint32(aS&c<<(uint(d)%32))+uint32(_consts[177])))
	aT = int32(uint32(aS)>>(uint(b)%32)) ^ b3
	b4 = *(*int32)(unsafe.Add(a, uint32(aT&c<<(uint(d)%32))+uint32(_consts[177])))
	aU = int32(uint32(aT)>>(uint(b)%32)) ^ b4
	b5 = *(*int32)(unsafe.Add(a, uint32(aU&c<<(uint(d)%32))+uint32(_consts[177])))
	L = q + 20
	E = r + K*-20
	N = int32(uint32(aU)>>(uint(b)%32)) ^ b5
	goto k
d:
	o = aa
	r = ab
	s = G
	goto b
e:
	o = ac
	r = ad
	s = I
	goto b
f:
	o = af
	r = ag
	s = J
	goto b
o:
	q = o
	aw = s
	ax = h
	ay = h
	az = h
	aA = h
	goto q
l:
	f = L
	aV = E
	O = N
r:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = 255
	i = 2
	b7 = *(*int32)(unsafe.Add(a, uint32((b6^O)&j<<(uint(i)%32))+uint32(_consts[177])))
	g = 8
	aW = b7 ^ int32(uint32(O)>>(uint(g)%32))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	b9 = *(*int32)(unsafe.Add(a, uint32((b8^aW)&j<<(uint(i)%32))+uint32(_consts[177])))
	aX = int32(uint32(aW)>>(uint(g)%32)) ^ b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(f+i))))
	cb = *(*int32)(unsafe.Add(a, uint32((ca^aX)&j<<(uint(i)%32))+uint32(_consts[177])))
	aY = int32(uint32(aX)>>(uint(g)%32)) ^ cb
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	cd = *(*int32)(unsafe.Add(a, uint32((cc^aY)&j<<(uint(i)%32))+uint32(_consts[177])))
	aZ = int32(uint32(aY)>>(uint(g)%32)) ^ cd
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	cf = *(*int32)(unsafe.Add(a, uint32((ce^aZ)&j<<(uint(i)%32))+uint32(_consts[177])))
	a0 = int32(uint32(aZ)>>(uint(g)%32)) ^ cf
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	ch = *(*int32)(unsafe.Add(a, uint32((cg^a0)&j<<(uint(i)%32))+uint32(_consts[177])))
	a1 = int32(uint32(a0)>>(uint(g)%32)) ^ ch
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	cj = *(*int32)(unsafe.Add(a, uint32((ci^a1)&j<<(uint(i)%32))+uint32(_consts[177])))
	a2 = int32(uint32(a1)>>(uint(g)%32)) ^ cj
	a3 = 7
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(f+a3))))
	cl = *(*int32)(unsafe.Add(a, uint32((ck^a2)&j<<(uint(i)%32))+uint32(_consts[177])))
	a4 = int32(uint32(a2)>>(uint(g)%32)) ^ cl
	a5 = f + g
	P = aV - g
	if uint32(a3) < uint32(P) {
		f = a5
		aV = P
		O = a4
		goto r
	}
	k = a5
	l = P
	F = a4
	goto m
}
func Fn22161(m *base.Module, l0 int32, l1 int32) int32 {
	var a, c float64
	var b int32
	if uint32(l0-1) <= 253 {
		a = float64(255)
		c = Fn27848(m, base.F64_div(base.F64_convert_i32_u(l0), a), base.F64_mul(base.F64_convert_i32_s(l1), float64(1e-05)))
		b = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(c, a), float64(0.5))))
	} else {
		b = l0
	}
	return b & 255
}
func Fn22172(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, H, c, i, I, J, K, u, f, o, v, j, L, N, w int32
	var O, P, g, p, x, k, Q, R, y, S, T, h, z, l, U, V int32
	var A, W, B, X, e, q, Y, Z, d, r, C, s, D, E, t, n int32
	var aa, F, ab, ac int32
	G = m.G0
	b = G - 224
	m.G0 = b
	if l0 == 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	i = int32(uint32(c) >> 24)
	if base.B2i32(4294967238 <= uint32(i-123))&base.B2i32(5 < uint32(i-91)) == 0 {
		goto h
	}
	u = i
	f = 1
i:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(u)
	o = int32(uint32(c) >> 16)
	v = o & 255
	if uint32(v-123) < 4294967238 {
		goto c
	}
	if uint32(v-91) < 6 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(o)
	g = f + 1
j:
	p = int32(uint32(c) >> 8)
	x = p & 255
	if uint32(x-123) < 4294967238 {
		goto d
	}
	if uint32(x-91) < 6 {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(p)
	h = g + 1
k:
	z = c & 255
	if uint32(z-123) < 4294967238 {
		goto e
	}
	if uint32(z-91) < 6 {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(c)
	e = h + 1
l:
	q = e + b
	if l1 == 0 {
		goto m
	}
	Z = 8250
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(Z)
	d = -195
n:
	r = d + l1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r+195))))
	if C == 0 {
		goto o
	}
	s = d + q
	*(*uint8)(unsafe.Add(a, uint32(s+197))) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r+196))))
	if D == 0 {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(s+198))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(r+197))))
	if E == 0 {
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(s+199))) = uint8(E)
	t = d + 3
	if t != 0 {
		d = t
		goto n
	}
	n = t + e + 197
a:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(n+b))) = uint8(aa)
r:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if F != 0 {
		goto s
	}
	Fn22168(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto f
	}
b:
	m.G0 = b + 224
	return
g:
	Fn22168(m, l1)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto b
	}
f:
	return
h:
	I = 93
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i&15)+uint32(_consts[182]))))
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(J)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>28))+uint32(_consts[182]))))
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(K)
	u = 91
	f = 4
	goto i
c:
	j = b + f
	L = 91
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(L)
	N = 93
	*(*uint8)(unsafe.Add(a, uint32(j+3))) = uint8(N)
	w = 15
	O = int32(*(*uint8)(unsafe.Add(a, uint32(o&w)+uint32(_consts[182]))))
	*(*uint8)(unsafe.Add(a, uint32(j+2))) = uint8(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>20)&w)+uint32(_consts[182]))))
	*(*uint8)(unsafe.Add(a, uint32(j+1))) = uint8(P)
	g = f + 4
	goto j
d:
	k = b + g
	Q = 91
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(Q)
	R = 93
	*(*uint8)(unsafe.Add(a, uint32(k+3))) = uint8(R)
	y = 15
	S = int32(*(*uint8)(unsafe.Add(a, uint32(p&y)+uint32(_consts[182]))))
	*(*uint8)(unsafe.Add(a, uint32(k+2))) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>12)&y)+uint32(_consts[182]))))
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(T)
	h = g + 4
	goto k
e:
	l = b + h
	U = 91
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(U)
	V = 93
	*(*uint8)(unsafe.Add(a, uint32(l+3))) = uint8(V)
	A = 15
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c&A)+uint32(_consts[182]))))
	*(*uint8)(unsafe.Add(a, uint32(l+2))) = uint8(W)
	B = 4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>(uint(B)%32))&A)+uint32(_consts[182]))))
	*(*uint8)(unsafe.Add(a, uint32(l+1))) = uint8(X)
	e = h + B
	goto l
m:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(Y)
	goto r
o:
	n = d + e + 197
	goto a
q:
	n = d + e + 199
	goto a
p:
	n = d + e + 198
	goto a
s:
	m.T0[F].(func(*base.Module, int32, int32))(m, l0, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn22180(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	if b != 0 {
		goto c
	}
	Fn27978(m, l1)
	a = m.M
a:
	f = m.G0
	m.G0 = f + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.T0[b].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto a
	}
	return
}
func Fn22181(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, f, a, g int32
	if l0 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+756))
	if c != 0 {
		goto b
	}
	f = Fn27977(m, l1)
	b = m.M
	a = f
c:
	if a != 0 {
		goto d
	}
	Fn22165(m, l0, 8397355)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	d = m.T0[c].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	e = m.ExcPending
	if e == 0 {
		a = d
		goto c
	}
e:
	return 0
d:
	if l1 != 0 {
		goto f
	}
g:
	return a
f:
	base.MemoryFill(m, a, int32(0), l1)
	goto g
}
func Fn22182(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, b, h, d int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if c != 0 {
		goto c
	}
	g = Fn27977(m, l1)
	a = m.M
	b = g
d:
	if b != 0 {
		d = b
		goto a
	}
	Fn22165(m, l0, 8397355)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return d
b:
	d = 0
	goto a
c:
	e = m.T0[c].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		b = e
		goto d
	}
e:
	return 0
}
func Fn22253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e int32
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = l1
	if l3 != 0 {
		goto b
	}
	b = 14878
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = b
	if l2 != 0 {
		goto d
	}
	c = 14879
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = 0
	Fn22167(m, l0, 8802154)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto f
	}
a:
	return
b:
	b = l3
	goto c
d:
	c = l2
	goto e
f:
	return
}
func Fn22406(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, c, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto a
	}
b:
	return
a:
	d = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.T0[d].(func(*base.Module, int32, int32))(m, l0, 1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 100
	goto b
c:
	return
d:
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 200
	g = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	*(*int32)(unsafe.Add(a, uint32(g)+112)) = c
	return
}
func Fn22592(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if e != 0 {
		goto b
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i + 1
	j = m.G0
	m.G0 = j + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.T0[g].(func(*base.Module, int32))(m, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto c
	}
	return
}
func Fn22668(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e, f, g, h, i int32
	_ = h
	c = m.G0
	a = c - 224
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.T0[e].(func(*base.Module, int32, int32))(m, l0, a+16)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 16
	g = *(*int32)(unsafe.Add(b, _consts[120]))
	h = Fn27900(m, g, 9313814, a)
	b = m.M
	i = m.ExcPending
	if i == 0 {
		m.G0 = a + 224
		return
	}
a:
	return
}
func Fn22802(m *base.Module) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[183]))
	if b != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[184])) = 0
	h = m.G0
	m.G0 = h + 32
	return 1
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(a, _consts[183])) = 0
		goto c
	}
	return 0
}
func Fn22809(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c <= 0 {
		goto b
	}
	if l1 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.T0[h].(func(*base.Module, int32))(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	if l1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.T0[e].(func(*base.Module, int32))(m, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto e
	}
c:
	return
}
func Fn22811(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	if 6 < uint32(l1-1) {
	} else {
		b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
		if l1 == int32(uint32(b)>>3)&15 {
		} else {
			c = b&65415 | l1<<3
			*(*uint16)(unsafe.Add(a, uint32(l0)+141)) = uint16(c)
			d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
			e = d & 253
			*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(e)
		}
	}
	return
}
func Fn22815(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, f, b, g, h, i, j, k int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+48))
	c = m.T0[e].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	return
a:
	return
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if b != 0 {
		goto e
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = c
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	k = j & 253
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(k)
	goto d
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.T0[h].(func(*base.Module, int32))(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c <= 0 {
		goto a
	}
b:
	return 0
a:
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	if int32(uint32(b)>>7)&15 == l1 {
		goto c
	}
	if int32(uint32(b)>>11)&15 == l1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	return d
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	return e
}
func Fn22988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f int32
	var g, b float64
	c = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c <= 0 {
		goto b
	}
c:
	return l2
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	switch d {
	case 0, 1:
		goto d
	case 2:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	return l2
a:
	Fn22989(m, l0, b, l2, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto f
	}
	goto c
d:
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	b = g
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = base.F64_convert_i32_s(e)
	goto a
f:
	return 0
}
func Fn23043(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, i, d, e, j, f, g, k int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if b < 0 {
		c = h
	} else {
		c = b >> 5
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if d < 0 {
		e = i
	} else {
		e = d >> 5
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if f < 0 {
		g = j
	} else {
		g = f >> 5
	}
	Fn26678(m, l0, c, l1, e, l2, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	return
}
func Fn23052(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < c {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if b == 0 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if d == 0 {
		goto c
	}
d:
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	Fn23046(m, l0, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto e
	}
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if l1 == e {
		goto a
	}
	goto d
e:
	return
}
func Fn23085(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, a, d, c, f, g, h int32
	e = m.G0
	a = e - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if d != 0 {
		goto b
	}
c:
	Fn26629(m, l1)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
d:
	m.G0 = a + 16
	return l1
b:
	c = 0
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	Fn23588(m, d+752, c, c, l1, a+12)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if g <= 0 {
		goto d
	}
	goto c
a:
	return 0
}
func Fn23087(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, a, c, d, f, g, h int32
	e = m.G0
	a = e - 16
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if c != 0 {
		goto b
	}
c:
	Fn26629(m, l1)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
d:
	m.G0 = a + 16
	return l1
b:
	d = 0
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	Fn23588(m, c+752, d, 1, l1, a+12)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if g <= 0 {
		goto d
	}
	goto c
a:
	return 0
}
func Fn23091(m *base.Module, l0 int32, l1 float64) {
	a := m.M
	var d, b, c, e int32
	var f float64
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c == 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(c)+720))
	if base.F64_eq(l1, f) != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(c)+720)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn23046(m, l0, b+12)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
b:
	return
}
func Fn23095(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if l1 == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn23046(m, l0, b+12)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
b:
	return
}
func Fn23101(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, d, f, g int32
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c == 0 {
		goto a
	}
	if l1 != 0 {
		goto b
	}
	d = -1
c:
	f = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if d == f {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn23046(m, l0, b+12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
a:
	m.G0 = b + 16
	return
b:
	d = 1
	goto c
d:
	return
}
func Fn23103(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if e == l1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn23046(m, l0, b+12)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
b:
	return
}
func Fn23105(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, f, d, g int32
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c == 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+54)))
	if f == l1&255 {
		goto a
	}
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+54)) = uint8(base.B2i32(l1 != d))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Fn23046(m, l0, b+12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
b:
	return
}
func Fn23106(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if l1 == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn23046(m, l0, b+12)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
b:
	return
}
func Fn23107(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+736))
	if l1 == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+736)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn23046(m, l0, b+12)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
b:
	return
}
func Fn23108(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, f, d, g int32
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c == 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+53)))
	if f == l1&255 {
		goto a
	}
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+53)) = uint8(base.B2i32(l1 != d))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Fn23046(m, l0, b+12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
b:
	return
}
func Fn23109(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, f, d, g int32
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c == 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if f == l1&255 {
		goto a
	}
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(base.B2i32(l1 != d))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Fn23046(m, l0, b+12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
b:
	return
}
func Fn23170(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, c, h, i, e, j, k, f, l, b int32
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < g {
		b = d
		goto a
	}
	c = 1
	h = int32(*(*int8)(unsafe.Add(a, uint32(l0+101))))
	i = int32(*(*int8)(unsafe.Add(a, uint32(l0+119))))
	if i < h {
		goto b
	}
	e = 19
c:
	if e == 19 {
		goto d
	}
	k = int32(*(*int8)(unsafe.Add(a, uint32(l0)+101)))
	if k <= 0 {
		b = c
		goto a
	}
	f = 8
e:
	l = *(*int32)(unsafe.Add(a, uint32(f+l0)))
	b = l
a:
	return b
b:
	e = c
	goto c
d:
	j = int32(*(*int8)(unsafe.Add(a, uint32(l0)+119)))
	if j <= 0 {
		b = c
		goto a
	}
	f = 80
	goto e
}
func Fn23175(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var b, d int32
	var c int64
	b = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23895492
	Fn26629(m, l0+28)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	return l0
}
func Fn23176(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var b, d int32
	var c int64
	b = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23895492
	Fn26629(m, l0+28)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 5
	return l0
}
func Fn23193(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d != 3 {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if e <= 0 {
			*(*int32)(unsafe.Add(a, uint32(l1))) = 3
		} else {
		}
		return l0 + 28
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		c = b
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		if f <= 0 {
			*(*int32)(unsafe.Add(a, uint32(l1))) = 7
		} else {
		}
		c = l0 + 28
	}
	return c
}
func Fn23199(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23895548
	b = Fn25525(m, l0+4)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn25525(m, l0+40)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if l0 != l1 {
		goto c
	}
b:
	return l0
a:
	return 0
c:
	Fn25530(m, b, l1+4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn25530(m, d, l1+40)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23223(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23895680
	c = l0 + 4
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = 20
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(d)
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+148)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = l0 + 152
	*(*uint8)(unsafe.Add(a, uint32(l0)+136)) = uint8(b)
	return l0
}
func Fn23298(m *base.Module) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[185]))
	if b != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[185])) = 0
	h = m.G0
	m.G0 = h + 32
	return 1
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto c
	}
	return 0
}
func Fn23303(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, h, i, j, d, k, a int32
	var e, f, g int64
	c = 0
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c < h {
		a = c
		goto a
	}
	i = Fn22823(m, l0, 19, l1)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	d = 0
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if d < k {
		a = d
		goto a
	}
	e = 12
	f = base.I64_rem_s(base.I64_extend_i32_s(i)*e+17, int64(19))
	if f < 0 {
		goto c
	}
	g = e
d:
	a = base.B2i32(g <= f)
a:
	return a
b:
	return 0
c:
	g = -7
	goto d
}
func Fn23328(m *base.Module) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[186]))
	if b != 0 {
		goto b
	}
c:
	h = m.G0
	m.G0 = h + 32
	return 1
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(a, _consts[186])) = 0
		goto c
	}
	return 0
}
func Fn23378(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e, f, g, h int32
	d = m.G0
	b = d - 16
	m.G0 = b
	c = Fn25405(m, 256)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
b:
	m.G0 = b + 16
	return c
a:
	return 0
c:
	f = Fn23253(m, c, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 23902160
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn23376(m, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23390(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23902452
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	h = m.G0
	m.G0 = h + 32
	return l0
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto c
	}
	return 0
}
func Fn23413(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j int32
	_, _, _, _ = b, d, f, h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23902800
	b = Fn25953(m, l0+212)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn25953(m, l0+144)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23902940
	f = Fn25953(m, l0+72)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn25953(m, l0+4)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn24872(m, l0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
}
func Fn23445(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	_ = h
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23905556
	b = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if b != 0 {
		goto b
	}
c:
	h = Fn23181(m, l0+8)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	j = m.G0
	m.G0 = j + 32
	return l0
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto c
	}
d:
	return 0
}
func Fn23459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, c, i, b, d, e, f, g, j, k, l int32
	h = m.G0
	c = h - 80
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if i != l2 {
		b = l0 + 112
		d = 0
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+95)) = d
		e = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
		if e&1 != 0 {
			f = 2
		} else {
			f = e & 30
		}
		*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(f)
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = l2
	} else {
	}
	if l3 != 0 {
		g = l3
	} else {
		g = c + 8
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+44))
	m.T0[k].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, g, l4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return
	}
	m.G0 = c + 80
	return
}
func Fn23484(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23905948
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if b != 0 {
		goto b
	}
c:
	h = Fn26877(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	j = m.G0
	m.G0 = j + 32
	return h
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto c
	}
d:
	return 0
}
func Fn23485(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23905948
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if b != 0 {
		goto c
	}
d:
	h = Fn26877(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn24872(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = m.G0
	m.G0 = k + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto d
	}
a:
	return
}
func Fn23503(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, c, g, d, h, e, i, j int32
	_ = i
	b = Fn25405(m, 360)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
b:
	return b
a:
	return 0
c:
	c = Fn23199(m, b, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 23906556
	d = 80
	Fn23582(m, c+d, l0+d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 320
	i = Fn25528(m, c+e, l0+e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23529(m *base.Module, l0 int32) int32 {
	a := m.M
	var b int64
	var c int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	c = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(c)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = b
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23908372
	return l0
}
func Fn23693(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, B, f, aH, b, aI, T, U, w, j, C, V, W, aJ, D, E int32
	var aK, X, aL, aM, Y, Z, aN, aa, ab, F, aO, aP, aQ, aR, ac, o int32
	var g, t, aS, c, aT, ad, ae, x, k, G, af, ag, aU, H, I, aV int32
	var ah, aW, aX, ai, aj, aY, ak, al, J, aZ, a0, a1, a2, am, p, h int32
	var u, a3, d, a4, an, ao, y, l, K, ap, aq, a5, L, N, a6, ar int32
	var a7, a8, as, at, a9, au, av, O, ba, bb, bc, bd, aw, q, i, v int32
	var be, e, bf, ax, ay, z, n, P, az, aA, bg, Q, R, bh, aB, bi int32
	var bj, aC, aD, bk, aE, aF, S, bl, bm, bn, bo, aG, r, A int32
	var bp, bq, br, bs, bt, bu, bv, bw int64
	s = 0
	B = 1
	f = l0 + 4
	aH = m.G0
	b = aH - 48
	m.G0 = b
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if T < s {
		goto j
	}
	U = T >> 5
k:
	if U == 0 {
		o = s
		goto a
	}
	w = s
	j = 0
	C = s
	V = s
	W = s
l:
	if j < 0 {
		goto m
	}
	if j != 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if aa < 0 {
		goto o
	}
	ab = aa >> 5
p:
	if ab <= 0 {
		o = w
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	bp = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bq
	Fn23494(m, b+32, b, f, l2)
	a = m.M
	F = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if F < aO {
		o = F
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ac != l1 {
		w = F
		j = aR
		C = aP
		V = aQ
		W = ac
		goto l
	}
	o = 1
a:
	m.G0 = b + 48
	if o != 0 {
		A = B
		goto i
	}
	g = l0 + 68
	t = 0
	aS = m.G0
	c = aS - 48
	m.G0 = c
	aT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ad = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if ad < t {
		goto q
	}
	ae = ad >> 5
r:
	if ae == 0 {
		p = t
		goto b
	}
	x = t
	k = 0
	G = t
	af = t
	ag = t
s:
	if k < 0 {
		goto t
	}
	if k != 0 {
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if ak < 0 {
		goto v
	}
	al = ak >> 5
w:
	if al <= 0 {
		p = x
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	br = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = br
	bs = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bs
	Fn23494(m, c+32, c, g, l2)
	a = m.M
	J = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if J < aZ {
		p = J
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	am = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if am != l1 {
		x = J
		k = a2
		G = a0
		af = a1
		ag = am
		goto s
	}
	p = 1
b:
	m.G0 = c + 48
	if p != 0 {
		A = B
		goto i
	}
	h = l0 + 132
	u = 0
	a3 = m.G0
	d = a3 - 48
	m.G0 = d
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if an < u {
		goto x
	}
	ao = an >> 5
y:
	if ao == 0 {
		q = u
		goto c
	}
	y = u
	l = 0
	K = u
	ap = u
	aq = u
z:
	if l < 0 {
		goto A
	}
	if l != 0 {
		goto B
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	au = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if au < 0 {
		goto C
	}
	av = au >> 5
D:
	if av <= 0 {
		q = y
		goto c
	}
g:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = K
	bt = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bu
	Fn23494(m, d+32, d, h, l2)
	a = m.M
	O = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l2)))
	if O < ba {
		q = O
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if aw != l1 {
		y = O
		l = bd
		K = bb
		ap = bc
		aq = aw
		goto z
	}
	q = 1
c:
	m.G0 = d + 48
	if q != 0 {
		A = B
		goto i
	}
	i = l0 + 196
	v = 0
	be = m.G0
	e = be - 48
	m.G0 = e
	bf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ax = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if ax < v {
		goto E
	}
	ay = ax >> 5
F:
	if ay == 0 {
		r = v
		goto d
	}
	z = v
	n = 0
	P = v
	az = v
	aA = v
G:
	if n < 0 {
		goto H
	}
	if n != 0 {
		goto I
	}
	bk = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aE = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if aE < 0 {
		goto J
	}
	aF = aE >> 5
K:
	if aF <= 0 {
		r = z
		goto d
	}
h:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = P
	bv = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bw
	Fn23494(m, e+32, e, i, l2)
	a = m.M
	S = 0
	bl = *(*int32)(unsafe.Add(a, uint32(l2)))
	if S < bl {
		r = S
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if aG != l1 {
		z = S
		n = bo
		P = bm
		az = bn
		aA = aG
		goto G
	}
	r = 1
d:
	m.G0 = e + 48
	A = r
i:
	return A
j:
	U = aI
	goto k
m:
	o = w
	goto a
n:
	switch C {
	case 0:
	default:
		goto e
	case 2:
		goto L
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Y = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if Y < 0 {
		goto M
	}
	Z = Y >> 5
N:
	if j < Z {
		goto e
	}
	o = w
	goto a
L:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if D < 0 {
		goto O
	}
	E = D >> 5
P:
	if uint32(E) <= uint32(j) {
		goto e
	}
	if j != E-1 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if D&2 != 0 {
		goto Q
	}
	X = aK
R:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1+X))))
	if aL != 39 {
		goto e
	}
	o = 0
	goto a
O:
	E = aJ
	goto P
Q:
	X = l0 + 10
	goto R
M:
	Z = aM
	goto N
o:
	ab = aN
	goto p
q:
	ae = aT
	goto r
t:
	p = x
	goto b
u:
	switch G {
	case 0:
	default:
		goto f
	case 2:
		goto S
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if ai < 0 {
		goto T
	}
	aj = ai >> 5
U:
	if k < aj {
		goto f
	}
	p = x
	goto b
S:
	aU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	H = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if H < 0 {
		goto V
	}
	I = H >> 5
W:
	if uint32(I) <= uint32(k) {
		goto f
	}
	if k != I-1 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if H&2 != 0 {
		goto X
	}
	ah = aV
Y:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1+ah))))
	if aW != 39 {
		goto f
	}
	p = 0
	goto b
V:
	I = aU
	goto W
X:
	ah = l0 + 74
	goto Y
T:
	aj = aX
	goto U
v:
	al = aY
	goto w
x:
	ao = a4
	goto y
A:
	q = y
	goto c
B:
	switch K {
	case 0:
	default:
		goto g
	case 2:
		goto Z
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	as = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if as < 0 {
		goto aa
	}
	at = as >> 5
ab:
	if l < at {
		goto g
	}
	q = y
	goto c
Z:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	L = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if L < 0 {
		goto ac
	}
	N = L >> 5
ad:
	if uint32(N) <= uint32(l) {
		goto g
	}
	if l != N-1 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if L&2 != 0 {
		goto ae
	}
	ar = a6
af:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1+ar))))
	if a7 != 39 {
		goto g
	}
	q = 0
	goto c
ac:
	N = a5
	goto ad
ae:
	ar = l0 + 138
	goto af
aa:
	at = a8
	goto ab
C:
	av = a9
	goto D
E:
	ay = bf
	goto F
H:
	r = z
	goto d
I:
	switch P {
	case 0:
	default:
		goto h
	case 2:
		goto ag
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aC = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if aC < 0 {
		goto ah
	}
	aD = aC >> 5
ai:
	if n < aD {
		goto h
	}
	r = z
	goto d
ag:
	bg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if Q < 0 {
		goto aj
	}
	R = Q >> 5
ak:
	if uint32(R) <= uint32(n) {
		goto h
	}
	if n != R-1 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if Q&2 != 0 {
		goto al
	}
	aB = bh
am:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1+aB))))
	if bi != 39 {
		goto h
	}
	r = 0
	goto d
aj:
	R = bg
	goto ak
al:
	aB = l0 + 202
	goto am
ah:
	aD = bj
	goto ai
J:
	aF = bk
	goto K
}
func Fn23713(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = b
	return
}
func Fn23717(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, g, E, n, o, F, p, c, h, q, r, s, t, G, i int32
	var d, j, H, k, I, u, v, J, w, e, x, y, l, z, A, B int32
	var C, K, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if b <= 0 {
		i = 0
	} else {
		f = l0 + 4
		g = 2
		E = *(*int32)(unsafe.Add(a, uint32(f)+16))
		n = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
		if n&g != 0 {
			o = l0 + 10
		} else {
			o = E
		}
		F = *(*int32)(unsafe.Add(a, uint32(f)+8))
		p = base.I32_extend16_s(n)
		if p < 0 {
			c = F
		} else {
			c = p >> 5
		}
		if g < c {
			h = g
		} else {
			h = c
		}
		q = c - h
		if b < q {
			r = b
		} else {
			r = q
		}
		s = 0
		if s <= b {
			t = r
		} else {
			t = s
		}
		G = Fn26901(m, o+h<<1, t)
		a = m.M
		i = G
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if 0 < d {
		j = l0 + 4
		H = *(*int32)(unsafe.Add(a, uint32(l0)+76))
		k = H + 1
		I = *(*int32)(unsafe.Add(a, uint32(j)+16))
		u = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
		if u&2 != 0 {
			v = l0 + 10
		} else {
			v = I
		}
		J = *(*int32)(unsafe.Add(a, uint32(j)+8))
		w = base.I32_extend16_s(u)
		if w < 0 {
			e = J
		} else {
			e = w >> 5
		}
		if k < e {
			x = k
		} else {
			x = e
		}
		y = 0
		if y <= k {
			l = x
		} else {
			l = y
		}
		z = e - l
		if d < z {
			A = d
		} else {
			A = z
		}
		B = 0
		if B <= d {
			C = A
		} else {
			C = B
		}
		K = Fn26901(m, v+l<<1, C)
		a = m.M
		D = K + i
	} else {
		D = i
	}
	return D
}
func Fn23758(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23911332
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	h = m.G0
	m.G0 = h + 32
	return l0
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto c
	}
	return 0
}
func Fn23762(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23911396
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	h = m.G0
	m.G0 = h + 32
	return l0
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto c
	}
	return 0
}
func Fn23796(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23911872
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto b
	}
c:
	Fn24872(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	i = m.G0
	m.G0 = i + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto c
	}
d:
	return
}
func Fn23914(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, c, h, i, d, j, k, e, l, n, b int32
	f = Fn25519(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = Fn23915(m, f, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < i {
		b = 0
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	e = m.T0[k].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn25951(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e != 0 {
		b = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	b = 0
b:
	return b
a:
	return 0
}
func Fn23918(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, h, e, i, j, f, k, l, b int32
	c = Fn23915(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < h {
		b = d
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	f = m.T0[j].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn25951(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f != 0 {
		b = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	b = 0
b:
	return b
a:
	return 0
}
func Fn23945(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e int32
	var f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	d = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 24307284
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 25
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 23916132
	f = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn26687(m, l0, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn23952(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e int32
	var f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	d = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 24307284
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 13
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 23916316
	f = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn26687(m, l0, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn23960(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e int32
	var f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	d = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 24307284
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 11
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 23916588
	f = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn26687(m, l0, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn23976(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e int32
	var f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	d = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 24307284
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 9
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 23916976
	f = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn26687(m, l0, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn23997(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e int32
	var f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	d = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 24307284
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 12
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 23917420
	f = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn26687(m, l0, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn23998(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k int32
	_, _, _, _, _ = b, d, f, h, j
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23917392
	b = Fn26647(m, l0+376)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn26647(m, l0+312)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 23917532
	f = Fn26647(m, l0+244)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn23981(m, l0+68)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn26647(m, l0+4)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return l0
	}
a:
	return 0
}
func Fn24002(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e int32
	var f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	d = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 8
	*(*int32)(unsafe.Add(b, uint32(l0))) = 24307284
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 23917568
	f = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn26687(m, l0, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn24004(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e int32
	var f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	d = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 24307284
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 12
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 23917632
	f = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn26687(m, l0, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn24024(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e int32
	var f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	d = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 24307284
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 10
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 23918578
	f = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn26687(m, l0, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn24026(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e int32
	var f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	d = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 24307284
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 13
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 23918600
	f = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn26687(m, l0, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn24028(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e int32
	var f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	d = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 24307284
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 12
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 23918664
	f = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn26687(m, l0, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn24030(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e int32
	var f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	d = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 24307284
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 11
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 23918690
	f = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn26687(m, l0, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn24031(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, d, b, e, f, k, g, l, c, n, o, p, q, r, s int32
	var t, u, h, v int32
	_ = u
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if i == 0 {
		goto b
	}
c:
	return
b:
	j = m.G0
	d = 16
	b = j - d
	m.G0 = b
	e = 0
	f = l0 + 4
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	g = e - k
	l = m.G0
	c = l - d
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n == e {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = Fn25721(m, o, g, l1+8)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = Fn25721(m, q, g, l1+32)
	a = m.M
	if (p|r)&255 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = Fn25721(m, s, t, c+12)
	a = m.M
a:
	m.G0 = c + 16
	h = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if h != 0 {
		goto d
	}
e:
	m.G0 = b + 16
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn23543(m, l1, h, b+12)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto e
	}
	return
}
func Fn24032(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e int32
	var f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	d = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 24307284
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 7
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 23918752
	f = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn26687(m, l0, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn24052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b int32
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23919604
	if l4 != 0 {
		b = 2
	} else {
		b = 3
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	return l0
}
func Fn24061(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, i, j, k int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23919800
	Fn24062(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if b != 0 {
		goto d
	}
b:
	i = Fn24694(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = m.G0
	m.G0 = k + 32
	return i
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.T0[g].(func(*base.Module, int32))(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24071(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, d, b, g, c, h, i, j, k, l int32
	var n, o, e, p int64
	_ = h
	f = m.G0
	d = 16
	b = f - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = m.G0
	c = g - d
	m.G0 = c
	h = Fn27704(m, c)
	a = m.M
	n = *(*int64)(unsafe.Add(a, uint32(c)))
	o = *(*int64)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + d
	e = 1000
	p = base.I64_div_s(o, e)
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	m.T0[j].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l0, base.F64_convert_i64_s(n*e+p), 0, b+8, b+4, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.G0 = b + 16
	return l
}
func Fn24112(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23921020
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	h = m.G0
	m.G0 = h + 32
	return l0
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto c
	}
	return 0
}
func Fn24113(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23921020
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	Fn24872(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	i = m.G0
	m.G0 = i + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto c
	}
d:
	return
}
func Fn24170(m *base.Module, l0 int32) int32 {
	var a, b, c, d, e, f int32
	a = l0 + 1
	b = 18
	c = base.I32_div_s(a, b)
	d = base.I32_rem_s(c, int32(254))
	e = base.I32_div_s(a, int32(4572))
	f = base.I32_rem_s(e, int32(251))
	return (a-c*b)*14 + 2 | (d<<8 + 512) | (f<<16 + 262144) | -33554432
}
func Fn24171(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, c, i, j, k int32
	_, _ = d, f
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23926868
	b = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if b != 0 {
		goto c
	}
d:
	c = l0 + 16
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if i != 0 {
		goto e
	}
b:
	return l0
c:
	d = Fn26647(m, b+68)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn26647(m, b+4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn24872(m, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto d
	}
a:
	return 0
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn25407(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e int32
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 10
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	b = Fn26640(m, l0+16, l2)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = 0
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	if 32 <= uint32(d) {
		goto c
	}
b:
	return l0
a:
	return 0
c:
	Fn24204(m, l0, b, l3)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24286(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, f, a, c, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(l1) < uint32(e) {
		f = *(*int32)(unsafe.Add(b, uint32(l0)+32))
		a = f
		for {
			c = *(*int32)(unsafe.Add(b, uint32(a)))
			if uint32(c) <= uint32(l1|65535) {
				a = a + 4
				continue
			}
			break
			break
		}
		d = c<<24 + l1
	} else {
		d = l1
	}
	return d
}
func Fn24305(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, d, f, c, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e < 2 {
		goto b
	}
	d = Fn25405(m, 824)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	c = Fn24281(m, d, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn25951(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i + 1
	return c
b:
	return b
a:
	return 0
c:
	return 0
}
func Fn24340(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, i, c, j, d, e, k, l int32
	f = l1
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(f)
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if h&1 != 0 {
		i = 2
		*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(i)
	} else {
	}
	c = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if d < c {
		e = j
	} else {
		e = d >> 5
	}
	k = Fn26644(m, l0, c, e, b+14, 0, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	m.G0 = b + 16
	return k
}
func Fn24461(m *base.Module, l0 int32, l1 float64, l2 int32) int32 {
	b := m.M
	var c, e, a, f, g, h, i, j, d int32
	c = 0
	e = m.G0
	a = e - 16
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, uint32(l2)))
	if f <= c {
		goto a
	}
	d = c
b:
	m.G0 = a + 16
	return d
a:
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+24))
	m.T0[h].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l0, l1, 0, a+12, a+8, l2)
	b = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(b, uint32(a)+8))
		d = base.B2i32(j != 0)
		goto b
	}
	return 0
}
func Fn24475(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23933612
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if b != 0 {
		goto b
	}
c:
	h = Fn26877(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	j = m.G0
	m.G0 = j + 32
	return h
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto c
	}
d:
	return 0
}
func Fn24476(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23933612
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if b != 0 {
		goto c
	}
d:
	h = Fn26877(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn24872(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = m.G0
	m.G0 = k + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto d
	}
a:
	return
}
func Fn24499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = m.G0
	m.G0 = b - 32
	c = m.G0
	if c < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		e = *(*int32)(unsafe.Add(a, uint32(d)+24))
		f = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l0, l2, l3)
		a = m.M
		g = m.ExcPending
		if g != 0 {
			return
		}
		if f == 0 {
		} else {
			if l2 == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				base.MemoryCopy(m, h+l3, l1, l2)
			}
		}
		i = m.G0
		m.G0 = i + 32
		return
	}
}
func Fn24519(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, f, c, g, e, h, i int32
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	b = base.I32_extend16_s(d)
	if d&17 != 0 {
		c = 0
	} else {
		if b&2 != 0 {
			c = l1 + 6
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
			c = f
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < 0 {
		e = g
	} else {
		e = b >> 5
	}
	h = Fn24517(m, l0, c, e, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	return h
}
func Fn24535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, f, c, g, e, h, i int32
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	b = base.I32_extend16_s(d)
	if d&17 != 0 {
		c = 0
	} else {
		if b&2 != 0 {
			c = l1 + 6
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
			c = f
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < 0 {
		e = g
	} else {
		e = b >> 5
	}
	h = Fn24536(m, l0, c, e, l2, l3)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	return h
}
func Fn24596(m *base.Module, l0 int32) {
	b := m.M
	var c, d, a, e, f, g int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	c = l0 - 4
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d != 0 {
		goto d
	}
e:
	Fn24872(m, c)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto c
d:
	a = d<<6 + l0 + -64
f:
	e = Fn26647(m, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if l0 != e {
		a = a + -64
		goto f
	}
	goto e
a:
	return
}
func Fn24610(m *base.Module) int32 {
	a := m.M
	var b, c, f, g, d, h, i, e, j int32
	b = *(*int32)(unsafe.Add(a, _consts[187]))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c != 0 {
		goto c
	}
	d = b
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn26371(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[187]))
	if e != 0 {
		goto e
	}
b:
	*(*int32)(unsafe.Add(a, _consts[187])) = 0
	return 1
c:
	Fn24872(m, c)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		g = *(*int32)(unsafe.Add(a, _consts[187]))
		d = g
		goto d
	}
a:
	return 0
e:
	Fn24872(m, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24633(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, g, e, h, b, i int32
	Fn26494(m, 25704444)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if c != 0 {
		b = c
		goto b
	}
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < g {
		b = d
		goto b
	}
	e = Fn24738(m, l0+284, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = e
	b = e
b:
	i = *(*int32)(unsafe.Add(a, _consts[188]))
	Fn27779(m, i)
	a = m.M
	return b
a:
	return 0
}
func Fn24697(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, d, h, e, i, f, j, k, l, n, o, c int32
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	d = Fn24698(m, l0, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d != 0 {
		c = d
		goto b
	}
	e = Fn24699(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto b
	}
	f = Fn24691(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+48))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn24761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, i, c, d, j, g, k, l, n, e, h, o, b int32
	f = 0
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f < i {
		b = f
		goto a
	}
	c = 1
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d == 0 {
		b = c
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	if j != 0 {
		goto b
	}
	h = d
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 <= o {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	b = c
a:
	return b
b:
	g = 0
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k <= g {
		e = g
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l+0)))
	e = n
d:
	if e == 0 {
		b = c
		goto a
	}
	h = e
	goto c
}
func Fn24763(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23939332
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto b
	}
c:
	Fn24872(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	i = m.G0
	m.G0 = i + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto c
	}
d:
	return
}
func Fn24766(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, i, j, k, d int32
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == c {
		return 1
	}
	if b == 0 {
		d = e
	} else {
		if c == 0 {
			d = e
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(b)))
			g = *(*int32)(unsafe.Add(a, uint32(c)))
			if f != g {
				d = e
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b)+4))
				i = *(*int32)(unsafe.Add(a, uint32(c)+4))
				if h != i {
					d = e
				} else {
					j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
					k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
					d = base.B2i32(j == k)
				}
			}
		}
	}
	return d
}
func Fn24768(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, c, g, h, i, j, k, l, n int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if b != 0 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c != 0 {
		goto e
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn26371(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn26371(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.T0[e].(func(*base.Module, int32))(m, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto d
	}
a:
	return
e:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.T0[h].(func(*base.Module, int32))(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24791(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, c, f, g int32
	b = Fn25405(m, 8)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
b:
	return b
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 23939596
	Fn26494(m, 25705056)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f + 1
	g = *(*int32)(unsafe.Add(a, _consts[189]))
	Fn27779(m, g)
	a = m.M
	goto b
	goto b
}
func Fn24812(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, c, k, l, n, d int32
	_ = l
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if e&1 != 0 {
		goto c
	}
	f = e & 30
d:
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(f)
	b = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 < b {
		c = b
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h <= l1 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i+l1<<2)))
	c = j
a:
	if c == 0 {
		d = b
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if k == 0 {
		d = b
		goto b
	}
	l = Fn26641(m, l2, c+4, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	d = 1
b:
	return d
c:
	f = 2
	goto d
e:
	return 0
}
func Fn24813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, c, k, l, n, d int32
	_ = l
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if e&1 != 0 {
		goto c
	}
	f = e & 30
d:
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(f)
	b = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 < b {
		c = b
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h <= l1 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i+l1<<2)))
	c = j
a:
	if c == 0 {
		d = b
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if k != 0 {
		d = b
		goto b
	}
	l = Fn26641(m, l2, c+4, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	d = 1
b:
	return d
c:
	f = 2
	goto d
e:
	return 0
}
func Fn24826(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23939856
	b = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if b != 0 {
		goto b
	}
c:
	h = Fn26877(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	j = m.G0
	m.G0 = j + 32
	return h
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto c
	}
d:
	return 0
}
func Fn24827(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23939856
	b = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if b != 0 {
		goto c
	}
d:
	h = Fn26877(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn24872(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = m.G0
	m.G0 = k + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto d
	}
a:
	return
}
func Fn24829(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23939908
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b != 0 {
		goto b
	}
c:
	Fn24872(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	i = m.G0
	m.G0 = i + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto c
	}
d:
	return
}
func Fn24860(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23940104
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b != 0 {
		goto b
	}
c:
	Fn24872(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	i = m.G0
	m.G0 = i + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto c
	}
d:
	return
}
func Fn24879(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, f, g, h, i, j, k, l, n, o, b int32
	c = 0
	if l0 == l1 {
		return 1
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = 4
	f = *(*int32)(unsafe.Add(a, uint32(e-d)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(h-d)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if g != j {
		b = c
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		l = *(*int32)(unsafe.Add(a, uint32(l1)+68))
		if k != l {
			b = c
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(l0)+72))
			o = *(*int32)(unsafe.Add(a, uint32(l1)+72))
			b = base.B2i32(n == o)
		}
	}
	return b
}
func Fn24885(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l int32
	if l0 == l1 {
		return 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = 4
	d = *(*int32)(unsafe.Add(a, uint32(c-b)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(f-b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e != h {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	return base.B2i32(i == j) & base.B2i32(k == l)
}
func Fn24888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, c int32
	_ = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23940836
	b = Fn26640(m, l0+4, l1)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23940944
	return l0
}
func Fn24908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, i, e, f, c int32
	var g, d, h float64
	b = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if i <= b {
		c = b
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
		if e == 0 {
			c = b
		} else {
			g = *(*float64)(unsafe.Add(a, uint32(e)))
			f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
			if f == 2 {
				d = g
			} else {
				d = base.F64_sub(g, base.F64_convert_i32_s(l1))
			}
			if f != 0 {
				h = d
			} else {
				h = base.F64_sub(d, base.F64_convert_i32_s(l2))
			}
			*(*float64)(unsafe.Add(a, uint32(l3))) = h
			c = 1
		}
	}
	return c
}
func Fn24939(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, c, d, h, i, j, k, l, n, e, f int32
	_ = k
	b = 0
	g = m.G0
	c = g - 48
	m.G0 = c
	d = Fn25527(m, c+12, l0, b, b, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn24310(m, d, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn25523(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.G0 = c + 48
	e = 0
	if n <= e {
		goto b
	}
	f = e
c:
	return f
a:
	return 0
b:
	f = i
	goto c
}
func Fn24961(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, c, b, d, e, f, i, j, k, l int32
	_ = j
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		c = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+360)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
		b = *(*int32)(unsafe.Add(a, uint32(l0)+364))
		if b != 0 {
			*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
			d = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
			if d&1 != 0 {
				e = 2
			} else {
				e = d & 30
			}
			*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(e)
		} else {
		}
		f = *(*int32)(unsafe.Add(a, uint32(l0)+376))
		i = *(*int32)(unsafe.Add(a, uint32(f)+28))
		j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, l1, 0)
		a = m.M
		k = m.ExcPending
		if k != 0 {
			return
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+380)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+384)) = l1
		l = m.G0
		m.G0 = l + 32
		return
	}
}
func Fn24979(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, e, f, c, g, h int32
	d = m.G0
	a = d - 16
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l2)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	c = 8
	g = Fn24989(m, f+c, e+c, l0, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	m.G0 = a + 16
	return 0 - g
}
func Fn25114(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23943548
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto b
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn25407(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	j = m.G0
	m.G0 = j + 32
	return l0
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto c
	}
d:
	return 0
}
func Fn25115(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23943548
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn25407(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn24872(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = m.G0
	m.G0 = k + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto d
	}
a:
	return
}
func Fn25123(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, g, h, e, i, j, k, l, c int32
	b = 0
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1110)))
	d = l1 - f
	if d < b {
		c = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+1112))
	if g <= d {
		c = b
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	e = *(*int32)(unsafe.Add(a, uint32(h+d<<2)))
	if e == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = k
a:
	return c
b:
	return 0
}
func Fn25124(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, g, h, e, i, j, k, l, c int32
	b = 0
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1110)))
	d = l1 - f
	if d < b {
		c = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+1112))
	if g <= d {
		c = b
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	e = *(*int32)(unsafe.Add(a, uint32(h+d<<2)))
	if e == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+20))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = k
a:
	return c
b:
	return 0
}
func Fn25161(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 23944044
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23943992
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto b
	}
c:
	h = m.G0
	m.G0 = h + 32
	return l0
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto c
	}
	return 0
}
func Fn25163(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 23944044
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23943992
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto b
	}
c:
	Fn24872(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	i = m.G0
	m.G0 = i + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto c
	}
d:
	return
}
func Fn25170(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, i, c, j, k, l, n, o, d, p int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c = m.T0[i].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = base.B2i32(n != 0)
d:
	p = m.G0
	m.G0 = p + 32
	return d
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = 1
	goto d
a:
	return 0
}
func Fn25171(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, i, c, j, k, l, n, o, d, p int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c = m.T0[i].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = base.B2i32(n != 0)
d:
	p = m.G0
	m.G0 = p + 32
	return d
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = 1
	goto d
a:
	return 0
}
func Fn25172(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, b, g, h, c, i, j, k, l, n int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f != 0 {
		goto b
	}
c:
	n = m.G0
	m.G0 = n + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+20))
	m.T0[k].(func(*base.Module, int32, int32))(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
d:
	return
}
func Fn25173(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, b, g, h, c, i, j, k, l, n int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != 0 {
		goto b
	}
c:
	n = m.G0
	m.G0 = n + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+20))
	m.T0[k].(func(*base.Module, int32, int32))(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
d:
	return
}
func Fn25185(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, e, h, i, j, k, l, n, o int32
	var d int64
	_ = n
	f = 0
	g = m.G0
	c = g - 160
	m.G0 = c
	b = c + 8
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + 60
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24307056
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307000
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+64))
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, e, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn26560(m, l1, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn26540(m, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = c + 160
		return
	}
a:
	return
}
func Fn25186(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, e, h, i, j, k, l, n, o int32
	var d int64
	_ = n
	f = 0
	g = m.G0
	c = g - 160
	m.G0 = c
	b = c + 8
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + 60
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24307056
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307000
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+64))
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, e, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn26560(m, l1, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn26540(m, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = c + 160
		return
	}
a:
	return
}
func Fn25279(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, d, f, c, g int32
	b = Fn25405(m, 80)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
c:
	return b
a:
	return 0
b:
	d = Fn25293(m, b, l0, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 23946792
	c = Fn25405(m, 96)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = c
	goto c
d:
	base.MemoryCopy(m, c, int32(23947072), int32(96))
	goto e
}
func Fn25294(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	_ = h
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23947664
	b = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if b != 0 {
		goto b
	}
c:
	h = Fn26647(m, l0+4)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	j = m.G0
	m.G0 = j + 32
	return l0
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto c
	}
d:
	return 0
}
func Fn25330(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, i, j, c int32
	d = *(*int32)(unsafe.Add(a, _consts[190]))
	if d == 2 {
		goto b
	}
	e = Fn26496(m, 25705700)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	Fn25329(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn26497(m, 25705700)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	b = *(*int32)(unsafe.Add(a, _consts[191]))
	if b != 0 {
		goto c
	}
	c = 0
d:
	return c
a:
	return 0
c:
	i = Fn26376(m, b, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = i
	goto d
}
func Fn25336(m *base.Module) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[192]))
	if b != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[193])) = 0
	h = m.G0
	m.G0 = h + 32
	return 1
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(a, _consts[192])) = 0
		goto c
	}
	return 0
}
func Fn25343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l int32
	_, _, _ = e, g, k
	b = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < b {
		goto b
	}
	if l2 == 2 {
		goto c
	}
	i = Fn25485(m, l1+40, l1+4, l2, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn25528(m, l0, i)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
b:
	c = Fn25541(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn25528(m, l0, c)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
c:
	g = Fn25528(m, l0, l1+76)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return
}
func Fn25349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, f, c, d, g, h, i, j, b int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l5)))
	if e < f {
		b = e
		goto a
	}
	c = 1
	d = l1 - l0
	if d <= 0 {
		b = c
		goto a
	}
	if l4 != 0 {
		goto b
	}
c:
	if l3&16384 != 0 {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.T0[i].(func(*base.Module, int32, int32, int32))(m, l2, l0, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	b = c
a:
	return b
b:
	Fn25419(m, l4, d)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto c
	}
d:
	return 0
}
func Fn25356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, c, e, f, d, g, h int32
	b = 0
	if base.B2i32(l1 <= l4)&base.B2i32(b < l1) == b {
		c = 0
		*(*int32)(unsafe.Add(a, uint32(l5))) = c
		return c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = e - f
	if l1 <= d {
		*(*int32)(unsafe.Add(a, uint32(l5))) = d
		g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		return g + h
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = l4
	return l3
}
func Fn25362(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, c, h, i, j, k, l int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23948744
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		goto e
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn25407(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn25973(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return k
c:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if d != 0 {
		goto f
	}
g:
	Fn24872(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn25407(m, e)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto g
	}
a:
	return 0
e:
	Fn24872(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25367(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, b, f, g, d, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(e+l1<<3)))
	if 0 <= b {
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		g = int32(*(*uint8)(unsafe.Add(a, uint32(f+b))))
		return g
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d+(b^-1)))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d-b))))
	return h<<8 | i
}
func Fn25380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b, n int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+60))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if l1 != 0 {
		goto c
	}
	b = g
d:
	n = m.G0
	m.G0 = n + 32
	return b
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+68))
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l0, l2, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = k
	goto d
}
func Fn25393(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, g, b, h, i, e, j, c int32
	d = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < f {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	b = Fn25405(m, g+1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = i + 1
	if e == 0 {
		c = b
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, b, j, e)
	c = b
a:
	return c
b:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	return 0
}
func Fn25400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, i, j int32
	c = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = Fn25396(m, l0, d+2, 0, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 1
		g = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(c)
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		j = 0
		*(*uint8)(unsafe.Add(a, uint32(h+i))) = uint8(j)
	} else {
	}
	return l0
}
func Fn25407(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	if l0 != 23949024 {
		goto c
	}
a:
	g = m.G0
	m.G0 = g + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *(*int32)(unsafe.Add(a, _consts[194]))
	if b == 0 {
		Fn27978(m, l0)
		a = m.M
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[195]))
	m.T0[b].(func(*base.Module, int32, int32))(m, e, l0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto a
	}
	return
}
func Fn25411(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, b, c int32
	if l0 != 0 {
		a = l0
		for {
			b = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
			if uint32((b-65)&255) < 26 {
				c = b | 32
			} else {
				c = b
			}
			*(*uint8)(unsafe.Add(d, uint32(a))) = uint8(c)
			if c&255 != 0 {
				a = a + 1
				continue
			}
			break
			break
		}
	} else {
	}
	return l0
}
func Fn25412(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, b, c int32
	if l0 != 0 {
		a = l0
		for {
			b = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
			if uint32((b-97)&255) < 26 {
				c = b - 32
			} else {
				c = b
			}
			*(*uint8)(unsafe.Add(d, uint32(a))) = uint8(c)
			if c&255 != 0 {
				a = a + 1
				continue
			}
			break
			break
		}
	} else {
	}
	return l0
}
func Fn25483(m *base.Module) int32 {
	a := m.M
	var d, e, c, f, g, b int32
	d = *(*int32)(unsafe.Add(a, _consts[196]))
	Fn25407(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	*(*int32)(unsafe.Add(a, _consts[197])) = c
	*(*int32)(unsafe.Add(a, _consts[196])) = c
	f = *(*int32)(unsafe.Add(a, _consts[198]))
	Fn25407(m, f)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		b = 0
		*(*int32)(unsafe.Add(a, _consts[199])) = b
		*(*int32)(unsafe.Add(a, _consts[198])) = b
		*(*int32)(unsafe.Add(a, _consts[200])) = b
		return 1
	}
a:
	return 0
}
func Fn25508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = l0 + 44
	c = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if c == 768 {
		goto b
	}
	Fn25495(m, b, 8506766, 0, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
c:
	f = Fn25499(m, l0, 3, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
b:
	Fn25494(m, b, 8506766, 0, l1, l2)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		goto c
	}
a:
	return 0
}
func Fn25509(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = l0 + 44
	c = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if c == 768 {
		goto b
	}
	Fn25495(m, b, 8497038, 0, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
c:
	f = Fn25499(m, l0, 4, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
b:
	Fn25494(m, b, 8497038, 0, l1, l2)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		goto c
	}
a:
	return 0
}
func Fn25519(m *base.Module) int32 {
	a := m.M
	var e, b, f, c, g, h, i, d int32
	e = m.G0
	b = e - 16
	m.G0 = b
	Fn26494(m, 25705880)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[201]))
	g = *(*int32)(unsafe.Add(a, _consts[202]))
	Fn27779(m, g)
	a = m.M
	if c == 0 {
		goto b
	}
	d = c
c:
	m.G0 = b + 16
	return d
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	h = Fn25512(m, b+12)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = h
	goto c
}
func Fn25536(m *base.Module, l0 int32) int32 {
	b := m.M
	var n, o, g, h, a, d, c, i, p, e, j, q, k, l, f int32
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	switch n {
	case 0:
		a = 9355702
		goto a
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	d = Fn27955(m, a)
	b = m.M
	c = 0
	if a == c {
		f = c
		goto b
	}
	if d <= 0 {
		f = c
		goto b
	}
	i = 32
	p = base.I32_div_s(d-i, i)
	e = a
	j = c
e:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	k = q + j*37
	l = e + p + 1
	if uint32(l) < uint32(a+d) {
		e = l
		j = k
		goto e
	}
	f = k
b:
	return f
d:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	g = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if g != 0 {
		goto f
	}
	h = 9355702
g:
	a = h
	goto a
c:
	a = l0 + 19
	goto a
f:
	h = g
	goto g
}
func Fn25540(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, c, g, h, d, i, j int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch e {
	case 0:
		d = 9355702
		goto a
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = Fn26447(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	return i
c:
	d = l0 + 19
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if b != 0 {
		goto e
	}
	c = 9355702
f:
	g = Fn26447(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	return g
e:
	c = b
	goto f
b:
	return 0
}
func Fn25556(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, f, c, l, d, g, h, i, n, j, o, e int32
	b = 0
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b < k {
		e = b
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+108))
		if f != 0 {
			c = f
		} else {
			c = 9355702
		}
		l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		if l == 0 {
			e = b
		} else {
			d = c
			g = b
			for {
				h = 1
				i = g + h
				n = Fn27955(m, d)
				a = m.M
				j = n + d + h
				o = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
				if o != 0 {
					d = j
					g = i
					continue
				}
				break
				break
			}
			e = i
		}
	}
	return e
}
func Fn25557(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, i, b, j, f, c, g, h, d int32
	e = 0
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e < i {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if j == 0 {
		goto a
	}
	f = Fn27955(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = b + f + 1
	if l1 != 0 {
		g = b
		h = f
		goto b
	}
	d = b
c:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	d = g
	goto c
a:
	c = 0
	if l1 == c {
		d = c
		goto c
	}
	g = c
	h = e
	goto b
}
func Fn25612(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, b, c, f, g, h int32
	var i, d float64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	b = e + l1<<4
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c&-2 == 12 {
		goto a
	}
	d = float64(0)
b:
	return d
a:
	if c != 12 {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		h = int32(*(*int16)(unsafe.Add(a, uint32(b)+10)))
		i = *(*float64)(unsafe.Add(a, uint32(g+h<<3)))
		d = i
		goto b
	}
	f = int32(*(*int16)(unsafe.Add(a, uint32(b)+10)))
	return base.F64_convert_i32_s(f)
}
func Fn25772(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24038636
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto b
	}
c:
	Fn24872(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	i = m.G0
	m.G0 = i + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto c
	}
d:
	return
}
func Fn25778(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24038668
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto b
	}
c:
	Fn24872(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	i = m.G0
	m.G0 = i + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto c
	}
d:
	return
}
func Fn25795(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, C, e, c, f, d, r, s, g, t, u, h, i, v, w, x int32
	var y, z, l, D, j, n, A, B, o, E, p, F, G, H, k, I int32
	var q, J, K, L int32
	_, _ = D, G
	b = 0
	C = m.G0
	e = C - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	f = c + 24
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = f + d<<2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if b < s {
		p = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = f + g<<2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u < b {
		p = b
		goto a
	}
	if b == s {
		goto c
	}
	if b != u {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	o = t
b:
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	p = 1
a:
	if p == 0 {
		goto e
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	I = 0
	q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	J = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+232)) = J
	*(*uint8)(unsafe.Add(a, uint32(q)+288)) = uint8(I)
	K = *(*int32)(unsafe.Add(a, uint32(k)+20))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(k+K<<1+536))))
	*(*int32)(unsafe.Add(a, uint32(q)+236)) = L
	m.G0 = e + 16
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	o = r
	goto b
d:
	if d != g {
		goto g
	}
	A = d
h:
	B = (A - 1) & 127
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = B
	o = f + B<<2
	goto b
g:
	h = d
	i = g
i:
	if i < h {
		goto j
	}
	v = 0
k:
	w = 2
	x = base.I32_div_s(h+i+v, w)
	y = 127
	z = x & y
	l = *(*int32)(unsafe.Add(a, uint32(f+z<<(uint(w)%32))))
	D = base.B2i32(b < l)
	if b < l {
		goto l
	}
	j = (x + 1) & y
m:
	if b < l {
		goto n
	}
	n = i
o:
	if j != n {
		h = j
		i = n
		goto i
	}
	A = j
	goto h
j:
	v = 128
	goto k
l:
	j = h
	goto m
n:
	n = z
	goto o
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	G = Fn25819(m, F, 0, e+12)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto f
	}
	return 0
}
func Fn25844(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, b, i, j, k, l, n, o int32
	_ = l
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d != 0 {
		goto d
	}
	b = c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	i = Fn25826(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn24872(m, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn26647(m, l0+4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn24872(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
d:
	e = Fn25826(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn24872(m, e)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		b = h
		goto e
	}
a:
	return
}
func Fn25847(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, e, f, b, g, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn26376(m, d, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if c == 0 {
		return 0
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+68))
	b = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)+8))
		i = *(*int32)(unsafe.Add(a, uint32(h)+16))
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = i
		return l0 + 16
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	return b + 24
}
func Fn25871(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n, o int32
	_, _ = f, i
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+36))
	f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 47
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(h)
	i = Fn26628(m, l1, b+14, 0, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = b + 16
		return n
	}
a:
	return 0
}
func Fn25875(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	_ = h
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24040804
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto b
	}
c:
	h = Fn26647(m, l0+8)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	j = m.G0
	m.G0 = j + 32
	return l0
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto c
	}
d:
	return 0
}
func Fn25878(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	_ = f
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if c != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn26385(m, i, l0+8)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn25405(m, 64)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
b:
	Fn26378(m, d, b, l0, l2)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
d:
	f = Fn26640(m, b, l0+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, b, c, e, f, g, h, i, j, k, l, n int32
	_, _ = f, l
	d = m.G0
	b = d - 48
	m.G0 = b
	c = Fn25525(m, b+12)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn25588(m, l2, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+84))
	j = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, c, -1, base.B2i32(l3 == 0), l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn25523(m, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 48
		return j
	}
a:
	return 0
}
func Fn25964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var e, a, f, g, h, i, b, j, k, l, n, o, p, q, c, d int32
	_ = p
	e = m.G0
	a = e + -64
	m.G0 = a
	f = Fn25960(m, l1)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn26552(m, f, l0)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	d = l1
c:
	m.G0 = a - -64
	return d
a:
	return 0
b:
	b = Fn26640(m, a, l0)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn25960(m, l2)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn26552(m, k, b)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn26647(m, b)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	c = -1
e:
	d = c
	goto c
d:
	c = l2
	goto e
}
func Fn25968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, d, e, c, f, g, h, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l2 < b {
		d = l2
	} else {
		d = b
	}
	e = 0
	if e <= l2 {
		c = d
	} else {
		c = e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + c
	f = b - c
	if l3 < f {
		g = l3
	} else {
		g = f
	}
	h = 0
	if h <= l3 {
		i = g
	} else {
		i = h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	return l0
}
func Fn25980(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, f, g, h, i, j, k, l, n, o, b int32
	c = 0
	if l0 == l1 {
		return 1
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = 4
	f = *(*int32)(unsafe.Add(a, uint32(e-d)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(h-d)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if g != j {
		b = c
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		if k != l {
			b = c
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
			b = base.B2i32(n == o)
		}
	}
	return b
}
func Fn25984(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+20))
	m.T0[f].(func(*base.Module, int32, int32))(m, b, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+68))
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l1, h, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	n = m.G0
	m.G0 = n + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn26066(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, f, g, b, q, r, A, L, s, o, N, t, u, O, B, C int32
	var D, E, h, d, i, j, k, c, v, w, F, P, x, p, Q, y int32
	var z, R, G, H, I, J, l, e, K int32
	if 65536 <= l1 {
		goto k
	}
	i = l1
l:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
		goto m
	}
	k = j + 2
	c = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= v {
		goto n
	}
	if uint32(c) < 48 {
		goto o
	}
	if uint32(c) < 64 {
		goto p
	}
	if base.I32_extend16_s(c) < 0 {
		goto e
	}
	x = c & 63
	if uint32(c) < 16448 {
		p = k
		goto g
	}
	if 32704 <= uint32(c) {
		goto q
	}
	p = j + 4
g:
	if 47 < uint32(x) {
		y = p
		z = x
		goto h
	}
	Q = Fn26064(m, l0, p, x, i)
	a = m.M
	e = Q
a:
	K = e
r:
	return K
k:
	n = (int32(uint32(l1)>>10) + 55232) & 65535
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto s
	}
	g = f + 2
	b = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= q {
		goto t
	}
	if uint32(b) < 48 {
		goto u
	}
	if uint32(b) < 64 {
		goto v
	}
	if base.I32_extend16_s(b) < 0 {
		goto f
	}
	s = b & 63
	if uint32(b) < 16448 {
		o = g
		goto i
	}
	if 32704 <= uint32(b) {
		goto w
	}
	o = f + 4
i:
	if 47 < uint32(s) {
		t = o
		u = s
		goto j
	}
	N = Fn26064(m, l0, o, s, n)
	a = m.M
	d = N
b:
	if d&1 == 0 {
		K = 0
		goto r
	}
	i = l1&1023 | 56320
	goto l
s:
	d = 0
	goto b
c:
	d = h
	goto b
f:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	h = E
	goto c
t:
	if n != b {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q - r
	if q != 0 {
		h = r
		goto c
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(A) < 64 {
		h = r
		goto c
	}
	d = int32(uint32(A)>>15) ^ 3
	goto b
u:
	L = Fn26064(m, l0, g, b, n)
	a = m.M
	d = L
	goto b
j:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if n != O {
		goto f
	}
	B = t + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u - 49
	C = 1
	if u != 48 {
		h = C
		goto c
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if uint32(D) < 64 {
		h = C
		goto c
	}
	d = int32(uint32(D)>>15) ^ 3
	goto b
v:
	t = g
	u = b
	goto j
w:
	o = f + 6
	goto i
m:
	e = 0
	goto a
d:
	e = l
	goto a
e:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	l = J
	goto d
n:
	if i != c {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v - w
	if v != 0 {
		l = w
		goto d
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if uint32(F) < 64 {
		l = w
		goto d
	}
	e = int32(uint32(F)>>15) ^ 3
	goto a
o:
	P = Fn26064(m, l0, k, c, i)
	a = m.M
	e = P
	goto a
h:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if i != R {
		goto e
	}
	G = y + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z - 49
	H = 1
	if z != 48 {
		l = H
		goto d
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if uint32(I) < 64 {
		l = H
		goto d
	}
	e = int32(uint32(I)>>15) ^ 3
	goto a
p:
	y = k
	z = c
	goto h
q:
	p = j + 6
	goto g
}
func Fn26167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j int32
	b = m.G0
	m.G0 = b - 32
	c = m.G0
	if c < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.T0[e].(func(*base.Module, int32, int32, int32))(m, d, 0, 55295)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.T0[h].(func(*base.Module, int32, int32, int32))(m, g, 57344, 1114111)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = m.G0
	m.G0 = j + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn26172(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, f, e, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		goto a
	}
b:
	return
a:
	b = 0
c:
	d = *(*int32)(unsafe.Add(a, uint32(b+c)))
	if d != 0 {
		goto d
	}
e:
	e = b + 4
	if e != 80 {
		b = e
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn25407(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto b
d:
	Fn26157(m, d)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto e
	}
f:
	return
}
func Fn26196(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, g, f, h, i, j int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == c {
		goto a
	}
	b = c
b:
	e = *(*int32)(unsafe.Add(a, uint32(b+d)))
	if e != 0 {
		goto c
	}
d:
	f = b + 4
	if f != 80 {
		b = f
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+34)))
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn25407(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
a:
	return
c:
	Fn26157(m, e)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto d
	}
e:
	return
}
func Fn26214(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, a, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	a = d & 15
	if l1 <= 1 {
		goto b
	}
	if a != 1 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+52)) = 1
a:
	return
b:
	if a != 0 {
		goto d
	}
	c = 8
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+48)) = c
	if l1 == 1 {
		goto a
	}
	if a == 1 {
		goto c
	}
	goto a
d:
	c = 0
	goto e
}
func Fn26224(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = c & 15
	if uint32(b) <= 2 {
		if b != 2 {
		} else {
			d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
			if d != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 24289276
				e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
				*(*int32)(unsafe.Add(a, uint32(e))) = 65023
			}
		}
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 4294967296
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return
}
func Fn26266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k int32
	b = m.G0
	m.G0 = b - 32
	c = m.G0
	if c < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.T0[e].(func(*base.Module, int32, int32, int32))(m, d, 0, 127)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+24))
	Fn26284(m, i, l1, l2, 5, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = m.G0
	m.G0 = k + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn26295(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, g, h, c, i, d, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b != 0 {
		goto c
	}
d:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+30)))
	if f != 0 {
		goto e
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if c != 0 {
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if d != 0 {
		goto i
	}
b:
	return
c:
	Fn25407(m, b)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto d
	}
a:
	return
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn25407(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto f
g:
	Fn26156(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto h
i:
	Fn25407(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn26314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, f, c, g, h, d int32
	b = 0
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e <= b {
		goto a
	}
	d = b
b:
	return d
a:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f != 0 {
		c = l1 + 260
		g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		base.MemoryCopy(m, c, g, int32(84))
		h = 1
		*(*uint8)(unsafe.Add(a, uint32(l1)+34)) = uint8(h)
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c
		d = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 344
	return 0
}
func Fn26346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, g, c int32
	if l2 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d <= 0 {
		goto b
	}
	c = 0
c:
	return c
a:
	return 0
b:
	if l1 != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return 0
f:
	b = 0
	f = Fn26347(m, 8581250, l0, l1, b, b, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto g
	}
	c = f
	goto c
d:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if e != 0 {
		goto f
	}
	goto e
g:
	return 0
}
func Fn26350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, d, e, f, g, c int32
	b = 0
	if l5 == b {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l5)))
	if d <= 0 {
		goto c
	}
	c = b
d:
	return c
b:
	return 0
c:
	if l2 == 0 {
		goto a
	}
	if l3 == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if e != 0 {
		goto e
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	return 0
e:
	f = Fn26347(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto d
	}
	return 0
}
func Fn26355(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, b, g, h, e int32
	var c int64
	d = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f <= d {
		goto a
	}
	e = d
b:
	return e
a:
	b = Fn25405(m, 28)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	if b == 0 {
		goto d
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(h)
	e = b
	goto b
c:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	return 0
}
func Fn26360(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, c, i int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	if l0 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < f {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 16
a:
	c = -1
d:
	i = m.G0
	m.G0 = i + 32
	return c
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		c = g
		goto d
	}
	return 0
}
func Fn26365(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, b, f, g int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	if l0 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < e {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 16
a:
	g = m.G0
	m.G0 = g + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.T0[b].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto a
	}
	return
}
func Fn26383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, a, d int32
	c = m.G0
	a = c - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	Fn26379(m, a+28, l0, a+16, a+12, 0, l3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 32
	return
}
func Fn26384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, a, d int32
	c = m.G0
	a = c - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	Fn26379(m, a+28, l0, a+16, a+12, 5, l3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 32
	return
}
func Fn26419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, e, f, h, c, i, b int32
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d < g {
		b = d
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if e == 0 {
			b = d
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if f == 0 {
				b = d
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(f)+4))
				*(*int32)(unsafe.Add(a, uint32(e))) = h
				c = *(*int32)(unsafe.Add(a, uint32(f)))
				if l1 == 0 {
					b = c
				} else {
					if c == 0 {
						b = c
					} else {
						i = Fn27955(m, c)
						a = m.M
						*(*int32)(unsafe.Add(a, uint32(l1))) = i
						b = c
					}
				}
			}
		}
	}
	return b
}
func Fn26504(m *base.Module) int32 {
	a := m.M
	var b, d, e, c int32
	b = *(*int32)(unsafe.Add(a, _consts[203]))
	if b != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[204]))
	if e != 0 {
		goto c
	}
d:
	c = 0
	*(*int32)(unsafe.Add(a, _consts[205])) = c
	*(*int32)(unsafe.Add(a, _consts[206])) = c
	return 1
a:
	Fn26356(m, b)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		*(*int32)(unsafe.Add(a, _consts[203])) = 0
		goto b
	}
	return 0
c:
	*(*int32)(unsafe.Add(a, _consts[204])) = 0
	goto d
}
func Fn26571(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, g, c, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if d|e != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if b == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f == 0 {
		goto a
	}
	Fn27001(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if c == 0 {
		goto a
	}
	Fn25407(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
a:
	return
b:
	return
}
func Fn26579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, h, i, b, d, j, k, l int32
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if c&1 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = base.I32_extend16_s(c)
	if b < 0 {
		goto c
	}
	d = b >> 5
d:
	if d != 0 {
		goto e
	}
f:
	k = Fn26577(m, l0, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return k
b:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if e&1 != 0 {
		goto g
	}
h:
	g = Fn26577(m, l0, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
g:
	f = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(f)
	goto h
a:
	return 0
c:
	d = i
	goto d
e:
	j = b & 30
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(j)
	goto f
}
func Fn26580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, b, d, h, i, j int32
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if c&1 != 0 {
		e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
		if e&1 != 0 {
			f = 2
			*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(f)
		} else {
		}
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		b = base.I32_extend16_s(c)
		if b < 0 {
			d = g
		} else {
			d = b >> 5
		}
		if d == 0 {
		} else {
			h = b & 30
			*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(h)
		}
	}
	i = Fn26577(m, l0-4, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	return i
}
func Fn26593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+5)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+9)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+10)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+11)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	return base.B2i32(b|c == 0) & base.B2i32(d == 69) & base.B2i32(19 < uint32(e)) & base.B2i32(f == 109) & base.B2i32(g == 111) & base.B2i32(h == 106) & base.B2i32(i == 1)
}
func Fn26597(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, c, b, g, j, e, k, l, n, o, p, d, f, h, q, r int32
	var s, t int32
	_ = r
	i = m.G0
	c = i - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	b = c + 16
	g = int32(uint32(l2) >> 31)
	j = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	e = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if e == 0 {
		goto f
	}
	if l2 < -1 {
		goto a
	}
	if base.B2i32(g == 0)&base.B2i32(l2 == -1) != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	if l2 == -1 {
		goto b
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(e+l2<<1))))
	if l != 0 {
		goto a
	}
	d = l2
	f = 8
c:
	if d <= 1023 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	h = f | -32
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + base.B2i32(g != 0)
d:
	Fn26566(m, l0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	r = Fn26647(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	m.G0 = c + 80
	return
f:
	k = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(k)
	goto d
b:
	if l2 != -1 {
		d = l2
		f = 8
		goto c
	}
	o = Fn26892(m, e)
	a = m.M
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	d = o
	f = p
	goto c
a:
	n = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto d
g:
	h = f&31 | d<<5
	goto h
e:
	return
}
func Fn26604(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, f, c, g, e, h int32
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	b = base.I32_extend16_s(d)
	if d&17 != 0 {
		c = 0
	} else {
		if b&2 != 0 {
			c = l1 + 6
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
			c = f
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < 0 {
		e = g
	} else {
		e = b >> 5
	}
	Fn26539(m, l0, c, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	return
}
func Fn26629(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, c, d, g, h, i int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if e&4 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = f - 4
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = c - d
	if c != d {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn25407(m, g-4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(i)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	return
b:
	return
}
func Fn26647(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, c, d, g, h int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if e&4 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = f - 4
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = c - d
	if c != d {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn25407(m, g-4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn26651(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, g, h, e, i, j, f, b int32
	c = 0
	if l1 < -1 {
		b = c
		goto a
	}
	d = 0
	g = Fn26635(m, l0, l1, -1, 1, d, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g == 0 {
		b = c
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	i = e&15 | 16
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(i)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e&2 != 0 {
		goto c
	}
	f = j
d:
	b = f
a:
	return b
b:
	return 0
c:
	f = l0 + 6
	goto d
}
func Fn26688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var h, c, d, i, e, a, f, g, j, k int32
	_ = j
	h = *(*int32)(unsafe.Add(b, uint32(l3)+16))
	c = int32(*(*uint16)(unsafe.Add(b, uint32(l3)+4)))
	if c&2 != 0 {
		d = l3 + 6
	} else {
		d = h
	}
	i = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	e = base.I32_extend16_s(c)
	if e < 0 {
		a = i
	} else {
		a = e >> 5
	}
	f = 0
	if f < a {
		g = a
	} else {
		g = f
	}
	j = Fn26644(m, l0, l1, l2-l1, d, a&(a>>31), g)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	return
}
func Fn26697(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, p, g, c, q, d, e, i, r, j, h, k, s, l, n, f int32
	var o int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if a == 0 {
		return 0
	}
	p = *(*int32)(unsafe.Add(b, uint32(a)+16))
	g = int32(*(*int16)(unsafe.Add(b, uint32(a)+4)))
	if g&2 != 0 {
		c = a + 6
	} else {
		c = p
	}
	q = *(*int32)(unsafe.Add(b, uint32(a)+8))
	if g < 0 {
		d = q
	} else {
		d = g >> 5
	}
	e = 0
	if c == e {
		f = e
	} else {
		i = 32
		r = base.I32_div_s(d-i, i)
		if d <= 0 {
			f = e
		} else {
			j = 1
			h = c
			k = e
			for {
				s = int32(*(*uint16)(unsafe.Add(b, uint32(h))))
				l = s + k*37
				n = h + (r<<(uint(j)%32) + 2)
				if uint32(n) < uint32(c+d<<(uint(j)%32)) {
					h = n
					k = l
					continue
				}
				break
				break
			}
			f = l
		}
	}
	if uint32(f) <= 1 {
		o = 1
	} else {
		o = f
	}
	return o
}
func Fn26726(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, b, d, g, h, i, j, k, l, e int32
	c = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = Fn25466(m, l2-35, b+12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h <= 0 {
		goto b
	}
	e = c
c:
	m.G0 = b + 16
	return e
a:
	return 0
b:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+68))
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = base.B2i32(k != 0)
	goto c
}
func Fn26750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var a, b, d, c int32
	if uint32(l1-1568) < 684 {
		goto a
	}
	if 1031 < uint32(l1-68288) {
		c = 0
		goto b
	}
	a = -68288
	b = 24045296
c:
	d = int32(*(*uint8)(unsafe.Add(e, uint32(b+l1+a))))
	c = d
b:
	return c
a:
	a = -1568
	b = 24044608
	goto c
}
func Fn26760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, y, d, z, A, b, l, n, B, C, D, E, e, o, F, p int32
	var q, g, r, s, G, h, t, u, H, v, I, w, J, c, i, K int32
	var L, N, O, x, j, k int32
	f = 0
	y = m.G0
	d = y - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	z = Fn26715(m, d+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	if z == 0 {
		k = f
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[207]))
	if b == 0 {
		k = f
		goto b
	}
	if uint32(l1) < 128 {
		c = l1
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	if l != 0 {
		goto e
	}
	n = 65535
f:
	if uint32(l1) <= uint32(n) {
		goto g
	}
	if uint32(l1) <= 1114111 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = J - 1
a:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	switch K {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
		x = -1
	}
l:
	j = x
c:
	k = j
b:
	m.G0 = d + 16
	return k
d:
	return 0
e:
	n = 4095
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B+int32(uint32(l1)>>5)&134217726))))
	c = C + l1&63
	goto a
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if D <= l1 {
		goto m
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if l != 0 {
		goto n
	}
	o = 2040
o:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(e+int32(uint32(l1)>>13)&524286+o))))
	p = int32(*(*int16)(unsafe.Add(a, uint32(e+int32(uint32(l1)>>8)&62+F<<1))))
	q = p & 65535
	g = int32(uint32(l1) >> 4)
	r = g & 31
	if 0 <= p {
		goto p
	}
	h = 1
	t = 2
	u = e + q&32767<<(uint(h)%32) + g&24<<(uint(h)%32) + int32(uint32(r)>>(uint(t)%32))&6
	H = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	v = g & 7 << (uint(h) % 32)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(u+v)+2)))
	w = H<<(uint(v+t)%32)&196608 | I
q:
	c = w + l1&15
	goto a
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = E - 2
	goto a
n:
	o = 128
	goto o
p:
	s = 1
	G = int32(*(*uint16)(unsafe.Add(a, uint32(e+r<<(uint(s)%32)+q<<(uint(s)%32)))))
	w = G
	goto q
k:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c+i))))
	x = O
	goto l
j:
	N = *(*int32)(unsafe.Add(a, uint32(i+c<<2)))
	j = N
	goto c
i:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(i+c<<1))))
	j = L
	goto c
}
func Fn26762(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, y, d, z, A, b, l, n, B, C, D, E, e, o, F, p int32
	var q, g, r, s, G, h, t, u, H, v, I, w, J, c, i, K int32
	var L, N, O, x, j, k int32
	f = 0
	y = m.G0
	d = y - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	z = Fn26715(m, d+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	if z == 0 {
		k = f
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[208]))
	if b == 0 {
		k = f
		goto b
	}
	if uint32(l1) < 128 {
		c = l1
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	if l != 0 {
		goto e
	}
	n = 65535
f:
	if uint32(l1) <= uint32(n) {
		goto g
	}
	if uint32(l1) <= 1114111 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = J - 1
a:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	switch K {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
		x = -1
	}
l:
	j = x
c:
	k = j
b:
	m.G0 = d + 16
	return k
d:
	return 0
e:
	n = 4095
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B+int32(uint32(l1)>>5)&134217726))))
	c = C + l1&63
	goto a
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if D <= l1 {
		goto m
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if l != 0 {
		goto n
	}
	o = 2040
o:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(e+int32(uint32(l1)>>13)&524286+o))))
	p = int32(*(*int16)(unsafe.Add(a, uint32(e+int32(uint32(l1)>>8)&62+F<<1))))
	q = p & 65535
	g = int32(uint32(l1) >> 4)
	r = g & 31
	if 0 <= p {
		goto p
	}
	h = 1
	t = 2
	u = e + q&32767<<(uint(h)%32) + g&24<<(uint(h)%32) + int32(uint32(r)>>(uint(t)%32))&6
	H = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	v = g & 7 << (uint(h) % 32)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(u+v)+2)))
	w = H<<(uint(v+t)%32)&196608 | I
q:
	c = w + l1&15
	goto a
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = E - 2
	goto a
n:
	o = 128
	goto o
p:
	s = 1
	G = int32(*(*uint16)(unsafe.Add(a, uint32(e+r<<(uint(s)%32)+q<<(uint(s)%32)))))
	w = G
	goto q
k:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c+i))))
	x = O
	goto l
j:
	N = *(*int32)(unsafe.Add(a, uint32(i+c<<2)))
	j = N
	goto c
i:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(i+c<<1))))
	j = L
	goto c
}
func Fn26763(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, y, d, z, A, b, l, n, B, C, D, E, e, o, F, p int32
	var q, g, r, s, G, h, t, u, H, v, I, w, J, c, i, K int32
	var L, N, O, x, j, k int32
	f = 0
	y = m.G0
	d = y - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	z = Fn26715(m, d+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	if z == 0 {
		k = f
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[209]))
	if b == 0 {
		k = f
		goto b
	}
	if uint32(l1) < 128 {
		c = l1
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	if l != 0 {
		goto e
	}
	n = 65535
f:
	if uint32(l1) <= uint32(n) {
		goto g
	}
	if uint32(l1) <= 1114111 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = J - 1
a:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	switch K {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
		x = -1
	}
l:
	j = x
c:
	k = j
b:
	m.G0 = d + 16
	return k
d:
	return 0
e:
	n = 4095
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B+int32(uint32(l1)>>5)&134217726))))
	c = C + l1&63
	goto a
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if D <= l1 {
		goto m
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if l != 0 {
		goto n
	}
	o = 2040
o:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(e+int32(uint32(l1)>>13)&524286+o))))
	p = int32(*(*int16)(unsafe.Add(a, uint32(e+int32(uint32(l1)>>8)&62+F<<1))))
	q = p & 65535
	g = int32(uint32(l1) >> 4)
	r = g & 31
	if 0 <= p {
		goto p
	}
	h = 1
	t = 2
	u = e + q&32767<<(uint(h)%32) + g&24<<(uint(h)%32) + int32(uint32(r)>>(uint(t)%32))&6
	H = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	v = g & 7 << (uint(h) % 32)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(u+v)+2)))
	w = H<<(uint(v+t)%32)&196608 | I
q:
	c = w + l1&15
	goto a
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = E - 2
	goto a
n:
	o = 128
	goto o
p:
	s = 1
	G = int32(*(*uint16)(unsafe.Add(a, uint32(e+r<<(uint(s)%32)+q<<(uint(s)%32)))))
	w = G
	goto q
k:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c+i))))
	x = O
	goto l
j:
	N = *(*int32)(unsafe.Add(a, uint32(i+c<<2)))
	j = N
	goto c
i:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(i+c<<1))))
	j = L
	goto c
}
func Fn26871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var c, b, e, f, g, d int32
	c = 0
	b = Fn26868(m, -1, l1, l3, l4, l5, c, c, l6, l7, l8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < f {
		goto a
	}
	if l4 < b {
		goto c
	}
	if l7 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < g {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l7)+20))
	if d <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = d
a:
	return b
b:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 15
	return b
}
func Fn26882(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g int32
	_ = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24328052
	c = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	Fn26359(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24328000
	b = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if b == 0 {
		goto b
	}
	if b == l0+68 {
		goto b
	}
	Fn25407(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	f = Fn26647(m, l0+4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return l0
	}
a:
	return 0
}
func Fn26903(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	g := m.M
	var a, b, h, i, c, d, e, f int32
	if 0 < l2 {
		goto b
	}
a:
	f = 0
c:
	return f
b:
	a = l0
	b = l1
d:
	h = int32(*(*uint16)(unsafe.Add(g, uint32(a))))
	i = int32(*(*uint16)(unsafe.Add(g, uint32(b))))
	c = h - i
	if c != 0 {
		f = c
		goto c
	}
	d = 2
	e = a + d
	if uint32(e) < uint32(l0+l2<<1) {
		a = e
		b = b + d
		goto d
	}
	goto a
	goto a
}
func Fn26909(m *base.Module, l0 int32, l1 int32) int32 {
	j := m.M
	var a, d, h, b, e, i, f, g, c int32
	a = 0
	if l0 == a {
		c = a
	} else {
		if l1 <= 0 {
			c = a
		} else {
			d = 32
			h = base.I32_div_s(l1-d, d)
			b = l0
			e = a
			for {
				i = int32(*(*uint8)(unsafe.Add(j, uint32(b))))
				f = i + e*37
				g = b + h + 1
				if uint32(g) < uint32(l0+l1) {
					b = g
					e = f
					continue
				}
				break
				break
			}
			c = f
		}
	}
	return c
}
func Fn26946(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, g, h, i int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if e&32 != 0 {
		goto b
	}
c:
	i = m.G0
	m.G0 = i + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if b != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	goto c
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.T0[g].(func(*base.Module, int32))(m, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto e
	}
	return
}
func Fn27017(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g int32
	c = m.G0
	b = c - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d <= 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn25994(m, e, f, 4, 18256, b+12, 0, l2)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto b
	}
	return
}
func Fn27106(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, b, e, d int32
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	Fn27167(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	if b == 0 {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = e
	if e == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	d = b
a:
	return d
b:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = 0
	goto d
}
func Fn27132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, d, e, f, c, i, g, j, k, l, n int32
	if l0 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if h == 0 {
		goto c
	}
d:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+588)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+468))
	l = Fn27133(m, l0, l1, l2, l3, j, base.B2i32(89999 < k))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	return l
b:
	return 0
c:
	b = l0 + 724
	if b != 0 {
		goto f
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+736)) = 0
	goto d
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d != 24330144 {
		goto g
	}
	f = 256
	c = Fn27977(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if c == 0 {
		goto h
	}
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(i)
	g = f
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	goto a
g:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(e)
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = 24330144
	g = 0
	goto i
e:
	return 0
}
func Fn27150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l2)+648))
	b = *(*int32)(unsafe.Add(a, uint32(l2)+644))
	if uint32(l1) <= uint32(d-b) {
		if l1 != 0 {
			e = *(*int32)(unsafe.Add(a, uint32(l2)+632))
			base.MemoryCopy(m, l0, e+b, l1)
		} else {
		}
		f = *(*int32)(unsafe.Add(a, uint32(l2)+644))
		*(*int32)(unsafe.Add(a, uint32(l2)+644)) = f + l1
		c = 0
	} else {
		c = -1
	}
	return c
}
func Fn27151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, h, b, p, i, q, f, j, c, r, k, l, g, s int32
	var t, u, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l2)+668))
	d = o + l1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+656))
	if uint32(e) < uint32(d) {
		goto d
	}
	l = 0
e:
	g = l
c:
	if g != 0 {
		goto f
	}
	if l1 != 0 {
		goto g
	}
h:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+668))
	*(*int32)(unsafe.Add(a, uint32(l2)+668)) = u + l1
	n = 0
i:
	return n
d:
	h = e
j:
	b = h << 1
	if 0 < b {
		goto k
	}
l:
	if uint32(b) < uint32(d) {
		f = e
		goto a
	}
	if b <= 0 {
		f = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+652))
	i = Fn27980(m, p, b)
	a = m.M
	if i == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+656)) = b
	*(*int32)(unsafe.Add(a, uint32(l2)+652)) = i
	g = 0
	goto c
k:
	if uint32(b) < uint32(d) {
		h = b
		goto j
	}
	goto l
a:
	j = f
n:
	c = j - -8192
	if 0 < c {
		goto o
	}
p:
	if uint32(c) < uint32(d) {
		goto b
	}
	if c <= 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+652))
	k = Fn27980(m, r, c)
	a = m.M
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+656)) = c
	*(*int32)(unsafe.Add(a, uint32(l2)+652)) = k
	g = 0
	goto c
m:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+656))
	f = q
	goto a
o:
	if uint32(c) < uint32(d) {
		j = c
		goto n
	}
	goto p
b:
	Fn27193(m, l2+724, 9314235)
	a = m.M
	l = -1
	goto e
f:
	n = -1
	goto i
g:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+652))
	t = *(*int32)(unsafe.Add(a, uint32(l2)+668))
	base.MemoryCopy(m, s+t, l0, l1)
	goto h
}
func Fn27168(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f int32
	c = m.G0
	b = c - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn27161(m, l0, 8956628, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn27081(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 2
	Fn27042(m, l0, 1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 1
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn27178(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, c, i, d, e int32
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+707)))
	if f == 1 {
		goto b
	}
	e = 0
c:
	return e
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	b = Fn13478(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b < 0 {
		goto d
	}
	if b != 2147483647 {
		d = b
		goto e
	}
	c = 8763892
f:
	Fn27161(m, l0, c, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = -1
e:
	e = d
	goto c
a:
	return 0
d:
	c = 8763853
	goto f
}
func Fn27186(m *base.Module, l0 int32) {
	a := m.M
	var c, b, e, d int32
	c = 256
	b = Fn27977(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 24330144
		d = 0
	} else {
		e = 0
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(e)
		d = c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	return
}
func Fn27193(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, h, i, j, k, l, n, c, w, o, g, p, q, r int32
	var s, t, u, d, x, y, z, v, A, B int32
	e = 0
	b = Fn27955(m, l1)
	a = m.M
	if l0 == e {
		d = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		d = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h^2147483647) <= uint32(b) {
		goto b
	}
	k = 1
	l = b + h + k
	if uint32(l) <= uint32(f) {
		d = k
		goto a
	}
	n = f
c:
	c = n << 1
	if uint32(c) < uint32(l) {
		n = c
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 2147483647
	if uint32(o) <= uint32(c) {
		goto d
	}
	g = c
e:
	p = Fn27980(m, w, g)
	a = m.M
	if p != 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q != 24330144 {
		goto g
	}
h:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24330144
	s = r
i:
	t = s
	u = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	d = u
a:
	if d != 0 {
		goto k
	}
l:
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 24330144 {
		goto m
	}
n:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24330144
	s = j
	goto i
m:
	Fn27978(m, i)
	a = m.M
	goto n
d:
	g = o
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	t = g
	u = 1
	goto j
g:
	Fn27978(m, q)
	a = m.M
	goto h
k:
	if b != 0 {
		goto o
	}
p:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = z + b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(A+v))) = uint8(B)
	goto l
o:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, x+y, l1, b)
	goto p
}
func Fn27243(m *base.Module, l0 int32) int32 {
	d := m.M
	var b, a, c int32
	b = int32(*(*int8)(unsafe.Add(d, uint32(l0))))
	if 0 <= b {
		return 1
	}
	a = b & 255
	if a&224 == 192 {
		return 2
	}
	if a&240 == 224 {
		return 3
	}
	if a&248 == 240 {
		c = 4
	} else {
		c = 1
	}
	return c
}
func Fn27253(m *base.Module, l0 int32) int32 {
	g := m.M
	var a, b, c, d, e, f int32
	a = int32(*(*uint8)(unsafe.Add(g, uint32(l0))))
	switch a - 142 {
	case 0:
		f = 1
		goto a
	case 1:
		goto b
	default:
	}
	if base.I32_extend8_s(a) < 0 {
		goto c
	}
	b = -1
	if a == 127 {
		goto d
	}
	c = 1
e:
	if uint32(a) < 32 {
		goto f
	}
	d = c
g:
	if a != 0 {
		goto h
	}
	e = 0
i:
	f = e
a:
	return f
b:
	return 2
c:
	return 2
d:
	c = b
	goto e
f:
	d = b
	goto g
h:
	e = d
	goto i
}
func Fn27259(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var b, e, c, a int32
	b = int32(*(*int8)(unsafe.Add(d, uint32(l0))))
	if 0 <= b {
		a = 1
		goto a
	}
	if l1 < 2 {
		goto b
	}
	if 93 < uint32((b+95)&255) {
		a = -1
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+1)))
	if uint32((e+95)&255) < 94 {
		goto c
	}
	c = -1
d:
	a = c
a:
	return a
b:
	return -1
c:
	c = 2
	goto d
}
func Fn27276(m *base.Module, l0 int32) int32 {
	g := m.M
	var a, c, b, d, e, f int32
	a = int32(*(*uint8)(unsafe.Add(g, uint32(l0))))
	if uint32((a+95)&255) < 63 {
		return 1
	}
	if base.I32_extend8_s(a) < 0 {
		return 2
	}
	c = -1
	b = a & 255
	if b == 127 {
		d = c
	} else {
		d = 1
	}
	if uint32(b) < 32 {
		e = c
	} else {
		e = d
	}
	if b != 0 {
		f = e
	} else {
		f = 0
	}
	return f
}
func Fn27293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, c, h, i, j, d, b int32
	if l0 == 0 {
		b = -1
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = Fn15023(m, e, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if 0 < f {
		b = 0
		goto b
	}
	c = Fn14949(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	d = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	b = -1
b:
	return b
a:
	return 0
c:
	i = Fn14954(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = i
	goto d
}
func Fn27299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, c, h, i, j, d, b int32
	if l0 == 0 {
		b = -1
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = Fn15712(m, e, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if 0 < f {
		b = 0
		goto b
	}
	c = Fn14949(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	d = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	b = -1
b:
	return b
a:
	return 0
c:
	i = Fn14954(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = i
	goto d
}
func Fn27411(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var q, r, j, b, k, d, s, l, t, u, f, g, v, w, E, F int32
	var G, x, y, n, c, o, e, z, p, A, B, h, i, C, D, H int32
	var I, J int32
	q = 9272265
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if r == 0 {
		goto c
	}
	j = l0 + 1
	b = q
	k = 9
	d = r
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if d != s {
		f = b
		g = d
		goto a
	}
	if s == 0 {
		f = b
		g = d
		goto a
	}
	if k == 0 {
		f = b
		g = d
		goto a
	}
	l = 1
	t = b + l
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u != 0 {
		j = j + l
		b = t
		k = k - l
		d = u
		goto d
	}
	f = t
	g = 0
a:
	v = f
	w = g
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if w-E == 0 {
		goto f
	}
	x = 9272237
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if y == 0 {
		goto g
	}
	n = l0 + 1
	c = x
	o = 8
	e = y
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if e != z {
		h = c
		i = e
		goto b
	}
	if z == 0 {
		h = c
		i = e
		goto b
	}
	if o == 0 {
		h = c
		i = e
		goto b
	}
	p = 1
	A = c + p
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if B != 0 {
		n = n + p
		c = A
		o = o - p
		e = B
		goto h
	}
	h = A
	i = 0
b:
	C = h
	D = i
i:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if D-H == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[122])) = 28
	return -1
c:
	v = q
	w = 0
	goto e
f:
	F = Fn27409(m, l0, l1, l2, 2)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		return F
	}
k:
	return 0
g:
	C = x
	D = 0
	goto i
j:
	I = Fn27409(m, l0, l1, l2, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto k
	}
	return I
}
func Fn27420(m *base.Module, l0 int32, l1 int32) {
	var a, b, c, d, e, f int32
	a = 120
	b = l1 + a
	Fn27416(m, l0, l1, b)
	c = 40
	d = l1 + c
	e = 80
	f = l1 + e
	Fn27416(m, l0+c, d, f)
	Fn27416(m, l0+e, f, b)
	Fn27416(m, l0+a, l1, d)
	return
}
func Fn27563(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, b, g, h, c, e, f int32
	if l0 == 0 {
		f = 0
	} else {
		a = l0
		b = 0
		for {
			g = *(*int32)(unsafe.Add(d, uint32(a)+4))
			if l1&768&g != 0 {
				h = int32(*(*uint16)(unsafe.Add(d, uint32(a)+10)))
				c = b + h + 4
			} else {
				c = b
			}
			e = *(*int32)(unsafe.Add(d, uint32(a)))
			if e != 0 {
				a = e
				b = c
				continue
			}
			break
			break
		}
		f = c
	}
	return f & 65535
}
func Fn27629(m *base.Module, l0 int32, l1 int32, l2 int64) int64 {
	a := m.M
	var d, e int64
	var h, f, i, b, j, k, l, g, c, n int32
	d = 4294967295
	if uint64(d) <= uint64(l2) {
		goto c
	}
	e = l2
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = Fn27905(m, l1, 1, base.I32_wrap_i64(e), h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	if f != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if j < 0 {
		goto f
	}
	l = Fn27882(m, b)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if l == 0 {
		c = g
		goto b
	}
	Fn27883(m, b)
	a = m.M
	c = g
b:
	if int32(uint32(c)>>5)&1 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[122]))
	if l0 != 0 {
		goto g
	}
h:
	return -1
a:
	return base.I64_extend_i32_u(f)
c:
	e = d
	goto d
e:
	return 0
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	c = k
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = 5
	goto h
}
func Fn27657(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.M
	var g, d, a, e int32
	var b, f int64
	g = m.G0
	d = g - 16
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = l1
	a = l1
	b = int64(1) << (uint(base.I64_extend_i32_u(l0)) % 64)
	for {
		e = a + 4
		*(*int32)(unsafe.Add(c, uint32(d)+12)) = e
		f = int64(*(*int32)(unsafe.Add(c, uint32(a))))
		if 0 <= f {
			a = e
			b = b | int64(1)<<(uint(f)%64)
			continue
		}
		break
		break
	}
	return b
}
func Fn27680(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, e, f, g, h, i, b, j int32
	var c int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	e = Fn27885(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e < 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = Fn27748(m, g, h)
	a = m.M
	if 0 <= i {
		c = 0
		goto c
	}
	b = 2
d:
	j = *(*int32)(unsafe.Add(a, _consts[122]))
	if l0 != 0 {
		goto e
	}
f:
	c = -1
c:
	return c
a:
	return 0
b:
	b = 6
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	goto f
}
func Fn27686(m *base.Module, l0 int32, l1 int32, l2 int64) int64 {
	a := m.M
	var b, g, h, i, j, k, l, n, c, o, p, q, e, d, r int32
	var f int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if 0 <= g {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = j & -49
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	l = Fn27911(m, l1, 1, base.I32_wrap_i64(l2), k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if base.I64_extend_i32_u(l) == l2 {
		goto e
	}
f:
	r = *(*int32)(unsafe.Add(a, _consts[122]))
	if l0 != 0 {
		goto g
	}
h:
	f = -1
i:
	return f
c:
	h = Fn27882(m, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = i & -49
	if h == 0 {
		goto a
	}
	Fn27883(m, b)
	a = m.M
	goto a
d:
	return 0
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	o = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if o < 0 {
		goto j
	}
	q = Fn27882(m, c)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if q == 0 {
		d = e
		goto b
	}
	Fn27883(m, c)
	a = m.M
	d = e
b:
	if int32(uint32(d)>>5)&1 == 0 {
		f = l2
		goto i
	}
	goto f
j:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	d = p
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	goto h
}
func Fn27691(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	f = Fn15492(m, e, l1, a+12, 20)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)+12))
	m.G0 = a + 16
	return base.B2i32(f == 1) & base.B2i32(h == 20)
}
func Fn27692(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, c, g, d, h int32
	if l0 != 0 {
		goto c
	}
d:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn27687(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto e
	}
f:
	Fn27978(m, l0)
	a = m.M
	goto d
a:
	return
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c != 0 {
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d != 0 {
		goto i
	}
b:
	Fn27978(m, b)
	a = m.M
	goto f
g:
	Fn15487(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto h
i:
	Fn15498(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn27709(m *base.Module, l0 int32) int64 {
	b := m.M
	var e, a, f int32
	var c, g, d int64
	_ = f
	e = m.G0
	a = e - 16
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 0
	c = 1000000000
	f = Fn27713(m, 0, c, a+8)
	b = m.M
	g = *(*int64)(unsafe.Add(b, uint32(a)+8))
	d = base.I64_div_u_s(g, c)
	if l0 != 0 {
		*(*int64)(unsafe.Add(b, uint32(l0))) = d
	} else {
	}
	m.G0 = a + 16
	return d
}
func Fn27723(m *base.Module, l0 int32) int64 {
	c := m.M
	var f, a, g, b, d int32
	var h, e int64
	f = m.G0
	a = f - 16
	m.G0 = a
	g = m.Wasi_snapshot_preview1.Fd_tell(m, l0, a+8)
	c = m.M
	b = g & 65535
	if b != 0 {
		if b == 76 {
			d = 70
		} else {
			d = b
		}
		*(*int32)(unsafe.Add(c, _consts[122])) = d
		e = -1
	} else {
		h = *(*int64)(unsafe.Add(c, uint32(a)+8))
		e = h
	}
	m.G0 = a + 16
	return e
}
func Fn27759(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = *(*int32)(unsafe.Add(a, _consts[210]))
	if b == 0 {
		c = 25709480
		*(*int32)(unsafe.Add(a, _consts[210])) = c
		d = c
	} else {
		d = b
	}
	if uint32(l0) <= 76 {
		e = l0
	} else {
		e = 0
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[211]))))
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h = Fn27816(m, f+24457136, g)
	a = m.M
	return h
}
func Fn27849(m *base.Module, l0 int64) int32 {
	var b, c, a int32
	var d, e int64
	b = base.I32_wrap_i64(int64(uint64(l0)>>52)) & 2047
	if uint32(b) < 1023 {
		a = 0
	} else {
		if 1075 < uint32(b) {
			a = 2
		} else {
			d = 1
			e = d << (uint(base.I64_extend_i32_u(1075-b)) % 64)
			if (e-d)&l0 != 0 {
				a = 0
			} else {
				if l0&e == 0 {
					c = 2
				} else {
					c = 1
				}
				a = c
			}
		}
	}
	return a
}
func Fn27891(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, a, d, f, g, h, i, j, k, c int32
	e = m.G0
	a = e - 16
	m.G0 = a
	d = -1
	f = Fn27890(m, l0)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l0, a+15, 1)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 1 {
		c = d
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(a)+15)))
	c = k
b:
	m.G0 = a + 16
	return c
a:
	return 0
}
func Fn27894(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, C, D, E, F, k, b, l, o, p, g, q, r, d, s, n int32
	var t, c, G, e, u, H, I, J, K, v, L, N, O, h, w, i int32
	var x, y, f, z, j, A int32
	_ = N
	B = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if B < 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	E = 25709512
	F = *(*int32)(unsafe.Add(a, _consts[212]))
	if F != E {
		goto e
	}
f:
	k = *(*int32)(unsafe.Add(a, _consts[213]))
	if D&-1073741825 == k {
		i = 0
		goto b
	}
	b = l0 + 68
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l != 0 {
		goto g
	}
	o = k
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	p = 1
	if l == 0 {
		i = p
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	q = k | 1073741824
	if g != 0 {
		goto i
	}
	r = q
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if g == 0 {
		i = p
		goto b
	}
	d = g
k:
	if d&1073741824 == 0 {
		goto l
	}
	c = d
m:
	G = m.G0
	e = G - 16
	m.G0 = e
	u = -100
n:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	v = u + 4
	if v != 0 {
		u = v
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if L != c {
		goto a
	}
o:
	N = Fn27966(m, b, c, 0)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if O == c {
		goto o
	}
a:
	m.G0 = e + 16
p:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h != 0 {
		goto q
	}
	w = q
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if h != 0 {
		d = h
		goto k
	}
	i = 1
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i == 0 {
		j = x
		goto c
	}
	y = l0 + 68
s:
	f = *(*int32)(unsafe.Add(a, uint32(y)))
	if f != f {
		goto t
	}
	z = 0
u:
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if f != f {
		goto s
	}
	j = x
c:
	if j < 0 {
		goto v
	}
	A = j
w:
	return A
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	j = C
	goto c
e:
	Fn27768(m)
	a = m.M
	goto f
g:
	o = l
	goto h
i:
	r = g
	goto j
l:
	s = d | 1073741824
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == n {
		goto x
	}
	t = n
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if d != n {
		goto p
	}
	c = s
	goto m
x:
	t = s
	goto y
q:
	w = h
	goto r
t:
	z = f
	goto u
v:
	*(*int32)(unsafe.Add(a, _consts[122])) = 8
	A = -1
	goto w
}
func Fn27903(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h int32
	d = l0
	b = d & 255
	e = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if b == e {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c != f {
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = c + 1
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(d)
		return b
	}
a:
	g = Fn27902(m, l1, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
	return 0
}
func Fn27934(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var e, b, c, d int32
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = base.I64_extend_i32_s(e - b)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 == 0 {
		d = c
	} else {
		if base.I64_extend_i32_s(c-b) <= l1 {
			d = c
		} else {
			d = b + base.I32_wrap_i64(l1)
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d
	return
}
func Fn27938(m *base.Module, l0 int32) int64 {
	b := m.M
	var d, a, c, e int32
	var f int64
	d = m.G0
	a = d - 128
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	c = -1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = base.I64_extend_i32_s(l0 - l0)
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = c
	f = Fn27936(m, a, 10, 1, int64(-9223372036854775807-1))
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 128
	return f
}
func Fn27942(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	j := m.M
	var a, b, c, f, g, h, d, i, e int32
	a = 0
	if l2 == a {
		e = a
		goto a
	}
	b = l0
	c = l1
	f = l2
b:
	g = int32(*(*uint8)(unsafe.Add(j, uint32(b))))
	h = int32(*(*uint8)(unsafe.Add(j, uint32(c))))
	if g == h {
		goto c
	}
	e = g - h
a:
	return e
c:
	d = 1
	i = f - d
	if i != 0 {
		b = b + d
		c = c + d
		f = i
		goto b
	}
	e = a
	goto a
}
func Fn27957(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var k, f, c, g, a, h, d, i, j, e, l int32
	k = Fn27955(m, l0)
	b = m.M
	f = k + l0
	if l2 == 0 {
		e = f
		goto a
	}
	c = l1
	g = l2
	a = f
b:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if h == 0 {
		e = a
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(h)
	d = 1
	i = a + d
	j = g - d
	if j != 0 {
		c = c + d
		g = j
		a = i
		goto b
	}
	e = i
a:
	l = 0
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(l)
	return l0
}
func Fn27975(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, b, c int32
	if l0 == 0 {
		goto b
	}
	a = 16
	b = int32(uint32(l0) >> (uint(a) % 32))
	if l0-b<<(uint(a)%32) != 0 {
		goto a
	}
	if l0 < 0 {
		goto a
	}
	c = base.MemoryGrow(m, b)
	d = m.M
	if c == -1 {
		goto c
	}
	return c << 16
b:
	return base.MemorySize(m) << 16
a:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(d, _consts[122])) = 48
	return -1
}
