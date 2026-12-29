//go:build !arm64 && !amd64

package p191

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p190"
	"math"
	"unsafe"
)

func Fn84(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11874(m, 1, 8543975, 0)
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
func Fn91(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, f, S, k, T, p, g, l, U, q, V, W, r, h, s int32
	var X, d, e, t, Y, n, u, v, Z, w, aa, x, y, z, i, A int32
	var j, B, C, D, E, F, G, b, c, H, I, J, K, L, N, O int32
	var P int32
	var o, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = Fn9490(m, (Q-int32(uint32(R^-1)>>30)&1)<<4+72)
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
	Fn11602(m, k, l0)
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
func Fn104(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = Fn11590(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return j
b:
	Fn11872(m, 2, 8508895, 0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return 1
	}
c:
	return 0
}
func Fn106(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, d, S, l, T, p, g, n, U, q, V, W, r, h, s int32
	var X, e, f, t, Y, o, u, v, Z, w, aa, x, y, z, i, A int32
	var j, B, C, D, E, F, G, b, c, H, I, J, K, L, N, O int32
	var P int32
	var k, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn9490(m, (Q-int32(uint32(R^-1)>>30)&1)<<4+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(d))) = k
	l = d + 32
	Fn11602(m, l, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = p
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == p {
		goto a
	}
	n = d + 64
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
	F = n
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
	return l
b:
	return 0
c:
	r = l0 + 32
	goto d
e:
	e = n
	f = h
i:
	t = 4
	Y = *(*int32)(unsafe.Add(a, uint32(f+t)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	u = 8
	v = *(*int32)(unsafe.Add(a, uint32(f+u)))
	*(*int32)(unsafe.Add(a, uint32(e+u))) = v
	*(*int32)(unsafe.Add(a, uint32(e+t))) = Y
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if v&65280 != 0 {
		goto j
	}
k:
	w = 12
	aa = *(*int32)(unsafe.Add(a, uint32(f+w)))
	*(*int32)(unsafe.Add(a, uint32(e+w))) = aa
	x = 16
	y = f + x
	if y != s {
		e = e + x
		f = y
		goto i
	}
	goto a
j:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
	goto k
f:
	i = n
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
func Fn109(m *base.Module, l0 int32) {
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
	Fn329(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn11604(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
c:
	Fn325(m, b)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto d
	}
a:
	return
e:
	Fn325(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	goto f
g:
	Fn325(m, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn115(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn11573(m, l0, l1, l2)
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
	Fn11878(m, 0, 9033578, e)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto l
	}
k:
	return
}
func Fn121(m *base.Module) int32 {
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
	Fn11320(m, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn9487(m, e)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(a, _consts[3])) = 0
		goto c
	}
a:
	return 0
d:
	Fn334(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 0
	goto e
}
func Fn126(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var b, A, B, C, D, d, h, i, E, F, G, H, I, J int32
	var e, j, k, l, n, o, f, p, q, r, c, K, L, s, N, g int64
	var O, P, t, u, v, w, x, y, z, Q int64
	b = Fn324(m)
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
	H = Fn125(m, l0, l1, b, l3)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn325(m, b)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		return H
	}
a:
	return 0
b:
	B = Fn122(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	Fn347(m, b, l2)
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
func Fn140(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l int32
	var d, e, f, n int64
	_ = k
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto a
	}
	j = m.G0
	c = j - 16
	m.G0 = c
	if b != 0 {
		goto b
	}
c:
	m.G0 = c + 16
	n = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(n)
d:
	m.G0 = b + 16
	return
a:
	Fn9528(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto d
	}
	return
b:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	k = Fn27780(m, 0, 1000, c+8)
	a = m.M
	d = *(*int64)(unsafe.Add(a, uint32(c)+8))
	e = 1000000000
	f = base.I64_div_u_s(d, e)
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	l = base.I32_div_u_s(base.I32_wrap_i64(d-f*e), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(l)
	goto c
}
func Fn232(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, c, g, h, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		Fn9528(m)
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
func Fn258(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, g, w, x, h, y, z, A, B, i, c, d, e, j, C int32
	var k, l, n, o, p, b, f int32
	var q, r, s, t int64
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if u != 8 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if v != 8 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(g)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+96))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(h)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+96))
	if x == z {
		goto d
	}
b:
	A = Fn11590(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	return A
d:
	i = 16
	c = g - i
	d = h - i
	e = 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if C == e {
		goto f
	}
	if j&1 != 0 {
		b = e
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(c)))
	t = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(s) < uint64(t) {
		goto g
	}
	if uint64(t) < uint64(s) {
		b = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(o) < uint32(p) {
		b = -1
		goto a
	}
	b = base.B2i32(uint32(p) < uint32(o))
a:
	f = b
c:
	return f
e:
	return 0
f:
	k = -1
	if j&1 == 0 {
		b = k
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(d)))
	r = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(q) < uint64(r) {
		b = k
		goto a
	}
	if uint64(r) < uint64(q) {
		b = 1
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(l) < uint32(n) {
		b = -1
		goto a
	}
	f = base.B2i32(uint32(n) < uint32(l))
	goto c
g:
	f = -1
	goto c
}
func Fn260(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, d, S, k, T, o, g, l, U, p, V, W, q, h, r int32
	var X, e, f, s, Y, n, t, u, Z, v, aa, w, x, y, i, z int32
	var j, A, B, C, D, E, F, b, c, G, H, I, J, K, L, N int32
	var O, ab int32
	var P, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn9490(m, (Q-int32(uint32(R^-1)>>30)&1)<<4 - -64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	P = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(d))) = P
	k = d + 16
	Fn11602(m, k, l0)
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
	l = d + 48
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
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(ab)
	return k
b:
	return 0
c:
	q = l0 + 32
	goto d
e:
	e = l
	f = h
i:
	s = 4
	Y = *(*int32)(unsafe.Add(a, uint32(f+s)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(f+t)))
	*(*int32)(unsafe.Add(a, uint32(e+t))) = u
	*(*int32)(unsafe.Add(a, uint32(e+s))) = Y
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if u&65280 != 0 {
		goto j
	}
k:
	v = 12
	aa = *(*int32)(unsafe.Add(a, uint32(f+v)))
	*(*int32)(unsafe.Add(a, uint32(e+v))) = aa
	w = 16
	x = f + w
	if x != r {
		e = e + w
		f = x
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
func Fn379(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn377(m, 1, l0, l1, l2, f, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	m.G0 = c + 16
	return
}
func Fn380(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn377(m, 2, l0, l1, l2, f, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	m.G0 = c + 16
	return
}
func Fn396(m *base.Module, l0 int32) int32 {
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
	y = 25528320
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
	E = Fn28009(m, d+16, b+16, s)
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
	z = Fn11774(m, b)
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
func Fn426(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
e:
	return
b:
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	h = Fn9987(m, g, 8892710, 0)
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
func Fn551(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, j, b, c, k, g, e, f, l, n, h, i, o, p int32
	d = Fn15175(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = Fn28022(m, d)
	a = m.M
	c = Fn9490(m, b&-8+24)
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
	Fn9596(m, l1, c)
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
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[8]))))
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
func Fn621(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, f, c, a, g, d, h int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if l0 != 0 {
			c = l0
		} else {
			c = 333
		}
		a = m.T0[c].(func(*base.Module, int32, int32) int32)(m, 12, 0)
		b = m.M
		g = m.ExcPending
		if g != 0 {
			return 0
		}
		if a != 0 {
			*(*int32)(unsafe.Add(b, uint32(a)+8)) = 0
			*(*int32)(unsafe.Add(b, uint32(a))) = c
			if l1 != 0 {
				d = l1
			} else {
				d = 332
			}
			*(*int32)(unsafe.Add(b, uint32(a)+4)) = d
		} else {
		}
		h = m.G0
		m.G0 = h + 32
		return a
	}
}
func Fn627(m *base.Module, l0 int32) {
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
func Fn639(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn701(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
c:
	return
b:
	c = 0
	Fn11878(m, c, 8916504, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	return
}
func Fn707(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
c:
	return
b:
	c = 0
	Fn11878(m, c, 8916504, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	return
}
func Fn726(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, c, g, d, h, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(b-12)))
	if c != 0 {
		goto d
	}
a:
	d = 0
	Fn11878(m, d, 8916504, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	return
c:
	Fn9528(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
b:
	return
e:
	Fn11523(m, c+40, b-16, 368)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
d:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b-8))))
	if g != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn751(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, S, g, T, l, f, n, U, q, h, o, V, r, W, X, s int32
	var i, t, Y, d, e, u, Z, p, v, w, aa, x, ab, y, z, A int32
	var j, B, k, C, D, E, F, G, H, b, c, I, J, K, L, N int32
	var O, P, Q int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = Fn9490(m, (R-int32(uint32(S^-1)>>30)&1)<<4+120)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	l = 0
	base.MemoryFill(m, g, l, int32(72))
	f = g + 40
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 377
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	n = g + 72
	Fn11602(m, n, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = q
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == q {
		goto a
	}
	o = g + 104
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if V&2 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if r == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	X = *(*int32)(unsafe.Add(a, uint32(W+r)))
	s = X
d:
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	t = i + h<<4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Y != 1 {
		goto e
	}
	A = h & 3
	if A != 0 {
		goto f
	}
	G = o
	H = i
g:
	if uint32((h-1)&268435455) < 3 {
		goto a
	}
	b = G
	c = H
h:
	ae = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	I = 24
	ag = *(*int64)(unsafe.Add(a, uint32(c+I)))
	*(*int64)(unsafe.Add(a, uint32(b+I))) = ag
	J = 16
	ah = *(*int64)(unsafe.Add(a, uint32(c+J)))
	*(*int64)(unsafe.Add(a, uint32(b+J))) = ah
	K = 40
	ai = *(*int64)(unsafe.Add(a, uint32(c+K)))
	*(*int64)(unsafe.Add(a, uint32(b+K))) = ai
	L = 32
	aj = *(*int64)(unsafe.Add(a, uint32(c+L)))
	*(*int64)(unsafe.Add(a, uint32(b+L))) = aj
	N = 48
	ak = *(*int64)(unsafe.Add(a, uint32(c+N)))
	*(*int64)(unsafe.Add(a, uint32(b+N))) = ak
	O = 56
	al = *(*int64)(unsafe.Add(a, uint32(c+O)))
	*(*int64)(unsafe.Add(a, uint32(b+O))) = al
	P = -64
	Q = c - P
	if Q != t {
		b = b - P
		c = Q
		goto h
	}
a:
	return n
b:
	return 0
c:
	s = l0 + 32
	goto d
e:
	d = o
	e = i
i:
	u = 4
	Z = *(*int32)(unsafe.Add(a, uint32(e+u)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	v = 8
	w = *(*int32)(unsafe.Add(a, uint32(e+v)))
	*(*int32)(unsafe.Add(a, uint32(d+v))) = w
	*(*int32)(unsafe.Add(a, uint32(d+u))) = Z
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if w&65280 != 0 {
		goto j
	}
k:
	x = 12
	ab = *(*int32)(unsafe.Add(a, uint32(e+x)))
	*(*int32)(unsafe.Add(a, uint32(d+x))) = ab
	y = 16
	z = e + y
	if z != t {
		d = d + y
		e = z
		goto i
	}
	goto a
j:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aa + 1
	goto k
f:
	j = o
	B = A
	k = i
l:
	ac = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(j))) = ad
	C = 16
	D = j + C
	E = k + C
	F = B - 1
	if F != 0 {
		j = D
		B = F
		k = E
		goto l
	}
	G = D
	H = E
	goto g
}
func Fn803(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, b, d, h, i, e int32
	_ = f
	c = *(*int32)(unsafe.Add(a, _consts[9]))
	if c != 0 {
		goto c
	}
d:
	e = 0
	*(*uint8)(unsafe.Add(a, _consts[10])) = uint8(e)
	return e
c:
	f = Fn13345(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[9]))
	if b != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, _consts[9])) = 0
	goto d
a:
	return 0
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if d != 0 {
		goto g
	}
b:
	Fn9443(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto f
g:
	Fn9443(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn828(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, f, S, k, T, o, g, l, U, p, V, W, q, h, r int32
	var X, d, e, s, Y, n, t, u, Z, v, aa, w, x, y, i, z int32
	var j, A, B, C, D, E, F, b, c, G, H, I, J, K, L, N int32
	var O int32
	var P, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = Fn9490(m, (Q-int32(uint32(R^-1)>>30)&1)<<4 - -64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	P = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(f))) = P
	k = f + 16
	Fn11602(m, k, l0)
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
func Fn906(m *base.Module, l0 int32) {
	a := m.M
	var d, g, e, b, f, c, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if g != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) < 2 {
		goto a
	}
	b = d + 1
	f = e
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	c = f - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if h != 0 {
		goto a
	}
	if 2 <= uint32(c) {
		b = b + 1
		f = c
		goto b
	}
a:
	return
}
func Fn907(m *base.Module, l0 int32) {
	a := m.M
	var c, f, g, d, h, b, e, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = f + g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d+c-1))))
	if h != 0 {
		goto a
	}
	b = c - 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	e = b - 1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e+d))))
	if i != 0 {
		goto a
	}
	if b != 0 {
		b = e
		goto b
	}
a:
	return
}
func Fn935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn12194(m, a)
	b = m.M
	e = m.ExcPending
	if e == 0 {
		goto c
	}
	return 0
}
func Fn1003(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, f, e, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d&64 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	e = f - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	if d&128 != 0 {
		goto c
	}
	Fn9443(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	Fn9443(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	return
c:
	Fn28045(m, b)
	a = m.M
	Fn9443(m, c)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
b:
	return
}
func Fn1083(m *base.Module, l0 int32, l1 int32) {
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
	Fn12623(m, h, l1)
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
func Fn1291(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, p, b, q, d, f, h, i, j, r, k, l, n, s, c int32
	var t, o, u, v int32
	e = 0
	if l0 == e {
		b = e
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		b = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	b = p
b:
	if b == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if h == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if i == 0 {
		goto c
	}
	j = Fn12297(m, i, f)
	a = m.M
	if j != 0 {
		c = j
		goto d
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if r == 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if k == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if l == 0 {
		goto a
	}
	n = Fn12297(m, l, f)
	a = m.M
	if n != 0 {
		c = n
		goto d
	}
a:
	s = Fn12234(m, f)
	a = m.M
	c = s
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if c != 0 {
		goto f
	}
	o = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	u = Fn1391(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto h
	}
	return u
e:
	Fn1206(m, 11, 1)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return -1
	}
h:
	return 0
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)+40))
	o = t
	goto g
}
func Fn1292(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, p, b, q, d, f, h, i, j, r, k, l, n, s, c int32
	var t, o, u, v int32
	e = 0
	if l0 == e {
		b = e
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		b = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	b = p
b:
	if b == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if h == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if i == 0 {
		goto c
	}
	j = Fn12297(m, i, f)
	a = m.M
	if j != 0 {
		c = j
		goto d
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if r == 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if k == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if l == 0 {
		goto a
	}
	n = Fn12297(m, l, f)
	a = m.M
	if n != 0 {
		c = n
		goto d
	}
a:
	s = Fn12234(m, f)
	a = m.M
	c = s
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if c != 0 {
		goto f
	}
	o = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	u = Fn1373(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto h
	}
	return u
e:
	Fn1206(m, 11, 1)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return -1
	}
h:
	return 0
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)+40))
	o = t
	goto g
}
func Fn1293(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, p, b, q, d, f, h, i, j, r, k, l, n, s, c int32
	var t, o, u, v int32
	e = 0
	if l0 == e {
		b = e
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		b = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	b = p
b:
	if b == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if h == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if i == 0 {
		goto c
	}
	j = Fn12297(m, i, f)
	a = m.M
	if j != 0 {
		c = j
		goto d
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if r == 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if k == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if l == 0 {
		goto a
	}
	n = Fn12297(m, l, f)
	a = m.M
	if n != 0 {
		c = n
		goto d
	}
a:
	s = Fn12234(m, f)
	a = m.M
	c = s
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if c != 0 {
		goto f
	}
	o = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	u = Fn1374(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto h
	}
	return u
e:
	Fn1206(m, 11, 1)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return -1
	}
h:
	return 0
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)+40))
	o = t
	goto g
}
func Fn1343(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	e = Fn9565(m, d, 9053415, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != -1 {
		goto c
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g-16)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn1451(m, h, i, 0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1346(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, g, b, h, i, j, k, l int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(g-16)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+36))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = m.T0[i].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
d:
	l = m.G0
	m.G0 = l + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn9528(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto d
	}
c:
	return
}
func Fn1357(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, j, g, h, i, k, o, l, c, n, p, d int32
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if b == e {
		d = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l1 == f {
		goto c
	}
	if f&1 != 0 {
		goto d
	}
	j = f
e:
	if j != 0 {
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == l1 {
		goto f
	}
	if g == 0 {
		goto g
	}
	if l1 == 0 {
		goto h
	}
	h = g
	i = l1
i:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if k != o {
		goto j
	}
	l = 1
	if k != 0 {
		h = h + l
		i = i + l
		goto i
	}
	c = 1
b:
	if c == 0 {
		d = e
		goto a
	}
	n = 1
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if p != 0 {
		d = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	d = n
a:
	return d
c:
	return 1
d:
	j = 0
	goto e
f:
	c = 1
	goto b
g:
	c = 0
	goto b
h:
	c = 0
	goto b
j:
	c = 0
	goto b
}
func Fn1383(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, f, b, g, h, e, i int32
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	b = f
a:
	if b == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch h - 9 {
	case 0, 4:
		goto c
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if e == 0 {
		goto d
	}
	Fn1511(m, e, l1, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	return 0
b:
	Fn1206(m, 11, 1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return -1
	}
e:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return 0
d:
	return -1
}
func Fn1441(m *base.Module, l0 int32) int32 {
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
	g = Fn12297(m, f, d)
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
	j = Fn12297(m, i, d)
	a = m.M
	if j != 0 {
		b = j
		goto c
	}
a:
	n = Fn12234(m, d)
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
func Fn1461(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn1548(m, b, d, f, g, h, l1, i)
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
func Fn1473(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, i, f, c, g, j, d, k, l, n, h, o, p, q int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto a
	}
	b = Fn1197(m, e, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = 0
	if f == c {
		d = c
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		d = c
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	d = j
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = Fn1196(m, d, k, l, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if h == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn1511(m, h, l2, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	return
b:
	return
}
func Fn1477(m *base.Module, l0 int32, l1 int32) {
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
func Fn1489(m *base.Module, l0 int32, l1 int32) int32 {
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
		Fn1206(m, 11, 1)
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
func Fn1526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, b, h, i, e, j, k, f, l, n, c int32
	d = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if h == 10 {
		goto c
	}
	e = l1
d:
	j = Fn1542(m, e, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		c = d
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f < 0 {
		c = d
		goto b
	}
	l = Fn1448(m, l0-16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = base.B2i32(f < l)
b:
	m.G0 = b + 16
	return c
c:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = i + 8
	goto d
a:
	return 0
}
func Fn1531(m *base.Module, l0 int32) {
	a := m.M
	var b, e, c, d, f, g, h, i, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = e - 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	d = b + 16
	if c == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if h&-1008 != 0 {
		goto b
	}
	Fn11215(m, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	Fn1517(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
c:
	Fn11600(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn1517(m, l0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
}
func Fn1536(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, f, S, o, k, T, p, g, l, U, q, V, W, r, h int32
	var s, X, d, e, t, Y, n, u, v, Z, w, aa, x, y, z, i int32
	var A, j, B, C, D, E, F, G, b, c, H, I, J, K, L, N int32
	var O, P int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = Fn9490(m, (Q-int32(uint32(R^-1)>>30)&1)<<4+120)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	o = 72
	base.MemoryFill(m, f, int32(0), o)
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 25537188
	k = f + o
	Fn11602(m, k, l0)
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
func Fn1697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var e, a, b, f, c, d int32
	e = 0
	if l2 == e {
		goto b
	}
	a = e
c:
	b = Fn9240(m, l0, l1+a, l2-a)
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
func Fn1714(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g int32
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(b, _consts[11]))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 12
	f = Fn9565(m, d, 9069318, a)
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
func Fn1728(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, a, f, c, g, h, d int32
	e = m.G0
	a = e - 16
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, uint32(l1)+28))
	c = f & 3968
	if base.I32_popcnt(c) == 1 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = c
	Fn1749(m, l0, 0, 9244217, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	d = -1
c:
	m.G0 = a + 16
	return d
a:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_ctz(c))+uint32(_consts[12]))))
	d = g
	goto c
b:
	return 0
}
func Fn1826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn7553(m, c+16, g, 1, d, b, b, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn11805(m, l0)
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
func Fn1849(m *base.Module, l0 int32) int32 {
	a := m.M
	var P, Q, f, R, k, S, o, g, l, T, p, U, V, q, h, r int32
	var W, d, e, s, X, n, t, u, Y, v, Z, w, x, y, i, z int32
	var j, A, B, C, D, E, F, b, c, G, H, I, J, K, L, N int32
	var O int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = Fn9490(m, (P-int32(uint32(Q^-1)>>30)&1)<<4+56)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	k = f + 8
	Fn11602(m, k, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = o
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == o {
		goto a
	}
	l = f + 40
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if T&2 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if p == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = *(*int32)(unsafe.Add(a, uint32(U+p)))
	q = V
d:
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	r = h + g<<4
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if W != 1 {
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
	ac = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	G = 24
	ae = *(*int64)(unsafe.Add(a, uint32(c+G)))
	*(*int64)(unsafe.Add(a, uint32(b+G))) = ae
	H = 16
	af = *(*int64)(unsafe.Add(a, uint32(c+H)))
	*(*int64)(unsafe.Add(a, uint32(b+H))) = af
	I = 40
	ag = *(*int64)(unsafe.Add(a, uint32(c+I)))
	*(*int64)(unsafe.Add(a, uint32(b+I))) = ag
	J = 32
	ah = *(*int64)(unsafe.Add(a, uint32(c+J)))
	*(*int64)(unsafe.Add(a, uint32(b+J))) = ah
	K = 48
	ai = *(*int64)(unsafe.Add(a, uint32(c+K)))
	*(*int64)(unsafe.Add(a, uint32(b+K))) = ai
	L = 56
	aj = *(*int64)(unsafe.Add(a, uint32(c+L)))
	*(*int64)(unsafe.Add(a, uint32(b+L))) = aj
	N = -64
	O = c - N
	if O != r {
		b = b - N
		c = O
		goto h
	}
a:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 25538096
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
	X = *(*int32)(unsafe.Add(a, uint32(e+s)))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(e+t)))
	*(*int32)(unsafe.Add(a, uint32(d+t))) = u
	*(*int32)(unsafe.Add(a, uint32(d+s))) = X
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if u&65280 != 0 {
		goto j
	}
k:
	v = 12
	Z = *(*int32)(unsafe.Add(a, uint32(e+v)))
	*(*int32)(unsafe.Add(a, uint32(d+v))) = Z
	w = 16
	x = e + w
	if x != r {
		d = d + w
		e = x
		goto i
	}
	goto a
j:
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Y + 1
	goto k
f:
	i = l
	z = y
	j = h
l:
	aa = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = ab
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
func Fn2016(m *base.Module, l0 float64, l1 float64) float64 {
	var b, a, c float64
	b = float64(0)
	if base.F64_lt(l0, b) != 0 {
		a = base.F64_neg(l0)
	} else {
		a = l0
	}
	if base.F64_lt(a, float64(1)) != 0 {
		c = base.F64_add(base.F64_mul(a, base.F64_mul(a, base.F64_add(base.F64_add(a, a), float64(-3)))), float64(1))
	} else {
		c = b
	}
	return c
}
func Fn2026(m *base.Module, l0 float64, l1 float64) float64 {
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
			p = Fn27894(m, d, float64(0))
			a = m.M
			b = p
		}
	} else {
		if 2146435072 <= uint32(l) {
			b = base.F64_sub(d, d)
		} else {
			B = Fn27895(m, d, f)
			a = m.M
			h = *(*float64)(unsafe.Add(a, uint32(f)+8))
			i = *(*float64)(unsafe.Add(a, uint32(f)))
			switch B&3 - 1 {
			case 0:
				r = Fn27896(m, i, h, 1)
				a = m.M
				b = base.F64_neg(r)
			case 1:
				s = Fn27894(m, i, h)
				a = m.M
				b = base.F64_neg(s)
			case 2:
				t = Fn27896(m, i, h, 1)
				a = m.M
				b = t
			default:
				q = Fn27894(m, i, h)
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
			u = Fn27894(m, e, float64(0))
			a = m.M
			c = u
		}
	} else {
		if 2146435072 <= uint32(n) {
			c = base.F64_sub(e, e)
		} else {
			D = Fn27895(m, e, g)
			a = m.M
			j = *(*float64)(unsafe.Add(a, uint32(g)+8))
			k = *(*float64)(unsafe.Add(a, uint32(g)))
			switch D&3 - 1 {
			case 0:
				w = Fn27896(m, k, j, 1)
				a = m.M
				c = base.F64_neg(w)
			case 1:
				x = Fn27894(m, k, j)
				a = m.M
				c = base.F64_neg(x)
			case 2:
				y = Fn27896(m, k, j, 1)
				a = m.M
				c = y
			default:
				v = Fn27894(m, k, j)
				a = m.M
				c = v
			}
		}
	}
	m.G0 = g + 16
	z = Fn2009(m, l0, l0)
	a = m.M
	return base.F64_mul(base.F64_add(base.F64_mul(b, float64(0.07999999821186066)), base.F64_add(base.F64_mul(c, float64(0.5)), float64(0.41999998688697815))), z)
}
func Fn2034(m *base.Module, l0 int32) int32 {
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
func Fn2066(m *base.Module, l0 int32) {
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
		b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		c = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 4096)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return
		}
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4096
		*(*int32)(unsafe.Add(a, uint32(b))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
		i = m.G0
		m.G0 = i + 32
		return
	}
}
func Fn2073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2075(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var n int64
	var b, o, g, h, p, q, r, s, c, t, i, j, u, v, w, x float64
	var d float64
	var y, e, k, z, A, f, l, B int32
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = n
	b = base.F64_div(base.F64_mul(l1, float64(3.141592653589793)), float64(180))
	y = m.G0
	e = y - 16
	m.G0 = e
	k = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if uint32(k) <= 1072243195 {
		if uint32(k) < 1044816030 {
			c = float64(1)
		} else {
			o = Fn27894(m, b, float64(0))
			a = m.M
			c = o
		}
	} else {
		if 2146435072 <= uint32(k) {
			c = base.F64_sub(b, b)
		} else {
			z = Fn27895(m, b, e)
			a = m.M
			g = *(*float64)(unsafe.Add(a, uint32(e)+8))
			h = *(*float64)(unsafe.Add(a, uint32(e)))
			switch z&3 - 1 {
			case 0:
				q = Fn27896(m, h, g, 1)
				a = m.M
				c = base.F64_neg(q)
			case 1:
				r = Fn27894(m, h, g)
				a = m.M
				c = base.F64_neg(r)
			case 2:
				s = Fn27896(m, h, g, 1)
				a = m.M
				c = s
			default:
				p = Fn27894(m, h, g)
				a = m.M
				c = p
			}
		}
	}
	m.G0 = e + 16
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = c
	A = m.G0
	f = A - 16
	m.G0 = f
	l = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if uint32(l) <= 1072243195 {
		if uint32(l) < 1045430272 {
			d = b
		} else {
			t = Fn27896(m, b, float64(0), 0)
			a = m.M
			d = t
		}
	} else {
		if 2146435072 <= uint32(l) {
			d = base.F64_sub(b, b)
		} else {
			B = Fn27895(m, b, f)
			a = m.M
			i = *(*float64)(unsafe.Add(a, uint32(f)+8))
			j = *(*float64)(unsafe.Add(a, uint32(f)))
			switch B&3 - 1 {
			case 0:
				v = Fn27894(m, j, i)
				a = m.M
				d = v
			case 1:
				w = Fn27896(m, j, i, 1)
				a = m.M
				d = base.F64_neg(w)
			case 2:
				x = Fn27894(m, j, i)
				a = m.M
				d = base.F64_neg(x)
			default:
				u = Fn27896(m, j, i, 1)
				a = m.M
				d = u
			}
		}
	}
	m.G0 = f + 16
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = base.F64_neg(d)
	return 1
}
func Fn2082(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, c, g, h, i int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn2109(m, 4, 9313928, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if l0 != 0 {
		goto b
	}
	c = 0
c:
	if c == 0 {
		goto d
	}
	Fn12165(m, c, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	c = f
	goto c
d:
	Fn2109(m, 3, 9342412, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn27830(m, 99)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2171(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(b)
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(c)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(d)
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(e)
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(f)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(g)
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(h)
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(i)
	return
}
func Fn2213(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, t, h, u, v, aP, aQ, w, aR, aS, x, aT, aU, y, aV, aW int32
	var z, aX, aY, A, aZ, a0, B, a1, a2, C, a3, a4, D, a5, a6, E int32
	var a7, a8, F, a9, ba, G, bb, bc, H, bd, be, I, bf, bg, J, bh int32
	var bi, K, bj, bk, L, i, j, k, N, l, d, bl, bm, O, P, n int32
	var bn, bo, Q, R, bp, bq, S, T, U, V, br, e, W, X, Y, bs int32
	var Z, bt, aa, bu, ab, ac, bv, bw, bx, ad, ae, c, af, ag, by, bz int32
	var ah, bA, bB, ai, bC, bD, aj, bE, bF, ak, bG, bH, al, bI, bJ, am int32
	var bK, bL, an, bM, bN, ao, bO, bP, ap, bQ, bR, aq, bS, bT, ar, bU int32
	var bV, as, bW, bX, at, bY, bZ, au, b0, b1, av, b2, b3, aw, o, p int32
	var q, ax, r, f, b4, b5, ay, az, s, b6, b7, aA, aB, b8, b9, aC int32
	var aD, aE, aF, ca, g, aG, aH, aI, cb, aJ, cc, aK, cd, aL, aM, ce int32
	var cf, cg, aN, aO int32
	var ch, ci int64
	b = l1 - -64
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+80)))
	h = 16 - t
	if h != 0 {
		base.MemoryFill(m, b+t, h, h)
	} else {
	}
	u = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(v)
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aQ = v ^ aP
	*(*uint8)(unsafe.Add(a, uint32(l1)+32)) = uint8(aQ)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+17)) = uint8(w)
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	aS = w ^ aR
	*(*uint8)(unsafe.Add(a, uint32(l1)+33)) = uint8(aS)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(x)
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	aU = x ^ aT
	*(*uint8)(unsafe.Add(a, uint32(l1)+34)) = uint8(aU)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+19)) = uint8(y)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	aW = y ^ aV
	*(*uint8)(unsafe.Add(a, uint32(l1)+35)) = uint8(aW)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(z)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	aY = z ^ aX
	*(*uint8)(unsafe.Add(a, uint32(l1)+36)) = uint8(aY)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+21)) = uint8(A)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	a0 = A ^ aZ
	*(*uint8)(unsafe.Add(a, uint32(l1)+37)) = uint8(a0)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+22)) = uint8(B)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	a2 = B ^ a1
	*(*uint8)(unsafe.Add(a, uint32(l1)+38)) = uint8(a2)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+23)) = uint8(C)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	a4 = C ^ a3
	*(*uint8)(unsafe.Add(a, uint32(l1)+39)) = uint8(a4)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(D)
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	a6 = D ^ a5
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(a6)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+25)) = uint8(E)
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	a8 = E ^ a7
	*(*uint8)(unsafe.Add(a, uint32(l1)+41)) = uint8(a8)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+26)) = uint8(F)
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	ba = F ^ a9
	*(*uint8)(unsafe.Add(a, uint32(l1)+42)) = uint8(ba)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+27)) = uint8(G)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	bc = G ^ bb
	*(*uint8)(unsafe.Add(a, uint32(l1)+43)) = uint8(bc)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(H)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	be = H ^ bd
	*(*uint8)(unsafe.Add(a, uint32(l1)+44)) = uint8(be)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+29)) = uint8(I)
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	bg = I ^ bf
	*(*uint8)(unsafe.Add(a, uint32(l1)+45)) = uint8(bg)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(J)
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	bi = J ^ bh
	*(*uint8)(unsafe.Add(a, uint32(l1)+46)) = uint8(bi)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+31)) = uint8(K)
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	bk = K ^ bj
	*(*uint8)(unsafe.Add(a, uint32(l1)+47)) = uint8(bk)
	i = u
	k = u
	L = i
	j = k
	for {
		N = L & 255
		l = 0
		for {
			d = l1 + l
			bl = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[13]))))
			bm = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			O = bl ^ bm
			*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(O)
			P = d + 1
			n = 255
			bn = int32(*(*uint8)(unsafe.Add(a, uint32(O&n)+uint32(_consts[13]))))
			bo = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
			Q = bn ^ bo
			*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(Q)
			R = d + 2
			bp = int32(*(*uint8)(unsafe.Add(a, uint32(Q&n)+uint32(_consts[13]))))
			bq = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
			S = bp ^ bq
			*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(S)
			T = S & n
			U = l + 3
			if U != 48 {
				N = T
				l = U
				continue
			}
			break
			break
		}
		V = j + 1
		if V != 18 {
			i = T + j
			k = V
			L = i
			j = k
			continue
		}
		break
		break
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+63)))
	e = 0
	W = br
	for {
		X = l1 + e
		Y = X + 48
		bs = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
		Z = b + e
		bt = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
		aa = 255
		bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt^W&aa)+uint32(_consts[13]))))
		ab = bs ^ bu
		*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(ab)
		ac = X + 49
		bv = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
		bw = int32(*(*uint8)(unsafe.Add(a, uint32(Z+1))))
		bx = int32(*(*uint8)(unsafe.Add(a, uint32((bw^ab)&aa)+uint32(_consts[13]))))
		ad = bv ^ bx
		*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(ad)
		ae = e + 2
		if ae != 16 {
			e = ae
			W = ad
			continue
		}
		break
		break
	}
	c = l1 + 48
	af = 0
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(ag)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bz = ag ^ by
	*(*uint8)(unsafe.Add(a, uint32(l1)+32)) = uint8(bz)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+17)) = uint8(ah)
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	bB = ah ^ bA
	*(*uint8)(unsafe.Add(a, uint32(l1)+33)) = uint8(bB)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(ai)
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	bD = ai ^ bC
	*(*uint8)(unsafe.Add(a, uint32(l1)+34)) = uint8(bD)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+19)) = uint8(aj)
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	bF = aj ^ bE
	*(*uint8)(unsafe.Add(a, uint32(l1)+35)) = uint8(bF)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(ak)
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	bH = ak ^ bG
	*(*uint8)(unsafe.Add(a, uint32(l1)+36)) = uint8(bH)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+21)) = uint8(al)
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	bJ = al ^ bI
	*(*uint8)(unsafe.Add(a, uint32(l1)+37)) = uint8(bJ)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+22)) = uint8(am)
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	bL = am ^ bK
	*(*uint8)(unsafe.Add(a, uint32(l1)+38)) = uint8(bL)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+23)) = uint8(an)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	bN = an ^ bM
	*(*uint8)(unsafe.Add(a, uint32(l1)+39)) = uint8(bN)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(ao)
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	bP = ao ^ bO
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(bP)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+25)) = uint8(ap)
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	bR = ap ^ bQ
	*(*uint8)(unsafe.Add(a, uint32(l1)+41)) = uint8(bR)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+26)) = uint8(aq)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	bT = aq ^ bS
	*(*uint8)(unsafe.Add(a, uint32(l1)+42)) = uint8(bT)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+27)) = uint8(ar)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	bV = ar ^ bU
	*(*uint8)(unsafe.Add(a, uint32(l1)+43)) = uint8(bV)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(as)
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	bX = as ^ bW
	*(*uint8)(unsafe.Add(a, uint32(l1)+44)) = uint8(bX)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+29)) = uint8(at)
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	bZ = at ^ bY
	*(*uint8)(unsafe.Add(a, uint32(l1)+45)) = uint8(bZ)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(au)
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	b1 = au ^ b0
	*(*uint8)(unsafe.Add(a, uint32(l1)+46)) = uint8(b1)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+31)) = uint8(av)
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	b3 = av ^ b2
	*(*uint8)(unsafe.Add(a, uint32(l1)+47)) = uint8(b3)
	o = af
	q = af
	aw = o
	p = q
	for {
		ax = aw & 255
		r = 0
		for {
			f = l1 + r
			b4 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[13]))))
			b5 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
			ay = b4 ^ b5
			*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ay)
			az = f + 1
			s = 255
			b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ay&s)+uint32(_consts[13]))))
			b7 = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
			aA = b6 ^ b7
			*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(aA)
			aB = f + 2
			b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aA&s)+uint32(_consts[13]))))
			b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
			aC = b8 ^ b9
			*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(aC)
			aD = aC & s
			aE = r + 3
			if aE != 48 {
				ax = aD
				r = aE
				continue
			}
			break
			break
		}
		aF = p + 1
		if aF != 18 {
			o = aD + p
			q = aF
			aw = o
			p = q
			continue
		}
		break
		break
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+63)))
	g = 0
	aG = ca
	for {
		aH = l1 + g
		aI = aH + 48
		cb = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
		aJ = c + g
		cc = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
		aK = 255
		cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc^aG&aK)+uint32(_consts[13]))))
		aL = cb ^ cd
		*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(aL)
		aM = aH + 49
		ce = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
		cf = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+1))))
		cg = int32(*(*uint8)(unsafe.Add(a, uint32((cf^aL)&aK)+uint32(_consts[13]))))
		aN = ce ^ cg
		*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(aN)
		aO = g + 2
		if aO != 16 {
			g = aO
			aG = aN
			continue
		}
		break
		break
	}
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ci
	return
}
func Fn2242(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4942790177982912921
	return
}
func Fn2331(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, f, S, k, T, o, g, l, U, p, V, W, q, h, r int32
	var X, d, e, s, Y, n, t, u, Z, v, aa, w, x, y, i, z int32
	var j, A, B, C, D, E, F, b, c, G, H, I, J, K, L, N int32
	var O int32
	var P, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = Fn9490(m, (Q-int32(uint32(R^-1)>>30)&1)<<4 - -64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	P = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(f))) = P
	k = f + 16
	Fn11602(m, k, l0)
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
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 25538248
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
func Fn2376(m *base.Module, l0 int32) {
	a := m.M
	var c, b, e, f, d, g int32
	if l0 != 0 {
		goto b
	}
	c = 25538388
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
	Fn9443(m, b)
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
func Fn2388(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, e, a, f, g, h, i, j, d int32
	c = 0
	e = m.G0
	a = e - 176
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	f = Fn26511(m, l0, a+16, 157, a+12)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if 0 < h {
		d = c
		goto b
	}
	if f <= 0 {
		d = c
		goto b
	}
	i = Fn9499(m, a+16)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = i
b:
	m.G0 = a + 176
	return d
a:
	return 0
}
func Fn2402(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, S, d, T, o, k, U, p, g, l, V, q, W, X, r, h int32
	var s, Y, e, f, t, Z, n, u, v, aa, w, ab, x, y, z, i int32
	var A, j, B, C, D, E, F, G, b, c, H, I, J, K, L, N int32
	var O, P int32
	var Q, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn9490(m, (R-int32(uint32(S^-1)>>30)&1)<<4 - -64)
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
	o = 25538388
e:
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	k = d + 16
	Fn11602(m, k, l0)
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
func Fn2411(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	_, _, _ = b, e, g
	b = 25538400
	c = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	d = 1
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(d)
	e = 25538396
	f = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = 0
	g = Fn2410(m, l0, l0+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = f
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(c)
	return
}
func Fn2437(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, S, d, T, k, U, o, g, l, V, p, W, X, q, h, r int32
	var Y, e, f, s, Z, n, t, u, aa, v, ab, w, x, y, i, z int32
	var j, A, B, C, D, E, F, b, c, G, H, I, J, K, L, N int32
	var O, P int32
	var Q, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn9490(m, (R-int32(uint32(S^-1)>>30)&1)<<4 - -64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(d))) = Q
	k = d + 16
	Fn11602(m, k, l0)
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
	P = 25538388
j:
	*(*int64)(unsafe.Add(a, uint32(P))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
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
func Fn2439(m *base.Module, l0 int32) {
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
	Fn11215(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto e
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto c
d:
	Fn11600(m, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto a
	}
e:
	return
}
func Fn2505(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	_, _, _ = b, e, g
	b = 25538400
	c = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	d = 1
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(d)
	e = 25538396
	f = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = 0
	g = Fn2504(m, l0, l0+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = f
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(c)
	return
}
func Fn2517(m *base.Module, l0 int32) {
	a := m.M
	var d, e, c, b, f, g, h, i, j, k int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	c = l0 - 8
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b != 0 {
		goto c
	}
d:
	Fn2376(m, l0-16)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn11604(m, l0)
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
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.T0[g].(func(*base.Module, int32))(m, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 0
		goto d
	}
a:
	return
}
func Fn2520(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	_, _, _ = b, e, g
	b = 25538400
	c = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	d = 1
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(d)
	e = 25538396
	f = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = 0
	g = Fn2519(m, l0, l0+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = f
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(c)
	return
}
func Fn2524(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, b, c, g, h, i, j, k int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto c
	}
	Fn11604(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = l0 - 16
	if b != 0 {
		goto d
	}
e:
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
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	Fn2376(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto e
f:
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
func Fn2525(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, f, S, T, k, U, o, g, l, V, p, W, X, q, h int32
	var r, Y, d, e, s, Z, n, t, u, aa, v, ab, w, x, y, i int32
	var z, j, A, B, C, D, E, F, b, c, G, H, I, J, K, L int32
	var N, O int32
	var P, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = Fn9490(m, (Q-int32(uint32(R^-1)>>30)&1)<<4 - -64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	P = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(f))) = P
	Fn2506(m, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = f + 16
	Fn11602(m, k, l0)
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
func Fn2547(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2561(m *base.Module, l0 int32) {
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
	Fn2376(m, l0-16)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn11604(m, l0)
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
	f = Fn24104(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn24939(m, f)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 0
		goto d
	}
a:
	return
}
func Fn2655(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_, _ = c, e
	c = 25538400
	d = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	b = 1
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(b)
	e = 25538396
	f = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = 0
	Fn2653(m, l0, l0+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = f
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(d)
	return
}
func Fn2674(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	_, _, _ = b, e, g
	b = 25538400
	c = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	d = 1
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(d)
	e = 25538396
	f = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = 0
	g = Fn2673(m, l0, l0+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = f
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(c)
	return
}
func Fn2695(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	_, _, _ = b, e, g
	b = 25538400
	c = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	d = 1
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(d)
	e = 25538396
	f = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = 0
	g = Fn2694(m, l0, l0+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = f
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(c)
	return
}
func Fn2750(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, c, h, i, j int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	f = Fn26996(m, e, l1, b+12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if c != 0 {
		goto c
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = 4294967295
	m.G0 = b + 16
	return
a:
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.T0[i].(func(*base.Module, int32))(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2764(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, b, h, c, d, i, j int32
	Fn2376(m, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn2376(m, b-40)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b-32)))
	if c == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	return
a:
	return
b:
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return
c:
	d = 0
	Fn11878(m, d, 8586591, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return
}
func Fn2768(m *base.Module, l0 int32) {
	a := m.M
	var d, e, c, b, f, g, h, i, j, k int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	c = l0 - 8
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	Fn2376(m, l0-16)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn11604(m, l0)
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
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.T0[g].(func(*base.Module, int32))(m, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto d
	}
a:
	return
}
func Fn2770(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, S, d, T, k, U, o, g, l, V, p, W, X, q, h, r int32
	var Y, e, f, s, Z, n, t, u, aa, v, ab, w, x, y, i, z int32
	var j, A, B, C, D, E, F, b, c, G, H, I, J, K, L, N int32
	var O, P int32
	var Q, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn9490(m, (R-int32(uint32(S^-1)>>30)&1)<<4 - -64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(d))) = Q
	k = d + 16
	Fn11602(m, k, l0)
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
	P = 25538388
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
func Fn2816(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	_, _, _ = b, e, g
	b = 25538400
	c = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	d = 1
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(d)
	e = 25538396
	f = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = 0
	g = Fn2817(m, l0, l0+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = f
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(c)
	return
}
func Fn2827(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, S, d, T, k, U, o, g, l, V, p, W, X, q, h, r int32
	var Y, e, f, s, Z, n, t, u, aa, v, ab, w, x, y, i, z int32
	var j, A, B, C, D, E, F, b, c, G, H, I, J, K, L, N int32
	var O, P int32
	var Q, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn9490(m, (R-int32(uint32(S^-1)>>30)&1)<<4 - -64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(d))) = Q
	k = d + 16
	Fn11602(m, k, l0)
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
	P = 25538388
j:
	*(*int64)(unsafe.Add(a, uint32(P))) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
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
func Fn2896(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, a, g, h, i, c, d, e int32
	f = m.G0
	a = f - 16
	m.G0 = a
	Fn2376(m, 0)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn2852(m, l0, a+12)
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
func Fn2946(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e, f, g int32
	c = m.G0
	a = c - 32
	m.G0 = a
	Fn7601(m)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 8777797
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 8446767
	Fn7603(m, 2, a+16)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 9211843
	*(*int32)(unsafe.Add(b, uint32(a))) = 8669739
	Fn7603(m, 2, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn7604(m)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = a + 32
		return
	}
a:
	return
}
func Fn2948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, f, e, b int32
	if l0 == 0 {
		goto b
	}
	c = 7
	if l1 == 0 {
		b = c
		goto a
	}
	if l2 == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = Fn3534(m, l1*l2<<2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto d
	}
	e = 2
e:
	b = e
a:
	return b
b:
	return 3
c:
	return 0
d:
	e = 0
	goto e
}
func Fn2971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, f, c, d int32
	if uint32(l3) < 17 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = Fn2986(m, e, l3+1)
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
func Fn2982(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k int32
	_ = h
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto c
	}
d:
	j = Fn3537(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
b:
	return 0
c:
	b = c
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto f
	}
g:
	h = Fn3537(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d != 0 {
		b = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto d
f:
	f = Fn3537(m, e)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = f
		goto g
	}
a:
	return 0
}
func Fn2985(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, i, j, k, l, c, n, o, d int32
	if l0 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = Fn2982(m, e)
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
	i = Fn2967(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	k = Fn3537(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
	goto d
e:
	n = Fn3537(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
	goto f
}
func Fn2999(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn2988(m, l1, b, g)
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
func Fn3011(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, c, g, h, d, i, j, k, l int32
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto g
	}
h:
	k = Fn3537(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return k
b:
	return 0
c:
	e = Fn2967(m, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
		goto d
	}
a:
	return 0
e:
	g = Fn2985(m, c, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	goto f
g:
	i = Fn2985(m, d, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	goto h
}
func Fn3036(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	} else {
	}
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	} else {
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == d {
		e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
	} else {
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 == f {
		g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	} else {
	}
	return
}
func Fn3100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, f, c int32
	b = l2 + 4
	if uint32(l3) < uint32(b) {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if d != 33 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if e != 45 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	if f == 45 {
		*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 16
		return b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 60
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 12
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c
	return l2 + c
}
func Fn3113(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, d, e, h, f, b, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = g - c
	e = 52
	h = base.I32_div_s(d, e)
	f = (h + 1025) * e
	b = Fn3535(m, c, f)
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
func Fn3128(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	o = 20861600
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2-1))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[16]))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[16]))))
	s = *(*int32)(unsafe.Add(a, _consts[17]))
	t = base.I32_rem_u_s(q*(g*g)+l2, s)
	h = t << 4
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	if i == 0 {
		goto b
	}
	b = h + 20861616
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
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[19])))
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
	x = *(*int32)(unsafe.Add(a, _consts[20]))
	c = Fn2978(m, l0, x, l1, l2)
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
	u = Fn3006(m, j, l1, l2)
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
func Fn3137(m *base.Module, l0 int32) int32 {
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
	Fn3148(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2997(m, b+8, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2997(m, b, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = b + 16
		return 0
	}
a:
	return 0
}
func Fn3245(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d == 0 {
		return
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(e) < uint32(b+3) {
		return
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = f + b
	g = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(g)
	h = int32(*(*uint16)(unsafe.Add(a, _consts[22])))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 3
	return
}
func Fn3359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, i, j, d int32
	_ = g
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = e - f
	g = Fn2995(m, l1, l2, b)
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
func Fn3412(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3418(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if b == 47 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 2563
		return l1 + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[23])))
	if c != 255 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 2564
		d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = d - e
		return l1
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2562
	return l1
}
func Fn3442(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3469(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, h int32
	var g int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	} else {
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	} else {
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	} else {
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	} else {
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if f != 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	} else {
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2605
	h = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+40)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = g
	return
}
func Fn3533(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	o = 21184992
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2-1))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[16]))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[16]))))
	s = *(*int32)(unsafe.Add(a, _consts[24]))
	t = base.I32_rem_u_s(q*(g*g)+l2, s)
	h = t << 4
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
	if i == 0 {
		goto b
	}
	b = h + 21185008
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
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[26])))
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
	x = *(*int32)(unsafe.Add(a, _consts[20]))
	c = Fn2978(m, l0, x, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto h
	}
	if uint32(c) < 9 {
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c
	d = c
a:
	return d
d:
	u = Fn3006(m, j, l1, l2)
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
func Fn3551(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27])))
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
	y = Fn3558(m, i)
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
func Fn3564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, i, d int32
	c = Fn3562(m, 25634244, l0, l1, l2, l3, l4, 27)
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
	Fn3563(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = Fn2989(m, g, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = h
	goto d
}
func Fn3702(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b, k int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto d
	}
	if uint32(l0) <= 127 {
		goto e
	}
	i = Fn3932(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if 0 <= i {
		goto b
	}
	b = -1
c:
	k = m.G0
	m.G0 = k + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = 0
	goto c
e:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if 0 <= g {
		goto b
	}
	b = -1
	goto c
a:
	return 0
}
func Fn3899(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, b, j, k, l, n int32
	_, _ = h, k
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e != 0 {
		goto c
	}
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b != 0 {
		goto e
	}
a:
	n = m.G0
	m.G0 = n + 32
	return 0
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = m.T0[g].(func(*base.Module, int32, int32) int32)(m, -1, f)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto d
	}
f:
	return 0
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = m.T0[b].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	goto a
	goto a
}
func Fn3907(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, b, j, k, l, n int32
	_, _ = h, k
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
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b != 0 {
		goto e
	}
a:
	n = m.G0
	m.G0 = n + 32
	return 0
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = m.T0[g].(func(*base.Module, int32, int32) int32)(m, -1, f)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		goto d
	}
f:
	return 0
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = m.T0[b].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	goto a
	goto a
}
func Fn3928(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b, k int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto d
	}
	if uint32(l0) <= 255 {
		goto e
	}
	i = Fn3932(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if 0 <= i {
		goto b
	}
	b = -1
c:
	k = m.G0
	m.G0 = k + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = 0
	goto c
e:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if 0 <= g {
		goto b
	}
	b = -1
	goto c
a:
	return 0
}
func Fn3942(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, c, h, g, i, d int32
	e = 9357320
	f = *(*int32)(unsafe.Add(a, _consts[29]))
	if f == 0 {
		d = e
		goto a
	}
	b = f
	c = 25488420
b:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if l0 != h {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = i
a:
	return d
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g != 0 {
		b = g
		c = c + 4
		goto b
	}
	d = e
	goto a
}
func Fn3957(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f int32
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 8
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 12
	e = Fn9565(m, d, 8580701, a)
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
func Fn4067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c int32
	var e, f int64
	b = Fn9465(m)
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
func Fn4087(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11878(m, c, 8479556, c)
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
func Fn4097(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, i, j, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto b
	}
c:
	if l2 != 0 {
		d = -1
		goto a
	}
	c = 0
	Fn11878(m, c, 8479556, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	return -1
a:
	return d
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	d = 0
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 < uint32(e) {
		goto e
	}
	goto c
d:
	return 0
}
func Fn4098(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g int32
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 12
	e = Fn9565(m, d, 8720096, a)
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
func Fn4100(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, c, a, d, f int32
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	if l1&c != 0 {
		goto a
	}
	if l1&32 == 0 {
		goto b
	}
	d = 8418578
c:
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = d
	Fn4034(m, 9211274, 0, 8563636, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto d
	}
b:
	m.G0 = a + 16
	return
a:
	d = 8418706
	goto c
d:
	return
}
func Fn4321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, c, e, f int32
	_ = e
	d = m.G0
	a = d - 272
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+136)) = l1
	base.MemoryFill(m, a+140, int32(0), int32(128))
	if l2 != 0 {
		c = 402653188
	} else {
		c = 134217732
	}
	*(*int32)(unsafe.Add(b, uint32(a)+268)) = c
	e = Fn12087(m, l0, a+136, a)
	b = m.M
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	m.G0 = a + 272
	return f
}
func Fn4357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, e, j, c, k, f, d, l, n, o, g, h, p, q, b int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = Fn11583(m, l0, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e != 0 {
		b = e
		goto b
	}
	c = i - 8
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if f == 0 {
		goto c
	}
	h = f
d:
	p = Fn11259(m, h, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = p
b:
	return b
a:
	return 0
c:
	d = 0
	l = Fn4353(m, c, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		b = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if g == 0 {
		b = d
		goto b
	}
	h = g
	goto d
}
func Fn4398(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e int32
	var f, g int64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 11 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	g = *(*int64)(unsafe.Add(a, uint32(l1+19)))
	if f^8247308598697620849|(g^7453010373643565426) != 0 {
		goto a
	}
	b = 0
	Fn11878(m, b, 8402674, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	return
a:
	Fn11573(m, l0, l1, l2)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
b:
	return
}
func Fn4474(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn11319(m, j, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn9443(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = Fn27204(m, f, g)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto c
	}
a:
	return 0
}
func Fn4485(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, o, f, g, h, p, i, d, j, c, q, e, r int32
	var s int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	b = Fn27164(m, l, l0)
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
	Fn27143(m, b)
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
	Fn4470(m, l1, h, i, e, 0, 8979600, 646)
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
func Fn4508(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e, f, g int32
	c = m.G0
	a = c - 32
	m.G0 = a
	Fn7601(m)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 8930257
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 8422030
	Fn7603(m, 2, a+16)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 23763920
	*(*int32)(unsafe.Add(b, uint32(a))) = 8399932
	Fn7603(m, 2, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn7604(m)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = a + 32
		return
	}
a:
	return
}
func Fn4675(m *base.Module, l0 int32) int32 {
	var a, i, j, b, k, c, d, l, e, f, n, g, o, p, h, q int32
	_ = o
	a = 0
	i = Fn27191(m, l0, 1)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	h = 0
	Fn8929(m, h, 8, 8854349, h)
	q = m.ExcPending
	if q == 0 {
		return -1
	}
a:
	return 0
b:
	b = Fn27163(m, l0)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	g = a
d:
	o = Fn27191(m, l0, 0)
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return g
c:
	c = a
	d = b
e:
	Fn27143(m, d)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = c + 1
	f = Fn27163(m, l0)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f != 0 {
		c = e
		d = f
		goto e
	}
	g = e
	goto d
}
func Fn4692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4760(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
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
	j = Fn10008(m, i, d, 8490653, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return
}
func Fn4761(m *base.Module, l0 int32, l1 int32) {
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
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c)+228)))
	if n&16 != 0 {
		goto c
	}
	e = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	return
a:
	Fn9528(m)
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
	k = Fn10008(m, j, d, 8490653, d)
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
func Fn4767(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, j, c, k, d, l, n, e, o, f int32
	_ = l
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	c = *(*int32)(unsafe.Add(a, uint32(b-j)))
	if c == 0 {
		goto b
	}
	e = 2
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c)+228)))
	if o&e != 0 {
		goto c
	}
	f = e
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	return
a:
	Fn9528(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
e:
	return
b:
	k = *(*int32)(unsafe.Add(a, _consts[33]))
	d = 0
	l = Fn10008(m, k, d, 8490653, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	return
c:
	f = 3
	goto d
}
func Fn4771(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, b int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+106)))
	if e&4 != 0 {
		b = c
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if f == 0 {
		goto c
	}
b:
	h = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if h != 0 {
		b = c
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if i&16 == 0 {
		b = c
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	b = 2
a:
	return b
c:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if g&32 != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn4772(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, i, f, j, g, k, l, h, a int32
	c = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = int32(*(*uint16)(unsafe.Add(b, uint32(d)+106)))
	if e&4 != 0 {
		a = c
		goto a
	}
	if e&8 != 0 {
		a = c
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	f = i & 61440
	if f == 0 {
		a = c
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if f == j {
		a = c
		goto a
	}
	g = 0
	k = Fn4887(m, d, l1+4, g)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		goto c
	}
	h = g
d:
	a = h
a:
	return a
b:
	return 0
c:
	h = 2
	goto d
}
func Fn4773(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(b)+106)))
	if d&4 != 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		c = *(*int32)(unsafe.Add(a, uint32(b)+16))
		if e == c&61440 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
			f = d | 2
			*(*uint16)(unsafe.Add(a, uint32(b)+106)) = uint16(f)
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = c&-61441 | e
		}
	}
	return 0
}
func Fn4795(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, h, c, i, d, j, k, l int32
	_ = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	c = *(*int32)(unsafe.Add(a, uint32(b-h)))
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	return
a:
	Fn9528(m)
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
	j = Fn10008(m, i, d, 8491104, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return
}
func Fn4798(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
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
	k = Fn10008(m, j, d, 8491104, d)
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
func Fn4838(m *base.Module, l0 int32, l1 int32) int32 {
	var b, c, d, e, f, g, h, a int32
	b = 0
	c = Fn28008(m, l0, 47, l1)
	if c != 0 {
		a = b
	} else {
		d = Fn28008(m, l0, 92, l1)
		if d != 0 {
			a = b
		} else {
			e = Fn28008(m, l0, 58, l1)
			if e != 0 {
				a = b
			} else {
				f = Fn28008(m, l0, 59, l1)
				if f != 0 {
					a = b
				} else {
					g = Fn28008(m, l0, 10, l1)
					if g != 0 {
						a = b
					} else {
						h = Fn28008(m, l0, 13, l1)
						a = base.B2i32(h == 0)
					}
				}
			}
		}
	}
	return a
}
func Fn4874(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, d, e, c, h, i, b, j, k, f, l int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if g == 0 {
		goto c
	}
	d = l0
	e = l0
d:
	c = Fn4875(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if i == 0 {
		goto e
	}
	b = Fn4875(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if k == 0 {
		goto f
	}
	f = Fn4875(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f != b {
		d = b
		e = f
		goto d
	}
b:
	return 0
c:
	return l0
a:
	return 0
e:
	return c
f:
	return b
}
func Fn5240(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = f
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if c == 8 {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(a, _consts[36]))
	f = Fn9987(m, e, 8413250, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
d:
	h = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn5436(m, l0, l1, b, h)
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
func Fn5242(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	_ = f
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if c == 8 {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(a, _consts[36]))
	f = Fn9987(m, e, 8413250, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
d:
	h = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn5438(m, l0, l1, b, h)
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
func Fn5564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, e, b, f, g, h, i, d int32
	c = Fn11258(m, l0, l1, l2)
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
	h = Fn11655(m, c)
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
func Fn6043(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		return
	}
c:
	return
b:
	g = *(*int32)(unsafe.Add(a, _consts[37]))
	h = Fn9987(m, g, 8587858, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	return
}
func Fn6245(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, b, c, h, i, d, j, k int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(g-16)))
	if b == 0 {
		goto d
	}
	Fn7599(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
e:
	return
c:
	Fn9528(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
d:
	c = *(*int32)(unsafe.Add(a, _consts[38]))
	if c != 0 {
		goto f
	}
b:
	d = 0
	Fn11878(m, d, 8491231, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
f:
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = *(*int32)(unsafe.Add(a, _consts[37]))
	if h == i {
		goto e
	}
	goto b
	goto b
}
func Fn6362(m *base.Module) {
	b := m.M
	var e, a, f, g, h, c, i, d, j, k, l int32
	_, _ = g, j
	e = m.G0
	a = e - 544
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, _consts[39]))
	*(*int32)(unsafe.Add(b, uint32(a))) = f * 60
	g = Fn9116(m, a+16, 513, 8952479, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = a + 16
	i = Fn28022(m, c)
	b = m.M
	d = 1
	j = Fn9100(m, c, i, d, d)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn6360(m)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 544
		return
	}
a:
	return
}
func Fn6408(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, g, e, h, i, f, j, k int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto b
	}
c:
	d = 0
	Fn11878(m, d, 8895068, d)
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
	j = Fn6406(m, l0, f, 0)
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
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[40]))))
	i = *(*int32)(unsafe.Add(a, uint32(b+h)))
	f = i
	goto f
}
func Fn6451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn6461(m, l0, a, l2, d, d)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	m.G0 = a + 16
	if e == 25638072 {
		f = 25638056
	} else {
		f = e
	}
	return f
}
func Fn6459(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e, f, g int32
	c = m.G0
	a = c - 32
	m.G0 = a
	Fn7601(m)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 8930257
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 8447185
	Fn7603(m, 2, a+16)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 8930257
	*(*int32)(unsafe.Add(b, uint32(a))) = 8447054
	Fn7603(m, 2, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn7604(m)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = a + 32
		return
	}
a:
	return
}
func Fn6638(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	g = Fn9565(m, f, 8389974, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != -1 {
		goto b
	}
c:
	m.G0 = b + 16
	return
a:
	return
b:
	c = 2
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = Fn6639(m, 0, i, j, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto d
	}
	d = c
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	goto c
d:
	d = 3
	goto e
}
func Fn6657(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, g, b, h, i, j, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		Fn9528(m)
		a = m.M
		e = m.ExcPending
		if e != 0 {
			return
		}
		return
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f-4)))
	b = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if h&64 == 0 {
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j&64 != 0 {
		c = 6
	} else {
		c = 262
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c
	return
}
func Fn6659(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h int32
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 12
	f = Fn9565(m, e, 8720096, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	if f != -1 {
		h = *(*int32)(unsafe.Add(b, uint32(a)+12))
		*(*uint16)(unsafe.Add(b, uint32(d-32))) = uint16(h)
	} else {
	}
	m.G0 = a + 16
	return
}
func Fn6705(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, y, z, b, o, p, A, B, q, C, r, d, c, D, s int32
	var E, g, h, F, t, u, G, i, j, H, v, w, f, I, x, e int32
	var J, K, L, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	n = l - 56
	y = Fn6640(m, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(y)))
	o = l - 36
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == -1 {
		goto e
	}
	q = p
f:
	C = *(*int32)(unsafe.Add(a, _consts[41]))
	r = 4
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = *(*int32)(unsafe.Add(a, uint32(C+q*12+r)))
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = D & r
	if s != 0 {
		goto g
	}
	if uint32(c) < uint32(d) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
a:
	return
c:
	return
e:
	Fn6651(m, b, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	q = B
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	goto a
d:
	if uint32(d) <= uint32(f) {
		goto i
	}
	if s != 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = I + f*24
	e = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if e != 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
l:
	k = 4
	goto b
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = c
	j = G + c*24 + 8
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if H != 0 {
		f = i
		goto d
	}
	v = 1
	w = i + v
	if d != w {
		i = w
		j = j + 24
		goto m
	}
	k = v
	goto b
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = c
	h = E + c<<4 + 8
o:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if F != 0 {
		f = g
		goto d
	}
	t = 1
	u = g + t
	if d != u {
		g = u
		h = h + 16
		goto o
	}
	k = t
	goto b
g:
	if uint32(c) < uint32(d) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto l
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if J&64 == 0 {
		K = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = K + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
}
func Fn6707(m *base.Module, l0 int32) {
	a := m.M
	var k, d, q, r, b, l, s, t, n, e, c, u, v, f, g, w int32
	var o, x, h, i, y, p, j, z, A int32
	_ = z
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = k - 56
	q = Fn6640(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(q)))
	l = *(*int32)(unsafe.Add(a, uint32(k-36)))
	if l == -1 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[41]))
	n = 4
	e = t + l*12 + n
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if u&n != 0 {
		goto f
	}
	if c != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
c:
	z = Fn6652(m, d, b)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return
	}
b:
	return
e:
	Fn6651(m, b, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	return
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	goto c
d:
	j = c
	goto a
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = 0
	i = x + 8
h:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if y != 0 {
		j = h
		goto a
	}
	p = h + 1
	if c != p {
		h = p
		i = i + 24
		goto h
	}
	goto d
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = 0
	g = v + 8
j:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if w != 0 {
		j = f
		goto a
	}
	o = f + 1
	if c != o {
		f = o
		g = g + 16
		goto j
	}
	goto d
f:
	if c != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto c
}
func Fn6714(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
c:
	return
b:
	c = 0
	Fn11878(m, c, 8895340, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	return
}
func Fn6794(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, b, c, h, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(g-4128)))
	if b == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if d == -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	return
a:
	Fn9528(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
d:
	return
b:
	c = 0
	Fn11878(m, c, 8895340, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
}
func Fn6875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h int32
	if l2 != 0 {
		goto b
	}
	b = Fn9470(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn11466(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 22875616
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	return b
b:
	d = 0
	Fn11878(m, d, 8871591, d)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
}
func Fn6876(m *base.Module, l0 int32, l1 int32) {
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
	Fn10039(m, e, l0, b, c, 1, l1, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	return
a:
	Fn6873(m, l0-16, l1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
b:
	return
}
func Fn6887(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, g, e, h, i, j, k, b, f int32
	_ = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	g = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if uint32(g) <= uint32(c) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d-12)))
	b = k + c<<4
b:
	if b != 0 {
		goto c
	}
	f = 25638056
d:
	return f
a:
	e = 0
	h = *(*int32)(unsafe.Add(a, _consts[43]))
	i = Fn9987(m, h, 8846101, e)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		b = e
		goto b
	}
	return 0
c:
	f = b
	goto d
}
func Fn6891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, e, b, f, g, h, i, j, d, k int32
	_ = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = Fn9857(m, c+16, e, l1, l2, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn11293(m, l3, b, l4)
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
	Fn9443(m, b)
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
func Fn6964(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn6965(m, b)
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
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
c:
	c = 0
	Fn11878(m, c, 8923822, c)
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
func Fn7060(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, f, S, o, k, T, p, g, l, U, q, V, W, r, h int32
	var s, X, d, e, t, Y, n, u, v, Z, w, aa, x, y, z, i int32
	var A, j, B, C, D, E, F, G, b, c, H, I, J, K, L, N int32
	var O, P int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = Fn9490(m, (Q-int32(uint32(R^-1)>>30)&1)<<4+168)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	o = 120
	base.MemoryFill(m, f, int32(0), o)
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = -1
	k = f + o
	Fn11602(m, k, l0)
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
func Fn7096(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h int32
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 1
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 12
	e = Fn9565(m, d, 8702610, a)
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
func Fn7112(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k int32
	_ = j
	c = *(*int32)(unsafe.Add(a, _consts[44]))
	if c != 0 {
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if e == 8 {
		goto d
	}
a:
	Fn11574(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	return
c:
	b = 0
	Fn11878(m, b, 8905601, b)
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
	j = Fn11319(m, l0+-64, i)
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
func Fn7120(m *base.Module, l0 int32) {
	a := m.M
	var c, b, e, d, f, g, h, i, j int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto c
	}
d:
	return
c:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	d = e - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g&-1008 != 0 {
		goto b
	}
	Fn11215(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	Fn11805(m, c+8)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn9443(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto d
e:
	Fn11600(m, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto b
	}
a:
	return
}
func Fn7325(m *base.Module, l0 int32) {
	a := m.M
	var B, g, C, h, D, i, b, j, E, k, F, l, G, n, c, o int32
	var H, p, I, q, J, r, d, s, K, t, L, u, N, v, e, w int32
	var O, x, P, y, Q, z, f, A int32
	B = *(*int32)(unsafe.Add(a, _consts[45]))
	g = Fn11258(m, B, 8465854, 17)
	a = m.M
	if g != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(g)))
		h = *(*int32)(unsafe.Add(a, uint32(C+20)))
		D = *(*int32)(unsafe.Add(a, _consts[46]))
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
	E = *(*int32)(unsafe.Add(a, _consts[45]))
	k = Fn11258(m, E, 8472443, 17)
	a = m.M
	if k != 0 {
		F = *(*int32)(unsafe.Add(a, uint32(k)))
		l = *(*int32)(unsafe.Add(a, uint32(F+20)))
		G = *(*int32)(unsafe.Add(a, _consts[46]))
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
	H = *(*int32)(unsafe.Add(a, _consts[45]))
	p = Fn11258(m, H, 8709572, 14)
	a = m.M
	if p != 0 {
		I = *(*int32)(unsafe.Add(a, uint32(p)))
		q = *(*int32)(unsafe.Add(a, uint32(I+20)))
		J = *(*int32)(unsafe.Add(a, _consts[46]))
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
	K = *(*int32)(unsafe.Add(a, _consts[45]))
	t = Fn11258(m, K, 8877469, 17)
	a = m.M
	if t != 0 {
		L = *(*int32)(unsafe.Add(a, uint32(t)))
		u = *(*int32)(unsafe.Add(a, uint32(L+20)))
		N = *(*int32)(unsafe.Add(a, _consts[46]))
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
	O = *(*int32)(unsafe.Add(a, _consts[45]))
	x = Fn11258(m, O, 8755849, 16)
	a = m.M
	if x != 0 {
		P = *(*int32)(unsafe.Add(a, uint32(x)))
		y = *(*int32)(unsafe.Add(a, uint32(P+20)))
		Q = *(*int32)(unsafe.Add(a, _consts[46]))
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
func Fn7357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	d = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if d != 0 {
		goto c
	}
d:
	f = Fn11816(m, l1+16, 25555008)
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
	Fn7358(m, 25554992, 0)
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
func Fn7413(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, b, f, g, h, i, j int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != 0 {
		goto b
	}
	Fn9213(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn9188(m, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn9216(m, b)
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
	Fn9528(m)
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
func Fn7442(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, c, g, h, d int32
	if l0 != 0 {
		goto a
	}
	c = 0
	Fn8929(m, c, 8192, 8847316, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[38]))
	if h != 0 {
		goto c
	}
	d = 92
d:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 2 <= uint32(b) {
		goto e
	}
	if b == 0 {
		goto f
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	return f
e:
	Fn9538(m, l1, 8602283, 0)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return -500
	}
b:
	return 0
f:
	return -1
c:
	d = -500
	goto d
}
func Fn7509(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, d, k, l, i, b, c, j, r, s, n, o, p, e, f, t int32
	var u, v, w, x, y, z, g, A, B, q int32
	h = l2
	d = 0
	k = 8923055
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
	r = Fn27873(m, c)
	a = m.M
	s = Fn27873(m, j)
	a = m.M
	if r == s {
		goto b
	}
	e = b
	f = c
a:
	t = Fn27873(m, f)
	a = m.M
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	v = Fn27873(m, u)
	a = m.M
	if t-v != 0 {
		goto f
	}
	if h != 0 {
		goto g
	}
	y = Fn9498(m, 1, 12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	g = y
h:
	*(*int64)(unsafe.Add(a, uint32(g))) = -4294967296
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(h)
	A = Fn9155(m, 22921800, g, h, 1, 3)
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
	w = Fn9519(m, 1, 12)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		g = w
		goto h
	}
c:
	return 0
}
func Fn7512(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, d, k, l, i, b, c, j, r, s, n, o, p, e, f, t int32
	var u, v, w, x, y, z, g, A, B, q int32
	h = l2
	d = 0
	k = 8721589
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
	r = Fn27873(m, c)
	a = m.M
	s = Fn27873(m, j)
	a = m.M
	if r == s {
		goto b
	}
	e = b
	f = c
a:
	t = Fn27873(m, f)
	a = m.M
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	v = Fn27873(m, u)
	a = m.M
	if t-v != 0 {
		goto f
	}
	if h != 0 {
		goto g
	}
	y = Fn9498(m, 1, 12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	g = y
h:
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	A = Fn9155(m, 22921820, g, h, 1, 3)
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
	w = Fn9519(m, 1, 12)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		g = w
		goto h
	}
c:
	return 0
}
func Fn7597(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, e, g, b, h, i, c int32
	d = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == d {
		c = d
	} else {
		e = Fn11258(m, f, 8829164, 27)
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
func Fn7629(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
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
func Fn7649(m *base.Module, l0 int32) int32 {
	a := m.M
	var P, Q, d, R, n, S, o, g, k, T, p, U, V, q, h, r int32
	var W, e, f, s, X, l, t, u, Y, v, Z, w, x, y, i, z int32
	var j, A, B, C, D, E, F, b, c, G, H, I, J, K, L, N int32
	var O int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn9490(m, (P-int32(uint32(Q^-1)>>30)&1)<<4+56)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	n = d + 8
	Fn11602(m, n, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = o
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == o {
		goto a
	}
	k = d + 40
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if T&2 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if p == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = *(*int32)(unsafe.Add(a, uint32(U+p)))
	q = V
d:
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	r = h + g<<4
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if W != 1 {
		goto e
	}
	y = g & 3
	if y != 0 {
		goto f
	}
	E = k
	F = h
g:
	if uint32((g-1)&268435455) < 3 {
		goto a
	}
	b = E
	c = F
h:
	ac = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	G = 24
	ae = *(*int64)(unsafe.Add(a, uint32(c+G)))
	*(*int64)(unsafe.Add(a, uint32(b+G))) = ae
	H = 16
	af = *(*int64)(unsafe.Add(a, uint32(c+H)))
	*(*int64)(unsafe.Add(a, uint32(b+H))) = af
	I = 40
	ag = *(*int64)(unsafe.Add(a, uint32(c+I)))
	*(*int64)(unsafe.Add(a, uint32(b+I))) = ag
	J = 32
	ah = *(*int64)(unsafe.Add(a, uint32(c+J)))
	*(*int64)(unsafe.Add(a, uint32(b+J))) = ah
	K = 48
	ai = *(*int64)(unsafe.Add(a, uint32(c+K)))
	*(*int64)(unsafe.Add(a, uint32(b+K))) = ai
	L = 56
	aj = *(*int64)(unsafe.Add(a, uint32(c+L)))
	*(*int64)(unsafe.Add(a, uint32(b+L))) = aj
	N = -64
	O = c - N
	if O != r {
		b = b - N
		c = O
		goto h
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 25491148
	return d + 8
b:
	return 0
c:
	q = l0 + 32
	goto d
e:
	e = k
	f = h
i:
	s = 4
	X = *(*int32)(unsafe.Add(a, uint32(f+s)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(f+t)))
	*(*int32)(unsafe.Add(a, uint32(e+t))) = u
	*(*int32)(unsafe.Add(a, uint32(e+s))) = X
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if u&65280 != 0 {
		goto j
	}
k:
	v = 12
	Z = *(*int32)(unsafe.Add(a, uint32(f+v)))
	*(*int32)(unsafe.Add(a, uint32(e+v))) = Z
	w = 16
	x = f + w
	if x != r {
		e = e + w
		f = x
		goto i
	}
	goto a
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Y + 1
	goto k
f:
	i = k
	z = y
	j = h
l:
	aa = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = ab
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
func Fn7653(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, d, S, k, T, o, g, l, U, p, V, W, q, h, r int32
	var X, e, f, s, Y, n, t, u, Z, v, aa, w, x, y, i, z int32
	var j, A, B, C, D, E, F, b, c, G, H, I, J, K, L, N int32
	var O, ab int32
	var P, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn9490(m, (Q-int32(uint32(R^-1)>>30)&1)<<4 - -64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	P = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(d))) = P
	k = d + 16
	Fn11602(m, k, l0)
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
	l = d + 48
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
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	return k
b:
	return 0
c:
	q = l0 + 32
	goto d
e:
	e = l
	f = h
i:
	s = 4
	Y = *(*int32)(unsafe.Add(a, uint32(f+s)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(f+t)))
	*(*int32)(unsafe.Add(a, uint32(e+t))) = u
	*(*int32)(unsafe.Add(a, uint32(e+s))) = Y
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if u&65280 != 0 {
		goto j
	}
k:
	v = 12
	aa = *(*int32)(unsafe.Add(a, uint32(f+v)))
	*(*int32)(unsafe.Add(a, uint32(e+v))) = aa
	w = 16
	x = f + w
	if x != r {
		e = e + w
		f = x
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
func Fn7747(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, c int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = Fn28022(m, l0)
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
	i = Fn11291(m, 25564048, g, b)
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
func Fn7957(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, g, b, h, i, j, k, d, l, n, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 1 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if i == 9 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
a:
	c = 1
	Fn9529(m, c, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	b = 0
	Fn9530(m, 1, b, b, b, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
c:
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	d = Fn11333(m, 25642860, k)
	a = m.M
	if d == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	e = n
e:
	if e == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
d:
	e = 0
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
}
func Fn7966(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, c, g, h, b, i, j, d int32
	e = 3
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch f - 4 {
	case 0, 1:
		d = e
		goto a
	case 2:
		goto c
	default:
	}
b:
	d = 2
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	if 57 < g {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = 0
	i = Fn11638(m, c+16, h, b, b, b, b, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	if i != 0 {
		d = e
		goto a
	}
	goto b
d:
	return
}
func Fn8001(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f int32
	c = m.G0
	a = c - 32
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 20
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 24
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 28
	e = Fn9565(m, d, 8711471, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	if e != -1 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	} else {
	}
	m.G0 = a + 32
	return
}
func Fn8160(m *base.Module, l0 int32) int32 {
	a := m.M
	var P, Q, f, R, k, S, o, g, l, T, p, U, V, q, h, r int32
	var W, d, e, s, X, n, t, u, Y, v, Z, w, x, y, i, z int32
	var j, A, B, C, D, E, F, b, c, G, H, I, J, K, L, N int32
	var O int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = Fn9490(m, (P-int32(uint32(Q^-1)>>30)&1)<<4+56)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	k = f + 8
	Fn11602(m, k, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = o
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == o {
		goto a
	}
	l = f + 40
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if T&2 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if p == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = *(*int32)(unsafe.Add(a, uint32(U+p)))
	q = V
d:
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	r = h + g<<4
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if W != 1 {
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
	ac = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	G = 24
	ae = *(*int64)(unsafe.Add(a, uint32(c+G)))
	*(*int64)(unsafe.Add(a, uint32(b+G))) = ae
	H = 16
	af = *(*int64)(unsafe.Add(a, uint32(c+H)))
	*(*int64)(unsafe.Add(a, uint32(b+H))) = af
	I = 40
	ag = *(*int64)(unsafe.Add(a, uint32(c+I)))
	*(*int64)(unsafe.Add(a, uint32(b+I))) = ag
	J = 32
	ah = *(*int64)(unsafe.Add(a, uint32(c+J)))
	*(*int64)(unsafe.Add(a, uint32(b+J))) = ah
	K = 48
	ai = *(*int64)(unsafe.Add(a, uint32(c+K)))
	*(*int64)(unsafe.Add(a, uint32(b+K))) = ai
	L = 56
	aj = *(*int64)(unsafe.Add(a, uint32(c+L)))
	*(*int64)(unsafe.Add(a, uint32(b+L))) = aj
	N = -64
	O = c - N
	if O != r {
		b = b - N
		c = O
		goto h
	}
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 23096704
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
	X = *(*int32)(unsafe.Add(a, uint32(e+s)))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(e+t)))
	*(*int32)(unsafe.Add(a, uint32(d+t))) = u
	*(*int32)(unsafe.Add(a, uint32(d+s))) = X
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if u&65280 != 0 {
		goto j
	}
k:
	v = 12
	Z = *(*int32)(unsafe.Add(a, uint32(e+v)))
	*(*int32)(unsafe.Add(a, uint32(d+v))) = Z
	w = 16
	x = e + w
	if x != r {
		d = d + w
		e = x
		goto i
	}
	goto a
j:
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Y + 1
	goto k
f:
	i = l
	z = y
	j = h
l:
	aa = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = ab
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
func Fn8161(m *base.Module, l0 int32) int32 {
	a := m.M
	var P, Q, f, R, k, S, o, g, l, T, p, U, V, q, h, r int32
	var W, d, e, s, X, n, t, u, Y, v, Z, w, x, y, i, z int32
	var j, A, B, C, D, E, F, b, c, G, H, I, J, K, L, N int32
	var O int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = Fn9490(m, (P-int32(uint32(Q^-1)>>30)&1)<<4+56)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	k = f + 8
	Fn11602(m, k, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = o
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == o {
		goto a
	}
	l = f + 40
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if T&2 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if p == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = *(*int32)(unsafe.Add(a, uint32(U+p)))
	q = V
d:
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	r = h + g<<4
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if W != 1 {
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
	ac = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	G = 24
	ae = *(*int64)(unsafe.Add(a, uint32(c+G)))
	*(*int64)(unsafe.Add(a, uint32(b+G))) = ae
	H = 16
	af = *(*int64)(unsafe.Add(a, uint32(c+H)))
	*(*int64)(unsafe.Add(a, uint32(b+H))) = af
	I = 40
	ag = *(*int64)(unsafe.Add(a, uint32(c+I)))
	*(*int64)(unsafe.Add(a, uint32(b+I))) = ag
	J = 32
	ah = *(*int64)(unsafe.Add(a, uint32(c+J)))
	*(*int64)(unsafe.Add(a, uint32(b+J))) = ah
	K = 48
	ai = *(*int64)(unsafe.Add(a, uint32(c+K)))
	*(*int64)(unsafe.Add(a, uint32(b+K))) = ai
	L = 56
	aj = *(*int64)(unsafe.Add(a, uint32(c+L)))
	*(*int64)(unsafe.Add(a, uint32(b+L))) = aj
	N = -64
	O = c - N
	if O != r {
		b = b - N
		c = O
		goto h
	}
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 23096788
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
	X = *(*int32)(unsafe.Add(a, uint32(e+s)))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(e+t)))
	*(*int32)(unsafe.Add(a, uint32(d+t))) = u
	*(*int32)(unsafe.Add(a, uint32(d+s))) = X
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if u&65280 != 0 {
		goto j
	}
k:
	v = 12
	Z = *(*int32)(unsafe.Add(a, uint32(e+v)))
	*(*int32)(unsafe.Add(a, uint32(d+v))) = Z
	w = 16
	x = e + w
	if x != r {
		d = d + w
		e = x
		goto i
	}
	goto a
j:
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Y + 1
	goto k
f:
	i = l
	z = y
	j = h
l:
	aa = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = ab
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
func Fn8163(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e, f, g int32
	c = m.G0
	a = c - 32
	m.G0 = a
	Fn7601(m)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 8777797
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 8447218
	Fn7603(m, 2, a+16)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 9189387
	*(*int32)(unsafe.Add(b, uint32(a))) = 8670482
	Fn7603(m, 2, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn7604(m)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = a + 32
		return
	}
a:
	return
}
func Fn8196(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, c, f, g, h int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[49]))
	c = Fn9987(m, e, l0, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(b))) = 23161624
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn9651(m, g, c, 8515749, 6, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn8202(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, i, c, d, e, f, g, j, k, l, n, h int32
	b = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if i == 6 {
		goto b
	}
	f = 9357320
	g = b
c:
	Fn3559(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn3583(m, l0, f, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto d
	}
	h = b
e:
	return h
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d != 0 {
		goto f
	}
	e = 9357320
g:
	f = e
	g = d
	goto c
f:
	e = c + 16
	goto g
a:
	return 0
d:
	Fn8197(m, l2, 8756059)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = -1
	goto e
}
func Fn8203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, i, c, d, e, f, g, j, k, l, n, h int32
	b = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if i == 6 {
		goto b
	}
	f = 9357320
	g = b
c:
	Fn3559(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn3584(m, l0, f, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto d
	}
	h = b
e:
	return h
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d != 0 {
		goto f
	}
	e = 9357320
g:
	f = e
	g = d
	goto c
f:
	e = c + 16
	goto g
a:
	return 0
d:
	Fn8197(m, l2, 8466634)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = -1
	goto e
}
func Fn8204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, i, c, d, e, f, g, j, k, l, n, h int32
	b = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if i == 6 {
		goto b
	}
	f = 9357320
	g = b
c:
	Fn3559(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn3578(m, l0, f, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto d
	}
	h = b
e:
	return h
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d != 0 {
		goto f
	}
	e = 9357320
g:
	f = e
	g = d
	goto c
f:
	e = c + 16
	goto g
a:
	return 0
d:
	Fn8197(m, l2, 8822900)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = -1
	goto e
}
func Fn8205(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, i, c, d, e, f, g, j, k, l, n, h int32
	b = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if i == 6 {
		goto b
	}
	f = 9357320
	g = b
c:
	Fn3559(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn3581(m, l0, f, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto d
	}
	h = b
e:
	return h
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d != 0 {
		goto f
	}
	e = 9357320
g:
	f = e
	g = d
	goto c
f:
	e = c + 16
	goto g
a:
	return 0
d:
	Fn8197(m, l2, 8439155)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = -1
	goto e
}
func Fn8206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, i, c, d, e, f, g, j, k, l, n, h int32
	b = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if i == 6 {
		goto b
	}
	f = 9357320
	g = b
c:
	Fn3559(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn3579(m, l0, f, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto d
	}
	h = b
e:
	return h
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d != 0 {
		goto f
	}
	e = 9357320
g:
	f = e
	g = d
	goto c
f:
	e = c + 16
	goto g
a:
	return 0
d:
	Fn8197(m, l2, 8823718)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = -1
	goto e
}
func Fn8207(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, i, c, d, e, f, g, j, k, l, n, h int32
	b = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if i == 6 {
		goto b
	}
	f = 9357320
	g = b
c:
	Fn3559(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn3580(m, l0, f, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto d
	}
	h = b
e:
	return h
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d != 0 {
		goto f
	}
	e = 9357320
g:
	f = e
	g = d
	goto c
f:
	e = c + 16
	goto g
a:
	return 0
d:
	Fn8197(m, l2, 8878296)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = -1
	goto e
}
func Fn8217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, i, c, d, e, f, g, j, k, l, n, h int32
	b = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if i == 6 {
		goto b
	}
	f = 9357320
	g = b
c:
	Fn3559(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn3582(m, l0, f, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto d
	}
	h = b
e:
	return h
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d != 0 {
		goto f
	}
	e = 9357320
g:
	f = e
	g = d
	goto c
f:
	e = c + 16
	goto g
a:
	return 0
d:
	Fn8197(m, l2, 8739308)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = -1
	goto e
}
func Fn8232(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8243(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, b, g, h, i, j, k int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if b == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h != i {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.T0[j].(func(*base.Module, int32, int32))(m, l1, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
a:
	return
b:
	return
}
func Fn8281(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, f, c, d, g, e int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	switch l1 - 1 {
	case 0:
		e = a
		goto a
	case 1:
		goto b
	default:
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	c = f*10 + a*100
	d = 2
c:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d+l0))))
	e = g + c
a:
	return e & 255
b:
	c = a * 10
	d = 1
	goto c
}
func Fn8370(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, d, e, f, g, c int32
	a = Fn11583(m, l0, l1, l2)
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
		c = 25634892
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
	return 25634800
}
func Fn8389(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn12796(m, b)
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
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
c:
	c = 0
	Fn11878(m, c, 8765360, c)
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
func Fn8455(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, c, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	Fn9443(m, l0)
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
	Fn9443(m, b)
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
func Fn8465(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, b, c, h, i, d, j, k int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto c
	}
	Fn11605(m, l0)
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
	h = Fn8462(m, c)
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
	Fn11862(m)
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
func Fn8479(m *base.Module, l0 int32) {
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
	Fn9443(m, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto d
e:
	f = Fn27593(m, c)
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
	Fn8929(m, d, 2, 8434201, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8680(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, c, d, e, f, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b == 0 {
		return 1
	}
	if l1 != 0 {
		d = 8994798
	} else {
		g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
		if g&64 != 0 {
			c = 8994798
		} else {
			c = 8990974
		}
		d = c
	}
	e = 0
	f = Fn9269(m, b, d, 8, e, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	return base.B2i32(f == 0)
}
func Fn8687(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b == 0 {
		goto b
	}
	if b == 8874476 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
b:
	Fn11759(m, l0+20)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn11759(m, l0+36)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn11320(m, l0+52)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn11320(m, l0+96)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		Fn28045(m, l0)
		a = m.M
		return 0
	}
a:
	return 0
}
func Fn8719(m *base.Module, l0 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[g].(func(*base.Module, int32))(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto f
	}
	goto c
d:
	e = Fn9235(m, b, 3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		goto e
	}
f:
	return
}
func Fn8720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c, e int32
	var f, g int64
	if l0 != 0 {
		b = l0 + 8
		d = Fn28022(m, b)
		a = m.M
		c = d + 1
		if c != 0 {
			base.MemoryCopy(m, l1, b, c)
		} else {
		}
		e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		return e
	}
	f = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(l1)+6)) = f
	g = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(l1))) = g
	return 2000
}
func Fn8741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e int32
	var f float64
	if uint32(l2-1) <= 6 {
		b = 0
		Fn8929(m, b, 2, 8485545, b)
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
func Fn8747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, e, b, f, i, j, k, l, n, d, c, o, g, p, q int32
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = -2
	if l2 == 0 {
		d = e
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(f) <= 250 {
		goto d
	}
	switch f - 251 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
	if uint32(l2) < 9 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 9
	n = *(*int32)(unsafe.Add(a, uint32(b)+1))
	d = n
a:
	c = d
b:
	if l2 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(c) <= uint32(l2+(h-o)) {
		goto c
	}
	g = 0
	Fn8929(m, g, 2, 8485545, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	c = i
	goto b
g:
	if uint32(l2) < 4 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 4
	k = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	c = k | l<<16
	goto b
f:
	if uint32(l2) < 3 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 3
	j = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	c = j
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	c = -1
	goto b
c:
	Fn8735(m, l0, l1, l2, l3, c)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
h:
	return
}
func Fn8754(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, c, o int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	b = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b, b, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 1 {
		goto c
	}
	c = 1
d:
	o = m.G0
	m.G0 = o + 32
	return c
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)+152))
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = base.B2i32(l == 1)
	goto d
}
func Fn8758(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, g, e, d, h, i, j, k, c, l int32
	b = 0
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < b {
		goto b
	}
	if l0 == 0 {
		c = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		c = b
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		c = b
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+856))
	i = *(*int32)(unsafe.Add(a, uint32(h)+136))
	j = m.T0[i].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	c = int32(uint32(j&8) >> 3)
a:
	l = m.G0
	m.G0 = l + 32
	return c
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn8761(m *base.Module, l0 int32, l1 int64) int32 {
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
func Fn8792(m *base.Module, l0 int32) {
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
	f = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[f].(func(*base.Module, int32))(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, _consts[50]))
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
func Fn8821(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, b, g, h, i, j, k, l, n int32
	_ = i
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.T0[e].(func(*base.Module, int32))(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto c
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn8578(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = m.G0
	m.G0 = n + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)+856))
	h = *(*int32)(unsafe.Add(a, uint32(g)+168))
	i = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto d
}
func Fn8830(m *base.Module, l0 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[i].(func(*base.Module, int32))(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto d
}
func Fn8836(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n int32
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
	n = m.G0
	m.G0 = n + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+124))
	m.T0[e].(func(*base.Module, int32))(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+68))
	m.T0[h].(func(*base.Module, int32, int32, int32))(m, l0, l1, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	k = *(*int32)(unsafe.Add(a, _consts[53]))
	m.T0[k].(func(*base.Module, int32, int32))(m, l0, j)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto d
	}
a:
	return
}
func Fn8904(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b, h, i int32
	c = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if c != 0 {
		goto b
	}
c:
	Fn11414(m, l1, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
b:
	Fn11325(m, 25635320, 6919)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn11320(m, 25635320)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[55]))
	Fn8834(m, f, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[55])) = b
	Fn11320(m, 25635368)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto c
	}
a:
	return 0
}
func Fn9001(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9077(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, b, h int32
	_ = f
	c = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if c == 0 {
		goto a
	}
b:
	f = Fn11293(m, 25638224, l0, 25635752)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[57]))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
	return 0
a:
	d = Fn11261(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		*(*int32)(unsafe.Add(a, _consts[56])) = 775
		*(*int32)(unsafe.Add(a, _consts[57])) = d
		goto b
	}
c:
	return 0
}
func Fn9084(m *base.Module, l0 int32, l1 int32) int32 {
	var e, a, f, b, c, d int32
	e = Fn28022(m, l1)
	a = Fn28010(m, l1, 92, e+1)
	f = Fn28022(m, l1)
	b = Fn28010(m, l1, 47, f+1)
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
func Fn9094(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e, f, g, h, d, i, j int32
	b = *(*int32)(unsafe.Add(a, _consts[58]))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[59]))
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.T0[e].(func(*base.Module, int32, int32))(m, c, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn9443(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	d = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = d
	i = *(*int32)(unsafe.Add(a, _consts[60]))
	if i == d {
		goto a
	}
	Fn9518(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn9134(m *base.Module, l0 int32, l1 int32) {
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
func Fn9140(m *base.Module, l0 int32) int32 {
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
func Fn9158(m *base.Module, l0 int32, l1 int32) {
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
func Fn9163(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9165(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, s, d, g, t, h, u, i, j, v, k, e, l, w int32
	var x, n, y, z, o, p, A, q, B, r, C, D, E int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c != 0 {
		goto d
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if j != 0 {
		goto f
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p != 0 {
		goto h
	}
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q != 0 {
		goto j
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto b
	}
	Fn9443(m, r)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn9443(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return 0
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f != 0 {
		goto k
	}
	i = c
l:
	Fn28045(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto e
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = c + s<<2
	g = f
m:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn28045(m, t)
	a = m.M
	h = g - 1
	if h != 0 {
		d = d + 4
		g = h
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = u
	goto l
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if v != 0 {
		goto n
	}
	o = j
o:
	Fn28045(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto g
n:
	k = 0
	e = k
	l = k
p:
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w+e)))
	Fn28045(m, x)
	a = m.M
	n = l + 1
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(n) < uint32(y) {
		e = e + 4
		l = n
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o = z
	goto o
h:
	Fn9443(m, p)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto i
	}
a:
	return 0
j:
	Fn9443(m, q)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9170(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, f, e, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d&64 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	e = f - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	if d&128 != 0 {
		goto c
	}
	Fn9443(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	Fn9443(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	return 0
c:
	Fn28045(m, b)
	a = m.M
	goto a
b:
	return 0
}
func Fn9183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = Fn9243(m, d, l1, l2, l3)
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
	Fn11328(m, g, h, 1894)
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
func Fn9201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, f, b, g, c, h, u, v, i, n, o, p, d, e, w int32
	var x, y, q, r, s, z, A, j, B, C, D, E, t int32
	if l2&4 == 0 {
		goto c
	}
	j = l1
d:
	if l2&1 != 0 {
		goto e
	}
	D = Fn12073(m, j, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	t = D
f:
	return t
c:
	k = 9215624
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if l != 0 {
		goto g
	}
	p = k
h:
	d = p
	e = 0
b:
	w = Fn27873(m, e)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	y = Fn27873(m, x)
	a = m.M
	if w-y != 0 {
		goto i
	}
	q = 7
j:
	r = l1 + q
	s = 1
	z = Fn8909(m, r, int32(uint32(l2^-1)>>(uint(s)%32))&s)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		t = -1
		goto f
	}
	j = r
	goto d
g:
	f = l1 + 1
	b = k
	g = 6
	c = l
k:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if h == 0 {
		d = b
		e = c
		goto b
	}
	if g == 0 {
		d = b
		e = c
		goto b
	}
	if c != h {
		goto l
	}
m:
	i = 1
	n = b + i
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if o != 0 {
		f = f + i
		b = n
		g = g - i
		c = o
		goto k
	}
	p = n
	goto h
l:
	u = Fn27873(m, c)
	a = m.M
	v = Fn27873(m, h)
	a = m.M
	if u != v {
		d = b
		e = c
		goto b
	}
	goto m
i:
	q = 0
	goto j
a:
	return 0
e:
	B = Fn12074(m, j, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return B
}
func Fn9220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	d = m.G0
	b = d - 16
	m.G0 = b
	if l2&8 != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l7
	e = Fn11853(m, 0, l6, l7)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	if l0 != 0 {
		goto d
	}
	c = 9002701
e:
	Fn9218(m, c, l1, 0, l3, l4, l5, e)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto b
	}
c:
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c = h
	goto e
}
func Fn9254(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9263(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, f, g, d, h, i, j, k, e, l, n int32
	b = *(*int32)(unsafe.Add(a, _consts[61]))
	if b != 0 {
		goto b
	}
	c = Fn9467(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = c
	g = *(*int32)(unsafe.Add(a, _consts[62]))
	d = 0
	Fn11260(m, c, g, d, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn11328(m, i, 25636976, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[61]))
	e = k
c:
	l = Fn11316(m, e, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return l
b:
	e = b
	goto c
a:
	return 0
}
func Fn9313(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn12030(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
a:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if e&1 != 0 {
		goto d
	}
	Fn9443(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto e
	}
	goto c
d:
	Fn28045(m, b)
	a = m.M
	return 0
e:
	return 0
}
func Fn9352(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn11668(m, l1)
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
func Fn9361(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, c, g, d int32
	e = *(*int32)(unsafe.Add(a, _consts[63]))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = 2
	*(*int32)(unsafe.Add(a, uint32(f+b<<(uint(c)%32)))) = l0
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = g + b*92
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+e<<(uint(c)%32)+132))) = d
	return
}
func Fn9448(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = 1
	*(*uint8)(unsafe.Add(a, _consts[64])) = uint8(d)
	e = *(*int32)(unsafe.Add(a, _consts[60]))
	if e == 0 {
		goto a
	}
b:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+164)))
	m.G0 = b + 16
	return 0 - h
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn9447(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto b
	}
	return 0
}
func Fn9513(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, h, p, q, r, i, s, j, t, k, l, e, u, v int32
	var n, g, f, w, x, o, y, z int32
	if l0 != 0 {
		goto d
	}
e:
	return
d:
	b = *(*int32)(unsafe.Add(a, _consts[65]))
	c = *(*int32)(unsafe.Add(a, uint32(b)+228))
	d = int32(uint32(l0) >> 3)
	h = 0
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p&4 != 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, uint32(j+(t|d)<<2)))
	if k == -1 {
		g = h
		goto a
	}
	l = k
g:
	e = l + j
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if u != d {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if v != 0 {
		goto b
	}
	f = e
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	o = w - x
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	y = *(*int32)(unsafe.Add(a, uint32(b)+228))
	Fn11315(m, y, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	Fn28045(m, l0)
	a = m.M
	goto e
a:
	f = g
	goto c
f:
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(d) < uint32(q) {
		goto i
	}
j:
	f = 0
	goto c
i:
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = r + d<<4
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if s != 0 {
		g = i
		goto a
	}
	goto j
k:
	g = h
	goto a
b:
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if n != -1 {
		l = n
		goto g
	}
	goto k
h:
	return
}
func Fn9522(m *base.Module) {
	a := m.M
	var E, b, c, e, f, n, o, F, G, H, p, I, q, r, s, t int32
	var g, u, J, v, d, K, h, i, j, w, x, L, N, O, y, P int32
	var k, z, A, B, C, Q, l, D, R int32
	E = m.G0
	b = E - 16
	m.G0 = b
	c = b + 12
	e = *(*int32)(unsafe.Add(a, _consts[66]))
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
	i = *(*int32)(unsafe.Add(a, _consts[66]))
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
	Fn11881(m, 9253675, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto o
	}
	m.G0 = b + 16
	return
d:
	v = 9357320
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	d = v
	goto a
e:
	if c != 0 {
		goto d
	}
	d = 9357320
	goto a
p:
	if c != 0 {
		goto d
	}
	d = 9357320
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
	G = *(*int32)(unsafe.Add(a, _consts[67]))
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
	u = 9357320
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	goto i
s:
	u = 9159636
	goto t
j:
	d = 9357320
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
	B = 8676233
v:
	D = B
	goto n
k:
	N = *(*int32)(unsafe.Add(a, _consts[67]))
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
func Fn9536(m *base.Module) {
	a := m.M
	var E, b, c, e, f, n, o, F, G, H, p, I, q, r, s, t int32
	var g, u, J, v, d, K, h, i, j, w, x, L, N, O, y, P int32
	var k, z, A, B, C, Q, l, D, R int32
	E = m.G0
	b = E - 16
	m.G0 = b
	c = b + 12
	e = *(*int32)(unsafe.Add(a, _consts[66]))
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
	i = *(*int32)(unsafe.Add(a, _consts[66]))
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
	Fn11881(m, 8504106, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto o
	}
	m.G0 = b + 16
	return
d:
	v = 9357320
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	d = v
	goto a
e:
	if c != 0 {
		goto d
	}
	d = 9357320
	goto a
p:
	if c != 0 {
		goto d
	}
	d = 9357320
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
	G = *(*int32)(unsafe.Add(a, _consts[67]))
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
	u = 9357320
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	goto i
s:
	u = 9159636
	goto t
j:
	d = 9357320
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
	B = 8676233
v:
	D = B
	goto n
k:
	N = *(*int32)(unsafe.Add(a, _consts[67]))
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
func Fn9537(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, c, f, j, d, k, g, l, n, o, p, e, h, q, r int32
	i = m.G0
	b = i - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[66]))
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
				n = *(*int32)(unsafe.Add(a, _consts[67]))
				o = *(*int32)(unsafe.Add(a, uint32(g)+16))
				p = *(*int32)(unsafe.Add(a, uint32(n+o<<2)))
				e = p
			}
		}
		h = e
	} else {
		h = f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	q = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn9539(m, q, h, l0, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn9538(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, c, f, j, d, k, g, l, n, o, p, e, h, q, r int32
	i = m.G0
	b = i - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[66]))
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
				n = *(*int32)(unsafe.Add(a, _consts[67]))
				o = *(*int32)(unsafe.Add(a, uint32(g)+16))
				p = *(*int32)(unsafe.Add(a, uint32(n+o<<2)))
				e = p
			}
		}
		h = e
	} else {
		h = f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	q = *(*int32)(unsafe.Add(a, _consts[69]))
	Fn9539(m, q, h, l0, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn9541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, c, f, j, d, k, g, l, n, o, p, e, h, q int32
	i = m.G0
	b = i - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[66]))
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
				n = *(*int32)(unsafe.Add(a, _consts[67]))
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
	Fn9539(m, l0, h, l1, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn9556(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var d, e, f, b, c, g, h int32
	var i float64
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if d == 4 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[66]))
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
	i = Fn9555(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return i
	}
	return float64(0)
}
func Fn9638(m *base.Module, l0 int32) {
	a := m.M
	var c, g, b, h, e, f, i, d, j, k int32
	_ = j
	c = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[66]))
	e = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if e == c {
		d = c
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(e)+12))
		if f == 0 {
			d = c
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(f)+4))
			d = int32(uint32(i) >> 31)
		}
	}
	j = Fn9636(m, l0, b, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn9650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j int32
	_, _ = d, h
	b = m.G0
	m.G0 = b - 32
	c = m.G0
	if c < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		d = 25638380
		e = *(*int32)(unsafe.Add(a, _consts[70]))
		*(*int32)(unsafe.Add(a, _consts[70])) = l0
		f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		g = *(*int32)(unsafe.Add(a, uint32(f)+24))
		h = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2, l3, 0)
		a = m.M
		i = m.ExcPending
		if i != 0 {
			return
		}
		*(*int32)(unsafe.Add(a, _consts[70])) = e
		j = m.G0
		m.G0 = j + 32
		return
	}
}
func Fn9773(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h, i int32
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 8
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 12
	e = Fn9565(m, d, 9031681, a)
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
	g = *(*int32)(unsafe.Add(b, uint32(a)+12))
	h = *(*int32)(unsafe.Add(b, uint32(a)+8))
	Fn9774(m, l1, g, h)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9808(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, a, e, f, g, h, i, j, c int32
	d = m.G0
	a = d - 16
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 12
	f = Fn9565(m, e, 9053415, a)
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
	i = Fn11259(m, 25637252, h)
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
func Fn9832(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, i, j int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn9814(m, b, l0+48, d, e, f, int32(uint32(g&8388608)>>23), h&805306368)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	m.G0 = b + 16
	return j
}
func Fn9836(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn11805(m, c)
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
func Fn9848(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d, e int32
	_ = d
	if l1&64 != 0 {
		a = 8513440
		goto a
	}
	if l1&32 != 0 {
		a = 8513495
		goto a
	}
	if l0&l1&65536 == 0 {
		goto b
	}
	a = 8896992
a:
	c = *(*int32)(unsafe.Add(b, _consts[71]))
	d = Fn9987(m, c, a, 0)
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
func Fn9954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var d, a, c, e, f, g, h, i int32
	d = m.G0
	a = d - 32
	m.G0 = a
	if l2 != 0 {
		goto b
	}
	c = 2
c:
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l3&255 | l4<<8
	e = *(*int32)(unsafe.Add(b, _consts[48]))
	f = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l3&1)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = f
	h = Fn9952(m, a)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.G0 = a + 32
	return h
b:
	c = 3
	goto c
a:
	return 0
}
func Fn9956(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) {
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
	h = Fn9952(m, a)
	b = m.M
	i = m.ExcPending
	if i == 0 {
		m.G0 = a + 32
		return
	}
a:
	return
}
func Fn9962(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, A, B, i, j, C, t, k, u, f, g, D, v, E, F int32
	var w, l, x, n, h, G, b, H, y, I, z, o, d, J, K, L int32
	var N, O, P, Q, R, e, S, T, U, V, W, c, p, q int32
	_ = A
	r = *(*int32)(unsafe.Add(a, _consts[72]))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s == 0 {
		goto i
	}
	i = s
j:
	j = *(*int32)(unsafe.Add(a, uint32(r)+16))
	C = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = *(*int32)(unsafe.Add(a, uint32(j+(C|i)<<2)))
	if t == -1 {
		goto k
	}
	k = t + j
	u = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if u == l0 {
		n = k
		goto c
	}
	f = k
	g = u
l:
	D = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if D != i {
		goto b
	}
	if g == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v != E {
		goto b
	}
	F = Fn28009(m, g+16, l0+16, v)
	a = m.M
	if F == 0 {
		n = f
		goto c
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if w == -1 {
		goto m
	}
	l = w + j
	x = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if x != l0 {
		f = l
		g = x
		goto l
	}
	n = l
c:
	h = n
d:
	if h != 0 {
		goto n
	}
	b = l0 + 16
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = Fn9961(m, b, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto o
	}
	if y != 0 {
		q = y
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z&-2 != 4 {
		q = 0
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if z == 4 {
		goto p
	}
	e = 0
	if o|32 != 102 {
		c = e
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if S|32 != 97 {
		c = e
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if T|32 != 108 {
		c = e
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if U|32 != 115 {
		c = e
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if V|32 != 101 {
		c = e
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[73]))
	c = W
a:
	p = c
f:
	q = p
e:
	return q
i:
	A = Fn11774(m, l0)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = B
	goto j
k:
	h = 0
	goto d
m:
	h = 0
	goto d
n:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	return G
o:
	return 0
p:
	d = 0
	switch o - 78 {
	case 0, 32:
		goto q
	default:
		c = d
		goto a
	case 6, 38:
	}
g:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if O|32 != 114 {
		c = d
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if P|32 != 117 {
		c = d
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Q|32 != 101 {
		c = d
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[74]))
	p = R
	goto f
q:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if J|32 != 117 {
		goto h
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if K|32 != 108 {
		goto h
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if L|32 == 108 {
		N = *(*int32)(unsafe.Add(a, _consts[75]))
		p = N
		goto f
	}
h:
	if o != 84 {
		c = d
		goto a
	}
	goto g
	goto g
}
func Fn9990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, f, b, g, h int32
	var i int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if d != 0 {
		goto b
	}
	b = l0 + l1<<4
	Fn11806(m, b+32)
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
	Fn9650(m, c, l0, l2, l3)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn11805(m, l3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
}
func Fn10033(m *base.Module) int32 {
	a := m.M
	var f, b, c, d, h, g, e int32
	f = *(*int32)(unsafe.Add(a, _consts[66]))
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
func Fn10069(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e, f, g, h, i, j int32
	_ = g
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(b, uint32(d)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = Fn9858(m, f, a+12, a+8, 0)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	i = *(*int32)(unsafe.Add(b, uint32(a)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = i
	Fn11878(m, 0, 8563047, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 16
		return
	}
a:
	return
}
func Fn10105(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, c, h, i int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[38]))
	if e == 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = *(*int32)(unsafe.Add(a, uint32(f)+80))
	c = 2
	h = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(l0)>>(uint(c)%32))&1073741820-12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Fn11872(m, c, 9033898, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto b
	}
	return
}
func Fn10133(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11874(m, 1, 9225269, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10147(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn11664(m, l0+h, e, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	return k + 28
a:
	Fn10105(m, b, l0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		d = 25638056
		goto b
	}
c:
	return 0
}
func Fn10151(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn11664(m, l0+g, d, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	return k + 28
a:
	Fn10105(m, b, l0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		d = 25638056
		goto b
	}
c:
	return 0
}
func Fn10192(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn11662(m, l0+h, e, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	return k + 28
a:
	Fn10105(m, b, l0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		d = 25638056
		goto b
	}
c:
	return 0
}
func Fn10196(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn11662(m, l0+g, d, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	return k + 28
a:
	Fn10105(m, b, l0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		d = 25638056
		goto b
	}
c:
	return 0
}
func Fn10208(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn11667(m, l0+g, d, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	return k + 28
a:
	Fn10105(m, b, l0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		d = 25638056
		goto b
	}
c:
	return 0
}
func Fn10410(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10394(m, l0+d, c, b, l1, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	return h + 56
}
func Fn10437(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, c, g, h, i, d int32
	_ = e
	e = 25493620
	f = *(*int32)(unsafe.Add(a, _consts[76]))
	b = f - 1
	*(*int32)(unsafe.Add(a, _consts[76])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b == 0 {
		goto a
	}
b:
	g = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if g == 1 {
		goto c
	}
	d = c
d:
	return d
a:
	*(*int32)(unsafe.Add(a, _consts[76])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto b
c:
	h = Fn10127(m, l0, c)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		d = h
		goto d
	}
	return 0
}
func Fn10516(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11804(m, i)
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
func Fn10517(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = Fn11264(m, int32(uint32(e)>>2))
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
	i = Fn10518(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return i
	}
a:
	return 0
c:
	Fn11272(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10519(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = Fn11264(m, int32(uint32(e)>>2))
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
	i = Fn10520(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return i
	}
a:
	return 0
c:
	Fn11272(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10522(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = Fn11264(m, int32(uint32(e)>>2))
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
	i = Fn10523(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return i
	}
a:
	return 0
c:
	Fn11272(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10524(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = Fn11264(m, int32(uint32(e)>>2))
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
	i = Fn10525(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return i
	}
a:
	return 0
c:
	Fn11272(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10526(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = Fn11264(m, int32(uint32(e)>>2))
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
	i = Fn10527(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return i
	}
a:
	return 0
c:
	Fn11272(m, b)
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
	b = Fn11264(m, int32(uint32(e)>>2))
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
	Fn11272(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10531(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = Fn11264(m, int32(uint32(e)>>2))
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
	i = Fn10532(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return i
	}
a:
	return 0
c:
	Fn11272(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10533(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = Fn11264(m, int32(uint32(e)>>2))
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
	i = Fn10534(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return i
	}
a:
	return 0
c:
	Fn11272(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10535(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = Fn11264(m, int32(uint32(e)>>2))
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
	i = Fn10536(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return i
	}
a:
	return 0
c:
	Fn11272(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10537(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = Fn11264(m, int32(uint32(e)>>2))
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
	i = Fn10538(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return i
	}
a:
	return 0
c:
	Fn11272(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10540(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = Fn11264(m, int32(uint32(e)>>2))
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
	i = Fn10541(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return i
	}
a:
	return 0
c:
	Fn11272(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10542(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = Fn11264(m, int32(uint32(e)>>2))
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
	i = Fn10543(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return i
	}
a:
	return 0
c:
	Fn11272(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10544(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = Fn11264(m, int32(uint32(e)>>2))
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
	i = Fn10545(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return i
	}
a:
	return 0
c:
	Fn11272(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10546(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = Fn11264(m, int32(uint32(e)>>2))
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
	i = Fn10547(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return i
	}
a:
	return 0
c:
	Fn11272(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10569(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = l1
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		f = *(*int32)(unsafe.Add(a, uint32(e)))
		g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		i = *(*int32)(unsafe.Add(a, uint32(b)+20))
		j = *(*int32)(unsafe.Add(a, uint32(i)+44))
		m.T0[j].(func(*base.Module, int32, int32, int32))(m, b, f, g+h)
		a = m.M
		k = m.ExcPending
		if k != 0 {
			return 0
		}
		l = *(*int32)(unsafe.Add(a, uint32(l0)))
		n = m.G0
		m.G0 = n + 32
		return l + 28
	}
}
func Fn10599(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10105(m, b, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 25638056
c:
	Fn9523(m, e, d)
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
func Fn10665(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, d, i, j, k int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+e)+8)) = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + f
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if g == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	d = h - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	return k + 28
b:
	return 0
}
func Fn10758(m *base.Module, l0 int32, l1 int32) int32 {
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
		i = 8710982
	}
s:
	a = i
a:
	*(*int32)(unsafe.Add(b, uint32(c))) = a
	Fn11880(m, 8679860, c)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto t
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.G0 = c + 16
	return r
q:
	i = 8705109
	goto s
e:
	a = 8780740
	goto a
d:
	a = 8800673
	goto a
l:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	a = 8493992
	goto a
p:
	a = 8896023
	goto a
o:
	a = 8891287
	goto a
i:
	a = 8414685
	goto a
n:
	a = 8839066
	goto a
m:
	a = 8839331
	goto a
k:
	a = 8869551
	goto a
h:
	a = 8758555
	goto a
g:
	a = 8494133
	goto a
f:
	a = 8459864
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
func Fn10924(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn9486(m, c)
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
func Fn10971(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn11684(m, l0+h, e, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	return k + 28
a:
	Fn10105(m, b, l0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		d = 25638056
		goto b
	}
c:
	return 0
}
func Fn10975(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn11684(m, l0+g, d, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	return k + 28
a:
	Fn10105(m, b, l0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		d = 25638056
		goto b
	}
c:
	return 0
}
func Fn11021(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, c, j, k, l, n, o, d, e, p, f, g, q, r, s, h int32
	var a, t int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if j == 0 {
		goto c
	}
d:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if l == 0 {
		goto e
	}
f:
	o = *(*int32)(unsafe.Add(b, _consts[38]))
	if o == 0 {
		goto g
	}
h:
	m.G0 = c + 16
	return
c:
	Fn10099(m, l2)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		goto d
	}
b:
	return
e:
	Fn10101(m, l2)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto f
g:
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if d == 10 {
		goto i
	}
	f = l0
	g = d
j:
	switch g&255 - 2 {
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
		h = 8710982
	}
z:
	a = h
a:
	*(*int32)(unsafe.Add(b, uint32(c))) = a
	Fn11880(m, 8678433, c)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto h
x:
	h = 8705109
	goto z
l:
	a = 8780740
	goto a
k:
	a = 8800673
	goto a
s:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	a = 8493992
	goto a
w:
	a = 8896023
	goto a
v:
	a = 8891287
	goto a
p:
	a = 8414685
	goto a
u:
	a = 8839066
	goto a
t:
	a = 8839331
	goto a
r:
	a = 8869551
	goto a
o:
	a = 8758555
	goto a
n:
	a = 8494133
	goto a
m:
	a = 8459864
	goto a
q:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	r = *(*int32)(unsafe.Add(b, uint32(q)+16))
	s = *(*int32)(unsafe.Add(b, uint32(r)+4))
	a = s + 16
	goto a
i:
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	f = e + 8
	g = p
	goto j
}
func Fn11225(m *base.Module, l0 int32) {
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
	c = Fn9491(m, b, g)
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
func Fn11233(m *base.Module, l0 int32) int32 {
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
func Fn11256(m *base.Module, l0 int32) {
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
	Fn11235(m, b)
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
	k = Fn9987(m, c, 8641979, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn11261(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = Fn9467(m)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = 1104
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = -2147483648
	*(*int64)(unsafe.Add(b, uint32(a)+20)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 23161624
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = -8589934584
	*(*int64)(unsafe.Add(b, uint32(a))) = 30064771073
	*(*int64)(unsafe.Add(b, uint32(a)+28)) = 8
	return a
}
func Fn11262(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = Fn9502(m, 44)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+40)) = 1104
		*(*int32)(unsafe.Add(b, uint32(a)+36)) = -2147483648
		*(*int64)(unsafe.Add(b, uint32(a)+20)) = 0
		*(*int32)(unsafe.Add(b, uint32(a)+16)) = 23161624
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = -8589934584
		*(*int64)(unsafe.Add(b, uint32(a))) = 30064771073
		*(*int64)(unsafe.Add(b, uint32(a)+28)) = 8
	} else {
	}
	return a
}
func Fn11263(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = Fn9467(m)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = 1104
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = -2147483648
	*(*int64)(unsafe.Add(b, uint32(a)+20)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 23161624
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = -8589934584
	*(*int64)(unsafe.Add(b, uint32(a))) = 30064771073
	*(*int64)(unsafe.Add(b, uint32(a)+28)) = 1
	return a
}
func Fn11279(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, d, x, e, p, y, z, I, J, K, L, q, r, A, b, k int32
	var N, O, P, f, Q, R, S, l, B, g, T, U, h, C, i, s int32
	var D, E, V, W, X, Y, t, u, F, c, n, Z, aa, ab, j, ac int32
	var ad, ae, o, G, v, af, H int32
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w&32 != 0 {
		goto i
	}
	U = 25638224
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
	h = *(*int32)(unsafe.Add(a, _consts[78]))
	C = *(*int32)(unsafe.Add(a, _consts[79]))
	if C == 0 {
		v = h
		goto e
	}
	i = *(*int32)(unsafe.Add(a, _consts[80]))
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
func Fn11334(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, e, b, h, i, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c+(g|l1)<<2)))
	if d != -1 {
		goto b
	}
a:
	return 0
b:
	e = d
c:
	b = e + c
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if h != l1 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if i == 0 {
		return b
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != -1 {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn11345(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int64
	var f, g int32
	b = *(*int64)(unsafe.Add(a, uint32(l0)))
	c = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	d = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l1))) = b
	return
}
func Fn11382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	B = Fn28009(m, d+16, l3+16, s)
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
	w = Fn11774(m, l3)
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
func Fn11503(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, h, e, f, i, j, g, k, l, d int32
	c = l0
c:
	b = Fn11500(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 1073741823 < uint32(j) {
		c = b
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g != 0 {
		d = g
		goto b
	}
	k = Fn11542(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = k
b:
	return d
a:
	return 0
d:
	e = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if e != 0 {
		d = e
		goto b
	}
	f = Fn11261(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	return f
}
func Fn11514(m *base.Module, l0 int32) {
	a := m.M
	var o, p, d, b, q, g, r, s, t, h, u, i, v, j, k, c int32
	var w, x, l, e, f, y, n, z, A int32
	_ = q
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b < 0 {
		goto b
	}
	q = 25642860
	g = 0
	r = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if r&4 != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, _consts[82]))
	v = *(*int32)(unsafe.Add(a, _consts[83]))
	j = *(*int32)(unsafe.Add(a, uint32(i+(v|b)<<2)))
	if j == -1 {
		e = g
		goto a
	}
	k = j
g:
	c = k + i
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if w != b {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if x != 0 {
		goto c
	}
	f = c
d:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	n = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if n == 0 {
		goto b
	}
	m.T0[n].(func(*base.Module, int32))(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
b:
	Fn28045(m, d)
	a = m.M
	A = m.G0
	m.G0 = A + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	f = e
	goto d
f:
	s = *(*int32)(unsafe.Add(a, _consts[84]))
	if uint32(b) < uint32(s) {
		goto i
	}
j:
	f = 0
	goto d
i:
	t = *(*int32)(unsafe.Add(a, _consts[82]))
	h = t + b<<4
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if u != 0 {
		e = h
		goto a
	}
	goto j
k:
	e = g
	goto a
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l != -1 {
		k = l
		goto g
	}
	goto k
h:
	return
}
func Fn11560(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn10039(m, h, l0, d, l2, 1, b, e, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn11632(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	return
}
func Fn11659(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, d, q, e, f, r, g, h, s, t, u, i, b, j, k, v int32
	var l, n, w, x, y, o, c, z int32
	p = m.G0
	d = p - 16
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, _consts[38]))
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
		i = 8710982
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
		o = 8710982
	}
J:
	c = o
b:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn11880(m, 8564362, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto K
	}
	goto d
g:
	i = 8705109
	goto t
n:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	b = 8493992
	goto a
r:
	b = 8896023
	goto a
q:
	b = 8891287
	goto a
k:
	b = 8414685
	goto a
p:
	b = 8839066
	goto a
o:
	b = 8839331
	goto a
m:
	b = 8869551
	goto a
j:
	b = 8758555
	goto a
i:
	b = 8494133
	goto a
h:
	b = 8459864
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
	o = 8705109
	goto J
D:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	c = 8493992
	goto b
H:
	c = 8896023
	goto b
G:
	c = 8891287
	goto b
A:
	c = 8414685
	goto b
F:
	c = 8839066
	goto b
E:
	c = 8839331
	goto b
C:
	c = 8869551
	goto b
z:
	c = 8758555
	goto b
y:
	c = 8494133
	goto b
x:
	c = 8459864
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
func Fn11683(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, i, d, e int32
	var j, k, b, l, n, c float64
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if f == 5 {
		goto b
	}
	k = Fn11654(m, l0)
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
	n = Fn11654(m, l1)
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
func Fn11699(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, f, a, b, e, g int32
	d = *(*int32)(unsafe.Add(c, uint32(l0)+272))
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0)+288))
	a = f
	b = d - 1
b:
	e = *(*int32)(unsafe.Add(c, uint32(a)))
	g = base.B2i32(e == l1)
	if e == l1 {
		goto c
	}
	if b != 0 {
		a = a + 4
		b = b - 1
		goto b
	}
c:
	return g
a:
	return 0
}
func Fn11708(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, c, d, h, i, e, f, j int32
	b = Fn9490(m, l1+1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if l1 != 0 {
		c = l0
		d = b
		for {
			h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
			i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[8]))))
			*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(i)
			e = 1
			f = c + e
			if uint32(f) < uint32(l0+l1) {
				c = f
				d = d + e
				continue
			}
			break
			break
		}
	} else {
	}
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+b))) = uint8(j)
	return b
}
func Fn11734(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, i, r, j, s, t, u, b, v, c, d, k, w, x int32
	var y, e, z, l, f, g, A, n, h int32
	Fn11805(m, l0+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn11805(m, l0+80)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	if q == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	j = r - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Fn11804(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	Fn11805(m, l0+128)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	v = *(*int32)(unsafe.Add(a, _consts[41]))
	c = v + b*12
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 4294967293 < uint32(d-1) {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if k == 255 {
		goto c
	}
	w = k - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(w)
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b != x {
		goto e
	}
f:
	y = *(*int32)(unsafe.Add(a, _consts[85]))
	if y-1 == b {
		goto g
	}
h:
	return
a:
	return
e:
	Fn11284(m, b)
	a = m.M
	goto f
g:
	e = 0
	if b == e {
		h = e
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[41]))
	l = 12
	f = b
	g = z + b*l - l
i:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if A != 0 {
		goto j
	}
	n = f - 1
	if n != 0 {
		f = n
		g = g - 12
		goto i
	}
	h = e
d:
	*(*int32)(unsafe.Add(a, _consts[85])) = h
	goto h
j:
	h = f
	goto d
}
func Fn11738(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, c, f int32
	Fn11736(m, l0)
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
func Fn11776(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, e, g, h, d, i, j, f int32
	if l2 != 0 {
		b = l0
		c = l1
		e = l2
		for {
			g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
			h = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>4))+uint32(_consts[86]))))
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(h)
			d = 1
			i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
			j = int32(*(*uint8)(unsafe.Add(a, uint32(i&15)+uint32(_consts[86]))))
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
func Fn11829(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h, i, j int32
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 8
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 12
	e = Fn9565(m, d, 8389329, a)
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
	i = *(*int32)(unsafe.Add(b, uint32(a)+8))
	Fn11830(m, g, h, i)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11855(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, a, f, c, g, h, i, d int32
	e = m.G0
	a = e - 16
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 0
	Fn11856(m, a+8, l0, 0)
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
func Fn11871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, e, f, c, g, d, h int32
	b = Fn11853(m, 0, l3, l4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn11867(m, l0, l1, l2, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c&64 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	d = g - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto b
	}
	if c&128 != 0 {
		goto c
	}
	Fn9443(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	Fn28045(m, b)
	a = m.M
	return
}
func Fn11881(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, c, h, i, j int32
	_, _ = e, h
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn11851(m, b+8, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[87]))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = Fn9987(m, g, c, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn9443(m, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn11890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, e, b, f, d, g int32
	c = l2 + l3
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn11427(m, l1, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if 4294967293 < uint32(l5-3) {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == b {
		goto a
	}
	if 0 <= d|b {
		goto a
	}
	Fn11872(m, 2, 8728032, 0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return -1
	}
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	return 0
}
func Fn11892(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	_, _ = f, h
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[88]))
	e = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if e != 0 {
		goto b
	}
	h = m.T0[b].(func(*base.Module, int32, int32) int32)(m, 8771639, 3)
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
	f = m.T0[b].(func(*base.Module, int32, int32) int32)(m, 8690071, 2)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto d
	}
c:
	return
}
func Fn11918(m *base.Module, l0 int32) {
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
	f = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if f != 0 {
		goto a
	}
	g = Fn9102(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	i = 1
	*(*uint8)(unsafe.Add(a, _consts[90])) = uint8(i)
a:
	j = m.G0
	m.G0 = j + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8950(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto a
	}
d:
	return
}
func Fn11961(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, c, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	if d != 0 {
		b = d
		for {
			e = *(*int32)(unsafe.Add(a, uint32(b)+4))
			Fn28045(m, b)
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
	f = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	if f != 0 {
		c = f
		for {
			g = *(*int32)(unsafe.Add(a, uint32(c)+8))
			Fn28045(m, c)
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
	Fn28045(m, l0)
	a = m.M
	return
}
func Fn11968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, o, p, q, c, d, e, i, j, k, f, l, g, r, n int32
	h = *(*int32)(unsafe.Add(a, uint32(l0+l3&127<<2)+uint32(_consts[93])))
	if h != 0 {
		goto c
	}
d:
	return 0
c:
	b = h
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o != l3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p != l2 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = 0
	if l2 == c {
		g = c
		goto b
	}
	d = q
	e = l1
	i = l2
f:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if j == k {
		goto g
	}
	g = j - k
b:
	if g == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)+16))
		return r
	}
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if n != 0 {
		b = n
		goto e
	}
	goto d
g:
	f = 1
	l = i - f
	if l != 0 {
		d = d + f
		e = e + f
		i = l
		goto f
	}
	g = c
	goto b
}
func Fn11983(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	_, _ = d, f
	b = 15
	c = 0
	d = Fn12087(m, b, 25665952, c)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[94]))
	f = Fn12056(m, c-e, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if h != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if i&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = 1
	return
b:
	return
a:
	Fn27787(m, 0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11988(m *base.Module) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l int32
	b = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	if b != 1 {
		goto a
	}
	c = Fn11959(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[99]))
	j = Fn27955(m, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != -1 {
		goto a
	}
d:
	Fn8950(m)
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
	e = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[100]))
	g = Fn11967(m, f, 0)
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
func Fn12051(m *base.Module, l0 int32) {
	a := m.M
	var c, f, b, d, g, h, e, i, j int32
	c = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c < f {
		b = 12
		d = c
		for {
			g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			h = *(*int32)(unsafe.Add(a, uint32(g+b)))
			Fn28045(m, h)
			a = m.M
			e = d + 1
			i = *(*int32)(unsafe.Add(a, uint32(l0)))
			if e < i {
				b = b + 24
				d = e
				continue
			}
			break
			break
		}
	} else {
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn28045(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	return
}
func Fn12060(m *base.Module) int32 {
	a := m.M
	var g, c, d, h, e, b, f, i int32
	g = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if g == 0 {
		c = 64
		d = m.Gophper.User_ids(m, int32(25667136), c)
		a = m.M
		h = 1
		*(*uint8)(unsafe.Add(a, _consts[101])) = uint8(h)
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
		*(*int32)(unsafe.Add(a, _consts[102])) = f
	} else {
	}
	i = *(*int32)(unsafe.Add(a, _consts[103]))
	return i
}
func Fn12061(m *base.Module) int32 {
	a := m.M
	var g, c, d, h, e, b, f, i int32
	g = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if g == 0 {
		c = 64
		d = m.Gophper.User_ids(m, int32(25667136), c)
		a = m.M
		h = 1
		*(*uint8)(unsafe.Add(a, _consts[101])) = uint8(h)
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
		*(*int32)(unsafe.Add(a, _consts[102])) = f
	} else {
	}
	i = *(*int32)(unsafe.Add(a, _consts[104]))
	return i
}
func Fn12077(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, r, f, g, s, h, i, j, t, c, k, l, n, u, d, e int32
	var v, o, p, q int32
	_ = s
	b = 0
	r = m.G0
	f = r - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, _consts[105]))
	s = base.B2i32(l0 < b)
	if l0 < b {
		goto c
	}
	if g <= l0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[106]))
	if h == 0 {
		goto e
	}
	i = h + l0*20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 <= j {
		c = j
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if t != 1 {
		c = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = 8
	e = 0
f:
	if e == 0 {
		goto g
	}
	v = Fn28022(m, e)
	a = m.M
	o = m.Gophper.Path_chmod(m, e, v, l1)
	a = m.M
	if o != 0 {
		p = o
		goto d
	}
	q = 0
h:
	m.G0 = f + 16
	return q
d:
	*(*int32)(unsafe.Add(a, _consts[107])) = p
	q = -1
	goto h
a:
	e = d
	goto f
b:
	if g <= c {
		d = b
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[106]))
	if k == 0 {
		d = b
		goto a
	}
	l = k + c*20
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if n == 0 {
		d = b
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = u
	d = n
	goto a
c:
	if l0 < b {
		d = b
		goto a
	}
	c = l0
	goto b
e:
	c = l0
	goto b
g:
	p = 8
	goto d
}
func Fn12104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, c, b, e, f, g, h int32
	d = m.G0
	c = 16
	b = d - c
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l3 + c
	e = *(*int32)(unsafe.Add(a, _consts[108]))
	Fn12100(m, e, 8580673, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if l0&81 == 0 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if g == 0 {
		goto b
	}
	Fn27830(m, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	m.G0 = b + 16
	return
}
func Fn12128(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, c, h, i, d, j int32
	Fn12129(m, l0, l1, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	g = *(*int32)(unsafe.Add(a, _consts[38]))
	b = 0
	c = f | base.B2i32(g != b)
	if c&1 == b {
		goto b
	}
	Fn11805(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	i = *(*int32)(unsafe.Add(a, _consts[38]))
	if i != 0 {
		goto b
	}
	d = 0
	Fn11878(m, d, 8652768, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	return (c ^ -1) & 1
a:
	return 0
}
func Fn12132(m *base.Module, l0 int32) {
	a := m.M
	var b, c, g, o, p, q, h, r, i, s, j, k, d, t, u, l int32
	var f, e, n, v, w, x, y, z, A, B, C int32
	_, _ = x, A
	b = *(*int32)(unsafe.Add(a, _consts[110]))
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = 0
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if o&4 != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i+(s|c)<<2)))
	if j == -1 {
		f = g
		goto a
	}
	k = j
g:
	d = k + i
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if t != c {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if u != 0 {
		goto d
	}
	e = d
e:
	if e == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, _consts[110]))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = Fn11319(m, v, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[111]))
	A = Fn11319(m, z, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	m.Gophper.Obj_release(m, base.I64_extend_i32_s(n))
	a = m.M
c:
	Fn11604(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	return
a:
	e = f
	goto e
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(c) < uint32(p) {
		goto h
	}
i:
	e = 0
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = q + c<<4
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if r != 0 {
		f = h
		goto a
	}
	goto i
j:
	f = g
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l != -1 {
		k = l
		goto g
	}
	goto j
b:
	return
}
func Fn12160(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	if 65 <= uint32(l0) {
		*(*int32)(unsafe.Add(a, _consts[107])) = 28
		return
	}
	switch l0 - 9 {
	case 0, 10:
		*(*int32)(unsafe.Add(a, _consts[107])) = 28
		return
	default:
		*(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[112]))) = l1
		return
	}
}
func Fn12202(m *base.Module, l0 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[113]))
	m.T0[h].(func(*base.Module, int32))(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto f
	}
	goto c
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, _consts[113]))
	m.T0[f].(func(*base.Module, int32))(m, e)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto e
	}
f:
	return
}
func Fn12203(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, d, f, g, c int32
	b = 0
	if l0 == b {
		c = b
	} else {
		if l1 == 0 {
			c = b
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			if e&3 != 0 {
				c = b
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				if uint32(d) < uint32(l1) {
					c = b
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d - l1
					f = *(*int32)(unsafe.Add(a, uint32(l0)))
					*(*int32)(unsafe.Add(a, uint32(l0))) = f + l1
					g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
					*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g - l1
					c = l1
				}
			}
		}
	}
	return c
}
func Fn12208(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12247(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, h, i, c, d, x, y, j, z, k, l, n, o, p, e int32
	var f, A, B, q, C, r, s, t, u, v, D, E, F, g int32
	_ = D
	w = m.G0
	b = w - 16
	m.G0 = b
	h = 23244348
	i = 9165880
	if l0 != i {
		goto b
	}
c:
	n = 0
d:
	o = n
e:
	if o == 0 {
		g = h
		goto a
	}
	p = 9163081
	if l0 != p {
		goto f
	}
g:
	t = 0
h:
	u = t
i:
	if u == 0 {
		g = h
		goto a
	}
	v = 0
	D = Fn12245(m, l0, 3, v, v, b+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = F
a:
	m.G0 = b + 16
	return g
b:
	if l0 == 0 {
		goto k
	}
	c = l0
	d = i
l:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[114]))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[114]))))
	k = y - z
	if k != 0 {
		n = k
		goto d
	}
	l = 1
	if j != 0 {
		c = c + l
		d = d + l
		goto l
	}
	goto c
k:
	o = -1
	goto e
f:
	if l0 == 0 {
		goto m
	}
	e = l0
	f = p
n:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[114]))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[114]))))
	r = B - C
	if r != 0 {
		t = r
		goto h
	}
	s = 1
	if q != 0 {
		e = e + s
		f = f + s
		goto n
	}
	goto g
m:
	u = -1
	goto i
j:
	return 0
}
func Fn12260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn12265(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h int32
	_ = g
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[115]))
	if d == 0 {
		e = *(*int32)(unsafe.Add(a, _consts[116]))
		*(*int32)(unsafe.Add(a, _consts[115])) = e
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	f = *(*int32)(unsafe.Add(a, _consts[115]))
	g = Fn28034(m, f, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn12454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, i, c, j, k, l, n, o, b, d, e, f, p, g int32
	if l0 != 0 {
		goto c
	}
d:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = -1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if j == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	l = Fn12642(m, l0+108, c, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = l & o
a:
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b <= 0 {
		goto b
	}
	d = 1
	e = b - d
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if b != d {
		goto f
	}
	g = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(f+e<<2))) = 0
b:
	goto d
e:
	return
f:
	p = *(*int32)(unsafe.Add(a, uint32(f+b<<2-8)))
	g = p
	goto g
}
func Fn12552(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, e, f, g, h, i, j, k, d int32
	c = 0
	b = Fn12511(m, l0, l1, c, 1)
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
	j = Fn12689(m, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = j
	goto b
c:
	g = Fn12523(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
}
func Fn12553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, k, c int32
	d = 0
	b = Fn12511(m, l0, l1, l2, 1)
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
	j = Fn12689(m, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = j
	goto b
c:
	g = Fn12523(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
}
func Fn12607(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h int32
	d = *(*int32)(unsafe.Add(a, _consts[117]))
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
	c = Fn12689(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if c != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, _consts[113]))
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
func Fn12658(m *base.Module, l0 int32) int32 {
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
		i = Fn12030(m, h)
		a = m.M
		j = *(*int32)(unsafe.Add(a, _consts[113]))
		m.T0[j].(func(*base.Module, int32))(m, l0)
		a = m.M
		k = m.ExcPending
		if k != 0 {
			return 0
		}
		if i < 0 {
			l = *(*int32)(unsafe.Add(a, _consts[107]))
			c = l - 2
			if uint32(c) <= 73 {
				n = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[118]))))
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
func Fn12691(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.M
	var a, b, h, c, d, e, f int32
	if l0 != l1 {
		goto a
	}
b:
	f = 0
c:
	return f
a:
	if l0 == 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	a = l0
	b = l1
f:
	h = int32(*(*uint8)(unsafe.Add(g, uint32(a))))
	c = int32(*(*uint8)(unsafe.Add(g, uint32(b))))
	d = h - c
	if d != 0 {
		f = d
		goto c
	}
	e = 1
	if c != 0 {
		a = a + e
		b = b + e
		goto f
	}
	goto b
d:
	return -1
e:
	return 1
}
func Fn12692(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12722(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn12550(m, b, l2, 8874834)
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
func Fn12817(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.M
	var a, e, c, f, g, b, h int32
	a = 0
	e = m.G0
	c = e - 16
	m.G0 = c
	*(*int32)(unsafe.Add(d, uint32(c)+12)) = l2
	f = Fn12272(m, a, a, a, a, a, 1, l0, 3, a, a, a, a, a, a, a, l1, l2)
	d = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f < 0 {
		goto c
	}
b:
	m.G0 = c + 16
	return
a:
	return
c:
	b = 0
	Fn12269(m, b, b, b, 1, b)
	d = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12819(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, g, f, h, b, i, c int32
	d = 0
	if l1 == d {
		c = d
		goto b
	}
	e = Fn12689(m, l1)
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
	Fn12269(m, b, b, b, 1, b)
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
	Fn12391(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, e, h, f, i, b, j, c int32
	d = 0
	if l2 == d {
		c = d
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	e = Fn12229(m, g, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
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
	Fn12269(m, b, b, b, 1, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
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
	Fn12391(m, f)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12832(m *base.Module, l0 int32) int32 {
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
func Fn12878(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, g, e, h, i, d, f, j int32
	b = 0
	if l0 == b {
		d = b
		goto a
	}
	if l1 == 0 {
		d = b
		goto a
	}
	if l2 != 0 {
		goto d
	}
	c = Fn12849(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if c != 0 {
		goto e
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = i
a:
	return d
d:
	f = -1
	Fn12855(m, l0, l1, 0, l2, f, f)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return l2
	}
b:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	e = -1
	Fn12855(m, l0, l1, 0, c, e, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn12898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = Fn13162(m, l1, 9003429)
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if d == 0 {
		a = b
		goto a
	}
	c = Fn13165(m, d, l2, l3, l4)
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
func Fn12909(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, f, a, g, c, h, e int32
	d = 0
	if l0 == d {
		e = d
		goto a
	}
	if l1 <= 0 {
		e = d
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[117]))
	a = m.T0[f].(func(*base.Module, int32) int32)(m, 160)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if a == 0 {
		goto c
	}
	base.MemoryFill(m, a, int32(0), int32(160))
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+88)) = l0
	e = a
a:
	return e
b:
	return 0
c:
	c = 0
	Fn12269(m, c, c, c, 18, c)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	return 0
}
func Fn13070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn13071(m *base.Module, l0 int32) int32 {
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
func Fn13072(m *base.Module, l0 int32) int32 {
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
func Fn13073(m *base.Module, l0 int32) int32 {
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
func Fn13074(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn13075(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn13077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn13079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn13080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn13086(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn13158(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, e, b int32
	a = 0
	if l0 == a {
		b = a
	} else {
		d = *(*int32)(unsafe.Add(c, uint32(l0)))
		switch d - 1 {
		case 0, 1, 15, 16, 17, 19, 21, 22, 23, 25, 28, 45:
			e = *(*int32)(unsafe.Add(c, uint32(l0)+8))
			b = e
		default:
			b = a
		}
	}
	return b
}
func Fn13159(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, e int32
	var c int64
	d = *(*int32)(unsafe.Add(b, _consts[117]))
	a = m.T0[d].(func(*base.Module, int32) int32)(m, 32)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a == 0 {
	} else {
		c = 0
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
		*(*int64)(unsafe.Add(b, uint32(a))) = c
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
		*(*int32)(unsafe.Add(b, uint32(a))) = 28
		if l1 == 0 {
		} else {
			*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
		}
	}
	return a
}
func Fn13160(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, e int32
	var c int64
	d = *(*int32)(unsafe.Add(b, _consts[117]))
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
func Fn13185(m *base.Module, l0 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[113]))
	m.T0[i].(func(*base.Module, int32))(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto h
	}
	goto e
f:
	g = *(*int32)(unsafe.Add(a, _consts[113]))
	m.T0[g].(func(*base.Module, int32))(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto g
	}
h:
	return
}
func Fn13189(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	g = Fn12280(m, a, a, a, d, a, 25, l1, 3, a, a, a, a, a, 8580673, b)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn13279(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13549(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, i, j, k, l, c int32
	_ = i
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		c = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if e == 0 {
		goto c
	}
d:
	k = Fn13550(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = k
a:
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 1
	Fn13994(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = h
	i = Fn13766(m, l0+2708)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto d
	}
b:
	return 0
}
func Fn13553(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, d, g, h, i, j, k, l, n, c int32
	_ = j
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		c = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if f == 0 {
		goto c
	}
d:
	l = Fn13550(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	c = l
a:
	return c
c:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = d
	Fn13994(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(h)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = i
	j = Fn13766(m, l0+2708)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto d
	}
b:
	return 0
}
func Fn13609(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b, i, j, k, l, n int32
	c = Fn15653(m, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn13490(m, l0, 262151, c, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Fn15665(m, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+216))
		*(*int32)(unsafe.Add(a, uint32(n)+4)) = l1
		return 1
	}
a:
	return 0
b:
	Fn15026(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15027(m, 8988676, 7800, 8405996)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 20, 394, b, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
}
func Fn13634(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, g, b, f, d, h, i, j, k, l int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if e != 0 {
		b = e
		goto a
	}
	c = Fn16511(m)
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
	f = 9068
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
	i = Fn13485(m, b, l1, 1)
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 9098
	goto f
}
func Fn13696(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var b, e, f, c, g, h, i, d, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+672))
	c = Fn13741(m, e, f, l1, l2, l3, l4, l5, l6, l7, l8, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
b:
	return c
a:
	return 0
c:
	Fn15026(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15027(m, 8987953, 117, 8885431)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	Fn13998(m, l0, 80, 786691, d, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, c, i, b, d, j, k, l, e, n, f, o, p int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = Fn13449(m, l0)
	a = m.M
	c = h & 255
	if uint32(c) <= 14 {
		goto b
	}
	b = 0
c:
	d = Fn15178(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = d
	f = 0
	o = Fn13743(m, l0, b, l2, f, f, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return o
b:
	i = *(*int32)(unsafe.Add(a, uint32(g+c<<2)+840))
	b = i
	goto c
a:
	return 0
d:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8987953, 259, 8483533)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn13998(m, l0, 80, 786691, e, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
}
func Fn13862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if c != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+2120))
	Fn15908(m, d, 8978550, 1411)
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
	Fn16527(m, b, 9045)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9222
	goto d
}
func Fn13887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, i, c, j, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if e == 0 {
		goto c
	}
	b = 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+2424))
	if f != b {
		d = b
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+2432))
	if g == 1 {
		d = b
		goto b
	}
	Fn15026(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15027(m, 8978550, 1246, 8745248)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	Fn13998(m, l0, 47, 424, c, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = c
b:
	return d
c:
	return 1
a:
	return 0
}
func Fn13925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, f, c, d int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2010)))
	if e&8 != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if f == 64 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if base.I32_popcnt(c) != 1 {
		goto b
	}
	d = base.I32_ctz(c)
	if 23 < uint32(d) {
		goto b
	}
	if int32(1)<<(uint(d)%32)&12846084 != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+2228)) = 1
a:
	return 1
}
func Fn13962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn15026(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1252, 8528876)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn13998(m, l0, 50, 110, b, b)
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
func Fn13963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, b, c, g, h, d, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if f == 0 {
		goto c
	}
	b = 1273
	c = 47
d:
	Fn15026(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15027(m, 8979220, b, 8996635)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	Fn13998(m, l0, c, 110, d, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
c:
	return 1
b:
	b = 1268
	c = 50
	goto d
a:
	return 0
}
func Fn13994(m *base.Module, l0 int32) {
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
func Fn13996(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, c, f, g, h int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+2720))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+2728))
	m.T0[c].(func(*base.Module, int32, int32))(m, f, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 21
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
func Fn14014(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	switch c - 3 {
	case 0, 4:
		goto b
	default:
	}
	Fn15026(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn15027(m, 8976964, 4533, 8996678)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn13998(m, l0, 80, 786689, b, b)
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
func Fn14040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn14100(m *base.Module, l0 int32) int32 {
	f := m.M
	var c, g, a, h, i, d, b int32
	var e int64
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	if l0 == c {
		b = c
		goto a
	}
	h = Fn14097(m, a+8, l0, 2)
	f = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == 0 {
		b = -1
		goto a
	}
	e = *(*int64)(unsafe.Add(f, uint32(a)+8))
	if uint64(e-2147483648) < 18446744069414584320 {
		goto c
	}
	d = base.I32_wrap_i64(e)
d:
	b = d
a:
	m.G0 = a + 16
	return b
b:
	return 0
c:
	d = -1
	goto d
}
func Fn14147(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, d, k, c int32
	b = 0
	if l1 == b {
		c = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = Fn14148(m, l0, f, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == 0 {
		c = b
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = j & 128
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k&-129 | d
	c = 1
a:
	return c
b:
	return 0
}
func Fn14320(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c int32
	_ = e
	if l0 == 0 {
		return 0
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	e = Fn14304(m, l0, 7, 0, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+44)) = b
	} else {
	}
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	} else {
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 0
	return d
}
func Fn14374(m *base.Module, l0 int32) int32 {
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
				f = Fn12030(m, b)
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
	Fn15908(m, g, 8983053, 101)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	return 1
}
func Fn14457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	if l0 == l3 {
		goto b
	}
	f = Fn14450(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto d
	}
	i = Fn14447(m, l0, l0, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return i
b:
	Fn15026(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8987085, 194, 8724065)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 3, 524550, b, b)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
d:
	return 1
}
func Fn14500(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g int32
	if l0 != 0 {
		goto c
	}
d:
	return
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if d&1 != 0 {
		goto e
	}
	Fn15910(m, b, c, 8979752, 49)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	Fn15908(m, l0, 8979752, 51)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	goto d
e:
	Fn15915(m, b, c, 8979752, 47)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto a
	}
b:
	return
}
func Fn14536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch l0 - 1 {
	case 0:
		goto b
	default:
	case 2:
		goto c
	}
d:
	return 1
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15712(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn15126(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto d
b:
	c = Fn15125(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto e
	}
	Fn15184(m, c)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
		return 1
	}
a:
	return 0
e:
	return 0
}
func Fn14568(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, b, g, h int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15908(m, c, 8986562, 1000)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15908(m, e, 8986562, 1001)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto d
	}
e:
	Fn15908(m, l0, 8986562, 1004)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto c
	}
a:
	return
d:
	if b != 0 {
		goto f
	}
g:
	Fn16527(m, b, 9565)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9564
	goto g
}
func Fn14602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, i, j int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 1 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
d:
	if l2 != 0 {
		goto e
	}
f:
	return 1
b:
	Fn15026(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn15027(m, 8983455, 27, 8765804)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 46, 181, b, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return 0
	}
a:
	return 0
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	goto d
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	goto f
}
func Fn14604(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, i, j, d, e, k, f, g, l, h, c, n, o, p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15712(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if l1 == d {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if e == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	f = k
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if g == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = l
g:
	c = Fn15713(m, f, l1, h)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	o = Fn15494(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	return
a:
	return
c:
	return
b:
	Fn15712(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
d:
	f = 0
	goto e
f:
	h = 0
	goto g
}
func Fn14620(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, g, h, d, e, f, i, j, k, l, n, o int32
	_, _ = j, n
	b = 0
	if l0 == b {
		d = b
		e = b
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = h
	e = g
b:
	f = Fn14178(m, l0, l1, l2, 23349020, d, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if f != 0 {
		goto e
	}
c:
	return f
d:
	d = 0
	e = b
	goto b
a:
	return 0
e:
	j = Fn15030(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14621(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn15031(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn14623(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, f, d, e, g, h, c int32
	a = Fn14200(m, 23349020, l0, l1)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a != 0 {
		goto d
	}
b:
	c = 0
c:
	return c
a:
	return 0
d:
	d = 0
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	if l1 == d {
		c = a
		goto c
	}
	e = Fn15919(m, l1, 8988330, 64)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	if e != 0 {
		c = a
		goto c
	}
	Fn14193(m, a, 23349020)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn14667(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn15805(m, f, a+4)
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
func Fn14675(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, e, a, f, g, h, i, j, c, k int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	a = Fn15905(m, 28, 8985495, 115)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a != 0 {
		goto c
	}
d:
	c = 0
e:
	k = m.G0
	m.G0 = k + 32
	return c
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	h = m.T0[g].(func(*base.Module, int32) int32)(m, a)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto f
	}
	Fn15908(m, a, 8985495, 118)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto d
f:
	c = a
	goto e
}
func Fn14707(m *base.Module) {
	a := m.M
	var b, e, f, g, c, h, d int32
	b = Fn16102(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[119])) = b
	if b != 0 {
		goto b
	}
	Fn15026(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn15027(m, 8987104, 68, 8723721)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 14, 524303, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
c:
	*(*int32)(unsafe.Add(a, _consts[120])) = d
	return
a:
	return
b:
	d = 1
	goto c
}
func Fn14721(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15908(m, b, 8978014, 39)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn15908(m, d, 8978014, 40)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn15908(m, f, 8978014, 41)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15908(m, h, 8978014, 42)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15908(m, l0, 8978014, 43)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto c
	}
a:
	return
}
func Fn14763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j int32
	if l1 == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = Fn14411(m, l1, b)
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
	f = Fn14411(m, l2, e)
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
	i = Fn14411(m, l3, h)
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
func Fn14769(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, b int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = Fn14411(m, d, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		b = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = Fn14411(m, h, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		b = c
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = Fn14411(m, l, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		b = c
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	b = 1
b:
	return b
a:
	return 0
}
func Fn14814(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, u, f, v, k, l, w, n, x, c, g, y, h, z, o int32
	var p, A, q, B, d, i, C, j, D, r, s, E, t, F int32
	if l0 == 0 {
		goto a
	}
	b = l0
	e = 8914743
b:
	u = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	f = Fn15868(m, u)
	a = m.M
	v = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	k = Fn15868(m, v)
	a = m.M
	if f != k {
		n = k
		goto c
	}
	l = 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if w != 0 {
		b = b + l
		e = e + l
		goto b
	}
	n = f
c:
	if f-n == 0 {
		goto d
	}
	c = l0
	g = 8915227
e:
	y = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	h = Fn15868(m, y)
	a = m.M
	z = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	o = Fn15868(m, z)
	a = m.M
	if h != o {
		q = o
		goto f
	}
	p = 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if A != 0 {
		c = c + p
		g = g + p
		goto e
	}
	q = h
f:
	if h-q == 0 {
		goto g
	}
	d = l0
	i = 8891173
h:
	C = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	j = Fn15868(m, C)
	a = m.M
	D = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	r = Fn15868(m, D)
	a = m.M
	if j != r {
		t = r
		goto i
	}
	s = 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if E != 0 {
		d = d + s
		i = i + s
		goto h
	}
	t = j
i:
	if j-t != 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, _consts[121]))
	return F
a:
	return 4
d:
	x = *(*int32)(unsafe.Add(a, _consts[122]))
	return x
g:
	B = *(*int32)(unsafe.Add(a, _consts[123]))
	return B
j:
	return -1
}
func Fn14830(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, i, j, k, c, d, l, n, o, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	b = Fn14379(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = 0
	d = Fn14879(m, i, j, k, c, c, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14383(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d == 1 {
		goto c
	}
	f = d
d:
	return f
a:
	return 0
b:
	return 0
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = o + e
	f = e
	goto d
}
func Fn14882(m *base.Module, l0 int32) int32 {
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
func Fn14953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = g
	c = Fn14348(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	b = Fn15905(m, 8, 8980410, 25)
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
	Fn15908(m, 0, 8980410, 28)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn14297(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
}
func Fn14954(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = g
	c = Fn14356(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	b = Fn15905(m, 8, 8980410, 25)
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
	Fn15908(m, 0, 8980410, 28)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn14297(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
}
func Fn14980(m *base.Module, l0 int32) {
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
	Fn15908(m, d, 8983969, 70)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn16323(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn16042(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15908(m, l0, 8983969, 74)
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
func Fn14995(m *base.Module, l0 int32, l1 int32) {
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
	Fn15908(m, d, 8983969, 70)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn16323(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn16042(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15908(m, l0, 8983969, 74)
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
func Fn15006(m *base.Module, l0 int32) {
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
	Fn16527(m, b, 9769)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15908(m, d, 8974262, 210)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15908(m, f, 8974262, 211)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15908(m, l0, 8974262, 212)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9764
	goto e
a:
	return
}
func Fn15012(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, h, b, i, j, k, c, l int32
	_ = j
	d = Fn15009(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[124]))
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
	i = *(*int32)(unsafe.Add(a, _consts[125]))
	j = Fn15803(m, i, b)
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
func Fn15023(m *base.Module) int32 {
	a := m.M
	var c, e, f, g, h, i, j, d, b int32
	_ = j
	c = 0
	e = Fn16111(m, 25698460, 9773)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if e == 0 {
		b = c
	} else {
		g = *(*int32)(unsafe.Add(a, _consts[126]))
		if g == 0 {
			b = c
		} else {
			h = *(*int32)(unsafe.Add(a, _consts[124]))
			i = *(*int32)(unsafe.Add(a, uint32(h)))
			if base.B2i32(i == 1) == 0 {
				b = c
			} else {
				j = 25510276
				d = *(*int32)(unsafe.Add(a, _consts[127]))
				*(*int32)(unsafe.Add(a, _consts[127])) = d + 1
				b = d
			}
		}
	}
	return b
}
func Fn15079(m *base.Module, l0 int32) {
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
	Fn15908(m, e, 8976636, 1011)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn16042(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn15908(m, l0, 8976636, 1014)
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
func Fn15121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = 23377504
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
		b = 23377376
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
func Fn15124(m *base.Module, l0 int32) {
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
	Fn15908(m, e, 8987827, 1569)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn16042(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn15908(m, l0, 8987827, 1572)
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
func Fn15147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.M
	var c, e, a, f, g, d, h int32
	c = 0
	e = m.G0
	a = e - 48
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	f = Fn15148(m, a+8, c, l1, l2, l3, l4, l5, l6)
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
	Fn16294(m, d)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.M
	var e, a, f, c, g, h, d, i int32
	e = m.G0
	a = e - 48
	m.G0 = a
	if l0 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	c = f
d:
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c
	g = Fn15148(m, a+8, l0, l1, l2, l3, l4, l5, l6)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)+28))
	if d != 0 {
		goto e
	}
b:
	m.G0 = a + 48
	return g
c:
	c = 0
	goto d
a:
	return 0
e:
	Fn16294(m, d)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15202(m *base.Module, l0 int32) {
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
	Fn15908(m, d, 8983933, 71)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn16323(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn16042(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15908(m, l0, 8983933, 75)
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
func Fn15211(m *base.Module, l0 int32, l1 int32) {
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
	Fn15908(m, d, 8983933, 71)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn16323(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn16042(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15908(m, l0, 8983933, 75)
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
func Fn15219(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn15266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	D = Fn14403(m, b)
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
func Fn15293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, b, h, i, j, k, l int32
	_ = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 23383644 {
		goto b
	}
	f = Fn15270(m, 0, l1, l2)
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
	k = Fn15670(m, l0, j, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 1
b:
	d = Fn15272(m, 0, l1, l2)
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
func Fn15350(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, h, d, e, i, j, k, f, l, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		d = c
		goto a
	}
	b = Fn15321(m, 0)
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
	j = Fn15766(m, d+e, i+e)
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
func Fn15356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, i, j int32
	_ = i
	b = Fn15328(m, 0, l1, l2)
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
	i = Fn15670(m, l0, 116, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 1
	}
a:
	return 0
b:
	Fn15026(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn15027(m, 8983772, 361, 8865956)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 10, 524298, c, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
}
func Fn15377(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, d, c, j, e, k, l, f, n int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b = Fn14859(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d == 0 {
		goto c
	}
	e = d
d:
	k = Fn14840(m, e, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		f = 1
		goto e
	}
f:
	f = 0
e:
	Fn14853(m, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return f
	}
a:
	return 0
b:
	return 0
c:
	c = Fn14823(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	if c == 0 {
		goto f
	}
	e = c
	goto d
}
func Fn15439(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = b - c
	if c < b {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15908(m, d, 8974365, 77)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Fn15915(m, f, g, 8974365, 81)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15908(m, l0, 8974365, 83)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn15459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = Fn15445(m, f, l1, l2, k, 1, e, f)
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
	p = Fn15670(m, l0, o, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 1
	goto e
}
func Fn15460(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = Fn15445(m, b, l1, l2, k, b, f, b)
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
	p = Fn15670(m, l0, o, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 1
	goto e
}
func Fn15489(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn15026(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn15027(m, 8978861, 65, 8582149)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 6, 197, c, c)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return 0
	}
a:
	return 0
}
func Fn15490(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn15026(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn15027(m, 8978861, 70, 8582142)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 6, 198, c, c)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return 0
	}
a:
	return 0
}
func Fn15498(m *base.Module, l0 int32) {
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
	Fn15503(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15908(m, l0, 8988799, 53)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto d
	}
a:
	return
}
func Fn15554(m *base.Module, l0 int32) {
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
	Fn15565(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15908(m, l0, 8988887, 47)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto d
	}
a:
	return
}
func Fn15587(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, i, d, j, b, k, e, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 6 {
		goto b
	}
	if c == 912 {
		goto b
	}
	Fn15026(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15027(m, 8974776, 43, 8459374)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 6, 127, d, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	b = Fn15671(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f + 1
	if e < f {
		goto d
	}
	g = e
e:
	return g
a:
	return 0
c:
	return 0
d:
	g = b
	goto e
}
func Fn15706(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, b, h int32
	if l0 != 0 {
		goto b
	}
c:
	Fn15026(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn15027(m, 8981214, 298, 8474846)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 6, 150, b, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return -2
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto d
	}
	Fn15714(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 8
		return 1
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto c
a:
	return 0
}
func Fn15732(m *base.Module, l0 int32) {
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
	Fn15744(m, d, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15746(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn16110(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15908(m, l0, 8988351, 225)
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
func Fn15755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, O, t, j, d, P, b, u, v, w, Q, R, k, l, x int32
	var y, z, A, B, e, f, C, D, n, g, S, c, E, F, G, T int32
	var U, o, p, H, I, J, K, L, h, i, N, V, q int32
	_ = O
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	s = 64
	if l0 == r {
		q = s
		goto e
	}
	if l1 == 0 {
		q = s
		goto e
	}
	O = 23346280
	if l1 == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j != 0 {
		goto i
	}
	d = 1
j:
	P = *(*int32)(unsafe.Add(a, _consts[128]))
	if j != P {
		e = d
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, _consts[129]))
	if u < b {
		e = d
		goto a
	}
	if j != 0 {
		goto k
	}
	v = -1
l:
	if b < u {
		goto f
	}
	if b <= 0 {
		goto m
	}
	w = b<<2 - 4
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, _consts[130]))
	k = w + Q
	l = R + w
	x = b + 1
n:
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(z) < uint32(y) {
		e = d
		goto a
	}
	if uint32(y) < uint32(z) {
		goto f
	}
	A = 4
	B = x - 1
	if 2 <= B {
		k = k - A
		l = l - A
		x = B
		goto n
	}
	f = 0
c:
	if f < 0 {
		goto o
	}
	if l0 != 0 {
		goto p
	}
	C = 0
q:
	if C == 0 {
		goto r
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n != 0 {
		goto s
	}
	g = 1
t:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n != S {
		h = g
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if E < c {
		h = g
		goto b
	}
	if n != 0 {
		goto u
	}
	F = -1
v:
	if c < E {
		goto g
	}
	if c <= 0 {
		goto w
	}
	G = c<<2 - 4
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = G + T
	p = U + G
	H = c + 1
x:
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(J) < uint32(I) {
		h = g
		goto b
	}
	if uint32(I) < uint32(J) {
		goto g
	}
	K = 4
	L = H - 1
	if 2 <= L {
		o = o - K
		p = p - K
		H = L
		goto x
	}
	i = 0
d:
	if i < 0 {
		goto y
	}
	N = 32
z:
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = N | V
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	return 0
h:
	if l1 != 0 {
		goto A
	}
	t = 1
B:
	f = t
	goto c
A:
	t = -1
	goto B
i:
	d = -1
	goto j
a:
	f = e
	goto c
k:
	v = 1
	goto l
f:
	e = v
	goto a
m:
	f = 0
	goto c
o:
	N = 16
	goto z
p:
	C = l1
	goto q
r:
	if l1 != 0 {
		goto C
	}
	D = base.B2i32(l0 != 0)
D:
	i = D
	goto d
C:
	D = -1
	goto D
s:
	g = -1
	goto t
b:
	i = h
	goto d
u:
	F = 1
	goto v
g:
	h = F
	goto b
w:
	i = 0
	goto d
y:
	return 1
}
func Fn15776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var aa, x, o, e, ab, b, y, z, A, ac, ad, p, q, B, C, D int32
	var E, F, f, g, G, H, r, h, ae, c, I, J, K, af, ag, s int32
	var t, L, N, O, P, Q, i, j, ah, ai, aj, R, u, k, ak, d int32
	var S, T, U, al, am, v, w, V, W, X, Y, Z, l, n, an int32
	_, _ = aa, aj
	aa = 23346280
	if l4 == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if o != 0 {
		goto m
	}
	e = 1
n:
	ab = *(*int32)(unsafe.Add(a, _consts[128]))
	if o != ab {
		f = e
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	y = *(*int32)(unsafe.Add(a, _consts[129]))
	if y < b {
		f = e
		goto a
	}
	if o != 0 {
		goto o
	}
	z = -1
p:
	if b < y {
		goto h
	}
	if b <= 0 {
		goto q
	}
	A = b<<2 - 4
	ac = *(*int32)(unsafe.Add(a, uint32(l4)))
	ad = *(*int32)(unsafe.Add(a, _consts[130]))
	p = A + ac
	q = ad + A
	B = b + 1
r:
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(D) < uint32(C) {
		f = e
		goto a
	}
	if uint32(C) < uint32(D) {
		goto h
	}
	E = 4
	F = B - 1
	if 2 <= F {
		p = p - E
		q = q - E
		B = F
		goto r
	}
	g = 0
d:
	if g <= 0 {
		goto e
	}
	if l2 != 0 {
		goto s
	}
	G = 0
t:
	if G == 0 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if r != 0 {
		goto v
	}
	h = 1
w:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if r != ae {
		i = h
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if I < c {
		i = h
		goto b
	}
	if r != 0 {
		goto x
	}
	J = -1
y:
	if c < I {
		goto i
	}
	if c <= 0 {
		goto z
	}
	K = c<<2 - 4
	af = *(*int32)(unsafe.Add(a, uint32(l4)))
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = K + af
	t = ag + K
	L = c + 1
A:
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(O) < uint32(N) {
		i = h
		goto b
	}
	if uint32(N) < uint32(O) {
		goto i
	}
	P = 4
	Q = L - 1
	if 2 <= Q {
		s = s - P
		t = t - P
		L = Q
		goto A
	}
	j = 0
f:
	if 0 <= j {
		goto e
	}
	ah = Fn14398(m, l5, l4, l3, l2, l0, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto B
	}
	if ah == 0 {
		goto j
	}
	aj = 23346280
	if l5 == 0 {
		goto C
	}
	u = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	if u != 0 {
		goto D
	}
	k = 1
E:
	ak = *(*int32)(unsafe.Add(a, _consts[128]))
	if u != ak {
		l = k
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	S = *(*int32)(unsafe.Add(a, _consts[129]))
	if S < d {
		l = k
		goto c
	}
	if u != 0 {
		goto F
	}
	T = -1
G:
	if d < S {
		goto k
	}
	if d <= 0 {
		goto H
	}
	U = d<<2 - 4
	al = *(*int32)(unsafe.Add(a, uint32(l5)))
	am = *(*int32)(unsafe.Add(a, _consts[130]))
	v = U + al
	w = am + U
	V = d + 1
I:
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(X) < uint32(W) {
		l = k
		goto c
	}
	if uint32(W) < uint32(X) {
		goto k
	}
	Y = 4
	Z = V - 1
	if 2 <= Z {
		v = v - Y
		w = w - Y
		V = Z
		goto I
	}
	n = 0
g:
	if n != 0 {
		goto e
	}
	return 1
j:
	return 0
e:
	an = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = an | 8
	goto j
l:
	if l4 != 0 {
		goto J
	}
	x = 1
K:
	g = x
	goto d
J:
	x = -1
	goto K
m:
	e = -1
	goto n
a:
	g = f
	goto d
o:
	z = 1
	goto p
h:
	f = z
	goto a
q:
	g = 0
	goto d
s:
	G = l4
	goto t
u:
	if l4 != 0 {
		goto L
	}
	H = base.B2i32(l2 != 0)
M:
	j = H
	goto f
L:
	H = -1
	goto M
v:
	h = -1
	goto w
b:
	j = i
	goto f
x:
	J = 1
	goto y
i:
	i = J
	goto b
z:
	j = 0
	goto f
B:
	return 0
C:
	if l5 != 0 {
		goto N
	}
	R = 1
O:
	n = R
	goto g
N:
	R = -1
	goto O
D:
	k = -1
	goto E
c:
	n = l
	goto g
F:
	T = 1
	goto G
k:
	l = T
	goto c
H:
	n = 0
	goto g
}
func Fn15783(m *base.Module, l0 int32) {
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
	c = Fn15080(m, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = Fn15080(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = Fn15080(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15083(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15083(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15083(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15908(m, l0, 8988162, 199)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto c
	}
a:
	return
}
func Fn15793(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, e, f, d, g, h int32
	c = 1
	b = l0 + c
	if base.B2i32(uint32(b&65535) <= 4)&(int32(base.Ui32(int32(29))>>(uint(b)%32))&c) != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b&65535<<2)+uint32(_consts[131])))
		return h
	}
	Fn15026(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn15027(m, 8982889, 232, 8894080)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 57, 231, d, d)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return 0
	}
a:
	return 0
}
func Fn15810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a int64
	var b, e, f, c, g, h, i, d int32
	a = base.I64_extend_i32_u(l0) * base.I64_extend_i32_u(l1)
	if int64(uint64(a)>>32) != 0 {
		goto b
	}
	h = Fn15905(m, base.I32_wrap_i64(a), l2, l3)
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
	Fn15026(m)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn15027(m, l2, l3, 0)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 15, 127, c, c)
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
func Fn15860(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn15864(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	g = *(*int32)(unsafe.Add(b, _consts[116]))
	h = Fn28034(m, g, 9313873, a)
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
func Fn15871(m *base.Module, l0 int32) {
	a := m.M
	var b, g, c, e, d, h, f, i, j int32
	b = Fn15830(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
c:
	return
a:
	return
b:
	c = 4
d:
	e = c + b
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if d != 0 {
		goto e
	}
f:
	Fn16527(m, d, 10109)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	f = c + 4
	if f != 76 {
		c = f
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn16110(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 10108
	goto f
}
func Fn15880(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn15910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, b, f, g int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	if l0 != 0 {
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
	if l1 != 0 {
		goto d
	}
e:
	b = *(*int32)(unsafe.Add(a, _consts[132]))
	if b != 10132 {
		goto f
	}
	Fn28045(m, l0)
	a = m.M
	goto a
d:
	Fn15911(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto e
	}
g:
	return
f:
	m.T0[b].(func(*base.Module, int32, int32, int32))(m, l0, l2, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto g
	}
	goto a
	goto a
}
func Fn15932(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn15940(m *base.Module, l0 int32) int32 {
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
func Fn15943(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn15906(m, 20, 8977998, 110)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	return base.B2i32(b != 0)
}
func Fn15948(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, d int32
	c = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == c {
		d = c
		goto a
	}
	b = Fn15906(m, 20, 8977998, 380)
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
func Fn15957(m *base.Module, l0 int32) {
	a := m.M
	var g, k, c, h, b, d, e, i, l, n, o, f, p, j, q, r int32
	var s int32
	if l0 != 0 {
		goto c
	}
d:
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	c = k
f:
	if 0 < c {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn16515(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15908(m, l0, 8987332, 119)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
e:
	c = -1
	goto f
g:
	h = c
i:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = 0
	if b == d {
		f = d
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == 0 {
		f = d
		goto b
	}
	i = e - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = base.B2i32(l != 0) | base.B2i32(e < 3)
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n+i<<2)))
	f = o
b:
	Fn15908(m, f, 8987332, 110)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	j = h - 1
	if j != 0 {
		h = j
		goto i
	}
	goto h
a:
	return
}
func Fn16016(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, i int32
	var b int64
	if l0 != 0 {
		goto a
	}
b:
	return
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 1 {
		goto c
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15910(m, g, h, 8986163, 29)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	goto b
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15910(m, d, e, 8986163, 21)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto d
	}
e:
	return
}
func Fn16031(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, d, b, i, e, j, k, l, n, c, o int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto c
	}
	if l0 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = h
e:
	b = Fn15829(m, d, 18)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == j {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+36))
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, e, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
b:
	o = m.G0
	m.G0 = o + 32
	return c
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = 0
	goto e
a:
	return 0
f:
	c = 0
	goto b
g:
	c = 1
	goto b
}
func Fn16148(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, j, s, t, c, d, e, k, l, n, f, o int32
	var g, p int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(h)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = q * 24
	r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[133])))
	j = b - r
	if j != 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+16))
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[134])))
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
func Fn16185(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = Fn28009(m, H, I, e)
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
	D = Fn14155(m, z, A)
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
	u = Fn28009(m, L, N, i)
	a = m.M
	if u != 0 {
		b = u
		goto b
	}
	goto i
j:
	R = *(*int32)(unsafe.Add(a, uint32(j)+8))
	S = *(*int32)(unsafe.Add(a, uint32(k)+8))
	x = Fn28009(m, R, S, l)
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
func Fn16190(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, c, f, h, d, i, e, j, k, l, n, o int32
	b = Fn15214(m, l1, 134, 9078472, 8639068)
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
	h = Fn16528(m, f)
	a = m.M
	d = h
b:
	if d == 0 {
		goto c
	}
	l = Fn15194(m, b, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15206(m, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return l
	}
a:
	return 0
c:
	Fn15206(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	j = Fn16200(m, 10262, 9013095, l0, l1, e, e, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
}
func Fn16248(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, f, g, h, a, k, i, l, j, d, e, n, o int32
	b = 0
	if l1 == b {
		d = b
		e = b
	} else {
		f = *(*int32)(unsafe.Add(c, uint32(l1)))
		if f != 0 {
			g = *(*int32)(unsafe.Add(c, uint32(f)+8))
			if g != 0 {
				h = g + 24
			} else {
				h = 0
			}
			a = h
		} else {
			a = 0
		}
		if a == 0 {
			d = b
			e = b
		} else {
			if a == 0 {
				i = 0
			} else {
				k = *(*int32)(unsafe.Add(c, uint32(a)))
				i = k
			}
			if a == 0 {
				j = 0
			} else {
				l = *(*int32)(unsafe.Add(c, uint32(a)+4))
				j = l
			}
			d = i
			e = j
		}
	}
	n = Fn14546(m, 23542296, l0, l1, d, e)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	return n
}
func Fn16250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn14178(m, l0, l1, l2, 23543288, d, e)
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
	Fn16281(m, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn16279(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b, h, i, j, k int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn16144(m, c)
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
	Fn15026(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn15027(m, 8988950, 271, 8794422)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 33, 113, b, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = Fn16896(m, i+8, l1, 1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
a:
	return 0
}
func Fn16295(m *base.Module, l0 int64, l1 int32, l2 int32) {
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
	Fn16527(m, b, 10311)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn15806(m, d, 10312)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn15801(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15908(m, l1, 8973990, 250)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10310
	goto g
a:
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = Fn16097(m, i, l0, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16378(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, c, g, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(d-b) < uint32(l1) {
		goto b
	}
	if l1 != 0 {
		goto c
	}
d:
	return
b:
	Fn15026(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn15027(m, 8982718, 394, 8885032)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 36, 125, c, c)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1 + b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h + l2
	goto d
}
func Fn16485(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, l, h, b, e, c, n, o, p, d, q, r, i, j, s int32
	var k, t, u, v, w, x, y int32
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if g == f {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	h = l
d:
	if 0 < h {
		goto e
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	Fn14472(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Fn14472(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	Fn14472(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 1
c:
	h = -1
	goto d
e:
	b = f
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	c = 0
	if e == c {
		d = c
		goto b
	}
	if b < 0 {
		d = c
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n <= b {
		d = c
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o+b<<2)))
	d = p
b:
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fn14472(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = b + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if j == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	k = s
i:
	if i < k {
		b = i
		goto g
	}
	goto f
a:
	return 0
h:
	k = -1
	goto i
}
func Fn16503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, ab, ac, ad, ae, d, e, f, af, A, ag, g, b, B, C, D int32
	var h, E, F, i, j, G, H, k, l, I, n, o, J, p, q, K int32
	var L, N, O, P, Q, R, S, ah, r, T, U, s, V, t, u, W int32
	var v, w, X, x, y, Y, Z, z, c int32
	aa = Fn14450(m, l0, l1, l2)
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
	ad = Fn14497(m, l0, 1)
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
func Fn16507(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn14380(m)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if e == 0 {
		d = a
		goto b
	}
	c = Fn14407(m)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		f = a
		goto c
	}
	i = Fn14451(m, c, l0, l1, e)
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
	Fn14383(m, e)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14406(m, c)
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
func Fn16526(m *base.Module, l0 int32) int32 {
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
func Fn16539(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g int32
	b = Fn15906(m, 12, 8988820, 616)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	Fn15026(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn15027(m, 8988820, 657, 9044366)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 44, 524332, c, c)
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
func Fn16540(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g int32
	b = Fn15906(m, 12, 8988820, 616)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	Fn15026(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn15027(m, 8988820, 666, 9011462)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 44, 524332, c, c)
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
func Fn16541(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g int32
	b = Fn15906(m, 12, 8988820, 616)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	Fn15026(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn15027(m, 8988820, 675, 9011236)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 44, 524332, c, c)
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
func Fn16542(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g int32
	b = Fn15906(m, 12, 8988820, 616)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	Fn15026(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn15027(m, 8988820, 684, 9022480)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 44, 524332, c, c)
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
func Fn16551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, h, d, i, e, j, k, f, l, g, n, o, b int32
	c = 0
	h = *(*int32)(unsafe.Add(a, uint32(l5)))
	d = Fn15854(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d == 0 {
		b = c
		goto b
	}
	e = Fn15853(m, d, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e == 0 {
		b = c
		goto b
	}
	if l0 == 0 {
		goto c
	}
	g = l0
d:
	n = Fn16297(m, g, l2, e, l4, l1, 10407, 10408)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = n
b:
	return b
a:
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(l5)))
	f = Fn15829(m, k, 15)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f == 0 {
		b = c
		goto b
	}
	g = f
	goto d
}
func Fn16561(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if b&2 != 0 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn16527(m, g, 10428)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15879(m, 11, l0, l0+12)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn16110(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15908(m, l0, 8988715, 81)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.T0[e].(func(*base.Module, int32, int32))(m, l0, c)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto e
	}
a:
	return
}
func Fn16896(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, f, g, h, d, i, e, j, k int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		e = c
		goto b
	}
	b = Fn16511(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	if b != 0 {
		e = b
		goto b
	}
	Fn15026(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15027(m, 8980178, 184, 8424962)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 11, 524303, d, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
b:
	j = Fn16897(m, e, l1, l2)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10703
	goto d
}
func Fn16918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, c, e, f, d, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d == 0 {
		goto c
	}
	g = m.T0[d].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	return g
a:
	return -1
b:
	e = m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, 0, l4, l5)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return e
	}
d:
	return 0
c:
	return 1
}
func Fn16919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, c, f, g, e, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if d != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if e == 0 {
		goto c
	}
	h = m.T0[e].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	return h
a:
	return -1
b:
	c = 0
	f = m.T0[d].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, c, c, c)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
d:
	return 0
c:
	return 1
}
func Fn16940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c int32
	if l0 == 0 {
		goto b
	}
	g = Fn16886(m, l0+24, l1, l2, l3, l4)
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
	Fn15026(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn15027(m, 8979965, 281, 9122118)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 11, 786690, b, b)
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
func Fn16946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, c int32
	_ = d
	b = -1
	d = Fn16787(m, l0, b, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if l1 != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+96))
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
	} else {
	}
	if l2 != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		*(*int32)(unsafe.Add(a, uint32(l2))) = g
	} else {
	}
	if l3 != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+104))
		*(*int32)(unsafe.Add(a, uint32(l3))) = h
	} else {
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if l4 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l4))) = c
	} else {
	}
	return c & 1
}
func Fn16948(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = Fn28009(m, v, w, h)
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
func Fn16972(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, i, j int32
	c = Fn16901(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	h = Fn16788(m, l0)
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
	Fn15026(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn15027(m, 8974116, 107, 8922841)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 11, 108, b, b)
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
func Fn16990(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, d, c, e, f int32
	a = Fn15906(m, 156, 8974116, 2914)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
c:
	return 0
a:
	return 0
b:
	*(*int32)(unsafe.Add(b, uint32(a)+148)) = l0
	if l1 == 0 {
		goto d
	}
	c = Fn15919(m, l1, 8974116, 2921)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+152)) = c
	if c != 0 {
		goto e
	}
	Fn15908(m, a, 8974116, 2923)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	goto c
d:
	return a
e:
	return a
}
func Fn17058(m *base.Module, l0 int32, l1 int32) {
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
	Fn14500(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn16527(m, e, 10497)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15908(m, g, 8986585, 126)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15908(m, b, 8986585, 127)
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
func Fn17070(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k int32
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14239(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn14151(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15665(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15908(m, i, 8974342, 91)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15908(m, b, 8974342, 92)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
b:
	return
a:
	return
}
func Fn17253(m *base.Module, l0 int32) {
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15910(m, d, e, 8976255, 52)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.T0[h].(func(*base.Module, int32))(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15910(m, l0, 416, 8976255, 54)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto d
	}
a:
	return
}
func Fn17259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn17273(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, h, c, i, j, k, l, n, f, o, g, d int32
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	e = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h == b {
		d = e
		goto b
	}
	c = Fn15125(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if c != 0 {
		goto c
	}
	f = b
d:
	Fn15126(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	d = g
b:
	return d
a:
	return 0
c:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = Fn15144(m, c, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		d = e
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = n
	goto d
}
func Fn17315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn17335(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, f, c, d, g, h, i, j, k, e int32
	a = Fn15906(m, 384, 8980091, 58)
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
func Fn17346(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, c, f, g, h, i, j, d int32
	a = Fn15906(m, 384, 8980091, 58)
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
func Fn17348(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, c, f, g, h, i, j, d int32
	a = Fn15906(m, 384, 8980091, 58)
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
func Fn17350(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, c, f, g, h, i, j, d int32
	a = Fn15906(m, 384, 8980091, 58)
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
func Fn17352(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, e, f, g, h, i, c int32
	a = Fn15906(m, 384, 8980091, 58)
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
func Fn17354(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, e, f, g, h, i, c int32
	a = Fn15906(m, 384, 8980091, 58)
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
func Fn17356(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, f, g, h, c, d, i, j, k, l, n, e int32
	a = Fn15906(m, 384, 8980091, 58)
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
func Fn17358(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, g, c, h, i, j, k, l, d int32
	a = Fn15906(m, 384, 8980091, 58)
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
func Fn17360(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, g, c, h, i, j, k, l, d int32
	a = Fn15906(m, 384, 8980091, 58)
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
func Fn17362(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, g, c, h, i, j, k, l, d int32
	a = Fn15906(m, 384, 8980091, 58)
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
func Fn17364(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, e, f, g, h, i, j, k, c int32
	a = Fn15906(m, 384, 8980091, 58)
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
func Fn17366(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, e, f, g, h, i, j, k, c int32
	a = Fn15906(m, 384, 8980091, 58)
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
func Fn17491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e int32
	if l2 == 12 {
		b = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l0)+616)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+292)) = b
		c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+620)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+296)) = c
		d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+624)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+300)) = d
		e = 1
	} else {
		e = 0
	}
	return e
}
func Fn17493(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, w, f, x, l, n, y, o, c, g, z, h, A, p, q int32
	var B, r, d, i, C, j, D, s, t, E, u, k, F, v int32
	b = l0
	e = 9202804
b:
	w = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	f = Fn15868(m, w)
	a = m.M
	x = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	l = Fn15868(m, x)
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
		k = 23628384
		goto a
	}
	c = l0
	g = 9191634
d:
	z = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	h = Fn15868(m, z)
	a = m.M
	A = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	p = Fn15868(m, A)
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
		k = 23628392
		goto a
	}
	d = l0
	i = 9187523
f:
	C = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	j = Fn15868(m, C)
	a = m.M
	D = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	s = Fn15868(m, D)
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
	k = 23628400
a:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	v = F
h:
	return v
}
func Fn17523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
			G = 11278
		} else {
			G = 11270
		}
		H = G
	} else {
		H = 11270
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
		Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
		o = h ^ Q ^ l ^ z
		c = 16
		b = 255
		R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(c)%32))&b)+uint32(_consts[136]))))
		f = 24
		S = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(f)%32)))+uint32(_consts[136]))))
		d = 8
		T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(d)%32))&b)+uint32(_consts[136]))))
		U = int32(*(*uint8)(unsafe.Add(a, uint32(o&b)+uint32(_consts[136]))))
		A = R<<(uint(c)%32) | S<<(uint(f)%32) | T<<(uint(d)%32) | U
		p = 13
		q = 23
		i = I ^ base.I32_rotl(A, p) ^ base.I32_rotl(A, q) ^ A
		*(*int32)(unsafe.Add(a, uint32(n))) = i
		K = 4
		V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137])))
		r = h ^ V ^ l ^ i
		W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(c)%32))&b)+uint32(_consts[136]))))
		X = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(f)%32)))+uint32(_consts[136]))))
		Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(d)%32))&b)+uint32(_consts[136]))))
		Z = int32(*(*uint8)(unsafe.Add(a, uint32(r&b)+uint32(_consts[136]))))
		B = W<<(uint(c)%32) | X<<(uint(f)%32) | Y<<(uint(d)%32) | Z
		s = base.I32_rotl(B, p) ^ base.I32_rotl(B, q) ^ z ^ B
		*(*int32)(unsafe.Add(a, uint32(n+K))) = s
		aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[138])))
		t = h ^ aa ^ i ^ s
		ab = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(c)%32))&b)+uint32(_consts[136]))))
		ac = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(f)%32)))+uint32(_consts[136]))))
		ad = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(d)%32))&b)+uint32(_consts[136]))))
		ae = int32(*(*uint8)(unsafe.Add(a, uint32(t&b)+uint32(_consts[136]))))
		C = ab<<(uint(c)%32) | ac<<(uint(f)%32) | ad<<(uint(d)%32) | ae
		D = base.I32_rotl(C, p) ^ base.I32_rotl(C, q) ^ l ^ C
		*(*int32)(unsafe.Add(a, uint32(n+d))) = D
		af = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[139])))
		u = i ^ af ^ s ^ D
		ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(c)%32))&b)+uint32(_consts[136]))))
		ah = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(f)%32)))+uint32(_consts[136]))))
		ai = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(d)%32))&b)+uint32(_consts[136]))))
		aj = int32(*(*uint8)(unsafe.Add(a, uint32(u&b)+uint32(_consts[136]))))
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
func Fn17553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, b, e, i, f, g, c, j, k, l, n, h, o, p, q int32
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto b
	}
	b = l0
	e = d
d:
	i = Fn28015(m, 8402082, e)
	a = m.M
	if i == 0 {
		goto e
	}
	f = b + 20
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g != 0 {
		b = f
		e = g
		goto d
	}
b:
	c = 0
f:
	if c == 0 {
		goto c
	}
	j = Fn15976(m, c, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto c
	}
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8980783, 194, 8531202)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 57, 104, h, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
c:
	p = Fn17598(m, l0, l1, 16, l2, l3, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return p
e:
	c = b
	goto f
a:
	return 0
}
func Fn17592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, e, c, f, g, h int32
	_, _ = e, f
	d = m.G0
	a = d - 96
	m.G0 = a
	base.MemoryFill(m, a+20, int32(0), int32(76))
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = -1009589776
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(b, uint32(a))) = -1167088121787636991
	e = Fn17586(m, a, l0, l1)
	b = m.M
	if l2 != 0 {
		goto b
	}
	c = 25704192
c:
	f = Fn17589(m, c, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15911(m, a, 96)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.G0 = a + 96
	return c
b:
	c = l2
	goto c
a:
	return 0
}
func Fn17642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c int32
	if uint32(l3) < uint32(l5) {
		goto b
	}
	g = Fn17640(m, l0, l1, l2, l4, l5)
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
	Fn15026(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn15027(m, 8981818, 397, 8607671)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 106, b, b)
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
func Fn17646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g = Fn17671(m, l1, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
b:
	return 1
c:
	Fn15026(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn15027(m, 8975947, 192, 8718061)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 57, 218, c, c)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return 0
	}
a:
	return 0
}
func Fn17657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g = Fn17667(m, l1, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
b:
	return 1
c:
	Fn15026(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn15027(m, 8975947, 193, 8718087)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 57, 218, c, c)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return 0
	}
a:
	return 0
}
func Fn17674(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, c, g, h, i, d, e int32
	b = Fn15906(m, 556, 8975451, 208)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	e = 0
c:
	return e
a:
	return 0
b:
	c = Fn15082(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 128
	if l0 == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = i
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	e = b
	goto c
d:
	Fn15908(m, b, 8975451, 212)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
e:
	d = 0
	goto f
}
func Fn17675(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+552)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	if d == 128 {
		goto a
	}
	c = 64
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+548)) = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+540))
	if e != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+540)) = 0
	g = Fn17676(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto e
	}
	return g
a:
	c = 32
	goto b
c:
	Fn15911(m, l0+20, 516)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto d
	}
e:
	return 0
}
func Fn17687(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, c, g, h, i, d, e int32
	b = Fn15906(m, 556, 8975451, 208)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	e = 0
c:
	return e
a:
	return 0
b:
	c = Fn15082(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 256
	if l0 == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = i
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	e = b
	goto c
d:
	Fn15908(m, b, 8975451, 212)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
e:
	d = 0
	goto f
}
func Fn17714(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn28015(m, 8532029, g)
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
	p = Fn17705(m, l0, n, o)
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
func Fn17852(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, c, b, d int32
	e = l1
	c = 1600 - l2<<1
	if uint32(c) <= 1351 {
		b = 0
		base.MemoryFill(m, l0, b, int32(200))
		*(*int32)(unsafe.Add(a, uint32(l0)+396)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+376)) = b
		*(*uint8)(unsafe.Add(a, uint32(l0)+380)) = uint8(e)
		d = 3
		*(*int32)(unsafe.Add(a, uint32(l0)+372)) = int32(uint32(l2) >> (uint(d) % 32))
		*(*int32)(unsafe.Add(a, uint32(l0)+368)) = int32(uint32(c) >> (uint(d) % 32))
	} else {
	}
	return
}
func Fn17853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, c, b, d int32
	e = l1
	c = 1600 - l2<<1
	if uint32(c) <= 1351 {
		b = 0
		base.MemoryFill(m, l0, b, int32(200))
		*(*int32)(unsafe.Add(a, uint32(l0)+396)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+376)) = b
		*(*uint8)(unsafe.Add(a, uint32(l0)+380)) = uint8(e)
		d = 3
		*(*int32)(unsafe.Add(a, uint32(l0)+368)) = int32(uint32(c) >> (uint(d) % 32))
		*(*int32)(unsafe.Add(a, uint32(l0)+372)) = int32(uint32(l3) >> (uint(d) % 32))
	} else {
	}
	return
}
func Fn17895(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, c, g, d int32
	var h int64
	a = Fn15906(m, 400, 8975901, 767)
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
		h = *(*int64)(unsafe.Add(b, _consts[140]))
		*(*int64)(unsafe.Add(b, uint32(a)+384)) = h
		g = *(*int32)(unsafe.Add(b, _consts[141]))
		*(*int32)(unsafe.Add(b, uint32(a)+392)) = g
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn17905(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, c, g, d int32
	var h int64
	a = Fn15906(m, 400, 8975901, 769)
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
		h = *(*int64)(unsafe.Add(b, _consts[140]))
		*(*int64)(unsafe.Add(b, uint32(a)+384)) = h
		g = *(*int32)(unsafe.Add(b, _consts[141]))
		*(*int32)(unsafe.Add(b, uint32(a)+392)) = g
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn17924(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	base.MemoryFill(m, l0+32, int32(0), int32(76))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = -5693941571891892659
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 1599121648331468988
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -2699338429197172009
	*(*int64)(unsafe.Add(a, uint32(l0))) = 5266030373879420527
	return 1
}
func Fn17948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, e, c, b, f, g, h, i, j, k, l, n, o int32
	_, _, _, _ = g, i, k, n
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+144))
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, b, f, int32(400))
	g = Fn17854(m, b, l2, 32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn17854(m, b, l3, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn17854(m, b, l4, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn17855(m, b, l5, c)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return 1
	}
a:
	return 0
}
func Fn17953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, e, c, b, f, g, h, i, j int32
	_, _, _ = g, h, i
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+144))
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, b, f, int32(112))
	g = Fn17779(m, b, l3, 22)
	a = m.M
	h = Fn17779(m, b, l2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	i = Fn17781(m, l4, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	return 1
}
func Fn17956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, e, c, b, f, g, h, i, j, k int32
	_, _, _, _ = g, h, i, j
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+144))
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, b, f, int32(112))
	g = Fn17779(m, b, l2, 22)
	a = m.M
	h = Fn17779(m, b, l3, c)
	a = m.M
	i = Fn17779(m, b, l4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	j = Fn17781(m, l5, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	return 1
}
func Fn17967(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	Fn15908(m, b, 8974506, 25)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	Fn15079(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	Fn15079(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	Fn15565(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+156)) = 0
	Fn15911(m, l0, 64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15908(m, l0, 8974506, 130)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto c
	}
a:
	return
}
func Fn17995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, i, j, k, l, n, d int32
	c = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	if l3 == c {
		d = c
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+52))
	i = Fn16360(m, f, b, 32, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i <= 0 {
		d = c
		goto b
	}
	k = Fn17992(m, l0, l1, l2, b, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15911(m, b, 32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = k
b:
	m.G0 = b + 32
	return d
a:
	return 0
}
func Fn18104(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = Fn16461(m, l0)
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
func Fn18116(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn18136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var g, a, d, e, h, i, j, k, f, c int32
	g = m.G0
	a = g - 16
	m.G0 = a
	d = -1
	if l3 == 0 {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l3)))
	if e == 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	i = m.T0[e].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, a+12, 0, h)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if i != 0 {
		goto c
	}
	f = -1
d:
	c = f
a:
	m.G0 = a + 16
	return c
b:
	return 0
c:
	f = k
	goto d
}
func Fn18477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17133(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn18478(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14297(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn15026(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8976417, 709, 8855982)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17133(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn18478(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14297(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn15026(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8976417, 710, 8855764)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17133(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn18483(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14297(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn15026(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8976417, 716, 8856180)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17133(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn18483(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14297(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn15026(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8976417, 718, 8856414)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17133(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn18487(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14297(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn15026(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8976417, 721, 8856246)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17133(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn18487(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14297(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn15026(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8976417, 722, 8856306)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17133(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn18487(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14297(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn15026(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8976417, 723, 8856227)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17133(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn18487(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14297(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn15026(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8976417, 724, 8856289)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17133(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn18541(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14297(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn15026(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8976417, 728, 8856430)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17133(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn18541(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14297(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn15026(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8976417, 729, 8856266)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17133(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn18541(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14297(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn15026(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8976417, 730, 8856390)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17133(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn18501(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14297(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn15026(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8976417, 732, 8856195)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17133(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn18501(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14297(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn15026(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8976417, 733, 8855780)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17133(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn18540(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14297(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn15026(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8976417, 736, 8856368)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17133(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn18540(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14297(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn15026(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8976417, 737, 8856346)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17133(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn18540(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14297(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn15026(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8976417, 738, 8856324)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17133(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn17974(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14297(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn15026(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8976417, 742, 8855830)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17133(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn17974(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14297(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn15026(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8976417, 743, 8856028)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17133(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn17974(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14297(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn15026(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8976417, 744, 8855952)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17133(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn17974(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14297(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn15026(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8976417, 745, 8856150)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17133(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn17974(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14297(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn15026(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8976417, 746, 8855891)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17133(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn17974(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14297(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn15026(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8976417, 747, 8856089)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17133(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn17974(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14297(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn15026(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8976417, 748, 8855799)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17133(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn17974(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14297(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn15026(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8976417, 749, 8855997)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17133(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn17974(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14297(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn15026(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8976417, 750, 8855921)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17133(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn17974(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14297(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn15026(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8976417, 751, 8856119)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17133(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn17974(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14297(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn15026(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8976417, 752, 8855860)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, b, e, a, f, g, h, i, j int32
	_ = i
	if l3 != 0 {
		goto b
	}
	a = Fn17133(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn17974(m, a, l2, l4)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn14297(m, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return g
b:
	Fn15026(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8976417, 753, 8856058)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 524550, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
}
func Fn18548(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn15908(m, b, 8984431, 289)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15243(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15243(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15079(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15910(m, j, k, 8984431, 293)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15908(m, l0, 8984431, 295)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
a:
	return
}
func Fn18671(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, f, d, a, g, e int32
	c = 0
	if l0 == c {
		d = 0
	} else {
		f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		d = f
	}
	a = Fn15906(m, 64, 8976763, 68)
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
func Fn18802(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, c, d, g int32
	var h int64
	b = Fn15906(m, 12, 8981710, 126)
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
	h = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = d + 1
	if 0 < d {
		goto e
	}
	Fn15908(m, b, 8981710, 132)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto c
d:
	return b
e:
	return b
}
func Fn18818(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Fn15908(m, b, 8977421, 872)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn15908(m, d, 8977421, 873)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15910(m, f, g, 8977421, 874)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15908(m, l0, 8977421, 875)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto c
	}
a:
	return
}
func Fn18828(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn15276(m, l0, l2)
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
	h = Fn15277(m, l0, l2, l1&1)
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
func Fn18847(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn15908(m, b, 8977656, 713)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn15908(m, d, 8977656, 714)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15910(m, f, g, 8977656, 715)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15908(m, l0, 8977656, 716)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto c
	}
a:
	return
}
func Fn18854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn15327(m, l0, l2)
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
	h = Fn15334(m, l0, l2, l1&1)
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
func Fn18904(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.M
	var b, h, c, d, e, f, i, a int32
	b = 0
	if l0 == b {
		a = b
		goto a
	}
	if l1&2 != 0 {
		goto c
	}
	f = 1
	if l1&f == 0 {
		a = f
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(g, uint32(l0)+68))
	a = base.B2i32(i != 0)
a:
	return a
c:
	h = int32(*(*uint8)(unsafe.Add(g, uint32(l0)+8)))
	c = 1
	d = h & c
	if l1&c == 0 {
		a = d
		goto a
	}
	e = 0
	if d == e {
		a = e
		goto a
	}
	goto b
	goto b
}
func Fn18994(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, f, e, g, h, i, a int32
	c = 0
	if l0 == c {
		a = c
		goto a
	}
	d = l1 & 3
	switch d {
	case 0:
		a = 1
		goto a
	default:
	case 2:
		goto b
	}
	e = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if g == e {
		a = e
		goto a
	}
	if d != 3 {
		a = 1
		goto a
	}
	h = Fn18995(m, l0, 1)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	a = h
a:
	return a
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	return base.B2i32(f != 0)
c:
	return 0
}
func Fn19135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, c, d, h, i, j, k, b, l, n, e int32
	f = Fn19136(m, l0, l3)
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
	l = Fn19130(m, c, b, b, b)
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
	i = Fn19130(m, c, l1, l2, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn17135(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return i
}
func Fn19142(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, i, d int32
	b = Fn15906(m, 16, 8975633, 72)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	d = 0
c:
	return d
a:
	return 0
b:
	c = Fn15125(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		d = b
		goto c
	}
	Fn15126(m, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn17135(m, b+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15908(m, b, 8975633, 61)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
}
func Fn19257(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c int32
	b = Fn15906(m, 144, 8988118, 329)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if b == 0 {
		return 0
	}
	c = 2147483647
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = 9223372034707292159
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 65536
	return 1
}
func Fn19266(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d != 1 {
		return 0
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	Fn15911(m, c+16, 64)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn15911(m, c+80, 64)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
	}
c:
	return 1
a:
	return 0
	goto c
}
func Fn19272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, c, f, b, g int32
	if l1 != 0 {
		goto b
	}
	b = Fn15906(m, 8, 8987716, 57)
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
	Fn15026(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn15027(m, 8987716, 53, 8425242)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 57, 229, c, c)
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
func Fn19289(m *base.Module, l0 int32) int32 {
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
	e = Fn16108(m)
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
	Fn15026(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15027(m, 8984691, 289, 8761457)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 57, 180, d, d)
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
func Fn19314(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	Fn15083(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	Fn15079(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	Fn15908(m, f, 8985062, 630)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15908(m, h, 8985062, 631)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15322(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15908(m, l0, 8985062, 633)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
}
func Fn19647(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	Fn15083(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	Fn15079(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+324)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn14824(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15908(m, h, 8985108, 348)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	Fn15908(m, j, 8985108, 349)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15908(m, l0, 8985108, 350)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
}
func Fn19670(m *base.Module, l0 int32) int32 {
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
	i = Fn14304(m, h, 10, c, c)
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
	l = Fn14315(m, k)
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
func Fn19813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn19856(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, d, e, f, b, g, c int32
	if 268435456 <= uint32(l2) {
		a = l1
		d = l2
		for {
			Fn19857(m, l0, a, -2147483648)
			e = 268435456
			f = a + e
			b = d - e
			if 268435455 < uint32(b) {
				a = f
				d = b
				continue
			}
			break
			break
		}
		g = f
		c = b
	} else {
		g = l1
		c = l2
	}
	if c != 0 {
		Fn19857(m, l0, g, c<<3)
	} else {
	}
	return 1
}
func Fn19909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn19830(m, l2, l1, l3, f, l0+32, b+12, int32(uint32(g)>>(uint(c)%32))&c, h)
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
func Fn19910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn19832(m, l2, l1, l3, f, l0+32, int32(uint32(g)>>(uint(c)%32))&c, h)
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
func Fn20075(m *base.Module, l0 int32, l1 int32) int32 {
	var b, f, c, g, h, i, j, a, d int32
	var e int64
	b = 0
	if l1 == b {
		d = b
		goto a
	}
	f = Fn28022(m, l1)
	c = f + 1
	e = base.I64_extend_i32_u(c)
	if l0 != 0 {
		goto b
	}
	i = Fn19930(m, e)
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	a = i
d:
	if a == 0 {
		d = b
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	d = a
a:
	return d
b:
	g = Fn19943(m, l0, e)
	h = m.ExcPending
	if h == 0 {
		a = g
		goto d
	}
c:
	return 0
e:
	base.MemoryCopy(m, a, l1, c)
	goto f
}
func Fn20094(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, f, g, b, h, i, j int32
	var e int64
	d = l1 - 1
	c = Fn20092(m, l0, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
c:
	return c
a:
	return 0
b:
	e = base.I64_extend_i32_s(l2)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	b = g + d*40
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if h&144 == 0 {
		j = 4
		*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(j)
		*(*int64)(unsafe.Add(a, uint32(b))) = e
		goto c
	}
	Fn19987(m, b, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return c
}
func Fn20135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn20140(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if c != 0 {
		b = c
		goto a
	}
	i = Fn20137(m, l0, l1, l2, l3, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	b = i
a:
	return b
c:
	e = Fn20137(m, l0, l1, l2, l3, 0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return e
	}
b:
	return 0
}
func Fn20236(m *base.Module, l0 int32) {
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
func Fn20245(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var f, b, g, h, d, i, c, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = m.T0[h].(func(*base.Module, int32, int32, int32, int64) int32)(m, l0, b+12, 4, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	if d == 0 {
		c = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = 8
		*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32((c^base.I32_rotr(c, int32(16)))&-16711936)>>(uint(e)%32)) ^ base.I32_rotr(c, e)
	} else {
	}
	m.G0 = b + 16
	return d
}
func Fn20246(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = Fn20008(m, a, l1, l2, 1)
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
func Fn20277(m *base.Module, l0 int32) {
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
	Fn19977(m, b)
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
func Fn20310(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g int32
	var h, i int64
a:
	Fn19989(m, l0)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto b
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if c&144 != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if e&32 == 0 {
		goto c
	}
d:
	return
b:
	return
c:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	g = f&36863 | l2
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(g)
	goto d
}
func Fn20315(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, i, j, f, b, g, k, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 3 <= uint32(d) {
		goto a
	}
	f = d
b:
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	if f == b {
		h = b
		goto c
	}
	g = b
d:
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(k)
	h = g
c:
	return h
a:
	e = Fn20140(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	if e != 0 {
		goto f
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	f = j
	goto b
e:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	g = e
	goto d
}
func Fn20472(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, c, e int64
	var f, g int32
	d = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	b = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	c = base.I64_extend_i32_u(l2)
	if uint64(d) <= uint64(b+c) {
		Fn20444(m, l0, l1, l2)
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
func Fn20509(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d int32
	a = Fn19943(m, l0, 72)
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
	Fn19924(m, l0, l1)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return a
}
func Fn20587(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn19984(m, f, 9254030, b)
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
func Fn20946(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	f = Fn20083(m, l0, 24)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		b = f
		goto c
	}
	return
}
func Fn20956(m *base.Module, l0 int32) {
	a := m.M
	var c, e, f, g, h, b, d, i, j, k int32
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
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto a
	}
	Fn20073(m, l0, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn20047(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
a:
	return
c:
	f = Fn20083(m, l0, 8)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		b = f
		goto d
	}
b:
	return
}
func Fn20958(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn20047(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
a:
	return
b:
	f = Fn20083(m, l0, 8)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		b = f
		goto c
	}
d:
	return
}
func Fn20960(m *base.Module, l0 int32) {
	a := m.M
	var c, e, f, g, h, b, d, i, j, k int32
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
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == 0 {
		goto a
	}
	Fn20073(m, l0, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn20047(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
a:
	return
c:
	f = Fn20083(m, l0, 0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		b = f
		goto d
	}
b:
	return
}
func Fn20961(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = Fn20059(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if d != 0 {
		goto a
	}
	Fn20064(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	return
c:
	f = Fn20083(m, l0, 16)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		b = f
		goto d
	}
b:
	return
}
func Fn20962(m *base.Module, l0 int32) {
	a := m.M
	var c, e, f, g, h, b, d, i, j, k int32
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
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == 0 {
		goto a
	}
	Fn20073(m, l0, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn20047(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
a:
	return
c:
	f = Fn20083(m, l0, 16)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		b = f
		goto d
	}
b:
	return
}
func Fn21008(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, a, c, f, d int32
	e = m.G0
	a = e - 16
	m.G0 = a
	c = Fn28044(m, l0+8)
	b = m.M
	if c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = l0
	Fn19918(m, 7, 8397379, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = 0
c:
	m.G0 = a + 16
	return d
a:
	*(*int64)(unsafe.Add(b, uint32(c))) = base.I64_extend_i32_s(l0)
	d = c + 8
	goto c
b:
	return 0
}
func Fn21012(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = 0
	base.MemoryFill(m, int32(25704784), b, int32(100))
	*(*int32)(unsafe.Add(a, _consts[142])) = 1
	*(*int32)(unsafe.Add(a, _consts[143])) = 10
	c = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, _consts[145])) = base.B2i32(c == b)
	e = *(*int32)(unsafe.Add(a, _consts[146]))
	if c != 0 {
		d = b
	} else {
		d = e
	}
	*(*int32)(unsafe.Add(a, _consts[147])) = d
	return 0
}
func Fn21035(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
			i = Fn28015(m, h, 8581660)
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
func Fn21075(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = Fn19973(m, e, 0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		b = j
		goto a
	}
	return 0
}
func Fn21139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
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
	i = Fn21147(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = i
	goto d
}
func Fn21140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var g, h, b, i, c, j, d, k, e, f, l int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = m.T0[i].(func(*base.Module, int32, int32, int32, int64) int32)(m, l0, b, l2, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		e = c
		goto b
	}
	d = Fn21148(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d != 0 {
		e = d
		goto b
	}
	f = 0
d:
	l = m.G0
	m.G0 = l + 32
	return f
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	f = e
	goto d
a:
	return 0
}
func Fn21261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.M
	var c, a, d, e, f, g int32
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l7
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0 + 20
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	f = m.T0[e].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, d, a+4, l2, l3, l4, l5, l6, 14212)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	m.G0 = a + 16
	return f
}
func Fn21340(m *base.Module, l0 int32) {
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
func Fn21366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn21367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = Fn21350(m, l2, a+8, l3)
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
func Fn21368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn21377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	if g == 14583 {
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
func Fn21381(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn21383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, c int32
	d = m.G0
	b = d - 16
	m.G0 = b
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+52))
	g = m.T0[f].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, 8, b+12, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(base.B2i32(i != 0))
	c = g
c:
	m.G0 = b + 16
	return c
a:
	c = 48
	goto c
b:
	return 0
}
func Fn21389(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, e, b, h, f, i, j, k, l, c int32
	d = 0
	if 1 < uint32(l1) {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(g+l1<<2)+192))
	if e == 0 {
		c = d
		goto a
	}
	b = e
b:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if h&1 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+28))
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, b, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	c = k
a:
	return c
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f != 0 {
		b = f
		goto b
	}
	c = d
	goto a
d:
	return 0
}
func Fn21396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, e, f, d int32
	if uint32(l1) <= 1 {
		goto b
	}
	d = 43
c:
	return d
b:
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b+l1<<2)+200))
	if c == 0 {
		goto a
	}
	e = m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	return e
a:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	d = 2
	goto c
d:
	return 0
}
func Fn21397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, c, e, f, d int32
	if uint32(l1) <= 1 {
		goto b
	}
	d = 43
c:
	return d
b:
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b+l1<<2)+208))
	if c == 0 {
		goto a
	}
	e = m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	return e
a:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	d = 2
	goto c
d:
	return 0
}
func Fn21453(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, e, c, j, f, g, d, k int32
	if l0 == 0 {
		goto a
	}
	switch l1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
a:
	return
f:
	b = 0
	if l0 == b {
		d = b
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if e == 0 {
		d = b
		goto b
	}
	c = e
g:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if f&7 == 0 {
		goto h
	}
c:
	d = int32(uint32(f&4) >> 2)
b:
	if d != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+440)) = k | 4
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+440)) = i | 4
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+440)) = h & -5
	return
h:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g != 0 {
		c = g
		goto g
	}
	goto c
	goto c
}
func Fn21476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn21473(m, l0, l1, l2, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	b = d
a:
	return b
c:
	g = Fn21478(m, l2, l1, l3+8)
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
func Fn21486(m *base.Module) int32 {
	a := m.M
	var g, b, h, c, d, e, f int32
	g = *(*int32)(unsafe.Add(a, _consts[148]))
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
func Fn21503(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn21603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var e, f, a, b, g, h, i, c int32
	e = 0
	f = m.G0
	a = f - 16
	m.G0 = a
	*(*uint8)(unsafe.Add(d, uint32(a)+11)) = uint8(e)
	b = Fn21604(m, l0, l1, l2, a+11, e, a+12)
	d = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if l3 == 0 {
		c = b
		goto b
	}
	if b != 0 {
		c = b
		goto b
	}
	h = Fn21886(m, l0, 129, a+11, 0)
	d = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = h
b:
	m.G0 = a + 16
	return c
a:
	return 0
}
func Fn21607(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[c].(func(*base.Module, int32))(m, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	f = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[f].(func(*base.Module, int32))(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	i = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[i].(func(*base.Module, int32))(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn21579(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn21579(m, l0+28)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[n].(func(*base.Module, int32))(m, l0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto c
	}
a:
	return
}
func Fn21625(m *base.Module, l0 int32) {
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
	Fn22181(m, b, e+36)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[149]))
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
func Fn21647(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	c := m.M
	var d, e, b int32
	var f, a, g int64
	switch l2 - 1 {
	case 0:
		d = 80
		goto a
	case 1:
		goto c
	default:
		a = l1
	}
d:
	e = 1
	if a < 0 {
		b = e
		goto b
	}
	g = *(*int64)(unsafe.Add(c, uint32(l0)+64))
	if g < a {
		b = e
		goto b
	}
	*(*int64)(unsafe.Add(c, uint32(l0)+80)) = a
	b = 0
b:
	return b
a:
	f = *(*int64)(unsafe.Add(c, uint32(l0+d)))
	a = f + l1
	goto d
c:
	d = 64
	goto a
}
func Fn21648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, e, f int64
	var c, g, a int32
	d = *(*int64)(unsafe.Add(b, uint32(l3)+64))
	e = *(*int64)(unsafe.Add(b, uint32(l3)+80))
	c = base.I32_wrap_i64(d - e)
	if l2 == 0 {
		return -2
	}
	if c == 0 {
		return 0
	}
	g = *(*int32)(unsafe.Add(b, uint32(l3)+16))
	f = *(*int64)(unsafe.Add(b, uint32(l3)+80))
	if uint32(c) < uint32(l2) {
		a = c
	} else {
		a = l2
	}
	if a != 0 {
		base.MemoryCopy(m, l0, g+base.I32_wrap_i64(f), a)
	} else {
	}
	return a
}
func Fn21649(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, h, i, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l1 != 0 {
		goto b
	}
	if l2 != 0 {
		goto b
	}
	if b != 0 {
		d = b
		goto a
	}
	return 0
a:
	h = Fn27974(m, d, l1, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	if h != 0 {
		goto d
	}
	e = 0
e:
	return e
b:
	if b != 0 {
		d = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = Fn27962(m, f, 8992232)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	if c != 0 {
		d = c
		goto a
	}
	return 1
c:
	return 0
d:
	e = 2
	goto e
}
func Fn21650(m *base.Module, l0 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[149]))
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
	e = Fn27952(m, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		goto c
	}
d:
	return
}
func Fn21656(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, d int32
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&1 != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l1
	return 0
a:
	return 43
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l1 != c {
		goto d
	}
	d = b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d & -2
	goto c
d:
	Fn21936(m, c)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		d = f
		goto e
	}
	return 0
}
func Fn21657(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, d, i, e, j, c int32
	b = 0
	if l0 == b {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	g = *(*int32)(unsafe.Add(a, _consts[149]))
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
	i = *(*int32)(unsafe.Add(a, _consts[150]))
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
func Fn21658(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, d, i, e, j, c int32
	b = 0
	if l0 == b {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	g = *(*int32)(unsafe.Add(a, _consts[149]))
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
	i = *(*int32)(unsafe.Add(a, _consts[150]))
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
func Fn21659(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, d, i, e, j, c int32
	b = 0
	if l0 == b {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	g = *(*int32)(unsafe.Add(a, _consts[149]))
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
	i = *(*int32)(unsafe.Add(a, _consts[150]))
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
func Fn21684(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, e, a, f, g, h, i, j, k, d int32
	_ = f
	c = 0
	e = m.G0
	a = e - 16
	m.G0 = a
	*(*uint8)(unsafe.Add(b, uint32(a)+12)) = uint8(c)
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	f = Fn21681(m, a+8, 14707, l1, l2)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(a)+12)))
	if h != 0 {
		goto b
	}
	d = c
c:
	m.G0 = a + 16
	return d
a:
	return 0
b:
	i = *(*int32)(unsafe.Add(b, uint32(a)+8))
	Fn21972(m, i)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*int8)(unsafe.Add(b, uint32(a)+12)))
	d = k
	goto c
}
func Fn21685(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, h, a, c, i, d, j, e, f int32
	g = l0
	h = m.G0
	a = h - 16
	m.G0 = a
	*(*uint8)(unsafe.Add(b, uint32(a)+15)) = uint8(g)
	c = 1
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = Fn22169(m, i, a+15, c)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	if d == 0 {
		f = 0
	} else {
		if d == 100 {
			e = 2
		} else {
			e = 1
		}
		*(*uint8)(unsafe.Add(b, uint32(l1)+4)) = uint8(e)
		f = c
	}
	m.G0 = a + 16
	return f
}
func Fn21763(m *base.Module, l0 int32) {
	a := m.M
	var b int64
	var c, d int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+1088)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+1200)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+1096)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+1192)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+1520)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+1544)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+1296)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+1552)) = b
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	d = c & 249
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(d)
	return
}
func Fn21776(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var c, l, b, n, o, p, q, r, g, d, h, i int32
	var s, t, j, u, v, e, w, x, f, y, z, k int64
	_ = q
	if l1 == 0 {
		goto c
	}
	d = l1
d:
	switch l2 - 1 {
	case 0:
		h = 1320
		goto a
	case 1:
		goto e
	default:
		k = 0
	}
f:
	return k
c:
	c = l0 + 1056
	l = m.G0
	b = l - 32
	m.G0 = b
	n = Fn27772(m, 24459136, b+16)
	a = m.M
	if n == 0 {
		goto g
	}
	q = Fn27771(m, b)
	a = m.M
	t = *(*int64)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = t
	g = r
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	m.G0 = b + 32
	d = c
	goto d
g:
	s = *(*int64)(unsafe.Add(a, uint32(b)+16))
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p = base.I32_div_s(o, int32(1000))
	j = s
	g = p
	goto h
a:
	i = l0 + 1072
	u = *(*int64)(unsafe.Add(a, uint32(d)))
	v = *(*int64)(unsafe.Add(a, uint32(i)))
	e = u - v
	if 9223372036853 < e {
		goto i
	}
	if e < -9223372036853 {
		goto j
	}
	w = int64(*(*int32)(unsafe.Add(a, uint32(d)+8)))
	x = int64(*(*int32)(unsafe.Add(a, uint32(i)+8)))
	f = w + e*1000000 - x
b:
	y = *(*int64)(unsafe.Add(a, uint32(l0+h)))
	z = base.I64_div_s(f-y, int64(1000))
	k = z
	goto f
e:
	h = 1328
	goto a
i:
	f = 9223372036854775807
	goto b
j:
	f = int64(-9223372036854775807 - 1)
	goto b
}
func Fn21778(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, i, j, c, d, k int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[148]))
	b = m.T0[g].(func(*base.Module, int32, int32) int32)(m, 1, 16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	i = Fn21538(m, l0, 8394652, b, 14722)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto d
	}
	c = 0
e:
	d = c
f:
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
	d = 27
	goto f
d:
	c = 27
	goto e
}
func Fn21843(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var c, i, j, k, d, l, n, e, f, o, g, p, b int64
	var q, h int32
	c = 0
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if q&1 != 0 {
		b = c
	} else {
		i = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		if i == 0 {
			b = c
		} else {
			h = l0 + 56
			j = *(*int64)(unsafe.Add(a, uint32(l1)))
			k = *(*int64)(unsafe.Add(a, uint32(h)))
			d = j - k
			if 9223372036853 < d {
				e = 9223372036854775807
			} else {
				if d < -9223372036853 {
					e = int64(-9223372036854775807 - 1)
				} else {
					l = int64(*(*int32)(unsafe.Add(a, uint32(l1)+8)))
					n = int64(*(*int32)(unsafe.Add(a, uint32(h)+8)))
					e = l + d*1000000 - n
				}
			}
			f = *(*int64)(unsafe.Add(a, uint32(l0)+32))
			o = *(*int64)(unsafe.Add(a, uint32(l0)+48))
			g = e + o
			if f <= g {
				b = c
			} else {
				p = base.I64_div_u_s(f-g+999, int64(1000))
				b = p
			}
		}
	}
	return b
}
func Fn21852(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, g, h, e, i, j, c, k, l, f, n, o, b int32
	d = 0
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+277)))
	if g&2 != 0 {
		b = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1112)+72)))
	if h&1 != 0 {
		b = d
		goto a
	}
	e = 1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+199)))
	if i&2 != 0 {
		b = e
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if j&4 != 0 {
		goto b
	}
c:
	n = Fn21964(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	b = n
a:
	return b
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0+212)))
	if c == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = base.B2i32(uint32(l) <= uint32(k))
f:
	if f == 0 {
		b = e
		goto a
	}
	goto c
e:
	f = 1
	goto f
d:
	return 0
}
func Fn21861(m *base.Module, l0 int32) {
	a := m.M
	var b, h, i, c, e, f, g, d, j int32
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l0)))
		c = i
		e = b
		for {
			*(*int32)(unsafe.Add(a, uint32(c))) = -1
			f = e + 1
			g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			if uint32(f) < uint32(g) {
				c = c + 4
				e = f
				continue
			}
			break
			break
		}
		d = g
	} else {
		d = b
	}
	if d != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		base.MemoryFill(m, j, int32(0), d)
	} else {
	}
	return
}
func Fn21866(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, b, c, i, e, j, k, f, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto b
	}
c:
	g = 0
d:
	return g
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = h
	c = 0
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if l1 == i {
		goto f
	}
a:
	f = c + 1
	if d != f {
		b = b + 4
		c = f
		goto e
	}
	goto c
f:
	e = 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j+c))))
	if k&e != 0 {
		g = e
		goto d
	}
	goto a
	goto a
}
func Fn21867(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, b, c, g, h, i, e int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto b
	}
a:
	return 0
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = f
	c = 0
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g != l1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h+c))))
	if i&2 != 0 {
		return 1
	}
d:
	e = c + 1
	if d != e {
		b = b + 4
		c = e
		goto c
	}
	goto a
	goto a
}
func Fn21922(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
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
func Fn21933(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, d, c, e, f int32
	g = *(*int32)(unsafe.Add(a, _consts[151]))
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
func Fn21938(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	j = m.G0
	m.G0 = j + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn21754(m, b+36)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn21625(m, b+40)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn21339(m, b+4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[h].(func(*base.Module, int32))(m, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto d
	}
a:
	return
}
func Fn21949(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	g = int32(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[152]))))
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
func Fn21950(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	g = int32(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[153]))))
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
func Fn21958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[152]))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[152]))))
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
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[152]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[152]))))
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
func Fn21965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, b, i, e, c, f, d int32
	var j int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = int32(*(*int8)(unsafe.Add(a, uint32(g)+453)))
	b = Fn21397(m, l0, h, l1, l2, l3, l4)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if b != 0 {
		goto c
	}
	c = 0
	f = *(*int32)(unsafe.Add(a, uint32(l4)))
	if f == c {
		d = c
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(l0)+2208))
	*(*int64)(unsafe.Add(a, uint32(l0)+2208)) = j + base.I64_extend_i32_u(f)
	d = c
a:
	return d
b:
	return 0
c:
	if b != 81 {
		d = b
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = e
	return e
}
func Fn21989(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, e, b, f, g, c int32
	var h int64
	a = 0
	if l0 == a {
		c = a
		goto a
	}
	e = l1 & -256
	b = l0
b:
	f = *(*int32)(unsafe.Add(d, uint32(b)+40))
	if e != f {
		goto c
	}
	h = *(*int64)(unsafe.Add(d, uint32(b+int32(uint32(l1)>>3)&24)+8))
	c = base.I32_wrap_i64(int64(uint64(h)>>(uint(base.I64_extend_i32_u(l1))%64))) & 1
a:
	return c
c:
	if uint32(e) < uint32(f) {
		c = a
		goto a
	}
	g = *(*int32)(unsafe.Add(d, uint32(b)))
	if g != 0 {
		b = g
		goto b
	}
	c = a
	goto a
}
func Fn22036(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, d, e, f, g, h, i, j, k, l, b, c int32
	a = Fn15082(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	e = Fn15089(m, a, 23440668)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	h = Fn15090(m, a, l1, l2)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn15092(m, a, l0, 0)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15083(m, a)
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
	Fn15083(m, a)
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
func Fn22041(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn21683(m, b, 3, 8421946, a)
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
func Fn22052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j int64
	var k, e, l, n, o, p int32
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if f != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if k == 0 {
		return 0
	}
b:
	e = l1 + 8
	g = *(*int64)(unsafe.Add(a, uint32(l0)))
	h = *(*int64)(unsafe.Add(a, uint32(e)))
	b = g - h
	if 9223372036854774 < b {
		goto c
	}
	if b < -9223372036854774 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	o = base.I32_div_s(l-n, int32(1000))
	c = base.I64_extend_i32_s(o) + b*1000
a:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = c << (uint(base.I64_extend_i32_u(base.B2i32(p == 0))) % 64)
	i = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if i <= d {
		goto e
	}
	j = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if j < d {
		goto f
	}
g:
	return 0
c:
	c = 9223372036854775807
	goto a
d:
	c = int64(-9223372036854775807 - 1)
	goto a
e:
	return 1
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d
	goto g
}
func Fn22060(m *base.Module, l0 int32) {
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
	Fn21426(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[h].(func(*base.Module, int32))(m, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto c
	}
d:
	return
}
func Fn22080(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[g].(func(*base.Module, int32))(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[149]))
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
	Fn16925(m, b)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto d
	}
a:
	return
}
func Fn22100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	switch l1 - 2 {
	case 0:
		goto a
	default:
	case 6:
		goto b
	case 7:
		goto c
	case 9, 10:
		b = 1
		goto d
	}
	b = 0
d:
	return b
a:
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e)+124)))
	return f & 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2
	return 1
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	return d
}
func Fn22106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, d, e, f, g, h, i, b, j, k, c, l int32
	a = Fn15082(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	e = Fn15089(m, a, 23440444)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	h = Fn15090(m, a, l0, l1)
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
	Fn15083(m, a)
	l = m.ExcPending
	if l == 0 {
		return c
	}
a:
	return 0
c:
	return 27
d:
	Fn15083(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 2
e:
	b = 0
	j = Fn15092(m, a, l2, b)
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
func Fn22122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		e = *(*int32)(unsafe.Add(a, uint32(b)+36))
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		g = *(*int32)(unsafe.Add(a, uint32(f)+48))
		h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
		a = m.M
		i = m.ExcPending
		if i != 0 {
			return 0
		}
		j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(j)+36)) = e
		k = m.G0
		m.G0 = k + 32
		return h
	}
}
func Fn22180(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, e, f, c int32
	if l1 == -1 {
		return 0
	}
	d = *(*int32)(unsafe.Add(b, _consts[151]))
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
func Fn22209(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = l1 + 23811207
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
func Fn22227(m *base.Module, l0 int32, l1 int32) int32 {
	var a float64
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	a = base.F64_floor(base.F64_add(base.F64_div(base.F64_div(float64(1e+15), base.F64_convert_i32_s(l0)), base.F64_convert_i32_s(l1)), float64(0.5)))
	if base.F64_le(a, float64(2.147483647e+09)) == 0 {
		goto a
	}
	if base.F64_ge(a, float64(-2.147483648e+09)) != 0 {
		return base.I32_trunc_sat_f64_s(a)
	}
a:
	return 0
}
func Fn22228(m *base.Module, l0 int32, l1 int32) int32 {
	var a, c float64
	var b int32
	if uint32(l0-1) <= 253 {
		a = float64(255)
		c = Fn27915(m, base.F64_div(base.F64_convert_i32_u(l0), a), base.F64_mul(base.F64_convert_i32_s(l1), float64(1e-05)))
		b = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(c, a), float64(0.5))))
	} else {
		b = l0
	}
	return b & 255
}
func Fn22239(m *base.Module, l0 int32, l1 int32) {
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
	Fn22235(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto f
	}
b:
	m.G0 = b + 224
	return
g:
	Fn22235(m, l1)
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
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i&15)+uint32(_consts[154]))))
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(J)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>28))+uint32(_consts[154]))))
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
	O = int32(*(*uint8)(unsafe.Add(a, uint32(o&w)+uint32(_consts[154]))))
	*(*uint8)(unsafe.Add(a, uint32(j+2))) = uint8(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>20)&w)+uint32(_consts[154]))))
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
	S = int32(*(*uint8)(unsafe.Add(a, uint32(p&y)+uint32(_consts[154]))))
	*(*uint8)(unsafe.Add(a, uint32(k+2))) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>12)&y)+uint32(_consts[154]))))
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
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c&A)+uint32(_consts[154]))))
	*(*uint8)(unsafe.Add(a, uint32(l+2))) = uint8(W)
	B = 4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>(uint(B)%32))&A)+uint32(_consts[154]))))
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
func Fn22248(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, f, a, g int32
	if l0 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+756))
	if c != 0 {
		goto b
	}
	f = Fn28044(m, l1)
	b = m.M
	a = f
c:
	if a != 0 {
		goto d
	}
	Fn22232(m, l0, 8397365)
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
func Fn22320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e int32
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = l1
	if l3 != 0 {
		goto b
	}
	b = 14901
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = b
	if l2 != 0 {
		goto d
	}
	c = 14902
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = 0
	Fn22234(m, l0, 8803075)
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
func Fn22659(m *base.Module, l0 int32) {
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
func Fn22732(m *base.Module, l0 int32) int32 {
	a := m.M
	base.MemoryFill(m, l0+20, int32(0), int32(112))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 129
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 23816128
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 15435
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 15436
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15437
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 15438
	*(*int32)(unsafe.Add(a, uint32(l0))) = 15439
	return l0
}
func Fn22869(m *base.Module) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[155]))
	if b != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[156])) = 0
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
		*(*int32)(unsafe.Add(a, _consts[155])) = 0
		goto c
	}
	return 0
}
func Fn22876(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn22880(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	if l1 != 0 {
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
	b = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if b != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = l1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	i = h & 253
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(i)
	goto c
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto e
	}
	return
}
func Fn22941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, i, d, e, f, g, j, h, k, b int32
	c = 0
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c < i {
		b = c
		goto a
	}
	d = int32(*(*int8)(unsafe.Add(a, uint32(l0)+123)))
	if d == 0 {
		goto b
	}
	e = int32(*(*int8)(unsafe.Add(a, uint32(l0)+102)))
	f = 0
	if f < e {
		goto c
	}
	g = f
d:
	if d <= g {
		goto b
	}
	h = 96
e:
	k = *(*int32)(unsafe.Add(a, uint32(h+l0)))
	b = k
a:
	return b
b:
	j = int32(*(*int8)(unsafe.Add(a, uint32(l0)+102)))
	if j <= 0 {
		b = l1
		goto a
	}
	h = 12
	goto e
c:
	g = e
	goto d
}
func Fn22993(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, c, g, h, i, d, j, k, l, n, b int32
	e = Fn22890(m, l0, 22, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c < g {
		b = c
		goto b
	}
	if e != 0 {
		goto c
	}
	l = Fn22924(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = l
b:
	return b
a:
	return 0
c:
	h = Fn22890(m, l0, 2, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < j {
		b = d
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[157])))
	return k
}
func Fn23083(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, g, c, h, i, d, j, k int32
	_, _ = h, j
	a = Fn25472(m, 112)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if a != 0 {
		goto c
	}
b:
	return a
a:
	return 0
c:
	f = 0
	*(*uint8)(unsafe.Add(b, uint32(a)+8)) = uint8(f)
	*(*int32)(unsafe.Add(b, uint32(a))) = 23893320
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = g
	c = 12
	h = Fn25595(m, a+c, l0+c)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = 23892904
	d = 48
	j = Fn26707(m, a+d, l0+d)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23110(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn26745(m, l0, c, l1, e, l2, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	return
}
func Fn23119(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn23113(m, l0, l2)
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
func Fn23152(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn26696(m, l1)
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
	Fn23655(m, d+752, c, c, l1, a+12)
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
func Fn23154(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn26696(m, l1)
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
	Fn23655(m, c+752, d, 1, l1, a+12)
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
func Fn23168(m *base.Module, l0 int32, l1 int32) {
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
	Fn23113(m, l0, b+12)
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
func Fn23172(m *base.Module, l0 int32, l1 int32) {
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
	Fn23113(m, l0, b+12)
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
func Fn23175(m *base.Module, l0 int32, l1 int32) {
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
	Fn23113(m, l0, b+12)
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
func Fn23176(m *base.Module, l0 int32, l1 int32) {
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
	Fn23113(m, l0, b+12)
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
func Fn23237(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn23242(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var b, d int32
	var c int64
	b = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23897524
	Fn26696(m, l0+28)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	return l0
}
func Fn23243(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var b, d int32
	var c int64
	b = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23897524
	Fn26696(m, l0+28)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 5
	return l0
}
func Fn23260(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn23268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, c int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e <= 0 {
		goto a
	}
	c = l2
b:
	m.G0 = b + 16
	return c
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b))) = 23897620
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+20))
	h = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, b, l3)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		c = h
		goto b
	}
	return 0
}
func Fn23287(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, g, d, n, e, o, p, q, r, c, f, h int32
	var s int32
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if l != 0 {
		goto c
	}
	g = l1 + 4
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j<<1 + g
	d = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	n = 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	e = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if e == 0 {
		goto e
	}
	if d < -1 {
		goto a
	}
	if 1&base.B2i32(d == -1) != 0 {
		goto a
	}
	if d != -1 {
		c = d
		f = 8
		goto f
	}
	q = Fn26959(m, e)
	a = m.M
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	c = q
	f = r
f:
	if c <= 1023 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	h = f | -32
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 0
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	m.G0 = b + 16
	return
c:
	g = k
	goto d
e:
	o = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(o)
	goto b
a:
	p = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(p)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto b
g:
	h = f&31 | c<<5
	goto h
}
func Fn23295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o int32
	_ = l
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = l0 + 4
		f = *(*int32)(unsafe.Add(a, uint32(b)+124))
		g = *(*int32)(unsafe.Add(a, uint32(b)+4))
		h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		if h != 0 {
			c = g
		} else {
			c = l0 + 8
		}
		i = *(*int32)(unsafe.Add(a, uint32(b)+128))
		j = *(*int32)(unsafe.Add(a, uint32(l1)))
		k = *(*int32)(unsafe.Add(a, uint32(j)+20))
		l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l1, f<<1+c, i)
		a = m.M
		n = m.ExcPending
		if n != 0 {
			return 0
		}
		o = m.G0
		m.G0 = o + 32
		return l1
	}
}
func Fn23299(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, o, p int32
	var c int64
	d = 0
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	f = Fn23297(m, l0, b, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto b
	}
c:
	m.G0 = b + 32
	return
a:
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.T0[l].(func(*base.Module, int32, int32, int32, int32))(m, l1, h, i, j)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn23297(m, l0, b, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn23316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, g, c, s, t, h, i, u, v, e, w int32
	var x int32
	var y, z, j, A int64
	var d, k, l, f float64
	_ = s
	n = Fn24770(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	b = Fn22871(m, l0, n, l1, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+248)) = uint16(q)
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 6794640561433
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = -4420782155791597568
	*(*int32)(unsafe.Add(a, uint32(b))) = 23898060
	r = m.G0
	g = 16
	c = r - g
	m.G0 = c
	s = Fn27771(m, c)
	a = m.M
	y = *(*int64)(unsafe.Add(a, uint32(c)))
	z = *(*int64)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + g
	j = 1000
	A = base.I64_div_s(z, j)
	d = base.F64_convert_i64_s(y*j + A)
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if t <= 0 {
		goto d
	}
a:
	return b
b:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
d:
	k = float64(1.838821689216e+17)
	if base.F64_gt(d, k) != 0 {
		goto f
	}
	l = float64(-1.84303902528e+17)
	if base.F64_lt(d, l) != 0 {
		goto g
	}
	u = Fn25785(m, d)
	a = m.M
	if u != 0 {
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	f = d
	e = v
c:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = f
	w = e&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(w)
	base.MemoryFill(m, b+4, int32(0), int32(120))
	x = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(x)
	goto a
f:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if h&16 != 0 {
		f = k
		e = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
g:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if i&16 != 0 {
		f = l
		e = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
}
func Fn23512(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	_ = h
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23907588
	b = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if b != 0 {
		goto b
	}
c:
	h = Fn23248(m, l0+8)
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
func Fn23526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn23527(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, c, i, d, e, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if b != 0 {
		goto b
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if g != 0 {
		goto d
	}
e:
	Fn26696(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return l1
d:
	c = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	d = int32(*(*int16)(unsafe.Add(a, uint32(l0)+124)))
	if d < c {
		goto f
	}
	e = d >> 5
g:
	j = Fn26753(m, l1, l0+120, c, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f != 0 {
		goto e
	}
	goto c
a:
	return 0
f:
	e = i
	goto g
}
func Fn23552(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23907980
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if b != 0 {
		goto c
	}
d:
	h = Fn26944(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn24939(m, h)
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
func Fn23575(m *base.Module, l0 int32, l1 int64) {
	c := m.M
	var d, e, a, f int32
	var b, g int64
	d = 0
	*(*int32)(unsafe.Add(c, uint32(l0))) = d
	if l1 != 0 {
		b = l1
		e = d
		a = l0 + 4
		for {
			*(*int32)(unsafe.Add(c, uint32(a))) = base.I32_wrap_i64(b) & 268435455
			f = e + 1
			g = int64(uint64(b) >> 28)
			if g != 0 {
				b = g
				e = f
				a = a + 4
				continue
			}
			break
			break
		}
		*(*uint16)(unsafe.Add(c, uint32(l0))) = uint16(f)
	} else {
	}
	return
}
func Fn23601(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, h, b int32
	var c int64
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if e == 1 {
		goto a
	}
b:
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c
	return
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn25474(m, f)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		h = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(h)
		goto b
	}
	return
}
func Fn23756(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, U, l, d, n, V, b, W, y, z, o, f, q, A, B, X int32
	var r, s, Y, C, Z, aa, D, E, ab, F, G, t, ac, ad, ae, af int32
	var H, i, e, k, ag, c, ah, I, J, p, g, u, K, L, ai, v int32
	var w, aj, N, ak, al, O, P, am, Q, R, x, an, ao, ap, aq, S int32
	var j, T int32
	var ar, as, at, au int64
	h = 0
	U = m.G0
	l = U - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 23951088
	d = l0 + 4
	n = l + 12
	V = m.G0
	b = V - 48
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if y < h {
		goto e
	}
	z = y >> 5
f:
	if z == 0 {
		i = h
		goto a
	}
	o = h
	f = 0
	q = h
	A = h
	B = h
g:
	if f < 0 {
		goto h
	}
	if f != 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if F < 0 {
		goto j
	}
	G = F >> 5
k:
	if G <= 0 {
		i = o
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	ar = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	Fn23561(m, b+32, b, d, n)
	a = m.M
	t = 0
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if t < ac {
		i = t
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+36))
	af = *(*int32)(unsafe.Add(a, uint32(b)+32))
	H = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if H != -2 {
		o = t
		f = af
		q = ad
		A = ae
		B = H
		goto g
	}
	i = 1
a:
	m.G0 = b + 48
	if i == 0 {
		goto l
	}
	T = 1
m:
	m.G0 = l + 16
	return T
e:
	z = W
	goto f
h:
	i = o
	goto a
i:
	switch q {
	case 0:
	default:
		goto c
	case 2:
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if D < 0 {
		goto o
	}
	E = D >> 5
p:
	if f < E {
		goto c
	}
	i = o
	goto a
n:
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if r < 0 {
		goto q
	}
	s = r >> 5
r:
	if uint32(s) <= uint32(f) {
		goto c
	}
	if f != s-1 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if r&2 != 0 {
		goto s
	}
	C = Y
t:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1+C))))
	if Z != 39 {
		goto c
	}
	i = 0
	goto a
q:
	s = X
	goto r
s:
	C = l0 + 10
	goto t
o:
	E = aa
	goto p
j:
	G = ab
	goto k
l:
	e = l0 + 68
	k = 0
	ag = m.G0
	c = ag - 48
	m.G0 = c
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if I < k {
		goto u
	}
	J = I >> 5
v:
	if J == 0 {
		j = k
		goto b
	}
	p = k
	g = 0
	u = k
	K = k
	L = k
w:
	if g < 0 {
		goto x
	}
	if g != 0 {
		goto y
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if Q < 0 {
		goto z
	}
	R = Q >> 5
A:
	if R <= 0 {
		j = p
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	at = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = at
	au = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = au
	Fn23561(m, c+32, c, e, n)
	a = m.M
	x = 0
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if x < an {
		j = x
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	S = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if S != -2 {
		p = x
		g = aq
		u = ao
		K = ap
		L = S
		goto w
	}
	j = 1
b:
	m.G0 = c + 48
	T = j
	goto m
u:
	J = ah
	goto v
x:
	j = p
	goto b
y:
	switch u {
	case 0:
	default:
		goto d
	case 2:
		goto B
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if O < 0 {
		goto C
	}
	P = O >> 5
D:
	if g < P {
		goto d
	}
	j = p
	goto b
B:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if v < 0 {
		goto E
	}
	w = v >> 5
F:
	if uint32(w) <= uint32(g) {
		goto d
	}
	if g != w-1 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if v&2 != 0 {
		goto G
	}
	N = aj
H:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1+N))))
	if ak != 39 {
		goto d
	}
	j = 0
	goto b
E:
	w = ai
	goto F
G:
	N = l0 + 74
	goto H
C:
	P = al
	goto D
z:
	R = am
	goto A
}
func Fn23760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn23561(m, b+32, b, f, l2)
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
	Fn23561(m, c+32, c, g, l2)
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
	Fn23561(m, d+32, d, h, l2)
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
	Fn23561(m, e+32, e, i, l2)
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
func Fn23784(m *base.Module, l0 int32) int32 {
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
		G = Fn26968(m, o+h<<1, t)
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
		K = Fn26968(m, v+l<<1, C)
		a = m.M
		D = K + i
	} else {
		D = i
	}
	return D
}
func Fn23797(m *base.Module) int32 {
	a := m.M
	var b, e, f, g, c, h, i, j, d int32
	b = *(*int32)(unsafe.Add(a, _consts[158]))
	if b != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, _consts[158])) = 0
	c = *(*int32)(unsafe.Add(a, _consts[159]))
	if c != 0 {
		goto e
	}
b:
	d = 0
	*(*int32)(unsafe.Add(a, _consts[160])) = d
	*(*int32)(unsafe.Add(a, _consts[159])) = d
	return 1
c:
	e = Fn26607(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn24939(m, e)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto d
	}
a:
	return 0
e:
	h = Fn26607(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn24939(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23981(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, c, h, i, d, j, k, e, l, n, b int32
	f = Fn25586(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = Fn23982(m, f, l0)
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
	Fn26018(m, c)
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
func Fn23985(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, h, e, i, j, f, k, l, b int32
	c = Fn23982(m, l0, l1)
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
	Fn26018(m, c)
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
func Fn24065(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k int32
	_, _, _, _, _ = b, d, f, h, j
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23919424
	b = Fn26714(m, l0+376)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn26714(m, l0+312)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 23919564
	f = Fn26714(m, l0+244)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn24048(m, l0+68)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn26714(m, l0+4)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return l0
	}
a:
	return 0
}
func Fn24066(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l int32
	_, _, _, _, _ = b, d, f, h, j
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23919424
	b = Fn26714(m, l0+376)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn26714(m, l0+312)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 23919564
	f = Fn26714(m, l0+244)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn24048(m, l0+68)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn26714(m, l0+4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn24939(m, l0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
}
func Fn24098(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn25788(m, o, g, l1+8)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = Fn25788(m, q, g, l1+32)
	a = m.M
	if (p|r)&255 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = Fn25788(m, s, t, c+12)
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
	Fn23610(m, l1, h, b+12)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto e
	}
	return
}
func Fn24128(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, i, j, k int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23921832
	Fn24129(m, l0)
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
	i = Fn24761(m, l0)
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
func Fn24177(m *base.Module, l0 int32, l1 int32) int64 {
	var d, a, b, e, f, g, h, i int64
	var j, c, k int32
	if l0 == 0 {
		return 0
	}
	d = base.I64_extend_i32_u(l0)
	if l1&1 != 0 {
		a = d
	} else {
		a = 1
	}
	j = int32(uint32(l1) >> 1)
	if j != 0 {
		c = j
		b = d
		e = a
		for {
			f = b * b
			if c&1 != 0 {
				g = f
			} else {
				g = 1
			}
			h = g * e
			k = int32(uint32(c)>>1) & 32767
			if k != 0 {
				c = k
				b = f
				e = h
				continue
			}
			break
			break
		}
		i = h
	} else {
		i = a
	}
	return i
}
func Fn24180(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23923052
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	Fn24939(m, l0)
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
func Fn24194(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	var j int64
	b = *(*int32)(unsafe.Add(a, uint32(l5)))
	if b <= 0 {
		goto a
	}
b:
	return
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+32))
	j = m.T0[f].(func(*base.Module, int32, int64) int64)(m, l0, l1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn24283(m, g, j, l2, h+l3, l4, l5)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	goto b
c:
	Fn24186(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		return
	}
d:
	return
}
func Fn24195(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j int32
	var k float64
	b = *(*int32)(unsafe.Add(a, uint32(l5)))
	if b <= 0 {
		goto b
	}
c:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+36))
	k = m.T0[f].(func(*base.Module, int32, float64) float64)(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn24284(m, h, k, l2, i+l3, l4, l5)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto c
d:
	Fn24187(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
}
func Fn24238(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, c, i, j, k int32
	_, _ = d, f
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23928900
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
	d = Fn26714(m, b+68)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn26714(m, b+4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn24939(m, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto d
	}
a:
	return 0
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn25474(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24249(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, c int32
	b = 192
	if l1&b != b {
		goto a
	}
	switch l1&15 - 10 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	case 3:
		c = -1
		goto d
	}
a:
	c = l1
d:
	return c
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	return g
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(l1)>>11)&2097148)))
	return e
}
func Fn24270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e int32
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 10
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	b = Fn26707(m, l0+16, l2)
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
	Fn24271(m, l0, b, l3)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24321(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, e, i, d, j, c, f, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e == 0 {
		goto a
	}
	Fn24320(m, l0, e, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
c:
	m.G0 = b + 16
	return
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23929664
	i = 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	d = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if d == 0 {
		goto d
	}
	c = Fn26959(m, d)
	a = m.M
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if c <= 1023 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	g = f | -32
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 1
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	goto c
d:
	j = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(j)
	goto g
e:
	g = f&31 | c<<5
	goto f
b:
	return
}
func Fn24358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c <= 0 {
		goto a
	}
b:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b | l1<<4
	return
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = d & -113
	if uint32(l1) < 4 {
		goto c
	}
	if l1 != -1 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b | l2&112
	return
}
func Fn24407(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn26711(m, l0, c, e, b+14, 0, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	m.G0 = b + 16
	return k
}
func Fn24415(m *base.Module, l0 int32) int64 {
	var a int32
	var b, c int64
	a = l0 & 255
	if uint32(a) <= 191 {
		return base.I64_extend_i32_u(a<<8) | (base.I64_extend_i32_u(l0<<16&-16777216) | base.I64_extend_i32_u(l0&-65536)<<32)
	}
	b = base.I64_extend_i32_u(l0 & -256)
	if l0&15 == 1 {
		c = b<<32 | 83887360
	} else {
		c = b
	}
	return c
}
func Fn24528(m *base.Module, l0 int32, l1 float64, l2 int32) int32 {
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
func Fn24543(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23935644
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if b != 0 {
		goto c
	}
d:
	h = Fn26944(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn24939(m, h)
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
func Fn24602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = Fn24603(m, l0, c, e, l2, l3)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	return h
}
func Fn24677(m *base.Module) int32 {
	a := m.M
	var b, c, f, g, d, h, i, e, j int32
	b = *(*int32)(unsafe.Add(a, _consts[161]))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c != 0 {
		goto c
	}
	d = b
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn26438(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[161]))
	if e != 0 {
		goto e
	}
b:
	*(*int32)(unsafe.Add(a, _consts[161])) = 0
	return 1
c:
	Fn24939(m, c)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		g = *(*int32)(unsafe.Add(a, _consts[161]))
		d = g
		goto d
	}
a:
	return 0
e:
	Fn24939(m, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24722(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, c, d, h, e, i int32
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn26561(m, 25706844)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if c == 0 {
		goto b
	}
	e = c
c:
	i = *(*int32)(unsafe.Add(a, _consts[162]))
	Fn27846(m, i)
	a = m.M
	m.G0 = b + 16
	return e
a:
	return 0
b:
	d = Fn24805(m, l0+284, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = d
	e = d
	goto c
}
func Fn24724(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if b != 0 {
		goto d
	}
e:
	c = Fn25472(m, 840)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = c
	k = m.G0
	m.G0 = k + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.T0[g].(func(*base.Module, int32))(m, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto e
	}
a:
	return
f:
	Fn24800(m, c, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, b, i, c, e, j, f, k, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = h + l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if c < 0 {
		e = i
	} else {
		e = c >> 5
	}
	if uint32(d) < uint32(e) {
		j = *(*int32)(unsafe.Add(a, uint32(b)+16))
		if c&2 != 0 {
			f = b + 6
		} else {
			f = j
		}
		k = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1+f))))
		g = k
	} else {
		g = 65535
	}
	return g
}
func Fn24764(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, d, h, e, i, f, j, k, l, n, o, c int32
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	d = Fn24765(m, l0, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d != 0 {
		c = d
		goto b
	}
	e = Fn24766(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto b
	}
	f = Fn24758(m)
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
func Fn24828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn24833(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn24853(m *base.Module, l0 int32) {
	a := m.M
	var d, e, c, b, f, g, h, i, j int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c <= 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c - 1
c:
	j = m.G0
	m.G0 = j + 32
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
	Fn25474(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto f
	}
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
f:
	return
}
func Fn24858(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, c, f, g int32
	b = Fn25472(m, 8)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 23941628
	Fn26561(m, 25707456)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f + 1
	g = *(*int32)(unsafe.Add(a, _consts[163]))
	Fn27846(m, g)
	a = m.M
	goto b
	goto b
}
func Fn24879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = Fn26708(m, l2, c+4, 0)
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
func Fn24880(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = Fn26708(m, l2, c+4, 0)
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
func Fn24894(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23941888
	b = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if b != 0 {
		goto c
	}
d:
	h = Fn26944(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn24939(m, h)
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
func Fn24946(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn24956(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	_ = h
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23942976
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if b != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23942868
	h = Fn26714(m, l0+4)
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
func Fn24975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn25003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, c, f, d, g, h int32
	var i, j int64
	e = m.G0
	b = e - 32
	m.G0 = b
	c = b + 24
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	if l1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	} else {
		f = Fn28022(m, l1)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	}
	d = b + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	if l2 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	} else {
		g = Fn28022(m, l2)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	}
	i = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	Fn25615(m, l0, b+8, b, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	m.G0 = b + 32
	return
}
func Fn25006(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, c, d, h, i, j, k, l, n, e, f int32
	_ = k
	b = 0
	g = m.G0
	c = g - 48
	m.G0 = c
	d = Fn25594(m, c+12, l0, b, b, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn24377(m, d, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn25590(m, d)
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
func Fn25028(m *base.Module, l0 int32, l1 int32) {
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
func Fn25039(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, a, c, e, f, g int32
	d = m.G0
	a = d - 16
	m.G0 = a
	c = Fn26872(m, 0, 8507219, l1)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 23943848
	Fn26857(m, c, 8507225, a+8, l1)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
b:
	m.G0 = a + 16
	return
a:
	return
c:
	Fn26834(m, c)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25127(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, d, e, h, b, i, f, j int32
	c = 380
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+472)))
	if g != 0 {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if d == e {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if h == d {
		f = e
		goto b
	}
	b = 396
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0+b)))
	f = i
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	return (f - j) >> 1
}
func Fn25140(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, f, o, d, e, g, h, b, p, q, r, y, s, i, c int32
	var t, z, A, u, v, B, w, k, j, x int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if l == 0 {
		goto d
	}
	n = l - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = n
	f = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	o = int32(*(*int8)(unsafe.Add(a, uint32(f+n))))
	d = o & 255
	if o < 0 {
		goto e
	}
	x = d
f:
	return x
d:
	return -1
e:
	e = l0 + 380
	if d&192 != 128 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g <= 0 {
		goto a
	}
	h = g - 1
	b = int32(*(*uint8)(unsafe.Add(a, uint32(f+h))))
	if uint32((b+62)&255) <= 50 {
		goto g
	}
	if h <= 0 {
		goto a
	}
	if -65 < base.I32_extend8_s(b) {
		goto a
	}
	s = d & 63
	i = g - 2
	c = int32(*(*uint8)(unsafe.Add(a, uint32(f+i))))
	if uint32((c+32)&255) <= 20 {
		goto h
	}
	if i <= 0 {
		goto a
	}
	if -65 < base.I32_extend8_s(c) {
		goto a
	}
	u = g - 3
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f+u))))
	if 4 < uint32((v+16)&255) {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>4))+uint32(_consts[164]))))
	w = v & 7
	if int32(uint32(B)>>(uint(w)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	k = c<<12&258048 | w<<18 | (b<<6&4032 | s)
c:
	j = k
b:
	x = j
	goto f
i:
	k = 65533
	goto c
a:
	goto i
g:
	if uint32(b) <= 223 {
		goto j
	}
	if uint32(b) <= 239 {
		goto k
	}
	q = b & 7
	r = int32(uint32(d)>>4)&11 + 24330649
l:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if int32(uint32(y)>>(uint(q)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	j = 65533
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	j = d&63 | b<<6 - 12288
	goto b
k:
	p = 5
	q = int32(uint32(d)>>(uint(p)%32)) & p
	r = b&15 + 9211293
	goto l
h:
	if uint32(c) <= 239 {
		goto m
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>4))+uint32(_consts[164]))))
	if int32(uint32(A)>>(uint(c&7)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	j = 65533
	goto b
m:
	t = c & 15
	z = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[165]))))
	if int32(uint32(z)>>(uint(int32(uint32(b)>>5))%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	k = b<<6&4032 | t<<12 | s
	goto c
}
func Fn25181(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23945580
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto b
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn25474(m, h)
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
func Fn25182(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23945580
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn25474(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn24939(m, l0)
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
func Fn25213(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e, f int32
	var g, h int64
	_ = e
	b = Fn25472(m, 92)
	a = m.M
	d = m.ExcPending
	if d != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23945928
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23945896
	*(*int32)(unsafe.Add(a, uint32(b))) = 23945832
	c = 12
	e = Fn26707(m, b+c, l0+c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(l0)+76))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l0)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = h
	goto c
}
func Fn25228(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 23946076
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23946024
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
func Fn25229(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, c, b, f, g, h, i int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23946076
	c = l0 - 4
	*(*int32)(unsafe.Add(a, uint32(c))) = 23946024
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto b
	}
c:
	i = m.G0
	m.G0 = i + 32
	return c
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.T0[g].(func(*base.Module, int32))(m, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto c
	}
	return 0
}
func Fn25230(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 23946076
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23946024
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto b
	}
c:
	Fn24939(m, l0)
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
func Fn25231(m *base.Module, l0 int32) {
	a := m.M
	var d, e, c, b, f, g, h, i, j int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23946076
	c = l0 - 4
	*(*int32)(unsafe.Add(a, uint32(c))) = 23946024
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto b
	}
c:
	Fn24939(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	j = m.G0
	m.G0 = j + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.T0[g].(func(*base.Module, int32))(m, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto c
	}
d:
	return
}
func Fn25237(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn25238(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn25340(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, f, b, g int32
	var h, i int64
	c = Fn25472(m, 80)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
c:
	return c
a:
	return 0
b:
	d = Fn25360(m, c, l0, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 23948824
	b = Fn25472(m, 16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = b
	goto c
d:
	h = *(*int64)(unsafe.Add(a, _consts[166]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int64)(unsafe.Add(a, _consts[167]))
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	goto e
}
func Fn25341(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, f, b, g int32
	var h, i int64
	c = Fn25472(m, 80)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
c:
	return c
a:
	return 0
b:
	d = Fn25360(m, c, l0, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 23948824
	b = Fn25472(m, 16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = b
	goto c
d:
	h = *(*int64)(unsafe.Add(a, _consts[168]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int64)(unsafe.Add(a, _consts[169]))
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	goto e
}
func Fn25361(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	_ = h
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23949696
	b = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if b != 0 {
		goto b
	}
c:
	h = Fn26714(m, l0+4)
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
func Fn25403(m *base.Module) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[170]))
	if b != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[171])) = 0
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
		*(*int32)(unsafe.Add(a, _consts[170])) = 0
		goto c
	}
	return 0
}
func Fn25413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, c, i, j, k, l, n, o, p, q, r int32
	_, _ = l, q
	d = m.G0
	b = d - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+40))
	g = m.T0[f].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn25592(m, b+12)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+48))
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn25404(m, c, g, l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn25590(m, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = b + 48
		return o
	}
a:
	return 0
}
func Fn25416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn25486(m, l4, d)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto c
	}
d:
	return 0
}
func Fn25423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn25429(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, c, h, i, j, k, l int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23950776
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
	Fn25474(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn26040(m, l0)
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
	Fn24939(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn25474(m, e)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto g
	}
a:
	return 0
e:
	Fn24939(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25434(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn25460(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, g, b, h, i, e, j, c int32
	d = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < f {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	b = Fn25472(m, g+1)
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
func Fn25462(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, c, h, i int32
	if l0 == l1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < d {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	f = Fn25463(m, l0, e+1, 0, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	c = b + 1
	if c == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, h, i, c)
a:
	return
b:
	return
}
func Fn25472(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, c, f, g, h, i, b, j int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	if l0 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[172]))
	if c != 0 {
		goto d
	}
	i = Fn28044(m, l0)
	a = m.M
	b = i
a:
	j = m.G0
	m.G0 = j + 32
	return b
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = 23951056
	goto a
d:
	f = *(*int32)(unsafe.Add(a, _consts[173]))
	g = m.T0[c].(func(*base.Module, int32, int32) int32)(m, f, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = g
		goto a
	}
	return 0
}
func Fn25474(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	if l0 != 23951056 {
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
	b = *(*int32)(unsafe.Add(a, _consts[174]))
	if b == 0 {
		Fn28045(m, l0)
		a = m.M
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[173]))
	m.T0[b].(func(*base.Module, int32, int32))(m, e, l0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto a
	}
	return
}
func Fn25550(m *base.Module) int32 {
	a := m.M
	var d, e, c, f, g, b int32
	d = *(*int32)(unsafe.Add(a, _consts[175]))
	Fn25474(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	*(*int32)(unsafe.Add(a, _consts[176])) = c
	*(*int32)(unsafe.Add(a, _consts[175])) = c
	f = *(*int32)(unsafe.Add(a, _consts[177]))
	Fn25474(m, f)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		b = 0
		*(*int32)(unsafe.Add(a, _consts[178])) = b
		*(*int32)(unsafe.Add(a, _consts[177])) = b
		*(*int32)(unsafe.Add(a, _consts[179])) = b
		return 1
	}
a:
	return 0
}
func Fn25575(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = l0 + 44
	c = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if c == 768 {
		goto b
	}
	Fn25562(m, b, 8506924, 0, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
c:
	f = Fn25566(m, l0, 3, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
b:
	Fn25561(m, b, 8506924, 0, l1, l2)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		goto c
	}
a:
	return 0
}
func Fn25576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = l0 + 44
	c = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if c == 768 {
		goto b
	}
	Fn25562(m, b, 8497196, 0, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
c:
	f = Fn25566(m, l0, 4, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
b:
	Fn25561(m, b, 8497196, 0, l1, l2)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		goto c
	}
a:
	return 0
}
func Fn25586(m *base.Module) int32 {
	a := m.M
	var e, b, f, c, g, h, i, d int32
	e = m.G0
	b = e - 16
	m.G0 = b
	Fn26561(m, 25708280)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[180]))
	g = *(*int32)(unsafe.Add(a, _consts[181]))
	Fn27846(m, g)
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
	h = Fn25579(m, b+12)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = h
	goto c
}
func Fn25603(m *base.Module, l0 int32) int32 {
	b := m.M
	var n, o, g, h, a, d, c, i, p, e, j, q, k, l, f int32
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	switch n {
	case 0:
		a = 9357320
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
	d = Fn28022(m, a)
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
	h = 9357320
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
func Fn25624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn28022(m, b)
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
func Fn25664(m *base.Module, l0 int32) {
	a := m.M
	var v, b, f, c, n, w, g, o, x, p, q, h, d, i, e, r int32
	var y, j, s, z, t, u, k, l, A, B int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if v == 0 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = Fn28022(m, b)
		a = m.M
		c = 0
		if b == c {
			h = c
		} else {
			if f <= 0 {
				h = c
			} else {
				n = 32
				w = base.I32_div_s(f-n, n)
				g = b
				o = c
				for {
					x = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
					p = x + o*37
					q = g + w + 1
					if uint32(q) < uint32(b+f) {
						g = q
						o = p
						continue
					}
					break
					break
				}
				h = p
			}
		}
		d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		i = Fn28022(m, d)
		a = m.M
		e = 0
		if d == e {
			k = e
		} else {
			if i <= 0 {
				k = e
			} else {
				r = 32
				y = base.I32_div_s(i-r, r)
				j = d
				s = e
				for {
					z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
					t = z + s*37
					u = j + y + 1
					if uint32(u) < uint32(d+i) {
						j = u
						s = t
						continue
					}
					break
					break
				}
				k = t
			}
		}
		l = 37
		A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ((k+h*l)*l+A)*l + B
	} else {
	}
	return
}
func Fn25674(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var i, f, p, d, g, q, j, h, k, a, l, e, r, n, o, b int32
	i = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+12)))
	f = base.I32_extend16_s(i)
	if i&17 != 0 {
		d = 0
		goto b
	}
	if f&2 != 0 {
		d = l0 + 14
		goto b
	}
	p = *(*int32)(unsafe.Add(c, uint32(l0)+24))
	d = p
b:
	g = d + l1<<1
	q = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	if f < 0 {
		goto c
	}
	j = f >> 5
d:
	h = j - l1
	if h <= 0 {
		b = g
		goto a
	}
	k = 1
	a = g
	l = h + k
e:
	e = int32(*(*uint16)(unsafe.Add(c, uint32(a))))
	if 256 <= uint32(e) {
		goto f
	}
	r = int32(*(*uint8)(unsafe.Add(c, uint32(e)+uint32(_consts[182]))))
	if r&4 == 0 {
		b = a
		goto a
	}
g:
	n = 1
	o = l - n
	if n < o {
		a = a + 2
		l = o
		goto e
	}
	b = g + h<<(uint(k)%32)
a:
	return (b - d) >> 1
c:
	j = q
	goto d
f:
	if uint32((e-8234)&65535) < 65508 {
		b = a
		goto a
	}
	if 24 <= uint32((e-8208)&65535) {
		goto g
	}
	b = a
	goto a
}
func Fn25862(m *base.Module, l0 int32) int32 {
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
	G = Fn25886(m, F, 0, e+12)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto f
	}
	return 0
}
func Fn25911(m *base.Module, l0 int32) {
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
	i = Fn25893(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn24939(m, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn26714(m, l0+4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn24939(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
d:
	e = Fn25893(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn24939(m, e)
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
func Fn25930(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, c, f, b, g, h, i, j int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24042648
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		goto c
	}
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto e
	}
a:
	j = m.G0
	m.G0 = j + 32
	return l0
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn26834(m, c)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto d
	}
f:
	return 0
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.T0[h].(func(*base.Module, int32))(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto f
	}
	goto a
	goto a
}
func Fn25938(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn26695(m, l1, b+14, 0, 1)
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
func Fn25942(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	_ = h
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24042836
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto b
	}
c:
	h = Fn26714(m, l0+8)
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
func Fn25957(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p int32
	b = m.G0
	m.G0 = b - 32
	c = m.G0
	if c < 0 {
		goto b
	}
	Fn26561(m, 25708816)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+64))
	m.T0[f].(func(*base.Module, int32))(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+72))
	m.T0[i].(func(*base.Module, int32))(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[183]))
	Fn27846(m, k)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	m.T0[n].(func(*base.Module, int32))(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = m.G0
	m.G0 = p + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn25987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, b, c, e, f, g, h, i, j, k, l, n int32
	_, _ = f, l
	d = m.G0
	b = d - 48
	m.G0 = b
	c = Fn25592(m, b+12)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn25655(m, l2, c)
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
	l = Fn25590(m, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 48
		return j
	}
a:
	return 0
}
func Fn26001(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 25 {
		goto a
	}
	if 0 < b {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	d = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = d
	Fn25952(m, c, l0+116, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto d
	}
b:
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto c
d:
	return
}
func Fn26031(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var e, a, f, g, h, i, b, j, k, l, n, o, p, q, c, d int32
	_ = p
	e = m.G0
	a = e + -64
	m.G0 = a
	f = Fn26027(m, l1)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn26619(m, f, l0)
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
	b = Fn26707(m, a, l0)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn26027(m, l2)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn26619(m, k, b)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn26714(m, b)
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
func Fn26038(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, r, k, b, s, l, t, d, e, f, n, o, p, g, q int32
	var h, i int32
	j = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c != r {
		i = j
		goto a
	}
	if c == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = c - 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k+b))))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l+b))))
	if s != t {
		i = j
		goto a
	}
	d = 0
	if b == d {
		h = d
		goto b
	}
	e = k
	f = l
	n = b
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if o == p {
		goto e
	}
	h = o - p
b:
	i = base.B2i32(h == 0)
a:
	return i
c:
	return 1
e:
	g = 1
	q = n - g
	if q != 0 {
		e = e + g
		f = f + g
		n = q
		goto d
	}
	h = d
	goto b
}
func Fn26047(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn26051(m *base.Module, l0 int32, l1 int32) {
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
func Fn26087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, c, a, e, f, g, h, i int32
	_ = e
	d = m.G0
	c = 112
	a = d - c
	m.G0 = a
	base.MemoryFill(m, a, int32(0), c)
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(a))) = 878368812
	e = Fn26997(m, a, l1, base.I64_extend_i32_s(l2), l3)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+32))
	m.T0[h].(func(*base.Module, int32, int32, int32))(m, l0, a, l3)
	b = m.M
	i = m.ExcPending
	if i == 0 {
		m.G0 = a + 112
		return
	}
a:
	return
}
func Fn26142(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, b, d, i, e, j, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	c = *(*int32)(unsafe.Add(a, uint32(g+l1<<3)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if b < 0 {
		d = h
	} else {
		d = b >> 5
	}
	if uint32(c) < uint32(d) {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		if b&2 != 0 {
			e = l0 + 14
		} else {
			e = i
		}
		j = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1+e))))
		f = j
	} else {
		f = 65535
	}
	return f
}
func Fn26143(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, c, i, b, d, j, e, k, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	h = *(*int32)(unsafe.Add(a, uint32(g+l1<<3)))
	c = l2 + h + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if b < 0 {
		d = i
	} else {
		d = b >> 5
	}
	if uint32(c) < uint32(d) {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		if b&2 != 0 {
			e = l0 + 14
		} else {
			e = j
		}
		k = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1+e))))
		f = k
	} else {
		f = 65535
	}
	return f
}
func Fn26196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c <= 0 {
		goto a
	}
b:
	return
a:
	b = int32(*(*int8)(unsafe.Add(a, uint32(l0)+61)))
	if b <= 0 {
		goto c
	}
	e = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if e < b {
		goto d
	}
	if b != 0 {
		goto e
	}
f:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+61)))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(g)
	goto b
c:
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(d)
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 8
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	base.MemoryCopy(m, l1, f, b)
	goto f
}
func Fn26263(m *base.Module, l0 int32) {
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
	Fn25474(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
a:
	return
c:
	Fn26224(m, e)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto d
	}
e:
	return
}
func Fn26291(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
				*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 24291308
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
func Fn26381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn26417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	f = Fn26414(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto d
	}
	return 0
}
func Fn26422(m *base.Module, l0 int32) int32 {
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
	b = Fn25472(m, 28)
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
func Fn26426(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, c, g, h, d, i, j, k int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto c
	}
	if l0 != 0 {
		goto d
	}
a:
	k = m.G0
	m.G0 = k + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto e
	}
	Fn25474(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto f
	}
	d = b
g:
	m.T0[d].(func(*base.Module, int32))(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto a
f:
	Fn25474(m, c)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		d = h
		goto g
	}
b:
	return
}
func Fn26427(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn26430(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, c, g, h, b, i int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	if l0 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f <= 0 {
		goto d
	}
e:
	b = 0
a:
	i = m.G0
	m.G0 = i + 32
	return b
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = 0
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 16
		goto e
	}
	g = m.T0[c].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = g
		goto a
	}
	return 0
}
func Fn26432(m *base.Module, l0 int32, l1 int32) {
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
func Fn26445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, a, d int32
	c = m.G0
	a = c - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	Fn26446(m, a+28, l0, a+16, a+12, 3, l3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 32
	return
}
func Fn26448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, a, d int32
	c = m.G0
	a = c - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	Fn26446(m, a+28, l0, a+16, a+12, 2, l3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 32
	return
}
func Fn26449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, a, d int32
	c = m.G0
	a = c - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	Fn26446(m, a+28, l0, a+16, a+12, 1, l3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 32
	return
}
func Fn26450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, a, d int32
	c = m.G0
	a = c - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	Fn26446(m, a+28, l0, a+16, a+12, 0, l3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 32
	return
}
func Fn26451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, a, d int32
	c = m.G0
	a = c - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	Fn26446(m, a+28, l0, a+16, a+12, 5, l3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 32
	return
}
func Fn26484(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		goto d
	}
e:
	Fn25474(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto c
d:
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d != 0 {
		goto f
	}
g:
	Fn25474(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto e
f:
	b = d
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if f != 0 {
		goto i
	}
j:
	Fn25474(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e != 0 {
		b = e
		goto h
	}
	goto g
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn25474(m, g)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto j
	}
a:
	return
}
func Fn26486(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
						i = Fn28022(m, c)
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
func Fn26529(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var f, c, a, b, g, d int32
	_ = g
	if l1 < 0 {
		goto b
	}
	c = l1
c:
	if c == 4 {
		goto d
	}
e:
	d = 0
f:
	return d
b:
	f = Fn28022(m, l0)
	e = m.M
	c = f
	goto c
d:
	a = 0
g:
	b = int32(*(*int8)(unsafe.Add(e, uint32(l0+a))))
	g = base.B2i32(uint32((b&223-65)&255) < 26)
	if uint32((b&223-65)&255) < 26 {
		goto h
	}
a:
	if uint32((b&223-65)&255) < 26 {
		d = 1
		goto f
	}
	goto e
h:
	if a != 3 {
		a = a + 1
		goto g
	}
	goto a
	goto a
}
func Fn26534(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, c int32
	if l1 < 0 {
		goto c
	}
	b = l1
d:
	if b != 2 {
		goto a
	}
	e = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	if base.B2i32(uint32((e&223-65)&255) < 26) == 0 {
		goto e
	}
b:
	g = int32(*(*int8)(unsafe.Add(a, uint32(l0)+1)))
	if uint32((g&223-65)&255) < 26 {
		c = 1
		goto f
	}
a:
	c = 0
f:
	return c
c:
	d = Fn28022(m, l0)
	a = m.M
	b = d
	goto d
e:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 9 < uint32((f-48)&255) {
		goto a
	}
	goto b
	goto b
}
func Fn26571(m *base.Module) int32 {
	a := m.M
	var b, d, e, c int32
	b = *(*int32)(unsafe.Add(a, _consts[184]))
	if b != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[185]))
	if e != 0 {
		goto c
	}
d:
	c = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = c
	*(*int32)(unsafe.Add(a, _consts[187])) = c
	return 1
a:
	Fn26423(m, b)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		*(*int32)(unsafe.Add(a, _consts[184])) = 0
		goto b
	}
	return 0
c:
	*(*int32)(unsafe.Add(a, _consts[185])) = 0
	goto d
}
func Fn26646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = Fn26644(m, l0, l1, l2)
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
	g = Fn26644(m, l0, l1, l2)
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
func Fn26647(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn26644(m, l0-4, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	return i
}
func Fn26664(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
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
	Fn26633(m, l0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	r = Fn26714(m, b)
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
	o = Fn26959(m, e)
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
func Fn26696(m *base.Module, l0 int32) {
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
	Fn25474(m, g-4)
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
func Fn26713(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, e, a, f, g, h, i, j, k, l, c, n int32
	_ = g
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	a = Fn25472(m, 64)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a != 0 {
		goto c
	}
d:
	c = 0
e:
	n = m.G0
	m.G0 = n + 32
	return c
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	g = Fn26707(m, a, l0)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(a)+4)))
	if i&1 == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+4))
	m.T0[k].(func(*base.Module, int32))(m, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
f:
	c = a
	goto e
}
func Fn26755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	j = Fn26711(m, l0, l1, l2-l1, d, a&(a>>31), g)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	return
}
func Fn26769(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, c, e, n, o, f, b, p, q, d, g, r, h, i, j, s int32
	var t, k int32
	_ = s
	l = m.G0
	c = l + -64
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto b
	}
	n = Fn26707(m, c, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	b = Fn26767(m, n, 1, f, f, 18130)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if d&2 != 0 {
		goto c
	}
	g = q
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d < 0 {
		goto e
	}
	h = d >> 5
f:
	i = Fn26975(m, g, h)
	a = m.M
	if uint32(i) <= 1 {
		goto g
	}
	j = i
h:
	s = Fn26714(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = j
i:
	m.G0 = c - -64
	return k
b:
	k = 0
	goto i
a:
	return 0
c:
	g = b + 6
	goto d
e:
	h = r
	goto f
g:
	j = 1
	goto h
}
func Fn26793(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, b, d, g, h, i, j, k, l, e int32
	c = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = Fn25533(m, l2-35, b+12)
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
func Fn26794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, b, e, g, h, i, j, k, l, n, d int32
	c = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	e = Fn25692(m, b+12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < h {
		d = c
		goto b
	}
	i = Fn25751(m, e, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+52))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	n = Fn26386(m, l, l1)
	a = m.M
	d = base.B2i32(int32(uint32(n^-1)>>31) != 0)
b:
	m.G0 = b + 16
	return d
a:
	return 0
}
func Fn26863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	if l2 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b <= 0 {
		goto b
	}
c:
	return 0
a:
	return 0
b:
	if l0 == 0 {
		goto d
	}
	switch l1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return 0
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	return f
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	return d
}
func Fn26938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var c, b, e, f, g, d int32
	c = 0
	b = Fn26935(m, -1, l1, l3, l4, l5, c, c, l6, l7, l8)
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
func Fn26949(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g int32
	_ = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24330084
	c = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	Fn26426(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24330032
	b = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if b == 0 {
		goto b
	}
	if b == l0+68 {
		goto b
	}
	Fn25474(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	f = Fn26714(m, l0+4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return l0
	}
a:
	return 0
}
func Fn26974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, f, c, d int32
	if l3 == 0 {
		goto a
	}
	if l2 < 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < e {
		goto a
	}
	if l2 < l1 {
		goto b
	}
	if l1 == l2 {
		goto c
	}
	c = 15
d:
	d = c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
a:
	return l2
b:
	b = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+l2))) = uint8(b)
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f == -124 {
		d = b
		goto e
	}
	goto a
c:
	c = -124
	goto d
}
func Fn26975(m *base.Module, l0 int32, l1 int32) int32 {
	k := m.M
	var a, d, i, e, b, f, j, g, h, c int32
	a = 0
	if l0 == a {
		c = a
	} else {
		d = 32
		i = base.I32_div_s(l1-d, d)
		if l1 <= 0 {
			c = a
		} else {
			e = 1
			b = l0
			f = a
			for {
				j = int32(*(*uint16)(unsafe.Add(k, uint32(b))))
				g = j + f*37
				h = b + (i<<(uint(e)%32) + 2)
				if uint32(h) < uint32(l0+l1<<(uint(e)%32)) {
					b = h
					f = g
					continue
				}
				break
				break
			}
			c = g
		}
	}
	return c
}
func Fn27007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, i, j int32
	_ = h
	b = Fn27000(m, l0, l1, l3)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < e {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	c = Fn25472(m, 64)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j | 40
b:
	return b
a:
	return 0
d:
	h = Fn26707(m, c, f)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn27063(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, f int32
	var d int64
	b = 0
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24331716
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e <= b {
		goto a
	}
b:
	return l0
a:
	c = Fn25472(m, 32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8
	goto b
c:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	return l0
}
func Fn27085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, a, c, d, f, g, h int32
	e = m.G0
	a = e - 16
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = d
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c
	*(*int32)(unsafe.Add(b, uint32(a))) = d
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, a+4, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	m.G0 = a + 16
	return g
}
func Fn27123(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, P, q, r, d, h, i, s, C, D, E, t, u, e, j, k int32
	var v, F, G, H, w, x, f, l, n, y, I, J, K, z, A, g int32
	var o, p, B, L, N, O, b int32
	c = 1
	if l0 == 0 {
		b = c
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if P == 0 {
		b = c
		goto a
	}
	q = l0
	r = 9197393
f:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if d == h {
		C = d
		goto b
	}
	if uint32((d-65)&255) < 26 {
		goto g
	}
	i = d
h:
	if uint32((h-65)&255) < 26 {
		goto i
	}
	s = h
j:
	if i == s {
		C = i
		goto b
	}
	E = i - s
k:
	if E == 0 {
		b = c
		goto a
	}
	t = l0
	u = 9206613
l:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if e == j {
		F = e
		goto c
	}
	if uint32((e-65)&255) < 26 {
		goto m
	}
	k = e
n:
	if uint32((j-65)&255) < 26 {
		goto o
	}
	v = j
p:
	if k == v {
		F = k
		goto c
	}
	H = k - v
q:
	if H == 0 {
		b = c
		goto a
	}
	w = l0
	x = 9196652
r:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if f == l {
		I = f
		goto d
	}
	if uint32((f-65)&255) < 26 {
		goto s
	}
	n = f
t:
	if uint32((l-65)&255) < 26 {
		goto u
	}
	y = l
v:
	if n == y {
		I = n
		goto d
	}
	K = n - y
w:
	if K == 0 {
		b = c
		goto a
	}
	z = l0
	A = 9189185
x:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if g == o {
		L = g
		goto e
	}
	if uint32((g-65)&255) < 26 {
		goto y
	}
	p = g
z:
	if uint32((o-65)&255) < 26 {
		goto A
	}
	B = o
B:
	if p == B {
		L = p
		goto e
	}
	O = p - B
C:
	b = base.B2i32(O == 0)
a:
	return b
D:
	E = 0
	goto k
b:
	D = 1
	if C != 0 {
		q = q + D
		r = r + D
		goto f
	}
	goto D
g:
	i = d | 32
	goto h
i:
	s = h | 32
	goto j
E:
	H = 0
	goto q
c:
	G = 1
	if F != 0 {
		t = t + G
		u = u + G
		goto l
	}
	goto E
m:
	k = e | 32
	goto n
o:
	v = j | 32
	goto p
F:
	K = 0
	goto w
d:
	J = 1
	if I != 0 {
		w = w + J
		x = x + J
		goto r
	}
	goto F
s:
	n = f | 32
	goto t
u:
	y = l | 32
	goto v
G:
	O = 0
	goto C
e:
	N = 1
	if L != 0 {
		z = z + N
		A = A + N
		goto x
	}
	goto G
y:
	p = g | 32
	goto z
A:
	B = o | 32
	goto B
}
func Fn27216(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, e, d, f, i, b, r, j, s, g, k, c, t, l, n int32
	var h, u, v, w, o int32
	p = *(*int32)(unsafe.Add(a, uint32(l1)+668))
	q = Fn28022(m, l0)
	a = m.M
	e = q + 1
	d = p + e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+656))
	if uint32(f) < uint32(d) {
		goto d
	}
	n = 0
e:
	h = n
c:
	if h != 0 {
		goto f
	}
	if e != 0 {
		goto g
	}
h:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+668))
	*(*int32)(unsafe.Add(a, uint32(l1)+668)) = w + e
	o = 0
i:
	return o
d:
	i = f
j:
	b = i << 1
	if 0 < b {
		goto k
	}
l:
	if uint32(b) < uint32(d) {
		g = f
		goto a
	}
	if b <= 0 {
		g = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+652))
	j = Fn28047(m, r, b)
	a = m.M
	if j == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+656)) = b
	*(*int32)(unsafe.Add(a, uint32(l1)+652)) = j
	h = 0
	goto c
k:
	if uint32(b) < uint32(d) {
		i = b
		goto j
	}
	goto l
a:
	k = g
n:
	c = k - -8192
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
	t = *(*int32)(unsafe.Add(a, uint32(l1)+652))
	l = Fn28047(m, t, c)
	a = m.M
	if l == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+656)) = c
	*(*int32)(unsafe.Add(a, uint32(l1)+652)) = l
	h = 0
	goto c
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+656))
	g = s
	goto a
o:
	if uint32(c) < uint32(d) {
		k = c
		goto n
	}
	goto p
b:
	Fn27260(m, l1+724, 9315853)
	a = m.M
	n = -1
	goto e
f:
	o = -1
	goto i
g:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+652))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+668))
	base.MemoryCopy(m, u+v, l0, e)
	goto h
}
func Fn27217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn27235(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f int32
	c = m.G0
	b = c - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn27228(m, l0, 8958154, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn27148(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 2
	Fn27109(m, l0, 1)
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
func Fn27245(m *base.Module, l0 int32) int32 {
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
	b = Fn13545(m, g)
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
	c = 8764813
f:
	Fn27228(m, l0, c, 0)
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
	c = 8764774
	goto f
}
func Fn27260(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, h, i, j, k, l, n, c, w, o, g, p, q, r int32
	var s, t, u, d, x, y, z, v, A, B int32
	e = 0
	b = Fn28022(m, l1)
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
	p = Fn28047(m, w, g)
	a = m.M
	if p != 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q != 24332176 {
		goto g
	}
h:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24332176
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
	if i != 24332176 {
		goto m
	}
n:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24332176
	s = j
	goto i
m:
	Fn28045(m, i)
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
	Fn28045(m, q)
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
func Fn27282(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, b, d, g, h int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	b = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+512)) = -1
	Fn28045(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	h = m.G0
	m.G0 = h + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.T0[d].(func(*base.Module, int32, int32))(m, l0, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto c
	}
	return
}
func Fn27313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var d, e, a, b, f, g, h, i, j int32
	d = 0
	if l2 <= d {
		goto a
	}
	a = l1
	b = d
b:
	f = int32(*(*uint8)(unsafe.Add(c, uint32(l0+b))))
	if f == 0 {
		i = a
		j = b
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(a))) = f
	g = a + 4
	h = b + 1
	if l2 != h {
		a = g
		b = h
		goto b
	}
	i = g
	j = l2
c:
	*(*int32)(unsafe.Add(c, uint32(i))) = 0
	return j
a:
	e = 0
	*(*int32)(unsafe.Add(c, uint32(l1))) = e
	return e
}
func Fn27316(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = Fn28008(m, l0, 0, l1)
	if a != 0 {
		b = a - l0
	} else {
		b = l1
	}
	return b
}
func Fn27320(m *base.Module, l0 int32) int32 {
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
func Fn27326(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn27355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, f, g, a int32
	c = 2147483647
	if l2 == 0 {
		a = c
		goto a
	}
	if l0 == 39 {
		goto c
	}
	if 41 < uint32(l0) {
		a = 1
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, uint32(l0*28)+uint32(_consts[188])))
	f = m.T0[e].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	a = f
a:
	return a
c:
	if l2 != 1 {
		goto b
	}
	d = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	if 0 <= d {
		goto b
	}
	a = c
	goto a
d:
	return 0
}
func Fn27360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, c, h, i, j, d, b int32
	if l0 == 0 {
		b = -1
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = Fn15090(m, e, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if 0 < f {
		b = 0
		goto b
	}
	c = Fn15016(m)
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
	i = Fn15021(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = i
	goto d
}
func Fn27366(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, c, h, i, j, d, b int32
	if l0 == 0 {
		b = -1
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = Fn15779(m, e, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if 0 < f {
		b = 0
		goto b
	}
	c = Fn15016(m)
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
	i = Fn15021(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = i
	goto d
}
func Fn27404(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, c, g, j, k, l, n, o, d, b, p, e, q, r, s, h int32
	var f int32
	i = m.G0
	c = i - 32
	m.G0 = c
	g = -1
	if uint64(l2) < 16 {
		f = g
		goto a
	}
	j = Fn27402(m, c, l4, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		f = g
		goto a
	}
	l = Fn27512(m, l0, l1+16, l1, l2-16, l3, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = m.G0
	d = o - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	b = 0
c:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(p+b))) = uint8(e)
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(q+b+1))) = uint8(e)
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(r+b+2))) = uint8(e)
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(s+b+3))) = uint8(e)
	h = b + 4
	if 32 != h {
		b = h
		goto c
	}
	f = l
a:
	m.G0 = c + 32
	return f
b:
	return 0
}
func Fn27478(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var q, r, j, b, k, d, s, l, t, u, f, g, v, w, E, F int32
	var G, x, y, n, c, o, e, z, p, A, B, h, i, C, D, H int32
	var I, J int32
	q = 9273883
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
	x = 9273855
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
	*(*int32)(unsafe.Add(a, _consts[107])) = 28
	return -1
c:
	v = q
	w = 0
	goto e
f:
	F = Fn27476(m, l0, l1, l2, 2)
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
	I = Fn27476(m, l0, l1, l2, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto k
	}
	return I
}
func Fn27487(m *base.Module, l0 int32, l1 int32) {
	var a, b, c, d, e, f int32
	a = 120
	b = l1 + a
	Fn27483(m, l0, l1, b)
	c = 40
	d = l1 + c
	e = 80
	f = l1 + e
	Fn27483(m, l0+c, d, f)
	Fn27483(m, l0+e, f, b)
	Fn27483(m, l0+a, l1, d)
	return
}
func Fn27540(m *base.Module) {
	a := m.M
	var c, d, e, f, g, h, b, i, j int32
	_ = f
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[189]))
	if e != 0 {
		goto a
	}
	f = 25711480
	*(*int32)(unsafe.Add(a, _consts[189])) = 25527004
	Fn27540(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[189]))
	b = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if b == 0 {
		goto a
	}
	m.T0[b].(func(*base.Module))(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = m.G0
	m.G0 = j + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn27598(m *base.Module, l0 int32) {
	a := m.M
	var f, d, e, g int64
	var c, h, i, j, b, k, l int32
	if l0 != 0 {
		goto a
	}
b:
	return
a:
	f = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if f != 0 {
		goto c
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn28045(m, j)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if b != 0 {
		goto e
	}
f:
	Fn28045(m, l0)
	a = m.M
	goto b
c:
	c = 0
	d = 0
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn27613(m, h+c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto h
	}
	e = d + 1
	g = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if uint64(e) < uint64(g) {
		c = c + 16
		d = e
		goto g
	}
	goto d
h:
	return
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn28045(m, k)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn28045(m, l)
	a = m.M
	Fn28045(m, b)
	a = m.M
	goto f
}
func Fn27630(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn27655(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var b int64
	var f, c, g, h, d, e int32
	if l2 < 0 {
		goto c
	}
	b = Fn27718(m, l0, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	if b < 0 {
		goto e
	}
	if uint64(l2) <= uint64(b) {
		e = 0
		goto f
	}
	if l3 != 0 {
		goto g
	}
a:
	e = -1
f:
	return e
c:
	if l3 != 0 {
		goto h
	}
i:
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 20
	goto i
d:
	return 0
e:
	if l0 == 0 {
		goto j
	}
	c = Fn27692(m, l0)
	a = m.M
	if l3 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = h
k:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = d
b:
	goto a
j:
	if l3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 18
	d = 0
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 17
	goto a
}
func Fn27669(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, i, c, b, d, f, e int32
	if l0 == 0 {
		e = -1
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn28045(m, g)
	a = m.M
	if l1 == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if h == 0 {
		goto b
	}
	i = Fn28022(m, l1)
	a = m.M
	c = i + 1
	b = Fn28044(m, c)
	a = m.M
	if b == 0 {
		goto c
	}
	if c == 0 {
		goto c
	}
	base.MemoryCopy(m, b, l1, c)
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	if b != 0 {
		e = 0
		goto a
	}
	d = l0 + 8
	if d != 0 {
		goto d
	}
e:
	return -1
a:
	return e
b:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	e = f
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 14
	goto e
}
func Fn27696(m *base.Module, l0 int32, l1 int32, l2 int64) int64 {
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
	f = Fn27972(m, l1, 1, base.I32_wrap_i64(e), h)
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
	l = Fn27949(m, b)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if l == 0 {
		c = g
		goto b
	}
	Fn27950(m, b)
	a = m.M
	c = g
b:
	if int32(uint32(c)>>5)&1 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[107]))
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
func Fn27724(m *base.Module, l0 int32, l1 int32) int64 {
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
func Fn27753(m *base.Module, l0 int32, l1 int32, l2 int64) int64 {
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
	l = Fn27978(m, l1, 1, base.I32_wrap_i64(l2), k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if base.I64_extend_i32_u(l) == l2 {
		goto e
	}
f:
	r = *(*int32)(unsafe.Add(a, _consts[107]))
	if l0 != 0 {
		goto g
	}
h:
	f = -1
i:
	return f
c:
	h = Fn27949(m, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = i & -49
	if h == 0 {
		goto a
	}
	Fn27950(m, b)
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
	q = Fn27949(m, c)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if q == 0 {
		d = e
		goto b
	}
	Fn27950(m, c)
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
func Fn27776(m *base.Module, l0 int32) int64 {
	b := m.M
	var e, a, f int32
	var c, g, d int64
	_ = f
	e = m.G0
	a = e - 16
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 0
	c = 1000000000
	f = Fn27780(m, 0, c, a+8)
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
func Fn27777(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	c := m.M
	var f, a, g, b, d int32
	var h, e int64
	f = m.G0
	a = f - 16
	m.G0 = a
	g = m.Wasi_snapshot_preview1.Fd_seek(m, l0, l1, l2&255, a+8)
	c = m.M
	b = g & 65535
	if b != 0 {
		if b == 76 {
			d = 70
		} else {
			d = b
		}
		*(*int32)(unsafe.Add(c, _consts[107])) = d
		e = -1
	} else {
		h = *(*int64)(unsafe.Add(c, uint32(a)+8))
		e = h
	}
	m.G0 = a + 16
	return e
}
func Fn27778(m *base.Module, l0 int32) {
	a := m.M
	var h, z, c, i, j, A, b, B, k, C, D, E, l, f int32
	var d, n, o, p, q, g, r, s, t, u, v, w, x, y, e int64
	h = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	i = 1000000
	j = base.I32_div_u_s(l0, i)
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(j)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = (l0 - j*i) * 1000
	d = 0
	A = m.G0
	b = A - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(h)
	B = *(*int32)(unsafe.Add(a, _consts[190]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 999999999 < uint32(k) {
		f = 28
	} else {
		n = *(*int64)(unsafe.Add(a, uint32(c)))
		if n < 0 {
			e = d
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
			Fn27773(m, b, n, b+20)
			a = m.M
			o = -1
			C = *(*int32)(unsafe.Add(a, uint32(b)+20))
			p = 0
			q = *(*int64)(unsafe.Add(a, uint32(b)+8))
			g = p - q&1
			if C|base.B2i32(g^q != p) != 0 {
				e = o
			} else {
				if g < 0 {
					e = o
				} else {
					r = -1
					s = *(*int64)(unsafe.Add(a, uint32(b)))
					t = s + base.I64_extend_i32_u(k)
					u = 0
					v = base.I64_extend_i32_u(base.B2i32(uint64(t) < uint64(s))) + g
					w = u - v&1
					if w < u {
						x = r
					} else {
						x = t
					}
					if w^v != 0 {
						y = r
					} else {
						y = x
					}
					e = y
				}
			}
		}
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
		D = Fn27786(m, b - -64, b+24, 1, b+60)
		a = m.M
		E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
		if (D|E)&65535 != 0 {
			l = 58
		} else {
			l = 0
		}
		f = l
	}
	m.G0 = b + 112
	if f != 0 {
		*(*int32)(unsafe.Add(a, _consts[107])) = f
	} else {
	}
	m.G0 = c + 16
	return
}
func Fn27790(m *base.Module, l0 int32) int64 {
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
		*(*int32)(unsafe.Add(c, _consts[107])) = d
		e = -1
	} else {
		h = *(*int64)(unsafe.Add(c, uint32(a)+8))
		e = h
	}
	m.G0 = a + 16
	return e
}
func Fn27826(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = *(*int32)(unsafe.Add(a, _consts[191]))
	if b == 0 {
		c = 25711880
		*(*int32)(unsafe.Add(a, _consts[191])) = c
		d = c
	} else {
		d = b
	}
	if uint32(l0) <= 76 {
		e = l0
	} else {
		e = 0
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[192]))))
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h = Fn27883(m, f+24459168, g)
	a = m.M
	return h
}
func Fn27916(m *base.Module, l0 int64) int32 {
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
func Fn27961(m *base.Module, l0 int32) int32 {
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
	E = 25711912
	F = *(*int32)(unsafe.Add(a, _consts[193]))
	if F != E {
		goto e
	}
f:
	k = *(*int32)(unsafe.Add(a, _consts[194]))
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
	N = Fn28033(m, b, c, 0)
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
	Fn27835(m)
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
	*(*int32)(unsafe.Add(a, _consts[107])) = 8
	A = -1
	goto w
}
func Fn28001(m *base.Module, l0 int32, l1 int64) {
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
func Fn28005(m *base.Module, l0 int32) int64 {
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
	f = Fn28003(m, a, 10, 1, int64(-9223372036854775807-1))
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 128
	return f
}
func Fn28024(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var k, f, c, g, a, h, d, i, j, e, l int32
	k = Fn28022(m, l0)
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
func Fn28053(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	d := m.M
	var c, a, b int64
	if l3&64 != 0 {
		a = 0
		b = l1 << (uint(base.I64_extend_i32_u(l3+-64)) % 64)
	} else {
		if l3 == 0 {
			a = l1
			b = l2
		} else {
			c = base.I64_extend_i32_u(l3)
			a = l1 << (uint(c) % 64)
			b = l2<<(uint(c)%64) | int64(uint64(l1)>>(uint(base.I64_extend_i32_u(64-l3))%64))
		}
	}
	*(*int64)(unsafe.Add(d, uint32(l0))) = a
	*(*int64)(unsafe.Add(d, uint32(l0)+8)) = b
	return
}
