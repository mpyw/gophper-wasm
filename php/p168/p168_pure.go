//go:build !arm64 && !amd64

package p168

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p167"
	"math"
	"unsafe"
)

func Fn136(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, A, b, B, n, C, c, D, E, o, F, G, d, H, I, p int32
	var J, K, e, L, q, r, N, O, f, g, s, t, u, v, P, Q int32
	var h, w, x, i, j int32
	var k, y, z, R, S, T int64
	l = 0
	A = m.G0
	b = A - 16
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 3 {
		goto h
	}
	c = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 4 {
		goto i
	}
	o = 1
	F = Fn9553(m, c, b+12, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		f = c
		g = o
		goto b
	}
j:
	d = l0 - -64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H == 4 {
		goto k
	}
	p = 2
	J = Fn9553(m, d, b+8, p)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		f = d
		g = p
		goto b
	}
l:
	e = l0 + 80
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if L == 4 {
		goto m
	}
	r = 3
	N = Fn9553(m, e, b+4, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto n
	}
	f = e
	g = r
b:
	s = f
	t = g
	u = 9
o:
	v = 0
	Fn9530(m, u, t, v, v, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
d:
	if 4294934529 <= uint32(h-32768) {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
n:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = Q
	goto d
h:
	n = 3
	Fn9529(m, n, n)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		s = l
		t = l
		u = 1
		goto o
	}
a:
	return
i:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	goto j
k:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	goto l
m:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	h = q
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
p:
	k = base.I64_extend_i32_u(h)
	y = int64(*(*int32)(unsafe.Add(a, uint32(b)+12)))
	z = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	w = 0
	if uint64(y-13) < 18446744073709551604 {
		j = w
		goto e
	}
	if z <= 0 {
		j = w
		goto e
	}
	if k&3 == 0 {
		goto s
	}
f:
	i = 9367280
g:
	T = int64(*(*int32)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(y)<<2))))
	j = base.B2i32(z <= T)
e:
	if j != 0 {
		goto r
	}
	goto q
s:
	x = 9367216
	R = base.I64_rem_s(k, int64(100))
	if R != 0 {
		i = x
		goto g
	}
	S = base.I64_rem_s(k, int64(400))
	if S == 0 {
		i = x
		goto g
	}
	goto f
	goto f
}
func Fn179(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, p, z, c, A, d, b, B, C, e, D, q, E, i, j, r int32
	var s, t, f, u, g, v, F, k, G, H, I, J, l, K, n, o int32
	var L, N, h, O, P, Q, w, R, S, T, U, V, x, W, X int32
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 1 {
		goto e
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 8 {
		goto f
	}
	k = b
g:
	if k == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn9530(m, 3, 1, H+16, 0, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
e:
	p = 1
	Fn9529(m, p, p)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return
	}
a:
	return
b:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = Fn88(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = l - 8
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h-8))))
	if O == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(h-16)))
	R = *(*int32)(unsafe.Add(a, uint32(h-12)))
	if R == 2 {
		goto k
	}
	U = Fn357(m, o, w)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	x = U
l:
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn325(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	return
f:
	if b == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if e == b {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if D&1 != 0 {
		goto m
	}
	t = e
n:
	f = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(f == b)
	if f == b {
		g = u
		goto c
	}
	if f != 0 {
		t = f
		goto n
	}
	g = u
c:
	v = g
o:
	if v != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	k = F
	goto g
m:
	q = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if q == 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = E
	j = q - 1
q:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	s = base.B2i32(r == b)
	if r == b {
		g = s
		goto c
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto q
	}
	g = s
	goto c
p:
	v = 0
	goto o
h:
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
i:
	L = *(*int32)(unsafe.Add(a, uint32(l)+16))
	Fn151(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
j:
	P = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Fn151(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
k:
	S = Fn358(m, o, w)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	x = S
	goto l
}
func Fn431(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, e, i, j, k, f, l, n, o, p, b, q, r, s, t, u int32
	var v, w, x, y, z, A, B, c, C, D, d, E, g, F, G, H int32
	var I, J, K int32
	_, _, _, _, _ = o, s, x, A, G
	h = m.G0
	e = h - 16
	m.G0 = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = k - 8
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == 0 {
		goto d
	}
	b = Fn14296(m, 23331388)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = Fn13676(m, b, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto f
	}
	c = Fn14304(m, b, 3, 0, e+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d = Fn9490(m, c&-8+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	if c != 0 {
		goto g
	}
h:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(c+g))) = uint8(F)
	G = Fn14297(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn11261(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	Fn9581(m, l1, 8699284, 3, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	return
c:
	Fn9528(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	return
d:
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = Fn9987(m, n, 8892710, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = Fn9987(m, r, 8666091, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	x = Fn14297(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = Fn9987(m, z, 8666091, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
g:
	base.MemoryCopy(m, g, D, c)
	goto h
}
func Fn709(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, c, o, p, q, d, r, f, s, t, u, v, w, x, e int32
	var g, y, h, i, j, z, k, A, l, B, C, D, E, F, G, H int32
	var I int32
	_ = w
	n = m.G0
	b = n - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 24
	p = Fn9565(m, o, 9053415, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	d = c - 72
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if r == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if u == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = Fn9574(m, l1, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e-12))) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
	h = 16
	i = e - h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = c - 68
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	A = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = Fn19979(m, z, k+h, A, i, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l != 0 {
		goto e
	}
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(e-8))) = uint8(H)
	Fn11522(m, c-32, b+28)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	f = 0
	Fn11878(m, f, 8916504, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = Fn19995(m, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	Fn697(m, d, l, 8570376, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn11805(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn753(m *base.Module, l0 int32) {
	a := m.M
	var i, v, w, c, j, k, l, g, n, h, x, d, y, z, o, A int32
	var B, e, p, C, q, D, r, s, f, E, F, G, H, I, b, J int32
	var t, u, K, L, N, O, P, Q int32
	_ = G
	i = 0
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < i {
		goto e
	}
	c = l0 - 8
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j != 0 {
		goto f
	}
g:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(l0-12))) = -1
	s = l0 - 20
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	if f == r {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if E == 1 {
		goto h
	}
	b = f
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = J - 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	u = b + 16
	if t == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if N&-1008 != 0 {
		goto b
	}
	Fn11215(m, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	Fn11604(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	Q = m.G0
	m.G0 = Q + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	k = l0 - 12
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < l {
		goto k
	}
	q = j
l:
	Fn9443(m, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto g
k:
	g = 0
	n = i
	h = l
m:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(x+g)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if y&64 != 0 {
		e = h
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	o = z - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		e = h
		goto d
	}
	Fn9443(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	e = B
d:
	p = n + 1
	if p < e {
		g = g + 4
		n = p
		h = e
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	q = C
	goto l
a:
	return
h:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = Fn19974(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	b = I
	goto i
j:
	Fn11600(m, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn11604(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn802(m *base.Module) {
	a := m.M
	var j, b, k, l, n, h, o, f, p, g, q, r, s, t, e, u int32
	var c, d, v, i, w, x, y, z int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	switch k {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
d:
	l = Fn766(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	if h == 0 {
		goto e
	}
f:
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[4])) = uint8(o)
	f = Fn9002(m, 8667649, 23, 445, h, 112)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	g = Fn9498(m, 1, 136)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = 435
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 436
	Fn9007(m, f, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9003(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	if e == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if u == 0 {
		goto b
	}
	c = Fn28022(m, e)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto g
	}
h:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn9004(m, b, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	*(*int32)(unsafe.Add(a, _consts[3])) = 16384
	goto d
a:
	return
e:
	*(*int32)(unsafe.Add(a, _consts[3])) = 16384
	goto f
g:
	base.MemoryCopy(m, i, e, c)
	goto h
}
func Fn892(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, ab, ac, f, n, h, ad, z, e, o, A, p, q, B, ae, af int32
	var r, C, D, E, F, G, b, c, ag, d, ah, H, ai, aj, I, ak int32
	var al, J, am, an, K, ao, ap, L, aq, ar, N, as, at, O, au, av int32
	var P, Q, R, i, s, t, g, aw, u, v, ax, ay, w, S, T, az int32
	var U, V, W, j, k, X, x, Y, aA, aB, Z, aC, aa, y, aD int32
	if l0 == 0 {
		y = *(*int32)(unsafe.Add(a, _consts[6]))
		aD = *(*int32)(unsafe.Add(a, uint32(y)+12))
		*(*int32)(unsafe.Add(a, uint32(y)+12)) = aD + 1
		return y
	}
	if l0 == -2147483648 {
		goto d
	}
	R = l0 >> 31
	i = l0 ^ R - R
	s = i
	t = -1
e:
	g = t + 1
	aw = base.I32_div_u_s(s, int32(10))
	if 9 < uint32(s) {
		s = aw
		t = g
		goto e
	}
	u = t + 2
	v = Fn894(m, u, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = ay + g
	if g&1 != 0 {
		goto f
	}
	S = 10
	T = base.I32_div_u_s(i, S)
	az = i - T*S
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(az)
	U = w
	V = T
	W = g
g:
	if g == 0 {
		goto b
	}
	j = U - 2
	k = V
	X = W
h:
	x = 10
	Y = base.I32_div_u_s(k, x)
	aA = base.I32_rem_u_s(Y, x)
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aA)
	aB = k - Y*x
	*(*uint8)(unsafe.Add(a, uint32(j+1))) = uint8(aB)
	Z = 2
	aC = base.I32_div_u_s(k, int32(100))
	aa = X - Z
	if aa != 0 {
		j = j - Z
		k = aC
		X = aa
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = int32(uint32(l0) >> 31)
	return v
d:
	l = Fn894(m, 10, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f = 9163791
	n = ac
	h = 9163781
i:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ad ^ 808464432
	z = 4
	e = h + z
	o = n + z
	if uint32(h+8) <= uint32(f) {
		n = o
		h = e
		goto i
	}
	if uint32(f) <= uint32(e) {
		goto c
	}
	A = (f - e) & 7
	if A == 0 {
		goto j
	}
	p = o
	q = e
	B = A
k:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	af = ae ^ 48
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(af)
	r = 1
	C = q + r
	D = p + r
	E = B - r
	if E != 0 {
		p = D
		q = C
		B = E
		goto k
	}
	F = D
	G = C
l:
	if 4294967288 < uint32(e-f) {
		goto c
	}
	b = F
	c = G
m:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	d = 48
	ah = ag ^ d
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ah)
	H = 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c+H))))
	aj = ai ^ d
	*(*uint8)(unsafe.Add(a, uint32(b+H))) = uint8(aj)
	I = 2
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c+I))))
	al = ak ^ d
	*(*uint8)(unsafe.Add(a, uint32(b+I))) = uint8(al)
	J = 3
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c+J))))
	an = am ^ d
	*(*uint8)(unsafe.Add(a, uint32(b+J))) = uint8(an)
	K = 4
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c+K))))
	ap = ao ^ d
	*(*uint8)(unsafe.Add(a, uint32(b+K))) = uint8(ap)
	L = 5
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c+L))))
	ar = aq ^ d
	*(*uint8)(unsafe.Add(a, uint32(b+L))) = uint8(ar)
	N = 6
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c+N))))
	at = as ^ d
	*(*uint8)(unsafe.Add(a, uint32(b+N))) = uint8(at)
	O = 7
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c+O))))
	av = au ^ d
	*(*uint8)(unsafe.Add(a, uint32(b+O))) = uint8(av)
	P = 8
	Q = c + P
	if Q != f {
		b = b + P
		c = Q
		goto m
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 1
	return l
a:
	return 0
j:
	F = o
	G = e
	goto l
f:
	U = w + 1
	V = i
	W = u
	goto g
}
func Fn1229(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, u, c, i, v, j, w, f, x, y, k, l, z, n, o, p int32
	var q, A, g, b, d, r, B, C, D, s, E, e, F, t, G, H int32
	var I, J, K int32
	h = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	i = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != i {
		goto d
	}
	f = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 6 {
		goto e
	}
	k = 1
	l = Fn9547(m, f, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l != 0 {
		g = l
		goto c
	}
	n = 9
	o = f
	p = k
	q = 4
f:
	Fn9530(m, n, p, 0, q, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = b - 16
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e = Fn1223(m, d, s, g+16, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if e == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if H == 18 {
		goto i
	}
	Fn1511(m, e, l1, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
d:
	j = 1
	Fn9529(m, j, j)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		n = i
		o = h
		p = h
		q = 0
		goto f
	}
a:
	return
e:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	g = y
	goto c
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	Fn11878(m, 0, 9036108, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
h:
	t = *(*int32)(unsafe.Add(a, uint32(b-12)))
	if t == 0 {
		goto j
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(t)+24)))
	if G == 2 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 1
	Fn1559(m, s, e, l1, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1238(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, d, e, s, t, u, v, w, x int32
	var y, z, c, A, f, B, C, D, E, F, g, G, h, H, I, J int32
	var i, K, j, L int32
	_ = x
	k = m.G0
	b = k - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	n = Fn9565(m, l, 9067644, b+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if q < 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = d - 16
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = Fn9574(m, l1, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = Fn9467(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	Fn11260(m, c, f, f, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	D = *(*int32)(unsafe.Add(a, uint32(d-12)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+25)))
	Fn1583(m, c, C+16, base.B2i32(E<<8 == 256))
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = z - 16
	G = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if G == 0 {
		goto e
	}
	i = 0
	Fn1449(m, e, g, i, i, i, 9908080)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+42)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
b:
	m.G0 = b + 32
	return
a:
	return
c:
	Fn9538(m, 1, 8751287, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
d:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	Fn11878(m, 0, 9036108, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
e:
	h = 0
	Fn1449(m, e, g, h, h, h, 9908224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn11320(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn9487(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1249(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, E, j, o, F, G, H, I, p, J, k, e, f int32
	var c, q, r, s, K, t, l, n, u, L, v, g, N, w, d, O int32
	var P, x, y, h, z, Q, A, i, R, S, T int32
	B = m.G0
	b = B - 48
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 36
	D = Fn9565(m, C, 8580686, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == -1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if o == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	p = *(*int32)(unsafe.Add(a, uint32(j-12)))
	if p != 0 {
		goto j
	}
	k = 0
k:
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if k != 0 {
		goto l
	}
	q = c
m:
	if I != 0 {
		goto n
	}
	r = q
o:
	s = Fn12553(m, e, f, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if s == 0 {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[S].(func(*base.Module, int32))(m, s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
c:
	m.G0 = b + 48
	return
b:
	return
i:
	F = *(*int32)(unsafe.Add(a, uint32(j)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	Fn11878(m, 0, 9036108, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto c
j:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p)+24)))
	k = base.B2i32(J == 2)
	goto k
l:
	q = 0
	goto m
n:
	r = c
	goto o
p:
	if k != 0 {
		goto d
	}
	t = 9213899
	if c == t {
		goto r
	}
	if c == 0 {
		goto s
	}
	l = c
	n = t
t:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if u != L {
		goto u
	}
	v = 1
	if u != 0 {
		l = l + v
		n = n + v
		goto t
	}
	g = 1
e:
	if g == 0 {
		goto d
	}
	if e == 0 {
		goto a
	}
	if f != 0 {
		goto v
	}
w:
	w = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if w == 0 {
		goto a
	}
	d = w
x:
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if O != 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if P == 0 {
		goto f
	}
	i = d
g:
	if i == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if R != 0 {
		goto q
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
r:
	g = 1
	goto e
s:
	g = 0
	goto e
u:
	g = 0
	goto e
a:
	i = 0
	goto g
y:
	y = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if y == 0 {
		goto a
	}
	h = y
z:
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if z == 0 {
		goto h
	}
	Q = Fn12692(m, f, z)
	a = m.M
	if Q == 0 {
		goto h
	}
	i = h
	goto g
v:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if N != 0 {
		goto y
	}
	goto w
f:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x != 0 {
		d = x
		goto x
	}
	goto a
h:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if A != 0 {
		h = A
		goto z
	}
	goto a
	goto a
}
func Fn1250(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, u, d, g, v, w, x, y, z, c, A, B, h int32
	var i, j, C, D, e, k, E, l, F, G, n, o, p, H, f, q int32
	r = m.G0
	b = r - 48
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 39
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	t = Fn9565(m, s, 8992192, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if g == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = Fn12550(m, y, z, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(d-12)))
	if h != 0 {
		goto g
	}
h:
	j = 9909848
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	Fn1206(m, 8, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
d:
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	Fn11878(m, 0, 9036108, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
j:
	e = *(*int32)(unsafe.Add(a, uint32(d-12)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+40))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
	if E == 1 {
		goto k
	}
	if k != 2 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Fn12623(m, F, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 0
l:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
c:
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	p = 2
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if H == p {
		goto m
	}
	f = 3
n:
	if uint32(f) < uint32(o) {
		goto o
	}
	q = f
p:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	goto b
e:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if B != 16 {
		goto j
	}
	goto f
g:
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i != 0 {
		j = i
		goto i
	}
	goto h
k:
	l = 2
	if k != l {
		n = l
		goto l
	}
	goto c
m:
	f = p
	goto n
o:
	q = o
	goto p
}
func Fn1266(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, v, R, d, S, e, b, T, n, f, U, w, V, o, p, x int32
	var y, z, g, A, h, B, W, q, i, c, X, Y, Z, j, aa, C int32
	var ab, r, s, D, E, F, k, G, l, H, ac, t, I, ad, ae, u int32
	var J, K, L, af, ag, N, O, P, ah, ai int32
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Q != 2 {
		goto g
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[9]))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T == 8 {
		goto h
	}
	u = b
i:
	J = 1
	if u != 0 {
		goto j
	}
	K = J
	L = e
k:
	Fn9530(m, 9, K, 0, 18, L)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return
g:
	v = 2
	Fn9529(m, v, v)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		return
	}
a:
	return
b:
	Fn1264(m, l0, l1, Y, i)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	return
e:
	Fn9530(m, 3, N, P, 0, O)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	return
j:
	ag = *(*int32)(unsafe.Add(a, uint32(u)+4))
	N = J
	O = e
	P = ag + 16
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
		q = n
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if f == b {
		q = n
		goto f
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if U&1 != 0 {
		goto l
	}
	z = f
m:
	g = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(g == b)
	if g == b {
		h = A
		goto c
	}
	if g != 0 {
		z = g
		goto m
	}
	h = A
c:
	B = h
n:
	if B == 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	q = W
f:
	i = l0 - -64
	c = *(*int32)(unsafe.Add(a, _consts[10]))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if X == 8 {
		goto p
	}
	t = c
q:
	I = 2
	if t == 0 {
		K = I
		L = i
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)+4))
	N = I
	O = i
	P = ad + 16
	goto e
o:
	ae = *(*int32)(unsafe.Add(a, _consts[9]))
	u = ae
	goto i
l:
	w = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if w == 0 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+288))
	o = V
	p = w - 1
s:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	y = base.B2i32(x == b)
	if x == b {
		h = y
		goto c
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto s
	}
	h = y
	goto c
r:
	B = 0
	goto n
p:
	Y = *(*int32)(unsafe.Add(a, uint32(q-8)))
	if c == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	j = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if j == c {
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aa&1 != 0 {
		goto t
	}
	F = j
u:
	k = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.B2i32(k == c)
	if k == c {
		l = G
		goto d
	}
	if k != 0 {
		F = k
		goto u
	}
	l = G
d:
	H = l
v:
	if H != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[10]))
	t = ac
	goto q
t:
	C = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if C == 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)+288))
	r = ab
	s = C - 1
x:
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	E = base.B2i32(D == c)
	if D == c {
		l = E
		goto d
	}
	if s != 0 {
		r = r + 4
		s = s - 1
		goto x
	}
	l = E
	goto d
w:
	H = 0
	goto v
}
func Fn1368(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, h, i, o, b, p, f, j, q, r, s, g, t, d, e int32
	var u, k, v, w, x, c, y int32
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto e
	}
	h = 0
	if l0 == h {
		b = h
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		b = h
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	b = o
d:
	if b == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(f) <= 18 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	c = 0
a:
	y = m.G0
	m.G0 = y + 32
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn1206(m, 11, 1)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		c = -1
		goto a
	}
b:
	return 0
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = Fn12523(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if g != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	c = 0
	goto a
c:
	Fn1562(m, b, l1, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	c = 0
	goto a
k:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if q != 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	c = 0
	goto a
g:
	if int32(1)<<(uint(f)%32)&412 != 0 {
		goto c
	}
	if f == 1 {
		goto k
	}
	if f == 18 {
		goto i
	}
	goto h
j:
	d = Fn28022(m, g)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	k = e + 16
	if d != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[w].(func(*base.Module, int32))(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = 0
	goto a
l:
	base.MemoryCopy(m, k, g, d)
	goto m
}
func Fn1549(m *base.Module, l0 int32) {
	a := m.M
	var q, r, e, s, t, f, u, g, b, v, h, c, w, i, j, x int32
	var y, z, A, k, B, l, C, D, E, F, n, d, G, o, p, H int32
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto g
	}
	e = m.G0
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(e) <= uint32(s) {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto b
	}
	b = g
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch v - 1 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p != 0 {
		b = p
		goto d
	}
b:
	m.G0 = e
	H = m.G0
	m.G0 = H + 32
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	t = *(*int32)(unsafe.Add(a, _consts[12]))
	if t != 0 {
		goto b
	}
	f = 0
	Fn11878(m, f, 9138415, f)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto b
	}
a:
	return
i:
	Fn1549(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if n == 0 {
		goto c
	}
	d = n
k:
	Fn1549(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if o != 0 {
		d = o
		goto k
	}
	goto c
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if h == 0 {
		goto e
	}
	c = h
l:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w != 3 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	j = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if j != 0 {
		goto m
	}
n:
	Fn12516(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z == 0 {
		goto o
	}
p:
	if i != 0 {
		c = i
		goto l
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if k != 0 {
		goto q
	}
r:
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn12516(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if D == 0 {
		goto s
	}
f:
	if l == 0 {
		goto b
	}
	b = l
	goto d
m:
	Fn12543(m, b, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto n
o:
	Fn12477(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto p
q:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if B != 0 {
		goto c
	}
	goto r
s:
	Fn12477(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1589(m *base.Module, l0 int32) {
	a := m.M
	var o, t, b, u, v, g, w, x, y, z, A, c, h, i, j, p int32
	var B, q, d, C, r, D, E, F, e, G, H, I, k, J, K, s int32
	var f, L, N, O, P, l, n, Q, R, S, T, U, V int32
	o = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	g = Fn12550(m, v, 8514011, o)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if x == 0 {
		goto c
	}
	y = Fn403(m, g, b+14)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if c == h {
		goto h
	}
	if c == 0 {
		goto i
	}
	if h == 0 {
		goto j
	}
	i = c
	j = h
k:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if p != B {
		goto l
	}
	q = 1
	if p != 0 {
		i = i + q
		j = j + q
		goto k
	}
	d = 1
b:
	if d != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = C + 1
	if r != 0 {
		goto m
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn9443(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn11320(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = 0
	Fn11260(m, l0, e, e, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	k = Fn12550(m, I, 8514011, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if k != 0 {
		goto o
	}
p:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(s)
	l = e
	n = s
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if Q != 1 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[R].(func(*base.Module, int32))(m, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	if T == 1 {
		goto q
	}
f:
	m.G0 = b + 16
	return
c:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(A)
	c = o
	goto g
a:
	return
h:
	d = 1
	goto b
i:
	d = 0
	goto b
j:
	d = 0
	goto b
l:
	d = 0
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = r
	goto n
r:
	f = Fn403(m, k, b+15)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if f == 0 {
		goto s
	}
	Fn1583(m, l0, f, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn9499(m, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = O
	n = f
	goto e
o:
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if K != 0 {
		goto r
	}
	goto p
s:
	l = e
	n = 0
	goto e
q:
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[U].(func(*base.Module, int32))(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1658(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, p, q, b, e, r, s, t, u, d, v, w, x, f, y int32
	var z, A, B, g, C, D, E, h, c, F, i, j, G, k, H, I int32
	var J, l, K, L, N, O, P int32
	_ = H
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	if p != 0 {
		goto d
	}
	e = 9328445
e:
	r = *(*int32)(unsafe.Add(a, _consts[14]))
	s = *(*int32)(unsafe.Add(a, _consts[15]))
	m.T0[s].(func(*base.Module, int32, int32, int32))(m, r, e, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn1632(m, l0, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
f:
	P = m.G0
	m.G0 = P + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d = Fn1636(m, l0, l1, 1, b+24)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(x)+108))
	y = Fn28022(m, f)
	a = m.M
	z = Fn11258(m, w, f, y)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(B)+104))
	C = Fn28022(m, g)
	a = m.M
	D = Fn1637(m, b, A, l0, d, l1, g, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
i:
	if D != 0 {
		goto j
	}
b:
	goto f
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if b != 0 {
		goto g
	}
	e = 9307237
	goto e
a:
	return
h:
	if l1 != 0 {
		goto k
	}
l:
	Fn9443(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto i
k:
	h = l1
	c = d
m:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if uint32((F-7)&255) <= 1 {
		goto n
	}
	Fn11805(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
o:
	l = h - 1
	if l != 0 {
		h = l
		c = c + 16
		goto m
	}
	goto l
n:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i == 0 {
		goto p
	}
	k = i
q:
	H = Fn11309(m, k, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto o
p:
	j = Fn11261(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = j
	goto q
j:
	L = Fn13252(m, 9357320)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn13234(m, l0, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1666(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, i, k, c, q, l, n, e, r, s, o, t, u, j, v, w int32
	var f, g, x, d, y, z, p, A, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if k == 0 {
		e = i
		goto a
	}
	c = k
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch q - 1 {
	case 0:
		goto e
	case 1, 2:
		goto c
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1122
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	return c
a:
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	s = *(*int32)(unsafe.Add(a, uint32(r)+48))
	o = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if o == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1122
	j = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if j != 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = w
	g = 0
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn2968(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	if g != 0 {
		goto j
	}
k:
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if z == 1 {
		goto l
	}
d:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = d
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	h = d
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	return h
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if n != 0 {
		c = n
		goto b
	}
	e = c
	goto a
e:
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if l != 0 {
		c = l
		goto b
	}
	goto c
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if t != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(l0))) = u
		return i
	}
	return 0
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = v
	h = j
	goto m
i:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = d
	goto k
l:
	p = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if p != 0 {
		f = p
		g = d
		goto h
	}
	goto d
	goto d
}
func Fn1809(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, B, C, o, D, E, F, G, H, I, J, K, L int32
	var N, O, p, c, P, Q, R, S, q, d, r, T, U, g, h, V int32
	var s, i, t, e, f, W, u, X, Y, v, j, w, k, l, x, n int32
	_, _, _ = G, L, T
	y = m.G0
	b = y - 16
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	A = Fn9565(m, z, 9038157, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == -1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch C {
	case 0:
		goto h
	case 1:
		c = 25537904
		goto a
	case 2:
		goto i
	default:
	case 4:
		goto j
	case 5:
		goto k
	}
	Fn9538(m, 1, 8470210, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[12]))
	if S != 0 {
		goto c
	}
	n = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
c:
	m.G0 = b + 16
	return
b:
	return
l:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r == 0 {
		goto m
	}
	g = r
n:
	h = *(*int32)(unsafe.Add(a, uint32(q)+16))
	V = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = *(*int32)(unsafe.Add(a, uint32(h+(V|g)<<2)))
	if s == -1 {
		goto o
	}
	i = s + h
	t = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if t == d {
		k = i
		goto f
	}
	e = i
	f = t
p:
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if W != g {
		goto d
	}
	if f == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u != X {
		goto d
	}
	Y = Fn28009(m, f+16, d+16, u)
	a = m.M
	if Y == 0 {
		k = e
		goto f
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v == -1 {
		goto q
	}
	j = v + h
	w = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if w != d {
		e = j
		f = w
		goto p
	}
	k = j
f:
	l = k
g:
	if l != 0 {
		goto r
	}
	x = 2
s:
	n = x
	goto e
a:
	P = *(*int32)(unsafe.Add(a, _consts[12]))
	if P != 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if Q == 7 {
		goto l
	}
	n = 2
	goto e
j:
	I = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if I == 1 {
		goto t
	}
u:
	O = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if O != 0 {
		goto v
	}
	p = 25635736
w:
	c = p
	goto a
k:
	o = 25537952
	D = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if D != 1 {
		c = o
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[18]))
	F = *(*int32)(unsafe.Add(a, uint32(E)+292))
	G = Fn9860(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	c = o
	goto a
i:
	c = 25537920
	goto a
h:
	c = 25537888
	goto a
t:
	J = *(*int32)(unsafe.Add(a, _consts[18]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+296))
	L = Fn9860(m, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto u
v:
	p = 25537936
	goto w
m:
	T = Fn11774(m, d)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = U
	goto n
o:
	l = 0
	goto g
q:
	l = 0
	goto g
r:
	x = 3
	goto s
}
func Fn2013(m *base.Module, l0 float64, l1 float64) float64 {
	if base.F64_lt(l0, float64(-2)) != 0 {
		return float64(0)
	}
	if base.F64_lt(l0, float64(-1)) != 0 {
		return base.F64_mul(base.F64_add(base.F64_mul(l0, base.F64_add(base.F64_mul(l0, base.F64_add(l0, float64(5))), float64(8))), float64(4)), float64(0.5))
	}
	if base.F64_lt(l0, float64(0)) != 0 {
		return base.F64_mul(base.F64_add(base.F64_mul(base.F64_mul(l0, l0), base.F64_add(base.F64_mul(l0, float64(-3)), float64(-5))), float64(2)), float64(0.5))
	}
	if base.F64_lt(l0, float64(1)) != 0 {
		return base.F64_mul(base.F64_add(base.F64_mul(base.F64_mul(l0, l0), base.F64_add(base.F64_mul(l0, float64(3)), float64(-5))), float64(2)), float64(0.5))
	}
	if base.F64_lt(l0, float64(2)) == 0 {
		return float64(0)
	}
	return base.F64_mul(base.F64_add(base.F64_mul(l0, base.F64_add(base.F64_mul(l0, base.F64_sub(float64(5), l0)), float64(-8))), float64(4)), float64(0.5))
}
func Fn2147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float32) int32 {
	a := m.M
	var B, b, e, f, g, h, i, j, c, C, d, D, k, E, F, l int32
	var G, H, n, I, J, o, p, q, r, s, t, u, v, w, x, y int32
	var z int32
	var A float32
	B = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	if B != 0 {
		b = 255
		e = 24
		f = 127
		g = 8
		h = 16
		o = int32(uint32(l2)>>(uint(h)%32)) & b
		p = l2 & b
		q = l1 & b
		r = int32(uint32(l1)>>(uint(g)%32)) & b
		s = int32(uint32(l2)>>(uint(e)%32)) & f
		t = int32(uint32(l1)>>(uint(e)%32)) & f
		u = int32(uint32(l2)>>(uint(g)%32)) & b
		v = int32(uint32(l1)>>(uint(h)%32)) & b
	} else {
		i = l0 + 6200
		j = 2
		c = l2 << (uint(j) % 32)
		C = *(*int32)(unsafe.Add(a, uint32(i+c)))
		d = l1 << (uint(j) % 32)
		D = *(*int32)(unsafe.Add(a, uint32(i+d)))
		k = l0 + 2064
		E = *(*int32)(unsafe.Add(a, uint32(k+c)))
		F = *(*int32)(unsafe.Add(a, uint32(d+k)))
		l = l0 + 1040
		G = *(*int32)(unsafe.Add(a, uint32(l+c)))
		H = *(*int32)(unsafe.Add(a, uint32(d+l)))
		n = l0 + 16
		I = *(*int32)(unsafe.Add(a, uint32(n+c)))
		J = *(*int32)(unsafe.Add(a, uint32(n+d)))
		o = I
		p = E
		q = F
		r = H
		s = C
		t = D
		u = G
		v = J
	}
	A = base.F32_div(l3, float32(100))
	w = r - u
	x = v - o
	y = q - p
	z = (t - s) << 1
	return base.B2i32(w*w+x*x+y*y+z*z <= base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_mul(A, A), float32(260100))))
}
func Fn2283(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, c int64
	var e, g, h, l, i, j, k, n, f int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	if l1 == 0 {
		goto a
	}
	e = Fn11258(m, l1, 8934631, 4)
	a = m.M
	if e == 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if g == 10 {
		goto b
	}
	i = e
	j = g
c:
	if j&255 == 4 {
		goto d
	}
	k = 0
	Fn8929(m, k, 8192, 9213121, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
a:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -8796714834081922008
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1640531535
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f - 2048144777
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f + 606290984
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 1640531535
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	i = h + 8
	j = l
	goto c
e:
	return
}
func Fn2620(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, k, b, l, n, o, p, g, q, r, s, t, h, u, v, c int32
	var i, w, d, j, x, y, e, z, A, B, C, D, E, F int32
	var G float64
	f = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	Fn2376(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 44
	if o == 8 {
		goto c
	}
	g = 0
d:
	q = Fn9566(m, n, g, 8715810, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 24 <= uint32(s) {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	i = c - 16
	Fn2376(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if d == 0 {
		goto f
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+32))
	y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = c - 12
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+44))
	B = m.T0[A].(func(*base.Module, int32, float64, int32, int32) int32)(m, d, G, y, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[21])) = D
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < E {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
b:
	m.G0 = b + 48
	return
a:
	return
c:
	g = l0 + 16
	goto d
e:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if t == 8 {
		goto h
	}
	h = 3
i:
	Fn9538(m, h, 8890048, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
h:
	h = 2
	goto i
f:
	j = 0
	Fn11878(m, j, 8622578, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	Fn2384(m, i, 8924711)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2639(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, n, b, o, p, q, r, s, g, h, t, u, v, d, i, w int32
	var c, j, x, y, z, A, B, C, k, e, D, E, F, G, H, I int32
	var J, l int32
	var K float64
	f = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	Fn2376(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	g = 16
	*(*int32)(unsafe.Add(a, uint32(b))) = b + g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 23
	if r == 8 {
		goto c
	}
	h = 0
d:
	t = Fn9566(m, q, h, 9290183, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	i = d - 16
	Fn2376(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if c == 0 {
		goto e
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	if y == 1 {
		goto f
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+24))
	e = d - 12
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+104))
	F = m.T0[E].(func(*base.Module, int32, float64, int32) int32)(m, c, K, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[21])) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < I {
		goto g
	}
	if F != 0 {
		goto h
	}
	l = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
b:
	m.G0 = b + 32
	return
a:
	return
c:
	h = l0 + g
	goto d
e:
	j = 0
	Fn11878(m, j, 8622578, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+108))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto j
	}
	k = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	goto b
j:
	k = 3
	goto k
g:
	Fn2384(m, i, 8880535)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	l = 3
	goto i
}
func Fn2741(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, u, v, w, d, i, x, j, e, k, y, l, b, z, A int32
	var f, B, n, c, C, o, D, E, g, F, p, G, H, I, h, q int32
	var J, K, r, L int32
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < 0 {
		goto d
	}
	Fn2376(m, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = d - 40
	Fn2376(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = d - 32
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if e == 0 {
		goto f
	}
	l = 0
	b = d - 36
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+80))
	f = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, l, l, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	if 1073741823 < uint32(f) {
		goto g
	}
	n = f << 2
h:
	c = Fn12180(m, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+80))
	g = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, c, f, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < p {
		goto i
	}
	H = Fn11264(m, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	if 0 < g {
		goto j
	}
c:
	Fn28045(m, c)
	a = m.M
b:
	L = m.G0
	m.G0 = L + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	Fn9528(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	k = 0
	Fn11878(m, k, 8586591, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
g:
	n = -1
	goto h
i:
	Fn2382(m, i, p, 8539041)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	Fn28045(m, c)
	a = m.M
	goto b
j:
	h = c
	q = g
k:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn9591(m, l1, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	r = q - 1
	if r != 0 {
		h = h + 4
		q = r
		goto k
	}
	goto c
	goto c
}
func Fn2822(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, t, b, j, k, u, d, l, v, n, w, x, y, o, p, q int32
	var r, s, z, f, g, h, i, A, e, B, C, D, E, F int32
	_ = E
	c = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j-3) <= 4294967293 {
		goto e
	}
	d = l0 + 48
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if l != 6 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
c:
	o = 1
	if j == o {
		e = o
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if p == 3 {
		e = 1
		goto a
	}
	q = 2
	if p == q {
		goto g
	}
	r = l0 - -64
	s = Fn9550(m, r, 2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if s != 2 {
		goto h
	}
	f = 9
	g = r
	h = q
	i = 2
d:
	Fn9530(m, f, i, 0, h, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
i:
	m.G0 = b + 16
	return
a:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = Fn2820(m, B, C, D, l1, e, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto i
h:
	e = base.B2i32(s != 0)
	goto a
g:
	e = 0
	goto a
e:
	k = 1
	Fn9529(m, k, 2)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		f = k
		g = c
		h = c
		i = c
		goto d
	}
b:
	return
f:
	if l == 4 {
		goto j
	}
	n = 1
	w = Fn9560(m, d, b+12, b+8, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		goto c
	}
	f = 9
	g = d
	h = 28
	i = n
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	goto c
}
func Fn2856(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, r, b, s, t, f, u, c, g, v, h, w, x, y, e, z int32
	var A, i, B, C, j, k, l, n, o, p, q, D, E, F, G, H int32
	var I, J, K, L int32
	d = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	Fn2376(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 2 {
		goto e
	}
	c = l0 + 48
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if g != 6 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
b:
	e = l0 - -64
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if z == 4 {
		goto g
	}
	i = 2
	B = Fn9553(m, e, b+8, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto c
	}
	j = e
	k = i
	l = 0
h:
	n = l
	o = j
	p = k
	q = 9
i:
	Fn9530(m, q, p, 0, n, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return
a:
	return
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = Fn2855(m, b+12, E, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == -1 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = Fn26779(m, I, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	goto d
e:
	f = 2
	Fn9529(m, f, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	n = 0
	o = d
	p = d
	q = 1
	goto i
f:
	if g == 4 {
		goto k
	}
	h = 1
	w = Fn9560(m, c, b+4, b, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	j = c
	k = h
	l = 28
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	goto b
g:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto d
}
func Fn2902(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var n, c, o, p, q, f, a, g, h, r, i, s, t, u, d, v int32
	var e, j, k, l int32
	n = m.G0
	c = n - 16
	m.G0 = c
	Fn2376(m, 0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = Fn2852(m, l0, c+12)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == -1 {
		goto d
	}
	f = 0
	a = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if a <= 159 {
		goto e
	}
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
	t = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[22]))))
	u = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+t<<1)+uint32(_consts[23]))))
	d = a&31 + u<<2
a:
	v = int32(*(*uint16)(unsafe.Add(b, uint32(d<<1)+uint32(_consts[23]))))
	e = base.B2i32(v&31 == 16)
c:
	j = e
h:
	if j != 0 {
		goto i
	}
	k = 2
j:
	l = k
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = l
	m.G0 = c + 16
	return
b:
	return
d:
	l = 1
	goto k
e:
	if 159 < uint32(a) {
		e = f
		goto c
	}
	g = a - 32
	if uint32(g) < 95 {
		e = f
		goto c
	}
	h = 14
	j = base.B2i32(uint32(g) < 4294967273) | base.B2i32(uint32(a-h) < uint32(h))
	goto h
f:
	r = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[23]))))
	d = a&31 + r<<2
	goto a
g:
	if uint32(a) < 56320 {
		goto l
	}
	i = 0
m:
	s = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+i)+uint32(_consts[23]))))
	d = a&31 + s<<2
	goto a
l:
	i = 640
	goto m
i:
	k = 3
	goto j
}
func Fn3059(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, B, b, C, D, g, e, h, E, l, F, n, G, H, o, I int32
	var J, i, d, K, L, N, p, O, P, q, r, f, s, t, Q, R int32
	var u, v, j, S, k, w, T, U, x, V, W, X, Y, Z, y, aa int32
	var ab, z, ac, A int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = Fn3033(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	l = g
e:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 6
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	n = b + 8
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	o = Fn3116(m, l1, n, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if o == 0 {
		goto f
	}
	A = o
g:
	return A
a:
	return 0
c:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	return 1
d:
	h = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if h != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = b
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = E
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = b
	goto i
f:
	J = 20856544
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i+d-1))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[24]))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[24]))))
	O = *(*int32)(unsafe.Add(a, _consts[25]))
	P = base.I32_rem_u_s(L*(p*p)+d, O)
	q = P << 4
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[26])))
	if r == 0 {
		goto b
	}
	f = q + 20856560
	s = r
j:
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d == t {
		goto k
	}
	if uint32(d) < uint32(t) {
		goto b
	}
l:
	R = *(*int32)(unsafe.Add(a, uint32(f)+12))
	u = R << 4
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[27])))
	if v != 0 {
		f = J + u
		s = v
		goto j
	}
b:
	j = 0
m:
	if j != 0 {
		goto n
	}
	k = 0
o:
	if k == 0 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+8))
	switch x - 5 {
	case 0, 1, 8, 9, 10, 11, 13, 14, 15, 19, 23, 24, 30, 31, 32, 33, 34, 35, 36:
		goto q
	default:
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	Fn3072(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	A = z
	goto g
k:
	Q = Fn3006(m, s, i, d)
	a = m.M
	if Q == 0 {
		goto l
	}
	j = f
	goto m
n:
	S = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = S
	goto o
p:
	w = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = w
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(T)+51)) = uint8(U)
	return w
q:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	X = Fn3013(m, V, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		y = 12
		*(*int32)(unsafe.Add(a, uint32(l0)+164)) = y
		aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		ab = 1
		*(*uint8)(unsafe.Add(a, uint32(aa)+51)) = uint8(ab)
		return y
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	return 1
}
func Fn3243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(344))
	d = p*12 + 20911452
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20911440
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(343))
	d = p*12 + 20915596
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20915584
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3247(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(345))
	d = p*12 + 20919724
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20919712
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(407))
	d = p*12 + 20923884
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20923872
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(344))
	d = p*12 + 20928780
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20928768
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(413))
	d = p*12 + 20932924
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20932912
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(368))
	d = p*12 + 20937900
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20937888
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(343))
	d = p*12 + 20942332
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20942320
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3253(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(343))
	d = p*12 + 20946460
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20946448
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3254(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(343))
	d = p*12 + 20950588
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20950576
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3255(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(343))
	d = p*12 + 20954716
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20954704
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3256(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(344))
	d = p*12 + 20958844
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20958832
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(347))
	d = p*12 + 20962988
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20962976
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3258(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(486))
	d = p*12 + 20967164
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20967152
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3259(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(380))
	d = p*12 + 20973020
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20973008
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3264(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(343))
	d = p*12 + 20977596
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20977584
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3265(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(432))
	d = p*12 + 20981820
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20981808
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3266(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(362))
	d = p*12 + 20987020
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20987008
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3267(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(373))
	d = p*12 + 20991388
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20991376
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(354))
	d = p*12 + 20995884
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20995872
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(354))
	d = p*12 + 21000156
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 21000144
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3270(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(467))
	d = p*12 + 21004428
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 21004416
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3271(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(343))
	d = p*12 + 21010044
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 21010032
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(355))
	d = p*12 + 21014332
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 21014320
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(405))
	d = p*12 + 21018604
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 21018592
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(359))
	d = p*12 + 21023484
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 21023472
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3275(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(373))
	d = p*12 + 21027804
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 21027792
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, E, k, F, G, e, o, f, l, p, q, n, r, s, t int32
	var u, v, g, c, w, h, x, i, y, j, z, A, B, H, C, D int32
	_ = F
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = d - (b + E)
	F = Fn2995(m, l1, l2, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		return 0
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e == 0 {
		return 2
	}
	if uint32(b) < uint32(d) {
		o = (d - b) & 3
		if o == 0 {
			u = e
			v = b
		} else {
			f = e
			l = b
			p = o
			for {
				q = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
				if q != 0 {
					*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(q)
					n = f + 1
				} else {
					n = f
				}
				r = 1
				s = l + r
				t = p - r
				if t != 0 {
					f = n
					l = s
					p = t
					continue
				}
				break
				break
			}
			u = n
			v = s
		}
		if uint32(b-d) <= 4294967292 {
			g = u
			c = v
			for {
				w = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
				if w != 0 {
					*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(w)
					h = g + 1
				} else {
					h = g
				}
				x = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
				if x != 0 {
					*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(x)
					i = h + 1
				} else {
					i = h
				}
				y = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
				if y != 0 {
					*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(y)
					j = i + 1
				} else {
					j = i
				}
				z = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
				if z != 0 {
					*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(z)
					A = j + 1
				} else {
					A = j
				}
				B = c + 4
				if B != d {
					g = A
					c = B
					continue
				}
				break
				break
			}
		} else {
		}
		H = *(*int32)(unsafe.Add(a, uint32(l1)))
		C = H
	} else {
		C = e
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(C+k))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = k
	return D
}
func Fn3441(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, f, e, o, g, p, q, h, r, i, j, s, t, k, u int32
	var v, b, w, x, y, z, A, B, C, D, E, F, d, G int32
	var c int64
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto d
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if f != 0 {
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if z != 1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Fn3119(m, A, C, 16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = l2
b:
	G = m.G0
	m.G0 = G + 32
	return d
d:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, E, l1, 47)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2547
	d = l1
	goto b
e:
	if f != 62 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = *(*int32)(unsafe.Add(a, uint32(e)+44))
	g = o | 2
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if p&16 != 0 {
		goto f
	}
	Fn3370(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = *(*int32)(unsafe.Add(a, uint32(h)+44))
	i = h
	j = r
g:
	if j&1 != 0 {
		goto h
	}
	k = i
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l0, k, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
	if b == 0 {
		goto j
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = y
	d = l1 + 1
	goto b
f:
	i = e
	j = g
	goto g
a:
	return 0
h:
	Fn3371(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = t
	goto i
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		d = l2
		goto b
	}
	d = l2
	goto b
}
func Fn3548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var C, s, a, i, t, D, E, b, j, f, d, u, g, k, h, F int32
	var v, G, H, I, e, w, l, x, y, n, z, o, p, q, A, J int32
	var K, r, B int32
	if l3 != 0 {
		goto e
	}
	C = m.G0
	s = 4096
	a = C - s
	m.G0 = a
	i = l0 + l1<<2
	t = a + s
	if l1 == 0 {
		goto f
	}
	b = a
	j = l0
	f = a
	d = t
g:
	u = *(*int32)(unsafe.Add(c, uint32(j)))
	if uint32(u) <= 127 {
		goto h
	}
	o = b
	p = f
	q = d
i:
	A = j + 4
	if uint32(A) < uint32(i) {
		b = o
		j = A
		f = p
		d = q
		goto g
	}
	J = Fn3538(m, l0, i, p, o, q, a, l2)
	c = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	r = J
c:
	m.G0 = a + 4096
	B = r
j:
	return B
e:
	B = l3
	goto j
f:
	D = Fn3538(m, l0, i, a, a, t, a, l2)
	c = m.M
	E = m.ExcPending
	if E == 0 {
		r = D
		goto c
	}
a:
	return 0
h:
	if uint32(f) < uint32(d) {
		goto k
	}
	g = d - b
	k = g << 1
	if b == a {
		goto l
	}
	v = Fn3535(m, b, k)
	c = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if v != 0 {
		e = v
		goto b
	}
	H = Fn3537(m, b)
	c = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	w = b
	l = H
	x = d
m:
	if l != 0 {
		y = w
		n = l
		z = x
		goto d
	}
n:
	r = 2
	goto c
d:
	*(*uint8)(unsafe.Add(c, uint32(n))) = uint8(u)
	o = y
	p = n + 1
	q = z
	goto i
k:
	y = b
	n = f
	z = d
	goto d
b:
	w = e
	l = e + g
	x = e + k
	goto m
l:
	h = Fn3534(m, k)
	c = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if h == 0 {
		goto n
	}
	if g == 0 {
		e = h
		goto b
	}
	base.MemoryCopy(m, h, b, g)
	e = h
	goto b
}
func Fn3969(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, h, q, r, s, d, e, t, u, v, w, x int32
	var y, z, c, A, i, B, C, D, E, j, F, f, g, G, H, k int32
	l = m.G0
	b = l - 48
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if o == 8 {
		goto c
	}
	h = 0
d:
	q = Fn9566(m, n, h, 9069318, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(w) <= 1 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+96))
	i = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	C = Fn11261(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	E = *(*int32)(unsafe.Add(a, uint32(c)+60))
	j = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	f = i
	g = 0
h:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn9585(m, l1, g, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = g + 1
	if j != k {
		f = f + 4
		g = k
		goto h
	}
b:
	m.G0 = b + 48
	return
c:
	h = l0 + 16
	goto d
a:
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	Fn11878(m, 0, 8916315, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4006(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, k, l, n, g, o, p, q, d, e, r, s, t, u, v int32
	var w, x, y, h, z, A, B, i, C, D, j int32
	var f int64
	c = m.G0
	b = c + -64
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if l == 8 {
		goto c
	}
	g = 0
d:
	o = Fn9566(m, k, g, 9069318, c+-16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(u) <= 1 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+84))
	f = m.T0[A].(func(*base.Module, int32) int64)(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if uint64(f) <= 2147483646 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	i = Fn11854(m, 0, 8429447, c+-32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	D = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if D&64 != 0 {
		goto h
	}
	j = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
b:
	m.G0 = b - -64
	return
c:
	g = l0 + 16
	goto d
a:
	return
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	Fn11878(m, 0, 8916315, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	Fn11878(m, 0, 8895217, c+-48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(f)
	goto b
h:
	j = 6
	goto i
}
func Fn4009(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, k, l, n, g, o, p, q, d, e, r, s, t, u, v int32
	var w, x, y, h, z, A, B, i, C, D, j int32
	var f int64
	c = m.G0
	b = c + -64
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if l == 8 {
		goto c
	}
	g = 0
d:
	o = Fn9566(m, k, g, 9069318, c+-16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(u) <= 1 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+92))
	f = m.T0[A].(func(*base.Module, int32) int64)(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if uint64(f) <= 2147483646 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	i = Fn11854(m, 0, 8429447, c+-32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	D = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if D&64 != 0 {
		goto h
	}
	j = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
b:
	m.G0 = b - -64
	return
c:
	g = l0 + 16
	goto d
a:
	return
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	Fn11878(m, 0, 8916315, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	Fn11878(m, 0, 8895217, c+-48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(f)
	goto b
h:
	j = 6
	goto i
}
func Fn4016(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, b, l, n, o, g, p, q, r, d, e, s, t, u, v int32
	var w, x, y, z, h, A, B, C, D, E, F, i, G, j, H, k int32
	f = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + -12
	if n == 8 {
		goto c
	}
	g = f
d:
	p = Fn9566(m, l, g, 8719932, c+-32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(v) <= 1 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	B = *(*int32)(unsafe.Add(a, uint32(h)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+120))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, h, A, c+-8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if H != 0 {
		goto h
	}
	k = base.B2i32(j != 0)
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
b:
	m.G0 = b - -64
	return
c:
	g = l0 + 16
	goto d
a:
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	Fn11878(m, 0, 8916315, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	Fn11878(m, 0, 8895217, c+-48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
g:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if F == 8 {
		goto j
	}
	i = 2
k:
	Fn9538(m, i, 9108868, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
j:
	i = 1
	goto k
h:
	k = j
	goto i
}
func Fn4133(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u int32
	_, _, _ = h, l, q
	c = m.G0
	a = c - 160
	m.G0 = a
	Fn7601(m)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+116)) = 8930257
	*(*int32)(unsafe.Add(b, uint32(a)+112)) = 8447745
	Fn7603(m, 2, a+112)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+100)) = 9211873
	*(*int32)(unsafe.Add(b, uint32(a)+96)) = 8669605
	Fn7603(m, 2, a+96)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[30]))
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = g
	h = Fn9116(m, a+128, 32, 8963206, a+80)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = 8533882
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = a + 128
	Fn7603(m, 2, a - -64)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[31]))
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = k
	l = Fn9116(m, a+128, 32, 8963206, a+48)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 8533856
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = a + 128
	Fn7603(m, 2, a+32)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[32]))
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = p
	q = Fn9116(m, a+128, 32, 8963206, a+16)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = 8533906
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 128
	Fn7603(m, 2, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn7604(m)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn9033(m, l0)
	b = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = a + 160
		return
	}
a:
	return
}
func Fn4302(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, q, b, g, h, r, d, s, t, i, u, v, j, k, l, n int32
	var w, e, x, y, z, A, o, p, B, c, C, D, E, F, G int32
	f = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g-4) <= 4294967292 {
		goto d
	}
	if g == 1 {
		goto b
	}
	d = l0 - -64
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if s == 4 {
		goto e
	}
	i = 2
	u = Fn9553(m, d, b+12, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto b
	}
	j = d
	k = i
	l = 9
f:
	n = 0
	Fn9530(m, l, k, n, n, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	m.G0 = b + 16
	return
b:
	e = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 4 {
		goto h
	}
	z = Fn11642(m, e, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = z
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	p = Fn12055(m, b+8)
	a = m.M
	if p < 0 {
		goto j
	}
k:
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if C != 0 {
		goto l
	}
	Fn11806(m, c+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	goto g
d:
	h = 1
	Fn9529(m, h, 3)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		j = 0
		k = f
		l = h
		goto f
	}
a:
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	goto b
h:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	o = y
	goto i
j:
	B = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[34])) = B
	goto k
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9640(m, c, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4376(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, r, b, h, i, s, d, t, u, j, v, w, k, l, n, o int32
	var x, c, p, y, z, A, B, e, C, D, f, q, E, F, G, H int32
	var I, J, K int32
	g = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(h) {
		goto e
	}
	if h == 0 {
		goto b
	}
	d = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 4 {
		goto f
	}
	j = 1
	v = Fn9553(m, d, b+12, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
	k = 9
	l = d
	n = j
g:
	o = 0
	Fn9530(m, k, n, o, o, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = c - 24
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if y == 0 {
		goto h
	}
	e = c - 80
	C = int32(*(*uint16)(unsafe.Add(a, _consts[35])))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(C)
	D = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	f = c - 88
	q = 0
	E = Fn4372(m, f, q, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn4373(m, f, l1, J, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
e:
	i = 1
	Fn9529(m, 0, i)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		k = i
		l = 0
		n = g
		goto g
	}
a:
	return
f:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	goto b
h:
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 16
	Fn11878(m, 0, 8895041, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
i:
	G = Fn28015(m, e, 9211274)
	a = m.M
	if G != 0 {
		goto j
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
j:
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn4332(m, H, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4432(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, e, q, r, s, t, u, v, w, f, x, y, z int32
	var A, g, B, C, D, E, F, h, G, H, I, J, K, L, i, N int32
	var O, d, P, Q, R, S, T, j, U, V, W, X, Y, Z, k, c int32
	var aa int32
	var l int64
	_ = R
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = *(*int32)(unsafe.Add(a, uint32(e)+856))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, e, l1+16, q)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(f)+856))
	y = *(*int32)(unsafe.Add(a, uint32(x)+124))
	l = m.T0[y].(func(*base.Module, int32) int64)(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l != -1 {
		goto f
	}
	Fn4428(m, l0, 0, 8979563, 269)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Z != 0 {
		goto g
	}
	k = 0
h:
	c = k
b:
	aa = m.G0
	m.G0 = aa + 32
	return c
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	Fn4428(m, l0, 0, 8979563, 264)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = -1
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(g)+856))
	C = *(*int32)(unsafe.Add(a, uint32(B)+36))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto c
	}
i:
	c = base.I32_wrap_i64(l)
	goto b
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(h)+856))
	H = *(*int32)(unsafe.Add(a, uint32(G)+32))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(i)+856))
	O = *(*int32)(unsafe.Add(a, uint32(N)+28))
	d = m.T0[O].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if d != 0 {
		goto k
	}
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(j)+856))
	V = *(*int32)(unsafe.Add(a, uint32(U)+36))
	W = m.T0[V].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto c
	}
	goto i
j:
	Fn4428(m, l0, 0, 8979563, 277)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = -1
	goto b
k:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+108))
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, d, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto l
g:
	k = -1
	goto h
}
func Fn4449(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, v, d, f, w, i, l, n, x, b, g, o, p, q, j, y int32
	var z, A, B, C, D, E, F, h, G, H, r, k, s, I, J, t int32
	var u, e int32
	c = 0
	v = m.G0
	d = v - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if w == c {
		e = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i <= l1 {
		e = c
		goto a
	}
	l = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if x != 0 {
		e = l
		goto a
	}
	if i <= 0 {
		e = l
		goto a
	}
	b = n
	g = c
	o = i
	p = c
b:
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j = q + g
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if z&16 != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(j)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if G&64 == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	r = q
	k = o
f:
	s = r + g
	I = *(*int32)(unsafe.Add(a, uint32(s+76)))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = I
	J = *(*int32)(unsafe.Add(a, uint32(s+40)))
	*(*int32)(unsafe.Add(a, uint32(b+4))) = J
	t = 1
	u = p + t
	if u < k {
		b = b + 12
		g = g + 96
		o = k
		p = u
		goto b
	}
	e = t
a:
	m.G0 = d + 16
	return e
c:
	A = *(*int32)(unsafe.Add(a, uint32(j+20)))
	B = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	C = Fn11854(m, 0, 8562526, d)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = C
		E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		F = *(*int32)(unsafe.Add(a, uint32(f)+8))
		r = F
		k = E
		goto f
	}
	return 0
d:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = H + 1
	goto e
}
func Fn4622(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, C, c, D, d, n, h, b, e, E, o, F, i, j, p, q int32
	var r, f, s, g, t, G, k, u, v, H, I, w, x, J, K, L int32
	var y, z, N, O, A, P, B, Q int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(l) {
		goto f
	}
	if l == 0 {
		goto c
	}
	d = l0 + 48
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if n == 8 {
		goto g
	}
	w = n
h:
	if w&255 == 1 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[37]))
	if x == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Fn9530(m, 4, 1, K+16, 0, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return
f:
	Fn9529(m, 0, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return
	}
a:
	return
j:
	B = 0
	Fn11878(m, B, 8479709, B)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
d:
	Fn27247(m, A)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
c:
	y = *(*int32)(unsafe.Add(a, _consts[38]))
	z = 0
	Fn8929(m, z, 8192, 8911708, z)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if y == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(y-16)))
	A = O
	goto d
g:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	b = *(*int32)(unsafe.Add(a, _consts[37]))
	if b == 0 {
		k = h
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if e == b {
		k = h
		goto e
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if E&1 != 0 {
		goto k
	}
	r = e
l:
	f = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(f == b)
	if f == b {
		g = s
		goto b
	}
	if f != 0 {
		r = f
		goto l
	}
	g = s
b:
	t = g
m:
	if t == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	k = G
e:
	u = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if u != 0 {
		A = u
		goto d
	}
	v = 0
	Fn11878(m, v, 8916859, v)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
n:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	w = I
	goto h
k:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = F
	j = o - 1
p:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = base.B2i32(p == b)
	if p == b {
		g = q
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto p
	}
	g = q
	goto b
o:
	t = 0
	goto m
i:
	Fn9530(m, 9, 1, 0, 19, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
}
func Fn4789(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, e, p, q, c, d, r, f, s, t, u, v, w int32
	var g, x, y, h, z, A, i, B, C, j, D, E, F, G, H, k int32
	var I, J, K, L, N int32
	_, _, _, _ = s, x, G, J
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(e)+20))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	c = e - q
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto e
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d)+228)))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if v != 1 {
		goto c
	}
	if u&128 != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[39]))
	g = 0
	x = Fn10008(m, w, g, 8401626, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
d:
	Fn9528(m)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	return
e:
	r = *(*int32)(unsafe.Add(a, _consts[39]))
	f = 0
	s = Fn10008(m, r, f, 8490653, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
c:
	h = d + 200
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if z != 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i = base.B2i32(A != 0)
g:
	if i == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn4817(m, B+200)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(j)+228)))
	E = D | 2
	*(*uint16)(unsafe.Add(a, uint32(j)+228)) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = Fn4823(m, F, b+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
f:
	i = 1
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	I = *(*int32)(unsafe.Add(a, _consts[41]))
	J = Fn10008(m, I, 0, 8580673, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4922(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, c, w, i, x, f, y, e, z, A, B, j, C, D, k, l int32
	var E, n, o, F, G, H, p, b, I, J, d, K, g, L, N, q int32
	var r, s, O, h, P, t, u, Q int32
	_ = L
	v = m.G0
	c = v - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 1 {
		goto i
	}
	e = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch z - 4 {
	case 0:
		goto j
	default:
	case 5:
		goto k
	}
	C = Fn9553(m, e, c+28, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 0 {
		goto e
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if k == 10 {
		goto l
	}
	n = e
	o = k
m:
	switch o&255 - 2 {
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
		p = 8710982
	}
C:
	b = p
a:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	Fn8929(m, 0, 2, 8681814, c+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
c:
	m.G0 = c + 32
	return
i:
	i = 1
	Fn9529(m, i, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	f = 0
	Fn9530(m, 1, f, f, f, f)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto c
	}
b:
	return
f:
	if d < 0 {
		goto D
	}
	g = 0
	L = base.B2i32(d < g)
	if d < g {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, _consts[42]))
	if N <= d {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, _consts[43]))
	if q == 0 {
		goto E
	}
	r = q + d*20
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if 0 <= s {
		h = s
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if O != 1 {
		h = d
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 8
	u = 0
F:
	if u != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	Q = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[44])) = Q
	goto c
e:
	J = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = J
	goto f
j:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	d = j
	goto f
k:
	A = Fn4921(m, e, c+28)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
A:
	p = 8705109
	goto C
o:
	b = 8780740
	goto a
n:
	b = 8800673
	goto a
v:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	b = 8493992
	goto a
z:
	b = 8896023
	goto a
y:
	b = 8891287
	goto a
s:
	b = 8414685
	goto a
x:
	b = 8839066
	goto a
w:
	b = 8839331
	goto a
u:
	b = 8869551
	goto a
r:
	b = 8758555
	goto a
q:
	b = 8494133
	goto a
p:
	b = 8459864
	goto a
t:
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b = H + 16
	goto a
l:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	n = l + 8
	o = E
	goto m
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	Fn8929(m, 0, 2, 8959761, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	*(*int32)(unsafe.Add(a, _consts[44])) = 8
	goto c
h:
	u = t
	goto F
d:
	P = Fn27804(m, h)
	a = m.M
	t = P
	goto h
g:
	if d < g {
		t = g
		goto h
	}
	h = d
	goto d
E:
	h = d
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
}
func Fn4924(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, v, b, w, j, x, c, y, k, l, z, n, d, o, A, B int32
	var p, f, C, D, q, E, F, g, h, i, r, s, t, u, G, H int32
	var I, J int32
	e = 0
	v = m.G0
	b = v - 16
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 2 {
		goto f
	}
	c = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y != 6 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n != 0 {
		d = n
		goto b
	}
	p = 0
h:
	f = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C == 4 {
		goto i
	}
	q = 2
	E = Fn9553(m, f, b+12, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto c
	}
	g = f
	h = q
	i = 0
d:
	r = g
	s = h
	t = i
	u = 9
j:
	Fn9530(m, u, s, 0, t, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	m.G0 = b + 16
	return
c:
	H = Fn8909(m, p+16, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 52
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	J = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[44])) = J
	goto e
f:
	j = 2
	Fn9529(m, j, j)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		r = e
		s = e
		t = e
		u = 1
		goto j
	}
a:
	return
b:
	o = 16
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = Fn28022(m, d+o)
	a = m.M
	if A == B {
		p = d
		goto h
	}
	g = c
	h = 1
	i = o
	goto d
g:
	k = 1
	l = Fn9547(m, c, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l != 0 {
		d = l
		goto b
	}
	g = c
	h = k
	i = 16
	goto d
i:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
}
func Fn5459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, c, n, o, p, f, d, q, r, s, t int32
	var u, v, w, x, g, y, z, A, B, C, e int32
	var D int64
	_, _ = v, B
	h = m.G0
	b = h - 48
	m.G0 = b
	i = Fn5461(m, l2, b+4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i < 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c == -1 {
		goto e
	}
	if 0 < c {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23161624
b:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if y == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	B = Fn11309(m, A, b+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	e = 0
c:
	m.G0 = b + 48
	return e
a:
	return 0
d:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if k == 0 {
		goto j
	}
	Fn9593(m, l3, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = -1
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	e = -1
	goto c
f:
	o = Fn11264(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	f = c
k:
	d = Fn5463(m, l2, b+28)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5464(m, l2, d, s, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn11309(m, u, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
m:
	g = f - 1
	if g != 0 {
		f = g
		goto k
	}
	goto b
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+158)))
	if n != 1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	goto b
l:
	Fn9593(m, b+8, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto m
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	D = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = D
	goto i
}
func Fn5597(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, f, h, q, r, i, s, t, g, u, v, w int32
	var x, y, z, j, c, d, A, k, B, e int32
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 20
	f = 2
	if o == 8 {
		goto c
	}
	h = 0
d:
	q = Fn9566(m, n, h, 8556841, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == -1 {
		e = f
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if s != 8 {
		e = f
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	g = *(*int32)(unsafe.Add(a, uint32(t-8)))
	if g == 0 {
		e = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	w = Fn5631(m, g, u, v, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = *(*int32)(unsafe.Add(a, uint32(y+z<<2)))
	c = *(*int32)(unsafe.Add(a, uint32(j)+12))
	d = Fn9490(m, c&-8+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	k = d + 16
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(c+k))) = uint8(B)
	e = 262
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	m.G0 = b + 32
	return
c:
	h = l0 + 16
	goto d
b:
	return
e:
	e = 1
	goto a
f:
	base.MemoryCopy(m, k, j+16, c)
	goto g
}
func Fn5824(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, g, i, v, w, d, j, x, k, y, e, b, z, l, n, h int32
	var f, A, B, C, o, p, c, q, D, E, F, r, G, H, I, s int32
	var t int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(u-17760)))
	i = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if i != 0 {
		v = *(*int32)(unsafe.Add(a, uint32(g)+8))
		w = *(*int32)(unsafe.Add(a, uint32(g)+16))
		d = w
		j = i
		for {
			x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
			if x == 0 {
			} else {
				k = *(*int32)(unsafe.Add(a, uint32(d)))
				y = *(*int32)(unsafe.Add(a, uint32(k)))
				*(*int64)(unsafe.Add(a, uint32(y)+164)) = 0
				e = *(*int32)(unsafe.Add(a, uint32(k)+40))
				if e == 0 {
				} else {
					b = *(*int32)(unsafe.Add(a, uint32(e)+20))
					if b == 0 {
					} else {
						z = *(*int32)(unsafe.Add(a, uint32(e)+8))
						l = 1
						n = z << (uint(l) % 32) & 8
						h = n ^ 24
						f = *(*int32)(unsafe.Add(a, uint32(e)+16))
						if b&l != 0 {
							A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
							if A != 0 {
								B = *(*int32)(unsafe.Add(a, uint32(f)))
								C = *(*int32)(unsafe.Add(a, uint32(B)))
								*(*int64)(unsafe.Add(a, uint32(C)+164)) = 0
							} else {
							}
							o = f + h
							p = b - 1
						} else {
							o = f
							p = b
						}
						if b == 1 {
						} else {
							c = o
							q = p
							for {
								D = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
								if D != 0 {
									E = *(*int32)(unsafe.Add(a, uint32(c)))
									F = *(*int32)(unsafe.Add(a, uint32(E)))
									*(*int64)(unsafe.Add(a, uint32(F)+164)) = 0
								} else {
								}
								r = c + (0 - n)
								G = int32(*(*uint8)(unsafe.Add(a, uint32(r+32))))
								if G != 0 {
									H = *(*int32)(unsafe.Add(a, uint32(r+24)))
									I = *(*int32)(unsafe.Add(a, uint32(H)))
									*(*int64)(unsafe.Add(a, uint32(I)+164)) = 0
								} else {
								}
								s = q - 2
								if s != 0 {
									c = c + h + h
									q = s
									continue
								}
								break
								break
							}
						}
					}
				}
			}
			t = j - 1
			if t != 0 {
				d = d + (v<<1&8 ^ 24)
				j = t
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn5862(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, d, N, g, O, P, l, Q, e, n, R, f, S, o, T, h int32
	var p, q, i, j, r, s, U, t, u, v, w, x, y, z, b, c int32
	var A, B, V, C, D, W, E, F, X, G, H, Y, I, J, k, K int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq int32
	var ar, as, at, au, av int64
	_ = ai
	L = m.G0
	d = L - 16
	m.G0 = d
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	g = N - 83312
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O)+120)))
	if P == 1 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e <= 1 {
		goto f
	}
	f = Fn9498(m, e, 16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[13]))
	T = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if uint32(T) < uint32(e) {
		k = -1
		goto c
	}
	h = 0
	if e == h {
		k = h
		goto c
	}
	p = o + 48
	q = e & 3
	if q == 0 {
		goto g
	}
	i = f
	j = p
	r = q
h:
	ar = *(*int64)(unsafe.Add(a, uint32(j)))
	s = 8
	U = *(*int32)(unsafe.Add(a, uint32(j+s)))
	*(*int32)(unsafe.Add(a, uint32(i+s))) = U
	*(*int64)(unsafe.Add(a, uint32(i))) = ar
	t = 16
	u = j + t
	v = i + t
	w = r - 1
	if w != 0 {
		i = v
		j = u
		r = w
		goto h
	}
	x = v
	y = u
	z = e & -4
i:
	if uint32(e) < 4 {
		k = h
		goto c
	}
	b = x
	c = y
	A = z
j:
	as = *(*int64)(unsafe.Add(a, uint32(c)))
	B = 8
	V = *(*int32)(unsafe.Add(a, uint32(c+B)))
	*(*int32)(unsafe.Add(a, uint32(b+B))) = V
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	C = 16
	at = *(*int64)(unsafe.Add(a, uint32(c+C)))
	D = 24
	W = *(*int32)(unsafe.Add(a, uint32(c+D)))
	*(*int32)(unsafe.Add(a, uint32(b+D))) = W
	*(*int64)(unsafe.Add(a, uint32(b+C))) = at
	E = 32
	au = *(*int64)(unsafe.Add(a, uint32(c+E)))
	F = 40
	X = *(*int32)(unsafe.Add(a, uint32(c+F)))
	*(*int32)(unsafe.Add(a, uint32(b+F))) = X
	*(*int64)(unsafe.Add(a, uint32(b+E))) = au
	G = 48
	av = *(*int64)(unsafe.Add(a, uint32(c+G)))
	H = 56
	Y = *(*int32)(unsafe.Add(a, uint32(c+H)))
	*(*int32)(unsafe.Add(a, uint32(b+H))) = Y
	*(*int64)(unsafe.Add(a, uint32(b+G))) = av
	I = -64
	J = A - 4
	if J != 0 {
		b = b - I
		c = c - I
		A = J
		goto j
	}
	k = h
c:
	if k == -1 {
		goto d
	}
	K = Fn5842(m, g, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if K < 0 {
		goto d
	}
	aa = Fn5313(m, d, e-1, f+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto k
	}
d:
	Fn9443(m, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = d + 16
	return
e:
	l = 0
	Fn8929(m, l, 2, 8855207, l)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto b
	}
a:
	return
f:
	n = 0
	Fn8929(m, n, 2, 8852361, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = Fn5914(m, g, K, ad, ae, -1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af < 0 {
		goto l
	}
	Fn5958(m, l0, l1, g, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn9443(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
g:
	x = f
	y = p
	z = e
	goto i
l:
	ah = *(*int32)(unsafe.Add(a, _consts[46]))
	ai = Fn9987(m, ah, 8852023, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn9443(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn5941(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var i, w, b, d, e, f, x, y, z, A, B, j, C, c, h, D int32
	var E, F, G, H, k, I, J, l, K, n, L, N, O, P, o, p int32
	var q, r, s int32
	var t, g, u, v int64
	var Q float64
	i = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	if base.I32_wrap_i64(l2)&1 != 0 {
		goto d
	}
	if l2 != 0 {
		goto e
	}
f:
	s = 0
g:
	m.G0 = b + 32
	return s
d:
	s = -1
	goto g
e:
	t = l2
	g = 0
	d = i
	e = i
h:
	f = Fn5463(m, l0, b+28)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if f != 0 {
		goto i
	}
	u = g
	q = d
	r = e
j:
	v = t - 1
	if v != 0 {
		t = v
		g = u
		d = q
		e = r
		goto h
	}
	goto f
a:
	return 0
i:
	if base.I32_wrap_i64(g)&1 == 0 {
		goto k
	}
	Fn5464(m, l0, d, e, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if A == 6 {
		goto l
	}
	j = Fn11655(m, b+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = j
	h = j
m:
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Q = Fn27993(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn9580(m, l1, h+16, D, Q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	k = H - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if J == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	n = K - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn11804(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	Fn9443(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = d
	p = e
n:
	u = g + 1
	q = o
	r = p
	goto j
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = f
	p = y
	goto n
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = 0
	h = B
	goto m
}
func Fn5970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, e, q, f, r, s, t, u int32
	var v, w, x, c, y, d, z, g, A, B, C, D, E int32
	var F int64
	_ = D
	h = m.G0
	b = h - 16
	m.G0 = b
	i = Fn11261(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	k = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[47])))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[48])))
	n = Fn5529(m, k, l, base.B2i32(l3 == -559038242), b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n < 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w)+120)))
	if x != 1 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[49])))
	D = Fn11308(m, C, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if p == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	f = q - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t)+120)))
	if u != 1 {
		goto f
	}
	Fn9593(m, l2+81952, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if y != 10 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if g&65280 != 0 {
		goto h
	}
i:
	Fn11805(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
g:
	F = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
h:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
	goto i
}
func Fn5980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, f, n, g, o, p, q, h, r, s, t, b, c, u, i, v int32
	var j, w, x, k, e, y, l, z, A, B, C, D, E, F, G, H int32
	var I int64
	_ = D
	d = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	f = base.I32_div_s(d, int32(2))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[50])))
	if n == 58 {
		goto e
	}
	i = 0
	Fn8929(m, i, 2, 9014282, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if uint32(d+1) < 3 {
		goto c
	}
	j = f
f:
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn9593(m, w, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = j - 1
	if k != 0 {
		j = k
		goto f
	}
c:
	return
d:
	Fn9443(m, l3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
b:
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn9443(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[49])))
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	D = Fn11308(m, B, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 != 0 {
		goto i
	}
j:
	Fn11805(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
e:
	if 3 <= uint32(d+1) {
		goto k
	}
l:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+8)))
	if r == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s)+120)))
	if t == 1 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if u == 10 {
		goto h
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
k:
	g = f
m:
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	p = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[48])))
	Fn9591(m, o, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = g - 1
	if h != 0 {
		g = h
		goto m
	}
	goto l
a:
	return
i:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
	goto j
}
func Fn6223(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, e, f, o, p, g, q, c, h, d, r, s int32
	var i, t, u, v, w int32
	var x, y, z int64
	j = m.G0
	b = j - 32
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if e == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if h == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if r&2 != 0 {
		goto g
	}
	if d == 0 {
		goto c
	}
h:
	i = *(*int32)(unsafe.Add(a, uint32(d)+28))
	t = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if t&33554431 == 0 {
		goto i
	}
	y = *(*int64)(unsafe.Add(a, uint32(i)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	Fn6059(m, b+16, l1, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	return
d:
	Fn9528(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto a
	}
b:
	return
e:
	f = *(*int32)(unsafe.Add(a, _consts[12]))
	if f != 0 {
		goto j
	}
k:
	g = 0
	Fn11878(m, g, 8491231, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
j:
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = *(*int32)(unsafe.Add(a, _consts[51]))
	if o == p {
		goto a
	}
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
c:
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if v&33554431 == 0 {
		goto l
	}
	z = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn6059(m, b+8, l1, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
g:
	if d != 0 {
		goto h
	}
	x = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	Fn6059(m, b+24, l1, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
}
func Fn6229(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, o, E, c, F, d, b, G, h, e, H, p, I, i, j, q int32
	var r, s, f, t, g, u, J, k, K, v, w, L, N, x, O, P int32
	var l, Q, R, S, y, z, A, B, T, U, C, n int32
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 1 {
		goto f
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[53]))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 8 {
		goto g
	}
	l = b
h:
	if l == 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9530(m, 3, 1, R+16, 0, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return
f:
	o = 1
	Fn9529(m, o, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		return
	}
a:
	return
c:
	return
j:
	y = 2
	z = *(*int32)(unsafe.Add(a, uint32(v)))
	if z == 0 {
		n = y
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+36))
	if A == 0 {
		n = y
		goto d
	}
	B = 2
	T = *(*int32)(unsafe.Add(a, uint32(k-8)))
	U = *(*int32)(unsafe.Add(a, uint32(A+base.B2i32(T != 1)<<(uint(B)%32))))
	if U != 0 {
		goto k
	}
	C = B
l:
	n = C
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	goto c
g:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		k = h
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if e == b {
		k = h
		goto e
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if H&1 != 0 {
		goto m
	}
	s = e
n:
	f = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = base.B2i32(f == b)
	if f == b {
		g = t
		goto b
	}
	if f != 0 {
		s = f
		goto n
	}
	g = t
b:
	u = g
o:
	if u == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	k = J
e:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(K-16)))
	if v != 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	if w != 0 {
		goto q
	}
r:
	x = 0
	Fn11878(m, x, 8491231, x)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
p:
	P = *(*int32)(unsafe.Add(a, _consts[53]))
	l = P
	goto h
m:
	p = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if p == 0 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = I
	j = p - 1
t:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = base.B2i32(q == b)
	if q == b {
		g = r
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto t
	}
	g = r
	goto b
s:
	u = 0
	goto o
q:
	L = *(*int32)(unsafe.Add(a, uint32(w)+16))
	N = *(*int32)(unsafe.Add(a, _consts[51]))
	if L == N {
		goto c
	}
	goto r
i:
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
k:
	C = 3
	goto l
}
func Fn6722(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, j, u, k, v, l, w, n, b, x, g, h, i, f, y int32
	var o, c, d, e, z, p, A, B, C, q, D, E, F, r, G, H int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(j-4128)))
	if u == 0 {
		goto f
	}
	l = j - 4104
	w = Fn28022(m, l)
	a = m.M
	n = 0
	b = Fn7859(m, l, w, n, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = b + 16
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = 0
	if h == i {
		c = i
		goto b
	}
	f = h
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f+(g-1)))))
	if 46 != y {
		goto h
	}
	c = g + f - 1
b:
	if c != 0 {
		goto i
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if E&64 != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	r = F - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto c
	}
	Fn9443(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	H = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
d:
	return
e:
	Fn9528(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return
	}
a:
	return
f:
	k = 0
	Fn11878(m, k, 8895340, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
h:
	o = f - 1
	if o != 0 {
		f = o
		goto g
	}
	c = i
	goto b
i:
	d = h + (c - g ^ -1)
	e = Fn9490(m, d&-8+24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	p = e + 16
	if d != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(d+p))) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if B&64 != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	q = C - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto d
	}
	Fn9443(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
j:
	base.MemoryCopy(m, p, c+1, d)
	goto k
}
func Fn6956(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, d, s, t, u, v, w, h, e, x, i, j, k, y, l int32
	var f, n, o, p, z, g, q, A, c, B int32
	var C int64
	r = m.G0
	b = r - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 11
	u = Fn9565(m, t, 9289260, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u == -1 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if w == 1 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= e {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
a:
	m.G0 = b + 16
	return
b:
	return
c:
	j = *(*int32)(unsafe.Add(a, uint32(d-88)))
	if j == 0 {
		goto h
	}
	l = j + i*40
	f = l + 8
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if n&65280 == 0 {
		c = f
		goto d
	}
	if n&255 == 10 {
		goto i
	}
	g = f
j:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
	c = g
d:
	C = *(*int64)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l1))) = C
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(d-84)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = h
	goto c
f:
	x = *(*int32)(unsafe.Add(a, uint32(d-84)))
	if e <= x {
		i = e
		goto c
	}
	goto g
h:
	k = 0
	Fn11878(m, k, 8923822, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
i:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	p = o + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	if z == 0 {
		c = p
		goto d
	}
	g = p
	goto j
}
func Fn7070(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, d, l, e, n, o, b, p, f, q, i, r, s, t, c, u int32
	var v, j, w, g, x, h int32
	var y int64
	k = m.G0
	d = k - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = Fn11312(m, l0, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if o != 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	c = Fn9464(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	if l2 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	h = c
c:
	m.G0 = d + 16
	return h
a:
	return 0
d:
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(d))) = y
	if l2 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
g:
	Fn11805(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = b
	goto c
f:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if i&65280 == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r + 1
	Fn11805(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = b
	goto c
e:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	if j&65280 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
	goto b
}
func Fn7177(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, g, h, i, o, c, p, q, r, b, d, s, j, t, u, e int32
	var v, f, w int32
	var k, l, x float64
	var y, z, A int64
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch n - 4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
a:
	q = Fn11685(m, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	if q < 0 {
		goto f
	}
	b = l2
g:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if j&65280 != 0 {
		goto h
	}
i:
	return
b:
	x = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(l, x) != 0 {
		goto j
	}
	f = l2
k:
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	return
l:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g < u {
		goto m
	}
	e = l2
n:
	z = *(*int64)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	return
d:
	k = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if i == 5 {
		l = k
		goto b
	}
	if i != 4 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(k, base.F64_convert_i32_s(o)) != 0 {
		goto o
	}
	c = l2
p:
	y = *(*int64)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if h == 4 {
		goto l
	}
	if h != 5 {
		goto a
	}
	l = base.F64_convert_i32_s(g)
	goto b
o:
	c = l1
	goto p
e:
	return
f:
	b = l1
	goto g
h:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	goto i
m:
	e = l1
	goto n
j:
	f = l1
	goto k
}
func Fn7179(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, g, h, i, o, c, p, q, r, b, d, s, j, t, u, e int32
	var v, f, w int32
	var k, l, x float64
	var y, z, A int64
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch n - 4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
a:
	q = Fn11685(m, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	if q < 0 {
		goto f
	}
	b = l1
g:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if j&65280 != 0 {
		goto h
	}
i:
	return
b:
	x = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ge(l, x) != 0 {
		goto j
	}
	f = l2
k:
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	return
l:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g < u {
		goto m
	}
	e = l1
n:
	z = *(*int64)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	return
d:
	k = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if i == 5 {
		l = k
		goto b
	}
	if i != 4 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.F64_ge(k, base.F64_convert_i32_s(o)) != 0 {
		goto o
	}
	c = l2
p:
	y = *(*int64)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if h == 4 {
		goto l
	}
	if h != 5 {
		goto a
	}
	l = base.F64_convert_i32_s(g)
	goto b
o:
	c = l1
	goto p
e:
	return
f:
	b = l2
	goto g
h:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	goto i
m:
	e = l2
	goto n
j:
	f = l1
	goto k
}
func Fn7296(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, s, b, h, t, i, u, e, v, w, j, k, x, l, n, o int32
	var p, y, f, z, q, A, B, c, d, C, r, D int32
	g = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	h = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != h {
		goto e
	}
	e = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 6 {
		goto f
	}
	j = 1
	k = Fn9547(m, e, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if k != 0 {
		f = k
		goto c
	}
	l = e
	n = 9
	o = j
	p = 4
g:
	Fn9530(m, n, o, 0, p, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
c:
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	switch z - 4 {
	case 0:
		goto h
	default:
	case 12:
		q = 2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	i = 1
	Fn9529(m, i, i)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		l = g
		n = h
		o = g
		p = 0
		goto g
	}
a:
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	f = w
	goto c
d:
	A = Fn27833(m, q, f+16, b, 40)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto i
	}
	c = Fn28022(m, b)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	r = d + 16
	if c != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(c+r))) = uint8(D)
	goto b
h:
	q = 1
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	base.MemoryCopy(m, r, b, c)
	goto k
}
func Fn7407(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, u, b, j, v, k, w, x, d, y, z, A, B, l, n, o int32
	var p, e, q, C, D, r, E, F, G, H, s, t, I, J, f, g int32
	var h, i, K int32
	c = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j&-2 != 2 {
		goto d
	}
	k = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 9 {
		goto e
	}
f:
	l = 1
	n = *(*int32)(unsafe.Add(a, _consts[12]))
	if n != 0 {
		goto g
	}
	o = 9
h:
	if n != 0 {
		goto i
	}
	p = 14
j:
	f = k
	g = o
	h = l
	i = p
b:
	Fn9530(m, g, h, 0, i, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
k:
	m.G0 = b + 16
	return
d:
	Fn9529(m, 2, 3)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		f = c
		g = 1
		h = c
		i = c
		goto b
	}
a:
	return
c:
	e = l0 - -64
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C == 4 {
		goto l
	}
	r = 2
	E = Fn9553(m, e, b+12, r)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		f = e
		g = 9
		h = r
		i = c
		goto b
	}
m:
	Fn9213(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = 2
	if j != s {
		goto n
	}
	t = 0
o:
	Fn7406(m, q, H, s, t, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn9216(m, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto k
e:
	x = *(*int32)(unsafe.Add(a, _consts[55]))
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x == y {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[56]))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z == A {
		goto c
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto f
g:
	o = l
	goto h
i:
	p = 0
	goto j
l:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	goto m
n:
	t = l0 + 80
	goto o
}
func Fn7448(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, t, b, l, u, n, v, e, w, o, p, x, y, g, q, z int32
	var r, A, h, i, j, k, B, C, D, E, F, c, d, G, s, H int32
	f = 0
	t = m.G0
	b = t - 4096
	m.G0 = b
	l = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != l {
		goto d
	}
	e = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w != 6 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	g = y
f:
	q = 16
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	r = g + q
	A = Fn28022(m, r)
	a = m.M
	if z == A {
		goto g
	}
	h = e
	i = 9
	j = q
	k = 1
c:
	Fn9530(m, i, k, 0, j, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 4096
	return
g:
	C = Fn11816(m, r, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	n = 1
	Fn9529(m, n, n)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		h = f
		i = l
		j = f
		k = f
		goto c
	}
a:
	return
e:
	o = 1
	p = Fn9547(m, e, o)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if p != 0 {
		g = p
		goto f
	}
	h = e
	i = 9
	j = 16
	k = o
	goto c
h:
	E = Fn8912(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto i
	}
	c = Fn28022(m, b)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	s = d + 16
	if c != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c+s))) = uint8(H)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	base.MemoryCopy(m, s, b, c)
	goto k
}
func Fn7566(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, l, d, e, c, b, z, f, n, g, A, h, B, C, o, D int32
	var p, q, r, E, F, s, i, t, j, G, k, H, I, u, J, v int32
	var w, x, K int32
	_, _ = B, H
	y = m.G0
	l = 16
	d = y - l
	m.G0 = d
	e = l1 + l
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto b
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		goto d
	}
	k = c
e:
	H = Fn11745(m, l0, k, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = k
	w = u
	x = J
f:
	if c != 0 {
		goto g
	}
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = v
i:
	m.G0 = d + 16
	return
b:
	b = 0
j:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b+e))))
	switch z - 10 {
	case 0, 3:
		goto k
	default:
	}
	s = b + 1
	if c != s {
		b = s
		goto j
	}
	goto c
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto l
	}
	h = b
m:
	B = Fn11745(m, l0, h, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = h
	q = o
	r = D
n:
	if b != 0 {
		goto o
	}
p:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	Fn8929(m, 0, 2, 8909941, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto i
l:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = n + b
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) < uint32(A) {
		p = g
		q = f
		r = n
		goto n
	}
	h = g
	goto m
a:
	return
o:
	base.MemoryCopy(m, q+r+16, e, b)
	goto p
d:
	t = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = t + c
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(j) < uint32(G) {
		v = j
		w = i
		x = t
		goto f
	}
	k = j
	goto e
g:
	base.MemoryCopy(m, w+x+16, e, c)
	goto h
}
func Fn7661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, c, n, o, p, e, d, q, r, s, f, i, j, g, t int32
	var u, v, h, k int32
	_, _, _ = o, r, u
	l = m.G0
	b = l - 16
	m.G0 = b
	c = Fn27959(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if c == -1 {
		goto a
	}
	if 0 < l1 {
		goto c
	}
d:
	if l2 != 0 {
		goto e
	}
f:
	d = Fn27959(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if d == -1 {
		goto a
	}
	if 0 < l1 {
		goto g
	}
h:
	if l2 != 0 {
		goto i
	}
j:
	i = c<<8&65280 | d&255 - 2
	if i == 0 {
		goto a
	}
	j = i
k:
	g = Fn27959(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if g == -1 {
		goto a
	}
	if base.B2i32(l1 <= 0) == 0 {
		goto l
	}
m:
	if l2 != 0 {
		goto n
	}
o:
	k = j - 1
	if k != 0 {
		j = k
		goto k
	}
a:
	m.G0 = b + 16
	return
b:
	return
c:
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(c)
	o = Fn8990(m, b+13, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto d
e:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l3) <= uint32(e) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e + 1
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(c)
	goto f
g:
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(d)
	r = Fn8990(m, b+14, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto h
i:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l3) <= uint32(f) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(d)
	goto j
l:
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	u = Fn8990(m, b+15, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto m
n:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l3) <= uint32(h) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(g)
	goto o
}
func Fn7826(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, d, h, F, i, G, j, k, H, I, g, J, K, L, N, l int32
	var n, o, p, q, r, s, O, c, P, t, u, Q, R, v, w, S int32
	var T, U, x, V, W, X, b, e, Y, Z, y, z, A, aa, f, ab int32
	var B, C, D int32
	_, _ = V, Y
	E = m.G0
	d = E - 16
	m.G0 = d
	h = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != h {
		goto h
	}
	k = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 9 {
		goto i
	}
j:
	l = *(*int32)(unsafe.Add(a, _consts[12]))
	if l != 0 {
		goto k
	}
	n = 9
l:
	if l != 0 {
		goto m
	}
	o = 14
n:
	p = o
	q = k
	r = n
	s = 1
o:
	Fn9530(m, r, s, 0, p, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Fn9213(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	t = 536870915
	u = 0
	Q = Fn9143(m, c, t, u, u)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		x = t
		goto e
	}
	v = 536870913
	w = 0
	S = Fn9143(m, c, v, w, w)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		x = v
		goto e
	}
	Fn9216(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
h:
	i = 1
	Fn9529(m, i, i)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		j = 0
		p = j
		q = 0
		r = h
		s = j
		goto o
	}
a:
	return
i:
	I = *(*int32)(unsafe.Add(a, _consts[55]))
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if I == J {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[56]))
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if K == L {
		goto d
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto j
k:
	n = 1
	goto l
m:
	o = 0
	goto n
e:
	V = Fn9143(m, c, x, d+12, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn9216(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = 0
	Y = base.B2i32(b < e)
	if b < e {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, _consts[42]))
	if Z <= b {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, _consts[43]))
	if y == 0 {
		goto p
	}
	z = y + b*20
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if 0 <= A {
		f = A
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if aa != 1 {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 8
	C = 0
q:
	if C != 0 {
		goto r
	}
	D = 2
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	goto c
g:
	C = B
	goto q
b:
	ab = Fn27804(m, f)
	a = m.M
	B = ab
	goto g
f:
	if b < e {
		B = e
		goto g
	}
	f = b
	goto b
p:
	f = b
	goto b
r:
	D = 3
	goto s
}
func Fn7836(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, a, d, f, p, q, g, h, i, r, j, s, k, t, u, v int32
	var l, w, n, x, y, c, o int32
	base.MemoryFill(m, l2, int32(0), int32(256))
	if l1 != 0 {
		goto e
	}
f:
	return
e:
	e = l0 + l1
	a = l0
g:
	d = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	f = a + 3
	if uint32(e) <= uint32(f) {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if p != 46 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if q != 46 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if uint32(g) < uint32(d) {
		goto b
	}
	h = (g-d)&255 + 1
	if h == 0 {
		goto h
	}
	base.MemoryFill(m, l2+d, int32(1), h)
	c = f
a:
	o = c + 1
	if uint32(o) < uint32(e) {
		a = o
		goto g
	}
	goto f
b:
	i = a + 1
	if uint32(e) <= uint32(i) {
		goto c
	}
	if d != 46 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if r != 46 {
		goto c
	}
	if uint32(a) <= uint32(l0) {
		goto i
	}
	if uint32(e) <= uint32(a+2) {
		goto j
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(a-1))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if uint32(v) < uint32(u) {
		goto k
	}
	n = 0
	Fn8929(m, n, 2, 8845412, n)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	c = a
	goto a
h:
	c = f
	goto a
c:
	y = 1
	*(*uint8)(unsafe.Add(b, uint32(l2+d))) = uint8(y)
	c = a
	goto a
i:
	j = 0
	Fn8929(m, j, 2, 9271889, j)
	b = m.M
	s = m.ExcPending
	if s == 0 {
		c = a
		goto a
	}
d:
	return
j:
	k = 0
	Fn8929(m, k, 2, 9271835, k)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	c = a
	goto a
k:
	l = 0
	Fn8929(m, l, 2, 8752854, l)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	c = a
	goto a
}
func Fn8077(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, e, k, l, g, f, n, o, b, p, h, q, r, s, d, t int32
	var i, u, c int32
	_ = r
	j = m.G0
	e = j - 16
	m.G0 = e
	if l1 == 1 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	d = Fn9504(m, l1, 1, 24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if l1 != 0 {
		goto f
	}
g:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+i))) = uint8(u)
	c = d
a:
	m.G0 = e + 16
	return c
c:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	l = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[57])))
	c = l
	goto a
d:
	g = Fn11258(m, l2, l0, l1)
	a = m.M
	if g != 0 {
		goto h
	}
	b = Fn9504(m, l1, 1, 24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if b == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	h = b + 16
	if l1 != 0 {
		goto j
	}
k:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+h))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	r = Fn11292(m, l2, b, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = b
	goto a
h:
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if n&64 != 0 {
		c = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	c = f
	goto a
b:
	return 0
i:
	c = 0
	goto a
j:
	base.MemoryCopy(m, h, l0, l1)
	goto k
e:
	c = 0
	goto a
f:
	base.MemoryCopy(m, i, l0, l1)
	goto g
}
func Fn8289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, j, d, o, p, q, r, s, e, h, t, u, v, f, k int32
	var w, i, x, l, y, c int32
	var g, z, A int64
	n = m.G0
	b = n - 144
	m.G0 = b
	j = 2
	if l1 == 0 {
		c = j
		goto a
	}
	if l2 == 0 {
		c = j
		goto a
	}
	if l3 == 0 {
		goto f
	}
	d = 0
	if l3 == d {
		e = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	if o == 0 {
		e = d
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if p == 0 {
		e = d
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		e = d
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if r == 0 {
		e = d
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	e = base.B2i32(s != 0)
b:
	if e == 1 {
		h = l3
		goto c
	}
	c = 10
a:
	m.G0 = b + 144
	return c
c:
	if uint32(l2) <= uint32(l1) {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if t|32 != 118 {
		goto d
	}
	c = 1
	goto a
f:
	h = 25491344
	goto c
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	u = 91
	*(*uint8)(unsafe.Add(a, uint32(b)+98)) = uint8(u)
	v = 12079
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(v)
	f = l2 - l1
	if 39 < uint32(f) {
		c = 1
		goto a
	}
	k = b + 96 | 3
	if f != 0 {
		goto g
	}
h:
	w = 93
	*(*uint16)(unsafe.Add(a, uint32(f+k))) = uint16(w)
	i = Fn8273(m, b+12, b+96, f+b+100, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	if i != 0 {
		c = i
		goto a
	}
	if l0 != 0 {
		goto i
	}
j:
	Fn8272(m, b+12, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	c = i
	goto a
g:
	base.MemoryCopy(m, k, l1, f)
	goto h
e:
	return 0
i:
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	z = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	goto j
}
func Fn8328(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, f, o, p, q, r, c, s, g, t, u, v, w, x int32
	var h, y, i, d, z, e, A int32
	var j, B, k int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 0 {
		goto e
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = x
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	if base.I32_wrap_i64(k) == 25639048 {
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != 0 {
		goto i
	}
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
d:
	return
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	f = n - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p&-1008 != 0 {
		goto b
	}
	Fn11215(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	Fn9628(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	g = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u&-1008 != 0 {
		goto c
	}
	Fn11215(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto f
k:
	Fn11600(m, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	return
l:
	Fn11600(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
g:
	h = Fn9474(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, h, i, int32(156))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	goto h
i:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
	goto j
}
func Fn8338(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, b, o, p, q, r, s, c, d, t, f, u, g, v, e int32
	var w, h, i, x, y, z, j, k, A, B, C, D, E int32
	l = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 35
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(l)
	p = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	q = Fn9565(m, o, 8990899, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	d = c - 10
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if t == 1 {
		goto d
	}
	g = c - 280
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	e = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = *(*int32)(unsafe.Add(a, uint32(e)+360))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c-9))))
	if h != 0 {
		goto e
	}
	i = 0
f:
	*(*int32)(unsafe.Add(a, uint32(e)+360)) = w&-524289 | i
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j = *(*int32)(unsafe.Add(a, uint32(e)+296))
	if h != 0 {
		goto g
	}
	k = 100000000
h:
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = k
c:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	C = Fn8352(m, B, z, y, x)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
b:
	m.G0 = b + 48
	return
a:
	return
d:
	f = 0
	Fn11878(m, f, 8403597, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
e:
	i = 524288
	goto f
g:
	k = 0
	goto h
	goto c
}
func Fn8417(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, f, r, s, t, u, g, h, v, c, i, j int32
	var d, w, e, k, x, y, z, A, B, C, D, l int32
	n = m.G0
	b = n - 80
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b+40))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b+44))) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 60
	if p == 8 {
		goto d
	}
	f = 0
e:
	r = Fn9566(m, o, f, 9288680, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	g = *(*int32)(unsafe.Add(a, uint32(u-8)))
	if g == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if c == 0 {
		goto g
	}
	i = 1
	j = 0
	d = Fn12324(m, c, -1, j)
	a = m.M
	if d == j {
		e = i
		goto c
	}
	if c == d {
		e = i
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = base.B2i32(w&255 != 0)
c:
	k = e
h:
	if k != 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	C = Fn13207(m, g, z, A, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto j
	}
	l = 3
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
b:
	m.G0 = b + 80
	return
d:
	f = l0 + 16
	goto e
a:
	return
f:
	h = 0
	Fn11878(m, h, 8490611, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	k = -1
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8827387
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	Fn9538(m, 3, 8684177, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
j:
	l = 2
	goto k
}
func Fn8421(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, f, r, s, t, u, g, h, v, c, i, j int32
	var d, w, e, k, x, y, z, A, B, C, D, l int32
	n = m.G0
	b = n - 80
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b+40))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b+44))) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 60
	if p == 8 {
		goto d
	}
	f = 0
e:
	r = Fn9566(m, o, f, 9288680, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	g = *(*int32)(unsafe.Add(a, uint32(u-8)))
	if g == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if c == 0 {
		goto g
	}
	i = 1
	j = 0
	d = Fn12324(m, c, -1, j)
	a = m.M
	if d == j {
		e = i
		goto c
	}
	if c == d {
		e = i
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = base.B2i32(w&255 != 0)
c:
	k = e
h:
	if k != 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	C = Fn13206(m, g, z, A, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto j
	}
	l = 3
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
b:
	m.G0 = b + 80
	return
d:
	f = l0 + 16
	goto e
a:
	return
f:
	h = 0
	Fn11878(m, h, 8490611, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	k = -1
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8826148
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	Fn9538(m, 3, 8684177, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
j:
	l = 2
	goto k
}
func Fn8510(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, j, b, k, l, n, d, e, o, p, q, f, g, r, h, s int32
	var t, u, v, w, i int32
	var x, y int64
	c = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8192
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	l = Fn9565(m, k, 8711435, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if p == 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = q - 32
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	if r != 1 {
		goto c
	}
	h = 0
	Fn11878(m, h, 8917025, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
d:
	Fn9543(m, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d + 16
	goto f
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x = int64(*(*int32)(unsafe.Add(a, uint32(b)+36)))
	y = int64(*(*int32)(unsafe.Add(a, uint32(b)+32)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	v = Fn8508(m, f, d+16, t, x, y, -1, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto g
	}
	i = 3
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	goto b
g:
	i = 2
	goto h
}
func Fn8514(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, c, d, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D int32
	var E int64
	e = m.G0
	b = e - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 76
	g = Fn9565(m, f, 8702573, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(i-32)))
	if c != 0 {
		goto c
	}
d:
	Fn11882(m, 8491047, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
a:
	return
e:
	E = int64(*(*int32)(unsafe.Add(a, uint32(b)+76)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	l = Fn27731(m, d, E, k, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto f
	}
	o = Fn11261(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9582(m, l1, 8827883, 4, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9577(m, l1, 8418710, 5, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9577(m, l1, 8963984, 3, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9577(m, l1, 8774738, 4, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9577(m, l1, 8820207, 5, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9577(m, l1, 8773562, 9, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b)+60)))
	Fn9577(m, l1, 8879947, 11, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto e
	}
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn8619(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, s, t, f, u, v, w, g, b, x int32
	var c, y, z, A, B, C, d, D, h, E, i, F, G, H, j, k int32
	var I int32
	var J, K int64
	_ = G
	e = 0
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < e {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+704))
	if o != 0 {
		goto f
	}
	j = e
g:
	k = j
h:
	I = m.G0
	m.G0 = I + 32
	return k
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+700))
	if p == 1 {
		goto i
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	u = *(*int32)(unsafe.Add(a, uint32(f)+556))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.T0[v].(func(*base.Module, int32, int32, int32, int32))(m, f, 2014, 9210829, 8424017)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	goto h
k:
	g = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if g != 1 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[61]))
	if b == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x == 27 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J + 1
b:
	if g == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if c == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == 27 {
		goto c
	}
	K = *(*int64)(unsafe.Add(a, uint32(c)+224))
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = K + 1
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	A = *(*int32)(unsafe.Add(a, uint32(z)+164))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+704))
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	D = *(*int32)(unsafe.Add(a, uint32(d)+40))
	h = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if h == 0 {
		goto l
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+704)) = 0
	j = h
	goto g
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, l0+692)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 4 {
		goto k
	}
	goto j
a:
	return 0
l:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+704))
	F = *(*int32)(unsafe.Add(a, uint32(i)+108))
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, i, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn8839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, n, e, f, b, o, p, q, r, d, s, g, c, h, t int32
	var i, u, v, w, x, j, y, z, A, B, C, D, E, F, G int32
	_, _, _ = v, y, C
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 != 0 {
		goto e
	}
	e = 2
f:
	f = 0
	b = Fn9269(m, n+7, 9227529, e, f, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	if l2 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[62]))
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[63]))
	g = 24
	c = s + d*g - g
	h = d
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if t == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if u != b {
		goto c
	}
	v = 25638556
	w = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = 0
	Fn11315(m, 25638516, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = w
	Fn28045(m, i)
	a = m.M
b:
	y = 25638512
	z = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	C = Fn11319(m, 25638472, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = z
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9443(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
i:
	G = m.G0
	m.G0 = G + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = 2050
	goto f
a:
	return 0
g:
	p = *(*int32)(unsafe.Add(a, uint32(l4)+556))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.T0[q].(func(*base.Module, int32, int32, int32, int32))(m, l4, 2002, 9210829, 8753390)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto i
c:
	j = h - 1
	if j != 0 {
		c = c - 24
		h = j
		goto h
	}
	goto b
	goto b
}
func Fn9076(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, w, h, q, x, r, y, j, k, b, c, d, s, t, u, v int32
	var l, n, o, p, z, A, e, f, g, B, C int32
	_ = B
	i = 0
	w = m.G0
	h = w - 16
	m.G0 = h
	q = Fn11261(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	r = *(*int32)(unsafe.Add(a, _consts[66]))
	y = *(*int32)(unsafe.Add(a, _consts[67]))
	if r != 0 {
		goto e
	}
	j = y
f:
	if j == 0 {
		goto d
	}
	k = j
	b = i
	c = i
	d = i
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch s - 67 {
	case 0, 32:
		goto h
	case 1, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 37, 38, 39, 40, 41, 42, 43, 44:
		e = b
		f = c
		g = d
		goto a
	case 4, 36:
		goto i
	case 13, 45:
		goto j
	default:
	}
	if s == 0 {
		goto d
	}
	e = b
	f = c
	g = d
a:
	k = k + 1
	b = e
	c = f
	d = g
	goto g
b:
	return 0
d:
	B = Fn11293(m, 25638224, l0, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	m.G0 = h + 16
	return 0
e:
	j = r
	goto f
c:
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn9079(m, q, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	e = n
	f = o
	g = p
	goto a
h:
	v = 1
	if b != 0 {
		e = v
		f = c
		g = d
		goto a
	}
	l = 25635704
	n = v
	o = c
	p = d
	goto c
j:
	u = 1
	if c == 0 {
		l = 25635672
		n = b
		o = u
		p = d
		goto c
	}
	e = b
	f = u
	g = d
	goto a
i:
	t = 1
	if d == 0 {
		l = 25635688
		n = b
		o = c
		p = t
		goto c
	}
	e = b
	f = c
	g = t
	goto a
}
func Fn9164(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, g, h, i, j, w, k, l, x, n, c, y, o, d, z int32
	var p, A, q, B, C, D, r, s, t, f, u, v, E int32
	if l2 != 4097 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+48))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if g != 0 {
		goto c
	}
	h = 0
d:
	i = *(*int32)(unsafe.Add(a, uint32(b+h)))
	if uint32(e) < uint32(i) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto a
	}
	Fn9443(m, v)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
a:
	return -1
c:
	h = 76
	goto d
e:
	j = b + 48
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g != 0 {
		goto f
	}
	n = e
g:
	c = *(*int32)(unsafe.Add(a, uint32(w+n<<2)))
	y = Fn28022(m, c)
	a = m.M
	o = Fn28010(m, c, 47, y+1)
	a = m.M
	if o != 0 {
		goto h
	}
	d = c
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z&1 != 0 {
		goto j
	}
	r = e
k:
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
	s = 4095
	t = Fn28022(m, d)
	a = m.M
	if uint32(s) <= uint32(t) {
		goto l
	}
	f = t
m:
	if f != 0 {
		goto n
	}
o:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[68]))) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(l1+f))) = uint8(u)
	return 4097
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k != 0 {
		goto p
	}
	l = j
q:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	n = x
	goto g
p:
	l = k + e<<2
	goto q
h:
	d = o + 1
	goto i
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p != 0 {
		goto r
	}
s:
	q = d - base.B2i32(1 < d-c) - c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	B = Fn9500(m, c, q)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	D = *(*int32)(unsafe.Add(a, uint32(b)+48))
	r = D
	goto k
r:
	Fn9443(m, p)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto s
	}
b:
	return 0
l:
	f = s
	goto m
n:
	base.MemoryCopy(m, l1, d, f)
	goto o
}
func Fn9188(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, r, b, e, s, j, t, k, u, l, g, v, w, x, y, c int32
	var f, z, n, d, A, o, p, B, C, D, E, F, q, G, h int32
	_ = F
	i = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = b + 12
	if e != 0 {
		goto e
	}
f:
	if l0 == 0 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if s == 0 {
		goto c
	}
	j = Fn9052(m, l0, 8629974, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if j != -1 {
		c = j
		goto b
	}
	k = 0
	Fn8929(m, k, 8, 8395786, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	l = -1
	g = Fn9050(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if g == 0 {
		c = l
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if w == 0 {
		c = l
		goto b
	}
	x = Fn9052(m, g, 8629974, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
b:
	if c == -1 {
		h = i
		goto d
	}
	f = Fn9475(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	base.MemoryFill(m, f, n, int32(168))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 34359738400
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	d = Fn9233(m, 25493472, f, n, 8994880)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
	F = Fn12030(m, c)
	a = m.M
	q = 0
	Fn8929(m, q, 2, 8701592, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = 0
d:
	m.G0 = b + 16
	return h
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto f
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 25493460
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = *(*int32)(unsafe.Add(a, uint32(p)+12))
	C = Fn9500(m, p+16, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 8
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = E
	h = d
	goto d
}
func Fn9218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var n, c, o, b, p, q, r, g, h, e, f, i, s, t, j, k int32
	var l, d, u, v, w int32
	_ = q
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, _consts[69]))
	if o == 0 {
		goto b
	}
	Fn9219(m, l5, l0, l6, l2, l3, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	return
b:
	b = *(*int32)(unsafe.Add(a, _consts[70]))
	if 1000 <= uint32(b) {
		goto d
	}
	if uint32(b) <= 7 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, _consts[72]))
	h = b - 8
	e = *(*int32)(unsafe.Add(a, _consts[73]))
	if uint32(e) <= uint32(h) {
		goto f
	}
	j = b
	k = g
g:
	l = j
	d = k + h*12
h:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = d
	*(*int32)(unsafe.Add(a, _consts[70])) = l + 1
i:
	Fn9219(m, l5, l0, l6, l2, l3, l4)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn9214(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn8929(m, 0, 2, 8668516, c)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = 25563392
		r = *(*int32)(unsafe.Add(a, _consts[71]))
		*(*int32)(unsafe.Add(a, _consts[71])) = r + 1
		goto i
	}
a:
	return
e:
	l = b
	d = b*12 + 25563404
	goto h
f:
	if e != 0 {
		goto j
	}
	f = 8
k:
	i = Fn9491(m, g, f*12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = f
	*(*int32)(unsafe.Add(a, _consts[72])) = i
	t = *(*int32)(unsafe.Add(a, _consts[70]))
	j = t
	k = i
	goto g
j:
	f = e << 1
	goto k
}
func Fn9229(m *base.Module) int32 {
	a := m.M
	var b, g, h, e, f, d, x, i, y, j, k, l, n, c, o, z int32
	var p, A, q, r, s, B, t, C, u, v, w int32
	b = *(*int32)(unsafe.Add(a, _consts[62]))
	if b == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, _consts[74]))
		h = 1
		e = g<<(uint(h)%32)&8 ^ 24
		f = *(*int32)(unsafe.Add(a, _consts[56]))
		d = *(*int32)(unsafe.Add(a, _consts[63]))
		if b&h != 0 {
			x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
			if x == 0 {
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(d)))
				y = *(*int32)(unsafe.Add(a, uint32(i)+12))
				if y != f {
				} else {
					j = *(*int32)(unsafe.Add(a, uint32(i)+16))
					k = 0
					*(*int32)(unsafe.Add(a, uint32(j)+100)) = k
					*(*int32)(unsafe.Add(a, uint32(j)+88)) = k
				}
			}
			l = d + e
			n = b - 1
		} else {
			l = d
			n = b
		}
		if b == 1 {
		} else {
			c = l
			o = n
			for {
				z = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
				if z == 0 {
				} else {
					p = *(*int32)(unsafe.Add(a, uint32(c)))
					A = *(*int32)(unsafe.Add(a, uint32(p)+12))
					if A != f {
					} else {
						q = *(*int32)(unsafe.Add(a, uint32(p)+16))
						r = 0
						*(*int32)(unsafe.Add(a, uint32(q)+100)) = r
						*(*int32)(unsafe.Add(a, uint32(q)+88)) = r
					}
				}
				s = c + (0 - g<<1&8)
				B = int32(*(*uint8)(unsafe.Add(a, uint32(s+32))))
				if B == 0 {
				} else {
					t = *(*int32)(unsafe.Add(a, uint32(s+24)))
					C = *(*int32)(unsafe.Add(a, uint32(t)+12))
					if C != f {
					} else {
						u = *(*int32)(unsafe.Add(a, uint32(t)+16))
						v = 0
						*(*int32)(unsafe.Add(a, uint32(u)+100)) = v
						*(*int32)(unsafe.Add(a, uint32(u)+88)) = v
					}
				}
				w = o - 2
				if w != 0 {
					c = c + e + e
					o = w
					continue
				}
				break
				break
			}
		}
	}
	return 0
}
func Fn9288(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, Q, R, S, T, c, z, U, V, p, q, W, A, r, B int32
	var f, g, X, C, Y, Z, D, s, E, t, h, aa, ab, i, F, j int32
	var d, G, ac, ad, u, v, ae, H, w, I, k, l, af, J, ag, ah int32
	var K, x, L, y, n, ai, aj, N, O, ak, al, am, an, ao, ap, aq int32
	var ar, P, as, o int32
	_, _, _, _ = T, U, ac, am
	e = m.G0
	b = e + -64
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e + -4
	R = Fn9565(m, Q, 9053415, e+-16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != -1 {
		goto j
	}
k:
	m.G0 = b - -64
	return
a:
	return
j:
	T = 25636976
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z == 0 {
		goto l
	}
	p = z
m:
	q = *(*int32)(unsafe.Add(a, _consts[75]))
	W = *(*int32)(unsafe.Add(a, _consts[76]))
	A = *(*int32)(unsafe.Add(a, uint32(q+(W|p)<<2)))
	if A == -1 {
		goto n
	}
	r = A + q
	B = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if B == c {
		t = r
		goto e
	}
	f = r
	g = B
o:
	X = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if X != p {
		goto b
	}
	if g == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C != Y {
		goto b
	}
	Z = Fn28009(m, g+16, c+16, C)
	a = m.M
	if Z == 0 {
		t = f
		goto e
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if D == -1 {
		goto p
	}
	s = D + q
	E = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if E != c {
		f = s
		g = E
		goto o
	}
	t = s
e:
	h = t
f:
	if h == 0 {
		goto q
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, _consts[77]))
	if F != 0 {
		goto r
	}
	j = 25636976
s:
	if j != 25636976 {
		goto t
	}
u:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj + 16
	N = 0
	O = 8
	Fn9220(m, i, N, O, O, N, 47, 8806385, e+-48)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	o = 3
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	goto k
l:
	U = Fn11774(m, c)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = V
	goto m
n:
	h = 0
	goto f
p:
	h = 0
	goto f
q:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 16
	Fn9217(m, 8875399, 0, 8, 42, 8806345, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	o = 2
	goto c
g:
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	am = Fn9263(m, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ap = Fn9262(m, ao, i)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != -1 {
		o = 3
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 16
	P = 2
	Fn9220(m, i, 0, 8, P, 1, 47, 8603147, e+-32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	o = P
	goto c
r:
	j = F
	goto s
t:
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if G == 0 {
		goto v
	}
	u = G
w:
	v = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+12))
	H = *(*int32)(unsafe.Add(a, uint32(v+(ae|u)<<2)))
	if H == -1 {
		goto x
	}
	w = H + v
	I = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if I == d {
		y = w
		goto h
	}
	k = w
	l = I
y:
	af = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if af != u {
		goto d
	}
	if l == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if J != ag {
		goto d
	}
	ah = Fn28009(m, l+16, d+16, J)
	a = m.M
	if ah == 0 {
		y = k
		goto h
	}
d:
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if K == -1 {
		goto z
	}
	x = K + v
	L = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if L != d {
		k = x
		l = L
		goto y
	}
	y = x
h:
	n = y
i:
	if n == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if ai != i {
		goto g
	}
	goto u
v:
	ac = Fn11774(m, d)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = ad
	goto w
x:
	n = 0
	goto i
z:
	n = 0
	goto i
}
func Fn9302(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, o, e, p, q, c, b, r, g, f, h, s, t, u, v int32
	var w, x, i, y, z, A, B, C, D, j, k, E, d, F int32
	_ = u
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = Fn9574(m, l2, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
	Fn9601(m, l2, 8435234, 7)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	B = *(*int32)(unsafe.Add(a, _consts[12]))
	if B != 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(D)+188))
	if j != 0 {
		goto h
	}
b:
	return
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	return
e:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	q = m.G0
	c = q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	b = Fn9490(m, 24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	base.MemoryCopy(m, b+16, int32(8435234), g)
	*(*uint8)(unsafe.Add(a, uint32(b+23))) = uint8(f)
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = *(*int32)(unsafe.Add(a, uint32(h)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	u = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, b, c, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if w&64 != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	i = x - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	Fn9443(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	Fn11805(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.G0 = c + 16
	goto f
g:
	Fn11805(m, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	return
h:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = *(*int32)(unsafe.Add(a, uint32(k)+16))
	d = 0
	Fn10039(m, j, k, E, d, d, d, d, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, c, d, l, n, e, o, p, f, q, r, g, s, t, h int32
	var u, v, i, w, x, j int32
	if l2 < l3 {
		goto b
	}
a:
	return 0
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b = k + l2*36
	c = l3 - l2
c:
	d = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if d < 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = *(*int32)(unsafe.Add(a, uint32(l+d<<5)))
	if n == l1 {
		return 1
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if e < 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	p = *(*int32)(unsafe.Add(a, uint32(o+e<<5)))
	if p == l1 {
		return 1
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if f < 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	r = *(*int32)(unsafe.Add(a, uint32(q+f<<5)))
	if r == l1 {
		return 1
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g < 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	t = *(*int32)(unsafe.Add(a, uint32(s+g<<5)))
	if t == l1 {
		return 1
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if h < 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	v = *(*int32)(unsafe.Add(a, uint32(u+h<<5)))
	if v == l1 {
		return 1
	}
h:
	i = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if i < 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	x = *(*int32)(unsafe.Add(a, uint32(w+i<<5)))
	if x == l1 {
		return 1
	}
i:
	j = c - 1
	if j != 0 {
		b = b + 36
		c = j
		goto c
	}
	goto a
	goto a
}
func Fn9358(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, u, R, v, w, b, f, S, T, U, c, d, x, y, V, z int32
	var W, X, j, k, Y, A, l, B, g, h, Z, C, aa, ab, D, n int32
	var E, o, p, F, ac, ad, ae, G, af, H, ag, I, J, i, ah, ai int32
	var K, q, r, e, L, aj, N, O, ak, al, am, an, ao, ap, aq, ar int32
	var s, as, P, at, Q int32
	var au, av int64
	_ = W
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if u != 0 {
		goto j
	}
k:
	return
j:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = t
	w = u
	b = R
	f = t
l:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if S&4 != 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = T
	d = U
	x = f
	y = b + 24
n:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if V == 0 {
		goto a
	}
	if c != 0 {
		goto o
	}
	F = 0
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ac&4 != 0 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H+(ag|d)<<2)))
	if I == -1 {
		q = F
		goto d
	}
	J = I
q:
	i = J + H
	ah = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ah != d {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ai != 0 {
		goto f
	}
	r = i
g:
	e = r
r:
	if e == 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if L != aj {
		goto a
	}
	switch L - 5 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	}
	am = Fn11691(m, b, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if am != 0 {
		goto c
	}
a:
	Q = w - 1
	if Q != 0 {
		v = c
		w = Q
		b = y
		f = x
		goto l
	}
	goto k
m:
	c = v
	d = f
	x = f + 1
	y = b + 16
	goto n
o:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z == 0 {
		goto u
	}
	j = z
v:
	k = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	A = *(*int32)(unsafe.Add(a, uint32(k+(Y|j)<<2)))
	if A == -1 {
		goto w
	}
	l = A + k
	B = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if B == c {
		o = l
		goto h
	}
	g = l
	h = B
x:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if Z != j {
		goto e
	}
	if h == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C != aa {
		goto e
	}
	ab = Fn28009(m, h+16, c+16, C)
	a = m.M
	if ab == 0 {
		o = g
		goto h
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if D == -1 {
		goto y
	}
	n = D + k
	E = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if E != c {
		g = n
		h = E
		goto x
	}
	o = n
h:
	p = o
i:
	e = p
	goto r
u:
	W = Fn11774(m, c)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = X
	goto v
w:
	p = 0
	goto i
y:
	p = 0
	goto i
d:
	r = q
	goto g
p:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(d) < uint32(ad) {
		goto z
	}
A:
	r = 0
	goto g
z:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	G = ae + d<<4
	af = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if af != 0 {
		q = G
		goto d
	}
	goto A
B:
	q = F
	goto d
f:
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if K != -1 {
		J = K
		goto q
	}
	goto B
c:
	if c != 0 {
		goto C
	}
	aq = Fn11307(m, l0, d, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	s = aq
D:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if as == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = at + 1
	goto a
s:
	au = *(*int64)(unsafe.Add(a, uint32(b)))
	av = *(*int64)(unsafe.Add(a, uint32(e)))
	if au != av {
		goto a
	}
	goto c
t:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if N == O {
		goto c
	}
	ak = Fn11348(m, N, O, 7279, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak == 0 {
		goto c
	}
	goto a
b:
	return
C:
	ao = Fn11292(m, l0, c, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	s = ao
	goto D
}
func Fn9370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var p, b, c, q, r, s, t, u, e, v, f, g, h, w, x, y int32
	var z, i, A, B, j, k, d, C, l, D, n, E, F, o, G, H int32
	_, _, _, _ = q, s, w, A
	p = m.G0
	b = p - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[78]))
	if 0 <= l2 {
		goto c
	}
	s = Fn27978(m, 9225780, 3, 1, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if uint32(l4) < uint32(u) {
		goto e
	}
	e = l3
f:
	Fn9369(m, l0, e, l4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l2 < 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if f == 0 {
		goto b
	}
	g = l2 << 5
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f+g)+28)))
	if h&1 != 0 {
		goto g
	}
	i = h
h:
	if i&48 == 16 {
		goto i
	}
j:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if j == 0 {
		goto b
	}
	k = l2 * 24
	d = j + k
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if l != 0 {
		goto k
	}
	n = 0
l:
	Fn9371(m, C, l, n, l5)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	o = F + k
	G = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if G&1 == 0 {
		goto b
	}
	Fn9372(m, o+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	q = Fn27967(m, c, 9225298, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto d
	}
a:
	return
e:
	e = 8
	goto f
g:
	w = Fn27978(m, 9084303, 6, 1, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+g)+28)))
	i = z
	goto h
i:
	A = Fn27978(m, 9127354, 6, 1, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto j
k:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	n = int32(uint32(D&2) >> 1)
	goto l
}
func Fn9605(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, o, b, p, f, h, c, g, q, r, i, s, t, j, k, u int32
	var l, v, w, n, x, y, z, A, B, C, D, E, F, d int32
	e = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if p != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto c
	}
	c = f
	g = h
f:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	if q == 1 {
		goto g
	}
h:
	j = c + 16
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k != 0 {
		c = j
		g = k
		goto f
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if u == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.T0[l].(func(*base.Module, int32))(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = l0
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	z = m.T0[n].(func(*base.Module, int32, int32) int32)(m, x, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = 0
	d = e
b:
	m.G0 = b + 32
	return d
i:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	Fn11874(m, 16, 8829827, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	Fn11872(m, 32, 8937075, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	d = -1
	goto b
g:
	r = Fn28022(m, g)
	a = m.M
	i = Fn11257(m, 25637252, g, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if t == 0 {
		goto e
	}
	goto h
a:
	return 0
}
func Fn9692(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, q, r, d, s, e, i, t, j, u, v, f, k, b, l, w int32
	var x, y, z, g, n, h, o, A, p, B int32
	c = 0
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < c {
		goto c
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if d&128 != 0 {
		goto d
	}
	if d&65535 == 3 {
		goto e
	}
	f = int32(uint32(d)>>8) & 255
	if f == 0 {
		goto b
	}
	k = f & 3
	if 1024 <= uint32(d&65535) {
		goto f
	}
	n = c
g:
	h = n<<2 + l0 + 8
	o = k
h:
	m.T0[l1].(func(*base.Module, int32, int32))(m, h, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = o - 1
	if p != 0 {
		h = h + 4
		o = p
		goto h
	}
b:
	B = m.G0
	m.G0 = B + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s == 0 {
		goto b
	}
	e = l0 + 12
	i = c
i:
	m.T0[l1].(func(*base.Module, int32, int32))(m, e, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = i + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(j) < uint32(u) {
		e = e + 4
		i = j
		goto i
	}
	goto b
a:
	return
e:
	m.T0[l1].(func(*base.Module, int32, int32))(m, l0+16, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	b = l0 + 20
	l = c
j:
	m.T0[l1].(func(*base.Module, int32, int32))(m, b-12, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.T0[l1].(func(*base.Module, int32, int32))(m, b-8, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.T0[l1].(func(*base.Module, int32, int32))(m, b-4, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.T0[l1].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = l + 4
	if f&252 != g {
		b = b + 16
		l = g
		goto j
	}
	if k == 0 {
		goto b
	}
	n = g
	goto g
}
func Fn9916(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, g, c, h, d, p, e, f, q, r, i, s, j, b, t, u int32
	var v, w, k, l, n int32
	var x, y, z int64
	o = *(*int32)(unsafe.Add(a, _consts[80]))
	g = *(*int32)(unsafe.Add(a, _consts[81]))
	if uint32(l0) < uint32(g) {
		goto a
	}
	n = 0
b:
	*(*int32)(unsafe.Add(a, _consts[81])) = l0
	return n
a:
	c = o + l0*28
	h = g - l0
c:
	d = *(*int32)(unsafe.Add(a, _consts[82]))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if p != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+68))
	w = *(*int32)(unsafe.Add(a, uint32(c+16)))
	k = v + w*28
e:
	l = h - 1
	if l != 0 {
		c = c + 28
		h = l
		goto c
	}
	n = k
	goto b
d:
	e = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = e + 1
	f = *(*int32)(unsafe.Add(a, _consts[83]))
	if uint32(e) < uint32(f) {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = f << 2
	r = *(*int32)(unsafe.Add(a, uint32(d)+68))
	i = Fn9491(m, r, f*112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = i
	j = i
h:
	b = j + e*28
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = -1
	t = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	x = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	k = b
	goto e
f:
	q = *(*int32)(unsafe.Add(a, uint32(d)+68))
	j = q
	goto h
g:
	return 0
}
func Fn9974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, i, j, k, l, b, n, o, d, p, q, e, r, s, t int32
	var f, g, u, v, w, x, y, z, A int32
	_ = x
	h = m.G0
	c = h - 336
	m.G0 = c
	base.MemoryFill(m, c+4, int32(0), int32(332))
	i = Fn28022(m, l0)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[85]))
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	b = Fn9622(m, c+4, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o | 268435456
	if l1 == 0 {
		goto c
	}
	d = Fn9441(m, 44)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn11260(m, d, 0, 1104, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if e == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if r != 2 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[86]))
	t = *(*int32)(unsafe.Add(a, uint32(s+e)))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = d
d:
	f = 23143504
	g = 25639644
e:
	Fn9973(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[79]))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+76)))
	x = Fn9609(m, b, f, b+44, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	Fn9624(m, b, 1, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+240)) = 25639648
		m.G0 = c + 336
		return b
	}
a:
	return 0
c:
	f = 23143440
	g = 25639640
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	goto d
}
func Fn10102(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, h, i, j, k, l, n, f, d, o, p, q, t, b, c, u int32
	var v, w, x, y, z, A, B, r, C, s, D, g int32
	var E int64
	_ = y
	e = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h&e == 0 {
		goto d
	}
	i = h & -2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		g = e
		goto c
	}
	k = i + 8
	l = k
	n = k + j<<2
e:
	f = l
f:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if o&128 != 0 {
		goto g
	}
	p = o & 33554431
h:
	if p == 0 {
		goto i
	}
	t = m.G0
	b = t - 32
	m.G0 = b
	E = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	c = Fn9856(m, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = Fn9858(m, x, b+28, b+24, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	Fn11880(m, 9036527, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r&64 != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	s = C - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto b
	}
	if r&128 != 0 {
		goto j
	}
	Fn9443(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	g = 0
c:
	return g
d:
	l = l0 + 24
	n = l0 + 28
	goto e
g:
	p = 0
	goto h
i:
	q = f + 4
	if uint32(q) < uint32(n) {
		f = q
		goto f
	}
	g = e
	goto c
a:
	return 0
j:
	Fn28045(m, c)
	a = m.M
	goto b
}
func Fn10211(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, o, p, q, b, r, s, f, t, g, u, v, h, i int32
	var w, x, y, j, k, z, l, n, A, B int32
	_, _ = u, x
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if d != o {
		b = 0
		goto a
	}
	if uint32(d) < 4 {
		b = 1
		goto a
	}
	p = Fn11691(m, c, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	b = p
a:
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	if r != 0 {
		goto d
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if f != 18 {
		goto e
	}
	if b != 0 {
		goto f
	}
	u = 25493620
	v = *(*int32)(unsafe.Add(a, _consts[87]))
	h = v - 1
	*(*int32)(unsafe.Add(a, _consts[87])) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if h == 0 {
		goto g
	}
h:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if w != 1 {
		l = i
		goto b
	}
	n = i
i:
	A = Fn10127(m, l0, n)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		return A
	}
c:
	return 0
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	return s
b:
	return l
j:
	if b == 0 {
		goto k
	}
	x = 25493620
	y = *(*int32)(unsafe.Add(a, _consts[87]))
	j = y - 1
	*(*int32)(unsafe.Add(a, _consts[87])) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if j == 0 {
		goto l
	}
m:
	z = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if z == 1 {
		n = k
		goto i
	}
	l = k
	goto b
e:
	if f == 34 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto n
	}
	g = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l0+t)+8)) = g
	return l1 + 28
n:
	g = 3
	goto o
f:
	return l1 + 56
g:
	*(*int32)(unsafe.Add(a, _consts[87])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto h
k:
	return l1 + 56
l:
	*(*int32)(unsafe.Add(a, _consts[87])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
}
func Fn10281(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, p, f, q, r, b, s, t, g, u, v, w, x, j, y int32
	var e, z, d, A, k, B, C, D, h, E, F, i, G, l, H, n int32
	var I, J, K int32
	var L, N int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = o + l0
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if q == 12 {
		goto e
	}
	b = f
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if s == 0 {
		h = b
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if t == 10 {
		goto g
	}
	e = b
h:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = L
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	k = A - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if C&-1008 != 0 {
		goto a
	}
	Fn11215(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
a:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if G == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	n = H - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11804(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
d:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	return K + 28
e:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	b = r
	goto f
c:
	N = *(*int64)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(h))) = N
	goto a
g:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if u != 0 {
		goto j
	}
	j = g + 8
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if y == 0 {
		h = j
		goto c
	}
	e = j
	goto h
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Fn10108(m, b, c, 2, int32(uint32(w)>>31))
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto a
	}
b:
	return 0
i:
	Fn11804(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10285(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, o, c, p, q, g, r, s, t, u, j, v, d, h, w, k int32
	var e, x, y, l, z, A, B, f, i, C, n, D, E int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if p == 0 {
		f = c
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q == 10 {
		goto d
	}
	d = c
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if k&65280 != 0 {
		goto f
	}
g:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	l = y - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if A&-1008 != 0 {
		goto a
	}
	Fn11215(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
a:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	return E + 28
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	if n&65280 == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = D + 1
	goto a
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if r != 0 {
		goto i
	}
	j = g + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if v == 0 {
		f = j
		goto b
	}
	d = j
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Fn10108(m, c, b, 1, int32(uint32(t)>>31))
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto a
	}
c:
	return 0
f:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = x + 1
	goto g
h:
	Fn11804(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn10482(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, b, E, F, G, n, o, p, q, H, c, h, r, I, s, i int32
	var t, e, f, J, u, K, L, v, j, w, k, g, x, l, N, y int32
	var z, O, A, P, Q, R, B, C, S, T, U, V, d, W, X, Y int32
	_ = E
	D = m.G0
	b = D - 16
	m.G0 = b
	E = 25638316
	F = *(*int32)(unsafe.Add(a, _consts[89]))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + G
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(n))) = F
	o = *(*int32)(unsafe.Add(a, _consts[89]))
	if o&-4438 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = o & 4437
	p = *(*int32)(unsafe.Add(a, _consts[90]))
	if p == 0 {
		goto f
	}
	l = p
g:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l)+38)))
	if N != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[91]))
	if y == 0 {
		goto h
	}
	B = l
	C = y
i:
	S = *(*int32)(unsafe.Add(a, _consts[18]))
	T = *(*int32)(unsafe.Add(a, uint32(S)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	U = Fn11291(m, C, T, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if U == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[90]))
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+38)) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	*(*uint8)(unsafe.Add(a, uint32(d)+37)) = uint8(Y)
a:
	m.G0 = b + 16
	return l1 + 28
f:
	q = *(*int32)(unsafe.Add(a, _consts[92]))
	H = *(*int32)(unsafe.Add(a, _consts[18]))
	c = *(*int32)(unsafe.Add(a, uint32(H)+80))
	h = *(*int32)(unsafe.Add(a, uint32(q)+16))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = *(*int32)(unsafe.Add(a, uint32(h+(r|I)<<2)))
	if s == -1 {
		goto j
	}
	i = s + h
	t = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if t == c {
		k = i
		goto d
	}
	e = i
	f = t
k:
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if J != r {
		goto b
	}
	if f == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u != K {
		goto b
	}
	L = Fn28009(m, f+16, c+16, u)
	a = m.M
	if L == 0 {
		k = e
		goto d
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v == -1 {
		goto l
	}
	j = v + h
	w = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if w != c {
		e = j
		f = w
		goto k
	}
	k = j
d:
	g = k
e:
	if g == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[90])) = x
	l = x
	goto g
j:
	g = 0
	goto e
l:
	g = 0
	goto e
h:
	z = Fn9467(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = z
	A = 0
	Fn11260(m, z, 8, A, A)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		Q = *(*int32)(unsafe.Add(a, _consts[91]))
		R = *(*int32)(unsafe.Add(a, _consts[90]))
		B = R
		C = Q
		goto i
	}
c:
	return 0
}
func Fn10573(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, r, s, c, g, h, t, u, i, d, v, w, e, x, b int32
	var j, k, y, z, A, B, C, l, D, E, f, F, n, G, o, H int32
	var I, J, K int32
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + s
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if g == 8 {
		i = c
		goto c
	}
	if g != 10 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	switch t {
	case 0:
		goto f
	default:
	case 8:
		i = h + 8
		goto c
	}
a:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if F == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	o = G - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11804(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
d:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = m.G0
	m.G0 = K + 32
	return J + 28
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = l0 + r
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v == 6 {
		goto g
	}
	e = Fn11650(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	b = e
	j = e
h:
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	y = *(*int32)(unsafe.Add(a, uint32(k)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+44))
	m.T0[z].(func(*base.Module, int32, int32, int32))(m, k, j, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if B&64 != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	l = C - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto a
	}
	Fn9443(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
f:
	Fn10099(m, l0)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto a
	}
b:
	return 0
g:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	b = 0
	j = w
	goto h
}
func Fn10866(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, g, p, b, h, i, q, j, d, k, r, s, e, t, u int32
	var c, v, w, x, y, z, A, f, B, C, l, D, E, F, G int32
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + p
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if h != 8 {
		goto e
	}
	j = b
f:
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = r + s
	t = *(*int32)(unsafe.Add(a, uint32(d)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+36))
	c = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, k, 2, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if w != 15 {
		goto h
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if x == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+y)+8)) = 1
b:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = m.G0
	m.G0 = G + 32
	return F + 28
d:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10860(m, d, k, e, l1, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if C&33554431 != 0 {
		goto j
	}
	l = 0
k:
	Fn10434(m, c, l, l1, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
c:
	Fn10322(m, b, g, l1, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
l:
	Fn10099(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
e:
	switch h {
	case 0:
		goto l
	default:
		goto c
	case 10:
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if q != 8 {
		goto c
	}
	j = i + 8
	goto f
a:
	return 0
i:
	Fn10434(m, c, 0, l1, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
j:
	l = f
	goto k
}
func Fn10919(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, d, l, n, e, o, p, f, g, q, r, s, t, h, u int32
	var v, i, j, w, x, y, z, b int32
	_, _ = o, u
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + k
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if uint32(d) < 2 {
		goto b
	}
	if d == 10 {
		goto d
	}
e:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if e != 34 {
		goto f
	}
	o = 25493620
	p = *(*int32)(unsafe.Add(a, _consts[87]))
	f = p - 1
	*(*int32)(unsafe.Add(a, _consts[87])) = f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if f == 0 {
		goto g
	}
h:
	q = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if q != 1 {
		b = g
		goto a
	}
	r = Fn10127(m, l0, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	return r
i:
	return l1 + 56
a:
	return b
b:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if h == 34 {
		goto i
	}
	if h == 18 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+z)+8)) = 2
	b = l1 + 28
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if n == 1 {
		goto b
	}
	goto e
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+t)+8)) = 3
	return l1 + 28
f:
	if e != 18 {
		goto k
	}
	return l1 + 56
g:
	*(*int32)(unsafe.Add(a, _consts[87])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto h
c:
	return 0
j:
	u = 25493620
	v = *(*int32)(unsafe.Add(a, _consts[87]))
	i = v - 1
	*(*int32)(unsafe.Add(a, _consts[87])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto l
	}
m:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if w != 1 {
		b = j
		goto a
	}
	x = Fn10127(m, l0, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	return x
l:
	*(*int32)(unsafe.Add(a, _consts[87])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
}
func Fn10947(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, o, p, q, r, s, g, h, i, t, u, d, j, v, c, e int32
	var w, f, x, y, k, l, z, A, B, n int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if o&2 != 0 {
		goto c
	}
	Fn11805(m, b+56)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn11805(m, b+72)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + g
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if i == 0 {
		goto d
	}
	d = h
	j = i
e:
	if j&255 == 10 {
		goto f
	}
	c = d
g:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	if f&65280 != 0 {
		goto h
	}
	k = f
i:
	if k&255 != 4 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l <= z {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
b:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if A != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return 1
c:
	p = Fn10932(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return p
	}
a:
	return 0
d:
	Fn10105(m, g, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	d = 25638056
	j = u
	goto e
f:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	c = v + 8
	goto g
h:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	k = y
	goto i
j:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + B
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1
	goto k
}
func Fn11019(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, n, o, p, q, r, b, s, t, f, u, g, v, w, h int32
	var i, x, y, z, j, k, A, l, B, C, d int32
	_, _ = v, y
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if n == 7 {
		goto d
	}
	Fn11021(m, c, e, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = 0
e:
	s = *(*int32)(unsafe.Add(a, _consts[12]))
	if s != 0 {
		goto f
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if f != 18 {
		goto g
	}
	if b != 0 {
		goto h
	}
	v = 25493620
	w = *(*int32)(unsafe.Add(a, _consts[87]))
	h = w - 1
	*(*int32)(unsafe.Add(a, _consts[87])) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if h == 0 {
		goto i
	}
j:
	x = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if x == 1 {
		l = i
		goto b
	}
	d = i
c:
	return d
d:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = Fn11020(m, o, e, l0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = p
		goto e
	}
a:
	return 0
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	return t
b:
	B = Fn10127(m, l0, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = B
	goto c
k:
	if b == 0 {
		goto l
	}
	y = 25493620
	z = *(*int32)(unsafe.Add(a, _consts[87]))
	j = z - 1
	*(*int32)(unsafe.Add(a, _consts[87])) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if j == 0 {
		goto m
	}
n:
	A = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if A != 1 {
		d = k
		goto c
	}
	l = k
	goto b
g:
	if f == 34 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto o
	}
	g = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l0+u)+8)) = g
	return l1 + 28
o:
	g = 3
	goto p
h:
	return l1 + 56
i:
	*(*int32)(unsafe.Add(a, _consts[87])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto j
l:
	return l1 + 56
m:
	*(*int32)(unsafe.Add(a, _consts[87])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto n
}
func Fn11238(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, b, u, v, w, x, y, z, i, j, c, k, l, n, f int32
	var A, B, C, d, D, E, g, o, p, q, F, h, r, G, e, H int32
	var I int64
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if w != 0 {
		goto a
	}
	Fn11235(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	z = y | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(z)
a:
	i = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if i == 0 {
		d = b
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if j == 0 {
		goto g
	}
	f = j
h:
	A = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if A != 0 {
		d = f
		goto c
	}
	B = Fn11234(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	d = B
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if D == 0 {
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	if E == 0 {
		goto d
	}
	g = d + 56
	o = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if o&65280 == 0 {
		e = g
		goto e
	}
	if o&255 == 10 {
		goto i
	}
	h = g
j:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	e = h
e:
	I = *(*int64)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l1))) = I
d:
	return
f:
	Fn9528(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return
	}
b:
	return
g:
	c = i
k:
	k = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if k != 0 {
		c = k
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if l != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	f = c
	goto h
l:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l)+140)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = n
	goto m
i:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	q = p + 8
	F = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if F == 0 {
		e = q
		goto e
	}
	h = q
	goto j
}
func Fn11239(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, b, u, v, w, x, y, z, i, j, c, k, l, n, f int32
	var A, B, C, d, D, E, g, o, p, q, F, h, r, G, e, H int32
	var I int64
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if w != 0 {
		goto a
	}
	Fn11235(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	z = y | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(z)
a:
	i = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if i == 0 {
		d = b
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if j == 0 {
		goto g
	}
	f = j
h:
	A = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if A != 0 {
		d = f
		goto c
	}
	B = Fn11234(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	d = B
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if D == 0 {
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	if E == 0 {
		goto d
	}
	g = d + 72
	o = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if o&65280 == 0 {
		e = g
		goto e
	}
	if o&255 == 10 {
		goto i
	}
	h = g
j:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	e = h
e:
	I = *(*int64)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l1))) = I
d:
	return
f:
	Fn9528(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return
	}
b:
	return
g:
	c = i
k:
	k = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if k != 0 {
		c = k
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if l != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	f = c
	goto h
l:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l)+140)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = n
	goto m
i:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	q = p + 8
	F = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if F == 0 {
		e = q
		goto e
	}
	h = q
	goto j
}
func Fn11295(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bP, u, bQ, au, j, S, bR, av, bS, bT, bU, bV, bW, bX, bY, I int32
	var aw, ax, bZ, ay, az, b0, b1, b2, T, b3, b4, aA, b5, aB, aC, b6 int32
	var aD, b7, aE, U, V, aF, aG, b8, aH, J, aI, b9, aJ, aK, aL, aM int32
	var c, ca, cb, cc, cd, aN, ce, aO, aP, cf, v, w, cg, aQ, K, aR int32
	var aS, ch, ci, aT, cj, ck, cl, aU, cm, cn, L, aV, W, co, cp, aW int32
	var cq, cr, cs, X, Y, aX, ct, b, d, x, cu, aY, k, aZ, Z, l int32
	var h, a0, a1, cv, cw, a2, cx, cy, cz, a3, cA, aa, ab, a4, a5, a6 int32
	var y, ac, a7, a8, cB, cC, ad, a9, ba, bb, bc, ae, n, z, cD, af int32
	var bd, be, A, cE, ag, bf, bg, ah, bh, ai, bi, i, bj, B, C, e int32
	var o, bk, bl, cF, cG, bm, cH, cI, cJ, bn, cK, f, N, D, aj, bo int32
	var bp, ak, cL, bq, E, cM, cN, cO, O, p, cP, br, cQ, cR, bs, cS int32
	var bt, g, al, cT, am, bu, bv, an, P, F, q, cU, ao, bw, bx, G int32
	var cV, ap, by, bz, aq, bA, bB, Q, r, bC, bD, bE, ar, bF, as, bG int32
	var H, R, cW, bH, s, at, bI, bJ, cX, cY, cZ, bK, t, c0, bL, c1 int32
	var c2, bM, c3, bN, bO int32
	var c4, c5 int64
	bP = m.G0
	u = bP - 16
	m.G0 = u
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(int32(uint32(au)>>5)+au) < uint32(bQ) {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j) <= 33554431 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = 103079215132
	*(*int32)(unsafe.Add(a, uint32(u))) = j << 1
	Fn9438(m, l1, 9229820, u)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
s:
	bO = -1
t:
	m.G0 = u + 16
	return bO
c:
	T = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b3 == T {
		goto u
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aO = ce << 2
	aP = 0 - aO
	if aP != 0 {
		goto v
	}
w:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if w == cg {
		goto x
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if cn == 0 {
		goto y
	}
	L = 0
	aV = T
z:
	W = L + v
	co = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(W+16)))
	aW = (co | cp) << 2
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(aW+cq)))
	*(*int32)(unsafe.Add(a, uint32(W+12))) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(cs+aW))) = L
	X = aV + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(Y) <= uint32(X) {
		goto A
	}
	aX = L + 24
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(W+32))))
	if ct != 0 {
		L = aX
		aV = X
		goto z
	}
	b = Y
	d = X
	x = aX + v
B:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if cu == 0 {
		goto C
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[94]))
	if a6 == 0 {
		ai = b
		goto g
	}
	y = *(*int32)(unsafe.Add(a, _consts[95]))
	ac = 12
	a7 = a6 * ac
	a8 = a7 - ac
	cB = base.I32_div_u_s(a8, ac)
	if cB&1 == 0 {
		goto D
	}
	bc = y
	ae = b
E:
	if uint32(a8) < 12 {
		ai = ae
		goto g
	}
	n = bc
	z = ae
F:
	cD = *(*int32)(unsafe.Add(a, uint32(n)))
	if l0 == cD {
		goto G
	}
	A = z
H:
	cE = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if l0 == cE {
		goto I
	}
	ah = A
J:
	bh = n + 24
	if bh != y+a7 {
		n = bh
		z = ah
		goto F
	}
	ai = ah
g:
	bi = d + 1
	if uint32(b) <= uint32(bi) {
		H = d
		goto d
	}
	i = x
	bj = b
	B = bi
	C = ai
	e = d
	o = x
K:
	bk = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if bk != 0 {
		goto L
	}
	bE = i
	ar = bj
	bF = C
	as = e
M:
	bG = B + 1
	if uint32(bG) < uint32(ar) {
		i = bE
		bj = ar
		B = bG
		C = bF
		e = as
		o = o + 24
		goto K
	}
	H = as
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H
	R = H
N:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if cW == 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, _consts[94]))
	if bH == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[95]))
	at = 12
	bI = bH * at
	bJ = bI - at
	cX = base.I32_div_u_s(bJ, at)
	if cX&1 == 0 {
		goto O
	}
	bK = s
P:
	if uint32(bJ) < 12 {
		goto a
	}
	t = bK
Q:
	c0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if c0 != l0 {
		goto h
	}
	bL = t + 4
	c1 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if c1 != w {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = R
h:
	c2 = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if c2 != l0 {
		goto i
	}
	bM = t + 16
	c3 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if c3 != w {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = R
i:
	bN = t + 24
	if bN != bI+s {
		t = bN
		goto Q
	}
a:
	bO = 0
	goto t
r:
	S = j << 6
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bS&128 != 0 {
		goto R
	}
	if l1 != 0 {
		goto S
	}
	bX = Fn9490(m, S)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	I = bX
j:
	if I == 0 {
		goto s
	}
	aw = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0 - j<<(uint(aw)%32)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j << 1
	ax = I + j<<4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ax
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ay = bZ * 24
	if ay != 0 {
		goto T
	}
U:
	az = bR<<(uint(aw)%32) + av
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if b0&128 != 0 {
		goto V
	}
	Fn9443(m, az)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	goto c
R:
	bT = Fn9441(m, S)
	a = m.M
	bU = m.ExcPending
	if bU == 0 {
		I = bT
		goto j
	}
b:
	return 0
S:
	bV = Fn9502(m, S)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	I = bV
	goto j
T:
	base.MemoryCopy(m, ax, av, ay)
	goto U
V:
	Fn28045(m, az)
	a = m.M
	goto c
u:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if b4&8 != 0 {
		goto a
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aA
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = b5 << 2
	aC = aA - aB
	if aC != 0 {
		goto W
	}
X:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aD
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if b7 == aD {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, _consts[94]))
	if aE == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[95]))
	V = 12
	aF = aE * V
	aG = aF - V
	b8 = base.I32_div_u_s(aG, V)
	aH = (b8 + 1) & 3
	if aH != 0 {
		goto Y
	}
	aM = U
Z:
	if uint32(aG) < 36 {
		goto a
	}
	c = aM
aa:
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if l0 == ca {
		goto ab
	}
ac:
	cb = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if l0 == cb {
		goto ad
	}
ae:
	cc = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if l0 == cc {
		goto af
	}
ag:
	cd = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if l0 == cd {
		goto ah
	}
ai:
	aN = c + 48
	if aN != aF+U {
		c = aN
		goto aa
	}
	goto a
W:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryFill(m, b6+aB, int32(255), aC)
	goto X
Y:
	J = U
	aI = aH * 12
aj:
	b9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if l0 == b9 {
		goto ak
	}
al:
	aJ = 12
	aK = J + aJ
	aL = aI - aJ
	if aL != 0 {
		J = aK
		aI = aL
		goto aj
	}
	aM = aK
	goto Z
ak:
	*(*int32)(unsafe.Add(a, uint32(J+4))) = 0
	goto al
ab:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 0
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 0
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 0
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(c+40))) = 0
	goto ai
v:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryFill(m, cf+aO, int32(255), aP)
	goto w
x:
	aQ = 0
	K = aQ
	aR = aQ
am:
	aS = K + v
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(aS+16)))
	aT = (ch | ci) << 2
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(aT+cj)))
	*(*int32)(unsafe.Add(a, uint32(aS+12))) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(cl+aT))) = K
	aU = aR + 1
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aU) < uint32(cm) {
		K = K + 24
		aR = aU
		goto am
	}
	goto a
A:
	R = Y
	goto N
y:
	b = w
	d = T
	x = v
	goto B
C:
	aY = d + 1
	if uint32(b) <= uint32(aY) {
		H = d
		goto d
	}
	k = x + 24
	aZ = b
	Z = aY
	l = d
	h = x
an:
	a0 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a0 != 0 {
		goto ao
	}
	aa = aZ
	ab = l
	a4 = h
ap:
	a5 = Z + 1
	if uint32(a5) < uint32(aa) {
		k = k + 24
		aZ = aa
		Z = a5
		l = ab
		h = a4
		goto an
	}
	H = ab
	goto d
ao:
	c4 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(h))) = c4
	a1 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = a1
	cv = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a2 = (a1 | cw) << 2
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(a2+cx)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(cz+a2))) = l * 24
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(a3) <= uint32(l) {
		goto k
	}
	if uint32(Z) < uint32(a3) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l
k:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aa = cA
	ab = l + 1
	a4 = h + 24
	goto ap
D:
	cC = *(*int32)(unsafe.Add(a, uint32(y)))
	if l0 == cC {
		goto aq
	}
	bb = b
ar:
	bc = y + 12
	ae = bb
	goto E
aq:
	ad = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if uint32(ad) < uint32(b) {
		goto as
	}
	a9 = b
at:
	if uint32(d) < uint32(ad) {
		goto au
	}
	ba = b
av:
	bb = ba
	goto ar
as:
	a9 = ad
	goto at
au:
	ba = a9
	goto av
G:
	af = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if uint32(af) < uint32(z) {
		goto aw
	}
	bd = z
ax:
	if uint32(d) < uint32(af) {
		goto ay
	}
	be = z
az:
	A = be
	goto H
aw:
	bd = af
	goto ax
ay:
	be = bd
	goto az
I:
	ag = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if uint32(ag) < uint32(A) {
		goto aA
	}
	bf = A
aB:
	if uint32(d) < uint32(ag) {
		goto aC
	}
	bg = A
aD:
	ah = bg
	goto J
aA:
	bf = ag
	goto aB
aC:
	bg = bf
	goto aD
L:
	c5 = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(i))) = c5
	bl = *(*int32)(unsafe.Add(a, uint32(o)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bl
	cF = *(*int32)(unsafe.Add(a, uint32(o)+44))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bm = (bl | cG) << 2
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(bm+cH)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(cJ+bm))) = e * 24
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(bn) <= uint32(e) {
		goto l
	}
	if uint32(B) < uint32(bn) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
l:
	if uint32(B) < uint32(C) {
		goto aE
	}
	f = *(*int32)(unsafe.Add(a, _consts[95]))
	N = 12
	D = f + N
	aj = *(*int32)(unsafe.Add(a, _consts[94]))
	bo = aj * N
	bp = f + bo
	ak = bo - N
	cL = base.I32_div_u_s(ak, N)
	bq = cL & 1
	E = C
aF:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if cM == 0 {
		goto m
	}
	if aj == 0 {
		goto aG
	}
	if bq != 0 {
		O = f
		goto e
	}
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	if cN != l0 {
		O = D
		goto e
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cO != E {
		O = D
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	O = D
e:
	if uint32(ak) < 12 {
		goto m
	}
	p = O
aH:
	cP = *(*int32)(unsafe.Add(a, uint32(p)))
	if cP != l0 {
		goto n
	}
	br = p + 4
	cQ = *(*int32)(unsafe.Add(a, uint32(br)))
	if cQ != E {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = e
n:
	cR = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cR != l0 {
		goto o
	}
	bs = p + 16
	cS = *(*int32)(unsafe.Add(a, uint32(bs)))
	if cS != E {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = e
o:
	bt = p + 24
	if bt != bp {
		p = bt
		goto aH
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aj == 0 {
		goto aI
	}
	al = E + 1
	if bq != 0 {
		an = f
		P = g
		goto p
	}
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	if cT != l0 {
		an = D
		P = g
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(am) < uint32(g) {
		goto aJ
	}
	bu = g
aK:
	if uint32(am) < uint32(al) {
		goto aL
	}
	bv = bu
aM:
	an = D
	P = bv
p:
	if uint32(ak) < 12 {
		Q = g
		r = P
		goto f
	}
	F = P
	q = an
aN:
	cU = *(*int32)(unsafe.Add(a, uint32(q)))
	if l0 == cU {
		goto aO
	}
	G = F
aP:
	cV = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if l0 == cV {
		goto aQ
	}
	aq = G
aR:
	bA = q + 24
	if bA != bp {
		F = aq
		q = bA
		goto aN
	}
	Q = g
	r = aq
f:
	if uint32(r) <= uint32(B) {
		E = r
		goto aF
	}
	bC = Q
	bD = r
aS:
	bE = i + 24
	ar = bC
	bF = bD
	as = e + 1
	goto M
aE:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bC = cK
	bD = C
	goto aS
aG:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = bB
	r = bB
	goto f
aI:
	Q = g
	r = g
	goto f
aJ:
	bu = am
	goto aK
aL:
	bv = g
	goto aM
aO:
	ao = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if uint32(ao) < uint32(F) {
		goto aT
	}
	bw = F
aU:
	if uint32(ao) < uint32(al) {
		goto aV
	}
	bx = bw
aW:
	G = bx
	goto aP
aT:
	bw = ao
	goto aU
aV:
	bx = F
	goto aW
aQ:
	ap = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if uint32(ap) < uint32(G) {
		goto aX
	}
	by = G
aY:
	if uint32(ap) < uint32(al) {
		goto aZ
	}
	bz = by
a0:
	aq = bz
	goto aR
aX:
	by = ap
	goto aY
aZ:
	bz = G
	goto a0
O:
	cY = *(*int32)(unsafe.Add(a, uint32(s)))
	if cY != l0 {
		goto q
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cZ != w {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = R
q:
	bK = s + 12
	goto P
}
func Fn11511(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, k, e, l, n, N, O, aN, aO, aP, P, aQ, Q, R, S int32
	var T, o, U, aR, V, f, aS, p, q, r, W, X, aT, aU, aV, Y int32
	var aW, s, Z, aa, ab, ac, aX, t, ad, aY, aZ, u, g, v, w, ae int32
	var af, a0, a1, a2, ag, a3, ah, ai, aj, ak, x, al, a4, am, h, a5 int32
	var y, z, A, an, ao, a6, a7, a8, ap, a9, B, aq, ar, as, at, ba int32
	var C, au, bb, av, bc, bd, D, i, E, F, aw, ax, be, bf, bg, ay int32
	var bh, az, aA, aB, aC, G, aD, bi, aE, j, bj, H, I, J, aF, aG int32
	var bk, bl, bm, aH, bn, K, aI, aJ, aK, aL, bo, L, aM, bp, c int32
	d = m.G0
	b = d + -64
	m.G0 = b
	if l0 == 0 {
		goto o
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aZ != 9 {
		goto p
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if bc == l2 {
		goto q
	}
	D = 0
	if l1 == D {
		c = D
		goto a
	}
	i = d + -4
	E = *(*int32)(unsafe.Add(a, _consts[13]))
	if E == 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aw != 1 {
		goto s
	}
	aC = F
t:
	G = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if i != 0 {
		goto u
	}
v:
	if G == 0 {
		goto w
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)+4))
	j = bi + 16
b:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[13]))
	if I == H {
		L = H
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aF == 1 {
		aL = J
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+24)))
	if bk&252 == 204 {
		goto x
	}
	K = J
	aI = aF
y:
	switch aI - 1 {
	case 0:
		aL = K
		goto g
	case 1:
		goto z
	default:
		L = H
	}
f:
	aM = L
A:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	Fn11880(m, 8869280, d+-48)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto e
	}
	c = D
a:
	m.G0 = b - -64
	return c
o:
	k = 0
	if l1 == k {
		c = k
		goto a
	}
	e = d + -4
	l = *(*int32)(unsafe.Add(a, _consts[13]))
	if l == 0 {
		goto B
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if N != 1 {
		goto C
	}
	T = n
D:
	o = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if e != 0 {
		goto E
	}
F:
	if o == 0 {
		goto G
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = aR + 16
c:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[13]))
	if q == p {
		t = p
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if W == 1 {
		ac = r
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(X)+24)))
	if aT&252 == 204 {
		goto H
	}
	s = r
	Z = W
I:
	switch Z - 1 {
	case 0:
		ac = s
		goto i
	case 1:
		goto J
	default:
		t = p
	}
h:
	ad = t
K:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn11880(m, 8931327, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto e
	}
	c = k
	goto a
j:
	V = 9357320
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	f = V
	goto c
B:
	if e != 0 {
		goto j
	}
	f = 9357320
	goto c
L:
	if e != 0 {
		goto j
	}
	f = 9357320
	goto c
C:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(O)+24)))
	if aN&252 == 204 {
		goto M
	}
	Q = n
	R = N
N:
	S = 1
	if uint32(S) < uint32((R-S)&255) {
		goto L
	}
	T = Q
	goto D
M:
	aO = *(*int32)(unsafe.Add(a, _consts[96]))
	aP = *(*int32)(unsafe.Add(a, uint32(O)+16))
	P = *(*int32)(unsafe.Add(a, uint32(aO+aP<<2)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	Q = P
	R = aQ
	goto N
E:
	if o != 0 {
		goto O
	}
	U = 9357320
P:
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	goto F
O:
	U = 9159636
	goto P
G:
	f = 9357320
	goto c
i:
	aX = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	t = aX + 16
	goto h
J:
	aa = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aa != 0 {
		goto Q
	}
	ab = 8676233
R:
	ad = ab
	goto K
H:
	aU = *(*int32)(unsafe.Add(a, _consts[96]))
	aV = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(aU+aV<<2)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	s = Y
	Z = aW
	goto I
Q:
	ab = aa + 16
	goto R
e:
	return 0
p:
	u = 0
	if l1 == u {
		c = u
		goto a
	}
	g = d + -4
	v = *(*int32)(unsafe.Add(a, _consts[13]))
	if v == 0 {
		goto S
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ae != 1 {
		goto T
	}
	ak = w
U:
	x = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if g != 0 {
		goto V
	}
W:
	if x == 0 {
		goto X
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	h = a4 + 16
d:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[13]))
	if z == y {
		C = y
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if an == 1 {
		at = A
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+24)))
	if a6&252 == 204 {
		goto Y
	}
	B = A
	aq = an
Z:
	switch aq - 1 {
	case 0:
		at = B
		goto l
	case 1:
		goto aa
	default:
		C = y
	}
k:
	au = C
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	Fn11880(m, 8869225, d+-32)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto e
	}
	c = u
	goto a
m:
	am = 9357320
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	h = am
	goto d
S:
	if g != 0 {
		goto m
	}
	h = 9357320
	goto d
ac:
	if g != 0 {
		goto m
	}
	h = 9357320
	goto d
T:
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+24)))
	if a0&252 == 204 {
		goto ad
	}
	ah = w
	ai = ae
ae:
	aj = 1
	if uint32(aj) < uint32((ai-aj)&255) {
		goto ac
	}
	ak = ah
	goto U
ad:
	a1 = *(*int32)(unsafe.Add(a, _consts[96]))
	a2 = *(*int32)(unsafe.Add(a, uint32(af)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(a1+a2<<2)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	ah = ag
	ai = a3
	goto ae
V:
	if x != 0 {
		goto af
	}
	al = 9357320
ag:
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	goto W
af:
	al = 9159636
	goto ag
X:
	h = 9357320
	goto d
l:
	ba = *(*int32)(unsafe.Add(a, uint32(at)+8))
	C = ba + 16
	goto k
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if ar != 0 {
		goto ah
	}
	as = 8676233
ai:
	au = as
	goto ab
Y:
	a7 = *(*int32)(unsafe.Add(a, _consts[96]))
	a8 = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(a7+a8<<2)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	B = ap
	aq = a9
	goto Z
ah:
	as = ar + 16
	goto ai
q:
	bd = *(*int32)(unsafe.Add(a, uint32(av)+16))
	c = bd
	goto a
n:
	aE = 9357320
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	j = aE
	goto b
r:
	if i != 0 {
		goto n
	}
	j = 9357320
	goto b
aj:
	if i != 0 {
		goto n
	}
	j = 9357320
	goto b
s:
	ax = *(*int32)(unsafe.Add(a, uint32(E)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+24)))
	if be&252 == 204 {
		goto ak
	}
	az = F
	aA = aw
al:
	aB = 1
	if uint32(aB) < uint32((aA-aB)&255) {
		goto aj
	}
	aC = az
	goto t
ak:
	bf = *(*int32)(unsafe.Add(a, _consts[96]))
	bg = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(bf+bg<<2)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	az = ay
	aA = bh
	goto al
u:
	if G != 0 {
		goto am
	}
	aD = 9357320
an:
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	goto v
am:
	aD = 9159636
	goto an
w:
	j = 9357320
	goto b
g:
	bo = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	L = bo + 16
	goto f
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if aJ != 0 {
		goto ao
	}
	aK = 8676233
ap:
	aM = aK
	goto A
x:
	bl = *(*int32)(unsafe.Add(a, _consts[96]))
	bm = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(bl+bm<<2)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	K = aH
	aI = bn
	goto y
ao:
	aK = aJ + 16
	goto ap
}
func Fn11622(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, f, p, q, h, g, r, d, i, e, s, t, j, u, c int32
	var v, w, k, x, y, l, n, z int32
	var A, B int64
	o = m.G0
	b = o - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if q&64 != 0 {
		goto f
	}
	h = 1
g:
	g = p + h
	if g == 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(f-16)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn11623(m, b+8, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == 1 {
		goto e
	}
	d = f
	i = g - 1
h:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if s&64 != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	j = t - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	if l1 != 0 {
		goto i
	}
	Fn9443(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if c == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if v&64 != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	k = w - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto b
	}
	if l1 != 0 {
		goto j
	}
	Fn9443(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	B = *(*int64)(unsafe.Add(a, uint32(d+4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	Fn11623(m, b, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = i - 1
	if l != 0 {
		d = d + 20
		i = l
		goto h
	}
e:
	n = f - 20
	if l1 != 0 {
		goto k
	}
	Fn9443(m, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return
f:
	h = 2
	goto g
a:
	return
i:
	Fn28045(m, e)
	a = m.M
	goto c
j:
	Fn28045(m, c)
	a = m.M
	goto b
k:
	Fn28045(m, n)
	a = m.M
	goto d
}
func Fn11654(m *base.Module, l0 int32) float64 {
	a := m.M
	var i, c, b, e, j, k, l, n, o, p, q, f, r, s, t, u int32
	var v, w, x, y, z, A, B int32
	var C, D, g, E, h, d float64
	i = m.G0
	c = i - 32
	m.G0 = c
	b = l0
c:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if e != 10 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	b = B + 8
	goto c
a:
	m.G0 = c + 32
	return d
e:
	d = float64(1)
	goto a
f:
	d = float64(0)
	goto a
d:
	switch e - 3 {
	case 0:
		goto e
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
	default:
	}
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+20))
	s = *(*int32)(unsafe.Add(a, uint32(r)+72))
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, f, c+16, 5)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == -1 {
		goto m
	}
n:
	E = *(*float64)(unsafe.Add(a, uint32(c)+16))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if A == 5 {
		goto o
	}
	h = float64(1)
p:
	d = h
	goto a
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != 0 {
		goto q
	}
	g = float64(0)
r:
	d = g
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	D = Fn11789(m, n+16, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = D
	goto a
h:
	C = *(*float64)(unsafe.Add(a, uint32(b)))
	d = C
	goto a
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	d = base.F64_convert_i32_s(l)
	goto a
l:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	d = base.F64_convert_i32_s(k)
	goto a
b:
	return float64(0)
q:
	g = float64(1)
	goto r
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	y = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	Fn11872(m, 2, 8565988, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto n
o:
	h = E
	goto p
}
func Fn11667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, v, w, i, j, h, k, c, l, x, y, n, z, A, B, C int32
	var o, d, e, p, q, r, f, s, D, E, t, F, G, H, I, g int32
	var u, J int32
	b = 0
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < b {
		goto i
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch i - 2 {
	case 0:
		d = l1
		e = b
		goto b
	case 1:
		o = l1
		goto d
	default:
		c = l1
		l = i
	case 8:
		goto j
	}
k:
	if l != 8 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	n = *(*int32)(unsafe.Add(a, uint32(y)+92))
	if n == 0 {
		goto e
	}
	z = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, 15, l0, c, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto f
	}
e:
	B = Fn11668(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = c
	e = B
b:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch p - 2 {
	case 0:
		g = b
		goto c
	case 1:
		goto g
	default:
		f = l2
		s = p
	case 8:
		goto l
	}
m:
	if s != 8 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	t = *(*int32)(unsafe.Add(a, uint32(E)+92))
	if t == 0 {
		goto h
	}
	F = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, 15, l0, d, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto f
	}
h:
	H = Fn11668(m, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = H
c:
	if e == g {
		goto n
	}
	u = 3
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
f:
	J = m.G0
	m.G0 = J + 32
	return 0
i:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = o
	e = 1
	goto b
j:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = j + 8
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	switch k - 2 {
	case 0:
		d = h
		e = b
		goto b
	case 1:
		o = h
		goto d
	default:
		c = h
		l = k
		goto k
	}
a:
	return 0
g:
	g = 1
	goto c
l:
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	switch r - 2 {
	case 0:
		g = b
		goto c
	case 1:
		goto g
	default:
	}
	f = q + 8
	s = r
	goto m
n:
	u = 2
	goto o
}
func Fn12071(m *base.Module, l0 int32) int32 {
	a := m.M
	var ad, b, ae, af, G, H, I, J, ag, ah, j, ai, K, h, q, L int32
	var r, N, s, O, t, P, u, Q, R, v, S, w, T, c, d, f int32
	var i, aj, x, k, l, y, U, z, V, W, A, n, o, B, X, Y int32
	var Z, C, p, D, aa, E, ab, ac, F, e, g, ak int32
	ad = m.G0
	b = ad - 512
	m.G0 = b
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	G = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(l0)+65)) = G
	H = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = H
	I = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(l0)+130)) = I
	J = int32(*(*uint16)(unsafe.Add(a, _consts[103])))
	*(*uint16)(unsafe.Add(a, uint32(l0)+134)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(l0)+195)) = I
	*(*uint16)(unsafe.Add(a, uint32(l0)+199)) = uint16(J)
	ag = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(l0)+263)) = ag
	ah = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+325)) = G
	j = m.Gophper.Host_name(m, b+256, int32(255))
	a = m.M
	if j < 0 {
		goto e
	}
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(b+256+j))) = uint8(ai)
	K = j + 1
	if K != 0 {
		goto f
	}
g:
	h = l0 + 65
	q = 64
	if (h^b)&3 != 0 {
		goto h
	}
	if b&3 == 0 {
		goto i
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(L)
	if L == 0 {
		goto j
	}
	r = l0 + 66
	N = 63
	s = b + 1
	if s&3 == 0 {
		goto k
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(O)
	if O == 0 {
		e = N
		g = r
		goto a
	}
	t = l0 + 67
	P = 62
	u = b + 2
	if u&3 == 0 {
		goto l
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(Q)
	if Q == 0 {
		e = P
		g = t
		goto a
	}
	R = 3
	v = l0 + 68
	S = 61
	w = b + R
	if w&R == 0 {
		goto m
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(T)
	if T == 0 {
		e = S
		g = v
		goto a
	}
	c = 60
	d = l0 + 69
	f = b + 4
	i = 1
b:
	if i == 0 {
		F = d
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aj == 0 {
		goto n
	}
	if uint32(c) < 4 {
		n = c
		o = d
		B = f
		goto d
	}
	x = c
	k = d
	l = f
o:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	U = -2139062144
	if (16843008-y|y)&U != U {
		X = x
		Y = k
		Z = l
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	z = 4
	V = k + z
	W = l + z
	A = x - z
	if 3 < uint32(A) {
		x = A
		k = V
		l = W
		goto o
	}
	n = A
	o = V
	B = W
d:
	if n == 0 {
		F = o
		goto c
	}
	X = n
	Y = o
	Z = B
p:
	C = X
	p = Y
	D = Z
q:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aa)
	if aa == 0 {
		goto r
	}
	E = 1
	ab = p + E
	ac = C - E
	if ac != 0 {
		C = ac
		p = ab
		D = D + E
		goto q
	}
	F = ab
c:
	e = 0
	g = F
a:
	if e != 0 {
		goto s
	}
t:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+129)) = uint8(ak)
u:
	m.G0 = b + 512
	return 0
e:
	*(*int32)(unsafe.Add(a, _consts[33])) = 0 - j
	goto u
f:
	base.MemoryCopy(m, b, b+256, K)
	goto g
h:
	n = q
	o = h
	B = b
	goto d
i:
	c = q
	d = h
	f = b
	i = 1
	goto b
j:
	e = q
	g = h
	goto a
k:
	c = N
	d = r
	f = s
	i = 1
	goto b
l:
	c = P
	d = t
	f = u
	i = 1
	goto b
m:
	c = S
	d = v
	f = w
	i = 1
	goto b
n:
	e = c
	g = d
	goto a
r:
	e = C
	g = p
	goto a
s:
	base.MemoryFill(m, g, int32(0), e)
	goto t
}
func Fn12438(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, y, b, h, i, z, e, j, k, l, n, o, p, q, r, A int32
	var B, C, g, D, f, s, E, t, u, v, w, F, x, G, H, I int32
	var J, K, L, N, O, P, c int32
	d = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if l0 == d {
		c = d
		goto b
	}
	if l2 != 0 {
		goto c
	}
	x = d
d:
	G = Fn12412(m, l0, x, l1, 2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[J].(func(*base.Module, int32))(m, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = G
b:
	m.G0 = b + 16
	return c
e:
	Fn12396(m, l0, 114, 8751897)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[O].(func(*base.Module, int32))(m, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = 0
	goto b
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h != 0 {
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	e = z
h:
	if l2 == 0 {
		goto i
	}
	j = Fn28022(m, l2)
	a = m.M
	k = 0
	if k < j {
		goto j
	}
	l = k
k:
	n = l
l:
	if n <= 2000 {
		goto m
	}
n:
	Fn12396(m, l0, 114, 8751897)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = 0
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i != 0 {
		e = i
		goto h
	}
	goto g
o:
	B = Fn12580(m, l2, e, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		goto p
	}
	if g == 0 {
		goto q
	}
	t = Fn28022(m, g)
	a = m.M
	u = 0
	if u < t {
		goto r
	}
	v = u
s:
	w = v
t:
	if 2000 < w {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = F
	goto d
i:
	n = 0
	goto l
j:
	l = j
	goto k
m:
	if e == 0 {
		goto u
	}
	o = Fn28022(m, e)
	a = m.M
	p = 0
	if p < o {
		goto v
	}
	q = p
w:
	r = q
x:
	if r < 2001 {
		goto o
	}
	goto n
u:
	r = 0
	goto x
v:
	q = o
	goto w
a:
	return 0
p:
	if B < 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	f = 0
	s = 1
	Fn12393(m, l0, s, 91, s, l2, f, f, f, 9314497, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = f
	goto b
y:
	Fn12391(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = 0
	goto b
q:
	w = 0
	goto t
r:
	v = t
	goto s
}
func Fn12461(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 8836
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 8837
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 8819
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8818
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = -554844497
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 8826
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8804
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 8824
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 8809
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 8808
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 8807
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8806
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 8805
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 8813
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 8812
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 8810
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 8825
	b = 8821
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 8820
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 8817
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8816
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 8815
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 8814
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 8811
	c = 8802
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 8801
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 8823
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 8822
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = b
	return
}
func Fn12602(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, F, f, b, e, q, r, s, c, t, g, u, h, G, v, w int32
	var n, x, H, I, J, i, y, j, z, k, K, A, B, o, C, L int32
	var N, O, P, Q, D, R, S, d, T, U, V, W, X, p, E int32
	l = 0
	if l1 == l {
		goto c
	}
	if l0 != 0 {
		goto h
	}
	f = l
i:
	b = l1
	e = l
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q == 0 {
		goto j
	}
	s = q
k:
	b = s
	e = e + 1
	goto d
c:
	return
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	f = F
	goto i
l:
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto m
	}
	if c != 0 {
		goto n
	}
o:
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if D == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[R].(func(*base.Module, int32))(m, D)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	if e != 0 {
		goto p
	}
q:
	T = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[T].(func(*base.Module, int32))(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if r == 0 {
		goto l
	}
	s = r
	goto k
m:
	if c == 0 {
		goto e
	}
	t = -1
	if c == 0 {
		n = t
		goto f
	}
	g = f
r:
	if g == 0 {
		n = t
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if u != 0 {
		goto s
	}
t:
	w = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if w != 0 {
		g = w
		goto r
	}
	n = 0
f:
	x = n
u:
	if x != 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[I].(func(*base.Module, int32))(m, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i == 0 {
		goto b
	}
	y = -1
	if i == 0 {
		o = y
		goto g
	}
	j = f
v:
	if j == 0 {
		o = y
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if z != 0 {
		goto w
	}
x:
	B = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if B != 0 {
		j = B
		goto v
	}
	o = 0
g:
	C = o
y:
	if C != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[N].(func(*base.Module, int32))(m, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
s:
	h = u
z:
	if uint32(c) < uint32(h+20) {
		goto A
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if !(uint32(G) < uint32(c)) {
		x = 1
		goto u
	}
A:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if v != 0 {
		h = v
		goto z
	}
	goto t
a:
	return
w:
	k = z
B:
	if uint32(i) < uint32(k+20) {
		goto C
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if !(uint32(K) < uint32(i)) {
		C = 1
		goto y
	}
C:
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if A != 0 {
		k = A
		goto B
	}
	goto x
n:
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[P].(func(*base.Module, int32))(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto o
D:
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if V == b {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
F:
	W = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[W].(func(*base.Module, int32))(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if p != 0 {
		goto G
	}
	E = d
H:
	b = E
	e = e - base.B2i32(p == 0)
	goto d
p:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d != 0 {
		goto D
	}
	goto q
E:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto F
G:
	E = p
	goto H
}
func Fn12662(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, i, d, j, k, l, e, n, o, p, q, r, s, t, f int32
	var g int32
	var c int64
	_ = s
	h = *(*int32)(unsafe.Add(a, _consts[106]))
	b = m.T0[h].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	g = 0
c:
	return g
a:
	return 0
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	d = Fn12199(m, 4000)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	if l0 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
f:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = b
	goto c
d:
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[k].(func(*base.Module, int32))(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
e:
	e = Fn12199(m, 4000)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		goto g
	}
	s = Fn12250(m, b, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn12202(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[q].(func(*base.Module, int32))(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
}
func Fn12709(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, p, l, f, g, h, q, i, r, j, z, k, A, s, t int32
	var e, n, u, B, C, v, w, x, y, D, o, E, F, G, b int32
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
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if p == 0 {
		goto c
	}
	l = c
	f = c
	g = p
d:
	h = f + base.B2i32(g&255 == 37)
	q = 1
	i = l + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l+d+q))))
	if r != 0 {
		l = i
		f = h
		g = r
		goto d
	}
	if h == 0 {
		b = d
		goto a
	}
	j = 0
	if h < j {
		b = j
		goto a
	}
	if uint32(h^2147483647) < uint32(i) {
		b = j
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[106]))
	k = m.T0[z].(func(*base.Module, int32) int32)(m, f+base.B2i32(g&255 == 37)+i+1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if k != 0 {
		goto e
	}
	o = j
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[F].(func(*base.Module, int32))(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	b = o
a:
	return b
c:
	return d
b:
	return 0
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if t != 0 {
		goto g
	}
h:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(k+(f+base.B2i32(g&255 == 37))+i))) = uint8(D)
	o = k
	goto f
g:
	e = k
	n = s
	u = t
i:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(u)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if B == 37 {
		goto j
	}
	v = e
k:
	w = 1
	x = n + w
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if y != 0 {
		e = v + w
		n = x
		u = y
		goto i
	}
	goto h
j:
	C = 37
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(C)
	v = e + 1
	goto k
}
func Fn12770(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var l, f, g, i, j, d, n, o, k, a, b, p, q, e, r, s int32
	var h, t int32
	l = m.G0
	f = l - 48
	m.G0 = f
	if l0 != 0 {
		goto i
	}
	if l1 == 2 {
		goto b
	}
	if l1 != 32 {
		goto e
	}
	*(*int32)(unsafe.Add(c, uint32(f)+16)) = l2
	d = 0
	n = Fn12280(m, d, d, d, d, d, 7, l1, 2, d, l2, d, d, d, 8573663, f+16)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if n < 0 {
		goto b
	}
d:
	m.G0 = f + 48
	return
b:
	h = 0
	Fn12269(m, h, h, h, 7, h)
	c = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	goto d
f:
	*(*int32)(unsafe.Add(c, uint32(l0)+28)) = 2
	goto b
j:
	*(*int32)(unsafe.Add(c, uint32(f)+32)) = l2
	e = 0
	r = Fn12280(m, e, e, e, e, e, 7, l1, 2, e, l2, e, e, e, 8573663, f+32)
	c = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if 0 <= r {
		goto d
	}
	goto f
e:
	switch l1 - 1 {
	case 0:
		goto k
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		k = 8783152
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 17:
		goto s
	case 18:
		goto t
	case 19:
		goto u
	case 20:
		goto v
	case 22:
		goto w
	case 23:
		goto x
	case 24:
		goto y
	case 31:
		goto z
	case 32:
		goto A
	case 33:
		goto B
	case 35, 36:
		goto C
	case 37:
		goto D
	case 38:
		goto E
	case 42:
		goto F
	case 43:
		goto G
	case 45:
		goto H
	case 47:
		goto I
	case 48:
		goto J
	case 49:
		goto K
	case 50:
		goto L
	case 51:
		goto M
	case 53:
		goto N
	case 54:
		goto O
	case 55:
		goto P
	case 56:
		goto Q
	case 58:
		goto R
	case 59:
		goto S
	case 60:
		goto T
	case 61:
		goto U
	case 63:
		goto V
	case 66:
		goto W
	case 68:
		goto X
	case 69:
		goto Y
	case 70:
		goto Z
	case 72:
		goto aa
	case 73:
		goto ab
	case 74:
		goto ac
	case 77:
		goto ad
	case 78:
		goto ae
	case 79:
		goto af
	case 80:
		goto ag
	case 81:
		goto ah
	case 82:
		goto ai
	case 83:
		goto aj
	case 84:
		goto ak
	case 85:
		goto al
	case 87:
		goto am
	case 88:
		goto an
	case 91:
		goto ao
	case 94:
		goto ap
	case 95:
		goto aq
	case 109:
		goto ar
	case 113:
		goto as
	case 114:
		goto g
	case 115:
		goto at
	case 116:
		goto au
	case 117:
		goto av
	default:
	}
	switch l1 - 1500 {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2:
		goto ay
	case 3:
		goto az
	case 4:
		goto aA
	case 5:
		goto aB
	case 6:
		goto aC
	case 7:
		goto aD
	case 8:
		goto aE
	case 9:
		goto aF
	case 10:
		goto aG
	case 11:
		goto aH
	case 12:
		goto aI
	case 13:
		goto aJ
	case 14:
		goto aK
	case 15:
		goto g
	case 16:
		goto aL
	case 17:
		goto aM
	case 18:
		goto aN
	case 19:
		goto aO
	case 20:
		goto aP
	case 21:
		goto aQ
	case 22:
		goto aR
	case 23:
		goto aS
	case 24:
		goto aT
	case 25:
		goto aU
	case 26:
		goto aV
	case 27:
		goto aW
	case 28:
		goto aX
	case 29:
		goto aY
	case 30:
		goto aZ
	case 31:
		goto a0
	case 32:
		goto a1
	case 33:
		goto a2
	case 34:
		goto a3
	case 35:
		goto a4
	case 36:
		goto a5
	case 37:
		goto a6
	case 38:
		goto a7
	case 39:
		goto a8
	case 40:
		goto a9
	case 41:
		goto ba
	case 42:
		goto bb
	case 43:
		goto bc
	case 44:
		goto bd
	case 45:
		goto be
	case 46:
		goto bf
	case 47:
		goto bg
	case 48:
		goto bh
	case 49:
		goto bi
	case 50:
		goto bj
	case 51:
		goto bk
	case 52:
		goto bl
	case 53:
		goto bm
	case 54:
		goto bn
	case 55:
		goto bo
	case 56:
		goto bp
	case 57:
		goto bq
	default:
	}
l:
	k = 8849150
o:
	a = k
a:
	b = 0
	*(*int32)(unsafe.Add(c, uint32(f))) = b
	p = Fn12280(m, b, b, b, b, b, 7, l1, 2, b, b, b, b, b, a, f)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if 0 <= p {
		goto d
	}
	if l0 == 0 {
		goto b
	}
	goto f
br:
	*(*int32)(unsafe.Add(c, uint32(l0)+28)) = l1
	if l1 == 32 {
		goto j
	}
	goto e
i:
	g = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	if g != 0 {
		goto bs
	}
bt:
	if l1 != 2 {
		goto br
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+28)) = 2
	goto b
bs:
	i = 1
	if uint32(g-i) < 2 {
		j = i
		goto h
	}
	if uint32(g-115) < 2 {
		j = i
		goto h
	}
	j = base.B2i32(uint32(g-1500) < 100)
h:
	if j != 0 {
		goto d
	}
	goto bt
c:
	return
bq:
	a = 8705372
	goto a
bp:
	a = 8403390
	goto a
bo:
	a = 8797792
	goto a
bn:
	a = 8797866
	goto a
bm:
	a = 8720747
	goto a
bl:
	a = 8914424
	goto a
bk:
	a = 8908609
	goto a
bj:
	a = 8484656
	goto a
bi:
	a = 8591578
	goto a
bh:
	a = 8711045
	goto a
bg:
	a = 8436836
	goto a
bf:
	a = 8591656
	goto a
be:
	a = 8591383
	goto a
bd:
	a = 8589915
	goto a
bc:
	a = 8392765
	goto a
bb:
	a = 8722360
	goto a
ba:
	a = 8438022
	goto a
a9:
	a = 8511833
	goto a
a8:
	a = 8723254
	goto a
a7:
	a = 8698931
	goto a
a6:
	a = 8844622
	goto a
a5:
	a = 8817127
	goto a
a4:
	a = 8899119
	goto a
a3:
	a = 8510796
	goto a
a2:
	a = 8660561
	goto a
a1:
	a = 8903238
	goto a
a0:
	a = 8391061
	goto a
aZ:
	a = 8396221
	goto a
aY:
	a = 8905222
	goto a
aX:
	a = 8873814
	goto a
aW:
	a = 8875556
	goto a
aV:
	a = 8839939
	goto a
aU:
	a = 8589450
	goto a
aT:
	a = 8395835
	goto a
aS:
	a = 8873838
	goto a
aR:
	a = 8698858
	goto a
aQ:
	a = 8751694
	goto a
aP:
	a = 8736943
	goto a
aO:
	a = 8533830
	goto a
aN:
	a = 8547924
	goto a
aM:
	a = 8396347
	goto a
aL:
	a = 8589069
	goto a
aK:
	a = 8712721
	goto a
aJ:
	a = 8510709
	goto a
aI:
	a = 8845017
	goto a
aH:
	a = 8510917
	goto a
aG:
	a = 8501176
	goto a
aF:
	a = 8590756
	goto a
aE:
	a = 8935961
	goto a
aD:
	a = 8543838
	goto a
aC:
	a = 8929153
	goto a
aB:
	a = 8394606
	goto a
aA:
	a = 8849449
	goto a
az:
	a = 8583321
	goto a
ay:
	a = 8839376
	goto a
ax:
	a = 8931064
	goto a
aw:
	a = 8592838
	goto a
r:
	a = 8602389
	goto a
z:
	a = 8763428
	goto a
au:
	a = 8392796
	goto a
at:
	a = 8552143
	goto a
g:
	a = 8464349
	goto a
as:
	a = 8936248
	goto a
ag:
	a = 8763089
	goto a
ar:
	a = 8751793
	goto a
aq:
	a = 8670256
	goto a
al:
	a = 8721832
	goto a
ak:
	a = 8937337
	goto a
n:
	a = 8464831
	goto a
m:
	a = 8391081
	goto a
ad:
	a = 9266922
	goto a
ae:
	a = 8827326
	goto a
A:
	a = 9287843
	goto a
B:
	a = 9272893
	goto a
ac:
	a = 9270200
	goto a
ab:
	a = 8881637
	goto a
T:
	a = 8908880
	goto a
w:
	a = 9270217
	goto a
ah:
	a = 8818044
	goto a
Q:
	a = 8908325
	goto a
P:
	a = 8918549
	goto a
R:
	a = 8916617
	goto a
ap:
	a = 8907959
	goto a
S:
	a = 8481290
	goto a
av:
	a = 8481430
	goto a
ai:
	a = 8908250
	goto a
aa:
	a = 9270187
	goto a
v:
	a = 8481369
	goto a
O:
	a = 8908404
	goto a
N:
	a = 8908442
	goto a
X:
	a = 8908287
	goto a
M:
	a = 8908364
	goto a
L:
	a = 8661045
	goto a
W:
	a = 8661005
	goto a
K:
	a = 8660963
	goto a
ao:
	a = 8896529
	goto a
aj:
	a = 8918363
	goto a
J:
	a = 8661506
	goto a
I:
	a = 8807457
	goto a
V:
	a = 8827872
	goto a
H:
	a = 8826295
	goto a
af:
	a = 9236958
	goto a
Z:
	a = 8753954
	goto a
Y:
	a = 8754105
	goto a
U:
	a = 8460419
	goto a
G:
	a = 8908507
	goto a
F:
	a = 8908477
	goto a
D:
	a = 8539076
	goto a
E:
	a = 8908583
	goto a
am:
	a = 8481327
	goto a
C:
	a = 8908554
	goto a
an:
	a = 8626875
	goto a
y:
	a = 9270242
	goto a
x:
	a = 8826919
	goto a
u:
	a = 8746451
	goto a
t:
	a = 8746413
	goto a
s:
	a = 8464776
	goto a
k:
	a = 8591181
	goto a
q:
	a = 8784159
	goto a
p:
	a = 8783187
	goto a
}
func Fn12787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, b, v, o, g, j, d, w, k, x, p, y, z, q, r, h int32
	var A, s, B, t, i, e, f, l, C, D, E, n, F, G, H, c int32
	var I, J int32
	u = m.G0
	b = u - 112
	m.G0 = b
	Fn12462(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if l0 == 0 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	base.MemoryFill(m, b+16, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	if l4 != 0 {
		goto g
	}
	o = 9165880
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if l3 != 0 {
		goto i
	}
	g = 32
j:
	j = *(*int32)(unsafe.Add(a, _consts[107]))
	if j == 0 {
		goto d
	}
	d = Fn28022(m, j)
	a = m.M
	if uint32(d-61) < 4294967236 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	w = base.I32_div_u_s(int32(60), d&255)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	k = 0
k:
	if d != 0 {
		goto l
	}
m:
	p = k + 1
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p < y {
		k = p
		goto k
	}
d:
	if g&1 != 0 {
		goto n
	}
o:
	z = *(*int32)(unsafe.Add(a, _consts[108]))
	if z != 0 {
		goto p
	}
	q = g
q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if l1 == 0 {
		goto r
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if r != 0 {
		goto s
	}
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	t = B
u:
	i = t
v:
	if i == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+56))
	f = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if e|f == 0 {
		c = -1
		goto a
	}
	if f != 0 {
		goto w
	}
x:
	if e != 0 {
		goto y
	}
f:
	c = 0
a:
	if c <= 0 {
		goto e
	}
	Fn12775(m, b+12, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
c:
	m.G0 = b + 112
	return
b:
	return
g:
	o = l4
	goto h
i:
	g = 33
	goto j
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	base.MemoryCopy(m, b+36+x*k, j, d)
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	goto o
p:
	q = g | 4
	goto q
e:
	Fn12776(m, b+12, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto c
r:
	i = 0
	goto v
s:
	h = r
z:
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if A == 14 {
		t = h
		goto u
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if s != 0 {
		h = s
		goto z
	}
	goto t
w:
	l = 1
	C = Fn12692(m, f, 9075789)
	a = m.M
	if C != 0 {
		c = l
		goto a
	}
	D = Fn12692(m, f, 9075754)
	a = m.M
	if D != 0 {
		c = l
		goto a
	}
	E = Fn12692(m, f, 9075860)
	a = m.M
	if E != 0 {
		c = l
		goto a
	}
	goto x
y:
	n = 1
	F = Fn12692(m, e, 8877072)
	a = m.M
	if F != 0 {
		c = n
		goto a
	}
	G = Fn12692(m, e, 8877020)
	a = m.M
	if G != 0 {
		c = n
		goto a
	}
	H = Fn12692(m, e, 8877181)
	a = m.M
	if H != 0 {
		c = n
		goto a
	}
	goto f
	goto f
}
func Fn12834(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, n, o, e, f, r, g, s, t, u, b, j, v, w, h, p int32
	var x, y, z, q, A, k, l, B, C, i, D, E, F, G, H, I int32
	var c int32
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if n == 0 {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if o != 0 {
		goto f
	}
	e = n
g:
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 18 < uint32(f) {
		c = d
		goto a
	}
	if int32(1)<<(uint(f)%32)&408 == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+40))
	c = I
a:
	return c
f:
	e = o
	goto g
h:
	if f != 2 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if s != 3 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if t != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+40))
	return u
i:
	if f != 18 {
		c = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	return r
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if b == 0 {
		goto j
	}
	if b == 0 {
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if w&7 != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h == 0 {
		goto d
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + (x - h)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(p)
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	q = z
k:
	Fn12487(m, q, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	l = 0
	if k == l {
		i = l
		goto e
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+20)))
	if B&3 != 0 {
		i = l
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	i = C
e:
	if i != 0 {
		c = i
		goto a
	}
	Fn12799(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn12202(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = Fn12199(m, 50)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = G
	return 0
j:
	j = Fn12199(m, 50)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = j
	if j != 0 {
		q = j
		goto k
	}
	c = d
	goto a
b:
	return 0
}
func Fn12893(m *base.Module, l0 int32) {
	a := m.M
	var t, u, e, v, f, w, g, c, h, x, i, b, j, k, y, z int32
	var l, A, n, B, C, D, o, E, p, d, q, F, G, H, r, I int32
	var J, s, K, L, N, O, P int32
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto b
	}
	if l0 != 0 {
		goto c
	}
d:
	P = m.G0
	m.G0 = P + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != 0 {
		goto e
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != 0 {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g != 0 {
		goto i
	}
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto k
	}
l:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if o != 0 {
		goto m
	}
n:
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[N].(func(*base.Module, int32))(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
e:
	Fn12894(m, e)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto f
	}
a:
	return
g:
	Fn12484(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto h
i:
	c = g
o:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn12895(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if h != 0 {
		c = h
		goto o
	}
	goto j
k:
	b = i
p:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k != 0 {
		goto q
	}
r:
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l != 0 {
		goto s
	}
t:
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if n != 0 {
		goto u
	}
v:
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[C].(func(*base.Module, int32))(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if j != 0 {
		b = j
		goto p
	}
	goto l
q:
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[y].(func(*base.Module, int32))(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto r
s:
	Fn12484(m, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto t
u:
	Fn12893(m, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto v
m:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if 0 < E {
		goto w
	}
	s = o
x:
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[K].(func(*base.Module, int32))(m, s)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto n
w:
	p = 0
	d = p
	q = p
y:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	G = *(*int32)(unsafe.Add(a, uint32(F+d)))
	Fn12896(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = q + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if r < I {
		d = d + 4
		q = r
		goto y
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	s = J
	goto x
}
func Fn13236(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var j, k, l, n, o, p, g, q, h float64
	var r, b, e, f, s, t, u, v, i, w, x, y, c, d, z, A int32
	var B, C, D, E, F int32
	if l1 == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch r {
	case 0:
		goto e
	case 1, 9:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	default:
		h = float64(0)
	case 8:
		goto j
	}
k:
	return h
d:
	j = *(*float64)(unsafe.Add(a, _consts[109]))
	return j
j:
	q = *(*float64)(unsafe.Add(a, _consts[109]))
	h = q
	goto k
g:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if F != 0 {
		goto l
	}
	g = float64(0)
m:
	return g
h:
	p = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	return p
i:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	o = Fn13237(m, E)
	a = m.M
	return o
f:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto n
	}
b:
	s = Fn12689(m, 9357320)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s
o:
	if c == 0 {
		goto p
	}
	n = Fn13237(m, c)
	a = m.M
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[C].(func(*base.Module, int32))(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return n
e:
	k = *(*float64)(unsafe.Add(a, _consts[109]))
	return k
n:
	if 2 <= e {
		goto q
	}
	i = f
r:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = Fn12523(m, w)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		c = x
		goto o
	}
a:
	return float64(0)
q:
	Fn13225(m, f, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = v
	goto r
p:
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+132))
	A = *(*int32)(unsafe.Add(a, uint32(d)+128))
	Fn12269(m, z, 0, A, 12, d+136)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	l = *(*float64)(unsafe.Add(a, _consts[109]))
	return l
l:
	g = float64(1)
	goto m
}
func Fn13245(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, s, b, t, i, j, g, e, k, u, c, v, l, w, n, x int32
	var y, o, z, A, B, C, D, d, p, E, q, F, G, H, I, r int32
	var f int64
	h = 0
	s = *(*int32)(unsafe.Add(a, _consts[106]))
	b = m.T0[s].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	r = b
e:
	return r
a:
	return 0
d:
	if l0 == 0 {
		r = h
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != 0 {
		goto f
	}
g:
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[H].(func(*base.Module, int32))(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return 0
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < j {
		goto h
	}
	q = i
i:
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[F].(func(*base.Module, int32))(m, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
h:
	g = 0
	e = j
	k = h
j:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(u+g)))
	if c == 0 {
		d = e
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v != 18 {
		d = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == 0 {
		d = e
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if w == 18 {
		d = e
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n != 0 {
		goto k
	}
l:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o != 0 {
		goto m
	}
c:
	B = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[B].(func(*base.Module, int32))(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = D
b:
	p = k + 1
	if p < d {
		g = g + 4
		e = d
		k = p
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = E
	goto i
k:
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[x].(func(*base.Module, int32))(m, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto l
m:
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[z].(func(*base.Module, int32))(m, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13392(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, k, l, n, o, b, p, q, r, s, t, u, v, g, w, x int32
	var d, y, z, A, h, B, i, e, C int32
	var j, D, f int64
	c = 0
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < c {
		goto e
	}
	if l0 == 0 {
		e = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		e = c
		goto a
	}
	Fn13758(m, l0+2708)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	if b != 0 {
		goto f
	}
g:
	y = Fn13433(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 0 {
		e = c
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(A)))
	if h == 131071 {
		goto h
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2009)))
	if B&128 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = h
c:
	e = 1
a:
	C = m.G0
	m.G0 = C + 32
	return e
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+280))
	q = *(*int32)(unsafe.Add(a, uint32(b)+284))
	r = *(*int32)(unsafe.Add(a, uint32(b)+276))
	s = *(*int32)(unsafe.Add(a, uint32(b)+272))
	t = *(*int32)(unsafe.Add(a, uint32(b)+376))
	Fn13391(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	g = 0
	base.MemoryFill(m, v, g, int32(384))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	*(*int32)(unsafe.Add(a, uint32(w)+376)) = t
	j = 0
	if l0 == g {
		f = j
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x != 0 {
		f = j
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(l0)+2008))
	f = D
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	if f&4096 != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(d)+276)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = s
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = q
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 65277
	goto c
i:
	i = 256
	*(*int32)(unsafe.Add(a, uint32(l0)+2036)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	goto c
}
func Fn13465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var k, l, c, n, o, p, d, b, e, q, f, g, h, r, i, j int32
	var s, t, u, v, w, x int32
	if l1 != 0 {
		goto e
	}
	c = 0
	if l0 == c {
		d = c
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		d = c
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	p = *(*int32)(unsafe.Add(a, uint32(o)+80))
	d = p
c:
	b = d
f:
	e = 0
	q = base.B2i32(e < b)
	if q == e {
		goto g
	}
	if e < b {
		goto h
	}
	f = 0
i:
	if 5 <= f {
		goto j
	}
	g = f
k:
	h = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[110])))
	switch l2 - 9 {
	case 0:
		goto l
	case 1:
		goto m
	case 2, 3, 4, 5:
		goto d
	case 6:
		goto n
	default:
	}
	if 3 <= uint32(l2-65537) {
		goto d
	}
	if l3 < h {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+20)))
	if r&4 != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	if i&1 != 0 {
		goto a
	}
	if i&2 != 0 {
		goto o
	}
	j = 0
p:
	if j != 0 {
		goto a
	}
	if uint32(b) < 3 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	if s == 772 {
		goto b
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+16)))
	if t&390 != 0 {
		goto b
	}
a:
	return 0
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	l = *(*int32)(unsafe.Add(a, uint32(k)+80))
	b = l
	goto f
g:
	return base.B2i32(l2 != 262151) | base.B2i32(79 < l3)
h:
	f = b
	goto i
j:
	g = 5
	goto k
b:
	return 1
d:
	if h <= l3 {
		goto b
	}
	goto a
m:
	if uint32(b) <= 2 {
		goto b
	}
	goto a
n:
	if b == 1 {
		goto b
	}
	goto a
l:
	if l0 == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v)+116))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+40)))
	if x&8 == 0 {
		goto q
	}
	if l4 == 256 {
		goto a
	}
	if 65277 < l4 {
		goto a
	}
	goto b
o:
	j = base.B2i32(4 <= uint32(b))
	goto p
q:
	if 771 <= l4 {
		goto b
	}
	goto a
	goto a
}
func Fn13664(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, o, p, q, r, s, k, t, u, b, v, c, d, f, g, l int32
	var w, h, j, n, x, y, i int32
	e = 0
	if l1 == e {
		i = e
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+584))
	if o == 0 {
		i = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if base.B2i32(q == 1) == 0 {
		i = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+584))
	if r == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = Fn15805(m, s, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if k == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b = Fn15804(m, u, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+796))
	if c == 0 {
		h = b
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if d == 0 {
		h = b
		goto c
	}
	f = l0 + 32
	g = l0 + 36
	if g == c {
		goto h
	}
	if d == f {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+792)) = d
	w = *(*int32)(unsafe.Add(a, uint32(b)+792))
	*(*int32)(unsafe.Add(a, uint32(w)+796)) = c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+796)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+788)) = 0
	h = b
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+664)) = 1
	j = h
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n != 0 {
		goto k
	}
e:
	Fn13655(m, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = base.B2i32(j != 0)
b:
	return i
f:
	j = e
	goto j
a:
	return 0
g:
	h = 0
	goto c
h:
	if d != f {
		*(*int32)(unsafe.Add(a, uint32(d)+796)) = g
		*(*int32)(unsafe.Add(a, uint32(g))) = d
		goto d
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+792)) = f
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	goto d
k:
	m.T0[n].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn13891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, o, f, k, p, q, r, s, t, u, l, v, w, g, i, d int32
	var e, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var b, c, N, O, n, P, h int32
	j = 0
	o = m.G0
	f = o - 16
	m.G0 = f
	k = *(*int32)(unsafe.Add(a, uint32(l0)+2092))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	p = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if p == j {
		g = k
		goto c
	}
	q = Fn13520(m, l0, f+4, f+10)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 1 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+2396))
	switch s {
	case 0:
		goto g
	case 1:
		goto h
	default:
		g = k
	}
c:
	if g != 0 {
		i = g
		goto e
	}
	h = 2
d:
	m.G0 = f + 16
	return h
b:
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8976935, c, 8824845)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = 0
	Fn13998(m, l0, 80, 786691, n, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = b
	goto d
e:
	d = 0
	e = 121
	x = Fn15949(m, l1, 0, 2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		b = d
		c = e
		goto b
	}
	z = Fn15938(m, l1, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		b = d
		c = e
		goto b
	}
	B = Fn15938(m, l1, 2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		b = d
		c = e
		goto b
	}
	D = Fn15949(m, l1, 0, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		b = d
		c = e
		goto b
	}
	F = Fn28022(m, i)
	a = m.M
	G = Fn15952(m, l1, i, F, 2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		b = d
		c = e
		goto b
	}
	I = Fn15939(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		b = d
		c = e
		goto b
	}
	K = Fn15939(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		b = d
		c = e
		goto b
	}
	h = 1
	goto d
a:
	return 0
f:
	b = 2
	c = 93
	goto b
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+2292))
	if l != 0 {
		i = l
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = w
	goto c
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+2092))
	g = u
	goto c
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+2288))
	if t != 1 {
		goto i
	}
	h = 2
	goto d
}
func Fn14068(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, p, q, r, s, g, t, u, v, k, c, e, w, x, y int32
	var b, h, z, A, B, C, D, l, E, n, F, G, H, I, i, J int32
	var K, L, j, N, f int32
	o = m.G0
	d = o - 16
	m.G0 = d
	p = Fn15938(m, l2, 2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto f
	}
	if l1 == 0 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2009)))
	if u&2 != 0 {
		goto c
	}
	if l1 == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = v
h:
	if k <= 0 {
		goto c
	}
	c = 0
i:
	e = 0
	if l1 == e {
		b = e
		goto d
	}
	if c < 0 {
		b = e
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w <= c {
		b = e
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x+c<<2)))
	b = y
d:
	if b == 0 {
		goto b
	}
	h = Fn17053(m, b, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if h < 0 {
		goto b
	}
	A = Fn15936(m, l2, h, d+12, 2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	C = Fn17053(m, b, d+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != h {
		goto b
	}
	l = c + 1
	if l1 == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = E
k:
	if l < n {
		c = l
		goto i
	}
c:
	F = Fn15939(m, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		f = 1
		goto e
	}
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8988631, 2783, 8546903)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = 0
	Fn13998(m, l0, 80, 786691, i, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = i
e:
	m.G0 = d + 16
	return f
a:
	return 0
f:
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8988631, 2759, 8546903)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	Fn13998(m, l0, 80, 786691, g, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = g
	goto e
b:
	Fn15026(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15027(m, 8988631, 2776, 8546903)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = 0
	Fn13998(m, l0, 80, 786691, j, j)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = j
	goto e
g:
	k = -1
	goto h
j:
	n = -1
	goto k
}
func Fn14164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, c, h, p, q, b, r, s, t, i, u, j, v, k, l, e int32
	var w, x, y, z, n, A, f, B, C, D, g, E, F, G, d int32
	o = m.G0
	c = o - 16
	m.G0 = c
	h = Fn14163(m, 0, l0, l1, l2, l3, l4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if h != 0 {
		d = h
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	b = Fn14179(m, 0, c+12, l2, 23330600)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	if b == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	i = t
e:
	if i == 6 {
		goto f
	}
	if b == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	j = u
h:
	if j == 4 {
		goto i
	}
	if b == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	k = v
k:
	if k != 3 {
		goto l
	}
	l = 0
	e = Fn14168(m, c+12, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn16527(m, b, 9418)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e == 0 {
		goto m
	}
	f = Fn15482(m, e, l3, l4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14170(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f == 0 {
		d = l
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	if l0 != 0 {
		goto n
	}
o:
	d = f
b:
	m.G0 = c + 16
	return d
a:
	return 0
c:
	Fn16527(m, b, 9418)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn14162(m, g, l0, l1, l2, l3, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = F
	goto b
d:
	i = -1
	goto e
f:
	g = 116
	goto c
g:
	j = -1
	goto h
i:
	g = 408
	goto c
j:
	k = -1
	goto k
l:
	g = 6
	goto c
m:
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8979433, 210, 8412766)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 13, 167, n, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = l
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	goto o
}
func Fn14348(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, g, h, p, i, q, r, e, s, f, t, u, v, j, w int32
	var x, y, z, A, k, B, C, l, D, c, E, F, G, H, n, I int32
	var J, d int32
	_, _ = F, I
	o = m.G0
	b = o - 16
	m.G0 = b
	g = 98
	h = Fn28014(m, l1, g)
	a = m.M
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if p == g {
		goto c
	}
	i = 0
d:
	if l0 == 0 {
		goto e
	}
	f = Fn15918(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	c = Fn14296(m, 23331332)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = H & -1
	if i != 0 {
		goto h
	}
	n = 17
i:
	I = Fn14304(m, c, 106, n, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = c
b:
	m.G0 = b + 16
	return d
c:
	i = h
	goto d
e:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8986674, 67, 8831260)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 15, 786690, e, e)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		d = e
		goto b
	}
a:
	return 0
f:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8986674, 73, 8831260)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	j = 0
	w = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn15028(m, 2, w, 9235588, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y&-17 == 44 {
		goto j
	}
	Fn15027(m, 8986674, 83, 8831260)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 32, 524290, l, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = j
	goto b
j:
	Fn15027(m, 8986674, 81, 8831260)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 32, 128, k, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = j
	goto b
g:
	F = Fn27952(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = 0
	goto b
h:
	n = 1
	goto i
}
func Fn14572(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, B, p, i, q, j, r, s, t, g, e, C, u, v, k int32
	var w, l, x, y, z, f, b, D, c, E, n, o, F, G, H, A int32
	h = 0
	if l0 == h {
		g = h
		goto b
	}
	d = Fn15919(m, l0, 8986562, 893)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if p == 0 {
		g = d
		goto b
	}
	i = d
	q = p
f:
	j = base.I32_extend8_s(q)
	if uint32(j-65) < 26 {
		goto g
	}
	r = j
h:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(r)
	s = i + 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if t != 0 {
		i = s
		q = t
		goto f
	}
	g = d
b:
	if l1 == 0 {
		f = h
		goto c
	}
	e = Fn15919(m, l1, 8986562, 899)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e == 0 {
		goto i
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if v == 0 {
		f = e
		goto c
	}
	k = e
	w = v
j:
	l = base.I32_extend8_s(w)
	if uint32(l-65) < 26 {
		goto k
	}
	x = l
l:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(x)
	y = k + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if z != 0 {
		k = y
		w = z
		goto j
	}
	f = e
c:
	b = Fn15905(m, 12, 8986562, 904)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if b == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = Fn16514(m, 9566)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if c != 0 {
		goto n
	}
o:
	if c != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c != 0 {
		A = b
		goto r
	}
	n = b
	o = f
d:
	Fn15908(m, g, 8986562, 914)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15908(m, o, 8986562, 915)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15908(m, n, 8986562, 916)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	A = 0
r:
	return A
a:
	return 0
g:
	r = j ^ 32
	goto h
i:
	u = 0
	n = u
	o = u
	goto d
k:
	x = l ^ 32
	goto l
m:
	n = 0
	o = f
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 9567
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 9564
	goto q
}
func Fn14634(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, v, k, w, x, l, y, z, n, A, B, C, o, f, p, D int32
	var g, h, E, e, j, i, F, G, H, b, I, q, r, J, K, L int32
	var N, O, P, s, t, u, c int32
	d = 0
	if l1 == d {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = Fn16144(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	switch k - 22 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	if k == 1059 {
		goto i
	}
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8988330, 590, 8552581)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 46, 152, n, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
b:
	return c
c:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if p == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	g = D
k:
	h = Fn16512(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if h != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if h == 0 {
		c = d
		goto b
	}
	if g <= 0 {
		c = 1
		goto b
	}
	e = 0
n:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	i = 0
	if j == i {
		b = i
		goto d
	}
	if e < 0 {
		b = i
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if F <= e {
		b = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G+e<<2)))
	b = H
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+68))
	*(*int32)(unsafe.Add(a, uint32(q)+68)) = r + 1
	if 0 < r {
		goto o
	}
f:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn16527(m, O, 221)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	return s
i:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if o == 0 {
		c = d
		goto b
	}
	f = o + 4
	goto c
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = B + 16
	goto c
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if l == 0 {
		c = d
		goto b
	}
	f = l + 4
	goto c
a:
	return 0
j:
	g = -1
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 9573
	goto m
p:
	c = t
	goto b
e:
	t = 1
	u = e + t
	if g != u {
		e = u
		goto n
	}
	goto p
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = Fn16524(m, J, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto e
	}
	goto f
	goto f
}
func Fn14645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, b, L, n, c, g, N, O, P, h, v, o, Q, w, R, S int32
	var T, x, y, z, A, U, p, e, i, V, W, X, j, B, q, Y int32
	var C, Z, aa, ab, D, E, F, k, ac, G, ad, H, ae, af, I, ag int32
	var f, r, ah, ai, aj, d, s, ak, t, al, am, J, an, ao, l, K int32
	u = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == u {
		goto b
	}
	if b == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	n = L
j:
	if n <= 0 {
		goto b
	}
	c = u
k:
	g = 0
	if b == g {
		h = g
		goto c
	}
	if c < 0 {
		h = g
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N <= c {
		h = g
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O+c<<2)))
	h = P
c:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	o = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = o - Q
	if w != 0 {
		goto l
	}
	if o == 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+16))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = Fn28009(m, R, S, o)
	a = m.M
	x = T
n:
	y = x
o:
	if y != 0 {
		goto p
	}
	A = c | c>>31 + 1
	if b == 0 {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	p = U
r:
	if A < p {
		goto s
	}
t:
	k = Fn16881(m, b, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if G == 0 {
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ad
v:
	if H == 1 {
		goto w
	}
b:
	K = 0
x:
	return K
w:
	if k == 0 {
		goto y
	}
	f = 0
	r = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if r == f {
		d = f
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if ah <= f {
		d = f
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+0)))
	d = aj
f:
	if d == 0 {
		l = f
		goto d
	}
	if l2&-5 != 1 {
		goto z
	}
g:
	Fn15026(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn15027(m, 8976496, 433, 8997337)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	J = 0
	Fn15028(m, 11, 122, J, J)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	l = 0
d:
	K = l
	goto x
i:
	n = -1
	goto j
l:
	x = w
	goto n
m:
	y = 0
	goto o
p:
	z = c + 1
	if z < n {
		c = z
		goto k
	}
	goto b
q:
	p = -1
	goto r
s:
	e = A
A:
	i = 0
	if b == i {
		j = i
		goto e
	}
	if e < 0 {
		j = i
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if V <= e {
		j = i
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W+e<<2)))
	j = X
e:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	q = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = q - Y
	if C != 0 {
		goto B
	}
	if q == 0 {
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, uint32(B)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = Fn28009(m, Z, aa, q)
	a = m.M
	D = ab
D:
	E = D
E:
	if E == 0 {
		goto b
	}
	F = e + 1
	if F < p {
		e = F
		goto A
	}
	goto t
B:
	D = C
	goto D
C:
	E = 0
	goto E
a:
	return 0
u:
	H = -1
	goto v
y:
	Fn15026(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn15027(m, 8976496, 442, 8809487)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	I = 0
	Fn15028(m, 11, 786690, I, I)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	l = 0
	goto d
F:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = ao
	goto d
z:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	switch s - 1 {
	case 0, 4:
		t = s
		goto h
	default:
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ak != 0 {
		t = s
		goto h
	}
	t = 0
h:
	if t == l2 {
		goto F
	}
	goto g
	goto g
}
func Fn14729(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, l, n, f, o, b, p, q, r, s, g, t, h, u, v int32
	var w, x, i, y, z, c, d, A, B, j, C, D int32
	if l0 == 0 {
		goto d
	}
	b = l0
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if p != 0 {
		goto f
	}
	if l1 == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if q != 0 {
		goto h
	}
	h = Fn15919(m, l1, 8988570, 238)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if h != 0 {
		goto i
	}
j:
	c = 134
	d = 112
b:
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8988570, c, 8938530)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 37, d, j, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l0 == 0 {
		goto k
	}
c:
	return 0
d:
	e = Fn14727(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	b = e
	goto e
a:
	return 0
l:
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8988570, 112, 8938530)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 37, 524325, f, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
f:
	c = 125
	d = 110
	goto b
g:
	c = 139
	d = 111
	goto b
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn15908(m, v, 8988570, 241)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if i == 0 {
		goto m
	}
	y = m.T0[i].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto n
	}
	c = 147
	d = 103
	goto b
h:
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8988570, 234, 8824048)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 37, 110, g, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto j
m:
	c = 143
	d = 108
	goto b
n:
	return b
k:
	Fn14728(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn15671(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, r, d, g, s, t, u, v, h, w, x, i, y, z, A, B int32
	var j, k, l, n, C, D, o, e, b, p, q, E, F, G, H, I int32
	var J, K, c int32
	f = 0
	r = m.G0
	d = r - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	if l0 == f {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if s != 0 {
		goto c
	}
	c = 0
a:
	m.G0 = d + 16
	return c
e:
	c = f
	goto a
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if t == 0 {
		c = g
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if base.B2i32(v == 1) == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if base.B2i32(x == 1) == 0 {
		c = 0
		goto a
	}
	if h != 0 {
		c = h
		goto a
	}
	i = 0
	y = Fn15655(m, d+12, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 0 {
		e = i
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if base.B2i32(B == 1) == 0 {
		e = i
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto g
	}
	n = j
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 1 {
		goto i
	}
	o = 0
j:
	e = o
d:
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b == 0 {
		c = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p - q
	if q < p {
		c = e
		goto a
	}
	Fn15660(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	Fn15879(m, 17, b, b+40)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn16110(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn16527(m, I, 10073)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	Fn15908(m, b, 8988551, 1769)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	c = e
	goto a
f:
	c = 0
	goto a
b:
	return 0
g:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	n = l
	goto h
i:
	o = n
	goto j
}
func Fn15796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var e, o, b, f, g, d, c, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, h, E, i, F, G, H, I, j, J, k int32
	var K, L, N, l, O, P, n int32
	e = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	f = Fn28022(m, l5)
	a = m.M
	g = Fn28022(m, l8)
	a = m.M
	d = f + (l2 + l4 + l7 + l10) + g + 9
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = Fn15905(m, d, 8982889, 366)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	q = Fn15941(m, b, c, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = Fn15949(m, b, base.I64_extend_i32_u(l2), 2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	u = Fn15951(m, b, 23447809, 7)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	w = Fn15951(m, b, l5, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	y = Fn15951(m, b, l6, l7)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	A = Fn15951(m, b, l8, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	C = Fn15951(m, b, l9, l10)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	h = b + 28
	if h == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	i = 1
e:
	if i == 0 {
		goto b
	}
	F = Fn15947(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto f
	}
b:
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8982889, 380, 8885449)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 106, j, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = e
g:
	Fn15955(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15908(m, c, 8982889, 388)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = l
h:
	m.G0 = b + 32
	return n
a:
	return 0
c:
	n = e
	goto h
f:
	k = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	L = Fn15794(m, l0, l1, l2, 2, k, k, l3, l4, c, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = L
	goto g
d:
	i = 0
	goto e
}
func Fn15952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, c, j, k, b, l, n, e, o, p, q, r, s, t, u, v int32
	var f, d, w, g, x, y, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j == 0 {
		goto a
	}
	if l3 != 0 {
		goto d
	}
e:
	b = Fn15906(m, 20, 8977998, 380)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + l3
	if l3 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	o = Fn15935(m, l0, l3, c+8)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q + l3
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r + l3
g:
	if l2 == 0 {
		goto c
	}
	s = Fn15935(m, l0, l2, c+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u + l2
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v + l2
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 0 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	base.MemoryCopy(m, f, l1, l2)
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if w == 0 {
		goto a
	}
	g = 1
	x = Fn15937(m, l0, d, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		h = g
		goto h
	}
a:
	h = 0
h:
	m.G0 = c + 16
	return h
d:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if k&1 != 0 {
		goto a
	}
	goto e
b:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto g
}
func Fn16270(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, c, b, o, p, q, f, r, s, t, u, v, g, w, h, d int32
	var x, y, z, i, A, B, C, D, E, j, F, G, H, k, I, J int32
	var K, L, l, N, O, P, e int32
	_, _ = t, O
	n = m.G0
	c = n + -64
	m.G0 = c
	b = Fn14296(m, 23374012)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = Fn16143(m, c, 50, s, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if l2 == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = v
f:
	if l2 == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = w
h:
	d = Fn15101(m, g, c, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	B = Fn14304(m, b, 111, 0, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B <= 0 {
		goto j
	}
	Fn15079(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto k
	}
	I = Fn14319(m, k, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		e = 1
		goto c
	}
	Fn15026(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15027(m, 8977770, 127, 8445260)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 33, 524320, l, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	O = Fn14297(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = 0
c:
	m.G0 = c - -64
	return e
a:
	return 0
d:
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8977770, 104, 8445260)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 33, 524320, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
e:
	g = 0
	goto f
g:
	h = 0
	goto h
i:
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8977770, 114, 8445260)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 33, 109, i, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
j:
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8977770, 119, 8445260)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 33, 524320, j, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15079(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	e = 1
	goto c
}
func Fn16275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, b, w, e, A, p, B, f, c, q, j, C, D, E, k, F int32
	var G, H, I, x, y, J, K, L, d, z, N, g, O, l, P, Q int32
	var R, S, T, U, V, r, h, s, W, t, n, X, Y, Z, o, aa int32
	var ab, ac, ad, u, v int32
	_ = ac
	i = 0
	b = l0 + 12
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w != 0 {
		p = w
		goto e
	}
	e = Fn16511(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		p = e
		goto e
	}
	v = 0
f:
	return v
e:
	if p == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	f = B
m:
	if 0 < f {
		goto n
	}
	y = i
o:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	K = Fn16524(m, J, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		u = i
		goto g
	}
	d = y
p:
	z = Fn16134(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	g = Fn14198(m, 23566160)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	l = Fn14198(m, 23330376)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if l == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	R = Fn16524(m, Q, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto h
	}
	Fn14135(m, l, l2, l3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = g
q:
	if r == 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	n = 0
	if t == n {
		o = n
		goto c
	}
	if d < 0 {
		o = n
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	if X <= d {
		o = n
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+d<<2)))
	o = Z
c:
	Fn17033(m, o)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = Fn16530(m, ab, d, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	u = 1
g:
	v = u
	goto f
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 10299
	goto k
l:
	f = -1
	goto m
n:
	c = i
s:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	j = 0
	if q == j {
		k = j
		goto d
	}
	if c < 0 {
		k = j
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if C <= c {
		k = j
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(q)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D+c<<2)))
	k = E
d:
	F = Fn16888(m, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn16144(m, F)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == l1 {
		d = c
		goto p
	}
	x = c + 1
	if f != x {
		c = x
		goto s
	}
	y = f
	goto o
b:
	r = 0
	goto q
h:
	Fn14193(m, g, 23566160)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn14223(m, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
r:
	if f != d {
		u = i
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if s == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s - 1
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = base.B2i32(W != 0) | base.B2i32(s < 3)
i:
	v = 0
	goto f
}
func Fn16733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, d, p, q, i, e, f, r, s, t, b, j, u, v, w int32
	var x, y, z, k, A, l, B, C, n, D, E, F, G, H, I, J int32
	var h, K, g int32
	o = m.G0
	c = o - 16
	m.G0 = c
	d = Fn14198(m, 23558624)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8978574, 67, 9039294)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 34, 524301, h, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = h
b:
	m.G0 = c + 16
	return g
a:
	return 0
e:
	if l2 == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = q
g:
	if i <= 0 {
		g = d
		goto b
	}
	e = 0
h:
	f = 0
	if l2 == f {
		b = f
		goto c
	}
	if e < 0 {
		b = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r <= e {
		b = f
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s+e<<2)))
	b = t
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = Fn28015(m, j, 8393069)
	a = m.M
	if u == 0 {
		goto i
	}
	x = Fn28015(m, j, 8686681)
	a = m.M
	if x != 0 {
		goto j
	}
	y = Fn16862(m, b, d+4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
k:
	k = e + 1
	if l2 == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = A
m:
	if k < l {
		e = k
		goto h
	}
	g = d
	goto b
f:
	i = -1
	goto g
d:
	Fn14193(m, d, 23558624)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = 0
	goto b
j:
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8978574, 79, 9039294)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 34, 106, n, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 9156698
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = 9156747
	Fn15024(m, 4, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
i:
	v = Fn16861(m, b, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto k
	}
	goto d
l:
	l = -1
	goto m
}
func Fn16870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, w, c, f, g, x, y, z, h, i, j, o, p, q, k, r int32
	var l, e, A, B, s, C, t, n, D, E, u, F, G, v, H, I int32
	var J, K, L, b int32
	d = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == d {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		b = d
		goto a
	}
	if 0 < l1 {
		goto f
	}
	n = Fn14128(m, c+12, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if 0 <= n {
		goto g
	}
d:
	b = -1
a:
	m.G0 = c + 16
	return b
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 != x {
		b = d
		goto a
	}
	if l1 == 22 {
		goto h
	}
	if l5 != g {
		b = d
		goto a
	}
	h = 0
	if l5 == h {
		l = h
		goto e
	}
	i = f
	j = l4
	o = l5
i:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if p == q {
		goto j
	}
	l = p - q
e:
	e = base.B2i32(l == 0)
k:
	if l6 == 0 {
		b = e
		goto a
	}
	if e <= 0 {
		b = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = Fn15920(m, A, B, 8982278, 841)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = s
	if s != 0 {
		goto l
	}
	t = -1
m:
	b = t
	goto a
h:
	y = m.T0[l2].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, g, l4, l5, l3)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		e = y
		goto k
	}
b:
	return 0
j:
	k = 1
	r = o - k
	if r != 0 {
		i = i + k
		j = j + k
		o = r
		goto i
	}
	l = h
	goto e
l:
	t = e
	goto m
c:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15908(m, K, 8982278, 864)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	b = u
	goto a
g:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = m.T0[l2].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, E, n, l4, l5, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if l6 == 0 {
		goto c
	}
	if u <= 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = Fn15920(m, G, n, 8982278, 858)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = v
	if v != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15908(m, I, 8982278, 860)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn16927(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, s, t, c, u, j, d, f, v, w, x, e, y, k, z, l int32
	var b, A, n, B, C, D, E, F, o, G, H, I, J, K, L, g int32
	var N, p, q, O, P, r, h, Q int32
	i = 0
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < i {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	j = u
i:
	if 0 < j {
		goto j
	}
k:
	b = Fn15906(m, 20, 8976329, 24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if b != 0 {
		goto l
	}
m:
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8976329, 314, 8625235)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 11, 524299, o, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = 0
c:
	Q = m.G0
	m.G0 = Q + 32
	return h
g:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h = r
	goto c
h:
	j = -1
	goto i
j:
	d = i
n:
	f = 0
	if c == f {
		e = f
		goto b
	}
	if d < 0 {
		e = f
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v <= d {
		e = f
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w+d<<2)))
	e = x
b:
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l1 == y {
		r = e
		goto d
	}
	k = d + 1
	if c == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	l = z
p:
	if k < l {
		d = k
		goto n
	}
	goto k
o:
	l = -1
	goto p
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = Fn16524(m, H, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto q
	}
	Fn15026(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15027(m, 8976329, 322, 8625235)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 11, 524303, g, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if q == 0 {
		goto f
	}
	m.T0[q].(func(*base.Module, int32))(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	Fn15908(m, b, 8976329, 43)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		r = g
		goto d
	}
a:
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n == 0 {
		goto e
	}
	B = m.T0[n].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto e
	}
	Fn15908(m, b, 8976329, 31)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto m
q:
	h = b
	goto c
}
func Fn17154(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, k, e, f, c, l, n, d, o, p, g, q, h, r, s int32
	var t, u, v, w, x, y, z, i, A int32
	var B, C, D, E, F int64
	b = Fn15906(m, 44, 8987892, 349)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
f:
	return 0
a:
	return 0
e:
	B = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	C = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+84))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = f + 1
	if 0 < f {
		goto b
	}
	i = 355
g:
	Fn15908(m, b, 8987892, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto f
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l == 0 {
		goto h
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if o == 0 {
		goto i
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = Fn15922(m, g, q, 8987892, 373)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h != 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn16445(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15079(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15079(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn15908(m, y, 8987892, 336)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 338
	goto g
h:
	n = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n + 1
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = p + 1
	goto d
j:
	return b
k:
	return b
}
func Fn18099(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, r, h, j, s, e, t, k, l, u, f, n, v, w, i int32
	var o, p, g, x, q, y, z, A, B, C, D, E, b, F int32
	var G, H, I, J, K, L int64
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	h = *(*int32)(unsafe.Add(a, uint32(r)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = m.G0
	e = s - 16
	m.G0 = e
	if j == c {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = t
d:
	l = h - 1454
	if uint32(l) <= 2 {
		goto e
	}
	f = 0
f:
	if f == 0 {
		b = c
		goto a
	}
	n = h - 1454
	if 2 < uint32(n) {
		b = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l1 != v+22 {
		b = c
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[112])))
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	H = *(*int64)(unsafe.Add(a, uint32(i)))
	o = 8
	I = *(*int64)(unsafe.Add(a, uint32(d+o)))
	J = *(*int64)(unsafe.Add(a, uint32(i+o)))
	p = 14
	K = *(*int64)(unsafe.Add(a, uint32(d+p)))
	L = *(*int64)(unsafe.Add(a, uint32(i+p)))
	if G^H|(I^J)|(K^L) != 0 {
		b = c
		goto a
	}
	g = Fn17977(m, k, l2+4, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if g == 0 {
		b = c
		goto a
	}
	q = 22
	y = Fn17983(m, d+q, l1-q, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto g
	}
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	Fn15027(m, 8979108, 258, 9011489)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	Fn15028(m, 57, 141, 9089987, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	Fn17978(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	b = c
a:
	m.G0 = e + 16
	if b != 0 {
		goto h
	}
i:
	return b
c:
	k = 0
	goto d
e:
	u = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[111])))
	f = u
	goto f
b:
	return 0
g:
	b = g
	goto a
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = F + l1
	goto i
}
func Fn18108(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, r, h, j, s, e, t, k, l, u, f, n, v, w, i int32
	var o, p, g, x, q, y, z, A, B, C, D, E, b, F int32
	var G, H, I, J, K, L int64
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	h = *(*int32)(unsafe.Add(a, uint32(r)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = m.G0
	e = s - 16
	m.G0 = e
	if j == c {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = t
d:
	l = h - 1457
	if uint32(l) <= 2 {
		goto e
	}
	f = 0
f:
	if f == 0 {
		b = c
		goto a
	}
	n = h - 1457
	if 2 < uint32(n) {
		b = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if l1 != v+22 {
		b = c
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[114])))
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	H = *(*int64)(unsafe.Add(a, uint32(i)))
	o = 8
	I = *(*int64)(unsafe.Add(a, uint32(d+o)))
	J = *(*int64)(unsafe.Add(a, uint32(i+o)))
	p = 14
	K = *(*int64)(unsafe.Add(a, uint32(d+p)))
	L = *(*int64)(unsafe.Add(a, uint32(i+p)))
	if G^H|(I^J)|(K^L) != 0 {
		b = c
		goto a
	}
	g = Fn17740(m, k, l2+4, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if g == 0 {
		b = c
		goto a
	}
	q = 22
	y = Fn17717(m, g, d+q, l1-q)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto g
	}
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	Fn15027(m, 8979164, 131, 9011512)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	Fn15028(m, 57, 141, 9089987, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	Fn17742(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	b = c
a:
	m.G0 = e + 16
	if b != 0 {
		goto h
	}
i:
	return b
c:
	k = 0
	goto d
e:
	u = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[113])))
	f = u
	goto f
b:
	return 0
g:
	b = g
	goto a
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = F + l1
	goto i
}
func Fn18558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, o, b, p, h, q, r, s, i, t, j, k, u, v, w, g int32
	var e, x, y, z, l, n, A, B, C, D, d int32
	var f int64
	c = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	if l3 == c {
		d = c
		goto b
	}
	if l4 == 0 {
		d = c
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch p {
	case 0:
		goto d
	case 1:
		goto e
	default:
		d = c
	}
b:
	m.G0 = b + 48
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	e = Fn15905(m, g, 8984384, 604)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e == 0 {
		d = c
		goto b
	}
	y = Fn18556(m, l0, e, b+44, l4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if l4 == l {
		goto f
	}
	n = 0
g:
	if n == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(b))) = 8539875
	B = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, l2, 2, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15910(m, e, l4, 8984384, 618)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = B
	goto b
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = w
	goto c
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 0 {
		goto i
	}
j:
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8984384, 446, 8778698)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 57, 128, i, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = c
	goto b
k:
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if k == j {
		g = j
		goto c
	}
	u = Fn14868(m, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = int32(uint32(u+7) >> 3)
	goto c
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != 0 {
		goto k
	}
	goto j
a:
	return 0
f:
	n = y
	goto g
h:
	Fn15910(m, e, l, 8984384, 609)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = c
	goto b
}
func Fn18700(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, p, q, r, s, t, u, v, w, x, e int32
	var f, d, g, y, z, h, A, i, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O int32
	var c int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn15906(m, 40, 8985679, 75)
	a = m.M
	k = m.ExcPending
	if k != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = Fn17145(m, l, n, b+12, b+16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = Fn17145(m, q, r, b+20, b+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	w = Fn17145(m, u, v, b+32, b+36)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	e = 4
	f = b + e
	d = l0 + e
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g != 0 {
		goto e
	}
	h = 0
f:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	i = 1
g:
	if i != 0 {
		B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
		*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(B)
		return b
	}
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn17138(m, b+4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15910(m, E, F, 8985679, 98)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn15910(m, H, I, 8985679, 99)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	L = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn15910(m, K, L, 8985679, 100)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	Fn15908(m, b, 8985679, 88)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
e:
	y = Fn15087(m, g)
	a = m.M
	if y != 0 {
		z = *(*int32)(unsafe.Add(a, uint32(d)+4))
		h = z
		goto f
	}
	i = 0
	goto g
}
func Fn19071(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, i, c, j, k, d, l, n, f, o, g, h, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, e int32
	if l0 == 0 {
		goto b
	}
	b = Fn15906(m, 168, 8974506, 148)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	base.MemoryCopy(m, b, l0, int32(168))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if c != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if d != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if f != 0 {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if g != 0 {
		goto j
	}
k:
	if l1&3 == 0 {
		e = b
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if q != 0 {
		goto l
	}
m:
	if l1&1 == 0 {
		e = b
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = t
	e = b
c:
	return e
b:
	e = 0
	goto c
a:
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j == 0 {
		goto n
	}
o:
	goto e
n:
	k = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k + 1
	goto o
f:
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if l == 0 {
		goto p
	}
q:
	goto g
p:
	n = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = n + 1
	goto q
h:
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = o + 1
	goto i
r:
	Fn15908(m, 0, 8974506, 25)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn15079(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn15079(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn15565(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = 0
	Fn15911(m, b, 64)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15908(m, b, 8974506, 130)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
j:
	h = Fn15919(m, g, 8974506, 156)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	if h == 0 {
		goto r
	}
	goto k
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+144))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + s<<1
	goto m
}
func Fn19255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, e, f, t, u, i, v, w, q, x, y, z, k, g, l, d int32
	var n, r, o, A, B, C, D, E, F, p, G, H, I, J, h, K int32
	var L, s, j, N, O, b int32
	c = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3 == c {
		goto d
	}
	if l4 == 0 {
		goto d
	}
	f = 0
	t = Fn19254(m, l0, f, l3, l4, f, f, f, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		b = c
		goto b
	}
	i = 0
	v = Fn19254(m, l0, 1, l3, l4, i, i, i, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		b = c
		goto b
	}
d:
	q = l0 + 16
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = Fn15557(m, e, q, x, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	k = l0 + 80
	l = l1
	n = l2
	o = k
	g = l
	d = n
	r = o
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Fn15558(m, e, r, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(D) < uint32(d) {
		goto f
	}
	I = Fn15559(m, e, k, 0, 64)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		b = c
		goto b
	}
	if d != 0 {
		goto g
	}
h:
	h = 0
	K = Fn19254(m, l0, h, l3, l4, h, h, h, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto c
	}
	s = 1
	if l4 == 0 {
		b = s
		goto b
	}
	j = 0
	N = Fn19254(m, l0, 1, l3, l4, j, j, j, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		b = s
		goto b
	}
c:
	b = 0
b:
	return b
a:
	return 0
f:
	E = Fn15559(m, e, g, 0, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		b = c
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = Fn15557(m, e, q, p, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		l = g + p
		n = d - p
		o = g
		g = l
		d = n
		r = o
		goto e
	}
	b = c
	goto b
g:
	base.MemoryCopy(m, g, k, d)
	goto h
}
func Fn19527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, s, t, h, d, u, v, w, x, f, y, z, A, i, j int32
	var c, k, l, n, e, o, p, q, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, g int32
	r = m.G0
	b = r - 48
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = t
e:
	d = Fn15101(m, s, l1, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	f = Fn19502(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if 0 < f {
		goto g
	}
	Fn15026(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15027(m, 8984821, 494, 8886348)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn15028(m, 57, 174, 8560051, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	Fn15079(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = 0
c:
	m.G0 = b + 48
	return g
d:
	h = l2
	goto e
a:
	return 0
f:
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8984821, 486, 8886348)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn15028(m, 57, 122, 8933269, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	goto c
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Fn15079(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = d
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	O = N | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(O)
	g = 1
	goto c
g:
	z = Fn19529(m, l0, 0, l1, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	i = l0 + 96
	j = 49
	c = 0
i:
	k = i + c
	l = l1 + c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if n == 0 {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(n)
	e = c + 1
	if j != e {
		c = e
		goto i
	}
	o = i + e
	p = l1 + e
	q = j
k:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(B)
	C = Fn28022(m, p)
	a = m.M
	if uint32(C+q) < 50 {
		goto h
	}
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8984821, 501, 8886348)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	Fn15028(m, 57, 122, 8736913, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
j:
	o = k
	p = l
	q = c
	goto k
}
func Fn19659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, s, g, t, k, l, i, h, j, n, u, o, d, p, q, f int32
	var v, c, w, x, y, r, z, A, B, C, D, E, F, G, b int32
	e = 0
	s = m.G0
	g = s - 16
	m.G0 = g
	if l0 == e {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = t
d:
	if l2 == 0 {
		b = e
		goto a
	}
	if l1&2 == 0 {
		b = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l == 0 {
		b = e
		goto a
	}
	i = l
	h = l2
	j = e
	n = e
e:
	u = Fn28015(m, 8539875, i)
	a = m.M
	if u != 0 {
		goto f
	}
	if j != 0 {
		goto g
	}
	o = h
	d = h
h:
	p = h + 20
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != 0 {
		i = q
		h = p
		j = o
		n = d
		goto e
	}
	f = 0
	if d == f {
		b = f
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v != 5 {
		b = f
		goto a
	}
	c = Fn15906(m, 16, 8988030, 55)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if c == 0 {
		b = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = Fn15922(m, x, y, 8988030, 64)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	if r != 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15910(m, 0, B, 8988030, 31)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	Fn15908(m, c, 8988030, 32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	b = f
a:
	m.G0 = g + 16
	return b
c:
	k = 0
	goto d
g:
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	Fn15027(m, 8968614, 37, 8611144)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	Fn15028(m, 57, 252, 8909657, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	b = 0
	goto a
f:
	o = j
	d = n
	goto h
b:
	return 0
i:
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	b = c
	goto a
}
func Fn19893(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, X, b, B, C, Y, Z, aa, D, c, ab, ac, k, e, l, ad int32
	var n, ae, E, F, af, G, f, o, ag, p, ah, H, I, ai, J, g int32
	var q, aj, r, ak, K, L, al, N, am, an, s, h, t, ao, u, ap int32
	var O, P, aq, Q, i, v, ar, w, as, R, S, at, T, j, x, au int32
	var y, av, U, V, aw, W, d int32
	var z int64
	A = 0
	X = m.G0
	b = X - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	if l0 == A {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if C == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 44
	Y = m.T0[C].(func(*base.Module, int32, int32) int32)(m, B, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	if Y == 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = base.B2i32(aa != -1)
f:
	if D == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c == 0 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ab != 49 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ac != 0 {
		goto c
	}
	d = 1
b:
	m.G0 = b + 48
	return d
a:
	d = 1
	goto b
d:
	return 0
e:
	D = 0
	goto f
c:
	k = 1
	e = c
	l = 8537989
g:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	n = Fn15868(m, ad)
	a = m.M
	ae = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	E = Fn15868(m, ae)
	a = m.M
	if n != E {
		G = E
		goto h
	}
	F = 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if af != 0 {
		e = e + F
		l = l + F
		goto g
	}
	G = n
h:
	if n-G == 0 {
		d = k
		goto b
	}
	f = c
	o = 8780740
i:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	p = Fn15868(m, ag)
	a = m.M
	ah = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	H = Fn15868(m, ah)
	a = m.M
	if p != H {
		J = H
		goto j
	}
	I = 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ai != 0 {
		f = f + I
		o = o + I
		goto i
	}
	J = p
j:
	if p-J == 0 {
		d = k
		goto b
	}
	g = c
	q = 8673838
k:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	r = Fn15868(m, aj)
	a = m.M
	ak = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	K = Fn15868(m, ak)
	a = m.M
	if r != K {
		N = K
		goto l
	}
	L = 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if al != 0 {
		g = g + L
		q = q + L
		goto k
	}
	N = r
l:
	if r-N == 0 {
		d = k
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if am != 48 {
		goto m
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if an == 0 {
		d = 0
		goto b
	}
m:
	s = 0
	h = c
	t = 8634369
n:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	u = Fn15868(m, ao)
	a = m.M
	ap = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	O = Fn15868(m, ap)
	a = m.M
	if u != O {
		Q = O
		goto o
	}
	P = 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aq != 0 {
		h = h + P
		t = t + P
		goto n
	}
	Q = u
o:
	if u-Q == 0 {
		d = s
		goto b
	}
	i = c
	v = 8800673
p:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	w = Fn15868(m, ar)
	a = m.M
	as = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	R = Fn15868(m, as)
	a = m.M
	if w != R {
		T = R
		goto q
	}
	S = 1
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if at != 0 {
		i = i + S
		v = v + S
		goto p
	}
	T = w
q:
	if w-T == 0 {
		d = s
		goto b
	}
	j = c
	x = 8771463
r:
	au = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	y = Fn15868(m, au)
	a = m.M
	av = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	U = Fn15868(m, av)
	a = m.M
	if y != U {
		W = U
		goto s
	}
	V = 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aw != 0 {
		j = j + V
		x = x + V
		goto r
	}
	W = y
s:
	if y-W == 0 {
		d = s
		goto b
	}
	goto a
	goto a
}
func Fn20002(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, r, f, b, s, t, u, v, h, i, w, x, y, j, z, k int32
	var A, B, d, C, D, E, F, l, G, n, H, o, p, e, I, q int32
	var c int32
	g = 0
	r = m.G0
	f = r - 16
	m.G0 = f
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if t != 0 {
		c = g
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+219)))
	if u != 0 {
		c = g
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	h = 0
	i = Fn20125(m, v, h, b, f+12, h, 542)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if i != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = j
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	k = 0
	A = Fn20006(m, j, z, k, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 7 {
		c = g
		goto a
	}
	d = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if C != 0 {
		c = d
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if D != 0 {
		c = d
		goto a
	}
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if 0 < F {
		goto d
	}
e:
	l = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(l)
	G = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = G + 1
	n = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if n == l {
		c = d
		goto a
	}
	Fn19984(m, n, 8397351, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 7
	p = *(*int32)(unsafe.Add(a, uint32(o)+168))
	if p == 0 {
		c = d
		goto a
	}
	e = p
f:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 7
	I = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = I + 1
	q = *(*int32)(unsafe.Add(a, uint32(e)+168))
	if q != 0 {
		e = q
		goto f
	}
	c = d
a:
	m.G0 = f + 16
	return c
b:
	return 0
c:
	Fn19984(m, l0, 8548183, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	c = 1
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 1
	goto e
}
func Fn20093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32 {
	a := m.M
	var h, g, n, f, o, b, p, q, r, s, i, t, u, v, w, x int32
	var d, y, j, z, k, A, B, C, c, l, D, E, F, G, H, e int32
	h = l1 - 1
	g = Fn20092(m, l0, h)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	if 4294967293 < uint32(l4-1) {
		e = g
		goto b
	}
	m.T0[l4].(func(*base.Module, int32))(m, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = g
b:
	return e
a:
	return 0
e:
	f = 0
	if l2 == f {
		e = f
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	b = o + h*40
	switch l5 - 1 {
	case 0:
		goto f
	default:
	case 15:
		goto g
	}
	i = Fn19988(m, b, l2, l3, l5, l4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l5 != 0 {
		d = i
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+84)))
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(v)
	c = i
d:
	if c == 0 {
		e = f
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = c
	Fn19992(m, l, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = Fn19983(m, E, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return F
c:
	if l5 == 0 {
		c = d
		goto d
	}
	if d != 0 {
		c = d
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(y)+84)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if z&2 == 0 {
		goto h
	}
	k = j & 255
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if k == A {
		e = f
		goto b
	}
	B = Fn20065(m, b, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
	goto d
f:
	w = Fn20063(m, b, l2, l3, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
	goto c
g:
	p = Fn20063(m, b, l2, l3, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	s = r | 512
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(s)
	d = p
	goto c
h:
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(j)
	return 0
}
func Fn20215(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, l, e, n, o, b, f, p, q, r, g, s, h, i, j int32
	var c, t int32
	_ = q
	d = l1
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if n != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[116]))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, e, 511)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	if g < 0 {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(d)
	j = g
f:
	c = j
a:
	t = m.G0
	m.G0 = t + 32
	return c
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(d)
	o = m.G0
	b = o - 48
	m.G0 = b
	f = Fn27799(m, e, b+44, 25711556, 25711560, 1)
	a = m.M
	if f == -1 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, _consts[115]))
	q = Fn27794(m, f, p, 0)
	a = m.M
h:
	m.G0 = b + 48
	c = 0
	goto a
g:
	*(*int32)(unsafe.Add(a, _consts[33])) = 44
	goto h
d:
	return 0
e:
	h = *(*int32)(unsafe.Add(a, _consts[33]))
	switch h - 2 {
	case 0, 4, 8, 18, 25, 44, 71:
		j = 5
		goto f
	default:
	case 61:
		i = 3
		goto i
	}
	i = 3850
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	c = i
	goto a
}
func Fn20249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var q, z, A, r, B, s, C, t int64
	var u, j, D, c, v, w, k, d, x, l, e, n, f, g, o, h int32
	var p, i, b, y int32
	q = l3 + base.I64_extend_i32_s(l2)
	z = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if q <= z {
		goto c
	}
	y = 522
d:
	return y
c:
	if l3 != 0 {
		goto e
	}
f:
	u = l0 + 12
	r = 0
g:
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	if j == 0 {
		goto h
	}
	B = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
	s = r + B
	if s <= l3 {
		u = j
		r = s
		goto g
	}
	c = j
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = base.I64_rem_s(l3, base.I64_extend_i32_s(v))
	w = base.I32_wrap_i64(C)
	k = v - w
	if l2 < k {
		goto i
	}
	d = k
j:
	if d != 0 {
		goto k
	}
l:
	x = 0
	l = l2 - k
	if l < x {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == 0 {
		b = e
		goto a
	}
	if e == 0 {
		b = e
		goto a
	}
	n = l1 + d
	f = l
	g = e
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f < o {
		goto n
	}
	h = o
o:
	if h != 0 {
		goto p
	}
q:
	p = f - o
	if p < 0 {
		b = g
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		b = i
		goto a
	}
	if i != 0 {
		n = n + h
		f = p
		g = i
		goto m
	}
	b = i
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if b != 0 {
		goto r
	}
	t = 0
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = t
	y = x
	goto d
t:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = D
	goto b
e:
	A = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if A == l3 {
		goto t
	}
	goto f
h:
	c = 0
	goto b
i:
	d = l2
	goto j
k:
	base.MemoryCopy(m, l1, c+w+4, d)
	goto l
n:
	h = f
	goto o
p:
	base.MemoryCopy(m, n, g+4, h)
	goto q
r:
	t = q
	goto s
}
func Fn20284(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, g, h, r, c, s, i, d, t, u, v, j, w, x, k int32
	var y, z, e, l, A, n, B, C, D, f, o, E, F, p int32
	q = m.G0
	b = q - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if r != 0 {
		goto c
	}
	c = Fn20286(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if c != 0 {
		p = c
		goto d
	}
e:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	if i != 0 {
		goto f
	}
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if B == 0 {
		goto h
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = F
d:
	m.G0 = b + 16
	return p
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto e
a:
	return 0
f:
	d = 0
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	j = v + d
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	k = t + u&(w<<8|x)
	Fn20287(m, l0, l0, k, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if z == 0 {
		goto j
	}
k:
	n = d + 2
	if i<<1 != n {
		d = n
		goto i
	}
	goto g
j:
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	l = 8
	Fn20285(m, h, int32(uint32((e^base.I32_rotr(e, int32(16)))&-16711936)>>(uint(l)%32))^base.I32_rotr(e, l), 5, g, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto k
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	f = *(*int32)(unsafe.Add(a, uint32(C+D)+8))
	o = 8
	Fn20285(m, h, int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(o)%32))^base.I32_rotr(f, o), 5, g, b+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20648(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, i, e, f, j, s, k, g, t, l, b, u, v, w, x int32
	var n, y, o, z, p, q, d, A, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if h != 0 {
		goto c
	}
	c = l0
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)+272))
	e = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if 0 < e {
		goto e
	}
f:
	g = Fn19932(m, i, base.I64_extend_i32_s(e<<2+4))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if g != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if v != 0 {
		goto a
	}
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if 0 < x {
		goto h
	}
i:
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(n)
	y = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = y + 1
	o = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if o == n {
		goto a
	}
	Fn19984(m, o, 8397351, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 7
	q = *(*int32)(unsafe.Add(a, uint32(p)+168))
	if q == 0 {
		goto a
	}
	d = q
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 7
	A = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = A + 1
	r = *(*int32)(unsafe.Add(a, uint32(d)+168))
	if r != 0 {
		d = r
		goto j
	}
a:
	return
c:
	c = h
	goto d
e:
	f = i
	j = e
k:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if l1 == s {
		goto a
	}
	k = j - 1
	if k != 0 {
		f = f + 4
		j = k
		goto k
	}
	goto f
b:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = g
	l = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = l + 1
	*(*int32)(unsafe.Add(a, uint32(g+l<<2))) = l1
	return
h:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 1
	goto i
}
func Fn20677(m *base.Module, l0 int32) {
	a := m.M
	var y, q, z, c, r, g, s, A, h, b, t, d, e, i, j, B int32
	var f, u, C, v, k, l, n, o, p, D, E, w, x int32
	var F, G int64
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+85)))
	if y == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if q <= 0 {
		} else {
			z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			c = z + 4
			r = q + 1
			for {
				g = *(*int32)(unsafe.Add(a, uint32(c)))
				if g != 0 {
					s = *(*int32)(unsafe.Add(a, uint32(g)+4))
					A = *(*int32)(unsafe.Add(a, uint32(g)))
					*(*int32)(unsafe.Add(a, uint32(s)+4)) = A
					h = 1
					b = *(*int32)(unsafe.Add(a, uint32(s)))
					t = 0
					F = int64(*(*uint8)(unsafe.Add(a, uint32(c+4))))
					G = *(*int64)(unsafe.Add(a, uint32(l0)+32))
					d = base.I32_wrap_i64(F | G&56)
					e = d & 7
					if e == h {
						i = 0
						k = i
						l = i
						n = h
						o = t
						p = i
					} else {
						j = 0
						B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
						if B != 0 {
							k = j
							l = j
							n = h
							o = t
							p = j
						} else {
							if d&8 != 0 {
								f = 3
							} else {
								f = 2
							}
							if d&16 != 0 {
								u = 12
							} else {
								u = f << 2
							}
							C = base.B2i32(2 < uint32(e))
							if 2 < uint32(e) {
								v = f
							} else {
								v = 0
							}
							k = f
							l = u | v
							n = 0
							o = C
							p = base.B2i32(e == 4)
						}
					}
					*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(l)
					*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(k)
					*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(p)
					*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(o)
					*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(n)
					D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
					E = base.B2i32(d&32 == 0) | D&254
					*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(E)
				} else {
				}
				w = 1
				x = r - w
				if uint32(w) < uint32(x) {
					c = c + 16
					r = x
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn20722(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, c, f, o, g, h, p, i, q, r, e, s, t, u, v int32
	var w, j, k, x, y, z, A, B, C, D, l, E, F, d int32
	n = m.G0
	b = n - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if f == 176 {
		goto d
	}
	g = f
e:
	h = g & 255
	if h != 177 {
		goto f
	}
	i = c
g:
	q = *(*int32)(unsafe.Add(a, uint32(i)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	e = r
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if s&16 == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if u != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	if j == e {
		goto i
	}
	k = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if x != 0 {
		d = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	Fn19984(m, l0, 8959926, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	d = k
a:
	m.G0 = b + 32
	return d
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	g = o
	goto e
f:
	if h != 139 {
		e = 1
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = p
	goto g
c:
	if e == 1 {
		goto j
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if z&16 != 0 {
		goto k
	}
	Fn19984(m, l0, 8914362, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
l:
	d = 1
	goto a
i:
	d = 0
	goto a
b:
	return 0
j:
	d = 0
	goto a
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if A != 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	Fn19984(m, l0, 8959926, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	d = l
	goto a
}
func Fn21003(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, t, B, C, D, E, c, o, p, q, u, d, j, g, i, e int32
	var v, k, b, f, h, r, l, w, x, F, G int32
	var s, y, z, A int64
	n = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(t)+16)))
	if n <= B {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c = E
e:
	if c != 0 {
		goto f
	}
g:
	return
d:
	C = Fn20083(m, l0, 0)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		c = C
		goto e
	}
	return
f:
	s = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if uint64(s) < 2 {
		goto c
	}
	o = 1
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = p + o
	u = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if u == 44 {
		w = o
		z = 1
		goto h
	}
	d = o
	j = 0
	g = u
	i = n
	e = n
a:
	if g != 92 {
		goto i
	}
	k = d + 1
	b = j
	f = e
b:
	h = k + 1
	y = base.I64_extend_i32_u(h)
	if uint64(s) <= uint64(y) {
		goto c
	}
	r = base.B2i32(b != 0)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h+p))))
	if l != 44 {
		d = h
		j = b
		g = l
		i = r
		e = f
		goto a
	}
	if b != 0 {
		d = h
		j = b
		g = l
		i = r
		e = f
		goto a
	}
	if f != 0 {
		d = h
		j = b
		g = l
		i = r
		e = f
		goto a
	}
	w = h
	z = y
h:
	A = s - z
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = A
	x = base.I32_wrap_i64(A) - 1
	if x != 0 {
		goto j
	}
k:
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(p+F))) = uint8(G)
	goto g
c:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1
	return
l:
	if i != 0 {
		k = d
		b = 1
		f = e
		goto b
	}
	v = g & 223
	k = d
	b = 0
	f = e + base.B2i32(v == 91) - base.B2i32(v == 93)
	goto b
i:
	if g != 34 {
		goto l
	}
	k = d
	b = (i ^ -1) & 1
	f = e
	goto b
j:
	base.MemoryCopy(m, q, w+q, x)
	goto k
}
func Fn21213(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, y, j, z, k, A, l, B, e, n, o, C, p, D int64
	var E, d, q, F, G, c, r, s, b, t, f, u, g, v, w, H int32
	var x int32
	h = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(E)+20))
	q = Fn21087(m, d, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if q != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	c = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if l1 < 0 {
		goto d
	}
	if c <= l1 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+24))
	D = *(*int64)(unsafe.Add(a, uint32(H+l1<<3)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = D
a:
	x = 0
f:
	return x
b:
	return 0
c:
	x = q
	goto f
d:
	if c <= 0 {
		goto a
	}
	r = c & 3
	s = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(c) < 4 {
		goto g
	}
	b = s
	i = h
	t = 0
h:
	y = *(*int64)(unsafe.Add(a, uint32(b)))
	j = y + i
	*(*int64)(unsafe.Add(a, uint32(l2))) = j
	z = *(*int64)(unsafe.Add(a, uint32(b+8)))
	k = z + j
	*(*int64)(unsafe.Add(a, uint32(l2))) = k
	A = *(*int64)(unsafe.Add(a, uint32(b+16)))
	l = A + k
	*(*int64)(unsafe.Add(a, uint32(l2))) = l
	B = *(*int64)(unsafe.Add(a, uint32(b+24)))
	e = B + l
	*(*int64)(unsafe.Add(a, uint32(l2))) = e
	f = t + 4
	if c&2147483644 != f {
		b = b + 32
		i = e
		t = f
		goto h
	}
	if r == 0 {
		goto a
	}
	n = e
	u = f
i:
	g = s + u<<3
	v = r
	o = n
j:
	C = *(*int64)(unsafe.Add(a, uint32(g)))
	p = C + o
	*(*int64)(unsafe.Add(a, uint32(l2))) = p
	w = v - 1
	if w != 0 {
		g = g + 8
		v = w
		o = p
		goto j
	}
	goto a
g:
	n = h
	u = 0
	goto i
e:
	return 25
}
func Fn21251(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, o, p, c, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K int32
	_, _, _, _, _, _ = j, l, u, w, E, G
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	if l0 != 0 {
		goto c
	}
d:
	K = m.G0
	m.G0 = K + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if b != 0 {
		goto e
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if c != 0 {
		goto g
	}
h:
	A = *(*int32)(unsafe.Add(a, _consts[117]))
	if A != 0 {
		goto i
	}
j:
	I = *(*int32)(unsafe.Add(a, _consts[121]))
	m.T0[I].(func(*base.Module, int32))(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
e:
	f = *(*int32)(unsafe.Add(a, _consts[117]))
	if f != 0 {
		goto k
	}
l:
	o = *(*int32)(unsafe.Add(a, _consts[121]))
	m.T0[o].(func(*base.Module, int32))(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto f
k:
	g = *(*int32)(unsafe.Add(a, _consts[118]))
	h = m.T0[g].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = 25704416
		k = *(*int32)(unsafe.Add(a, _consts[119]))
		*(*int32)(unsafe.Add(a, _consts[119])) = k - h
		l = 25704452
		n = *(*int32)(unsafe.Add(a, _consts[120]))
		*(*int32)(unsafe.Add(a, _consts[120])) = n - 1
		goto l
	}
a:
	return
g:
	q = *(*int32)(unsafe.Add(a, _consts[117]))
	if q != 0 {
		goto m
	}
n:
	y = *(*int32)(unsafe.Add(a, _consts[121]))
	m.T0[y].(func(*base.Module, int32))(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto h
m:
	r = *(*int32)(unsafe.Add(a, _consts[118]))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 25704416
	v = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = v - s
	w = 25704452
	x = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = x - 1
	goto n
i:
	B = *(*int32)(unsafe.Add(a, _consts[118]))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 25704416
	F = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = F - C
	G = 25704452
	H = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = H - 1
	goto j
}
func Fn21319(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, z, A, c, B, h, i, j, C, e, f, k, g, l, n, o int32
	var D, E, p, q, r, F int32
	var b, s, t, u, v, w, x, y int64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	c = z<<8 | A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	i = base.I32_div_s(B-4, h)
	if c < i {
		j = d + h*c
		b = *(*int64)(unsafe.Add(a, uint32(l2)))
		s = 56
		t = 65280
		u = 40
		v = 16711680
		w = 24
		x = 4278190080
		y = 8
		*(*int64)(unsafe.Add(a, uint32(j+4))) = b<<(uint(s)%64) | b&t<<(uint(u)%64) | (b&v<<(uint(w)%64) | b&x<<(uint(y)%64)) | (int64(uint64(b)>>(uint(y)%64))&x | int64(uint64(b)>>(uint(w)%64))&v | (int64(uint64(b)>>(uint(u)%64))&t | int64(uint64(b)>>(uint(s)%64))))
		C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
		if C != 0 {
			e = j + 12
			f = l2 + 8
			k = 0
			for {
				g = *(*int32)(unsafe.Add(a, uint32(f)))
				l = 8
				*(*int32)(unsafe.Add(a, uint32(e))) = int32(uint32((g^base.I32_rotr(g, int32(16)))&-16711936)>>(uint(l)%32)) ^ base.I32_rotr(g, l)
				n = 4
				o = k + 1
				D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
				if uint32(o) < uint32(D) {
					e = e + n
					f = f + n
					k = o
					continue
				}
				break
				break
			}
		} else {
		}
		E = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		p = 1
		q = c + p
		r = 8
		F = q<<(uint(r)%32) | int32(uint32(q&65280)>>(uint(r)%32))
		*(*uint16)(unsafe.Add(a, uint32(E)+2)) = uint16(F)
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = p
	} else {
	}
	return base.B2i32(c == i)
}
func Fn21415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var p, q, c, f, r, b, s, g, h, i, t, e, u, j, k, d int32
	var l, n, v, w, x, y, z, o int32
	var A, B, C, D, E, F, G, H int64
	p = l4
	q = m.G0
	c = q - 16
	m.G0 = c
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	if l6 != 0 {
		goto c
	}
	g = 43
d:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	d = h
	l = g
	n = f
e:
	v = *(*int32)(unsafe.Add(a, _consts[123]))
	m.T0[v].(func(*base.Module, int32))(m, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if d != 0 {
		goto f
	}
b:
	o = l
g:
	m.G0 = c + 16
	return o
h:
	i = 0
	base.MemoryFill(m, b, i, int32(240))
	Fn21755(m, b, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+236)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = -1
	A = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l6)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l6)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l6)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l6)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l6)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l6)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	e = Fn21369(m, c+12, 25520232, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e != 0 {
		goto i
	}
	k = j
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	if e == 0 {
		o = i
		goto g
	}
	d = b
	l = e
	n = j
	goto e
c:
	r = *(*int32)(unsafe.Add(a, _consts[122]))
	b = m.T0[r].(func(*base.Module, int32, int32) int32)(m, 1, 240)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b != 0 {
		goto h
	}
	g = 27
	goto d
a:
	return 0
i:
	k = 0
	goto j
f:
	Fn21754(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[123]))
	m.T0[y].(func(*base.Module, int32))(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, b, g, d, o, L, p, h, N, e, q, i, r, s, t, O int32
	var j, k, u, v, w, l, x, y, c, z, A, P, f, B, Q, C int32
	var R, D, S, E, F, G, H, I, J, n int32
	K = m.G0
	b = K - 16
	m.G0 = b
	if l2 == 0 {
		goto b
	}
	g = l1
	d = l2
c:
	o = Fn22116(m, l0, b+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	if o != 0 {
		n = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = 4
	N = base.B2i32(uint32(d) < uint32(h))
	if uint32(d) < uint32(h) {
		goto e
	}
	e = h
f:
	q = e & 3
	if q == 0 {
		goto g
	}
	i = g
	r = p
	s = e
	t = q
h:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(r)
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = int32(uint32(O) >> 8)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = 1
	u = s - k
	v = i + k
	w = t - k
	if w != 0 {
		i = v
		r = j
		s = u
		t = w
		goto h
	}
	l = v
	x = j
	y = u
i:
	if N == 0 {
		goto j
	}
	I = l
k:
	J = d - e
	if J != 0 {
		g = I
		d = J
		goto c
	}
	n = 0
a:
	m.G0 = b + 16
	return n
b:
	n = 43
	goto a
d:
	return 0
e:
	e = d
	goto f
g:
	l = g
	x = p
	y = e
	goto i
j:
	c = l
	z = x
	A = y
l:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(z)
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = 8
	B = int32(uint32(P) >> (uint(f) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(B)
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = int32(uint32(Q) >> (uint(f) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(C)
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = int32(uint32(R) >> (uint(f) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(D)
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = int32(uint32(S) >> (uint(f) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	F = 4
	G = c + F
	H = A - F
	if H != 0 {
		c = G
		z = E
		A = H
		goto l
	}
	I = G
	goto k
}
func Fn21840(m *base.Module, l0 int32) int64 {
	a := m.M
	var w, b, x, y, c, z, A, B, C, D, p, E, F, d int32
	var G, H, I, q, J, K, L, N, g, O, P, e, Q, h, i, R int64
	var S, j, r, s, T, k, t, l, f, n, u, v, U, o int64
	_ = C
	w = m.G0
	b = w - 16
	m.G0 = b
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if x&1 != 0 {
		o = 0
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if G == 0 {
		o = 9223372036854775807
		goto b
	}
	y = m.G0
	c = y - 32
	m.G0 = c
	z = Fn27772(m, 24459136, c+16)
	a = m.M
	if z == 0 {
		goto d
	}
	C = Fn27771(m, c)
	a = m.M
	I = *(*int64)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = I
	p = D
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	m.G0 = c + 32
	J = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	K = *(*int64)(unsafe.Add(a, uint32(b)))
	if J == K {
		goto f
	}
g:
	d = l0 + 56
	L = *(*int64)(unsafe.Add(a, uint32(b)))
	N = *(*int64)(unsafe.Add(a, uint32(d)))
	g = L - N
	if 9223372036853 < g {
		goto h
	}
	if g < -9223372036853 {
		goto i
	}
	O = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	P = int64(*(*int32)(unsafe.Add(a, uint32(d)+8)))
	e = O + g*1000000 - P
c:
	if e < 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	h = Q + e
	i = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if h < i {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d))) = S
	j = base.I64_div_s(h, i)
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = h - j*i
	r = 9223372036854775807
	s = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	T = base.I64_div_s(r, j)
	if T < s {
		goto j
	}
	k = s * j
k:
	t = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	l = k + t
	if base.B2i32(t < 0)^base.B2i32(l < k) != 0 {
		goto l
	}
	f = l
m:
	n = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if f < n {
		goto n
	}
	u = n
o:
	if n == 0 {
		goto p
	}
	v = u
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = v
a:
	U = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	o = U
b:
	m.G0 = b + 16
	return o
d:
	H = *(*int64)(unsafe.Add(a, uint32(c)+16))
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	B = base.I32_div_s(A, int32(1000))
	q = H
	p = B
	goto e
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E == F {
		goto a
	}
	goto g
h:
	e = 9223372036854775807
	goto c
i:
	e = int64(-9223372036854775807 - 1)
	goto c
j:
	k = r
	goto k
l:
	f = l>>63 ^ int64(-9223372036854775807-1)
	goto m
n:
	u = f
	goto o
p:
	v = f
	goto q
}
func Fn22002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var c, x, a, h, i, j, k, l, n, o, p, q, r, s, t, d int32
	var e, y, u, z, f, v, A, w, g, B, C, D, E int32
	c = Fn28008(m, l0, 58, l1)
	b = m.M
	if l4 != 0 {
		goto d
	}
	a = 0
e:
	if c != 0 {
		goto f
	}
	if a != 0 {
		goto g
	}
	n = l1
h:
	o = n
	p = 0
i:
	q = 0
	if a != 0 {
		goto j
	}
	d = 0
k:
	e = Fn22180(m, l0, o)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		g = q
		goto b
	}
	if c == 0 {
		goto l
	}
	u = Fn22180(m, c+1, p)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if u != 0 {
		f = u
		goto c
	}
	g = 0
b:
	B = *(*int32)(unsafe.Add(b, _consts[123]))
	m.T0[B].(func(*base.Module, int32))(m, e)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, _consts[123]))
	m.T0[D].(func(*base.Module, int32))(m, g)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return 27
d:
	x = Fn28008(m, l0, 59, l1)
	b = m.M
	a = x
	goto e
f:
	if uint32(a) < uint32(c) {
		goto m
	}
	h = c
n:
	if a != 0 {
		goto o
	}
	i = c
p:
	j = l0 + l1
	if uint32(c) < uint32(a) {
		goto q
	}
	k = j
r:
	if a != 0 {
		goto s
	}
	l = j
t:
	o = i - l0
	p = c ^ -1 + l
	goto i
m:
	h = a
	goto n
o:
	i = h
	goto p
q:
	k = a
	goto r
s:
	l = k
	goto t
g:
	n = a - l0
	goto h
j:
	r = l0 + l1
	if uint32(a) < uint32(c) {
		goto u
	}
	s = r
v:
	if c != 0 {
		goto w
	}
	t = r
x:
	d = a ^ -1 + t
	goto k
u:
	s = c
	goto v
w:
	t = s
	goto x
a:
	return 0
c:
	if l4 != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(b, uint32(l2))) = e
	*(*int32)(unsafe.Add(b, uint32(l3))) = f
	return 0
l:
	f = q
	goto c
y:
	if d == 0 {
		goto A
	}
	v = Fn22180(m, a+1, d)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if v == 0 {
		g = f
		goto b
	}
	w = v
B:
	*(*int32)(unsafe.Add(b, uint32(l4))) = w
	goto z
A:
	w = 0
	goto B
}
func Fn22253(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E int32
	_ = u
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto b
	}
	Fn22216(m, b, 0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn22216(m, b, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	Fn22230(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+764))
	Fn22247(m, b, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)+836))
	Fn22247(m, b, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)+820))
	Fn22247(m, b, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+664))
	Fn22247(m, b, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)+668))
	Fn22247(m, b, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+420))
	Fn22247(m, b, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+580))
	Fn22247(m, b, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = 0
	u = Fn13360(m, b+232)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+620))
	Fn22247(m, b, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(b)+804))
	Fn22247(m, b, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)+728))
	Fn22247(m, b, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+740))
	Fn22247(m, b, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = 0
	Fn22246(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn22788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, c, o, p, q, r, e, d, s, t, u, v, f, w, x int32
	var y, b, z, A, B, C, g, D, h, E, i, j, k, F int32
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1000000001 <= uint32(l2) {
		goto c
	}
d:
	e = (l2 + 7) & -8
	d = e + 19
	if 1000000001 <= uint32(d) {
		goto e
	}
f:
	if 2 <= uint32(l1) {
		goto g
	}
h:
	b = Fn28044(m, d)
	a = m.M
	if b == 0 {
		goto i
	}
j:
	g = c + l1<<2 + 60
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	E = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = E + d
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	i = b + 12
	j = i & 7
	if j != 0 {
		goto k
	}
	k = h
l:
	F = m.G0
	m.G0 = F + 32
	return i + k
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = 34359738422
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	m.T0[q].(func(*base.Module, int32))(m, l0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto d
	}
a:
	return 0
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(s)+20)) = 12884901942
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto f
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 14
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto h
i:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(z)+20)) = 17179869238
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	m.T0[B].(func(*base.Module, int32))(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto j
k:
	k = 8 - j
	goto l
}
func Fn22915(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, o, b, f, p, q, r, s, g, h, i, j, t, u, v, k int32
	var w, x, y, z, c, A, B, l, C, D, n, E, F, G, H, I int32
	var J, e int32
	d = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if f&1 == d {
		goto e
	}
	j = f
f:
	if j&2 == 0 {
		goto g
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = z
b:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+96))
	l = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, c, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < D {
		goto c
	}
	n = 1
	switch l - n {
	case 0:
		e = n
		goto d
	case 1, 2:
		goto i
	default:
	}
c:
	e = 0
d:
	m.G0 = b + 16
	return e
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+124))
	m.T0[q].(func(*base.Module, int32, int32))(m, l0, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < s {
		c = d
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if g&20 == 4 {
		goto j
	}
	h = -12
k:
	i = h&g | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(i)
	j = i
	goto f
a:
	return 0
j:
	h = -10
	goto k
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+128))
	m.T0[u].(func(*base.Module, int32, int32))(m, l0, b+12)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k < w {
		c = k
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	y = x | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(y)
	goto h
i:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+100))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, l0, c, b+12)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < J {
		goto c
	}
	e = base.B2i32(l == 2) ^ base.B2i32(E < H)
	goto d
}
func Fn23000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, E, c, F, b, G, H, I, J, K, L, k, l, n, g, o int32
	var p, N, q, h int32
	var i, r, e, O, P, Q, R, s, t, u, v, w, x, j, d, S float64
	var T, y, z, A, U, B, C, V, W float64
	var D int64
	f = 0
	E = m.G0
	c = E - 80
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f < F {
		h = f
		goto a
	}
	i = base.F64_mul(base.F64_convert_i32_s(l1), float64(8.64e+07))
	b = c + 8
	if l0 != 0 {
		goto b
	}
	r = base.F64_add(i, float64(-2.88e+07))
c:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*float64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(k)
	e = math.Float64frombits(uint64(0x7ff8000000000000))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = e
	l = c + 24
	O = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(O)&9223372036854775807) {
		goto d
	}
e:
	V = *(*float64)(unsafe.Add(a, uint32(l)))
	W = *(*float64)(unsafe.Add(a, _consts[124]))
	n = 12
	g = base.I32_rem_s(base.I32_trunc_sat_f64_s(base.F64_div(base.F64_mul(V, float64(6)), W))+2, n)
	if g <= 0 {
		goto f
	}
	o = g
g:
	p = 0
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if N <= p {
		goto h
	}
	q = p
i:
	h = q
a:
	m.G0 = c + 80
	return h
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+24))
	m.T0[H].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l0, i, 0, c+8, c+76, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < J {
		h = f
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+76))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = base.F64_sub(i, base.F64_convert_i32_s(K+L))
	goto c
j:
	return 0
d:
	P = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.B2i32(9218868437227405312 < uint64(base.I64_reinterpret_f64(P)&9223372036854775807)) == 0 {
		goto k
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)))
	s = base.F64_div(base.F64_add(R, float64(2.1086676e+14)), float64(8.64e+07))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = s
	t = s
l:
	u = base.F64_mul(base.F64_add(t, float64(-2.4478915e+06)), float64(0.017202791632524146))
	v = float64(6.283185307179586)
	w = float64(-6.283185307179586)
	x = base.F64_add(base.F64_add(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(u, v)), w), u), float64(4.87650757829735)), float64(-4.935239984568769))
	j = base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(x, v)), w), x)
	*(*float64)(unsafe.Add(a, uint32(c+32))) = j
	d = j
m:
	S = Fn27897(m, d)
	a = m.M
	T = Fn27919(m, d)
	a = m.M
	y = float64(-0.016713)
	z = base.F64_sub(base.F64_add(base.F64_mul(T, y), d), j)
	A = base.F64_sub(d, base.F64_div(z, base.F64_add(base.F64_mul(S, y), float64(1))))
	if base.F64_gt(base.F64_abs(z), float64(1e-05)) != 0 {
		d = A
		goto m
	}
	U = Fn27922(m, base.F64_mul(A, float64(0.5)))
	a = m.M
	B = Fn27891(m, base.F64_mul(U, float64(1.016855026112798)))
	a = m.M
	C = base.F64_add(base.F64_add(B, B), float64(4.935239984568769))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(C, float64(6.283185307179586))), float64(-6.283185307179586)), C)
	goto e
k:
	Q = *(*float64)(unsafe.Add(a, uint32(b)+8))
	t = Q
	goto l
f:
	o = g + n
	goto g
h:
	q = o
	goto i
}
func Fn23139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, b, p, q, r, c, s, g, d, h, f, t, j, u, v, w int32
	var x, k, y, i, z, l, A, B, C, D, E, F, G int32
	var e, n int64
	_, _, _, _ = s, B, D, F
	o = m.G0
	b = o - 416
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < p {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if q == 0 {
		goto d
	}
	c = b + 24
	*(*int32)(unsafe.Add(a, uint32(c))) = 23897712
	s = Fn23272(m, b+28)
	a = m.M
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = b + 176
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23913396
	d = b + 312
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(h)
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = e
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(d))) = 23910404
	f = b + 376
	t = 17
	*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(t)
	j = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f))) = 23905156
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = 9357320
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn23635(m, d, b+8, l4)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Fn23654(m, v+752, c, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l3 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < x {
		goto c
	}
	k = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = Fn23308(m, b+392, l3, l4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if k < 0 {
		goto e
	}
	l = k >> 5
f:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l
	Fn23299(m, c, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn23309(m, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 24309368
	D = Fn23295(m, c, b+392, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn23827(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = b + 416
	return l2
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	Fn26696(m, l2)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto b
	}
a:
	return 0
e:
	l = y
	goto f
}
func Fn23495(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, l, h, d, b, n, o, e, p, q, r, f, s, t, u, i int32
	var g, j, v, w, x, y, k, z int32
	var A int64
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0 + 20
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	h = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if h != 0 {
		goto e
	}
	d = 9357320
f:
	b = Fn28022(m, d)
	a = m.M
	if b == 0 {
		goto g
	}
	Fn24939(m, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = Fn25472(m, b+1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	if e != 0 {
		goto h
	}
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if q == 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
d:
	return
b:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = A
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if u <= 0 {
		goto d
	}
	i = 0
	g = i
	j = i
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(v+g)))
	x = Fn23500(m, l0+4, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	k = j + 1
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k < z {
		g = g + 4
		j = k
		goto j
	}
	goto d
h:
	if b != 0 {
		goto k
	}
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(r+b))) = uint8(f)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if base.B2i32(s == f)^base.B2i32(t == f) != 0 {
		goto c
	}
	goto b
e:
	d = h
	goto f
g:
	Fn24939(m, 0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		goto i
	}
a:
	return
k:
	base.MemoryCopy(m, e, d, b)
	goto l
}
func Fn23571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, d, s, b, t, g, c, h, f, u, j, v, w, x, y, z int32
	var A, B, k, i, C, D, E, l, n, o, F, p, q, G, H, I int32
	var J, K, L int32
	var e int64
	_, _, _, _ = t, G, I, K
	r = m.G0
	d = r - 432
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l4)))
	if s <= 0 {
		goto d
	}
e:
	m.G0 = d + 432
	return l2
d:
	b = d - -64
	*(*int32)(unsafe.Add(a, uint32(b))) = 23897712
	t = Fn23272(m, b+4)
	a = m.M
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+148)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b + 152
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b))) = 23913396
	c = b + 288
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(h)
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23910404
	f = b + 352
	u = 17
	*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(u)
	j = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f))) = 23905156
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 9357320
	Fn23261(m, l1, c, l4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < w {
		goto b
	}
	Fn23654(m, l0+80, b, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < y {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 0
	z = Fn23298(m, b, l3, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if k < 0 {
		goto f
	}
	i = k >> 5
g:
	if i == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = C + i
	D = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if l < 0 {
		goto h
	}
	n = l >> 5
i:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = D + n
c:
	Fn23287(m, d, b+4)
	a = m.M
	o = 0
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if p < o {
		goto j
	}
	q = p >> 5
k:
	G = Fn26753(m, l2, d, o, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn26714(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	K = Fn23827(m, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		goto e
	}
a:
	return 0
f:
	i = B
	goto g
h:
	n = E
	goto i
j:
	q = F
	goto k
}
func Fn23594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, j, k, n, i, l, g, h, o, c, p, d, q, e int32
	_, _ = n, p
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == 0 {
		goto g
	}
	b = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	j = 48
	k = l2 + j
	if base.B2i32(uint32((b-j)&65535) <= 9)&base.B2i32(uint32(b) < uint32(k)) != 0 {
		goto c
	}
	n = base.B2i32(uint32(l2) < 11)
	if uint32(l2) < 11 {
		goto d
	}
	if uint32(b) < 97 {
		goto d
	}
	if uint32(b) < uint32(l2+87) {
		goto c
	}
d:
	if uint32(l2) < 11 {
		goto e
	}
	if uint32(b) < 65 {
		goto e
	}
	if uint32(b) < uint32(l2+55) {
		goto c
	}
e:
	d = f + 2
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = base.B2i32(d == q)
a:
	return e
g:
	d = f + 2
	goto b
c:
	i = f + 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l == i {
		goto h
	}
	g = 0
	h = f + 4
	if h == l {
		e = g
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if o != l1 {
		e = g
		goto a
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if base.B2i32(uint32((c-48)&65535) <= 9)&base.B2i32(uint32(c) < uint32(k)) != 0 {
		d = h
		goto b
	}
	p = base.B2i32(uint32(l2) < 11)
	if uint32(l2) < 11 {
		goto f
	}
	if uint32(c) < 97 {
		goto f
	}
	if uint32(c) < uint32(l2+87) {
		d = h
		goto b
	}
f:
	if uint32(l2) < 11 {
		e = g
		goto a
	}
	if uint32(c) < 65 {
		e = g
		goto a
	}
	if uint32(l2+55) <= uint32(c) {
		e = g
		goto a
	}
	d = h
	goto b
h:
	return 1
}
func Fn23643(m *base.Module, l0 int32) {
	a := m.M
	var e, d, h, i, j, c, f, k, l, n, o, p, q, g, r, s int32
	var t, u, v, w, x int32
	var b int64
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		goto b
	}
c:
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(c)
	b = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = 1
	Fn26696(m, l0+108)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn26696(m, l0+172)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn26696(m, l0+236)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn26696(m, l0+300)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+364)) = uint8(p)
	Fn26696(m, l0+372)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+452)) = 2
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+448)) = uint16(g)
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+440)) = uint8(r)
	*(*uint16)(unsafe.Add(a, uint32(l0)+436)) = uint16(g)
	Fn26696(m, l0+456)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn26696(m, l0+520)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn26696(m, l0+584)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn26696(m, l0+648)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+732)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+728)) = -1
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+720)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(l0)+712)) = 0
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.T0[i].(func(*base.Module, int32))(m, d)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto c
	}
a:
	return
}
func Fn23668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, b, i, c, j, k, l, n, o, p, y, e, z, d, A, B int32
	var C, D, q, E, F, G, H, f, I, r, g, s, t, J, u, K int32
	var L, h, v, N, O, P, Q, R, S, T, U, w int32
	var V, W int64
	_ = T
	x = m.G0
	b = x - 176
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == 0 {
		goto d
	}
	w = i
e:
	m.G0 = b + 176
	return w
d:
	c = b + 16
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j != 0 {
		goto f
	}
	n = -1
	o = int32(*(*int8)(unsafe.Add(a, uint32(l0)+10)))
	if o < 0 {
		e = n
		goto b
	}
	p = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if p < 0 {
		e = n
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[125])))
	e = y + p
b:
	z = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[126])))
	d = z
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d == 0 {
		goto h
	}
	A = Fn28022(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
i:
	V = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	Fn23669(m, b+24, b+8, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn23670(m, b+112, b+24, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	q = 4
	Fn23671(m, l1+q, b+112|q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	Fn24939(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = H
	W = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = W
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	Fn24939(m, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if 0 < r {
		goto j
	}
k:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if N != 0 {
		goto l
	}
m:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if Q != 0 {
		goto n
	}
c:
	T = Fn23438(m, b+36)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = l1
	goto e
f:
	k = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if k != 0 {
		goto o
	}
	l = 9357320
p:
	d = l
	goto g
o:
	l = k
	goto p
h:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto i
a:
	return 0
j:
	g = f
	s = r
	t = 0
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+120))
	u = *(*int32)(unsafe.Add(a, uint32(J+g)))
	if u != 0 {
		goto r
	}
	h = s
s:
	v = t + 1
	if v < h {
		g = g + 4
		s = h
		t = v
		goto q
	}
	goto k
r:
	Fn24939(m, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
	h = L
	goto s
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn25474(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto m
n:
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn25474(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn24047(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, n int64
	var d, o, p, e, q, r, f, s, t, u, v, g, w, x, y, z int32
	var h, A, B, C, D, b, i, j, c, E, F, G, H int32
	_, _ = o, q
	k = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = k
	d = 12
	o = Fn26722(m, l0+d, l1+d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 76
	q = Fn26722(m, l0+e, l1+e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(l1)+148))
	*(*int64)(unsafe.Add(a, uint32(l0)+148)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)+140))
	*(*int64)(unsafe.Add(a, uint32(l0)+140)) = n
	f = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if f != 0 {
		goto c
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+156)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if g != 0 {
		goto e
	}
f:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if h != 0 {
		goto g
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+164)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if b != 0 {
		goto i
	}
j:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = H
	*(*int32)(unsafe.Add(a, uint32(l1)+168)) = 0
	return l0
a:
	return 0
c:
	s = Fn26607(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn24939(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
e:
	w = Fn26607(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn24939(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
g:
	A = Fn26607(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn24939(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto h
i:
	i = b - 4
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != 0 {
		goto k
	}
b:
	Fn24939(m, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto j
k:
	c = j<<6 + b + -64
l:
	E = Fn26714(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if b != E {
		c = c + -64
		goto l
	}
	goto b
	goto b
}
func Fn24199(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var v, c, w, x, y, b, j, z, A, o, p, g, k, B, d, C int32
	var D, E, F, h, q, G, H, I, r, l, J, K, L, s, N, O int32
	var n, P, e, Q, R, S, T, i, t, U, V, W, u, X, Y, Z int32
	var aa, ab int32
	var f, ac, ad int64
	_, _ = N, aa
	v = m.G0
	c = v - 80
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < w {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if x == 0 {
		goto f
	}
	b = c + 8
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(j)
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(j)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b))) = 23910404
	Fn23633(m, b, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn23616(m, b, -20, 4, l5)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o < p {
		goto g
	}
	g = p
h:
	if g < 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn24170(m, X, 0, l2, Y+l3, l4, l5)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
e:
	aa = Fn23597(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	m.G0 = c + 80
	return
f:
	Fn24187(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto d
	}
a:
	return
g:
	g = o
	goto h
i:
	k = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = g - B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if C == 1 {
		goto j
	}
	if 15 < uint32(d) {
		h = k
		goto b
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+48))
	h = base.I32_wrap_i64(int64(uint64(ac)>>(uint(base.I64_extend_i32_u(d<<2))%64))) & 15
b:
	q = base.I32_extend8_s(h)
k:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn24170(m, G, base.I64_extend_i32_s(q), l2, H+l3, l4, l5)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = g + 1
	if r == 0 {
		goto e
	}
	l = r
l:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if J != 0 {
		goto m
	}
n:
	n = 0
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = l - P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if Q == 1 {
		goto o
	}
	if 15 < uint32(e) {
		i = n
		goto c
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+48))
	i = base.I32_wrap_i64(int64(uint64(ad)>>(uint(base.I64_extend_i32_u(e<<2))%64))) & 15
c:
	t = base.I32_extend8_s(i)
p:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn24170(m, U, base.I64_extend_i32_s(t), l2, V+l3, l4, l5)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	u = l + 1
	if u != 0 {
		l = u
		goto l
	}
	goto e
j:
	if d < 0 {
		h = k
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if D <= d {
		h = k
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+48))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+d))))
	q = base.I32_extend8_s(F)
	goto k
m:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = 32
	*(*uint16)(unsafe.Add(a, uint32(c)+78)) = uint16(L)
	s = 0
	N = Fn26711(m, l2, l3+K, s, c+78, s, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto n
o:
	if e < 0 {
		i = n
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if R <= e {
		i = n
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+48))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+e))))
	t = base.I32_extend8_s(T)
	goto p
}
func Fn24832(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, u, b, e, v, d, w, f, i, j, x, k, l, n, y, z int32
	var A, B, o, C, D, E, F, G, H, p, I, J, g, K, h, q int32
	var L, r, s, t, N, O int32
	var P int64
	_, _ = I, N
	c = 0
	u = m.G0
	b = u - 96
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24309316
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if d != 0 {
		goto b
	}
	l = c
	n = c
c:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	P = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Fn26754(m, b+24, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 38
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(z)
	A = Fn26695(m, b+24, b+88, 0, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = Fn26695(m, A, o, 0, -1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 35
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(E)
	F = Fn26695(m, C, b+88, 0, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if H != 0 {
		goto d
	}
	p = 83
e:
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(p)
	I = Fn26695(m, F, b+88, 0, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	g = b + 24
	K = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if h&2 != 0 {
		goto f
	}
	q = K
g:
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h < 0 {
		goto h
	}
	r = h >> 5
i:
	s = Fn26975(m, q, r)
	a = m.M
	if uint32(s) <= 1 {
		goto j
	}
	t = s
k:
	N = Fn26714(m, b+24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.G0 = b + 96
	return t
b:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if w == 0 {
		goto l
	}
	f = d + 2
	i = c
m:
	j = i + 1
	x = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if x != 0 {
		f = f + 2
		i = j
		goto m
	}
	k = j
n:
	l = d
	n = k
	goto c
l:
	k = c
	goto n
a:
	return 0
d:
	p = 76
	goto e
f:
	q = b + 30
	goto g
h:
	r = L
	goto i
j:
	t = 1
	goto k
}
func Fn25098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, q, b, r, d, s, k, e, t, u, v, w, x, c, y, z int32
	var l, A, B, g, C, D, n, h, E, i, F, o, G, p, H, I int32
	var J, K, j int32
	var L int64
	_, _ = H, J
	f = 0
	q = m.G0
	b = q - 160
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l5)))
	if r <= f {
		goto h
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < y {
		j = f
		goto d
	}
	if l2 < -1 {
		goto e
	}
	if l4 < 0 {
		goto e
	}
	if l3 == 0 {
		goto f
	}
	if l4 != 0 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	j = f
d:
	m.G0 = b + 160
	return j
h:
	if l0 == 0 {
		goto i
	}
	d = 3
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s != 944111087 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	if e == 0 {
		c = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if t != 944111087 {
		c = d
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if u != 2 {
		c = d
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if v != 0 {
		c = d
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if w != 0 {
		c = d
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if x == 0 {
		goto c
	}
	c = d
a:
	*(*int32)(unsafe.Add(a, uint32(l5))) = c
	goto c
i:
	c = 1
	goto a
f:
	if l2 < 0 {
		goto j
	}
	l = l2
k:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l1
	L = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn26716(m, b+96, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24309316
	g = Fn25096(m, l0, b+96, b+24, l5)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l5)))
	if D <= 0 {
		goto l
	}
	p = f
m:
	H = Fn26714(m, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	J = Fn26714(m, b+96)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	j = p
	goto d
j:
	z = Fn28022(m, l1)
	a = m.M
	l = z
	goto k
b:
	return 0
l:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	h = int32(*(*int16)(unsafe.Add(a, uint32(b)+28)))
	if h&17 != 0 {
		i = n
		goto g
	}
	if h&2 != 0 {
		i = g + 6
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+16))
	i = E
g:
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h < 0 {
		goto n
	}
	o = h >> 5
o:
	Fn26979(m, l3, l4, b+20, i, o, -1, l5)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	p = G
	goto m
n:
	o = F
	goto o
}
func Fn25296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, p, q, d, i, j, k, r, e, s, t, u, f, v, w, x int32
	var l, g, y, z, A, h, B, C, D, E, n, F, o, b, G int32
	c = l1
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c < 0 {
		goto f
	}
	if c != 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = int32(*(*int8)(unsafe.Add(a, uint32(l0)+24)))
	if 0 <= r {
		g = k
		goto b
	}
	e = k
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e <= s {
		o = -1
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+40))
	f = m.T0[u].(func(*base.Module, int32, int32) int32)(m, d, e-1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	if f < 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(f) < 65536 {
		goto j
	}
	l = -2
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x + l
	b = f
a:
	G = m.G0
	m.G0 = G + 32
	return b
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = o
	goto a
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g < y {
		goto l
	}
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(F)
	o = -1
	goto c
f:
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(c)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	e = i
	goto h
g:
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(c)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	g = j
	goto b
d:
	return 0
i:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	b = -1
	goto a
j:
	l = -1
	goto k
l:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+40))
	h = m.T0[A].(func(*base.Module, int32, int32) int32)(m, d, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	if h < 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(h) < 65536 {
		goto n
	}
	n = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E + n
	b = h
	goto a
m:
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D
	b = -1
	goto a
n:
	n = 1
	goto o
}
func Fn25456(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, u, v, w, x, h, i, y, d, j, z, A, B, C, e, k int32
	var D, l, n, E, F, o, G, f, p, H, I, b, g, q, J, r int32
	var K, s, t, L, N, O int32
	_, _, _ = w, E, N
	c = l1 + 92
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+68)))
	if u != 0 {
		goto c
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+96)))
	if h&1 != 0 {
		goto d
	}
	i = h & 30
e:
	*(*uint16)(unsafe.Add(a, uint32(l1)+96)) = uint16(i)
	y = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if 0 < y {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if 0 < f {
		goto h
	}
b:
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+68)) = uint8(L)
i:
	N = Fn26707(m, l0, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
c:
	Fn26696(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn26707(m, l0, c)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return
	}
a:
	return
d:
	i = 2
	goto e
f:
	d = 0
	j = 0
j:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	A = *(*int32)(unsafe.Add(a, uint32(z+d)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	C = *(*int32)(unsafe.Add(a, uint32(B+d)))
	e = A + C<<6
	k = 0
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if l < k {
		goto k
	}
	n = l >> 5
l:
	E = Fn26753(m, c, e, k, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = j + 1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if o < G {
		d = d + 4
		j = o
		goto j
	}
	goto g
k:
	n = D
	goto l
h:
	p = f<<2 - 4
	H = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	b = p + H
	g = I + p
	q = f + 1
m:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	r = J + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if r < K {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	s = 4
	t = q - 1
	if 2 <= uint32(t) {
		b = b - s
		g = g - s
		q = t
		goto m
	}
	goto b
	goto b
}
func Fn25580(m *base.Module) int32 {
	a := m.M
	var c, f, d, g, h, i, j, e, p, q, k, l, b, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, n, o int32
	var I int32
	_, _, _, _, _, _, _, _, _ = p, r, t, v, x, z, B, D, F
	c = *(*int32)(unsafe.Add(a, _consts[127]))
	if c != 0 {
		goto c
	}
d:
	n = 0
	*(*int32)(unsafe.Add(a, _consts[128])) = n
	*(*int32)(unsafe.Add(a, _consts[127])) = n
	o = *(*int32)(unsafe.Add(a, _consts[129]))
	if o != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, _consts[130])) = 0
	return 1
c:
	f = c - 4
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto b
	}
	g = c + d*36
	h = d & 7
	if h != 0 {
		goto g
	}
	l = g
h:
	if uint32((d-1)&1073741823) < 7 {
		goto b
	}
	b = l - 288
i:
	r = Fn25590(m, b+252)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn25590(m, b+216)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn25590(m, b+180)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn25590(m, b+144)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn25590(m, b+108)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn25590(m, b+72)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn25590(m, b+36)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn25590(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if b != c {
		b = b - 288
		goto i
	}
b:
	Fn24939(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
g:
	i = g
	j = h
j:
	e = i - 36
	p = Fn25590(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	k = j - 1
	if k != 0 {
		i = e
		j = k
		goto j
	}
	l = e
	goto h
a:
	return 0
e:
	Fn26438(m, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = 0
	goto f
}
func Fn25738(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, e, C, j, d, D, n, o, b, p, E, c, F, G, H, I int32
	var J, f, K, q, L, r, s, k, t, u, N, l, v, w, O, x int32
	var P, y, Q, g, z, A, B, h int32
	i = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(e) <= uint32(C) {
		h = i
	} else {
		j = e - 2
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
		d = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
		if d&64512 != 56320 {
			b = d
		} else {
			D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			if uint32(j) <= uint32(D) {
				b = d
			} else {
				n = e - 4
				o = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
				if o&64512 != 55296 {
					b = d
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n
					b = d + o<<10 - 56613888
				}
			}
		}
		if b&-1024 == 55296 {
			h = i
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(l0)))
			E = int32(*(*uint16)(unsafe.Add(a, uint32(p)+6)))
			if uint32(b) < uint32(E) {
				h = i
			} else {
				c = *(*int32)(unsafe.Add(a, uint32(p)+32))
				F = *(*int32)(unsafe.Add(a, uint32(c)+4))
				if uint32(b) <= 65535 {
					G = *(*int32)(unsafe.Add(a, uint32(c)))
					H = int32(*(*uint16)(unsafe.Add(a, uint32(G+int32(uint32(b)>>5)&134217726))))
					g = H + b&63
				} else {
					if uint32(b) <= 1114111 {
						I = *(*int32)(unsafe.Add(a, uint32(c)+16))
						if I <= b {
							J = *(*int32)(unsafe.Add(a, uint32(c)+12))
							g = J - 2
						} else {
							f = *(*int32)(unsafe.Add(a, uint32(c)))
							K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
							if K != 0 {
								q = 128
							} else {
								q = 2040
							}
							L = int32(*(*uint16)(unsafe.Add(a, uint32(f+b>>14<<1+q))))
							r = int32(*(*int16)(unsafe.Add(a, uint32(f+int32(uint32(b)>>8)&62+L<<1))))
							s = r & 65535
							k = int32(uint32(b) >> 4)
							t = k & 31
							if 0 <= r {
								u = 1
								N = int32(*(*uint16)(unsafe.Add(a, uint32(f+t<<(uint(u)%32)+s<<(uint(u)%32)))))
								y = N
							} else {
								l = 1
								v = 2
								w = f + s&32767<<(uint(l)%32) + k&24<<(uint(l)%32) + int32(uint32(t)>>(uint(v)%32))&6
								O = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
								x = k & 7 << (uint(l) % 32)
								P = int32(*(*uint16)(unsafe.Add(a, uint32(w+x)+2)))
								y = O<<(uint(x+v)%32)&196608 | P
							}
							g = y + b&15
						}
					} else {
						Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
						g = Q - 1
					}
				}
				z = 1
				A = int32(*(*uint16)(unsafe.Add(a, uint32(F+g<<(uint(z)%32)))))
				if 64511 < uint32(A) {
					B = int32(uint32(A) >> (uint(z) % 32))
				} else {
					B = 0
				}
				h = B
			}
		}
	}
	return h & 255
}
func Fn26073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, n, e, f, w, x, c, b, g, h, y, o, i, z, p, q int32
	var j, r, A, B, C, s, k, D, E, l, t, u, F, d, G, H int32
	var I int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	n = l0 + v<<4
	e = n + 496
	f = int32(*(*uint16)(unsafe.Add(a, uint32(n+502))))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if f < w {
		goto b
	}
	c = f * 48
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if g == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c <= o {
		goto d
	}
	i = Fn25473(m, g, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	p = i
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	q = c
	j = p
g:
	r = l0 + 4
	A = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	if r == A {
		goto h
	}
	s = q
	k = j
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+484)) = k
	D = base.I32_div_u_s(s, int32(24))
	*(*int32)(unsafe.Add(a, uint32(l0)+488)) = D
	E = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	l = E
	t = k
j:
	u = 1
	F = l + u
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(F)
	d = t + l*24
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = G
	H = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	return u
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	l = f
	t = x
	goto j
c:
	h = Fn25472(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	if h != 0 {
		p = h
		goto f
	}
	return 0
a:
	return 0
d:
	q = o
	j = g
	goto g
e:
	return 0
h:
	base.MemoryCopy(m, j, r, int32(480))
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	s = C
	k = B
	goto i
}
func Fn26267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, k, G, f, g, b, l, H, i, I, J, j, K, L, s, N int32
	var t, u, O, v, w, n, x, y, z, A, B, e, P, C, c, h int32
	var Q, o, R, S, D, p, T, U, E, q, F, V, r int32
	d = l1
	k = 0
	G = m.G0
	f = G - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, uint32(l0+d<<2)))
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	l = f + 12
	if 65536 <= b {
		goto h
	}
i:
	i = *(*int32)(unsafe.Add(a, uint32(g)+52))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+200)))
	switch I {
	case 0:
		goto j
	case 1:
		goto k
	default:
		B = -1
	}
l:
	e = B
c:
	if 0 < e {
		goto m
	}
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(d+l5))) = uint8(V)
	r = k
d:
	m.G0 = f + 16
	return r
a:
	y = *(*int32)(unsafe.Add(a, uint32(g)+224))
	if y == 0 {
		goto n
	}
	z = Fn26249(m, y, b, l, k)
	a = m.M
	A = z >> 31
	B = z ^ A - A
	goto l
h:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+201)))
	if H&1 == 0 {
		goto a
	}
	goto i
k:
	N = *(*int32)(unsafe.Add(a, uint32(g)+188))
	t = 2
	u = 1
	O = int32(*(*uint16)(unsafe.Add(a, uint32(i+b>>10<<(uint(u)%32)))))
	v = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(b)>>(uint(t)%32))&252+O<<(uint(t)%32))))
	w = b & 15
	n = int32(*(*uint16)(unsafe.Add(a, uint32(N+v<<5&2097120+w<<(uint(u)%32)))))
	if int32(uint32(v)>>(uint(w)%32))&65536 == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if uint32(n) < 256 {
		goto q
	}
	x = 2
r:
	e = x
	goto c
j:
	J = *(*int32)(unsafe.Add(a, uint32(g)+188))
	j = 1
	K = int32(*(*uint16)(unsafe.Add(a, uint32(i+b>>10<<(uint(j)%32)))))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(i+int32(uint32(b)>>3)&126+K<<(uint(j)%32)))))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(J+b&15<<(uint(j)%32)+L<<(uint(j)%32)))))
	if uint32(s&65535) < 3072 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = s & 255
	e = 1
	goto c
o:
	if uint32(b-57344) < 6400 {
		goto s
	}
	if 131071 < uint32(b-983040) {
		goto a
	}
s:
	if n == 0 {
		goto a
	}
	goto p
q:
	x = 1
	goto r
n:
	e = 0
	goto c
m:
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(d)
	if d == 0 {
		c = l2
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if P == d {
		c = l2
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(d)
	C = l2 + 1
	if uint32(d) < 16 {
		c = C
		goto b
	}
	if e != 1 {
		c = C
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l2)+1)) = uint8(d)
	c = l2 + 2
b:
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if e == 1 {
		goto t
	}
u:
	switch e - 1 {
	case 0:
		E = h
		q = c
		goto e
	case 1:
		D = h
		p = c
		goto f
	case 2:
		o = c
		goto g
	case 3:
		goto v
	default:
		F = c
	}
w:
	r = F - l2
	goto d
t:
	if h&(int32(224)<<(uint(e<<3-8)%32)) == 0 {
		r = k
		goto d
	}
	goto u
e:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(E)
	F = q + 1
	goto w
f:
	T = int32(uint32(D) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(T)
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = U
	q = p + 1
	goto e
g:
	R = int32(uint32(h) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	D = S
	p = o + 1
	goto f
v:
	Q = int32(uint32(h) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(Q)
	o = c + 1
	goto g
}
func Fn26524(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, r, c, f, s, k, g, l, n, t, u, v, w, x, d int32
	var y, z, e, h, A, B, C, o, D, i int32
	var p, q int64
	j = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == r {
		goto e
	}
f:
	d = Fn25472(m, 4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	q = int64(uint64(p) >> 32)
	if q == 0 {
		goto b
	}
	Fn24939(m, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = base.I32_wrap_i64(q)
	h = Fn25472(m, e+1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h == 0 {
		goto b
	}
	if e != 0 {
		goto g
	}
h:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(B+e))) = uint8(C)
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = o + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(D+o<<2))) = d
	i = d
c:
	return i
e:
	if b == 8 {
		goto i
	}
	c = b << 1
j:
	if c <= 0 {
		i = j
		goto c
	}
	f = Fn25472(m, c<<2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f == 0 {
		i = j
		goto c
	}
	if b <= 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b < k {
		goto k
	}
	g = k
l:
	if g < c {
		goto m
	}
	l = c
n:
	n = l << 2
	if n == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, f, t, n)
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if u != 0 {
		goto o
	}
p:
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto f
i:
	c = 32
	goto j
a:
	return 0
k:
	g = b
	goto l
m:
	l = g
	goto n
o:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn25474(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto p
g:
	base.MemoryCopy(m, h, base.I32_wrap_i64(p), e)
	goto h
}
func Fn26548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, q, f, g, b, h, i, r, c, s, j, k, t, d, e, u int32
	var v, w, l, n, x, y, o int32
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if p <= 0 {
		goto c
	}
d:
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if q <= 0 {
		goto e
	}
f:
	goto d
e:
	if 1114112 <= uint32(l1) {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f <= l1 {
		goto h
	}
i:
	n = Fn26549(m, l0, int32(uint32(l1)>>4))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 0 <= n {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
b:
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = 2
	*(*int32)(unsafe.Add(a, uint32(y+n<<(uint(o)%32)+l1&15<<(uint(o)%32)))) = l2
	goto b
h:
	g = 4
	b = f >> (uint(g) % 32)
	h = (l1 + 512) & 4193792
	i = int32(uint32(h) >> (uint(g) % 32))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r < i {
		goto l
	}
m:
	d = b
	e = b << 2
n:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+d+52))) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(v+e))) = w
	l = d + 1
	if l < i {
		d = l
		e = e + 4
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = h
	goto i
l:
	c = Fn25472(m, 278528)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = b << 2
	if k != 0 {
		goto o
	}
p:
	Fn25474(m, j)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 69632
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
		goto m
	}
a:
	return
o:
	base.MemoryCopy(m, c, j, k)
	goto p
}
func Fn26565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var B, aj, ak, al, d, am, C, an, D, E, e, ao, F, G, c, H int32
	var ap, aq, ar, I, k, J, K, L, l, N, f, as, n, at, O, o int32
	var p, P, g, q, r, Q, R, s, t, S, T, U, h, u, V, au int32
	var W, v, w, X, Y, x, Z, aa, ab, i, y, j, ac, z, ad, A int32
	var ae, av, aw, ax, b, ay, af, az, ag, ah, ai int32
	B = 0
	if l4 == B {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aj <= 0 {
		goto j
	}
	ai = B
k:
	return ai
i:
	return 0
j:
	if 3 < l1 {
		goto e
	}
	if l3 < 0 {
		goto e
	}
	if l2 != 0 {
		goto f
	}
	if l3 == 0 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	return 0
f:
	if uint32(l0) <= 1114111 {
		goto l
	}
m:
	d = 0
	if l4 == d {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < am {
		goto b
	}
	if d < l3 {
		goto n
	}
	if l3 == d {
		goto o
	}
	D = 15
p:
	E = D
q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = E
b:
	return d
r:
	e = *(*int32)(unsafe.Add(a, _consts[131]))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = e + ao
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G != 0 {
		goto s
	}
t:
	if l1 == 2 {
		goto u
	}
	aw = Fn26567(m, e, l0, l1, l2, l3&65535)
	a = m.M
	b = aw
c:
	if l4 == 0 {
		goto a
	}
	if b < 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ay {
		goto a
	}
	if b < l3 {
		goto v
	}
	if l3 == b {
		goto w
	}
	ag = 15
x:
	ah = ag
y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ah
a:
	ai = b
	goto k
l:
	ak = Fn26566(m, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto z
	}
	if ak != 0 {
		goto r
	}
	goto m
z:
	return 0
n:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+d))) = uint8(C)
	an = *(*int32)(unsafe.Add(a, uint32(l4)))
	if an == -124 {
		E = C
		goto q
	}
	goto b
o:
	D = -124
	goto p
A:
	ax = Fn26569(m, c, l0, l1, l2, l3&65535)
	a = m.M
	b = ax
	goto c
s:
	c = F + 4
	H = G
B:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(ap) <= uint32(l0) {
		goto C
	}
D:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	I = H - 1
	if I != 0 {
		c = c + ar
		H = I
		goto B
	}
	goto t
C:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(l0) <= uint32(aq) {
		goto A
	}
	goto D
u:
	k = l3 & 65535
	J = Fn26567(m, e, l0, 2, l2, k)
	a = m.M
	if J != 0 {
		b = J
		goto c
	}
	if l0 < 64976 {
		goto g
	}
	K = 30
	if uint32(l0) < 65008 {
		f = K
		goto d
	}
	if 1114111 < uint32(l0) {
		goto g
	}
	L = 65534
	if l0&L == L {
		f = K
		goto d
	}
g:
	l = Fn26108(m, l0)
	a = m.M
	if l == 18 {
		goto E
	}
	if 32 < uint32(l) {
		n = 8641315
		goto F
	}
	f = l
d:
	as = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[132])))
	n = as
F:
	if k != 0 {
		goto G
	}
	o = l2
	p = 0
H:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if P != 0 {
		goto I
	}
	h = o
	u = p
	V = 3
J:
	if u&65535 != 0 {
		goto K
	}
	v = h
	w = 0
L:
	if l0 != 0 {
		goto M
	}
	i = 4
N:
	if w&65535 == 0 {
		goto h
	}
	y = l0
	j = i
	ac = w
O:
	z = y & 15
	if uint32(z) < 10 {
		goto P
	}
	ad = z + 55
Q:
	*(*uint8)(unsafe.Add(a, uint32(j+(v-1)))) = uint8(ad)
	A = ac - 1
	ae = y >> 4
	if base.B2i32(ae == 0)&base.B2i32(j < 2) != 0 {
		goto R
	}
	if A&65535 != 0 {
		y = ae
		j = j - 1
		ac = A
		goto O
	}
R:
	if A&65535 == 0 {
		goto h
	}
	av = 62
	*(*uint8)(unsafe.Add(a, uint32(v+i))) = uint8(av)
h:
	b = (i + V) & 65535
	goto c
E:
	if l0&-1024 == 55296 {
		goto S
	}
	N = 32
T:
	f = N
	goto d
S:
	N = 31
	goto T
G:
	at = 60
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(at)
	O = 1
	o = l2 + O
	p = k - O
	goto H
I:
	g = o
	q = p
	r = 1
	Q = P
U:
	if q&65535 != 0 {
		goto V
	}
	s = g
	t = 0
W:
	S = 1
	T = r + S
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n+T&65535-S))))
	if U != 0 {
		g = s
		q = t
		r = T
		Q = U
		goto U
	}
	h = s
	u = t
	V = r + 3
	goto J
V:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Q)
	R = 1
	s = g + R
	t = q - R
	goto W
K:
	au = 45
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(au)
	W = 1
	v = h + W
	w = u - W
	goto L
M:
	X = 0
	Y = l0
X:
	x = X + 1
	Z = Y >> 4
	if Z != 0 {
		X = x
		Y = Z
		goto X
	}
	aa = 4
	if uint32(x) <= uint32(aa) {
		goto Y
	}
	ab = x
Z:
	i = ab
	goto N
Y:
	ab = aa
	goto Z
P:
	ad = z | 48
	goto Q
v:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+b))) = uint8(af)
	az = *(*int32)(unsafe.Add(a, uint32(l4)))
	if az == -124 {
		ah = af
		goto y
	}
	goto a
w:
	ag = -124
	goto x
}
func Fn26890(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, o, e, c, f, j, p, q, b, d, g, k, r, s, t, u int32
	var v, h, w, l, n int32
	i = 0
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o <= i {
		goto a
	}
	n = i
b:
	return n
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c&-268435456 == 1610612736 {
		goto c
	}
	if uint32(c) <= 268435455 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 17
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	n = l
	goto b
c:
	f = c & 268435455
	j = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if f < j {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b = q + (f-j)<<1
f:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if d&64512 != 56320 {
		goto g
	}
	if uint32(d) <= 57326 {
		goto h
	}
	if uint32(d) <= 57342 {
		goto i
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t | u<<16
	return b + 6
e:
	p = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b = p + f<<1
	goto f
g:
	g = 0
j:
	k = g + 2
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b+g))))
	if r != 0 {
		g = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = (k - 2) >> 1
	return b
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d & 1023
	return b + 2
i:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s | d<<16 + 537985024
	return b + 4
d:
	if c != 0 {
		goto k
	}
	h = 24327680
l:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	return h + 4
k:
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = v + c<<2
	goto l
}
func Fn26958(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, j, e, k, l, f, n, o, p, q, b, r, d, u, s int32
	var v, g, t, c int32
	if l1&63488 != 55296 {
		goto e
	}
	if l0 == 0 {
		goto f
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if l == 0 {
		goto g
	}
	f = l0 + 2
	if l1 == l {
		goto h
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if o != 0 {
		p = o
		goto b
	}
	return 0
a:
	return c
e:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if h == l1 {
		c = l0
		goto a
	}
	i = l0
	j = h
i:
	if j == 0 {
		goto j
	}
	e = i + 2
	k = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if k != l1 {
		i = e
		j = k
		goto i
	}
	c = e
	goto a
j:
	return 0
f:
	return 0
g:
	return 0
b:
	q = l1 & 56320
	b = l0
	r = p
	d = f
k:
	if l1 != r {
		goto c
	}
	if base.B2i32(q == 55296) == 0 {
		goto l
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b+4))))
	if s&64512 == 56320 {
		g = s
		goto d
	}
	c = b + 2
	goto a
h:
	if l1&56320 != 55296 {
		c = l0
		goto a
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if n&64512 != 56320 {
		c = l0
		goto a
	}
	p = n
	goto b
m:
	return 0
d:
	t = 2
	if g != 0 {
		b = b + t
		r = g
		d = d + t
		goto k
	}
	goto m
c:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b+4))))
	g = v
	goto d
l:
	if q != 56320 {
		goto n
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if u&64512 == 55296 {
		goto c
	}
	return d
n:
	return d
}
func Fn27018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, n, o, p, h, q, r, c, s, i, t, u, b, v, w, e int32
	var j, x, y, z, A, B, d, f, C int32
	var k, D, E, F, l int64
	g = 0
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < g {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < p {
		d = g
		goto b
	}
	if l2 != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+32))
	c = m.T0[r].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if i < t {
		d = i
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < u {
		goto f
	}
	b = Fn26993(m, l0, 64, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < w {
		d = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 24330568
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	k = -1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	D = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e + 32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if j <= x {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	z = *(*int32)(unsafe.Add(a, uint32(y)+40))
	F = m.T0[z].(func(*base.Module, int32) int64)(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = F
h:
	Fn26986(m, b, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	d = b
b:
	f = d
c:
	C = m.G0
	m.G0 = C + 32
	return f
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16
	f = 0
	goto c
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16
	f = 0
	goto c
g:
	E = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	l = E + base.I64_extend_i32_s(j)
	goto h
}
func Fn27275(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, r, s, t, j, u, f, v, g, e, k, l, w, c, n int32
	var h, i, x, o, y, d int32
	var p, z, A, B int64
	q = m.G0
	b = q - 32
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	r = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	t = *(*int32)(unsafe.Add(a, _consts[133]))
	j = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, 1, l0, b+8)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if 0 < j {
		goto e
	}
	if j != 0 {
		goto f
	}
	n = 9239479
g:
	h = n
c:
	i = 0
	Fn27228(m, l0, h, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if o == 0 {
		d = i
		goto b
	}
	m.T0[o].(func(*base.Module, int32, int32))(m, l0, b+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = i
b:
	m.G0 = b + 32
	return d
a:
	return 0
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f != 0 {
		goto h
	}
	c = Fn28044(m, 24)
	a = m.M
	if c == 0 {
		h = 8397351
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+508)) = 18308
	*(*int32)(unsafe.Add(a, uint32(l0)+504)) = 18309
	z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c
	d = 1
	goto b
h:
	v = Fn28022(m, f)
	a = m.M
	g = v + 1
	e = Fn28044(m, g)
	a = m.M
	if e == 0 {
		goto d
	}
	if g == 0 {
		goto d
	}
	base.MemoryCopy(m, e, f, g)
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = e
	if e == 0 {
		h = 8397351
		goto c
	}
	k = 1
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if l == 0 {
		d = k
		goto b
	}
	m.T0[l].(func(*base.Module, int32, int32))(m, l0, b+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = k
	goto b
f:
	n = 8924139
	goto g
}
func Fn27469(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, l, n, e, o, f, p, q, r, s, b, g, c, t, h int32
	var i, d int32
	if l0 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(k) < 16 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if n == 0 {
		goto a
	}
	return -18
d:
	return -25
e:
	return -1
f:
	return -2
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if o == 0 {
		goto g
	}
	if uint32(e) < 8 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if q == 0 {
		goto b
	}
	return -20
g:
	if e != 0 {
		goto i
	}
	f = -6
j:
	return f
i:
	f = -19
	goto j
h:
	return -6
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if r != 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if s != 0 {
		return -21
	}
k:
	b = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if b == 0 {
		goto l
	}
	if 16777215 < uint32(b) {
		goto m
	}
	g = -14
	c = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if uint32(c) < 8 {
		d = g
		goto c
	}
	if 2097152 < uint32(c) {
		goto n
	}
	if uint32(c) < uint32(b<<3) {
		d = g
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if t == 0 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if h == 0 {
		goto p
	}
	if 16777215 < uint32(h) {
		goto q
	}
	i = 0
r:
	d = i
c:
	return d
l:
	return -16
m:
	return -17
n:
	return -15
o:
	return -12
p:
	return -28
q:
	i = -29
	goto r
}
func Fn27498(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, i, j, k, l, n, o, p, e, z, q, A, r, B, s int32
	var C, t, D, u, E, v, F, w, x, G, y, g, h, f, d int32
	c = 0
	a = c
	i = c
	j = c
	k = c
	l = c
	n = c
	o = c
	p = c
	for {
		e = int32(*(*uint8)(unsafe.Add(b, uint32(l0+a))))
		z = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))))
		q = i | (e ^ z)
		A = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))))
		r = p | (e ^ A)
		B = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))))
		s = o | (e ^ B)
		C = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))))
		t = n | (e ^ C)
		D = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))))
		u = l | (e ^ D)
		E = int32(*(*uint8)(unsafe.Add(b, uint32(a+24425984 - -64))))
		v = k | (e ^ E)
		F = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))))
		w = j | (e ^ F)
		x = a + 1
		if x != 31 {
			a = x
			i = q
			j = w
			k = v
			l = u
			n = t
			o = s
			p = r
			continue
		}
		break
		break
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0+31))))
	y = 127
	g = G & y
	h = g ^ y
	f = 255
	d = 1
	return int32(uint32((r|h)&f-d|((h|s)&f-d|((h|t)&f-d|((u|(g^122))&f-d|((v|(g^5))&f-d|((g|w)&f-d|((g|q)&f-d)))))))>>8) & d
}
func Fn27534(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, c, D, o, p, E, q, r, d, h, s, F, G, H, i, t int32
	var u, e, j, v, I, J, K, k, w, L, f, N, l, g, x, n int32
	var y, z, b, O, A, B int32
	C = m.G0
	c = C - 16
	m.G0 = c
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+228))))
	if D == 0 {
		goto a
	}
b:
	if l2 != 0 {
		goto c
	}
d:
	m.G0 = c + 16
	return 0
a:
	o = l0 + 224
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	switch p - 167 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		r = p
	}
g:
	d = l0 + (r + 0)
	h = l0 + 229
	s = 1
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	H = F ^ G
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(H)
	i = 1
	t = s - i
	if t != 0 {
		d = d + i
		h = h + i
		s = t
		goto h
	}
	u = 128
i:
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(u)
	e = l0 + 167
	j = c + 15
	v = 1
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	K = I ^ J
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(K)
	k = 1
	w = v - k
	if w != 0 {
		e = e + k
		j = j + k
		v = w
		goto j
	}
	Fn27435(m, l0)
	a = m.M
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+228))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l0+224))) = 0
	goto b
f:
	Fn27435(m, l0)
	a = m.M
	q = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	r = q
	goto g
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+229))))
	u = E ^ -128
	goto i
c:
	f = l0 + 224
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	l = N
	g = 0
k:
	if l == 168 {
		goto l
	}
	n = l
m:
	y = 168 - n
	z = l2 - g
	if uint32(y) < uint32(z) {
		goto n
	}
	b = z
o:
	if b != 0 {
		goto p
	}
q:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	A = O + b
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	B = g + b
	if uint32(B) < uint32(l2) {
		l = A
		g = B
		goto k
	}
	goto d
l:
	Fn27435(m, l0)
	a = m.M
	x = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	n = x
	goto m
n:
	b = y
	goto o
p:
	base.MemoryCopy(m, l1+g, l0+n, b)
	goto q
}
func Fn27537(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, c, D, o, p, E, q, r, d, h, s, F, G, H, i, t int32
	var u, e, j, v, I, J, K, k, w, L, f, N, l, g, x, n int32
	var y, z, b, O, A, B int32
	C = m.G0
	c = C - 16
	m.G0 = c
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+228))))
	if D == 0 {
		goto a
	}
b:
	if l2 != 0 {
		goto c
	}
d:
	m.G0 = c + 16
	return 0
a:
	o = l0 + 224
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	switch p - 135 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		r = p
	}
g:
	d = l0 + (r + 0)
	h = l0 + 229
	s = 1
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	H = F ^ G
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(H)
	i = 1
	t = s - i
	if t != 0 {
		d = d + i
		h = h + i
		s = t
		goto h
	}
	u = 128
i:
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(u)
	e = l0 + 135
	j = c + 15
	v = 1
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	K = I ^ J
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(K)
	k = 1
	w = v - k
	if w != 0 {
		e = e + k
		j = j + k
		v = w
		goto j
	}
	Fn27435(m, l0)
	a = m.M
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+228))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l0+224))) = 0
	goto b
f:
	Fn27435(m, l0)
	a = m.M
	q = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	r = q
	goto g
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+229))))
	u = E ^ -128
	goto i
c:
	f = l0 + 224
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	l = N
	g = 0
k:
	if l == 136 {
		goto l
	}
	n = l
m:
	y = 136 - n
	z = l2 - g
	if uint32(y) < uint32(z) {
		goto n
	}
	b = z
o:
	if b != 0 {
		goto p
	}
q:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	A = O + b
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	B = g + b
	if uint32(B) < uint32(l2) {
		l = A
		g = B
		goto k
	}
	goto d
l:
	Fn27435(m, l0)
	a = m.M
	x = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	n = x
	goto m
n:
	b = y
	goto o
p:
	base.MemoryCopy(m, l1+g, l0+n, b)
	goto q
}
func Fn27538(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, c, D, o, p, E, q, r, d, h, s, F, G, H, i, t int32
	var u, e, j, v, I, J, K, k, w, L, f, N, l, g, x, n int32
	var y, z, b, O, A, B int32
	C = m.G0
	c = C - 16
	m.G0 = c
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+228))))
	if D == 0 {
		goto a
	}
b:
	if l2 != 0 {
		goto c
	}
d:
	m.G0 = c + 16
	return 0
a:
	o = l0 + 224
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	switch p - 167 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		r = p
	}
g:
	d = l0 + (r + 0)
	h = l0 + 229
	s = 1
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	H = F ^ G
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(H)
	i = 1
	t = s - i
	if t != 0 {
		d = d + i
		h = h + i
		s = t
		goto h
	}
	u = 128
i:
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(u)
	e = l0 + 167
	j = c + 15
	v = 1
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	K = I ^ J
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(K)
	k = 1
	w = v - k
	if w != 0 {
		e = e + k
		j = j + k
		v = w
		goto j
	}
	Fn27438(m, l0)
	a = m.M
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+228))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l0+224))) = 0
	goto b
f:
	Fn27438(m, l0)
	a = m.M
	q = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	r = q
	goto g
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+229))))
	u = E ^ -128
	goto i
c:
	f = l0 + 224
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	l = N
	g = 0
k:
	if l == 168 {
		goto l
	}
	n = l
m:
	y = 168 - n
	z = l2 - g
	if uint32(y) < uint32(z) {
		goto n
	}
	b = z
o:
	if b != 0 {
		goto p
	}
q:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	A = O + b
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	B = g + b
	if uint32(B) < uint32(l2) {
		l = A
		g = B
		goto k
	}
	goto d
l:
	Fn27438(m, l0)
	a = m.M
	x = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	n = x
	goto m
n:
	b = y
	goto o
p:
	base.MemoryCopy(m, l1+g, l0+n, b)
	goto q
}
func Fn27539(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, c, D, o, p, E, q, r, d, h, s, F, G, H, i, t int32
	var u, e, j, v, I, J, K, k, w, L, f, N, l, g, x, n int32
	var y, z, b, O, A, B int32
	C = m.G0
	c = C - 16
	m.G0 = c
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+228))))
	if D == 0 {
		goto a
	}
b:
	if l2 != 0 {
		goto c
	}
d:
	m.G0 = c + 16
	return 0
a:
	o = l0 + 224
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	switch p - 135 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		r = p
	}
g:
	d = l0 + (r + 0)
	h = l0 + 229
	s = 1
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	H = F ^ G
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(H)
	i = 1
	t = s - i
	if t != 0 {
		d = d + i
		h = h + i
		s = t
		goto h
	}
	u = 128
i:
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(u)
	e = l0 + 135
	j = c + 15
	v = 1
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	K = I ^ J
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(K)
	k = 1
	w = v - k
	if w != 0 {
		e = e + k
		j = j + k
		v = w
		goto j
	}
	Fn27438(m, l0)
	a = m.M
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+228))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l0+224))) = 0
	goto b
f:
	Fn27438(m, l0)
	a = m.M
	q = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	r = q
	goto g
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+229))))
	u = E ^ -128
	goto i
c:
	f = l0 + 224
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	l = N
	g = 0
k:
	if l == 136 {
		goto l
	}
	n = l
m:
	y = 136 - n
	z = l2 - g
	if uint32(y) < uint32(z) {
		goto n
	}
	b = z
o:
	if b != 0 {
		goto p
	}
q:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	A = O + b
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	B = g + b
	if uint32(B) < uint32(l2) {
		l = A
		g = B
		goto k
	}
	goto d
l:
	Fn27438(m, l0)
	a = m.M
	x = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	n = x
	goto m
n:
	b = y
	goto o
p:
	base.MemoryCopy(m, l1+g, l0+n, b)
	goto q
}
func Fn27676(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64 {
	a := m.M
	var q, b, e, i, j, k, r, s, t, f, l, n, o, u, v, g int32
	var h, w, x int32
	var y, z, A, c, B, C, p, d int64
	q = m.G0
	b = q - 16
	m.G0 = b
	y = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if base.I32_wrap_i64(int64(uint64(y)>>(uint(base.I64_extend_i32_u(l3))%64)))&1 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto d
	}
	A = m.T0[j].(func(*base.Module, int32, int32, int32, int64, int32) int64)(m, k, i, l1, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = A
e:
	if 0 <= c {
		d = c
		goto a
	}
	switch l3 - 4 {
	case 0, 10:
		d = c
		goto a
	default:
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if t&16 == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		goto g
	}
	C = m.T0[n].(func(*base.Module, int32, int32, int32, int64, int32) int64)(m, o, l, b+8, 8, 4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	p = C
h:
	if 0 <= p {
		goto i
	}
j:
	g = l0 + 12
	if g != 0 {
		goto k
	}
l:
	d = c
a:
	m.G0 = b + 16
	return d
c:
	e = l0 + 12
	if e != 0 {
		goto m
	}
n:
	d = -1
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 28
	goto n
d:
	z = m.T0[j].(func(*base.Module, int32, int32, int64, int32) int64)(m, i, l1, l2, l3)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = z
		goto e
	}
b:
	return 0
i:
	h = l0 + 12
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		goto o
	}
p:
	d = c
	goto a
f:
	f = l0 + 12
	if f != 0 {
		goto q
	}
r:
	goto j
q:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 28
	goto r
g:
	B = m.T0[n].(func(*base.Module, int32, int32, int64, int32) int64)(m, l, b+8, 8, 4)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	p = B
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 20
	goto l
o:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	goto p
}
func Fn27774(m *base.Module, l0 int32) int32 {
	a := m.M
	var U, V, b, W, n, o, p, X, c, j, q, Y, f, Z, r, s int32
	var aa, ab, ac, t, u int32
	var d, e, v, g, w, x, k, y, z, A, h, B, C, D, E, F int64
	var G, ad, ae, H, af, ag, I, J, K, l, L, N, O, P, Q, R int64
	var S, T, i int64
	U = 0
	d = 0
	V = m.G0
	b = V - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(U)
	W = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 999999999 < uint32(n) {
		u = 28
		goto d
	}
	e = *(*int64)(unsafe.Add(a, uint32(l0)))
	if e < 0 {
		i = d
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	p = b + 20
	X = m.G0
	c = X - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if e|int64(-9223372036854775807-1) == 0 {
		goto b
	}
	if uint64(e) < 2 {
		goto c
	}
	j = 16
	q = c + j
	Y = m.G0
	f = Y - j
	m.G0 = f
	Z = m.G0
	r = Z - j
	m.G0 = r
	v = 3087900671
	g = 3671234140
e:
	if 4294967295 < uint64(g) {
		goto f
	}
	k = g
g:
	y = -4 - k*-1266874889709551616
	z = 4000000000
	A = base.I64_div_u_s(y, z)
	h = A
	B = y - A*z
h:
	if 4294967295 < uint64(h) {
		goto i
	}
	E = h
j:
	F = E + k<<32
	*(*int64)(unsafe.Add(a, uint32(f))) = F
	G = 9223372036
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = G
	s = 16
	m.G0 = r + s
	*(*int64)(unsafe.Add(a, uint32(q))) = F
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = G
	m.G0 = f + s
	ad = *(*int64)(unsafe.Add(a, uint32(c)+24))
	ae = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(ad == 0)&base.B2i32(uint64(ae) < uint64(e)) != 0 {
		goto b
	}
c:
	H = 0
	Fn28054(m, c, 1000000000, H, e, H)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	m.G0 = c + 48
	I = -1
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	J = 0
	K = *(*int64)(unsafe.Add(a, uint32(b)+8))
	l = J - K&1
	if aa|base.B2i32(l^K != J) != 0 {
		i = I
		goto a
	}
	if l < 0 {
		i = I
		goto a
	}
	L = -1
	N = *(*int64)(unsafe.Add(a, uint32(b)))
	O = N + base.I64_extend_i32_u(n)
	P = 0
	Q = base.I64_extend_i32_u(base.B2i32(uint64(O) < uint64(N))) + l
	R = P - Q&1
	if R < P {
		goto k
	}
	S = O
l:
	if R^Q != 0 {
		goto m
	}
	T = S
n:
	i = T
a:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	ab = Fn27786(m, b - -64, b+24, 1, b+60)
	a = m.M
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	if (ab|ac)&65535 != 0 {
		goto o
	}
	t = 0
p:
	u = t
d:
	m.G0 = b + 112
	return u
b:
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	goto c
f:
	w = g - 1
	x = v + 4000000000
	if uint64(x) < 4294967296 {
		v = x
		g = w
		goto e
	}
	k = w
	goto g
i:
	C = h - 1
	D = B + 4000000000
	if uint64(D) < 4294967296 {
		h = C
		B = D
		goto h
	}
	E = C
	goto j
k:
	S = L
	goto l
m:
	T = L
	goto n
o:
	t = 58
	goto p
}
func Fn27846(m *base.Module, l0 int32) {
	a := m.M
	var d, c, j, k, t, u, e, f, v, w, l, n, o, p, g, q int32
	var h, i, r, b, s int32
	d = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = c & 128
	k = c & 15
	if k == d {
		h = d
		i = d
		goto a
	}
	t = 25711912
	u = *(*int32)(unsafe.Add(a, _consts[141]))
	if u != t {
		goto e
	}
f:
	w = *(*int32)(unsafe.Add(a, _consts[150]))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w != l&1073741823 {
		goto b
	}
	if c&3 != 1 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n - 1
	return
b:
	return
a:
	r = l0 + 4
g:
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if b == b {
		goto h
	}
	s = b
i:
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if b != b {
		goto g
	}
	if k == 0 {
		goto d
	}
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = 0
d:
	goto b
e:
	e = 25711912
	*(*int32)(unsafe.Add(a, _consts[141])) = e
	*(*int32)(unsafe.Add(a, _consts[142])) = 0
	f = 8388608
	*(*int32)(unsafe.Add(a, _consts[143])) = f
	*(*int32)(unsafe.Add(a, _consts[144])) = f
	v = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, _consts[146])) = v
	*(*int32)(unsafe.Add(a, _consts[147])) = f
	*(*int32)(unsafe.Add(a, _consts[148])) = e
	*(*int32)(unsafe.Add(a, _consts[149])) = e
	goto f
c:
	if j != 0 {
		goto j
	}
k:
	o = l << 1 & (c << 29) >> 31 & 2147483647
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	q = 25711912
	if g == 25711984 {
		h = o
		i = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g-4))) = p
	h = o
	i = q
	goto a
j:
	*(*int32)(unsafe.Add(a, _consts[151])) = l0 + 16
	goto k
h:
	s = h
	goto i
}
