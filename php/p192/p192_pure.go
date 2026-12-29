//go:build !arm64 && !amd64

package p192

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p191"
	"unsafe"
)

func Fn85(m *base.Module, l0 int32) int32 {
	a := m.M
	var P, Q, j, R, k, S, o, f, l, T, p, U, V, q, g, r int32
	var W, d, e, s, X, n, t, u, Y, v, Z, w, x, y, h, z int32
	var i, A, B, C, D, E, F, b, c, G, H, I, J, K, L, N int32
	var O int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = Fn9490(m, (P-int32(uint32(Q^-1)>>30)&1)<<4+56)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	k = j + 8
	Fn11602(m, k, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = o
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == o {
		goto a
	}
	l = j + 40
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if T&2 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if p == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*int32)(unsafe.Add(a, uint32(U+p)))
	q = V
d:
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	r = g + f<<4
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if W != 1 {
		goto e
	}
	y = f & 3
	if y != 0 {
		goto f
	}
	E = l
	F = g
g:
	if uint32((f-1)&268435455) < 3 {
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
	return k
b:
	return 0
c:
	q = l0 + 32
	goto d
e:
	d = l
	e = g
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
	h = l
	z = y
	i = g
l:
	aa = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h))) = ab
	A = 16
	B = h + A
	C = i + A
	D = z - 1
	if D != 0 {
		h = B
		z = D
		i = C
		goto l
	}
	E = B
	F = C
	goto g
}
func Fn97(m *base.Module, l0 int32) int32 {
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
	V = *(*int32)(unsafe.Add(a, _consts[0]))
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
func Fn168(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	if d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
b:
	Fn9528(m)
	a = m.M
	c = m.ExcPending
	if c == 0 {
		return
	}
a:
	return
c:
	e = Fn11261(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn169(m, l1, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return
}
func Fn200(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
c:
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn151(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	return
}
func Fn221(m *base.Module, l0 int32, l1 int32) {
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
	Fn217(m, b-16, i)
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
	Fn9528(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto d
	}
a:
	return
}
func Fn282(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	f := m.M
	var b, a int32
	var c, d, e int64
	if l0&3 == 0 {
		goto c
	}
a:
	a = 9367152
b:
	e = int64(*(*int32)(unsafe.Add(f, uint32(a+base.I32_wrap_i64(l1)<<2))))
	return l2 + e - 1
c:
	b = 9367088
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
func Fn283(m *base.Module, l0 int64, l1 int64) int64 {
	f := m.M
	var b, a int32
	var c, d, e int64
	if l0&3 == 0 {
		goto c
	}
a:
	a = 9367280
b:
	e = int64(*(*int32)(unsafe.Add(f, uint32(a+base.I32_wrap_i64(l1)<<2))))
	return e
c:
	b = 9367216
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
func Fn288(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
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
func Fn317(m *base.Module, l0 int32) {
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
	Fn9443(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
c:
	Fn9443(m, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto d
	}
a:
	return
e:
	Fn9443(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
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
	goto h
i:
	Fn9443(m, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn326(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn327(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, d int32
	b = Fn9498(m, 1, 224)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	base.MemoryCopy(m, b, l0, int32(224))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if c != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if d != 0 {
		goto d
	}
e:
	return b
a:
	return 0
b:
	f = Fn9499(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	goto e
}
func Fn335(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int64
	var c, d int32
	b = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	if uint64(b-2147483648) <= 18446744069414584319 {
		goto a
	}
	if l1 != 0 {
		goto b
	}
c:
	d = base.I32_wrap_i64(b)
d:
	return d
a:
	c = 0
	if l1 == c {
		d = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto c
}
func Fn375(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, b, c, i, d int32
	e = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if e != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	if b == 0 {
		goto b
	}
	d = b
c:
	return d
a:
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	g = Fn11511(m, 25528256, 8435396, f)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
d:
	return 0
b:
	c = Fn9271(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = c
	d = c
	goto c
}
func Fn388(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, c, e, i, f, d, j int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[5]))
	if b != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	if i != 0 {
		goto c
	}
	f = 0
d:
	d = f
e:
	if d != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
a:
	Fn9528(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
g:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = c
	if c != 0 {
		goto h
	}
	e = 0
i:
	d = e
	goto e
h:
	e = c + 8
	goto i
c:
	f = 25697500
	goto d
f:
	Fn389(m, l1, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto g
	}
	return
}
func Fn418(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, b, g, h, d, i, j, k, e int32
	c = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn9660(m, g, h, 8720550, 3, c, b)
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
func Fn419(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, b, g, h, d, i, j, k, e int32
	c = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn9660(m, g, h, 8392544, 8, c, b)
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
func Fn424(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, b, h, i, j, k, l, n, c, d int32
	_ = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if b == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if k != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if l != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+744))
	c = base.B2i32(n != 0)
a:
	if c != 0 {
		goto f
	}
	d = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	return
b:
	Fn9528(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
h:
	return
c:
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	i = Fn9987(m, h, 8892710, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto h
	}
	return
d:
	c = 0
	goto a
e:
	c = 1
	goto a
f:
	d = 3
	goto g
}
func Fn425(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
e:
	return
b:
	g = *(*int32)(unsafe.Add(a, _consts[8]))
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
func Fn429(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, b, g, h, i, j, c int32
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
	j = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if j != 0 {
		goto c
	}
	c = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c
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
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	h = Fn9987(m, g, 8892710, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	return
c:
	c = 3
	goto d
}
func Fn445(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, g, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		goto c
	}
d:
	d = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e != 0 {
		goto e
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f != 0 {
		goto g
	}
h:
	return
a:
	Fn28045(m, b)
	a = m.M
	goto b
c:
	Fn28045(m, c)
	a = m.M
	goto d
e:
	Fn15825(m, e)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto f
	}
	return
g:
	Fn28045(m, f)
	a = m.M
	goto h
}
func Fn476(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g int32
	_ = f
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(b, _consts[9]))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 12
	f = Fn9565(m, d, 9069318, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, e, b, f, g, d, h, i, c int32
	a = 0
	e = m.G0
	b = e - 4096
	m.G0 = b
	f = Fn447(m, l0, l1, b, l2, a, a, a, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		c = a
		goto b
	}
	d = Fn14348(m, b, l3)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d != 0 {
		c = d
		goto b
	}
	Fn446(m)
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
func Fn545(m *base.Module, l0 int32) int32 {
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
	d = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[10])))
	e = Fn16122(m, d, 1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e != 0 {
		b = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[11]))
	h = *(*int32)(unsafe.Add(a, _consts[12]))
	i = Fn15101(m, g, d, h)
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
func Fn548(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	if 7 < uint32(l0) {
		b = 0
		goto a
	}
	c = 2
	d = *(*int32)(unsafe.Add(a, uint32(l0<<(uint(c)%32))+uint32(_consts[13])))
	e = Fn16122(m, d, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e != 0 {
		b = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[11]))
	h = *(*int32)(unsafe.Add(a, _consts[12]))
	i = Fn15145(m, g, d, h)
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
func Fn553(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, i, f, d, e, j, k, g, h, l, n int32
	b = Fn28022(m, l0)
	a = m.M
	c = Fn9490(m, b&-8+24)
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
	Fn9596(m, l1, c)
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
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[14]))))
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
func Fn626(m *base.Module, l0 int32, l1 int32) int32 {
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
	a = Fn618(m, c<<3+56, f)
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
func Fn636(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.M
	var a, b, c, d, e, f int32
	a = l0
	b = l1
a:
	c = int32(*(*uint8)(unsafe.Add(g, uint32(a))))
	d = int32(*(*uint8)(unsafe.Add(g, uint32(b))))
	if c|d == 0 {
		goto b
	}
	e = 1
	if c == d {
		a = a + e
		b = b + e
		goto a
	}
	if uint32(d) < uint32(c) {
		goto c
	}
	f = -1
d:
	return f
b:
	return 0
c:
	f = 1
	goto d
}
func Fn637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn700(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b != 0 {
		goto b
	}
	d = Fn11261(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	Fn9582(m, l1, 8758779, 13, 23763920)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn9577(m, l1, 8618507, 13, 3053004)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return
b:
	Fn9528(m)
	a = m.M
	c = m.ExcPending
	if c == 0 {
		return
	}
a:
	return
}
func Fn795(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, j, S, o, k, T, p, f, l, U, q, V, W, r, g int32
	var s, X, d, e, t, Y, n, u, v, Z, w, aa, x, y, z, h int32
	var A, i, B, C, D, E, F, G, b, c, H, I, J, K, L, N int32
	var O, P int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = Fn9490(m, (Q-int32(uint32(R^-1)>>30)&1)<<4+136)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	o = 88
	base.MemoryFill(m, j, int32(0), o)
	k = j + o
	Fn11602(m, k, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = p
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == p {
		goto a
	}
	l = j + 120
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if U&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*int32)(unsafe.Add(a, uint32(V+q)))
	r = W
d:
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	s = g + f<<4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if X != 1 {
		goto e
	}
	z = f & 3
	if z != 0 {
		goto f
	}
	F = l
	G = g
g:
	if uint32((f-1)&268435455) < 3 {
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
	e = g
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
	h = l
	A = z
	i = g
l:
	ab = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h))) = ac
	B = 16
	C = h + B
	D = i + B
	E = A - 1
	if E != 0 {
		h = C
		A = E
		i = D
		goto l
	}
	F = C
	G = D
	goto g
}
func Fn852(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g int32
	_ = d
	if l0 == 4 {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	Fn9538(m, l1, 8898161, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[15]))
	b = 0
	d = Fn10008(m, c, b, 8633616, b)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
a:
	return
c:
	Fn11882(m, 8898161, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return
}
func Fn885(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g int32
	b = 100
	c = base.I32_div_u_s(l0, b)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0-c*b)+uint32(_consts[16]))))
	e = 4
	f = 3855
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = (d<<(uint(e)%32)|d)&f<<16 | (g<<(uint(e)%32)|g)&f
	return
}
func Fn960(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var b, a int32
	b = 0
	if uint32(l0-15) < 4294967282 {
		a = b
	} else {
		if uint32(l1-14) < 4294967283 {
			a = b
		} else {
			if uint32(l2-31) < 4294967266 {
				a = b
			} else {
				a = l1*30 + int32(uint32(l0*1461)>>2) + l2 + 2375444
			}
		}
	}
	return a
}
func Fn988(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, j, S, o, k, T, p, f, l, U, q, V, W, r, g int32
	var s, X, d, e, t, Y, n, u, v, Z, w, aa, x, y, z, h int32
	var A, i, B, C, D, E, F, G, b, c, H, I, J, K, L, N int32
	var O, P int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = Fn9490(m, (Q-int32(uint32(R^-1)>>30)&1)<<4+552)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	o = 504
	base.MemoryFill(m, j, int32(0), o)
	k = j + o
	Fn11602(m, k, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = p
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == p {
		goto a
	}
	l = j + 536
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if U&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*int32)(unsafe.Add(a, uint32(V+q)))
	r = W
d:
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	s = g + f<<4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if X != 1 {
		goto e
	}
	z = f & 3
	if z != 0 {
		goto f
	}
	F = l
	G = g
g:
	if uint32((f-1)&268435455) < 3 {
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
	e = g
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
	h = l
	A = z
	i = g
l:
	ab = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h))) = ac
	B = 16
	C = h + B
	D = i + B
	E = A - 1
	if E != 0 {
		h = C
		A = E
		i = D
		goto l
	}
	F = C
	G = D
	goto g
}
func Fn1089(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, d, j, e, f, g, k, h, b, l, n, o int32
	i = m.G0
	c = i - 16
	m.G0 = c
	d = Fn403(m, l0, c+15)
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
	n = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[n].(func(*base.Module, int32))(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn1092(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, l, y, f, z, g, n, o, b, c, p, q, h, A, r, s int32
	var B, t, C, d, j, u, v, w, e, k, x int32
	i = 0
	if l0 == i {
		f = i
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		f = i
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	f = y
c:
	if f == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if g != 0 {
		goto f
	}
	x = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	return 0
e:
	Fn1206(m, 11, 1)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return -1
	}
	return 0
f:
	n = 0
	if g == n {
		goto h
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if o == 0 {
		goto i
	}
	b = g
	c = o
	p = n
j:
	q = b + 1
	if 0 <= base.I32_extend8_s(c) {
		d = q
		goto b
	}
	h = -1
	A = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if -65 < A {
		e = h
		goto a
	}
	r = b + 2
	s = 224
	if c&s != s {
		d = r
		goto b
	}
	B = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	if -65 < B {
		e = h
		goto a
	}
	t = 240
	if c&t == t {
		goto k
	}
	d = b + 3
b:
	j = p + 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if u != 0 {
		b = d
		c = u
		p = j
		goto j
	}
	v = 0
	if v < j {
		goto l
	}
	w = v
m:
	e = w
a:
	k = e
d:
	x = k
	goto g
h:
	k = -1
	goto d
i:
	k = 0
	goto d
k:
	if c&248 != 240 {
		e = h
		goto a
	}
	C = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if -65 < C {
		e = h
		goto a
	}
	d = b + 4
	goto b
l:
	w = j
	goto m
}
func Fn1188(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, e, i, j, k, b, c, f, l, d, n, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto d
	}
	e = Fn12499(m, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = k - 16
	c = 0
	if b == c {
		d = c
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f == 0 {
		d = c
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	d = l
b:
	if d != 0 {
		goto f
	}
c:
	Fn397(m, b, e, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
d:
	Fn9528(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
e:
	Fn1206(m, 11, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
f:
	Fn402(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1206(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = f
	c = l0 - 1
	if uint32(c) <= 15 {
		goto a
	}
	b = 8593720
b:
	if l1 != 0 {
		goto c
	}
	Fn376(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	return
a:
	d = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[18])))
	b = d
	goto b
c:
	e = *(*int32)(unsafe.Add(a, _consts[19]))
	f = Fn9987(m, e, b, l0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
d:
	return
}
func Fn1299(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c, f int32
	b = l0 + 64
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if d == 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return 0
a:
	Fn1546(m, b, 1)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto b
	}
	return 0
}
func Fn1326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var a, d, e, c, f, g, h int32
	a = Fn1568(m)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	c = Fn1327(m, e, a, a, l2, l3, 0, l4)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = a
	return 0
a:
	return 0
b:
	return 4
c:
	Fn1575(m, l4, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn12484(m, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return c
}
func Fn1333(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn1334(m, l0, b)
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
	Fn1206(m, 11, 1)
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
func Fn1342(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		e = *(*int32)(unsafe.Add(a, uint32(b)+36))
		f = *(*int32)(unsafe.Add(a, uint32(e)))
		g = m.T0[f].(func(*base.Module, int32) int32)(m, b)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return 0
		}
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = g
		i = m.G0
		m.G0 = i + 32
		return 0
	}
}
func Fn1356(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1370(m *base.Module, l0 int32, l1 int32) int32 {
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
		Fn1206(m, 11, 1)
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
func Fn1373(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, c, g, h, i, j, k, d, l int32
	_ = i
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		c = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	c = f
a:
	if c == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[20]))
	i = Fn9574(m, l1, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = 0
	Fn1449(m, l0, k-16, d, d, d, 9908104)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	return 0
c:
	Fn1206(m, 11, 1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return -1
	}
b:
	return 0
}
func Fn1374(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, c, g, h, i, j, k, d, l int32
	_ = i
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		c = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	c = f
a:
	if c == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[21]))
	i = Fn9574(m, l1, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = 0
	Fn1449(m, l0, k-16, d, d, d, 9908104)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	return 0
c:
	Fn1206(m, 11, 1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return -1
	}
b:
	return 0
}
func Fn1439(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, i, c, j, k int32
	_ = j
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	c = 0
	j = Fn10008(m, c, c, 8512772, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
c:
	m.G0 = b + 16
	return
a:
	Fn9528(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto c
	}
b:
	return
}
func Fn1440(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, i, c, j, k int32
	_ = j
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	c = 0
	j = Fn10008(m, c, c, 8512670, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
c:
	m.G0 = b + 16
	return
a:
	Fn9528(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto c
	}
b:
	return
}
func Fn1516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, k, r, s, e, f, t, l, g, n, b, c, u, o, v, w int32
	var p, h, q, i, j, x, y int32
	_ = r
	d = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if d != 0 {
		goto d
	}
e:
	x = Fn11572(m, l0, l1, l2, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	return x
g:
	if l3 != 0 {
		goto h
	}
i:
	return 0
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto j
	}
	e = k
k:
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = *(*int32)(unsafe.Add(a, uint32(f+(t|e)<<2)))
	if l == -1 {
		goto l
	}
	g = l + f
	n = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if n == l1 {
		i = g
		goto b
	}
	b = g
	c = n
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if u != e {
		goto a
	}
	if c == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if o != v {
		goto a
	}
	w = Fn28009(m, c+16, l1+16, o)
	a = m.M
	if w == 0 {
		i = b
		goto b
	}
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p == -1 {
		goto n
	}
	h = p + f
	q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if q != l1 {
		b = h
		c = q
		goto m
	}
	i = h
b:
	j = i
c:
	if j != 0 {
		goto g
	}
	goto e
j:
	r = Fn11774(m, l1)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = s
	goto k
l:
	j = 0
	goto c
n:
	j = 0
	goto c
f:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	goto i
}
func Fn1521(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, e, b, g, h, c, i, j int32
	d = Fn1520(m, l0)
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
	c = Fn1218(m, e, 0)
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
	Fn11805(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto c
d:
	Fn11805(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto e
}
func Fn1547(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h, i, j int32
	if l1 != 0 {
		goto c
	}
	c = 0
d:
	b = Fn12550(m, l0, l2, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f == 16 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn1543(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = Fn12534(m, l0, l1, l2, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return i
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = d
	goto d
a:
	return 0
}
func Fn1572(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, g, o, p, q, h, r, i, s, j, k, e, t, u, l int32
	var f, c, n, v, w, x, y int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if b == 0 {
		goto c
	}
	d = base.I32_rotl(l1, int32(29))
	g = 0
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if o&4 != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i+(s|d)<<2)))
	if j == -1 {
		f = g
		goto a
	}
	k = j
g:
	e = k + i
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if t != d {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if u != 0 {
		goto d
	}
	c = e
e:
	if c == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn11315(m, v, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	Fn1575(m, l0, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	Fn12477(m, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
c:
	return
a:
	c = f
	goto e
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(d) < uint32(p) {
		goto h
	}
i:
	c = 0
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = q + d<<4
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
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l != -1 {
		k = l
		goto g
	}
	goto j
b:
	return
}
func Fn1609(m *base.Module, l0 int32) {
	a := m.M
	var F, c, G, j, d, i, H, I, k, l, J, x, K, n, o, L int32
	var y, f, b, g, N, z, O, p, q, P, A, Q, r, s, R, B int32
	var e, C, S, T, t, u, U, D, v, w, V, E, h int32
	F = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	c = F - 72
	Fn1589(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	j = l0 + 72
	d = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if H&4 != 0 {
		goto f
	}
	if uint32(i) <= uint32(d) {
		f = d
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = K + d*24 + 8
	o = d
g:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if L != 0 {
		f = o
		goto c
	}
	y = o + 1
	if i != y {
		n = n + 24
		o = y
		goto g
	}
h:
	f = i
c:
	if d != f {
		goto i
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = N & 4
	if z != 0 {
		goto j
	}
	if uint32(b) <= uint32(g) {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = g
	s = Q + g*24 + 8
k:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if R != 0 {
		e = r
		goto d
	}
	B = r + 1
	if b != B {
		r = B
		s = s + 24
		goto k
	}
a:
	return
e:
	return
f:
	if uint32(i) <= uint32(d) {
		f = d
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = I + d<<4 + 8
	l = d
l:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if J != 0 {
		f = l
		goto c
	}
	x = l + 1
	if i != x {
		k = k + 16
		l = x
		goto l
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	return
d:
	if uint32(b) <= uint32(e) {
		goto a
	}
	C = b - 1
	if z != 0 {
		goto m
	}
	if e == C {
		h = b
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = T + e*24 + 32
	w = e + 1
n:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if V == 0 {
		goto o
	}
	h = w
b:
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	goto a
j:
	if uint32(b) <= uint32(g) {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = g
	q = O + g<<4 + 8
p:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if P != 0 {
		e = p
		goto d
	}
	A = p + 1
	if b != A {
		p = A
		q = q + 16
		goto p
	}
	goto a
q:
	t = S + e<<4 + 24
	u = e + 1
r:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if U == 0 {
		goto s
	}
	h = u
	goto b
m:
	if e == C {
		h = b
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	goto q
s:
	D = u + 1
	if D != b {
		t = t + 16
		u = D
		goto r
	}
	h = b
	goto b
o:
	E = w + 1
	if E != b {
		v = v + 24
		w = E
		goto n
	}
	h = b
	goto b
}
func Fn1629(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c != 0 {
		goto c
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = Fn12685(m, l0, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = j
b:
	return b
c:
	d = -1
	e = Fn12685(m, l0, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e < 0 {
		b = d
		goto b
	}
	g = Fn12653(m, l0, 1, 9159778)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g < 0 {
		b = d
		goto b
	}
	goto d
a:
	return 0
}
func Fn1638(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, b, c, g, h, i, j, k int32
	_ = h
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
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c != 0 {
		goto d
	}
b:
	Fn1633(m, l0-40)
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
	Fn13254(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn400(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1743(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1789(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var b, c, a int32
	if l1 == 0 {
		a = l0
	} else {
		b = l0 - 7
		if 53 < uint32(b&255) {
			a = l0
		} else {
			if base.I32_wrap_i64(int64(base.Ui64(int64(15199858582094655))>>(uint(base.I64_extend_i32_u(b))%64)))&1 == 0 {
				a = l0
			} else {
				c = int32(*(*uint8)(unsafe.Add(d, uint32(b&255)+uint32(_consts[22]))))
				a = c
			}
		}
	}
	return a
}
func Fn1851(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, f, g, e, h, i int32
	b = l0 - 8
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c != 0 {
		goto b
	}
c:
	Fn11604(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if d != 0 {
		goto d
	}
	e = c
e:
	Fn9443(m, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto c
d:
	Fn9443(m, d)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		g = *(*int32)(unsafe.Add(a, uint32(b)))
		e = g
		goto e
	}
a:
	return
}
func Fn1892(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e, f, g, d, h, i, j int32
	_, _ = e, h
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b != 0 {
		goto b
	}
c:
	Fn9443(m, l0)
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
	h = Fn9235(m, d, 3)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto c
d:
	e = Fn9245(m, b, l0+36, c)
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
func Fn1894(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, e, f, g, b int32
	_ = f
	d = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c == 8192 {
		goto a
	}
	b = c
b:
	*(*uint8)(unsafe.Add(a, uint32(l0+b)+36)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b + 1
	return
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = Fn9245(m, e, l0+36, 8192)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		b = 0
		goto b
	}
	return
}
func Fn1979(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, e, a, f, g, h, i, j, c, k int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	a = Fn2041(m, l0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn1980(m, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(a)+24))
	m.T0[i].(func(*base.Module, int32))(m, a)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = g
d:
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
	c = 0
	goto d
}
func Fn1983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = Fn27780(m, d, e, c+8)
	a = m.M
	j = *(*int64)(unsafe.Add(a, uint32(c)+8))
	k = base.I64_div_u_s(j, e)
	m.G0 = c + 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = base.I32_wrap_i64(k) * 42
	i = Fn1984(m, l0, b+12)
	a = m.M
	m.G0 = b + 32
	return i
}
func Fn1987(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, e, a, f, g, h, i, j, c, k int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	a = Fn2041(m, l0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn1988(m, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(a)+24))
	m.T0[i].(func(*base.Module, int32))(m, a)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = g
d:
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
	c = 0
	goto d
}
func Fn1991(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, e, a, f, g, h, i, j, c, k int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	a = Fn2041(m, l0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn1992(m, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(a)+24))
	m.T0[i].(func(*base.Module, int32))(m, a)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = g
d:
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
	c = 0
	goto d
}
func Fn1998(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, e, a, f, g, h, i, j, c, k int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	a = Fn2041(m, l0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn1999(m, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(a)+24))
	m.T0[i].(func(*base.Module, int32))(m, a)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = g
d:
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
	c = 0
	goto d
}
func Fn2010(m *base.Module, l0 float64, l1 float64) float64 {
	a := m.M
	var d, o, h, i, p, q, r, s, b, e, t, j, k, u, v, w float64
	var x, c float64
	var y, f, l, z, A, g, n, B int32
	d = base.F64_mul(l0, float64(6.283185307179586))
	y = m.G0
	f = y - 16
	m.G0 = f
	l = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d))>>32)) & 2147483647
	if uint32(l) <= 1072243195 {
		if uint32(l) < 1044816030 {
			b = float64(1)
		} else {
			o = Fn27894(m, d, float64(0))
			a = m.M
			b = o
		}
	} else {
		if 2146435072 <= uint32(l) {
			b = base.F64_sub(d, d)
		} else {
			z = Fn27895(m, d, f)
			a = m.M
			h = *(*float64)(unsafe.Add(a, uint32(f)+8))
			i = *(*float64)(unsafe.Add(a, uint32(f)))
			switch z&3 - 1 {
			case 0:
				q = Fn27896(m, i, h, 1)
				a = m.M
				b = base.F64_neg(q)
			case 1:
				r = Fn27894(m, i, h)
				a = m.M
				b = base.F64_neg(r)
			case 2:
				s = Fn27896(m, i, h, 1)
				a = m.M
				b = s
			default:
				p = Fn27894(m, i, h)
				a = m.M
				b = p
			}
		}
	}
	m.G0 = f + 16
	e = base.F64_mul(l0, float64(3.141592653589793))
	A = m.G0
	g = A - 16
	m.G0 = g
	n = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if uint32(n) <= 1072243195 {
		if uint32(n) < 1044816030 {
			c = float64(1)
		} else {
			t = Fn27894(m, e, float64(0))
			a = m.M
			c = t
		}
	} else {
		if 2146435072 <= uint32(n) {
			c = base.F64_sub(e, e)
		} else {
			B = Fn27895(m, e, g)
			a = m.M
			j = *(*float64)(unsafe.Add(a, uint32(g)+8))
			k = *(*float64)(unsafe.Add(a, uint32(g)))
			switch B&3 - 1 {
			case 0:
				v = Fn27896(m, k, j, 1)
				a = m.M
				c = base.F64_neg(v)
			case 1:
				w = Fn27894(m, k, j)
				a = m.M
				c = base.F64_neg(w)
			case 2:
				x = Fn27896(m, k, j, 1)
				a = m.M
				c = x
			default:
				u = Fn27894(m, k, j)
				a = m.M
				c = u
			}
		}
	}
	m.G0 = g + 16
	return base.F64_add(base.F64_mul(b, float64(0.07999999821186066)), base.F64_add(base.F64_mul(c, float64(0.5)), float64(0.41999998688697815)))
}
func Fn2030(m *base.Module, l0 float64, l1 float64) float64 {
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
				i = Fn27894(m, c, float64(0))
				a = m.M
				b = i
			}
		} else {
			if 2146435072 <= uint32(g) {
				b = base.F64_sub(c, c)
			} else {
				p = Fn27895(m, c, d)
				a = m.M
				e = *(*float64)(unsafe.Add(a, uint32(d)+8))
				f = *(*float64)(unsafe.Add(a, uint32(d)))
				switch p&3 - 1 {
				case 0:
					k = Fn27896(m, f, e, 1)
					a = m.M
					b = base.F64_neg(k)
				case 1:
					l = Fn27894(m, f, e)
					a = m.M
					b = base.F64_neg(l)
				case 2:
					n = Fn27896(m, f, e, 1)
					a = m.M
					b = n
				default:
					j = Fn27894(m, f, e)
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
func Fn2035(m *base.Module, l0 int32) {
	a := m.M
	var b, d, c, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn9443(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if e == 0 {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
b:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	Fn9443(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
}
func Fn2050(m *base.Module, l0 int32, l1 int32) {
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
func Fn2053(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2054(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2067(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, e, a, f, g, h, i, j, c, k int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	a = Fn2041(m, l0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn2068(m, a, 1)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(a)+24))
	m.T0[i].(func(*base.Module, int32))(m, a)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = g
d:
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
	c = 0
	goto d
}
func Fn2076(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	a := m.M
	var b, c int64
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	c = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*float64)(unsafe.Add(a, uint32(l0)+40)) = l2
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	return 1
}
func Fn2080(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, e, a, f, g, h, i, j, c, k int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	a = Fn2041(m, l0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn2081(m, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(a)+24))
	m.T0[i].(func(*base.Module, int32))(m, a)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = g
d:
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
	c = 0
	goto d
}
func Fn2089(m *base.Module, l0 int32, l1 int32) int32 {
	var b, d, a, e, c int32
	b = 9303238
	if l0 <= 0 {
		a = b
		goto a
	}
	if l1 <= 0 {
		a = b
		goto a
	}
	d = base.I32_div_u_s(int32(2147483647), l1)
	if uint32(l0) <= uint32(d) {
		c = 0
		goto b
	}
	a = 9303341
a:
	Fn2109(m, 4, a, 0)
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	c = 1
b:
	return c
c:
	return 0
}
func Fn2090(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2091(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, e, a, f, g, h, i, j, c, k int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	a = Fn2041(m, l0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn2092(m, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(a)+24))
	m.T0[i].(func(*base.Module, int32))(m, a)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = g
d:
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
	c = 0
	goto d
}
func Fn2105(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, e, a, f, g, h, i, j, c, k int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	a = Fn2041(m, l0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	g = Fn2103(m, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(a)+24))
	m.T0[i].(func(*base.Module, int32))(m, a)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = g
d:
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
	c = 0
	goto d
}
func Fn2107(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k int32
	_ = h
	c = m.G0
	b = c - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	d = Fn11851(m, b+12, l1, l2)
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
	Fn9443(m, j)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn2163(m *base.Module, l0 int32, l1 int32) {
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
func Fn2164(m *base.Module, l0 int32, l1 int32) {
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
func Fn2166(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d, h, e, f, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l2 != 0 {
		a = l1
		d = c
		for {
			h = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
			e = h ^ d*16777619
			f = a + 1
			if uint32(f) < uint32(l1+l2) {
				a = f
				d = e
				continue
			}
			break
			break
		}
		g = e
	} else {
		g = c
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	return
}
func Fn2168(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d, h, e, f, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l2 != 0 {
		a = l1
		d = c
		for {
			h = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
			e = (d ^ h) * 16777619
			f = a + 1
			if uint32(f) < uint32(l1+l2) {
				a = f
				d = e
				continue
			}
			break
			break
		}
		g = e
	} else {
		g = c
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	return
}
func Fn2170(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, d, h, e, f int64
	var a, g int32
	c = *(*int64)(unsafe.Add(b, uint32(l0)))
	if l2 != 0 {
		a = l1
		d = c
		for {
			h = int64(*(*uint8)(unsafe.Add(b, uint32(a))))
			e = h ^ d*1099511628211
			g = a + 1
			if uint32(g) < uint32(l1+l2) {
				a = g
				d = e
				continue
			}
			break
			break
		}
		f = e
	} else {
		f = c
	}
	*(*int64)(unsafe.Add(b, uint32(l0))) = f
	return
}
func Fn2172(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, d, h, e, f int64
	var a, g int32
	c = *(*int64)(unsafe.Add(b, uint32(l0)))
	if l2 != 0 {
		a = l1
		d = c
		for {
			h = int64(*(*uint8)(unsafe.Add(b, uint32(a))))
			e = (d ^ h) * 1099511628211
			g = a + 1
			if uint32(g) < uint32(l1+l2) {
				a = g
				d = e
				continue
			}
			break
			break
		}
		f = e
	} else {
		f = c
	}
	*(*int64)(unsafe.Add(b, uint32(l0))) = f
	return
}
func Fn2234(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 81985529216486895
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -81985529216486896
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1167088121787636991
	return
}
func Fn2246(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = -4685344894838272089
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 7518782744944446257
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -644479594506691305
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3926247204440088280
	return
}
func Fn2256(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b int32
	var e, f, g, h int64
	d = m.G0
	c = -64
	b = d + c
	m.G0 = b
	Fn2255(m, b, l1)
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
func Fn2257(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e int32
	var f, g, h int64
	d = m.G0
	c = -64
	b = d + c
	m.G0 = b
	Fn2255(m, b, l1)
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
func Fn2262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, f, g, e, b int32
	if l1 != 101 {
		b = -1
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		d = Fn2306(m, l0, l2, 9131629)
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
func Fn2270(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	base.MemoryFill(m, l0+24, int32(0), int32(80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -1110518062304271993
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -81985529216486896
	*(*int64)(unsafe.Add(a, uint32(l0))) = 81985529216486895
	return
}
func Fn2271(m *base.Module, l0 int32, l1 int32) {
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
func Fn2277(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, c, f, d, a int32
	if l1 != 2 {
		a = -1
	} else {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		c = Fn2306(m, l0, l2, 8719962)
		b = m.M
		if c != 0 {
			a = c
		} else {
			f = *(*int32)(unsafe.Add(b, uint32(e)+96))
			if 64 <= uint32(f) {
				d = -2000
			} else {
				d = 0
			}
			a = d
		}
	}
	return a
}
func Fn2286(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int64
	b = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = b
	c = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = c
	d = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = d
	e = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = g
	return 0
}
func Fn2360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn8929(m, 8426358, 8192, 8912773, 0)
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
func Fn2361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn8929(m, 8426358, 8192, 8912730, 0)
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
func Fn2362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn8929(m, 8426358, 8192, 8912815, 0)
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
func Fn2374(m *base.Module, l0 int32) {
	a := m.M
	var g, b, d, e, h, i, f, c, j, k, l int32
	if l0 != 0 {
		goto a
	}
b:
	return
a:
	g = m.G0
	b = g - 16
	m.G0 = b
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = b + 12
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h <= d {
		goto c
	}
d:
	c = 0
e:
	if c != 0 {
		goto f
	}
g:
	m.G0 = b + 16
	goto b
c:
	if l0 != 0 {
		goto h
	}
	f = 1
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	goto d
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == 657779934 {
		c = l0
		goto e
	}
	f = 3
	goto i
f:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.T0[k].(func(*base.Module, int32))(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto g
	}
	return
}
func Fn2426(m *base.Module, l0 int32) {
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
	Fn11805(m, l0+88)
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
func Fn2438(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn9987(m, c, 8901043, c)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return 0
	}
c:
	return 0
b:
	d = 0
	h = Fn9987(m, d, 8906408, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	return 0
}
func Fn2451(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, b, d, g, h int32
	Fn11604(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if c != 0 {
		goto c
	}
d:
	b = l0 - 32
	if b != 0 {
		goto e
	}
f:
	return
a:
	return
c:
	Fn9443(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	goto d
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	Fn2376(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto f
g:
	Fn23998(m, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, a, e, f, c, g int32
	_ = e
	d = m.G0
	a = d - 1040
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l3
	e = Fn9115(m, a+16, 1024, l2, l3)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if l0 != 0 {
		goto b
	}
	c = 0
c:
	Fn2382(m, c, l1, a+16)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = a + 1040
		return
	}
a:
	return
b:
	c = l0 + 48
	goto c
}
func Fn2476(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, b, g, h, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn2378(m, f-8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if b != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
a:
	Fn9528(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
b:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h&64 != 0 {
		goto d
	}
	c = 262
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c
	return
d:
	c = 6
	goto e
}
func Fn2545(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, a, f, c, d, g, h int32
	e = m.G0
	a = e - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	Fn26087(m, l0, l1, l2, a+12)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = -1
b:
	d = c + 1
	g = Fn26090(m, l0)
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
func Fn2555(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 16
	Fn11878(m, 0, 8942439, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
c:
	m.G0 = b + 16
	return
a:
	Fn9528(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto c
	}
b:
	return
}
func Fn2597(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, g, b, h, i, j, c, k int32
	_ = i
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = m.T0[e].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 25705534 {
		goto b
	}
	b = 25539268
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	i = Fn9574(m, l0, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn2376(m, c-16)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(c-8))) = l1
		return
	}
a:
	return
b:
	b = 25539272
	goto c
}
func Fn2835(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = c + 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if d != 0 {
		goto a
	}
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if b != 0 {
		goto c
	}
d:
	return
a:
	Fn11805(m, l0+88)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
		goto b
	}
e:
	return
c:
	Fn9443(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	goto d
}
func Fn2853(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, c int32
	d = m.G0
	b = d - 16
	m.G0 = b
	Fn2376(m, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn2852(m, l0, b+12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	c = 4
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c
	m.G0 = b + 16
	return
a:
	return
b:
	c = 1
	goto c
}
func Fn2859(m *base.Module, l0 int32, l1 int32) {
	e := m.M
	var A, i, B, C, D, d, E, l, F, G, H, j, g, b, a, h int32
	var n, I, o, p, q int32
	var r, s, t, u, v, w, x, y, z, c, k, f float64
	A = m.G0
	i = A - 16
	m.G0 = i
	Fn2376(m, 0)
	e = m.M
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	C = Fn2852(m, l0, i+12)
	e = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	if C == -1 {
		goto f
	}
	d = *(*int32)(unsafe.Add(e, uint32(i)+12))
	r = float64(-1.23456789e+08)
	if uint32(d) <= 55295 {
		goto g
	}
	if uint32(d) <= 65535 {
		goto h
	}
	if 1114111 < uint32(d) {
		j = 4756
		goto c
	}
	G = int32(*(*uint16)(unsafe.Add(e, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[23]))))
	H = int32(*(*uint16)(unsafe.Add(e, uint32(int32(uint32(d)>>4)&126+G<<1)+uint32(_consts[24]))))
	j = d&31 + H<<2
c:
	g = int32(*(*uint16)(unsafe.Add(e, uint32(j<<1)+uint32(_consts[24]))))
	b = int32(uint32(g) >> 6)
	if b == 0 {
		k = r
		goto d
	}
	if uint32(g) <= 703 {
		goto i
	}
	if uint32(g) <= 1343 {
		goto j
	}
	if uint32(g) <= 11263 {
		goto k
	}
	if uint32(g) <= 30719 {
		goto l
	}
	if uint32(g) <= 49151 {
		goto m
	}
	if uint32(g) <= 51455 {
		goto n
	}
	if uint32(g) <= 52991 {
		goto o
	}
	if 54015 < uint32(g) {
		k = r
		goto d
	}
	p = 1
	k = base.F64_div(base.F64_convert_i32_u(b<<(uint(p)%32)&6|p), base.F64_convert_i32_u(int32(32)<<(uint(int32(uint32(b-828)>>2))%32)))
d:
	f = k
a:
	*(*float64)(unsafe.Add(e, uint32(l1))) = f
	q = 5
p:
	*(*int32)(unsafe.Add(e, uint32(l1)+8)) = q
	m.G0 = i + 16
	return
e:
	return
f:
	q = 1
	goto p
g:
	E = int32(*(*uint16)(unsafe.Add(e, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[24]))))
	j = d&31 + E<<2
	goto c
h:
	if uint32(d) < 56320 {
		goto q
	}
	l = 0
r:
	F = int32(*(*uint16)(unsafe.Add(e, uint32(int32(uint32(d)>>4)&268435454+l)+uint32(_consts[24]))))
	j = d&31 + F<<2
	goto c
q:
	l = 640
	goto r
i:
	f = base.F64_convert_i32_u(b - 1)
	goto a
j:
	f = base.F64_convert_i32_u(b - 11)
	goto a
k:
	f = base.F64_convert_i32_u(b - 21)
	goto a
l:
	f = base.F64_div(base.F64_convert_i32_s(int32(uint32(b)>>4)-12), base.F64_convert_i32_u(b&15+1))
	goto a
m:
	s = base.F64_convert_i32_u(int32(uint32(b)>>5) - 14)
	a = b & 31
	if uint32(a) < 2 {
		goto s
	}
	t = base.F64_mul(s, float64(10000))
	if uint32(a) < 6 {
		c = t
		h = a - 2
		goto b
	}
	u = base.F64_mul(t, float64(10000))
	if uint32(a) < 10 {
		c = u
		h = a - 6
		goto b
	}
	v = base.F64_mul(u, float64(10000))
	if uint32(a) < 14 {
		c = v
		h = a - 10
		goto b
	}
	w = base.F64_mul(v, float64(10000))
	if uint32(a) < 18 {
		c = w
		h = a - 14
		goto b
	}
	x = base.F64_mul(w, float64(10000))
	if uint32(a) < 22 {
		c = x
		h = a - 18
		goto b
	}
	y = base.F64_mul(x, float64(10000))
	if uint32(a) < 26 {
		c = y
		h = a - 22
		goto b
	}
	z = base.F64_mul(y, float64(10000))
	if uint32(a) < 30 {
		c = z
		h = a - 26
		goto b
	}
	c = base.F64_mul(z, float64(10000))
	h = a - 30
b:
	switch h - 1 {
	case 0:
	case 1:
		goto t
	case 2:
		goto u
	default:
		k = c
		goto d
	}
	f = base.F64_mul(c, float64(10))
	goto a
t:
	f = base.F64_mul(c, float64(100))
	goto a
u:
	f = base.F64_mul(c, float64(1000))
	goto a
s:
	c = s
	h = a + 2
	goto b
n:
	n = 2
	I = *(*int32)(unsafe.Add(e, uint32(b&3<<(uint(n)%32))+uint32(_consts[25])))
	f = base.F64_convert_i32_u(I * (int32(uint32(b)>>(uint(n)%32)) - 191))
	goto a
o:
	o = 1
	f = base.F64_div(base.F64_convert_i32_u(b<<(uint(o)%32)&6|o), base.F64_convert_i32_u(int32(20)<<(uint(int32(uint32(b-804)>>2))%32)))
	goto a
}
func Fn2862(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, c, d, j, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	Fn2376(m, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn2852(m, l0, b+12)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(c) < 1114112 {
		goto c
	}
	d = c
d:
	j = Fn26386(m, 24136932, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	e = 4
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	m.G0 = b + 16
	return
a:
	return
b:
	e = 1
	goto e
c:
	d = int32(uint32(c) >> 4)
	goto d
}
func Fn2880(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, c, j, k, l, a, n, e, o, p, q, d, f, r, s, g int32
	var h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	Fn2376(m, 0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = Fn2852(m, l0, c+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		goto c
	}
	a = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(a) <= 55295 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	if 1114111 < uint32(a) {
		d = 6052
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[26]))))
	q = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[27]))))
	d = a&31 + q<<2
a:
	f = 1
	r = int32(*(*uint16)(unsafe.Add(b, uint32(d<<(uint(f)%32))+uint32(_consts[27]))))
	s = *(*int32)(unsafe.Add(b, uint32(r<<2)+uint32(_consts[28])))
	if s&f != 0 {
		goto f
	}
	g = 2
g:
	h = g
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	m.G0 = c + 16
	return
b:
	return
c:
	h = 1
	goto h
d:
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[27]))))
	d = a&31 + n<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	e = 0
j:
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[27]))))
	d = a&31 + o<<2
	goto a
i:
	e = 640
	goto j
f:
	g = 3
	goto g
}
func Fn2881(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, c, i, j, k, a, l, e, n, o, p, d, q, f, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	Fn2376(m, 0)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = Fn2852(m, l0, c+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == -1 {
		goto c
	}
	a = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(a) <= 55295 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	if 1114111 < uint32(a) {
		d = 4756
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[23]))))
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+o<<1)+uint32(_consts[24]))))
	d = a&31 + p<<2
a:
	q = int32(*(*uint16)(unsafe.Add(b, uint32(d<<1)+uint32(_consts[24]))))
	if q&31 == 2 {
		goto f
	}
	f = 2
g:
	g = f
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
	m.G0 = c + 16
	return
b:
	return
c:
	g = 1
	goto h
d:
	l = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[24]))))
	d = a&31 + l<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	e = 0
j:
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[24]))))
	d = a&31 + n<<2
	goto a
i:
	e = 640
	goto j
f:
	f = 3
	goto g
}
func Fn2884(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, c, i, j, k, a, l, e, n, o, p, d, q, f, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	Fn2376(m, 0)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = Fn2852(m, l0, c+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == -1 {
		goto c
	}
	a = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(a) <= 55295 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	if 1114111 < uint32(a) {
		d = 4756
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[23]))))
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+o<<1)+uint32(_consts[24]))))
	d = a&31 + p<<2
a:
	q = int32(*(*uint16)(unsafe.Add(b, uint32(d<<1)+uint32(_consts[24]))))
	if q&31 == 9 {
		goto f
	}
	f = 2
g:
	g = f
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
	m.G0 = c + 16
	return
b:
	return
c:
	g = 1
	goto h
d:
	l = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[24]))))
	d = a&31 + l<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	e = 0
j:
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[24]))))
	d = a&31 + n<<2
	goto a
i:
	e = 640
	goto j
f:
	f = 3
	goto g
}
func Fn2887(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var j, c, k, l, n, a, f, o, g, p, q, r, d, s, e, h int32
	var i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	Fn2376(m, 0)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = Fn2852(m, l0, c+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto d
	}
	a = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = 1
	if base.B2i32(uint32(a-97) < 4294967270)&base.B2i32(uint32(a-65) <= 37) != 0 {
		e = f
		goto c
	}
	if base.B2i32(uint32(a-65345) < 4294967270)&base.B2i32(uint32(a-65313) <= 37) != 0 {
		e = f
		goto c
	}
	if uint32(a) <= 55295 {
		goto e
	}
	if uint32(a) <= 65535 {
		goto f
	}
	if 1114111 < uint32(a) {
		d = 4756
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[23]))))
	r = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+q<<1)+uint32(_consts[24]))))
	d = a&31 + r<<2
a:
	s = int32(*(*uint16)(unsafe.Add(b, uint32(d<<1)+uint32(_consts[24]))))
	e = base.B2i32(s&31 == 9)
c:
	if e != 0 {
		goto g
	}
	h = 2
h:
	i = h
i:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = i
	m.G0 = c + 16
	return
b:
	return
d:
	i = 1
	goto i
e:
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[24]))))
	d = a&31 + o<<2
	goto a
f:
	if uint32(a) < 56320 {
		goto j
	}
	g = 0
k:
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+g)+uint32(_consts[24]))))
	d = a&31 + p<<2
	goto a
j:
	g = 640
	goto k
g:
	h = 3
	goto h
}
func Fn2890(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, c, j, k, l, a, n, e, o, p, q, d, r, f, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	Fn2376(m, 0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = Fn2852(m, l0, c+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		goto c
	}
	a = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(a) <= 159 {
		goto d
	}
	if uint32(a) <= 55295 {
		goto e
	}
	if uint32(a) <= 65535 {
		goto f
	}
	if 1114111 < uint32(a) {
		d = 4756
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[23]))))
	q = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[24]))))
	d = a&31 + q<<2
a:
	r = int32(*(*uint16)(unsafe.Add(b, uint32(d<<1)+uint32(_consts[24]))))
	f = base.B2i32(r&31 == 12)
g:
	if f != 0 {
		goto h
	}
	g = 2
i:
	h = g
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	m.G0 = c + 16
	return
b:
	return
c:
	h = 1
	goto j
d:
	f = base.B2i32(a == 9) | base.B2i32(a == 32)
	goto g
e:
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[24]))))
	d = a&31 + n<<2
	goto a
f:
	if uint32(a) < 56320 {
		goto k
	}
	e = 0
l:
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[24]))))
	d = a&31 + o<<2
	goto a
k:
	e = 640
	goto l
h:
	g = 3
	goto i
}
func Fn2892(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var j, c, k, l, n, a, f, o, g, p, q, r, d, s, e, h int32
	var i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	Fn2376(m, 0)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = Fn2852(m, l0, c+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto d
	}
	a = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = 1
	if uint32(a) <= 55295 {
		goto e
	}
	if uint32(a) <= 65535 {
		goto f
	}
	if 1114111 < uint32(a) {
		d = 4756
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[23]))))
	r = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+q<<1)+uint32(_consts[24]))))
	d = a&31 + r<<2
a:
	s = int32(*(*uint16)(unsafe.Add(b, uint32(d<<1)+uint32(_consts[24]))))
	if f<<(uint(s)%32)&28672 != 0 {
		e = f
		goto c
	}
	if 159 < a {
		e = 0
		goto c
	}
	e = base.B2i32(a&-4 == 28) | base.B2i32(a == 133) | base.B2i32(uint32(a-9) < 5)
c:
	if e != 0 {
		goto g
	}
	h = 2
h:
	i = h
i:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = i
	m.G0 = c + 16
	return
b:
	return
d:
	i = 1
	goto i
e:
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[24]))))
	d = a&31 + o<<2
	goto a
f:
	if uint32(a) < 56320 {
		goto j
	}
	g = 0
k:
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+g)+uint32(_consts[24]))))
	d = a&31 + p<<2
	goto a
j:
	g = 640
	goto k
g:
	h = 3
	goto h
}
func Fn2893(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, c, j, k, l, a, n, e, o, p, q, d, f, r, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	Fn2376(m, 0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = Fn2852(m, l0, c+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		goto c
	}
	a = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(a) <= 55295 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	if 1114111 < uint32(a) {
		d = 4756
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[23]))))
	q = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[24]))))
	d = a&31 + q<<2
a:
	f = 1
	r = int32(*(*uint16)(unsafe.Add(b, uint32(d<<(uint(f)%32))+uint32(_consts[24]))))
	if int32(base.Ui32(int32(28672))>>(uint(r)%32))&f != 0 {
		goto f
	}
	g = 2
g:
	h = g
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	m.G0 = c + 16
	return
b:
	return
c:
	h = 1
	goto h
d:
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[24]))))
	d = a&31 + n<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	e = 0
j:
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[24]))))
	d = a&31 + o<<2
	goto a
i:
	e = 640
	goto j
f:
	g = 3
	goto g
}
func Fn2894(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, c, l, n, o, a, f, p, g, q, r, s, d, t, e, h int32
	var i, j int32
	k = m.G0
	c = k - 16
	m.G0 = c
	Fn2376(m, 0)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = Fn2852(m, l0, c+12)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == -1 {
		goto e
	}
	a = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = 1
	if uint32(a) <= 55295 {
		goto f
	}
	if uint32(a) <= 65535 {
		goto g
	}
	if 1114111 < uint32(a) {
		d = 4756
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[23]))))
	s = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+r<<1)+uint32(_consts[24]))))
	d = a&31 + s<<2
a:
	t = int32(*(*uint16)(unsafe.Add(b, uint32(d<<1)+uint32(_consts[24]))))
	if f<<(uint(t)%32)&28672 != 0 {
		goto h
	}
	if 22 < uint32(a-9) {
		e = 0
		goto c
	}
	e = base.B2i32(uint32(a-28) < 4294967282)
c:
	h = e
i:
	if h != 0 {
		goto j
	}
	i = 2
k:
	j = i
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = j
	m.G0 = c + 16
	return
b:
	return
e:
	j = 1
	goto l
f:
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[24]))))
	d = a&31 + p<<2
	goto a
g:
	if uint32(a) < 56320 {
		goto m
	}
	g = 0
n:
	q = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+g)+uint32(_consts[24]))))
	d = a&31 + q<<2
	goto a
m:
	g = 640
	goto n
h:
	if a == 160 {
		goto d
	}
	if a == 8239 {
		goto d
	}
	if a != 8199 {
		e = f
		goto c
	}
d:
	h = 0
	goto i
j:
	i = 3
	goto k
}
func Fn2899(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, c, j, k, l, a, n, e, o, p, q, d, f, r, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	Fn2376(m, 0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = Fn2852(m, l0, c+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		goto c
	}
	a = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(a) <= 55295 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	if 1114111 < uint32(a) {
		d = 3796
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[29]))))
	q = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[30]))))
	d = a&31 + q<<2
a:
	f = 1
	r = int32(*(*uint16)(unsafe.Add(b, uint32(d<<(uint(f)%32))+uint32(_consts[30]))))
	if int32(uint32(r)>>12)&f != 0 {
		goto f
	}
	g = 2
g:
	h = g
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	m.G0 = c + 16
	return
b:
	return
c:
	h = 1
	goto h
d:
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[30]))))
	d = a&31 + n<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	e = 0
j:
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[30]))))
	d = a&31 + o<<2
	goto a
i:
	e = 640
	goto j
f:
	g = 3
	goto g
}
func Fn2900(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, c, k, d, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	Fn2376(m, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn2852(m, l0, b+12)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = 1
	k = Fn26114(m, j, c)
	a = m.M
	if int32(uint32(k)>>24)&c != 0 {
		goto c
	}
	d = 2
d:
	e = d
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	m.G0 = b + 16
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
func Fn2901(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, c, k, d, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	Fn2376(m, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn2852(m, l0, b+12)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = 1
	k = Fn26114(m, j, c)
	a = m.M
	if int32(uint32(k)>>25)&c != 0 {
		goto c
	}
	d = 2
d:
	e = d
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	m.G0 = b + 16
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
func Fn2905(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, c, h, i, j, a, k, e, l, n, o, d, p, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	Fn2376(m, 0)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = Fn2852(m, l0, c+12)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == -1 {
		goto c
	}
	a = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(a) <= 55295 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	if 1114111 < uint32(a) {
		d = 3796
		goto a
	}
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[29]))))
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+n<<1)+uint32(_consts[30]))))
	d = a&31 + o<<2
a:
	p = int32(*(*uint16)(unsafe.Add(b, uint32(d<<1)+uint32(_consts[30]))))
	*(*int32)(unsafe.Add(b, uint32(l1))) = p & 31
	f = 4
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	m.G0 = c + 16
	return
b:
	return
c:
	f = 1
	goto f
d:
	k = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[30]))))
	d = a&31 + k<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto g
	}
	e = 0
h:
	l = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[30]))))
	d = a&31 + l<<2
	goto a
g:
	e = 640
	goto h
}
func Fn2906(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, c, h, i, j, a, k, e, l, n, o, d, p, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	Fn2376(m, 0)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = Fn2852(m, l0, c+12)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == -1 {
		goto c
	}
	a = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(a) <= 55295 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	if 1114111 < uint32(a) {
		d = 4756
		goto a
	}
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[23]))))
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+n<<1)+uint32(_consts[24]))))
	d = a&31 + o<<2
a:
	p = int32(*(*uint16)(unsafe.Add(b, uint32(d<<1)+uint32(_consts[24]))))
	*(*int32)(unsafe.Add(b, uint32(l1))) = p & 31
	f = 4
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	m.G0 = c + 16
	return
b:
	return
c:
	f = 1
	goto f
d:
	k = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[24]))))
	d = a&31 + k<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto g
	}
	e = 0
h:
	l = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[24]))))
	d = a&31 + l<<2
	goto a
g:
	e = 640
	goto h
}
func Fn2907(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, c int32
	d = m.G0
	b = d - 16
	m.G0 = b
	Fn2376(m, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn2852(m, l0, b+12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = Fn25694(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	c = 4
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c
	m.G0 = b + 16
	return
a:
	return
b:
	c = 1
	goto c
}
func Fn2908(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var j, c, k, l, n, a, o, e, p, q, r, d, f, g, h, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	Fn2376(m, 0)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = Fn2852(m, l0, c+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto c
	}
	a = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(a) <= 55295 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	if 1114111 < uint32(a) {
		d = 4756
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[23]))))
	r = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+q<<1)+uint32(_consts[24]))))
	d = a&31 + r<<2
a:
	f = 1
	g = int32(*(*uint16)(unsafe.Add(b, uint32(d<<(uint(f)%32))+uint32(_consts[24]))))
	if 704 <= uint32(g) {
		goto f
	}
	h = int32(uint32(g)>>6) - f
g:
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	i = 4
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = i
	m.G0 = c + 16
	return
b:
	return
c:
	i = 1
	goto h
d:
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[24]))))
	d = a&31 + o<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	e = 0
j:
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[24]))))
	d = a&31 + p<<2
	goto a
i:
	e = 640
	goto j
f:
	h = -1
	goto g
}
func Fn2977(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, b, j, k, c, l, n int32
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = Fn2967(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = Fn2985(m, g, 1)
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
	l = Fn3537(m, l0)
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
	j = Fn3537(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = j
	goto d
}
func Fn2996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, a, e, f, d int32
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	a = Fn2986(m, l1, l3+1)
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
func Fn3066(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, c, g, h, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	switch e - 10 {
	case 0:
		goto a
	default:
	case 18:
		d = 1
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+51)) = uint8(c)
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	d = c
b:
	return d
a:
	Fn3072(m, l0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return 1
	}
	return 0
}
func Fn3096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, c, d int32
	a = Fn3088(m, l0, l1, l2, l3)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	if a == 0 {
		goto c
	}
	if uint32(l3) <= uint32(a) {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if d != 40 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 2
	return a + 1
b:
	return 0
c:
	return 0
a:
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 1
	return a
}
func Fn3101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var f, u, h, k, l, n, i, j, e, v, o, p, g, w, q, r int32
	var s, d, b, t, a, x, y int32
	f = l2 + 1
	u = m.G0
	h = u - 16
	m.G0 = h
	*(*int32)(unsafe.Add(c, uint32(h)+12)) = f
	if uint32(l3) <= uint32(f) {
		goto d
	}
	k = int32(*(*uint8)(unsafe.Add(c, uint32(f))))
	l = base.I32_extend8_s(k)
	if 0 <= l {
		goto e
	}
	d = 1
	b = Fn3083(m, h+12, l3)
	c = m.M
	if b == 2097151 {
		a = d
		goto a
	}
	if uint32(b) <= 12271 {
		goto f
	}
	if uint32(b) < 12289 {
		goto b
	}
	if uint32(b) <= 64975 {
		goto g
	}
	if uint32(b) < 65008 {
		goto b
	}
	if uint32(b) < 65534 {
		a = d
		goto a
	}
	if uint32(b-65536) < 1048576 {
		a = d
		goto a
	}
b:
	t = b - 8204
	if 53 <= uint32(t) {
		goto h
	}
	a = base.I32_wrap_i64(int64(base.Ui64(int64(6755399441055747)) >> (uint(base.I64_extend_i32_u(t)) % 64)))
a:
	m.G0 = h + 16
	if a&1 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(c, uint32(l1)+12)) = 64
	*(*int32)(unsafe.Add(c, uint32(l1)+56)) = 12
	*(*int32)(unsafe.Add(c, uint32(l1)+4)) = 1
	return f
d:
	a = 0
	goto a
e:
	if k != 92 {
		goto j
	}
	q = 1
	r = l2 + 2
	if uint32(l3) <= uint32(r) {
		a = q
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(c, uint32(r))))
	if 14 <= uint32(s) {
		a = q
		goto a
	}
	a = int32(base.Ui32(int32(3071)) >> (uint(s) % 32))
	goto a
j:
	if k != 45 {
		g = l
		goto c
	}
	n = l2 + 2
	if uint32(l3) <= uint32(n) {
		goto k
	}
	i = int32(*(*uint8)(unsafe.Add(c, uint32(n))))
	j = base.I32_extend8_s(i)
	if j < 0 {
		g = j
		goto c
	}
	if j == 45 {
		goto l
	}
	e = 1
	v = int32(*(*uint8)(unsafe.Add(c, uint32(i)+uint32(_consts[31]))))
	if v == e {
		a = e
		goto a
	}
	if i == 0 {
		a = e
		goto a
	}
	if i != 92 {
		g = j
		goto c
	}
	o = l2 + 3
	if uint32(l3) <= uint32(o) {
		a = e
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(c, uint32(o))))
	if 13 < uint32(p) {
		a = e
		goto a
	}
	if int32(1)<<(uint(p)%32)&13312 == 0 {
		a = e
		goto a
	}
	g = 92
c:
	w = int32(*(*uint8)(unsafe.Add(c, uint32(g&255)+uint32(_consts[31]))))
	a = base.B2i32(g == 0) | base.B2i32(w == 1)
	goto a
k:
	a = 0
	goto a
l:
	a = 1
	goto a
f:
	if uint32(b) <= 8191 {
		goto m
	}
	if uint32(b) < 8304 {
		goto b
	}
	if 4294964624 <= uint32(b-11264) {
		goto b
	}
	a = d
	goto a
m:
	if 894 < uint32(b) {
		a = d
		goto a
	}
	if 645 <= uint32(b-248) {
		goto b
	}
	a = d
	goto a
g:
	if 4294960896 <= uint32(b-63744) {
		goto b
	}
	a = d
	goto a
h:
	a = 0
	goto a
i:
	*(*int32)(unsafe.Add(c, uint32(l1)+56)) = 3
	x = Fn3088(m, l0, l1, f, l3)
	c = m.M
	y = m.ExcPending
	if y == 0 {
		return x
	}
	return 0
}
func Fn3127(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, d, f, g, h, i, j, k int32
	_, _ = g, j
	b = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn3148(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
d:
	return 0
a:
	return 0
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d != 0 {
		goto e
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(c)+84))
	j = Fn2989(m, i, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto d
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)+88))
	g = Fn2989(m, f, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3146(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, c, g, h, i, j, k, l, n, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	b = Fn2987(m, e, 52)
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
	h = Fn3147(m, b, l1, c)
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
func Fn3148(m *base.Module, l0 int32) {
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
	j = Fn2989(m, i, l0)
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
func Fn3149(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	return
}
func Fn3342(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, e, f, g, a, h, i, j int32
	if l0 != 0 {
		goto b
	}
	f = Fn3536(m, 1, 152)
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
	d = Fn2987(m, c, 152)
	b = m.M
	e = m.ExcPending
	if e == 0 {
		a = d
		goto c
	}
a:
	return 0
d:
	h = Fn3138(m, a, l0, 2505, 2506, 2507, 1, 2)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	Fn3140(m, a)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto e
f:
	return a
}
func Fn3357(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, d, c int32
	a = Fn2968(m, l1)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if a != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
		if c == 0 {
			*(*int32)(unsafe.Add(b, uint32(l0)+24)) = a
		} else {
			*(*int32)(unsafe.Add(b, uint32(a)+32)) = c
			*(*int32)(unsafe.Add(b, uint32(c)+28)) = a
		}
		*(*int32)(unsafe.Add(b, uint32(l0)+28)) = a
	} else {
	}
	return a
}
func Fn3371(m *base.Module, l0 int32) {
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
	Fn3119(m, e, f, 8)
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
	Fn3119(m, j, k, 10)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn3435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3482(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, c, e, f int32
	b = Fn3475(m, l0, l1, 2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if b != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)))
		e = *(*int32)(unsafe.Add(a, uint32(l1)+40))
		*(*int32)(unsafe.Add(a, uint32(c)+60)) = e
		*(*int32)(unsafe.Add(a, uint32(c))) = 2514
		f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2607
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
	} else {
	}
	return b
}
func Fn3540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, p, q, e, r, s, f, g, b, h, i, t, u, j, k int32
	var d, v, w, c, x, l int32
	n = 21186096
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2-1))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[32]))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[32]))))
	r = *(*int32)(unsafe.Add(a, _consts[33]))
	s = base.I32_rem_u_s(p*(e*e)+l2, r)
	f = s << 4
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	if g == 0 {
		goto a
	}
	b = f + 21186112
	h = g
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l2 == i {
		goto c
	}
	if uint32(l2) < uint32(i) {
		goto a
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = u << 4
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[35])))
	if k != 0 {
		b = n + j
		h = k
		goto b
	}
a:
	d = 0
e:
	if d != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, _consts[36]))
	c = Fn2978(m, l0, w, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	if c != 0 {
		goto h
	}
	l = 0
i:
	return l
c:
	t = Fn3006(m, h, l1, l2)
	a = m.M
	if t == 0 {
		goto d
	}
	d = b
	goto e
f:
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	return v
g:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c
	l = c
	goto i
}
func Fn3560(m *base.Module) {
	a := m.M
	var c, d, e, f, g, h, i, j, b, k, l int32
	_, _ = c, g
	c = 25634252
	d = *(*int32)(unsafe.Add(a, _consts[37]))
	e = Fn2991(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = e
	g = 25634256
	h = *(*int32)(unsafe.Add(a, _consts[38]))
	i = Fn3544(m, h, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = i
	b = *(*int32)(unsafe.Add(a, _consts[39]))
	if b != 0 {
		goto b
	}
c:
	return
a:
	return
b:
	k = Fn3537(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = k
	goto c
}
func Fn3811(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, c, f, g, h, i int32
	_ = g
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto a
	}
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c != 0 {
		goto b
	}
c:
	i = m.G0
	m.G0 = i + 32
	return 0
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = m.T0[c].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto c
	}
	return 0
}
func Fn3941(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, a, b, f, e int32
	d = *(*int32)(unsafe.Add(c, _consts[40]))
	if d == 0 {
		goto a
	}
	a = d
	b = 25488420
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
func Fn4116(m *base.Module, l0 int32) {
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
	Fn8929(m, c, 2, 8467451, c)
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
	Fn9443(m, l0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
d:
	Fn9443(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4134(m *base.Module, l0 int32) {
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
func Fn4150(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = m.G0
	m.G0 = b - 32
	c = m.G0
	if c < 0 {
		goto b
	}
	d = Fn4153(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[41]))
	m.T0[f].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
d:
	h = m.G0
	m.G0 = h + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto d
}
func Fn4151(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = m.G0
	m.G0 = b - 32
	c = m.G0
	if c < 0 {
		goto b
	}
	d = Fn4153(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[42]))
	m.T0[f].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
d:
	h = m.G0
	m.G0 = h + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto d
}
func Fn4152(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = m.G0
	m.G0 = b - 32
	c = m.G0
	if c < 0 {
		goto b
	}
	d = Fn4153(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[43]))
	m.T0[f].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
d:
	h = m.G0
	m.G0 = h + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto d
}
func Fn4162(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g int32
	_ = f
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(b, _consts[44]))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 12
	f = Fn9565(m, d, 9069318, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn4170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var c, a, d, h, i, j, v, k, l, n, o, p, e, q, r, s int32
	var t, w, u, f, g, x int32
	c = l1 + 16
a:
	a = c + 1
	d = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	h = d & 255
	if h == 32 {
		c = a
		goto a
	}
	if 4294967290 < uint32(d-14) {
		c = a
		goto a
	}
	i = 1
	switch h - 43 {
	case 0:
		j = i
		goto b
	default:
	case 2:
		goto c
	}
	k = a - 1
	l = d
	n = i
d:
	o = 0
	p = l - 48
	if uint32(p) <= 9 {
		goto e
	}
	f = o
f:
	if n != 0 {
		goto g
	}
	g = f
h:
	if uint32(g-51) <= 4294967245 {
		goto i
	}
	*(*float64)(unsafe.Add(b, uint32(l2+l3))) = base.F64_div(base.F64_convert_i32_u(g), float64(100))
	return 0
b:
	v = int32(*(*int8)(unsafe.Add(b, uint32(a))))
	k = a
	l = v
	n = j
	goto d
c:
	j = 0
	goto b
e:
	e = k + 1
	q = p
	r = o
j:
	s = 10
	t = r*s - q
	w = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	u = w - 48
	if uint32(u) < uint32(s) {
		e = e + 1
		q = u
		r = t
		goto j
	}
	f = t
	goto f
g:
	g = 0 - f
	goto h
i:
	Fn4144(m, 2, 9343681, 0)
	b = m.M
	x = m.ExcPending
	if x == 0 {
		return -1
	}
	return 0
}
func Fn4212(m *base.Module) {
	a := m.M
	var b, e, f, g, c, h, d, i int32
	b = *(*int32)(unsafe.Add(a, _consts[45]))
	if b != 0 {
		goto b
	}
c:
	c = Fn9467(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = c
	d = 0
	Fn11260(m, c, 8, d, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return
b:
	Fn11320(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[45]))
	Fn9443(m, f)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(a, _consts[45])) = 0
		goto c
	}
a:
	return
}
func Fn4293(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b int32
	var c int64
	Fn9057(m, 3208)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn11260(m, 25546112, 16, 1104, 0)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		c = 0
		*(*int64)(unsafe.Add(a, _consts[46])) = c
		*(*int64)(unsafe.Add(a, _consts[47])) = c
		f = 65
		*(*uint16)(unsafe.Add(a, _consts[48])) = uint16(f)
		b = 0
		*(*uint8)(unsafe.Add(a, _consts[49])) = uint8(b)
		return b
	}
a:
	return 0
}
func Fn4420(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e, d, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c&64 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	d = e - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto a
	}
	if c&128 != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
a:
	return
b:
	Fn28045(m, b)
	a = m.M
	return
c:
	return
}
func Fn4442(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, b, c, g, h, i, j int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	if b != 0 {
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
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(c)+856))
	h = *(*int32)(unsafe.Add(a, uint32(g)+176))
	m.T0[h].(func(*base.Module, int32))(m, c)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto c
	}
	return
}
func Fn4563(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f int32
	d = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[51])) = d
	b = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = b
	Fn11260(m, 25546740, b, 3458, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	Fn11260(m, 25546784, c, 3458, c)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return 0
	}
a:
	return 0
}
func Fn4744(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, f, g, b, h, i, j int32
	_ = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	b = *(*int32)(unsafe.Add(a, uint32(c-g)))
	if b == 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+229)))
	if h&1 == 0 {
		goto a
	}
	i = Fn11318(m, 25547320, b, 4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
a:
	return
b:
	Fn9528(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
c:
	return
}
func Fn4895(m *base.Module, l0 int32) int32 {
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
	h = Fn11316(m, 25547364, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h != 0 {
		b = c
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[53])) = 0
	d = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = d
	b = d
a:
	return b
b:
	return 0
}
func Fn4945(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e int32
	var f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 22790000
	f = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	d = Fn4976(m, a, l1, l2)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d
}
func Fn4955(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e int32
	var f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 22790020
	f = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	d = Fn4976(m, a, l1, l2)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d
}
func Fn4963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e int32
	var f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 22790060
	f = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	d = Fn4976(m, a, l1, l2)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d
}
func Fn4965(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e int32
	var f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 22790080
	f = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	d = Fn4976(m, a, l1, l2)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d
}
func Fn5221(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = f
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if c == 8 {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(a, _consts[55]))
	f = Fn9987(m, e, 8413250, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
d:
	Fn5432(m, l0, l1, b, 0)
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
func Fn5222(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = f
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if c == 8 {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(a, _consts[55]))
	f = Fn9987(m, e, 8413250, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
d:
	Fn5433(m, l0, l1, b, 0)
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
func Fn5238(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = f
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if c == 8 {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(a, _consts[55]))
	f = Fn9987(m, e, 8413250, 0)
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
	e = *(*int32)(unsafe.Add(a, _consts[55]))
	f = Fn9987(m, e, 8413250, 0)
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
func Fn5241(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	_ = f
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if b == 8 {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(a, _consts[55]))
	f = Fn9987(m, e, 8413250, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
d:
	Fn5437(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if d != 0 {
		goto d
	}
	goto c
a:
	return
}
func Fn5243(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = f
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if c == 8 {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(a, _consts[55]))
	f = Fn9987(m, e, 8413250, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
d:
	Fn5439(m, l0, l1, b)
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
func Fn5244(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = f
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if c == 8 {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(a, _consts[55]))
	f = Fn9987(m, e, 8413250, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
d:
	Fn5440(m, l0, l1, b)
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
func Fn5451(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, b, h, i, d int32
	c = 0
	e = Fn5448(m, l0, c, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
c:
	d = -1
d:
	return d
a:
	return 0
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn9245(m, g, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if 0 < b {
		goto e
	}
f:
	if b == l2 {
		d = l2
		goto d
	}
	goto c
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = i + b
	goto f
}
func Fn5467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, g, b, h, i int32
	if l4 != -559038242 {
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+158)))
	f = Fn5469(m, l1, l2, 0, e, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
c:
	b = 1
	h = Fn5460(m, l1, l2, l3, b, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return h
b:
	if l4 != 0 {
		goto c
	}
	c = Fn5468(m, l4, l1, l2, l3, l4)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		return c
	}
a:
	return 0
}
func Fn5493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var b, c, d, e, a int32
	if l4 != 0 {
		goto a
	}
	d = Fn5459(m, l0, l1, l2, l3, l4)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	a = d
c:
	return a
a:
	b = Fn5465(m, l0, l1, l2, l3, l4)
	c = m.ExcPending
	if c == 0 {
		a = b
		goto c
	}
b:
	return 0
}
func Fn5494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var b, c, d, e, a int32
	if l4 != 0 {
		goto a
	}
	d = Fn5495(m, l0, l1, l2, l3, l4)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	a = d
c:
	return a
a:
	b = Fn5459(m, l0, l1, l2, l3, l4)
	c = m.ExcPending
	if c == 0 {
		a = b
		goto c
	}
b:
	return 0
}
func Fn5499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, c, d, e, f, b int32
	a = 0
	if l4 != 0 {
		goto a
	}
	e = Fn5468(m, l0, l1, l2, l3, a)
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	b = e
c:
	return b
a:
	c = Fn5488(m, l0, l1, l2, l3, a)
	d = m.ExcPending
	if d == 0 {
		b = c
		goto c
	}
b:
	return 0
}
func Fn5938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var a, b, c int32
	if l3 != -559038242 {
		goto b
	}
	Fn5940(m, l1, l2, 1, 4525, 0)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	return
c:
	Fn5940(m, l1, l2, 1, 4526, 0)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	return
b:
	if l3 != 0 {
		goto c
	}
	Fn5934(m, l3, l1, l2, l3)
	a = m.ExcPending
	if a == 0 {
		return
	}
a:
	return
}
func Fn5992(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, j, t, u, e, f, v, k, g, l, b, c, w, n, x, y int32
	var o, h, p, i, d, q, z, A, B, r, C int32
	_, _ = s, t
	s = 25638516
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
		goto d
	}
	e = j
e:
	f = *(*int32)(unsafe.Add(a, _consts[56]))
	v = *(*int32)(unsafe.Add(a, _consts[57]))
	k = *(*int32)(unsafe.Add(a, uint32(f+(v|e)<<2)))
	if k == -1 {
		goto f
	}
	g = k + f
	l = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if l == l0 {
		i = g
		goto b
	}
	b = g
	c = l
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if w != e {
		goto a
	}
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n != x {
		goto a
	}
	y = Fn28009(m, c+16, l0+16, n)
	a = m.M
	if y == 0 {
		i = b
		goto b
	}
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o == -1 {
		goto h
	}
	h = o + f
	p = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if p != l0 {
		b = h
		c = p
		goto g
	}
	i = h
b:
	d = i
c:
	if d == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(q)+12))
	A = *(*int32)(unsafe.Add(a, _consts[58]))
	if z == A {
		goto j
	}
	r = 0
	Fn8929(m, r, 2, 8869490, r)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto k
	}
	return 0
d:
	t = Fn11774(m, l0)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = u
	goto e
f:
	d = 0
	goto c
h:
	d = 0
	goto c
i:
	return 0
j:
	B = *(*int32)(unsafe.Add(a, uint32(q)+16))
	return B
k:
	return 0
}
func Fn6353(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b int32
	Fn11414(m, l1, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = 0
	d = *(*int32)(unsafe.Add(a, _consts[60]))
	if d == 4835 {
		*(*int32)(unsafe.Add(a, _consts[60])) = 0
	} else {
	}
	b = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = b
	base.MemoryFill(m, int32(25490648), b, int32(120))
	return b
}
func Fn6447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, a, e, c, f, g int32
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if e&64 != 0 {
		c = 6
	} else {
		c = 262
	}
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c
	f = Fn6462(m, l0, a, l2, 0)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	m.G0 = a + 16
	return f
}
func Fn6452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var d, a, e, c, f, g int32
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if e&64 != 0 {
		c = 6
	} else {
		c = 262
	}
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c
	f = Fn6460(m, l0, a, 0, l2, l4)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	m.G0 = a + 16
	return f
}
func Fn6473(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, j, S, o, k, T, p, f, l, U, q, V, W, r, g int32
	var s, X, d, e, t, Y, n, u, v, Z, w, aa, x, y, z, h int32
	var A, i, B, C, D, E, F, G, b, c, H, I, J, K, L, N int32
	var O, P int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = Fn9490(m, (Q-int32(uint32(R^-1)>>30)&1)<<4+304)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	o = 256
	base.MemoryFill(m, j, int32(0), o)
	k = j + o
	Fn11602(m, k, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = p
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == p {
		goto a
	}
	l = j + 288
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if U&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*int32)(unsafe.Add(a, uint32(V+q)))
	r = W
d:
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	s = g + f<<4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if X != 1 {
		goto e
	}
	z = f & 3
	if z != 0 {
		goto f
	}
	F = l
	G = g
g:
	if uint32((f-1)&268435455) < 3 {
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
	e = g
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
	h = l
	A = z
	i = g
l:
	ab = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h))) = ac
	B = 16
	C = h + B
	D = i + B
	E = A - 1
	if E != 0 {
		h = C
		A = E
		i = D
		goto l
	}
	F = C
	G = D
	goto g
}
func Fn6479(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, c, f, g, h int32
	_ = f
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[62]))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if c == 0 {
		goto a
	}
	f = m.T0[c].(func(*base.Module) int32)(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
a:
	h = m.G0
	m.G0 = h + 32
	return 0
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn6617(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, i, c int32
	var j int64
	d = m.G0
	a = d - 16
	m.G0 = a
	e = Fn6618(m, l1, a+8, a+12)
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
	h = Fn27478(m, l0+16, j, g)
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
func Fn6637(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c, f int32
	b = *(*int32)(unsafe.Add(a, _consts[63]))
	if b != 0 {
		goto b
	}
c:
	return 0
b:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if d&64 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	c = e - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if c != 0 {
		goto a
	}
	Fn9443(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto d
	}
a:
	*(*int32)(unsafe.Add(a, _consts[63])) = 0
	goto c
d:
	return 0
}
func Fn6649(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h, i int32
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 12
	e = Fn9565(m, d, 8389974, a)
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
	Fn6650(m, 0, g, h)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, c, f int32
	b = Fn9470(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn11466(m, b)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l1)))
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
		*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(base.B2i32(l2 != 0))
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = 22868624
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 776
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
		return b
	}
a:
	return 0
}
func Fn6713(m *base.Module, l0 int32, l1 int32) {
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
func Fn6717(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, c, h, i, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(b-4128)))
	if g == 0 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b-4104))))
	if i != 0 {
		goto c
	}
	d = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	return
a:
	Fn9528(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
e:
	return
b:
	c = 0
	Fn11878(m, c, 8895340, c)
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
func Fn6732(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h, i int32
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 12
	e = Fn9565(m, d, 9067644, a)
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
	Fn6733(m, g-4168, h)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6774(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, b, c, h, i, j, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(g-4128)))
	if b == 0 {
		goto c
	}
	i = Fn9242(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto d
	}
	d = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	return
b:
	Fn9528(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
c:
	c = 0
	Fn11878(m, c, 8895340, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return
d:
	d = 3
	goto e
}
func Fn6793(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, b, c, h, i, j, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(g-4128)))
	if b == 0 {
		goto c
	}
	i = Fn9251(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto d
	}
	d = 3
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	return
b:
	Fn9528(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
c:
	c = 0
	Fn11878(m, c, 8895340, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return
d:
	d = 2
	goto e
}
func Fn6797(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, b, c, g, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(f-4128)))
	if b == 0 {
		goto c
	}
	h = Fn9256(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	return
b:
	Fn9528(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
a:
	return
c:
	c = 0
	Fn11878(m, c, 8895340, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return
}
func Fn6872(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h, i int32
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 12
	e = Fn9565(m, d, 8389974, a)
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
	Fn6873(m, g-16, h)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6918(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, c, f, g, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(b-16)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(b-12)))
	Fn6903(m, l1, g, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
}
func Fn6941(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	_ = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = *(*int32)(unsafe.Add(a, uint32(c-16)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if d&1 != 0 {
		e = *(*int32)(unsafe.Add(a, _consts[64]))
		f = Fn9987(m, e, 9224305, 0)
		a = m.M
		g = m.ExcPending
		if g != 0 {
			return 0
		}
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if h == 0 {
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	return i
}
func Fn6977(m *base.Module, l0 int32, l1 int32) {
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
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b-80))))
	if i != 0 {
		goto c
	}
	d = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	return
a:
	Fn9528(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
e:
	return
b:
	c = 0
	Fn11878(m, c, 8923822, c)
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
func Fn6994(m *base.Module, l0 int32, l1 int32) {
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
	Fn11878(m, c, 8923822, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	return
}
func Fn6996(m *base.Module, l0 int32, l1 int32) {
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
	Fn11878(m, c, 8923822, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	return
}
func Fn6998(m *base.Module, l0 int32, l1 int32) {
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
	Fn11878(m, c, 8923822, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	return
}
func Fn7009(m *base.Module, l0 int32, l1 int32) {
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
	Fn11878(m, c, 8923822, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	return
}
func Fn7013(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
e:
	return
b:
	c = 0
	Fn11878(m, c, 8923822, c)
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
func Fn7025(m *base.Module, l0 int32, l1 int32) {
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
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b-24))))
	if i != 0 {
		goto c
	}
	d = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	return
a:
	Fn9528(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
e:
	return
b:
	c = 0
	Fn11878(m, c, 8923822, c)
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
func Fn7064(m *base.Module, l0 int32) int32 {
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
func Fn7280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	o = Fn11678(m, l1+16, h, 8673838, h)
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
	Fn8929(m, i, 8192, 8912515, i)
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
	j = Fn11678(m, l1+16, e, 8780740, e)
	a = m.M
	if j != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		c = k
		goto f
	}
	b = 1
	goto a
c:
	p = Fn27994(m, l1+16)
	a = m.M
	b = base.B2i32(p != 0)
	goto a
g:
	f = 3
	l = Fn11678(m, l1+16, f, 8537989, f)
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
func Fn7281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	o = Fn11678(m, l1+16, h, 8673838, h)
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
	Fn8929(m, i, 8192, 8912292, i)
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
	j = Fn11678(m, l1+16, e, 8780740, e)
	a = m.M
	if j != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		c = k
		goto f
	}
	b = 1
	goto a
c:
	p = Fn27994(m, l1+16)
	a = m.M
	b = base.B2i32(p != 0)
	goto a
g:
	f = 3
	l = Fn11678(m, l1+16, f, 8537989, f)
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
func Fn7282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	o = Fn11678(m, l1+16, h, 8673838, h)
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
	Fn8929(m, i, 8192, 8912474, i)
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
	j = Fn11678(m, l1+16, e, 8780740, e)
	a = m.M
	if j != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		c = k
		goto f
	}
	b = 1
	goto a
c:
	p = Fn27994(m, l1+16)
	a = m.M
	b = base.B2i32(p != 0)
	goto a
g:
	f = 3
	l = Fn11678(m, l1+16, f, 8537989, f)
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
func Fn7284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	o = Fn11678(m, l1+16, h, 8673838, h)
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
	Fn8929(m, i, 8192, 8912249, i)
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
	j = Fn11678(m, l1+16, e, 8780740, e)
	a = m.M
	if j != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		c = k
		goto f
	}
	b = 1
	goto a
c:
	p = Fn27994(m, l1+16)
	a = m.M
	b = base.B2i32(p != 0)
	goto a
g:
	f = 3
	l = Fn11678(m, l1+16, f, 8537989, f)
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
func Fn7536(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, g, h, i, j, d int32
	_, _ = e, h
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c != 0 {
		goto b
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = Fn9235(m, g, 3)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	Fn9443(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	return d
b:
	e = Fn9235(m, c, 3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
		goto c
	}
a:
	return 0
}
func Fn7576(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, e, l, n, o, f, p, g, q, h, i, b, r, s, j, d int32
	var c, t, u, v int32
	_ = k
	if int32(base.Ui32(int32(2091007))>>(uint(l0)%32))&1&base.B2i32(uint32(l0) <= 20) != 0 {
		v = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[65])))
		return v
	}
	k = 25563512
	e = 0
	l = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if l&4 != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[67]))
	q = *(*int32)(unsafe.Add(a, _consts[68]))
	h = *(*int32)(unsafe.Add(a, uint32(g+(q|l0)<<2)))
	if h == -1 {
		d = e
		goto a
	}
	i = h
e:
	b = i + g
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if r != l0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if s != 0 {
		goto b
	}
	c = b
c:
	if c == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	return u
a:
	c = d
	goto c
d:
	n = *(*int32)(unsafe.Add(a, _consts[69]))
	if uint32(l0) < uint32(n) {
		goto g
	}
h:
	c = 0
	goto c
g:
	o = *(*int32)(unsafe.Add(a, _consts[67]))
	f = o + l0<<4
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if p != 0 {
		d = f
		goto a
	}
	goto h
i:
	d = e
	goto a
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j != -1 {
		i = j
		goto e
	}
	goto i
f:
	return 8701135
}
func Fn7600(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h, i, j int32
	_ = g
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
	d = Fn11851(m, a+12, l0, l1)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+12))
	g = Fn8990(m, f, d)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(a)+12))
	Fn9443(m, i)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 16
		return
	}
a:
	return
}
func Fn7608(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	_, _, _ = d, f, h
	Fn7601(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[70]))
	if l0 != 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	h = Fn8990(m, 9356698, 1)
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
	d = Fn8990(m, 9331344, 19)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return
c:
	f = Fn8990(m, 9331324, 19)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return
}
func Fn7614(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, e, f, g, h, d, i int32
	_ = g
	c = 0
	b = Fn7553(m, l0, l1, c, 3, 9165248, 1, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = Fn8990(m, b+16, f)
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
	Fn9443(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto c
d:
	Fn28045(m, b)
	a = m.M
	return
}
func Fn7630(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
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
func Fn7632(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, b, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != 0 {
		Fn9528(m)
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
func Fn7659(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, g, b, h, i, j, d int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		return 0
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, _consts[71]))
	g = *(*int32)(unsafe.Add(a, _consts[72]))
	b = Fn11509(m, e, 0, f, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if b != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(b)+120))
		j = *(*int32)(unsafe.Add(a, uint32(b)+116))
		d = base.B2i32(j < i)
	} else {
		d = 0
	}
	return d
}
func Fn7793(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[73]))
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9212(m, l1, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
d:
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
	goto d
}
func Fn7794(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, c, b, d, g, h, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[73]))
	if c != 0 {
		goto d
	}
a:
	*(*int64)(unsafe.Add(a, _consts[73])) = 0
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
d:
	b = c
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9211(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if d != 0 {
		b = d
		goto e
	}
	goto a
	goto a
}
func Fn7850(m *base.Module, l0 int32, l1 int32) {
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
	y = *(*int32)(unsafe.Add(a, _consts[75]))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn7848(m, y, z, l0)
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
	d = *(*int32)(unsafe.Add(a, _consts[74]))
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
	Fn11880(m, 8682150, b)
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
	n = 8676233
k:
	p = n
	goto i
f:
	t = *(*int32)(unsafe.Add(a, _consts[76]))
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
func Fn7956(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, e, b, f, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 1 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if g == 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
a:
	c = 1
	Fn9529(m, c, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	b = 0
	Fn9530(m, 1, b, b, b, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
c:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
}
func Fn7959(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, e, b, f, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 1 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if g == 4 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
a:
	c = 1
	Fn9529(m, c, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	b = 0
	Fn9530(m, 1, b, b, b, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
c:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
}
func Fn7960(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, e, b, f, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 1 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if g == 5 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
a:
	c = 1
	Fn9529(m, c, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	b = 0
	Fn9530(m, 1, b, b, b, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
c:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
}
func Fn7961(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, e, b, f, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 1 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if g == 6 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
a:
	c = 1
	Fn9529(m, c, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	b = 0
	Fn9530(m, 1, b, b, b, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
c:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
}
func Fn7962(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, e, b, f, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 1 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if g == 7 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
a:
	c = 1
	Fn9529(m, c, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	b = 0
	Fn9530(m, 1, b, b, b, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
c:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
}
func Fn7964(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, e, b, f, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 1 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if g == 8 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
a:
	c = 1
	Fn9529(m, c, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	b = 0
	Fn9530(m, 1, b, b, b, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
c:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
}
func Fn7967(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, e, b, f, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 1 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if uint32((g-2)&255) <= 4 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
a:
	c = 1
	Fn9529(m, c, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	b = 0
	Fn9530(m, 1, b, b, b, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
c:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
}
func Fn8042(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, g int32
	_ = d
	c = *(*int32)(unsafe.Add(a, _consts[77]))
	if c == 0 {
		goto b
	}
c:
	Fn11320(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn9443(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
d:
	return
b:
	d = 25554692
	e = *(*int32)(unsafe.Add(a, _consts[78]))
	b = e - 1
	*(*int32)(unsafe.Add(a, _consts[78])) = b
	if b != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = 0
	goto c
a:
	return
}
func Fn8220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var d, a, c, e, f, g, h int32
	_ = g
	d = m.G0
	a = d - 16
	m.G0 = a
	c = Fn7986(m, l0, l1, a+15)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if l4 != 0 {
		goto b
	}
	if c != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, _consts[80]))
	g = Fn9987(m, f, 8923386, 0)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	m.G0 = a + 16
	return c
a:
	return 0
}
func Fn8258(m *base.Module, l0 int32, l1 int32) {
	var d, a, b, c, e, f int32
	_ = e
	d = m.G0
	a = d - 96
	m.G0 = a
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	b = a + 12
	base.MemoryCopy(m, b, l0, int32(84))
	c = 0
	e = Fn8257(m, b, c, l1, c)
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	m.G0 = a + 96
	return
b:
	return
}
func Fn8302(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, j, S, o, k, T, p, f, l, U, q, V, W, r, g int32
	var s, X, d, e, t, Y, n, u, v, Z, w, aa, x, y, z, h int32
	var A, i, B, C, D, E, F, G, b, c, H, I, J, K, L, N int32
	var O, P int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = Fn9490(m, (Q-int32(uint32(R^-1)>>30)&1)<<4+328)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	o = 280
	base.MemoryFill(m, j, int32(0), o)
	k = j + o
	Fn11602(m, k, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = p
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == p {
		goto a
	}
	l = j + 312
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if U&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*int32)(unsafe.Add(a, uint32(V+q)))
	r = W
d:
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	s = g + f<<4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if X != 1 {
		goto e
	}
	z = f & 3
	if z != 0 {
		goto f
	}
	F = l
	G = g
g:
	if uint32((f-1)&268435455) < 3 {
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
	e = g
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
	h = l
	A = z
	i = g
l:
	ab = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h))) = ac
	B = 16
	C = h + B
	D = i + B
	E = A - 1
	if E != 0 {
		h = C
		A = E
		i = D
		goto l
	}
	F = C
	G = D
	goto g
}
func Fn8352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, g, b, h, d, c, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = Fn12373(m, e, l1, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if f != 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)+388))
		if h != 0 {
			d = b + 384
		} else {
			d = 0
		}
		c = d
	} else {
		c = 0
	}
	if c == 0 {
		return 1
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	return base.B2i32(uint32(i) < 2)
}
func Fn8355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b != 0 {
		goto b
	}
c:
	g = m.G0
	m.G0 = g + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.T0[b].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, e, l1, 0, l3, l2, l4)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto c
	}
	return
}
func Fn8358(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn8464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, k, r, s, e, f, t, l, g, n, b, c, u, o, v, w int32
	var p, h, q, i, j, x, y int32
	_ = r
	d = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	if d != 0 {
		goto d
	}
e:
	x = Fn11572(m, l0, l1, l2, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	return x
g:
	if l3 != 0 {
		goto h
	}
i:
	return 0
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto j
	}
	e = k
k:
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = *(*int32)(unsafe.Add(a, uint32(f+(t|e)<<2)))
	if l == -1 {
		goto l
	}
	g = l + f
	n = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if n == l1 {
		i = g
		goto b
	}
	b = g
	c = n
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if u != e {
		goto a
	}
	if c == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if o != v {
		goto a
	}
	w = Fn28009(m, c+16, l1+16, o)
	a = m.M
	if w == 0 {
		i = b
		goto b
	}
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p == -1 {
		goto n
	}
	h = p + f
	q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if q != l1 {
		b = h
		c = q
		goto m
	}
	i = h
b:
	j = i
c:
	if j != 0 {
		goto g
	}
	goto e
j:
	r = Fn11774(m, l1)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = s
	goto k
l:
	j = 0
	goto c
n:
	j = 0
	goto c
f:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	goto i
}
func Fn8501(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, i, c, j, k int32
	_ = j
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	c = 0
	j = Fn10008(m, c, c, 8477942, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
c:
	m.G0 = b + 16
	return
a:
	Fn9528(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto c
	}
b:
	return
}
func Fn8503(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, c, d, b int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(c-32)))
	if d == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
d:
	return
b:
	Fn9528(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
	return
a:
	*(*int64)(unsafe.Add(a, uint32(c-8))) = 0
	return
c:
	Fn27617(m, b+8)
	a = m.M
	goto d
}
func Fn8591(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l int32
	b = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	i = *(*int32)(unsafe.Add(a, uint32(h)+180))
	j = *(*int32)(unsafe.Add(a, uint32(c)+72))
	k = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, c, d, b, b, d, l0+692, e, f, g, i, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	return k
}
func Fn8593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8595(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8596(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8597(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8599(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var c, a, d, e, f, g int32
	var h int64
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
	d = *(*int32)(unsafe.Add(b, uint32(l0)+852))
	e = *(*int32)(unsafe.Add(b, uint32(d)+32))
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
func Fn8626(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8676(m *base.Module, l0 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[81]))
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
func Fn8712(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f int64
	b = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, _consts[82])) = b
	c = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, _consts[83])) = c
	d = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, _consts[84])) = d
	e = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, _consts[85])) = e
	f = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, _consts[86])) = f
	return
}
func Fn8721(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e int32
	var f, g int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn9240(m, c, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if b < 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2000
		e = *(*int32)(unsafe.Add(a, _consts[87]))
		*(*int32)(unsafe.Add(a, uint32(l0)+23)) = e
		f = *(*int64)(unsafe.Add(a, _consts[88]))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f
		g = *(*int64)(unsafe.Add(a, _consts[89]))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	} else {
	}
	return b
}
func Fn8730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, a, e, c, f, g int32
	d = m.G0
	a = d - 16
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	c = Fn13371(m, l0, a+12, l2, l3)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if c == 0 {
		g = *(*int32)(unsafe.Add(b, uint32(a)+12))
		*(*int32)(unsafe.Add(b, uint32(l1))) = g
	} else {
	}
	m.G0 = a + 16
	return base.B2i32(c != 0)
}
func Fn8775(m *base.Module, l0 int32) int64 {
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
func Fn8782(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8784(m *base.Module, l0 int32) int32 {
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
	h = *(*int32)(unsafe.Add(a, _consts[90]))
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
func Fn8785(m *base.Module, l0 int32) int32 {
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
	h = *(*int32)(unsafe.Add(a, _consts[90]))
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
func Fn8793(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(l1) <= uint32(b) {
		if l1 != 0 {
			c = *(*int32)(unsafe.Add(a, uint32(l0)))
			d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			base.MemoryCopy(m, l2, c+d, l1)
		} else {
		}
		e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e + l1
		f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f - l1
	} else {
	}
	return
}
func Fn8809(m *base.Module, l0 int32) int64 {
	a := m.M
	var f, g, c, d, b, h, i, j int32
	var k, e int64
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c != 0 {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		b = d
		goto a
	}
	e = 0
c:
	j = m.G0
	m.G0 = j + 32
	return e
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = m.T0[h].(func(*base.Module, int32) int64)(m, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		e = k
		goto c
	}
	return 0
}
func Fn8832(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, c, f, g, h int32
	_ = g
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(e)+20))
	f = Fn28022(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	g = Fn11298(m, 25635368, c, f, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn8833(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, e, f, g, h, b int32
	d = m.G0
	c = d - 16
	m.G0 = c
	if l1 != 0 {
		goto a
	}
	g = Fn9498(m, 1, 1312)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	b = g
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = 163
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	m.G0 = c + 16
	return
a:
	e = Fn9519(m, 1, 1312)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		b = e
		goto c
	}
b:
	return
}
func Fn8857(m *base.Module, l0 int32) {
	a := m.M
	var b int64
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 25493116
	return
}
func Fn8884(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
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
	g = m.G0
	m.G0 = g + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[91]))
	m.T0[e].(func(*base.Module, int32))(m, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		goto c
	}
	return
}
func Fn8887(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b != 0 {
		goto b
	}
c:
	g = m.G0
	m.G0 = g + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[91]))
	m.T0[e].(func(*base.Module, int32))(m, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
		goto c
	}
	return
}
func Fn8892(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b != 0 {
		goto b
	}
c:
	g = m.G0
	m.G0 = g + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[91]))
	m.T0[e].(func(*base.Module, int32))(m, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
		goto c
	}
	return
}
func Fn8898(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	g = m.G0
	m.G0 = g + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[91]))
	m.T0[e].(func(*base.Module, int32))(m, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		goto c
	}
	return
}
func Fn8905(m *base.Module, l0 int32) {
	a := m.M
	var b int64
	var c int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	c = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+40)) = uint16(c)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 140737488359424
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 16000
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 135446088646656000
	return
}
func Fn8926(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e, f, g, h, i, j int32
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	d = Fn11851(m, a+8, l0, l1)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+8))
	g = Fn8990(m, f, d)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(a)+8))
	Fn9443(m, i)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 16
		return g
	}
a:
	return 0
}
func Fn8959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, b, h, i, j, e, k, f, g, c int32
	d = -1
	b = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = Fn28008(m, b, 0, h)
	a = m.M
	if i != 0 {
		c = d
	} else {
		j = Fn28017(m, b, 9352412)
		a = m.M
		e = j + b
		k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		if k != 0 {
			f = e
		} else {
			f = 0
		}
		if f != 0 {
			c = d
		} else {
			if l1 != 0 {
				g = l1 + 16
			} else {
				g = 0
			}
			*(*int32)(unsafe.Add(a, uint32(l2+l3))) = g
			c = 0
		}
	}
	return c
}
func Fn8962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, b, f, n, o, p, P, q, r, s, t, u, g, v, w, x int32
	var y, Q, z, h, A, e, c, i, B, C, D, R, E, F, G, H int32
	var I, j, J, K, L, N, S, O, k, l int32
	if l5 == 1 {
		goto e
	}
	Fn10050(m)
	a = m.M
	e = l1 + 16
a:
	c = e + 1
	i = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	B = i & 255
	if B == 32 {
		e = c
		goto a
	}
	if 4294967290 < uint32(i-14) {
		e = c
		goto a
	}
	C = 1
	switch B - 43 {
	case 0:
		D = C
		goto b
	default:
	case 2:
		goto f
	}
	E = c - 1
	F = i
	G = C
g:
	H = 0
	I = F - 48
	if uint32(I) <= 9 {
		goto h
	}
	k = H
i:
	if G != 0 {
		goto j
	}
	l = k
k:
	*(*int32)(unsafe.Add(a, _consts[92])) = l
	if l5 != 8 {
		goto l
	}
m:
	return 0
e:
	d = l1 + 16
c:
	b = d + 1
	f = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	n = f & 255
	if n == 32 {
		d = b
		goto c
	}
	if 4294967290 < uint32(f-14) {
		d = b
		goto c
	}
	o = 1
	switch n - 43 {
	case 0:
		p = o
		goto d
	default:
	case 2:
		goto n
	}
	q = b - 1
	r = f
	s = o
o:
	t = 0
	u = r - 48
	if uint32(u) <= 9 {
		goto p
	}
	h = t
q:
	if s != 0 {
		goto r
	}
	A = h
s:
	*(*int32)(unsafe.Add(a, _consts[92])) = A
	return 0
d:
	P = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	q = b
	r = P
	s = p
	goto o
n:
	p = 0
	goto d
p:
	g = q + 1
	v = u
	w = t
t:
	x = 10
	y = w*x - v
	Q = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	z = Q - 48
	if uint32(z) < uint32(x) {
		g = g + 1
		v = z
		w = y
		goto t
	}
	h = y
	goto q
r:
	A = 0 - h
	goto s
b:
	R = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	E = c
	F = R
	G = D
	goto g
f:
	D = 0
	goto b
h:
	j = E + 1
	J = I
	K = H
u:
	L = 10
	N = K*L - J
	S = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	O = S - 48
	if uint32(O) < uint32(L) {
		j = j + 1
		J = O
		K = N
		goto u
	}
	k = N
	goto i
j:
	l = 0 - k
	goto k
l:
	Fn10049(m, l)
	a = m.M
	goto m
}
func Fn8979(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, a, g, h, c, i, j, d, e int32
	f = m.G0
	a = f - 16
	m.G0 = a
	g = Fn12031(m, l0, 3, 0)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if l1 != 0 {
		goto b
	}
	c = 4
c:
	*(*int32)(unsafe.Add(b, uint32(a))) = g&-5 | c
	i = Fn12031(m, l0, 4, a)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.G0 = a + 16
	d = -1
	if i == d {
		goto d
	}
	e = 0
e:
	return e
a:
	return 0
b:
	c = 0
	goto c
d:
	e = d
	goto e
}
func Fn8980(m *base.Module, l0 int32) {
	b := m.M
	var d, a, c, e int32
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	c = 1024
	*(*int32)(unsafe.Add(b, uint32(a))) = c
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0&-1024 + c
	Fn8929(m, 0, 2, 9222681, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn9004(m *base.Module, l0 int32, l1 int32) {
	var b, c, d, e, a, f, g, h, i int32
	if l0 != 0 {
		goto c
	}
	d = Fn9002(m, 23126928, 22, 7147, l1, 112)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	a = d
d:
	f = Fn9003(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	if a != 0 {
		goto f
	}
b:
	return
c:
	b = Fn9005(m, l0, l1, 112)
	c = m.ExcPending
	if c == 0 {
		a = b
		goto d
	}
a:
	return
e:
	return
f:
	Fn8986(m, a)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn9443(m, a)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9016(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[93]))
	if e == 0 {
		goto c
	}
	g = Fn8995(m, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	b = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b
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
	Fn8929(m, 8704738, 8, 8739966, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
d:
	b = 3
	goto e
}
func Fn9017(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[93]))
	if e == 0 {
		goto c
	}
	g = Fn8995(m, 16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	b = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b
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
	Fn8929(m, 8704738, 8, 8788447, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
d:
	b = 3
	goto e
}
func Fn9029(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, c int32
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
	b = *(*int32)(unsafe.Add(a, _consts[94]))
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	} else {
	}
	c = *(*int32)(unsafe.Add(a, _consts[95]))
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
}
func Fn9043(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g int32
	c = Fn28022(m, l0)
	a = m.M
	b = Fn11258(m, 25636068, l0, c)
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
	f = Fn11642(m, b, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	return 0
}
func Fn9065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, f, g, h, i, c, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = *(*int32)(unsafe.Add(a, _consts[96]))
	b = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn11294(m, d, b, l2)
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
	Fn9443(m, b)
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
func Fn9092(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = b
	base.MemoryCopy(m, int32(25636188), l0, int32(148))
	base.MemoryFill(m, int32(25636336), b, int32(424))
	Fn11260(m, 25636648, 8, 7180, 1)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn9103(m, 23126960)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
}
func Fn9100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, a, d, e, f int32
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	d = Fn9101(m, l3^1, a+4)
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
	Fn9443(m, l0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9107(m *base.Module) int32 {
	a := m.M
	var b, f, g, c, d, h, i, e int32
	b = *(*int32)(unsafe.Add(a, _consts[97]))
	if b != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[98]))
	if c == 0 {
		goto b
	}
	d = 25636480
	h = Fn12073(m, c, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	if h != -1 {
		goto d
	}
	e = 0
e:
	return e
a:
	f = m.T0[b].(func(*base.Module) int32)(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
c:
	return 0
b:
	return 0
d:
	e = d
	goto e
}
func Fn9114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var f, a, c, g, d, h, e int32
	f = m.G0
	a = f - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l3
	c = Fn9115(m, l0, l1, l2, l3)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if uint32(l1) <= uint32(c) {
		d = l1 - 1
		h = 0
		*(*uint8)(unsafe.Add(b, uint32(l0+d))) = uint8(h)
		e = d
	} else {
		e = c
	}
	m.G0 = a + 16
	return e
}
func Fn9124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, c, f, b int32
	if l2&64 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 11
		return -1
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	c = Fn11333(m, e, l1)
	a = m.M
	if c == 0 {
		b = 0
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		b = f
	}
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
		return -1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	return 0
}
func Fn9127(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9130(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, b int32
	c = 0
	if l0 == -1 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if d == 0 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[100]))
	if e == 0 {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[101]))
	if f != l0 {
		b = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[102]))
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
func Fn9132(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto a
	}
	m.T0[c].(func(*base.Module, int32))(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto d
	}
a:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if e&2 != 0 {
		goto e
	}
	Fn9443(m, l0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto c
	}
d:
	return
e:
	Fn28045(m, l0)
	a = m.M
	return
}
func Fn9138(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, n, o, f, p, g, q, h, i, b, r, s, j, d, c int32
	var k, t, u, v, w int32
	e = 0
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l&4 != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(g+(q|l1)<<2)))
	if h == -1 {
		d = e
		goto a
	}
	i = h
f:
	b = i + g
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if r != l1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if s != 0 {
		goto b
	}
	c = b
c:
	if c == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if t == 1 {
		goto h
	}
	Fn9443(m, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto d
	}
i:
	v = Fn11319(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	return base.B2i32(v == 0)
a:
	c = d
	goto c
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) < uint32(n) {
		goto j
	}
k:
	c = 0
	goto c
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = o + l1<<4
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if p != 0 {
		d = f
		goto a
	}
	goto k
l:
	d = e
	goto a
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j != -1 {
		i = j
		goto f
	}
	goto l
g:
	return 0
h:
	Fn28045(m, k)
	a = m.M
	goto i
d:
	return 0
}
func Fn9141(m *base.Module, l0 int32) {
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
	Fn11604(m, l0)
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
func Fn9160(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, b, c, d, h int32
	e = Fn9159(m, l0, l1)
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
func Fn9177(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		return -1
	}
	d = Fn9240(m, c, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g)+64)))
	i = f&65527 | h&8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(i)
	return d
}
func Fn9178(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, g, h, e, i, f, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c != 0 {
		goto c
	}
	e = 0
d:
	Fn11805(m, b+16)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if f != 0 {
		goto e
	}
b:
	Fn9443(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return e
c:
	if l1 != 0 {
		goto f
	}
	d = 7
g:
	g = Fn9234(m, c, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = g
	goto d
f:
	d = 3
	goto g
a:
	return 0
e:
	Fn9443(m, f)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9255(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var a, d, g, e, f, h, i, b int32
	a = 0
	d = Fn9264(m, l0, a, a)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if d == 0 {
		b = a
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(d)))
	if e == 0 {
		b = a
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(e)+32))
	if f == 0 {
		b = a
		goto a
	}
	h = m.T0[f].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, l0, l1, l2, l3)
	c = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	b = h
a:
	return b
b:
	return 0
}
func Fn9270(m *base.Module, l0 int32, l1 int32) {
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
	Fn11505(m, i)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto f
	}
	return
}
func Fn9400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, b, j int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	e = Fn9870(m, l1, l2, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[103])))
	h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l0, l2, l3)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = h
d:
	j = m.G0
	m.G0 = j + 32
	return b
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	b = -1
	goto d
}
func Fn9438(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	g = Fn27990(m, a, 1024, l1, f)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn9440(m, a)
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
	Fn9439(m, l1, d)
	b = m.M
	e = m.ExcPending
	if e == 0 {
		m.G0 = a + 1040
		return
	}
a:
	return
}
func Fn9533(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, c, j, d, e, k, f, g, l, n, o, h, a, p int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, _consts[104]))
	if j == 0 {
		goto b
	}
c:
	m.G0 = c + 16
	return
b:
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+8)))
	if d == 10 {
		goto d
	}
	f = l2
	g = d
e:
	switch g&255 - 2 {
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
	case 16:
		goto s
	case 17:
		goto t
	default:
		h = 8710982
	}
u:
	a = h
a:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = a
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	Fn9537(m, l0, 8680334, c)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto v
	}
	goto c
s:
	h = 8705109
	goto u
g:
	a = 8780740
	goto a
f:
	a = 8800673
	goto a
n:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	a = 8493992
	goto a
r:
	a = 8896023
	goto a
q:
	a = 8891287
	goto a
k:
	a = 8414685
	goto a
p:
	a = 8839066
	goto a
o:
	a = 8839331
	goto a
m:
	a = 8869551
	goto a
j:
	a = 8758555
	goto a
i:
	a = 8494133
	goto a
h:
	a = 8459864
	goto a
l:
	l = *(*int32)(unsafe.Add(b, uint32(f)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+16))
	o = *(*int32)(unsafe.Add(b, uint32(n)+4))
	a = o + 16
	goto a
d:
	e = *(*int32)(unsafe.Add(b, uint32(l2)))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	f = e + 8
	g = k
	goto e
v:
	return
}
func Fn9534(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, c, j, d, e, k, f, g, l, n, o, h, a, p int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, _consts[104]))
	if j == 0 {
		goto b
	}
c:
	m.G0 = c + 16
	return
b:
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+8)))
	if d == 10 {
		goto d
	}
	f = l2
	g = d
e:
	switch g&255 - 2 {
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
	case 16:
		goto s
	case 17:
		goto t
	default:
		h = 8710982
	}
u:
	a = h
a:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = a
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	Fn9537(m, l0, 8680245, c)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto v
	}
	goto c
s:
	h = 8705109
	goto u
g:
	a = 8780740
	goto a
f:
	a = 8800673
	goto a
n:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	a = 8493992
	goto a
r:
	a = 8896023
	goto a
q:
	a = 8891287
	goto a
k:
	a = 8414685
	goto a
p:
	a = 8839066
	goto a
o:
	a = 8839331
	goto a
m:
	a = 8869551
	goto a
j:
	a = 8758555
	goto a
i:
	a = 8494133
	goto a
h:
	a = 8459864
	goto a
l:
	l = *(*int32)(unsafe.Add(b, uint32(f)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+16))
	o = *(*int32)(unsafe.Add(b, uint32(n)+4))
	a = o + 16
	goto a
d:
	e = *(*int32)(unsafe.Add(b, uint32(l2)))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	f = e + 8
	g = k
	goto e
v:
	return
}
func Fn9659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	_ = c
	c = 25638380
	d = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = l0
	if l3 != 0 {
		b = 3
	} else {
		b = 0
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	f = *(*int32)(unsafe.Add(a, uint32(e)+20))
	g = m.T0[f].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, b, 0, l4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = d
	return g
}
func Fn9718(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, e, b, f, g, h, i, j, k int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[106]))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, _consts[107]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+92))
	Fn9650(m, g, h, j, l0+48)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return
b:
	c = 1
	Fn9529(m, c, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn9530(m, 1, b, b, b, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
}
func Fn9743(m *base.Module, l0 int32, l1 int32) {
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
	f = *(*int32)(unsafe.Add(a, _consts[108]))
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
	Fn9528(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto d
	}
c:
	return
}
func Fn9815(m *base.Module, l0 int32, l1 int32) {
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
func Fn9834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, b, d, e, f int32
	Fn9814(m, l0, l1, l2, l3, l4, 1, 0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d | 8388608
	e = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if e == 0 {
		f = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = f | 16
	} else {
	}
	return
}
func Fn9838(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e int32
	var c int64
	d = 25637772
	base.MemoryCopy(m, l0, d, int32(68))
	b = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = b
	c = 0
	*(*int64)(unsafe.Add(a, _consts[110])) = c
	*(*int64)(unsafe.Add(a, _consts[111])) = c
	*(*uint16)(unsafe.Add(a, _consts[112])) = uint16(b)
	Fn11260(m, 25637796, 8, b, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn9860(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, s, t, f, g, u, n, h, o, c, d, v, p, w, x int32
	var q, i, r, j, b, e, y, z, A, B, C int32
	_ = s
	k = *(*int32)(unsafe.Add(a, _consts[113]))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == 0 {
		goto e
	}
	f = l
f:
	g = *(*int32)(unsafe.Add(a, uint32(k)+16))
	u = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = *(*int32)(unsafe.Add(a, uint32(g+(u|f)<<2)))
	if n == -1 {
		goto g
	}
	h = n + g
	o = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if o == l0 {
		j = h
		goto b
	}
	c = h
	d = o
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if v != f {
		goto a
	}
	if d == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p != w {
		goto a
	}
	x = Fn28009(m, d+16, l0+16, p)
	a = m.M
	if x == 0 {
		j = c
		goto b
	}
a:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q == -1 {
		goto i
	}
	i = q + g
	r = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if r != l0 {
		c = i
		d = r
		goto h
	}
	j = i
b:
	b = j
c:
	if b == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if y != 1 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(B)
d:
	return base.B2i32(b != 0)
e:
	s = Fn11774(m, l0)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = t
	goto f
g:
	b = 0
	goto c
i:
	b = 0
	goto c
j:
	return 0
}
func Fn9909(m *base.Module) int32 {
	a := m.M
	var b, c, f, e, g, h, d int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[114]))
	if c == b {
		d = b
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if f&64 != 0 {
		d = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[115]))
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
func Fn9948(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, c, g, d, h, i, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e != 1 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if f == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	d = g - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn11804(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn9443(m, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
b:
	return
}
func Fn9960(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, h, k, i, l, e, c, n, o, p, q, r, s, t, u, d int32
	var v, w, x, y, z, b, f, g int32
	j = *(*int32)(unsafe.Add(a, _consts[116]))
	h = Fn11258(m, j, l0, l1)
	a = m.M
	if h != 0 {
		goto f
	}
	i = Fn9961(m, l0, l1)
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
	z = *(*int32)(unsafe.Add(a, _consts[117]))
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
	u = *(*int32)(unsafe.Add(a, _consts[118]))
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
		q = *(*int32)(unsafe.Add(a, _consts[119]))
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
func Fn9965(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11874(m, 1, 9037516, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10046(m *base.Module, l0 int32) int32 {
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
func Fn10064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = Fn10065(m, l0, l1)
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
func Fn10067(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j int32
	_ = g
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = Fn9858(m, f, b+12, b+8, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn10068(m, e+16, i)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn10092(m *base.Module, l0 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[120]))
	Fn11878(m, g, 8403121, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn10096(m *base.Module) {
	b := m.M
	var f, a, c, d, e, g int32
	f = m.G0
	a = f - 16
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, _consts[121]))
	d = *(*int32)(unsafe.Add(b, _consts[122]))
	if uint32(d) < uint32(c) {
		e = c - d
	} else {
		e = 0
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	Fn11878(m, 0, 9138468, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn10114(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, b, g, h int32
	c = 0
	*(*uint8)(unsafe.Add(a, _consts[123])) = uint8(c)
	d = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	if d != 1 {
		goto c
	}
	Fn10038(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *(*int32)(unsafe.Add(a, _consts[125]))
	if e != 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[126]))
	if b != 0 {
		goto e
	}
b:
	return
d:
	Fn9518(m)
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
func Fn10199(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == 4 {
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		c = l0 + f
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(c))) = e ^ -1
		return l1 + 28
	}
	g = Fn10200(m, l0, l1, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	return g
}
func Fn10201(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn10200(m, l0, l1, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	return h
}
func Fn10403(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10402(m, l0+16, c, b, l1, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	return g + 56
}
func Fn10476(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, c, b, f, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0+d+e<<2))) = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if f != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
	} else {
	}
	return l1 + 28
}
func Fn10485(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g int32
	c = m.G0
	b = c - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn11878(m, 0, 9257895, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 16
	return g
}
func Fn10556(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11317(m, b, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	return k + 28
a:
	b = 25638224
	goto d
b:
	g = Fn10057(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto c
	}
e:
	return 0
}
func Fn10684(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10587(m, f, l0+g, 8, l1, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	return i + 28
a:
	d = Fn10680(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return d
	}
b:
	return 0
}
func Fn10692(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c < 0 {
		goto a
	}
	h = Fn10594(m, l0, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	return h
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10613(m, l0+d, e, 1, l1, l0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		g = *(*int32)(unsafe.Add(a, uint32(l0)))
		return g + 28
	}
b:
	return 0
}
func Fn10696(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9523(m, f, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+i)+8)) = 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	return j + 28
a:
	d = Fn10680(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return d
	}
b:
	return 0
}
func Fn10740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if int32(uint32(f)>>(uint(g<<1+6)%32))&3 != 0 {
		c = -2147483648
	} else {
		c = 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d&2147483647 | c
	return l1 + 28
}
func Fn10954(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[74])) = f
	Fn11228(m, b, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return 1
}
func Fn11067(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = d + f
	return l1 + 28
}
func Fn11071(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	var f, g float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*float64)(unsafe.Add(a, uint32(l0+c)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*float64)(unsafe.Add(a, uint32(l0+d)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(g, f)
	return l1 + 28
}
func Fn11074(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = f - d
	return l1 + 28
}
func Fn11080(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	var f, g float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*float64)(unsafe.Add(a, uint32(l0+c)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*float64)(unsafe.Add(a, uint32(l0+d)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_sub(g, f)
	return l1 + 28
}
func Fn11082(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = d * f
	return l1 + 28
}
func Fn11086(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	var f, g float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*float64)(unsafe.Add(a, uint32(l0+c)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*float64)(unsafe.Add(a, uint32(l0+d)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_mul(g, f)
	return l1 + 28
}
func Fn11151(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11155(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11157(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + d
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
	return l1 + 28
}
func Fn11159(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + d
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = g - 1
	return l1 + 28
}
func Fn11186(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	if l1 != 2 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if b == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.T0[b].(func(*base.Module, int32, int32))(m, e, f)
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
func Fn11207(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != 0 {
		Fn9528(m)
		a = m.M
		d = m.ExcPending
		if d != 0 {
			return
		}
		return
	}
	b = *(*int32)(unsafe.Add(a, _consts[127]))
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
		return
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return
}
func Fn11240(m *base.Module, l0 int32, l1 int32) {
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
	Fn11235(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	j = i | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(j)
a:
	Fn11235(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	return
c:
	Fn9528(m)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		return
	}
b:
	return
}
func Fn11358(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d, e, f, g int32
	_ = d
	c = m.G0
	a = c - 32
	m.G0 = a
	d = Fn9858(m, l2, a+28, a+24, 0)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l1
	f = *(*int32)(unsafe.Add(b, uint32(a)+24))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = f
	Fn11874(m, 64, 8809711, a)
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
func Fn11414(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, a, c, d, f int32
	e = m.G0
	a = e - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0
	if l1 == 2 {
		c = 25638664
	} else {
		c = 25642244
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, _consts[128])) = d
	Fn11326(m, d, 8495, a+12)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn11421(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, d, i, e, b, f int32
	g = *(*int32)(unsafe.Add(a, _consts[129]))
	c = Fn11258(m, g, l0, l1)
	a = m.M
	if c != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		d = *(*int32)(unsafe.Add(a, uint32(h+20)))
		i = *(*int32)(unsafe.Add(a, _consts[75]))
		if d != 0 {
			e = d
		} else {
			e = i
		}
		b = e
	} else {
		b = 0
	}
	if b != 0 {
		f = b + 16
	} else {
		f = 0
	}
	return f
}
func Fn11443(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, g, h, d, i, b, j int32
	c = l0 + 80
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if e == 0 {
		goto a
	}
b:
	return c
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	g = *(*int32)(unsafe.Add(a, uint32(f)+244))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b = 0
	Fn10039(m, h, d, i, c, b, b, b, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto b
	}
	return 0
}
func Fn11445(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, h, c, i, b, j int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if d != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	g = *(*int32)(unsafe.Add(a, uint32(f)+244))
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b = 0
	Fn10039(m, h, c, i, b, b, b, b, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	return
a:
	Fn11805(m, l0+80)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
		goto b
	}
c:
	return
}
func Fn11446(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, h, c, i, b, j int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if d != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	g = *(*int32)(unsafe.Add(a, uint32(f)+244))
	h = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b = 0
	Fn10039(m, h, c, i, b, b, b, b, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	return
a:
	Fn11805(m, l0+80)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
		goto b
	}
c:
	return
}
func Fn11470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11526(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, f, c, a, g, d, h int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != 0 {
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
	a = c
d:
	m.T0[l1].(func(*base.Module, int32))(m, a+8)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if d != 0 {
		a = d
		goto d
	}
	goto c
e:
	return
}
func Fn11528(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, f, c, a, g, d, h int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != 0 {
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
	a = c
d:
	m.T0[l1].(func(*base.Module, int32, int32))(m, a+8, l2)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if d != 0 {
		a = d
		goto d
	}
	goto c
e:
	return
}
func Fn11552(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var f, a, c, d, e, g, h int32
	f = m.G0
	a = f - 16
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c&4 != 0 {
		d = 8789122
	} else {
		d = 8907126
	}
	if c&1 != 0 {
		e = 8970458
	} else {
		e = d
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	Fn11878(m, 0, 9032857, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn11554(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, e, f, g, s, n, h, b, t, u, v, i, o, p, c int32
	var q, d, j, r int32
	k = *(*int32)(unsafe.Add(a, _consts[105]))
	if k == 0 {
		goto d
	}
	b = k
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == t {
		goto f
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if u&8 == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if b == 0 {
		goto h
	}
	o = 1
	if i == b {
		j = o
		goto a
	}
	p = i
i:
	c = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if c != 0 {
		goto j
	}
k:
	if c != 0 {
		j = o
		goto a
	}
	q = b
l:
	d = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if i != d {
		goto m
	}
b:
	j = base.B2i32(d != 0)
a:
	r = j
n:
	return r
d:
	l = *(*int32)(unsafe.Add(a, _consts[74]))
	if l != 0 {
		goto o
	}
p:
	h = 0
c:
	b = h
	goto e
o:
	e = l
q:
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != 0 {
		goto r
	}
s:
	n = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if n != 0 {
		e = n
		goto q
	}
	goto p
r:
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if s != 1 {
		h = g
		goto c
	}
	if g != 0 {
		h = g
		goto c
	}
	goto s
f:
	return 1
g:
	return 0
h:
	r = 0
	goto n
j:
	if b != c {
		p = c
		goto i
	}
	goto k
m:
	if d != 0 {
		q = d
		goto l
	}
	goto b
	goto b
}
func Fn11577(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 25639048 {
		b = 0
		*(*int32)(unsafe.Add(a, _consts[130])) = b
		*(*int32)(unsafe.Add(a, _consts[131])) = b
		return
	}
	Fn9443(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn11582(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn11878(m, 0, 9257744, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn11594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, k, s, b, f, l, t, n, g, o, c, d, u, p, v, w int32
	var q, h, r, i, e, x int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = j + 44
	s = *(*int32)(unsafe.Add(a, _consts[107]))
	b = *(*int32)(unsafe.Add(a, uint32(s)+100))
	f = *(*int32)(unsafe.Add(a, uint32(k)+16))
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = *(*int32)(unsafe.Add(a, uint32(f+(l|t)<<2)))
	if n == -1 {
		goto d
	}
	g = n + f
	o = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if o == b {
		i = g
		goto b
	}
	c = g
	d = o
e:
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u != l {
		goto a
	}
	if d == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p != v {
		goto a
	}
	w = Fn28009(m, d+16, b+16, p)
	a = m.M
	if w == 0 {
		i = c
		goto b
	}
a:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q == -1 {
		goto f
	}
	h = q + f
	r = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if r != b {
		c = h
		d = r
		goto e
	}
	i = h
b:
	e = i
c:
	if e == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	*(*int32)(unsafe.Add(a, uint32(l3))) = l0
	return 0
d:
	e = 0
	goto c
f:
	e = 0
	goto c
g:
	return -1
}
func Fn11723(m *base.Module, l0 float64) int32 {
	var b, a, c float64
	b = float64(4.294967296e+09)
	a = base.F64_copysign(base.F64_sub(l0, base.F64_mul(base.F64_trunc(base.F64_mul(l0, float64(2.3283064365386963e-10))), b)), l0)
	if base.F64_lt(a, float64(0)) != 0 {
		c = base.F64_add(base.F64_ceil(a), b)
	} else {
		c = a
	}
	return base.I32_trunc_sat_f64_u(c)
}
func Fn11764(m *base.Module, l0 int32, l1 int32) {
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
func Fn11786(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, g, d int32
	e = *(*int32)(unsafe.Add(a, _consts[132]))
	if l0 != 0 {
		b = e
	} else {
		b = 8595
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = b
	f = *(*int32)(unsafe.Add(a, _consts[134]))
	if l0 != 0 {
		c = f
	} else {
		c = 8594
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = c
	g = *(*int32)(unsafe.Add(a, _consts[135]))
	if l0 != 0 {
		d = g
	} else {
		d = 8596
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = d
	return
}
func Fn11803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, w, b, j, x, N, k, y, z, d, O, l, e, P, A, n int32
	var B, c, o, C, Q, p, D, E, f, R, q, g, S, F, r, G int32
	var s, H, T, t, I, J, h, U, u, i, V, K, v int32
	_, _, _ = O, R, U
	L = int32(*(*uint8)(unsafe.Add(a, _consts[137])))
	if L != 0 {
		goto d
	}
	w = 25644308
	b = Fn28022(m, l0)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[138]))
	x = (j + b) & 536870911
	*(*int32)(unsafe.Add(a, _consts[138])) = x
	N = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = N + base.B2i32(uint32(x) < uint32(j)) + int32(uint32(b)>>29)
	k = j & 63
	if k != 0 {
		goto e
	}
	l = l0
	e = b
f:
	if uint32(e) < 64 {
		goto g
	}
	P = Fn7730(m, w, l, e&-64)
	a = m.M
	A = P
	n = e & 63
h:
	if n == 0 {
		goto a
	}
	base.MemoryCopy(m, int32(25644332), A, n)
a:
	B = 25644308
	c = Fn28022(m, l1)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[138]))
	C = (o + c) & 536870911
	*(*int32)(unsafe.Add(a, _consts[138])) = C
	Q = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = Q + base.B2i32(uint32(C) < uint32(o)) + int32(uint32(c)>>29)
	p = o & 63
	if p != 0 {
		goto i
	}
	q = l1
	g = c
j:
	if uint32(g) < 64 {
		goto k
	}
	S = Fn7730(m, B, q, g&-64)
	a = m.M
	F = S
	r = g & 63
l:
	if r == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(25644332), F, r)
b:
	if l3 != 0 {
		goto m
	}
d:
	return
e:
	y = 25644332
	z = y + k
	d = 64 - k
	if uint32(b) < uint32(d) {
		goto n
	}
	if d != 0 {
		goto o
	}
p:
	O = Fn7730(m, w, y, 64)
	a = m.M
	l = l0 + d
	e = b - d
	goto f
n:
	if b == 0 {
		goto a
	}
	base.MemoryCopy(m, z, l0, b)
	goto a
o:
	base.MemoryCopy(m, z, l0, d)
	goto p
g:
	A = l
	n = e
	goto h
i:
	D = 25644332
	E = D + p
	f = 64 - p
	if uint32(c) < uint32(f) {
		goto q
	}
	if f != 0 {
		goto r
	}
s:
	R = Fn7730(m, B, D, 64)
	a = m.M
	q = l1 + f
	g = c - f
	goto j
q:
	if c == 0 {
		goto b
	}
	base.MemoryCopy(m, E, l1, c)
	goto b
r:
	base.MemoryCopy(m, E, l1, f)
	goto s
k:
	F = q
	r = g
	goto l
m:
	G = 25644308
	s = *(*int32)(unsafe.Add(a, _consts[138]))
	H = (s + l3) & 536870911
	*(*int32)(unsafe.Add(a, _consts[138])) = H
	T = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = T + base.B2i32(uint32(H) < uint32(s)) + int32(uint32(l3)>>29)
	t = s & 63
	if t != 0 {
		goto t
	}
	u = l2
	i = l3
u:
	if uint32(i) < 64 {
		goto v
	}
	V = Fn7730(m, G, u, i&-64)
	a = m.M
	K = V
	v = i & 63
w:
	if v == 0 {
		goto c
	}
	base.MemoryCopy(m, int32(25644332), K, v)
c:
	goto d
t:
	I = 25644332
	J = I + t
	h = 64 - t
	if uint32(l3) < uint32(h) {
		goto x
	}
	if h != 0 {
		goto y
	}
z:
	U = Fn7730(m, G, I, 64)
	a = m.M
	u = l2 + h
	i = l3 - h
	goto u
x:
	if l3 == 0 {
		goto c
	}
	base.MemoryCopy(m, J, l2, l3)
	goto c
y:
	base.MemoryCopy(m, J, l2, h)
	goto z
v:
	K = u
	v = i
	goto w
}
func Fn11837(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, c, g, d, h, i int32
	b = *(*int32)(unsafe.Add(a, _consts[140]))
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = Fn9490(m, (e-int32(uint32(f^-1)>>30)&1)<<4+56)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	d = c + 8
	h = *(*int32)(unsafe.Add(a, _consts[140]))
	Fn11602(m, d, h)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return d
	}
a:
	return 0
}
func Fn11869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn11871(m, l0, h, l2, l3, l4)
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
	j = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	if j != 0 {
		goto f
	}
	n = Fn10023(m)
	a = m.M
	if n == 0 {
		goto a
	}
	o = Fn10031(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = Fn10032(m)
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
	r = *(*int32)(unsafe.Add(a, _consts[107]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+44))
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	goto h
a:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	goto b
f:
	k = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	l = *(*int32)(unsafe.Add(a, _consts[143]))
	f = l
	goto g
e:
	return
}
func Fn11872(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, d, e, i, j, k, l, n, o, f, p, g, q, r int32
	var s, t, u int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = b + 12
	d = b + 8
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
	i = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	if i != 0 {
		goto c
	}
	l = Fn10023(m)
	a = m.M
	if l == 0 {
		goto a
	}
	n = Fn10031(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	o = Fn10032(m)
	a = m.M
	f = o
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p == 0 {
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn11871(m, l0, s, t, l1, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto f
	}
	m.G0 = b + 16
	return
b:
	q = *(*int32)(unsafe.Add(a, _consts[107]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+44))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	goto e
a:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	goto b
c:
	j = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	k = *(*int32)(unsafe.Add(a, _consts[143]))
	f = k
	goto d
f:
	return
}
func Fn11873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, d, c, e, f, k, l, n, o, p, q, g, r, h, s int32
	var t, u, i, v int32
	j = m.G0
	b = j - 16
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	i = l0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	Fn11871(m, 64, i, l1, l2, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = 64
	c = b + 12
	e = b + 4
	if base.I32_popcnt(d) != 1 {
		goto a
	}
	f = base.I32_ctz(d)
	if 14 < uint32(f) {
		goto a
	}
	if int32(1)<<(uint(f)%32)&30671 == 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	if k != 0 {
		goto f
	}
	o = Fn10023(m)
	a = m.M
	if o == 0 {
		goto a
	}
	p = Fn10031(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	q = Fn10032(m)
	a = m.M
	g = q
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r == 0 {
		goto b
	}
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = u
	goto d
b:
	s = *(*int32)(unsafe.Add(a, _consts[107]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+44))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	goto h
a:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	goto b
f:
	l = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	n = *(*int32)(unsafe.Add(a, _consts[143]))
	g = n
	goto g
e:
	return
}
func Fn11895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, b, d, e int32
	if l1 == 0 {
		*(*int32)(unsafe.Add(a, _consts[144])) = 1048576
		return 0
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn11427(m, l1, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if 0 <= b {
		goto b
	}
	Fn11872(m, 2, 8618152, 0)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return -1
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, _consts[144])) = b
	return 0
}
func Fn11898(m *base.Module) int32 {
	e := m.M
	var a, b, f, g, c, d int32
	a = 23228256
b:
	b = *(*int32)(unsafe.Add(e, uint32(a)))
	if b == 0 {
		goto a
	}
	f = Fn9614(m, b)
	e = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	if f != 0 {
		goto a
	}
	d = -1
d:
	return d
e:
	d = 0
	goto d
a:
	c = a + 4
	if uint32(c) < 23228444 {
		a = c
		goto b
	}
	goto e
c:
	return 0
}
func Fn11909(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = m.G0
	m.G0 = b - 32
	c = m.G0
	if c < 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[145]))
	e = Fn27955(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[146]))
	if g == 8 {
		goto b
	}
	Fn8950(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = m.G0
	m.G0 = i + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn11970(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, f, g, h, i, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[147])))
	if c != 0 {
		goto a
	}
b:
	return
a:
	b = c
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e != 0 {
		b = e
		goto c
	}
	goto b
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.T0[l1].(func(*base.Module, int32, int32, int32, int32, int32))(m, f, g, d, h, l2)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto e
	}
	return
}
func Fn11978(m *base.Module, l0 int32) {
	a := m.M
	var w, x, y, z, A, h, b, B, C, n, i, o, c, D, E, p int32
	var f, F, q, r, s, e, j, d, t, G, k, u, g, v, l, H int32
	var I int32
	_ = z
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < 0 {
		goto e
	}
	if l0 == 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if y&1 == 0 {
		goto a
	}
	z = Fn9102(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if b != 0 {
		goto f
	}
	s = h
g:
	e = l0 + 44
	j = s - e
	d = 0
h:
	t = 0
	*(*int32)(unsafe.Add(a, _consts[146])) = t
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = Fn12027(m, G, d+e, j-d)
	a = m.M
	if t < k {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, _consts[146]))
	if u == 27 {
		g = d
		goto c
	}
	if u != 0 {
		goto j
	}
	g = d
c:
	if g != j {
		d = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = e
	l = 1
d:
	if l != 0 {
		goto a
	}
	Fn8950(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
a:
	I = m.G0
	m.G0 = I + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
f:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(B)
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(C)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(n)
	i = 8
	o = b + i
	c = h - o
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(c)
	D = int32(uint32(n) >> (uint(i) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(D)
	E = int32(uint32(c) >> (uint(i) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(E)
	p = (c + 7) & -8
	f = p - c
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(f)
	if p != c {
		goto k
	}
	q = h
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	r = q + f
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = r
	s = r
	goto g
k:
	if f != 0 {
		goto m
	}
n:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = F
	goto l
m:
	base.MemoryFill(m, c+o, int32(0), f)
	goto n
j:
	if j == k {
		goto o
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = e
	l = v
	goto d
i:
	g = d + k
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = e
	l = 1
	goto d
}
func Fn12066(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d, e, f int32
	c = m.G0
	a = c - 16
	m.G0 = a
	d = Fn12064(m, 1, l0, 0, 25667404, 25667440, 4096, a+12)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(b, _consts[146])) = d
	f = *(*int32)(unsafe.Add(b, uint32(a)+12))
	m.G0 = a + 16
	return f
}
func Fn12067(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d, e, f int32
	c = m.G0
	a = c - 16
	m.G0 = a
	d = Fn12064(m, 2, 0, l0, 25667404, 25667440, 4096, a+12)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(b, _consts[146])) = d
	f = *(*int32)(unsafe.Add(b, uint32(a)+12))
	m.G0 = a + 16
	return f
}
func Fn12090(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	if uint32(l1-1025) <= 4294966271 {
		*(*int32)(unsafe.Add(a, _consts[146])) = 28
		return -1
	}
	b = 1
	c = l1 - b
	d = l0 + int32(uint32(c)>>3)
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	f = int32(int64(e) | int64(b<<(uint(c&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(f)
	return 0
}
func Fn12098(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, e, h, a, f, i, g, b int32
	d = 0
	e = *(*int32)(unsafe.Add(c, _consts[149]))
	if e == d {
		b = d
		goto a
	}
	h = *(*int32)(unsafe.Add(c, _consts[150]))
	a = h
	f = e
b:
	i = *(*int32)(unsafe.Add(c, uint32(a+68)))
	if i == l0 {
		b = a
		goto a
	}
	g = f - 1
	if g != 0 {
		a = a + 176
		f = g
		goto b
	}
	b = 0
a:
	return b
}
func Fn12118(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, d int32
	c = 0
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if e == c {
		goto b
	}
a:
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(g)
	d = c
c:
	return d
d:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	d = h
	goto c
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != f {
		goto d
	}
	goto a
	goto a
}
func Fn12119(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if c == 0 {
		goto b
	}
a:
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(e)
	return 0
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 4
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 3 < uint32(d-b) {
		goto c
	}
	goto a
	goto a
}
func Fn12120(m *base.Module, l0 int32) int64 {
	a := m.M
	var c, d, b, e int32
	var f int64
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if c == 0 {
		goto b
	}
a:
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(e)
	return 0
c:
	f = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 8
	return f
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 7 < uint32(d-b) {
		goto c
	}
	goto a
	goto a
}
func Fn12131(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, d, i, r, s, t, j, u, k, v, l, n, e, w, x int32
	var o, g, c, p, q, f int32
	var y int64
	h = 0
	b = *(*int32)(unsafe.Add(a, _consts[151]))
	if b == h {
		f = h
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = 0
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r&4 != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, uint32(k+(v|d)<<2)))
	if l == -1 {
		g = i
		goto b
	}
	n = l
g:
	e = n + k
	w = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if w != d {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if x != 0 {
		goto c
	}
	c = e
d:
	p = 0
	q = base.B2i32(c != p)
	if l1 == p {
		f = q
		goto a
	}
	if c == 0 {
		f = q
		goto a
	}
	y = int64(*(*int32)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(l1))) = y
	f = 1
a:
	return f
b:
	c = g
	goto d
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(d) < uint32(s) {
		goto h
	}
i:
	c = 0
	goto d
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = t + d<<4
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if u != 0 {
		g = j
		goto b
	}
	goto i
e:
	g = i
	goto b
c:
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if o != -1 {
		n = o
		goto g
	}
	goto e
	goto e
}
func Fn12141(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j int32
	_ = g
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, _consts[152]))
	if c == 0 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if d != 8 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = Fn11319(m, c, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	Fn11805(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
b:
	return
}
func Fn12149(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, c, f, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = b - 48
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b-40))))
	if f == 0 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, _consts[104]))
	if h == 0 {
		goto f
	}
a:
	return
c:
	Fn9528(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
b:
	return
d:
	Fn12147(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	goto e
f:
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b-39))) = uint8(i)
	Fn12147(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn12167(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e, f, g, h, i, j int32
	_, _, _ = e, g, i
	d = m.G0
	c = d - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, _consts[153]))
	e = Fn27978(m, 9298083, 11, 1, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	g = Fn28034(m, b, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn27970(m, 10, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn12180(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = 1
	if uint32(l0) <= uint32(b) {
		goto b
	}
	c = l0
a:
	d = Fn28044(m, c)
	a = m.M
	if d == 0 {
		goto c
	}
	return d
b:
	c = b
	goto a
d:
	Fn12167(m, 8853998, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *(*int32)(unsafe.Add(a, _consts[154]))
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
func Fn12192(m *base.Module, l0 int32, l1 int32) int32 {
	h := m.M
	var b, c, d, e, g, f, a int32
	_ = g
	b = 0
	c = 256
	for {
		d = (b + c) >> 1
		e = *(*int32)(unsafe.Add(h, uint32(l1+d<<2)))
		g = base.B2i32(l0 < e)
		if l0 < e {
			f = d
		} else {
			f = c
		}
		if l0 < e {
			a = b
		} else {
			a = d
		}
		if f-a != 1 {
			b = a
			c = f
			continue
		}
		break
		break
	}
	return a
}
func Fn12244(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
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
	g = m.G0
	m.G0 = g + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != -1 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[e].(func(*base.Module, int32))(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto f
	}
	goto c
d:
	if b&1 == 0 {
		goto g
	}
h:
	goto e
g:
	Fn28045(m, b)
	a = m.M
	goto h
f:
	return
}
func Fn12274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32 {
	b := m.M
	var c, a, d, e int32
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l14
	d = Fn12273(m, l0, l1, l2, l3, l4, l5, l6, l7, l8, l9, l10, l11, l12, l13, l14)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d
}
func Fn12280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32 {
	c := m.M
	var b, d, a, e, f int32
	b = 0
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l14
	e = Fn12272(m, l0, l1, l2, l3, l4, l5, l6, l7, l8, b, l9, l10, l11, l12, b, l13, l14)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn12423(m *base.Module) int32 {
	b := m.M
	var d, e, a, f, c, g, h, i int32
	Fn12462(m)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[155]))
	a = m.T0[e].(func(*base.Module, int32) int32)(m, 520)
	b = m.M
	f = m.ExcPending
	if f != 0 {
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
	c = 0
	base.MemoryFill(m, a, c, int32(520))
	g = Fn12421(m, a, c, c)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if 0 <= g {
		goto d
	}
	Fn12422(m, a)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto c
d:
	return a
}
func Fn12424(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a, e, f, g, h int32
	Fn12462(m)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[155]))
	a = m.T0[d].(func(*base.Module, int32) int32)(m, 520)
	b = m.M
	e = m.ExcPending
	if e != 0 {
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
	base.MemoryFill(m, a, int32(0), int32(520))
	f = Fn12421(m, a, l0, l1)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if 0 <= f {
		goto d
	}
	Fn12422(m, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto c
d:
	return a
}
func Fn12472(m *base.Module, l0 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[h].(func(*base.Module, int32))(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto d
e:
	d = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[d].(func(*base.Module, int32))(m, b)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto f
	}
b:
	return
g:
	f = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[f].(func(*base.Module, int32))(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn12551(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, k, c int32
	d = 0
	b = Fn12549(m, l0, l1)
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
func Fn12564(m *base.Module) int32 {
	b := m.M
	var d, a, e int32
	var c int64
	d = *(*int32)(unsafe.Add(b, _consts[155]))
	a = m.T0[d].(func(*base.Module, int32) int32)(m, 44)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
		*(*int64)(unsafe.Add(b, uint32(a))) = c
	} else {
	}
	return a
}
func Fn12597(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, c, g, h, i, b, j int32
	if l0 != 0 {
		goto b
	}
	b = 0
	Fn12269(m, b, b, b, 23, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
b:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if d&2 != 0 {
		goto c
	}
	c = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, c, g, h, 23, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12391(m, e)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
}
func Fn12671(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b, k int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[156]))
	if e != 0 {
		goto b
	}
	i = Fn12668(m, l0, l1, l2)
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
	f = *(*int32)(unsafe.Add(a, _consts[156]))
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
func Fn12674(m *base.Module, l0 int32) int32 {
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
func Fn12675(m *base.Module, l0 int32) int32 {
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
func Fn12677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(l2) < uint32(c) {
		a = l2
	} else {
		a = c
	}
	if a != 0 {
		d = *(*int32)(unsafe.Add(b, uint32(l0)))
		base.MemoryCopy(m, l1, d, a)
	} else {
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = e + a
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = f - a
	return a
}
func Fn12734(m *base.Module, l0 int32, l1 int32) {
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
	Fn12724(m, l0, f)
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
	Fn12724(m, b, b)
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
func Fn12789(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	if l0 != 0 {
		goto a
	}
b:
	return
a:
	b = l0
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d != 0 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[g].(func(*base.Module, int32))(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto f
	}
	if c != 0 {
		b = c
		goto c
	}
	goto b
d:
	e = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[e].(func(*base.Module, int32))(m, d)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto e
	}
f:
	return
}
func Fn12799(m *base.Module, l0 int32) {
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
	Fn12269(m, c, c, c, 1, c)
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
	Fn12269(m, b, b, b, 1, b)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
a:
	return
d:
	Fn12391(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12812(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, c, f, g int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if c == 0 {
		goto a
	}
	m.T0[c].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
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
	return
}
func Fn12814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, c, f, g int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c == 0 {
		goto a
	}
	m.T0[c].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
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
	return
}
func Fn12815(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, c, f, g int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c == 0 {
		goto a
	}
	m.T0[c].(func(*base.Module, int32, int32, int32))(m, l0, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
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
	return
}
func Fn12816(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, c, f, g int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if c == 0 {
		goto a
	}
	m.T0[c].(func(*base.Module, int32, int32, int32))(m, l0, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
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
	return
}
func Fn12833(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, h, g, i, c int32
	b = 0
	if l0 == b {
		return -1
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if d == 0 {
		c = b
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		if e != 0 {
			f = e
		} else {
			f = d
		}
		h = *(*int32)(unsafe.Add(a, uint32(f)+4))
		g = h - 2
		if 16 < uint32(g) {
			c = b
		} else {
			i = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[157]))))
			c = i
		}
	}
	return c
}
func Fn12879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, f, g, e, c int32
	d = -1
	if l0 == 0 {
		c = d
		goto a
	}
	b = Fn12874(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if b < 0 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	e = g + b<<3
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	c = b
a:
	return c
b:
	return 0
}
func Fn12907(m *base.Module, l0 int32, l1 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[g].(func(*base.Module, int32))(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto f
	}
	goto c
d:
	e = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[e].(func(*base.Module, int32))(m, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto e
	}
f:
	return
}
func Fn12908(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h int32
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[155]))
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
	g = Fn12689(m, l0)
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
	Fn12269(m, c, c, c, 18, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
}
func Fn13056(m *base.Module, l0 int32) {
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
	Fn12269(m, d, c, e, 17, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return
	}
	return
}
func Fn13057(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, e, a, c, f, g, h int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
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
	a = l0
d:
	c = *(*int32)(unsafe.Add(b, uint32(a)))
	f = *(*int32)(unsafe.Add(b, _consts[17]))
	m.T0[f].(func(*base.Module, int32))(m, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto e
	}
	if c != 0 {
		a = c
		goto d
	}
	goto c
e:
	return
}
func Fn13081(m *base.Module, l0 int32, l1 int32) {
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
func Fn13082(m *base.Module, l0 int32) {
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
func Fn13083(m *base.Module, l0 int32) {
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
func Fn13084(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn13085(m *base.Module, l0 int32, l1 int32) {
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
func Fn13093(m *base.Module, l0 int32, l1 int32) {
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
func Fn13096(m *base.Module, l0 int32) {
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
	Fn12269(m, d, c, e, 16, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return
	}
	return
}
func Fn13097(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, k, d, e, f, h, l, i, c, j int32
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
		goto a
	}
	b = g
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if k != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == l1 {
		goto e
	}
	if d == 0 {
		goto f
	}
	if l1 == 0 {
		goto g
	}
	e = d
	f = l1
h:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != l {
		goto i
	}
	i = 1
	if h != 0 {
		e = e + i
		f = f + i
		goto h
	}
	c = 1
b:
	if c == 0 {
		goto c
	}
	return b
a:
	return 0
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j != 0 {
		b = j
		goto d
	}
	goto a
e:
	c = 1
	goto b
f:
	c = 0
	goto b
g:
	c = 0
	goto b
i:
	c = 0
	goto b
}
func Fn13135(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, o, i, p, q, r, e, g, s, j, b, t, u, v, w, h int32
	var k, l, c, n, x, d int32
	f = 1
	if l0 == 0 {
		d = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		d = f
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		d = f
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 2 < uint32(p-6) {
		d = 0
		goto a
	}
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto d
	}
	e = 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		c = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if j == 0 {
		c = e
		goto b
	}
	b = j
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	switch u - 2 {
	case 0, 12:
		goto f
	default:
	}
	w = Fn13128(m, b)
	a = m.M
	h = base.B2i32(w == 0)
g:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k == 7 {
		goto h
	}
	if h == 0 {
		goto c
	}
	c = 0
b:
	n = c
i:
	x = m.G0
	m.G0 = x + 32
	d = n
a:
	return d
d:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	n = base.B2i32(k != 7)
	goto i
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = base.B2i32(v != 0)
	goto g
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l != 0 {
		b = l
		goto e
	}
	goto j
h:
	if h == 0 {
		c = e
		goto b
	}
	goto c
	goto c
}
func Fn13188(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, c, d, e, n, i, j, k, l, f, o, p, g int32
	h = 0
	if l0 == l1 {
		g = h
		goto a
	}
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b != c {
		goto e
	}
f:
	l = 0
g:
	f = l
c:
	if f != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == p {
		g = h
		goto a
	}
b:
	g = -1
a:
	return g
d:
	return 1
e:
	if b == 0 {
		goto h
	}
	if c == 0 {
		goto i
	}
	d = b
	e = c
j:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	j = n - i
	if j != 0 {
		l = j
		goto g
	}
	k = 1
	if i != 0 {
		d = d + k
		e = e + k
		goto j
	}
	goto f
h:
	f = -1
	goto c
i:
	f = 1
	goto c
}
func Fn13419(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13440(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, e, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&-16777216 != 50331648 {
		d = 0
		goto a
	}
	c = 2
	e = Fn15949(m, l1, base.I64_extend_i32_u(b&65535), c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e != 0 {
		d = c
		goto a
	}
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	return 1
b:
	return 0
}
func Fn13462(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15908(m, d, 8990245, 233)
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
	c = Fn15920(m, f, g, 8990245, 237)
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
func Fn13469(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var c, d, e, a, f, g, h, i, b int32
	c = 0
	if l2 == c {
		goto c
	}
	a = Fn16906(m, l2)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		b = c
		goto b
	}
	g = Fn13468(m, l0, l1, a)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		b = 1
		goto b
	}
	Fn16595(m, a)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = 0
b:
	return b
c:
	d = Fn13468(m, l0, l1, 0)
	e = m.ExcPending
	if e == 0 {
		return d
	}
a:
	return 0
}
func Fn13489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, i, j int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		b = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
		f = *(*int32)(unsafe.Add(a, uint32(b)+84))
		g = *(*int32)(unsafe.Add(a, uint32(b)+76))
		h = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, e, 0, l1, l2, l3, l4, f)
		a = m.M
		i = m.ExcPending
		if i != 0 {
			return 0
		}
		j = m.G0
		m.G0 = j + 32
		return h
	}
}
func Fn13513(m *base.Module) {
	a := m.M
	var b, c, d, e, f, g int32
	_ = b
	b = Fn13496(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn27998(m, 25498704, 9, 64, 9042)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn27998(m, 25499280, 167, 64, 9042)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn27998(m, 25509968, 2, 64, 9042)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		g = 1
		*(*uint8)(unsafe.Add(a, _consts[158])) = uint8(g)
		return
	}
a:
	return
}
func Fn13535(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn15026(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8988676, 1039, 8433610)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 20, 273, b, b)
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
func Fn13551(m *base.Module, l0 int32) int32 {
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
func Fn13554(m *base.Module, l0 int32) {
	a := m.M
	var e, c, b, d, f, g, h, i, j int32
	_ = i
	if l0 != 0 {
		goto b
	}
	b = 0
c:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	Fn13994(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(g)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	i = Fn13766(m, b+2708)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto d
	}
	c = l0
e:
	b = c
	goto c
d:
	c = 0
	goto e
a:
	return
}
func Fn13557(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, i, c, d, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if g != 1 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if h != 0 {
		goto a
	}
	b = Fn15018(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if b != 0 {
		goto c
	}
	f = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = f
a:
	return
b:
	return
c:
	c = 2
	if b&-8388608 == 16777216 {
		goto e
	}
	d = 1
f:
	if b < 0 {
		goto g
	}
	e = d
h:
	f = e
	goto d
e:
	d = c
	goto f
g:
	e = c
	goto h
}
func Fn13558(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, i, j, c, k int32
	b = 0
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < b {
		goto b
	}
	if l0 == 0 {
		c = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		c = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[159])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[160])))
	i = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l0, g)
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
func Fn13570(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn13572(m *base.Module, l0 int32) int32 {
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
func Fn13573(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, p, q, b, r, j, c, d, e, k, l, n, f, o, g, h int32
	i = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p != q {
		h = i
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+584))
	if b != r {
		h = i
		goto a
	}
	j = 588
	c = 0
	if b == c {
		g = c
		goto b
	}
	d = l0 + j
	e = l1 + j
	k = b
c:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if l == n {
		goto d
	}
	g = l - n
b:
	h = g
a:
	return h
d:
	f = 1
	o = k - f
	if o != 0 {
		d = d + f
		e = e + f
		k = o
		goto c
	}
	g = c
	goto b
}
func Fn13578(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, e, f, d int32
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+720))
	if c == b {
		d = b
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(c)+12))
		if e == 0 {
			d = b
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = e
			f = *(*int32)(unsafe.Add(a, uint32(c)+16))
			*(*int32)(unsafe.Add(a, uint32(l2))) = f
			d = 1
		}
	}
	return d
}
func Fn13589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = Fn16907(m, d, l1, e, f)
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
	j = Fn16908(m, i, l2)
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
func Fn13610(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn13644(m, b, l1, 1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		c = h
		goto d
	}
g:
	return 0
e:
	j = Fn13641(m, d, l1, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto g
	}
	e = j
	goto f
}
func Fn13666(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, f, j, k, g, d, l, n, o, e, p, q, r, s int32
	var c int32
	_ = r
	b = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if h == b {
		c = b
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if i&1 != 0 {
		c = b
		goto a
	}
	f = 0
	if l0 == f {
		g = f
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		g = f
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	g = k
c:
	if g != 0 {
		c = b
		goto a
	}
	d = 0
	if l0 == d {
		e = d
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 0 {
		e = d
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if n != 0 {
		e = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	e = base.B2i32(o == 0)
b:
	if e != 0 {
		c = b
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	r = Fn13664(m, p, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	c = 1
a:
	return c
d:
	return 0
}
func Fn13685(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = m.G0
	m.G0 = b - 32
	c = m.G0
	if c < 0 {
		goto c
	}
	if l0 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+2188))
	Fn15908(m, e, 8989007, 124)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn13432(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = m.G0
	m.G0 = h + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn13691(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn13706(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, b, g, h, i, j, e, k, c int32
	d = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = Fn13491(m, l1, b+12, g)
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
	e = Fn13707(m, l0, j)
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
func Fn13727(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, b, c, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(d)+116))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if f&2 == 0 {
		return 1
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	if g == 0 {
		return 0
	}
	if l2 != 0 {
		b = 728
	} else {
		b = 724
	}
	if l2 != 0 {
		c = 736
	} else {
		c = 732
	}
	h = Fn13726(m, l1, l0+b, l0+c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	return h
}
func Fn13760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, b, e, f, g int32
	if 16385 <= uint32(l3) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 1
	f = Fn13761(m, l0, l1, l2, l3, l4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
b:
	Fn15026(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8990385, 617, 8539784)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn13998(m, l0, 80, 786691, b, b)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return -1
	}
a:
	return 0
}
func Fn13786(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, k, c, l, h, i, d, j, n, e, f, o, p int32
	g = 13
	b = *(*int32)(unsafe.Add(a, uint32(l0)+2476))
	if b == 0 {
		f = g
	} else {
		if b == 0 {
			c = 0
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(b)))
			c = k
		}
		if c == 0 {
			h = 0
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(c)+16))
			h = l & 983047
		}
		if h != 2 {
			f = g
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0)+2476))
			d = 0
			if i == d {
				e = d
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(i)))
				if j == 0 {
					e = d
				} else {
					n = *(*int32)(unsafe.Add(a, uint32(j)+4))
					e = n
				}
			}
			f = e + 13
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+2484))
	return o + (f + p)
}
func Fn13787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, i, c, d, e, f, g, h, j, k int32
	b = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+2472))
	if i == b {
		f = 0
		g = l2
		h = b
	} else {
		c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		d = base.B2i32(c == 23)
		if c == 23 {
			e = 1116
		} else {
			e = 0
		}
		f = d
		g = d + l2
		h = e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	j = Fn13799(m, l0, g, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	return base.B2i32(j != 0)
}
func Fn13864(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+908))
	Fn15908(m, b, 8978550, 1434)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+908)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if d != 0 {
		goto b
	}
c:
	return 1
a:
	return 0
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+916))
	Fn15908(m, e, 8978550, 1438)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+916)) = 0
	goto c
}
func Fn13876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var c, d, e, a, f, b int32
	c = 1
	if l1 != 2048 {
		b = c
		goto b
	}
	if l2 != 0 {
		b = c
		goto b
	}
	Fn15026(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn15027(m, 8978550, 1623, 8526586)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	a = 0
	Fn13998(m, l0, 109, 420, a, a)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = a
b:
	return b
a:
	return 0
}
func Fn13884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, g, b, h int32
	c = Fn14065(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == 0 {
		goto c
	}
	Fn15026(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn15027(m, 8978550, 1591, 8549830)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	Fn13998(m, l0, 50, 110, b, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return 0
	}
a:
	return 0
b:
	return 0
c:
	return 1
}
func Fn13926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, b, f int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2008)))
	if c&1 != 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+224))
		*(*int32)(unsafe.Add(a, uint32(l0)+224)) = d | 512
		e = *(*int32)(unsafe.Add(a, uint32(l0)+952))
		if e != 0 {
		} else {
			b = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
			f = *(*int32)(unsafe.Add(a, uint32(b)+784))
			*(*int32)(unsafe.Add(a, uint32(b)+784)) = f | 1
		}
	}
	return 1
}
func Fn13941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l8)+4))
	if b == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l8)))
	g = m.T0[b].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l3, l4, l7, f)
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
	c = 1
	goto d
c:
	return 0
}
func Fn14007(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, d, h, c int32
	b = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if e == b {
		c = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if f == 0 {
		c = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if g == 0 {
		c = b
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if h != 0 {
		goto b
	}
	c = base.B2i32(d == 13)
a:
	return c
b:
	return base.B2i32(d == 0) | base.B2i32(d == 22)
}
func Fn14046(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c int64
	var d, e, f, g, b, h int32
	c = int64(*(*int32)(unsafe.Add(a, uint32(l0)+2612)))
	d = Fn15949(m, l1, c, 1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2612)) = -1
	return 1
a:
	return 0
b:
	Fn15026(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn15027(m, 8988631, 690, 8792674)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	Fn13998(m, l0, 80, 786691, b, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
}
func Fn14051(m *base.Module, l0 int32, l1 int32) int32 {
	var b, d, e, f, g, a, h, c int32
	b = 1
	d = Fn15949(m, l1, 1, b)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	c = b
c:
	return c
a:
	return 0
b:
	Fn15026(m)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn15027(m, 8988631, 964, 8971940)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	a = 0
	Fn13998(m, l0, 80, 786691, a, a)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = a
	goto c
}
func Fn14151(m *base.Module, l0 int32) {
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
	Fn15908(m, l0, 8989020, 369)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto d
	}
a:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15908(m, c, 8989020, 367)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		goto c
	}
d:
	return
}
func Fn14155(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, o, i, p, q, d, e, f, j, k, l, g, n, c, r, s int32
	var h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = b - o
	if i != 0 {
		h = i
		goto a
	}
	if b != 0 {
		goto c
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = r - s
a:
	return h
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = 0
	if b == d {
		c = d
		goto b
	}
	e = p
	f = q
	j = b
e:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if k == l {
		goto f
	}
	c = k - l
b:
	if c != 0 {
		h = c
		goto a
	}
	goto d
f:
	g = 1
	n = j - g
	if n != 0 {
		e = e + g
		f = f + g
		j = n
		goto e
	}
	c = d
	goto b
}
func Fn14171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, e, f, g, h, i, j, d, k, l, b int32
	c = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = Fn14099(m, e, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		b = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = Fn14240(m, h, l1, l2, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		b = c
		goto b
	}
	d = 1
	if l4 == 0 {
		b = d
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn14152(m, k, l4, l5)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = d
b:
	return b
a:
	return 0
}
func Fn14172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn14175(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn14198(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, e, a, f, g, h, d int32
	b = 0
	e = m.G0
	a = e - 16
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = b
	f = Fn14199(m, a+12, l0, b, b, b)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(c, uint32(a)+12))
	m.G0 = a + 16
	if f != 0 {
		d = h
	} else {
		d = 0
	}
	return d
}
func Fn14242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn14247(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, c, j, k, l, b, n, d int32
	if l0 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = Fn16144(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn16136(m, f)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = Fn15572(m, h)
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
	return 23440220
a:
	return 0
c:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8979492, 168, 8886209)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 13, 229, b, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = b
	goto d
}
func Fn14262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, g, v, w, x, y, aq, d, l, z, h, A, b, B, n, C int32
	var D, E, F, G, e, H, o, ar, as, at, au, p, I, J, K, L int32
	var N, q, O, av, P, Q, R, S, r, c, f, s, T, U, V, aw int32
	var W, X, ax, Y, Z, aa, ab, ac, ad, ae, i, j, af, ag, ay, ah int32
	var ai, az, aj, ak, t, al, k, am, an int32
	var u, ao int64
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(ap)))
	v = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if v&1 != 0 {
		goto d
	}
e:
	w = 0
	x = int32(uint32(v)>>1) & base.B2i32(g < w)
	if x != 0 {
		goto f
	}
	y = g
g:
	aq = m.G0
	d = aq - 16
	u = base.I64_extend_i32_u(y)
	l = 7
	z = 0
h:
	h = base.I32_wrap_i64(u)
	*(*uint8)(unsafe.Add(a, uint32(d+8+l))) = uint8(h)
	A = 1
	b = z + A
	ao = int64(uint64(u) >> 8)
	if ao != 0 {
		u = ao
		l = l - A
		z = b
		goto h
	}
	if b != 0 {
		goto i
	}
	if l1 == 0 {
		k = 1
		goto a
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(aw)
	am = 1
j:
	an = am
k:
	return an
d:
	if g == 0 {
		an = -1
		goto k
	}
	goto e
f:
	y = w - g
	goto g
a:
	am = k
	goto j
c:
	if b == 1 {
		k = s
		goto a
	}
	ad = 2
	ae = Z
	i = ac - ad
	j = ab - ad
	af = aa
l:
	ag = 1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(i+ag))))
	ah = 255
	ai = af + (ay^c)&ah
	*(*uint8)(unsafe.Add(a, uint32(j+ag))) = uint8(ai)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aj = 8
	ak = (az^c)&ah + int32(uint32(ai)>>(uint(aj)%32))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ak)
	t = 2
	al = ae - t
	if al != 0 {
		ae = al
		i = i - t
		j = j - t
		af = int32(uint32(ak) >> (uint(aj) % 32))
		goto l
	}
	k = s
	goto a
m:
	W = b - 1
	X = W + V
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	Y = U + (ax ^ c&255)
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(Y)
	Z = W
	aa = int32(uint32(Y) >> 8)
	ab = X
	ac = d + 15
	goto c
i:
	if x == 0 {
		goto n
	}
	n = 255
	if 128 < uint32(h&n) {
		goto o
	}
	if h&255 != 128 {
		goto p
	}
	if 2 <= uint32(b) {
		goto q
	}
	r = 0
r:
	c = 0 - r
	f = r
b:
	s = f + b
	if l1 == 0 {
		k = s
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(c)
	T = 1
	U = c & T
	V = l1 + f
	if b&T != 0 {
		goto m
	}
	Z = b
	aa = U
	ab = V + b
	ac = d + 16
	goto c
n:
	B = 0
	c = B
	f = base.B2i32(base.I32_extend8_s(h) < B)
	goto b
o:
	c = n
	f = 1
	goto b
p:
	c = n
	f = 0
	goto b
q:
	C = 1
	D = b - C
	E = 3
	F = D & E
	G = 0
	if uint32(E) <= uint32(b-2) {
		goto s
	}
	K = G
	L = C
t:
	N = F
	q = L + d - b + 16
	O = K
u:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	P = O | av
	Q = 1
	R = N - Q
	if R != 0 {
		N = R
		q = q + Q
		O = P
		goto u
	}
	S = P
v:
	r = base.B2i32(S != 0)
	goto r
s:
	e = d - b + 20
	H = G
	o = 0
w:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e-1))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e-2))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e-3))))
	p = ar | (as | (at | (H | au)))
	I = 4
	J = o + I
	if D&-4 != J {
		e = e + I
		H = p
		o = J
		goto w
	}
	if F == 0 {
		S = p
		goto v
	}
	K = p
	L = o + 5
	goto t
}
func Fn14263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if e&2 != 0 {
		c = 9327416
	} else {
		c = 9304591
	}
	h = Fn14335(m, l0, c, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	m.G0 = b + 16
	return h
}
func Fn14268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, v, w, aq, d, l, x, g, y, b, z, n, A, B, C, D int32
	var E, e, F, o, ar, as, at, au, p, G, H, I, J, K, q, L int32
	var av, N, O, P, Q, r, c, f, s, R, S, T, aw, U, V, ax int32
	var W, X, Y, Z, aa, ab, ac, h, i, ad, ae, ay, af, ag, az, ah int32
	var ai, t, aj, j, ak, al int32
	var k, am, an, u, ao int64
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int64)(unsafe.Add(a, uint32(ap)))
	v = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if v&1 != 0 {
		goto d
	}
e:
	am = 0
	w = int32(uint32(v)>>1) & base.B2i32(k < am)
	if w != 0 {
		goto f
	}
	an = k
g:
	aq = m.G0
	d = aq - 16
	u = an
	l = 7
	x = 0
h:
	g = base.I32_wrap_i64(u)
	*(*uint8)(unsafe.Add(a, uint32(d+8+l))) = uint8(g)
	y = 1
	b = x + y
	ao = int64(uint64(u) >> 8)
	if ao != 0 {
		u = ao
		l = l - y
		x = b
		goto h
	}
	if b != 0 {
		goto i
	}
	if l1 == 0 {
		j = 1
		goto a
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(aw)
	ak = 1
j:
	al = ak
k:
	return al
d:
	if k == 0 {
		al = -1
		goto k
	}
	goto e
f:
	an = am - k
	goto g
a:
	ak = j
	goto j
c:
	if b == 1 {
		j = s
		goto a
	}
	ab = 2
	ac = X
	h = aa - ab
	i = Z - ab
	ad = Y
l:
	ae = 1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h+ae))))
	af = 255
	ag = ad + (ay^c)&af
	*(*uint8)(unsafe.Add(a, uint32(i+ae))) = uint8(ag)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ah = 8
	ai = (az^c)&af + int32(uint32(ag)>>(uint(ah)%32))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ai)
	t = 2
	aj = ac - t
	if aj != 0 {
		ac = aj
		h = h - t
		i = i - t
		ad = int32(uint32(ai) >> (uint(ah) % 32))
		goto l
	}
	j = s
	goto a
m:
	U = b - 1
	V = U + T
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	W = S + (ax ^ c&255)
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(W)
	X = U
	Y = int32(uint32(W) >> 8)
	Z = V
	aa = d + 15
	goto c
i:
	if w == 0 {
		goto n
	}
	n = 255
	if 128 < uint32(g&n) {
		goto o
	}
	if g&255 != 128 {
		goto p
	}
	if 2 <= uint32(b) {
		goto q
	}
	r = 0
r:
	c = 0 - r
	f = r
b:
	s = f + b
	if l1 == 0 {
		j = s
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(c)
	R = 1
	S = c & R
	T = l1 + f
	if b&R != 0 {
		goto m
	}
	X = b
	Y = S
	Z = T + b
	aa = d + 16
	goto c
n:
	z = 0
	c = z
	f = base.B2i32(base.I32_extend8_s(g) < z)
	goto b
o:
	c = n
	f = 1
	goto b
p:
	c = n
	f = 0
	goto b
q:
	A = 1
	B = b - A
	C = 3
	D = B & C
	E = 0
	if uint32(C) <= uint32(b-2) {
		goto s
	}
	I = E
	J = A
t:
	K = D
	q = J + d - b + 16
	L = I
u:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	N = L | av
	O = 1
	P = K - O
	if P != 0 {
		K = P
		q = q + O
		L = N
		goto u
	}
	Q = N
v:
	r = base.B2i32(Q != 0)
	goto r
s:
	e = d - b + 20
	F = E
	o = 0
w:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e-1))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e-2))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e-3))))
	p = ar | (as | (at | (F | au)))
	G = 4
	H = o + G
	if B&-4 != H {
		e = e + G
		F = p
		o = H
		goto w
	}
	if D == 0 {
		Q = p
		goto v
	}
	I = p
	J = o + 5
	goto t
}
func Fn14269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h int32
	var i int64
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	if e&2 != 0 {
		c = 9323954
	} else {
		c = 9304222
	}
	g = Fn14335(m, l0, c, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	m.G0 = b + 16
	return g
}
func Fn14309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var f, a, b, g, h, c, d int32
	f = m.G0
	a = f - 16
	m.G0 = a
	if l2 <= 0 {
		goto a
	}
	b = Fn14310(m, l0, l1, l2, a+12)
	e = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(e, uint32(a)+12))
	if 0 < b {
		goto c
	}
	c = b
d:
	d = c
e:
	m.G0 = a + 16
	return d
a:
	d = 0
	goto e
b:
	return 0
c:
	c = h
	goto d
}
func Fn14316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var c, a, b, d, f, g, e int32
	c = 0
	if c < l1 {
		goto a
	}
	a = c
b:
	if a < l2 {
		goto c
	}
	b = l2
d:
	if b == 0 {
		goto e
	}
	d = b
f:
	f = Fn14312(m, l0, 9300121)
	g = m.ExcPending
	if g != 0 {
		goto g
	}
	if f != 1 {
		goto h
	}
	e = d - 1
	if e != 0 {
		d = e
		goto f
	}
	return 1
a:
	a = l1
	goto b
c:
	b = a
	goto d
e:
	return 1
h:
	return 0
g:
	return 0
}
func Fn14319(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d, e int32
	_ = d
	if l0 == 0 {
		return l1
	}
	a = l0
	for {
		c = *(*int32)(unsafe.Add(b, uint32(a)+44))
		if c != 0 {
			a = c
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = l1
	if l1 != 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+48)) = a
	} else {
	}
	d = Fn14304(m, l0, 6, 0, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return l0
}
func Fn14326(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, d, c, e, f int32
	a = Fn15906(m, 56, 8984005, 39)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a != 0 {
		goto c
	}
b:
	Fn15908(m, a, 8984005, 43)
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
	c = Fn15919(m, l1, 8984005, 42)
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
func Fn14355(m *base.Module, l0 int32) int32 {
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
	f = Fn27952(m, b)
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
func Fn14381(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d int32
	var c int64
	a = Fn15906(m, 52, 8974875, 126)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if a != 0 {
		c = 0
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
		*(*int64)(unsafe.Add(b, uint32(a))) = c
		*(*int32)(unsafe.Add(b, uint32(a)+48)) = l0
		*(*int32)(unsafe.Add(b, uint32(a)+44)) = 8
	} else {
	}
	return a
}
func Fn14415(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, c, h, d int32
	b = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e <= b {
		goto a
	}
b:
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = base.B2i32(l1 != c)
	d = 1
c:
	return d
a:
	f = Fn14409(m, l0, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	if f == 0 {
		d = b
		goto c
	}
	goto b
d:
	return 0
}
func Fn14471(m *base.Module) int32 {
	a := m.M
	var b, i, e, c, d int32
	var f, g, h int64
	b = Fn15905(m, 76, 8976915, 231)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	if b != 0 {
		e = 0
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
		f = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
		*(*int64)(unsafe.Add(a, uint32(b))) = f
		c = b + 20
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
		g = 0
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(c))) = g
		d = b + 40
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
		h = 0
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(d))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+60)) = 0
	} else {
	}
	return b
}
func Fn14486(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, f, k, l, n, b, o, c, d, p, g, e, h int32
	if l2 < 0 {
		goto b
	}
	l = Fn14487(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < b {
		goto c
	}
	h = b
d:
	if h == 0 {
		goto e
	}
f:
	return l
b:
	Fn15026(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15027(m, 8977883, 86, 8479092)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 3, 119, f, f)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return 0
	}
a:
	return 0
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = b
	d = o + b<<2 - 4
g:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p != 0 {
		e = c
		goto h
	}
	g = 1
	if g < c {
		c = c - g
		d = d - 4
		goto g
	}
	e = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	h = e
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto f
}
func Fn14488(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, f, k, l, n, b, o, c, d, p, g, e, h int32
	if l2 < 0 {
		goto b
	}
	l = Fn14489(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < b {
		goto c
	}
	h = b
d:
	if h == 0 {
		goto e
	}
f:
	return l
b:
	Fn15026(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15027(m, 8977883, 155, 8479068)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 3, 119, f, f)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return 0
	}
a:
	return 0
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = b
	d = o + b<<2 - 4
g:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p != 0 {
		e = c
		goto h
	}
	g = 1
	if g < c {
		c = c - g
		d = d - 4
		goto g
	}
	e = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	h = e
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto f
}
func Fn14560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, f, g, d, e int32
	b = 0
	if l3 == b {
		e = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c == 0 {
		e = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn15908(m, f, 8985472, 171)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	e = 1
a:
	return e
b:
	return 0
}
func Fn14611(m *base.Module, l0 int32) int32 {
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
func Fn14613(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn15026(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn15027(m, 8976183, 477, 8536984)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 46, 124, b, b)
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
func Fn14614(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, b, f, g, h, i, j int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+20))
	Fn15665(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = l1
	return
b:
	Fn15026(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn15027(m, 8976183, 520, 8406042)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 46, 124, b, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
}
func Fn14694(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h int32
	d = *(*int32)(unsafe.Add(a, _consts[161]))
	b = m.T0[d].(func(*base.Module, int32) int32)(m, 25510188)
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
	Fn15026(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn15027(m, 8988776, 191, 8419218)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 14, 524302, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return b
}
func Fn14710(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = m.G0
	m.G0 = b - 32
	c = m.G0
	if c < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn14728(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15908(m, f, 8987104, 527)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15908(m, l0, 8987104, 528)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = m.G0
	m.G0 = i + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn14715(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15908(m, b, 8984672, 294)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn15665(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15908(m, f, 8984672, 296)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15908(m, l0, 8984672, 297)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto c
	}
a:
	return
}
func Fn14743(m *base.Module, l0 int32) {
	a := m.M
	var b, f, g, d, c, e, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b < f {
		g = *(*int32)(unsafe.Add(a, uint32(l0)))
		d = b
		c = g + b<<2
		for {
			*(*int32)(unsafe.Add(a, uint32(c))) = 0
			e = d + 1
			h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			if e < h {
				d = e
				c = c + 4
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn14783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, o, x, d, y, z, A, B, C, e, p, D, q, f, E, b int32
	var r, c, g, h, s, t, F, G, i, j, k, u, H, I, l, J int32
	var K, v, w int32
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn14384(m, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = Fn14386(m, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d == 0 {
		e = n
		goto b
	}
	z = Fn14757(m, d, l3, o, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		e = n
		goto b
	}
	B = Fn14756(m, l1, l2, d, o, l4)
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
func Fn14828(m *base.Module, l0 int32) int32 {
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
func Fn14854(m *base.Module, l0 int32) {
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
	Fn15908(m, l0, 8988868, 780)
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
func Fn14855(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if c == 0 {
		goto d
	}
	e = c
e:
	m.T0[e].(func(*base.Module, int32))(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
f:
	Fn15910(m, l0, 24, 8988868, 793)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto c
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if d == 0 {
		goto f
	}
	e = d
	goto e
a:
	return
}
func Fn14866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn15026(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn15027(m, 8988868, 589, 8775662)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 16, 786689, c, c)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return 0
	}
a:
	return 0
}
func Fn14867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn15026(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn15027(m, 8988868, 599, 8775681)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 16, 786689, c, c)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return 0
	}
a:
	return 0
}
func Fn14905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l4)))
	b = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if b != 0 {
		goto b
	}
	Fn15026(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15027(m, 8981098, 31, 8419805)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 16, 152, c, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
b:
	e = m.T0[b].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return e
	}
a:
	return 0
}
func Fn14906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l4)))
	b = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if b != 0 {
		goto b
	}
	Fn15026(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15027(m, 8985240, 47, 8404804)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 16, 152, c, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return -1
b:
	e = m.T0[b].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, 0, l0, l1, l2, l3, l4)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return e
	}
a:
	return 0
}
func Fn14912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if b == 0 {
		goto b
	}
	g = Fn14465(m, l1, l2, l3, b, l4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
b:
	Fn15026(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn15027(m, 8976894, 200, 8702856)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 16, 111, c, c)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return 0
	}
a:
	return 0
}
func Fn14913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if b == 0 {
		goto b
	}
	g = Fn14465(m, l1, l2, l2, b, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
b:
	Fn15026(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn15027(m, 8976894, 211, 8582809)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 16, 111, c, c)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return 0
	}
a:
	return 0
}
func Fn14925(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, b int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+40))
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
	h = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+68))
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+72))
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
	q = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = q
	b = 1
b:
	return b
a:
	return 0
}
func Fn14949(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn15908(m, d, 8985400, 79)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn15908(m, f, 8985400, 80)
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
func Fn14951(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, e, f, g, h, d int32
	if l0 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = c - b
	if c <= b {
		goto b
	}
	d = b
c:
	return d
a:
	return 1
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = Fn14297(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	Fn15908(m, l0, 8980410, 50)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		d = f
		goto c
	}
d:
	return 0
}
func Fn14994(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, d, k, l, n, e int32
	if l1 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	b = f
d:
	g = Fn15854(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn15862(m, g, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	n = l | 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+20)) = uint8(n)
	e = 0
f:
	return e
c:
	b = 0
	goto d
a:
	return 0
e:
	d = Fn14981(m, c, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d != 0 {
		e = d
		goto f
	}
	goto b
	goto b
}
func Fn15030(m *base.Module) int32 {
	a := m.M
	var d, b, h, e, i, f, g, j, c int32
	d = 0
	b = Fn15014(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if b == 0 {
		c = d
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(b)+576))
		i = *(*int32)(unsafe.Add(a, uint32(b)+580))
		if e == i {
			c = d
		} else {
			f = 1
			g = b + e<<2 - -64
			j = *(*int32)(unsafe.Add(a, uint32(g)))
			*(*int32)(unsafe.Add(a, uint32(g))) = j + f
			c = f
		}
	}
	return c
}
func Fn15050(m *base.Module, l0 int32) {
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
	Fn15908(m, d, 8979728, 454)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn16042(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15908(m, l0, 8979728, 457)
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
func Fn15066(m *base.Module, l0 int32) int32 {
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
	Fn15126(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	Fn15910(m, c, 8512, 8987848, 102)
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
func Fn15069(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, a, c, g, h, i, j, k, d, e int32
	f = m.G0
	a = f - 16
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	g = Fn15180(m, c)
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
	i = Fn15092(m, c, l1, a+12)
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
func Fn15083(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b&1024 == 0 {
		goto d
	}
e:
	Fn15078(m, l0, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn15911(m, l0, 24)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn15908(m, l0, 8976636, 116)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto c
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15712(m, c)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		goto e
	}
a:
	return
}
func Fn15091(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = Fn15092(m, l0, l1, l2)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if l0 != 0 {
		goto b
	}
c:
	return b
a:
	return 0
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d&1024 == 0 {
		goto d
	}
e:
	Fn15078(m, l0, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15911(m, l0, 24)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto c
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15712(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto e
}
func Fn15102(m *base.Module, l0 int32) int32 {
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
func Fn15104(m *base.Module, l0 int32) int32 {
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
func Fn15143(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn15174(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e <= 0 {
		goto e
	}
	k = Fn16356(m, d, l1, e, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return base.B2i32(0 < k)
b:
	g = Fn15141(m, l0, 6, 0, l1)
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
func Fn15168(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = Fn16136(m, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = j
e:
	l = Fn15154(m, c, c, e, l1)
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
	g = Fn15154(m, b, f, 0, l1)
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
func Fn15206(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g int32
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
	Fn16527(m, b, 9846)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15908(m, d, 8983933, 700)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn16016(m, l0+28)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn15908(m, l0, 8983933, 702)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9845
	goto e
a:
	return
}
func Fn15248(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, i, j, k, a5, ac, a6, l, f, ad, ae, af, n, ag, ah, o int32
	var p, ai, aj, q, r, ak, s, t, al, u, v, am, an, ao, ap, aq int32
	var ar, as, at, a7, w, au, av, x, aw, y, z, ax, A, B, ay, C int32
	var D, az, aA, E, aB, aC, g, e, F, G, H, a8, aD, a9, I, h int32
	var aE, aF, aG, J, aH, aI, K, L, aJ, aK, N, O, aL, P, Q, aM int32
	var R, S, aN, aO, aP, aQ, aR, aS, aT, aU, ba, T, aV, aW, U, aX int32
	var V, W, aY, X, Y, aZ, Z, aa, a0, a1, b, c, a2, a3, a4, ab int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if aB != 0 {
		goto f
	}
	aC = -1
g:
	g = aC
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto i
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = G - 1
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if a8&4 != 0 {
		goto j
	}
	if G == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(ba+H<<2)))
	aV = 0
	aW = 16
	U = int32(uint32(T) >> (uint(aW) % 32))
	if U != 0 {
		goto l
	}
	aX = aV
m:
	if U != 0 {
		goto n
	}
	V = T
o:
	W = int32(uint32(V) >> 8)
	if W != 0 {
		goto p
	}
	aY = 0
q:
	if W != 0 {
		goto r
	}
	X = V
s:
	Y = int32(uint32(X) >> 4)
	if Y != 0 {
		goto t
	}
	aZ = 0
u:
	if Y != 0 {
		goto v
	}
	Z = X
w:
	aa = int32(uint32(Z) >> 2)
	if aa != 0 {
		goto x
	}
	a0 = 0
y:
	if aa != 0 {
		goto z
	}
	a1 = Z
A:
	b = H<<5 | base.B2i32(T != aV) | aX | aY | aZ | a0 + base.B2i32(1 < uint32(a1))
b:
	if 15359 < b {
		c = 256
		goto a
	}
	if 7679 < b {
		c = 192
		goto a
	}
	if 3071 < b {
		c = 128
		goto a
	}
	if 2047 < b {
		c = 112
		goto a
	}
	if b < 1024 {
		goto B
	}
	c = 80
a:
	if g != -1 {
		goto C
	}
	a4 = c
D:
	ab = a4
c:
	return ab
e:
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = j - 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if a5&4 != 0 {
		goto E
	}
	if j == 0 {
		goto F
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(a7+k<<2)))
	au = 0
	av = 16
	x = int32(uint32(w) >> (uint(av) % 32))
	if x != 0 {
		goto G
	}
	aw = au
H:
	if x != 0 {
		goto I
	}
	y = w
J:
	z = int32(uint32(y) >> 8)
	if z != 0 {
		goto K
	}
	ax = 0
L:
	if z != 0 {
		goto M
	}
	A = y
N:
	B = int32(uint32(A) >> 4)
	if B != 0 {
		goto O
	}
	ay = 0
P:
	if B != 0 {
		goto Q
	}
	C = A
R:
	D = int32(uint32(C) >> 2)
	if D != 0 {
		goto S
	}
	az = 0
T:
	if D != 0 {
		goto U
	}
	aA = C
V:
	E = k<<5 | base.B2i32(w != au) | aw | ax | ay | az + base.B2i32(1 < uint32(aA))
d:
	g = E
	goto h
E:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < ac {
		goto W
	}
	as = i
X:
	if j != 0 {
		goto Y
	}
	at = 0
Z:
	E = at
	goto d
W:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	l = a6
	f = k
	ad = i
	ae = ac
	af = i
aa:
	if f != 0 {
		goto ab
	}
	n = -1
ac:
	ag = 0
	ah = 16
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	p = int32(uint32(o) >> (uint(ah) % 32))
	if p != 0 {
		goto ad
	}
	ai = ag
ae:
	aj = 0
	if p != 0 {
		goto af
	}
	q = o
ag:
	r = int32(uint32(q) >> 8)
	if r != 0 {
		goto ah
	}
	ak = aj
ai:
	if r != 0 {
		goto aj
	}
	s = q
ak:
	t = int32(uint32(s) >> 4)
	if t != 0 {
		goto al
	}
	al = 0
am:
	if t != 0 {
		goto an
	}
	u = s
ao:
	v = int32(uint32(u) >> 2)
	if v != 0 {
		goto ap
	}
	am = 0
aq:
	if v != 0 {
		goto ar
	}
	an = u
as:
	if f != 0 {
		goto at
	}
	ao = ai | base.B2i32(o != aj) | ak | al | am + base.B2i32(1 < uint32(an))
au:
	ap = (n^-1)&32 + ad + ao
	aq = 1
	ar = ae - aq
	if ar != 0 {
		l = l + 4
		f = f - aq
		ad = ap
		ae = ar
		af = n
		goto aa
	}
	as = ap
	goto X
ab:
	n = af
	goto ac
ad:
	ai = ah
	goto ae
af:
	q = p
	goto ag
ah:
	ak = 8
	goto ai
aj:
	s = r
	goto ak
al:
	al = 4
	goto am
an:
	u = t
	goto ao
ap:
	am = 2
	goto aq
ar:
	an = v
	goto as
at:
	ao = ag
	goto au
Y:
	at = as
	goto Z
F:
	E = 0
	goto d
G:
	aw = av
	goto H
I:
	y = x
	goto J
K:
	ax = 8
	goto L
M:
	A = z
	goto N
O:
	ay = 4
	goto P
Q:
	C = B
	goto R
S:
	az = 2
	goto T
U:
	aA = D
	goto V
f:
	aC = aB
	goto g
i:
	return -1
j:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < aD {
		goto av
	}
	aT = F
aw:
	if G != 0 {
		goto ax
	}
	aU = 0
ay:
	b = aU
	goto b
av:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	I = a9
	h = H
	aE = F
	aF = aD
	aG = F
az:
	if h != 0 {
		goto aA
	}
	J = -1
aB:
	aH = 0
	aI = 16
	K = *(*int32)(unsafe.Add(a, uint32(I)))
	L = int32(uint32(K) >> (uint(aI) % 32))
	if L != 0 {
		goto aC
	}
	aJ = aH
aD:
	aK = 0
	if L != 0 {
		goto aE
	}
	N = K
aF:
	O = int32(uint32(N) >> 8)
	if O != 0 {
		goto aG
	}
	aL = aK
aH:
	if O != 0 {
		goto aI
	}
	P = N
aJ:
	Q = int32(uint32(P) >> 4)
	if Q != 0 {
		goto aK
	}
	aM = 0
aL:
	if Q != 0 {
		goto aM
	}
	R = P
aN:
	S = int32(uint32(R) >> 2)
	if S != 0 {
		goto aO
	}
	aN = 0
aP:
	if S != 0 {
		goto aQ
	}
	aO = R
aR:
	if h != 0 {
		goto aS
	}
	aP = aJ | base.B2i32(K != aK) | aL | aM | aN + base.B2i32(1 < uint32(aO))
aT:
	aQ = (J^-1)&32 + aE + aP
	aR = 1
	aS = aF - aR
	if aS != 0 {
		I = I + 4
		h = h - aR
		aE = aQ
		aF = aS
		aG = J
		goto az
	}
	aT = aQ
	goto aw
aA:
	J = aG
	goto aB
aC:
	aJ = aI
	goto aD
aE:
	N = L
	goto aF
aG:
	aL = 8
	goto aH
aI:
	P = O
	goto aJ
aK:
	aM = 4
	goto aL
aM:
	R = Q
	goto aN
aO:
	aN = 2
	goto aP
aQ:
	aO = S
	goto aR
aS:
	aP = aH
	goto aT
ax:
	aU = aT
	goto ay
k:
	b = 0
	goto b
l:
	aX = aW
	goto m
n:
	V = U
	goto o
p:
	aY = 8
	goto q
r:
	X = W
	goto s
t:
	aZ = 4
	goto u
v:
	Z = Y
	goto w
x:
	a0 = 2
	goto y
z:
	a1 = aa
	goto A
B:
	ab = 0
	goto c
C:
	if g < 160 {
		goto aU
	}
	a2 = int32(uint32(g) >> 1)
	if uint32(a2) < uint32(c) {
		goto aV
	}
	a3 = c
aW:
	a4 = a3
	goto D
aU:
	ab = 0
	goto c
aV:
	a3 = a2
	goto aW
}
func Fn15301(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, d, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c == 0 {
		goto b
	}
	h = Fn15231(m, b, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return h
b:
	Fn15026(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn15027(m, 8983707, 433, 8724445)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 5, 125, d, d)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return 0
	}
a:
	return 0
}
func Fn15307(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, g, b, h, e, i, j, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == 0 {
		goto b
	}
	d = Fn15280(m, c, 135)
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
	e = Fn15670(m, l0, h, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e != 0 {
		f = e
		goto e
	}
	Fn15243(m, b)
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
func Fn15312(m *base.Module, l0 int32) int32 {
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
	d = Fn14806(m, a+8, 0)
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
func Fn15333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, c, f, g, d int32
	switch l0 {
	case 0:
		goto b
	default:
		d = 1
	case 2:
		goto c
	}
d:
	return d
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn15322(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	d = 2
	goto d
b:
	b = Fn15321(m, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	if b != 0 {
		goto e
	}
	c = 0
f:
	return c
a:
	return 0
e:
	c = 2
	goto f
}
func Fn15361(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, h, b, f, i, j, g int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d == c {
		goto b
	}
	e = Fn15335(m, d, 135)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	b = e
d:
	f = Fn15670(m, l0, 116, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if f != 0 {
		g = f
		goto e
	}
	Fn15322(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	g = 0
e:
	return g
b:
	b = c
	goto d
a:
	return 0
}
func Fn15390(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, f, e, g, h, c, i, j, k int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn15662(m, l0, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
c:
	b = Fn14825(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		c = 0
		goto b
	}
	e = Fn15670(m, l0, 408, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto b
	}
	Fn14824(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
b:
	return c
a:
	return 0
}
func Fn15466(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, g, b, h, e, i, j, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == 0 {
		goto b
	}
	d = Fn15444(m, c, 135)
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
	e = Fn15670(m, l0, h, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e != 0 {
		f = e
		goto e
	}
	Fn15439(m, b)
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
func Fn15481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn15491(m *base.Module, l0 int32) {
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
	Fn15908(m, d, 8986797, 170)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn16042(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15908(m, l0, 8986797, 173)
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
func Fn15500(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, i, c, j int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if b == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = m.T0[b].(func(*base.Module, int32, int32) int32)(m, g, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	c = h
d:
	j = m.G0
	m.G0 = j + 32
	return c
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = 1
	goto d
c:
	return 0
}
func Fn15503(m *base.Module, l0 int32) {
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
	Fn15908(m, d, 8984027, 40)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn16042(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15908(m, l0, 8984027, 43)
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
func Fn15508(m *base.Module, l0 int32) {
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
	Fn15908(m, d, 8981750, 443)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn16042(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15908(m, l0, 8981750, 446)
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
func Fn15528(m *base.Module, l0 int32) {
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
	Fn15908(m, d, 8983876, 312)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn16042(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15908(m, l0, 8983876, 315)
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
func Fn15560(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, i, c, j int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if b == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = m.T0[b].(func(*base.Module, int32, int32) int32)(m, g, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	c = h
d:
	j = m.G0
	m.G0 = j + 32
	return c
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = 1
	goto d
c:
	return 0
}
func Fn15565(m *base.Module, l0 int32) {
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
	Fn15908(m, d, 8984075, 39)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn16042(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15908(m, l0, 8984075, 42)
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
func Fn15586(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 6 {
		goto b
	}
	if b == 912 {
		goto b
	}
	Fn15026(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn15027(m, 8974776, 43, 8459374)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 6, 127, c, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	g = Fn15671(m, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
}
func Fn15594(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, d, f, g, h, b int32
	c = Fn15590(m, l0, l1, l2)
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
func Fn15664(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, g, h, d, e, i, j, c int32
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		c = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if e == 0 {
		c = b
		goto a
	}
	i = m.T0[e].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	c = i
a:
	return c
b:
	g = Fn15521(m, l0, 4)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return base.B2i32(g == 0)
	}
c:
	return 0
}
func Fn15674(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 28 {
		goto b
	}
	if b == 920 {
		goto b
	}
	Fn15026(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn15027(m, 8988551, 947, 8459353)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 6, 128, c, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	g = Fn15671(m, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
}
func Fn15733(m *base.Module, l0 int32) {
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
	Fn15908(m, d, 8986183, 464)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn16042(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15908(m, l0, 8986183, 467)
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
func Fn15746(m *base.Module, l0 int32) {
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
	Fn15908(m, d, 8983849, 169)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn16042(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15908(m, l0, 8983849, 172)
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
func Fn15751(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, c int32
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	if l1 == 0 {
		c = b
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn15758(m, l0, d, e, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h
	c = 1
a:
	return c
b:
	return 0
}
func Fn15756(m *base.Module, l0 int32) {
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
func Fn15767(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, b, c, F, G, w, k, ak, d, H, I, J, al, am, x, y int32
	var K, L, N, O, P, l, n, e, f, Q, R, z, o, an, g, S int32
	var T, U, ao, ap, A, B, V, W, X, Y, Z, p, q, h, i, aa int32
	var ab, C, r, aq, j, ac, ad, ae, ar, as, D, E, af, ag, ah, ai int32
	var aj, s, t, u int32
	v = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c != 0 {
		goto k
	}
	F = v
l:
	if F == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w != 0 {
		goto n
	}
	k = 1
o:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w != ak {
		l = k
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if H < d {
		l = k
		goto a
	}
	if w != 0 {
		goto p
	}
	I = -1
q:
	if d < H {
		goto h
	}
	if d <= 0 {
		goto r
	}
	J = d<<2 - 4
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	x = J + al
	y = am + J
	K = d + 1
s:
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(N) < uint32(L) {
		l = k
		goto a
	}
	if uint32(L) < uint32(N) {
		goto h
	}
	O = 4
	P = K - 1
	if 2 <= P {
		x = x - O
		y = y - O
		K = P
		goto s
	}
	n = 0
d:
	if n != 0 {
		u = v
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != 0 {
		goto t
	}
	Q = 0
u:
	if Q == 0 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if z != 0 {
		goto w
	}
	o = 1
x:
	an = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if z != an {
		p = o
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if S < g {
		p = o
		goto b
	}
	if z != 0 {
		goto y
	}
	T = -1
z:
	if g < S {
		goto i
	}
	if g <= 0 {
		goto A
	}
	U = g<<2 - 4
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	A = U + ao
	B = ap + U
	V = g + 1
B:
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(X) < uint32(W) {
		p = o
		goto b
	}
	if uint32(W) < uint32(X) {
		goto i
	}
	Y = 4
	Z = V - 1
	if 2 <= Z {
		A = A - Y
		B = B - Y
		V = Z
		goto B
	}
	q = 0
f:
	if q != 0 {
		u = v
		goto e
	}
	if l2 != 0 {
		u = 1
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i != 0 {
		goto C
	}
	aa = 0
D:
	if aa == 0 {
		goto E
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if C != 0 {
		goto F
	}
	r = 1
G:
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if C != aq {
		s = r
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ac < j {
		s = r
		goto c
	}
	if C != 0 {
		goto H
	}
	ad = -1
I:
	if j < ac {
		goto j
	}
	if j <= 0 {
		goto J
	}
	ae = j<<2 - 4
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	D = ae + ar
	E = as + ae
	af = j + 1
K:
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(ah) < uint32(ag) {
		s = r
		goto c
	}
	if uint32(ag) < uint32(ah) {
		goto j
	}
	ai = 4
	aj = af - 1
	if 2 <= aj {
		D = D - ai
		E = E - ai
		af = aj
		goto K
	}
	t = 0
g:
	u = base.B2i32(t == 0)
e:
	return u
k:
	F = b
	goto l
m:
	if b != 0 {
		goto L
	}
	G = base.B2i32(c != 0)
M:
	n = G
	goto d
L:
	G = -1
	goto M
n:
	k = -1
	goto o
a:
	n = l
	goto d
p:
	I = 1
	goto q
h:
	l = I
	goto a
r:
	n = 0
	goto d
t:
	Q = e
	goto u
v:
	if e != 0 {
		goto N
	}
	R = base.B2i32(f != 0)
O:
	q = R
	goto f
N:
	R = -1
	goto O
w:
	o = -1
	goto x
b:
	q = p
	goto f
y:
	T = 1
	goto z
i:
	p = T
	goto b
A:
	q = 0
	goto f
C:
	aa = h
	goto D
E:
	if h != 0 {
		goto P
	}
	ab = base.B2i32(i != 0)
Q:
	t = ab
	goto g
P:
	ab = -1
	goto Q
F:
	r = -1
	goto G
c:
	t = s
	goto g
H:
	ad = 1
	goto I
j:
	s = ad
	goto c
J:
	t = 0
	goto g
}
func Fn15792(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, c, f, g int32
	b = (l0 - 1) & 65535
	if !(3 <= uint32(b)) {
		g = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[162])))
		return g
	}
	Fn15026(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn15027(m, 8982889, 210, 8894053)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 57, 232, c, c)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return 0
	}
a:
	return 0
}
func Fn15814(m *base.Module, l0 int32) int32 {
	var a int64
	var c, d, b, e, f, g int32
	a = base.I64_extend_i32_u(l0) << 10
	if int64(uint64(a)>>32) != 0 {
		goto b
	}
	f = Fn15905(m, base.I32_wrap_i64(a), 8745561, 44)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
b:
	Fn15026(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8745561, 44, 0)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 15, 127, b, b)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
}
func Fn15826(m *base.Module) int32 {
	a := m.M
	var c, f, g, h, i, j, k, d, e, b int32
	c = 0
	f = Fn16111(m, 25698644, 10089)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		b = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[163]))
	if h == 0 {
		b = c
		goto b
	}
	i = Fn16111(m, 25698652, 10090)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[164]))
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
	d = 25698476
	goto d
e:
	e = d
	goto f
}
func Fn15834(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, e, g, c, h, f, i, j int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if a == 0 {
		return 0
	}
	d = 58
	e = Fn28014(m, a, d)
	b = m.M
	g = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if g == d {
		c = e
	} else {
		c = 0
	}
	if c == 0 {
		h = Fn28022(m, a)
		b = m.M
		f = h
	} else {
		f = c - a
	}
	i = Fn15920(m, a, f, 8981439, 197)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	return i
}
func Fn15881(m *base.Module) {
	a := m.M
	var C, o, f, p, b, D, q, r, d, s, t, g, h, i, E, u int32
	var F, v, j, w, c, G, x, y, e, z, A, k, l, n, H, B int32
	var I int32
	_, _ = F, I
	C = int32(*(*uint8)(unsafe.Add(a, _consts[165])))
	if C != 0 {
		goto c
	}
d:
	v = 25698944
	j = 8970559
	w = 512
	c = 0
e:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[165]))))
	if G == 0 {
		goto f
	}
	x = c + 1
	if w != x {
		c = x
		goto e
	}
	B = j
g:
	I = Fn28022(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[166])) = 25698944
	return
c:
	o = 25698944
	f = 9300121
	p = 512
	b = 0
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))))
	if D == 0 {
		goto i
	}
	q = b + 1
	if p != q {
		b = q
		goto h
	}
	u = f
j:
	F = Fn28022(m, u)
	a = m.M
	goto d
i:
	if b == 511 {
		goto k
	}
	r = o + b
	d = 0
l:
	s = d + r
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[167]))))
	if t == 0 {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(t)
	g = d + 1
	if b^-1+p != g {
		d = g
		goto l
	}
	h = d + 9300122
	i = g + r
a:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(E)
	u = h
	goto j
k:
	h = f
	i = o + b
	goto a
m:
	h = f + d
	i = s
	goto a
f:
	if c == 511 {
		goto n
	}
	y = v + c
	e = 0
o:
	z = e + y
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[168]))))
	if A == 0 {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(A)
	k = e + 1
	if c^-1+w != k {
		e = k
		goto o
	}
	l = e + 8970560
	n = k + y
b:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(H)
	B = l
	goto g
n:
	l = j
	n = v + c
	goto b
p:
	l = j + e
	n = z
	goto b
}
func Fn15908(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[169]))
	if b != 10132 {
		goto b
	}
	Fn28045(m, l0)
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
func Fn15917(m *base.Module, l0 int32) {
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
	Fn28045(m, e)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn28045(m, f)
	a = m.M
	Fn28045(m, b)
	a = m.M
	g = Fn12030(m, d)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn28045(m, h)
	a = m.M
	switch g + 1 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
a:
	*(*int32)(unsafe.Add(a, _consts[146])) = 28
c:
	return
b:
	return
}
func Fn15921(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.M
	var c, a, f, d, e, b int32
	if l1 == 0 {
		b = l0
		goto a
	}
	c = l1
	a = l0
b:
	f = int32(*(*uint8)(unsafe.Add(g, uint32(a))))
	if f == 0 {
		b = a
		goto a
	}
	d = 1
	e = c - d
	if e != 0 {
		c = e
		a = a + d
		goto b
	}
	b = l0 + l1
a:
	return b - l0
}
func Fn15931(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn15944(m *base.Module, l0 int32) int32 {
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
	c = Fn15906(m, 20, 8977998, 110)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	return base.B2i32(c != 0)
}
func Fn15945(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = -4294967296
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	d = c | 1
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
func Fn15947(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, i, c int32
	b = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == b {
		c = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		c = b
		goto a
	}
	f = Fn15937(m, l0, d, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == 0 {
		c = b
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15908(m, h, 8977998, 360)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	c = 1
a:
	return c
b:
	return 0
}
func Fn15956(m *base.Module) int32 {
	a := m.M
	var b, d, c, e, f int32
	b = Fn15906(m, 12, 8987332, 93)
	a = m.M
	d = m.ExcPending
	if d != 0 {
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
	c = Fn16511(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c != 0 {
		goto f
	}
	Fn15908(m, b, 8987332, 98)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10134
	goto e
f:
	return b
}
func Fn15972(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, g, e, f int32
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto a
	}
	a = l0
	d = c
b:
	g = Fn28015(m, l1, d)
	b = m.M
	if g == 0 {
		goto c
	}
	e = a + 20
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f != 0 {
		a = e
		d = f
		goto b
	}
a:
	return 0
c:
	return a
}
func Fn15994(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn28022(m, l1)
	a = m.M
	h = Fn15995(m, l0, l1, g, 4)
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
	Fn15026(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn15027(m, 8978721, 1443, 8755710)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 15, 786690, c, c)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return 0
	}
a:
	return 0
}
func Fn15996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h int32
	if l1 != 0 {
		goto b
	}
	b = 0
c:
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	g = Fn15995(m, l0, l1, l2, 5)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
b:
	b = l0
	goto c
d:
	Fn15026(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn15027(m, 8978721, 1454, 8755176)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 15, 786690, c, c)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return 0
	}
a:
	return 0
}
func Fn16066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var a, c, d, e, f int32
	if l1 < 0 {
		goto b
	}
	a = int32(uint32(l1) >> 23)
c:
	if a != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	Fn15029(m, e, l1, l2, l3)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return
b:
	a = 2
	goto c
d:
	if l1 < 0 {
		goto e
	}
	c = 8388607
f:
	Fn15029(m, a, c&l1, l2, l3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	return
e:
	c = 2147483647
	goto f
a:
	return
}
func Fn16086(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, d, b, h, i, j, k, c int32
	if l1 != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = 1
	b = g + d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if h&d == 0 {
		c = b
		goto a
	}
	i = Fn16031(m, l0, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i != 0 {
		c = b
		goto a
	}
	Fn16042(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = 0
a:
	return c
c:
	e = Fn16052(m, l0, 1, 0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return e
	}
b:
	return 0
}
func Fn16087(m *base.Module, l0 int32, l1 int32) int32 {
	var b, c, d, e, f, g, h, a int32
	if l1 != 0 {
		goto c
	}
	Fn16042(m, l0)
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	a = 1
a:
	return a
c:
	b = 0
	if l0 == b {
		a = b
		goto a
	}
	c = 1
	d = Fn16040(m, l0, c, c)
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d < 0 {
		a = b
		goto a
	}
	if d != 0 {
		a = 1
		goto a
	}
	f = Fn16041(m, l0)
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn16104(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	if c != 0 {
		goto b
	}
c:
	return
b:
	b = c
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	m.T0[f].(func(*base.Module, int32))(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15908(m, b, 8986414, 70)
	a = m.M
	h = m.ExcPending
	if h != 0 {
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
func Fn16124(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d, e int32
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	d = *(*int32)(unsafe.Add(b, _consts[170]))
	Fn15807(m, d, 10216, 10217, a+4)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn16301(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, f, c, d, e, g, h, b int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = Fn28015(m, i, j)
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
func Fn16312(m *base.Module, l0 int64, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn15807(m, d, 10326, 10327, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = c
	return
}
func Fn16340(m *base.Module, l0 int32) {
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
	Fn15908(m, d, 8987268, 73)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn16042(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15908(m, l0, 8987268, 76)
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
func Fn16402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, i, j, k, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = Fn16144(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 912 {
		goto b
	}
	j = Fn16384(m, l0, 0, l3, l5)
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
	Fn15026(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15027(m, 8983749, 639, 8404580)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 4, 155, b, b)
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
func Fn16410(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, g, b, h, e, i, j, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == 0 {
		goto b
	}
	d = Fn16427(m, c, 135)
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
	e = Fn15670(m, l0, h, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e != 0 {
		f = e
		goto e
	}
	Fn16445(m, b)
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
func Fn16428(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, a, f, c, d, g, h int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	a = Fn14139(m, 23546596, e)
	b = m.M
	f = m.ExcPending
	if f != 0 {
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
	c = *(*int32)(unsafe.Add(b, uint32(a)+4))
	if c == 0 {
		goto d
	}
	d = Fn14248(m, c)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = d
	if d != 0 {
		goto e
	}
	Fn16413(m, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto c
d:
	return a
e:
	return a
}
func Fn16433(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn14406(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn14406(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn14406(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn14406(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn16110(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15908(m, l0, 8987127, 88)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
a:
	return
}
func Fn16447(m *base.Module, l0 int32) int32 {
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
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[171]))))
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
func Fn16453(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn16488(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	var d, e, f, g int64
	if l0 == 0 {
		return 1
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = *(*int32)(unsafe.Add(a, _consts[172]))
	d = *(*int64)(unsafe.Add(a, uint32(l0)))
	e = *(*int64)(unsafe.Add(a, _consts[173]))
	f = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	g = *(*int64)(unsafe.Add(a, _consts[174]))
	return base.B2i32(base.I64_extend_i32_u(b^c)|(d^e|(f^g)) == 0)
}
func Fn16516(m *base.Module, l0 int32, l1 int32) int32 {
	var b, c, a, d, e, f int32
	if l0 == 0 {
		goto b
	}
	if l1 < 0 {
		goto c
	}
	e = Fn16513(m, l0, l1, 1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return e
b:
	Fn15026(m)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn15027(m, 8983286, 235, 8775963)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = 0
	Fn15028(m, 15, 786690, a, a)
	d = m.ExcPending
	if d == 0 {
		return 0
	}
a:
	return 0
c:
	return 1
}
func Fn16531(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e, f int32
	if l0 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 2 <= c {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
a:
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn27998(m, e, c, 4, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto c
	}
	return
}
func Fn16546(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f int32
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = c - d
	if d < c {
		goto c
	}
	Fn16042(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	Fn15908(m, l0, 8984049, 39)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
c:
	return
b:
	return
}
func Fn16553(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f int32
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = c - d
	if d < c {
		goto c
	}
	Fn16042(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	Fn15908(m, l0, 8984049, 39)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
c:
	return
b:
	return
}
func Fn16605(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, b, f, g, h int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	if l1 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if b == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.T0[b].(func(*base.Module, int32, int32))(m, f, l1)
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
func Fn16635(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e, f, g, h int32
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	Fn16856(m, 9137554, d, a+12)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	Fn16860(m, 8686681, f, a+12)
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
func Fn16658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, c int32
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 9357320
	*(*int32)(unsafe.Add(b, uint32(a))) = l3
	e = Fn14335(m, l2, 8558373, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e <= 0 {
		goto b
	}
	g = Fn14586(m, l2, l1)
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
func Fn16659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, c int32
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 9357320
	*(*int32)(unsafe.Add(b, uint32(a))) = l3
	e = Fn14335(m, l2, 8558373, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e <= 0 {
		goto b
	}
	g = Fn14110(m, l2, l1)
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
func Fn16683(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, j, s, t, k, u, c, d, e, f, g, h, l, n, o, i int32
	var p, b, q int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(j)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if c < d {
		goto b
	}
	e = d
c:
	f = 0
	if e == f {
		b = f
		goto a
	}
	g = s
	h = u
	l = e
d:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if n == o {
		goto e
	}
	b = n - o
a:
	if b != 0 {
		goto f
	}
	q = c - d
g:
	return q
b:
	e = c
	goto c
e:
	i = 1
	p = l - i
	if p != 0 {
		g = g + i
		h = h + i
		l = p
		goto d
	}
	b = f
	goto a
f:
	q = b
	goto g
}
func Fn16706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, c int32
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 9357320
	*(*int32)(unsafe.Add(b, uint32(a))) = l3
	e = Fn14335(m, l2, 8558373, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e <= 0 {
		goto b
	}
	g = Fn16701(m, l2, l1)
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
func Fn16732(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e, f, g, h int32
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	Fn16856(m, 8393069, d, a+12)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	Fn16860(m, 8686681, f, a+12)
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
func Fn16760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	_ = f
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn16761(m, b, l2, l3, 8899285)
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
	f = Fn14312(m, l2, 9356698)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn16761(m, h, l2, l3, 8934687)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return 1
	}
a:
	return 0
}
func Fn16776(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e, f, g, h int32
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	Fn16860(m, 8412600, d, a+12)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	Fn16860(m, 8759526, f, a+12)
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
func Fn16855(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15908(m, b, 8982278, 108)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15908(m, d, 8982278, 109)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15908(m, f, 8982278, 110)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15908(m, l0, 8982278, 111)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto c
	}
a:
	return
}
func Fn16923(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g int32
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch b - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
a:
	Fn15908(m, l0, 8976329, 686)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn17040(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	goto a
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn17095(m, c)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		goto a
	}
b:
	return
}
func Fn16962(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l0 != 0 {
		goto c
	}
d:
	return
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn14113(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if d&4 == 0 {
		goto e
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn16527(m, g, 10515)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15908(m, l0, 8989107, 27)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto d
	}
a:
	return
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn16527(m, e, 10721)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16978(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	if l0 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if f != 0 {
		goto c
	}
	i = Fn16974(m, l0)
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
	Fn15027(m, 8974116, 310, 8449376)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 11, 786690, b, b)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return -1
	}
a:
	return 0
c:
	g = Fn16973(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
}
func Fn16984(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn17014(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, j, b, p, q, c, d, e, k, l, n, f, o, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(i) < uint32(b) {
		goto b
	}
	if uint32(b) < uint32(i) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	c = 0
	if b == c {
		g = c
		goto a
	}
	d = p
	e = q
	k = b
d:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if l == n {
		goto e
	}
	g = l - n
a:
	return g
b:
	return -1
c:
	return 1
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
func Fn17015(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if l1 != 0 {
		goto a
	}
	b = 0
b:
	if c != b {
		goto c
	}
d:
	if l1 != 0 {
		goto e
	}
f:
	return
a:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	b = d
	goto b
c:
	Fn15908(m, c, 8981416, 835)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = b
		goto d
	}
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = 0
	goto f
}
func Fn17025(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, j, k, e, f, g, h, l, c, n, o, p, q, r, i int32
	b = l0 + 72
	d = l0 + 20
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	e = Fn16152(m, j, k)
	a = m.M
	if e != 0 {
		c = e
		goto a
	}
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g|h == f {
		c = f
		goto a
	}
	l = Fn14137(m, g, h)
	a = m.M
	c = l
a:
	if c != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	q = Fn14651(m, 23567464, b, l0+80, l0, n, l1, o, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	i = q
d:
	return i
b:
	i = 0
	goto d
c:
	return 0
}
func Fn17056(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == c {
		goto b
	}
	b = Fn14235(m, 23566888, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn14193(m, e, 23566888)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return 1
b:
	return base.B2i32(l1 != 0)
a:
	return 0
c:
	return 0
}
func Fn17073(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, d, g, h, c, i, e int32
	b = Fn17072(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + 1
	if base.B2i32(0 < d) == 0 {
		goto c
	}
	e = b
d:
	return e
a:
	return 0
b:
	return 0
c:
	Fn15026(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15027(m, 8974342, 466, 8486222)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 11, 786691, c, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = c
	goto d
}
func Fn17078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn17126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, c, i int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = *(*int32)(unsafe.Add(a, _consts[175]))
	if b != 0 {
		goto b
	}
	c = 0
c:
	i = m.G0
	m.G0 = i + 32
	return c
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = m.T0[b].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, l1, l2, l3)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		c = g
		goto c
	}
	return 0
}
func Fn17127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, c, i int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = *(*int32)(unsafe.Add(a, _consts[176]))
	if b != 0 {
		goto b
	}
	c = 0
c:
	i = m.G0
	m.G0 = i + 32
	return c
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = m.T0[b].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, l1, l2, l3)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		c = g
		goto c
	}
	return 0
}
func Fn17128(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, c, i int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = *(*int32)(unsafe.Add(a, _consts[177]))
	if b == 0 {
		goto b
	}
	g = m.T0[b].(func(*base.Module, int32, int32) int32)(m, f, l1)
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
func Fn17129(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, c, i int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = *(*int32)(unsafe.Add(a, _consts[178]))
	if b == 0 {
		goto b
	}
	g = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, f, l1, l2)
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
func Fn17130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, c, i int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = *(*int32)(unsafe.Add(a, _consts[179]))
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
func Fn17132(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h int32
	_ = f
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = *(*int32)(unsafe.Add(a, _consts[180]))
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
	f = m.T0[b].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto c
	}
	return 0
}
func Fn17172(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, b, g, h, i, j, d, k int32
	c = 0
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < c {
		goto b
	}
	b = Fn15905(m, 384, 8978980, 43)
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
func Fn17229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b int64
	var c, d int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l4
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	c = 56
	d = (l2-1)&7 | (l1<<2+c)&c
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(d)
	return
}
func Fn17232(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = 10919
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
	Q = 23603104
j:
	c = t + b
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = 1020
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>22)&R)+uint32(_consts[181]))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>14)&R)+uint32(_consts[182]))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&R)+uint32(_consts[183]))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(i&255<<2)+uint32(_consts[184]))))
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
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(j&255<<2)+uint32(_consts[181]))))
	aQ = *(*int32)(unsafe.Add(a, uint32(c+208)))
	V = 1020
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>22)&V)+uint32(_consts[182]))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>14)&V)+uint32(_consts[183]))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&V)+uint32(_consts[184]))))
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
	C = 23603104
k:
	f = b + B
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	l = *(*int32)(unsafe.Add(a, uint32(f+172)))
	D = 1020
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>14)&D)+uint32(_consts[182]))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>6)&D)+uint32(_consts[183]))))
	Z = 16
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l&255<<2)+uint32(_consts[184]))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>22)&D)+uint32(_consts[181]))))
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
	H = 23603104
l:
	g = r + b
	aE = *(*int32)(unsafe.Add(a, uint32(H)))
	I = 1020
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>22)&I)+uint32(_consts[181]))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>14)&I)+uint32(_consts[182]))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>6)&I)+uint32(_consts[183]))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(h&255<<2)+uint32(_consts[184]))))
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
func Fn17250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, t, l, n, e, o, u, v, w, x, y, z, A, V, B int32
	var f, au, k, C, av, aw, W, ax, ay, D, az, X, aA, Y, Z, E int32
	var aa, ab, p, F, ac, q, h, ad, ae, af, ag, G, g, aB, H, aC int32
	var aD, aE, aF, I, J, K, L, aG, ah, ai, N, aj, ak, r, O, al int32
	var s, i, am, an, ao, ap, P, c, aH, Q, aI, aJ, aK, aL, R, S int32
	var T, j, aM, aN, U, aO, aP, aQ, aq, aR, ar, aS, as, at, aT, aU int32
	var aV int32
	d = l2 << 3
	b = l0 + 648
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
	Fn17246(m, l0+208, b, 10919)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+640)) = 0
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	aV = aU | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(aV)
	return 1
a:
	goto e
b:
	if d == 128 {
		goto g
	}
	if d == 192 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 14
c:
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
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aa = 16
	ab = -16711936
	p = 8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = int32(uint32((E^base.I32_rotr(E, aa))&ab)>>(uint(p)%32)) ^ base.I32_rotr(E, p)
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ac = int32(uint32((F^base.I32_rotr(F, aa))&ab)>>(uint(p)%32)) ^ base.I32_rotr(F, p)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac
	if d == 192 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aj = 16
	ak = -16711936
	r = 8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = int32(uint32((N^base.I32_rotr(N, aj))&ak)>>(uint(r)%32)) ^ base.I32_rotr(N, r)
	O = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	al = int32(uint32((O^base.I32_rotr(O, aj))&ak)>>(uint(r)%32)) ^ base.I32_rotr(O, r)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	if d != 256 {
		goto a
	}
	s = -192
	i = al
	am = z
	an = o
	ao = v
	ap = x
	P = 23603104
k:
	c = s + b
	aH = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = 1020
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>22)&Q)+uint32(_consts[181]))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>14)&Q)+uint32(_consts[182]))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&Q)+uint32(_consts[183]))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(i&255<<2)+uint32(_consts[184]))))
	R = aH ^ (aI ^ (aJ<<24 ^ an ^ aK<<16 ^ aL<<8))
	*(*int32)(unsafe.Add(a, uint32(c+224))) = R
	S = R ^ ao
	*(*int32)(unsafe.Add(a, uint32(c+228))) = S
	T = S ^ ap
	*(*int32)(unsafe.Add(a, uint32(c+232))) = T
	j = am ^ T
	*(*int32)(unsafe.Add(a, uint32(c+236))) = j
	if s == 0 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(j&255<<2)+uint32(_consts[181]))))
	aN = *(*int32)(unsafe.Add(a, uint32(c+208)))
	U = 1020
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>22)&U)+uint32(_consts[182]))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>14)&U)+uint32(_consts[183]))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&U)+uint32(_consts[184]))))
	aq = aM ^ (aN ^ aO<<24 ^ aP<<16 ^ aQ<<8)
	*(*int32)(unsafe.Add(a, uint32(c+240))) = aq
	aR = *(*int32)(unsafe.Add(a, uint32(c+212)))
	ar = aR ^ aq
	*(*int32)(unsafe.Add(a, uint32(c+244))) = ar
	aS = *(*int32)(unsafe.Add(a, uint32(c+216)))
	as = aS ^ ar
	*(*int32)(unsafe.Add(a, uint32(c+248))) = as
	at = i ^ as
	*(*int32)(unsafe.Add(a, uint32(c+252))) = at
	s = s + 32
	i = at
	am = j
	an = R
	ao = S
	ap = T
	P = P + 4
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 10
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 12
	goto c
d:
	goto a
i:
	A = -160
	V = o
	B = 23603104
l:
	f = b + A
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	k = *(*int32)(unsafe.Add(a, uint32(f+172)))
	C = 1020
	av = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>14)&C)+uint32(_consts[182]))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&C)+uint32(_consts[183]))))
	W = 16
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(k&255<<2)+uint32(_consts[184]))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>22)&C)+uint32(_consts[181]))))
	D = au ^ (av<<24 ^ V ^ aw<<(uint(W)%32) ^ ax<<8 ^ ay)
	*(*int32)(unsafe.Add(a, uint32(f+176))) = D
	az = *(*int32)(unsafe.Add(a, uint32(f+164)))
	X = az ^ D
	*(*int32)(unsafe.Add(a, uint32(f+180))) = X
	aA = *(*int32)(unsafe.Add(a, uint32(f+168)))
	Y = aA ^ X
	*(*int32)(unsafe.Add(a, uint32(f+184))) = Y
	*(*int32)(unsafe.Add(a, uint32(f+188))) = k ^ Y
	Z = A + W
	if Z != 0 {
		A = Z
		V = D
		B = B + 4
		goto l
	}
	goto d
j:
	q = -168
	h = ac
	ad = z
	ae = o
	af = v
	ag = x
	G = 23603104
m:
	g = q + b
	aB = *(*int32)(unsafe.Add(a, uint32(G)))
	H = 1020
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>22)&H)+uint32(_consts[181]))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>14)&H)+uint32(_consts[182]))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>6)&H)+uint32(_consts[183]))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(h&255<<2)+uint32(_consts[184]))))
	I = aB ^ (aC ^ (aD<<24 ^ ae ^ aE<<16 ^ aF<<8))
	*(*int32)(unsafe.Add(a, uint32(g+192))) = I
	J = I ^ af
	*(*int32)(unsafe.Add(a, uint32(g+196))) = J
	K = J ^ ag
	*(*int32)(unsafe.Add(a, uint32(g+200))) = K
	L = ad ^ K
	*(*int32)(unsafe.Add(a, uint32(g+204))) = L
	if q == 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g+184)))
	ah = aG ^ L
	*(*int32)(unsafe.Add(a, uint32(g+208))) = ah
	ai = h ^ ah
	*(*int32)(unsafe.Add(a, uint32(g+212))) = ai
	q = q + 24
	h = ai
	ad = L
	ae = I
	af = J
	ag = K
	G = G + 4
	goto m
f:
	return 0
}
func Fn17252(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, c, d int32
	a = Fn15906(m, 416, 8976255, 35)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+24)) = 16
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = 23608592
		if l0 == 0 {
			c = 0
		} else {
			f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
			c = f
		}
		*(*int32)(unsafe.Add(b, uint32(a)+16)) = l0
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn17265(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, c, d int32
	a = Fn15906(m, 416, 8976255, 35)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+24)) = 24
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = 23608592
		if l0 == 0 {
			c = 0
		} else {
			f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
			c = f
		}
		*(*int32)(unsafe.Add(b, uint32(a)+16)) = l0
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn17267(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, c, d int32
	a = Fn15906(m, 416, 8976255, 35)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+24)) = 32
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = 23608592
		if l0 == 0 {
			c = 0
		} else {
			f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
			c = f
		}
		*(*int32)(unsafe.Add(b, uint32(a)+16)) = l0
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn17287(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, c, f, g, d int32
	a = Fn15906(m, 848, 8989056, 311)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+112)) = 23609264
		*(*int32)(unsafe.Add(b, uint32(a)+56)) = 65539
		*(*int32)(unsafe.Add(b, uint32(a)+64)) = 12
		c = 32
		*(*int32)(unsafe.Add(b, uint32(a)+60)) = c
		*(*int32)(unsafe.Add(b, uint32(a)+68)) = 16
		f = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		g = f | int32(uint32(base.I32_wrap_i64(int64(3)))>>3)&c | 1
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(g)
		*(*int32)(unsafe.Add(b, uint32(a)+784)) = 16
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn17292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = l0 + 624
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if c&2 != 0 {
		goto b
	}
	f = Fn17285(m, b, l1, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		return 0
	}
c:
	return 1
b:
	d = Fn17284(m, b, l1, l2, l3)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	return 0
a:
	return 0
}
func Fn17303(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, e, f, c int32
	a = Fn15906(m, 848, 8989056, 311)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+112)) = 23609264
		*(*int32)(unsafe.Add(b, uint32(a)+56)) = 65539
		*(*int32)(unsafe.Add(b, uint32(a)+64)) = 12
		*(*int32)(unsafe.Add(b, uint32(a)+60)) = 24
		*(*int32)(unsafe.Add(b, uint32(a)+68)) = 16
		e = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		f = e | int32(uint32(base.I32_wrap_i64(int64(3)))>>3)&32 | 1
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(f)
		*(*int32)(unsafe.Add(b, uint32(a)+784)) = 16
		c = a
	} else {
		c = 0
	}
	return c
}
func Fn17305(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, c, f, g, d int32
	a = Fn15906(m, 848, 8989056, 311)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+112)) = 23609264
		*(*int32)(unsafe.Add(b, uint32(a)+56)) = 65539
		*(*int32)(unsafe.Add(b, uint32(a)+64)) = 12
		c = 16
		*(*int32)(unsafe.Add(b, uint32(a)+60)) = c
		*(*int32)(unsafe.Add(b, uint32(a)+68)) = c
		f = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		g = f | int32(uint32(base.I32_wrap_i64(int64(3)))>>3)&32 | 1
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(g)
		*(*int32)(unsafe.Add(b, uint32(a)+784)) = 16
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn17308(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, c, d int32
	a = Fn15906(m, 88, 8976204, 39)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a))) = 65540
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = 68719476768
		*(*int32)(unsafe.Add(b, uint32(a)+80)) = 23609840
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
func Fn17309(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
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
	h = m.G0
	m.G0 = h + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.T0[e].(func(*base.Module, int32))(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	Fn15910(m, l0, 88, 8976204, 56)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto c
	}
d:
	return
}
func Fn17320(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, c, d int32
	a = Fn15906(m, 88, 8976204, 39)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a))) = 65540
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = 68719476784
		*(*int32)(unsafe.Add(b, uint32(a)+80)) = 23609840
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
func Fn17322(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, c, d int32
	a = Fn15906(m, 88, 8976204, 39)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a))) = 65540
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = 68719476800
		*(*int32)(unsafe.Add(b, uint32(a)+80)) = 23609840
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
func Fn17386(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, b, g, h, i, j, d, k int32
	c = 0
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < c {
		goto b
	}
	b = Fn15905(m, 408, 8989207, 35)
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
func Fn17414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[185])))
	R = y ^ bC
	S = 14
	t = 1020
	bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(S)%32))&t)+uint32(_consts[186])))
	T = 22
	bE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(T)%32))&t)+uint32(_consts[187])))
	U = 6
	bF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(U)%32))&t)+uint32(_consts[188])))
	V = 255
	bG = *(*int32)(unsafe.Add(a, uint32(R&V<<(uint(P)%32))+uint32(_consts[189])))
	aM = bD ^ bE ^ bF ^ bG
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	aO = bH<<(uint(N)%32) | aN<<(uint(Q)%32)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	z = aO | (ar | bI<<(uint(D)%32))
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[190])))
	W = z ^ bJ
	bK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(S)%32))&t)+uint32(_consts[186])))
	bL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(T)%32))&t)+uint32(_consts[187])))
	bM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(U)%32))&t)+uint32(_consts[188])))
	bN = *(*int32)(unsafe.Add(a, uint32(W&V<<(uint(P)%32))+uint32(_consts[189])))
	aP = bK ^ bL ^ bM ^ bN
	aQ = aM ^ aP
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aS = bO<<(uint(N)%32) | aR<<(uint(Q)%32)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	A = aS | (as | bP<<(uint(D)%32))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[191])))
	X = A ^ bQ
	bR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(S)%32))&t)+uint32(_consts[186])))
	bS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(T)%32))&t)+uint32(_consts[187])))
	bT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(U)%32))&t)+uint32(_consts[188])))
	bU = *(*int32)(unsafe.Add(a, uint32(X&V<<(uint(P)%32))+uint32(_consts[189])))
	aT = bR ^ bS ^ bT ^ bU
	aU = aQ ^ aT
	aV = -16711936
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	aX = bV<<(uint(N)%32) | aW<<(uint(Q)%32)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	B = aX | (at | bW<<(uint(D)%32))
	bX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[192])))
	Y = B ^ bX
	bY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(S)%32))&t)+uint32(_consts[186])))
	bZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(T)%32))&t)+uint32(_consts[187])))
	b0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(U)%32))&t)+uint32(_consts[188])))
	b1 = *(*int32)(unsafe.Add(a, uint32(Y&V<<(uint(P)%32))+uint32(_consts[189])))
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
	b3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[193])))
	ab = b3 ^ f
	E = 14
	c = 1020
	b4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(E)%32))&c)+uint32(_consts[189])))
	F = 22
	b5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(F)%32))&c)+uint32(_consts[188])))
	G = 6
	b6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(G)%32))&c)+uint32(_consts[187])))
	H = 255
	I = 2
	b7 = *(*int32)(unsafe.Add(a, uint32(ab&H<<(uint(I)%32))+uint32(_consts[186])))
	ba = b4 ^ b5 ^ b6 ^ b7
	b8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[194])))
	ac = b8 ^ e
	b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(E)%32))&c)+uint32(_consts[189])))
	ca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(F)%32))&c)+uint32(_consts[188])))
	cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(G)%32))&c)+uint32(_consts[187])))
	cc = *(*int32)(unsafe.Add(a, uint32(ac&H<<(uint(I)%32))+uint32(_consts[186])))
	bb = b9 ^ ca ^ cb ^ cc
	bc = ba ^ bb
	cd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[195])))
	ad = cd ^ l
	ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(E)%32))&c)+uint32(_consts[189])))
	cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(F)%32))&c)+uint32(_consts[188])))
	cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(G)%32))&c)+uint32(_consts[187])))
	ch = *(*int32)(unsafe.Add(a, uint32(ad&H<<(uint(I)%32))+uint32(_consts[186])))
	bd = ce ^ cf ^ cg ^ ch
	aE = bc ^ bd
	ae = 16
	af = -16711936
	J = 8
	ci = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[196])))
	ag = ci ^ n
	cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(E)%32))&c)+uint32(_consts[189])))
	ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(F)%32))&c)+uint32(_consts[188])))
	cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(G)%32))&c)+uint32(_consts[187])))
	cm = *(*int32)(unsafe.Add(a, uint32(ag&H<<(uint(I)%32))+uint32(_consts[186])))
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
	cn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[197])))
	ah = q ^ cn
	co = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(E)%32))&c)+uint32(_consts[186])))
	cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(F)%32))&c)+uint32(_consts[187])))
	cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(G)%32))&c)+uint32(_consts[188])))
	cr = *(*int32)(unsafe.Add(a, uint32(ah&H<<(uint(I)%32))+uint32(_consts[189])))
	bo = co ^ cp ^ cq ^ cr
	cs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[198])))
	ai = r ^ cs
	ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(E)%32))&c)+uint32(_consts[186])))
	cu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(F)%32))&c)+uint32(_consts[187])))
	cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(G)%32))&c)+uint32(_consts[188])))
	cw = *(*int32)(unsafe.Add(a, uint32(ai&H<<(uint(I)%32))+uint32(_consts[189])))
	bp = ct ^ cu ^ cv ^ cw
	bq = bo ^ bp
	cx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[199])))
	aj = o ^ cx
	cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(E)%32))&c)+uint32(_consts[186])))
	cz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(F)%32))&c)+uint32(_consts[187])))
	cA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(G)%32))&c)+uint32(_consts[188])))
	cB = *(*int32)(unsafe.Add(a, uint32(aj&H<<(uint(I)%32))+uint32(_consts[189])))
	br = cy ^ cz ^ cA ^ cB
	bs = bq ^ br
	cC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[200])))
	ak = p ^ cC
	cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(E)%32))&c)+uint32(_consts[186])))
	cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(F)%32))&c)+uint32(_consts[187])))
	cF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(G)%32))&c)+uint32(_consts[188])))
	cG = *(*int32)(unsafe.Add(a, uint32(ak&H<<(uint(I)%32))+uint32(_consts[189])))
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
	*(*int32)(unsafe.Add(a, uint32(O)+40)) = 11134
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
func Fn17420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, b, aG, bw, bx, N, aH, P, aI, ap, by, D, y, O, s, bz int32
	var Q, R, t, bA, S, bB, T, bC, U, bD, aJ, bE, aK, aL, aq, bF int32
	var z, bG, V, bH, bI, bJ, bK, aM, aN, bL, aO, aP, ar, bM, A, bN int32
	var W, bO, bP, bQ, bR, aQ, aR, aS, bS, aT, aU, as, bT, B, bU, X int32
	var bV, bW, bX, bY, aV, at, aW, aX, aY, au, aZ, a0, av, aw, bZ, ax int32
	var a1, a2, Y, a3, ay, a4, az, a5, a6, Z, aA, e, aB, f, aC, g int32
	var d, h, i, j, k, l, n, b0, aa, E, c, b1, F, b2, G, b3 int32
	var H, I, b4, a7, b5, ab, b6, b7, b8, b9, a8, a9, ca, ac, cb, cc int32
	var cd, ce, ba, aD, ad, ae, J, cf, af, cg, ch, ci, cj, bb, bc, bd int32
	var be, bf, bg, o, bh, bi, bj, bk, p, q, r, ck, ag, cl, cm, cn int32
	var co, bl, cp, ah, cq, cr, cs, ct, bm, bn, cu, ai, cv, cw, cx, cy int32
	var bo, bp, cz, aj, cA, cB, cC, cD, bq, aE, br, bs, bt, u, ak, aF int32
	var bu, v, bv, w, x, K, L, al, am, an, ao, cE, cF, cG int32
	_ = bZ
	C = l2 << 3
	b = l0 + 648
	aG = 0
	bw = base.I32_div_s(C+256, int32(32))
	if l1 == aG {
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
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bw
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	N = 16
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	P = 24
	aI = bx<<(uint(N)%32) | aH<<(uint(P)%32)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	D = 8
	y = aI | (ap | by<<(uint(D)%32))
	O = 2
	s = int32(uint32(C-128) >> (uint(O) % 32))
	bz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[185])))
	Q = y ^ bz
	R = 14
	t = 1020
	bA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(R)%32))&t)+uint32(_consts[186])))
	S = 22
	bB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(S)%32))&t)+uint32(_consts[187])))
	T = 6
	bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(T)%32))&t)+uint32(_consts[188])))
	U = 255
	bD = *(*int32)(unsafe.Add(a, uint32(Q&U<<(uint(O)%32))+uint32(_consts[189])))
	aJ = bA ^ bB ^ bC ^ bD
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	aL = bE<<(uint(N)%32) | aK<<(uint(P)%32)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	z = aL | (aq | bF<<(uint(D)%32))
	bG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[190])))
	V = z ^ bG
	bH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(R)%32))&t)+uint32(_consts[186])))
	bI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(S)%32))&t)+uint32(_consts[187])))
	bJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(T)%32))&t)+uint32(_consts[188])))
	bK = *(*int32)(unsafe.Add(a, uint32(V&U<<(uint(O)%32))+uint32(_consts[189])))
	aM = bH ^ bI ^ bJ ^ bK
	aN = aJ ^ aM
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aP = bL<<(uint(N)%32) | aO<<(uint(P)%32)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	A = aP | (ar | bM<<(uint(D)%32))
	bN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[191])))
	W = A ^ bN
	bO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(R)%32))&t)+uint32(_consts[186])))
	bP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(S)%32))&t)+uint32(_consts[187])))
	bQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(T)%32))&t)+uint32(_consts[188])))
	bR = *(*int32)(unsafe.Add(a, uint32(W&U<<(uint(O)%32))+uint32(_consts[189])))
	aQ = bO ^ bP ^ bQ ^ bR
	aR = aN ^ aQ
	aS = -16711936
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	aU = bS<<(uint(N)%32) | aT<<(uint(P)%32)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	B = aU | (as | bT<<(uint(D)%32))
	bU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[192])))
	X = B ^ bU
	bV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(R)%32))&t)+uint32(_consts[186])))
	bW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(S)%32))&t)+uint32(_consts[187])))
	bX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(T)%32))&t)+uint32(_consts[188])))
	bY = *(*int32)(unsafe.Add(a, uint32(X&U<<(uint(O)%32))+uint32(_consts[189])))
	aV = bV ^ bW ^ bX ^ bY ^ aM
	at = aV ^ aQ
	aW = base.I32_rotl(aN^at, N)
	aX = aR<<(uint(D)%32)&aS | int32(uint32(aR)>>(uint(D)%32))&16711935 ^ aW
	aY = aX ^ at
	au = aV ^ aJ
	aZ = int32(uint32((au^base.I32_rotr(au, N))&aS)>>(uint(D)%32)) ^ base.I32_rotr(au, D)
	a0 = aW ^ aZ
	av = aY ^ a0
	aw = aX ^ aZ
	bZ = base.B2i32(uint32(C) < 129)
	if uint32(C) < 129 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a1 = 16
	a2 = -16711936
	Y = 8
	a3 = int32(uint32((ax^base.I32_rotr(ax, a1))&a2)>>(uint(Y)%32)) ^ base.I32_rotr(ax, Y)
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a4 = int32(uint32((ay^base.I32_rotr(ay, a1))&a2)>>(uint(Y)%32)) ^ base.I32_rotr(ay, Y)
	if uint32(C) < 193 {
		e = av
		aB = a4
		f = aw
		aC = a3
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a5 = 16
	a6 = -16711936
	Z = 8
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	e = int32(uint32((aA^base.I32_rotr(aA, a5))&a6)>>(uint(Z)%32)) ^ base.I32_rotr(aA, Z) ^ av
	aB = a4
	f = int32(uint32((az^base.I32_rotr(az, a5))&a6)>>(uint(Z)%32)) ^ base.I32_rotr(az, Z) ^ aw
	aC = a3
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
	l = aB ^ aY
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f<<(uint(g)%32) | int32(uint32(l)>>(uint(d)%32)) ^ y
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f<<(uint(h)%32) | int32(uint32(l)>>(uint(i)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f<<(uint(d)%32) | int32(uint32(l)>>(uint(g)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b))) = f<<(uint(j)%32) | int32(uint32(l)>>(uint(k)%32)) ^ A
	n = aC ^ at ^ a0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n<<(uint(g)%32) | int32(uint32(e)>>(uint(d)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l<<(uint(g)%32) | int32(uint32(n)>>(uint(d)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l<<(uint(h)%32) | int32(uint32(n)>>(uint(i)%32)) ^ y
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = n<<(uint(h)%32) | int32(uint32(e)>>(uint(i)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n<<(uint(d)%32) | int32(uint32(e)>>(uint(g)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l<<(uint(d)%32) | int32(uint32(n)>>(uint(g)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n<<(uint(j)%32) | int32(uint32(e)>>(uint(k)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l<<(uint(j)%32) | int32(uint32(n)>>(uint(k)%32)) ^ B
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[193])))
	aa = b0 ^ f
	E = 14
	c = 1020
	b1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(E)%32))&c)+uint32(_consts[189])))
	F = 22
	b2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(F)%32))&c)+uint32(_consts[188])))
	G = 6
	b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(G)%32))&c)+uint32(_consts[187])))
	H = 255
	I = 2
	b4 = *(*int32)(unsafe.Add(a, uint32(aa&H<<(uint(I)%32))+uint32(_consts[186])))
	a7 = b1 ^ b2 ^ b3 ^ b4
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[194])))
	ab = b5 ^ e
	b6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(E)%32))&c)+uint32(_consts[189])))
	b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(F)%32))&c)+uint32(_consts[188])))
	b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(G)%32))&c)+uint32(_consts[187])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ab&H<<(uint(I)%32))+uint32(_consts[186])))
	a8 = b6 ^ b7 ^ b8 ^ b9
	a9 = a7 ^ a8
	ca = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[195])))
	ac = ca ^ l
	cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(E)%32))&c)+uint32(_consts[189])))
	cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(F)%32))&c)+uint32(_consts[188])))
	cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(G)%32))&c)+uint32(_consts[187])))
	ce = *(*int32)(unsafe.Add(a, uint32(ac&H<<(uint(I)%32))+uint32(_consts[186])))
	ba = cb ^ cc ^ cd ^ ce
	aD = a9 ^ ba
	ad = 16
	ae = -16711936
	J = 8
	cf = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[196])))
	af = cf ^ n
	cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(E)%32))&c)+uint32(_consts[189])))
	ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(F)%32))&c)+uint32(_consts[188])))
	ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(G)%32))&c)+uint32(_consts[187])))
	cj = *(*int32)(unsafe.Add(a, uint32(af&H<<(uint(I)%32))+uint32(_consts[186])))
	bb = cg ^ ch ^ ci ^ cj ^ a8
	bc = bb ^ ba
	bd = a9 ^ bc
	be = int32(uint32((aD^base.I32_rotr(aD, ad))&ae)>>(uint(J)%32)) ^ base.I32_rotr(aD, J) ^ bd
	bf = base.I32_rotl(bc, ad)
	bg = be ^ bf
	o = bg ^ A
	bh = a7 ^ bb
	bi = 16711935
	bj = bh<<(uint(J)%32)&ae | int32(uint32(bh)>>(uint(J)%32))&bi
	bk = bj ^ bd
	p = bk ^ (bf ^ B)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = o<<(uint(h)%32) | int32(uint32(p)>>(uint(i)%32)) ^ f
	q = be ^ y ^ bj
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = q<<(uint(h)%32) | int32(uint32(o)>>(uint(i)%32)) ^ e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o<<(uint(d)%32) | int32(uint32(p)>>(uint(g)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q<<(uint(d)%32) | int32(uint32(o)>>(uint(g)%32)) ^ l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o<<(uint(j)%32) | int32(uint32(p)>>(uint(k)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q<<(uint(j)%32) | int32(uint32(o)>>(uint(k)%32)) ^ l
	r = z ^ bg ^ bk
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = r<<(uint(h)%32) | int32(uint32(q)>>(uint(i)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = p<<(uint(h)%32) | int32(uint32(r)>>(uint(i)%32)) ^ l
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r<<(uint(d)%32) | int32(uint32(q)>>(uint(g)%32)) ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p<<(uint(d)%32) | int32(uint32(r)>>(uint(g)%32)) ^ e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r<<(uint(j)%32) | int32(uint32(q)>>(uint(k)%32)) ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p<<(uint(j)%32) | int32(uint32(r)>>(uint(k)%32)) ^ e
	ck = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[197])))
	ag = q ^ ck
	cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(E)%32))&c)+uint32(_consts[186])))
	cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(F)%32))&c)+uint32(_consts[187])))
	cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(G)%32))&c)+uint32(_consts[188])))
	co = *(*int32)(unsafe.Add(a, uint32(ag&H<<(uint(I)%32))+uint32(_consts[189])))
	bl = cl ^ cm ^ cn ^ co
	cp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[198])))
	ah = r ^ cp
	cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(E)%32))&c)+uint32(_consts[186])))
	cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(F)%32))&c)+uint32(_consts[187])))
	cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(G)%32))&c)+uint32(_consts[188])))
	ct = *(*int32)(unsafe.Add(a, uint32(ah&H<<(uint(I)%32))+uint32(_consts[189])))
	bm = cq ^ cr ^ cs ^ ct
	bn = bl ^ bm
	cu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[199])))
	ai = o ^ cu
	cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(E)%32))&c)+uint32(_consts[186])))
	cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(F)%32))&c)+uint32(_consts[187])))
	cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(G)%32))&c)+uint32(_consts[188])))
	cy = *(*int32)(unsafe.Add(a, uint32(ai&H<<(uint(I)%32))+uint32(_consts[189])))
	bo = cv ^ cw ^ cx ^ cy
	bp = bn ^ bo
	cz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[200])))
	aj = p ^ cz
	cA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(E)%32))&c)+uint32(_consts[186])))
	cB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(F)%32))&c)+uint32(_consts[187])))
	cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(G)%32))&c)+uint32(_consts[188])))
	cD = *(*int32)(unsafe.Add(a, uint32(aj&H<<(uint(I)%32))+uint32(_consts[189])))
	bq = cA ^ cB ^ cC ^ cD ^ bm
	aE = bq ^ bo
	br = base.I32_rotl(bn^aE, ad)
	bs = bp<<(uint(J)%32)&ae | int32(uint32(bp)>>(uint(J)%32))&bi ^ br
	bt = bs ^ aE
	u = bt ^ l
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = u ^ (as<<(uint(h)%32) | int32(uint32(z)>>(uint(i)%32)))
	ak = 7
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u ^ (y<<(uint(d)%32) | int32(uint32(aO)>>(uint(ak)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u ^ (y<<(uint(j)%32) | int32(uint32(aP)>>(uint(k)%32)))
	aF = bl ^ bq
	bu = int32(uint32((aF^base.I32_rotr(aF, ad))&ae)>>(uint(J)%32)) ^ base.I32_rotr(aF, J)
	v = bs ^ (bu ^ f)
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = v ^ (ar<<(uint(h)%32) | int32(uint32(B)>>(uint(i)%32)))
	bv = bu ^ br
	w = bv ^ (n ^ aE)
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = w ^ (aq<<(uint(h)%32) | int32(uint32(y)>>(uint(i)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v ^ (z<<(uint(d)%32) | int32(uint32(aH)>>(uint(ak)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w ^ (A<<(uint(d)%32) | int32(uint32(aT)>>(uint(ak)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v ^ (z<<(uint(j)%32) | int32(uint32(aI)>>(uint(k)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w ^ (A<<(uint(j)%32) | int32(uint32(aU)>>(uint(k)%32)))
	x = e ^ bv ^ bt
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = x ^ (ap<<(uint(h)%32) | int32(uint32(A)>>(uint(i)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x ^ (B<<(uint(d)%32) | int32(uint32(aK)>>(uint(ak)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x ^ (B<<(uint(j)%32) | int32(uint32(aL)>>(uint(k)%32)))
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
	al = 19
	am = 13
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = f<<(uint(al)%32) | int32(uint32(l)>>(uint(am)%32)) ^ y
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = e<<(uint(al)%32) | int32(uint32(f)>>(uint(am)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = n<<(uint(al)%32) | int32(uint32(e)>>(uint(am)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = l<<(uint(al)%32) | int32(uint32(n)>>(uint(am)%32)) ^ A
	an = 31
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = v ^ (ap<<(uint(an)%32) | int32(uint32(A)>>(uint(ao)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = x ^ (aq<<(uint(an)%32) | int32(uint32(y)>>(uint(ao)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = w ^ (as<<(uint(an)%32) | int32(uint32(z)>>(uint(ao)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = u ^ (ar<<(uint(an)%32) | int32(uint32(B)>>(uint(ao)%32)))
a:
	Fn17246(m, l0+208, b, 11134)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+640)) = 0
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	cG = cF | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(cG)
	return 1
d:
	e = av
	aB = 0
	f = aw
	aC = aG
	goto c
e:
	return 0
}
func Fn17425(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, b, g, h, i, j, d, k int32
	c = 0
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < c {
		goto b
	}
	b = Fn15905(m, 408, 8989255, 41)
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
func Fn17507(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, b, g, h, i, j, d, k int32
	c = 0
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < c {
		goto b
	}
	b = Fn15905(m, 256, 8989689, 35)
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
func Fn17518(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, w, k, l, e, x, y, z, g, i, n, A, J, K, o, P int32
	var p, c, b, Q, f, R, d, S, T, B, q, r, j, L, U, s int32
	var V, W, X, Y, C, t, Z, u, aa, ab, ac, ad, D, E, ae, v int32
	var af, ag, ah, ai, F, N, O, G, h, aj, ak, al, am, an int32
	var H int64
	I = l0 + 112
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = 16
	l = -16711936
	e = 8
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = 0
	i = int32(uint32((w^base.I32_rotr(w, k))&l)>>(uint(e)%32)) ^ base.I32_rotr(w, e) ^ -1301273892
	n = int32(uint32((x^base.I32_rotr(x, k))&l)>>(uint(e)%32)) ^ base.I32_rotr(x, e) ^ 1736282519
	A = int32(uint32((y^base.I32_rotr(y, k))&l)>>(uint(e)%32)) ^ base.I32_rotr(y, e) ^ 1453994832
	J = int32(uint32((z^base.I32_rotr(z, k))&l)>>(uint(e)%32)) ^ base.I32_rotr(z, e) ^ -1548633402
	K = -4
	for {
		o = g + I
		P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[201])))
		p = i ^ P ^ n ^ A
		c = 16
		b = 255
		Q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(c)%32))&b)+uint32(_consts[202]))))
		f = 24
		R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(f)%32)))+uint32(_consts[202]))))
		d = 8
		S = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(d)%32))&b)+uint32(_consts[202]))))
		T = int32(*(*uint8)(unsafe.Add(a, uint32(p&b)+uint32(_consts[202]))))
		B = Q<<(uint(c)%32) | R<<(uint(f)%32) | S<<(uint(d)%32) | T
		q = 13
		r = 23
		j = J ^ base.I32_rotl(B, q) ^ base.I32_rotl(B, r) ^ B
		*(*int32)(unsafe.Add(a, uint32(o))) = j
		L = 4
		U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[203])))
		s = i ^ U ^ n ^ j
		V = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(c)%32))&b)+uint32(_consts[202]))))
		W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(f)%32)))+uint32(_consts[202]))))
		X = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(d)%32))&b)+uint32(_consts[202]))))
		Y = int32(*(*uint8)(unsafe.Add(a, uint32(s&b)+uint32(_consts[202]))))
		C = V<<(uint(c)%32) | W<<(uint(f)%32) | X<<(uint(d)%32) | Y
		t = base.I32_rotl(C, q) ^ base.I32_rotl(C, r) ^ A ^ C
		*(*int32)(unsafe.Add(a, uint32(o+L))) = t
		Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[204])))
		u = i ^ Z ^ j ^ t
		aa = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(c)%32))&b)+uint32(_consts[202]))))
		ab = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(f)%32)))+uint32(_consts[202]))))
		ac = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(d)%32))&b)+uint32(_consts[202]))))
		ad = int32(*(*uint8)(unsafe.Add(a, uint32(u&b)+uint32(_consts[202]))))
		D = aa<<(uint(c)%32) | ab<<(uint(f)%32) | ac<<(uint(d)%32) | ad
		E = base.I32_rotl(D, q) ^ base.I32_rotl(D, r) ^ n ^ D
		*(*int32)(unsafe.Add(a, uint32(o+d))) = E
		ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[205])))
		v = j ^ ae ^ t ^ E
		af = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(c)%32))&b)+uint32(_consts[202]))))
		ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(f)%32)))+uint32(_consts[202]))))
		ah = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(d)%32))&b)+uint32(_consts[202]))))
		ai = int32(*(*uint8)(unsafe.Add(a, uint32(v&b)+uint32(_consts[202]))))
		F = af<<(uint(c)%32) | ag<<(uint(f)%32) | ah<<(uint(d)%32) | ai
		N = base.I32_rotl(F, q) ^ base.I32_rotl(F, r) ^ i ^ F
		*(*int32)(unsafe.Add(a, uint32(o+12))) = N
		O = K + L
		if uint32(O) < 28 {
			g = g + c
			i = N
			n = E
			A = t
			J = j
			K = O
			continue
		}
		break
		break
	}
	G = 56
	h = l0 + G
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = H
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = 11270
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = H
	al = (ak-1)&7 | (aj<<2+G)&G
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	an = am | 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(an)
	return 1
}
func Fn17544(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, b, g, h, i, j, d, k int32
	c = 0
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < c {
		goto b
	}
	b = Fn15905(m, 520, 8980783, 47)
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
func Fn17631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn17663(m *base.Module, l0 int32) {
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
func Fn17680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var d, e, f, g, h, a, b int32
	if l3 != 0 {
		goto b
	}
	a = 1
c:
	if l2 == 0 {
		b = a
		goto a
	}
	if a == 0 {
		b = a
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(l2))) = l3
	b = 1
a:
	return b
b:
	d = Fn17678(m, l0)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto d
	}
	if d == 0 {
		b = 0
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	g = Fn15095(m, f, l1, l3)
	c = m.M
	h = m.ExcPending
	if h == 0 {
		a = base.B2i32(g != 0)
		goto c
	}
d:
	return 0
}
func Fn17756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = Fn17749(m, e, l1)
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
func Fn17855(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn17859(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, c, g, d int32
	var h int64
	a = Fn15906(m, 400, 8975901, 751)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		f = 6
		c = 0
		base.MemoryFill(m, a, c, int32(200))
		*(*int32)(unsafe.Add(b, uint32(a)+396)) = c
		*(*int32)(unsafe.Add(b, uint32(a)+376)) = c
		*(*uint8)(unsafe.Add(b, uint32(a)+380)) = uint8(f)
		*(*int32)(unsafe.Add(b, uint32(a)+372)) = 28
		*(*int32)(unsafe.Add(b, uint32(a)+368)) = 144
		g = *(*int32)(unsafe.Add(b, _consts[206]))
		*(*int32)(unsafe.Add(b, uint32(a)+392)) = g
		h = *(*int64)(unsafe.Add(b, _consts[207]))
		*(*int64)(unsafe.Add(b, uint32(a)+384)) = h
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn17871(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, c, g, d int32
	var h int64
	a = Fn15906(m, 400, 8975901, 753)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		f = 6
		c = 0
		base.MemoryFill(m, a, c, int32(200))
		*(*int32)(unsafe.Add(b, uint32(a)+396)) = c
		*(*int32)(unsafe.Add(b, uint32(a)+376)) = c
		*(*uint8)(unsafe.Add(b, uint32(a)+380)) = uint8(f)
		*(*int32)(unsafe.Add(b, uint32(a)+372)) = 32
		*(*int32)(unsafe.Add(b, uint32(a)+368)) = 136
		g = *(*int32)(unsafe.Add(b, _consts[206]))
		*(*int32)(unsafe.Add(b, uint32(a)+392)) = g
		h = *(*int64)(unsafe.Add(b, _consts[207]))
		*(*int64)(unsafe.Add(b, uint32(a)+384)) = h
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn17875(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, c, g, d int32
	var h int64
	a = Fn15906(m, 400, 8975901, 755)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		f = 6
		c = 0
		base.MemoryFill(m, a, c, int32(200))
		*(*int32)(unsafe.Add(b, uint32(a)+396)) = c
		*(*int32)(unsafe.Add(b, uint32(a)+376)) = c
		*(*uint8)(unsafe.Add(b, uint32(a)+380)) = uint8(f)
		*(*int32)(unsafe.Add(b, uint32(a)+372)) = 48
		*(*int32)(unsafe.Add(b, uint32(a)+368)) = 104
		g = *(*int32)(unsafe.Add(b, _consts[206]))
		*(*int32)(unsafe.Add(b, uint32(a)+392)) = g
		h = *(*int64)(unsafe.Add(b, _consts[207]))
		*(*int64)(unsafe.Add(b, uint32(a)+384)) = h
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn17879(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, c, g, d int32
	var h int64
	a = Fn15906(m, 400, 8975901, 757)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		f = 6
		c = 0
		base.MemoryFill(m, a, c, int32(200))
		*(*int32)(unsafe.Add(b, uint32(a)+396)) = c
		*(*int32)(unsafe.Add(b, uint32(a)+376)) = c
		*(*uint8)(unsafe.Add(b, uint32(a)+380)) = uint8(f)
		*(*int32)(unsafe.Add(b, uint32(a)+372)) = 64
		*(*int32)(unsafe.Add(b, uint32(a)+368)) = 72
		g = *(*int32)(unsafe.Add(b, _consts[206]))
		*(*int32)(unsafe.Add(b, uint32(a)+392)) = g
		h = *(*int64)(unsafe.Add(b, _consts[207]))
		*(*int64)(unsafe.Add(b, uint32(a)+384)) = h
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn17883(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, c, g, d int32
	var h int64
	a = Fn15906(m, 400, 8975901, 759)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		f = 1
		c = 0
		base.MemoryFill(m, a, c, int32(200))
		*(*int32)(unsafe.Add(b, uint32(a)+396)) = c
		*(*int32)(unsafe.Add(b, uint32(a)+376)) = c
		*(*uint8)(unsafe.Add(b, uint32(a)+380)) = uint8(f)
		*(*int32)(unsafe.Add(b, uint32(a)+372)) = 28
		*(*int32)(unsafe.Add(b, uint32(a)+368)) = 144
		g = *(*int32)(unsafe.Add(b, _consts[206]))
		*(*int32)(unsafe.Add(b, uint32(a)+392)) = g
		h = *(*int64)(unsafe.Add(b, _consts[207]))
		*(*int64)(unsafe.Add(b, uint32(a)+384)) = h
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn17886(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, c, g, d int32
	var h int64
	a = Fn15906(m, 400, 8975901, 761)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		f = 1
		c = 0
		base.MemoryFill(m, a, c, int32(200))
		*(*int32)(unsafe.Add(b, uint32(a)+396)) = c
		*(*int32)(unsafe.Add(b, uint32(a)+376)) = c
		*(*uint8)(unsafe.Add(b, uint32(a)+380)) = uint8(f)
		*(*int32)(unsafe.Add(b, uint32(a)+372)) = 32
		*(*int32)(unsafe.Add(b, uint32(a)+368)) = 136
		g = *(*int32)(unsafe.Add(b, _consts[206]))
		*(*int32)(unsafe.Add(b, uint32(a)+392)) = g
		h = *(*int64)(unsafe.Add(b, _consts[207]))
		*(*int64)(unsafe.Add(b, uint32(a)+384)) = h
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn17889(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, c, g, d int32
	var h int64
	a = Fn15906(m, 400, 8975901, 763)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		f = 1
		c = 0
		base.MemoryFill(m, a, c, int32(200))
		*(*int32)(unsafe.Add(b, uint32(a)+396)) = c
		*(*int32)(unsafe.Add(b, uint32(a)+376)) = c
		*(*uint8)(unsafe.Add(b, uint32(a)+380)) = uint8(f)
		*(*int32)(unsafe.Add(b, uint32(a)+372)) = 48
		*(*int32)(unsafe.Add(b, uint32(a)+368)) = 104
		g = *(*int32)(unsafe.Add(b, _consts[206]))
		*(*int32)(unsafe.Add(b, uint32(a)+392)) = g
		h = *(*int64)(unsafe.Add(b, _consts[207]))
		*(*int64)(unsafe.Add(b, uint32(a)+384)) = h
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn17892(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, c, g, d int32
	var h int64
	a = Fn15906(m, 400, 8975901, 765)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		f = 1
		c = 0
		base.MemoryFill(m, a, c, int32(200))
		*(*int32)(unsafe.Add(b, uint32(a)+396)) = c
		*(*int32)(unsafe.Add(b, uint32(a)+376)) = c
		*(*uint8)(unsafe.Add(b, uint32(a)+380)) = uint8(f)
		*(*int32)(unsafe.Add(b, uint32(a)+372)) = 64
		*(*int32)(unsafe.Add(b, uint32(a)+368)) = 72
		g = *(*int32)(unsafe.Add(b, _consts[206]))
		*(*int32)(unsafe.Add(b, uint32(a)+392)) = g
		h = *(*int64)(unsafe.Add(b, _consts[207]))
		*(*int64)(unsafe.Add(b, uint32(a)+384)) = h
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn17909(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, c, g, d int32
	var h int64
	a = Fn15906(m, 400, 8975901, 771)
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
		g = *(*int32)(unsafe.Add(b, _consts[208]))
		*(*int32)(unsafe.Add(b, uint32(a)+392)) = g
		h = *(*int64)(unsafe.Add(b, _consts[209]))
		*(*int64)(unsafe.Add(b, uint32(a)+384)) = h
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn17913(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, c, g, d int32
	var h int64
	a = Fn15906(m, 400, 8975901, 773)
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
		g = *(*int32)(unsafe.Add(b, _consts[208]))
		*(*int32)(unsafe.Add(b, uint32(a)+392)) = g
		h = *(*int64)(unsafe.Add(b, _consts[209]))
		*(*int64)(unsafe.Add(b, uint32(a)+384)) = h
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn17945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, e, c, b, f, g, h, i, j, k, l int32
	_, _, _ = g, i, k
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+144))
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, b, f, int32(400))
	g = Fn17854(m, b, l3, 32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn17854(m, b, l2, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn17855(m, b, l4, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return 1
	}
a:
	return 0
}
func Fn17947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, i, j, k, l int32
	_, _, _ = g, i, k
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+144))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, b, f, int32(400))
	g = Fn17854(m, b, l2, 32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn17854(m, b, l3, l4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn17855(m, b, l5, e)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return 1
	}
a:
	return 0
}
func Fn17955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j int32
	_, _, _ = d, e, i
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, b, c, int32(112))
	d = Fn17779(m, b, l2, 22)
	a = m.M
	e = Fn17779(m, b, l3, l4)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+144))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	i = Fn17781(m, l5, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	return 1
}
func Fn18123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var c, a, d, e int32
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 0
	d = Fn18124(m, l0, l1, l2, a+12, a+8, l3, l4)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d
}
func Fn18126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var c, d, a, e, f int32
	c = 0
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c
	e = Fn18124(m, l0, l1, l2, a+12, a+8, l3, l4)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	m.G0 = a + 16
	return e
}
func Fn18554(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn14824(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	h = Fn18555(m, l0, l2)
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
func Fn18560(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn14824(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn14824(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15079(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15910(m, h, i, 8984384, 192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15908(m, l0, 8984384, 194)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
}
func Fn18580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, d, k int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	c = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if c != 0 {
		goto b
	}
	d = 1
c:
	k = m.G0
	m.G0 = k + 32
	return d
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = m.T0[c].(func(*base.Module, int32, int32) int32)(m, h, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		d = i
		goto c
	}
	return 0
}
func Fn18626(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g int32
	b = Fn15906(m, 168, 8985796, 56)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l0
	return b
a:
	return 0
b:
	Fn15026(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn15027(m, 8985796, 58, 8425084)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 57, 786688, c, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
}
func Fn18738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = Fn15949(m, l0, l, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return j
a:
	h = Fn15949(m, l0, 0, 1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return h
	}
c:
	return 0
}
func Fn18760(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15910(m, b, c, 8981671, 211)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn14824(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn14824(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	Fn15908(m, l0, 8981671, 214)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
a:
	return
}
func Fn18774(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15910(m, b, c, 8981544, 175)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15439(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15439(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	Fn15908(m, l0, 8981544, 178)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
a:
	return
}
func Fn18789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, b, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4096
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
		return 1
	}
	Fn15026(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn15027(m, 8981504, 83, 8474536)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 128, b, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return 0
	}
a:
	return 0
}
func Fn18791(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, b, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if !(uint32(c) <= 1) {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8192
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
		return 1
	}
	Fn15026(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn15027(m, 8981504, 95, 8474585)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 128, b, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return 0
	}
a:
	return 0
}
func Fn19080(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, c, a, e, f, g, h int32
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c = d
c:
	a = Fn15906(m, 112, 8977606, 282)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if a != 0 {
		goto d
	}
e:
	return 0
b:
	c = 0
	goto c
a:
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c
	f = Fn19081(m, a, l2)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto f
	}
	Fn15908(m, a, 8977606, 285)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto e
f:
	return a
}
func Fn19128(m *base.Module) int32 {
	b := m.M
	var a, e, c, f, g, d int32
	a = Fn15905(m, 136, 8988181, 59)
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
	c = Fn15125(m)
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
	Fn15908(m, a, 8988181, 63)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
}
func Fn19132(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, c, e, f int32
	a = Fn15906(m, 16, 8975676, 65)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a != 0 {
		goto c
	}
b:
	Fn15908(m, a, 8975676, 67)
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
	c = Fn19128(m)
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
func Fn19152(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, c, e, f int32
	a = Fn15906(m, 116, 8975590, 85)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a != 0 {
		goto c
	}
b:
	Fn15908(m, a, 8975590, 87)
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
	c = Fn15782(m)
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
func Fn19166(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15083(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn17138(m, l0+8)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15911(m, l0+32, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15911(m, l0+704, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15908(m, l0, 8975547, 155)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto c
	}
a:
	return
}
func Fn19181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8975764, 119, 8793214)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 57, 114, h, h)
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
	Fn17485(m, b, i, 16, 1)
	a = m.M
	e = l1 + c
	f = l2 - c
	goto g
p:
	base.MemoryCopy(m, j, l1, c)
	goto q
h:
	k = f & -16
	Fn17485(m, b, e, k, 1)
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
func Fn19182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, b, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	Fn17486(m, l0+16, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	return 1
b:
	Fn15026(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn15027(m, 8975764, 139, 8718403)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 114, b, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return 0
	}
a:
	return 0
}
func Fn19219(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	Fn15911(m, b+28, 32)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn15911(m, b+60, 16)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn15911(m, b+76, 16)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn15911(m, b+96, 48)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = c
		return 1
	}
a:
	return 0
}
func Fn19227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, d, e, f, g, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 1 {
		goto a
	}
	c = 0
b:
	return c
a:
	e = Fn19202(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
	}
d:
	c = e
	goto b
c:
	return 0
	goto d
}
func Fn19258(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g int32
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if b == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15554(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn17138(m, b+4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn15915(m, b, 144, 8988118, 370)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	Fn19210(m, l0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
}
func Fn19261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var a, c, f, g, d, h, i, e int32
	a = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	f = Fn19254(m, c, a, l1, l2, l3, l4, a, a)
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
	h = Fn19254(m, c, 1, l1, l2, l3, l4, d, d)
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
func Fn19277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, f, g, h, i, c, d, j, e int32
	b = 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f != b {
		goto b
	}
	e = b
c:
	return e
b:
	Fn15026(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15027(m, 8987716, 140, 8934147)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == 2 {
		goto d
	}
	c = 193
e:
	d = 0
	Fn15028(m, 57, c, d, d)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		e = 0
		goto c
	}
a:
	return 0
d:
	c = 192
	goto e
}
func Fn19283(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15908(m, b, 8984691, 78)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15908(m, d, 8984691, 79)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn16110(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15908(m, l0, 8984691, 81)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto c
	}
a:
	return
}
func Fn19284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, e, f, g, d, b int32
	c = 0
	e = Fn19285(m, l0, l5)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if e == 0 {
		b = c
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if uint32(g) < uint32(l1) {
			b = c
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 221953166
			*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
			d = 1
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
			b = d
		}
	}
	return b
}
func Fn19433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, h, d, i, j, k, l, b int32
	c = 0
	e = Fn19434(m, l0, l1)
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
	k = Fn19435(m, l0, l2)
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
func Fn19441(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, b int32
	c = 0
	d = Fn19434(m, l0, l1)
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
	j = Fn19435(m, l0, l2)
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
func Fn19449(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, b int32
	c = 0
	d = Fn19434(m, l0, l1)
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
	j = Fn19435(m, l0, l2)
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
func Fn19450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, b int32
	c = 0
	d = Fn19434(m, l0, l1)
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
	j = Fn19435(m, l0, l2)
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
func Fn19453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, b int32
	c = 0
	d = Fn19434(m, l0, l1)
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
	j = Fn19435(m, l0, l2)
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
func Fn19454(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, b int32
	c = 0
	d = Fn19434(m, l0, l1)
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
	j = Fn19435(m, l0, l2)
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
func Fn19459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, b int32
	c = 0
	d = Fn19434(m, l0, l1)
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
	j = Fn19435(m, l0, l2)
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
func Fn19463(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, b int32
	c = 0
	d = Fn19434(m, l0, l1)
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
	j = Fn19435(m, l0, l2)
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
func Fn19464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, b int32
	c = 0
	d = Fn19434(m, l0, l1)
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
	j = Fn19435(m, l0, l2)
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
func Fn19481(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, f, c, d int32
	a = Fn15906(m, 596, 8984963, 99)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		if l0 == 0 {
			c = 0
		} else {
			f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
			c = f
		}
		*(*int32)(unsafe.Add(b, uint32(a)+312)) = 1457
		*(*int32)(unsafe.Add(b, uint32(a)+304)) = 1
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = c
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn19498(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, f, c, d int32
	a = Fn15906(m, 596, 8984963, 99)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		if l0 == 0 {
			c = 0
		} else {
			f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
			c = f
		}
		*(*int32)(unsafe.Add(b, uint32(a)+312)) = 1458
		*(*int32)(unsafe.Add(b, uint32(a)+304)) = 1
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = c
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn19499(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, f, c, d int32
	a = Fn15906(m, 596, 8984963, 99)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		if l0 == 0 {
			c = 0
		} else {
			f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
			c = f
		}
		*(*int32)(unsafe.Add(b, uint32(a)+312)) = 1459
		*(*int32)(unsafe.Add(b, uint32(a)+304)) = 1
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = c
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn19656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, g, h, c, d, e, i, f int32
	a = Fn19659(m, l0, l1, l2)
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
	Fn19658(m, a)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
}
func Fn19722(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, b, g, h, i, j, d, k int32
	c = 0
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < c {
		goto b
	}
	b = Fn15905(m, 264, 8978933, 55)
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
func Fn19768(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, e, f, c int32
	a = Fn15906(m, 392, 8990130, 284)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+112)) = 23738972
		*(*int32)(unsafe.Add(b, uint32(a)+56)) = 1
		*(*int32)(unsafe.Add(b, uint32(a)+64)) = 0
		*(*int32)(unsafe.Add(b, uint32(a)+60)) = 16
		*(*int32)(unsafe.Add(b, uint32(a)+68)) = 8
		e = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		f = e | int32(uint32(base.I32_wrap_i64(int64(256)))>>3)&32 | 1
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(f)
		*(*int32)(unsafe.Add(b, uint32(a)+384)) = 128
		c = a
	} else {
		c = 0
	}
	return c
}
func Fn19777(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, c, f, g, d int32
	a = Fn15906(m, 392, 8990130, 286)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+112)) = 23738960
		*(*int32)(unsafe.Add(b, uint32(a)+56)) = 2
		c = 8
		*(*int32)(unsafe.Add(b, uint32(a)+64)) = c
		*(*int32)(unsafe.Add(b, uint32(a)+60)) = 16
		*(*int32)(unsafe.Add(b, uint32(a)+68)) = c
		f = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		g = f | int32(uint32(base.I32_wrap_i64(int64(256)))>>3)&32 | 1
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(g)
		*(*int32)(unsafe.Add(b, uint32(a)+384)) = 128
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn19778(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, c, f, g, d int32
	a = Fn15906(m, 392, 8990130, 288)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+112)) = 23738960
		*(*int32)(unsafe.Add(b, uint32(a)+56)) = 2
		c = 8
		*(*int32)(unsafe.Add(b, uint32(a)+64)) = c
		*(*int32)(unsafe.Add(b, uint32(a)+60)) = 5
		*(*int32)(unsafe.Add(b, uint32(a)+68)) = c
		f = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		g = f | int32(uint32(base.I32_wrap_i64(int64(256)))>>3)&32 | 1
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(g)
		*(*int32)(unsafe.Add(b, uint32(a)+384)) = 40
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn19780(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, c, f, g, d int32
	a = Fn15906(m, 392, 8990130, 290)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+112)) = 23738960
		*(*int32)(unsafe.Add(b, uint32(a)+56)) = 2
		c = 8
		*(*int32)(unsafe.Add(b, uint32(a)+64)) = c
		*(*int32)(unsafe.Add(b, uint32(a)+60)) = c
		*(*int32)(unsafe.Add(b, uint32(a)+68)) = c
		f = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		g = f | int32(uint32(base.I32_wrap_i64(int64(256)))>>3)&32 | 1
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(g)
		*(*int32)(unsafe.Add(b, uint32(a)+384)) = 64
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn19782(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, c, f, g, d int32
	a = Fn15906(m, 392, 8990130, 293)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+112)) = 23738984
		*(*int32)(unsafe.Add(b, uint32(a)+56)) = 4
		*(*int32)(unsafe.Add(b, uint32(a)+64)) = 8
		*(*int32)(unsafe.Add(b, uint32(a)+60)) = 16
		c = 1
		*(*int32)(unsafe.Add(b, uint32(a)+68)) = c
		f = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		g = f | int32(uint32(base.I32_wrap_i64(int64(256)))>>3)&32 | c
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(g)
		*(*int32)(unsafe.Add(b, uint32(a)+384)) = 128
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn19783(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, c, f, g, d int32
	a = Fn15906(m, 392, 8990130, 295)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+112)) = 23738996
		*(*int32)(unsafe.Add(b, uint32(a)+56)) = 3
		*(*int32)(unsafe.Add(b, uint32(a)+64)) = 8
		*(*int32)(unsafe.Add(b, uint32(a)+60)) = 16
		c = 1
		*(*int32)(unsafe.Add(b, uint32(a)+68)) = c
		f = int32(*(*uint8)(unsafe.Add(b, uint32(a)+80)))
		g = f | int32(uint32(base.I32_wrap_i64(int64(256)))>>3)&32 | c
		*(*uint8)(unsafe.Add(b, uint32(a)+80)) = uint8(g)
		*(*int32)(unsafe.Add(b, uint32(a)+384)) = 128
		d = a
	} else {
		d = 0
	}
	return d
}
func Fn19849(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c int32
	var e, f, g, h int64
	b = Fn15905(m, 32, 8975995, 56)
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
func Fn19878(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	Fn17138(m, l0+20)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15908(m, c, 8985639, 62)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15910(m, e, f, 8985639, 63)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15911(m, l0, 28)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15908(m, l0, 8985639, 73)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto c
	}
a:
	return
}
func Fn19903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = l0 + 208
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if c&1 != 0 {
		goto b
	}
	f = Fn17248(m, b, l1, l3, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		return 0
	}
c:
	return 1
b:
	d = Fn17247(m, b, l1, l3, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	return 0
a:
	return 0
}
func Fn19908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn19828(m, l2, l1, l3, e, l0+32, b+12, f)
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
func Fn19935(m *base.Module, l0 int32) int64 {
	a := m.M
	var L, ai, h, j, q, N, r, s, t, O, k, P, Q, u, v, w int32
	var R, S, b, T, l, d, e, U, aj, x, y, f, g, n, ak, z int32
	var c, o, al, V, A, B, C, W, X, Y, i, D, am, an, Z, aa int32
	var p, E, F, G, ao, ap, ab int32
	var H, I, ac, J, ad, K, ae, af, ag, ah, aq int64
	L = 0
	H = 0
	ai = m.G0
	h = ai - 16
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = H
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = h + 8
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	s = 1
	if r == s {
		goto i
	}
	t = 3 - r
	O = N & -2
	if O <= t {
		v = t
		w = L
		goto c
	}
	k = t
j:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j+k))))
	Q = base.B2i32(P != 0)
	if P != 0 {
		v = k
		w = Q
		goto c
	}
	u = k + 2
	if u < O {
		k = u
		goto j
	}
	v = u
	w = Q
c:
	R = 1
	S = v ^ R
	b = 2
	T = w
	l = j + r&R
k:
	d = j + S
	if uint32(d) <= uint32(l) {
		f = l
		g = s
		goto d
	}
	e = l
l:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[210]))))
	if aj&1 != 0 {
		goto m
	}
	switch U - 43 {
	case 0:
		goto n
	default:
		y = e
	case 2:
		goto o
	}
e:
	f = y
	g = s
d:
	if uint32(d) <= uint32(f) {
		c = f
		goto f
	}
	n = f
p:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ak != 48 {
		c = n
		goto f
	}
	z = n + b
	if uint32(z) < uint32(d) {
		n = z
		goto p
	}
	c = z
f:
	if uint32(d) <= uint32(c) {
		goto q
	}
	o = 0
	I = H
r:
	al = int32(*(*int8)(unsafe.Add(a, uint32(o+c))))
	V = al - 48
	if 9 < uint32(V) {
		B = o
		J = I
		C = T
		goto s
	}
	ac = base.I64_extend_i32_u(V) + I*10
	A = o + b
	if uint32(c+A) < uint32(d) {
		o = A
		I = ac
		goto r
	}
	B = A
	J = ac
	C = 1
s:
	if 0 <= J {
		W = C
		X = B
		K = J
		goto g
	}
	if g != 0 {
		goto t
	}
	ad = int64(-9223372036854775807 - 1)
u:
	Y = C
	i = B
	af = ad
v:
	*(*int64)(unsafe.Add(a, uint32(q))) = af
	if i != 0 {
		goto h
	}
	if f != c {
		goto h
	}
a:
	aa = b * 19
	if uint32(i) < uint32(aa) {
		goto b
	}
	if uint32(aa) < uint32(i) {
		goto w
	}
	p = 0
	E = c
x:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[211]))))
	ao = base.B2i32(F != G)
	if ao == 0 {
		goto y
	}
z:
	if F != G {
		goto A
	}
	ap = int32(*(*int8)(unsafe.Add(a, uint32(c+b*18))))
	ab = ap - 56
B:
	if ab < 0 {
		goto b
	}
	if g != 0 {
		goto C
	}
	ag = int64(-9223372036854775807 - 1)
D:
	*(*int64)(unsafe.Add(a, uint32(q))) = ag
b:
	aq = *(*int64)(unsafe.Add(a, uint32(h)+8))
	m.G0 = h + 16
	return aq
i:
	S = N
	b = 1
	T = L
	l = j
	goto k
m:
	x = e + b
	if uint32(x) < uint32(d) {
		e = x
		goto l
	}
	y = x
	goto e
n:
	y = e + b
	goto e
o:
	f = e + b
	g = 0
	goto d
g:
	if g != 0 {
		goto E
	}
	ae = 0 - K
F:
	Y = W
	i = X
	af = ae
	goto v
q:
	W = 1
	X = 0
	K = H
	goto g
t:
	ad = 9223372036854775807
	goto u
E:
	ae = K
	goto F
h:
	if Y != 0 {
		goto a
	}
	D = i + c
G:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[210]))))
	if an&1 == 0 {
		goto a
	}
	Z = D + b
	if uint32(Z) < uint32(d) {
		D = Z
		goto G
	}
	goto a
w:
	if g != 0 {
		goto H
	}
	ah = int64(-9223372036854775807 - 1)
I:
	*(*int64)(unsafe.Add(a, uint32(q))) = ah
	goto b
y:
	if uint32(p) < 17 {
		p = p + 1
		E = E + b
		goto x
	}
	goto z
A:
	ab = (base.I32_extend8_s(F) - base.I32_extend8_s(G)) * 10
	goto B
C:
	ag = 9223372036854775807
	goto D
H:
	ah = 9223372036854775807
	goto I
}
func Fn19964(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, a, c, d, e int32
	f = m.G0
	a = f - 16
	m.G0 = a
	c = 1000000
	d = base.I32_div_s(l1, c)
	*(*int64)(unsafe.Add(b, uint32(a))) = base.I64_extend_i32_s(d)
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = (l1 - d*c) * 1000
	e = Fn27774(m, a)
	b = m.M
	if e != 0 {
		*(*int32)(unsafe.Add(b, _consts[146])) = e
	} else {
	}
	m.G0 = a + 16
	return l1
}
func Fn19965(m *base.Module, l0 int32, l1 int32) int32 {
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
		k = Fn27780(m, 0, 1000, c+8)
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
func Fn19967(m *base.Module, l0 int32, l1 int32) int32 {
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
		k = Fn27780(m, 0, 1000, c+8)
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
	*(*int64)(unsafe.Add(a, uint32(l1))) = n*h + p + 210866760000000
	m.G0 = b + 16
	return 0
}
func Fn20052(m *base.Module, l0 int32) int32 {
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
	h = Fn19937(m, l0, 1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		c = h
		goto a
	}
	return 0
}
func Fn20055(m *base.Module, l0 int32) float64 {
	a := m.M
	var b, c int32
	var d, e float64
	var f int64
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if b&8 != 0 {
		d = *(*float64)(unsafe.Add(a, uint32(l0)))
		return d
	}
	if b&36 != 0 {
		f = *(*int64)(unsafe.Add(a, uint32(l0)))
		return base.F64_convert_i64_s(f)
	}
	if b&18 == 0 {
		return float64(0)
	}
	e = Fn19936(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return float64(0)
	}
	return e
}
func Fn20095(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var c, d, e, f, b, g, h, i int32
	c = l1 - 1
	d = Fn20092(m, l0, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
c:
	return
a:
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	b = f + c*40
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if g&144 == 0 {
		i = 4
		*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(i)
		*(*int64)(unsafe.Add(a, uint32(b))) = l2
		goto c
	}
	Fn19987(m, b, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return
}
func Fn20143(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, e, f, d int32
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		b = c
		for {
			e = int32(*(*uint16)(unsafe.Add(a, uint32(b)+152)))
			f = e&65532 | 2
			*(*uint16)(unsafe.Add(a, uint32(b)+152)) = uint16(f)
			d = *(*int32)(unsafe.Add(a, uint32(b)+8))
			if d != 0 {
				b = d
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn20182(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, h, f, g int32
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if c&512 != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		d = Fn28022(m, b)
		a = m.M
		if c&4 != 0 {
			e = b + d + 1
			h = Fn28022(m, e)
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
func Fn20217(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, i, j, c, k int32
	b = 0
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < b {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, _consts[212]))
	i = m.T0[h].(func(*base.Module, int32, int32) int32)(m, g, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	c = base.B2i32(i == 0)
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	k = m.G0
	m.G0 = k + 32
	return 0
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = b
	goto d
c:
	return 0
}
func Fn20229(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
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
func Fn20269(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn20352(m *base.Module, l0 int32, l1 int64) int32 {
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
func Fn20384(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn20524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, i int32
	_ = d
	if l3 == 0 {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if c != 122 {
		goto a
	}
	d = Fn20582(m, l0, 14129, l3)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if l1 == 45 {
		goto c
	}
	b = 52
d:
	f = Fn20523(m, l0, b, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	return f
a:
	h = Fn20487(m, l0, l1, l2, l3)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return h
	}
b:
	return 0
c:
	b = 51
	goto d
}
func Fn20543(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, i, j, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	if f&8 != 0 {
		goto a
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	h = g | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(h)
a:
	i = Fn20115(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	c = i
d:
	return c
b:
	c = b
	goto d
c:
	return 0
}
func Fn20549(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g int32
	_ = f
	c = *(*int32)(unsafe.Add(b, uint32(l0)+120))
	if c != 0 {
		goto b
	}
	a = l0
c:
	d = *(*int32)(unsafe.Add(b, uint32(a)+92))
	e = int32(1) << (uint(l1) % 32)
	if d&e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = int32(int64(d) | int64(e))
	if l1 != 1 {
		goto a
	}
	f = Fn20002(m, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
a:
	return
b:
	a = c
	goto c
d:
	return
}
func Fn20607(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, b, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if d == 0 {
		goto a
	}
b:
	return
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	b = e + l1*20
	f = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn20131(m, c, f, g)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 189
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(i)
		goto b
	}
	return
}
func Fn20608(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h int32
	c = l1 ^ -1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if d+e < 0 {
		Fn20684(m, b, l0, c)
		a = m.M
		f = m.ExcPending
		if f != 0 {
			return
		}
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(g+c<<2))) = h
	return
}
func Fn20653(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if d != 168 {
		goto a
	}
	b = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if b < 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = *(*int32)(unsafe.Add(a, uint32(e+b<<2)))
	if f < 0 {
		goto a
	}
	c = 1
c:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	h = c | g
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(h)
a:
	return 0
b:
	c = 2
	goto c
}
func Fn20654(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, e, f, g, h, d int32
	b = l2
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if e != 0 {
		Fn20131(m, c, b, l1)
		a = m.M
		f = m.ExcPending
		if f != 0 {
			return
		}
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	d = g + h*20
	*(*int32)(unsafe.Add(a, uint32(d-4))) = l1
	*(*uint8)(unsafe.Add(a, uint32(d-19))) = uint8(b)
	return
}
func Fn20698(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d, e int32
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(a))) = l1
	Fn20562(m, l0, 9272544, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if l2 == 0 {
		goto c
	}
b:
	m.G0 = a + 16
	return
a:
	return
c:
	Fn20562(m, l0, 9272691, 0)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20729(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, g, b, d, e, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+276))
	if f == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l1)+44))
		if g != 0 {
		} else {
			b = l1
			for {
				d = *(*int32)(unsafe.Add(a, uint32(b)+48))
				if d != 0 {
					b = d
					continue
				}
				break
				break
			}
			e = *(*int32)(unsafe.Add(a, uint32(b)+56))
			if e == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(e)+8))
				*(*int32)(unsafe.Add(a, uint32(c)+276)) = h
			}
		}
	}
	return
}
func Fn20761(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, d int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if e&1 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l1)+44))
		c = *(*int32)(unsafe.Add(a, uint32(b)+32))
		if c == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(b)+36))
			*(*int32)(unsafe.Add(a, uint32(c))) = d
			if d != 0 {
				*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		}
	}
	return 0
}
func Fn20865(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, b, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = int32(*(*int16)(unsafe.Add(a, uint32(c)+16)))
	if 0 <= d {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b = g
c:
	if b == 0 {
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if h == 0 {
		goto a
	}
	Fn20073(m, l0, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
a:
	return
b:
	e = Fn20083(m, l0, 0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		b = e
		goto c
	}
d:
	return
}
func Fn20867(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, f, g, h int32
	var i, c int64
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if e&8 != 0 {
		i = int64(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
		c = i
	} else {
		c = 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if f&144 != 0 {
		Fn19987(m, b, c)
		a = m.M
		g = m.ExcPending
		if g != 0 {
			return
		}
		return
	}
	h = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	return
}
func Fn20957(m *base.Module, l0 int32) {
	a := m.M
	var c, e, f, g, h, b, d, i int32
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
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto a
	}
	Fn20073(m, l0, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
a:
	return
b:
	f = Fn20083(m, l0, 0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		b = f
		goto c
	}
d:
	return
}
func Fn21102(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = m.G0
	m.G0 = b - 32
	c = m.G0
	if c < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(d)+160)) = l0 + 8
		e = Fn21078(m, l0)
		a = m.M
		f = m.ExcPending
		if f != 0 {
			return 0
		}
		g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(g)+160)) = 0
		h = m.G0
		m.G0 = h + 32
		return e
	}
}
func Fn21227(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn21343(m *base.Module, l0 int32) int32 {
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
func Fn21355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn21356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn21359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, c, j int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+52))
	h = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, l1, l2, l3, l4)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	c = h
d:
	j = m.G0
	m.G0 = j + 32
	return c
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = 48
	goto d
c:
	return 0
}
func Fn21361(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[213]))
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
func Fn21371(m *base.Module, l0 int32, l1 int32) {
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
func Fn21376(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, g, d, e, h, i, f int32
	_ = h
	c = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	if c != 0 {
		goto a
	}
b:
	return
a:
	b = c
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if d != 14583 {
		goto d
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f != 0 {
		b = f
		goto c
	}
	goto b
d:
	e = 0
	h = m.T0[d].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, l0, 259, e, e)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto e
	}
	return
}
func Fn21384(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, h, f, g, d int32
	b = 0
	if l0 == b {
		d = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if e == 0 {
		d = b
		goto a
	}
	c = e
c:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if f&7 == 0 {
		goto d
	}
b:
	d = int32(uint32(f&4) >> 2)
a:
	return d
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g != 0 {
		c = g
		goto c
	}
	goto b
	goto b
}
func Fn21393(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn21400(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f int32
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if c == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if b == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(b)))
			if d != -1059136595 {
			} else {
				e = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
				if uint32(e) < uint32(c) {
				} else {
					f = c - 1
					*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(f)
				}
			}
		}
	}
	return
}
func Fn21450(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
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
			Fn22200(m, h)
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
func Fn21455(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn21480(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn21498(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, c, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if int32(uint32(d)>>(uint(l1)%32))&1 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+48))
	m.T0[c].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, 2, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
a:
	return
b:
	return
c:
	return
}
func Fn21541(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, e, c, f int32
	if l0 != 0 {
		goto b
	}
a:
	return 0
b:
	a = 23799168
c:
	d = *(*int32)(unsafe.Add(b, uint32(a+4)))
	if d != l0 {
		goto d
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(a+12))))
	if e&1 == 0 {
		return a
	}
d:
	c = a + 16
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if f != 0 {
		a = c
		goto c
	}
	goto a
	goto a
}
func Fn21554(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	h := m.M
	var e, a, b, f, c, d, g int32
	if l1 == 0 {
		e = base.I32_rem_u_s(int32(5381), l2)
		return e
	}
	a = l0
	b = 5381
	for {
		f = int32(*(*int8)(unsafe.Add(h, uint32(a))))
		c = f ^ b*33
		d = a + 1
		if uint32(d) < uint32(l0+l1) {
			a = d
			b = c
			continue
		}
		break
		break
	}
	g = base.I32_rem_u_s(c, l2)
	return g
}
func Fn21566(m *base.Module, l0 int32) {
	a := m.M
	var b, d, c, g, e, h, i, f int32
	b = l0 + 1956
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d != 0 {
		goto a
	}
b:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	return
a:
	c = d
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = *(*int32)(unsafe.Add(a, _consts[213]))
	m.T0[h].(func(*base.Module, int32))(m, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	if e != 0 {
		c = e
		goto c
	}
	goto b
d:
	return
}
func Fn21617(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, d, h, e, c, i, j int32
	var f int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	d = 4096
	h = g | d
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(h)
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(e)
	c = b + 32
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	j = i & 252
	*(*uint8)(unsafe.Add(a, uint32(b)+66)) = uint8(j)
	return 0
}
func Fn21651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, e, b, f, d, g, h int32
	if l2 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if c != 0 {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	b = Fn27962(m, e, 8992232)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = b
	if b != 0 {
		d = b
		goto a
	}
	return -1
b:
	return -2
a:
	g = Fn27972(m, l0, l1, l2, d)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
c:
	return 0
}
func Fn21667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, j, k, l, p, u, v, w, q, n, o, d, r, e, f int32
	var g, x, y, z, s, h, t, i int32
	b = 0
	if l0 == b {
		i = b
		goto a
	}
	if l0 == 0 {
		goto d
	}
	if l1 == 0 {
		goto d
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l2 == 0 {
		goto e
	}
	if c == 0 {
		goto f
	}
	j = l0 + 1
	k = l1
	l = l2
	p = c
g:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[214]))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[214]))))
	if u != w {
		goto h
	}
	q = 1
	n = k + q
	o = l - q
	d = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if d == 0 {
		e = n
		f = d
		g = o
		goto b
	}
	r = 1
	if l != r {
		j = j + r
		k = n
		l = o
		p = d
		goto g
	}
	e = n
	f = d
	g = o
b:
	if g == 0 {
		goto i
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[214]))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[214]))))
	h = base.B2i32(x == z)
c:
	if h == 0 {
		i = b
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l2))))
	if 59 < uint32(t) {
		i = b
		goto a
	}
	i = base.I32_wrap_i64(int64(base.Ui64(int64(576460756598400513)) >> (uint(base.I64_extend_i32_u(t)) % 64)))
a:
	return i & 1
d:
	s = 0
	h = base.B2i32(l0|l1 == s) & base.B2i32(l2 != s)
	goto c
e:
	e = l1
	f = c
	g = l2
	goto b
f:
	e = l1
	f = c
	g = l2
	goto b
h:
	h = 0
	goto c
i:
	h = 1
	goto c
}
func Fn21680(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, c, h, d int32
	e = l0
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(f) < uint32(g) {
		b = *(*int32)(unsafe.Add(a, uint32(l1)))
		c = 1
		*(*int32)(unsafe.Add(a, uint32(l1))) = b + c
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(e)
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h + c
		d = 0
	} else {
		d = 1
	}
	return d
}
func Fn21708(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)+444))
		if c == 0 {
		} else {
			d = c - 1
			*(*int32)(unsafe.Add(a, uint32(b)+444)) = d
			if d != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	return
}
func Fn21742(m *base.Module, l0 int32) {
	a := m.M
	var c, b, e, f, g, d, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if c != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = 0
	Fn21972(m, l0+288)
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
	f = *(*int32)(unsafe.Add(a, _consts[213]))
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
func Fn21754(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(a, _consts[213]))
	m.T0[e].(func(*base.Module, int32))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto d
	}
a:
	return
b:
	d = c - 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if d != 0 {
		goto a
	}
	goto c
d:
	return
}
func Fn21769(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, d, c, e, i, b, j, k, l, n, o, f, p int32
	var q, r, g, s, t int64
	_ = n
	h = m.G0
	d = 16
	c = h - d
	m.G0 = c
	e = l0 + 1056
	i = m.G0
	b = i - 32
	m.G0 = b
	j = Fn27772(m, 24459136, b+d)
	a = m.M
	if j == 0 {
		q = *(*int64)(unsafe.Add(a, uint32(b)+16))
		k = *(*int32)(unsafe.Add(a, uint32(b)+24))
		l = base.I32_div_s(k, int32(1000))
		g = q
		f = l
	} else {
		n = Fn27771(m, b)
		a = m.M
		r = *(*int64)(unsafe.Add(a, uint32(b)))
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		g = r
		f = o
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(e))) = g
	m.G0 = b + 32
	s = *(*int64)(unsafe.Add(a, uint32(l0)+1064))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l0)+1056))
	*(*int64)(unsafe.Add(a, uint32(c))) = t
	Fn21768(m, l0, l1, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		return
	}
	m.G0 = c + 16
	return
}
func Fn21789(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = m.G0
	m.G0 = b - 32
	c = m.G0
	if c < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e = *(*int32)(unsafe.Add(a, _consts[213]))
	m.T0[e].(func(*base.Module, int32))(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	g = *(*int32)(unsafe.Add(a, _consts[213]))
	m.T0[g].(func(*base.Module, int32))(m, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = m.G0
	m.G0 = i + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn21793(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = m.G0
	m.G0 = b - 32
	c = m.G0
	if c < 0 {
		goto c
	}
	if l0 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto a
	}
	Fn21694(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(a, _consts[213]))
	m.T0[f].(func(*base.Module, int32))(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = m.G0
	m.G0 = h + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn21851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, a, c, e, f, g, h int32
	d = m.G0
	a = d - 16
	m.G0 = a
	c = Fn21902(m, l0, l1, l2, l3, a+15)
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
func Fn21854(m *base.Module, l0 int32) int32 {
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
	q = Fn21849(m, l0)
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
func Fn21863(m *base.Module) int32 {
	b := m.M
	var c, a, d, e int32
	c = *(*int32)(unsafe.Add(b, _consts[215]))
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
func Fn21884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, c, j int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+16))
	h = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b, l2, l3, l4)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	c = h
d:
	j = m.G0
	m.G0 = j + 32
	return c
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = 23
	goto d
c:
	return 0
}
func Fn21924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b, c, e, f, d int32
	a = 0
	if l2 == a {
		goto a
	}
	b = Fn28022(m, l2)
	if 8000000 < uint32(b) {
		d = 43
		goto b
	}
	c = b
c:
	e = Fn21985(m, l0+780, l1&255, l2, c)
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	d = e
b:
	return d
a:
	c = a
	goto c
d:
	return 0
}
func Fn21929(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b, c, d, e, f, g, h, i, j int32
	_, _ = f, h
	a = Fn15082(m)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	c = Fn15089(m, a, 23440444)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	f = Fn15090(m, a, l1, l2)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn15092(m, a, l0, 0)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15083(m, a)
	j = m.ExcPending
	if j == 0 {
		return 0
	}
a:
	return 0
b:
	return 27
c:
	Fn15083(m, a)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return 2
}
func Fn21936(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = l0
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, _consts[213]))
	m.T0[e].(func(*base.Module, int32))(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	g = *(*int32)(unsafe.Add(a, _consts[213]))
	m.T0[g].(func(*base.Module, int32))(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		b = c
		goto d
	}
	goto c
a:
	return
}
func Fn21960(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	*(*int32)(unsafe.Add(a, uint32(l0)+1896)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+1900)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2075)))
	if f == 4 {
		b = 65536
	} else {
		b = 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = e&-65537 | b
	return
}
func Fn21974(m *base.Module, l0 int32, l1 int32) {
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
func Fn21988(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d, e, f int32
	var g, h, i, j int64
	c = 0
	if l0 == c {
		return 0
	}
	a = l0
	d = c
	for {
		g = *(*int64)(unsafe.Add(b, uint32(a)+32))
		h = *(*int64)(unsafe.Add(b, uint32(a)+24))
		i = *(*int64)(unsafe.Add(b, uint32(a)+16))
		j = *(*int64)(unsafe.Add(b, uint32(a)+8))
		e = base.I32_wrap_i64(base.I64_popcnt(g)) + (base.I32_wrap_i64(base.I64_popcnt(h)) + (base.I32_wrap_i64(base.I64_popcnt(i)) + (d + base.I32_wrap_i64(base.I64_popcnt(j)))))
		f = *(*int32)(unsafe.Add(b, uint32(a)))
		if f != 0 {
			a = f
			d = e
			continue
		}
		break
		break
	}
	return e
}
func Fn22022(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = m.G0
	m.G0 = b - 32
	c = m.G0
	if c < 0 {
		goto b
	}
	Fn21339(m, l2+96)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn21339(m, l2+128)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[213]))
	m.T0[f].(func(*base.Module, int32))(m, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = m.G0
	m.G0 = h + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn22035(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	u = Fn17695(m, l0, c+4)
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
	Fn17693(m, b, h, q)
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
	Fn17693(m, b, i, 1)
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
func Fn22064(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = m.G0
	m.G0 = b - 32
	c = m.G0
	if c < 0 {
		goto b
	}
	if l2 != 0 {
		goto c
	}
d:
	i = m.G0
	m.G0 = i + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+272))
	Fn21936(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn21972(m, l2+276)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[213]))
	m.T0[g].(func(*base.Module, int32))(m, l2)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto d
	}
a:
	return
}
func Fn22085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, e, c, d, b int32
	a = 0
	if l1 < a {
		b = a
	} else {
		if l2 != 0 {
			b = a
		} else {
			if l3 == 0 {
				b = a
			} else {
				e = Fn28022(m, l3)
				c = e & 2147483647
				if l1 <= c {
					b = a
				} else {
					d = c + 1
					if d != 0 {
						base.MemoryCopy(m, l0, l3, d)
					} else {
					}
					b = c
				}
			}
		}
	}
	return b
}
func Fn22149(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn22198(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, s, b, g, t, u, h, i, n, v, o, p, q, j, k, w int32
	var l, r, d, e int32
	var f int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = m.G0
	b = s - 32
	m.G0 = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if g != 0 {
		goto b
	}
c:
	u = Fn28014(m, c, base.I32_extend8_s(g))
	a = m.M
	d = u
a:
	m.G0 = b + 32
	e = d - c
	if e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e
	return 2
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	h = l2 + 1
	i = g
f:
	n = b + int32(uint32(i)>>3)&28
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = int32(int64(v) | int64(o<<(uint(i)%32)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if p != 0 {
		h = h + o
		i = p
		goto f
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if q == 0 {
		d = c
		goto a
	}
	j = c
	k = q
g:
	w = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(k)>>3)&28)))
	if int32(uint32(w)>>(uint(k)%32))&1 != 0 {
		d = j
		goto a
	}
	l = j + 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if r != 0 {
		j = l
		k = r
		goto g
	}
	d = l
	goto a
b:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if t != 0 {
		goto e
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + c
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e
	return 0
}
func Fn22213(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	cn = *(*int32)(unsafe.Add(a, uint32((cm^F)&255<<2)+uint32(_consts[216])))
	Q = cn ^ int32(uint32(F)>>8)
	if l == 1 {
		n = Q
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	a6 = 2
	cp = *(*int32)(unsafe.Add(a, uint32((co^Q)&255<<(uint(a6)%32))+uint32(_consts[216])))
	R = cp ^ int32(uint32(Q)>>8)
	if l == a6 {
		n = R
		goto a
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	cr = *(*int32)(unsafe.Add(a, uint32((cq^R)&255<<2)+uint32(_consts[216])))
	S = cr ^ int32(uint32(R)>>8)
	if l == 3 {
		n = S
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	ct = *(*int32)(unsafe.Add(a, uint32((cs^S)&255<<2)+uint32(_consts[216])))
	T = ct ^ int32(uint32(S)>>8)
	if l == 4 {
		n = T
		goto a
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	cv = *(*int32)(unsafe.Add(a, uint32((cu^T)&255<<2)+uint32(_consts[216])))
	U = cv ^ int32(uint32(T)>>8)
	if l == 5 {
		n = U
		goto a
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	cx = *(*int32)(unsafe.Add(a, uint32((cw^U)&255<<2)+uint32(_consts[216])))
	V = cx ^ int32(uint32(U)>>8)
	if l == 6 {
		n = V
		goto a
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(k)+6)))
	cz = *(*int32)(unsafe.Add(a, uint32((cy^V)&255<<2)+uint32(_consts[216])))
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
	bb = *(*int32)(unsafe.Add(a, uint32((ba^y)&255<<2)+uint32(_consts[216])))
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
	bd = *(*int32)(unsafe.Add(a, uint32((bc^G)&255<<(uint(H)%32))+uint32(_consts[216])))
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
	bf = *(*int32)(unsafe.Add(a, uint32((be^I)&255<<2)+uint32(_consts[216])))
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
	bh = *(*int32)(unsafe.Add(a, uint32((bg^J)&255<<2)+uint32(_consts[216])))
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
	bj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(t)%32))&e)+uint32(_consts[217])))
	u = 14
	bk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(u)%32))&e)+uint32(_consts[218])))
	v = 6
	bl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(v)%32))&e)+uint32(_consts[219])))
	w = 255
	x = 2
	bm = *(*int32)(unsafe.Add(a, uint32(z&w<<(uint(x)%32))+uint32(_consts[220])))
	ap = bj ^ (bk ^ (bl ^ bm))
	bn = *(*int32)(unsafe.Add(a, uint32(p+16)))
	A = bn ^ an
	bo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(t)%32))&e)+uint32(_consts[217])))
	bp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(u)%32))&e)+uint32(_consts[218])))
	bq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(v)%32))&e)+uint32(_consts[219])))
	br = *(*int32)(unsafe.Add(a, uint32(A&w<<(uint(x)%32))+uint32(_consts[220])))
	aq = bo ^ (bp ^ (bq ^ br))
	bs = *(*int32)(unsafe.Add(a, uint32(p+12)))
	B = bs ^ am
	bt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(t)%32))&e)+uint32(_consts[217])))
	bu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(u)%32))&e)+uint32(_consts[218])))
	bv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(v)%32))&e)+uint32(_consts[219])))
	bw = *(*int32)(unsafe.Add(a, uint32(B&w<<(uint(x)%32))+uint32(_consts[220])))
	ar = bt ^ (bu ^ (bv ^ bw))
	bx = *(*int32)(unsafe.Add(a, uint32(p+8)))
	C = bx ^ ak
	by = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(t)%32))&e)+uint32(_consts[217])))
	bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(u)%32))&e)+uint32(_consts[218])))
	bA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(v)%32))&e)+uint32(_consts[219])))
	bB = *(*int32)(unsafe.Add(a, uint32(C&w<<(uint(x)%32))+uint32(_consts[220])))
	as = by ^ (bz ^ (bA ^ bB))
	bC = *(*int32)(unsafe.Add(a, uint32(p+4)))
	D = bC ^ al
	bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(t)%32))&e)+uint32(_consts[217])))
	bE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(u)%32))&e)+uint32(_consts[218])))
	bF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(v)%32))&e)+uint32(_consts[219])))
	bG = *(*int32)(unsafe.Add(a, uint32(D&w<<(uint(x)%32))+uint32(_consts[220])))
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
	bM = *(*int32)(unsafe.Add(a, uint32(aB&c<<(uint(d)%32))+uint32(_consts[216])))
	aC = int32(uint32(aB)>>(uint(b)%32)) ^ bM
	bN = *(*int32)(unsafe.Add(a, uint32(aC&c<<(uint(d)%32))+uint32(_consts[216])))
	aD = int32(uint32(aC)>>(uint(b)%32)) ^ bN
	bO = *(*int32)(unsafe.Add(a, uint32(aD&c<<(uint(d)%32))+uint32(_consts[216])))
	aE = int32(uint32(aD)>>(uint(b)%32)) ^ bO
	bP = *(*int32)(unsafe.Add(a, uint32(aE&c<<(uint(d)%32))+uint32(_consts[216])))
	aF = bK ^ (bP ^ ay) ^ int32(uint32(aE)>>(uint(b)%32))
	bQ = *(*int32)(unsafe.Add(a, uint32(aF&c<<(uint(d)%32))+uint32(_consts[216])))
	aG = int32(uint32(aF)>>(uint(b)%32)) ^ bQ
	bR = *(*int32)(unsafe.Add(a, uint32(aG&c<<(uint(d)%32))+uint32(_consts[216])))
	aH = int32(uint32(aG)>>(uint(b)%32)) ^ bR
	bS = *(*int32)(unsafe.Add(a, uint32(aH&c<<(uint(d)%32))+uint32(_consts[216])))
	aI = int32(uint32(aH)>>(uint(b)%32)) ^ bS
	bT = *(*int32)(unsafe.Add(a, uint32(aI&c<<(uint(d)%32))+uint32(_consts[216])))
	aJ = bJ ^ (bT ^ ax) ^ int32(uint32(aI)>>(uint(b)%32))
	bU = *(*int32)(unsafe.Add(a, uint32(aJ&c<<(uint(d)%32))+uint32(_consts[216])))
	aK = int32(uint32(aJ)>>(uint(b)%32)) ^ bU
	bV = *(*int32)(unsafe.Add(a, uint32(aK&c<<(uint(d)%32))+uint32(_consts[216])))
	aL = int32(uint32(aK)>>(uint(b)%32)) ^ bV
	bW = *(*int32)(unsafe.Add(a, uint32(aL&c<<(uint(d)%32))+uint32(_consts[216])))
	aM = int32(uint32(aL)>>(uint(b)%32)) ^ bW
	bX = *(*int32)(unsafe.Add(a, uint32(aM&c<<(uint(d)%32))+uint32(_consts[216])))
	aN = bI ^ (bX ^ az) ^ int32(uint32(aM)>>(uint(b)%32))
	bY = *(*int32)(unsafe.Add(a, uint32(aN&c<<(uint(d)%32))+uint32(_consts[216])))
	aO = int32(uint32(aN)>>(uint(b)%32)) ^ bY
	bZ = *(*int32)(unsafe.Add(a, uint32(aO&c<<(uint(d)%32))+uint32(_consts[216])))
	aP = int32(uint32(aO)>>(uint(b)%32)) ^ bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(aP&c<<(uint(d)%32))+uint32(_consts[216])))
	aQ = int32(uint32(aP)>>(uint(b)%32)) ^ b0
	b1 = *(*int32)(unsafe.Add(a, uint32(aQ&c<<(uint(d)%32))+uint32(_consts[216])))
	aR = bH ^ (b1 ^ aA) ^ int32(uint32(aQ)>>(uint(b)%32))
	b2 = *(*int32)(unsafe.Add(a, uint32(aR&c<<(uint(d)%32))+uint32(_consts[216])))
	aS = int32(uint32(aR)>>(uint(b)%32)) ^ b2
	b3 = *(*int32)(unsafe.Add(a, uint32(aS&c<<(uint(d)%32))+uint32(_consts[216])))
	aT = int32(uint32(aS)>>(uint(b)%32)) ^ b3
	b4 = *(*int32)(unsafe.Add(a, uint32(aT&c<<(uint(d)%32))+uint32(_consts[216])))
	aU = int32(uint32(aT)>>(uint(b)%32)) ^ b4
	b5 = *(*int32)(unsafe.Add(a, uint32(aU&c<<(uint(d)%32))+uint32(_consts[216])))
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
	b7 = *(*int32)(unsafe.Add(a, uint32((b6^O)&j<<(uint(i)%32))+uint32(_consts[216])))
	g = 8
	aW = b7 ^ int32(uint32(O)>>(uint(g)%32))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	b9 = *(*int32)(unsafe.Add(a, uint32((b8^aW)&j<<(uint(i)%32))+uint32(_consts[216])))
	aX = int32(uint32(aW)>>(uint(g)%32)) ^ b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(f+i))))
	cb = *(*int32)(unsafe.Add(a, uint32((ca^aX)&j<<(uint(i)%32))+uint32(_consts[216])))
	aY = int32(uint32(aX)>>(uint(g)%32)) ^ cb
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	cd = *(*int32)(unsafe.Add(a, uint32((cc^aY)&j<<(uint(i)%32))+uint32(_consts[216])))
	aZ = int32(uint32(aY)>>(uint(g)%32)) ^ cd
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	cf = *(*int32)(unsafe.Add(a, uint32((ce^aZ)&j<<(uint(i)%32))+uint32(_consts[216])))
	a0 = int32(uint32(aZ)>>(uint(g)%32)) ^ cf
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	ch = *(*int32)(unsafe.Add(a, uint32((cg^a0)&j<<(uint(i)%32))+uint32(_consts[216])))
	a1 = int32(uint32(a0)>>(uint(g)%32)) ^ ch
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	cj = *(*int32)(unsafe.Add(a, uint32((ci^a1)&j<<(uint(i)%32))+uint32(_consts[216])))
	a2 = int32(uint32(a1)>>(uint(g)%32)) ^ cj
	a3 = 7
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(f+a3))))
	cl = *(*int32)(unsafe.Add(a, uint32((ck^a2)&j<<(uint(i)%32))+uint32(_consts[216])))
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
func Fn22216(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d int32
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	a = *(*int32)(unsafe.Add(b, uint32(l1)))
	if a == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	Fn22217(m, l0, a, 65535, -1)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	base.MemoryFill(m, a, int32(0), int32(276))
	Fn22247(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn22221(m *base.Module, l0 int32) int32 {
	var a float64
	var b, c int32
	a = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), base.F64_convert_i32_s(l0)), float64(0.5)))
	if base.F64_ge(a, float64(-2.147483648e+09)) != 0 {
		b = base.I32_trunc_sat_f64_s(a)
	} else {
		b = 0
	}
	if base.F64_le(a, float64(2.147483647e+09)) != 0 {
		c = b
	} else {
		c = 0
	}
	return c
}
func Fn22234(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if b == 0 {
		goto a
	}
	m.T0[b].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
d:
	g = m.G0
	m.G0 = g + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn22235(m, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto d
	}
c:
	return
}
func Fn22247(m *base.Module, l0 int32, l1 int32) {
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
	Fn28045(m, l1)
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
func Fn22249(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, b, h, d int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if c != 0 {
		goto c
	}
	g = Fn28044(m, l1)
	a = m.M
	b = g
d:
	if b != 0 {
		d = b
		goto a
	}
	Fn22232(m, l0, 8397365)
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
func Fn22250(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if b == 0 {
		goto a
	}
	f = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	c = f
d:
	i = m.G0
	m.G0 = i + 32
	return c
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = Fn28044(m, l1)
	a = m.M
	c = h
	goto d
c:
	return 0
}
func Fn22256(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d int32
	if l0 != 0 {
		goto a
	}
b:
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = l1
	if l2 != 0 {
		goto c
	}
	b = 14871
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = 0
	goto b
c:
	b = l2
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = 0
	Fn22234(m, l0, 8803075)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		goto f
	}
	return
}
func Fn22469(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k int32
	b = m.G0
	m.G0 = b - 32
	c = m.G0
	if c < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.T0[i].(func(*base.Module, int32))(m, l0)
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
func Fn22473(m *base.Module, l0 int32) {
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
func Fn22735(m *base.Module, l0 int32) {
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
	g = *(*int32)(unsafe.Add(b, _consts[153]))
	h = Fn27967(m, g, 9315432, a)
	b = m.M
	i = m.ExcPending
	if i == 0 {
		m.G0 = a + 224
		return
	}
a:
	return
}
func Fn22856(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23884756
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
func Fn22878(m *base.Module, l0 int32, l1 int32) {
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
func Fn22882(m *base.Module, l0 int32, l1 int32) {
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
func Fn22913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn22936(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, g, h, c, i, j, k, d, l, e int32
	var n, o int64
	b = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+160))
	n = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int64)(m, l0, l1+1, b, b, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+160))
	o = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32) int64)(m, l0, l1, c, c, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l <= d {
		goto b
	}
	e = d
c:
	return e
a:
	return 0
b:
	e = base.I32_wrap_i64(n - o)
	goto c
}
func Fn22940(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, i, c, d, e, f, g, j, h int32
	b = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i <= b {
		goto a
	}
	h = b
b:
	return h
a:
	c = int32(*(*int8)(unsafe.Add(a, uint32(l0)+123)))
	if c != 0 {
		goto c
	}
d:
	g = 12
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	h = j
	goto b
c:
	d = int32(*(*int8)(unsafe.Add(a, uint32(l0)+102)))
	e = 0
	if e < d {
		goto f
	}
	f = e
g:
	if f < c {
		g = 96
		goto e
	}
	goto d
f:
	f = d
	goto g
}
func Fn22953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, p, q, r, s, t, e, f, g, h, u, v, i, j, b int32
	var w, x, k, l, c, y, n int32
	if l0 != l1 {
		goto d
	}
e:
	e = 12
	f = l0 + e
	g = l1 + e
	h = 9357320
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	switch u {
	case 0:
		b = h
		goto a
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return n
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = 4
	p = *(*int32)(unsafe.Add(a, uint32(o-d)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(r-d)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if q != t {
		n = 0
		goto c
	}
	goto e
i:
	n = base.B2i32(y == 0)
	goto c
b:
	y = Fn28015(m, b, c)
	a = m.M
	goto i
j:
	c = l0 + 31
	goto b
a:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	switch w {
	case 0:
		c = h
		goto b
	case 1:
		goto j
	case 2:
		goto k
	default:
		goto h
	}
f:
	b = l1 + 31
	goto a
g:
	v = *(*int32)(unsafe.Add(a, uint32(g)+28))
	i = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if i != 0 {
		goto l
	}
	j = 9357320
m:
	b = j
	goto a
l:
	j = i
	goto m
k:
	x = *(*int32)(unsafe.Add(a, uint32(f)+28))
	k = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if k != 0 {
		goto n
	}
	l = 9357320
o:
	c = l
	goto b
n:
	l = k
	goto o
}
func Fn22981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, i, j, k, c int32
	b = 0
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d <= b {
		goto b
	}
	c = b
c:
	return c
b:
	e = Fn23000(m, l0, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn22975(m, l0, base.F64_convert_i32_s(l1+25), 1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn23000(m, l0, g, l2)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l2)))
		c = base.B2i32(e == i) & base.B2i32(k <= 0)
		goto c
	}
a:
	return 0
}
func Fn23055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn23056(m, l0, b, l2, l3)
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
func Fn23066(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, b, g, h, i, j, k int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = m.T0[f].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
b:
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
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+68))
	m.T0[i].(func(*base.Module, int32, int32))(m, l0, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23069(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, b, g, h, i, j, k int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b = m.T0[f].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
b:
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
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+80))
	m.T0[i].(func(*base.Module, int32, int32))(m, l0, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23158(m *base.Module, l0 int32, l1 float64) {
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
	Fn23113(m, l0, b+12)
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
func Fn23162(m *base.Module, l0 int32, l1 int32) {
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
	Fn23113(m, l0, b+12)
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
func Fn23170(m *base.Module, l0 int32, l1 int32) {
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
	Fn23113(m, l0, b+12)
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
func Fn23173(m *base.Module, l0 int32, l1 int32) {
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
	Fn23113(m, l0, b+12)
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
func Fn23174(m *base.Module, l0 int32, l1 int32) {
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
	Fn23113(m, l0, b+12)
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
func Fn23241(m *base.Module, l0 int32) int32 {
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
	return l0
}
func Fn23246(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f int32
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
		goto a
	}
	e = Fn23245(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return e
	}
a:
	return 0
}
func Fn23266(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23897580
	b = Fn25592(m, l0+4)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn25592(m, l0+40)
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
	Fn25597(m, b, l1+4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn25597(m, d, l1+40)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23290(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23897712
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
func Fn23302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	switch c {
	case 0:
		b = 1
		goto a
	case 1:
		goto b
	case 2:
		goto c
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return b
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = base.B2i32(f == l1)
	goto a
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	return base.B2i32(d == l1) & base.B2i32(e == l2)
}
func Fn23305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, d, e, f, g, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l1 != d {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if e != 0 {
		goto c
	}
b:
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(g)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + l2
a:
	return
c:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if f != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23306(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, c, e int32
	if l1 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		d = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if d == -1 {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(b)+8))
			if c == -1 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1 + c
				e = *(*int32)(unsafe.Add(a, uint32(b)+12))
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + l1
			}
		}
	}
	return
}
func Fn23365(m *base.Module) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[221]))
	if b != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[221])) = 0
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
func Fn23370(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, h, i, j, d, k, a int32
	var e, f, g int64
	c = 0
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c < h {
		a = c
		goto a
	}
	i = Fn22890(m, l0, 19, l1)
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
func Fn23381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	h := m.M
	var b, e, a, f, g, c, d int32
	b = 0
	e = *(*int32)(unsafe.Add(h, uint32(l2)))
	if e <= b {
		goto a
	}
	d = b
b:
	return d
a:
	a = l1 + 78
	if a&3 != 0 {
		goto c
	}
	f = base.I32_rem_s(a, int32(100))
	if f != 0 {
		goto d
	}
	g = base.I32_rem_s(a, int32(400))
	if g != 0 {
		goto e
	}
	c = 366
f:
	d = c
	goto b
c:
	return 365
d:
	return 366
e:
	c = 365
	goto f
}
func Fn23395(m *base.Module) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[222]))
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
		*(*int32)(unsafe.Add(a, _consts[222])) = 0
		goto c
	}
	return 0
}
func Fn23400(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, d, h, i, e, j, c int32
	b = 1
	f = int32(*(*int8)(unsafe.Add(a, uint32(l0+101))))
	g = int32(*(*int8)(unsafe.Add(a, uint32(l0+119))))
	if g < f {
		goto b
	}
	d = 19
c:
	if d == 19 {
		goto d
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(l0)+101)))
	if i <= 0 {
		c = b
		goto a
	}
	e = 8
e:
	j = *(*int32)(unsafe.Add(a, uint32(e+l0)))
	c = j
a:
	return c
b:
	d = b
	goto c
d:
	h = int32(*(*int8)(unsafe.Add(a, uint32(l0)+119)))
	if h <= 0 {
		c = b
		goto a
	}
	e = 80
	goto e
}
func Fn23445(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e, f, g, h int32
	d = m.G0
	b = d - 16
	m.G0 = b
	c = Fn25472(m, 256)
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
	f = Fn23320(m, c, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 23904192
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn23443(m, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23457(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23904484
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
func Fn23467(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j int32
	_, _, _, _ = b, d, f, h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23904536
	b = Fn26714(m, l0+196)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn26714(m, l0+132)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn26714(m, l0+68)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn26714(m, l0+4)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn24939(m, l0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
}
func Fn23478(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, e, w, h, x, i, j, y, k, c, p, d, b, l, q, z int32
	var r, A, n, B, C, s, t, o, D, f, g, u int32
	v = m.G0
	e = v - 16
	m.G0 = e
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if 32 <= uint32(w) {
		goto e
	}
	u = 0
f:
	m.G0 = e + 16
	return u
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if i < h {
		goto g
	}
	j = i >> 5
h:
	if uint32(j) <= uint32(h) {
		d = 65535
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i&2 != 0 {
		goto i
	}
	k = y
j:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(k+0))))
	if c&63488 != 55296 {
		d = c
		goto a
	}
	if c&1024 == 0 {
		goto k
	}
	d = c
a:
	b = d
l:
	l = e + 12
	q = -1
	if l == 0 {
		f = q
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 0 < z {
		f = q
		goto b
	}
	if 1114112 <= uint32(b) {
		goto m
	}
	if uint32(b) <= 55295 {
		n = int32(uint32(b)>>4)&268435454 + 24185200
		goto d
	}
	if uint32(b) < 56320 {
		goto n
	}
	r = 0
o:
	if uint32(b) <= 65535 {
		n = int32(uint32(b)>>4)&268435454 + r + 24185200
		goto d
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[26]))))
	n = int32(uint32(b)>>4)&126 + A<<1 + 24185200
d:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B<<3+b&31<<1)+uint32(_consts[27]))))
	s = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[223])))
	t = s & 1023
	o = s & 4095
	if uint32(o) < 1024 {
		f = t
		goto b
	}
	if uint32(o) < 2048 {
		goto p
	}
	if uint32(o) < 3072 {
		goto q
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[224]))))
	f = D
b:
	g = f
c:
	u = base.B2i32(g != 19)
	goto f
g:
	j = x
	goto h
i:
	k = l0 + 6
	goto j
k:
	if 1 == j {
		d = c
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(k+2))))
	if p&64512 != 56320 {
		d = c
		goto a
	}
	b = c<<10 + p - 56613888
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	g = -1
	goto c
n:
	r = 640
	goto o
p:
	g = 0
	goto c
q:
	g = 1
	goto c
}
func Fn23479(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	_, _, _, _ = b, d, f, h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23904832
	b = Fn26020(m, l0+212)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn26020(m, l0+144)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23904972
	f = Fn26020(m, l0+72)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn26020(m, l0+4)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return l0
	}
a:
	return 0
}
func Fn23480(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j int32
	_, _, _, _ = b, d, f, h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23904832
	b = Fn26020(m, l0+212)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn26020(m, l0+144)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23904972
	f = Fn26020(m, l0+72)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn26020(m, l0+4)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn24939(m, l0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
}
func Fn23509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, g, h, b, c, d int32
	var e int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23907588
	f = Fn23246(m, l0+8, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = l2
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < h {
	} else {
		b = 0
		e = int64(*(*uint32)(unsafe.Add(a, uint32(f)+24)))
		if uint64(e) < 6 {
			c = base.I32_wrap_i64(int64(base.Ui64(int64(1099511693568)) >> (uint(e<<3) % 64)))
		} else {
			c = b
		}
		if c&1 != 0 {
			d = l2
		} else {
			d = b
		}
		if d != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l3))) = 1
		}
	}
	return
}
func Fn23548(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, b, d, i, e, j, k, l, f, g int32
	c = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c < h {
		g = c
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+108))
		d = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		i = *(*int32)(unsafe.Add(a, uint32(d)+4))
		if i <= b {
			g = c
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+108)) = b + 1
			e = 0
			if b < e {
				f = e
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(d)+4))
				if j <= b {
					f = e
				} else {
					k = *(*int32)(unsafe.Add(a, uint32(d)+12))
					l = *(*int32)(unsafe.Add(a, uint32(k+b<<2)))
					f = l
				}
			}
			g = f
		}
	}
	return g
}
func Fn23551(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23907980
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if b != 0 {
		goto b
	}
c:
	h = Fn26944(m, l0)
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
func Fn23554(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23908032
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
func Fn23570(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, c, g, d, h, e, i, j int32
	_ = i
	b = Fn25472(m, 360)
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
	c = Fn23266(m, b, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 23908588
	d = 80
	Fn23649(m, c+d, l0+d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 320
	i = Fn25595(m, c+e, l0+e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23596(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23910404
	return l0
}
func Fn23628(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, l, n, c, d, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
		if h&1 != 0 {
			b = 0
		} else {
			b = 3
		}
		return b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	c = n & 1
	if c != 0 {
		d = 0
	} else {
		d = 3
	}
	if c != 0 {
		e = 1
	} else {
		e = 2
	}
	if k != 0 {
		f = d
	} else {
		f = e
	}
	return f
}
func Fn23645(m *base.Module) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, _consts[225]))
	if b == 2 {
		goto b
	}
	c = Fn26563(m, 25706408)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	Fn23642(m, 25705672)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[226])) = 0
	Fn26564(m, 25706408)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	return 25705672
a:
	return 0
}
func Fn23699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c <= 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.T0[e].(func(*base.Module, int32, int32, int32, int32))(m, b, l1, l2, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn23709(m, l2+148, l1, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	return
a:
	return
}
func Fn23700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, i, c int32
	if l1 != 0 {
		c = l1
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	if d != 0 {
		c = d
		goto a
	}
	e = Fn24318(m, l2, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	if b != 0 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+428)) = e
	c = e
a:
	return c
b:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.T0[h].(func(*base.Module, int32))(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn23721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f, g int32
	_ = e
	b = Fn26707(m, l0, l1+l2<<6)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if d&1 == 0 {
		goto b
	}
	e = Fn26720(m, b, l1+320)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if g&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
b:
	return
a:
	return
}
func Fn23754(m *base.Module, l0 int32, l1 int32) int32 {
	h := m.M
	var a, b, c, d, e, i, f, g int32
	if l1&512 != 0 {
		a = 196
	} else {
		a = 68
	}
	if l1&256 != 0 {
		b = 4
	} else {
		b = a
	}
	c = 768
	if l1&c == c {
		d = 132
	} else {
		d = b
	}
	e = l0 + d
	i = *(*int32)(unsafe.Add(h, uint32(e)+8))
	f = int32(*(*int16)(unsafe.Add(h, uint32(e)+4)))
	if f < 0 {
		g = i
	} else {
		g = f >> 5
	}
	return g
}
func Fn23762(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = l0 + l1&255*264
		e = *(*int32)(unsafe.Add(a, uint32(b)+4))
		f = *(*int32)(unsafe.Add(a, uint32(e)+8))
		g = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, b+4, l1, l2)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return 0
		}
		i = m.G0
		m.G0 = i + 32
		return g
	}
}
func Fn23764(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		b = l1 + l2&255*264
		e = *(*int32)(unsafe.Add(a, uint32(b)+4))
		f = *(*int32)(unsafe.Add(a, uint32(e)+16))
		m.T0[f].(func(*base.Module, int32, int32, int32))(m, l0, b+4, l2)
		a = m.M
		g = m.ExcPending
		if g != 0 {
			return
		}
		h = m.G0
		m.G0 = h + 32
		return
	}
}
func Fn23773(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j int32
	_, _, _, _ = b, d, f, h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23912400
	b = Fn26714(m, l0+196)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn26714(m, l0+132)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn26714(m, l0+68)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn26714(m, l0+4)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn24939(m, l0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
}
func Fn23780(m *base.Module, l0 int32, l1 int32) {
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
func Fn23782(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = -4294967296
	*(*uint16)(unsafe.Add(a, uint32(l0)+68)) = uint16(b)
	c = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23912744
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = b
	return l0
}
func Fn23810(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g int32
	var h int64
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto a
	}
b:
	h = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	return
a:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if d != 0 {
		goto c
	}
d:
	Fn24939(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto e
	}
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn25474(m, e)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto d
	}
e:
	return
}
func Fn23823(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c int64
	if uint32(l2-1) <= 998 {
		b = int64(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
		c = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b | (base.I64_extend_i32_u(l2<<16) | c<<32)
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 65810
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	return
}
func Fn23825(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23913364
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
func Fn23829(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23913428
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
func Fn23862(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23913904
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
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
func Fn23863(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23913904
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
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
func Fn23922(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch c - 1 {
	case 0, 1:
		goto b
	default:
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.T0[e].(func(*base.Module, int32))(m, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto a
	}
	return
}
func Fn23927(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f int32
	if l0 != l1 {
		goto a
	}
b:
	return
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
c:
	Fn25474(m, b)
	a = m.M
	c = m.ExcPending
	if c == 0 {
		goto d
	}
	return
}
func Fn23959(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d int32
	a = Fn23264(m, l0)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(a)+108)) = 256
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = 3
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = 6294967296
	d = 1
	*(*uint8)(unsafe.Add(b, uint32(a)+76)) = uint8(d)
	*(*int32)(unsafe.Add(b, uint32(a))) = 23917328
	*(*int32)(unsafe.Add(b, uint32(a)+96)) = 0
	return a
}
func Fn23961(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23917484
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
func Fn23968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, b, j int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	if e <= 0 {
		goto b
	}
	b = l2
c:
	j = m.G0
	m.G0 = j + 32
	return b
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+44))
	h = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = h
		goto c
	}
	return 0
}
func Fn23994(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, c, d, e, f, g, k, h, l, n, o, i, p, q int32
	_ = p
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+98)))
	if j != 0 {
		goto b
	}
	h = Fn23270(m, l0, 1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if h != 0 {
		goto c
	}
	n = Fn25585(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	i = n
d:
	p = Fn26391(m, i, l1, 4, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
b:
	b = l1
	c = l0 + 98
	d = 3
e:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(e)
	if e == 0 {
		goto f
	}
	f = 2
	g = 1
	if uint32(g) < uint32(d) {
		b = b + f
		c = c + f
		d = d - g
		goto e
	}
f:
	k = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+6)) = uint16(k)
	return
a:
	return
c:
	i = h
	goto d
}
func Fn24012(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e int32
	var f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	d = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 24309316
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 25
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 23918164
	f = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn26754(m, l0, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn24019(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e int32
	var f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	d = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 24309316
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 13
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 23918348
	f = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn26754(m, l0, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn24027(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e int32
	var f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	d = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 24309316
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 11
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 23918620
	f = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn26754(m, l0, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn24043(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e int32
	var f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	d = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 24309316
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 9
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 23919008
	f = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn26754(m, l0, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn24056(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23919316
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if b != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23918308
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if e != 0 {
		goto d
	}
a:
	Fn28045(m, l0)
	a = m.M
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn25474(m, c)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		goto c
	}
e:
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn25474(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn24064(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e int32
	var f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	d = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 24309316
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 12
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 23919452
	f = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn26754(m, l0, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn24069(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e int32
	var f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	d = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 8
	*(*int32)(unsafe.Add(b, uint32(l0))) = 24309316
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 23919600
	f = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn26754(m, l0, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn24071(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e int32
	var f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	d = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 24309316
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 12
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 23919664
	f = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn26754(m, l0, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn24091(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e int32
	var f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	d = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 24309316
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 10
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 23920610
	f = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn26754(m, l0, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn24093(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e int32
	var f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	d = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 24309316
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 13
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 23920632
	f = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn26754(m, l0, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn24095(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e int32
	var f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	d = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 24309316
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 12
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 23920696
	f = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn26754(m, l0, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn24097(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e int32
	var f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	d = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 24309316
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 11
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 23920722
	f = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn26754(m, l0, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn24099(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e int32
	var f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	d = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 24309316
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 7
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 23920784
	f = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn26754(m, l0, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn24109(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e int32
	var f, g int64
	_ = d
	c = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23921480
	b = 4
	d = Fn26720(m, l0+b, l1+b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	f = *(*int64)(unsafe.Add(a, uint32(l1)+74))
	*(*int64)(unsafe.Add(a, uint32(l0)+74)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l1)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = g
	return l0
}
func Fn24118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23921636
	return l0
}
func Fn24119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b int32
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23921636
	if l4 != 0 {
		b = 2
	} else {
		b = 3
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	return l0
}
func Fn24138(m *base.Module, l0 int32) int32 {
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
	h = Fn27771(m, c)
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
func Fn24140(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, c, l int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if b != 0 {
		goto b
	}
	j = Fn24783(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	c = j
d:
	l = m.G0
	m.G0 = l + 32
	return c
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+52))
	h = m.T0[g].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		c = h
		goto d
	}
c:
	return 0
}
func Fn24141(m *base.Module, l0 int32, l1 float64, l2 int32) int32 {
	b := m.M
	var c, a, d, e, f, g int32
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(d)+24))
	m.T0[e].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l0, l1, 0, a+12, a+8, l2)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = *(*int32)(unsafe.Add(b, uint32(a)+8))
	m.G0 = a + 16
	return base.B2i32(g != 0)
}
func Fn24179(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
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
func Fn24237(m *base.Module, l0 int32) int32 {
	var a, b, c, d, e, f int32
	a = l0 + 1
	b = 18
	c = base.I32_div_s(a, b)
	d = base.I32_rem_s(c, int32(254))
	e = base.I32_div_s(a, int32(4572))
	f = base.I32_rem_s(e, int32(251))
	return (a-c*b)*14 + 2 | (d<<8 + 512) | (f<<16 + 262144) | -33554432
}
func Fn24241(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	var g int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < b {
		goto a
	}
b:
	g = Fn24266(m, l0, l1)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto c
	}
	if g == 4311744768 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e <= 0 {
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	return f
c:
	return 0
}
func Fn24302(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23929460
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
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
func Fn24311(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23929652
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
func Fn24353(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn24372(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, d, f, c, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e < 2 {
		goto b
	}
	d = Fn25472(m, 824)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	c = Fn24348(m, d, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn26018(m, b)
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
func Fn24396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, a, e, c, f, g, h, i int32
	_ = h
	d = m.G0
	a = d + -64
	m.G0 = a
	e = 2
	*(*uint16)(unsafe.Add(b, uint32(a)+4)) = uint16(e)
	*(*int32)(unsafe.Add(b, uint32(a))) = 24309316
	if l2 != 0 {
		goto b
	}
	c = a
c:
	f = Fn25950(m, l0, l1, c, l3)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn26714(m, a)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.G0 = a - -64
	return f
b:
	c = l2
	goto c
a:
	return 0
}
func Fn24503(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g int32
	_ = e
	c = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	b = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if b == 0 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	if d == 0 {
		goto a
	}
	e = Fn26708(m, l0, b+4, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	return
a:
	Fn26696(m, l0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
b:
	return
}
func Fn24507(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k int32
	_ = f
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto c
	}
	b = Fn25472(m, 2436)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	m.T0[i].(func(*base.Module, int32, int32))(m, l0, b)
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
	f = Fn23097(m, b, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24541(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, e, f, g, i, j, k, c, l, d int32
	b = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b < h {
		d = b
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if e == 0 {
			d = b
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+108))
			g = 0
			if f < g {
				c = g
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(e)+4))
				if i <= f {
					c = g
				} else {
					j = *(*int32)(unsafe.Add(a, uint32(e)+12))
					k = *(*int32)(unsafe.Add(a, uint32(j+f<<2)))
					c = k
				}
			}
			if c == 0 {
				d = b
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(l0)+108))
				*(*int32)(unsafe.Add(a, uint32(l0)+108)) = l + 1
				d = c
			}
		}
	}
	return d
}
func Fn24542(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23935644
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if b != 0 {
		goto b
	}
c:
	h = Fn26944(m, l0)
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
func Fn24566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn24569(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e, f, g int32
	_ = f
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto d
	}
e:
	f = Fn25590(m, l0+20)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return l0
b:
	Fn26018(m, b)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		goto c
	}
a:
	return 0
d:
	Fn26018(m, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto e
}
func Fn24586(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = Fn24584(m, l0, c, e, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	return h
}
func Fn24621(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, f, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d <= c {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
		f = *(*int32)(unsafe.Add(a, uint32(b)+16))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + (c - d)
		e = 1
	} else {
		e = 0
	}
	return e
}
func Fn24663(m *base.Module, l0 int32) {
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
	Fn24939(m, c)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto c
d:
	a = d<<6 + l0 + -64
f:
	e = Fn26714(m, a)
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
func Fn24700(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, g, e, h, b, i int32
	Fn26561(m, 25706844)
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
	e = Fn24805(m, l0+284, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = e
	b = e
b:
	i = *(*int32)(unsafe.Add(a, _consts[227]))
	Fn27846(m, i)
	a = m.M
	return b
a:
	return 0
}
func Fn24723(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if b != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = l1
	h = m.G0
	m.G0 = h + 32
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
	return
}
func Fn24829(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23941364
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
func Fn24830(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23941364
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
func Fn24835(m *base.Module, l0 int32) {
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
	Fn26438(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn26438(m, l)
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
func Fn24849(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 23941480
	Fn26561(m, 25707412)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f + 1
	g = *(*int32)(unsafe.Add(a, _consts[228]))
	Fn27846(m, g)
	a = m.M
	goto b
	goto b
}
func Fn24873(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23941792
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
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
func Fn24887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, e, f, b, g int32
	Fn26561(m, 25707488)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d != 0 {
		goto c
	}
d:
	f = *(*int32)(unsafe.Add(a, _consts[229]))
	Fn27846(m, f)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto e
	}
b:
	return
a:
	return
c:
	Fn24886(m, l0, l4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	goto d
e:
	Fn24888(m, l0, b, l1, l2, l2, l3, l4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24893(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23941888
	b = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if b != 0 {
		goto b
	}
c:
	h = Fn26944(m, l0)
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
func Fn24895(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23941940
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
func Fn24896(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23941940
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
func Fn24926(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23942136
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
func Fn24927(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23942136
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
func Fn24950(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, c, e, f int32
	var g int64
	_ = e
	a = Fn25472(m, 76)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
c:
	return a
a:
	return 0
b:
	*(*int32)(unsafe.Add(b, uint32(a))) = 23942868
	c = 4
	e = Fn26707(m, a+c, l0+c)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = 23942920
	g = *(*int64)(unsafe.Add(b, uint32(l0)+68))
	*(*int64)(unsafe.Add(b, uint32(a)+68)) = g
	goto c
}
func Fn24952(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn24955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, c int32
	_ = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23942868
	b = Fn26707(m, l0+4, l1)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23942976
	return l0
}
func Fn24970(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e int32
	_ = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23943028
	b = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if b == 0 {
		goto a
	}
	if b == l0+88 {
		goto a
	}
	Fn25474(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23942868
	d = Fn26714(m, l0+4)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return l0
	}
b:
	return 0
}
func Fn25038(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, h, d, b int32
	if l1 != 0 {
		goto b
	}
c:
	b = 0
a:
	return b
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < e {
		b = 0
		goto a
	}
	if l0 != 0 {
		goto d
	}
	d = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto c
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = m.T0[g].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto f
	}
	if c != 0 {
		b = c
		goto a
	}
	d = 7
	goto e
f:
	return 0
}
func Fn25046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, e, f, c, g, h int32
	d = m.G0
	a = d - 16
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l2)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	c = 8
	g = Fn25056(m, f+c, e+c, l0, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	m.G0 = a + 16
	return 0 - g
}
func Fn25087(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, c int32
	b = 0
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d <= b {
		goto a
	}
	c = b
b:
	return c
a:
	if !(224 <= uint32(l1)) {
		e = *(*int32)(unsafe.Add(a, uint32(l0+int32(uint32(l1)>>3)&536870908)))
		c = int32(uint32(e)>>(uint(l1)%32)) & 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return 0
}
func Fn25088(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d int32
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c <= 0 {
		goto a
	}
b:
	return
a:
	if !(224 <= uint32(l1)) {
		b = l0 + int32(uint32(l1)>>3)&536870908
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = int32(int64(d) | int64(int32(1)<<(uint(l1)%32)))
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return
}
func Fn25094(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, j, f, h, k, c, l, i, d, n, o, p, q, r, b, e int32
	var s int32
	g = 0
	j = m.G0
	f = j - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	h = f + 12
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	if k <= g {
		goto c
	}
d:
	e = 0
b:
	if e != 0 {
		goto e
	}
f:
	m.G0 = f + 16
	return
c:
	if l0 == 0 {
		goto g
	}
	c = 3
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l != 944111087 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		e = l0
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d == 0 {
		b = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n != 944111087 {
		b = c
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if o != 2 {
		b = c
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if p != 0 {
		b = c
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if q != 0 {
		b = c
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if r == 0 {
		e = l0
		goto b
	}
	b = c
a:
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	goto d
g:
	b = 1
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l1
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s | 16
	goto f
}
func Fn25109(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f int32
	var c int64
	_ = e
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23944504
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 657779934
	b = l0 + 12
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 64
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309032
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = Fn26631(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = -1
	return l0
}
func Fn25126(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, i, c int32
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
		e = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
		if e&1 != 0 {
			f = 2
		} else {
			f = e & 30
		}
		*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(f)
	} else {
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+472)) = uint8(g)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	c = i + l1<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = c
	return
}
func Fn25190(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn25191(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn25239(m *base.Module, l0 int32, l1 int32) {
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
func Fn25240(m *base.Module, l0 int32, l1 int32) {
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
func Fn25252(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309032
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+64))
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, e, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn26627(m, l1, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn26607(m, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = c + 160
		return
	}
a:
	return
}
func Fn25253(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309032
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+64))
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, e, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn26627(m, l1, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn26607(m, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = c + 160
		return
	}
a:
	return
}
func Fn25282(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, c, h, d, i int32
	_ = f
	b = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if b != 0 {
		goto c
	}
d:
	f = Fn27067(m, l0+116)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != 0 {
		goto g
	}
b:
	return l0
c:
	Fn26438(m, b)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto d
	}
a:
	return 0
e:
	Fn26438(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto f
g:
	Fn26438(m, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25319(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, d, g, h int32
	_ = g
	b = Fn25472(m, 148)
	a = m.M
	e = m.ExcPending
	if e != 0 {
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
	c = Fn25362(m, b, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 23948024
	d = 84
	g = Fn26707(m, c+d, l0+d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25346(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, d, f, c, g int32
	b = Fn25472(m, 80)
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
	d = Fn25360(m, b, l0, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 23948824
	c = Fn25472(m, 96)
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
	base.MemoryCopy(m, c, int32(23949104), int32(96))
	goto e
}
func Fn25397(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, i, j, c int32
	d = *(*int32)(unsafe.Add(a, _consts[230]))
	if d == 2 {
		goto b
	}
	e = Fn26563(m, 25708100)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	Fn25396(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn26564(m, 25708100)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	b = *(*int32)(unsafe.Add(a, _consts[231]))
	if b != 0 {
		goto c
	}
	c = 0
d:
	return c
a:
	return 0
c:
	i = Fn26443(m, b, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = i
	goto d
}
func Fn25408(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, c, g, h, d, i, j int32
	_, _, _ = e, g, i
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23950180
	b = 4
	e = Fn25595(m, l0+b, l1+b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 40
	g = Fn25595(m, l0+c, l1+c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 76
	i = Fn25595(m, l0+d, l1+d)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return l0
	}
a:
	return 0
}
func Fn25410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	i = Fn25552(m, l1+40, l1+4, l2, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn25595(m, l0, i)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
b:
	c = Fn25608(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn25595(m, l0, c)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
c:
	g = Fn25595(m, l0, l1+76)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return
}
func Fn25447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn25467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, i, j int32
	c = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = Fn25463(m, l0, d+2, 0, l2)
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
func Fn25478(m *base.Module, l0 int32) int32 {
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
func Fn25479(m *base.Module, l0 int32) int32 {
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
func Fn25543(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g int32
	for {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 1
		d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		e = *(*int32)(unsafe.Add(a, uint32(d)))
		f = *(*int32)(unsafe.Add(a, uint32(e)))
		c = *(*int32)(unsafe.Add(a, uint32(f+b*12)))
		if c == 0 {
			continue
		}
		break
		break
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	return c
}
func Fn25570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, d, f, g, h, i, j, k, l int32
	_ = k
	b = 0
	e = m.G0
	c = e - 48
	m.G0 = c
	d = Fn25594(m, c+12, l1, b, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+24))
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn25590(m, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = c + 48
		return i
	}
a:
	return 0
}
func Fn25584(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, c, d int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch e {
	case 0:
		d = 9357320
		goto a
	case 1:
		goto b
	case 2:
		goto c
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return d
b:
	d = l0 + 19
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if b != 0 {
		goto d
	}
	c = 9357320
e:
	return c
d:
	c = b
	goto e
}
func Fn25607(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, c, g, h, d, i, j int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch e {
	case 0:
		d = 9357320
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
	i = Fn26514(m, d)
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
	c = 9357320
f:
	g = Fn26514(m, c)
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
func Fn25623(m *base.Module, l0 int32, l1 int32) int32 {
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
			c = 9357320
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
				n = Fn28022(m, d)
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
func Fn25678(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, d, e, f int32
	var g, b float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch c - 12 {
	case 0:
		goto a
	case 1:
		goto b
	default:
		b = float64(-1.23456789e+08)
	}
c:
	return b
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l1)+10)))
	g = *(*float64)(unsafe.Add(a, uint32(e+f<<3)))
	b = g
	goto c
a:
	d = int32(*(*int16)(unsafe.Add(a, uint32(l1)+10)))
	return base.F64_convert_i32_s(d)
}
func Fn25679(m *base.Module, l0 int32, l1 int32) float64 {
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
func Fn25733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, f, c, d, g, h int32
	_ = g
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e <= 0 {
		goto a
	}
b:
	return l1
a:
	if l1 == l2 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = 1
		goto b
	}
	b = 0
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if c < b {
		goto c
	}
	d = c >> 5
d:
	g = Fn26753(m, l1, l2, b, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto e
	}
	return l1
c:
	d = f
	goto d
e:
	return 0
}
func Fn25773(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, c, b int32
	a = 0
	if l0 < a {
		b = a
		goto a
	}
	if uint32(l0) <= 255 {
		goto b
	}
	if 27 < uint32(l0-8206) {
		b = a
		goto a
	}
	b = base.B2i32(uint32(l0-8232) < 4294967272)
a:
	return b
b:
	c = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+uint32(_consts[232]))))
	return int32(uint32(c)>>2) & 1
}
func Fn25783(m *base.Module, l0 int32) int32 {
	d := m.M
	var c, a, f, g, e, b int32
	c = 0
	if 212 < uint32(l0) {
		b = c
	} else {
		a = *(*int32)(unsafe.Add(d, uint32(l0<<2)+uint32(_consts[233])))
		if a == 0 {
			b = c
		} else {
			f = int32(*(*int8)(unsafe.Add(d, uint32(a)+uint32(_consts[234]))))
			if f <= 0 {
				b = c
			} else {
				g = int32(*(*uint8)(unsafe.Add(d, uint32(a)+uint32(_consts[235]))))
				if g != 0 {
					e = a + 24013761
				} else {
					e = 0
				}
				b = e
			}
		}
	}
	return b
}
func Fn25838(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24040668
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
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
func Fn25839(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24040668
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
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
func Fn25844(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24040700
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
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
func Fn25845(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24040700
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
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
func Fn25914(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, e, f, b, g, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn26443(m, d, l1)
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
func Fn25945(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	_ = f
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if c != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn26452(m, i, l0+8)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn25472(m, 64)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
b:
	Fn26445(m, d, b, l0, l2)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
d:
	f = Fn26707(m, b, l0+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn26035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn26050(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, i, c, j, d, k int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto b
	}
	d = l1
c:
	k = m.G0
	m.G0 = k + 32
	return d
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c = m.T0[i].(func(*base.Module, int32, int32) int32)(m, b, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		d = c
		goto c
	}
	return 0
}
func Fn26053(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, i, c, j, d, k int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto b
	}
	d = l1
c:
	k = m.G0
	m.G0 = k + 32
	return d
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c = m.T0[i].(func(*base.Module, int32, int32) int32)(m, b, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		d = c
		goto c
	}
	return 0
}
func Fn26133(m *base.Module, l0 int32, l1 int32) int32 {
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
	Q = Fn26131(m, l0, p, x, i)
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
	N = Fn26131(m, l0, o, s, n)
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
	L = Fn26131(m, l0, g, b, n)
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
	P = Fn26131(m, l0, k, c, i)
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
func Fn26169(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	var e, f int64
	b = Fn25472(m, 24)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 24279652
		e = *(*int64)(unsafe.Add(a, uint32(l0)+4))
		*(*int64)(unsafe.Add(a, uint32(b)+4)) = e
		f = *(*int64)(unsafe.Add(a, uint32(l0)+12))
		*(*int64)(unsafe.Add(a, uint32(b)+12)) = f
		*(*int32)(unsafe.Add(a, uint32(b))) = 24279860
		d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	} else {
	}
	return b
}
func Fn26171(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b < e {
		c = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + c
		f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		g = int32(*(*uint16)(unsafe.Add(a, uint32(f+b<<(uint(c)%32)))))
		d = g
	} else {
		d = 65535
	}
	return d
}
func Fn26172(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, c, d, g, h, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f < b {
		c = 1
		d = b - c
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
		g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		h = int32(*(*uint16)(unsafe.Add(a, uint32(g+d<<(uint(c)%32)))))
		e = h
	} else {
		e = 65535
	}
	return e
}
func Fn26175(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, c, g, h, d, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = f + 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b < c {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		h = int32(*(*uint16)(unsafe.Add(a, uint32(g+b<<1))))
		d = h
		e = b
	} else {
		d = 65535
		e = c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	return d
}
func Fn26178(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, c, d, g, h, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f < b {
		c = 1
		d = b - c
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
		g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		h = int32(*(*uint16)(unsafe.Add(a, uint32(g+d<<(uint(c)%32)))))
		e = h
	} else {
		e = 65535
	}
	return e & 65535
}
func Fn26201(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, d, i, e, f, j, k, g, l, b int32
	c = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c < h {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if e != 0 {
		goto b
	}
	g = d
c:
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b = l + 4
a:
	return b
b:
	f = m.T0[e].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	if f != 0 {
		b = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = k
	goto c
d:
	return 0
}
func Fn26234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn26239(m *base.Module, l0 int32) {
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
	Fn25474(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto b
d:
	Fn26224(m, d)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto e
	}
f:
	return
}
func Fn26281(m *base.Module, l0 int32, l1 int32) {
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
func Fn26333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn26351(m, i, l1, l2, 5, l3)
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
func Fn26362(m *base.Module, l0 int32) {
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
	Fn25474(m, b)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto d
	}
a:
	return
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn25474(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto f
g:
	Fn26223(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto h
i:
	Fn25474(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn26399(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, e, f, g, d, h int32
	if 0 < l1 {
		goto a
	}
b:
	Fn25474(m, l0)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	return
a:
	c = l1
	a = l0 + 12
d:
	e = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if e&1 != 0 {
		goto e
	}
f:
	d = c - 1
	if d != 0 {
		c = d
		a = a + 16
		goto d
	}
	goto b
e:
	f = *(*int32)(unsafe.Add(b, uint32(a-8)))
	Fn25474(m, f)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		goto f
	}
c:
	return
}
func Fn26401(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b <= 0 {
		goto a
	}
b:
	return 0
a:
	switch l1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	goto b
d:
	f = Fn26400(m, l0, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	return h
c:
	c = Fn26400(m, l0, l2)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		e = *(*int32)(unsafe.Add(a, uint32(c)))
		return e
	}
e:
	return 0
}
func Fn26413(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn26414(m, 8581710, l0, l1, b, b, l2)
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
func Fn26483(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i int32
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
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto c
d:
	b = c
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if e != 0 {
		goto g
	}
h:
	Fn25474(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d != 0 {
		b = d
		goto f
	}
	goto e
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn25474(m, f)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto h
	}
a:
	return
}
func Fn26519(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, h, d, e, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if h == 0 {
		d = 0
		f = d
		g = d
	} else {
		e = Fn28022(m, b)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = b + e + 1
		f = b
		g = e
	}
	if l1 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = g
	} else {
	}
	return f
}
func Fn26638(m *base.Module, l0 int32) {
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
	Fn27068(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if c == 0 {
		goto a
	}
	Fn25474(m, c)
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
func Fn26659(m *base.Module) int32 {
	a := m.M
	var b, d, e, f, g, h, c int32
	b = *(*int32)(unsafe.Add(a, _consts[236]))
	if b != 0 {
		goto b
	}
c:
	c = 0
	*(*int32)(unsafe.Add(a, _consts[237])) = c
	*(*int32)(unsafe.Add(a, _consts[236])) = c
	return 1
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn26423(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn25474(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn24939(m, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto c
	}
a:
	return 0
}
func Fn26660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn26671(m *base.Module, l0 int32, l1 int32) {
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
	Fn26606(m, l0, c, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	return
}
func Fn26714(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, c, d, g, h int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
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
	return l0
b:
	return 0
}
func Fn26716(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f int32
	var c int64
	d = m.G0
	b = d - 16
	m.G0 = b
	e = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	c = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn26717(m, l0, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn26718(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, g, h, e, i, j, f, b int32
	c = 0
	if l1 < -1 {
		b = c
		goto a
	}
	d = 0
	g = Fn26702(m, l0, l1, -1, 1, d, d)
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
func Fn26723(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, g, d, h, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if b < 0 {
		c = f
	} else {
		c = b >> 5
	}
	if uint32(l0) < uint32(c) {
		g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if b&2 != 0 {
			d = l1 + 6
		} else {
			d = g
		}
		h = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1+d))))
		e = h
	} else {
		e = 65535
	}
	return e
}
func Fn26730(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, g, d, h, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if b < 0 {
		c = f
	} else {
		c = b >> 5
	}
	if uint32(l1) < uint32(c) {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if b&2 != 0 {
			d = l0 + 6
		} else {
			d = g
		}
		h = int32(*(*uint16)(unsafe.Add(a, uint32(l1<<1+d))))
		e = h
	} else {
		e = 65535
	}
	return e
}
func Fn26764(m *base.Module, l0 int32) int32 {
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
func Fn26817(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = 24047328
c:
	d = int32(*(*uint8)(unsafe.Add(e, uint32(b+l1+a))))
	c = d
b:
	return c
a:
	a = -1568
	b = 24046640
	goto c
}
func Fn26827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, y, d, z, A, b, l, n, B, C, D, E, e, o, F, p int32
	var q, g, r, s, G, h, t, u, H, v, I, w, J, c, i, K int32
	var L, N, O, x, j, k int32
	f = 0
	y = m.G0
	d = y - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	z = Fn26782(m, d+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	if z == 0 {
		k = f
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[238]))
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
func Fn26829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, y, d, z, A, b, l, n, B, C, D, E, e, o, F, p int32
	var q, g, r, s, G, h, t, u, H, v, I, w, J, c, i, K int32
	var L, N, O, x, j, k int32
	f = 0
	y = m.G0
	d = y - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	z = Fn26782(m, d+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	if z == 0 {
		k = f
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[239]))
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
func Fn26830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, y, d, z, A, b, l, n, B, C, D, E, e, o, F, p int32
	var q, g, r, s, G, h, t, u, H, v, I, w, J, c, i, K int32
	var L, N, O, x, j, k int32
	f = 0
	y = m.G0
	d = y - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	z = Fn26782(m, d+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	if z == 0 {
		k = f
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[240]))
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
func Fn26837(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, g, e, k, h, l, q, r, b, f, s, t, u, v, w int32
	var i, x, c, d, n, j int32
	if l2 != 0 {
		goto c
	}
d:
	j = 0
b:
	return j
c:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < o {
		j = 0
		goto b
	}
	if l0 != 0 {
		goto e
	}
	n = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	goto d
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = p + 20
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	k = 0
	if e&-268435456 == 1610612736 {
		goto g
	}
	if 268435455 < uint32(e) {
		c = k
		d = k
		goto a
	}
	if e != 0 {
		goto h
	}
	i = 24327680
i:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	c = i + 4
	d = x
a:
	if l1 != 0 {
		goto j
	}
k:
	if c != 0 {
		j = c
		goto b
	}
	n = 17
	goto f
g:
	h = e & 268435455
	l = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if h < l {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b = r + (h-l)<<1
m:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if f&64512 != 56320 {
		goto n
	}
	if uint32(f) <= 57326 {
		goto o
	}
	if uint32(f) <= 57342 {
		goto p
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	c = b + 6
	d = u | v<<16
	goto a
l:
	q = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b = q + h<<1
	goto m
n:
	s = Fn26959(m, b)
	a = m.M
	c = b
	d = s
	goto a
o:
	c = b + 2
	d = f & 1023
	goto a
p:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	c = b + 4
	d = t | f<<16 + 537985024
	goto a
h:
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = w + e<<2
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto k
}
func Fn26899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+40))
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, b, l0, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn26900(m, d, b, l1, l2, l3)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		m.G0 = b + 16
		return h
	}
a:
	return 0
}
func Fn26967(m *base.Module, l0 int32, l1 int32, l2 int32) {
	g := m.M
	var a, b, c, d, e, f int32
	if l2 <= 0 {
		goto a
	}
	a = l0
	b = l1
	c = l2
b:
	d = int32(*(*uint16)(unsafe.Add(g, uint32(b))))
	*(*uint16)(unsafe.Add(g, uint32(a))) = uint16(d)
	if d == 0 {
		goto a
	}
	e = 2
	f = 1
	if uint32(f) < uint32(c) {
		a = a + e
		b = b + e
		c = c - f
		goto b
	}
a:
	return
}
func Fn26970(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn26976(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn27013(m *base.Module, l0 int32) {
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
func Fn27039(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, g, h, i, j int32
	if l0 != 0 {
		goto c
	}
d:
	return
c:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if c != 0 {
		goto e
	}
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b != 0 {
		goto g
	}
b:
	Fn25474(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto d
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn25474(m, d)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto f
	}
a:
	return
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241])))
	Fn25474(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn25474(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn27084(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn26061(m, e, f, 4, 18279, b+12, 0, l2)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto b
	}
	return
}
func Fn27087(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int64
	var c, d int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24331768
	c = Fn25472(m, 32)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	if c == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 7
		return l0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8
	return l0
}
func Fn27097(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	var c, d int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24331820
	c = Fn25472(m, 64)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	if c == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 7
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8
	return
}
func Fn27134(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, e, b, f, g, h, c int32
	a = 0
	if l0 == a {
		c = a
		goto a
	}
	if l1 == 0 {
		c = a
		goto a
	}
	e = l0 + 580
b:
	b = *(*int32)(unsafe.Add(d, uint32(e)))
	if b == 0 {
		c = a
		goto a
	}
	f = *(*int32)(unsafe.Add(d, uint32(b)+4))
	g = Fn28015(m, f, l1)
	d = m.M
	if g != 0 {
		e = b
		goto b
	}
	h = *(*int32)(unsafe.Add(d, uint32(b)+8))
	c = h
a:
	return c
}
func Fn27173(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, b, e, d int32
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	Fn27234(m, l0)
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
func Fn27199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn27200(m, l0, l1, l2, l3, j, base.B2i32(89999 < k))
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
	if d != 24332176 {
		goto g
	}
	f = 256
	c = Fn28044(m, f)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 24332176
	g = 0
	goto i
e:
	return 0
}
func Fn27212(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+648))
	if b < d {
		*(*int32)(unsafe.Add(a, uint32(l1)+644)) = b + 1
		e = *(*int32)(unsafe.Add(a, uint32(l1)+632))
		f = int32(*(*uint8)(unsafe.Add(a, uint32(e+b))))
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
		c = 0
	} else {
		c = -1
	}
	return c
}
func Fn27213(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, d, e, h, b, q, i, r, f, j, c, s, k, l, g int32
	var t, u, v, n int32
	o = l0
	p = *(*int32)(unsafe.Add(a, uint32(l1)+668))
	d = p + 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+656))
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
	t = *(*int32)(unsafe.Add(a, uint32(l1)+652))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+668))
	*(*uint8)(unsafe.Add(a, uint32(t+u))) = uint8(o)
	v = *(*int32)(unsafe.Add(a, uint32(l1)+668))
	*(*int32)(unsafe.Add(a, uint32(l1)+668)) = v + 1
	n = 0
g:
	return n
d:
	h = e
h:
	b = h << 1
	if 0 < b {
		goto i
	}
j:
	if uint32(b) < uint32(d) {
		f = e
		goto a
	}
	if b <= 0 {
		f = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+652))
	i = Fn28047(m, q, b)
	a = m.M
	if i == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+656)) = b
	*(*int32)(unsafe.Add(a, uint32(l1)+652)) = i
	g = 0
	goto c
i:
	if uint32(b) < uint32(d) {
		h = b
		goto h
	}
	goto j
a:
	j = f
l:
	c = j - -8192
	if 0 < c {
		goto m
	}
n:
	if uint32(c) < uint32(d) {
		goto b
	}
	if c <= 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+652))
	k = Fn28047(m, s, c)
	a = m.M
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+656)) = c
	*(*int32)(unsafe.Add(a, uint32(l1)+652)) = k
	g = 0
	goto c
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+656))
	f = r
	goto a
m:
	if uint32(c) < uint32(d) {
		j = c
		goto l
	}
	goto n
b:
	Fn27260(m, l1+724, 9315853)
	a = m.M
	l = -1
	goto e
f:
	n = -1
	goto g
}
func Fn27218(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn28047(m, p, b)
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
	k = Fn28047(m, r, c)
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
	Fn27260(m, l2+724, 9315853)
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
func Fn27253(m *base.Module, l0 int32) {
	a := m.M
	var c, b, e, d int32
	c = 256
	b = Fn28044(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 24332176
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
func Fn27261(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, g, h, i, j, k, l, b, v, n, f, o, p, q, r int32
	var s, t, c, w, x, y, u, z, A int32
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g^2147483647) <= uint32(l2) {
		goto b
	}
	j = 1
	k = l2 + g + j
	if uint32(k) <= uint32(e) {
		c = j
		goto a
	}
	l = e
c:
	b = l << 1
	if uint32(b) < uint32(k) {
		l = b
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = 2147483647
	if uint32(n) <= uint32(b) {
		goto d
	}
	f = b
e:
	o = Fn28047(m, v, f)
	a = m.M
	if o != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p != 24332176 {
		goto g
	}
h:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24332176
	r = q
i:
	s = r
	t = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	c = t
a:
	if c != 0 {
		goto k
	}
l:
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 24332176 {
		goto m
	}
n:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24332176
	r = i
	goto i
m:
	Fn28045(m, h)
	a = m.M
	goto n
d:
	f = n
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	s = f
	t = 1
	goto j
g:
	Fn28045(m, p)
	a = m.M
	goto h
k:
	if l2 != 0 {
		goto o
	}
p:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = y + l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(z+u))) = uint8(A)
	goto l
o:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+x, l1, l2)
	goto p
}
func Fn27268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, c, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = Fn27246(m, d, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f & -16
	if 0 <= b {
	} else {
		c = *(*int32)(unsafe.Add(a, _consts[146]))
		if base.B2i32(c != 27)&base.B2i32(c != 6) != 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g | 10
		}
	}
	return b
}
func Fn27290(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, f, c, e, g int32
	if l0 == 3 {
		if l1 == 0 {
		} else {
			b = l1
			for {
				d = *(*int32)(unsafe.Add(a, uint32(b)+28))
				f = *(*int32)(unsafe.Add(a, uint32(b)+20))
				Fn28045(m, f)
				a = m.M
				Fn28045(m, b)
				a = m.M
				if d != 0 {
					b = d
					continue
				}
				break
				break
			}
		}
	} else {
		if l1 == 0 {
		} else {
			if l1 != 0 {
				c = l1
				for {
					e = *(*int32)(unsafe.Add(a, uint32(c)+28))
					g = *(*int32)(unsafe.Add(a, uint32(c)+24))
					Fn28045(m, g)
					a = m.M
					Fn28045(m, c)
					a = m.M
					if e != 0 {
						c = e
						continue
					}
					break
					break
				}
			} else {
			}
		}
	}
	return
}
func Fn27310(m *base.Module, l0 int32) int32 {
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
func Fn27343(m *base.Module, l0 int32) int32 {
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
func Fn27358(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, e, f, d, g int32
	c = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(16)))
	a = Fn28044(m, c)
	b = m.M
	if a == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(a-4))))
	if e&3 == 0 {
		goto a
	}
	if c == 0 {
		goto a
	}
	base.MemoryFill(m, a, int32(0), c)
a:
	if a != 0 {
		goto c
	}
d:
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(a))) = l0
	Fn15013(m)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn15082(m)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	if d != 0 {
		goto e
	}
	base.MemoryFill(m, a, int32(0), int32(16))
	Fn28045(m, a)
	b = m.M
	goto d
b:
	return 0
e:
	return a
}
func Fn27363(m *base.Module, l0 int32) int32 {
	f := m.M
	var a, b, c, d, e int32
	if l0 == 0 {
		return 8397351
	}
	a = *(*int32)(unsafe.Add(f, uint32(l0)+8))
	if a != 0 {
		e = a
	} else {
		b = *(*int32)(unsafe.Add(f, uint32(l0)+4))
		if b == 1 {
			c = 8712135
		} else {
			c = 8511979
		}
		if b == 2 {
			d = 8806031
		} else {
			d = c
		}
		e = d
	}
	return e
}
func Fn27364(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, e, f, d, g int32
	c = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(16)))
	a = Fn28044(m, c)
	b = m.M
	if a == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(a-4))))
	if e&3 == 0 {
		goto a
	}
	if c == 0 {
		goto a
	}
	base.MemoryFill(m, a, int32(0), c)
a:
	if a != 0 {
		goto c
	}
d:
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	Fn15013(m)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	d = Fn15782(m)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = d
	if d != 0 {
		goto e
	}
	base.MemoryFill(m, a, int32(0), int32(16))
	Fn28045(m, a)
	b = m.M
	goto d
b:
	return 0
e:
	return a
}
func Fn27369(m *base.Module, l0 int32) int32 {
	f := m.M
	var a, b, c, d, e int32
	if l0 == 0 {
		return 8397351
	}
	a = *(*int32)(unsafe.Add(f, uint32(l0)+12))
	if a != 0 {
		e = a
	} else {
		b = *(*int32)(unsafe.Add(f, uint32(l0)+8))
		if b == 1 {
			c = 8712135
		} else {
			c = 8511979
		}
		if b == 2 {
			d = 8806031
		} else {
			d = c
		}
		e = d
	}
	return e
}
func Fn27401(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aj, l, ak, h, o, al, p, J, K, L, q, N, O, j, am, i int32
	var r, an, s, P, Q, R, t, S, T, ao, n, k, ap, u, aq, ar int32
	var as, U int32
	var b, v, w, x, y, z, A, B, c, d, V, W, X, Y, Z, aa int64
	var ab, e, C, D, E, F, G, H, I, f, g, ac, ad, ae, af, ag int64
	var ah, ai int64
	aj = m.G0
	l = aj + -64
	m.G0 = l
	ak = m.G0
	h = ak - 704
	m.G0 = h
	o = l0 + 80
	al = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	p = int32(uint32(al)>>3) & 127
	J = o + p
	if 112 <= uint32(p) {
		K = 128 - p
		if K != 0 {
			base.MemoryCopy(m, J, int32(24424480), K)
		} else {
		}
		Fn27423(m, l0, o, h, h+640)
		a = m.M
		base.MemoryFill(m, o, int32(0), int32(112))
	} else {
		L = 112 - p
		if L == 0 {
		} else {
			base.MemoryCopy(m, J, int32(24424480), L)
		}
	}
	b = *(*int64)(unsafe.Add(a, uint32(l0 - -64)))
	v = 56
	w = 65280
	x = 40
	y = 16711680
	z = 24
	A = 4278190080
	B = 8
	*(*int64)(unsafe.Add(a, uint32(l0+192))) = b<<(uint(v)%64) | b&w<<(uint(x)%64) | (b&y<<(uint(z)%64) | b&A<<(uint(B)%64)) | (int64(uint64(b)>>(uint(B)%64))&A | int64(uint64(b)>>(uint(z)%64))&y | (int64(uint64(b)>>(uint(x)%64))&w | int64(uint64(b)>>(uint(v)%64))))
	c = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	*(*int64)(unsafe.Add(a, uint32(l0+200))) = c<<(uint(v)%64) | c&w<<(uint(x)%64) | (c&y<<(uint(z)%64) | c&A<<(uint(B)%64)) | (int64(uint64(c)>>(uint(B)%64))&A | int64(uint64(c)>>(uint(z)%64))&y | (int64(uint64(c)>>(uint(x)%64))&w | int64(uint64(c)>>(uint(v)%64))))
	Fn27423(m, l0, o, h, h+640)
	a = m.M
	q = 0
	for {
		d = *(*int64)(unsafe.Add(a, uint32(l0+q)))
		V = 56
		W = 65280
		X = 40
		Y = 16711680
		Z = 24
		aa = 4278190080
		ab = 8
		*(*int64)(unsafe.Add(a, uint32(l+q))) = d<<(uint(V)%64) | d&W<<(uint(X)%64) | (d&Y<<(uint(Z)%64) | d&aa<<(uint(ab)%64)) | (int64(uint64(d)>>(uint(ab)%64))&aa | int64(uint64(d)>>(uint(Z)%64))&Y | (int64(uint64(d)>>(uint(X)%64))&W | int64(uint64(d)>>(uint(V)%64))))
		N = q + 8
		if N != 64 {
			q = N
			continue
		}
		break
		break
	}
	O = 704
	Fn27550(m, h, O)
	a = m.M
	Fn27550(m, l0, 208)
	a = m.M
	m.G0 = h + O
	j = l0 + 208
	Fn27422(m, j, l, 64)
	a = m.M
	am = m.G0
	i = am - 704
	m.G0 = i
	r = l0 + 288
	an = *(*int32)(unsafe.Add(a, uint32(l0+280)))
	s = int32(uint32(an)>>3) & 127
	P = r + s
	if 112 <= uint32(s) {
		Q = 128 - s
		if Q != 0 {
			base.MemoryCopy(m, P, int32(24424480), Q)
		} else {
		}
		Fn27423(m, j, r, i, i+640)
		a = m.M
		base.MemoryFill(m, r, int32(0), int32(112))
	} else {
		R = 112 - s
		if R == 0 {
		} else {
			base.MemoryCopy(m, P, int32(24424480), R)
		}
	}
	e = *(*int64)(unsafe.Add(a, uint32(j - -64)))
	C = 56
	D = 65280
	E = 40
	F = 16711680
	G = 24
	H = 4278190080
	I = 8
	*(*int64)(unsafe.Add(a, uint32(l0+400))) = e<<(uint(C)%64) | e&D<<(uint(E)%64) | (e&F<<(uint(G)%64) | e&H<<(uint(I)%64)) | (int64(uint64(e)>>(uint(I)%64))&H | int64(uint64(e)>>(uint(G)%64))&F | (int64(uint64(e)>>(uint(E)%64))&D | int64(uint64(e)>>(uint(C)%64))))
	f = *(*int64)(unsafe.Add(a, uint32(l0+280)))
	*(*int64)(unsafe.Add(a, uint32(l0+408))) = f<<(uint(C)%64) | f&D<<(uint(E)%64) | (f&F<<(uint(G)%64) | f&H<<(uint(I)%64)) | (int64(uint64(f)>>(uint(I)%64))&H | int64(uint64(f)>>(uint(G)%64))&F | (int64(uint64(f)>>(uint(E)%64))&D | int64(uint64(f)>>(uint(C)%64))))
	Fn27423(m, j, r, i, i+640)
	a = m.M
	t = 0
	for {
		g = *(*int64)(unsafe.Add(a, uint32(j+t)))
		ac = 56
		ad = 65280
		ae = 40
		af = 16711680
		ag = 24
		ah = 4278190080
		ai = 8
		*(*int64)(unsafe.Add(a, uint32(l1+t))) = g<<(uint(ac)%64) | g&ad<<(uint(ae)%64) | (g&af<<(uint(ag)%64) | g&ah<<(uint(ai)%64)) | (int64(uint64(g)>>(uint(ai)%64))&ah | int64(uint64(g)>>(uint(ag)%64))&af | (int64(uint64(g)>>(uint(ae)%64))&ad | int64(uint64(g)>>(uint(ac)%64))))
		S = t + 8
		if S != 64 {
			t = S
			continue
		}
		break
		break
	}
	T = 704
	Fn27550(m, i, T)
	a = m.M
	Fn27550(m, j, 208)
	a = m.M
	m.G0 = i + T
	ao = m.G0
	n = ao - 16
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	k = 0
	for {
		ap = *(*int32)(unsafe.Add(a, uint32(n)+12))
		u = 0
		*(*uint8)(unsafe.Add(a, uint32(ap+k))) = uint8(u)
		aq = *(*int32)(unsafe.Add(a, uint32(n)+12))
		*(*uint8)(unsafe.Add(a, uint32(aq+k+1))) = uint8(u)
		ar = *(*int32)(unsafe.Add(a, uint32(n)+12))
		*(*uint8)(unsafe.Add(a, uint32(ar+k+2))) = uint8(u)
		as = *(*int32)(unsafe.Add(a, uint32(n)+12))
		*(*uint8)(unsafe.Add(a, uint32(as+k+3))) = uint8(u)
		U = k + 4
		if 64 != U {
			k = U
			continue
		}
		break
		break
	}
	m.G0 = l - -64
	return
}
func Fn27402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var am, b, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var v, w, i, j, k, l, O, x, P, Q, R, S, y, T, U, V int32
	var W, c, n, d, z, e, X, o, A, Y, f, B, p, C, q, D int32
	var E, Z, aa, F, ab, G, H, r, I, ac, ad, J, s, t, ae, af int32
	var K, L, N, ag, ah, ai, aj, aB, h, g, aC, u, aD, aE, aF, ak int32
	var al int32
	am = m.G0
	b = am - 32
	m.G0 = b
	an = Fn27509(m, b, l2, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		return 0
	}
	if an == 0 {
		ap = *(*int32)(unsafe.Add(a, _consts[242]))
		aq = *(*int32)(unsafe.Add(a, _consts[243]))
		ar = *(*int32)(unsafe.Add(a, _consts[244]))
		as = *(*int32)(unsafe.Add(a, uint32(b+28)))
		at = *(*int32)(unsafe.Add(a, uint32(b+24)))
		au = *(*int32)(unsafe.Add(a, uint32(b+20)))
		av = *(*int32)(unsafe.Add(a, uint32(b+16)))
		aw = *(*int32)(unsafe.Add(a, uint32(b+12)))
		ax = *(*int32)(unsafe.Add(a, uint32(b+8)))
		ay = *(*int32)(unsafe.Add(a, uint32(b+4)))
		az = *(*int32)(unsafe.Add(a, _consts[245]))
		aA = *(*int32)(unsafe.Add(a, uint32(b)))
		v = az
		w = aA
		i = 1797285236
		j = 2036477234
		k = 857760878
		l = 1634760805
		O = ar
		x = av
		P = aq
		Q = aw
		R = ax
		S = ay
		y = au
		T = ap
		U = at
		V = as
		W = 22
		for {
			c = 7
			n = base.I32_rotl(l+y, c) ^ Q
			d = 9
			z = base.I32_rotl(n+l, d) ^ P
			e = 13
			X = base.I32_rotl(z+n, e) ^ y
			o = base.I32_rotl(i+x, c) ^ R
			A = base.I32_rotl(o+i, d) ^ O
			Y = base.I32_rotl(A+o, e) ^ x
			f = 18
			B = base.I32_rotl(Y+A, f) ^ i
			p = V ^ base.I32_rotl(v+j, c)
			C = X ^ base.I32_rotl(B+p, c)
			q = T ^ base.I32_rotl(w+k, c)
			D = U ^ base.I32_rotl(q+k, d)
			E = base.I32_rotl(C+B, d) ^ D
			Z = base.I32_rotl(E+C, e) ^ p
			aa = base.I32_rotl(Z+E, f) ^ B
			F = base.I32_rotl(j+p, d) ^ S
			ab = base.I32_rotl(p+F, e) ^ v
			G = base.I32_rotl(ab+F, f) ^ j
			H = base.I32_rotl(G+q, c) ^ Y
			r = base.I32_rotl(H+G, d) ^ z
			I = base.I32_rotl(r+H, e) ^ q
			ac = base.I32_rotl(I+r, f) ^ G
			ad = base.I32_rotl(q+D, e) ^ w
			J = base.I32_rotl(D+ad, f) ^ k
			s = base.I32_rotl(J+n, c) ^ ab
			t = base.I32_rotl(s+J, d) ^ A
			ae = base.I32_rotl(t+s, e) ^ n
			af = base.I32_rotl(ae+t, f) ^ J
			K = base.I32_rotl(z+X, f) ^ l
			L = base.I32_rotl(K+o, c) ^ ad
			N = base.I32_rotl(L+K, d) ^ F
			ag = base.I32_rotl(N+L, e) ^ o
			ah = base.I32_rotl(ag+N, f) ^ K
			ai = 2
			aj = W - ai
			if uint32(ai) < uint32(aj) {
				v = s
				w = L
				i = aa
				j = ac
				k = af
				l = ah
				O = t
				x = H
				P = r
				Q = ae
				R = ag
				S = N
				y = C
				T = I
				U = E
				V = Z
				W = aj
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = ah
		*(*int32)(unsafe.Add(a, uint32(l0+28))) = I
		*(*int32)(unsafe.Add(a, uint32(l0+24))) = r
		*(*int32)(unsafe.Add(a, uint32(l0+20))) = t
		*(*int32)(unsafe.Add(a, uint32(l0+16))) = s
		*(*int32)(unsafe.Add(a, uint32(l0+12))) = aa
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = ac
		*(*int32)(unsafe.Add(a, uint32(l0+4))) = af
		aB = m.G0
		h = aB - 16
		*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
		g = 0
		for {
			aC = *(*int32)(unsafe.Add(a, uint32(h)+12))
			u = 0
			*(*uint8)(unsafe.Add(a, uint32(aC+g))) = uint8(u)
			aD = *(*int32)(unsafe.Add(a, uint32(h)+12))
			*(*uint8)(unsafe.Add(a, uint32(aD+g+1))) = uint8(u)
			aE = *(*int32)(unsafe.Add(a, uint32(h)+12))
			*(*uint8)(unsafe.Add(a, uint32(aE+g+2))) = uint8(u)
			aF = *(*int32)(unsafe.Add(a, uint32(h)+12))
			*(*uint8)(unsafe.Add(a, uint32(aF+g+3))) = uint8(u)
			ak = g + 4
			if 32 != ak {
				g = ak
				continue
			}
			break
			break
		}
		al = 0
	} else {
		al = -1
	}
	m.G0 = b + 32
	return al
}
func Fn27519(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, c, d int32
	_ = c
	if uint64(4294967296-int64(uint64(l2+63)>>6)) < uint64(base.I64_extend_i32_u(l4)) {
		goto a
	}
	if !(4294967296 <= uint64(l2)) {
		b = *(*int32)(unsafe.Add(a, _consts[246]))
		c = m.T0[b].(func(*base.Module, int32, int32, int64, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4, l5)
		a = m.M
		return
	}
a:
	Fn27549(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn27549(m *base.Module) {
	a := m.M
	var e, b, f, c, g int32
	var d int64
	_ = f
	e = m.G0
	b = e - 16
	m.G0 = b
	f = 25711488
	*(*int32)(unsafe.Add(a, _consts[247])) = 0
	*(*int32)(unsafe.Add(a, _consts[247])) = 1
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	c = *(*int32)(unsafe.Add(a, _consts[248]))
	if c != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.T0[c].(func(*base.Module))(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto b
	}
	return
}
func Fn27563(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e int64
	*(*int64)(unsafe.Add(a, uint32(l0+32))) = 0
	b = *(*int64)(unsafe.Add(a, _consts[249]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	c = *(*int64)(unsafe.Add(a, _consts[250]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int64)(unsafe.Add(a, _consts[251]))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d
	e = *(*int64)(unsafe.Add(a, _consts[252]))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
	return
}
func Fn27620(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, c int32
	if l1 == 0 {
		goto b
	}
	b = l1 + 12
	if l0 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = e
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
a:
	return
b:
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 18
	c = 0
	goto c
}
func Fn27726(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, b, e, c, f int32
	var g int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		b = l0 + 12
		if b != 0 {
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
			*(*int32)(unsafe.Add(a, uint32(b))) = 28
		} else {
		}
		return -1
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e != 1 {
		c = l0 + 12
		if c != 0 {
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
			*(*int32)(unsafe.Add(a, uint32(c))) = 18
		} else {
		}
		return -1
	}
	g = Fn27676(m, l0, 0, 0, 13)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return g
}
func Fn27747(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, e, f, g, h, i, b, j int32
	var c int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	e = Fn27952(m, d)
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
	i = Fn27815(m, g, h)
	a = m.M
	if 0 <= i {
		c = 0
		goto c
	}
	b = 2
d:
	j = *(*int32)(unsafe.Add(a, _consts[146]))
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
func Fn27755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, c, a, f, g, h, d int32
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	f = Fn15132(m, l0, l2, a+12, l1, c)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)+12))
	d = 16
	m.G0 = a + d
	return base.B2i32(f == 1) & base.B2i32(h == d)
}
func Fn27758(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a, e, f, g, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = m.G0
	a = d - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	f = Fn15559(m, e, l1, a+12, 20)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)+12))
	m.G0 = a + 16
	return base.B2i32(f == 1) & base.B2i32(h == 20)
}
func Fn27759(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, c, g, d, h int32
	if l0 != 0 {
		goto c
	}
d:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn27754(m, e)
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
	Fn28045(m, l0)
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
	Fn28045(m, b)
	a = m.M
	goto f
g:
	Fn15554(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto h
i:
	Fn15565(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn27827(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, a, d, e int32
	_ = d
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 8980966
	*(*int32)(unsafe.Add(b, uint32(a))) = l0
	d = Fn27967(m, 25527224, 9346035, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn27837(m *base.Module, l0 int32) {
	b := m.M
	var d, c int32
	var a int64
	d = m.G0
	c = d - 32
	a = 0
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = a
	*(*int64)(unsafe.Add(b, uint32(l0))) = a
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = a
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = a
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = a
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = a
	return
}
func Fn27841(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, b, c, g, h int32
	d = l0
	if uint32(d) <= 2 {
		e = 25711912
		f = *(*int32)(unsafe.Add(a, _consts[253]))
		if f != e {
			b = 25711912
			*(*int32)(unsafe.Add(a, _consts[253])) = b
			*(*int32)(unsafe.Add(a, _consts[254])) = 0
			c = 8388608
			*(*int32)(unsafe.Add(a, _consts[255])) = c
			*(*int32)(unsafe.Add(a, _consts[256])) = c
			g = *(*int32)(unsafe.Add(a, _consts[257]))
			*(*int32)(unsafe.Add(a, _consts[258])) = g
			*(*int32)(unsafe.Add(a, _consts[259])) = c
			*(*int32)(unsafe.Add(a, _consts[260])) = b
			*(*int32)(unsafe.Add(a, _consts[261])) = b
		} else {
		}
		if l1 != 0 {
			h = int32(*(*uint8)(unsafe.Add(a, _consts[262])))
			*(*int32)(unsafe.Add(a, uint32(l1))) = h
		} else {
		}
		*(*uint8)(unsafe.Add(a, _consts[262])) = uint8(d)
	} else {
	}
	return
}
func Fn27860(m *base.Module) int32 {
	c := m.M
	var d, a, e, b, f int32
	d = m.G0
	a = d - 16
	m.G0 = a
	for {
		e = Fn27788(m, a+12, 4)
		c = m.M
		if e != 0 {
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			b = *(*int32)(unsafe.Add(c, uint32(a)+12))
			if uint32(b) < 4 {
				continue
			}
			break
		}
	}
	m.G0 = a + 16
	f = base.I32_rem_u_s(b, int32(62))
	return f
}
func Fn27951(m *base.Module, l0 int32) {
	a := m.M
	var y, z, A, B, j, b, k, n, o, g, p, q, d, r, l, s int32
	var c, C, e, t, D, E, F, G, u, H, I, J, h, v, i, K int32
	var w, f, x, L int32
	_ = I
	y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if 0 <= y {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = L & -49
d:
	return
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	A = 25711912
	B = *(*int32)(unsafe.Add(a, _consts[253]))
	if B != A {
		goto e
	}
f:
	j = *(*int32)(unsafe.Add(a, _consts[263]))
	if z&-1073741825 == j {
		i = 0
		goto b
	}
	b = l0 + 68
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k != 0 {
		goto g
	}
	n = j
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	o = 1
	if k == 0 {
		i = o
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	p = j | 1073741824
	if g != 0 {
		goto i
	}
	q = p
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if g == 0 {
		i = o
		goto b
	}
	d = g
k:
	if d&1073741824 == 0 {
		goto l
	}
	c = d
m:
	C = m.G0
	e = C - 16
	m.G0 = e
	t = -100
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if D != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if E != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if F != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if G != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	u = t + 4
	if u != 0 {
		t = u
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H != c {
		goto a
	}
o:
	I = Fn28033(m, b, c, 0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J == c {
		goto o
	}
a:
	m.G0 = e + 16
p:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h != 0 {
		goto q
	}
	v = p
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if h != 0 {
		d = h
		goto k
	}
	i = 1
b:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = K & -49
	if i == 0 {
		goto d
	}
	w = l0 + 68
s:
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	if f != f {
		goto t
	}
	x = 0
u:
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if f != f {
		goto s
	}
	return
e:
	Fn27835(m)
	a = m.M
	goto f
g:
	n = k
	goto h
i:
	q = g
	goto j
l:
	r = d | 1073741824
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == l {
		goto v
	}
	s = l
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if d != l {
		goto p
	}
	c = r
	goto m
v:
	s = r
	goto w
q:
	v = h
	goto r
t:
	x = f
	goto u
}
func Fn27953(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, B, C, D, E, j, b, k, o, p, g, q, r, d, s, l int32
	var t, c, F, e, u, G, H, I, J, v, K, L, N, h, w, i int32
	var x, y, f, z, n int32
	_ = L
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if A < 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	D = 25711912
	E = *(*int32)(unsafe.Add(a, _consts[253]))
	if E != D {
		goto e
	}
f:
	j = *(*int32)(unsafe.Add(a, _consts[263]))
	if C&-1073741825 == j {
		i = 0
		goto b
	}
	b = l0 + 68
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k != 0 {
		goto g
	}
	o = j
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	p = 1
	if k == 0 {
		i = p
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	q = j | 1073741824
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
	F = m.G0
	e = F - 16
	m.G0 = e
	u = -100
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if G != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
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
	v = u + 4
	if v != 0 {
		u = v
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K != c {
		goto a
	}
o:
	L = Fn28033(m, b, c, 0)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N == c {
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
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		n = x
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
	n = x
c:
	return int32(uint32(n)>>4) & 1
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = B
	goto c
e:
	Fn27835(m)
	a = m.M
	goto f
g:
	o = k
	goto h
i:
	r = g
	goto j
l:
	s = d | 1073741824
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == l {
		goto v
	}
	t = l
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if d != l {
		goto p
	}
	c = s
	goto m
v:
	t = s
	goto w
q:
	w = h
	goto r
t:
	z = f
	goto u
}
func Fn27954(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, B, C, D, E, j, b, k, o, p, g, q, r, d, s, l int32
	var t, c, F, e, u, G, H, I, J, v, K, L, N, h, w, i int32
	var x, y, f, z, n int32
	_ = L
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if A < 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	D = 25711912
	E = *(*int32)(unsafe.Add(a, _consts[253]))
	if E != D {
		goto e
	}
f:
	j = *(*int32)(unsafe.Add(a, _consts[263]))
	if C&-1073741825 == j {
		i = 0
		goto b
	}
	b = l0 + 68
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k != 0 {
		goto g
	}
	o = j
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	p = 1
	if k == 0 {
		i = p
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	q = j | 1073741824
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
	F = m.G0
	e = F - 16
	m.G0 = e
	u = -100
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if G != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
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
	v = u + 4
	if v != 0 {
		u = v
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K != c {
		goto a
	}
o:
	L = Fn28033(m, b, c, 0)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N == c {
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
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		n = x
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
	n = x
c:
	return int32(uint32(n)>>5) & 1
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = B
	goto c
e:
	Fn27835(m)
	a = m.M
	goto f
g:
	o = k
	goto h
i:
	r = g
	goto j
l:
	s = d | 1073741824
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == l {
		goto v
	}
	t = l
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if d != l {
		goto p
	}
	c = s
	goto m
v:
	t = s
	goto w
q:
	w = h
	goto r
t:
	z = f
	goto u
}
func Fn27958(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, a, d, f, g, h, i, j, k, c int32
	e = m.G0
	a = e - 16
	m.G0 = a
	d = -1
	f = Fn27957(m, l0)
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
func Fn27970(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn27969(m, l1, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
	return 0
}
func Fn28010(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.M
	var b, a, e, d, c int32
	b = 0
	if l2 == b {
		c = b
		goto a
	}
	a = l2
b:
	e = int32(*(*uint8)(unsafe.Add(f, uint32(a+(l0-1)))))
	if l1&255 != e {
		goto c
	}
	c = l0 + a - 1
a:
	return c
c:
	d = a - 1
	if d != 0 {
		a = d
		goto b
	}
	c = b
	goto a
}
func Fn28033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var c, a, d, b int32
	c = m.G0
	a = c - 16
	m.G0 = a
	if l2&-3|l0&3 != 0 {
		b = -28
		goto a
	}
	d = *(*int32)(unsafe.Add(e, uint32(l0)))
	if l1 != d {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = a + 16
	return b
b:
	b = -6
	goto a
}
