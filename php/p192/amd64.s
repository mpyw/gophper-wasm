//go:build amd64

#include "textflag.h"
#include "funcdata.h"

#define Hp0 ·gcasmH0
#define Hp28 ·gcasmH28
#define Hp44 ·gcasmH44
#define Hp6 ·gcasmH6
#define Hp9 ·gcasmH9
#define Popcnt runtime·x86HasPOPCNT
#define Tbnd ·gcasmTrapBounds
#define Tdiv ·gcasmTrapDivZero
#define Tsig ·gcasmTrapIndirectSig
#define Ty0 ·gcasmType0
#define Ty1 ·gcasmType1
#define Ty10 ·gcasmType10
#define Ty11 ·gcasmType11
#define Ty2 ·gcasmType2
#define Ty3 ·gcasmType3
#define Ty4 ·gcasmType4
#define Ty5 ·gcasmType5
#define Ty6 ·gcasmType6
#define Ty7 ·gcasmType7
#define Ty8 ·gcasmType8
#define Ty9 ·gcasmType9

#define A MOVL
#define a (SP)
#define B MOVQ
#define C LEAL
#define D DX
#define E R10
#define F AX
#define G CX
#define H SI
#define I R11
#define J CMPL
#define K TESTL
#define L MOVLQSX
#define M R8
#define N BX
#define O R12
#define P DI
#define Q MOVBLZX
#define R R9
#define S R13
#define T CALL
#define U JMP
#define V JNE
#define W R15
#define X ADDL
#define Y XORL
#define Z JEQ
#define c NO_LOCAL_POINTERS
#define d SP
#define f ADDQ
#define g ADJSP
#define j CMPQ
#define k ANDL
#define l MOVWLZX
#define n SUBL
#define q SHLL
#define r RET
#define s MOVBQSX
#define t INCL
#define u MOVB
#define v BYTE
#define w SHRL
#define y CMOVLNE
#define z SHLQ
#define AA ORL
#define AB SETNE
#define AC JLS
#define AD DECL
#define AE BTL
#define AF JCS
#define AG ROLL
#define AH JCC
#define AI MOVWQSX
#define AJ JGT
#define AK JHI
#define AM MOVSD
#define AN TESTQ
#define AO CMOVLLT
#define AP JLT
#define AQ ADDSD
#define AR CMOVLGT
#define AS LONG
#define AT MULSD
#define AU JGE
#define AV SARL
#define AW JLE
#define AY XORPS
#define AZ MOVW
#define Aa SETEQ
#define Ac CMOVLEQ
#define Ad CMOVLGE
#define Af XCHGL
#define Ag CVTSQ2SD
#define Ah LEAQ
#define Aj CMOVLCS
#define Ak ORQ
#define Al CMOVLCC
#define Am CMOVLHI
#define An UCOMISD
#define Aq IMULL
#define Ar MOVUPS
#define As NEGL
#define At XORQ
#define Au IMUL3L
#define Av MOVSS
#define Aw SETLS
#define Ay CMOVQLT
#define Az IMULQ
#define BA SHRQ
#define BB CMOVLLE
#define BC SUBSD
#define BD NEGQ
#define BE NOTL
#define BF SETHI
TEXT ·Fn10012(SB),$248-20
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
B	32(F),D;A	80(F),M;C-16(M),R;A	R,80(F);A	G,R;C-4(M),E;C	12(P),I;A(R)(D*1),H;A$0,(D)(E*1);Q(I)(D*1),R;K	R,R;V	a8;A	H,R;A(R)(D*1),R;AE$4,R;AF	a8
B	F,m+0(FP)
A	N,l0+8(FP)
A	M,152a;A	H,108a;k$15,R;C-1(R),E;J	E,$1;AK	a3
A	P,l2+16(FP)
B	D,216a;A	I,204a;C	12(H),R;A	R,200a;A(D)(R*1),E;C	8(E),O;A(D)(O*1),O;A	O,84a;A	E,E;A(E)(D*1),E;K	O,O;Z	a1;K	E,E;V	a0;A$5381,W;U	be;a0:A	O,G;A$5381,S;U	bd;a1:A	N,E;C	12(N),S;A(D)(S*1),S;A(D)(E*1),E;K	S,S;V	a2;A	E,140a;A	S,136a;T Hp0(SB);A	136a,F;K	F,F;B	216a,D
A	l0+8(FP),N
A	108a,H
A	l2+16(FP),P
A	152a,M;A	200a,R;A	140a,E;A	204a,I;A	84a,O;A	F,S
B	m+0(FP),F
a2:Z	bb;B	F,G;A$-1237862857,F;B	D,W;Y	D,D;DIVL	S;C(E)(D*4),D;Y	F,F;Y	E,E;U	am;a3:J	R,$3;V	a8;C	12(H),P;A(D)(P*1),R;K	R,R;Z	a8;X$4,R;A(D)(R*1),D;K	D,D;Z	a8;A	P,204a;A$1,N;A$16,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn38024(SB);L 16a,F;A	F,96a
B	m+0(FP),D
B	32(D),H;C	4(F),P;A$1,(H)(P*1);A	F,P;A$3,(H)(P*1);B	D,F;A$20,N;B F,(d);A N,8a;T ·gcasmFwdFn38022(SB);L 16a,F
B	m+0(FP),D
B	32(D),H;C	16(F),P;A$7684,(H)(P*1);A	F,P;B$0,(H)(P*1);C	8(F),P;B$24,(H)(P*1);A	96a,N;C	12(N),P;A	F,(H)(P*1);A	204a,M;A(H)(M*1),R;K	R,R;Z	a5;C	4(R),E;A(H)(E*1),E;K	E,E;Z	a4;C	12(R),E;A(E)(H*1),E;U	a6;a4:Y	F,F;U	a9;a5:J	4(H),$0;Z	a7;Y	E,E;a6:A	P,200a;A	108a,I;Y	F,F;Y	G,G;U	ad;a7:Y	F,F;U	a9;a8:A	M,80(F)
r
a9:A(H)(P*1),M;X$4,M;A(H)(M*1),M;K	M,M;Z	aa;C	8(F),M;A(M)(H*1),G;A	F,M;A(H)(M*1),P;B	D,F;A	N,H
A	l0+8(FP),N
B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn9887(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	ab;B	D,F;A	152a,M;U	a8;aa:B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn10004(SB)
B	m+0(FP),G
J	40(G),$0;V	ab;B	G,F;A	152a,M;U	a8;ab:
r
ac:X$24,E;A	O,F;ad:C	8(E),O;A	O,O;Q(H)(O*1),S;AE$4,S;AF	al;A	E,100a;B	O,208a;A	F,128a;A(H)(P*1),R;C	4(R),S;A(H)(S*1),W;C	1(W),G;A	R,N;A(H)(N*1),P;J	P,G;AF	ae;C	12(R),N;A(H)(N*1),N;U	ah;ae:A	S,196a;K	P,P;Z	af;C(P)(P*2),P;w$1,P;U	ag;af:A$32,P;ag:A	R,104a;A	P,(H)(N*1);C	8(R),M;A(H)(M*1),G;Aq	P,G;C	12(R),P;A	P,192a;A(H)(P*1),N;B	D,F;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn38025(SB);L 16a,F
B	m+0(FP),D
B	32(D),H;A	192a,P;A	F,(H)(P*1);A	196a,P;A(H)(P*1),G;C	1(G),M;A	104a,R;A	100a,E;A	108a,I;B	208a,O;A	P,S;A	G,W;A	F,N;A	128a,F;A	M,G;A	204a,M;ah:A	N,156a;A	G,(H)(S*1);X$8,R;A(H)(R*1),P;Aq	P,W;A	W,188a;C(W)(N*1),R;K	P,P;Z	ai;B	H,216a;A	R,92a;B	D,F;A	R,N;Y	G,G;B F,(d);A N,8a;A G,12a;A P,16a;T Hp6(SB)
B	m+0(FP),D
A	156a,N;B	216a,H;A	204a,M;A	92a,R;A	100a,E;A	108a,I;B	208a,O;A	188a,W;ai:A	E,S;A(S)(H*1),S;C	4(E),G;A	G,G;A(G)(H*1),G;A(H)(O*1),O;C	8(I),P;A(H)(P*1),P;C	16(E),I;A	I,I;C	20(E),D;A	D,D;C(W)(N*1),F;C	8(F),F;A	F,F;k$240,O;C(W)(N*1),M;C	4(M),M;A	M,M;A	R,R;A(I)(H*1),I;A(D)(H*1),D;A	O,(H)(F*1);A	G,(H)(M*1);A	S,(H)(R*1);K	P,P;V	aj;Y	F,F;U	ak;aj:A	I,120a;A	D,116a
B	m+0(FP),F
A	P,N;B F,(d);A N,8a;T ·gcasmFwdFn9955(SB);L 16a,F
B	m+0(FP),G
B	32(G),H;A	116a,D;A	156a,N;A	100a,E;A	120a,I;A	188a,W;ak:C(W)(N*1),M;C	20(M),M;A	M,M;A	D,(H)(M*1);C(W)(N*1),D;C	16(D),D;A	D,D;A	I,(H)(D*1);C(W)(N*1),D;C	12(D),D;A	D,D;A	F,(H)(D*1);C	12(E),D;A	D,D;A(H)(D*1),G;A	204a,D;A(H)(D*1),R;A	128a,F
B	m+0(FP),D
A	96a,N;A	200a,P;A	204a,M;A	108a,I;al:C	1(F),O;C	4(R),S;A(S)(H*1),S;J	S,O;AK	ac;A	G,F;U	a9;am:A	D,D;A(W)(D*1),D;A(D)(W*1),D;K	D,D;Z	an;A	F,72a;A	E,64a;U	b5;an:Y	F,F;ao:K	F,F;Z	b3;B	G,F;A$9581404,N;B F,(d);A N,8a;T ·gcasmFwdFn37997(SB);L 16a,F;A	F,76a
B	m+0(FP),F
A$20,N;B F,(d);A N,8a;T ·gcasmFwdFn38022(SB);L 16a,F;A	F,124a
B	m+0(FP),G
B	32(G),D;C	16(F),H;u$0,(D)(H*1);C	12(F),H;A	H,196a;A$1,(D)(H*1);A	76a,N;C	1(N),H;C	4(F),P;A	P,192a;A	H,(D)(P*1);A	F,P;B	P,208a;A	N,(D)(P*1);B	G,F;A	H,N;B F,(d);A N,8a;T ·gcasmFwdFn38022(SB);L 16a,F
B	m+0(FP),G
B	32(G),D;A	124a,H;C	8(H),P;A	P,184a;A	F,(D)(P*1);A	76a,M;K	M,M;Z	ap;A	F,180a;B	D,232a;A	F,N;A	M,P;B	G,F;A$9581404,G;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB);A	180a,F
B	m+0(FP),G
B	232a,D;A	124a,H;A	184a,P;A	76a,M;ap:X	F,M;A	M,M;u$0,(D)(M*1);A	200a,M;A(D)(M*1),M;C	8(M),R;A	M,M;A	192a,E;A(E)(D*1),I;A(D)(R*1),R;A	R,160a;A(M)(D*1),M;A	M,88a;K	I,I;Z	aq;B	208a,O;A(D)(O*1),S;K	S,S;Z	aq;C-1(I),W;C(S)(M*1),F;J	W,F;AH	as;aq:A(P)(D*1),N;C(I)(M*1),D;C	1024(D),D;B	G,F;A	D,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn38025(SB);L 16a,F
B	m+0(FP),D
B	32(D),H;A	184a,P;A	F,(H)(P*1);A	192a,M;A(M)(H*1),R;A	88a,E;C(R)(E*1),R;C	1024(R),R;A	R,(H)(M*1);B	208a,R;A(R)(H*1),I;K	I,I;Z	ar;B	D,G;A	E,M;A	160a,R;A	192a,E;B	208a,O;B	H,D;A	I,S;A	124a,H;U	at;ar:A	F,I;u$0,(H)(I*1);B	D,G;A	E,M;A	160a,R;A	192a,E;B	208a,O;B	H,D;Y	S,S;A	124a,H;U	at;as:A(P)(D*1),F;at:K	M,M;Z	au;B	D,224a;C(F)(S*1),N;B	G,F;A	R,G;A	M,P;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB)
B	m+0(FP),G
B	224a,D;A	124a,H;A	184a,P;A	88a,M;A	192a,E;B	208a,O;au:A(D)(P*1),R;X(D)(O*1),R;X	M,R;A	R,R;u$0,(D)(R*1);A(D)(O*1),R;C(R)(M*1),I;A	I,(D)(O*1);A(D)(E*1),S;K	S,S;Z	av;K	I,I;Z	av;C-1(S),W;C(R)(M*1),M;C	1(M),M;J	M,W;AC	ax;av:A(D)(P*1),N;C	1025(S),D;B	G,F;A	D,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn38025(SB);L 16a,F
B	m+0(FP),D
B	32(D),H;A	184a,P;A	F,(H)(P*1);A	192a,M;X$1025,(H)(M*1);B	208a,M;A(M)(H*1),R;K	R,R;Z	aw;B	D,G;B	H,D;A	R,I;U	ay;aw:A	F,R;u$0,(H)(R*1);B	D,G;B	H,D;Y	I,I;U	ay;ax:A(D)(P*1),F;ay:B	D,216a;C(F)(I*1),N;B	G,F;A$9582284,G;A$1,P;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB);A	184a,D;B	216a,H;A(H)(D*1),M;B	208a,R;X(H)(R*1),M;t	M;A	M,M;u$0,(H)(M*1);t(H)(R*1)
A	l2+16(FP),M
A	M,R;A$17,(H)(R*1);C	32(M),R;A(R)(H*1),R;C	4(M),E;A	R,(H)(E*1);X$8,M;A	M,200a;A(M)(H*1),N;A(H)(D*1),H;A	H,132a;K	N,N;Z	az
B	m+0(FP),F
B F,(d);A N,8a;T ·gcasmFwdFn38023(SB);A	132a,H;az:
B	m+0(FP),F
A	H,N;B F,(d);A N,8a;T ·gcasmFwdFn37997(SB);L 16a,F;A	F,112a;C	1(F),N;A	N,176a
B	m+0(FP),F
B F,(d);A N,8a;T ·gcasmFwdFn38022(SB);L 16a,F
B	m+0(FP),G
B	32(G),D;K	F,F;Z	b0;A	112a,H;J	H,$-1;Z	b0;A	F,172a;B	D,216a;A	F,N;A	176a,P;B	G,F;A	132a,G;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB);A	172a,F
B	m+0(FP),G
B	216a,D;b0:A	204a,H;u$1,(D)(H*1);A	200a,H;A	F,(D)(H*1);A	196a,H;A(H)(D*1),P;C-1(P),M;A	M,(D)(H*1);J	P,$1;V	b2;A	184a,H;A(H)(D*1),N;K	N,N;Z	b1;B	G,F;B F,(d);A N,8a;T ·gcasmFwdFn38023(SB)
B	m+0(FP),G
b1:B	G,F;A	124a,N;B F,(d);A N,8a;T ·gcasmFwdFn38023(SB)
B	m+0(FP),G
b2:B	G,F;A	152a,M;U	a8;b3:C	4(H),D;t(W)(D*1);A(W)(R*1),D;C	8(D),M;A(W)(M*1),M;A	D,D;A(W)(D*1),P;B	G,F;A	M,G;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn9887(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	ab;B	D,F;A	152a,M;U	a8;b4:A	204a,I;b5:A	D,S;A(W)(S*1),S;C	12(S),I;A(W)(I*1),I;K	O,O;V	b6;K	I,I;Z	b8;C	4(S),I;A(W)(I*1),I;J	I,F;V	b8;U	ba;b6:J	I,$1;Z	b8;C	8(S),I;A(W)(I*1),I;J	I,E;V	b8;A	S,80a;A	F,I;Q(I)(W*1),I;C	4(S),P;A(W)(P*1),P;A	P,S;Q(S)(W*1),S;J	S,I;Z	b7
A	l2+16(FP),P
U	b8;b7:A	D,60a;A	F,N;B	G,F;A	P,G;A	E,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn37983(SB);L 24a,F
B	m+0(FP),D
B	32(D),H;K	F,F;Z	b9;A	72a,F;B	D,G;A	60a,D
A	l0+8(FP),N
A	l2+16(FP),P
A	152a,M;A	200a,R;A	64a,E;A	84a,O;B	H,W;A	108a,H;b8:X$8,D;A(D)(W*1),D;K	D,D;V	b4;A	204a,I;Y	F,F;U	ao;b9:B	D,G
A	l0+8(FP),N
A	l2+16(FP),P
A	152a,M;A	200a,R;A	80a,S;B	H,W;A	108a,H;ba:A	S,D;A(W)(D*1),D;C-4(M),E;A	E,E;A	D,(W)(E*1);A	204a,I;A$1,F;U	ao;bb:T	Tdiv(SB);bc:A	I,O;A	W,S;A	204a,I;bd:A	S,168a;A	O,W;f	D,W;s(W),W;q$2,S;A	168a,I;C(I)(S*8),I;Y	I,W;C	1(O),I;C(E)(G*1),O;J	I,O;AF	bc;A	204a,I;A	G,O;be:A	N,S;C	12(N),G;A(D)(G*1),G;A(D)(S*1),S;K	G,G;V	bf;A	E,68a;A	S,148a;A	G,144a;A	W,164a;T Hp0(SB);A	144a,F;K	F,F;A	F,G;B	216a,D
A	l0+8(FP),N
A	108a,H
A	l2+16(FP),P
A	152a,M;A	200a,R;A	68a,E;A	204a,I;A	84a,O;A	148a,S;A	164a,W
B	m+0(FP),F
bf:Z	bg;A	W,F;B	D,W;Y	D,D;DIVL	G;C(S)(D*4),D
B	m+0(FP),G
A	O,F;U	am;bg:T	Tdiv(SB);Af	F,F

TEXT ·Fn1008(SB),$128-16
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
B	32(F),D;A	80(F),P;A	P,100a;C-288(P),E;A	E,80(F);C-8(P),I;B$0,(D)(I*1);C-12(P),O;A$0,(D)(O*1);C	28(N),S;A(S)(D*1),S;C-4(S),W;J	W,$-4;AC	a9
A	N,l0+8(FP)
A	G,l1+12(FP)
A	E,96a;A	I,116a;A	O,112a;A	S,88a;C	56(N),W;Q(W)(D*1),W;C	48(N),H;J	W,$6;V	a0;A	H,W;A(W)(D*1),W;U	a1;a0:A	H,84a;A	H,N;A$1,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn11520(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	aa;K	F,F;Z	a8;B	32(D),E
A	l1+12(FP),G
A	l0+8(FP),N
A	100a,P;A	116a,I;A	112a,O;A	88a,S;B	E,D;A	F,W
B	m+0(FP),F
A	96a,E;a1:J	S,$1;Z	a7;C	72(N),H;Q(D)(H*1),H;C	64(N),M;J	H,$4;V	a2;A	M,H;B(D)(H*1),H;B	H,(D)(I*1);U	a3;a2:A	M,76a;A	W,80a;C-8(P),G;A	M,N;A$2,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn11526(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	aa;K	F,F;Z	a6;B	32(D),E;B	D,F
A	l1+12(FP),G
A	l0+8(FP),N
A	100a,P;A	116a,I;A	112a,O;A	88a,S;A	80a,W;B	E,D;A	96a,E;a3:J	S,$3;V	a5;B	·_consts+56(SB),S;C	88(N),H;Q(D)(H*1),H;C	80(N),M;A(D)(S*1),S;J	H,$8;V	ah;A	M,N;A(D)(N*1),N;K	S,S;Z	aj;C	16(N),H;A(D)(H*1),H;J	H,S;Z	aj;C	16(S),R;Q(D)(R*1),R;AE$0,R;AH	ak;C	312(H),R;A(D)(R*1),R;K	R,R;Z	a4;X$328,H;A(D)(H*1),H;AD	R;U	an;a4:Y	R,R;U	al;a5:A$1,N;U	ac;a6:B	D,F;A$9,N;A$2,G;Y	P,P;A	P,H;A	76a,M;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn11503(SB)
B	m+0(FP),D
J	40(D),$0;V	aa;U	ab;a7:A$1,N;U	ac;a8:B	D,F;A$9,N;A$1,G;Y	P,P;A$4,H;A	84a,M;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn11503(SB)
B	m+0(FP),D
J	40(D),$0;V	aa;U	ab;a9:A$1,N;A$3,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn11502(SB)
B	m+0(FP),F
J	40(F),$0;V	aa;A$1,N;Y	G,G;A	G,P;A	G,H;A	G,M;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn11503(SB)
B	m+0(FP),D
J	40(D),$0;Z	ab;aa:
r
ab:A	100a,F;A	F,80(D)
r
ac:B(D)(I*1),S;A$2147483648,I;j	S,I;AU	ag;C-1(N),E;J	E,$8;AF	ad;A$3,N;A$8971602,G;Y	P,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn11511(SB)
B	m+0(FP),D
J	40(D),$0;V	aa;U	ab;ad:A	N,92a;B	·_consts+40(SB),E;C-272(P),I;A	I,(D)(E*1);B	·_consts+48(SB),E;A(E)(D*1),E;C-16(P),I;A	I,108a;A	I,I;A	E,(D)(I*1);X$12,E;t(D)(E*1);C	20(W),G;C	16(W),E;A(D)(E*1),D;C-12(P),N;A	N,104a;C(W)(D*1),P;C	20(P),P;Y	H,H;A	H,M;A$1,R;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;A R,28a;T ·gcasmFwdFn1060(SB);L 32a,F
B	m+0(FP),D
J	40(D),$0;V	aa;K	F,F;V	ae;B	D,F;A$1,N;A$9057686,G;Y	P,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn11511(SB)
B	m+0(FP),F
J	40(F),$0;V	aa;U	af;ae:B	32(D),M;A	112a,R;A(R)(M*1),N;A	116a,R;B(R)(M*1),G;B	D,F;A	92a,P;A	108a,H;B F,(d);A N,8a;B G,16a;A P,24a;A H,28a;T ·gcasmFwdFn1058(SB);L 32a,F
B	m+0(FP),D
J	40(D),$0;V	aa;B	32(D),H;A	100a,P;X$-16,P;A(P)(H*1),N;A	F,G;B	D,F;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn1051(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	aa;B	32(D),G
A	l1+12(FP),H
C	8(H),P;A$262,(G)(P*1);A	H,H;A	F,(G)(H*1);B	D,F;af:A	104a,N;B F,(d);A N,8a;T ·gcasmFwdFn1045(SB)
B	m+0(FP),F
J	40(F),$0;V	aa;A	108a,N;B F,(d);A N,8a;T ·gcasmFwdFn1045(SB)
B	m+0(FP),G
J	40(G),$0;V	aa;B	32(G),F;f	·_consts+40(SB),F;B$0,(F);B	G,D;U	ab;ag:C-280(P),H;A$2147483647,(D)(H*1);A	E,H;B$-9223372036854775808,M;B	M,(D)(H*1);A$2,N;A$9101269,G;A	E,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn11511(SB)
B	m+0(FP),D
J	40(D),$0;V	aa;U	ab;ah:K	S,S;V	ai;A$9,N;A$3,G;Y	P,P;A$18,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn11503(SB)
B	m+0(FP),D
J	40(D),$0;V	aa;U	ab;ai:C	4(S),R;A(D)(R*1),P;X$20,P;A$3,N;A	N,G;Y	H,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn11503(SB)
B	m+0(FP),D
J	40(D),$0;V	aa;U	ab;aj:C-8(N),S;A	S,S;A(D)(S*1),N;U	ac;ak:X$8,H;A(D)(H*1),H;J	H,S;Aa	R9B;Q	R9B,R;Z	al;K	H,H;V	ak;al:K	R,R;V	aj;U	ah;am:X$4,H;AD	R
A	l1+12(FP),G
an:A	H,G;A(D)(G*1),G;J	G,S;Aa	CL;Q	CL,G;Z	ao;K	R,R;V	am;A	G,R
A	l1+12(FP),G
U	al;ao:A	G,R
A	l1+12(FP),G
U	al

TEXT ·Fn10510(SB),$184-16
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
B	32(F),D;C	28(N),H;A(D)(H*1),H;K	H,H;V	a3;C	16(N),H;A(H)(D*1),H;X$-32,H;A	H,H;A(H)(D*1),H;K	H,H;Z	a2;A	H,M;A(M)(D*1),N;K	N,N;Z	a2;X$14,H;Q(H)(D*1),H;J	H,$1;Z	a1
A	G,l1+12(FP)
A	N,104a;C	92(N),H;A(H)(D*1),H;A	H,100a;A	H,M;B	M,160a;A(M)(D*1),R;K	R,R;V	a0;Y	R,R;U	a8;a0:Y	P,P;U	a6;a1:Y	N,N;A$9049254,G;A	N,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn13876(SB)
B	m+0(FP),D
J	40(D),$0;V	a4
r
a2:A$8521288,N;Y	G,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn13880(SB)
B	m+0(FP),D
J	40(D),$0;V	a4
r
a3:B F,(d);T ·gcasmFwdFn11501(SB)
B	m+0(FP),G
J	40(G),$0;V	a4
r
a4:
r
a5:A	E,P;a6:C	16(H),E;A(D)(E*1),I;C(I)(P*4),I;A	I,I;A(D)(I*1),I;K	I,I;Z	a7;A	P,80a;A	E,140a;Y	R,R;U	b3;a7:C	1(P),E;J	R,E;AK	a5;a8:J	R,$257;AF	ac;C	8(H),E;B(D)(E*1),E;AN	E,E;AP	a9;AY	X0,X0;Ag	E,X0;U	aa;a9:B	E,I;k$1,E;B	I,O;BA$1,I;Ak	E,I;AY	X0,X0;Ag	I,X0;AQ	X0,X0;B	O,E;aa:A	R,I;AY	X1,X1;Ag	I,X1;AM	·gcf64_3f847ae147ae147b(SB),X2;AT	X2,X1;An	X1,X0;AH	ab;A	R,P;U	al;ab:A$1,H;U	ad;ac:A$1,H;ad:K	H,H;Z	af;C	48(N),H;B(D)(H*1),M;AN	M,M;Z	ae;A	H,140a;Y	D,D;Y	P,P;U	ak;ae:Y	H,H;U	ah;af:A$-1,F;ag:X$8,G;K	F,F;A$3,F;A$2,N;y	N,F;A	F,(D)(G*1)
r
ah:C	40(N),P;Q(P)(D*1),M;J	M,$1;V	ai;A	P,140a;A	H,112a;C	36(N),G;A	G,136a;A(G)(D*1),N;B F,(d);A N,8a;T ·gcasmFwdFn37516(SB)
B	m+0(FP),G
B	32(G),D;A	140a,G;u$0,(D)(G*1);A	136a,G;A$0,(D)(G*1)
A	l1+12(FP),G
A	104a,N;A	112a,H;ai:C	20(N),P;A(P)(D*1),P;X$24,N;A	P,(D)(N*1);A	H,F;U	ag;aj:B	D,F;A	104a,N;B	M,D;A	I,P;ak:B	D,144a;A	P,116a;B	D,G;A$1,P;B F,(d);A N,8a;B G,16a;A P,24a;T ·gcasmFwdFn37522(SB);L 32a,F
B	m+0(FP),D
J	40(D),$0;V	a4;B	32(D),H;B	144a,M;INCQ	M;A	140a,R;B(R)(H*1),E;A	116a,I;AA	F,I;j	E,M;AK	aj;B	D,F
A	l1+12(FP),G
A	104a,N;B	H,D;A	I,H;U	ah;al:A	R,I;w$1,R;J	I,$514;AF	am;AY	X1,X1;Ag	R,X1;AT	X2,X1;An	X0,X1;AK	al;am:J	P,R;Z	au;A	P,132a;B	E,152a;A	R,136a;K	R,R;V	an;Y	D,D;U	ao;an:A	R,D;AA$4,R;z$2,D;J	R,$65536;AF	ao;B	D,R;BA$32,R;K	R,R;A$-1,R;y	R,D;ao:A	D,92a;A	D,N;B F,(d);A N,8a;T ·gcasmFwdFn38022(SB);L 16a,F;A	F,96a
B	m+0(FP),G
B	32(G),D;B	D,168a;K	F,F;Z	ar;C-4(F),H;A	H,H;Q(H)(D*1),H;K$3,H;V	ap;K	F,F;U	ar;ap:A	92a,P;K	P,P;V	aq;K	F,F;U	ar;aq:A	F,N;B	G,F;Y	G,G;B F,(d);A N,8a;A G,12a;A P,16a;T Hp6(SB);A	96a,D;K	D,D;A	D,F
B	m+0(FP),G
B	168a,D;ar:Z	as;A	100a,H;X$16,H;A	H,140a;A(H)(D*1),N;B	152a,P;AN	P,P;Z	av;A	N,120a;A	132a,P;A	136a,M;Y	R,R;U	aw;as:A	104a,N;J	N,$-8;Z	at;C	8(N),H;C	12(N),M;A$0,(D)(M*1);A	H,H;A$14,(D)(H*1);at:B	G,F
A	l1+12(FP),G
Y	H,H;U	ad;au:A$1,H;U	ad;av:B	G,F;B F,(d);A N,8a;T ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),D;B	160a,G;A	136a,H;A	H,(D)(G*1);A	140a,G;A	96a,H;A	H,(D)(G*1)
A	l1+12(FP),G
A	104a,N;A$1,H;U	ad;aw:C(N)(R*4),E;A	E,E;A(E)(D*1),E;K	E,E;Z	ax;A	R,72a;U	az;ax:t	R;J	P,R;V	aw;U	av;ay:A	W,F;B	S,D;A	O,E;az:C	24(E),I;A(I)(D*1),O;C	28(E),S;A(S)(D*1),S;K	M,M;V	b0;A	E,88a;A	I,128a;A	O,124a;A	S,108a;T Hp0(SB);A	136a,F;K	F,F;A	96a,F
B	m+0(FP),G
B	168a,D;A	120a,N;A	140a,H;A	132a,P;A	136a,M;A	72a,R;A	88a,E;A	128a,I;A	124a,O;A	108a,S;b0:Z	b1;A	F,W;A	S,F;B	D,S;Y	D,D;DIVL	M;C(W)(D*4),D;A	D,D;A(D)(S*1),F;A	F,(S)(I*1);A	E,(S)(D*1);K	O,O;V	ay;A	W,F;B	S,D;U	ax;b1:T	Tdiv(SB);b2:A	I,O;A	R,I;A	O,R;b3:C	8(I),O;B(D)(O*1),O;j	O,$-1;Z	b4;C	16(I),R;B	O,(D)(R*1);C	24(I),R;A(D)(R*1),R;U	b7;b4:A	R,84a;C	24(I),O;A(D)(O*1),O;A	O,76a;K	R,R;Z	b5;C	24(R),S;A	O,(D)(S*1);U	b6;b5:A(D)(E*1),S;C(S)(P*4),S;A	S,S;A	O,(D)(S*1);b6:A	I,N;B F,(d);A N,8a;T ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),D;A	100a,G;C	8(G),H;DECQ(D)(H*1)
A	l1+12(FP),G
A	104a,N;A	100a,H;A	80a,P;B	160a,M;A	140a,E;A	76a,R;A	84a,I;b7:K	R,R;V	b2;A(D)(M*1),R;U	a7

TEXT ·Fn11283(SB),$176-28
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
B	32(F),D;A	80(F),M;C-32(M),R;A	R,80(F);C	4(N),E;A(E)(D*1),E;K	E,E;V	a0;Y	G,G;U	a7;a0:A	E,I;A(I)(D*1),O;J	O,$-1;V	a1;Y	G,G;U	a7;a1:
B	F,m+0(FP)
A	N,l0+8(FP)
A	G,l1+12(FP)
A	P,l2+16(FP)
A	M,100a;A	R,92a;A	E,96a;B	I,160a;C	4(E),M;A	M,132a;Q(M)(D*1),M;C	8(E),R;A	R,128a;B(R)(D*1),D;B	D,136a;K	M,M;A$0,H;A$64,M;y	M,H;j	D,$-1;A$0,D;y	H,D;A	O,N;A	D,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn14035(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a8;B	32(D),I;K	F,F;AJ	a2;U	a9;a2:
A	l0+8(FP),O
X$116,O;A(O)(I*1),O;K	O,O;V	a3;A	100a,M;A	F,G;B	D,F;U	a7;a3:X$20,O;A(I)(O*1),N;K	N,N;V	a4;A	100a,M;A	F,G;B	D,F;U	a7;a4:A	N,O;A(I)(O*1),O;K	O,O;V	a5;A	100a,M;A	F,G;B	D,F;U	a7;a5:C	12(O),S;Q(S)(I*1),S;AE$0,S;AF	a6;A	100a,M;A	F,G;B	D,F;U	a7;a6:A	F,88a;C	16(O),S;A(I)(S*1),W;C(F)(W*1),R;A	R,(I)(S*1);X$20,O;A(I)(O*1),E;B	D,F;A$7,G;Y	P,P;A	P,H;A	H,M;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;A R,28a;A E,32a;T ·gcasmFwdFn11210(SB)
B	m+0(FP),D
J	40(D),$0;V	a8;B	D,F;A	100a,M;A	88a,G;a7:A	M,80(F);A	G,F
A F,r0+24(FP)
r
a8:Y	F,F
A F,r0+24(FP)
r
a9:A	F,80a;B	·_consts+168(SB),H;A(I)(H*1),H;J	H,$6;V	al;A	132a,H;Q(I)(H*1),M;J	M,$1;V	ak;A	96a,M;C	5(M),R;A	R,124a;u$0,(I)(R*1);B	160a,E;A(I)(E*1),O;A	100a,N;C-4(N),S;A	S,120a;A$2,(I)(S*1);C-8(N),W;A	W,116a;A	O,(I)(W*1);B	136a,O;j	O,$-1;V	aa;A$-1,P;U	ac;aa:A	128a,R;B(I)(R*1),P;j	P,$2147482;AC	ab;A$-1,P;U	ac;ab:B	P,152a;C	16(M),G;B(I)(G*1),F;A$1000,N;B F,(d);B N,8a;T Hp28(SB);B 16a,F;B	152a,G;IMUL3Q	$1000,G,G;f	F,G
B	m+0(FP),D
A	100a,N;B	G,P;ac:X$-8,N;A	N,112a;B	D,F;A$1,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn14047(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a8;B	32(D),M;A	100a,R;C-2(R),E;Ah(E)(M*1),I;AI(I),I;K	F,F;AR	I,F;K	F,F;Z	aj;AJ	ai;B	·_consts+168(SB),H;A(M)(H*1),H;J	H,$27;V	am;A	E,108a;B	136a,H;j	H,$-1;U	ae;ad:B	136a,H;j	H,$-1;A	100a,R;A	108a,E;ae:B	160a,I;A(M)(I*1),O;A	120a,S;A$2,(M)(S*1);A	116a,W;A	O,(M)(W*1);V	af;A$-1,G;U	ah;af:A	128a,O;B(M)(O*1),F;j	F,$2147482;AC	ag;A$-1,G;U	ah;ag:B	F,144a;A	96a,G;X$16,G;B(M)(G*1),F;A$1000,N;B F,(d);B N,8a;T Hp28(SB);B 16a,F;B	144a,G;IMUL3Q	$1000,G,G;f	F,G
B	m+0(FP),D
ah:B	D,F;A	112a,N;A	G,P;A$1,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn14047(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a8;B	32(D),M;A	108a,R;Ah(M)(R*1),E;AI(E),E;K	F,F;AR	E,F;K	F,F;Z	aq;AJ	ai;B	·_consts+168(SB),H;A(M)(H*1),H;J	H,$27;Z	ad;U	ap;ai:B	160a,R;A(M)(R*1),N;A	132a,R;Q(M)(R*1),M;K	M,M;A$0,H;A$64,M;y	M,H;B	136a,M;j	M,$-1;A$0,M;y	H,M;B	D,F
A	l1+12(FP),G
A	l2+16(FP),P
A	M,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn14035(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a8;B	32(D),I;K	F,F;AW	a9;U	a2;aj:A$6,F;U	ao;ak:B	D,F;A	100a,M;Y	G,G;U	a7;al:A	100a,R;B	I,M;am:
A	l0+8(FP),E
C	101(E),I;Q(I)(M*1),M;AE$0,M;AH	an;B	D,F;A	R,M;A	80a,G;U	a7;an:A	H,84a;B	D,F;A	H,N;Y	G,G;A	G,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn10949(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a8;A	F,104a;B	32(D),I;A	100a,O;C-24(O),S;A	F,(I)(S*1);X$-28,O;A	84a,S;A	S,(I)(O*1);A	92a,E;A	E,O
A	l2+16(FP),S
A	S,(I)(O*1);B	D,F
A	l0+8(FP),N
Y	G,G;A$2,P;A$1,H;A$54,M;A$8619322,R;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;A R,28a;A E,32a;T ·gcasmFwdFn11193(SB)
B	m+0(FP),F
J	40(F),$0;V	a8;A	104a,N;B F,(d);A N,8a;T ·gcasmFwdFn11415(SB)
B	m+0(FP),G
J	40(G),$0;V	a8;B	G,F;A	100a,M;A	80a,G;U	a7;ao:A	124a,E;u$1,(M)(E*1);A	F,H;U	am;ap:A	100a,R;U	am;aq:A	100a,R;A$27,F;U	ao

TEXT ·Fn11928(SB),$0-24
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
L l3+20(FP),H
B	32(F),F;J	G,$1;Z	a2;J	G,$2;Z	a1;C	16(P),D;A	G,(F)(D*1);B	·_consts+368(SB),D;A(F)(D*1),D;X$44,D;A(F)(D*1),M;C	1(M),R;A	R,(F)(D*1);C	12(H),D;A	M,(F)(D*1);A	N,M;u$2,(F)(M*1);C	27(H),M;u$2,(F)(M*1);C	24(H),M;u$56,(F)(M*1);A(F)(D*1),D;X$8,N;A	D,(F)(N*1);B	·_consts+368(SB),D;A(F)(D*1),D;X$44,D;A(F)(D*1),N;C	1(N),M;A	M,(F)(D*1);C	4(H),D;A	N,(F)(D*1);q$2,G;X$12,G;J	G,$32;AF	a0;B	·_consts+368(SB),D;A(F)(D*1),D;X$44,D;w$4,G;X(F)(D*1),G;AD	G;A	G,(F)(D*1);a0:J	H,P;Z	a4;C-24(H),G;U	a6;a1:C	16(H),G;A$0,(F)(G*1);C	24(H),G;u$53,(F)(G*1);C	26(P),G;Q(G)(F*1),G;C	25(H),D;u	CL,(F)(D*1);C	8(P),G;A(G)(F*1),D;C	4(H),M;A	D,(F)(M*1);B	·_consts+368(SB),D;A(F)(D*1),D;X$44,D;A(F)(D*1),M;C	1(M),R;A	R,(F)(D*1);A	N,D;C	27(H),R;X$12,H;A	M,(F)(H*1);u$2,(F)(D*1);u$2,(F)(R*1);A(F)(H*1),D;X$8,N;A	D,(F)(N*1);C	4(P),D;A$-1,(F)(D*1);C	24(P),D;A$0,(F)(D*1);B$-1,(F)(G*1)
r
a2:C	26(H),G;Q(G)(F*1),D;J	D,$1;V	a3;A	N,G;u$1,(F)(G*1);B	·_consts+368(SB),G;A(F)(G*1),G;X$124,G;C	8(H),D;A(F)(D*1),P;q$4,P;X(F)(G*1),P;A	P,G;B(F)(G*1),G;X$8,P;A(F)(P*1),P;C	16(N),M;A	P,(F)(M*1);X$8,N;B	G,(F)(N*1);B	·_consts+368(SB),G;A(F)(G*1),G;X$124,G;A(F)(D*1),N;q$4,N;X(F)(G*1),N;C	8(N),G;A$0,(F)(G*1);C	4(H),G;A$-1,(F)(G*1);C	24(H),G;A$0,(F)(G*1);B$-1,(F)(D*1)
r
a3:AZ$512,(F)(G*1);C	8(H),G;A(F)(G*1),P;A$-1,(F)(G*1);C	4(H),G;A	P,(F)(G*1);B	·_consts+368(SB),G;A(F)(G*1),G;X$44,G;A(F)(G*1),P;C	1(P),M;A	M,(F)(G*1);A	N,G;C	25(H),M;C	16(H),R;C	24(H),E;X$12,H;A	P,(F)(H*1);u$2,(F)(G*1);u	DL,(F)(M*1);A$6,(F)(R*1);u$51,(F)(E*1);A(F)(H*1),G;C	8(N),D;A	G,(F)(D*1)
r
a4:
r
a5:X$-28,G;a6:C	20(G),D;A	D,D;Q(F)(D*1),D;J	D,$54;V	a7;C	8(G),D;A	D,D;A(F)(D*1),H;J	H,$-1;V	a8;A	N,(F)(D*1);U	a8;a7:J	D,$55;V	a8;C	8(G),D;A	D,D;A(F)(D*1),H;J	H,$-1;V	a8;A	G,H;A	N,(F)(H*1);A	N,(F)(D*1);a8:C-4(G),D;J	P,D;V	a5;U	a4

TEXT ·Fn11956(SB),$104-20
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
A	80(F),D;A	D,72a;C-16(D),H;A	H,80a;B	32(F),M;A	H,80(F);K	P,P;Z	a5;C	8(P),R;Q(R)(M*1),E;J	E,$6;V	a0;A	P,E;A(E)(M*1),E;X$4,E;Q(E)(M*1),E;AE$6,E;AF	a0;A	R,84a;A	P,N;B F,(d);A N,8a;T ·gcasmFwdFn11823(SB)
B	m+0(FP),F
J	40(F),$0;V	a7;B	32(F),M
A	l1+12(FP),G
A	72a,D
A	l0+8(FP),N
A	80a,H
A	l2+16(FP),P
A	84a,R;a0:C	216(N),E;A(E)(M*1),E;K	E,E;Z	a1;A	N,I;Q(M)(I*1),I;J	I,$2;Z	a2;a1:C	352(N),E;U	a3;a2:B	·_consts+376(SB),I;A(I)(M*1),I;X	E,I;A	I,I;A(I)(M*1),E;X$12,E;a3:A	E,E;A	H,I;C	4(G),O;C-8(D),S;A(E)(M*1),E;A	G,(M)(I*1);A(M)(O*1),I;K$64,I;A$262,I;A$6,O;y	O,I;A	I,(M)(S*1);Q(M)(R*1),R;J	R,$4;V	a4;A	P,D;B(M)(D*1),G;A	E,N;A	H,P;B F,(d);A N,8a;B G,16a;A P,24a;T ·gcasmFwdFn13300(SB);L 32a,F
B	m+0(FP),F
J	40(F),$0;V	a7;B	32(F),M
A	l1+12(FP),G
A	72a,D
A	l0+8(FP),N
A	80a,H
A	l2+16(FP),P
U	a5;a4:A	P,D;A(M)(D*1),G;A	E,N;A	H,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn13285(SB);L 24a,F
B	m+0(FP),F
J	40(F),$0;V	a7;B	32(F),M
A	l1+12(FP),G
A	72a,D
A	l0+8(FP),N
A	80a,H
A	l2+16(FP),P
a5:C	180(N),R;A(R)(M*1),R;K	R,R;Z	a6;C	168(N),E;A(E)(M*1),E;q$2,E;k$16,E;C	176(N),I;C-32(E),O;As	O;Aq	R,O;X	E,O;X(M)(I*1),O;C-32(O),I;U	ac;a6:K	P,P;A$1,R;U	a8;a7:
r
a8:B	R,88a;A$104,G;A$128,H;y	H,G;X$-8,D;A$11,(M)(D*1);C	4(N),D;A(M)(D*1),D;A	D,76a;A	G,N;B F,(d);A N,8a;T ·gcasmFwdFn11413(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	a7;B	32(G),D;C	40(F),R;A	76a,E;A	E,(D)(R*1);C	32(F),R;A$64,(D)(R*1);C	8(F),R;B$1028,(D)(R*1);A	F,R;B$940597837825,I;B	I,(D)(R*1);C	16(F),R;C	32(F),I;A	I,(D)(R*1);C	4(E),R;A(R)(D*1),R;C	72(F),E;B$4,(D)(E*1);C	64(F),E;B	88a,I;B	I,(D)(E*1);C	52(F),E;B$274877906944,I;B	I,(D)(E*1);C	20(F),E;C	56(F),I;A	I,(D)(E*1);C	88(F),E
A	l1+12(FP),I
A	I,(D)(E*1);C	80(F),E;A$64,(D)(E*1);C	24(F),E;C	80(F),O;A	O,(D)(E*1);C	100(F),E;A$0,(D)(E*1);C	4(I),E;A(E)(D*1),E;C	96(F),O;C	48(F),S;K$64,E;A$262,E;A$6,W;y	W,E;A	E,(D)(O*1);K$64,R;A$262,R;y	W,R;A	R,(D)(S*1)
A	l2+16(FP),R
K	R,R;Z	a9;C	104(F),E;A$64,(D)(E*1);C	124(F),E;A$0,(D)(E*1);C	8(R),E;A(E)(D*1),E;C	120(F),O;A	E,(D)(O*1);A	R,R;B(R)(D*1),R;C	112(F),E;B	R,(D)(E*1);C	104(F),R;U	aa;a9:Y	R,R;aa:C	28(F),E;A	R,(D)(E*1);A	80a,P;A	P,R;A	F,(D)(R*1);B	G,F
A	l0+8(FP),N
A	I,G;A$1,H;Y	M,M;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn11626(SB);L 32a,F
B	m+0(FP),D
J	40(D),$0;V	a7;B	32(D),G;X$12,F;AA$64,(G)(F*1);A	72a,F;A	F,80(D)
r
ab:A	E,O;AA$-32,O;X	O,I;AD	R;ac:C	8(I),O;A	O,O;Q(M)(O*1),O;K	O,O;Z	ad;A	I,O;A(O)(M*1),O;C	12(O),S;Q(M)(S*1),S;AE$6,S;AF	ae;ad:J	R,$1;V	ab;U	af;ae:A	O,E;A(E)(M*1),E;X$20,E;A(M)(E*1),E;X$8,E;B(M)(E*1),E;z$32,E;B$4294967296,I;Ah(E)(I*1),R;SARQ$32,R;K	P,P;U	a8;af:K	P,P;A$1,R;U	a8

TEXT ·Fn12113(SB),$88-16
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
B	32(F),H;B	·_consts+32(SB),P;A(P)(H*1),P;K	P,P;V	a0;B	·_consts+384(SB),P;A(H)(P*1),P;K	P,P;Z	a6;A	P,D;U	a1;a0:
r
a1:C	24(P),M;Q(M)(H*1),M;J	M,$8;Z	a7;C	12(P),M;A(M)(H*1),M;K	M,M;Z	a2;A	M,R;Q(R)(H*1),R;J	R,$1;V	a4;X$12,M;A(M)(H*1),M;K	M,M;V	a3;a2:X$32,P;A(P)(H*1),P;K	P,P;V	a1;U	a5;a3:A	D,P;U	a6;a4:A	D,P;U	a6;a5:A	D,P;a6:Y	D,D;U	a8;a7:X$16,P;A(P)(H*1),P;A	P,M;A	D,P;A	M,D;a8:K	D,D;V	a9;K	P,P;V	aw;U	au;a9:A$1245960,P;aa:C	44(N),M;A	N,R;Q(R)(H*1),R;A(M)(H*1),M;J	R,$1;Z	ab;C	60(N),R;A(R)(H*1),R;C(M)(R*1),M;C	3(M),M;U	ac;ab:X$3,M;ac:
B	F,m+0(FP)
A	N,l0+8(FP)
A	G,l1+12(FP)
q$4,M;B	·_consts+392(SB),R;A(R)(H*1),R;B	·_consts+400(SB),E;A(H)(E*1),I;n	I,R;J	M,R;AK	ad;X	I,M;A	M,(H)(E*1);U	ae;ad:A	P,52a;A	D,48a;A	M,N;B F,(d);A N,8a;T ·gcasmFwdFn12045(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	ar;B	32(G),H;A	52a,P;AA$262144,P
A	l1+12(FP),G
A	48a,D
A	l0+8(FP),N
A	F,I
B	m+0(FP),F
ae:A	I,60a;C	28(I),M;A$0,(H)(M*1);C	24(I),M;A	P,(H)(M*1);C	16(I),P;A	D,(H)(P*1);C	12(I),P;A	N,(H)(P*1);B	·_consts+384(SB),P;A(H)(P*1),P;K	P,P;V	af;Y	P,P;A$28089216,D;U	ag;af:B F,(d);T ·gcasmFwdFn12041(SB);L 8a,F
B	m+0(FP),G
J	40(G),$0;V	ar;B	32(G),H;B	·_consts+384(SB),P;A(H)(P*1),P
A	l1+12(FP),G
A	l0+8(FP),N
A	60a,I;A	F,D
B	m+0(FP),F
ag:C	32(I),M;A	P,(H)(M*1);C	36(I),P;A	D,(H)(P*1);C	8(I),P;A	G,(H)(P*1);C	4(I),P;A$0,(H)(P*1);C	68(N),P;A(P)(H*1),P;A	I,M;A	P,(H)(M*1);C	60(N),P;A(H)(P*1),P;K	P,P;Z	ah;A	I,N;B F,(d);A N,8a;T ·gcasmFwdFn12042(SB)
B	m+0(FP),F
J	40(F),$0;V	ar;B	32(F),H
A	l0+8(FP),N
A	60a,I;ah:C	36(N),P;A(H)(P*1),M;K	M,M;V	aj;A	P,68a;C	56(N),G;A	G,64a;A(G)(H*1),N;B F,(d);A N,8a;T ·gcasmFwdFn11462(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	ar;B	32(G),H;A	68a,M;A	F,(H)(M*1);A	64a,M;A(M)(H*1),P;K	P,P;V	ai;A	60a,I;A	F,M;B	G,F;U	aj;ai:A	F,56a;B	H,72a;A	F,N;B	G,F;Y	G,G;B F,(d);A N,8a;A G,12a;A P,16a;T Hp6(SB)
B	m+0(FP),F
A	60a,I;A	56a,M;B	72a,H;aj:AE$0,M;AH	ak;B	·_consts+376(SB),P;A(H)(P*1),P;X	M,P;A	P,P;A(H)(P*1),M;ak:B	·_consts+384(SB),P;A	I,(H)(P*1);C	40(I),P;A	M,(H)(P*1);B	·_consts+408(SB),P;A(H)(P*1),P;J	P,$-1;Z	al;A	I,N;B F,(d);A N,8a;T ·gcasmFwdFn13608(SB)
B	m+0(FP),F
J	40(F),$0;V	ar;B	32(F),H;A	60a,I;al:f	·_consts+416(SB),H;L(H),H;B	64(F),P;j	P,H;AC	at;B	56(F),P;z$4,H;B(P)(H*1),M;B	8(P)(H*1),D;B	Ty0(SB),N;j	M,N;V	as;B(D),G;A	I,N;g$-24;T	G;g$24
B	m+0(FP),F
J	40(F),$0;V	ar;B	32(F),G;A	60a,D;C	26(D),H;Q(H)(G*1),H;AE$2,H;AH	aq;B	·_consts+424(SB),D;A(D)(G*1),N;C	8(N),H;A(H)(G*1),P;A	P,(G)(D*1);A	P,D;B(G)(D*1),D;B	·_consts+400(SB),P;B	D,(G)(P*1);C	4(N),D;A(D)(G*1),D;n	N,D;J	D,$16384;V	an;B	·_consts+456(SB),D;A(G)(D*1),D;J	D,$31;AC	am;B F,(d);A N,8a;T ·gcasmFwdFn11415(SB)
B	m+0(FP),G
J	40(G),$0;V	ar
r
am:B	·_consts+464(SB),F;A(G)(F*1),F;A	F,(G)(H*1);B	·_consts+456(SB),F;t	D;A	D,(G)(F*1);B	·_consts+464(SB),F;A	N,(G)(F*1)
r
an:B	·_consts+432(SB),P;A(G)(P*1),P;J	P,$31;AK	ao;B	·_consts+440(SB),M;A(M)(G*1),M;J	M,D;Z	ap;ao:B F,(d);A N,8a;T ·gcasmFwdFn11415(SB)
B	m+0(FP),G
J	40(G),$0;V	ar
r
ap:B	·_consts+448(SB),F;A(G)(F*1),F;A	F,(G)(H*1);B	·_consts+432(SB),F;C	1(P),D;A	D,(G)(F*1);B	·_consts+448(SB),F;A	N,(G)(F*1)
r
aq:B	·_consts+400(SB),F;A	D,(G)(F*1);U	a0;ar:
r
as:B	M,F;B	Ty1(SB),G;T	Tsig(SB);at:T	Tbnd(SB);au:Y	D,D;av:A$1245184,P;U	aa;aw:C	16(P),M;C	24(P),R;Q(R)(H*1),R;A(M)(H*1),M;J	R,$8;Z	az;K	M,M;V	ay;C	12(P),M;A(M)(H*1),M;K	M,M;Z	ax;A	M,R;Q(R)(H*1),R;J	R,$1;V	au;X$12,M;A(M)(H*1),M;K	M,M;V	au;ax:X$32,P;A(P)(H*1),P;K	P,P;V	aw;U	au;ay:A	M,D;U	av;az:C	16(M),P;A(P)(H*1),D;U	av

TEXT ·Fn12157(SB),$136-20
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
B	32(F),D;C	8(G),M;C	4(G),R;A(R)(D*1),E;C(E)(N*1),I;C	8(I),I;A	I,I;Q(I)(D*1),I;A(M)(D*1),P;C(E)(N*1),M;J	I,$6;V	a9
A	G,l1+12(FP)
A	P,R;A	M,M;A(D)(M*1),M;C	16(M),E;A(E)(D*1),I;A(R)(D*1),R;K	I,I;V	a2;C	12(G),H;A(H)(D*1),H;C(H)(N*1),P;A	P,P;A	R,(D)(P*1);C	4(R),P;Q(D)(P*1),P;AE$6,P;AH	a0;A$6,P;U	a1;a0:A	R,P;t(D)(P*1);A$262,P;a1:C(H)(N*1),H;C	8(H),H;A	H,H;A	P,(D)(H*1);C	4(M),H;Q(D)(H*1),H;AE$6,H;AF	ad;A	M,H;A(H)(D*1),P;C-1(P),R;A	R,(D)(H*1);J	P,$1;V	ad;A	M,N;B F,(d);A N,8a;T ·gcasmFwdFn11415(SB)
B	m+0(FP),G
J	40(G),$0;V	aa
A	l1+12(FP),G
U	ad;a2:A	R,88a;A	M,92a;A	E,108a;A	I,76a;C	4(M),O;A	O,104a;A(D)(O*1),S;C	4(R),W;A(D)(W*1),W;k	S,W;k$512,W;A	W,68a;AE$6,S;AF	a3;A	M,S;A(D)(S*1),S;J	S,$1;Z	a6;a3:C	16(R),G;A	G,100a;A(D)(G*1),G;A	G,96a;C(I)(G*1),N;C	28(N),N;k$-8,N;B F,(d);A N,8a;T ·gcasmFwdFn11462(SB);L 16a,F;A	96a,G;A	76a,D;X	D,G
B	m+0(FP),D
J	40(D),$0;V	aa;A	F,80a;B	32(D),H;B	H,120a;C	16(F),M;A	G,(H)(M*1);C	8(F),M;B$0,(H)(M*1);A	F,M;A$1,(H)(M*1);A	108a,M;A(H)(M*1),P;K	P,P;Z	a4;A	P,72a;C	20(F),N;A	92a,G;X$20,G;B	D,F;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB);A	80a,F
B	m+0(FP),D
B	120a,H;A	72a,P;a4:A	100a,M;A(H)(M*1),M;J	M,$-1;Z	a5;C	1(M),H;C(P)(F*1),N;C	20(N),N;A	88a,G;X$20,G;B	D,F;A	H,P;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB);A	80a,F
B	m+0(FP),D
B	120a,H;a5:C	4(F),G;A	68a,P;AA$22,P;A	P,(H)(G*1)
A	l1+12(FP),G
C	12(G),P;A(P)(H*1),P
A	l0+8(FP),M
C(P)(M*1),R;A	R,R;A	F,(H)(R*1);C(P)(M*1),P;C	8(P),P;A	P,P;A$262,(H)(P*1);A	104a,P;Q(H)(P*1),P;AE$6,P;AF	ad;A	92a,N;A	N,P;A(P)(H*1),M;C-1(M),R;A	R,(H)(P*1);J	M,$1;V	ad;B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn11415(SB)
B	m+0(FP),G
J	40(G),$0;V	aa
A	l1+12(FP),G
U	ad;a6:C	16(R),E;A(D)(E*1),D;C	25(D),O;As	O;J	I,O;AC	a7;A$1,N;A$8734349,G;Y	P,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn13872(SB)
B	m+0(FP),D
J	40(D),$0;V	aa;T Hp44(SB);U	ae;a7:A	E,108a;C(I)(D*1),P;A	P,64a;A	M,N;A$1,G;A$24,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn11467(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	aa;B	32(D),H;C	16(F),M;A	64a,R;A	R,(H)(M*1);C	4(F),M;A(M)(H*1),R;k$-513,R;A	R,(H)(M*1);C	8(F),E;B$0,(H)(E*1);A	108a,E;A(H)(E*1),P;J	P,$-1;Z	a8;A	F,84a;B	H,120a;A	M,108a;A	R,60a;t	P;A	76a,H;C(F)(H*1),N;C	20(N),N;A	88a,G;X$20,G;B	D,F;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB);A	84a,F;B	120a,H;A	108a,M;A	60a,R;a8:A	68a,D;AA	D,R;A	R,(H)(M*1)
A	l1+12(FP),G
C	12(G),D;A(D)(H*1),D
A	l0+8(FP),N
C(D)(N*1),P;C(D)(N*1),D;C	8(D),D;A	D,D;A$262,(H)(D*1);A	P,D;A	F,(H)(D*1);U	ad;a9:A	R,108a;A	N,H;B	H,112a;A	G,(D)(H*1);C	12(G),H;A(H)(D*1),D;X	D,N;A	M,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn13677(SB);L 24a,F
B	m+0(FP),F
J	40(F),$0;V	aa;B	32(F),G;A	108a,D;A(D)(G*1),D
A	l0+8(FP),H
C(H)(D*1),P;C	9(P),P;A	P,P;Q(P)(G*1),P;X	H,D;K	P,P;Z	ac;A	D,D;A(G)(D*1),H;A(H)(G*1),P;C-1(P),M;A	M,(G)(H*1);J	P,$1;V	ac;A(D)(G*1),N;B F,(d);A N,8a;T ·gcasmFwdFn13802(SB)
B	m+0(FP),G
J	40(G),$0;Z	ab;aa:Y	F,F
A F,r0+16(FP)
r
ab:B	32(G),G;ac:B	112a,D;A(G)(D*1),G;ad:C	28(G),F
A F,r0+16(FP)
r
ae:U	ae

TEXT ·Fn12336(SB),$112-20
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
B	32(F),D;A	80(F),M;A	M,84a;C-16(M),E;A	E,80(F);A	N,E;B	E,96a;A	G,(D)(E*1);C-8(M),I;A	I,92a;A$0,(D)(I*1);C	16(G),O;C	25(G),S;Q(S)(D*1),S;A(O)(D*1),O;J	S,$1;V	a2;C	26(G),S;Q(S)(D*1),S;K	S,S;V	a0;C	8(G),S;A(S)(D*1),S;k$15,S;AD	S;J	S,$1;AK	a2;U	a1;a0:J	S,$1;V	a2;a1:C	40(N),S;A(S)(D*1),S;C(S)(O*1),W;C	4(W),W;A	W,W;A(W)(D*1),W;K	W,W;Z	a2;C(S)(O*1),O;C	8(O),O;U	a3;a2:C-4(M),D;A	D,76a;A$1,P;A	G,H;A	N,M;A	D,N;A	O,G;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn12088(SB);L 32a,F
B	m+0(FP),D
J	40(D),$0;V	ah;B	32(D),E;K	F,F;Z	ag
A	l1+12(FP),G
A	l0+8(FP),N
A	84a,M;A	92a,I;B	E,D;A	76a,O;A	F,W
B	m+0(FP),F
B	96a,E;a3:C	32(G),S;A(D)(S*1),H;A	O,O;A(O)(D*1),O;C	28(O),P;A(P)(D*1),P;C(H)(N*1),R;K$33554431,P;V	a9;C	9(W),O;Q(O)(D*1),O;K	O,O;V	a4;A	W,O;U	a8;a4:C	8(W),O;Q(O)(D*1),O;J	O,$10;V	a6;A	W,O;A(O)(D*1),O;C	24(O),S;A(D)(S*1),S;K	S,S;V	a5;C	17(O),P;Q(P)(D*1),P;X$8,O;K	P,P;Z	a8;U	a7;a5:C	12(N),E;A(D)(E*1),E;X$4,E;A(D)(E*1),H;w$31,H;X$-8,M;A	W,N;A	R,G;A$2,P;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn12092(SB);L 32a,F
B	m+0(FP),D
J	40(D),$0;V	ah;B	32(D),G
A	l0+8(FP),N
A	84a,M;B	96a,E;A	92a,I;B	G,D;A	F,O
B	m+0(FP),F
A	l1+12(FP),G
U	ac;a6:A	W,O;a7:A	O,P;A(P)(D*1),P;A	P,(D)(I*1);a8:A	R,P;B(D)(P*1),P;C(H)(N*1),H;C	8(H),H;A	H,H;A(D)(H*1),H;C	8(O),R;A	H,(D)(R*1);A	O,H;B	P,(D)(H*1);U	ac;a9:A	S,88a;C-8(M),H;A	W,G;A	R,P;A$1,M;A	N,R;A	O,N;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;A R,28a;T ·gcasmFwdFn12308(SB);L 32a,F
B	m+0(FP),D
J	40(D),$0;V	ah;B	32(D),G;A	88a,H;A(H)(G*1),H
A	l0+8(FP),P
C(H)(P*1),M;C	9(M),M;A	M,M;Q(M)(G*1),M;X	P,H;K	M,M;V	aa;A	P,N;A	84a,M;B	96a,E;A	92a,I;B	G,D;A	F,O
B	m+0(FP),F
A	l1+12(FP),G
U	ac;aa:A	H,H;A(H)(G*1),M;A(M)(G*1),R;C-1(R),E;A	E,(G)(M*1);J	R,$1;Z	ab;A	P,N;A	84a,M;B	96a,E;A	92a,I;B	G,D;A	F,O
B	m+0(FP),F
A	l1+12(FP),G
U	ac;ab:A	F,80a;A(H)(G*1),N;B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn13802(SB)
B	m+0(FP),F
J	40(F),$0;V	ah;B	32(F),D
A	l1+12(FP),G
A	l0+8(FP),N
A	84a,M;B	96a,E;A	92a,I;A	80a,O;ac:C	27(G),H;Q(D)(H*1),H;K	H,H;Z	ad;A	O,H;A(D)(H*1),H;C	4(O),P;A(P)(D*1),P;X$12,G;A(D)(G*1),G;C(G)(N*1),R;X$8,O;A(O)(D*1),O;C(G)(N*1),S;C	8(S),S;A	S,S;A	O,(D)(S*1);C(N)(G*1),G;C	4(G),G;A	G,G;A	P,(D)(G*1);A	R,G;A	H,(D)(G*1);K$65280,O;Z	ad;A	H,G;t(D)(G*1);ad:A(D)(I*1),N;K	N,N;Z	af;A	N,G;A(D)(G*1),H;C-1(H),P;A	P,(D)(G*1);J	H,$1;Z	ae;C	4(N),G;A(D)(G*1),G;K$-1008,G;V	af;B F,(d);A N,8a;T ·gcasmFwdFn13207(SB)
B	m+0(FP),G
J	40(G),$0;V	ah;B	32(G),D;B	G,F;A	84a,M;B	96a,E;U	af;ae:B F,(d);A N,8a;T ·gcasmFwdFn13802(SB)
B	m+0(FP),G
J	40(G),$0;V	ah;B	32(G),D;B	G,F;A	84a,M;B	96a,E;af:A(D)(E*1),G;X$56,G;U	al;ag:
A	l1+12(FP),G
C	32(G),H;A(H)(E*1),H
A	l0+8(FP),P
C(H)(P*1),M;C	9(M),M;A	M,M;Q(M)(E*1),M;X	P,H;K	M,M;Z	aj;A	H,H;A(H)(E*1),M;A(M)(E*1),R;C-1(R),I;A	I,(E)(M*1);J	R,$1;V	aj;A(H)(E*1),N;B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn13802(SB)
B	m+0(FP),G
J	40(G),$0;Z	ai;ah:Y	F,F
A F,r0+16(FP)
r
ai:B	32(G),E;B	G,D
A	l0+8(FP),P
A	l1+12(FP),G
aj:C	27(G),N;Q(E)(N*1),N;K$6,N;Z	ak;X$12,G;A(E)(G*1),G;C(G)(P*1),G;C	8(G),G;A	G,G;A$0,(E)(G*1);ak:B	96a,N;A(E)(N*1),G;B	D,F;A	84a,M;al:A	M,80(F);A	G,F
A F,r0+16(FP)
r

TEXT ·Fn12365(SB),$128-20
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
A	80(F),M;A	96(F),R;A	M,E;n	R,M;J	M,$65536;AU	a0;T Hp44(SB);U	aq;a0:
B	F,m+0(FP)
A	N,l0+8(FP)
A	G,l1+12(FP)
B	32(F),M;C-32(E),R;A	R,80(F);A	N,R;B	R,112a;A	G,(M)(R*1);C	4(G),E;A(E)(M*1),E;C	32(G),I;A	I,108a;C	8(G),O;C	53(G),S;A	S,104a;Q(S)(M*1),W;C(E)(N*1),D;A	D,88a;A(I)(M*1),H;A(O)(M*1),O;A	O,76a;K$6,W;Z	a1;X	N,H;U	a4;a1:J	W,$1;Z	a4;J	W,$8;V	a3;C(H)(N*1),W;C	8(W),W;A	W,W;Q(W)(M*1),W;C(H)(N*1),P;K	W,W;Z	a2;A	P,H;U	a4;a2:A	E,100a;A	N,G;A	H,N;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn12090(SB)
B	m+0(FP),F
J	40(F),$0;V	aj;B	32(F),M
A	l1+12(FP),G
A	88a,D
A	l0+8(FP),N
B	112a,R;A	100a,E;A	108a,I;A	76a,O;A	104a,S;A$28089048,H;U	a4;a3:Y	H,H;a4:C(E)(N*1),E;C	8(E),E;A	E,E;Q(M)(E*1),E;J	E,$8;Z	a7;K	E,E;Z	a5;J	E,$10;V	a6;A	D,E;A(E)(M*1),E;C	16(E),W;Q(M)(W*1),W;J	W,$8;V	a6;C	8(E),D;U	a7;a5:B F,(d);A N,8a;T ·gcasmFwdFn12084(SB)
B	m+0(FP),F
J	40(F),$0;V	aj
A	l1+12(FP),G
A	88a,D
A	l0+8(FP),N
A	76a,O;a6:A	G,P;A	N,H;A	D,N;A	O,G;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn12307(SB)
B	m+0(FP),F
J	40(F),$0;V	aj;B	32(F),G
A	l0+8(FP),D
B	F,M;B	G,R;U	ai;a7:A	D,E;A(E)(M*1),E;A	O,O;C	40(N),W;A(W)(M*1),W;C	44(G),D;C	20(E),P;A(P)(M*1),P;X$36,P;f	M,P;L(P),P;B	64(F),R;A(O)(M*1),O;X(M)(D*1),W;j	R,P;AC	ap;B	56(F),M;z$4,P;B(P)(M*1),R;B	8(P)(M*1),D;B	Ty2(SB),M;j	R,M;V	ao;A	E,84a;A	O,72a;A	W,80a;A	H,96a;B(D),M;A	E,N;A	O,G;A$2,P;A	W,H;g$-32;T	M;g$32
B	m+0(FP),M
J	40(M),$0;V	aj;K	F,F;Z	ah;B	32(M),R;C	8(F),E;Q(E)(R*1),E;J	E,$10;V	a8;A	F,E;A(E)(R*1),N;C	24(N),E;A(R)(E*1),E;C	8(N),I;K	E,E;Z	ab;A	I,68a;B	M,F;A	96a,G
A	l1+12(FP),P
A	l0+8(FP),H
B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn12339(SB)
B	m+0(FP),F
J	40(F),$0;V	aj;B	32(F),G;A	68a,D;U	ae;a8:J	E,$15;V	aa
A	l1+12(FP),G
C	27(G),D;Q(D)(R*1),D;K	D,D;V	a9
A	l0+8(FP),D
U	ai;a9:X$12,G;A(G)(R*1),G
A	l0+8(FP),D
C(G)(D*1),G;C	8(G),G;A	G,G;A$1,(R)(G*1);U	ai;aa:A	F,I;ab:A	I,92a;A	80a,E;X$8,E;A(E)(R*1),N;K	N,N;Z	ac;C	28(N),E;A(E)(R*1),E;K$33554431,E;V	ad;ac:
A	l1+12(FP),H
C	16(H),E;A(E)(R*1),E;B	·_consts+472(SB),O;C(O)(E*4),E;A	E,E;f	E,R;L(R),R;B	64(M),E;j	E,R;AC	an;B	56(M),E;z$4,R;B(R)(E*1),F;B	8(R)(E*1),D;B	Ty3(SB),N;j	F,N;V	am;B(D),H;B	M,F;A	I,N;A	N,G;A	96a,P;g$-32;T	H;g$32
B	m+0(FP),F
J	40(F),$0;V	aj;B	32(F),G;A	92a,D;U	ae;ad:B	M,F;A	I,G;A	96a,P
A	l1+12(FP),H
A	l0+8(FP),M
B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn12358(SB)
B	m+0(FP),F
J	40(F),$0;V	aj;B	32(F),G;A	92a,D;ae:
A	l1+12(FP),H
C	27(H),P;Q(G)(P*1),P;K	P,P;V	af
A	l0+8(FP),D
B	F,M;B	G,R;U	ai;af:A	D,P;A(G)(P*1),P;C	4(D),M;A(G)(M*1),M;X$12,H;A(G)(H*1),H
A	l0+8(FP),R
C(H)(R*1),E;X$8,D;A(G)(D*1),D;C(H)(R*1),I;C	8(I),I;A	I,I;A	D,(G)(I*1);C(R)(H*1),H;C	4(H),H;A	H,H;A	M,(G)(H*1);A	E,H;A	P,(G)(H*1);K$65280,D;V	ag;A	R,D;B	F,M;B	G,R;U	ai;ag:A	P,D;t(G)(D*1);A	R,D;B	F,M;B	G,R;U	ai;ah:B	M,F;A	84a,N;A	72a,G;A	80a,P;A	96a,H
A	l1+12(FP),M
A	l0+8(FP),R
B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;A R,28a;T ·gcasmFwdFn12359(SB)
B	m+0(FP),F
J	40(F),$0;V	aj;B	32(F),G
A	l0+8(FP),D
B	F,M;B	G,R;ai:A	104a,G;Q(R)(G*1),G;K$6,G;Z	al;A	108a,G;A(R)(G*1),G;C(D)(G*1),H;C	9(H),H;A	H,H;Q(R)(H*1),H;X	D,G;K	H,H;Z	al;A	G,G;A(R)(G*1),D;A(R)(D*1),H;C-1(H),P;A	P,(R)(D*1);J	H,$1;V	al;A(R)(G*1),N;B	M,F;B F,(d);A N,8a;T ·gcasmFwdFn13802(SB)
B	m+0(FP),G
J	40(G),$0;Z	ak;aj:Y	F,F
A F,r0+16(FP)
r
ak:B	32(G),R;B	G,M;al:B	112a,G;A(R)(G*1),F;X$32,80(M);X$56,F
A F,r0+16(FP)
r
am:B	Ty1(SB),G;T	Tsig(SB);an:T	Tbnd(SB);ao:B	R,F;B	M,N;B	Ty1(SB),G;T	Tsig(SB);ap:T	Tbnd(SB);aq:U	aq

TEXT ·Fn12369(SB),$104-20
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
B	32(F),D;A	80(F),P;C-16(P),M;A	M,80(F);A	N,M;A	G,(D)(M*1);C-4(P),R;A$0,(D)(R*1);C	8(G),E;A(E)(D*1),I;C(I)(N*1),O;C	8(O),O;A	O,O;Q(O)(D*1),O;X	N,I;J	O,$12;V	a0;A	I,O;A(O)(D*1),I;a0:
B	F,m+0(FP)
A	N,l0+8(FP)
A	G,l1+12(FP)
A	P,68a;B	M,88a;A	R,84a;A	E,80a;C	4(G),O;A	O,76a;A(O)(D*1),S;C(S)(N*1),W;C	8(W),W;A	W,W;Q(W)(D*1),W;X	N,S;J	W,$12;V	a6;C	8(I),W;A	W,72a;A	S,S;C	16(G),H;A(D)(H*1),H;Q(W)(D*1),W;A(S)(D*1),S;J	H,$1;V	a1;Q	R15B,W;J	W,$10;Z	a2;X$-4,P;A	I,G;A	N,H;A	S,N;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn12370(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	af;B	32(D),G
A	l0+8(FP),N
A	68a,P;B	88a,M;A	84a,R;A	80a,E;A	76a,O;B	G,D;A	F,S
B	m+0(FP),F
A	l1+12(FP),G
U	a7;a1:Q	R15B,H;J	H,$10;V	a3;a2:J	I,S;Z	a7;A	I,H;A(D)(H*1),H;A	H,I;A(D)(I*1),I;t	I;U	a4;a3:A	S,60a;A	I,64a;B F,(d);T ·gcasmFwdFn11437(SB);L 8a,F
B	m+0(FP),G
J	40(G),$0;V	af;B	32(G),D;A	F,H;B$111669149697,P;B	P,(D)(H*1);A	72a,H;A(H)(D*1),P;C	24(F),M;C	16(F),R;C	8(F),E;A	64a,O;A	O,O;B(D)(O*1),S;A$0,(D)(M*1);A	P,(D)(R*1);B	S,(D)(E*1);A$778,(D)(H*1);A	F,(D)(O*1)
A	l1+12(FP),G
A	l0+8(FP),N
A	68a,P;B	88a,M;A	84a,R;A	80a,E;A	76a,O;A	60a,S;A	F,H;A$2,I
B	m+0(FP),F
a4:A	H,W;A	I,(D)(W*1);C	9(S),I;Q(I)(D*1),I;K	I,I;Z	a5;A	S,I;A(D)(I*1),I;A	I,(D)(R*1);a5:C	8(S),I;A$778,(D)(I*1);A	S,I;A	H,(D)(I*1);U	a7;a6:Y	N,N;A$8521714,G;A	N,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn13876(SB)
B	m+0(FP),F
J	40(F),$0;V	af;B	32(F),D
A	l1+12(FP),G
A	l0+8(FP),N
A	68a,P;B	88a,M;A	84a,R;A	80a,E;A	76a,O;A$28089048,S;a7:C	27(G),H;Q(H)(D*1),H;K	H,H;Z	a9;A	S,H;A(D)(H*1),H;C	4(S),I;A(I)(D*1),I;X$12,G;A(G)(D*1),G;C(G)(N*1),W;X$8,S;A(S)(D*1),S;C(G)(N*1),F;C	8(F),F;A	F,F;A	S,(D)(F*1);C(N)(G*1),G;C	4(G),G;A	G,G;A	I,(D)(G*1);A	W,G;A	H,(D)(G*1);K$65280,S;V	a8
B	m+0(FP),F
U	a9;a8:A	H,G;t(D)(G*1)
B	m+0(FP),F
a9:A(D)(R*1),G;K	G,G;Z	ac;A	G,H;A(D)(H*1),R;C-1(R),I;A	I,(D)(H*1);J	R,$1;Z	ab;C	4(G),H;A(H)(D*1),H;J	H,$26;V	aa;C	17(G),H;Q(H)(D*1),H;AE$1,H;AH	ac;C	8(G),R;A(D)(R*1),G;C	4(G),R;A(R)(D*1),H;aa:K$-1008,H;V	ac;A	G,N;B F,(d);A N,8a;T ·gcasmFwdFn13207(SB)
B	m+0(FP),F
J	40(F),$0;V	af;B	32(F),D
A	l0+8(FP),N
A	68a,P;B	88a,M;A	80a,E;A	76a,O;U	ac;ab:A	G,N;B F,(d);A N,8a;T ·gcasmFwdFn13802(SB)
B	m+0(FP),F
J	40(F),$0;V	af;B	32(F),D
A	l0+8(FP),N
A	68a,P;B	88a,M;A	80a,E;A	76a,O;ac:A(D)(E*1),G;C(G)(N*1),H;C	9(H),H;A	H,H;Q(D)(H*1),H;X	N,G;K	H,H;Z	ad;A	G,G;A(D)(G*1),H;A(H)(D*1),R;C-1(R),E;A	E,(D)(H*1);J	R,$1;V	ad;A(D)(G*1),N;B F,(d);A N,8a;T ·gcasmFwdFn13802(SB)
B	m+0(FP),F
J	40(F),$0;V	af;B	32(F),D
A	l0+8(FP),N
A	68a,P;B	88a,M;A	76a,O;ad:A(D)(O*1),G;C(G)(N*1),H;C	9(H),H;A	H,H;Q(D)(H*1),H;X	N,G;K	H,H;Z	ae;A	G,G;A(D)(G*1),H;A(D)(H*1),R;C-1(R),E;A	E,(D)(H*1);J	R,$1;V	ae;A(D)(G*1),N;B F,(d);A N,8a;T ·gcasmFwdFn13802(SB)
B	m+0(FP),G
J	40(G),$0;V	af;B	32(G),D;B	G,F;A	68a,P;B	88a,M;ae:A(D)(M*1),G;A	P,80(F);C	28(G),F
A F,r0+16(FP)
r
af:Y	F,F
A F,r0+16(FP)
r

TEXT ·Fn12437(SB),$80-20
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
B	32(F),D;C	8(G),M;A(M)(D*1),R;C	4(G),E;A(E)(D*1),E;C(E)(N*1),I;C	8(I),I;A	I,I;Q(I)(D*1),I;C(R)(N*1),H;C(E)(N*1),P;J	I,$4;Z	a6;J	I,$5;Z	a4;J	I,$6;V	a7;C(R)(N*1),E;C	8(E),E;A	E,E;Q(D)(E*1),E;J	E,$6;V	a7
A	G,l1+12(FP)
A	P,P;A(D)(P*1),P;A	H,H;A(D)(H*1),H;J	H,P;Z	a3;C	20(P),E;f	D,E;s(E),E;J	E,$57;AJ	a0;C	20(H),E;f	D,E;s(E),E;J	E,$58;AU	a0;A	M,68a;A	P,N;A	H,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn13716(SB);L 16a,F
B	m+0(FP),N
J	40(N),$0;V	ag;B	32(N),D;A	68a,H;A(H)(D*1),R
A	l1+12(FP),G
A	l0+8(FP),N
A	F,H
B	m+0(FP),F
U	an;a0:C	16(P),M;A(M)(D*1),M;C	16(H),E;A(D)(E*1),E;J	E,M;V	a2;K	M,M;Z	a1;X$20,P;X$20,H;U	ar;a1:Y	H,H;U	ap;a2:Y	H,H;U	an;a3:A$1,H;U	an;a4:C(R)(N*1),M;C	8(M),M;A	M,M;Q(D)(M*1),M;J	M,$5;Z	a5;J	M,$4;V	a7;A	P,P;A	H,H;B(D)(H*1),H;AM(D)(P*1),X0;AY	X1,X1;Ag	H,X1;U	a9;a5:A	P,P;A	H,H;AM(D)(P*1),X0;AM(D)(H*1),X1;U	a9;a6:C(R)(N*1),M;C	8(M),M;A	M,M;Q(D)(M*1),M;J	M,$4;Z	aa;J	M,$5;Z	a8;a7:B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn12436(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	ag;U	ah;a8:A	P,P;B(D)(P*1),P;A	H,H;AM(D)(H*1),X1;AY	X0,X0;Ag	P,X0;a9:An	X0,X1;V	ai;JPC	ab;U	ai;aa:A	P,P;B(D)(P*1),P;A	H,H;B(D)(H*1),H;j	H,P;V	ai;ab:C	27(G),H;Q(D)(H*1),H;J	H,$34;Z	ad;J	H,$18;Z	ac;C	12(G),H;A(D)(H*1),H;C(H)(N*1),N;C	8(N),N;A	N,N;A$3,(D)(N*1);C	28(G),F
A F,r0+16(FP)
r
ac:C	56(G),F
A F,r0+16(FP)
r
ad:B	·_consts+480(SB),H;A(D)(H*1),P;C-1(P),M;A	M,(D)(H*1);C	36(G),H;A(D)(H*1),G;J	P,$1;V	ae;A	G,60a;B	·_consts+480(SB),G;A$65536,(D)(G*1);B	120(F),G;B	128(F),D;B	712(G),G;B	F,N;B	D,F;g$-32;T	G;g$32
B	m+0(FP),F
B	32(F),D;A	60a,G
A	l0+8(FP),N
ae:f	·_consts+488(SB),D;Q(D),D;J	D,$1;Z	af;A	G,F;U	ah;af:B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn12112(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	ag
A F,r0+16(FP)
r
ag:Y	F,F
A F,r0+16(FP)
r
ah:
A F,r0+16(FP)
r
ai:C	27(G),H;Q(D)(H*1),H;J	H,$34;Z	am;J	H,$18;V	al;B	·_consts+480(SB),H;A(D)(H*1),P;C-1(P),M;A	M,(D)(H*1);C	36(G),H;A(D)(H*1),G;J	P,$1;V	aj;A	G,64a;B	·_consts+480(SB),G;A$65536,(D)(G*1);B	120(F),G;B	128(F),D;B	712(G),G;B	F,N;B	D,F;g$-32;T	G;g$32
B	m+0(FP),F
B	32(F),D;A	64a,G
A	l0+8(FP),N
aj:f	·_consts+488(SB),D;Q(D),D;J	D,$1;Z	ak;A	G,F;U	ah;ak:B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn12112(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	ag
A F,r0+16(FP)
r
al:C	12(G),H;A(D)(H*1),H;C(H)(N*1),N;C	8(N),N;A	N,N;A$2,(D)(N*1);C	28(G),F
A F,r0+16(FP)
r
am:C	56(G),F
A F,r0+16(FP)
r
an:C(N)(R*1),P;C	9(P),P;A	P,P;Q(D)(P*1),P;C(N)(R*1),M;K	P,P;Z	ao;A	M,P;A(D)(P*1),M;A(M)(D*1),R;C-1(R),E;A	E,(D)(M*1);J	R,$1;V	ao;A	H,56a;A(D)(P*1),N;B F,(d);A N,8a;T ·gcasmFwdFn13802(SB)
B	m+0(FP),F
J	40(F),$0;V	ag;B	32(F),D
A	l1+12(FP),G
A	l0+8(FP),N
A	56a,H;ao:K	H,H;V	ab;U	ai;ap:K	H,H;Aa	DIB;Q	DIB,H;U	an;aq:AD	M;t	P;t	H;ar:A	P,E;Q(E)(D*1),E;A	H,I;Q(I)(D*1),I;J	I,E;V	as;J	M,$1;V	aq;Y	H,H;U	ap;as:n	I,E;A	E,H;U	ap

TEXT ·Fn12499(SB),$96-20
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
A	80(F),D;A	96(F),H;A	D,P;n	H,D;J	D,$65536;AU	a0;T Hp44(SB);U	al;a0:
B	F,m+0(FP)
A	N,l0+8(FP)
A	G,l1+12(FP)
B	32(F),D;C-32(P),H;A	H,80(F);A	N,H;B	H,80a;A	G,(D)(H*1);C	4(G),H;A(H)(D*1),G;Y	N,N;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn12035(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	ae;B	32(D),H
A	l1+12(FP),P
C	12(P),M;A(M)(H*1),M
A	l0+8(FP),R
C(R)(M*1),N;K	F,F;V	a1;C(M)(R*1),G;C	8(G),G;A	G,G;A$0,(H)(G*1);B	80a,G;A(G)(H*1),G;U	ai;a1:A	M,60a;A	N,52a;A	F,G;B	D,F;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn11547(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	ae;B	32(D),H;K	F,F;Z	a2
A	l0+8(FP),N
A	60a,P;C(P)(N*1),N;C	8(N),N;A	N,N;A$0,(H)(N*1);B	80a,N;A(N)(H*1),G;U	ai;a2:A	52a,P;A	P,P;A(P)(H*1),N;C	20(N),M;A(M)(H*1),M;X$64,M;f	M,H;L(H),H;B	64(D),M;j	M,H;AC	ak;B	56(D),M;z$4,H;B(M)(H*1),F;B	8(M)(H*1),H;B	Ty4(SB),M;j	F,M;V	aj;B	P,72a;B(H),G;B	D,F;B	H,D;g$-24;T	G;g$24
B	m+0(FP),G
J	40(G),$0;V	ae;B	32(G),D;K	F,F;V	a6
A	l1+12(FP),H
C	16(H),P;A(D)(P*1),N;K	N,N;V	a3;C	52(H),P;Q(P)(D*1),P;J	P,$60;V	a3;B	80a,N;A(D)(N*1),D;X$56,D;A	D,F;B	G,D;A	F,G;U	ai;a3:B	·_consts+32(SB),P;A(D)(P*1),P;K	P,P;Z	a4;B	80a,N;A(D)(N*1),D;A	D,F;B	G,D;A	F,G;U	ai;a4:A	N,P;q$4,P;C	48(P),M;B	·_consts+392(SB),R;A(D)(R*1),R;B	·_consts+400(SB),E;A(D)(E*1),I;n	I,R;J	R,M;AF	a5;C(P)(I*1),P;C	48(P),P;A	P,(D)(E*1);C	12(I),P;A$23690928,(D)(P*1);C	28(I),P;A	N,(D)(P*1);C	24(I),N;A$0,(D)(N*1);C	16(I),N;A$0,(D)(N*1);U	ah;a5:A	N,48a;B	G,F;A	M,N;B F,(d);A N,8a;T ·gcasmFwdFn12045(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	ae;B	32(G),D;C	28(F),N;A	48a,H;A	H,(D)(N*1);C	24(F),N;A$262144,(D)(N*1);C	16(F),N;A$0,(D)(N*1);C	12(F),N;A$23690928,(D)(N*1)
A	l1+12(FP),H
A	F,I;U	ah;a6:A	F,56a;A	F,H;Q(H)(D*1),P;J	P,$2;V	a9;C	36(F),P;A(P)(D*1),P;AE$0,P;AH	a7;B	·_consts+376(SB),M;A(M)(D*1),M;X	P,M;A	M,M;A(M)(D*1),P;a7:K	P,P;Z	a8
A	l1+12(FP),H
C	16(H),P;A(D)(P*1),P;C	44(F),M;A(M)(D*1),M;B	72a,R;A(D)(R*1),E;C(M)(P*1),M;C	3(M),M;U	ab;a8:B	H,80a;A	F,N;B	G,F;B F,(d);A N,8a;T ·gcasmFwdFn12102(SB)
B	m+0(FP),F
J	40(F),$0;V	ae;B	32(F),D;B	80a,G;Q(G)(D*1),P;A	56a,F
B	m+0(FP),G
a9:
A	l1+12(FP),H
C	16(H),M;A(D)(M*1),M;C	44(F),R;A(D)(R*1),R;Q	DIB,P;B	72a,E;A(D)(E*1),I;C(R)(M*1),R;C	3(R),R;J	P,$1;V	aa;A	I,E;A	M,O;A	R,M;B	72a,R;U	ac;aa:A	M,P;A	I,E;A	R,M;B	72a,R;ab:C	60(F),O;C	20(F),S;A(D)(S*1),S;X(D)(O*1),M;J	P,S;A	P,O;Am	S,P;n	P,M;ac:q$4,M;B	·_consts+392(SB),P;A(D)(P*1),P;B	·_consts+400(SB),I;A(D)(I*1),S;n	S,P;J	M,P;AK	ad;C(M)(S*1),N;A	N,(D)(I*1);A$2097928,N;U	ag;ad:A	E,64a;A	O,68a;B	G,F;A	M,N;B F,(d);A N,8a;T ·gcasmFwdFn12045(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;Z	af;ae:Y	F,F
A F,r0+16(FP)
r
af:B	32(G),D
A	l1+12(FP),H
B	72a,R;A	64a,E;A	68a,O;A	F,S;A$2360072,N;A	56a,F;ag:C	28(S),P;A	O,(D)(P*1);C	24(S),P;A	N,(D)(P*1);C	16(S),N;A	E,(D)(N*1);C	12(S),N;A	F,(D)(N*1);A(D)(R*1),N;t(D)(N*1);A	S,I;ah:C	32(I),N
A	l0+8(FP),P
X$4,P;A(P)(D*1),M;A	M,(D)(N*1);A	I,(D)(P*1);C	28(H),D;A	D,F;B	G,D;A	F,G;ai:X$32,80(D);A	G,F
A F,r0+16(FP)
r
aj:B	M,N;B	Ty1(SB),G;T	Tsig(SB);ak:T	Tbnd(SB);al:U	al

TEXT ·Fn12577(SB),$120-20
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
B	32(F),D;A	80(F),P;A	P,80a;C-16(P),M;A	M,80(F);A	N,R;B	R,104a;A	G,(D)(R*1);C	8(G),E;A	E,92a;A(E)(D*1),I;C	4(G),O;A	O,88a;A(O)(D*1),S;C(S)(N*1),W;C	8(W),W;A	W,W;Q(W)(D*1),W;X	N,I;X	N,S;J	W,$7;V	a0
A	G,l1+12(FP)
A	S,S;A(S)(D*1),S;A	S,68a;U	a6;a0:A	G,P;A	N,H;A	S,N;A	I,G;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn12576(SB)
B	m+0(FP),F
J	40(F),$0;V	a4;B	32(F),G;a1:A	92a,D;A(G)(D*1),D
A	l0+8(FP),H
C(D)(H*1),P;C	9(P),P;A	P,P;Q(G)(P*1),P;X	H,D;K	P,P;Z	a2;A	D,D;A(G)(D*1),P;A(P)(G*1),M;C-1(M),R;A	R,(G)(P*1);J	M,$1;V	a2;A(G)(D*1),N;B F,(d);A N,8a;T ·gcasmFwdFn13802(SB)
B	m+0(FP),F
J	40(F),$0;V	a4;B	32(F),G
A	l0+8(FP),H
a2:A	88a,D;A(G)(D*1),D;C(D)(H*1),P;C	9(P),P;A	P,P;Q(G)(P*1),P;X	H,D;K	P,P;Z	a3;A	D,D;A(G)(D*1),H;A(G)(H*1),P;C-1(P),M;A	M,(G)(H*1);J	P,$1;V	a3;A(G)(D*1),N;B F,(d);A N,8a;T ·gcasmFwdFn13802(SB)
B	m+0(FP),G
J	40(G),$0;V	a4;B	32(G),D;B	G,F;B	D,G;a3:B	104a,D;A(G)(D*1),G;A	80a,D;A	D,80(F);C	28(G),F
A F,r0+16(FP)
r
a4:Y	F,F
A F,r0+16(FP)
r
a5:A	I,W;A(D)(W*1),I;X$8,I;a6:C	8(I),W;Q(W)(D*1),W;J	W,$4;Z	ac;J	W,$6;Z	a8;J	W,$10;Z	a5;A	M,72a;A	I,G;A	M,P;A	N,H;A	S,N;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn12082(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a4;B	32(D),H;J	F,$4;V	a7;A	72a,G;A	G,G;B(G)(H*1),G;A	80a,P;C-8(P),M;B	G,(H)(M*1);B	D,F
A	l1+12(FP),G
A	l0+8(FP),N
B	104a,R;A	92a,E;A	88a,O;A	68a,S;B	H,D;U	ad;a7:J	F,$6;V	az;A	72a,M;A	M,M;A(M)(H*1),M;B	D,F
A	l1+12(FP),G
A	l0+8(FP),N
A	80a,P;B	104a,R;A	92a,E;A	88a,O;A	68a,S;B	H,D;A	M,H;U	au;a8:A	I,H;A(D)(H*1),H;C	20(H),M;f	D,M;s(M),M;J	M,$57;AJ	au;C	16(H),I;A(I)(D*1),I;J	M,$47;AJ	a9;J	M,$45;V	au;C	21(H),M;Q(M)(D*1),M;X$-58,M;Q	R8B,M;J	M,$246;AF	au;a9:C	20(H),M;A	M,M;Q(M)(D*1),W;J	W,$45;Aa	R9B;Q	R9B,R;C(R)(H*1),O;C	20(O),O;A	O,O;f	D,O;s(O),O;J	I,$1;BF	R10B;Q	R10B,E;j	O,$48;Aa	BL;Q	BL,N;K	E,N;Z	aa;Y	N,N;U	as;aa:A	I,E;n	R,I;J	I,$19;AW	ab;Y	N,N;U	as;ab:J	W,$45;A$1,I;A$2,W;Ac	W,I;C-8(P),W;f$-48,O;A	W,W;B	O,(D)(W*1);J	E,I;Z	ao;A	R,I;BE	R;X	E,R;C(I)(H*1),E;C	21(E),E;U	b8;ac:A	I,H;B(H)(D*1),H;C-8(P),M;B	H,(D)(M*1);ad:C-8(P),H;C	8(S),M;Q(M)(D*1),M;B(D)(H*1),H;AE$2,M;AF	ae;C	16(S),M;A(D)(M*1),M;C	12(S),I;A(D)(I*1),I;AA	H,I;C(M)(I*4),I;A	I,I;A(I)(D*1),I;J	I,$-1;V	al;U	aj;ae:C	20(S),M;A(D)(M*1),M;j	H,M;AH	ai;C	16(S),M;B	H,I;q$4,H;X(D)(M*1),H;C	8(H),M;Q(M)(D*1),M;K	M,M;V	af;B	I,H;U	ai;af:C	8(H),M;A(D)(M*1),M;K$65280,M;Z	ah;Q	R8B,M;J	M,$10;V	ag;A	H,H;A(D)(H*1),H;C	17(H),M;Q(M)(D*1),M;X$8,H;K	M,M;Z	ah;ag:A	H,M;A(D)(M*1),M;t(D)(M*1);ah:A	H,M;B(D)(M*1),M;C	12(G),I;A(D)(I*1),I;C(I)(N*1),S;X$8,H;A(D)(H*1),H;C(I)(N*1),I;C	8(I),I;A	I,I;A	H,(D)(I*1);A	S,H;B	M,(D)(H*1);B	D,G;U	a1;ai:B	H,N;B F,(d);B N,8a;T ·gcasmFwdFn12073(SB)
B	m+0(FP),F
J	40(F),$0;V	a4;B	32(F),D
A	l1+12(FP),G
A	l0+8(FP),N
A	80a,P;B	104a,R;A	92a,E;A	88a,O;A$28089048,H;U	af;aj:Y	M,M;ak:K	M,M;Z	ai;A	M,H;U	af;al:C(I)(M*1),S;C	16(S),S;A	S,S;B(D)(S*1),S;C(I)(M*1),W;j	S,H;V	am;C(I)(M*1),S;C	24(S),S;A	S,S;A(D)(S*1),S;K	S,S;Z	an;am:C(I)(M*1),I;C	12(I),I;A	I,I;A(I)(D*1),I;J	I,$-1;V	al;U	aj;an:A	W,M;U	ak;ao:Q(M)(D*1),M;J	M,$45;V	aq;Ah-1(O),M;AN	M,M;AU	ap;Y	N,N;U	as;ap:BD	O;B	O,(D)(W*1);U	ar;aq:AN	O,O;AU	ar;Y	N,N;U	as;ar:A$1,N;as:K	N,N;Z	at
A	l0+8(FP),N
B	104a,R;A	92a,E;A	88a,O;U	ad;at:
A	l0+8(FP),N
B	104a,R;A	92a,E;A	88a,O;au:A	H,76a;C	8(H),M;B(D)(M*1),I;AN	I,I;V	av;A	M,84a;A	H,N;B F,(d);A N,8a;T ·gcasmFwdFn13772(SB);B 16a,F
B	m+0(FP),F
B	32(F),D;A	84a,G;B(G)(D*1),I
A	l1+12(FP),G
A	l0+8(FP),N
A	76a,H;A	80a,P;B	104a,R;A	92a,E;A	88a,O;A	68a,S;av:C	16(S),M;A(D)(M*1),M;X$12,S;A(D)(S*1),S;AA	I,S;C(M)(S*4),S;A	S,S;A(S)(D*1),S;J	S,$-1;Z	aw;C(M)(S*1),W;C	24(W),W;A	W,W;A(W)(D*1),W;X	M,S;J	H,W;Z	b0;A	M,60a;B	I,96a;U	b2;aw:Y	M,M;ax:K	M,M;Z	ay;A	M,H;U	af;ay:A	H,N;B F,(d);A N,8a;T ·gcasmFwdFn12075(SB)
B	m+0(FP),F
J	40(F),$0;V	a4;B	32(F),H;B	F,D;az:B	D,F
A	l1+12(FP),G
A	l0+8(FP),N
A	80a,P;B	104a,R;A	92a,E;A	88a,O;B	H,D;A$28089048,H;U	af;b0:A	S,M;U	ax;b1:A	80a,P;b2:C	16(S),P;B(D)(P*1),P;j	P,I;V	b4;K	W,W;Z	b4;C	16(W),P;A(D)(P*1),P;C	16(H),R;A(D)(R*1),R;J	R,P;Z	b3;B	104a,R;U	b4;b3:A	S,64a;C	20(W),N;C	20(H),G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn37983(SB);L 24a,F
B	m+0(FP),D
B	32(D),H;K	F,F;Z	b6;B	D,F
A	l1+12(FP),G
A	l0+8(FP),N
A	60a,M;B	104a,R;A	92a,E;B	96a,I;A	88a,O;A	64a,S;B	H,D;A	76a,H;b4:X$12,S;A(D)(S*1),S;J	S,$-1;Z	b5;C(S)(M*1),W;C	24(W),W;A	W,W;A(D)(W*1),W;X	M,S;J	H,W;V	b1;A	80a,P;U	b0;b5:A	80a,P;Y	M,M;U	ax;b6:B	D,F
A	l1+12(FP),G
A	l0+8(FP),N
A	80a,P;B	104a,R;A	92a,E;A	88a,O;B	H,D;A	64a,S;A	76a,H;U	b0;b7:AD	R;t	E;B	I,O;b8:A	E,I;Q(I)(D*1),I;X$-48,I;Q	R11B,N;J	N,$9;AK	b9;f	O,O;Ah(O)(O*4),O;A	I,I;Q	R11B,I;f	O,I;B	I,(D)(W*1);J	R,$1;V	b7;B	I,O;U	ao;b9:Y	N,N;U	as

TEXT ·Fn12586(SB),$96-20
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
A	80(F),R;A	96(F),E;A	R,I;n	E,R;J	R,$65536;AU	a0;T Hp44(SB);U	ak;a0:
B	F,m+0(FP)
A	N,l0+8(FP)
A	G,l1+12(FP)
B	32(F),R;C-32(I),E;A	E,80(F);A	N,E;B	E,80a;A	G,(R)(E*1);C	4(G),I;A	I,76a;A(I)(R*1),O;C(O)(N*1),S;C	8(S),S;A	S,S;Q(S)(R*1),S;X	N,O;J	S,$8;V	ad;A	O,O;C	8(G),S;A(R)(S*1),S;C(N)(S*1),W;C	8(W),W;A	W,W;Q(W)(R*1),W;A(O)(R*1),O;X	N,S;J	W,$6;V	a1;A	S,S;A(S)(R*1),S;Y	D,D;U	a2;a1:A	O,60a;A	S,N;B F,(d);A N,8a;T ·gcasmFwdFn13649(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	ah;B	32(G),R;K	F,F;Z	ac
A	l1+12(FP),G
A	l0+8(FP),N
B	80a,E;A	76a,I;A	60a,O;A	F,S;A	S,D
B	m+0(FP),F
a2:C	12(G),W;C	20(O),H;A(R)(H*1),H;X$20,H;f	R,H;L(H),H;B	64(F),P;A(R)(W*1),R;j	P,H;AC	aj;B	56(F),P;z$4,H;B(P)(H*1),M;B	8(P)(H*1),H;B	Ty5(SB),E;j	M,E;V	ai;A	W,72a;A	D,64a;B(H),E;C(R)(N*1),M;A	O,N;A	S,G;Y	P,P;B	H,D;A	P,H;g$-24;T	E;g$24
B	m+0(FP),R
J	40(R),$0;V	ah;B	32(R),G;A	64a,N;K	N,N;Z	a3;C	4(N),D;Q(D)(G*1),D;AE$6,D;AF	a3;A	N,D;A(D)(G*1),H;C-1(H),P;A	P,(G)(D*1);J	H,$1;V	a3;A	F,68a;B	R,F;B F,(d);A N,8a;T ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;V	ah;B	32(F),G;A	68a,F
B	m+0(FP),R
a3:A	72a,D;A(G)(D*1),H
A	l0+8(FP),P
X	P,H;J	F,H;Z	a8;C	8(F),H;A(G)(H*1),H;K$65280,H;V	a4;A	F,H;U	a7;a4:Q	SIB,H;J	H,$10;V	a5;A	F,H;A(G)(H*1),H;C	17(H),M;Q(M)(G*1),M;X$8,H;K	M,M;Z	a7;U	a6;a5:A	F,H;a6:A	H,M;A(G)(M*1),M;t(G)(M*1);a7:A	H,M;B(G)(M*1),M;A(G)(D*1),D;C(D)(P*1),E;X$8,H;A(G)(H*1),H;C(D)(P*1),D;C	8(D),D;A	D,D;A	H,(G)(D*1);A	E,D;B	M,(G)(D*1)
A	l1+12(FP),D
B	G,R
B	m+0(FP),G
U	ae;a8:C	8(F),D;Q(G)(D*1),H;J	H,$10;Z	a9
A	l1+12(FP),D
B	G,R
B	m+0(FP),G
U	ae;a9:A	F,H;A(G)(H*1),N;A	N,M;A(M)(G*1),E;J	E,$1;Z	ab;AD	E;A	E,(G)(M*1);A(G)(H*1),M;C	8(M),E;A(G)(E*1),E;C	12(M),I;A(G)(I*1),I;X$16,M;A(G)(M*1),M;A	M,(G)(D*1);C	4(F),D;A	I,(G)(D*1);A	E,(G)(H*1);K$65280,M;V	aa
A	l1+12(FP),D
B	G,R
B	m+0(FP),G
U	ae;aa:A	E,D;t(G)(D*1)
A	l1+12(FP),D
B	G,R
B	m+0(FP),G
U	ae;ab:C	8(N),P;B(G)(P*1),P;C	16(N),M;A(G)(M*1),M;A	M,(G)(D*1);B	P,(G)(H*1);B	R,F;B F,(d);A N,8a;T ·gcasmFwdFn11458(SB)
B	m+0(FP),F
J	40(F),$0;V	ah;B	32(F),R;B	F,G
A	l1+12(FP),D
A	l0+8(FP),P
U	ae;ac:
A	l1+12(FP),D
C	12(D),H;A(H)(R*1),H
A	l0+8(FP),P
C(H)(P*1),H;C	8(H),H;A	H,H;A$0,(R)(H*1);U	ae;ad:C	8(G),D;A(R)(D*1),D;C(N)(D*1),G;A	O,N;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn11496(SB)
B	m+0(FP),F
J	40(F),$0;V	ah;B	32(F),R
A	l1+12(FP),G
C	12(G),D;A(D)(R*1),D
A	l0+8(FP),H
C(D)(H*1),D;C	8(D),D;A	D,D;A$1,(R)(D*1);A	G,D;A	H,P;B	F,G;ae:X$8,D;A(R)(D*1),D;C(D)(P*1),H;C	9(H),H;A	H,H;Q(R)(H*1),H;X	P,D;K	H,H;Z	af;A	D,D;A(R)(D*1),H;A(H)(R*1),M;C-1(M),E;A	E,(R)(H*1);J	M,$1;V	af;A(R)(D*1),N;B	G,F;B F,(d);A N,8a;T ·gcasmFwdFn13802(SB)
B	m+0(FP),F
J	40(F),$0;V	ah;B	32(F),R;B	F,G
A	l0+8(FP),P
af:A	76a,D;A(R)(D*1),D;C(D)(P*1),H;C	9(H),H;A	H,H;Q(R)(H*1),H;X	P,D;K	H,H;Z	ag;A	D,D;A(R)(D*1),H;A(H)(R*1),P;C-1(P),M;A	M,(R)(H*1);J	P,$1;V	ag;A(R)(D*1),N;B	G,F;B F,(d);A N,8a;T ·gcasmFwdFn13802(SB)
B	m+0(FP),G
J	40(G),$0;V	ah;B	32(G),R;ag:B	80a,D;A(R)(D*1),F;X$32,80(G);X$28,F
A F,r0+16(FP)
r
ah:Y	F,F
A F,r0+16(FP)
r
ai:B	M,F;B	E,N;B	Ty1(SB),G;T	Tsig(SB);aj:T	Tbnd(SB);ak:U	ak

TEXT ·Fn12592(SB),$96-20
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
A	80(F),R;A	96(F),E;A	R,I;n	E,R;J	R,$65536;AU	a0;T Hp44(SB);U	al;a0:
B	F,m+0(FP)
A	N,l0+8(FP)
A	G,l1+12(FP)
B	32(F),R;C-32(I),E;A	E,80(F);A	N,E;B	E,80a;A	G,(R)(E*1);C	4(G),I;A(I)(R*1),I;C(I)(N*1),O;C	8(O),O;A	O,O;Q(O)(R*1),O;X	N,I;J	O,$8;Z	a1;J	O,$10;V	ae;A	I,I;A(I)(R*1),I;C	16(I),O;Q(O)(R*1),O;X$8,I;J	O,$8;V	ae;a1:A	I,I;C	8(G),O;A(O)(R*1),O;C(O)(N*1),S;C	8(S),S;A	S,S;Q(S)(R*1),S;A(I)(R*1),I;X	N,O;J	S,$6;V	a2;A	O,O;A(O)(R*1),O;Y	D,D;U	a3;a2:A	I,60a;A	O,N;B F,(d);A N,8a;T ·gcasmFwdFn13649(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	ai;B	32(G),R;K	F,F;Z	ad
A	l1+12(FP),G
A	l0+8(FP),N
B	80a,E;A	60a,I;A	F,O;A	O,D
B	m+0(FP),F
a3:C	12(G),S;C	20(I),W;A(R)(W*1),W;X$20,W;f	R,W;L(W),W;B	64(F),H;A(R)(S*1),R;j	H,W;AC	ak;B	56(F),H;z$4,W;B(H)(W*1),P;B	8(H)(W*1),W;B	Ty5(SB),E;j	P,E;V	aj;A	S,76a;A	D,68a;B(W),E;C(R)(N*1),M;A	I,N;A	O,G;Y	P,P;A	P,H;B	W,D;g$-24;T	E;g$24
B	m+0(FP),R
J	40(R),$0;V	ai;B	32(R),G;A	68a,N;K	N,N;Z	a4;C	4(N),D;Q(D)(G*1),D;AE$6,D;AF	a4;A	N,D;A(D)(G*1),H;C-1(H),P;A	P,(G)(D*1);J	H,$1;V	a4;A	F,72a;B	R,F;B F,(d);A N,8a;T ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;V	ai;B	32(F),G;A	72a,F
B	m+0(FP),R
a4:A	76a,D;A(G)(D*1),H
A	l0+8(FP),P
X	P,H;J	F,H;Z	a9;C	8(F),H;A(G)(H*1),H;K$65280,H;V	a5;A	F,H;U	a8;a5:Q	SIB,H;J	H,$10;V	a6;A	F,H;A(G)(H*1),H;C	17(H),M;Q(M)(G*1),M;X$8,H;K	M,M;Z	a8;U	a7;a6:A	F,H;a7:A	H,M;A(G)(M*1),M;t(G)(M*1);a8:A	H,M;B(G)(M*1),M;A(G)(D*1),D;C(D)(P*1),E;X$8,H;A(G)(H*1),H;C(D)(P*1),D;C	8(D),D;A	D,D;A	H,(G)(D*1);A	E,D;B	M,(G)(D*1)
A	l1+12(FP),D
B	G,R
B	m+0(FP),G
U	ag;a9:C	8(F),D;Q(G)(D*1),H;J	H,$10;Z	aa
A	l1+12(FP),D
B	G,R
B	m+0(FP),G
U	ag;aa:A	F,H;A(G)(H*1),N;A	N,M;A(M)(G*1),E;J	E,$1;Z	ac;AD	E;A	E,(G)(M*1);A(G)(H*1),M;C	8(M),E;A(G)(E*1),E;C	12(M),I;A(G)(I*1),I;X$16,M;A(G)(M*1),M;A	M,(G)(D*1);C	4(F),D;A	I,(G)(D*1);A	E,(G)(H*1);K$65280,M;V	ab
A	l1+12(FP),D
B	G,R
B	m+0(FP),G
U	ag;ab:A	E,D;t(G)(D*1)
A	l1+12(FP),D
B	G,R
B	m+0(FP),G
U	ag;ac:C	8(N),P;B(G)(P*1),P;C	16(N),M;A(G)(M*1),M;A	M,(G)(D*1);B	P,(G)(H*1);B	R,F;B F,(d);A N,8a;T ·gcasmFwdFn11458(SB)
B	m+0(FP),F
J	40(F),$0;V	ai;B	32(F),R;B	F,G
A	l1+12(FP),D
A	l0+8(FP),P
U	ag;ad:
A	l1+12(FP),D
C	12(D),H;A(H)(R*1),H
A	l0+8(FP),P
C(H)(P*1),H;C	8(H),H;A	H,H;A$0,(R)(H*1);U	ag;ae:K	O,O;V	af;A	I,64a;B F,(d);A N,8a;T ·gcasmFwdFn12084(SB)
B	m+0(FP),F
J	40(F),$0;V	ai;B	32(F),R
A	l1+12(FP),G
A	l0+8(FP),N
A	64a,I;af:C	8(G),D;A(R)(D*1),D;C(D)(N*1),G;A	I,N;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn11496(SB)
B	m+0(FP),F
J	40(F),$0;V	ai;B	32(F),R
A	l1+12(FP),G
C	12(G),D;A(D)(R*1),D
A	l0+8(FP),H
C(D)(H*1),D;C	8(D),D;A	D,D;A$1,(R)(D*1);A	G,D;A	H,P;B	F,G;ag:X$8,D;A(R)(D*1),D;C(P)(D*1),H;C	9(H),H;A	H,H;Q(R)(H*1),H;X	P,D;K	H,H;Z	ah;A	D,D;A(R)(D*1),H;A(H)(R*1),P;C-1(P),M;A	M,(R)(H*1);J	P,$1;V	ah;A(R)(D*1),N;B	G,F;B F,(d);A N,8a;T ·gcasmFwdFn13802(SB)
B	m+0(FP),G
J	40(G),$0;V	ai;B	32(G),R;ah:B	80a,D;A(R)(D*1),F;X$32,80(G);X$28,F
A F,r0+16(FP)
r
ai:Y	F,F
A F,r0+16(FP)
r
aj:B	P,F;B	E,N;B	Ty1(SB),G;T	Tsig(SB);ak:T	Tbnd(SB);al:U	al

TEXT ·Fn12763(SB),$120-20
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
A	80(F),H;A	96(F),M;A	H,R;n	M,H;J	H,$65536;AU	a0;T Hp44(SB);U	ap;a0:
B	F,m+0(FP)
A	G,l1+12(FP)
A	R,92a;B	32(F),H;C-16(R),M;A	M,80(F);A	N,M;B	M,104a;A	G,(H)(M*1);C	4(G),E;A(E)(H*1),E;C(N)(E*1),I;C	8(I),I;A	I,I;Q(I)(H*1),I;X	N,E;J	I,$8;Z	a1;J	I,$10;V	ai;A	E,E;A(E)(H*1),E;C	16(E),I;Q(I)(H*1),I;X$8,E;J	I,$8;V	ai;a1:
A	N,l0+8(FP)
A	E,E;A(E)(H*1),E;C-4(R),I;A	E,(H)(I*1);C	16(E),O;A	O,88a;A(O)(H*1),S;C	40(N),W;A(W)(H*1),D;C	12(G),P;X(H)(P*1),D;A	D,O;A(O)(H*1),O;J	O,S;V	a2;X$4,D;A	D,D;A(D)(H*1),D;U	ab;a2:C	8(G),O;A(O)(H*1),O;A	O,D;C	20(E),N;A(N)(H*1),N;X$60,N;f	H,N;L(N),N;B	64(F),G;A(D)(H*1),H;j	G,N;AC	ao;B	D,96a;B	56(F),G;z$4,N;B(G)(N*1),D;B	8(G)(N*1),G;B	Ty3(SB),N;j	D,N;V	an;A	E,56a;A	I,84a;A	S,52a;A	W,80a;A	P,76a;B(G),M;C-4(R),N;C	16(O),P;B	G,D;A	H,G;g$-24;T	M;g$24
B	m+0(FP),H
J	40(H),$0;V	ak;B	32(H),D;K	F,F;V	a4;B	·_consts+32(SB),P;A(P)(D*1),P;K	P,P;V	a3;A	88a,P;A(P)(D*1),N;B	96a,P;A(P)(D*1),G;B	H,F;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn12076(SB)
B	m+0(FP),D
J	40(D),$0;V	ak;B	32(D),G;B	D,H;B	G,D;a3:B	104a,G;A(D)(G*1),G;B	H,F;A	92a,R;U	am;a4:C	6(F),G;Q(G)(D*1),G;K$12,G;Z	a5;A	84a,G;A	52a,M;U	a7;a5:A	84a,G;A(G)(D*1),P;A	56a,M;J	P,M;Z	a6;A	52a,M;U	a7;a6:A	80a,P;A(P)(D*1),P;A	76a,M;X(D)(M*1),P;C	4(P),M;A	F,(D)(M*1);A	P,P;A	52a,M;A	M,(D)(P*1);a7:A	F,P;Q(P)(D*1),P;J	P,$2;Z	a8
A	l0+8(FP),N
A	92a,R;A	G,I;A	M,S;B	D,H;A	F,D
B	m+0(FP),F
A	l1+12(FP),G
U	ab;a8:C	36(F),P;A(P)(D*1),P;AE$0,P;AH	a9;B	·_consts+376(SB),R;A(R)(D*1),R;X	P,R;A	R,R;A(R)(D*1),P;a9:K	P,P;Z	aa
A	l0+8(FP),N
A	92a,R;A	G,I;A	M,S;B	D,H;A	F,D
B	m+0(FP),F
A	l1+12(FP),G
U	ab;aa:A	F,64a;A	F,N;B	H,F;B F,(d);A N,8a;T ·gcasmFwdFn12102(SB)
B	m+0(FP),F
J	40(F),$0;V	ak;B	32(F),D
A	l1+12(FP),G
A	l0+8(FP),N
A	92a,R;A	84a,I;A	52a,S;B	D,H;A	64a,D;ab:C	4(D),P;Q(P)(H*1),P;AE$4,P;AH	ac;A	S,(H)(I*1);Y	P,P;U	ad;ac:A(H)(I*1),S;A	S,P;t(H)(P*1);A$2097928,P;ad:C	16(G),M;A(H)(M*1),M;C	44(D),E;A(E)(H*1),E;A	D,I;Q(H)(I*1),I;C(E)(M*1),O;C(M)(E*1),E;C	3(E),E;J	I,$1;Z	ae;C	60(D),I;C	20(D),W;A(H)(W*1),W;X(H)(I*1),O;J	W,M;A	M,I;Aj	W,M;n	M,O;C	3(O),E;U	af;ae:A	M,I;af:q$4,E;B	·_consts+392(SB),M;A(M)(H*1),M;B	·_consts+400(SB),O;A(O)(H*1),W;n	W,M;J	E,M;AK	ag;C(E)(W*1),M;A	M,(H)(O*1);U	ah;ag:A	D,60a;A	I,72a;A	P,48a;A	S,68a;A	E,N;B F,(d);A N,8a;T ·gcasmFwdFn12045(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	ak;B	32(G),H;A	48a,P;AA$262144,P;A	60a,D
A	l0+8(FP),N
A	92a,R;A	72a,I;A	68a,S;A	F,W;B	G,F
A	l1+12(FP),G
ah:C	28(W),M;A	I,(H)(M*1);C	24(W),M;A	P,(H)(M*1);C	16(W),P;A	S,(H)(P*1);C	12(W),P;A	D,(H)(P*1);C	4(N),D;A(D)(H*1),N;A	W,(H)(D*1);C	32(W),D;A	N,(H)(D*1);X$28,G;U	am;ai:K	I,I;V	aj;B F,(d);A N,8a;T ·gcasmFwdFn12084(SB)
B	m+0(FP),F
J	40(F),$0;V	ak;B	32(F),D;B	·_consts+32(SB),H;A(H)(D*1),H;K	H,H;V	al
A	l1+12(FP),G
A$28089048,E;B	D,H;aj:C	8(G),D;A(H)(D*1),G;A	E,N;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn12754(SB)
B	m+0(FP),D
J	40(D),$0;V	ak;B	32(D),N;B	104a,H;A(H)(N*1),G;B	D,F;A	92a,R;U	am;ak:Y	F,F
A F,r0+16(FP)
r
al:B	104a,N;A(N)(D*1),G;A	92a,R;am:A	R,80(F);A	G,F
A F,r0+16(FP)
r
an:B	D,F;B	Ty1(SB),G;T	Tsig(SB);ao:T	Tbnd(SB);ap:U	ap

TEXT ·Fn12819(SB),$128-20
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
B	32(F),D;C	12(N),E;A(E)(D*1),I;X$28,I;A(I)(D*1),I;C-12(I),O;A	O,O;A(O)(D*1),S;C	4(G),W;A(W)(D*1),W;C(N)(W*1),H;C	8(H),H;A	H,H;Q(H)(D*1),P;L	P,P;X	N,W;AE	P,S;AF	a9
B	F,m+0(FP)
A	G,l1+12(FP)
A	E,92a;A	W,80a;B	H,112a;A	N,N;B	N,104a;A	G,(D)(N*1);K$29360128,S;Z	ae;Q(H)(D*1),P;J	P,$8;V	ae;B	O,96a;X$-16,I;AE$22,S;AH	a2;A	I,I;A(D)(I*1),I;AE$19,S;AF	a0;A	I,S;A(D)(S*1),S;K	S,S;Z	ae;A	I,72a;A	S,84a;C	4(I),P;U	az;a0:A	W,H;A(D)(H*1),H;X$16,H;A(H)(D*1),G;A	I,N;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn12061(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	aa;K	F,F;V	a1;B	32(D),H;U	aj;a1:
A	l1+12(FP),G
U	ab;a2:A	I,I;A(D)(I*1),I;C	4(I),S;Q(S)(D*1),S;AE$5,S;AH	a5;B	·_consts+496(SB),S;A	I,P;A(D)(P*1),P;C-1(P),M;w$2,M;A(D)(S*1),S;J	S,M;AC	a3;B	·_consts+376(SB),S;A(D)(S*1),S;X	P,S;A	S,S;A(D)(S*1),S;K	S,S;V	a7;a3:A	I,N;Y	G,G;A$128,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn12027(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	aa;B	32(D),E;K	F,F;Z	a4
A	l1+12(FP),G
B	104a,N;B	112a,H;B	96a,O;A	80a,W;B	E,D;A	F,S
B	m+0(FP),F
A	92a,E;U	a7;a4:B	D,F
A	l1+12(FP),G
B	104a,N;B	112a,H;B	96a,O;A	80a,W;B	E,D;A	92a,E;U	ae;a5:A	I,N;A$388,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn12035(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	aa;B	32(D),E;K	F,F;V	a6;B	D,F
A	l1+12(FP),G
B	104a,N;B	112a,H;B	96a,O;A	80a,W;B	E,D;A	92a,E;U	ae;a6:
A	l1+12(FP),G
B	104a,N;B	112a,H;B	96a,O;A	80a,W;B	E,D;A	F,S
B	m+0(FP),F
A	92a,E;a7:A	W,I;A(D)(I*1),I;X$16,I;A(D)(I*1),I;J	S,I;Z	ab;C	16(S),P;Q(D)(P*1),P;AE$0,P;AH	ac;C	312(I),P;A(D)(P*1),P;K	P,P;V	a8;Y	P,P;U	ad;a8:X$328,I;A(D)(I*1),I;AD	P;U	aw;a9:C	28(G),F
A F,r0+16(FP)
r
aa:Y	F,F
A F,r0+16(FP)
r
ab:C	28(G),F
A F,r0+16(FP)
r
ac:X$8,I;A(D)(I*1),I;J	S,I;Aa	DIB;Q	DIB,P;Z	ad;K	I,I;V	ac;ad:K	P,P;V	ab;ae:A(D)(O*1),I;AE$12,I;AH	af;A	I,88a;A	W,N;Y	G,G;A	G,P;A	G,H;A	G,M;A	G,R;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;A R,28a;T ·gcasmFwdFn11607(SB);L 32a,F
B	m+0(FP),D
J	40(D),$0;V	aa;K	F,F;V	ag;B	32(D),M;B	D,F
A	l1+12(FP),G
B	104a,N;B	112a,H;A	92a,E;A	88a,I;A	80a,W;B	M,D;af:AE$15,I;AH	ah;Q(D)(H*1),M;J	M,$8;V	ah;B	·_consts+384(SB),M;A(D)(M*1),M;K	M,M;Z	am;U	ak;ag:
A	l1+12(FP),G
U	ab;ah:B	·_consts+384(SB),M;A(D)(M*1),M;X$12,M;A(D)(M*1),M;X$4,M;A(D)(M*1),P;w$31,P;A	I,N;A	W,G;Y	H,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn12049(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	aa;K	F,F;Z	ai
A	l1+12(FP),G
U	ab;ai:B	32(D),H;aj:A	92a,P;A(H)(P*1),N;B	D,F;A	80a,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn12063(SB)
B	m+0(FP),D
J	40(D),$0;V	aa;B	32(D),G;B	104a,D;A(D)(G*1),F
A F,r0+16(FP)
r
ak:C	16(M),R;C	24(M),O;Q(D)(O*1),O;A(D)(R*1),R;J	O,$8;Z	an;K	R,R;V	ao;C	12(M),R;A(D)(R*1),R;K	R,R;Z	al;A	R,O;Q(D)(O*1),O;J	O,$1;V	am;X$12,R;A(D)(R*1),R;K	R,R;V	am;al:X$32,M;A(D)(M*1),M;K	M,M;V	ak;am:Y	R,R;U	ao;an:C	16(R),M;A(D)(M*1),R;ao:K	R,R;Z	ah;A	W,M;A(D)(M*1),M;X$16,M;A(D)(M*1),M;J	R,M;Z	ab;C	16(R),O;Q(D)(O*1),O;AE$0,O;AH	aq;C	312(M),O;A(D)(O*1),O;K	O,O;Z	ap;X$328,M;A(D)(M*1),M;AD	O;U	at;ap:Y	O,O;U	ar;aq:X$8,M;A(D)(M*1),M;J	R,M;Aa	R12B;Q	R12B,O;Z	ar;K	M,M;V	aq;ar:K	O,O;V	ab;U	ah;as:X$4,M;AD	O;at:A	M,S;A(D)(S*1),S;J	S,R;Aa	R13B;Q	R13B,S;Z	au;K	O,O;V	as;A	S,O;U	ar;au:A	S,O;U	ar;av:X$4,I;AD	P;aw:A	I,M;A(D)(M*1),M;J	M,S;Aa	R8B;Q	R8B,M;Z	ax;K	P,P;V	av;A	M,P;U	ad;ax:A	M,P;U	ad;ay:B	D,F
A	l1+12(FP),G
B	104a,N;B	112a,H;B	96a,O;A	84a,S;A	80a,W;B	E,D;A	I,P;A	92a,E;A	72a,I;az:A	P,76a;C	6(P),M;A	M,M;Q(D)(M*1),M;AE$3,M;AF	b4;A	P,M;A(D)(M*1),M;C	4(M),R;Q(D)(R*1),R;AE$5,R;AH	b1;B	·_consts+496(SB),R;A	M,N;A(N)(D*1),N;C-1(N),E;w$2,E;A(D)(R*1),R;J	R,E;AC	b0;B	·_consts+376(SB),E;A(D)(E*1),E;X	N,E;A	E,E;A(D)(E*1),E;K	E,E;V	b2;b0:A	M,N;Y	G,G;A$128,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn12027(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	aa;B	32(D),E;K	F,F;Z	b5
A	l1+12(FP),G
B	112a,H;A	76a,P;A	72a,I;B	96a,O;A	84a,S;A	80a,W;B	E,D;A	F,E
B	m+0(FP),F
U	b2;b1:A	M,N;A$388,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn12035(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	aa;B	32(D),E;K	F,F;Z	b5
A	l1+12(FP),G
B	112a,H;A	76a,P;A	72a,I;B	96a,O;A	84a,S;A	80a,W;B	E,D;A	F,E
B	m+0(FP),F
b2:A	W,N;A(D)(N*1),N;X$16,N;A(D)(N*1),N;J	E,N;Z	ab;C	16(E),M;Q(D)(M*1),M;AE$0,M;AH	b8;C	312(N),M;A(D)(M*1),M;K	M,M;V	b3;Y	M,M;U	b9;b3:X$328,N;A(D)(N*1),N;AD	M;U	bb;b4:A	P,H;A(D)(H*1),N;A	W,H;A(D)(H*1),H;X$16,H;A(D)(H*1),G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn12061(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	aa;K	F,F;V	b6;B	32(D),E;b5:A	76a,I;X$8,I;A	84a,O;A	72a,S;C(S)(O*8),W;C	4(W),W;J	W,I;AK	ay;U	b7;b6:
A	l1+12(FP),G
U	ab;b7:B	D,F
A	l1+12(FP),G
B	104a,N;B	112a,H;B	96a,O;A	80a,W;B	E,D;A	92a,E;U	ae;b8:X$8,N;A(D)(N*1),N;J	E,N;Aa	R8B;Q	R8B,M;Z	b9;K	N,N;V	b8;b9:K	M,M;V	ab;B	D,E;B	F,D;U	b5;ba:X$4,N;AD	M;bb:A	N,R;A(D)(R*1),R;J	R,E;Aa	R9B;Q	R9B,R;Z	bc;K	M,M;V	ba;A	R,M;U	b9;bc:A	R,M;U	b9

TEXT ·Fn12934(SB),$80-20
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
B	32(F),D;A	N,H;A	G,(D)(H*1);C	8(N),P;A(P)(D*1),P;C	204(P),M;Q(M)(D*1),D;AE$1,D;AH	a0;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn12917(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	ab
A F,r0+16(FP)
r
a0:
A	N,l0+8(FP)
A	G,l1+12(FP)
B	H,64a;A	P,44a;C	56(P),N;B F,(d);A N,8a;T ·gcasmFwdFn13803(SB)
B	m+0(FP),F
J	40(F),$0;V	ab;A	44a,N;X$72,N;B F,(d);A N,8a;T ·gcasmFwdFn13803(SB)
B	m+0(FP),F
J	40(F),$0;V	ab;B	32(F),D
A	l1+12(FP),H
C	4(H),P;A(P)(D*1),N
A	l0+8(FP),G
C(N)(G*1),P;C	8(P),P;A	P,P;C	12(G),M;A(M)(D*1),M;X$5,M;Q(M)(D*1),M;C(N)(G*1),R;Q(P)(D*1),E;AE$4,M;AH	a4;A	R,40a;B	P,56a;K	E,E;V	a1;A$1,(D)(P*1);U	a2;a1:J	E,$10;V	a2;A	R,P;A(P)(D*1),M;t(D)(M*1);A(P)(D*1),P;U	a3;a2:B F,(d);T ·gcasmFwdFn11437(SB);L 8a,F
B	m+0(FP),G
J	40(G),$0;V	ab;B	32(G),D;A	F,H;B$111669149698,P;B	P,(D)(H*1);C	24(F),H;A$0,(D)(H*1);B	56a,H;A(H)(D*1),P;A$778,(D)(H*1);A	40a,H;A	H,H;B(H)(D*1),M;A	F,(D)(H*1);C	16(F),H;A	P,(D)(H*1);C	8(F),H;B	M,(D)(H*1)
A	l0+8(FP),G
A	l1+12(FP),H
A	F,P
B	m+0(FP),F
a3:A	44a,M;C	64(M),R;A$778,(D)(R*1);C	56(M),R;A	P,(D)(R*1);U	a9;a4:K	E,E;V	a5;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn12090(SB)
B	m+0(FP),F
J	40(F),$0;V	ab;B	32(F),D;B	·_consts+504(SB),G;Q(G)(D*1),E
A	l0+8(FP),G
A	l1+12(FP),H
A$28089048,R;a5:Q	R10B,P;J	P,$10;V	a7;A	R,P;A(D)(P*1),P;C	8(P),M;A(D)(M*1),M;C	12(P),R;A(D)(R*1),R;X$16,P;A(D)(P*1),P;A	44a,E;C	64(E),I;A	P,(D)(I*1);C	60(E),I;A	R,(D)(I*1);C	56(E),R;A	M,(D)(R*1);K$65280,P;V	a6;A	E,M;U	a9;a6:A	M,P;t(D)(P*1);A	E,M;U	a9;a7:A	R,P;B(D)(P*1),M;C	8(R),E;A(D)(E*1),E;A	44a,I;C	64(I),O;A	E,(D)(O*1);C	56(I),E;B	M,(D)(E*1);C	9(R),M;Q(D)(M*1),M;K	M,M;V	a8;A	I,M;U	a9;a8:A(D)(P*1),P;t(D)(P*1);A	I,M;a9:C	8(H),P;A(P)(D*1),R;C(R)(G*1),E;A	E,E;A(D)(E*1),E;C(G)(R*1),I;C	4(I),I;A	I,I;A(I)(D*1),I;C(R)(G*1),R;C	8(R),R;A	R,R;A(R)(D*1),R;C	80(M),O;A	R,(D)(O*1);C	76(M),S;A	I,(D)(S*1);C	72(M),I;A	E,(D)(I*1);K$65280,R;Z	aa;A	E,R;t(D)(R*1);aa:A(P)(D*1),P;C(G)(P*1),R;C	9(R),R;A	R,R;Q(D)(R*1),R;X	G,P;K	R,R;Z	ad;A	P,P;A(D)(P*1),R;A(R)(D*1),E;C-1(E),S;A	S,(D)(R*1);J	E,$1;V	ad;A	O,52a;A	I,48a;A(D)(P*1),N;B F,(d);A N,8a;T ·gcasmFwdFn13802(SB)
B	m+0(FP),G
J	40(G),$0;Z	ac;ab:Y	F,F
A F,r0+16(FP)
r
ac:B	32(G),D
A	l0+8(FP),G
A	l1+12(FP),H
A	44a,M;A	48a,I;A	52a,O;ad:Q(D)(O*1),N;J	N,$4;V	ae;B(D)(I*1),N;C	112(M),P;B(D)(P*1),R;j	R,N;AU	ae;B	N,(D)(P*1);ae:C	27(H),N;Q(N)(D*1),N;K	N,N;Z	af;C	12(H),N;A(D)(N*1),N;C(N)(G*1),P;X$104,M;A	P,(D)(M*1);C(N)(G*1),G;C	8(G),G;A	G,G;A$1,(D)(G*1);U	ag;af:C	104(M),G;A$0,(D)(G*1);ag:B	64a,G;A	H,(D)(G*1);A$1,F
A F,r0+16(FP)
r

TEXT ·Fn13043(SB),$168-20
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
B	32(F),D;A	N,O;B	O,152a;A	G,(D)(O*1);C	4(N),S;A	S,148a;A(S)(D*1),P;C	40(N),W;C	16(G),H;C	8(G),M;C	4(G),R;A(D)(R*1),R;C	12(G),E;C	12(N),I;A(I)(D*1),I;C	12(I),O;C	12(P),S;A	S,144a;C	28(P),F;C	27(P),G;A	G,140a;Q(G)(D*1),G;A(W)(D*1),W;A(H)(D*1),H;A(M)(D*1),M;A(R)(D*1),R;A(E)(D*1),E;A(O)(D*1),O;A(S)(D*1),S;A(F)(D*1),F;A	F,136a;AE$3,G;AH	a0;C	44(P),G;A(G)(D*1),G;U	a1;a0:Y	G,G;a1:A	P,132a;C	16(P),F;A	F,128a;X$104,I;A(I)(D*1),D;A	D,64a;X	E,N;C	48(P),D;A	D,P
A	l1+12(FP),D
X$20,D;A	D,68a;A	H,D;k$-4,H;X	H,W;A	W,72a;A	R,76a;k$3,D;A	D,80a;A	M,84a;A	S,H;A	136a,M;A	P,R;A	G,E;Y	I,I;A	O,G;A	F,P
B	m+0(FP),F
B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;A R,28a;A E,32a;A I,36a;A 64a,O;A O,40a;A 68a,O;A O,44a;A 72a,O;A O,48a;A 76a,O;A O,52a;A 80a,O;A O,56a;A 84a,O;A O,60a;T ·gcasmFwdFn13722(SB)
B	m+0(FP),F
J	40(F),$0;V	ac;B	32(F),G;A	140a,D;Q(D)(G*1),D;AE$3,D;AF	a2;A	132a,D;U	a3;a2:A	132a,D;C	44(D),H;A(H)(G*1),N;C	4(N),H;Q(H)(G*1),H;AE$6,H;AF	a3;A	N,H;A(H)(G*1),P;C-1(P),M;A	M,(G)(H*1);J	P,$1;V	a3;B F,(d);A N,8a;T ·gcasmFwdFn13315(SB)
B	m+0(FP),F
J	40(F),$0;V	ac;B	32(F),G;A	132a,D;a3:A	144a,H;A(G)(H*1),N;C	6(N),P;Q(P)(G*1),P;AE$2,P;AH	a4;B F,(d);A N,8a;T ·gcasmFwdFn13573(SB)
B	m+0(FP),F
J	40(F),$0;V	ac;B	32(F),G;A	132a,D;A	144a,H;a4:C	24(D),P;A(P)(G*1),P;AE$21,P;AH	a6;A	128a,H;A	H,H;A(H)(G*1),N;A	N,H;A(H)(G*1),P;C-1(P),M;A	M,(G)(H*1);J	P,$1;Z	a5;C	4(N),H;A(G)(H*1),H;K$-1008,H;V	a8;B F,(d);A N,8a;T ·gcasmFwdFn13207(SB)
B	m+0(FP),F
J	40(F),$0;V	ac;B	32(F),G;A	132a,D;U	a8;a5:B F,(d);A N,8a;T ·gcasmFwdFn13596(SB)
B	m+0(FP),F
J	40(F),$0;V	ac;B	32(F),G;A	132a,D;U	a8;a6:AE$22,P;AH	a8;A(G)(H*1),N;C-48(N),H;A	H,P;A(P)(G*1),M;C-1(M),R;A	R,(G)(P*1);J	M,$1;Z	a7;C-44(N),P;A	P,P;A(G)(P*1),P;K$-1008,P;V	a8;A	H,N;B F,(d);A N,8a;T ·gcasmFwdFn13207(SB)
B	m+0(FP),F
J	40(F),$0;V	ac;B	32(F),G;A	132a,D;U	a8;a7:A	H,N;B F,(d);A N,8a;T ·gcasmFwdFn13596(SB)
B	m+0(FP),F
J	40(F),$0;V	ac;B	32(F),G;A	132a,D;a8:C	32(D),H;A(H)(G*1),H;A	148a,P;A	H,(G)(P*1);C	26(D),H;Q(H)(G*1),H;AE$2,H;AH	af;B	·_consts+424(SB),D;A(D)(G*1),N;C	8(N),H;A(G)(H*1),P;A	P,(G)(D*1);A	P,D;B(G)(D*1),D;B	·_consts+400(SB),P;B	D,(G)(P*1);C	4(N),D;A(G)(D*1),D;n	N,D;J	D,$16384;V	aa;B	·_consts+456(SB),D;A(G)(D*1),D;J	D,$31;AK	a9;B	·_consts+464(SB),P;A(G)(P*1),P;A	P,(G)(H*1);B	·_consts+456(SB),H;t	D;A	D,(G)(H*1);B	·_consts+464(SB),D;A	N,(G)(D*1);U	ag;a9:B F,(d);A N,8a;T ·gcasmFwdFn11415(SB)
B	m+0(FP),G
J	40(G),$0;V	ac;B	32(G),G;U	ag;aa:B	·_consts+432(SB),P;A(G)(P*1),P;J	P,$31;AK	ab;B	·_consts+440(SB),M;A(G)(M*1),M;J	M,D;Z	ae;ab:B F,(d);A N,8a;T ·gcasmFwdFn11415(SB)
B	m+0(FP),G
J	40(G),$0;Z	ad;ac:Y	F,F
A F,r0+16(FP)
r
ad:B	32(G),G;U	ag;ae:B	·_consts+448(SB),D;A(G)(D*1),D;A	D,(G)(H*1);B	·_consts+432(SB),D;C	1(P),H;A	H,(G)(D*1);B	·_consts+448(SB),D;A	N,(G)(D*1);U	ag;af:B	·_consts+400(SB),N;A	D,(G)(N*1);ag:B	152a,D;A(G)(D*1),F;X$28,F
A F,r0+16(FP)
r

TEXT ·Fn13308(SB),$88-16
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
A	80(F),H;A	96(F),P;A	H,M;n	P,H;J	H,$65536;AP	a0;B	32(F),H;C-16(M),P;A	P,80(F);C	16(N),R;A(R)(H*1),E;C	12(N),I;A(I)(H*1),O;C	16(G),S;AA(H)(S*1),O;C(E)(O*4),O;A	O,O;A(O)(H*1),O;A	G,W;n	E,G;J	O,G;V	au;Y	D,D;U	a2;a0:T Hp44(SB);a1:Af	F,F;U	a1;a2:
B	F,m+0(FP)
A	M,76a;C	24(W),E;A(E)(H*1),O;K	O,O;Z	a6;A	P,48a;C	4(O),P;A(P)(H*1),P;AE$6,P;AF	a5;A	O,52a;A	O,M;A(M)(H*1),F;C-1(F),O;A	O,(H)(M*1);J	F,$1;Z	a3
B	m+0(FP),F
A	76a,M;U	a5;a3:
A	N,l0+8(FP)
A	W,72a;A	R,68a;A	I,64a;A	S,60a;A	G,44a;A	E,56a;A	D,40a;AE$7,P;AH	a4
B	m+0(FP),F
A	52a,N;B F,(d);A N,8a;T ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),H;A	44a,G;A	40a,D
A	l0+8(FP),N
A	76a,M;A	68a,R;A	56a,E;A	64a,I;A	60a,S;A	72a,W;U	a5;a4:
B	m+0(FP),F
A	52a,N;B F,(d);A N,8a;T ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;V	aa;B	32(F),H;A	44a,G;A	40a,D
A	l0+8(FP),N
A	76a,M;A	68a,R;A	56a,E;A	64a,I;A	60a,S;A	72a,W;a5:A$0,(H)(E*1);A	48a,P;a6:C	12(W),E;A(E)(H*1),E;K	D,D;Z	a7;C	12(D),I;A	E,(H)(I*1);U	a8;a7:A(H)(R*1),O;A(H)(I*1),I;AA(H)(S*1),I;C(O)(I*4),I;A	I,I;A	E,(H)(I*1);a8:C	24(N),E;AD(H)(E*1);C	20(N),E;A(E)(H*1),I;C-1(I),O;w$5,G;J	G,O;V	a9;A	O,(H)(E*1);J	I,$1;Z	ai;q$5,I;X(H)(R*1),I;C-56(I),R;U	ah;a9:C	48(N),R;A(R)(H*1),E;f	H,R;K	E,E;Z	ac;C	8(W),E;A(H)(E*1),I;A$0,(H)(E*1);C-8(M),E;A	I,(H)(E*1);A	W,E;B(H)(E*1),E;A	P,I;B	E,(H)(I*1);L(R),H;B	64(F),R;j	R,H;AC	af;B	56(F),R;z$4,H;B(R)(H*1),E;B	8(R)(H*1),D;B	Ty0(SB),N;j	E,N;V	ae;B(D),G;A	P,N;g$-16;T	G;g$16
B	m+0(FP),G
J	40(G),$0;Z	ab;aa:
r
ab:B	G,F;A	76a,M;U	ad;ac:C	8(W),G;A$0,(H)(G*1);ad:A	M,80(F)
r
ae:B	E,F;B	Ty1(SB),G;T	Tsig(SB);af:T	Tbnd(SB);ag:X$-32,R;A	I,O;ah:A	R,I;Q(H)(I*1),I;K	I,I;V	ai;C-1(O),I;A	I,(H)(E*1);J	O,$1;V	ag;A	I,O;ai:C	32(N),R;A(R)(H*1),E;C	10(N),I;J	O,E;A	O,S;Am	E,O;A	O,(H)(R*1);Q(I)(H*1),R;K	R,R;Z	a9;B	·_consts+512(SB),R;A(R)(H*1),R;K	R,R;Z	a9;B	·_consts+520(SB),E;C(R)(R*2),R;A	R,I;q$2,R;X$-12,R;A	R,O;A	P,G;A$2863311531,P;Az	P,O;A(E)(H*1),P;BTQ$35,O;AF	al;A	P,E;A(H)(E*1),E;J	E,N;V	aj;C	4(P),E;A(H)(E*1),O;J	S,O;A	S,D;Am	O,S;A	S,(H)(E*1);U	ak;aj:A	S,D;ak:C	12(P),E;U	am;al:A	S,D;A	P,E;am:J	R,$12;AH	ao;A	G,P;U	a9;an:A	R,E;ao:A	E,R;A(H)(R*1),R;J	R,N;V	ap;C	4(E),R;A	R,R;A(H)(R*1),O;J	D,O;A	D,S;Am	O,D;A	D,(H)(R*1);U	aq;ap:A	D,S;aq:C	12(E),R;A	R,R;A(H)(R*1),R;J	R,N;V	ar;C	16(E),R;A	R,R;A(H)(R*1),O;J	S,O;A	S,D;Am	O,S;A	S,(H)(R*1);U	as;ar:A	S,D;as:C	24(E),R;C(P)(I*4),E;J	E,R;V	an;A	G,P;U	a9;at:A	D,O;au:C(O)(E*1),D;C	12(D),D;A	D,D;A(D)(H*1),D;X	E,O;J	D,G;V	at;A	O,D;U	a2

TEXT ·Fn13480(SB),$120-16
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
B	32(F),D;A	80(F),M;A	M,60a;C-16(M),R;A	R,68a;A	R,80(F);A	N,E;B	E,96a;A(E)(D*1),I;A	I,84a;C	16(I),O;A	O,92a;A(O)(D*1),P;A	P,80a;C	4(I),S;A	S,88a;Q(D)(S*1),W;C	32(P),H;A	H,64a;AE$6,W;AF	a0;A	I,W;A(W)(D*1),D;J	D,$1;Z	a2;a0:C	60(P),N;k$-8,N;B F,(d);A N,8a;T ·gcasmFwdFn11462(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	ac;B	32(G),D;C	16(F),H;A	64a,M;A	M,(D)(H*1);A	F,H;B$94489280513,M;B	M,(D)(H*1);C	8(F),H;B$0,(D)(H*1);A	92a,H;A(H)(D*1),P;J	P,$-1;Z	a1;A	F,76a;B	D,104a;t	P;C	20(F),N;A	84a,D;X$20,D;B	G,F;A	D,G;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB);A	76a,F
B	m+0(FP),G
B	104a,D;a1:A	88a,H;Q(D)(H*1),H;AE$6,H;AF	a3;A	84a,H;A	H,H;AD(D)(H*1);U	a3;a2:A	I,N;A$1,G;A	H,P;A$24,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn11467(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	ac;B	32(D),G;C	8(F),H;B$0,(G)(H*1);C	16(F),H;A	64a,P;A	P,(G)(H*1);C	4(F),H;k$-513,(G)(H*1);B	G,D
B	m+0(FP),G
a3:
A	l0+8(FP),H
X$8,H;A$262,(D)(H*1);B	96a,H;A	F,(D)(H*1);A	80a,P;C(F)(P*1),M;C	52(M),M;A	M,M;u$0,(D)(M*1);C(F)(P*1),M;C	44(M),M;A	M,M;B$0,(D)(M*1);C(F)(P*1),M;C	36(M),M;A	M,M;B$0,(D)(M*1);C(F)(P*1),M;C	28(M),M;A	M,M;B$0,(D)(M*1);C(F)(P*1),M;C	20(M),M;A	M,M;B$0,(D)(M*1);B	·_consts+528(SB),M;A$0,(D)(M*1);B	·_consts+536(SB),M;A$0,(D)(M*1);A(D)(H*1),H;B	·_consts+544(SB),M;Q(M)(D*1),M;C	20(H),R;K	M,M;V	a4;B	·_consts+552(SB),M;A	R,(D)(M*1);B	·_consts+560(SB),M;C(H)(P*1),H;C	20(H),H;A	H,(D)(M*1);U	a9;a4:A	R,72a;B	·_consts+608(SB),N;A$0,(D)(N*1);B	·_consts+616(SB),N;A	P,(D)(N*1);B	·_consts+624(SB),N;A	R,(D)(N*1);B	G,F;B F,(d);T ·gcasmFwdFn13535(SB);L 8a,F
B	m+0(FP),G
J	40(G),$0;V	ac;A	F,N;B	G,F;B F,(d);A N,8a;T ·gcasmFwdFn13471(SB)
B	m+0(FP),F
J	40(F),$0;V	ac;B	32(F),M;B	·_consts+632(SB),R;A(R)(M*1),R;K	R,R;Z	a6;B	·_consts+624(SB),E;B	·_consts+616(SB),I;B	64(F),O;L	R,R;A(M)(E*1),P;A(M)(I*1),H;j	O,R;AC	ai;B	56(F),M;z$4,R;B(M)(R*1),E;B	8(M)(R*1),D;B	Ty2(SB),N;j	E,N;V	ah;B(D),M;A$28094116,N;A$28094120,G;g$-32;T	M;g$32
B	m+0(FP),M
J	40(M),$0;V	ac;B	32(M),G;J	F,$-1;Z	a5;B	·_consts+648(SB),D;B	·_consts+608(SB),H;A(D)(G*1),P;A(G)(H*1),R;U	a7;a5:B	·_consts+640(SB),D;A(D)(G*1),N;B	M,F;B F,(d);A N,8a;T ·gcasmFwdFn13530(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	ac;B	32(G),D;A	68a,P;A	P,H;A	F,(D)(H*1);B	G,F;A$64,N;A$8856924,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn13872(SB)
B	m+0(FP),D
J	40(D),$0;V	ac;T Hp44(SB);U	ag;a6:B	M,G;A	72a,R;A	80a,P;B	F,M;a7:B	·_consts+552(SB),D;A	R,(G)(D*1);B	·_consts+560(SB),D;C(R)(P*1),H;A	H,(G)(D*1);B	·_consts+528(SB),D;A(G)(D*1),D;K	D,D;Z	a8;B	G,D;B	M,G;U	aa;a8:B	G,D;B	M,G;a9:B	·_consts+528(SB),H;A	R,(D)(H*1);aa:
A	l1+12(FP),H
C	4(H),P;Q(P)(D*1),P;AE$6,P;AF	ab;A	H,P;t(D)(P*1);ab:B	·_consts+568(SB),P;A	H,(D)(P*1);B	·_consts+576(SB),H;u$0,(D)(H*1);B	·_consts+584(SB),H;A$1,(D)(H*1);B	·_consts+592(SB),H;B$0,(D)(H*1);B	·_consts+600(SB),H;A(H)(D*1),N;K	N,N;Z	af;C	4(N),H;Q(D)(H*1),H;AE$6,H;AF	ae;A	N,H;A(D)(H*1),P;C-1(P),M;A	M,(D)(H*1);J	P,$1;V	ae;B	G,F;B F,(d);A N,8a;T ·gcasmFwdFn11415(SB)
B	m+0(FP),G
J	40(G),$0;Z	ad;ac:
r
ad:B	32(G),D;ae:f	·_consts+600(SB),D;A$0,(D);af:A	60a,F;A	F,80(G)
r
ag:U	ag;ah:B	E,F;B	Ty1(SB),G;T	Tsig(SB);ai:T	Tbnd(SB);Af	F,F

TEXT ·Fn13601(SB),$112-12
c
B m+0(FP),F
L l0+8(FP),N
A	80(F),P;A	96(F),D;A	P,O;n	D,O;J	O,$65536;AP	a0;B	32(F),D;C-32(P),O;A	O,80(F);C	16(N),S;A(S)(D*1),W;C	232(W),G;A(G)(D*1),G;K	G,G;Z	a2;C	12(N),H;A(H)(D*1),H;J	H,$1073741823;AK	a2;B	·_consts+656(SB),H;A(H)(D*1),H;K	H,H;V	a2
B	F,m+0(FP)
A	P,88a;C	4(G),H;A(H)(D*1),H;K$6,H;Z	a3;B	·_consts+384(SB),M;A(D)(M*1),M;K	M,M;V	ah;C	4(W),M;A(D)(M*1),M;C-28(P),R;A	M,(D)(R*1);A	O,M;K$4,H;A$9037322,R;A$8891405,E;y	E,R;K$1,H;A$9114399,H;y	H,R;A	R,(D)(M*1);A$2,N;A$9050155,G;A	O,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn13870(SB)
B	m+0(FP),D
J	40(D),$0;V	ae;B	D,F;A	88a,P;U	a2;a0:T Hp44(SB);a1:Af	F,F;U	a1;a2:A	P,80(F)
r
a3:
A	N,l0+8(FP)
A	N,O;B	O,96a;t(D)(O*1);B	·_consts+32(SB),W;A(W)(D*1),W;K	W,W;Z	aa;J	N,W;Z	a9;A	W,84a;B	·_consts+384(SB),H;A(D)(H*1),H;K	H,H;Z	a5;C	12(H),M;A(D)(M*1),M;K	M,M;Z	a4;A	M,M;Q(M)(D*1),M;J	M,$1;Z	a4;A	H,M;A(M)(D*1),M;C	24(M),R;Q(R)(D*1),R;J	R,$149;Z	a4;B	·_consts+664(SB),R;A	M,(D)(R*1);a4:B	·_consts+664(SB),M;A(D)(M*1),M;A	H,H;A	M,(D)(H*1);U	a6;a5:Y	M,M;a6:A	M,92a;B	·_consts+32(SB),O;A$0,(D)(O*1);A(S)(D*1),P;Y	H,H;A	H,M;A	H,R;A	H,E;A	H,I;A	N,D;A	G,N;A	D,G;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;A R,28a;A E,32a;A I,36a;T ·gcasmFwdFn12023(SB)
B	m+0(FP),F
J	40(F),$0;V	ae;B	32(F),D;B	·_consts+384(SB),H;A(D)(H*1),H;K	H,H;Z	a7;B	·_consts+664(SB),P;A	92a,M;A	M,(D)(P*1);A	H,H;A$28089832,(D)(H*1);a7:B	·_consts+32(SB),H;A(H)(D*1),N;K	N,N;V	a8;A	84a,G;A	G,(D)(H*1);U	ab;a8:A	84a,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn11962(SB)
B	m+0(FP),F
J	40(F),$0;V	ae;B	32(F),D;U	ab;a9:A$16,N;A$8715603,G;Y	P,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn13872(SB)
B	m+0(FP),D
J	40(D),$0;V	ae;T Hp44(SB);U	af;aa:A(S)(D*1),P;Y	H,H;A	H,M;A	H,R;A	H,E;A	H,I;A	N,D;A	G,N;A	D,G;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;A R,28a;A E,32a;A I,36a;T ·gcasmFwdFn12023(SB)
B	m+0(FP),F
J	40(F),$0;V	ae;B	32(F),D;ab:B	96a,G;A(D)(G*1),H;C-1(H),P;A	P,(D)(G*1);J	H,$1;Z	ad
A	l0+8(FP),N
C	4(N),G;A(G)(D*1),G;K$-1008,G;Z	ac;A	88a,P;U	a2;ac:B F,(d);A N,8a;T ·gcasmFwdFn13207(SB)
B	m+0(FP),G
J	40(G),$0;V	ae;B	G,F;A	88a,P;U	a2;ad:
A	l0+8(FP),N
B F,(d);A N,8a;T ·gcasmFwdFn13596(SB)
B	m+0(FP),G
J	40(G),$0;V	ae;B	G,F;A	88a,P;U	a2;ae:
r
af:U	af;ag:A	O,M;ah:C	12(M),O;A(O)(D*1),O;K	O,O;Z	ai;C	12(O),R;A	O,O;Q(O)(D*1),O;A(D)(R*1),R;J	O,$1;V	aj;K	R,R;V	aj;ai:C	32(M),O;A(O)(D*1),O;K	O,O;V	ag;Y	R,R;aj:C	12(G),O;A(O)(D*1),O;J	O,R;Z	a3;AE$2,H;AF	al;C	16(G),O;A(O)(D*1),O;K	O,O;V	ak;A	G,O;ak:X$12,O;A(O)(D*1),O;K	O,O;Z	ao;A	O,M;U	au;al:C	4(W),M;A(D)(M*1),M;K$4,H;A$9037322,E;A$8891405,I;y	I,E;K$1,H;A$9114399,H;y	H,E;K	R,R;A$8925341,H;A$9606436,I;y	I,H;Z	am;X$4,R;A(R)(D*1),R;X$20,R;U	an;am:A$9844351,R;an:C-4(P),I;A	R,(D)(I*1);C-8(P),R;A	H,(D)(R*1);C-12(P),H;A	M,(D)(H*1);C-16(P),H;A	E,(D)(H*1);X$-16,P;Y	N,N;A$8606612,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn13876(SB)
B	m+0(FP),D
J	40(D),$0;V	ae;B	D,F;A	88a,P;U	a2;ao:K	R,R;Z	ap;A	R,M;U	as;ap:Y	M,M;aq:K	M,M;V	a3;U	al;ar:A	E,R;as:J	R,O;Z	at;C	8(R),E;A(E)(D*1),E;K	E,E;V	ar;J	R,O;at:Aa	R12B;Q	R12B,O;A	M,R;A	O,M;U	aq;au:J	O,R;Z	av;X$8,O;A(O)(D*1),O;K	O,O;V	au;A	M,O;U	ao;av:A$1,M;U	aq

TEXT ·Fn14017(SB),$136-28
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
L l3+20(FP),H
A	G,D;k$-24577,G;C-3(G),M;B	32(F),R;J	M,$4;AK	a3;C-1(N),M;J	M,$1;AC	a4;J	N,$3;V	a2;B	·_consts+672(SB),M;C(M)(G*4),M;C-12(M),M;A	M,M;A(M)(R*1),M;X$4,M;A(M)(R*1),M;K	M,M;AP	a6
B	F,m+0(FP)
A	D,108a
A	P,l2+16(FP)
A	H,l3+20(FP)
A	G,80a;A	M,72a;A$8511363,N;A$67108864,G;Y	P,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn14064(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a9;K	F,F;AU	a0;A$-1,F;U	ac;a0:A	F,104a;B	D,F;A$8511363,N;A$67108864,G;Y	P,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn14064(SB);L 24a,F
B	m+0(FP),N
J	40(N),$0;V	a9;K	F,F;AP	a1;A	F,100a;B	32(N),D;B	·_consts+680(SB),R;B	·_consts+688(SB),E;A(D)(E*1),E;A(D)(R*1),R;A	104a,G;J	G,E;AP	aa;K	E,E;A$64,D;y	E,D;U	al;a1:B	N,F;A	104a,N;B F,(d);A N,8a;T ·gcasmFwdFn37744(SB);L 16a,F;A$-1,F
A F,r0+24(FP)
r
a2:A$5,F;U	a8;a3:C-1(N),G;J	G,$1;AK	a5;a4:A$58,F;U	a8;a5:J	N,$3;V	a7;a6:B	·_consts+168(SB),G;A$66,(R)(G*1);A$-1,F
A F,r0+24(FP)
r
a7:A$5,F;a8:B	·_consts+168(SB),G;A	F,(R)(G*1);A$-1,F
A F,r0+24(FP)
r
a9:Y	F,F
A F,r0+24(FP)
r
aa:C(G)(G*2),I;C(R)(I*4),O;A	O,O;B$12884901888,S;B	S,(D)(O*1);C(R)(I*4),W;C	8(W),W;A	W,W;A	80a,S;A	S,(D)(W*1);A	108a,W;w$14,W;k$1,W;C(R)(I*4),I;C	1(I),I;A	I,I;u	R15B,(D)(I*1);u$1,(D)(O*1);J	F,E;AH	ah;ab:C(F)(F*2),E;C(R)(E*4),I;A	I,I;B$12884901888,O;B	O,(D)(I*1);C(R)(E*4),O;C	8(O),O;A	O,O;A	S,(D)(O*1);C(R)(E*4),R;C	1(R),R;A	R,R;u	R15B,(D)(R*1);u$1,(D)(I*1);B	120(N),D;B	128(N),R;B	592(D),D;A	F,P;A	72a,H
A	l2+16(FP),M
B	R,F;g$-32;T	D;g$32;K	F,F;V	ad
B	m+0(FP),G
B	32(G),G
A	l3+20(FP),D
C	4(D),N;A	100a,H;A	H,(G)(N*1);A	D,D;A	104a,N;A	N,(G)(D*1);Y	F,F;ac:
A F,r0+24(FP)
r
ad:A	F,76a
B	m+0(FP),F
A	104a,N;B F,(d);A N,8a;T ·gcasmFwdFn14042(SB);L 16a,F
B	m+0(FP),F
A	100a,N;B F,(d);A N,8a;T ·gcasmFwdFn14042(SB);L 16a,F;A	76a,G;J	G,$27;Z	ae
B	m+0(FP),D
B	32(D),D;U	af;ae:
B	m+0(FP),F
B F,(d);T ·gcasmFwdFn14117(SB);L 8a,F
B	m+0(FP),G
J	40(G),$0;V	a9;B	32(G),D;A	76a,G;af:f	·_consts+168(SB),D;A	G,(D);A$-1,F
A F,r0+24(FP)
r
ag:X	E,E;ah:J	F,E;AU	ag;A	W,68a;A	E,92a;C(E)(E*2),G;q$2,G;B	N,F;A	R,N;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn38025(SB);L 16a,F;K	F,F;Z	aj
B	m+0(FP),N
B	32(N),D;B	·_consts+688(SB),R;A(D)(R*1),R;A	92a,E;A	E,I;n	R,E;C(E)(E*2),P;q$2,P;K	P,P;Z	ai;A	F,84a;B	D,112a;C(R)(R*2),D;C(F)(D*4),D;B	N,F;A	D,N;Y	G,G;B F,(d);A N,8a;A G,12a;A P,16a;T Hp6(SB);A	84a,F;B	112a,D
B	m+0(FP),N
A	92a,I;ai:B	·_consts+688(SB),E;A	I,(D)(E*1);B	·_consts+680(SB),E;A	F,(D)(E*1);A	104a,G;A	80a,S;A	68a,W;A	F,R;A	100a,F;U	ab;aj:
B	m+0(FP),F
A	104a,N;B F,(d);A N,8a;T ·gcasmFwdFn14042(SB);L 16a,F
B	m+0(FP),F
A	100a,N;B F,(d);A N,8a;T ·gcasmFwdFn14042(SB);L 16a,F
B	m+0(FP),G
B	32(G),G;f	·_consts+168(SB),G;A$48,(G);A$-1,F
A F,r0+24(FP)
r
ak:X	D,D;al:J	G,D;AU	ak;A	D,96a;C(D)(D*2),G;q$2,G;B	N,F;A	R,N;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn38025(SB);L 16a,F;K	F,F;Z	aj
B	m+0(FP),N
B	32(N),D;B	·_consts+688(SB),R;A(D)(R*1),R;A	96a,E;A	E,I;n	R,E;C(E)(E*2),P;q$2,P;K	P,P;Z	am;A	F,88a;B	D,120a;C(R)(R*2),D;C(F)(D*4),D;B	N,F;A	D,N;Y	G,G;B F,(d);A N,8a;A G,12a;A P,16a;T Hp6(SB);A	88a,F;B	120a,D
B	m+0(FP),N
A	96a,I;am:B	·_consts+688(SB),O;A	I,(D)(O*1);B	·_consts+680(SB),O;A	F,(D)(O*1);A	104a,G;A	F,R;A	I,E;A	100a,F;U	aa

TEXT ·Fn14043(SB),$160-28
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
B	32(F),D;A	80(F),H;A	H,104a;C-16(H),M;A	M,80(F);C-4(H),R;C	4(P),E;A	E,(D)(R*1);C-5(G),R;J	R,$1;AC	b6;A	P,P;A(P)(D*1),P;K	N,N;AP	a2;B	·_consts+696(SB),R;A(D)(R*1),R;J	R,N;AW	a2;B	·_consts+704(SB),R;A(D)(R*1),R;K	R,R;Z	a2;C(N)(N*4),E;C(R)(E*4),I;A	I,I;A(D)(I*1),I;K	I,I;AU	a1;C(R)(E*4),R;C	8(R),R;A	R,R;Q(D)(R*1),R;J	R,$1;Z	a0;A	N,I;U	a1;a0:B	·_consts+168(SB),R;A$8,(D)(R*1);A$-1,I;a1:A	I,N;a2:K	N,N;AP	b5;B	·_consts+688(SB),R;A(R)(D*1),R;J	R,N;AW	a6;B	·_consts+680(SB),R;C(N)(N*2),E;q$2,E;X(D)(R*1),E;A	E,R;Q(R)(D*1),R;K	R,R;Z	a6;C-1(G),N;J	N,$1;AK	a3;Y	G,G;U	b7;a3:J	G,$3;V	a4;C	1(E),G;Q(G)(D*1),G;q$2,G;k$4,G;AA$335544320,G;U	b7;a4:J	G,$4;V	a5;w$2,P;k$1,P;C	1(E),N;u	DIB,(D)(N*1);Y	G,G;U	b7;a5:B	·_consts+168(SB),G;A$28,(D)(G*1);U	b5;a6:B	·_consts+712(SB),R;A(R)(D*1),R;J	R,N;V	a8;J	G,$7;V	a7;A	P,N;AZ$2,(D)(N*1);Y	G,G;U	b7;a7:C-8(G),R;J	R,$1;AK	a9;Y	G,G;U	b7;a8:C-7(G),R;J	R,$1;AC	al;a9:A	M,M;A	P,(D)(M*1);A	80(F),P;C-32(P),R;A	R,80(F);C-1(G),R;J	R,$1;AJ	aa;J	G,$1;Z	ak;J	G,$2;V	ab;Y	G,G;U	ak;aa:A	P,96a;J	G,$3;Z	ae;J	G,$4;Z	ac;X$-7,G;J	G,$2;AK	ab;B	·_consts+168(SB),G;A$58,(D)(G*1);U	af;ab:B	·_consts+168(SB),G;A$28,(D)(G*1);U	af;ac:X$-24,P;X$-12,H;A	H,(D)(P*1);A(M)(D*1),G;k$4095,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn37747(SB);L 16a,F;K	F,F;V	ad
B	m+0(FP),F
A	104a,H;A	96a,P;Y	G,G;U	ak;ad:
B	m+0(FP),G
B	32(G),D;f	·_consts+168(SB),D;A	F,(D);B	G,F;A	104a,H;A	96a,P;U	af;ae:C-24(P),G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn37746(SB);L 16a,F
B	m+0(FP),D
B	32(D),H;K	F,F;Z	ag;B	·_consts+168(SB),G;A	F,(H)(G*1);B	D,F;A	104a,H;A	96a,P;af:A$-1,G;U	ak;ag:A	96a,G;C-16(G),N;B(N)(H*1),N;C-22(G),P;B	N,M;k$64,N;l(P)(H*1),H;AN$16386,M;Z	ai;AN	N,N;V	ah;AA$67108864,H;B	D,F;A	G,P;A	H,G;A	104a,H;U	ak;ah:AA$335544320,H;B	D,F;A	G,P;A	H,G;A	104a,H;U	ak;ai:AN	N,N;Z	aj;AA$268435456,H;B	D,F;A	G,P;A	H,G;A	104a,H;U	ak;aj:AA$134217728,H;B	D,F;A	G,P;A	H,G;A	104a,H;ak:A	P,80(F);U	b7;al:A	80(F),M;C-48(M),R;A	R,80(F);C	2(P),E;l(E)(D*1),E;K	E,E;Z	am;B	·_consts+168(SB),G;A$28,(D)(G*1);A$-1,G;U	b4;am:
A	G,l1+12(FP)
A	N,92a;B	·_consts+696(SB),E;A(D)(E*1),E;J	N,E;AP	an;A	N,I;U	aq;an:B	·_consts+704(SB),I;A(D)(I*1),I;K	I,I;V	ao;A	N,I;U	aq;ao:C(N)(N*4),O;C(I)(O*4),S;A	S,S;A(S)(D*1),S;K	S,S;AP	ap;A	N,I;A	S,N;U	aq;ap:C(I)(O*4),I;C	8(I),I;A	I,I;Q(D)(I*1),I;J	I,$1;Z	au;A	N,I;aq:J	N,E;AP	ar;Y	S,S;U	av;ar:B	·_consts+704(SB),E;A(D)(E*1),E;K	E,E;V	as;Y	S,S;U	av;as:C(N)(N*4),O;C(E)(O*4),S;C	12(S),S;A	S,S;A(S)(D*1),S;K	S,S;V	at;Y	S,S;U	av;at:C(E)(O*4),E;C	16(E),E;A	E,E;A(E)(D*1),E;C-4(M),O;A	O,O;A	E,(D)(O*1);U	av;au:B	·_consts+168(SB),E;A$8,(D)(E*1);Y	S,S;av:A	P,84a;A	M,100a;A	R,88a;C-24(M),G;A	G,124a;C-32(M),G;A	G,120a;C-40(M),G;A	G,116a;A	R,G;B	G,136a;C	16(P),G;A	G,112a;C	8(P),G;A	G,108a;A	P,G;B	G,128a;K	S,S;A$9844351,N;y	S,N;A	N,80a;B F,(d);A N,8a;T ·gcasmFwdFn37997(SB);L 16a,F
B	m+0(FP),N
B	32(N),G;B	·_consts+720(SB),D;B(D)(G*1),D;A	124a,H;B	D,(G)(H*1);B	·_consts+728(SB),D;B(D)(G*1),D;A	120a,P;B	D,(G)(P*1);B	·_consts+736(SB),D;B(D)(G*1),D;A	116a,M;B	D,(G)(M*1);B	·_consts+744(SB),D;B(D)(G*1),D;B	136a,R;B	D,(G)(R*1);B	128a,D;Ah(G)(D*1),E;A	112a,I;B(I)(G*1),O;A	108a,S;B(S)(G*1),G;AI(E),E
A	l1+12(FP),W
J	W,$7;V	aw;B	120(N),D;B	128(N),S;B	128(D),D;A	80a,P;A	F,H;A	E,M;B	G,R;B	O,E;A	88a,I;B	S,F;A	92a,G;g$-24;T	D;g$24
B	m+0(FP),D
B	32(D),O;U	ax;aw:B	120(N),D;B	128(N),I;B	120(D),D;A	80a,P;A	F,H;A	E,M;B	G,R;B	O,E;B	I,F;A	92a,G;g$-24;T	D;g$24
B	m+0(FP),D
B	32(D),O;ax:K	F,F;V	ay
A	l1+12(FP),G
J	G,$7;U	az;ay:J	F,$44;V	b3
A	l1+12(FP),G
J	G,$7;az:V	b1;B	136a,G;l(O)(G*1),G;B	128a,N;AZ	G,(O)(N*1);J	G,$2;V	b0;B	D,F;A	104a,H;A	100a,M;Y	G,G;U	b4;b0:A	116a,G;B(O)(G*1),G;A	108a,N;B	G,(O)(N*1);A	120a,G;B(O)(G*1),G;A	112a,N;B	G,(O)(N*1);A	124a,G;B(O)(G*1),G;A	84a,N;X$24,N;A	G,(O)(N*1);B	D,F;A	104a,H;A	100a,M;Y	G,G;U	b4;b1:A	92a,F;J	F,$1023;AW	b2;B	D,F;A	104a,H;A	100a,M;Y	G,G;U	b4;b2:B	O,144a;A$8,N;A F,(d);A N,4a;T ·gcasmH99(SB);L 8a,F;A	92a,G;k$7,G;A$1,D;q	G,D;L	D,G;B	·_consts+752(SB),D;X	F,D;B	144a,H;Q(H)(D*1),P;L	P,P;Ak	G,P;u	DIB,(H)(D*1)
B	m+0(FP),F
A	104a,H;A	100a,M;Y	G,G;U	b4;b3:B	·_consts+168(SB),G;A	F,(O)(G*1);B	D,F;A	104a,H;A	100a,M;A$-1,G;b4:A	M,80(F);U	b7;b5:A$-1,G;U	b7;b6:B F,(d);A N,8a;T ·gcasmFwdFn14065(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	b8;A	104a,H;A	F,D;B	G,F;A	D,G;b7:A	H,80(F);A	G,F
A F,r0+24(FP)
r
b8:Y	F,F
A F,r0+24(FP)
r

TEXT ·Fn14208(SB),$160-24
c
B m+0(FP),F
L l0+8(FP),N
B l1+16(FP),G
A	80(F),D;C-80(D),H;A	H,80(F);j	G,$100000001;AH	ag
A	N,l0+8(FP)
B	G,l1+16(FP)
A	D,76a;C-44(D),N;A	N,96a;C-60(D),G;A	G,92a;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn14153(SB)
B	m+0(FP),F
J	40(F),$0;V	ae;A	76a,N;X$-76,N;A	N,88a;A$8,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn31610(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	ae;K	F,F;Z	a1;J	F,$-2;Z	a0;B	D,F;U	ag;a0:B	D,F;A$9722699,N;B F,(d);A N,8a;T ·gcasmFwdFn14149(SB)
B	m+0(FP),G
J	40(G),$0;V	ae;T Hp44(SB);U	au;a1:B	32(D),H;A	76a,N;C-4(N),P;A	P,84a;A$0,(H)(P*1);C-12(N),P;A	P,80a;B$1,(H)(P*1);C-20(N),P;A	P,116a;A$0,(H)(P*1);C-28(N),P;A	P,112a;B$12884901889,M;B	M,(H)(P*1);C-16(N),P;A	P,108a;C-12(N),M;A	M,104a;A	M,(H)(P*1);X$-28,N;A	N,100a;B	D,F;A	96a,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn31601(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	ae;K	F,F;Z	a3;J	F,$-2;Z	a2;B	D,F;U	ag;a2:B	D,F;A$9722699,N;B F,(d);A N,8a;T ·gcasmFwdFn14149(SB)
B	m+0(FP),G
J	40(G),$0;V	ae;T Hp44(SB);U	at;a3:B	32(D),H;A	84a,P;A$0,(H)(P*1);A	80a,P;B$1,(H)(P*1);A	116a,P;A$0,(H)(P*1);A	112a,P;B$12884901889,M;B	M,(H)(P*1);A	108a,P;A	104a,M;A	M,(H)(P*1);B	D,F;A	100a,N;A	92a,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn31601(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	ae;K	F,F;Z	a5;J	F,$-2;Z	a4;B	D,F;U	ag;a4:B	D,F;A$9722699,N;B F,(d);A N,8a;T ·gcasmFwdFn14149(SB)
B	m+0(FP),G
J	40(G),$0;V	ae;T Hp44(SB);U	as;a5:B	32(D),H
B	l1+16(FP),F
AN	F,F;Z	a6;BSRQ	F,M;B$-1,R;CMOVQEQ	R,M;f$-63,M;BD	M;At$63,M;C	1(M),R;A$1,G;U	aj;a6:A	76a,M;C-44(M),R;A(H)(R*1),R;K	R,R;V	a7;A	96a,N;A	N,R;A$0,(H)(R*1);C-36(M),R;A$0,(H)(R*1);C-40(M),R;A(R)(H*1),P;K	P,P;AW	ab;q$2,P;K	P,P;Z	ab;B	H,144a;X$-32,M;A(M)(H*1),N;B	D,F;Y	G,G;B F,(d);A N,8a;A G,12a;A P,16a;T Hp6(SB)
B	m+0(FP),D
A	96a,N;B	144a,H;A	76a,M;U	ab;a7:Q	Popcnt(SB),H;K	H,H;Z	a8;Y	H,H;POPCNTQ	F,H;U	a9;a8:A	R,68a;B F,(d);T ·gcasmBitsOnesCount64(SB);B 8a,F
B	m+0(FP),D
A	76a,M;A	68a,R;B	F,H
B	l1+16(FP),F
a9:SUBQ	H,F;L	R,H;B	F,G;BA$1,F;B	F,N;B$-7905747460161236406,F;B	D,P;MULQ	N;BA$3,D;Ah(D)(H*1),D;Ah-76695842(D),D;j	D,$-76695844;AK	aa;B	P,F;U	ag;aa:B	P,F;A	96a,N;A	N,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn31619(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	ae;K	F,F;V	ac;B	32(D),H;A	96a,N;A	76a,M;ab:
A	l0+8(FP),G
C	8(G),P;B(P)(H*1),R;A	G,G;A	N,E;X$-36,M;B(H)(M*1),I;B	I,(H)(P*1);B(G)(H*1),P;B(H)(E*1),I;B	I,(H)(G*1);B	P,(H)(E*1);B	R,(H)(M*1);B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn31597(SB)
B	m+0(FP),F
J	40(F),$0;V	ae;A	92a,N;B F,(d);A N,8a;T ·gcasmFwdFn31597(SB)
B	m+0(FP),F
J	40(F),$0;V	ae;A	88a,N;B F,(d);A N,8a;T ·gcasmFwdFn31597(SB)
B	m+0(FP),G
J	40(G),$0;V	ae;A	76a,F;A	F,80(G)
r
ac:J	F,$-2;Z	ad;B	D,F;U	ag;ad:B	D,F;A$9722699,N;B F,(d);A N,8a;T ·gcasmFwdFn14149(SB)
B	m+0(FP),G
J	40(G),$0;V	ae;T Hp44(SB);U	af;ae:
r
af:U	af;ag:B F,(d);T ·gcasmFwdFn14151(SB)
B	m+0(FP),G
J	40(G),$0;V	ae;T Hp44(SB);ah:Af	F,F;U	ah;ai:B	128a,E;DECQ	E
B	l1+16(FP),F
B	136a,G;A	H,R;B	M,H;B	E,M;aj:B	M,128a;A	R,72a;B	G,N;B	M,G;B	F,P;BA	G,P;DECQ	P;Ak$1,P;j	N,P;AH	ak;B	P,120a;Ah	2(N),G;B	P,H;SUBQ	N,H;BA$1,H;B	D,F;A	88a,N;B	H,P;B F,(d);A N,8a;B G,16a;B P,24a;T ·gcasmFwdFn14209(SB)
B	m+0(FP),F
J	40(F),$0;V	ae;B	32(F),D;A	76a,H;C-76(H),M;f	D,M;L(M),M;C-60(H),R;f	R,D;L(D),D;f	M,D;j	D,$76695843;AU	ag;A	92a,N;A	88a,G;A	N,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn31618(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	ae;K	F,F;V	ao;B	32(D),H
B	l1+16(FP),F
B	128a,G;B	G,M;A	72a,R;B	120a,N;ak:A	76a,E;C-60(E),I;f	H,I;L(I),I;C-44(E),O;f	O,H;L(H),H;f	I,H;j	H,$76695843;AU	an;B	N,136a;B	D,F;A	96a,N;A	92a,G;A	N,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn31618(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	ae;K	F,F;V	al;A	72a,H;AD	H;B	32(D),M;K	H,H;AJ	ai
B	l1+16(FP),F
B	M,H;U	a6;al:J	F,$-2;Z	am;B	D,F;U	ag;am:B	D,F;A$9722699,N;B F,(d);A N,8a;T ·gcasmFwdFn14149(SB)
B	m+0(FP),G
J	40(G),$0;V	ae;T Hp44(SB);U	ar;an:B	D,F;U	ag;ao:J	F,$-2;Z	ap;B	D,F;U	ag;ap:B	D,F;A$9722699,N;B F,(d);A N,8a;T ·gcasmFwdFn14149(SB)
B	m+0(FP),G
J	40(G),$0;V	ae;T Hp44(SB);aq:Af	F,F;U	aq;ar:U	ar;as:U	as;at:U	at;au:U	au

TEXT ·Fn14522(SB),$56-20
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
B	32(F),D;A$-592,H;A$23844992,P;U	a1;a0:C	4(P),M;A	44a,P;X$12,P;B	D,F
A	l0+8(FP),N
B	H,D;A	M,H;a1:A	H,40a;A	P,44a;B	·_consts+760(SB),P;X	P,H;A(H)(D*1),D;A	N,G;A	D,N;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn38006(SB);L 16a,F
B	m+0(FP),D
B	32(D),H;K	F,F;V	aj;A	40a,P;J	P,$-4;V	a0
A	l0+8(FP),N
K	N,N;V	a2;Y	G,G;U	a4;a2:A	N,G;Q(G)(H*1),G;K	G,G;V	a3;Y	G,G;U	a4;a3:t	N;B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn37997(SB);L 16a,F
B	m+0(FP),G
B	32(G),H;C	1(F),G
A	l0+8(FP),N
a4:J	G,$7;Z	a5;Y	F,F;U	al;a5:A	N,G;Q(H)(G*1),G;J	G,$35;Z	a6;Y	F,F;U	al;a6:C	1(N),G;f	H,G;s(G),G;C-48(G),D;Q	DL,P;J	P,$9;AC	a8;C-97(G),D;Q	DL,D;J	D,$5;AK	a7;C-87(G),D;U	a8;a7:C-65(G),P;Q	DIB,P;C-55(G),D;J	P,$6;A$-1,G;Al	G,D;a8:C	2(N),G;f	H,G;s(G),G;C-48(G),P;Q	DIB,M;J	M,$9;AC	aa;C-97(G),P;Q	DIB,P;J	P,$5;AK	a9;C-87(G),P;U	aa;a9:C-65(G),M;Q	R8B,M;C-55(G),P;J	M,$6;A$-1,G;Al	G,P;aa:
A	l1+12(FP),G
A	G,M;q$4,D;X	P,D;A	D,(H)(M*1);C	3(N),D;f	H,D;s(D),D;C-48(D),P;Q	DIB,M;J	M,$9;AC	ac;C-97(D),P;Q	DIB,P;J	P,$5;AK	ab;C-87(D),P;U	ac;ab:C-65(D),M;Q	R8B,M;C-55(D),P;J	M,$6;A$-1,D;Al	D,P;ac:C	4(N),D;f	H,D;s(D),D;C-48(D),M;Q	R8B,R;J	R,$9;AC	ae;C-97(D),M;Q	R8B,M;J	M,$5;AK	ad;C-87(D),M;U	ae;ad:C-65(D),R;Q	R9B,R;C-55(D),M;J	R,$6;A$-1,D;Al	D,M;ae:C	4(G),D;q$4,P;X	M,P;A	P,(H)(D*1);C	5(N),D;f	H,D;s(D),D;C-48(D),P;Q	DIB,M;J	M,$9;AC	ag;C-97(D),P;Q	DIB,P;J	P,$5;AK	af;C-87(D),P;U	ag;af:C-65(D),M;Q	R8B,M;C-55(D),P;J	M,$6;A$-1,D;Al	D,P;ag:C	6(N),D;f	H,D;s(D),D;C-48(D),N;Q	BL,M;J	M,$9;AC	ai;C-97(D),N;Q	BL,N;J	N,$5;AK	ah;C-87(D),N;U	ai;ah:C-65(D),M;Q	R8B,M;C-55(D),N;J	M,$6;A$-1,D;Al	D,N;ai:q$4,P;C(N)(P*1),D;U	ak;aj:A	44a,G;A	G,N;B(H)(N*1),N
A	l1+12(FP),P
A	P,M;B	N,(H)(M*1);X$8,G;A	G,G;A(G)(H*1),D;A	P,G;ak:X$8,G;A	D,(H)(G*1);A$1,F;al:
A F,r0+16(FP)
r

TEXT ·Fn14621(SB),$112-36
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
L l3+20(FP),H
L l4+24(FP),M
L l5+28(FP),R
A	80(F),G;A	G,76a;C-192(G),D;A	D,88a;A	D,80(F);X$-64,G;A	G,92a;A	P,N;A$64,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn14620(SB)
B	m+0(FP),F
J	40(F),$0;V	at;B	32(F),D
A	l5+28(FP),R
A	R,R;A(R)(D*1),R;K	R,R;V	a0;A$9260975,E;A$9260975,I;U	a1;a0:C	24(R),E;A(E)(D*1),E;X$20,R;A(R)(D*1),R;K	E,E;A$9260975,I;y	E,I;K	R,R;A$9260975,E;y	R,E;a1:
A	l3+20(FP),P
C-547(P),R;J	R,$42;AJ	a8;J	R,$8;AJ	a3;J	R,$4;AJ	a2;J	R,$1;AC	as;J	P,$550;Z	as;J	P,$551;Z	al;U	au;a2:J	P,$552;Z	a6;J	P,$553;Z	aq;J	R,$7;AU	a6;U	au;a3:J	R,$31;AJ	a4;J	P,$572;Z	aq;J	P,$576;Z	aq;J	P,$578;Z	aq;U	au;a4:J	R,$35;AJ	a5;C-580(P),R;J	R,$1;AC	aq;J	P,$582;Z	a6;U	au;a5:J	P,$584;V	a7;a6:A	76a,M;C-136(M),R;A	I,(D)(R*1);C-140(M),R;A	E,(D)(R*1);C-144(M),R;A	92a,E;A	E,(D)(R*1);X$-144,M
A	l0+8(FP),N
A	l2+16(FP),G
A	l4+24(FP),H
B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn14780(SB);L 32a,F
B	m+0(FP),D
J	40(D),$0;V	at;U	av;a7:J	P,$589;Z	aq;U	au;a8:J	R,$67;AJ	ak;J	R,$51;AJ	ai;J	P,$590;Z	al;C-596(P),R;J	R,$1;AK	ah
A	l0+8(FP),N
C	68(N),R;A(R)(D*1),R;C	40(R),I;A(I)(D*1),I;X$36,R;A(R)(D*1),R;K	I,I;V	a9;A	R,I;a9:A	E,84a;Q	Popcnt(SB),R;K	R,R;Z	aa;Y	R,R;POPCNTL	I,R;U	ab;aa:B	D,96a;A	I,80a;A	I,F;A F,(d);T ·gcasmBitsOnesCount32(SB);B 8a,F;B	96a,D
A	l0+8(FP),N
A	l3+20(FP),P
A	84a,E;A	80a,I;B	F,R
B	m+0(FP),F
ab:J	R,$1;Z	ac;Y	R,R;U	af;ac:BTSQ$32,I;BSFQ	I,R;J	R,$18;AC	ad;Y	R,R;U	af;ad:L	R,I;A$401407,O;AE	I,O;AF	ae;Y	R,R;U	af;ae:B	·_consts+776(SB),I;C(I)(R*4),R;A	R,R;A(R)(D*1),R;X$16,R;A(R)(D*1),R;af:K	R,R;V	ag;A$507,N;B F,(d);A N,8a;T ·gcasmFwdFn14774(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	at;B	32(G),D
A	l0+8(FP),N
A	l3+20(FP),P
A	84a,E;A	F,R;B	G,F;ag:A	76a,M;C-120(M),I;A	R,(D)(I*1);C-124(M),R;A	E,(D)(R*1);C-128(M),R;A	92a,E;A	E,(D)(R*1);X$-128,M
A	l2+16(FP),G
A	l4+24(FP),H
B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn14780(SB);L 32a,F
B	m+0(FP),D
J	40(D),$0;V	at;U	av;ah:J	P,$598;Z	al;U	au;ai:C-604(P),R;J	R,$1;AC	aq;J	P,$606;Z	aj;J	P,$614;Z	aq;U	au;aj:A	88a,M;A	M,R;A	E,(D)(R*1)
A	l0+8(FP),N
A	l2+16(FP),G
A$606,P
A	l4+24(FP),H
B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn14780(SB);L 32a,F
B	m+0(FP),D
J	40(D),$0;V	at;U	av;ak:J	R,$79;AJ	an;J	P,$622;Z	as;J	P,$623;V	am;al:A	76a,M;C-156(M),R;A	E,(D)(R*1);C-160(M),R;A	92a,E;A	E,(D)(R*1);X$-160,M
A	l0+8(FP),N
A	l2+16(FP),G
A	l4+24(FP),H
B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn14780(SB);L 32a,F
B	m+0(FP),D
J	40(D),$0;V	at;U	av;am:J	P,$626;V	au;A	76a,M;C-88(M),R;A	E,(D)(R*1);C-92(M),R;A	I,(D)(R*1);C-96(M),R;A	92a,E;A	E,(D)(R*1);X$-96,M
A	l0+8(FP),N
A	l2+16(FP),G
A$626,P
A	l4+24(FP),H
B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn14780(SB);L 32a,F
B	m+0(FP),D
J	40(D),$0;V	at;U	av;an:J	R,$103;AJ	ap;J	P,$643;Z	ao;J	R,$101;AU	aq;U	au;ao:
A	l0+8(FP),N
C	68(N),M;A(D)(M*1),M;B	·_consts+768(SB),R;X	N,R;A(R)(D*1),R;X$288,R;B(D)(R*1),R;A	76a,H;C-80(H),E;X$-80,H;ROLQ$32,R;B	R,(D)(M*1);A	92a,M;A	M,(D)(E*1);A$643,G
A	l4+24(FP),P
B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn14781(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	at;U	av;ap:J	P,$656;V	ar;aq:A	76a,M;C-176(M),R;A	92a,E;A	E,(D)(R*1);X$-176,M
A	l0+8(FP),N
A	l2+16(FP),G
A	l4+24(FP),H
B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn14780(SB);L 32a,F
B	m+0(FP),D
J	40(D),$0;V	at;U	av;ar:J	P,$658;V	au;as:A	76a,M;C-108(M),R;A	I,(D)(R*1);C-112(M),R;A	92a,E;A	E,(D)(R*1);X$-112,M
A	l0+8(FP),N
A	l2+16(FP),G
A	l4+24(FP),H
B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn14780(SB);L 32a,F
B	m+0(FP),D
J	40(D),$0;Z	av;at:Y	F,F
A F,r0+32(FP)
r
au:B	F,D;Y	F,F;av:A	76a,G;A	G,80(D)
A F,r0+32(FP)
r

TEXT ·Fn14832(SB),$72-28
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
B	32(F),D;C	4(G),H;A(D)(H*1),H;A	G,M;A(D)(M*1),M;A	H,R;n	M,H;AV$3,H;C	1(H),E;C	12(N),I;A(I)(D*1),I;C	8(N),O;A(O)(D*1),S;n	S,I;J	I,E;AF	a1;A	H,20a;A	O,52a;A	S,16a;C	8(G),E;C	12(G),I;X$4,N;q$4,S;A	80(F),F;C-16(F),O;C	8(P),W;A(W)(D*1),W;C-8(F),H;A	P,P;A	O,O;A(E)(D*1),E;A(I)(D*1),I;X(D)(N*1),S;A	W,(D)(H*1);B(D)(P*1),N;B	N,(D)(O*1);J	M,R;Z	a0;A	E,32a;A	I,28a;A	S,8a;A	H,48a;B	O,56a;C	40(G),N;C-12(F),P;A	P,44a;A(N)(D*1),N;A(H)(D*1),R;A(P)(D*1),W;A(D)(O*1),I;A	F,40a;A	20a,F;A	F,0a;A	G,36a;Y	G,G;A	G,4a;A	40a,F;A	36a,G;U	a5;a0:Y	F,F;U	a3;a1:A$-70,F;a2:
A F,r0+24(FP)
r
a3:A	16a,G;A	20a,N;C(N)(G*1),G;C	1(G),G;A	52a,H;A	G,(D)(H*1);q$4,N;C(S)(N*1),G;C(S)(N*1),H;C	8(H),H;A	H,H;A$0,(D)(H*1);C(S)(N*1),N;C	4(N),N;A	N,N;C(F)(E*1),H;n	H,I;A	I,(D)(N*1);A	G,G;A$0,(D)(G*1);Y	F,F;U	a2;a4:AD	O;X$16,S;X$8,M;AD	N;A	O,0a;A	H,4a;A	R,I;A	48a,H;B	56a,O;A	W,R;A	E,W;A	32a,E;a5:A	I,24a;A	R,12a;C	12(S),E;A	E,E;A$0,(D)(E*1);C	4(S),R;C	4(M),O;A	O,O;l(D)(O*1),O;A	R,R;A	O,(D)(R*1);C	8(S),H;C	6(M),P;A	P,P;l(D)(P*1),P;A	H,H;C	3(P),I;A	I,(D)(H*1);K	N,N;V	a8;C	36(G),I;A(I)(D*1),I;J	I,$1;V	a6;A	O,H;AA$65536,H;A	H,(D)(R*1);U	a9;a6:J	I,$2;V	a7;X$65539,P;A	P,(D)(H*1);U	a8;a7:A	O,H;U	a9;a8:A	O,H;a9:A	M,P;A(D)(P*1),P;C-1(P),R;J	R,$2;AK	ac;A	P,(D)(E*1);K	H,H;Z	aa;C(F)(P*4),R;C-20(R),R;A	R,R;A(R)(D*1),R;A	S,E;A	R,(D)(E*1);A	24a,E;U	ad;aa:J	P,$3;Z	ab;C(F)(P*4),R;C-16(R),R;A	R,R;A(R)(D*1),R;A	S,E;A	R,(D)(E*1);A	24a,E;U	ad;ab:A	S,R;A	24a,E;C-1(E),I;A	I,(D)(R*1);U	ad;ac:C-3(P),R;A	S,E;A	R,(D)(E*1);J	P,$3;AK	ah;A	24a,E;ad:K	O,O;AB	R9B;Q	R9B,R;n	R,P;K	P,P;V	ae;A	44a,P;A	48a,I;B	56a,O;A	E,R;A	W,E;A	12a,W;U	aj;ae:J	P,$3;V	af;C-1(E),R;U	ag;af:C(F)(P*4),I;C-16(I),I;A	I,I;A(D)(I*1),R;ag:J	P,$1;A	12a,P;Ac	P,W;U	ai;ah:A	24a,E;ai:A	44a,P;A	E,(D)(P*1);A	48a,O;A	W,(D)(O*1);A	O,I;B	56a,O;A	R,(D)(O*1);aj:A	4a,O;X	O,H;A	0a,O;J	O,$1;V	a4;A	32a,E;A	28a,I;A	8a,S;A	H,F;U	a3

TEXT ·Fn1503(SB),$144-24
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
L l3+20(FP),H
A	80(F),N;A	N,104a;C-80(N),D;A	D,80(F);X$-56,N;A	N,124a;Y	G,G;A	G,P;A	G,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn13253(SB)
B	m+0(FP),F
J	40(F),$0;V	a0;A	124a,N;B F,(d);A N,8a;T ·gcasmFwdFn13265(SB)
B	m+0(FP),F
J	40(F),$0;V	a0;B	32(F),D
A	l2+16(FP),H
K	H,H;Z	a1;A	H,G;U	af;a0:
r
a1:A	104a,N;C-36(N),P;A(P)(D*1),P;K	P,P;Z	a2;C-40(N),M;A	P,R;q$5,R;X(D)(M*1),R;C-32(R),M;U	a4;a2:A	124a,N;B F,(d);A N,8a;T ·gcasmFwdFn13313(SB)
B	m+0(FP),G
J	40(G),$0;V	a0;A	104a,F;A	F,80(G)
r
a3:AD	P;X$-32,M;a4:C	8(M),R;A	R,R;Q(R)(D*1),R;K	R,R;Z	ae;A	M,92a;A	P,108a;A	M,R;C	24(M),E;A	E,E;A(E)(D*1),E;A	E,96a;C	16(E),I;A	I,120a;A(D)(I*1),O;A(R)(D*1),R;A	R,68a;K	O,O;V	a5;K	R,R;Z	ae;C	8(R),O;A(D)(O*1),O;K	O,O;Z	ae;A	O,O;Q(O)(D*1),O;K	O,O;Z	ae;a5:B	·_consts+72(SB),H;A(H)(D*1),G;X$-72,N;A	N,116a;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn11547(SB);L 16a,F
B	m+0(FP),F
J	40(F),$0;V	a0;B	32(F),D;A	104a,H;C-72(H),M;A	120a,R;A(R)(D*1),R;A(M)(D*1),G;K	R,R;V	a6;A$1,N;U	a8;a6:C	32(G),M;A	96a,R;A	R,(D)(M*1);C	4(R),M;Q(M)(D*1),M;AE$6,M;AH	a7;A$6,N;U	a8;a7:A	R,M;t(D)(M*1);A$262,N;a8:C	40(G),M;A	N,(D)(M*1);A	68a,M;K	M,M;V	a9;A$1,N;U	ad;a9:X$8,M;A(M)(D*1),N;K	N,N;V	aa;A$1,N;U	ad;aa:A	N,M;Q(M)(D*1),M;K	M,M;V	ab;A$1,N;U	ad;ab:A	G,88a;A	N,64a;B F,(d);A N,8a;T ·gcasmFwdFn37997(SB);L 16a,F;A	F,84a;C	28(F),N;k$-8,N
B	m+0(FP),F
B F,(d);A N,8a;T ·gcasmFwdFn11462(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	a0;B	32(G),D;C	16(F),H;A	84a,P;A	P,(D)(H*1);C	8(F),H;B$0,(D)(H*1);A	F,H;B$94489280513,M;B	M,(D)(H*1);K	P,P;Z	ac;A	F,80a;B	D,128a;C	20(F),N;B	G,F;A	64a,G;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB);A	80a,F
B	m+0(FP),G
B	128a,D;A	84a,P;ac:C(F)(P*1),H;C	20(H),H;A	H,H;u$0,(D)(H*1);A	88a,H;C	48(H),M;A	F,(D)(M*1);B	G,F;A	H,G;A$262,N;ad:C	56(G),H;A	N,(D)(H*1);X$64,G
A	l2+16(FP),N
A	l3+20(FP),P
B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn1735(SB)
B	m+0(FP),F
J	40(F),$0;V	a0
A	l1+12(FP),N
A	116a,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn13302(SB);L 16a,F
B	m+0(FP),F
J	40(F),$0;V	a0;B	32(F),D;A	104a,N
A	l2+16(FP),H
A	108a,P;A	92a,M;ae:J	P,$1;V	a3;U	a2;af:C	4(H),M;A(D)(M*1),M;J	M,$1;V	as;C	44(H),M;Y	N,N;U	ah;ag:C	24(M),R;A	M,N;A	R,M;ah:A	M,M;A(D)(M*1),M;K	M,M;V	ag;K	N,N;Z	as;A	H,76a;U	aj;ai:A	M,N;aj:C	36(N),M;A(M)(D*1),R;K	R,R;Z	ar;A	N,100a;B	·_consts+64(SB),E;A(E)(D*1),E;C	16(R),I;A(D)(I*1),O;J	O,E;V	ak;A$1,P;U	ao;ak:K$1,O;A$0,S;y	S,O;K	O,O;Z	al;Y	P,P;U	ao;al:A	M,120a;A	E,60a;A	I,112a;C	8(R),H;A(D)(H*1),N;A	E,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn15581(SB);L 16a,F
B	m+0(FP),D
B	32(D),H;K	F,F;V	am;B	D,F
A	l2+16(FP),G
A	100a,N;A	120a,M;Y	S,S;B	H,D;Y	P,P;A	76a,H;U	ao;am:A	112a,M;A(M)(H*1),R;K	R,R;Z	an;B	D,F
A	l2+16(FP),G
A	100a,N;A	120a,M;Y	S,S;B	H,D;A$1,P;A	76a,H;U	ao;an:A	60a,R;A	R,(H)(M*1);B	D,F
A	l2+16(FP),G
A	100a,N;A	120a,M;Y	S,S;B	H,D;A$1,P;A	76a,H;ao:K	P,P;Z	ar;C	12(N),R;A(D)(R*1),R;K	R,R;Z	ar;X$40,R;A(D)(R*1),P;K	P,P;Z	ar;A(D)(M*1),M;X$12,M;A(D)(M*1),M;K	M,M;Z	ap;C	8(N),M;A(D)(M*1),D;U	aq;ap:Y	D,D;aq:A	D,72a
A	l0+8(FP),N
A	D,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn1574(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a0;B	32(D),G;A	104a,H;C-64(H),P;A$13,(G)(P*1);C-72(H),P;A	F,(G)(P*1);C-72(H),G;A	G,116a;A	72a,G;K	G,G;A$9844351,N;y	G,N;A	N,56a;B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn37997(SB);L 16a,F;A	124a,N;A	56a,G;A	F,P;A	116a,H
B	m+0(FP),F
B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn13291(SB);L 24a,F
B	m+0(FP),F
J	40(F),$0;V	a0;B	32(F),D
A	l2+16(FP),G
A	100a,N;A	76a,H;ar:C	28(N),M;A(M)(D*1),M;K	M,M;V	ai;as:X$20,H;A(H)(D*1),H;K	H,H;V	af;A	G,H;U	a1

TEXT ·Fn15126(SB),$160-28
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
A	80(F),M;A	96(F),E;A	M,H;n	E,M;J	M,$65536;AP	a7;B	32(F),E;C-16(H),I;A	I,80(F);A	G,I;C	16(N),O;C	20(N),S;A(I)(E*1),W;A$0,(E)(I*1);A(S)(E*1),S;A(O)(E*1),O;K	S,S;V	a0;Y	G,G;U	a2;a0:C	20(S),G;Q(E)(G*1),G;K$3,G;Z	a1;Y	G,G;U	a2;a1:C	8(S),G;A(G)(E*1),G;a2:A	G,D;AA	P,G;K	G,G;Z	a6;K	S,S;V	a3;Y	G,G;U	a5;a3:C	20(S),G;Q(E)(G*1),G;K$3,G;Z	a4;Y	G,G;U	a5;a4:A	S,G;A(G)(E*1),G;a5:
B	F,m+0(FP)
A	N,l0+8(FP)
A	P,l2+16(FP)
A	H,132a;B	I,136a;A	O,88a;A	S,84a;Y	M,M;Y	R,R;U	ab;a6:Y	G,G;U	a9;a7:T Hp44(SB);a8:Af	F,F;U	a8;a9:A	H,80(F);A	G,F
A F,r0+24(FP)
r
aa:n	O,G;n	R,W;A	68a,P;X	R,P
A	l0+8(FP),N
B	136a,I;A	88a,O;A	84a,S;B	F,E;A	H,M;A	D,R
B	m+0(FP),F
A	132a,H;A	W,D;A	G,W;A	P,G
A	l2+16(FP),P
ab:K	O,O;V	ac;B	F,144a;Y	F,F;A	F,64a;B	144a,F;U	ae;ac:C	20(O),I;Q(E)(I*1),I;K$3,I;Z	ad;B	136a,I;Y	I,I;A	I,64a;B	136a,I;U	ae;ad:C	12(O),I;A(E)(I*1),I;C	8(O),S;n(E)(S*1),I;A	84a,S;A	I,64a;B	136a,I;ae:A	M,108a;A	R,104a;A	W,80a;C-8(H),I;A	I,128a;C-4(H),S;C	12(N),M;J	D,$1073741824;A$1073741823,O;Aj	D,O;A	O,(E)(I*1);A	64a,O;J	O,$1073741823;A$1073741823,I;Al	I,O;J	W,O;Am	O,W;A	W,(E)(S*1);A(E)(M*1),W;A	88a,I;K	I,I;V	af;J	D,$1073741824;A$0,M;U	ah;af:C	20(I),M;Q(E)(M*1),M;K$3,M;Z	ag;J	D,$1073741824;A$0,M;U	ah;ag:A	I,M;A(E)(M*1),M;C	8(I),R;X(E)(R*1),M;J	D,$1073741824;A	104a,R;ah:A	O,72a;A	S,124a;A	G,68a;A	D,76a;SETCS	DL;C	4(W),R;C	24(W),O;Q(E)(O*1),O;Q	DL,D;A	D,100a;A(E)(R*1),R;AE$1,O;AH	ai;K	R,R;Z	ap;B	64(F),E;L	R,R;j	E,R;AC	b6;B	56(F),E;z$4,R;B(R)(E*1),O;B	8(R)(E*1),R;B	Ty2(SB),E;j	O,E;V	b5;B(R),E;C-4(H),I;X$-8,H;A	M,N;A	G,P;B	R,D;A	I,G;g$-24;T	E;g$24
B	m+0(FP),M
J	40(M),$0;V	az;B	32(M),E;A	128a,I;A(I)(E*1),I;A	88a,N;K	N,N;U	ak;ai:K	R,R;Z	b0;C	12(W),O;B	64(F),W;L	R,R;A	128a,S;A(E)(S*1),N;A(E)(O*1),E;K	P,P;AB	R12B;Q	R12B,O;k	D,O;j	W,R;AC	b4;B	56(F),W;z$4,R;B(R)(W*1),P;B	8(R)(W*1),W;B	Ty6(SB),I;j	P,I;V	b3;A	N,92a;A	O,96a;B(W),I;C-4(H),P;C-8(H),S;A	E,N;A	G,H;A	O,R;B	W,D;A	M,G;A	S,M;g$-24;T	I;g$24
B	m+0(FP),E
J	40(E),$0;V	az;B	32(E),I;A	128a,O;A(O)(I*1),O;K	F,F;Aa	R13B;Q	R13B,S;A	96a,W;K	S,W;V	aj;A	88a,N;K	N,N;B	E,M;B	I,E;A	O,I;U	ak;aj:A	92a,S;J	O,S;A$0,F;A$-2,S;y	S,F;A	88a,N;K	N,N;B	E,M;B	I,E;A	O,I;ak:A	124a,O;A(E)(O*1),O;Z	al;C	20(N),S;Q(E)(S*1),S;K$7,S;V	al;C	12(N),S;A(E)(S*1),S;C	8(N),W;A(E)(W*1),G;n	G,S;J	O,S;AK	al;C(O)(G*1),S;A	S,(E)(W*1);A	N,W;A(E)(W*1),W;X	W,S;A	S,S;u$0,(E)(S*1);al:A	F,S;AV$31,F;k	S,F;C	4(F),W;J	W,$1;AJ	am;J	F,$-4;Z	as;J	F,$-3;V	aw;A	80a,W;B	E,F;A	72a,E;J	W,E;U	an;am:J	F,$-2;Z	ay;K	F,F;V	aw;A	80a,W;B	E,F;A	72a,E;J	W,E;an:Aw	R10B;Q	R10B,E;A	W,G;A	104a,W;X	O,W;A	W,D;A	108a,W;X	I,W;A	W,H;A	76a,W;J	W,$1073741823;Aw	DIB;Q	DIB,P;K	E,P;V	at;J	S,$-3;Aa	DIB;Q	DIB,P;k	E,P;K	S,S;SETGE	R10B;Q	R10B,E;A	I,R;A	100a,I;k	I,E;AA	P,E;K	E,E;A$0,E;A$3,I;y	I,E;V	ao;J	S,$-3;V	ao;A	O,60a;A	D,120a;A	H,116a;A	R,112a;B	M,F;A$4096,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn15075(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	az;B	32(D),E;K	F,F;AP	ar;A	80a,G;A	120a,D;A	88a,N;A	116a,H
B	m+0(FP),M
A	112a,R;A	60a,O;A	76a,W;B	E,F;Y	E,E;ao:K	E,E;Z	aa;U	aq;ap:K	I,I;U	b1;aq:A	84a,G;K	G,G;U	au;ar:B	D,M;A$-4,F;as:A$2,G;U	ax;at:A	84a,G;K	G,G;au:Z	av;K	H,H;Z	av;C	20(G),N;A(F)(N*1),N;K$3,N;V	av;C	8(G),N;A(F)(N*1),P;J	P,H;AF	av;n	H,P;A	P,(F)(N*1);A	G,N;X	H,(F)(N*1);X$12,G;n	H,(F)(G*1);av:
A	l0+8(FP),N
X$32,N;A(F)(N*1),P;X	H,P;J	H,P;A$-1,R;Am	R,P;A	P,(F)(N*1);B	136a,N;A	D,(F)(N*1);B	M,F;A	132a,H;Y	G,G;U	a9;aw:A$1,G;ax:
A	l0+8(FP),D
X$28,D;A	G,(E)(D*1);A	132a,H;A	F,G;B	M,F;U	a9;ay:
A	l0+8(FP),D
X$28,D;A$81,(E)(D*1);A	132a,H;A	F,G;B	M,F;U	a9;az:Y	F,F
A F,r0+24(FP)
r
b0:K	I,I;b1:A	128a,G;A$0,(E)(G*1);A$0,(E)(S*1);Z	b2;C	20(I),G;Q(E)(G*1),G;K$7,G;V	b2;C	8(I),G;A	I,D;A(E)(D*1),D;X(E)(G*1),D;A	D,G;u$0,(E)(G*1);b2:C	28(N),D;A$1,(E)(D*1);A$-1,G;U	a9;b3:B	P,F;B	I,N;B	Ty1(SB),G;T	Tsig(SB);b4:T	Tbnd(SB);b5:B	O,F;B	E,N;B	Ty1(SB),G;T	Tsig(SB);b6:T	Tbnd(SB);Af	F,F

TEXT ·Fn15194(SB),$128-20
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
A	80(F),O;A	96(F),S;A	O,W;n	S,O;B	32(F),S;J	O,$65536;AU	a0;T Hp44(SB);U	ad;a0:C-16(W),O;A	O,80(F);K	N,N;V	a1;Y	I,I;U	aa;a1:C	56(N),D;A(D)(S*1),I;C	60(N),H;A(H)(S*1),P;J	P,I;AW	a2;C	64(N),H;A(S)(H*1),H;U	a5;a2:
B	F,m+0(FP)
A	W,116a;K	P,P;AJ	a3;A$10,R;U	a4;a3:C	362(N),M;Q(S)(M*1),M;K$8,M;A	W,M;A$256,W;A	O,R;A$2048,O;y	O,W;J	P,W;AH	a7;C	1(P),R;w$1,R;A	W,E;n	R,W;X	P,R;J	P,W;AR	E,R;A	M,W;a4:C	64(N),P;B	·_consts+784(SB),M;f	S,M;L(M),M;B	64(F),E;A(S)(P*1),I;j	E,M;AC	ac;B	56(F),E;z$4,M;B(E)(M*1),O;B	8(E)(M*1),M;B	Ty7(SB),E;j	O,E;V	ab
A	N,l0+8(FP)
A	G,l1+12(FP)
A	D,112a;A	H,108a;A	P,104a;A	R,100a;B(M),H;A	R,G;q$2,G;A	I,N;B	M,D;g$-48;T	H;g$48
B	m+0(FP),H
J	40(H),$0;V	a8;K	F,F;Z	a6;B	32(H),S;A	108a,G;A	100a,D;A	D,(S)(G*1);A	104a,G;A	F,(S)(G*1);A	112a,G;A(G)(S*1),I;A	G,D
A	l0+8(FP),N
A	116a,W
A	l1+12(FP),G
A	F,P;B	H,F;A	P,H;a5:C(H)(I*4),H;A	H,H;A	G,(S)(H*1);C	1(I),H;A	H,(S)(D*1);C	52(N),D;A	G,(S)(D*1);U	aa;a6:B	H,F
A	l0+8(FP),N
B F,(d);A N,8a;T ·gcasmFwdFn15273(SB)
B	m+0(FP),G
J	40(G),$0;V	a8;B	G,F;A	116a,W;A$-1,I;U	aa;a7:A	R,D;A	I,(S)(D*1);A$9744317,48a;A	R,52a;A$1,G;A$114,P;A$3,H;Y	M,M;A	M,R;A	M,E;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;A R,28a;A E,32a;A I,36a;A 48a,O;A O,40a;A 52a,O;A O,44a;T ·gcasmFwdFn15275(SB)
B	m+0(FP),D
J	40(D),$0;Z	a9;a8:Y	F,F
A F,r0+16(FP)
r
a9:B	D,F;A	116a,W;A$-1,I;aa:A	W,80(F);A	I,F
A F,r0+16(FP)
r
ab:B	O,F;B	E,N;B	Ty1(SB),G;T	Tsig(SB);ac:T	Tbnd(SB);ad:U	ad

TEXT ·Fn15211(SB),$128-20
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
B	32(F),D;A	80(F),O;C-32(O),S;A	S,80(F);A	G,W;A(D)(W*1),G;K	G,G;Z	a4
B	F,m+0(FP)
A	O,108a;A	G,H;Q(H)(D*1),H;J	H,$38;V	a3;C	1(G),H;Q(H)(D*1),H;J	H,$35;V	a3;C	2(G),H;Q(H)(D*1),H;C	2(G),P;J	H,$59;Z	a2
A	N,l0+8(FP)
A	S,104a;B	W,112a;J	H,$120;Z	a0;Y	G,G;U	am;a0:C	3(G),H;Q(H)(D*1),H;J	H,$59;Z	a1;X$3,G;Y	P,P;U	ag;a1:X$4,G;Y	H,H;U	a8;a2:A$1,G;Y	H,H;U	a7;a3:A$8,G;Y	P,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn15278(SB)
B	m+0(FP),D
J	40(D),$0;V	a6;B	D,F;A	108a,O;Y	G,G;U	a5;a4:Y	G,G;a5:A	O,80(F);A	G,F
A F,r0+16(FP)
r
a6:Y	F,F
A F,r0+16(FP)
r
a7:X	P,G;a8:A	G,(D)(W*1);J	H,$1114112;AU	ae;J	H,$255;AJ	aa;J	H,$31;AW	a9;A	H,G;U	a5;a9:J	H,$13;AK	ac;L	H,G;A$1,S;q	G,S;K$9728,S;Z	ac;A	H,G;U	a5;aa:C-65536(H),S;J	S,$-10240;AH	ab;A	H,G;U	a5;ab:C-57344(H),S;J	S,$8190;AF	ad;ac:C-16(O),S;A	H,(D)(S*1);A$9771462,48a;C-16(O),D;A	D,52a;A$1,G;A$9,P;Y	M,M;A	M,R;A	M,E;A	H,I;A$3,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;A R,28a;A E,32a;A I,36a;A 48a,O;A O,40a;A 52a,O;A O,44a;T ·gcasmFwdFn15275(SB)
B	m+0(FP),D
J	40(D),$0;V	a6;B	D,F;A	108a,O;Y	G,G;U	a5;ad:A	H,G;U	a5;ae:A	S,O;A	H,(D)(O*1);A$9732034,48a;A	S,52a;A$1,G;A$9,P;Y	M,M;A	M,R;A	M,E;A	H,I;A$3,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;A R,28a;A E,32a;A I,36a;A 48a,O;A O,40a;A 52a,O;A O,44a;T ·gcasmFwdFn15275(SB)
B	m+0(FP),D
J	40(D),$0;V	a6;B	D,F;A	108a,O;Y	G,G;U	a5;af:A	R,S;A	P,G;A	H,P;A	M,H;ag:C-48(H),M;Q	R8B,M;Q	SIB,R;J	M,$9;AK	ah;q$4,P;C(P)(R*1),H;C-48(H),H;U	aj;ah:C-97(H),M;Q	R8B,M;J	M,$5;AK	ai;q$4,P;C(R)(P*1),H;C-87(H),H;U	aj;ai:X$-65,H;Q	SIB,H;J	H,$5;AK	ak;q$4,P;C(R)(P*1),H;C-55(H),H;aj:C	1(G),P;A	P,M;Q(M)(D*1),M;J	H,$1114112;A	S,R;A$1114112,S;Ad	S,H;J	M,$59;V	af;X$2,G;A	R,S;U	a8;ak:A	G,100a;A$6,G;Y	P,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn15278(SB)
B	m+0(FP),F
J	40(F),$0;V	a6;B	32(F),D
A	l0+8(FP),N
A	108a,O;A	104a,S;B	112a,W;Y	H,H;A	100a,G;U	a8;al:A	M,S;A	H,R;A	P,H;A	R,P;am:C-48(H),M;Q	R8B,M;J	M,$9;AK	an;X	G,G;C(G)(G*4),G;Q	SIB,H;C(G)(H*1),G;C-48(G),G;C	1(P),H;A	H,P;Q(P)(D*1),P;J	G,$1114112;A	S,M;A$1114112,S;Ad	S,G;J	P,$59;V	al;A	M,S;A	H,P;A	G,H;A$1,G;U	a7;an:A	P,96a;A$7,G;Y	P,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn15278(SB)
B	m+0(FP),F
J	40(F),$0;V	a6;B	32(F),D
A	l0+8(FP),N
A	108a,O;A	104a,S;B	112a,W;Y	G,G;A	96a,P;Y	H,H;U	a7

TEXT ·Fn15647(SB),$80-12
c
B m+0(FP),F
TESTB	AL,(F);B F,(d);T ·gcasmFwdFn15344(SB)
B	m+0(FP),F
J	40(F),$0;V	a6;B	32(F),H;f	·_consts+8(SB),H;L(H),H;B	64(F),P;j	P,H;AC	aj;B	56(F),P;z$4,H;B(H)(P*1),M;B	8(H)(P*1),D;B	Ty4(SB),N;j	M,N;V	ai;B(D),G;A$520,N;g$-24;T	G;g$24
B	m+0(FP),G
J	40(G),$0;V	a6;K	F,F;Z	a7;A	F,52a;A	F,N;A$520,P;B	G,F;Y	G,G;B F,(d);A N,8a;A G,12a;A P,16a;T Hp6(SB)
B	m+0(FP),F
B F,(d);T ·gcasmFwdFn15095(SB);L 8a,F
B	m+0(FP),D
J	40(D),$0;V	a6;B	32(D),H;A	52a,N;C	296(N),M;A	F,(H)(M*1);K	F,F;Z	a5;A	N,M;B	M,56a;A(M)(H*1),R;K	R,R;V	a1;B	·_consts+8(SB),P;f	P,H;L(H),H;B	64(D),P;j	P,H;AC	ah;B	56(D),P;z$4,H;B(H)(P*1),F;B	8(H)(P*1),H;B	Ty4(SB),P;j	F,P;V	ag;B(H),G;B	D,F;A$128,N;B	H,D;g$-24;T	G;g$24
B	m+0(FP),G
J	40(G),$0;V	a6;B	32(G),D;B	56a,H;A	F,(D)(H*1);K	F,F;V	a0;B	G,D;A	52a,N;U	a5;a0:A	F,R;B	D,H;B	G,D;a1:B	H,64a;B	D,F;A	R,N;Y	G,G;A$128,P;B F,(d);A N,8a;A G,12a;A P,16a;T Hp6(SB);B	56a,D;B	64a,H;A(H)(D*1),D;K	D,D;Z	a2;C	108(D),P;A(H)(P*1),P;K	P,P;V	a2;A	D,P;A$10319,(H)(P*1);C	4(D),P;B$0,(H)(P*1);C	12(D),P;B$0,(H)(P*1);C	96(D),P;A$0,(H)(P*1);C	20(D),P;A$10324,(H)(P*1);C	24(D),P;B$0,(H)(P*1);C	32(D),P;B$0,(H)(P*1);C	40(D),P;A$0,(H)(P*1);C	100(D),P;A$10340,(H)(P*1);C	68(D),P;A$10336,(H)(P*1);C	64(D),P;A$0,(H)(P*1);C	60(D),P;A$10334,(H)(P*1);C	56(D),P;A$10333,(H)(P*1);C	52(D),P;A$10332,(H)(P*1);C	48(D),P;A$10331,(H)(P*1);C	44(D),P;A$10330,(H)(P*1);C	104(D),P;B$4294967296,M;B	M,(H)(P*1);C	92(D),P;A$10317,(H)(P*1);C	88(D),P;A$10317,(H)(P*1);C	84(D),P;A$10316,(H)(P*1);C	80(D),P;A$10338,(H)(P*1);C	76(D),P;A$10337,(H)(P*1);C	72(D),P;A$10349,(H)(P*1);a2:A	52a,P;C	4(P),M;A	P,(H)(M*1);B	·_consts+8(SB),M;f	M,H;L(H),H
B	m+0(FP),F
B	64(F),M;j	M,H;AC	af;B	56(F),M;z$4,H;B(H)(M*1),R;B	8(H)(M*1),D;B	Ty4(SB),N;j	R,N;V	ae;B(D),G;A$4,N;g$-24;T	G;g$24
B	m+0(FP),G
J	40(G),$0;V	a6;B	32(G),H;A	52a,N;C	48(N),P;A	F,(H)(P*1);K	F,F;V	a3;B	G,D;U	a5;a3:C	44(N),P;A$1,(H)(P*1);C	36(N),P;B$0,(H)(P*1);C	172(N),P;A$0,(H)(P*1);C	28(N),P;A$-1,(H)(P*1);C	20(N),P;B$0,(H)(P*1);B	·_consts+8(SB),P;f	P,H;L(H),H;B	64(G),P;j	P,H;AC	ad;B	56(G),P;z$4,H;B(H)(P*1),F;B	8(H)(P*1),D;B	Ty4(SB),H;j	F,H;V	ac;B(D),H;B	G,F;A$40,N;g$-24;T	H;g$24
B	m+0(FP),G
J	40(G),$0;V	a6;B	32(G),H;A	52a,N;C	64(N),P;A	F,(H)(P*1);K	F,F;V	a4;B	G,D;U	a5;a4:C	60(N),P;A$10,(H)(P*1);C	52(N),P;B$0,(H)(P*1);B	·_consts+8(SB),P;f	P,H;L(H),H;B	64(G),P;j	P,H;AC	ab;B	56(G),P;z$4,H;B(H)(P*1),F;B	8(H)(P*1),D;B	Ty4(SB),H;j	F,H;V	aa;B(D),H;B	G,F;A$40,N;g$-24;T	H;g$24
B	m+0(FP),G
J	40(G),$0;V	a6;B	32(G),D;A	52a,N;C	196(N),H;A	F,(D)(H*1);K	F,F;V	a8;B	G,D;a5:B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn15304(SB)
B	m+0(FP),G
J	40(G),$0;Z	a7;a6:Y	F,F
A F,r0+8(FP)
r
a7:Y	F,F
A F,r0+8(FP)
r
a8:C	192(N),G;A$10,(D)(G*1);C	184(N),G;B$0,(D)(G*1);C	460(N),G;A$0,(D)(G*1);C	452(N),G;B$0,(D)(G*1);C	16(N),G;A$0,(D)(G*1);C	8(N),G;B$4294967296,H;B	H,(D)(G*1);C	116(N),G;A$10314,(D)(G*1);C	112(N),G;A$10315,(D)(G*1);C	284(N),G;A$0,(D)(G*1);C	204(N),G;A$0,(D)(G*1);B	·_consts+792(SB),G;A(G)(D*1),G;C	136(N),H;A$2,(D)(H*1);C	32(N),H;A$1,(D)(H*1);C	208(N),H;A	G,(D)(H*1);C	104(N),G;A$0,(D)(G*1);C	68(N),G;A$0,(D)(G*1);C	108(N),G;A	N,(D)(G*1);J	N,$-72;Z	a9;C	72(N),G;C	80(N),H;A$0,(D)(H*1);A	G,G;B$0,(D)(G*1);a9:A	N,F
A F,r0+8(FP)
r
aa:B	H,N;B	Ty1(SB),G;T	Tsig(SB);ab:T	Tbnd(SB);ac:B	H,N;B	Ty1(SB),G;T	Tsig(SB);ad:T	Tbnd(SB);ae:B	R,F;B	Ty1(SB),G;T	Tsig(SB);af:T	Tbnd(SB);ag:B	P,N;B	Ty1(SB),G;T	Tsig(SB);ah:T	Tbnd(SB);ai:B	M,F;B	Ty1(SB),G;T	Tsig(SB);aj:T	Tbnd(SB);Af	F,F

TEXT ·Fn16239(SB),$136-20
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
A	80(F),D;A	96(F),H;A	D,P;n	H,D;J	D,$65536;AU	a0;T Hp44(SB);U	bf;a0:C-16(P),D;A	D,80(F);K	G,G;V	a1;Y	G,G;U	ap;a1:
B	F,m+0(FP)
A	N,l0+8(FP)
A	G,l1+12(FP)
A	P,116a;A	D,80a;B F,(d);T ·gcasmFwdFn15344(SB)
B	m+0(FP),F
J	40(F),$0;V	al
A	l0+8(FP),G
K	G,G;V	a4;B	32(F),H;f	·_consts+8(SB),H;L(H),H;B	64(F),P;j	P,H;AC	be;B	56(F),P;z$4,H;B(H)(P*1),M;B	8(H)(P*1),D;B	Ty4(SB),N;j	M,N;V	bd;B(D),G;A$216,N;g$-24;T	G;g$24
B	m+0(FP),G
J	40(G),$0;V	al;K	F,F;V	a2;B	G,F;A	116a,P;Y	G,G;U	ap;a2:A	F,92a;B	32(G),D;B	D,120a;A	F,N;A$216,P;B	G,F;Y	G,G;B F,(d);A N,8a;A G,12a;A P,16a;T Hp6(SB);A	92a,G;C	68(G),D;B	120a,H;B$-1,(H)(D*1)
B	m+0(FP),F
A	l1+12(FP),N
B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn16181(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	al;K	F,F;Z	a3;B	32(D),H;A	92a,G;A	G,N;U	a6;a3:B	D,F;A	92a,N;B F,(d);A N,8a;T ·gcasmFwdFn16180(SB)
B	m+0(FP),G
J	40(G),$0;V	al;B	G,F;A	116a,P;Y	G,G;U	ap;a4:
A	l1+12(FP),N
B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn16181(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	al;K	F,F;V	a5;B	D,F;A	116a,P;Y	G,G;U	ap;a5:B	32(D),H
A	l0+8(FP),G
Y	N,N;a6:A	F,100a;A	N,84a;C	212(G),P;A	P,112a;A(H)(P*1),H;A	H,56a;A	F,N;A$1,G;B	D,F;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn16240(SB)
B	m+0(FP),F
J	40(F),$0;V	al;B	32(F),M;A	112a,R;A	56a,E;A	E,(M)(R*1);A	100a,N;C	8(N),I;A(I)(M*1),I;K	I,I;V	ak;A	N,I;A(M)(I*1),I;Q(I)(M*1),I;K	I,I;V	ai;C	32(N),H;A(H)(M*1),P;A	P,I;A(I)(M*1),I;J	I,$2;AP	ah;C	12(P),I;A(I)(M*1),I;K	I,I;AP	ah;C	8(P),O;C(I)(I*4),I;q$3,I;A	80(F),S;A	96(F),W;A	S,G;n	W,S;X(M)(O*1),I;J	S,$65536;AU	a7;T Hp44(SB);U	bc;a7:A	P,76a;C-32(G),O;A	O,80(F);A	I,O;A(O)(M*1),O;A(H)(M*1),S;A	S,64a;J	O,$10;V	aa;C	4(I),O;A(O)(M*1),W;J	W,$-1;Z	ab;C	8(I),G;A(M)(G*1),G;J	G,$-1;V	ab;C	8(S),G;C(W)(W*4),W;q$3,W;X(M)(G*1),W;A	W,G;A(G)(M*1),G;J	G,$10;V	ab;C	12(W),G;A(G)(M*1),G;J	G,$6;V	ab;C	8(W),G;A(G)(M*1),G;J	G,$-1;V	ab;C	16(W),G;A(G)(M*1),G;J	G,$1;V	ab;C	20(W),G;A(G)(M*1),G;K	G,G;V	ab;C	12(I),G;A(G)(M*1),D;C-4(D),S;J	S,$9;AC	a8;A	64a,S;U	ab;a8:L	S,S;A$519,P;AE	S,P;AF	a9;A	76a,P;A	64a,S;U	ab;a9:B	·_consts+800(SB),P;C(P)(D*1),P;C-4(P),P;A	P,P;Q(P)(M*1),P;A	P,(M)(G*1);C	4(W),P;A(P)(M*1),P;A	P,(M)(O*1);A	76a,P;A	64a,S;U	ab;aa:J	O,$11;Z	ag;ab:C	12(N),O;A(O)(M*1),O;K	O,O;Z	ac;C	212(O),W;A(W)(M*1),G;J	G,$4999;AJ	ag;t	G;A	G,(M)(W*1);ac:A	H,108a;A	O,88a;C	4(I),W;A(W)(M*1),W;J	W,$-1;Z	ad;A	I,96a;C	8(S),D;C(W)(W*4),G;q$3,G;X(M)(D*1),G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn16241(SB)
B	m+0(FP),F
B	32(F),M;A	100a,N;A	108a,H;A	76a,P;A	112a,R;A	56a,E;A	96a,I;A	88a,O;A	64a,S;ad:X$8,I;A(M)(I*1),I;J	I,$-1;V	ae;K	O,O;U	af;ae:C	8(S),D;C(I)(I*4),G;q$3,G;X(M)(D*1),G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn16241(SB)
B	m+0(FP),F
B	32(F),M;A	88a,D;K	D,D;A	100a,N;A	108a,H;A	76a,P;A	112a,R;A	56a,E;A	D,O;af:Z	ag;C	212(O),I;AD(M)(I*1);ag:X$32,80(F);A	E,(M)(R*1);ah:A$0,(M)(H*1);U	aj;ai:A	80a,H;A	H,D;A$8738576,(M)(D*1);A$7,G;A$9742251,P;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn16140(SB)
B	m+0(FP),F
J	40(F),$0;V	al;B	32(F),M;A	100a,N;Y	P,P;aj:A	P,72a;C	28(N),H;A(M)(H*1),R;K	R,R;Z	az;C	20(N),E;A(M)(E*1),I;K	I,I;AW	b5;A	H,112a;A	E,108a;Y	G,G;Y	D,D;U	b9;ak:C	28(N),H;A(H)(M*1),P;K	P,P;Z	am;C	20(N),R;A(R)(M*1),E;K	E,E;AW	as;A	H,112a;A	R,108a;Y	G,G;Y	D,D;U	aw;al:Y	F,F
A F,r0+16(FP)
r
am:C	32(N),H;A(M)(H*1),H;K	H,H;Z	an;A	H,N;B F,(d);A N,8a;T ·gcasmFwdFn16141(SB)
B	m+0(FP),F
J	40(F),$0;V	al;B	32(F),M;A	100a,N;an:f	·_consts(SB),M;L(M),H;B	64(F),P;j	P,H;AC	ar;B	56(F),P;z$4,H;B(H)(P*1),M;B	8(H)(P*1),D;B	Ty0(SB),H;j	M,H;V	aq;B(D),G;g$-24;T	G;g$24
B	m+0(FP),F
J	40(F),$0;V	al;A	84a,N;K	N,N;V	ao;A	116a,P;Y	G,G;U	ap;ao:B F,(d);A N,8a;T ·gcasmFwdFn16180(SB)
B	m+0(FP),G
J	40(G),$0;V	al;B	G,F;A	116a,P;Y	G,G;ap:A	P,80(F);A	G,F
A F,r0+16(FP)
r
aq:B	M,F;B	H,N;B	Ty1(SB),G;T	Tsig(SB);ar:T	Tbnd(SB);as:f	·_consts(SB),M;L(M),H;B	64(F),M;j	M,H;AC	au;B	56(F),M;z$4,H;B(H)(M*1),R;B	8(H)(M*1),D;B	Ty0(SB),H;j	R,H;V	at;B(D),G;A	P,N;g$-24;T	G;g$24
B	m+0(FP),F
J	40(F),$0;V	al;B	32(F),M;A	100a,N;U	am;at:B	R,F;B	H,N;B	Ty1(SB),G;T	Tsig(SB);au:T	Tbnd(SB);av:A	68a,G;X$4,G;A	100a,N;A	M,R;B	H,M;A	P,D;A	112a,H;aw:A	G,68a;A	D,52a;A(M)(H*1),P;X	G,P;A	P,P;C	12(N),E;A(M)(E*1),E;A(M)(P*1),P;K	E,E;Z	ax;A	E,N;A	P,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn16146(SB)
B	m+0(FP),F
J	40(F),$0;V	al;B	32(F),H;U	ay;ax:A	P,N;B F,(d);A N,8a;T ·gcasmFwdFn16142(SB)
B	m+0(FP),F
J	40(F),$0;V	al;B	32(F),H;ay:A	52a,P;t	P;A	108a,M;A(H)(M*1),R;J	R,P;AJ	av;A	112a,R;A(H)(R*1),P;A	100a,N;B	H,M;U	as;az:C	32(N),H;A(M)(H*1),H;K	H,H;Z	b0;A	H,N;B F,(d);A N,8a;T ·gcasmFwdFn16141(SB)
B	m+0(FP),F
J	40(F),$0;V	al;B	32(F),M;A	100a,N;A	72a,P;b0:f	·_consts(SB),M;L(M),H;B	64(F),M;j	M,H;AC	b4;B	56(F),M;z$4,H;B(H)(M*1),R;B	8(H)(M*1),D;B	Ty0(SB),H;j	R,H;V	b3;B(D),G;g$-24;T	G;g$24
B	m+0(FP),F
J	40(F),$0;V	al;A	84a,N;K	N,N;Z	b1;B F,(d);A N,8a;T ·gcasmFwdFn16180(SB)
B	m+0(FP),F
J	40(F),$0;V	al;b1:A	72a,G;K	G,G;V	b2;A	116a,P;Y	G,G;U	ap;b2:
A	l1+12(FP),N
B F,(d);A N,8a;T ·gcasmFwdFn15578(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	al;B	32(G),D;A	72a,N;C	16(N),H;A	F,(D)(H*1);B	G,F;A	116a,P;A	N,G;U	ap;b3:B	R,F;B	H,N;B	Ty1(SB),G;T	Tsig(SB);b4:T	Tbnd(SB);b5:f	·_consts(SB),M;L(M),H;B	64(F),M;j	M,H;AC	b7;B	56(F),M;z$4,H;B(H)(M*1),E;B	8(H)(M*1),D;B	Ty0(SB),H;j	E,H;V	b6;B(D),G;A	R,N;g$-24;T	G;g$24
B	m+0(FP),F
J	40(F),$0;V	al;B	32(F),M;A	100a,N;A	72a,P;U	az;b6:B	E,F;B	H,N;B	Ty1(SB),G;T	Tsig(SB);b7:T	Tbnd(SB);b8:A	60a,G;X$4,G;A	100a,N;A	M,E;B	H,M;A	P,D;A	112a,H;A	72a,P;b9:A	G,60a;A	D,104a;A(M)(H*1),R;X	G,R;A	R,R;C	12(N),I;A(M)(I*1),I;A(M)(R*1),M;K	I,I;Z	ba;A	I,N;A	M,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn16146(SB)
B	m+0(FP),F
J	40(F),$0;V	al;B	32(F),H;U	bb;ba:A	M,N;B F,(d);A N,8a;T ·gcasmFwdFn16142(SB)
B	m+0(FP),F
J	40(F),$0;V	al;B	32(F),H;bb:A	104a,P;t	P;A	108a,M;A(H)(M*1),R;J	R,P;AJ	b8;A	112a,E;A(H)(E*1),R;A	100a,N;A	72a,P;B	H,M;U	b5;bc:U	bc;bd:B	M,F;B	Ty1(SB),G;T	Tsig(SB);be:T	Tbnd(SB);bf:U	bf

TEXT ·Fn16583(SB),$168-44
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
L l3+20(FP),H
L l4+24(FP),M
L l5+28(FP),R
L l6+32(FP),E
L l7+36(FP),I
TESTB	AL,(F);J	E,$65536;AF	a0;B F,(d);T ·gcasmFwdFn17928(SB)
B	m+0(FP),F
J	40(F),$0;V	a7;A$9133275,N;A$454,G;A$8804094,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn17929(SB)
B	m+0(FP),F
J	40(F),$0;V	a7;A$20,N;A$524550,G;Y	P,P;A	P,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn17930(SB)
B	m+0(FP),D
J	40(D),$0;V	a7;Y	F,F
A F,r0+40(FP)
r
a0:
A	N,l0+8(FP)
A	G,l1+12(FP)
A	P,l2+16(FP)
A	H,l3+20(FP)
A	M,l4+24(FP)
A	R,l5+28(FP)
A	E,l6+32(FP)
A	I,l7+36(FP)
C	2(E),D;K	I,I;A$0,H;y	D,H;C(H)(M*1),N;C	64(N),N;A	N,144a;A$9133275,G;A$468,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn18826(SB);L 24a,F
B	m+0(FP),D
B	32(D),H;J	40(D),$0;V	a7;K	F,F;V	a1;Y	G,G;U	a6;a1:A	F,148a;B	H,152a
A	l4+24(FP),P
K	P,P;Z	a2;A	F,N
A	l3+20(FP),G
B	D,F;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB);A	148a,F
B	m+0(FP),D
B	152a,H
A	l4+24(FP),P
a2:C(P)(F*1),O
A	l0+8(FP),N
C	284(N),S;B(S)(H*1),S;C(P)(F*1),W;C	24(W),W;A	W,W;B	S,(H)(W*1);C	276(N),S;B(S)(H*1),S;C(P)(F*1),W;C	16(W),W;A	W,W;B	S,(H)(W*1);C	268(N),S;B(S)(H*1),S;C(P)(F*1),W;C	8(W),W;A	W,W;B	S,(H)(W*1);C	260(N),S;B(S)(H*1),S;A	O,O;B	S,(H)(O*1);C	228(N),O;B(O)(H*1),O;C(P)(F*1),S;C	32(S),S;A	S,S;B	O,(H)(S*1);C	236(N),O;B(O)(H*1),O;C(P)(F*1),S;C	40(S),S;A	S,S;B	O,(H)(S*1);C	244(N),O;B(O)(H*1),O;C(P)(F*1),S;C	48(S),S;A	S,S;B	O,(H)(S*1);C	252(N),O;B(O)(H*1),O;C(P)(F*1),S;C	56(S),S;A	S,S;B	O,(H)(S*1)
A	l7+36(FP),O
K	O,O;Z	a3
A	l6+32(FP),O
A	O,S;q$8,O;A	S,W;k$65280,S;w$8,S;AA	O,S;C(F)(P*1),O;C	64(O),O;A	O,O;AZ	S,(H)(O*1)
A	l5+28(FP),G
A	W,O;AA	G,W;K	W,W;Z	a3;K	O,O;Z	a3;C(P)(F*1),N;C	66(N),N;B	D,F;A	O,P;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB);A	148a,F
B	m+0(FP),D
A	l0+8(FP),N
B	152a,H;a3:A	F,O;B(O)(H*1),O;C	7(F),S;A	S,S;B$7359009808620022883,W;At	O,W;B	D,G;B$7234303221339941222,D;At(H)(S*1),D;Ak	D,W;AN	W,W;Z	a4;B$7359007571227862387,S;At	O,S;Ak	D,S;AN	S,S;Z	a4;C	5(F),D;A	D,D;B(D)(H*1),D;B$8295756293687435629,S;At	O,S;B$8387235652276789362,W;At	D,W;Ak	W,S;AN	S,S;Z	a4;C	8(F),S;A	S,S;C	14(F),W;A	W,W;B(W)(H*1),W;B	D,P;B$7234298801751881829,D;At	O,D;B	O,M;B$2338042707385085216,O;At(H)(S*1),O;Ak	D,O;B$8387235652276789362,D;At	D,W;Ak	W,O;AN	O,O;Z	a4;B$7021244194802460011,D;At	M,D;B$7957695011080990840,O;At	P,O;Ak	D,O;AN	O,O;V	a5;a4:B	G,F;B F,(d);T ·gcasmFwdFn17928(SB)
B	m+0(FP),F
J	40(F),$0;V	a7;A$9133275,N;A$526,G;A$8804094,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn17929(SB)
B	m+0(FP),F
J	40(F),$0;V	a7;A$20,N;A$367,G;Y	P,P;A	P,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn17930(SB)
B	m+0(FP),F
J	40(F),$0;V	a7;A	148a,F
B	m+0(FP),D
Y	G,G;U	a6;a5:C	1896(N),D;A(D)(H*1),D;C	4(D),O;A(O)(H*1),O;A$0,72a;X$72,D;A	D,76a;A	O,80a
A	l1+12(FP),D
A	D,84a
A	l2+16(FP),D
A	D,88a;A$0,92a;A	144a,P;Y	H,H;A	H,M;A	H,R;A	H,E;A	H,I;A	F,D;B	G,F;A	D,G;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;A R,28a;A E,32a;A I,36a;A 72a,O;A O,40a;A 76a,O;A O,44a;A 80a,O;A O,48a;A 84a,O;A O,52a;A 88a,O;A O,56a;A 92a,O;A O,60a;T ·gcasmFwdFn16580(SB);L 64a,F
B	m+0(FP),D
J	40(D),$0;V	a7;A	F,G;A	148a,F;a6:A	G,140a;A	F,N;A	144a,G;A$9133275,P;A$528,H;B	D,F;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn18831(SB)
B	m+0(FP),D
J	40(D),$0;Z	a8;a7:Y	F,F
A F,r0+40(FP)
r
a8:A	140a,F
A F,r0+40(FP)
r

TEXT ·Fn16644(SB),$112-36
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
L l3+20(FP),H
L l4+24(FP),M
L l5+28(FP),R
A	80(F),D;A	D,96a;C-176(D),H;X$-148,D;f	32(F),D;A	H,80(F);A$1,(D);A	G,N;B F,(d);A N,8a;T ·gcasmFwdFn18080(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	a8;A	F,88a;B	32(G),D
A	l0+8(FP),H
X$4,H;A(H)(D*1),H;A	H,M;A(M)(D*1),N;X$672,H;A(H)(D*1),P;B	G,F;A$9286641,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn18405(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a8;A	F,72a;A	F,N;B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn18401(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	a8;A	F,84a;B	G,F;A	72a,N;B F,(d);A N,8a;T ·gcasmFwdFn18407(SB)
B	m+0(FP),F
J	40(F),$0;V	a8;A	84a,G;K	G,G;V	a0;B F,(d);T ·gcasmFwdFn17928(SB)
B	m+0(FP),F
J	40(F),$0;V	a8;A$9133211,N;A$190,G;A$8510561,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn17929(SB)
B	m+0(FP),F
J	40(F),$0;V	a8
A	l0+8(FP),N
A$80,G;A$786691,P;Y	H,H;A	H,M;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn16899(SB)
B	m+0(FP),D
J	40(D),$0;V	a8;Y	F,F;U	aa;a0:
A	l1+12(FP),N
B F,(d);A N,8a;T ·gcasmFwdFn18082(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	a8;K	F,F;AW	a6;B	32(G),D;A	96a,H;C-144(H),M;C-132(H),R;B$-4294967292,E;B	E,(D)(R*1);C-136(H),R;C-148(H),E;A	E,(D)(R*1);C-140(H),R;A$1,(D)(R*1);A	M,R;A$8972887,(D)(R*1);A	88a,N;K	N,N;V	a1;Y	P,P;U	a2;a1:A	F,80a;A	M,92a;B	G,F;B F,(d);A N,8a;T ·gcasmFwdFn37997(SB);L 16a,F
B	m+0(FP),G
B	32(G),D;A	88a,N;A	96a,H;A	92a,M;A	F,P;A	80a,F;a2:C-168(H),R;C-152(H),E;A$-1,(D)(E*1);C-156(H),I;A	P,(D)(I*1);C-160(H),O;A	N,(D)(O*1);C-164(H),S;A$4,(D)(S*1);A	R,R;A$8464842,(D)(R*1);A(D)(E*1),W;C-108(H),N;A	W,(D)(N*1);B(D)(O*1),W;C-116(H),N;B	W,(D)(N*1);C-168(H),W;B(W)(D*1),N;C-124(H),P;B	N,(D)(P*1);C-104(H),N;A	M,P
A	l3+20(FP),M
K	M,M;Z	a3;A	W,100a;A$-1,(D)(E*1)
A	l4+24(FP),W
A	W,(D)(I*1);A	M,(D)(O*1);A$5,(D)(S*1);A$24122142,(D)(R*1);A(D)(E*1),M;C-88(H),W;A	M,(D)(W*1);B(D)(O*1),M;C-96(H),W;B	M,(D)(W*1);A	100a,M;B(M)(D*1),W;A	N,N;B	W,(D)(N*1);C-84(H),N;U	a4;a3:A	W,M;a4:
A	l2+16(FP),W
K	W,W;Z	a5;A$-1,(D)(E*1);A	F,(D)(I*1);A	W,(D)(O*1);A$5,(D)(S*1);A$8498039,(D)(R*1);A(D)(E*1),W;C	16(N),H;A	W,(D)(H*1);B(D)(O*1),W;C	8(N),H;B	W,(D)(H*1);B(M)(D*1),W;A	N,H;B	W,(D)(H*1);X$20,N;a5:A$-1,(D)(E*1);A$6,(D)(I*1);A$24122146,(D)(O*1);A$5,(D)(S*1);A$8427316,(D)(R*1);A(D)(E*1),W;C	16(N),H;A	W,(D)(H*1);B(D)(O*1),W;C	8(N),H;B	W,(D)(H*1);B(M)(D*1),W;A	N,H;B	W,(D)(H*1);A$-1,(D)(E*1);A$7,(D)(I*1);A$24122165,(D)(O*1);A$5,(D)(S*1);A$8799992,(D)(R*1);A(D)(E*1),I;C	36(N),S;A	I,(D)(S*1);B(D)(O*1),I;C	28(N),S;B	I,(D)(S*1);B(M)(D*1),I;C	20(N),S;B	I,(D)(S*1);A$0,(D)(E*1);B$0,(D)(O*1);B$0,(D)(R*1);A(D)(E*1),R;C	56(N),E;A	R,(D)(E*1);B(D)(O*1),R;C	48(N),E;B	R,(D)(E*1);B(M)(D*1),M;C	40(N),R;B	M,(D)(R*1);A	84a,N;A	P,H;A	F,P;B	G,F
A	l5+28(FP),G
B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn18403(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a8;K	F,F;SETGT	CL;Q	CL,G;AJ	a7;A	G,68a;B	D,F;B F,(d);T ·gcasmFwdFn17928(SB)
B	m+0(FP),F
J	40(F),$0;V	a8;A$9133211,N;A$224,G;A$8510561,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn17929(SB)
B	m+0(FP),F
J	40(F),$0;V	a8
A	l0+8(FP),N
A$80,G;A$786691,P;Y	H,H;A	H,M;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn16899(SB)
B	m+0(FP),F
J	40(F),$0;V	a8;B	F,D;A	68a,G;U	a7;a6:B	G,F;B F,(d);T ·gcasmFwdFn17928(SB)
B	m+0(FP),F
J	40(F),$0;V	a8;A$9133211,N;A$197,G;A$8510561,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn17929(SB)
B	m+0(FP),F
J	40(F),$0;V	a8
A	l0+8(FP),N
A$80,G;A$786691,P;Y	H,H;A	H,M;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn16899(SB)
B	m+0(FP),F
J	40(F),$0;V	a8;B	F,D;Y	G,G;a7:A	G,76a;B	D,F;A	84a,N;B F,(d);A N,8a;T ·gcasmFwdFn18402(SB)
B	m+0(FP),G
J	40(G),$0;Z	a9;a8:Y	F,F
A F,r0+32(FP)
r
a9:B	G,D;A	76a,F;aa:A	96a,G;A	G,80(D)
A F,r0+32(FP)
r

TEXT ·Fn16796(SB),$152-28
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
L l3+20(FP),H
B	32(F),D;A	80(F),M;A	M,88a;C-16(M),R;A	R,80(F);C-4(M),R;A	R,124a;A$0,(D)(R*1);C	12(N),E;A	E,120a;A(E)(D*1),I;X$116,I;A(I)(D*1),I;X$40,I;A(I)(D*1),I;K	N,N;V	a0;Y	O,O;U	an;a0:A	N,O;A(O)(D*1),O;K	O,O;Z	a1;Y	O,O;U	an;a1:A	I,84a;C	1000(N),O;A(O)(D*1),O;K	O,O;V	a3;C	4(N),O;A(O)(D*1),O;K	O,O;V	a2;Y	O,O;U	an;a2:X$8,O;A(O)(D*1),O;K	O,O;V	a3;Y	O,O;U	an;a3:A	O,80a;B F,(d);A N,8a;T ·gcasmFwdFn16615(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	a8;B	32(G),D;K	F,F;V	a4;B	G,F
A	l1+12(FP),G
A	l0+8(FP),N
A	l3+20(FP),H
A	l2+16(FP),P
A	88a,M;A	124a,R;A	120a,E;A	84a,I;Y	O,O;U	an;a4:A	80a,M;K	M,M;V	a5;A$-1,R;U	a6;a5:A	M,R;A(R)(D*1),R;a6:K	R,R;AJ	a7;B	G,F
A	l1+12(FP),G
A	l0+8(FP),N
A	l3+20(FP),H
A	l2+16(FP),P
A	88a,M;A	124a,R;A	120a,E;A	84a,I;Y	O,O;U	an;a7:K	M,M;A$0,F;A$0,N;U	aa;a8:Y	F,F
A F,r0+24(FP)
r
a9:K	R,R;B	D,G;A	F,N;B	M,D;A	R,M;A	I,F;aa:A	F,72a;A	N,60a;V	ab;Y	D,D;U	ae;ab:K	F,F;AU	ac;Y	D,D;U	ae;ac:A	M,R;A(D)(R*1),R;J	R,F;AJ	ad;Y	D,D;U	ae;ad:C	4(M),R;A(D)(R*1),R;C(R)(F*4),R;A	R,R;A(D)(R*1),D;ae:A	D,68a;B	G,F
A	l0+8(FP),N
A	D,G;A$65537,P;Y	H,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn16617(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a8;K	F,F;Z	af;B	32(D),M;A	80a,R;K	R,R;A	60a,F;U	ai;af:A	60a,H;K	H,H;V	ah;B	D,F;B F,(d);T ·gcasmFwdFn19435(SB);L 8a,F
B	m+0(FP),G
J	40(G),$0;V	a8;B	32(G),D;K	F,F;Z	ag;C	24(F),H;A$10599,(D)(H*1);K	F,F;ag:Z	am;B	G,D;A	F,H;ah:A	H,56a;B	D,F;A	H,N;A	68a,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn19448(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	a8;K	F,F;Z	al;B	32(D),M;A	80a,R;K	R,R;A	56a,F;ai:V	aj;A$-1,E;U	ak;aj:A	R,E;A(M)(E*1),E;ak:A	72a,I;t	I;J	E,I;AJ	a9
A	l1+12(FP),G
A	l0+8(FP),N
A	l3+20(FP),H
A	l2+16(FP),P
A	124a,R;A	120a,E;A	84a,I;B	M,D;A	F,O
B	m+0(FP),F
A	88a,M;U	an;al:B	D,F;A	56a,N;B F,(d);A N,8a;T ·gcasmFwdFn19439(SB)
B	m+0(FP),F
J	40(F),$0;V	a8;B	32(F),D
A	l1+12(FP),G
A	l0+8(FP),N
A	l3+20(FP),H
A	l2+16(FP),P
A	88a,M;A	124a,R;A	120a,E;A	84a,I;Y	O,O;U	an;am:B	G,F
A	l1+12(FP),G
A	l0+8(FP),N
A	l3+20(FP),H
A	l2+16(FP),P
A	88a,M;A	124a,R;A	120a,E;A	84a,I;Y	O,O;an:K	O,O;V	ao;A$-1,S;U	ap;ao:A	O,S;A(D)(S*1),S;ap:K	S,S;AW	aq;K	O,O;A$0,W;U	at;aq:A	O,N;B F,(d);A N,8a;T ·gcasmFwdFn19439(SB)
B	m+0(FP),G
J	40(G),$0;V	a8;Y	F,F;ar:A	88a,D;A	D,80(G)
A F,r0+24(FP)
r
as:K	O,O
A	l2+16(FP),P
A	120a,E;A	H,W
A	l3+20(FP),H
at:V	au;B	F,136a;Y	F,F;A	F,76a;B	136a,F;U	ax;au:K	W,W;AU	av;B	F,128a;Y	F,F;A	F,76a;B	128a,F;U	ax;av:A	O,H;A(D)(H*1),H;J	H,W;AJ	aw
A	l3+20(FP),H
Y	H,H;A	H,76a
A	l3+20(FP),H
U	ax;aw:C	4(O),H;A(D)(H*1),H;C(H)(W*4),H;A	H,H;A(D)(H*1),H;A	H,76a
A	l3+20(FP),H
ax:AE$3,I;AH	ay;A	76a,H;C	40(H),P;A(D)(P*1),P;J	P,$256;AB	R10B;Q	R10B,E;J	P,$65277;SETLT	DIB;Q	DIB,P;k	P,E;A	E,P;A	120a,E;U	az;ay:A	76a,H;C	32(H),P;A(D)(P*1),P;J	P,$771;SETGT	DIB;Q	DIB,P;az:C	16(H),E;X$20,H;A(D)(E*1),E;A(D)(H*1),H;K	G,G;V	b0;K$258,E;AB	R9B;Q	R9B,R;AA	P,R;AE$0,R;AF	b1;A	124a,R;b0:k$132,E;k$8,H;AA	E,H;K	H,H;AB	SIB;Q	SIB,H;AA	H,P;J	G,$1;Aa	R10B;Q	R10B,E;K	E,P;V	b1;J	G,$2;Aa	DIB;Q	DIB,P;K	P,H;V	b1;C	1(W),H;J	S,H;V	as;U	aq;b1:A	O,N;B F,(d);A N,8a;T ·gcasmFwdFn19439(SB)
B	m+0(FP),F
J	40(F),$0;V	a8;B	32(F),D
A	l0+8(FP),N
C	1784(N),H;A(H)(D*1),H;X$18,H;l(H)(D*1),H;k$3,H;A	88a,M;C-4(M),R;C-8(M),E;J	H,$1;V	b2;A	R,H;A$24119624,(D)(H*1);A	E,H;A$1,(D)(H*1);U	b6;b2:J	H,$2;V	b3;A	R,H;A$24119626,(D)(H*1);A	E,H;A$1,(D)(H*1);U	b6;b3:J	H,$3;V	b4;A	R,H;A$24119624,(D)(H*1);A	E,H;A$2,(D)(H*1);U	b6;b4:C	2160(N),H;A(H)(D*1),H;K	H,H;V	b5;C	4(N),H;A(H)(D*1),H;C	400(H),I;A(I)(D*1),I;A	R,R;A	I,(D)(R*1);X$396,H;A(H)(D*1),H;A	E,R;A	H,(D)(R*1);U	b6;b5:A	R,R;A	H,(D)(R*1);C	2156(N),H;A(H)(D*1),H;A	E,R;A	H,(D)(R*1);b6:C-8(M),H;A(H)(D*1),R;K	R,R;Z	b7;A	H,116a;A	124a,R;A	120a,E;Y	G,G;Y	P,P;U	b9;b7:B	F,G;Y	F,F;U	ar;b8:X$2,G;A	I,P;b9:A(D)(R*1),I;X	G,I;A	I,I;C-12(M),O;C	4(N),S;l(D)(I*1),I;A$0,(D)(O*1);A(D)(S*1),S;C	980(S),W;A(W)(D*1),W;K	W,W;V	ba;Y	S,S;U	be;ba:X$976,S;A(S)(D*1),S;U	bc;bb:AD	W;X$40,S;bc:C	16(S),F;A	F,F;l(D)(F*1),F;J	F,I;Z	bd;J	W,$1;V	bb
B	m+0(FP),F
Y	S,S;U	be;bd:
B	m+0(FP),F
be:A	G,104a;A	P,92a;K	S,S;V	bf;Y	W,W;U	bl;bf:A	I,112a;A(D)(E*1),W;X$116,W;A(D)(W*1),W;X$40,W;A(D)(W*1),W;k$8,W;C(S)(W*1),I;C	20(I),I;A	I,I;A(I)(D*1),I;K	I,I;AU	bg;A	112a,I;Y	W,W;U	bl;bg:C(S)(W*1),W;C	24(W),W;A	W,W;A(W)(D*1),W;K	W,W;AU	bh;A	112a,I;Y	W,W;U	bl;bh:A	O,108a;A	S,64a;V	bi;K	I,I;A$1,W;U	bj;bi:A	I,100a
A	l2+16(FP),G
A	W,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn16941(SB);L 24a,F
B	m+0(FP),D
B	32(D),H;K	F,F;SETLE	R8B;Q	R8B,M;A	100a,P;K	P,P;B	D,F;A	104a,G
A	l0+8(FP),N
A	124a,R;A	120a,E;A	P,I;A	108a,O;A	64a,S;B	H,D;A	M,W;A	116a,H;A	92a,P;A	88a,M;bj:Z	bk;A	W,96a
A	l3+20(FP),G
A	I,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn16941(SB);L 24a,F
B	m+0(FP),D
B	32(D),H;K	F,F;A$0,W;A	96a,M;Ad	M,W;B	D,F;A	104a,G
A	l0+8(FP),N
A	92a,P;A	88a,M;A	124a,R;A	120a,E;A	108a,O;A	64a,S;B	H,D;A	116a,H;bk:A	112a,I;bl:J	M,$12;Z	bm;C-12(M),F;A	F,F;A	S,(D)(F*1)
B	m+0(FP),F
bm:K	W,W;V	bn
A	l1+12(FP),S
U	bp;bn:A(D)(O*1),O;X$16,O;l(D)(O*1),O
A	l1+12(FP),S
K	S,S;V	bo;k$65280,O;J	O,$256;V	bp;A	I,G;A$131076,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn16596(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a8;K	F,F;V	bq;B	32(D),H;B	D,F;A	104a,G
A	l0+8(FP),N
A	92a,P;A	88a,M;A	124a,R;A	120a,E
A	l1+12(FP),S
B	H,D;A	116a,H;U	bp;bo:l	O,O;J	O,$255;AK	bp;A	I,G;A$131076,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn16596(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a8;K	F,F;V	bq;B	32(D),H;B	D,F;A	104a,G
A	l0+8(FP),N
A	92a,P;A	88a,M;A	124a,R;A	120a,E
A	l1+12(FP),S
B	H,D;A	116a,H;bp:C	1(P),I;A(D)(H*1),O;J	O,I;AK	b8;B	F,G;Y	F,F;U	ar;bq:B	D,G;A$1,F;U	ar

TEXT ·Fn17302(SB),$104-36
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
L l3+20(FP),H
L l4+24(FP),M
A	80(F),D;A	D,76a;X$-16,D;A	D,80(F);B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn17313(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	a2;K	F,F;Z	a1
A	l4+24(FP),N
L	N,G;B	32(D),H;A$1,P;q	G,P;J	N,$3;AK	a0
A	l1+12(FP),G
K	G,G;AW	a9
A	l3+20(FP),N
A	76a,M
A	l2+16(FP),R
Y	F,F;U	ab;a0:
A	l1+12(FP),M
K	M,M;AW	a4;A	P,68a;X$-2,N;L	N,G
A	l3+20(FP),N
A	N,R;AV	G,N;A$1,E;q	G,E;A	E,52a;K	N,N;A$-1,I;A$0,O;y	O,I;J	N,$3;A$-1,S;Ac	S,O;J	N,$2;A$0,W;Ac	S,W;J	N,$1;A$0,N;Ac	S,N;A	76a,F;Y	S,S;A	S,44a
A	l2+16(FP),S
A	S,48a;A$-1,S;U	a6;a1:Y	F,F;U	a3;a2:Y	F,F
A F,r0+32(FP)
r
a3:A	76a,G;A	G,80(D)
A F,r0+32(FP)
r
a4:
A	l0+8(FP),G
X$4,G;A	M,(H)(G*1);A$1,F;U	a3;a5:A	68a,R;A	48a,S;C(S)(R*4),S
B	m+0(FP),D
A	l3+20(FP),R
A	52a,E;A	P,44a;A	S,48a;A	68a,P;A$-1,S;a6:C-1(E),D;k	R,D;A	48a,S;A	S,72a;A	F,88a;Y	F,F;A	F,84a;A$-1,S;A	88a,F;U	a8;a7:AD	M;X$4,R;AD	D;A$-1,S;A	R,72a;A	M,E;A	P,84a;A	68a,P
A	l1+12(FP),M
A	l3+20(FP),R
a8:A	E,80a;A	72a,R;A	R,P;A(H)(P*1),P;C-4(F),M;A	M,92a;A	I,(H)(M*1);A	52a,E;C(R)(E*4),E;A	E,E;A(H)(E*1),E;A	N,(H)(M*1);A$2,S;q	G,S;C(R)(S*4),S;A	S,S;A(H)(S*1),S;A	W,(H)(M*1);A$3,M;q	G,M;C(R)(M*4),M;A	M,M;A(H)(M*1),M;k	O,M;k	W,S;k	N,E;k	I,P;AA	E,P;AA	P,S;AA	S,M;K	D,D;A$-1,P;A$0,E;y	E,P;A	92a,S;A	P,(H)(S*1);k	P,M;A	84a,P;AA	M,P;A	80a,M;J	M,$1;V	a7
A	l0+8(FP),D
A	D,M;A(H)(M*1),M;A	44a,R;C(M)(R*4),M;A	M,M;A	P,(H)(M*1);C	1(R),P
A	l1+12(FP),M
J	M,P;V	a5
B	m+0(FP),D
U	a4;a9:A	G,M;U	a4;aa:A	64a,I;C(I)(P*4),R;A	N,G;A	E,N;A	76a,M;A	D,F
B	m+0(FP),D
ab:A	R,64a;A	N,E;A	R,I;Y	O,O;Y	S,S;U	ad;ac:X$8,R;A	60a,N;X$-2,N
B	m+0(FP),D
A	76a,M;A	G,O;A	I,S
A	l1+12(FP),G
A	64a,I;ad:A	O,56a;A	N,60a;A	R,W;A(H)(W*1),W;C-4(M),D;C	4(R),I;A	I,I;AA$1,O;A	56a,G;X$2,G;K	N,N;A$-1,M;A$0,N;y	N,M;A	M,(H)(D*1);A(H)(I*1),I;k	M,W;AA	W,S;J	E,O;A$-1,M;Ac	M,N;A	N,(H)(D*1);k	N,I;AA	S,I;J	P,G;V	ac
A	l0+8(FP),G
A	G,D;A(H)(D*1),D;C(D)(F*4),D;A	D,D;A	I,(H)(D*1);C	1(F),D
A	l1+12(FP),N
J	N,D;V	aa;A	N,G
B	m+0(FP),D
U	a9

TEXT ·Fn17620(SB),$136-20
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
B	32(F),D;A	80(F),H;A	H,96a;C-16(H),M;A	M,80(F);C-4(H),M;A	M,116a;A$0,(D)(M*1);A	80(F),R;A	R,92a;C-16(R),E;A	E,80(F);C-4(R),E;A	E,112a;A$0,(D)(E*1);C-4(H),I;A	I,84a;J	H,$4;Z	a3;A	I,O;A(D)(O*1),S;K	S,S;V	b3;K	N,N;V	a0;A$-1,W;U	a1;a0:A	N,W;A(D)(W*1),W;a1:B	O,120a;A	S,64a;K	W,W;AJ	a2;A$2,D;U	b2;a2:K	N,N;A$0,P;A$2,W;U	av;a3:A$1,P;a4:K	N,N;V	a5;A$-1,O;U	a6;a5:A	N,O;A(D)(O*1),O;a6:K	O,O;AJ	a7;J	H,$4;A$2,N;U	am;a7:A	P,60a;J	H,$4;A$0,O;A$2,S;U	a9;a8:A	96a,W;J	W,$4;B	D,F
A	l1+12(FP),G
A	M,N;A	60a,P;A	116a,M;A	112a,E;A	I,O;B	H,D;A	R,S;A	W,H;A	92a,R;A	84a,I;a9:A	O,80a;A	S,104a;Z	ae;A(D)(E*1),W;A	W,100a;C	2(W),G;A	G,(D)(E*1);K	N,N;V	aa;Y	D,D;U	ad;aa:K	O,O;AU	ab;Y	D,D;U	ad;ab:A	N,G;A(D)(G*1),G;J	G,O;AJ	ac;Y	D,D;U	ad;ac:C	4(N),G;A(D)(G*1),G;C(G)(O*4),G;A	G,G;A(D)(G*1),D;ad:C-4(R),G;A	D,N;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn17617(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	ap;B	32(D),H;J	F,$-1;Z	an;A	F,M;q$8,M;A	F,R;k$65280,R;w$8,R;AA	M,R;A	100a,M;A	M,M;AZ	R,(H)(M*1)
A	l0+8(FP),M
K	M,M;U	aj;ae:K	N,N;V	af;Y	D,D;U	ai;af:K	O,O;AU	ag;Y	D,D;U	ai;ag:A	N,W;A(D)(W*1),W;J	W,O;AJ	ah;Y	D,D;U	ai;ah:C	4(N),W;A(D)(W*1),W;C(W)(O*4),W;A	W,W;A(D)(W*1),D;ai:A	D,N;Y	G,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn17617(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	ap;B	32(D),H;J	F,$-1;Z	an
A	l0+8(FP),M
K	M,M;aj:A	104a,R;C(R)(F*1),R;C	2(R),R;V	ak;A$-1,E;U	al;ak:A	M,E;A(H)(E*1),E;al:A	80a,I;t	I;J	E,I;AJ	a8;J	R,$65535;AK	an;A	96a,G;J	G,$4;B	D,F
A	l1+12(FP),G
A	60a,P;A	116a,M;A	84a,I;A	R,N;B	H,D;A	96a,H;A	92a,R;am:Z	aq;A	I,E;A(D)(E*1),I;C-2(N),O;A	O,S;q$8,O;k$65280,S;w$8,S;AA	O,S;AZ	S,(D)(I*1);K	P,P;Z	aq;X	N,(D)(E*1);U	aq;an:A	60a,M;K	M,M;Z	ao;B	D,F
A	l1+12(FP),G
A	96a,H;A	116a,M;A	92a,R;A$-1,N;U	aq;ao:A	84a,M;A	M,M;B	M,120a;A(H)(M*1),N;B	D,F;A$9122469,G;A$366,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn18829(SB)
B	m+0(FP),F
J	40(F),$0;V	ap;B	32(F),G;B	120a,D;A$0,(G)(D*1)
A	l1+12(FP),G
A	96a,H;A	116a,M;A	92a,R;A$-1,N;U	aq;ap:Y	F,F
A F,r0+16(FP)
r
aq:A	R,80(F);J	N,$-1;V	ar;A$-1,G;U	at;ar:A	N,76a;A$4,N;B F,(d);A N,8a;T ·gcasmFwdFn17054(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	ap;B	32(G),D;A	116a,H;A(H)(D*1),N;K	F,F;V	as;B	G,F;A$9122469,G;A$402,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn18829(SB)
B	m+0(FP),D
J	40(D),$0;V	ap;B	D,F;A	96a,H;A$-1,G;U	at;as:A	F,68a;A	76a,P;A	F,D;B	G,F;A	N,H;A	D,N;A	H,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn17053(SB)
B	m+0(FP),F
J	40(F),$0;V	ap;A	68a,N
A	l1+12(FP),G
B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn17107(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	ap;A	F,88a;B	D,F;A	68a,N;B F,(d);A N,8a;T ·gcasmFwdFn17052(SB)
B	m+0(FP),G
J	40(G),$0;V	ap;B	G,F;A	96a,H;A	88a,G;at:A	H,80(F);A	G,F
A F,r0+16(FP)
r
au:K	R,R;B	D,F
A	l1+12(FP),G
A	R,N;A	92a,R;A	112a,E;B	120a,O;A	64a,S;A	I,P;A	M,W;B	H,D;A	96a,H;A	116a,M;A	84a,I;av:A	P,72a;A	W,108a;V	aw;Y	D,D;U	az;aw:K	P,P;AU	ax;Y	D,D;U	az;ax:A	N,G;A(D)(G*1),G;J	G,P;AJ	ay;Y	D,D;U	az;ay:C	4(N),G;A(D)(G*1),G;C(G)(P*4),G;A	G,G;A(D)(G*1),D;az:A	D,N;Y	G,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn17617(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	ap;J	F,$-1;Z	b5;B	32(D),H;A	108a,M;C(M)(F*1),M;C	2(M),M
A	l0+8(FP),R
K	R,R;V	b0;A$-1,E;U	b1;b0:A	R,E;A(E)(H*1),E;b1:A	72a,I;t	I;J	E,I;AJ	au;J	M,$65536;AH	b5;B	D,F;A	M,D;b2:A	D,N;A$9122469,G;A$331,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn18826(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	ap;B	32(D),H;B	120a,P;A	F,(H)(P*1);K	F,F;Z	b4;A	64a,P;K	P,P
A	l1+12(FP),G
A	l0+8(FP),N
A	116a,M;A	92a,R;A	112a,E;A	84a,I;B	H,D;A	F,S
B	m+0(FP),F
A	96a,H;b3:AB	R12B;X$2,S;A	S,(D)(E*1);Q	R12B,P;U	a4;b4:B	D,F
A	l1+12(FP),G
A	96a,H;A	116a,M;A	92a,R;A$-1,N;U	aq;b5:B	D,F;B F,(d);T ·gcasmFwdFn17928(SB)
B	m+0(FP),F
J	40(F),$0;V	ap;A$9122469,N;A$328,G;A$9182811,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn17929(SB)
B	m+0(FP),F
J	40(F),$0;V	ap;A$50,N;A$105,G;Y	P,P;A	P,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn17930(SB)
B	m+0(FP),F
J	40(F),$0;V	ap
A	l1+12(FP),G
A	96a,H;A	116a,M;A	92a,R;A$-1,N;U	aq

TEXT ·Fn17834(SB),$120-36
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
L l3+20(FP),H
L l4+24(FP),M
A	80(F),D;A	96(F),R;A	D,E;n	R,D;J	D,$65536;AU	a0;T Hp44(SB);U	bp;a0:
B	F,m+0(FP)
A	N,l0+8(FP)
A	G,l1+12(FP)
A	P,l2+16(FP)
A	H,l3+20(FP)
A	M,l4+24(FP)
C-32(E),D;A	D,80(F);B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn17777(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	b0;K	F,F;V	ay
A	l4+24(FP),G
K	G,G;Z	a1;Y	F,F;U	a2;a1:B	32(D),G
A	l0+8(FP),H
X$104,H;A(H)(G*1),N;B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn17281(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	b0;K	F,F;Z	ax;B	G,D;A	F,G;a2:A	G,100a;A	F,80a;B	D,F;A	G,N;B F,(d);A N,8a;T ·gcasmFwdFn17286(SB)
B	m+0(FP),F
J	40(F),$0;V	b0;A	100a,N;B F,(d);A N,8a;T ·gcasmFwdFn17288(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	b0;A	F,76a;B	G,F;A	100a,N;B F,(d);A N,8a;T ·gcasmFwdFn17288(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	b0;A	F,92a;B	G,F;A	100a,N;B F,(d);A N,8a;T ·gcasmFwdFn17288(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	b0;A	F,88a;B	G,F;A	100a,N;B F,(d);A N,8a;T ·gcasmFwdFn17288(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	b0;B	32(G),M;K	F,F;V	a3;B	G,R;B	M,E;Y	F,F;U	at;a3:A	F,84a
A	l1+12(FP),R
C	16(R),E
A	l0+8(FP),N
A	N,I;B	I,104a;A(I)(M*1),O;X$148,O;A(O)(M*1),O;A(E)(M*1),P;K	O,O;Z	a5;B	64(G),M;L	O,E;j	M,E;AC	bo;B	56(G),M;z$4,E;B(E)(M*1),O;B	8(E)(M*1),D;B	Ty2(SB),M;j	O,M;V	bn;B(D),M;B	G,F;A	76a,G;A	100a,H;g$-40;T	M;g$40
B	m+0(FP),M
J	40(M),$0;V	b0;B	32(M),R;K	F,F;V	a4;B	R,E;Y	F,F;B	M,R;U	at;a4:A	84a,F;B	M,G
A	l0+8(FP),N
B	104a,I;B	R,M;A	76a,P
A	l1+12(FP),R
a5:C	4(P),E;A(E)(M*1),E;J	E,$1;Z	a6;Y	E,E;U	a8;a6:A	P,E;A(M)(E*1),E;A(E)(M*1),E;J	E,$1;Z	a7;Y	E,E;U	a8;a7:C	12(P),E;A(E)(M*1),E;K	E,E;Aa	R10B;Q	R10B,E;a8:A(M)(I*1),O;K	E,E;Z	ag;C	148(O),E;A(M)(E*1),E;K	E,E;Z	ac
A	l2+16(FP),O
K	O,O;Z	aa;C	8(R),S;B	64(G),W;L	E,E;A(M)(S*1),P;j	W,E;AC	bm;B	56(G),M;z$4,E;B(E)(M*1),F;B	8(E)(M*1),D;B	Ty2(SB),M;j	F,M;V	bl;B(D),M;B	G,F;A	O,G;A	100a,H;g$-40;T	M;g$40
B	m+0(FP),M
J	40(M),$0;V	b0;B	32(M),R;K	F,F;V	a9;B	R,E;Y	F,F;B	M,R;U	at;a9:B	M,G
A	l0+8(FP),N
B	104a,I;B	R,M
A	l1+12(FP),R
aa:
A	l3+20(FP),E
K	E,E;Z	ar;X$12,R;A(M)(I*1),I;X$148,I;f	M,I;L(I),I;B	64(G),O;A(M)(R*1),P;j	O,I;AC	bk;B	56(G),M;z$4,I;B(I)(M*1),F;B	8(I)(M*1),D;B	Ty2(SB),M;j	F,M;V	bj;B(D),M;B	G,F;A	E,G;A	100a,H;g$-40;T	M;g$40
B	m+0(FP),M
J	40(M),$0;V	b0;B	32(M),G;K	F,F;Z	ab;B	G,M
B	m+0(FP),G
U	ar;ab:B	M,R;B	G,E;Y	F,F;U	at;ac:
A	l2+16(FP),N
K	N,N;Z	ae;C	8(R),D;A(M)(D*1),D;B	G,F;A	D,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn17312(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	b0;B	32(D),H;K	F,F;V	ad;B	D,R;B	H,E;Y	F,F;U	at;ad:B	D,G
A	l1+12(FP),R
B	H,M;ae:
A	l3+20(FP),N
K	N,N;Z	ar;C	12(R),D;A(M)(D*1),D;B	G,F;A	D,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn17312(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	b0;B	32(D),G;K	F,F;Z	af;B	G,M;B	D,G;U	ar;af:B	D,R;B	G,E;Y	F,F;U	at;ag:C	140(O),E;f	E,M;L(M),M;B	64(G),E;j	E,M;AC	bi;B	56(G),E;z$4,M;B(M)(E*1),O;B	8(M)(E*1),D;B	Ty2(SB),M;j	O,M;V	bh;B(D),M;B	G,F;A	92a,G;A	100a,H;g$-40;T	M;g$40
B	m+0(FP),M
J	40(M),$0;V	b0;K	F,F;Z	as;B	32(M),R;B	104a,E;A(E)(R*1),I;C	144(I),O;A(O)(R*1),O;K	O,O;V	ah;X$132,I;f	I,R;L(R),R;B	64(M),I;j	I,R;AC	bg;B	56(M),I;z$4,R;B(R)(I*1),F;B	8(R)(I*1),D;B	Ty2(SB),N;j	F,N;V	bf;B(D),R;B	M,F
A	l0+8(FP),N
A	88a,G;A	92a,P;A	100a,H;g$-40;T	R;g$40
B	m+0(FP),M
J	40(M),$0;V	b0;B	32(M),R;K	F,F;V	aj;B	R,E;Y	F,F;B	M,R;U	at;ah:
A	l0+8(FP),D
X$40,D;A(R)(D*1),P;B	M,F;A	88a,N;A	92a,G;A	100a,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn17360(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	b0;B	32(D),R;K	F,F;V	ai;B	R,E;Y	F,F;B	D,R;U	at;ai:B	D,M;aj:
A	l2+16(FP),G
K	G,G;Z	al
A	l1+12(FP),E
C	8(E),I;B	104a,O;A(R)(O*1),S;n$-128,S;f	R,S;L(S),S;B	64(M),W;A(R)(I*1),P;j	W,S;AC	be;B	56(M),R;z$4,S;B(S)(R*1),F;B	8(S)(R*1),D;B	Ty5(SB),N;j	F,N;V	bd;B(D),R;B	M,F
A	l0+8(FP),N
A	88a,H;A	100a,M;g$-40;T	R;g$40
B	m+0(FP),R
J	40(R),$0;V	b0;B	32(R),E;K	F,F;V	ak;Y	F,F;U	at;ak:B	R,M;B	E,R;al:
A	l3+20(FP),E
K	E,E;V	am;B	M,G;B	R,M;U	ar;am:B	104a,I;A(R)(I*1),O;C	144(O),S;A(R)(S*1),S;K	S,S;V	an;n$-128,O;f	O,R;L(R),R;B	64(M),O;j	O,R;AC	bc;B	56(M),O;z$4,R;B(R)(O*1),F;B	8(R)(O*1),D;B	Ty5(SB),N;j	F,N;V	bb;B(D),R;B	M,F
A	l0+8(FP),N
A	84a,G;A	88a,P;A	92a,H;A	100a,M;g$-40;T	R;g$40
B	m+0(FP),R
J	40(R),$0;V	b0;B	32(R),E;K	F,F;V	ap;Y	F,F;U	at;an:
A	l0+8(FP),D
X$40,D;A(R)(D*1),H;B	M,F;A	84a,N;A	88a,G;A	92a,P;A	100a,M;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn17359(SB);L 32a,F
B	m+0(FP),D
J	40(D),$0;V	b0;B	32(D),R;K	F,F;V	ao;B	R,E;Y	F,F;B	D,R;U	at;ao:B	R,E;B	D,R;ap:
A	l1+12(FP),I
X$12,I;B	104a,O;A(E)(O*1),O;n$-128,O;f	E,O;L(O),O;B	64(R),S;A(E)(I*1),P;j	S,O;AC	ba;B	56(R),E;z$4,O;B(O)(E*1),F;B	8(O)(E*1),D;B	Ty5(SB),N;j	F,N;V	b9;B(D),E;B	R,F
A	l0+8(FP),N
A	l3+20(FP),G
A	84a,H;A	100a,M;g$-40;T	E;g$40
B	m+0(FP),R
J	40(R),$0;V	b0;B	32(R),G;K	F,F;V	aq;B	G,E;Y	F,F;U	at;aq:B	G,M;B	R,G;ar:B	G,R;B	M,E;A$1,F;U	at;as:B	M,F;B F,(d);T ·gcasmFwdFn17928(SB)
B	m+0(FP),F
J	40(F),$0;V	b0;A$9127565,N;A$561,G;A$8586075,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn17929(SB)
B	m+0(FP),F
J	40(F),$0;V	b0;A$16,N;A$524291,G;Y	P,P;A	P,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn17930(SB)
B	m+0(FP),F
J	40(F),$0;V	b0;B	32(F),M;B	F,R;B	M,E;Y	F,F;at:A	F,96a;A	100a,G;K	G,G;Z	b1;C	36(G),D;A(E)(D*1),H;K	H,H;V	aw;C	24(G),D;A(E)(D*1),H;C-1(H),P;A	P,(E)(D*1);C	32(G),D;A(E)(D*1),P;C	20(G),M;A(E)(M*1),M;C(M)(H*4),H;C-4(H),H;A	H,H;A(E)(H*1),H;J	H,P;AH	b2;C	12(G),M;A(E)(M*1),I;A	P,O;n	H,P;A	I,S;n	P,I;A	I,(E)(M*1);C-1(S),M;k$15,M;AE$0,P;AH	av;AD	P;K	M,M;Z	au;AD	M;U	av;au:C	4(G),I;A(E)(I*1),S;X$320,S;A(E)(S*1),S;A	S,(E)(I*1);A$15,M;av:C	1(H),I;J	O,I;V	b4;U	b2;aw:C-1(H),G;A	G,(E)(D*1);U	b1;ax:Y	F,F;U	az;ay:B	D,F;B F,(d);T ·gcasmFwdFn17928(SB)
B	m+0(FP),F
J	40(F),$0;V	b0;A$9127565,N;A$511,G;A$8586075,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn17929(SB)
B	m+0(FP),F
J	40(F),$0;V	b0;A$16,N;A$106,G;Y	P,P;A	P,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn17930(SB)
B	m+0(FP),D
J	40(D),$0;V	b0;B	D,G;Y	F,F;az:X$32,80(G)
A F,r0+32(FP)
r
b0:Y	F,F
A F,r0+32(FP)
r
b1:B	R,F;A	80a,N;B F,(d);A N,8a;T ·gcasmFwdFn17285(SB)
B	m+0(FP),G
J	40(G),$0;V	b0;A	96a,F;U	az;b2:X$40,G;A$0,(E)(G*1);A	H,(E)(D*1);U	b1;b3:X$-2,P;b4:K	M,M;V	b5;C	4(G),M;A(E)(M*1),I;X$320,I;A(E)(I*1),I;A	I,(E)(M*1);A$15,M;U	b6;b5:AD	M;b6:K	M,M;Z	b7;AD	M;U	b8;b7:C	4(G),I;A(E)(I*1),O;X$320,O;A(E)(O*1),O;A	O,(E)(I*1);A$15,M;b8:J	P,$2;V	b3;U	b2;b9:B	Ty1(SB),G;T	Tsig(SB);ba:T	Tbnd(SB);bb:B	Ty1(SB),G;T	Tsig(SB);bc:T	Tbnd(SB);bd:B	Ty1(SB),G;T	Tsig(SB);be:T	Tbnd(SB);bf:B	Ty1(SB),G;T	Tsig(SB);bg:T	Tbnd(SB);bh:B	O,F;B	M,N;B	Ty1(SB),G;T	Tsig(SB);bi:T	Tbnd(SB);bj:B	M,N;B	Ty1(SB),G;T	Tsig(SB);bk:T	Tbnd(SB);bl:B	M,N;B	Ty1(SB),G;T	Tsig(SB);bm:T	Tbnd(SB);bn:B	O,F;B	M,N;B	Ty1(SB),G;T	Tsig(SB);bo:T	Tbnd(SB);bp:U	bp

TEXT ·Fn1846(SB),$96-28
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
L l3+20(FP),H
L l4+24(FP),M
B	32(F),D;A	80(F),R;A	R,76a;C-16(R),E;A	E,72a;A	E,80(F);A	N,I;B	I,80a;A(I)(D*1),N;A	N,O;A(O)(D*1),S;K	H,H;A$9844351,W;y	H,W;A	W,68a;J	S,$2;AF	a5;C-1(S),G;A	G,(D)(O*1);B F,(d);A N,8a;T ·gcasmFwdFn13279(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	a4;B	32(G),D;B	80a,H;A	F,(D)(H*1);C	20(F),M;A(M)(D*1),M;K	M,M;Z	a3;C	16(F),R;q$5,M;C-32(M),E;A(R)(D*1),R;AE$5,E;AF	a1;C	8(R),E;Q(E)(D*1),E;K	E,E;Z	a0;A	R,E;A(E)(D*1),E;t(D)(E*1);a0:C	32(R),E;U	a2;a1:A	R,E;a2:J	M,$32;V	aj
A	l4+24(FP),M
A	68a,W;A	F,N;B	G,F;U	a5;a3:
A	l4+24(FP),M
A	68a,W;A	F,N;B	G,F;U	a5;a4:
r
a5:A	W,G;A	M,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn13251(SB);L 24a,F;K	F,F;Z	a7
B	m+0(FP),D
B	32(D),H;A	F,P;A(P)(H*1),N;A	N,P;A(P)(H*1),M;J	M,$2;AF	a8;C-1(M),G;A	G,(H)(P*1);B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn13279(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	a4;B	32(G),D;C	20(F),M;A(M)(D*1),M;K	M,M;Z	a9;C	16(F),R;q$4,M;C-16(M),E;A	E,I;w$4,E;t	E;k$3,E;A(R)(D*1),R;K	E,E;Z	a6;q$4,E;A	R,N;U	ah;a6:A	R,N;U	aa;a7:
B	m+0(FP),F
B F,(d);T ·gcasmFwdFn11440(SB);L 8a,F
B	m+0(FP),G
J	40(G),$0;V	a4;A	F,60a;A	F,N;Y	P,P;A	P,H;B	G,F;A$8,G;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn13253(SB)
B	m+0(FP),F
J	40(F),$0;V	a4;B	32(F),D;B	80a,M;A(M)(D*1),N;A	76a,M;X$-8,M;A$13,(D)(M*1);A	72a,H;A	H,M;A	60a,R;A	R,(D)(M*1);A	68a,G
A	l4+24(FP),P
B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn13292(SB)
B	m+0(FP),F
J	40(F),$0;V	a4;B	32(F),H;B	F,D;A	60a,N;a8:A	72a,G;A	G,P
A	l1+12(FP),M
A	M,(H)(P*1);A	76a,P;X$-8,P
A	l2+16(FP),M
K	M,M;A$12,M;A$13,R;y	R,M;A	M,(H)(P*1);B	D,F;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn13302(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	a4;A	76a,F;A	F,80(D)
r
a9:A	F,64a;B	80a,M;A(M)(D*1),N;A	76a,M;X$-8,M;A$13,(D)(M*1);A	72a,H;A	H,M;A	F,(D)(M*1);B	G,F;A	68a,G
A	l4+24(FP),P
B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn13293(SB);L 24a,F
B	m+0(FP),F
J	40(F),$0;V	a4;B	32(F),H;B	F,D;A	64a,N;U	a8;aa:J	I,$48;AF	a9;ab:C	8(R),E;A	E,E;Q(E)(D*1),I;K	I,I;Z	ac;A$12,(D)(E*1);ac:C	24(R),E;A	E,E;Q(E)(D*1),I;K	I,I;Z	ad;A$12,(D)(E*1);ad:C	40(R),E;A	E,E;Q(E)(D*1),I;K	I,I;Z	ae;A$12,(D)(E*1);ae:C	56(R),E;A	E,E;Q(E)(D*1),I;K	I,I;Z	af;A$12,(D)(E*1);af:X$64,R;C(M)(N*1),E;J	R,E;V	ab;U	a9;ag:X$-16,E;ah:C	8(R),O;A	O,O;Q(O)(D*1),S;K	S,S;Z	ai;A$12,(D)(O*1);ai:X$16,R;J	E,$16;V	ag;U	aa;aj:C	8(E),I;A	I,I;Q(I)(D*1),I;K	I,I;Z	ak;A	E,I;A(I)(D*1),I;t(D)(I*1);ak:C	40(E),I;A	I,I;Q(I)(D*1),I;K	I,I;Z	al;C	32(E),I;A	I,I;A(I)(D*1),I;t(D)(I*1);al:X$64,E;C(M)(R*1),I;J	E,I;V	aj
A	l4+24(FP),M
A	68a,W;A	F,N;B	G,F;U	a5

TEXT ·Fn1988(SB),$128-20
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
A	80(F),D;A	96(F),H;A	D,M;n	H,D;J	D,$65536;AU	a0;T Hp44(SB);U	al;a0:
B	F,m+0(FP)
A	M,92a;B	32(F),D;C-16(M),H;A	H,80(F);C	8(N),R;A(R)(D*1),E;K	E,E;Z	a4;K	G,G;Z	a1;A	N,E;A(D)(E*1),E;A	E,I;A(D)(I*1),I;C	4(E),O;A(O)(D*1),O;X$8,E;A(E)(D*1),E;C	8(G),S;A	E,(D)(S*1);C	4(G),S;A	O,(D)(S*1);A	G,G;A	I,(D)(G*1);K$65280,E;Z	a1;A	I,G;t(D)(G*1);a1:
A	N,l0+8(FP)
A	R,88a;A(R)(D*1),G;C-1(G),E;A	E,(D)(R*1);A	N,I;B	I,112a;A(D)(I*1),O;J	G,$1;V	a2;A	O,N;B F,(d);A N,8a;T ·gcasmFwdFn13803(SB)
B	m+0(FP),F
J	40(F),$0;V	a5;B	32(F),D
A	l0+8(FP),H
X$4,H;A(D)(H*1),G;J	G,$16;AF	a6;A	G,P;w$2,P;A	88a,M;A(M)(D*1),M;J	M,P;AK	a6;A	H,88a;B	112a,H;A(D)(H*1),N;w$1,G;A	G,84a;A	G,D;q$4,D;A	D,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn11463(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	a5;B	32(D),G;A	88a,N;A	84a,H;A	H,(G)(N*1);B	112a,N;A	F,(G)(N*1);B	D,F;U	a6;a2:
A	P,l2+16(FP)
A	H,68a;q$4,E;C(E)(O*1),G;A	G,G;A(D)(G*1),G;A	G,60a;C(E)(O*1),P;C	4(P),P;A	P,P;A(P)(D*1),P;A	P,56a;C(E)(O*1),R;C	8(R),R;A	R,R;A(R)(D*1),R;A	R,52a;C-8(M),E;A	E,84a;A	R,(D)(E*1);X$-12,M;A	M,80a;A	P,(D)(M*1);A	H,H;B	H,104a;A	G,(D)(H*1);A	O,N;B F,(d);A N,8a;T ·gcasmFwdFn13803(SB)
B	m+0(FP),F
J	40(F),$0;V	a5;B	32(F),H;A	88a,P;A(P)(H*1),M;w$1,M;K	M,M;V	a3;B	112a,M;B	H,P;Y	R,R;A	52a,E;A	56a,D;A	60a,G;B	F,H;U	ae;a3:A	M,76a;Y	G,G;U	a8;a4:
A	G,l1+12(FP)
B	·_consts+80(SB),H;A(H)(D*1),N;A$8891695,G;Y	P,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn1920(SB)
B	m+0(FP),D
J	40(D),$0;V	a5;B	32(D),F
A	l1+12(FP),G
X$8,G;A$1,(F)(G*1);B	D,F;U	a6;a5:
r
a6:A	92a,G;A	G,80(F)
r
a7:B	H,F;A	E,M;A	R,G;B	P,H;A	88a,P;a8:A	G,64a;C(G)(G*1),R;C(G)(G*1),E;C	2(E),E;A(H)(P*1),I;AA$1,R;J	I,E;AC	ab;B	112a,I;A(H)(I*1),H;B	64(F),O
A	l2+16(FP),S
L	S,W;A	R,D;q$4,R;A	E,N;q$4,E;X	H,R;X	E,H;j	O,W;AC	ak;B	56(F),E;z$4,W;B(W)(E*1),O;B	8(W)(E*1),E;B	Ty7(SB),W;j	O,W;V	aj;A	D,100a;A	N,96a;B(E),P;A	R,N;A	H,G;B	E,D;g$-24;T	P;g$24
B	m+0(FP),H
J	40(H),$0;V	a5;K	F,F;AU	a9;A	96a,F;U	aa;a9:A	100a,F;aa:B	32(H),P;A	64a,G;A	76a,M;B	P,H;A	F,R
B	m+0(FP),F
A	88a,P;ab:B	64(F),E
A	l2+16(FP),I
L	I,O;B	112a,S;A(H)(S*1),H;j	E,O;AC	ai;B	56(F),E;z$4,O;B(O)(E*1),W;B	8(O)(E*1),D;B	Ty7(SB),N;j	W,N;V	ah;A	R,100a;q$4,R;A	R,72a;B(D),P;C(H)(R*1),G;A	68a,N;g$-24;T	P;g$24
B	m+0(FP),H
J	40(H),$0;V	a5;B	32(H),P;K	F,F;AU	ac;B	112a,M;A(P)(M*1),R;A	64a,E;q$4,E;C(E)(R*1),I;A	72a,O;C(R)(O*1),S;C(O)(R*1),W;C	8(W),W;A	W,W;A(W)(P*1),W;C(E)(R*1),F;C	8(F),F;A	F,F;A	W,(P)(F*1);C(O)(R*1),O;C	4(O),O;A	O,O;A(O)(P*1),O;C(E)(R*1),R;C	4(R),R;A	R,R;A	O,(P)(R*1);A	S,R;A(P)(R*1),R;A	I,E;A	R,(P)(E*1);A	100a,R;A	76a,E;J	R,E;AF	a7;U	ad;ac:B	112a,M;A	64a,R;ad:A	80a,D;A(D)(P*1),D;A	84a,E;A(E)(P*1),E;B	104a,I;A(I)(P*1),G;ae:q$4,R;X(P)(M*1),R;C	8(R),I;A	E,(P)(I*1);C	4(R),E;A	D,(P)(E*1);A	R,D;A	G,(P)(D*1)
A	l0+8(FP),D
X$4,D;A(P)(D*1),G;J	G,$16;AH	af;B	H,F;U	a6;af:A	G,R;w$2,R;A	88a,E;A(P)(E*1),E;J	E,R;AC	ag;B	H,F;U	a6;ag:A	D,88a;A(P)(M*1),N;w$1,G;A	G,84a;A	G,D;q$4,D;B	H,F;A	D,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn11463(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	a5;B	32(D),G;A	88a,N;A	84a,H;A	H,(G)(N*1);B	112a,N;A	F,(G)(N*1);B	D,F;U	a6;ah:B	W,F;B	Ty1(SB),G;T	Tsig(SB);ai:T	Tbnd(SB);aj:B	O,F;B	W,N;B	Ty1(SB),G;T	Tsig(SB);ak:T	Tbnd(SB);al:U	al

TEXT ·Fn19988(SB),$200-44
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
L l3+20(FP),H
L l4+24(FP),M
L l5+28(FP),R
L l6+32(FP),E
L l7+36(FP),I
B	32(F),D;A	80(F),O;A	O,152a;C-16(O),S;A	S,80(F);A	G,S;B	S,168a;A(S)(D*1),W;A	W,128a;C-4(O),G;A	G,164a;A	W,(D)(G*1);C-8(O),H;A	H,160a;A$0,(D)(H*1);C-12(O),S;A	S,156a;A$0,(D)(S*1);J	P,$1048576;A$1048576,D;Ad	D,P;J	O,$8;V	a0;B F,(d);T ·gcasmFwdFn17928(SB)
B	m+0(FP),F
J	40(F),$0;V	a8;A$9133343,N;A$140,G;A$8709878,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn17929(SB)
B	m+0(FP),F
J	40(F),$0;V	a8;A$13,N;A$786690,G;Y	P,P;A	P,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn17930(SB)
B	m+0(FP),F
J	40(F),$0;V	a8;B	32(F),D;Y	G,G;U	a3;a0:A$0,64a;B$0,68a;C-8(O),N;A	N,124a;C-4(O),G;A$24362968,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;A R,28a;A E,32a;A I,36a;A 64a,O;A O,40a;A 68a,O;A O,44a;A 72a,O;A O,48a;T ·gcasmFwdFn17078(SB);L 56a,F
B	m+0(FP),D
J	40(D),$0;V	a8;K	F,F;AW	a1;B	32(D),H;U	a2;a1:A	F,120a;B	D,F;A	124a,N;A$24362968,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn17098(SB)
B	m+0(FP),F
J	40(F),$0;V	a8;B	32(F),H;A	120a,F
B	m+0(FP),D
a2:A	F,G;B	H,D
B	m+0(FP),F
a3:K	G,G;AW	ac
A	l0+8(FP),H
A	H,H;B	H,176a;A(D)(H*1),G;K	G,G;Z	a4;A	G,140a;X$8,G;A(D)(G*1),N;B F,(d);A N,8a;T ·gcasmFwdFn17401(SB)
B	m+0(FP),F
J	40(F),$0;V	a8;B	32(F),D;A	140a,H;A	H,H;A(H)(D*1),N;A$12010,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn19451(SB)
B	m+0(FP),F
J	40(F),$0;V	a8;B	32(F),D;A	140a,H;X$12,H;A(H)(D*1),N;A$9131762,G;A$126,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn18829(SB)
B	m+0(FP),F
J	40(F),$0;V	a8;A	140a,N;A$9131762,G;A$127,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn18829(SB)
B	m+0(FP),F
J	40(F),$0;V	a8;B	32(F),D;B	176a,H;A$0,(D)(H*1);A	140a,G;a4:A	152a,N;X$-12,N;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn19986(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	a8;B	32(D),H;A	156a,P;A(P)(H*1),N;A	N,144a;K	F,F;Z	ae;C	8(N),P;A	P,156a;A(P)(H*1),N;A	164a,P;A(P)(H*1),G;A	128a,H;n	H,G;B	D,F;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn17402(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	a8;K	F,F;Z	a9;B	32(D),H;A	164a,M;A(M)(H*1),P;A	128a,G;n	G,P;K	P,P;Z	a5;B	H,184a;A	156a,M;A(M)(H*1),M;X$4,M;A(M)(H*1),N;B	D,F;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB)
B	m+0(FP),D
B	184a,H;A	164a,M;a5:A	160a,P;A(P)(H*1),R;K	R,R;V	a6;A$-1,R;U	a7;a6:A	R,R;A(R)(H*1),R;a7:K	R,R;AW	ad;Y	F,F;U	ai;a8:Y	F,F
A F,r0+40(FP)
r
a9:B	D,F;A	144a,N;A$24362904,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn17094(SB)
B	m+0(FP),F
J	40(F),$0;V	a8;B	32(F),D;aa:A	160a,H;A(D)(H*1),N;K	N,N;Z	ab;C	24(N),H;A$12273,(D)(H*1);ab:A$12275,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn19451(SB)
B	m+0(FP),F
J	40(F),$0;V	a8;B F,(d);T ·gcasmFwdFn17928(SB)
B	m+0(FP),F
J	40(F),$0;V	a8;A$9131762,N;A$210,G;A$8821417,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn17929(SB)
B	m+0(FP),F
J	40(F),$0;V	a8;A$13,N;A$524554,G;Y	P,P;A	P,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn17930(SB)
B	m+0(FP),D
J	40(D),$0;V	a8;B	D,F;Y	G,G;ac:A	152a,D;A	D,80(F);A	G,F
A F,r0+40(FP)
r
ad:B	D,F;A	144a,N;B F,(d);A N,8a;T ·gcasmFwdFn19989(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	a8;B	32(G),D;K	F,F;V	af;A	144a,N;B	D,H;B	G,D;ae:K	N,N;V	a9;B	D,F;B	H,D;U	aa;af:A	160a,H;A(H)(D*1),N;K	N,N;Z	ag;C	24(N),H;A$12273,(D)(H*1);ag:B	G,F;A$12274,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn19451(SB)
B	m+0(FP),D
J	40(D),$0;V	a8;B	32(D),N;B	176a,H;A	144a,P;A	P,(N)(H*1);C	4(P),H;A$0,(N)(H*1);A	164a,H;A(H)(N*1),H;B	168a,P;A	H,(N)(P*1);B	D,F;A$1,G;U	ac;ah:A	E,F;ai:A(H)(P*1),R;K	R,R;V	aj;Y	R,R;U	am;aj:K	F,F;AU	ak;Y	R,R;U	am;ak:A	R,E;A(H)(E*1),E;J	E,F;AJ	al;Y	R,R;U	am;al:X$4,R;A(H)(R*1),R;C(R)(F*4),R;A	R,R;A(R)(H*1),R;am:K	R,R;V	an;A$-1,E;U	ao;an:A	R,E;A(H)(E*1),E;ao:K	E,E;AW	ax;A	R,148a;A	F,136a;K	R,R;A$0,G;U	aq;ap:K	H,H;A	136a,F;A	160a,P;A	H,R;A	M,G;B	D,H
B	m+0(FP),D
A	164a,M;aq:A	G,132a;V	ar;Y	E,E;U	au;ar:K	G,G;AU	as;Y	E,E;U	au;as:A	R,E;A(H)(E*1),E;J	E,G;AJ	at;Y	E,E;U	au;at:C	4(R),E;A(H)(E*1),E;C(E)(G*4),E;A	E,E;A(H)(E*1),E;au:C	8(E),P;A	F,(H)(P*1);A	144a,P;A	P,P;A(H)(P*1),N;B	D,F;A	E,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn19448(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	a8;K	F,F;Z	a9;B	D,F;A	148a,N;A	132a,G;Y	P,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn19454(SB);L 24a,F
B	m+0(FP),F
J	40(F),$0;V	a8;B	32(F),D;A	148a,H;K	H,H;V	av;A$-1,P;U	aw;av:A	H,P;A(P)(D*1),P;aw:A	132a,M;t	M;J	P,M;AJ	ap;A	136a,F;A	160a,P;A	164a,M;B	D,H
B	m+0(FP),D
ax:A(H)(P*1),R;K	R,R;V	ay;A$-1,R;U	az;ay:A	R,R;A(H)(R*1),R;az:C	1(F),E;J	R,E;AJ	ah;U	ad

TEXT ·Fn20397(SB),$416-28
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
L l3+20(FP),H
B	32(F),D;C	240(N),M;A(M)(D*1),R;K	R,R;Z	a4;K	H,H;Z	a3;J	R,$63;AK	a3;U	a1;a0:A	I,R;A	E,H;a1:C(N)(R*1),E;C	176(E),E;A	E,E;Q(D)(E*1),E;A	P,I;Q(D)(I*1),I;Y	I,E;A	G,I;u	R10B,(D)(I*1);C-1(H),E;t	G;C	1(R),I;t	P;J	H,$1;Z	a2;J	R,$63;AF	a0;A	E,H;A	I,R;U	a3;a2:A	E,H;A	I,R;a3:A	R,(D)(M*1);K	H,H;Z	a5;J	R,$64;V	a4;A$0,(D)(M*1);a4:
A	N,l0+8(FP)
B	D,392a;A	M,388a;A	H,16a;A	H,R;k$-64,H;C	160(N),E;K	H,H;Z	a6
B	F,m+0(FP)
A	E,48a;C	160(N),I;C	128(N),O;A	O,20a;A(D)(I*1),I;U	aq;a5:A$1,F
A F,r0+24(FP)
r
a6:k$63,R;K	R,R;Z	a5;A	R,212a;A	P,216a;A	G,220a;C	232(N),I;B$0,(D)(I*1);C	224(N),I;B$0,(D)(I*1);C	216(N),I;B$0,(D)(I*1);C	208(N),I;B$0,(D)(I*1);C	200(N),I;B$0,(D)(I*1);C	192(N),I;B$0,(D)(I*1);C	184(N),I;B$0,(D)(I*1);C	176(N),I;B$0,(D)(I*1);C	128(N),I;A	80(F),O;A	O,44a;C	172(N),S;C	168(N),W;C	164(N),F;A	F,384a;C	156(N),M;C	152(N),H;C	148(N),P;C	144(N),G;C	140(N),R;A	R,380a;C	136(N),R;A	R,376a;C	132(N),R;A	I,I;A	E,E;X$176,N;X$-64,O;A	O,144a;A(D)(S*1),S;A	S,104a;A(D)(W*1),W;A	W,100a;A(D)(F*1),F;A	F,96a;A(D)(M*1),M;A	M,92a;A(D)(H*1),H;A	H,88a;A(D)(P*1),P;A	P,84a;A(D)(G*1),G;A	G,80a;A	380a,O;A(D)(O*1),O;A	O,76a;A	376a,G;A(D)(G*1),G;A	G,72a;A(D)(R*1),R;A	R,68a;A(D)(I*1),I;A	I,64a;A(D)(E*1),E;A	F,348a;A$64,F;A	F,0a;A	348a,F;U	a8;a7:X	H,N;C	1(S),F;A	72a,G;A	M,H;A	84a,P;A	W,M;A	O,R;A	E,I;A	76a,O;A	104a,S;A	100a,W;A	D,0a;A	F,E;A	96a,F;B	392a,D;a8:A	E,284a;A	N,288a;A	F,344a;A$1797285236,F;A	F,124a;A	344a,F;A	F,340a;A$857760878,F;A	F,52a;A$2036477234,F;A	F,132a;A	80a,F;A	F,56a;A	G,336a;A$1634760805,G;A	G,60a;A$22,G;A	G,120a;A	344a,F;A	336a,G;U	aa;a9:A	364a,G;A	R,124a;A	N,52a;A	P,56a;A	288a,N;A	E,R;A	H,P;A	D,H;A	368a,E;B	392a,D;aa:A	P,128a;A	124a,N;X	O,N;Y	N,S;A	60a,D;X	I,D;Y	D,E;A	132a,P;X	G,P;A	P,108a;Y	P,W;A	52a,P;X	R,P;A	P,140a;Y	P,F;A	120a,P;X$-2,P;A	P,120a;AG$16,S;X	S,M;Y	M,O;AG$12,O;X	O,N;Y	N,S;AG$16,E;A	56a,P;X	E,P;Y	P,I;AG$12,I;X	I,D;A	D,116a;Y	D,E;AG$8,E;A	E,380a;X	E,P;Y	P,I;AG$7,I;X	I,N;A	N,112a;AG$16,W;X	W,H;Y	H,G;AG$12,G;A	108a,D;X	G,D;Y	D,W;AG$8,W;A	W,376a;Y	N,W;A	376a,E;X	E,H;A	H,32a;Y	H,G;AG$16,W;AG$16,F;A	128a,E;X	F,E;Y	E,R;AG$12,R;A	140a,H;X	R,H;A	H,136a;Y	H,F;AG$8,F;X	F,E;C(E)(W*1),H;Y	H,I;Y	R,E;AG$12,I;A	I,376a;C(I)(N*1),R;Y	R,W;AG$8,W;X	W,H;Y	H,I;AG$7,I;AG$8,S;X	S,M;Y	M,O;AG$7,O;X	O,D;A	D,36a;Y	D,F;AG$16,F;X	F,P;Y	P,O;AG$12,O;A	O,372a;X	O,D;A	D,132a;Y	D,F;AG$8,F;X	F,P;Y	P,O;AG$7,O;AG$7,G;A	136a,N;X	G,N;A	N,28a;A	380a,D;Y	N,D;AG$16,D;X	D,M;Y	M,G;AG$12,G;A	G,380a;X	G,N;Y	N,D;AG$8,D;A	D,368a;X	D,M;Y	M,G;AG$7,G;A	G,364a;AG$7,E;A	116a,G;X	E,G;A	G,24a;Y	G,S;AG$16,S;A	32a,D;X	S,D;Y	D,E;AG$12,E;A	E,360a;X	E,G;A	G,60a;Y	G,S;AG$8,S;X	S,D;Y	D,E;AG$7,E;A	120a,G;J	G,$2;AK	a9;A	44a,G;C-4(G),N;A	104a,R;X	R,S;B	392a,R;A	S,(R)(N*1);C-8(G),N;A	100a,S;X	S,W;A	W,(R)(N*1);C-12(G),N;A	96a,W;X	W,F;A	F,(R)(N*1);C-16(G),N;A	S,F;A	284a,S;A	368a,W;X	S,W;A	W,(R)(N*1);C-20(G),N;A	92a,W;X	W,M;A	M,(R)(N*1);C-24(G),N;A	88a,M;X	M,D;A	D,(R)(N*1);C-28(G),D;A	84a,N;X	N,H;A	H,(R)(D*1);C-32(G),D;A	80a,H;X	H,P;A	P,(R)(D*1);C-36(G),D;A	76a,P;X	P,O;A	O,(R)(D*1);C-40(G),D;A	364a,O;A	72a,N;X	N,O;A	O,(R)(D*1);C-44(G),D;A	68a,O;X	O,E;A	E,(R)(D*1);C-48(G),D;A	64a,E;X	E,I;A	I,(R)(D*1);C-52(G),D;A	376a,I;A	112a,N;C(N)(I*1),N;C	1797285236(N),N;A	N,(R)(D*1);C-56(G),D;A	372a,N;A	36a,I;C(I)(N*1),N;C	2036477234(N),N;A	N,(R)(D*1);C-60(G),D;A	380a,N;A	28a,I;C(I)(N*1),N;C	857760878(N),N;A	N,(R)(D*1);A	144a,D;A	D,N;A	360a,I;A	24a,D;C(D)(I*1),D;C	1634760805(D),D;A	D,(R)(N*1);A	0a,D;J	D,$64;AF	ab;A$64,N;U	ac;ab:A	D,N;ac:J	D,$1;Z	ad;A	288a,I;A	F,332a;Y	F,F;A	F,308a;U	an;ad:Y	I,I;ae:C(I)(G*1),G;C-64(G),G;A	G,G;Q(R)(G*1),G;A	288a,H;X	H,I;A	I,I;Q(I)(R*1),F;Y	G,F;u	AL,(R)(I*1);af:n	N,D;K	D,D;V	a7
A	l0+8(FP),G
C	160(G),D;A(R)(D*1),N;C	1(N),H;A	H,(R)(D*1);J	N,$-1;V	ag;A	384a,D;t(R)(D*1);ag:A	212a,D;J	D,$1;Z	ah;A	16a,N;A	220a,H;A	216a,P;Y	F,F;U	al;ah:Y	F,F;ai:C(F)(G*1),G;C	176(G),G;A	G,G;Q(R)(G*1),G;A	216a,N;X	F,N;A	N,N;Q(R)(N*1),N;Y	G,N;A	220a,G;X	F,G;A	G,G;u	BL,(R)(G*1);aj:A	388a,G;A	D,(R)(G*1);U	a5;ak:A	E,N;A	M,F;al:C(H)(F*1),M;C(F)(G*1),E;C	176(E),E;A	E,E;Q(R)(E*1),E;C(P)(F*1),I;A	I,I;Q(R)(I*1),I;Y	E,I;A	M,M;u	R11B,(R)(M*1);C(F)(G*1),M;C	177(M),M;A	M,M;Q(M)(R*1),M;C(P)(F*1),E;C	1(E),E;A	E,E;Q(R)(E*1),E;Y	E,M;C(H)(F*1),E;C	1(E),E;A	E,E;u	R8B,(R)(E*1);C	2(F),M;A	N,E;k$62,N;J	N,M;V	ak;AE$0,E;AH	aj;A	M,F;U	ai;am:A	P,N;A	76a,P;A	88a,M;A	H,308a;A	80a,H;an:A	308a,H;C(H)(G*1),F;C-64(F),F;A	F,F;Q(R)(F*1),F;C(H)(I*1),P;A	P,P;Q(P)(R*1),M;Y	F,M;u	R8B,(R)(P*1);C(H)(G*1),P;C-63(P),P;A	P,P;Q(R)(P*1),P;C(H)(I*1),M;C	1(M),M;A	M,M;Q(R)(M*1),F;Y	F,P;u	DIB,(R)(M*1);X$2,H;A	N,P;k$126,N;J	N,H;V	am;AE$0,P;AF	ao;A	P,N;A	I,H;A	76a,P;A	88a,M;U	af;ao:A	P,N;A	76a,P;A	88a,M;A	H,I;A	80a,H;U	ae;ap:A	H,I;A	S,H;aq:A	H,S;w$6,H;X	I,H;J	I,H;AC	ar;A	I,W;q$6,I;As	I;U	as;ar:A	I,W;A	S,I;as:K	I,I;Z	at;A	W,356a;A	S,352a;A	H,304a;A	I,12a;A	P,224a;A	G,228a;A	80(F),M;A	M,40a;C	172(N),R;C	168(N),F;C	164(N),S;C	156(N),H;C	152(N),W;C	148(N),G;C	144(N),P;C	140(N),I;A	I,384a;C	136(N),I;X$132,N;A	O,O;A	E,E;X$-64,M;A	M,208a;A(D)(R*1),R;A	R,244a;A(D)(F*1),F;A	F,240a;A(D)(S*1),S;A	S,236a;A(D)(H*1),H;A	H,232a;A(D)(W*1),W;A	W,280a;A(D)(G*1),G;A	G,276a;A(D)(P*1),P;A	P,272a;A	384a,M;A(D)(M*1),M;A	M,268a;A(D)(I*1),I;A	I,264a;A(D)(N*1),N;A	N,260a;A(D)(O*1),O;A	O,256a;A(D)(E*1),E;A	F,328a;A	228a,F;A	F,300a;A	G,324a;A	12a,G;A	G,8a;B	D,400a;A	224a,D;A	D,296a;A	328a,F;A	324a,G;B	400a,D;U	ay;at:J	W,H;au:AC	av;Y	H,H;av:A	E,W;A	H,(D)(W*1);n	I,S;K	H,H;V	aw;C	164(N),W;t(D)(W*1);aw:X	I,G;X	I,P;K	S,S;V	ap;U	a6;ax:X	N,G;X	N,P;C	1(S),F;A	260a,N;A	W,H;A	E,R;A	264a,I;A	236a,S;A	280a,W;A	G,300a;A	D,8a;A	F,E;A	P,296a;A	240a,F;A	276a,G;B	392a,D;A	272a,P;ay:A	E,292a;A	F,320a;A$1797285236,F;A	F,164a;A$857760878,F;A	F,184a;A	320a,F;A	F,316a;A$2036477234,F;A	F,180a;A$1634760805,F;A	F,252a;A$22,F;A	F,160a;A	320a,F;U	b0;az:A	N,164a;A	E,184a;A	176a,W;A	G,180a;A	M,E;A	I,252a;A	P,M;A	O,N;A	H,I;A	F,O;A	168a,G;A	D,F;A	248a,P;A	172a,H;B	392a,D;b0:A	G,168a;A	W,176a;A	164a,D;X	M,D;Y	D,R;A	252a,G;X	O,G;Y	G,E;A	180a,W;X	I,W;A	W,148a;Y	W,F;A	184a,W;X	N,W;A	W,200a;Y	W,S;A	160a,W;X$-2,W;A	W,160a;AG$16,R;X	R,H;Y	H,M;AG$12,M;X	M,D;Y	D,R;AG$16,E;X	E,P;Y	P,O;AG$12,O;X	O,G;A	G,156a;Y	G,E;AG$8,E;A	E,384a;X	E,P;Y	P,O;AG$7,O;X	O,D;A	D,152a;AG$16,F;A	176a,W;X	F,W;Y	W,I;AG$12,I;A	148a,G;X	I,G;Y	G,F;AG$8,F;Y	F,D;X	F,W;A	W,192a;Y	W,I;AG$16,D;AG$16,S;A	168a,W;X	S,W;Y	W,N;AG$12,N;A	200a,E;X	N,E;Y	E,S;AG$8,S;X	S,W;C(W)(D*1),F;Y	F,O;Y	N,W;AG$12,O;A	O,380a;A	152a,N;X	O,N;Y	N,D;AG$8,D;X	D,F;A	F,168a;Y	O,F;AG$7,F;AG$8,R;X	R,H;Y	H,M;AG$7,M;X	M,G;A	G,196a;Y	G,S;AG$16,S;X	S,P;Y	P,M;AG$12,M;A	M,376a;X	M,G;Y	G,S;AG$8,S;X	S,P;A	P,248a;Y	M,P;AG$7,P;AG$7,I;X	I,E;A	E,188a;A	384a,M;Y	E,M;AG$16,M;X	M,H;Y	H,I;AG$12,I;A	I,384a;X	I,E;Y	E,M;AG$8,M;X	M,H;A	H,172a;Y	I,H;AG$7,H;AG$7,W;A	156a,I;X	W,I;A	I,204a;Y	I,R;AG$16,R;A	192a,O;X	R,O;Y	O,W;AG$12,W;A	W,372a;X	W,I;Y	I,R;AG$8,R;X	R,O;A	O,176a;Y	W,O;AG$7,O;A	160a,W;J	W,$2;AK	az;A	40a,G;C-4(G),N;A	244a,E;X	E,R;B	392a,I;A	R,(I)(N*1);C-8(G),N;A	240a,R;X	R,D;A	D,(I)(N*1);C-12(G),D;A	236a,N;X	N,S;A	S,(I)(D*1);C-16(G),D;A	292a,S;X	S,M;A	M,(I)(D*1);C-20(G),D;A	172a,M;A	232a,W;X	W,M;A	M,(I)(D*1);C-24(G),D;A	176a,M;A	280a,N;X	N,M;A	M,(I)(D*1);C-28(G),D;A	168a,M;A	276a,N;X	N,M;A	M,(I)(D*1);C-32(G),D;A	248a,M;A	272a,N;X	N,M;A	M,(I)(D*1);C-36(G),D;A	268a,M;X	M,P;A	P,(I)(D*1);C-40(G),D;A	264a,P;X	P,H;A	H,(I)(D*1);C-44(G),D;A	260a,H;X	H,O;A	O,(I)(D*1);C-48(G),D;A	256a,O;X	O,F;A	F,(I)(D*1);C-52(G),D;A	N,F;A	380a,N;A	152a,H;C(H)(N*1),N;C	1797285236(N),N;A	N,(I)(D*1);C-56(G),D;A	376a,N;A	196a,H;C(H)(N*1),N;C	2036477234(N),N;A	N,(I)(D*1);C-60(G),D;A	384a,N;A	188a,H;C(H)(N*1),N;C	857760878(N),N;A	N,(I)(D*1);A	208a,D;A	D,N;A	372a,H;A	204a,D;C(D)(H*1),D;C	1634760805(D),D;A	D,(I)(N*1);A	8a,D;J	D,$64;AF	b1;A$64,N;U	b2;b1:A	D,N;b2:J	D,$1;Z	b3;A	296a,H;A	F,312a;Y	F,F;A	F,4a;U	b7;b3:Y	H,H;b4:C(H)(G*1),G;C-64(G),G;A	G,G;Q(I)(G*1),G;A	296a,P;C(P)(H*1),F;A	F,F;Q(I)(F*1),F;Y	G,F;A	300a,G;X	G,H;A	H,H;u	AL,(I)(H*1);b5:n	N,D;K	D,D;V	ax;A	356a,W;A	304a,H;J	W,H
B	m+0(FP),F
A	228a,G;B	I,D
A	l0+8(FP),N
A	224a,P;A	388a,M;A	16a,R;A	48a,E;A	12a,I;A	20a,O;A	352a,S;U	au;b6:A	R,N;A	268a,M;A	240a,R;A	244a,E;A	P,4a;A	264a,P;b7:A	4a,P;A	300a,M;C(M)(P*1),F;C(P)(G*1),R;C-64(R),R;A	R,R;Q(I)(R*1),R;C(H)(P*1),E;A	E,E;Q(I)(E*1),E;Y	R,E;A	F,R;u	R10B,(I)(R*1);C(P)(G*1),R;C-63(R),R;A	R,R;Q(I)(R*1),R;C(H)(P*1),E;C	1(E),E;A	E,E;Q(I)(E*1),E;Y	E,R;C(M)(P*1),E;C	1(E),E;A	E,E;u	R9B,(I)(E*1);X$2,P;A	N,R;k$126,N;J	N,P;V	b6;AE$0,R;AF	b8;A	M,G;A	R,N;A	H,P;A	268a,M;A	240a,R;A	244a,E;U	b5;b8:A	R,N;A	268a,M;A	240a,R;A	244a,E;A	P,H;A	264a,P;U	b4

TEXT ·Fn21085(SB),$128-20
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
A	80(F),D;C-16(D),H;B	32(F),M;A	H,80(F);K	N,N;Z	a2;K	G,G;Z	a1;A	G,R;A(R)(M*1),R;K	R,R;Z	a0
B	F,m+0(FP)
A	N,l0+8(FP)
A	D,88a;A	H,84a;Y	P,P;Y	E,E;Y	I,I;Y	O,O;U	a5;a0:A$1,G;U	a3;a1:A$1,G;U	a3;a2:Y	G,G;a3:A	D,80(F);A	G,F
A F,r0+16(FP)
r
a4:A	R,G;A	S,R;a5:A	R,76a;A	O,60a;A	P,64a;A	E,68a;A	G,80a;A	I,72a;A	R,S;Q(S)(M*1),S;C-99(S),W;J	W,$12;AJ	a7;J	S,$99;Z	a6;J	S,$111;V	ab;C	1(R),G;A$8543197,N;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn37990(SB);L 16a,F
B	m+0(FP),D
B	32(D),H;K	F,F;V	a9;A	68a,M;K	M,M;V	ac;B	D,F;A	80a,G;A	88a,D
A	l0+8(FP),N
B	H,M;A	G,E;A	64a,P;A	60a,O;A	72a,I;A	84a,H;U	ab;a6:C	1(R),G;A$8667469,N;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn37990(SB);L 16a,F
B	m+0(FP),D
B	32(D),H;K	F,F;V	a9;A	72a,M;K	M,M;V	ad;B	D,F;A	80a,G;A	88a,D
A	l0+8(FP),N
B	H,M;A	68a,E;A	64a,P;A	60a,O;A	G,I;A	84a,H;U	ab;a7:J	S,$112;Z	a8;J	S,$115;V	ab;C	1(R),G;A$8552161,N;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn37990(SB);L 16a,F
B	m+0(FP),D
B	32(D),H;K	F,F;V	a9;A	60a,M;K	M,M;V	ae;B	D,F;A	80a,G;A	88a,D
A	l0+8(FP),N
B	H,M;A	68a,E;A	64a,P;A	G,O;A	72a,I;A	84a,H;U	ab;a8:C	1(R),G;A$8594314,N;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn37990(SB);L 16a,F
B	m+0(FP),D
B	32(D),H;K	F,F;Z	aa;a9:B	D,F;A	80a,G;A	88a,D
A	l0+8(FP),N
B	H,M;A	68a,E;A	64a,P;A	60a,O;A	72a,I;A	84a,H;U	ab;aa:A	64a,M;K	M,M;V	au;B	D,F;A	80a,G;A	88a,D
A	l0+8(FP),N
B	H,M;A	68a,E;A	G,P;A	60a,O;A	72a,I;A	84a,H;ab:C	20(G),R;A	R,S;A(S)(M*1),S;K	S,S;V	a4;U	af;ac:A$59,F;U	av;ad:A$48,F;U	av;ae:A$81,F;U	av;af:A	E,116a;K	I,I;Z	ao;A	P,112a;A	O,108a;C-4(D),H;A	H,104a;A$0,(M)(H*1);C-8(D),H;A	H,100a;A$0,(M)(H*1);C-4(D),G;A	I,N;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn18929(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	aw;K	F,F;V	ag;B	D,F;A	88a,D;Y	G,G;U	a3;ag:A	112a,N;K	N,N;V	ah;B	32(D),G;U	aj;ah:A	88a,G;X$-8,G;B	D,F;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn18929(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	aw;K	F,F;V	ai;B	D,F;A	88a,D;Y	G,G;U	a3;ai:B	32(D),G;aj:
A	l0+8(FP),H
A	H,P;A(P)(G*1),P;K	P,P;V	ak;Y	P,P;U	al;ak:X$4,P;A(P)(G*1),P;al:A	P,92a;X$12,H;A	H,96a;A(H)(G*1),N;B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn18028(SB)
B	m+0(FP),F
J	40(F),$0;V	aw;B	32(F),D;A	96a,H;A$0,(D)(H*1);A	104a,M;A(D)(M*1),G
A	l0+8(FP),M
C	8(M),R;K	G,G;AB	R10B;Q	R10B,E;A	E,(D)(R*1);V	am;A	M,N;A	116a,E;A	108a,O;B	D,M;A	88a,D;U	ao;am:A	100a,H;A(D)(H*1),P;A	92a,N;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn18049(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	aw;B	32(D),H;A	96a,M;A	F,(H)(M*1);K	F,F;V	an;B	D,F;A	88a,D;Y	G,G;U	a3;an:B	D,F;A	88a,D
A	l0+8(FP),N
A	116a,E;A	108a,O;B	H,M;ao:K	O,O;Z	aq;C	4(N),G;A	O,N;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn18895(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	aw;K	F,F;V	ap;B	D,F;A	88a,D;U	a2;ap:B	32(D),M;B	D,F;A	88a,D
A	l0+8(FP),N
A	116a,E;aq:K	E,E;V	ar;A$1,G;U	a3;ar:C-4(D),H;A	H,104a;A$0,(M)(H*1);C-4(D),G;A	E,N;Y	P,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn18912(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	aw;K	F,F;V	as;B	D,F;A	88a,D;U	a2;as:B	32(D),H
A	l0+8(FP),M
X$40,M;A	M,100a;A(M)(H*1),N;B	D,F;A$9118415,G;A$1191,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn18829(SB)
B	m+0(FP),F
J	40(F),$0;V	aw;B	32(F),D;A	104a,H;A(D)(H*1),N;A	N,H;Q(H)(D*1),H;K	H,H;V	at;A$9118415,G;A$1195,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn18829(SB)
B	m+0(FP),D
J	40(D),$0;V	aw;B	32(D),G;B	D,F;Y	N,N;B	G,D;at:A	100a,H;A	N,(D)(H*1);A	88a,D;A$1,G;U	a3;au:A$70,F;av:A	F,56a;B	D,F;B F,(d);T ·gcasmFwdFn17928(SB)
B	m+0(FP),F
J	40(F),$0;V	aw;A$9108725,N;A	56a,G;A$8672230,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn17929(SB)
B	m+0(FP),F
J	40(F),$0;V	aw;B	32(F),D;A	84a,H;A	H,M;A	76a,R;A	R,(D)(M*1);A$57,N;A$252,G;A$9040380,P;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn17930(SB)
B	m+0(FP),D
J	40(D),$0;Z	ax;aw:Y	F,F
A F,r0+16(FP)
r
ax:B	D,F;A	88a,D;U	a2

TEXT ·Fn21529(SB),$120-28
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
L l3+20(FP),H
L l4+24(FP),M
A	80(F),D;C-192(D),R;B	32(F),E;A	R,80(F);K	G,G;Z	a3;K	P,P;Z	a3
B	F,m+0(FP)
A	N,l0+8(FP)
A	G,l1+12(FP)
A	P,l2+16(FP)
A	H,l3+20(FP)
A	M,l4+24(FP)
A	D,56a;C-132(D),G;A	P,(E)(G*1);B F,(d);T ·gcasmFwdFn17984(SB);L 8a,F
B	m+0(FP),G
J	40(G),$0;V	a4;K	F,F;V	a0;B	G,F;A	56a,D;U	a3;a0:A	F,80a;B	32(G),D;A	56a,P;C-180(P),H;C-164(P),M;C-168(P),R;C-180(P),E;C-172(P),I;C-64(P),O;A	O,68a;C-48(P),S;A	S,100a;C-56(P),W;A	W,96a;A	O,O;B	O,104a;C-140(P),N;C-148(P),F;C-64(P),G;A	G,92a;C-156(P),G;X$-176,P;A	P,88a;A	P,P
A	l2+16(FP),O
J	O,$64;A$64,W;Al	W,O;A	O,(D)(H*1);B$-4294967292,H;B	H,(D)(M*1);A	E,(D)(R*1);A$2,(D)(I*1);A$8872313,(D)(P*1);A$0,(D)(S*1);A	96a,H;B$0,(D)(H*1);B	104a,M;B$0,(D)(M*1);A(D)(S*1),M;A	M,(D)(N*1);B(H)(D*1),H;B	H,(D)(F*1);A	92a,H;B(H)(D*1),H;B	H,(D)(G*1)
B	m+0(FP),F
A	80a,N
A	l0+8(FP),G
A	88a,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn17987(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a4;J	F,$1;V	a2;A	56a,G;X$-132,G;B	D,F;A	80a,N;A$4,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn17992(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a4;J	F,$1;V	a2;B	D,F;A	80a,N
A	l3+20(FP),G
A	l4+24(FP),P
B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn17992(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a4;J	F,$1;V	a2
A	l2+16(FP),H
J	H,$65;A	68a,G
A	l1+12(FP),H
A	G,M;Aj	H,M;B	D,F;A	80a,N;A	M,G;Y	P,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn17994(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a4
A	l2+16(FP),M
J	M,$65;AF	a2;J	F,$1;V	a2;B	32(D),R;A	56a,H;C-40(H),E;B(E)(R*1),I
A	l1+12(FP),O
C	24(O),S;B	I,(R)(S*1);A	100a,I;B(I)(R*1),S;C	16(O),W;B	S,(R)(W*1);A	96a,S;B(S)(R*1),W;C	8(O),F;B	W,(R)(F*1);A	92a,W;B(W)(R*1),F;A	O,G;B	F,(R)(G*1);X$-32,M;X$32,O;J	M,$65;AF	a1;A	E,84a;U	a6;a1:A	M,72a;A	O,60a;C-8(H),O;B(R)(O*1),O;C-72(H),F;B	O,(R)(F*1);C-16(H),O;B(R)(O*1),O;C-80(H),F;B	O,(R)(F*1);C-24(H),O;B(R)(O*1),O;C-88(H),F;B	O,(R)(F*1);C-32(H),O;B(R)(O*1),O;C-96(H),F;B	O,(R)(F*1);B(R)(E*1),E;C-104(H),O;B	E,(R)(O*1);B(R)(I*1),E;C-112(H),I;B	E,(R)(I*1);B(R)(S*1),E;C-120(H),I;B	E,(R)(I*1);B(R)(W*1),E;C-128(H),I;B	E,(R)(I*1);X$-128,H;B	D,F
A	l0+8(FP),N
A	68a,G;A	M,P;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn21531(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a4;K	F,F;Z	a2;A	72a,P;K	P,P;Z	a2;B	D,F;A	60a,N;A	68a,G;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB)
B	m+0(FP),D
a2:B	D,F;A	80a,N;B F,(d);A N,8a;T ·gcasmFwdFn17985(SB)
B	m+0(FP),G
J	40(G),$0;V	a4;B	G,F;A	56a,D;a3:A	D,80(F)
r
a4:
r
a5:A	56a,H;A	R,E;A	O,S;B	M,R;A	I,O;A	W,M;A	100a,I;A	92a,W;a6:A	M,64a;A	O,76a;C-8(H),M;B(R)(M*1),M;C-72(H),O;B	M,(R)(O*1);C-16(H),M;B(R)(M*1),M;C-80(H),O;B	M,(R)(O*1);C-24(H),M;B(R)(M*1),M;C-88(H),O;B	M,(R)(O*1);C-32(H),M;B(R)(M*1),M;C-96(H),O;B	M,(R)(O*1);B(R)(E*1),M;C-104(H),E;B	M,(R)(E*1);B(R)(I*1),M;C-112(H),E;B	M,(R)(E*1);B(R)(S*1),M;C-120(H),E;B	M,(R)(E*1);B(R)(W*1),M;C-128(H),E;B	M,(R)(E*1);X$-128,H;B	D,F
A	l0+8(FP),N
A	68a,G;A$64,P;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn21531(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a4;K	F,F;Z	a2;B	32(D),M;A	84a,R;B(R)(M*1),E;A	76a,I;C	24(I),O;B	E,(M)(O*1);A	100a,E;B(E)(M*1),O;C	16(I),S;B	O,(M)(S*1);A	96a,O;B(O)(M*1),S;C	8(I),W;B	S,(M)(W*1);A	92a,S;B(S)(M*1),W;A	I,F;B	W,(M)(F*1);A	64a,W;X$-32,W;X$32,I;J	W,$64;AK	a5;A	56a,H;A	E,F;A	R,E;B	M,R;A	W,M;A	S,W;A	O,S;A	I,O;A	F,I;U	a1

TEXT ·Fn22050(SB),$112-28
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
L l3+20(FP),H
TESTB	AL,(F);A	H,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn22051(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	a7;K	F,F;Z	a8;B	32(D),H;B	H,96a
A	l1+12(FP),G
K	G,G;Z	a3
A	l2+16(FP),P
C-33(P),M;J	M,$-33;AC	a2;K	P,P;Z	a0
A	l0+8(FP),N
X$152,N;B	D,F;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB)
B	m+0(FP),D
B	96a,H
A	l2+16(FP),P
a0:J	P,$31;AK	a1;C-32(P),H;As	H
A	l0+8(FP),M
C(P)(M*1),N;C	152(N),N;B	D,F;Y	G,G;A	H,P;B F,(d);A N,8a;A G,12a;A P,16a;T Hp6(SB)
B	m+0(FP),D
B	96a,H
A	l2+16(FP),P
a1:
A	l0+8(FP),N
C	121(N),M;u	DIB,(H)(M*1);U	a4;a2:B	D,F;B F,(d);T ·gcasmFwdFn17928(SB)
B	m+0(FP),F
J	40(F),$0;V	a7;A$9127607,N;A$96,G;A$8411928,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn17929(SB)
B	m+0(FP),F
J	40(F),$0;V	a7;A$57,N;A$105,G;Y	P,P;A	P,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn17930(SB)
B	m+0(FP),D
J	40(D),$0;V	a7;Y	F,F
A F,r0+24(FP)
r
a3:
A	l0+8(FP),N
C	121(N),M;Q(H)(M*1),M;K	M,M;Z	a6;a4:A	80(D),H;A	H,52a;X$-64,H;A	H,56a;A	H,80(D);X$32,N;B	D,F;Y	G,G;A$88,P;B F,(d);A N,8a;A G,12a;A P,16a;T Hp6(SB);B	·_consts+808(SB),D;B	96a,H;B(D)(H*1),D
A	l0+8(FP),G
C	24(G),M;A	M,84a;B	D,(H)(M*1);B	·_consts+816(SB),D;B(D)(H*1),D;C	8(G),R;A	G,E;C	120(G),I;A	I,I;C	116(G),O;C	124(G),S;C	4(G),W;C	128(G),F;C	132(G),N;C	12(G),P;C	136(G),M;X$16,G;B	D,(H)(G*1);B	·_consts+824(SB),D;B(D)(H*1),D;B	D,(H)(R*1);B	·_consts+832(SB),D;B(D)(H*1),D;B	D,(H)(E*1);Q(H)(I*1),D;A	D,(H)(O*1);A(H)(I*1),D;A	D,I;Y$1779033703,D;A	D,(H)(E*1);A(S)(H*1),D;Y$-1150833019,D;A	D,(H)(W*1);A(F)(H*1),D;Y$1013904242,D;A	D,(H)(R*1);A(N)(H*1),D;Y$-1521486534,D;A	D,(H)(P*1);A(M)(H*1),D;Y$1359893119,D;A	D,(H)(G*1)
A	l0+8(FP),G
C	140(G),D;A(D)(H*1),D;C	20(G),M;Y$-1694144372,D;A	D,(H)(M*1);C	144(G),D;A(D)(H*1),D;Y$528734635,D;A	84a,M;A	D,(H)(M*1);C	148(G),D;A(D)(H*1),D;C	28(G),M;Y$1541459225,D;A	D,(H)(M*1);A	52a,D;C-8(D),M;B$0,(H)(M*1);C-16(D),R;B$0,(H)(R*1);C-24(D),E;B$0,(H)(E*1);C-32(D),O;B$0,(H)(O*1);C-40(D),S;B$0,(H)(S*1);C-48(D),W;B$0,(H)(W*1);C-56(D),F;B$0,(H)(F*1);A	56a,N;A	N,P;B$0,(H)(P*1);w$8,I;Q	R11B,I;K	I,I;Z	a5;A	M,84a;A	R,80a;A	E,76a;A	O,72a;A	S,68a;A	W,64a;A	F,60a;B	P,88a;X$152,G
B	m+0(FP),F
A	I,P;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB);A	60a,F
A	l0+8(FP),G
A	56a,N;B	96a,H;B	88a,P;A	84a,M;A	80a,R;A	76a,E;A	72a,O;A	68a,S;A	64a,W;a5:C	112(G),D;A$64,(H)(D*1);B(M)(H*1),D;C	104(G),M;B	D,(H)(M*1);B(R)(H*1),D;C	96(G),M;B	D,(H)(M*1);B(E)(H*1),D;C	88(G),M;B	D,(H)(M*1);B(O)(H*1),D;C	80(G),M;B	D,(H)(M*1);B(S)(H*1),D;C	72(G),M;B	D,(H)(M*1);B(W)(H*1),D;C	64(G),M;B	D,(H)(M*1);B(F)(H*1),D;C	56(G),M;B	D,(H)(M*1);B(H)(P*1),D;C	48(G),P;B	D,(H)(P*1)
B	m+0(FP),F
A$64,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn18832(SB)
B	m+0(FP),D
J	40(D),$0;V	a7;A	52a,G;A	G,80(D);A$1,F
A F,r0+24(FP)
r
a6:B	D,F;B F,(d);T ·gcasmFwdFn17928(SB)
B	m+0(FP),F
J	40(F),$0;V	a7;A$9127607,N;A$119,G;A$8499726,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn17929(SB)
B	m+0(FP),F
J	40(F),$0;V	a7;A$57,N;A$114,G;Y	P,P;A	P,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn17930(SB)
B	m+0(FP),D
J	40(D),$0;Z	a8;a7:Y	F,F
A F,r0+24(FP)
r
a8:Y	F,F
A F,r0+24(FP)
r

TEXT ·Fn22085(SB),$128-20
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
A	80(F),D;C-16(D),M;B	32(F),R;A	M,80(F);K	N,N;Z	a0;K	G,G;Z	a2;A	G,E;A(E)(R*1),E;K	E,E;Z	a2
B	F,m+0(FP)
A	N,l0+8(FP)
A	D,96a;A	M,64a;Y	H,H;Y	P,P;Y	I,I;Y	O,O;U	a4;a0:Y	G,G;a1:A	D,80(F);A	G,F
A F,r0+16(FP)
r
a2:A$1,G;U	a1;a3:A	E,S;A	I,E;A	G,I;A	S,G;a4:A	E,76a;A	H,80a;A	G,68a;A	P,88a;A	I,92a;A	O,84a;A	E,S;Q(S)(R*1),S;C-100(S),W;J	W,$7;AJ	aa;J	S,$100;Z	a8;J	S,$107;V	ab;C	1(E),S;Q(S)(R*1),S;J	S,$101;Z	a5;A	G,E;A	I,G;U	ag;a5:C	2(E),S;Q(S)(R*1),S;J	S,$121;Z	a6;A	G,E;A	I,G;U	ag;a6:C	3(E),S;Q(S)(R*1),S;K	S,S;Z	a7;A	G,E;A	I,G;U	ag;a7:K	I,I;V	ah;A	G,E;U	ag;a8:C	1(E),G;A$8464904,N;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn37990(SB);L 16a,F
B	m+0(FP),D
B	32(D),H;K	F,F;Z	a9;B	D,F;A	96a,D
A	l0+8(FP),N
A	64a,M;A	68a,E;B	H,R;A	92a,G;A	80a,H;A	84a,O;A	88a,P;U	ag;a9:A	84a,M;K	M,M;V	ai;B	D,F;A	96a,D
A	l0+8(FP),N
A	64a,M;A	68a,E;B	H,R;A	92a,G;A	80a,H;A	E,O;A	88a,P;U	ag;aa:J	S,$112;Z	ae;J	S,$116;Z	ac;ab:A	G,E;A	I,G;U	ag;ac:C	1(E),G;A$8870717,N;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn37990(SB);L 16a,F
B	m+0(FP),D
B	32(D),H;K	F,F;Z	ad;B	D,F;A	96a,D
A	l0+8(FP),N
A	64a,M;A	68a,E;B	H,R;A	92a,G;A	80a,H;A	84a,O;A	88a,P;U	ag;ad:A	80a,M;K	M,M;V	aj;B	D,F;A	96a,D
A	l0+8(FP),N
A	64a,M;A	68a,E;B	H,R;A	92a,G;A	E,H;A	84a,O;A	88a,P;U	ag;ae:C	1(E),G;A$8594314,N;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn37990(SB);L 16a,F
B	m+0(FP),D
B	32(D),H;K	F,F;Z	af;B	D,F;A	96a,D
A	l0+8(FP),N
A	64a,M;A	68a,E;B	H,R;A	92a,G;A	80a,H;A	84a,O;A	88a,P;U	ag;af:A	88a,M;K	M,M;V	az;B	D,F;A	96a,D
A	l0+8(FP),N
A	64a,M;A	68a,E;B	H,R;A	92a,G;A	80a,H;A	84a,O;A	E,P;ag:X$20,E;A	E,I;A(I)(R*1),I;K	I,I;V	a3;U	ak;ah:A$162,G;U	b0;ai:B	D,F;A$128,G;U	b0;aj:B	D,F;A$186,G;U	b0;ak:A	N,M;A(M)(R*1),M;K	M,M;V	al;Y	M,M;U	am;al:X$4,M;A(M)(R*1),M;am:A	H,108a;K	O,O;Z	an;A	G,104a;X$8,N;A	O,G;A	M,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn20070(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	b1;K	F,F;Z	ay;B	32(D),R;B	D,F;A	104a,G;A	96a,D
A	l0+8(FP),N
A	108a,H;an:K	G,G;Z	aw;C	4(G),M;A(R)(M*1),M;J	M,$5;Z	ao;Y	G,G;U	a1;ao:C	8(G),M;C	12(G),E;C	16(N),I;A	I,100a;A(R)(I*1),O;A(R)(M*1),M;A	M,56a;A(R)(E*1),E;A	E,72a;K	O,O;Z	ap;C	20(N),D;A(R)(D*1),G;A	O,N;A$9119998,P;A$183,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn18831(SB)
B	m+0(FP),F
J	40(F),$0;V	b1;A	72a,E;ap:J	E,$1;A$1,D;A	E,N;CMOVLLS	D,N;A$9119998,G;A$185,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn18826(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	b1;B	32(D),M;A	100a,R;A	F,(M)(R*1);K	F,F;V	aq
A	l0+8(FP),G
Y	F,F;U	au;aq:A	72a,P;K	P,P;Z	ar;B	M,112a;A	F,N;A	56a,G;B	D,F;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB)
B	m+0(FP),D
A	72a,P;B	112a,M;ar:
A	l0+8(FP),G
C	20(G),R;A	P,(M)(R*1);C	8(G),R;A	R,R;A(R)(M*1),H;A	56a,R;K	R,R;V	at;C	24(G),E;A(E)(M*1),E;K	E,E;Z	as;A$1,F;U	au;as:K	H,H;V	at;A$1,F;U	au;at:C	4(G),E;A(E)(M*1),N;B	D,F;A	R,G;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn18689(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	b1
A	l0+8(FP),G
au:K	F,F;V	av;B	D,F;A	96a,D;Y	G,G;U	a1;av:B	D,F;A	96a,D;A	G,N;A	108a,H;aw:K	H,H;Z	a2;C	24(N),G;A	H,N;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn18900(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	b1;K	F,F;Z	ax;B	D,F;A	96a,D;U	a2;ax:B	D,F;A	96a,D;Y	G,G;U	a1;ay:B	D,F;A	96a,D;Y	G,G;U	a1;az:B	D,F;A$175,G;b0:A	G,60a;B F,(d);T ·gcasmFwdFn17928(SB)
B	m+0(FP),F
J	40(F),$0;V	b1;A$9109098,N;A	60a,G;A$8673712,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn17929(SB)
B	m+0(FP),F
J	40(F),$0;V	b1;B	32(F),D;A	64a,H;A	H,M;A	76a,R;A	R,(D)(M*1);A$57,N;A$252,G;A$9040380,P;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn17930(SB)
B	m+0(FP),D
J	40(D),$0;Z	b2;b1:Y	F,F
A F,r0+16(FP)
r
b2:B	D,F;A	96a,D;Y	G,G;U	a1

TEXT ·Fn22900(SB),$144-44
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
L l3+20(FP),H
L l4+24(FP),M
L l5+28(FP),R
L l6+32(FP),E
B	32(F),D;A	80(F),I;A	I,120a;C-32(I),O;A	O,116a;A	O,80(F);A	R,S;A$0,(D)(S*1);K	N,N;Z	a4;C	97(N),S;Q(S)(D*1),S;J	S,$109;Z	a3;C-110(S),W;J	W,$7;AC	a2;J	S,$118;V	a1;K	G,G;Z	a6;C	20(N),O;A	O,124a;A(O)(D*1),S;K	S,S;AW	a9;C	16(N),W;A(W)(D*1),W;J	S,$1;Z	a0;A	S,112a;A	W,100a;C	20(W),I;B	F,128a;Y	F,F;A	F,96a;B	128a,F;U	ar;a0:Y	S,S;U	ap;a1:J	S,$186;Z	a3;A$9018971,G;U	a5;a2:A$9018971,G;U	a5;a3:A$9056975,G;U	a5;a4:A$9260975,G;a5:C-16(I),H;A	G,(D)(H*1);C-16(I),P;A$21,N;A$8657264,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn22847(SB)
B	m+0(FP),F
J	40(F),$0;V	a8;B	32(F),D;A	120a,I;A	116a,O;a6:C-24(I),H;A$9116851,(D)(H*1);C-28(I),H;A$148759,(D)(H*1);A	O,H;A$8900726,(D)(H*1);A$21,N;A$9158234,G;A	O,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn22847(SB)
B	m+0(FP),D
J	40(D),$0;V	a8;A$21,F;a7:A	120a,G;A	G,80(D)
A F,r0+40(FP)
r
a8:Y	F,F
A F,r0+40(FP)
r
a9:
A	N,l0+8(FP)
A	G,l1+12(FP)
A	P,l2+16(FP)
A	H,l3+20(FP)
A	M,l4+24(FP)
A	R,l5+28(FP)
A	E,l6+32(FP)
B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;A R,28a;A E,32a;T ·gcasmFwdFn23073(SB);L 40a,F
B	m+0(FP),D
J	40(D),$0;V	a8;B	32(D),I;K	F,F;Z	aa;Y	G,G;U	af;aa:
A	l0+8(FP),N
C	87(N),H;Q(I)(H*1),H;K	H,H;V	ab;Y	F,F;U	ad;ab:Y	F,F;ac:A	F,G;B	D,F;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn22912(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	a8;B	32(D),I
A	l0+8(FP),N
ad:C	456(N),G;A$0,(I)(G*1);U	a7;ae:A	108a,G;af:
A	l0+8(FP),N
C	87(N),O;Q(I)(O*1),O;K	O,O;V	ac;J	F,$513;V	ag;J	G,$25;AP	ai;ag:J	F,$17;V	ac;C	56(N),O;A(I)(O*1),O;K	O,O;V	ah;A	124a,O;A(I)(O*1),S;K	S,S;AW	ak;A	G,108a;A$12,F;Y	H,H;U	an;ah:A	124a,O;U	ak;ai:C	1(G),I;aj:A	I,108a;B	D,F
A	l1+12(FP),G
A	l2+16(FP),P
A	l3+20(FP),H
A	l4+24(FP),M
A	l5+28(FP),R
A	l6+32(FP),E
B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;A R,28a;A E,32a;T ·gcasmFwdFn23073(SB);L 40a,F
B	m+0(FP),D
J	40(D),$0;V	a8;B	32(D),I;K	F,F;V	ae;U	aa;ak:K	G,G;V	al;A$1,I;U	aj;al:A$17,F;U	ac;am:X$16,F;A	W,H;an:C	16(N),W;A(I)(W*1),W;X	F,W;A	W,W;A(I)(W*1),W;C	78(W),P;Q(P)(I*1),P;AE$3,P;AH	ao;A	F,104a;A	H,92a;B	D,F;A	W,N;B F,(d);A N,8a;T ·gcasmFwdFn22949(SB)
B	m+0(FP),F
J	40(F),$0;V	a8;B	32(F),I;A	124a,D;A(D)(I*1),S;A	104a,F;A	108a,G
B	m+0(FP),D
A	l0+8(FP),N
A	92a,H;A	124a,O;ao:C	1(H),W;J	S,W;AJ	am;U	ak;ap:q$4,S;C(S)(W*1),S;C	4(S),S;A	S,S;A(S)(D*1),S;K	S,S;Z	a9;C	4(S),W;A(W)(D*1),W;A	S,S;A(S)(D*1),S;X$4,W;A	S,(D)(W*1);U	a9;aq:X$32,I;A	112a,S;A	O,96a;A	124a,O;ar:C-16(I),O;A	O,O;A(O)(D*1),O;K	O,O;Z	as;C	4(O),W;A(W)(D*1),W;A	O,O;A(O)(D*1),O;X$4,W;A	O,(D)(W*1);A	100a,W;as:A	I,O;A(O)(D*1),O;K	O,O;Z	at;C	4(O),W;A(W)(D*1),W;A	O,O;A(O)(D*1),O;X$4,W;A	O,(D)(W*1);A	100a,W;at:A	96a,O;X$2,O;k$2147483646,S;J	S,O;V	aq;A	112a,I;AE$0,I;AH	a9;A	120a,I;A	O,S;A	124a,O;U	ap

TEXT ·Fn23177(SB),$144-36
c
B m+0(FP),F
L l0+8(FP),N
B l1+16(FP),G
L l2+24(FP),P
B	32(F),H;A	80(F),M;C-16(M),R;A	R,80(F);A	P,P;A$0,(H)(P*1);A	N,E;A(E)(H*1),I;X$24,I;f	I,H;L(H),H;B	64(F),I;j	I,H;AC	az;B	56(F),I;z$4,H;B(H)(I*1),O;B	8(H)(I*1),D;B	Ty7(SB),H;j	O,H;V	ay
B	F,m+0(FP)
A	N,l0+8(FP)
B	G,l1+16(FP)
A	M,80a;A	R,76a;B	P,120a;B	E,112a;B(D),H;C-8(M),G;g$-24;T	H;g$24
B	m+0(FP),H
J	40(H),$0;V	ab;K	F,F;Z	a0;A	80a,R;U	af;a0:B	32(H),M;A	80a,R;C-8(R),E;B(E)(M*1),I;j	I,$16;AP	af;B	112a,O;A(O)(M*1),S;X$8,S;f	S,M;L(M),M;B	64(H),S;j	S,M;AC	ax;B	56(H),S;z$4,M;B(M)(S*1),F;B	8(M)(S*1),D;B	Ty8(SB),N;j	F,N;V	aw;A	E,92a;B(D),M;Ah-16(I),R;B	H,F
A	l0+8(FP),N
A	76a,G;A$4,P;B	R,H;g$-24;T	M;g$24
B	m+0(FP),M
J	40(M),$0;V	ab;K	F,F;Z	a1;B	M,H;A	80a,R;U	af;a1:B	32(M),R;A	80a,E;C-13(E),I;Q(I)(R*1),I;C-15(E),O;Q(O)(R*1),O;A	76a,G;A	G,S;Q(S)(R*1),W;C-14(E),F;Q(F)(R*1),F;q$16,O;q$24,W;AA	O,W;q$8,F;AA	W,F;AA	I,F;A	F,O
B	l1+16(FP),W
j	W,O;AK	a2;B	M,H;A	E,R;Y	F,F;U	af;a2:K	F,F;V	a3;B	M,H;A	E,R;Y	F,F;U	af;a3:A	92a,W;B(W)(R*1),H;Ah-16(H),D;j	O,D;AW	a4;B	M,H;A	E,R;Y	F,F;U	af;a4:A	I,D;B	112a,I;A(I)(R*1),N;X$8,N;f	N,R;L(R),R;B	64(M),N;j	N,R;AC	av;B	56(M),N;z$4,R;B(R)(N*1),P;B	8(R)(N*1),R;B	Ty8(SB),N;j	P,N;V	au;A	D,88a;B	S,104a;A	F,68a;B	O,96a;B(R),E;f$-12,H;B	M,F
A	l0+8(FP),N
A$4,P;B	R,D;g$-24;T	E;g$24
B	m+0(FP),M
J	40(M),$0;V	ab;K	F,F;Z	a5;B	M,H;A	80a,R;U	af;a5:B	32(M),R;B	112a,E;A(R)(E*1),I;X$8,I;f	R,I;L(I),I;B	64(M),O;B	104a,S;A(R)(S*1),W;A	W,F;A	92a,W;B(W)(R*1),H;j	O,I;AC	at;B	56(M),R;z$4,I;B(I)(R*1),O;B	8(I)(R*1),D;B	Ty8(SB),N;j	O,N;V	as;A	F,84a;B(D),R;f$-8,H;B	M,F
A	l0+8(FP),N
A	76a,G;A$8,P;g$-24;T	R;g$24
B	m+0(FP),M
J	40(M),$0;V	ab;K	F,F;Z	a6;B	M,H;A	80a,R;U	af;a6:B	32(M),G;B	104a,D;B(G)(D*1),G;B$-2926318169871755815,D;j	G,D;Z	a7;B	M,H;A	80a,R;Y	F,F;U	af;a7:A	68a,G;X$6,G;A	G,64a;A	G,N;B	M,F;B F,(d);B N,8a;T ·gcasmFwdFn22859(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	ab;B	32(G),M;K	F,F;V	a8;Y	F,F;A$7,D;U	ae;a8:A	F,72a;A	68a,P;J	P,$-6;Z	a9;B	M,128a;A	F,N;A	64a,P;B	G,F;Y	G,G;B F,(d);A N,8a;A G,12a;A P,16a;T Hp6(SB);A	72a,F
B	m+0(FP),G
A	68a,P;B	128a,M;a9:B	112a,R;A(R)(M*1),R;X$8,R;f	M,R;L(R),R;B	64(G),E;A	92a,I;B(I)(M*1),H;j	E,R;AC	ar;B	56(G),M;z$4,R;B(R)(M*1),E;B	8(R)(M*1),D;B	Ty8(SB),N;j	E,N;V	aq;C	4(F),M;A	M,60a;B(D),R;B	96a,E;SUBQ	E,H;f$-16,H;B	G,F
A	l0+8(FP),N
A	M,G;g$-24;T	R;g$24
B	m+0(FP),M
J	40(M),$0;V	ab;B	32(M),H;K	F,F;V	ac;A	68a,P;C-1(P),R;A	84a,E;A	E,I;AG$16,E;Y	I,E;k$-16711936,E;w$8,E;AG$24,I;Y	I,E;A	88a,I;k$3,I;J	R,$3;AF	aa;A	72a,N;Y	G,G;U	ap;aa:Y	G,G;U	ak;ab:Y	F,F
A F,r0+32(FP)
r
ac:A	F,56a;B	·_consts+840(SB),P;A(H)(P*1),P;K	P,P;Z	ad;B	·_consts+856(SB),P;f	P,H;L(H),H;B	64(M),P;j	P,H;AC	aj;B	56(M),P;z$4,H;B(H)(P*1),R;B	8(H)(P*1),D;B	Ty4(SB),N;j	R,N;V	ai;B(D),G;B	M,F;A	72a,N;g$-24;T	G;g$24
B	m+0(FP),G
J	40(G),$0;V	ab;B	32(G),H;B	·_consts+864(SB),P;n	F,(H)(P*1);B	·_consts+872(SB),P;AD(H)(P*1);A	56a,F;B	G,M;ad:f	·_consts+848(SB),H;L(H),H;B	64(M),P;j	P,H;AC	ah;B	56(M),P;z$4,H;B(H)(P*1),R;B	8(H)(P*1),D;B	Ty0(SB),N;j	R,N;V	ag;B(D),G;B	M,F;A	72a,N;g$-24;T	G;g$24
B	m+0(FP),G
J	40(G),$0;V	ab;B	32(G),H;Y	F,F;B	H,M;A	56a,D;ae:B	120a,N;A	F,(M)(N*1);B	G,H;A	80a,R;A	D,F;af:A	R,80(H)
A F,r0+32(FP)
r
ag:B	R,F;B	Ty1(SB),G;T	Tsig(SB);ah:T	Tbnd(SB);ai:B	R,F;B	Ty1(SB),G;T	Tsig(SB);aj:T	Tbnd(SB);ak:A	72a,N;C(G)(N*1),P;C	4(P),P;U	am;al:AD	I;t	P;am:A	P,R;f	H,R;s(R),R;n	R,E;J	I,$1;V	al;an:K	E,E;V	ac;A	60a,P;A	P,R;Q(R)(H*1),R;K	R,R;Z	ac;B	M,G;A	P,F;B	H,M;Y	D,D;U	ae;ao:A	O,P;A	R,G;ap:C(G)(N*1),R;C	4(R),R;A	R,R;f	H,R;s(R),R;C(G)(N*1),O;C	5(O),O;A	O,O;f	H,O;s(O),O;C(G)(N*1),S;C	6(S),S;A	S,S;f	H,S;s(S),S;C(G)(N*1),W;C	7(W),W;A	W,W;f	H,W;s(W),W;X	O,R;X	S,R;X	W,R;n	R,E;C	4(G),R;A	P,O;n	I,P;J	P,R;V	ao;K	I,I;Z	an;A	R,G;U	ak;aq:B	E,F;B	Ty1(SB),G;T	Tsig(SB);ar:T	Tbnd(SB);as:B	O,F;B	Ty1(SB),G;T	Tsig(SB);at:T	Tbnd(SB);au:B	P,F;B	Ty1(SB),G;T	Tsig(SB);av:T	Tbnd(SB);aw:B	Ty1(SB),G;T	Tsig(SB);ax:T	Tbnd(SB);ay:B	O,F;B	H,N;B	Ty1(SB),G;T	Tsig(SB);az:T	Tbnd(SB);Af	F,F

TEXT ·Fn23301(SB),$64-20
c
B m+0(FP),F
L l0+8(FP),N
B	32(F),D;A	80(F),P;A	P,52a;C-96(P),H;A	H,80(F);C	24(N),M;C	10(N),R;C	56(N),E;A(E)(D*1),E;C	9(N),I;Q(I)(D*1),I;C(E)(I*1),O;C	5(O),O;A	O,O;Q(O)(D*1),O;C(E)(I*1),S;C	6(S),S;A	S,S;Q(S)(D*1),S;q$8,O;AA	O,S;C-1(S),O;l	O,O;C(E)(I*1),S;C	7(S),S;A	S,S;Q(S)(D*1),S;C	52(N),W;A(W)(D*1),W;X$40,W;C(I)(E*1),G;C	2(G),G;A	G,G;Q(G)(D*1),G;C(I)(E*1),N;C	1(N),N;A	N,N;Q(N)(D*1),N;q$8,N;AA	N,G;l(D)(M*1),M;Q(R)(D*1),R;C(O)(S*1),S;C	1(S),S;A(W)(D*1),W;K	G,G;Z	a1;J	O,G;AH	a0;A	H,48a;U	a6;a0:C-8(P),H;A$9116851,(D)(H*1);C-12(P),H;A$75357,(D)(H*1);C-16(P),H;A$8713303,(D)(H*1);X$-16,P;A$11,N;A$9158234,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn22847(SB)
B	m+0(FP),D
J	40(D),$0;V	a4;B	D,F;A	52a,P;A$11,G;U	a3;a1:J	S,W;AJ	a2;X	I,R;C(R)(M*2),E;C	8(E),E;C(R)(M*2),M;J	S,E;AP	a2
A	l0+8(FP),G
X$20,G;n	M,S;C-8(S),N;l	N,N;A	N,(D)(G*1);Y	G,G;U	a3;a2:C-88(P),M;A$9116851,(D)(M*1);C-92(P),M;A$75392,(D)(M*1);A	H,M;A$8713303,(D)(M*1);A$11,N;A$9158234,G;A	H,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn22847(SB)
B	m+0(FP),D
J	40(D),$0;V	a4;B	D,F;A	52a,P;A$11,G;a3:A	P,80(F);A	G,F
A F,r0+16(FP)
r
a4:Y	F,F
A F,r0+16(FP)
r
a5:A	H,G;A	48a,H;a6:C-4(W),O;J	G,O;AJ	aa;C(G)(E*1),O;C	2(O),O;A	O,O;Q(O)(D*1),O;C(G)(E*1),N;C	3(N),N;A	N,N;Q(N)(D*1),N;q$8,O;AA	O,N;C(E)(G*1),O;J	N,$3;AC	a9;C(G)(E*1),H;C	1(H),H;A	H,H;Q(H)(D*1),H;A	O,O;Q(O)(D*1),O;q$8,O;AA	O,H;C(G)(N*1),O;C	4(O),O;X	N,G;X	N,S;J	O,H;AC	a5;K	H,H;V	a8;J	W,G;AF	a7;A	48a,H;U	a1;a7:C-40(P),H;A$9116851,(D)(H*1);C-44(P),H;A$75380,(D)(H*1);C-48(P),H;A$8713303,(D)(H*1);X$-48,P;A$11,N;A$9158234,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn22847(SB)
B	m+0(FP),D
J	40(D),$0;V	a4;B	D,F;A	52a,P;A$11,G;U	a3;a8:C-24(P),H;A$9116851,(D)(H*1);C-28(P),H;A$75376,(D)(H*1);C-32(P),H;A$8713303,(D)(H*1);X$-32,P;A$11,N;A$9158234,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn22847(SB)
B	m+0(FP),D
J	40(D),$0;V	a4;B	D,F;A	52a,P;A$11,G;U	a3;a9:C-56(P),H;A$9116851,(D)(H*1);C-60(P),H;A$75368,(D)(H*1);C-64(P),H;A$8713303,(D)(H*1);X$-64,P;A$11,N;A$9158234,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn22847(SB)
B	m+0(FP),D
J	40(D),$0;V	a4;B	D,F;A	52a,P;A$11,G;U	a3;aa:C-72(P),H;A$9116851,(D)(H*1);C-76(P),H;A$75362,(D)(H*1);C-80(P),H;A$8713303,(D)(H*1);X$-80,P;A$11,N;A$9158234,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn22847(SB)
B	m+0(FP),D
J	40(D),$0;V	a4;B	D,F;A	52a,P;A$11,G;U	a3

TEXT ·Fn2363(SB),$144-36
c
B m+0(FP),F
L l0+8(FP),N
B l1+16(FP),G
L l2+24(FP),P
L l3+28(FP),H
B	32(F),D;A	80(F),H;A	H,88a;C-16(H),P;A	P,80(F);A	N,P;A(P)(D*1),M;X$16,M;A(D)(M*1),M;J	M,$321;AF	a3;B	·_consts+32(SB),P;A(P)(D*1),D;K	D,D;Z	a0;Y	G,G;U	aj;a0:AE$28,G;AH	a1;B F,(d);A N,8a;T ·gcasmFwdFn13803(SB)
B	m+0(FP),G
J	40(G),$0;V	ag;B	32(G),D
A	l0+8(FP),N
X$8,N;A$1,(D)(N*1);B	G,F;A	88a,H;A$-1,G;U	aj;a1:B F,(d);A N,8a;T ·gcasmFwdFn13803(SB)
B	m+0(FP),G
J	40(G),$0;V	ag;B	32(G),D
B	l1+16(FP),N
AE$27,N;AH	a2
A	l0+8(FP),N
X$8,N;A$1,(D)(N*1);B	G,F;A	88a,H;Y	G,G;U	aj;a2:
A	l0+8(FP),N
X$8,N;A$2,(D)(N*1);B	G,F;A	88a,H;Y	G,G;U	aj;a3:B	P,120a;AN$1048576,G;A$1097,N;A$1072,G;Ac	G,N;A	N,100a;X$28,N;k$1272,N;B F,(d);A N,8a;T ·gcasmFwdFn11462(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	ag;A	F,104a
B	l1+16(FP),D
AN$1048576,D;A$21238784,D;A$21239888,H;Ac	H,D;B	32(G),H;B	H,128a;C	16(F),M;A	100a,P;A	P,(H)(M*1);C	8(F),M;B$0,(H)(M*1);A	F,M;B	M,112a;B$94489280513,R;B	R,(H)(M*1);C	20(F),N;B	G,F;A	D,G;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB);A	104a,N;A	100a,D;C(D)(N*1),D;C	20(D),D;A	D,D;B	128a,H;u$0,(H)(D*1);A	88a,G;X$-4,G
B	m+0(FP),F
B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn694(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	ag;A	F,96a;B	32(D),H;A	104a,N;C	4(N),P;Q(H)(P*1),P;AE$6,P;AF	a4;B	112a,P;A(P)(H*1),M;C-1(M),R;A	R,(H)(P*1);J	M,$1;V	a4;B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;V	ag;B	32(F),H;A	96a,F
B	m+0(FP),D
a4:K	F,F;V	a8;B	·_consts+32(SB),G;A(H)(G*1),G;K	G,G;Z	a5;B	D,F;A	88a,H;Y	G,G;U	aj;a5:
B	l1+16(FP),G
AE$28,G;AH	a6;B	D,F
A	l0+8(FP),N
B F,(d);A N,8a;T ·gcasmFwdFn13803(SB)
B	m+0(FP),G
J	40(G),$0;V	ag;B	32(G),D
A	l0+8(FP),N
X$8,N;A$1,(D)(N*1);B	G,F;A	88a,H;A$-1,G;U	aj;a6:B	D,F
A	l0+8(FP),N
B F,(d);A N,8a;T ·gcasmFwdFn13803(SB)
B	m+0(FP),G
J	40(G),$0;V	ag;B	32(G),D
B	l1+16(FP),N
AE$27,N;AH	a7
A	l0+8(FP),N
X$8,N;A$1,(D)(N*1);B	G,F;A	88a,H;Y	G,G;U	aj;a7:
A	l0+8(FP),N
X$8,N;A$2,(D)(N*1);B	G,F;A	88a,H;Y	G,G;U	aj;a8:A	88a,P;X$-4,P;A(H)(P*1),N;A	F,G;B	D,F;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn695(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	ag;B	32(D),I;K	F,F;V	ac;B	·_consts+32(SB),G;A(G)(I*1),G;K	G,G;Z	a9;B	D,F;A	88a,H;Y	G,G;U	aj;a9:
B	l1+16(FP),G
AE$28,G;AH	aa;B	D,F
A	l0+8(FP),N
B F,(d);A N,8a;T ·gcasmFwdFn13803(SB)
B	m+0(FP),G
J	40(G),$0;V	ag;B	32(G),D
A	l0+8(FP),N
X$8,N;A$1,(D)(N*1);B	G,F;A	88a,H;A$-1,G;U	aj;aa:B	D,F
A	l0+8(FP),N
B F,(d);A N,8a;T ·gcasmFwdFn13803(SB)
B	m+0(FP),G
J	40(G),$0;V	ag;B	32(G),D
B	l1+16(FP),N
AE$27,N;AH	ab
A	l0+8(FP),N
X$8,N;A$1,(D)(N*1);B	G,F;A	88a,H;Y	G,G;U	aj;ab:
A	l0+8(FP),N
X$8,N;A$2,(D)(N*1);B	G,F;A	88a,H;Y	G,G;U	aj;ac:A	F,92a;B	120a,O;A(O)(I*1),G;C	16(G),O;A(I)(O*1),P;B	·_consts+88(SB),O;A(O)(I*1),E;X$20,G;A	96a,N;Y	H,H;A	H,M;A	F,R;B	D,F;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;A R,28a;A E,32a;T ·gcasmFwdFn675(SB);L 40a,F
B	m+0(FP),D
J	40(D),$0;V	ag;A	F,108a;B	D,F;A	92a,N;B F,(d);A N,8a;T ·gcasmFwdFn696(SB)
B	m+0(FP),F
J	40(F),$0;V	ag;A	108a,G;K	G,G;AP	ad;A	88a,H;Y	G,G;U	aj;ad:B	32(F),G;f	·_consts+32(SB),G;J(G),$0;Z	ae;A	88a,H;Y	G,G;U	aj;ae:
B	l1+16(FP),G
AE$28,G;AH	af
A	l0+8(FP),N
B F,(d);A N,8a;T ·gcasmFwdFn13803(SB)
B	m+0(FP),G
J	40(G),$0;V	ag;B	32(G),D
A	l0+8(FP),N
X$8,N;A$1,(D)(N*1);B	G,F;A	88a,H;A$-1,G;U	aj;af:
A	l0+8(FP),N
B F,(d);A N,8a;T ·gcasmFwdFn13803(SB)
B	m+0(FP),G
J	40(G),$0;Z	ah;ag:Y	F,F
A F,r0+32(FP)
r
ah:B	32(G),D
B	l1+16(FP),N
AE$27,N;AH	ai
A	l0+8(FP),N
X$8,N;A$1,(D)(N*1);B	G,F;A	88a,H;Y	G,G;U	aj;ai:
A	l0+8(FP),N
X$8,N;A$2,(D)(N*1);B	G,F;A	88a,H;Y	G,G;aj:A	H,80(F);A	G,F
A F,r0+32(FP)
r

TEXT ·Fn2375(SB),$128-16
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
B	32(F),D;A	80(F),P;A	P,96a;C-32(P),H;A	H,80a;A	H,80(F);C	28(N),H;A(H)(D*1),N;B	·_consts+96(SB),H;A(H)(D*1),H;C-12(P),M;A	H,(D)(M*1);C-16(P),H;C-4(P),M;A	M,(D)(H*1);X$-16,P;A$9242667,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn11538(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a4;J	F,$-1;Z	a3;B	32(D),M;A	96a,R;C-4(R),E;A(M)(E*1),E;A(E)(M*1),E;X$-8,E;A	E,E;A(E)(M*1),E;K	E,E;Z	a2;A	80(D),H;C-4112(H),I;A	I,80(D);B	·_consts+104(SB),O;X	E,O;A(O)(M*1),O;K	O,O;V	ad;A	E,88a;A	H,92a;A	I,R;A$9310080,(M)(R*1);C-4096(H),N;A	N,108a;B	D,F;A$4096,G;A$9834883,P;A	I,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn11086(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a4;A	F,56a;B	32(D),M;B	·_consts+112(SB),R;A	88a,N;X	N,R;A$0,(M)(R*1);C	148(N),R;u$0,(M)(R*1);A	N,R;A(R)(M*1),G;A	108a,P;A	F,H;B	D,F;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn2414(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a4;B	32(D),M;A	56a,R;J	F,R;Z	a0;A	92a,H;A	96a,R;A	88a,E;Y	O,O;U	ad;a0:A	88a,N;C	144(N),G;A	G,104a;A$0,(M)(G*1);B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn2408(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	a4;B	32(G),D;K	F,F;V	a1;A	92a,H;A	96a,R;A	88a,E;Y	O,O;B	D,M;B	G,D;U	ad;a1:A	88a,N;C	148(N),H;A	H,64a;U	a6;a2:B	·_consts+120(SB),H;A(H)(M*1),N;B	D,F;A$9048492,G;Y	P,P;B F,(d);A N,8a;A G,12a;B P,16a;T ·gcasmFwdFn11970(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a4;a3:A	96a,F;A	F,80(D)
r
a4:
r
a5:A	88a,N;A	64a,H;a6:A	H,M;Q(D)(M*1),M;C-48(M),R;Q	R9B,R;J	R,$9;AK	a7;C	149(N),R;Q(R)(D*1),R;C-48(R),E;Q	R10B,E;J	E,$9;AK	a7;C	150(N),E;Q(E)(D*1),E;C-48(E),I;Q	R11B,I;J	I,$9;AK	a7;C	151(N),I;Q(I)(D*1),I;J	I,$32;Z	a8;a7:B	G,F;B F,(d);A N,8a;T ·gcasmFwdFn2408(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	a4;B	32(G),D;K	F,F;V	a5;A	92a,H;A	96a,R;A	88a,E;Y	O,O;B	D,M;B	G,D;U	ad;a8:A	E,108a;B	D,112a;Au$100,M,M;X	R,R;C(R)(R*4),R;X	R,M;A	M,100a;C(M)(E*1),M;C-5328(M),M;A	104a,R;A	M,(D)(R*1);C	152(N),D;B	G,F;A	H,N;A	D,G;A$4092,P;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB);B	·_consts+112(SB),D;A	88a,H;X	H,D;B	112a,M;A(M)(D*1),R;A	108a,E;A	100a,I;X	I,E;K	R,R;Z	a9;X$-4,R;A	R,(M)(D*1);a9:J	E,$5585;Z	aa
B	m+0(FP),D
A	96a,R;A	H,E;Y	O,O;A	92a,H;U	ad;aa:
B	m+0(FP),F
A	64a,N;A$34,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn37989(SB);L 16a,F
B	m+0(FP),D
B	32(D),H;A	F,P;Q(P)(H*1),P;J	P,$34;A$0,N;Ac	F,N;K	N,N;V	ab;A	96a,R;A	88a,E;Y	O,O;B	H,M;A	92a,H;U	ad;ab:A	N,60a;t	N;A	N,68a;B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn37997(SB);L 16a,F;C	1(F),P
B	m+0(FP),F
A	68a,N;A$34,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn37984(SB);L 24a,F;K	F,F;V	ac
B	m+0(FP),F
B	32(F),M;B	F,D;A	92a,H;A	96a,R;A	88a,E;Y	O,O;U	ad;ac:A	60a,D;n	D,F;C-1(F),G
B	m+0(FP),F
A	68a,N;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn11472(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	a4;B	32(D),M;B	·_consts+104(SB),R;A	88a,E;X	E,R;A	F,(M)(R*1);A	92a,H;A	96a,R;A	F,O;ad:A	H,80(D);K	O,O;V	af;C	148(E),I;Q(M)(I*1),I;K	I,I;Z	ae;A	80a,H;A	H,R;X$148,E;A	E,(M)(R*1);B	D,F;Y	N,N;A$2,G;A$8635152,P;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn10898(SB)
B	m+0(FP),D
J	40(D),$0;V	a4;B	32(D),M;A	96a,R;ae:
A	l1+12(FP),F
X$8,F;A$2,(M)(F*1);U	a3;af:A	O,84a;B	D,F;A	O,N;B F,(d);A N,8a;T ·gcasmFwdFn37997(SB);L 16a,F;A	F,76a;C	28(F),N;k$-8,N
B	m+0(FP),F
B F,(d);A N,8a;T ·gcasmFwdFn11462(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	a4;B	32(G),D;C	16(F),H;A	76a,P;A	P,(D)(H*1);C	8(F),H;B$0,(D)(H*1);A	F,H;B$94489280513,M;B	M,(D)(H*1);K	P,P;Z	ag;A	F,72a;B	D,112a;C	20(F),N;B	G,F;A	84a,G;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB);A	72a,F
B	m+0(FP),G
B	112a,D;A	76a,P;ag:
A	l1+12(FP),N
C	8(N),H;A$262,(D)(H*1);A	N,N;A	F,(D)(N*1);C(F)(P*1),F;C	20(F),F;A	F,F;u$0,(D)(F*1);B	G,D;U	a3

TEXT ·Fn23761(SB),$72-16
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
B	32(F),H;C	40(G),P;A(P)(H*1),P;K$17408,P;Z	ag
B	F,m+0(FP)
AE$10,P;AH	a0;C	28(G),M;Q(M)(H*1),R;AE$0,R;AF	ah;a0:AE$14,P;AH	ag;C	32(G),P;A(H)(P*1),M;K	M,M;Z	ag;A	P,60a;C	16(M),R;A(R)(H*1),G;K	G,G;Z	a7
A	N,l0+8(FP)
K	N,N;Z	a3;C	356(N),M;A(H)(M*1),M;J	M,G;AC	a2;C	348(N),M;A(H)(M*1),M;J	M,G;AK	a1;A	G,M;C	344(N),R;A(H)(R*1),E;A	E,(H)(M*1);A	G,(H)(R*1);A(H)(P*1),M;U	a8;a1:C	352(N),M;A(H)(M*1),M;J	M,G;AC	a6;a2:C	528(N),M;A(H)(M*1),M;K	M,M;V	a5;a3:B	·_consts+840(SB),M;A(H)(M*1),M;K	M,M;Z	a4;B	·_consts+856(SB),M;f	M,H;L(H),H;B	64(F),M;j	M,H;AC	ax;B	56(F),M;z$4,H;B(M)(H*1),R;B	8(M)(H*1),D;B	Ty4(SB),H;j	R,H;V	aw;A	G,52a;B(D),H;A	G,N;g$-16;T	H;g$16
B	m+0(FP),G
J	40(G),$0;V	aj;B	32(G),H;B	·_consts+864(SB),P;n	F,(H)(P*1);B	·_consts+872(SB),P;AD(H)(P*1);B	G,F;A	52a,G
A	l0+8(FP),N
A	60a,P;a4:f	·_consts+848(SB),H;L(H),H;B	64(F),M;j	M,H;AC	av;B	56(F),M;z$4,H;B(M)(H*1),R;B	8(H)(M*1),D;B	Ty0(SB),H;j	R,H;V	au;B(D),H;A	G,N;g$-16;T	H;g$16
B	m+0(FP),F
J	40(F),$0;V	aj;B	32(F),H;A	60a,P;A(H)(P*1),M
A	l0+8(FP),N
U	a7;a5:B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn22852(SB)
B	m+0(FP),F
J	40(F),$0;V	aj;B	32(F),H;A	60a,P;A(H)(P*1),M
A	l0+8(FP),N
U	a8;a6:A	G,R;C	336(N),E;A(H)(E*1),I;A	I,(H)(R*1);A	G,(H)(E*1);A(H)(P*1),M;U	a8;a7:K	N,N;Z	ab;a8:C	356(N),R;A(H)(R*1),R;J	R,M;AC	aa;C	348(N),R;A(H)(R*1),R;J	R,M;AK	a9;A	M,F;C	344(N),G;A(H)(G*1),D;A	D,(H)(F*1);A	M,(H)(G*1);U	af;a9:C	352(N),R;A(H)(R*1),R;J	R,M;AC	ae;aa:C	528(N),R;A(H)(R*1),R;K	R,R;V	ad;ab:K	M,M;Z	af;B	·_consts+840(SB),R;A(H)(R*1),R;K	R,R;Z	ac;B	·_consts+856(SB),R;f	R,H;L(H),H;B	64(F),R;j	R,H;AC	at;B	56(F),R;z$4,H;B(R)(H*1),E;B	8(H)(R*1),D;B	Ty4(SB),N;j	E,N;V	as;A	M,48a;B(D),G;A	M,N;g$-16;T	G;g$16
B	m+0(FP),G
J	40(G),$0;V	aj;B	32(G),H;B	·_consts+864(SB),P;n	F,(H)(P*1);B	·_consts+872(SB),P;AD(H)(P*1);B	G,F;A	60a,P;A	48a,M;ac:f	·_consts+848(SB),H;L(H),H;B	64(F),R;j	R,H;AC	ar;B	56(F),R;z$4,H;B(R)(H*1),E;B	8(H)(R*1),D;B	Ty0(SB),N;j	E,N;V	aq;B(D),G;A	M,N;g$-16;T	G;g$16
B	m+0(FP),G
J	40(G),$0;V	aj;B	32(G),H;A	60a,P;U	af;ad:A	M,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn22852(SB)
B	m+0(FP),D
J	40(D),$0;V	aj;B	32(D),H;A	60a,P;U	af;ae:C	336(N),F;A(H)(F*1),G;A	M,D;A	G,(H)(D*1);A	M,(H)(F*1);af:A$0,(H)(P*1);ag:
r
ah:C	32(G),P;A(H)(P*1),N;K	N,N;Z	al;A	M,60a;A	P,56a;B	·_consts+840(SB),R;A(H)(R*1),R;K	R,R;Z	ai;B	·_consts+856(SB),R;f	R,H;L(H),H;B	64(F),R;j	R,H;AC	ap;B	56(F),R;z$4,H;B(R)(H*1),E;B	8(R)(H*1),D;B	Ty4(SB),H;j	E,H;V	ao;A	N,44a;B(D),G;g$-16;T	G;g$16
B	m+0(FP),G
J	40(G),$0;V	aj;B	32(G),H;B	·_consts+864(SB),P;n	F,(H)(P*1);B	·_consts+872(SB),P;AD(H)(P*1);B	G,F;A	44a,N;A	56a,P;A	60a,M;ai:f	·_consts+848(SB),H;L(H),H;B	64(F),R;j	R,H;AC	an;B	56(F),R;z$4,H;B(R)(H*1),E;B	8(H)(R*1),D;B	Ty0(SB),H;j	E,H;V	am;B(D),G;g$-16;T	G;g$16
B	m+0(FP),G
J	40(G),$0;Z	ak;aj:
r
ak:B	32(G),H;A	60a,F;Q(H)(F*1),R;A	56a,P;A	F,M;al:A$0,(H)(P*1);k$254,R;u	R9B,(H)(M*1)
r
am:B	E,F;B	H,N;B	Ty1(SB),G;T	Tsig(SB);an:T	Tbnd(SB);ao:B	E,F;B	H,N;B	Ty1(SB),G;T	Tsig(SB);ap:T	Tbnd(SB);aq:B	E,F;B	Ty1(SB),G;T	Tsig(SB);ar:T	Tbnd(SB);as:B	E,F;B	Ty1(SB),G;T	Tsig(SB);at:T	Tbnd(SB);au:B	R,F;B	H,N;B	Ty1(SB),G;T	Tsig(SB);av:T	Tbnd(SB);aw:B	R,F;B	H,N;B	Ty1(SB),G;T	Tsig(SB);ax:T	Tbnd(SB);Af	F,F

TEXT ·Fn23912(SB),$96-20
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
B	32(F),D;A	80(F),H;C-64(H),P;A	P,28a;A	P,80(F);C-32(H),M;C-12(H),R;A	R,(D)(M*1);C-28(H),M;C-16(H),R;A	R,(D)(M*1);A	80(F),M;X$-4,M;C-32(H),R;A	R,(D)(M*1);A	N,R;A$8996428,E;Y	I,I;U	a1;a0:A(M)(D*1),O;C	4(O),S;A	S,(D)(M*1);A	O,O;A(D)(O*1),O;A	P,(D)(O*1);t	N;X$4,E;t	I;A	28a,P;a1:C	1(E),O;C	2(E),S;f	D,S;s(S),S;B	·_consts+880(SB),W;C(W)(S*2),S;A	S,S;C	3(E),W;A	E,P;Q(P)(D*1),P;Q(D)(O*1),O;l(D)(S*1),S;Q(D)(W*1),W;J	P,$48;V	a2;Y	P,P;U	a5;a2:A	E,20a;A	N,12a;X$-49,P;A	P,44a;B	F,80a;Y	F,F;A	F,40a;B	80a,F;U	a4;a3:t	N;AD	P
B	m+0(FP),F
A	20a,E;A	G,40a
A	l1+12(FP),G
a4:A	N,G;Q(G)(D*1),G;C-58(G),E;Q	R10B,E;J	E,$246;AF	a7;A	40a,E;X	E,E;C(E)(E*4),E;Q	DIB,F;C(E)(G*1),G;C-48(G),G;K	F,F;V	a3;A	44a,P;Q	DIB,P;A	12a,E;C(E)(P*1),N;C	1(N),N
B	m+0(FP),F
A	20a,E;A	G,P
A	l1+12(FP),G
a5:X$-48,O;s	R12B,O;J	P,O;AP	a8;J	P,S;AJ	a8;K	W,W;Z	a6;A	N,O;Q(O)(D*1),O;J	O,W;Z	a0;U	a8;a6:A(M)(D*1),N;C	4(N),E;A	E,(D)(M*1);A	N,N;A(D)(N*1),N;A	P,(D)(N*1);t	I;U	a8;a7:
A	l1+12(FP),G
a8:J	I,$2;V	aa;C	5(R),N;Q(N)(D*1),N;J	N,$58;V	a9;A	H,24a;C-48(H),N;C-20(H),P;A	P,(D)(N*1);A	80(F),N;X$-4,N;C-48(H),P;A	P,(D)(N*1);C	6(R),P;A$8996440,M;Y	E,E;U	aw;a9:C-20(H),N;A$0,(D)(N*1);C	5(R),N;AY	X0,X0;U	ac;aa:A$1,G;ab:A	H,80(F);A	G,F
A F,r0+16(FP)
r
ac:C	40(G),P;u$0,(D)(P*1);C	42(G),P;u$1,(D)(P*1);C-12(H),P;A(P)(D*1),P;C	20(G),M;A	P,(D)(M*1);C-16(H),P;A(P)(D*1),P;C	24(G),M;A	P,(D)(M*1);C	44(G),P;Q(P)(D*1),M;k$-2,M;u	R8B,(D)(P*1);C-20(H),R;A(D)(R*1),R;C	32(G),E;AY	X1,X1;CVTSL2SD	R,X1;AQ	X1,X0;AM	X0,(D)(E*1);U	ae;ad:A	R,N;ae:C	1(N),R;A	N,E;Q(D)(E*1),I;B	·_consts+888(SB),O;X	O,I;Q(D)(I*1),I;AE$0,I;AF	ad;X$28,G;A$0,(D)(G*1);Q(D)(E*1),E;J	E,$43;V	af;A$1,M;U	ag;af:J	E,$45;V	ah;A$-1,M;ag:A	P,68a;A	N,4a;C-60(H),E;C-8(H),I;A	I,(D)(E*1);A	28a,E;A	E,I;C-4(H),O;A	O,(D)(I*1);A	80(F),I;X$-4,I;A	I,64a;A	E,(D)(I*1);A$8996436,E;Y	O,O;U	am;ah:A	E,G;k$223,E;J	E,$90;Z	ai;K	G,G;AB	DL;Q	DL,G;U	ab;ai:k$231,M;AA$8,M;u	R8B,(D)(P*1);U	ak;aj:t	R;ak:A	R,G;Q(D)(G*1),G;B	·_consts+888(SB),N;X	G,N;Q(D)(N*1),N;AE$0,N;AF	aj;K	G,G;AB	DL;Q	DL,G;U	ab;al:A(I)(D*1),S;C	4(S),W;A	W,(D)(I*1);A	S,S;A(D)(S*1),S;A	P,(D)(S*1);t	R;X$4,E;t	O;A	68a,P;am:C	1(E),S;C	2(E),W;f	D,W;s(W),W;B	·_consts+880(SB),F;C(F)(W*2),W;A	W,W;C	3(E),F;A	E,P;Q(P)(D*1),P;Q(D)(S*1),S;l(D)(W*1),W;Q(D)(F*1),F;J	P,$48;V	an;Y	P,P;U	aq;an:A	E,16a;A	R,56a;X$-49,P;A	P,52a;A	F,60a;Y	F,F;A	F,48a;A	60a,F;U	ap;ao:t	R;AD	P;A	4a,N;A	64a,I;A	E,48a;A	16a,E;ap:A	R,E;Q(E)(D*1),E;C-58(E),I;Q	R11B,I;J	I,$246;AF	as;A	48a,I;X	I,I;C(I)(I*4),I;Q	DIB,N;C(I)(E*1),E;C-48(E),E;K	N,N;V	ao;A	52a,N;Q	BL,N;A	56a,P;C(P)(N*1),R;C	1(R),R;A	4a,N;A	64a,I;A	E,P;A	16a,E;aq:X$-48,S;s	R13B,S;J	P,S;AP	as;J	P,W;AJ	as;K	F,F;Z	ar;A	R,S;Q(S)(D*1),S;J	S,F;Z	al;U	as;ar:A(I)(D*1),R;C	4(R),E;A	E,(D)(I*1);A	R,R;A(D)(R*1),R;A	P,(D)(R*1);t	O;as:J	O,$2;V	au;C-8(H),P;C-4(H),R;A(D)(R*1),R;Au$60,R,R;X(D)(P*1),R;Aq	R,M;A	M,(D)(G*1);C	6(N),G;K	R,R;Z	at
B	m+0(FP),F
A	G,R;U	ak;at:A	68a,P;Q(P)(D*1),M
B	m+0(FP),F
A	G,R;U	ai;au:
B	m+0(FP),F
A$1,G;U	ab;av:A(N)(D*1),I;C	4(I),O;A	O,(D)(N*1);A	I,I;A(D)(I*1),I;A	W,(D)(I*1);t	P;X$4,M;t	E;aw:C	1(M),I;C	2(M),O;f	D,O;s(O),O;B	·_consts+880(SB),S;C(S)(O*2),O;A	O,O;C	3(M),S;A	M,W;Q(W)(D*1),W;Q(D)(I*1),I;l(D)(O*1),O;Q(D)(S*1),S;J	W,$48;V	ax;Y	W,W;U	b0;ax:A	P,8a;X$-49,W;A	W,36a;B	F,72a;Y	F,F;A	F,32a;U	az;ay:t	P;AD	W
A	l1+12(FP),G
A	H,32a;A	24a,H;az:A	P,F;Q(F)(D*1),F;C-58(F),H;Q	SIB,H;J	H,$246;AF	b2;A	32a,H;X	H,H;C(H)(H*4),H;Q	R15B,G;C(H)(F*1),H;C-48(H),H;K	G,G;V	ay;A	36a,G;Q	CL,G;A	8a,W;C(W)(G*1),P;C	1(P),P
B	m+0(FP),F
A	l1+12(FP),G
A	H,W;A	24a,H;b0:X$-48,I;s	R11B,I;J	W,I;AP	b3;J	W,O;AJ	b3;K	S,S;Z	b1;A	P,I;Q(I)(D*1),I;J	I,S;Z	av;U	b3;b1:A(N)(D*1),P;C	4(P),M;A	M,(D)(N*1);A	P,N;A(D)(N*1),N;A	W,(D)(N*1);t	E;U	b3;b2:
B	m+0(FP),F
A	24a,H;b3:J	E,$1;V	b6;C	8(R),N;Q(N)(D*1),N;C	8(R),P;J	N,$46;Z	b4;AY	X0,X0;A	P,N;U	ac;b4:C	9(R),N;Q(N)(D*1),N;C-58(N),M;Q	R8B,M;J	M,$246;AH	b5;AY	X0,X0;A	P,N;U	ac;b5:C	9(R),P;AM	·gcf64_3ff0000000000000(SB),X0;AY	X1,X1;U	b8;b6:A$1,G;U	ab;b7:A	M,N;Ar	X3,X1;b8:t	P;A	P,M;Q(D)(M*1),M;C-58(M),R;Q	R9B,R;AM	·gcf64_4024000000000000(SB),X2;AT	X2,X1;Q	BL,N;AY	X3,X3;Ag	N,X3;AQ	X1,X3;AM	·gcf64_c048000000000000(SB),X1;AQ	X1,X3;AT	X2,X0;J	R,$245;AK	b7;DIVSD	X0,X3;AM	·gcf64_3feff7ced916872b(SB),X0;An	X0,X3;AC	b9;AM	·gcf64_3feff7ced916872b(SB),X3;b9:Ar	X3,X0;A	P,N;U	ac

TEXT ·Fn24054(SB),$128-20
c
B m+0(FP),F
L l0+8(FP),N
B	32(F),M;A	80(F),R;A	R,96a;C-48(R),E;A	E,92a;A	E,80(F);C	104(N),I;A(I)(M*1),O;K	O,O;Z	a0;A	O,S;A(S)(M*1),W;C-1(W),G;A	G,(M)(S*1);J	W,$1;AJ	ag;A	I,108a;A	O,88a;C	28(O),H;A(H)(M*1),P;K	P,P;AW	ah;A	H,104a;C	40(O),S;Y	G,G;U	ao;a0:C	12(N),I;A(I)(M*1),I;K	I,I;Z	a1;A	I,84a;C	12(I),O;A(O)(M*1),S;K	S,S;AW	a4;A	O,108a;Y	G,G;U	a7;a1:C	36(N),D;A$0,(M)(D*1);A	E,D;B$0,(M)(D*1);C-40(R),D;B$0,(M)(D*1);C-32(R),D;B$0,(M)(D*1);C-24(R),I;B$0,(M)(I*1);C-16(R),I;B$0,(M)(I*1);C-8(R),I;A$0,(M)(I*1);A	N,I;A(M)(I*1),I;X$40,I;A(M)(I*1),I;K	I,I;Z	a2;B$1,(M)(D*1);a2:A$1,G;A$9844351,P;Y	H,H;B F,(d);A N,8a;B G,16a;A P,24a;A H,28a;T ·gcasmFwdFn24056(SB)
B	m+0(FP),F
J	40(F),$0;V	a3
A	l0+8(FP),N
A	92a,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn24018(SB)
B	m+0(FP),D
J	40(D),$0;V	a3;B	32(D),G
A	l0+8(FP),N
X$44,N;A(N)(G*1),F;A$0,(G)(N*1);A	96a,G;A	G,80(D)
A F,r0+16(FP)
r
a3:Y	F,F
A F,r0+16(FP)
r
a4:q$2,S;K	S,S;Z	a5;B	M,112a;C	20(I),D;A(M)(D*1),N;Y	G,G;A	S,P;B F,(d);A N,8a;A G,12a;A P,16a;T Hp6(SB)
B	m+0(FP),F
A	l0+8(FP),N
B	112a,M;A	96a,R;A	92a,E;A	84a,I;a5:C	48(N),D;A$0,(M)(D*1);C	40(N),D;A$0,(M)(D*1);C	16(N),D;A$0,(M)(D*1);C	8(I),D;A$0,(M)(D*1);U	a1;a6:A	W,G;a7:C	20(I),W;A(M)(W*1),W;C(W)(G*4),W;A	W,W;A(M)(W*1),W;K	W,W;Z	ab;A	G,68a;U	a9;a8:A	68a,G
A	l0+8(FP),N
A	96a,R;A	92a,E;A	84a,I;A	108a,O;A	80a,W;a9:A	W,H;A(M)(H*1),H;A	H,80a;B	·_consts+840(SB),P;A(M)(P*1),P;K	P,P;Z	aa;B	·_consts+856(SB),P;f	M,P;L(P),P;B	64(F),M;j	M,P;AC	af;B	56(F),M;z$4,P;B(P)(M*1),S;B	8(P)(M*1),D;B	Ty4(SB),P;j	S,P;V	ae;A	W,100a;B(D),G;A	W,N;g$-32;T	G;g$32
B	m+0(FP),G
J	40(G),$0;V	a3;B	32(G),M;B	·_consts+864(SB),H;n	F,(M)(H*1);B	·_consts+872(SB),H;AD(M)(H*1);B	G,F;A	68a,G
A	l0+8(FP),N
A	80a,H;A	96a,R;A	92a,E;A	84a,I;A	108a,O;A	100a,W;aa:f	·_consts+848(SB),M;L(M),P;B	64(F),M;j	M,P;AC	ad;B	56(F),M;z$4,P;B(P)(M*1),S;B	8(P)(M*1),D;B	Ty0(SB),P;j	S,P;V	ac;B(D),G;A	W,N;g$-32;T	G;g$32
B	m+0(FP),F
J	40(F),$0;V	a3;B	32(F),M;A	80a,R;K	R,R;V	a8;A	108a,R;A(R)(M*1),S;A	68a,G
A	l0+8(FP),N
A	96a,R;A	92a,E;A	84a,I;A	108a,O;ab:C	1(G),W;J	S,W;AJ	a6;U	a4;ac:B	S,F;B	P,N;B	Ty1(SB),G;T	Tsig(SB);ad:T	Tbnd(SB);ae:B	S,F;B	P,N;B	Ty1(SB),G;T	Tsig(SB);af:T	Tbnd(SB);ag:A$0,(M)(I*1);U	a0;ah:B	·_consts+840(SB),H;A(M)(H*1),H;K	H,H;Z	ai;B	·_consts+856(SB),H;f	M,H;L(H),H;B	64(F),P;j	P,H;AC	am;B	56(F),P;z$4,H;B(H)(P*1),M;B	8(H)(P*1),D;B	Ty4(SB),H;j	M,H;V	al;B(D),G;A	O,N;g$-32;T	G;g$32
B	m+0(FP),G
J	40(G),$0;V	a3;B	32(G),M;B	·_consts+864(SB),H;n	F,(M)(H*1);B	·_consts+872(SB),H;AD(M)(H*1);B	G,F
A	l0+8(FP),N
A	96a,R;A	92a,E;A	108a,I;A	88a,O;ai:f	·_consts+848(SB),M;L(M),H;B	64(F),P;j	P,H;AC	ak;B	56(F),P;z$4,H;B(H)(P*1),M;B	8(H)(P*1),D;B	Ty0(SB),H;j	M,H;V	aj;B(D),G;A	O,N;g$-32;T	G;g$32
B	m+0(FP),F
J	40(F),$0;V	a3;B	32(F),M
A	l0+8(FP),N
A	96a,R;A	92a,E;A	108a,I;U	ag;aj:B	M,F;B	H,N;B	Ty1(SB),G;T	Tsig(SB);ak:T	Tbnd(SB);al:B	M,F;B	H,N;B	Ty1(SB),G;T	Tsig(SB);am:T	Tbnd(SB);an:X$12,S;A	W,G;ao:A	S,W;A(M)(W*1),W;K	W,W;Z	aq;A	S,76a;A	G,64a;B	·_consts+840(SB),P;A(M)(P*1),P;K	P,P;Z	ap;B	·_consts+856(SB),P;f	M,P;L(P),P;B	64(F),M;j	M,P;AC	au;B	56(F),M;z$4,P;B(P)(M*1),D;B	8(P)(M*1),P;B	Ty4(SB),M;j	D,M;V	at;A	W,72a;B(P),G;A	W,N;B	P,D;g$-32;T	G;g$32
B	m+0(FP),G
J	40(G),$0;V	a3;B	32(G),M;B	·_consts+864(SB),H;n	F,(M)(H*1);B	·_consts+872(SB),H;AD(M)(H*1);B	G,F;A	64a,G
A	l0+8(FP),N
A	104a,H;A	96a,R;A	92a,E;A	108a,I;A	88a,O;A	76a,S;A	72a,W;ap:f	·_consts+848(SB),M;L(M),P;B	64(F),M;j	M,P;AC	as;B	56(F),M;z$4,P;B(P)(M*1),D;B	8(P)(M*1),P;B	Ty0(SB),M;j	D,M;V	ar;B(P),G;A	W,N;B	P,D;g$-32;T	G;g$32
B	m+0(FP),F
J	40(F),$0;V	a3;B	32(F),M;A	104a,H;A(H)(M*1),P;A	64a,G
A	l0+8(FP),N
A	96a,R;A	92a,E;A	108a,I;A	88a,O;A	76a,S;aq:C	1(G),W;J	P,W;AJ	an;U	ah;ar:B	D,F;B	M,N;B	Ty1(SB),G;T	Tsig(SB);as:T	Tbnd(SB);at:B	D,F;B	M,N;B	Ty1(SB),G;T	Tsig(SB);au:T	Tbnd(SB);Af	F,F

TEXT ·Fn24164(SB),$40-24
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
L l3+20(FP),H
B	32(F),D;A	80(F),M;C-16(M),R;A	R,80(F);A	G,R;A(D)(R*1),E;X$4,G;A(D)(G*1),G;J	G,E;AK	a0;A	P,G;A$-1,(D)(G*1);A$-1,G;U	b3;a0:
B	F,m+0(FP)
A	E,G;f	D,G;s(G),G;Q	CL,I;K	G,G;AP	a1;A$1,G;U	ac;a1:C	1(E),G;f	D,G;s(G),G;Q	CL,O;K	G,G;AP	a2;q$7,I;k$16256,I;AA	I,O;A	O,I;A$2,G;U	ac;a2:C	2(E),G;f	D,G;s(G),G;K	G,G;AP	a3;q$7,O;k$16256,O;q$14,I;k$2080768,I;AA	O,I;AA	I,G;A	G,I;A$3,G;U	ac;a3:k$127,G;q$14,I;AA	I,G;C	3(E),I;f	D,I;s(I),I;q$14,O;A	I,S;k$127,I;AA	O,I;C-8(M),O;k$2080895,G;k$2080895,I;K	S,S;AP	a4;A	O,O;q$7,G;AA	G,I;A	I,G;B	G,(D)(O*1);A$4,G;U	ab;a4:
A	P,l2+16(FP)
C	4(E),S;Q(S)(D*1),S;A	G,W;q$14,G;s	R13B,P;AA	G,S;K	P,P;AP	a5;A	O,G;q$7,I;AA	I,S;w$18,W;z$32,W;A	S,P;Ak	W,P;B	P,(D)(G*1);A$5,G;U	aa;a5:A	I,8a;C	5(E),G;f	D,G;s(G),G;Q	CL,F;q$14,I;q$7,W;AA	I,F;A	8a,I;AA	W,I;K	G,G;AP	a6;A	O,G;q$7,S;k$266354560,S;AA	F,S;w$18,I;z$32,I;A	S,F;Ak	I,F;B	F,(D)(G*1);A$6,F;U	a9;a6:C	6(E),G;f	D,G;s(G),G;Q	CL,W;q$14,S;AA	W,S;K	G,G;AP	a7;A	O,G;k$-266354561,S;q$7,F;k$266354560,F;AA	F,S;w$11,I;z$32,I;A	S,F;Ak	I,F;B	F,(D)(G*1);A$7,F;U	a9;a7:C	7(E),G;f	D,G;s(G),G;Q	CL,W;q$14,F;AA	F,W;k$2080895,S;K	G,G;AP	a8;A	O,F;k$-266354561,W;q$7,S;AA	W,S;w$4,I;z$32,I;A	S,G;Ak	I,G;B	G,(D)(F*1);A$8,F;U	a9;a8:C	8(E),F;Q(F)(D*1),F;A	O,G;q$8,W;k$532709120,W;q$15,S;AA	S,F;AA	W,F;w$3,P;k$15,P;q$4,I;AA	I,P;A	F,F;A	P,P;z$32,P;Ak	P,F;B	F,(D)(G*1);A$9,F;a9:A	F,G
B	m+0(FP),F
aa:
A	l2+16(FP),P
ab:C-8(M),I;A(D)(I*1),I;k$2147483647,I;ac:C(E)(G*1),O;A	O,(D)(R*1);J	I,$1;Z	ad;A	H,G;A(D)(G*1),G;A	I,P;U	b2;ad:
A	H,l3+20(FP)
A	O,I;f	D,I;s(I),I;A	N,N;A(N)(D*1),N;X$12,N;A(N)(D*1),N;X$16,N;Q	R11B,S;A(N)(D*1),N;K	I,I;AP	ae;A$1,G;U	ap;ae:C(G)(E*1),I;C	1(I),I;A	I,I;f	D,I;s(I),I;Q	R11B,W;K	I,I;AP	af;q$7,S;k$16256,S;AA	W,S;A$2,G;U	ap;af:C(G)(E*1),I;C	2(I),I;A	I,I;f	D,I;s(I),I;K	I,I;AP	ag;q$7,W;k$16256,W;q$14,S;k$2080768,S;AA	W,S;AA	I,S;A$3,G;U	ap;ag:k$127,I;q$14,S;AA	S,I;C(G)(E*1),S;C	3(S),S;A	S,S;f	D,S;s(S),S;A	S,20a;q$14,W;k$127,S;AA	W,S;C-8(M),W;k$2080895,I;k$2080895,S;A	20a,F;K	F,F;AP	ah;A	W,F;q$7,I;AA	I,S;A	S,G;B	G,(D)(F*1);A$4,F;U	ao;ah:B	R,24a;A	I,12a;C(G)(E*1),F;C	4(F),F;A	F,F;Q(D)(F*1),F;q$14,I;s	AL,R;AA	I,F;K	R,R;AP	ai;A	W,G;q$7,S;AA	S,F;A	12a,R;w$18,R;z$32,R;A	F,F;Ak	R,F;B	F,(D)(G*1);A$5,F;U	an;ai:A	O,16a;A	S,4a;C(G)(E*1),I;C	5(I),I;A	I,I;f	D,I;s(I),I;Q	R11B,H;q$14,S;A	12a,O;q$7,O;AA	H,S;A	4a,H;AA	O,H;K	I,I;AP	aj;A	W,G;q$7,F;k$266354560,F;AA	S,F;w$18,H;z$32,H;A	F,F;Ak	H,F;B	F,(D)(G*1);A$6,F;U	am;aj:C(G)(E*1),I;C	6(I),I;A	I,I;f	D,I;s(I),I;Q	R11B,O;q$14,F;AA	O,F;K	I,I;AP	ak;A	W,G;k$-266354561,F;q$7,S;k$266354560,S;AA	S,F;w$11,H;z$32,H;A	F,F;Ak	H,F;B	F,(D)(G*1);A$7,F;U	am;ak:C(G)(E*1),I;C	7(I),I;A	I,I;f	D,I;s(I),I;Q	R11B,O;q$14,S;AA	O,S;k$2080895,F;K	I,I;AP	al;A	W,G;k$-266354561,S;q$7,F;AA	S,F;w$4,H;z$32,H;A	F,F;Ak	H,F;B	F,(D)(G*1);A$8,F;U	am;al:C(G)(E*1),G;C	8(G),G;A	G,G;Q(D)(G*1),G;A	W,E;q$8,S;k$532709120,S;q$15,F;AA	F,G;AA	S,G;w$3,R;k$15,R;q$4,H;AA	H,R;A	G,F;A	R,G;z$32,G;Ak	G,F;B	F,(D)(E*1);A$9,F;am:
A	l3+20(FP),H
A	16a,O;an:B	24a,R;ao:C-8(M),G;A(D)(G*1),S;k$2147483647,S;A	F,G
B	m+0(FP),F
ap:AD	N;A	P,P;C(O)(G*1),E;A	H,I;A	E,W;f	D,W;J	S,N;AO	S,N;A	N,(D)(P*1);A	E,(D)(R*1);A$0,(D)(I*1);s(W),N;Q	BL,P;K	N,N;AP	aq;A$1,G;U	b1;aq:C(G)(O*1),N;C	1(N),N;A	N,N;f	D,N;s(N),N;Q	BL,I;K	N,N;AP	ar;q$7,P;k$16256,P;AA	I,P;A$2,G;U	b1;ar:C(G)(O*1),N;C	2(N),N;A	N,N;f	D,N;s(N),N;K	N,N;AP	as;q$7,I;k$16256,I;q$14,P;k$2080768,P;AA	I,P;AA	N,P;A$3,G;U	b1;as:k$127,N;q$14,P;AA	P,N;C(G)(O*1),P;C	3(P),P;A	P,P;f	D,P;s(P),P;q$14,I;A	P,S;k$127,P;AA	I,P;C-8(M),I;k$2080895,N;k$2080895,P;K	S,S;AP	at;A	I,G;q$7,N;AA	N,P;A	P,N;B	N,(D)(G*1);A$4,G;U	b0;at:C(G)(O*1),S;C	4(S),S;A	S,S;Q(D)(S*1),S;A	N,W;q$14,N;s	R13B,F;AA	N,S;K	F,F;AP	au;A	I,F;q$7,P;AA	P,S;w$18,W;z$32,W;A	S,G;Ak	W,G;B	G,(D)(F*1);A$5,F;U	az;au:A	P,0a;C(G)(O*1),N;C	5(N),N;A	N,N;f	D,N;s(N),N;Q	BL,H;q$14,P;q$7,W;AA	H,P;A	0a,H;AA	W,H;K	N,N;AP	av;A	I,F;q$7,S;k$266354560,S;AA	P,S;w$18,H;z$32,H;A	S,G;Ak	H,G;B	G,(D)(F*1);A$6,F;U	ay;av:C(G)(O*1),N;C	6(N),N;A	N,N;f	D,N;s(N),N;Q	BL,W;q$14,S;AA	W,S;K	N,N;AP	aw;A	I,F;k$-266354561,S;q$7,P;k$266354560,P;AA	P,S;w$11,H;z$32,H;A	S,G;Ak	H,G;B	G,(D)(F*1);A$7,F;U	ay;aw:C(G)(O*1),N;C	7(N),N;A	N,N;f	D,N;s(N),N;Q	BL,W;q$14,P;AA	W,P;k$2080895,S;K	N,N;AP	ax;A	I,F;k$-266354561,P;q$7,S;AA	P,S;w$4,H;z$32,H;A	S,G;Ak	H,G;B	G,(D)(F*1);A$8,F;U	ay;ax:C(G)(O*1),G;C	8(G),G;A	G,G;Q(D)(G*1),G;A	I,N;q$8,P;k$532709120,P;q$15,S;AA	S,G;AA	P,G;w$3,F;k$15,F;q$4,H;AA	H,F;A	G,G;A	F,F;z$32,F;Ak	F,G;B	G,(D)(N*1);A$9,F;ay:
A	l3+20(FP),H
az:A	F,G
B	m+0(FP),F
b0:C-8(M),N;A(D)(N*1),P;k$2147483647,P;b1:C(E)(G*1),N;A	N,(D)(R*1);Y	G,G;b2:C(P)(G*1),G;C-2(G),G;b3:A	H,N;A	G,(D)(N*1);A	M,80(F)
r

TEXT ·Fn24199(SB),$0-20
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
B	32(F),D;K	G,G;AJ	a0;Y	M,M;U	aa;a0:A	N,H;Q(H)(D*1),H;X$-97,H;L	H,P;A	G,F;B	P,G;A$1,M;q	G,M;K$1065233,M;Z	a1;J	H,$20;Aw	SIB;Q	SIB,H;U	a2;a1:Y	H,H;a2:K	H,H;Z	a3;A	F,G;Y	M,M;U	aa;a3:J	F,$1;V	a4;A	F,G;A$1,M;A$1,F;U	ab;a4:A$1,G;U	a6;a5:A	H,G;a6:C(G)(N*1),H;A	H,H;Q(H)(D*1),H;X$-97,H;L	H,P;A	G,M;B	P,G;A$1,R;q	G,R;K$17842449,R;Z	a7;J	H,$24;Aw	SIB;Q	SIB,H;U	a8;a7:Y	H,H;a8:K	H,H;V	a9;C	1(M),H;J	F,H;V	a5;A	F,G;A	G,M;A$1,F;U	ab;a9:A	F,G;aa:Y	F,F;ab:C	1(M),H;J	G,H;AW	af;C(N)(M*1),H;C	1(H),H;A	H,H;Q(H)(D*1),H;C-97(H),P;L	P,R;A	G,E;B	R,G;A$1,I;q	G,I;K$1065233,I;Z	ac;J	P,$20;Aw	DIB;Q	DIB,P;U	ad;ac:Y	P,P;ad:K	P,P;V	ae;Y$1,F;J	H,$121;AB	SIB;Q	SIB,H;AA	H,F;K	F,F;V	aj;ae:C	2(M),H;J	E,H;V	ah;Y	F,F;U	ag;af:Y	F,F;ag:
A F,r0+16(FP)
r
ah:C(H)(N*1),P;A	P,P;Q(P)(D*1),P;X$-97,P;J	P,$20;AK	ai;L	P,G;A$1,P;q	G,P;K$1065233,P;Z	ai;t	H;J	E,H;V	ah;Y	F,F;U	ag;ai:C-1(H),M;aj:A	E,H;n	M,E;C-2(E),P;C(M)(N*1),R;C(M)(N*1),I;C	2(I),I;K	P,P;AJ	ak;Y	F,F;A$1,G;U	aq;ak:A	I,I;Q(I)(D*1),I;X$-97,I;L	I,G;A$1,O;q	G,O;K$17842449,O;Z	al;J	I,$24;Aw	R11B;Q	R11B,I;U	am;al:Y	I,I;am:K	I,I;V	ao;J	E,$3;V	an;A$1,F;A$1,G;U	aq;an:A$3,F;U	b0;ao:Y	F,F;ap:Y	G,G;aq:C	1(F),E;J	E,P;AU	au;C(R)(F*1),R;C	3(R),R;A	R,R;Q(R)(D*1),R;C-97(R),E;L	E,I;A	G,O;B	I,G;A$1,S;q	G,S;K$1065233,S;Z	ar;J	E,$20;Aw	R10B;Q	R10B,E;U	as;ar:Y	E,E;as:K	E,E;V	at;Y$1,O;J	R,$121;AB	R9B;Q	R9B,R;AA	R,O;K	O,O;Z	at;A$1,F;U	ag;at:C	2(F),R;J	R,P;Z	au;C(M)(F*1),P;A	P,M;n	H,P;C	4(P),H;C(N)(M*1),N;C	4(N),N;U	aw;au:Y	F,F;U	ag;av:t	H;t	N;aw:A	N,P;Q(P)(D*1),P;X$-97,P;J	P,$20;AK	ay;L	P,G;A$1,P;q	G,P;K$1065233,P;Z	ax;J	H,$-1;V	av;U	au;ax:A$1,F;U	ag;ay:A$1,F;U	ag;az:A	I,F;b0:C(F)(R*1),I;A	I,I;Q(I)(D*1),I;X$-97,I;L	I,G;A$1,O;q	G,O;K$17842449,O;Z	b1;J	I,$24;Aw	R11B;Q	R11B,I;U	b2;b1:Y	I,I;b2:K	I,I;V	b3;C	1(F),I;J	E,I;V	az;A	P,F;A$1,G;U	aq;b3:X$-2,F;U	ap

TEXT ·Fn2429(SB),$120-44
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
L l3+20(FP),H
L l4+24(FP),M
B l5+32(FP),R
A	80(F),D;C-48(D),E;B	32(F),I;A	E,80(F);K	N,N;V	a0;Y	G,G;U	am;a0:
B	F,m+0(FP)
A	D,72a;B	·_consts+128(SB),O;X	N,O;Q(O)(I*1),I;J	I,$1;V	a1;Y	N,N;A$2,G;A$8901525,P;A	N,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn10898(SB)
B	m+0(FP),D
J	40(D),$0;V	ak;B	D,F;A	72a,D;Y	G,G;U	am;a1:
A	N,l0+8(FP)
A	G,l1+12(FP)
A	P,l2+16(FP)
A	H,l3+20(FP)
B	R,l5+32(FP)
A	E,88a;A	M,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn2419(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	ak;K	F,F;Z	ai;B	D,F
A	l0+8(FP),N
B F,(d);A N,8a;T ·gcasmFwdFn2420(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	ak;K	F,F;V	a2;B	G,D;U	ai;a2:A	F,84a
B	l5+32(FP),D
AN	D,D;AW	aa;B	32(G),M;A	88a,H;A	H,R;B	D,(M)(R*1);A	72a,N;X$-32,N;A	N,100a;B	G,F;A$20,G;A$9012999,P;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn11088(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	ak;K	F,F;AP	ai
A	l0+8(FP),N
A$9183509,G;A$4,P;A	100a,H;A	F,M;B	D,F;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn2415(SB);L 32a,F
B	m+0(FP),D
J	40(D),$0;V	ak;K	F,F;Z	ai;B	32(D),G
A	l0+8(FP),N
C	144(N),H;A	H,96a;A$0,(G)(H*1);B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn2408(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	ak;K	F,F;V	a3;B	G,D;U	ai;a3:B	32(G),D
A	l0+8(FP),N
C	148(N),H;A	H,80a;U	a5;a4:B	32(G),D
A	l0+8(FP),N
A	80a,H;a5:A	H,M;Q(D)(M*1),M;C-48(M),R;Q	R9B,R;J	R,$9;AK	a6;C	149(N),R;Q(D)(R*1),R;C-48(R),E;Q	R10B,E;J	E,$9;AK	a6;C	150(N),E;Q(D)(E*1),E;C-48(E),I;Q	R11B,I;J	I,$9;AK	a6;C	151(N),I;Q(D)(I*1),I;J	I,$32;Z	a7;a6:B	G,F;B F,(d);A N,8a;T ·gcasmFwdFn2408(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	ak;K	F,F;V	a4;B	G,D;U	ai;a7:B	D,104a;A	E,100a;Au$100,M,M;X	R,R;C(R)(R*4),R;X	R,M;A	M,92a;C(E)(M*1),M;C-5328(M),M;A	96a,R;A	M,(D)(R*1);C	152(N),D;B	G,F;A	H,N;A	D,G;A$4092,P;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB);B	·_consts+112(SB),D
A	l0+8(FP),N
X	N,D;B	104a,H;A(H)(D*1),M;A	92a,R;A	100a,E;X	E,R;K	M,M;Z	a8;C-4(M),E;A	E,(H)(D*1);a8:J	R,$5678;Z	a9
B	m+0(FP),D
U	ai;a9:
B	m+0(FP),G
aa:B	G,F
A	l0+8(FP),N
A$9225182,G;A$4,P
A	l1+12(FP),H
A	l2+16(FP),M
B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn2415(SB);L 32a,F
B	m+0(FP),D
J	40(D),$0;V	ak;K	F,F;Z	ai;B	32(D),G
A	l0+8(FP),N
C	144(N),H;A	H,96a;A$0,(G)(H*1);B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn2408(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	ak;K	F,F;V	ab;B	G,D;U	ai;ab:B	32(G),D
A	l0+8(FP),N
C	148(N),H;A	H,76a;U	ad;ac:B	32(G),D
A	l0+8(FP),N
A	76a,H;ad:A	H,M;Q(D)(M*1),M;C-48(M),R;Q	R9B,R;J	R,$9;AK	ae;C	149(N),R;Q(D)(R*1),R;C-48(R),E;Q	R10B,E;J	E,$9;AK	ae;C	150(N),E;Q(D)(E*1),E;C-48(E),I;Q	R11B,I;J	I,$9;AK	ae;C	151(N),I;Q(D)(I*1),I;J	I,$32;Z	af;ae:B	G,F;B F,(d);A N,8a;T ·gcasmFwdFn2408(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	ak;K	F,F;V	ac;B	G,D;U	ai;af:B	D,104a;A	E,100a;Au$100,M,M;X	R,R;C(R)(R*4),R;X	R,M;A	M,92a;C(E)(M*1),M;C-5328(M),M;A	96a,R;A	M,(D)(R*1);C	152(N),D;B	G,F;A	H,N;A	D,G;A$4092,P;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB);B	·_consts+112(SB),D
A	l0+8(FP),G
X	G,D;B	104a,H;A(H)(D*1),M;A	92a,R;A	100a,E;X	E,R;K	M,M;Z	ag;C-4(M),P;A	P,(H)(D*1);ag:J	R,$5478;AB	DL;Q	DL,D;J	R,$5453;AB	SIB;Q	SIB,H;K	D,H;Z	ah
B	m+0(FP),D
U	ai;ah:
B	m+0(FP),F
A	84a,N;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn2421(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	ak;K	F,F;V	aj;ai:B	D,F
A	l0+8(FP),N
B F,(d);A N,8a;T ·gcasmFwdFn2411(SB)
B	m+0(FP),G
J	40(G),$0;V	ak;B	G,F;A	72a,D;Y	G,G;U	am;aj:B	32(D),G;B	·_consts+136(SB),H
A	l0+8(FP),N
X	N,H;u$0,(G)(H*1);B	·_consts+144(SB),H;X	N,H
A	l3+20(FP),P
A	P,(G)(H*1);B	·_consts+152(SB),H;X	N,H;A	F,(G)(H*1);B	·_consts+160(SB),H;X	N,H;u$1,(G)(H*1);B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn2430(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;Z	al;ak:Y	F,F
A F,r0+40(FP)
r
al:A	72a,D;A	F,N;B	G,F;A	N,G;am:A	D,80(F);A	G,F
A F,r0+40(FP)
r

TEXT ·Fn24583(SB),$120-28
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
B	32(F),D;A	80(F),H;C-32(H),M;A	M,80(F);C	488(N),R;A(R)(D*1),R;C-8(H),E;A	R,(D)(E*1);C	16(N),R;A(R)(D*1),R;X$440,R;A(R)(D*1),R;AE$1,R;AF	a0;A$1,R;U	a2;a0:C	1072(N),R;Q(R)(D*1),R;AE$6,R;AF	a1;A$1,R;U	a2;a1:C	712(N),R;A(R)(D*1),R;C-4(H),E;A	R,(D)(E*1);A$2,R;a2:
B	F,m+0(FP)
A	N,l0+8(FP)
A	G,l1+12(FP)
A	P,l2+16(FP)
A	H,84a;A	M,76a;A	R,68a;Y	E,E;a3:C(H)(E*4),I;C-8(I),I;A	I,I;A(D)(I*1),I;K	I,I;Z	bh;A	E,64a;U	a5;a4:B	G,F;A	H,I;A	84a,H;a5:A	I,60a;A	I,G;A(D)(G*1),N;A	N,72a;C-20(H),G;A	G,92a;A	N,(D)(G*1);B F,(d);A N,8a;T ·gcasmFwdFn37997(SB);L 16a,F;A	84a,G;C-20(G),D;C-16(G),H
B	m+0(FP),P
B	32(P),M;A	D,D;A	H,H;A(D)(M*1),R;B$0,(M)(H*1);Y	N,N;U	a7;a6:A	E,N;a7:C(N)(R*1),E;A	E,I;Q(I)(M*1),I;K	I,I;Z	a8;J	I,$59;Z	a8;C	1(N),E;J	F,E;AH	a6;A$1,N;U	aa;a8:K	N,N;V	a9;A$2,N;U	aa;a9:A(D)(M*1),R;A	R,(M)(H*1);C-12(G),R;A	N,(M)(R*1);A	E,(M)(D*1);Y	N,N;aa:B	H,104a;K	N,N;V	af;A(D)(M*1),R;A	R,E;Q(E)(M*1),E;J	E,$59;V	ab;t	R;A	R,(M)(D*1);Y	N,N;U	ac;ab:A$5,N;ac:K	N,N;V	af;A(D)(M*1),R;A	R,E;Q(E)(M*1),E;K	E,E;V	ad;t	R;A	R,(M)(D*1);Y	N,N;U	ae;ad:A$5,N;ae:K	N,N;V	af;A	F,56a;B	D,96a;C-16(G),D;A(D)(M*1),N;C-12(G),D;A(D)(M*1),D;B	P,F;A$58,G;A	D,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn37982(SB);L 24a,F
B	m+0(FP),D
B	32(D),H;K	F,F;Z	ag;A	56a,F;A	84a,G;B	96a,D
B	m+0(FP),P
B	H,M;B	104a,H;af:A	92a,R;A	72a,E;A	E,(M)(R*1);A(M)(D*1),R;B$0,(M)(H*1);Y	N,N;U	br;ag:A$1,F;ah:A	84a,G;C-12(G),P;A(H)(P*1),M;K	M,M;Z	ai;B	104a,R;A(H)(R*1),E;AD	M;U	bm;ai:A	P,92a;A	F,80a
A	l0+8(FP),M
C	2100(M),R;A(R)(H*1),R;K	R,R;Z	am;B	D,F;A$8455890,N;B F,(d);A N,8a;T ·gcasmFwdFn37997(SB);L 16a,F
B	m+0(FP),G
B	32(G),D;A	92a,H;A(H)(D*1),P;J	P,F;Z	aj;Y	M,M;U	ak;aj:B	104a,H;A(H)(D*1),N;A	F,P;B	G,F;A$8455890,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn25110(SB);L 24a,F
B	m+0(FP),D
B	32(D),H;K	F,F;AB	R8B;Q	R8B,M;B	D,G;B	H,D;A	92a,H;ak:K	M,M;Z	al
A	l0+8(FP),M
U	bg;al:A	80a,F;A	84a,G;A	H,P
A	l0+8(FP),M
B	D,H
B	m+0(FP),D
am:C	2163(M),R;Q(R)(H*1),E;J	E,$2;V	aq;A	R,88a;B	D,F;A$8924402,N;B F,(d);A N,8a;T ·gcasmFwdFn37997(SB);L 16a,F
B	m+0(FP),G
B	32(G),D;A	92a,H;A(H)(D*1),P;J	P,F;Z	an;Y	M,M;U	ao;an:B	104a,H;A(H)(D*1),N;A	F,P;B	G,F;A$8924402,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn25110(SB);L 24a,F
B	m+0(FP),D
B	32(D),H;K	F,F;AB	R8B;Q	R8B,M;B	D,G;B	H,D;A	92a,H;ao:K	M,M;Z	ap
A	l0+8(FP),M
U	bg;ap:A	88a,P;Q(D)(P*1),E;A	80a,F;A	84a,G;A	H,P
A	l0+8(FP),M
B	D,H
B	m+0(FP),D
aq:Q	R10B,R;J	R,$3;V	au;B	D,F;A$8924402,N;B F,(d);A N,8a;T ·gcasmFwdFn37997(SB);L 16a,F
B	m+0(FP),G
B	32(G),D;A	92a,H;A(H)(D*1),P;J	P,F;Z	ar;Y	M,M;U	as;ar:B	104a,H;A(H)(D*1),N;A	F,P;B	G,F;A$8924402,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn25110(SB);L 24a,F
B	m+0(FP),D
B	32(D),H;K	F,F;AB	R8B;Q	R8B,M;B	D,G;B	H,D;A	92a,H;as:K	M,M;Z	at
A	l0+8(FP),M
U	bg;at:A	80a,F;A	84a,G;A	H,P
A	l0+8(FP),M
B	D,H
B	m+0(FP),D
au:C	279(M),R;Q(R)(H*1),H;AE$1,H;AH	ay;B	D,F;A$8826541,N;B F,(d);A N,8a;T ·gcasmFwdFn37997(SB);L 16a,F
B	m+0(FP),G
B	32(G),D;A	92a,H;A(H)(D*1),P;J	P,F;Z	av;Y	M,M;U	aw;av:B	104a,H;A(H)(D*1),N;A	F,P;B	G,F;A$8826541,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn25110(SB);L 24a,F
B	m+0(FP),D
B	32(D),H;K	F,F;AB	R8B;Q	R8B,M;B	D,G;B	H,D;A	92a,H;aw:K	M,M;Z	ax
A	l0+8(FP),M
U	bg;ax:B	G,D;ay:B	D,F;A$8724337,N;B F,(d);A N,8a;T ·gcasmFwdFn37997(SB);L 16a,F
B	m+0(FP),G
B	32(G),D;A	92a,H;A(H)(D*1),P;J	P,F;Z	az;Y	M,M;U	b0;az:B	104a,H;A(H)(D*1),N;A	F,P;B	G,F;A$8724337,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn25110(SB);L 24a,F
B	m+0(FP),D
B	32(D),H;K	F,F;AB	R8B;Q	R8B,M;B	D,G;B	H,D;A	92a,H;b0:K	M,M;Z	b1
A	l0+8(FP),M
U	bg;b1:
A	l1+12(FP),D
J	D,$20;AP	b4;B	G,F;A$8857894,N;B F,(d);A N,8a;T ·gcasmFwdFn37997(SB);L 16a,F
B	m+0(FP),G
B	32(G),D;A	92a,H;A(H)(D*1),P;J	P,F;Z	b2;Y	M,M;U	b3;b2:B	104a,H;A(H)(D*1),N;A	F,P;B	G,F;A$8857894,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn25110(SB);L 24a,F
B	m+0(FP),D
B	32(D),H;K	F,F;AB	R8B;Q	R8B,M;B	D,G;B	H,D;A	92a,H;b3:K	M,M;Z	b4
A	l0+8(FP),M
U	bg;b4:B	G,F;A$8725768,N;B F,(d);A N,8a;T ·gcasmFwdFn37997(SB);L 16a,F
B	m+0(FP),G
B	32(G),D;A	92a,H;A(H)(D*1),P;J	P,F;Z	b5;Y	M,M;U	b6;b5:B	104a,H;A(H)(D*1),N;A	F,P;B	G,F;A$8725768,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn25110(SB);L 24a,F
B	m+0(FP),D
B	32(D),H;K	F,F;AB	R8B;Q	R8B,M;B	D,G;B	H,D;A	92a,H;b6:K	M,M;V	b9;B	G,F;A$8957696,N;B F,(d);A N,8a;T ·gcasmFwdFn37997(SB);L 16a,F
B	m+0(FP),G
B	32(G),D;A	92a,H;A(H)(D*1),P;J	P,F;Z	b7;Y	M,M;U	b8;b7:B	104a,H;A(H)(D*1),N;A	F,P;B	G,F;A$8957696,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn25110(SB);L 24a,F
B	m+0(FP),D
B	32(D),H;K	F,F;AB	R8B;Q	R8B,M;B	D,G;B	H,D;A	92a,H;b8:K	M,M;Z	bc;b9:
A	l0+8(FP),M
C	1075(M),R;Q(R)(D*1),R;AE$1,R;AH	ba;A$1,F;U	bb;ba:C	1576(M),H;A(H)(D*1),N;C	1580(M),H;A(H)(D*1),D;B	G,F;A	D,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn24798(SB);L 16a,F
B	m+0(FP),D
B	32(D),H;B	D,G
A	l0+8(FP),M
B	H,D;A	92a,H;bb:K	F,F;Z	bg;U	bd;bc:
A	l0+8(FP),M
bd:A	80a,R;K	R,R;Z	be;A	84a,M;X$-16,M;A(D)(M*1),M;A(D)(H*1),P;B	G,F
A	l2+16(FP),N
A	M,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn25394(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	bi;K	F,F;V	bj;B	D,F
A	l2+16(FP),N
A$9835949,G;A$3,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn25394(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	bi;B	32(D),G;U	bf;be:A	76a,P;A	P,H;A	72a,M;A	M,(D)(H*1);B	G,F
A	l2+16(FP),N
A$9834883,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn25396(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	bi;B	32(D),G;bf:K	F,F;V	bj
A	l0+8(FP),M
B	G,D
B	m+0(FP),G
bg:A	60a,H;X$4,H;A(H)(D*1),H;K	H,H;V	a4;B	G,F
A	l1+12(FP),G
A	M,N;A	84a,H
A	l2+16(FP),P
A	76a,M;A	68a,R;A	64a,E;bh:t	E;J	R,E;V	a3;U	bk;bi:Y	F,F
A F,r0+24(FP)
r
bj:A	84a,G;A	G,80(D)
A F,r0+24(FP)
r
bk:B	F,D;Y	F,F;U	bj;bl:AD	M;bm:A	E,I;Q(H)(I*1),I;J	I,$32;AB	R12B;Q	R12B,O;J	I,$9;AB	R11B;Q	R11B,I;K	O,I;V	bn;A	M,(H)(P*1);t	E;A	E,(H)(R*1);K	M,M;V	bl;U	ai;bn:A(H)(R*1),E;U	bp;bo:AD	M;bp:C(M)(E*1),I;A	I,I;Q(H)(I*1),I;J	I,$32;AB	R12B;Q	R12B,O;J	I,$9;AB	R11B;Q	R11B,I;K	O,I;V	ai;A	M,(H)(P*1);K	M,M;V	bo;U	ai;bq:A	I,N;br:C(N)(R*1),I;A	I,O;Q(M)(O*1),O;K	O,O;Z	bs;J	O,$58;Z	bs;C	1(N),I;J	F,I;AH	bq;A$1,N;U	bu;bs:K	N,N;V	bt;A$2,N;U	bu;bt:A(M)(D*1),R;A	R,(M)(H*1);C-12(G),R;A	N,(M)(R*1);A	I,(M)(D*1);Y	N,N;bu:K	N,N;Z	bv;B	P,G;B	M,D
A	l0+8(FP),M
U	bg;bv:A(M)(D*1),R;A	R,I;Q(M)(I*1),I;J	I,$58;V	bw;t	R;A	R,(M)(D*1);Y	N,N;U	bx;bw:A$5,N;bx:K	N,N;Z	by;B	P,G;B	M,D
A	l0+8(FP),M
U	bg;by:C-28(G),R;A	R,R;A(M)(D*1),I;B$0,(M)(R*1);Y	N,N;U	c0;bz:A	84a,G;A	E,N;A	72a,E;c0:C(N)(I*1),O;A	O,S;Q(M)(S*1),S;L	S,W;B	W,G;A$1,E;q	G,E;K$9217,E;Z	c1;J	S,$13;Aw	R10B;Q	R10B,E;U	c2;c1:Y	E,E;c2:K	E,E;V	c3;C	1(N),E;J	F,E;AH	bz;A	84a,G;U	c5;c3:K	N,N;V	c4;A	84a,G;U	c5;c4:A(M)(D*1),G;A	G,(M)(R*1);A	84a,G;C-24(G),E;A	N,(M)(E*1);A	O,(M)(D*1);c5:C-24(G),D;A(M)(D*1),E;K	E,E;Z	cb;A(M)(R*1),I;AD	E;U	c7;c6:AD	E;c7:A	I,O;Q(M)(O*1),O;J	O,$32;AB	R13B;Q	R13B,S;J	O,$9;AB	R12B;Q	R12B,O;K	S,O;V	c8;A	E,(M)(D*1);t	I;A	I,(M)(R*1);K	E,E;V	c6;U	cb;c8:A(M)(R*1),R;U	ca;c9:AD	E;ca:C(E)(R*1),I;A	I,I;Q(M)(I*1),I;J	I,$32;AB	R12B;Q	R12B,O;J	I,$9;AB	R11B;Q	R11B,I;K	O,I;V	cb;A	E,(M)(D*1);K	E,E;V	c9;cb:A(M)(D*1),D;K	D,D;V	cc;B	P,G;B	M,D
A	l0+8(FP),M
U	bg;cc:B	P,D;B	M,H;Y	F,F;U	ah

TEXT ·Fn24899(SB),$96-28
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
A	80(F),D;A	96(F),H;A	D,P;n	H,D;J	D,$65536;AU	a0;T Hp44(SB);U	b2;a0:
B	F,m+0(FP)
A	N,l0+8(FP)
A	G,l1+12(FP)
A	P,84a;B	32(F),D;C-16(P),H;A	H,60a;A	H,80(F);C	16(N),H;A(H)(D*1),N;A	N,72a;A$8746239,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn25192(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	al;A	F,64a;B	D,F
A	l0+8(FP),N
A$8398622,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn24524(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	al;A	64a,G;K	G,G;V	a1;A$2,F;U	ak;a1:K	F,F;V	a2;Y	F,F;U	ak;a2:A	F,76a;B	32(D),M
A	l0+8(FP),N
C	1072(N),R;A(R)(M*1),R
A	l1+12(FP),E
K	E,E;Z	a6;AE$30,R;AH	a5;C	2064(N),H;A(H)(M*1),H;K	H,H;Z	a3;X$4,H;A(H)(M*1),H;K	H,H;AW	a5;B	·_consts+904(SB),H;A(M)(H*1),H;K	H,H;AJ	a4;U	a5;a3:B	·_consts+904(SB),H;A(M)(H*1),H;K	H,H;AW	a5;a4:B	D,F;A$8530194,G;Y	P,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn24494(SB)
B	m+0(FP),F
J	40(F),$0;V	al;B	32(F),M;A	76a,F
B	m+0(FP),D
A	l1+12(FP),E
a5:A	72a,H;K	H,H;Z	aj;X$440,H;AA$4,(M)(H*1);U	aj;a6:AE$0,R;AH	a7;Y	E,E;U	aj;a7:C	28(F),R;A(R)(M*1),R;K	R,R;V	a8;C	8(F),R;A(M)(R*1),R;K	R,R;V	ab;C	12(F),R;A(R)(M*1),R;K	R,R;Z	a9;U	ab;a8:C	128(N),R;B(M)(R*1),R;AN	R,R;AJ	ab;a9:C	2166(N),R;Q(M)(R*1),R;AE$0,R;AF	ab;C	496(N),R;A(M)(R*1),R;K	R,R;V	aa;Y	E,E;U	aj;aa:X$8,R;A(M)(R*1),R;K	R,R;V	ab;Y	E,E;U	aj;ab:C	2166(N),R;Q(M)(R*1),R;AE$0,R;AF	ad;C	496(N),R;A(M)(R*1),R;K	R,R;V	ac;A$10,H;U	af;ac:X$8,R;A(M)(R*1),R;K	R,R;V	ad;A$10,H;U	af;ad:A	60a,H;A	H,R;A$9844351,(M)(R*1);B	D,F;A$8635152,P;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn24833(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	al;B	32(D),M;K	F,F;Z	ae;A	F,E;A	76a,F;U	aj;ae:A	76a,F;A	64a,G
A	l0+8(FP),N
A$12,H;af:C	128(G),R;A	R,80a;A	H,(M)(R*1);U	ah;ag:A	64a,G
A	l0+8(FP),N
ah:B	D,F;A$1,P;Y	H,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn24830(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	al;B	32(D),M;A	80a,R;A(R)(M*1),E;K	E,E;Z	ai;K	F,F;Z	ag;A	F,E;A	76a,F;U	aj;ai:A	F,E;A	76a,F;aj:C	4(F),H;B	·_consts+896(SB),P;f	M,P;L(P),P;B	64(D),R;A(H)(M*1),N;j	R,P;AC	b1;B	56(D),M;z$4,P;B(P)(M*1),R;B	8(P)(M*1),P;B	Ty0(SB),M;j	R,M;V	b0;A	H,80a;A	E,68a;B(P),G;B	D,F;B	P,D;g$-32;T	G;g$32
B	m+0(FP),F
J	40(F),$0;V	al;B	32(F),H;A	80a,P;A$0,(H)(P*1);A	76a,P;C	8(P),M;B	·_consts+896(SB),R;f	H,R;L(R),R;B	64(F),E;A(M)(H*1),N;j	E,R;AC	az;B	56(F),H;z$4,R;B(R)(H*1),E;B	8(R)(H*1),D;B	Ty0(SB),H;j	E,H;V	ay;A	M,80a;B(D),G;g$-32;T	G;g$32
B	m+0(FP),F
J	40(F),$0;V	al;B	32(F),H;A	80a,P;A$0,(H)(P*1);A	76a,P;C	12(P),M;B	·_consts+896(SB),R;f	H,R;L(R),R;B	64(F),E;A(M)(H*1),N;j	E,R;AC	ax;B	56(F),H;z$4,R;B(R)(H*1),E;B	8(R)(H*1),D;B	Ty0(SB),H;j	E,H;V	aw;A	M,80a;B(D),G;g$-32;T	G;g$32
B	m+0(FP),F
J	40(F),$0;V	al;B	32(F),H;A	80a,P;A$0,(H)(P*1);A	76a,P;C	16(P),M;B	·_consts+896(SB),R;f	H,R;L(R),R;B	64(F),E;A(M)(H*1),N;j	E,R;AC	av;B	56(F),H;z$4,R;B(R)(H*1),E;B	8(R)(H*1),D;B	Ty0(SB),H;j	E,H;V	au;A	M,80a;B(D),G;g$-32;T	G;g$32
B	m+0(FP),F
J	40(F),$0;V	al;B	32(F),H;A	80a,P;A$0,(H)(P*1);A	76a,P;C	20(P),M;B	·_consts+896(SB),R;f	H,R;L(R),R;B	64(F),E;A(M)(H*1),N;j	E,R;AC	at;B	56(F),H;z$4,R;B(R)(H*1),E;B	8(R)(H*1),D;B	Ty0(SB),H;j	E,H;V	as;A	M,80a;B(D),G;g$-32;T	G;g$32
B	m+0(FP),F
J	40(F),$0;V	al;B	32(F),H;A	80a,P;A$0,(H)(P*1);A	76a,P;C	24(P),M;B	·_consts+896(SB),R;f	H,R;L(R),R;B	64(F),E;A(M)(H*1),N;j	E,R;AC	ar;B	56(F),H;z$4,R;B(R)(H*1),E;B	8(R)(H*1),D;B	Ty0(SB),H;j	E,H;V	aq;A	M,80a;B(D),G;g$-32;T	G;g$32
B	m+0(FP),F
J	40(F),$0;V	al;B	32(F),H;A	80a,P;A$0,(H)(P*1);A	76a,P;C	28(P),M;B	·_consts+896(SB),R;f	H,R;L(R),R;B	64(F),E;A(M)(H*1),N;j	E,R;AC	ap;B	56(F),H;z$4,R;B(R)(H*1),E;B	8(R)(H*1),D;B	Ty0(SB),H;j	E,H;V	ao;A	M,80a;B(D),G;g$-32;T	G;g$32
B	m+0(FP),F
J	40(F),$0;V	al;B	32(F),H;A	80a,P;A$0,(H)(P*1);A	76a,P;C	32(P),M;B	·_consts+896(SB),R;f	H,R;L(R),R;B	64(F),E;A(M)(H*1),N;j	E,R;AC	an;B	56(F),H;z$4,R;B(R)(H*1),E;B	8(R)(H*1),D;B	Ty0(SB),H;j	E,H;V	am;A	M,80a;B(D),G;g$-32;T	G;g$32
B	m+0(FP),G
J	40(G),$0;V	al;B	32(G),D;A	80a,N;A$0,(D)(N*1);A	76a,N;A	N,H;A$0,(D)(H*1);X$40,N;Q(N)(D*1),H;k$254,H;u	SIB,(D)(N*1);B	G,D;A	68a,F;ak:A	84a,G;A	G,80(D)
A F,r0+24(FP)
r
al:Y	F,F
A F,r0+24(FP)
r
am:B	E,F;B	H,N;B	Ty1(SB),G;T	Tsig(SB);an:T	Tbnd(SB);ao:B	E,F;B	H,N;B	Ty1(SB),G;T	Tsig(SB);ap:T	Tbnd(SB);aq:B	E,F;B	H,N;B	Ty1(SB),G;T	Tsig(SB);ar:T	Tbnd(SB);as:B	E,F;B	H,N;B	Ty1(SB),G;T	Tsig(SB);at:T	Tbnd(SB);au:B	E,F;B	H,N;B	Ty1(SB),G;T	Tsig(SB);av:T	Tbnd(SB);aw:B	E,F;B	H,N;B	Ty1(SB),G;T	Tsig(SB);ax:T	Tbnd(SB);ay:B	E,F;B	H,N;B	Ty1(SB),G;T	Tsig(SB);az:T	Tbnd(SB);b0:B	R,F;B	M,N;B	Ty1(SB),G;T	Tsig(SB);b1:T	Tbnd(SB);b2:U	b2

TEXT ·Fn25210(SB),$64-20
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
B	32(F),D;A	80(F),H;C-80(H),M;A	M,80(F);C	36(N),R;A(R)(D*1),R;K	R,R;Z	ag
B	F,m+0(FP)
A	H,52a;J	R,$1;V	a4;K	G,G;Z	ag;C	1075(G),M;Q(D)(M*1),M;AE$6,M;AH	ag;C	2064(G),M;A(D)(M*1),M;K	M,M;Z	a0;X$4,M;A(D)(M*1),M;K	M,M;AW	ag;B	·_consts+912(SB),M;A(D)(M*1),M;K	M,M;AJ	a1;U	ag;a0:B	·_consts+912(SB),M;A(D)(M*1),M;K	M,M;AW	ag;a1:C	24(N),M;Q(D)(M*1),M;A	M,R;k$15,M;J	M,$10;AK	a2;B	·_consts+920(SB),E;C(E)(M*4),M;A	M,M;A(D)(M*1),M;U	a3;a2:A$9335120,M;a3:C-12(H),E;A	M,(D)(E*1);C-16(H),M;A	P,(D)(M*1);C-8(H),M;C-16(H),P;s	R9B,H;K	H,H;A$9844351,H;A$9265103,R;Ad	R,H;A	H,(D)(M*1);A	G,N;A$9158483,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn24502(SB)
B	m+0(FP),D
J	40(D),$0;V	ae;B	D,F;A	52a,H;U	ag;a4:C	40(N),E;A(E)(D*1),E;J	E,R;AW	a9;K	G,G;Z	ag;C	1075(G),I;Q(D)(I*1),I;AE$6,I;AH	ag;C	2064(G),I;A(D)(I*1),I;K	I,I;Z	a5;X$4,I;A(D)(I*1),I;K	I,I;AW	ag;B	·_consts+912(SB),I;A(D)(I*1),I;K	I,I;AJ	a6;U	ag;a5:B	·_consts+912(SB),I;A(D)(I*1),I;K	I,I;AW	ag;a6:C	24(N),I;Q(D)(I*1),I;A	I,O;k$15,I;J	I,$10;AK	a7;B	·_consts+920(SB),S;C(S)(I*4),I;A	I,I;A(D)(I*1),I;U	a8;a7:A$9335120,I;a8:C-64(H),S;A	S,S;A	E,(D)(S*1);C-68(H),E;A	R,(D)(E*1);C-76(H),R;A	I,(D)(R*1);A	M,R;A	P,(D)(R*1);X$-72,H;s	R12B,R;K	R,R;A$9844351,R;A$9265103,E;Ad	E,R;A	R,(D)(H*1);A	G,N;A$9534707,G;A	M,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn24502(SB)
B	m+0(FP),D
J	40(D),$0;V	ae;B	D,F;A	52a,H;U	ag;a9:K	G,G;Z	ag;C	1075(G),M;Q(D)(M*1),M;AE$6,M;AH	ag;C	2064(G),M;A(D)(M*1),M;K	M,M;Z	aa;X$4,M;A(D)(M*1),M;K	M,M;AW	ag;B	·_consts+912(SB),M;A(D)(M*1),M;K	M,M;AJ	ab;U	ag;aa:B	·_consts+912(SB),M;A(D)(M*1),M;K	M,M;AW	ag;ab:C	24(N),M;Q(D)(M*1),M;A	M,R;k$15,M;J	M,$10;AK	ac;B	·_consts+920(SB),E;C(E)(M*4),M;A	M,M;A(D)(M*1),M;U	ad;ac:A$9335120,M;ad:C	8(N),E;B(E)(D*1),E;C	16(N),I;B(I)(D*1),I;C-24(H),O;A	O,O;B	I,(D)(O*1);C-32(H),I;A	I,I;B	E,(D)(I*1);C-44(H),E;A	M,(D)(E*1);C-48(H),M;A	P,(D)(M*1);C-40(H),M;C-48(H),P;s	R9B,H;K	H,H;A$9844351,H;A$9265103,R;Ad	R,H;A	H,(D)(M*1);A	G,N;A$9160474,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn24502(SB)
B	m+0(FP),D
J	40(D),$0;Z	af;ae:
r
af:B	D,F;A	52a,H;ag:A	H,80(F)
r

TEXT ·Fn25248(SB),$144-20
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
B	32(F),D;A	80(F),H;C-304(H),M;A	M,80(F);C	40(N),R;A(R)(D*1),E;K	E,E;Z	a0;C	4(E),I;Q(I)(D*1),I;AE$3,I;AF	a1;a0:C	20(N),I;A(I)(D*1),I;K	I,I;Z	aa;X$164,I;K	E,E;U	a2;a1:C	128(E),I;K	E,E;a2:
B	F,m+0(FP)
A	N,l0+8(FP)
A	G,l1+12(FP)
A	P,l2+16(FP)
A	H,104a;A	M,100a;A	R,132a;A	I,88a;Z	a3;n$-128,E;J	I,E;V	a3;A$3,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn24447(SB)
B	m+0(FP),F
J	40(F),$0;V	a8;B	32(F),D
A	l1+12(FP),G
A	l0+8(FP),N
A	104a,H
A	l2+16(FP),P
A	100a,M;A	132a,R;A	88a,I;a3:K$3,G;Z	a9;C-280(H),G;A	G,76a;C	4(P),G;A	G,128a;A(D)(G*1),N;A	N,72a;B F,(d);A N,8a;T ·gcasmFwdFn37997(SB);L 16a,F
B	m+0(FP),G
B	32(G),D;A	104a,H;C-276(H),P;A	F,(D)(P*1);A	76a,M;A	M,M;A	72a,R;A	R,(D)(M*1);C-270(H),M;u$65,(D)(M*1)
A	l2+16(FP),R
X$20,R;l(R)(D*1),E;C-272(H),I;AZ	E,(D)(I*1);B	·_consts+928(SB),E;f	D,E;L(E),E;B	64(G),O;A(P)(D*1),D;j	O,E;AC	ap;B	56(G),O;z$4,E;B(E)(O*1),F;B	8(E)(O*1),E;B	Ty7(SB),N;j	F,N;V	ao;A	P,124a;A	M,120a;A	R,116a;A	I,112a;B(E),H;C	40(D),P;B	G,F;A$1,N;A	P,G;B	E,D;g$-40;T	H;g$40
B	m+0(FP),H
J	40(H),$0;V	a8;K	F,F;Z	a5;A	F,96a;B	32(H),D;C	28(F),M;A$1,(D)(M*1);A	124a,M;A(M)(D*1),P;C	24(F),R;A	P,(D)(R*1);A	112a,R;l(R)(D*1),E;C	32(F),I;AZ	E,(D)(I*1);K	P,P;Z	a4;A	104a,M;X$-280,M;A(M)(D*1),G;C	37(F),N;B	H,F;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB)
B	m+0(FP),H
a4:
A	l0+8(FP),N
X$1096,N;A	N,80a;B	H,F;B F,(d);A N,8a;T ·gcasmFwdFn25425(SB)
B	m+0(FP),F
B	32(F),G
A	l0+8(FP),N
C	1104(N),D;B(D)(G*1),D;A	96a,H;C	16(H),P;B	D,(G)(P*1);A	80a,D;A	D,D;B(D)(G*1),D;C	8(H),P;B	D,(G)(P*1);U	a6;a5:
A	l0+8(FP),N
A	F,H
B	m+0(FP),F
a6:A	H,G
A	l1+12(FP),P
Y	H,H;A	H,M;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn25246(SB);L 32a,F
B	m+0(FP),D
J	40(D),$0;V	a8;B	32(D),M;K	F,F;Z	a7;A	F,84a;A	120a,R;Q(R)(M*1),R;A	104a,H;C-268(H),E;u	R9B,(M)(E*1);C-268(H),R;A	R,108a;C-280(H),E;A	124a,I;A(I)(M*1),I;A	R,O;AA$1,R;A(E)(M*1),E;J	I,$254;A$254,S;Al	S,I;K	I,I;Z	ab;C-1(I),S;A	R,G;U	am;a7:B	D,F
A	l0+8(FP),N
A	104a,H;A	132a,R;A	88a,I;B	M,D;U	a9;a8:
r
a9:A(D)(R*1),D;K	D,D;Z	aa;n$-128,D;J	I,D;V	aa;A$3,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn24449(SB)
B	m+0(FP),D
J	40(D),$0;V	a8;B	D,F;A	104a,H;aa:A	H,80(F)
r
ab:A	I,92a;A	112a,E;l(E)(M*1),E;C-288(H),O;A	E,(M)(O*1);C(I)(R*1),N;X$-288,H;B	D,F;A$7,G;A$8444654,P;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn24725(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a8;B	32(D),M;A	92a,R;C(R)(F*1),P;C	2(P),P;A	104a,R;X$-4,R;A	P,(M)(R*1);B	D,F;A	88a,N;A	108a,G;A	84a,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn24533(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a8;B	32(D),H;K	F,F;Z	ai;C	28(F),M;A(M)(H*1),R;A	R,(H)(M*1)
A	l0+8(FP),N
C	1075(N),M;Q(M)(H*1),M;AE$6,M;AF	ac;B	D,F;A	132a,R;A	88a,I;B	H,D;A	104a,H;U	a9;ac:C	2064(N),M;A(M)(H*1),M;K	M,M;Z	ae;X$4,M;A(M)(H*1),M;K	M,M;AJ	ad;B	D,F;A	132a,R;A	88a,I;B	H,D;A	104a,H;U	a9;ad:B	·_consts+936(SB),M;A(H)(M*1),M;K	M,M;AJ	af;B	D,F;A	132a,R;A	88a,I;B	H,D;A	104a,H;U	a9;ae:B	·_consts+936(SB),M;A(H)(M*1),M;K	M,M;AJ	af;B	D,F;A	132a,R;A	88a,I;B	H,D;A	104a,H;U	a9;af:A	128a,M;A(M)(H*1),M;A	116a,R;l(R)(H*1),R
A	l1+12(FP),E
J	E,$7;AK	ag;B	·_consts+952(SB),I;C(I)(E*4),E;A	E,E;A(E)(H*1),E;U	ah;ag:A$9335120,E;ah:A	104a,I;C-296(I),O;A	E,(H)(O*1);C-300(I),E;A	R,(H)(E*1);A	100a,P;A	P,R;A	M,(H)(R*1);B	D,F;A$8607800,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn24497(SB)
B	m+0(FP),F
J	40(F),$0;V	a8;B	32(F),D
A	l0+8(FP),N
A	104a,H;A	132a,R;A	88a,I;U	a9;ai:A	84a,G;A	G,G;A(G)(H*1),N;B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn24373(SB)
B	m+0(FP),F
J	40(F),$0;V	a8;B	32(F),H;f	·_consts+896(SB),H;L(H),H;B	64(F),P;j	P,H;AC	ak;B	56(F),P;z$4,H;B(H)(P*1),M;B	8(H)(P*1),D;B	Ty0(SB),N;j	M,N;V	aj;B(D),G;A	84a,N;g$-40;T	G;g$40
B	m+0(FP),F
J	40(F),$0;V	a8;B	32(F),D
A	l0+8(FP),N
A	104a,H;A	132a,R;A	88a,I;U	a9;aj:B	M,F;B	Ty1(SB),G;T	Tsig(SB);ak:T	Tbnd(SB);al:t	R;t	E;AD	S;am:A	E,W;Q(W)(M*1),N;B	·_consts+944(SB),P;X	P,N;Q(N)(M*1),N;A	R,P;u	BL,(M)(P*1);Q(W)(M*1),W;K	W,W;Z	an;K	S,S;V	al;A	G,R;U	ab;an:A	G,R;U	ab;ao:B	Ty1(SB),G;T	Tsig(SB);ap:T	Tbnd(SB);Af	F,F

TEXT ·Fn27173(SB),$168-28
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
L l3+20(FP),H
B	32(F),D;B	·_consts+960(SB),M;X	N,M;Q(M)(D*1),M;K	M,M;Z	ab
B	F,m+0(FP)
A	N,l0+8(FP)
A	H,l3+20(FP)
C	480(N),M;A(M)(D*1),M;A	G,R;A(R)(D*1),R;n	R,M;C	4048(G),E;A(D)(E*1),E;A(E)(D*1),E;A	E,I;Q(I)(D*1),I;B	·_consts+968(SB),O;X	I,O;Q(O)(D*1),O;C	484(N),S;A	S,148a;A(S)(D*1),W;A	W,92a;C	4(G),H;A(H)(D*1),H;n	H,W;B	·_consts+976(SB),S;X	S,I;Q(I)(D*1),I;A	92a,S;Aq	S,R;B	·_consts+984(SB),F;X	N,F;Q(F)(D*1),F;X	H,R;A	R,88a;J	O,M;AR	M,O;A	O,104a;J	I,W;AR	W,I;A	I,100a;K	F,F;V	a1;B	D,152a;C	216(N),H;A(H)(D*1),H;X$80,H;B	·_consts+992(SB),M;X	N,M;A(D)(M*1),M;A(H)(D*1),H;K	M,M;Z	a0;A	H,128a;A	M,124a;K	O,O;A$0,E;AR	O,E;A	R,F;U	b8;a0:X	R,H;K	O,O;A$0,G;AR	O,G;U	ay;a1:K	P,P;Z	a2;B	·_consts+1000(SB),M;X	N,M;Q(M)(D*1),M;K	M,M;V	a3;Y	F,F;U	ac;a2:C	132(E),M;Q(M)(D*1),M;K	M,M;V	a9;a3:B	·_consts+1008(SB),M;X	N,M;Q(D)(M*1),M;K	M,M;Z	a8;C	4056(G),H;C	4060(G),M;A(M)(D*1),M;A(H)(D*1),H;K	M,M;Z	a4;X$155,M;l(M)(D*1),M;w$3,M;k$1,M;U	a5;a4:Y	M,M;a5:
A	G,l1+12(FP)
A	E,96a;B	·_consts+1016(SB),W;X	G,W;A(W)(D*1),W;K	H,H;Z	a6;X$155,H;l(H)(D*1),D;w$3,D;k$1,D;U	a7;a6:Y	D,D;a7:X	D,D;C(D)(D*2),D;X	W,D;A	D,144a;C(M)(M*1),H;C(H)(H*2),H;A	H,140a;C(D)(H*1),G;C	12490(G),G;A	G,112a
A	l3+20(FP),N
X$8,N
B	m+0(FP),F
A$2,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn27039(SB);L 24a,F
B	m+0(FP),D
B	32(D),H
A	l3+20(FP),P
C	32(P),M;Q(M)(H*1),M;A	140a,R;A	144a,E;X	E,R;K	M,M;Z	al;B	·_consts+1024(SB),M;X	R,M;l(H)(M*1),M;A	M,E;w$4,M;X$4,M;A	112a,G;Y	N,N;U	au;a8:
B	m+0(FP),F
A	l3+20(FP),P
Y	H,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn27179(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	ad;B	32(D),H;U	ah;a9:B	·_consts+1008(SB),M;X	N,M;Q(D)(M*1),M;K	M,M;Z	aa;C	155(E),M;l(D)(M*1),E;k$65527,E;AZ	E,(D)(M*1);aa:
B	m+0(FP),F
A	l3+20(FP),P
A$1,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn27179(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	ad;B	32(D),H
A	l0+8(FP),M
X$216,M;A(M)(H*1),M;X$80,M;A(M)(H*1),H;Q	AL,F;A	F,116a;A	88a,M;X	M,H;A	104a,M;K	M,M;A$0,R;AR	M,R;A	92a,M;A	100a,P;U	af;ab:Y	F,F;ac:
A F,r0+24(FP)
r
ad:Y	F,F
A F,r0+24(FP)
r
ae:X	M,H;AD	R;af:K	R,R;Z	ag;K	P,P;Z	ae;A	R,60a;A	H,64a;A	H,N;A	F,G;B	D,F;B F,(d);A N,8a;A G,12a;A P,16a;T Hp6(SB);A	116a,F
B	m+0(FP),D
A	64a,H;A	100a,P;A	92a,M;A	60a,R;U	ae;ag:
A F,r0+24(FP)
r
ah:
A	l0+8(FP),M
X$216,M;A(H)(M*1),M;X$80,M;A(H)(M*1),H;Q	AL,G;A	G,120a;A	88a,M;X	M,H;A	104a,M;K	M,M;A$0,R;AR	M,R;A	92a,M;A	100a,P;U	aj;ai:X	M,H;AD	R;aj:K	R,R;Z	ak;K	P,P;Z	ai;A	R,132a;A	H,136a;B	D,F;A	H,N;B F,(d);A N,8a;A G,12a;A P,16a;T Hp6(SB);A	120a,G
B	m+0(FP),D
A	136a,H;A	100a,P;A	92a,M;A	132a,R;U	ai;ak:A	G,F;U	ac;al:A	F,M;q$3,F;k$8,F;A	96a,R;X$155,R;l(R)(H*1),E;k$65527,E;AA	E,F;AZ	F,(H)(R*1);AE$0,M;AH	an;B	·_consts+992(SB),M
A	l0+8(FP),R
X	R,M;A(H)(M*1),M;K	M,M;V	am;A	100a,P;A	104a,E;A	88a,S;Y	G,G;U	as;am:A	104a,E;K	E,E;A$0,I;AR	E,I;A	100a,P;K	P,P;A$0,O;AR	P,O;A	O,108a;A	88a,S;A	148a,W;Y	F,F;A$2147483647,G;U	ap;an:B	D,F
A	l0+8(FP),N
A	l1+12(FP),G
Y	H,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn27179(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	ad;B	32(D),H;U	ah;ao:t	F;A	108a,O;ap:J	F,I;Z	as;C(M)(S*1),N;U	ar;aq:A(W)(H*1),D;Aq	F,D;X	N,D;A	D,D;Q(D)(H*1),D;t	N;AD	O;J	G,D;Aj	G,D;A	D,G
B	m+0(FP),D
ar:K	O,O;V	aq;U	ao;as:A	G,F;U	ah;at:t	N;C	2(O),G;au:A	G,I;s	AL,O;l(I)(H*1),S;J	N,O;AU	av;A	G,80a;C-32768(S),O;As	O;L	M,W;B	W,G;AV	G,O;X	S,O;A	O,W;A	80a,O;U	aw;av:L	M,W;A	G,O;B	W,G;A	S,W;w	G,S;n	S,W;aw:AZ	W,(H)(I*1);K	N,N;V	at;B	·_consts+1024(SB),M;X	R,M;l(H)(M*1),R;J	E,$32;SETCS	R10B;Q	R10B,E;X	E,R;AZ	R,(H)(M*1);U	al;ax:X	S,H;AD	G;ay:K	G,G;Z	az;K	I,I;Z	ax;A	G,72a;A	H,68a
B	m+0(FP),F
A	H,N;Y	G,G;A	I,P;B F,(d);A N,8a;A G,12a;A P,16a;T Hp6(SB);A	72a,G;B	152a,D
A	l0+8(FP),N
A	68a,H;A	88a,R;A	100a,I;A	104a,O;A	92a,S;U	ax;az:B	·_consts+992(SB),G;X	N,G;A(D)(G*1),G;K	G,G;Z	b0;K	O,O;A$0,N;AR	O,N;K	I,I;A$0,H;AR	I,H;A	148a,P;Y	F,F;A$2147483647,M;U	b3;b0:Y	F,F;b1:
A F,r0+24(FP)
r
b2:t	F;A	I,H;b3:J	F,N;Z	b6;C(G)(R*1),E;A	H,I;U	b5;b4:A(P)(D*1),O;Aq	F,O;X	E,O;A	O,O;Q(O)(D*1),O;t	E;AD	H;J	M,O;Aj	M,O;A	O,M;b5:K	H,H;V	b4;U	b2;b6:A	M,F;U	b1;b7:X	S,R;AD	E;b8:K	E,E;Z	b9;K	I,I;Z	b7;A	E,76a;A	R,84a;C(R)(H*1),N;C(R)(M*1),G
B	m+0(FP),F
A	I,P;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB);A	88a,F;B	152a,D
A	l0+8(FP),N
A	128a,H;A	124a,M;A	84a,R;A	76a,E;A	100a,I;A	104a,O;A	92a,S;U	b7;b9:A	F,R;U	az

TEXT ·Fn29120(SB),$248-36
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
L l3+20(FP),H
L l4+24(FP),M
L l5+28(FP),R
L l6+32(FP),E
B	32(F),D;A	80(F),I;A	I,104a;C-16(I),O;A	O,80(F);C	4(E),O;A(O)(D*1),O;A	O,100a;C(N)(N*8),S;C(O)(S*8),W;C	8(W),W;A	W,W;A(W)(D*1),W;q$6,G;A	G,212a;C(O)(S*8),S;C	16(S),S;A	S,S;A(S)(D*1),S
A	l1+12(FP),M
C(S)(M*2),S;A	S,S;Au$1336,N,F;A	F,208a;C(O)(F*1),M;C	240(M),M;A	M,M;A	E,N;A(N)(D*1),N;A	N,72a;B	·_consts+1032(SB),I;X	N,I;B	·_consts+1040(SB),N;X	O,N;A(D)(N*1),N;A(D)(N*1),N;A	N,68a;X$155,N;l(D)(N*1),N;A	N,204a;k$7,N;C(O)(N*4),N;B	·_consts+1048(SB),F;C(N)(F*1),F;C	224(F),F;A	F,F;A(F)(D*1),F;X	G,W;A	W,180a;l(D)(S*1),S;AZ	S,58a;Q(M)(D*1),M;A	M,200a;Q(I)(D*1),I;K	F,F;Z	a0;A	G,N;Y	I,I;U	a9;a0:A	I,196a;L	R,F;A	G,N;B	F,G;A$1,I;q	G,I;K$399376,I;Z	a1;Y	I,I;U	a9;a1:K	M,M;V	a2;B	·_consts+1056(SB),I;X	O,I;B	·_consts+1064(SB),F;X	O,F;A(D)(F*1),F;Aq	P,F;X(D)(I*1),F;C(H)(F*1),I;A	I,I;Q(I)(D*1),I;U	a9;a2:
A	E,l6+32(FP)
A	204a,I;AE$7,I;AH	a3;A	68a,S;U	a4;a3:A	68a,S;C	16(S),G;f	D,G;s(G),G;K	G,G;AW	a6;a4:B	·_consts+1056(SB),G;X	O,G;A	G,192a;B	·_consts+1064(SB),N;X	O,N;A(D)(N*1),N;Au$1336,M,M;C(M)(O*1),F;C	248(F),F;A	F,F;f	D,F;L(F),F;C(M)(O*1),M;C	244(M),M;A	M,M;f	D,M;L(M),M;B	F,G;q	G,P;Aq	N,P;A	192a,W;X(D)(W*1),P;L	P,W;B	M,G;q	G,H;L	H,H;f	W,H;A	H,H;Q(H)(D*1),H;AE$7,I;AH	a5;A	H,I;A$1,D;U	a7;a5:C	16(S),M;f	M,D;s(D),D;K	D,D;SETGT	DL;Q	DL,D;A	H,I;U	a7;a6:C	3(S),I;Q(I)(D*1),I;B	·_consts+1072(SB),S;X	S,I;Q(I)(D*1),I;B	·_consts+1080(SB),S;X	S,I;Q(I)(D*1),I;Y	D,D;a7:A	I,64a
B	m+0(FP),F
A	R,N;A	D,G;A	196a,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn29115(SB);L 24a,F
B	m+0(FP),D
B	32(D),H;q$6,F;A	64a,M;Q	R8B,R;C(F)(R*4),R;B	·_consts+1088(SB),E;X	E,R;A(R)(H*1),R;K	R,R;V	a8;Y	M,M;a8:A	212a,N
A	l2+16(FP),P
A	l5+28(FP),R
A	l6+32(FP),E
A	100a,O;l	58a,S;A	180a,W;B	H,D;A	M,I
A	l3+20(FP),H
A	200a,M;a9:B	D,232a;Q	R11B,I;A	R,F;q$7,R;X$13,E;Q(E)(D*1),E;C(R)(I*8),R;C	25324160(R),R;K	E,E;V	bg;A	I,144a;A	R,140a;B	·_consts+1040(SB),E;X	O,E;A(D)(E*1),E;A	208a,W;C(W)(O*1),G;C	312(G),G;A	G,G;B	G,224a;A(D)(G*1),R;C(W)(O*1),W;C	316(W),W;A	W,W;B	W,216a;A(D)(W*1),G;A	G,108a;A(D)(E*1),E;A	E,112a;X	R,H;X	P,G;J	F,$1;AJ	ae;K	F,F;V	ad;A	H,H;Q(D)(H*1),R;w$3,R;B	·_consts+1112(SB),P;X	P,R;f	D,R;s(R),R;A	G,G;Q(D)(G*1),W;w$3,W;X	P,W;f	D,W;s(W),W;X	W,R;B	·_consts+1120(SB),W;X	W,R;f	D,R;s(R),R;A	104a,W;C-4(W),P;A	R,(D)(P*1)
A	l0+8(FP),R
K	R,R;V	ac;A	I,P
A	l4+24(FP),I
K	I,I;Z	c4;Q(D)(H*1),H;k$7,H;J	H,$4;AF	aa;A$4,H;aa:Q(D)(G*1),G;k$7,G;J	G,$4;AF	ab;A$4,G;ab:C(H)(H*4),H;X	G,H;B	·_consts+1224(SB),G;X	G,H;Q(H)(D*1),H;U	b4;ac:Q(D)(H*1),H;Q(D)(G*1),G;A	I,P
A	l4+24(FP),I
K	I,I;A$7,I;A$10,E;y	E,I;K	H,H;AB	R10B;Q	R10B,E;X	I,E;K	G,G;AB	R11B;Q	R11B,I;C(E)(I*1),H;A	112a,E
A	l4+24(FP),I
U	b4;ad:J	F,$1;V	ag;A	F,184a;Y	F,F;A	F,160a;Y	F,F;A	F,136a;A$1,F;A	F,132a;A	184a,F;U	cq;ae:J	F,$2;V	af;A	F,188a;Y	F,F;A	F,176a;Y	F,F;A	F,152a;U	ci;af:J	F,$3;V	ag;Y	R,R;Y	R,R;A	R,168a;Y	R,R;U	c6;ag:B	·_consts+1096(SB),W;C(W)(F*4),W;A	W,W;A(W)(D*1),W;B	·_consts+1104(SB),I;C(I)(F*4),I;A	I,I;A(I)(D*1),I;J	W,$1;A$1,E;BB	E,W;Y	E,E;A	E,172a;Y	E,E;A	E,120a;A$1,E;U	ai;ah:A	212a,N;A	200a,M;A	S,172a;A	O,120a;A	100a,O;l	58a,S;ai:A	172a,S;C(H)(S*1),N;A	N,N;Q(N)(D*1),N;w$3,N;B	·_consts+1112(SB),M;X	M,N;f	D,N;s(N),N;A	120a,O;X	N,O;t	S;J	W,S;V	ah;J	I,$1;BB	E,I;Y	N,N;U	ak;aj:A	S,N;ak:C(G)(N*1),S;A	S,S;Q(S)(D*1),S;w$3,S;X	M,S;f	D,S;s(S),S;X	S,O;C	1(N),S;J	I,S;V	aj;B	·_consts+1120(SB),M;X	O,M;f	D,M;s(M),M;A	104a,O;C-4(O),S;A	M,(D)(S*1)
A	l0+8(FP),M
K	M,M;V	am;B	·_consts+1136(SB),R;X	F,R;Q(D)(R*1),R
A	l4+24(FP),S
J	S,R;V	al;A	212a,N;A	144a,P;A	M,R;A	112a,E;A	S,I;A	100a,O;l	58a,S;A	104a,W;A	200a,M;U	c4;al:Y	N,N;U	bz;am:C-4(F),I;L	I,I;j	I,$14;AK	b2;Ah ·Fn29120_jt1757(SB),N;U(N)(I*8);v$0x0F;v$0x1F;v$0x80;AS$0x93147BAA;v$0x0F;v$0x1F;v$0x80;AS$0x6CEB8455;U an;v$0x0F;v$0x1F;v$0x80;AS$0x6757870F;v$0x0F;v$0x1F;v$0x80;AS$0x98A878F0;U ao;v$0x0F;v$0x1F;v$0x80;AS$0x620A07F0;v$0x0F;v$0x1F;v$0x80;AS$0x9DF5F80F;U ap;v$0x0F;v$0x1F;v$0x80;AS$0x6201D71A;v$0x0F;v$0x1F;v$0x80;AS$0x9DFE28E5;U aq;v$0x0F;v$0x1F;v$0x80;AS$0x810AED4B;v$0x0F;v$0x1F;v$0x80;AS$0x7EF512B4;U ar;v$0x0F;v$0x1F;v$0x80;AS$0x8119607E;v$0x0F;v$0x1F;v$0x80;AS$0x7EE69F81;U as;v$0x0F;v$0x1F;v$0x80;AS$0x864FF283;v$0x0F;v$0x1F;v$0x80;AS$0x79B00D7C;U at;v$0x0F;v$0x1F;v$0x80;AS$0x86419567;v$0x0F;v$0x1F;v$0x80;AS$0x79BE6A98;U au;v$0x0F;v$0x1F;v$0x80;AS$0x77F9FE45;v$0x0F;v$0x1F;v$0x80;AS$0x880601BA;U av;v$0x0F;v$0x1F;v$0x80;AS$0x780DBD72;v$0x0F;v$0x1F;v$0x80;AS$0x87F2428D;U aw;v$0x0F;v$0x1F;v$0x80;AS$0x7D2CCE88;v$0x0F;v$0x1F;v$0x80;AS$0x82D33177;U ax;v$0x0F;v$0x1F;v$0x80;AS$0x7D4CCB11;v$0x0F;v$0x1F;v$0x80;AS$0x82B334EE;U ay;v$0x0F;v$0x1F;v$0x80;AS$0x6DBC0BAD;v$0x0F;v$0x1F;v$0x80;AS$0x9243F452;U az;v$0x0F;v$0x1F;v$0x80;AS$0x6DB3952C;v$0x0F;v$0x1F;v$0x80;AS$0x924C6AD3;U b0;v$0x0F;v$0x1F;v$0x80;AS$0x72B7FACC;v$0x0F;v$0x1F;v$0x80;AS$0x8D480533;U b1;an:A	108a,I;C(I)(P*1),I;C	8(I),I;A	I,I;A	G,S;B(D)(S*1),S
A	l3+20(FP),W
C(R)(W*1),R;C	8(R),R;A	R,R;A	H,H;B(D)(H*1),H;Ak(D)(R*1),H;Ak(D)(I*1),S;AN	H,H;AB	SIB;Q	SIB,H;AN	S,S;AB	R9B;Q	R9B,R;U	b3;ao:A	G,I;l(D)(I*1),I;A	H,S;Q(D)(S*1),S;K	S,S;AB	R13B;Q	R13B,H;K	I,I;AB	R11B;Q	R11B,R
A	l3+20(FP),W
U	b3;ap:A	G,I;Q(D)(I*1),I;A	H,S;l(D)(S*1),S;K	S,S;AB	R13B;Q	R13B,H;K	I,I;AB	R11B;Q	R11B,R
A	l3+20(FP),W
U	b3;aq:A	G,I;A(D)(I*1),I;A	H,S;l(D)(S*1),S;K	I,I;AB	R11B;Q	R11B,R;K	S,S;AB	R11B;Q	R11B,H
A	l3+20(FP),W
U	b3;ar:A	G,I;l(D)(I*1),I;A	H,S;A(D)(S*1),S;K	S,S;AB	R13B;Q	R13B,H;K	I,I;AB	R11B;Q	R11B,R
A	l3+20(FP),W
U	b3;as:A	G,I;B(D)(I*1),I;A	H,S;A(D)(S*1),S;AN	I,I;AB	R11B;Q	R11B,R;K	S,S;AB	R11B;Q	R11B,H
A	l3+20(FP),W
U	b3;at:A	G,I;A(D)(I*1),I;A	H,S;B(D)(S*1),S;K	I,I;AB	R11B;Q	R11B,R;AN	S,S;AB	R11B;Q	R11B,H
A	l3+20(FP),W
U	b3;au:A	H,I;B(D)(I*1),I;A	108a,S;C(S)(P*1),S;C	8(S),S;A	S,S;A	G,W;B(D)(W*1),W;Ak(D)(S*1),W;AN	I,I;AB	R11B;Q	R11B,H;AN	W,W;AB	R11B;Q	R11B,R
A	l3+20(FP),W
U	b3;av:A	G,I;B(D)(I*1),I
A	l3+20(FP),S
C(R)(S*1),W;C	8(W),W;A	W,W;A	H,G;B(D)(G*1),G;Ak(D)(W*1),G;AN	I,I;AB	R11B;Q	R11B,R;AN	G,G;AB	R11B;Q	R11B,H;A	S,W;U	b3;aw:A	G,I;A(D)(I*1),I;A	H,S;Q(D)(S*1),S;K	I,I;AB	R11B;Q	R11B,R;K	S,S;AB	R11B;Q	R11B,H
A	l3+20(FP),W
U	b3;ax:A	G,I;Q(D)(I*1),I;A	H,S;A(D)(S*1),S;K	S,S;AB	R13B;Q	R13B,H;K	I,I;AB	R11B;Q	R11B,R
A	l3+20(FP),W
U	b3;ay:A	G,I;B(D)(I*1),I;A	H,S;l(D)(S*1),S;AN	I,I;AB	R11B;Q	R11B,R;K	S,S;AB	R11B;Q	R11B,H
A	l3+20(FP),W
U	b3;az:A	G,I;l(D)(I*1),I;A	H,S;B(D)(S*1),S;AN	S,S;AB	R13B;Q	R13B,H;K	I,I;AB	R11B;Q	R11B,R
A	l3+20(FP),W
U	b3;b0:A	H,I;A(D)(I*1),I;A	108a,S;C(S)(P*1),S;C	8(S),S;A	S,S;A	G,W;B(D)(W*1),W;Ak(D)(S*1),W;K	I,I;AB	R11B;Q	R11B,H;AN	W,W;AB	R11B;Q	R11B,R
A	l3+20(FP),W
U	b3;b1:A	G,I;A(D)(I*1),I
A	l3+20(FP),S
C(R)(S*1),W;C	8(W),W;A	W,W;A	H,G;B(D)(G*1),G;Ak(D)(W*1),G;K	I,I;AB	R11B;Q	R11B,R;AN	G,G;AB	R11B;Q	R11B,H;A	S,W;U	b3;b2:
A	l3+20(FP),W
Y	R,R;Y	H,H;b3:B	·_consts+1128(SB),I
A	l4+24(FP),S
C(I)(S*1),G;Q(G)(D*1),G;B	·_consts+1136(SB),N;X	F,N;Q(D)(N*1),N;X	N,I;Q(I)(D*1),I;X	H,R;J	I,G;A$7,I;A	S,G;A$10,S;Aj	S,I;C(R)(I*1),H;A	212a,N;A	144a,P;A	M,R;A	112a,E;A	G,I;A	100a,O;l	58a,S;A	104a,W;A	200a,M;b4:C-8(W),G;A	G,G;A	H,(D)(G*1);B	·_consts+1144(SB),H;X	O,H;A(H)(D*1),H;C(H)(R*4),G;C	12(G),G;A	G,G;B	·_consts+1152(SB),I;X	O,I;A(D)(I*1),I;C(I)(M*2),I;C	78(I),I;A	I,I;l(D)(I*1),I;w$4,I;C(H)(R*4),P;C	24(P),P;A	P,P;A(P)(D*1),P;X	I,P
A	l1+12(FP),E
X	E,P;X$-8,W;A(W)(D*1),W;A	P,P;X	I,I;X(D)(G*1),I;u	R15B,(D)(P*1);C(I)(E*2),E;A	E,E;AZ	S,(D)(E*1);C(H)(R*4),H;K	S,S;Z	bb;A	H,H;A(H)(D*1),H;B	·_consts+1152(SB),R;X	O,R;A(D)(R*1),R;C(R)(M*2),M;C	78(M),M;A	M,M;l(D)(M*1),M;C(H)(M*4),H;A	112a,M;X$155,M;X	H,N;l(D)(M*1),H;J	F,$12;AK	b5;L	F,G;A$1,M;q	G,M;K$6160,M;V	b7;b5:C-17(F),M;Q	R8B,M;J	M,$2;AH	b6;A$512,M;U	b8;b6:B	·_consts+1232(SB),M;C(M)(F*4),M;A	M,M;A(M)(D*1),M;U	b8;b7:A$1024,M;b8:B	·_consts+1160(SB),R;A	72a,E;X	E,R;Q(R)(D*1),R;K	R,R;Z	b9;k$7,H;C(E)(H*4),H;C	253668(H),H;A	H,H;A(H)(D*1),H;AE$6,H;AH	b9;Y	M,M;b9:q$2,M;K	M,M;Z	ba;B	P,224a;A	N,60a
B	m+0(FP),F
A	180a,G;A	M,P;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB)
A	l5+28(FP),F
B	232a,D;A	60a,N;B	224a,P;A	72a,E;A	100a,O;l	58a,S;ba:A	F,H;q$6,F;C(F)(O*1),M;A	144a,R;C(M)(R*4),M;B	·_consts+1168(SB),R;X	R,M;t(D)(M*1);B	·_consts+1176(SB),M;X	E,M;Q(M)(D*1),M;J	M,$1;V	be;A	140a,M;A	M,R;B	·_consts+1240(SB),E;X	O,E;C(S)(S*1),I;X(D)(R*1),I;B(E)(D*1),R;X$-2,I;A	180a,W;A	S,F;U	bx;bb:B	·_consts+1184(SB),H;C(H)(F*4),H;A	H,H;B	·_consts+1192(SB),M;C(M)(F*4),M;A	M,M;A(D)(M*1),P;B	216a,M;A(D)(M*1),M;B	224a,R;A(D)(R*1),R;A(D)(H*1),D;K	P,P;Z	bc;A	M,96a;A	D,128a
A	l3+20(FP),D
C(R)(D*1),N
B	m+0(FP),F
Y	G,G;B F,(d);A N,8a;A G,12a;A P,16a;T Hp6(SB);A	128a,D;A	96a,M;bc:K	D,D;Z	bd
A	l2+16(FP),H
C(M)(H*1),N
B	m+0(FP),F
Y	G,G;A	D,P;B F,(d);A N,8a;A G,12a;A P,16a;T Hp6(SB);bd:A	104a,F
B	m+0(FP),G
A	F,80(G)
r
be:A	N,M;A(M)(D*1),M;K	M,M;V	bf;A	H,F
A	l3+20(FP),H
A	l2+16(FP),P
A	140a,R;A	N,W;U	bg;bf:Q(P)(D*1),M;A	104a,R;C-4(R),E;Q(D)(E*1),E;q$4,E;AA	M,E;u	R10B,(D)(P*1);A	H,F
A	l3+20(FP),H
A	l2+16(FP),P
A	140a,R;A	N,W;bg:K	S,S;Z	bh;A	R,M;A(D)(M*1),M;Y	G,G;U	bs;bh:Y	G,G;bi:Q	CL,G;A	G,88a;A	208a,M;C(M)(O*1),R;C	316(R),R;A	R,R;A(D)(R*1),R;C(M)(O*1),E;C	312(E),E;A	E,E;A(D)(E*1),E;B	·_consts+1184(SB),I;C(I)(F*4),I;A	I,I;B	·_consts+1192(SB),S;C(S)(F*4),S;A	S,S;C(R)(P*1),N;A	N,148a;C(E)(H*1),R;A(D)(I*1),E;A	E,84a;A(D)(S*1),I;K	G,G;V	bj;K	I,I;Z	bo
B	m+0(FP),F
A	R,N;Y	G,G;A	I,P;B F,(d);A N,8a;A G,12a;A P,16a;T Hp6(SB);A	88a,G;A	148a,N;A	84a,E;U	bo;bj:B	·_consts+1200(SB),S;X	O,S;A(S)(D*1),S;K	S,S;AU	bm;B	·_consts+1248(SB),W;A	R,F
A	l4+24(FP),R
X	R,W;Q(W)(D*1),W;C(O)(M*1),N;C	244(N),N;A	N,N;A(N)(D*1),N;X$3,N;L	N,N;B	N,G;AV	G,S;X	W,S;AV$2,S;n	H,S;J	I,S;AO	I,S;K	S,S;Z	bk;A	F,212a;A	I,92a;A	S,80a;A	F,N;A	88a,G;A	S,P
B	m+0(FP),F
B F,(d);A N,8a;A G,12a;A P,16a;T Hp6(SB);A	212a,F;B	232a,D
A	l2+16(FP),P
A	208a,M
A	l4+24(FP),R
A	84a,E;A	92a,I;A	100a,O;A	80a,S;bk:n	S,I;K	I,I;V	bl;A	88a,G;A	148a,N;U	bn;bl:C(S)(F*1),N
B	m+0(FP),F
Y	G,G;A	I,P;B F,(d);A N,8a;A G,12a;A P,16a;T Hp6(SB);A	88a,G;B	232a,D;A	148a,N
A	l2+16(FP),P
A	208a,M;A	84a,E;A	100a,O;U	bn;bm:K	I,I;Z	bn
B	m+0(FP),F
A	R,N;A	I,P;B F,(d);A N,8a;A G,12a;A P,16a;T Hp6(SB);A	88a,G;B	232a,D;A	148a,N
A	l2+16(FP),P
A	208a,M;A	84a,E;A	100a,O;bn:B	·_consts+1208(SB),H;X	O,H;A(H)(D*1),H;K	H,H;AP	bp;bo:K	E,E;Z	bd
B	m+0(FP),F
A	E,P;B F,(d);A N,8a;A G,12a;A P,16a;T Hp6(SB);U	bd;bp:B	·_consts+1216(SB),R
A	l4+24(FP),I
X	I,R;Q(R)(D*1),R;C(O)(M*1),M;C	248(M),M;A	M,M;A(M)(D*1),D;X$3,D;L	D,D;A	G,F;B	D,G;AV	G,H;C(R)(H*1),D;AV$2,D;n	P,D;J	E,D;AO	E,D;K	D,D;Z	bq;A	D,76a;A	F,G;A	D,P
B	m+0(FP),F
B F,(d);A N,8a;A G,12a;A P,16a;T Hp6(SB);A	76a,D;A	148a,N;A	84a,E;bq:n	D,E;K	E,E;Z	bd;X	D,N
B	m+0(FP),F
Y	G,G;A	E,P;B F,(d);A N,8a;A G,12a;A P,16a;T Hp6(SB);U	bd;br:X$2,M;AD	S;A	R,G;bs:K	S,S;Z	bu;A	M,R;f	D,R;AI(R),R;C(W)(R*4),R;A	R,R;A(R)(D*1),R;K	R,R;Z	bt;A	R,E;AV$31,R;Y	R,E;n	R,E;C(E)(G*1),R;J	R,$7;AW	br;U	bv;bt:A	G,R;U	br;bu:A	G,R;bv:A	W,M;A(M)(D*1),M;J	R,$7;A$7,E;Ad	E,R;C	16(R),E;A	R,G;AA$8,R;K	M,M;y	E,G;AO	R,G;U	bi;bw:A	I,G;f	D,G;AI(G),G;C(W)(G*4),G;A	G,G;A(G)(D*1),G;A	G,124a;AV$31,G;A	124a,H;Y	G,H;n	G,H;A	H,G;f	G,R;X$-2,I;AD	S
A	l5+28(FP),H
bx:K	S,S;AJ	bw;B	R,(D)(E*1);A	F,S;U	be;by:AD	W;t	H;A	R,N;bz:A	H,R;Q(R)(D*1),R;AA	N,R;J	W,$1;V	by;Y	N,N;U	c1;c0:AD	I;t	G;A	H,N;c1:A	G,H;Q(H)(D*1),H;AA	N,H;J	I,$1;V	c0;k$7,R;J	R,$4;AF	c2;A$4,R;c2:k$7,H;J	H,$4;AF	c3;A$4,H;c3:C(R)(R*4),G;X	H,G;B	·_consts+1224(SB),N;X	N,G;Q(G)(D*1),H;A	212a,N;A	144a,P;A	M,R;A	112a,E;A	S,I;A	100a,O;l	58a,S;A	104a,W;A	200a,M;U	b4;c4:Y	H,H;U	b4;c5:t	R
A	l2+16(FP),P
B	216a,W;A	I,168a;A	144a,I;c6:C(H)(R*1),P;A	P,P;Q(P)(D*1),P;w$3,P;B	·_consts+1112(SB),W;X	W,P;f	D,P;s(P),P;A	168a,I;X	P,I;J	R,$7;V	c5;Y	P,P;U	c8;c7:t	P;A	R,I;c8:C(G)(P*1),R;A	R,R;Q(R)(D*1),R;w$3,R;X	W,R;f	D,R;s(R),R;X	I,R;J	P,$7;V	c7;B	·_consts+1120(SB),I;X	I,R;f	D,R;s(R),R;A	104a,I;C-4(I),W;A	R,(D)(W*1)
A	l0+8(FP),R
K	R,R;V	ca
A	l4+24(FP),W
J	W,$9;V	c9;A	144a,P;A	W,I;A	104a,W;U	c4;c9:Y	P,P;Y	P,P;A	P,164a;Y	P,P;U	cc;ca:A	H,H;B(D)(H*1),H
A	l4+24(FP),P
C-10(P),W;Q	R15B,W;A	G,G;B(D)(G*1),G;AN	H,H;AB	SIB;Q	SIB,H;J	W,$6;A$7,W;A$10,P;Aj	P,W;X	W,H;AN	G,G;AB	CL;Q	CL,G;X	G,H;A	144a,P
A	l4+24(FP),I
A	104a,W;U	b4;cb:t	P;A	112a,E;A	W,164a
A	l4+24(FP),W
cc:C(H)(P*1),W;A	W,W;Q(W)(D*1),W;A	164a,E;AA	E,W;J	P,$7;V	cb;Y	H,H;Y	P,P;U	ce;cd:t	H;A	E,P;ce:C(G)(H*1),E;A	E,E;Q(E)(D*1),E;AA	P,E;J	H,$7;V	cd;k$7,W;J	W,$4;AF	cf;A$4,W;cf:k$7,E;J	E,$4;AF	cg;A$4,E;cg:C(W)(W*4),G;X	E,G;B	·_consts+1224(SB),H;X	H,G;Q(G)(D*1),H;A	144a,P;A	112a,E
A	l4+24(FP),I
A	104a,W;U	b4;ch:C	1(W),F;A	144a,I;B	216a,W;A	F,176a;A	E,152a;A	112a,E;ci:A	176a,W;C(H)(W*1),I;A	I,I;Q(I)(D*1),I;w$3,I;B	·_consts+1112(SB),F;X	F,I;f	D,I;s(I),I;A	152a,E;X	I,E;J	W,$3;V	ch;Y	I,I;U	ck;cj:t	I;ck:C(G)(I*1),W;A	W,W;Q(W)(D*1),W;w$3,W;X	F,W;f	D,W;s(W),W;X	W,E;J	I,$3;V	cj;B	·_consts+1120(SB),I;X	I,E;f	D,E;s(E),E;A	104a,I;C-4(I),W;A	E,(D)(W*1)
A	l0+8(FP),E
K	E,E;V	co
A	l4+24(FP),W
J	W,$6;V	cl
A	l5+28(FP),F
A	144a,P;A	E,R;A	112a,E;A	W,I;A	104a,W;U	c4;cl:
A	l3+20(FP),W
C(W)(R*1),F;C	3(F),F;A	F,F;Q(F)(D*1),F;C(W)(R*1),N;C	2(N),N;A	N,N;Q(N)(D*1),N;C(R)(W*1),R;C	1(R),R;A	R,R;Q(D)(R*1),R;A	H,H;Q(D)(H*1),H;AA	R,H;AA	N,H;AA	F,H;k$7,H;J	H,$4;AF	cm;A$4,H;cm:A	108a,R;C(P)(R*1),F;C	3(F),F;A	F,F;Q(F)(D*1),F;C(P)(R*1),N;C	2(N),N;A	N,N;Q(N)(D*1),N;C(R)(P*1),R;C	1(R),R;A	R,R;Q(D)(R*1),R;A	G,G;Q(D)(G*1),G;AA	R,G;AA	N,G;AA	F,G;k$7,G;J	G,$4;AF	cn;A$4,G;cn:C(H)(H*4),F;X	G,F;B	·_consts+1224(SB),G;X	G,F;Q(F)(D*1),H
A	l5+28(FP),F
A	212a,N;A	144a,P;A	E,R;A	112a,E
A	l4+24(FP),I
A	104a,W;U	b4;co:A	H,F;A(D)(F*1),F
A	l4+24(FP),H
L	H,R;A	G,W;B	R,G;A$1,H;q	G,H;A	W,G;A(D)(G*1),G;K	F,F;AB	AL;Q	AL,F;K$3211136,H;A$7,H;A$10,R;y	R,H;X	H,F;K	G,G;AB	CL;Q	CL,G;C(F)(G*1),H
A	l5+28(FP),F
A	144a,P;A	E,R;A	112a,E
A	l4+24(FP),I
A	104a,W;U	b4;cp:A	144a,I;B	216a,W;A$1,I;A	I,160a;A	E,136a;Y	W,W;A	W,132a;A	112a,E;A	144a,I;B	216a,W;cq:A	160a,W;X	H,W;A	W,W;Q(W)(D*1),W;w$3,W;B	·_consts+1112(SB),I;X	I,W;f	D,W;s(W),W;A	136a,E;X	W,E;A	132a,W;AE$0,W;AF	cp;Y	W,W;A$1,W;A	W,156a;Y	W,W;U	cs;cr:A$1,W;Y	W,W;A	W,156a;A$1,W;cs:X	G,W;A	W,W;Q(W)(D*1),W;w$3,W;X	I,W;f	D,W;s(W),W;X	W,E;A	156a,W;AE$0,W;AF	cr;B	·_consts+1120(SB),I;X	I,E;f	D,E;s(E),E;A	104a,I;C-4(I),W;A	E,(D)(W*1)
A	l0+8(FP),E
K	E,E;V	cw
A	l4+24(FP),W
J	W,$3;V	ct;A	144a,P;A	E,R;A	112a,E;A	W,I;A	104a,W;U	c4;ct:
A	l3+20(FP),W
C(R)(W*1),R;C	1(R),R;A	R,R;Q(D)(R*1),R;A	H,H;Q(D)(H*1),H;AA	R,H;k$7,H;J	H,$4;AF	cu;A$4,H;cu:A	108a,R;C(R)(P*1),R;C	1(R),R;A	R,R;Q(D)(R*1),R;A	G,G;Q(D)(G*1),G;AA	R,G;k$7,G;J	G,$4;AF	cv;A$4,G;cv:C(H)(H*4),H;X	H,G;B	·_consts+1224(SB),H;X	H,G;Q(G)(D*1),H;A	144a,P;A	E,R;A	112a,E
A	l4+24(FP),I
A	104a,W;U	b4;cw:A	G,116a;A	H,H;l(D)(H*1),H
A	l4+24(FP),R
L	R,W;B	W,G;A$1,R;q	G,R;A	116a,G;A	G,G;l(D)(G*1),G;K$3997680,R;A$7,R;A$10,W;y	W,R;K	H,H;AB	SIB;Q	SIB,H;X	R,H;K	G,G;AB	CL;Q	CL,G;X	G,H;A	144a,P;A	E,R;A	112a,E
A	l4+24(FP),I
A	104a,W;U	b4

TEXT ·Fn29177(SB),$232-24
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
L l3+20(FP),H
B	32(F),F;B	F,216a;C	48(N),D;A	D,84a;B$0,(F)(D*1);K	P,P;A$0,M;AR	P,M;A	M,36a;K	H,H;A$0,P;AR	H,P;A	P,32a;Y	R,R;Y	E,E;Y	I,I;Y	O,O;Y	S,S;Y	W,W;Y	R,R;A	R,80a;Y	R,R;A	R,0a;Y	R,R;A	R,4a;Y	R,R;A	R,8a;Y	R,R;A	R,12a;A$-1,R;A	R,16a;Y	E,E;B	E,104a;Y	I,I;B	I,112a;Y	I,I;B	I,120a;Y	I,I;B	I,128a;Y	I,I;B	I,136a;Y	I,I;B	I,144a;Y	I,I;B	I,152a;AY	X0,X0;AY	X1,X1;AY	X2,X2;Y	R,R;Y	E,E;Y	I,I;U	a1;a0:A	H,G;q$7,G;A	20a,P;X	P,G;t	R;A	32a,P;a1:J	R,M;Z	a4;A	G,20a;A	R,60a;U	a3;a2:A	E,64a;A	I,68a;A	O,72a;A	S,76a;A	G,24a;A	P,40a;C	68(G),D;A	D,D;A(F)(D*1),D;A	D,28a;A	G,N;B	N,208a;C	96(G),M;A	M,M;C	88(G),R;A	R,R;C	80(G),H;A	H,H;C	104(G),D;A	D,D;C	92(G),P;A	P,P;C	84(G),N;A	N,N;C	76(G),E;A	E,E;C	32(G),I;A	I,I;C	24(G),O;A	O,O;C	48(G),S;A	S,S;B	S,200a;C	72(G),S;A	S,S;B	S,192a;C	56(G),S;A	S,S;AM(F)(S*1),X3;C	40(G),S;A	S,S;B	S,184a;C	64(G),S;A	S,S;B	S,176a;C	112(G),S;A	S,S;AM(F)(S*1),X4;C	44(G),S;A	S,S;B	S,168a;C	8(G),S;A	S,S;B	S,160a;C	16(G),S;A	S,S;X$120,G;A	G,G;AM(F)(G*1),X5;AQ	X3,X2;AQ	X4,X1;AQ	X5,X0;B	152a,G;f(F)(M*1),G;B	G,96a;A	12a,M;X(F)(R*1),M;A	8a,R;X(F)(H*1),R;B	144a,H;f(F)(D*1),H;A	4a,D;X(F)(P*1),D;A	D,56a;A	0a,P;X(F)(N*1),P;A	80a,N;X(F)(E*1),N;B	136a,E;f(F)(I*1),E;B	128a,I;f(F)(O*1),I;B	200a,O;X(F)(O*1),W;A	76a,O;B	192a,G;X(F)(G*1),O;A	72a,G;B	184a,D;X(F)(D*1),G;A	G,52a;A	68a,D;B	176a,G;X(F)(G*1),D;A	D,48a;A	64a,G;B	168a,D;X(F)(D*1),G;A	G,44a;B	120a,D;B	160a,G;f(F)(G*1),D;B	112a,G;f(F)(S*1),G;B	G,88a;B	104a,S;B	208a,G;f(F)(G*1),S;A	24a,G;n$-128,G;A	G,24a;A	40a,F;AD	F;A	F,40a;A	28a,F;J	F,$-1;A	16a,G;y	F,G;A	16a,F;J	F,$-1;Ac	G,F;A	24a,G;A	F,16a;A	N,80a;A	P,0a;A	56a,G;A	G,4a;A	R,8a;A	M,12a;B	S,104a;B	88a,G;B	G,112a;B	D,120a;B	I,128a;B	E,136a;B	H,144a;B	96a,G;B	G,152a;B	216a,F;A	84a,D
A	l0+8(FP),N
A	l3+20(FP),H
A	36a,M;A	60a,R;A	40a,P;A	44a,E;A	48a,I;A	O,S;A	24a,G;A	52a,O;a3:K	P,P;V	a2;U	a0;a4:C	16(N),G;B	112a,H;B	H,(F)(G*1);C	120(N),G;AM	X0,(F)(G*1);C	112(N),G;AM	X1,(F)(G*1);C	44(N),G;A	E,(F)(G*1);C	8(N),G;B	120a,H;B	H,(F)(G*1);C	64(N),G;A	I,(F)(G*1);C	72(N),G;A	S,(F)(G*1);C	56(N),G;AM	X2,(F)(G*1);C	40(N),G;A	O,(F)(G*1);A	W,(F)(D*1);C	104(N),G;B	144a,D;B	D,(F)(G*1);C	92(N),G;A	4a,D;A	D,(F)(G*1);C	84(N),G;A	0a,D;A	D,(F)(G*1);C	76(N),G;A	80a,D;A	D,(F)(G*1);C	32(N),G;B	136a,D;B	D,(F)(G*1);C	24(N),G;B	128a,D;B	D,(F)(G*1);C	96(N),G;B	152a,D;B	D,(F)(G*1);C	88(N),G;A	12a,D;A	D,(F)(G*1);C	80(N),G;A	8a,D;A	D,(F)(G*1);A	N,G;B	104a,D;B	D,(F)(G*1);C	68(N),G;A	16a,D;A	D,(F)(G*1)
r

TEXT ·Fn2928(SB),$104-16
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
B	32(F),D;A	80(F),H;A	H,76a;C-16(H),M;A	M,80(F);C	20(G),M;A	M,84a;A(M)(D*1),P;A	P,R;w$3,R;k$63,R;C	24(G),E;A	E,80a;C-8(H),I;C-4(H),O;C-64(R),S;As	S;J	R,$56;A$120,W;A$56,H;Aj	H,W;n	R,W;A	W,68a;A	W,H;q$3,W;C(P)(H*8),N;A	N,(D)(M*1);A(E)(D*1),M;w$29,H;X	M,H;J	N,W;SETCS	R15B;Q	R15B,W;X	W,H;A	H,(D)(E*1);A	P,(D)(I*1);A	M,(D)(O*1);A	68a,P;J	S,P;AK	a1;A	R,72a;A	S,64a;C	28(G),D;A	D,48a;C(R)(G*1),N;C	28(N),N;A$21276864,G;A	S,P;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB)
B	m+0(FP),F
A	l1+12(FP),N
A	48a,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn2927(SB);A	72a,D;Y$127,D;A	68a,P;J	D,P;AH	a0;A	64a,F;U	a9;a0:
B	m+0(FP),F
B	32(F),D;A	64a,G;U	a7;a1:Y	N,N;a2:n	N,P;K	P,P;Z	a3;B	D,88a;C(R)(G*1),D;C	28(D),D;C	21276864(N),G;A	D,N;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB)
B	m+0(FP),F
A	l1+12(FP),G
B	88a,D;A	80a,E;a3:A	84a,H;A(D)(H*1),P;C	64(P),M;A	M,(D)(H*1);A	P,H;w$3,H;k$63,H;J	P,$-65;BF	R8B;Q	R8B,M;X	M,(D)(E*1);J	H,$56;AH	a4;Y	N,N;U	a5;a4:C	28(G),D;A	D,56a;C-64(H),P;As	P;A	P,52a;C(H)(G*1),N;C	28(N),N;A	76a,G;X$-8,G;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB)
B	m+0(FP),F
A	l1+12(FP),N
A	56a,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn2927(SB)
B	m+0(FP),F
B	32(F),D
A	l1+12(FP),G
A	52a,N;Y	H,H;a5:C-8(N),P;As	P;K	P,P;Z	a6;B	D,88a;C(H)(G*1),D;C	28(D),D;A	76a,H;C(N)(H*1),G;C-8(G),G;A	D,N;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB)
B	m+0(FP),F
A	l1+12(FP),G
B	88a,D;a6:C	3(G),H;Q(D)(H*1),H
A	l0+8(FP),M
C	3(M),R;u	SIB,(D)(R*1);C	2(G),H;l(D)(H*1),H;C	2(M),R;u	SIB,(D)(R*1);C	1(M),H;A	G,R;A(D)(R*1),E;w$8,E;u	R10B,(D)(H*1);A(D)(R*1),H;A	M,R;u	SIB,(D)(R*1);C	7(G),H;Q(D)(H*1),H;C	7(M),R;u	SIB,(D)(R*1);C	6(G),H;l(D)(H*1),H;C	6(M),R;u	SIB,(D)(R*1);C	5(M),H;C	4(G),R;A(D)(R*1),E;w$8,E;u	R10B,(D)(H*1);A(D)(R*1),H;C	4(M),R;u	SIB,(D)(R*1);C	11(G),H;Q(D)(H*1),H;C	11(M),R;u	SIB,(D)(R*1);C	10(G),H;l(D)(H*1),H;C	10(M),R;u	SIB,(D)(R*1);C	8(G),H;A(D)(H*1),R;w$8,R;C	9(M),E;u	R9B,(D)(E*1);A(D)(H*1),H;C	8(M),R;u	SIB,(D)(R*1);C	15(G),H;Q(D)(H*1),H;C	15(M),R;u	SIB,(D)(R*1);C	14(G),H;l(D)(H*1),H;C	14(M),R;u	SIB,(D)(R*1);C	12(G),H;A(D)(H*1),R;w$8,R;C	13(M),E;u	R9B,(D)(E*1);A(D)(H*1),H;C	12(M),R;u	SIB,(D)(R*1);C	19(G),H;Q(D)(H*1),H;C	19(M),R;u	SIB,(D)(R*1);C	18(G),H;l(D)(H*1),H;C	18(M),R;u	SIB,(D)(R*1);C	17(M),H;C	16(G),R;A(D)(R*1),E;w$8,E;u	R10B,(D)(H*1);A(D)(R*1),H;X$16,M;u	SIB,(D)(M*1);A	G,N;Y	G,G;A$92,P;B F,(d);A N,8a;A G,12a;A P,16a;T Hp6(SB);A	76a,D
B	m+0(FP),H
A	D,80(H)
r
a7:A	80a,E;A	G,N;Y	R,R
A	l1+12(FP),G
U	a2;a8:A	H,F;a9:A	F,60a;C	21276864(F),G
B	m+0(FP),F
A	l1+12(FP),N
B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn2927(SB);A	60a,D;C	64(D),H;X$127,D;A	68a,P;J	P,D;AK	a8
B	m+0(FP),F
B	32(F),D;A	H,G;U	a7

TEXT ·Fn29308(SB),$48-20
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
B	32(F),D;A	80(F),H;A	H,24a;C-1024(H),M;A	M,80(F);A	G,M;C	8(G),R;A(R)(D*1),R;A	R,12a;A(D)(M*1),M;K	R,R;A$0,E;AR	R,E;A	E,28a;Y	I,I;Y	O,O;U	a1;a0:t	I;Y$1,W
B	m+0(FP),F
A	24a,H
A	l2+16(FP),P
A	S,M;A	R,N;A	W,O;A	12a,R;a1:J	I,E;Z	a6;A	N,8a;A	M,20a;C(G)(I*4),S;C	12(S),S;A	S,S;A(S)(D*1),S;A	O,W;q$9,O;C(G)(I*4),F;C	96(F),F;A	F,F;C(G)(I*4),P;C	52(P),P;A	P,P;C(O)(H*1),R;C-1024(R),R;X	H,O;A	O,36a;A(F)(D*1),F;A(P)(D*1),P;K	S,S;A$0,O;AR	S,O;K	M,M;A$0,H;AR	M,H;A	F,32a;Y	F,F;A	F,16a;A	32a,F;U	a3;a2:A	36a,N;C(N)(M*4),H;C-1024(H),H;A	H,H;Av	X0,(D)(H*1);A	20a,H;A	0a,P;C(P)(H*4),P;t	M;A	8a,N;A	G,H;A	M,16a
A	l1+12(FP),G
A	20a,M;a3:A	16a,M;J	M,O;Z	a0;A	P,0a;C(F)(M*4),G;A	G,G;Av(D)(G*1),X0;A	H,G;U	a5;a4:A	P,E;Av(D)(E*1),X1;A	N,E;f	D,E;MULSS(E),X1;ADDSS	X1,X0;AD	H;X$4,N;X$4,P;A	28a,E;a5:K	H,H;V	a4;AY	X1,X1;UCOMISS	X1,X0;AK	a2;AY	X0,X0;U	a2;a6:C	4(G),E;A(E)(D*1),E;C(G)(R*4),I;C	96(I),I;A	I,I;C(G)(R*4),G;C	52(G),G;A	G,G;A(I)(D*1),R;A(G)(D*1),G;K	M,M;A$0,I;AR	M,I;K	E,E;A$0,O;AR	E,O;Y	E,E;U	a8;a7:C(P)(E*4),G;A	G,G;Av	X0,(D)(G*1);A	S,G;A	4a,S;C(S)(M*4),S;t	E;A	W,N;A	G,I;A	S,G;a8:J	E,O;Z	ac;A	G,4a;C(R)(E*4),S;A	S,S;Av(D)(S*1),X0;A	I,S;A	N,W;U	aa;a9:A	G,F;Av(D)(F*1),X1;A	N,F;f	D,F;MULSS(F),X1;ADDSS	X1,X0;AD	I;X$4,N;X$4,G
B	m+0(FP),F
aa:K	I,I;V	a9;U	a7;ab:AY	X0,X0;CVTSL2SS	N,X0;Av	·gcf32_3b000000(SB),X3;MULSS	X3,X0;Av	X0,(D)(G*1);X$4,P;AD	O;ac:K	O,O;Z	ah;A	P,G;Av(D)(G*1),X0;Av	·gcf32_44000000(SB),X1;MULSS	X1,X0;CVTSS2SD	X0,X0;AM	·gcf64_3fe0000000000000(SB),X2;AQ	X2,X0;An	X0,X0;V	ad;JPC	ae;ad:Y	N,N;U	ab;ae:AM	·gcf64_c1e0000000000000(SB),X3;An	X0,X3;AF	af;A$-2147483648,N;U	ab;af:AM	·gcf64_41e0000000000000(SB),X4;An	X4,X0;AF	ag;A$2147483647,N;U	ab;ag:CVTTSD2SL	X0,N;U	ab;ah:A	H,80(F)
r

TEXT ·Fn30021(SB),$112-16
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
B	32(F),F;C	352(N),D;f	F,D;AI(D),D;C	288(N),H;f	F,H;AI(H),H;C(H)(D*1),P;A	P,24a;C	320(N),M;f	F,M;AI(M),M;C	256(N),R;f	F,R;AI(R),R;C(R)(M*1),E;A	E,20a;C(E)(P*1),I;C	96(N),O;f	F,O;AI(O),O;A	O,100a;C	32(N),S;f	F,S;AI(S),S;A	S,96a;C(O)(S*1),W;A	W,16a;C	64(N),P;f	F,P;AI(P),P;A	P,92a;A	N,E;f	F,E;AI(E),E;A	E,88a;X	E,P;A	P,12a;X	W,P;C(P)(I*1),W;A	W,8a;C	480(N),E;f	F,E;AI(E),E;A	E,84a;C	416(N),O;f	F,O;AI(O),O;A	O,80a;X	O,E;A	E,4a;C	448(N),O;f	F,O;AI(O),O;A	O,76a;C	384(N),S;f	F,S;AI(S),S;A	S,72a;X	S,O;A	O,0a;X	O,E;C	224(N),O;f	F,O;AI(O),O;A	O,68a;C	160(N),S;f	F,S;AI(S),S;A	S,64a;X	S,O;A	O,52a;C	192(N),S;f	F,S;AI(S),S;A	S,60a;n$-128,N;f	F,N;AI(N),N;A	N,56a;X	S,N;A	N,48a;X	O,N;C(N)(E*1),O;n	O,W;w$1,W;C	24(G),S;AZ	W,(F)(S*1);n	I,P;n	E,N;A	P,E;n	N,P;w$1,P;C	16(G),I;AZ	P,(F)(I*1);X	E,N;w$1,N;C	8(G),P;AZ	N,(F)(P*1);A	8a,N;X	O,N;w$1,N;A	G,P;AZ	N,(F)(P*1);n	D,H;n	M,R;C(R)(H*1),D;A	96a,N;A	100a,P;n	P,N;A	88a,P;A	92a,M;n	M,P;C(P)(N*1),M;C(M)(D*1),E;A	E,44a;A	80a,I;A	84a,O;n	O,I;A	I,40a;A	72a,O;A	76a,S;n	S,O;A	O,36a;C(O)(I*1),S;A	64a,W;A	68a,I;n	I,W;A	W,32a;A	56a,I;A	60a,O;n	O,I;A	I,28a;C(I)(W*1),O;C(O)(S*1),I;n	I,E;w$1,E;C	26(G),W;AZ	E,(F)(W*1);n	D,M;n	S,O;A	M,D;n	O,M;w$1,M;C	18(G),E;AZ	M,(F)(E*1);X	O,D;w$1,D;C	10(G),M;AZ	D,(F)(M*1);A	44a,D;X	I,D;w$1,D;C	2(G),M;AZ	D,(F)(M*1);n	H,R;n	N,P;C(P)(R*1),D;A	36a,N;A	40a,H;n	H,N;A	28a,H;A	32a,M;n	M,H;C(H)(N*1),M;A	D,E;n	M,D;w$1,D;C	28(G),I;AZ	D,(F)(I*1);n	R,P;n	N,H;A	P,D;n	H,P;w$1,P;C	20(G),N;AZ	P,(F)(N*1);X	H,D;w$1,D;C	12(G),N;AZ	D,(F)(N*1);C(M)(E*1),D;w$1,D;C	4(G),N;AZ	D,(F)(N*1);A	20a,D;A	24a,N;n	N,D;A	12a,N;A	16a,H;n	H,N;C(N)(D*1),H;A	0a,P;A	4a,M;n	M,P;A	48a,M;A	52a,R;n	R,M;C(M)(P*1),R;A	H,E;n	R,H;w$1,H;C	30(G),I;AZ	H,(F)(I*1);n	D,N;n	P,M;A	N,D;n	M,N;w$1,N;C	22(G),H;AZ	N,(F)(H*1);X	M,D;w$1,D;C	14(G),N;AZ	D,(F)(N*1);C(E)(R*1),D;w$1,D;X$6,G;AZ	D,(F)(G*1)
r

TEXT ·Fn30072(SB),$0-8
c
B m+0(FP),F
B	32(F),F;B	·_consts+1376(SB),G;A(G)(F*1),G;B	·_consts+1384(SB),D;A(F)(D*1),D;J	D,G;Z	a1;B	·_consts+1392(SB),D;A(F)(D*1),D;J	D,G;Z	a0;B	·_consts+1400(SB),D;A$18890,(F)(D*1);B	·_consts+1408(SB),D;A$18890,(F)(D*1);B	·_consts+1416(SB),D;A$18891,(F)(D*1);B	·_consts+1424(SB),D;A$18892,(F)(D*1);B	·_consts+1432(SB),D;A$18893,(F)(D*1);B	·_consts+1440(SB),D;A$18894,(F)(D*1);B	·_consts+1448(SB),D;A$18895,(F)(D*1);B	·_consts+1456(SB),D;A$18896,(F)(D*1);B	·_consts+1464(SB),D;A$18897,(F)(D*1);B	·_consts+1472(SB),D;A$18898,(F)(D*1);B	·_consts+1480(SB),D;A$18899,(F)(D*1);B	·_consts+1488(SB),D;A$18900,(F)(D*1);B	·_consts+1496(SB),D;A$18901,(F)(D*1);B	·_consts+1504(SB),D;A$18902,(F)(D*1);B	·_consts+1512(SB),D;A$18903,(F)(D*1);B	·_consts+1520(SB),D;A$18890,(F)(D*1);B	·_consts+1528(SB),D;A$18904,(F)(D*1);B	·_consts+1536(SB),D;A$18904,(F)(D*1);B	·_consts+1544(SB),D;A$18905,(F)(D*1);B	·_consts+1552(SB),D;A$18906,(F)(D*1);B	·_consts+1560(SB),D;A$18907,(F)(D*1);B	·_consts+1568(SB),D;A$18908,(F)(D*1);B	·_consts+1576(SB),D;A$18909,(F)(D*1);B	·_consts+1584(SB),D;A$18910,(F)(D*1);B	·_consts+1592(SB),D;A$18911,(F)(D*1);B	·_consts+1600(SB),D;A$18912,(F)(D*1);B	·_consts+1608(SB),D;A$18913,(F)(D*1);B	·_consts+1616(SB),D;A$18914,(F)(D*1);B	·_consts+1624(SB),D;A$18915,(F)(D*1);B	·_consts+1632(SB),D;A$18916,(F)(D*1);B	·_consts+1640(SB),D;A$18917,(F)(D*1);B	·_consts+1648(SB),D;A$18904,(F)(D*1);B	·_consts+1656(SB),D;A$18904,(F)(D*1);B	·_consts+1664(SB),D;A$18904,(F)(D*1);B	·_consts+1672(SB),D;A$18905,(F)(D*1);B	·_consts+1680(SB),D;A$18906,(F)(D*1);B	·_consts+1688(SB),D;A$18907,(F)(D*1);B	·_consts+1696(SB),D;A$18908,(F)(D*1);B	·_consts+1704(SB),D;A$18909,(F)(D*1);B	·_consts+1712(SB),D;A$18910,(F)(D*1);B	·_consts+1720(SB),D;A$18911,(F)(D*1);B	·_consts+1728(SB),D;A$18912,(F)(D*1);B	·_consts+1736(SB),D;A$18913,(F)(D*1);B	·_consts+1744(SB),D;A$18914,(F)(D*1);B	·_consts+1752(SB),D;A$18915,(F)(D*1);B	·_consts+1760(SB),D;A$18916,(F)(D*1);B	·_consts+1768(SB),D;A$18917,(F)(D*1);B	·_consts+1776(SB),D;A$18904,(F)(D*1);B	·_consts+1784(SB),D;A$18918,(F)(D*1);B	·_consts+1792(SB),D;A$18919,(F)(D*1);B	·_consts+1800(SB),D;A$18920,(F)(D*1);B	·_consts+1808(SB),D;A$18921,(F)(D*1);B	·_consts+1816(SB),D;A$18922,(F)(D*1);B	·_consts+1824(SB),D;A$18923,(F)(D*1);B	·_consts+1832(SB),D;A$18924,(F)(D*1);B	·_consts+1840(SB),D;A$18925,(F)(D*1);B	·_consts+1848(SB),D;A$18926,(F)(D*1);B	·_consts+1392(SB),D;A	G,(F)(D*1);a0:B	·_consts+1856(SB),G;A$18984,(F)(G*1);B	·_consts+1864(SB),G;A$18985,(F)(G*1);B	·_consts+1872(SB),G;A$18986,(F)(G*1);B	·_consts+1880(SB),G;A$18987,(F)(G*1);B	·_consts+1888(SB),G;A$18988,(F)(G*1);B	·_consts+1896(SB),G;A$18989,(F)(G*1);B	·_consts+1904(SB),G;A$18990,(F)(G*1);B	·_consts+1912(SB),G;A$18991,(F)(G*1);B	·_consts+1920(SB),G;A$18992,(F)(G*1);B	·_consts+1928(SB),G;A$18993,(F)(G*1);B	·_consts+1936(SB),G;A$18994,(F)(G*1);B	·_consts+1944(SB),G;A$18995,(F)(G*1);B	·_consts+1952(SB),G;A$18996,(F)(G*1);B	·_consts+1960(SB),G;A$18997,(F)(G*1);B	·_consts+1968(SB),G;A$18998,(F)(G*1);B	·_consts+1976(SB),G;A$18999,(F)(G*1);B	·_consts+1984(SB),G;A$18999,(F)(G*1);B	·_consts+1992(SB),G;A$19000,(F)(G*1);B	·_consts+2000(SB),G;A$19001,(F)(G*1);B	·_consts+2008(SB),G;A$19002,(F)(G*1);B	·_consts+2016(SB),G;A$19003,(F)(G*1);B	·_consts+2024(SB),G;A$19004,(F)(G*1);B	·_consts+2032(SB),G;A$19005,(F)(G*1);B	·_consts+2040(SB),G;A$19006,(F)(G*1);B	·_consts+2048(SB),G;A$19007,(F)(G*1);B	·_consts+2056(SB),G;A$19008,(F)(G*1);B	·_consts+2064(SB),G;A$19009,(F)(G*1);B	·_consts+2072(SB),G;A$19010,(F)(G*1);B	·_consts+2080(SB),G;A$19011,(F)(G*1);B	·_consts+2088(SB),G;A$19012,(F)(G*1);B	·_consts+2096(SB),G;A$18999,(F)(G*1);B	·_consts+2104(SB),G;A$18999,(F)(G*1);B	·_consts+2112(SB),G;A$18999,(F)(G*1);B	·_consts+2120(SB),G;A$19000,(F)(G*1);B	·_consts+2128(SB),G;A$19001,(F)(G*1);B	·_consts+2136(SB),G;A$19002,(F)(G*1);B	·_consts+2144(SB),G;A$19003,(F)(G*1);B	·_consts+2152(SB),G;A$19004,(F)(G*1);B	·_consts+2160(SB),G;A$19005,(F)(G*1);B	·_consts+2168(SB),G;A$19006,(F)(G*1);B	·_consts+2176(SB),G;A$19007,(F)(G*1);B	·_consts+2184(SB),G;A$19008,(F)(G*1);B	·_consts+2192(SB),G;A$19009,(F)(G*1);B	·_consts+2200(SB),G;A$19010,(F)(G*1);B	·_consts+2208(SB),G;A$19011,(F)(G*1);B	·_consts+2216(SB),G;A$19012,(F)(G*1);B	·_consts+2224(SB),G;A$18999,(F)(G*1);B	·_consts+1376(SB),G;A(G)(F*1),G;B	·_consts+1384(SB),D;A	G,(F)(D*1);a1:
r

TEXT ·Fn30079(SB),$144-28
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
L l3+20(FP),H
L l4+24(FP),M
B	32(F),R;A	M,E;B$0,(R)(E*1);C	8(M),E;B$0,(R)(E*1);C	16(M),E;B$0,(R)(E*1);C	8(H),E;B$0,(R)(E*1);C	16(H),I;A	I,92a;B$281470681743360,O;B	O,(R)(I*1);A	G,O;A(O)(R*1),O;A	N,S;X(R)(S*1),O;J	P,$2;AP	a0
A	P,l2+16(FP)
A	E,88a;C	4(G),S;C	4(N),W;Y	G,G;A$1,D;Y	N,N;Y	G,G;A	G,48a;Y	G,G;A	G,52a;Y	G,G;B	G,96a;A$1,G;B	G,128a;Y	G,G;U	ae;a0:Y	G,G;A$1,D;Y	N,N;Y	P,P;Y	S,S;Y	W,W;a1:n	G,D;K	O,O;Z	a5;C	20(H),M;A	G,(R)(M*1);C	12(H),M;X	D,S;A	S,(R)(M*1);A	O,M;Aq	D,O;X	N,O;A	O,(R)(E*1);J	M,$255;AK	a2;B	·_consts+2232(SB),E;C(E)(M*8),E;A	E,E;B(R)(E*1),E;U	a3;a2:B	·_consts+1896(SB),E;f	E,R;L(R),R;B	64(F),E;j	E,R;AC	ac;B	56(F),E;z$4,R;B(R)(E*1),S;B	8(R)(E*1),R;B	Ty9(SB),N;j	S,N;V	ab;A	D,56a;A	M,84a;A	O,76a;A	W,72a;B	P,112a;B(R),G;A	M,N;B	R,D;T	G
B	m+0(FP),G
J	40(G),$0;V	a8;B	32(G),R;A	56a,D
A	l3+20(FP),H
B	112a,P;A	84a,M;A	92a,I;A	76a,O;A	72a,W;B	F,E;B	G,F;a3:L	D,S;Az	S,E;f	E,P;J	W,M;AF	a4;K	M,M
A	l4+24(FP),M
A	O,N;U	a5;a4:A	M,(R)(I*1);K	M,M
A	l4+24(FP),M
A	O,N;a5:AB	R10B;Q	R10B,E;C(M)(E*4),I;A	I,I;C(M)(E*8),M;J	D,$3;SETGT	R10B;Q	R10B,E;X	E,(R)(I*1);C(M)(E*4),M;C	8(M),M;A	M,M;X	D,(R)(M*1);J	N,$255;AK	a6;B	·_consts+2232(SB),F;C(F)(N*8),F;A	F,F;B(R)(F*1),F;U	a7;a6:B	·_consts+1896(SB),M;f	R,M;L(M),M;B	64(F),R;j	R,M;AC	aa;B	56(F),R;z$4,M;B(M)(R*1),E;B	8(M)(R*1),D;B	Ty9(SB),M;j	E,M;V	a9;B	P,104a;B(D),G;T	G
B	m+0(FP),G
J	40(G),$0;V	a8;B	32(G),R
A	l3+20(FP),H
B	104a,P;a7:A	H,G;SUBQ	P,F;B	F,(R)(G*1)
r
a8:
r
a9:B	E,F;B	M,N;B	Ty1(SB),G;T	Tsig(SB);aa:T	Tbnd(SB);ab:B	S,F;B	Ty1(SB),G;T	Tsig(SB);ac:T	Tbnd(SB);ad:X$4,S;X$4,W;B	128a,M;INCQ	M;A	F,48a;A	I,52a;B	M,128a
A	l4+24(FP),M
A	92a,I;ae:A	S,F;A(R)(F*1),F;A	W,I;X(R)(I*1),F;J	O,F;V	af;A	48a,F;A	52a,I;U	al;af:A	D,I;n	G,D;K	O,O;V	ag;A	48a,O;A	52a,O;A	O,24a;B	96a,O;B	O,120a;A	48a,O;U	ak;ag:A	S,44a;A	W,40a;A	I,84a;C	20(H),W;A	G,(R)(W*1);A	48a,W;X	I,W;n	G,W;C	12(H),S;A	W,(R)(S*1);A	D,S;Aq	O,D;A	52a,P;X	D,P;A	P,(R)(E*1);J	O,$255;AK	ah;B	·_consts+2232(SB),D;C(D)(O*8),D;A	D,D;B(R)(D*1),D;U	ai;ah:B	·_consts+1896(SB),D;f	D,R;L(R),R
B	m+0(FP),E
B	64(E),D;j	D,R;AC	an;A	F,36a;B	56(E),D;z$4,R;B(R)(D*1),F;B	8(R)(D*1),D;B	Ty9(SB),R;j	F,R;V	am;A	O,68a;A	S,80a;A	W,32a;A	P,28a;A	N,60a;A	G,64a;B(D),G;B	E,F;A	O,N;T	G
B	m+0(FP),G
J	40(G),$0;V	a8;B	32(G),R;A	64a,G;A	60a,N
A	l3+20(FP),H
A	28a,P
A	l4+24(FP),M
A	88a,E;A	84a,I;A	68a,O;A	80a,S;A	32a,W;B	F,D;A	36a,F;ai:A	H,E;A	G,H;B	128a,I;SUBQ	H,I;Az	I,D;B	96a,H;f	D,H;B	H,(R)(E*1);J	N,O;AF	aj;K	O,O;A	S,D;A	88a,E;A	84a,I;A	44a,S;A	W,O;A	P,24a;B	H,120a
A	l3+20(FP),H
A	l2+16(FP),P
A	40a,W;U	ak;aj:A	92a,E;A	O,(R)(E*1);K	O,O;A	S,D;A	88a,E;A	84a,I;A	44a,S;A	O,N;A	P,24a;B	H,120a
A	l3+20(FP),H
A	l2+16(FP),P
A	W,O;A	40a,W;ak:AB	R10B;Q	R10B,E;C(M)(E*4),H;A	H,H;C(M)(E*8),E;J	D,$3;SETGT	DL;Q	DL,D;X	D,(R)(H*1);C(E)(D*4),H;C	8(H),H;A	H,H;A(R)(H*1),E;n	G,E;X	I,E;A	E,(R)(H*1);A	I,D
A	l3+20(FP),H
A	88a,E;A	24a,I;A	D,G;B	120a,G;B	G,96a;A	D,G;A	F,G;A	O,F;A	G,O;A	D,G;al:t	D;J	P,D;V	ad;A	P,D;B	96a,P;A	F,S;A	N,W
B	m+0(FP),F
A	I,N;A	92a,I;U	a1;am:B	R,N;B	Ty1(SB),G;T	Tsig(SB);an:T	Tbnd(SB);Af	F,F

TEXT ·Fn30312(SB),$72-32
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
L l3+20(FP),H
L l4+24(FP),M
L l5+28(FP),R
A	80(F),H;A	96(F),E;A	H,I;n	E,H;J	H,$65536;AP	a0;B	32(F),H;C-32(I),E;A	E,80(F);A	P,E;f	H,E;AI(E),E;C	56(N),I;C	328(N),O;A	O,44a;A(O)(H*1),S;A	M,W;L	E,D;BE	S;X(H)(I*1),S;L	S,I;A	G,S;B	I,G;A$-1,O;q	G,O;L	O,I;f	D,I;A	I,(H)(W*1);C	360(N),I;A(I)(H*1),I;J	R,$1;Z	a2;C-1(R),O;A	O,W;k$3,O;K	O,O;V	am;U	ai;a0:T Hp44(SB);a1:Af	F,F;U	a1;a2:
B	F,m+0(FP)
C	200(N),P;A(H)(P*1),M;K	M,M;Z	a3;C(I)(S*4),M;C	52(M),M;A	M,M;A(H)(M*1),R;C-1(R),E;A	E,(H)(M*1);J	R,$1;Z	ac;a3:C	316(N),P;A(P)(H*1),P;C-1(P),M;J	M,$2;AJ	a6;J	P,$1;V	a4;C(I)(S*4),G;C	12(G),G;A	G,G;A$19175,(H)(G*1);U	ae;a4:J	P,$2;V	a5;C(I)(S*4),G;C	12(G),G;A	G,G;A$19176,(H)(G*1);U	ae;a5:J	P,$3;V	aa;C(I)(S*4),G;C	12(G),G;A	G,G;A$19177,(H)(G*1);U	ae;a6:J	M,$4;AJ	a8;J	P,$4;V	a7;C(I)(S*4),G;C	12(G),G;A	G,G;A$19178,(H)(G*1);U	ae;a7:J	P,$5;V	aa;C(I)(S*4),G;C	12(G),G;A	G,G;A$19179,(H)(G*1);U	ae;a8:J	P,$6;V	a9;C(I)(S*4),G;C	12(G),G;A	G,G;A$19180,(H)(G*1);U	ae;a9:J	P,$7;V	aa;C(I)(S*4),G;C	12(G),G;A	G,G;A$19181,(H)(G*1);U	ae;aa:C	320(N),M;A	N,R;A(H)(R*1),E;C	24(E),I;A	P,(H)(I*1);C	20(E),P;A$16,(H)(P*1);A(H)(R*1),P;A(M)(H*1),M;X$28,P;A	M,(H)(P*1);A(H)(R*1),P;C	324(N),M;A(M)(H*1),M;X$32,P;A	M,(H)(P*1);A(H)(R*1),P;A	44a,M;A(M)(H*1),M;X$36,P;A	M,(H)(P*1);A(H)(R*1),P;f	P,H;L(H),H;B	64(F),P;j	P,H;AC	ah;B	56(F),P;z$4,H;B(P)(H*1),M;B	8(P)(H*1),D;B	Ty0(SB),H;j	M,H;V	ag;B(D),G;T	G
B	m+0(FP),G
J	40(G),$0;V	ab;B	G,F;U	ae;ab:
r
ac:C	264(N),G;A(G)(H*1),G;A(P)(H*1),D;K	G,G;V	ad;A	S,40a;B	H,56a;A	I,28a;B	M,48a;A	D,36a;A	G,32a;T Hp0(SB);A	32a,F;K	F,F;A	F,G;A	36a,D;B	56a,H;B	48a,M;A	28a,I;A	40a,S
B	m+0(FP),F
ad:Z	af;C(I)(S*4),N;C	12(N),N;A	N,N;B	F,P;A	D,F;Y	D,D;DIVL	G;A	F,(H)(M*1);A$19174,(H)(N*1);B	P,F;ae:X$32,80(F)
r
af:T	Tdiv(SB);ag:B	M,F;B	H,N;B	Ty1(SB),G;T	Tsig(SB);ah:T	Tbnd(SB);ai:X$-2,R;J	R,$3;AF	a2;X$16,M;U	ak;aj:X$-4,W;X$16,M;A	O,E;ak:C	2(P),R;A	R,R;f	H,R;AI(R),R;C-12(M),O;A	O,O;A	R,G;n	E,R;A	R,(H)(O*1);C	4(P),R;A	R,R;f	H,R;AI(R),R;C-8(M),E;A	E,E;A	R,O;n	G,R;A	R,(H)(E*1);C	6(P),R;A	R,R;f	H,R;AI(R),R;C-4(M),E;A	E,E;A	R,G;n	O,R;A	R,(H)(E*1);X$8,P;A	P,R;f	H,R;AI(R),R;A	M,E;A	R,O;n	G,R;A	R,(H)(E*1);J	W,$4;V	aj;U	a2;al:AD	O;A	E,W;A	40a,E;am:X$4,M;X$2,P;A	P,G;f	H,G;AI(G),G;A	G,40a;A	M,D;n	E,G;A	G,(H)(D*1);C-1(W),E;J	O,$1;V	al;A	E,W;A	40a,E;U	ai

TEXT ·Fn30322(SB),$72-32
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
L l3+20(FP),H
L l4+24(FP),M
L l5+28(FP),R
A	80(F),H;A	96(F),E;A	H,I;n	E,H;J	H,$65536;AP	a0;B	32(F),H;C-32(I),E;A	E,80(F);A	P,E;l(H)(E*1),E;C	56(N),I;C	328(N),O;A	O,44a;A(O)(H*1),S;A	M,W;L	E,D;BE	S;X(H)(I*1),S;L	S,I;A	G,S;B	I,G;A$-1,O;q	G,O;L	O,I;f	D,I;A	I,(H)(W*1);C	360(N),I;A(I)(H*1),I;J	R,$1;Z	a2;C-1(R),O;A	O,W;k$3,O;K	O,O;V	am;U	ai;a0:T Hp44(SB);a1:Af	F,F;U	a1;a2:
B	F,m+0(FP)
C	200(N),P;A(H)(P*1),M;K	M,M;Z	a3;C(I)(S*4),M;C	52(M),M;A	M,M;A(H)(M*1),R;C-1(R),E;A	E,(H)(M*1);J	R,$1;Z	ac;a3:C	316(N),P;A(P)(H*1),P;C-1(P),M;J	M,$2;AJ	a6;J	P,$1;V	a4;C(I)(S*4),G;C	12(G),G;A	G,G;A$19186,(H)(G*1);U	ae;a4:J	P,$2;V	a5;C(I)(S*4),G;C	12(G),G;A	G,G;A$19187,(H)(G*1);U	ae;a5:J	P,$3;V	aa;C(I)(S*4),G;C	12(G),G;A	G,G;A$19188,(H)(G*1);U	ae;a6:J	M,$4;AJ	a8;J	P,$4;V	a7;C(I)(S*4),G;C	12(G),G;A	G,G;A$19189,(H)(G*1);U	ae;a7:J	P,$5;V	aa;C(I)(S*4),G;C	12(G),G;A	G,G;A$19190,(H)(G*1);U	ae;a8:J	P,$6;V	a9;C(I)(S*4),G;C	12(G),G;A	G,G;A$19191,(H)(G*1);U	ae;a9:J	P,$7;V	aa;C(I)(S*4),G;C	12(G),G;A	G,G;A$19192,(H)(G*1);U	ae;aa:C	320(N),M;A	N,R;A(H)(R*1),E;C	24(E),I;A	P,(H)(I*1);C	20(E),P;A$16,(H)(P*1);A(H)(R*1),P;A(M)(H*1),M;X$28,P;A	M,(H)(P*1);A(H)(R*1),P;C	324(N),M;A(M)(H*1),M;X$32,P;A	M,(H)(P*1);A(H)(R*1),P;A	44a,M;A(M)(H*1),M;X$36,P;A	M,(H)(P*1);A(H)(R*1),P;f	P,H;L(H),H;B	64(F),P;j	P,H;AC	ah;B	56(F),P;z$4,H;B(P)(H*1),M;B	8(P)(H*1),D;B	Ty0(SB),H;j	M,H;V	ag;B(D),G;T	G
B	m+0(FP),G
J	40(G),$0;V	ab;B	G,F;U	ae;ab:
r
ac:C	264(N),G;A(G)(H*1),G;A(P)(H*1),D;K	G,G;V	ad;A	S,40a;B	H,56a;A	I,28a;B	M,48a;A	D,36a;A	G,32a;T Hp0(SB);A	32a,F;K	F,F;A	F,G;A	36a,D;B	56a,H;B	48a,M;A	28a,I;A	40a,S
B	m+0(FP),F
ad:Z	af;C(I)(S*4),N;C	12(N),N;A	N,N;B	F,P;A	D,F;Y	D,D;DIVL	G;A	F,(H)(M*1);A$19185,(H)(N*1);B	P,F;ae:X$32,80(F)
r
af:T	Tdiv(SB);ag:B	M,F;B	H,N;B	Ty1(SB),G;T	Tsig(SB);ah:T	Tbnd(SB);ai:X$-2,R;J	R,$3;AF	a2;X$16,M;U	ak;aj:X$-4,W;X$16,M;A	O,E;ak:C	2(P),R;A	R,R;l(H)(R*1),R;C-12(M),O;A	O,O;A	R,G;n	E,R;A	R,(H)(O*1);C	4(P),R;A	R,R;l(H)(R*1),R;C-8(M),E;A	E,E;A	R,O;n	G,R;A	R,(H)(E*1);C	6(P),R;A	R,R;l(H)(R*1),R;C-4(M),E;A	E,E;A	R,G;n	O,R;A	R,(H)(E*1);X$8,P;A	P,R;l(H)(R*1),R;A	M,E;A	R,O;n	G,R;A	R,(H)(E*1);J	W,$4;V	aj;U	a2;al:AD	O;A	E,W;A	40a,E;am:X$4,M;X$2,P;A	P,G;l(H)(G*1),G;A	G,40a;A	M,D;n	E,G;A	G,(H)(D*1);C-1(W),E;J	O,$1;V	al;A	E,W;A	40a,E;U	ai

TEXT ·Fn3045(SB),$160-44
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
L l3+20(FP),H
L l4+24(FP),M
L l5+28(FP),R
L l6+32(FP),E
L l7+36(FP),I
B	32(F),D;A	80(F),P;A	P,112a;C-32(P),R;A	R,80(F);A	N,R;B	R,144a;A$-1,(D)(R*1);X$-24,P;A	H,N;A	M,G;A$21322912,H;A	E,M;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn3037(SB);L 32a,F
B	m+0(FP),D
J	40(D),$0;V	ak;K	F,F;Z	a0;B	32(D),G;A	112a,H;C-24(H),P;A(P)(G*1),N;K	N,N;Z	as;A	F,76a;B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn11415(SB)
B	m+0(FP),G
J	40(G),$0;V	ak;B	G,D;A	112a,H;A	76a,F;U	as;a0:B	D,F;A$21322912,N
A	l6+32(FP),G
B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn14354(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	ak;B	32(D),R;A	112a,H;C-24(H),E;A(E)(R*1),N;J	F,$-1;V	a2;K	N,N;Z	a1;B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn11415(SB)
B	m+0(FP),G
J	40(G),$0;V	ak;B	32(G),R;B	G,D;A	112a,H;a1:f	·_consts+168(SB),R;J(R),$28;A$1,F;A$2,G;Ac	G,F;U	as;a2:A	F,108a;C-8(H),E
A	l1+12(FP),I
A	I,(R)(E*1);C-12(H),E
A	l2+16(FP),I
A	I,(R)(E*1);K	I,I;V	a3;Y	I,I;Y	G,G;U	am;a3:A	N,104a;A	E,140a;C	16(N),I;A	I,136a;A(I)(R*1),O;C	20(N),S;A	S,100a;Y	G,G;A$-1,P;Y	M,M;U	a5;a4:A	140a,E;A	N,S;A	G,O;A	F,M;A	108a,F;A	I,G;a5:A	O,72a;A	P,88a;A	S,92a;A	M,84a;A	G,96a;A(R)(E*1),E;A	E,132a;C-16(H),I;C-4(H),O;A	O,(R)(I*1);C-20(H),I;A	I,128a;A$4,(R)(I*1);C-16(H),R;C-20(H),M;C-8(H),I;C-12(H),O;K	E,E;A$0,G;y	I,G;A$0,P;y	O,P;A	F,N;A	R,H;B	D,F;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn14357(SB);L 32a,F
B	m+0(FP),D
J	40(D),$0;V	ak;B	32(D),R;A	128a,E;A(E)(R*1),E;J	E,$4;Z	aj;J	F,$-1;Z	a6;A	84a,F;U	aa;a6:B	·_consts+168(SB),E;A(E)(R*1),E;J	E,$1;V	a7;A	84a,F;U	aa;a7:J	E,$25;V	a8;A$4,F;U	aa;a8:J	E,$28;V	a9;A$5,F;U	aa;a9:A$6,F;aa:
A	l5+28(FP),E
A	96a,I;J	E,I;AC	ab;A	112a,H
A	l7+36(FP),O
B	144a,S;A	136a,W;A	88a,P;A	92a,N;A	72a,G;U	ai;ab:A	112a,H;C-4(H),O;A(O)(R*1),O;A	92a,S;A	S,W;A(W)(R*1),W;J	W,O;V	ad;A	88a,O;J	O,$-1;Ac	I,O;A	72a,W;J	W,$4;Z	ac;X$-4,W;X$4,S;A	O,P;A	S,N;A	W,G
A	l7+36(FP),O
B	144a,S;A	136a,W;U	ai;ac:B	144a,S;A	O,(R)(S*1)
A	l7+36(FP),O
K	O,O;V	ag;U	al;ad:A	104a,N;n	N,S;C-20(S),W;J	W,$5;AF	ae;Y	G,G;A$4,P;U	au;ae:Y	G,G;af:C(G)(N*1),W;C	20(W),W;A	W,W;A(W)(R*1),W;J	W,O;Z	ah
A	l7+36(FP),O
B	144a,S;ag:A	136a,W;A(W)(R*1),G;A$-1,P;A	100a,N;U	ai;ah:A	136a,W;A(W)(R*1),O;n	G,O;n	G,S;C-20(S),P;w$2,P;X$-4,O;C(G)(N*1),S;C	24(S),S;A	W,G;A	88a,W;X	W,P;A	G,W;A	S,N;A	O,G
A	l7+36(FP),O
B	144a,S;ai:t	I;A	132a,W;K	W,W;V	a4;U	al;aj:A	112a,H
A	l5+28(FP),E
A	96a,I;A	84a,F;U	al;ak:Y	F,F
A F,r0+40(FP)
r
al:A	104a,N;K	N,N;Z	an;A	F,G;am:A	I,120a;A	G,124a;B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;V	ak;B	32(F),R;B	F,D;A	112a,H
A	l5+28(FP),E
A	124a,F;A	120a,I;an:A	F,80a;A	I,116a;A	108a,G;A	G,P;A(R)(P*1),N;J	N,$-1;Z	ao;B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn37849(SB)
B	m+0(FP),F
B	32(F),R;A	80a,F;A	108a,G
B	m+0(FP),D
A	112a,H
A	l5+28(FP),E
A	116a,I;ao:C	4(G),P;A(P)(R*1),N;J	N,$-1;Z	ap;B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn37849(SB)
B	m+0(FP),F
B	32(F),R;A	80a,F;A	108a,G
B	m+0(FP),D
A	112a,H
A	l5+28(FP),E
A	116a,I;ap:C	8(G),P;A(P)(R*1),N;J	N,$-1;Z	aq;B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn37849(SB)
B	m+0(FP),F
B	32(F),R;A	108a,G;B	F,D;aq:C	24(G),H;A	H,140a;X$20,G;A	G,136a;A(G)(R*1),N;B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),G;A	140a,D;A(D)(G*1),N;A	136a,D;A(D)(G*1),G;J	G,N;Z	ar;B F,(d);A N,8a;T ·gcasmFwdFn38023(SB)
B	m+0(FP),F
ar:A	108a,N;B F,(d);A N,8a;T ·gcasmFwdFn38023(SB)
A	l5+28(FP),G
A	116a,D;J	G,D;A	80a,F;A$9,G;A	F,D;Am	G,D;K	F,F;y	F,D;A	112a,H;A	D,F
B	m+0(FP),D
as:A	H,80(D)
A F,r0+40(FP)
r
at:A	M,G;A	E,P
A	l5+28(FP),E
au:C(P)(N*1),M;C	20(M),M;A	M,M;A(M)(R*1),M;C(G)(N*1),E;C	20(E),E;A	E,E;A(E)(R*1),E;J	E,M;V	av;C	4(G),D;J	E,M;A	D,M
B	m+0(FP),D
U	aw;av:A$0,M;aw:V	ax;Y	G,G;ax:n	G,P;C	4(P),E;J	E,W;AF	at
A	l5+28(FP),E
A	M,G;U	af

TEXT ·Fn31082(SB),$208-28
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
L l3+20(FP),H
B	32(F),D;A	80(F),R;C-16(R),E;A	E,80(F);C-4(R),E;A$0,(D)(E*1);C	4(N),I;A(I)(D*1),I;C	8(I),O;A(O)(D*1),O;K	H,H;A$0,S;A	P,W;y	S,P;K	P,P;Z	a0;A$3,S;U	a5;a0:A	N,S;u$0,(D)(S*1);K	W,W;Z	a1;C	3116(I),P;l(D)(P*1),P;J	W,P;Z	a1;A$3,S;U	a5;a1:C	3108(I),P;A(P)(D*1),P;J	P,G;AK	a2;A$3,S;U	a5;a2:
B	F,m+0(FP)
A	N,l0+8(FP)
A	G,l1+12(FP)
A	W,132a
A	H,l3+20(FP)
A	R,92a;A	E,128a;A	I,80a;A	O,104a;B	S,184a;C	20(N),E;A	E,124a;A(E)(D*1),P;C	3112(I),E;A(E)(D*1),E;A	E,88a;C(E)(G*8),E;A	E,E;A(E)(D*1),H;A	H,100a;t	H;A	H,76a;C	24(N),E;A	E,120a;A(E)(D*1),M;X$-4,R;A	R,116a;A	O,N;A$4,G;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;A R,28a;T ·gcasmFwdFn30786(SB);L 32a,F
B	m+0(FP),D
J	40(D),$0;V	a4;B	32(D),E;A	120a,I;A	F,(E)(I*1);A	128a,O;A(O)(E*1),S;K	S,S;V	a3;A	124a,S;A	76a,W;A	W,(E)(S*1);A	100a,S;J	S,$-1;Z	a6;A	80a,W;A	132a,H
A	l3+20(FP),G
A	l1+12(FP),N
A	88a,P;Y	M,M;U	ab;a3:B	D,F;A	92a,R;U	a5;a4:Y	F,F
A F,r0+24(FP)
r
a5:A	R,80(F);A	S,F
A F,r0+24(FP)
r
a6:
A	l0+8(FP),I
C	8(I),S
A	l1+12(FP),W
A	W,(E)(S*1);A	132a,H;K	H,H;Z	a9;C	12(I),O;A(O)(E*1),P;X$16,I;A	I,124a;A(I)(E*1),M;B	D,F;A	104a,N;A$4,G;A	116a,R;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;A R,28a;T ·gcasmFwdFn30786(SB);L 32a,F
B	m+0(FP),D
J	40(D),$0;V	a4;B	32(D),H;A	124a,M;A	F,(H)(M*1);A	128a,M;A(M)(H*1),R;K	R,R;Z	a7;B	D,F;A	R,S;A	92a,R;U	a5;a7:A	132a,P;A	P,R;q$2,R;K	R,R;V	a8
A	l0+8(FP),I
A	M,O;B	H,E;A	P,H;U	a9;a8:B	H,192a;A	F,N
A	l3+20(FP),G
A	R,P;B	D,F;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB)
B	m+0(FP),D
A	132a,H
A	l0+8(FP),I
A	128a,O;B	192a,E;a9:B	184a,G;u$1,(E)(G*1);C	12(I),G;A	H,(E)(G*1);A(E)(O*1),S;B	D,F;A	92a,R;U	a5;aa:t	M;ab:K	M,M;V	ac;A	F,R;A$65536,(E)(R*1);U	ap;ac:C(P)(N*8),R;C	4(R),R;A	R,R;A(R)(E*1),R;C(R)(M*4),R;C-4(R),R;A	R,R;A(R)(E*1),R;C	3120(W),O;A(O)(E*1),O;J	O,R;AC	aq;K	H,H;V	ad;C(F)(M*4),O;A	O,O;A$0,(E)(O*1);A	128a,O;U	ap;ad:A	R,96a;C	3124(W),O;C(F)(M*4),D;A	D,D;A(O)(E*1),O;A	O,84a;A$65536,(E)(D*1);A	G,D;A$8,G;A	G,72a;A	D,G;U	af;ae:AD	H;C	12(W),D;X$4,G
A	l1+12(FP),N
A	88a,P;A	80a,W;A	D,72a
A	l3+20(FP),D
af:C(O)(R*4),D;A	D,D;A(D)(E*1),D;A	72a,W;C(W)(D*1),N;C-4(N),N;A	N,N;A(N)(E*1),N;C(W)(D*1),P;K	N,N;Z	an;A	G,S;A(S)(E*1),S;J	S,N;V	ag;A	100a,S;U	an;ag:C(W)(D*1),D;C-8(D),D;A	D,D;A(D)(E*1),D;J	D,S;AU	ao;A	P,P;A(P)(E*1),P;J	P,S;AW	ao;C(F)(M*4),F;A	F,F;A(E)(F*1),F;J	S,N;AP	aj;A	P,D;n	N,P;L	P,N;B	N,152a;BD	N;n	S,D;K	P,P;B	152a,S;Ay	N,S;AN	S,S;V	ah;A$2147483647,N;U	ai;ah:B	S,N;BA$1,S;L	D,R;B	R,144a;BD	R;L	F,O;B	O,136a;BD	O;K	D,D;B	144a,W;Ay	R,W;K	F,F;B	E,R;B	136a,E;Ay	O,E;Az	E,W;Ah(S)(W*1),E;A	F,O;B	E,F;A	D,E;Y	D,D;DIVQ	N;A	E,D;B	R,E;A	72a,W;B	F,N;A	O,F;A	96a,R;A	84a,O;ai:A	N,108a;AV$31,F;AA$1,F;A	F,S;As	F;As	N;K	D,D;AO	F,S;A	S,D;As	S;K	P,P;AO	S,D;K	D,D;A	108a,D;AO	N,D;U	am;aj:n	D,N;L	N,P;B	P,176a;BD	P;n	D,S;K	N,N;B	176a,D;Ay	P,D;AN	D,D;V	ak;A$2147483647,D;U	al;ak:B	D,P;BA$1,D;L	S,R;B	R,168a;BD	R;L	F,O;B	O,160a;BD	O;K	S,S;B	168a,W;Ay	R,W;K	F,F;B	E,R;B	160a,E;Ay	O,E;Az	E,W;f	W,D;A	F,E;B	D,F;Y	D,D;DIVQ	P;A	84a,O;A	72a,W;B	F,D;A	E,F;B	R,E;A	96a,R;al:A	D,112a;AV$31,F;AA$1,F;A	F,P;As	F;As	D;K	S,S;AO	F,P;A	P,S;As	P;K	N,N;AO	P,S;K	S,S;A	112a,S;AO	D,S;A	S,D;am:A(I)(E*1),F;C(F)(M*4),S;A	S,S;A	D,(E)(S*1);A	100a,S;an:J	H,$1;V	ae
A	l3+20(FP),G
B	m+0(FP),D
A	l1+12(FP),N
A	132a,H;A	88a,P;A	128a,O;A	80a,W;U	ap;ao:C(F)(M*4),D;A	D,D;A$0,(E)(D*1)
A	l3+20(FP),G
B	m+0(FP),D
A	l1+12(FP),N
A	132a,H;A	88a,P;A	128a,O;A	100a,S;A	80a,W;ap:J	M,S;V	aa;U	a6;aq:B	D,F;A	92a,R;A$3,S;U	a5

TEXT ·Fn33372(SB),$128-20
c
B m+0(FP),F
L l0+8(FP),N
B	32(F),D;A	80(F),G;A	G,44a;C-64(G),H;A	H,80(F);C	8(N),H;A(H)(D*1),H;C	44(H),P;A(P)(D*1),P;C	16(H),M;A(M)(D*1),M;C	20(H),R;A(R)(D*1),R;A	M,E;q$8,M;K$12,E;A$0,E;y	R,E;Y	M,E;Y	P,E;K	P,P;AW	a1;X$40,H;A	P,M;k$3,P;A(H)(D*1),H;J	M,$4;AF	a0;A	H,R;Y	I,I;U	b0;a0:Y	M,M;U	aw;a1:C	4(N),H;A(H)(D*1),P;X$16,P;A(P)(D*1),P;K	P,P;Z	af;A	H,116a;A	E,52a;C-4(G),H;A	H,112a;A$0,(D)(H*1);X$-4,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn33371(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	ac;B	32(D),H;A	112a,P;A(P)(H*1),P;K	P,P;AJ	ab;A	F,48a;A	44a,N;C-52(N),P;A	P,60a;C-8(N),M;A$0,(H)(M*1);C-36(N),M;A	M,112a;A	F,(H)(M*1);A	P,R;A$26273368,(H)(R*1);K	F,F;V	a2;C-12(N),R;A$0,(H)(R*1);C-32(N),R;A$4294967295,E;B	E,(H)(R*1);C-24(N),R;B	E,(H)(R*1);U	a4;a2:A	F,N;B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn35421(SB);L 16a,F
B	m+0(FP),G
B	32(G),D;C-1(F),H;A	44a,P;C-12(P),M;A	M,108a;C-20(P),M;A	M,104a;C-28(P),M;A	M,100a;X$-32,P;A	P,96a;A	H,(D)(P*1);A	112a,H;A(H)(D*1),N;B	G,F;B F,(d);A N,8a;T ·gcasmFwdFn35401(SB);L 16a,F
B	m+0(FP),G
B	32(G),D;A	108a,H;A	F,(D)(H*1);A	104a,H;A$0,(D)(H*1);A	100a,P;B$-4294967296,M;B	M,(D)(P*1);A	96a,P;A(P)(D*1),P;K	P,P;AU	a3;A	48a,F;A	44a,N;A	60a,P;A	112a,M;B	D,H;B	G,D;U	a4;a3:A	112a,H;A(H)(D*1),N;B	G,F;Y	G,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn35423(SB);L 16a,F
B	m+0(FP),D
B	32(D),H;A	104a,P;A	F,(H)(P*1);A	112a,P;A(P)(H*1),N;B	D,F;Y	G,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn35422(SB);L 16a,F
B	m+0(FP),D
B	32(D),H;A	44a,P;C-24(P),M;A	F,(H)(M*1);A	48a,F;A	P,N;A	60a,P;A	112a,M;a4:C-40(N),R;A	R,108a;A$0,(H)(R*1);C-16(N),E;A	E,104a;A$0,(H)(E*1);C-20(N),I;A	I,100a;A(H)(I*1),O;C-24(N),S;A	S,96a;A(H)(S*1),W;J	W,O;AP	a5;C-44(N),W;A	O,(H)(W*1);C-48(N),W;A	O,(H)(W*1);t	O;A	O,(H)(I*1);Y	G,G;U	a8;a5:C-28(N),O;A(H)(O*1),G;C-32(N),W;A(H)(W*1),W;J	W,G;AJ	a7;C-12(N),O;A(H)(O*1),O;K	O,O;AJ	a6;Y	G,G;U	a9;a6:C-48(N),P;A$-1,(H)(P*1);A$1,(H)(E*1);A(H)(M*1),P;X$44,P;A(H)(P*1),N;B	D,F;Y	G,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn35883(SB);L 16a,F
B	m+0(FP),D
B	32(D),H;A	44a,N;A	60a,P;A	112a,M;A	108a,R;A	104a,E;A	100a,I;A	96a,S;A	F,G;A	48a,F;U	a8;a7:t	G;A	G,40a;A	G,(H)(O*1);A(H)(M*1),N;B	D,F;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn35423(SB);L 16a,F
B	m+0(FP),D
B	32(D),H;A	100a,P;A	F,(H)(P*1);A	112a,P;A(P)(H*1),N;B	D,F;A	40a,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn35422(SB);L 16a,F
B	m+0(FP),D
B	32(D),H;A	96a,P;A	F,(H)(P*1);A	100a,M;A(M)(H*1),R;A	44a,E;C-44(E),I;A	R,(H)(I*1);C-48(E),I;A	R,(H)(I*1);t	R;A	R,(H)(M*1);A	48a,F;A	E,N;A	60a,P;A	112a,M;A	108a,R;A	104a,E;A	100a,I;A	96a,S;Y	G,G;a8:A	G,(H)(R*1);A$1,G;a9:K	G,G;Z	aa;A	116a,O;A	52a,W;U	ai;aa:A	52a,G;U	ag;ab:Y	G,G;U	ad;ac:Y	F,F
A F,r0+16(FP)
r
ad:K	F,F;V	ae;B	D,F;A	G,E;A	44a,G;U	af;ae:A	G,68a;A	F,N;B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn35414(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	ac;A	F,N;B	G,F;B F,(d);A N,8a;T ·gcasmFwdFn33742(SB)
B	m+0(FP),G
J	40(G),$0;V	ac;B	G,F;A	44a,G;A	68a,E;af:A	G,80(F);A	E,F
A F,r0+16(FP)
r
ag:A	G,72a;B	D,F;A	P,N;B F,(d);A N,8a;T ·gcasmFwdFn35724(SB);L 16a,F
B	m+0(FP),F
J	40(F),$0;V	ac;A	48a,F
B	m+0(FP),D
A	72a,G;U	ad;ah:
B	m+0(FP),D
A	60a,P;A	F,M;ai:C-48(N),G;A(H)(G*1),F;K	F,F;AP	av;A(H)(O*1),P;A(P)(H*1),P;C	8(P),D;A(H)(D*1),D;J	F,$55295;AK	aj;A	F,56a;A	P,P;w$4,F;k$268435454,F;X(H)(P*1),F;A	F,P;l(P)(H*1),P;A	M,F;A	56a,M;k$31,M;C(M)(P*4),P;U	ap;aj:J	F,$65535;AK	am;A	P,P;A(H)(P*1),P;J	F,$56320;AH	ak;A	F,84a;A$640,F;A	F,64a;A	84a,F;U	al;ak:A	F,88a;Y	F,F;A	F,64a;A	88a,F;al:A	64a,M;X	P,M;A	F,P;w$4,F;k$268435454,F;X	F,M;A	M,M;l(M)(H*1),M;k$31,P;C(P)(M*4),P;A	112a,F;U	ap;am:J	F,$1114111;AC	an;A	M,F;A$128,P;U	ap;an:C	32(P),M;A(M)(H*1),M;J	M,F;AJ	ao;C	36(P),M;A(M)(H*1),P;A	112a,F;U	ap;ao:A	P,M;A(H)(M*1),M;A	F,P;w$10,F;k$4194302,F;X	M,F;B	·_consts+2240(SB),O;X	F,O;l(O)(H*1),O;A	P,F;w$4,P;k$126,P;X	P,M;C(M)(O*2),M;A	M,M;l(M)(H*1),M;k$31,F;C(F)(M*4),P;A	112a,F;A	116a,O;ap:C(D)(P*4),D;A	D,D;A(D)(H*1),D;A(H)(I*1),P;A(H)(S*1),M;Y	D,W;J	M,P;AP	aq;C-44(N),D;A	P,(H)(D*1);A	P,(H)(G*1);C	1(P),D;A	D,(H)(I*1);Y	G,G;U	at;aq:A	W,80a;C-28(N),D;A(H)(D*1),P;C-32(N),M;A(H)(M*1),M;J	M,P;AJ	as;A(H)(E*1),D;C-12(N),P;A(H)(P*1),P;J	P,D;AJ	ar;Y	G,G;U	au;ar:A$-1,(H)(G*1);C	1(D),P;A	P,(H)(E*1);A(H)(F*1),P;X$44,P;A(H)(P*1),N
B	m+0(FP),F
A	D,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn35883(SB);L 16a,F
B	m+0(FP),D
B	32(D),H;A	44a,N;A	108a,R;A	104a,E;A	100a,I;A	116a,O;A	96a,S;A	80a,W;A	F,G;A	112a,F;U	at;as:A	G,92a;C	1(P),G;A	G,76a;A	G,(H)(D*1);A(H)(F*1),N
B	m+0(FP),F
B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn35423(SB);L 16a,F
B	m+0(FP),D
B	32(D),H;A	100a,P;A	F,(H)(P*1);A	112a,P;A(P)(H*1),N;B	D,F;A	76a,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn35422(SB);L 16a,F
B	m+0(FP),D
B	32(D),H;A	96a,P;A	F,(H)(P*1);A	100a,M;A(M)(H*1),R;A	44a,E;C-44(E),I;A	R,(H)(I*1);A	92a,I;A	R,(H)(I*1);t	R;A	R,(H)(M*1);A	112a,F;A	E,N;A	108a,R;A	104a,E;A	M,I;A	116a,O;A	P,S;A	80a,W;Y	G,G;at:A	G,(H)(R*1);A$1,G;au:K	G,G;V	ah
B	m+0(FP),D
A	60a,P;A	W,G;U	ag;av:A	W,G;U	ag;aw:C(H)(M*4),H;U	ay;ax:AD	P;X$4,H;t	M;A	O,G;ay:A	H,R;A(R)(D*1),R;L	M,I;A	G,O;B	I,G;q	G,R;L	R,R;L	E,E;At	R,E;J	P,$1;V	ax;A	O,G;U	a1;az:X$16,H;A	44a,G;A	O,M;b0:A	H,O;A(O)(D*1),O;C	4(H),S;A	S,S;A(S)(D*1),S;C	8(H),W;A	W,W;A(W)(D*1),W;C	12(H),F;A	F,F;A(F)(D*1),F;L	I,G;q	G,O;L	O,O;L	E,E;At	O,E;L	E,E;C	1(I),O;L	O,G;q	G,S;L	S,O;At	O,E;L	E,E;C	2(I),O;L	O,G;q	G,W;L	W,O;At	O,E;L	E,E;C	3(I),O;L	O,G;q	G,F;L	F,O;At	O,E;X$4,I;A	M,O;k$2147483644,M;J	M,I;V	az;K	P,P;Z	b1
B	m+0(FP),F
A	44a,G;A	R,H;A	I,M;U	aw;b1:
B	m+0(FP),F
A	44a,G;U	a1

TEXT ·Fn33377(SB),$96-24
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
L l3+20(FP),H
B	32(F),D;A	H,H;A(H)(D*1),M;K	M,M;AJ	bi;L	G,M;j	M,$7;AK	bh;Ah ·Fn33377_jt54(SB),R;U(R)(M*8);v$0x0F;v$0x1F;v$0x80;AS$0xA9856B36;v$0x0F;v$0x1F;v$0x80;AS$0x567A94C9;U a0;v$0x0F;v$0x1F;v$0x80;AS$0xA987A98C;v$0x0F;v$0x1F;v$0x80;AS$0x56785673;U a1;v$0x0F;v$0x1F;v$0x80;AS$0xF53EA85D;v$0x0F;v$0x1F;v$0x80;AS$0x0AC157A2;U a2;v$0x0F;v$0x1F;v$0x80;AS$0xF52D1D54;v$0x0F;v$0x1F;v$0x80;AS$0x0AD2E2AB;U a3;v$0x0F;v$0x1F;v$0x80;AS$0xF529F7E6;v$0x0F;v$0x1F;v$0x80;AS$0x0AD60819;U a4;v$0x0F;v$0x1F;v$0x80;AS$0xF9176A28;v$0x0F;v$0x1F;v$0x80;AS$0x06E895D7;U a5;v$0x0F;v$0x1F;v$0x80;AS$0xF9113716;v$0x0F;v$0x1F;v$0x80;AS$0x06EEC8E9;U a6;v$0x0F;v$0x1F;v$0x80;AS$0xF9144D39;v$0x0F;v$0x1F;v$0x80;AS$0x06EBB2C6;U a7;a0:A$2048,M;U	a8;a1:C	8(N),M;A(D)(M*1),M;X$16,M;Q(D)(M*1),M;K$12,M;A$21,M;A$20,R;y	R,M;U	a9;a2:C	8(N),R;A(D)(R*1),R;X$16,R;A(D)(R*1),R;k$768,R;J	R,$512;A$25,E;A$24,I;Ac	I,E;K	R,R;A$16,M;y	E,M;U	a9;a3:A$1024,M;U	a8;a4:A$1,M;U	a8;a5:C	8(N),R;A(D)(R*1),R;X$16,R;A(D)(R*1),M;AV$12,M;U	a9;a6:A$16,M;U	a9;a7:A$2,M;a8:C	8(N),R;A(D)(R*1),R;X$16,R;A(D)(R*1),R;K	M,R;A$16,M;A$17,R;y	R,M;a9:J	P,M;Z	bg;C	8(N),M;C	12(N),R;A(R)(D*1),R;X$20,R;A(D)(M*1),E;A(R)(D*1),R;J	P,$-1;V	aa;J	R,E;Z	bf;aa:
B	F,m+0(FP)
A	N,l0+8(FP)
A	G,l1+12(FP)
A	P,l2+16(FP)
C	8(E),I;A(I)(D*1),I;J	I,$2;AP	ad;B	H,80a;A	M,76a;A	E,64a;A	R,68a;A$824,N;B F,(d);A N,8a;T ·gcasmFwdFn34278(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	ab;K	F,F;Z	be;A	F,N;B	G,F;A	64a,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn33144(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	ab;A	F,60a;B	D,F;A	64a,N;B F,(d);A N,8a;T ·gcasmFwdFn34825(SB)
B	m+0(FP),F
J	40(F),$0;Z	ac;ab:
r
ac:B	32(F),D;A	76a,H;A	60a,M;A	M,(D)(H*1);C	8(M),H;t(D)(H*1)
A	l1+12(FP),G
A	l0+8(FP),N
B	80a,H
A	l2+16(FP),P
A	68a,R;A	M,E;ad:C-1(G),M;J	M,$2;AJ	aq;J	G,$1;V	ah;C	16(R),M;A(D)(H*1),R;A(D)(M*1),M;K	R,R;AJ	bc;C	16(E),R;A(D)(R*1),I;k$-13,I;J	P,$-1;V	ae;k$12,M;AA	I,M;A	M,(D)(R*1);U	bc;ae:J	P,$20;V	af;AA$4,I;A	I,(D)(R*1);U	bc;af:J	P,$21;V	ag;A	I,(D)(R*1);U	bc;ag:A$1,(D)(H*1);U	bc;ah:J	G,$2;V	am;C	16(R),M;A(D)(H*1),R;A(D)(M*1),M;K	R,R;AJ	bc;C	16(E),R;A(D)(R*1),I;C	1(P),O;A	I,S;k$-769,I;J	O,$17;AJ	aj;J	P,$-1;V	ai;k$768,M;AA	M,I;A	I,(D)(R*1);U	bc;ai:J	P,$16;V	al;A	I,(D)(R*1);U	bc;aj:J	P,$24;V	ak;AA$512,I;A	I,(D)(R*1);U	bc;ak:J	P,$25;V	al;AA$768,S;A	S,(D)(R*1);U	bc;al:A$1,(D)(H*1);U	bc;am:J	G,$3;V	b8;C	16(R),M;A(D)(H*1),R;A(D)(M*1),M;K	R,R;AJ	bc;J	P,$-1;V	an;C	16(E),R;A(D)(R*1),I;Y	I,M;k$1024,M;Y	I,M;A	M,(D)(R*1);U	bc;an:J	P,$16;V	ao;C	16(E),M;k$-1025,(D)(M*1);U	bc;ao:J	P,$17;V	ap;C	16(E),M;AA$1024,(D)(M*1);U	bc;ap:A$1,(D)(H*1);U	bc;aq:J	M,$4;AJ	b0;J	G,$4;V	au;C	16(R),M;A(D)(H*1),R;A(D)(M*1),M;K	R,R;AJ	bc;J	P,$-1;V	ar;C	16(E),R;A(D)(R*1),I;Y	I,M;k$1,M;Y	I,M;A	M,(D)(R*1);U	bc;ar:J	P,$16;V	as;C	16(E),M;k$-2,(D)(M*1);U	bc;as:J	P,$17;V	at;C	16(E),M;AA$1,(D)(M*1);U	bc;at:A$1,(D)(H*1);U	bc;au:J	G,$5;V	b8;C	16(R),M;A(D)(H*1),R;A(D)(M*1),M;K	R,R;AJ	ay;C	16(E),R;A(D)(R*1),I;k$-61441,I;J	P,$-1;V	av;k$61440,M;AA	I,M;A	M,(D)(R*1);A	P,M;U	az;av:J	P,$3;AC	aw;J	P,$15;V	ax;aw:A	P,M;q$12,P;AA	I,P;A	P,(D)(R*1);U	az;ax:A$1,(D)(H*1);A	P,M;U	az;ay:A	P,M;az:A	M,P;U	bc;b0:J	G,$6;V	b4;C	1(P),M;L	M,R;A	G,I;B	R,G;A$1,O;q	G,O;K$393217,O;Z	b1;J	M,$18;Aw	R8B;Q	R8B,M;U	b2;b1:Y	M,M;b2:K	M,M;Z	b3;A	I,G;U	bc;b3:A$1,(D)(H*1)
r
b4:J	G,$7;V	b8;C	16(R),M;A(D)(H*1),R;A(D)(M*1),M;K	R,R;AJ	bc;J	P,$-1;V	b5;C	16(E),R;A(D)(R*1),I;Y	I,M;k$2,M;Y	I,M;A	M,(D)(R*1);U	bc;b5:J	P,$16;V	b6;C	16(E),M;k$-3,(D)(M*1);U	bc;b6:J	P,$17;V	b7;C	16(E),M;AA$2,(D)(M*1);U	bc;b7:A$1,(D)(H*1);U	bc;b8:C	16(R),M;A(D)(H*1),R;A(D)(M*1),M;K	R,R;AJ	bc;J	P,$-1;V	b9;C	16(E),R;A(D)(R*1),I;Y	I,M;k$2048,M;Y	I,M;A	M,(D)(R*1);U	bc;b9:J	P,$16;V	ba;C	16(E),M;k$-2049,(D)(M*1);U	bc;ba:J	P,$17;V	bb;C	16(E),M;AA$2048,(D)(M*1);U	bc;bb:A$1,(D)(H*1);bc:A(D)(H*1),H;K	H,H;AJ	bi;A	E,72a;C	4(N),H;A(D)(H*1),N;C	56(E),P;A	E,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn33162(SB);L 24a,F
B	m+0(FP),D
B	32(D),D;A	72a,H;X$52,H;A	F,(D)(H*1)
A	l1+12(FP),H
L	H,G;A$1,H;q	G,H
A	l2+16(FP),M
J	M,$-1;Z	bd
A	l0+8(FP),F
X$56,F;Ah(D)(F*1),G;L(G),G;L	H,N;Ak	N,G;A	G,(D)(F*1);U	bi;bd:
A	l0+8(FP),F
X$56,F;L	H,G;NOTQ	G;k	G,(D)(F*1)
r
be:B	32(G),F;B	80a,G;A$7,(F)(G*1)
r
bf:C	56(N),F;k$31,G;A$-2,N;AG	G,N;k	N,(D)(F*1)
r
bg:C	56(N),F;Ah(D)(F*1),N;L(N),N;L	G,G;A$1,H;q	G,H;L	H,H;Ak	H,N;A	N,(D)(F*1)
r
bh:A$1,(D)(H*1)
r
bi:
r

TEXT ·Fn33835(SB),$72-28
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
A	80(F),H;A	96(F),M;A	H,R;n	M,H;J	H,$65536;AP	a0
B	F,m+0(FP)
A	N,l0+8(FP)
A	G,l1+12(FP)
A	P,l2+16(FP)
C-32(R),H;B	32(F),M;A	H,80(F);U	a3;a0:T Hp44(SB);a1:Af	F,F;U	a1;a2:B	32(H),M
A	l0+8(FP),N
C	384(N),R;A	F,(M)(R*1);C	388(N),R;A	F,(M)(R*1);C	392(N),R;A(R)(M*1),R;J	R,F;A$0,R;A$2,E;y	E,R;A	52a,E;A	R,(M)(E*1);B	H,F
A	l1+12(FP),G
A	l2+16(FP),P
a3:C	380(N),H;A(H)(M*1),R;K	R,R;Z	ae;J	R,$2;V	a4;C	388(N),R;A(M)(R*1),E;C	392(N),I;A(M)(I*1),I;J	I,E;Z	a7;U	a9;a4:J	R,$3;AP	a5;C	388(N),E;A(M)(E*1),I;C	408(N),O;A(O)(M*1),O;C	404(N),S;f	M,S;AI(S),S;A	S,W;w$5,S;K	W,W;AO	O,S;J	I,S;V	aa;a5:A	H,52a;J	R,$1;Z	a8;J	R,$4;V	a6;C	376(N),R;A(M)(R*1),R;C	392(N),E;C	384(N),I;C	28(R),O;f	M,O;L(O),O;B	64(F),S;A(M)(E*1),E;A(M)(I*1),M;j	S,O;AC	b1;B	56(F),I;z$4,O;B(O)(I*1),S;B	8(O)(I*1),D;B	Ty3(SB),I;j	S,I;V	b0;B(D),H;n	M,E;A	R,N;A	E,G;A$1,P;g$-24;T	H;g$24
B	m+0(FP),F
J	40(F),$0;V	ar;B	32(F),M
A	l1+12(FP),G
A	l0+8(FP),N
A	52a,H
A	l2+16(FP),P
a6:C	392(N),R;A(M)(R*1),R;C	384(N),E;A	R,(M)(E*1);a7:A$0,(M)(H*1);U	a3;a8:C	376(N),R;A(M)(R*1),R;C	24(R),E;f	E,M;L(M),M;B	64(F),E;j	E,M;AC	az;B	56(F),E;z$4,M;B(M)(E*1),I;B	8(M)(E*1),D;B	Ty7(SB),M;j	I,M;V	ay;B(D),H;A	R,N;A$1,G;g$-24;T	H;g$24
B	m+0(FP),H
J	40(H),$0;Z	a2;U	ar;a9:C	376(N),H;A(M)(H*1),H;C	44(H),P;f	M,P;L(P),P;B	64(F),M;j	M,P;AC	b3;B	56(F),M;z$4,P;B(M)(P*1),E;B	8(M)(P*1),D;B	Ty4(SB),P;j	E,P;V	b2;A	R,52a;B(D),G;A	H,N;g$-24;T	G;g$24
B	m+0(FP),G
J	40(G),$0;V	ar;B	32(G),M
A	l1+12(FP),D
A	D,N;A	F,(M)(N*1);A	52a,N;t(M)(N*1);B	G,F;A	D,G
A	l0+8(FP),N
U	an;aa:C	1(I),D;A	D,(M)(E*1);J	I,S;AH	ac;C	416(N),D;A(D)(M*1),D;AE$1,W;AH	ab;C	406(N),D;ab:C(D)(I*2),D;A	D,D;l(D)(M*1),D;U	ad;ac:A$65535,D;ad:A	G,H;A	D,(M)(H*1);U	an;ae:C	376(N),H;A(M)(H*1),R;C	44(R),E;f	E,M;L(M),M;B	64(F),E;j	E,M;AC	ax;B	56(F),E;z$4,M;B(E)(M*1),I;B	8(E)(M*1),D;B	Ty4(SB),M;j	I,M;V	aw;A	H,52a;B(D),G;A	R,N;g$-24;T	G;g$24
B	m+0(FP),G
J	40(G),$0;V	ar;B	32(G),H
A	l1+12(FP),P
A	P,M;A	F,(H)(M*1);K	F,F;AP	ao;J	F,$192;AF	am;A	F,R;w$5,F;B	·_consts+2248(SB),E;X	F,E;Q(E)(H*1),E;K	E,E;Z	al;B	·_consts+2256(SB),I;C(I)(E*4),E;A	E,E;A(E)(H*1),E;L	R,I;AE	I,E;AH	ak;B	M,56a;k$2096897,R;J	R,$3841;Z	ai;A	52a,R;A(R)(H*1),N;C	40(N),E;f	E,H;L(H),H;B	64(G),E;j	E,H;AC	av;B	56(G),E;z$4,H;B(H)(E*1),F;B	8(H)(E*1),D;B	Ty4(SB),H;j	F,H;V	au;B(D),H;B	G,F;g$-24;T	H;g$24
B	m+0(FP),G
J	40(G),$0;V	ar;B	32(G),H;J	F,$768;AP	ah;A	F,P;w$5,F;B	·_consts+2264(SB),M;X	F,M;Q(M)(H*1),M;K	M,M;Z	ag;B	·_consts+2272(SB),R;C(R)(M*4),M;A	M,M;A(M)(H*1),M;L	P,P;AE	P,M;AH	af
A	l1+12(FP),P
B	56a,M;U	ai;af:B	G,F
A	l1+12(FP),G
A	l0+8(FP),N
B	H,M;U	an;ag:B	G,F
A	l1+12(FP),G
A	l0+8(FP),N
B	H,M;U	an;ah:B	G,F
A	l1+12(FP),G
A	l0+8(FP),N
B	H,M;U	an;ai:A	52a,R;A(H)(R*1),N;C	48(N),R;f	R,H;L(H),H;B	64(G),R;j	R,H;AC	at;B	56(G),R;z$4,H;B(H)(R*1),F;B	8(H)(R*1),D;B	Ty4(SB),H;j	F,H;V	as;B(D),H;B	G,F;g$-24;T	H;g$24
B	m+0(FP),F
J	40(F),$0;V	ar
A	l0+8(FP),N
A	l2+16(FP),G
B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn33836(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	ar;B	32(D),H;K	F,F;Z	aj;B	D,F
A	l1+12(FP),G
A	l0+8(FP),N
A	l2+16(FP),P
B	H,M;U	a3;aj:B	56a,G;A$-1,(H)(G*1);U	ap;ak:B	G,F;A	P,G
A	l0+8(FP),N
B	H,M;U	an;al:B	G,F;A	P,G
A	l0+8(FP),N
B	H,M;U	an;am:B	G,F;A	P,G
A	l0+8(FP),N
B	H,M;an:C	4(N),D;A(D)(M*1),D;C	8(D),N;A	D,D;A	G,G;A(M)(G*1),G;A	G,H;AV$5,G;X	G,G;X(M)(D*1),G;A	G,G;l(G)(M*1),G;q$4,G;X(M)(N*1),G;k$31,H;C(G)(H*4),G;A	G,G;A(G)(M*1),G;U	aq;ao:B	G,D;ap:B	D,F;A$192,G;aq:X$32,80(F);A	G,F
A F,r0+24(FP)
r
ar:Y	F,F
A F,r0+24(FP)
r
as:B	H,N;B	Ty1(SB),G;T	Tsig(SB);at:T	Tbnd(SB);au:B	H,N;B	Ty1(SB),G;T	Tsig(SB);av:T	Tbnd(SB);aw:B	I,F;B	M,N;B	Ty1(SB),G;T	Tsig(SB);ax:T	Tbnd(SB);ay:B	I,F;B	M,N;B	Ty1(SB),G;T	Tsig(SB);az:T	Tbnd(SB);b0:B	S,F;B	I,N;B	Ty1(SB),G;T	Tsig(SB);b1:T	Tbnd(SB);b2:B	E,F;B	P,N;B	Ty1(SB),G;T	Tsig(SB);b3:T	Tbnd(SB);Af	F,F

TEXT ·Fn33976(SB),$136-20
c
B m+0(FP),F
L l0+8(FP),N
A	80(F),G;A	96(F),D;A	G,H;n	D,G;J	G,$65536;AU	a0;T Hp44(SB);U	ay;a0:
B	F,m+0(FP)
A	N,l0+8(FP)
C-32(H),G;A	G,80(F);A$88,N;B F,(d);A N,8a;T ·gcasmFwdFn34278(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	a6;K	F,F;Z	a9;A	F,68a;A	F,N;B	G,F
A	l0+8(FP),G
B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn34168(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	a6;B	32(D),H;C	84(F),P;A$-1,(H)(P*1);C	76(F),M;B$0,(H)(M*1);A	F,R;A$25890032,(H)(R*1)
A	l0+8(FP),G
J	F,G;Z	a8;A	F,88a;A	P,116a;A	M,112a;C	4(F),N;A	N,104a;X$4,G;B	D,F;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn35527(SB);L 16a,F
B	m+0(FP),F
J	40(F),$0;V	a6;A	104a,N;B F,(d);A N,8a;T ·gcasmFwdFn35554(SB);L 16a,F
B	m+0(FP),F
J	40(F),$0;V	a6;B	32(F),H
A	l0+8(FP),P
C	72(P),M;A(M)(H*1),M;A	88a,R;C	72(R),E;A	M,(H)(E*1);C	68(P),M;A(M)(H*1),N;K	N,N;V	a1;Y	G,G;U	a2;a1:A	N,M;A(M)(H*1),M;X$12,M;f	M,H;L(H),H;B	64(F),M;j	M,H;AC	ax;B	56(F),M;z$4,H;B(H)(M*1),E;B	8(H)(M*1),D;B	Ty4(SB),H;j	E,H;V	aw;B(D),G;g$-24;T	G;g$24
B	m+0(FP),G
J	40(G),$0;V	a6;B	32(G),H
A	l0+8(FP),P
A	88a,R;A	F,G
B	m+0(FP),F
a2:C	68(R),M;A(M)(H*1),N;K	N,N;Z	a3;A	N,E;A(H)(E*1),E;X$4,E;f	E,H;L(H),H;B	64(F),E;j	E,H;AC	av;B	56(F),E;z$4,H;B(H)(E*1),I;B	8(H)(E*1),D;B	Ty0(SB),H;j	I,H;V	au;A	M,108a;A	G,100a;B(D),G;g$-24;T	G;g$24
B	m+0(FP),F
J	40(F),$0;V	a6;B	32(F),H;A	100a,G
A	l0+8(FP),P
A	108a,M;A	88a,R;a3:A	G,(H)(M*1);C	80(R),M;A	112a,E;A(H)(E*1),I;A(H)(M*1),O;K	I,I;Z	a4;K	O,O;AW	am;A	M,108a;Y	G,G;Y	D,D;U	aq;a4:C	80(P),G;A(H)(G*1),G;C	80(R),D;J	G,O;AW	a5;C	80(P),H;U	aa;a5:A	D,D;A	G,(H)(D*1);U	a7;a6:Y	F,F
A F,r0+16(FP)
r
a7:C	84(P),G;A(H)(G*1),G;A	116a,D;A	G,(H)(D*1);B	F,D;a8:A	68a,F;B	D,G;a9:X$32,80(G)
A F,r0+16(FP)
r
aa:A	D,52a;A	H,56a;q$2,G;A	G,N;B F,(d);A N,8a;T ·gcasmFwdFn34278(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	a6;B	32(G),H;A	112a,P;A	F,(H)(P*1);A	56a,M;A	M,M;A(M)(H*1),M;A	52a,D;ab:A	D,R;A	M,(H)(R*1);K	F,F;V	ac;B	G,F
A	l0+8(FP),P
U	a7;ac:K	M,M;AJ	ad;B	G,F
A	l0+8(FP),P
U	a7;ad:B	R,120a;Y	F,F;A$1,D;U	af;ae:C	4(R),F;C	1(I),D;B	M,R;af:
A	l0+8(FP),M
C	76(M),E;A(H)(E*1),E;X	F,E;A	E,E;A(H)(E*1),N;A	N,E;A(E)(H*1),E;X$12,E;f	E,H;L(H),H;B	64(G),E;j	E,H;AC	al;B	56(G),E;z$4,H;B(H)(E*1),I;B	8(H)(E*1),H;B	Ty4(SB),E;j	I,E;V	ak;A	F,84a;A	D,76a;B(H),P;B	G,F;B	H,D;g$-24;T	P;g$24
B	m+0(FP),G
J	40(G),$0;V	a6;B	32(G),H;A	112a,P;A(P)(H*1),M;A	84a,R;C(M)(R*1),E;A	E,E;A	F,(H)(E*1);K	F,F;Z	ag;B	120a,M;A(H)(M*1),E;A	76a,I;J	E,I;AJ	ae;B	G,F
A	l0+8(FP),P
U	a7;ag:K	R,R;V	ah;B	G,F
A	l0+8(FP),P
U	a7;ah:X$-4,R;A	76a,F;U	aj;ai:C-4(P),R;A	M,F;A	H,M;B	G,H
B	m+0(FP),G
aj:A	R,72a;A	F,92a;C(M)(R*1),D;A	D,D;A(H)(D*1),N;B	G,F;B F,(d);A N,8a;T ·gcasmFwdFn34280(SB)
B	m+0(FP),F
J	40(F),$0;V	a6;B	32(F),G;A	112a,D;A(D)(G*1),H;A	72a,P;C(P)(H*1),M;A	M,M;A$0,(G)(M*1);A	92a,M;AD	M;J	M,$1;AJ	ai
A	l0+8(FP),P
B	G,H;U	a7;ak:B	I,F;B	E,N;B	Ty1(SB),G;T	Tsig(SB);al:T	Tbnd(SB);am:C	80(P),M;A(H)(M*1),M;X$80,R;J	O,M;AP	an;B	F,G;A	E,P;A	R,D;A	I,F;U	ab;an:C	80(P),G;K	I,I;V	ao;A	G,H;A	R,D;A	M,G;U	aa;ao:A	R,64a;A	G,60a;A	I,N;B F,(d);A N,8a;T ·gcasmFwdFn34280(SB)
B	m+0(FP),F
J	40(F),$0;V	a6;B	32(F),P;A	60a,H;A	H,M;A(M)(P*1),G;A	64a,D;U	aa;ap:X$4,G;A	S,D;aq:C(I)(G*1),S;A	S,S;A(S)(H*1),N;K	N,N;Z	ar;A	N,I;A(I)(H*1),I;X$4,I;f	I,H;L(H),H;B	64(F),I;j	I,H;AC	at;B	56(F),I;z$4,H;B(H)(I*1),O;B	8(H)(I*1),H;B	Ty0(SB),I;j	O,I;V	as;A	G,80a;A	D,96a;B(H),G;B	H,D;g$-24;T	G;g$24
B	m+0(FP),F
J	40(F),$0;V	a6;B	32(F),H;A	108a,P;A(P)(H*1),O;A	112a,M;A(M)(H*1),I;A	80a,G;A	96a,D
A	l0+8(FP),P
A	108a,M;A	88a,R;A	112a,E;ar:C(G)(I*1),S;A	S,S;A$0,(H)(S*1);C	1(D),S;J	O,S;AJ	ap;U	am;as:B	O,F;B	I,N;B	Ty1(SB),G;T	Tsig(SB);at:T	Tbnd(SB);au:B	I,F;B	H,N;B	Ty1(SB),G;T	Tsig(SB);av:T	Tbnd(SB);aw:B	E,F;B	H,N;B	Ty1(SB),G;T	Tsig(SB);ax:T	Tbnd(SB);ay:U	ay

TEXT ·Fn35552(SB),$160-32
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
L l3+20(FP),H
L l4+24(FP),M
L l5+28(FP),R
B	32(F),D;C	4(N),E;l(E)(D*1),I;AE$0,I;AF	a3;C	4(P),O;l(O)(D*1),S;AE$0,S;AF	a3;C	4(M),W;A	W,148a;l(W)(D*1),W;AE$0,W;AF	a3;K	H,H;AP	a3
B	F,m+0(FP)
A	E,144a;A	O,140a;C	8(P),F;A(F)(D*1),E;AI	S,S;A	S,120a;w$5,S;A	120a,O;K	O,O;AO	E,S;K	S,S;A$0,E;BB	S,E;n	E,S;J	H,S;A	S,O;AO	H,S;K	S,S;Z	a3;A	E,104a;C	8(N),H;A	H,136a;A(H)(D*1),H;AI	I,I;A	I,116a;w$5,I;A	116a,E;K	E,E;AO	H,I;K	I,I;A$0,E;BB	I,E;n	E,I;J	G,I;AO	G,I;K	G,G;A	O,G;A$0,O;Ad	I,O;K	O,O;AW	a3;J	O,S;AP	a3
A	N,l0+8(FP)
A	P,l2+16(FP)
A	M,l4+24(FP)
A	F,132a;A	G,128a;A	S,108a;C	8(M),O;A	O,124a;A(O)(D*1),H;AI	W,W;A	W,112a;w$5,W;A	112a,O;K	O,O;AO	H,W;K	W,W;A$0,O;BB	W,O;A	O,100a;n	O,W;J	R,W;AO	R,W;K	R,R;A$0,R;Ad	W,R;A	R,96a;U	a1;a0:B	32(F),W;B	W,G;A	96a,W;C(R)(W*1),E;A	132a,F
A	l0+8(FP),N
A	l2+16(FP),P
A	l4+24(FP),M
A	W,R;A	100a,O;A	108a,S;A	D,I;B	G,D;A	128a,G;a1:A	140a,W;l(D)(W*1),H;AE$0,H;AF	a3;K	G,G;AP	a3;A(D)(F*1),F;AI	H,H;A	H,76a;w$5,H;A	76a,W;K	W,W;AO	F,H;A	H,84a;A	104a,R;J	R,H;AO	R,H;K	R,R;A$0,R;Ad	H,R;A	84a,H;n	R,H;K	H,H;AW	a3;K	R,R;AP	a3;C	16(P),R;A(R)(D*1),R;X$6,P;K$2,W;y	P,R;K	R,R;Z	a3;A	144a,W;Ah(D)(W*1),P;AI(P),P;AE$0,P;AF	a3;A	I,88a;A	E,92a;C	16(N),M;A(M)(D*1),M;A	136a,O;A(D)(O*1),D;A	P,G;w$5,G;C	6(N),O;K$2,P;y	O,M;A	M,72a;K	P,P;AO	D,G;J	E,G;A	G,D;AO	E,D;K	E,E;A$0,E;Ad	D,E;n	E,G;C(M)(E*2),N;J	I,G;AO	I,G;J	S,H;AO	S,H
B	m+0(FP),F
A	R,P;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn35764(SB);L 24a,F;K	F,F;Z	a3;A	72a,D;n	D,F;AV$1,F;K	F,F;AP	a3;A	F,80a
B	m+0(FP),D
B	32(D),E
A	l4+24(FP),I
C	16(I),O;A(O)(E*1),H;A	148a,O;l(O)(E*1),O;A	124a,S;A(S)(E*1),E;X$6,I;AI	O,S;A	S,W;w$5,S;K$2,O;y	I,H;K	W,W;AO	E,S;A	100a,E;J	E,S;A	S,I;AO	E,S;K	E,E;A$0,M;Ad	S,M;n	M,I;A	96a,E;J	E,I;AO	E,I;K	E,E;A$0,R;Ad	I,R
A	l0+8(FP),N
A	F,G;A	108a,P;B	D,F;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;A R,28a;T ·gcasmFwdFn35518(SB);L 32a,F
B	m+0(FP),F
J	40(F),$0;V	a2;A	88a,D;A	92a,M;X	M,D;A	108a,M;A	80a,R;C(R)(M*1),E;n	E,D;K	D,D;AW	a3;J	M,D;AW	a0;U	a3;a2:
r
a3:
r

TEXT ·Fn3591(SB),$112-16
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
A	80(F),G;A	G,84a;X$-48,G;A	G,80(F);Y	N,N;B F,(d);A N,8a;T ·gcasmFwdFn3096(SB)
B	m+0(FP),F
J	40(F),$0;V	b3;B	32(F),D;A	84a,G;C-16(G),M;B$0,(D)(M*1);C-32(G),R;B$0,(D)(R*1)
A	l0+8(FP),N
C	28(N),E;A(E)(D*1),E;C-3(E),I;J	I,$-3;AC	b0;A	M,92a;A	R,88a;C	56(N),I;Q(I)(D*1),I;C	48(N),O;J	I,$6;Z	a2;J	I,$4;V	a0;C-20(G),H;A$0,(D)(H*1);A	O,H;B(H)(D*1),H;B	H,(D)(R*1);U	a3;a0:A	E,64a;A	O,72a;C-20(G),D;C-32(G),P;A	O,N;A	D,G;A$1,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn11533(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	b3;K	F,F;Z	a1;B	32(D),H;B	D,F;A	84a,G
A	l0+8(FP),N
A	92a,M;A	88a,R;A	64a,E;B	H,D;U	a3;a1:B	D,F;A$9,D;A$1,G;A$28,H;A	72a,N;U	b2;a2:A	O,H;A(H)(D*1),H;C-20(G),I;A	H,(D)(I*1);a3:J	E,$1;Z	a5;C	72(N),H;Q(D)(H*1),H;X$64,N;J	H,$4;V	a4;A	N,H;B(D)(H*1),H;B	H,(D)(M*1);U	a5;a4:A	N,68a;X$-16,G;A$2,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn11526(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	b3;K	F,F;Z	az;B	32(D),H;B	D,F;A	84a,G;A	88a,R;B	H,D;a5:C-20(G),H;A	H,88a;A(D)(H*1),H;B(D)(R*1),P;C-4(G),N;A	H,G;B F,(d);A N,8a;A G,12a;B P,16a;T ·gcasmFwdFn3575(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	b3;B	32(D),H;J	F,$-1;V	a6
A	l1+12(FP),F
X$8,F;A$1,(H)(F*1);A	84a,P;U	b5;a6:A	84a,P;C-4(P),M;A(M)(H*1),M;A	92a,R;A(R)(H*1),R;J	M,$55295;AK	a7;A	M,E;w$4,M;k$268435454,M;B	·_consts+184(SB),I;X	I,M;l(M)(H*1),M;A	E,I;k$31,E;C(E)(M*4),M;A	I,O;U	ad;a7:J	M,$65535;AK	aa;J	M,$56320;AH	a8;A$640,F;U	a9;a8:Y	F,F;a9:A	M,E;w$4,M;k$268435454,M;C(F)(M*1),I;B	·_consts+184(SB),O;X	O,I;l(I)(H*1),I;A	E,O;k$31,E;C(E)(I*4),M;U	ad;aa:J	M,$1114111;AC	ab;A	M,O;A$3596,M;U	ad;ab:J	M,$919551;AC	ac;A	M,O;A$13540,M;U	ad;ac:A	M,E;w$10,M;k$4194302,M;B	·_consts+176(SB),I;X	M,I;l(I)(H*1),I;A	E,O;w$4,E;k$126,E;C(E)(I*2),E;B	·_consts+184(SB),I;X	I,E;l(E)(H*1),E;A	O,I;k$31,O;C(O)(E*4),M;A	I,O;ad:B	·_consts+184(SB),E;C(E)(M*2),M;A	M,M;l(H)(M*1),M;AE$3,M;AF	ae;AE$1,M;AH	aq;AI	M,G;AV$7,G;X	O,G;A	G,O;U	aq;ae:A	M,E;w$3,M;k$8190,M;B	·_consts+192(SB),I;X	M,I;f	H,I;AI(I),I;K	I,I;AU	ai;K$7,R;V	ag;J	O,$73;V	af;A$105,O;U	aq;af:J	O,$304;Z	aq;U	ai;ag:J	O,$73;V	ah;A$305,O;U	aq;ah:J	O,$304;Z	ap;ai:AE$9,I;AF	aq;k$2,E;K$16,I;A$0,R;y	E,R;K	R,R;V	am;AE$1,I;AF	aj;AE$0,I;AH	aq;Y	F,F;U	ak;aj:A$1,F;ak:L	F,G;A$-1,R;q	G,R;L	R,R;NOTQ	R;k	I,R;l	R,R;B	·_consts+200(SB),E;X	E,R;Q(R)(H*1),R;AE$8,I;AF	al;C(M)(R*2),M;C	26021906(M),M;A	M,M;l(M)(H*1),G;A	G,O;U	aq;al:C(M)(R*4),G;C	26021906(G),G;A	G,G;l(G)(H*1),G;C(M)(R*4),R;C	26021908(R),R;A	R,R;l(R)(H*1),M;q$16,G;AA	G,M;A	M,O;U	aq;am:A	I,G;k$15,I;B	·_consts+200(SB),R;X	I,R;Q(R)(H*1),R;AE$8,G;AF	an;C(M)(R*2),M;C	26021906(M),M;A	M,M;l(M)(H*1),M;U	ao;an:C(M)(R*4),E;C	26021906(E),E;A	E,E;l(E)(H*1),E;C(M)(R*4),R;C	26021908(R),R;A	R,R;l(R)(H*1),M;q$16,E;AA	E,M;ao:A	M,R;As	M;K$1024,G;y	M,R;X	R,O;U	aq;ap:A$105,O;aq:A	88a,G;A(H)(G*1),G;K	G,G;Z	ay;J	O,$127;AK	ar;C-37(P),G;u	R12B,(H)(G*1);A$1,G;U	aw;ar:J	O,$2047;AK	as;A	O,G;w$6,O;AA$192,O;C-37(P),M;u	R12B,(H)(M*1);A$1,F;U	av;as:J	O,$65535;AK	at;A	O,G;w$12,O;C-36(P),M;AA$-32,O;A$2,F;U	au;at:A	O,G;w$12,G;k$63,G;AA$128,G;C-36(P),R;u	CL,(H)(R*1);A	O,G;w$18,G;C-35(P),M;AA$-16,G;A$3,F;A	G,N;A	O,G;A	N,O;au:A	G,R;w$6,G;k$63,G;AA$128,G;A	M,M;u	CL,(H)(M*1);C-37(P),G;u	R12B,(H)(G*1);A	R,G;av:k$63,G;AA$128,G;C(F)(P*1),M;C-37(M),M;A	M,M;u	CL,(H)(M*1);C	1(F),G;aw:A	G,80a;C(G)(P*1),P;C-37(P),P;A	P,P;u$0,(H)(P*1);C	28(G),N;k$56,N;B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn11462(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	b3;B	32(G),D;C	16(F),H;A	80a,P;A	P,(D)(H*1);C	8(F),H;B$0,(D)(H*1);A	F,H;B$94489280513,M;B	M,(D)(H*1);K	P,P;Z	ax;A	F,76a;B	D,96a;C	20(F),N;A	84a,D;X$-37,D;B	G,F;A	D,G;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB);A	76a,F
B	m+0(FP),G
B	96a,D;A	80a,P;ax:
A	l1+12(FP),N
C	8(N),H;A$262,(D)(H*1);A	N,N;A	F,(D)(N*1);C(P)(F*1),F;C	20(F),F;A	F,F;u$0,(D)(F*1);B	G,D;A	84a,P;U	b5;ay:
A	l1+12(FP),F
C	8(F),G;A$4,(H)(G*1);A	F,F;L	O,G;B	G,(H)(F*1);U	b5;az:B	D,F;A$2,G;A$9,D;A	68a,N;U	b1;b0:A$1,N;A$2,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn11502(SB)
B	m+0(FP),F
J	40(F),$0;V	b3;Y	G,G;A$1,D;Y	N,N;b1:Y	H,H;b2:Y	P,P;A	N,M;A	D,N;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn11503(SB)
B	m+0(FP),D
J	40(D),$0;Z	b4;b3:
r
b4:A	84a,P;b5:A	P,80(D)
r

TEXT ·Fn36056(SB),$56-20
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
TESTB	AL,(F);K	G,G;Z	a4;K	N,N;Z	a3;B	32(F),D;A	N,M;l(D)(M*1),M;J	M,$2;V	a2;C	28(N),H;A(H)(D*1),H;C	24(N),P;A(P)(D*1),P;n	P,H;K	H,H;AW	a9;C	20(N),M;A(D)(M*1),M;J	M,P;Z	a0;X$8,N;A(N)(D*1),N;U	a1;a0:A	P,M;Q(D)(M*1),N;a1:A	N,M;k$31,N;t	P;C-1(H),R;J	N,$31;V	af;J	H,$1;V	ac;U	a9;a2:A$9560245,N;A$9132116,G;A$98,P;A$8464180,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn37790(SB)
B	m+0(FP),D
J	40(D),$0;V	a5;T Hp44(SB);U	a8;a3:A$9260470,N;A$9132116,G;A$97,P;A$8464180,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn37790(SB)
B	m+0(FP),D
J	40(D),$0;V	a5;T Hp44(SB);U	a7;a4:A$9260270,N;A$9132116,G;A$159,P;A$8491831,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn37790(SB)
B	m+0(FP),D
J	40(D),$0;V	a5;T Hp44(SB);U	a6;a5:Y	F,F
A F,r0+16(FP)
r
a6:U	a6;a7:U	a7;a8:U	a8;a9:Y	F,F;A$-1,N;aa:C	4(G),H;A	P,(D)(H*1);A	G,G;A	F,(D)(G*1);A	N,F
A F,r0+16(FP)
r
ab:AD	R;A	N,P;A	H,M;ac:q$8,M;A	P,N;f	D,N;s(N),N;Q	BL,H;AA	M,H;K	N,N;AU	ae;C	1(P),N;J	M,$16777215;AK	ad;J	R,$1;AK	ab;A	N,P;U	a9;ad:A	N,P;U	a9;ae:t	P;AD	R;A	H,M;af:C	4(G),N;A	P,(D)(N*1);A	G,N;A	R,(D)(N*1);J	M,$-1;Z	aj;K	R,R;Z	ai;A	P,N;f	D,N;s(N),N;C-1(R),H;C	1(P),E;K	N,N;AU	ah;k$127,N;C-5(N),I;J	I,$-4;AF	ag;J	N,H;AK	ag;n	N,R;C	1(P),H;C	2(P),E;AD	R;Q(H)(D*1),H;J	N,$1;Z	ak;C-1(N),I;A	I,O;k$3,I;K	I,I;V	aq;U	al;ag:A	E,P;A	N,F;A$-1,N;U	aa;ah:Q	BL,N;A	H,R;A	N,H;U	ak;ai:Y	F,F;A$-1,N;U	aa;aj:Y	F,F;A$-1,N;U	aa;ak:J	H,R;A$-1,R;Am	R,M;A	E,P;A	H,F;A	M,N;U	aa;al:C-2(N),I;J	I,$3;AF	am;C-4(E),H;U	ao;am:C(N)(P*1),E;C	1(E),E;U	ak;an:X$-4,O;ao:X$4,H;J	O,$4;V	an;A	H,E;A(D)(E*1),H;A	H,E;AG$16,E;Y	H,E;k$-16711936,E;w$8,E;AG$24,H;Y	E,H;U	am;ap:AD	I;A	E,H;A	S,E;aq:AD	O;C	1(E),S;A	E,E;Q(D)(E*1),E;q$8,H;AA	H,E;J	I,$1;V	ap;A	E,H;A	S,E;U	al

TEXT ·Fn36995(SB),$136-20
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
A	80(F),D;C-304(D),H;B	32(F),P;A	H,80(F);A$-32,M;U	a1;a0:X$4,M;a1:C(M)(G*1),R;C	32(R),R;A	R,R;Q(R)(P*1),R;C(M)(N*1),E;C	32(E),E;A	E,E;u	R9B,(P)(E*1);C(M)(G*1),R;C	33(R),R;A	R,R;Q(R)(P*1),R;C(M)(N*1),E;C	33(E),E;A	E,E;u	R9B,(P)(E*1);C(M)(G*1),R;C	34(R),R;A	R,R;Q(R)(P*1),R;C(M)(N*1),E;C	34(E),E;A	E,E;u	R9B,(P)(E*1);C(M)(G*1),R;C	35(R),R;A	R,R;Q(R)(P*1),R;C(M)(N*1),E;C	35(E),E;A	E,E;u	R9B,(P)(E*1);J	M,$-4;V	a0
B	F,m+0(FP)
A	N,l0+8(FP)
A	D,64a;A	H,48a;A	N,H;B	H,120a;Q(H)(P*1),M;k$248,M;u	R8B,(P)(H*1);C	31(N),H;A	H,H;B	H,112a;Q(H)(P*1),M;k$63,M;AA$64,M;u	R8B,(P)(H*1);X$-256,D;A	N,G;A	D,N;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn36982(SB)
B	m+0(FP),F
B	32(F),D;A	64a,G;C-176(G),H;A(H)(D*1),H;A	H,100a;C-216(G),P;A(P)(D*1),P;A	P,96a;C-172(G),M;A(M)(D*1),M;A	M,92a;C-212(G),R;A(R)(D*1),R;A	R,88a;C-168(G),E;A(E)(D*1),E;A	E,84a;C-208(G),I;A(I)(D*1),I;A	I,80a;C-164(G),O;A(O)(D*1),O;A	O,76a;C-204(G),S;A(S)(D*1),S;A	S,72a;C-160(G),W;A(W)(D*1),W;A	W,68a;C-200(G),N;A(N)(D*1),N;A	N,60a;C-156(G),F;A(F)(D*1),F;C-196(G),H;A(H)(D*1),H;C-152(G),P;A(P)(D*1),P;A	P,56a;C-192(G),M;A(M)(D*1),M;C-148(G),R;A(R)(D*1),R;C-188(G),E;A(E)(D*1),E;C-144(G),I;A(I)(D*1),I;C-184(G),O;A(O)(D*1),O;C-180(G),S;A(S)(D*1),S;C-140(G),N;A(N)(D*1),N;A	N,52a;C-12(G),W;X	S,N;A	N,(D)(W*1);C-16(G),W;C(O)(I*1),N;A	N,(D)(W*1);C-20(G),W;C(E)(R*1),N;A	N,(D)(W*1);C-24(G),W;C(M)(P*1),N;A	N,(D)(W*1);C-28(G),W;C(H)(F*1),N;A	N,(D)(W*1);C-32(G),W;A	H,N;A	68a,H;A	60a,P;X	P,H;A	H,(D)(W*1);C-36(G),H;A	76a,W;A	72a,P;X	W,P;A	P,(D)(H*1);C-40(G),H;A	84a,P;A	80a,W;X	W,P;A	P,(D)(H*1);C-44(G),H;A	92a,P;A	88a,W;X	W,P;A	P,(D)(H*1);C-48(G),H;A	100a,P;A	96a,W;X	W,P;A	P,(D)(H*1);C-60(G),H;A	52a,P;n	S,P;A	P,(D)(H*1);C-64(G),H;n	O,I;A	I,(D)(H*1);C-68(G),H;n	E,R;A	R,(D)(H*1);C-72(G),H;A	56a,P;n	M,P;A	P,(D)(H*1);C-76(G),H;n	N,F;A	F,(D)(H*1);C-80(G),H;A	68a,P;A	60a,M;n	M,P;A	P,(D)(H*1);C-84(G),H;A	76a,P;A	72a,M;n	M,P;A	P,(D)(H*1);C-88(G),H;A	84a,P;A	80a,M;n	M,P;A	P,(D)(H*1);C-92(G),H;A	92a,P;A	88a,M;n	M,P;A	P,(D)(H*1);C-96(G),H;A	100a,P;n	W,P;A	P,(D)(H*1);X$-96,G;A	G,108a
B	m+0(FP),F
A	G,N;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn36968(SB);A	64a,G;X$-48,G
B	m+0(FP),F
A	48a,N;A	108a,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn36970(SB)
B	m+0(FP),D
B	32(D),H;A	64a,P;C-272(P),M;A	M,M;A(M)(H*1),M;C-276(P),R;A	R,R;A(R)(H*1),R;C-280(P),E;A	E,E;A(E)(H*1),E;C-284(P),I;A	I,I;A(I)(H*1),I;C-288(P),O;A	O,O;A(O)(H*1),O;C-292(P),S;A	S,S;A(S)(H*1),S;C-296(P),W;A	W,W;A(W)(H*1),W;C-300(P),F;A	F,F;A(F)(H*1),F;A	48a,D;A	D,D;A(D)(H*1),D;C-268(P),N;A	N,N;A(N)(H*1),N;A	N,104a;C(N)(N*8),G;C(N)(G*2),G;C	16777216(G),G;w$25,G;X	D,G;AV$26,G;X	F,G;AV$25,G;X	W,G;AV$26,G;X	S,G;AV$25,G;X	O,G;AV$26,G;X	I,G;AV$25,G;X	E,G;AV$26,G;X	R,G;AV$25,G;X	M,G;AV$26,G;X	N,G;AV$25,G;C(G)(G*8),P;C(G)(P*2),P;X	P,D;B	120a,P;u	DL,(H)(P*1);A	D,P;w$16,D;A	M,G
A	l0+8(FP),M
C	2(M),N;A	N,N;u	DL,(H)(N*1);A	P,D;w$8,P;C	1(M),N;A	N,N;u	DIB,(H)(N*1);A	D,P;AV$26,D;X	F,D;A	D,F;w$14,D;C	5(M),N;A	N,N;u	DL,(H)(N*1);A	F,D;w$6,F;C	4(M),N;A	N,N;u	AL,(H)(N*1);w$24,P;k$3,P;A	D,F;q$2,D;AA	P,D;C	3(M),P;A	P,P;u	DL,(H)(P*1);A	F,D;AV$25,F;C(F)(W*1),P;A	P,W;w$13,P;C	8(M),F;A	F,F;u	DIB,(H)(F*1);A	W,P;w$5,W;C	7(M),F;A	F,F;u	R15B,(H)(F*1);A	P,W;q$3,P;k$29360128,D;w$22,D;AA	P,D;C	6(M),P;A	P,P;u	DL,(H)(P*1);A	W,D;AV$26,W;C(W)(S*1),P;A	P,S;w$11,P;C	11(M),W;A	W,W;u	DIB,(H)(W*1);A	S,P;w$3,S;C	10(M),W;A	W,W;u	R13B,(H)(W*1);A	P,S;q$5,P;k$65011712,D;w$21,D;AA	D,P;C	9(M),D;A	D,D;u	DIB,(H)(D*1);A	S,D;AV$25,S;C(S)(O*1),P;A	P,O;w$18,P;C	15(M),S;A	S,S;u	DIB,(H)(S*1);A	O,P;w$10,O;C	14(M),S;A	S,S;u	R12B,(H)(S*1);A	P,O;w$2,P;C	13(M),S;A	S,S;u	DIB,(H)(S*1);A	O,P;AV$26,O;X	O,I;C	16(M),O;A	O,O;u	R11B,(H)(O*1);q$6,P;k$33030144,D;w$19,D;AA	P,D;C	12(M),P;A	P,P;u	DL,(H)(P*1);A	I,D;w$16,I;C	18(M),P;A	P,P;u	R11B,(H)(P*1);A	D,P;w$8,D;C	17(M),I;A	I,I;u	DL,(H)(I*1);A	P,D;AV$25,P;X	E,P;A	P,E;w$15,P;C	21(M),I;A	I,I;u	DIB,(H)(I*1);A	E,P;w$7,E;C	20(M),I;A	I,I;u	R10B,(H)(I*1);w$24,D;k$1,D;C(P)(P*1),E;AA	D,E;C	19(M),D;A	D,D;u	R10B,(H)(D*1);A	P,D;AV$26,P;X	R,P;A	P,R;w$13,P;C	24(M),E;A	E,E;u	DIB,(H)(E*1);A	R,P;w$5,R;C	23(M),E;A	E,E;u	R9B,(H)(E*1);A	P,R;q$3,P;k$58720256,D;w$23,D;AA	P,D;C	22(M),P;A	P,P;u	DL,(H)(P*1);A	R,D;AV$25,R;C(R)(G*1),P;A	P,R;w$12,P;C	27(M),E;A	E,E;u	DIB,(H)(E*1);A	R,P;w$4,R;C	26(M),E;A	E,E;u	R9B,(H)(E*1);A	P,R;q$4,P;k$31457280,D;w$21,D;AA	D,P;C	25(M),D;A	D,D;u	DIB,(H)(D*1);A	R,D;AV$26,R;A	104a,P;X	R,P;A	P,R;w$10,P;C	30(M),E;A	E,E;u	DIB,(H)(E*1);A	R,P;w$2,R;C	29(M),E;A	E,E;u	R9B,(H)(E*1);A	P,R;k$33292288,P;w$18,P;B	112a,E;u	DIB,(H)(E*1);q$6,R;k$66060288,D;w$20,D;AA	R,D;C	28(M),P;A	P,P;u	DL,(H)(P*1);A	64a,D
B	m+0(FP),H
A	D,80(H);Y	F,F
A F,r0+16(FP)
r

TEXT ·Fn37296(SB),$80-16
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
A	80(F),D;A	96(F),M;A	D,R;n	M,D;B	32(F),M;J	D,$65536;AU	a0;T Hp44(SB);U	bs;a0:
B	F,m+0(FP)
A	N,l0+8(FP)
C-32(R),D;A	D,80(F);C-4(G),D;J	D,$-3;AC	a3;J	G,$3;AF	an;B F,(d);A N,8a;T ·gcasmFwdFn16150(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	a5;B	32(G),H;K	F,F;V	a1;A$-1,P;U	ag;a1:A	F,P;Q(P)(H*1),P;K	P,P;V	a2;Y	P,P;U	ag;a2:A	F,D;Y	N,N;U	a7;a3:A$12,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn16139(SB)
B	m+0(FP),D
J	40(D),$0;V	a5
A	l0+8(FP),F
K	F,F;Z	a4;B	32(D),G;X$8,F;A$12,(G)(F*1);a4:X$32,80(D)
r
a5:
r
a6:A	R,F;A	M,N;a7:s	DIB,M;C	1(F),R;K	M,M;AU	a9;A	R,M;f	H,M;s(M),M;J	M,$-65;AJ	ae;A	P,M;k$224,P;C	2(F),R;J	P,$224;V	a9;A	R,P;f	H,P;s(P),P;J	P,$-65;AJ	ad;A	M,P;k$240,M;J	M,$240;V	a8;k$248,P;J	P,$240;V	ab;C	3(F),P;f	H,P;s(P),P;J	P,$-65;AJ	aa;C	4(F),R;U	a9;a8:C	3(F),R;a9:A	R,P;Q(P)(H*1),P;C	1(N),M;K	P,P;V	a6;U	ac;aa:A$-1,P;U	af;ab:A$-1,P;U	af;ac:K	M,M;A$0,P;AR	M,P;U	af;ad:A$-1,P;U	af;ae:A$-1,P;af:A	D,F;ag:A	F,64a;J	P,$5;V	ai;J	F,$9370927;Z	al;K	F,F;Z	ah;A	F,D;A$9370927,N;U	bq;ah:A$1,D;U	am;ai:B	G,F;A$9844351,N;B F,(d);A N,8a;T ·gcasmFwdFn16175(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	a5
A	l0+8(FP),N
A	F,D;B	G,F;A	D,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn16145(SB)
B	m+0(FP),F
J	40(F),$0;V	a5;B	32(F),H;f	·_consts(SB),H;L(H),H;B	64(F),P;j	P,H;AC	ak;B	56(F),P;z$4,H;B(H)(P*1),M;B	8(H)(P*1),D;B	Ty0(SB),N;j	M,N;V	aj;B(D),G;A	64a,N;g$-24;T	G;g$24
B	m+0(FP),G
J	40(G),$0;V	a5;B	G,D;U	a4;aj:B	M,F;B	Ty1(SB),G;T	Tsig(SB);ak:T	Tbnd(SB);al:Y	D,D;am:K	D,D;V	ai;B	·_consts(SB),P;f	P,H;L(H),H;B	64(G),P;j	P,H;AC	bo;B	56(G),P;z$4,H;B(H)(P*1),M;B	8(H)(P*1),D;B	Ty0(SB),N;j	M,N;V	bn;B(D),H;A	F,N;B	G,F;g$-24;T	H;g$24
B	m+0(FP),F
J	40(F),$0;V	a5;B	32(F),M
A	l0+8(FP),N
an:A	80(F),H;A	H,68a;C-32(H),D;A	D,80(F);K	N,N;Z	az;C	20(N),D;A(M)(D*1),R;K	R,R;AW	ay;C-1(R),E;A	E,(M)(D*1);C	28(N),D;A(M)(D*1),D;J	R,$1;Z	ao;C(D)(R*4),E;C-8(E),E;A	E,E;A(M)(E*1),E;U	ap;ao:Y	E,E;ap:C	16(N),I;A	E,(M)(I*1);C(D)(R*4),D;C-4(D),D;A	D,D;A(M)(D*1),G;A$0,(M)(D*1);K	G,G;Z	ay;A	G,D;A(M)(D*1),D;C-1(D),P;J	P,$1;AJ	aq;J	D,$1;Z	au;J	D,$2;V	aw;C	8(G),D;A(M)(D*1),D;U	ax;aq:J	D,$3;V	ar;C	16(G),P;AM(M)(P*1),X0;AY	X1,X1;An	X1,X0;BF	DIB;Q	DIB,D;An	X0,X1;BF	DIB;Q	DIB,P;AA	P,D;U	ax;ar:J	D,$4;V	at;C	24(G),D;A(M)(D*1),D;K	D,D;V	as;Y	D,D;U	ax;as:A	G,60a;A	D,N;B F,(d);A N,8a;T ·gcasmFwdFn37997(SB);L 16a,F
B	m+0(FP),G
B	32(G),M;K	F,F;A$0,D;AR	F,D;K	D,D;AB	DL;Q	DL,D;B	G,F;A	60a,G
A	l0+8(FP),N
U	ax;at:J	D,$9;V	aw;au:C	4(G),D;A(M)(D*1),D;K	D,D;V	av;Y	D,D;U	ax;av:A	D,P;A(M)(P*1),P;K	P,P;AB	DIB;Q	DIB,D;U	ax;aw:Y	D,D;ax:A	D,56a;C	12(N),D;A(D)(M*1),N;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn16146(SB)
B	m+0(FP),F
J	40(F),$0;V	a5
A	l0+8(FP),N
A	56a,G;U	b0;ay:C-16(H),D;A$9007568,(M)(D*1);X$-16,H;A$10,G;A$9742251,P;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn16140(SB)
B	m+0(FP),F
J	40(F),$0;V	a5;B	32(F),G
A	l0+8(FP),N
C	8(N),H;A$10,(G)(H*1);Y	G,G;U	b0;az:A	D,R;A$9007568,(M)(R*1);Y	N,N;A$10,G;A$9742251,P;A	D,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn16140(SB)
B	m+0(FP),F
J	40(F),$0;V	a5
A	l0+8(FP),N
Y	G,G;b0:A	G,48a;A	68a,G;A	G,80(F);B F,(d);A N,8a;T ·gcasmFwdFn16150(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	a5;B	32(G),H;K	F,F;Z	b2;A	F,M;Q(M)(H*1),M;K	M,M;Z	b1;A	F,D;Y	N,N;U	be;b1:Y	D,D;U	b3;b2:A$-1,D;b3:A	F,52a;K	D,D;AJ	b5;AU	b4;B	·_consts+2280(SB),M;B	·_consts+2288(SB),R;f	H,R;L(R),R;B	64(G),E;A(M)(H*1),N;j	E,R;AC	bc;B	56(G),H;z$4,R;B(R)(H*1),M;B	8(R)(H*1),D;B	Ty10(SB),H;j	M,H;V	bb;B(D),H;B	G,F;A$9793093,G;Y	P,P;g$-24;T	H;g$24
B	m+0(FP),F
J	40(F),$0;V	a5;B	F,G;b4:B	G,F;A$9844351,N;B F,(d);A N,8a;T ·gcasmFwdFn16175(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	a5
A	l0+8(FP),N
A	F,D;B	G,F;A	D,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn16145(SB)
B	m+0(FP),F
J	40(F),$0;V	a5;B	32(F),H;f	·_consts(SB),H;L(H),H;B	64(F),P;j	P,H;AC	ba;B	56(F),P;z$4,H;B(H)(P*1),M;B	8(H)(P*1),D;B	Ty0(SB),N;j	M,N;V	b9;B(D),G;A	52a,N;g$-24;T	G;g$24
B	m+0(FP),G
J	40(G),$0;V	a5;B	G,D;U	a4;b5:A	48a,D;K	D,D;A$9161142,D;A$9557693,H;y	H,D;A	F,N;B	G,F;A	D,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn15466(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	a5;A	F,N;B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn16176(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	a5
A	l0+8(FP),N
A	F,D;B	G,F;A	D,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn16145(SB)
B	m+0(FP),F
J	40(F),$0;V	a5;A	52a,N;K	N,N;V	b6;B	F,D;U	a4;b6:B	32(F),H;f	·_consts(SB),H;L(H),H;B	64(F),P;j	P,H;AC	b8;B	56(F),P;z$4,H;B(H)(P*1),M;B	8(H)(P*1),D;B	Ty0(SB),H;j	M,H;V	b7;B(D),G;g$-24;T	G;g$24
B	m+0(FP),G
J	40(G),$0;V	a5;B	G,D;U	a4;b7:B	M,F;B	H,N;B	Ty1(SB),G;T	Tsig(SB);b8:T	Tbnd(SB);b9:B	M,F;B	Ty1(SB),G;T	Tsig(SB);ba:T	Tbnd(SB);bb:B	M,F;B	H,N;B	Ty1(SB),G;T	Tsig(SB);bc:T	Tbnd(SB);bd:A	E,F;A	R,N;be:s	R8B,R;C	1(F),E;K	R,R;AU	bg;A	E,R;f	H,R;s(R),R;J	R,$-65;AJ	bl;A	M,R;k$224,M;C	2(F),E;J	M,$224;V	bg;A	E,M;f	H,M;s(M),M;J	M,$-65;AJ	bk;A	R,M;k$240,R;J	R,$240;V	bf;k$248,M;J	M,$240;V	bi;C	3(F),M;f	H,M;s(M),M;J	M,$-65;AJ	bh;C	4(F),E;U	bg;bf:C	3(F),E;bg:A	E,M;Q(M)(H*1),M;C	1(N),R;K	M,M;V	bd;U	bj;bh:A$-1,P;U	bm;bi:A$-1,P;U	bm;bj:K	R,R;A$0,P;AR	R,P;U	bm;bk:A$-1,P;U	bm;bl:A$-1,P;bm:A	D,F;A	P,D;U	b3;bn:B	M,F;B	Ty1(SB),G;T	Tsig(SB);bo:T	Tbnd(SB);bp:t	N;t	F;bq:A	N,P;Q(P)(H*1),P;A	F,M;Q(M)(H*1),M;n	M,P;K	P,P;V	br;K	M,M;V	bp;A	D,F;U	al;br:A	D,F;A	P,D;U	am;bs:U	bs

TEXT ·Fn3779(SB),$104-20
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
B	32(F),D;C	3(G),M;C	4(N),R;A(R)(D*1),P;C	8(P),E;A(E)(D*1),E;k$-4,M;A	M,68a;K	E,E;Z	a0;C	4(P),E;A	E,I;A(I)(D*1),I;K	I,I;Z	af;A	R,84a;Y	G,G;U	ai;a0:J	M,$-4;V	a1;Y	G,G;U	ad;a1:A	N,E;A(D)(E*1),E;A	E,I;A(D)(I*1),O;C	4(O),S;A(D)(S*1),W;C(W)(M*1),G;C	4(G),G;C	8(O),H;A(D)(H*1),P;J	P,G;AH	aa;C	12(E),G;A(D)(G*1),N;J	N,$-1;V	a2;Y	G,G;U	ad;a2:A	E,64a;A	O,72a;A	S,84a;A	H,80a;K	W,W;V	a4;K	E,E;Z	a3;K	O,O;Z	a3;A	O,G;A(D)(G*1),N;K	N,N;Z	a3;B	G,88a;B F,(d);A N,8a;T ·gcasmFwdFn4330(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	ae;B	32(G),D;B	88a,H;A	F,(D)(H*1);B	G,F;A	80a,H;A	68a,M;A	64a,E;A	84a,S;a3:A$0,(D)(S*1);C	7(M),G;k$-4,G;C	8(E),P;A(D)(P*1),N;A	G,P;BE	G;J	N,G;A$0,G;CMOVLLS	N,G;X	P,G;J	N,P;Aj	G,N;A	N,(D)(H*1);B F,(d);A N,8a;T ·gcasmFwdFn4327(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	ae;A	68a,D;C	4(D),N;B	32(G),G;A	72a,H;A	H,H;A	F,(G)(H*1);A	84a,H;A	N,(G)(H*1)
A	l0+8(FP),N
A	D,M;A	F,W;B	G,D;U	ab;a4:B	I,88a;A	G,76a;n	W,P;k$-4,P;J	P,$5;AF	a5;A	O,M;A(D)(M*1),E;X$-4,P;X	W,E;A	E,E;A	P,(D)(E*1);A(D)(R*1),G;A(D)(M*1),H;C	4(G),M;X(D)(S*1),H;X$4,H;A	G,N;A	M,G;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn3753(SB)
B	m+0(FP),F
J	40(F),$0;V	ae;B	32(F),D;A	80a,H;A(H)(D*1),H;A	84a,P;A	H,(D)(P*1);a5:A$1,N;A$20,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn4329(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	ae;B	32(D),G;K	F,F;V	a6;Y	N,N;U	a8;a6:A	F,60a;C	4(F),H;A$0,(G)(H*1);A	64a,H;X$8,H;A(H)(G*1),N;A	68a,H;X$7,H;k$-4,H;A	H,P;BE	H;C	8(F),M;J	N,H;A$0,H;CMOVLLS	N,H;X	P,H;J	N,P;Aj	H,N;A	N,(G)(M*1);B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn4327(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	ae;B	32(G),D;A	60a,N;A	N,H;A	F,(D)(H*1);K	F,F;V	a7;B	G,F;B F,(d);A N,8a;T ·gcasmFwdFn4330(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	ae;B	32(G),D;A	F,N;a7:B	D,G;a8:A	72a,D;C	12(D),H;A	N,(G)(H*1);K	N,N;V	a9;Y	G,G;U	ad;a9:B	88a,H;A	N,(G)(H*1);C	16(N),H;A	D,(G)(H*1);A	76a,D;t(G)(D*1);C	4(N),D;A(D)(G*1),W;A	68a,D;C(W)(D*1),H;C	4(H),H;A	D,M;B	G,D;A	N,O;A	H,G
A	l0+8(FP),N
aa:C	4(O),H;A	G,(D)(H*1);A	O,G;X(D)(G*1),W;ab:K	W,W;V	ac;Y	G,G;U	ad;ac:C	8(N),G;t(D)(G*1);A	W,G;A	M,(D)(G*1);C	4(W),G;ad:A	G,F
A F,r0+16(FP)
r
ae:Y	F,F
A F,r0+16(FP)
r
af:Y	G,G;ag:K	G,G;Z	a0;X$8,N;t(D)(N*1);A	G,F
A F,r0+16(FP)
r
ah:A	I,G;A	O,I;ai:C	20(I),O;A(O)(D*1),O;J	O,M;Z	al;A	I,O;Aj	G,I;AH	aj;A$4,G;U	ak;aj:A$8,G;ak:X	G,O;A	O,O;A(O)(D*1),O;K	O,O;V	ah;K	I,I;Z	af;A	P,N;A	I,G;A	E,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn3754(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	ae;B	32(D),E
A	l0+8(FP),N
A	68a,M;A	84a,R;A	F,G;B	E,D
B	m+0(FP),F
U	ag;al:A	P,N;A	I,G;A	E,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn3754(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	ae;B	32(D),E
A	l0+8(FP),N
A	68a,M;A	84a,R;A	F,G;B	E,D
B	m+0(FP),F
U	ag

TEXT ·Fn37884(SB),$0-24
c
B m+0(FP),F
AM l0+8(FP),X0
B	X0,G;B$-4606800540372828160,D;f	G,D;B	32(F),F;B$581272283906047,N;j	N,D;AH	a6;B	G,D;BA$48,G;C-32752(G),N;J	N,$-32737;AK	a3;AY	X1,X1;An	X1,X0;V	a0;JPC	a2;a0:B$9218868437227405312,N;j	D,N;Z	a5;k$32752,G;J	G,$32752;AB	CL;Q	CL,G;AN	D,D;SETGE	DL;Q	DL,D;K	G,D;Z	a1;AM	·gcf64_4330000000000000(SB),X1;AT	X0,X1;B	X1,D;B$-234187180623265792,N;Ah(N)(D*1),G;U	a4;a1:BC	X0,X0;DIVSD	X0,X0
AM X0,r0+16(FP)
r
a2:AM	·gcf64_fff0000000000000(SB),X0
AM X0,r0+16(FP)
r
a3:B	D,G;a4:B$-4604367669032910848,D;f	G,D;B	D,N;BA$46,D;k$63,D;q$4,D;B	·_consts+2392(SB),H;X	D,H;f	F,H;B	N,P;SARQ$52,N;B	·_consts+2296(SB),M;AM(F)(M*1),X0;B	·_consts+2400(SB),M;X	D,M;f	F,M;B	·_consts+2408(SB),R;X	D,R;f	F,R;B	·_consts+2416(SB),E;X	E,D;f	F,D;B$-4503599627370496,E;ANDQ	P,E;SUBQ	E,G;B	·_consts+2424(SB),P;AM(F)(P*1),X1;B	·_consts+2432(SB),P;f	F,P;B	·_consts+2440(SB),E;AM(F)(E*1),X2;B	·_consts+2448(SB),E;f	F,E;B	·_consts+2456(SB),I;AM(F)(I*1),X3;B	·_consts+2464(SB),I;f	F,I;B	·_consts+2384(SB),O;AM(F)(O*1),X4;AY	X5,X5;Ag	N,X5;AQ(H),X5;B	G,X6;BC(R),X6;BC(D),X6;AT(M),X6;Ar	X6,X7;AT	X6,X6;Ar	X6,X8;AT	X6,X6;AT	X7,X1;AQ(P),X1;AT	X6,X1;AT	X7,X2;AQ(E),X2;AT	X8,X2;AT	X7,X3;AQ(I),X3;AQ	X3,X2;AQ	X1,X2;AT	X2,X8;AT	X7,X4;B	X7,F;B$-4294967296,G;ANDQ	F,G;B	G,X1;Ar	X0,X2;AT	X1,X2;Ar	X2,X3;AQ	X5,X2;BC	X1,X7;AT	X7,X0;AQ	X4,X0;BC	X2,X5;AQ	X5,X3;AQ	X3,X0;AQ	X8,X0;AQ	X2,X0;a5:
AM X0,r0+16(FP)
r
a6:B	·_consts+2296(SB),G;AM(F)(G*1),X1;B	·_consts+2304(SB),G;AM(F)(G*1),X2;B	·_consts+2312(SB),G;f	F,G;B	·_consts+2320(SB),D;AM(F)(D*1),X3;B	·_consts+2328(SB),D;f	F,D;B	·_consts+2336(SB),N;AM(F)(N*1),X4;B	·_consts+2344(SB),N;f	F,N;B	·_consts+2352(SB),H;AM(F)(H*1),X5;B	·_consts+2360(SB),H;f	F,H;B	·_consts+2368(SB),P;AM(F)(P*1),X6;B	·_consts+2376(SB),P;f	F,P;B	·_consts+2384(SB),M;AM(F)(M*1),X7;AM	·gcf64_bff0000000000000(SB),X8;AQ	X8,X0;Ar	X0,X8;AT	X0,X8;AT	X0,X2;AQ(G),X2;AT	X8,X2;Ar	X8,X9;AT	X8,X8;AT	X0,X3;AQ(D),X3;AT	X9,X3;AT	X0,X4;AQ(N),X4;AQ	X3,X4;AT	X8,X4;AT	X0,X5;AQ(H),X5;AT	X9,X5;AT	X0,X6;AQ(P),X6;AQ	X5,X6;AQ	X6,X4;AT	X4,X8;AT	X0,X7;B	X0,F;B$-4294967296,G;ANDQ	G,F;B	F,X3;Ar	X1,X4;AT	X3,X1;Ar	X1,X5;AQ	X2,X1;BC	X3,X0;AT	X4,X0;AQ	X7,X0;BC	X1,X5;AQ	X2,X5;AQ	X5,X0;AQ	X8,X0;AQ	X1,X0
AM X0,r0+16(FP)
r

TEXT ·Fn4166(SB),$80-28
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
A	80(F),D;A	96(F),H;A	D,M;n	H,D;J	D,$65536;AU	a0;T Hp44(SB);U	am;a0:B	32(F),D;C-32(M),H;A	H,80(F);A	G,H;Q(H)(D*1),H;J	H,$45;V	a1;A	N,N;A$3094,(D)(N*1);C	1(G),P;U	ah;a1:
B	F,m+0(FP)
A	N,l0+8(FP)
A	G,l1+12(FP)
A	P,l2+16(FP)
C-46(H),M;J	M,$15;AC	a2;J	H,$62;Z	aa;K	H,H;V	a2;C	128(N),H;Q(H)(D*1),H;J	H,$1;Z	a5;a2:C	72(N),H;A(H)(D*1),M;C	68(N),R;A(R)(D*1),E;C	1(E),I;J	M,I;AH	a4;A	H,68a;A	R,64a;A	E,52a;C	64(N),H;A	H,60a;A(H)(D*1),N;A	N,48a;n	N,M;A	M,56a;C	4097(M),G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn4328(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	ad;B	32(D),G;A	60a,N;A	F,(G)(N*1);K	F,F;V	a3
A	l0+8(FP),N
X$124,N;A$2,(G)(N*1);B	D,F
A	l2+16(FP),P
U	ah;a3:A	56a,N;C(F)(N*1),N;C	4097(N),N;A	68a,H;A	N,(G)(H*1);A	52a,N;A	48a,H;n	H,N;C(N)(F*1),E;B	D,F
A	l0+8(FP),N
A	64a,R;B	G,D
A	l1+12(FP),G
a4:A	E,H;u$45,(D)(H*1);A	N,N;A$3093,(D)(N*1);C	1(E),N;A	N,(D)(R*1);A	G,P;U	ah;a5:C	44(N),H;A(H)(D*1),H;C	80(N),M;A(M)(D*1),G;A	H,N;A$13,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn3912(SB)
B	m+0(FP),F
J	40(F),$0;V	ad;B	32(F),H
A	l0+8(FP),N
C	32(N),M;A	M,68a;A(M)(H*1),R;C	64(N),E;A	E,64a;B(E)(H*1),I;C	16(R),O;B	I,(H)(O*1);C	120(N),I;Q(I)(H*1),I;AE$4,I;AF	a6;B F,(d);A N,8a;T ·gcasmFwdFn4163(SB)
B	m+0(FP),F
J	40(F),$0;V	ad;B	32(F),H;A	68a,M;A(M)(H*1),R
A	l0+8(FP),N
A	64a,E;a6:C	44(R),I;Q(H)(I*1),I;AE$0,I;AH	a7;B F,(d);A N,8a;T ·gcasmFwdFn4164(SB)
B	m+0(FP),F
J	40(F),$0;V	ad;B	32(F),H;A	68a,M;A(M)(H*1),R
A	l0+8(FP),N
A	64a,E;a7:C	12(N),I;C	8(N),O;f	H,O;L(O),O;B	64(F),S;A(H)(I*1),P;j	S,O;AC	al;B	56(F),H;z$4,O;B(O)(H*1),I;B	8(O)(H*1),D;B	Ty3(SB),H;j	I,H;V	ak;B(D),H;A	R,G;g$-24;T	H;g$24
B	m+0(FP),H
J	40(H),$0;V	ad;B	32(H),G;A	68a,D;A	F,(G)(D*1);K	F,F;V	a9
A	l0+8(FP),D
X$124,D;A(D)(G*1),N;K	N,N;V	a8;A$1,(G)(D*1);B	H,F
A	l2+16(FP),P
U	ah;a8:B	H,F
A	l2+16(FP),P
U	ah;a9:C	40(F),D;B$0,(G)(D*1);C	32(F),D;B$0,(G)(D*1);C	24(F),D;B$0,(G)(D*1);C	16(F),D;B$0,(G)(D*1);C	8(F),D;B$0,(G)(D*1);A	F,D;B$0,(G)(D*1);A	64a,D;A(D)(G*1),D
A	l0+8(FP),N
X$68,N;A	D,(G)(N*1);B	H,F
A	l2+16(FP),P
U	ah;aa:A	N,H;A$3087,(D)(H*1);C	44(N),H;A(H)(D*1),N;Y	P,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn3912(SB)
B	m+0(FP),F
J	40(F),$0;V	ad;B	32(F),H
A	l0+8(FP),N
C	32(N),M;A	M,68a;A(M)(H*1),R;C	64(N),E;A	E,64a;B(E)(H*1),I;C	16(R),O;B	I,(H)(O*1);C	120(N),I;Q(I)(H*1),I;AE$4,I;AF	ab;B F,(d);A N,8a;T ·gcasmFwdFn4163(SB)
B	m+0(FP),F
J	40(F),$0;V	ad;B	32(F),H;A	68a,M;A(M)(H*1),R
A	l0+8(FP),N
A	64a,E;ab:C	44(R),I;Q(H)(I*1),I;AE$0,I;AH	ac;B F,(d);A N,8a;T ·gcasmFwdFn4164(SB)
B	m+0(FP),F
J	40(F),$0;V	ad;B	32(F),H;A	68a,M;A(M)(H*1),R
A	l0+8(FP),N
A	64a,E;ac:C	12(N),I;C	8(N),O;f	H,O;L(O),O;B	64(F),S;A(H)(I*1),P;j	S,O;AC	aj;B	56(F),H;z$4,O;B(O)(H*1),I;B	8(O)(H*1),D;B	Ty3(SB),H;j	I,H;V	ai;B(D),H;A	R,G;g$-24;T	H;g$24
B	m+0(FP),H
J	40(H),$0;Z	ae;ad:Y	F,F
A F,r0+24(FP)
r
ae:B	32(H),G;A	68a,D;A	F,(G)(D*1);K	F,F;V	ag
A	l0+8(FP),D
X$124,D;A(D)(G*1),N;K	N,N;V	af;A$1,(G)(D*1);B	H,F
A	l2+16(FP),P
U	ah;af:B	H,F
A	l2+16(FP),P
U	ah;ag:C	40(F),D;B$0,(G)(D*1);C	32(F),D;B$0,(G)(D*1);C	24(F),D;B$0,(G)(D*1);C	16(F),D;B$0,(G)(D*1);C	8(F),D;B$0,(G)(D*1);A	F,D;B$0,(G)(D*1);A	64a,D;A(D)(G*1),D
A	l0+8(FP),N
X$68,N;A	D,(G)(N*1)
A	l1+12(FP),P
t	P;B	H,F;ah:X$32,80(F);A	P,F
A F,r0+24(FP)
r
ai:B	I,F;B	H,N;B	Ty1(SB),G;T	Tsig(SB);aj:T	Tbnd(SB);ak:B	I,F;B	H,N;B	Ty1(SB),G;T	Tsig(SB);al:T	Tbnd(SB);am:U	am

TEXT ·Fn417(SB),$160-12
c
B m+0(FP),F
L l0+8(FP),N
A	80(F),H;A	96(F),M;A	H,R;n	M,H;J	H,$65536;AP	ah;B	32(F),H;C-32(R),M;A	M,80(F);A	N,M;A(M)(H*1),M;K	M,M;Z	a0;A	M,R;A$0,(H)(R*1);a0:
B	F,m+0(FP)
A	N,l0+8(FP)
C	4(N),R;A(R)(H*1),E;C-1(E),I;J	I,$11;AJ	a7;J	E,$1;V	a2;C	36(N),P;A(H)(P*1),P;K	P,P;Z	a1;X$16,P;A(P)(H*1),P;AE$0,P;AH	a1;k$-2,P;C	4(P),M;f	M,H;L(H),H;B	64(F),M;j	M,H;AC	c4;B	56(F),M;z$4,H;B(H)(M*1),R;B	8(H)(M*1),D;B	Ty11(SB),H;j	R,H;V	c3;B(D),H;A	N,G;A	P,N;g$-32;T	H;g$32
B	m+0(FP),F
J	40(F),$0;V	al;B	32(F),H
A	l0+8(FP),N
a1:C	48(N),P;A(H)(P*1),M;K	M,M;Z	aj;C	32(N),R;A(R)(H*1),R;K	R,R;Z	aj;A	M,G;U	bw;a2:J	E,$2;Z	a6;J	E,$12;V	aj;C	8(N),P;A(H)(P*1),P;K	P,P;Z	a3;B	·_consts(SB),M;f	M,H;L(H),H;B	64(F),M;j	M,H;AC	bu;B	56(F),M;z$4,H;B(H)(M*1),R;B	8(H)(M*1),D;B	Ty0(SB),H;j	R,H;V	bt;B(D),G;A	P,N;g$-32;T	G;g$32
B	m+0(FP),F
J	40(F),$0;V	al;B	32(F),H
A	l0+8(FP),N
a3:C	52(N),P;A(P)(H*1),P;K	P,P;Z	a4;B	·_consts(SB),M;f	M,H;L(H),H;B	64(F),M;j	M,H;AC	bs;B	56(F),M;z$4,H;B(H)(M*1),R;B	8(H)(M*1),D;B	Ty0(SB),H;j	R,H;V	br;B(D),G;A	P,N;g$-32;T	G;g$32
B	m+0(FP),F
J	40(F),$0;V	al;B	32(F),H
A	l0+8(FP),N
a4:C	56(N),P;A(P)(H*1),P;K	P,P;Z	a5;B	·_consts(SB),M;f	M,H;L(H),H;B	64(F),M;j	M,H;AC	bq;B	56(F),M;z$4,H;B(H)(M*1),R;B	8(H)(M*1),D;B	Ty0(SB),H;j	R,H;V	bp;B(D),G;A	P,N;g$-32;T	G;g$32
B	m+0(FP),F
J	40(F),$0;V	al;B	32(F),H
A	l0+8(FP),N
a5:f	·_consts(SB),H;L(H),H;B	64(F),P;j	P,H;AC	bo;B	56(F),P;z$4,H;B(H)(P*1),M;B	8(H)(P*1),D;B	Ty0(SB),H;j	M,H;V	bn;B(D),G;g$-32;T	G;g$32
B	m+0(FP),G
J	40(G),$0;V	al;U	ak;a6:B F,(d);A N,8a;T ·gcasmFwdFn15363(SB)
B	m+0(FP),G
J	40(G),$0;Z	ak;U	al;a7:J	I,$15;AW	ae;J	E,$17;V	ac;C	48(N),D;A(H)(D*1),D;J	D,$6;Z	ab;C	20(N),D;A(D)(H*1),D;K	D,D;Z	am;A	D,76a;C	48(D),M;A(M)(H*1),R;C	8(N),E;A	E,124a;A(H)(E*1),G;K	R,R;V	a8;Y	G,G;U	b0;a8:K	G,G;V	a9;Y	G,G;U	b0;a9:C	4(R),I;A(H)(I*1),I;K	I,I;V	aa;Y	G,G;U	b0;aa:C	16(R),O;A(O)(H*1),O;A	G,S;Q(H)(S*1),S;A	O,W;Y$15104,O;AG$15,W;K	S,S;Z	an;C	1(G),P;U	bm;ab:B	F,G;U	ak;ac:J	E,$18;V	aj;C	36(N),G;A(H)(G*1),D;K	D,D;Z	ad;A	R,124a;A	G,120a;A	D,N;B F,(d);A N,8a;T ·gcasmFwdFn15354(SB)
B	m+0(FP),F
J	40(F),$0;V	al;B	32(F),H;A	120a,G;A$0,(H)(G*1)
A	l0+8(FP),N
A	124a,R;ad:A$1,(H)(R*1);U	aj;ae:J	E,$14;V	ag;K	M,M;V	af;C	48(N),D;A(H)(D*1),P;A	P,N;A$178,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn15180(SB)
B	m+0(FP),F
J	40(F),$0;V	al;B	32(F),D
A	l0+8(FP),H
X$60,H;A(H)(D*1),P;A	P,N;A$178,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn15180(SB)
B	m+0(FP),F
J	40(F),$0;V	al
A	l0+8(FP),N
af:B F,(d);A N,8a;T ·gcasmFwdFn15358(SB)
B	m+0(FP),G
J	40(G),$0;V	al;U	ak;ag:J	I,$14;AP	aj;B	F,G;U	ak;ah:T Hp44(SB);ai:Af	F,F;U	ai;aj:B F,(d);A N,8a;T ·gcasmFwdFn15359(SB)
B	m+0(FP),G
J	40(G),$0;V	al;ak:X$32,80(G)
r
al:
r
am:B F,(d);A N,8a;T ·gcasmFwdFn15109(SB)
B	m+0(FP),G
J	40(G),$0;V	al;U	ak;an:A	M,120a;A	R,S;A(H)(S*1),S;C(O)(O*8),O;C(O)(O*8),P;X	W,O;AD	I;AG$7,O;C(O)(O*4),O;X	P,O;AG$7,O;C(O)(O*4),O;Y	O,P;A	O,W;AG$14,O;X	P,O;Y	O,W;A	O,P;AG$26,O;X	W,O;Y	O,P;A	O,W;AG$5,O;X	P,O;Y	O,W;AG$24,O;X	W,O;A	I,W;k	O,I;C(I)(I*4),P;C(S)(P*4),P;A	P,M;A(H)(M*1),M;K	M,M;V	ao;A	120a,M;Y	G,G;U	b0;ao:A	R,72a;A	G,68a;A	S,100a;A	O,96a;A	W,116a;A	I,92a;B	F,144a;Y	F,F;A	F,56a;B	144a,F;U	aq;ap:A	124a,E;A	M,56a;A	P,M;A	O,P;A	96a,O;aq:AA$-2147483648,O;J	M,O;V	au;A	P,84a;C	4(P),M;C	12(R),O;A(H)(O*1),O;A(H)(M*1),M;K	O,O;Z	ar;J	M,G;V	ar;C	8(P),O;A(H)(O*1),O;K	O,O;V	ar;C	12(P),O;A(H)(O*1),O;K	O,O;Z	az;ar:A	M,N;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn37990(SB);L 16a,F
B	m+0(FP),D
B	32(D),H;K	F,F;Z	as;B	D,F;A	68a,G;A	76a,D
A	l0+8(FP),N
A	84a,P;A	72a,R;A	124a,E;A	92a,I;A	100a,S;A	116a,W;U	au;as:A	84a,M;C	8(M),R;A(H)(R*1),R;K	R,R;Z	at;B	D,F;A	68a,G;A	76a,D
A	l0+8(FP),N
A	M,P;A	72a,R;A	124a,E;A	92a,I;A	100a,S;A	116a,W;U	au;at:C	12(M),R;A(H)(R*1),R;K	R,R;Z	ay;B	D,F;A	68a,G;A	76a,D
A	l0+8(FP),N
A	M,P;A	72a,R;A	124a,E;A	92a,I;A	100a,S;A	116a,W;au:A	56a,M;C(M)(I*1),O;C	1(O),O;C(M)(I*1),E;K	O,W;Z	av;C	20(P),O;U	aw;av:A	S,O;aw:A	O,P;A(H)(P*1),P;K	P,P;Z	ax;t	M;n	P,E;t	E;k	W,E;J	E,M;AH	ap;A	120a,M;A	124a,E;Y	G,G;U	b0;ax:A	120a,M;A	124a,E;Y	G,G;U	b0;ay:B	D,F;A	76a,D
A	l0+8(FP),N
A	M,P;A	124a,E;az:C	16(P),M;A(H)(M*1),M;A	M,G;A	120a,M;b0:J	N,G;V	b1;A(H)(M*1),N;A(H)(E*1),G;Y	P,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn15185(SB);L 24a,F
B	m+0(FP),F
J	40(F),$0;V	al;B	32(F),H;A	76a,D
A	l0+8(FP),N
A	124a,E;b1:X$60,D;A(D)(H*1),M;A(H)(E*1),G;K	M,M;Z	b4;K	G,G;Z	b3;C	4(M),R;A(H)(R*1),R;K	R,R;Z	b2;C	16(M),I;A(H)(I*1),I;A	G,O;Q(H)(O*1),O;A	I,S;Y$15104,I;AG$15,S;K	O,O;Z	b6;C	1(G),W;U	bk;b2:Y	G,G;U	b5;b3:Y	G,G;U	b5;b4:Y	G,G;b5:J	N,G;V	am;A(H)(D*1),N;A(H)(E*1),G;Y	P,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn15185(SB);L 24a,F
B	m+0(FP),F
J	40(F),$0;V	al
A	l0+8(FP),N
U	am;b6:A	M,O;A(H)(O*1),O;C(I)(I*8),I;C(I)(I*8),W;X	S,I;AD	R;AG$7,I;C(I)(I*4),I;X	W,I;AG$7,I;C(I)(I*4),I;Y	I,W;A	I,S;AG$14,I;X	W,I;Y	I,S;A	I,W;AG$26,I;X	S,I;Y	I,W;A	I,S;AG$5,I;X	W,I;Y	I,S;AG$24,I;X	S,I;A	R,S;k	I,R;C(R)(R*4),W;C(O)(W*4),W;A	W,P;A(H)(P*1),P;K	P,P;Z	b7;A	D,120a;A	M,64a;A	G,60a;A	O,88a;A	I,108a;A	S,116a;A	R,104a;B	F,136a;Y	F,F;A	F,112a;B	136a,F;U	b9;b7:Y	G,G;U	b5;b8:A	124a,E;A	I,112a;A	108a,I;b9:AA$-2147483648,I;J	P,I;V	bd;A	W,80a;C	4(W),I;C	12(M),P;A(H)(P*1),P;A(H)(I*1),I;K	P,P;Z	ba;J	I,G;V	ba;C	8(W),P;A(H)(P*1),P;K	P,P;V	ba;C	12(W),P;A(H)(P*1),P;K	P,P;Z	bi;ba:A	I,N;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn37990(SB);L 16a,F
B	m+0(FP),D
B	32(D),H;K	F,F;Z	bb;B	D,F;A	60a,G;A	120a,D
A	l0+8(FP),N
A	64a,M;A	104a,R;A	124a,E;A	88a,O;A	116a,S;A	80a,W;U	bd;bb:A	80a,M;C	8(M),R;A(H)(R*1),R;K	R,R;Z	bc;B	D,F;A	60a,G;A	120a,D
A	l0+8(FP),N
A	104a,R;A	124a,E;A	88a,O;A	116a,S;A	M,W;A	64a,M;U	bd;bc:C	12(M),R;A(H)(R*1),R;K	R,R;Z	bh;B	D,F;A	60a,G;A	120a,D
A	l0+8(FP),N
A	104a,R;A	124a,E;A	88a,O;A	116a,S;A	M,W;A	64a,M;bd:A	112a,I;C(I)(R*1),P;C	1(P),P;C(I)(R*1),E;K	P,S;Z	be;X$20,W;U	bf;be:A	O,W;bf:A	W,P;A(H)(P*1),P;K	P,P;Z	bg;t	I;n	P,E;t	E;k	S,E;J	E,I;AH	b8;A	124a,E;Y	G,G;U	b5;bg:A	124a,E;Y	G,G;U	b5;bh:B	D,F;A	120a,D
A	l0+8(FP),N
A	124a,E;A	M,W;bi:C	16(W),M;A(H)(M*1),G;U	b5;bj:t	W;A	O,P;A	S,O;A	P,S;bk:Q	R12B,O;X	O,I;C(I)(I*8),I;C(S)(I*1),O;A	W,S;Q(S)(H*1),S;AG$7,O;C(O)(O*4),O;K	S,S;V	bj;A	O,S;U	b6;bl:t	P;B	F,128a;A	S,F;A	W,S;A	F,W;B	128a,F;bm:Q	R13B,S;X	S,O;C(O)(O*8),O;C(W)(O*1),S;A	P,W;Q(W)(H*1),W;AG$7,S;C(S)(S*4),S;K	W,W;V	bl;A	S,W;U	an;bn:B	M,F;B	H,N;B	Ty1(SB),G;T	Tsig(SB);bo:T	Tbnd(SB);bp:B	R,F;B	H,N;B	Ty1(SB),G;T	Tsig(SB);bq:T	Tbnd(SB);br:B	R,F;B	H,N;B	Ty1(SB),G;T	Tsig(SB);bs:T	Tbnd(SB);bt:B	R,F;B	H,N;B	Ty1(SB),G;T	Tsig(SB);bu:T	Tbnd(SB);bv:A	E,M;bw:A	M,M;A(M)(H*1),E;K	E,E;V	bv;X$52,R;A(R)(H*1),E;K	E,E;V	by;B	·_consts+8(SB),M;f	M,H;L(H),H;B	64(F),M;j	M,H;AC	c2;B	56(F),M;z$4,H;B(H)(M*1),E;B	8(H)(M*1),D;B	Ty4(SB),H;j	E,H;V	c1;A	P,124a;A	G,116a;A	R,120a;B(D),G;A$24,N;g$-32;T	G;g$32
B	m+0(FP),G
J	40(G),$0;V	al;B	32(G),D;A	120a,H;A	F,(D)(H*1);K	F,F;V	bx;B	G,F
A	l0+8(FP),N
A	124a,P;B	D,H;U	c0;bx:C	16(F),P;B$0,(D)(P*1);C	8(F),P;B$0,(D)(P*1);A	F,P;B$0,(D)(P*1);A(D)(H*1),H;X$4,H;A$18,(D)(H*1);B	G,F;A$8994066,N;B F,(d);A N,8a;T ·gcasmFwdFn15578(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	al;B	32(G),D;A	120a,H;A(D)(H*1),H;X$8,H;A	F,(D)(H*1);B	G,F;A$8792038,N;B F,(d);A N,8a;T ·gcasmFwdFn15578(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	al;B	32(G),H;A	120a,D;A(H)(D*1),E;C	12(E),D;A	F,(H)(D*1);B	G,F;A	116a,G
A	l0+8(FP),N
A	124a,P;U	bz;by:A	E,D;A(H)(D*1),D;A	D,(H)(M*1);bz:A	E,D;A	G,(H)(D*1);c0:A$0,(H)(P*1);U	aj;c1:B	E,F;B	H,N;B	Ty1(SB),G;T	Tsig(SB);c2:T	Tbnd(SB);c3:B	R,F;B	H,N;B	Ty1(SB),G;T	Tsig(SB);c4:T	Tbnd(SB);Af	F,F

TEXT ·Fn4520(SB),$96-16
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
B	32(F),D;A	80(F),P;A	P,60a;C-48(P),H;A	H,80(F);C-12(P),M;A	M,76a;A$0,(D)(M*1);C	28(N),M;A(M)(D*1),N;C-44(P),M;C-16(P),R;A	R,(D)(M*1);A	H,M;C-12(P),R;A	R,(D)(M*1);A$9599903,G;A	H,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn11538(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	ak;J	F,$-1;Z	an;B	32(D),M;A	76a,R;A(R)(M*1),N;K	N,N;V	a0;B	·_consts+208(SB),G;A(M)(G*1),G;C	108(G),H;X$104,G;A(H)(M*1),H;A(G)(M*1),G;A	60a,N;U	a1;a0:A	60a,P;C-4(P),R;A	R,76a;A$0,(M)(R*1);C-16(P),R;A(R)(M*1),G;C-4(P),M;C-8(P),H;B	D,F;A	M,P;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn4511(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	ak;K	F,F;Z	an;B	32(D),M;B	·_consts+208(SB),P;A(M)(P*1),P;C	108(P),R;A	60a,N;C-8(N),E;A(E)(M*1),E;X$104,P;A(R)(M*1),H;A	E,(M)(R*1);A	76a,R;A(R)(M*1),R;A(P)(M*1),G;A	R,(M)(P*1);a1:AE$0,G;AH	a2;C-32(N),P;u$105,(M)(P*1);C-32(N),P;AA$1,P;U	a3;a2:C-32(N),P;a3:AE$1,G;AH	a4;A	P,R;u$120,(M)(R*1);t	P;a4:A	G,R;k$12,G;J	G,$12;V	a5;A	P,G;u$112,(M)(G*1);C	1(P),G;U	a8;a5:AE$2,R;AH	a6;A	P,G;u$109,(M)(G*1);t	P;a6:AE$3,R;AF	a7;A	P,G;U	a8;a7:A	P,G;u$115,(M)(G*1);t	P;A	P,G;a8:AE$4,R;AH	a9;A	G,P;u$108,(M)(P*1);t	G;a9:AE$5,R;AH	aa;A	G,P;u$110,(M)(P*1);t	G;aa:J	H,$27934020;V	ab;A$106,F;U	ai;ab:J	H,$27933980;V	ac;A$117,F;U	ai;ac:J	H,$27933940;V	ad;A$103,F;U	ai;ad:J	H,$27933900;V	ae;A$99,F;U	ai;ae:J	H,$27933704;V	af;A$114,F;U	ai;af:J	H,$27934060;V	ag;A$122,F;U	ai;ag:J	H,$27933820;V	ah;A$98,F;U	ai;ah:J	H,$27933860;V	aj;A$100,F;ai:A	G,H;u	AL,(M)(H*1);t	G;aj:A	G,G;u$0,(M)(G*1);X$-32,N;A	N,72a;B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn37997(SB);L 16a,F;A	F,68a;C	28(F),N;k$-8,N
B	m+0(FP),F
B F,(d);A N,8a;T ·gcasmFwdFn11462(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;Z	al;ak:
r
al:B	32(G),D;C	16(F),H;A	68a,P;A	P,(D)(H*1);C	8(F),H;B$0,(D)(H*1);A	F,H;B$94489280513,M;B	M,(D)(H*1);K	P,P;Z	am;A	F,64a;B	D,80a;C	20(F),N;B	G,F;A	72a,G;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB);A	64a,F
B	m+0(FP),G
B	80a,D;A	68a,P;am:
A	l1+12(FP),N
C	8(N),H;A$262,(D)(H*1);A	N,N;A	F,(D)(N*1);C(F)(P*1),F;C	20(F),F;A	F,F;u$0,(D)(F*1);B	G,D;an:A	60a,F;A	F,80(D)
r

TEXT ·Fn4545(SB),$0-20
c
B m+0(FP),F
L l0+8(FP),N
B	32(F),G;J	N,$1119;AK	a0;C(N)(N*1),D;C	22603168(D),D;U	a6;a0:J	N,$8254;V	a1;A$65662,D;U	ad;a1:C-8192(N),D;J	D,$4351;AK	a2;C(N)(N*1),D;C	22589024(D),D;U	a6;a2:C-19968(N),D;J	D,$20991;AK	a3;C(N)(N*1),D;C	22574176(D),D;U	a6;a3:B	·_consts+216(SB),D;A(G)(D*1),D;J	N,D;AF	a4;B	·_consts+224(SB),H;A(G)(H*1),H;J	H,N;AK	a5;a4:C-57344(N),D;J	D,$1879;AK	a8;l	D,D;A$2924233053,H;Az	H,D;BA$38,D;Au$162,D,D;C(N)(D*1),D;C-24799(D),D;U	a7;a5:A	N,H;n	D,N;C(N)(N*1),D;C	22656096(D),D;A	H,N;a6:A	D,D;l(D)(G*1),D;K	D,D;Z	a8;a7:C	32640(D),H;l	H,H;l	D,D;J	H,$32640;AC	ad;U	at;a8:J	N,$65292;AJ	ab;K	N,N;Z	aa;J	N,$165;Z	a9;J	N,$8741;V	ac;A$8514,F
A F,r0+16(FP)
r
a9:A$65628,D;U	ad;aa:Y	F,F
A F,r0+16(FP)
r
ab:J	N,$65504;Z	ai;J	N,$65505;Z	ah;J	N,$65506;Z	ag;J	N,$65293;Z	af;J	N,$65340;Z	ae;ac:Y	D,D;ad:A$22656560,F;A$1,H;U	ak;ae:A$8512,F
A F,r0+16(FP)
r
af:A$8541,F
A F,r0+16(FP)
r
ag:A$8780,F
A F,r0+16(FP)
r
ah:A$8562,F
A F,r0+16(FP)
r
ai:A$8561,F
A F,r0+16(FP)
r
aj:X$2,H;X$4,F;ak:A	F,P;l(P)(G*1),P;J	N,P;Z	al;C	2(F),P;A	P,P;l(P)(G*1),P;J	N,P;Z	am;J	H,$93;V	aj;A$22657088,F;A$3,H;U	ao;al:AD	H;am:C	11553(H),F
A F,r0+16(FP)
r
an:X$4,H;X$8,F;ao:A	F,P;l(P)(G*1),P;J	N,P;Z	ar;C	2(F),P;A	P,P;l(P)(G*1),P;J	N,P;Z	aq;C	4(F),P;A	P,P;l(P)(G*1),P;J	N,P;Z	ap;C	6(F),P;A	P,P;l(P)(G*1),P;J	N,P;Z	as;J	H,$375;V	an;U	at;ap:AD	H;U	as;aq:X$-2,H;U	as;ar:X$-3,H;as:l	H,G;A$2924233053,N;Az	N,G;BA$38,G;Au$94,G,N;n	N,H;q$8,G;C(H)(G*1),G;C	31009(G),G;l	G,D;at:A	D,F
A F,r0+16(FP)
r

TEXT ·Fn4550(SB),$16-36
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
L l3+20(FP),H
L l4+24(FP),M
B	32(F),D;A	N,N;A(N)(D*1),R;A	G,G;A(G)(D*1),E;C(R)(E*1),I;K	E,E;Z	a0;K	H,H;Z	a0;A	P,F;U	a3;a0:A	P,F;a1:A	R,(D)(N*1);n	R,I;A	I,(D)(G*1);n	F,P;AV$2,P;A	P,F
A F,r0+32(FP)
r
a2:A	E,I;A	O,R;a3:A	R,E;Q(D)(E*1),E;C	1(R),O;J	E,$14;V	a4;A	M,R;A$1,(D)(R*1);A	I,E;U	aq;a4:J	E,$15;V	a5;A	M,R;A$0,(D)(R*1);A	I,E;U	aq;a5:J	E,$27;V	ae;A	I,E;n	R,I;AD	I;J	I,$2;AJ	a8;A	P,I;A$-1,(D)(I*1);X$4,P;J	O,E;AH	aq;C	2(R),I;J	I,E;AH	a6;C	3(R),O;U	a7;a6:A	I,O;a7:t	R;Q(D)(R*1),R;J	R,$36;Z	aq;A	I,O;U	aq;a8:C	2(R),I;C	1(R),O;Q(D)(O*1),O;C	4(R),S;Q(I)(D*1),I;J	O,$36;V	aa;J	I,$41;Z	a9;J	O,$36;U	aa;a9:C	3(R),W;Q(W)(D*1),W;J	W,$67;Z	ad;J	O,$36;aa:A	P,O;A$-1,(D)(O*1);V	ab;X$3,R;U	ac;ab:X$2,R;ac:J	I,$41;Z	ap;A	R,S;U	ap;ad:A	M,R;A$0,(D)(R*1);A	S,O;U	aq;ae:C-33(E),S;Q	R13B,S;J	S,$93;AK	al;A	M,S;A(D)(S*1),S;J	S,$1;V	am;J	O,I;Z	ar;C	1(R),O;Q(D)(O*1),O;C-33(O),S;Q	R13B,S;J	S,$93;AC	af;A$-1,E;U	ak;af:J	E,$70;AK	ah;J	E,$34;Z	ag;A$22805696,S;A$380,W;A$-254,S;A	S,4a;A$22805696,S;U	ai;ag:J	O,$102;AH	aj;A$22805696,S;A$380,W;A$-254,S;A	S,4a;A$22805696,S;U	ai;ah:J	E,$73;Z	aj;J	E,$125;AK	aj;A$22832304,S;A$188,W;A$-13414,S;A	S,4a;A$22832304,S;ai:Aq	W,E;X	S,E;C(E)(O*2),E;A	4a,O;X	O,E;A	E,E;l(D)(E*1),E;K	E,E;V	ak;aj:A$-1,E;ak:A	P,S;A	E,(D)(S*1);C	2(R),O;A	I,E;A	O,S;U	ap;al:s	R10B,R;K	R,R;AP	an;A	M,R;A(D)(R*1),S;am:K	S,S;Z	ao;an:A	P,R;A$-1,(D)(R*1);A	I,E;A	O,S;U	ap;ao:A	P,R;A	E,(D)(R*1);A	I,E;A	O,S;ap:X$4,P;A	S,O;aq:J	O,E;AH	at;C(F)(H*4),R;J	P,R;AF	a2;U	as;ar:A	P,H;A$-1,(D)(H*1);X$4,P;A	I,R;U	a1;as:A	E,I;A	O,R;U	a1;at:A	E,I;A	O,R;U	a1

TEXT ·Fn4851(SB),$104-16
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
B	32(F),D;A	80(F),M;A	M,84a;C-16(M),R;A	R,80(F);C	28(N),R;A(R)(D*1),R;J	R,$1;V	ak
A	G,l1+12(FP)
C	56(N),R;Q(R)(D*1),R;C	48(N),E;J	R,$4;V	a0;A	E,R;B(R)(D*1),R;C-8(M),E;B	R,(D)(E*1);U	a1;a0:
A	N,l0+8(FP)
A	E,68a;C-8(M),G;A	E,N;A$1,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn11526(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	an;K	F,F;Z	aj;B	32(D),M;B	D,F
A	l1+12(FP),G
A	l0+8(FP),N
B	M,D;A	84a,M;a1:C	16(N),R;A(D)(R*1),R;X$-16,R;A	R,R;A(D)(R*1),N;K	N,N;Z	ai;C	104(N),R;C-8(M),E;B(D)(E*1),E;Ah	1008(E),I;A(R)(D*1),R;j	I,$7;AC	a3;Ah-4(E),R;j	R,$2;AH	a2;C	36(N),R;A(R)(D*1),D;K	D,D;V	a2;Y	N,N;A$2,G;A$9056260,P;A	N,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn10898(SB)
B	m+0(FP),D
J	40(D),$0;V	an;B	D,F;A	84a,M;U	am;a2:B	E,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn36448(SB);B 16a,F
B	m+0(FP),D
J	40(D),$0;V	an;B	32(D),G
A	l1+12(FP),N
C	8(N),H;A$4,(G)(H*1);A	N,N;L	F,F;B	F,(G)(N*1);B	D,F;A	84a,M;U	am;a3:C-1(I),H;J	H,$2;AJ	a6;J	I,$1;V	a4;C	24(R),N;B(N)(D*1),N;C	8(G),H;A$4,(D)(H*1);A	G,G;B	N,(D)(G*1);U	am;a4:J	I,$2;V	a5;C	40(R),N;B(N)(D*1),N;C	8(G),H;A$4,(D)(H*1);A	G,G;B	N,(D)(G*1);U	am;a5:J	I,$3;V	a8;C	32(R),N;f	D,N;L(N),N;C	8(G),H;A$4,(D)(H*1);A	G,G;B	N,(D)(G*1);U	am;a6:J	H,$4;AJ	a9;J	I,$4;V	a7;C	16(R),N;B(D)(N*1),N;C	8(G),H;A$4,(D)(H*1);A	G,G;B	N,(D)(G*1);U	am;a7:J	I,$5;V	a8;C	8(R),N;f	D,N;L(N),N;C	8(G),H;A$4,(D)(H*1);A	G,G;B	N,(D)(G*1);U	am;a8:C	48(R),N;B(N)(D*1),N;C	8(G),H;A$4,(D)(H*1);A	G,G;B	N,(D)(G*1);U	am;a9:J	I,$6;V	ah;J	M,$12;Z	aa;C-12(M),H;A	H,H;A$0,(D)(H*1);aa:C	544(N),H;A(H)(D*1),N;K	N,N;V	ab;Y	N,N;U	ac;ab:B F,(d);A N,8a;T ·gcasmFwdFn1794(SB);L 16a,F
B	m+0(FP),G
B	32(G),D
A	l1+12(FP),G
A	84a,M;A	F,N
B	m+0(FP),F
ac:C-12(M),H;A(H)(D*1),H;K	H,H;V	ad;K	N,N;V	ae;ad:B	·_consts+232(SB),N;A(N)(D*1),N;A$6,H;U	ag;ae:A	N,80a;B F,(d);A N,8a;T ·gcasmFwdFn37997(SB);L 16a,F;A	F,76a;C	28(F),N;k$-8,N
B	m+0(FP),F
B F,(d);A N,8a;T ·gcasmFwdFn11462(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	an;B	32(G),D;C	16(F),H;A	76a,P;A	P,(D)(H*1);C	8(F),H;B$0,(D)(H*1);A	F,H;B$94489280513,M;B	M,(D)(H*1);K	P,P;Z	af;A	F,72a;B	D,88a;C	20(F),N;B	G,F;A	80a,G;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB);A	72a,F
B	m+0(FP),G
B	88a,D;A	76a,P;af:C(F)(P*1),N;C	20(N),N;A	N,N;u$0,(D)(N*1);A	84a,M;A$262,H;A	F,N;B	G,F
A	l1+12(FP),G
ag:C	8(G),P;A	H,(D)(P*1);A	G,G;A	N,(D)(G*1);U	am;ah:C	1(R),N;Q(N)(D*1),N;X$8,G;K	N,N;A$2,N;A$3,H;y	H,N;A	N,(D)(G*1);U	am;ai:Y	N,N;A$9058008,G;A	N,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn13876(SB)
B	m+0(FP),D
J	40(D),$0;V	an;B	D,F;A	84a,M;U	am;aj:B	D,F;A$9,G;A$1,D;A	68a,N;U	al;ak:A$1,N;A	N,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn11502(SB)
B	m+0(FP),F
J	40(F),$0;V	an;A$1,G;Y	D,D;Y	N,N;al:Y	P,P;A	P,H;A	N,M;A	G,N;A	D,G;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn11503(SB)
B	m+0(FP),D
J	40(D),$0;V	an;B	D,F;A	84a,M;am:A	M,80(F)
r
an:
r

TEXT ·Fn5638(SB),$144-16
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
B	32(F),D;A	80(F),R;A	R,92a;C-16(R),E;A	E,80(F);C-8(R),E;B$8192,(D)(E*1);C	28(N),I;A(I)(D*1),I;C-3(I),O;J	O,$-3;AC	a1;B	·_consts+240(SB),O;C	56(N),S;Q(S)(D*1),S;C	48(N),M;A(O)(D*1),O;J	S,$8;V	a4;K	O,O;Z	a6;A	M,S;A(S)(D*1),S;X$16,S;A(S)(D*1),S;J	S,O;Z	a6;C	16(O),W;Q(W)(D*1),W;AE$0,W;AH	ah;C	312(S),W;A(W)(D*1),W;K	W,W;Z	a0;X$328,S;A(S)(D*1),S;AD	W;U	ak;a0:Y	W,W;U	ai;a1:A$1,N;A$2,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn11502(SB)
B	m+0(FP),F
J	40(F),$0;V	a2;A$1,N;Y	G,G;A	G,P;A	G,H;A	G,M;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn11503(SB)
B	m+0(FP),D
J	40(D),$0;Z	a3;a2:
r
a3:A	92a,F;A	F,80(D)
r
a4:K	O,O;V	a5;A$9,N;A$1,G;Y	P,P;A$18,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn11503(SB)
B	m+0(FP),D
J	40(D),$0;V	a2;U	a3;a5:C	4(O),R;A(R)(D*1),P;X$20,P;A$3,N;A$1,G;Y	H,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn11503(SB)
B	m+0(FP),D
J	40(D),$0;V	a2;U	a3;a6:
A	G,l1+12(FP)
J	I,$1;Z	a8;C	72(N),H;Q(H)(D*1),H;X$64,N;J	H,$4;V	a7;A	N,H;B(H)(D*1),H;B	H,(D)(E*1);U	a8;a7:A	E,100a;A	M,76a;A	N,72a;C-8(R),G;A$2,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn11526(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a2;K	F,F;Z	ag;B	32(D),H;B	D,F
A	l1+12(FP),G
A	76a,M;A	92a,R;A	100a,E;B	H,D;a8:A	M,H;A(D)(H*1),H;C-8(H),M;A	M,M;A(D)(M*1),I;K	I,I;Z	af;B(D)(E*1),N;AN	N,N;AU	a9;A$2,N;A$9435460,G;Y	P,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn11511(SB)
B	m+0(FP),D
J	40(D),$0;V	a2;U	a3;a9:A	H,96a;B	M,120a;A$4026531840,G;j	N,G;CMOVQCC	G,N;B	N,104a;X$28,N;k$-8,N;B F,(d);A N,8a;T ·gcasmFwdFn11462(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	a2;A	F,88a;B	32(G),D;A	F,M;B	M,112a;B$94489280513,R;B	R,(D)(M*1);C	16(F),M;B	104a,H;A	H,(D)(M*1);C	8(F),M;B$0,(D)(M*1);B	120a,M;A(D)(M*1),N;A	96a,M;X$-4,M;A	M,M;A(M)(D*1),D;C	20(F),P;A	P,68a;B	G,F;A	D,G;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn36690(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a2;K	F,F;AP	ae;A	F,84a;B	32(D),M;A	88a,N;C(N)(F*1),R;C	20(R),R;A	R,R;u$0,(M)(R*1);C	4(N),R;A	R,100a;Q(R)(M*1),E;AE$6,E;AF	aa;B	112a,E;A(E)(M*1),M;J	M,$1;Z	ac;aa:C	28(F),N;k$-8,N;B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn11462(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	a2;A	F,80a;B	32(G),D;B	D,128a;C	16(F),H;A	84a,P;A	P,(D)(H*1);C	8(F),H;B$0,(D)(H*1);A	F,H;B$94489280513,M;B	M,(D)(H*1);t	P;C	20(F),N;B	G,F;A	68a,G;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB);B	128a,D;A	100a,H;Q(H)(D*1),H;AE$6,H;AH	ab
B	m+0(FP),D
B	128a,G;A	80a,F;U	ad;ab:B	112a,G;AD(D)(G*1)
B	m+0(FP),D
B	128a,G;A	80a,F;U	ad;ac:A$1,G;A	F,P;A$24,H;B	D,F;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn11467(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a2;B	32(D),G;C	8(F),N;B$0,(G)(N*1);C	16(F),N;A	84a,H;A	H,(G)(N*1);C	4(F),N;k$-513,(G)(N*1);ad:
A	l1+12(FP),N
C	8(N),H;A$262,(G)(H*1);A	N,N;A	F,(G)(N*1);U	a3;ae:B	D,F;A	88a,N;B F,(d);A N,8a;T ·gcasmFwdFn11415(SB)
B	m+0(FP),G
J	40(G),$0;V	a2;B	32(G),F
A	l1+12(FP),N
X$8,N;A$2,(F)(N*1);B	G,D;U	a3;af:Y	N,N;A$9048890,G;A	N,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn13876(SB)
B	m+0(FP),D
J	40(D),$0;V	a2;U	a3;ag:B	D,F;A$9,N;A$2,G;Y	P,P;A	P,H;A	72a,M;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn11503(SB)
B	m+0(FP),D
J	40(D),$0;V	a2;U	a3;ah:X$8,S;A(S)(D*1),S;J	S,O;Aa	R15B;Q	R15B,W;Z	ai;K	S,S;V	ah;ai:K	W,W;V	a6;U	a4;aj:X$4,S;AD	W;ak:A	S,H;A(H)(D*1),H;J	H,O;Aa	SIB;Q	SIB,H;Z	al;K	W,W;V	aj;A	H,W;U	ai;al:A	H,W;U	ai

TEXT ·Fn5705(SB),$120-28
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
A	80(F),G;A	G,84a;X$-16,G;A	G,68a;A	G,80(F);B F,(d);T ·gcasmFwdFn11440(SB);L 8a,F
B	m+0(FP),G
J	40(G),$0;V	a6;A	F,80a;A	F,N;Y	P,P;A	P,H;B	G,F;A$64,G;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn13253(SB)
B	m+0(FP),F
J	40(F),$0;V	a6;B	32(F),D
A	l0+8(FP),M
A	M,R;Q(R)(D*1),E
A	l1+12(FP),I
J	I,$1;V	a0;Q	R10B,O;J	O,$47;Z	a2;a0:K	I,I;V	a1
A	l2+16(FP),O
A	I,S;U	a4;a1:
A	l2+16(FP),O
U	a3;a2:
A	l2+16(FP),O
C	24(O),S;A(S)(D*1),S;K	S,S;Z	a5;a3:Q	R10B,E;J	E,$47;Aa	R10B;Q	R10B,E;A	I,S;n	E,I;J	I,$5;AF	a4;C(M)(E*1),W;A	W,W;A(W)(D*1),W;C(E)(M*1),G;C	4(G),G;A	G,G;Q(G)(D*1),G;Y$1634234414,W;Y$114,G;AA	W,G;K	G,G;V	a4;J	I,$5;Z	a5;C(E)(M*1),E;C	5(E),E;A	E,E;Q(E)(D*1),E;J	E,$92;Z	a5;J	E,$47;Z	a5;a4:C	20(O),E;A(E)(D*1),E;K	E,E;Z	a8;B	R,104a;C	16(O),I;A(I)(D*1),I;A	S,O;BE	S;A	S,96a;X$24,I;q$5,E;U	al;a5:A$23295852,N;A	80a,G;Y	P,P;A$8685424,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn11205(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;Z	a7;a6:Y	F,F
A F,r0+24(FP)
r
a7:A	84a,G;A	G,80(D)
A F,r0+24(FP)
r
a8:A	80a,G;C	20(G),M;C	32(G),R;A	R,R;C	8(G),E;A(E)(D*1),E;k$4,E;A(D)(M*1),M;A(D)(R*1),R;K	E,E;V	a9;J	R,M;AH	af;C	16(G),I;A	R,O;q$5,O;X(D)(I*1),O;C	8(O),I;U	aj;a9:J	R,M;AH	aa;C	16(G),I;A	R,O;q$4,O;X(D)(I*1),O;C	8(O),I;U	ae;aa:A$3,D;ab:J	D,$3;Z	ac;A	G,N;A$309,G;A$4305,P;Y	H,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn13340(SB)
B	m+0(FP),F
J	40(F),$0;V	a6;A$23295852,N;A	80a,G;Y	P,P;A$8685424,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn11205(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a6;U	a7;ac:A$23295852,N;Y	P,P;A$8685424,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn11205(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a6;U	a7;ad:X$16,I;ae:A	I,O;Q(O)(D*1),O;K	O,O;V	af;t	R;J	M,R;V	ad;A$3,D;U	ab;af:J	R,M;A$2,I;A$3,O;Al	O,I;K	E,E;Z	ag;A	I,D;U	ab;ag:J	R,M;AF	ah;A	I,D;U	ab;ah:C	16(G),M;q$5,R;X(D)(M*1),R;C	24(R),M;A(D)(M*1),M;K	M,M;A$2,D;A$1,M;y	M,D;U	ab;ai:X$32,I;aj:A	I,O;Q(O)(D*1),O;K	O,O;V	af;t	R;J	M,R;V	ai;A$3,D;U	ab;ak:X$-32,E;X$32,I;al:C-16(I),W;A	W,W;Q(W)(D*1),W;K	W,W;Z	b1;A	I,W;A(W)(D*1),N;C	16(N),W;A(D)(W*1),P;J	O,P;AF	an;K	P,P;Z	b1;J	O,P;AK	b1;C	20(N),W;A	W,W;Q(D)(W*1),W;K	W,W;V	am;A	M,G;Y	W,W;U	b5;am:C	21(N),G;C-1(O),H;U	b3;an:A	I,64a;A	P,72a;A	E,92a;Q(D)(R*1),W;C	20(N),G;J	W,$47;V	as;A	N,60a;A	G,W;Q(D)(W*1),W;J	W,$47;Aa	R15B;Q	R15B,W;A	P,H;n	W,H;J	H,$5;AF	aq;C(W)(N*1),S;C	20(S),S;A	S,S;A(S)(D*1),S;C(W)(N*1),M;C	24(M),M;A	M,M;Q(M)(D*1),M;Y$1634234414,S;Y$114,M;AA	S,M;K	M,M;V	aq;J	H,$5;V	ao
A	l0+8(FP),M
A	96a,S;U	b1;ao:C(W)(N*1),M;C	25(M),M;A	M,M;Q(M)(D*1),M;J	M,$47;V	ap
A	l0+8(FP),M
A	96a,S;U	b1;ap:J	M,$92;V	aq
A	l0+8(FP),M
A	96a,S;U	b1;aq:A	G,76a;A	G,N;A$47,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn37982(SB);L 24a,F
B	m+0(FP),D
B	32(D),H;K	F,F;Z	ar;A	60a,M;n	M,F;C-20(F),M
A	l1+12(FP),E
A	M,P;A	76a,F;A	96a,M;U	az;ar:A	76a,F;A	72a,P;U	b0;as:K	O,O;V	at;Y	G,G;U	ax;at:A	M,H;A	O,W;U	av;au:AD	O;t	G;t	M;A	72a,P;av:A	G,F;Q(F)(D*1),F;A	M,P;Q(P)(D*1),P;J	P,F;V	aw;J	O,$1;V	au
B	m+0(FP),F
A	72a,P;A	H,M;A	W,O;Y	G,G;U	ax;aw:n	P,F;A	72a,P;A	H,M;A	W,O;A	F,G
B	m+0(FP),F
ax:K	G,G;V	b1;C(O)(N*1),W;C	20(W),W;A	W,W;Q(W)(D*1),W;C(O)(N*1),G;J	W,$47;V	b1;A	G,100a;C(O)(N*1),N;C	21(N),N;A	N,56a;X	S,P;A	P,88a;A$47,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn37982(SB);L 24a,F
B	m+0(FP),D
B	32(D),H;K	F,F;V	ay;A	96a,M
A	l1+12(FP),E
A	88a,P;A	56a,F;U	az;ay:A	96a,M;A	100a,R;X	M,R
A	l1+12(FP),E
C(R)(E*1),R;C	21(R),R;BE	R;C(R)(F*1),P;A	56a,F;az:K	P,P;V	b0;B	D,F
A	l0+8(FP),M
B	104a,R;A	92a,E;A	64a,I
A	l1+12(FP),O
A	96a,S;B	H,D;U	b1;b0:A	84a,M;X$-8,M;A$1,(H)(M*1);A	80a,N;A	F,G;A	68a,H;B	D,F;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn13293(SB);L 24a,F
B	m+0(FP),F
J	40(F),$0;V	a6;B	32(F),D
A	l0+8(FP),M
B	104a,R;A	92a,E;A	64a,I
A	l1+12(FP),O
A	96a,S;b1:J	E,$32;V	ak;U	a8;b2:t	G;AD	H;A	S,W;A	96a,S;b3:A	M,S;Q(S)(D*1),S;J	W,S;V	b4;K	S,S;Z	b4;K	H,H;Z	b4;A	G,S;Q(S)(D*1),S;t	M;K	S,S;V	b2;Y	W,W;b4:
A	l0+8(FP),G
A	96a,S;b5:A	M,M;Q(M)(D*1),M;n	M,W;K	W,W;V	b6;A	G,M;U	b1;b6:A	G,M;U	an

TEXT ·Fn5895(SB),$120-20
c
B m+0(FP),F
L l0+8(FP),N
B	32(F),G;A	80(F),D;A	D,64a;X$-64,D;A	D,80(F);A	N,D;B	D,96a;A(D)(G*1),G;A	G,60a;B F,(d);T ·gcasmFwdFn11450(SB);L 8a,F
B	m+0(FP),G
J	40(G),$0;V	a3;A	F,68a;B	32(G),D;B	D,104a;A	F,N;A$272,P;B	G,F;A	60a,G;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB);A	68a,N;C	268(N),D;B	104a,H;l(H)(D*1),M;k$65279,M;AZ	M,(H)(D*1);A	N,D;A(D)(H*1),M;C	4(M),R;Q(R)(H*1),R;AE$6,R;AF	a0;A	M,P;t(H)(P*1);a0:B	D,88a;C	12(N),P;A	P,84a;A(P)(H*1),M;K	M,M;Z	a1;C	16(N),D;A(H)(D*1),G
B	m+0(FP),F
A	M,N;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn11472(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	a3;B	32(D),G;A	84a,H;A	F,(G)(H*1);B	88a,D;A	68a,N;A	H,P;B	G,H;a1:C	236(N),G;A(G)(H*1),H;K	H,H;Z	a2;A	G,80a
B	m+0(FP),F
A	H,N;B F,(d);A N,8a;T ·gcasmFwdFn11471(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	a3;B	32(G),D;A	80a,H;A	F,(D)(H*1);A	68a,N;a2:X$240,N
B	m+0(FP),F
B F,(d);A N,8a;T ·gcasmFwdFn5838(SB)
B	m+0(FP),F
J	40(F),$0;V	a3;A	64a,N;X$-56,N;A	N,76a;A$128,G;A$4334,P;Y	H,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn13253(SB)
B	m+0(FP),F
J	40(F),$0;V	a3;A	60a,G;X$40,G;A	76a,N;A$4444,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn13322(SB)
B	m+0(FP),F
J	40(F),$0;V	a3;A	76a,N;A$4445,G;A	68a,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn13319(SB)
B	m+0(FP),F
J	40(F),$0;V	a3;B	32(F),D;A	64a,M;C-8(M),R;B(R)(D*1),R;A	68a,N;C	88(N),E;B	R,(D)(E*1);C-16(M),R;B(R)(D*1),R;C	80(N),E;B	R,(D)(E*1);C-24(M),R;B(R)(D*1),R;C	72(N),E;B	R,(D)(E*1);C-32(M),R;B(R)(D*1),R;C	64(N),E;B	R,(D)(E*1);C-40(M),R;B(R)(D*1),R;C	56(N),E;B	R,(D)(E*1);C-48(M),R;A	R,80a;B(R)(D*1),R;C	48(N),E;B	R,(D)(E*1);X$-56,M;A	M,72a;B(M)(D*1),M;C	40(N),R;B	M,(D)(R*1);X$152,N;A$4,G;Y	P,P;A	P,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn13253(SB)
B	m+0(FP),F
J	40(F),$0;V	a3;A	68a,N;X$96,N;A	N,56a;A$4,G;Y	P,P;A	P,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn13253(SB)
B	m+0(FP),F
J	40(F),$0;V	a3;A	60a,G;X$96,G;A	56a,N;Y	P,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn13322(SB)
B	m+0(FP),F
J	40(F),$0;V	a3;B	32(F),D;B	·_consts+248(SB),H;A(H)(D*1),H;K	H,H;Z	a4;B	·_consts+272(SB),M;A(M)(D*1),M;q$5,H;A	68a,R;B	88a,E;U	aa;a3:Y	F,F
A F,r0+16(FP)
r
a4:B	88a,H;A(H)(D*1),G;A	80a,H;A$13,(D)(H*1);A	72a,H;A	68a,M;A	M,(D)(H*1);A$27992512,N;A	76a,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn13284(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a3;K	F,F;V	a5;A$-1,F;U	a8;a5:B	32(D),M;B	·_consts+256(SB),R;B$0,(M)(R*1);B	·_consts+264(SB),R;A$0,(M)(R*1);A	68a,R;C	16(R),E;A(M)(E*1),P;K	P,P;Z	a6;A	84a,E;A(E)(M*1),G;A	80a,E;A$13,(M)(E*1);A	72a,E;A	R,(M)(E*1);B	D,F;A$27992576,N;A	76a,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn13291(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a3;B	32(D),H;K	F,F;Z	a7;A	68a,R;B	H,M;a6:B	96a,G;A	R,(M)(G*1);Y	F,F;U	a8;a7:B	88a,P;A(P)(H*1),G;B	D,F;A$27992512,N;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn13309(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	a3;A$-1,F;a8:A	64a,G;A	G,80(D)
A F,r0+16(FP)
r
a9:X$-32,H;X$32,M;aa:C	8(M),I;A	I,I;Q(I)(D*1),I;K	I,I;Z	ad;A	M,I;A(I)(D*1),I;A(D)(I*1),O;A(O)(D*1),O;A(E)(D*1),S;J	S,O;Z	ac;C	16(O),W;A(D)(W*1),W;C	16(S),G;A(D)(G*1),G;J	G,W;V	ad;K	W,W;V	ab;Y	G,G;U	ah;ab:X$20,O;X$20,S;U	af;ac:A	R,(D)(I*1);ad:J	H,$32;V	a9;U	a4;ae:AD	W;t	O;t	S;af:A	O,G;Q(G)(D*1),G;A	S,N;Q(N)(D*1),N;J	N,G;V	ag;J	W,$1;V	ae;Y	G,G;U	ah;ag:n	N,G;ah:K	G,G;V	ad;U	ac

TEXT ·Fn5943(SB),$136-16
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
B	32(F),D;A	80(F),H;A	H,88a;C-208(H),M;A	M,80(F);C	28(N),R;A(R)(D*1),R;J	R,$2;AH	ac
A	G,l1+12(FP)
A	M,84a;K	R,R;Z	a1;C	56(N),R;Q(R)(D*1),R;X$48,N;J	R,$4;V	a0;A	N,M;B(M)(D*1),M;C-176(H),R;B	M,(D)(R*1);U	a4;a0:J	R,$1;V	a2;a1:B F,(d);T ·gcasmFwdFn13254(SB);L 8a,F
B	m+0(FP),G
J	40(G),$0;V	ae;B	32(G),D
A	l1+12(FP),M
C	8(M),R;A	R,100a;A$775,(D)(R*1);A	M,E;B	E,112a;A	F,(D)(E*1);A$8913207,F;A$23311952,N;U	ah;a2:A	N,76a;C-176(H),G;A$1,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn11526(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	ae;K	F,F;V	a3;B	D,F;A$1,G;A$9,D;A	76a,N;U	ad;a3:B	32(D),H;A	88a,R;C-176(R),E;B(E)(H*1),M;B	D,F
A	l1+12(FP),G
B	H,D;A	R,H;a4:J	M,$16;AF	a5;B	·_consts+168(SB),N;A$28,(D)(N*1);A$-1,N;U	a7;a5:B	·_consts+280(SB),R;Q(D)(R*1),R;K	R,R;V	a6;B	M,104a;B	D,120a;A$28118064,N;A$255,G;A$256,P;B F,(d);A N,8a;A G,12a;A P,16a;T Hp6(SB);B	·_consts+312(SB),D;B	120a,H;B$1024,(H)(D*1);B	·_consts+320(SB),D;B$1024,(H)(D*1);B	·_consts+328(SB),D;B$8388608,(H)(D*1);B	·_consts+336(SB),D;B$8388608,(H)(D*1);B	·_consts+280(SB),D;u$1,(H)(D*1)
B	m+0(FP),F
A	l1+12(FP),G
B	H,D;A	88a,H;B	104a,M;a6:C-96(H),N;q$4,M;B	·_consts+288(SB),P;X	M,P;B(D)(P*1),P;C-88(H),R;B	P,(D)(R*1);B	·_consts+296(SB),P;X	M,P;B(D)(P*1),P;A	N,N;B	P,(D)(N*1);Y	N,N;a7:K	N,N;AU	a8;X$8,G;A$2,(D)(G*1);B	·_consts+168(SB),G;A(D)(G*1),G;B	·_consts+304(SB),N;A	G,(D)(N*1);U	af;a8:B F,(d);T ·gcasmFwdFn13254(SB);L 8a,F
B	m+0(FP),G
J	40(G),$0;V	ae;B	32(G),D
A	l1+12(FP),H
C	8(H),P;A$775,(D)(P*1);A	H,H;A	F,(D)(H*1);A	F,N;B	G,F;B F,(d);A N,8a;T ·gcasmFwdFn13263(SB)
B	m+0(FP),F
J	40(F),$0;V	ae;B	32(F),D;A	88a,H;C-96(H),M;B(M)(D*1),G;j	G,$-1;V	a9
A	l1+12(FP),N
A$9035553,G;A$9,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn11572(SB)
B	m+0(FP),F
J	40(F),$0;V	ae;B	32(F),D;U	aa;a9:
A	l1+12(FP),N
B F,(d);A N,8a;B G,16a;T ·gcasmFwdFn11565(SB)
B	m+0(FP),F
J	40(F),$0;V	ae;B	32(F),D;aa:A	88a,H;C-88(H),M;B(D)(M*1),G;j	G,$-1;V	ab
A	l1+12(FP),N
A$9035553,G;A$9,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn11572(SB)
B	m+0(FP),D
J	40(D),$0;V	ae;B	D,F;A	88a,H;U	af;ab:
A	l1+12(FP),N
B F,(d);A N,8a;B G,16a;T ·gcasmFwdFn11565(SB)
B	m+0(FP),D
J	40(D),$0;V	ae;B	D,F;A	88a,H;U	af;ac:Y	N,N;A$1,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn11502(SB)
B	m+0(FP),F
J	40(F),$0;V	ae;Y	G,G;A$1,D;Y	N,N;ad:Y	P,P;A	G,H;A	N,M;A	D,N;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn11503(SB)
B	m+0(FP),D
J	40(D),$0;V	ae;B	D,F;A	88a,H;U	af;ae:
r
af:A	H,80(F)
r
ag:C	8(M),N;B	F,G;A	R,F;ah:A	F,72a;A	N,80a;A	88a,N;C-192(N),M;A	F,(D)(M*1);C-96(N),D;A	D,96a;C-192(N),H;B	G,F;A	D,N;A$80,G;A$8618865,P;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn11088(SB);L 24a,F
B	m+0(FP),F
J	40(F),$0;V	ae;B	32(F),D;A	84a,H;A	H,M;A	72a,R;A	R,(D)(M*1);A	88a,N;X$-176,N;A	N,92a;A$80,G;A$8611532,P;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn11088(SB);L 24a,F
B	m+0(FP),F
J	40(F),$0;V	ae;B	32(F),D;A	80a,H;A	H,M;A(M)(D*1),M;J	M,$16;AF	ai;B	·_consts+168(SB),G;A$28,(D)(G*1);A	88a,G;A$-1,N;U	ak;ai:B	·_consts+280(SB),R;Q(D)(R*1),R;K	R,R;V	aj;B	D,120a;A	M,68a;A$28118064,N;A$255,G;A$256,P;B F,(d);A N,8a;A G,12a;A P,16a;T Hp6(SB);B	·_consts+312(SB),D;B	120a,H;B$1024,(H)(D*1);B	·_consts+320(SB),D;B$1024,(H)(D*1);B	·_consts+328(SB),D;B$8388608,(H)(D*1);B	·_consts+336(SB),D;B$8388608,(H)(D*1);B	·_consts+280(SB),D;u$1,(H)(D*1)
B	m+0(FP),F
B	H,D;A	80a,H;A	68a,M;aj:A	88a,G;C-16(G),P;q$4,M;B	·_consts+288(SB),R;X	M,R;B(D)(R*1),R;C-8(G),E;B	R,(D)(E*1);B	·_consts+296(SB),R;X	R,M;B(D)(M*1),M;A	P,P;B	M,(D)(P*1);Y	N,N;ak:K	N,N;AP	ap;A	92a,N;B F,(d);A N,8a;T ·gcasmFwdFn37997(SB);L 16a,F;A	88a,G;C-16(G),D
B	m+0(FP),H
f	32(H),D;B(D),D;j	D,$-1;V	al
A	l1+12(FP),N
A	92a,G;A	F,P;A$9,M;B	H,F;A$9035553,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn11556(SB)
B	m+0(FP),F
J	40(F),$0;Z	am;U	ae;al:
A	l1+12(FP),N
A	92a,G;A	F,P;B	H,F;B	D,H;B F,(d);A N,8a;A G,12a;A P,16a;B H,24a;T ·gcasmFwdFn11550(SB)
B	m+0(FP),F
J	40(F),$0;V	ae;am:A	96a,N;B F,(d);A N,8a;T ·gcasmFwdFn37997(SB);L 16a,F;A	88a,G;C-8(G),D
B	m+0(FP),H
f	32(H),D;B(D),D;j	D,$-1;Z	an
A	l1+12(FP),N
A	96a,G;A	F,P;B	H,F;B	D,H;B F,(d);A N,8a;A G,12a;A P,16a;B H,24a;T ·gcasmFwdFn11550(SB)
B	m+0(FP),F
J	40(F),$0;V	ae;B	32(F),D;U	ao;an:
A	l1+12(FP),N
A	96a,G;A	F,P;A$9,M;B	H,F;A$9035553,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn11556(SB)
B	m+0(FP),F
J	40(F),$0;V	ae;B	32(F),D;ao:A	80a,M;C	12(M),R;A	R,R;A(D)(R*1),R;K	R,R;V	ag;A	88a,H;U	af;ap:B	·_consts+168(SB),G;A(D)(G*1),G;B	·_consts+304(SB),H;A	G,(D)(H*1);B	112a,G;A(G)(D*1),N;B F,(d);A N,8a;T ·gcasmFwdFn13315(SB)
B	m+0(FP),G
J	40(G),$0;V	ae;B	32(G),D;A	100a,N;A$2,(D)(N*1);B	G,F;A	88a,H;U	af

TEXT ·Fn6075(SB),$128-16
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
B	32(F),D;A	80(F),H;A	H,76a;C-16(H),M;A	M,80(F);C-8(H),R;A$0,(D)(R*1);A	M,R;B$0,(D)(R*1);C	24(N),E;Q(E)(D*1),I;J	I,$8;V	ab;C	16(N),I;A(I)(D*1),O;X$-8,O;A	O,O;A(O)(D*1),O;K	O,O;Z	ab
A	N,l0+8(FP)
A	M,68a;B	R,104a;A	E,100a;A	I,96a;A	O,72a;A	O,N;B F,(d);A N,8a;T ·gcasmFwdFn6590(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	ae;K	F,F;AP	aa;A	72a,D;C	148(D),M;B	32(G),R;Q(M)(R*1),R;AE$1,R;AH	a0;B	G,F;Y	N,N;A$1,G;A$9601635,P;A	N,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn10898(SB)
B	m+0(FP),D
J	40(D),$0;V	ae;B	32(D),F
A	l1+12(FP),G
X$8,G;A$2,(F)(G*1);U	ad;a0:A	M,92a;B	G,F;A	68a,N;Y	G,G;A$9194817,P;A$5,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn6483(SB)
B	m+0(FP),F
J	40(F),$0;V	ae;B	32(F),D;A	76a,H;C-12(H),M;A	92a,R;Q(R)(D*1),E;A(M)(D*1),P;B	104a,M;A(M)(D*1),G;A	G,60a;AE$1,E;AH	a4;A	P,64a;A	72a,N;C	164(N),M;A	M,88a;A(M)(D*1),E;K	E,E;Z	a1;C	172(N),I;A(I)(D*1),I;C	168(N),O;A(O)(D*1),O;n	O,I;J	P,I;AF	a2;a1:X$164,N;A	P,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn13748(SB)
B	m+0(FP),F
J	40(F),$0;V	ae;B	32(F),D;A	72a,H;C	168(H),M;A	88a,R;A(R)(D*1),E;A(M)(D*1),O;A	60a,G;A	H,N;A	76a,H;A	64a,P;A	92a,R;a2:K	P,P;Z	a3;A	O,56a;B	D,112a;C(O)(E*1),N;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB)
B	m+0(FP),F
A	60a,G;B	112a,D;A	72a,N;A	76a,H;A	64a,P;A	92a,R;A	56a,O;a3:C	168(N),M;X	O,P;A	P,(D)(M*1);U	a5;a4:A	72a,N;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn6489(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	ae;K	F,F;AP	a9;B	D,F;A	60a,G;a5:A	G,N;B F,(d);A N,8a;T ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;V	ae;A	76a,G;X$-4,G;A	72a,N;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn6501(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	ae;B	32(D),H;K	F,F;Z	a8;A	76a,G;C-4(G),P;A(H)(P*1),P;J	P,$6;V	a7;A	F,P;Q(P)(H*1),P;K	P,P;Z	a6;C	1(F),M;A$9194816,N;A$5,R;U	al;a6:A$9194816,N;Y	P,P;U	ai;a7:A	F,N;B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;V	ae;B	32(F),H;U	af;a8:B	D,F;U	af;a9:B	D,F;A	60a,N;B F,(d);A N,8a;T ·gcasmFwdFn11415(SB)
B	m+0(FP),G
J	40(G),$0;V	ae;B	32(G),F
A	l1+12(FP),D
X$8,D;A$2,(F)(D*1);B	G,D;U	ad;aa:B	G,F;A	72a,N;B F,(d);A N,8a;T ·gcasmFwdFn6055(SB)
B	m+0(FP),G
J	40(G),$0;V	ae;B	32(G),F;U	ac;ab:B	·_consts+344(SB),H;A(D)(H*1),N;A$8421528,G;Y	P,P;B F,(d);A N,8a;A G,12a;B P,16a;T ·gcasmFwdFn11970(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	ae;B	32(D),F;B	D,G;ac:
A	l1+12(FP),D
X$8,D;A$2,(F)(D*1);B	G,D;ad:A	76a,F;A	F,80(D)
r
ae:
r
af:A	92a,D;l(H)(D*1),D;K	D,D;V	ag
A	l1+12(FP),G
X$8,G;A$2,(H)(G*1);B	F,D;U	ad;ag:B	·_consts+344(SB),D;A(H)(D*1),N;A$9601454,G;Y	P,P;B F,(d);A N,8a;A G,12a;B P,16a;T ·gcasmFwdFn11970(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	ae;B	32(D),F;A	100a,G;Q(G)(F*1),N;A	96a,H;A(F)(H*1),H;J	N,$10;Z	ah
A	l0+8(FP),N
X$20,N;A(N)(F*1),N;A(G)(F*1),G
A	l1+12(FP),P
C	8(P),M;A	G,(F)(M*1);C	4(P),M;A	N,(F)(M*1);A	P,N;A	H,(F)(N*1);K$65280,G;Z	ad;A	H,G;t(F)(G*1);U	ad;ah:C	8(H),G;A(G)(F*1),G;C	12(H),N;A(N)(F*1),N;X$16,H;A(H)(F*1),H
A	l1+12(FP),P
C	8(P),M;A	H,(F)(M*1);C	4(P),M;A	N,(F)(M*1);A	P,N;A	G,(F)(N*1);K$65280,H;Z	ad;A	G,G;t(F)(G*1);U	ad;ai:A	P,80a;A	N,G;Q(G)(H*1),G;A	G,84a;A	F,N;B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;V	ae;A	80a,D;A	84a,H;J	D,H;Z	aj;B	32(F),H;U	af;aj:A	72a,N;B F,(d);A N,8a;T ·gcasmFwdFn6591(SB)
B	m+0(FP),G
J	40(G),$0;V	ae;B	32(G),F;A	92a,N;AZ$0,(F)(N*1);A	72a,N;C	88(N),H;A$1,(F)(H*1);C	128(N),H;B$0,(F)(H*1);X$93,N;u$0,(F)(N*1)
A	l1+12(FP),N
X$8,N;A$3,(F)(N*1);B	G,D;U	ad;ak:t	M;AD	R;A	E,N;al:A	N,E;Q(E)(H*1),E;J	P,E;V	ao;K	E,E;Z	an;K	R,R;Z	am;A	M,P;Q(P)(H*1),P;C	1(N),E;K	P,P;V	ak;Y	P,P;U	ap;am:A	N,E;U	ap;an:A	N,E;U	ap;ao:A	N,E;ap:A	E,N;U	ai

TEXT ·Fn6623(SB),$168-36
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
B l3+24(FP),H
A	80(F),D;C-16(D),H;C	16(G),P;f	32(F),P;A	H,80(F);A(P),P;K	P,P;V	a0;A$-1,G;U	a4;a0:
B	F,m+0(FP)
A	N,l0+8(FP)
A	G,l1+12(FP)
A	D,128a;A	H,116a;A	P,100a;A$8829071,N;A$27,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn13411(SB);B 16a,F
B	m+0(FP),D
J	40(D),$0;V	a3;AN	F,F;V	a2;B	32(D),M
A	l1+12(FP),R
X$20,R;A	R,84a;A	R,E
A	l0+8(FP),I
A	I,I;A(I)(M*1),I;A	I,O;B	O,144a;A(O)(M*1),S;A(E)(M*1),F;K	S,S;V	a1;B	M,152a;A	F,124a;A	I,88a;A	S,80a;T Hp0(SB);A	80a,F;K	F,F;A	124a,F
B	m+0(FP),D
B	152a,M;A	84a,R;A	88a,I;B	144a,O;A	80a,S;a1:Z	ao;B	D,G;Y	D,D;DIVL	S;A	D,132a;Y	F,F;U	a6;a2:B	D,F;A	128a,D;Y	G,G;U	a4;a3:Y	F,F
A F,r0+32(FP)
r
a4:A	D,80(F);A	G,F
A F,r0+32(FP)
r
a5:A	I,F;A	E,I;a6:C	8(I),E;A(E)(M*1),E;J	D,F;AF	a7;C	4(E),I;A(M)(I*1),I;X	F,I;J	D,I;AH	a7;A	E,76a;A	F,96a;A	E,D;B	D,136a;A(M)(D*1),N;B	G,F;B F,(d);A N,8a;T ·gcasmFwdFn6590(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	a3;B	32(G),D;K	F,F;Z	a8;B	144a,R;A(D)(R*1),S;A	96a,F;A	84a,R;A	76a,E;B	144a,O;B	D,M;A	132a,D;a7:C	4(E),I;A(M)(I*1),I;X	F,I;J	S,I;AK	a5;U	am;a8:B	136a,M;A(D)(M*1),M;K	M,M;Z	am;A	M,108a;C	136(M),H;A(H)(D*1),H;K	H,H;V	a9;A$17,D;A$23338592,H;U	aa;a9:C	16(H),P;A(P)(D*1),D;X$20,H;aa:A	D,104a;A	H,72a;A	100a,H;C(D)(H*1),N;C	28(N),N;k$-8,N;B	G,F;B F,(d);A N,8a;T ·gcasmFwdFn11462(SB);L 16a,F;A	104a,P;A	100a,G;C(G)(P*1),D
B	m+0(FP),H
J	40(H),$0;V	a3;A	F,112a;B	32(H),M;C	16(F),R;A	D,(M)(R*1);C	8(F),D;B$0,(M)(D*1);A	F,D;B	D,144a;B$94489280513,R;B	R,(M)(D*1);K	P,P;Z	ab;C	20(F),N;B	H,F;A	72a,G;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB);A	112a,F;A	100a,G
B	m+0(FP),H
A	104a,P;ab:C(P)(F*1),N;C	20(N),N;B	H,F;A	G,P;A	84a,G;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB)
B	m+0(FP),F
A$8929809,N;A$22,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn13411(SB);B 16a,F
B	m+0(FP),D
J	40(D),$0;V	a3;A$2147483648,E;j	F,E;AU	ad;AN	F,F;AW	ac;B	32(D),E;U	ae;ac:B	D,F;Y	N,N;A$8,G;A$8599835,P;A	N,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn10898(SB)
B	m+0(FP),F
J	40(F),$0;V	a3;B	32(F),E;B	F,D;A$1440,F;U	ae;ad:B	D,F;Y	N,N;A$8,G;A$9467125,P;A	N,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn10898(SB)
B	m+0(FP),F
J	40(F),$0;V	a3;B	32(F),E;B	F,D;A$2147483647,F;ae:A	128a,P;C-12(P),I;A	F,(E)(I*1);A	116a,R;A	R,I;A	112a,O;A	O,(E)(I*1);X$-4,P;B	D,F;A	108a,N;Y	G,G;A$9295743,H;A$9090595,M;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;A R,28a;T ·gcasmFwdFn6514(SB);L 32a,F
B	m+0(FP),D
J	40(D),$0;V	a3;B	32(D),H;A	112a,N;C	4(N),M;A(M)(H*1),M;AE$6,M;AF	ag;B	144a,R;A(R)(H*1),E;C-1(E),I;A	I,(H)(R*1);J	E,$1;V	ag;A	F,120a;AE$7,M;AH	af;B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),H;A	120a,F
B	m+0(FP),D
U	ag;af:B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;V	a3;B	32(F),H;A	120a,F
B	m+0(FP),D
ag:A	128a,M;X$-4,M;A	M,132a;A(M)(H*1),G;A	108a,N;A	F,P;B	D,F;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn6489(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a3;K	F,F;AP	ah;A	128a,G;X$-8,G;B	D,F;A	108a,N;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn6501(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	a3;K	F,F;V	ai;ah:B	D,F;Y	N,N;A$2,G;A$8653997,P;A	N,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn10898(SB)
B	m+0(FP),F
J	40(F),$0;V	a3;B	32(F),G;A	132a,D;A(D)(G*1),N;B F,(d);A N,8a;T ·gcasmFwdFn11415(SB)
B	m+0(FP),G
J	40(G),$0;V	a3;U	an;ai:A	F,92a;B	32(D),G;A	132a,H;A(H)(G*1),N;B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;V	a3;B	32(F),G;A	128a,D;C-8(D),H;A(G)(H*1),H;J	H,$2;Z	aj;A	92a,N;U	ak;aj:A	92a,N;A	N,H;Q(G)(H*1),G;J	G,$58;Z	al;ak:B F,(d);A N,8a;T ·gcasmFwdFn11415(SB)
B	m+0(FP),G
J	40(G),$0;V	a3;U	an;al:B F,(d);A N,8a;T ·gcasmFwdFn11415(SB)
B	m+0(FP),G
J	40(G),$0;V	a3;B	G,F;A	128a,D;Y	G,G;U	a4;am:B	G,F;Y	N,N;A$2,G;A$8953885,P;A	N,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn10898(SB)
B	m+0(FP),D
J	40(D),$0;V	a3;B	D,G;an:B	G,F;A	128a,D;A$-1,G;U	a4;ao:T	Tdiv(SB);Af	F,F

TEXT ·Fn7477(SB),$120-16
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
A	80(F),P;A	96(F),D;A	P,H;n	D,H;J	H,$65536;AU	a0;T Hp44(SB);U	au;a0:
B	F,m+0(FP)
A	N,l0+8(FP)
A	P,80a;B	32(F),D;C-64(P),H;A	H,80(F);C-8(P),M;A	M,100a;A$0,(D)(M*1);C-12(P),M;A	M,96a;A$0,(D)(M*1);C-20(P),M;A$0,(D)(M*1);C-24(P),M;A	M,92a;A$0,(D)(M*1);C-28(P),M;A	M,88a;A$0,(D)(M*1);C	28(N),M;A(M)(D*1),N;C-48(P),M;A	M,M;C-12(P),R;A	R,(D)(M*1);C-44(P),M;A	M,M;C-24(P),R;A	R,(D)(M*1);A	H,M;C-4(P),R;A	R,(D)(M*1);C-60(P),M;C-16(P),R;A	R,(D)(M*1);C-56(P),M;C-8(P),R;A	R,(D)(M*1);C-52(P),M;C-20(P),R;A	R,(D)(M*1);A$9599862,G;A	H,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn11538(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	al;J	F,$-1;Z	an;B	32(D),M;A	80a,G;C-16(G),R;A(R)(M*1),R;K	R,R;Z	ak
A	l0+8(FP),R
X$16,R;A(R)(M*1),N;A	N,60a;C-72(N),R;A	R,68a;A	R,E;B	E,104a;A(E)(M*1),I;K	I,I;Z	a1;A	I,I;A(I)(M*1),I;K	I,I;V	a2;a1:B	D,F;Y	N,N;A$9022258,G;A	N,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn13876(SB)
B	m+0(FP),F
J	40(F),$0;V	al;B	32(F),M;A	80a,G;B	F,D;A	60a,N;A	68a,R;B	104a,E;Y	I,I;a2:C-44(N),O;A	O,O;A(O)(M*1),O;K	O,O;Z	a5;A(M)(E*1),H;K	H,H;Z	a4;A	H,H;A(H)(M*1),H;K	H,H;Z	a4;J	O,$3;AK	a3;B	·_consts+352(SB),E;X	O,E;Q(M)(E*1),E;X	H,E;A	E,E;A(E)(M*1),H;a3:B	D,F;A	R,N;A	H,G;Y	P,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn7461(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	al;B	32(D),M;A	80a,G;A	F,I;U	a5;a4:B	D,F;Y	N,N;A$9022258,G;A	N,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn13876(SB)
B	m+0(FP),F
J	40(F),$0;V	al;B	F,D;U	aj;a5:K	I,I;Z	aj;C	4(I),R;A(M)(R*1),R;J	R,$1;Z	a6;C	20(I),R;A(M)(R*1),R;K	R,R;Z	aj;A	R,I;a6:A	I,76a;C-4(G),H;A	H,84a;A(M)(H*1),N;X$-28,G;B	D,F;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn15347(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	al;A	F,64a;B	32(D),M;K	F,F;V	aa;A	92a,R;A(R)(M*1),R;K	R,R;V	a7;A	84a,H;A(H)(M*1),H;U	ab;a7:A	88a,R;A(R)(M*1),N;K	N,N;Z	a8;B	·_consts(SB),H;f	M,H;L(H),H;B	64(D),P;j	P,H;AC	at;B	56(D),P;z$4,H;B(H)(P*1),F;B	8(H)(P*1),H;B	Ty0(SB),P;j	F,P;V	as;B(H),G;B	D,F;B	H,D;g$-32;T	G;g$32
B	m+0(FP),F
J	40(F),$0;V	al;U	a9;a8:B	D,F;a9:Y	N,N;A$2,G;A$8994333,P;A	N,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn10898(SB)
B	m+0(FP),D
J	40(D),$0;V	al;U	an;aa:A	F,H;ab:A	H,72a;A	96a,R;A(R)(M*1),P;B	D,F;A	76a,N;A	H,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn15437(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	al;B	32(D),M;K	F,F;Z	ac;C	4(F),R;A(R)(M*1),R;J	R,$16;V	af;ac:A	96a,R;A(R)(M*1),G;K	G,G;V	ad;Y	F,F;U	ae;ad:B	D,F;A	76a,N;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn15434(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	al;B	32(D),M;K	F,F;V	ae;A	96a,H;A(H)(M*1),G;A	88a,H;A(H)(M*1),P;B	D,F;A	76a,N;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn15353(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	al;B	32(D),M;ae:A	100a,R;A(M)(R*1),H;A	76a,N;A	F,G;A	72a,P;B	D,F;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn15374(SB);L 24a,F
B	m+0(FP),F
J	40(F),$0;V	al;B	32(F),H;A	64a,P;K	P,P;U	ag;af:B	D,F;Y	N,N;A$2,G;A$8532496,P;A	N,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn10898(SB)
B	m+0(FP),F
J	40(F),$0;V	al;B	32(F),H;A	64a,P;K	P,P;ag:Z	ah;B	·_consts(SB),P;f	P,H;L(H),H;B	64(F),P;j	P,H;AC	ar;B	56(F),P;z$4,H;B(H)(P*1),M;B	8(H)(P*1),D;B	Ty0(SB),N;j	M,N;V	aq;B(D),G;A	72a,N;g$-32;T	G;g$32
B	m+0(FP),F
J	40(F),$0;V	al;B	32(F),H;ah:A	88a,P;A(H)(P*1),N;K	N,N;V	ai;B	F,D;U	an;ai:B	·_consts(SB),P;f	P,H;L(H),H;B	64(F),P;j	P,H;AC	ap;B	56(F),P;z$4,H;B(H)(P*1),M;B	8(H)(P*1),D;B	Ty0(SB),H;j	M,H;V	ao;B(D),G;g$-32;T	G;g$32
B	m+0(FP),G
J	40(G),$0;V	al;B	G,D;U	an;aj:B	D,F;Y	N,N;A$2,G;A$8493016,P;A	N,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn10898(SB)
B	m+0(FP),D
J	40(D),$0;V	al;U	an;ak:B	D,F;A$1,N;B F,(d);A N,8a;T ·gcasmFwdFn11516(SB)
B	m+0(FP),G
J	40(G),$0;Z	am;al:
r
am:B	G,D;an:A	80a,F;A	F,80(D)
r
ao:B	M,F;B	H,N;B	Ty1(SB),G;T	Tsig(SB);ap:T	Tbnd(SB);aq:B	M,F;B	Ty1(SB),G;T	Tsig(SB);ar:T	Tbnd(SB);as:B	P,N;B	Ty1(SB),G;T	Tsig(SB);at:T	Tbnd(SB);au:U	au

TEXT ·Fn756(SB),$160-16
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
B	32(F),D;A	80(F),P;A	P,72a;C-96(P),H;A	H,96a;A	H,80(F);C-32(P),H;A	H,116a;A$0,(D)(H*1);C	16(N),H;A	H,112a;C	28(N),M;A(M)(D*1),N;C-48(P),M;C-28(P),R;X$-48,P;A(H)(D*1),H;A	H,84a;A	R,(D)(M*1);A$9223099,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn11538(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a9;J	F,$-1;V	a0;A	72a,M;U	ab;a0:B	32(D),R;A	84a,E;C-72(E),I;A	I,O;Q(O)(R*1),O;K	O,O;Z	a8;A	72a,M;C-28(M),O;A(O)(R*1),G;C	16(G),S;A(S)(R*1),S;K	S,S;V	a1
A	l1+12(FP),F
X$8,F;A$2,(R)(F*1);U	ab;a1:A	I,92a;A	O,108a
A	l0+8(FP),S
X$32,S;A(S)(R*1),S;K	S,S;Z	a2;C	12(S),W;A(W)(R*1),W;Q(W)(R*1),W;J	W,$1;Z	a2;A	S,S;A(S)(R*1),S;X$27,S;Q(S)(R*1),S;K	S,S;Z	a6;a2:B	·_consts+16(SB),H;A(H)(R*1),G;C-24(M),N;A	N,104a;B	D,F;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn11547(SB);L 16a,F
B	m+0(FP),F
J	40(F),$0;V	a9;B	32(F),D;A	72a,R;C-24(R),E;A(E)(D*1),H;A	H,80a;C-12(H),E;A	E,E;A	92a,I;A	I,(D)(E*1);A	112a,E;A(E)(D*1),E;t(D)(E*1);X$-16,H;A	H,88a;X$-4,R;A	H,(D)(R*1);A	84a,R;X$-68,R;A	R,R;B	R,144a;A(R)(D*1),N;A	108a,R;A(R)(D*1),G;C	16(G),R;A(R)(D*1),P;X$20,G;Y	M,M;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn22908(SB);L 32a,F
B	m+0(FP),D
J	40(D),$0;V	a9;B	32(D),H;K	F,F;Z	a3;A	F,76a;B	144a,G;A(G)(H*1),N;B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn22924(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	a9;B	32(G),D;A	72a,H;C-80(H),M;A	F,(D)(M*1);X$-80,H;B	G,F;A	92a,N;A	76a,G;A$8621706,P;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn743(SB)
B	m+0(FP),F
J	40(F),$0;V	a9;A	104a,N;B F,(d);A N,8a;T ·gcasmFwdFn13803(SB)
B	m+0(FP),G
J	40(G),$0;V	a9;B	32(G),F
A	l1+12(FP),D
X$8,D;A$2,(F)(D*1);B	G,D;A	72a,M;U	ab;a3:A	80a,P;X$-8,P;A	P,P;B	P,136a;u$1,(H)(P*1);B	·_consts+24(SB),P;A(P)(H*1),G;B	D,F
A	l1+12(FP),N
B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn11547(SB);L 16a,F
B	m+0(FP),F
J	40(F),$0;V	a9;B	32(F),G
A	l1+12(FP),D
A	D,D;A(D)(G*1),D;C-20(D),H;A	H,H;B	H,128a;A	88a,P;A	P,(G)(H*1);C-24(D),H;A	H,H;A	92a,M;A	M,(G)(H*1);X$-12,D;A	D,D;A$4294967295,H;B	H,(G)(D*1);A	P,D;B	D,120a;A(D)(G*1),N;B F,(d);A N,8a;T ·gcasmFwdFn22901(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	a9;k$-2,F;J	F,$100;Z	a5;B	32(G),D;B	·_consts+32(SB),H;A(H)(D*1),H;K	H,H;V	a4;B	144a,H;A(H)(D*1),N;B	G,F;B F,(d);A N,8a;T ·gcasmFwdFn23098(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	a9;A	F,100a;B	32(G),D;B	144a,H;A(H)(D*1),N;B	G,F;B F,(d);A N,8a;T ·gcasmFwdFn22924(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	a9;B	32(G),D;A	96a,H;A	H,M;A	F,(D)(M*1);B	G,F;A	92a,N;A	100a,G;A$8621674,P;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn743(SB)
B	m+0(FP),F
J	40(F),$0;V	a9;B	32(F),D;B	F,G;a4:B	120a,H;A(D)(H*1),N;B	G,F;B F,(d);A N,8a;T ·gcasmFwdFn22907(SB);L 16a,F
B	m+0(FP),F
J	40(F),$0;V	a9;B	32(F),G;B	136a,D;u$0,(G)(D*1)
A	l1+12(FP),N
B F,(d);A N,8a;T ·gcasmFwdFn13803(SB)
B	m+0(FP),G
J	40(G),$0;V	a9;B	32(G),F
A	l1+12(FP),D
X$8,D;A$2,(F)(D*1);B	G,D;A	72a,M;U	ab;a5:A	84a,N;X$-32,N;A	72a,D;X$-4,D;B	G,F;A	D,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn13516(SB)
B	m+0(FP),F
J	40(F),$0;V	a9;B	32(F),G;B	128a,D;A(D)(G*1),D;A(D)(G*1),N;B F,(d);A N,8a;T ·gcasmFwdFn22903(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	a9;B	G,D;A	72a,M;U	ab;a6:X$-68,E;A	E,E;A(R)(E*1),N;X$20,G;X$-32,M;B	D,F;Y	P,P;A	P,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn22904(SB);L 32a,F
B	m+0(FP),D
J	40(D),$0;V	a9;B	32(D),M;K	F,F;Z	a7;A	116a,R;A(R)(M*1),R;A	72a,H;C-64(H),E;A	R,(M)(E*1);X$-64,H;A	92a,N;A	F,G;A$8635152,P;B	D,F;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn743(SB)
B	m+0(FP),F
J	40(F),$0;V	a9;B	32(F),G;A	116a,D;A(D)(G*1),N;B F,(d);A N,8a;T ·gcasmFwdFn22860(SB)
B	m+0(FP),G
J	40(G),$0;V	a9;B	32(G),M;B	G,D;a7:
A	l1+12(FP),F
X$8,F;A$2,(M)(F*1);A	72a,M;U	ab;a8:B	D,F;Y	N,N;A$9048417,G;A	N,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn13876(SB)
B	m+0(FP),D
J	40(D),$0;Z	aa;a9:
r
aa:A	72a,M;ab:A	M,80(D)
r

TEXT ·Fn7578(SB),$184-28
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
B	32(F),G;A	80(F),D;A	D,112a;C-16(D),H;A	H,80(F);B	·_consts+360(SB),H;A(G)(H*1),H;K	H,H;Z	ag;X$60,H;A(H)(G*1),H;K	H,H;Z	ag;C	8(P),H;A(H)(G*1),M;K	M,M;Z	ag;C-8(D),R;A	R,148a;B$0,(G)(R*1);C	36(P),E;A(E)(G*1),E;K	E,E;Z	a0;X$8,E;A(G)(E*1),G;K	G,G;V	a1;a0:A	M,80a;A	M,N;B F,(d);A N,8a;T ·gcasmFwdFn37997(SB);L 16a,F
B	m+0(FP),G
A	F,H;A	80a,D;U	a5;a1:A	H,144a;A	G,76a;A	G,N;B F,(d);A N,8a;T ·gcasmFwdFn37997(SB);L 16a,F;A	F,104a;A	112a,N;X$-8,N;A	N,140a;A	F,G;Y	P,P
B	m+0(FP),F
B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn13743(SB);L 24a,F
B	m+0(FP),F
J	40(F),$0;V	aa;B	32(F),D;A	104a,G;K	G,G;Z	a2;B	D,160a;A	148a,H;A(H)(D*1),H;C	16(H),M;A(M)(D*1),D;C(D)(H*1),N;C	20(N),N;A	G,P;A	76a,G;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB)
B	m+0(FP),F
A	104a,G;B	160a,D;a2:A	148a,H;A(H)(D*1),M;C	16(M),R;A	G,(D)(R*1);C	1(G),R;A	112a,E;C-4(E),I;A	I,136a;A(I)(D*1),O;J	O,R;AK	a3;A	R,100a;A	140a,N;A	R,G;Y	P,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn13743(SB);L 24a,F
B	m+0(FP),F
J	40(F),$0;V	aa;B	32(F),D;A	148a,G;A(G)(D*1),M;A	104a,G;A	148a,H;A	100a,R;a3:C(M)(G*1),G;C	20(G),G;A	G,G;u$58,(D)(G*1);A(D)(H*1),G;A	G,128a;X$16,G;A	R,(D)(G*1);A	144a,G;A(D)(G*1),N;A	N,72a;B F,(d);A N,8a;T ·gcasmFwdFn37997(SB);L 16a,F
B	m+0(FP),G
B	32(G),D;A	104a,H;C(F)(H*1),H;C	1(H),H;A	136a,P;A(P)(D*1),P;J	P,H;AC	a4;A	128a,N;A	72a,P;U	a6;a4:A	72a,D;a5:A	H,68a;A	F,120a;A	D,124a;A	112a,N;X$-8,N;B	G,F;A	H,G;Y	P,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn13743(SB);L 24a,F
B	m+0(FP),F
J	40(F),$0;V	aa;B	32(F),D;A	148a,M;A(M)(D*1),G;A	120a,F;A	68a,H;A	G,N;A	124a,P
B	m+0(FP),G
a6:K	F,F;Z	a7;A	H,64a;B	D,168a;C	16(N),H;A(D)(H*1),D;C(N)(D*1),N;C	20(N),N;A	F,D;B	G,F;A	P,G;A	D,P;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB)
B	m+0(FP),G
B	168a,D;A	64a,H;a7:A	148a,M;A(D)(M*1),R;C(H)(R*1),E;C	20(E),E;A	E,E;u$0,(D)(E*1);X$16,R;A	H,(D)(R*1);B	·_consts+360(SB),H;A(D)(H*1),H;X$60,H;A(D)(M*1),N;A	N,108a;C	8(N),R;B(D)(R*1),E;A(D)(H*1),H;AN	E,E;V	a8;A	H,116a;A	R,144a;B	G,F;B F,(d);A N,8a;T ·gcasmFwdFn13772(SB);B 16a,F
B	m+0(FP),F
B	32(F),D;A	144a,G;B(D)(G*1),E;B	F,G;A	108a,N;A	116a,H;A	148a,M;a8:C	16(H),R;A(D)(R*1),R;X$12,H;A(H)(D*1),H;AA	E,H;C(R)(H*4),H;A	H,H;A(H)(D*1),H;J	H,$-1;Z	a9;C(R)(H*1),I;C	24(I),I;A	I,I;A(I)(D*1),I;X	R,H;J	I,N;Z	ao;A	R,60a;B	E,152a;U	ap;a9:Y	F,F;U	ab;aa:Y	F,F
A F,r0+24(FP)
r
ab:K	F,F;Z	ac;A	F,H;A(D)(H*1),H;X$28,H;A(D)(H*1),R;K	R,R;V	ak;ac:A(D)(M*1),N;K	N,N;V	ad;B	G,F;U	ag;ad:C	4(N),H;Q(D)(H*1),H;AE$6,H;AH	ae;B	G,F;U	ag;ae:A	N,H;A(D)(H*1),P;C-1(P),M;A	M,(D)(H*1);J	P,$1;Z	af;B	G,F;U	ag;af:B	G,F;B F,(d);A N,8a;T ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;V	aa;ag:B F,(d);T ·gcasmFwdFn15087(SB);L 8a,F
B	m+0(FP),G
J	40(G),$0;V	aa;A	F,84a;A	F,N;B	G,F
A	l2+16(FP),G
B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn15682(SB)
B	m+0(FP),F
J	40(F),$0;V	aa;A	84a,G;K	G,G;V	ah;Y	D,D;U	ai;ah:B	32(F),D;A	G,H;A(H)(D*1),D;ai:A	D,132a;A	D,N;B F,(d);A N,8a;T ·gcasmFwdFn37997(SB);L 16a,F;A	F,96a;C	28(F),N;k$-8,N
B	m+0(FP),F
B F,(d);A N,8a;T ·gcasmFwdFn11462(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	aa;B	32(G),D;C	16(F),H;A	96a,P;A	P,(D)(H*1);C	8(F),H;B$0,(D)(H*1);A	F,H;B$94489280513,M;B	M,(D)(H*1);K	P,P;Z	aj;A	F,92a;B	D,160a;C	20(F),N;B	G,F;A	132a,G;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB);A	92a,F
B	m+0(FP),G
B	160a,D;A	96a,P;aj:
A	l0+8(FP),H
C	8(H),M;A$262,(D)(M*1);A	H,H;A	F,(D)(H*1);C(F)(P*1),H;C	20(H),H;A	H,H;u$0,(D)(H*1);B	G,F;A	84a,N;B F,(d);A N,8a;T ·gcasmFwdFn15092(SB)
B	m+0(FP),G
J	40(G),$0;V	aa;B	G,D
A	l0+8(FP),F
U	an;ak:A(D)(M*1),N;K	N,N;Z	am;C	4(N),E;Q(D)(E*1),E;AE$6,E;AF	al;A	N,E;A(D)(E*1),I;C-1(I),O;A	O,(D)(E*1);J	I,$1;V	al;A	H,144a;B	G,F;B F,(d);A N,8a;T ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;V	aa;B	32(F),D;A	144a,H;A(H)(D*1),R;B	F,G;A	148a,M;al:A$0,(D)(M*1);am:A	112a,H;X$-4,H;A$0,(D)(H*1);B	G,F
A	l0+8(FP),N
A	R,G
A	l2+16(FP),P
B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn7529(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	aa;an:A	112a,G;A	G,80(D)
A F,r0+24(FP)
r
ao:A	H,F;U	ab;ap:C	16(H),O;B(D)(O*1),O;j	O,E;V	aq;K	I,I;Z	aq;C	16(I),O;A(D)(O*1),P;C	16(N),O;A(D)(O*1),O;J	O,P;V	aq;A	H,88a;C	20(I),D;C	20(N),H;B	G,F;A	D,N;A	H,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn37983(SB);L 24a,F
B	m+0(FP),D
B	32(D),H;K	F,F;Z	as;B	D,G;A	108a,N;A	148a,M;A	60a,R;B	152a,E;B	H,D;A	88a,H;aq:X$12,H;A(H)(D*1),H;J	H,$-1;Z	ar;C(H)(R*1),I;C	24(I),I;A	I,I;A(D)(I*1),I;X	R,H;J	I,N;V	ap;U	ao;ar:Y	F,F;U	ab;as:B	D,G;A	148a,M;B	H,D;A	88a,H;U	ao

TEXT ·Fn8665(SB),$128-16
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
B	32(F),D;A	80(F),P;A	P,64a;C-112(P),R;A	R,80(F);C	28(N),R;A(R)(D*1),R;C-32(P),E;A$0,(D)(E*1);A	R,I;k$-2,R;J	R,$2;V	a5;C	56(N),R;Q(R)(D*1),D;C	48(N),M;J	D,$7;Z	a0;A$9,N;A$1,G;Y	P,P;A$6,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn11503(SB)
B	m+0(FP),D
J	40(D),$0;V	a6;B	D,F;A	64a,P;U	a7;a0:
A	N,l0+8(FP)
A	G,l1+12(FP)
A	I,108a;A	E,104a;A	M,76a;X$64,N;A	N,72a;C-80(P),G;A	G,100a;C-100(P),D;A	D,96a;C-32(P),H;A	H,92a;A	D,P;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn11608(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a6;K	F,F;Z	a1;B	32(D),R;A	104a,E;A(E)(R*1),P;K	P,P;A$9,N;A$2,G;y	G,N;A$12,H;A$0,R;y	R,H;B	D,F;A	72a,M;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn11503(SB)
B	m+0(FP),D
J	40(D),$0;V	a6;B	D,F;A	64a,P;U	a7;a1:B	D,F;A	96a,N;B F,(d);A N,8a;T ·gcasmFwdFn11603(SB)
B	m+0(FP),F
J	40(F),$0;V	a6;B	32(F),D;A	108a,H;J	H,$2;Z	a2
A	l0+8(FP),H
C	80(H),P;A(P)(D*1),P;C	84(H),M;A(M)(D*1),M;X$88,H;A(H)(D*1),H
A	l1+12(FP),R
C	8(R),E;A	H,(D)(E*1);C	4(R),E;A	M,(D)(E*1);A	R,M;A	P,(D)(M*1);K$65280,H;Z	a3;A	P,H;t(D)(H*1);U	a3;a2:
A	l1+12(FP),H
C	8(H),P;A$1,(D)(P*1);A	H,R;a3:A	76a,H;A	H,H;A(H)(D*1),H;C	24(H),P;A(D)(P*1),P;K	P,P;Z	a4;A	64a,P;C-56(P),M;A	R,(D)(M*1);C-44(P),M;B$4294967298,E;B	E,(D)(M*1);C-52(P),M;A	92a,E;A	E,(D)(M*1);C	20(H),M;A(M)(D*1),M;K	M,M;Z	a7;C	8(H),I;X$16,H;A(I)(D*1),I;A	I,84a;A(H)(D*1),H;U	a9;a4:A	64a,P;U	a7;a5:A$2,N;A$3,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn11502(SB)
B	m+0(FP),F
J	40(F),$0;V	a6;A$1,N;Y	G,G;A	G,P;A	G,H;A	G,M;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn11503(SB)
B	m+0(FP),D
J	40(D),$0;V	a6;B	D,F;A	64a,P;U	a7;a6:
r
a7:A	P,80(F)
r
a8:A	I,O;q$2,O;k$16,O;n	O,H;X$32,H;AD	M;a9:C	8(H),O;A	O,O;Q(D)(O*1),S;K	S,S;Z	ad;A	H,80a;A	M,68a;C	8(R),M;A	M,88a;A(D)(M*1),M;C-24(P),E;A	M,(D)(E*1);A	R,M;B	M,112a;B(D)(M*1),M;A	104a,R;B	M,(D)(R*1);A	H,H;B(D)(H*1),H;A(D)(O*1),M;C-8(P),R;A	M,(D)(R*1);X$-16,P;B	H,(D)(P*1);A	100a,N;A	96a,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn12021(SB);L 16a,F
B	m+0(FP),F
J	40(F),$0;V	a6;A	92a,N;B F,(d);A N,8a;T ·gcasmFwdFn13803(SB)
B	m+0(FP),F
J	40(F),$0;V	a6;B	32(F),D;A	88a,H;Q(H)(D*1),P;K	P,P;Z	ae;J	P,$10;V	ac;B	112a,P;A(D)(P*1),N;A	N,M;A(M)(D*1),R;J	R,$1;Z	ab;AD	R;A	R,(D)(M*1);A(P)(D*1),M;C	8(M),R;A(R)(D*1),R;C	12(M),E;A(E)(D*1),E;X$16,M;A(M)(D*1),M;A	M,(D)(H*1)
A	l1+12(FP),H
C	4(H),I;A	E,(D)(I*1);A	R,(D)(P*1);K$65280,M;V	aa;A	80a,H;A	64a,P;A	68a,M
A	l1+12(FP),R
A	92a,E;A	84a,I;U	ad;aa:A	R,P;t(D)(P*1);A	80a,H;A	64a,P;A	68a,M
A	l1+12(FP),R
A	92a,E;A	84a,I;U	ad;ab:C	8(N),G;B(G)(D*1),G;C	16(N),M;A(M)(D*1),M;A	M,(D)(H*1);B	G,(D)(P*1);B F,(d);A N,8a;T ·gcasmFwdFn11458(SB)
B	m+0(FP),F
J	40(F),$0;V	a6;B	32(F),D;A	80a,H;A	64a,P;A	68a,M
A	l1+12(FP),R
A	92a,E;A	84a,I;U	ad;ac:A	80a,H;A	64a,P;A	68a,M
A	l1+12(FP),R
A	92a,E;A	84a,I;ad:J	M,$1;V	a8;U	a7;ae:A$1,(D)(H*1);A	64a,P;U	a7

TEXT ·Fn8675(SB),$128-16
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
B	32(F),D;A	80(F),R;A	R,104a;C-16(R),E;A	E,80(F);C	28(N),E;A(E)(D*1),E;J	E,$2;V	a5;C	56(N),E;Q(E)(D*1),E;J	E,$7;Z	a0;C	48(N),D;A$9,G;A$1,N;A$6,H;U	a6;a0:C	72(N),E;Q(E)(D*1),E;C	64(N),I;J	E,$7;V	a4;C	48(N),H;A(H)(D*1),H;C	24(H),M;A(M)(D*1),N;A	I,M;A(M)(D*1),M;C	24(M),E;A(E)(D*1),E;J	E,N;V	a3;K	N,N;V	a1;C	8(G),N;A$7,(D)(N*1);A	G,G;A$23707240,(D)(G*1);U	a8;a1:
A	G,l1+12(FP)
A	H,80a;A	M,76a;B F,(d);A N,8a;T ·gcasmFwdFn13257(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	a7;B	32(G),D
A	l1+12(FP),H
C	8(H),M;A$775,(D)(M*1);A	H,H;A	F,(D)(H*1);A	80a,M;C	20(M),R;A(R)(D*1),R;K	R,R;Z	a2;B	H,112a;C	8(M),E;X$16,M;A(E)(D*1),E;A	E,100a;A(M)(D*1),M;A	76a,I;Y	F,F;U	aa;a2:B	G,F;A	104a,R;U	a8;a3:A$1,N;A$8538284,G;Y	P,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn11511(SB)
B	m+0(FP),D
J	40(D),$0;V	a7;B	D,F;A	104a,R;U	a8;a4:A$9,G;A$2,N;A$6,H;A	I,D;U	a6;a5:A$2,N;A	N,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn11502(SB)
B	m+0(FP),F
J	40(F),$0;V	a7;A$1,G;Y	N,N;Y	H,H;Y	D,D;a6:Y	P,P;A	D,M;A	N,D;A	G,N;A	D,G;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn11503(SB)
B	m+0(FP),D
J	40(D),$0;V	a7;B	D,F;A	104a,R;U	a8;a7:
r
a8:A	R,80(F)
r
a9:A	E,O;q$2,O;k$16,O;n	O,M;X$32,M;AD	R;aa:C	8(M),O;Q(D)(O*1),O;K	O,O;Z	an;C	20(I),S;A(D)(S*1),S;J	F,S;AH	an;C	16(I),W;C	8(I),N;A(D)(N*1),N;q$2,N;k$16,N;C-32(N),P;As	P;Aq	F,P;X(D)(W*1),P;U	ac;ab:n	N,P;X$32,P;A	W,F;ac:C	8(P),W;A	W,W;Q(D)(W*1),W;K	W,W;V	ad;C	1(F),W;J	S,W;V	ab;A	S,F;U	an;ad:A	M,96a;A	F,72a;A	R,108a;J	O,$4;Z	aj;J	O,$6;V	ae;A	M,O;A(D)(O*1),O;Y	N,N;U	af;ae:A	P,92a;B	G,F;A	M,N;B F,(d);A N,8a;T ·gcasmFwdFn13655(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	a7;B	32(G),D;B	112a,H;A	92a,P;A	96a,M;A	108a,R;A	100a,E;A	76a,I;A	F,O;A	O,N;A	72a,F;af:A	N,88a;C	20(O),S;f	D,S;s(S),S;A(D)(H*1),W;J	S,$57;AJ	ao;C	16(O),H;A(D)(H*1),H;J	S,$47;AJ	ag;J	S,$45;V	ao;C	21(O),S;Q(S)(D*1),S;X$-58,S;Q	R13B,S;J	S,$246;AF	ao;ag:C	20(O),S;A	S,S;Q(D)(S*1),I;J	I,$45;Aa	R8B;Q	R8B,M;C(M)(O*1),E;C	20(E),E;A	E,E;f	D,E;s(E),E;J	H,$1;BF	R9B;Q	R9B,R;j	E,$48;Aa	AL;Q	AL,F;K	R,F;V	ai;A	H,R;n	M,H;J	H,$19;AJ	ah;J	I,$45;A$1,H;A$2,I;Ac	I,H;A	104a,I;C-8(I),F;f$-48,E;A	F,F;B	E,(D)(F*1);J	R,H;Z	ar;A	M,H;BE	M;X	R,M;C(H)(O*1),H;C	21(H),H;U	aw;ah:Y	F,F;U	aq;ai:Y	F,F;U	aq;aj:A(D)(H*1),N;A	M,H;B(D)(H*1),D;B	G,F;B	D,G;B F,(d);A N,8a;B G,16a;A P,24a;T ·gcasmFwdFn13303(SB);L 32a,F
B	m+0(FP),D
J	40(D),$0;V	a7;B	32(D),H;ak:C	9(F),M;Q(M)(H*1),M;K	M,M;Z	am;A	F,M;A(M)(H*1),R;A	R,E;C	8(F),I;Q(H)(I*1),O;A(E)(H*1),E;J	O,$10;V	al;J	E,$1;V	al;C	8(R),E;A(H)(E*1),E;C	12(R),O;A(O)(H*1),O;X$16,R;A(H)(R*1),R;A	R,(H)(I*1);C	4(F),I;A	O,(H)(I*1);A	E,(H)(M*1);K$65280,R;Z	am;A	E,M;A(H)(M*1),M;A	E,R;A	M,E;al:A	R,M;C	1(E),R;A	R,(H)(M*1);am:A	72a,F;t	F;B	D,G;A	96a,M;A	108a,R;A	100a,E;A	76a,I;B	H,D;B	112a,H;an:J	R,$1;V	a9;B	G,F;A	104a,R;U	a8;ao:B	G,F;A	W,N;A	O,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn13286(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	a7;B	32(D),H;ap:A	88a,N;K	N,N;Z	ak;C	4(N),M;Q(H)(M*1),M;AE$6,M;AF	ak;A	N,M;A(H)(M*1),R;C-1(R),E;A	E,(H)(M*1);J	R,$1;V	ak;A	F,84a;B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn11415(SB)
B	m+0(FP),F
J	40(F),$0;V	a7;B	32(F),H;B	F,D;A	84a,F;U	ak;aq:K	F,F;Z	ao;A	104a,H;X$-8,H;B(H)(D*1),D;B	G,F;A	W,N;B	D,G;B F,(d);A N,8a;B G,16a;A P,24a;T ·gcasmFwdFn13303(SB);L 32a,F
B	m+0(FP),D
J	40(D),$0;V	a7;B	32(D),H;U	ap;ar:Q(D)(S*1),H;J	H,$45;V	at;Ah-1(E),H;AN	H,H;AU	as;Y	F,F;U	aq;as:BD	E;B	E,(D)(F*1);U	au;at:AN	E,E;AU	au;Y	F,F;U	aq;au:A$1,F;U	aq;av:AD	M;t	H;A	88a,N;B	R,E;aw:A	H,R;Q(D)(R*1),R;X$-48,R;Q	R9B,N;J	N,$9;AK	ax;f	E,E;Ah(E)(E*4),E;A	R,R;Q	R9B,R;f	E,R;B	R,(D)(F*1);J	M,$1;V	av;A	88a,N;B	R,E;U	ar;ax:A	88a,N;Y	F,F;U	aq

TEXT ·Fn9117(SB),$128-20
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
B	32(F),D;C	16(N),H;A(D)(H*1),H;C	20(N),M;C(N)(H*1),R;C	20(R),R;K	H,H;Z	a2;U	a1;a0:A	H,M;a1:A	M,H;Q(H)(D*1),H;C-9(H),E;J	E,$5;SETCC	R10B;Q	R10B,E;J	H,$32;AB	SIB;Q	SIB,H;K	E,H;V	a2;C	1(M),H;J	R,H;AK	a0;A	H,M;a2:J	M,R;AF	ap;a3:
B	F,m+0(FP)
A	P,l2+16(FP)
B	D,112a;A	R,64a;n	M,R;J	R,$2;AP	a6;J	G,$2;V	a4;A	M,R;Q(D)(R*1),R;J	R,$48;V	a6;C	1(M),R;Q(D)(R*1),R;AA$32,R;J	R,$98;V	a6;X$2,M;U	a6;a4:J	G,$8;V	a5;A	M,R;Q(D)(R*1),R;J	R,$48;V	a6;C	1(M),R;Q(D)(R*1),R;AA$32,R;J	R,$111;V	a6;X$2,M;U	a6;a5:J	G,$16;V	a6;A	M,R;Q(D)(R*1),R;J	R,$48;V	a6;C	1(M),R;Q(D)(R*1),R;AA$32,R;J	R,$120;V	a6;X$2,M;a6:
A	G,l1+12(FP)
A	M,68a;L	G,N;B	N,80a;B$9223372036854775807,F;B F,(d);B N,8a;T Hp28(SB);B 16a,F;A	68a,G;A	64a,D;J	G,D;AH	a7;B	F,72a;B	80a,H
A	l1+12(FP),R
B	112a,E;Y	N,N;Y	P,P;AY	X0,X0;Y	M,M;U	aa;a7:B	112a,F;A$4,G;Y	D,D;a8:
A	l2+16(FP),N
C	8(N),H;A	G,(F)(H*1);A	N,G;B	D,(F)(G*1)
r
a9:A	I,G;aa:A	G,I;Q(E)(I*1),I;C-48(I),O;Q	R12B,S;J	S,$10;AF	ac;C-65(I),O;Q	R12B,O;J	O,$25;AK	ab;C-55(I),O;U	ac;ab:C-97(I),O;Q	R12B,O;J	O,$25;AK	ai;C-87(I),O;ac:Q	R12B,I;J	R,I;AW	ai;K	P,P;V	ae;j	F,N;AJ	af;A	G,60a;A	O,56a;B	N,88a;A	M,52a;V	ad;B	F,S;Az	H,F;BE	F;J	I,F;AW	ag;ad:
B	m+0(FP),F
A$8,N;A$8739958,G;Y	P,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn13870(SB)
B	m+0(FP),F
J	40(F),$0;V	ak;B	32(F),E;B	88a,D;AY	X0,X0;Ag	D,X0;B	72a,F;A	60a,G;A	64a,D;B	88a,N;B	80a,H;A	52a,M
A	l1+12(FP),R
A	56a,O;ae:A	R,I;AY	X1,X1;Ag	I,X1;AT	X1,X0;Q	R12B,I;AY	X1,X1;Ag	I,X1;AQ	X1,X0;A$1,P;U	ah;af:B	F,S;ag:Az	H,N;A	O,I;Q	R11B,I;f	I,N;B	S,F;Y	P,P;ah:C	1(G),I;J	D,I;AK	a9;U	aj;ai:C	1(G),I;t	M;J	D,I;AC	aj;A	I,G;U	aa;aj:K	M,M;AW	am;AM	X0,96a;B	N,104a;A	P,48a
B	m+0(FP),F
A$8192,N;A$9050226,G;Y	P,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn13870(SB)
B	m+0(FP),D
J	40(D),$0;Z	al;ak:
r
al:B	32(D),E;B	104a,N;A	48a,P;AM	96a,X0;am:K	P,P;A$4,F;A$5,G;y	G,F;Z	an;B	X0,N;an:A	F,G;B	N,D;B	E,F;U	a8;ao:A	H,R;ap:C-1(R),H;A	H,E;Q(E)(D*1),E;C-9(E),I;J	I,$5;SETCC	R11B;Q	R11B,I;J	E,$32;AB	R10B;Q	R10B,E;K	I,E;V	a3;J	M,H;AF	ao;A	M,R;U	a3

TEXT ·Fn9286(SB),$120-20
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
L l2+16(FP),P
B	32(F),D;A	80(F),H;A	H,76a;C-32(H),M;A	M,72a;A	M,80(F);A	G,R;C	8(G),E;Q(E)(D*1),I;A(R)(D*1),R;J	I,$6;Z	a2;C-16(H),I;A	R,(D)(I*1);A(E)(D*1),E;C-8(H),O;A	E,(D)(O*1);C	4(G),S;A(S)(D*1),S;C-12(H),W;A	S,(D)(W*1);K$65280,E;Z	a0;A	R,R;t(D)(R*1);Q(O)(D*1),E;a0:Q	R10B,R;J	R,$6;V	a1;A(I)(D*1),R;C-16(H),G;U	a2;a1:
A	P,l2+16(FP)
C-16(H),N;A	N,92a;A$1,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn11532(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	ad;K	F,F;Z	ac;B	32(D),H
A	l0+8(FP),N
A	l2+16(FP),P
A	72a,M;B	H,D;A	F,R;A	92a,G
B	m+0(FP),F
A	76a,H;a2:A	G,60a;A	P,E;C	8(P),I;Q(D)(I*1),O;A(D)(E*1),E;J	O,$6;V	a3;A	P,M;A	72a,P;U	a6;a3:A	M,O;A	E,(D)(O*1);A(D)(I*1),I;C-24(H),S;A	I,(D)(S*1);C	4(P),W;A(D)(W*1),W;C-28(H),P;A	W,(D)(P*1);K$65280,I;Z	a4;A	E,E;t(D)(E*1);Q(S)(D*1),I;a4:Q	R11B,E;J	E,$6;V	a5;A(D)(O*1),E;A	M,P;U	a6;a5:A	R,56a;A	M,N;A$2,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn11532(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	ad;K	F,F;Z	ab;B	32(D),H;A	60a,G
A	l0+8(FP),N
A	72a,P;A	56a,R;B	H,D;A	F,E;A	P,M
B	m+0(FP),F
A	76a,H;a6:C	16(R),I;C	16(E),O;A(O)(D*1),O;A(I)(D*1),I;C	20(R),S;K	O,O;Z	ai;A	M,96a;C	20(E),W;J	O,$1;Z	aa;J	O,I;AK	a9;X	I,R;J	I,$1023;BF	DIB;Q	DIB,P;J	O,$9;SETCC	CL;Q	CL,G;K	P,G;Z	a7;A	80(F),G;C-1024(G),P;A	P,80(F);C	1(O),P;A$-1024,I;U	aw;a7:n	O,I;K	I,I;AU	a8;A	60a,G;A	72a,P;Y	S,S;U	ai;a8:A	E,64a;A	O,68a;n	O,R;A	R,108a;A	W,I;f	D,I;C(E)(O*1),W;C	19(W),W;A	W,W;C-2(O),G;A	G,88a;C	20(R),P;A	P,84a;s(I),I;A	I,104a;Q(D)(W*1),D;A	D,100a;U	ak;a9:Y	S,S;U	ai;aa:A	W,H;f	H,D;s(D),G;A	S,N;A	I,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn37982(SB);L 24a,F
B	m+0(FP),D
B	32(D),H;A	60a,G
A	l0+8(FP),N
A	72a,P;A	96a,M;A	F,S;B	H,D
B	m+0(FP),F
A	76a,H;U	ai;ab:B	D,F;A$2,N;A$4,G;A	72a,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn11508(SB)
B	m+0(FP),F
J	40(F),$0;V	ad;A	72a,G;U	ah;ac:B	D,F;A$1,N;A$4,G;A	92a,P;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn11508(SB)
B	m+0(FP),F
J	40(F),$0;V	ad;A	92a,G
A	l2+16(FP),D
U	ae;ad:
r
ae:A	D,80a;A	G,N;B F,(d);A N,8a;T ·gcasmFwdFn13803(SB)
B	m+0(FP),F
J	40(F),$0;V	ad;A	80a,G;af:A	72a,D;J	G,D;V	ag;A	G,N;B F,(d);A N,8a;T ·gcasmFwdFn13803(SB)
B	m+0(FP),G
J	40(G),$0;V	ad;B	G,F;ag:A	76a,G;A	G,80(F)
r
ah:A	76a,D;C-16(D),H;A	60a,P;J	P,H;V	af;A	G,D;A	P,G;U	ae;ai:C	8(N),R;K	S,S;A$2,E;A$3,I;y	I,E;A	E,(D)(R*1);A	M,G;U	ah;aj:B	D,F;A	108a,R;A	I,S;A	104a,I;ak:A	R,P;n	S,P;X$21,P;A	S,N;A	I,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn37982(SB);L 24a,F
B	m+0(FP),D
B	32(D),H;K	F,F;Z	as;A	68a,M;C(M)(F*1),R;C-1(R),R;A	R,R;Q(R)(H*1),R;A	100a,E;J	R,E;Z	al;A	88a,N;A	64a,R;U	ar;al:J	M,$2;V	am;A	88a,N;A	64a,R;Y	S,S;U	aq;am:A	64a,R;C	21(R),I;C	1(F),O;A	88a,G;A	G,N;U	ao;an:AD	G;t	I;t	O;ao:A	I,S;Q(S)(H*1),S;A	O,W;Q(W)(H*1),W;J	W,S;V	ap;J	G,$1;V	an;Y	S,S;U	aq;ap:n	W,S;aq:K	S,S;Z	au;ar:C	1(F),I;A	84a,O;J	I,O;AC	aj;U	at;as:B	D,F;A	60a,G
A	l0+8(FP),N
A	72a,P;A	96a,M;Y	S,S;B	H,D;A	76a,H;U	ai;at:B	D,F;A	60a,G
A	l0+8(FP),N
A	72a,P;A	96a,M;Y	S,S;B	H,D;A	76a,H;U	ai;au:A	60a,G
A	l0+8(FP),N
A	72a,P;A	96a,M;A	F,S;B	H,D
B	m+0(FP),F
A	76a,H;U	ai;av:X$32,I;A	76a,H;aw:C(I)(G*1),W;C(I)(G*1),H;C	28(H),H;A	H,H;A	P,(D)(H*1);C(I)(G*1),H;C	24(H),H;A	H,H;A	P,(D)(H*1);C(I)(G*1),H;C	20(H),H;A	H,H;A	P,(D)(H*1);C(I)(G*1),H;C	16(H),H;A	H,H;A	P,(D)(H*1);C(I)(G*1),H;C	12(H),H;A	H,H;A	P,(D)(H*1);C(I)(G*1),H;C	8(H),H;A	H,H;A	P,(D)(H*1);C(I)(G*1),H;C	4(H),H;A	H,H;A	P,(D)(H*1);A	W,H;A	P,(D)(H*1);J	I,$-32;V	av;C-1(O),H;A	O,P;k$3,O;J	H,$3;AF	ax;A	P,H;Y	I,I;U	bc;ax:Y	H,H;ay:A	P,I;n	H,P;C(H)(E*1),H;C	20(H),H;U	b0;az:AD	O;AD	P;t	H;b0:A	H,W;Q(D)(W*1),W;C(G)(W*4),W;C-1024(W),W;A	W,W;A	P,(D)(W*1);J	O,$1;V	az;b1:n	I,R;C	20(R),H;J	H,S;AH	b4;Y	H,H;b2:A	G,80(F);A	60a,G;A	72a,P;A	H,S;A	76a,H;U	ai;b3:A	P,S;b4:Y	P,P;b5:C(P)(E*1),R;C	20(R),R;A	R,R;Q(R)(D*1),R;C(S)(P*1),O;A	O,O;Q(O)(D*1),O;J	O,R;V	b6;t	P;J	I,P;V	b5;U	b7;b6:J	P,I;Z	ba;J	S,H;Z	b9;C(S)(I*1),P;A	P,P;Q(P)(D*1),P;C(G)(P*4),P;C-1024(P),P;A	P,P;A(D)(P*1),P;X	S,P;J	H,P;AH	b3;U	b8;b7:A	S,H;U	b2;b8:Y	H,H;U	b2;b9:Y	H,H;U	b2;ba:A	S,H;U	b2;bb:X$-4,P;A	I,H;A	M,I;A	96a,M;bc:C(I)(E*1),W;C	20(W),W;A	W,W;Q(D)(W*1),W;C(G)(W*4),W;C-1024(W),W;A	W,W;A	P,(D)(W*1);C(I)(E*1),W;C	21(W),W;A	W,W;Q(D)(W*1),W;C(G)(W*4),W;C-1024(W),W;A	W,W;C-1(P),M;A	M,(D)(W*1);C(I)(E*1),M;C	22(M),M;A	M,M;Q(D)(M*1),M;C(G)(M*4),M;C-1024(M),M;A	M,M;C-2(P),W;A	W,(D)(M*1);C(I)(E*1),M;C	23(M),M;A	M,M;Q(D)(M*1),M;C(G)(M*4),M;C-1024(M),M;A	M,M;C-3(P),W;A	W,(D)(M*1);C	4(I),M;A	H,I;k$-4,H;J	H,M;V	bb;K	O,O;V	bd;A	96a,M;U	b1;bd:A	I,P;A	M,H;A	96a,M;U	ay

TEXT ·Fn9451(SB),$120-16
c
B m+0(FP),F
L l0+8(FP),N
L l1+12(FP),G
B	32(F),D;A	80(F),P;A	P,88a;C-16(P),H;A	H,80(F);C-8(P),H;B$0,(D)(H*1);C	28(N),M;A(M)(D*1),M;C-3(M),R;J	R,$-3;AC	ak
A	G,l1+12(FP)
A	H,100a;J	M,$1;V	a0;Y	D,D;U	a3;a0:C	72(N),M;Q(M)(D*1),D;J	D,$3;V	a1;A$1,D;U	a3;a1:J	D,$2;V	a2;Y	D,D;U	a3;a2:
A	N,l0+8(FP)
X$64,N;A	N,68a;A$2,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn11523(SB);L 16a,F
B	m+0(FP),D
J	40(D),$0;V	an;J	F,$2;Z	aj;K	F,F;AB	SIB;Q	SIB,H;B	D,F
A	l0+8(FP),N
A	88a,P;A	H,D;a3:A	D,72a;X$48,N;X$-8,P;A$1,G;B F,(d);A N,8a;A G,12a;A P,16a;T ·gcasmFwdFn9450(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	an;B	32(D),M;A	100a,R;A(R)(M*1),E;K	E,E;Z	a4;C	16(E),I;A(I)(M*1),I;C(I)(E*1),E;C	20(E),E;A	E,E;u$0,(M)(E*1);a4:A(R)(M*1),N;J	F,$-1;V	a8;K	N,N;V	a5;A	88a,E;U	am;a5:C	4(N),G;Q(M)(G*1),G;AE$6,G;AH	a6;A	88a,E;U	am;a6:A	N,G;A(G)(M*1),H;C-1(H),P;A	P,(M)(G*1);J	H,$1;Z	a7;A	88a,E;U	am;a7:B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn11415(SB)
B	m+0(FP),G
J	40(G),$0;V	an;B	G,D;A	88a,E;U	am;a8:A	72a,E;K	E,E;Z	af;K	N,N;Z	ad;C	16(N),E;A(M)(E*1),E;C(N)(E*1),E;C	20(E),E;A	E,E;u$0,(M)(E*1);A(R)(M*1),N;K	N,N;V	a9;A	88a,E;Y	N,N;U	ae;a9:C	16(N),R;A(R)(M*1),P;A	88a,E;C-4(E),I;A(I)(M*1),O;J	O,P;AC	ae;A	N,84a;A	R,100a;A	P,80a;A	I,96a;C	4(N),O;A	O,92a;Q(M)(O*1),S;AE$6,S;AF	aa;A	N,S;A(S)(M*1),M;J	M,$1;Z	ac;aa:C	28(P),N;k$-8,N;B	D,F;B F,(d);A N,8a;T ·gcasmFwdFn11462(SB);L 16a,F
B	m+0(FP),G
J	40(G),$0;V	an;A	F,76a;B	32(G),D;B	D,104a;C	16(F),H;A	80a,M;A	M,(D)(H*1);A	F,H;B$94489280513,R;B	R,(D)(H*1);C	8(F),H;B$0,(D)(H*1);A	100a,H;A(H)(D*1),P;C	20(F),N;A	84a,D;X$20,D;J	P,M;Am	M,P;t	P;B	G,F;A	D,G;B F,(d);A N,8a;A G,12a;A P,16a;T Hp9(SB);A	92a,D;B	104a,H;Q(H)(D*1),D;AE$6,D;AF	ab;A	84a,F;A	F,F;AD(H)(F*1);ab:A	96a,F;A	80a,G;A	G,(H)(F*1)
B	m+0(FP),D
A	88a,E;B	H,M;A	76a,N;U	ae;ac:B	D,F;A$1,G;A$24,H;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;T ·gcasmFwdFn11467(SB);L 24a,F
B	m+0(FP),D
J	40(D),$0;V	an;B	32(D),M;C	8(F),G;B$0,(M)(G*1);C	16(F),G;A	80a,N;A	N,(M)(G*1);C	4(F),G;k$-513,(M)(G*1);A	96a,G;A	N,(M)(G*1);A	88a,E;A	F,N;U	ae;ad:B	·_consts+232(SB),G;A(G)(M*1),F;A	88a,E;A	F,N;ae:
A	l1+12(FP),F
A	F,G;A	N,(M)(G*1);C	4(N),G;A(G)(M*1),G;X$8,F;K$64,G;A$262,G;A$6,N;y	N,G;A	G,(M)(F*1);U	am;af:C	16(N),H;A(M)(H*1),G;X$20,N;B	D,F;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn10962(SB);L 16a,F
B	m+0(FP),F
J	40(F),$0;V	an;B	32(F),G;A	100a,D;A(D)(G*1),N;K	N,N;V	ag;B	F,D;A	88a,E;U	am;ag:C	4(N),D;Q(G)(D*1),D;AE$6,D;AH	ah;B	F,D;A	88a,E;U	am;ah:A	N,D;A(D)(G*1),H;C-1(H),P;A	P,(G)(D*1);J	H,$1;Z	ai;B	F,D;A	88a,E;U	am;ai:B F,(d);A N,8a;T ·gcasmFwdFn11415(SB)
B	m+0(FP),G
J	40(G),$0;V	an;B	G,D;A	88a,E;U	am;aj:B	D,F;A$2,G;A$9,D;A	68a,N;U	al;ak:A$1,N;A$2,G;B F,(d);A N,8a;A G,12a;T ·gcasmFwdFn11502(SB)
B	m+0(FP),F
J	40(F),$0;V	an;Y	G,G;A$1,D;Y	N,N;al:Y	P,P;A	G,H;A	N,M;A	D,N;B F,(d);A N,8a;A G,12a;A P,16a;A H,20a;A M,24a;T ·gcasmFwdFn11503(SB)
B	m+0(FP),D
J	40(D),$0;V	an;A	88a,E;am:A	E,80(D)
r
an:
r

DATA ·gcf64_3f847ae147ae147b+0(SB)/8,$0x3f847ae147ae147b
GLOBL ·gcf64_3f847ae147ae147b(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ff0000000000000+0(SB)/8,$0x3ff0000000000000
GLOBL ·gcf64_3ff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4024000000000000+0(SB)/8,$0x4024000000000000
GLOBL ·gcf64_4024000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c048000000000000+0(SB)/8,$0xc048000000000000
GLOBL ·gcf64_c048000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3feff7ced916872b+0(SB)/8,$0x3feff7ced916872b
GLOBL ·gcf64_3feff7ced916872b(SB),RODATA|NOPTR,$8
DATA ·gcf32_3b000000+0(SB)/4,$0x3b000000
GLOBL ·gcf32_3b000000(SB),RODATA|NOPTR,$4
DATA ·gcf32_44000000+0(SB)/4,$0x44000000
GLOBL ·gcf32_44000000(SB),RODATA|NOPTR,$4
DATA ·gcf64_3fe0000000000000+0(SB)/8,$0x3fe0000000000000
GLOBL ·gcf64_3fe0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c1e0000000000000+0(SB)/8,$0xc1e0000000000000
GLOBL ·gcf64_c1e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41e0000000000000+0(SB)/8,$0x41e0000000000000
GLOBL ·gcf64_41e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4330000000000000+0(SB)/8,$0x4330000000000000
GLOBL ·gcf64_4330000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_fff0000000000000+0(SB)/8,$0xfff0000000000000
GLOBL ·gcf64_fff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_bff0000000000000+0(SB)/8,$0xbff0000000000000
GLOBL ·gcf64_bff0000000000000(SB),RODATA|NOPTR,$8
TEXT ·Fn29120_jtpc(SB),NOSPLIT,$0-8
Ah ·Fn29120(SB),F
B F,ret+0(FP)
r
TEXT ·Fn33377_jtpc(SB),NOSPLIT,$0-8
Ah ·Fn33377(SB),F
B F,ret+0(FP)
r
