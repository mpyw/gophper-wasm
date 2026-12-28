//go:build !arm64 && !amd64

package p121

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p120"
	"unsafe"
)

func Fn469(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, H, b, I, J, K, s, L, N, O, r, P, Q, t, R, S int32
	var T, U, j, V, u, W, v, w, X, e, x, Y, k, Z, aa, y int32
	var ab, l, ac, z, ad, n, o, ae, af, ag, A, f, ah, ai, h, aj int32
	var ak, al, am, an, i, ao, B, ap, C, aq, D, E, ar, g, F, as int32
	var p, at, au, G, av, q, aw, ax, ay, az int32
	var d int64
	_ = ax
	c = 0
	H = m.G0
	b = H - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 28
	J = Fn9560(m, I, 9289519, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if s < 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+44))
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	r = Fn526(m, N, 0, O, s, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	S = *(*int32)(unsafe.Add(a, uint32(b)+40))
	T = Fn513(m, b+48, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		q = c
		goto c
	}
	j = Fn14229(m, 23329356)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if j == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if l == 0 {
		n = l
		o = c
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ac == 0 {
		n = l
		o = c
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z != 0 {
		n = l
		o = z
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+32))
	n = ad
	o = 23372664
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+28))
	af = Fn16150(m, j, r, o, n, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto i
	}
	C = Fn14949(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if C == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if D == 0 {
		goto j
	}
	g = D
k:
	F = C
l:
	as = *(*int32)(unsafe.Add(a, uint32(g)+64))
	p = base.I32_rem_s(as+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = p
	at = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if at == p {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(g+p<<2))) = F
	G = Fn14949(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if G != 0 {
		F = G
		goto l
	}
e:
	q = j
c:
	Fn15598(m, r)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn14230(m, q)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn514(m, b+48)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	m.G0 = b + 112
	return
a:
	return
f:
	Fn9533(m, 3, 8750114, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
g:
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if Q == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	t = 0
	Fn8924(m, t, 2, 9205539, t)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto p
h:
	u = Fn14949(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if u == 0 {
		q = c
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if v == 0 {
		goto q
	}
	e = v
r:
	x = u
s:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+64))
	k = base.I32_rem_s(Y+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = k
	Z = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if Z == k {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(e+k<<2))) = x
	y = Fn14949(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if y != 0 {
		x = y
		goto s
	}
	q = c
	goto c
q:
	w = Fn9514(m, 1, 72)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = w
	e = w
	goto r
t:
	aa = base.I32_rem_s(base.I32_extend8_s(k+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = aa
	goto u
i:
	A = 3
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	f = Fn14237(m, j, A, 0, b+24)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+36))
	h = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if aj != 0 {
		goto v
	}
	Fn11797(m, h+8)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	i = Fn9485(m, f&-8+24)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	B = i + 16
	if f != 0 {
		goto w
	}
x:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(f+B))) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = i
	goto e
v:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9639(m, h, ak, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto e
w:
	base.MemoryCopy(m, B, an, f)
	goto x
j:
	E = Fn9514(m, 1, 72)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = E
	g = E
	goto k
m:
	au = base.I32_rem_s(base.I32_extend8_s(p+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = au
	goto n
}
func Fn679(m *base.Module, l0 int32) {
	a := m.M
	var p, q, r, k, n, l, s, d, t, e, u, v, b, w, x, y int32
	var h, z, g, f, A, B, c, C, D, E, F, G, i, H, I, J int32
	var j, K, L, N, o, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, ah, ai, aj, ak, al, am, an, ao, ap int64
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto e
	}
	Fn11252(m, l0, 0, 337, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if n == k {
		goto f
	}
	d = n
g:
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	if t == 0 {
		goto h
	}
i:
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	if z == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	if I != 0 {
		goto b
	}
k:
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	j = Fn613(m, 312, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if j != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, _consts[5])) = j
b:
	o = 1
	Fn11252(m, 25531120, o, 340, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = m.G0
	m.G0 = P + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	l = Fn616(m, 338, 339)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = l
	if l == 0 {
		goto b
	}
	d = l
	goto g
h:
	if d == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	b = m.T0[v].(func(*base.Module, int32, int32) int32)(m, 48, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b != 0 {
		goto o
	}
	h = 0
c:
	*(*int32)(unsafe.Add(a, _consts[3])) = h
	if h == 0 {
		goto b
	}
	goto i
o:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	W = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	h = b
	goto c
p:
	Q = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = R
	S = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = S
	T = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = T
	U = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = U
	V = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(e))) = V
	h = e
	goto c
n:
	e = Fn27977(m, 48)
	a = m.M
	if e != 0 {
		goto p
	}
	h = 0
	goto c
j:
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if g == 0 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	c = m.T0[B].(func(*base.Module, int32, int32) int32)(m, 44, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c != 0 {
		goto r
	}
	i = 0
d:
	*(*int32)(unsafe.Add(a, _consts[4])) = i
	if i == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	if H == 0 {
		goto k
	}
	goto b
r:
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	aj = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aj
	ak = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ak
	al = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = al
	am = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = am
	F = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = F
	an = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = an
	ao = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(c))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ap
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	i = c
	goto d
s:
	D = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = D
	ae = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ae
	af = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = af
	ag = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(f))) = ai
	i = f
	goto d
q:
	f = Fn27977(m, 44)
	a = m.M
	if f != 0 {
		goto s
	}
	i = 0
	goto d
l:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+49)) = uint8(L)
	N = 32
	*(*uint16)(unsafe.Add(a, uint32(j)+50)) = uint16(N)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 0
	goto m
}
func Fn1307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, b, l, n, o, g, p, I, c, d, q, J, r, s, t, u int32
	var K, L, h, v, w, x, i, N, O, P, Q, R, S, T, j, U int32
	var V, W, X, y, Y, z, k, A, Z, aa, B, C, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, D, an, E, ao, ap, aq, F, ar int32
	var as, at, au, f int32
	var G, e int64
	_, _ = J, ac
	H = m.G0
	b = H - 20608
	m.G0 = b
	l = 20864392
	n = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	o = Fn27955(m, n)
	a = m.M
	g = 0
	if o == g {
		c = g
		goto d
	}
	p = Fn2989(m, 20864784, n, o)
	a = m.M
	if p == 0 {
		c = g
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = I
d:
	if c != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 0
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 4096
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 16416
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20524
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 20580
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 65533
	q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = q
	J = base.B2i32(d == 27)
	if d == 27 {
		goto k
	}
	r = q
l:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = r
	if d == 27 {
		goto m
	}
	s = 9138219
n:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	if d == 27 {
		goto o
	}
	t = 719
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	if d == 27 {
		goto q
	}
	u = 721
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	h = -1
	v = b + 12
	w = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 13 < uint32(w) {
		goto e
	}
	if int32(1)<<(uint(w)%32)&10752 == 0 {
		goto e
	}
	x = 0
	i = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if i == x {
		j = x
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+20))
	O = Fn1325(m, v, i, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = O
f:
	if j != 0 {
		f = h
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if U == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W == 8 {
		goto s
	}
t:
	y = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if y == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	z = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if uint32(Y) < uint32(z+k) {
		goto b
	}
	A = k << 2
	if A != 0 {
		goto u
	}
v:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aa + k
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if B != 0 {
		goto w
	}
x:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak == 8 {
		goto y
	}
z:
	F = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if F != 0 {
		goto A
	}
g:
	f = 0
c:
	m.G0 = b + 20608
	return f
i:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 4096
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = b + 16416
	goto j
k:
	r = 3
	goto l
m:
	s = 8388673
	goto n
o:
	t = 718
	goto p
q:
	u = 720
	goto r
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	S = Fn1325(m, v, l3, R)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		*(*int32)(unsafe.Add(a, uint32(l3)+24)) = Q
		j = S
		goto f
	}
a:
	return 0
s:
	X = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if X == 0 {
		goto b
	}
	goto t
u:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	base.MemoryCopy(m, Z+z<<2, y, A)
	goto v
w:
	C = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, b+20580, b+8, C+B<<2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	af = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, ae, b+16416, af)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		f = h
		goto c
	}
	goto x
y:
	al = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if al == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if uint32(am) < uint32(D+3) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	E = an + D
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	*(*uint8)(unsafe.Add(a, uint32(E)+2)) = uint8(ao)
	ap = int32(*(*uint16)(unsafe.Add(a, _consts[36])))
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aq + 3
h:
	goto z
A:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, ar, b+16416, F)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		f = h
		goto c
	}
	goto g
	goto g
}
func Fn1860(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, b, S, w, T, d, U, e, c, V, W, f, X, x, Y, i int32
	var j, y, z, A, g, B, h, C, Z, k, aa, l, ab, ac, ad, ae int32
	var D, af, ag, ah, n, ai, aj, ak, al, E, am, o, an, ao, ap, aq int32
	var F, ar, p, as, at, au, av, G, aw, q, ax, ay, az, aA, H, aB int32
	var r, aC, aD, aE, aF, I, aG, s, aH, aI, aJ, aK, J, aL, t, aM int32
	var K, aN, aO, L, N, aP, aQ, O, aR, aS, aT, aU, aV, aW, u, aX int32
	var P, v, aY, Q, aZ, a0 int32
	R = m.G0
	b = R - 32
	m.G0 = b
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if S != 9 {
		goto l
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[37]))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 8 {
		goto m
	}
	k = c
n:
	if k != 0 {
		goto o
	}
	Fn9525(m, 9, 1, 0, 18, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
l:
	w = 9
	Fn9524(m, w, w)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		goto b
	}
a:
	return
e:
	n = l0 + 80
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ai == 4 {
		goto p
	}
	ak = Fn9548(m, n, b+24, 3)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto f
	}
	E = 0
	Fn9525(m, 9, 3, E, E, n)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
o:
	ag = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn9525(m, 3, 1, ag+16, 0, e)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
c:
	l = l0 - -64
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ab == 4 {
		goto q
	}
	ad = Fn9548(m, l, b+28, 2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto e
	}
	D = 0
	Fn9525(m, 9, 2, D, D, l)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
m:
	if c == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if f == c {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if X&1 != 0 {
		goto r
	}
	A = f
s:
	g = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(g == c)
	if g == c {
		h = B
		goto d
	}
	if g != 0 {
		A = g
		goto s
	}
	h = B
d:
	C = h
t:
	if C != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[37]))
	k = Z
	goto n
r:
	x = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if x == 0 {
		goto u
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+288))
	i = Y
	j = x - 1
v:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	z = base.B2i32(y == c)
	if y == c {
		h = z
		goto d
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto v
	}
	h = z
	goto d
u:
	C = 0
	goto t
q:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	goto e
f:
	o = l0 + 96
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if an == 4 {
		goto w
	}
	ap = Fn9548(m, o, b+20, 4)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto g
	}
	F = 0
	Fn9525(m, 9, 4, F, F, o)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
p:
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aj
	goto f
g:
	p = l0 + 112
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if as == 4 {
		goto x
	}
	au = Fn9548(m, p, b+16, 5)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto h
	}
	G = 0
	Fn9525(m, 9, 5, G, G, p)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
w:
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ao
	goto g
h:
	q = l0 + 128
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if ax == 4 {
		goto y
	}
	az = Fn9548(m, q, b+12, 6)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto i
	}
	H = 0
	Fn9525(m, 9, 6, H, H, q)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
x:
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at
	goto h
i:
	r = l0 + 144
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if aC == 4 {
		goto z
	}
	aE = Fn9548(m, r, b+8, 7)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto j
	}
	I = 0
	Fn9525(m, 9, 7, I, I, r)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
y:
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	goto i
j:
	s = l0 + 160
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+168)))
	if aH == 4 {
		goto A
	}
	aJ = Fn9548(m, s, b+4, 8)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto k
	}
	J = 0
	Fn9525(m, 9, 8, J, J, s)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
z:
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	goto j
k:
	t = l0 + 176
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if aM == 4 {
		goto B
	}
	aN = Fn9548(m, t, b, 9)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto C
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	O = aQ
D:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR-8)))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aX = base.I32_rem_s(u, int32(360))
	if u < 0 {
		goto E
	}
	P = u
F:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aY = base.I32_rem_s(v, int32(360))
	if v < 0 {
		goto G
	}
	Q = v
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2126(m, aS, aT, aU, aV, aW, P, Q, aZ, O)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
A:
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	goto k
B:
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	O = K
	goto D
C:
	L = 9
	N = 0
	Fn9525(m, L, L, N, N, t)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
E:
	P = aX
	goto F
G:
	Q = aY
	goto H
}
func Fn1867(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, b, N, y, O, e, P, f, c, Q, R, g, S, z, T, j int32
	var k, A, B, C, h, D, i, E, U, l, V, W, X, n, Y, Z int32
	var aa, ab, F, ac, o, ad, ae, af, ag, G, ah, p, ai, aj, ak, al int32
	var H, am, q, an, ao, ap, aq, I, ar, r, as, s, at, t, au, u int32
	var av, aw, v, ax, J, d, w, ay, az, aA, aB, aC, K, x int32
	L = m.G0
	b = L - 80
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != 5 {
		goto l
	}
	f = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[37]))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Q == 8 {
		goto m
	}
	l = c
n:
	if l == 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9525(m, 3, 1, W+16, 0, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
l:
	y = 5
	Fn9524(m, y, y)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = 0
	Fn9525(m, 1, e, e, e, e)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		goto b
	}
a:
	return
d:
	n = l0 - -64
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Y == 4 {
		goto p
	}
	aa = Fn9548(m, n, b+76, 2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto f
	}
	F = 0
	Fn9525(m, 9, 2, F, F, n)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
m:
	if c == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if g == c {
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if S&1 != 0 {
		goto q
	}
	C = g
r:
	h = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(h == c)
	if h == c {
		i = D
		goto e
	}
	if h != 0 {
		C = h
		goto r
	}
	i = D
e:
	E = i
s:
	if E != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[37]))
	l = U
	goto n
q:
	z = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if z == 0 {
		goto t
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+288))
	j = T
	k = z - 1
u:
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	B = base.B2i32(A == c)
	if A == c {
		i = B
		goto e
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto u
	}
	i = B
	goto e
t:
	E = 0
	goto s
o:
	Fn9525(m, 9, 1, 0, 18, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
f:
	o = l0 + 80
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ad == 4 {
		goto v
	}
	af = Fn9548(m, o, b+72, 3)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto g
	}
	G = 0
	Fn9525(m, 9, 3, G, G, o)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
p:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	goto f
g:
	p = l0 + 96
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ai == 4 {
		goto w
	}
	ak = Fn9548(m, p, b+68, 4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto h
	}
	H = 0
	Fn9525(m, 9, 4, H, H, p)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
v:
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	goto g
h:
	q = l0 + 112
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if an == 4 {
		goto x
	}
	ap = Fn9548(m, q, b - -64, 5)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto i
	}
	I = 0
	Fn9525(m, 9, 5, I, I, q)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
w:
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	goto h
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 256 <= uint32(r) {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if 256 <= uint32(s) {
		goto z
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if 256 <= uint32(t) {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if 128 <= uint32(u) {
		goto B
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(aw-8)))
	ax = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[38])))
	if ax == 0 {
		goto C
	}
	x = s<<8 + r<<16 + t + u<<24
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	goto b
x:
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	goto i
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = 255
	Fn9533(m, 2, 9236711, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 255
	Fn9533(m, 3, 9236711, b+16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 255
	Fn9533(m, 4, 9236711, b+32)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 127
	Fn9533(m, 5, 9236711, b+48)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
C:
	J = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if 0 < J {
		goto D
	}
k:
	x = -1
	goto j
D:
	d = v + 6200
	w = 0
E:
	ay = *(*int32)(unsafe.Add(a, uint32(d-3112)))
	if ay != 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(d-6184)))
	if az != r {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d-5160)))
	if aA != s {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d-4136)))
	if aB != t {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if aC == u {
		x = w
		goto j
	}
c:
	K = w + 1
	if J != K {
		d = d + 4
		w = K
		goto E
	}
	goto k
	goto k
}
func Fn1939(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ad, b, ae, B, af, f, ag, g, c, ah, ai, h, aj, C, ak, p int32
	var q, D, E, F, i, G, j, H, I, r, al, d, e, am, an, k int32
	var ao, J, ap, s, t, K, L, N, l, O, n, P, aq, u, Q, ar int32
	var R, S, T, as, at, au, o, v, av, aw, ax, ay, U, az, aA, aB int32
	var w, aC, aD, aE, aF, V, aG, x, aH, aI, aJ, aK, W, aL, y, aM int32
	var aN, aO, aP, X, aQ, z, aR, aS, aT, aU, Y, aV, A, aW, Z, aX int32
	var aY, aa, aZ, a0, ab, a1, ac, a2, a3, a4, a5, a6, a7, a8, a9 int32
	ad = m.G0
	b = ad - 32
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ae != 8 {
		goto m
	}
	g = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[37]))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ah == 8 {
		goto n
	}
	r = c
o:
	if r != 0 {
		goto p
	}
	Fn9525(m, 9, 1, 0, 18, g)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
m:
	B = 8
	Fn9524(m, B, B)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = 0
	Fn9525(m, 1, f, f, f, f)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		goto b
	}
a:
	return
f:
	w = l0 + 96
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aC == 4 {
		goto q
	}
	aE = Fn9548(m, w, b+8, 4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto g
	}
	V = 0
	Fn9525(m, 9, 4, V, V, w)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
p:
	aA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn9525(m, 3, 1, aA+16, 0, g)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
c:
	v = l0 + 80
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if av == 4 {
		goto r
	}
	ax = Fn9548(m, v, b+12, 3)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto f
	}
	U = 0
	Fn9525(m, 9, 3, U, U, v)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
s:
	at = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Fn9525(m, 3, 2, at+16, 0, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
h:
	Fn9525(m, 9, R, 0, T, S)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
t:
	Q = l0 - -64
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ar == 8 {
		o = Q
		goto c
	}
	R = 2
	S = Q
	T = 18
	goto h
i:
	e = l0 - -64
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if am == 8 {
		goto u
	}
	u = d
v:
	if u != 0 {
		goto s
	}
	R = 2
	S = e
	T = 18
	goto h
n:
	if c == 0 {
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if h == c {
		d = c
		goto i
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aj&1 != 0 {
		goto w
	}
	F = h
x:
	i = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.B2i32(i == c)
	if i == c {
		j = G
		goto d
	}
	if i != 0 {
		F = i
		goto x
	}
	j = G
d:
	H = j
y:
	I = *(*int32)(unsafe.Add(a, _consts[37]))
	if H != 0 {
		d = I
		goto i
	}
	r = I
	goto o
w:
	C = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if C == 0 {
		goto z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+288))
	p = ak
	q = C - 1
A:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	E = base.B2i32(D == c)
	if D == c {
		j = E
		goto d
	}
	if q != 0 {
		p = p + 4
		q = q - 1
		goto A
	}
	j = E
	goto d
z:
	H = 0
	goto y
u:
	if d == 0 {
		o = e
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	k = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if k == d {
		o = e
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ao&1 != 0 {
		goto B
	}
	N = k
C:
	l = *(*int32)(unsafe.Add(a, uint32(N)+8))
	O = base.B2i32(l == d)
	if l == d {
		n = O
		goto e
	}
	if l != 0 {
		N = l
		goto C
	}
	n = O
e:
	P = n
D:
	if P != 0 {
		o = e
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, _consts[37]))
	u = aq
	goto v
B:
	J = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if J == 0 {
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)+288))
	s = ap
	t = J - 1
F:
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	L = base.B2i32(K == d)
	if K == d {
		n = L
		goto e
	}
	if t != 0 {
		s = s + 4
		t = t - 1
		goto F
	}
	n = L
	goto e
E:
	P = 0
	goto D
r:
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	goto f
g:
	x = l0 + 112
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aH == 4 {
		goto G
	}
	aJ = Fn9548(m, x, b+28, 5)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto j
	}
	W = 0
	Fn9525(m, 9, 5, W, W, x)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
q:
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	goto g
j:
	y = l0 + 128
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if aM == 4 {
		goto H
	}
	aO = Fn9548(m, y, b+24, 6)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto k
	}
	X = 0
	Fn9525(m, 9, 6, X, X, y)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
G:
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aI
	goto j
k:
	z = l0 + 144
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if aR == 4 {
		goto I
	}
	aT = Fn9548(m, z, b+20, 7)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto l
	}
	Y = 0
	Fn9525(m, 9, 7, Y, Y, z)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
H:
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aN
	goto k
l:
	A = l0 + 160
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+168)))
	if aW == 4 {
		goto J
	}
	aX = Fn9548(m, A, b+16, 8)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto K
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = a0
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = 8
	a2 = *(*int32)(unsafe.Add(a, uint32(a1-ac)))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3-ac)))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn2133(m, a2, a4, a5, a6, a7, a8, a9, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
I:
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aS
	goto l
J:
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	ab = Z
	goto L
K:
	aa = 0
	Fn9525(m, 9, 8, aa, aa, A)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2240(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, c, r, f, d, s, e, t, u, h, v, w, i, g, x, j int32
	var y, z, n, A, k, B, o, F, l, p, q, C, D, G, H, I int32
	var b, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au int32
	E = m.G0
	c = E - 16
	m.G0 = c
	r = 56
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = int32(uint32(f)>>3) & 63
	if uint32(d) < uint32(r) {
		s = r
	} else {
		s = 120
	}
	e = s - d
	t = e << 3
	u = t + f
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = u
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = h + int32(uint32(e)>>29) + base.B2i32(uint32(u) < uint32(t))
	v = 16
	w = -16711936
	i = 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = int32(uint32((f^base.I32_rotr(f, v))&w)>>(uint(i)%32)) ^ base.I32_rotr(f, i)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = int32(uint32((h^base.I32_rotr(h, v))&w)>>(uint(i)%32)) ^ base.I32_rotr(h, i)
	g = 64 - d
	if uint32(g) <= uint32(e) {
		x = l1 + 40
		if g != 0 {
			base.MemoryCopy(m, x+d, int32(20766656), g)
		} else {
		}
		Fn2239(m, l1, x)
		a = m.M
		if uint32(d^127) < uint32(e) {
			j = g
			for {
				Fn2239(m, l1, j+20766656)
				a = m.M
				y = j - -64
				if uint32(j+127) < uint32(e) {
					j = y
					continue
				}
				break
				break
			}
			z = y
		} else {
			z = g
		}
		n = z
		A = 0
	} else {
		n = 0
		A = d
	}
	k = l1 + 40
	B = e - n
	if B != 0 {
		base.MemoryCopy(m, A+k, n+20766656, B)
	} else {
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = o - -64
	F = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = F + base.B2i32(4294967231 < uint32(o))
	l = int32(uint32(o)>>3) & 63
	if 56 <= uint32(l) {
		p = 64 - l
		if p != 0 {
			base.MemoryCopy(m, l+k, c+8, p)
		} else {
		}
		Fn2239(m, l1, k)
		a = m.M
		q = p
		C = 0
	} else {
		q = 0
		C = l
	}
	D = 8 - q
	if D != 0 {
		base.MemoryCopy(m, C+k, c+8+q, D)
	} else {
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(G)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 8
	J = int32(uint32(I) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(L)
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = int32(uint32(O) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(R)
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = int32(uint32(T) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(W)
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = int32(uint32(Y) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(ab)
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = int32(uint32(ad) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(ag)
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+22)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aj = int32(uint32(ai) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(al)
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+26)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(am)
	an = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ao = int32(uint32(an) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+31)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(aq)
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+30)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	at = int32(uint32(as) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*uint8)(unsafe.Add(a, uint32(l0)+31)) = uint8(au)
	base.MemoryFill(m, l1, int32(0), int32(104))
	m.G0 = c + 16
	return
}
func Fn2469(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, ah, b, x, ai, n, aj, ak, y, z, al, o, p, am, an, ao int32
	var A, B, ap, C, q, aq, ar, D, E, as, F, G, H, I, h, at int32
	var au, av, aw, ax, J, ay, i, K, L, az, N, O, P, e, j, Q int32
	var aA, aB, R, aC, aD, aE, aF, S, aG, k, T, U, aH, V, W, X int32
	var f, l, Y, aI, aJ, Z, aK, aL, aM, aN, aa, aO, aP, ab, aQ, ac int32
	var ad, c, aR, aS, aT, aU, aV, aW, aX, aY, ae, d, aZ, af, a0, ag int32
	var a1, r, s, t, u, v, w, a2 int32
	g = 0
	ah = m.G0
	b = ah - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(x-5) <= 4294967293 {
		goto o
	}
	n = l0 + 48
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aj == 6 {
		goto p
	}
	y = 1
	z = Fn9542(m, n, y)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if z == 0 {
		r = n
		s = y
		goto e
	}
	o = z
q:
	p = l0 - -64
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if an == 6 {
		goto r
	}
	A = 2
	B = Fn9542(m, p, A)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if B == 0 {
		r = p
		s = A
		goto e
	}
	C = B
s:
	q = l0 + 80
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aq == 6 {
		goto t
	}
	D = 3
	E = Fn9542(m, q, D)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if E == 0 {
		r = q
		s = D
		goto e
	}
	F = E
u:
	if x == 3 {
		h = 0
		goto g
	}
	G = l0 + 96
	H = 7
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if I == H {
		h = G
		goto g
	}
	if I != 1 {
		goto v
	}
	h = 0
g:
	Fn2371(m, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn2455(m, 0, b+28, F+16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto h
	}
	aw = Fn2455(m, 0, b+24, C+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if h != 0 {
		goto w
	}
x:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ab = Fn2468(m, aO, aP, o+16, am, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if ab != 0 {
		goto y
	}
z:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 0 < ac {
		c = ac
		goto d
	}
i:
	af = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if af != 0 {
		goto A
	}
j:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ag == 0 {
		goto k
	}
	Fn26128(m, ag)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
k:
	m.G0 = b + 32
	return
f:
	Fn9525(m, w, v, 0, u, t)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto k
o:
	Fn9524(m, 3, 4)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		t = g
		u = g
		v = g
		w = 1
		goto f
	}
a:
	return
e:
	t = r
	u = 4
	v = s
	w = 9
	goto f
p:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	o = ak
	goto q
r:
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	C = ao
	goto s
t:
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	F = ar
	goto u
v:
	t = G
	u = H
	v = 4
	w = 9
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto i
d:
	if uint32(c) <= 31 {
		goto B
	}
	if uint32(c+128) <= 8 {
		goto C
	}
	if uint32(c-65536) <= 34 {
		goto D
	}
	if uint32(c-65792) <= 32 {
		goto E
	}
	if uint32(c-66048) <= 13 {
		goto F
	}
	if uint32(c-66304) <= 21 {
		goto G
	}
	if uint32(c-66560) <= 8 {
		goto H
	}
	if c&-2 == 66816 {
		goto I
	}
	ae = 9005711
J:
	d = ae
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn2451(m, 0, c, 8576972, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto i
l:
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	c = ad
	goto d
w:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if ay == 0 {
		goto c
	}
	i = Fn11250(m, J, 8445920, 10)
	a = m.M
	if i == 0 {
		goto m
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if K == 10 {
		goto K
	}
	N = i
	O = K
L:
	if O&255 != 6 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(N)))
	e = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if 127 < uint32(e) {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Q = b + 20
	aA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aA <= 0 {
		goto M
	}
n:
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 0 < S {
		c = S
		goto d
	}
m:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	k = Fn11250(m, aG, 8445911, 8)
	a = m.M
	if k == 0 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if T == 10 {
		goto N
	}
	V = k
	W = T
O:
	if W&255 != 6 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(V)))
	f = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if 127 < uint32(f) {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Y = b + 20
	aI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aI <= 0 {
		goto P
	}
c:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 0 < aa {
		c = aa
		goto d
	}
	goto x
K:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	N = L + 8
	O = az
	goto L
M:
	aB = *(*int32)(unsafe.Add(a, uint32(j)+24))
	R = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = int32(*(*int8)(unsafe.Add(a, uint32(R)+71)))
	if e <= aC {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	goto n
S:
	if e != 0 {
		goto T
	}
U:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+66)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(j)+61)) = uint8(e)
	goto n
Q:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(R)+70)))
	if aD <= e {
		goto S
	}
	goto R
T:
	aE = *(*int32)(unsafe.Add(a, uint32(j)+20))
	base.MemoryCopy(m, aE, P+16, e)
	goto U
N:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	V = U + 8
	W = aH
	goto O
P:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aK = int32(*(*int8)(unsafe.Add(a, uint32(Z)+71)))
	if f <= aK {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 1
	goto c
X:
	if f != 0 {
		goto Y
	}
Z:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+66)) = uint8(aN)
	*(*uint8)(unsafe.Add(a, uint32(l)+61)) = uint8(f)
	goto c
V:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(Z)+70)))
	if aL <= f {
		goto X
	}
	goto W
Y:
	aM = *(*int32)(unsafe.Add(a, uint32(l)+20))
	base.MemoryCopy(m, aM, X+16, f)
	goto Z
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	goto z
B:
	aR = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[39])))
	d = aR
	goto b
C:
	aS = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[40])))
	d = aS
	goto b
D:
	aT = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[41])))
	d = aT
	goto b
E:
	aU = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[42])))
	d = aU
	goto b
F:
	aV = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[43])))
	d = aV
	goto b
G:
	aW = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[44])))
	d = aW
	goto b
H:
	aX = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[45])))
	d = aX
	goto b
I:
	aY = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[46])))
	ae = aY
	goto J
A:
	Fn26128(m, af)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn2578(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, Y, c, Z, aa, x, ab, l, ac, ad, y, z, ae, n, o, af int32
	var ag, ah, A, ai, aj, B, C, D, E, F, G, H, ak, I, al, am int32
	var an, ao, ap, p, aq, b, q, ar, J, i, K, as, at, e, au, av int32
	var L, r, N, aw, ax, O, P, ay, s, az, Q, t, R, u, aA, aB int32
	var aC, S, aD, T, aE, aF, aG, aH, d, f, aI, j, aJ, aK, aL, aM int32
	var aN, g, k, U, aO, aP, aQ, aR, aS, aT, aU, aV, V, v, aW, w int32
	var aX, W, aY, aZ, a0, a1, a2, X, a3, a4, a5, a6 int32
	_, _, _, _, _ = au, aO, aQ, a3, a5
	h = 0
	Y = m.G0
	c = Y - 144
	m.G0 = c
	Fn2371(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aa != 2 {
		goto k
	}
	l = l0 + 48
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ac == 6 {
		goto l
	}
	y = 1
	z = Fn9542(m, l, y)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if z != 0 {
		n = z
		goto d
	}
	B = l
	C = y
	D = 4
m:
	E = D
	F = B
	G = C
	H = 9
n:
	Fn9525(m, H, G, 0, E, F)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
o:
	m.G0 = c + 144
	return
a:
	return
e:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = I
	al = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 24307284
	am = Fn2390(m, c+72, n+16, af, c+136)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == -1 {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+140))
	aq = m.G0
	b = aq - 240
	m.G0 = b
	q = c + 8
	ar = 2
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(ar)
	*(*int32)(unsafe.Add(a, uint32(q))) = 24307284
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = J
	i = b + 124
	base.MemoryFill(m, i, J, int32(112))
	K = Fn24712(m, c+72, i, b+236)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if 0 < at {
		goto b
	}
	e = b + 12
	base.MemoryFill(m, e, int32(0), int32(112))
	au = Fn26792(m, i, 8533643, e, b+236)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	L = b + 8
	r = b + 236
	N = 0
	if r != 0 {
		goto q
	}
r:
	u = 0
f:
	if p < 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if 0 < aA {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p < aB {
		goto s
	}
g:
	Fn26767(m, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
b:
	Fn26767(m, K)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn26767(m, i)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.G0 = b + 240
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	v = base.I32_extend16_s(V)
	if V&17 != 0 {
		w = I
		goto h
	}
	if v&2 != 0 {
		goto t
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	w = aW
h:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if v < 0 {
		goto u
	}
	W = v >> 5
v:
	aY = Fn2365(m, w, W, c+136)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, _consts[47])) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if 0 < a1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aY
	X = 262
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = X
	a3 = Fn26647(m, c+8)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
y:
	a5 = Fn26647(m, c+72)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto o
k:
	x = 2
	Fn9524(m, x, x)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	E = h
	F = h
	G = h
	H = 1
	goto n
d:
	o = l0 - -64
	af = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ag == 4 {
		goto z
	}
	A = 2
	ai = Fn9548(m, o, c+140, A)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto e
	}
	B = o
	C = A
	D = 0
	goto m
l:
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	n = ad
	goto d
z:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ah
	goto e
p:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+136))
	Fn2376(m, ao, 9173265)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto y
q:
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 0 < aw {
		u = N
		goto f
	}
	if e != 0 {
		goto A
	}
	R = 1
B:
	*(*int32)(unsafe.Add(a, uint32(r))) = R
	goto r
A:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if O&-268435456 == -536870912 {
		goto C
	}
	Q = 0
	t = N
D:
	if L != 0 {
		goto E
	}
F:
	if t != 0 {
		u = t
		goto f
	}
	R = 17
	goto B
C:
	P = O & 268435455
	if P != 0 {
		goto G
	}
	s = 24325656
H:
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	Q = az
	t = s + 4
	goto D
G:
	ay = *(*int32)(unsafe.Add(a, uint32(ax+20)+4))
	s = ay + P<<2
	goto H
E:
	*(*int32)(unsafe.Add(a, uint32(L))) = Q
	goto F
s:
	S = *(*int32)(unsafe.Add(a, uint32(u+p<<2)))
	Fn26767(m, e)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if S < 0 {
		goto b
	}
	T = Fn26792(m, K, 8546982, 0, b+236)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if aF <= 0 {
		goto I
	}
J:
	Fn26767(m, T)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	aG = Fn26782(m, T, S, b+8, b+236)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	d = b + 12
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aI = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if j == 0 {
		goto K
	}
	if f < -1 {
		goto c
	}
	if 0&base.B2i32(f == -1) != 0 {
		goto c
	}
	if f == -1 {
		goto L
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(j+f<<1))))
	if aK != 0 {
		goto c
	}
	g = f
	k = 8
i:
	if g <= 1023 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	U = k | -32
N:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g + 1
j:
	aO = Fn26654(m, q, d)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn26647(m, d)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	goto J
K:
	aJ = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aJ)
	goto j
L:
	if f != -1 {
		g = f
		k = 8
		goto i
	}
	aM = Fn26892(m, j)
	a = m.M
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	g = aM
	k = aN
	goto i
c:
	aL = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aL)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto j
M:
	U = k&31 | g<<5
	goto N
t:
	w = c + 14
	goto h
u:
	W = aX
	goto v
w:
	Fn2372(m, 0, 9173306)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	X = 2
	goto x
}
func Fn2666(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, u, b, v, w, x, y, n, z, A, B, h, f, C, o, D int32
	var p, E, F, G, H, c, I, J, K, L, N, d, O, P, Q, R int32
	var e, i, S, q, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, j, ai, aj, k, r, ak, al, am, an, ao, ap, s, aq int32
	var ar, as, at, au, t, l, av, aw, ax, ay, az, aA, aB int32
	var aC float64
	_, _, _, _, _, _ = I, aa, am, av, ax, aA
	g = 0
	u = m.G0
	b = u - 304
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = g
	Fn2371(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	y = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 288
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 284
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 296
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 292
	if x == 8 {
		goto f
	}
	n = 0
g:
	z = Fn9561(m, w, n, 8554168, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+284))
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	f = h - 16
	Fn2371(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = h - 8
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if D == 0 {
		goto h
	}
	F = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+224)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 24307284
	G = *(*int32)(unsafe.Add(a, uint32(b)+292))
	H = *(*int32)(unsafe.Add(a, uint32(b)+288))
	c = h - 12
	I = Fn2390(m, b+220, G, H, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[47])) = K
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < L {
		goto i
	}
	d = Fn25405(m, 112)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d != 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < ah {
		goto c
	}
k:
	j = Fn23174(m, b+120)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn23192(m, j, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	k = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+60)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 23895588
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 4294967295
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	am = m.T0[al].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, r, j, b+56, b+40, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < ao {
		goto l
	}
	s = Fn2391(m, b+56, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[47])) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < as {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	au = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if au&64 != 0 {
		goto n
	}
	t = 262
o:
	l = t
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	av = Fn26647(m, b+56)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn23181(m, j)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
e:
	aA = Fn26647(m, b+220)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
b:
	m.G0 = b + 304
	return
a:
	return
f:
	n = l0 + 16
	goto g
h:
	p = 0
	Fn11869(m, p, 8597536, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	Fn2379(m, f, 8926543)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
c:
	Fn2379(m, f, 8925360)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
j:
	aC = *(*float64)(unsafe.Add(a, uint32(b)+296))
	P = Fn26680(m, b+220)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = P
	R = m.G0
	e = R - 112
	m.G0 = e
	i = Fn23175(m, e+16, aC)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	q = Fn25405(m, 20)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if q != 0 {
		goto p
	}
	Fn23442(m, d, i, 0, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
q:
	aa = Fn23181(m, i)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 23890316
	m.G0 = e + 112
	ac = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad <= 0 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	m.T0[af].(func(*base.Module, int32))(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto c
p:
	U = *(*int32)(unsafe.Add(a, uint32(b+216)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U
	V = Fn22965(m, q, e+12, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn23442(m, d, i, V, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Y
	goto q
l:
	Fn2379(m, f, 8925360)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	l = k
	goto d
m:
	Fn2379(m, f, 9163862)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	l = k
	goto d
n:
	t = 6
	goto o
}
func Fn3192(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, t, k, u, l, O, v, P, Q, R, g, d, h, e, n, o int32
	var S, T, w, x, y, z, p, q, U, V, A, B, C, D, E, F int32
	var b, c, r, i, G, W, H, I, s, J, K, f, L, N int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = g + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	h = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	e = h & 255
	if 0 <= h {
		L = e
		goto f
	}
	if uint32(h) <= 4294967263 {
		goto g
	}
	if uint32(h) <= 4294967279 {
		goto h
	}
	if 4294967284 < uint32(h) {
		goto d
	}
	p = e & 7
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	if l2 == d {
		goto i
	}
	switch e - 240 {
	case 0:
		goto j
	default:
		b = d
		c = 3
	case 4:
		goto k
	}
a:
	if uint32(b) < uint32(l2) {
		goto l
	}
	J = b
	K = c
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	f = K
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	L = 3145727
f:
	return L
d:
	return 2097151
b:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = N
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(N)
	goto d
e:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = t
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if u == t {
		b = k
		c = j
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if uint32(l) < uint32(u) {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+45)))
	if uint32(O) < uint32(l) {
		goto b
	}
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + v
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l&63 | Q<<6
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = R
	c = j - v
	goto a
g:
	if uint32(h) < 4294967234 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e & 31
	b = d
	c = 1
	goto a
h:
	n = e & 15
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	if l2 == d {
		goto n
	}
	switch e - 224 {
	case 0:
		goto o
	default:
		b = d
		c = 2
		goto a
	case 13:
		goto p
	}
n:
	o = 2
	switch e - 224 {
	case 0:
		goto q
	default:
		f = o
		goto c
	case 13:
	}
	T = 40832
	*(*uint16)(unsafe.Add(a, uint32(l0)+44)) = uint16(T)
	f = o
	goto c
q:
	S = 49056
	*(*uint16)(unsafe.Add(a, uint32(l0)+44)) = uint16(S)
	f = o
	goto c
p:
	y = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if -97 < y {
		goto b
	}
	z = g + 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y&31 | n<<6
	b = z
	c = 1
	goto a
o:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32((w - -64)&255) < 224 {
		goto b
	}
	x = g + 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = w&63 | n<<6
	b = x
	c = 1
	goto a
i:
	q = 3
	switch e - 240 {
	case 0:
		goto r
	default:
		f = q
		goto c
	case 4:
	}
	V = 36736
	*(*uint16)(unsafe.Add(a, uint32(l0)+44)) = uint16(V)
	f = q
	goto c
r:
	U = 49040
	*(*uint16)(unsafe.Add(a, uint32(l0)+44)) = uint16(U)
	f = q
	goto c
k:
	D = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if -113 < D {
		goto b
	}
	E = 2
	F = g + E
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = D&15 | p<<6
	b = F
	c = E
	goto a
j:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32((A - -64)&255) < 208 {
		goto b
	}
	B = 2
	C = g + B
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A&63 | p<<6
	b = C
	c = B
	goto a
l:
	r = c - 1
	i = b
s:
	G = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if -64 <= G {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = G&63 | W<<6
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = H
	if r == 0 {
		goto u
	}
	I = 1
	s = i + I
	if s != l2 {
		r = r - I
		i = s
		goto s
	}
	J = s
	K = b + c - l2
	goto m
t:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	return H
}
func Fn3417(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, N, u, v, j, k, w, f, O, x, P, y, l, z, A, n int32
	var o, B, g, Q, C, R, D, p, E, S, T, U, V, W, d, F int32
	var G, X, Y, Z, aa, q, ab, ac, ad, H, ae, af, r, ag, ah, c int32
	var ai, I, s, t, J, h, aj, i, ak, al, am, an, K, b, ao int32
	var e int64
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < 0 {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch u - 45 {
	case 0:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto f
	case 15:
		goto g
	default:
	}
	if u == 0 {
		goto h
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2562
	K = l1
i:
	b = K
a:
	ao = m.G0
	m.G0 = ao + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto a
h:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if T == 1 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(I) < uint32(s+3) {
		goto l
	}
	i = s
m:
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(ak)
	al = int32(*(*uint16)(unsafe.Add(a, _consts[50])))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i + 3
	am = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, am, l1, 45)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2562
	b = l1 + 1
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto a
g:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(A) < uint32(n+1) {
		goto p
	}
	D = 60
	p = n
q:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(D)
	E = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = p + E
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2561
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = l1
	b = l1 + E
	goto a
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(v) < uint32(j+1) {
		goto r
	}
	y = 45
	l = j
s:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2560
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l + z
	b = l1 + z
	goto a
r:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	w = v - k + 4097
	f = Fn3530(m, k, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = f
	if f == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = f + w
	x = f + (j - k)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = x
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	y = P
	l = x
	goto s
b:
	return 0
p:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	B = A - o + 4097
	g = Fn3530(m, o, B)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g
	if g == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = g + B
	C = g + (n - o)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = C
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	D = R
	p = C
	goto q
k:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3114(m, U, V, 15)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 2
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = G
	X = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = X
	if G == F {
		c = d
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if Y&16 == 0 {
		goto t
	}
	q = d
u:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(q)+44)))
	if ab&1 != 0 {
		goto v
	}
	H = q
w:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, l0, H, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	if r != 0 {
		c = r
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ah != 0 {
		K = l2
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	b = l2
	goto a
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ai
	b = l2
	goto a
t:
	Fn3365(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	q = aa
	goto u
v:
	Fn3366(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	H = ad
	goto w
l:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	J = I - t + 4099
	h = Fn3530(m, t, J)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = h
	if h == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = h + J
	i = h + (s - t)
	goto m
}
func Fn3863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aA, ab, ac, h, t, ad, Q, ae, R, C, aB, aC, w, af, D, j int32
	var k, E, ag, ah, i, u, ai, S, aj, T, U, aD, x, ak, F, l int32
	var n, G, V, y, f, al, am, an, ao, v, ap, aq, ar, W, as, X int32
	var Y, aE, z, at, H, o, p, I, au, g, q, av, aw, ax, Z, ay int32
	var aa, J, aF, aG, A, az, K, r, s, L, B, N, O, P, c, b int32
	var d, e int32
	aA = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch aA - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(y) < 2 {
		goto g
	}
	f = V + 2
	al = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	am = 8
	an = (al<<(uint(am)%32) | int32(uint32(al)>>(uint(am)%32))) & 65535
	if an != 65279 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	au = y - 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = au
	g = f
	q = au
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	av = 0
	aw = base.B2i32(l3 != av)
	ax = q & -2
	Z = g + ax
	if l3 == av {
		goto l
	}
	if ax == 0 {
		r = l2
		s = g
		L = aw
		goto b
	}
	ay = l2 + l3<<2
	aa = l2
	J = g
m:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(J+1))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aF | aG<<8
	A = aa + 4
	az = base.B2i32(uint32(A) < uint32(ay))
	K = J + 2
	if uint32(Z) <= uint32(K) {
		r = A
		s = K
		L = az
		goto b
	}
	if uint32(A) < uint32(ay) {
		aa = A
		J = K
		goto m
	}
	r = A
	s = K
	L = az
b:
	if s != Z {
		c = r
		b = s
		d = g
		e = q
		goto a
	}
	if q&1 == 0 {
		c = r
		b = s
		d = g
		e = q
		goto a
	}
	if L == 0 {
		c = r
		b = s
		d = g
		e = q
		goto a
	}
	B = r
	N = g
	O = Z
	P = q
c:
	*(*int32)(unsafe.Add(a, uint32(B))) = -1
	c = B + 4
	b = O + 1
	d = N
	e = P
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + e - b
	return (c - l2) >> 2
i:
	ag = 0
	ah = base.B2i32(l3 != ag)
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = u & -2
	S = i + ai
	if l3 == ag {
		goto n
	}
	if ai == 0 {
		l = l2
		n = i
		G = ah
		goto d
	}
	aj = l2 + l3<<2
	T = l2
	U = i
o:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	*(*int32)(unsafe.Add(a, uint32(T))) = aD
	x = T + 4
	ak = base.B2i32(uint32(x) < uint32(aj))
	F = U + 2
	if uint32(S) <= uint32(F) {
		l = x
		n = F
		G = ak
		goto d
	}
	if uint32(x) < uint32(aj) {
		T = x
		U = F
		goto o
	}
	l = x
	n = F
	G = ak
d:
	if n != S {
		c = l
		b = n
		d = i
		e = u
		goto a
	}
	if u&1 == 0 {
		c = l
		b = n
		d = i
		e = u
		goto a
	}
	if G != 0 {
		B = l
		N = i
		O = S
		P = u
		goto c
	}
	c = l
	b = n
	d = i
	e = u
	goto a
h:
	ab = 0
	ac = base.B2i32(l3 != ab)
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = t & -2
	Q = h + ad
	if l3 == ab {
		goto p
	}
	if ad == 0 {
		j = l2
		k = h
		E = ac
		goto e
	}
	ae = l2 + l3<<2
	R = l2
	C = h
q:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(C+1))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*int32)(unsafe.Add(a, uint32(R))) = aB | aC<<8
	w = R + 4
	af = base.B2i32(uint32(w) < uint32(ae))
	D = C + 2
	if uint32(Q) <= uint32(D) {
		j = w
		k = D
		E = af
		goto e
	}
	if uint32(w) < uint32(ae) {
		R = w
		C = D
		goto q
	}
	j = w
	k = D
	E = af
e:
	if k != Q {
		c = j
		b = k
		d = h
		e = t
		goto a
	}
	if t&1 == 0 {
		c = j
		b = k
		d = h
		e = t
		goto a
	}
	if E != 0 {
		B = j
		N = h
		O = Q
		P = t
		goto c
	}
	c = j
	b = k
	d = h
	e = t
	goto a
p:
	j = l2
	k = h
	E = ac
	goto e
n:
	l = l2
	n = i
	G = ah
	goto d
g:
	g = V
	q = y
	goto k
j:
	if an != 65534 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	ao = 2
	*(*int32)(unsafe.Add(a, uint32(l4))) = ao
	v = y - ao
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	ap = 0
	aq = base.B2i32(l3 != ap)
	ar = v & -2
	W = f + ar
	if l3 == ap {
		goto r
	}
	if ar == 0 {
		o = l2
		p = f
		I = aq
		goto f
	}
	as = l2 + l3<<2
	X = l2
	Y = f
s:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	*(*int32)(unsafe.Add(a, uint32(X))) = aE
	z = X + 4
	at = base.B2i32(uint32(z) < uint32(as))
	H = Y + 2
	if uint32(W) <= uint32(H) {
		o = z
		p = H
		I = at
		goto f
	}
	if uint32(z) < uint32(as) {
		X = z
		Y = H
		goto s
	}
	o = z
	p = H
	I = at
f:
	if p != W {
		c = o
		b = p
		d = f
		e = v
		goto a
	}
	if y&1 == 0 {
		c = o
		b = p
		d = f
		e = v
		goto a
	}
	if I != 0 {
		B = o
		N = f
		O = W
		P = v
		goto c
	}
	c = o
	b = p
	d = f
	e = v
	goto a
r:
	o = l2
	p = f
	I = aq
	goto f
l:
	r = l2
	s = g
	L = aw
	goto b
}
func Fn4304(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, U, c, v, V, l, W, X, w, Y, Z, x, y, aa, z, A int32
	var B, C, ab, n, o, p, q, ac, D, r, i, j, ad, s, ae, af int32
	var E, F, ag, ah, ai, G, aj, ak, k, f, H, t, al, u, am, an int32
	var d, ao, I, ap, aq, ar, J, as, at, au, av, g, aw, ax, K, L int32
	var ay, N, O, az, aA, aB, P, b, aC, aD, aE, e, Q, aF, aG, aH int32
	var R, aI, aJ, S, aK, aL, T, aM int32
	_, _, _, _, _ = ah, ao, ap, au, aF
	h = 0
	U = m.G0
	c = U - 32
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v&-2 != 2 {
		goto i
	}
	l = l0 + 48
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if W == 4 {
		goto j
	}
	w = 1
	Y = Fn9548(m, l, c+28, w)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto e
	}
	n = l
	o = h
	p = w
	q = 9
f:
	Fn9525(m, q, p, 0, o, n)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if j <= 0 {
		goto k
	}
	s = int32(*(*uint16)(unsafe.Add(a, _consts[51])))
	if uint32(s) <= uint32(j) {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, _consts[52]))
	if af != 0 {
		k = j
		goto g
	}
	if s == 0 {
		k = j
		goto g
	}
	E = 0
m:
	F = Fn9462(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 25544144
	ai = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(F))) = ai
	*(*int32)(unsafe.Add(a, _consts[52])) = F
	G = E + 1
	aj = int32(*(*uint16)(unsafe.Add(a, _consts[51])))
	if uint32(G) < uint32(aj) {
		E = G
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k = ak
g:
	f = l0 - -64
	if k != 14 {
		goto n
	}
	H = 0
o:
	if r != 0 {
		goto p
	}
	t = i
q:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if al == 4 {
		goto r
	}
	g = 0
	aw = Fn9626(m, f, g, g, g, g, g)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aE = m.G0
	e = aE - 272
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = 3209
	base.MemoryFill(m, e+140, int32(255), int32(128))
	if t&1 != 0 {
		goto t
	}
	Q = 134217732
u:
	*(*int32)(unsafe.Add(a, uint32(e)+268)) = Q
	aF = Fn12078(m, aD, e+136, e)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	m.G0 = e + 272
	if aG == 3206 {
		goto v
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	S = Fn11302(m, 25544080, aJ, f)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(S)+9)))
	if aL != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
y:
	D = 0
	r = D
	i = base.B2i32(C != D)
	goto d
z:
	r = base.B2i32(A == 0)
	i = int32(base.Ui32(int32(65536)) >> (uint(z<<3&248) % 32))
	goto d
i:
	Fn9524(m, 2, 3)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		n = h
		o = h
		p = h
		q = 1
		goto f
	}
a:
	return
e:
	if v == 2 {
		goto A
	}
	y = 3
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	z = aa - 1
	A = z & 255
	if uint32(A) < uint32(y) {
		goto z
	}
	B = l0 + 80
	C = Fn9545(m, B, 3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if C != 2 {
		goto y
	}
	n = B
	o = y
	p = 3
	q = 9
	goto f
j:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = X
	goto e
A:
	x = 1
	r = x
	i = x
	goto d
k:
	Fn9533(m, 1, 9205604, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	Fn9533(m, 1, 8956181, c+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
n:
	H = i
	goto o
p:
	t = H
	goto q
r:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if u == 0 {
		goto h
	}
	if u == 3205 {
		goto h
	}
	Fn9533(m, 2, 8677218, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
h:
	an = m.G0
	d = an - 272
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = u
	ao = Fn12079(m, d+140)
	a = m.M
	if t&1 != 0 {
		goto B
	}
	I = 134217732
C:
	*(*int32)(unsafe.Add(a, uint32(d)+268)) = I
	ap = Fn12078(m, k, d+136, d)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	m.G0 = d + 272
	if aq == 3206 {
		goto D
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+28))
	au = Fn11302(m, 25544080, at, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
B:
	I = 402653188
	goto C
D:
	ar = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[54])) = ar
	J = 0
	Fn8924(m, J, 2, 8717736, J)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
s:
	*(*int32)(unsafe.Add(a, _consts[54])) = 28
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if K == 10 {
		goto E
	}
	N = f
	O = K
F:
	switch O&255 - 2 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto K
	case 5:
		goto L
	case 6:
		goto M
	case 7:
		goto N
	case 8, 9, 13, 15:
		goto O
	case 10:
		goto P
	case 11:
		goto Q
	case 12:
		goto R
	case 14:
		goto S
	case 16:
		goto T
	case 17:
		goto U
	default:
		P = 8710061
	}
V:
	b = P
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn9532(m, 2, 8677934, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
T:
	P = 8704188
	goto V
H:
	b = 8779819
	goto b
G:
	b = 8799752
	goto b
O:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	b = 8493834
	goto b
S:
	b = 8894789
	goto b
R:
	b = 8890053
	goto b
L:
	b = 8414624
	goto b
Q:
	b = 8837936
	goto b
P:
	b = 8838188
	goto b
N:
	b = 8868385
	goto b
K:
	b = 8757634
	goto b
J:
	b = 8493975
	goto b
I:
	b = 8459706
	goto b
M:
	az = *(*int32)(unsafe.Add(a, uint32(N)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	b = aB + 16
	goto b
E:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	N = L + 8
	O = ay
	goto F
t:
	Q = 402653188
	goto u
v:
	aH = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[54])) = aH
	R = 0
	Fn8924(m, R, 2, 8717736, R)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
w:
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aM + 1
	goto x
}
func Fn4537(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, O, p, q, P, Q, R, e, S, r, s, T, U, V, f, W int32
	var t, b, X, u, v, Y, Z, aa, g, ab, w, x, ac, ad, ae, h int32
	var af, ag, y, z, ah, ai, aj, i, ak, A, B, al, am, an, j, ao int32
	var ap, C, D, aq, ar, as, k, at, E, F, au, av, aw, l, ax, G int32
	var H, d, ay, I, J, az, aA, aB, n, aC, K, L, aD, aE, aF, o int32
	var aG, N int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if O == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if p != 0 {
		goto g
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if s == T {
		goto i
	}
	f = s
j:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = W + 16
b:
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if t != 0 {
		goto k
	}
l:
	H = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if H != 0 {
		goto m
	}
n:
	return
g:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q == P {
		goto o
	}
	e = q
p:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = S + 16
	goto h
o:
	Fn11217(m, l1)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		R = *(*int32)(unsafe.Add(a, uint32(l1)))
		e = R
		goto p
	}
a:
	return
i:
	Fn11217(m, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = V
	goto j
k:
	b = t
q:
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if X == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if u != 0 {
		goto r
	}
s:
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if x == ac {
		goto t
	}
	h = x
u:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = af + 16
c:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ag == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if y != 0 {
		goto v
	}
w:
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if A == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if B == al {
		goto x
	}
	j = B
y:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ao + 16
d:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if C != 0 {
		goto z
	}
A:
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if E == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if F == au {
		goto B
	}
	l = F
C:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax + 16
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if G != 0 {
		b = G
		goto q
	}
	goto l
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if v == Y {
		goto D
	}
	g = v
E:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab + 16
	goto s
D:
	Fn11217(m, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = aa
	goto E
t:
	Fn11217(m, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = ae
	goto u
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if z == ah {
		goto F
	}
	i = z
G:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak + 16
	goto w
F:
	Fn11217(m, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = aj
	goto G
x:
	Fn11217(m, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = an
	goto y
z:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if D == aq {
		goto H
	}
	k = D
I:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = at + 16
	goto A
H:
	Fn11217(m, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = as
	goto I
B:
	Fn11217(m, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = aw
	goto C
m:
	d = H
J:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ay == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if I != 0 {
		goto K
	}
L:
	K = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if K == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if L == aD {
		goto M
	}
	o = L
N:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(o))) = K
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aG + 16
f:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if N != 0 {
		d = N
		goto J
	}
	goto n
K:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if J == az {
		goto O
	}
	n = J
P:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(n))) = I
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aC + 16
	goto L
O:
	Fn11217(m, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = aB
	goto P
M:
	Fn11217(m, l1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = aF
	goto N
}
func Fn4855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aK, f, c, h, aL, v, aM, aN, aO, T, U, w, x, V, aP, W int32
	var aQ, X, y, Y, z, aR, aS, Z, aT, A, d, aU, g, aV, B, aW int32
	var aX, o, l, aa, C, i, aY, aZ, ab, a0, ac, ad, ae, a1, a2, D int32
	var a3, a4, a5, af, a6, p, ag, a7, e, E, ah, F, k, G, n, ai int32
	var H, aj, ak, q, r, al, am, a8, an, ao, a9, ba, I, J, bb, ap int32
	var K, aq, s, t, bc, ar, bd, be, as, L, at, N, u, au, av, bf int32
	var bg, bh, bi, bj, aw, bk, bl, ax, bm, bn, bo, bp, ay, O, j, bq int32
	var br, az, bs, aA, aB, aC, bt, bu, aD, aE, b, bv, aF int32
	var P, aG, bw, Q, aH, bx, R, aI, by, S, aJ, bz int64
	_ = a9
	aK = m.G0
	f = aK - 160
	m.G0 = f
	c = -1
	h = Fn4853(m, l0, l4, l1, 8622652, l2|2)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if h != 0 {
		goto i
	}
	aF = c
j:
	m.G0 = f + 160
	return aF
b:
	return 0
i:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if v == 0 {
		b = c
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aM == 0 {
		b = c
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if aN == 0 {
		b = c
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if aO != 4 {
		b = c
		goto a
	}
	T = v + 16
	U = 8620901
	if T == U {
		goto k
	}
	w = T
	x = U
	V = 4
l:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[55]))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[55]))))
	if W == X {
		goto m
	}
	z = W - X
f:
	if z != 0 {
		b = c
		goto a
	}
	Fn4829(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	A = 0
	d = Fn4877(m, Z+16, aT, A, A, A)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if d == 0 {
		b = c
		goto a
	}
	g = aS + 17
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aV == 0 {
		goto n
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if aX&8 != 0 {
		b = c
		goto a
	}
	o = d + 36
	l = Fn27955(m, g)
	a = m.M
	aa = Fn11250(m, o, g, l)
	a = m.M
	if aa != 0 {
		goto o
	}
	a2 = Fn11250(m, d+80, g, l)
	a = m.M
	if a2 != 0 {
		goto p
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+132)))
	if a4&8 != 0 {
		b = c
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+148))
	if a5 == 0 {
		b = c
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if af == 0 {
		b = c
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+140))
	p = a6 + 20
	ag = af * 24
q:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(p-12))))
	if a7 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(l) <= uint32(E) {
		goto c
	}
	if E == 0 {
		goto r
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if ah == 0 {
		goto s
	}
	F = e + 17
	k = g
	G = E - 1
	n = ah
t:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if n != ai {
		q = k
		r = n
		goto d
	}
	if ai == 0 {
		q = k
		r = n
		goto d
	}
	if G == 0 {
		q = k
		r = n
		goto d
	}
	H = 1
	aj = k + H
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ak != 0 {
		F = F + H
		k = aj
		G = G - H
		n = ak
		goto t
	}
	q = aj
	r = 0
d:
	al = q
	am = r
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	an = am - a8
v:
	if an != 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ao == 0 {
		goto w
	}
	I = ao
x:
	J = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(J+(bb|I)<<2)))
	if ap == -1 {
		goto y
	}
	K = ap + J
	aq = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if aq == e {
		N = K
		goto g
	}
	s = K
	t = aq
z:
	bc = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if bc != I {
		goto e
	}
	if t == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ar != bd {
		goto e
	}
	be = Fn27942(m, t+16, e+16, ar)
	a = m.M
	if be == 0 {
		N = s
		goto g
	}
e:
	as = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if as == -1 {
		goto A
	}
	L = as + J
	at = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if at != e {
		s = L
		t = at
		goto z
	}
	N = L
g:
	u = N
h:
	if u == 0 {
		b = c
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if av == 0 {
		b = c
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(au)+106)))
	if bf&16 == 0 {
		b = c
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g + bg
	bh = Fn11843(m, f+156, 4096, 8559507, f)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)+156))
	aw = 0
	bk = Fn9261(m, bj, aw, f+8, aw)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+156))
	if bk == 0 {
		goto B
	}
	Fn9438(m, ax)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
c:
	aD = 24
	aE = ag - aD
	if aE != 0 {
		p = p + aD
		ag = aE
		goto q
	}
	b = c
a:
	Fn7980(m, h)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	aF = b
	goto j
k:
	z = 0
	goto f
C:
	z = 0
	goto f
m:
	y = 1
	Y = V - y
	if Y != 0 {
		w = w + y
		x = x + y
		V = Y
		goto l
	}
	goto C
n:
	B = 0
	base.MemoryFill(m, l3, B, int32(144))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = 16895
	P = int64(*(*uint32)(unsafe.Add(a, uint32(d)+172)))
	*(*int64)(unsafe.Add(a, uint32(l3)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(l3)+104)) = P
	*(*int64)(unsafe.Add(a, uint32(l3)+72)) = P
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+228)))
	if aW&4 == B {
		goto D
	}
E:
	aG = -1
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = aG
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3)+64)) = aG
	*(*int32)(unsafe.Add(a, uint32(l3)+56)) = -1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 12
	b = B
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = 16749
	goto E
o:
	C = 0
	i = *(*int32)(unsafe.Add(a, uint32(aa)))
	base.MemoryFill(m, l3, C, int32(144))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(i)+106)))
	if aY&8 == C {
		goto F
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ac = a0&511 | 16384
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = ac
	ad = ac
	ae = i + 4
G:
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(ae))))
	*(*int64)(unsafe.Add(a, uint32(l3)+88)) = Q
	*(*int64)(unsafe.Add(a, uint32(l3)+104)) = Q
	*(*int64)(unsafe.Add(a, uint32(l3)+72)) = Q
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+228)))
	if a1&4 == 0 {
		goto H
	}
I:
	aH = -1
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = aH
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 12
	bx = int64(*(*uint16)(unsafe.Add(a, uint32(i)+104)))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(l3)+64)) = aH
	*(*int32)(unsafe.Add(a, uint32(l3)+56)) = -1
	b = C
	goto a
F:
	bw = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	*(*int64)(unsafe.Add(a, uint32(l3)+48)) = bw
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ab = aZ&511 | 32768
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = ab
	ad = ab
	ae = i + 4
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = ad & 65389
	goto I
p:
	D = 0
	base.MemoryFill(m, l3, D, int32(144))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = 16895
	R = int64(*(*uint32)(unsafe.Add(a, uint32(d)+172)))
	*(*int64)(unsafe.Add(a, uint32(l3)+88)) = R
	*(*int64)(unsafe.Add(a, uint32(l3)+104)) = R
	*(*int64)(unsafe.Add(a, uint32(l3)+72)) = R
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+228)))
	if a3&4 == D {
		goto J
	}
K:
	aI = -1
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = aI
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3)+64)) = aI
	*(*int32)(unsafe.Add(a, uint32(l3)+56)) = -1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 12
	b = D
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = 16749
	goto K
r:
	an = 0
	goto v
s:
	al = g
	am = 0
	goto u
w:
	a9 = Fn11765(m, e)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = ba
	goto x
y:
	u = 0
	goto h
A:
	u = 0
	goto h
B:
	bm = Fn4875(m, d, ax, bh, g, l)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)+156))
	Fn9438(m, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	if bm != 0 {
		b = c
		goto a
	}
	ay = Fn11250(m, o, g, l)
	a = m.M
	if ay == 0 {
		b = c
		goto a
	}
	O = 0
	j = *(*int32)(unsafe.Add(a, uint32(ay)))
	base.MemoryFill(m, l3, O, int32(144))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(j)+106)))
	if bq&8 == O {
		goto L
	}
	bs = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aA = bs&511 | 16384
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = aA
	aB = aA
	aC = j + 4
M:
	S = int64(*(*uint32)(unsafe.Add(a, uint32(aC))))
	*(*int64)(unsafe.Add(a, uint32(l3)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(l3)+104)) = S
	*(*int64)(unsafe.Add(a, uint32(l3)+72)) = S
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+228)))
	if bt&4 == 0 {
		goto N
	}
O:
	aJ = -1
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = aJ
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 12
	bz = int64(*(*uint16)(unsafe.Add(a, uint32(j)+104)))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bz
	*(*int64)(unsafe.Add(a, uint32(l3)+64)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l3)+56)) = -1
	b = O
	goto a
L:
	by = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	*(*int64)(unsafe.Add(a, uint32(l3)+48)) = by
	br = *(*int32)(unsafe.Add(a, uint32(j)+16))
	az = br&511 | 32768
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = az
	aB = az
	aC = j + 4
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = aB & 65389
	goto O
}
func Fn5128(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, U, c, V, W, b, X, Y, Z, aa, ab, ac, ad, d, x, ae int32
	var y, af, p, ag, z, A, ah, ai, B, C, D, E, aj, ak, i, F int32
	var al, am, q, e, j, an, G, ao, H, ap, aq, ar, r, I, as, at int32
	var au, av, J, aw, ax, ay, k, az, K, L, s, f, t, h, N, u int32
	var O, P, l, n, Q, R, aA, aB, aC, v, aD, aE, g, aF, aG, S int32
	var aH, w, aI, T, aJ int32
	_, _ = Y, ax
	o = 0
	U = m.G0
	c = U - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if V == 8 {
		goto h
	}
i:
	X = *(*int32)(unsafe.Add(a, _consts[56]))
	Y = Fn9980(m, X, 8413189, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
k:
	ad = m.G0
	d = ad - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	x = 1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ae != x {
		goto l
	}
	p = l0 + 48
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ag == 4 {
		goto m
	}
	A = 1
	ah = Fn9548(m, p, d+12, A)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto n
	}
	B = p
	C = A
	D = 9
o:
	E = 0
	Fn9525(m, D, C, E, E, B)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	q = -1
d:
	m.G0 = d + 16
	if q == -1 {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if an&2 != 0 {
		goto q
	}
	as = Fn5446(m, b, j, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if 0 <= as {
		goto e
	}
	Fn9438(m, j)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	aa = Fn5545(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if 0 <= aa {
		goto k
	}
	Fn5012(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto j
h:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(W-8)))
	if b != 0 {
		goto r
	}
	goto i
a:
	return
f:
	F = 0
	if i < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	al = Fn5471(m, b, 0, c, 9029005, 8961760, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = al
	q = F
	goto d
n:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = ak
	goto f
l:
	y = 1
	Fn9524(m, y, y)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = o
	C = o
	D = x
	goto o
m:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	i = z
	goto f
s:
	q = -1
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	Fn9438(m, j)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if J == 0 {
		goto t
	}
	if J&2 != 0 {
		goto g
	}
	k = Fn5458(m, b, c+12)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if k != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	G = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if G != 0 {
		goto w
	}
x:
	Fn11741(m, b+136, e)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+140))
	r = ar
	I = aq
y:
	if e != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e + r
	goto e
w:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+144))
	H = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(e) < uint32(ao-H) {
		r = H
		I = G
		goto y
	}
	goto x
z:
	base.MemoryCopy(m, r+I, j, e)
	goto A
t:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = Fn5503(m, l0, l1, b, 0, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
g:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = Fn5549(m, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(v))) = 3842
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(v)+4)) = uint8(aE)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aF != 10 {
		goto B
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	T = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	if T&65280 == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ + 1
	goto b
u:
	K = 9121617
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if L == 0 {
		goto C
	}
	s = k + 1
	f = K
	t = 6
	h = L
D:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != N {
		l = f
		n = h
		goto c
	}
	if N == 0 {
		l = f
		n = h
		goto c
	}
	if t == 0 {
		l = f
		n = h
		goto c
	}
	u = 1
	O = f + u
	P = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if P != 0 {
		s = s + u
		f = O
		t = t - u
		h = P
		goto D
	}
	l = O
	n = 0
c:
	Q = l
	R = n
E:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	Fn9438(m, k)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if R-aA == 0 {
		goto g
	}
	goto v
C:
	Q = K
	R = 0
	goto E
B:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if S&65280 == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aH + 1
	goto b
}
func Fn6308(m *base.Module) int32 {
	a := m.M
	var E, ai, b, F, aj, ak, al, r, k, G, am, an, ao, l, H, ap int32
	var I, f, J, n, aq, ar, as, c, K, L, N, at, au, av, O, aw int32
	var P, Q, ax, ay, s, t, az, R, u, S, o, p, aA, T, aB, aC int32
	var U, v, V, w, q, W, x, aD, y, aE, z, aF, aG, aH, i, X int32
	var Y, A, B, aI, aJ, aK, Z, aL, aa, ab, ac, aM, aN, ad, aO, aP int32
	var aQ, C, D, aR, d, e, aS, aT, aU, j, aV, aW, g, aX, ae, af int32
	var ag, ah, aY, aZ, a0, h int32
	_, _, _ = ax, aF, aJ
	E = 0
	ai = m.G0
	b = ai - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	F = Fn8035(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if ak == 1 {
		goto h
	}
i:
	r = *(*int32)(unsafe.Add(a, _consts[58]))
	k = *(*int32)(unsafe.Add(a, uint32(r)+8))
	G = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	am = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	if G&65280 != 0 {
		goto j
	}
	l = k
k:
	H = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if H != 0 {
		goto l
	}
m:
	Fn11796(m, b+16)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn8037(m, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if C != 0 {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[59]))
	h = a0
c:
	m.G0 = b + 48
	return h
a:
	return 0
h:
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+48)) = uint8(al)
	goto i
j:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = an + 1
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = ao
	goto k
l:
	ap = *(*int32)(unsafe.Add(a, uint32(l)+16))
	I = H
	f = ap
	J = E
	n = E
o:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aq&4 != 0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+20))
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = ar
	K = as
	L = n
	N = f + 24
q:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if at == 0 {
		goto b
	}
	if c == 0 {
		goto r
	}
	av = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if av != 10 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[58]))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	if aw != 7 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q == 0 {
		goto s
	}
	s = Q
t:
	t = *(*int32)(unsafe.Add(a, uint32(P)+16))
	az = *(*int32)(unsafe.Add(a, uint32(P)+12))
	R = *(*int32)(unsafe.Add(a, uint32(t+(az|s)<<2)))
	if R == -1 {
		goto u
	}
	u = R + t
	S = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if S == c {
		w = u
		goto e
	}
	o = u
	p = S
v:
	aA = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aA != s {
		goto d
	}
	if p == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T != aB {
		goto d
	}
	aC = Fn27942(m, p+16, c+16, T)
	a = m.M
	if aC == 0 {
		w = o
		goto e
	}
d:
	U = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if U == -1 {
		goto w
	}
	v = U + t
	V = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if V != c {
		o = v
		p = V
		goto v
	}
	w = v
e:
	q = w
f:
	if q == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 127 < uint32(W) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if x == 0 {
		goto x
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = aD + 1
	aE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(y) < uint32(aE) {
		i = y
		X = x
		goto y
	}
	z = y
z:
	aF = Fn11736(m, b+40, z, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	i = z
	X = aH
y:
	*(*uint8)(unsafe.Add(a, uint32(i+X+15))) = uint8(W)
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = i
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = A + i
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(aI) <= uint32(B) {
		goto A
	}
	aa = i
	ab = Y
B:
	if A != 0 {
		goto C
	}
D:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = B
	Fn8030(m, b+40, q, b+36)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
b:
	ad = I - 1
	if ad != 0 {
		I = ad
		f = N
		J = c
		n = L
		goto o
	}
	goto m
p:
	c = J
	K = n
	L = n + 1
	N = f + 16
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	Fn8924(m, 0, 2, 8953180, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
s:
	ax = Fn11765(m, c)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = ay
	goto t
u:
	q = 0
	goto f
w:
	q = 0
	goto f
x:
	z = 1
	goto z
A:
	aJ = Fn11736(m, b+40, B, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aL = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = aL
	ab = Z
	goto B
C:
	ac = 16
	base.MemoryCopy(m, aa+ab+ac, c+ac, A)
	goto D
n:
	D = 0
	aR = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*uint8)(unsafe.Add(a, uint32(C+aR)+16)) = uint8(D)
	d = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if d == D {
		h = D
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(aS) <= uint32(e) {
		goto E
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aT&64 != 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if aU != 1 {
		goto g
	}
	j = Fn9490(m, d, 1, e, 24)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	aW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aW & -513
	h = j
	goto c
E:
	h = d
	goto c
g:
	g = Fn9485(m, e&-8+24)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(ae) {
		goto F
	}
	af = ae
G:
	ag = af + 1
	if ag != 0 {
		goto H
	}
I:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aY&64 != 0 {
		h = g
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ - 1
	h = g
	goto c
F:
	af = e
	goto G
H:
	ah = 16
	base.MemoryCopy(m, g+ah, d+ah, ag)
	goto I
}
func Fn6525(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, R, S, T, U, V, W, X, Y, Z, aa, ab, i, ac, ad int32
	var ae, e, af, n, u, ag, x, y, ah, c, ai, aj, ak, al, j, f int32
	var am, o, an, ao, ap, z, aq, ar, as, at, au, av, k, g, aw, p int32
	var ax, ay, az, A, B, aA, d, q, aB, aC, C, aD, aE, D, aF, aG int32
	var aH, E, aI, aJ, aK, F, aL, aM, G, aN, aO, aP, aQ, aR, H, aS int32
	var l, h, aT, r, aU, aV, aW, I, J, aX, aY, v, w, K, aZ, a0 int32
	var a1, a2, a3, L, a4 int32
	var N, s, t, O, P int64
	_, _, _, _ = ad, ai, aX, a2
	Q = m.G0
	b = Q - 80
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 72
	S = Fn9560(m, R, 8509542, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == -1 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if W != 8 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Z != 32 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(i) <= 15 {
		goto g
	}
	if 4294967271 <= uint32(i) {
		goto h
	}
	e = Fn9485(m, i&-8+24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	n = e + 16
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	N = int64(*(*uint32)(unsafe.Add(a, uint32(b)+52)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	s = int64(*(*uint32)(unsafe.Add(a, uint32(b)+48)))
	if 16 <= uint64(s) {
		goto i
	}
	w = -1
j:
	K = b + 56
	if K != 0 {
		goto k
	}
l:
	if w != 0 {
		goto m
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if uint64(base.I64_extend_i32_u(i)) < uint64(P) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	L = base.I32_wrap_i64(P)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(L+n))) = uint8(a4)
b:
	m.G0 = b + 80
	return
a:
	return
d:
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn6476(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
e:
	X = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn9536(m, X, 3, 8749536, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
f:
	aa = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn9536(m, aa, 4, 8747196, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	ac = *(*int32)(unsafe.Add(a, _consts[61]))
	ad = Fn9980(m, ac, 8424405, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
i:
	t = s - 16
	ah = m.G0
	c = ah - 352
	m.G0 = c
	ai = Fn27448(m, c+32, 64, x, y)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn27387(m, c+96, c+32)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = m.G0
	j = al - 16
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c + 32
	f = 0
o:
	am = *(*int32)(unsafe.Add(a, uint32(j)+12))
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(am+f))) = uint8(o)
	an = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(an+f+1))) = uint8(o)
	ao = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(ao+f+2))) = uint8(o)
	ap = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(ap+f+3))) = uint8(o)
	z = f + 4
	if 64 != z {
		f = z
		goto o
	}
	Fn27388(m, c+96, ag, N)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = N
	Fn27388(m, c+96, c+24, 8)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn27388(m, c+96, u, t)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t
	Fn27388(m, c+96, c+24, 8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn27389(m, c+96, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = m.G0
	k = av - 16
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c + 96
	g = 0
p:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(aw+g))) = uint8(p)
	ax = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(ax+g+1))) = uint8(p)
	ay = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(ay+g+2))) = uint8(p)
	az = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(az+g+3))) = uint8(p)
	A = g + 4
	if 256 != A {
		g = A
		goto p
	}
	B = 0
	aA = m.G0
	d = aA - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u + base.I32_wrap_i64(s) - 16
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(B)
	q = B
q:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = aC + q
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = aE + q
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aG = aB | (aD ^ aF)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aG)
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	E = 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(C+E))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(D+E))))
	aK = aH | (aI ^ aJ)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aK)
	F = q + 2
	if F != 16 {
		q = F
		goto q
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aL)
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	G = 1
	aN = aM - G
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aN)
	aO = int32(*(*uint16)(unsafe.Add(a, _consts[62])))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	aQ = int32(uint32(aO)>>2) ^ int32(uint32(aP)>>15)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aQ)
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	H = aR - G
	aS = m.G0
	l = aS - 16
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	h = 0
r:
	aT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(aT+h))) = uint8(r)
	aU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(aU+h+1))) = uint8(r)
	aV = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(aV+h+2))) = uint8(r)
	aW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(aW+h+3))) = uint8(r)
	I = h + 4
	if 16 != I {
		h = I
		goto r
	}
	if n == 0 {
		v = H
		goto c
	}
	if H != 0 {
		goto s
	}
	aX = Fn27449(m, n, u, t, x, 1, y)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	v = 0
c:
	m.G0 = c + 352
	w = v
	goto j
s:
	J = base.I32_wrap_i64(t)
	if J != 0 {
		goto t
	}
u:
	v = -1
	goto c
t:
	base.MemoryFill(m, n, int32(0), J)
	goto u
k:
	if w != 0 {
		goto v
	}
	O = s - 16
w:
	*(*int64)(unsafe.Add(a, uint32(K))) = O
	goto l
v:
	O = 0
	goto w
m:
	Fn9438(m, e)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	Fn9438(m, e)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[61]))
	a2 = Fn9980(m, a1, 8424405, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6526(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, B, C, D, E, F, G, H, I, J, q, K, L int32
	var N, n, d, O, j, P, Q, r, s, t, R, c, S, T, u, U int32
	var h, f, V, k, W, X, Y, v, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, i, g, ai, l, aj, ak, al, w, am, an, ao, ap, aq, x, ar int32
	var o, e, p int64
	_, _ = L, ap
	y = m.G0
	b = y - 80
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 72
	A = Fn9560(m, z, 8509542, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if E != 12 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if H != 32 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(q+41) <= 16 {
		goto f
	}
	n = q + 16
	d = Fn9485(m, n&-8+24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	o = int64(*(*uint32)(unsafe.Add(a, uint32(b)+52)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	s = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e = int64(*(*uint32)(unsafe.Add(a, uint32(b)+48)))
	if uint64(e) < 4294967280 {
		goto g
	}
	Fn27482(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 80
	return
a:
	return
c:
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn6476(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
d:
	F = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn9536(m, F, 3, 8749338, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
e:
	I = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn9536(m, I, 4, 8746902, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
f:
	K = *(*int32)(unsafe.Add(a, _consts[61]))
	L = Fn9980(m, K, 8424405, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
h:
	p = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if base.B2i32(uint64(p) <= uint64(base.I64_extend_i32_u(n)))&base.B2i32(18446744069414584345 < uint64(p-4294967271)) == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	x = base.I32_wrap_i64(p)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(x+j))) = uint8(ar)
	goto b
g:
	t = b + 56
	R = m.G0
	c = R - 336
	m.G0 = c
	Fn27450(m, c+16, r, s)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn27387(m, c+80, c+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	u = 16
	U = m.G0
	h = U - u
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c + u
	f = 0
j:
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(V+f))) = uint8(k)
	W = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(W+f+1))) = uint8(k)
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(X+f+2))) = uint8(k)
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(Y+f+3))) = uint8(k)
	v = f + 4
	if 64 != v {
		f = v
		goto j
	}
	Fn27388(m, c+80, Q, o)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn27388(m, c+80, 24417072, (0-o)&15)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn27452(m, j, P, e, r, 1, s)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn27388(m, c+80, j, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn27388(m, c+80, 24417072, (0-e)&15)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	Fn27388(m, c+80, c+8, 8)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	Fn27388(m, c+80, c+8, 8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn27389(m, c+80, j+base.I32_wrap_i64(e))
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = m.G0
	i = ah - 16
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c + 80
	g = 0
k:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(ai+g))) = uint8(l)
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(aj+g+1))) = uint8(l)
	ak = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(ak+g+2))) = uint8(l)
	al = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(al+g+3))) = uint8(l)
	w = g + 4
	if 256 != w {
		g = w
		goto k
	}
	m.G0 = c + 336
	if t != 0 {
		goto l
	}
m:
	goto h
l:
	*(*int64)(unsafe.Add(a, uint32(t))) = e + 16
	goto m
i:
	Fn9438(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[61]))
	ap = Fn9980(m, ao, 8424405, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7171(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, C, aq, ar, D, t, as, b, l, E, at, u, F, au, av, G int32
	var e, g, aw, ax, ay, H, c, I, J, K, L, az, v, N, aA, n int32
	var aB, aC, aD, h, o, i, p, O, w, P, x, Q, R, S, T, f int32
	var y, j, U, V, W, z, X, aE, Y, Z, aa, ab, ac, ad, ae, af int32
	var q, A, r, ag, aF, aG, ah, ai, s, B, aH, aj, aI int32
	var aJ int64
	var aK, ak, k, al, am, an, ao, ap float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto j
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if ar&8 == 0 {
		goto k
	}
	D = 10
l:
	t = 0
	Fn9525(m, D, d, t, t, t)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	return
k:
	b = l0 + 48
	l = 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if d == l {
		goto m
	}
	switch E - 4 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	ad = l
	ae = b
	af = 1
p:
	q = ad
	A = af
	r = ae
b:
	if A == 0 {
		goto q
	}
	if uint32(d) <= uint32(q) {
		s = r
		goto c
	}
	A = 0
	goto b
j:
	C = 1
	Fn9524(m, C, -1)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		D = C
		goto l
	}
a:
	return
m:
	if E != 7 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if F == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)+8))
	av = *(*int32)(unsafe.Add(a, uint32(u)+16))
	G = F
	e = av
	g = 0
s:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if aw == 0 {
		c = g
		goto e
	}
	if g == 0 {
		c = e
		goto e
	}
	ax = Fn11676(m, g, e)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if 0 < ax {
		goto t
	}
	H = g
u:
	c = H
e:
	I = G - 1
	if I != 0 {
		G = I
		e = e + (au<<1&8 ^ 24)
		g = c
		goto s
	}
	if c == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J&65280 == 0 {
		n = c
		goto f
	}
	if J&255 == 10 {
		goto v
	}
	v = c
w:
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aA + 1
	n = v
f:
	aJ = *(*int64)(unsafe.Add(a, uint32(n)))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(l1))) = aJ
	return
r:
	Fn9530(m, 1, 6, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	return
d:
	Fn9533(m, 1, 8468620, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	return
t:
	H = e
	goto u
v:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = K + 8
	az = int32(*(*uint8)(unsafe.Add(a, uint32(K)+17)))
	if az == 0 {
		n = L
		goto f
	}
	v = L
	goto w
c:
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	aH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	if aj&65280 != 0 {
		goto x
	}
y:
	return
g:
	ad = ab
	ae = ac
	af = 0
	goto p
h:
	f = R
	y = T
	j = S
	k = ak
i:
	if y == 0 {
		goto z
	}
	if uint32(d) <= uint32(f) {
		s = j
		goto c
	}
	z = b + f<<4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if X == 5 {
		goto A
	}
	if X != 4 {
		ab = f
		ac = j
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	an = base.F64_convert_i32_s(aE)
	Y = base.F64_gt(k, an)
	if Y != 0 {
		goto B
	}
	ao = k
C:
	if Y != 0 {
		goto D
	}
	Z = j
E:
	ap = ao
	aa = Z
F:
	f = f + 1
	y = 1
	j = aa
	k = ap
	goto i
o:
	aK = *(*float64)(unsafe.Add(a, uint32(b)))
	R = l
	S = b
	ak = aK
	T = 1
	goto h
n:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	h = aD
	o = l
	i = l0 - -64
	p = b
G:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if O != 4 {
		goto H
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w < h {
		goto I
	}
	P = p
J:
	if h < w {
		goto K
	}
	x = w
L:
	Q = o + 1
	if d != Q {
		h = x
		o = Q
		i = i + 16
		p = P
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	return
H:
	if O != 5 {
		ab = o
		ac = p
		goto g
	}
	R = o
	S = p
	ak = base.F64_convert_i32_s(h)
	T = 0
	goto h
I:
	P = i
	goto J
K:
	x = h
	goto L
A:
	y = 0
	goto i
z:
	U = b + f<<4
	al = *(*float64)(unsafe.Add(a, uint32(U)))
	V = base.F64_gt(k, al)
	if V != 0 {
		goto M
	}
	am = k
N:
	if V != 0 {
		goto O
	}
	W = j
P:
	ap = am
	aa = W
	goto F
M:
	am = al
	goto N
O:
	W = U
	goto P
B:
	ao = an
	goto C
D:
	Z = z
	goto E
q:
	ag = b + q<<4
	aF = Fn11676(m, ag, r)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF < 0 {
		goto Q
	}
	ah = r
R:
	ai = 1
	q = q + ai
	A = ai
	r = ah
	goto b
Q:
	ah = ag
	goto R
x:
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aI + 1
	goto y
}
func Fn7173(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, C, aq, ar, D, t, as, b, l, E, at, u, F, au, av, G int32
	var e, g, aw, ax, ay, H, c, I, J, K, L, az, v, N, aA, n int32
	var aB, aC, aD, h, o, i, p, O, w, P, x, Q, R, S, T, f int32
	var y, j, U, V, W, z, X, aE, Y, Z, aa, ab, ac, ad, ae, af int32
	var q, A, r, ag, aF, aG, ah, ai, s, B, aH, aj, aI int32
	var aJ int64
	var aK, ak, k, al, am, an, ao, ap float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto j
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if ar&8 == 0 {
		goto k
	}
	D = 10
l:
	t = 0
	Fn9525(m, D, d, t, t, t)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	return
k:
	b = l0 + 48
	l = 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if d == l {
		goto m
	}
	switch E - 4 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	ad = l
	ae = b
	af = 1
p:
	q = ad
	A = af
	r = ae
b:
	if A == 0 {
		goto q
	}
	if uint32(d) <= uint32(q) {
		s = r
		goto c
	}
	A = 0
	goto b
j:
	C = 1
	Fn9524(m, C, -1)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		D = C
		goto l
	}
a:
	return
m:
	if E != 7 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if F == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)+8))
	av = *(*int32)(unsafe.Add(a, uint32(u)+16))
	G = F
	e = av
	g = 0
s:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if aw == 0 {
		c = g
		goto e
	}
	if g == 0 {
		c = e
		goto e
	}
	ax = Fn11676(m, g, e)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax < 0 {
		goto t
	}
	H = g
u:
	c = H
e:
	I = G - 1
	if I != 0 {
		G = I
		e = e + (au<<1&8 ^ 24)
		g = c
		goto s
	}
	if c == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J&65280 == 0 {
		n = c
		goto f
	}
	if J&255 == 10 {
		goto v
	}
	v = c
w:
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aA + 1
	n = v
f:
	aJ = *(*int64)(unsafe.Add(a, uint32(n)))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(l1))) = aJ
	return
r:
	Fn9530(m, 1, 6, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	return
d:
	Fn9533(m, 1, 8468620, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	return
t:
	H = e
	goto u
v:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = K + 8
	az = int32(*(*uint8)(unsafe.Add(a, uint32(K)+17)))
	if az == 0 {
		n = L
		goto f
	}
	v = L
	goto w
c:
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	aH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	if aj&65280 != 0 {
		goto x
	}
y:
	return
g:
	ad = ab
	ae = ac
	af = 0
	goto p
h:
	f = R
	y = T
	j = S
	k = ak
i:
	if y == 0 {
		goto z
	}
	if uint32(d) <= uint32(f) {
		s = j
		goto c
	}
	z = b + f<<4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if X == 5 {
		goto A
	}
	if X != 4 {
		ab = f
		ac = j
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	an = base.F64_convert_i32_s(aE)
	Y = base.F64_lt(k, an)
	if Y != 0 {
		goto B
	}
	ao = k
C:
	if Y != 0 {
		goto D
	}
	Z = j
E:
	ap = ao
	aa = Z
F:
	f = f + 1
	y = 1
	j = aa
	k = ap
	goto i
o:
	aK = *(*float64)(unsafe.Add(a, uint32(b)))
	R = l
	S = b
	ak = aK
	T = 1
	goto h
n:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	h = aD
	o = l
	i = l0 - -64
	p = b
G:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if O != 4 {
		goto H
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if h < w {
		goto I
	}
	P = p
J:
	if w < h {
		goto K
	}
	x = w
L:
	Q = o + 1
	if d != Q {
		h = x
		o = Q
		i = i + 16
		p = P
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	return
H:
	if O != 5 {
		ab = o
		ac = p
		goto g
	}
	R = o
	S = p
	ak = base.F64_convert_i32_s(h)
	T = 0
	goto h
I:
	P = i
	goto J
K:
	x = h
	goto L
A:
	y = 0
	goto i
z:
	U = b + f<<4
	al = *(*float64)(unsafe.Add(a, uint32(U)))
	V = base.F64_lt(k, al)
	if V != 0 {
		goto M
	}
	am = k
N:
	if V != 0 {
		goto O
	}
	W = j
P:
	ap = am
	aa = W
	goto F
M:
	am = al
	goto N
O:
	W = U
	goto P
B:
	ao = an
	goto C
D:
	Z = z
	goto E
q:
	ag = b + q<<4
	aF = Fn11676(m, ag, r)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if 0 < aF {
		goto Q
	}
	ah = r
R:
	ai = 1
	q = q + ai
	A = ai
	r = ah
	goto b
Q:
	ah = ag
	goto R
x:
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aI + 1
	goto y
}
func Fn7834(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, b, o, aa, v, ab, ac, ad, F, ae, G, H, af, ag, p, c int32
	var q, ah, w, ai, aj, ak, I, al, J, am, an, x, r, K, L, j int32
	var e, g, N, O, s, P, ao, Q, R, d, y, z, ap, aq, t, S int32
	var ar, as, T, U, f, A, B, at, au, C, av, h, k, u, i, aw int32
	var ax, ay, l, az, V, aA, n, aB, W, D, X, Y, aC, E, aD int32
	Z = m.G0
	b = Z - 288
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aa == 6 {
		p = l1
		c = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	if v&65280 != 0 {
		goto j
	}
	F = v
k:
	if F&255 == 6 {
		goto l
	}
	G = b + 16
	H = Fn9554(m, G, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if H != 0 {
		p = G
		c = H
		goto b
	}
	Fn9530(m, 1, 4, b+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	X = b + 16
	Y = l2
m:
	Fn11796(m, X)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	E = Y
n:
	if E == b {
		goto o
	}
f:
	m.G0 = b + 288
	return
b:
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ah == 6 {
		x = l2
		r = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	if w&65280 != 0 {
		goto p
	}
	I = w
q:
	if I&255 == 6 {
		goto r
	}
	J = Fn9554(m, b, 2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if J != 0 {
		x = b
		r = J
		goto c
	}
	Fn9530(m, 2, 4, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	D = b
s:
	if p != b+16 {
		E = D
		goto n
	}
	X = p
	Y = D
	goto m
j:
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ac + 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	F = ad
	goto k
l:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = b + 16
	c = ae
	goto b
a:
	return
c:
	K = 16
	L = r + K
	j = c + K
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = j + e
	N = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if N == 1 {
		goto t
	}
	Fn7831(m, L, N, b+32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if e == 0 {
		f = j
		goto g
	}
	t = j
	S = e
u:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+(b+32)))))
	if as == 0 {
		f = t
		goto g
	}
	T = 1
	U = S - T
	if U != 0 {
		t = t + T
		S = U
		goto u
	}
	f = g
g:
	if f == g {
		goto v
	}
	A = g
w:
	B = A - 1
	at = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+(b+32)))))
	if au == 0 {
		C = A
		goto h
	}
	if f != B {
		A = B
		goto w
	}
	C = f
h:
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = f
	k = C
	u = av
d:
	i = k - h
	if i == u {
		goto x
	}
	if h == k {
		goto y
	}
	l = Fn9485(m, i&-8+24)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	V = l + 16
	if i != 0 {
		goto z
	}
A:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(i+V))) = uint8(aA)
	n = l
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	aB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aB&64 != 0 {
		goto B
	}
	W = 262
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W
	D = x
	goto s
p:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	I = ak
	goto q
r:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	x = b
	r = al
	goto c
t:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if e == 0 {
		d = j
		goto i
	}
	s = j
	P = e
D:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ao != O {
		d = s
		goto i
	}
	Q = 1
	R = P - Q
	if R != 0 {
		s = s + Q
		P = R
		goto D
	}
	d = g
i:
	if d == g {
		goto E
	}
	y = g
F:
	z = y - 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ap != O {
		h = d
		k = y
		u = e
		goto d
	}
	if d != z {
		y = z
		goto F
	}
	h = d
	k = d
	u = e
	goto d
E:
	h = d
	k = d
	u = e
	goto d
v:
	C = f
	goto h
x:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aw&64 != 0 {
		n = c
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + 1
	n = c
	goto e
y:
	ay = *(*int32)(unsafe.Add(a, _consts[59]))
	n = ay
	goto e
z:
	base.MemoryCopy(m, V, h, i)
	goto A
B:
	W = 6
	goto C
o:
	Fn11796(m, E)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn7994(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, w, Y, l, Z, x, y, aa, z, n, A, ab, ac, B, C int32
	var D, E, F, G, ad, e, H, I, J, f, g, h, i, ae, af, ag int32
	var ah, o, K, L, ai, r, s, j, aj, ak, al, am, an, ao, t, N int32
	var ap, aq, c, O, ar, k, P, Q, as, b, at, R, d, S, T, au int32
	var av, U, u, v, V, aw, ax, ay, W, az, aA, aB, aC, aD, X, aE int32
	var aF int32
	_, _ = al, aE
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-4) <= 4294967292 {
		goto i
	}
	l = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z != 6 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if z != 0 {
		n = z
		goto e
	}
	B = 0
k:
	C = 1
	if q == C {
		goto l
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 3 {
		e = C
		goto f
	}
	E = 2
	if D != E {
		goto m
	}
	e = 0
f:
	if q != 3 {
		o = e
		goto c
	}
	H = l0 + 80
	I = 9
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if J == I {
		goto n
	}
	if J == 1 {
		o = e
		goto c
	}
	f = H
	g = I
	h = 3
	i = 15
b:
	Fn9525(m, g, h, 0, i, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	return
d:
	j = Fn9264(m, B+16, 8622652, 776, 0, r)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if j == 0 {
		goto o
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j)+56)))
	if ak != 7 {
		goto p
	}
	an = Fn11253(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = an
	t = *(*int32)(unsafe.Add(a, uint32(j)+48))
	N = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if N != 0 {
		goto q
	}
r:
	aE = Fn9230(m, j, 3)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	return
c:
	K = *(*int32)(unsafe.Add(a, _consts[63]))
	if K != 0 {
		r = K
		s = o
		goto d
	}
	L = Fn9266(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = L
	r = L
	s = o
	goto d
n:
	af = *(*int32)(unsafe.Add(a, _consts[64]))
	ag = Fn11503(m, H, 8435288, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	r = ag
	s = e
	goto d
i:
	w = 1
	Fn9524(m, w, 3)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		f = p
		g = w
		h = p
		i = p
		goto b
	}
a:
	return
e:
	A = 16
	ab = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ac = Fn27955(m, n+A)
	a = m.M
	if ab == ac {
		B = n
		goto k
	}
	f = l
	g = 9
	h = 1
	i = A
	goto b
j:
	x = 1
	y = Fn9542(m, l, x)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if y != 0 {
		n = y
		goto e
	}
	f = l
	g = 9
	h = x
	i = 16
	goto b
l:
	o = 0
	goto c
m:
	F = l0 - -64
	G = Fn9545(m, F, 2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if G != 2 {
		e = base.B2i32(G != 0)
		goto f
	}
	f = F
	g = 9
	h = 2
	i = E
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
p:
	al = Fn9230(m, j, 3)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
q:
	ap = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(t)+16))
	c = aq
	O = N
s:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ar != 6 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if s == 0 {
		goto h
	}
	P = 58
	Q = Fn27947(m, k+16, P)
	a = m.M
	as = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if as == P {
		goto t
	}
	b = 0
u:
	if b == 0 {
		goto h
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(R)
	d = R
v:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d+(b+1)))))
	if base.B2i32(5 <= uint32(S-9))&base.B2i32(S != 32) == 0 {
		goto w
	}
	T = d + b + 1
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	U = av + 16
	u = Fn11250(m, au, U, b-U)
	a = m.M
	if u == 0 {
		goto x
	}
	Fn11642(m, u)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	az = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Fn9593(m, u, T, az+W-b-d+15)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
y:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(at)
g:
	X = O - 1
	if X != 0 {
		c = c + (ap<<1&8 ^ 24)
		O = X
		goto s
	}
	goto r
h:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aB&64 == 0 {
		goto z
	}
A:
	Fn9591(m, l1, k)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto g
t:
	b = Q
	goto u
w:
	d = d + 1
	goto v
x:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	V = v + 16
	aw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn9578(m, l1, V, b-V, T, aw+v-b-d+15)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto y
z:
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aC + 1
	goto A
}
func Fn8051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, l, d, n, ae, o, p, af, q, r, ag, s, t, u, ah, v int32
	var ai, w, aj, x, ak, y, al, am, an, ao, ap, aq, ar, as, at, au int32
	var z, A, av, B, C, D, f, h, E, i, b, j, F, G, H, I int32
	var aw, J, K, L, N, ax, g, ay, O, az, aA, aB, P, aC, aD, aE int32
	var aF, e, Q, R, S, c, T, aG, U, V, aH, W, X, aI, Y, aJ int32
	var Z, aK, aa, aL, ab, ac, aM, ad, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV int32
	_ = au
	k = l4 >> 31
	l = 6
	d = 1020
	n = int32(uint32(l1)>>(uint(l)%32)) & d
	ae = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[65])))
	o = 14
	p = int32(uint32(l1)>>(uint(o)%32)) & d
	af = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[66])))
	q = 22
	r = int32(uint32(l1)>>(uint(q)%32)) & d
	ag = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[67])))
	s = 255
	t = 2
	u = l0 & s << (uint(t) % 32)
	ah = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[68])))
	v = int32(uint32(l0)>>(uint(l)%32)) & d
	ai = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[69])))
	w = int32(uint32(l0)>>(uint(o)%32)) & d
	aj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[70])))
	x = int32(uint32(l0)>>(uint(q)%32)) & d
	ak = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[71])))
	y = l1 & s << (uint(t) % 32)
	al = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[72])))
	am = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[73])))
	an = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[74])))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[75])))
	ap = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[76])))
	aq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[77])))
	ar = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[78])))
	as = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[79])))
	at = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[80])))
	au = base.B2i32(0 < l4)
	if 0 < l4 {
		z = 76
	} else {
		z = 204
	}
	if 0 < l4 {
		A = 12
	} else {
		A = 140
	}
	av = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	B = ae | (af | (ag | (ah | (ai | (aj | ak))))) | al
	C = am | (an | (ao | (ap | (aq | (ar | (as | at))))))
	D = l4 ^ k - k
	for {
		h = 0
		i = C
		j = B
		f = h
		E = i
		b = j
		for {
			F = 16515072
			G = 258048
			H = 4032
			I = base.I32_rotl(b, int32(23))&F | int32(uint32(b)>>11)&G | int32(uint32(b)>>13)&H | int32(uint32(b)>>15)&63
			aw = *(*int32)(unsafe.Add(a, uint32(f+(l5+A))))
			J = b<<1&62 | (b<<3&H | (b<<7&F | (b<<5&G | int32(uint32(b)>>31))))
			K = (I ^ J) & av
			L = I ^ aw ^ K
			N = 4095
			ax = int32(*(*uint8)(unsafe.Add(a, uint32(L&N)+uint32(_consts[81]))))
			g = 2
			ay = *(*int32)(unsafe.Add(a, uint32(ax<<(uint(g)%32))+uint32(_consts[82])))
			O = 12
			az = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(O)%32)))+uint32(_consts[83]))))
			aA = *(*int32)(unsafe.Add(a, uint32(az<<(uint(g)%32))+uint32(_consts[84])))
			aB = *(*int32)(unsafe.Add(a, uint32(f+(l5+z))))
			P = J ^ aB ^ K
			aC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(O)%32)))+uint32(_consts[85]))))
			aD = *(*int32)(unsafe.Add(a, uint32(aC<<(uint(g)%32))+uint32(_consts[86])))
			aE = int32(*(*uint8)(unsafe.Add(a, uint32(P&N)+uint32(_consts[87]))))
			aF = *(*int32)(unsafe.Add(a, uint32(aE<<(uint(g)%32))+uint32(_consts[88])))
			e = ay | aA | aD | aF ^ E
			Q = f + 4
			if Q != 64 {
				h = Q
				i = b
				j = e
				f = h
				E = i
				b = j
				continue
			}
			break
			break
		}
		R = D - 1
		if R != 0 {
			B = b
			C = e
			D = R
			continue
		}
		break
		break
	}
	S = 6
	c = 1020
	T = int32(uint32(b)>>(uint(S)%32)) & c
	aG = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[89])))
	U = 14
	V = int32(uint32(b)>>(uint(U)%32)) & c
	aH = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[90])))
	W = 22
	X = int32(uint32(b)>>(uint(W)%32)) & c
	aI = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[91])))
	Y = int32(uint32(e)>>(uint(S)%32)) & c
	aJ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[92])))
	Z = int32(uint32(e)>>(uint(U)%32)) & c
	aK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[93])))
	aa = int32(uint32(e)>>(uint(W)%32)) & c
	aL = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[94])))
	ab = 2
	ac = e << (uint(ab) % 32) & c
	aM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[95])))
	ad = b << (uint(ab) % 32) & c
	aN = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aG | (aH | (aI | (aJ | (aK | aL) | aM))) | aN
	aO = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[97])))
	aP = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[98])))
	aQ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[99])))
	aR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[100])))
	aS = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[101])))
	aT = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[102])))
	aU = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[103])))
	aV = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aO | (aP | (aQ | (aR | (aS | (aT | (aU | aV))))))
	return
}
func Fn8678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var F, b, c, G, H, I, J, K, L, d, k, f, l, N, g, n int32
	var O, o, p, q, P, Q, R, S, r, h, T, e, U, V, i, W int32
	var X, Y, Z, aa, s, ab, ac, ad, t, ae, af, ag, ah, ai, aj, u int32
	var ak, al, v, am, w, x, y, z, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, A, B, ax, ay, az, aA, aB, aC, aD, aE, j int32
	var C, D, E, aF, aG, aH int64
	_, _, _, _, _, _, _, _, _ = Q, U, X, ab, ae, ah, ak, az, aD
	F = m.G0
	b = F - 912
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G == 0 {
		goto d
	}
e:
	if l3 == -1 {
		goto f
	}
	d = l3
g:
	k = 255
	if uint32(k) <= uint32(d) {
		goto h
	}
	f = d
i:
	l = f << 1
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l+(b+400)))) = uint8(N)
	if d != 0 {
		goto j
	}
k:
	q = c & 4
	if q != 0 {
		goto l
	}
m:
	r = c & 1
	if r == 0 {
		goto b
	}
	h = b + 128
	T = m.G0
	e = T - 16
	m.G0 = e
	if h != 0 {
		goto n
	}
o:
	m.G0 = e + 16
	aF = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	i = Fn27786(m, b+112, 25709692)
	a = m.M
	if i != 0 {
		goto p
	}
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+336)) = uint8(aa)
b:
	s = c & 16
	if s != 0 {
		goto q
	}
r:
	t = c & 8
	if t != 0 {
		goto s
	}
t:
	if c&32 != 0 {
		goto u
	}
	u = 9355702
v:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = l6
	ak = Fn11842(m, b+392, l5, l6)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = u
	if l4 != 0 {
		goto w
	}
	v = 9355702
x:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = v
	am = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = am
	if q != 0 {
		goto y
	}
	w = 9355702
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if r != 0 {
		goto A
	}
	x = 9355702
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	if s != 0 {
		goto C
	}
	y = 9355702
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	if t != 0 {
		goto E
	}
	z = 9355702
F:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 400
	an = Fn11843(m, b+396, 0, 9308106, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Fn9438(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(b)+396))
	at = Fn9240(m, ar, as, an)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+396))
	Fn9438(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	A = 0
	B = base.B2i32(at == A)
	if c&128 == A {
		j = B
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+24))
	az = m.T0[ay].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	j = B
c:
	m.G0 = b + 912
	return j
d:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 1 {
		j = 1
		goto c
	}
	goto e
a:
	return 0
f:
	L = *(*int32)(unsafe.Add(a, uint32(l0+20)+4))
	d = L
	goto g
h:
	f = k
	goto i
j:
	g = b + l + 398
	n = f + 1
G:
	O = 8316
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(O)
	o = 1
	p = n - o
	if uint32(o) < uint32(p) {
		g = g - 2
		n = p
		goto G
	}
	goto k
l:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	Q = Fn9111(m, b+378, 9, 9295339, b+96)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+387)) = uint8(S)
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	U = Fn27713(m, 0, 1000, e+8)
	a = m.M
	C = *(*int64)(unsafe.Add(a, uint32(e)+8))
	D = 1000000000
	E = base.I64_div_u_s(C, D)
	*(*int64)(unsafe.Add(a, uint32(h))) = E
	V = base.I32_div_u_s(base.I32_wrap_i64(C-E*D), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(V)
	goto o
p:
	aG = *(*int64)(unsafe.Add(a, uint32(i)))
	W = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	aH = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*uint32)(unsafe.Add(a, uint32(b)+92)) = uint32(aH)
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = base.I64_rotl(aG, int64(32))
	X = Fn9111(m, b+336, 29, 9293206, b+80)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+365)) = uint8(Z)
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	ab = Fn9111(m, b+128, 199, 9295770, b - -64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+327)) = uint8(ad)
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	ae = Fn9111(m, b+122, 5, 9295339, b+48)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+127)) = uint8(ag)
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	ah = Fn9111(m, b+112, 6, 9295345, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+118)) = uint8(aj)
	u = b + 112
	goto v
w:
	v = l4
	goto x
y:
	w = b + 378
	goto z
A:
	x = b + 336
	goto B
C:
	y = b + 128
	goto D
E:
	z = b + 122
	goto F
}
func Fn8752(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, D, c, b, d, E, F, G, H, I, J, p, K, q, L, N int32
	var O, P, r, Q, R, S, s, T, U, V, t, h, W, i, X, Y int32
	var j, u, Z, aa, ab, ac, ad, k, v, l, w, ae, af, ag, ah, ai int32
	var aj, ak, al, e, am, an, x, ao, ap, y, aq, z, ar, as, at, au int32
	var av, aw, ax, ay, az, n, A, o, B, aA, aB, aC, aD, aE, aF, aG int32
	var C, aH, aI, aJ, aK, f int32
	var aL, aM, aN, aO int64
	_ = aF
	g = 0
	D = m.G0
	c = D - 32
	m.G0 = c
	if l0 == g {
		f = g
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		f = g
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		f = g
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if E == 0 {
		f = g
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if F == 0 {
		f = g
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if G != 3 {
		goto e
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+645)))
	I = *(*int32)(unsafe.Add(a, uint32(d)+696))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	p = m.T0[J].(func(*base.Module, int32) int32)(m, d+692)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto j
	}
	if p == 1 {
		goto f
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	L = *(*int32)(unsafe.Add(a, _consts[105]))
	N = *(*int32)(unsafe.Add(a, uint32(q)+556))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	m.T0[O].(func(*base.Module, int32, int32, int32, int32))(m, q, 2014, 9209277, L)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = 0
b:
	m.G0 = c + 32
	return f
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Q = *(*int32)(unsafe.Add(a, uint32(r)+556))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.T0[R].(func(*base.Module, int32))(m, r)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+128))
	T = *(*int32)(unsafe.Add(a, uint32(s)+556))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.T0[U].(func(*base.Module, int32))(m, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if t != 1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[107]))
	if h == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if W == 26 {
		goto c
	}
	aL = *(*int64)(unsafe.Add(a, uint32(h)+216))
	*(*int64)(unsafe.Add(a, uint32(h)+216)) = aL + 1
c:
	if t == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+780))
	if i == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if X == 26 {
		goto d
	}
	aM = *(*int64)(unsafe.Add(a, uint32(i)+216))
	*(*int64)(unsafe.Add(a, uint32(i)+216)) = aM + 1
d:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+645)))
	if Y != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	u = 8
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 24
	aa = *(*int32)(unsafe.Add(a, uint32(j)+852))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	aN = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aN
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, j, c+u)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 1 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	v = *(*int32)(unsafe.Add(a, uint32(k)+556))
	l = *(*int32)(unsafe.Add(a, uint32(j)+128))
	w = *(*int32)(unsafe.Add(a, uint32(l)+520))
	if w != 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	m.T0[ag].(func(*base.Module, int32))(m, k)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
h:
	f = 0
	goto b
a:
	return 0
j:
	if p != 4 {
		goto e
	}
	goto f
l:
	C = *(*int32)(unsafe.Add(a, uint32(d)+128))
	aH = *(*int32)(unsafe.Add(a, _consts[108]))
	aI = *(*int32)(unsafe.Add(a, uint32(C)+556))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	m.T0[aJ].(func(*base.Module, int32, int32, int32, int32))(m, C, 2008, 9209277, aH)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	f = 0
	goto b
g:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+856))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+188))
	e = m.T0[al].(func(*base.Module, int32) int32)(m, aj)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if e == 0 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = *(*int32)(unsafe.Add(a, uint32(an)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	y = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, e, x)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = y
	if y == 0 {
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, e, d, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	A = *(*int32)(unsafe.Add(a, uint32(n)+556))
	o = *(*int32)(unsafe.Add(a, uint32(d)+128))
	B = *(*int32)(unsafe.Add(a, uint32(o)+520))
	if B != 0 {
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	m.T0[aC].(func(*base.Module, int32))(m, n)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
p:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+108))
	aF = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto h
k:
	ae = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.T0[ae].(func(*base.Module, int32, int32, int32, int32))(m, k, w, l+513, l)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto h
m:
	z = *(*int32)(unsafe.Add(a, uint32(d)+128))
	ar = *(*int32)(unsafe.Add(a, _consts[108]))
	as = *(*int32)(unsafe.Add(a, uint32(z)+556))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	m.T0[at].(func(*base.Module, int32, int32, int32, int32))(m, z, 2008, 9209277, ar)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto p
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 2
	ay = *(*int32)(unsafe.Add(a, uint32(b)+40))
	az = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aO = *(*int64)(unsafe.Add(a, uint32(az)+32))
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = aO
	f = e
	goto b
o:
	aA = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.T0[aA].(func(*base.Module, int32, int32, int32, int32))(m, n, B, o+513, o)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn9048(m *base.Module, l0 int32) {
	a := m.M
	var f, c, b, K, p, L, g, d, q, N, r, O, P, Q, h, s int32
	var t, u, R, v, S, T, U, i, w, V, e, W, x, X, Y, Z int32
	var j, y, aa, z, ab, ac, ad, k, A, ae, l, af, B, ag, ah, ai int32
	var aj, n, C, ak, D, al, E, am, an, ao, F, o, G, ap, aq, ar int32
	var as, H, I, at, J, au int32
	var av int64
	f = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	K = *(*int32)(unsafe.Add(a, _consts[109]))
	if K != 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 16
	Fn11997(m, 8580213, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
c:
	m.G0 = b - -64
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	Fn11997(m, 8558088, c+-48)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if J == 0 {
		goto c
	}
	Fn9438(m, J)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto c
i:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+48))
	as = *(*int32)(unsafe.Add(a, uint32(b)+52))
	H = ar
	I = as
	goto d
h:
	p = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if L == p {
		H = f
		I = p
		goto d
	}
	g = f
j:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(g+(l0+16)))))
	if uint32((d-32)&255) <= 94 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, _consts[109]))
	if 0 <= base.I32_extend8_s(d) {
		goto e
	}
	if t == 2 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if u != 0 {
		goto l
	}
m:
	Fn11741(m, c+-16, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+48))
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	i = U
	w = T
n:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i + 1
	*(*uint8)(unsafe.Add(a, uint32(i+w))) = uint8(d)
b:
	G = g + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(G) < uint32(ap) {
		g = G
		goto j
	}
	goto i
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if q != 0 {
		goto o
	}
p:
	Fn11741(m, c+-16, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	h = Q
	s = P
q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h + 1
	*(*uint8)(unsafe.Add(a, uint32(h+s))) = uint8(d)
	goto b
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 1 < uint32(N-r) {
		h = r
		s = q
		goto q
	}
	goto p
a:
	return
e:
	if d == 10 {
		goto r
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 31 < uint32(d) {
		goto f
	}
	if t != 0 {
		goto f
	}
	if e != 0 {
		goto s
	}
t:
	Fn11741(m, c+-16, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j = Z
	y = Y
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j + 1
	*(*uint8)(unsafe.Add(a, uint32(j+y))) = uint8(d)
	goto b
l:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 1 < uint32(R-v) {
		i = v
		w = u
		goto n
	}
	goto m
r:
	av = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_rotl(av, int64(32))
	Fn11997(m, 8558088, c+-32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto b
f:
	if e != 0 {
		goto v
	}
w:
	Fn11741(m, c+-16, 2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+52))
	k = ad
	A = ac
x:
	ae = 30812
	*(*uint16)(unsafe.Add(a, uint32(k+A))) = uint16(ae)
	l = k + 2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	af = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>4))+uint32(_consts[110]))))
	B = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if B != 0 {
		goto y
	}
z:
	Fn11741(m, c+-16, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	n = aj
	C = ai
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n + 1
	*(*uint8)(unsafe.Add(a, uint32(n+C))) = uint8(af)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d&15)+uint32(_consts[110]))))
	D = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if D != 0 {
		goto B
	}
g:
	Fn11741(m, c+-16, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+52))
	F = an
	o = ao
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o + 1
	*(*uint8)(unsafe.Add(a, uint32(F+o))) = uint8(ak)
	goto b
s:
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 1 < uint32(W-x) {
		j = x
		y = e
		goto u
	}
	goto t
v:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 2 < uint32(aa-z) {
		k = z
		A = e
		goto x
	}
	goto w
y:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if 1 < uint32(ag-l) {
		n = l
		C = B
		goto A
	}
	goto z
B:
	al = *(*int32)(unsafe.Add(a, uint32(b)+56))
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 1 < uint32(al-E) {
		F = D
		o = E
		goto C
	}
	goto g
	goto g
}
func Fn9348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, b, g, o, D, E, F, G, H, p, I, J, f, q, K, r int32
	var L, N, O, P, c, Q, k, i, s, l, n, R, t, S, u, T int32
	var U, v, j, V, w, x, W, y, X, Y, z, Z, aa, ab, ac, ad int32
	var ae, af, A, ag, d int32
	var ah, ai, aj, ak, B, e, h int64
	C = m.G0
	b = C - 80
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l3 != 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if D != 6 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	F = Fn9399(m, l1, g, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		goto c
	}
	d = 0
a:
	m.G0 = b + 80
	return d
c:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+7)))
	if H&8 != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if p == 7 {
		goto g
	}
	f = -1
	if l3 != 2 {
		d = f
		goto a
	}
	if p != 10 {
		d = f
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(g)+16))
	ai = int64(*(*uint16)(unsafe.Add(a, uint32(g+24))))
	if ah^7309453737124328563|(ai^29793) != 0 {
		d = f
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if K != 6 {
		d = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if L != 4 {
		d = f
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	aj = int64(*(*uint32)(unsafe.Add(a, uint32(N)+12)))
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	B = aj * ak
	if base.I32_wrap_i64(int64(uint64(B)>>32)) != 0 {
		d = f
		goto a
	}
	if 65535 < uint32(base.I32_wrap_i64(B)) {
		d = f
		goto a
	}
d:
	O = *(*int32)(unsafe.Add(a, _consts[111]))
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	P = 60
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b
	c = Fn9488(m, l3, 16, 48)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, _consts[112])) = 1
	*(*int32)(unsafe.Add(a, _consts[111])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b + 32
	if l3 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	m.T0[Z].(func(*base.Module, int32, int32))(m, c, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
i:
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	if ab != 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, _consts[112]))
	if ae < 2 {
		A = 0
		goto k
	}
	Fn11796(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
e:
	A = -1
k:
	*(*int32)(unsafe.Add(a, _consts[112])) = 0
	Fn9438(m, c)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		*(*int32)(unsafe.Add(a, _consts[111])) = O
		d = A
		goto a
	}
b:
	return 0
g:
	I = *(*int32)(unsafe.Add(a, uint32(g)+16))
	J = *(*int32)(unsafe.Add(a, uint32(g+19)))
	if I^1852991844|(J^1701667182) == 0 {
		goto d
	}
	d = -1
	goto a
h:
	k = l4
	i = c + 56
	s = l3
l:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	R = *(*int32)(unsafe.Add(a, uint32(l)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	*(*int32)(unsafe.Add(a, uint32(i-4))) = R
	*(*int32)(unsafe.Add(a, uint32(i-8))) = n
	if t&65280 != 0 {
		goto m
	}
n:
	u = s - 1
	if u != 0 {
		k = k + 4
		i = i + 16
		s = u
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	T = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	m.T0[T].(func(*base.Module, int32, int32))(m, c, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	v = l3
	j = c + 57
o:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if V == 0 {
		goto f
	}
	w = j - 9
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	y = W - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn11795(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
f:
	z = v - 1
	if z != 0 {
		v = z
		j = j + 16
		goto o
	}
	goto i
m:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = S + 1
	goto n
j:
	Fn11796(m, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	Fn9978(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn10116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, d, e, c, A, n, ab, ac, g, f, o, p, q, ad, r, s int32
	var t, B, C, D, u, E, v, ae, af, ag, ah, F, w, ai, aj, G int32
	var b, H, ak, al, I, am, J, an, K, L, ao, N, ap, j, k, l int32
	var aq, O, ar, as, P, at, h, Q, R, S, T, x, U, V, au, W int32
	var X, y, z, Y, Z, av, i int32
	aa = m.G0
	d = aa - 48
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = A | 1
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	if n == ab {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g != 0 {
		goto j
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w&16384 == 0 {
		goto l
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch ai - 1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		b = g
	}
a:
	if b != -1 {
		goto o
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	H = 0
	Fn11869(m, H, 9032192, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	i = H
c:
	m.G0 = d + 48
	return i
o:
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if al == b {
		goto p
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if uint32(j) <= uint32(b) {
		goto q
	}
	W = e + b<<4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+56))))
	if X != 0 {
		goto r
	}
	y = W + 48
	z = b + 1
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = z
	i = y
	goto c
i:
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	b = ac
	goto a
j:
	f = 0
	o = A
s:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != l1 {
		goto t
	}
u:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch ae - 1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
		b = f
		goto a
	}
x:
	goto k
g:
	F = f + 1
	if g != F {
		f = F
		o = o + 20
		goto s
	}
	goto x
t:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if q != ad {
		goto g
	}
	r = 0
	if q == r {
		v = r
		goto h
	}
	s = l1 + 16
	t = p + 16
	B = q
y:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if C == D {
		goto z
	}
	v = C - D
h:
	if v != 0 {
		goto g
	}
	goto u
z:
	u = 1
	E = B - u
	if E != 0 {
		s = s + u
		t = t + u
		B = E
		goto y
	}
	v = r
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	b = f
	goto a
v:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if ah&8 != 0 {
		b = f
		goto a
	}
	goto d
w:
	af = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if af == 0 {
		goto d
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if ag&64 == 0 {
		goto d
	}
	b = f
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = G
	b = G
	goto a
m:
	if w&524288 != 0 {
		b = g
		goto a
	}
	goto e
n:
	if w&4194304 == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if aj == 0 {
		goto e
	}
	b = g
	goto a
b:
	return 0
p:
	I = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if I&134217728 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = I | 134217728
	J = Fn11253(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = J
	K = J
B:
	L = Fn11297(m, K, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if L == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 1
	i = L
	goto c
A:
	am = *(*int32)(unsafe.Add(a, uint32(e)+44))
	K = am
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	N = 0
	Fn11869(m, N, 8463322, d+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	i = N
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l1
	if X == 20 {
		goto D
	}
	Y = 8464371
E:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = Y
	Z = 0
	Fn11869(m, Z, 8563553, d+32)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	i = Z
	goto c
q:
	k = b + 1
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = k
	l = k - j
	aq = *(*int32)(unsafe.Add(a, _consts[113]))
	O = *(*int32)(unsafe.Add(a, _consts[114]))
	if uint32(l) < uint32((aq-O)>>4) {
		goto F
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = Fn10111(m, as, j, l)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
	h = P
G:
	Q = b << 4
	R = h + Q + 48
	if uint32(l) < 2 {
		y = R
		z = k
		goto f
	}
	S = j << 4
	T = Q - S
	x = S + h + 56
H:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	U = 16
	V = T - U
	if V != 0 {
		T = V
		x = x + U
		goto H
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = au | 67108864
	y = R
	z = k
	goto f
F:
	*(*int32)(unsafe.Add(a, _consts[114])) = O + l<<4
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = ar
	goto G
D:
	Y = 8615103
	goto E
}
func Fn10308(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, g, h, s, t, u, b, i, J, K, k, L, v, N, w, O int32
	var P, Q, R, d, S, T, U, V, l, W, x, X, y, Y, Z, aa int32
	var z, ab, A, ac, ad, ae, af, n, ag, B, ah, C, ai, aj, ak, al int32
	var e, am, an, ao, ap, aq, D, ar, as, c, f, at, E, au, av, aw int32
	var ax, o, ay, j, az, aA, aB, p, aC, aD, q, F, aE, aF, r, aG int32
	var G, aH, H, aI, aJ, aK, aL, aM int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + I
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if h == 7 {
		goto k
	}
	if h == 10 {
		goto l
	}
	b = g
	i = h
m:
	if i != 8 {
		goto n
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 1
	T = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10285(m, d, 0, l0+T, l1, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if W == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	y = X - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11795(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	z = aa - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto b
	}
	Fn11591(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	return aM + 56
c:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + aF
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aG == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	aH = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aH - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn11795(m, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
g:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aK == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aL)+8)) = 1
	goto b
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(at) < 2 {
		goto o
	}
	E = Fn11278(m, f)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if av&64 != 0 {
		o = E
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aw - 1
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	o = ax
h:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = Fn11300(m, o, l0+ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if j == 0 {
		goto p
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aB == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + aD
	F = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	if F&65280 == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aE + 1
	goto b
k:
	c = g
	goto d
l:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = s + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if u == 7 {
		c = t
		goto d
	}
	b = t
	i = u
	goto m
q:
	if uint32(i) <= 2 {
		goto r
	}
	Fn10286(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
n:
	if i != 6 {
		goto q
	}
	Fn10295(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if L == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	w = N - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11795(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
i:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Q&6 == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = 0
	goto b
a:
	return 0
r:
	if h != 10 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if ac == 0 {
		goto e
	}
	ad = Fn10094(m, A)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ag == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ah - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11795(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
j:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ak&6 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+al)+8)) = 0
	goto b
e:
	e = Fn11253(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	if an != 2 {
		c = b
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ao + 1
	Fn11863(m, 8192, 8909013, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	D = aq - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		c = b
		goto d
	}
	Fn11314(m, e)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto c
o:
	o = f
	goto h
p:
	Fn10086(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10358(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, N, O, k, s, t, P, l, i, u, v, w, x, f, c, Q int32
	var y, R, S, T, U, z, d, A, V, W, b, X, Y, Z, aa, ab int32
	var B, ac, ad, g, e, ae, af, j, C, D, ag, ah, h, ai, aj, ak int32
	var al, am, n, an, ao, o, E, ap, aq, ar, p, as, F, at, G, au int32
	var av, aw, ax, q, ay, H, az, I, aA, aB, aC, aD, aE, r, aF, J int32
	var aG, K, aH, aI, aJ, aK int32
	_ = ak
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + O
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if s == 12 {
		goto k
	}
	l = s
	i = k
l:
	u = l & 255
	if u != 7 {
		goto m
	}
	f = i
n:
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(Q) < 2 {
		goto o
	}
	y = Fn11278(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if S&64 != 0 {
		g = y
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = T - 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	g = U
c:
	e = Fn11300(m, g, 25636024)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if e == 0 {
		goto p
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if C&6 != 0 {
		goto q
	}
	switch C - 1 {
	case 0:
		goto r
	default:
		h = 0
	case 7:
		goto s
	}
d:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(ai<<2)+uint32(_consts[115])))
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, e, e, h)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if am == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + ao
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if E&65280 == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ap + 1
g:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aq&6 == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if as == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	G = at - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn11795(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aF == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	aG = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aG - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn11795(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = m.G0
	m.G0 = aK + 32
	return aJ + 56
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	l = P
	i = t
	goto l
e:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aw&6 == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ay == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	I = az - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn11795(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
f:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aC == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aD)+8)) = 1
	goto b
i:
	A = z & 255
	if A == 8 {
		goto t
	}
	if uint32(A) <= 2 {
		goto u
	}
	Fn10354(m, d, 0, l1, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto e
m:
	if u != 10 {
		z = l
		d = i
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = v + 8
	x = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if x != 7 {
		z = x
		d = w
		goto i
	}
	f = w
	goto n
o:
	g = c
	goto c
a:
	return 0
t:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn10353(m, V, 0, l1, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
u:
	b = Fn11253(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if Y != 2 {
		g = b
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 1
	Fn11863(m, 8192, 8909013, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	B = ab - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		g = b
		goto c
	}
	Fn11314(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto e
p:
	Fn10086(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto e
q:
	h = l0 + j
	goto d
s:
	D = l0 + j
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if ag != 0 {
		h = D
		goto d
	}
	Fn10097(m, j, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	h = 25636024
	goto d
r:
	h = j
	goto d
}
func Fn10360(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, K, L, h, n, u, v, w, f, d, N, x, O, P, Q, R int32
	var c, o, S, y, T, z, U, V, W, b, X, Y, Z, aa, ab, A int32
	var ac, ad, ae, g, af, i, ag, j, B, C, ah, ai, e, aj, p, D int32
	var ak, al, k, am, an, ao, ap, l, aq, q, ar, as, r, E, at, au int32
	var av, s, aw, F, ax, G, ay, az, aA, aB, t, aC, H, aD, I, aE int32
	var aF, aG, aH, aI, aJ int32
	_ = ao
	J = m.G0
	m.G0 = J - 32
	K = m.G0
	if K < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + L
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if n != 7 {
		goto k
	}
	f = h
l:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(N) < 2 {
		goto m
	}
	x = Fn11278(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if P&64 != 0 {
		g = x
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Q - 1
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	g = R
c:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = Fn10355(m, g, af, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if B&6 != 0 {
		goto n
	}
	switch B - 1 {
	case 0:
		goto o
	default:
		e = 0
	case 7:
		goto p
	}
d:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aj != 10 {
		k = i
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	D = p + 8
	ak = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if ak == 0 {
		k = D
		goto g
	}
	Fn10346(m, p, e, l1, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	l = D
q:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aq == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+4))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + as
	E = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if E&65280 == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = at + 1
h:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if au&6 == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aw == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	ax = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ax - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11795(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = m.G0
	m.G0 = aJ + 32
	return aI + 56
j:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aA&6 == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if aC == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	aD = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aD - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn11795(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
f:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aG == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aH)+8)) = 1
	goto b
i:
	if o == 8 {
		goto r
	}
	if uint32(o) <= 2 {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10354(m, c, ad, l1, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto e
k:
	if n != 10 {
		c = h
		o = n
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	v = u + 8
	w = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if w != 7 {
		c = v
		o = w
		goto i
	}
	f = v
	goto l
m:
	g = d
	goto c
a:
	return 0
r:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if T == 1 {
		goto t
	}
	z = 0
u:
	Fn10353(m, S, y+z, l1, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
t:
	z = 16
	goto u
s:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if V == 0 {
		goto v
	}
w:
	b = Fn11253(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if Y != 2 {
		g = b
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 1
	Fn11863(m, 8192, 8909013, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	A = ab - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		g = b
		goto c
	}
	Fn11314(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto e
v:
	Fn10091(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto w
n:
	e = l0 + j
	goto d
p:
	C = l0 + j
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if ah != 0 {
		e = C
		goto d
	}
	Fn10097(m, j, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	e = 25636024
	goto d
o:
	e = j
	goto d
g:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[115])))
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, k, k, e)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	l = k
	goto q
}
func Fn10368(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, K, c, L, k, N, O, f, w, x, P, Q, g, i, y, z int32
	var R, S, b, A, B, T, C, l, U, V, n, W, X, Y, Z, o int32
	var d, aa, ab, j, ac, ad, ae, af, p, D, ag, ah, e, q, ai, aj int32
	var ak, al, am, an, h, ao, r, ap, aq, s, E, ar, as, at, au, F int32
	var av, aw, ax, t, ay, G, az, H, aA, aB, aC, u, aD, I, aE, J int32
	var aF, aG, aH int32
	_ = am
	v = 0
	K = m.G0
	c = K - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if N == 12 {
		goto k
	}
	f = k
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + w
	P = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if P == 0 {
		goto m
	}
	g = x
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if y&6 != 0 {
		goto o
	}
	switch y - 1 {
	case 0:
		goto p
	default:
		b = v
	case 7:
		goto q
	}
d:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if A != 8 {
		goto r
	}
	C = f
s:
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if U == 6 {
		goto t
	}
	n = Fn11641(m, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if n != 0 {
		o = n
		d = n
		goto f
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if X&6 == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Y)+8)) = 0
b:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aw&6 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if ay == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	H = az - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn11795(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
e:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + aC
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aD == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	aE = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aE - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn11795(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
g:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return aH + 56
k:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	f = O
	goto l
m:
	Fn10097(m, w, l0)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		g = 25636024
		goto n
	}
a:
	return 0
o:
	b = l0 + i
	goto d
q:
	z = l0 + i
	R = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if R != 0 {
		b = z
		goto d
	}
	Fn10097(m, i, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	b = 25636024
	goto d
p:
	b = i
	goto d
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	j = m.T0[ab].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, o, 2, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if j != 0 {
		goto u
	}
	Fn10366(m, l, o, c, b, l1, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
c:
	if d == 0 {
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if at&64 != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	F = au - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto b
	}
	Fn9438(m, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
h:
	Fn10314(m, f, g, l1, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
r:
	if A != 10 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if T != 8 {
		goto h
	}
	C = B + 8
	goto s
t:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	o = V
	d = 0
	goto f
u:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch ad - 10 {
	case 0:
		goto v
	default:
		e = j
	case 5:
		goto w
	}
x:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if ai&33554431 == 0 {
		goto i
	}
	Fn10365(m, q, e, b, l1, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = e
j:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ao == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + aq
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if E&65280 == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ar + 1
	goto c
v:
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	D = p + 8
	ag = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if ag == 0 {
		e = D
		goto x
	}
	Fn10346(m, p, b, l1, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	h = D
	goto j
w:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+af)+8)) = 1
	goto c
i:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	al = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[115])))
	am = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, e, e, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	h = e
	goto j
}
func Fn10397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, G, b, i, H, I, s, J, f, l, K, L, n, N, O, P int32
	var g, Q, R, j, S, T, U, V, W, t, o, X, Y, u, Z, v int32
	var w, x, aa, ab, c, ac, ad, ae, af, ag, ah, ai, aj, h, ak, al int32
	var y, am, p, z, an, ao, d, ap, q, aq, ar, r, A, as, e, at int32
	var B, au, C, av, D, aw, E, F, ax int32
	var ay, az int64
	k = 0
	G = m.G0
	b = G - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if H == 6 {
		goto j
	}
	s = Fn11646(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = s
	l = s
k:
	K = *(*int32)(unsafe.Add(a, uint32(i)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)+36))
	n = m.T0[L].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, l, 1, b+32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if n == 0 {
		goto l
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if W != 15 {
		t = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if f == 0 {
		goto e
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if X&64 != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	u = Y - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto e
	}
	Fn9438(m, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if v != 12 {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if ac&1 == 0 {
		goto g
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ad == 10 {
		goto g
	}
	ae = Fn10377(m, c, l2, b+12, l4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	d = ae
c:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if ap == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	r = l4 + ar
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if A&65280 == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = as + 1
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	B = at - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if C == 26 {
		goto o
	}
	E = e
	F = C
p:
	if F&-1008 != 0 {
		goto d
	}
	Fn11207(m, E)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
d:
	m.G0 = b + 48
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	goto b
j:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = k
	l = I
	goto k
a:
	return
l:
	O = *(*int32)(unsafe.Add(a, uint32(i)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+20))
	g = m.T0[P].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, l, 1, b+32, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if g == b+16 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	if V == 0 {
		t = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15
	goto b
q:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if R != 10 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if S != 1 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(j)+8))
	T = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(g))) = ay
	Fn9481(m, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
m:
	w = 25636024
	if v == 15 {
		d = w
		goto c
	}
	x = 0
	Fn11869(m, x, 8492070, x)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn11796(m, b+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = w
	goto c
g:
	if o == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if ag&33554431 == 0 {
		goto i
	}
	ah = Fn10408(m, o, c, l2, b+12, l4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = ah
	goto c
i:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aj != 10 {
		goto r
	}
	if c == l2 {
		d = c
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	p = y
	z = am + 1
s:
	*(*int32)(unsafe.Add(a, uint32(p))) = z
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if an != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	d = c
	goto c
r:
	h = Fn9460(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 778
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = al
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = az
	p = h
	z = 2
	goto s
t:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	goto u
n:
	Fn11795(m, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto d
o:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if av&2 == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = D
	F = aw
	goto p
}
func Fn10457(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, J, i, K, d, c, p, L, q, N, O, r, P, Q, s, R int32
	var S, T, t, f, U, u, l, V, v, W, w, X, Y, x, Z, e int32
	var aa, j, ab, ac, ad, ae, b, y, af, ag, ah, z, ai, A, aj, ak int32
	var B, al, C, g, am, D, n, an, E, ao, ap, aq, F, ar, as, G int32
	var at, au, o, av, H, aw, I, ax, ay, az, h int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if K == 6 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aa == 6 {
		goto g
	}
	ad = Fn11646(m, i)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	b = ad
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if y == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = al + y
	g = Fn9485(m, C&-8+24)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	D = g + 16
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if n != 0 {
		goto i
	}
j:
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = an + 1
	if E != 0 {
		goto k
	}
l:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = l0 + aq
	*(*int32)(unsafe.Add(a, uint32(F))) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ap&ao&512 | 22
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ar&64 != 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	G = as - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto c
	}
m:
	Fn9438(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
c:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if av == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	aw = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aw - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11795(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
e:
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = az
b:
	return h + 28
f:
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p == 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = T + p
	f = Fn9485(m, t&-8+24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	u = f + 16
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l != 0 {
		goto o
	}
p:
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = V + 1
	if v != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R&S&512 | 22
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + W
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 262
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if X&64 != 0 {
		h = l1
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	x = Y - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		h = l1
		goto b
	}
s:
	Fn9438(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = l1
	goto b
n:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + L
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if N&64 != 0 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
	r = 262
u:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if P&64 != 0 {
		h = l1
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	s = Q - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s == 0 {
		goto s
	}
	h = l1
	goto b
t:
	r = 6
	goto u
a:
	return 0
o:
	base.MemoryCopy(m, u, d+16, l)
	goto p
q:
	base.MemoryCopy(m, u+l, c+16, v)
	goto r
g:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ab&64 != 0 {
		b = j
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ac + 1
	b = j
	goto d
h:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if af != 0 {
		goto v
	}
w:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + ah
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ai&64 != 0 {
		goto x
	}
	A = 262
y:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = A
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aj&64 != 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	B = ak - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B == 0 {
		goto m
	}
	goto c
v:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ag + 1
	goto w
x:
	A = 6
	goto y
i:
	base.MemoryCopy(m, D, e+16, n)
	goto j
k:
	base.MemoryCopy(m, D+n, b+16, E)
	goto l
}
func Fn10794(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, af, i, ag, e, A, j, B, ah, ai, aj, C, ak, D, al, E int32
	var F, k, am, an, G, o, p, ao, ap, aq, h, q, H, ar, I, r int32
	var J, l, n, as, K, at, au, L, s, N, t, u, f, O, av, v int32
	var P, aw, ax, b, Q, ay, az, R, S, w, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, d, aK, aL, T, U, aM, aN, aO, aP, aQ, c, aR int32
	var x, aS, V, aT, W, aU, aV, aW, aX, X, aY, Y, aZ, a0, Z, aa int32
	var a1, a2, a3, ab, ac, a4, ad, a5, a6, y int32
	var z, a7, ae float64
	_, _ = aZ, a2
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ag == 7 {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aL == 1 {
		goto p
	}
	T = 0
q:
	U = g + T
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aM&1 == 0 {
		goto r
	}
	aP = Fn10791(m, i, U, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto c
	}
	c = aP
a:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aS == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	aT = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aT - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	Fn11795(m, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
g:
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	if aW != 0 {
		goto s
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if X != 18 {
		goto t
	}
	if c != 0 {
		goto u
	}
	aZ = 25491588
	a0 = *(*int32)(unsafe.Add(a, _consts[116]))
	Z = a0 - 1
	*(*int32)(unsafe.Add(a, _consts[116])) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if Z == 0 {
		goto v
	}
w:
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if a1 == 1 {
		ad = aa
		goto h
	}
	y = aa
i:
	return y
o:
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A != 6 {
		goto x
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	H = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(q+(H|ar)<<2)))
	if I == -1 {
		goto y
	}
	r = I + q
	J = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if J == h {
		t = r
		goto j
	}
	l = r
	n = J
z:
	as = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if as != H {
		goto e
	}
	if n == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)+12))
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if K != at {
		goto e
	}
	au = Fn27942(m, n+16, h+16, K)
	a = m.M
	if au == 0 {
		t = l
		goto j
	}
e:
	L = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if L == -1 {
		goto A
	}
	s = L + q
	N = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if N != h {
		l = s
		n = N
		goto z
	}
	t = s
j:
	u = t
k:
	f = u
l:
	O = 1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if av&O == 0 {
		goto B
	}
	if f == 0 {
		c = O
		goto a
	}
	b = f
C:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Q != 10 {
		goto D
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	b = aK + 8
	goto C
x:
	if A == 4 {
		goto E
	}
	ao = Fn10789(m, e, g, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	if aq == 0 {
		f = ao
		goto l
	}
	c = 0
	goto a
E:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	B = 0
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ah&4 != 0 {
		goto F
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+16))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D+(al|j)<<2)))
	if E == -1 {
		o = B
		goto f
	}
	F = E
G:
	k = F + D
	am = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if am != j {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if an != 0 {
		goto m
	}
	p = k
n:
	f = p
	goto l
f:
	p = o
	goto n
F:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(j) < uint32(ai) {
		goto H
	}
I:
	p = 0
	goto n
H:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	C = aj + j<<4
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if ak != 0 {
		o = C
		goto f
	}
	goto I
J:
	o = B
	goto f
m:
	G = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if G != -1 {
		F = G
		goto G
	}
	goto J
c:
	return 0
y:
	u = 0
	goto k
A:
	u = 0
	goto k
B:
	v = 0
	if f == v {
		c = v
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if uint32(P) < 2 {
		c = v
		goto a
	}
	if P != 10 {
		c = 1
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+16)))
	c = base.B2i32(ax != 1)
	goto a
D:
	switch Q - 3 {
	case 0:
		goto d
	case 1:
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
	default:
	}
Q:
	d = 0
b:
	c = d ^ 1
	goto a
P:
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	d = base.B2i32(aJ != 0)
	goto b
O:
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if aF == 3283 {
		goto R
	}
	aG = Fn11660(m, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	d = aG
	goto b
N:
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+24))
	d = base.B2i32(aC != 0)
	goto b
d:
	d = 1
	goto b
M:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if 1 < uint32(S) {
		goto d
	}
	w = 0
	if S == w {
		d = w
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	if aA == 48 {
		d = w
		goto b
	}
	goto d
L:
	z = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(z, z) != 0 {
		goto S
	}
	ae = z
T:
	if base.F64_ne(ae, float64(0)) != 0 {
		goto d
	}
	goto Q
K:
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	d = base.B2i32(ay != 0)
	goto b
S:
	Fn11636(m, 18)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)))
	ae = a7
	goto T
R:
	d = 1
	goto b
p:
	T = 16
	goto q
r:
	aN = Fn10790(m, i, U, l0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	c = aN
	goto a
s:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	return aX
h:
	a5 = Fn10119(m, l0, ad)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto c
	}
	y = a5
	goto i
U:
	if c == 0 {
		goto V
	}
	a2 = 25491588
	a3 = *(*int32)(unsafe.Add(a, _consts[116]))
	ab = a3 - 1
	*(*int32)(unsafe.Add(a, _consts[116])) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ab == 0 {
		goto W
	}
X:
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if a4 != 1 {
		y = ac
		goto i
	}
	ad = ac
	goto h
t:
	if X == 34 {
		goto U
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto Y
	}
	Y = 2
Z:
	*(*int32)(unsafe.Add(a, uint32(l0+aY)+8)) = Y
	return l1 + 28
Y:
	Y = 3
	goto Z
u:
	return l1 + 56
v:
	*(*int32)(unsafe.Add(a, _consts[116])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto w
V:
	return l1 + 56
W:
	*(*int32)(unsafe.Add(a, _consts[116])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto X
}
func Fn10935(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, G, H, I, J, K, L, e, p, N, O, P, c, q, Q, R int32
	var h, S, r, T, s, U, V, d, W, X, t, Y, i, Z, u, aa int32
	var v, ab, ac, f, j, ad, w, ae, af, k, ag, x, ah, y, ai, aj int32
	var z, A, B, ak, al, l, C, am, g, n, an, o, ao, ap, D, E int32
	var aq, ar, as, F int32
	var at, au int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if G&2 != 0 {
		goto e
	}
	Fn11796(m, b+56)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn11796(m, b+72)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + L
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+5)))
	if O&16 != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if p&255 == 10 {
		goto g
	}
	au = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + z
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if B == 0 {
		goto h
	}
	l = A
	C = B
i:
	if C&255 == 10 {
		goto j
	}
	g = l
k:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	if o&65280 != 0 {
		goto l
	}
	D = o
m:
	if D&255 != 4 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E <= aq {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
c:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ar != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return 1
e:
	H = Fn10924(m, l0, l1)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		return H
	}
a:
	return 0
f:
	if p&255 == 12 {
		goto p
	}
	c = e
q:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if Q == 1 {
		goto r
	}
	if q&255 != 10 {
		goto s
	}
t:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = U + 1
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	t = V
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
d:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if Z == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	v = aa - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11795(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
p:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	c = P
	goto q
s:
	d = Fn9460(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	at = *(*int64)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	t = d
	goto u
r:
	if q&255 == 10 {
		goto t
	}
	Fn11863(m, 8, 8870686, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	if r&65280 == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = T + 1
	goto d
g:
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	w = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	if w&65280 != 0 {
		goto v
	}
w:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ag == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ah - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11795(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
v:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ae + 1
	goto w
h:
	Fn10097(m, z, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	l = 25636024
	C = al
	goto i
j:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	g = am + 8
	goto k
l:
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ao + 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	D = ap
	goto m
n:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = l0 + as
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 1
	goto o
}
func Fn11046(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, d, ad, ae, k, C, af, ag, ah, ai, D, E, aj, b, F, ak int32
	var al, s, t, am, G, u, H, l, n, an, I, ao, ap, J, v, K int32
	var w, o, aq, ar, as, at, au, x, av, aw, ax, ay, az, aA, L, c int32
	var p, aB, N, aC, aD, aE, O, P, Q, y, aF, z, aG, aH, e, R int32
	var aI, q, S, aJ, aK, T, aL, U, A, V, aM, aN, W, g, aO, h int32
	var aP, X, Y, aQ, aR, Z, aa, ab, B, aS, f, i, aT, j, aU, r int32
	_ = ak
	ac = m.G0
	d = ac - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if k == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = k + 88
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(aj)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if F == 0 {
		goto i
	}
	s = F
j:
	t = *(*int32)(unsafe.Add(a, uint32(E)+16))
	am = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = *(*int32)(unsafe.Add(a, uint32(t+(am|s)<<2)))
	if G == -1 {
		goto k
	}
	u = G + t
	H = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if H == b {
		w = u
		goto e
	}
	l = u
	n = H
l:
	an = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if an != s {
		goto b
	}
	if n == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if I != ao {
		goto b
	}
	ap = Fn27942(m, n+16, b+16, I)
	a = m.M
	if ap == 0 {
		w = l
		goto e
	}
b:
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if J == -1 {
		goto m
	}
	v = J + t
	K = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if K != b {
		l = v
		n = K
		goto l
	}
	w = v
e:
	o = w
f:
	if o == 0 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if av&4 != 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(x)+36))
	if L == 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(L+D<<2)))
	if c == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+44))
	N = p + aB + 3
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aD != 1 {
		goto p
	}
	Q = N
q:
	y = Q << 4
	aF = *(*int32)(unsafe.Add(a, _consts[113]))
	z = *(*int32)(unsafe.Add(a, _consts[114]))
	if uint32(aF-z) < uint32(y) {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = z + y
	e = z
	R = 776
s:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aI != 2 {
		j = e
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	S = q & 1
	if S != 0 {
		goto t
	}
	T = q
u:
	if T != 0 {
		goto v
	}
	Fn10109(m, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+36))
	A = U
	V = U & 1
w:
	if V != 0 {
		goto x
	}
	W = A
y:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = W
	j = e
c:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = aU
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	r = l1 + 28
d:
	m.G0 = d + 32
	return r
h:
	C = 0
	Fn11869(m, C, 8462797, C)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ag&6 != 0 {
		goto z
	}
A:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = ai
	goto d
a:
	return 0
z:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ah)+8)) = 0
	goto A
i:
	ak = Fn11765(m, b)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = al
	goto j
k:
	o = 0
	goto f
m:
	o = 0
	goto f
n:
	aq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	Fn11869(m, 0, 9031669, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if as&6 != 0 {
		goto B
	}
C:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = au
	goto d
B:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+at)+8)) = 0
	goto C
o:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aw
	Fn11869(m, 0, 9031628, d+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ay&6 != 0 {
		goto D
	}
E:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = aA
	goto d
D:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+az)+8)) = 0
	goto E
g:
	g = Fn11570(m, x, D, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+44))
	X = h + aP + 3
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aQ != 1 {
		goto F
	}
	ab = X
G:
	B = ab << 4
	aS = *(*int32)(unsafe.Add(a, _consts[113]))
	f = *(*int32)(unsafe.Add(a, _consts[114]))
	if uint32(aS-f) < uint32(B) {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = f + B
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Y
	j = f
	goto c
p:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+60))
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(O) < uint32(p) {
		goto I
	}
	P = p
J:
	Q = aE + N - P
	goto q
I:
	P = O
	goto J
r:
	aG = Fn10053(m, y)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	e = aG
	R = 262920
	goto s
t:
	aJ = *(*int32)(unsafe.Add(a, _consts[119]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+q)))
	T = aK
	goto u
v:
	A = q
	V = S
	goto w
x:
	aM = *(*int32)(unsafe.Add(a, _consts[119]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+A)))
	W = aN
	goto y
F:
	aR = *(*int32)(unsafe.Add(a, uint32(g)+60))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(Z) < uint32(h) {
		goto K
	}
	aa = h
L:
	ab = aR + X - aa
	goto G
K:
	aa = Z
	goto L
H:
	i = Fn10053(m, B)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 262920
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	j = i
	goto c
}
func Fn11169(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, j, d, k, l, L, N, n, o, O, z, P, Q, A, R, B int32
	var S, T, U, V, C, W, c, u, X, D, Y, Z, E, aa, F, ab int32
	var ac, ad, ae, f, g, af, ag, ah, b, p, q, ai, e, aj, ak, v int32
	var al, am, an, ao, G, ap, h, i, aq, ar, r, w, as, H, at, au int32
	var I, av, aw, ax, s, ay, az, t, x, aA, J, aB, aC, y int32
	_, _ = P, Y
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = l0 + K
	d = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if L&4 != 0 {
		goto f
	}
	if uint32(d) < uint32(l) {
		goto g
	}
h:
	Y = 25491588
	Z = *(*int32)(unsafe.Add(a, _consts[116]))
	E = Z - 1
	*(*int32)(unsafe.Add(a, _consts[116])) = E
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if E == 0 {
		goto i
	}
j:
	F = l1 + aa
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if ab != 1 {
		y = F
		goto d
	}
	ac = Fn10119(m, l0, F)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return ac
d:
	return y
c:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = q
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + ai
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aj == 0 {
		s = e
		goto e
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ak == 10 {
		goto k
	}
	h = e
l:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aq == 10 {
		goto m
	}
	r = b
n:
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	as = *(*int32)(unsafe.Add(a, uint32(r)+4))
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	if H&65280 != 0 {
		goto o
	}
p:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	I = au - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I == 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aw&-1008 != 0 {
		goto b
	}
	Fn11207(m, i)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
b:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = aC + 28
	goto d
f:
	if uint32(d) < uint32(l) {
		goto r
	}
s:
	P = 25491588
	Q = *(*int32)(unsafe.Add(a, _consts[116]))
	A = Q - 1
	*(*int32)(unsafe.Add(a, _consts[116])) = A
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if A == 0 {
		goto t
	}
u:
	B = l1 + R
	S = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if S != 1 {
		y = B
		goto d
	}
	T = Fn10119(m, l0, B)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return T
v:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o + 1
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = l0 + V
	*(*int32)(unsafe.Add(a, uint32(C))) = o
	b = n
	p = C
	q = 4
	goto c
r:
	N = *(*int32)(unsafe.Add(a, uint32(k)+16))
	n = N + d<<4
	o = d
w:
	O = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if O != 0 {
		goto v
	}
	z = o + 1
	if l != z {
		n = n + 16
		o = z
		goto w
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, _consts[116])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto u
a:
	return 0
x:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = u + 1
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + ae
	g = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if g == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ag&64 != 0 {
		b = c
		p = f
		q = 6
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + 1
	b = c
	p = f
	q = 262
	goto c
g:
	W = *(*int32)(unsafe.Add(a, uint32(k)+16))
	c = W + d*24
	u = d
z:
	X = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if X != 0 {
		goto x
	}
	D = u + 1
	if l != D {
		c = c + 24
		u = D
		goto z
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, _consts[116])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto j
y:
	af = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	b = c
	p = f
	q = 4
	goto c
e:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ay == 10 {
		goto A
	}
	t = b
B:
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	aA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	J = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(s))) = x
	if J&65280 == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aB + 1
	goto b
k:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	al = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if al != 0 {
		goto C
	}
	G = v + 8
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if ap == 0 {
		s = G
		goto e
	}
	h = G
	goto l
C:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	Fn10100(m, e, b, 8, int32(uint32(an)>>31))
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
m:
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	r = ar + 8
	goto n
o:
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = at + 1
	goto p
q:
	Fn11795(m, i)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
A:
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	t = az + 8
	goto B
}
func Fn11364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, d, q, g, i, r, s, G, H, t, u, v, I, J, w, K int32
	var x, L, N, O, P, j, k, l, n, f, Q, R, y, z, S, T int32
	var U, V, A, W, B, X, b, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, o, h, al, am, an, ao, c, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, C, D, aA, p int32
	var aB, aC, aD, aE, E, aF, F, aG int64
	_, _ = ah, av
	e = m.G0
	d = e + -64
	m.G0 = d
	q = 24
	g = l1 + q
	i = l0 + q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if (r^s)&262143 != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if G != H {
		goto f
	}
	f = 2
g:
	if l3&base.B2i32(f == 0) != 0 {
		goto c
	}
	if l4&base.B2i32(f == -1) != 0 {
		goto c
	}
	if f != 2 {
		p = f
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if Q&64 == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	y = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if y == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if z != 0 {
		goto h
	}
i:
	T = *(*int32)(unsafe.Add(a, uint32(y)+28))
	E = *(*int64)(unsafe.Add(a, uint32(T)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = E
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = E
	aF = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aF
	A = Fn11352(m, U, e+-48, V, e+-56)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	B = 0
	if l3&base.B2i32(A == B)|l4&base.B2i32(A == -1) == B {
		goto b
	}
	X = m.G0
	b = X - 48
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	F = *(*int64)(unsafe.Add(a, uint32(aa)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	ac = Fn9847(m, b+24, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = Fn9852(m, ag, b+44, b+40, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if o&2 != 0 {
		goto j
	}
	if o&1 != 0 {
		goto k
	}
	if o&268435456 != 0 {
		goto l
	}
	h = 8513853
e:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	Fn11865(m, 64, 9244160, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = d - -64
	return p
b:
	p = 2
	goto d
c:
	ao = m.G0
	c = ao - 48
	m.G0 = c
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aG = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aG
	aq = Fn9847(m, c+32, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = Fn9852(m, au, c+44, c+40, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = az
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aq
	if l2 == 1 {
		goto m
	}
	C = 9292532
n:
	if l2 != 0 {
		goto o
	}
	D = 9355702
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	Fn11865(m, 64, 9244111, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if l3 == 0 {
		p = 0
		goto d
	}
	goto c
f:
	t = 33554431
	u = 0
	if base.B2i32(r&t == u) == base.B2i32(s&t != u) {
		goto q
	}
	v = 2
	if l2 != v {
		goto r
	}
	x = v
s:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aD = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aE
	O = Fn11352(m, N, e+-32, L, e+-40)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = x
	k = O
t:
	l = 2
	if base.B2i32(j == l)&base.B2i32(k == l) != 0 {
		f = l
		goto g
	}
	n = 0
	f = n - base.B2i32(j != n)&base.B2i32(k != n)
	goto g
r:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aB = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aC
	w = Fn11352(m, J, e+-16, I, e+-24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l2 == 1 {
		j = w
		k = 2
		goto t
	}
	x = w
	goto s
a:
	return 0
h:
	S = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if S != 0 {
		goto b
	}
	goto i
j:
	h = 8476942
	goto e
k:
	h = 8874930
	goto e
l:
	h = 8690490
	goto e
m:
	C = 9292546
	goto n
o:
	D = C
	goto p
}
func Fn11368(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, b, O, P, Q, r, R, i, s, S, c, t, T, U, V, W int32
	var X, j, u, n, v, w, o, f, Y, d, Z, e, aa, g, ab, x int32
	var ac, ad, y, z, A, B, ae, C, k, af, ag, ah, ai, D, E, F int32
	var aj, ak, al, G, am, H, h, I, an, ao, p, J, ap, aq, ar, K int32
	var as, L, at, au, q, l, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	_ = ac
	N = m.G0
	b = N - 32
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if O != 0 {
		goto f
	}
g:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	if r != 0 {
		goto h
	}
i:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if A != 0 {
		goto j
	}
k:
	F = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Fn11269(m, l0+88, aj+ak, F)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	if G != 0 {
		goto l
	}
m:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if as&1 != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+252))
	if L == 0 {
		goto b
	}
	at = m.T0[L].(func(*base.Module, int32, int32) int32)(m, l1, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q&2 != 0 {
		goto n
	}
	if q&1 != 0 {
		goto o
	}
	if q&268435456 != 0 {
		goto p
	}
	l = 8514335
c:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	Fn11865(m, 16, 9036103, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn11362(m, l0, l1)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		goto g
	}
a:
	return
h:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	i = R
	s = r * 24
q:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if S == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(i+20)))
	T = Fn11360(m, l0, c, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if V != 11 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = W&-16781313 | 16777216
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if X&128 == 0 {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, _consts[120]))
	u = *(*int32)(unsafe.Add(a, uint32(j)+4))
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	if 40 <= uint32(u-n) {
		goto t
	}
	v = 56
	w = u - j
	if uint32(w) <= uint32(v) {
		goto u
	}
	o = w
v:
	f = Fn9485(m, o)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, _consts[120])) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + o
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 56
	d = f + 16
w:
	ay = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aC
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Z | 8
	e = d
e:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aa != 1 {
		goto x
	}
	g = Fn9436(m, 40)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(g))) = aH
	x = g
y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	ac = Fn11285(m, l0+132, t, b+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
	y = 24
	z = s - y
	if z != 0 {
		i = i + y
		s = z
		goto q
	}
	goto i
r:
	e = c
	goto e
s:
	e = c
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(j))) = n + 40
	d = n
	goto w
u:
	o = v
	goto v
x:
	x = e
	goto y
j:
	if Q&1 != 0 {
		goto z
	}
	B = 109
A:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	C = A * 24
	k = ae
B:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if af != 0 {
		goto C
	}
D:
	D = 24
	E = C - D
	if E != 0 {
		C = E
		k = k + D
		goto B
	}
	goto k
z:
	B = 77
	goto A
C:
	ag = *(*int32)(unsafe.Add(a, uint32(k+20)))
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11361(m, ag, ah, l0, 1, B)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto D
l:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	H = G
	h = am
	I = F
E:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+96)))
	if an&4 != 0 {
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)+20))
	p = ao
	J = h + 24
G:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ap != 0 {
		goto H
	}
I:
	K = H - 1
	if K != 0 {
		H = K
		h = J
		I = p
		goto E
	}
	goto m
F:
	p = I
	J = h + 16
	goto G
H:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11359(m, aq, p, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto I
b:
	m.G0 = b + 32
	return
n:
	l = 8477524
	goto c
o:
	l = 8875169
	goto c
p:
	l = 8692568
	goto c
}
func Fn11601(m *base.Module, l0 int32) int32 {
	a := m.M
	var U, V, W, X, g, x, Y, Z, aa, y, ab, ac, ad, j, z, ae int32
	var af, ag, A, ah, B, ai, C, D, k, aj, ak, E, p, l, al, d int32
	var q, h, am, n, F, r, s, G, an, H, ao, I, J, e, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, t, aA, u, i, aB, aC, b int32
	var aD, K, aE, aF, L, aG, aH, o, v, N, w, O, P, Q, R, c int32
	var f, S, aI, T, aJ int32
	var aK, aL, aM, aN, aO, aP int64
	_, _, _ = ad, av, ay
	U = m.G0
	m.G0 = U - 32
	V = m.G0
	if V < 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 1073741824 <= uint32(W) {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b = Fn9485(m, (aB-int32(uint32(aC^-1)>>30)&1)<<4+48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 34359738369
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	aE = *(*int32)(unsafe.Add(a, uint32(i)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE
	Fn11590(m, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+19)))
	if aG&64 != 0 {
		goto i
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(L)+24))
	if o == 0 {
		goto c
	}
	v = b + 32
	N = o & 7
	if N != 0 {
		goto k
	}
	R = v
l:
	if uint32((o-1)&268435455) < 7 {
		goto c
	}
	c = R
m:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c+120))) = f
	*(*int32)(unsafe.Add(a, uint32(c+104))) = f
	*(*int32)(unsafe.Add(a, uint32(c+88))) = f
	*(*int32)(unsafe.Add(a, uint32(c+72))) = f
	*(*int32)(unsafe.Add(a, uint32(c+56))) = f
	*(*int32)(unsafe.Add(a, uint32(c+40))) = f
	*(*int32)(unsafe.Add(a, uint32(c+24))) = f
	*(*int32)(unsafe.Add(a, uint32(c+8))) = f
	S = c + 128
	if S != v+o<<4 {
		c = S
		goto m
	}
c:
	Fn11599(m, b, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	T = b
n:
	aJ = m.G0
	m.G0 = aJ + 32
	return T
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	X = m.G0
	g = X - 16
	m.G0 = g
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x < 0 {
		goto o
	}
	y = x
p:
	if y&1073741824 == 0 {
		goto q
	}
	ad = 25636660
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = 0
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if ae&4 != 0 {
		goto r
	}
	B = *(*int32)(unsafe.Add(a, _consts[122]))
	ai = *(*int32)(unsafe.Add(a, _consts[123]))
	C = *(*int32)(unsafe.Add(a, uint32(B+(ai|j)<<2)))
	if C == -1 {
		p = z
		goto b
	}
	D = C
s:
	k = D + B
	aj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aj != j {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if ak != 0 {
		goto d
	}
	l = k
e:
	if l != 0 {
		goto t
	}
	d = 0
u:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = Fn11597(m, q)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if 0 < n {
		goto v
	}
w:
	e = Fn9462(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aP
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = Fn11601(m, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = at
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	av = Fn11299(m, 25636660, au, g)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	u = h
f:
	m.G0 = g + 16
	T = u
	goto n
x:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = Fn9569(m, g, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aA | 256
	u = t
	goto f
o:
	Y = Fn11492(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = aa
	goto p
a:
	return 0
q:
	ab = Fn11601(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	u = ab
	goto f
b:
	l = p
	goto e
r:
	af = *(*int32)(unsafe.Add(a, _consts[124]))
	if uint32(j) < uint32(af) {
		goto y
	}
z:
	l = 0
	goto e
y:
	ag = *(*int32)(unsafe.Add(a, _consts[122]))
	A = ag + j<<4
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if ah != 0 {
		p = A
		goto b
	}
	goto z
A:
	p = z
	goto b
d:
	E = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if E != -1 {
		D = E
		goto s
	}
	goto A
t:
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	d = al
	goto u
v:
	F = 4
	r = n<<2 - F
	s = n<<(uint(F)%32) + h + 28
	G = n + 1
B:
	*(*int64)(unsafe.Add(a, uint32(s-4))) = 0
	an = *(*int32)(unsafe.Add(a, uint32(q)+184))
	H = *(*int32)(unsafe.Add(a, uint32(an+r)))
	if H != 0 {
		goto C
	}
D:
	I = 1
	J = G - I
	if uint32(I) < uint32(J) {
		r = r - 4
		s = s - 16
		G = J
		goto B
	}
	goto w
C:
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(h+32+(ao-32)&-16)+12)) = 5
	goto D
i:
	aH = *(*int32)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(b+aH<<4+40))) = 0
	goto j
k:
	w = v
	O = N
E:
	*(*int32)(unsafe.Add(a, uint32(w+8))) = 0
	P = w + 16
	Q = O - 1
	if Q != 0 {
		w = P
		O = Q
		goto E
	}
	R = P
	goto l
}
func Fn11941(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, B, d, b, P, Q, C, R, l, S, c, T, g, n, D, U int32
	var V, u, f, E, W, X, o, v, Y, j, e, Z, F, w, aa, ab int32
	var ac, ad, h, k, x, ae, af, ag, i, ah, ai, aj, ak, al, am, an int32
	var ao, G, H, ap, aq, p, q, y, r, ar, I, J, as, s, z, K int32
	var A, t, L, at, N, au int32
	var av, aw int64
	O = m.G0
	B = 144
	d = O - B
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P + Q*100
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[125])))
	l = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[126])))
	base.MemoryFill(m, d, int32(0), B)
	S = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = Fn9489(m, 1, S, l+13)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if l != 0 {
		goto g
	}
h:
	g = l + c
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n != 0 {
		goto i
	}
	f = g
j:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(E)
	if uint32(f) <= uint32(c) {
		r = f
		goto d
	}
	W = Fn12064(m, c, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto k
	}
	o = f
	v = 0
l:
	if v != 0 {
		goto m
	}
n:
	j = f + 1 - o
	e = o - 1
o:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if Z == 47 {
		goto p
	}
	F = 1
	if uint32(c) < uint32(e) {
		j = j + F
		e = e - F
		goto o
	}
p:
	w = Fn9496(m, e, j)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ab)
	if uint32(e) <= uint32(c) {
		p = e
		q = w
		y = j
		goto e
	}
	ac = Fn12064(m, c, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		o = e
		v = w
		goto l
	}
	h = e
	k = w
	x = j
q:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	if ae&64 == 0 {
		p = h
		q = k
		y = x
		goto e
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h-1))))
	if af != 47 {
		goto r
	}
	i = h
s:
	ah = int32(*(*uint16)(unsafe.Add(a, _consts[127])))
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(ah)
	av = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(i))) = av
	ai = Fn12064(m, c, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto f
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	if ak&128 == 0 {
		goto f
	}
	G = 9
	H = 23238732
t:
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	if ap == 0 {
		goto c
	}
	p = i + G
	q = k
	y = x
e:
	if q == 0 {
		r = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	r = p
d:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn27978(m, ar)
	a = m.M
	I = r - g
	J = Fn9496(m, g, I)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r - c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	base.MemoryCopy(m, b+216, d, int32(144))
	s = J
u:
	if s == 0 {
		goto b
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = z
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	A = s + K
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = A
	if K == z {
		goto b
	}
	t = z
v:
	L = t + A
	at = int32(*(*uint8)(unsafe.Add(a, uint32(L-1))))
	if at != 46 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0 - t
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = L
b:
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(au)
	m.G0 = d + 144
	return 0
a:
	return 0
g:
	base.MemoryCopy(m, c, R, l)
	goto h
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if U != 47 {
		goto x
	}
	u = g
y:
	if n != 0 {
		goto z
	}
A:
	f = u + n
	goto j
x:
	V = 47
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(V)
	u = g + 1
	goto y
z:
	base.MemoryCopy(m, u, D, n)
	goto A
k:
	h = f
	k = 0
	x = E
	goto q
m:
	Fn27978(m, v)
	a = m.M
	Y = 47
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(Y)
	goto n
r:
	ag = 47
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ag)
	i = h + 1
	goto s
c:
	if k != 0 {
		goto B
	}
C:
	Fn27978(m, c)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	s = aq
	goto u
f:
	al = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(i)+7)) = al
	aw = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(i))) = aw
	am = Fn12064(m, c, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	if ao&128 == 0 {
		goto c
	}
	G = 10
	H = 23238736
	goto t
B:
	Fn27978(m, k)
	a = m.M
	goto C
w:
	N = t - 1
	if uint32(s) < uint32(A+N) {
		t = N
		goto v
	}
	goto b
	goto b
}
func Fn12390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, K, d, e, L, N, O, P, Q, c, n, R, S, o, g, T int32
	var h, v, i, w, U, x, j, y, k, V, z, A, p, B, W, q int32
	var X, Y, Z, C, aa, ab, r, s, ac, ad, ae, af, b, ag, ah, ai int32
	var aj, ak, al, D, am, f, t, an, E, F, G, H, l, I, u, ao int32
	var ap, aq int32
	J = m.G0
	m.G0 = J - 32
	K = m.G0
	if K < 0 {
		goto i
	}
	if l0 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if e == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if L != l3 {
		goto e
	}
	if l3 == 3 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if N != 0 {
		goto f
	}
j:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ae = Fn12436(m, ad, l1, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	b = ae
k:
	if b == 0 {
		goto l
	}
	if e == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch ah - 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if D != 0 {
		f = D
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = am
c:
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if t == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if an == 3 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if E == 0 {
		goto d
	}
	F = 65535
	G = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if uint32(F) <= uint32(G) {
		goto r
	}
	H = G
s:
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(H)
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = l2 + 1
	l = b
t:
	if l3 != 3 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if I == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(I)+28))
	if uint32(u) <= 65534 {
		goto u
	}
	ao = 65535
	*(*uint16)(unsafe.Add(a, uint32(l)+56)) = uint16(ao)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if ap&64 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = u
a:
	aq = m.G0
	m.G0 = aq + 32
	return
i:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if c != 0 {
		goto v
	}
w:
	Fn12329(m, l0, 1, 8460226)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
e:
	if l3 != 3 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+32))
	P = Fn12386(m, l0, O, l1, l2)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		b = P
		goto k
	}
b:
	return
x:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if S&8 != 0 {
		goto y
	}
	o = 10000000
z:
	if l2 <= o {
		goto A
	}
B:
	Fn12329(m, l0, 114, 9113711)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto a
v:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if 0 < n {
		goto x
	}
	goto w
C:
	h = l2 + g
	if h < n {
		goto D
	}
	if 1073741823 < uint32(h) {
		goto E
	}
	v = h << 1
F:
	if uint32(h) < 21 {
		goto G
	}
	i = v
H:
	w = e + 44
	if w != c {
		goto I
	}
J:
	W = *(*int32)(unsafe.Add(a, _consts[131]))
	q = m.T0[W].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if q == 0 {
		goto K
	}
	if g != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	r = q
N:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = i
	s = r
O:
	if l2 != 0 {
		goto P
	}
Q:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(s+h))) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = h
	l = e
	goto t
y:
	o = 1000000000
	goto z
A:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if g <= o-l2 {
		goto C
	}
	goto B
D:
	s = c
	goto O
E:
	v = 2147483647
	goto F
G:
	i = 40
	goto H
g:
	Z = *(*int32)(unsafe.Add(a, _consts[132]))
	C = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, i)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if C != 0 {
		r = C
		goto N
	}
	Fn12324(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto a
I:
	if n != g+1 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	x = -1
	if c == 0 {
		p = x
		goto h
	}
	j = U
R:
	if j == 0 {
		p = x
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if y != 0 {
		goto S
	}
T:
	A = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if A != 0 {
		j = A
		goto R
	}
	p = 0
h:
	B = p
U:
	if B == 0 {
		goto g
	}
	goto J
S:
	k = y
V:
	if uint32(c) < uint32(k+20) {
		goto W
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if !(uint32(V) < uint32(c)) {
		B = 1
		goto U
	}
W:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if z != 0 {
		k = z
		goto V
	}
	goto T
K:
	Fn12324(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
L:
	base.MemoryCopy(m, q, c, g)
	goto M
P:
	base.MemoryCopy(m, s+g, l1, l2)
	goto Q
l:
	Fn12324(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	goto d
o:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+48))
	f = al
	goto c
n:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+44))
	f = aj
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	goto q
r:
	H = F
	goto s
u:
	*(*uint16)(unsafe.Add(a, uint32(l)+56)) = uint16(u)
	goto a
}
func Fn12395(m *base.Module) {
	a := m.M
	var u, L, N, O, P, e, Q, l, R, S, f, T, n, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, g, v int32
	var w, o, x, y, z, A, h, al, p, i, am, B, C, D, E, j int32
	var k, F, q, an, r, G, s, t, ao, H, ap, I, d, J, K int32
	var c, b int64
	_, _, _, _ = O, P, R, S
	u = 0
	L = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if L == u {
		goto b
	}
c:
	return
b:
	Fn12163(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	O = 25695064
	P = 25695060
	e = *(*int32)(unsafe.Add(a, _consts[134]))
	Q = *(*int32)(unsafe.Add(a, _consts[135]))
	l = e ^ Q
	*(*int32)(unsafe.Add(a, _consts[135])) = base.I32_rotl(l, int32(13))
	*(*int32)(unsafe.Add(a, _consts[134])) = l<<9 ^ base.I32_rotl(e, int32(26)) ^ l
	*(*int32)(unsafe.Add(a, _consts[136])) = (e*-957401248 | int32(uint32(e*-1640531525)>>27)) * 5
	R = 25695064
	S = 25695060
	f = *(*int32)(unsafe.Add(a, _consts[134]))
	T = *(*int32)(unsafe.Add(a, _consts[135]))
	n = f ^ T
	*(*int32)(unsafe.Add(a, _consts[135])) = base.I32_rotl(n, int32(13))
	*(*int32)(unsafe.Add(a, _consts[134])) = n<<9 ^ base.I32_rotl(f, int32(26)) ^ n
	c = 0
	*(*int64)(unsafe.Add(a, _consts[137])) = c
	*(*int32)(unsafe.Add(a, _consts[138])) = (f*-957401248 | int32(uint32(f*-1640531525)>>27)) * 5
	*(*int64)(unsafe.Add(a, _consts[139])) = c
	*(*int64)(unsafe.Add(a, _consts[140])) = c
	*(*int64)(unsafe.Add(a, _consts[141])) = c
	*(*int64)(unsafe.Add(a, _consts[142])) = c
	*(*int64)(unsafe.Add(a, _consts[143])) = c
	*(*int32)(unsafe.Add(a, _consts[144])) = 0
	U = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, _consts[146])) = U
	V = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[148])) = V
	W = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[150])) = W
	X = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[152])) = X
	Y = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[154])) = Y
	Z = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[156])) = Z
	aa = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, _consts[158])) = aa
	ab = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, _consts[160])) = ab
	ac = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, _consts[162])) = ac
	ad = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int32)(unsafe.Add(a, _consts[164])) = ad
	ae = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[166])) = ae
	af = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[168])) = af
	ag = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, _consts[170])) = ag
	ah = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, _consts[172])) = ah
	ai = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, _consts[174])) = ai
	aj = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*int32)(unsafe.Add(a, _consts[176])) = aj
	ak = *(*int32)(unsafe.Add(a, _consts[177]))
	*(*int32)(unsafe.Add(a, _consts[178])) = ak
	*(*int64)(unsafe.Add(a, _consts[179])) = 9218868437227405312
	*(*int64)(unsafe.Add(a, _consts[180])) = 9221120237041090560
	*(*int64)(unsafe.Add(a, _consts[181])) = -4503599627370496
	b = -1
	*(*int64)(unsafe.Add(a, _consts[182])) = b
	*(*int64)(unsafe.Add(a, _consts[183])) = b
	*(*int64)(unsafe.Add(a, _consts[184])) = b
	*(*int64)(unsafe.Add(a, _consts[185])) = b
	*(*int64)(unsafe.Add(a, _consts[186])) = b
	*(*int64)(unsafe.Add(a, _consts[187])) = b
	*(*int64)(unsafe.Add(a, _consts[188])) = b
	*(*int64)(unsafe.Add(a, _consts[189])) = b
	g = u
e:
	v = *(*int32)(unsafe.Add(a, uint32(g<<3)+uint32(_consts[190])))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if w != 0 {
		goto f
	}
	h = 5
g:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[182]))))
	if al == 255 {
		goto h
	}
	p = h
i:
	if p <= 62 {
		goto j
	}
	i = 0
k:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[182]))))
	if am != 255 {
		p = i
		goto i
	}
	B = i + 25695920
l:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(g)
	C = g + 1
	if C != 27 {
		g = C
		goto e
	}
	D = 8836
	*(*int32)(unsafe.Add(a, _consts[191])) = D
	E = 1
	*(*int32)(unsafe.Add(a, _consts[192])) = E
	*(*int32)(unsafe.Add(a, _consts[193])) = E
	*(*int32)(unsafe.Add(a, _consts[194])) = D
	j = 9093756
	k = 0
	Fn27733(m)
	a = m.M
	F = Fn27947(m, j, 61)
	a = m.M
	if j == F {
		goto m
	}
	q = F - j
	an = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[195]))))
	if an != 0 {
		d = k
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[196]))
	if r == 0 {
		d = k
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if G == 0 {
		d = k
		goto a
	}
	s = G
	t = r + 4
n:
	ao = Fn27958(m, j, s, q)
	a = m.M
	if ao == 0 {
		goto o
	}
p:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if I != 0 {
		s = I
		t = t + 4
		goto n
	}
	d = k
a:
	J = d
q:
	if J != 0 {
		goto r
	}
s:
	K = 1
	*(*uint8)(unsafe.Add(a, _consts[133])) = uint8(K)
	*(*uint8)(unsafe.Add(a, _consts[197])) = uint8(K)
	goto c
d:
	return
f:
	o = v + 1
	x = w
	y = 5381
t:
	z = y*33 + x&255
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if A != 0 {
		o = o + 1
		x = A
		y = z
		goto t
	}
	h = z & 63
	goto g
h:
	B = h + 25695920
	goto l
j:
	i = p + 1
	goto k
m:
	J = 0
	goto q
u:
	d = H + 1
	goto a
o:
	H = s + q
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ap == 61 {
		goto u
	}
	goto p
r:
	*(*int32)(unsafe.Add(a, _consts[198])) = 1
	goto s
}
func Fn12569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bp, b, k, ac, ad, ae, bq, af, ag, ah, br, r, bs, ai, aj, ak int32
	var al, bt, am, an, ao, bu, s, t, bv, bw, ap, bx, u, by, bz, v int32
	var bA, aq, d, ar, as, w, o, at, au, bB, av, aw, ax, ay, bC, az int32
	var aA, aB, bD, x, y, bE, bF, bG, z, bH, bI, p, B, C, aC, bJ int32
	var aD, l, g, aE, aF, aG, aH, aI, aJ, D, aK, aL, E, aM, aN, F int32
	var aO, aP, aQ, aR, G, H, I, J, aS, aT, K, aU, aV, aW, e, aX int32
	var L, aY, bK, bL, bM, bN, bO, bP, aZ, N, O, a0, bQ, h, a1, n int32
	var i, a2, a3, a4, a5, a6, a7, P, a8, a9, Q, ba, bb, R, bc, bd int32
	var be, bf, S, T, U, V, bg, bh, W, bi, bj, bk, f, bl, X, bm int32
	var bR, bS, bT, bU, bV, bW, bn, Y, Z, bo, bX, j, A, bY, bZ, b0 int32
	var b1, b2, aa, b3, b4, b5, q, b6, ab, b7, b8, c int32
	_, _, _, _, _ = bv, by, bE, bH, bY
	bp = m.G0
	b = bp - 80
	m.G0 = b
	k = 1
	switch l3 - 5 {
	case 0:
		goto y
	case 1:
		goto z
	default:
		c = k
	case 5:
		goto A
	}
a:
	m.G0 = b + 80
	return c
h:
	b7 = *(*int32)(unsafe.Add(a, _consts[199]))
	m.T0[b7].(func(*base.Module, int32))(m, v)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	c = ab
	goto a
B:
	if l0 != 0 {
		goto C
	}
	q = 0
	Fn12202(m, q, q, q, 23, q)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	c = q
	goto a
A:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aD == 0 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(aD)+36))
	if l == 0 {
		goto m
	}
	g = 0
	if l == g {
		h = g
		goto c
	}
	if l4 == 0 {
		h = g
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aE == 0 {
		h = g
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aG = base.I32_rotl(aF, int32(15))
	aH = aF ^ 15104
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if aI != 0 {
		goto D
	}
	F = aH
	aO = aG
E:
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	aQ = F * 81
	aR = 7
	G = 5
	H = base.I32_rotl(aQ+base.I32_rotl(aO+F*9, aR)*G, aR) * G
	I = H ^ aQ + base.I32_rotl(H, int32(14))
	J = I ^ H + base.I32_rotl(I, int32(26))
	aS = J ^ I + base.I32_rotl(J, G)
	aT = aS ^ J + base.I32_rotl(aS, int32(24))
	K = aE - 1
	aU = aT & K
	aV = aP + aU*20
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW == 0 {
		h = g
		goto c
	}
	e = aV
	aX = aW
	L = 0
F:
	if aX != aT|-2147483648 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bK == 0 {
		goto j
	}
	if l4 != aY {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bL != 0 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bM == 0 {
		goto n
	}
j:
	bN = Fn27948(m, aY, l4)
	a = m.M
	if bN != 0 {
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bO != 0 {
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bP == 0 {
		goto n
	}
i:
	aZ = L + (aU + 1)
	if aZ&K != 0 {
		goto G
	}
	N = aP
H:
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == 0 {
		h = g
		goto c
	}
	a0 = L + 1
	if uint32(a0) <= uint32((aZ-O)&K) {
		e = N
		aX = O
		L = a0
		goto F
	}
	h = g
c:
	if h != 0 {
		c = k
		goto a
	}
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if a1 == 0 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(a1)+36))
	if n == 0 {
		goto o
	}
	i = 0
	if n == i {
		j = i
		goto d
	}
	if l4 == 0 {
		j = i
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if a2 == 0 {
		j = i
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a4 = base.I32_rotl(a3, int32(15))
	a5 = a3 ^ 15104
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if a6 != 0 {
		goto I
	}
	R = a5
	bc = a4
J:
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	be = R * 81
	bf = 7
	S = 5
	T = base.I32_rotl(be+base.I32_rotl(bc+R*9, bf)*S, bf) * S
	U = T ^ be + base.I32_rotl(T, int32(14))
	V = U ^ T + base.I32_rotl(U, int32(26))
	bg = V ^ U + base.I32_rotl(V, S)
	bh = bg ^ V + base.I32_rotl(bg, int32(24))
	W = a2 - 1
	bi = bh & W
	bj = bd + bi*20
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if bk == 0 {
		j = i
		goto d
	}
	f = bj
	bl = bk
	X = 0
K:
	if bl != bh|-2147483648 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bR == 0 {
		goto l
	}
	if l4 != bm {
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bS != 0 {
		goto l
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bT == 0 {
		goto p
	}
l:
	bU = Fn27948(m, bm, l4)
	a = m.M
	if bU != 0 {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bV != 0 {
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bW == 0 {
		goto p
	}
k:
	bn = X + (bi + 1)
	if bn&W != 0 {
		goto L
	}
	Y = bd
M:
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z == 0 {
		j = i
		goto d
	}
	bo = X + 1
	if uint32(bo) <= uint32((bn-Z)&W) {
		f = Y
		bl = Z
		X = bo
		goto K
	}
	j = i
d:
	if j != 0 {
		c = k
		goto a
	}
o:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	bY = Fn12533(m, l0, l1, 537, 2, l2, l4, A, A, 9347239, b)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	c = A
	goto a
z:
	v = Fn12622(m, l4)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	if v == 0 {
		goto B
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aq == 0 {
		goto N
	}
	d = v
	ar = aq
	as = k
O:
	w = ar
	o = d
P:
	at = w & 255
	switch at {
	case 0, 9, 10, 13, 32:
		goto Q
	default:
	}
	au = o + 1
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	w = bB
	o = au
	goto P
y:
	if l1 == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ac == 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+48))
	if ad == 0 {
		goto q
	}
	ae = Fn12230(m, ad, l4)
	a = m.M
	if ae != 0 {
		r = ae
		goto r
	}
q:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if bq == 1 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if af == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)+48))
	if ag == 0 {
		goto e
	}
	ah = Fn12230(m, ag, l4)
	a = m.M
	if ah != 0 {
		r = ah
		goto r
	}
e:
	br = Fn12167(m, l4)
	a = m.M
	r = br
r:
	if r != 0 {
		ap = r
		goto s
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if bs == 1 {
		goto R
	}
S:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	bv = Fn12533(m, l0, l1, 535, 2, l2, l4, t, t, 9346761, b+48)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	c = t
	goto a
s:
	bx = *(*int32)(unsafe.Add(a, uint32(ap)+48))
	if bx == 3 {
		c = k
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	by = Fn12533(m, l0, l1, 511, 2, l2, l4, u, u, 9320088, b - -64)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	c = u
	goto a
R:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = ai
	if l1 == ai {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aj == 0 {
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+48))
	if ak == 0 {
		goto t
	}
	al = Fn12230(m, ak, l4)
	a = m.M
	if al != 0 {
		s = al
		goto u
	}
t:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if bt == 1 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if am == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)+48))
	if an == 0 {
		goto f
	}
	ao = Fn12230(m, an, l4)
	a = m.M
	if ao != 0 {
		s = ao
		goto u
	}
f:
	bu = Fn12167(m, l4)
	a = m.M
	s = bu
u:
	if s != 0 {
		ap = s
		goto s
	}
	goto S
b:
	return 0
N:
	ab = k
	goto h
T:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(av)
	if l1 == av {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aw == 0 {
		goto v
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+48))
	if ax == 0 {
		goto v
	}
	ay = Fn12230(m, ax, d)
	a = m.M
	if ay != 0 {
		x = ay
		goto w
	}
v:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if bC == 1 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if az == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)+48))
	if aA == 0 {
		goto g
	}
	aB = Fn12230(m, aA, d)
	a = m.M
	if aB != 0 {
		x = aB
		goto w
	}
g:
	bD = Fn12167(m, d)
	a = m.M
	x = bD
w:
	if x == 0 {
		goto U
	}
	bG = *(*int32)(unsafe.Add(a, uint32(x)+48))
	if bG == 3 {
		p = as
		goto x
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	bH = Fn12533(m, l0, l1, 511, 2, l2, d, z, z, 9320148, b+32)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	p = z
x:
	if at == 0 {
		ab = p
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(w)
	B = o
	C = w
V:
	switch C & 255 {
	case 0:
		ab = p
		goto h
	default:
		d = B
		ar = C
		as = p
		goto O
	case 9, 10, 13, 32:
		goto W
	}
Q:
	goto T
U:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bE = Fn12533(m, l0, l1, 535, 2, l2, d, y, y, 9346815, b+16)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	p = y
	goto x
W:
	aC = B + 1
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	B = aC
	C = bJ
	goto V
D:
	aJ = aI
	D = l4 + 1
	aK = aH
	aL = aG
X:
	E = (aK + aJ&255) * 9
	aM = base.I32_rotl(E+aL, int32(7)) * 5
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aN != 0 {
		aJ = aN
		D = D + 1
		aK = E
		aL = aM
		goto X
	}
	F = E
	aO = aM
	goto E
Y:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	h = bQ
	goto c
n:
	goto Y
G:
	N = e + 20
	goto H
I:
	a7 = a6
	P = l4 + 1
	a8 = a5
	a9 = a4
Z:
	Q = (a8 + a7&255) * 9
	ba = base.I32_rotl(Q+a9, int32(7)) * 5
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bb != 0 {
		a7 = bb
		P = P + 1
		a8 = Q
		a9 = ba
		goto Z
	}
	R = Q
	bc = ba
	goto J
aa:
	bX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	j = bX
	goto d
p:
	goto aa
L:
	Y = f + 20
	goto M
C:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if b0&2 != 0 {
		goto ab
	}
	aa = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12202(m, aa, b3, b4, 23, aa)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	c = aa
	goto a
ab:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12324(m, b1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	c = 0
	goto a
}
func Fn13176(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, Z, j, aa, b, ab, y, o, ac, c, p, z, ad, k, ae, af int32
	var ag, ah, q, r, s, t, A, ai, B, h, C, e, aj, D, E, F int32
	var G, u, ak, al, H, am, an, v, ao, ap, d, aq, I, J, ar, K int32
	var L, as, at, au, av, aw, ax, N, O, P, w, Q, i, ay, f, az int32
	var R, aA, S, aB, aC, T, aD, aE, aF, aG, aH, g, U, aI, V, aJ int32
	var aK, aL, aM, l, W, aN, X, aO, Y int32
	var x int64
	n = 0
	if l0 == n {
		goto l
	}
	b = l0
m:
	if l1 == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ab <= 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	o = n
n:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(ac+o<<2)))
	if base.B2i32(y <= 0) == 0 {
		goto o
	}
p:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if e <= aj {
		goto q
	}
r:
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if an != 18 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v == 0 {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ao == 18 {
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, _consts[131]))
	d = m.T0[ap].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = x
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 18
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if I != 0 {
		goto v
	}
w:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if K == 0 {
		goto i
	}
	L = Fn12622(m, K)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	if L != 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	au = *(*int32)(unsafe.Add(a, _consts[199]))
	m.T0[au].(func(*base.Module, int32))(m, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
x:
	aw = *(*int32)(unsafe.Add(a, _consts[199]))
	m.T0[aw].(func(*base.Module, int32))(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if N != 0 {
		goto y
	}
z:
	aL = *(*int32)(unsafe.Add(a, _consts[199]))
	m.T0[aL].(func(*base.Module, int32))(m, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	return 0
j:
	return Y
l:
	Z = *(*int32)(unsafe.Add(a, _consts[131]))
	j = m.T0[Z].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if j == 0 {
		Y = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	b = j
	goto m
a:
	return 0
e:
	Y = b
	goto j
g:
	X = o + 1
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if X < aO {
		o = X
		goto n
	}
	goto e
o:
	p = 0
	z = y
A:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(ad+p)))
	if k == c {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ae != 18 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if af != 18 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag != ah {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q == r {
		goto B
	}
	if q == 0 {
		goto C
	}
	if r == 0 {
		goto D
	}
	s = q
	t = r
E:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if A != ai {
		goto F
	}
	B = 1
	if A != 0 {
		s = s + B
		t = t + B
		goto E
	}
	h = 1
b:
	if h != 0 {
		goto g
	}
h:
	C = z - 1
	if C != 0 {
		p = p + 4
		z = C
		goto A
	}
	goto p
B:
	h = 1
	goto b
C:
	h = 0
	goto b
D:
	h = 0
	goto b
F:
	h = 0
	goto b
c:
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 1
	aN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aN+W<<2))) = l
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	l = d
	goto c
q:
	if e <= 0 {
		goto G
	}
	if 9999999 < uint32(e) {
		goto f
	}
	D = 10000000
	E = 1
	F = int32(uint32(e+E) >> (uint(E) % 32))
	if uint32(D-F) < uint32(e) {
		goto H
	}
	G = F + e
I:
	u = G
J:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	al = *(*int32)(unsafe.Add(a, _consts[132]))
	H = m.T0[al].(func(*base.Module, int32, int32) int32)(m, ak, u<<2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if H == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	goto r
G:
	u = 10
	goto J
H:
	G = D
	goto I
s:
	l = c
	goto c
t:
	l = c
	goto c
u:
	l = c
	goto c
v:
	J = Fn12622(m, I)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	if J == 0 {
		goto x
	}
	goto w
y:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < O {
		goto K
	}
	V = N
L:
	aJ = *(*int32)(unsafe.Add(a, _consts[199]))
	m.T0[aJ].(func(*base.Module, int32))(m, V)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto z
K:
	P = 0
	w = P
	Q = P
	i = O
M:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = *(*int32)(unsafe.Add(a, uint32(ay+w)))
	if f == 0 {
		g = i
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if az != 18 {
		g = i
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if R == 0 {
		g = i
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if aA == 18 {
		g = i
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if S != 0 {
		goto N
	}
O:
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if T != 0 {
		goto P
	}
k:
	aF = *(*int32)(unsafe.Add(a, _consts[199]))
	m.T0[aF].(func(*base.Module, int32))(m, f)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	g = aH
d:
	U = Q + 1
	if U < g {
		w = w + 4
		Q = U
		i = g
		goto M
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = aI
	goto L
N:
	aB = *(*int32)(unsafe.Add(a, _consts[199]))
	m.T0[aB].(func(*base.Module, int32))(m, S)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto O
P:
	aD = *(*int32)(unsafe.Add(a, _consts[199]))
	m.T0[aD].(func(*base.Module, int32))(m, T)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn13222(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, D, d, E, F, n, G, o, H, I, J, u, g, h, K, L int32
	var N, O, b, P, Q, R, S, p, T, U, V, W, X, q, Y, v int32
	var w, x, Z, y, z, i, A, aa, ab, r, ac, ad, ae, af, B, j int32
	var k, ag, ah, C, ai, c, aj, ak, al, s, am, an, ao, l, ap int32
	var e, f int64
	t = 0
	D = m.G0
	d = D - 48
	m.G0 = d
	if l0 == t {
		goto b
	}
	switch l1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 8503715
	Fn13163(m, l0, 12, 9313814, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = d + 48
	return
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if q <= 0 {
		goto h
	}
	v = 1
	w = q - v
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != v {
		goto i
	}
	y = t
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y
	z = x + w<<2
	i = *(*int32)(unsafe.Add(a, uint32(z)))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if i == A {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if ab == 4 {
		l = i
		goto c
	}
	r = Fn13171(m, i)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if r == 0 {
		goto l
	}
m:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, ae, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if B == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(B)+200))
	if j == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 4
	ag = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = r
	ah = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ah - 1
	l = k
c:
	Fn13167(m, l0, l)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	n = Fn12456(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if n == 0 {
		goto n
	}
o:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(u)+200))
	if g == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 4
	K = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = n
	L = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = L - 1
	Fn13167(m, l0, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
d:
	O = *(*int32)(unsafe.Add(a, _consts[131]))
	b = m.T0[O].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if b != 0 {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, _consts[199]))
	m.T0[R].(func(*base.Module, int32))(m, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p != 0 {
		goto q
	}
r:
	Fn13167(m, l0, 0)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		goto b
	}
a:
	return
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)+132))
	I = *(*int32)(unsafe.Add(a, uint32(o)+128))
	Fn12202(m, H, 0, I, 12, o+136)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto o
p:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	Fn13167(m, l0, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
q:
	T = *(*int32)(unsafe.Add(a, uint32(p)+132))
	U = *(*int32)(unsafe.Add(a, uint32(p)+128))
	Fn12202(m, T, 0, U, 12, p+136)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto r
h:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8591548
	Fn13163(m, l0, 23, 9313814, d+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
i:
	Z = *(*int32)(unsafe.Add(a, uint32(x+q<<2-8)))
	y = Z
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8884158
	Fn13163(m, l0, 10, 9313814, d+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
l:
	Fn13161(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto m
e:
	C = 0
	ai = *(*int32)(unsafe.Add(a, _consts[131]))
	c = m.T0[ai].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if c != 0 {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, _consts[199]))
	m.T0[ak].(func(*base.Module, int32))(m, r)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if s == 0 {
		l = C
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)+132))
	an = *(*int32)(unsafe.Add(a, uint32(s)+128))
	Fn12202(m, am, 0, an, 12, s+136)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	l = C
	goto c
s:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	l = c
	goto c
}
func Fn13633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var d, B, b, C, D, s, E, j, t, F, n, G, u, H, f, o int32
	var v, I, w, x, p, g, h, q, y, J, k, l, z, A, K, L int32
	var N, O, P, Q, e, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, c, ag, ah, ai, aj, ak, al, r int32
	var i int64
	d = 0
	B = m.G0
	b = B - 80
	m.G0 = b
	if l0 == d {
		goto h
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = i
	j = 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	t = Fn15743(m, j, 2, 8987455, 1760)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	if t == 0 {
		c = d
		goto b
	}
	n = Fn15743(m, 32, 4, 8987455, 1763)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	if n == 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	u = Fn15743(m, 32, 2, 8987455, 1767)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	if u == 0 {
		c = d
		goto b
	}
	f = l7
i:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(o-9) < 5 {
		goto e
	}
	if o == 32 {
		goto e
	}
	if o == 0 {
		goto c
	}
	v = Fn14645(m, f, 47, 1, 9122, b+28)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	switch v + 1 {
	case 0:
		goto j
	case 1:
		c = v
		goto b
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if w == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	p = x
	g = d
	h = 1
	q = w
l:
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if y == 0 {
		k = q
		l = g
		goto f
	}
	if h-1 == g {
		k = q
		l = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(x+g<<2))) = y
	J = *(*int32)(unsafe.Add(a, uint32(b)+48))
	k = J
	l = g + 1
f:
	if uint32(h) < uint32(k) {
		p = p + 4
		g = l
		h = h + 1
		q = k
		goto l
	}
	z = l
m:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 5 <= uint32(A) {
		goto n
	}
	if A != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if O == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Q = 0
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
c:
	e = 1
	if l6 == 0 {
		c = e
		goto b
	}
	if l4 == 0 {
		c = e
		goto b
	}
	if l2 == 0 {
		c = e
		goto b
	}
	if l1 == 0 {
		c = e
		goto b
	}
	if l3 == 0 {
		c = e
		goto b
	}
	if l5 == 0 {
		c = e
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn15841(m, R, 8987455, 1839)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	U = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l2))) = U
	V = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn15841(m, V, 8987455, 1842)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l3))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l4))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l5)))
	Fn15841(m, Z, 8987455, 1845)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l5))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l6))) = ac
	r = e
g:
	m.G0 = b + 80
	return r
h:
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8987455, 1749, 8441590)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	s = 0
	Fn14961(m, 20, 786690, s, s)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		r = d
		goto g
	}
a:
	return 0
b:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn15841(m, ag, 8987455, 1852)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn15841(m, ai, 8987455, 1853)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn15841(m, ak, 8987455, 1854)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	r = c
	goto g
e:
	f = f + 1
	goto i
d:
	c = 0
	goto b
j:
	Fn14959(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn14960(m, 8987455, 1785, 8441590)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	Fn14961(m, 20, 524550, 9263318, b+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto d
k:
	z = d
	goto m
n:
	Fn14959(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn14960(m, 8987455, 1806, 8441590)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn14961(m, 20, 524550, 9242832, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn14589(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, I, b, c, f, J, K, L, N, O, P, Q, k, h, l, n int32
	var o, p, q, r, s, t, u, i, v, w, x, R, S, T, U, y int32
	var d, V, W, X, Y, z, A, Z, aa, B, ab, ac, ad, ae, af, C int32
	var ag, ah, ai, D, aj, E, ak, al, am, an, ao, F, ap, aq, ar, as int32
	var at, G, au, H, av, aw, ax, ay, az, aA, aB, j, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, g int32
	_, _, _ = ag, aF, aN
	e = 0
	I = m.G0
	b = I - 144
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = Fn16076(m, b, 50, K, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L <= 0 {
		g = e
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	P = Fn15615(m, O, b - -64, 80)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 2 {
		goto e
	}
	k = 1431192645
	h = *(*int32)(unsafe.Add(a, uint32(b)+64))
	l = 8
	n = int32(uint32((h^base.I32_rotr(h, int32(16)))&-16711936)>>(uint(l)%32)) ^ base.I32_rotr(h, l)
	if n == k {
		goto f
	}
	s = k
	t = n
g:
	if uint32(t) < uint32(s) {
		goto h
	}
	u = 1
i:
	i = u
j:
	if i != 0 {
		goto k
	}
	v = 0
l:
	w = v
	x = base.B2i32(i != 0)
m:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if R != 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = Fn16813(m, S, 52, -1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if 0 <= T {
		goto d
	}
	y = 0
	d = Fn16918(m, y, y)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if d == 0 {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = Fn14577(m, l0, 52, W, d, -1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if 0 < X {
		goto o
	}
	z = 809
	A = 524334
p:
	Fn14959(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn14960(m, 8985513, z, 8821056)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	B = 0
	Fn14961(m, 46, A, B, B)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn14521(m, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn15841(m, aL, 8985513, 1269)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = Fn15013(m, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	g = 0
c:
	m.G0 = b + 144
	return g
a:
	return 0
e:
	w = b
	x = 1
	goto m
f:
	o = 17920
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b)+68)))
	q = 8
	r = (p<<(uint(q)%32) | int32(uint32(p)>>(uint(q)%32))) & 65535
	if r == o {
		i = 0
		goto j
	}
	s = o
	t = r
	goto g
h:
	u = -1
	goto i
k:
	v = b
	goto l
d:
	ae = Fn14579(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if C != 0 {
		goto q
	}
	ag = Fn15013(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if f == 0 {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	D = ai
s:
	if f == 0 {
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	E = aj
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	al = Fn15475(m, c, b+60, w, D, E, ak, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al <= 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an | 1024
	ao = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ao
v:
	if x == 0 {
		goto w
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = Fn14121(m, at, b+56, 23347092)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if G < 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		goto b
	}
	av = Fn15480(m, c, H, G)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av <= 0 {
		goto b
	}
	ax = Fn15482(m, c, 0, b - -64)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax <= 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn15841(m, az, 8985513, 1255)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	j = Fn15838(m, aB, 8985513, 1256)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	if j == 0 {
		goto b
	}
	aD = Fn15482(m, c, j, b - -64)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD <= 0 {
		goto b
	}
	aF = Fn15013(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn14085(m, aH, aI, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	g = 1
	goto c
o:
	Fn14521(m, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto d
n:
	z = 802
	A = 524299
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto v
r:
	D = 0
	goto s
t:
	E = 0
	goto u
w:
	F = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ar = Fn14582(m, 23347092, F, F, ap, aq, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if 0 < ar {
		g = 1
		goto c
	}
	goto b
	goto b
}
func Fn14649(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, H, e, I, J, K, L, N, O, P, f, v, Q, R, w, S int32
	var x, T, U, V, c, n, h, W, X, b, y, z, A, Y, k, Z int32
	var aa, ab, o, p, ac, ad, q, l, ae, af, ag, ah, ai, i, aj, ak int32
	var r, s, t, al, B, g, am, an, ao, ap, aq, C, ar, D, E, as int32
	var at, F, au, av, G, u, aw, ax, j int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	d = 0
	H = m.G0
	e = H - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch I + 1 {
	case 0:
		f = d
		goto b
	case 1:
		goto i
	default:
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = base.B2i32(P != 0)
b:
	v = f
j:
	if v == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = V
m:
	if c < 0 {
		goto n
	}
	if l1 == 0 {
		j = c
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n != 0 {
		goto o
	}
	h = Fn15838(m, c, 8976507, 227)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	if h == 0 {
		u = d
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = h
	y = X
	z = h
	A = h
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	if y != 0 {
		goto q
	}
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Y)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ay = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+25)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+17)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+9)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+1)) = aB
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+31)))
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(aC)
	aD = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(aD)
	aE = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	aF = int64(uint64(aE) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(aF)
	aG = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+28)))
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(aG)
	aH = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	aI = int64(uint64(aH) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+37)) = uint8(aI)
	aJ = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	aK = int64(uint64(aJ) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+38)) = uint8(aK)
	aL = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	aM = int64(uint64(aL) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+39)) = uint8(aM)
	aN = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(aN)
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aa = int32(uint32(Z) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(ab)
	o = b + 43
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if p != 0 {
		goto r
	}
s:
	q = e + 12
	l = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ae != 0 {
		i = l
		goto d
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if af != 4 {
		i = l
		goto d
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if ag&253 != 1 {
		i = l
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ah == 0 {
		i = l
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	i = base.B2i32(ai != 0)
d:
	if i == 0 {
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aj != 0 {
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = ak + 4
	if q == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	if s != 0 {
		goto v
	}
	t = Fn15838(m, r, 8976507, 180)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if t == 0 {
		goto g
	}
	B = t
	g = t
w:
	*(*int32)(unsafe.Add(a, uint32(q))) = B
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ap = int32(uint32(ao) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(aq)
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if C == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	base.MemoryCopy(m, g+4, ar, C)
f:
	G = r
x:
	if 0 < G {
		j = c
		goto c
	}
	u = A
e:
	Fn15841(m, u, 8976507, 251)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
n:
	j = -1
c:
	m.G0 = e + 16
	return j
q:
	if c == 0 {
		j = c
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, b, ax, c)
	j = c
	goto c
i:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if J == 0 {
		f = d
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if K != 4 {
		f = d
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if L&253 != 1 {
		f = d
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if N == 0 {
		f = d
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	v = base.B2i32(O != 0)
	goto j
k:
	Fn14959(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn14960(m, 8976507, 204, 9028391)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 50, 106, w, w)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		u = d
		goto e
	}
a:
	return 0
l:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	c = T + U + 47
	goto m
o:
	b = n
	y = x
	z = n + c
	A = 0
	goto p
r:
	if p != 0 {
		goto y
	}
z:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o + ad
	goto s
y:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	base.MemoryCopy(m, o, ac, p)
	goto z
g:
	Fn15841(m, 0, 8976507, 194)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	G = -1
	goto x
h:
	Fn14959(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn14960(m, 8976507, E, 8802478)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	F = 0
	Fn14961(m, 50, D, F, F)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto g
t:
	D = 107
	E = 159
	goto h
u:
	D = 103
	E = 164
	goto h
v:
	B = s + r
	g = s
	goto w
}
func Fn16615(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, d, l, v, dc, bz, dd, bA, D, W, de, df, dg, w, bB, X int32
	var bC, aP, dh, di, dj, bD, bE, bF, b, aQ, f, dk, dl, e, dm, bG int32
	var dn, bH, E, Y, do, dp, dq, h, F, Z, dr, ds, dt, i, x, aa int32
	var p, du, G, ab, bI, dv, bJ, dw, bK, bL, dx, dy, dz, ac, bM, ad int32
	var ae, bN, dA, dB, dC, H, af, bO, dD, bP, dE, bQ, bR, dF, dG, dH int32
	var ag, bS, dI, ah, ai, bT, dJ, dK, aR, aS, bU, bV, dL, dM, dN, I int32
	var bW, q, y, r, dO, J, aj, bX, dP, bY, dQ, bZ, b0, dR, dS, dT int32
	var ak, b1, al, am, b2, dU, dV, dW, K, an, b3, dX, b4, dY, b5, b6 int32
	var dZ, d0, d1, ao, b7, d2, ap, aq, b8, d3, d4, aT, aU, b9, ca, d5 int32
	var d6, d7, L, cb, s, aV, aW, aX, cc, cd, ce, aY, cf, aZ, a0, a1 int32
	var a2, cg, ch, ci, a3, cj, a4, a5, a6, a7, ck, cl, cm, a8, cn, a9 int32
	var ba, co, cp, d8, cq, bb, bc, bd, cr, cs, ct, be, cu, bf, d9, bg int32
	var bh, N, O, ea, eb, cv, n, P, j, ec, ed, cw, ar, as, cx, cy int32
	var at, bi, cz, ee, z, cA, ef, cB, eg, cC, bj, au, eh, ei, ej, g int32
	var ek, A, av, t, el, Q, aw, cD, em, cE, en, cF, cG, eo, ep, eq int32
	var ax, cH, ay, az, cI, er, es, et, R, aA, cJ, eu, cK, ev, cL, cM int32
	var ew, ex, ey, aB, cN, ez, aC, aD, cO, eA, eB, bk, bl, cP, cQ, eC int32
	var eD, eE, S, cR, u, bm, bn, bo, cS, cT, cU, bp, cV, bq, br, bs int32
	var T, U, eF, eG, cW, o, V, k, eH, eI, cX, aE, aF, cY, cZ, aG int32
	var bt, c0, eJ, B, c1, c2, c3, eK, c4, aH, eL, eM, eN, aI, aJ, aK int32
	var eO, eP, eQ, aL, c5, aM, c6, aN, eR, eS, bu, bv, bw, bx, c7, c8 int32
	var c9, by, da, aO, db, c int32
	C = 0
	d = m.G0
	l = d + -64
	m.G0 = l
	if l0 == C {
		goto L
	}
	v = C
M:
	if l0 == 0 {
		goto N
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l0)))
	bz = dc
O:
	if bz-1 <= v {
		goto P
	}
	aH = 0
	if l0 == aH {
		aI = aH
		goto k
	}
	if v < 0 {
		aI = aH
		goto k
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eL <= v {
		aI = aH
		goto k
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(eM+v<<2)))
	aI = eN
k:
	aJ = v + 1
	aK = 0
	if l0 == aK {
		aL = aK
		goto l
	}
	if aJ < 0 {
		aL = aK
		goto l
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eO <= aJ {
		aL = aK
		goto l
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP+aJ<<2)))
	aL = eQ
l:
	c5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	aM = *(*int32)(unsafe.Add(a, uint32(c5)))
	if aM&-2 != 2 {
		c = C
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(c6)))
	if aN&-2 != 2 {
		c = C
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	if uint32(aM) < uint32(aN) {
		goto Q
	}
	bu = aN
R:
	bv = 0
	if bu == bv {
		aO = bv
		goto t
	}
	bw = eR
	bx = eS
	c7 = bu
S:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if c8 == c9 {
		goto T
	}
	aO = c8 - c9
t:
	if aO != 0 {
		goto U
	}
	db = aM - aN
V:
	if db < 0 {
		v = aJ
		goto M
	}
	c = C
a:
	m.G0 = l - -64
	return c
L:
	c = 1
	goto a
N:
	bz = -1
	goto O
P:
	if l0 == 0 {
		goto W
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)))
	bA = dd
X:
	if bA <= 0 {
		c = 1
		goto a
	}
	D = 0
Y:
	W = 0
	if l0 == W {
		w = W
		goto m
	}
	if D < 0 {
		w = W
		goto m
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)))
	if de <= D {
		w = W
		goto m
	}
	df = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(df+D<<2)))
	w = dg
m:
	if w == 0 {
		goto Z
	}
	bB = 0
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	if X == bB {
		b = bB
		goto n
	}
	bC = 0
	aP = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if aP == bC {
		b = bC
		goto n
	}
	dh = *(*int32)(unsafe.Add(a, uint32(X)))
	if dh < 2 {
		b = 0
		goto n
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+1)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	bD = di | dj<<8
	if bD == 2 {
		goto aa
	}
	bE = 0
ab:
	if bD == 1 {
		goto ac
	}
	bF = bE
ad:
	b = bF
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aQ == 0 {
		goto ae
	}
	f = 0
	dk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	switch dk {
	case 0:
		goto g
	case 1:
		goto af
	default:
		c = f
		goto a
	}
W:
	bA = -1
	goto X
ag:
	c = c2
	goto a
Z:
	c = 0
	goto a
aa:
	bE = 16
	goto ab
ac:
	bF = 4
	goto ad
ae:
	c = 0
	goto a
g:
	c2 = 1
	c3 = D + c2
	if l0 == 0 {
		goto ah
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0)))
	c4 = eK
ai:
	if c3 < c4 {
		D = c3
		goto Y
	}
	goto ag
af:
	dl = *(*int32)(unsafe.Add(a, uint32(X)))
	if dl&-2 != 2 {
		goto aj
	}
	e = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if e == 0 {
		goto ak
	}
	dm = *(*int32)(unsafe.Add(a, uint32(e)))
	bG = dm
al:
	if bG == 0 {
		goto am
	}
	if e == 0 {
		goto an
	}
	dn = *(*int32)(unsafe.Add(a, uint32(e)))
	bH = dn
ao:
	if 2 <= bH {
		goto ap
	}
aq:
	if e == 0 {
		goto ar
	}
	eg = *(*int32)(unsafe.Add(a, uint32(e)))
	cC = eg
as:
	bj = cC - 1
	au = 0
	if e == au {
		g = au
		goto o
	}
	if bj < 0 {
		g = au
		goto o
	}
	eh = *(*int32)(unsafe.Add(a, uint32(e)))
	if eh <= bj {
		g = au
		goto o
	}
	ei = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(ei+bj<<2)))
	g = ej
o:
	if g == 0 {
		goto g
	}
	ek = *(*int32)(unsafe.Add(a, uint32(g)))
	if ek != 1 {
		goto g
	}
	A = d + -16
	av = d + -32
	t = 0
	if g == t {
		u = t
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(g)))
	switch el {
	case 0:
		goto at
	case 1:
		goto au
	default:
		u = t
	}
b:
	if u == 0 {
		c = f
		goto a
	}
	bm = 0
	if b == bm {
		bq = bm
		goto u
	}
	bn = d + -16
	bo = d + -32
	cS = b
av:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if cT == cU {
		goto aw
	}
	bq = cT - cU
u:
	if 0 < bq {
		c = f
		goto a
	}
	br = d + -16
	bs = d + -32
	T = 0
	if b == T {
		o = T
		goto v
	}
	U = T
ax:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(br+U))))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(bs+U))))
	if eF != eG {
		o = U
		goto v
	}
	cW = U + 1
	if b != cW {
		U = cW
		goto ax
	}
	o = b
v:
	V = -1
	if b == 0 {
		goto ay
	}
	k = b - 1
az:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(br+k))))
	if eH != 0 {
		goto aA
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(bs+k))))
	if eI != 255 {
		goto aB
	}
	cX = 1
	if 2 <= k+cX {
		k = k - cX
		goto az
	}
	aE = -1
	aF = T
p:
	if o < aE {
		B = V
		goto e
	}
	if aF <= o {
		goto aC
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bs+o))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(br+o))))
	aG = cY ^ cZ
	bt = base.I32_rotl(aG-1, int32(31))
	if 63 < uint32(bt) {
		B = V
		goto e
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(-9223372034707259253))>>(uint(base.I64_extend_i32_u(bt))%64)))&1 == 0 {
		B = V
		goto e
	}
	if cZ&aG&255 != 0 {
		B = V
		goto e
	}
	c0 = 255
	if aG&cY&c0 != aG&c0 {
		B = V
		goto e
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[200]))))
	B = eJ | o<<3
e:
	c1 = B
aD:
	if 0 <= c1 {
		c = f
		goto a
	}
	goto g
aj:
	c = f
	goto a
ak:
	bG = -1
	goto al
am:
	c = f
	goto a
an:
	bH = -1
	goto ao
ap:
	E = 0
aE:
	Y = 0
	if e == Y {
		h = Y
		goto q
	}
	if E < 0 {
		h = Y
		goto q
	}
	do = *(*int32)(unsafe.Add(a, uint32(e)))
	if do <= E {
		h = Y
		goto q
	}
	dp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(dp+E<<2)))
	h = dq
q:
	F = E + 1
	Z = 0
	if e == Z {
		i = Z
		goto r
	}
	if F < 0 {
		i = Z
		goto r
	}
	dr = *(*int32)(unsafe.Add(a, uint32(e)))
	if dr <= F {
		i = Z
		goto r
	}
	ds = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ds+F<<2)))
	i = dt
r:
	x = d + -16
	aa = d + -32
	p = 0
	if h == p {
		q = p
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(h)))
	switch du {
	case 0:
		goto aF
	case 1:
		goto aG
	default:
		q = p
	}
c:
	if q == 0 {
		goto aH
	}
	y = d + -48
	r = 0
	if i == r {
		s = r
		goto d
	}
	dO = *(*int32)(unsafe.Add(a, uint32(i)))
	switch dO {
	case 0:
		goto aI
	case 1:
		goto aJ
	default:
		s = r
	}
d:
	if s == 0 {
		goto aK
	}
	aV = 0
	if b == aV {
		aZ = aV
		goto w
	}
	aW = d + -16
	aX = d + -48
	cc = b
aL:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if cd == ce {
		goto aM
	}
	aZ = cd - ce
w:
	if 0 <= aZ {
		goto aN
	}
	a0 = 0
	if b == a0 {
		a4 = a0
		goto x
	}
	a1 = d + -16
	a2 = d + -32
	cg = b
aO:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if ch == ci {
		goto aP
	}
	a4 = ch - ci
x:
	if 0 < a4 {
		c = f
		goto a
	}
	a5 = 0
	if b == a5 {
		a9 = a5
		goto y
	}
	a6 = d + -48
	a7 = l
	ck = b
aQ:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if cl == cm {
		goto aR
	}
	a9 = cl - cm
y:
	if 0 < a9 {
		c = f
		goto a
	}
	if b <= 0 {
		goto z
	}
	ba = b + 1
aS:
	co = ba + l + 14
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	d8 = cp - 1
	*(*uint8)(unsafe.Add(a, uint32(co))) = uint8(d8)
	if cp != 0 {
		goto z
	}
	cq = ba - 1
	if 2 <= cq {
		ba = cq
		goto aS
	}
z:
	bb = 0
	if b == bb {
		bf = bb
		goto A
	}
	bc = d + -32
	bd = d + -48
	cr = b
aT:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if cs == ct {
		goto aU
	}
	bf = cs - ct
A:
	if 0 <= bf {
		c = f
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if d9 == 1 {
		goto aV
	}
aW:
	if e == 0 {
		goto aX
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)))
	cB = ef
aY:
	if F < cB-1 {
		E = F
		goto aE
	}
	goto aq
h:
	bW = b - I
	if bW != 0 {
		goto aZ
	}
a0:
	q = 1
	goto c
B:
	bU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS == 0 {
		I = bU
		goto h
	}
	bV = aa + bU - 1
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	dM = dL | int32(base.Ui32(int32(255))>>(uint(8-aS)%32))
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(dM)
	dN = *(*int32)(unsafe.Add(a, uint32(aR)))
	I = dN
	goto h
aG:
	dC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	H = *(*int32)(unsafe.Add(a, uint32(dC)))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(b) < uint32(af) {
		q = p
		goto c
	}
	bO = 0
	if af == bO {
		ag = bO
		goto C
	}
	if af != 0 {
		goto a1
	}
a2:
	bP = *(*int32)(unsafe.Add(a, uint32(H)))
	dE = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bQ = dE & 7
	if bQ == 0 {
		ag = bP
		goto C
	}
	bR = x + bP - 1
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	dG = dF & (int32(-1) << (uint(bQ) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(dG)
	dH = *(*int32)(unsafe.Add(a, uint32(H)))
	ag = dH
C:
	bS = b - ag
	if bS != 0 {
		goto a3
	}
a4:
	dI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(b) < uint32(ai) {
		q = p
		goto c
	}
	bT = 0
	if ai == bT {
		I = bT
		goto h
	}
	if ai != 0 {
		goto a5
	}
a6:
	dK = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aR = ah
	aS = dK & 7
	goto B
aF:
	G = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(b) < uint32(ab) {
		q = p
		goto c
	}
	bI = 0
	if ab == bI {
		ac = bI
		goto D
	}
	if ab != 0 {
		goto a7
	}
a8:
	bJ = *(*int32)(unsafe.Add(a, uint32(G)))
	dw = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bK = dw & 7
	if bK == 0 {
		ac = bJ
		goto D
	}
	bL = x + bJ - 1
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	dy = dx & (int32(-1) << (uint(bK) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(dy)
	dz = *(*int32)(unsafe.Add(a, uint32(G)))
	ac = dz
D:
	bM = b - ac
	if bM != 0 {
		goto a9
	}
ba:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(b) < uint32(ae) {
		q = p
		goto c
	}
	bN = 0
	if ae == bN {
		I = bN
		goto h
	}
	if ae != 0 {
		goto bb
	}
bc:
	dB = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	aR = ad
	aS = dB & 7
	goto B
a7:
	dv = *(*int32)(unsafe.Add(a, uint32(G)+8))
	base.MemoryCopy(m, x, dv, ab)
	goto a8
a9:
	base.MemoryFill(m, x+ac, int32(0), bM)
	goto ba
bb:
	dA = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	base.MemoryCopy(m, aa, dA, ae)
	goto bc
a1:
	dD = *(*int32)(unsafe.Add(a, uint32(H)+8))
	base.MemoryCopy(m, x, dD, af)
	goto a2
a3:
	base.MemoryFill(m, x+ag, int32(0), bS)
	goto a4
a5:
	dJ = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	base.MemoryCopy(m, aa, dJ, ai)
	goto a6
aZ:
	base.MemoryFill(m, aa+I, int32(255), bW)
	goto a0
aH:
	c = f
	goto a
i:
	cb = b - L
	if cb != 0 {
		goto bd
	}
be:
	s = 1
	goto d
E:
	b9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aU == 0 {
		L = b9
		goto i
	}
	ca = l + b9 - 1
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	d6 = d5 | int32(base.Ui32(int32(255))>>(uint(8-aU)%32))
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(d6)
	d7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	L = d7
	goto i
aJ:
	dW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	K = *(*int32)(unsafe.Add(a, uint32(dW)))
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(b) < uint32(an) {
		s = r
		goto d
	}
	b3 = 0
	if an == b3 {
		ao = b3
		goto F
	}
	if an != 0 {
		goto bf
	}
bg:
	b4 = *(*int32)(unsafe.Add(a, uint32(K)))
	dY = *(*int32)(unsafe.Add(a, uint32(K)+12))
	b5 = dY & 7
	if b5 == 0 {
		ao = b4
		goto F
	}
	b6 = y + b4 - 1
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	d0 = dZ & (int32(-1) << (uint(b5) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(d0)
	d1 = *(*int32)(unsafe.Add(a, uint32(K)))
	ao = d1
F:
	b7 = b - ao
	if b7 != 0 {
		goto bh
	}
bi:
	d2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(b) < uint32(aq) {
		s = r
		goto d
	}
	b8 = 0
	if aq == b8 {
		L = b8
		goto i
	}
	if aq != 0 {
		goto bj
	}
bk:
	d4 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aT = ap
	aU = d4 & 7
	goto E
aI:
	J = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(b) < uint32(aj) {
		s = r
		goto d
	}
	bX = 0
	if aj == bX {
		ak = bX
		goto G
	}
	if aj != 0 {
		goto bl
	}
bm:
	bY = *(*int32)(unsafe.Add(a, uint32(J)))
	dQ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	bZ = dQ & 7
	if bZ == 0 {
		ak = bY
		goto G
	}
	b0 = y + bY - 1
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	dS = dR & (int32(-1) << (uint(bZ) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b0))) = uint8(dS)
	dT = *(*int32)(unsafe.Add(a, uint32(J)))
	ak = dT
G:
	b1 = b - ak
	if b1 != 0 {
		goto bn
	}
bo:
	al = *(*int32)(unsafe.Add(a, uint32(i)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(b) < uint32(am) {
		s = r
		goto d
	}
	b2 = 0
	if am == b2 {
		L = b2
		goto i
	}
	if am != 0 {
		goto bp
	}
bq:
	dV = *(*int32)(unsafe.Add(a, uint32(al)+12))
	aT = al
	aU = dV & 7
	goto E
bl:
	dP = *(*int32)(unsafe.Add(a, uint32(J)+8))
	base.MemoryCopy(m, y, dP, aj)
	goto bm
bn:
	base.MemoryFill(m, y+ak, int32(0), b1)
	goto bo
bp:
	dU = *(*int32)(unsafe.Add(a, uint32(al)+8))
	base.MemoryCopy(m, l, dU, am)
	goto bq
bf:
	dX = *(*int32)(unsafe.Add(a, uint32(K)+8))
	base.MemoryCopy(m, y, dX, an)
	goto bg
bh:
	base.MemoryFill(m, y+ao, int32(0), b7)
	goto bi
bj:
	d3 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	base.MemoryCopy(m, l, d3, aq)
	goto bk
bd:
	base.MemoryFill(m, l+L, int32(255), cb)
	goto be
aK:
	c = f
	goto a
aM:
	aY = 1
	cf = cc - aY
	if cf != 0 {
		aW = aW + aY
		aX = aX + aY
		cc = cf
		goto aL
	}
	aZ = aV
	goto w
aN:
	c = f
	goto a
aP:
	a3 = 1
	cj = cg - a3
	if cj != 0 {
		a1 = a1 + a3
		a2 = a2 + a3
		cg = cj
		goto aO
	}
	a4 = a0
	goto x
aR:
	a8 = 1
	cn = ck - a8
	if cn != 0 {
		a6 = a6 + a8
		a7 = a7 + a8
		ck = cn
		goto aQ
	}
	a9 = a5
	goto y
aU:
	be = 1
	cu = cr - be
	if cu != 0 {
		bc = bc + be
		bd = bd + be
		cr = cu
		goto aT
	}
	bf = bb
	goto A
aV:
	bg = d + -16
	bh = d + -32
	N = 0
	if b == N {
		n = N
		goto H
	}
	O = N
br:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(bg+O))))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(bh+O))))
	if ea != eb {
		n = O
		goto H
	}
	cv = O + 1
	if b != cv {
		O = cv
		goto br
	}
	n = b
H:
	P = -1
	if b == 0 {
		goto bs
	}
	j = b - 1
bt:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(bg+j))))
	if ec != 0 {
		goto bu
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(bh+j))))
	if ed != 255 {
		goto bv
	}
	cw = 1
	if 2 <= j+cw {
		j = j - cw
		goto bt
	}
	ar = -1
	as = N
s:
	if n < ar {
		z = P
		goto f
	}
	if as <= n {
		goto bw
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(bh+n))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(bg+n))))
	at = cx ^ cy
	bi = base.I32_rotl(at-1, int32(31))
	if 63 < uint32(bi) {
		z = P
		goto f
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(-9223372034707259253))>>(uint(base.I64_extend_i32_u(bi))%64)))&1 == 0 {
		z = P
		goto f
	}
	if cy&at&255 != 0 {
		z = P
		goto f
	}
	cz = 255
	if at&cx&cz != at&cz {
		z = P
		goto f
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[200]))))
	z = ee | n<<3
f:
	cA = z
bx:
	if 0 <= cA {
		c = f
		goto a
	}
	goto aW
bs:
	ar = -1
	as = N
	goto s
bu:
	ar = j
	as = j + 1
	goto s
bv:
	ar = j
	as = j + 1
	goto s
bw:
	cA = n << 3
	goto bx
aX:
	cB = -1
	goto aY
ar:
	cC = -1
	goto as
j:
	cR = b - S
	if cR != 0 {
		goto by
	}
bz:
	u = 1
	goto b
I:
	cP = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl == 0 {
		S = cP
		goto j
	}
	cQ = av + cP - 1
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	eD = eC | int32(base.Ui32(int32(255))>>(uint(8-bl)%32))
	*(*uint8)(unsafe.Add(a, uint32(cQ))) = uint8(eD)
	eE = *(*int32)(unsafe.Add(a, uint32(bk)))
	S = eE
	goto j
au:
	et = *(*int32)(unsafe.Add(a, uint32(g)+4))
	R = *(*int32)(unsafe.Add(a, uint32(et)))
	aA = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(b) < uint32(aA) {
		u = t
		goto b
	}
	cJ = 0
	if aA == cJ {
		aB = cJ
		goto J
	}
	if aA != 0 {
		goto bA
	}
bB:
	cK = *(*int32)(unsafe.Add(a, uint32(R)))
	ev = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cL = ev & 7
	if cL == 0 {
		aB = cK
		goto J
	}
	cM = A + cK - 1
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	ex = ew & (int32(-1) << (uint(cL) % 32))
	*(*uint8)(unsafe.Add(a, uint32(cM))) = uint8(ex)
	ey = *(*int32)(unsafe.Add(a, uint32(R)))
	aB = ey
J:
	cN = b - aB
	if cN != 0 {
		goto bC
	}
bD:
	ez = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if uint32(b) < uint32(aD) {
		u = t
		goto b
	}
	cO = 0
	if aD == cO {
		S = cO
		goto j
	}
	if aD != 0 {
		goto bE
	}
bF:
	eB = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	bk = aC
	bl = eB & 7
	goto I
at:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(b) < uint32(aw) {
		u = t
		goto b
	}
	cD = 0
	if aw == cD {
		ax = cD
		goto K
	}
	if aw != 0 {
		goto bG
	}
bH:
	cE = *(*int32)(unsafe.Add(a, uint32(Q)))
	en = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	cF = en & 7
	if cF == 0 {
		ax = cE
		goto K
	}
	cG = A + cE - 1
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	ep = eo & (int32(-1) << (uint(cF) % 32))
	*(*uint8)(unsafe.Add(a, uint32(cG))) = uint8(ep)
	eq = *(*int32)(unsafe.Add(a, uint32(Q)))
	ax = eq
K:
	cH = b - ax
	if cH != 0 {
		goto bI
	}
bJ:
	ay = *(*int32)(unsafe.Add(a, uint32(g)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(b) < uint32(az) {
		u = t
		goto b
	}
	cI = 0
	if az == cI {
		S = cI
		goto j
	}
	if az != 0 {
		goto bK
	}
bL:
	es = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	bk = ay
	bl = es & 7
	goto I
bG:
	em = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	base.MemoryCopy(m, A, em, aw)
	goto bH
bI:
	base.MemoryFill(m, A+ax, int32(0), cH)
	goto bJ
bK:
	er = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	base.MemoryCopy(m, av, er, az)
	goto bL
bA:
	eu = *(*int32)(unsafe.Add(a, uint32(R)+8))
	base.MemoryCopy(m, A, eu, aA)
	goto bB
bC:
	base.MemoryFill(m, A+aB, int32(0), cN)
	goto bD
bE:
	eA = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	base.MemoryCopy(m, av, eA, aD)
	goto bF
by:
	base.MemoryFill(m, av+S, int32(255), cR)
	goto bz
aw:
	bp = 1
	cV = cS - bp
	if cV != 0 {
		bn = bn + bp
		bo = bo + bp
		cS = cV
		goto av
	}
	bq = bm
	goto u
ay:
	aE = -1
	aF = T
	goto p
aA:
	aE = k
	aF = k + 1
	goto p
aB:
	aE = k
	aF = k + 1
	goto p
aC:
	c1 = o << 3
	goto aD
ah:
	c4 = -1
	goto ai
Q:
	bu = aM
	goto R
T:
	by = 1
	da = c7 - by
	if da != 0 {
		bw = bw + by
		bx = bx + by
		c7 = da
		goto S
	}
	aO = bv
	goto t
U:
	db = aO
	goto V
}
func Fn16629(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, T, a0, U, a1, V, a2, a3, W, a4, a5, a6, X, a7, Y, d int32
	var e, p, b, A, v, a8, a9, ba, c, B, j, w, bb, bc, bd, f int32
	var be, Z, aa, bf, bg, q, r, bh, ab, ac, bi, bj, l, u, bk, ad int32
	var C, bl, ae, af, ag, ah, bm, ai, D, bn, aj, ak, al, am, bo, an int32
	var E, bp, ao, ap, aq, ar, bq, as, F, br, at, au, av, aw, bs, bt int32
	var ax, bu, ay, bv, k, bw, bx, by, bz, G, bA, bB, az, bC, s, bD int32
	var bE, bF, aA, bG, bH, aB, H, bI, aC, aD, aE, aF, bJ, x, bK, bL int32
	var bM, bN, bO, aG, aH, bP, bQ, aI, bR, n, y, bS, aJ, aK, aL, aM int32
	var aN, bT, I, aO, bU, aP, J, K, aQ, bV, aR, L, N, z, bW, bX int32
	var bY, t, bZ, aS, aT, aU, b0, aV, O, b1, aW, aX, aY, aZ, b2, b3 int32
	var P, Q, R, g, h, i, b4, b5, S int32
	o = 0
	T = 1
	if l0 == o {
		S = T
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch a0 {
	case 0:
		S = T
		goto c
	case 1:
		goto p
	default:
	}
q:
	Fn14959(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn14960(m, 8985825, 368, 8773854)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	W = 0
	Fn14961(m, 34, 116, W, W)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	return 0
c:
	return S
r:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn16464(m, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if X == 0 {
		goto s
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = a7
t:
	if 2 <= Y {
		goto u
	}
	J = o
	K = o
v:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aQ == 0 {
		goto w
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = bV
x:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = aR - 1
	z = 0
	if L == z {
		t = z
		goto d
	}
	if N < 0 {
		t = z
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(L)))
	if bW <= N {
		t = z
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+N<<2)))
	t = bY
d:
	if t == 0 {
		goto h
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if bZ != 1 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	aV = 256
	O = b0 & aV
	b1 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if O != b1&aV {
		goto y
	}
	aX = Fn14088(m, aT, aU)
	a = m.M
	if O != 0 {
		goto z
	}
	aY = aX
A:
	aZ = aY
B:
	if 0 < aZ {
		P = J
		Q = 0
		R = K
		goto i
	}
h:
	b2 = Fn16628(m, l0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	P = J
	Q = b2
	R = K
i:
	g = Q
	h = R
	i = P
b:
	Fn14084(m, i)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn14339(m, h)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	S = g
	goto c
p:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if U == 0 {
		goto C
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(U)))
	V = a1
D:
	if V != 0 {
		goto r
	}
	goto q
C:
	V = -1
	goto D
a:
	return 0
s:
	Y = -1
	goto t
u:
	d = 0
	e = o
	p = o
	b = o
E:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = 0
	if A == v {
		c = v
		goto e
	}
	if p < 0 {
		c = v
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if a8 <= p {
		c = v
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+p<<2)))
	c = ba
e:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = p + 1
	w = 0
	if B == w {
		f = w
		goto f
	}
	if j < 0 {
		f = w
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if bb <= j {
		f = w
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+j<<2)))
	f = bd
f:
	if c == 0 {
		g = d
		h = e
		i = b
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	switch be {
	case 0:
		goto F
	case 1:
		goto G
	default:
		g = d
		h = e
		i = b
		goto b
	}
H:
	J = s
	K = k
	goto v
j:
	if f == 0 {
		g = d
		h = e
		i = b
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	switch bh {
	case 0:
		goto I
	case 1:
		goto J
	default:
		g = d
		h = e
		i = b
		goto b
	}
G:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(aa)))
	q = bf
	r = bg
	goto j
F:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = Z
	r = Z
	goto j
k:
	bk = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ad = 256
	C = bk & ad
	bl = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if C != bl&ad {
		goto K
	}
	af = Fn14088(m, r, l)
	a = m.M
	if C != 0 {
		goto L
	}
	ag = af
M:
	ah = ag
N:
	if 0 < ah {
		g = d
		h = e
		i = b
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ai = 256
	D = bm & ai
	bn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if D != bn&ai {
		goto O
	}
	ak = Fn14088(m, r, q)
	a = m.M
	if D != 0 {
		goto P
	}
	al = ak
Q:
	am = al
R:
	if 0 < am {
		g = d
		h = e
		i = b
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l)+4))
	an = 256
	E = bo & an
	bp = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if E != bp&an {
		goto S
	}
	ap = Fn14088(m, l, u)
	a = m.M
	if E != 0 {
		goto T
	}
	aq = ap
U:
	ar = aq
V:
	if 0 < ar {
		g = d
		h = e
		i = b
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	as = 256
	F = bq & as
	br = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if F != br&as {
		goto W
	}
	au = Fn14088(m, q, l)
	a = m.M
	if F != 0 {
		goto X
	}
	av = au
Y:
	aw = av
Z:
	if 0 <= aw {
		goto aa
	}
	if e != 0 {
		k = e
		goto l
	}
	ay = Fn14340(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if ay != 0 {
		k = ay
		goto l
	}
	G = 0
m:
	Fn14959(m)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn14960(m, 8985825, 414, 8773854)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	az = 0
	Fn14961(m, 34, 524291, az, az)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	g = d
	h = G
	i = b
	goto b
J:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(ac)))
	l = bj
	u = bi
	goto k
I:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = ab
	u = ab
	goto k
K:
	if C != 0 {
		goto ab
	}
	ae = 1
ac:
	ah = ae
	goto N
ab:
	ae = -1
	goto ac
L:
	ag = 0 - af
	goto M
O:
	if D != 0 {
		goto ad
	}
	aj = 1
ae:
	am = aj
	goto R
ad:
	aj = -1
	goto ae
P:
	al = 0 - ak
	goto Q
S:
	if E != 0 {
		goto af
	}
	ao = 1
ag:
	ar = ao
	goto V
af:
	ao = -1
	goto ag
T:
	aq = 0 - ap
	goto U
W:
	if F != 0 {
		goto ah
	}
	at = 1
ai:
	aw = at
	goto Z
ah:
	at = -1
	goto ai
X:
	av = 0 - au
	goto Y
aa:
	Fn14959(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn14960(m, 8985825, 406, 8773854)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ax = 0
	Fn14961(m, 34, 116, ax, ax)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	g = d
	h = e
	i = b
	goto b
aj:
	s = Fn14034(m, k, b)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if s == 0 {
		goto ak
	}
	bH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aB = 256
	H = bH & aB
	bI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if H != bI&aB {
		goto al
	}
	aD = Fn14088(m, s, l)
	a = m.M
	if H != 0 {
		goto am
	}
	aE = aD
an:
	aF = aE
ao:
	if aF != 0 {
		goto ap
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	switch bJ {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	}
as:
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	switch bP {
	case 0:
		aI = f
		goto n
	case 1:
		goto at
	default:
	}
au:
	Fn14126(m, f, 23554488)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n == 0 {
		goto g
	}
	if j < 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if y <= j {
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aJ = bS + j<<2
	if y-1 != j {
		goto av
	}
	aM = y
	aN = j
aw:
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	bT = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = base.B2i32(bT != 0) | base.B2i32(aM < 3)
g:
	I = p
ax:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aO == 0 {
		goto ay
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = bU
az:
	if I < aP-1 {
		e = k
		p = I
		b = s
		goto E
	}
	goto H
l:
	bw = Fn14035(m, q, k)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		G = k
		goto m
	}
	by = Fn14429(m, k, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		goto aj
	}
	G = k
	goto m
ak:
	Fn14959(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn14960(m, 8985825, 420, 8773854)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aA = 0
	Fn14961(m, 34, 524301, aA, aA)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	g = d
	h = k
	i = b
	goto b
al:
	if H != 0 {
		goto aA
	}
	aC = 1
aB:
	aF = aC
	goto ao
aA:
	aC = -1
	goto aB
am:
	aE = 0 - aD
	goto an
ap:
	I = j
	goto ax
o:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aH
	goto as
ar:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	Fn14084(m, bM)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = bO
	aH = u
	goto o
aq:
	x = Fn15838(m, 8, 8985825, 431)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if x == 0 {
		P = s
		Q = d
		R = k
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(x))) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	aG = c
	aH = x
	goto o
n:
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = 0
	goto au
at:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aI = bQ
	goto n
av:
	aK = (y + (j ^ -1)) << 2
	if aK != 0 {
		goto aC
	}
aD:
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	aM = aL
	aN = aL - 1
	goto aw
aC:
	base.MemoryCopy(m, aJ, aJ+4, aK)
	goto aD
ay:
	aP = -1
	goto az
w:
	aR = -1
	goto x
y:
	if O != 0 {
		goto aE
	}
	aW = 1
aF:
	aZ = aW
	goto B
aE:
	aW = -1
	goto aF
z:
	aY = 0 - aX
	goto A
}
func Fn17919(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, L, N, o, O, p, P, Q, R, i, S, T, j, U, u, V int32
	var W, v, e, X, w, Y, f, x, Z, q, r, s, h, t, aa, y int32
	var z, ab, A, B, C, D, E, F, ac, G, ad, ae, k, af, b, H int32
	var I, J, ag, ah, ai, aj, l, ak, al, am, an, n, ao, K, ap, g int32
	var c, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int64
	d = 0
	if l2 == d {
		g = d
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if L != 0 {
		g = d
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if N != 0 {
		g = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	O = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if l1 != O {
		g = d
		goto b
	}
	p = Fn15015(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if p == 0 {
		g = d
		goto b
	}
	Fn17908(m, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)+16))
	i = Fn15838(m, R, 8980122, 1895)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)+8))
	j = Fn15838(m, T, 8980122, 1896)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if j != 0 {
		goto e
	}
	u = 0
f:
	if u == 0 {
		goto g
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = l2 + 88
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = l2 + 56
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+40))
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+112)) = c
	w = X << 9
	*(*int32)(unsafe.Add(a, uint32(l2)+44)) = j + w
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = w + i
	Y = m.G0
	f = Y - 32
	m.G0 = f
	x = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if v < x {
		goto h
	}
i:
	F = 0
	ac = *(*int32)(unsafe.Add(a, uint32(e)+24))
	G = l0 + ac
	ad = Fn17917(m, G, p, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		n = F
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	aq = *(*int64)(unsafe.Add(a, uint32(k)))
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = G + af
	ar = *(*int64)(unsafe.Add(a, uint32(b)))
	H = 8
	as = *(*int64)(unsafe.Add(a, uint32(k+H)))
	at = *(*int64)(unsafe.Add(a, uint32(b+H)))
	I = 16
	au = *(*int64)(unsafe.Add(a, uint32(k+I)))
	av = *(*int64)(unsafe.Add(a, uint32(b+I)))
	J = 24
	aw = *(*int64)(unsafe.Add(a, uint32(k+J)))
	ax = *(*int64)(unsafe.Add(a, uint32(b+J)))
	if aq^ar|(as^at)|(au^av|(aw^ax)) != 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l))) = aB
	n = 1
c:
	m.G0 = f + 32
	if n != 0 {
		K = 1
		goto k
	}
l:
	Fn17908(m, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	K = 0
k:
	Fn15016(m, p)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	g = K
b:
	return g
a:
	return 0
e:
	u = i
	goto f
g:
	Fn15841(m, i, 8980122, 1587)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15841(m, j, 8980122, 1588)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto l
d:
	Fn14959(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn14960(m, 8980122, 1339, 8405341)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = am
	Fn14961(m, 57, 158, 8584283, f+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	n = 0
	goto c
h:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	q = l0
	r = x
	s = Z
m:
	h = q
	t = 0
n:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	y = t + s
	z = 2
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(h+z))))
	A = 4
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	C = ab<<(uint(A)%32) | int32(uint32(B)>>(uint(A)%32))
	*(*uint16)(unsafe.Add(a, uint32(y+z))) = uint16(C)
	D = aa | B<<8&3840
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(D)
	if 3328 < uint32(D) {
		goto d
	}
	if 3328 < uint32(C) {
		goto d
	}
	E = t + 4
	if E != 512 {
		h = h + 3
		t = E
		goto n
	}
	if 1 < r {
		q = q + 384
		r = r - 1
		s = s + 512
		goto m
	}
	goto i
j:
	Fn14959(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn14960(m, 8980122, 1352, 8405341)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	Fn14961(m, 57, 158, 8742105, f)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	n = F
	goto c
}
func Fn19229(m *base.Module, l0 int32) int32 {
	a := m.M
	var S, c, v, T, d, n, w, U, V, W, x, X, Y, y, Z, aa int32
	var ab, o, ac, ad, ae, af, z, A, B, C, g, D, ag, ah, p, E int32
	var F, ai, aj, ak, G, q, H, al, h, i, b, I, am, an, ao, ap int32
	var aq, r, ar, as, at, au, J, s, e, av, aw, f, K, ax, ay, k int32
	var l, az, L, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, j, N, aK int32
	var aL, aM, O, t, P, aN, aO, aP, Q, R, u int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	_, _, _, _ = V, ac, aF, aJ
	S = m.G0
	c = S - 288
	m.G0 = c
	v = Fn16307(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if v == 0 {
		goto d
	}
	d = v
	n = 3
k:
	if n <= 0 {
		goto d
	}
	w = Fn16310(m, l0, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn14963(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[201]))
	if x == 0 {
		goto l
	}
	aa = m.T0[x].(func(*base.Module, int32) int32)(m, 8400428)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	o = aa
m:
	ac = Fn14964(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if o != 0 {
		goto n
	}
	if 256 < uint32(d) {
		A = 29
		goto f
	}
	z = Fn27721(m, w, d)
	a = m.M
	if z != 0 {
		A = z
		goto f
	}
	B = 0
o:
	C = B
p:
	if C != 0 {
		goto q
	}
	g = d
r:
	if 0 < g {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, _consts[53]))
	if ah != 27 {
		goto d
	}
	p = d
	E = n - 1
t:
	if p != 0 {
		d = p
		n = E
		goto k
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(ai) <= uint32(F) {
		goto u
	}
	q = 0
v:
	if q != 0 {
		u = q
		goto g
	}
	H = Fn16307(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if H == 0 {
		goto h
	}
	h = H
	i = 0
w:
	b = i * 40
	I = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[202])))
	if I == -1 {
		goto c
	}
	am = Fn12035(m, I, c+144)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == -1 {
		goto c
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	aR = *(*int64)(unsafe.Add(a, uint32(c)+144))
	if aQ != aR {
		goto c
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	aT = *(*int64)(unsafe.Add(a, uint32(c)+152))
	if aS != aT {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+168))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	if 512 <= uint32(ao^ap) {
		goto c
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	aV = *(*int64)(unsafe.Add(a, uint32(c)+184))
	if aU == aV {
		goto x
	}
c:
	aq = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[207])))
	r = Fn12033(m, aq, 67108864, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = r
	if r == -1 {
		j = h
		goto e
	}
	as = Fn12035(m, r, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == -1 {
		goto y
	}
	aW = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = aX
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = au
	aY = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = aY
x:
	J = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[202])))
	if J == -1 {
		j = h
		goto e
	}
	s = 2
	e = h
z:
	av = Fn16310(m, l0, e)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	f = Fn12017(m, J, av, e)
	a = m.M
	if 0 < f {
		goto A
	}
	if f == 0 {
		k = s
		l = e
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, _consts[53]))
	if ay != 27 {
		goto j
	}
	k = s
	l = e
i:
	if l != 0 {
		goto B
	}
C:
	if f < 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, _consts[208]))
	if az != 0 {
		goto D
	}
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[202])))
	if L == -1 {
		goto b
	}
	aA = Fn12035(m, L, c+144)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == -1 {
		goto b
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+144))
	if aZ != a0 {
		goto b
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	a2 = *(*int64)(unsafe.Add(a, uint32(c)+152))
	if a1 != a2 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+168))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	if 512 <= uint32(aC^aD) {
		goto b
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+184))
	if a3 != a4 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[202])))
	aF = Fn12021(m, aE)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = -1
D:
	aG = Fn16307(m, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	j = aG
e:
	if j == 0 {
		goto h
	}
	if uint32(i) < 3 {
		h = j
		i = i + 1
		goto w
	}
h:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(aK) <= uint32(N) {
		goto E
	}
	t = 0
F:
	if t != 0 {
		u = t
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(aN) <= uint32(P) {
		goto G
	}
	R = 0
H:
	u = R
g:
	m.G0 = c + 288
	return u
a:
	return 0
l:
	Fn14959(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn14960(m, 8987018, 325, 8624616)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = 0
	Fn14961(m, 37, 108, y, y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	o = 0
	goto m
n:
	ae = m.T0[o].(func(*base.Module, int32, int32) int32)(m, w, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	C = ae
	goto p
f:
	*(*int32)(unsafe.Add(a, _consts[53])) = A
	B = -1
	goto o
q:
	g = -1
	goto r
s:
	D = 3
	Fn16311(m, l0, g, g<<(uint(D)%32))
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	p = d - g
	E = D
	goto t
u:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(ak) <= uint32(aj) {
		goto I
	}
	G = 0
J:
	q = G
	goto v
I:
	G = F
	goto J
y:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[202])))
	aJ = Fn12021(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = -1
	j = h
	goto e
A:
	K = 3
	Fn16311(m, l0, f, f<<(uint(K)%32))
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	k = K
	l = e - f
	goto i
B:
	if 0 < k {
		s = k - 1
		e = l
		goto z
	}
	goto C
E:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(aM) <= uint32(aL) {
		goto K
	}
	O = 0
L:
	t = O
	goto F
K:
	O = N
	goto L
G:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(aP) <= uint32(aO) {
		goto M
	}
	Q = 0
N:
	R = Q
	goto H
M:
	Q = P
	goto N
}
func Fn20272(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, b, j, s, e, F, g, G, H, I, J, t, k, l, K, f int32
	var L, h, N, O, P, Q, u, n, v, o, R, w, S, p, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, x, ae, y, af, ag, z, ah int32
	var ai, aj, A, ak, i, al, am, an, B, ao, d, q, ap, aq, ar, as int32
	var at, au, C, av, aw, ax, r, ay, D, az, aA, aB, c int32
	_, _ = X, Z
	E = m.G0
	b = E - 32
	m.G0 = b
	j = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	if 0 <= j {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if o == 0 {
		goto f
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 3 <= uint32(w) {
		goto g
	}
	y = o
h:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	z = Fn20295(m, af, y, l0+116, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if z != 0 {
		goto i
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(aj)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(ak)
	i = A
j:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if al != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 78835
	*(*int32)(unsafe.Add(a, uint32(b))) = 8645452
	B = 11
	Fn19851(m, B, 9005116, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	c = B
b:
	m.G0 = b + 32
	return c
c:
	c = 16
	goto b
d:
	q = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(q)
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(q)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	aq = ap & 241
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aq)
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	if ar != 0 {
		goto m
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if at == 0 {
		goto n
	}
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aB)
	goto c
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if j == 0 {
		i = s
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(s)+72))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if F&32 != 0 {
		goto o
	}
	Fn19910(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	t = J
p:
	k = t - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(k)
	if k&255 != 0 {
		goto q
	}
r:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = v
	d = v
	goto d
o:
	g = *(*int32)(unsafe.Add(a, uint32(e)+20))
	G = *(*int32)(unsafe.Add(a, uint32(g)+144))
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = G
	H = *(*int32)(unsafe.Add(a, uint32(g)+128))
	*(*int32)(unsafe.Add(a, uint32(g)+128)) = H - 1
	t = j
	goto p
a:
	return 0
q:
	l = k
s:
	K = *(*int32)(unsafe.Add(a, uint32(l0+120+base.I32_extend8_s(l)<<2)))
	f = *(*int32)(unsafe.Add(a, uint32(K)+72))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if L&32 != 0 {
		goto t
	}
	Fn19910(m, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	u = Q
u:
	n = u - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(n)
	if n&255 != 0 {
		l = n
		goto s
	}
	goto r
t:
	h = *(*int32)(unsafe.Add(a, uint32(f)+20))
	N = *(*int32)(unsafe.Add(a, uint32(h)+144))
	*(*int32)(unsafe.Add(a, uint32(h)+144)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = N
	O = *(*int32)(unsafe.Add(a, uint32(h)+128))
	*(*int32)(unsafe.Add(a, uint32(h)+128)) = O - 1
	u = l
	goto u
f:
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(R)
	goto c
g:
	if w == 4 {
		goto v
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p != 0 {
		goto w
	}
	x = o
x:
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	y = x
	goto h
v:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = S
	goto b
w:
	T = *(*int32)(unsafe.Add(a, _consts[209]))
	if T != 0 {
		goto y
	}
z:
	ab = *(*int32)(unsafe.Add(a, _consts[210]))
	m.T0[ab].(func(*base.Module, int32))(m, p)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	x = ad
	goto x
y:
	U = *(*int32)(unsafe.Add(a, _consts[211]))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 25702016
	Y = *(*int32)(unsafe.Add(a, _consts[212]))
	*(*int32)(unsafe.Add(a, _consts[212])) = Y - V
	Z = 25702052
	aa = *(*int32)(unsafe.Add(a, _consts[213]))
	*(*int32)(unsafe.Add(a, _consts[213])) = aa - 1
	goto z
i:
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ai)
	c = z
	goto b
k:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if am == base.B2i32(an == 0) {
		d = i
		goto d
	}
	goto l
m:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(as)
	c = q
	goto b
n:
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if au != 1 {
		goto A
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	r = *(*int32)(unsafe.Add(a, uint32(aw+ax)+8))
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ay)
	D = 8
	az = Fn20288(m, l0, int32(uint32((r^base.I32_rotr(r, int32(16)))&-16711936)>>(uint(D)%32))^base.I32_rotr(r, D))
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	c = az
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78847
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8645452
	C = 11
	Fn19851(m, C, 9005116, b+16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	c = C
	goto b
}
func Fn20481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, R, j, d, S, T, U, k, l, n, o, p, F, V, W, G int32
	var X, e, q, r, s, t, u, v, w, h, i, Y, f, g, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, H, x, y, z, I, A, J, B, C int32
	var D, K, ai, aj, L, N, O, E, ak, al, P, am, b int32
	var Q int64
	c = 0
	R = m.G0
	j = R - 16
	m.G0 = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int64)(unsafe.Add(a, uint32(d)+32))
	if Q&268435457 == 1 {
		b = c
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+182)))
	if S&6 != 0 {
		b = c
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, _consts[214])))
	if T == 0 {
		b = c
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+181)))
	if U != 0 {
		goto j
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if X == 0 {
		goto k
	}
l:
	if Q&268435456 == 0 {
		b = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+404))
	if ab != 0 {
		b = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+200))
	if ac != 0 {
		b = c
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+384))
	if 0 < ad {
		goto m
	}
n:
	af = Fn20487(m, d, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto e
	}
	if af == 0 {
		b = c
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(j))) = l1
	Fn19917(m, l0, 8573554, j)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto e
	}
o:
	b = 1
a:
	m.G0 = j + 16
	return b
c:
	Fn19917(m, l0, 9355702, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto e
	}
	goto o
h:
	H = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if H == 0 {
		goto c
	}
	x = l1
	y = H
p:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if z == I {
		goto q
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[215]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[215]))))
	if ak != al {
		goto c
	}
r:
	P = 1
	x = x + P
	y = y + P
	goto p
j:
	k = *(*int32)(unsafe.Add(a, uint32(d)+184))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l2 == 0 {
		goto s
	}
	if l == 0 {
		goto c
	}
	n = l2
	o = l
t:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if p == F {
		goto u
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[215]))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[215]))))
	if V != W {
		goto c
	}
v:
	G = 1
	n = n + G
	o = o + G
	goto t
s:
	if l == 0 {
		goto h
	}
	goto c
u:
	if p != 0 {
		goto v
	}
	goto h
k:
	e = 0
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if q == e {
		goto w
	}
	if q&223 != 83 {
		goto x
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if r == 0 {
		goto y
	}
	if r&223 != 81 {
		goto z
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if s == 0 {
		goto A
	}
	if s&223 != 76 {
		goto B
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if t == 0 {
		goto C
	}
	if t&223 != 73 {
		goto D
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if u == 0 {
		goto E
	}
	if u&223 != 84 {
		goto F
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if v == 0 {
		goto G
	}
	if v&223 != 69 {
		goto H
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if w == 0 {
		goto I
	}
	if w == 95 {
		goto g
	}
	h = w + 23762144
	i = 9004821
d:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = Y
	g = i
b:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[215]))))
	if f == aa {
		goto g
	}
	goto l
w:
	f = e
	g = 9004815
	goto b
x:
	h = q + 23762144
	i = 9004815
	goto d
y:
	f = e
	g = 9004816
	goto b
z:
	h = r + 23762144
	i = 9004816
	goto d
A:
	f = e
	g = 9004817
	goto b
B:
	h = s + 23762144
	i = 9004817
	goto d
C:
	f = e
	g = 9004818
	goto b
D:
	h = t + 23762144
	i = 9004818
	goto d
E:
	f = e
	g = 9004819
	goto b
F:
	h = u + 23762144
	i = 9004819
	goto d
G:
	f = e
	g = 9004820
	goto b
H:
	h = v + 23762144
	i = 9004820
	goto d
I:
	f = e
	g = 9004821
	goto b
m:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+408))
	if ae == 0 {
		b = c
		goto a
	}
	goto n
e:
	return 0
q:
	if z != 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l3 == 0 {
		goto J
	}
	if A == 0 {
		goto K
	}
	B = l3
	C = A
L:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if D == K {
		goto M
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[215]))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[215]))))
	L = ai - aj
	if L != 0 {
		O = L
		goto i
	}
N:
	N = 1
	B = B + N
	C = C + N
	goto L
f:
	if E != 0 {
		goto c
	}
	b = c
	goto a
i:
	E = O
	goto f
J:
	if A != 0 {
		goto O
	}
	J = 0
P:
	O = J
	goto i
O:
	J = -1
	goto P
K:
	E = 1
	goto f
M:
	if D != 0 {
		goto N
	}
	E = 0
	goto f
}
func Fn20621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, g, c, R, u, S, T, U, V, W, X, Y, Z, aa, ab, v int32
	var ac, ad, ae, h, af, ag, ah, ai, aj, k, ak, al, am, l, an, ao int32
	var ap, aq, n, b, ar, as, w, x, y, o, p, q, at, au, z, A int32
	var r, s, i, av, aw, d, ax, B, C, D, t, ay, az, E, F, G int32
	var aA, H, aB, aC, j, aD, I, e, aE int32
	var J, K, L, N, f, O, P int64
	_ = al
	Q = l1
	g = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if R != 0 {
		e = g
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if u != 0 {
		goto h
	}
	if c == 0 {
		goto i
	}
e:
	Y = Fn19876(m, c, 44)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	n = Y
j:
	if n == 0 {
		e = g
		goto b
	}
	b = n
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	ar = Fn20622(m, c, l2, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	w = 1
	x = l4 - l3 + w
	y = l3 - w
k:
	o = 1
	p = x - o
	q = y + o
	at = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[216]))))
	if au&o != 0 {
		x = p
		y = q
		goto k
	}
	z = 1
	A = p + z
	r = l4 - z
	O = base.I64_extend_i32_s(p) + 2
l:
	P = O - 1
	s = 1
	i = A - s
	av = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[216]))))
	if aw&s != 0 {
		A = i
		r = r - s
		O = P
		goto l
	}
	d = Fn19876(m, c, P)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	if i != 0 {
		goto m
	}
n:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(i+d))) = uint8(B)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if C == B {
		goto g
	}
	D = C
	t = d
o:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(D&255)+uint32(_consts[216]))))
	if ay&1 != 0 {
		goto p
	}
q:
	E = t + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if F != 0 {
		D = F
		t = E
		goto o
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if G == 0 {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if uint32(aA) < 2 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if H == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(G)+8))
	j = H
r:
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if aB == aD {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if I != 0 {
		j = I
		goto r
	}
c:
	e = b
b:
	Fn20319(m, c, l2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	return e
i:
	aa = *(*int32)(unsafe.Add(a, _consts[209]))
	if aa != 0 {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, _consts[217]))
	ap = m.T0[ao].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	n = ap
	goto j
h:
	S = *(*int32)(unsafe.Add(a, uint32(u)+20))
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+28))
	if S == U {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	if V == 0 {
		goto e
	}
	Fn19917(m, l0, 8520082, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn20319(m, c, l2)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		return 0
	}
a:
	return 0
t:
	ab = *(*int32)(unsafe.Add(a, _consts[218]))
	v = m.T0[ab].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[219]))
	if uint32(ad) <= 43 {
		goto u
	}
v:
	J = *(*int64)(unsafe.Add(a, _consts[220]))
	if J <= 0 {
		goto d
	}
	K = base.I64_extend_i32_s(v)
	L = int64(*(*uint32)(unsafe.Add(a, _consts[212])))
	if J-K <= L {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[221])) = 0
d:
	ae = *(*int32)(unsafe.Add(a, _consts[217]))
	h = m.T0[ae].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if h == 0 {
		e = g
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[211]))
	ah = m.T0[ag].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[212]))
	k = ah + aj
	*(*int32)(unsafe.Add(a, _consts[212])) = k
	ak = *(*int32)(unsafe.Add(a, _consts[222]))
	if uint32(ak) < uint32(k) {
		goto x
	}
y:
	al = 25702052
	am = *(*int32)(unsafe.Add(a, _consts[213]))
	l = am + 1
	*(*int32)(unsafe.Add(a, _consts[213])) = l
	an = *(*int32)(unsafe.Add(a, _consts[223]))
	if uint32(l) <= uint32(an) {
		b = h
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[223])) = l
	b = h
	goto f
u:
	*(*int32)(unsafe.Add(a, _consts[219])) = 44
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[221])) = 1
	N = *(*int64)(unsafe.Add(a, _consts[224]))
	if N == 0 {
		goto d
	}
	if L < N-K {
		goto d
	}
	e = g
	goto b
x:
	*(*int32)(unsafe.Add(a, _consts[222])) = k
	goto y
m:
	base.MemoryCopy(m, d, q, i)
	goto n
p:
	az = 32
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(az)
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	goto c
}
func Fn20649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, F, b, i, r, s, G, H, d, I, J, K, L, t, N, O int32
	var j, P, u, v, Q, w, R, g, S, T, U, V, x, k, l, n int32
	var y, W, X, Y, z, A, h, e, o, Z, B, C, D, aa, p, ab int32
	var ac, ad, ae, af, E, q, ag, ah int32
	var c int64
	_ = ae
	f = 0
	F = m.G0
	b = F - 176
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if r != 0 {
		goto f
	}
	d = f
g:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if I != 0 {
		goto b
	}
	J = 44
	*(*uint8)(unsafe.Add(a, uint32(b)+120)) = uint8(J)
	K = 58
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(K)
	L = 56
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	N = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int32)(unsafe.Add(a, uint32(t)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b - -64
	if j == 176 {
		goto h
	}
	u = j
i:
	v = u & 255
	if v != 177 {
		goto j
	}
	w = d
k:
	R = *(*int32)(unsafe.Add(a, uint32(w)+20))
	g = *(*int32)(unsafe.Add(a, uint32(R)))
	if g != 1 {
		goto l
	}
m:
	S = Fn20643(m, l0, d, b+4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = S
c:
	e = d
n:
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o&532480 != 0 {
		goto o
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	p = aa
p:
	if p&255 == 176 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = h
	ab = 176
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o & -8193
d:
	if l3 != 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad | 1
	ae = Fn20600(m, l0, b+120, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
r:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if E == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(q) {
		goto b
	}
	ag = q + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(l0+q<<2)+136)) = E
b:
	if d != 0 {
		goto s
	}
e:
	m.G0 = b + 176
	return
f:
	s = 0
	G = Fn20498(m, i, r, s, s)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		d = G
		goto g
	}
a:
	return
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if j == 139 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = x + g
	k = x + 1
	if g <= 0 {
		h = k
		goto c
	}
	l = 8
	n = k
	y = g
u:
	W = *(*int32)(unsafe.Add(a, uint32(d)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W+l)))
	Fn20599(m, l0, X, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = 1
	A = y - z
	if A != 0 {
		l = l + 16
		n = n + z
		y = A
		goto u
	}
	h = k
	goto c
h:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	u = P
	goto i
j:
	if v != 139 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	w = Q
	goto k
t:
	U = Fn20642(m, l0, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	h = U
	goto c
o:
	if o&524288 != 0 {
		goto v
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if B != 114 {
		p = B
		goto p
	}
	C = e + 12
w:
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D != 0 {
		e = D
		goto n
	}
	goto d
v:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	C = Z + 8
	goto w
q:
	m.T0[l3].(func(*base.Module, int32, int32, int32, int32))(m, l0, b+120, l2, l4)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto r
s:
	Fn19857(m, i, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn21151(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, ac, e, ad, ae, C, af, d, ag, D, r, ah, ai, s, aj, E int32
	var F, b, c, v, G, ak, H, I, J, K, al, am, L, f, N, O int32
	var g, t, k, an, P, h, ao, l, w, x, n, Q, ap, i, R, S int32
	var o, y, T, aq, ar, z, A, as, U, V, B, j, W, X, at, au int32
	var av, aw, Y, p, q, ax, Z int32
	var aa, ay, az, aA, aB, aC, aD, ab int64
	u = 0
	ac = m.G0
	e = ac - 16
	m.G0 = e
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if C != 0 {
		goto i
	}
	d = 0
j:
	ag = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if D == 0 {
		goto k
	}
	b = D
l:
	if d <= 0 {
		goto m
	}
	c = b + 8
	v = 0
n:
	G = Fn21162(m, l0, v, e+12, e+8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if G != 0 {
		Y = G
		goto d
	}
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = aa
	H = 8
	I = c + H
	*(*int64)(unsafe.Add(a, uint32(I))) = aa
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c-4))) = J
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c-H))) = K
	al = Fn21091(m, K, J, c, I)
	a = m.M
	if al != 0 {
		goto o
	}
p:
	L = v + 1
	if L < d {
		c = c + 24
		v = L
		goto n
	}
	f = u
e:
	N = -1
	O = 0
	if d != 1 {
		goto q
	}
	x = O
	n = N
r:
	Q = b + x*24
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+13)))
	if ap != 0 {
		i = n
		goto c
	}
	if 0 <= n {
		goto s
	}
t:
	i = x
c:
	R = 0
	if i < R {
		p = R
		q = f
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	o = f + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if y <= o {
		goto u
	}
	U = S
v:
	V = 12
	B = U + o*V
	*(*int32)(unsafe.Add(a, uint32(B-V))) = i
	j = b + i*24
	ab = *(*int64)(unsafe.Add(a, uint32(j)+16))
	W = 2147483647
	*(*int32)(unsafe.Add(a, uint32(B-4))) = base.I32_wrap_i64(ab) & W
	X = base.I32_wrap_i64(int64(uint64(ab)>>32)) & W
	*(*int32)(unsafe.Add(a, uint32(B-8))) = X
	if ag <= X {
		goto w
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	au = *(*int32)(unsafe.Add(a, uint32(j)+4))
	av = Fn21091(m, at, au, j+8, j+16)
	a = m.M
	if av == 0 {
		f = o
		goto e
	}
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+13)) = uint8(aw)
	f = o
	goto e
i:
	af = *(*int32)(unsafe.Add(a, uint32(C)+16))
	d = af
	goto j
f:
	m.G0 = e + 16
	return Z
k:
	r = d * 24
	ah = Fn19861(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto x
	}
y:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = E
	if r != 0 {
		goto z
	}
	F = E
A:
	Z = F
	goto f
B:
	if r != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = s
	b = s
	goto l
a:
	return 0
x:
	s = Fn19863(m, base.I64_extend_i32_u(r))
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if s != 0 {
		goto B
	}
	goto y
z:
	F = 7
	goto A
C:
	base.MemoryFill(m, s, int32(0), r)
	goto D
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = q
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ax & -9
	Z = p
	goto f
d:
	p = Y
	q = u
	goto b
m:
	Y = u
	goto d
o:
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(c+5))) = uint8(am)
	goto p
q:
	g = b + 40
	t = O
	k = N
E:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g-27))))
	if an != 0 {
		h = k
		goto g
	}
	if 0 <= k {
		goto F
	}
G:
	h = t
g:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g-3))))
	if ao != 0 {
		l = h
		goto h
	}
	if 0 <= h {
		goto H
	}
I:
	l = t + 1
h:
	w = t + 2
	if d&2147483646 != w {
		g = g + 48
		t = w
		k = l
		goto E
	}
	if d&1 == 0 {
		i = l
		goto c
	}
	x = w
	n = l
	goto r
F:
	P = 24
	ay = *(*int64)(unsafe.Add(a, uint32(g-P)))
	az = *(*int64)(unsafe.Add(a, uint32(b+k*P)+16))
	if az <= ay {
		h = k
		goto g
	}
	goto G
H:
	aA = *(*int64)(unsafe.Add(a, uint32(g)))
	aB = *(*int64)(unsafe.Add(a, uint32(b+h*24)+16))
	if aB <= aA {
		l = h
		goto h
	}
	goto I
s:
	aC = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	aD = *(*int64)(unsafe.Add(a, uint32(b+n*24)+16))
	if aD <= aC {
		i = n
		goto c
	}
	goto t
u:
	T = 7
	aq = Fn19861(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		p = T
		q = f
		goto b
	}
	if y != 0 {
		goto J
	}
	z = 32
K:
	A = Fn19865(m, S, base.I64_extend_i32_u(z*12))
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if A == 0 {
		p = T
		q = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = A
	U = A
	goto v
J:
	z = y << 1
	goto K
w:
	p = 267
	q = o
	goto b
}
func Fn21229(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var I, J, q, K, r, c, s, d, e, i, L, N, O, t, P, Q int32
	var R, S, u, T, j, v, U, V, w, k, l, x, W, X, n, y int32
	var Y, Z, b, aa, z, A, ab, ac, ad, o, ae, B, af, ag, C, ah int32
	var ai, aj, D, ak, al, E, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, F, aD, G, f, aE, H, aF, aG, g int32
	var h, p, aH int32
	var aI int64
	_, _, _, _, _ = N, an, au, aw, aF
	I = m.G0
	m.G0 = I - 32
	J = m.G0
	if J < 0 {
		goto j
	}
	q = l0 + 112
	K = base.I32_rem_u_s(base.I32_wrap_i64(l1), int32(97))
	r = *(*int32)(unsafe.Add(a, uint32(q+K<<2)))
	if r != 0 {
		goto k
	}
l:
	d = l0 + 72
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if e != 0 {
		goto m
	}
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	u = Fn20044(m, Q, R, S, 8998211, l1, 0, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if u == 0 {
		goto d
	}
	j = u
o:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	if j == 1 {
		goto p
	}
	v = j
q:
	f = v
b:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	aF = Fn20067(m, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	g = H
	h = f
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	p = h
e:
	aH = m.G0
	m.G0 = aH + 32
	return p
j:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = G
	h = 0
	goto c
d:
	if l1 <= 0 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if l == k {
		n = k
		goto g
	}
	x = 0
	W = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if W == x {
		n = x
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	n = X
g:
	if w != n {
		g = k
		h = 267
		goto c
	}
	y = 7
	Y = Fn19861(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		f = y
		goto b
	}
	b = Fn19863(m, base.I64_extend_i32_u(w+32))
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if b == 0 {
		f = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l1
	A = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ab + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = Fn20069(m, ac, A, ad, z, 14042)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if l1 != 1 {
		goto h
	}
	if o != 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	C = af<<8 | ag
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = C
	if uint32(C) <= 39 {
		goto i
	}
s:
	E = 267
t:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	an = Fn20067(m, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ap - 1
	aq = *(*int32)(unsafe.Add(a, _consts[209]))
	if aq != 0 {
		goto u
	}
v:
	ay = *(*int32)(unsafe.Add(a, _consts[210]))
	m.T0[ay].(func(*base.Module, int32))(m, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	g = 0
	h = E
	goto c
w:
	if l2 != 0 {
		goto x
	}
y:
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V + 1
	G = c
	goto f
k:
	c = r
z:
	aI = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if aI == l1 {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if s != 0 {
		c = s
		goto z
	}
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	i = Fn20075(m, e, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	N = Fn20067(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = 7
	if i == t {
		p = t
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P != 0 {
		j = i
		goto o
	}
	goto n
a:
	return 0
p:
	v = 267
	goto q
x:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if l2 != U {
		p = 267
		goto e
	}
	goto y
r:
	f = 267
	goto b
A:
	if l2 != 0 {
		goto B
	}
C:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aC = base.I32_rem_u_s(aB, int32(97))
	F = q + aC<<2
	aD = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(F))) = b
	G = b
	goto f
i:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	aj = base.I32_div_s(ah-4, ai)
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(D)+3)))
	if ak<<8|al <= aj {
		goto A
	}
	goto s
h:
	if o != 0 {
		E = o
		goto t
	}
	goto i
u:
	ar = *(*int32)(unsafe.Add(a, _consts[211]))
	as = m.T0[ar].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = 25702016
	av = *(*int32)(unsafe.Add(a, _consts[212]))
	*(*int32)(unsafe.Add(a, _consts[212])) = av - as
	aw = 25702052
	ax = *(*int32)(unsafe.Add(a, _consts[213]))
	*(*int32)(unsafe.Add(a, _consts[213])) = ax - 1
	goto v
B:
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = aA + 1
	goto C
}
func Fn21679(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aM, bx, e, by, bz, bA, j, bB, bC, bD, z, bE, aN, bF, A, aO int32
	var aP, bG, i, aQ, aR, bH, aS, b, B, aT, h, aU, bI, f, aV, bJ int32
	var aW, aX, g, C, aY, D, E, F, G, aZ, bK, bL, bM, a0, H, I int32
	var l, a1, J, K, L, bN, bO, bP, n, N, a2, O, P, Q, R, a3 int32
	var bQ, bR, bS, a4, S, T, o, a5, U, V, W, bT, bU, bV, p, X int32
	var a6, Y, Z, aa, ab, a7, bW, bX, bY, a8, ac, ad, q, a9, ae, af int32
	var ag, bZ, b0, b1, r, ah, ba, ai, aj, ak, al, bb, b2, b3, b4, bc int32
	var am, an, s, bd, ao, ap, aq, b5, b6, b7, t, ar, be, as, at, au int32
	var av, bf, b8, b9, ca, bg, aw, ax, u, bh, ay, az, aA, cb, cc, cd int32
	var v, aB, bi, aC, aD, aE, aF, bj, ce, cf, cg, bk, aG, aH, w, bl int32
	var aI, aJ, aK, ch, ci, cj, x, bm, bn, k, y, bo, aL, bp, ck, bq int32
	var br, bs, bt, bu, bv, bw, c, d int32
	aM = 0
	bx = m.G0
	e = bx - 16
	m.G0 = e
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if by == 1 {
		goto t
	}
	j = l0 + 12
	bB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bB != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bE == 0 {
		b = z
		goto c
	}
w:
	aN = e + 8
	bF = *(*int32)(unsafe.Add(a, uint32(aN)))
	A = bF
x:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if base.B2i32(aO != 32)&base.B2i32(aO != 9) == 0 {
		goto y
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = bG
z:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aQ != 13 {
		goto A
	}
	aS = i + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aS
	i = aS
	goto z
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	m.G0 = e + 16
	return d
t:
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(bz)
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = bA
	d = aM
	goto a
u:
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(bD)
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if B != 0 {
		goto B
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bw
	c = b
	d = bw
	goto a
C:
	b = i + 1
	goto c
y:
	aP = A + 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP
	A = aP
	goto x
A:
	if aQ != 10 {
		b = i
		goto c
	}
	aR = i + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aR
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if bH != 0 {
		goto w
	}
	goto C
B:
	if B != 34 {
		goto D
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bm != 0 {
		goto E
	}
	bt = b + 1
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 1
	c = bt
	d = 2
	goto a
D:
	aT = B
	h = aM
G:
	switch aT & 255 {
	case 0, 9, 10, 13, 32:
		goto H
	default:
	}
	aU = 1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b+h+aU))))
	aT = bI
	h = h + aU
	goto G
H:
	f = b + h
	if l1 != 0 {
		goto I
	}
	if h != 0 {
		goto J
	}
	g = 2
K:
	switch h - 5 {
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
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 8
	c = f
	d = g
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 1
	aV = Fn22102(m, j, b, h)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto l
	}
	if aV == 27 {
		goto P
	}
	aW = 2
Q:
	if aV != 0 {
		goto R
	}
	aX = 0
S:
	c = f
	d = aX
	goto a
l:
	return 0
P:
	aW = 4
	goto Q
R:
	aX = aW
	goto S
J:
	g = 0
	goto K
M:
	aB = 8770905
	bi = 6
	if b == 0 {
		goto T
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aC == 0 {
		goto U
	}
	aD = b + 1
	aE = aB
	aF = bi
	bj = aC
V:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[225]))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+uint32(_consts[225]))))
	if ce != cg {
		goto W
	}
	bk = 1
	aG = aE + bk
	aH = aF - bk
	w = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if w == 0 {
		aI = aG
		aJ = w
		aK = aH
		goto m
	}
	bl = 1
	if aF != bl {
		aD = aD + bl
		aE = aG
		aF = aH
		bj = w
		goto V
	}
	aI = aG
	aJ = w
	aK = aH
m:
	if aK == 0 {
		goto X
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[225]))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[225]))))
	x = base.B2i32(ch == cj)
d:
	if x == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 7
	c = f
	d = g
	goto a
O:
	ar = 8877130
	be = 8
	if b == 0 {
		goto Y
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if as == 0 {
		goto Z
	}
	at = b + 1
	au = ar
	av = be
	bf = as
aa:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[225]))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[225]))))
	if b8 != ca {
		goto ab
	}
	bg = 1
	aw = au + bg
	ax = av - bg
	u = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if u == 0 {
		ay = aw
		az = u
		aA = ax
		goto n
	}
	bh = 1
	if av != bh {
		at = at + bh
		au = aw
		av = ax
		bf = u
		goto aa
	}
	ay = aw
	az = u
	aA = ax
n:
	if aA == 0 {
		goto ac
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[225]))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[225]))))
	v = base.B2i32(cb == cd)
e:
	if v == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 6
	c = f
	d = g
	goto a
L:
	ah = 8674034
	ba = 5
	if b == 0 {
		goto ad
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ai == 0 {
		goto ae
	}
	aj = b + 1
	ak = ah
	al = ba
	bb = ai
af:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[225]))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[225]))))
	if b2 != b4 {
		goto ag
	}
	bc = 1
	am = ak + bc
	an = al - bc
	s = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if s == 0 {
		ao = am
		ap = s
		aq = an
		goto o
	}
	bd = 1
	if al != bd {
		aj = aj + bd
		ak = am
		al = an
		bb = s
		goto af
	}
	ao = am
	ap = s
	aq = an
o:
	if aq == 0 {
		goto ah
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[225]))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+uint32(_consts[225]))))
	t = base.B2i32(b5 == b7)
f:
	if t == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 5
	c = f
	d = g
	goto a
N:
	C = 8818402
	aY = 7
	if b == 0 {
		goto ai
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if D == 0 {
		goto aj
	}
	E = b + 1
	F = C
	G = aY
	aZ = D
ak:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[225]))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+uint32(_consts[225]))))
	if bK != bM {
		goto al
	}
	a0 = 1
	H = F + a0
	I = G - a0
	l = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if l == 0 {
		J = H
		K = l
		L = I
		goto p
	}
	a1 = 1
	if G != a1 {
		E = E + a1
		F = H
		G = I
		aZ = l
		goto ak
	}
	J = H
	K = l
	L = I
p:
	if L == 0 {
		goto am
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[225]))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+uint32(_consts[225]))))
	n = base.B2i32(bN == bP)
g:
	if n != 0 {
		goto an
	}
	N = 8472682
	a2 = 7
	if b == 0 {
		goto ao
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if O == 0 {
		goto ap
	}
	P = b + 1
	Q = N
	R = a2
	a3 = O
aq:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[225]))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+uint32(_consts[225]))))
	if bQ != bS {
		goto ar
	}
	a4 = 1
	S = Q + a4
	T = R - a4
	o = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if o == 0 {
		U = S
		V = o
		W = T
		goto q
	}
	a5 = 1
	if R != a5 {
		P = P + a5
		Q = S
		R = T
		a3 = o
		goto aq
	}
	U = S
	V = o
	W = T
q:
	if W == 0 {
		goto as
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[225]))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+uint32(_consts[225]))))
	p = base.B2i32(bT == bV)
h:
	if p != 0 {
		goto at
	}
	X = 8455673
	a6 = 7
	if b == 0 {
		goto au
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Y == 0 {
		goto av
	}
	Z = b + 1
	aa = X
	ab = a6
	a7 = Y
aw:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[225]))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[225]))))
	if bW != bY {
		goto ax
	}
	a8 = 1
	ac = aa + a8
	ad = ab - a8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if q == 0 {
		ae = ac
		af = q
		ag = ad
		goto r
	}
	a9 = 1
	if ab != a9 {
		Z = Z + a9
		aa = ac
		ab = ad
		a7 = q
		goto aw
	}
	ae = ac
	af = q
	ag = ad
r:
	if ag == 0 {
		goto ay
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[225]))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+uint32(_consts[225]))))
	r = base.B2i32(bZ == b1)
i:
	if r == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 4
	c = f
	d = g
	goto a
ai:
	n = base.B2i32(b|C == 0) & 1
	goto g
aj:
	J = C
	K = D
	L = aY
	goto p
al:
	n = 0
	goto g
am:
	n = 1
	goto g
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 2
	c = f
	d = g
	goto a
ao:
	p = base.B2i32(b|N == 0) & 1
	goto h
ap:
	U = N
	V = O
	W = a2
	goto q
ar:
	p = 0
	goto h
as:
	p = 1
	goto h
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 3
	c = f
	d = g
	goto a
au:
	r = base.B2i32(b|X == 0) & 1
	goto i
av:
	ae = X
	af = Y
	ag = a6
	goto r
ax:
	r = 0
	goto i
ay:
	r = 1
	goto i
ad:
	t = base.B2i32(b|ah == 0) & 1
	goto f
ae:
	ao = ah
	ap = ai
	aq = ba
	goto o
ag:
	t = 0
	goto f
ah:
	t = 1
	goto f
Y:
	v = base.B2i32(b|ar == 0) & 1
	goto e
Z:
	ay = ar
	az = as
	aA = be
	goto n
ab:
	v = 0
	goto e
ac:
	v = 1
	goto e
T:
	x = base.B2i32(b|aB == 0) & 1
	goto d
U:
	aI = aB
	aJ = aC
	aK = bi
	goto m
W:
	x = 0
	goto d
X:
	x = 1
	goto d
az:
	if bp == 27 {
		goto aA
	}
	bu = 2
aB:
	bv = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bv
	c = k - bv
	d = bu
	goto a
E:
	bn = 0
	k = b + 2
	y = bm
aC:
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(y)
	if bn&1 != 0 {
		goto aD
	}
	bo = y & 255
	if bo == 92 {
		bq = 1
		goto s
	}
	if bo != 34 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 1
	c = k
	d = 0
	goto a
aE:
	bt = bs - 1
	goto F
s:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	bs = k + 1
	if br != 0 {
		bn = bq
		k = bs
		y = br
		goto aC
	}
	goto aE
j:
	bp = Fn22102(m, j, e+15, 1)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto l
	}
	if bp != 0 {
		goto az
	}
	bq = 0
	goto s
k:
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(aL)
	goto j
aF:
	aL = 13
	goto k
aD:
	switch y&255 - 110 {
	case 0:
		aL = 10
		goto k
	default:
		goto j
	case 4:
		goto aF
	case 6:
	}
	aL = 9
	goto k
aA:
	bu = 4
	goto aB
}
func Fn22227(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, d, s, ak, D, al, am, z, an, e, ao, N, O, ap, P, aq int32
	var ar, o, as, at, au, av, Q, R, S, E, b, f, aw, T, U, t int32
	var V, j, W, g, k, F, X, ax, ay, az, aA, Y, Z, aa, G, c int32
	var h, aB, ab, ac, u, ad, l, ae, i, n, aC, aD, aE, aF, af, v int32
	var w, A, aG, x, aH, p, aI, ag, aJ, aK, H, B, aL, y, aM, q int32
	var aN, ah, aO, aP, I, J, C, aQ, aR, K, L, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, ai, a0, a1, a2, r int32
	_ = a0
	aj = m.G0
	d = aj - 16
	m.G0 = d
	s = l2 + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+792))
	if uint32(ak) < uint32(s) {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	if D != 0 {
		goto o
	}
p:
	z = Fn22183(m, l0, s)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if z == 0 {
		goto j
	}
	if s != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+824)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+820)) = z
	e = z
s:
	Fn22187(m, l0, e, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if l2 == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	O = 768
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if ap&32 != 0 {
		goto t
	}
	P = base.B2i32(N&2048 == 0)
u:
	if P == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	ar = Fn13275(m, aq, e, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = ar
k:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+e))) = uint8(o)
	as = Fn22194(m, l0, o, o)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		r = o
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if 2 <= uint32((au-1)&255) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	Q = d + 8
	R = d + 12
	S = *(*int32)(unsafe.Add(a, uint32(Q)))
	E = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(l2) <= uint32(E) {
		g = S
		k = E
		goto b
	}
	b = S
	f = E
w:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e+f))))
	T = aw - 43
	U = T & 255
	if 58 < uint32(U) {
		g = b
		k = f
		goto b
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(288230376218853357))>>(uint(base.I64_extend_i32_u(T))%64)))&1 == 0 {
		g = b
		k = f
		goto b
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[226]))))
	switch t&60 | b&3 - 4 {
	case 0:
		goto x
	default:
		g = b
		k = f
	case 2:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto B
	case 12:
		goto C
	case 28:
		goto D
	case 29:
		goto E
	}
b:
	*(*int32)(unsafe.Add(a, uint32(R))) = k
	*(*int32)(unsafe.Add(a, uint32(Q))) = g
	if int32(uint32(g)>>3)&1 == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(l2) <= uint32(F) {
		goto l
	}
	X = F + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = X
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e+F))))
	if ax == 0 {
		goto F
	}
l:
	Fn22175(m, l0, 8494647)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	r = o
f:
	m.G0 = d + 16
	return r
j:
	ai = 0
	a0 = Fn22194(m, l0, l2, ai)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn22175(m, l0, 8397341)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	r = ai
	goto f
o:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+824))
	if uint32(s) <= uint32(al) {
		e = D
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+820)) = 0
	Fn22180(m, l0, D)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		goto p
	}
a:
	return 0
q:
	base.MemoryFill(m, z, int32(0), s)
	goto r
t:
	P = base.B2i32(N&O != O)
	goto u
v:
	Fn22175(m, l0, 8473480)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	r = o
	goto f
F:
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if az&392 != 264 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	Y = d + 8
	Z = d + 12
	aa = *(*int32)(unsafe.Add(a, uint32(Y)))
	G = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(l2) <= uint32(G) {
		i = aa
		n = G
		goto c
	}
	c = aa
	h = G
H:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e+h))))
	ab = aB - 43
	ac = ab & 255
	if 58 < uint32(ac) {
		i = c
		n = h
		goto c
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(288230376218853357))>>(uint(base.I64_extend_i32_u(ab))%64)))&1 == 0 {
		i = c
		n = h
		goto c
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1)+uint32(_consts[226]))))
	switch u&60 | c&3 - 4 {
	case 0:
		goto I
	default:
		i = c
		n = h
	case 2:
		goto J
	case 4:
		goto K
	case 5:
		goto L
	case 6:
		goto M
	case 12:
		goto N
	case 28:
		goto O
	case 29:
		goto P
	}
c:
	*(*int32)(unsafe.Add(a, uint32(Z))) = n
	*(*int32)(unsafe.Add(a, uint32(Y))) = i
	if int32(uint32(i)>>3)&1 != 0 {
		goto Q
	}
R:
	Fn22175(m, l0, 8494398)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	r = o
	goto f
S:
	g = j
	k = l2
	goto b
d:
	W = f + 1
	if l2 != W {
		b = j
		f = W
		goto w
	}
	goto S
B:
	j = b | 72
	goto d
y:
	if b&60 != 0 {
		g = b
		k = f
		goto b
	}
	j = b | 4
	goto d
E:
	if b&8 == 0 {
		g = b
		k = f
		goto b
	}
	j = b&448 | 2
	goto d
A:
	j = b | t | 64
	goto d
D:
	if b&8 == 0 {
		g = b
		k = f
		goto b
	}
	j = b&448 | 2
	goto d
z:
	if b&16 != 0 {
		goto T
	}
	V = b
U:
	j = V | t | 64
	goto d
C:
	if b&16 != 0 {
		g = b
		k = f
		goto b
	}
	if b&8 != 0 {
		j = b | t
		goto d
	}
	j = b&448 | t | 1
	goto d
x:
	if b&60 != 0 {
		g = b
		k = f
		goto b
	}
	j = b | t
	goto d
T:
	V = b&384 | 17
	goto U
G:
	Fn22175(m, l0, 8737433)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	r = o
	goto f
V:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aE&392 != 264 {
		goto W
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	v = e + 1
	w = e + X
	if l0 == 0 {
		goto g
	}
	if l1 == 0 {
		goto g
	}
	if 4294967293 < uint32(af-3) {
		goto X
	}
	Fn22165(m, l0, 8473493)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	i = l
	n = l2
	goto c
e:
	ae = h + 1
	if l2 != ae {
		c = l
		h = ae
		goto H
	}
	goto Y
M:
	l = c | 72
	goto e
J:
	if c&60 != 0 {
		i = c
		n = h
		goto c
	}
	l = c | 4
	goto e
P:
	if c&8 == 0 {
		i = c
		n = h
		goto c
	}
	l = c&448 | 2
	goto e
L:
	l = c | u | 64
	goto e
O:
	if c&8 == 0 {
		i = c
		n = h
		goto c
	}
	l = c&448 | 2
	goto e
K:
	if c&16 != 0 {
		goto Z
	}
	ad = c
aa:
	l = ad | u | 64
	goto e
N:
	if c&16 != 0 {
		i = c
		n = h
		goto c
	}
	if c&8 != 0 {
		l = c | u
		goto e
	}
	l = c&448 | u | 1
	goto e
I:
	if c&60 != 0 {
		i = c
		n = h
		goto c
	}
	l = c | u
	goto e
Z:
	ad = c&384 | 17
	goto aa
Q:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aC == l2 {
		goto V
	}
	goto R
W:
	Fn22175(m, l0, 8478645)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	r = o
	goto f
g:
	r = 3
	goto f
h:
	Fn22165(m, l0, 8478665)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn22165(m, l0, 8737452)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	if v == 0 {
		goto i
	}
	A = Fn27955(m, v)
	a = m.M
	if A == 0 {
		goto i
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aG == 45 {
		goto i
	}
	x = 0
	aH = m.G0
	p = aH - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = x
	aI = Fn22157(m, v, A, p+12, p+8)
	a = m.M
	if aI == x {
		H = x
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if A != ag {
		goto ab
	}
ac:
	aK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	H = aK
m:
	m.G0 = p + 16
	if H == 0 {
		goto i
	}
	if w == 0 {
		goto h
	}
	B = Fn27955(m, w)
	a = m.M
	if B == 0 {
		goto h
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aL == 45 {
		goto h
	}
	y = 0
	aM = m.G0
	q = aM - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = y
	aN = Fn22157(m, w, B, q+12, q+8)
	a = m.M
	if aN == y {
		I = y
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if B != ah {
		goto ad
	}
ae:
	aP = *(*int32)(unsafe.Add(a, uint32(q)+12))
	I = aP
n:
	m.G0 = q + 16
	if I == 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(l1)+220)) = uint8(af)
	J = A + 1
	C = Fn22185(m, l0, J)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+224)) = C
	if C == 0 {
		goto af
	}
	if J != 0 {
		goto ag
	}
ah:
	K = B + 1
	L = Fn22185(m, l0, K)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+228)) = L
	if L == 0 {
		goto ai
	}
	if K != 0 {
		goto aj
	}
ak:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = aV | 256
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aW | 16384
	goto g
ab:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(v+ag))))
	if aJ != 0 {
		H = x
		goto m
	}
	goto ac
ad:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(w+ah))))
	if aO != 0 {
		I = y
		goto n
	}
	goto ae
af:
	Fn22167(m, l0, 9084276)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto g
ag:
	base.MemoryCopy(m, C, v, J)
	goto ah
ai:
	Fn22180(m, l0, C)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+224)) = 0
	Fn22167(m, l0, 9084276)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto g
aj:
	base.MemoryCopy(m, L, w, K)
	goto ak
}
func Fn22502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, g, h, i, j, k, an, ao, ap, aq, t, u, v, w, x, y int32
	var z, A, l, ar, e, B, as, f, P, at, au, Q, av, aw, R, ax int32
	var ay, az, aA, aB, C, D, E, F, n, S, o, p, q, G, T, aC int32
	var c, H, aD, d, U, aE, aF, V, aG, I, aH, r, W, aI, aJ, J int32
	var X, aK, aL, aM, K, aN, Y, aO, aP, Z, aQ, aR, aS, aT, aU, aV int32
	var L, aa, ab, ac, ad, ae, af, ag, ah, ai, aW, aj, ak, aX, aY, al int32
	var aZ, s, a0, N, a1, am, a2, a3, a4, a5, a6, O int32
	if 0 < l4 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+324))
		g = *(*int32)(unsafe.Add(a, uint32(l0)+456))
		h = *(*int32)(unsafe.Add(a, uint32(g)+32))
		i = *(*int32)(unsafe.Add(a, uint32(g)+28))
		j = *(*int32)(unsafe.Add(a, uint32(g)+24))
		k = *(*int32)(unsafe.Add(a, uint32(g)+20))
		an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ap = *(*int32)(unsafe.Add(a, uint32(l1)))
		aq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		t = l2
		u = l3
		v = l4
		w = aq
		for {
			x = t << 2
			y = *(*int32)(unsafe.Add(a, uint32(an+x)))
			z = *(*int32)(unsafe.Add(a, uint32(x+ao)))
			A = *(*int32)(unsafe.Add(a, uint32(x+ap)))
			l = *(*int32)(unsafe.Add(a, uint32(u)))
			if l&3 != 0 {
				ar = int32(*(*int16)(unsafe.Add(a, uint32(A))))
				e = 1
				B = ar << (uint(e) % 32)
				as = int32(*(*int16)(unsafe.Add(a, uint32(y))))
				f = 2
				P = as << (uint(f) % 32)
				at = *(*int32)(unsafe.Add(a, uint32(i+P)))
				au = int32(*(*int16)(unsafe.Add(a, uint32(z))))
				Q = au << (uint(f) % 32)
				av = *(*int32)(unsafe.Add(a, uint32(h+Q)))
				aw = int32(*(*uint16)(unsafe.Add(a, uint32(B+(b+(at+av)>>16<<(uint(e)%32))))))
				R = 3
				ax = *(*int32)(unsafe.Add(a, uint32(k+P)))
				ay = int32(*(*uint16)(unsafe.Add(a, uint32(b+ax<<(uint(e)%32)+B))))
				az = *(*int32)(unsafe.Add(a, uint32(Q+j)))
				aA = int32(*(*int16)(unsafe.Add(a, uint32(b+az<<(uint(e)%32)+B))))
				aB = aw<<(uint(R)%32)&2016 | ay<<8&63488 | int32(uint32(aA)>>(uint(R)%32))
				*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aB)
				C = y + f
				D = z + f
				E = A + f
				F = l + 4
				n = w - e
			} else {
				C = y
				D = z
				E = A
				F = l
				n = w
			}
			S = int32(uint32(n) >> 1)
			if S != 0 {
				o = C
				p = D
				q = E
				G = F
				T = S
				for {
					aC = int32(*(*int16)(unsafe.Add(a, uint32(q))))
					c = 1
					H = aC << (uint(c) % 32)
					aD = int32(*(*int16)(unsafe.Add(a, uint32(o))))
					d = 2
					U = aD << (uint(d) % 32)
					aE = *(*int32)(unsafe.Add(a, uint32(i+U)))
					aF = int32(*(*int16)(unsafe.Add(a, uint32(p))))
					V = aF << (uint(d) % 32)
					aG = *(*int32)(unsafe.Add(a, uint32(h+V)))
					I = 16
					aH = int32(*(*uint16)(unsafe.Add(a, uint32(H+(b+(aE+aG)>>(uint(I)%32)<<(uint(c)%32))))))
					r = 3
					W = 2016
					aI = *(*int32)(unsafe.Add(a, uint32(U+k)))
					aJ = int32(*(*uint16)(unsafe.Add(a, uint32(b+aI<<(uint(c)%32)+H))))
					J = 8
					X = 63488
					aK = *(*int32)(unsafe.Add(a, uint32(j+V)))
					aL = int32(*(*int16)(unsafe.Add(a, uint32(b+aK<<(uint(c)%32)+H))))
					aM = int32(*(*int16)(unsafe.Add(a, uint32(q+d))))
					K = aM << (uint(c) % 32)
					aN = int32(*(*int16)(unsafe.Add(a, uint32(o+d))))
					Y = aN << (uint(d) % 32)
					aO = *(*int32)(unsafe.Add(a, uint32(i+Y)))
					aP = int32(*(*int16)(unsafe.Add(a, uint32(p+d))))
					Z = aP << (uint(d) % 32)
					aQ = *(*int32)(unsafe.Add(a, uint32(h+Z)))
					aR = int32(*(*uint16)(unsafe.Add(a, uint32(K+(b+(aO+aQ)>>(uint(I)%32)<<(uint(c)%32))))))
					aS = *(*int32)(unsafe.Add(a, uint32(Y+k)))
					aT = int32(*(*uint16)(unsafe.Add(a, uint32(b+aS<<(uint(c)%32)+K))))
					aU = *(*int32)(unsafe.Add(a, uint32(j+Z)))
					aV = int32(*(*int16)(unsafe.Add(a, uint32(b+aU<<(uint(c)%32)+K))))
					*(*int32)(unsafe.Add(a, uint32(G))) = aH<<(uint(r)%32)&W | aJ<<(uint(J)%32)&X | int32(uint32(aL)>>(uint(r)%32)) | (aR<<(uint(r)%32)&W|aT<<(uint(J)%32)&X|int32(uint32(aV)>>(uint(r)%32)))<<(uint(I)%32)
					L = 4
					aa = o + L
					ab = p + L
					ac = q + L
					ad = G + J
					ae = T - c
					if ae != 0 {
						o = aa
						p = ab
						q = ac
						G = ad
						T = ae
						continue
					}
					break
					break
				}
				af = aa
				ag = ab
				ah = ac
				ai = ad
			} else {
				af = C
				ag = D
				ah = E
				ai = F
			}
			if n&1 != 0 {
				aW = int32(*(*int16)(unsafe.Add(a, uint32(af))))
				aj = 2
				ak = aW << (uint(aj) % 32)
				aX = *(*int32)(unsafe.Add(a, uint32(i+ak)))
				aY = int32(*(*int16)(unsafe.Add(a, uint32(ag))))
				al = aY << (uint(aj) % 32)
				aZ = *(*int32)(unsafe.Add(a, uint32(h+al)))
				s = 1
				a0 = int32(*(*int16)(unsafe.Add(a, uint32(ah))))
				N = a0 << (uint(s) % 32)
				a1 = int32(*(*uint16)(unsafe.Add(a, uint32(b+(aX+aZ)>>16<<(uint(s)%32)+N))))
				am = 3
				a2 = *(*int32)(unsafe.Add(a, uint32(ak+k)))
				a3 = int32(*(*uint16)(unsafe.Add(a, uint32(b+a2<<(uint(s)%32)+N))))
				a4 = *(*int32)(unsafe.Add(a, uint32(al+j)))
				a5 = int32(*(*int16)(unsafe.Add(a, uint32(b+a4<<(uint(s)%32)+N))))
				a6 = a1<<(uint(am)%32)&2016 | a3<<8&63488 | int32(uint32(a5)>>(uint(am)%32))
				*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(a6)
			} else {
			}
			O = 1
			if uint32(O) < uint32(v) {
				t = t + O
				u = u + 4
				v = v - O
				w = n
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, aq, F, ar, G, as, H, I, J, t, u, f, j, K, L, N int32
	var O, P, Q, k, l, n, v, w, R, at, b, o, au, c, S, av int32
	var d, p, aw, x, ax, ay, T, az, U, q, aA, aB, r, aC, V, s int32
	var W, aD, y, aE, X, aF, Y, aG, Z, e, aH, z, aI, aJ, aK, aL int32
	var A, aM, aN, aO, aa, ab, B, ac, ad, ae, af, ag, g, h, ah, ai int32
	var aP, aQ, aj, ak, aR, i, al, aS, C, aT, aU, am, aV, an, aW, aX int32
	var ao, aY, ap, aZ, D, a0, a1, a2 int32
	E = l2 << 2
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(E+aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(ar+E)))
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = as + l2<<3
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	J = *(*int32)(unsafe.Add(a, uint32(H)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	K = *(*int32)(unsafe.Add(a, uint32(j)+52))
	L = *(*int32)(unsafe.Add(a, uint32(j)+48))
	N = *(*int32)(unsafe.Add(a, uint32(j)+44))
	O = *(*int32)(unsafe.Add(a, uint32(j)+40))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Q = int32(uint32(P) >> 1)
	if Q != 0 {
		k = 0
		l = I
		n = J
		v = F
		w = G
		R = Q
		for {
			at = int32(*(*int16)(unsafe.Add(a, uint32(w))))
			b = k + u
			o = 4
			au = int32(*(*int16)(unsafe.Add(a, uint32(v))))
			c = 2
			S = au << (uint(c) % 32)
			av = *(*int32)(unsafe.Add(a, uint32(O+S)))
			d = 1
			p = f + av<<(uint(d)%32)
			aw = int32(*(*int16)(unsafe.Add(a, uint32(n))))
			x = aw << (uint(d) % 32)
			ax = int32(*(*uint16)(unsafe.Add(a, uint32(p+x))))
			*(*uint16)(unsafe.Add(a, uint32(b+o))) = uint16(ax)
			ay = *(*int32)(unsafe.Add(a, uint32(S+L)))
			T = at << (uint(c) % 32)
			az = *(*int32)(unsafe.Add(a, uint32(K+T)))
			U = 16
			q = f + (ay+az)>>(uint(U)%32)<<(uint(d)%32)
			aA = int32(*(*uint16)(unsafe.Add(a, uint32(q+x))))
			*(*uint16)(unsafe.Add(a, uint32(b+c))) = uint16(aA)
			aB = *(*int32)(unsafe.Add(a, uint32(T+N)))
			r = f + aB<<(uint(d)%32)
			aC = int32(*(*uint16)(unsafe.Add(a, uint32(r+x))))
			*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aC)
			V = 6
			s = 4095
			*(*uint16)(unsafe.Add(a, uint32(b+V))) = uint16(s)
			W = 12
			aD = int32(*(*int16)(unsafe.Add(a, uint32(n+c))))
			y = aD << (uint(d) % 32)
			aE = int32(*(*uint16)(unsafe.Add(a, uint32(p+y))))
			*(*uint16)(unsafe.Add(a, uint32(b+W))) = uint16(aE)
			X = 10
			aF = int32(*(*uint16)(unsafe.Add(a, uint32(y+q))))
			*(*uint16)(unsafe.Add(a, uint32(b+X))) = uint16(aF)
			Y = 8
			aG = int32(*(*uint16)(unsafe.Add(a, uint32(y+r))))
			*(*uint16)(unsafe.Add(a, uint32(b+Y))) = uint16(aG)
			Z = 14
			*(*uint16)(unsafe.Add(a, uint32(b+Z))) = uint16(s)
			e = k + t
			aH = int32(*(*int16)(unsafe.Add(a, uint32(l))))
			z = aH << (uint(d) % 32)
			aI = int32(*(*uint16)(unsafe.Add(a, uint32(p+z))))
			*(*uint16)(unsafe.Add(a, uint32(e+o))) = uint16(aI)
			aJ = int32(*(*uint16)(unsafe.Add(a, uint32(z+q))))
			*(*uint16)(unsafe.Add(a, uint32(e+c))) = uint16(aJ)
			aK = int32(*(*uint16)(unsafe.Add(a, uint32(z+r))))
			*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aK)
			*(*uint16)(unsafe.Add(a, uint32(e+V))) = uint16(s)
			aL = int32(*(*int16)(unsafe.Add(a, uint32(l+c))))
			A = aL << (uint(d) % 32)
			aM = int32(*(*uint16)(unsafe.Add(a, uint32(p+A))))
			*(*uint16)(unsafe.Add(a, uint32(e+W))) = uint16(aM)
			aN = int32(*(*uint16)(unsafe.Add(a, uint32(A+q))))
			*(*uint16)(unsafe.Add(a, uint32(e+X))) = uint16(aN)
			aO = int32(*(*uint16)(unsafe.Add(a, uint32(A+r))))
			*(*uint16)(unsafe.Add(a, uint32(e+Y))) = uint16(aO)
			*(*uint16)(unsafe.Add(a, uint32(e+Z))) = uint16(s)
			aa = l + o
			ab = n + o
			B = k + U
			ac = v + c
			ad = w + c
			ae = R - d
			if ae != 0 {
				k = B
				l = aa
				n = ab
				v = ac
				w = ad
				R = ae
				continue
			}
			break
			break
		}
		af = aa
		ag = ab
		g = B + t
		h = B + u
		ah = ac
		ai = ad
	} else {
		af = I
		ag = J
		g = t
		h = u
		ah = F
		ai = G
	}
	if P&1 != 0 {
		aP = int32(*(*int16)(unsafe.Add(a, uint32(ai))))
		aQ = int32(*(*int16)(unsafe.Add(a, uint32(ah))))
		aj = 2
		ak = aQ << (uint(aj) % 32)
		aR = *(*int32)(unsafe.Add(a, uint32(O+ak)))
		i = 1
		al = f + aR<<(uint(i)%32)
		aS = int32(*(*int16)(unsafe.Add(a, uint32(ag))))
		C = aS << (uint(i) % 32)
		aT = int32(*(*uint16)(unsafe.Add(a, uint32(al+C))))
		*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(aT)
		aU = *(*int32)(unsafe.Add(a, uint32(ak+L)))
		am = aP << (uint(aj) % 32)
		aV = *(*int32)(unsafe.Add(a, uint32(K+am)))
		an = f + (aU+aV)>>16<<(uint(i)%32)
		aW = int32(*(*uint16)(unsafe.Add(a, uint32(an+C))))
		*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(aW)
		aX = *(*int32)(unsafe.Add(a, uint32(am+N)))
		ao = f + aX<<(uint(i)%32)
		aY = int32(*(*uint16)(unsafe.Add(a, uint32(ao+C))))
		*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aY)
		ap = 4095
		*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(ap)
		aZ = int32(*(*int16)(unsafe.Add(a, uint32(af))))
		D = aZ << (uint(i) % 32)
		a0 = int32(*(*uint16)(unsafe.Add(a, uint32(al+D))))
		*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(a0)
		a1 = int32(*(*uint16)(unsafe.Add(a, uint32(D+an))))
		*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(a1)
		a2 = int32(*(*uint16)(unsafe.Add(a, uint32(D+ao))))
		*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(a2)
		*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(ap)
	} else {
	}
	return
}
func Fn22623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, aq, F, ar, G, as, H, I, J, t, u, f, j, K, L, N int32
	var O, P, Q, k, l, n, v, w, R, at, b, S, au, c, T, av int32
	var d, o, aw, x, ax, p, ay, U, az, V, q, aA, aB, r, aC, s int32
	var W, aD, y, aE, X, aF, Y, aG, Z, e, aH, z, aI, aJ, aK, aL int32
	var A, aM, aN, aO, aa, ab, B, ac, ad, ae, af, ag, g, h, ah, ai int32
	var aP, aQ, aj, ak, aR, i, al, aS, C, aT, aU, am, aV, an, aW, aX int32
	var ao, aY, ap, aZ, D, a0, a1, a2 int32
	E = l2 << 2
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(E+aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(ar+E)))
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = as + l2<<3
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	J = *(*int32)(unsafe.Add(a, uint32(H)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	K = *(*int32)(unsafe.Add(a, uint32(j)+52))
	L = *(*int32)(unsafe.Add(a, uint32(j)+48))
	N = *(*int32)(unsafe.Add(a, uint32(j)+44))
	O = *(*int32)(unsafe.Add(a, uint32(j)+40))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Q = int32(uint32(P) >> 1)
	if Q != 0 {
		k = 0
		l = I
		n = J
		v = F
		w = G
		R = Q
		for {
			at = int32(*(*int16)(unsafe.Add(a, uint32(w))))
			b = k + u
			S = 6
			au = int32(*(*int16)(unsafe.Add(a, uint32(v))))
			c = 2
			T = au << (uint(c) % 32)
			av = *(*int32)(unsafe.Add(a, uint32(O+T)))
			d = 1
			o = f + av<<(uint(d)%32)
			aw = int32(*(*int16)(unsafe.Add(a, uint32(n))))
			x = aw << (uint(d) % 32)
			ax = int32(*(*uint16)(unsafe.Add(a, uint32(o+x))))
			*(*uint16)(unsafe.Add(a, uint32(b+S))) = uint16(ax)
			p = 4
			ay = *(*int32)(unsafe.Add(a, uint32(T+L)))
			U = at << (uint(c) % 32)
			az = *(*int32)(unsafe.Add(a, uint32(K+U)))
			V = 16
			q = f + (ay+az)>>(uint(V)%32)<<(uint(d)%32)
			aA = int32(*(*uint16)(unsafe.Add(a, uint32(q+x))))
			*(*uint16)(unsafe.Add(a, uint32(b+p))) = uint16(aA)
			aB = *(*int32)(unsafe.Add(a, uint32(U+N)))
			r = f + aB<<(uint(d)%32)
			aC = int32(*(*uint16)(unsafe.Add(a, uint32(r+x))))
			*(*uint16)(unsafe.Add(a, uint32(b+c))) = uint16(aC)
			s = 4095
			*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(s)
			W = 14
			aD = int32(*(*int16)(unsafe.Add(a, uint32(n+c))))
			y = aD << (uint(d) % 32)
			aE = int32(*(*uint16)(unsafe.Add(a, uint32(o+y))))
			*(*uint16)(unsafe.Add(a, uint32(b+W))) = uint16(aE)
			X = 12
			aF = int32(*(*uint16)(unsafe.Add(a, uint32(y+q))))
			*(*uint16)(unsafe.Add(a, uint32(b+X))) = uint16(aF)
			Y = 10
			aG = int32(*(*uint16)(unsafe.Add(a, uint32(y+r))))
			*(*uint16)(unsafe.Add(a, uint32(b+Y))) = uint16(aG)
			Z = 8
			*(*uint16)(unsafe.Add(a, uint32(b+Z))) = uint16(s)
			e = k + t
			aH = int32(*(*int16)(unsafe.Add(a, uint32(l))))
			z = aH << (uint(d) % 32)
			aI = int32(*(*uint16)(unsafe.Add(a, uint32(o+z))))
			*(*uint16)(unsafe.Add(a, uint32(e+S))) = uint16(aI)
			aJ = int32(*(*uint16)(unsafe.Add(a, uint32(z+q))))
			*(*uint16)(unsafe.Add(a, uint32(e+p))) = uint16(aJ)
			aK = int32(*(*uint16)(unsafe.Add(a, uint32(z+r))))
			*(*uint16)(unsafe.Add(a, uint32(e+c))) = uint16(aK)
			*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(s)
			aL = int32(*(*int16)(unsafe.Add(a, uint32(l+c))))
			A = aL << (uint(d) % 32)
			aM = int32(*(*uint16)(unsafe.Add(a, uint32(o+A))))
			*(*uint16)(unsafe.Add(a, uint32(e+W))) = uint16(aM)
			aN = int32(*(*uint16)(unsafe.Add(a, uint32(A+q))))
			*(*uint16)(unsafe.Add(a, uint32(e+X))) = uint16(aN)
			aO = int32(*(*uint16)(unsafe.Add(a, uint32(A+r))))
			*(*uint16)(unsafe.Add(a, uint32(e+Y))) = uint16(aO)
			*(*uint16)(unsafe.Add(a, uint32(e+Z))) = uint16(s)
			aa = l + p
			ab = n + p
			B = k + V
			ac = v + c
			ad = w + c
			ae = R - d
			if ae != 0 {
				k = B
				l = aa
				n = ab
				v = ac
				w = ad
				R = ae
				continue
			}
			break
			break
		}
		af = aa
		ag = ab
		g = B + t
		h = B + u
		ah = ac
		ai = ad
	} else {
		af = I
		ag = J
		g = t
		h = u
		ah = F
		ai = G
	}
	if P&1 != 0 {
		aP = int32(*(*int16)(unsafe.Add(a, uint32(ai))))
		aQ = int32(*(*int16)(unsafe.Add(a, uint32(ah))))
		aj = 2
		ak = aQ << (uint(aj) % 32)
		aR = *(*int32)(unsafe.Add(a, uint32(O+ak)))
		i = 1
		al = f + aR<<(uint(i)%32)
		aS = int32(*(*int16)(unsafe.Add(a, uint32(ag))))
		C = aS << (uint(i) % 32)
		aT = int32(*(*uint16)(unsafe.Add(a, uint32(al+C))))
		*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(aT)
		aU = *(*int32)(unsafe.Add(a, uint32(ak+L)))
		am = aP << (uint(aj) % 32)
		aV = *(*int32)(unsafe.Add(a, uint32(K+am)))
		an = f + (aU+aV)>>16<<(uint(i)%32)
		aW = int32(*(*uint16)(unsafe.Add(a, uint32(an+C))))
		*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(aW)
		aX = *(*int32)(unsafe.Add(a, uint32(am+N)))
		ao = f + aX<<(uint(i)%32)
		aY = int32(*(*uint16)(unsafe.Add(a, uint32(ao+C))))
		*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(aY)
		ap = 4095
		*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ap)
		aZ = int32(*(*int16)(unsafe.Add(a, uint32(af))))
		D = aZ << (uint(i) % 32)
		a0 = int32(*(*uint16)(unsafe.Add(a, uint32(al+D))))
		*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(a0)
		a1 = int32(*(*uint16)(unsafe.Add(a, uint32(D+an))))
		*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(a1)
		a2 = int32(*(*uint16)(unsafe.Add(a, uint32(D+ao))))
		*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(a2)
		*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ap)
	} else {
	}
	return
}
func Fn22624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, aq, F, ar, G, as, H, I, J, t, u, f, j, K, L, N int32
	var O, P, Q, k, l, n, v, w, R, at, b, c, au, S, av, d int32
	var o, aw, x, ax, p, ay, T, az, U, q, aA, V, aB, r, aC, s int32
	var W, aD, y, aE, X, aF, Y, aG, Z, e, aH, z, aI, aJ, aK, aL int32
	var A, aM, aN, aO, aa, ab, B, ac, ad, ae, af, ag, g, h, ah, ai int32
	var aP, aQ, aj, ak, aR, i, al, aS, C, aT, aU, am, aV, an, aW, aX int32
	var ao, aY, ap, aZ, D, a0, a1, a2 int32
	E = l2 << 2
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(E+aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(ar+E)))
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = as + l2<<3
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	J = *(*int32)(unsafe.Add(a, uint32(H)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	K = *(*int32)(unsafe.Add(a, uint32(j)+52))
	L = *(*int32)(unsafe.Add(a, uint32(j)+48))
	N = *(*int32)(unsafe.Add(a, uint32(j)+44))
	O = *(*int32)(unsafe.Add(a, uint32(j)+40))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Q = int32(uint32(P) >> 1)
	if Q != 0 {
		k = 0
		l = I
		n = J
		v = F
		w = G
		R = Q
		for {
			at = int32(*(*int16)(unsafe.Add(a, uint32(w))))
			b = k + u
			c = 2
			au = int32(*(*int16)(unsafe.Add(a, uint32(v))))
			S = au << (uint(c) % 32)
			av = *(*int32)(unsafe.Add(a, uint32(O+S)))
			d = 1
			o = f + av<<(uint(d)%32)
			aw = int32(*(*int16)(unsafe.Add(a, uint32(n))))
			x = aw << (uint(d) % 32)
			ax = int32(*(*uint16)(unsafe.Add(a, uint32(o+x))))
			*(*uint16)(unsafe.Add(a, uint32(b+c))) = uint16(ax)
			p = 4
			ay = *(*int32)(unsafe.Add(a, uint32(S+L)))
			T = at << (uint(c) % 32)
			az = *(*int32)(unsafe.Add(a, uint32(K+T)))
			U = 16
			q = f + (ay+az)>>(uint(U)%32)<<(uint(d)%32)
			aA = int32(*(*uint16)(unsafe.Add(a, uint32(q+x))))
			*(*uint16)(unsafe.Add(a, uint32(b+p))) = uint16(aA)
			V = 6
			aB = *(*int32)(unsafe.Add(a, uint32(T+N)))
			r = f + aB<<(uint(d)%32)
			aC = int32(*(*uint16)(unsafe.Add(a, uint32(r+x))))
			*(*uint16)(unsafe.Add(a, uint32(b+V))) = uint16(aC)
			s = 4095
			*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(s)
			W = 10
			aD = int32(*(*int16)(unsafe.Add(a, uint32(n+c))))
			y = aD << (uint(d) % 32)
			aE = int32(*(*uint16)(unsafe.Add(a, uint32(o+y))))
			*(*uint16)(unsafe.Add(a, uint32(b+W))) = uint16(aE)
			X = 12
			aF = int32(*(*uint16)(unsafe.Add(a, uint32(y+q))))
			*(*uint16)(unsafe.Add(a, uint32(b+X))) = uint16(aF)
			Y = 14
			aG = int32(*(*uint16)(unsafe.Add(a, uint32(y+r))))
			*(*uint16)(unsafe.Add(a, uint32(b+Y))) = uint16(aG)
			Z = 8
			*(*uint16)(unsafe.Add(a, uint32(b+Z))) = uint16(s)
			e = k + t
			aH = int32(*(*int16)(unsafe.Add(a, uint32(l))))
			z = aH << (uint(d) % 32)
			aI = int32(*(*uint16)(unsafe.Add(a, uint32(o+z))))
			*(*uint16)(unsafe.Add(a, uint32(e+c))) = uint16(aI)
			aJ = int32(*(*uint16)(unsafe.Add(a, uint32(z+q))))
			*(*uint16)(unsafe.Add(a, uint32(e+p))) = uint16(aJ)
			aK = int32(*(*uint16)(unsafe.Add(a, uint32(z+r))))
			*(*uint16)(unsafe.Add(a, uint32(e+V))) = uint16(aK)
			*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(s)
			aL = int32(*(*int16)(unsafe.Add(a, uint32(l+c))))
			A = aL << (uint(d) % 32)
			aM = int32(*(*uint16)(unsafe.Add(a, uint32(o+A))))
			*(*uint16)(unsafe.Add(a, uint32(e+W))) = uint16(aM)
			aN = int32(*(*uint16)(unsafe.Add(a, uint32(A+q))))
			*(*uint16)(unsafe.Add(a, uint32(e+X))) = uint16(aN)
			aO = int32(*(*uint16)(unsafe.Add(a, uint32(A+r))))
			*(*uint16)(unsafe.Add(a, uint32(e+Y))) = uint16(aO)
			*(*uint16)(unsafe.Add(a, uint32(e+Z))) = uint16(s)
			aa = l + p
			ab = n + p
			B = k + U
			ac = v + c
			ad = w + c
			ae = R - d
			if ae != 0 {
				k = B
				l = aa
				n = ab
				v = ac
				w = ad
				R = ae
				continue
			}
			break
			break
		}
		af = aa
		ag = ab
		g = B + t
		h = B + u
		ah = ac
		ai = ad
	} else {
		af = I
		ag = J
		g = t
		h = u
		ah = F
		ai = G
	}
	if P&1 != 0 {
		aP = int32(*(*int16)(unsafe.Add(a, uint32(ai))))
		aQ = int32(*(*int16)(unsafe.Add(a, uint32(ah))))
		aj = 2
		ak = aQ << (uint(aj) % 32)
		aR = *(*int32)(unsafe.Add(a, uint32(O+ak)))
		i = 1
		al = f + aR<<(uint(i)%32)
		aS = int32(*(*int16)(unsafe.Add(a, uint32(ag))))
		C = aS << (uint(i) % 32)
		aT = int32(*(*uint16)(unsafe.Add(a, uint32(al+C))))
		*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(aT)
		aU = *(*int32)(unsafe.Add(a, uint32(ak+L)))
		am = aP << (uint(aj) % 32)
		aV = *(*int32)(unsafe.Add(a, uint32(K+am)))
		an = f + (aU+aV)>>16<<(uint(i)%32)
		aW = int32(*(*uint16)(unsafe.Add(a, uint32(an+C))))
		*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(aW)
		aX = *(*int32)(unsafe.Add(a, uint32(am+N)))
		ao = f + aX<<(uint(i)%32)
		aY = int32(*(*uint16)(unsafe.Add(a, uint32(ao+C))))
		*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(aY)
		ap = 4095
		*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ap)
		aZ = int32(*(*int16)(unsafe.Add(a, uint32(af))))
		D = aZ << (uint(i) % 32)
		a0 = int32(*(*uint16)(unsafe.Add(a, uint32(al+D))))
		*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(a0)
		a1 = int32(*(*uint16)(unsafe.Add(a, uint32(D+an))))
		*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(a1)
		a2 = int32(*(*uint16)(unsafe.Add(a, uint32(D+ao))))
		*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(a2)
		*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ap)
	} else {
	}
	return
}
func Fn22660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, q, n, aN, aO, J, h, b, e, K, l, r, s, L, N, aP int32
	var t, u, f, v, O, P, Q, w, R, c, S, x, T, U, y, i int32
	var V, W, X, Y, Z, z, A, aQ, aR, aa, ab, ac, ad, ae, af, ag int32
	var j, ah, k, ai, o, aS, aT, aj, aU, aV, ak, aW, aX, al, aY, aZ int32
	var am, an, ao, ap, a0, aq, ar, B, C, as, at, a1, D, E, g, F int32
	var au, av, aw, G, ax, d, ay, H, az, aA, I, aB, aC, a2, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, a3, a4, aL, aM int32
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if q <= p {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = aN + aO
	h = int32(*(*uint8)(unsafe.Add(a, uint32(J+174))))
	b = h - 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(J+164))))
	if e != 0 {
		goto e
	}
	if 2 <= uint32(h) {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aL = 0
g:
	if a4 != 0 {
		goto b
	}
	aM = aL + h
	if aM < q {
		aL = aM
		goto g
	}
a:
	return
b:
	goto b
e:
	if 2 <= uint32(h) {
		goto h
	}
	aq = e & 7
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	B = 0
	C = p
i:
	if ar != 0 {
		goto j
	}
k:
	aB = C + h
	if aB < q {
		B = B + 1
		C = aB
		goto i
	}
	goto a
h:
	K = e & 7
	l = p
	r = 0
l:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if s != 0 {
		goto m
	}
n:
	if b <= 0 {
		goto c
	}
	i = s << 1
	V = 2
	W = n + l<<(uint(V)%32)
	X = n + (l+1)<<(uint(V)%32)
	Y = b & 3
	if Y == 0 {
		goto o
	}
	Z = Y
	z = X
	A = W
p:
	if i != 0 {
		goto q
	}
r:
	aa = 4
	ab = z + aa
	ac = A + aa
	ad = Z - 1
	if ad != 0 {
		Z = ad
		z = ab
		A = ac
		goto p
	}
	ae = b & -4
	af = ab
	ag = ac
s:
	if uint32(b) < 4 {
		goto c
	}
	j = af
	ah = ae + 4
	k = ag
t:
	ai = 0
	o = base.B2i32(i == ai)
	if o == ai {
		goto u
	}
v:
	if o == 0 {
		goto w
	}
x:
	if o == 0 {
		goto y
	}
z:
	if o == 0 {
		goto A
	}
B:
	am = 16
	an = 4
	ao = ah - an
	if an < ao {
		j = j + am
		ah = ao
		k = k + am
		goto t
	}
c:
	ap = l + h
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if ap < a0 {
		l = ap
		r = r + 1
		goto l
	}
	goto a
m:
	L = 2
	N = *(*int32)(unsafe.Add(a, uint32(n+l<<(uint(L)%32))))
	aP = *(*int32)(unsafe.Add(a, uint32(l2+r<<(uint(L)%32))))
	t = N
	u = aP
C:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if K != 0 {
		goto D
	}
	w = t
	R = e
E:
	if base.B2i32(uint32(e) < 8) == 0 {
		goto F
	}
	y = w
G:
	if uint32(y) < uint32(N+s<<1) {
		t = y
		u = u + 2
		goto C
	}
	goto n
D:
	v = t
	O = K
H:
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(f)
	P = v + 2
	Q = O - 1
	if Q != 0 {
		v = P
		O = Q
		goto H
	}
	w = P
	R = e & 248
	goto E
F:
	c = w
	S = R + 8
I:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(c+14))) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(c+12))) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(c+10))) = uint16(f)
	x = 8
	*(*uint16)(unsafe.Add(a, uint32(c+x))) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(c+6))) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(c+4))) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(c+2))) = uint16(f)
	T = c + 16
	U = S - x
	if x < U {
		c = T
		S = U
		goto I
	}
	y = T
	goto G
o:
	ae = b
	af = X
	ag = W
	goto s
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	base.MemoryCopy(m, aQ, aR, i)
	goto r
u:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	base.MemoryCopy(m, aS, aT, i)
	goto v
w:
	aj = 4
	aU = *(*int32)(unsafe.Add(a, uint32(j+aj)))
	aV = *(*int32)(unsafe.Add(a, uint32(k+aj)))
	base.MemoryCopy(m, aU, aV, i)
	goto x
y:
	ak = 8
	aW = *(*int32)(unsafe.Add(a, uint32(j+ak)))
	aX = *(*int32)(unsafe.Add(a, uint32(k+ak)))
	base.MemoryCopy(m, aW, aX, i)
	goto z
A:
	al = 12
	aY = *(*int32)(unsafe.Add(a, uint32(j+al)))
	aZ = *(*int32)(unsafe.Add(a, uint32(k+al)))
	base.MemoryCopy(m, aY, aZ, i)
	goto B
j:
	as = 2
	at = *(*int32)(unsafe.Add(a, uint32(n+C<<(uint(as)%32))))
	a1 = *(*int32)(unsafe.Add(a, uint32(l2+B<<(uint(as)%32))))
	D = at
	E = a1
J:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if aq != 0 {
		goto K
	}
	G = D
	ax = e
L:
	if base.B2i32(uint32(e) < 8) == 0 {
		goto M
	}
	I = G
N:
	if uint32(I) < uint32(at+ar<<1) {
		D = I
		E = E + 2
		goto J
	}
	goto k
K:
	F = D
	au = aq
O:
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(g)
	av = F + 2
	aw = au - 1
	if aw != 0 {
		F = av
		au = aw
		goto O
	}
	G = av
	ax = e & 248
	goto L
M:
	d = G
	ay = ax + 8
P:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+14))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+12))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+10))) = uint16(g)
	H = 8
	*(*uint16)(unsafe.Add(a, uint32(d+H))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+6))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+4))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+2))) = uint16(g)
	az = d + 16
	aA = ay - H
	if H < aA {
		d = az
		ay = aA
		goto P
	}
	I = az
	goto N
f:
	aC = 0
Q:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if a2 != 0 {
		goto b
	}
	if b <= 0 {
		goto d
	}
	aD = b & 3
	if aD == 0 {
		goto R
	}
	aE = aD
S:
	aF = aE - 1
	if aF != 0 {
		aE = aF
		goto S
	}
	aG = b & -4
T:
	if uint32(b) < 4 {
		goto d
	}
	aH = aG + 4
U:
	aI = 4
	aJ = aH - aI
	if aI < aJ {
		aH = aJ
		goto U
	}
d:
	aK = aC + h
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if aK < a3 {
		aC = aK
		goto Q
	}
	goto a
R:
	aG = b
	goto T
}
func Fn23048(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e int32
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+2116)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2114)) = uint8(d)
	b = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+2052)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1988)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1924)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1860)) = uint16(b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1850)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1788)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1724)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1660)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1596)) = uint16(b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1586)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1524)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1460)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1396)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1332)) = uint16(b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1322)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1260)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1196)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1132)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1068)) = uint16(b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1058)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+996)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+932)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+868)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+804)) = uint16(b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+794)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+732)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+668)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+604)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+540)) = uint16(b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+530)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+468)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+404)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+340)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+276)) = uint16(b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+266)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+204)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+140)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+76)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(b)
	c = 24307284
	*(*int32)(unsafe.Add(a, uint32(l0)+2048)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1984)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1920)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1856)) = c
	e = 23910368
	*(*int32)(unsafe.Add(a, uint32(l0)+1852)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+1784)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1720)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1656)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1592)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1588)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+1520)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1456)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1392)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1328)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1324)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+1256)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1192)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1064)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1060)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+992)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+928)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+864)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+800)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+796)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+728)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+664)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+400)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23910512
	return
}
func Fn23773(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, c, b, v, e, r, w, x, y, z, q, k, A, B, C, D int32
	var E, F, G, H, l, f, I, n, J, K, L, N, O, s, P, Q int32
	var R, S, i, T, U, V, W, X, Y, Z, aa, ab, ac, o, g, ad int32
	var p, ae, af, ag, ah, ai, aj, ak, al, am, j, an, t, h int32
	var d int64
	_, _ = N, ah
	u = m.G0
	c = u - 48
	m.G0 = c
	b = Fn25405(m, 164)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = d
	e = 23910656
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = 23912124
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+36))
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, r, -8, c+44)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 34359738371
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 23910656
	V = Fn23772(m, l0, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 34359738369
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = V
	X = Fn23772(m, l0, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 34359738370
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X
	Z = Fn23772(m, l0, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Z
	ab = Fn23772(m, l0, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	o = b + 104
	g = c + 4
	ad = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ad
	p = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	af = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	ag = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = p
	ah = Fn23711(m, c+4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aj {
		goto e
	}
	j = Fn25405(m, 16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if j == 0 {
		goto f
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(j))) = 23911872
	h = j
b:
	m.G0 = c + 48
	return h
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	h = 0
	goto b
d:
	q = -24
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = 3
	k = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 23910656
	A = Fn23772(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = A
	C = Fn23772(m, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C
	E = Fn23772(m, l0, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	G = Fn23772(m, l0, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	l = b + 4 + k*20
	f = c + 24
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = I
	n = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	L = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	N = Fn23711(m, c+24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	s = q + 4
	if s != 0 {
		q = s
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < P {
		goto h
	}
	i = Fn25405(m, 16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if i == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(i))) = 23911872
	h = i
	goto b
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	m.T0[R].(func(*base.Module, int32))(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = 0
	goto b
i:
	h = 0
	goto b
e:
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	m.T0[al].(func(*base.Module, int32))(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = 0
	goto b
f:
	h = 0
	goto b
}
func Fn23879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aV, aW, T, aX, aY, aZ, a0, U, f, y, V, z, a1, W, X, A int32
	var Y, B, a2, Z, a3, a4, aa, a5, ab, ac, a6, a7, ad, a8, a9, ae int32
	var ba, bb, C, bc, r, bd, be, af, g, ag, ah, ai, bf, aj, bg, bh int32
	var bi, ak, al, bj, am, c, D, an, E, bk, ao, ap, h, F, G, aq int32
	var ar, bl, bm, bn, as, at, au, bo, bp, bq, br, av, bs, bt, bu, bv int32
	var i, s, b, bw, H, aw, j, k, bx, l, ax, I, J, n, K, ay int32
	var by, bz, d, az, bA, aA, aB, bB, t, L, aC, aD, N, aE, u, aF int32
	var O, v, o, p, aG, bC, bD, aH, aI, aJ, e, aK, bE, aL, aM, bF int32
	var w, P, aN, q, aO, aP, x, bG, Q, R, aQ, aR, S, aS, aT, aU int32
	_ = bx
	if l2 == 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch aV {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	case 7:
		goto v
	default:
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = a0 | 64
	return
e:
	b = l0 + 9
	if i <= 49 {
		goto w
	}
	H = i
x:
	aw = 23915252
	j = l0 + 10
	k = H + b
	bx = base.B2i32(uint32(k) < uint32(j))
	if uint32(k) < uint32(j) {
		goto y
	}
	l = k
z:
	ax = 0
	if uint32(k) < uint32(j) {
		goto A
	}
	I = j
B:
	if uint32(b) < uint32(I) {
		goto C
	}
	aE = aw
	u = b
	aF = b
	O = ax
D:
	if uint32(u) < uint32(l) {
		goto E
	}
	aN = u
	q = O
F:
	if q != 0 {
		goto G
	}
c:
	return
h:
	i = f
	s = 1
	goto e
a:
	return
d:
	am = 9
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = l0 + am
	if 2 <= uint32(c) {
		goto H
	}
	h = D
	F = c
	G = am
I:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ar = F << 2
	bl = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[228])))
	if aq != bl {
		goto J
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[229]))))
	bn = bm - 1
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bn)
	if G < 10 {
		goto i
	}
	as = G - 9
	if as == 0 {
		goto i
	}
	base.MemoryFill(m, D, int32(9), as)
i:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	au = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = at - au
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	if at != bo-bp+au {
		goto a
	}
	if F == 0 {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bq != 1 {
		goto j
	}
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(br)
K:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bu + 1
	bv = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bv | 14368
	goto a
t:
	if 0 <= l2 {
		goto a
	}
	goto d
b:
	U = 9
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = l0 + U
	if 2 <= uint32(f) {
		goto L
	}
	A = U
	Y = f
	B = y
M:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Z = Y << 2
	a3 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[229])))
	if a2 != a3-1 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[228])))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(a4)
	if A < 10 {
		goto k
	}
	aa = A - 9
	if aa == 0 {
		goto k
	}
	base.MemoryFill(m, y, int32(0), aa)
k:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = 1
	ac = a5 + ab
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a6+ac <= a7+ab {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if a8 != 0 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a9 != 1 {
		goto f
	}
	if ad&112 != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if ba != 0 {
		goto N
	}
	C = ae
O:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bc <= C {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	al = 1024
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = al | bj
P:
	return
s:
	if l2 <= 5 {
		goto a
	}
	goto b
u:
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(l0)+8)))
	if 0 <= aZ {
		goto R
	}
	if 0 < l2 {
		goto b
	}
	goto a
o:
	aY = int32(*(*int8)(unsafe.Add(a, uint32(l0)+8)))
	if aY < 0 {
		goto S
	}
	if 0 < l2 {
		goto b
	}
	goto a
p:
	if 0 < l2 {
		goto b
	}
	goto a
q:
	if 4 < l2 {
		goto b
	}
	goto a
r:
	if 5 < l2 {
		goto b
	}
	if l2 != 5 {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if aX&1 != 0 {
		goto b
	}
	goto a
v:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	T = base.I32_rem_u_s(aW, int32(5))
	if base.B2i32(T != 1)&base.B2i32(l2 < 0) != 0 {
		goto d
	}
	if l2 <= 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	goto a
S:
	if l2 < 0 {
		goto d
	}
	goto a
R:
	if l2 < 0 {
		goto d
	}
	goto a
L:
	V = f + 8
	z = 0
T:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(z+y))))
	if a1 != 9 {
		goto h
	}
	W = 1
	X = z + W
	if f-1 != X {
		z = X
		goto T
	}
	A = V
	Y = W
	B = l0 + V
	goto M
f:
	r = ad & -128
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(bd)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch be {
	case 0:
		goto U
	default:
	case 5, 7:
		goto g
	case 6:
		goto V
	}
l:
	ak = r | 64
W:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ak)
	al = 2592
	goto Q
N:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = ae - bb + 1
	goto O
g:
	af = l0 + 9
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if 2 <= g {
		goto X
	}
	ah = g
	ai = af
Y:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ah<<2)+uint32(_consts[229]))))
	aj = 1
	bg = bf - aj
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(bg)
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bh - bi + aj
	ak = r
	goto W
U:
	if r&255 != 0 {
		goto g
	}
	goto l
V:
	if r&255 != 0 {
		goto l
	}
	goto g
X:
	ag = g - 1
	if ag != 0 {
		goto Z
	}
aa:
	ah = 1
	ai = l0 + g + 8
	goto Y
Z:
	base.MemoryFill(m, af, int32(9), ag)
	goto aa
H:
	an = c + 8
	E = 0
ab:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(E+D))))
	if bk != 0 {
		i = c
		s = -1
		goto e
	}
	ao = 1
	ap = E + ao
	if c-1 != ap {
		E = ap
		goto ab
	}
	h = l0 + an
	F = ao
	G = an
	goto I
J:
	i = c
	s = -1
	goto e
j:
	av = 1
	bs = aq - av
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bs)
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bt - av
	goto K
w:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[230]))))
	H = bw
	goto x
y:
	l = j
	goto z
A:
	I = k
	goto B
C:
	J = aw
	n = b
	K = b
	ay = ax
ac:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	d = ay + by + s*bz
	if uint32(d) <= 9 {
		goto ad
	}
	if 0 <= d {
		goto ae
	}
	aA = d + 100
	aB = int32(uint32(int32(uint32(aA)>>1)*26215) >> 17)
	bB = aB*246 + aA
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(bB)
	t = aB - 10
m:
	L = 1
	aC = J + L
	aD = K + L
	N = n + L
	if uint32(N) < uint32(I) {
		J = aC
		n = N
		K = aD
		ay = t
		goto ac
	}
	aE = aC
	u = N
	aF = aD
	O = t
	goto D
ad:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(d)
	t = 0
	goto m
ae:
	az = int32(uint32(int32(uint32(d)>>1)*26215) >> 17)
	bA = az*246 + d
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(bA)
	t = az
	goto m
E:
	v = aE
	o = u
	p = aF
	aG = O
af:
	if uint32(p) < uint32(b+H) {
		goto ag
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aH = v + 1
	aI = p
	aJ = s * bD
ah:
	e = aG + aJ
	if uint32(e) <= 9 {
		goto ai
	}
	if 0 <= e {
		goto aj
	}
	aL = e + 100
	aM = int32(uint32(int32(uint32(aL)>>1)*26215) >> 17)
	bF = aM*246 + aL
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bF)
	w = aM - 10
n:
	P = o + 1
	if uint32(P) < uint32(l) {
		v = aH
		o = P
		p = aI
		aG = w
		goto af
	}
	aN = P
	q = w
	goto F
ag:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aH = v
	aI = p + 1
	aJ = bC
	goto ah
ai:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(e)
	w = 0
	goto n
aj:
	aK = int32(uint32(int32(uint32(e)>>1)*26215) >> 17)
	bE = aK*246 + e
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bE)
	w = aK
	goto n
ak:
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(q)
	goto c
G:
	if 0 < q {
		goto ak
	}
	aO = 1
	if uint32(b) < uint32(l) {
		goto al
	}
	aS = aO
	aT = b
am:
	aU = aS + (q ^ -1)
	if aU == 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(aU)
	goto c
al:
	aP = aO
	x = b
an:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	Q = 9
	R = aP - bG + Q
	aQ = base.B2i32(Q < R)
	if Q < R {
		goto ao
	}
	aR = R
ap:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(aR)
	S = x + 1
	if uint32(S) < uint32(l) {
		aP = aQ
		x = S
		goto an
	}
	aS = aQ
	aT = S
	goto am
ao:
	aR = 0
	goto ap
	goto c
}
func Fn24100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aQ, e, aR, aS, aT, aU, W, aV, b, y, c, aW, X, g, Y, aX int32
	var Z, aY, aa, ab, aZ, ac, z, a0, ad, j, A, ae, a1, B, af, ag int32
	var ah, C, ai, k, a2, aj, ak, l, h, a3, a4, al, a5, am, an, a6 int32
	var a7, n, D, a8, E, F, G, a9, ao, ba, f, H, bb, I, ap, J int32
	var aq, ar, o, bc, bd, d, be, K, bf, p, as, at, bg, bh, bi, bj int32
	var bk, bl, bm, au, q, r, L, s, bn, N, bo, t, av, aw, O, ax int32
	var ay, az, aA, aB, aC, aD, aE, bp, aF, aG, u, P, aH, bq, Q, v int32
	var aI, aJ, R, aK, w, br, aL, aM, aN, aO, bs, S, T, aP, bt, i int32
	var x, U, bu, bv, bw, bx int32
	var V int64
	_, _, _, _ = a6, bc, bg, bi
	aQ = m.G0
	e = aQ - 80
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = 0
	aR = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(aR)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 24307284
	aS = Fn25405(m, 40)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = V
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = V
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = V
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+122)) = uint8(aU)
	W = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+120)) = uint16(W)
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = 42949672960
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aS
	aV = *(*int32)(unsafe.Add(a, uint32(l4)))
	if W < aV {
		goto a
	}
	b = l2 + l3<<6
	y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if uint32(y) <= 31 {
		goto i
	}
	c = l0 + 4
	aW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = base.I32_extend16_s(y)
	if X < 0 {
		goto j
	}
	g = X >> 5
k:
	if g == 0 {
		goto c
	}
	Y = b + 6
	aX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if y&2 != 0 {
		goto l
	}
	Z = aX
m:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if aY != 37 {
		goto c
	}
	aa = 58
	ab = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if ac&2 != 0 {
		goto n
	}
	z = aZ
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = base.I32_extend16_s(ac)
	if ad < 0 {
		goto p
	}
	j = ad >> 5
q:
	if ab < j {
		goto r
	}
	A = j
s:
	ae = 0
	a1 = m.G0
	B = a1 - 16
	m.G0 = B
	*(*uint16)(unsafe.Add(a, uint32(B)+14)) = uint16(aa)
	af = j - A
	if g < af {
		goto t
	}
	ag = af
u:
	ah = 0
	if ah <= g {
		goto v
	}
	C = ah
w:
	if C <= 0 {
		l = ae
		goto d
	}
	ai = C << 1
	k = z + A<<1
x:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if aa == a2 {
		goto y
	}
	aj = 2
	ak = ai - aj
	if ak != 0 {
		ai = ak
		k = k + aj
		goto x
	}
	l = ae
d:
	m.G0 = B + 16
	if l != 0 {
		goto z
	}
	h = -1
A:
	if h <= 1 {
		goto B
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a3&1 != 0 {
		goto C
	}
D:
	al = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if am < al {
		goto E
	}
	an = am >> 5
F:
	a6 = Fn26684(m, c, al, an, b, 0, h)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	n = h
	D = h<<1 + 2
G:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if E < 0 {
		goto H
	}
	F = E >> 5
I:
	if n < F {
		goto J
	}
	J = n
K:
	if J == 2147483647 {
		goto L
	}
	o = 0
	bc = Fn26644(m, b, o, J, o, o, o)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
M:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if 31 < uint32(bl) {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9
a:
	m.G0 = e + 80
	return l0
b:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9
	goto a
N:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if au < 0 {
		goto P
	}
	q = au >> 5
Q:
	r = q & (q >> 31)
	L = q - r
	s = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if s&1 != 0 {
		aD = -1
		goto R
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if s&2 != 0 {
		goto S
	}
	N = bn
T:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s < 0 {
		goto U
	}
	t = s >> 5
V:
	if r < t {
		goto W
	}
	av = t
X:
	aw = 0
	if aw <= r {
		goto Y
	}
	O = aw
Z:
	ax = t - O
	if L < ax {
		goto aa
	}
	ay = ax
ab:
	az = 0
	if az <= L {
		goto ac
	}
	aA = az
ad:
	aB = Fn26890(m, N+O<<1, aA, 23920928, 2)
	a = m.M
	if aB != 0 {
		goto ae
	}
	aC = -1
af:
	aD = aC
R:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+121)) = uint8(base.B2i32(aD != aE))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if aF < aE {
		goto ag
	}
	aG = aF >> 5
ah:
	u = 8
	P = aG - u
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if aH&1 != 0 {
		goto ai
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = base.I32_extend16_s(aH)
	if Q < 0 {
		goto aj
	}
	v = Q >> 5
ak:
	if P < v {
		goto al
	}
	aI = v
am:
	aJ = 0
	if aJ <= P {
		goto an
	}
	R = aJ
ao:
	aK = v - R
	if u < aK {
		goto ap
	}
	w = aK
aq:
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aL = 23920944
	if u != w {
		goto ar
	}
	aM = 1
	if w == 0 {
		S = aM
		goto e
	}
	if Q&2 != 0 {
		goto as
	}
	aN = br
at:
	aO = R<<1 + aN
	if aO == aL {
		S = aM
		goto e
	}
	bs = Fn26903(m, aO, aL, w)
	a = m.M
	S = base.B2i32(bs == 0)
e:
	T = S
f:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 23920944
	if T == 0 {
		goto a
	}
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+122)) = uint8(aP)
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if i < aP {
		goto au
	}
	x = i >> 5
av:
	U = x - 8
	if U != 0 {
		goto g
	}
	if i&1 == 0 {
		goto g
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bu&1 != 0 {
		goto aw
	}
ax:
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 23920910
	d = e + 16
	be = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(be)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	K = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if K == 0 {
		goto ay
	}
	p = Fn26892(m, K)
	a = m.M
	as = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if p <= 1023 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	at = as | -32
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p + 1
aB:
	bg = Fn26641(m, c, d, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	bi = Fn26647(m, d)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bk
	goto M
j:
	g = aW
	goto k
l:
	Z = Y
	goto m
n:
	z = b + 6
	goto o
p:
	j = a0
	goto q
r:
	A = ab
	goto s
t:
	ag = g
	goto u
v:
	C = ag
	goto w
y:
	l = k
	goto d
z:
	h = (l - z) >> 1
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9
	goto a
C:
	a4 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(a4)
	goto D
E:
	an = a5
	goto F
H:
	F = a8
	goto I
J:
	G = n + 1
	if uint32(G) < uint32(F) {
		goto aC
	}
	f = 65535
aD:
	H = 0
	if f < H {
		I = H
		goto h
	}
	if uint32(f) <= 255 {
		goto aE
	}
	if 27 < uint32(f-8206) {
		I = H
		goto h
	}
	I = base.B2i32(uint32(f-8232) < 4294967272)
h:
	ap = I
aF:
	if ap != 0 {
		n = G
		D = D + 2
		goto G
	}
	J = G
	goto K
aC:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if E&2 != 0 {
		goto aG
	}
	ao = a9
aH:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(ao+D))))
	f = ba
	goto aD
aG:
	ao = Y
	goto aH
aE:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[231]))))
	ap = int32(uint32(bb)>>2) & 1
	goto aF
L:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if aq&1 != 0 {
		goto aI
	}
	ar = aq & 30
aJ:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ar)
	goto O
aI:
	ar = 2
	goto aJ
ay:
	bf = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bf)
	goto aB
az:
	at = as&31 | p<<5
	goto aA
P:
	q = bm
	goto Q
S:
	N = l0 + 10
	goto T
U:
	t = bo
	goto V
W:
	av = r
	goto X
Y:
	O = av
	goto Z
aa:
	ay = L
	goto ab
ac:
	aA = ay
	goto ad
ae:
	aC = (aB - N) >> 1
	goto af
ag:
	aG = bp
	goto ah
ai:
	T = 0
	goto f
aj:
	v = bq
	goto ak
al:
	aI = P
	goto am
an:
	R = aI
	goto ao
ap:
	w = u
	goto aq
ar:
	T = 0
	goto f
as:
	aN = l0 + 10
	goto at
g:
	if uint32(x) < 8 {
		goto a
	}
	if x <= 1031 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = U
	bx = i | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(bx)
	goto a
au:
	x = bt
	goto av
aw:
	bv = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bv)
	goto ax
aK:
	bw = i&31 | U<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(bw)
	goto a
}
func Fn24220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 float64) float64 {
	a := m.M
	var c, L, b, k, N, d, O, l, n, o, P, Q, R, S, T, p int32
	var U, g, V, q, W, r, X, s, Y, Z, aa, e, ab, i, ac, t int32
	var ad, f, ae, u, af, ag, v, ah, w, x, ai, aj, ak, y, z, A int32
	var al, am, an, ao, ap, aq, ar, as, B, C, D, E, at, F, au, av int32
	var aw, j, ax, G, ay, az, aA, aB, aC, aD, aE, aF, H, aG, aH, aI int32
	var aJ, aK, aL, aM, aN int32
	var I, aO, J, aP, K, h float64
	_, _, _, _, _ = ai, av, aH, aK, aM
	c = 0
	I = float64(0)
	L = m.G0
	b = L - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	k = b + 188
	N = m.G0
	d = N - 16
	m.G0 = d
	O = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if l < c {
		goto g
	}
	n = l >> 5
h:
	if n == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+100))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		e = c
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	p = Fn24438(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if p == 0 {
		goto j
	}
	g = Fn24544(m, p, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if g == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	q = Fn24198(m, g, d+12)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if uint32(q) <= 65535 {
		goto d
	}
	s = q
l:
	Y = Fn24195(m, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn24872(m, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = base.B2i32(s == -1)
b:
	m.G0 = d + 16
	if e == 0 {
		goto m
	}
	if l6 == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23988876
	j = Fn23174(m, b+80)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+100))
	aA = m.T0[az].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l6)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+40))
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32, float64, float64, int32, int32, int32, int32) int32)(m, l6, l1, b+12, l3, l9, aA, l7, l8, j)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if H == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = H
	aO = *(*float64)(unsafe.Add(a, uint32(j)+8))
	J = aO
o:
	aH = Fn23181(m, j)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	h = J
c:
	m.G0 = b + 192
	return h
g:
	n = O
	goto h
i:
	e = 1
	goto b
a:
	return float64(0)
j:
	*(*int32)(unsafe.Add(a, uint32(k))) = 7
	e = c
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(k))) = 7
	e = c
	goto b
d:
	r = Fn24198(m, g, d+12)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if uint32(r) < 65536 {
		goto d
	}
	s = r
	goto l
f:
	aM = Fn23181(m, i)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	h = K
	goto c
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = aJ + f
	aP = *(*float64)(unsafe.Add(a, uint32(i)+8))
	aK = Fn26647(m, b+12)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	K = aP
	goto f
m:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if 0 < ab {
		h = I
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 23988876
	i = Fn23174(m, b+80)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	t = Fn24221(m, l0, l1, l4, l2, b+76)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if 0 <= t {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = 0
	K = I
	goto f
q:
	f = t
s:
	ae = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24307284
	u = b + 12
	af = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if af&1 != 0 {
		goto t
	}
u:
	v = 0
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	w = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	if w < v {
		goto v
	}
	x = w >> 5
w:
	ai = Fn26684(m, b+12, v, x, l1, 0, f)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	if y < 0 {
		goto x
	}
	z = y >> 5
y:
	if 0 < z {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	F = Fn24221(m, l0, l1, l4, at+f, b+76)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = Fn26647(m, b+12)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if 0 <= F {
		f = F
		goto s
	}
	goto r
t:
	ag = 2
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(ag)
	goto u
v:
	x = ah
	goto w
x:
	z = ak
	goto y
z:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	al = *(*int32)(unsafe.Add(a, uint32(A)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+100))
	an = m.T0[am].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l6)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32, float64, float64, int32, int32, int32, int32) int32)(m, l6, b+12, b+176, l3, l9, an, l7, l8, i)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if B == f {
		goto B
	}
	C = 0
C:
	if C != 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if 0 < D {
		goto D
	}
	E = B
E:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = E
	goto A
B:
	C = ar
	goto C
D:
	E = D
	goto E
n:
	h = l3
	goto c
e:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = aG
	J = float64(0)
	goto o
}
func Fn24506(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, ap, f, aq, H, ar, as, at, au, av, l, I, n, aw, ax, ay int32
	var t, az, aA, aB, u, v, w, J, K, L, N, g, O, P, Q, R int32
	var S, aC, aD, x, aE, T, aF, U, y, o, V, W, aG, X, aH, Y int32
	var z, aI, A, Z, aJ, aa, aK, p, h, i, aL, j, aM, aN, B, aO int32
	var aP, aQ, C, D, ab, aR, aS, ac, ad, b, aT, E, q, aU, aV, ae int32
	var aW, c, af, aX, ag, aY, r, ah, aZ, ai, a0, aj, a1, ak, a2, al int32
	var am, an, a3, k, s, F, ao, a4, a5, a6, G, a7, a8, a9, d int32
	e = 0
	ap = m.G0
	f = ap - 16
	m.G0 = f
	if l0 == l1 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = 4
	ar = *(*int32)(unsafe.Add(a, uint32(aq-H)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(at-H)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if base.B2i32(as == av) == 0 {
		d = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if I != aw {
		g = e
		goto c
	}
	if I&12 != 0 {
		goto l
	}
m:
	t = *(*int32)(unsafe.Add(a, uint32(l)+44))
	az = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if t != az {
		g = e
		goto c
	}
	if t <= 0 {
		g = 1
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)+40))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+40))
	u = t - 1
	v = aB
	w = aA
n:
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	L = base.B2i32(J == K)
	if J != K {
		g = L
		goto c
	}
	N = 4
	if u != 0 {
		u = u - 1
		v = v + N
		w = w + N
		goto n
	}
	g = L
c:
	if g == 0 {
		d = e
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if O == P {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(O)+16))
	R = 0
	S = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if base.B2i32(Q == R)^base.B2i32(S == R) != 0 {
		d = e
		goto a
	}
	if Q != 0 {
		goto p
	}
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if S != 0 {
		goto r
	}
s:
	T = 1
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = 24
	y = aF + U
	o = x + U
	V = 0
	W = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if W&T != 0 {
		goto t
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if X&1 != 0 {
		p = V
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)+8))
	Y = base.I32_extend16_s(W)
	if Y < 0 {
		goto u
	}
	z = Y >> 5
v:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+8))
	A = base.I32_extend16_s(X)
	if A < 0 {
		goto w
	}
	Z = A >> 5
x:
	if z != Z {
		p = V
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if A&2 != 0 {
		goto y
	}
	aa = aJ
z:
	aK = Fn26659(m, y, aa, z)
	a = m.M
	p = base.B2i32(aK != 0)
f:
	if p&1 != 0 {
		d = T
		goto a
	}
h:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	i = Fn24507(m, l0, f+12)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	j = Fn24507(m, l1, f+12)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aN <= 0 {
		goto A
	}
	if j == 0 {
		G = h
		goto B
	}
	ao = h
C:
	a4 = Fn26540(m, j)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	Fn24872(m, a4)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	G = ao
B:
	if i == 0 {
		d = G
		goto a
	}
	a7 = Fn26540(m, i)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	Fn24872(m, a7)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	d = G
a:
	m.G0 = f + 16
	return d
k:
	d = 1
	goto a
l:
	ax = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ax != ay {
		g = e
		goto c
	}
	goto m
o:
	d = 1
	goto a
p:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+28)))
	if uint32(aD) < 32 {
		goto h
	}
	goto q
r:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(x)+28)))
	if uint32(aE) < 32 {
		goto h
	}
	goto s
t:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	p = aG
	goto f
u:
	z = aH
	goto v
w:
	Z = aI
	goto x
y:
	aa = x + 30
	goto z
b:
	return 0
A:
	B = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if B != aO {
		s = h
		goto d
	}
	if 0 < B {
		goto D
	}
E:
	b = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if b != 0 {
		goto F
	}
	E = 0
G:
	q = *(*int32)(unsafe.Add(a, uint32(j)+44))
	if q != 0 {
		goto H
	}
	if E == 0 {
		goto i
	}
	F = 0
j:
	ao = F
	goto C
d:
	F = s
	goto j
D:
	aP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	C = aP
	D = aQ
	ab = B
I:
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if aR != aS {
		s = h
		goto d
	}
	ac = 4
	ad = ab - 1
	if ad != 0 {
		C = C + ac
		D = D + ac
		ab = ad
		goto I
	}
	goto E
F:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = base.B2i32(aT != 0)
	goto G
i:
	if b == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aV == 0 {
		goto g
	}
	ae = 0
	aW = m.G0
	c = aW - 16
	m.G0 = c
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if af != aX {
		k = ae
		goto e
	}
	ag = 1
	aY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aY == 0 {
		k = ag
		goto e
	}
	if af <= 0 {
		k = ag
		goto e
	}
	r = 0
	ah = ae
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(aZ+r)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ai
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(a0+r)))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	ak = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, c+4, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	al = 0
	am = base.B2i32(ak != al)
	if ak == al {
		k = am
		goto e
	}
	an = ah + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if an < a3 {
		r = r + 4
		ah = an
		goto J
	}
	k = am
e:
	m.G0 = c + 16
	if k != 0 {
		goto g
	}
	F = 0
	goto j
H:
	aU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if E^base.B2i32(aU != 0) != 0 {
		s = h
		goto d
	}
	goto i
g:
	s = 1
	goto d
}
func Fn25329(m *base.Module) {
	a := m.M
	var W, b, X, u, p, Y, Z, v, w, x, aa, j, ab, ac, ad, ae int32
	var af, ag, ah, y, ai, h, aj, i, ak, al, am, z, an, ao, ap, aq int32
	var k, g, A, c, ar, as, B, q, r, C, at, D, E, F, G, H int32
	var I, J, d, e, K, au, L, av, N, aw, O, ax, l, ay, az, aA int32
	var aB, P, aC, f, aD, aE, aF, s, Q, R, aG, S, aH, T, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, U, aQ, aR, aS, aT, n, o, aU, aV, aW int32
	var aX, aY, aZ, a0, t, a1, a2, a3, V, a4 int32
	var a5 int64
	_ = an
	W = m.G0
	b = W - 144
	m.G0 = b
	Fn24923(m, 19, 17397)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	p = Fn26366(m, 15812, 15813, u, b+132)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[232])) = p
	Z = *(*int32)(unsafe.Add(a, uint32(b)+132))
	v = 0
	if p != 0 {
		goto h
	}
	w = v
i:
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 15796
	x = Fn25405(m, 24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if x != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, _consts[233])) = 0
	ag = *(*int32)(unsafe.Add(a, _consts[232]))
	Fn26371(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[232])) = 0
d:
	m.G0 = b + 144
	return
a:
	return
h:
	w = base.B2i32(Z <= v)
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[232])) = 0
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 16950
	y = Fn26805(m, 0, 23947992, b+132)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	h = Fn26792(m, y, 23948114, 0, b+132)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	i = b + 20
	base.MemoryFill(m, i, int32(0), int32(112))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if 0 < ak {
		goto b
	}
n:
	if h == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+104))
	am = *(*int32)(unsafe.Add(a, uint32(h)+108))
	z = base.B2i32(al < am-1)
p:
	if z == 0 {
		goto b
	}
	an = Fn26780(m, h, i, b+132)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if 0 < ap {
		goto b
	}
	if i == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	k = aq
r:
	g = Fn27955(m, k)
	a = m.M
	A = g << 1
	c = Fn25405(m, A+2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if c == 0 {
		goto s
	}
	if g <= 0 {
		goto e
	}
	B = g & 7
	if B == 0 {
		goto t
	}
	q = k
	r = c
	C = B
u:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(at)
	D = r + 2
	E = 1
	F = q + E
	G = C - E
	if G != 0 {
		q = F
		r = D
		C = G
		goto u
	}
	H = F
	I = D
	J = g & -8
v:
	if uint32(g) < 8 {
		goto e
	}
	d = H
	e = I
	K = J + 8
w:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(au)
	L = 2
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	*(*uint16)(unsafe.Add(a, uint32(e+L))) = uint16(av)
	N = 4
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d+L))))
	*(*uint16)(unsafe.Add(a, uint32(e+N))) = uint16(aw)
	O = 6
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	*(*uint16)(unsafe.Add(a, uint32(e+O))) = uint16(ax)
	l = 8
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d+N))))
	*(*uint16)(unsafe.Add(a, uint32(e+l))) = uint16(ay)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	*(*uint16)(unsafe.Add(a, uint32(e+10))) = uint16(az)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d+O))))
	*(*uint16)(unsafe.Add(a, uint32(e+12))) = uint16(aA)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	*(*uint16)(unsafe.Add(a, uint32(e+14))) = uint16(aB)
	P = K - l
	if l < P {
		d = d + l
		e = e + 16
		K = P
		goto w
	}
e:
	aC = 0
	*(*uint16)(unsafe.Add(a, uint32(c+A))) = uint16(aC)
	f = Fn25405(m, 64)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if f != 0 {
		goto x
	}
	U = 1
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if 0 < aQ {
		n = U
		o = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 7
	n = U
	o = c
c:
	Fn25407(m, o)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aV <= 0 {
		goto n
	}
b:
	Fn26767(m, h)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn26767(m, y)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if 0 < aY {
		goto y
	}
z:
	Fn26767(m, i)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto d
k:
	j = Fn26999(m, x, 0, 16953, b+132)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[233])) = j
	ac = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ac <= 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	m.T0[ae].(func(*base.Module, int32))(m, j)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto l
o:
	z = 0
	goto p
q:
	k = 0
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 7
	Fn25407(m, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
t:
	H = k
	I = c
	J = g
	goto v
f:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	m.T0[aS].(func(*base.Module, int32))(m, f)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	n = aI
	o = c
	goto c
x:
	aE = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(f))) = 24307284
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if aF == 0 {
		goto A
	}
	s = c + 2
	Q = 0
B:
	R = Q + 1
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if aG != 0 {
		s = s + 2
		Q = R
		goto B
	}
	S = R
C:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	Fn26687(m, f, b+8)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aI = base.B2i32(0 < T)
	if 0 < T {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[232]))
	aK = Fn26376(m, aJ, f)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, _consts[232]))
	Fn26378(m, aM, f, c, b+132)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[233]))
	Fn27005(m, aO, c, b+132)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	n = 0
	o = 0
	goto c
A:
	S = 0
	goto C
y:
	aZ = *(*int32)(unsafe.Add(a, _consts[232]))
	Fn26371(m, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[233]))
	if t != 0 {
		goto D
	}
g:
	V = 0
	*(*int32)(unsafe.Add(a, _consts[233])) = V
	*(*int32)(unsafe.Add(a, _consts[232])) = V
	goto z
D:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	m.T0[a2].(func(*base.Module, int32))(m, t)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn26181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var d, H, ab, ac, ad, ae, I, J, y, af, ag, ah, l, K, L, N int32
	var ai, aj, z, j, k, s, t, O, P, u, b, c, v, Q, R, S int32
	var A, B, T, p, q, U, g, V, h, C, ak, W, X, al, D, am int32
	var E, F, an, w, x, Y, e, n, ao, r, Z, i, f, G, aa, o int32
	_ = an
	d = 0
	if l0 == d {
		o = d
		goto b
	}
	H = l1 >> 10
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ab <= H {
		o = d
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = l0 + ae
	J = 3
	y = 1
	af = int32(*(*uint16)(unsafe.Add(a, uint32(I+H<<(uint(y)%32)))))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(I+int32(uint32(l1)>>(uint(J)%32))&126+af<<(uint(y)%32)))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l0+ad+ag<<(uint(J)%32)+l1&15<<(uint(y)%32)))))
	l = *(*int32)(unsafe.Add(a, uint32(l0+ac+ah<<2)))
	if l == 0 {
		o = d
		goto b
	}
	if uint32(l) <= 2031615 {
		goto f
	}
	if l&536870912 != 0 {
		o = d
		goto b
	}
	if base.B2i32(l7 == 0)&(base.B2i32(uint32(l) < 1073741824)&base.B2i32(uint32(l1-63744) < 4294960896))&base.B2i32(uint32(l1-1114112) < 4294836224) != 0 {
		o = d
		goto b
	}
	G = l
	aa = 2
g:
	if G == -2147483647 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = G
	o = aa
b:
	return o
a:
	if f != 0 {
		G = i
		aa = f
		goto g
	}
	return 0
i:
	if l8 != 0 {
		i = b
		f = c
		goto a
	}
	Z = j + k
	if 19 < Z {
		i = b
		f = c
		goto a
	}
	return -2 - Z
f:
	K = base.B2i32(l7 == 0)
	L = l1 - 63744
	N = l1 - 1114112
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = l
	j = d
	k = d
	s = d
	t = d
j:
	O = l0 + aj + z<<1
	P = l0 + ai + z<<2
	u = *(*int32)(unsafe.Add(a, uint32(P)))
	if u == 0 {
		b = s
		c = t
		goto d
	}
	if u&536870912 != 0 {
		b = s
		c = t
		goto d
	}
	if base.B2i32(uint32(u) < 1073741824)&(K&(base.B2i32(uint32(L) < 4294960896)&base.B2i32(uint32(N) < 4294836224))) != 0 {
		b = s
		c = t
		goto d
	}
	b = u
	c = j + k + 2
d:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if j < l3 {
		goto k
	}
	if l5 <= k {
		goto i
	}
	R = 1
	S = l4 + k<<(uint(R)%32)
	A = j
	B = k + R
l:
	T = 2
	p = O + T
	q = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	U = 0
	if uint32(v) < uint32(T) {
		e = U
		n = v
		goto c
	}
	g = U
	V = v
	h = v
m:
	if uint32(V) <= 4 {
		goto n
	}
	E = base.I32_div_s(g+h, int32(2))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(p+E<<1))))
	an = base.B2i32(uint32(q&65535) < uint32(F))
	if uint32(q&65535) < uint32(F) {
		goto o
	}
	w = h
p:
	if uint32(q&65535) < uint32(F) {
		goto q
	}
	x = E
r:
	Y = w - x
	if 1 < Y {
		g = x
		V = Y
		h = w
		goto m
	}
	e = x
	n = w
c:
	if n <= e {
		i = b
		f = c
		goto a
	}
	if e < 0 {
		i = b
		f = c
		goto a
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(p+e<<1))))
	if ao != q&65535 {
		i = b
		f = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(P+4+e<<2)))
	if uint32(r) < 16777216 {
		z = r
		j = A
		k = B
		s = b
		t = c
		goto j
	}
	if r&536870912 != 0 {
		i = b
		f = c
		goto a
	}
	if base.B2i32(uint32(r) < 1073741824)&base.B2i32(uint32(L) < 4294960896)&K&base.B2i32(uint32(N) < 4294836224) != 0 {
		i = b
		f = c
		goto a
	}
	i = r
	f = A + B + 2
	goto a
k:
	Q = 1
	S = l2 + j<<(uint(Q)%32)
	A = j + Q
	B = k
	goto l
n:
	C = q & 65535
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(p+g<<1))))
	if uint32(C) <= uint32(ak) {
		e = g
		n = h
		goto c
	}
	W = 1
	X = g + W
	al = int32(*(*uint16)(unsafe.Add(a, uint32(p+X<<(uint(W)%32)))))
	if uint32(C) <= uint32(al) {
		goto s
	}
	D = g + 2
	if h <= D {
		goto e
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(p+D<<1))))
	if uint32(am) < uint32(C) {
		goto e
	}
	e = D
	n = h
	goto c
s:
	e = X
	n = h
	goto c
e:
	e = g + 3
	n = h
	goto c
o:
	w = E
	goto p
q:
	x = g
	goto r
h:
	return 1
}
func Fn26231(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, G, v, b, l, aX, w, x, am, H, i, I, J, K, L, aY int32
	var N, O, y, P, Q, R, S, T, aZ, U, V, W, z, X, Y, Z int32
	var aa, ab, n, A, e, an, ao, ac, ap, ad, a0, ae, aq, ar, as, at int32
	var au, av, c, aw, d, a1, ax, a2, ay, a3, az, a4, aA, a5, aB, a6 int32
	var aC, a7, aD, a8, B, aE, aF, af, a9, ba, aG, aH, aI, g, ag, o int32
	var p, f, j, k, C, q, aJ, h, aK, aL, aM, aN, bb, ah, aO, bc int32
	var bd, r, D, ai, aP, be, s, E, aj, aQ, bf, t, F, ak, aR, bg int32
	var aS, aT, aU, aV, bh, bi, bj, aW, u, bk int32
	al = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(G) < uint32(v) {
		goto j
	}
k:
	return
j:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if aX == 1 {
		goto l
	}
	af = l
m:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(af)+56))
	if aG != 0 {
		goto n
	}
	aH = al
	aI = 0
o:
	g = ba
	ag = aI
	o = a9
	p = aG
	f = aH
	j = G
	k = al
d:
	if ag == 0 {
		goto p
	}
	if uint32(v) <= uint32(f) {
		goto q
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if aJ&64512 != 56320 {
		aU = p
		aV = f
		goto e
	}
	h = p<<10 + aJ - 56613888
	aK = f
	aL = f + 2
r:
	aM = int32(uint32(h) >> 8)
	aN = int32(uint32(h)>>16) & 31
	if uint32(g) < uint32(b) {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aO = int32(*(*int8)(unsafe.Add(a, uint32(ah)+63)))
	bc = aO + 1
	*(*uint8)(unsafe.Add(a, uint32(ah)+63)) = uint8(bc)
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(ah+aO+76))) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	r = g
	D = o
t:
	if uint32(b) <= uint32(r) {
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(D))) = k
	s = r + 1
	E = D + 4
v:
	if uint32(b) <= uint32(s) {
		goto w
	}
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	t = s + 1
	F = E + 4
x:
	if uint32(b) <= uint32(t) {
		goto y
	}
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(F))) = k
	aS = t + 1
	aT = F + 4
z:
	g = aS
	ag = 0
	o = aT
	p = h
	f = aK
	j = aL
	k = k + base.B2i32(h&2031616 != 0) + 1
	goto d
l:
	w = 24290712
	x = 4
	am = l0 + 16
	H = l0 + 24
	i = *(*int32)(unsafe.Add(a, uint32(am)))
	if H == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 0 {
		goto f
	}
	if uint32(i) < uint32(b) {
		goto A
	}
	Y = w
	Z = i
	aa = x
	ab = I
g:
	*(*int32)(unsafe.Add(a, uint32(H))) = ab
	n = Y
	A = Z
	e = aa
b:
	*(*int32)(unsafe.Add(a, uint32(am))) = A
	if 0 < e {
		goto B
	}
C:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aF)+52)) = 0
	af = aF
	goto m
A:
	Q = w
	R = x
	S = i
	T = I
D:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(T))) = -1
	U = 1
	V = R - U
	W = T + 4
	z = S + U
	X = Q + U
	if uint32(R) < 2 {
		Y = X
		Z = z
		aa = V
		ab = W
		goto g
	}
	if uint32(z) < uint32(b) {
		Q = X
		R = V
		S = z
		T = W
		goto D
	}
	Y = X
	Z = z
	aa = V
	ab = W
	goto g
f:
	if uint32(b) <= uint32(i) {
		goto E
	}
	J = w
	K = x
	L = i
F:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(aY)
	N = 1
	O = K - N
	y = L + N
	P = J + N
	if uint32(K) < 2 {
		n = P
		A = y
		e = O
		goto b
	}
	if uint32(y) < uint32(b) {
		J = P
		K = O
		L = y
		goto F
	}
	n = P
	A = y
	e = O
	goto b
E:
	n = w
	A = i
	e = x
	goto b
B:
	if l == 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(l)+63)) = uint8(e)
	an = l + 76
	ao = e & 7
	if ao == 0 {
		goto G
	}
	ac = n
	ap = ao
	ad = an
H:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(a0)
	ae = 1
	aq = ad + ae
	ar = ac + ae
	as = ap - ae
	if as != 0 {
		ac = ar
		ap = as
		ad = aq
		goto H
	}
	at = ar
	au = aq
	av = e & -8
I:
	if uint32(e) < 8 {
		goto h
	}
	c = at
	aw = av + 8
	d = au
J:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(a1)
	ax = 1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+ax))))
	*(*uint8)(unsafe.Add(a, uint32(d+ax))) = uint8(a2)
	ay = 2
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c+ay))))
	*(*uint8)(unsafe.Add(a, uint32(d+ay))) = uint8(a3)
	az = 3
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+az))))
	*(*uint8)(unsafe.Add(a, uint32(d+az))) = uint8(a4)
	aA = 4
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aA))))
	*(*uint8)(unsafe.Add(a, uint32(d+aA))) = uint8(a5)
	aB = 5
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aB))))
	*(*uint8)(unsafe.Add(a, uint32(d+aB))) = uint8(a6)
	aC = 6
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aC))))
	*(*uint8)(unsafe.Add(a, uint32(d+aC))) = uint8(a7)
	aD = 7
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aD))))
	*(*uint8)(unsafe.Add(a, uint32(d+aD))) = uint8(a8)
	B = 8
	aE = aw - B
	if B < aE {
		c = c + B
		aw = aE
		d = d + B
		goto J
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	goto C
G:
	at = n
	au = an
	av = e
	goto I
n:
	*(*int32)(unsafe.Add(a, uint32(af)+56)) = 0
	aH = G
	aI = 1
	goto o
a:
	if uint32(v) <= uint32(u) {
		goto c
	}
	if uint32(g) < uint32(b) {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bk {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	goto k
K:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	u = aW
	goto a
i:
	goto K
q:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bi)+56)) = p
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bj != 0 {
		aW = f
		goto i
	}
	u = f
	goto a
e:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bh)+56)) = aU
	aW = aV
	goto i
p:
	if uint32(v) <= uint32(j) {
		goto L
	}
	if uint32(b) <= uint32(g) {
		goto M
	}
	C = j + 2
	q = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if q&63488 != 55296 {
		h = q
		aK = C
		aL = C
		goto r
	}
	if q&56320 != 55296 {
		aU = q
		aV = C
		goto e
	}
	ag = 1
	p = q
	f = C
	goto d
L:
	u = j
	goto a
M:
	u = j
	goto a
s:
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(o))) = k
	r = g + 1
	D = o + 4
	goto t
u:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = int32(*(*int8)(unsafe.Add(a, uint32(ai)+63)))
	be = aP + 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+63)) = uint8(be)
	*(*uint8)(unsafe.Add(a, uint32(ai+aP+76))) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	s = r
	E = D
	goto v
w:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(aj)+63)))
	bf = aQ + 1
	*(*uint8)(unsafe.Add(a, uint32(aj)+63)) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(aj+aQ+76))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	t = s
	F = E
	goto x
y:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aR = int32(*(*int8)(unsafe.Add(a, uint32(ak)+63)))
	bg = aR + 1
	*(*uint8)(unsafe.Add(a, uint32(ak)+63)) = uint8(bg)
	*(*uint8)(unsafe.Add(a, uint32(ak+aR+76))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	aS = t
	aT = F
	goto z
}
func Fn26234(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, o, s, t, i, af, J, ag, K, L, ah, N, O, A, p, b int32
	var c, d, e, j, P, Q, R, B, C, S, u, T, U, D, E, V int32
	var v, W, F, G, H, I, k, w, x, y, X, Y, g, f, h, q int32
	var ai, Z, aa, ab, aj, ak, l, n, r, al, ac, ad, ae int32
	z = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = o + 37
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = int32(*(*int8)(unsafe.Add(a, uint32(o)+36)))
	if K <= z {
		goto e
	}
	if uint32(t) <= uint32(J) {
		goto e
	}
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+36)) = uint8(L)
	ah = *(*int32)(unsafe.Add(a, uint32(o)+44))
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = L
	N = ah - 1
	O = 1
i:
	A = O
	p = N
	b = ag
	c = K
	d = J
	e = af
	j = z
f:
	if A == 0 {
		goto j
	}
	if 3 < uint32(c) {
		goto k
	}
	if uint32(i) <= uint32(b) {
		w = p
		x = b
		y = c
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(c+s))) = uint8(Q)
	R = 1
	B = b + R
	C = int32(int64(Q<<(uint(c<<3)%32)) | int64(p))
	S = 4
	u = c + R
	if u == S {
		goto l
	}
	if uint32(i) <= uint32(B) {
		goto m
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*uint8)(unsafe.Add(a, uint32(u+s))) = uint8(T)
	U = 2
	D = b + U
	E = int32(int64(T<<(uint(u<<3)%32)) | int64(C))
	V = 4
	v = c + U
	if v == V {
		goto n
	}
	if uint32(i) <= uint32(D) {
		goto o
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	*(*uint8)(unsafe.Add(a, uint32(v+s))) = uint8(W)
	F = 3
	G = b + F
	H = int32(int64(W<<(uint(v<<(uint(F)%32))%32)) | int64(E))
	I = 4
	k = c + F
	if k == I {
		goto p
	}
	if uint32(G) < uint32(i) {
		goto q
	}
	w = H
	x = G
	y = k
c:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(X)+44)) = w + 1
	*(*uint8)(unsafe.Add(a, uint32(X)+36)) = uint8(y)
	l = x
	n = d
	r = e
b:
	if uint32(i) <= uint32(l) {
		goto d
	}
	if uint32(n) < uint32(t) {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < al {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	return
e:
	N = z
	O = 0
	goto i
g:
	A = 0
	p = f
	b = h
	c = q
	d = ac
	e = ad
	j = ae
	goto f
j:
	if uint32(i) <= uint32(b) {
		l = b
		n = d
		r = e
		goto b
	}
	P = 0
	if uint32(t) <= uint32(d) {
		l = b
		n = d
		r = e
		goto b
	}
	A = 1
	p = P
	c = P
	goto f
a:
	if 1114111 < uint32(f) {
		goto h
	}
	if f&2095104 == 55296 {
		goto h
	}
	if uint32(f) <= 65535 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	ai = int32(uint32(f)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ai)
	Z = f&1023 | -9216
	aa = d + 2
	if uint32(aa) < uint32(t) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint16)(unsafe.Add(a, uint32(ab)+116)) = uint16(Z)
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(ab)+65)) = uint8(aj)
	l = h
	n = aa
	r = e + 4
	goto b
k:
	g = c
	f = p
	h = b
	q = c
	goto a
q:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	*(*uint8)(unsafe.Add(a, uint32(k+s))) = uint8(Y)
	g = I
	f = int32(int64(Y<<(uint(k<<3)%32)) | int64(H))
	h = b + 4
	q = k
	goto a
l:
	g = S
	f = C
	h = B
	q = c
	goto a
m:
	w = C
	x = B
	y = u
	goto c
n:
	g = V
	f = E
	h = D
	q = c
	goto a
o:
	w = E
	x = D
	y = v
	goto c
p:
	g = I
	f = H
	h = G
	q = k
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(ak)+36)) = uint8(g)
	l = h
	n = d
	r = e
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(f)
	ac = d + 2
	ad = e + 4
	ae = g + j
	goto g
s:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(Z)
	ac = d + 4
	ad = e + 8
	ae = g + j
	goto g
}
func Fn26236(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, G, v, b, l, aX, w, x, am, H, i, I, J, K, L, aY int32
	var N, O, y, P, Q, R, S, T, aZ, U, V, W, z, X, Y, Z int32
	var aa, ab, n, A, e, an, ao, ac, ap, ad, a0, ae, aq, ar, as, at int32
	var au, av, c, aw, d, a1, ax, a2, ay, a3, az, a4, aA, a5, aB, a6 int32
	var aC, a7, aD, a8, B, aE, aF, af, a9, ba, aG, aH, aI, ag, g, o int32
	var p, f, j, k, C, q, aJ, h, aK, aL, aM, aN, ah, aO, bb, r int32
	var D, ai, aP, bc, s, E, aj, aQ, bd, t, F, ak, aR, be, bf, bg int32
	var aS, aT, aU, aV, bh, bi, bj, aW, u, bk int32
	al = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(G) < uint32(v) {
		goto j
	}
k:
	return
j:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if aX == 1 {
		goto l
	}
	af = l
m:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(af)+56))
	if aG != 0 {
		goto n
	}
	aH = al
	aI = 0
o:
	ag = aI
	g = ba
	o = a9
	p = aG
	f = aH
	j = G
	k = al
d:
	if ag == 0 {
		goto p
	}
	if uint32(v) <= uint32(f) {
		goto q
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if aJ&64512 != 56320 {
		aU = p
		aV = f
		goto e
	}
	h = p<<10 + aJ - 56613888
	aK = f
	aL = f + 2
r:
	aM = int32(uint32(h) >> 8)
	aN = int32(uint32(h)>>16) & 31
	if uint32(g) < uint32(b) {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aO = int32(*(*int8)(unsafe.Add(a, uint32(ah)+63)))
	bb = aO + 1
	*(*uint8)(unsafe.Add(a, uint32(ah)+63)) = uint8(bb)
	*(*uint8)(unsafe.Add(a, uint32(ah+aO+76))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	r = g
	D = o
t:
	if uint32(b) <= uint32(r) {
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(D))) = k
	s = r + 1
	E = D + 4
v:
	if uint32(b) <= uint32(s) {
		goto w
	}
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	t = s + 1
	F = E + 4
x:
	if uint32(b) <= uint32(t) {
		goto y
	}
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bg)
	*(*int32)(unsafe.Add(a, uint32(F))) = k
	aS = t + 1
	aT = F + 4
z:
	ag = 0
	g = aS
	o = aT
	p = h
	f = aK
	j = aL
	k = k + base.B2i32(h&2031616 != 0) + 1
	goto d
l:
	w = 24290720
	x = 4
	am = l0 + 16
	H = l0 + 24
	i = *(*int32)(unsafe.Add(a, uint32(am)))
	if H == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 0 {
		goto f
	}
	if uint32(i) < uint32(b) {
		goto A
	}
	Y = w
	Z = i
	aa = x
	ab = I
g:
	*(*int32)(unsafe.Add(a, uint32(H))) = ab
	n = Y
	A = Z
	e = aa
b:
	*(*int32)(unsafe.Add(a, uint32(am))) = A
	if 0 < e {
		goto B
	}
C:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aF)+52)) = 0
	af = aF
	goto m
A:
	Q = w
	R = x
	S = i
	T = I
D:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(T))) = -1
	U = 1
	V = R - U
	W = T + 4
	z = S + U
	X = Q + U
	if uint32(R) < 2 {
		Y = X
		Z = z
		aa = V
		ab = W
		goto g
	}
	if uint32(z) < uint32(b) {
		Q = X
		R = V
		S = z
		T = W
		goto D
	}
	Y = X
	Z = z
	aa = V
	ab = W
	goto g
f:
	if uint32(b) <= uint32(i) {
		goto E
	}
	J = w
	K = x
	L = i
F:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(aY)
	N = 1
	O = K - N
	y = L + N
	P = J + N
	if uint32(K) < 2 {
		n = P
		A = y
		e = O
		goto b
	}
	if uint32(y) < uint32(b) {
		J = P
		K = O
		L = y
		goto F
	}
	n = P
	A = y
	e = O
	goto b
E:
	n = w
	A = i
	e = x
	goto b
B:
	if l == 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(l)+63)) = uint8(e)
	an = l + 76
	ao = e & 7
	if ao == 0 {
		goto G
	}
	ac = n
	ap = ao
	ad = an
H:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(a0)
	ae = 1
	aq = ad + ae
	ar = ac + ae
	as = ap - ae
	if as != 0 {
		ac = ar
		ap = as
		ad = aq
		goto H
	}
	at = ar
	au = aq
	av = e & -8
I:
	if uint32(e) < 8 {
		goto h
	}
	c = at
	aw = av + 8
	d = au
J:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(a1)
	ax = 1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+ax))))
	*(*uint8)(unsafe.Add(a, uint32(d+ax))) = uint8(a2)
	ay = 2
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c+ay))))
	*(*uint8)(unsafe.Add(a, uint32(d+ay))) = uint8(a3)
	az = 3
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+az))))
	*(*uint8)(unsafe.Add(a, uint32(d+az))) = uint8(a4)
	aA = 4
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aA))))
	*(*uint8)(unsafe.Add(a, uint32(d+aA))) = uint8(a5)
	aB = 5
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aB))))
	*(*uint8)(unsafe.Add(a, uint32(d+aB))) = uint8(a6)
	aC = 6
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aC))))
	*(*uint8)(unsafe.Add(a, uint32(d+aC))) = uint8(a7)
	aD = 7
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aD))))
	*(*uint8)(unsafe.Add(a, uint32(d+aD))) = uint8(a8)
	B = 8
	aE = aw - B
	if B < aE {
		c = c + B
		aw = aE
		d = d + B
		goto J
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	goto C
G:
	at = n
	au = an
	av = e
	goto I
n:
	*(*int32)(unsafe.Add(a, uint32(af)+56)) = 0
	aH = G
	aI = 1
	goto o
a:
	if uint32(v) <= uint32(u) {
		goto c
	}
	if uint32(g) < uint32(b) {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bk {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	goto k
K:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	u = aW
	goto a
i:
	goto K
q:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bi)+56)) = p
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bj != 0 {
		aW = f
		goto i
	}
	u = f
	goto a
e:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bh)+56)) = aU
	aW = aV
	goto i
p:
	if uint32(v) <= uint32(j) {
		goto L
	}
	if uint32(b) <= uint32(g) {
		goto M
	}
	C = j + 2
	q = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if q&63488 != 55296 {
		h = q
		aK = C
		aL = C
		goto r
	}
	if q&56320 != 55296 {
		aU = q
		aV = C
		goto e
	}
	ag = 1
	p = q
	f = C
	goto d
L:
	u = j
	goto a
M:
	u = j
	goto a
s:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(o))) = k
	r = g + 1
	D = o + 4
	goto t
u:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = int32(*(*int8)(unsafe.Add(a, uint32(ai)+63)))
	bc = aP + 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+63)) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(ai+aP+76))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	s = r
	E = D
	goto v
w:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(aj)+63)))
	bd = aQ + 1
	*(*uint8)(unsafe.Add(a, uint32(aj)+63)) = uint8(bd)
	*(*uint8)(unsafe.Add(a, uint32(aj+aQ+76))) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	t = s
	F = E
	goto x
y:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aR = int32(*(*int8)(unsafe.Add(a, uint32(ak)+63)))
	be = aR + 1
	*(*uint8)(unsafe.Add(a, uint32(ak)+63)) = uint8(be)
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(ak+aR+76))) = uint8(bf)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	aS = t
	aT = F
	goto z
}
func Fn26250(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, x, F, G, b, H, I, y, Z, aa, J, K, L, N, z int32
	var c, A, d, s, k, i, j, f, t, B, u, C, O, ab, ac, D int32
	var P, E, l, v, n, ad, w, g, e, h, Q, R, S, T, ae, U int32
	var V, W, af, X, Y, o, p, ag int32
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	I = int32(*(*int8)(unsafe.Add(a, uint32(b)+36)))
	if I <= q {
		goto d
	}
	if uint32(r) <= uint32(F) {
		goto d
	}
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(y)
	Z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	aa = *(*int32)(unsafe.Add(a, uint32(b)+48))
	J = q
	K = aa
	L = Z
	N = y
k:
	z = N
	c = F
	A = J
	d = K
	s = L
	k = G
	i = I
e:
	if z == 0 {
		goto l
	}
	g = c
	e = A
m:
	if uint32(x) <= uint32(e) {
		o = g
		p = e
		goto a
	}
	if uint32(r) <= uint32(g) {
		o = g
		p = e
		goto a
	}
	h = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= h {
		goto n
	}
	Q = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+37)) = uint8(h)
	R = 1
	if uint32((h+62)&Q) <= 50 {
		goto o
	}
	T = 0
p:
	z = 0
	c = g
	A = e
	d = T
	s = h & Q
	k = e + R
	i = R
	goto e
d:
	J = G
	K = q
	L = q
	N = 1
	goto k
a:
	if uint32(x) <= uint32(p) {
		goto c
	}
	if uint32(o) < uint32(r) {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ag {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	return
f:
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(Y)
	o = c
	p = X
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	X = B
	Y = t
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	X = n
	Y = l
	goto f
r:
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(af)
	*(*uint16)(unsafe.Add(a, uint32(b)+116)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	o = V
	p = n
	goto a
h:
	z = 1
	c = W
	A = n
	s = v
	goto e
s:
	ae = int32(uint32(w)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ae)
	U = w&1023 | -9216
	V = c + 2
	if uint32(r) <= uint32(V) {
		goto r
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(U)
	W = c + 4
	goto h
l:
	if d <= i {
		goto t
	}
	j = 0
	f = s
u:
	t = j + i
	B = j + k
	if uint32(x) <= uint32(B) {
		goto q
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(j+(b+i+37)))) = uint8(u)
	C = base.I32_extend8_s(u)
	O = 0
	if base.B2i32(base.B2i32(uint32(d) < 3) == O)&base.B2i32(uint32(t) < 2) == O {
		D = base.B2i32(C < -64)
		goto i
	}
	if d == 3 {
		goto v
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>4))+uint32(_consts[234]))))
	D = ac & (int32(1) << (uint(f&7) % 32))
i:
	if D == 0 {
		goto w
	}
x:
	P = f<<6 + u
	E = j + 1
	if i-d+E != 0 {
		j = E
		f = P
		goto u
	}
	l = d
	v = P
	n = E + k
j:
	if d != l {
		goto g
	}
	if base.B2i32(H == 24292556)&base.B2i32(3 < l) != 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[235])))
	w = v - ad
	if 65535 < uint32(w) {
		goto s
	}
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(w)
	W = c + 2
	goto h
t:
	l = i
	v = s
	n = k
	goto j
b:
	l = t
	v = f
	n = j + k
	goto j
v:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f&15)+uint32(_consts[236]))))
	D = ab & (int32(1) << (uint(int32(uint32(C&224)>>5)) % 32))
	goto i
w:
	if H != 24292556 {
		goto b
	}
	if t-1 != 0 {
		goto b
	}
	if f != 237 {
		goto b
	}
	if -65 < C {
		goto b
	}
	goto x
n:
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(h)
	g = g + 2
	e = e + 1
	goto m
o:
	if 4294967279 < uint32(h) {
		goto y
	}
	S = 2
z:
	T = base.B2i32(4294967263 < uint32(h)) + S
	goto p
y:
	S = 3
	goto z
}
func Fn26349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var r, F, d, s, n, t, h, G, o, H, I, f, J, i, K, L int32
	var N, O, P, j, Q, R, S, T, U, p, k, V, W, g, X, l int32
	var e, Y, Z, aa, ab, ac, ad, ae, u, af, ag, b, ah, ai, v, aj int32
	var ak, w, al, am, x, an, ao, y, ap, aq, z, ar, as, A, at, au int32
	var B, av, aw, C, ax, ay, D, az, aA, E, aB, aC, aD, aE, aF, aG int32
	var aH, c int32
	var q, aI, aJ, aK int64
	r = 0
	F = m.G0
	d = F - 32
	m.G0 = d
	if l0 != 0 {
		goto j
	}
	s = -1
k:
	n = s
	t = r
h:
	h = Fn26352(m, l2, n, l7)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l7)))
	if h == 0 {
		p = o
		goto e
	}
	if 0 < o {
		p = o
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	f = m.T0[I].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, l1, d+4, l7)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	i = 0
	K = *(*int32)(unsafe.Add(a, uint32(l8)))
	if i < K {
		c = i
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if L != 218 {
		goto g
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if N != 39 {
		goto g
	}
	if l5 != 0 {
		goto l
	}
m:
	j = Fn26355(m, l8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < R {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f
	if j == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = S
	c = j
c:
	m.G0 = d + 32
	return c
j:
	s = r
	goto k
n:
	aH = *(*int32)(unsafe.Add(a, _consts[237]))
	Fn27779(m, aH)
	a = m.M
	c = k
	goto c
a:
	return 0
e:
	if p == 7 {
		goto o
	}
	k = 0
	if l0 == k {
		c = k
		goto c
	}
	if h != 0 {
		goto p
	}
	if t != 0 {
		c = k
		goto c
	}
	Fn26494(m, 25707384)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[238]))
	if W == 0 {
		goto q
	}
r:
	ab = Fn26345(m, l7)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < ad {
		goto d
	}
	Fn26494(m, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	u = Fn26376(m, ab, 8719032)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, _consts[239]))
	Fn27779(m, ag)
	a = m.M
	if u == 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if b == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < ah {
		goto d
	}
	Fn26494(m, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[240]))
	if v != 0 {
		goto s
	}
t:
	w = *(*int32)(unsafe.Add(a, _consts[241]))
	if w != 0 {
		goto u
	}
v:
	x = *(*int32)(unsafe.Add(a, _consts[242]))
	if x != 0 {
		goto w
	}
x:
	y = *(*int32)(unsafe.Add(a, _consts[243]))
	if y != 0 {
		goto y
	}
z:
	z = *(*int32)(unsafe.Add(a, _consts[244]))
	if z != 0 {
		goto A
	}
B:
	A = *(*int32)(unsafe.Add(a, _consts[245]))
	if A != 0 {
		goto C
	}
D:
	B = *(*int32)(unsafe.Add(a, _consts[246]))
	if B != 0 {
		goto E
	}
F:
	C = *(*int32)(unsafe.Add(a, _consts[247]))
	if C != 0 {
		goto G
	}
H:
	D = *(*int32)(unsafe.Add(a, _consts[248]))
	if D != 0 {
		goto I
	}
J:
	E = *(*int32)(unsafe.Add(a, _consts[249]))
	if E != 0 {
		goto K
	}
i:
	aD = *(*int32)(unsafe.Add(a, _consts[239]))
	Fn27779(m, aD)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, _consts[237]))
	Fn27779(m, aE)
	a = m.M
	c = 0
	goto c
f:
	U = *(*int32)(unsafe.Add(a, uint32(l7)))
	p = U
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 3
	T = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < T {
		c = i
		goto c
	}
	goto f
l:
	O = m.T0[l5].(func(*base.Module, int32, int32, int32, int32) int32)(m, l6, l3, l4, f+4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto g
	}
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 7
	c = 0
	goto c
p:
	n = n + 1
	goto h
q:
	g = Fn26352(m, 8719032, -1, l7)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = d + 4
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l))) = q
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = -1
	if g != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, _consts[238])) = 1
	goto r
L:
	e = d + 4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	aI = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aK
	Z = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Z
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	Fn26343(m, d+4, l7)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto M
d:
	goto n
b:
	aF = *(*int32)(unsafe.Add(a, _consts[239]))
	Fn27779(m, aF)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, _consts[237]))
	Fn27779(m, aG)
	a = m.M
	t = 1
	goto h
s:
	aj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aj == ak {
		goto b
	}
	goto t
u:
	al = *(*int32)(unsafe.Add(a, uint32(w)+4))
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if al == am {
		goto b
	}
	goto v
w:
	an = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if an == ao {
		goto b
	}
	goto x
y:
	ap = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ap == aq {
		goto b
	}
	goto z
A:
	ar = *(*int32)(unsafe.Add(a, uint32(z)+4))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ar == as {
		goto b
	}
	goto B
C:
	at = *(*int32)(unsafe.Add(a, uint32(A)+4))
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if at == au {
		goto b
	}
	goto D
E:
	av = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if av == aw {
		goto b
	}
	goto F
G:
	ax = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ax == ay {
		goto b
	}
	goto H
I:
	az = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if az == aA {
		goto b
	}
	goto J
K:
	aB = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aB == aC {
		goto b
	}
	goto i
	goto i
}
func Fn26469(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, P, b, Q, R, o, p, q, x, S, y, T, z, U, V, W int32
	var A, f, B, X, Y, C, g, D, Z, E, aa, ab, ac, h, ad, r int32
	var i, j, F, ae, af, ag, s, G, e, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, c, ar, H, as, at, au, t, k, I, av, aw, J, K int32
	var ax, L, ay, az, aA, u, l, N, aB, aC, v, O, n, d int32
	w = 0
	if l2 < w {
		goto n
	}
	b = l2
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch Q + 1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto d
	case 4, 5:
		goto b
	default:
		n = w
	case 7:
		goto s
	}
e:
	return n
n:
	P = Fn27955(m, l1)
	a = m.M
	b = P
	goto o
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	return 1
f:
	d = -1
	goto a
s:
	if b < 0 {
		goto t
	}
	L = b
u:
	if L != 2 {
		goto h
	}
	ay = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(uint32((ay&223-65)&255) < 26) == 0 {
		goto h
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((az-48)&255) < 10 {
		goto f
	}
h:
	if b < 0 {
		goto v
	}
	u = b
w:
	if 5 < uint32(u-3) {
		goto x
	}
	l = l1
	N = u
y:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if uint32((aB&223-65)&255) < 26 {
		goto i
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32((aC-48)&255) <= 9 {
		goto i
	}
	return 0
p:
	if b < 0 {
		goto z
	}
	t = b
A:
	if 5 < uint32(t-3) {
		goto B
	}
	k = l1
	I = t
C:
	av = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if uint32((av&223-65)&255) < 26 {
		goto j
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if uint32((aw-48)&255) <= 9 {
		goto j
	}
	return 0
b:
	if 0 <= b {
		r = b
		i = b
		goto k
	}
	h = Fn27955(m, l1)
	a = m.M
	if 0 <= h {
		goto D
	}
	ad = Fn27955(m, l1)
	a = m.M
	r = h
	i = ad
k:
	if 3 < uint32(i-5) {
		goto l
	}
	j = l1
	F = i
E:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	af = Fn25408(m, ae)
	a = m.M
	if af == 0 {
		goto F
	}
G:
	s = 1
	G = F - s
	if G != 0 {
		j = j + s
		F = G
		goto E
	}
	c = s
c:
	if c != 0 {
		d = 4
		goto a
	}
	if b < 0 {
		goto H
	}
	H = b
I:
	if H != 2 {
		goto J
	}
	as = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(uint32((as&223-65)&255) < 26) == 0 {
		goto K
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((at-48)&255) < 10 {
		goto f
	}
	n = 0
	goto e
d:
	if b < 0 {
		goto L
	}
	C = b
M:
	switch C - 2 {
	case 0:
		goto N
	case 1:
		goto O
	default:
		goto b
	}
r:
	if b < 0 {
		goto P
	}
	A = b
Q:
	if A != 4 {
		goto d
	}
	f = 0
R:
	B = int32(*(*int8)(unsafe.Add(a, uint32(l1+f))))
	X = base.B2i32(uint32((B&223-65)&255) < 26)
	if uint32((B&223-65)&255) < 26 {
		goto S
	}
T:
	if X == 0 {
		goto d
	}
	d = 2
	goto a
q:
	if b < 0 {
		goto U
	}
	o = b
V:
	if 6 < uint32(o-2) {
		goto g
	}
	p = o - 1
	q = l1
W:
	x = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	S = base.B2i32(uint32((x&223-65)&255) < 26)
	if uint32((x&223-65)&255) < 26 {
		goto X
	}
Y:
	if S == 0 {
		goto g
	}
	if b == 4 {
		goto g
	}
	d = 1
	goto a
U:
	R = Fn27955(m, l1)
	a = m.M
	o = R
	goto V
g:
	if b < 0 {
		goto Z
	}
	z = b
aa:
	if z != 2 {
		goto ab
	}
	U = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(uint32((U&223-65)&255) < 26) == 0 {
		goto ac
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if 10 <= uint32((V-48)&255) {
		n = 0
		goto e
	}
	goto f
X:
	y = 1
	if p != 0 {
		p = p - y
		q = q + y
		goto W
	}
	goto Y
Z:
	T = Fn27955(m, l1)
	a = m.M
	z = T
	goto aa
ab:
	return 0
ac:
	return 0
P:
	W = Fn27955(m, l1)
	a = m.M
	A = W
	goto Q
S:
	if f != 3 {
		f = f + 1
		goto R
	}
	goto T
O:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 9 < uint32((aa-48)&255) {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if 9 < uint32((ab-48)&255) {
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if 10 <= uint32((ac-48)&255) {
		goto b
	}
	d = 3
	goto a
N:
	g = 0
ad:
	D = int32(*(*int8)(unsafe.Add(a, uint32(l1+g))))
	Z = base.B2i32(uint32((D&223-65)&255) < 26)
	if uint32((D&223-65)&255) < 26 {
		goto ae
	}
af:
	if Z == 0 {
		goto b
	}
	d = 3
	goto a
L:
	Y = Fn27955(m, l1)
	a = m.M
	C = Y
	goto M
ae:
	E = 1
	if g != E {
		g = g + E
		goto ad
	}
	goto af
l:
	e = 0
	if r != 4 {
		c = e
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 9 < uint32((ah-48)&255) {
		c = e
		goto c
	}
	ai = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	aj = Fn25408(m, ai)
	a = m.M
	if aj == 0 {
		goto ag
	}
ah:
	al = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
	am = Fn25408(m, al)
	a = m.M
	if am == 0 {
		goto ai
	}
aj:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(l1)+3)))
	ap = Fn25408(m, ao)
	a = m.M
	if ap == 0 {
		goto ak
	}
al:
	c = 1
	goto c
D:
	r = h
	i = h
	goto k
F:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 9 < uint32((ag-48)&255) {
		goto l
	}
	goto G
ag:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if 9 < uint32((ak-48)&255) {
		c = e
		goto c
	}
	goto ah
ai:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if 9 < uint32((an-48)&255) {
		c = e
		goto c
	}
	goto aj
ak:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if 9 < uint32((aq-48)&255) {
		c = e
		goto c
	}
	goto al
H:
	ar = Fn27955(m, l1)
	a = m.M
	H = ar
	goto I
J:
	return 0
K:
	return 0
z:
	au = Fn27955(m, l1)
	a = m.M
	t = au
	goto A
B:
	return 0
am:
	d = 6
	goto a
j:
	J = 1
	K = I - J
	if K != 0 {
		k = k + J
		I = K
		goto C
	}
	goto am
t:
	ax = Fn27955(m, l1)
	a = m.M
	L = ax
	goto u
v:
	aA = Fn27955(m, l1)
	a = m.M
	u = aA
	goto w
x:
	return 0
m:
	n = v
	goto e
i:
	v = 1
	O = N - v
	if O != 0 {
		l = l + v
		N = O
		goto y
	}
	goto m
	goto m
}
func Fn27412(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, ah, ai, aj, ak, al, am, an, ao, g, c, h, d, i, b, j int64
	var e, ap, k, l, n, o, f, p, aq, q, r, ar, s, t, u, v int64
	var w, x, y, z, as, at, A, B, C, D, au, E, F, av, aw, G int64
	var H, ax, ay int64
	var I, J, K, L, N, O, P int32
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(l1+31))))
	R = int64(*(*uint8)(unsafe.Add(a, uint32(l1+30))))
	S = int64(*(*uint8)(unsafe.Add(a, uint32(l1+29))))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(l1+6))))
	U = int64(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	I = 4
	V = int64(*(*uint8)(unsafe.Add(a, uint32(l1+I))))
	W = int64(*(*uint8)(unsafe.Add(a, uint32(l1+9))))
	J = 8
	X = int64(*(*uint8)(unsafe.Add(a, uint32(l1+J))))
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(l1+7))))
	K = 12
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(l1+K))))
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(l1+11))))
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(l1+10))))
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(l1+15))))
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(l1+14))))
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(l1+13))))
	L = 28
	af = int64(*(*uint8)(unsafe.Add(a, uint32(l1+L))))
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(l1+27))))
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(l1+26))))
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(l1+25))))
	N = 24
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(l1+N))))
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(l1+23))))
	al = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	am = int64(*(*uint8)(unsafe.Add(a, uint32(l1+21))))
	O = 20
	an = int64(*(*uint8)(unsafe.Add(a, uint32(l1+O))))
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(l1+22))))
	P = 16
	g = int64(*(*uint32)(unsafe.Add(a, uint32(l1+P))))
	c = 16777216
	h = g + c
	d = 25
	i = am<<15 | an<<7 | ao<<23 + int64(uint64(h)>>(uint(d)%64))
	b = 33554432
	j = i + b
	e = 4227858432
	ap = i - j&e
	*(*uint32)(unsafe.Add(a, uint32(l0+N))) = uint32(ap)
	k = 13
	l = 5
	n = 21
	o = aj<<(uint(k)%64) | ak<<(uint(l)%64) | ai<<(uint(n)%64)
	f = 26
	p = o + c
	aq = o + int64(uint64(j)>>(uint(f)%64)) - p&1040187392
	*(*uint32)(unsafe.Add(a, uint32(l0+L))) = uint32(aq)
	q = ag<<12 | ah<<4 | af<<20 + int64(uint64(p)>>(uint(d)%64))
	r = q + b
	ar = q - r&e
	*(*uint32)(unsafe.Add(a, uint32(l0+32))) = uint32(ar)
	s = 10
	t = 2
	u = 18
	v = 19
	w = aa<<11 | ab<<3 | Z<<(uint(v)%64)
	x = w + c
	y = ad<<(uint(s)%64) | ae<<(uint(t)%64) | ac<<(uint(u)%64) + int64(uint64(x)>>(uint(d)%64))
	z = y + b
	as = g - h&4261412864 + int64(uint64(z)>>(uint(f)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0+O))) = uint32(as)
	at = y - z&e
	*(*uint32)(unsafe.Add(a, uint32(l0+P))) = uint32(at)
	A = U<<14 | V<<6 | T<<22
	B = A + c
	C = X<<(uint(k)%64) | Y<<(uint(l)%64) | W<<(uint(n)%64) + int64(uint64(B)>>(uint(d)%64))
	D = C + b
	au = C - D&e
	*(*uint32)(unsafe.Add(a, uint32(l0+J))) = uint32(au)
	E = Q<<(uint(u)%64)&33292288 | (R<<(uint(s)%64) | S<<(uint(t)%64))
	F = E + c
	av = E + int64(uint64(r)>>(uint(f)%64)) - F&b
	*(*uint32)(unsafe.Add(a, uint32(l0+36))) = uint32(av)
	aw = int64(uint64(D)>>(uint(f)%64)) + w - x&234881024
	*(*uint32)(unsafe.Add(a, uint32(l0+K))) = uint32(aw)
	G = al + int64(uint64(F)>>(uint(d)%64))*v
	H = G + b
	ax = A - B&2113929216 + int64(uint64(H)>>(uint(f)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0+I))) = uint32(ax)
	ay = G - H&e
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(ay)
	return
}
func Fn27477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	i := m.M
	var a, B, t, C, f, D, E, F, u, aj, G, v, H, w, g, b int32
	var j, I, o, J, K, ak, p, L, al, N, O, P, x, am, Q, y int32
	var R, z, h, c, k, S, q, T, U, V, an, r, W, X, A, Y int32
	var Z, aa, ab, d, l, ac, s, ad, ae, ao, e, af, n, ag, ah, ai int32
	a = 0
	if l4&-7 != 1 {
		goto b
	}
	if 3221225469 <= uint32(l3) {
		goto b
	}
	B = base.I32_div_u_s(l3, int32(3))
	t = B << 2
	C = B*-3 + l3
	if C == 0 {
		f = t
		goto c
	}
	if l4&2 == 0 {
		goto e
	}
	f = int32(uint32(C)>>1) + t + 2
c:
	if uint32(l1) <= uint32(f) {
		goto b
	}
	if 4 <= uint32(l4) {
		goto f
	}
	if l3 == 0 {
		goto g
	}
	N = 0
	O = a
	P = a
	x = a
h:
	am = int32(*(*uint8)(unsafe.Add(i, uint32(l2+x))))
	Q = 8
	y = am | P<<(uint(Q)%32)
	R = N | Q
	z = O
i:
	h = R - 6
	c = int32(uint32(y)>>(uint(h)%32)) & 63
	k = 8
	S = int32(uint32(c+65510) >> (uint(k) % 32))
	q = -1
	T = int32(uint32(c+65484) >> (uint(k) % 32))
	U = 16321
	V = 1
	an = (c+71)&(S^q)&T | S&(c+65) | int32(uint32(c+U^q)>>(uint(k)%32))&47 | (c+252)&int32(uint32(c+65474)>>(uint(k)%32))&(T^q) | int32(uint32(c^U+V^q)>>(uint(k)%32))&43
	*(*uint8)(unsafe.Add(i, uint32(l0+z))) = uint8(an)
	r = z + V
	if 5 < uint32(h) {
		R = h
		z = r
		goto i
	}
	W = x + 1
	if W != l3 {
		N = h
		O = r
		P = y
		x = W
		goto h
	}
	if h == 0 {
		e = r
		goto a
	}
	X = h
	A = r
	Y = y
	Z = 47
	aa = 16321
	ab = 43
j:
	d = Y << (uint(6-X) % 32) & 63
	l = 8
	ac = int32(uint32(d+65510) >> (uint(l) % 32))
	s = -1
	ad = int32(uint32(d+65484) >> (uint(l) % 32))
	ae = 1
	ao = (d+71)&(ac^s)&ad | ac&(d+65) | Z&int32(uint32(d+aa^s)>>(uint(l)%32)) | (d+252)&int32(uint32(d+65474)>>(uint(l)%32))&(ad^s) | ab&int32(uint32(d^16321+ae^s)>>(uint(l)%32))
	*(*uint8)(unsafe.Add(i, uint32(l0+A))) = uint8(ao)
	e = A + ae
a:
	if uint32(f) <= uint32(e) {
		goto k
	}
	af = f - e
	if af == 0 {
		n = f
		goto d
	}
	base.MemoryFill(m, l0+e, int32(61), af)
	n = f
d:
	ag = n + 1
	if uint32(ag) < uint32(l1) {
		goto l
	}
	ah = ag
m:
	ai = ah - n
	if ai != 0 {
		goto n
	}
o:
	return l0
b:
	Fn27482(m)
	i = m.M
	al = m.ExcPending
	if al != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = t + 4
	goto c
q:
	D = 0
	E = a
	F = a
	u = a
r:
	aj = int32(*(*uint8)(unsafe.Add(i, uint32(l2+u))))
	G = 8
	v = aj | F<<(uint(G)%32)
	H = D | G
	w = E
s:
	g = H - 6
	b = int32(uint32(v)>>(uint(g)%32)) & 63
	j = 8
	I = int32(uint32(b+65510) >> (uint(j) % 32))
	o = -1
	J = int32(uint32(b+65484) >> (uint(j) % 32))
	K = 1
	ak = (b+71)&(I^o)&J | I&(b+65) | int32(uint32(b+32705^o)>>(uint(j)%32))&95 | (b+252)&int32(uint32(b+65474)>>(uint(j)%32))&(J^o) | int32(uint32(b^16321+K^o)>>(uint(j)%32))&45
	*(*uint8)(unsafe.Add(i, uint32(l0+w))) = uint8(ak)
	p = w + K
	if 5 < uint32(g) {
		H = g
		w = p
		goto s
	}
	L = u + 1
	if L != l3 {
		D = g
		E = p
		F = v
		u = L
		goto r
	}
	if g == 0 {
		e = p
		goto a
	}
	X = g
	A = p
	Y = v
	Z = 95
	aa = 32705
	ab = 45
	goto j
f:
	if l3 != 0 {
		goto q
	}
	e = a
	goto a
g:
	e = a
	goto a
p:
	return 0
k:
	n = e
	goto d
l:
	ah = l1
	goto m
n:
	base.MemoryFill(m, l0+n, int32(0), ai)
	goto o
}
