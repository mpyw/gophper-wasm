//go:build !arm64 && !amd64

package p155

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p154"
	"math"
	"unsafe"
)

func Fn194(m *base.Module, l0 int32, l1 int32) {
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
	N = Fn9553(m, f, b+12, v)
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
	R = Fn9553(m, g, b+8, w)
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
	V = Fn9553(m, h, b+4, x)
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
	Fn9530(m, A, z, B, B, y)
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
	k = Fn88(m, Y)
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
	l = 9367408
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
	Fn343(m, n, 0)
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
	Fn9529(m, 2, 3)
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
	Fn151(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto r
n:
	D = 9367344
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
func Fn220(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, t, g, u, v, h, i, j, k, w, x, d, y, l, z int32
	var n, o, c, A, B, b, p, C, D, q, E, r, F, G, H, I int32
	var J, s int32
	var K, L, N, O int64
	e = 0
	f = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != f {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 7 {
		goto e
	}
	h = 9
	i = 6
	j = 1
	k = l0 + 48
f:
	Fn9530(m, h, j, 0, i, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	return
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn217(m, x-16, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if l != 0 {
		goto g
	}
h:
	return
d:
	g = 1
	Fn9529(m, g, g)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		h = f
		i = e
		j = e
		k = 0
		goto f
	}
c:
	return
g:
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = e
	o = l
	c = z
i:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if A&4 != 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b = B
	p = c + 24
k:
	if b == 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C {
	case 0, 10:
		goto a
	default:
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch D - 1 {
	case 0:
		goto l
	default:
	case 3:
		goto m
	case 5:
		goto n
	case 10:
		goto o
	}
b:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn164(m, I, b, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
a:
	s = o - 1
	if s != 0 {
		n = b
		o = s
		c = p
		goto i
	}
	goto h
j:
	b = n
	p = c + 16
	goto k
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if H == 1937334628 {
		goto a
	}
	goto b
n:
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b+20))))
	if F^1702260329|(G^29810) != 0 {
		goto b
	}
	goto a
l:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	r = E - 100
	if 21 < uint32(r) {
		goto b
	}
	if int32(1)<<(uint(r)%32)&2130485 == 0 {
		goto b
	}
	goto a
o:
	K = *(*int64)(unsafe.Add(a, uint32(b)+16))
	q = b + 19
	L = *(*int64)(unsafe.Add(a, uint32(q)))
	if K^8247343671183434084|(L^7453010373645655909) == 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+16))
	O = *(*int64)(unsafe.Add(a, uint32(q)))
	if N^8247343671317328486|(O^7453010373645655917) != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn529(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = Fn11650(m, l0)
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
	h = Fn16134(m, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if h == 0 {
		goto g
	}
	c = Fn14198(m, 23566812)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
i:
	Fn14113(m, h)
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
	Fn9443(m, b)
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
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8986606, 276, 9122144)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 11, 109, l, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = 0
	goto e
l:
	Fn14113(m, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn17021(m, l1, c, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn17050(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = K
	goto e
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn14113(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = Fn16151(m, h)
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
	Fn17050(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto i
m:
	F = Fn17022(m, c, 4096, k)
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
	Fn446(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	Fn8929(m, 0, 2, 9240827, e)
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
	Fn9443(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = g
	goto b
o:
	Fn28045(m, b)
	a = m.M
	d = g
	goto b
k:
	Fn28045(m, b)
	a = m.M
	goto c
}
func Fn580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, b, f, p, e, q, r, j, s, t, u, v, w, k, x, y int32
	var l, z, n, h, A, i, B, c, C, D, g int32
	var o, E, F, G, H int64
	d = m.G0
	b = d + -64
	m.G0 = b
	if l3 != 0 {
		goto c
	}
	f = 8994522
d:
	if l4 != 0 {
		goto e
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	q = Fn9632(m, l2, e, e, e, d+-24, d+-4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if w == 0 {
		goto g
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if y == 25639048 {
		goto i
	}
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if h != 0 {
		goto k
	}
l:
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if i != 0 {
		goto m
	}
n:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if l3 != 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = D
	G = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
p:
	g = 0
b:
	m.G0 = b - -64
	return g
c:
	f = 8994483
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn9221(m, l0, 0, 2, 1, 41, 8531851, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		g = -1
		goto b
	}
a:
	return 0
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if j != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	Fn11880(m, 8725808, d+-48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = -1
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	Fn11880(m, 8579467, d+-32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9443(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = -1
	goto b
g:
	k = Fn9498(m, 1, 44)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+100)) = k
	goto h
i:
	l = Fn9474(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	base.MemoryCopy(m, l, n, int32(156))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	goto j
k:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = A + 1
	goto l
m:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
	goto n
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	E = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = F
	goto p
}
func Fn613(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[0]))))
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
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[0]))))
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
	j = int32(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[0]))))
	a = e + j
	goto a
}
func Fn657(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	r = Fn9559(m, q, 1)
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
	Fn9535(m, 1, 4, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	u = b + 16
	v = l2
i:
	Fn11805(m, u)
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
	t = Fn9559(m, b, 2)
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
	Fn9535(m, 2, 4, b)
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
	c = Fn645(m, k, 1)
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
	Fn651(m, c, n, l0, h, h, h, h)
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
	Fn11805(m, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var c, t, u, v, w, x, y, z, j, A, B, f, b, k, l, g int32
	var C, D, n, d, e, E, F, G, H, I, h, J, K, o, L, p int32
	var N, q, O, i, r, s int32
	if l0 != 0 {
		goto e
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if y&64 == 0 {
		goto f
	}
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if j == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = B
	b = l4
	k = j
i:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if l != 6 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	n = D
	d = 0
k:
	e = Fn645(m, n, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if e == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = F + 1
	G = Fn692(m, e, b, l2, l3, l5, l6, l7)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = I - 1
	h = G
m:
	if d == 0 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if J&64 != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	o = K - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto b
	}
	Fn9443(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p&64 != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	q = N - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto c
	}
	if p&128 != 0 {
		goto n
	}
	Fn9443(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	if h == 0 {
		goto d
	}
	i = h
o:
	r = k - 1
	if r != 0 {
		f = f + (A<<1&8 ^ 24)
		b = i
		k = r
		goto i
	}
	s = i
p:
	return s
d:
	s = 0
	goto p
e:
	c = Fn645(m, l0, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u + 1
	v = Fn692(m, c, l4, l2, l3, l5, l6, l7)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(c)+24))
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = x - 1
		return v
	}
a:
	return 0
f:
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = z + 1
	goto g
h:
	return l4
j:
	if l == 0 {
		goto q
	}
	g = Fn11650(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g != 0 {
		n = g
		d = g
		goto k
	}
	return b
q:
	i = b
	goto o
l:
	h = 0
	goto m
n:
	Fn28045(m, b)
	a = m.M
	goto c
}
func Fn1103(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, b, R, S, T, i, s, U, V, W, t, u, c, v, w, d int32
	var e, x, y, j, X, z, A, Y, B, Z, f, p, C, D, E, g int32
	var h, k, F, G, H, I, aa, ab, q, l, ac, J, K, ad, ae, L int32
	var af, ag, ah, N, n, r, O, ai, aj, o, ak, al, am, P, an, ao int32
	var ap, aq, ar, as int32
	Q = m.G0
	b = Q - 48
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 40
	S = Fn9565(m, R, 8532585, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if s == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+40))
	if u != 0 {
		goto i
	}
	c = 9357320
j:
	v = 0
	if c == v {
		goto k
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if w == 0 {
		goto l
	}
	d = c
	e = w
	x = v
m:
	y = d + 1
	if 0 <= base.I32_extend8_s(e) {
		f = y
		goto d
	}
	j = -1
	X = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if -65 < X {
		g = j
		goto c
	}
	z = d + 2
	A = 224
	if e&A != A {
		f = z
		goto d
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if -65 < Y {
		g = j
		goto c
	}
	B = 240
	if e&B == B {
		goto n
	}
	f = d + 3
d:
	p = x + 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if C != 0 {
		d = f
		e = C
		x = p
		goto m
	}
	D = 0
	if D < p {
		goto o
	}
	E = D
p:
	g = E
c:
	h = g
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+40))
	F = 0
	if base.B2i32(F <= k)&base.B2i32(k <= h) == F {
		goto q
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if 0 <= q {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(i-12)))
	if l != 0 {
		goto r
	}
s:
	if l != 0 {
		goto t
	}
u:
	K = 9909848
v:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	Fn1206(m, 1, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 48
	return
a:
	return
h:
	U = *(*int32)(unsafe.Add(a, uint32(i)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	Fn11878(m, 0, 9036108, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
i:
	c = u
	goto j
k:
	h = -1
	goto e
l:
	h = 0
	goto e
n:
	if e&248 != 240 {
		g = j
		goto c
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	if -65 < Z {
		g = j
		goto c
	}
	f = d + 4
	goto d
o:
	E = p
	goto p
q:
	G = *(*int32)(unsafe.Add(a, uint32(i-12)))
	if G != 0 {
		goto w
	}
x:
	I = 9909848
y:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(I)+9)))
	Fn1206(m, 1, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
w:
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if H != 0 {
		I = H
		goto y
	}
	goto x
f:
	L = 0
	if k == L {
		goto z
	}
	af = Fn12708(m, c, 0, k)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+40))
	N = af
	n = ah
A:
	if n < h {
		goto B
	}
	o = L
C:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+44))
	al = Fn12703(m, N, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	P = Fn12703(m, al, o)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn12540(m, t, P)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if o != 0 {
		goto D
	}
g:
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	m.T0[ar].(func(*base.Module, int32))(m, P)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
r:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if ac == 2 {
		goto f
	}
	goto s
t:
	J = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if J != 0 {
		K = J
		goto v
	}
	goto u
z:
	N = 0
	n = 0
	goto A
B:
	r = h - n
	if uint32(q) < uint32(r) {
		goto E
	}
	O = r
F:
	ai = Fn12708(m, c, O+n, r)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	o = ai
	goto C
E:
	O = q
	goto F
D:
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	m.T0[ap].(func(*base.Module, int32))(m, o)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn1151(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn9547(m, h, s)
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
	Fn9530(m, v, w, 0, x, u)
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
	D = Fn12297(m, C, k)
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
	Fn1511(m, G, l1, j)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto a
j:
	r = 1
	Fn9529(m, r, r)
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
	Fn11878(m, 0, 9036108, f)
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
	Fn11878(m, N, 9225340, N)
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
	ad = Fn1089(m, g, k)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if ad == 0 {
		goto h
	}
	Fn1511(m, b, l1, j)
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
func Fn1695(m *base.Module, l0 int32) int32 {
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
	Fn1691(m, v, l0, 2, 8850379, v)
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
	Fn1691(m, t, l0, 2, 8713682, t)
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
func Fn1709(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var c, A, b float64
	var B, C, j, D, E, d, k, F, l, G, e, n, o, f, p, q int32
	var r, s, H, g, t, u, h, v, w, x, y, I, J, i, z, K int32
	var L float32
	c = float64(0)
	switch l1 - 1 {
	case 0:
		goto b
	default:
		b = c
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 7:
		goto g
	case 8:
		goto h
	case 9:
		goto i
	case 10:
		goto j
	case 11:
		goto k
	}
a:
	return b
k:
	A = *(*float64)(unsafe.Add(a, uint32(l0)))
	b = A
	goto a
j:
	L = *(*float32)(unsafe.Add(a, uint32(l0)))
	return base.F64_promote_f32(L)
h:
	if l2 != 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	return base.F64_convert_i32_u(K)
g:
	y = 0
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.B2i32(l2 != y)))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.B2i32(l2 == y)))))
	return base.F64_convert_i32_s(base.I32_extend16_s(I | J<<8))
i:
	if l2 == 0 {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = 8
	u = int32(uint32((g^base.I32_rotr(g, int32(16)))&-16711936)>>(uint(t)%32)) ^ base.I32_rotr(g, t)
	if u == 0 {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = 8
	w = u
	x = int32(uint32((h^base.I32_rotr(h, int32(16)))&-16711936)>>(uint(v)%32)) ^ base.I32_rotr(h, v)
n:
	return base.F64_div(base.F64_convert_i32_u(x), base.F64_convert_i32_s(w))
e:
	if l2 == 0 {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = 8
	o = int32(uint32((e^base.I32_rotr(e, int32(16)))&-16711936)>>(uint(n)%32)) ^ base.I32_rotr(e, n)
	if o == 0 {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = 8
	q = o
	r = int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(p)%32)) ^ base.I32_rotr(f, p)
p:
	return base.F64_div(base.F64_convert_i32_u(r), base.F64_convert_i32_u(q))
d:
	if l2 != 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	return base.F64_convert_i32_u(F)
c:
	j = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.B2i32(l2 != j)))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.B2i32(l2 == j)))))
	return base.F64_convert_i32_u(D | E<<8)
b:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	return base.F64_convert_i32_u(C)
f:
	B = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	return base.F64_convert_i32_s(B)
q:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = 8
	return base.F64_convert_i32_u(int32(uint32((d^base.I32_rotr(d, int32(16)))&-16711936)>>(uint(k)%32)) ^ base.I32_rotr(d, k))
o:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l == 0 {
		b = c
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = l
	r = G
	goto p
m:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s == 0 {
		b = c
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = s
	x = H
	goto n
l:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = 8
	return base.F64_convert_i32_u(int32(uint32((i^base.I32_rotr(i, int32(16)))&-16711936)>>(uint(z)%32)) ^ base.I32_rotr(i, z))
}
func Fn1816(m *base.Module, l0 int32, l1 int32) {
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
	Fn8929(m, 0, 2, 8960233, b)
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
	Fn9530(m, k, j, 0, i, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
g:
	r = 1
	Fn9529(m, r, 3)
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
	Fn1815(m, o, 0, f, l1, g)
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
	F = Fn9553(m, e, b+12, u)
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
	A = Fn9550(m, z, y)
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
	Fn1815(m, o, q, c, l1, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1854(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s int32
	c = m.G0
	b = c - 192
	m.G0 = b
	Fn7601(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 8930257
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 8447827
	Fn7603(m, 2, b+176)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 9239195
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 8671771
	Fn7603(m, 2, b+160)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 8930257
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 8447572
	Fn7603(m, 2, b+144)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 8930257
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 8447481
	Fn7603(m, 2, b+128)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 8930257
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 8447788
	Fn7603(m, 2, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 8994835
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8671732
	Fn7603(m, 2, b+96)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 8930257
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8447776
	Fn7603(m, 2, b+80)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9163764
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8671717
	Fn7603(m, 2, b - -64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8930257
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8447664
	Fn7603(m, 2, b+48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8930257
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8447689
	Fn7603(m, 2, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8930257
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8447665
	Fn7603(m, 2, b+16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8930257
	*(*int32)(unsafe.Add(a, uint32(b))) = 8447589
	Fn7603(m, 2, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn7604(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn9033(m, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = b + 192
		return
	}
a:
	return
}
func Fn1920(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 8 {
		goto h
	}
	k = c
i:
	if k != 0 {
		goto j
	}
	Fn9530(m, 9, 1, 0, 18, e)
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
	Fn9529(m, p, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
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
	W = Fn9553(m, n, b+8, 3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto f
	}
	x = 0
	Fn9530(m, 9, 3, x, x, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
j:
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn9530(m, 3, 1, S+16, 0, e)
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
	P = Fn9553(m, l, b+12, 2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto e
	}
	w = 0
	Fn9530(m, 9, 2, w, w, l)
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
	K = *(*int32)(unsafe.Add(a, _consts[2]))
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
	aa = Fn9553(m, o, b+z, z)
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
	Fn2120(m, af, ag, ah, B)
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
	Fn9530(m, 9, 4, A, A, o)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1928(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 8 {
		goto h
	}
	k = c
i:
	if k != 0 {
		goto j
	}
	Fn9530(m, 9, 1, 0, 18, e)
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
	Fn9529(m, p, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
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
	W = Fn9553(m, n, b+8, 3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto f
	}
	x = 0
	Fn9530(m, 9, 3, x, x, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
j:
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn9530(m, 3, 1, S+16, 0, e)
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
	P = Fn9553(m, l, b+12, 2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto e
	}
	w = 0
	Fn9530(m, 9, 2, w, w, l)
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
	K = *(*int32)(unsafe.Add(a, _consts[2]))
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
	aa = Fn9553(m, o, b+z, z)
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
	Fn2134(m, af, ag, ah, B)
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
	Fn9530(m, 9, 4, A, A, o)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2260(m *base.Module, l0 int32, l1 int32) {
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
	Fn2152(m, l1)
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
	Fn2152(m, l1)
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
	Fn2152(m, l1)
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
	Fn2152(m, l1)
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
	Fn2152(m, l1)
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
func Fn2420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = Fn2404(m, l1, h+-16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if b == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 1
	d = Fn2404(m, l2, h+-32)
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
	c = Fn2405(m, b, h+-48)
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
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = 16
	O = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = 1
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Q = Fn24383(m, N, v+w, int32(uint32(O)>>(uint(x)%32)), y+w, int32(uint32(P)>>(uint(x)%32)))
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
	Fn11805(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	D = d
	E = k
m:
	Fn11805(m, D)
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
	Fn11805(m, t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	k = s
	j = u
	goto d
f:
	C = Fn11684(m, l0, o, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn11805(m, o)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn11805(m, r)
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
	n = Fn2408(m, b, h+-48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if n == 0 {
		goto o
	}
	B = Fn2408(m, d, f)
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
	e = Fn2405(m, d, f)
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
	Fn11805(m, j)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, o, l, j, w, x, e, y, z, A, f, B, C int32
	var D, n, p, E, k, F, G, H, I, c, J, K, L, N, O, P int32
	var Q, R, q, d, S, T, U, g, V, W, X, Y, Z, h, i, aa int32
	var r, ab, s int32
	t = m.G0
	b = t - 144
	m.G0 = b
	if uint32(l2) <= 2 {
		goto d
	}
e:
	m.G0 = b + 144
	return
d:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = 127
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(v)
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	l = u - 56
	j = *(*int32)(unsafe.Add(a, uint32(l)))
	if j == o {
		goto f
	}
	n = b + 15
	p = b + 8
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if E <= 0 {
		goto g
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < c {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	V = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if V != 0 {
		goto j
	}
	Fn11806(m, g+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 4
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Z
k:
	h = int32(*(*int8)(unsafe.Add(a, uint32(b)+15)))
	i = Fn9490(m, h&-8+24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	r = i + 16
	if h != 0 {
		goto l
	}
m:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(r+h))) = uint8(ab)
	s = i
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	goto e
f:
	Fn2456(m, l, 27, 8479510, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 26
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(x)
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if y != 0 {
		goto o
	}
	Fn11806(m, e+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 27
p:
	f = Fn9464(m)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = 4294967296
		*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
		C = 0
		*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(C)
		D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
		*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(D)
		s = f
		goto n
	}
a:
	return
o:
	Fn9640(m, e, 27)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto p
g:
	k = int32(*(*int8)(unsafe.Add(a, uint32(j)+61)))
	if k <= 0 {
		goto q
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if G < k {
		goto r
	}
	if k != 0 {
		goto s
	}
t:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j)+61)))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(I)
	goto c
q:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(F)
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(p))) = 8
	goto c
s:
	H = *(*int32)(unsafe.Add(a, uint32(j)+20))
	base.MemoryCopy(m, b+16, H, k)
	goto t
h:
	if uint32(c) <= 31 {
		goto u
	}
	if uint32(c+128) <= 8 {
		goto v
	}
	if uint32(c-65536) <= 34 {
		goto w
	}
	if uint32(c-65792) <= 32 {
		goto x
	}
	if uint32(c-66048) <= 13 {
		goto y
	}
	if uint32(c-66304) <= 21 {
		goto z
	}
	if uint32(c-66560) <= 8 {
		goto A
	}
	if c&-2 == 66816 {
		goto B
	}
	q = 9007263
C:
	d = q
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn2456(m, l, c, 8577432, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(T)
	U = 26
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(U)
	goto i
u:
	J = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[4])))
	d = J
	goto b
v:
	K = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[5])))
	d = K
	goto b
w:
	L = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[6])))
	d = L
	goto b
x:
	N = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[7])))
	d = N
	goto b
y:
	O = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[8])))
	d = O
	goto b
z:
	P = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[9])))
	d = P
	goto b
A:
	Q = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[10])))
	d = Q
	goto b
B:
	R = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[11])))
	q = R
	goto C
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9640(m, g, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto k
l:
	base.MemoryCopy(m, r, b+16, h)
	goto m
}
func Fn2491(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, w, b, x, y, z, A, o, B, C, D, h, i, E, p, q int32
	var r, F, c, e, G, j, k, s, t, l, H, I, u, J, v, K int32
	var L, f, g, d, N, O, P, Q, R, S, T, U int32
	n = 0
	w = m.G0
	b = w - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	Fn2376(m, n)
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
	B = Fn9566(m, y, o, 9069318, b)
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
	Fn2376(m, i)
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
	e = Fn25014(m, q, b+16, 64, c)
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
	l = Fn9493(m, t, 2, s)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	u = Fn25014(m, I, l, t, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v <= 0 {
		goto g
	}
	Fn9443(m, l)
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
	P = Fn2370(m, d, f, c)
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
	Fn11878(m, r, 8598238, r)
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
	Fn2384(m, i, 8642758)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	Fn9443(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto j
k:
	Fn2384(m, i, 9165533)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	Fn2382(m, l4, 1, 8490704)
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
	Fn2382(m, l4, 1, 8622280)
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
	e = Fn25472(m, 256)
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
	q = Fn23316(m, e, l3, b+12)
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
	d = Fn25472(m, 256)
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
	Fn23323(m, d, math.Float64frombits(uint64(0xfff0000000000000)), b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = d
	goto c
h:
	t = Fn24770(m, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn22874(m, t, l3, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = v
	goto c
o:
	y = Fn23316(m, d, l3, b+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto p
l:
	Fn2382(m, l4, 1, 8490937)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = -1
	goto b
}
func Fn2563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, b, S, T, U, V, W, d, X, x, Y, h, y, z, Z, j int32
	var k, aa, e, A, l, B, ab, n, i, o, C, c, ac, D, p, ad int32
	var f, ae, q, r, E, F, s, G, t, H, I, J, K, L, g, N int32
	var O, af, ag, ah, ai, aj, u, P, ak, al, am, an, ao, v, ap, aq int32
	var ar, as, Q, at, au, av, aw, ax, ay, az, w, aA, aB int32
	_, _, _, _, _ = T, af, ai, ay, aA
	R = m.G0
	b = R - 128
	m.G0 = b
	S = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+68)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 24309316
	T = Fn26720(m, b - -64, l0+4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if V&1 != 0 {
		goto e
	}
	d = Fn26705(m, b, 9026568, 3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if x&1 != 0 {
		goto f
	}
	h = b - -64
	y = 0
	z = 3
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = base.I32_extend16_s(x)
	if j&2 != 0 {
		goto g
	}
	k = Z
h:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j < 0 {
		goto i
	}
	e = j >> 5
j:
	A = 0
	if A < e {
		goto k
	}
	l = A
l:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if B&1 != 0 {
		g = 255
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	n = base.I32_extend16_s(B)
	if n < 0 {
		goto m
	}
	i = n >> 5
n:
	if y < i {
		goto o
	}
	o = i
p:
	C = i - o
	if z < C {
		goto q
	}
	c = C
r:
	if k == 0 {
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+16))
	D = e & (e >> 31) << 1
	p = k + D
	if l < 0 {
		goto t
	}
	f = l
u:
	ae = base.B2i32(c < f)
	q = base.B2i32(f < c) - ae
	if c < f {
		goto v
	}
	r = f
w:
	if r <= 0 {
		g = q
		goto b
	}
	if n&2 != 0 {
		goto x
	}
	E = ac
y:
	F = o<<1 + E
	if F == p {
		g = q
		goto b
	}
	s = F
	G = r + 1
	t = p
z:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if H == I {
		goto A
	}
	g = int32(uint32(H-I)>>15) | 1
b:
	N = base.I32_extend8_s(g)
B:
	O = N
C:
	af = Fn26714(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if O == 0 {
		goto D
	}
	v = Fn2396(m, b - -64, l1+4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if v == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	as = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if as&64 != 0 {
		goto F
	}
	Q = 262
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	at = *(*int32)(unsafe.Add(a, _consts[14]))
	au = Fn9575(m, l2, at, 1, b, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if au != -1 {
		w = l2
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, _consts[15]))
	ay = Fn9987(m, ax, 8647257, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
d:
	w = 0
c:
	aA = Fn26714(m, b - -64)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		m.G0 = b + 128
		return w
	}
a:
	return 0
e:
	Fn2382(m, l1, 1, 8894425)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto d
f:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	O = (Y ^ -1) & 1
	goto C
g:
	k = d + 6
	goto h
i:
	e = aa
	goto j
k:
	l = e
	goto l
m:
	i = ab
	goto n
o:
	o = y
	goto p
q:
	c = z
	goto r
s:
	N = base.I32_extend8_s(base.B2i32(c != 0))
	goto B
t:
	ad = Fn26959(m, p+D)
	a = m.M
	f = ad
	goto u
v:
	r = c
	goto w
x:
	E = h + 6
	goto y
A:
	J = 2
	K = 1
	L = G - K
	if K < L {
		s = s + J
		G = L
		t = t + J
		goto z
	}
	g = q
	goto b
D:
	ah = *(*int32)(unsafe.Add(a, _consts[14]))
	ai = Fn9574(m, l2, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(u-20))) = P
	*(*uint8)(unsafe.Add(a, uint32(u-24))) = uint8(P)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	am = m.T0[al].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = base.I32_div_s(am, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(u-16))) = base.I64_extend_i32_s(ao)
	w = l2
	goto c
E:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn2382(m, l1, aq, 9165565)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto d
F:
	Q = 6
	goto G
}
func Fn2667(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, w, b, x, y, z, A, o, B, C, D, h, i, E, p, q int32
	var r, F, c, e, G, j, k, s, t, l, H, I, u, J, v, K int32
	var L, f, g, d, N, O, P, Q, R, S, T, U int32
	n = 0
	w = m.G0
	b = w - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	Fn2376(m, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	A = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if z == 8 {
		goto d
	}
	o = 0
e:
	B = Fn9566(m, y, o, 9069318, b)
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
	Fn2376(m, i)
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
	e = Fn25062(m, q, b+16, 64, c)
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
	l = Fn9493(m, t, 2, s)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	u = Fn25062(m, I, l, t, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v <= 0 {
		goto g
	}
	Fn9443(m, l)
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
	P = Fn2370(m, d, f, c)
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
	Fn11878(m, r, 8598123, r)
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
	Fn2384(m, i, 8642758)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	Fn9443(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto j
k:
	Fn2384(m, i, 9165533)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2805(m *base.Module, l0 int32, l1 int32) {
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
	Fn2376(m, f)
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
	O = Fn28022(m, A)
	a = m.M
	if l == O {
		goto j
	}
	n = 9
	o = g
	p = 1
	q = z
e:
	Fn9530(m, n, p, 0, q, o)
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
	Y = Fn11261(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	h = 0
	r = 8689900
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
	aa = Fn27873(m, e)
	a = m.M
	ab = Fn27873(m, u)
	a = m.M
	if aa == ab {
		goto f
	}
	i = d
	j = e
c:
	ac = Fn27873(m, j)
	a = m.M
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ae = Fn27873(m, ad)
	a = m.M
	if ac-ae != 0 {
		goto q
	}
	if h&131072 != 0 {
		goto d
	}
	Fn9582(m, l1, 8919626, 13, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
g:
	w = 1
	Fn9529(m, w, w)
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
	y = Fn9547(m, g, x)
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
	Q = Fn11852(m, c+12, 0, 8518154, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn2381(m, 1, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn9443(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
l:
	W = Fn2387(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	b = W
	goto m
d:
	Fn2806(m, b, l1, 8847876)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn2806(m, b, l1, 8453792)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn2806(m, b, l1, 8673542)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn2806(m, b, l1, 8470767)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn2806(m, b, l1, 8789122)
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
	F = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	if F != 0 {
		h = h + 4
		r = F
		goto n
	}
	goto d
	goto d
}
func Fn3027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, v, w, d, x, y, o, z, A, B, C, D, E, F, G, e int32
	var H, I, J, K, L, N, f, p, O, P, q, g, Q, R, S, T int32
	var r, U, h, V, W, i, s, X, Y, j, k, l, Z, t, aa, u int32
	var n, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, b int32
	_, _ = C, am
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d = Fn2986(m, w, 12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	o = Fn3069(m, l0, l1, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = o
	if o != 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if G != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = Fn3071(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if g == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if r == 10 {
		goto j
	}
	i = g
	s = r
k:
	if s != 1 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if X != 2 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = Y
	k = 20856528
	l = 1
l:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[18]))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[18]))))
	if t != u {
		goto m
	}
	n = 1
	if l != 0 {
		j = j + n
		k = k + n
		l = l - n
		goto l
	}
m:
	if base.B2i32(t == u) == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn3115(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	ad = Fn3071(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto n
	}
	ag = Fn3075(m, l0, 20856532, 2109, q, 24)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 2107
	b = 1
b:
	return b
a:
	return 0
f:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	goto d
g:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	C = Fn2989(m, B, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
h:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	e = Fn3071(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if e == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if J == 28 {
		goto e
	}
	K = Fn3117(m, l0, e, 8514823)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto e
	}
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	b = 1
	goto b
p:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	b = 1
	goto b
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+51)) = uint8(p)
	O = *(*int32)(unsafe.Add(a, uint32(f)+28))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = P
	b = p
	goto b
i:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+52))
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = S
	b = 1
	goto b
q:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+52))
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = as
	b = 1
	goto b
c:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = 2106
	b = 1
	goto b
j:
	Fn3072(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = Fn3071(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if h == 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)+56))
	i = h
	s = W
	goto k
n:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	b = 1
	goto b
o:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(q)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	am = Fn2989(m, aj, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	b = 1
	goto b
}
func Fn3087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	H = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[19]))))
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
	J = Fn3088(m, l0, l1, e, l3)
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
func Fn3948(m *base.Module, l0 int32, l1 int32) {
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
	q = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 75
	if p == 8 {
		goto d
	}
	f = 0
e:
	r = Fn9566(m, o, f, 8994828, b+48)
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
	Fn11878(m, 0, 8916315, b)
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
	Fn11878(m, 0, 8895217, b+16)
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
	Fn11878(m, 0, 8895217, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
i:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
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
	Fn4099(m, T, Y, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4045(m *base.Module, l0 int32, l1 int32) {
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
	o = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 72
	if n == 8 {
		goto d
	}
	g = 0
e:
	p = Fn9566(m, l, g, 8702598, b+32)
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
	E = Fn11264(m, base.I32_wrap_i64(U))
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4137(m, b+56, c, G)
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
	Fn11804(m, S)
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
	Fn11878(m, 0, 8916315, b)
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
	Fn11878(m, 0, 8895217, b+16)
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
	Fn9538(m, h, 9091036, 0)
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
	K = Fn11310(m, J, f, b+56)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4137(m, b+56, c, N)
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
func Fn4048(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, v, w, l, x, y, z, c, e, A, B, C, D, E int32
	var F, G, f, H, I, J, K, L, N, O, P, n, o, p, g, h int32
	var d, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, q, i int32
	var r, j, s, k int32
	_ = Y
	t = m.G0
	b = t - 80
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	w = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 76
	if v == 8 {
		goto c
	}
	l = 0
d:
	x = Fn9566(m, u, l, 9069318, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	e = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if e == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(D) <= 1 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if H == 0 {
		goto g
	}
	L = Fn11261(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	n = *(*int32)(unsafe.Add(a, uint32(P)+128))
	o = b + 72
	if o != 0 {
		goto h
	}
	p = n + 548
i:
	g = *(*int32)(unsafe.Add(a, uint32(n+524)))
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	if g != 0 {
		goto j
	}
	h = 0
k:
	if h == 0 {
		goto b
	}
	d = h
l:
	Q = Fn11261(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn9577(m, b+56, 8634146, 5, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn9582(m, b+56, 8789245, 8, d+4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn9582(m, b+56, 8592962, 5, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = Fn11308(m, X, b+56)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+128))
	q = b + 72
	if q != 0 {
		goto m
	}
	i = ac + 548
n:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if r == 0 {
		goto o
	}
	j = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto p
	}
	s = 0
q:
	k = s
r:
	if k != 0 {
		d = k
		goto l
	}
b:
	m.G0 = b + 80
	return
c:
	l = l0 + 16
	goto d
a:
	return
e:
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	Fn11878(m, 0, 8916315, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
f:
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
g:
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	Fn11878(m, 0, 8895217, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
h:
	p = o
	goto i
j:
	h = g + 8
	goto k
m:
	i = q
	goto n
o:
	k = 0
	goto r
p:
	s = j + 8
	goto q
}
func Fn4049(m *base.Module, l0 int32, l1 int32) {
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
	x = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b + -4
	if w == 8 {
		goto d
	}
	n = 0
e:
	y = Fn9566(m, v, n, 9069318, b+-32)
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
	K = Fn11261(m)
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
	P = Fn11261(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = P
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn9577(m, b+-24, 8634146, 5, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn9582(m, b+-24, 8789245, 8, d+4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn9582(m, b+-24, 8592962, 5, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = Fn11308(m, W, b+-24)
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
	Fn11878(m, 0, 8916315, c)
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
	Fn11878(m, 0, 8895217, b+-48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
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
func Fn4445(m *base.Module, l0 int32) int32 {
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
	ai = Fn4447(m, l0)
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
	Fn9443(m, D)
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
	Fn11804(m, B)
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
	Y = Fn4446(m, l0)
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
	P = int32(*(*uint16)(unsafe.Add(a, _consts[24])))
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(P)
	Q = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	c = 0
	goto b
q:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4428(m, W, l0, 8977052, 293)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = 0
	goto b
h:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4428(m, ag, l0, 8977052, 327)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	c = 0
	goto b
}
func Fn4639(m *base.Module, l0 int32, l1 int32) {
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
	C = *(*int32)(unsafe.Add(a, _consts[26]))
	if C == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Fn9530(m, 4, 1, R+16, 0, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return
g:
	Fn9529(m, 0, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = 0
	Fn9530(m, 1, e, e, e, e)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		return
	}
a:
	return
k:
	H = 0
	Fn11878(m, H, 8479709, H)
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
	X = *(*int32)(unsafe.Add(a, uint32(k<<3)+uint32(_consts[27])))
	q = X
m:
	c = Fn28022(m, q)
	a = m.M
	d = Fn9490(m, c&-8+24)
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
	D = *(*int32)(unsafe.Add(a, _consts[28]))
	E = 0
	Fn8929(m, E, 8192, 8911708, E)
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
	b = *(*int32)(unsafe.Add(a, _consts[26]))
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
	Fn11878(m, A, 8916859, A)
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
	Fn9530(m, 9, 1, 0, 19, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
l:
	q = 9357320
	goto m
n:
	base.MemoryCopy(m, G, q, c)
	goto o
}
func Fn4805(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn4874(m, c)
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
	G = Fn4887(m, d, b+44, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto h
	}
	k = Fn4876(m, d, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if k == 0 {
		goto i
	}
	n = 0
	Z = Fn4878(m, d, n, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	f = Fn9257(m, k, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if f != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ae = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
b:
	m.G0 = b + 48
	return
c:
	Fn9528(m)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto b
	}
a:
	return
d:
	u = *(*int32)(unsafe.Add(a, _consts[29]))
	h = 0
	v = Fn10008(m, u, h, 8491104, h)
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
	B = *(*int32)(unsafe.Add(a, _consts[29]))
	C = Fn10008(m, B, 0, 8396274, b+32)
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
	N = *(*int32)(unsafe.Add(a, _consts[29]))
	O = Fn10008(m, N, 0, 8579023, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9443(m, Q)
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
	W = *(*int32)(unsafe.Add(a, _consts[29]))
	X = Fn10008(m, W, 0, 9285024, b)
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
func Fn4950(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, c, u, v, l, w, x, y, z, A, n, b, B, o, g, d int32
	var h, C int32
	var i, p, f, e, D, E, F, G, q, j, k, r, H, s int64
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l-4)))
	x = *(*int32)(unsafe.Add(a, uint32(l-8)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.T0[y].(func(*base.Module, int32, int32))(m, c, w)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[31]))
	if A != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b = Fn9490(m, n&-8+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == o {
		goto c
	}
	i = base.I64_extend_i32_u(g)
	p = i & 3
	f = *(*int64)(unsafe.Add(a, uint32(c)))
	if 4 <= uint32(g) {
		goto e
	}
	j = 0
f:
	h = base.I32_wrap_i64(j) + b + 16
	k = j << 3
	r = p
g:
	H = int64(uint64(f) >> (uint(k&4294967288) % 64))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(H)
	s = r - 1
	if s != 0 {
		h = h + 1
		k = k + 8
		r = s
		goto g
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(b+g)+16)) = uint8(C)
b:
	m.G0 = c + 16
	return
d:
	Fn9528(m)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto b
	}
a:
	return
e:
	d = b + 19
	e = 0
h:
	D = int64(uint64(f) >> (uint(e&4294967264) % 64))
	*(*uint8)(unsafe.Add(a, uint32(d-3))) = uint8(D)
	E = int64(uint64(f) >> (uint((e+24)&4294967288) % 64))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(E)
	F = int64(uint64(f) >> (uint((e+16)&4294967280) % 64))
	*(*uint8)(unsafe.Add(a, uint32(d-1))) = uint8(F)
	G = int64(uint64(f) >> (uint((e+8)&4294967272) % 64))
	*(*uint8)(unsafe.Add(a, uint32(d-2))) = uint8(G)
	q = e + 32
	if i<<3&34359738336 != q {
		d = d + 4
		e = q
		goto h
	}
	if p == 0 {
		goto c
	}
	j = i & 4294967292
	goto f
}
func Fn5360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, E, b, F, o, G, i, H, I, p, q, J, r, s, K, j int32
	var k, l, n, L, t, u, N, c, O, v, P, Q, R, S, w, T int32
	var x, d, y, z, e, U, V, W, f, A, B, C, X, Y, Z, D int32
	var aa, ab, g int32
	h = 0
	E = m.G0
	b = E - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != 2 {
		goto f
	}
	i = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 6 {
		goto g
	}
	p = 1
	q = Fn9547(m, i, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if q != 0 {
		r = q
		goto d
	}
	j = 4
	k = i
	l = p
	n = 9
e:
	Fn9530(m, n, l, 0, j, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = -1
b:
	m.G0 = b + 16
	return g
h:
	t = -1
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	N = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if N == 0 {
		g = t
		goto b
	}
	c = Fn5361(m, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn5445(m, b, Q+1, 9029756, 5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn5486(m, b, r, l1, l4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if w != 0 {
		goto j
	}
k:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ab
	*(*int32)(unsafe.Add(a, uint32(l5))) = c
	g = 0
	goto b
f:
	o = 2
	Fn9529(m, o, o)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		j = 0
		k = h
		l = h
		n = 1
		goto e
	}
a:
	return 0
d:
	s = l0 - -64
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if K == 7 {
		goto h
	}
	j = 6
	k = s
	l = 2
	n = 9
	goto e
g:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	r = I
	goto d
i:
	v = 0
	Fn8929(m, v, 2, 8935516, v)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = t
	goto b
j:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = 0
	d = T
	y = w
	z = x
	e = x
l:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if U&4 != 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+20))
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = V
	A = W
	B = e
	C = d + 24
n:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if X == 0 {
		goto c
	}
	if f != 0 {
		goto o
	}
	Fn5481(m, b, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	D = y - 1
	if D != 0 {
		d = C
		y = D
		z = f
		e = B
		goto l
	}
	goto k
m:
	f = z
	A = e
	B = e + 1
	C = d + 16
	goto n
o:
	Fn5484(m, b, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	o = Fn9565(m, n, 8496107, a - -64)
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
	t = Fn5476(m, l1, l4, l2, 9021101, 8509744, a)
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
	r = Fn5476(m, l1, l4, l2, 9021101, 8509705, a+32)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = r
	goto e
}
func Fn5464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, e, o, p, q, f, r, s, t, i, u, j, v, g, w int32
	var x, y, z, A, B, C, D, c, E, k, F, G, H, h, I, l int32
	var d int32
	var J float64
	n = m.G0
	b = n - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if e == 0 {
		goto g
	}
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if p != 1 {
		goto b
	}
	if 510 < uint32(l2-1) {
		goto b
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < q {
		g = e
		goto d
	}
	f = 0
	r = Fn11638(m, l1, l2, b+20, b+8, f, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	switch r - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	g = v
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	switch g - 1 {
	case 0:
		goto k
	default:
	case 3:
		goto l
	}
e:
	if 2 <= uint32(l2) {
		goto m
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	H = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[32])))
	h = H
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if I&64 != 0 {
		goto o
	}
	l = 262
p:
	d = l
c:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = d
f:
	m.G0 = b + 32
	return
b:
	if l2 != 0 {
		g = e
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if u&64 != 0 {
		goto q
	}
	j = 262
r:
	d = j
	goto c
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if o == 0 {
		goto b
	}
	goto h
j:
	J = *(*float64)(unsafe.Add(a, uint32(b)+8))
	*(*float64)(unsafe.Add(a, uint32(l3))) = J
	d = 5
	goto c
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l3))) = t
	d = 4
	goto c
a:
	return
q:
	j = 6
	goto r
l:
	C = Fn2935(m, l3, l1, l2, 1, 512)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto f
	}
	goto e
k:
	w = Fn8017(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	y = Fn8023(m, l3, b+28, l1+l2, b+24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn8018(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if y == 0 {
		goto e
	}
	goto f
m:
	c = Fn9493(m, l2, 1, 24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	k = c + 16
	if l2 != 0 {
		goto s
	}
t:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+k))) = uint8(F)
	h = c
	goto n
s:
	base.MemoryCopy(m, k, l1, l2)
	goto t
o:
	l = 6
	goto p
}
func Fn5636(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, e, A, j, B, C, D, l, E, n, F, G, H, c, o int32
	var I, f, J, K, L, p, N, q, O, r, s, h, P, Q, t, k int32
	var d, g, R, S, u, v, T, w, i, U, V, x, W, y, X, Y int32
	_ = B
	z = m.G0
	b = z - 32
	m.G0 = b
	e = Fn9464(m)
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
	B = Fn10036(m, l0, b+16, b, j, j)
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
	Fn11804(m, F)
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
	Fn11804(m, X)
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
func Fn5823(m *base.Module, l0 int32, l1 int32) {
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
	al = Fn11261(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = al
	Fn9591(m, l1, Q)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	Fn9591(m, l1, R)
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
func Fn5840(m *base.Module, l0 int32, l1 int32) {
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
	K = Fn5930(m, f)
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
	Fn8929(m, j, 2, 8855138, j)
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
	Fn9443(m, i)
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
func Fn5973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	e = Fn5457(m, p, base.I32_wrap_i64(l))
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
	Fn9593(m, l2+81952, 0)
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
	d = Fn9490(m, c&-8+24)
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
	Fn9443(m, e)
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
	I = Fn11308(m, H, b)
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
	v = Fn2935(m, b, e, u, 1, 512)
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
	Fn8929(m, h, 2, 8542623, h)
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
	Fn11805(m, b)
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
func Fn6020(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
	return
e:
	Fn9528(m)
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
	h = *(*int32)(unsafe.Add(a, _consts[31]))
	if h != 0 {
		goto i
	}
j:
	i = 0
	Fn11878(m, i, 8491231, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
i:
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	u = *(*int32)(unsafe.Add(a, _consts[37]))
	if t == u {
		goto b
	}
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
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
	C = Fn11261(m)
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
	L = Fn11292(m, J, K, c)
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
	A = *(*int32)(unsafe.Add(a, _consts[38]))
	B = *(*int32)(unsafe.Add(a, uint32(A+f)))
	g = B
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
	return
}
func Fn6050(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, c, s, t, u, e, j, v, w, k, x, y, z, A, B, C int32
	var i, D, E, b, d, F, G, H, f, I, J, g, K, l, n, o int32
	var p, L, N, O, h, P, q int32
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(u-16)))
	if e == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	Fn6014(m, c+8, y, z, A, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[30]))
	h = O
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	P = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if P&64 != 0 {
		goto h
	}
	q = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
c:
	m.G0 = c + 16
	return
e:
	Fn9528(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto c
	}
a:
	return
f:
	j = *(*int32)(unsafe.Add(a, _consts[31]))
	if j != 0 {
		goto j
	}
k:
	k = 0
	Fn11878(m, k, 8491231, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
j:
	v = *(*int32)(unsafe.Add(a, uint32(j)+16))
	w = *(*int32)(unsafe.Add(a, _consts[37]))
	if v == w {
		goto c
	}
	goto k
g:
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(i+D)+16)) = uint8(E)
	b = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(F) <= uint32(d) {
		goto l
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if G&64 != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H != 1 {
		goto d
	}
	f = Fn9495(m, b, 1, d, 24)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = J & -513
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	h = f
	goto b
l:
	h = b
	goto b
d:
	g = Fn9490(m, d&-8+24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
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
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if L&64 == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	h = g
	goto b
m:
	n = d
	goto n
o:
	p = 16
	base.MemoryCopy(m, g+p, b+p, o)
	goto p
q:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = N - 1
	goto r
h:
	q = 6
	goto i
}
func Fn6083(m *base.Module, l0 int32, l1 int32) {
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
	Fn6013(m, c+8, j, y, 9357320)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h != 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, _consts[30]))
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
	Fn9528(m)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto c
	}
a:
	return
f:
	k = *(*int32)(unsafe.Add(a, _consts[31]))
	if k != 0 {
		goto j
	}
k:
	l = 0
	Fn11878(m, l, 8491231, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
j:
	v = *(*int32)(unsafe.Add(a, uint32(k)+16))
	w = *(*int32)(unsafe.Add(a, _consts[37]))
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
	e = Fn9495(m, b, 1, d, 24)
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
	f = Fn9490(m, d&-8+24)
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
func Fn6133(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn11809(m, b)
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
	Q = Fn11293(m, P, z, b)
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
	N = Fn10035(m, b, l0)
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
func Fn6147(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, u, v, w, g, c, h, x, y, i, z, A, B int32
	var j, C, e, k, D, E, F, G, H, I, l, n, J, o, K, L int32
	var p, N, d, O, P, Q, R, S, T, f, U, V, q, W, X, Y int32
	_, _ = H, K
	r = m.G0
	b = r - 32
	m.G0 = b
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 27
	u = Fn9565(m, t, 9289260, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if w == 1 {
		goto e
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(g-16)))
	if c == 0 {
		goto g
	}
	A = Fn11261(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	j = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if j != 0 {
		goto h
	}
i:
	J = *(*int32)(unsafe.Add(a, _consts[39]))
	if c != J {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g-24))))
	if o != 0 {
		goto j
	}
	K = Fn9574(m, b+8, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = b + 8
k:
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	d = Fn9822(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	R = Fn6148(m, d, c, P, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if T&4 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if U&64 != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	q = V - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto d
	}
	Fn9443(m, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	Fn11577(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	if o != 0 {
		goto b
	}
	Fn11805(m, b+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 119
	goto f
g:
	h = *(*int32)(unsafe.Add(a, _consts[31]))
	if h != 0 {
		goto l
	}
m:
	i = 0
	Fn11878(m, i, 8491231, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
l:
	x = *(*int32)(unsafe.Add(a, uint32(h)+16))
	y = *(*int32)(unsafe.Add(a, _consts[37]))
	if x == y {
		goto b
	}
	goto m
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)+60))
	e = C
	k = j * 24
n:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if D != 0 {
		goto o
	}
p:
	l = 24
	n = k - l
	if n != 0 {
		e = e + l
		k = n
		goto n
	}
	goto i
o:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	H = Fn6148(m, E, c, F, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto p
j:
	p = g - 32
	goto k
}
func Fn6195(m *base.Module, l0 int32, l1 int32) {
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
	Fn6136(m, c+8, y, z, 9357320)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, _consts[30]))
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
	Fn9528(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto c
	}
a:
	return
f:
	j = *(*int32)(unsafe.Add(a, _consts[31]))
	if j != 0 {
		goto j
	}
k:
	k = 0
	Fn11878(m, k, 8491231, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
j:
	v = *(*int32)(unsafe.Add(a, uint32(j)+16))
	w = *(*int32)(unsafe.Add(a, _consts[37]))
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
	e = Fn9495(m, b, 1, d, 24)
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
	f = Fn9490(m, d&-8+24)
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
func Fn6294(m *base.Module, l0 int32, l1 int32) {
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
	Fn6236(m, c+8, y, h, 9357320)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, _consts[30]))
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
	Fn9528(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto c
	}
a:
	return
f:
	j = *(*int32)(unsafe.Add(a, _consts[31]))
	if j != 0 {
		goto j
	}
k:
	k = 0
	Fn11878(m, k, 8491231, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
j:
	v = *(*int32)(unsafe.Add(a, uint32(j)+16))
	w = *(*int32)(unsafe.Add(a, _consts[37]))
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
	e = Fn9495(m, b, 1, d, 24)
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
	f = Fn9490(m, d&-8+24)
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
func Fn6382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	s = Fn28014(m, f, r)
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
	u = Fn28014(m, k, t)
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
	*(*int32)(unsafe.Add(a, _consts[40])) = w
	x = Fn28007(m, f, w, 10)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[40]))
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
	*(*int32)(unsafe.Add(a, _consts[40])) = y
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = Fn28007(m, L, y, 8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[40]))
	if base.B2i32(O != 68)&base.B2i32(uint32(z) < 4096) != 0 {
		i = h
		l = z
		n = x
		goto b
	}
	Fn11872(m, 2, 8892017, 0)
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
	p = Fn9050(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn8912(m, p)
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
	c = Fn9498(m, 1, 24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = -1
	d = Fn28022(m, i)
	a = m.M
	e = Fn9490(m, d&-8+24)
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
	Fn11872(m, 2, 8891965, 0)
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
	U = Fn6383(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	o = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if o != 0 {
		goto i
	}
	if h&1 != 0 {
		goto j
	}
	x = 1
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(x)
	y = Fn10036(m, 0, 25551768, b, 2, b+16)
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
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(C)
b:
	Fn11805(m, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn11805(m, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn6395(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn11805(m, b)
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
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(q)
	r = Fn10036(m, 0, 25551848, b, 2, b+16)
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
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(v)
	goto b
l:
	c = 0
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Fn8929(m, c, 2, 8603448, c)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto b
	}
a:
	return 0
m:
	Fn11805(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto d
j:
	d = 0
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	Fn8929(m, d, 2, 8603448, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
k:
	Fn11805(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto c
}
func Fn6513(m *base.Module, l0 int32, l1 int32) {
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
	ax = Fn9565(m, aw, 8509740, b)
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
	i = Fn9490(m, z&2147483640+24)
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
	aX = Fn27526(m, U, ba, k+16, c)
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
	az = *(*int32)(unsafe.Add(a, _consts[31]))
	Fn6481(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
d:
	aB = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn9541(m, aB, 1, 9213396, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
e:
	aE = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn9541(m, aE, 2, 8749845, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
f:
	aH = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn9541(m, aH, 3, 8747618, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
i:
	Fn9443(m, i)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[43]))
	a6 = Fn9987(m, a5, 8591181, 0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6546(m *base.Module, l0 int32, l1 int32) {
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
	ap = Fn9565(m, ao, 8514543, b+48)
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
	aA = Fn27509(m, b+160, F, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto e
	}
	G = 0
	aF = Fn27418(m, b+192, G, G, 64)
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
	Fn27415(m, H, w)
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
	Fn27415(m, Q, z)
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
	Fn27415(m, X, C)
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
	aZ = Fn27420(m, b+192, b+80, 64)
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
	a6 = Fn11261(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a6
	Fn9598(m, l1, b+80, 32)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn9598(m, l1, b+112, 32)
	a = m.M
	a9 = m.ExcPending
	if a9 == 0 {
		m.G0 = c
		return
	}
a:
	return
b:
	ar = *(*int32)(unsafe.Add(a, _consts[31]))
	Fn6481(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.G0 = c
	return
c:
	au = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn9541(m, au, 1, 8749136, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.G0 = c
	return
d:
	ax = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn9541(m, ax, 2, 8748583, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.G0 = c
	return
e:
	aC = *(*int32)(unsafe.Add(a, _consts[43]))
	aD = Fn9987(m, aC, 8591181, 0)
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
func Fn6547(m *base.Module, l0 int32, l1 int32) {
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
	ap = Fn9565(m, ao, 8514543, b+48)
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
	aA = Fn27509(m, b+160, F, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto e
	}
	G = 0
	aF = Fn27418(m, b+192, G, G, 64)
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
	Fn27415(m, H, w)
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
	Fn27415(m, Q, z)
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
	Fn27415(m, X, C)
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
	aZ = Fn27420(m, b+192, b+80, 64)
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
	a6 = Fn11261(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a6
	Fn9598(m, l1, b+112, 32)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn9598(m, l1, b+80, 32)
	a = m.M
	a9 = m.ExcPending
	if a9 == 0 {
		m.G0 = c
		return
	}
a:
	return
b:
	ar = *(*int32)(unsafe.Add(a, _consts[31]))
	Fn6481(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.G0 = c
	return
c:
	au = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn9541(m, au, 1, 8749136, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.G0 = c
	return
d:
	ax = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn9541(m, ax, 2, 8748583, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.G0 = c
	return
e:
	aC = *(*int32)(unsafe.Add(a, _consts[43]))
	aD = Fn9987(m, aC, 8591181, 0)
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
func Fn6571(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b0, q, b1, b2, b3, b4, b5, b6, b7, b8, K, b9, T, U, ca, d int32
	var ar, V, as, ag, cb, at, cc, au, W, av, cd, ce, aw, ax, ay, c int32
	var cf, az, aA, aB, X, s, aC, ah, aD, r, aE, ai, aF, Y, aG, aH int32
	var aI, aJ, aj, ak, aK, aL, aM, aN, aO, aP, aQ, aR, al, am, aS, aT int32
	var aU, cg int32
	var t, ch, ci, cj, ck, cl, cm, cn, co, u, h, cp, cq, o, an, aV int64
	var e, aW, b, v, cr, w, f, x, i, cs, p, ct, y, z, j, cu int64
	var cv, A, k, cw, Z, B, l, cx, cy, L, C, n, aX, aY, g, cz int64
	var cA, aZ, a0, a1, a2, a3, a4, cB, cC, N, a5, a6, a7, a8, D, cD int64
	var cE, a9, ba, bb, bc, E, bd, be, bf, bg, cF, cG, bh, bi, bj, bk int64
	var F, G, bl, bm, bn, bo, cH, cI, cJ, bp, bq, H, br, bs, bt, bu int64
	var bv, bw, I, cK, cL, cM, bx, by, bz, bA, cN, cO, bB, bC, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, ao, J, aa, cP, O int64
	var bQ, cQ, cR, bR, ap, cS, ab, cT, bS, bT, cU, P, bU, cV, cW, bV int64
	var bW, cX, Q, cY, bX, cZ, bY, c0, ac, c1, c2, R, c3, c4, c5, ad int64
	var c6, c7, ae, c8, c9, S, da, db, dc, af, dd, de, bZ, aq, df, dg int64
	var dh, di, dj, dk, dl, dm int64
	b0 = m.G0
	q = b0 - 16
	m.G0 = q
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = q + 8
	*(*int32)(unsafe.Add(a, uint32(q))) = q + 12
	b2 = Fn9565(m, b1, 8580701, q)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == -1 {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if b6 != 32 {
		goto d
	}
	K = Fn9468(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(K))) = 94489280513
	T = K + 16
	U = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ca = m.G0
	d = ca - 128
	m.G0 = d
	t = 0
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = t
	ch = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = ch
	ci = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = ci
	cj = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = cj
	ck = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(d))) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(U)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(U)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = co
	ar = 0
	V = ar
	as = ar
e:
	ag = d - -64 + V
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	at = d + V
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	au = cb - (as + cc)
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(au)
	W = 1
	av = ag + W
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(at+W))))
	aw = 8
	ax = cd - (ce + int32(uint32(au)>>(uint(aw)%32))&W)
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(ax)
	ay = V + 2
	if ay != 64 {
		V = ay
		as = int32(uint32(ax)>>(uint(aw)%32)) & W
		goto e
	}
	c = d - -64
	cf = *(*int32)(unsafe.Add(a, uint32(c+60)))
	az = 3
	u = base.I64_extend_i32_u(int32(uint32(cf) >> (uint(az) % 32)))
	h = -683901
	cp = int64(*(*uint16)(unsafe.Add(a, uint32(c+42))))
	aA = c + 44
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(aA))))
	o = 16
	an = 2031616
	aV = u*h + (cp | cq<<(uint(o)%64)&an)
	e = -1048576
	aW = aV - e
	b = 21
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	X = 5
	s = 2097151
	v = aW>>(uint(b)%64) + base.I64_extend_i32_u(int32(uint32(aB)>>(uint(X)%32))&s)
	aC = c + 49
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(aC))))
	w = 7
	f = 2097151
	x = int64(uint64(cr)>>(uint(w)%64)) & f
	i = -997805
	ah = c + 23
	aD = *(*int32)(unsafe.Add(a, uint32(ah)))
	r = 24
	aE = c + 27
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(aE))))
	p = 8
	ai = c + 28
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(ai))))
	y = 2
	aF = *(*int32)(unsafe.Add(a, uint32(c+52)))
	Y = 4
	z = base.I64_extend_i32_u(int32(uint32(aF)>>(uint(Y)%32)) & s)
	j = 654183
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(c+48))))
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(aC))))
	A = int64(uint64(base.I64_extend_i32_u(int32(uint32(aB)>>(uint(r)%32)))|cu<<(uint(p)%64)|cv<<(uint(o)%64))>>(uint(y)%64)) & f
	k = 136657
	aG = c + 57
	cw = int64(*(*uint32)(unsafe.Add(a, uint32(aG))))
	Z = 6
	B = int64(uint64(cw)>>(uint(Z)%64)) & f
	l = 666643
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(c+56))))
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(aG))))
	L = 1
	C = int64(uint64(base.I64_extend_i32_u(int32(uint32(aF)>>(uint(r)%32)))|cx<<(uint(p)%64)|cy<<(uint(o)%64))>>(uint(L)%64)) & f
	n = 470296
	aX = x*i + int64(uint64(base.I64_extend_i32_u(int32(uint32(aD)>>(uint(r)%32)))|cs<<(uint(p)%64)|ct<<(uint(o)%64))>>(uint(y)%64))&f + z*j + A*k + B*l + C*n
	aY = aX - e
	g = -2097152
	aH = c + 21
	cz = int64(*(*uint16)(unsafe.Add(a, uint32(aH))))
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(ah))))
	aZ = x*n + (cz | cA<<(uint(o)%64)&an) + z*l + A*j
	a0 = aZ - e
	a1 = base.I64_extend_i32_u(int32(uint32(aD)>>(uint(X)%32))&s) + x*j + z*n + A*i + C*l + int64(uint64(a0)>>(uint(b)%64))
	a2 = a1 - e
	a3 = v*h + aX - aY&g + a2>>(uint(b)%64)
	a4 = a3 - e
	aI = c + 36
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(c+40))))
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(c+41))))
	N = 3
	aj = 6
	a5 = base.I64_extend_i32_u(int32(uint32(aJ)>>(uint(aj)%32))&s) + u*i + B*k + C*h
	a6 = a5 - e
	a7 = u*k + int64(uint64(base.I64_extend_i32_u(int32(uint32(aJ)>>(uint(r)%32)))|cB<<(uint(p)%64)|cC<<(uint(o)%64))>>(uint(N)%64)) + B*h + a6>>(uint(b)%64)
	a8 = a7 - e
	D = aV - aW&g + a8>>(uint(b)%64)
	ak = c + 15
	aK = *(*int32)(unsafe.Add(a, uint32(ak)))
	aL = c + 19
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(aL))))
	aM = c + 20
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(aM))))
	a9 = base.I64_extend_i32_u(int32(uint32(aK)>>(uint(aj)%32))&s) + A*l
	ba = a9 - e
	bb = x*l + int64(uint64(base.I64_extend_i32_u(int32(uint32(aK)>>(uint(r)%32)))|cD<<(uint(p)%64)|cE<<(uint(o)%64))>>(uint(N)%64)) + A*n + int64(uint64(ba)>>(uint(b)%64))
	bc = bb - e
	E = a7 - a8&g
	bd = aZ - a0&17592183947264 + int64(uint64(bc)>>(uint(b)%64)) + v*i + D*k + E*h
	be = bd - e
	bf = a1 + v*k - a2&g + D*h + be>>(uint(b)%64)
	bg = bf - e
	aN = c + 31
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	cF = int64(*(*uint8)(unsafe.Add(a, uint32(c+35))))
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(aI))))
	bh = base.I64_extend_i32_u(int32(uint32(aO)>>(uint(Y)%32))&s) + x*h + z*k + u*n + B*j + C*i
	bi = bh - e
	bj = z*h + int64(uint64(base.I64_extend_i32_u(int32(uint32(aO)>>(uint(r)%32)))|cF<<(uint(p)%64)|cG<<(uint(o)%64))>>(uint(L)%64))&f + u*j + B*i + C*k + bi>>(uint(b)%64)
	bk = bj - e
	F = a5 - a6&g + bk>>(uint(b)%64)
	G = bj - bk&g
	bl = a9 - ba&8796090925056 + v*n + D*j + E*i + F*k + G*h
	bm = bl - e
	bn = bb - bc&9223372036852678656 + v*j + D*i + E*k + F*h + bm>>(uint(b)%64)
	bo = bn - e
	aP = c + 10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = c + 14
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(aR))))
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(ak))))
	cJ = int64(*(*uint32)(unsafe.Add(a, uint32(ai))))
	bp = x*k + int64(uint64(cJ)>>(uint(w)%64))&f + z*i + A*h + u*l + B*n + C*j + aY>>(uint(b)%64)
	bq = bp - e
	H = bh - bi&g + bq>>(uint(b)%64)
	br = base.I64_extend_i32_u(int32(uint32(aQ)>>(uint(Y)%32))&s) + D*l + E*n + F*j + G*i + H*k
	bs = br - e
	bt = v*l + int64(uint64(base.I64_extend_i32_u(int32(uint32(aQ)>>(uint(r)%32)))|cH<<(uint(p)%64)|cI<<(uint(o)%64))>>(uint(L)%64))&f + D*n + E*j + F*i + G*k + H*h + bs>>(uint(b)%64)
	bu = bt - e
	bv = bp - bq&g + a4>>(uint(b)%64)
	bw = bv - e
	I = bw >> (uint(b) % 64)
	al = c + 7
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(al))))
	am = c + 2
	aS = *(*int32)(unsafe.Add(a, uint32(am)))
	aT = c + aj
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(aT))))
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(al))))
	bx = F*l + int64(uint64(base.I64_extend_i32_u(int32(uint32(aS)>>(uint(r)%32)))|cL<<(uint(p)%64)|cM<<(uint(o)%64))>>(uint(y)%64))&f + G*n + H*j
	by = bx - e
	bz = E*l + int64(uint64(cK)>>(uint(w)%64))&f + F*n + G*j + H*i + by>>(uint(b)%64)
	bA = bz - e
	cN = int64(*(*uint16)(unsafe.Add(a, uint32(c))))
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(am))))
	bB = H*l + (cN | cO<<(uint(o)%64)&an)
	bC = bB - e
	bD = base.I64_extend_i32_u(int32(uint32(aS)>>(uint(X)%32))&s) + G*l + H*n + bC>>(uint(b)%64)
	bE = bD - e
	bF = bB - bC&g + I*l
	bG = I*n + bD - bE&g + bF>>(uint(b)%64)
	bH = I*j + bx - by&g + bE>>(uint(b)%64) + bG>>(uint(b)%64)
	bI = bz + I*i - bA&g + bH>>(uint(b)%64)
	bJ = I*k + br - bs&g + bA>>(uint(b)%64) + bI>>(uint(b)%64)
	bK = bt + I*h - bu&g + bJ>>(uint(b)%64)
	bL = bl - bm&g + bu>>(uint(b)%64) + bK>>(uint(b)%64)
	bM = bn - bo&g + bL>>(uint(b)%64)
	bN = bd - be&g + bo>>(uint(b)%64) + bM>>(uint(b)%64)
	bO = bf - bg&g + bN>>(uint(b)%64)
	bP = a3 - a4&g + bg>>(uint(b)%64) + bO>>(uint(b)%64)
	ao = bP>>(uint(b)%64) + (bv - bw&g)
	J = ao >> (uint(b) % 64)
	aa = J*l + bF&f
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aa)
	aU = 1
	cP = int64(uint64(aa) >> (uint(p) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+aU))) = uint8(cP)
	O = J*n + bG&f + aa>>(uint(b)%64)
	bQ = 11
	cQ = int64(uint64(O) >> (uint(bQ) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+Y))) = uint8(cQ)
	cR = int64(uint64(O) >> (uint(N) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+az))) = uint8(cR)
	bR = 31
	ap = 5
	cS = int64(uint64(aa)>>(uint(o)%64))&bR | O<<(uint(ap)%64)
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(cS)
	ab = J*j + bH&f + O>>(uint(b)%64)
	cT = int64(uint64(ab) >> (uint(Z) % 64))
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(cT)
	bS = 1572864
	bT = 19
	cU = ab<<(uint(y)%64) | int64(uint64(O&bS)>>(uint(bT)%64))
	*(*uint8)(unsafe.Add(a, uint32(c+X))) = uint8(cU)
	P = J*i + bI&f + ab>>(uint(b)%64)
	bU = 9
	cV = int64(uint64(P) >> (uint(bU) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+9))) = uint8(cV)
	cW = int64(uint64(P) >> (uint(L) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+8))) = uint8(cW)
	bV = 2080768
	bW = 14
	cX = P<<(uint(w)%64) | int64(uint64(ab&bV)>>(uint(bW)%64))
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(cX)
	Q = J*k + bJ&f + P>>(uint(b)%64)
	cY = int64(uint64(Q) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(c+12))) = uint8(cY)
	bX = 4
	cZ = int64(uint64(Q) >> (uint(bX) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+11))) = uint8(cZ)
	bY = 17
	c0 = Q<<(uint(bX)%64) | int64(uint64(P&1966080)>>(uint(bY)%64))
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(c0)
	ac = J*h + bK&f + Q>>(uint(b)%64)
	c1 = int64(uint64(ac) >> (uint(w) % 64))
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(c1)
	c2 = ac<<(uint(L)%64) | int64(uint64(Q&1048576)>>20)
	*(*uint8)(unsafe.Add(a, uint32(c+13))) = uint8(c2)
	R = bL&f + ac>>(uint(b)%64)
	c3 = int64(uint64(R) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(c+17))) = uint8(c3)
	c4 = int64(uint64(R) >> (uint(y) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+16))) = uint8(c4)
	c5 = R<<(uint(Z)%64) | int64(uint64(ac&2064384)>>15)
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(c5)
	ad = bM&f + R>>(uint(b)%64)
	c6 = int64(uint64(ad) >> 13)
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(c6)
	c7 = int64(uint64(ad) >> (uint(ap) % 64))
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(c7)
	ae = bN&f + ad>>(uint(b)%64)
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(ae)
	c8 = ad<<(uint(N)%64) | int64(uint64(R&1835008)>>18)
	*(*uint8)(unsafe.Add(a, uint32(c+18))) = uint8(c8)
	c9 = int64(uint64(ae) >> (uint(p) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+22))) = uint8(c9)
	S = bO&f + ae>>(uint(b)%64)
	da = int64(uint64(S) >> (uint(bQ) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+25))) = uint8(da)
	db = int64(uint64(S) >> (uint(N) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+r))) = uint8(db)
	dc = int64(uint64(ae)>>(uint(o)%64))&bR | S<<(uint(ap)%64)
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(dc)
	af = bP&f + S>>(uint(b)%64)
	dd = int64(uint64(af) >> (uint(Z) % 64))
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(dd)
	de = af<<(uint(y)%64) | int64(uint64(S&bS)>>(uint(bT)%64))
	*(*uint8)(unsafe.Add(a, uint32(c+26))) = uint8(de)
	bZ = af >> (uint(b) % 64)
	aq = bZ + ao&f
	df = int64(uint64(aq) >> (uint(bY) % 64))
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(df)
	dg = int64(uint64(aq) >> (uint(bU) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+30))) = uint8(dg)
	dh = aq<<(uint(w)%64) | int64(uint64(af&bV)>>(uint(bW)%64))
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(dh)
	di = base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(bZ)+base.I32_wrap_i64(ao)) >> (uint(aU) % 32)))
	*(*uint8)(unsafe.Add(a, uint32(c+29))) = uint8(di)
	dj = *(*int64)(unsafe.Add(a, uint32(d)+88))
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(T))) = dm
	m.G0 = d + 128
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+48)) = uint8(cg)
b:
	m.G0 = q + 16
	return
a:
	return
c:
	b4 = *(*int32)(unsafe.Add(a, _consts[31]))
	Fn6481(m, b4)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto b
d:
	b7 = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn9541(m, b7, 1, 8749546, 0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6704(m *base.Module, l0 int32) int32 {
	a := m.M
	var ae, e, q, r, af, ag, c, s, H, ah, ai, I, aj, J, k, l int32
	var g, ak, K, al, z, A, am, L, an, B, C, ao, N, t, O, h int32
	var n, ap, aq, b, ar, as, at, au, P, av, aw, Q, R, ax, ay, S int32
	var o, i, az, T, aA, D, E, aB, U, aC, F, G, aD, V, u, aE int32
	var W, X, aF, aG, v, w, aH, Y, aI, Z, aa, aJ, aK, p, x, ab int32
	var aL, y, aM, ac, aN, aO, aP, aQ, d, aR, aS, aT, aU, aV, ad, aW int32
	var j, aX, aY, aZ, f int32
	var a0 int64
	_ = ax
	ae = m.G0
	e = ae - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = q - 56
	af = Fn6640(m, r)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(af)))
	s = q - 36
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if H == -1 {
		goto k
	}
	I = H
l:
	aj = *(*int32)(unsafe.Add(a, _consts[48]))
	J = 4
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = *(*int32)(unsafe.Add(a, uint32(aj+I*12+J)))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = ak & J
	if K != 0 {
		goto m
	}
	if uint32(l) <= uint32(g) {
		h = k
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = g
	C = an + g*24 + 8
n:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ao != 0 {
		t = B
		goto g
	}
	N = B + 1
	if l != N {
		B = N
		C = C + 24
		goto n
	}
	h = k
e:
	n = h
o:
	if n == 0 {
		goto p
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if ap != 12 {
		b = n
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	b = aq
h:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ar != 1 {
		f = b
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if as == 10 {
		f = b
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(q-48))))
	if at != 8 {
		f = b
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(q-29))))
	if au&3 != 0 {
		f = b
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if P == -1 {
		goto q
	}
	Q = P
r:
	R = 12
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[48]))
	S = 4
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = *(*int32)(unsafe.Add(a, uint32(ay+Q*R+S)))
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = az & S
	if T != 0 {
		goto s
	}
	if uint32(o) <= uint32(i) {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = i
	G = aC + i*24 + 8
t:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aD != 0 {
		u = F
		goto i
	}
	V = F + 1
	if o != V {
		F = V
		G = G + 24
		goto t
	}
c:
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	v = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = m.G0
	Y = aH - 16
	m.G0 = Y
	aI = *(*int32)(unsafe.Add(a, uint32(v)+112))
	if aI != 0 {
		goto u
	}
v:
	aa = 0
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if aJ != 0 {
		d = aa
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aK == 0 {
		d = aa
		goto d
	}
	d = -1
d:
	m.G0 = Y + 16
	if d == 0 {
		f = b
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aR&33554431 == 0 {
		f = b
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aS&128 != 0 {
		goto w
	}
	j = Fn9465(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = 111669149697
	a0 = *(*int64)(unsafe.Add(a, uint32(b)))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aY
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	Fn10111(m, j+24, d)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	f = b
a:
	m.G0 = e + 16
	return f
b:
	return 0
k:
	Fn6651(m, c, r)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	I = ai
	goto l
g:
	if uint32(l) <= uint32(t) {
		h = k
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if K != 0 {
		goto x
	}
	h = O + t*24
	goto e
m:
	if uint32(l) <= uint32(g) {
		h = k
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = g
	A = al + g<<4 + 8
y:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if am != 0 {
		t = z
		goto g
	}
	L = z + 1
	if l != L {
		z = L
		A = A + 16
		goto y
	}
	h = k
	goto e
x:
	n = O + t<<4
	goto o
p:
	b = 0
	goto h
q:
	Fn6651(m, c, r)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	Q = aw
	goto r
i:
	if uint32(o) <= uint32(u) {
		goto c
	}
	if T != 0 {
		goto z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = aE + u*24
	X = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if X != 0 {
		goto A
	}
	aF = *(*int32)(unsafe.Add(a, uint32(W)+16))
	*(*int32)(unsafe.Add(a, 0)) = aF
B:
	goto c
s:
	if uint32(o) <= uint32(i) {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = i
	E = aA + i<<4 + 8
C:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aB != 0 {
		u = D
		goto i
	}
	U = D + 1
	if o != U {
		D = U
		E = E + 16
		goto C
	}
	goto c
z:
	*(*int32)(unsafe.Add(a, 0)) = u
	goto B
A:
	*(*int32)(unsafe.Add(a, uint32(e+R))) = X
	goto c
D:
	p = *(*int32)(unsafe.Add(a, uint32(Z)))
	x = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if x&14 == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, _consts[49]))
	if ab == 0 {
		goto E
	}
	y = ab
F:
	aM = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if aM == y {
		goto f
	}
	if x&8 != 0 {
		goto G
	}
H:
	if x&4 != 0 {
		goto I
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)+32))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	aQ = Fn11551(m, aP, y)
	a = m.M
	if aQ == 0 {
		goto j
	}
f:
	d = p
	goto d
u:
	Z = Fn11331(m, v+88, w)
	a = m.M
	if Z != 0 {
		goto D
	}
	goto v
j:
	d = -1
	goto d
E:
	aL = Fn10033(m)
	a = m.M
	y = aL
	goto F
G:
	ac = Fn11550(m, y, v, w)
	a = m.M
	if ac != 0 {
		goto J
	}
	if x&1 != 0 {
		goto f
	}
	goto H
J:
	d = ac
	goto d
I:
	aN = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if aN != v {
		d = 0
		goto d
	}
	goto j
w:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aV
	ad = 0
	Fn11878(m, ad, 9032719, e)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	f = ad
	goto a
}
func Fn6799(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, I, b, n, o, p, J, d, K, L, q, r, N, e, f, g int32
	var h, s, t, O, u, P, Q, v, w, x, y, z, A, B, R, C int32
	var i, j, D, k, E, F, l, G, S, H, T int32
	c = 0
	I = m.G0
	b = I - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o-3) <= 4294967293 {
		goto i
	}
	d = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 6 {
		goto j
	}
	q = 1
	r = Fn9547(m, d, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if r != 0 {
		e = r
		goto d
	}
	v = d
	w = q
	x = 4
k:
	y = 9
	z = v
	A = w
	B = x
l:
	Fn9530(m, y, A, 0, B, z)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
m:
	H = Fn9245(m, F, e+16, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if H < 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	goto b
e:
	G = 0
	Fn11878(m, G, 8895340, G)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
g:
	if l != 0 {
		goto m
	}
	goto f
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k < 0 {
		goto f
	}
	if uint32(k) < uint32(g) {
		goto o
	}
	E = g
p:
	F = D
	l = E
	goto g
c:
	j = *(*int32)(unsafe.Add(a, uint32(n-4128)))
	if j == 0 {
		goto e
	}
	if i != 0 {
		F = j
		l = g
		goto g
	}
	D = j
	goto h
q:
	C = *(*int32)(unsafe.Add(a, uint32(n-4128)))
	if C != 0 {
		D = C
		goto h
	}
	goto e
i:
	p = 1
	Fn9529(m, p, 2)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		y = p
		z = c
		A = c
		B = 0
		goto l
	}
a:
	return
d:
	f = 1
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if o == f {
		i = f
		goto c
	}
	h = l0 - -64
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if s != 4 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	i = 0
	goto c
j:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	e = L
	goto d
s:
	u = 2
	P = Fn9553(m, h, b+12, u)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto q
	}
	v = h
	w = u
	x = t
	goto k
r:
	t = 1
	if s != t {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	i = f
	goto c
o:
	E = k
	goto p
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn7152(m *base.Module, l0 int32, l1 int32) int32 {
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
	T = *(*int32)(unsafe.Add(a, _consts[50]))
	if T == 0 {
		*(*int32)(unsafe.Add(a, _consts[50])) = 25711880
	} else {
	}
	U = Fn28015(m, k, q)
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
func Fn7378(m *base.Module, l0 int32, l1 int32) {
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
	C = *(*int32)(unsafe.Add(a, _consts[51]))
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if C == D {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[52]))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if E == F {
		goto d
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
h:
	n = 1
	o = *(*int32)(unsafe.Add(a, _consts[31]))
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
	Fn9530(m, r, s, 0, u, t)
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
	O = Fn9268(m, f, b+15)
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
	Fn8929(m, w, 8192, 8935752, w)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[53]))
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
	Fn9529(m, i, h)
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
	Fn11880(m, 8931361, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
n:
	Fn9537(m, 1, 8869190, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
o:
	c = Fn28022(m, b+15)
	a = m.M
	d = Fn9490(m, c&-8+24)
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
func Fn7429(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, p, G, g, H, q, r, I, s, h, t, J, K, u, v int32
	var w, x, y, z, L, b, A, B, C, c, d, e, f, N, O, P int32
	var Q, i, D, E, R, j, n, S, o, T, U, V, W, X, F, Y int32
	_ = W
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l-4) <= 4294967292 {
		goto g
	}
	g = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H != 6 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s != 0 {
		h = s
		goto e
	}
	u = 0
i:
	v = 1
	if l == v {
		goto j
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if w == 3 {
		b = v
		goto f
	}
	x = 2
	if w != x {
		goto k
	}
	b = 0
f:
	if l != 3 {
		i = b
		goto c
	}
	A = l0 + 80
	B = 9
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if C == B {
		goto l
	}
	if C == 1 {
		i = b
		goto c
	}
	c = A
	d = 15
	e = B
	f = 3
b:
	Fn9530(m, e, f, 0, d, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return
d:
	Fn9213(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = Fn9269(m, u+16, 8992232, n|8, 0, j)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	F = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	Fn9214(m, j)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return
c:
	D = *(*int32)(unsafe.Add(a, _consts[54]))
	if D != 0 {
		j = D
		n = i
		goto d
	}
	E = Fn9271(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = E
	j = E
	n = i
	goto d
l:
	O = *(*int32)(unsafe.Add(a, _consts[55]))
	P = Fn11511(m, A, 8435396, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = P
	n = b
	goto d
g:
	p = 1
	Fn9529(m, p, 3)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		c = k
		d = k
		e = p
		f = k
		goto b
	}
a:
	return
e:
	t = 16
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	K = Fn28022(m, h+t)
	a = m.M
	if J == K {
		u = h
		goto i
	}
	c = g
	d = t
	e = 9
	f = 1
	goto b
h:
	q = 1
	r = Fn9547(m, g, q)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if r != 0 {
		h = r
		goto e
	}
	c = g
	d = 16
	e = 9
	f = q
	goto b
j:
	i = 0
	goto c
k:
	y = l0 - -64
	z = Fn9550(m, y, 2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if z != 2 {
		b = base.B2i32(z != 0)
		goto f
	}
	c = y
	d = 2
	e = 9
	f = x
	goto b
m:
	U = Fn9256(m, o)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn9235(m, o, 3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	F = 4
	goto n
}
func Fn7639(m *base.Module, l0 int32, l1 int32) {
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
	Fn9530(m, r, t, 0, u, s)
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
	Fn9537(m, 1, 8528136, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return
f:
	q = 1
	Fn9529(m, q, 2)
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
	U = Fn7640(m, d-56, h)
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
	Fn11805(m, G)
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
	b = *(*int32)(unsafe.Add(a, _consts[56]))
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
	X = *(*int32)(unsafe.Add(a, _consts[57]))
	Y = Fn9987(m, X, 8608183, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return
}
func Fn7758(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn9547(m, i, l)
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
	Fn9530(m, g, f, 0, d, e)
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
	u = Fn7756(m, J, K, j)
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
	Fn9529(m, 2, 3)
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
	D = Fn9560(m, c, b+12, b+8, r)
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
	Fn9538(m, 2, 8697383, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
j:
	Q = *(*int32)(unsafe.Add(a, _consts[31]))
	if Q != 0 {
		goto b
	}
	w = 0
	Fn11878(m, w, 8644501, w)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7780(m *base.Module, l0 int32, l1 int32) {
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
	w = Fn9547(m, n, v)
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
	Fn9530(m, z, x, 0, A, y)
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
	l = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[58]))))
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
	i = Fn9464(m)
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
	Fn9529(m, t, t)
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
	K = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[58]))))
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
func Fn7870(m *base.Module, l0 int32, l1 int32) {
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
	Q = Fn9547(m, u, P)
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
	S = Fn9547(m, w, R)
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
	Fn9530(m, Y, W, 0, X, V)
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
	Fn9529(m, O, O)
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
	aG = Fn28008(m, g, aF, n)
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
	o = Fn28008(m, y, aH, ab+ac-y)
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
func Fn8012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, c, p, e, q, r, b, s, f, t, u, g, v, w, x, y int32
	var d, z, A, B, h, C, D, E, i, F, j, G, H, k, I, l int32
	var J, n int32
	_ = p
	o = m.G0
	c = o - 16
	m.G0 = c
	p = 25638380
	e = *(*int32)(unsafe.Add(a, _consts[49]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, _consts[49])) = r
	b = Fn9464(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(f)
	t = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	u = int32(*(*uint16)(unsafe.Add(a, _consts[60])))
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(u)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 25769803776
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(g)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+40))
	x = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, b, 2, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k&64 != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	l = I - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto b
	}
	if k&128 != 0 {
		goto f
	}
	Fn9443(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[49])) = e
	n = 0
g:
	m.G0 = c + 16
	return n
a:
	return 0
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if d == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z < 0 {
		goto d
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	B = A | 16
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(c))) = d
h:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Fn9650(m, C, h, b, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[31]))
	if E != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto h
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = H&-129 | l3
	n = -1
	goto g
j:
	Fn9443(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
i:
	*(*int32)(unsafe.Add(a, _consts[49])) = e
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i&64 != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	j = F - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto c
	}
	if i&128 == 0 {
		goto j
	}
	Fn28045(m, b)
	a = m.M
	goto c
f:
	Fn28045(m, b)
	a = m.M
	goto b
}
func Fn8496(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, s, b, t, u, v, w, x, d, g, k, y, l, z, A, B int32
	var n, c, C, D, h, E, o, e, F, G, H, I, J, K, L, p int32
	var N, q, f, O, P, Q, R, S, T, U, V, r, W, i int32
	_, _, _ = A, I, S
	j = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	u = Fn9565(m, t, 8719928, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if w == 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = d - 32
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k == 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+14)))
	if y != 1 {
		goto c
	}
	l = 0
	Fn11878(m, l, 8917025, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
e:
	x = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	goto f
c:
	A = Fn8495(m, g, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = b + 12
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	c = Fn9498(m, 1, 16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967296
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = Fn8551(m, D, c+8, b+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if h == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p = Fn27664(m, h, L, b+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if p == 0 {
		goto h
	}
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	r = b + 12
	W = *(*int32)(unsafe.Add(a, uint32(r)+8))
	Fn28045(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	i = 3
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	goto b
g:
	o = d - 8
	e = b + 12
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(o))) = F
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(d-4))) = G
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn28045(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	I = Fn8462(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	i = 4
	goto d
h:
	q = d - 8
	f = b + 12
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(q))) = O
	P = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(d-4))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn28045(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	Fn27700(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn8462(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	i = 4
	goto d
}
func Fn8649(m *base.Module, l0 int32) {
	a := m.M
	var j, C, D, b, k, l, E, F, n, d, o, G, H, p, c, I int32
	var q, e, r, J, K, L, N, s, f, O, P, Q, R, t, g, u int32
	var S, T, v, h, w, U, V, x, i, y, W, X, Y, Z, aa, z int32
	var A, B, ab, ac, ad, ae int32
	j = 0
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < j {
		goto b
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	l = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if l != 0 {
		goto c
	}
	d = k
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if o != 0 {
		goto e
	}
	c = d
f:
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if I != 0 {
		goto g
	}
	g = c
h:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if u != 0 {
		goto i
	}
	h = g
j:
	w = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if w != 0 {
		goto k
	}
	i = h
l:
	y = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if y != 0 {
		goto m
	}
	A = i
n:
	B = *(*int32)(unsafe.Add(a, uint32(A)+56))
	if B != 0 {
		goto o
	}
p:
	ae = m.G0
	m.G0 = ae + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	E = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[E].(func(*base.Module, int32, int32))(m, l, b&1)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+716))
		*(*int32)(unsafe.Add(a, uint32(n)+44)) = 0
		d = n
		goto d
	}
a:
	return
e:
	G = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[G].(func(*base.Module, int32, int32))(m, o, b&1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 0
	c = p
	goto f
g:
	q = c
	e = 0
	r = j
q:
	J = *(*int32)(unsafe.Add(a, uint32(q)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J+e)))
	L = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[L].(func(*base.Module, int32, int32))(m, K, b&1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = r + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(s) < uint32(O) {
		q = f
		e = e + 4
		r = s
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[Q].(func(*base.Module, int32, int32))(m, P, b&1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	g = t
	goto h
i:
	S = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[S].(func(*base.Module, int32, int32))(m, u, b&1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	h = v
	goto j
k:
	U = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[U].(func(*base.Module, int32, int32))(m, w, b&1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	i = x
	goto l
m:
	Fn11320(m, y)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+24))
	Z = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[Z].(func(*base.Module, int32, int32))(m, Y, b&1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 0
	A = z
	goto n
o:
	ab = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[ab].(func(*base.Module, int32, int32))(m, B, b&1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	*(*int32)(unsafe.Add(a, uint32(ad)+56)) = 0
	goto p
}
func Fn9256(m *base.Module, l0 int32) int32 {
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
	N = Fn9243(m, l0, 9, 1, b)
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
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
	e = 0
	n = R
g:
	S = *(*int32)(unsafe.Add(a, _consts[63]))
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
	o = Fn8990(m, e+l, y)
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
	i = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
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
	U = Fn9253(m, l0, q, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn9243(m, l0, 9, 2, 0)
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
	j = Fn9240(m, l0, c, 8192)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if j <= 0 {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, _consts[63]))
	if Z != 0 {
		goto n
	}
	B = 0
	r = j
o:
	aa = Fn8990(m, c, r)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	s = B + r
	k = Fn9240(m, l0, c, 8192)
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
	ad = *(*int32)(unsafe.Add(a, _consts[63]))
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
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62]))) = P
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
func Fn9794(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, B, p, C, D, b, j, q, r, E, F, f, c, d, s, t int32
	var u, v, G, g, H, I, J, K, L, N, O, h, w, l, P, Q int32
	var n, R, o, e, i, x, y, S, k, z, T int32
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 0 {
		goto e
	}
	p = Fn11261(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	Fn11270(m, p)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = *(*int32)(unsafe.Add(a, _consts[64]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if r != 0 {
		goto f
	}
	k = j
	z = j
g:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = T + (k - z)
	return
e:
	Fn9528(m)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		return
	}
b:
	return
f:
	E = *(*int32)(unsafe.Add(a, uint32(q)+16))
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = E
	c = j
	d = F + j<<4
	s = r * 24
h:
	t = f + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if u == 0 {
		e = c
		i = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if G&11 != l2 {
		e = c
		i = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if g == 0 {
		e = c
		i = d
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if H == 0 {
		e = c
		i = d
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(I) <= uint32(c) {
		goto i
	}
	h = d
	w = u
j:
	if w&255 == 13 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if Q&64 == 0 {
		n = g
		goto c
	}
	o = 6
d:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	e = c + 1
	i = h + 16
a:
	x = 24
	y = s - x
	if y != 0 {
		f = f + x
		c = e
		d = i
		s = y
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = e
	z = S
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K + (c - J)
	Fn11268(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = O + c<<4
	w = N
	goto j
c:
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = R + 1
	o = 262
	goto d
k:
	l = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if P&64 == 0 {
		n = l
		goto c
	}
	o = 6
	goto d
}
func Fn9877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	at = *(*int32)(unsafe.Add(a, _consts[65]))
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
	L = *(*int32)(unsafe.Add(a, _consts[66]))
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
	aA = Fn28009(m, s+16, l1+16, Q)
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
	T = *(*int32)(unsafe.Add(a, _consts[67]))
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
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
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
	Fn11809(m, l0)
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
	ao = *(*int32)(unsafe.Add(a, _consts[68]))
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
		ak = *(*int32)(unsafe.Add(a, _consts[69]))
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
	av = Fn11774(m, l1)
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
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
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
	aH = Fn9899(m, l, F)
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
func Fn10066(m *base.Module, l0 int32) {
	a := m.M
	var J, b, o, h, K, L, N, O, d, p, i, P, e, Q, R, q int32
	var S, r, s, t, T, u, v, U, w, x, V, W, X, y, c, g int32
	var j, z, k, Y, l, Z, aa, A, ab, B, n, C, D, E, ac, F int32
	var G, ad, ae, H, af, ag, ah, f, ai, aj, I, ak int32
	_, _, _ = Q, Z, ag
	J = m.G0
	b = J - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	h = 8
	K = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if K != 0 {
		e = h
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if base.B2i32(o == 0)&base.B2i32(L == 6) != 0 {
		e = h
		goto c
	}
	N = Fn11751(m, b+8, l0, o)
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
	Q = Fn11745(m, b+8, e, 0)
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
		y = 8710982
	}
v:
	c = y
a:
	g = Fn28022(m, c)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j != 0 {
		goto w
	}
	l = g
x:
	Z = Fn11745(m, b+8, l, 0)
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
	af = *(*int32)(unsafe.Add(a, _consts[72]))
	ag = Fn10008(m, af, 0, 9036275, b)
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
	Fn9443(m, f)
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
	y = 8705109
	goto v
p:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	c = 8493992
	goto a
t:
	c = 8896023
	goto a
s:
	c = 8891287
	goto a
m:
	c = 8414685
	goto a
r:
	c = 8839066
	goto a
q:
	c = 8839331
	goto a
o:
	c = 8869551
	goto a
l:
	c = 8758555
	goto a
k:
	c = 8494133
	goto a
j:
	c = 8459864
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
func Fn10118(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, I, J, k, K, L, l, h, n, N, o, p, q, r int32
	var b, s, t, g, u, v, w, x, i, y, z, A, B, j, C, D int32
	var E, d, F, G, H, O int32
	var P, Q, R int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(f)+20))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if I&1 == 0 {
		goto b
	}
c:
	k = e << 4
	K = *(*int32)(unsafe.Add(a, uint32(f)+44))
	L = *(*int32)(unsafe.Add(a, uint32(f)+60))
	l = K + L
	if c == l {
		goto d
	}
	p = l0 + k
	q = (l - c) << 4
	if c+1 == e {
		goto e
	}
	r = e - c
	b = p
	s = 0
	t = r & -2
f:
	g = b + q
	u = 40
	v = b + u
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(g+u))) = w
	x = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = x
	i = 32
	P = *(*int64)(unsafe.Add(a, uint32(b+i)))
	*(*int64)(unsafe.Add(a, uint32(g+i))) = P
	y = 24
	z = b + y
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(g+y))) = A
	B = 16
	Q = *(*int64)(unsafe.Add(a, uint32(b+B)))
	*(*int64)(unsafe.Add(a, uint32(g+B))) = Q
	*(*int32)(unsafe.Add(a, uint32(z))) = x
	j = A | (s | w)
	C = b - i
	D = t - 2
	if D != 0 {
		b = C
		s = j
		t = D
		goto f
	}
	if r&1 == 0 {
		H = j
		goto g
	}
	E = j
	d = C + 32
h:
	F = q + d
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = G
	R = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(F))) = R
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	H = E | G
g:
	if H&65280 == 0 {
		goto a
	}
i:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = O | 524288
a:
	return
b:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = J + c*28
	goto c
d:
	h = l0 + k + 41
	n = c - e
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if N != 0 {
		goto i
	}
	o = n + 1
	if o != 0 {
		h = h - 16
		n = o
		goto j
	}
	goto a
e:
	E = 0
	d = p + 32
	goto h
}
func Fn10258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = Fn11685(m, b, c)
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
	Fn11804(m, z)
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
	Fn11804(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	G = *(*int32)(unsafe.Add(a, _consts[31]))
	if G != 0 {
		goto j
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto k
	}
	if d < 0 {
		goto l
	}
	J = 25493620
	K = *(*int32)(unsafe.Add(a, _consts[73]))
	l = K - 1
	*(*int32)(unsafe.Add(a, _consts[73])) = l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if l == 0 {
		goto m
	}
n:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if L == 1 {
		q = n
		goto d
	}
	e = n
e:
	return e
f:
	Fn10099(m, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		b = 25638056
		goto g
	}
a:
	return 0
h:
	Fn10101(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = 25638056
	goto i
j:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	return H
d:
	Q = Fn10127(m, l0, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = Q
	goto e
o:
	if 0 <= d {
		goto p
	}
	N = 25493620
	O = *(*int32)(unsafe.Add(a, _consts[73]))
	o = O - 1
	*(*int32)(unsafe.Add(a, _consts[73])) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if o == 0 {
		goto q
	}
r:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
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
	if d < 0 {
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
	*(*int32)(unsafe.Add(a, _consts[73])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto n
p:
	return l1 + 56
q:
	*(*int32)(unsafe.Add(a, _consts[73])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto r
}
func Fn10269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = Fn11685(m, b, c)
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
	Fn11804(m, z)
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
	Fn11804(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	G = *(*int32)(unsafe.Add(a, _consts[31]))
	if G != 0 {
		goto j
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto k
	}
	if d <= 0 {
		goto l
	}
	J = 25493620
	K = *(*int32)(unsafe.Add(a, _consts[73]))
	l = K - 1
	*(*int32)(unsafe.Add(a, _consts[73])) = l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if l == 0 {
		goto m
	}
n:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if L == 1 {
		q = n
		goto d
	}
	e = n
e:
	return e
f:
	Fn10099(m, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		b = 25638056
		goto g
	}
a:
	return 0
h:
	Fn10101(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = 25638056
	goto i
j:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	return H
d:
	Q = Fn10127(m, l0, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = Q
	goto e
o:
	if 0 < d {
		goto p
	}
	N = 25493620
	O = *(*int32)(unsafe.Add(a, _consts[73]))
	o = O - 1
	*(*int32)(unsafe.Add(a, _consts[73])) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if o == 0 {
		goto q
	}
r:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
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
	if d <= 0 {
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
	*(*int32)(unsafe.Add(a, _consts[73])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto n
p:
	return l1 + 56
q:
	*(*int32)(unsafe.Add(a, _consts[73])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto r
}
func Fn10282(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11215(m, d)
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
	Fn11804(m, Y)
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
	j = Fn10107(m, b, f, 2, int32(uint32(H)>>31), c+12)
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
	Fn11804(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10290(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11215(m, e)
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
	Fn10105(m, o, l0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		f = 25638056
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
	E = Fn10107(m, d, f, 8, int32(uint32(D)>>31), c+12)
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
	Fn11804(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10340(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, i, j, C, D, d, k, l, n, o, E, F, f, p, G int32
	var g, H, I, J, b, q, K, L, r, N, O, c, P, Q, R, s int32
	var S, T, t, u, v, U, h, w, V, e, W, x, y, z, X, Y int32
	var Z int64
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = l0 + i
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if C == 0 {
		goto g
	}
	d = j
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + l
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if o == 0 {
		goto i
	}
	f = n
	p = o
j:
	if p&255 == 6 {
		goto k
	}
	g = Fn11650(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if g != 0 {
		b = g
		q = g
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if I&6 == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = J
	z = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0+y)+8)) = z
b:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = m.G0
	m.G0 = Y + 32
	return X + 56
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10105(m, i, l0)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		d = 25638056
		goto h
	}
a:
	return 0
i:
	Fn10105(m, l, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	f = 25638056
	p = F
	goto j
d:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if K == 10 {
		goto m
	}
	r = d
n:
	N = *(*int32)(unsafe.Add(a, uint32(k)+20))
	O = *(*int32)(unsafe.Add(a, uint32(N)+24))
	c = m.T0[O].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, q, r, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Q&64 != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	s = R - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto c
	}
	Fn9443(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if T == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t&65280 == 0 {
		e = c
		goto e
	}
	if t&255 == 10 {
		goto o
	}
	h = c
p:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = V + 1
	e = h
e:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0+x))) = Z
	y = x
	z = W
	goto l
k:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	b = 0
	q = G
	goto d
m:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	r = L + 8
	goto n
o:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = u + 8
	U = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if U == 0 {
		e = v
		goto e
	}
	h = v
	goto p
}
func Fn10388(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn9465(m)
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
	Fn11215(m, w)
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
	Fn11804(m, b)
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
func Fn10726(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn11655(m, h)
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
	Fn9443(m, d)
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
	Fn10105(m, l, l0)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
		h = 25638056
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
	J = *(*int32)(unsafe.Add(a, _consts[31]))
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
	Fn9486(m, g)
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
func Fn10878(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10870(m, g, i, b, l1, l0)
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
	Fn9443(m, c)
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
	Fn10105(m, l, l0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		d = 25638056
		goto f
	}
a:
	return 0
i:
	h = Fn11650(m, d)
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
	Fn10322(m, e, d, l1, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
l:
	Fn10099(m, l0)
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
	Fn10436(m, f, r, l1, l0)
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
	Fn10436(m, f, 0, l1, l0)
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
func Fn10882(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, F, n, G, H, I, o, p, J, K, g, L, N, O, b, P int32
	var d, Q, q, R, h, i, r, s, t, e, u, f, v, c, S, j int32
	var T, w, U, x, V, W, X, Y, y, Z, z, aa, ab, A, B, ac int32
	var ad, ae, C, D, af, E, ag, ah, k int32
	_, _ = aa, ad
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if G != 8 {
		c = l
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = *(*int32)(unsafe.Add(a, uint32(H+I)))
	if o == 0 {
		goto g
	}
	b = o
h:
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	d = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if b == d {
		goto i
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if Q&1 != 0 {
		goto j
	}
	t = d
k:
	e = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(e == b)
	if e == b {
		f = u
		goto b
	}
	if e != 0 {
		t = e
		goto k
	}
	f = u
b:
	v = f
l:
	c = v
a:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if T == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	x = U - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11804(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
d:
	X = *(*int32)(unsafe.Add(a, _consts[31]))
	if X != 0 {
		goto m
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if y != 18 {
		goto n
	}
	if c != 0 {
		goto o
	}
	aa = 25493620
	ab = *(*int32)(unsafe.Add(a, _consts[73]))
	A = ab - 1
	*(*int32)(unsafe.Add(a, _consts[73])) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if A == 0 {
		goto p
	}
q:
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if ac == 1 {
		E = B
		goto e
	}
	k = B
f:
	return k
g:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	K = *(*int32)(unsafe.Add(a, uint32(p)+16))
	g = Fn10043(m, J, K, 128)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	if g == 0 {
		c = l
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(N+O))) = g
	b = g
	goto h
c:
	return 0
i:
	c = 1
	goto a
j:
	q = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if q == 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+288))
	h = R
	i = q - 1
s:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = base.B2i32(r == b)
	if r == b {
		f = s
		goto b
	}
	if i != 0 {
		h = h + 4
		i = i - 1
		goto s
	}
	f = s
	goto b
r:
	v = 0
	goto l
m:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	return Y
e:
	ag = Fn10127(m, l0, E)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	k = ag
	goto f
t:
	if c == 0 {
		goto u
	}
	ad = 25493620
	ae = *(*int32)(unsafe.Add(a, _consts[73]))
	C = ae - 1
	*(*int32)(unsafe.Add(a, _consts[73])) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if C == 0 {
		goto v
	}
w:
	af = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if af != 1 {
		k = D
		goto f
	}
	E = D
	goto e
n:
	if y == 34 {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto x
	}
	z = 2
y:
	*(*int32)(unsafe.Add(a, uint32(l0+Z)+8)) = z
	return l1 + 28
x:
	z = 3
	goto y
o:
	return l1 + 56
p:
	*(*int32)(unsafe.Add(a, _consts[73])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto q
u:
	return l1 + 56
v:
	*(*int32)(unsafe.Add(a, _consts[73])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto w
}
func Fn10907(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, v, w, d, f, g, x, h, i, y, j, k, z, A, B int32
	var C, D, E, F, b, G, H, l, I, n, J, K, o, p, L, N int32
	var O, q, r, P, s, Q, R, e, c, S int32
	_, _ = J, N
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + w
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if f != 8 {
		goto g
	}
	h = d
h:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(v)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = j & 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	A = *(*int32)(unsafe.Add(a, uint32(i)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+40))
	C = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, y, k, z+j&-2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	b = C ^ k
c:
	G = *(*int32)(unsafe.Add(a, _consts[31]))
	if G != 0 {
		goto i
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if l != 18 {
		goto j
	}
	if b != 0 {
		goto k
	}
	J = 25493620
	K = *(*int32)(unsafe.Add(a, _consts[73]))
	o = K - 1
	*(*int32)(unsafe.Add(a, _consts[73])) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if o == 0 {
		goto l
	}
m:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if L == 1 {
		s = p
		goto d
	}
	e = p
e:
	c = e
a:
	S = m.G0
	m.G0 = S + 32
	return c
f:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = F & 1
	goto c
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = E & 1
	goto c
g:
	if f != 10 {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if x != 8 {
		goto o
	}
	h = g + 8
	goto h
b:
	return 0
i:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = H
	goto a
d:
	Q = Fn10127(m, l0, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	e = Q
	goto e
p:
	if b == 0 {
		goto q
	}
	N = 25493620
	O = *(*int32)(unsafe.Add(a, _consts[73]))
	q = O - 1
	*(*int32)(unsafe.Add(a, _consts[73])) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if q == 0 {
		goto r
	}
s:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if P != 1 {
		e = r
		goto e
	}
	s = r
	goto d
j:
	if l == 34 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto t
	}
	n = 2
u:
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = n
	c = l1 + 28
	goto a
t:
	n = 3
	goto u
k:
	c = l1 + 56
	goto a
l:
	*(*int32)(unsafe.Add(a, _consts[73])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
q:
	c = l1 + 56
	goto a
r:
	*(*int32)(unsafe.Add(a, _consts[73])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto s
}
func Fn11025(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11021(m, c, g, l0)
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
	Fn11804(m, D)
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
	Fn11804(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	K = *(*int32)(unsafe.Add(a, _consts[31]))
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
	O = 25493620
	P = *(*int32)(unsafe.Add(a, _consts[73]))
	o = P - 1
	*(*int32)(unsafe.Add(a, _consts[73])) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if o == 0 {
		goto k
	}
l:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if Q == 1 {
		s = p
		goto d
	}
	f = p
e:
	return f
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = Fn11020(m, w, g, l0)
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
	U = Fn10127(m, l0, s)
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
	R = 25493620
	S = *(*int32)(unsafe.Add(a, _consts[73]))
	q = S - 1
	*(*int32)(unsafe.Add(a, _consts[73])) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if q == 0 {
		goto o
	}
p:
	T = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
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
	*(*int32)(unsafe.Add(a, _consts[73])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
n:
	return l1 + 56
o:
	*(*int32)(unsafe.Add(a, _consts[73])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
}
func Fn11291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	I = Fn11775(m, l1+16, H)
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
	T = Fn11295(m, l0, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto f
	}
	goto d
o:
	P = Fn11274(m, l0, 0)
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
	J = Fn11273(m, l0, 0)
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
func Fn11339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, s, l, f, t, g, h, u, n, i, v, j, k, w, o int32
	var e, p, x, q, r, y, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = *(*int32)(unsafe.Add(a, uint32(l3)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = s & 4
	if l != 0 {
		goto c
	}
	i = 3
	if uint32(d) <= uint32(b) {
		c = i
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = b
	k = v + b*24 + 8
d:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if w != 0 {
		e = j
		p = i
		goto b
	}
	o = j + 1
	if d != o {
		j = o
		k = k + 24
		goto d
	}
	c = i
a:
	return c
b:
	if uint32(d) <= uint32(e) {
		c = p
		goto a
	}
	if l != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = x + e*24
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if r != 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
g:
	c = 2
	goto a
c:
	f = 3
	if uint32(d) <= uint32(b) {
		c = f
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = b
	h = t + b<<4 + 8
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if u != 0 {
		e = g
		p = f
		goto b
	}
	n = g + 1
	if d != n {
		g = n
		h = h + 16
		goto h
	}
	c = f
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	return 1
}
func Fn11381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn11380(m, X, z, l0, 0, l3)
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
	Fn11320(m, v)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn9487(m, P)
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
	Fn11380(m, K, q, l0, L, l3)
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
func Fn11476(m *base.Module, l0 int32) {
	a := m.M
	var f, g, h, i, j, k, l, n, o, p, q, r, s int64
	var t, u, d, v, w, x, y, z, A, B, C, c, D, E, F, G int32
	var H, b, I, J, e, K int32
	f = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, _consts[76])) = f
	g = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, _consts[77])) = g
	h = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, _consts[78])) = h
	Fn11759(m, 25642756)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	*(*int64)(unsafe.Add(a, _consts[79])) = i
	j = *(*int64)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, _consts[80])) = j
	Fn11759(m, 25642792)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, _consts[81])) = k
	l = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, _consts[82])) = l
	d = 25642772
	Fn11744(m, d, 8524, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn11743(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, _consts[83])) = x
	n = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	*(*int64)(unsafe.Add(a, _consts[84])) = n
	o = *(*int64)(unsafe.Add(a, uint32(l0)+44))
	*(*int64)(unsafe.Add(a, _consts[85])) = o
	y = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, _consts[86])) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, _consts[87])) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, _consts[88])) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Fn9842(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[89]))
	if c == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if c == D {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	p = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	*(*int64)(unsafe.Add(a, _consts[90])) = p
	F = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, _consts[91])) = F
	q = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	*(*int64)(unsafe.Add(a, _consts[92])) = q
	r = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	*(*int64)(unsafe.Add(a, _consts[93])) = r
	s = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, _consts[94])) = s
	G = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, _consts[95])) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, _consts[96])) = H
	b = *(*int32)(unsafe.Add(a, _consts[97]))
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
	Fn9443(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, _consts[97])) = 0
	goto e
}
func Fn12011(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, k, l, g, n, h, b, u, i, v, o, d, w, f, p int32
	var q, r, c, x, s, y, z, A, t, B int32
	_, _ = z, B
	e = l1 & -24577
	j = l0 - 1
	switch j {
	case 0, 1:
		goto c
	case 2:
		goto d
	default:
	}
e:
	if uint32(j) < 3 {
		goto f
	}
	n = 5
g:
	*(*int32)(unsafe.Add(a, _consts[40])) = n
	return -1
a:
	b = Fn12042(m, 8484166, 67108864, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto h
	}
	if 0 <= b {
		goto i
	}
	t = -1
j:
	return t
b:
	if g != 0 {
		h = g
		goto a
	}
	goto e
d:
	if e == 6 {
		h = 3
		goto a
	}
	if e == 5 {
		goto k
	}
	l = 0
l:
	g = l
	goto b
c:
	if e == 6 {
		h = 1
		goto a
	}
	if e == 5 {
		goto m
	}
	k = 0
n:
	g = k
	goto b
m:
	k = 2
	goto n
k:
	l = 4
	goto l
f:
	n = 66
	goto g
o:
	B = Fn27779(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[40])) = 48
	return -1
h:
	return 0
i:
	i = *(*int32)(unsafe.Add(a, _consts[98]))
	if b < i {
		goto p
	}
	if i != 0 {
		goto q
	}
	o = 64
r:
	d = o
s:
	if d <= b {
		d = d << 1
		goto s
	}
	w = *(*int32)(unsafe.Add(a, _consts[99]))
	f = Fn28047(m, w, d*12)
	a = m.M
	if f == 0 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, _consts[98]))
	q = (d - p) * 12
	if q != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, _consts[98])) = d
	*(*int32)(unsafe.Add(a, _consts[99])) = f
	r = f
v:
	c = r + b*12
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(x)
	s = m.Gophper.Sock_open(m, b, h)
	a = m.M
	if s != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	A = int32(uint32(l1)>>14) & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(A)
	t = b
	goto j
p:
	v = *(*int32)(unsafe.Add(a, _consts[99]))
	r = v
	goto v
q:
	o = i
	goto r
t:
	base.MemoryFill(m, f+p*12, int32(0), q)
	goto u
w:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(y)
	z = Fn27779(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[40])) = s
	return -1
}
func Fn12571(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, _consts[100]))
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
	p = Fn28022(m, l0)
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
func Fn12896(m *base.Module, l0 int32) {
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
	Fn12287(m, u, 0)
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
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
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
	N = *(*int32)(unsafe.Add(a, _consts[1]))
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
	I = *(*int32)(unsafe.Add(a, _consts[1]))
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
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	m.T0[E].(func(*base.Module, int32))(m, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto z
A:
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	m.T0[G].(func(*base.Module, int32))(m, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto B
r:
	Fn12287(m, s, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto s
i:
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	m.T0[U].(func(*base.Module, int32))(m, w)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto j
k:
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	m.T0[W].(func(*base.Module, int32))(m, x)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto l
m:
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	m.T0[Y].(func(*base.Module, int32))(m, y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto n
o:
	Fn12868(m, z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn12946(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, E, F, f, s, G, t, u, H, v, I, J, K, L, g int32
	var h, N, b, O, P, Q, R, S, T, w, U, V, W, d, e, i int32
	var j, x, X, y, c, Y, k, Z, aa, l, n, z, ab, ac, A, B int32
	var C, D, o, ad, p, ae int32
	q = -1
	if l1 == 0 {
		p = q
		goto e
	}
	if l2 == 0 {
		p = q
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if E <= r {
		goto f
	}
	g = r
g:
	if 0 < g {
		goto h
	}
	o = g
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = o + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(ad+o<<2))) = l2
	p = 1
e:
	return p
c:
	Fn12940(m, l0, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	return 0
f:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = 4
	s = Fn12687(m, F, f, l1+f, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	if s == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = L
	goto g
d:
	return 0
j:
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u == t {
		goto k
	}
	v = t
l:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = I + 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, u, v, J, 19, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	return -1
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = H
	goto l
h:
	h = 0
m:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(N+h<<2)))
	if b == 0 {
		goto a
	}
	if l2 == b {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if O != P {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Q != R {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if S != T {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w != U {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if V != W {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d != e {
		goto n
	}
	k = w
o:
	if k <= 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	l = Z
	n = aa
	z = k
p:
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if ab != ac {
		goto a
	}
	A = 4
	B = z - 1
	if B != 0 {
		l = l + A
		n = n + A
		z = B
		goto p
	}
	goto c
q:
	o = D
	goto i
a:
	C = h + 1
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C < D {
		h = C
		goto m
	}
	goto q
n:
	if d == e {
		goto r
	}
	if d == 0 {
		goto s
	}
	if e == 0 {
		goto t
	}
	i = d
	j = e
u:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if x != X {
		goto v
	}
	y = 1
	if x != 0 {
		i = i + y
		j = j + y
		goto u
	}
	c = 1
b:
	if c == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	k = Y
	goto o
r:
	c = 1
	goto b
s:
	c = 0
	goto b
t:
	c = 0
	goto b
v:
	c = 0
	goto b
}
func Fn13111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, s, t, c, I, j, u, k, l, v, J, w, h, x, d int32
	var y, K, L, N, O, P, n, Q, z, R, S, A, B, e, T, o int32
	var C, p, q, D, U, E, i, F, f, G, V, W, X, Y, Z, r int32
	var aa, H, ab, ac int32
	_, _ = L, W
	g = m.G0
	b = g + -64
	m.G0 = b
	if l2|l3 == 0 {
		goto a
	}
	if l3 == 1073741824 {
		goto a
	}
	if l3 == 0 {
		goto i
	}
	if uint32(l2) <= uint32(l3) {
		goto a
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if B == A {
		f = A
		goto e
	}
	e = B
j:
	T = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if T != 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = 8514583
	if o == C {
		goto k
	}
	if o == 0 {
		goto l
	}
	p = o
	q = C
m:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if D != U {
		goto n
	}
	E = 1
	if D != 0 {
		p = p + E
		q = q + E
		goto m
	}
	i = 1
c:
	if i == 0 {
		goto f
	}
	f = e
e:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	V = *(*int32)(unsafe.Add(a, uint32(f)+20))
	W = Fn13005(m, g+-4, G, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9260946
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	r = 0
	Fn13013(m, l0, f, 3043, 2, r, r, r, 9341294, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	m.T0[ab].(func(*base.Module, int32))(m, H)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
a:
	m.G0 = b - -64
	return
i:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if t == s {
		d = s
		goto g
	}
	c = t
o:
	I = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if I != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = 8514573
	if j == u {
		goto p
	}
	if j == 0 {
		goto q
	}
	k = j
	l = u
r:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v != J {
		goto s
	}
	w = 1
	if v != 0 {
		k = k + w
		l = l + w
		goto r
	}
	h = 1
d:
	if h == 0 {
		goto h
	}
	d = c
g:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	L = Fn13005(m, g+-4, y, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 9207146
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	n = 0
	Fn13013(m, l0, d, 3044, 2, n, n, n, 9341294, g+-32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	m.T0[R].(func(*base.Module, int32))(m, z)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto a
t:
	d = 0
	goto g
h:
	x = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if x != 0 {
		c = x
		goto o
	}
	goto t
p:
	h = 1
	goto d
q:
	h = 0
	goto d
s:
	h = 0
	goto d
b:
	return
u:
	f = 0
	goto e
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if F != 0 {
		e = F
		goto j
	}
	goto u
k:
	i = 1
	goto c
l:
	i = 0
	goto c
n:
	i = 0
	goto c
}
func Fn13394(m *base.Module, l0 int32) int32 {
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
	ag = Fn16118(m)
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
	O = Fn13395(m, l0)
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
	x = Fn16118(m)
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
	Z = Fn14304(m, i, 45, t, b)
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
	ad = Fn14032(m, l0)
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
func Fn13641(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, f, s, t, u, b, v, w, x, g, y, z, A, B, C int32
	var D, E, h, F, G, H, d, I, J, K, i, L, N, O, P, Q int32
	var R, j, S, T, U, k, V, W, X, Y, l, c, Z, aa, n, ab int32
	var ac, ad, o, ae, af, ag, ah, ai, p, aj, e, ak, al int32
	_, _, _, _, _, _ = t, z, G, T, ac, ak
	if l1 == 0 {
		goto d
	}
	b = Fn14296(m, 23331332)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	B = Fn14304(m, b, 108, 3, l1)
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
	Fn15026(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15027(m, 8989168, 208, 8831236)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 20, 124, j, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn14297(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return 0
d:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8989168, 177, 8831236)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 20, 786690, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn14297(m, 0)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		return 0
	}
a:
	return 0
e:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8989168, 183, 8831236)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 20, 524295, g, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn14297(m, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
f:
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8989168, 188, 8831236)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 20, 524290, h, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn14297(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return 0
b:
	ak = Fn14297(m, b)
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
	Fn15665(m, c)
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
	X = Fn17031(m, b, V, W)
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
	O = Fn16215(m, b, J, K, L, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = 524297
	c = O
	goto c
i:
	Fn15026(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn15027(m, 8989168, 212, 8831236)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 20, l, n, n)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn14297(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return 0
j:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = Fn13640(m, af, c, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	p = ah
	goto k
}
func Fn13746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	w = Fn13449(m, l0)
	a = m.M
	k = w & 255
	if uint32(k) <= 14 {
		goto e
	}
	c = j
f:
	y = Fn15176(m, c)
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
	C = Fn13597(m, l0, b+112, 64, b+40)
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
	T = Fn15562(m, R, S, y, b, i, q, b+112, q, l3, 128, b+44)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto b
	}
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15027(m, 8987953, 314, 8973551)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
m:
	r = 0
	Fn13998(m, l0, 80, 786691, r, r)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	Fn15911(m, b+48, 64)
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
	A = Fn28022(m, d)
	a = m.M
	n = A
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = 8549627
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
	N = Fn13741(m, J, K, c, l0+1528, 23326156, 8, h, h, o, L, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		i = o
		goto d
	}
	Fn15026(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15027(m, 8987953, 117, 8885431)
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
func Fn13924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2053, 8625834)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	Fn13998(m, l0, 50, 353, o, o)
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
	Fn15026(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2066, 8625834)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	u = 0
	Fn13998(m, l0, 50, 359, u, u)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		return 0
	}
a:
	return 0
h:
	Fn15026(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2059, 8625834)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = 0
	Fn13998(m, l0, 47, 352, p, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return 0
f:
	Fn15026(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2084, 8625834)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	x = 0
	Fn13998(m, l0, 50, 353, x, x)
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
func Fn13955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn15026(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	Fn15027(m, 8979220, d, 8625782)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	v = 0
	Fn13998(m, l0, 50, e, v, v)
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
func Fn14140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn14162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var r, c, s, k, l, t, u, v, h, w, b, x, y, z, A, n int32
	var B, C, D, o, p, E, F, G, i, H, I, j, J, K, L, e int32
	var N, O, P, Q, R, S, T, U, q, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, d, af, ag, f, ah, g int32
	_, _, _, _, _, _ = C, K, P, R, W, Z
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	if l1 != 0 {
		goto g
	}
h:
	l = Fn15661(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l != 0 {
		b = l
		goto d
	}
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8979433, 106, 8412792)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 13, 524294, h, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = h
c:
	m.G0 = c + 16
	return g
d:
	x = Fn15662(m, b, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto i
	}
	C = Fn15030(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = *(*int32)(unsafe.Add(a, uint32(o)+96))
	if p != 0 {
		goto j
	}
	i = o
k:
	H = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if H == 0 {
		goto l
	}
m:
	j = Fn14168(m, c+12, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if j == 0 {
		goto n
	}
	e = Fn15482(m, j, l4, l5)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14170(m, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if e != 0 {
		goto o
	}
	P = Fn15033(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = b
b:
	if l1 != 0 {
		goto p
	}
e:
	Fn15665(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
q:
	g = 0
	goto c
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k != 0 {
		b = k
		goto d
	}
	goto h
a:
	return 0
f:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ah
	if l1 == 0 {
		g = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	g = f
	goto c
i:
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8979433, 114, 8412792)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 13, 163, n, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = b
	goto b
o:
	Fn15665(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn15031(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn15488(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn15676(m, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ab == ad {
		f = e
		goto f
	}
	d = e
	goto b
r:
	W = Fn15033(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = b
	goto f
j:
	E = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, b, c+12, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = G
	goto k
s:
	R = Fn15033(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8979433, 142, 8412792)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 13, 524301, q, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = b
	goto b
l:
	I = *(*int32)(unsafe.Add(a, uint32(i)+160))
	if I == 0 {
		goto s
	}
	goto m
n:
	K = Fn15033(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = b
	goto b
p:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	if af == d {
		goto q
	}
	goto e
	goto e
}
func Fn14697(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, b, O, P, y, f, l, Q, R, S, g, n, c, T, d, z int32
	var o, p, U, A, q, B, V, C, r, h, D, E, W, F, G, e int32
	var s, H, X, I, i, Y, Z, t, u, v, aa, ab, ac, J, K, ad int32
	var L, j, k, ae, af, w, ag, x int32
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = Fn14690(m, l1, N)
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
	T = Fn28022(m, c)
	a = m.M
	d = Fn28010(m, c, 44, T+1)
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
	i = Fn15905(m, e+1, 8987399, 90)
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
	aa = Fn16147(m, t, n, u)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15908(m, v, 8987399, 99)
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
	Fn15026(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn15027(m, 8987399, k, 8474771)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 13, j, w, w)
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
	V = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[101]))))
	C = base.B2i32(8&V != 0)
	goto n
p:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[101]))))
	F = base.B2i32(8&W != 0)
	goto q
s:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[101]))))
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
func Fn15581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var p, d, e, q, r, s, h, t, j, u, v, w, x, y, z, A int32
	var B, k, C, D, E, F, G, H, I, l, J, f, K, L, N, O int32
	var P, i, Q, R, S, g, T, U, V, W, X, Y, Z, aa, n, ab int32
	var ac, ad, o, ae, af, ag, b, c, ah, ai int32
	_, _ = L, R
	p = m.G0
	d = p - 96
	m.G0 = d
	e = Fn14139(m, 23350952, l3)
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
	w = Fn16144(m, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn15191(m, 2, w, 0, d+12)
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
	F = Fn16143(m, d+16, 80, E, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F <= 0 {
		goto e
	}
	f = Fn15145(m, l7, d+16, l8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	R = Fn15031(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = 0
	T = Fn15127(m, l0, f, g, g, l6)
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
	X = Fn15164(m, l0, W)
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
	Fn15124(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn14193(m, e, 23350952)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		m.G0 = d + 96
		return b
	}
a:
	return 0
c:
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8990008, 128, 8419949)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 6, 114, h, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = 0
	c = h
	goto b
d:
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8990008, 135, 8419949)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 6, 124, k, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = 0
	c = j
	goto b
e:
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8990008, 143, 8419949)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 6, 107, l, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	b = 0
	c = j
	goto b
f:
	L = Fn15033(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15027(m, 8990008, 151, 8419949)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 6, 107, i, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	b = 0
	c = i
	goto b
g:
	Fn15026(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn15027(m, 8990008, 160, 8419949)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 6, 122, n, n)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	b = g
	c = f
	goto b
}
func Fn15833(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn16060(m, l0, c, d)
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
	Fn16060(m, l0, c, d)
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
func Fn15976(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = Fn15977(m, l0, d+12, 4)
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
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	Fn15027(m, 8978721, 476, 9193102)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	k = 0
	Fn15028(m, 15, 786690, k, k)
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
	s = Fn15977(m, l0, d+12, 4)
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
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	Fn15027(m, 8978721, 537, 9193102)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	i = 0
	Fn15028(m, 15, 129, i, i)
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
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	Fn15027(m, 8978721, 533, 9193102)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	h = 0
	Fn15028(m, 15, 130, h, h)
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
func Fn16042(m *base.Module, l0 int32) {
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
	Fn16032(m, l0, 0)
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
	Fn15901(m, l0, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn14728(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15908(m, I, 8986368, 780)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15908(m, K, 8986368, 781)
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
	Fn16527(m, d, 10145)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Fn16110(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn16110(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn16110(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15908(m, l0, 8986368, 787)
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
	Fn15908(m, B, 8986368, 765)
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
	q = Fn16111(m, 25698460, 9773)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[102]))
	if s == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[103]))
	if g != 0 {
		goto m
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn15908(m, z, 8986368, 760)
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
	v = *(*int32)(unsafe.Add(a, _consts[104]))
	w = Fn15804(m, v, c)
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 10144
	goto j
}
func Fn16243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Q = Fn16144(m, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 162 {
		goto k
	}
	aj = Fn16242(m, l0, l1, l2, b+16, b+12, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn15027(m, 8982230, 348, 8973475)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 35, 109, n, n)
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
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8982230, 321, 8973475)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 35, 108, k, k)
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
	Fn14640(m, h)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto e
k:
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	h = Fn14139(m, 23351152, T)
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
	d = Fn16144(m, aa)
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
	ad = Fn16242(m, l0, l1, l2, b+16, b+12, i)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto s
	}
	Fn15026(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn15027(m, 8982230, 341, 8973475)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 35, 109, v, v)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn14640(m, h)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	e = 0
	goto c
t:
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15027(m, 8982230, 334, 8973475)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	t = 0
	Fn15028(m, 35, 524556, t, t)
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
	c = 23374192
	goto b
D:
	c = 23374184
	goto b
A:
	c = 23374176
	goto b
z:
	c = 23374168
	goto b
y:
	c = 23374160
	goto b
x:
	c = 23374152
	goto b
C:
	c = 23374144
	goto b
B:
	c = 23374136
	goto b
F:
	c = 23374128
	goto b
G:
	c = 23374120
	goto b
H:
	c = 23374112
	goto b
I:
	c = 23374104
	goto b
J:
	c = 23374096
	goto b
K:
	c = 23374088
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
		c = 23374080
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
func Fn16536(m *base.Module, l0 int32) int32 {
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
	Fn16017(m, h)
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
	Fn16535(m, e)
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
	Y = m.T0[X].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, W, 10406, c+8, 9737, h)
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
	Fn16515(m, j)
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
	Fn16017(m, h)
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
func Fn16590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, d, i, j, b, q, r, s, k, l, t, u, v, g, w, x int32
	var h, y, f, z, A, B, C, D, E, F, e, G, n, H, I, J int32
	var K, L, N, O, o, P, Q, c int32
	p = m.G0
	d = p - 16
	m.G0 = d
	switch l1 - 3 {
	case 0:
		goto d
	case 1:
		goto e
	default:
		c = 0
	}
b:
	m.G0 = d + 16
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	o = 0
	P = Fn16592(m, l0, d+4, o, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = P
	goto b
d:
	i = 1
	if l2 == 0 {
		c = i
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = Fn15906(m, 12, 8986206, 138)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	r = Fn15919(m, l2, 8986206, 145)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if l6 == 0 {
		goto g
	}
	u = Fn15919(m, l6, 8986206, 148)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	g = Fn16533(m, l2, l5, l6)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g == 0 {
		f = 0
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x == 0 {
		f = g
		goto c
	}
	h = g
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if y != 0 {
		goto i
	}
	f = h
c:
	Fn16538(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15908(m, A, 8986206, 118)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15908(m, C, 8986206, 119)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15908(m, b, 8986206, 120)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		c = 0
		goto b
	}
a:
	return 0
f:
	c = 0
	goto b
i:
	Fn16538(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if j == 0 {
		goto j
	}
	n = j
k:
	H = Fn16524(m, n, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if 0 < H {
		c = i
		goto b
	}
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15908(m, J, 8986206, 118)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15908(m, L, 8986206, 119)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15908(m, b, 8986206, 120)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = 0
	goto b
g:
	k = 0
	l = Fn16533(m, l2, l5, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l != 0 {
		h = l
		goto h
	}
	f = k
	goto c
j:
	e = Fn16511(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if e != 0 {
		goto m
	}
n:
	if e == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	n = e
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 10453
	goto n
}
func Fn16640(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn16527(m, V, 9610)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = r
	goto c
d:
	g = 0
	c = Fn16823(m, g, f)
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
	z = Fn16853(m, j, c, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto o
	}
	Fn15908(m, c, 8987467, 58)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto e
	}
a:
	return 0
j:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8987467, 49, 9121868)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 34, 524301, h, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = g
	goto c
k:
	j = 8890707
	goto n
l:
	i = 8890707
	goto m
o:
	Fn15908(m, c, 8987467, 54)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8987467, 55, 9121868)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 34, 524299, k, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = Fn16812(m, 0, l, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if n != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
		goto g
	}
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8987467, 63, 9121868)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 34, 524299, o, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
h:
	d = Fn16858(m, 0, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if d == 0 {
		goto p
	}
	Q = Fn16853(m, 8719089, d, b+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto q
	}
	Fn15908(m, d, 8987467, 79)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto i
p:
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8987467, 72, 9121868)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 34, 524301, q, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
q:
	Fn15908(m, d, 8987467, 76)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16644(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, C, r, D, E, s, c, t, g, F, u, G, H, k, l, I int32
	var J, R, K, S, T, d, U, V, v, W, X, Y, Z, L, aa, ab int32
	var ac, ad, b, n, ae, af, N, ag, O, w, o, ah, ai, aj, p, ak int32
	var h, q, al, e, am, P, x, y, z, A, an, ao, Q, ap, i, j int32
	var aq, ar, B int32
	f = 0
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == f {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	D = 8823826
	E = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if E == 0 {
		goto h
	}
	s = r + 1
	c = D
	t = 7
	g = E
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if g != F {
		k = c
		l = g
		goto c
	}
	if F == 0 {
		k = c
		l = g
		goto c
	}
	if t == 0 {
		k = c
		l = g
		goto c
	}
	u = 1
	G = c + u
	H = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if H != 0 {
		s = s + u
		c = G
		t = t - u
		g = H
		goto i
	}
	k = G
	l = 0
c:
	I = k
	J = l
j:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if J-R == 0 {
		goto k
	}
	T = Fn28015(m, r, 8823908)
	a = m.M
	if T != 0 {
		B = f
		goto d
	}
	d = Fn14198(m, 23566888)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if d == 0 {
		B = -1
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	v = Fn16604(m, l1, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if v == 0 {
		goto l
	}
	ab = Fn16875(m, d, v)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn16605(m, l1, v)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	Fn17054(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ab == 0 {
		i = n
		j = b
		goto b
	}
	if b == 0 {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	N = af
n:
	if N <= 0 {
		i = n
		j = b
		goto b
	}
	if b == 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	O = ag
p:
	w = O - 1
	o = 0
	if b == o {
		p = o
		goto e
	}
	if w < 0 {
		p = o
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if ah <= w {
		p = o
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+w<<2)))
	p = aj
e:
	ak = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ak != 0 {
		goto q
	}
	h = 0
	q = b
r:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if al != 0 {
		goto s
	}
	e = Fn14198(m, 23554644)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	if e == 0 {
		goto t
	}
	if h != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	P = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	return P
d:
	return B
b:
	Fn16527(m, i, 301)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn16527(m, j, 10497)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	B = -1
	goto d
f:
	Fn15026(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn15027(m, 8987310, y, 8824669)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Q = 0
	Fn15028(m, 34, A, Q, Q)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	i = x
	j = z
	goto b
g:
	x = 0
	y = 74
	z = f
	A = 124
	goto f
q:
	x = n
	y = 108
	z = b
	A = 161
	goto f
h:
	I = D
	J = 0
	goto j
k:
	K = Fn16646(m, l1, C)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if K != 0 {
		h = K
		q = f
		goto r
	}
	i = 0
	j = f
	goto b
a:
	return 0
l:
	Fn17054(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn15027(m, 8987310, 92, 8824669)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	L = 0
	Fn15028(m, 34, 150, L, L)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return -1
m:
	N = -1
	goto n
o:
	O = -1
	goto p
s:
	x = h
	y = 115
	z = q
	A = 160
	goto f
t:
	i = h
	j = q
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	return 1
}
func Fn16960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, q, b, r, s, t, u, v, h, c, w, x, y, i, z, j int32
	var A, B, C, D, k, E, l, d, F, n, G, H, I, J, o, K int32
	var L, p, N, O, e, f, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if g != 0 {
		goto i
	}
j:
	b = Fn15906(m, 12, 8986842, 70)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	if l0 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = Fn16144(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 746 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 0 {
		j = h
		goto e
	}
	c = Fn16514(m, 10718)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	if c != 0 {
		j = c
		goto e
	}
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8986842, 85, 8851970)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 34, 524299, i, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	Fn15908(m, b, 8986842, 129)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	return 0
i:
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(g) <= uint32(q) {
		goto d
	}
	goto j
a:
	return 0
c:
	if l4 == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if l != 0 {
		n = l
		goto g
	}
	d = Fn16511(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if d != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = d
	if d != 0 {
		n = d
		goto g
	}
	o = 99
p:
	Fn15026(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15027(m, 8986842, o, 8851970)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 34, 524303, p, p)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if l0 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == O {
		goto q
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f - 1
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = base.B2i32(P != 0) | base.B2i32(f < 3)
h:
	goto b
k:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	goto c
e:
	A = Fn16524(m, j, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto c
	}
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8986842, 89, 8851970)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 34, 524303, k, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 10719
	goto m
f:
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = I + 1
	if l2 == 0 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = J + 1
	return b
g:
	G = Fn16524(m, n, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto f
	}
	o = 103
	goto p
n:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 10720
	goto o
r:
	return b
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto b
}
func Fn17245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
			N = int64(*(*uint32)(unsafe.Add(a, uint32(base.I32_wrap_i64(h)&15<<2)+uint32(_consts[105]))))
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
				Q = int64(*(*uint32)(unsafe.Add(a, uint32(base.I32_wrap_i64(b)&q<<2)+uint32(_consts[105]))))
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
func Fn17282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn18798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Y, Z, aa, ab, ac, ad, c, ae, af, A, ag, B, ah, ai, aj, C int32
	var ak, D, al, b, am, an, k, ao, f, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, E, F, aA, G, l, aB, g, H, h, n, o, I int32
	var J, aC, aD, p, q, r, K, aE, aF, s, aG, aH, L, N, aI, aJ int32
	var O, aK, P, aL, Q, aM, R, t, aN, i, S, j, u, v, T, U int32
	var aO, aP, w, x, y, V, aQ, aR, z, aS, aT, W, X, aU, d, e int32
	var aV int32
	Y = m.G0
	m.G0 = Y - 32
	Z = m.G0
	if Z < 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aa != 0 {
		d = -2
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	ad = Fn14403(m, ac)
	a = m.M
	c = base.I32_div_s(ad+7, int32(8))
	if l1 == 0 {
		goto m
	}
	if l2 == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(c) <= uint32(ah) {
		goto e
	}
	Fn15026(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn15027(m, 8981710, 317, 8790283)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	C = 0
	Fn15028(m, 57, 217, C, C)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	e = 0
c:
	aV = m.G0
	m.G0 = aV + 32
	return e
l:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = d
	goto c
m:
	if c == 0 {
		goto n
	}
	B = 0
	if l2|l4 == B {
		d = B
		goto b
	}
	if l2 != 0 {
		goto o
	}
p:
	if l4 == 0 {
		d = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = c
	e = 1
	goto c
n:
	Fn15026(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn15027(m, 8981710, 299, 8790283)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	A = 0
	Fn15028(m, 57, 158, A, A)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		e = 0
		goto c
	}
a:
	return 0
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	goto p
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = *(*int32)(unsafe.Add(a, uint32(D)+4))
	b = Fn14381(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if b != 0 {
		goto q
	}
r:
	d = 0
	goto b
q:
	Fn14384(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = Fn14386(m, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	f = Fn14386(m, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ar = Fn14411(m, k, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto d
	}
	at = Fn14497(m, k, 3)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto d
	}
	av = Fn14748(m, f, k, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto d
	}
	ax = Fn14496(m, f, 2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto d
	}
	if c < 0 {
		goto s
	}
	az = Fn14419(m, f, l3, c, 0, 1)
	a = m.M
	E = az
t:
	if b != 0 {
		goto u
	}
f:
	Fn14383(m, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if c != E {
		d = 0
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = Fn16438(m, c, l3, l1, aJ, 3)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	P = 0
	if base.B2i32(P < O)&base.B2i32(c == O) == P {
		goto v
	}
	if l2 != 0 {
		goto w
	}
x:
	if l4 == 0 {
		d = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = c
	e = 1
	goto c
d:
	if b != 0 {
		goto y
	}
g:
	Fn14383(m, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto r
s:
	E = -1
	goto t
u:
	F = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if F != 0 {
		goto z
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	G = aA - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = *(*int32)(unsafe.Add(a, uint32(aB+G<<2)))
	if uint32(l) <= uint32(g) {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = l - g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H - h
	n = 1
	o = (H - n) & 15
	if h&n == 0 {
		p = h
		q = o
		goto i
	}
	I = 1
	J = h - I
	if o != 0 {
		p = J
		q = o - I
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	p = J
	q = 15
i:
	if l == g+n {
		goto h
	}
	r = q
	K = p
A:
	if r == 0 {
		goto B
	}
	s = r - 1
C:
	if s != 0 {
		goto D
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	L = 15
E:
	N = K - 2
	if N != 0 {
		r = L
		K = N
		goto A
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F - 1
	goto f
B:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	s = 15
	goto C
D:
	L = s - 1
	goto E
v:
	Fn15911(m, l3, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	e = 0
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	goto x
y:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if Q != 0 {
		goto F
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	R = aM - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = *(*int32)(unsafe.Add(a, uint32(aN+R<<2)))
	if uint32(t) <= uint32(i) {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = t - i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S - j
	u = 1
	v = (S - u) & 15
	if j&u == 0 {
		w = j
		x = v
		goto k
	}
	T = 1
	U = j - T
	if v != 0 {
		w = U
		x = v - T
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	w = U
	x = 15
k:
	if t == i+u {
		goto j
	}
	y = x
	V = w
G:
	if y == 0 {
		goto H
	}
	z = y - 1
I:
	if z != 0 {
		goto J
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	W = 15
K:
	X = V - 2
	if X != 0 {
		y = W
		V = X
		goto G
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	goto g
F:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q - 1
	goto g
H:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	z = 15
	goto I
J:
	W = z - 1
	goto K
}
func Fn18915(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn15438(m, j, k, 0, l)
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
	b = Fn15440(m, c)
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
	x = Fn18766(m, c, b, f, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto f
	}
c:
	Fn15439(m, c)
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
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8977326, 707, 8688184)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 57, 524304, d, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto d
i:
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8977326, 716, 8688184)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 57, 524304, e, e)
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
	B = Fn16356(m, z, b, A, 0)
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
	V = Fn15406(m, T, c+9, b, U)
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
	R = Fn15437(m, P, c+9, b, Q)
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
	Fn15434(m, c+9, b)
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
	Fn15407(m, c+9, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = Fn15906(m, 32, 8977227, 68)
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
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8977227, 491, 8688227)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 57, 524345, h, h)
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
	Fn17135(m, c)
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
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8977227, 500, 8688227)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 57, 158, d, d)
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
	Fn15915(m, C, D, 8977227, 93)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn15908(m, F, 8977227, 94)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn17135(m, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15908(m, b, 8977227, 97)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return 0
h:
	J = Fn15129(m, l)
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
	Fn15026(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn15027(m, 8977227, 513, 8688227)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 57, 786691, r, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return 0
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15915(m, N, O, 8977227, 93)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn15908(m, Q, 8977227, 94)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn17135(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15908(m, b, 8977227, 97)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn19196(m *base.Module, l0 int32, l1 int32) int32 {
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
	K = Fn15981(m, f, J)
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
	Fn15026(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15027(m, 8965148, t, 8613666)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	Fn15028(m, 57, 252, 8909657, s)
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
	F = Fn28015(m, 8775263, g+1)
	a = m.M
	if F == 0 {
		goto l
	}
	goto f
j:
	E = Fn28015(m, 8553643, g+1)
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
	D = Fn28015(m, 8553643, g+1)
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
	N = Fn15981(m, d, y)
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
	P = Fn15981(m, e, A)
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
func Fn19786(m *base.Module, l0 int32, l1 int32) {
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
func Fn19963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, p, q, c, r, s, t, u, v, w, x, y, z, g, A int32
	var d, B, C, h, D, E, F, G, H, I, J, K, L, N, O, e int32
	var i, j, k, l, P, Q, R, S, f int32
	var n, T, U, V int64
	_, _, _ = u, B, F
	o = m.G0
	b = o - 80
	m.G0 = b
	if l1 != 0 {
		goto d
	}
e:
	p = 1
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(p)
b:
	q = *(*int32)(unsafe.Add(a, _consts[107]))
	c = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, 8695161, 67108864, 420)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c < 0 {
		goto f
	}
	if 2 < uint32(c) {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, _consts[108]))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8695161
	Fn19918(m, 28, 8956074, b - -64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[107]))
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, 8710500, 67108864, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if 0 <= y {
		goto b
	}
h:
	g = b + 72
	A = m.G0
	d = A - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	n = 1000000000
	B = Fn27780(m, 0, n, d+8)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(d)+8))
	U = base.I64_div_u_s(T, n)
	if g != 0 {
		goto i
	}
j:
	m.G0 = d + 16
	V = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2))) = V
	C = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = C
	f = 12
c:
	m.G0 = b + 80
	return f
d:
	base.MemoryFill(m, l2, int32(0), l1)
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	h = *(*int32)(unsafe.Add(a, _consts[109]))
	D = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, b+48)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D | 1
	F = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, c, 2, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
k:
	H = *(*int32)(unsafe.Add(a, _consts[110]))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, c, l2, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I < 0 {
		goto l
	}
m:
	L = *(*int32)(unsafe.Add(a, _consts[108]))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		f = l1
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[40]))
	i = *(*int32)(unsafe.Add(a, _consts[50]))
	if i == 0 {
		goto n
	}
	k = i
o:
	if uint32(e) <= 76 {
		goto p
	}
	l = 0
q:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[111]))))
	Q = *(*int32)(unsafe.Add(a, uint32(k)+20))
	R = Fn27883(m, P+24459168, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+16))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8799028
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = 47328
	Fn19918(m, 4106, 8579304, b)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		f = l1
		goto c
	}
a:
	return 0
f:
	s = *(*int32)(unsafe.Add(a, _consts[40]))
	if s == 27 {
		goto b
	}
	goto h
i:
	*(*int64)(unsafe.Add(a, uint32(g))) = U
	goto j
l:
	K = *(*int32)(unsafe.Add(a, _consts[40]))
	if K == 27 {
		goto k
	}
	goto m
n:
	j = 25711880
	*(*int32)(unsafe.Add(a, _consts[50])) = j
	k = j
	goto o
p:
	l = e
	goto q
}
func Fn20257(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, x, y, z, f, A, h, k, B, C, c, D, E, e, F, b int32
	var d, G, g, H, l, I, p, J, K, L, N, n, O, P, Q, R int32
	var S, T, U, i, r, q, s int32
	var V, t, W, u, j, X, v, Y, Z, w, aa int64
	o = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	y = *(*int32)(unsafe.Add(a, uint32(x)+52))
	z = *(*int32)(unsafe.Add(a, _consts[112]))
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
	p = Fn20253(m, b)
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
	Fn19977(m, b)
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
	T = *(*int32)(unsafe.Add(a, _consts[113]))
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
func Fn20295(m *base.Module, l0 int32, l1 int32) {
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
	B = Fn28022(m, e)
	a = m.M
	f = B + 1
	h = base.I64_extend_i32_u(f)
	if b != 0 {
		goto k
	}
	E = Fn19930(m, h)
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
	G = *(*int32)(unsafe.Add(a, _consts[114]))
	if G != 0 {
		goto m
	}
n:
	P = *(*int32)(unsafe.Add(a, _consts[115]))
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
	r = *(*int32)(unsafe.Add(a, _consts[114]))
	if r != 0 {
		goto o
	}
p:
	z = *(*int32)(unsafe.Add(a, _consts[115]))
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
	Fn19923(m, b, c)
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
	s = *(*int32)(unsafe.Add(a, _consts[116]))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 25704416
	w = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = w - t
	x = 25704452
	y = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = y - 1
	goto p
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	goto f
k:
	C = Fn19943(m, b, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = C
	goto l
m:
	H = *(*int32)(unsafe.Add(a, _consts[116]))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 25704416
	L = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = L - I
	N = 25704452
	O = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = O - 1
	goto n
}
func Fn20360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	A = Fn20332(m, l0, l1, l2, 0)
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
	y = Fn20332(m, l0, l1, l2, 0)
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
	F = Fn20332(m, l0, l1, l2, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	return F
}
func Fn20437(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, d, k, l, n, o, p, q, r, s, t, u, v, b int32
	var c, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, e int32
	var f, g int64
	_, _, _, _ = p, r, H, J
	Fn20442(m, l0+168)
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
	k = *(*int32)(unsafe.Add(a, _consts[114]))
	if k != 0 {
		goto g
	}
h:
	t = *(*int32)(unsafe.Add(a, _consts[115]))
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
	l = *(*int32)(unsafe.Add(a, _consts[116]))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 25704416
	q = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = q - n
	r = 25704452
	s = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = s - 1
	goto h
d:
	D = *(*int32)(unsafe.Add(a, _consts[114]))
	if D != 0 {
		goto j
	}
k:
	L = *(*int32)(unsafe.Add(a, _consts[115]))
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
	Fn19923(m, c, b)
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
	E = *(*int32)(unsafe.Add(a, _consts[116]))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 25704416
	I = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = I - F
	J = 25704452
	K = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = K - 1
	goto k
}
func Fn20564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, k, B, C, l, D, f, b, E, F, G, H, n, g, o, p int32
	var e, c, q, r, I, J, K, s, L, N, O, h, t, u, v, i int32
	var w, x, P, Q, R, d, y, z, j, S, T int32
	_ = B
	A = l3
	k = 0
	B = Fn20544(m, l0, 151, l1, k, k, l2, -7)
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
func Fn20980(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, e, r, c, s, g, j, d, k, l, t, u, v, w, b, x int32
	var y, h, n, i, z, o, A, B, f, C, p, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S int32
	_, _, _ = E, K, N
	q = m.G0
	e = q - 16
	m.G0 = e
	if l1 <= 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = Fn20981(m, l0, r, base.B2i32(l1 != 1))
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	if l1 == 1 {
		goto d
	}
	g = l2 + 4
	j = l1 - 1
f:
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
		goto b
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	l = 514
	if k&l != l {
		goto e
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if t != 1 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b = u
g:
	if b == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if x != 36 {
		goto h
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if y == 0 {
		goto b
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+39)) = uint8(n)
	i = Fn20443(m, c, h, b+n, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if base.B2i32(4294967291 <= uint32(i))&base.B2i32(i != -2) == 0 {
		goto i
	}
	Fn20454(m, l0, b, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	Fn20477(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	m.G0 = e + 16
	return
a:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	f = Fn19948(m, 9064470, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l0 == 0 {
		goto b
	}
	if f != 0 {
		goto j
	}
	Fn20064(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
d:
	Fn20982(m, l0, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
e:
	if k&1 != 0 {
		goto b
	}
	v = Fn19937(m, d, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = v
	goto g
i:
	o = j - 1
	if o == 0 {
		goto d
	}
	g = g + 4
	j = o
	goto f
j:
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = Fn19988(m, D, f, -1, p, -1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[114]))
	if G != 0 {
		goto k
	}
l:
	P = *(*int32)(unsafe.Add(a, _consts[115]))
	m.T0[P].(func(*base.Module, int32))(m, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
k:
	H = *(*int32)(unsafe.Add(a, _consts[116]))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 25704416
	L = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = L - I
	N = 25704452
	O = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = O - 1
	goto l
}
func Fn21162(m *base.Module, l0 int32) int32 {
	a := m.M
	var aO, k, z, l, O, aP, n, b, aQ, P, o, Q, A, R, S, T int32
	var c, d, B, U, V, W, C, X, p, Y, t, Z, D, aa, ab, E int32
	var u, ac, ad, ae, af, ag, ah, aR, ai, e, aS, q, f, g, F, aj int32
	var ak, al, G, am, r, an, v, ao, H, ap, aq, I, w, ar, as, at int32
	var au, av, aw, aT, ax, h, aU, ay, aV, i, J, az, aA, aB, K, aC int32
	var s, aD, x, aE, L, aF, aG, N, y, aH, aI, aJ, aK, aL, aM, aW int32
	var aN, j, aX int32
	var aY, aZ int64
	aO = m.G0
	k = aO - 16
	m.G0 = k
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	o = *(*int32)(unsafe.Add(a, uint32(z)))
	Q = int32(*(*int8)(unsafe.Add(a, uint32(o)+1)))
	A = Q & 255
	if 0 <= Q {
		goto g
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(o)+2)))
	S = R & 255
	if 0 <= R {
		goto h
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(o)+3)))
	if 0 <= T {
		goto i
	}
	c = o + 1
	d = k + 8
	B = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= B {
		goto j
	}
	U = 255
	V = B & U
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	C = W & U
	if 0 <= W {
		goto k
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	p = (X&127 | V<<14) & 2080895
	if 0 <= X {
		goto l
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	t = (C<<14 | Y&127) & 2080895
	if 0 <= Y {
		goto m
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	D = Z | p<<14
	aa = base.I32_extend8_s(Z)
	if 0 <= aa {
		goto n
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	E = ab&255 | t<<14
	u = t | p<<7
	if 0 <= ab {
		goto o
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	ad = ac&255 | D<<14
	if 0 <= ac {
		goto p
	}
	af = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	ag = af&255 | E<<14
	ah = ad & 2080895
	if 0 <= af {
		goto q
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	ai = 15
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ag<<8&532709120|(aR|ah<<(uint(ai)%32))) | base.I64_extend_i32_u(int32(uint32(aa)>>3)&ai|u<<4)<<32
	e = 9
a:
	aS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aS & 2147483647
	q = e + 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	f = q + o
	g = l0 + 24
	F = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 0 <= F {
		goto r
	}
	aj = 255
	ak = F & aj
	al = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	G = al & aj
	if 0 <= al {
		goto s
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	r = (am&127 | ak<<14) & 2080895
	if 0 <= am {
		goto t
	}
	an = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	v = (G<<14 | an&127) & 2080895
	if 0 <= an {
		goto u
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	H = ao | r<<14
	ap = base.I32_extend8_s(ao)
	if 0 <= ap {
		goto v
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(f)+5)))
	I = aq&255 | v<<14
	w = v | r<<7
	if 0 <= aq {
		goto w
	}
	ar = int32(*(*int8)(unsafe.Add(a, uint32(f)+6)))
	as = ar&255 | H<<14
	if 0 <= ar {
		goto x
	}
	au = int32(*(*int8)(unsafe.Add(a, uint32(f)+7)))
	av = au&255 | I<<14
	aw = as & 2080895
	if 0 <= au {
		goto y
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	ax = 15
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(av<<8&532709120|(aT|aw<<(uint(ax)%32))) | base.I64_extend_i32_u(int32(uint32(ap)>>3)&ax|w<<4)<<32
	h = 9
b:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = h + aU
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ay
e:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.G0 = k + 16
	return aX
z:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aV + n + 1
	i = k + 8
	J = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= J {
		goto A
	}
	az = 255
	aA = J & az
	aB = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	K = aB & az
	if 0 <= aB {
		goto B
	}
	aC = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	s = (aC&127 | aA<<14) & 2080895
	if 0 <= aC {
		goto C
	}
	aD = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	x = (K<<14 | aD&127) & 2080895
	if 0 <= aD {
		goto D
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	L = aE | s<<14
	aF = base.I32_extend8_s(aE)
	if 0 <= aF {
		goto E
	}
	aG = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	N = aG&255 | x<<14
	y = x | s<<7
	if 0 <= aG {
		goto F
	}
	aH = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	aI = aH&255 | L<<14
	if 0 <= aH {
		goto G
	}
	aK = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	aL = aK&255 | N<<14
	aM = aI & 2080895
	if 0 <= aK {
		goto H
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aN = 15
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aL<<8&532709120|(aW|aM<<(uint(aN)%32))) | base.I64_extend_i32_u(int32(uint32(aF)>>3)&aN|y<<4)<<32
	j = 9
c:
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	aZ = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aY + aZ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j + l + n
	goto e
f:
	O = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if l < O {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto e
I:
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	n = 0
K:
	b = n + (aP + l)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aQ != 0 {
		goto z
	}
	P = n + 1
	if l-O+P != 0 {
		n = P
		goto K
	}
	goto J
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A
	q = 2
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A<<7&16256 | S
	q = 3
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = S<<7&16256 | A<<14&2080768 | T
	q = 4
	goto d
j:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(B) & 255
	e = 1
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(V<<7&16256 | C)
	e = 2
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(p | C<<7&16256)
	e = 3
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(t | p<<7)
	e = 4
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(D|t<<7) | base.I64_extend_i32_u(int32(uint32(p)>>18))<<32
	e = 5
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(E|D<<7&266354560) | base.I64_extend_i32_u(int32(uint32(u)>>18))<<32
	e = 6
	goto a
p:
	ae = 7
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ad&-266354561|E<<(uint(ae)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(u)>>11))<<32
	e = ae
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ag&-266354561|ah<<7) | base.I64_extend_i32_u(int32(uint32(u)>>4))<<32
	e = 8
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(F) & 255
	h = 1
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(ak<<7&16256 | G)
	h = 2
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(r | G<<7&16256)
	h = 3
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(v | r<<7)
	h = 4
	goto b
v:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(H|v<<7) | base.I64_extend_i32_u(int32(uint32(r)>>18))<<32
	h = 5
	goto b
w:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(I|H<<7&266354560) | base.I64_extend_i32_u(int32(uint32(w)>>18))<<32
	h = 6
	goto b
x:
	at = 7
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(as&-266354561|I<<(uint(at)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(w)>>11))<<32
	h = at
	goto b
y:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(av&-266354561|aw<<7) | base.I64_extend_i32_u(int32(uint32(w)>>4))<<32
	h = 8
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(J) & 255
	j = 1
	goto c
B:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aA<<7&16256 | K)
	j = 2
	goto c
C:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(s | K<<7&16256)
	j = 3
	goto c
D:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(x | s<<7)
	j = 4
	goto c
E:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(L|x<<7) | base.I64_extend_i32_u(int32(uint32(s)>>18))<<32
	j = 5
	goto c
F:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(N|L<<7&266354560) | base.I64_extend_i32_u(int32(uint32(y)>>18))<<32
	j = 6
	goto c
G:
	aJ = 7
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aI&-266354561|N<<(uint(aJ)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(y)>>11))<<32
	j = aJ
	goto c
H:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aL&-266354561|aM<<7) | base.I64_extend_i32_u(int32(uint32(y)>>4))<<32
	j = 8
	goto c
}
func Fn21209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn21320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aJ, aK, b, aL, aM, j, t, K, u, L, N, aN, c, d, O, v int32
	var P, Q, R, S, T, U, V, w, W, X, Y, Z, aO, aP, aQ, aR int32
	var n, o, aS, x, e, k, aT, aU, l, y, aa, z, ab, ac, aV, f int32
	var g, ad, A, ae, af, ag, ah, ai, aj, ak, B, al, am, an, ao, aW int32
	var aX, aY, aZ, p, q, a0, ap, aq, a1, h, i, ar, C, as, at, au int32
	var av, aw, ax, ay, D, az, aA, aB, aC, a2, a3, a4, a5, r, s, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi float32
	var E, aD, aE, F, G, aF, aG, H, I, aH, aI, J float64
	aJ = m.G0
	m.G0 = aJ - 32
	aK = m.G0
	if aK < 0 {
		goto j
	}
	if 2 <= l2 {
		goto k
	}
l:
	a6 = m.G0
	m.G0 = a6 + 32
	return
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b = int32(uint32(l2) >> 1)
	aL = m.G0
	m.G0 = aL - 32
	aM = m.G0
	if aM < 0 {
		goto m
	}
	if 2 <= b {
		goto n
	}
o:
	aS = m.G0
	m.G0 = aS + 32
	x = b << 2
	e = l1 + x
	k = l2 - b
	aT = m.G0
	m.G0 = aT - 32
	aU = m.G0
	if aU < 0 {
		goto p
	}
	if 2 <= k {
		goto q
	}
r:
	a0 = m.G0
	m.G0 = a0 + 32
	if x != 0 {
		goto s
	}
t:
	ap = l3 << 3
	aq = 0
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	h = aq
	i = aq
d:
	ar = 2
	C = i << (uint(ar) % 32)
	as = *(*int32)(unsafe.Add(a, uint32(e+C)))
	at = 48
	au = l4 + as*at + ap
	av = 12
	aw = au + av
	ax = 8
	ay = au + ax
	D = h << (uint(ar) % 32)
	az = *(*int32)(unsafe.Add(a, uint32(l5+D)))
	aA = l4 + az*at + ap
	aB = aA + av
	aC = aA + ax
	if a1 == 0 {
		goto u
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	I = base.F64_convert_i32_s(a4)
	aH = base.F64_convert_i32_s(a2)
	aI = base.F64_convert_i32_s(a3)
	J = base.F64_convert_i32_s(a5)
v:
	if h == b {
		goto a
	}
	if i == k {
		goto e
	}
	if base.F64_lt(I, J) != 0 {
		goto e
	}
	if base.F64_ne(I, J) != 0 {
		goto a
	}
	if base.F64_gt(aH, aI) == 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1+D+C))) = az
	r = h + 1
	s = i
w:
	if r < b {
		h = r
		i = s
		goto d
	}
	if s < k {
		h = r
		i = s
		goto d
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	j = int32(uint32(b) >> 1)
	Fn21320(m, l0, l1, j, l3, l4, l5)
	a = m.M
	t = j << 2
	K = l1 + t
	u = b - j
	Fn21320(m, l0, K, u, l3, l4, l5)
	a = m.M
	if t != 0 {
		goto x
	}
y:
	L = l3 << 3
	N = 0
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	c = N
	d = N
f:
	O = 2
	v = d << (uint(O) % 32)
	P = *(*int32)(unsafe.Add(a, uint32(K+v)))
	Q = 48
	R = l4 + P*Q + L
	S = 12
	T = R + S
	U = 8
	V = R + U
	w = c << (uint(O) % 32)
	W = *(*int32)(unsafe.Add(a, uint32(l5+w)))
	X = l4 + W*Q + L
	Y = X + S
	Z = X + U
	if aN == 0 {
		goto z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(T)))
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	aR = *(*int32)(unsafe.Add(a, uint32(V)))
	E = base.F64_convert_i32_s(aQ)
	aD = base.F64_convert_i32_s(aO)
	aE = base.F64_convert_i32_s(aP)
	F = base.F64_convert_i32_s(aR)
A:
	if c == j {
		goto b
	}
	if d == u {
		goto g
	}
	if base.F64_lt(E, F) != 0 {
		goto g
	}
	if base.F64_ne(E, F) != 0 {
		goto b
	}
	if base.F64_gt(aD, aE) == 0 {
		goto b
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1+w+v))) = W
	n = c + 1
	o = d
B:
	if n < j {
		c = n
		d = o
		goto f
	}
	if o < u {
		c = n
		d = o
		goto f
	}
	goto o
x:
	base.MemoryCopy(m, l5, l1, t)
	goto y
z:
	a7 = *(*float32)(unsafe.Add(a, uint32(T)))
	a8 = *(*float32)(unsafe.Add(a, uint32(Y)))
	a9 = *(*float32)(unsafe.Add(a, uint32(Z)))
	ba = *(*float32)(unsafe.Add(a, uint32(V)))
	E = base.F64_promote_f32(a9)
	aD = base.F64_promote_f32(a7)
	aE = base.F64_promote_f32(a8)
	F = base.F64_promote_f32(ba)
	goto A
b:
	*(*int32)(unsafe.Add(a, uint32(l1+w+v))) = P
	n = c
	o = d + 1
	goto B
p:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	l = int32(uint32(k) >> 1)
	Fn21320(m, l0, e, l, l3, l4, l5)
	a = m.M
	y = l << 2
	aa = e + y
	z = k - l
	Fn21320(m, l0, aa, z, l3, l4, l5)
	a = m.M
	if y != 0 {
		goto C
	}
D:
	ab = l3 << 3
	ac = 0
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	f = ac
	g = ac
h:
	ad = 2
	A = g << (uint(ad) % 32)
	ae = *(*int32)(unsafe.Add(a, uint32(aa+A)))
	af = 48
	ag = l4 + ae*af + ab
	ah = 12
	ai = ag + ah
	aj = 8
	ak = ag + aj
	B = f << (uint(ad) % 32)
	al = *(*int32)(unsafe.Add(a, uint32(l5+B)))
	am = l4 + al*af + ab
	an = am + ah
	ao = am + aj
	if aV == 0 {
		goto E
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ai)))
	aX = *(*int32)(unsafe.Add(a, uint32(an)))
	aY = *(*int32)(unsafe.Add(a, uint32(ao)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	G = base.F64_convert_i32_s(aY)
	aF = base.F64_convert_i32_s(aW)
	aG = base.F64_convert_i32_s(aX)
	H = base.F64_convert_i32_s(aZ)
F:
	if f == l {
		goto c
	}
	if g == z {
		goto i
	}
	if base.F64_lt(G, H) != 0 {
		goto i
	}
	if base.F64_ne(G, H) != 0 {
		goto c
	}
	if base.F64_gt(aF, aG) == 0 {
		goto c
	}
i:
	*(*int32)(unsafe.Add(a, uint32(e+B+A))) = al
	p = f + 1
	q = g
G:
	if p < l {
		f = p
		g = q
		goto h
	}
	if q < z {
		f = p
		g = q
		goto h
	}
	goto r
C:
	base.MemoryCopy(m, l5, e, y)
	goto D
E:
	bb = *(*float32)(unsafe.Add(a, uint32(ai)))
	bc = *(*float32)(unsafe.Add(a, uint32(an)))
	bd = *(*float32)(unsafe.Add(a, uint32(ao)))
	be = *(*float32)(unsafe.Add(a, uint32(ak)))
	G = base.F64_promote_f32(bd)
	aF = base.F64_promote_f32(bb)
	aG = base.F64_promote_f32(bc)
	H = base.F64_promote_f32(be)
	goto F
c:
	*(*int32)(unsafe.Add(a, uint32(e+B+A))) = ae
	p = f
	q = g + 1
	goto G
s:
	base.MemoryCopy(m, l5, l1, x)
	goto t
u:
	bf = *(*float32)(unsafe.Add(a, uint32(aw)))
	bg = *(*float32)(unsafe.Add(a, uint32(aB)))
	bh = *(*float32)(unsafe.Add(a, uint32(aC)))
	bi = *(*float32)(unsafe.Add(a, uint32(ay)))
	I = base.F64_promote_f32(bh)
	aH = base.F64_promote_f32(bf)
	aI = base.F64_promote_f32(bg)
	J = base.F64_promote_f32(bi)
	goto v
a:
	*(*int32)(unsafe.Add(a, uint32(l1+D+C))) = as
	r = h
	s = i + 1
	goto w
}
func Fn21413(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn12032(m, g, k, base.I32_wrap_i64(int64(0)))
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
	Fn21519(m, l1, l0, 8779114, 0)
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
	H = *(*int32)(unsafe.Add(a, _consts[40]))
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
	G = Fn22204(m, 0)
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
	Fn21519(m, l1, l0, 8949826, 0)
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
	Fn21519(m, l1, l0, 8779232, 0)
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
	Fn21519(m, l1, l0, 8949784, 0)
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
func Fn21473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, c, x, y, l, n, o, b, z, A, d, e, p, f, B, C int32
	var D, g, E, q, F, G, r, h, H, s, i, t, I, u, J, K int32
	var j, L, v, N, O, P, Q, R, k, S, T int32
	var U, V, W, X, Y, Z, aa int64
	w = m.G0
	c = w - 32
	m.G0 = c
	if l0 == 0 {
		goto b
	}
	if l3 == 0 {
		goto i
	}
j:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if y == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if l != 0 {
		o = l
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if n != 0 {
		o = n
		goto c
	}
	d = l1
d:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	p = e & 1
	if p == 0 {
		goto l
	}
m:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+440))
	if q&8388608 != 0 {
		goto n
	}
	r = q
o:
	h = r | l3
	H = *(*int32)(unsafe.Add(a, uint32(l1)+1029))
	s = H & 134217728
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if i != 0 {
		goto p
	}
	if s == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if v != 0 {
		goto q
	}
f:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aa
	Fn21517(m, l1, 8886813, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	Fn21461(m, d, l2, (h^-1)&1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
r:
	if p != 0 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	R = Q & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(R)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if k == 0 {
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if S&32 == 0 {
		goto b
	}
	Fn21499(m, k, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
i:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+444))
	if x != 0 {
		goto b
	}
	goto j
k:
	d = l1
	goto d
c:
	b = *(*int32)(unsafe.Add(a, uint32(o)+144))
	if l1 != b {
		goto s
	}
t:
	d = b
	goto d
s:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = Y
	z = *(*int32)(unsafe.Add(a, uint32(b)+1029))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+1029))
	*(*int32)(unsafe.Add(a, uint32(b)+1029)) = z&-1073741825 | A&1073741824
	goto t
l:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if f == 0 {
		g = e
		goto g
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if B&32 == 0 {
		g = e
		goto g
	}
	Fn21497(m, f, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	g = D
g:
	E = g | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(E)
	goto m
a:
	return
n:
	Fn21470(m, l0, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+440))
	r = G
	goto o
p:
	if s == 0 {
		j = i
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if t != 0 {
		goto u
	}
v:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Z
	if h&1 != 0 {
		goto w
	}
	u = 8641818
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	Fn21517(m, l1, 8886728, c+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = K
h:
	Fn21471(m, j+368, l1, l2, h&1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto r
u:
	I = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if I <= 0 {
		j = i
		goto h
	}
	goto v
w:
	u = 8754742
	goto x
q:
	N = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if N <= 0 {
		goto e
	}
	goto f
	goto f
}
func Fn21753(m *base.Module, l0 int32, l1 int32) int32 {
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
	A = *(*int32)(unsafe.Add(a, _consts[119]))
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
func Fn21815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ae = Fn28022(m, d)
	a = m.M
	f = Fn28010(m, d, 47, ae+t)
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
	A = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[120]))))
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
	U = 9021096
s:
	V = U
t:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	if e != 0 {
		goto u
	}
	W = 9357320
v:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W
	if e != 0 {
		goto w
	}
	X = 9357320
x:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	r = Fn21687(m, 8557755, b+32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if r == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	Y = Fn21784(m, l0, l1, 8580673, b+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, _consts[121]))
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
	ax = *(*int32)(unsafe.Add(a, _consts[122]))
	if ax <= 0 {
		goto a
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9021096
	ay = *(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	Fn21526(m, l0, 9006936, b)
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
	L = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[120]))))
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
	U = 9020917
	goto s
u:
	W = e
	goto v
w:
	X = 9300121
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
	aw = *(*int32)(unsafe.Add(a, _consts[122]))
	if 0 < aw {
		goto A
	}
	goto a
	goto a
}
func Fn22013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bS = 9225784
	bT = m.G0
	t = bT - 32
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = aq
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = aq
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(t))) = aq
	as = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	if as == 0 {
		goto w
	}
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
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
	cp = Fn22175(m, 2, n, d, P+1)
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
	at = 9225785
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
	b1 = *(*int32)(unsafe.Add(a, _consts[126]))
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
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[127]))))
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
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[127]))))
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
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[127]))))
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
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[127]))))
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
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[127]))))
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
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[127]))))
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
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[127]))))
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
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[127]))))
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
	bO = Fn28022(m, d)
	a = m.M
	cr = 0
	*(*uint8)(unsafe.Add(a, uint32(d+bO+1))) = uint8(cr)
	bP = bO
	goto E
}
func Fn22266(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, u, b, v, c, d, w, T, U, e, V, x, W, X, Y, y int32
	var z, Z, aa, ab, A, B, ac, ad, ae, p, q, r, C, D, E, F int32
	var h, s, af, ag, i, ah, G, H, I, j, k, J, K, L, f, l int32
	var ai, N, aj, ak, g, al, O, am, an, ao, ap, t, P, Q, R, n int32
	var S, aq, ar, as, at int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	b = int32(uint32(u+7) >> 3)
	if b == 0 {
		j = l1
		k = l2
		goto a
	}
	v = b & 3
	if 25 <= uint32(u) {
		goto c
	}
	D = l1
	E = l2
d:
	F = v
	h = D
	s = E
e:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	i = 1
	ah = af + int32(uint32(ag)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ah)
	G = h + i
	H = s + i
	I = F - i
	if I != 0 {
		F = I
		h = G
		s = H
		goto e
	}
	j = G
	k = H
a:
	if b == o {
		goto b
	}
	J = 0 - b
	if b+1 != o {
		goto f
	}
	n = j
	S = k
g:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n+J))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	at = aq + int32(uint32(ar+as)>>1)
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(at)
b:
	return
c:
	c = l1
	d = l2
	w = b & 60
h:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = 1
	V = T + int32(uint32(U)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(V)
	x = c + e
	W = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d+e))))
	Y = W + int32(uint32(X)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(Y)
	y = 2
	z = c + y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d+y))))
	ab = Z + int32(uint32(aa)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ab)
	A = 3
	B = c + A
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d+A))))
	ae = ac + int32(uint32(ad)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ae)
	p = 4
	q = d + p
	r = c + p
	C = w - p
	if C != 0 {
		c = r
		d = q
		w = C
		goto h
	}
	if v == 0 {
		j = r
		k = q
		goto a
	}
	D = r
	E = q
	goto d
f:
	K = o - b
	L = K & -2
	f = j
	l = k
i:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	N = f + J
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	g = 1
	al = ai + int32(uint32(aj+ak)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(al)
	O = f + g
	am = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(N+g))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l+g))))
	ap = am + int32(uint32(an+ao)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(ap)
	t = 2
	P = l + t
	Q = f + t
	R = L - t
	if R != 0 {
		L = R
		f = Q
		l = P
		goto i
	}
	if K&1 == 0 {
		goto b
	}
	n = Q
	S = P
	goto g
}
func Fn22272(m *base.Module, l0 int32) {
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
	Fn22271(m, l0, o, o)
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
	J = Fn22261(m, l0, I, r)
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
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))))
	i = z + e + (A ^ -1)
	j = base.I32_div_u_s(i, e)
	if y&2 != 0 {
		goto d
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))))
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
func Fn22275(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn22254(m, l0, b+3, 13)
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
	B = Fn13342(m, A, b+3, 13)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = B
d:
	k = 0
	C = Fn22261(m, l0, k, k)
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
	Fn22232(m, l0, 8846155)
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
	Fn22232(m, l0, 8846155)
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
	Fn22302(m, l0, l1, c, t, e, d, s, q, r)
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
func Fn22284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	D = Fn22261(m, l0, f, f)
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
	Fn22217(m, l0, l1, 8, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = Fn22252(m, l0, 512)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+172)) = g
	if g != 0 {
		goto k
	}
	Fn22234(m, l0, 8998481)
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
	N = Fn22261(m, l0, l2, v)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn22242(m, l0, 8892582)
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
	Fn22254(m, l0, b+14, 2)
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
	B = Fn13342(m, A, b+14, 2)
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
	Fn22234(m, l0, 8920469)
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
func Fn22430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, I, J, e, q, r, f, s, g, K, n, o, d, t, u, v int32
	var w, x, h, b, y, i, c, z, j, L, A, B, N, k, C, D int32
	var O, E, P, F, Q, G, p, R, H, S, T, U int32
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l - I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	e = l5 - 1
	if e == 0 {
	} else {
		q = e & 3
		if q != 0 {
			r = l4
			f = 0
			s = l
			for {
				g = 1
				K = int32(*(*uint8)(unsafe.Add(a, uint32(l3+f+g))))
				n = r + 4
				o = int32(*(*uint8)(unsafe.Add(a, uint32(l2+f+g))))
				*(*int32)(unsafe.Add(a, uint32(n))) = o - int32(uint32(s+K)>>(uint(g)%32))
				d = f + g
				if q != d {
					r = n
					f = d
					s = o
					continue
				}
				break
				break
			}
			t = l2 + d
			u = l3 + d
			v = n
			w = o
			x = e - d
		} else {
			t = l2
			u = l3
			v = l4
			w = l
			x = e
		}
		if uint32(l5-2) < 3 {
		} else {
			h = 0
			b = v + 16
			y = w
			for {
				i = t + h
				c = 1
				z = int32(*(*uint8)(unsafe.Add(a, uint32(i+c))))
				j = u + h
				L = int32(*(*uint8)(unsafe.Add(a, uint32(j+c))))
				*(*int32)(unsafe.Add(a, uint32(b-12))) = z - int32(uint32(y+L)>>(uint(c)%32))
				A = 2
				B = int32(*(*uint8)(unsafe.Add(a, uint32(i+A))))
				N = int32(*(*uint8)(unsafe.Add(a, uint32(j+A))))
				*(*int32)(unsafe.Add(a, uint32(b-8))) = B - int32(uint32(z+N)>>(uint(c)%32))
				k = 4
				C = 3
				D = int32(*(*uint8)(unsafe.Add(a, uint32(i+C))))
				O = int32(*(*uint8)(unsafe.Add(a, uint32(j+C))))
				*(*int32)(unsafe.Add(a, uint32(b-k))) = D - int32(uint32(B+O)>>(uint(c)%32))
				E = int32(*(*uint8)(unsafe.Add(a, uint32(i+k))))
				P = int32(*(*uint8)(unsafe.Add(a, uint32(j+k))))
				*(*int32)(unsafe.Add(a, uint32(b))) = E - int32(uint32(D+P)>>(uint(c)%32))
				F = h + k
				if x != F {
					h = F
					b = b + 16
					y = E
					continue
				}
				break
				break
			}
		}
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if Q == 0 {
	} else {
		G = J + l1<<2
		p = G + 52
		R = *(*int32)(unsafe.Add(a, uint32(p)))
		H = R - 1
		*(*int32)(unsafe.Add(a, uint32(p))) = H
		if H != 0 {
		} else {
			S = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			T = *(*int32)(unsafe.Add(a, uint32(l0)+264))
			U = base.I32_div_u_s(S, T)
			*(*int32)(unsafe.Add(a, uint32(p))) = U
			*(*int32)(unsafe.Add(a, uint32(G+12))) = 15033
		}
	}
	return
}
func Fn22453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn22455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn22457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn22459(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn22523(m *base.Module, l0 int32) int32 {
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
func Fn22576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn22579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn22581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn22582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn22583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn22598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	N = 65535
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
	w = 65535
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
func Fn22599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	N = 65535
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
	w = 65535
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
func Fn22600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	N = 65535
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
	w = 65535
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
func Fn22601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	N = 65535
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
	w = 65535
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
func Fn22926(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn23529(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn26453(m, o)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto e
	}
a:
	return
f:
	Fn26453(m, p)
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
	Fn26438(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	Fn26438(m, S)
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
	Fn23525(m, l0, d, k, b+12)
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
	Fn26450(m, A, d, 1, b+12)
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
	z = Fn26433(m, 15621, 15622, 0, b+12)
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
func Fn23562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn23561(m, b+16, b, l0, l2)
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
	K = Fn26714(m, b+16)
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
func Fn23653(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, p, d, q, g, b, r, s, h, t, u, v, w, i, j int32
	var x, k, y, l, z, n, A, B, C, D, E int32
	var e, o, F, G, H, I int64
	_ = C
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2
	c = l0 + 16
	p = 17
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(p)
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = 23905156
	d = l0 + 28
	q = 17
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(q)
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = 23905156
	b = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+108)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = -2
	r = 65533
	*(*uint16)(unsafe.Add(a, uint32(l0)+76)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+164)) = uint16(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+156)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+128)) = uint8(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = 38654705671
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = e
	s = 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+100)) = uint16(s)
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+152)) = uint16(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = 12884901888
	h = Fn25592(m, l0+184)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = o
	F = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = F
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	Fn23496(m, c, l1+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn23496(m, d, l1+28)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 40
	base.MemoryCopy(m, l0+i, l1+i, int32(69))
	j = 112
	Fn23920(m, l0+j, l1+j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(l1)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = H
	k = 136
	Fn23810(m, l0+k, l1+k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 148
	Fn23927(m, l0+l, l1+l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 160
	Fn23927(m, l0+n, l1+n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = B
	I = *(*int64)(unsafe.Add(a, uint32(l1)+172))
	*(*int64)(unsafe.Add(a, uint32(l0)+172)) = I
	C = Fn25598(m, h, l1+184)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn25597(m, h, l2)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		return
	}
a:
	return
}
func Fn23684(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn23678(m, b, l1, l2)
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
	Fn24939(m, I)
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
	Fn23662(m, b, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn23498(m, l0, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
h:
	S = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn24939(m, S)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23905156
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
	Fn24939(m, D)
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
	Fn25474(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn24689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, c, b, q, r, s, f, g, d, t, u, v, h, w, x, y int32
	var z, i, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, e, V, W, j, X, k, Y, Z, aa, l int32
	var ab, ac, ad, ae, n int32
	var o int64
	var af float64
	_, _, _, _, _ = r, y, C, G, K
	p = m.G0
	c = p - 16
	m.G0 = c
	b = Fn23051(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23939072
	r = Fn26707(m, b+92, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+224)) = uint16(f)
	g = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g
	d = Fn25595(m, b+284, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	Fn26696(m, b+156)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn26696(m, b+220)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+108))
	y = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, h, 1, c+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 1
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+108))
	C = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, i, i, c+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+108))
	G = m.T0[F].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, 2, 1, c+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+108))
	K = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, 3, 1, c+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	if N <= 0 {
		goto b
	}
c:
	S = Fn24648(m, d, l3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = S
	Fn24686(m, b, d, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if e != 0 {
		goto d
	}
e:
	m.G0 = c + 16
	return b
a:
	return 0
b:
	O = Fn24770(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn22874(m, O, d, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	goto c
d:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+208))
	j = m.T0[W].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+352)) = uint8(j)
	if j != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 4503599627370496
	n = -1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = n
	goto e
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+212))
	af = m.T0[Z].(func(*base.Module, int32) float64)(m, k)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+328)) = af
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+216))
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	n = ad
	goto g
}
func Fn25693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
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
	k = Fn12170(m, l0, 23970096, 23970132, 0)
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
	V = Fn25737(m, b+16, l2, l5)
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
	ay = Fn26714(m, c)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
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
	aq = Fn26714(m, d)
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
	aj = Fn26959(m, q)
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
	Fn26969(m, h, z, e)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	t = av
e:
	aw = Fn26973(m, t, l4, e, l5)
	a = m.M
	J = aw
	goto J
T:
	z = b + 86
	goto U
}
func Fn26025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, b, t, k, l, i, u, c, v, d, w, n, x, j, e, f int32
	var o, y, p, z, A, B, C, g, h, q, r, D, E, F int32
	_, _ = B, E
	s = m.G0
	b = s + -64
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < t {
		goto b
	}
	if l2 < 0 {
		goto d
	}
	k = 0
	if base.B2i32(l1 == k)&base.B2i32(l2 != k) != 0 {
		goto d
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	i = base.I32_extend16_s(l)
	if l&17 != 0 {
		c = 0
		goto e
	}
	if i&2 != 0 {
		c = l0 + 10
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = u
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i < 0 {
		goto h
	}
	d = i >> 5
i:
	if d == 0 {
		goto j
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if uint32(l2) < uint32(n) {
		goto k
	}
	x = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	if n == 0 {
		goto c
	}
	if d < 2 {
		goto c
	}
	j = -1
	e = 1
l:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(c+e<<1))))
	if uint32(f) <= 255 {
		goto m
	}
	g = j
	h = f + e - 255
f:
	if h < d {
		j = g
		e = h
		goto l
	}
	if 0 <= g {
		goto n
	}
c:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if q&1 != 0 {
		goto o
	}
	r = q & 30
p:
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(r)
n:
	Fn26023(m, c, d, l1, l3, b, 0, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto g
	}
	E = Fn26714(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto g
	}
b:
	m.G0 = b - -64
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
h:
	d = v
	goto i
j:
	w = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
a:
	g = j
	h = o
	goto f
m:
	o = e + 1
	y = *(*int32)(unsafe.Add(a, uint32(l1+f<<2)))
	if y != l3 {
		goto a
	}
	p = 2
	if o == p {
		g = f
		h = p
		goto f
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if 31 < uint32(z) {
		goto a
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if uint32(A) < 32 {
		goto a
	}
	B = Fn26720(m, b, l3)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto a
	}
g:
	return
o:
	r = 2
	goto p
}
func Fn26389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, u, l, e, n, o, g, c, h, b, p, v, w, x, y, q int32
	var z, A, r, i, f, j, s, t, d int32
	k = 0
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	if k < u {
		d = k
		goto a
	}
	if l2 < 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if 1 < uint32(l) {
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	if 2 < uint32(e) {
		goto b
	}
	if l2 == 0 {
		goto c
	}
	if l1 == 0 {
		goto b
	}
	if l1&3 == 0 {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	return 0
a:
	return d
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = 1
	g = n << (uint(o) % 32)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch e - o {
	case 0:
		goto e
	case 1:
		h = c
		goto d
	default:
	}
	h = c << 1
d:
	b = h + (g + 16)
	if l2 < b {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1416784179
	*(*uint16)(unsafe.Add(a, uint32(l1)+8)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l1)+6)) = uint16(n)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*uint16)(unsafe.Add(a, uint32(l1)+12)) = uint16(p)
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+10)) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = int32(uint32(w) >> 9)
	*(*uint16)(unsafe.Add(a, uint32(l1)+14)) = uint16(x)
	y = int32(uint32(p)>>8)&3840 | (int32(uint32(c)>>4)&61440 | (e|l<<6)&255)
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(y)
	q = l1 + 16
	if g != 0 {
		goto g
	}
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 1
	i = q + A<<(uint(r)%32)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch e - r {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	s = f << 1
	if s == 0 {
		d = b
		goto a
	}
	base.MemoryCopy(m, i, j, s)
	return b
e:
	h = c << 2
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	return b
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, q, z, g)
	goto h
j:
	if f == 0 {
		d = b
		goto a
	}
	base.MemoryCopy(m, i, j, f)
	d = b
	goto a
i:
	t = f << 2
	if t == 0 {
		d = b
		goto a
	}
	base.MemoryCopy(m, i, j, t)
	return b
}
func Fn27182(m *base.Module, l0 int32, l1 int32) int32 {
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
	Q = Fn28022(m, l1)
	a = m.M
	p = Q + 1
	b = Fn28044(m, p)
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
	U = Fn28015(m, b, T)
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
	Fn28045(m, b)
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
	P = Fn28015(m, l1, O)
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
func Fn27511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32 {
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
	Fn27528(m, Y, Y, n+32, aH, b)
	a = m.M
	Fn27454(m, b+96, Y)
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
	Fn27455(m, b+96, l0, l3)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn27456(m, b+96, l1)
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
	a9 = Fn27527(m, l0+aK, aE+aK, l3-n, aH, 1, b)
	a = m.M
	goto q
}
func Fn27960(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = Fn28008(m, j, 10, V)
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
	af = 25711912
	ag = *(*int32)(unsafe.Add(a, _consts[132]))
	if ag != af {
		goto z
	}
A:
	u = *(*int32)(unsafe.Add(a, _consts[133]))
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
	an = Fn28033(m, b, c, 0)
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
	Fn27835(m)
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
	X = Fn27958(m, l2)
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
func Fn28051(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
