//go:build amd64

#include "textflag.h"
#include "funcdata.h"

#define Hp12 ·gcasmH12
#define Hp13 ·gcasmH13
#define Hp2 ·gcasmH2
#define Hp20 ·gcasmH20
#define Hp268 ·gcasmH268
#define Hp38 ·gcasmH38
#define Tbnd ·gcasmTrapBounds
#define Tdiv ·gcasmTrapDivZero
#define Tsig ·gcasmTrapIndirectSig
#define Ty0 ·gcasmType0
#define Ty1 ·gcasmType1
#define Ty10 ·gcasmType10
#define Ty11 ·gcasmType11
#define Ty12 ·gcasmType12
#define Ty13 ·gcasmType13
#define Ty14 ·gcasmType14
#define Ty2 ·gcasmType2
#define Ty3 ·gcasmType3
#define Ty4 ·gcasmType4
#define Ty5 ·gcasmType5
#define Ty6 ·gcasmType6
#define Ty7 ·gcasmType7
#define Ty8 ·gcasmType8
#define Ty9 ·gcasmType9

#define A MOVL
#define B MOVQ
#define a (SP)
#define C MOVLQSX
#define D AX
#define E LEAL
#define F CX
#define G DX
#define H SI
#define I BX
#define J TESTL
#define K CMPL
#define L NO_LOCAL_POINTERS
#define M DI
#define N R8
#define O CALL
#define P R10
#define Q MOVBLZX
#define R JNE
#define S R9
#define T ADDL
#define U JMP
#define V XORL
#define W R11
#define X JEQ
#define Y RET
#define Z R12
#define c SP
#define d R13
#define f BYTE
#define g MOVWLZX
#define j CMPQ
#define k ADDQ
#define l ANDL
#define n ADJSP
#define q R15
#define r SUBL
#define s SHRL
#define t INCL
#define u CMOVLNE
#define v MOVB
#define w MOVSD
#define y JLS
#define z SHLL
#define AA SHLQ
#define AB MOVBQSX
#define AC LONG
#define AD JCC
#define AE BTL
#define AF DECL
#define AG MOVW
#define AH JCS
#define AI TESTB
#define AJ CMOVLLT
#define AK MOVWQSX
#define AM ORL
#define AN JGE
#define AO JGT
#define AP XCHGL
#define AQ UCOMISD
#define AR JLE
#define AS JLT
#define AT JHI
#define AU SETNE
#define AV SARL
#define AW TESTQ
#define AY SETEQ
#define AZ IMUL3L
#define Aa CMOVLGT
#define Ac CMOVLEQ
#define Ad LEAQ
#define Af CMOVLGE
#define Ag CVTSQ2SD
#define Ah XORPS
#define Aj CMOVLCS
#define Ak IMULQ
#define Al CMOVLHI
#define Am ROLL
#define An IMULL
#define Aq NEGL
#define Ar SETCS
#define As CMOVLLE
#define At IMUL3Q
#define Au CMOVLCC
#define Av SETLT
#define Aw SHRQ
#define Ay SETCC
#define Az SETGT
#define BA CMOVLLS
TEXT ·Fn10019(SB),$224-24
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
A	80(D),F;A	F,140a;E-16(F),G;A	G,120a;A	G,80(D);T$-4,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn10018(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a4;J	D,D;X	a3;B	32(G),F;A	140a,H;E-4(H),M;A(M)(F*1),N;E	20(N),S;A(S)(F*1),S;J	S,S;X	a5;A	M,204a;E	8(N),H;A(H)(F*1),F;A	F,96a;B	G,D
A	l1+12(FP),I
B D,(c);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;B	G,208a
A	l1+12(FP),I
J	I,I;X	a1;J	D,D;R	a0;A$5381,N;U	bi;a0:A	I,H;A$5381,M;U	bh;a1:A	96a,H;A	H,N;T$12,H;A(G)(H*1),H;A(G)(N*1),N;J	H,H;R	a2;A	N,128a;A	H,124a;O Hp2(SB);A	124a,D;J	D,D
B	m+0(FP),F
B	208a,G
A	l1+12(FP),I
A	D,H;A	128a,N;a2:X	bf;A$-1237862857,D;B	G,M;V	G,G;DIVL	H;E(N)(G*4),G;V	D,D;V	H,H;U	a6;a3:A	140a,H;U	a5;a4:
Y
a5:A	H,80(G)
Y
a6:A	G,G;A(G)(M*1),G;A(G)(M*1),G;J	G,G;R	a7;A	140a,N;V	D,D;U	ad;a7:A	H,92a;A	D,72a;a8:A	G,N;A(M)(N*1),N;E	12(N),S;A(M)(S*1),S;J	I,I;R	a9;J	S,S;X	aa;E	4(N),S;A(M)(S*1),S;K	S,H;R	aa;U	ac;a9:K	S,$1;X	aa;E	8(N),S;A(M)(S*1),S;K	S,D;R	aa;A	H,S;Q(S)(M*1),S;E	4(N),P;A(M)(P*1),P;A	P,W;Q(W)(M*1),W;K	W,S;R	aa;A	G,68a;A	N,108a;A	H,I;A	D,M;B	F,D;A	P,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn37983(SB);C 24a,D
B	m+0(FP),G
B	32(G),H;J	D,D;X	ab;A	72a,D;B	G,F;A	68a,G
A	l1+12(FP),I
B	H,M;A	92a,H;aa:T$8,G;A(M)(G*1),G;J	G,G;R	a8;A	140a,N;V	D,D;U	ad;ab:B	G,F
A	l1+12(FP),I
A	108a,N;B	H,M;ac:A	N,H;A(M)(H*1),H;A	140a,N;E-8(N),S;A	S,S;A	H,(M)(S*1);A$1,D;ad:J	D,D;X	ah;B	M,208a;E-8(N),G;A	G,200a;A(M)(G*1),H;T$4,H;A(M)(H*1),H;T$36,H;A(M)(H*1),H
A	l2+16(FP),S
J	S,S;X	af
A	l3+20(FP),P
J	P,P;R	ae;A$5381,Z;U	bc;ae:A	S,D;A$5381,W;U	bb;af:A	H,P;T$12,H;A(M)(H*1),H;A(M)(P*1),P;J	H,H;R	ag;A	P,172a;A	H,168a;O Hp2(SB);A	168a,D;J	D,D
B	m+0(FP),F
A	200a,G
A	l1+12(FP),I
A	D,H;B	208a,M;A	140a,N
A	l2+16(FP),S
A	172a,P;ag:X	b9;A$-1237862857,D;A	G,W;V	G,G;DIVL	H;E(P)(G*4),G;V	D,D;V	H,H;U	ai;ah:B	F,G;A	N,H;U	a5;ai:A	G,G;A(M)(G*1),G;A(M)(G*1),G;J	G,G;X	aj;A	H,88a;A	D,64a;U	b4;aj:V	D,D;ak:J	D,D;X	ao;A	204a,G;A(M)(G*1),G;T$16,G;A(M)(G*1),G;A	G,84a;B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;B	G,208a
A	l1+12(FP),H
J	H,H;X	am;J	D,D;R	al;A$5381,N;U	b1;al:A	H,I;A$5381,M;U	b0;am:A	84a,N;A	N,S;T$12,N;A(G)(N*1),N;A(G)(S*1),S;J	N,N;R	an;A	S,156a;A	N,152a;O Hp2(SB);A	152a,D;J	D,D
B	m+0(FP),F
B	208a,G
A	l1+12(FP),H
A	D,N;A	156a,S;an:X	ay;A$-1237862857,D;B	G,I;V	G,G;DIVL	N;E(S)(G*4),G;V	D,D;V	M,M;U	ap;ao:B	F,G;A	N,H;U	a5;ap:A	G,G;A(G)(I*1),G;A(G)(I*1),G;J	G,G;X	aq;A	M,80a;A	D,196a;U	at;aq:V	D,D;ar:J	D,D;R	as;A	200a,G;A(I)(G*1),G;A	G,144a;B	F,D;A$16,I;B D,(c);A I,8a;O ·gcasmFwdFn38022(SB);C 16a,D;A	D,112a
B	m+0(FP),D
A	l1+12(FP),I
B D,(c);A I,8a;O ·gcasmFwdFn37993(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;A	112a,H;E	4(H),M;A	144a,N;A	N,(G)(M*1);A	H,H;A	D,(G)(H*1);B	F,D;A$128,I;V	F,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn9884(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;A	112a,H;T$8,H;A	D,(G)(H*1);A	144a,H;T$4,H;A(H)(G*1),H;E	20(H),M;A(M)(G*1),I;T$8,H;A(H)(G*1),H;A(H)(G*1),G;t	I;An	G,I;B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn9934(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;A	112a,H;E	12(H),M;A	D,(G)(M*1);A	140a,M;T$-12,M;A	H,(G)(M*1);A	204a,H;A(H)(G*1),H;T$16,H;A(H)(G*1),G;A	G,116a;B	F,D
A	l1+12(FP),I
B D,(c);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,D;A	116a,I
A	l1+12(FP),F
A	D,M;A	112a,H
B	m+0(FP),D
B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn9887(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;R	a4;B	32(D),I;B	D,F;as:A	140a,G;T$-12,G;A(I)(G*1),G;T$8,G;A(I)(G*1),I;B	F,D
A	l2+16(FP),F
A	l3+20(FP),M
V	H,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn9887(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a4;A	140a,H;U	a5;at:A	G,N;A(I)(N*1),N;E	12(N),S;A(I)(S*1),S;J	H,H;R	au;J	S,S;X	av;E	4(N),S;A(I)(S*1),S;K	S,M;R	av;U	ax;au:K	S,$1;X	av;E	8(N),S;A(I)(S*1),S;K	S,D;R	av;A	M,S;Q(S)(I*1),S;E	4(N),P;A(I)(P*1),P;A	P,W;Q(W)(I*1),W;K	W,S;R	av;A	G,192a;A	N,100a;A	M,I;A	D,M;B	F,D;A	P,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn37983(SB);C 24a,D
B	m+0(FP),G
B	32(G),H;J	D,D;X	aw;A	196a,D;B	G,F;A	192a,G;A	80a,M;B	H,I
A	l1+12(FP),H
av:T$8,G;A(I)(G*1),G;J	G,G;R	at;V	D,D;U	ar;aw:B	G,F;A	100a,N;B	H,I
A	l1+12(FP),H
ax:A	N,G;A(I)(G*1),G;A	140a,N;E-12(N),S;A	S,S;A	G,(I)(S*1);A$1,D;U	ar;ay:O	Tdiv(SB);az:A	S,H;A	N,M;b0:A	H,N;k	G,N;AB(N),N;A	M,S;z$2,M;E(S)(M*8),S;V	S,N;E	1(H),S;E(D)(I*1),P;K	S,P;AH	az;A	I,H;b1:A	84a,S;A	S,P;T$12,S;A(G)(S*1),S;A(G)(P*1),P;J	S,S;R	b2;A	D,56a;A	P,164a;A	S,160a;A	N,148a;O Hp2(SB);A	160a,D;J	D,D
B	m+0(FP),F
B	208a,G
A	l1+12(FP),H
A	148a,N;A	D,S;A	164a,P;A	56a,D;b2:X	b3;A	D,I;A	N,D;V	G,G;DIVL	S;E(P)(G*4),G;A	I,D;A	H,M;B	208a,I;U	ap;b3:O	Tdiv(SB);b4:A	G,P;A(M)(P*1),P;E	12(P),Z;A(M)(Z*1),Z;J	S,S;R	b5;J	Z,Z;X	b6;E	4(P),Z;A(M)(Z*1),Z;K	Z,H;R	b6;U	b8;b5:K	Z,$1;X	b6;E	8(P),Z;A(M)(Z*1),Z;K	Z,D;R	b6;A	H,Z;Q(Z)(M*1),Z;E	4(P),d;A(M)(d*1),d;A	d,q;Q(q)(M*1),q;K	q,Z;R	b6;A	G,60a;A	P,104a;A	H,I;A	D,M;B	F,D;A	d,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn37983(SB);C 24a,D
B	m+0(FP),G
B	32(G),H;J	D,D;X	b7;A	64a,D;B	G,F;A	60a,G
A	l1+12(FP),I
A	140a,N
A	l2+16(FP),S
A	200a,W;B	H,M;A	88a,H;b6:T$8,G;A(M)(G*1),G;J	G,G;R	b4;V	D,D;U	ak;b7:B	G,F
A	l1+12(FP),I
A	140a,N
A	l2+16(FP),S
A	104a,P;A	200a,W;B	H,M;b8:A	P,G;A(M)(G*1),G;A	120a,H;A	H,H;A	G,(M)(H*1);A$1,D;U	ak;b9:O	Tdiv(SB);ba:A	Z,W;bb:A	S,Z;k	M,Z;AB(Z),Z;A	W,d;z$2,W;E(d)(W*8),W;V	W,Z;t	S;E(P)(D*1),W;K	S,W;AH	ba;A	D,S;bc:A	H,W;T$12,H;A(M)(H*1),H;A(M)(W*1),W;J	H,H;R	bd;A	W,180a;A	H,176a;A	Z,184a;O Hp2(SB);A	176a,D;J	D,D
B	m+0(FP),F
A	200a,G
A	l1+12(FP),I
A	D,H;B	208a,M;A	140a,N
A	l2+16(FP),S
A	l3+20(FP),P
A	180a,W;A	184a,Z;bd:X	be;A	Z,D;A	G,Z;V	G,G;DIVL	H;E(W)(G*4),G;A	Z,W;A	P,D;A	S,H;U	ai;be:O	Tdiv(SB);bf:O	Tdiv(SB);bg:A	S,I;A	N,M;bh:A	I,N;k	G,N;AB(N),N;A	M,S;z$2,M;E(S)(M*8),S;V	S,N;E	1(I),S;E(D)(H*1),P;K	S,P;AH	bg;A	H,I;bi:A	96a,H;A	H,S;T$12,H;A(G)(H*1),H;A(G)(S*1),S;J	H,H;R	bj;A	D,76a;A	S,136a;A	H,132a;A	N,188a;O Hp2(SB);A	132a,D;J	D,D
B	m+0(FP),F
B	208a,G
A	l1+12(FP),I
A	D,H;A	188a,N;A	136a,S;A	76a,D;bj:X	bk;A	D,M;A	N,D;B	G,N;V	G,G;DIVL	H;E(S)(G*4),G;A	M,D;A	I,H;B	N,M;U	a6;bk:O	Tdiv(SB);AP	D,D

TEXT ·Fn10103(SB),$96-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
AI	AL,(D);A$24,I;B D,(c);A I,8a;O ·gcasmFwdFn38022(SB);C 16a,D;A	D,72a
B	m+0(FP),F
B	32(F),G;E	4(D),H;B$0,(G)(H*1);A	D,H;A$8450068,(G)(H*1);E	12(D),H;B$0,(G)(H*1);E	20(D),H;A$0,(G)(H*1);B	F,D;A$20,I;B D,(c);A I,8a;O ·gcasmFwdFn38022(SB);C 16a,D;A	D,60a
B	m+0(FP),F
B	32(F),G;E	4(D),H;A$4,(G)(H*1);A	D,H;A$8939413,(G)(H*1);B	F,D;A$8571982,I;A$6,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn9952(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;A	60a,H;E	16(H),M;A$0,(G)(M*1);E	12(H),M;A$0,(G)(M*1);E	8(H),M;A	D,(G)(M*1);A	72a,M;E	8(M),N;A	N,D;U	a1;a0:E	12(S),N;a1:A	N,N;A(N)(G*1),S;J	S,S;R	a0;A	D,76a;A	H,(G)(N*1);B	F,D;A$20,I;B D,(c);A I,8a;O ·gcasmFwdFn38022(SB);C 16a,D;A	D,56a
B	m+0(FP),F
B	32(F),G;E	4(D),H;A$2,(G)(H*1);A	D,H;A$9021539,(G)(H*1);B	F,D;A$9436744,I;A$1,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn9952(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;A	56a,H;E	16(H),M;A$0,(G)(M*1);E	12(H),M;A$0,(G)(M*1);E	8(H),M;A	D,(G)(M*1);A	76a,M;U	a3;a2:E	12(N),M;a3:A	M,M;A(M)(G*1),N;J	N,N;R	a2;A	H,(G)(M*1)
A	l0+8(FP),H
A	H,H;A(H)(G*1),M;T$12,M;U	a5;a4:E	16(N),M;a5:A	M,M;A(M)(G*1),N;J	N,N;R	a4;B	H,80a;A	72a,H;A	H,(G)(M*1);B	F,D;A$24,I;B D,(c);A I,8a;O ·gcasmFwdFn38022(SB);C 16a,D;A	D,68a
B	m+0(FP),F
B	32(F),G;E	4(D),H;B$0,(G)(H*1);A	D,H;A$8450068,(G)(H*1);E	12(D),H;B$0,(G)(H*1);E	20(D),H;A$0,(G)(H*1);B	F,D;A$20,I;B D,(c);A I,8a;O ·gcasmFwdFn38022(SB);C 16a,D;A	D,52a
B	m+0(FP),F
B	32(F),G;E	4(D),H;A$4,(G)(H*1);A	D,H;A$8939413,(G)(H*1);B	F,D;A$8572040,I;A$12,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn9952(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;A	52a,H;E	16(H),M;A$0,(G)(M*1);E	12(H),M;A$0,(G)(M*1);E	8(H),M;A	D,(G)(M*1);A	68a,M;E	8(M),N;A	N,D;U	a7;a6:E	12(S),N;a7:A	N,N;A(N)(G*1),S;J	S,S;R	a6;A	D,76a;A	H,(G)(N*1);B	F,D;A$20,I;B D,(c);A I,8a;O ·gcasmFwdFn38022(SB);C 16a,D;A	D,48a
B	m+0(FP),F
B	32(F),G;E	4(D),H;A$2,(G)(H*1);A	D,H;A$9021539,(G)(H*1);B	F,D;A$9426750,I;A$1,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn9952(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;A	48a,H;E	16(H),M;A$0,(G)(M*1);E	12(H),M;A$0,(G)(M*1);E	8(H),M;A	D,(G)(M*1);A	76a,M;U	a9;a8:E	12(N),M;a9:A	M,M;A(M)(G*1),N;J	N,N;R	a8;A	H,(G)(M*1);B	80a,H;A(H)(G*1),M;T$12,M;U	ab;aa:E	16(N),M;ab:A	M,M;A(M)(G*1),N;J	N,N;R	aa;A	68a,H;A	H,(G)(M*1);B	F,D;A$24,I;B D,(c);A I,8a;O ·gcasmFwdFn38022(SB);C 16a,D;A	D,64a
B	m+0(FP),F
B	32(F),G;E	4(D),H;B$0,(G)(H*1);A	D,H;A$8450068,(G)(H*1);E	12(D),H;B$0,(G)(H*1);E	20(D),H;A$0,(G)(H*1);B	F,D;A$20,I;B D,(c);A I,8a;O ·gcasmFwdFn38022(SB);C 16a,D;A	D,44a
B	m+0(FP),F
B	32(F),G;E	4(D),H;A$4,(G)(H*1);A	D,H;A$8939413,(G)(H*1);B	F,D;A$8539279,I;A$22,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn9952(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;A	44a,H;E	16(H),M;A$0,(G)(M*1);E	12(H),M;A$0,(G)(M*1);E	8(H),M;A	D,(G)(M*1);A	64a,M;E	8(M),N;A	N,D;U	ad;ac:E	12(S),N;ad:A	N,N;A(N)(G*1),S;J	S,S;R	ac;A	D,76a;A	H,(G)(N*1);B	F,D;A$20,I;B D,(c);A I,8a;O ·gcasmFwdFn38022(SB);C 16a,D;A	D,40a
B	m+0(FP),F
B	32(F),G;E	4(D),H;A$2,(G)(H*1);A	D,H;A$9021539,(G)(H*1);B	F,D;A$9413394,I;A$1,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn9952(SB);C 16a,D
B	m+0(FP),F
B	32(F),F;A	40a,G;E	16(G),H;A$0,(F)(H*1);E	12(G),H;A$0,(F)(H*1);E	8(G),H;A	D,(F)(H*1);A	76a,H;U	af;ae:E	12(I),H;af:A	H,D;A(D)(F*1),I;J	I,I;R	ae;A	G,(F)(D*1);B	80a,D;A(D)(F*1),D;T$12,D;U	ah;ag:E	16(G),D;ah:A	D,D;A(D)(F*1),G;J	G,G;R	ag;A	64a,G;A	G,(F)(D*1)
Y

TEXT ·Fn10166(SB),$112-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
AI	AL,(D);J	F,F;R	a0;B	32(D),G;k	·_consts+600(SB),G;A(G),G;J	G,G;R	a1;V	M,M;U	a4;a0:A	F,G;a1:A	G,64a;A	G,I;A$9510910,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn38005(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;A	64a,M;E(M)(D*1),I;A	I,M;Q(M)(H*1),M;J	M,M;R	a2;B	·_consts+600(SB),F;A$0,(H)(F*1);B	G,D
A	l0+8(FP),I
V	M,M;U	a4;a2:A	I,76a;B	G,D;A$9510910,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn37992(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;A	76a,M;E(D)(M*1),N;A	N,N;Q(N)(H*1),S;J	S,S;X	a3;B	·_consts+600(SB),F;E(D)(M*1),S;E	1(S),S;A	S,(H)(F*1);v$0,(H)(N*1);B	G,D
A	l0+8(FP),I
U	a4;a3:B	·_consts+600(SB),F;A$0,(H)(F*1);B	G,D
A	l0+8(FP),I
a4:J	M,M;R	a7;a5:
Y
a6:B	F,D;a7:A	M,68a;A	M,I;B D,(c);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;A	68a,I;A	I,H;U	a9;a8:A	M,I;a9:E	1(I),M;A	I,N;Q(N)(G*1),N;K	N,$9;R	aa;A	M,I;U	a9;aa:K	N,$32;X	a8;E(H)(D*1),N;E-1(N),N;T	D,H;K	I,N;AH	ak;ab:A	I,80a;A	H,H;v$0,(G)(H*1);B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,D;A	D,84a;E	1(D),I;A	I,60a
B	m+0(FP),D
B D,(c);A I,8a;O ·gcasmFwdFn38022(SB);C 16a,D;A	D,56a
B	m+0(FP),F
B	32(F),G;J	D,D;X	ac;A	84a,H;K	H,$-1;X	ac;B	G,96a;A	D,I;A	60a,M;B	F,D;A	80a,F;B D,(c);A I,8a;A F,12a;A M,16a;O Hp12(SB)
B	m+0(FP),F
B	96a,G;ac:
A	l0+8(FP),H
E	4(H),M;A	M,92a;T$12,H;A	H,88a;A(M)(G*1),G;A	G,52a;B	F,D;A$12,I;B D,(c);A I,8a;O ·gcasmFwdFn38022(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;A	D,H;A	56a,M;A	M,(G)(H*1);A	88a,H;A(H)(G*1),M;J	M,M;R	ad;E	4(D),N;B$0,(G)(N*1)
A	l0+8(FP),N
A	N,S;A	D,(G)(S*1);A	92a,S;A	D,(G)(S*1);U	ae;ad:E	4(D),N;A	52a,S;A	S,(G)(N*1);E	8(S),N;A(N)(G*1),S;E	8(D),P;A	S,(G)(P*1);J	S,S
A	l0+8(FP),P
A	P,W;u	S,P;E	4(P),S;A	D,(G)(S*1);A	D,(G)(N*1);A	W,N;ae:t	M;A	M,(G)(H*1);B	·_consts+600(SB),H;A(G)(H*1),I;J	I,I;R	af;V	M,M;U	ai;af:A	I,48a;B	F,D;A$9510910,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn38005(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;A	48a,M;E(M)(D*1),I;A	I,M;Q(M)(H*1),M;J	M,M;R	ag;B	·_consts+600(SB),F;A$0,(H)(F*1);B	G,F
A	l0+8(FP),N
V	M,M;U	ai;ag:A	I,72a;B	G,D;A$9510910,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn37992(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;A	72a,M;E(D)(M*1),N;A	N,N;Q(N)(H*1),S;J	S,S;X	ah;B	·_consts+600(SB),F;E(D)(M*1),S;E	1(S),S;A	S,(H)(F*1);v$0,(H)(N*1);B	G,F
A	l0+8(FP),N
U	ai;ah:B	·_consts+600(SB),F;A$0,(H)(F*1);B	G,F
A	l0+8(FP),N
ai:J	M,M;R	a6;U	a5;aj:A	H,N;ak:A	N,H;Q(H)(G*1),H;K	H,$32;AU	R9B;Q	R9B,S;K	H,$9;AU	SIB;Q	SIB,H;J	S,H;R	al;E-1(N),H;K	I,H;AH	aj;A	M,H;U	ab;al:E	1(N),H;U	ab

TEXT ·Fn10289(SB),$64-12
L
B m+0(FP),D
A	80(D),G;A	96(D),H;A	G,N;r	H,G;K	G,$65536;AN	a0;O Hp13(SB);U	a6;a0:B	32(D),G;E-32(N),H;A	H,80(D);B	·_consts+608(SB),H;A(G)(H*1),H;K	H,$-1;X	a1;B	·_consts+616(SB),H;t(G)(H*1);B	·_consts+624(SB),H;t(G)(H*1);a1:
B	D,m+0(FP)
B	·_consts+632(SB),H;A(G)(H*1),I;T$48,I;A$8762152,F;A$4,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13251(SB);C 24a,D
B	m+0(FP),G
B	32(G),H;A	D,N;A(N)(H*1),N;T$36,N;A(N)(H*1),N;B	·_consts+640(SB),S;A	N,(H)(S*1);B	·_consts+632(SB),N;A(H)(N*1),I;T$48,I;B	G,D;A$8792038,F;A$3,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13251(SB);C 24a,D
B	m+0(FP),G
B	32(G),H;A	D,N;A(N)(H*1),N;T$36,N;A(N)(H*1),N;B	·_consts+648(SB),S;A	N,(H)(S*1);B	·_consts+656(SB),N;A(N)(H*1),H;J	H,H;X	a2;B	64(G),M;C	H,H;j	M,H;y	a5;B	56(G),M;AA$4,H;B(M)(H*1),D;B	8(M)(H*1),H;B	Ty0(SB),I;j	D,I;R	a4;B(H),F;B	G,D;B	H,G;n$-32;O	F;n$32
B	m+0(FP),F
K	40(F),$0;X	a3;V	D,D
A D,r0+8(FP)
Y
a2:B	G,F;V	D,D;a3:T$32,80(F)
A D,r0+8(FP)
Y
a4:B	Ty1(SB),F;O	Tsig(SB);a5:O	Tbnd(SB);a6:U	a6

TEXT ·Fn10348(SB),$80-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	80(D),H;A	H,60a;E-32(H),N;A	N,80(D);E	28(I),S;A(S)(G*1),S;E	24(I),P;Q(G)(P*1),P;B	·_consts+664(SB),W;A(W)(G*1),W;E-28(H),Z;A	W,(G)(Z*1);A	N,W;E-12(H),Z;A	Z,(G)(W*1);E-24(H),W;E-4(H),Z;A	Z,(G)(W*1);E-20(H),W;E-8(H),Z;A	Z,(G)(W*1);E	16(I),G;K	P,$8;A$0,F;Ac	G,F;A	S,I;A$8603560,M;A	N,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn11539(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a3;K	D,$-1;X	a4;B	32(G),H;A	60a,N;E-12(N),S;A(H)(S*1),S;A(S)(H*1),S;T$-8,S;A	S,S;A(S)(H*1),I;J	I,I;X	a2;E-4(N),S;A(S)(H*1),F;J	F,F;R	a0;V	D,D;U	a1;a0:A	I,64a;A	F,68a;B	G,D;A	F,I;B D,(c);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,D;J	D,D;A$0,F;Aa	D,F
B	m+0(FP),G
A	64a,I;A	F,D;A	68a,F;a1:A	D,M;B	G,D;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn16100(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a3;B	32(G),F
A	l1+12(FP),I
T$8,I;K	D,$-1;A$3,D;A$2,H;Ac	H,D;A	D,(F)(I*1);U	a4;a2:B	G,D;V	I,I;A$8520852,F;A	I,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;X	a4;a3:
Y
a4:A	60a,D;A	D,80(G)
Y

TEXT ·Fn10599(SB),$176-36
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),N
C l5+28(FP),S
A	80(D),P;A	96(D),W;A	P,Z;r	W,P;K	P,$65536;AN	a0;O Hp13(SB);U	a7;a0:B	32(D),P;E-16(Z),W;A	W,80(D);E	136(I),W;A(W)(P*1),W;E	556(W),d;A(P)(d*1),d;k	d,P;C(P),P;B	64(D),d;j	d,P;y	a6;B	56(D),d;AA$4,P;B(P)(d*1),q;B	8(P)(d*1),G;B	Ty2(SB),P;j	q,P;R	a5
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
A	S,l5+28(FP)
A	Z,164a;B(G),F;A	W,I;n$-72;O	F;n$72
B	m+0(FP),D
K	40(D),$0;R	a1;B	32(D),H
A	l0+8(FP),M
E	88(M),N;A(N)(H*1),I;E	24(I),N;A(N)(H*1),N;T$4,N;k	N,H;C(H),H;B	64(D),N;j	N,H;y	a4;B	56(D),N;AA$4,H;B(H)(N*1),S;B	8(H)(N*1),G;B	Ty2(SB),H;j	S,H;R	a3;B(G),F;n$-72;O	F;n$72
B	m+0(FP),D
K	40(D),$0;R	a1
A	l0+8(FP),F
E	80(F),G;A	G,160a;E	724(F),G;A	G,156a;T$40,F;A	F,152a;A	164a,F;E-8(F),G;A	G,148a;T$-8,F;A	F,144a
A	l3+20(FP),F
J	F,F;A$9844351,I;u	F,I;A	I,140a;B D,(c);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;A	160a,H;B(H)(G*1),H;A	156a,M;A(M)(G*1),M;T$20,M;A(M)(G*1),W;A	152a,M;B(M)(G*1),M;A	148a,N;B	M,(G)(N*1);A$0,72a;B	H,80a
A	l4+24(FP),G
A	G,88a;A$1,92a
A	l1+12(FP),G
J	G,G;A$9844351,M;u	G,M
A	l2+16(FP),G
J	G,G;A$9844351,H;u	G,H;A$0,G
A	l5+28(FP),N
u	N,G
A	l0+8(FP),I
A	140a,N;A	D,S;A	144a,P;B	F,D;A	M,F;A	H,M;A	G,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;A S,28a;A P,32a;A W,36a;A 72a,Z;A Z,40a;B 80a,Z;B Z,48a;A 88a,Z;A Z,56a;A 92a,Z;A Z,60a;O ·gcasmFwdFn10541(SB);C 64a,D
B	m+0(FP),F
K	40(F),$0;X	a2;a1:V	D,D
A D,r0+32(FP)
Y
a2:A	164a,G;A	G,80(F)
A D,r0+32(FP)
Y
a3:B	S,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a4:O	Tbnd(SB);a5:B	q,D;B	P,I;B	Ty1(SB),F;O	Tsig(SB);a6:O	Tbnd(SB);a7:AP	D,D;U	a7

TEXT ·Fn10753(SB),$32-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(D),N;A	96(D),S;A	N,P;r	S,N;B	32(D),S;K	N,$65536;AN	a0;O Hp13(SB);U	ac;a0:E-32(P),N;A	N,80(D);J	I,I;X	a6;A	I,N;A(N)(S*1),N;J	N,N;X	a6;J	F,F;R	a1;A	M,F;Q(S)(F*1),F;E	652(N),G;k	S,G;J	F,F;AU(G);V	F,F;U	a7;a1:
B	D,m+0(FP)
K	F,$1;R	a3;A	M,P;A(S)(P*1),P;K	P,$1;AT	a2;E	16(N),F;A	P,G;B	G,(S)(F*1);V	F,F;U	a7;a2:T$88,N;A(S)(N*1),I;E	556(I),N;A(S)(N*1),N;T$4,N;k	S,N;C(N),N;B	64(D),S;j	S,N;y	ab;B	56(D),S;AA$4,N;B(N)(S*1),P;B	8(N)(S*1),G;B	Ty3(SB),N;j	P,N;R	aa;B(G),N;A$2054,F;A$9431854,M;A$9035444,H;O	N
B	m+0(FP),N
K	40(N),$0;R	a4;B	N,D;A$1,F;U	a7;a3:T$88,N;A(S)(N*1),I;E	556(I),N;A(S)(N*1),N;T$4,N;k	S,N;C(N),N;B	64(D),S;j	S,N;y	a9;B	56(D),S;AA$4,N;B(N)(S*1),P;B	8(N)(S*1),G;B	Ty3(SB),N;j	P,N;R	a8;B(G),N;A$2054,F;A$9431854,M;A$9035444,H;O	N
B	m+0(FP),N
K	40(N),$0;X	a5;a4:V	D,D
A D,r0+24(FP)
Y
a5:B	N,D;a6:A$1,F;a7:T$32,80(D);A	F,D
A D,r0+24(FP)
Y
a8:B	P,D;B	N,I;B	Ty1(SB),F;O	Tsig(SB);a9:O	Tbnd(SB);aa:B	P,D;B	N,I;B	Ty1(SB),F;O	Tsig(SB);ab:O	Tbnd(SB);ac:U	ac

TEXT ·Fn10800(SB),$88-20
L
B m+0(FP),D
C l0+8(FP),I
A	80(D),F;A	96(D),G;A	F,H;r	G,F;K	F,$65536;AN	a0;O Hp13(SB);U	ac;a0:
B	D,m+0(FP)
A	I,l0+8(FP)
B	32(D),F;E-32(H),G;A	G,80(D);B	·_consts+672(SB),G;B	·_consts+680(SB),H;A(H)(F*1),I;A(G)(F*1),F;A	F,48a;B D,(c);A I,8a;O ·gcasmFwdFn10547(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a3;J	D,D;R	a1;V	D,D;U	a5;a1:B	32(F),H;E	8(D),M;k	M,H;C(H),H;B	64(F),N;j	N,H;y	ab;B	56(F),N;AA$4,H;B(H)(N*1),S;B	8(H)(N*1),G;B	Ty4(SB),I;j	S,I;R	aa;A	D,60a;A	M,68a;A	48a,H;z$2,H;A	H,64a;T$140,H;A	H,52a;B(G),M;A	D,I;B	F,D;A	H,F;n$-24;O	M;n$24
B	m+0(FP),H
B	32(H),M;K	40(H),$0;R	a3;A	D,56a;A	64a,N;K	N,$-140;X	a2;B	M,72a;A	D,I;V	F,F;A	52a,M;B	H,D;B D,(c);A I,8a;A F,12a;A M,16a;O Hp20(SB);A	56a,D
B	m+0(FP),H
B	72a,M;a2:A	68a,N;k	N,M;C(M),M;B	64(H),N;j	N,M;y	a9;B	56(H),N;AA$4,M;B(M)(N*1),S;B	8(M)(N*1),G;B	Ty4(SB),I;j	S,I;R	a8;B(G),M
A	l0+8(FP),F
A	F,N;z$4,N;B	H,D;A	60a,I;A	N,F;n$-24;O	M;n$24
B	m+0(FP),H
K	40(H),$0;R	a3;B	32(H),M;A	56a,N;E	32(N),S;A	60a,P;A	P,(M)(S*1);E	16(N),S;v$0,(M)(S*1);E	12(N),S;A	D,(M)(S*1);E	8(N),S
A	l0+8(FP),W
A	W,(M)(S*1);B	·_consts+688(SB),S;k	S,M;C(M),M;B	64(H),S;j	S,M;y	a7;B	56(H),S;AA$4,M;B(M)(S*1),D;B	8(M)(S*1),G;B	Ty0(SB),I;j	D,I;R	a6;B(G),F;B	H,D;n$-24;O	F;n$24
B	m+0(FP),F
K	40(F),$0;X	a4;a3:V	D,D
A D,r0+16(FP)
Y
a4:B	32(F),G;B	G,72a;A	56a,I;T$36,I;A$104,M;A	D,G;B	F,D;A	G,F;B D,(c);A I,8a;A F,12a;A M,16a;O Hp12(SB);A	60a,G;A	G,H;B	72a,N;A(N)(H*1),H;A(H)(N*1),H;T$4,G;A	H,(N)(G*1)
B	m+0(FP),F
A	56a,D;a5:T$32,80(F)
A D,r0+16(FP)
Y
a6:B	Ty1(SB),F;O	Tsig(SB);a7:O	Tbnd(SB);a8:B	S,D;B	Ty1(SB),F;O	Tsig(SB);a9:O	Tbnd(SB);aa:B	S,D;B	Ty1(SB),F;O	Tsig(SB);ab:O	Tbnd(SB);ac:U	ac

TEXT ·Fn10911(SB),$96-20
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),G;A	80(D),H;A	H,72a;E-16(H),S;A	S,80(D);E	20(I),S;A	S,84a;A(S)(G*1),I;A	I,76a;E-4(H),S;A	S,80a;A	I,(G)(S*1);T$20,I;T$-4,H;A$9137603,F;A$65673,M;V	N,N;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn11241(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;R	a1;J	D,D;R	a0;A$-1,D;U	a3;a0:B	32(G),N
A	l0+8(FP),S
E	36(S),P;E	24(S),W;E	12(S),Z;E	8(S),d;A	S,q;E	16(S),F;E	4(S),I;T$28,S;B$0,(N)(S*1);A$0,(N)(P*1);A	84a,P;B	G,H;A	76a,G;A	G,(N)(P*1);A	80a,G;A(G)(N*1),G;A	G,(N)(W*1);A$8447,(N)(Z*1);A$8448,(N)(d*1);A	D,(N)(q*1);A$8449,(N)(F*1);A$0,(N)(I*1);v$2,(N)(S*1);E	80(D),G;g(N)(G*1),S;AM$16,S;AG	S,(N)(G*1);A	D,I;A$2,F;V	M,M;B	H,D;A	M,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·Fn11214(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;X	a2;a1:V	D,D
A D,r0+16(FP)
Y
a2:V	D,D;a3:A	72a,F;A	F,80(G)
A D,r0+16(FP)
Y

TEXT ·Fn10925(SB),$88-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;K	F,$1;R	a0;E	38(I),N;Q(G)(N*1),N;J	N,N;X	a0;A$24,F;U	a1;a0:A$20,F;a1:
B	D,m+0(FP)
E(F)(I*1),N;A	N,N;A(N)(G*1),I;J	I,I;R	a2;B	G,N;A$1,D
B	m+0(FP),G
U	ae;a2:A	I,68a;E	16(I),N;A	N,76a;A(N)(G*1),G;K	G,$2;R	a4;T$20,I;A$2,F;A$8746113,M;A	F,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn13678(SB);C 24a,D
B	m+0(FP),G
B	32(G),N;J	D,D;R	a3;A$1,D;U	ae;a3:A	76a,S;A(S)(N*1),N;B	G,D;A	68a,I;A	N,G;A	S,N;a4:K	G,$3;R	a6;T$20,I;A$3,F;A$8578816,M;A	F,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn13678(SB);C 24a,D
B	m+0(FP),G
B	32(G),N;J	D,D;R	a5;A$1,D;U	ae;a5:A	76a,S;A(S)(N*1),N;B	G,D;A	68a,I;A	N,G;A	S,N;a6:K	G,$4;R	a8;T$20,I;A$4,F;A$8879606,M;A	F,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn13678(SB);C 24a,D
B	m+0(FP),G
B	32(G),N;J	D,D;R	a7;A$1,D;U	ae;a7:A	76a,S;A(S)(N*1),N;B	G,D;A	68a,I;A	N,G;A	S,N;a8:K	G,$6;R	ac;T$20,I;A	I,72a;A$6,F;A$8636954,M;A	F,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn13678(SB);C 24a,D
B	m+0(FP),G
B	32(G),N;J	D,D;R	a9;A$2,D;U	ae;a9:A	76a,S;A(N)(S*1),N;K	N,$6;X	aa;B	G,D;A	68a,I;U	ac;aa:B	G,D;A	72a,I;A$6,F;A$8453718,M;A	F,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn13678(SB);C 24a,D;J	D,D;R	ab
B	m+0(FP),D
B	32(D),G;B	G,N;A$1,D
B	m+0(FP),G
U	ae;ab:
B	m+0(FP),D
A	68a,I;ac:T$20,I;B D,(c);A I,8a;O ·gcasmFwdFn37969(SB);B 16a,D;Q	AL,F;j	F,$2;y	ad;A$1,D;ad:
B	m+0(FP),H
B	32(H),G;B	G,N;B	H,G;ae:A	D,64a;k	·_consts+696(SB),N;A(N),I;A	I,60a;B	G,D;A$8816925,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn37990(SB);C 16a,D;J	D,D;R	af;A$1,G;U	ah;af:
B	m+0(FP),D
A	60a,I;A$8817765,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn37990(SB);C 16a,D;J	D,D;R	ag;A$1,G;U	ah;ag:
B	m+0(FP),D
A	60a,I;A$8861825,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn37990(SB);C 16a,D;J	D,D;AY	DL;Q	DL,G;ah:A	64a,H;Q	SIB,H;K	H,$1;R	aj;J	G,G;X	ai
B	m+0(FP),D
A$9181679,I;A$6,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn10962(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	am
Y
ai:
B	m+0(FP),D
A$8768012,I;A$2,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn10962(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	am
Y
aj:K	H,$2;R	al;J	G,G;X	ak
B	m+0(FP),D
A$9224920,I;A$6,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn10962(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	am
Y
ak:
B	m+0(FP),D
A$8768012,I;A$2,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn10962(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	am
Y
al:
B	m+0(FP),D
A$8867569,I;A$3,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn10962(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;X	an;am:
Y
an:
Y

TEXT ·Fn11034(SB),$88-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(D),G;A	G,56a;T$-16,G;A	G,64a;A	G,80(D);A	F,I;B D,(c);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,D;K	D,$2;AD	a1
B	m+0(FP),G
B	32(G),H;J	D,D;R	a0;B	·_consts+16(SB),N;A(N)(H*1),N;U	a2;a0:
A	l1+12(FP),S
A	S,S;Q(H)(S*1),S;B	·_consts+512(SB),P;E(P)(S*4),S;A	S,S;A(S)(H*1),N;U	a2;a1:A	D,68a;A	D,I;A$1,F;A$24,M
B	m+0(FP),D
B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11465(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a3;A	D,60a;B	32(G),H;B	H,72a;E	16(D),N;A	68a,M;A	M,(H)(N*1);E	8(D),N;B$0,(H)(N*1);A	D,N;B$94489280513,S;B	S,(H)(N*1);E	20(D),I;B	G,D
A	l1+12(FP),F
B D,(c);A I,8a;A F,12a;A M,16a;O Hp12(SB);A	68a,G;A	60a,N;E(N)(G*1),G;E	20(G),G;A	G,G;B	72a,H;v$0,(H)(G*1)
B	m+0(FP),G
a2:A	64a,F;A	F,S;A	N,(H)(S*1);T$4,N;A(N)(H*1),N;A	56a,S;T$-8,S;J$64,N;A$262,N;A$6,P;u	P,N;A	N,(H)(S*1);B	G,D
A	l0+8(FP),I
A	l2+16(FP),M
B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11035(SB)
B	m+0(FP),G
K	40(G),$0;X	a4;a3:
Y
a4:A	56a,D;A	D,80(G)
Y

TEXT ·Fn11050(SB),$112-12
L
B m+0(FP),D
C l0+8(FP),I
A	80(D),G;A	G,60a;T$-16,G;A	G,92a;A	G,80(D);A$9166596,F;A$10,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13251(SB);C 24a,D;J	D,D;R	a0
B	m+0(FP),G
U	a9;a0:
B	m+0(FP),D
B D,(c);O ·gcasmFwdFn37763(SB)
B	m+0(FP),D
A$9166596,I;A$61,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn37989(SB);C 16a,D;K	D,$9166596;X	a4
B	m+0(FP),G
B	32(G),H;B	·_consts+704(SB),N;E(N)(D*1),N;E-9166596(N),N;A	N,N;Q(N)(H*1),N;J	N,N;R	a3;B	·_consts+712(SB),N;A(N)(H*1),N;J	N,N;X	a2;A	N,S;A(S)(H*1),H;J	H,H;X	a1;A	D,64a;E-9166596(D),M;A	M,76a;T$4,N;U	ab;a1:V	D,D;U	a5;a2:V	D,D;U	a5;a3:V	D,D;U	a5;a4:V	D,D;a5:J	D,D;R	a6
B	m+0(FP),D
A	l0+8(FP),I
A$9166596,F;A$10,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13311(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;X	a9;U	a8;a6:A	D,80a;A	D,I
B	m+0(FP),D
B D,(c);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,D;A	D,88a;E	28(D),I;l$-8,I
B	m+0(FP),D
B D,(c);A I,8a;O ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a8;B	32(F),G;E	16(D),N;A	88a,M;A	M,(G)(N*1);E	8(D),N;B$0,(G)(N*1);A	D,N;B$94489280513,S;B	S,(G)(N*1);J	M,M;X	a7;A	D,84a;B	G,96a;E	20(D),I;B	F,D;A	80a,F;B D,(c);A I,8a;A F,12a;A M,16a;O Hp12(SB);A	84a,D
B	m+0(FP),F
B	96a,G;A	88a,M;a7:E(D)(M*1),N;E	20(N),N;A	N,N;v$0,(G)(N*1);A	60a,N;T$-8,N;A$262,(G)(N*1);A	92a,H;A	H,N;A	D,(G)(N*1);B	F,D
A	l0+8(FP),I
A$9166596,F;A$10,M;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn13293(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;X	a9;a8:
Y
a9:A	60a,D;A	D,80(G)
Y
aa:T$4,S;A	76a,M;A	S,N;ab:A	H,72a;A	N,68a;B	G,D;A$9166596,I;A	H,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn38000(SB);C 24a,D
B	m+0(FP),G
B	32(G),H;J	D,D;R	ac;A	64a,N;A	72a,S;E(S)(N*1),P;E-9166596(P),P;A	P,P;Q(P)(H*1),P;K	P,$61;R	ad;U	ae;ac:A	64a,N;ad:A	68a,S;A	S,P;A(P)(H*1),H;J	H,H;R	aa;U	af;ae:E(S)(N*1),D;E-9166595(D),D;U	a5;af:V	D,D;U	a5

TEXT ·Fn11214(SB),$32-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
A	80(D),N;A	96(D),S;A	N,P;r	S,N;K	N,$65536;AN	a0;O Hp13(SB);U	ab;a0:B	32(D),N;E-32(P),S;A	S,80(D);A	I,S;A(S)(N*1),S;T$32,S;A(S)(N*1),S;J	S,S;X	a2;B	64(D),N;C	S,S;j	N,S;y	aa;B	56(D),N;AA$4,S;B(N)(S*1),P;B	8(N)(S*1),G;B	Ty5(SB),N;j	P,N;R	a9
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
B(G),N;O	N
B	m+0(FP),N
K	40(N),$0;R	a1;K	D,$-2;R	a7;B	32(N),F;B	N,D
A	l0+8(FP),I
A	l2+16(FP),M
B	F,N
A	l1+12(FP),F
U	a2;a1:V	D,D
A D,r0+24(FP)
Y
a2:K	F,$2;R	a5;E	100(I),F;A(N)(F*1),G;J	M,M;R	a3;AM$2,G;A	G,(N)(F*1);V	G,G;U	a8;a3:AE$1,G;AH	a4;B	D,N;V	D,D;U	a7;a4:l$-3,G;A	G,(N)(F*1);B	D,N;V	D,D;U	a7;a5:K	F,$5;R	a6;E	152(I),F;A(N)(F*1),G;A	M,(N)(F*1);K	G,$2147483647;A$2147483647,F;Au	F,G;U	a8;a6:B	D,N;A$-2,D;a7:A	D,G;B	N,D;a8:T$32,80(D);A	G,D
A D,r0+24(FP)
Y
a9:B	P,D;B	N,I;B	Ty1(SB),F;O	Tsig(SB);aa:O	Tbnd(SB);ab:AP	D,D;U	ab

TEXT ·Fn11263(SB),$104-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
A	80(D),F;A	F,72a;T$-16,F;A	F,80a;E	4(I),G;k	32(D),G;A	F,80(D);A(G),F;A	F,76a;B D,(c);O ·gcasmFwdFn11438(SB);C 8a,D
B	m+0(FP),F
K	40(F),$0;R	a1;A	D,84a;B	32(F),G;E	16(D),S;A$12,(G)(S*1);E	8(D),S;B$0,(G)(S*1);A	D,S;B	S,88a;B$94489280513,P;B	P,(G)(S*1);E	32(D),S;v$0,(G)(S*1);B	·_consts+720(SB),S;B(G)(S*1),S;E	20(D),P;B	S,(G)(P*1);B	·_consts+728(SB),S;A(S)(G*1),S;E	28(D),P;A	S,(G)(P*1);A	76a,S;T$8,S;A(S)(G*1),I;A	80a,M;V	H,H;A	H,N;A	D,G;B	F,D;A	G,F;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn12025(SB);C 32a,D
B	m+0(FP),D
K	40(D),$0;R	a1;B	32(D),F;A	84a,I;E	4(I),G;Q(F)(G*1),G;AE$6,G;AH	a0;B	88a,G;A(G)(F*1),H;E-1(H),M;A	M,(F)(G*1);K	H,$1;R	a0;B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;R	a1;a0:A	80a,I;B D,(c);A I,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),D
K	40(D),$0;R	a1;A	76a,I;T$8,I;B D,(c);A I,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),D
K	40(D),$0;R	a1;B	32(D),F;A	76a,I;E	16(I),G;A$0,(F)(G*1);B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;X	a2;a1:V	D,D
A D,r0+16(FP)
Y
a2:A	72a,G;A	G,80(F);V	D,D
A D,r0+16(FP)
Y

TEXT ·Fn11271(SB),$104-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
A	80(D),F;A	F,72a;T$-16,F;A	F,80a;E	4(I),G;k	32(D),G;A	F,80(D);A(G),F;A	F,76a;B D,(c);O ·gcasmFwdFn11438(SB);C 8a,D
B	m+0(FP),F
K	40(F),$0;R	a1;A	D,84a;B	32(F),G;E	16(D),S;A$12,(G)(S*1);E	8(D),S;B$0,(G)(S*1);A	D,S;B	S,88a;B$94489280513,P;B	P,(G)(S*1);E	32(D),S;v$0,(G)(S*1);B	·_consts+736(SB),S;B(G)(S*1),S;E	20(D),P;B	S,(G)(P*1);B	·_consts+744(SB),S;A(S)(G*1),S;E	28(D),P;A	S,(G)(P*1);A	76a,S;T$8,S;A(S)(G*1),I;A	80a,M;V	H,H;A	H,N;A	D,G;B	F,D;A	G,F;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn12025(SB);C 32a,D
B	m+0(FP),D
K	40(D),$0;R	a1;B	32(D),F;A	84a,I;E	4(I),G;Q(F)(G*1),G;AE$6,G;AH	a0;B	88a,G;A(G)(F*1),H;E-1(H),M;A	M,(F)(G*1);K	H,$1;R	a0;B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;R	a1;a0:A	80a,I;B D,(c);A I,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),D
K	40(D),$0;R	a1;A	76a,I;T$8,I;B D,(c);A I,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),D
K	40(D),$0;R	a1;B	32(D),F;A	76a,I;E	16(I),G;A$0,(F)(G*1);B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;X	a2;a1:V	D,D
A D,r0+16(FP)
Y
a2:A	72a,G;A	G,80(F);V	D,D
A D,r0+16(FP)
Y

TEXT ·Fn11314(SB),$168-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(D),G;B	G,152a;E	52(I),H;A(H)(G*1),H;A	H,120a;A	I,H;A(H)(G*1),H;T$68,H;A	H,140a;A(H)(G*1),G;A	F,D;r	G,D;A$7,I;A D,(c);A I,4a;O Hp38(SB);C 8a,D;A	120a,F;T	D,F;A	F,F
A	l0+8(FP),G
T$4,G
A	l2+16(FP),D
E	8(D),H;B	152a,M;A(H)(M*1),N;A(F)(M*1),F;A	F,96a;A(G)(M*1),G;A	G,108a;J	N,N;AS	a0;A	H,136a;A	N,68a;E	36(G),F;A(M)(F*1),F;A	D,G;r	F,G;A	G,D;A$36,I;A D,(c);A I,4a;O Hp38(SB);C 8a,D;A	108a,I;A	D,F;A	68a,M
B	m+0(FP),D
B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11401(SB)
B	m+0(FP),F
B	32(F),G
A	l2+16(FP),D
E	32(D),H;A$-1,(G)(H*1);A	136a,H;A$-1,(G)(H*1);A	96a,F;B	G,M;A	108a,G;a0:A	D,H;A(H)(M*1),N;J	N,N;AS	a3;E	4(D),S;A(M)(S*1),S;K	S,N;R	a1;E	24(D),N;A(M)(N*1),N;E	28(D),S;A	N,(M)(S*1);U	a2;a1:B	H,144a;A	N,84a;E	36(G),F;A(M)(F*1),F;A	D,G;r	F,G;A	G,D;A$36,I;A D,(c);A I,4a;O Hp38(SB);C 8a,D;A	108a,I;A	D,F;A	84a,M
B	m+0(FP),D
B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11401(SB)
B	m+0(FP),F
B	32(F),M
A	l2+16(FP),D
A	96a,F;A	108a,G;B	144a,H;a2:E	24(D),N;A$-1,(M)(N*1);A$-1,(M)(H*1);a3:E	4(D),H;A(M)(H*1),N;J	N,N;AS	a4;A	H,136a;A	N,64a;E	36(G),F;A(M)(F*1),F;A	D,G;r	F,G;A	G,D;A$36,I;A D,(c);A I,4a;O Hp38(SB);C 8a,D;A	108a,I;A	D,F;A	64a,M
B	m+0(FP),D
B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11401(SB)
B	m+0(FP),F
B	32(F),M
A	l2+16(FP),G
T$28,G;A$-1,(M)(G*1);A	136a,G;A$-1,(M)(G*1);A	96a,F;A	108a,G;a4:B	M,152a
A	l1+12(FP),H
E	4(H),N;A$-1,(M)(N*1);E	24(H),N;A$0,(M)(N*1);T$8,H;B$-1,(M)(H*1);T$4,F;A(M)(F*1),D;A	D,92a;E	36(G),F;A	F,136a;A(M)(F*1),F;A	F,116a;A	140a,F;A(M)(F*1),F;A	D,G;r	F,G;A	G,D;A$28,I;A D,(c);A I,4a;O Hp38(SB);C 8a,D;E(D)(D*8),F;A	F,132a;A	116a,G;E(G)(F*4),H;E	8(H),H;A	H,H;B	152a,M;A(M)(H*1),N;E(G)(F*4),D;A	D,104a;J	N,N;AS	a5;B	H,144a;A	N,60a;A	136a,F;A(M)(F*1),F;A	D,G;r	F,G;A	G,D;A$36,I;A D,(c);A I,4a;O Hp38(SB);C 8a,D;A	108a,I;A	D,F;A	60a,M
B	m+0(FP),D
B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11401(SB)
B	m+0(FP),F
B	32(F),M;A	132a,G;A	116a,H;E(H)(G*4),N;E	32(N),N;A	N,N;A$-1,(M)(N*1);B	144a,N;A$-1,(M)(N*1);A	104a,D;A	G,F;A	H,G;a5:A	D,H;A(M)(H*1),N;J	N,N;AS	a8;E(G)(F*4),S;E	4(S),S;A	S,S;A(M)(S*1),S;K	S,N;R	a6;E(G)(F*4),N;E	24(N),N;A	N,N;A(M)(N*1),N;E(G)(F*4),S;E	28(S),S;A	S,S;A	N,(M)(S*1);U	a7;a6:B	H,144a;A	N,80a;A	136a,F;A(M)(F*1),F;A	D,G;r	F,G;A	G,D;A$36,I;A D,(c);A I,4a;O Hp38(SB);C 8a,D;A	108a,I;A	D,F;A	80a,M
B	m+0(FP),D
B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11401(SB)
B	m+0(FP),F
B	32(F),M;A	104a,D;A	132a,F;A	116a,G;B	144a,H;a7:E(G)(F*4),N;E	24(N),N;A	N,N;A$-1,(M)(N*1);A$-1,(M)(H*1);a8:E(G)(F*4),H;E	4(H),H;A	H,H;A(M)(H*1),N;J	N,N;AN	a9
B	m+0(FP),F
U	aa;a9:B	H,144a;A	N,56a;A	136a,F;A(M)(F*1),F;r	F,D;A$36,I;A D,(c);A I,4a;O Hp38(SB);C 8a,D;A	108a,I;A	D,F;A	56a,M
B	m+0(FP),D
B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11401(SB)
B	m+0(FP),F
B	32(F),M;A	132a,G;A	116a,H;E(H)(G*4),G;E	28(G),G;A	G,G;A$-1,(M)(G*1);B	144a,G;A$-1,(M)(G*1);aa:A	92a,G;E	4(G),H;A$-1,(M)(H*1);E	24(G),H;A$0,(M)(H*1);T$8,G;B$-1,(M)(G*1);A	96a,G;E	32(G),H;A(H)(M*1),N;J	N,N;X	ab;A	H,128a;E	36(G),N;V	D,D;U	ae;ab:A$2,D;ac:E	12(G),F;A$0,(M)(F*1)
A D,r0+24(FP)
Y
ad:A	76a,N;T$4,N;A	G,D;ae:A	D,52a;A	N,76a;B	M,152a;A	N,F;A(M)(F*1),D;A	D,88a;A	136a,F;A(M)(F*1),F;A	F,112a;A	140a,F;A(M)(F*1),F;A	D,G;r	F,G;A	G,D;A$28,I;A D,(c);A I,4a;O Hp38(SB);C 8a,D;E(D)(D*8),F;A	F,132a;A	112a,G;E(G)(F*4),H;E	8(H),H;A	H,H;B	152a,M;A(M)(H*1),N;E(G)(F*4),D;A	D,100a;J	N,N;AS	af;B	H,144a;A	N,48a;A	136a,F;A(M)(F*1),F;A	D,G;r	F,G;A	G,D;A$36,I;A D,(c);A I,4a;O Hp38(SB);C 8a,D;A	108a,I;A	D,F;A	48a,M
B	m+0(FP),D
B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11401(SB)
B	m+0(FP),F
B	32(F),M;A	132a,G;A	112a,H;E(H)(G*4),N;E	32(N),N;A	N,N;A$-1,(M)(N*1);B	144a,N;A$-1,(M)(N*1);A	100a,D;A	G,F;A	H,G;af:A	D,H;A(M)(H*1),N;J	N,N;AS	ai;E(G)(F*4),S;E	4(S),S;A	S,S;A(M)(S*1),S;K	S,N;R	ag;E(G)(F*4),N;E	24(N),N;A	N,N;A(M)(N*1),N;E(G)(F*4),S;E	28(S),S;A	S,S;A	N,(M)(S*1);U	ah;ag:B	H,144a;A	N,72a;A	136a,F;A(M)(F*1),F;A	D,G;r	F,G;A	G,D;A$36,I;A D,(c);A I,4a;O Hp38(SB);C 8a,D;A	108a,I;A	D,F;A	72a,M
B	m+0(FP),D
B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11401(SB)
B	m+0(FP),F
B	32(F),M;A	100a,D;A	132a,F;A	112a,G;B	144a,H;ah:E(G)(F*4),N;E	24(N),N;A	N,N;A$-1,(M)(N*1);A$-1,(M)(H*1);ai:E(G)(F*4),H;E	4(H),H;A	H,H;A(M)(H*1),N;J	N,N;AN	aj
B	m+0(FP),F
U	ak;aj:B	H,144a;A	N,124a;A	136a,F;A(M)(F*1),F;r	F,D;A$36,I;A D,(c);A I,4a;O Hp38(SB);C 8a,D;A	108a,I;A	D,F;A	124a,M
B	m+0(FP),D
B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11401(SB)
B	m+0(FP),F
B	32(F),M;A	132a,G;A	112a,H;E(H)(G*4),G;E	28(G),G;A	G,G;A$-1,(M)(G*1);B	144a,G;A$-1,(M)(G*1);ak:A	88a,G;E	4(G),H;A$-1,(M)(H*1);E	24(G),H;A$0,(M)(H*1);T$8,G;B$-1,(M)(G*1);A	52a,G;t	G;A	128a,H;A(M)(H*1),N;K	N,G;AT	ad;E	2(N),D;A	96a,G;U	ac

TEXT ·Fn11334(SB),$80-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(D),G;A	96(D),H;A	G,N;r	H,G;B	32(D),H;K	G,$65536;AS	a3;E-32(N),G;A	G,80(D);K	F,I;X	a2;B	·_consts+752(SB),G;A(H)(G*1),G;E(F)(G*4),G;E	132(G),G;A	G,G;A(G)(H*1),G;A	G,N;A(N)(H*1),N;A	N,S;s$3,N;l$536870904,N;T	M,N;A	N,N;B(N)(H*1),P;A	S,W;BTQ	W,P;AH	a1;T$56,G;l$63,S;BTSQ	S,P;B	P,(H)(N*1);A(G)(H*1),G;J	G,G;X	a0
B	D,m+0(FP)
A	I,l0+8(FP)
A	M,l2+16(FP)
V	F,F;U	a6;a0:V	F,F;U	a5;a1:V	F,F;U	a5;a2:A$1,F;U	a5;a3:O Hp13(SB);a4:AP	D,D;U	a4;a5:T$32,80(D);A	F,D
A D,r0+24(FP)
Y
a6:A	G,N;A	80(D),S;A	96(D),P;A	S,W;r	P,S;A(H)(N*1),N;K	S,$65536;AS	ag;E-32(W),S;A	S,80(D);K	I,N;R	a7;A$1,N;U	ae;a7:B	·_consts+752(SB),S;A(H)(S*1),S;E(N)(S*4),N;E	132(N),N;A	N,N;A(N)(H*1),N;A	N,S;A(S)(H*1),S;A	S,P;s$3,S;l$536870904,S;T	M,S;A	S,S;B(H)(S*1),W;A	P,Z;BTQ	Z,W;AD	a8;V	N,N;U	ae;a8:T$56,N;l$63,P;BTSQ	P,W;B	W,(H)(S*1);A(H)(N*1),N;J	N,N;R	a9;V	N,N;U	ae;a9:A	G,68a;A	F,60a;V	S,S;U	ab;aa:
A	l0+8(FP),I
A	l2+16(FP),M
A	D,S;B	G,D;ab:A	N,64a;A	S,56a;A	N,G;A(H)(G*1),F;B D,(c);A I,8a;A F,12a;A M,16a;O ·Fn11334(SB);C 24a,D
B	m+0(FP),G
B	32(G),H;J	D,D;X	ac;A	64a,N;E	24(N),P;v$1,(H)(P*1);A$1,D;U	ad;ac:A	64a,N;A	56a,D;ad:T$16,N;A(N)(H*1),N;J	N,N;R	aa;A	60a,F;A	68a,G
A	l0+8(FP),I
A	l2+16(FP),M
A	D,N
B	m+0(FP),D
ae:T$32,80(D);J	N,N;X	af;E	24(G),N;v$1,(H)(N*1);A$1,F;af:T$16,G;A(H)(G*1),G;J	G,G;R	a6;U	a5;ag:O Hp13(SB);ah:AP	D,D;U	ah

TEXT ·Fn11380(SB),$88-12
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),F;A	I,G;A(G)(F*1),H;E	20(H),M;Q(M)(F*1),M;K	M,$92;R	a5
B	D,m+0(FP)
A	I,l0+8(FP)
B	G,64a;A	H,56a;E	16(H),G;A(G)(F*1),I;A	I,52a;T$27,I;l$-8,I;B D,(c);A I,8a;O ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a2;A	D,60a;B	32(F),G;A	52a,M;E-1(M),H;E	16(D),N;A	H,(G)(N*1);E	8(D),N;B$0,(G)(N*1);A	D,N;B$94489280513,S;B	S,(G)(N*1);K	M,$1;X	a0;B	G,72a;E	20(D),I;A	56a,G;T$21,G;B	F,D;A	G,F;A	H,M;B D,(c);A I,8a;A F,12a;A M,16a;O Hp12(SB);A	60a,D
B	m+0(FP),F
B	72a,G;A	52a,M;a0:E(D)(M*1),H;E	19(H),H;A	H,H;v$0,(G)(H*1)
A	l0+8(FP),H
E	9(H),M;Q(M)(G*1),M;J	M,M;R	a1;B	64a,M;U	a4;a1:B	64a,M;A(G)(M*1),N;A(N)(G*1),S;E-1(S),P;A	P,(G)(N*1);K	S,$1;R	a4;A(M)(G*1),I;B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn13802(SB)
B	m+0(FP),F
K	40(F),$0;X	a3;a2:
Y
a3:B	32(F),G;A	60a,D
A	l0+8(FP),H
B	64a,M;a4:A	D,(G)(M*1);T$4,D;A(D)(G*1),D;E	8(H),F;J$64,D;A$262,D;A$6,I;u	I,D;A	D,(G)(F*1);a5:
Y

TEXT ·Fn11500(SB),$64-20
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),G;E	8(I),H;Q(G)(H*1),H;AF	H;C	H,H;j	H,$8;AT	ab;Ad ·Fn11500_jt44(SB),F;U(F)(H*8);f$0x0F;f$0x1F;f$0x80;AC$0x840A23CA;f$0x0F;f$0x1F;f$0x80;AC$0x7BF5DC35;U a0;f$0x0F;f$0x1F;f$0x80;AC$0x8404D2B7;f$0x0F;f$0x1F;f$0x80;AC$0x7BFB2D48;U a1;f$0x0F;f$0x1F;f$0x80;AC$0x49EB634A;f$0x0F;f$0x1F;f$0x80;AC$0xB6149CB5;U a2;f$0x0F;f$0x1F;f$0x80;AC$0x49E61237;f$0x0F;f$0x1F;f$0x80;AC$0xB619EDC8;U a3;f$0x0F;f$0x1F;f$0x80;AC$0x49E2F02F;f$0x0F;f$0x1F;f$0x80;AC$0xB61D0FD0;U a4;f$0x0F;f$0x1F;f$0x80;AC$0x49DCF017;f$0x0F;f$0x1F;f$0x80;AC$0xB6230FE8;U a5;f$0x0F;f$0x1F;f$0x80;AC$0x44A6F700;f$0x0F;f$0x1F;f$0x80;AC$0xBB5908FF;U a6;f$0x0F;f$0x1F;f$0x80;AC$0x44A1D068;f$0x0F;f$0x1F;f$0x80;AC$0xBB5E2F97;U a7;a0:B	·_consts+40(SB),F;A(G)(F*1),F;T$168,F;A(F)(G*1),D
A D,r0+16(FP)
Y
a1:B	·_consts+40(SB),F;A(G)(F*1),F;T$172,F;A(F)(G*1),D
A D,r0+16(FP)
Y
a2:B	·_consts+40(SB),F;A(G)(F*1),F;T$176,F;A(F)(G*1),D
A D,r0+16(FP)
Y
a3:B	·_consts+40(SB),F;A(G)(F*1),F;T$180,F;A(F)(G*1),D
A D,r0+16(FP)
Y
a4:B	·_consts+40(SB),F;A(G)(F*1),F;T$120,F;A(F)(G*1),D
A D,r0+16(FP)
Y
a5:B	·_consts+40(SB),F;A(G)(F*1),F;T$184,F;A(F)(G*1),D
A D,r0+16(FP)
Y
a6:B	·_consts+40(SB),F;A(G)(F*1),F;T$16,F;A(F)(G*1),D
A D,r0+16(FP)
Y
a7:
B	D,m+0(FP)
A	I,H;A(H)(G*1),H;T$16,H;k	H,G;C(G),F;A$28094152,I;B D,(c);A I,8a;B F,16a;O ·gcasmFwdFn13327(SB);C 24a,D
B	m+0(FP),G
B	32(G),G;J	D,D;R	a8;V	F,F;U	a9;a8:A	D,F;A(F)(G*1),F;T$8,F;A(F)(G*1),F;a9:B	·_consts+40(SB),I;A(G)(I*1),I;J	F,F;R	aa;E	192(I),F;A(F)(G*1),F;U	ac;aa:E	188(I),F;A(F)(G*1),D
A D,r0+16(FP)
Y
ab:V	F,F;ac:A	F,D
A D,r0+16(FP)
Y

TEXT ·Fn11508(SB),$64-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(D),G;A	80(D),H;E-32(H),N;A	N,80(D);B	·_consts+56(SB),S;A(G)(S*1),S;J	S,S;R	an
B	D,m+0(FP)
A	H,52a;E	8(M),S;A	F,P;l$-2,F;Q(S)(G*1),S;K	F,$16;R	a0;K	S,$6;R	a1;A$8582139,F;V	M,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11511(SB)
B	m+0(FP),G
K	40(G),$0;R	al;B	G,D;A	52a,H;U	an;a0:E-30(P),W;K	W,$3;AT	a1;K	S,$6;X	ak;a1:K	S,$10;R	a2;A	M,W;A(G)(W*1),M;E	16(M),W;Q(G)(W*1),S;T$8,M;a2:Q	R9B,S;T$-2,S;C	S,S;j	S,$17;AT	ai;Ad ·Fn11508_jt202(SB),F;U(F)(S*8);f$0x0F;f$0x1F;f$0x80;AC$0x8F618221;f$0x0F;f$0x1F;f$0x80;AC$0x709E7DDE;U a3;f$0x0F;f$0x1F;f$0x80;AC$0x8F6A94F6;f$0x0F;f$0x1F;f$0x80;AC$0x70956B09;U a4;f$0x0F;f$0x1F;f$0x80;AC$0x8F67B01A;f$0x0F;f$0x1F;f$0x80;AC$0x70984FE5;U a5;f$0x0F;f$0x1F;f$0x80;AC$0x8F67A79B;f$0x0F;f$0x1F;f$0x80;AC$0x70985864;U a6;f$0x0F;f$0x1F;f$0x80;AC$0x8F6FE609;f$0x0F;f$0x1F;f$0x80;AC$0x709019F6;U a7;f$0x0F;f$0x1F;f$0x80;AC$0x8F6CD4FF;f$0x0F;f$0x1F;f$0x80;AC$0x70932B00;U a8;f$0x0F;f$0x1F;f$0x80;AC$0x8F6CE0E4;f$0x0F;f$0x1F;f$0x80;AC$0x70931F1B;U a9;f$0x0F;f$0x1F;f$0x80;AC$0x8F4A9A20;f$0x0F;f$0x1F;f$0x80;AC$0x70B565DF;U aa;f$0x0F;f$0x1F;f$0x80;AC$0x8A1A30FB;f$0x0F;f$0x1F;f$0x80;AC$0x75E5CF04;U af;f$0x0F;f$0x1F;f$0x80;AC$0x8F4AA605;f$0x0F;f$0x1F;f$0x80;AC$0x70B559FA;U ab;f$0x0F;f$0x1F;f$0x80;AC$0x8A203992;f$0x0F;f$0x1F;f$0x80;AC$0x75DFC66D;U ac;f$0x0F;f$0x1F;f$0x80;AC$0x8A234A9C;f$0x0F;f$0x1F;f$0x80;AC$0x75DCB563;U ad;f$0x0F;f$0x1F;f$0x80;AC$0x8A2359E7;f$0x0F;f$0x1F;f$0x80;AC$0x75DCA618;U ae;f$0x0F;f$0x1F;f$0x80;AC$0x8A1D471E;f$0x0F;f$0x1F;f$0x80;AC$0x75E2B8E1;U ag;f$0x0F;f$0x1F;f$0x80;AC$0x8A14D91C;f$0x0F;f$0x1F;f$0x80;AC$0x75EB26E3;U ah;a3:A$8905609,F;U	aj;a4:A$8879606,F;U	aj;a5:A$8482294,F;U	aj;a6:A$8524692,F;U	aj;a7:A$8850815,F;U	aj;a8:A$8423666,F;U	aj;a9:A	M,S;A(S)(G*1),S;T$16,S;A(G)(S*1),S;T$4,S;A(S)(G*1),S;T$20,S;A	S,F;U	aj;aa:A$8987399,F;U	aj;ab:A$8952984,F;U	aj;ac:A$8952703,F;U	aj;ad:A$9017202,F;U	aj;ae:A$9023364,F;U	aj;af:O Hp13(SB);U	ao;ag:A$8787396,F;U	aj;ah:A$8524527,F;U	aj;ai:A$8793884,F;aj:T$-28,H;A	F,(G)(H*1);B	·_consts+760(SB),H;E(H)(P*4),H;A	H,H;A(G)(H*1),H;A	N,S;A	H,(G)(S*1);A$8754542,F;A	N,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11510(SB)
B	m+0(FP),G
K	40(G),$0;R	al;B	G,D;A	52a,H;U	an;ak:A	M,N;A(G)(N*1),N;E-12(H),S;T$20,N;A	N,(G)(S*1);B	·_consts+760(SB),N;E(N)(P*4),N;A	N,N;A(G)(N*1),N;E-16(H),S;A	N,(G)(S*1);E-16(H),M;A$8759882,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11510(SB)
B	m+0(FP),G
K	40(G),$0;X	am;al:
Y
am:B	G,D;A	52a,H;an:A	H,80(D)
Y
ao:U	ao

TEXT ·Fn11649(SB),$64-20
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),F;B	·_consts+768(SB),G;E	4(I),H;B	·_consts+776(SB),M;A(F)(M*1),M;E	4(M),N;A(N)(F*1),N;A	M,S;A(S)(F*1),P;A	N,W;r	P,N;A(G)(F*1),G;A(H)(F*1),H;K	N,$24;AH	a0;E	24(P),M;A	M,(F)(S*1);U	a1;a0:
B	D,m+0(FP)
A	I,l0+8(FP)
A	G,44a;A	H,40a;A	M,52a;r	M,W;K	W,$40;A$40,F;BA	F,W;A	W,48a;A	W,I;B D,(c);A I,8a;O ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a2;B	32(F),F;E	8(D),G;A	52a,I;A	I,(F)(G*1);B	·_consts+776(SB),G;A	D,(F)(G*1);E	4(D),G;A	48a,I;T	D,I;A	I,(F)(G*1);A	D,G;E	40(D),I;A	I,(F)(G*1);E	16(D),P;A	44a,G
A	l0+8(FP),I
A	40a,H;a1:E	20(P),M;A	G,(F)(M*1);E	8(P),G;A	I,(F)(G*1);A	P,G;A$64,(F)(G*1);E	16(P),G;J$64,H;A$262,I;A$6,H;u	H,I;A	I,(F)(G*1);A	P,D
A D,r0+16(FP)
Y
a2:V	D,D
A D,r0+16(FP)
Y

TEXT ·Fn11750(SB),$80-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;E	28(I),S;A(S)(G*1),S;K	S,$1;R	a5;E	56(I),S;Q(S)(G*1),S;E	48(I),P;K	S,$8;X	a0;A$9,F;A$1,G;A$18,I;U	a6;a0:
A	F,l1+12(FP)
A	P,F;A(F)(G*1),I;A	I,68a;B D,(c);A I,8a;O ·gcasmFwdFn13541(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a7;B	32(F),G;J	D,D;X	a4;A	68a,H;E	16(H),M;A(M)(G*1),M;T$24,M;A(M)(G*1),M;J	M,M;X	a1;A$1,G;U	a3;a1:T$20,H;A(H)(G*1),H;K	H,$23768808;X	a2;A$1,G;U	a3;a2:E	4(D),H;Q(H)(G*1),G;l$32,G;s$5,G;a3:A	D,I;B	F,D;A	G,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn13345(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a7;B	32(G),F
A	l1+12(FP),G
E	8(G),I;A$775,(F)(I*1);A	G,G;A	D,(F)(G*1)
Y
a4:
A	l1+12(FP),D
E	8(D),F;A$7,(G)(F*1);A	D,D;A$23707240,(G)(D*1)
Y
a5:A$1,I;A	I,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),D
K	40(D),$0;R	a7;A$1,F;V	G,G;V	I,I;V	P,P;a6:V	M,M;A	I,H;A	P,N;A	F,I;A	G,F;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),G
K	40(G),$0;R	a7
Y
a7:
Y

TEXT ·Fn11806(SB),$48-12
L
B m+0(FP),D
C l0+8(FP),I
AI	AL,(D);B D,(c);A I,8a;O ·gcasmFwdFn13600(SB)
B	m+0(FP),D
K	40(D),$0;R	a6;B	32(D),F
A	l0+8(FP),I
E	48(I),G;Q(G)(F*1),G;K	G,$1;R	a1;E	56(I),G;A(G)(F*1),G;E	4(G),H;A(H)(F*1),H;AE$6,H;AH	a3;A	G,M;A(M)(F*1),N;E-1(N),S;A	S,(F)(M*1);K	N,$1;R	a3;AE$7,H;AD	a0;A	G,I;B D,(c);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),F
A	l0+8(FP),I
U	a3;a0:A	G,I;B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;R	a6;B	32(D),F
A	l0+8(FP),I
U	a3;a1:K	G,$2;R	a3;E	54(I),G;Q(G)(F*1),F;E	48(I),G;AE$7,F;AH	a2;A	G,36a;A	G,I;B D,(c);A I,8a;O ·gcasmFwdFn13624(SB)
B	m+0(FP),D
K	40(D),$0;R	a6;A	36a,G;a2:A	G,I;B D,(c);A I,8a;O ·gcasmFwdFn13619(SB)
B	m+0(FP),D
K	40(D),$0;R	a6;B	32(D),F
A	l0+8(FP),I
a3:E	204(I),G;A(G)(F*1),I;J	I,I;X	a4;A	I,G;A(F)(G*1),H;E-1(H),M;A	M,(F)(G*1);K	H,$1;X	a5;E	4(I),G;A(F)(G*1),F;J$-1008,F;R	a4;B D,(c);A I,8a;O ·gcasmFwdFn13207(SB)
B	m+0(FP),F
K	40(F),$0;R	a6;a4:
Y
a5:B D,(c);A I,8a;O ·gcasmFwdFn13596(SB)
B	m+0(FP),F
K	40(F),$0;X	a7;a6:
Y
a7:
Y

TEXT ·Fn1190(SB),$88-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(D),G;E	8(M),H;Q(H)(G*1),H;K	H,$6;X	a1
A	I,l0+8(FP)
A	M,I;B D,(c);A I,8a;O ·gcasmFwdFn13655(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a5;A	D,76a;B	F,D
A	l0+8(FP),I
B D,(c);A I,8a;O ·gcasmFwdFn24696(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a5;J	D,D;X	a0;A	76a,G;A	G,I;U	a2;a0:A	76a,G;J	G,G;X	a6;B	32(F),H;E	4(G),M;Q(M)(H*1),M;AE$6,M;AH	a6;A	G,M;A(M)(H*1),N;E-1(N),S;A	S,(H)(M*1);K	N,$1;X	a4;U	a6;a1:A	M,F;A(F)(G*1),F;A	F,60a;B D,(c);A I,8a;O ·gcasmFwdFn24696(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a5;J	D,D;X	a6;A	60a,G;V	I,I;a2:A	D,68a;A	I,72a;A	G,64a
A	l1+12(FP),G
T$20,G;A	D,I;B	F,D;A	G,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn24699(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a5;B	32(G),H;J	D,D;R	a3;A	64a,F;E	16(F),N;A(N)(H*1),M;T$20,F;B	G,D;A	68a,I;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn24684(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;R	a5;B	32(D),H;B	D,G;a3:A	72a,F;J	F,F;X	a6;E	4(F),M;Q(H)(M*1),M;AE$6,M;AH	a6;A	F,M;A(H)(M*1),N;E-1(N),S;A	S,(H)(M*1);K	N,$1;R	a6;B	G,F;A	72a,G;a4:B	F,D;A	G,I;B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;X	a6;a5:
Y
a6:
Y

TEXT ·Fn11986(SB),$88-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	80(D),N;A	N,76a;E-16(N),S;A	S,80(D);E	28(I),P;A(P)(G*1),P;J	P,P;R	a1
A	F,l1+12(FP)
E	16(I),P;A(P)(G*1),P;E	16(P),W;A(W)(G*1),W;B	·_consts+784(SB),Z;A(Z)(G*1),Z;K	Z,W;X	a4;E	16(Z),d;Q(d)(G*1),d;AE$0,d;AD	a7;E	312(W),d;A(d)(G*1),d;J	d,d;X	a0;T$328,W;A(W)(G*1),W;AF	d;U	ac;a0:V	d,d;U	a8;a1:B D,(c);O ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;X	a3;a2:
Y
a3:A	76a,D;A	D,80(F)
Y
a4:B	·_consts+40(SB),W;A(W)(G*1),W;T$124,W;A(W)(G*1),M;A	Z,I;A	P,F;A$1,H;A	S,N;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn11639(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;R	a2;B	32(G),H;B	·_consts+56(SB),M;A(M)(H*1),M;J	M,M;X	a5;B	G,F;U	a3;a5:E	8(D),M;Q(M)(H*1),M;K	M,$10;R	a6;A	D,M;A(M)(H*1),D;T$8,D;a6:A	D,M;A(M)(H*1),I;B	G,D;A$1,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn11985(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a2;B	32(G),I
A	l1+12(FP),H
E	8(H),M;A$262,(I)(M*1);A	H,H;A	D,(I)(H*1);B	G,F;U	a3;a7:T$8,W;A(W)(G*1),W;K	W,Z;AY	R13B;Q	R13B,d;X	a8;J	W,W;R	a7;a8:AE$0,d;AD	a9;A$28091028,I;U	aa;a9:A$28091152,I;aa:A	I,W;A(W)(G*1),Z;U	a4;ab:T$4,W;AF	d;ac:A	W,q;A(q)(G*1),q;K	q,Z;AY	R15B;Q	R15B,q;X	ad;J	d,d;R	ab;A	q,d;U	a8;ad:A	q,d;U	a8

TEXT ·Fn12063(SB),$104-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
A	80(D),H;A	H,84a;E-48(H),G;A	G,92a;E	28(I),Z;k	32(D),Z;A	G,80(D);A(Z),G;T$-20,G;E-4(H),Z;E-8(H),N;E-12(H),S;E-16(H),P;E-20(H),W;A	F,M;A	Z,H;A	G,F;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;A S,28a;A P,32a;A W,36a;O ·gcasmFwdFn12048(SB)
B	m+0(FP),D
K	40(D),$0;R	a1;B	32(D),G;A	84a,H;E-20(H),M;A(M)(G*1),M;E-32(H),N;A	N,N;A	M,(G)(N*1);E-12(H),M;A(M)(G*1),M;A	92a,F;A	F,N;A	M,(G)(N*1);E-8(H),M;A(M)(G*1),M;E-44(H),N;A	M,(G)(N*1);E-4(H),M;A(M)(G*1),M;E-40(H),N;A	M,(G)(N*1);E-16(H),M;A(M)(G*1),M;A	M,88a;T$-36,H;A	M,(G)(H*1);A$9054937,I;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn13878(SB)
B	m+0(FP),D
K	40(D),$0;R	a1;B	32(D),F;A	88a,I;E	4(I),G;A(G)(F*1),G;AE$6,G;AH	a3;A	I,H;A(H)(F*1),M;E-1(M),N;A	N,(F)(H*1);K	M,$1;R	a3;AE$7,G;AD	a0;B D,(c);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
U	a3;a0:B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;X	a2;a1:
Y
a2:B	F,D;a3:A	84a,F;A	F,80(D)
Y

TEXT ·Fn12506(SB),$72-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	I,H;B	H,56a;A	F,(G)(H*1);E	12(F),H;A	H,52a;T$16,F;A	F,48a;A(F)(G*1),I;s$2,I;A(H)(G*1),F;A	F,40a;B D,(c);A I,8a;O ·Fn13257(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a3;B	32(F),G
A	l0+8(FP),H
A	40a,M;E(M)(H*1),N;E(H)(M*1),M;E	8(M),M;A	M,M;A$775,(G)(M*1);A	N,M;A	D,(G)(M*1);A	48a,M;Q(M)(G*1),M;AE$1,M;AD	a0;A	D,I;B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn13265(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),G;B	D,F
A	l0+8(FP),H
a0:B	56a,M
A	l1+12(FP),N
A	N,(G)(M*1);T$4,N;A(N)(G*1),N;E	9(N),S;A	S,48a;Q(S)(G*1),P;J	P,P;X	a1;A	N,P;A(G)(P*1),P;t(G)(P*1);a1:A	N,44a;A	52a,M;A(G)(M*1),M;T	M,H;A	H,H;A(G)(H*1),I;B	F,D;A	N,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn13301(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a3;J	D,D;X	a2;B	32(G),F;U	a5;a2:B	G,D;B D,(c);O ·gcasmFwdFn12079(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),F;A	48a,G;Q(G)(F*1),G;J	G,G;X	a5;A	44a,G;A	G,G;A(G)(F*1),H;A(H)(F*1),M;E-1(M),N;A	N,(F)(H*1);K	M,$1;R	a5;A(G)(F*1),I;B D,(c);A I,8a;O ·gcasmFwdFn13802(SB)
B	m+0(FP),F
K	40(F),$0;X	a4;a3:V	D,D
A D,r0+16(FP)
Y
a4:B	32(F),F;a5:B	56a,G;A(F)(G*1),D;T$28,D
A D,r0+16(FP)
Y

TEXT ·Fn1251(SB),$96-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
A	80(D),G;A	G,72a;E-16(G),N;B	32(D),S;A	N,80(D);J	F,F;R	a0;V	I,I;A$2,F;A$9068725,M;A	I,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn10898(SB)
B	m+0(FP),G
K	40(G),$0;R	a4;B	G,D;V	F,F;U	a7;a0:
A	M,l2+16(FP)
A	H,l3+20(FP)
A	I,H;E-12(G),I;A	I,84a;T$20,F;A(S)(H*1),G;A	G,80a;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn1296(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;B	32(D),G;A	72a,M;E-4(M),S
A	l2+16(FP),P
T$20,P;A	P,(G)(S*1)
A	l3+20(FP),G
K	G,$1;R	a1;T$-4,M;A	80a,I;A	84a,F;A$1,H;V	N,N;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn1301(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;R	a4;U	a2;a1:T$-4,M;A	80a,I;A	84a,F;V	H,H;A	H,N;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn1301(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;R	a4;a2:A	D,76a;B	G,D;A	84a,I;B D,(c);A I,8a;O ·gcasmFwdFn1293(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;A	76a,G;K	G,$-1;X	a3;K	G,$1;X	a6;V	F,F;U	a7;a3:V	I,I;A$2,F;A$8950190,M;A	I,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn10898(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:V	D,D
A D,r0+24(FP)
Y
a5:B	G,D;a6:A$-1,F;a7:A	72a,G;A	G,80(D);A	F,D
A D,r0+24(FP)
Y

TEXT ·Fn12795(SB),$64-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;E	4(I),N;A(N)(G*1),N;E	12(F),S;A(S)(G*1),S;E	8(F),P;A(P)(G*1),M;E-1(M),P;E	12(N),W;A(W)(G*1),W;E	20(W),Z;A(Z)(G*1),Z;E(N)(S*1),H;K	Z,P;AT	a0;E	5(W),P;Q(P)(G*1),P;AE$6,P;AD	a2;U	a1;a0:A	P,Z;a1:E	28(W),P;E(Z)(Z*4),W;z$2,W;T(G)(P*1),W;E	11(W),P;Q(P)(G*1),P;AE$1,P;AH	a4;a2:E	4(F),I;A(I)(G*1),I;A	I,M;A(G)(M*1),M;E	4(I),P;A(P)(G*1),P;T$8,I;A(I)(G*1),I;E(N)(S*1),W;E	8(W),W;A	W,W;A	I,(G)(W*1);E(N)(S*1),N;E	4(N),N;A	N,N;A	P,(G)(N*1);A	H,H;A	M,(G)(H*1);J$65280,I;X	a3;A	M,I;t(G)(I*1);a3:E	28(F),D
A D,r0+16(FP)
Y
a4:
B	D,m+0(FP)
B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn12794(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;X	a5;V	D,D
A D,r0+16(FP)
Y
a5:
A D,r0+16(FP)
Y

TEXT ·Fn12917(SB),$64-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	I,H;B	H,48a;A	F,(G)(H*1);V	I,I;A$8642585,F;A	I,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),F
A	l1+12(FP),G
E	26(G),H;Q(H)(F*1),H;J$6,H;R	a0
A	l0+8(FP),M
U	a1;a0:E	8(G),H;A(H)(F*1),H
A	l0+8(FP),M
E(H)(M*1),N;E	9(N),N;A	N,N;Q(N)(F*1),N;T	M,H;J	N,N;X	a1;A	H,H;A(H)(F*1),N;A(N)(F*1),S;E-1(S),P;A	P,(F)(N*1);K	S,$1;R	a1;A(H)(F*1),I;B D,(c);A I,8a;O ·gcasmFwdFn13802(SB)
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),F
A	l1+12(FP),G
A	l0+8(FP),M
a1:E	25(G),H;Q(H)(F*1),H;J$6,H;X	a4;E	4(G),H;A(H)(F*1),H;E(H)(M*1),N;E	9(N),N;A	N,N;Q(F)(N*1),N;T	M,H;J	N,N;X	a4;A	H,H;A(F)(H*1),N;A(F)(N*1),S;E-1(S),P;A	P,(F)(N*1);K	S,$1;R	a4;A(F)(H*1),I;B D,(c);A I,8a;O ·gcasmFwdFn13802(SB)
B	m+0(FP),F
K	40(F),$0;X	a3;a2:V	D,D
A D,r0+16(FP)
Y
a3:B	32(F),F
A	l1+12(FP),G
A	l0+8(FP),M
a4:E	27(G),I;Q(I)(F*1),I;J$6,I;X	a5;T$12,G;A(G)(F*1),G;E(G)(M*1),G;E	8(G),G;A	G,G;A$0,(F)(G*1);a5:B	48a,G;A(F)(G*1),D
A D,r0+16(FP)
Y

TEXT ·Fn1300(SB),$104-20
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),G;A	80(D),H;A	H,72a;E-16(H),N;A	N,76a;A	N,80(D);E-4(H),N;A$0,(G)(N*1);T$-12,H;A	H,84a;B$0,(G)(H*1);E	8(I),H;A(H)(G*1),H;E	28(I),N;A(G)(N*1),F;A	H,I;V	M,M;B D,(c);A I,8a;B F,16a;A M,24a;O ·gcasmFwdFn11225(SB);C 32a,D
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),F
A	l0+8(FP),G
T$16,G;A	G,80a;A(G)(F*1),F;J	F,F;A$9844351,I;u	F,I;B D,(c);A I,8a;O ·gcasmFwdFn11471(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a2;B	32(F),G;A	76a,H;A	H,M;B	M,88a;A	D,(G)(M*1);B	F,D
A	l0+8(FP),I
A	H,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn1299(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),F;A	80a,G;A(G)(F*1),I;J	I,I;X	a0;B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),F;A	80a,G;a0:
A	l0+8(FP),H
E	20(H),M;A(M)(F*1),I;J	I,I;X	a1;B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),F;A	80a,G
A	l0+8(FP),H
a1:B$0,(F)(G*1);E	24(H),G;A(F)(G*1),I;J	I,I;X	a4;A	G,80a;B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;X	a3;a2:V	D,D
A D,r0+16(FP)
Y
a3:B	32(F),G;B	F,D
A	l0+8(FP),H
B	G,F;A	80a,G;a4:E	16(H),I;A	72a,H;E-8(H),M;B(M)(F*1),M;B	M,(F)(G*1);B	88a,G;B(F)(G*1),M;A	I,I;B	M,(F)(I*1);A	84a,I;A(F)(I*1),I;AM(F)(G*1),I;A	H,80(D);J	I,I;AU	CL;Q	CL,D
A D,r0+16(FP)
Y

TEXT ·Fn13000(SB),$64-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;E	24(I),H;Q(H)(G*1),H;K	H,$8;R	a0;E	12(F),H;A(G)(H*1),H;T	I,H;T$16,I;A(G)(I*1),I;T$16,I;A(I)(G*1),I;T$4,I;A(I)(G*1),I;A	H,M;A	I,(G)(M*1);E	4(I),M;Q(G)(M*1),M;AE$6,M;AD	a1;A$6,D;U	a3;a0:E	16(I),H;A(G)(H*1),H;J	H,H;X	a4;E	12(F),M;A(G)(M*1),M;T	M,I;T$4,H;A(H)(G*1),H;A	I,M;A	H,(G)(M*1);E	4(H),M;Q(G)(M*1),M;AE$6,M;AH	a2;A	I,D;A	H,I;A	D,H;a1:A	I,I;t(G)(I*1);A$262,D;U	a3;a2:A	I,H;A$6,D;a3:E	8(H),I;A	D,(G)(I*1);E	28(F),D
A D,r0+16(FP)
Y
a4:
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	I,H;B	H,48a;A	F,(G)(H*1);V	I,I;A$8548954,F;A	I,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;V	D,D
A D,r0+16(FP)
Y
a5:B	32(G),F
A	l1+12(FP),G
T$12,G;A(F)(G*1),G
A	l0+8(FP),I
E(G)(I*1),G;E	8(G),G;A	G,G;A$0,(F)(G*1);B	48a,G;A(F)(G*1),D
A D,r0+16(FP)
Y

TEXT ·Fn13002(SB),$72-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	I,H;B	H,56a;A	F,(G)(H*1);E	4(F),M;A	M,52a;A(M)(G*1),N;E(N)(I*1),S;E	8(S),S;A	S,S;Q(S)(G*1),S;AF	S;C	S,S;T	I,N;j	S,$8;AT	a9;Ad ·Fn13002_jt87(SB),P;U(P)(S*8);f$0x0F;f$0x1F;f$0x80;AC$0x1CAD0982;f$0x0F;f$0x1F;f$0x80;AC$0xE352F67D;U a0;f$0x0F;f$0x1F;f$0x80;AC$0x1CA6E255;f$0x0F;f$0x1F;f$0x80;AC$0xE3591DAA;U a1;f$0x0F;f$0x1F;f$0x80;AC$0x1CBB7283;f$0x0F;f$0x1F;f$0x80;AC$0xE3448D7C;U a2;f$0x0F;f$0x1F;f$0x80;AC$0x1CC3EE1D;f$0x0F;f$0x1F;f$0x80;AC$0xE33C11E2;U a3;f$0x0F;f$0x1F;f$0x80;AC$0x17C4C6DF;f$0x0F;f$0x1F;f$0x80;AC$0xE83B3920;U a4;f$0x0F;f$0x1F;f$0x80;AC$0x17BC64C2;f$0x0F;f$0x1F;f$0x80;AC$0xE8439B3D;U a5;f$0x0F;f$0x1F;f$0x80;AC$0x17B3496E;f$0x0F;f$0x1F;f$0x80;AC$0xE84CB691;U a6;f$0x0F;f$0x1F;f$0x80;AC$0x17ADF4F5;f$0x0F;f$0x1F;f$0x80;AC$0xE8520B0A;U a7;a0:B	·_consts+40(SB),N;A(G)(N*1),N;T$168,N;A(N)(G*1),N;U	aa;a1:B	·_consts+40(SB),S;A(G)(S*1),S;T$172,S;A(S)(G*1),N;U	aa;a2:B	·_consts+40(SB),S;A(G)(S*1),S;T$176,S;A(S)(G*1),N;U	aa;a3:B	·_consts+40(SB),S;A(G)(S*1),S;T$180,S;A(S)(G*1),N;U	aa;a4:B	·_consts+40(SB),S;A(G)(S*1),S;T$120,S;A(S)(G*1),N;U	aa;a5:B	·_consts+40(SB),S;A(G)(S*1),S;T$184,S;A(S)(G*1),N;U	aa;a6:B	·_consts+40(SB),S;A(G)(S*1),S;T$16,S;A(S)(G*1),N;U	aa;a7:
A	F,l1+12(FP)
A	N,F;A(F)(G*1),I;B D,(c);A I,8a;O ·gcasmFwdFn13513(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;B	·_consts+40(SB),H;A(G)(H*1),H;J	D,D;X	a8;T$188,H;A(H)(G*1),N;B	F,D
A	l1+12(FP),F
A	l0+8(FP),I
B	56a,H;A	52a,M;U	aa;a8:T$192,H;A(H)(G*1),H;B	F,D
A	l1+12(FP),F
A	l0+8(FP),I
A	52a,M;A	H,N;B	56a,H;U	aa;a9:V	N,N;aa:T$12,F;A(F)(G*1),F;E(F)(I*1),S;J	N,N;X	ab;A$6,P;U	ac;ab:A	F,48a;A	S,44a;B D,(c);O ·gcasmFwdFn11438(SB);C 8a,D
B	m+0(FP),F
K	40(F),$0;R	ad;B	32(F),G;E	16(D),H;A$12,(G)(H*1);E	8(D),H;B$0,(G)(H*1);A	D,H;B$94489280513,M;B	M,(G)(H*1);E	32(D),H;v$0,(G)(H*1);B	·_consts+792(SB),H;B(G)(H*1),H;E	20(D),M;B	H,(G)(M*1);B	·_consts+800(SB),H;A(H)(G*1),H;E	28(D),M;A	H,(G)(M*1);A	48a,F
A	l0+8(FP),I
B	56a,H;A	52a,M;A	44a,S;A$262,P;A	D,N
B	m+0(FP),D
ac:E(F)(I*1),F;E	8(F),F;A	F,F;A	P,(G)(F*1);A	S,F;A	N,(G)(F*1);A(G)(M*1),F;E(I)(F*1),M;E	9(M),M;A	M,M;Q(G)(M*1),M;T	I,F;J	M,M;X	af;A	F,F;A(G)(F*1),M;A(G)(M*1),N;E-1(N),S;A	S,(G)(M*1);K	N,$1;R	af;A(G)(F*1),I;B D,(c);A I,8a;O ·gcasmFwdFn13802(SB)
B	m+0(FP),F
K	40(F),$0;X	ae;ad:V	D,D
A D,r0+16(FP)
Y
ae:B	32(F),G;B	56a,H;af:A(G)(H*1),D;T$28,D
A D,r0+16(FP)
Y

TEXT ·Fn1302(SB),$96-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	80(D),M;A	M,64a;E-32(M),H;A	H,80(D);E-8(M),N;A	N,84a;A$0,(G)(N*1);E	28(I),N;A(N)(G*1),I;E-20(M),N;E-16(M),S;A	S,(G)(N*1);E-24(M),N;E-8(M),S;A	S,(G)(N*1);E-28(M),N;E-12(M),S;A	S,(G)(N*1);A	H,N;E-4(M),S;A	S,(G)(N*1);A$8527515,F;A	H,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	ab;K	D,$-1;X	ac;B	32(G),H
A	l0+8(FP),N
T$16,N;A	64a,S;E-4(S),P;A(P)(H*1),I;A(N)(H*1),N;A	N,60a;J	I,I;R	a0;A$-1,D;U	a4;a0:A	P,80a;A	I,72a;B	G,D;A$-1,F;V	M,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn15204(SB);C 24a,D
B	m+0(FP),G
B	32(G),H;J	D,D;R	a1;A$1,N;U	a3;a1:A	72a,N;K	D,N;R	a2;A$1,N;U	a3;a2:A	D,N;Q(H)(N*1),N;J	N,N;AU	R8B;Q	R8B,N;a3:A	64a,S;A	80a,P;A	N,D;A	60a,N;a4:J	D,D;X	a5;B	G,D;A$5,I;A$1,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn1428(SB)
B	m+0(FP),G
K	40(G),$0;R	ab;U	ac;a5:A(H)(P*1),F;A	84a,N;A(H)(N*1),M;B	G,D;V	I,I;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn15372(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	ab;J	D,D;X	aa;A	60a,M;E-16(M),I;K	M,$16;R	a6;V	H,H;U	a8;a6:B	32(G),H;A	I,N;A(N)(H*1),N;J	N,N;R	a7;V	H,H;U	a8;a7:A	N,N;A(N)(H*1),H;a8:J	H,H;X	a9;A	D,68a;A	I,76a;B	G,D;B D,(c);A I,8a;O ·gcasmFwdFn448(SB)
B	m+0(FP),D
K	40(D),$0;R	ab;A	68a,D
B	m+0(FP),G
A	76a,I;a9:A	D,F;A	I,M;B	G,D;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn443(SB)
B	m+0(FP),G
K	40(G),$0;R	ab;U	ac;aa:B	G,D;A$11,I;A$1,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn1428(SB)
B	m+0(FP),G
K	40(G),$0;X	ac;ab:
Y
ac:A	64a,D;A	D,80(G)
Y

TEXT ·Fn1307(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;J	I,I;R	a0;V	H,H;U	a2;a0:A	I,H;A(H)(G*1),H;J	H,H;R	a1;V	H,H;U	a2;a1:A	H,H;A(H)(G*1),H;a2:
B	D,m+0(FP)
J	H,H;X	a7;A	H,64a;E	40(H),M;A(G)(M*1),N;K	N,$2;R	a3
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,68a;E	32(H),M;A(M)(G*1),I;A	H,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn15509(SB)
B	m+0(FP),D
K	40(D),$0;R	a8;B	32(D),G;A	68a,F;A$2,(G)(F*1)
A	l1+12(FP),F
A	l0+8(FP),I
A	64a,H;a3:E	4(I),M;A	M,68a;A(M)(G*1),N;J	N,N;X	a4;E	8(N),S;A(S)(G*1),P;T$24,N;Q(G)(N*1),N;K	N,$2;A$3,N;A$2,W;Ac	W,N;K	P,N;Al	P,N;A	N,(G)(S*1);a4:A	F,F;A(G)(F*1),F;A	F,60a;A	H,I;B D,(c);A I,8a;O ·gcasmFwdFn1784(SB)
B	m+0(FP),D
K	40(D),$0;R	a8;B	32(D),G;A	68a,H;A(H)(G*1),H;J	H,H;X	a5;T$24,H;Q(H)(G*1),H;K	H,$2;X	a6;a5:A	60a,F;E	16(F),H;A(G)(H*1),M;T$20,F;A	64a,I;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn15428(SB)
B	m+0(FP),G
K	40(G),$0;R	a8;V	D,D
A D,r0+16(FP)
Y
a6:A	64a,H;T$32,H;A(H)(G*1),I;A	60a,F;E	16(F),H;A(G)(H*1),M;T$20,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn15386(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a8;A	64a,I;A	D,F;B	G,D;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn15399(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a8;V	D,D
A D,r0+16(FP)
Y
a7:A$11,I;A$1,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn1428(SB)
B	m+0(FP),G
K	40(G),$0;X	a9;a8:V	D,D
A D,r0+16(FP)
Y
a9:A$-1,D
A D,r0+16(FP)
Y

TEXT ·Fn13230(SB),$56-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;E	28(I),H;A(H)(G*1),H;J	H,H;R	a1
A	F,l1+12(FP)
E	16(I),H;A(H)(G*1),I;A	I,44a;E	64(I),H;Q(H)(G*1),H;J	H,H;R	a0;E	48(I),H;A(G)(H*1),H;J	H,H;X	a0;E	136(I),H;A(H)(G*1),H;J	H,H;R	a0;B D,(c);A I,8a;O ·gcasmFwdFn13228(SB)
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),G;A	44a,I;E	204(I),F;Q(F)(G*1),H;AM$4,H;v	SIB,(G)(F*1)
A	l1+12(FP),F
a0:E	136(I),H;A(G)(H*1),H;J	H,H;X	a3;E	148(I),M;A(M)(G*1),N;J	N,N;X	a6;U	a4;a1:B D,(c);O ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;R	a2
Y
a2:
Y
a3:E	48(I),D;A(G)(D*1),D;T$8,F;J	D,D;A$2,D;A$3,I;u	I,D;A	D,(G)(F*1)
Y
a4:E	48(N),H;A(H)(G*1),H;J	H,H;R	a3;B D,(c);A I,8a;O ·gcasmFwdFn13227(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a2;B	32(F),G
A	l1+12(FP),F
A	44a,I;U	a3;a5:A	N,H;a6:E	136(H),N;A(N)(G*1),N;J	N,N;R	a5;E	148(H),N;A(N)(G*1),S;J	S,S;X	a7;T$148,S;A$0,(G)(S*1);A$0,(G)(N*1);a7:A	I,(G)(N*1);A	H,(G)(M*1);A	H,N;U	a4

TEXT ·Fn13253(SB),$64-24
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(D),G;A	80(D),N;E-16(N),S;A	S,80(D);E	48(I),P;A	M,(G)(P*1);E	40(I),P;B$-9223372036854775808,W;B	W,(G)(P*1);E	32(I),P;A$0,(G)(P*1);E	20(I),P;B$0,(G)(P*1);E	16(I),P;A$23707240,(G)(P*1);E	8(I),P;B$-8589934584,W;B	W,(G)(P*1);A	I,P;A$1,(G)(P*1);E	4(I),P;J	H,H;A$7,H;A$151,W;u	W,H;A	H,(G)(P*1);K	F,$9;AD	a0;A$8,H;U	a2;a0:K	F,$33554433;AD	a1;E-1(F),H;A	H,H;Ad(H)(H*1),H;Ad	1(H),H;BSRQ	H,H;k$-32,H;NEGQ	H;V$31,H;C	H,F;A$2,H;z	F,H;U	a2;a1:
B	D,m+0(FP)
A	I,l0+8(FP)
A	N,52a;E-12(N),H;B$137438953504,N;B	N,(G)(H*1);A	S,H;A	F,(G)(H*1);V	I,I;A$9514060,F;A	S,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11410(SB)
B	m+0(FP),G
K	40(G),$0;R	a3;B	32(G),D
A	l0+8(FP),I
A	52a,N;V	H,H;B	D,F;B	G,D;B	F,G;a2:E	28(I),F;A	H,(G)(F*1);A	N,80(D)
Y
a3:
Y

TEXT ·Fn13257(SB),$72-20
L
B m+0(FP),D
C l0+8(FP),I
A	80(D),F;A	F,52a;T$-16,F;A	F,56a;A	F,80(D);B D,(c);O ·gcasmFwdFn11440(SB);C 8a,D
B	m+0(FP),F
K	40(F),$0;R	a2;B	32(F),G;E	48(D),H;A$501,(G)(H*1);E	40(D),H;B$-9223372036854775808,N;B	N,(G)(H*1);E	32(D),H;A$0,(G)(H*1);E	20(D),H;B$0,(G)(H*1);E	16(D),H;A$23707240,(G)(H*1);E	8(D),H;B$-8589934584,N;B	N,(G)(H*1);A	D,H;B$30064771073,N;B	N,(G)(H*1)
A	l0+8(FP),H
K	H,$9;AD	a0;B	F,H;A$8,M;U	a4;a0:K	H,$33554433;AD	a1;E-1(H),I;A	I,I;Ad(I)(I*1),I;Ad	1(I),I;BSRQ	I,I;k$-32,I;NEGQ	I;V$31,I;C	I,I;B	F,H;B	I,F;A$2,M;z	F,M;U	a4;a1:A	D,60a;A	52a,N;T$-12,N;B$137438953504,S;B	S,(G)(N*1);A	56a,M;A	M,N;A	H,(G)(N*1);B	F,D;V	I,I;A$9514060,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11410(SB)
B	m+0(FP),G
K	40(G),$0;X	a3;a2:V	D,D
A D,r0+16(FP)
Y
a3:B	32(G),F;A	60a,D;B	G,H;V	M,M;B	F,G;a4:E	28(D),F;A	M,(G)(F*1);A	52a,F;A	F,80(H)
A D,r0+16(FP)
Y

TEXT ·Fn1332(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;B	·_consts+48(SB),H;Q(G)(H*1),H;J	H,H;R	a0
A	I,l0+8(FP)
A$8192,I;A$9044214,F;V	M,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13870(SB)
B	m+0(FP),D
K	40(D),$0;R	a7;B	32(D),G;B	·_consts+56(SB),H;A(G)(H*1),H;J	H,H;R	a9
A	l1+12(FP),F
A	l0+8(FP),I
a0:J	I,I;R	a1;V	H,H;U	a3;a1:A	I,H;A(G)(H*1),H;J	H,H;R	a2;V	H,H;U	a3;a2:A	H,H;A(G)(H*1),H;a3:J	H,H;X	a6;T$60,H;A(G)(H*1),I;J	I,I;X	a5;A	I,52a;B D,(c);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,D;A	D,60a;E	28(D),I;l$-8,I
B	m+0(FP),D
B D,(c);A I,8a;O ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a7;B	32(F),G;E	16(D),H;A	60a,M;A	M,(G)(H*1);E	8(D),H;B$0,(G)(H*1);A	D,H;B$94489280513,N;B	N,(G)(H*1);J	M,M;X	a4;A	D,56a;B	G,64a;E	20(D),I;B	F,D;A	52a,F;B D,(c);A I,8a;A F,12a;A M,16a;O Hp12(SB);A	56a,D;B	64a,G;A	60a,M;a4:
A	l1+12(FP),F
E	8(F),I;A$262,(G)(I*1);A	F,F;A	D,(G)(F*1);E(D)(M*1),F;E	20(F),F;A	F,F;v$0,(G)(F*1);V	D,D
A D,r0+16(FP)
Y
a5:T$8,F;A$1,(G)(F*1);V	D,D
A D,r0+16(FP)
Y
a6:A$11,I;A$1,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn1428(SB)
B	m+0(FP),G
K	40(G),$0;X	a8;a7:V	D,D
A D,r0+16(FP)
Y
a8:A$-1,D
A D,r0+16(FP)
Y
a9:A$-1,D
A D,r0+16(FP)
Y

TEXT ·Fn13325(SB),$56-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;E	8(F),H;B(G)(H*1),M;AW	M,M;R	a0
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	H,44a;E	16(F),H;A(G)(H*1),G;E	20(F),I;A	G,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn13773(SB);B 16a,D
B	m+0(FP),G
B	32(G),G;A	44a,H;B	D,(G)(H*1)
A	l1+12(FP),F
A	l0+8(FP),I
B	D,M;a0:E	16(I),H;A(H)(G*1),H;T$12,I;A(I)(G*1),I;AM	M,I;E(H)(I*4),I;A	I,I;A(I)(G*1),I;K	I,$-1;X	a1;E(H)(I*1),N;E	24(N),N;A	N,N;A(N)(G*1),N;T	H,I;K	F,N;R	a3;U	a2;a1:V	D,D
A D,r0+16(FP)
Y
a2:A	I,D
A D,r0+16(FP)
Y
a3:E	16(I),S;B(G)(S*1),S;j	S,M;R	a9;J	N,N;X	a9;E	16(N),S;A(S)(G*1),S;E	16(F),P;A(G)(P*1),P;K	P,S;R	a9;J	S,S;R	a4;V	W,W;U	a8;a4:T$20,N;E	20(F),P;U	a6;a5:AF	S;t	N;t	P;a6:A	N,W;Q(W)(G*1),W;A	P,Z;Q(Z)(G*1),Z;K	Z,W;R	a7;K	S,$1;R	a5;V	W,W;U	a8;a7:r	Z,W;a8:J	W,W;X	a2;a9:T$12,I;A(I)(G*1),I;K	I,$-1;X	aa;E(I)(H*1),N;E	24(N),N;A	N,N;A(N)(G*1),N;T	H,I;K	F,N;R	a3;U	a2;aa:V	D,D
A D,r0+16(FP)
Y

TEXT ·Fn13330(SB),$0-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),D;E	20(I),G;E	8(I),H;Q(H)(D*1),H;A(D)(G*1),G;AE$2,H;AD	a0;J	G,G;X	a1;A	G,H;z$4,G;E-1(H),M;T$16,I;T(D)(I*1),G;T$-8,G;Aq	M;U	a6;a0:J	G,G;X	a1;T$16,I;A	G,H;z$5,G;T(D)(I*1),G;E-1(H),I;T$-24,G;Aq	I;U	a3;a1:A	F,F;A	G,(D)(F*1)
Y
a2:t	I;T$-32,G;a3:A	G,M;Q(M)(D*1),M;J	M,M;R	a4;J	I,I;R	a2;A	H,G;U	a1;a4:Aq	I;A	I,G;U	a1;a5:t	M;T$-16,G;a6:A	G,I;Q(I)(D*1),I;J	I,I;R	a7;J	M,M;R	a5;A	H,G;U	a1;a7:A	F,F;Aq	M;A	M,(D)(F*1)
Y

TEXT ·Fn13401(SB),$48-12
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),F;A	I,G;A(G)(F*1),I;A	I,36a;A	I,G;A(G)(F*1),G;E	4(G),H;Q(H)(F*1),H;AE$6,H;AH	a0;A	G,H;A(H)(F*1),M;E-1(M),N;A	N,(F)(H*1);K	M,$1;R	a0;A	G,I;B D,(c);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),F;A	36a,I;a0:E	20(I),G;A(G)(F*1),G;J	G,G;X	a2;E	4(G),H;A(F)(H*1),H;AE$6,H;AH	a2;A	G,M;A(F)(M*1),N;E-1(N),S;A	S,(F)(M*1);K	N,$1;R	a2;AE$7,H;AD	a1;A	G,I;B D,(c);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),F;A	36a,I;U	a2;a1:A	G,I;B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;B	32(D),F;A	36a,I;a2:E	24(I),G;A(G)(F*1),G;J	G,G;X	a3;E	4(G),H;Q(F)(H*1),H;AE$6,H;AH	a3;A	G,H;A(F)(H*1),M;E-1(M),N;A	N,(F)(H*1);K	M,$1;R	a3;A	G,I;B D,(c);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	36a,I;a3:B D,(c);A I,8a;O ·gcasmFwdFn38023(SB)
Y
a4:
Y

TEXT ·Fn13437(SB),$88-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;E	80(I),Z;A(Z)(G*1),Z;T$284,Z;A(Z)(G*1),Z;T$12,Z;A(Z)(G*1),Z;E	48(I),d;A(d)(G*1),d;E	16(d),q;A(q)(G*1),M;A	Z,I;A	F,H;V	N,N;A	N,S;A	N,P;A	N,W;A	d,F;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;A S,28a;A P,32a;A W,36a;O ·gcasmFwdFn12023(SB)
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),F
A	l1+12(FP),G
E	8(G),H;Q(F)(H*1),M;K	M,$10;R	a0;A	G,M;A(M)(F*1),I;A	I,N;A(N)(F*1),S;K	S,$1;X	a1;E-1(S),D;A	D,(F)(N*1);A(M)(F*1),D;E	8(D),I;A(F)(I*1),I;E	12(D),N;A(N)(F*1),N;T$16,D;A(D)(F*1),D;A	D,(F)(H*1);T$4,G;A	N,(F)(G*1);A	I,(F)(M*1);J$65280,D;X	a0;A	I,D;t(F)(D*1);a0:
Y
a1:E	8(I),G;B(F)(G*1),G;E	16(I),N;A(N)(F*1),N;A	N,(F)(H*1);B	G,(F)(M*1);B D,(c);A I,8a;O ·gcasmFwdFn11458(SB)
B	m+0(FP),F
K	40(F),$0;X	a3;a2:
Y
a3:
Y

TEXT ·Fn13442(SB),$144-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(D),G;A	80(D),S;A	S,108a;E-32(S),Z;A	Z,124a;A	Z,80(D);A	I,Z;A(Z)(G*1),I;E	16(I),Z;A(Z)(G*1),F;A	F,116a;A$0,56a;T$-16,S;V	M,M;A$8872871,H;A$9,N;A	M,P;A	M,W;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;A S,28a;A P,32a;A W,36a;A 56a,Z;A Z,40a;O ·gcasmFwdFn13433(SB);C 48a,D
B	m+0(FP),G
K	40(G),$0;R	a6;B	32(G),N;E	8(D),S;Q(N)(S*1),S;J	S,S;R	a0;A$-1,D;U	a4;a0:K	S,$1;R	a1;A$-1,D;U	a5;a1:K	S,$6;X	a2;A$-1,F;U	a3;a2:A	D,120a;A	D,H;B	H,128a;A(H)(N*1),I;E	16(I),H;A(H)(N*1),F;T$20,I;B	G,D;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn11472(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a6;B	32(G),F
A	l1+12(FP),H
A	H,H;A	D,(F)(H*1);B	128a,H;A(H)(F*1),H;T$16,H;A(H)(F*1),H
A	l2+16(FP),M
A	M,M;A	H,(F)(M*1);A	120a,D;V	F,F;a3:A	F,112a;A	D,I;B	G,D;B D,(c);A I,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),D
K	40(D),$0;R	a6;B	32(D),N;B	D,G;A	112a,D;a4:K	D,$-1;R	a5;B	·_consts+56(SB),S;A(N)(S*1),S;J	S,S;R	a5;A	116a,S;T$4,S;A(N)(S*1),S;A	124a,H;A	H,P;A	S,(N)(P*1);B	G,D;V	I,I;V	F,F;A$9259917,M;B D,(c);A I,8a;B F,16a;A M,24a;A H,28a;O ·gcasmFwdFn11991(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;R	a6;A$-1,D;a5:A	108a,F;A	F,80(G)
A D,r0+24(FP)
Y
a6:V	D,D
A D,r0+24(FP)
Y

TEXT ·Fn13447(SB),$64-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
A	80(D),H;A	96(D),N;A	H,S;r	N,H;K	H,$65536;AN	a0;O Hp13(SB);U	ab;a0:
B	D,m+0(FP)
B	32(D),H;E-32(S),N;A	N,80(D);E	28(I),N;A(N)(H*1),N;J	N,N;R	a4;E	16(I),N;A(N)(H*1),N;E	48(N),S;A(S)(H*1),I;J	I,I;X	a3;E	52(N),M;Q(H)(M*1),N;J	N,N;R	a1;v$1,(H)(M*1);E	64(I),M;A(M)(H*1),M;T$20,M;A(M)(H*1),M;J	M,M;X	a1;B	64(D),H;C	M,M;j	H,M;y	aa;B	56(D),H;AA$4,M;B(M)(H*1),N;B	8(M)(H*1),G;B	Ty2(SB),H;j	N,H;R	a9
A	F,l1+12(FP)
A	S,52a;B(G),F;n$-24;O	F;n$24
B	m+0(FP),D
K	40(D),$0;R	a6;B	32(D),H;B	·_consts+56(SB),M;A(M)(H*1),M;J	M,M;R	a5;A	52a,M;A(M)(H*1),I
A	l1+12(FP),F
a1:E	64(I),M;A(M)(H*1),M;T$12,M;A(M)(H*1),M;J	M,M;X	a2;B	64(D),H;C	M,M;j	H,M;y	a8;B	56(D),H;AA$4,M;B(M)(H*1),N;B	8(M)(H*1),G;B	Ty6(SB),H;j	N,H;R	a7;B(G),H;n$-24;O	H;n$24
B	m+0(FP),H
K	40(H),$0;R	a6;B	H,D;U	a5;a2:E	72(I),G;B(H)(G*1),G;E	8(F),I;A$4,(H)(I*1);A	F,F;B	G,(H)(F*1);U	a5;a3:V	I,I;A$9022345,F;A	I,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;R	a6;B	G,D;U	a5;a4:B D,(c);O ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;R	a6;B	F,D;a5:T$32,80(D)
Y
a6:
Y
a7:B	N,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a8:O	Tbnd(SB);a9:B	N,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);aa:O	Tbnd(SB);ab:U	ab

TEXT ·Fn13498(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;U	a1;a0:A	H,F;a1:A	F,H;r	I,F;T$-32,F;AV$4,F;J	F,F;AS	a2;E	16(I),M;A(M)(G*1),M;E	24(M),N;A(N)(G*1),N;K	N,F;AO	a7;a2:E	12(I),F;A(F)(G*1),F;J	F,F;AS	a6;K	F,$1073741824;AH	a5;E	8(I),F;B	·_consts+808(SB),I;Q(I)(G*1),I;A(F)(G*1),F;AE$2,I;AD	a4;B	·_consts+832(SB),I;A(G)(I*1),I;j	I,F;y	a3;B	·_consts+816(SB),I;z$4,F;T(G)(I*1),F;E	8(F),I;Q(I)(G*1),I;J	I,I;R	ak;a3:V	S,S;U	al;a4:B	·_consts+816(SB),I;A(G)(I*1),I;B	·_consts+824(SB),M;A(M)(G*1),M;AM	F,M;E(I)(M*4),M;A	M,M;A(M)(G*1),M;K	M,$-1;R	ai;V	F,F;U	ak;a5:AE$30,F;AH	a0;U	ah;a6:V	F,F;U	a8;a7:T$224,M;A(G)(M*1),M;E(M)(F*4),F;A	F,F;A(F)(G*1),F;J	F,F;X	a9;a8:A	F,D
A D,r0+16(FP)
Y
a9:E	16(I),F;A(F)(G*1),F;E	124(F),M;A(M)(G*1),M;J	M,M;X	aa;T$120,F;A(F)(G*1),F;z$5,M;U	ad;aa:V	D,D;ab:A	D,F;U	a8;ac:T$-32,M;T$32,F;A	P,H;ad:E	8(F),N;A	N,N;Q(G)(N*1),N;J	N,N;X	ae;A	F,N;A(N)(G*1),N;A	N,S;A(S)(G*1),S;A	H,P;r	I,H;K	S,H;R	af;U	ag;ae:A	H,P;af:K	M,$32;R	ac;U	aa;ag:A	N,D;U	ab;ah:E	16(I),F;A(F)(G*1),F;T$224,F;A	H,M;r	I,H;T$-32,H;AV$2,H;T(G)(F*1),H;A	H,F;A(F)(G*1),F;J	F,F;R	a8;A	M,H;U	a9;ai:E(M)(I*1),N;E	16(N),N;A	N,N;B(G)(N*1),N;E(M)(I*1),S;j	N,F;R	aj;E(M)(I*1),N;E	24(N),N;A	N,N;A(N)(G*1),N;J	N,N;X	al;aj:E(M)(I*1),M;E	12(M),M;A	M,M;A(M)(G*1),M;K	M,$-1;R	ai;V	F,F;ak:A	F,S;al:A	S,M;A(G)(M*1),M;A(M)(G*1),I;E	12(I),M;A(M)(G*1),F;U	a5

TEXT ·Fn13593(SB),$56-12
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),H;B	·_consts+840(SB),M;Q(H)(M*1),N;AM$2,N;v	R8B,(H)(M*1);E	4(I),M;A(M)(H*1),N;K	N,$2;AH	a0
B	D,m+0(FP)
A	I,l0+8(FP)
A	M,36a;A$4,F;A$1,G;U	a2;a0:
Y
a1:T$4,F;A	N,G;a2:A	I,N;A(N)(H*1),N;T	F,N;A	N,N;A(N)(H*1),N;AE$0,N;AH	a4;E	4(N),S;A(S)(H*1),P;AE$8,P;AH	a4;AM$256,P;A	P,(H)(S*1);E	20(N),S;A(S)(H*1),S;T$8,S;A(S)(H*1),S;K	S,$1284;R	a3;E	16(N),P;A(P)(H*1),P;T$232,P;A(P)(H*1),P;J	P,P;X	a4;a3:A	N,P;t(H)(P*1);B	64(D),H;C	S,S;j	H,S;y	a7;B	56(D),H;AA$4,S;B(H)(S*1),W;B	8(H)(S*1),H;B	Ty2(SB),S;j	W,S;R	a6;A	F,32a;B	P,40a;A	G,28a;B(H),F;A	N,I;B	H,G;O	F
B	m+0(FP),D
K	40(D),$0;R	a5;B	32(D),H;B	40a,M;AF(H)(M*1);A	32a,F;A	28a,G
A	l0+8(FP),I
A	36a,M;a4:E	1(G),N;A(H)(M*1),S;K	S,N;AT	a1;U	a0;a5:
Y
a6:B	W,D;B	S,I;B	Ty1(SB),F;O	Tsig(SB);a7:O	Tbnd(SB);AP	D,D

TEXT ·Fn13594(SB),$0-12
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),D;A	I,F;A(F)(D*1),F;J	F,F;X	a2;E	4(I),G;A(D)(G*1),G;K	G,$2;AH	a2;E	4(F),I;AE$0,G;AH	a1;A	I,I;A(I)(D*1),I;AE$0,I;AH	a0;T$4,I;AM$256,(D)(I*1);a0:E	8(F),I;a1:A	G,H;l$1073741823,G;K	G,$2;R	a4;a2:
Y
a3:A	G,I;a4:A	I,G;A(D)(G*1),G;AE$0,G;AH	a5;T$4,G;AM$256,(D)(G*1);a5:E	4(I),G;A	G,G;A(D)(G*1),G;AE$0,G;AH	a6;T$4,G;AM$256,(D)(G*1);a6:E	8(I),G;E(F)(H*4),I;K	I,G;R	a3;U	a2

TEXT ·Fn13682(SB),$64-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;E	8(I),H;Q(H)(G*1),H;K	H,$6;R	a0;A	I,H;A(H)(G*1),H;V	I,I;U	a1;a0:
A	F,l1+12(FP)
B D,(c);A I,8a;O ·gcasmFwdFn13655(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a5;B	32(F),G
A	l1+12(FP),F
A	D,H;A	H,I
B	m+0(FP),D
a1:A	I,52a;E	8(F),M;Q(G)(M*1),M;K	M,$6;R	a2;A	F,M;A(G)(M*1),G;V	F,F;U	a3;a2:A	H,44a;A	F,I;B D,(c);A I,8a;O ·gcasmFwdFn13655(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a5;A	44a,H;A	D,G;A	G,F
B	m+0(FP),D
a3:A	F,48a;E	20(H),I;E	20(G),F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn14222(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a5;A	D,40a;B	32(G),F;A	52a,I;J	I,I;X	a4;E	4(I),H;Q(H)(F*1),H;AE$6,H;AH	a4;A	I,H;A(H)(F*1),M;E-1(M),N;A	N,(F)(H*1);K	M,$1;R	a4;B	G,D;B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;B	32(D),F;A	40a,D
B	m+0(FP),G
a4:A	48a,I;J	I,I;X	a7;E	4(I),H;Q(F)(H*1),H;AE$6,H;AH	a7;A	I,H;A(F)(H*1),M;E-1(M),N;A	N,(F)(H*1);K	M,$1;R	a7;B	G,D;B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;X	a6;a5:V	D,D
A D,r0+16(FP)
Y
a6:A	40a,D;a7:
A D,r0+16(FP)
Y

TEXT ·Fn13850(SB),$64-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
A	80(D),N;A	96(D),S;A	N,P;r	S,N;K	N,$65536;AN	a0;O Hp13(SB);U	ab;a0:B	32(D),N;E-32(P),S;A	S,80(D);E-20(P),S;A	H,(N)(S*1);E-8(P),S;A$0,(N)(S*1);E-16(P),S;B$0,(N)(S*1);J	I,I;R	a1;V	F,F;U	a8;a1:B	·_consts+848(SB),W;k	W,N;C(N),N;B	64(D),W;j	W,N;y	aa;B	56(D),W;AA$4,N;B(W)(N*1),Z;B	8(W)(N*1),G;B	Ty7(SB),N;j	Z,N;R	a9
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	P,52a;A	S,48a;B(G),N;E-16(P),I;A	M,F;A	H,M;n$-24;O	N;n$24
B	m+0(FP),D
K	40(D),$0;R	a5;B	32(D),G
A	l1+12(FP),H
J	H,H;R	a2;A	52a,M;U	a3;a2:A	52a,M;E-12(M),N;A(G)(N*1),S;K	S,H;y	a3;A	H,(G)(N*1);a3:A	48a,H;A(H)(G*1),N;J	N,N;X	a4;E-12(M),S;A(S)(G*1),P;T	P,N;A	N,N;v$0,(G)(N*1);A(H)(G*1),H;J	H,H;R	a7;a4:A$9844351,I;V	F,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn11472(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;X	a6;a5:V	D,D
A D,r0+24(FP)
Y
a6:B	32(G),F
A	l0+8(FP),I
A	I,I;A	D,(F)(I*1);B	G,D;A	52a,P;V	F,F;U	a8;a7:
A	l0+8(FP),F
A	F,F;A	H,(G)(F*1);A(S)(G*1),F;A	M,P;a8:A	P,80(D);A	F,D
A D,r0+24(FP)
Y
a9:B	Z,D;B	N,I;B	Ty1(SB),F;O	Tsig(SB);aa:O	Tbnd(SB);ab:AP	D,D;U	ab

TEXT ·Fn13885(SB),$64-12
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),G;B	·_consts+856(SB),H;A(G)(H*1),H;K	I,H;y	a3
A	I,l0+8(FP)
B	·_consts+864(SB),N;B	·_consts+872(SB),S;B	·_consts+880(SB),P;A(G)(P*1),W;A(G)(N*1),N;A(G)(S*1),S;K	W,I;AT	a0
B	D,m+0(FP)
E	4095(I),H;l$-4096,H;A	H,(G)(P*1);E(H)(N*1),F;z$2,F;A	S,I;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn11469(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a2;B	32(G),P;B	·_consts+872(SB),W;A	D,(P)(W*1);B	·_consts+864(SB),W;A(P)(W*1),N;B	·_consts+888(SB),W;E(D)(N*4),Z;E-1(Z),Z;A	Z,(P)(W*1);B	·_consts+856(SB),W;A(P)(W*1),H
A	l0+8(FP),I
A	D,S;B	G,D;B	P,G;a0:A	I,M;r	H,M;z$2,M;J	M,M;X	a1;B	G,48a;E(S)(N*4),G;E(G)(H*4),I;V	F,F;B D,(c);A I,8a;A F,12a;A M,16a;O Hp20(SB);B	48a,G
A	l0+8(FP),I
a1:k	·_consts+856(SB),G;A	I,(G);U	a3;a2:
Y
a3:
Y

TEXT ·Fn13916(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	80(D),N;E-16(N),S;A	S,80(D);B	·_consts+896(SB),S;A(S)(G*1),S;J	S,S;R	a0;V	G,G;U	a6;a0:
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	N,56a;A	S,60a;A	F,H;U	a2;a1:B	G,D
A	l0+8(FP),I
A	l1+12(FP),H
A	60a,S;B	N,G;a2:A	F,64a;E	4(S),N;A	N,68a;A(N)(G*1),G;E(H)(I*1),N;r	F,N;A	G,I;A	F,M;V	H,H;A	N,F;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn14035(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a7;B	32(G),N;J	D,D;AS	a3;A	64a,F;r	D,F;U	a4;a3:B	·_consts+336(SB),H;A(N)(H*1),H;K	H,$6;R	a5;A	68a,H;A(H)(N*1),H;A	56a,I;E-4(I),S;A$2,(N)(S*1);E-8(I),S;A	H,(N)(S*1);T$-8,I;B	G,D;A$1,F;A$10000,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn14047(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a7;J	D,D;AR	a5;B	32(G),N;A	56a,S;E-2(S),P;k	N,P;AK(P),P;J	P,P;AR	a5;A	64a,F;a4:J	F,F;AO	a1;B	G,D;A	56a,N
A	l1+12(FP),G
U	a6;a5:B	G,D;B D,(c);O ·gcasmFwdFn10920(SB)
B	m+0(FP),F
K	40(F),$0;R	a7
A	l1+12(FP),G
A	64a,I;r	I,G;B	F,D;A	56a,N;a6:A	N,80(D);A	G,D
A D,r0+16(FP)
Y
a7:V	D,D
A D,r0+16(FP)
Y

TEXT ·Fn13979(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;B	·_consts+896(SB),H;A(H)(G*1),H;J	H,H;X	a2;K	F,$3;AS	a0;E(F)(I*1),M;E-2(M),M;A	M,M;k	G,M;AB(M),M;E(F)(I*1),N;E-1(N),N;A	N,N;k	G,N;AB(N),N;E	3(I),S;k	G,S;AB(S),S;z$4,M;T	F,M;T	S,N;E(M)(N*4),M;U	a1;a0:A	F,M;a1:A	M,N;l$127,M;E(H)(M*4),H;E	8268(H),H;A	H,H;A(H)(G*1),H;J	H,H;R	ag;a2:V	F,F;a3:J	F,F;R	a9
B	D,m+0(FP)
A	I,l0+8(FP)
B D,(c);O ·gcasmFwdFn37763(SB)
B	m+0(FP),D
A	l0+8(FP),I
A$61,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn37989(SB);C 16a,D
A	l0+8(FP),I
K	D,I;X	a7
B	m+0(FP),G
B	32(G),H;A	D,N;Q(N)(H*1),N;r	I,D;J	N,N;R	a6;B	·_consts+712(SB),N;A(N)(H*1),N;J	N,N;X	a5;A	N,S;A(S)(H*1),H;J	H,H;X	a4;A	D,68a;T$4,N;U	ab;a4:V	D,D;U	a8;a5:V	D,D;U	a8;a6:V	D,D;U	a8;a7:V	D,D;a8:A	D,F;a9:A	F,D
A D,r0+16(FP)
Y
aa:T$4,N;A	M,D
A	l0+8(FP),I
ab:A	H,64a;A	N,60a;A	H,F;A	D,M;B	G,D;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn38000(SB);C 24a,D
B	m+0(FP),G
B	32(G),H;J	D,D;R	ac;A	64a,N;A	68a,M;E(M)(N*1),S;A	S,S;Q(S)(H*1),S;K	S,$61;R	ad;U	ae;ac:A	68a,M;ad:A	60a,N;A	N,S;A(S)(H*1),H;J	H,H;R	aa;U	af;ae:E(M)(N*1),D;E	1(D),D;U	a8;af:V	D,D;U	a8;ag:A	H,M;A(M)(G*1),M;K	M,N;R	am;E	4(H),M;A(M)(G*1),M;K	M,F;R	am;E	8(H),M;A(M)(G*1),M;J	F,F;R	ah;V	W,W;U	al;ah:A	I,S;A	F,P;U	aj;ai:AF	F;t	M;t	I;aj:A	M,W;Q(W)(G*1),W;A	I,Z;Q(Z)(G*1),Z;K	Z,W;R	ak;K	F,$1;R	ai;A	P,F;A	S,I;V	W,W;U	al;ak:r	Z,W;A	P,F;A	S,I;al:J	W,W;X	an;am:T$20,H;A(H)(G*1),H;J	H,H;R	ag;U	a2;an:T$16,H;A(H)(G*1),F;U	a3

TEXT ·Fn14020(SB),$88-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(D),G;E-512(G),H;B	32(D),N;A	H,80(D);J	I,I;AS	a2;B	·_consts+904(SB),S;A(S)(N*1),S;K	S,I;AR	a2;B	·_consts+912(SB),S;A(S)(N*1),S;J	S,S;X	a2;E(I)(I*4),P;E(S)(P*4),W;A	W,W;A(W)(N*1),W;J	W,W;AN	a1;E(S)(P*4),S;E	8(S),S;A	S,S;Q(S)(N*1),S;K	S,$1;X	a0;A	I,W;U	a1;a0:B	·_consts+336(SB),S;A$8,(N)(S*1);A$-1,W;a1:A	W,I;a2:J	I,I;AN	a3;A$-1,F;U	ac;a3:B	·_consts+920(SB),S;A(S)(N*1),S;K	S,I;AR	a4;B	·_consts+928(SB),S;E(I)(I*2),P;z$2,P;T(N)(S*1),P;A	P,S;Q(S)(N*1),S;K	S,$1;R	a4;E	2(P),S;Q(S)(N*1),S;K	S,$1;R	a5;a4:B	·_consts+336(SB),F;A$57,(N)(F*1);A$-1,F;U	ac;a5:
B	D,m+0(FP)
A	G,64a;A	H,72a;A	I,76a;A	F,I;A	M,F;A	H,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn14019(SB);C 24a,D
B	m+0(FP),I
K	40(I),$0;R	a9;J	D,D;AN	a6;B	I,D;A	64a,G;A$-1,F;U	ac;a6:B	120(I),G;B	128(I),N;B	536(G),G;A	76a,F;A	72a,M;A	D,H;B	N,D;n$-32;O	G;n$32;J	D,D;R	a7;A	64a,G;A	D,F
B	m+0(FP),D
U	ac;a7:K	D,$27;X	a8
B	m+0(FP),F
B	32(F),G;U	ab;a8:A	D,68a
B	m+0(FP),D
B D,(c);O ·gcasmFwdFn14117(SB);C 8a,D
B	m+0(FP),F
K	40(F),$0;X	aa;a9:V	D,D
A D,r0+24(FP)
Y
aa:B	32(F),G;A	68a,D;ab:k	·_consts+336(SB),G;A	D,(G);B	F,D;A	64a,G;A$-1,F;ac:A	G,80(D);A	F,D
A D,r0+24(FP)
Y

TEXT ·Fn14100(SB),$96-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	80(D),H;A	H,64a;E-8208(H),M;A	M,80(D);A	I,N;Q(G)(N*1),N;K	N,$47;X	a8;J	N,N;R	a0;B	·_consts+336(SB),F;A$44,(G)(F*1);U	aa;a0:
A	I,l0+8(FP)
A	M,80a;B	·_consts+936(SB),N;E-4096(H),S;A	S,68a;A(G)(N*1),G;K	H,$4096;R	a1;A	G,I;B D,(c);A I,8a;O ·gcasmFwdFn37993(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;J	D,D;R	a3;B	·_consts+336(SB),N;A$48,(G)(N*1);B	F,D;V	F,F;U	a4;a1:A	G,76a;A	G,I;B D,(c);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,D;E	1(D),F;K	F,$4096;y	a2
B	m+0(FP),D
B	32(D),G;B	·_consts+336(SB),N;A$68,(G)(N*1);V	F,F;U	a4;a2:
B	m+0(FP),D
A	68a,I;A	76a,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn37991(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;B	G,F;B	H,G;a3:A	D,F
B	m+0(FP),D
a4:J	F,F;R	a5;A	64a,H;U	aa;a5:A	64a,I;E-8204(I),N
A	l0+8(FP),S
A	S,(G)(N*1);A	80a,H;A	H,N;A	68a,S;A	S,(G)(N*1);T$-8192,I;A	I,84a;A$4096,F;A$8609615,M;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn37958(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a7;K	D,$4096;AH	a6;B	32(G),F;k	·_consts+336(SB),F;A$37,(F);B	G,D;A	64a,H;U	aa;a6:B	G,D;A	84a,I;U	a8;a7:V	D,D
A D,r0+16(FP)
Y
a8:A	I,72a;B D,(c);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),I
B	120(I),F;B	128(I),G;B	304(F),F;A	D,M
A	l1+12(FP),H
B	G,D;B	F,G;A	72a,F;n$-32;O	G;n$32;J	D,D;R	a9
B	m+0(FP),D
A	64a,H;V	F,F;U	ab;a9:
B	m+0(FP),F
B	32(F),G;k	·_consts+336(SB),G;A	D,(G);B	F,D;A	64a,H;aa:A$-1,F;ab:A	H,80(D);A	F,D
A D,r0+16(FP)
Y

TEXT ·Fn14107(SB),$96-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	80(D),H;A	H,64a;E-8208(H),M;A	M,80(D);A	I,N;Q(G)(N*1),N;K	N,$47;X	a8;J	N,N;R	a0;B	·_consts+336(SB),F;A$44,(G)(F*1);U	aa;a0:
A	I,l0+8(FP)
A	M,80a;B	·_consts+936(SB),N;E-4096(H),S;A	S,68a;A(G)(N*1),G;K	H,$4096;R	a1;A	G,I;B D,(c);A I,8a;O ·gcasmFwdFn37993(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;J	D,D;R	a3;B	·_consts+336(SB),N;A$48,(G)(N*1);B	F,D;V	F,F;U	a4;a1:A	G,76a;A	G,I;B D,(c);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,D;E	1(D),F;K	F,$4096;y	a2
B	m+0(FP),D
B	32(D),G;B	·_consts+336(SB),N;A$68,(G)(N*1);V	F,F;U	a4;a2:
B	m+0(FP),D
A	68a,I;A	76a,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn37991(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;B	G,F;B	H,G;a3:A	D,F
B	m+0(FP),D
a4:J	F,F;R	a5;A	64a,H;U	aa;a5:A	64a,I;E-8204(I),N
A	l0+8(FP),S
A	S,(G)(N*1);A	80a,H;A	H,N;A	68a,S;A	S,(G)(N*1);T$-8192,I;A	I,84a;A$4096,F;A$8609615,M;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn37958(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a7;K	D,$4096;AH	a6;B	32(G),F;k	·_consts+336(SB),F;A$37,(F);B	G,D;A	64a,H;U	aa;a6:B	G,D;A	84a,I;U	a8;a7:V	D,D
A D,r0+16(FP)
Y
a8:A	I,72a;B D,(c);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),I
B	120(I),F;B	128(I),G;B	288(F),F;A	D,M
A	l1+12(FP),H
B	G,D;B	F,G;A	72a,F;n$-32;O	G;n$32;J	D,D;R	a9
B	m+0(FP),D
A	64a,H;V	F,F;U	ab;a9:
B	m+0(FP),F
B	32(F),G;k	·_consts+336(SB),G;A	D,(G);B	F,D;A	64a,H;aa:A$-1,F;ab:A	H,80(D);A	F,D
A D,r0+16(FP)
Y

TEXT ·Fn14109(SB),$104-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(D),G;A	80(D),H;A	H,72a;E-8208(H),N;A	N,80(D);A	I,S;Q(G)(S*1),S;K	S,$47;X	a8;J	S,S;R	a0;B	·_consts+336(SB),F;A$44,(G)(F*1);U	aa;a0:
A	I,l0+8(FP)
A	N,88a;B	·_consts+936(SB),S;E-4096(H),P;A	P,76a;A(G)(S*1),G;K	H,$4096;R	a1;A	G,I;B D,(c);A I,8a;O ·gcasmFwdFn37993(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;J	D,D;R	a3;B	·_consts+336(SB),N;A$48,(G)(N*1);B	F,D;V	F,F;U	a4;a1:A	G,84a;A	G,I;B D,(c);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,D;E	1(D),F;K	F,$4096;y	a2
B	m+0(FP),D
B	32(D),G;B	·_consts+336(SB),N;A$68,(G)(N*1);V	F,F;U	a4;a2:
B	m+0(FP),D
A	76a,I;A	84a,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn37991(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;B	G,F;B	H,G;a3:A	D,F
B	m+0(FP),D
a4:J	F,F;R	a5;A	72a,H;U	aa;a5:A	72a,I;E-8204(I),N
A	l0+8(FP),S
A	S,(G)(N*1);A	88a,H;A	H,N;A	76a,S;A	S,(G)(N*1);T$-8192,I;A	I,92a;A$4096,F;A$8609615,M;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn37958(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a7;K	D,$4096;AH	a6;B	32(G),F;k	·_consts+336(SB),F;A$37,(F);B	G,D;A	72a,H;U	aa;a6:B	G,D;A	92a,I;U	a8;a7:V	D,D
A D,r0+24(FP)
Y
a8:A	I,80a;B D,(c);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),I
B	120(I),F;B	128(I),G;B	296(F),F;A	D,M
A	l1+12(FP),H
A	l2+16(FP),N
A$1,S;B	G,D;B	F,G;A	80a,F;n$-32;O	G;n$32;J	D,D;R	a9
B	m+0(FP),D
A	72a,H;V	F,F;U	ab;a9:
B	m+0(FP),F
B	32(F),G;k	·_consts+336(SB),G;A	D,(G);B	F,D;A	72a,H;aa:A$-1,F;ab:A	H,80(D);A	F,D
A D,r0+24(FP)
Y

TEXT ·Fn14110(SB),$104-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(D),G;A	80(D),H;A	H,72a;E-8208(H),N;A	N,80(D);A	I,S;Q(G)(S*1),S;K	S,$47;X	a8;J	S,S;R	a0;B	·_consts+336(SB),F;A$44,(G)(F*1);U	aa;a0:
A	I,l0+8(FP)
A	N,88a;B	·_consts+936(SB),S;E-4096(H),P;A	P,76a;A(G)(S*1),G;K	H,$4096;R	a1;A	G,I;B D,(c);A I,8a;O ·gcasmFwdFn37993(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;J	D,D;R	a3;B	·_consts+336(SB),N;A$48,(G)(N*1);B	F,D;V	F,F;U	a4;a1:A	G,84a;A	G,I;B D,(c);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,D;E	1(D),F;K	F,$4096;y	a2
B	m+0(FP),D
B	32(D),G;B	·_consts+336(SB),N;A$68,(G)(N*1);V	F,F;U	a4;a2:
B	m+0(FP),D
A	76a,I;A	84a,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn37991(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;B	G,F;B	H,G;a3:A	D,F
B	m+0(FP),D
a4:J	F,F;R	a5;A	72a,H;U	aa;a5:A	72a,I;E-8204(I),N
A	l0+8(FP),S
A	S,(G)(N*1);A	88a,H;A	H,N;A	76a,S;A	S,(G)(N*1);T$-8192,I;A	I,92a;A$4096,F;A$8609615,M;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn37958(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a7;K	D,$4096;AH	a6;B	32(G),F;k	·_consts+336(SB),F;A$37,(F);B	G,D;A	72a,H;U	aa;a6:B	G,D;A	92a,I;U	a8;a7:V	D,D
A D,r0+24(FP)
Y
a8:A	I,80a;B D,(c);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),I
B	120(I),F;B	128(I),G;B	296(F),F;A	D,M
A	l1+12(FP),H
A	l2+16(FP),N
V	S,S;B	G,D;B	F,G;A	80a,F;n$-32;O	G;n$32;J	D,D;R	a9
B	m+0(FP),D
A	72a,H;V	F,F;U	ab;a9:
B	m+0(FP),F
B	32(F),G;k	·_consts+336(SB),G;A	D,(G);B	F,D;A	72a,H;aa:A$-1,F;ab:A	H,80(D);A	F,D
A D,r0+24(FP)
Y

TEXT ·Fn14135(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
A	80(D),H;A	H,56a;E-16(H),G;A	G,80(D);B	120(D),G;B	128(D),N;B	424(G),G;T$-8,H;A	F,M;A	I,F;B	D,I;B	N,D;n$-24;O	G;n$24
B	m+0(FP),I
B	32(I),G;J	D,D;AN	a0;B	·_consts+336(SB),F;Aq	D;A	D,(G)(F*1);A$-1,F;U	a3;a0:A	56a,H;E-8(H),M;B(G)(M*1),G
A	l1+12(FP),M
J$1073741824,M;A$0,M;B	G,N;CMOVQNE	M,G;j	G,$2147483631;AT	a2;A	D,60a;B	N,64a;E	16(G),F;B	I,D;A	F,I;B D,(c);A I,8a;O ·gcasmFwdFn38022(SB);C 16a,D;J	D,D;X	a1;E	8(D),F;E	4(D),G;A	D,I
B	m+0(FP),H
B	32(H),M;B	64a,N;B	N,(M)(F*1);A	60a,F;A	F,(M)(G*1);B	·_consts+944(SB),F;A(M)(F*1),F;A	F,(M)(I*1);B	·_consts+944(SB),F;A	D,(M)(F*1);E	16(D),F;B	H,I;U	a3;a1:A	60a,D
B	m+0(FP),I
a2:B	120(I),G;B	128(I),H;B	432(G),G;A	D,F;B	H,D;n$-24;O	G;n$24
B	m+0(FP),G
B	32(G),H;k	·_consts+336(SB),H;A$48,(H);B	G,I;A$-1,F;a3:A	56a,G;A	G,80(I);A	F,D
A D,r0+16(FP)
Y

TEXT ·Fn14161(SB),$56-24
L
B m+0(FP),D
C l0+8(FP),I
B l1+16(FP),F
B	32(D),G;A	80(D),H;E-32(H),M;A	M,80(D);E-24(H),M;B$3,(G)(M*1);B	F,M;SARQ$63,F;XORQ	F,M;SUBQ	F,M;B	M,S;l$268435455,M;E-12(H),P;A	M,(G)(P*1);B	S,P;Aw$28,S;l$268435455,S;E-8(H),W;A	S,(G)(W*1);Aw$56,P;E-4(H),W;A	P,(G)(W*1);J	S,S;X	a0;A$2,M;U	a1;a0:J	M,M;AU	DIB;Q	DIB,M;a1:
B	D,m+0(FP)
A	I,l0+8(FP)
A	H,44a;E-28(H),N;E-16(H),S;E-12(H),W;T$-28,H;AW	P,P;A$3,P;Ac	M,P;A	P,(G)(N*1);A	W,(G)(S*1);A	I,F;A	H,I;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn31601(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a3;J	D,D;X	a4;K	D,$-2;R	a2;B	G,D;A$9722699,I;B D,(c);A I,8a;O ·gcasmFwdFn14149(SB)
B	m+0(FP),F
K	40(F),$0;R	a3;O Hp13(SB);U	a7;a2:B	G,D;B D,(c);O ·gcasmFwdFn14151(SB)
B	m+0(FP),F
K	40(F),$0;R	a3;O Hp13(SB);U	a6;a3:
Y
a4:
B	l1+16(FP),D
AW	D,D;AN	a5;B	32(G),D
A	l0+8(FP),F
T$8,F;A$1,(D)(F*1);a5:A	44a,D;A	D,80(G)
Y
a6:U	a6;a7:U	a7

TEXT ·Fn14259(SB),$72-8
L
B m+0(FP),D
B	32(D),G;B	·_consts+952(SB),N;Q(G)(N*1),N;J	N,N;R	a0;B	·_consts+960(SB),N;A(G)(N*1),N;U	a7;a0:B	·_consts+984(SB),N;Q(N)(G*1),N;K	N,$1;R	a1;A$9718123,I;B D,(c);A I,8a;O ·gcasmFwdFn14242(SB)
B	m+0(FP),D
K	40(D),$0;R	a9;B	32(D),G;a1:B	·_consts+960(SB),N;B	·_consts+968(SB),S;A(G)(S*1),M;A(G)(N*1),I;A	I,60a;J	M,M;X	a2;B	·_consts+976(SB),N;A(G)(N*1),G;A$1,F;A	I,H;A	G,I;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn37951(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;R	a9;B	32(D),F;k	·_consts+968(SB),F;A$0,(F);A	60a,I;a2:B D,(c);A I,8a;O ·gcasmFwdFn37926(SB);C 16a,D
B	m+0(FP),I
K	40(I),$0;R	a9;B	32(I),G;B	·_consts+904(SB),H;A(G)(H*1),H;J	H,H;AO	a3;V	N,N;U	a6;a3:B	·_consts+912(SB),H;A(H)(G*1),H;J	H,H;R	a4;V	N,N;U	a6;a4:A	H,N;A(N)(G*1),N;J	N,N;AN	a6;T$8,H;Q(H)(G*1),H;K	H,$1;X	a5;V	N,N;U	a6;a5:B	·_consts+336(SB),H;A$8,(G)(H*1);A$-1,N;a6:B	120(I),G;B	128(I),D;B	672(G),G;A	N,F;V	M,M;n$-32;O	G;n$32
B	m+0(FP),D
B	32(D),G;B	·_consts+952(SB),H;v$0,(G)(H*1);A	60a,N;a7:B	·_consts+968(SB),S;A(G)(S*1),M;J	M,M;X	a8;A	N,56a;B	·_consts+976(SB),S;A(G)(S*1),I;A$1,F;A	N,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn37951(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;R	a9;B	32(D),F;k	·_consts+968(SB),F;A$0,(F);A	56a,N;a8:A	N,I;B D,(c);A I,8a;O ·gcasmFwdFn37926(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a9
Y
a9:
Y

TEXT ·Fn14346(SB),$80-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(D),G;A	80(D),N;A	N,60a;E-32(N),S;A	S,80(D);E	4(I),S;A(S)(G*1),S;E	8(S),P;Q(P)(G*1),P;AE$1,P;AH	a0;V	I,I;A$8,F;A$8950865,M;A	I,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn10898(SB)
B	m+0(FP),G
K	40(G),$0;R	a5;A	60a,I;A$-1,H;U	a7;a0:
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
E-8(N),H;A	H,68a;B$0,(G)(H*1);A	S,H;B(G)(H*1),F;E-8(N),I;A	I,64a;B D,(c);A I,8a;B F,16a;O ·gcasmFwdFn14317(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;A	64a,I
A	l1+12(FP),F
A	l2+16(FP),M
B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn14319(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a5;J	D,D;R	a4;B	32(G),F;A	68a,H;A(H)(F*1),I;J	I,I;R	a1;A	60a,I;A$-1,H;U	a7;a1:E	4(I),H;Q(H)(F*1),H;AE$6,H;AD	a2;A	60a,I;A$-1,H;U	a7;a2:A	I,H;A(H)(F*1),M;E-1(M),N;A	N,(F)(H*1);K	M,$1;X	a3;A	60a,I;A$-1,H;U	a7;a3:B	G,D;B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;R	a5;B	F,G;A	60a,I;A$-1,H;U	a7;a4:A	60a,H;T$-24,H;B	G,D
A	l0+8(FP),I
A$-4,F;A	64a,M;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn14347(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;X	a6;a5:V	D,D
A D,r0+24(FP)
Y
a6:B	32(G),F;A	60a,I;E-24(I),H;A(H)(F*1),F;J	D,D;A$-1,H;u	F,H;a7:A	I,80(G);A	H,D
A D,r0+24(FP)
Y

TEXT ·Fn1449(SB),$80-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	80(D),M;A	M,56a;E-32(M),H;A	H,68a;A	H,80(D);E	28(I),H;A(H)(G*1),I;E-12(M),H;E-4(M),N;A	N,(G)(H*1);E-16(M),H;E-8(M),N;A	N,(G)(H*1);T$-16,M;A$8635180,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a2;K	D,$-1;X	a4;B	32(G),N
A	l0+8(FP),S
T$16,S;A(S)(N*1),I;E-16(I),S;A	S,P;A(P)(N*1),P;J	P,P;R	a0;E	16(I),H;A(H)(N*1),H;T$4,H;A(H)(N*1),H;A	68a,M;A	M,S;A	H,(N)(S*1);B	G,D;V	I,I;A$9202913,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;R	a2;U	a4;a0:A	I,64a;A	P,P;A(P)(N*1),F;A	F,60a;A	56a,P;E-8(P),W;A(W)(N*1),M;T$-4,P;A(P)(N*1),H;B	G,D;A	S,I;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn1446(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a2;B	32(G),H;J	D,D;R	a1
A	l1+12(FP),D
T$8,D;A$2,(H)(D*1);U	a4;a1:A	64a,N;T$-12,N;A	N,N;A(N)(H*1),M;A	60a,I;A	D,F;B	G,D;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn1450(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;X	a3;a2:
Y
a3:B	32(G),F
A	l1+12(FP),I
T$8,I;J	D,D;A$2,D;A$3,H;u	H,D;A	D,(F)(I*1);a4:A	56a,D;A	D,80(G)
Y

TEXT ·Fn14524(SB),$64-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
A	80(D),G;A	96(D),H;A	G,M;r	H,G;K	G,$65536;AS	a1;B	32(D),G;E-32(M),H;A	H,80(D);E	12(I),H;A(H)(G*1),H;J	H,H;X	a0
B	D,m+0(FP)
A	F,l1+12(FP)
U	a4;a0:V	F,F;U	a3;a1:O Hp13(SB);a2:AP	D,D;U	a2;a3:T$32,80(D);A	F,D
A D,r0+16(FP)
Y
a4:E	28(H),M;A(G)(M*1),M;J	M,M;X	a5;A	M,M;A(M)(G*1),M;K	M,$1;X	a7;a5:A	80(D),M;A	96(D),N;A	M,S;r	N,M;K	M,$65536;AS	ai;E-32(S),M;A	M,80(D);E	12(H),M;A(G)(M*1),M;J	M,M;R	a6;V	I,I;U	b4;a6:A	H,48a;U	au;a7:E	20(H),M;A(M)(G*1),M;J	M,M;R	ap;a8:V	I,I;a9:J	I,I;R	aa;V	I,I;U	ah;aa:E	24(I),M;A(G)(M*1),M;J	M,M;R	ab;V	I,I;U	ah;ab:A	M,I;U	ad;ac:t	M;ad:A	M,N;k	G,N;AB(N),N;J	N,N;X	ag;K	N,$127;AT	ae;B	·_consts+992(SB),S;E(S)(N*4),N;A	N,N;A(N)(G*1),N;s$3,N;l$1,N;U	af;ae:V	N,N;af:J	N,N;R	ac;A	F,M;Q(M)(G*1),M;A	I,N;Q(N)(G*1),N;K	N,M;R	ak;E	1(F),N;E	1(I),S;U	an;ag:V	I,I;ah:J	I,I;R	aj;T$8,H;A(G)(H*1),H;J	H,H;R	a4;U	aj;ai:O Hp13(SB);U	as;aj:A	I,F;U	a3;ak:AB	R8B,N;AB	DIB,M;K	M,N;A$-1,M;A$1,N;Aa	N,M;al:J	M,M;AY	DIB;Q	DIB,I;U	ah;am:t	N;t	S;A	P,M;an:J	M,M;X	ao;A	S,M;Q(M)(G*1),M;A	N,P;Q(P)(G*1),P;K	P,M;X	am;A	M,N;A	P,M;U	ak;ao:A$1,N;V	M,M;U	al;ap:E	4(M),N;A(N)(G*1),N;J	N,N;X	aq;A	N,N;A(N)(G*1),N;K	N,$60;X	ar;aq:A	M,M;A(M)(G*1),M;J	M,M;R	ap;U	a8;ar:A	M,I;U	a9;as:U	as;at:B	G,D
A	l1+12(FP),F
B	H,G;A	48a,H;au:A	M,44a;E	28(M),N;A(G)(N*1),N;J	N,N;X	av;A	N,N;A(G)(N*1),G;K	G,$1;X	aw;av:A	M,I;B D,(c);A I,8a;A F,12a;O ·Fn14524(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;U	b2;aw:A	M,I;A$60,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn14626(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;J	D,D;R	ax;V	D,D;U	b2;ax:E	24(D),M;A(M)(H*1),N;J	N,N;R	ay;V	D,D;U	b2;ay:A	M,52a;U	b0;az:A	40a,N;t	N;A	52a,M;B	G,H;B	F,G;b0:A	N,S;k	H,S;AB(S),I;J	I,I;X	b1;A	N,40a;B	G,D;B D,(c);A I,8a;O ·gcasmFwdFn14706(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;J	D,D;R	az;A	52a,H;A(H)(G*1),G;B	F,D
A	l1+12(FP),I
A	G,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn14443(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;J	D,D;AY	DIB;Q	DIB,D;U	b2;b1:V	D,D;b2:J	D,D;R	b3;A	44a,M;T$8,M;A(H)(M*1),M;J	M,M;R	at;b3:
A	l1+12(FP),F
B	H,G;A	D,I
B	m+0(FP),D
A	48a,H;b4:T$32,80(D);U	ah

TEXT ·Fn14588(SB),$152-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;E	20(F),H;A(H)(G*1),N;J	N,N;X	a2;A	H,140a;U	a1;a0:
A	l1+12(FP),F
A	l0+8(FP),I
A	H,N;a1:A	N,H;A(H)(G*1),G;A	G,56a;A	N,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn14639(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),G;A	56a,H;J	H,H;R	a0
A	l1+12(FP),F
A	l0+8(FP),I
A	140a,H;a2:A(G)(H*1),H;J	H,H;R	ay;U	a4;a3:
Y
a4:V	H,H;a5:J	H,H;X	a7;E	24(H),M;A(M)(G*1),N;J	N,N;X	a7;A	H,76a;A	M,140a;A	N,72a;A	N,F;k	G,F;AB(F),I;A	I,136a;B D,(c);A I,8a;O ·gcasmFwdFn14713(SB);C 16a,D;A	D,84a
B	m+0(FP),D
B	32(D),F;k	·_consts+1000(SB),F;AB(F),I;B D,(c);A I,8a;O ·gcasmFwdFn14713(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;A	84a,H;K	D,H;R	a6;A	136a,D;A$8505263,I;A	72a,H;U	aw;a6:A	72a,D;A$8505263,I;U	a8;a7:
Y
a8:A	D,N;k	G,N;AB(N),N;A	I,S;k	G,S;AB(S),S;K	S,N;A$-1,N;A$1,S;AJ	S,N;a9:J	N,N;X	ab;A	140a,N;A(G)(N*1),S;J	S,S;X	ac;A	S,68a;A	S,H;k	H,G;AB(G),I;A	I,136a;B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn14713(SB);C 16a,D;A	D,116a
B	m+0(FP),D
B	32(D),F;k	·_consts+1016(SB),F;AB(F),I;B D,(c);A I,8a;O ·gcasmFwdFn14713(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;A	116a,H;K	D,H;R	aa;A	136a,D;A$8504015,I;A	68a,H;U	at;aa:A	68a,D;A$8504015,I;U	ad;ab:
A	l0+8(FP),D
T$68,D;A(G)(D*1),D;T$32,D;l$57928,(G)(D*1)
Y
ac:B	F,D
A	l0+8(FP),I
A	l1+12(FP),F
A	76a,M;A$555,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn14611(SB)
B	m+0(FP),G
K	40(G),$0;R	a3;U	a7;ad:A	D,N;k	G,N;AB(N),N;A	I,S;k	G,S;AB(S),S;K	S,N;A$-1,N;A$1,S;AJ	S,N;ae:J	N,N;X	ab;A	140a,N;A(G)(N*1),S;J	S,S;X	ac;A	S,64a;A	S,H;k	H,G;AB(G),I;A	I,136a;B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn14713(SB);C 16a,D;A	D,108a
B	m+0(FP),D
B	32(D),F;k	·_consts+1008(SB),F;AB(F),I;B D,(c);A I,8a;O ·gcasmFwdFn14713(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;A	108a,H;K	D,H;R	af;A	136a,D;A$8689807,I;A	64a,H;U	aq;af:A	64a,D;A$8689807,I;ag:A	D,N;k	G,N;AB(N),N;A	I,S;k	G,S;AB(S),S;K	S,N;A$-1,N;A$1,S;AJ	S,N;ah:J	N,N;X	aj;A	140a,N;A(G)(N*1),N;J	N,N;X	ac;A	N,60a;A	N,H;k	H,G;AB(G),I;A	I,136a;B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn14713(SB);C 16a,D;A	D,100a
B	m+0(FP),D
B	32(D),F;k	·_consts+1024(SB),F;AB(F),I;B D,(c);A I,8a;O ·gcasmFwdFn14713(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;A	100a,H;K	D,H;R	ai;A	136a,D;A$8773227,I;A	60a,H;U	an;ai:A	60a,D;A$8773227,I;U	ak;aj:
A	l0+8(FP),D
T$68,D;A(G)(D*1),D;T$32,D;l$-4,(G)(D*1)
Y
ak:A	D,N;k	G,N;AB(N),N;A	I,S;k	G,S;AB(S),S;K	S,N;A$-1,N;A$1,S;AJ	S,N;al:J	N,N;R	ac;U	aj;am:A	136a,D;A	88a,I;A	92a,H;an:Q	AL,N;J	N,N;X	ao;A	I,88a;t	H;A	H,92a;A	H,H;k	H,G;AB(G),I;A	I,136a;B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn14713(SB);C 16a,D;A	D,96a;A	88a,F;t	F;A	F,88a;A	F,F
B	m+0(FP),D
k	32(D),F;AB(F),I;B D,(c);A I,8a;O ·gcasmFwdFn14713(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;A	96a,H;K	D,H;X	am;A	92a,D;A	88a,I;U	ak;ao:V	N,N;U	al;ap:A	136a,D;A	120a,I;A	124a,H;aq:Q	AL,N;J	N,N;X	ar;A	I,120a;t	H;A	H,124a;A	H,H;k	H,G;AB(G),I;A	I,136a;B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn14713(SB);C 16a,D;A	D,104a;A	120a,F;t	F;A	F,120a;A	F,F
B	m+0(FP),D
k	32(D),F;AB(F),I;B D,(c);A I,8a;O ·gcasmFwdFn14713(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;A	104a,H;K	D,H;X	ap;A	124a,D;A	120a,I;U	ag;ar:V	N,N;U	ah;as:A	136a,D;A	128a,I;A	132a,H;at:Q	AL,N;J	N,N;X	au;A	I,128a;t	H;A	H,132a;A	H,H;k	H,G;AB(G),I;A	I,136a;B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn14713(SB);C 16a,D;A	D,112a;A	128a,F;t	F;A	F,128a;A	F,F
B	m+0(FP),D
k	32(D),F;AB(F),I;B D,(c);A I,8a;O ·gcasmFwdFn14713(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;A	112a,H;K	D,H;X	as;A	132a,D;A	128a,I;U	ad;au:V	N,N;U	ae;av:A	136a,D;A	48a,I;A	52a,H;aw:Q	AL,N;J	N,N;X	ax;A	I,48a;t	H;A	H,52a;A	H,H;k	H,G;AB(G),I;A	I,136a;B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn14713(SB);C 16a,D;A	D,80a;A	48a,F;t	F;A	F,48a;A	F,F
B	m+0(FP),D
k	32(D),F;AB(F),I;B D,(c);A I,8a;O ·gcasmFwdFn14713(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;A	80a,H;K	D,H;X	av;A	52a,D;A	48a,I;U	a8;ax:V	N,N;U	a9;ay:E	4(H),M;A(M)(G*1),M;J	M,M;X	az;A	M,M;A(G)(M*1),M;K	M,$7;X	a5;az:A	H,H;A(H)(G*1),H;J	H,H;R	ay;U	a4

TEXT ·Fn1487(SB),$80-24
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(D),G;A	80(D),N;A	N,60a;E-32(N),S;A	S,80(D);E	16(I),P;A(P)(G*1),P;E-16(P),W;A	W,Z;A(Z)(G*1),Z;J	Z,Z;X	a2;A	H,S;A(S)(G*1),S;E-16(S),P;A	P,d;A(d)(G*1),d;J	d,d;R	a0;E	16(S),H;A(H)(G*1),H;T$4,H;A(H)(G*1),H;E-16(N),S;A	H,(G)(S*1);E-16(N),M;V	I,I;A$9202913,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;R	a4;U	a3;a0:
A	F,l1+12(FP)
A	P,68a;A	Z,N;A(N)(G*1),F;A	d,N;A(N)(G*1),H;A	H,64a;A	M,I;A	W,M;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn1488(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a4;J	D,D;R	a1;B	32(G),D
A	l1+12(FP),F
T$8,F;A$1,(D)(F*1);U	a3;a1:K	D,$-3;AT	a3;B	G,D;A	64a,I
A	l1+12(FP),F
A	68a,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn1735(SB)
B	m+0(FP),G
K	40(G),$0;R	a4;U	a3;a2:E	16(P),H;A(H)(G*1),H;T$4,H;A(H)(G*1),H;A	S,N;A	H,(G)(N*1);V	I,I;A$9202913,F;A	S,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;R	a4;a3:A	60a,D;A	D,80(G)
Y
a4:
Y

TEXT ·Fn14983(SB),$0-36
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),P
B	32(D),D;B	·_consts+1032(SB),G;T	I,G;A(D)(G*1),G;J	G,G;X	a0;B	·_consts+1040(SB),G;T	I,G;A(D)(G*1),G;U	a1;a0:A$131072,G;a1:J	N,N;R	a2;E(G)(H*1),N;E	64(N),N;K	M,N;AT	a4;a2:K	H,$65536;AT	a3;E	30216(I),F;B	·_consts+1048(SB),G;T	I,G;A	F,(D)(G*1);E(H)(I*1),F;E	30216(F),F;V	G,G;U	a5;a3:E(S)(F*1),G;A	G,M;r	H,G;E	65504(G),H;B	·_consts+1048(SB),N;T	I,N;E(S)(F*1),S;E-32(S),S;J	P,P;u	H,G;A	G,(D)(N*1);u	S,M;A$2,G;A	M,F;U	a5;a4:E(G)(F*1),N;E(G)(F*1),F;E	32(F),F;B	·_consts+1048(SB),G;T	I,G;A	F,(D)(G*1);E(N)(H*1),M;E	32(M),M;A$1,G;A	M,F;a5:B	·_consts+1056(SB),H;T	I,H;A	G,(D)(H*1);B	·_consts+1064(SB),G;T	I,G;A	F,(D)(G*1)
Y

TEXT ·Fn15065(SB),$40-20
L
B m+0(FP),D
C l0+8(FP),I
A	80(D),H;A	96(D),M;A	H,N;r	M,H;B	32(D),M;K	H,$65536;AN	a0;O Hp13(SB);U	ai;a0:E-32(N),H;A	H,80(D);J	I,I;R	a1;A$-2,F;U	a9;a1:E	32(I),H;A(H)(M*1),N;J	N,N;R	a2;A$-2,F;U	a9;a2:A	N,S;A(M)(S*1),S;K	S,I;X	a3;A$-2,F;U	a9;a3:
B	D,m+0(FP)
A	I,l0+8(FP)
A	H,28a;A	N,24a;E	3148(N),S;A(S)(M*1),F;J	F,F;X	a4;E	44(I),S;E	40(I),P;k	M,P;C(P),P;B	64(D),W;A(S)(M*1),M;j	W,P;y	ah;B	56(D),S;AA$4,P;B(P)(S*1),W;B	8(P)(S*1),G;B	Ty6(SB),S;j	W,S;R	ag;B(G),H;A	M,I;O	H
B	m+0(FP),D
K	40(D),$0;R	a7;B	32(D),M
A	l0+8(FP),I
A	28a,H;A	24a,N;a4:E	3152(N),S;A(S)(M*1),F;J	F,F;X	a5;E	44(I),S;E	40(I),P;k	M,P;C(P),P;B	64(D),W;A(M)(S*1),M;j	W,P;y	af;B	56(D),S;AA$4,P;B(P)(S*1),W;B	8(P)(S*1),G;B	Ty6(SB),S;j	W,S;R	ae;B(G),H;A	M,I;O	H
B	m+0(FP),D
K	40(D),$0;R	a7;B	32(D),M
A	l0+8(FP),I
A	28a,H;A	24a,N;a5:T$3156,N;A(N)(M*1),F;J	F,F;X	a6;E	44(I),N;E	40(I),S;k	M,S;C(S),S;B	64(D),P;A(M)(N*1),M;j	P,S;y	ad;B	56(D),N;AA$4,S;B(S)(N*1),P;B	8(S)(N*1),G;B	Ty6(SB),N;j	P,N;R	ac;B(G),H;A	M,I;O	H
B	m+0(FP),D
K	40(D),$0;R	a7;B	32(D),M
A	l0+8(FP),I
A	28a,H;a6:E	44(I),N;E	40(I),S;k	M,S;C(S),S;B	64(D),P;A(M)(N*1),I;A(M)(H*1),F;j	P,S;y	ab;B	56(D),M;AA$4,S;B(S)(M*1),N;B	8(S)(M*1),G;B	Ty6(SB),M;j	N,M;R	aa;B(G),H;O	H
B	m+0(FP),H
K	40(H),$0;X	a8;a7:V	D,D
A D,r0+16(FP)
Y
a8:B	32(H),F;A	28a,G;A$0,(F)(G*1);B	H,D;V	F,F;a9:T$32,80(D);A	F,D
A D,r0+16(FP)
Y
aa:B	N,D;B	M,I;B	Ty1(SB),F;O	Tsig(SB);ab:O	Tbnd(SB);ac:B	P,D;B	N,I;B	Ty1(SB),F;O	Tsig(SB);ad:O	Tbnd(SB);ae:B	W,D;B	S,I;B	Ty1(SB),F;O	Tsig(SB);af:O	Tbnd(SB);ag:B	W,D;B	S,I;B	Ty1(SB),F;O	Tsig(SB);ah:O	Tbnd(SB);ai:U	ai

TEXT ·Fn15095(SB),$40-12
L
B m+0(FP),D
A	80(D),F;A	96(D),G;A	F,I;r	G,F;K	F,$65536;AN	a0;O Hp13(SB);U	a6;a0:
B	D,m+0(FP)
E-32(I),F;A	F,80(D);B D,(c);O ·gcasmFwdFn15344(SB)
B	m+0(FP),D
K	40(D),$0;R	a1;B	32(D),H;k	·_consts+1072(SB),H;C(H),H;B	64(D),M;j	M,H;y	a5;B	56(D),M;AA$4,H;B(M)(H*1),N;B	8(M)(H*1),G;B	Ty8(SB),I;j	N,I;R	a4;B(G),F;A$32,I;n$-8;O	F;n$8
B	m+0(FP),F
K	40(F),$0;X	a2;a1:V	D,D
A D,r0+8(FP)
Y
a2:J	D,D;X	a3;B	32(F),G;E	28(D),I;A$0,(G)(I*1);A	D,I;A$1,(G)(I*1);E	4(D),I;B$0,(G)(I*1);E	12(D),I;B$0,(G)(I*1);E	20(D),I;A$0,(G)(I*1);B	·_consts+1080(SB),I;A(G)(I*1),I;B	·_consts+1088(SB),H;A(H)(G*1),M;V	I,M;A	M,N;z$9,M;E	24(D),S;AZ$-957401248,I,P;AZ$-1640531525,I,W;s$27,W;AM	W,P;E(P)(P*4),P;A	N,W;Am$13,N;Am$26,I;V	I,M;V	W,M;A	N,(G)(H*1);B	·_consts+1080(SB),I;A	M,(G)(I*1);A	P,(G)(S*1);a3:T$32,80(F)
A D,r0+8(FP)
Y
a4:B	N,D;B	Ty1(SB),F;O	Tsig(SB);a5:O	Tbnd(SB);a6:U	a6

TEXT ·Fn1519(SB),$80-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
A	80(D),G;A	G,68a;E-32(G),N;B	32(D),S;A	N,80(D);J	F,F;R	a0;E	16(I),G;A(G)(S*1),G;T$4,G;A(G)(S*1),G;A	N,H;A	G,(S)(H*1);V	I,I;A$9202082,F;A	N,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;R	a4;B	G,D;A	68a,H;V	F,F;U	a6;a0:
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
E-24(G),I;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn1668(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;B	32(D),G;A	68a,I;E-16(I),H;A(H)(G*1),H;J	H,H;X	a3;K	H,$1;R	a2;E-24(I),H;A(H)(G*1),F;T$-8,I
A	l0+8(FP),M
B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn1518(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;B	32(D),G;A	68a,H;E-4(H),N;A(N)(G*1),I;J	I,I;R	a1
A	l3+20(FP),F
E	8(F),I;A$1,(G)(I*1);U	a6;a1:T$-8,H;A(H)(G*1),M
A	l3+20(FP),F
B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn1735(SB)
B	m+0(FP),G
K	40(G),$0;R	a4;B	G,D;A	68a,H
A	l3+20(FP),F
U	a6;a2:
A	l0+8(FP),H
T$-16,H;A	H,H;A(H)(G*1),H;E-24(I),N;B(G)(N*1),F;A	H,I
A	l3+20(FP),M
B D,(c);A I,8a;B F,16a;A M,24a;O ·gcasmFwdFn1673(SB)
B	m+0(FP),G
K	40(G),$0;R	a4;B	G,D;A	68a,H
A	l3+20(FP),F
U	a6;a3:
A	l0+8(FP),H
T$16,H;A(H)(G*1),H;T$4,H;A(H)(G*1),I
A	l1+12(FP),F
A	l2+16(FP),M
B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13877(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:V	D,D
A D,r0+24(FP)
Y
a5:B	G,D;A	68a,H;V	F,F;a6:A	H,80(D);A	F,D
A D,r0+24(FP)
Y

TEXT ·Fn1523(SB),$80-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	80(D),M;A	M,56a;E-16(M),H;A	H,80(D);E-4(M),N;A	N,68a;A$9370927,(G)(N*1);E-8(M),N;A	N,64a;A$5,(G)(N*1);E	28(I),N;A(N)(G*1),I;A	H,N;E-4(M),S;A	S,(G)(N*1);E-12(M),N;E-8(M),S;A	S,(G)(N*1);A$8686705,F;A	H,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a5;K	D,$-1;X	a6;B	32(G),H;A	64a,N;A(N)(H*1),M;A	68a,N;A(N)(H*1),F;J	M,M;R	a0;V	H,H;U	a2;a0:B	G,D;A$21380656,I;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn3787(SB);C 24a,D;J	D,D;R	a1
B	m+0(FP),G
A	68a,N;V	H,H;U	a2;a1:
B	m+0(FP),G
B	32(G),H;E	4(D),N;A(N)(H*1),H;A	68a,N;a2:J	H,H;R	a3;B	G,D;A$1,I;A$8856353,F;V	M,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11511(SB)
B	m+0(FP),G
K	40(G),$0;R	a5;U	a6;a3:B	G,D;B D,(c);O ·gcasmFwdFn1792(SB);C 8a,D
B	m+0(FP),F
K	40(F),$0;R	a5;J	D,D;X	a4;A	D,60a;B	32(F),G;A	68a,H;A(H)(G*1),I;B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn15578(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a5;B	32(F),G;A	60a,M;E	60(M),H;A	D,(G)(H*1);B	·_consts+64(SB),H;A(H)(G*1),G;B	F,D
A	l1+12(FP),I
A	G,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn1769(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a5;B	32(G),F;E	4(D),I;A	I,68a;A(I)(F*1),I;E	16(I),H;A$10420576,(F)(H*1);T$24,I;v$2,(F)(I*1);B	G,D;B D,(c);O ·gcasmFwdFn1795(SB);C 8a,D
B	m+0(FP),F
K	40(F),$0;R	a5;B	32(F),G;A	68a,I;A(I)(G*1),I;T$12,I;A	D,(G)(I*1);B	F,G;U	a6;a4:B	F,D;A$11,I;A$1,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn1428(SB)
B	m+0(FP),G
K	40(G),$0;X	a6;a5:
Y
a6:A	56a,D;A	D,80(G)
Y

TEXT ·Fn15389(SB),$72-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),H;k	·_consts+1072(SB),H;C(H),H;B	64(D),M;j	M,H;y	aa;B	56(D),M;AA$4,H;B(H)(M*1),N;B	8(H)(M*1),G;B	Ty8(SB),H;j	N,H;R	a9
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
B(G),F;A$60,I;n$-24;O	F;n$24
B	m+0(FP),F
K	40(F),$0;R	a3;J	D,D;X	a5;A	D,52a;B	32(F),H;E	8(D),M;B$0,(H)(M*1);A	D,N;B$0,(H)(N*1);E	56(D),N;A$0,(H)(N*1);E	48(D),N;B$0,(H)(N*1);E	40(D),N;B$0,(H)(N*1);E	32(D),S;A	S,60a;B$0,(H)(S*1);E	24(D),P;B$0,(H)(P*1);E	16(D),P;B$0,(H)(P*1);A$24056031,(H)(M*1);E	4(D),M;A$8,(H)(M*1)
A	l1+12(FP),I
J	I,I;X	a0;A	N,56a;B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn15578(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a3;B	32(F),H;A	56a,M;A	D,(H)(M*1);J	D,D;X	a2;A	52a,D;A	60a,S;a0:B	·_consts+1096(SB),M;A(H)(M*1),M;J	M,M;X	a1;B	·_consts+1104(SB),M;A(H)(M*1),M;J	M,M;X	a1;B	64(F),H;C	M,M;j	H,M;y	a8;B	56(F),H;AA$4,M;B(M)(H*1),N;B	8(M)(H*1),G;B	Ty2(SB),I;j	N,I;R	a7;B(G),H;A	D,I;B	F,D;n$-24;O	H;n$24
B	m+0(FP),F
K	40(F),$0;R	a3;B	32(F),H;A	52a,D;A	60a,S;a1:
A	l0+8(FP),F
A	F,(H)(S*1);U	a6;a2:B	F,D;A	52a,I;B D,(c);A I,8a;O ·gcasmFwdFn15359(SB)
B	m+0(FP),F
K	40(F),$0;X	a4;a3:V	D,D
A D,r0+16(FP)
Y
a4:V	D,D
A D,r0+16(FP)
Y
a5:V	D,D;a6:
A D,r0+16(FP)
Y
a7:B	N,D;B	Ty1(SB),F;O	Tsig(SB);a8:O	Tbnd(SB);a9:B	N,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);aa:O	Tbnd(SB);AP	D,D

TEXT ·Fn15424(SB),$72-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
A	80(D),G;A	96(D),H;A	G,N;r	H,G;B	32(D),H;K	G,$65536;AS	a7;E-32(N),G;A	G,80(D);J	I,I;X	a6;J	F,F;X	a5;E	4(I),G;A(G)(H*1),G;K	G,$7;AT	a4;C	G,G;A	F,M;B	G,F;A$1,N;z	F,N;J$166,N;X	a3
B	D,m+0(FP)
A	I,l0+8(FP)
E	32(I),G;A(G)(H*1),G;J	G,G;X	a0;T$80,G;A(G)(H*1),G;J	G,G;R	a1;a0:A	M,I;B D,(c);A I,8a;O ·gcasmFwdFn15578(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	aa;B	32(F),H;A$1,G;V	I,I;U	a2;a1:A	G,60a;A	G,I;A	M,F;A$-1,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn15102(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	aa;B	32(G),H;B	G,F;V	G,G;A	60a,I;a2:J	D,D;X	a9
A	l0+8(FP),M
T$8,M;A(H)(M*1),N;A	D,(H)(M*1);J	N,N;X	a9;J	G,G;X	af;U	ab;a3:B	D,F;U	a9;a4:B	D,F;U	a9;a5:B	D,F;U	a9;a6:B	D,F;U	a9;a7:O Hp13(SB);a8:AP	D,D;U	a8;a9:T$32,80(F)
Y
aa:
Y
ab:B	·_consts+1112(SB),M;k	M,H;C(H),H;B	64(F),M;j	M,H;y	ad;B	56(F),M;AA$4,H;B(M)(H*1),D;B	8(M)(H*1),G;B	Ty2(SB),I;j	D,I;R	ac;B(G),H;B	F,D;A	N,I;n$-32;O	H;n$32
B	m+0(FP),F
K	40(F),$0;R	aa;U	a9;ac:B	Ty1(SB),F;O	Tsig(SB);ad:O	Tbnd(SB);ae:A	M,I;af:J	I,I;X	ah;E	16(I),M;A(H)(M*1),M;J	M,M;R	ak;ag:E	20(I),M;A(H)(M*1),M;J	M,M;R	ae;U	aj;ah:A$-1,D;ai:J	D,D;R	a9;U	ab;aj:V	D,D;U	ai;ak:E	20(M),S;K	N,S;AH	al;E	4(M),S;A(H)(S*1),S;K	S,N;AD	am;al:A	M,M;A(H)(M*1),M;J	M,M;R	ak;U	ag;am:A$1,D;U	ai

TEXT ·Fn15570(SB),$80-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(D),G;E-16(G),H;B	32(D),N;A	H,80(D);J	F,F;AN	a0;V	F,F;U	ab;a0:J	I,I;R	a1;A$-1,F;U	ab;a1:E	28(I),H;A(H)(N*1),S;J	S,S;X	a2;A$-1,F;U	ab;a2:
B	D,m+0(FP)
A	F,l1+12(FP)
A	G,60a;A	H,68a;E	12(I),S;A(S)(N*1),S;J	S,S;X	a6
A	I,l0+8(FP)
E	20(I),S;A(S)(N*1),N;J	N,N;R	a3
A	M,l2+16(FP)
A	S,64a;A$50,I;B D,(c);A I,8a;O ·gcasmFwdFn15070(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a7;B	32(F),G;A	64a,H;A	D,(G)(H*1);J	D,D;X	aa
A	l1+12(FP),F
A	l2+16(FP),M
A	D,N
B	m+0(FP),D
a3:A	N,I;A	F,G;A	M,F;A	G,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn15083(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a7;B	32(G),H;J	D,D;X	a4;B	G,F;B	H,G;U	aa;a4:A	60a,F;E-4(F),N;A	N,68a;A$-1,(H)(N*1);T$-4,F;B	G,D
A	l0+8(FP),I
V	M,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn15126(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a7;J	D,D;X	a5;B	G,D;A	60a,G;A$-1,F;U	ab;a5:B	32(G),I;A	68a,H;A(H)(I*1),F;K	F,$2147483647;A$2147483647,I;Au	I,F;B	G,D;A	60a,G;U	ab;a6:E	16(I),G;A(G)(N*1),I;A	F,G;A	M,F;A	G,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn15083(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;X	a8;a7:V	D,D
A D,r0+24(FP)
Y
a8:J	D,D;R	a9;B	G,D;A	60a,G
A	l1+12(FP),F
U	ab;a9:B	32(G),H;B	G,F;B	H,G;aa:A	68a,I;A$2,(G)(I*1);B	F,D;A	60a,G;A$-1,F;ab:A	G,80(D);A	F,D
A D,r0+24(FP)
Y

TEXT ·Fn15609(SB),$88-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
A	80(D),S;A	S,68a;E-16(S),G;B	32(D),P;A	G,80(D);J	F,F;A$0,H;u	I,H;J	H,H;X	a4
A	I,l0+8(FP)
E	16(F),G;A	G,76a;E	12(I),H;A(P)(H*1),M;A(G)(P*1),N;J	M,M;X	a0;A	H,72a;A	N,I;A$9361075,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn15573(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a6;B	32(D),G;A	76a,H;A(H)(G*1),I;A	72a,H;A(H)(G*1),F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn15573(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a6;B	32(D),G;A	76a,H;A(H)(G*1),I;A$9359020,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn15573(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a6;B	32(D),G;U	a1;a0:A	N,I;A$9358418,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn15573(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a6;B	32(D),G;a1:
A	l0+8(FP),H
T$8,H;A(H)(G*1),F;A	76a,H;A(G)(H*1),I;J	F,F;X	a2;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn15574(SB)
B	m+0(FP),G
K	40(G),$0;R	a6;U	a3;a2:A$9599013,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn15573(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a6;a3:A$1,D;U	a5;a4:A	G,W;A$0,(P)(W*1);A	F,I;V	F,F;A$115,M;A	F,H;A$9726295,N;A	G,S;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;A S,28a;O ·gcasmFwdFn15604(SB)
B	m+0(FP),G
K	40(G),$0;R	a6;V	D,D;a5:A	68a,F;A	F,80(G)
A D,r0+16(FP)
Y
a6:V	D,D
A D,r0+16(FP)
Y

TEXT ·Fn15669(SB),$96-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	80(D),M;E-16(M),H;A	H,80(D);E	8(I),H;A(H)(G*1),H;E	12(H),N;A(N)(G*1),S;J	S,S;X	a0;A$-1,F;U	a7;a0:E	20(H),S;A(S)(G*1),G;J	G,G;X	a1;A$-1,F;U	a7;a1:
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,68a;A	H,72a;A	N,84a;A	S,80a;T$-4,M;A	F,I;A$1,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn15123(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a5;J	D,D;R	a4;B	32(G),H;A	68a,M;E-4(M),N;A(N)(H*1),S;J	S,S;X	a2;A	N,76a;B	G,D;A$4000,I;B D,(c);A I,8a;O ·gcasmFwdFn15070(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a5;B	32(F),G;J	D,D;X	a3;A	76a,M;A(G)(M*1),M;A	84a,N;A	M,(G)(N*1);A	72a,I;E	16(I),M;A(M)(G*1),N;A	80a,S;A	N,(G)(S*1);A	D,(G)(M*1);B	G,H;B	F,G;a2:
A	l0+8(FP),M
A	M,M
A	l1+12(FP),N
A	N,(H)(M*1);B	G,D;A	72a,I;A$1,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn15127(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a5;B	G,D;A	68a,M;V	F,F;U	a7;a3:A	76a,H;A(G)(H*1),I;B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn15129(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;B	32(D),G;A	72a,S;T$28,S;A$2,(G)(S*1);V	I,I;A	I,F;A	F,M;A$7,H;A	F,N;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn15147(SB)
B	m+0(FP),G
K	40(G),$0;R	a5;B	G,D;A	68a,M;A$-1,F;U	a7;a4:A	72a,I;A	D,F
A	l1+12(FP),M
B	G,D;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn15665(SB)
B	m+0(FP),G
K	40(G),$0;X	a6;a5:V	D,D
A D,r0+16(FP)
Y
a6:B	G,D;A	68a,M;A$-1,F;a7:A	M,80(D);A	F,D
A D,r0+16(FP)
Y

TEXT ·Fn15792(SB),$72-12
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),H;E	4(I),M;A(M)(H*1),M;J	M,M;X	a0;B	·_consts+1112(SB),N;k	N,H;C(H),H;B	64(D),N;j	N,H;y	ag;B	56(D),N;AA$4,H;B(H)(N*1),S;B	8(H)(N*1),G;B	Ty2(SB),H;j	S,H;R	af;B(G),F;A	M,I;n$-16;O	F;n$16
B	m+0(FP),D
K	40(D),$0;R	a4;B	32(D),H
A	l0+8(FP),I
a0:E	8(I),M;A(M)(H*1),M;J	M,M;X	a1;A	M,I;B D,(c);A I,8a;O ·gcasmFwdFn15366(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;B	32(D),H
A	l0+8(FP),I
a1:E	16(I),M;A(M)(H*1),M;J	M,M;X	a3;A	M,52a;E	8(M),N;A(N)(H*1),N;J	N,N;X	a2;A	N,I;B D,(c);A I,8a;O ·gcasmFwdFn15366(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;B	32(D),H
A	l0+8(FP),I
A	52a,M;a2:E	36(M),N;A(N)(H*1),S;J	S,S;X	a7;E	32(M),P;A(P)(H*1),W;J	W,W;AR	aa;A	N,60a;A	P,56a;V	F,F;V	G,G;U	ae;a3:k	·_consts+1112(SB),H;C(H),H;B	64(D),M;j	M,H;y	a6;B	56(D),M;AA$4,H;B(H)(M*1),N;B	8(H)(M*1),G;B	Ty2(SB),H;j	N,H;R	a5;B(G),F;n$-16;O	F;n$16
B	m+0(FP),F
K	40(F),$0;R	a4
Y
a4:
Y
a5:B	N,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a6:O	Tbnd(SB);a7:k	·_consts+1112(SB),H;C(H),H;B	64(D),N;j	N,H;y	a9;B	56(D),N;AA$4,H;B(H)(N*1),S;B	8(H)(N*1),G;B	Ty2(SB),H;j	S,H;R	a8;B(G),F;A	M,I;n$-16;O	F;n$16
B	m+0(FP),D
K	40(D),$0;R	a4;B	32(D),H
A	l0+8(FP),I
U	a3;a8:B	S,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a9:O	Tbnd(SB);aa:k	·_consts+1112(SB),H;C(H),H;B	64(D),N;j	N,H;y	ac;B	56(D),N;AA$4,H;B(H)(N*1),P;B	8(H)(N*1),G;B	Ty2(SB),H;j	P,H;R	ab;B(G),F;A	S,I;n$-16;O	F;n$16
B	m+0(FP),D
K	40(D),$0;R	a4;B	32(D),H
A	l0+8(FP),I
A	52a,M;U	a7;ab:B	P,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);ac:O	Tbnd(SB);ad:A	48a,F;T$4,F;A	60a,N;A	M,G;ae:A	F,48a;A	G,44a;A(H)(N*1),G;T	G,F;A	F,F;A(F)(H*1),I;B D,(c);A I,8a;O ·gcasmFwdFn15793(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;B	32(D),H;A	44a,M;t	M;A	56a,N;A(N)(H*1),S;K	S,M;AO	ad;A	60a,N;A(N)(H*1),S
A	l0+8(FP),I
A	52a,M;U	aa;af:B	S,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);ag:O	Tbnd(SB);AP	D,D

TEXT ·Fn15802(SB),$72-44
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),P
A	80(D),G;A	96(D),H;A	G,N;r	H,G;K	G,$65536;AS	a2;E-32(N),G;B	32(D),H;A	G,80(D);K	F,$8850815;R	a0;A$1,G;U	a7;a0:J	F,F;R	a1;V	G,G;U	a7;a1:A	F,G;A$8850815,I;U	a5;a2:O Hp13(SB);a3:AP	D,D;U	a3;a4:t	F;t	I;a5:A	F,N;Q(N)(H*1),N;A	I,P;Q(P)(H*1),P;K	P,N;R	a6;J	N,N;R	a4;A	G,F;A$1,G;U	a7;a6:A	G,F;V	G,G;a7:J	G,G;X	aa;K	S,M;X	a9;J	M,M;X	a8;J	S,S;R	b8;V	F,F;U	al;a8:V	F,F;U	al;a9:A$1,F;U	al;aa:K	F,$8763907;R	ab;A$1,F;U	ag;ab:J	F,F;R	ac;V	F,F;U	ag;ac:A$8763907,G;U	ae;ad:t	F;t	G;ae:A	F,N;Q(N)(H*1),N;A	G,P;Q(P)(H*1),P;K	P,N;R	af;J	N,N;R	ad;A$1,F;U	ag;af:V	F,F;ag:J	F,F;X	ak;K	S,M;X	aj;J	M,M;X	ai;J	S,S;X	ah;A	M,F;A	S,G;U	b5;ah:V	F,F;U	am;ai:V	F,F;U	am;aj:A$1,F;U	am;ak:A$-1,F;al:T$32,80(D);A	F,D
A D,r0+40(FP)
Y
am:J	F,F;X	an;A$1,F;U	al;an:
B	D,m+0(FP)
A	S,l5+28(FP)
V	I,I;A	M,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn15803(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	as;A	D,52a;B	G,D;V	I,I
A	l5+28(FP),F
B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn15803(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	as;B	32(G),H;A	52a,I;J	I,I;X	aq;J	D,D;X	ap;K	D,I;X	ao;A	I,F;A	D,M;U	b2;ao:A$1,F;U	b0;ap:J	I,I;aq:R	ar;A$-1,F;U	au;ar:A$-1,F;U	at;as:V	D,D
A D,r0+40(FP)
Y
at:B	·_consts+1112(SB),M;k	M,H;C(H),H;B	64(G),M;j	M,H;y	az;B	56(G),M;AA$4,H;B(M)(H*1),N;B	8(M)(H*1),H;B	Ty2(SB),M;j	N,M;R	ay;A	D,48a;A	F,60a;B(H),F;B	G,D;B	H,G;n$-24;O	F;n$24
B	m+0(FP),D
K	40(D),$0;R	as;B	32(D),H;A	48a,D
B	m+0(FP),G
A	60a,F;au:J	D,D;X	av;k	·_consts+1112(SB),H;C(H),H;B	64(G),M;j	M,H;y	ax;B	56(G),M;AA$4,H;B(M)(H*1),N;B	8(M)(H*1),H;B	Ty2(SB),I;j	N,I;R	aw;A	F,56a;B(H),F;A	D,I;B	G,D;B	H,G;n$-24;O	F;n$24
B	m+0(FP),F
K	40(F),$0;R	as;B	F,G;A	56a,F;av:B	G,D;U	al;aw:B	N,D;B	Ty1(SB),F;O	Tsig(SB);ax:O	Tbnd(SB);ay:B	N,D;B	M,I;B	Ty1(SB),F;O	Tsig(SB);az:O	Tbnd(SB);b0:J	F,F;AU	DIB;Q	DIB,F;U	at;b1:t	I;t	D;b2:A	I,N;Q(N)(H*1),N;A	D,S;Q(S)(H*1),S;K	S,N;R	b3;J	N,N;R	b1;A	M,D;A	F,I;A$1,F;U	b0;b3:A	M,D;A	F,I;V	F,F;U	b0;b4:t	M;t	S;b5:A	M,N;Q(N)(H*1),N;A	S,P;Q(P)(H*1),P;K	P,N;R	b6;J	N,N;R	b4;A	F,M;A	G,S;A$1,F;U	am;b6:A	F,M;A	G,S;V	F,F;U	am;b7:t	M;t	S;b8:A	M,F;Q(F)(H*1),F;A	S,G;Q(G)(H*1),G;K	G,F;R	b9;J	F,F;R	b7;A$1,F;U	al;b9:V	F,F;U	al

TEXT ·Fn15887(SB),$64-12
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),H;E	12(I),M;A(M)(H*1),M;J	M,M;X	a1;A	M,N;A(N)(H*1),N;J	N,N;X	a0;B	·_consts+1112(SB),S;k	S,H;C(H),H;B	64(D),S;j	S,H;y	al;B	56(D),S;AA$4,H;B(H)(S*1),P;B	8(H)(S*1),G;B	Ty2(SB),H;j	P,H;R	ak;A	M,52a;B(G),F;A	N,I;n$-16;O	F;n$16
B	m+0(FP),D
K	40(D),$0;R	a7;B	32(D),H
A	l0+8(FP),I
A	52a,M;a0:k	·_consts+1112(SB),H;C(H),H;B	64(D),N;j	N,H;y	aj;B	56(D),N;AA$4,H;B(H)(N*1),S;B	8(H)(N*1),G;B	Ty2(SB),H;j	S,H;R	ai;B(G),F;A	M,I;n$-16;O	F;n$16
B	m+0(FP),D
K	40(D),$0;R	a7;B	32(D),H
A	l0+8(FP),I
a1:E	20(I),M;A(M)(H*1),M;J	M,M;X	a3;A	M,N;A(H)(N*1),N;J	N,N;X	a2;B	·_consts+1112(SB),S;k	S,H;C(H),H;B	64(D),S;j	S,H;y	ah;B	56(D),S;AA$4,H;B(H)(S*1),P;B	8(H)(S*1),G;B	Ty2(SB),H;j	P,H;R	ag;A	M,48a;B(G),F;A	N,I;n$-16;O	F;n$16
B	m+0(FP),D
K	40(D),$0;R	a7;B	32(D),H
A	l0+8(FP),I
A	48a,M;a2:k	·_consts+1112(SB),H;C(H),H;B	64(D),N;j	N,H;y	af;B	56(D),N;AA$4,H;B(H)(N*1),S;B	8(H)(N*1),G;B	Ty2(SB),H;j	S,H;R	ae;B(G),F;A	M,I;n$-16;O	F;n$16
B	m+0(FP),D
K	40(D),$0;R	a7;B	32(D),H
A	l0+8(FP),I
a3:E	24(I),M;A(M)(H*1),M;J	M,M;X	a4;A	M,I;A$10420,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn15165(SB)
B	m+0(FP),D
K	40(D),$0;R	a7;B	32(D),H
A	l0+8(FP),I
a4:E	28(I),M;A(M)(H*1),M;J	M,M;R	ab;a5:E	8(I),M;A(M)(H*1),M;J	M,M;X	a6;A	M,I;B D,(c);A I,8a;O ·gcasmFwdFn15097(SB)
B	m+0(FP),D
K	40(D),$0;R	a7;B	32(D),H
A	l0+8(FP),I
a6:k	·_consts+1112(SB),H;C(H),H;B	64(D),M;j	M,H;y	a9;B	56(D),M;AA$4,H;B(H)(M*1),N;B	8(H)(M*1),G;B	Ty2(SB),H;j	N,H;R	a8;B(G),F;n$-16;O	F;n$16
B	m+0(FP),F
K	40(F),$0;R	a7
Y
a7:
Y
a8:B	N,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a9:O	Tbnd(SB);aa:
A	l0+8(FP),I
ab:A	M,N;A(H)(N*1),N;B	·_consts+1112(SB),S;k	S,H;C(H),H;B	64(D),S;j	S,H;y	ad;B	56(D),S;AA$4,H;B(H)(S*1),P;B	8(H)(S*1),G;B	Ty2(SB),H;j	P,H;R	ac;A	N,44a;B(G),F;A	M,I;n$-16;O	F;n$16
B	m+0(FP),D
K	40(D),$0;R	a7;B	32(D),H;A	44a,M;J	M,M;R	aa
A	l0+8(FP),I
U	a5;ac:B	P,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);ad:O	Tbnd(SB);ae:B	S,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);af:O	Tbnd(SB);ag:B	P,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);ah:O	Tbnd(SB);ai:B	S,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);aj:O	Tbnd(SB);ak:B	P,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);al:O	Tbnd(SB);AP	D,D

TEXT ·Fn16027(SB),$64-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(D),G;A	F,N;A(N)(G*1),N;K	N,$1;R	a0;E	88(F),N;A(N)(G*1),N;K	N,$45;X	a1;U	a2;a0:K	N,$4;X	a2;a1:K	M,F;R	a5;V	D,D;U	a3;a2:
B	D,m+0(FP)
B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn16021(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;X	a3;V	D,D
A D,r0+24(FP)
Y
a3:
A D,r0+24(FP)
Y
a4:A	N,F;a5:K	H,$2;AH	a6;E	48(F),N;Q(G)(N*1),N;AE$1,N;AH	ad;a6:AE$0,H;AD	a7;E	48(F),N;Q(G)(N*1),N;AE$2,N;AH	ac;a7:E	64(F),N;A(N)(G*1),N;K	M,N;X	ab;A	N,S;A(S)(G*1),S;K	S,$1;X	a9;K	S,$5;R	a8;A	N,F;U	a5;a8:E	88(N),S;A(G)(S*1),S;K	S,$45;X	a4;A	N,F;U	a2;a9:E	88(N),S;A(G)(S*1),G;K	G,$45;X	aa;A	N,F;U	a2;aa:A$1,D
A D,r0+24(FP)
Y
ab:V	D,D;U	a3;ac:A$1,D
A D,r0+24(FP)
Y
ad:A$1,D
A D,r0+24(FP)
Y

TEXT ·Fn16047(SB),$72-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(D),H;A	96(D),M;A	H,N;r	M,H;K	H,$65536;AN	a0;O Hp13(SB);U	aa;a0:B	32(D),H;E-32(N),M;A	M,80(D);k	·_consts+1072(SB),H;C(H),H;B	64(D),M;j	M,H;y	a9;B	56(D),M;AA$4,H;B(M)(H*1),N;B	8(M)(H*1),G;B	Ty8(SB),H;j	N,H;R	a8
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
B(G),F;A$12,I;n$-32;O	F;n$32
B	m+0(FP),F
K	40(F),$0;R	a3;B	32(F),G;J	D,D;R	a4
A	l1+12(FP),S
J	S,S;X	a1;E	52(S),P;A$2,(G)(P*1);E	56(S),P;t(G)(P*1);E	16(S),P;E	8(S),W;T$4,S;A(P)(G*1),P;A(W)(G*1),W;A(S)(G*1),G;U	a2;a1:V	P,P;V	W,W;V	G,G;a2:B	F,D;A	P,I;A	W,F;A	G,M;A$17,H;V	N,N;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn15147(SB)
B	m+0(FP),G
K	40(G),$0;X	a7;a3:
Y
a4:
A	l1+12(FP),I
E	112(I),H;A(H)(G*1),M;A	D,N;A	M,(G)(N*1);E	4(D),M
A	l0+8(FP),N
A	N,(G)(M*1);E	8(D),M;A$-1,(G)(M*1);A	D,(G)(H*1);E	184(I),D;A(D)(G*1),I;J	I,I;X	a5;B	F,G;U	a7;a5:A	N,I;A(I)(G*1),I;K	I,$24;X	a6;B	F,G;U	a7;a6:A$1,(G)(D*1);B	F,G;a7:T$32,80(G)
Y
a8:B	N,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a9:O	Tbnd(SB);aa:AP	D,D;U	aa

TEXT ·Fn16058(SB),$40-12
L
B m+0(FP),D
C l0+8(FP),I
A	80(D),H;A	96(D),M;A	H,N;r	M,H;B	32(D),M;K	H,$65536;AN	a0;O Hp13(SB);U	ag;a0:E-32(N),H;A	H,80(D);J	I,I;X	a1
B	D,m+0(FP)
U	a3;a1:T$32,80(D)
Y
a2:B	32(D),M;A	H,I;a3:A	I,28a;A	I,H;A(H)(M*1),H;E-1(H),N;K	N,$20;AO	a4;K	N,$2;y	a7;E-16(H),N;K	N,$4;y	a7;K	H,$21;X	a5;U	a8;a4:K	N,$27;AO	a6;K	N,$26;AR	a7;K	H,$28;R	a8;a5:E	12(I),H;A(H)(M*1),H;J	H,H;X	a7;B	·_consts+1112(SB),N;k	N,M;C(M),M;B	64(D),N;j	N,M;y	af;B	56(D),N;AA$4,M;B(M)(N*1),S;B	8(M)(N*1),G;B	Ty2(SB),M;j	S,M;R	ae;B(G),F;A	H,I;O	F
B	m+0(FP),D
K	40(D),$0;R	a9;B	32(D),M;A	28a,I;U	a7;a6:K	N,$43;AR	a7;K	H,$46;R	a8;a7:E	8(I),H;A(H)(M*1),H;J	H,H;X	a8;B	·_consts+1112(SB),N;k	N,M;C(M),M;B	64(D),N;j	N,M;y	ad;B	56(D),N;AA$4,M;B(M)(N*1),S;B	8(M)(N*1),G;B	Ty2(SB),M;j	S,M;R	ac;B(G),F;A	H,I;O	F
B	m+0(FP),D
K	40(D),$0;R	a9;B	32(D),M;A	28a,I;a8:E	4(I),H;B	·_consts+1112(SB),N;k	M,N;C(N),N;B	64(D),S;A(H)(M*1),H;j	S,N;y	ab;B	56(D),M;AA$4,N;B(N)(M*1),S;B	8(N)(M*1),G;B	Ty2(SB),M;j	S,M;R	aa;A	H,28a;B(G),F;O	F
B	m+0(FP),D
K	40(D),$0;R	a9;A	28a,H;J	H,H;R	a2;U	a1;a9:
Y
aa:B	S,D;B	M,I;B	Ty1(SB),F;O	Tsig(SB);ab:O	Tbnd(SB);ac:B	S,D;B	M,I;B	Ty1(SB),F;O	Tsig(SB);ad:O	Tbnd(SB);ae:B	S,D;B	M,I;B	Ty1(SB),F;O	Tsig(SB);af:O	Tbnd(SB);ag:U	ag

TEXT ·Fn1607(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;J	I,I;R	a0;V	H,H;U	a2;a0:A	I,H;A(H)(G*1),H;J	H,H;R	a1;V	H,H;U	a2;a1:A	H,H;A(H)(G*1),H;a2:
B	D,m+0(FP)
J	H,H;X	a7;E	4(H),M;A(M)(G*1),M;K	M,$18;y	a3;A	F,I;U	a4;a3:C	M,M;A	F,I;B	M,F;A$1,N;z	F,N;J$262150,N;X	a4;E	36(H),F;A(F)(G*1),F;J	F,F;X	a4;T$8,F;A(F)(G*1),F;J	F,F;R	a5;a4:E	8(I),F;A$1,(G)(F*1);V	D,D
A D,r0+16(FP)
Y
a5:A	I,60a;A	F,48a;A	F,I;B D,(c);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,D;A	D,56a;E	28(D),I;l$-8,I
B	m+0(FP),D
B D,(c);A I,8a;O ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a8;B	32(F),G;E	16(D),H;A	56a,M;A	M,(G)(H*1);E	8(D),H;B$0,(G)(H*1);A	D,H;B$94489280513,N;B	N,(G)(H*1);J	M,M;X	a6;A	D,52a;B	G,64a;E	20(D),I;B	F,D;A	48a,F;B D,(c);A I,8a;A F,12a;A M,16a;O Hp12(SB);A	52a,D;B	64a,G;A	56a,M;a6:A	60a,F;E	8(F),I;A$262,(G)(I*1);A	F,F;A	D,(G)(F*1);E(D)(M*1),F;E	20(F),F;A	F,F;v$0,(G)(F*1);V	D,D
A D,r0+16(FP)
Y
a7:A$11,I;A$1,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn1428(SB)
B	m+0(FP),G
K	40(G),$0;X	a9;a8:V	D,D
A D,r0+16(FP)
Y
a9:A$-1,D
A D,r0+16(FP)
Y

TEXT ·Fn16334(SB),$80-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
A	80(D),S;A	96(D),P;A	S,W;r	P,S;B	32(D),P;K	S,$65536;AN	a0;O Hp13(SB);U	ae;a0:E-32(W),S;A	S,80(D);J	I,I;R	a1;V	F,F;U	ab;a1:A	I,S;A(S)(P*1),W;J	W,W;X	a2;V	F,F;U	ab;a2:
B	D,m+0(FP)
B	·_consts+336(SB),W;A$0,(P)(W*1);E	320(I),W;A(W)(P*1),Z;J	Z,Z;X	a8;A(S)(P*1),Z;J	Z,Z;R	a8
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
B	S,64a;A	W,60a;T$2708,I;B D,(c);A I,8a;O ·gcasmFwdFn16669(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a9;B	32(F),S;J	D,D;X	a3;B	F,D
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),H
A	l2+16(FP),M
B	S,P;U	a8;a3:
A	l0+8(FP),I
E	2760(I),P;A(P)(S*1),P;J	P,P;X	a4;B	F,D
A	l1+12(FP),F
A	l3+20(FP),H
A	l2+16(FP),M
B	S,P;U	a8;a4:B	64a,P;A(P)(S*1),P;J	P,P;X	a5;V	P,P;U	a6;a5:E	128(I),P;A(P)(S*1),P;a6:J	P,P;X	a7;B	F,D
A	l1+12(FP),F
A	l3+20(FP),H
A	l2+16(FP),M
B	S,P;U	a8;a7:B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn16897(SB)
B	m+0(FP),D
K	40(D),$0;R	a9;B	32(D),P;A	60a,S;A$0,(P)(S*1)
A	l0+8(FP),I
E	328(I),S;t(P)(S*1);E	324(I),S;t(P)(S*1)
A	l1+12(FP),F
A	l3+20(FP),H
A	l2+16(FP),M
a8:E	12(I),S;A(S)(P*1),S;T$76,S;k	P,S;C(S),S;B	64(D),P;j	P,S;y	ad;B	56(D),P;AA$4,S;B(P)(S*1),W;B	8(P)(S*1),G;B	Ty9(SB),S;j	W,S;R	ac;B(G),S;A	H,N;A	M,H;A	F,M;A$23,F;n$-24;O	S;n$24
B	m+0(FP),S
K	40(S),$0;X	aa;a9:V	D,D
A D,r0+24(FP)
Y
aa:A	D,F;B	S,D;ab:T$32,80(D);A	F,D
A D,r0+24(FP)
Y
ac:B	W,D;B	S,I;B	Ty1(SB),F;O	Tsig(SB);ad:O	Tbnd(SB);ae:U	ae

TEXT ·Fn16614(SB),$56-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;E	12(F),H;A(H)(G*1),H;J	H,H;X	a8;T$16,F;Q(G)(F*1),F;K	F,$14;AT	a0;E(I)(F*4),F;E	840(F),F;A	F,F;A(F)(G*1),F;U	a1;a0:V	F,F;a1:J	F,F;R	a2;V	F,F;U	ac;a2:
B	D,m+0(FP)
A	F,H;A(H)(G*1),G;A	G,44a;A	F,I;B D,(c);A I,8a;O ·gcasmFwdFn18082(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a7;J	D,D;AO	a3;V	F,F;U	ac;a3:A	44a,F;K	F,$4;X	a6;K	F,$64;X	a5;K	F,$114;X	a4;z$2,D
A D,r0+16(FP)
Y
a4:A$67,D
A D,r0+16(FP)
Y
a5:A$64,D
A D,r0+16(FP)
Y
a6:A$39,D
A D,r0+16(FP)
Y
a7:V	D,D
A D,r0+16(FP)
Y
a8:E	8(F),H;g(G)(H*1),H;K	H,$2055;R	a9;A$128,F;U	ac;a9:K	H,$2056;X	ad;T$24,F;A(F)(G*1),F;K	F,$9;AN	aa;V	F,F;U	ac;aa:E-9(F),H;E	992(I),M;A(M)(G*1),M;K	M,H;AO	ab;V	F,F;U	ac;ab:T$988,I;AZ$60,F,F;T(G)(I*1),F;T$-500,F;A(F)(G*1),F;ac:A	F,D
A D,r0+16(FP)
Y
ad:A$224,D
A D,r0+16(FP)
Y

TEXT ·Fn16720(SB),$88-44
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),P
AI	AL,(D);J	M,M;X	a0
B	D,m+0(FP)
A	I,l0+8(FP)
A	P,l6+32(FP)
B	32(D),G;U	a2;a0:A$1,D
A D,r0+40(FP)
Y
a1:B	32(G),P;E-1(H),M;A	68a,F;T$16,F;A	72a,N;T$28,N;A	76a,S;T$28,S;B	G,D;B	P,G;a2:A	F,68a;A	S,76a;A	N,72a;A	M,64a;A	F,H;Q(G)(H*1),H;E	24(S),P;A	P,P;A	H,(G)(P*1);A	S,H;A(G)(H*1),F;A	F,H;l$7,H;V$3,H;A	H,60a;E	12(S),P;A	P,P;A	H,(G)(P*1);E	8(S),H;A	H,H;A(G)(H*1),M;A	N,I;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18862(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a6;J	D,D;X	a4;B	32(G),H
A	l6+32(FP),N
A	N,N;t(H)(N*1);B	G,D;A	72a,I;A	60a,F;V	M,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18855(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a6;J	D,D;X	a3;A	64a,H;K	H,$1;R	a1;A$1,D
A D,r0+40(FP)
Y
a3:A$1548,D;U	a5;a4:A$1543,D;a5:A	D,56a;B	G,D;B D,(c);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;R	a6;A$9125522,I;A	56a,F;A$8496784,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;R	a6
A	l0+8(FP),I
A$80,F;A$786691,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn16699(SB)
B	m+0(FP),G
K	40(G),$0;R	a6;V	D,D
A D,r0+40(FP)
Y
a6:V	D,D
A D,r0+40(FP)
Y

TEXT ·Fn16749(SB),$64-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
AI	AL,(D);J	I,I;X	aa;B	32(D),G;E	2284(I),N;A(N)(G*1),N;J	N,N;X	a9;E	2392(I),N;A(N)(G*1),M;K	M,$30;y	a0;V	D,D;U	a7;a0:E(M)(M*8),N;B	·_consts+1120(SB),S;E(S)(N*4),N;A	N,N;E	2396(I),S;A(S)(G*1),S;A(G)(N*1),N;K	S,$1;R	a3;C	M,F;A$1,H;z	F,H;J$100466173,H;X	a2;E	2388(I),F;A(F)(G*1),H;K	H,$19;y	a1;V	D,D;U	a7;a1:E	1(H),M;A	M,(G)(F*1);E(I)(H*2),F;E	2348(F),F;A	F,F;AG	N,(G)(F*1);A$2,D
A D,r0+16(FP)
Y
a2:A$2,D
A D,r0+16(FP)
Y
a3:J	F,F;R	a4;V	D,D;U	a7;a4:E	2572(I),S;A(S)(G*1),G;J	G,G;R	a5;V	D,D;U	a7;a5:C	M,G;A	F,H;B	G,F;A$1,S;z	F,S;J$2047017474,S;X	a6;A$2,D;U	a7;a6:
B	D,m+0(FP)
g	N,F;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn16748(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a8;a7:
A D,r0+16(FP)
Y
a8:V	D,D
A D,r0+16(FP)
Y
a9:A$2,D
A D,r0+16(FP)
Y
aa:A$2,D
A D,r0+16(FP)
Y

TEXT ·Fn17230(SB),$72-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
A	80(D),N;A	96(D),S;A	N,P;r	S,N;K	N,$65536;AN	a0;O Hp13(SB);U	a9;a0:E-32(P),N;B	32(D),S;A	N,80(D);J	M,M;R	a1;A	H,F;A$0,(S)(F*1);A$1,F;U	a6;a1:E	4(I),N;A(S)(N*1),N;T$20,N;k	S,N;C(N),N;B	64(D),S;K	M,$2147483647;A$2147483647,P;Au	P,M;j	S,N;y	a8;B	56(D),S;AA$4,N;B(S)(N*1),P;B	8(S)(N*1),G;B	Ty10(SB),N;j	P,N;R	a7
B	D,m+0(FP)
A	I,l0+8(FP)
A	H,l3+20(FP)
B(G),H;n$-32;O	H;n$32
B	m+0(FP),H
K	40(H),$0;R	a3;B	32(H),G
A	l0+8(FP),I
E	28(I),N;l$-129,(G)(N*1);J	D,D;X	a2;A$0,F;Aa	D,F;A$1,I;Af	I,D
A	l3+20(FP),I
A	I,I;A	F,(G)(I*1);A	D,F;B	H,D;U	a6;a2:A	N,60a;B	H,D;A$2,F;V	M,M;A	M,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17205(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;X	a4;a3:V	D,D
A D,r0+24(FP)
Y
a4:B	32(G),F;J	D,D;R	a5;A	60a,I;AM$128,(F)(I*1)
A	l3+20(FP),I
A	I,I;A$0,(F)(I*1);B	G,D;V	F,F;U	a6;a5:
A	l3+20(FP),I
A	I,I;A$0,(F)(I*1);B	G,D;V	F,F;a6:T$32,80(D);A	F,D
A D,r0+24(FP)
Y
a7:B	P,D;B	N,I;B	Ty1(SB),F;O	Tsig(SB);a8:O	Tbnd(SB);a9:AP	D,D;U	a9

TEXT ·Fn17244(SB),$88-20
L
B m+0(FP),D
C l0+8(FP),I
AI	AL,(D);J	I,I;R	a0;V	D,D;U	a5;a0:B	32(D),G;E	40(I),H;A(H)(G*1),H;J	H,H;R	a1;V	D,D;U	a5;a1:
B	D,m+0(FP)
A	I,l0+8(FP)
A	H,56a;T$4,H;A	H,60a;A(H)(G*1),I;A$9124117,F;A$48,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),F;A	56a,G;E	12(G),H;A$0,(F)(H*1);A	60a,H;B$0,(F)(H*1)
A	l0+8(FP),H
T$20,H;A$0,(F)(H*1);T$36,G;A(G)(F*1),I;B D,(c);A I,8a;O ·gcasmFwdFn17193(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),G;A	56a,H;A	H,N;A(N)(G*1),S;J	S,S;X	a2;E	40(S),P;A(P)(G*1),P;A	P,W;A(G)(W*1),Z
A	l0+8(FP),d
K	Z,d;R	a2;B	N,72a;A	S,48a;A	P,52a;B	W,64a;E	4(P),H;A	H,60a;A(H)(G*1),I;A$9124117,F;A$48,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),G;B	72a,F;A$0,(G)(F*1);A	52a,F;T$12,F;A$0,(G)(F*1);A	60a,F;B$0,(G)(F*1);A	48a,F;T$20,F;A$0,(G)(F*1);B	64a,F;A$0,(G)(F*1);A	56a,H;a2:E	40(H),F;A(G)(F*1),I;B D,(c);A I,8a;O ·gcasmFwdFn19031(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;A	56a,I;A$9124117,F;A$334,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;X	a4;a3:V	D,D
A D,r0+16(FP)
Y
a4:A$1,D;a5:
A D,r0+16(FP)
Y

TEXT ·Fn17395(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
AI	AL,(D);J	F,F;X	a2;B	32(D),G;E	4(I),H;A(H)(G*1),H;J	H,H;AR	a1;A	I,I;A(I)(G*1),I;A	F,F;K	H,$1;X	a0;A	H,M;l$2147483646,M;E(I)(H*4),N;E-8(N),N;A	H,D;V	S,S;U	a6;a0:V	D,D;U	a3;a1:V	D,D
A D,r0+16(FP)
Y
a2:A$-1,D
A D,r0+16(FP)
Y
a3:E(I)(H*4),I;E-4(I),I;A	I,I;A(I)(G*1),G;AA$32,D;ORQ	G,D;V	G,G;DIVQ	F;a4:B	G,D
A D,r0+16(FP)
Y
a5:T$-2,M;T$-8,N;A	W,D;B	G,P;B	S,G;B	P,S;a6:A	N,P;A(P)(G*1),P;E	4(N),W;A	W,W;A(W)(G*1),W;AA$32,S;ORQ	W,S;T$-2,H;A	D,W;B	S,D;B	G,S;V	G,G;DIVQ	F;AA$32,G;ORQ	P,G;B	G,D;V	G,G;DIVQ	F;K	M,$2;R	a5;AE$0,W;AD	a4;B	G,D;B	S,G;U	a3

TEXT ·Fn17530(SB),$56-20
L
B m+0(FP),D
C l0+8(FP),I
A	I,F;k	32(D),F;A(F),I;B D,(c);A I,8a;O ·gcasmFwdFn19065(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a5;B	32(F),G;K	D,$204;AO	a3;E-22(D),I;K	I,$1;AO	a1;K	D,$22;X	a0;K	D,$23;R	a4
A	l0+8(FP),F
T$4,F;A(G)(F*1),F;T$12,F;A(G)(F*1),D
A D,r0+16(FP)
Y
a0:
A	l0+8(FP),F
T$4,F;A(G)(F*1),F;T$8,F;A(G)(F*1),D
A D,r0+16(FP)
Y
a1:K	D,$25;X	a2;K	D,$26;R	a4
A	l0+8(FP),F
T$4,F;A(G)(F*1),F;T$4,F;A(F)(G*1),D
A D,r0+16(FP)
Y
a2:
A	l0+8(FP),F
T$4,F;A(G)(F*1),F;T$8,F;A(G)(F*1),D
A D,r0+16(FP)
Y
a3:K	D,$205;X	a9;K	D,$786;X	a8;K	D,$1059;X	a7;a4:B	F,D;B D,(c);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;A$9133598,I;A$337,F;A$8915835,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;A$46,I;A$152,F;V	M,M;A	M,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;X	a6;a5:V	D,D
A D,r0+16(FP)
Y
a6:V	D,D
A D,r0+16(FP)
Y
a7:
A	l0+8(FP),F
T$4,F;A(G)(F*1),F;T$12,F;A(G)(F*1),D
A D,r0+16(FP)
Y
a8:
A	l0+8(FP),F
T$4,F;A(G)(F*1),F;T$12,F;A(G)(F*1),D
A D,r0+16(FP)
Y
a9:
A	l0+8(FP),F
T$4,F;A(G)(F*1),F;T$20,F;A(F)(G*1),D
A D,r0+16(FP)
Y

TEXT ·Fn17591(SB),$64-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
AI	AL,(D);J	I,I;X	a4;J	F,F;X	a3;B	32(D),G;A	80(D),H;E-16(H),M;A	M,80(D);E-12(H),M;A	F,(G)(M*1);E-8(H),M;A$0,(G)(M*1);E	8(I),M;A(M)(G*1),I;J	I,I;R	a0;V	F,F;U	a2;a0:A	H,52a;E-12(H),F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn18716(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a5;J	D,D;R	a1;B	G,D;A	52a,H;V	F,F;U	a2;a1:B	32(G),F;E	8(D),I;A(I)(F*1),F;B	G,D;A	52a,H;a2:A	H,80(D);A	F,D
A D,r0+16(FP)
Y
a3:B D,(c);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;A$9134044,I;A$294,F;A$8722612,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;A$14,I;A$107,F;V	M,M;A	M,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;R	a5;V	D,D
A D,r0+16(FP)
Y
a4:B D,(c);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;A$9134044,I;A$289,F;A$8722612,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;A$14,I;A$105,F;V	M,M;A	M,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;X	a6;a5:V	D,D
A D,r0+16(FP)
Y
a6:V	D,D
A D,r0+16(FP)
Y

TEXT ·Fn17749(SB),$72-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
AI	AL,(D);J	M,M;AS	a3
A	I,l0+8(FP)
B	32(D),G;E	16(I),H;A(G)(H*1),G;J	G,G;R	a0
A	F,l1+12(FP)
A	M,l2+16(FP)
A	H,60a;B D,(c);O ·gcasmFwdFn17309(SB);C 8a,D
B	m+0(FP),F
K	40(F),$0;R	a4;B	32(F),G;A	60a,H;A	D,(G)(H*1);J	D,D;X	a2
A	l1+12(FP),F
A	l2+16(FP),M
A	D,G
B	m+0(FP),D
a0:A	F,I;A	M,F;A	G,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17317(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a4;J	D,D;R	a1;B	G,D;B D,(c);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;A$9118823,I;A$982,F;A$8438108,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;A$16,I;A$524291,F;V	M,M;A	M,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;R	a4;V	D,D
A D,r0+24(FP)
Y
a1:B	32(G),F
A	l0+8(FP),G
T$52,G;t(F)(G*1);A$1,D
A D,r0+24(FP)
Y
a2:B	F,D;B D,(c);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;A$9118823,I;A$978,F;A$8438108,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;A$16,I;A$524291,F;V	M,M;A	M,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;R	a4;V	D,D
A D,r0+24(FP)
Y
a3:B D,(c);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;A$9118823,I;A$972,F;A$8438108,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;A$16,I;A$524550,F;V	M,M;A	M,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:V	D,D
A D,r0+24(FP)
Y
a5:V	D,D
A D,r0+24(FP)
Y

TEXT ·Fn17775(SB),$56-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(D),H;A	96(D),N;A	H,S;r	N,H;K	H,$65536;AN	a0;O Hp13(SB);U	a8;a0:
B	D,m+0(FP)
B	32(D),H;E-32(S),N;A	N,80(D);A	I,N;A(H)(N*1),N;E	100(N),S;A(S)(H*1),S;J	S,S;X	a3;A	F,P;A(H)(P*1),P;K	P,N;R	a2;E	16(I),N;A(N)(H*1),N;J	N,N;X	a1;E	4(F),P;A(P)(H*1),H;J	H,H;X	a1;K	H,N;R	a2;a1:B	64(D),H;C	S,N;j	H,N;y	a7;B	56(D),H;AA$4,N;B(H)(N*1),S;B	8(H)(N*1),G;B	Ty10(SB),H;j	S,H;R	a6;B(G),H;n$-24;O	H;n$24
B	m+0(FP),H
K	40(H),$0;R	a5;U	a4;a2:B D,(c);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;A$9134136,I;A$1036,F;A$8873662,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;A$16,I;A$101,F;V	M,M;A	M,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;R	a5;B	G,H;V	D,D;U	a4;a3:B D,(c);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;A$9134136,I;A$1032,F;A$8873662,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;A$16,I;A$786689,F;V	M,M;A	M,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;R	a5;B	G,H;V	D,D;a4:T$32,80(H)
A D,r0+24(FP)
Y
a5:V	D,D
A D,r0+24(FP)
Y
a6:B	S,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a7:O	Tbnd(SB);a8:U	a8

TEXT ·Fn17777(SB),$56-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
A	80(D),H;A	96(D),M;A	H,N;r	M,H;K	H,$65536;AN	a0;O Hp13(SB);U	a8;a0:
B	D,m+0(FP)
B	32(D),H;E-32(N),M;A	M,80(D);A	I,M;A(H)(M*1),M;E	96(M),N;A(N)(H*1),N;J	N,N;X	a3;A	F,S;A(H)(S*1),S;K	S,M;R	a2;E	16(I),M;A(M)(H*1),M;J	M,M;X	a1;E	4(F),S;A(S)(H*1),H;J	H,H;X	a1;K	H,M;R	a2;a1:B	64(D),H;C	N,M;j	H,M;y	a7;B	56(D),H;AA$4,M;B(H)(M*1),N;B	8(H)(M*1),G;B	Ty4(SB),H;j	N,H;R	a6;B(G),H;n$-24;O	H;n$24
B	m+0(FP),H
K	40(H),$0;R	a5;U	a4;a2:B D,(c);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;A$9134136,I;A$1015,F;A$8397014,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;A$16,I;A$101,F;V	M,M;A	M,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;R	a5;B	G,H;V	D,D;U	a4;a3:B D,(c);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;A$9134136,I;A$1011,F;A$8397014,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;A$16,I;A$786689,F;V	M,M;A	M,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;R	a5;B	G,H;V	D,D;a4:T$32,80(H)
A D,r0+16(FP)
Y
a5:V	D,D
A D,r0+16(FP)
Y
a6:B	N,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a7:O	Tbnd(SB);a8:U	a8

TEXT ·Fn17816(SB),$104-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(D),G;E	80(I),N;A(N)(G*1),S;J	S,S;X	ac
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	N,92a;J	H,H;X	a0;V	G,G;U	a1;a0:E	104(I),F;A(F)(G*1),I;B D,(c);A I,8a;O ·gcasmFwdFn17283(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	ad;J	D,D;X	ab;A	D,H;A	H,G;B	F,D;a1:A	H,84a;A	G,72a;A	H,I;B D,(c);A I,8a;O ·gcasmFwdFn17286(SB)
B	m+0(FP),D
K	40(D),$0;R	ad;A	84a,I;B D,(c);A I,8a;O ·gcasmFwdFn17288(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	ad;J	D,D;R	a2;B	32(F),G;V	D,D;U	a7;a2:A	D,76a;A	D,I;B	F,D;A$2,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn17316(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	ad;B	32(G),H;J	D,D;R	a3;B	G,F;B	H,G;V	D,D;U	a7;a3:
A	l0+8(FP),N
T$40,N;A	N,88a;A(N)(H*1),F;B	G,D;A	76a,I;A	I,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17351(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	ad;B	32(G),P;J	D,D;R	a4;B	G,F;B	P,G;V	D,D;U	a7;a4:A	88a,W;A(W)(P*1),H;A	92a,W;A(W)(P*1),S;B	G,D
A	l1+12(FP),I
A	l2+16(FP),F
A	76a,M;A	84a,N;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;A S,28a;O ·gcasmFwdFn17299(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;R	ad;B	32(G),F;J	D,D;R	a5;B	F,G;V	D,D
B	m+0(FP),F
U	a7;a5:
A	l1+12(FP),H
T$4,H;A(H)(F*1),H;J	H,H;X	a6;B	F,G;A$1,D
B	m+0(FP),F
U	a7;a6:B	G,D;B D,(c);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;R	ad;A$9121321,I;A$255,F;A$8437716,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;R	ad;A$16,I;A$165,F;V	M,M;A	M,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),D
K	40(D),$0;R	ad;B	32(D),G;B	D,F;V	D,D;a7:A	D,80a;A	84a,H;J	H,H;X	ae;E	36(H),M;A(G)(M*1),N;J	N,N;R	aa;E	24(H),M;A(G)(M*1),N;E-1(N),S;A	S,(G)(M*1);E	32(H),M;A(G)(M*1),S;E	20(H),P;A(G)(P*1),P;E(P)(N*4),N;E-4(N),N;A	N,N;A(G)(N*1),N;K	N,S;AD	af;A	S,P;r	N,S;E	12(H),W;A(G)(W*1),Z;A	Z,d;r	S,Z;A	Z,(G)(W*1);E-1(d),W;l$15,W;AE$0,S;AD	a9;AF	S;J	W,W;X	a8;AF	W;U	a9;a8:E	4(H),Z;A(G)(Z*1),d;T$320,d;A(G)(d*1),d;A	d,(G)(Z*1);A$15,W;a9:E	1(N),Z;K	P,Z;R	ah;U	af;aa:E-1(N),H;A	H,(G)(M*1);U	ae;ab:V	D,D
A D,r0+24(FP)
Y
ac:V	D,D
A D,r0+24(FP)
Y
ad:V	D,D
A D,r0+24(FP)
Y
ae:B	F,D;A	72a,I;B D,(c);A I,8a;O ·gcasmFwdFn17285(SB)
B	m+0(FP),F
K	40(F),$0;R	ad;A	80a,D
A D,r0+24(FP)
Y
af:T$40,H;A$0,(G)(H*1);A	N,(G)(M*1);U	ae;ag:T$-2,S;A	P,W;ah:J	W,W;R	ai;E	4(H),P;A(G)(P*1),W;T$320,W;A(G)(W*1),W;A	W,(G)(P*1);A$15,P;U	aj;ai:E-1(W),P;aj:J	P,P;X	ak;AF	P;U	al;ak:E	4(H),W;A(G)(W*1),Z;T$320,Z;A(G)(Z*1),Z;A	Z,(G)(W*1);A$15,P;al:K	S,$2;R	ag;U	af

TEXT ·Fn17823(SB),$80-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
A	80(D),G;A	96(D),N;A	G,S;r	N,G;B	32(D),N;K	G,$65536;AN	a0;O Hp13(SB);U	ac;a0:
B	D,m+0(FP)
E-32(S),G;A	G,80(D);J	I,I;X	a6;J	F,F;X	a6;J	M,M;X	a6
A	I,l0+8(FP)
A	F,l1+12(FP)
J	H,H;X	a1;V	G,G;U	a2;a1:
A	M,l2+16(FP)
E	104(I),F;A(F)(N*1),I;B D,(c);A I,8a;O ·gcasmFwdFn17281(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a7;J	D,D;X	a5
A	l1+12(FP),F
A	l2+16(FP),M
A	D,H;A	H,G
B	m+0(FP),D
a2:A	H,68a;A	G,64a;A	F,I;A	M,F;A	H,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17391(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a7;J	D,D;X	a3;B	32(G),N
A	l0+8(FP),S
E	40(S),P;T$88,S;k	N,S;C(S),S;B	64(G),W;A(P)(N*1),M;j	W,S;y	ab;B	56(G),N;AA$4,S;B(N)(S*1),D;B	8(N)(S*1),N;B	Ty5(SB),I;j	D,I;R	aa;B(N),S;B	G,D
A	l1+12(FP),I
A	I,F;A	68a,H;B	N,G;n$-32;O	S;n$32
B	m+0(FP),N
K	40(N),$0;R	a7;J	D,D;AU	CL;Q	CL,F;U	a4;a3:B	G,N;V	F,F;a4:A	F,60a;B	N,D;A	64a,I;B D,(c);A I,8a;O ·gcasmFwdFn17285(SB)
B	m+0(FP),F
K	40(F),$0;R	a7;A	60a,D;U	a9;a5:B	F,D;V	I,I;B D,(c);A I,8a;O ·gcasmFwdFn17285(SB)
B	m+0(FP),F
K	40(F),$0;R	a7;V	D,D;U	a9;a6:B D,(c);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;R	a7;A$9120988,I;A$160,F;A$8637515,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;R	a7;A$16,I;A$134,F;V	M,M;A	M,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),D
K	40(D),$0;R	a7;V	I,I;B D,(c);A I,8a;O ·gcasmFwdFn17285(SB)
B	m+0(FP),F
K	40(F),$0;X	a8;a7:V	D,D
A D,r0+24(FP)
Y
a8:V	D,D;a9:T$32,80(F)
A D,r0+24(FP)
Y
aa:B	Ty1(SB),F;O	Tsig(SB);ab:O	Tbnd(SB);ac:U	ac

TEXT ·Fn17956(SB),$96-36
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),N
C l5+28(FP),S
AI	AL,(D);V	F,F;A	N,H;A	S,N;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn17955(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;R	a4;J	D,D;AO	a0;A$-1,D;U	a6;a0:B	32(G),H
A	l2+16(FP),N
A	N,N;B	N,80a;A(N)(H*1),I;B	G,D;A$9124327,F;A$297,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18826(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a4;B	32(G),S
A	l1+12(FP),P
A	P,P;A	D,(S)(P*1);J	D,D;R	a1;A$-1,D;U	a6;a1:B	P,72a
A	l0+8(FP),I
A	D,F
A	l2+16(FP),M
A	l4+24(FP),H
A	l5+28(FP),N
B	G,D;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn17955(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;R	a4;J	D,D;AR	a3;B	32(G),F;B	80a,I;A(I)(F*1),F;J	F,F;X	a3
A	l3+20(FP),H
J	H,H;R	a2;A$1,D;U	a6;a2:K	H,F;R	a3;A$1,D;U	a6;a3:B	G,D;B D,(c);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;A$9124327,I;A$302,F;A$9107835,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;A$6,I;A$524294,F;V	M,M;A	M,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;B	32(D),G;B	72a,N;A(G)(N*1),I;B	80a,N;A(G)(N*1),F;A$9124327,M;A$303,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn18831(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:V	D,D
A D,r0+32(FP)
Y
a5:B	32(G),F;B	72a,G;A$0,(F)(G*1);V	D,D;a6:
A D,r0+32(FP)
Y

TEXT ·Fn1812(SB),$48-24
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B l2+16(FP),M
A	80(D),F;A	F,36a;T$-16,F;A	F,80(D);B D,(c);A I,8a;O ·gcasmFwdFn1813(SB)
B	m+0(FP),F
K	40(F),$0;R	a4;B	32(F),D
B	l2+16(FP),G
AW	G,G;AS	a3
A	l0+8(FP),I
E	24(I),H;A(D)(H*1),H;j	G,H;AD	a3;E	20(I),H;E	8(I),M;Q(M)(D*1),N;A	36a,S;E-4(S),P;A(H)(D*1),W;AE$2,N;AD	a1;J	W,W;X	a0;E	16(I),N;A(D)(N*1),N;T$8,N;V	Z,Z;U	b6;a0:A	P,N;A$0,(D)(N*1);AW	G,G;U	a6;a1:J	W,W;X	a2;E	16(I),N;A(D)(N*1),N;T$8,N;V	Z,Z;U	b1;a2:A	P,N;A$0,(D)(N*1);AW	G,G;U	a6;a3:
A	l1+12(FP),G
T$8,G;A$1,(D)(G*1);U	a5;a4:
Y
a5:A	36a,D;A	D,80(F)
Y
a6:X	a7;INCQ	G;U	aj;a7:A	P,G;A(M)(D*1),M;A(H)(D*1),H;A(D)(G*1),G;AE$2,M;AD	a8;K	G,H;AD	a9;E	16(I),N;A	G,P;z$4,P;T(D)(N*1),P;E	8(P),N;U	ai;a8:K	G,H;AD	a9;E	16(I),N;A	G,P;z$5,P;T(D)(N*1),P;E	8(P),N;U	ad;a9:E-8(S),G;A(G)(D*1),G
A	l1+12(FP),I
A	I,H;A	G,(D)(H*1);E	4(G),H;Q(H)(D*1),H;AE$6,H;AD	aa;A$6,G;U	ab;aa:A	G,G;t(D)(G*1);A$262,G;ab:T$8,I;A	G,(D)(I*1);U	a5;ac:T$32,N;ad:A	N,P;Q(P)(D*1),P;J	P,P;R	ae;t	G;K	H,G;R	ac;U	a9;ae:K	G,H;AD	a9;AE$2,M;AD	af;A	G,G;B	G,(D);U	a9;af:T$16,I;z$5,G;T(D)(I*1),G;E	24(G),I;A(I)(D*1),I;J	I,I;X	ag;E-8(S),G;A	G,G;A	I,(D)(G*1);U	a9;ag:T$16,G;B(D)(G*1),G;B	G,(D);U	a9;ah:T$16,N;ai:A	N,P;Q(P)(D*1),P;J	P,P;R	ae;t	G;K	H,G;R	ah;U	a9;aj:A	P,N;A(M)(D*1),W;A(H)(D*1),Z;A(D)(N*1),d;A	d,32a;AE$2,W;AD	ak;K	d,Z;AD	au;E	16(I),q;z$4,d;T(D)(q*1),d;E	8(d),q;A	32a,d;U	az;ak:K	d,Z;AD	au;E	16(I),q;z$5,d;T(D)(q*1),d;E	8(d),q;A	32a,d;U	am;al:T$32,q;A	F,d
B	m+0(FP),F
am:A	q,F;Q(F)(D*1),F;J	F,F;R	an;E	1(d),F;K	Z,F;R	al
B	m+0(FP),F
U	au;an:K	d,Z;AH	ao
B	m+0(FP),F
U	au;ao:E-1(Z),F;AE$2,W;AD	ap;K	d,F;X	at;A	d,F;z$4,d;E	16(I),W;T(D)(W*1),d;E	24(d),W;t	F;U	aw;ap:K	d,F;X	at;E	16(I),F;A	d,W;z$5,d;T(D)(F*1),d;E	40(d),F;t	W;U	ar;aq:T$32,F;ar:A	F,d;Q(d)(D*1),d;J	d,d;R	as;t	W;K	Z,W;R	aq;U	at;as:A	W,Z;at:A	Z,(D)(N*1)
B	m+0(FP),F
au:DECQ	G;j	G,$1;AT	aj;U	a7;av:T$16,W;aw:A	W,d;Q(d)(D*1),d;J	d,d;R	ax;t	F;K	Z,F;R	av;U	at;ax:A	F,Z;U	at;ay:T$16,q;A	F,d
B	m+0(FP),F
az:A	q,F;Q(F)(D*1),F;J	F,F;R	an;E	1(d),F;K	Z,F;R	ay
B	m+0(FP),F
U	au;b0:T$32,N;b1:A	N,d;Q(d)(D*1),d;J	d,d;R	b2;t	Z;K	W,Z;R	b0;AW	G,G;U	b4;b2:AW	G,G;b3:A	P,N;A	Z,(D)(N*1);U	a6;b4:A	W,Z;U	b3;b5:T$16,N;b6:A	N,d;Q(d)(D*1),d;J	d,d;R	b7;t	Z;K	W,Z;R	b5;AW	G,G;U	b4;b7:AW	G,G;U	b3

TEXT ·Fn18414(SB),$64-36
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),N
A	80(D),S;A	96(D),P;A	S,W;r	P,S;B	32(D),P;K	S,$65536;AN	a0;O Hp13(SB);U	a9;a0:E-32(W),S;A	S,80(D);J	I,I;R	a1;V	F,F;U	a5;a1:
B	D,m+0(FP)
A	I,S;A(P)(S*1),S;K	S,$4096;R	a4;E	24(I),S;A(S)(P*1),S;J	S,S;X	a3;J	H,H;A$0,W;A	F,Z;u	W,Z;J	Z,Z;X	a2;V	F,F;U	a5;a2:E	20(I),W;A(W)(P*1),W;T$28,W;k	W,P;C(P),P;B	64(D),W;j	W,P;y	a8;B	56(D),W;AA$4,P;B(W)(P*1),Z;B	8(W)(P*1),G;B	Ty9(SB),I;j	Z,I;R	a7;B(G),P;A	S,I;n$-24;O	P;n$24
B	m+0(FP),S
K	40(S),$0;R	a6;A	D,F;B	S,D;U	a5;a3:B D,(c);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;R	a6;A$9126581,I;A$239,F;A$8893263,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;R	a6;A$6,I;A$150,F;V	M,M;A	M,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;R	a6;B	G,D;A$-2,F;U	a5;a4:B D,(c);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;R	a6;A$9126581,I;A$234,F;A$8893263,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;R	a6;A$6,I;A$151,F;V	M,M;A	M,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;R	a6;B	G,D;A$-1,F;a5:T$32,80(D);A	F,D
A D,r0+32(FP)
Y
a6:V	D,D
A D,r0+32(FP)
Y
a7:B	Z,D;B	Ty1(SB),F;O	Tsig(SB);a8:O	Tbnd(SB);a9:U	a9

TEXT ·Fn1851(SB),$72-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
E	8(F),G;k	32(D),G;A(G),F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn15573(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a2;J	D,D;AN	a0;A$-1,D;U	a3;a0:B	G,D
A	l0+8(FP),I
A$2,F;A$9597001,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn15539(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a2;J	D,D;AS	a1;B	32(G),H
A	l1+12(FP),N
T$12,N;A(N)(H*1),N;J	N,N;R	a5;U	a4;a1:A$-1,D;U	a3;a2:V	D,D
A D,r0+16(FP)
Y
a3:
A D,r0+16(FP)
Y
a4:B	G,D
A	l0+8(FP),I
A$1,F;A$9599225,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn15539(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a2;U	a3;a5:A	N,60a;E	4(N),S;A(S)(H*1),S;K	S,$3;R	a6;E	40(N),S;A(S)(H*1),F;J	F,F;X	a7;B	G,D
A	l0+8(FP),I
A$1,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn1850(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a2;J	D,D;AS	a8;B	32(G),H;A	60a,N;U	a7;a6:K	S,$5;R	a7;B	G,D
A	l0+8(FP),I
A$1,F;A$9582293,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn15539(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a2;J	D,D;AS	ab;B	32(G),H;A	60a,N;T$8,N;A(N)(H*1),F;B	G,D
A	l0+8(FP),I
A$1,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn1850(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a2;J	D,D;AS	aa;B	G,D
A	l0+8(FP),I
A$1,F;A$9360477,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn15539(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a2;J	D,D;AS	a9;B	32(G),H;A	60a,N;a7:T$24,N;A(N)(H*1),N;J	N,N;R	a5;U	a4;a8:A$-1,D;U	a3;a9:A$-1,D;U	a3;aa:A$-1,D;U	a3;ab:A$-1,D;U	a3

TEXT ·Fn1852(SB),$112-36
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),N
B	32(D),G;A	80(D),S;A	S,84a;E-64(S),P;A	P,88a;A	P,80(D);E-48(S),W;AG$29550,(G)(W*1);U	a1;a0:
B	m+0(FP),D
B	32(D),G
A	l4+24(FP),N
A	84a,S;A	88a,P;a1:A	N,N;B	N,96a;A(G)(N*1),N;A	P,W;A	N,(G)(W*1);E-48(S),I;A	I,92a;A	I,G;AM$2,G;A	G,I;A$30,F;A$8447544,M;A	P,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn11088(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a3;A	D,72a;B	32(G),H;B	96a,N;t(H)(N*1);E	2(D),M;A	M,68a;B	G,D
A	l1+12(FP),I
A	92a,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13251(SB);C 24a,D;J	D,D;R	a0;A	72a,I;T$3,I;A	I,76a
B	m+0(FP),D
B D,(c);A I,8a;O ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a3;A	D,80a;A	72a,G;K	G,$-3;X	a2;A	D,I;A	76a,M;B	F,D;A	92a,F;B D,(c);A I,8a;A F,12a;A M,16a;O Hp12(SB);A	80a,D
B	m+0(FP),F
a2:
A	l0+8(FP),I
A$1,M
A	l2+16(FP),H
A	l3+20(FP),N
A	D,G;B	F,D;A	G,F;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn1846(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),G;A	84a,H;E-8(H),N;A$13,(G)(N*1);E-16(H),N
A	l2+16(FP),S
A	S,(G)(N*1);T$-16,H
A	l1+12(FP),I
A	80a,F;A	68a,M;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn13291(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a3;A	84a,F;A	F,80(G);A	80a,D
A D,r0+32(FP)
Y
a3:V	D,D
A D,r0+32(FP)
Y

TEXT ·Fn1880(SB),$72-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
A	80(D),G;A	96(D),H;A	G,M;r	H,G;K	G,$65536;AS	a2;B	32(D),G;E-32(M),H;A	H,80(D);E	8(I),H;Q(H)(G*1),H;K	H,$7;R	a0;A	I,H;A(G)(H*1),H;E	20(H),M;A(M)(G*1),M;J	M,M;X	a5
B	D,m+0(FP)
A	F,l1+12(FP)
E	8(H),N;T$16,H;A(N)(G*1),N;A	N,60a;A(H)(G*1),H;U	a7;a0:K	H,$8;R	a1;A	I,I;A(G)(I*1),I;E-12(I),H;A	H,H;A(H)(G*1),H;J	H,H;X	a5;A	H,H;A(H)(G*1),G;K	G,F;R	a5;E-16(I),F;U	a4;a1:V	F,F;U	a4;a2:O Hp13(SB);a3:AP	D,D;U	a3;a4:T$32,80(D);A	F,D
A D,r0+16(FP)
Y
a5:V	F,F;U	a4;a6:A	N,S;z$2,S;l$16,S;r	S,H;T$32,H;AF	M;a7:E	8(H),S;A	S,S;Q(G)(S*1),S;J	S,S;X	aa;A	80(D),S;A	96(D),P;A	S,W;r	P,S;K	S,$65536;AS	ab;E-32(W),S;A	S,80(D);E	8(H),S;Q(G)(S*1),S;K	S,$7;R	a8;A	H,S;A(G)(S*1),S;E	20(S),P;A(G)(P*1),P;J	P,P;X	af;A	H,52a;A	M,44a;E	8(S),W;T$16,S;A(G)(W*1),W;A	W,56a;A(G)(S*1),S;U	ah;a8:K	S,$8;R	a9;A	H,S;A(G)(S*1),S;E-12(S),P;A	P,P;A(P)(G*1),P;J	P,P;X	af;A	P,P;A(G)(P*1),P;K	P,F;R	af;T$-16,S;U	ae;a9:V	I,I;U	ad;aa:K	M,$1;R	a6;U	a5;ab:O Hp13(SB);ac:AP	D,D;U	ac;ad:A	I,S;ae:T$32,80(D);J	S,S;X	aa;A	S,F;U	a4;af:V	I,I;U	ad;ag:A	W,Z;z$2,Z;l$16,Z;r	Z,S;T$32,S;AF	P;ah:E	8(S),Z;A	Z,Z;Q(G)(Z*1),Z;J	Z,Z;X	ai;A	S,48a;A	P,40a;A	S,I;B D,(c);A I,8a;A F,12a;O ·Fn1880(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;J	D,D;R	aj;B	G,D
A	l1+12(FP),F
A	44a,M;A	60a,N;A	48a,S;A	40a,P;A	56a,W;B	H,G;A	52a,H;ai:K	P,$1;R	ag;U	af;aj:
A	l1+12(FP),F
A	44a,M;A	60a,N;B	H,G;A	D,I
B	m+0(FP),D
A	52a,H;U	ad

TEXT ·Fn1884(SB),$80-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;E	28(I),H;A(H)(G*1),H;K	H,$2;AD	a6;E	16(I),N;A(N)(G*1),N;J	H,H;R	a0;V	G,G;V	H,H;U	a4;a0:E	56(I),H;Q(G)(H*1),H;T$48,I;K	H,$6;R	a1;A	I,H;A(G)(H*1),G;V	H,H;U	a4;a1:K	H,$1;R	a2;V	G,G;V	H,H;U	a4;a2:K	H,$7;R	a3;A	I,H;A(G)(H*1),H;V	G,G;U	a4;a3:A	N,64a;A	I,68a;A$1,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn11520(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a8;J	D,D;X	a5;A	64a,N;A	D,G;V	H,H
B	m+0(FP),D
a4:E-40(N),I;A	G,F;A	H,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn1860(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a8
Y
a5:B	G,D;A$9,F;A$1,G;A$27,I;A	68a,H;U	a7;a6:V	I,I;A$1,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),D
K	40(D),$0;R	a8;A$1,F;V	G,G;V	I,I;V	H,H;a7:V	M,M;A	H,N;A	I,H;A	F,I;A	G,F;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),G
K	40(G),$0;R	a8
Y
a8:
Y

TEXT ·Fn18859(SB),$72-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	80(D),H;E-16(H),N;A	N,80(D);E	20(I),N;A(G)(N*1),S;J	S,S;R	a0;V	F,F;U	a8;a0:
A	I,l0+8(FP)
A	F,l1+12(FP)
A	H,56a;A	N,60a;J	F,F;X	a1;E	24(I),S;Q(G)(S*1),G;AE$0,G;AD	a1;V	F,F;U	a8;a1:
B	D,m+0(FP)
A$20,I;A$9122434,F;A$380,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18827(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a4;J	D,D;R	a2;B	G,D;A	56a,H;V	F,F;U	a8;a2:B	32(G),H;E	8(D),N
A	l1+12(FP),F
A	F,(H)(N*1);A	60a,N;A(N)(H*1),S;A	D,P;A	S,(H)(P*1);A	D,(H)(N*1)
A	l0+8(FP),I
E	12(I),N;A(N)(H*1),S;E	12(D),P;E(S)(F*1),W;A	W,(H)(P*1);J	F,F;R	a3;E	4(D),F;A$0,(H)(F*1);U	a7;a3:A	N,60a;E	4(D),N;A	S,(H)(N*1);A	56a,M;T$-4,M;B	G,D;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18856(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;X	a5;a4:V	D,D
A D,r0+16(FP)
Y
a5:J	D,D;R	a6;B	G,D;A	56a,H;V	F,F;U	a8;a6:B	32(G),F;A	60a,I
A	l1+12(FP),H
T	H,(F)(I*1)
A	l0+8(FP),I
T$8,I;T	H,(F)(I*1);a7:B	G,D;A	56a,H;A$1,F;a8:A	H,80(D);A	F,D
A D,r0+16(FP)
Y

TEXT ·Fn18928(SB),$80-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
A	80(D),G;A	G,56a;E-32(G),N;B	32(D),S;A	N,80(D);J	M,M;R	a1;E-28(G),I;B D,(c);A I,8a;O ·gcasmFwdFn18865(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a4;J	D,D;X	a0;B	32(F),G;U	a2;a0:V	D,D;U	a5;a1:A	H,H;A(H)(S*1),H;E-28(G),I;A	M,F;A	H,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18862(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a4;J	D,D;X	a3;B	32(G),H;B	G,F;B	H,G;a2:
A	l1+12(FP),H
A	l0+8(FP),I
U	a7;a3:B	G,F;V	D,D;U	a5;a4:V	D,D
A D,r0+24(FP)
Y
a5:A	56a,G;A	G,80(F)
A D,r0+24(FP)
Y
a6:AF	I;T$4,H;a7:A	H,N;A(G)(N*1),N;E	4(N),S;A(G)(S*1),S;K	S,$5;R	ad;E	8(N),S;A(S)(G*1),S;J	S,S;X	a8;T$12,N;A(N)(G*1),M;J	M,M;X	a8;A	H,64a;A	I,60a;A	56a,I;T$-28,I;B	F,D;A	S,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18872(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a4;J	D,D;X	ac;B	32(G),H;B	G,F;A	60a,I;B	H,G;A	64a,H;a8:K	I,$1;R	a6
A	l3+20(FP),H
J	H,H;R	a9;A	56a,I;U	aa;a9:A	56a,I;E-16(I),M;A(G)(M*1),M;A	H,N;A	M,(G)(N*1);J	H,H;aa:R	ab;V	G,G;U	ae;ab:T$-28,I;B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn18868(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a4;J	D,D;AU	DL;Q	DL,G;A	56a,I;U	ae;ac:B	G,F;A	56a,I;V	G,G;U	ae;ad:A	56a,I;V	G,G;ae:A	G,68a;T$-28,I;B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn18876(SB)
B	m+0(FP),F
K	40(F),$0;R	a4;A	68a,D;U	a5

TEXT ·Fn19232(SB),$64-36
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),N
A	80(D),G;A	96(D),S;A	G,P;r	S,G;B	32(D),S;K	G,$65536;AS	a8;E-32(P),G;A	G,80(D);J	I,I;X	a7;J	M,M;AR	a6;J	H,H;X	a5;E	4(I),G;A(G)(S*1),G;J	G,G;X	a4;A	M,W;l$3,M;z$4,M;E(M)(G*1),Z;E	4(Z),Z;A	Z,Z;A(S)(Z*1),Z;A(Z)(S*1),Z;T	M,G;K	Z,$1;R	a3;A	G,G;A(G)(S*1),G;J	G,G;X	a2;E	16(G),M;A(M)(S*1),M;J	M,M;X	a1;E	8(G),M;B(S)(M*1),M;A	W,Z;j	M,Z;AH	a0;E	20(G),M;A(M)(S*1),M;J	M,M;X	aj;A	G,G;A(G)(S*1),G;K	G,$2;AS	aj;A	G,G;B	G,d;AA$2,G;k$-4,G;U	am;a0:V	G,G;U	ab;a1:V	G,G;U	ab;a2:V	G,G;U	ab;a3:V	F,F;U	aa;a4:V	F,F;U	aa;a5:V	F,F;U	aa;a6:V	F,F;U	aa;a7:V	F,F;U	aa;a8:O Hp13(SB);a9:AP	D,D;U	a9;aa:A	P,80(D);A	F,D
A D,r0+32(FP)
Y
ab:J	G,G;R	ac;V	F,F;U	aa;ac:
B	D,m+0(FP)
A	N,l4+24(FP)
A	P,52a;E-24(P),M;A	F,(S)(M*1);E-20(P),M;A	H,(S)(M*1);T$8,G;A(G)(S*1),I;E-24(P),F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn18716(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	ae;J	D,D;R	ad;B	G,D;A	52a,P;V	F,F;U	aa;ad:B	32(G),H;E	8(D),M;E	12(D),N;k	H,N;C(N),N;B	64(G),S;A(M)(H*1),I;j	S,N;y	ai;B	56(G),H;AA$4,N;B(H)(N*1),D;B	8(H)(N*1),H;B	Ty8(SB),N;j	D,N;R	ah;A	M,48a;B(H),F;B	G,D;B	H,G;n$-24;O	F;n$24
B	m+0(FP),F
K	40(F),$0;X	af;ae:V	D,D
A D,r0+32(FP)
Y
af:J	D,D;R	ag;B	F,D;A	52a,P;V	F,F;U	aa;ag:B	32(F),G;A	48a,I;A(I)(G*1),I
A	l4+24(FP),H
A	H,H;A	I,(G)(H*1);B	F,D;A	52a,P;A$1,F;U	aa;ah:B	N,I;B	Ty1(SB),F;O	Tsig(SB);ai:O	Tbnd(SB);aj:J	M,M;R	ak;V	G,G;U	ab;ak:l$15,W;E(M)(W*4),M;A	M,M;A(M)(S*1),G;U	ab;al:DECQ	d;Ad-4(F),G;A	I,F;B	q,Z;am:A	F,I;B	G,F;B	Z,q;Aw	F,Z;l$15,Z;E(M)(Z*4),M;A	M,M;A(M)(S*1),M;J	M,M;X	an;j	d,$2;AT	al;A	I,F;U	aj;an:A	I,F;U	aj

TEXT ·Fn19454(SB),$64-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(D),G;A	G,48a;E-16(G),H;B	32(D),N;A	H,80(D);J	I,I;X	a1
A	F,l1+12(FP)
A	H,52a;J	F,F;AS	a0;A	I,S;A(S)(N*1),S;K	F,S;AN	a0;E	4(I),H;A(H)(N*1),P;E(P)(F*4),P;A	P,P;A	M,(N)(P*1);T$8,I;K	S,$2;Ar	DIB;Q	DIB,M;A	M,(N)(I*1);A(H)(N*1),I;E(I)(F*4),F;A	F,F;A(F)(N*1),F;U	a2;a0:B D,(c);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;A$9128290,I;A$501,F;A$8508178,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),G;A	52a,H;A	H,N
A	l1+12(FP),S
A	S,(G)(N*1);A$15,I;A$524550,F;A$9093279,M;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;R	a3;B	G,D;A	48a,G;V	F,F;U	a2;a1:B D,(c);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;A$9128290,I;A$497,F;A$8508178,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;A$15,I;A$786690,F;V	M,M;A	M,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;R	a3;B	G,D;A	48a,G;V	F,F;a2:A	G,80(D);A	F,D
A D,r0+24(FP)
Y
a3:V	D,D
A D,r0+24(FP)
Y

TEXT ·Fn1963(SB),$80-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
AI	AL,(D);J	F,F;X	a5
B	D,m+0(FP)
A	I,l0+8(FP)
B	32(D),G;E	8(F),H;Q(H)(G*1),H;K	H,$7;R	a0;A	F,H;A(G)(H*1),H;E	20(H),N;A(N)(G*1),N;J	N,N;X	a5;E	8(H),S;T$16,H;A(S)(G*1),S;A	S,60a;A(G)(H*1),H;U	a8;a0:K	H,$8;X	a1;V	H,H;U	a3;a1:A	F,H;A(G)(H*1),H;T$16,H;A(G)(H*1),H;B	·_consts+72(SB),N;A(N)(G*1),N;K	N,H;R	a2;A$1,H;U	a3;a2:
A	F,l1+12(FP)
A	H,I;A	N,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn13700(SB);C 16a,D
B	m+0(FP),G
B	32(G),H
A	l1+12(FP),F
A	l0+8(FP),I
B	H,G;A	D,H
B	m+0(FP),D
a3:J	H,H;X	a4;A	I,M;A	F,I;A$1259,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn8446(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a6
Y
a4:k	·_consts+80(SB),G;A(G),I;A$8522245,F;V	M,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn1920(SB)
B	m+0(FP),G
K	40(G),$0;R	a6;a5:
Y
a6:
Y
a7:A	S,P;z$2,P;l$16,P;r	P,H;T$32,H;AF	N;a8:E	8(H),P;A	P,P;Q(G)(P*1),P;J	P,P;X	ab;A	H,68a;A	N,64a;K	P,$10;R	a9;A	H,P;A(P)(G*1),P;T$8,P;U	aa;a9:A	H,P;aa:A	I,H;A(H)(G*1),I;A	P,F;V	M,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn1955(SB)
B	m+0(FP),D
K	40(D),$0;R	a6;B	32(D),G
A	l0+8(FP),I
A	68a,H;A	64a,N;A	60a,S;ab:K	N,$1;R	a7;U	a5

TEXT ·Fn19714(SB),$64-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(D),G;A	96(D),H;A	G,N;r	H,G;K	G,$65536;AN	a0;O Hp13(SB);U	af;a0:
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	N,52a;E-32(N),F;A	F,80(D);B D,(c);A I,8a;O ·gcasmFwdFn19715(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	aa;J	D,D;R	a1;A$-1,D;U	ac;a1:
A	l1+12(FP),H
K	H,$-1;R	a2;A$1,D;U	ac;a2:E-1(H),N;B	32(F),S;K	N,$10;AH	a8;B	·_consts+1128(SB),G;A(S)(G*1),I;J	I,I;X	a7;A	52a,G;E-28(G),M;A	H,(S)(M*1);T$-28,G;B	F,D;A	G,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn19446(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	aa;J	D,D;AS	a6;B	32(G),H;K	D,$2147483637;y	a3;V	N,N;U	a9;a3:B	·_consts+1128(SB),N;A(H)(N*1),N;J	N,N;R	a4;V	N,N;U	a9;a4:A	N,S;A(H)(S*1),S;K	S,D;AO	a5;V	N,N;U	a9;a5:T$4,N;A(N)(H*1),N;E(N)(D*4),N;A	N,N;A(N)(H*1),N;U	a9;a6:B	G,F;a7:A$-1,D;U	ac;a8:AZ$28,H,N;T$27911636,N;B	F,G;B	S,H;a9:E	12(N),S;k	S,H;C(H),H;B	64(G),S;j	S,H;y	ae;B	56(G),S;AA$4,H;B(S)(H*1),D;B	8(S)(H*1),H;B	Ty10(SB),I;j	D,I;R	ad;B(H),S;B	G,D;A	N,I
A	l0+8(FP),F
A	l2+16(FP),M
B	H,G;n$-24;O	S;n$24
B	m+0(FP),H
K	40(H),$0;X	ab;aa:V	D,D
A D,r0+24(FP)
Y
ab:B	H,F;ac:A	52a,G;A	G,80(F)
A D,r0+24(FP)
Y
ad:B	Ty1(SB),F;O	Tsig(SB);ae:O	Tbnd(SB);af:U	af

TEXT ·Fn19803(SB),$80-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(D),G;E-32(G),H;B	32(D),N;A	H,80(D);J	F,F;R	a0;A$-1,S;U	a1;a0:A	F,S;A(S)(N*1),S;a1:J	S,S;AR	ag
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	G,56a;A	H,68a;E-12(G),H;A$9844351,(N)(H*1);E	2(M),H;A	H,60a;E-16(G),S;A	H,(N)(S*1);E-16(G),M;A$8605332,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17237(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;R	ah
A	l1+12(FP),G
J	G,G;R	a2;V	H,H;U	a4;a2:B	32(D),H;A	G,M;A(M)(H*1),M;J	M,M;AO	a3;V	H,H;U	a4;a3:E	4(G),M;A(H)(M*1),M;A(M)(H*1),H;a4:
A	l0+8(FP),I
A	H,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn19745(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	ah
A	l1+12(FP),G
J	G,G;R	a5;A$-1,H;U	a6;a5:B	32(D),H;A	G,M;A(M)(H*1),H;a6:K	H,$2;AN	a7;A	56a,G;U	ag;a7:A$1,F;U	a9;a8:A	M,F;a9:A	F,64a
A	l0+8(FP),I
A$9843598,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn17213(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	ah;B	32(D),G;A	56a,H;T$-28,H;A$9844351,(G)(H*1);A	68a,M;A	M,H;A	60a,N;A	N,(G)(H*1)
A	l0+8(FP),I
A$8605332,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17237(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;R	ah
A	l1+12(FP),G
J	G,G;R	aa;V	M,M;U	ad;aa:A	64a,H;J	H,H;AN	ab;V	M,M;U	ad;ab:B	32(D),M;A	G,N;A(N)(M*1),N;K	N,H;AO	ac;V	M,M;U	ad;ac:E	4(G),N;A(N)(M*1),N;E(N)(H*4),N;A	N,N;A(N)(M*1),M;ad:
A	l0+8(FP),I
A	M,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn19745(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	ah
A	l1+12(FP),G
J	G,G;R	ae;A$-1,H;U	af;ae:B	32(D),H;A	G,M;A(M)(H*1),H;af:A	64a,M;t	M;K	H,M;AO	a8;A	56a,G;ag:A	G,80(D);A$1,D
A D,r0+24(FP)
Y
ah:V	D,D
A D,r0+24(FP)
Y

TEXT ·Fn19817(SB),$56-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
AI	AL,(D);J	F,F;X	ab;J	I,I;X	aa
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
B	32(D),G;E	12(I),H;A	H,44a;A(H)(G*1),M;J	M,M;X	a0;E	4(I),M;A(M)(G*1),M;J	M,M;X	a1;a0:V	F,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn19981(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a9;J	D,D;AS	a8;B	32(G),H;B	G,D
A	l1+12(FP),F
A	l0+8(FP),I
B	H,G;A	44a,H;a1:E	12(F),M;A	M,40a;A(G)(M*1),N;J	N,N;X	a2;E	4(F),N;A(N)(G*1),N;J	N,N;X	a3;a2:A	F,I;V	F,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn19981(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a9;J	D,D;AS	a7;B	32(G),G
A	l1+12(FP),F
A	l0+8(FP),I
A	44a,H;A	40a,M;a3:T$16,I;A(I)(G*1),I;T$16,F;A(F)(G*1),F;A	I,N;r	F,I;A	I,F;AM	N,I;J	I,I;X	a6;J	F,F;R	ac;A(G)(H*1),F;J	F,F;X	a5;A(G)(M*1),I;J	I,I;X	a4;J	N,N;R	ag;V	D,D;U	ae;a4:A$-2,F;U	ad;a5:A$-2,F;U	ad;a6:V	D,D
A D,r0+16(FP)
Y
a7:A$-2,D
A D,r0+16(FP)
Y
a8:A$-2,D
A D,r0+16(FP)
Y
a9:V	D,D
A D,r0+16(FP)
Y
aa:A$-1,D
A D,r0+16(FP)
Y
ab:J	I,I;AU	CL;Q	CL,D
A D,r0+16(FP)
Y
ac:J	F,F;Az	CL;Av	DL;Q	DL,G;Q	CL,F;r	G,F;ad:A	F,D
A D,r0+16(FP)
Y
ae:A	D,F;U	ac;af:AF	N;t	F;t	I;ag:A	F,H;Q(H)(G*1),H;A	I,M;Q(M)(G*1),M;K	M,H;R	ah;K	N,$1;R	af;V	D,D;U	ae;ah:r	M,H;A	H,D;U	ae

TEXT ·Fn19826(SB),$88-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(D),G;J	F,F;R	a0;A$-1,H;U	a1;a0:A	F,H;A(H)(G*1),H;a1:J	H,H;AO	a2;A$1,D;U	ae;a2:
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
AF	H;V	N,N;U	a4;a3:B	32(G),S;AF	H;A	60a,N;t	N;B	G,D
A	l1+12(FP),F
A	l0+8(FP),I
A	l2+16(FP),M
B	S,G;a4:AE$1,M;AD	a5;J	F,F;A	H,S;U	a6;a5:J	F,F;A	H,S;A	N,H;a6:R	a7;V	H,H;U	aa;a7:J	H,H;AN	a8;V	H,H;U	aa;a8:A	F,P;A(G)(P*1),P;K	P,H;AO	a9;V	H,H;U	aa;a9:E	4(F),P;A(G)(P*1),P;E(P)(H*4),H;A	H,H;A(G)(H*1),H;aa:A	N,60a;A	S,68a;A	I,P;A(G)(P*1),G;J	G,G;R	ac;B	P,72a;A	H,64a;B D,(c);O ·gcasmFwdFn19435(SB);C 8a,D
B	m+0(FP),F
K	40(F),$0;R	ag;B	32(F),G;J	D,D;X	ab;E	24(D),H;A$12216,(G)(H*1);J	D,D;ab:B	72a,H;A	D,(G)(H*1);X	af;A	64a,H
A	l2+16(FP),M
A	D,G;B	F,D;ac:A	G,I;A	H,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn19824(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	ag;J	D,D;X	ad;A	68a,H;J	H,H;R	a3;A$1,D;U	ae;ad:V	D,D;ae:
A D,r0+24(FP)
Y
af:B	F,D;B D,(c);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;R	ag;A$9124805,I;A$184,F;A$8436195,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;R	ag;A$11,I;A$524303,F;V	M,M;A	M,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;R	ag;V	D,D
A D,r0+24(FP)
Y
ag:V	D,D
A D,r0+24(FP)
Y

TEXT ·Fn20419(SB),$0-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
AI	AL,(D);K	M,$13;X	a0;V	D,D;U	a3;a0:B	32(D),G;E	5(F),H;B(H)(G*1),H;E	649(I),M;B	H,(G)(M*1);A	F,H;B(H)(G*1),H;E	644(I),M;B	H,(G)(M*1);E	12(F),H;Q(H)(G*1),H;T$11,F;Q(F)(G*1),F;z$8,F;E	80(I),N;Q(N)(G*1),N;AM	H,F;AE$1,N;AH	a2;K	F,$16;AD	a1;V	D,D;U	a3;a1:T$-16,F;A	F,H;z$8,H;A	F,N;l$65280,N;s$8,N;AM	H,N;E	655(I),H;AG	N,(G)(H*1);a2:E	688(I),H;A	F,(G)(H*1);E	616(I),F;A(F)(G*1),F;E	292(I),H;A	F,(G)(H*1);A(M)(G*1),F;E	620(I),H;E	296(I),M;V(G)(H*1),F;A	F,(G)(M*1);E	648(I),F;A(F)(G*1),F;E	624(I),H;E	300(I),M;V(G)(H*1),F;A	F,(G)(M*1);E	680(I),F;Q(F)(G*1),I;l$253,I;v	BL,(G)(F*1);A$16,D;a3:
A D,r0+24(FP)
Y

TEXT ·Fn20911(SB),$72-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
AI	AL,(D);J	M,M;R	a0;V	D,D;U	a6;a0:B	32(D),G;E	32(M),H;A(H)(G*1),H;J	H,H;X	a1;V	D,D;U	a6;a1:K	F,$64;X	a2;V	D,D;U	a6;a2:E	48(M),H;A(H)(G*1),N;J	N,N;X	a3;V	D,D;U	a6;a3:
A	I,l0+8(FP)
A	M,l2+16(FP)
E	120(M),N;A(N)(G*1),S;J	S,S;R	a5
B	D,m+0(FP)
A	H,60a;A	N,56a;A$64,I;A$9126479,F;A$1833,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18826(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a7;B	32(G),F;A	56a,G;A	D,(F)(G*1);J	D,D;R	a4;V	D,D;U	a6;a4:
A	l0+8(FP),I
A	60a,H
A	l2+16(FP),M
B	F,G;A	D,S;a5:E	32(S),F;E	24(I),N;E	56(S),P;E	16(I),W;E	48(S),Z;E	8(I),d;E	40(S),q;A	I,D;E	32(S),I;T$44,M;A	S,(G)(M*1);A	F,(G)(H*1);B(G)(N*1),F;B	F,(G)(P*1);B(G)(W*1),F;B	F,(G)(Z*1);B(d)(G*1),F;B	F,(G)(q*1);B(G)(D*1),F;B	F,(G)(I*1);A(M)(G*1),F
A	l0+8(FP),I
E	40(I),H;B(G)(H*1),H;E	8(F),N;B	H,(G)(N*1);E	48(I),H;B(G)(H*1),H;E	16(F),N;B	H,(G)(N*1);E	56(I),H;B(G)(H*1),H;E	24(F),N;B	H,(G)(N*1);T$32,I;B(G)(I*1),I;A	F,F;B	I,(G)(F*1)
A	l2+16(FP),D
a6:
A D,r0+24(FP)
Y
a7:V	D,D
A D,r0+24(FP)
Y

TEXT ·Fn21519(SB),$56-12
L
B m+0(FP),D
C l0+8(FP),I
AI	AL,(D);J	I,I;X	a5
B	D,m+0(FP)
A	I,l0+8(FP)
B	32(D),G;E	8(I),N;A(N)(G*1),N;J	N,N;X	a0;E	12(I),S;A(S)(G*1),F;A	N,I;A$9135325,M;A$993,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn18831(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;B	32(D),G
A	l0+8(FP),I
a0:E	16(I),N;A(N)(G*1),N;J	N,N;X	a1;E	20(I),S;A(S)(G*1),F;A	N,I;A$9135325,M;A$996,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn18831(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;B	32(D),G
A	l0+8(FP),I
a1:E	24(I),N;A(N)(G*1),N;J	N,N;X	a2;E	28(I),S;A(S)(G*1),F;A	N,I;A$9135325,M;A$999,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn18831(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;B	32(D),G
A	l0+8(FP),I
a2:E	32(I),N;A(N)(G*1),N;J	N,N;X	a3;E	36(I),S;A(S)(G*1),F;A	N,I;A$9135325,M;A$1002,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn18831(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;B	32(D),G
A	l0+8(FP),I
a3:E	92(I),F;A(F)(G*1),I;B D,(c);A I,8a;O ·gcasmFwdFn17981(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;B	32(D),F
A	l0+8(FP),G
T$96,G;A(G)(F*1),I;B D,(c);A I,8a;O ·gcasmFwdFn18470(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;B	32(D),G
A	l0+8(FP),H
T$100,H;A(H)(G*1),I;A$9135325,F;A$1007,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;R	a4
A	l0+8(FP),I
V	F,F;A$104,M;B D,(c);A I,8a;A F,12a;A M,16a;O Hp20(SB)
B	m+0(FP),D
A	l0+8(FP),I
A$9135325,F;A$1011,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:
Y
a5:
Y

TEXT ·Fn21531(SB),$80-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
A	80(D),G;E-80(G),N;B	32(D),S;A	N,80(D);J	M,M;R	a0;V	F,F;U	a7;a0:
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	H,l3+20(FP)
A	G,60a;E-4(G),F;A	M,(S)(F*1);B D,(c);O ·gcasmFwdFn17984(SB);C 8a,D
B	m+0(FP),F
K	40(F),$0;R	a5;J	D,D;R	a1;B	F,D;A	60a,G;V	F,F;U	a7;a1:A	D,68a;B	32(F),G;A	60a,M;E-48(M),H;E-36(M),N;B$-4294967292,S;B	S,(G)(N*1);E-40(M),N;E-4(M),S;A	S,(G)(N*1);E-44(M),N;A$2,(G)(N*1);A	H,N;A$8872313,(G)(N*1);E-68(M),N;E-52(M),S;A$0,(G)(S*1);E-60(M),P;B$0,(G)(P*1);A	N,N;B$0,(G)(N*1);A(G)(S*1),N;E-12(M),S;A	N,(G)(S*1);B(P)(G*1),N;E-20(M),S;B	N,(G)(S*1);E-68(M),N;B(N)(G*1),N;E-28(M),S;B	N,(G)(S*1);A	D,I;A	H,M;B	F,D
A	l0+8(FP),F
B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17987(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a5;K	D,$1;X	a2;V	F,F;U	a4;a2:B	G,D;A	68a,I
A	l3+20(FP),F
A$64,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17992(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a5;K	D,$1;X	a3;V	F,F;U	a4;a3:B	G,D;A	68a,I
A	l1+12(FP),F
V	M,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17994(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a5;K	D,$1;AY	CL;Q	CL,F;a4:A	F,64a;B	G,D;A	68a,I;B D,(c);A I,8a;O ·gcasmFwdFn17985(SB)
B	m+0(FP),F
K	40(F),$0;X	a6;a5:V	D,D
A D,r0+24(FP)
Y
a6:B	F,D;A	60a,G;A	64a,F;a7:A	G,80(D);A	F,D
A D,r0+24(FP)
Y

TEXT ·Fn21567(SB),$88-12
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),F;A	I,G;B	G,72a;E	8(I),H;A(H)(F*1),I;A(G)(F*1),F;A	F,52a;B D,(c);A I,8a;O ·gcasmFwdFn18459(SB)
B	m+0(FP),D
K	40(D),$0;R	a0;B	32(D),G
A	l0+8(FP),N
E	32(N),S;A(S)(G*1),I;T$36,N;A	N,68a;A(N)(G*1),F;A$9130889,M;A$158,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn18831(SB)
B	m+0(FP),D
K	40(D),$0;R	a0;B	32(D),G
A	l0+8(FP),N
E	24(N),S;A(S)(G*1),I;T$28,N;A	N,64a;A(N)(G*1),F;A$9130889,M;A$159,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn18831(SB)
B	m+0(FP),D
K	40(D),$0;R	a0;B	32(D),G
A	l0+8(FP),N
E	16(N),S;A(S)(G*1),I;T$20,N;A	N,60a;A(N)(G*1),F;A$9130889,M;A$160,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn18831(SB)
B	m+0(FP),D
K	40(D),$0;R	a0;B	32(D),G
A	l0+8(FP),N
E	40(N),S;A(S)(G*1),I;T$44,N;A	N,56a;A(N)(G*1),F;A$9130889,M;A$161,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn18831(SB)
B	m+0(FP),G
K	40(G),$0;X	a1;a0:
Y
a1:B	32(G),D
A	l0+8(FP),F
E	4(F),G;E	52(F),I;T$12,F;B$0,(D)(F*1);A	68a,H;B$0,(D)(H*1);A	64a,H;B$0,(D)(H*1);A	60a,H;B$0,(D)(H*1);B$0,(D)(G*1);A	56a,G;B$4294967296,H;B	H,(D)(G*1);B	72a,G;A	52a,M;A	M,(D)(G*1);B	H,(D)(I*1);A$32,(D)(F*1)
Y

TEXT ·Fn21664(SB),$88-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
A	80(D),G;A	G,76a;E-16(G),N;A	N,80(D);J	F,F;AS	a2;K	F,$30;y	a0;V	F,F;U	ai;a0:B D,(c);A I,8a;O ·gcasmFwdFn18869(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	af;J	D,D;R	a1;B	F,D;A	76a,G;V	F,F;U	ai;a1:B	F,D
A	l0+8(FP),I
a2:B D,(c);A I,8a;O ·gcasmFwdFn18869(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	af;J	D,D;R	a3;B	F,D;A	76a,G;V	F,F;U	ai;a3:B	F,D
A	l0+8(FP),I
A	l2+16(FP),F
A	l3+20(FP),M
B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18872(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	af;J	D,D;R	a4;B	G,D;A	76a,G;V	F,F;U	ai;a4:B	G,D
A	l0+8(FP),I
B D,(c);A I,8a;O ·gcasmFwdFn18860(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	af;J	D,D;R	a5;B	F,D;A	76a,G;V	F,F;U	ai;a5:B	F,D
A	l0+8(FP),I
A$4,F;A$1,M;B D,(c);A I,8a;B F,16a;A M,24a;O ·gcasmFwdFn18870(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;R	af;J	D,D;R	a6;B	G,D;A	76a,G;V	F,F;U	ai;a6:
A	l1+12(FP),F
J	F,F;AN	a7;B	G,D;A	76a,G;A$1,F;U	ai;a7:A	76a,H;K	H,$4;R	a8
A	l0+8(FP),I
U	a9;a8:B	32(G),M;E-4(H),N
A	l0+8(FP),I
E	12(I),S;A(S)(M*1),S;A	N,N;A	S,(M)(N*1);K	H,$4;a9:R	aa;B	G,D;A	H,G;V	F,F;U	ai;aa:B	G,D;B D,(c);A I,8a;O ·gcasmFwdFn18860(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	af;J	D,D;R	ab;B	F,D;A	76a,G;V	F,F;U	ai;ab:B	32(F),G;A	76a,H;K	H,$8;R	ac
A	l0+8(FP),I
U	ad;ac:E-8(H),N
A	l0+8(FP),I
E	12(I),S;A(S)(G*1),S;A	N,N;A	S,(G)(N*1);K	H,$8;ad:X	ah;E-4(H),N;A(N)(G*1),N;E-8(H),S;A(G)(S*1),G;K	G,N;R	ae;B	F,D;A	H,G;A$1,F;U	ai;ae:
A	l1+12(FP),G
AM$160,G;A	G,G;B	F,D;B	G,F;A$1,M;B D,(c);A I,8a;B F,16a;A M,24a;O ·gcasmFwdFn18870(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;X	ag;af:V	D,D
A D,r0+24(FP)
Y
ag:J	D,D;AU	CL;Q	CL,F;B	G,D;A	76a,G;U	ai;ah:B	F,D;A	H,G;V	F,F;ai:A	G,80(D);A	F,D
A D,r0+24(FP)
Y

TEXT ·Fn21672(SB),$80-12
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),F;A	I,G;B	G,56a;T$4,I;A	I,52a;A(G)(F*1),F;A	F,48a;B D,(c);A I,8a;O ·gcasmFwdFn20067(SB)
B	m+0(FP),D
K	40(D),$0;R	a0;B	32(D),G
A	l0+8(FP),N
E	12(N),S;A(S)(G*1),I;T$16,N;A(N)(G*1),F;A$9131015,M;A$367,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn18831(SB)
B	m+0(FP),D
K	40(D),$0;R	a0;B	32(D),G
A	l0+8(FP),N
E	20(N),S;A(S)(G*1),I;T$24,N;A(N)(G*1),F;A$9131015,M;A$368,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn18831(SB)
B	m+0(FP),D
K	40(D),$0;R	a0;B	32(D),G
A	l0+8(FP),N
E	28(N),S;A(S)(G*1),I;T$44,N;A(N)(G*1),F;A$9131015,M;A$369,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn18831(SB)
B	m+0(FP),D
K	40(D),$0;R	a0;B	32(D),G
A	l0+8(FP),N
E	32(N),S;A(S)(G*1),I;T$48,N;A(N)(G*1),F;A$9131015,M;A$370,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn18831(SB)
B	m+0(FP),D
K	40(D),$0;R	a0;B	32(D),G
A	l0+8(FP),N
E	36(N),S;A(S)(G*1),I;T$52,N;A(N)(G*1),F;A$9131015,M;A$371,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn18831(SB)
B	m+0(FP),D
K	40(D),$0;R	a0;B	32(D),G
A	l0+8(FP),N
E	40(N),S;A(S)(G*1),I;T$56,N;A(N)(G*1),F;A$9131015,M;A$372,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn18831(SB)
B	m+0(FP),D
K	40(D),$0;X	a1;a0:
Y
a1:B	32(D),G;B	G,64a;A	52a,I;V	F,F;A$68,M;B D,(c);A I,8a;A F,12a;A M,16a;O Hp20(SB)
A	l0+8(FP),G
T$72,G;B	64a,H;A$1,(H)(G*1);B	56a,G;A	48a,N;A	N,(H)(G*1)
Y

TEXT ·Fn21726(SB),$80-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(D),G;A	80(D),N;E-16(N),S;A	S,80(D);E-4(N),S;A$0,(G)(S*1);E-8(N),P;A$0,(G)(P*1);J	I,I;R	a0;V	F,F;U	a8;a0:J	F,F;R	a1;V	F,F;U	a8;a1:
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	N,60a;A	S,68a;E-8(N),M;A	F,I;A	H,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn20075(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a6;J	D,D;R	a2;B	G,D;A	60a,N;V	F,F;U	a8;a2:B	32(G),F
A	l1+12(FP),H
E	84(H),M;A(M)(F*1),N;E	1(N),S;A	S,(F)(M*1);J	N,N;AO	a3;B	G,D;A	60a,N;V	F,F;U	a8;a3:
A	l0+8(FP),H
T$4,H;A	H,64a;A(H)(F*1),I;B	G,D;B D,(c);A I,8a;O ·gcasmFwdFn19369(SB)
B	m+0(FP),D
K	40(D),$0;R	a6;B	32(D),G;A	64a,H
A	l1+12(FP),M
A	M,(G)(H*1);A	60a,H;K	H,$4;X	a4;E-4(H),N;T$20,M;A(M)(G*1),M;A	N,N;A	M,(G)(N*1);a4:A	68a,M;A(M)(G*1),M;J	M,M;X	a7;E	12(M),N;A(N)(G*1),N;B	·_consts+1136(SB),S;A(G)(S*1),S;J	N,N;A$1,P;A$-1,W;u	W,P;K	S,N;R	a9;E	4(M),S;A(S)(G*1),S;B	·_consts+1144(SB),Z;A(Z)(G*1),Z;K	Z,S;AS	a9;J	N,N;A$1,N;u	N,W;K	Z,S;AO	aa;J	S,S;AR	a5;A	M,M;A(M)(G*1),M;B	·_consts+1152(SB),N;A(N)(G*1),N;E(M)(S*4),M;E-4(M),M;E(N)(S*4),N;E-4(N),N;t	S;U	ac;a5:V	P,P;U	a9;a6:V	D,D
A D,r0+24(FP)
Y
a7:B D,(c);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;R	a6;A$9126541,I;A$167,F;A$8499211,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;R	a6;A$57,I;A$158,F;V	M,M;A	M,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;R	a6;B	G,D;A	60a,N;V	F,F;a8:A	N,80(D);A	F,D
A D,r0+24(FP)
Y
a9:J	P,P;AR	a7
A	l0+8(FP),I
A	l2+16(FP),F
B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn21734(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a6;A	60a,N;A	D,F;B	G,D;U	a8;aa:A	W,P;U	a9;ab:T$-4,M;T$-4,N;ac:A	M,Z;A(Z)(G*1),Z;A	N,d;A(d)(G*1),d;K	d,Z;AH	a9;AT	aa;AF	S;K	S,$2;AN	ab;V	P,P;U	a9

TEXT ·Fn21759(SB),$96-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
A	80(D),G;A	96(D),N;A	G,S;r	N,G;K	G,$65536;AN	a0;O Hp13(SB);U	ai;a0:E-32(S),G;A	G,80(D);J$7,F;R	a1;V	F,F;U	af;a1:J	I,I;R	a2;V	F,F;U	af;a2:
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
B D,(c);O ·gcasmFwdFn18877(SB);C 8a,D
B	m+0(FP),F
K	40(F),$0;R	ad;J	D,D;R	a3;B	F,D;V	F,F;U	af;a3:A	D,84a
A	l1+12(FP),N
J$132,N;R	a4;J$3,N;X	aa;U	a6;a4:
A	l0+8(FP),I
V	M,M;A	M,H;A	D,G;B	F,D;A	G,F;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn18182(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	ad
A	l1+12(FP),N
J$3,N;X	a8;J	D,D;R	a5;V	D,D;U	ac;a5:A	84a,D;B	G,F;a6:l$1,N
A	l0+8(FP),I
V	M,M;A	M,H;A	D,G;B	F,D;A	G,F;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn18183(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;R	ad;J	D,D;R	a7;V	D,D;U	ac;a7:A	84a,D;B	G,F;U	aa;a8:J	D,D;R	a9;V	D,D;U	ac;a9:A	84a,D;B	G,F;aa:A	D,I;B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn18887(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	ad;J	D,D;R	ab;B	F,G;V	D,D;U	ac;ab:B	64(F),H
A	l2+16(FP),M
C	M,M;j	H,M;y	ah;B	56(F),H;AA$4,M;B(H)(M*1),N;B	8(H)(M*1),G;B	Ty4(SB),I;j	N,I;R	ag;A	D,76a;B(G),H;A	D,I;B	F,D
A	l3+20(FP),F
n$-40;O	H;n$40
B	m+0(FP),H
K	40(H),$0;R	ad;A	D,72a;B	H,D;A	76a,I;B D,(c);A I,8a;O ·gcasmFwdFn18936(SB)
B	m+0(FP),D
K	40(D),$0;R	ad;B	D,G;A	72a,D;ac:A	D,80a;B	G,D;A	84a,I;B D,(c);A I,8a;O ·gcasmFwdFn18878(SB)
B	m+0(FP),F
K	40(F),$0;X	ae;ad:V	D,D
A D,r0+24(FP)
Y
ae:B	F,D;A	80a,F;af:T$32,80(D);A	F,D
A D,r0+24(FP)
Y
ag:B	N,D;B	Ty1(SB),F;O	Tsig(SB);ah:O	Tbnd(SB);ai:U	ai

TEXT ·Fn218(SB),$72-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	80(D),H;A	H,56a;E-32(H),N;A	N,80(D);E	28(I),S;A(S)(G*1),S;E	24(I),P;Q(G)(P*1),P;B	·_consts(SB),W;A(W)(G*1),W;E-28(H),Z;A	W,(G)(Z*1);A	N,W;E-4(H),Z;A	Z,(G)(W*1);E-24(H),W;E-8(H),Z;A	Z,(G)(W*1);E-20(H),W;E-12(H),Z;A	Z,(G)(W*1);E	16(I),G;K	P,$8;A$0,F;Ac	G,F;A	S,I;A$8603560,M;A	N,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn11539(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a0;K	D,$-1;X	a4;B	32(G),N;A	56a,S;E-4(S),P;A	P,60a;A(P)(N*1),I;E-8(S),P;A(P)(N*1),F;T$-12,S;A(S)(N*1),M;B	G,D;V	H,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn219(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;X	a1;a0:
Y
a1:B	32(G),F;J	D,D;X	a2;A	60a,D;A(F)(D*1),D;A(D)(F*1),D;A	D,I;t(F)(I*1)
A	l1+12(FP),I
A	I,H;A	D,(F)(H*1);A$776,D;U	a3;a2:
A	l1+12(FP),I
A$2,D;a3:T$8,I;A	D,(F)(I*1);a4:A	56a,D;A	D,80(G)
Y

TEXT ·Fn2195(SB),$96-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	80(D),M;A	M,60a;E-16(M),H;A	H,80(D);E-4(M),N;A	N,84a;A$0,(G)(N*1);E	28(I),N;A(N)(G*1),I;A	H,N;E-4(M),S;A	S,(G)(N*1);A$8391991,F;A	H,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a3;K	D,$-1;X	a4;B	32(G),F
A	l0+8(FP),H
T$16,H;A	H,80a;A(H)(F*1),I;T$-80,I;B	G,D;B D,(c);A I,8a;O ·gcasmFwdFn1984(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),G;A	80a,H;A(H)(G*1),H;E-4(H),N;Q(N)(G*1),N;K	N,$1;R	a0;E-32(H),N;B(N)(G*1),N;B	·_consts+88(SB),S;B	N,(G)(S*1);E-40(H),N;B(N)(G*1),N;B	·_consts+96(SB),S;B	N,(G)(S*1);E-48(H),N;B(N)(G*1),N;B	·_consts+104(SB),S;B	N,(G)(S*1);E-56(H),N;B(N)(G*1),N;B	·_consts+112(SB),S;B	N,(G)(S*1);E-64(H),N;B(N)(G*1),N;B	·_consts+120(SB),S;B	N,(G)(S*1);E-72(H),N;B(N)(G*1),N;B	·_consts+128(SB),S;B	N,(G)(S*1);E-24(H),N;B(N)(G*1),N;B	·_consts+136(SB),S;B	N,(G)(S*1);E-16(H),N;B(N)(G*1),N;B	·_consts+144(SB),S;B	N,(G)(S*1);E-8(H),N;A(N)(G*1),N;B	·_consts+152(SB),S;A	N,(G)(S*1);A$1263,F;U	a1;a0:A$1262,F;a1:A	84a,N;A(G)(N*1),N;A(N)(G*1),N;E	20(N),S;A(S)(G*1),S;J	S,S;X	a2;A	F,68a;E	8(N),P;T$16,N;T$-80,H;A	H,76a;A(P)(G*1),P;A	P,56a;A(N)(G*1),N;U	a6;a2:B	D,G;U	a4;a3:
Y
a4:A	60a,D;A	D,80(G)
Y
a5:A	P,W;z$2,W;l$16,W;r	W,N;T$32,N;AF	S;a6:E	8(N),W;A	W,W;Q(G)(W*1),W;J	W,W;X	a7;A	N,72a;A	S,64a;A	H,H;A(G)(H*1),I;A	F,M;A	N,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn1987(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),G;A	68a,F;A	76a,H;A	72a,N;A	64a,S;A	56a,P;a7:K	S,$1;R	a5;B	D,G;U	a4

TEXT ·Fn22079(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),I
A	80(D),G;E-16(G),H;B	32(D),M;A	H,80(D);J	I,I;X	a0;A	I,N;A(N)(M*1),M;J	M,M;X	a0
B	D,m+0(FP)
A	G,52a;A	H,68a;V	F,F;U	a3;a0:A$1,F;a1:A	G,80(D);A	F,D
A D,r0+16(FP)
Y
a2:A	D,F;A	M,I;B	G,D;A	H,M;a3:A	M,60a;A	I,64a;A	F,56a;A$8872313,I;A	M,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn37990(SB);C 16a,D;J	D,D;X	a4;A	56a,D;U	a5;a4:A	56a,G;J	G,G;R	a8;A	64a,D;a5:
B	m+0(FP),G
B	32(G),H;A	64a,M;T$20,M;A	M,N;A(N)(H*1),H;J	H,H;R	a2;J	D,D;R	a6;B	G,D;A	52a,G;U	a0;a6:A	D,I;A$16,F;B	G,D;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn18902(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a9;J	D,D;X	a7;B	G,D;A	52a,G;U	a0;a7:B	G,D;A	52a,G;V	F,F;U	a1;a8:
B	m+0(FP),D
B D,(c);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;R	a9;A$9109143,I;A$38,F;A$8676226,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;R	a9;B	32(D),G;A	68a,H;A	H,N;A	60a,S;A	S,(G)(N*1);A$57,I;A$252,F;A$9040380,M;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;X	aa;a9:V	D,D
A D,r0+16(FP)
Y
aa:B	G,D;A	52a,G;V	F,F;U	a1

TEXT ·Fn22113(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),I
A	80(D),G;E-16(G),H;B	32(D),M;A	H,80(D);J	I,I;X	a0;A	I,N;A(N)(M*1),M;J	M,M;X	a0
B	D,m+0(FP)
A	G,52a;A	H,68a;V	F,F;U	a3;a0:A$1,F;a1:A	G,80(D);A	F,D
A D,r0+16(FP)
Y
a2:A	D,F;A	M,I;B	G,D;A	H,M;a3:A	M,60a;A	I,64a;A	F,56a;A$8872313,I;A	M,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn37990(SB);C 16a,D;J	D,D;X	a4;A	56a,D;U	a5;a4:A	56a,G;J	G,G;R	a8;A	64a,D;a5:
B	m+0(FP),G
B	32(G),H;A	64a,M;T$20,M;A	M,N;A(N)(H*1),H;J	H,H;R	a2;J	D,D;R	a6;B	G,D;A	52a,G;U	a0;a6:A	D,I;A$16,F;B	G,D;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn18902(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a9;J	D,D;X	a7;B	G,D;A	52a,G;U	a0;a7:B	G,D;A	52a,G;V	F,F;U	a1;a8:
B	m+0(FP),D
B D,(c);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;R	a9;A$9109233,I;A$38,F;A$8676327,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;R	a9;B	32(D),G;A	68a,H;A	H,N;A	60a,S;A	S,(G)(N*1);A$57,I;A$252,F;A$9040380,M;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;X	aa;a9:V	D,D
A D,r0+16(FP)
Y
aa:B	G,D;A	52a,G;V	F,F;U	a1

TEXT ·Fn22116(SB),$40-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(D),G;A	F,N;B(G)(N*1),N;T$8,F;B(F)(G*1),F;B	F,8a;E	52(I),S;E	48(I),P;E	40(I),W;A	I,Z;E	44(I),d;E	32(I),q;A	q,4a;B$8387220255154660723,q;XORQ	F,q;B	q,24a;E	24(I),D;A	D,0a;B$7816392313619706465,q;XORQ	N,q;B	q,16a;E	16(I),D;B$7237128888997146477,q;XORQ	F,q;T$8,I;B$8317987319222330741,F;XORQ	N,F;J	H,H;A$4,N;u	H,N;A	N,(G)(S*1);J	M,M;A$2,H;u	M,H;A	H,(G)(P*1);A$0,(G)(W*1);B$0,(G)(Z*1);A(G)(d*1),H;J	H,H;A$16,M;u	H,M;A	M,(G)(d*1);A	4a,H;B	24a,N;B	N,(G)(H*1);A	0a,H;B	16a,N;B	N,(G)(H*1);B	q,(G)(D*1);B	F,(G)(I*1);K	M,$16;R	a0;B$7237128888997146499,F;B	8a,I;XORQ	I,F;B	F,(G)(D*1);a0:A$1,D
A D,r0+24(FP)
Y

TEXT ·Fn22127(SB),$112-44
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),P
C l7+36(FP),W
A	80(D),G;A	G,92a;E-16(G),S;T$-4,G;k	32(D),G;A	S,80(D);A	I,(G);E	7(M),G;s$3,G;K	H,G;A	H,S;Aj	G,H;J	M,M;AJ	S,H;K	N,H;Al	H,N;A	N,100a;A	N,I;A$9130260,F;A$161,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18826(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a2;J	D,D;R	a0;V	D,D;U	a4;a0:A	D,96a;B	32(G),W
A	l0+8(FP),I
E	64(I),Z;A(W)(Z*1),H;A	92a,S;T$-4,S;A	D,F;A	100a,M
A	l5+28(FP),N
A$4,P;B	G,D;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;A S,28a;A P,32a;O ·gcasmFwdFn22128(SB);C 40a,D
B	m+0(FP),G
K	40(G),$0;R	a2;J	D,D;X	a1;B	32(G),F
A	l1+12(FP),I
A	I,I;A	96a,H;A	H,(F)(I*1);A	100a,D;U	a4;a1:B	G,D;A	96a,I;A	100a,F;A$9130260,M;A$177,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn18836(SB)
B	m+0(FP),D
K	40(D),$0;R	a2;B D,(c);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;R	a2;A$9130260,I;A$178,F;A$9072150,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;R	a2;A$57,I;A$191,F;V	M,M;A	M,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;X	a3;a2:V	D,D
A D,r0+40(FP)
Y
a3:V	D,D;a4:A	92a,F;A	F,80(G)
A D,r0+40(FP)
Y

TEXT ·Fn22301(SB),$88-36
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),N
B	32(D),G;A	80(D),S;A	S,76a;E-80(S),P;A	P,80(D);E	12(I),P;A(G)(P*1),P;K	P,$32768;X	a1;E	340(I),P;A(P)(G*1),P;K	N,P;A$0,W;u	P,W;J	W,W;X	a0;V	F,F;U	a4;a0:E	8(I),S;A(S)(G*1),G;A	H,I;A	M,H;A	F,M;A	N,F;A	G,N;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn17808(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;R	a5;A	76a,S;A	D,F;B	G,D;U	a4;a1:
A	I,l0+8(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
E-48(S),H;E-32(S),N;A$-1,(G)(N*1);E-36(S),N;A	M,(G)(N*1);E-40(S),M;A	F,(G)(M*1);E-44(S),M;A$5,(G)(M*1);A	H,M;A$8909969,(G)(M*1);E-68(S),M;E-52(S),N;A$0,(G)(N*1);E-60(S),P;B$0,(G)(P*1);A	M,M;B$0,(G)(M*1);A(N)(G*1),M;E-12(S),N;A	M,(G)(N*1);B(P)(G*1),M;E-20(S),N;B	M,(G)(N*1);E-68(S),M;B(M)(G*1),M;E-28(S),N;B	M,(G)(N*1);A	H,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn22302(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a5;J	D,D;R	a2;B	G,D;A	76a,S;V	F,F;U	a4;a2:B	32(G),H
A	l0+8(FP),N
T$336,N;A(N)(H*1),I;B	G,D
A	l3+20(FP),F
A	l4+24(FP),M
B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17992(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a5;J	D,D;AO	a3;B	G,D;A	76a,S;V	F,F;U	a4;a3:B	G,D
A	l0+8(FP),I
B D,(c);A I,8a;O ·gcasmFwdFn22303(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a5;A	76a,S;A	D,G;B	F,D;A	G,F;a4:A	S,80(D);A	F,D
A D,r0+32(FP)
Y
a5:V	D,D
A D,r0+32(FP)
Y

TEXT ·Fn22458(SB),$64-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(D),G;E	84(I),N;A(N)(G*1),N;K	N,$3;R	a2;J	F,F;X	a0;A$188,F;A$168,G;U	ad;a0:J	H,H;X	a1;A$188,F;A$168,G;U	ad;a1:A$1,D;U	ah;a2:K	N,$5;R	a8;K	H,$672;R	a3;A$52,F;U	a6;a3:K	H,$673;R	a4;A$54,F;U	a6;a4:K	H,$674;R	a5;A$53,F;U	a6;a5:K	H,$64;A$51,F;A$-1,G;u	G,F;a6:K	F,$-1;X	a7;A$1,D;U	ah;a7:A$194,F;A$170,G;U	ad;a8:K	N,$6;R	ag;E	152(I),H;A(G)(H*1),H;K	H,$-1;R	a9;A$1,D;U	ah;a9:J	F,F;X	aa
A	I,l0+8(FP)
A	M,l2+16(FP)
E	20(I),H;A(H)(G*1),I;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn18072(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	ae;J	D,D;X	ac;B	32(G),H;B	G,D
A	l0+8(FP),I
A	l2+16(FP),M
B	H,G;aa:J	M,M;R	ab;A$1,D;U	ah;ab:E	88(I),H;A(G)(H*1),I;A	M,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn18072(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	ae;J	D,D;X	ac;A$1,D;U	ah;ac:B	G,D;A$203,F;A$174,G;ad:A	G,52a;A	F,48a;B D,(c);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;R	ae;A$9129927,I;A	48a,F;A$8859004,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;R	ae;A$57,I;A	52a,F;V	M,M;A	M,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;X	af;ae:V	D,D
A D,r0+24(FP)
Y
af:V	D,D;U	ah;ag:A$1,D;ah:
A D,r0+24(FP)
Y

TEXT ·Fn2248(SB),$48-32
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B l2+16(FP),M
B	32(D),G;A	80(D),H;E-16(H),N;A	N,80(D);A	F,S;Q(S)(G*1),S;AE$3,S;AH	a6;E	6(F),S;Q(S)(G*1),S;E-1(S),P;C	P,P;j	P,$60;AT	a3;Ad ·Fn2248_jt74(SB),F;U(F)(P*8);f$0x0F;f$0x1F;f$0x80;AC$0xA836E952;f$0x0F;f$0x1F;f$0x80;AC$0x57C916AD;U a0;f$0x0F;f$0x1F;f$0x80;AC$0xA833CE16;f$0x0F;f$0x1F;f$0x80;AC$0x57CC31E9;U a1;f$0x0F;f$0x1F;f$0x80;AC$0xF6CE3D75;f$0x0F;f$0x1F;f$0x80;AC$0x0931C28A;U a6;f$0x0F;f$0x1F;f$0x80;AC$0xA833D9FB;f$0x0F;f$0x1F;f$0x80;AC$0x57CC2604;U a2;f$0x0F;f$0x1F;f$0x80;AC$0xF6E51CF7;f$0x0F;f$0x1F;f$0x80;AC$0x091AE308;U a3;a0:AB	DIB,M;U	a6;a1:AK	M,M;U	a6;a2:C	M,M;U	a6;a3:E	40(I),M;Q(M)(G*1),M;AE$6,M;AH	a4;A$4294967295,M;U	a6;a4:
B	D,m+0(FP)
A	H,36a;A	N,H;A	S,(G)(H*1);A$9770001,I;A	N,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn2297(SB)
B	m+0(FP),G
K	40(G),$0;R	a5;B	G,D;A	36a,H;A$4294967295,M;U	a6;a5:V	D,D
B D,r0+24(FP)
Y
a6:A	H,80(D);B	M,D
B D,r0+24(FP)
Y

TEXT ·Fn22574(SB),$104-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(D),G;A	80(D),N;E-96(N),S;A	S,80(D);E-84(N),S;A$0,(G)(S*1);J	I,I;R	a0;B	D,G;A	N,I;V	D,D;U	ab;a0:E	328(I),P;A(G)(P*1),W;J	W,W;R	a1;B	D,G;A	N,I;V	D,D;U	ab;a1:
B	D,m+0(FP)
A	M,l2+16(FP)
A	N,76a;J	F,F;R	a2;E	8(I),F;A(F)(G*1),I;B D,(c);A I,8a;O ·gcasmFwdFn17710(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a7;B	32(F),G;A	76a,I;B	G,H;B	F,G;B	H,F;U	aa;a2:
A	I,l0+8(FP)
A	F,l1+12(FP)
A	H,l3+20(FP)
A	S,92a;A	P,88a;B D,(c);A I,8a;O ·gcasmFwdFn22573(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a7;J	D,D;R	a3;B	F,G;A	76a,I;V	D,D;U	ab;a3:B	32(F),G;A	88a,H;A(H)(G*1),I;A	76a,M;E-80(M),G;A	G,84a;T$-84,M;B	F,D;A	G,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17994(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a7;J	D,D;R	a4;A	76a,I;V	D,D;U	ab;a4:B	32(G),F
A	l0+8(FP),H
T$8,H;A	H,88a;A(H)(F*1),I;A	92a,H;A(H)(F*1),F;A	F,80a;B	G,D;B D,(c);A I,8a;O ·gcasmFwdFn17710(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a7
A	l3+20(FP),G
K	D,G;y	a5;B	F,G;A	76a,I;V	D,D;U	ab;a5:B	32(F),G
A	l0+8(FP),S
T$332,S;A(S)(G*1),S;A	80a,P;K	S,P;A$0,W;u	S,W;J	W,W;X	a6;B	F,G;A	76a,I;V	D,D;U	ab;a6:A	88a,S;A(S)(G*1),N;A	76a,H;T$-4,H;B	F,D;A	84a,I;A	P,F
A	l1+12(FP),M
B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn22563(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;X	a8;a7:V	D,D
A D,r0+24(FP)
Y
a8:J	D,D;AO	a9;A	76a,I;V	D,D;U	ab;a9:B	32(G),F;A	76a,I;E-4(I),H;A(H)(F*1),D;aa:
A	l2+16(FP),H
A	H,H;A	D,(F)(H*1);A$1,D;ab:A	I,80(G)
A D,r0+24(FP)
Y

TEXT ·Fn22773(SB),$192-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(D),G;A	I,H;B	H,160a;A(H)(G*1),N;J	N,N;X	a3
A	M,l2+16(FP)
B	G,168a;A	N,88a;E-8(N),S;Aq	S;E(N)(I*1),P;E	4(P),P;K	M,S;AH	a1
A	F,l1+12(FP)
J	S,S;X	a0;A	P,I;A	S,M;B D,(c);A I,8a;A F,12a;A M,16a;O Hp12(SB)
B	m+0(FP),D
B	168a,G
A	l0+8(FP),I
B	160a,H;a0:A$0,(G)(H*1);A	80(D),F;A	F,108a;E-144(F),H;A	H,100a;A	H,80(D);E	20(I),H;A	H,52a;E	12(I),H;A	H,48a;E	20(I),M;A	M,156a;Q(M)(G*1),N;E	12(I),S;A	S,152a;Q(S)(G*1),P;E	4(I),W;E	8(I),Z;A	Z,Z;A(Z)(G*1),Z;A	Z,84a;A	W,W;A(W)(G*1),W;A	W,80a;l$159,P;AM$64,P;v	R10B,(G)(S*1);l$159,N;AM$32,N;v	R8B,(G)(M*1);E-4(F),M;A	M,148a;E-8(F),N;A	N,144a;E-16(F),N;A	N,140a;E	24(I),N;A	N,136a;E-16(F),N;A	N,132a;A	W,(G)(N*1);E-12(F),N;A	N,128a;E	16(I),S;A	S,124a;T$-8,F;A	F,120a;A	W,(G)(F*1);A	Z,(G)(N*1);A	Z,(G)(M*1);A	H,I;B D,(c);A I,8a;O ·gcasmFwdFn20470(SB)
B	m+0(FP),D
A	48a,I;A	100a,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn20471(SB)
B	m+0(FP),D
A	144a,I;A	100a,F;A$1,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn20497(SB)
B	m+0(FP),D
A	52a,I;B D,(c);A I,8a;O ·gcasmFwdFn20470(SB)
B	m+0(FP),D
A	52a,I;A	100a,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn20471(SB)
B	m+0(FP),D
A	140a,I;A	100a,F;A$1,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn20497(SB)
B	m+0(FP),D
B	32(D),G;A	148a,F;A(F)(G*1),F;A	84a,H;V	H,F;A	136a,M;A	F,(G)(M*1);A	132a,F;A(F)(G*1),F;A	80a,M;V	M,F;A	156a,N;A	F,(G)(N*1);A	128a,F;A(F)(G*1),F;V	H,F;A	124a,H;A	F,(G)(H*1);A	120a,F;A(F)(G*1),F;V	M,F;A	152a,H;A	F,(G)(H*1);A	108a,F;A	F,80(D)
A	l1+12(FP),F
A	88a,H;r	H,F;T$8,F
A	l2+16(FP),M
E(H)(M*1),M;E-8(M),M
A	l0+8(FP),I
B	160a,H;U	a3;a1:J	M,M;X	a2;A	P,I;B D,(c);A I,8a;A F,12a;A M,16a;O Hp12(SB);B	168a,G;B	160a,H
A	l2+16(FP),M
A	88a,N;a2:E(M)(N*1),F;U	a5;a3:A	M,N;l$-8,N;J	N,N;X	a4;A	M,64a;A	N,60a;A	F,68a;A	80(D),S;A	S,104a;E-144(S),P;A	P,96a;A	P,80(D);E	20(I),W;A	W,156a;E	12(I),Z;A	Z,152a;E	20(I),d;A	d,116a;E	12(I),q;A	q,112a;Q(G)(W*1),H;Q(G)(Z*1),M;B	D,176a;V	D,D;A	D,56a;B	176a,D;U	a8;a4:l$7,M;J	M,M;X	a6;A	M,92a;B	G,168a;T$4,I;T	N,F;B D,(c);A I,8a;A F,12a;A M,16a;O Hp12(SB);B	160a,H;A	92a,F;B	168a,G;a5:A	F,(G)(H*1);a6:A$1,D
A D,r0+24(FP)
Y
a7:
A	l0+8(FP),I
A	N,W;A	M,Z;A	112a,q;A	S,56a;A	H,M;A	G,H;A	104a,S;B	F,G;A	68a,F;a8:A	56a,N;E(F)(N*1),P;E(F)(N*1),F;E	4(F),F;A	F,F;A(F)(G*1),F;A	F,76a;A	P,N;A(N)(G*1),N;A	N,72a;l$159,M;AM$64,M;v	DIB,(G)(Z*1);l$159,H;AM$32,H;v	SIB,(G)(W*1);E-16(S),H;A	H,148a;A	N,(G)(H*1);E-12(S),H;A	H,136a;E-8(S),M;A	M,144a;E-16(S),M;A	M,140a;E-4(S),M;A	M,132a;E	24(I),P;A	P,128a;E	16(I),P;A	P,124a;T$-8,S;A	S,120a;A	N,(G)(S*1);A	F,(G)(H*1);A	F,(G)(M*1);A	q,I;B D,(c);A I,8a;O ·gcasmFwdFn20470(SB)
B	m+0(FP),D
A	112a,I;A	96a,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn20471(SB)
B	m+0(FP),D
A	144a,I;A	96a,F;A$1,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn20497(SB)
B	m+0(FP),D
A	116a,I;B D,(c);A I,8a;O ·gcasmFwdFn20470(SB)
B	m+0(FP),D
A	116a,I;A	96a,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn20471(SB)
B	m+0(FP),D
A	140a,I;A	96a,F;A$1,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn20497(SB)
B	m+0(FP),D
B	32(D),F;A	132a,G;A(G)(F*1),G;A	76a,H;V	H,G;A	128a,M;A	G,(F)(M*1);A	148a,G;A(G)(F*1),G;A	72a,M;V	M,G;A	156a,N;A	G,(F)(N*1);A	136a,S;A(S)(F*1),S;V	H,S;A	124a,H;A	S,(F)(H*1);A	120a,H;A(H)(F*1),H;V	M,H;A	152a,M;A	H,(F)(M*1);A	56a,S;T$8,S;A	60a,P;K	P,S;AT	a7;A	104a,S;A	S,80(D)
A	l0+8(FP),I
B	160a,H;A	64a,M;A	P,N;B	F,G;A	68a,F;U	a4

TEXT ·Fn22804(SB),$96-36
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),N
C l5+28(FP),S
A	80(D),G;A	96(D),P;A	G,W;r	P,G;K	G,$65536;AN	a0;O Hp13(SB);U	aa;a0:B	32(D),G;E-48(W),P;A	P,80(D);E-16(W),Z;B$0,(G)(Z*1);E-24(W),Z;B$0,(G)(Z*1);E-32(W),Z;B$0,(G)(Z*1);E-40(W),d;B$0,(G)(d*1);A	P,q;B$0,(G)(q*1);J	H,H;R	a1;V	F,F;U	a7;a1:J	N,N;R	a2;V	F,F;U	a7;a2:
B	D,m+0(FP)
A	I,l0+8(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
A	S,l5+28(FP)
A	W,76a;A	P,64a;A	Z,72a;A	d,68a;B	q,80a;A	N,I;A$9135620,F;A$306,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18827(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a5;J	D,D;R	a3;B	G,D;A	76a,W;V	F,F;U	a7;a3:A	D,60a
A	l0+8(FP),I
A	D,F
A	l4+24(FP),M
A	l5+28(FP),H
B	G,D;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn22798(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a5;J	D,D;X	a4;B	32(G),H;A	72a,N;A$-1,(H)(N*1);A	76a,N;E-36(N),S
A	l4+24(FP),P
A	P,(H)(S*1);A	68a,S;A	60a,P;A	P,(H)(S*1);E-44(N),S;A$5,(H)(S*1);B	80a,S;A$8581150,(H)(S*1);B	64(G),H
A	l3+20(FP),S
C	S,S;j	H,S;y	a9;B	56(G),H;AA$4,S;B(H)(S*1),D;B	8(H)(S*1),H;B	Ty10(SB),I;j	D,I;R	a8;B(H),N;B	G,D
A	l2+16(FP),I
A$2,F;A	64a,M;B	H,G;n$-32;O	N;n$32
B	m+0(FP),H
K	40(H),$0;R	a5;A	D,56a;B	H,D;A	60a,I;A$9135620,F;A$318,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;R	a5;B	G,D;A	76a,W;A	56a,F;U	a7;a4:B	G,D;A	60a,I;A$9135620,F;A$310,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;X	a6;a5:V	D,D
A D,r0+32(FP)
Y
a6:B	G,D;A	76a,W;V	F,F;a7:A	W,80(D);A	F,D
A D,r0+32(FP)
Y
a8:B	Ty1(SB),F;O	Tsig(SB);a9:O	Tbnd(SB);aa:U	aa

TEXT ·Fn22907(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),I
A	80(D),G;E-16(G),H;B	32(D),N;A	H,80(D);J	I,I;R	a0;V	F,F;U	a8;a0:
B	D,m+0(FP)
A	G,52a;A	I,S;A(N)(S*1),S;J	S,S;X	a5
A	I,l0+8(FP)
A	S,64a;E	136(I),H;B(N)(H*1),H;AW	H,H;AR	a1;A	I,F;A	S,I;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn22910(SB)
B	m+0(FP),D
K	40(D),$0;R	a6
A	l0+8(FP),I
a1:B D,(c);A I,8a;O ·gcasmFwdFn22911(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a6;A	D,60a;B	F,D
A	l0+8(FP),I
B D,(c);A I,8a;O ·gcasmFwdFn22850(SB)
B	m+0(FP),D
K	40(D),$0;R	a6;A	60a,F;J	F,F;R	a2;B	32(D),G;A	64a,I;E	87(I),H;Q(G)(H*1),G;J	G,G;R	a3;V	F,F;U	a4;a2:A	64a,I;a3:B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn22912(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a6;A	64a,I;A	D,F;B	G,D;a4:A	F,56a;B D,(c);A I,8a;O ·gcasmFwdFn22925(SB)
B	m+0(FP),F
K	40(F),$0;R	a6;B	F,D;A	52a,G;A	56a,F;U	a8;a5:A	H,68a;A$21,I;A$8491375,F;V	M,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn22847(SB)
B	m+0(FP),D
K	40(D),$0;R	a6;B	32(D),G;A	52a,H;E-8(H),N;A$9116851,(G)(N*1);T$-12,H;A$93796,(G)(H*1);A	68a,M;A	M,H;A$8900726,(G)(H*1);A$21,I;A$9158234,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn22847(SB)
B	m+0(FP),G
K	40(G),$0;X	a7;a6:V	D,D
A D,r0+16(FP)
Y
a7:B	G,D;A	52a,G;A$21,F;a8:A	G,80(D);A	F,D
A D,r0+16(FP)
Y

TEXT ·Fn23131(SB),$40-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
A	80(D),M;A	96(D),H;A	M,N;r	H,N;K	N,$65536;AN	a0;O Hp13(SB);U	a9;a0:B	32(D),H;E-48(M),N;A	N,80(D);E	8(I),S;A(S)(H*1),S;E	28(S),P;Q(P)(H*1),P;K	P,$1;y	a1;A$1,G;U	a4;a1:T$29,S;Q(S)(H*1),S;J	S,S;X	a2;V	G,G;U	a4;a2:E-16(M),S;B$1,(H)(S*1);E-32(M),S;A$1,(H)(S*1);B	·_consts+1160(SB),P;A(P)(H*1),P;E-24(M),W;t	P;E	12(I),Z;A	N,d;E-32(M),q;C	P,P;B	P,(H)(W*1);A(Z)(H*1),P;A	q,(H)(d*1);B	·_consts+1168(SB),W;k	W,H;C(H),H;B	64(D),W;j	W,H;y	a8;B	56(D),W;AA$4,H;B(W)(H*1),Z;B	8(W)(H*1),G;B	Ty10(SB),H;j	Z,H;R	a7
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,24a;A	S,28a;B(G),H;A	P,I;A$7,F;A	N,M;O	H
B	m+0(FP),H
K	40(H),$0;R	a6;B	32(H),F;J	D,D;X	a3;B	·_consts+336(SB),G;A(G)(F*1),G
A	l0+8(FP),I
T$20,I;A	G,(F)(I*1);B	H,D;A	24a,M;V	G,G;B	F,H;A$3594,I
A	l1+12(FP),F
U	a5;a3:A	28a,G;g(F)(G*1),G;K	G,$2;AU	DL;Q	DL,G;B	H,D;A	24a,M;B	F,H
A	l1+12(FP),F
a4:V	I,I;a5:A	F,F;A	G,(H)(F*1);A	M,80(D);A	I,D
A D,r0+16(FP)
Y
a6:V	D,D
A D,r0+16(FP)
Y
a7:B	Z,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a8:O	Tbnd(SB);a9:AP	D,D;U	a9

TEXT ·Fn23224(SB),$48-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),H;E	356(I),M;A(M)(H*1),M;K	M,F;y	a0;E	348(I),M;A(M)(H*1),M;K	M,F;y	a7;E	352(I),M;A(M)(H*1),M;K	M,F;y	a6;a0:
B	D,m+0(FP)
E	528(I),M;A(M)(H*1),M;J	M,M;R	a3;J	F,F;X	a2;B	·_consts+1176(SB),M;A(M)(H*1),M;J	M,M;X	a1;B	·_consts+1184(SB),M;k	M,H;C(H),H;B	64(D),M;j	M,H;y	ab;B	56(D),M;AA$4,H;B(H)(M*1),N;B	8(H)(M*1),G;B	Ty8(SB),I;j	N,I;R	aa
A	F,l1+12(FP)
B(G),H;A	F,I;n$-16;O	H;n$16
B	m+0(FP),F
K	40(F),$0;R	a4;B	32(F),H;B	·_consts+1200(SB),M;r	D,(H)(M*1);B	·_consts+1208(SB),M;AF(H)(M*1);B	F,D
A	l1+12(FP),F
a1:k	·_consts+1192(SB),H;C(H),H;B	64(D),M;j	M,H;y	a9;B	56(D),M;AA$4,H;B(H)(M*1),N;B	8(H)(M*1),G;B	Ty2(SB),I;j	N,I;R	a8;B(G),H;A	F,I;n$-16;O	H;n$16
B	m+0(FP),F
K	40(F),$0;R	a4;a2:
Y
a3:B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn22852(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:
Y
a5:
Y
a6:E	336(I),D;A(D)(H*1),G;A	F,I;A	G,(H)(I*1);A	F,(H)(D*1)
Y
a7:E	344(I),D;A(D)(H*1),G;A	F,I;A	G,(H)(I*1);A	F,(H)(D*1)
Y
a8:B	N,D;B	Ty1(SB),F;O	Tsig(SB);a9:O	Tbnd(SB);aa:B	N,D;B	Ty1(SB),F;O	Tsig(SB);ab:O	Tbnd(SB);AP	D,D

TEXT ·Fn23236(SB),$80-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
AI	AL,(D);J	I,I;R	a0;V	D,D;U	a8;a0:B	32(D),G;E	8(I),H;Q(H)(G*1),H;K	H,$2;X	a1;V	D,D;U	a8;a1:
B	D,m+0(FP)
A	M,l2+16(FP)
E	4(I),H;A(H)(G*1),H;A	H,60a;A	I,N;A(N)(G*1),N;E	4(H),S;A	N,(G)(S*1);K	F,$2;R	a2;E	8(H),N;A(N)(G*1),I;J	I,I;X	a2
A	F,l1+12(FP)
V	F,F;A	F,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn22964(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a5;J	D,D;R	a8;B	32(G),H;B	G,D
A	l1+12(FP),F
A	l2+16(FP),M
B	H,G;A	60a,H;a2:A	H,H;B	H,64a;A(G)(H*1),I;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn23191(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a5;J	D,D;R	a8
A	l2+16(FP),F
J	F,F;AS	a3;A	60a,I;U	a4;a3:B	32(G),F;A	60a,I;E	24(I),H;Q(H)(F*1),H;AE$4,H;AD	a4;E	48(I),H;A$0,(F)(H*1);a4:B	G,D;B D,(c);A I,8a;O ·gcasmFwdFn22938(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;X	a6;a5:V	D,D
A D,r0+24(FP)
Y
a6:B	32(F),F;A	60a,G;E	12(G),I;A(I)(F*1),I;T$56,I;A(I)(F*1),I;T$28,I;A(I)(F*1),I;A	I,H;Am$16,I;V	H,I;l$-16711936,I;s$8,I;Am$24,H;V	H,I;J	I,I;R	a7;B	64a,H;A(H)(F*1),H;T$28,H;A(H)(F*1),I;a7:T$48,G;A	I,(F)(G*1);a8:
A D,r0+24(FP)
Y

TEXT ·Fn23401(SB),$80-24
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(D),G;A	80(D),N;A	N,52a;E-32(N),S;A	S,80(D);E	8(F),S;E	16(F),P;A	P,60a;B(G)(S*1),S;C	I,W;k(G)(P*1),W;j	S,W;AT	a0
A	I,l0+8(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	I,G;A	F,I;A	G,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn23400(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a1;J	D,D;R	a4;B	32(G),H;B	G,D
A	l1+12(FP),F
A	l0+8(FP),I
A	l2+16(FP),M
A	52a,N;A	60a,P;B	H,G
A	l3+20(FP),H
a0:E-28(N),S;A	H,(G)(S*1);J	I,I;AR	a3;B(G)(P*1),S;E	4(F),P;E-12(N),W;E-16(N),Z;E-24(N),d;E-4(N),q;T(G)(P*1),S;A	S,56a;B$0,(G)(W*1);A	I,(G)(Z*1);A$0,(G)(d*1);AG$0,(G)(q*1);E-20(N),P;A	S,(G)(P*1);E-24(N),I;A	M,F;A	H,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn22862(SB)
B	m+0(FP),D
K	40(D),$0;X	a2;a1:
Y
a2:B	32(D),G;A	52a,F;E-8(F),H;A(H)(G*1),H;A	56a,M;T	M,H;A	H,H;v$0,(G)(H*1)
A	l1+12(FP),F
A	60a,P;a3:T$4,F;A(G)(F*1),F;B(G)(P*1),G;B	G,64a;E(F)(G*1),I;B D,(c);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;C	D,H;B	64a,M;k	M,H;A	60a,M;B	H,(G)(M*1);B	F,G;a4:A	52a,D;A	D,80(G)
Y

TEXT ·Fn23464(SB),$80-36
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),N
A	80(D),G;A	G,60a;E-16(G),S;A	S,68a;B	32(D),P;A	S,80(D);J	F,F;X	a1;A	F,W;A(W)(P*1),Z;E	4(F),d;A(P)(d*1),d;K	d,Z;AR	a0;E	1(Z),d;A	d,(P)(W*1);z$4,Z;E(Z)(F*1),W;E	8(W),W;A	W,W;B$0,(P)(W*1);E(Z)(F*1),W;E	16(W),W;A	W,W;B$0,(P)(W*1);U	a2;a0:A	I,G;A(P)(G*1),I;V	M,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn23509(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a4;B	32(G),P;A	60a,G
A	l0+8(FP),I
A	l3+20(FP),H
A	l2+16(FP),M
A	l4+24(FP),N
A	68a,S;A	D,F
B	m+0(FP),D
U	a2;a1:A	I,G;A(P)(G*1),I;V	F,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn23443(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a4;B	32(G),P;A	60a,G
A	l0+8(FP),I
A	l3+20(FP),H
A	l2+16(FP),M
A	l4+24(FP),N
A	68a,S;A	D,F
B	m+0(FP),D
a2:A	F,64a;J	H,H;AY	SIB;Q	SIB,H;K	N,$-1;AY	R8B;Q	R8B,N;J	H,N;R	a3;A	I,H;A(P)(H*1),H;T$181,H;Q(P)(H*1),H;J	H,H;R	a3;A	M,G;B(P)(G*1),G;A	S,H;ROLQ$32,G;B	G,(P)(H*1);A$9584328,F;A	S,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn22913(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;A	64a,F
A	l0+8(FP),I
A	l2+16(FP),M
a3:B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn23436(SB)
B	m+0(FP),G
K	40(G),$0;R	a4;A	60a,F;A	F,80(G);A	64a,D
A D,r0+32(FP)
Y
a4:V	D,D
A D,r0+32(FP)
Y

TEXT ·Fn23835(SB),$64-12
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),G;E	8(I),H;A(H)(G*1),H;E	16(H),M;k	G,M;AK(M),M;J	M,M;AN	a0;E	8(H),F;A(F)(G*1),F;U	a1;a0:
A	I,l0+8(FP)
V	F,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn23012(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a7;B	32(G),H
A	l0+8(FP),I
A	D,F;B	H,G
B	m+0(FP),D
a1:J	F,F;X	a6;E	24(F),H;B(G)(H*1),H;AW	H,H;AR	a6;E	32(F),M;Q(G)(M*1),M;J	M,M;X	a2;A	F,M;T$8,F;w(G)(F*1),X0;B	X0,F;k	F,F;w(G)(M*1),X1;B$-9007199254740992,M;j	M,F;y	a3;ADDSD	X0,X1;U	a3;a2:T$16,F;B(G)(F*1),F;Ah	X1,X1;Ag	F,X1;a3:A	I,F;A(G)(F*1),I;E	17(I),F;Q(G)(F*1),F;Ah	X0,X0;Ag	H,X0;DIVSD	X0,X1;J$144,F;R	a4;E	16(I),D;AG$1,(G)(D*1);U	a5;a4:w	X1,48a;A	I,44a;B D,(c);A I,8a;O ·gcasmFwdFn22918(SB)
B	m+0(FP),F
K	40(F),$0;R	a7;B	32(F),G;A	44a,I;w	48a,X1;a5:AQ	X1,X1;R	a6;JPS	a6;E	16(I),D;AG$8,(G)(D*1);A	I,D;w	X1,(G)(D*1);a6:
Y
a7:
Y

TEXT ·Fn23883(SB),$64-12
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),G;E	8(I),H;A(H)(G*1),H;E	16(H),M;k	G,M;AK(M),M;J	M,M;AN	a0;E	8(H),F;A(F)(G*1),F;U	a1;a0:
A	I,l0+8(FP)
A$24,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn23012(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a7;B	32(G),H
A	l0+8(FP),I
A	D,F;B	H,G
B	m+0(FP),D
a1:J	F,F;X	a6;E	8(F),H;B(G)(H*1),H;A	F,M;B	H,(G)(M*1);T$16,F;B(G)(F*1),F;j	F,$2;AS	a4;DECQ	F;A	I,M;A(G)(M*1),I;E	17(I),M;Q(G)(M*1),M;Ah	X0,X0;Ag	H,X0;Ah	X1,X1;Ag	F,X1;DIVSD	X1,X0;J$144,M;R	a2;E	16(I),D;AG$1,(G)(D*1);U	a3;a2:w	X0,48a;A	I,44a;B D,(c);A I,8a;O ·gcasmFwdFn22918(SB)
B	m+0(FP),F
K	40(F),$0;R	a7;B	32(F),G;A	44a,I;w	48a,X0;a3:AQ	X0,X0;R	a6;JPS	a6;E	16(I),D;AG$8,(G)(D*1);A	I,D;w	X0,(G)(D*1)
Y
a4:A	I,F;A(G)(F*1),I;E	17(I),F;Q(G)(F*1),F;J$144,F;X	a5;A	I,40a;B D,(c);A I,8a;O ·gcasmFwdFn22918(SB)
B	m+0(FP),F
K	40(F),$0;R	a7;B	32(F),G;A	40a,I;a5:E	16(I),D;AG$8,(G)(D*1);A	I,D;B$0,(G)(D*1);a6:
Y
a7:
Y

TEXT ·Fn23900(SB),$120-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(D),H;A	H,60a;T$-48,H;A	H,76a;A	H,80(D);B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn23898(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	am;J	D,D;X	a0;A	60a,H;U	ao;a0:B	32(G),F;B	F,104a;A	60a,H;E-8(H),M;Q(M)(F*1),N;J	N,N;R	ah;E-7(H),N;Q(N)(F*1),S;J	S,S;R	a1;A$1,W;A$2000,S;A$1,P;U	a2;a1:E-40(H),S;A(S)(F*1),S;E-10000(S),P;K	P,$-14713;AH	a3;E-32(H),P;E-36(H),W;A(P)(F*1),P;A(W)(F*1),W;a2:E-4(H),Z;Q(Z)(F*1),d;AE$0,d;AD	a4;a3:B$0,(F)(M*1);E-16(H),M;B$0,(F)(M*1);E-24(H),M;B$0,(F)(M*1);E-32(H),M;B$0,(F)(M*1);E-40(H),M;B$0,(F)(M*1);A	76a,M;A	M,N;B$0,(F)(N*1);E-4(H),N;v$2,(F)(N*1);U	ai;a4:A	N,92a;A	Z,88a;A	d,84a;A	P,64a;A	S,68a;v$1,(F)(M*1);E	12(W),F;K	W,$3;Av	DL;AJ	F,W;Q	DL,F;A	F,80a;AZ$306001,W,D;T$306001,D;A$10000,I;A D,(c);A I,4a;O Hp38(SB);C 8a,D;A	68a,F;A	80a,G;r	G,F;AZ$36525,F,G;T$172251900,G;T$4800,F;A	64a,H;T	D,H;A	G,G;Aw$1,G;A$2748779070,M;Ak	M,G;Aw$37,G;T	H,G;g	F,F;Aw$1,F;Ak	F,M;B	M,F;Aw$37,M;r	M,G;Aw$39,F;E(G)(F*1),F;E	38(F),F;Ah	X0,X0;CVTSL2SD	F,X0;w	·gcf64_c097d20000000000(SB),X1;ADDSD	X0,X1;w	·gcf64_4194997000000000(SB),X0;MULSD	X1,X0;AQ	X0,X0;R	a5;JPC	a6;a5:V	F,F;U	a9;a6:w	·gcf64_c3e0000000000000(SB),X1;AQ	X0,X1;AH	a7;B$-9223372036854775808,F;U	a9;a7:w	·gcf64_43e0000000000000(SB),X2;AQ	X2,X0;AH	a8;B$9223372036854775807,F;U	a9;a8:CVTTSD2SQ	X0,F;a9:A	76a,G;A	G,H;B	104a,M;B	F,(M)(H*1);A	60a,N;E-6(N),S;Q(S)(M*1),S;J	S,S;R	aa;B	M,F
B	m+0(FP),G
A	N,H;U	ah;aa:E-24(N),S;A(S)(M*1),S;E-28(N),P;A(P)(M*1),P;E-16(N),W;w(M)(W*1),X0;AZ$60000,S,S;AZ$3600000,P,P;w	·gcf64_408f400000000000(SB),X1;MULSD	X1,X0;w	·gcf64_3fe0000000000000(SB),X2;ADDSD	X0,X2;T	P,S;AQ	X2,X2;R	ab;JPC	ac;ab:V	P,P;U	af;ac:w	·gcf64_c3e0000000000000(SB),X0;AQ	X2,X0;AH	ad;B$-9223372036854775808,P;U	af;ad:w	·gcf64_43e0000000000000(SB),X0;AQ	X0,X2;AH	ae;B$9223372036854775807,P;U	af;ae:CVTTSD2SQ	X2,P;af:k	P,F;E-20(N),P;C	S,S;k	S,F;B	F,(M)(H*1);A(P)(M*1),S;J	S,S;R	ag;B	M,F
B	m+0(FP),G
A	N,H;U	ah;ag:A	92a,W;AG$0,(M)(W*1);A$0,(M)(P*1);A	84a,P;l$230,P;AM$8,P;A	88a,W;v	R10B,(M)(W*1);AZ$60000,S,S;C	S,S;SUBQ	S,F;B	F,(M)(H*1);B	M,F
B	m+0(FP),G
A	N,H;ah:A	76a,M;ai:A	M,M;E-4(H),N;Q(N)(F*1),N;B(F)(M*1),D;AE$2,N;AD	ak
A	l0+8(FP),M
A	M,M;A(M)(F*1),I;E	17(I),M;Q(M)(F*1),M;J$144,M;X	aj;B	D,96a;A	I,72a;B	G,D;B D,(c);A I,8a;O ·gcasmFwdFn22918(SB)
B	m+0(FP),F
K	40(F),$0;R	am;B	32(F),D;B	F,G;A	72a,I;A	60a,H;B	D,F;B	96a,D;aj:E	16(I),M;AG$8,(F)(M*1);A	I,I;B$-210866760000000,M;k	M,D;Ah	X0,X0;Ag	D,X0;w	·gcf64_408f400000000000(SB),X1;DIVSD	X1,X0;w	X0,(F)(I*1);U	ao;ak:A$1000,I;B D,(c);B I,8a;O Hp268(SB);B 16a,D
A	l0+8(FP),F
A	F,F;B	104a,G;A(F)(G*1),I;E	17(I),F;Q(F)(G*1),F;B$-210866760000,H;k	D,H;J$144,F;R	al;E	16(I),D;AG$4,(G)(D*1);A	I,D;B	H,(G)(D*1)
B	m+0(FP),G
A	60a,H;U	ao;al:
B	m+0(FP),D
B	H,F;B D,(c);A I,8a;B F,16a;O ·gcasmFwdFn22916(SB)
B	m+0(FP),G
K	40(G),$0;X	an;am:
Y
an:A	60a,H;ao:A	H,80(G)
Y

TEXT ·Fn23988(SB),$56-20
L
B m+0(FP),D
C l0+8(FP),I
A	80(D),F;A	96(D),G;A	F,H;r	G,F;B	32(D),G;K	F,$65536;AN	a0;O Hp13(SB);U	aa;a0:E-32(H),F;A	F,80(D);J	I,I;X	a5
B	D,m+0(FP)
A	I,l0+8(FP)
A	I,F;A(F)(G*1),F;A	F,44a;B D,(c);A I,8a;O ·gcasmFwdFn23989(SB)
B	m+0(FP),D
K	40(D),$0;R	a1;B	32(D),H;A	44a,M;T$24,M;A(M)(H*1),M;T$52,M
A	l0+8(FP),I
U	a3;a1:V	D,D
A D,r0+16(FP)
Y
a2:E	4(N),M;a3:A	M,M;A(M)(H*1),N;K	I,N;R	a2;E	4(I),N;A(N)(H*1),N;A	N,(H)(M*1);B	·_consts+1176(SB),M;A(H)(M*1),M;J	M,M;X	a4;B	·_consts+1184(SB),M;k	M,H;C(H),H;B	64(D),M;j	M,H;y	a9;B	56(D),M;AA$4,H;B(H)(M*1),N;B	8(H)(M*1),G;B	Ty8(SB),H;j	N,H;R	a8;B(G),F;n$-16;O	F;n$16
B	m+0(FP),F
K	40(F),$0;R	a1;B	32(F),H;B	·_consts+1200(SB),M;r	D,(H)(M*1);B	·_consts+1208(SB),M;AF(H)(M*1);B	F,D
A	l0+8(FP),I
a4:k	·_consts+1192(SB),H;C(H),H;B	64(D),M;j	M,H;y	a7;B	56(D),M;AA$4,H;B(H)(M*1),N;B	8(H)(M*1),G;B	Ty2(SB),H;j	N,H;R	a6;B(G),F;n$-16;O	F;n$16
B	m+0(FP),F
K	40(F),$0;R	a1;B	F,D;a5:T$32,80(D);V	D,D
A D,r0+16(FP)
Y
a6:B	N,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a7:O	Tbnd(SB);a8:B	N,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a9:O	Tbnd(SB);aa:U	aa

TEXT ·Fn24077(SB),$112-24
L
B m+0(FP),D
C l0+8(FP),I
B l1+16(FP),F
B	32(D),G;E	28(I),N;E	24(I),S;A(S)(G*1),S;E	32(S),P;B(P)(G*1),W;A(N)(G*1),N;AW	W,W;AR	a0
A	I,l0+8(FP)
B	F,l1+16(FP)
A	N,72a;A	S,68a;A	P,84a;V	H,H;U	a4;a0:E	44(N),F;A(G)(F*1),F;J	F,F;R	a1;B D,(c);A I,8a;O ·gcasmFwdFn24083(SB)
B	m+0(FP),F
K	40(F),$0;R	a2;a1:
Y
a2:
Y
a3:B	W,H;a4:E(S)(H*4),W;E	56(W),W;A	W,W;A(G)(W*1),W;E	16(W),Z;Q(G)(Z*1),d;J	d,d;R	a8;A	W,d;B(G)(d*1),q;A	I,M;B(G)(M*1),M;j	M,q;AU	DIB;Q	DIB,M;j	F,q;SETLE	R15B;Q	R15B,q;J	M,q;R	a8;B	H,88a;A	W,76a;A	Z,80a;B	d,96a;A	N,I;A$1,M;B	F,H;A	W,F;B D,(c);A I,8a;A F,12a;A M,16a;B H,24a;O ·gcasmFwdFn24078(SB)
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),G;A	80a,N;Q(N)(G*1),S;J	S,S;X	a5
B	l1+16(FP),F
A	l0+8(FP),I
B	88a,H;A	72a,N;A	68a,S;A	84a,P;U	a8;a5:B	96a,S;B(G)(S*1),P
B	l1+16(FP),H
j	P,H;AN	a7;A	72a,I;E	44(I),P;A(G)(P*1),P;J	P,P;R	a6;A	76a,F;V	M,M;V	H,H;B D,(c);A I,8a;A F,12a;A M,16a;B H,24a;O ·gcasmFwdFn24078(SB)
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),G;A	80a,N;Q(N)(G*1),S;J	S,S;X	a5
B	l1+16(FP),F
A	l0+8(FP),I
B	88a,H;A	72a,N;A	68a,S;A	84a,P;U	a8;a6:B	H,F
A	l0+8(FP),I
B	88a,H;A	72a,N;A	68a,S;A	84a,P;U	a8;a7:B	H,F
A	l0+8(FP),I
B	88a,H;A	72a,N;A	68a,S;A	84a,P;a8:Ad	1(H),W;B(G)(P*1),Z;j	Z,W;AO	a3;U	a0

TEXT ·Fn24079(SB),$96-20
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),G;E	52(I),N;A(N)(G*1),N;J	N,N;R	a0;E	28(I),N;E	24(I),S;A(S)(G*1),S;E	32(S),P;B(P)(G*1),W;A(G)(N*1),N;AW	W,W;AR	a3;A	N,68a;A	P,76a;T$56,S;V	F,F;U	a6;a0:E	28(I),N;A(G)(N*1),G;A	I,F;V	M,M;V	H,H;A	G,I;B D,(c);A I,8a;A F,12a;A M,16a;B H,24a;O ·gcasmFwdFn24078(SB)
B	m+0(FP),G
K	40(G),$0;R	a2;B	32(G),F;a1:
A	l0+8(FP),G
T$28,G;A(F)(G*1),G;T$44,G;A(F)(G*1),D;A$0,(F)(G*1)
A D,r0+16(FP)
Y
a2:V	D,D
A D,r0+16(FP)
Y
a3:E	44(N),F;A(G)(F*1),F;J	F,F;X	a4;B	G,F;U	a1;a4:B D,(c);A I,8a;O ·gcasmFwdFn24083(SB)
B	m+0(FP),F
K	40(F),$0;R	a2;B	32(F),F;U	a1;a5:T$4,S;B	Z,F;a6:A	S,Z;A(G)(Z*1),Z;E	16(Z),d;Q(G)(d*1),d;J	d,d;R	a7;A	Z,d;B(G)(d*1),d;A	I,q;B(G)(q*1),q;j	q,d;R	a7;A	S,72a;B	F,80a;A	N,I;A	Z,F;V	M,M;V	H,H;B D,(c);A I,8a;A F,12a;A M,16a;B H,24a;O ·gcasmFwdFn24078(SB)
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),G;A	76a,N;B(N)(G*1),W;B	80a,F
A	l0+8(FP),I
A	68a,N;A	72a,S;A	76a,P;a7:Ad	1(F),Z;j	W,Z;AO	a5;U	a3

TEXT ·Fn24169(SB),$104-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(D),G;A	80(D),N;E-16(N),S;A	S,80(D);A	M,M;A$0,(G)(M*1);A	H,H;A$0,(G)(H*1);J	F,F;AN	a0;A$25,F;U	aa;a0:A	I,S;A(S)(G*1),S;T$12,S;A(S)(G*1),S;E	16(S),P;A(P)(G*1),P;K	P,F;AO	a1;A$25,F;U	aa;a1:E	24(S),P;A(P)(G*1),P;T	F,P;A	P,P;Q(G)(P*1),P;J	P,P;X	a2;V	F,F;U	aa;a2:E	36(S),P;A(P)(G*1),P;l$-3,P;K	P,$1;R	a3;V	F,F;U	aa;a3:E	64(S),P;A(P)(G*1),G;J	G,G;R	a4;V	F,F;U	aa;a4:
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	N,72a;B	M,88a;B	H,80a;A	S,76a;V	F,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn24007(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a6;J	D,D;X	a5;A	72a,N;A	D,F;B	G,D;U	aa;a5:B	32(G),S
A	l0+8(FP),P
T$48,P;A(P)(S*1),F;A	72a,H;E-4(H),S;E-8(H),N;B	G,D;A	76a,I
A	l1+12(FP),M
A	S,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn24008(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;X	a7;a6:V	D,D
A D,r0+24(FP)
Y
a7:B	32(G),F;J	D,D;R	a8;A	76a,I;E	100(I),H;A(H)(F*1),H;B	88a,M;A	H,(F)(M*1);E	104(I),H;A(H)(F*1),H;B	80a,M;A	H,(F)(M*1);U	a9;a8:A	76a,I;a9:T$100,I;B$0,(F)(I*1);A	72a,N;A	D,F;B	G,D;aa:A	N,80(D);A	F,D
A D,r0+24(FP)
Y

TEXT ·Fn24170(SB),$96-44
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),P
A	80(D),Z;A	96(D),d;A	Z,q;r	d,Z;K	Z,$65536;AN	a0;O Hp13(SB);U	ac;a0:B	32(D),Z;E-32(q),d;A	d,80(D);A	I,d;A(d)(Z*1),d;T$12,d;A(d)(Z*1),I;E	104(I),q;A	N,(Z)(q*1);E	100(I),G;A	H,(Z)(G*1);J	F,F;R	a1;V	F,F;U	a7;a1:
B	D,m+0(FP)
A	d,84a;E	76(I),H;A(Z)(H*1),N;J	N,N;R	a3
A	F,l1+12(FP)
A	M,l2+16(FP)
A	S,l5+28(FP)
A	P,l6+32(FP)
A	I,68a;A	q,80a;A	G,76a;A	H,72a;B D,(c);A I,8a;O ·gcasmFwdFn24023(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a5;B	32(F),Z;J	D,D;X	a2;A	84a,d;A	D,G;B	F,D;A	G,F;U	a7;a2:B	F,D
A	l1+12(FP),F
A	76a,G;A	68a,I;A	72a,H
A	l2+16(FP),M
A	l5+28(FP),S
A	l6+32(FP),P
A	84a,d;A	80a,q;a3:E	84(I),N;A(N)(Z*1),N;J	N,N;X	a4;E	8(N),W;k	Z,W;C(W),W;B	64(D),q;A(Z)(H*1),I;j	q,W;y	ab;B	56(D),Z;AA$4,W;B(W)(Z*1),q;B	8(W)(Z*1),G;B	Ty11(SB),W;j	q,W;R	aa;B(G),W;A	F,H;A	M,N;A	S,F;A$8,M;A	P,S;n$-24;O	W;n$24
B	m+0(FP),P
K	40(P),$0;R	a5;B	32(P),Z;A	84a,d;A	D,F;B	P,D;U	a7;a4:T$80,I;A(I)(Z*1),I;T$12,I;k	Z,I;C(I),I;B	64(D),N;A(Z)(H*1),H;A(Z)(G*1),G;A(Z)(q*1),Z;j	N,I;y	a9;B	56(D),q;AA$4,I;B(I)(q*1),N;B	8(I)(q*1),q;B	Ty12(SB),I;j	N,I;R	a8;B(q),d;A	H,I;A	F,H;A	M,N;A	P,W;A	S,F;A$8,M;A	G,S;A	Z,P;B	q,G;n$-24;O	d;n$24
B	m+0(FP),Z
K	40(Z),$0;X	a6;a5:V	D,D
A D,r0+40(FP)
Y
a6:B	32(Z),F;A	84a,d;A	D,G;B	Z,D;B	F,Z;A	G,F;a7:A(Z)(d*1),G;T$100,G;B$0,(Z)(G*1);T$32,80(D);A	F,D
A D,r0+40(FP)
Y
a8:B	N,D;B	Ty1(SB),F;O	Tsig(SB);a9:O	Tbnd(SB);aa:B	q,D;B	W,I;B	Ty1(SB),F;O	Tsig(SB);ab:O	Tbnd(SB);ac:U	ac

TEXT ·Fn24258(SB),$96-36
L
B m+0(FP),D
C l0+8(FP),I
B l1+16(FP),F
C l2+24(FP),M
C l3+28(FP),H
B	32(D),G;J	H,H;AR	a0;A	F,N;B	N,S;AA$32,N;At$1372618415,S,S;k	S,N;RCRQ$1,N;Aw$38,N;AZ$97,N,N;B	F,S;r	N,S;E(I)(S*4),N;E	112(N),N;A	N,N;A(N)(G*1),N;J	N,N;R	a4;V	N,N;U	a5;a0:E	8(M),N;B(G)(N*1),M;J	H,H;X	a1;B D,(c);A I,8a;B F,16a;B M,24a;O ·gcasmFwdFn24256(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;R	a3;U	a2;a1:B D,(c);A I,8a;B F,16a;B M,24a;O ·gcasmFwdFn24257(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;R	a3;a2:
A D,r0+32(FP)
Y
a3:V	D,D
A D,r0+32(FP)
Y
a4:E	8(N),S;B(G)(S*1),S;j	S,F;X	a5;T$28,N;A(N)(G*1),N;J	N,N;R	a4;V	N,N;a5:A	M,S;U	a7;a6:A	P,M;a7:K	M,N;X	a9;A	M,P;A(P)(G*1),P;J	P,P;R	a6;J	N,N;R	a8;A	S,M;U	a0;a8:
A	I,l0+8(FP)
B	F,l1+16(FP)
A	S,76a
A	H,l3+28(FP)
A	N,H;B	H,80a;A(H)(G*1),F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn24232(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),G;B	80a,N;A	76a,M;A	M,(G)(N*1);E	16(M),N;t(G)(N*1)
B	l1+16(FP),F
A	l0+8(FP),I
A	l3+28(FP),H
U	a0;a9:A$267,D
A D,r0+32(FP)
Y

TEXT ·Fn24283(SB),$104-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(D),G;A	H,H;A$0,(G)(H*1);J	M,M;X	a0
B	D,m+0(FP)
A	I,l0+8(FP)
B	H,80a;U	a2;a0:A$81,D
A D,r0+24(FP)
Y
a1:
A	l0+8(FP),I
B	80a,H;A	64a,M;A	68a,F;a2:A	I,N;A(G)(N*1),N;J	N,N;X	a9;E	12(N),S;A(S)(G*1),P;E	8(N),W;A(W)(G*1),Z;r	Z,P;J	P,P;X	a6;B	G,88a;A	W,76a;A	F,56a;A	M,60a;E(N)(Z*1),N;E	16(N),N;K	M,P;AD	a4;J	M,M;X	a3;A	F,I;A	N,F;B D,(c);A I,8a;A F,12a;A M,16a;O Hp12(SB)
B	m+0(FP),D
A	56a,F;B	88a,G
A	l0+8(FP),I
B	80a,H;A	60a,M;A	76a,W;a3:A(W)(G*1),N;T	M,N;A	M,S;U	a5;a4:A	S,72a;A	P,52a;A	F,I;A	N,F;A	P,M;B D,(c);A I,8a;A F,12a;A M,16a;O Hp12(SB);A	72a,G;B	88a,H;A$0,(H)(G*1)
B	m+0(FP),D
A	56a,F;B	H,G
A	l0+8(FP),I
B	80a,H;A	60a,S;A	76a,W;V	N,N;A	52a,M;a5:A	N,(G)(W*1);T	M,(G)(H*1);T	M,F;r	M,S;U	a7;a6:A	M,S;a7:A	F,68a;A	S,64a;B D,(c);A I,8a;O ·gcasmFwdFn24284(SB)
B	m+0(FP),D
K	40(D),$0;R	a8;B	32(D),G;A	64a,H;J	H,H;R	a1;B	80a,H;U	a9;a8:V	D,D
A D,r0+24(FP)
Y
a9:A(G)(H*1),F;J	F,F;A$81,D;A$0,F;u	F,D
A D,r0+24(FP)
Y

TEXT ·Fn24414(SB),$104-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	80(D),H;E-32(H),N;A	N,80(D);A	I,N;A(N)(G*1),S;J	S,S;X	a0
B	D,m+0(FP)
A	F,l1+12(FP)
A	H,56a;E	16(I),S;A(S)(G*1),S;T$144,S;E-28(H),I;E-4(H),P;E-12(H),W;E-20(H),Z;E-24(H),d;E-4(H),q;A	I,M;E-12(H),F;A(S)(G*1),S;AG$0,(G)(P*1);B$-1,(G)(W*1);B$8589934592,P;B	P,(G)(Z*1);A	q,(G)(d*1);A	F,(G)(M*1);A(N)(G*1),N;J	N,N;X	a2;A	S,72a;A	I,76a;A	Z,84a;A	d,80a;B	M,88a;U	a5;a0:V	F,F;a1:A	H,80(D);A	F,D
A D,r0+16(FP)
Y
a2:B D,(c);A I,8a;O ·gcasmFwdFn24995(SB)
B	m+0(FP),F
K	40(F),$0;R	a3;B	F,D;A	56a,H;U	a0;a3:V	D,D
A D,r0+16(FP)
Y
a4:B	G,D;A	76a,I;B	88a,M;A	72a,S;A	84a,Z;A	80a,d;B	N,G;A	H,N;A	56a,H;a5:E	4(N),P;E-16(H),W;A(P)(G*1),F;A$0,(G)(Z*1);A(W)(G*1),P;J	P,P;X	a6;A(G)(M*1),P;V	q,q;U	ac;a6:V	P,P;a7:A	N,68a;A	F,64a;J	P,P;X	a8;A(G)(d*1),I;V	F,F;A	P,M;B D,(c);A I,8a;A F,12a;A M,16a;O Hp20(SB)
B	m+0(FP),D
A	64a,F;A	72a,S;a8:A	S,I;V	M,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn24753(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;A	72a,I;A	64a,F;A	76a,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn24332(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a3;B	32(G),H;A	72a,M;E	16(M),N;A(N)(H*1),S;J	S,S;X	a9;E	444(S),P;A(P)(H*1),W;J	W,W;X	a9;E-1(W),Z;A	Z,(H)(P*1);K	W,$1;R	a9;T$8,S;A$0,(H)(S*1);a9:A$0,(H)(N*1);J	D,D;R	aa;B	G,D
A	l1+12(FP),I
A	76a,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn24991(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a3;J	D,D;R	aa;A	68a,H;T$12,H;B	32(G),N;A(H)(N*1),H;J	H,H;R	a4;B	G,D;A	76a,I;U	a2;aa:A	D,60a;B	G,D;A	76a,I;B D,(c);A I,8a;O ·gcasmFwdFn24995(SB)
B	m+0(FP),D
K	40(D),$0;R	a3
A	l1+12(FP),I
B D,(c);A I,8a;O ·gcasmFwdFn24990(SB)
B	m+0(FP),F
K	40(F),$0;R	a3;B	F,D;A	56a,H;A	60a,F;U	a1;ab:T$4,P;B	88a,M;ac:A	P,M;A$-1,(G)(M*1);t	q;A(W)(G*1),M;K	M,q;AT	ab;A	M,P;B	88a,M;U	a7

TEXT ·Fn24603(SB),$64-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
AI	AL,(D);J	I,I;X	a1;B	32(D),G;A	I,H;A(H)(G*1),H;J	H,H;X	a1;J	F,F;X	a1;A	H,H;A(G)(H*1),H;K	H,$-1059136595;R	a1;A	F,H;Q(H)(G*1),M;J	M,M;X	a1
A	I,l0+8(FP)
B	H,48a;K	M,$58;R	a0;E	1(F),M;Q(M)(G*1),G;J	G,G;X	a1;a0:
B	D,m+0(FP)
A	F,l1+12(FP)
E	1(F),I;A	I,44a;A$58,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn37989(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;A	D,M;Q(M)(H*1),M;K	M,$58;A$0,M;Ac	D,M;J	M,M;R	a1
A	l0+8(FP),F
T$4,F;A(F)(H*1),F;J	F,F;X	a1;A	F,40a;B	G,D
A	l1+12(FP),I
B D,(c);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),F
B	32(F),F;A	40a,G;E	116(G),H;A(H)(F*1),H;J	H,H;X	a1;T$112,G;A(G)(F*1),G;A	44a,I;B	48a,M;U	a3;a1:V	D,D
A D,r0+16(FP)
Y
a2:AF	H;T$4,G;a3:A	G,N;A(N)(F*1),N;J	D,D;R	a4;V	P,P;U	aa;a4:Q(F)(M*1),S;J	S,S;R	a5;A	N,S;V	P,P;U	a9;a5:E-1(D),P;A	N,W;A	I,Z;U	a7;a6:t	I;AF	P;a7:A	N,d;Q(d)(F*1),d;K	S,d;R	a8;J	d,d;X	a8;J	P,P;X	a8;A	I,S;Q(S)(F*1),S;t	N;J	S,S;R	a6;V	S,S;a8:A	Z,I;A	S,P;A	W,S;a9:A	N,N;Q(N)(F*1),N;r	N,P;A	S,N;aa:J	P,P;R	ab;E(N)(D*1),S;A	S,S;Q(S)(F*1),S;K	S,$58;X	ac;ab:K	H,$1;R	a2;U	a1;ac:E(N)(D*1),D;E	1(D),D
A D,r0+16(FP)
Y

TEXT ·Fn24636(SB),$72-20
L
B m+0(FP),D
C l0+8(FP),I
A	80(D),G;A	G,56a;E-16(G),N;E	16(I),S;k	32(D),S;A	N,80(D);A(S),M;T$-4,G;A	I,F;V	H,H;A	G,I;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn24637(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a8;J	D,D;X	a0;A	56a,M;U	aa;a0:B	32(G),N
A	l0+8(FP),I
E	1075(I),S;Q(N)(S*1),S;AE$6,S;AH	a1;A	56a,M;E-4(M),H;A(N)(H*1),H;U	a6;a1:E	2064(I),S;A(S)(N*1),S;J	S,S;X	a3;A	56a,M;E-4(M),P;T$4,S;A(S)(N*1),S;A(N)(P*1),P;J	S,S;AO	a2;A	P,H;U	a6;a2:J	P,P;R	a4;A	P,H;U	a6;a3:A	56a,M;E-4(M),S;A(N)(S*1),P;a4:A	P,S;A(S)(N*1),S;T$8,S;A(S)(N*1),S;J	S,S;AO	a5;A	P,H;U	a6;a5:A	P,60a;B	G,D;A	P,F;A$9411416,M;V	H,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn24491(SB)
B	m+0(FP),D
K	40(D),$0;R	a8;B	32(D),N;B	D,G
A	l0+8(FP),I
A	56a,M;A	60a,H;a6:E	4(H),S;A(S)(N*1),N;J	N,N;R	a7;V	D,D;U	aa;a7:T$-5,M;B	G,D;A	I,F;A	H,I;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn24311(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;X	a9;a8:V	D,D
A D,r0+16(FP)
Y
a9:A	56a,M;aa:A	M,80(G)
A D,r0+16(FP)
Y

TEXT ·Fn24837(SB),$104-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	80(D),S;E-16(S),P;A	P,80(D);E	8(F),P;A(P)(G*1),H;J	H,H;R	a0;V	F,F;U	a5;a0:
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	S,76a;A	P,92a;E	4(F),P;A	P,88a;A(P)(G*1),M;E	12(F),P;A	P,84a;T(G)(P*1),M;r	H,M;T$-4,S;V	F,F;A	F,N;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;A S,28a;O ·gcasmFwdFn24341(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;R	a6;B	32(G),F;K	D,$81;X	a2;J	D,D;X	a1;A	76a,S;A	D,F;B	G,D;U	a5;a1:A	76a,H;E-4(H),M;A(M)(F*1),M;U	a3;a2:A	76a,H;E-4(H),N;A$0,(F)(N*1);V	M,M;a3:A	92a,N;A(N)(F*1),S;K	M,S;X	a4;r	M,S;A	S,(F)(N*1);B	G,D;A	H,S;V	F,F;U	a5;a4:A	84a,H;A$0,(F)(H*1);A	88a,H;B$0,(F)(H*1)
A	l0+8(FP),I
T$1096,I;A	I,80a;B	G,D;B D,(c);A I,8a;O ·gcasmFwdFn25425(SB)
B	m+0(FP),F
B	32(F),G
A	l0+8(FP),H
T$1104,H;B(H)(G*1),H
A	l1+12(FP),M
E	24(M),N;B	H,(G)(N*1);A	80a,H;A	H,H;B(H)(G*1),H;T$16,M;B	H,(G)(M*1);B	F,D;A	76a,S;V	F,F;a5:A	S,80(D);A	F,D
A D,r0+16(FP)
Y
a6:V	D,D
A D,r0+16(FP)
Y

TEXT ·Fn24881(SB),$0-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(D),G;A$-132,D;A$9249465,H;U	a1;a0:T$12,D;a1:B	·_consts+1216(SB),N;T	D,N;A(N)(G*1),N;K	F,N;AH	af;J	I,I;X	a2;J	H,H;R	a3;a2:AM	I,H;J	H,H;AY	SIB;Q	SIB,H;J	N,N;AU	R9B;Q	R9B,S;l	S,H;U	ac;a3:A	I,S;Q(S)(G*1),S;J	N,N;R	a4;A	N,P;U	a9;a4:J	S,S;R	a5;A	N,P;U	a9;a5:E	1(I),P;A	N,W;U	a7;a6:t	P;A	Z,N;a7:B	·_consts+1224(SB),Z;T	Z,S;Q(S)(G*1),S;A	H,d;Q(d)(G*1),d;T	d,Z;Q(Z)(G*1),Z;K	Z,S;R	ab;A	P,S;Q(S)(G*1),S;t	H;E-1(N),Z;J	S,S;X	a8;K	N,$1;R	a6;A	W,P;A	Z,N;U	a9;a8:A	W,P;A	Z,N;a9:J	N,N;R	aa;A	P,N;A$1,H;U	ac;aa:B	·_consts+1224(SB),N;T	N,S;Q(S)(G*1),S;A	H,W;Q(W)(G*1),W;T	W,N;Q(N)(G*1),N;K	N,S;AY	R8B;Q	R8B,H;A	P,N;U	ac;ab:A	W,N;V	H,H;ac:J	H,H;X	af;J	M,M;X	ad;A	M,H;A	N,(G)(H*1);K	F,N;U	ae;ad:K	F,N;ae:X	ag;E(I)(N*1),H;A	H,H;Q(G)(H*1),H;E-91(H),N;Q	R8B,N;K	N,$229;AT	af;E-58(H),N;Q	R8B,N;K	N,$245;AT	af;Q	SIB,H;K	H,$95;X	af;K	H,$45;R	ag;af:B	·_consts+1232(SB),H;T	D,H;A(H)(G*1),H;K	D,$-12;R	a0;V	F,F;U	ah;ag:B	·_consts+1240(SB),F;T	D,F;g(G)(F*1),F;ah:g	F,D
A D,r0+24(FP)
Y

TEXT ·Fn24897(SB),$80-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(D),G;A	80(D),H;A	H,56a;E-32(H),N;A	N,68a;A	N,80(D);E	16(I),N;A(N)(G*1),N;B(G)(N*1),N;E	142(F),S;Q(G)(S*1),P;t	P;E-12(H),W;Q	R10B,Z;E-16(H),d;E	136(F),I;A	I,60a;T$-16,H;B	N,q;SARQ$63,N;B	D,F;B$5675921253449092805,D;B	G,M;Ak	q;SARQ$3,G;SUBQ	N,G;At$26,G,G;SUBQ	G,q;l$2147483647,q;E	65(q),G;v	R10B,(M)(S*1);A	Z,(M)(W*1);A	G,(M)(d*1);B	F,D;A$5,F;A$9090967,M;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn24725(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;R	a1;B	32(D),G
A	l1+12(FP),I
E	112(I),H;A(G)(H*1),N;E	108(I),S;J	N,N;X	a0;A	S,N;A(N)(G*1),N;v$0,(G)(N*1);a0:A	S,64a;A$0,(G)(H*1);A	56a,H;T$-28,H
A	l2+16(FP),N
A	N,(G)(H*1);A	68a,M;A	M,H;A	60a,N;A	N,(G)(H*1);A	S,I;A$8612938,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn25396(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a1;J	D,D;R	a2;B	32(G),N;A	56a,S;T$-4,S
A	l3+20(FP),H
A	H,(N)(S*1);A	64a,S;A	S,S;A(N)(S*1),M;B	G,D
A	l0+8(FP),I
A	l1+12(FP),F
B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn24832(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;X	a2;a1:V	D,D
A D,r0+24(FP)
Y
a2:A	56a,F;A	F,80(G)
A D,r0+24(FP)
Y

TEXT ·Fn24906(SB),$88-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(D),G;A	80(D),H;E-16(H),N;A	N,80(D);T$28,M;A(M)(G*1),S;J	S,S;R	a0;V	I,I;U	a6;a0:
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	H,56a;A	N,72a;A	M,76a;A	S,H;A(H)(G*1),I;V	F,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn24896(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a3;A	D,64a;B	32(G),H;A	76a,M;A(M)(H*1),M;J	M,M;X	a1;T$4,M;A(M)(H*1),H;U	a2;a1:A$9844351,H;a2:B	G,D;A	H,I;V	F,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn24896(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a3;A	D,68a;B	32(G),N;A	72a,H;A	H,S;A	56a,P;T$-12,P;A	64a,W;J	W,W;A$9844351,Z;u	W,Z;A	Z,(N)(S*1);J	D,D;A$9844351,S;u	D,S;A	S,(N)(P*1);B	G,D
A	l0+8(FP),I
A	l1+12(FP),F
A$8612876,M;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·Fn24897(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a3;B	32(G),H;k	·_consts+1248(SB),H;C(H),H;B	64(G),M;j	M,H;y	ab;B	56(G),M;AA$4,H;B(H)(M*1),N;B	8(H)(M*1),H;B	Ty2(SB),I;j	N,I;R	aa;A	D,60a;B(H),F;B	G,D;A	64a,I;B	H,G;n$-32;O	F;n$32
B	m+0(FP),D
K	40(D),$0;R	a3;A	68a,I;B D,(c);A I,8a;O ·gcasmFwdFn25407(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),H;k	·_consts+1248(SB),H;C(H),H;B	64(D),M;j	M,H;y	a9;B	56(D),M;AA$4,H;B(H)(M*1),N;B	8(H)(M*1),G;B	Ty2(SB),I;j	N,I;R	a8;B(G),F;A	68a,I;n$-32;O	F;n$32
B	m+0(FP),F
K	40(F),$0;X	a4;a3:V	D,D
A D,r0+24(FP)
Y
a4:A	60a,G;J	G,G;X	a5;B	F,D;A	56a,H;U	a7;a5:B	32(F),G;B	F,D
A	l1+12(FP),F
A	56a,H;A$6,I;a6:r$-128,F;A	I,(G)(F*1);V	G,G;a7:A	H,80(D);A	G,D
A D,r0+24(FP)
Y
a8:B	N,D;B	Ty1(SB),F;O	Tsig(SB);a9:O	Tbnd(SB);aa:B	N,D;B	Ty1(SB),F;O	Tsig(SB);ab:O	Tbnd(SB);AP	D,D

TEXT ·Fn24916(SB),$120-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(D),G;A	G,76a;T$-16,G;A	G,80(D);A$8398516,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn24524(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a6;J	D,D;R	a0;A$2,D;U	a9;a0:A	D,88a;A	76a,N;T$-4,N;B	G,D
A	l0+8(FP),I
A	l1+12(FP),F
A	l2+16(FP),M
V	H,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn25145(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;R	a6;J	D,D;R	a9
A	l0+8(FP),I
T$1096,I;A	I,80a;B	G,D;B D,(c);A I,8a;O ·gcasmFwdFn25425(SB)
B	m+0(FP),D
B	32(D),F
A	l0+8(FP),I
E	1104(I),G;B(G)(F*1),G;A	88a,H;E	56(H),M;B	G,(F)(M*1);A	80a,G;A	G,G;B(G)(F*1),G;T$48,H;B	G,(F)(H*1);A	76a,G;T$-4,G;A	G,92a;A(G)(F*1),H;A$2,F
A	l1+12(FP),M
B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn24485(SB)
B	m+0(FP),D
K	40(D),$0;R	a6;B	32(D),G;A	92a,H;A(H)(G*1),H
A	l2+16(FP),M
K	M,H;X	a7;A	88a,I;E	4(I),N;A(N)(G*1),S;r	H,M;J	S,S;X	a5;K	S,M;AD	a1;A$43,F;U	a4;a1:R	a2;V	F,F;U	a4;a2:J	M,M;R	a3;A	I,F;A(G)(F*1),F;v$0,(G)(F*1);A$0,(G)(N*1);V	F,F;U	a4;a3:B	G,104a;A	M,84a;A	N,92a;A	I,H;B	H,96a;A(H)(G*1),I;r	M,S;E(S)(I*1),F;B D,(c);A I,8a;A F,12a;A M,16a;O Hp12(SB);A	92a,G;A	84a,H;B	104a,N;A	H,(N)(G*1);B	96a,G;A(G)(N*1),G;T	H,G;A	G,G;v$0,(N)(G*1)
B	m+0(FP),D
V	F,F;a4:B	D,G;A	F,D;U	a9;a5:
A	l1+12(FP),G
E(G)(H*1),F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn25394(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;X	a9;a6:V	D,D
A D,r0+24(FP)
Y
a7:A	88a,F;E	4(F),I;A(G)(I*1),H;J	H,H;X	a8;A	F,F;A(G)(F*1),F;v$0,(G)(F*1);a8:A$0,(G)(I*1);B	D,G;V	D,D;a9:A	76a,F;A	F,80(G)
A D,r0+24(FP)
Y

TEXT ·Fn25110(SB),$0-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
AI	AL,(D);J	I,I;X	a0;J	F,F;X	a0;B	32(D),G;A	I,H;Q(H)(G*1),H;J	M,M;X	a1;J	H,H;X	a1;t	I;U	a4;a0:AM	F,I;J	I,I;AY	CL;Q	CL,D;J	M,M;AU	CL;Q	CL,F;l	F,D
A D,r0+24(FP)
Y
a1:J	M,M;R	a2;A$1,D
A D,r0+24(FP)
Y
a2:B	·_consts+1224(SB),I;T	I,H;Q(H)(G*1),H;A	F,F;Q(F)(G*1),F;T	I,F;Q(F)(G*1),F;K	F,H;AY	CL;Q	CL,D
A D,r0+24(FP)
Y
a3:t	I;A	N,M;a4:B	·_consts+1224(SB),N;T	N,H;Q(H)(G*1),H;A	F,S;Q(S)(G*1),S;T	S,N;Q(N)(G*1),N;K	N,H;R	a6;A	I,H;Q(H)(G*1),H;t	F;E-1(M),N;J	H,H;X	a5;K	M,$1;R	a3;A	N,M;U	a1;a5:A	N,M;U	a1;a6:V	D,D
A D,r0+24(FP)
Y

TEXT ·Fn25134(SB),$56-28
L
B m+0(FP),D
C l0+8(FP),I
B l1+16(FP),F
AI	AL,(D);AW	F,F;R	a0;A$1,D;U	a9;a0:B	32(D),G;E	512(I),H;B(G)(H*1),H;AW	H,H;R	a1;A$1,D;U	a9;a1:E	1066(I),N;Q(N)(G*1),N;K	N,$2;X	a4;j	F,H;AR	a2;A$1,D;U	a9;a2:E	1075(I),H;Q(G)(H*1),H;AE$6,H;AD	a8;E	2064(I),H;A(G)(H*1),H;J	H,H;R	a3;A$8830820,F;U	a7;a3:T$4,H;A(G)(H*1),H;J	H,H;AR	a8;A$8830820,F;U	a7;a4:j	F,H;AN	a5;A$1,D;U	a9;a5:E	1075(I),H;Q(G)(H*1),H;AE$6,H;AD	a8;E	2064(I),H;A(G)(H*1),H;J	H,H;R	a6;A$8830861,F;U	a7;a6:T$4,H;A(G)(H*1),H;J	H,H;AR	a8;A$8830861,F;a7:
B	D,m+0(FP)
A	I,l0+8(FP)
V	M,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn24489(SB)
B	m+0(FP),G
K	40(G),$0;R	aa;B	32(G),G
A	l0+8(FP),I
a8:E	2369(I),F;Q(F)(G*1),I;AM$1,I;v	BL,(G)(F*1);V	D,D;a9:
A D,r0+24(FP)
Y
aa:V	D,D
A D,r0+24(FP)
Y

TEXT ·Fn25189(SB),$64-20
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),G;A	I,H;A(H)(G*1),F;A	F,48a;J	F,F;R	a4;E	32(I),H;g(H)(G*1),N;A	N,S;l$3072,N;K	N,$1024;R	a0;l$63359,S;U	a3;a0:AE$9,S;AD	a3;E	4(I),N;A(G)(N*1),I;E	1077(I),N;Q(N)(G*1),N;AE$4,N;AD	a3;E	1075(I),N;Q(N)(G*1),N;AE$6,N;AD	a2;A	H,52a;E	2064(I),N;A(N)(G*1),N;J	N,N;X	a1;T$4,N;A(G)(N*1),N;J	N,N;AR	a2;a1:A$8509703,F;V	M,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn24489(SB)
B	m+0(FP),G
K	40(G),$0;R	a6;B	32(G),G;A	52a,F;g(F)(G*1),N;A	F,H;A	N,S;A	48a,F;a2:AM$128,S;a3:l$65279,S;AG	S,(G)(H*1);J	F,F;U	a5;a4:E	4(I),H;A(G)(H*1),I;A$1,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn24753(SB)
B	m+0(FP),G
K	40(G),$0;R	a6;A	48a,F;J	F,F;a5:AU	CL;Q	CL,D
A D,r0+16(FP)
Y
a6:V	D,D
A D,r0+16(FP)
Y

TEXT ·Fn25249(SB),$64-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	F,H;A(H)(G*1),M;J	M,M;X	a6;E	40(I),N;A(N)(G*1),S;J	S,S;X	a0;E	4(S),P;Q(G)(P*1),P;AE$3,P;AH	a1;a0:E	20(I),P;A(P)(G*1),P;E	164(P),W;J	P,P;A$0,P;u	W,P;J	S,S;U	a2;a1:E	128(S),P;J	S,S;a2:
B	D,m+0(FP)
A	I,l0+8(FP)
A	M,48a;A	N,52a;A	P,44a;A$0,(G)(H*1);X	a3;E	128(S),H;K	P,H;R	a3;A$3,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn24447(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;B	32(D),G
A	l0+8(FP),I
A	48a,M;A	52a,N;A	44a,P;a3:E	28(M),H;A(H)(G*1),S;E-1(S),W;A	W,(G)(H*1);K	S,$1;R	a4;A	M,F;A(G)(F*1),I;B D,(c);A I,8a;O ·gcasmFwdFn24373(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;B	32(D),H;k	·_consts+1248(SB),H;C(H),H;B	64(D),M;j	M,H;y	a8;B	56(D),M;AA$4,H;B(M)(H*1),N;B	8(M)(H*1),G;B	Ty2(SB),I;j	N,I;R	a7;B(G),F;A	48a,I;n$-16;O	F;n$16
B	m+0(FP),D
K	40(D),$0;R	a5;B	32(D),G
A	l0+8(FP),I
A	52a,N;A	44a,P;a4:A(G)(N*1),G;J	G,G;X	a6;r$-128,G;K	P,G;R	a6;A$3,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn24449(SB)
B	m+0(FP),G
K	40(G),$0;X	a6;a5:
Y
a6:
Y
a7:B	N,D;B	Ty1(SB),F;O	Tsig(SB);a8:O	Tbnd(SB);AP	D,D

TEXT ·Fn25323(SB),$112-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
A	80(D),G;A	96(D),N;A	G,S;r	N,G;B	32(D),N;K	G,$65536;AN	a0;O Hp13(SB);U	aa;a0:
A	F,l1+12(FP)
A	H,l3+20(FP)
E-96(S),G;A	G,80(D);K	H,$1;R	a1;A$24,G;U	a2;a1:A$16,G;a2:
B	D,m+0(FP)
A	I,l0+8(FP)
A	M,l2+16(FP)
A	S,100a;T	M,G;A	G,G;E-84(S),H;A	H,96a;A(G)(N*1),G;A	G,76a;A	I,F;A	H,I;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn25324(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a5;B	32(G),H;A	100a,I;E-84(I),M;A(M)(H*1),M;J	D,D;R	a3;E	8(M),N;A(N)(H*1),N;A	N,S;A(S)(H*1),S;T$24,S;k	S,H;C(H),H;B	64(G),S;j	S,H;y	a9;B	56(G),S;AA$4,H;B(S)(H*1),D;B	8(S)(H*1),H;B	Ty4(SB),S;j	D,S;R	a8;A	M,88a;A	N,84a;B(H),M;T$-80,I;A	I,92a;B	G,D;A$79,F;B	H,G;n$-40;O	M;n$40
B	m+0(FP),D
K	40(D),$0;R	a5;A	84a,I;T$4,I
A	l2+16(FP),H
T$272,H
A	l1+12(FP),F
A	76a,M;A	92a,N;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn25312(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;R	a5;J	D,D;R	a4;B	G,D
A	l0+8(FP),I
A	l2+16(FP),F
A	l3+20(FP),M
A	88a,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn24309(SB)
B	m+0(FP),G
K	40(G),$0;R	a5;A	100a,I;V	D,D;U	a7;a3:J	M,M;X	a7;a4:A	D,80a;B	G,D;A	96a,I
A	l0+8(FP),F
B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn24299(SB)
B	m+0(FP),G
K	40(G),$0;X	a6;a5:V	D,D
A D,r0+24(FP)
Y
a6:A	100a,I;A	80a,D;a7:A	I,80(G)
A D,r0+24(FP)
Y
a8:B	S,I;B	Ty1(SB),F;O	Tsig(SB);a9:O	Tbnd(SB);aa:U	aa

TEXT ·Fn25380(SB),$80-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(D),G;E	16(I),H;A	H,68a;A(H)(G*1),I;A	I,64a;A$8746260,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn25192(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a7;J	D,D;R	a0;A$2,D;U	aa;a0:B	32(G),H
A	l1+12(FP),N
J	N,N;R	a3
A	l2+16(FP),S
J	S,S;X	a1
A	l0+8(FP),I
U	a2;a1:
A	l0+8(FP),I
E	772(I),S;A(H)(S*1),S;J	S,S;X	a2;A	64a,S;T$441,S;Q(S)(H*1),S;AE$0,S;AH	a2;E	20(D),S;A$21,(H)(S*1);a2:A	D,F;A$46,M;B	G,D;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn25384(SB)
B	m+0(FP),D
K	40(D),$0;R	a7;B	32(D),H;B	D,G;a3:A	68a,M;A(H)(M*1),I;B	G,D;A$8746260,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn25192(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a7;A	D,60a;B	G,D
A	l0+8(FP),I
A$8398643,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn24524(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a7;A	60a,F;J	F,F;R	a4;A$2,D;U	aa;a4:J	D,D;R	a5;A$2,D;U	aa;a5:
A	l1+12(FP),N
J	N,N;R	a6
A	l0+8(FP),I
A	D,M;V	H,H;B	G,D;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn25366(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a7;A	D,N;a6:A	N,56a;B	G,D
A	l0+8(FP),I
B D,(c);A I,8a;O ·gcasmFwdFn24803(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;X	a8;a7:V	D,D
A D,r0+24(FP)
Y
a8:J	D,D;X	a9;A$42,D;U	aa;a9:B	32(F),F
A	l0+8(FP),G
T$199,G;Q(G)(F*1),I;l$252,I;v	BL,(F)(G*1);A	56a,D;aa:
A D,r0+24(FP)
Y

TEXT ·Fn25412(SB),$0-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(D),G;A	I,I;A(G)(I*1),H;A	F,N;B$0,(G)(N*1);A	H,S;Q(G)(S*1),S;K	S,$34;R	a0;V	D,D;U	a2;a0:A$3,D
A D,r0+24(FP)
Y
a1:A	H,D;A	P,H;a2:E	1(H),S;Q(S)(G*1),S;E	1(H),P;K	S,$92;X	a3;J	S,S;X	a6;K	S,$34;R	a4;U	a5;a3:E	2(H),S;Q(S)(G*1),S;J	S,S;X	a4;E	1(D),S;K	M,S;AH	a8;E	2(H),P;A	S,D;a4:E	1(D),H;K	M,H;AD	a1;U	a7;a5:A(G)(I*1),M;t	M;A	M,(G)(N*1);T$4,F;A	D,(G)(F*1);E	2(H),F;A	F,(G)(I*1);V	D,D;U	a9;a6:A$4,D
A D,r0+24(FP)
Y
a7:A$1,D;U	a9;a8:A$1,D;a9:
A D,r0+24(FP)
Y

TEXT ·Fn25691(SB),$64-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;T$100,F;A	F,F;B	F,48a;A(F)(G*1),I;B D,(c);A I,8a;O ·gcasmFwdFn17305(SB)
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),F;B	48a,G;A$0,(F)(G*1)
A	l1+12(FP),G
T$104,G;A	G,44a;A(G)(F*1),I;B D,(c);A I,8a;O ·gcasmFwdFn17305(SB)
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),F;A	44a,G;A$0,(F)(G*1)
A	l1+12(FP),G
T$108,G;A	G,44a;A(G)(F*1),I;B D,(c);A I,8a;O ·gcasmFwdFn17305(SB)
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),F;A	44a,G;A$0,(F)(G*1)
A	l1+12(FP),G
T$112,G;A	G,44a;A(G)(F*1),I;B D,(c);A I,8a;O ·gcasmFwdFn17305(SB)
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),F;A	44a,G;A$0,(F)(G*1)
A	l1+12(FP),G
T$96,G;A	G,44a;A(G)(F*1),I;B D,(c);A I,8a;O ·gcasmFwdFn17285(SB)
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),H;A	44a,M;A$0,(H)(M*1)
A	l1+12(FP),M
E	4(M),N;A(N)(H*1),I;J	I,I;X	a0
A	l0+8(FP),F
E	12(F),S;k	S,H;C(H),H;B	64(D),S;j	S,H;y	aa;B	56(D),S;AA$4,H;B(H)(S*1),P;B	8(H)(S*1),G;B	Ty6(SB),H;j	P,H;R	a9;A	N,44a;B(G),H;n$-16;O	H;n$16
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),H;A	44a,M;A$0,(H)(M*1)
A	l1+12(FP),M
a0:E	8(M),N;A(N)(H*1),I;J	I,I;X	a1
A	l0+8(FP),F
E	12(F),S;k	S,H;C(H),H;B	64(D),S;j	S,H;y	a8;B	56(D),S;AA$4,H;B(H)(S*1),P;B	8(H)(S*1),G;B	Ty6(SB),H;j	P,H;R	a7;A	N,44a;B(G),H;n$-16;O	H;n$16
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),H;A	44a,M;A$0,(H)(M*1)
A	l1+12(FP),M
a1:E	120(M),N;A(N)(H*1),I;J	I,I;X	a4
A	l0+8(FP),F
E	12(F),S;k	S,H;C(H),H;B	64(D),S;j	S,H;y	a6;B	56(D),S;AA$4,H;B(H)(S*1),P;B	8(H)(S*1),G;B	Ty6(SB),H;j	P,H;R	a5;A	N,44a;B(G),H;n$-16;O	H;n$16
B	m+0(FP),H
K	40(H),$0;X	a3;a2:
Y
a3:B	32(H),H;A	44a,D;A$0,(H)(D*1)
A	l1+12(FP),M
a4:A	M,D;A$0,(H)(D*1)
Y
a5:B	P,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a6:O	Tbnd(SB);a7:B	P,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a8:O	Tbnd(SB);a9:B	P,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);aa:O	Tbnd(SB);AP	D,D

TEXT ·Fn25705(SB),$80-44
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),P
C l7+36(FP),W
B	32(D),G;A	80(D),I;A	I,56a;E-16(I),N;A	N,80(D);E-8(I),N;A	N,68a;A	N,N;T$-4,I;A	I,64a;A	I,S;A	W,P;A	M,W;Am$16,M;V	W,M;l$-16711936,M;s$8,M;Am$24,W;V	W,M;A	M,(G)(N*1);A$0,(G)(S*1);A(G)(P*1),F;A$32,M;A$9380767,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn25605(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a7;J	D,D;R	a0;A$1,F;U	a6;a0:B	G,D;A	64a,I;A	68a,F;A$4,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn25607(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a7;J	D,D;R	a1;A$1,F;U	a6;a1:B	G,D;A	64a,I
A	l3+20(FP),F
A	l4+24(FP),M
B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn25607(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a7
A	l5+28(FP),F
J	F,F;X	a2
A	l6+32(FP),M
J	M,M;X	a2;J	D,D;R	a3;a2:J	D,D;R	a4;A$1,F;U	a6;a3:B	G,D;A	64a,I;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn25607(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a7;J	D,D;X	a5;a4:B	G,D;A	64a,I
A	l1+12(FP),F
B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn25608(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a7;J	D,D;AY	CL;Q	CL,F;U	a6;a5:A$1,F;a6:A	F,60a;B	G,D;A	64a,I;B D,(c);A I,8a;O ·gcasmFwdFn25609(SB)
B	m+0(FP),F
K	40(F),$0;X	a8;a7:V	D,D
A D,r0+40(FP)
Y
a8:A	56a,G;A	G,80(F);A	60a,D
A D,r0+40(FP)
Y

TEXT ·Fn25708(SB),$80-44
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),P
C l7+36(FP),W
B	32(D),G;A	80(D),I;A	I,56a;E-16(I),H;A	H,80(D);E-8(I),H;A	H,68a;A	H,H;T$-4,I;A	I,64a;A	I,N;A	W,S;A	M,P;Am$16,M;V	P,M;l$-16711936,M;s$8,M;Am$24,P;V	P,M;A	M,(G)(H*1);A$0,(G)(N*1);A(G)(S*1),F;A$20,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn25606(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a7;J	D,D;R	a0;A$1,F;U	a6;a0:B	G,D;A	64a,I;A	68a,F;A$4,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn25607(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a7;J	D,D;R	a1;A$1,F;U	a6;a1:B	G,D;A	64a,I
A	l3+20(FP),F
A	l4+24(FP),M
B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn25607(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a7
A	l5+28(FP),F
J	F,F;X	a2
A	l6+32(FP),M
J	M,M;X	a2;J	D,D;R	a3;a2:J	D,D;R	a4;A$1,F;U	a6;a3:B	G,D;A	64a,I;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn25607(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a7;J	D,D;X	a5;a4:B	G,D;A	64a,I
A	l1+12(FP),F
B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn25608(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a7;J	D,D;AY	CL;Q	CL,F;U	a6;a5:A$1,F;a6:A	F,60a;B	G,D;A	64a,I;B D,(c);A I,8a;O ·gcasmFwdFn25609(SB)
B	m+0(FP),F
K	40(F),$0;X	a8;a7:V	D,D
A D,r0+40(FP)
Y
a8:A	56a,G;A	G,80(F);A	60a,D
A D,r0+40(FP)
Y

TEXT ·Fn25710(SB),$80-44
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),P
C l7+36(FP),W
B	32(D),G;A	80(D),I;A	I,56a;E-16(I),N;A	N,80(D);E-8(I),N;A	N,68a;A	N,N;T$-4,I;A	I,64a;A	I,S;A	W,P;A	M,W;Am$16,M;V	W,M;l$-16711936,M;s$8,M;Am$24,W;V	W,M;A	M,(G)(N*1);A$0,(G)(S*1);A(G)(P*1),F;A$16,M;A$9385462,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn25605(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a7;J	D,D;R	a0;A$1,F;U	a6;a0:B	G,D;A	64a,I;A	68a,F;A$4,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn25607(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a7;J	D,D;R	a1;A$1,F;U	a6;a1:B	G,D;A	64a,I
A	l3+20(FP),F
A	l4+24(FP),M
B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn25607(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a7
A	l5+28(FP),F
J	F,F;X	a2
A	l6+32(FP),M
J	M,M;X	a2;J	D,D;R	a3;a2:J	D,D;R	a4;A$1,F;U	a6;a3:B	G,D;A	64a,I;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn25607(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a7;J	D,D;X	a5;a4:B	G,D;A	64a,I
A	l1+12(FP),F
B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn25608(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a7;J	D,D;AY	CL;Q	CL,F;U	a6;a5:A$1,F;a6:A	F,60a;B	G,D;A	64a,I;B D,(c);A I,8a;O ·gcasmFwdFn25609(SB)
B	m+0(FP),F
K	40(F),$0;X	a8;a7:V	D,D
A D,r0+40(FP)
Y
a8:A	56a,G;A	G,80(F);A	60a,D
A D,r0+40(FP)
Y

TEXT ·Fn25712(SB),$80-44
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),P
C l7+36(FP),W
B	32(D),G;A	80(D),I;A	I,56a;E-16(I),N;A	N,80(D);E-8(I),N;A	N,68a;A	N,N;T$-4,I;A	I,64a;A	I,S;A	W,P;A	M,W;Am$16,M;V	W,M;l$-16711936,M;s$8,M;Am$24,W;V	W,M;A	M,(G)(N*1);A$0,(G)(S*1);A(G)(P*1),F;A$20,M;A$9429188,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn25605(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a7;J	D,D;R	a0;A$1,F;U	a6;a0:B	G,D;A	64a,I;A	68a,F;A$4,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn25607(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a7;J	D,D;R	a1;A$1,F;U	a6;a1:B	G,D;A	64a,I
A	l3+20(FP),F
A	l4+24(FP),M
B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn25607(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a7
A	l5+28(FP),F
J	F,F;X	a2
A	l6+32(FP),M
J	M,M;X	a2;J	D,D;R	a3;a2:J	D,D;R	a4;A$1,F;U	a6;a3:B	G,D;A	64a,I;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn25607(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a7;J	D,D;X	a5;a4:B	G,D;A	64a,I
A	l1+12(FP),F
B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn25608(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a7;J	D,D;AY	CL;Q	CL,F;U	a6;a5:A$1,F;a6:A	F,60a;B	G,D;A	64a,I;B D,(c);A I,8a;O ·gcasmFwdFn25609(SB)
B	m+0(FP),F
K	40(F),$0;X	a8;a7:V	D,D
A D,r0+40(FP)
Y
a8:A	56a,G;A	G,80(F);A	60a,D
A D,r0+40(FP)
Y

TEXT ·Fn25775(SB),$0-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(D),G;E	4(F),H;A(H)(G*1),N;J	N,N;R	a0;A	I,F;Q(F)(G*1),F;J	F,F;X	a5;V	D,D
A D,r0+24(FP)
Y
a0:A	F,S;A(S)(G*1),P;Q	R10B,W;E(I)(W*4),Z;A	Z,d;Q(d)(G*1),d;K	d,$8;AT	a1;K	N,d;AD	a4;V	D,D
A D,r0+24(FP)
Y
a1:K	N,$9;AD	a2;V	D,D;U	a6;a2:B	·_consts+1256(SB),q;E(q)(d*4),d;A	d,d;A(d)(G*1),d;E(I)(W*4),I;E	2(I),I;A	I,I;g(G)(I*1),I;l	P,d;s$6,d;l$67108860,d;E(Z)(d*1),W;E(W)(I*4),I;A	I,W;Q(W)(G*1),W;E-8(N),Z;K	W,Z;y	a3;V	D,D;U	a6;a3:E	8(W),d;A	I,Z;a4:C	d,F;s	F,P;A	P,(G)(S*1);r	d,N;A	N,(G)(H*1);A	Z,I;a5:E	2(I),F;g(F)(G*1),F;A	M,I;A	F,(G)(I*1);A$1,D;a6:
A D,r0+24(FP)
Y

TEXT ·Fn25865(SB),$80-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(D),G;A	G,60a;E-16(G),H;A	H,80(D);J	I,I;X	a2;E-4(G),F;A	F,68a;A$4,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn25836(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;B	32(D),G
A	l0+8(FP),I
E	220(I),H;E	391(I),N;Q(G)(N*1),N;A(H)(G*1),H;AE$5,N;AD	a0;l$768,H;K	H,$768;AU	SIB;Q	SIB,H;U	a1;a0:AE$11,H;Ay	R8B;Q	R8B,H;a1:J	H,H;X	a2;E	416(I),H;A	H,64a;A(H)(G*1),I;A	68a,F;A$4,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn14991(SB);C 24a,D
B	m+0(FP),G
B	32(G),H;A	64a,N;A	D,(H)(N*1);B	G,D
A	l0+8(FP),I
a2:V	F,F;A	F,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn25846(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a4;J	D,D;R	a7;B	32(G),H;A	60a,M;E-4(M),N;E-3(M),S;E-2(M),P;E-1(M),W;Q(N)(H*1),N;Q(S)(H*1),S;Q(P)(H*1),P;Q(W)(H*1),W
A	l0+8(FP),I
J	I,I;X	a6
A	l1+12(FP),Z
J	Z,Z;X	a6;E	43(Z),d;v	R11B,(H)(d*1);E	42(Z),W;v	R10B,(H)(W*1);E	41(Z),W;v	R9B,(H)(W*1);E	40(Z),S;v	R8B,(H)(S*1);J	P,P;R	a3;E	8(Z),F;AM$131072,(H)(F*1);U	a6;a3:B	G,D;A$8538810,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn25808(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:V	D,D
A D,r0+24(FP)
Y
a5:A	60a,M;a6:A$3,D;U	a8;a7:A	60a,M;V	D,D;a8:A	M,80(G)
A D,r0+24(FP)
Y

TEXT ·Fn25868(SB),$80-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(D),G;A	G,60a;E-16(G),H;A	H,80(D);J	I,I;X	a2;E-4(G),F;A	F,68a;A$4,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn25836(SB)
B	m+0(FP),D
K	40(D),$0;R	a7;B	32(D),G
A	l0+8(FP),I
E	220(I),H;E	391(I),N;Q(N)(G*1),N;A(H)(G*1),H;AE$5,N;AD	a0;l$768,H;K	H,$768;AU	SIB;Q	SIB,H;U	a1;a0:AE$11,H;Ay	R8B;Q	R8B,H;a1:J	H,H;X	a2;E	416(I),H;A	H,64a;A(H)(G*1),I;A	68a,F;A$4,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn14991(SB);C 24a,D
B	m+0(FP),G
B	32(G),H;A	64a,N;A	D,(H)(N*1);B	G,D
A	l0+8(FP),I
a2:V	F,F;A	F,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn25846(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a7;J	D,D;X	a3;A	60a,M;V	D,D;U	a9;a3:B	32(G),H;A	60a,M;E-4(M),N;Q(N)(H*1),N;z$24,N;J	N,N;AS	a6;E-1(M),F;Q(F)(H*1),F;E-3(M),I;Q(I)(H*1),I;E-2(M),S;Q(S)(H*1),S;z$16,I;AM	F,I;z$8,S;AM	I,S;AM	S,N
A	l0+8(FP),F
J	F,F;X	a4
A	l1+12(FP),I
J	I,I;X	a4;E	268(I),S;A	N,(H)(S*1);T$8,I;AM$1,(H)(I*1);a4:T$536,F;A(H)(F*1),I;J	I,I;X	a5;A$3,D;U	a9;a5:A	N,(H)(F*1);A$3,D;U	a9;a6:B	G,D
A	l0+8(FP),I
A$9018971,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn25816(SB)
B	m+0(FP),G
K	40(G),$0;X	a8;a7:V	D,D
A D,r0+24(FP)
Y
a8:A	60a,M;V	D,D;a9:A	M,80(G)
A D,r0+24(FP)
Y

TEXT ·Fn26209(SB),$88-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(D),G;V	H,H;U	a1;a0:A$0,(G)(N*1);T$4,H;a1:K	H,$12;X	a2;E(H)(I*1),N;E	14156(N),N;A	N,N;A(G)(N*1),S;J	S,S;X	a0;B	N,72a;A	H,60a;E-4(S),F;A	F,F;A(G)(F*1),I;B D,(c);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G
A	l1+12(FP),F
A	l0+8(FP),I
A	60a,H
A	l2+16(FP),M
B	72a,N;U	a0;a2:B	·_consts+1264(SB),F;T	I,F;A(G)(F*1),I;B D,(c);A I,8a;O ·gcasmFwdFn26114(SB)
B	m+0(FP),D
B	32(D),F;B	·_consts+1264(SB),G
A	l0+8(FP),H
T	H,G;A$0,(F)(G*1);V	G,G;U	a4;a3:A	G,56a;E(G)(H*1),G;E	14144(G),G;A	G,G;B	G,72a;A(F)(G*1),I;B D,(c);A I,8a;O ·gcasmFwdFn26114(SB)
B	m+0(FP),D
B	32(D),F;B	72a,G;A$0,(F)(G*1);A	56a,G;T$4,G
A	l0+8(FP),H
a4:K	G,$12;R	a3
A	l2+16(FP),G
A	G,G;A(F)(G*1),I;J	I,I;X	a5;B	G,72a;B D,(c);A I,8a;O ·gcasmFwdFn26114(SB)
B	m+0(FP),D
B	32(D),F;B	72a,G;A$0,(F)(G*1)
A	l0+8(FP),H
a5:B	·_consts+1272(SB),G;T	H,G;A(F)(G*1),G;K	G,$2;AS	a6
A	l1+12(FP),H
A	H,H;A(F)(H*1),M;J	M,M;X	a6;B	H,72a;AZ$420,G,M;T$-412,M;U	a8;a6:
Y
a7:A	48a,N;AF	N;E-420(G),M;B	72a,H;A	N,G;a8:K	G,$1;AR	ab;A	M,44a;A	G,48a;A(F)(H*1),G;A	G,36a;E(M)(G*1),G;E	12(G),G;A	G,G;B	G,64a;A(F)(G*1),I;B D,(c);A I,8a;O ·gcasmFwdFn26114(SB)
B	m+0(FP),D
B	32(D),F;B	64a,G;A$0,(F)(G*1);A	44a,G;A	36a,H;T	G,H;A	H,40a;V	I,I;U	aa;a9:A	I,52a;E(I)(H*1),G;A	G,G;B	G,64a;A(F)(G*1),I;B D,(c);A I,8a;O ·gcasmFwdFn26114(SB)
B	m+0(FP),D
B	32(D),F;B	64a,G;A$0,(F)(G*1);A	52a,I;T$4,I;A	44a,G;A	40a,H;aa:K	I,$12;R	a9;U	a7;ab:A(F)(H*1),G;J	G,G;X	ac;T$-4,G;A	G,G;A(F)(G*1),I;B D,(c);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),F;B	72a,H;ac:A$0,(F)(H*1);U	a6

TEXT ·Fn26765(SB),$32-32
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),N
C l5+28(FP),S
B	32(D),G;A	M,D;V	P,P;U	a1;a0:A	N,W;g(W)(G*1),W;T	W,P;T$2,N;AF	M;a1:J	M,M;R	a0;A	H,M;U	a3;a2:A	S,N;g(N)(G*1),N;T	N,P;T$2,S;AF	H;a3:J	H,H;R	a2;E(M)(D*1),H;A	H,N;s$1,H;T	P,H;J	N,N;R	a4
A	I,l0+8(FP)
A	F,l1+12(FP)
A	D,12a;A	M,8a;B	G,16a;A	N,4a;A	H,0a;O Hp2(SB);A	4a,D;J	D,D
A	l1+12(FP),F
B	16a,G
A	l0+8(FP),I
A	0a,H;A	8a,M;A	D,N;A	12a,D;a4:X	aa;A	D,S;A	H,D;B	G,H;V	G,G;DIVL	N;V	G,G;U	a6;a5:E(I)(F*2),I;t	G;a6:K	M,G;X	a9;V	N,N;U	a8;a7:E(N)(I*1),P;A	P,P;AG	D,(H)(P*1);T$2,N;a8:E(S)(S*1),P;K	N,P;R	a7;U	a5;a9:
Y
aa:O	Tdiv(SB);AP	D,D

TEXT ·Fn26792(SB),$24-36
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),P
AZ$1336,S,G;B	32(D),D;E(I)(G*1),G;E	8(G),G;E(M)(S*4),I;E	40(I),I;K	P,$3;A$3,W;Af	W,P;K	S,P;Aa	S,P;A	P,4a;U	a1;a0:E	4(G),F;E	20(G),M;A	q,(D)(M*1);E	16(G),M;A	I,(D)(M*1);E	12(G),I;A	P,(D)(I*1);E	8(G),I;A	W,(D)(I*1);A	F,F;z$2,H;C	d,d;B	F,I;B	d,F;AV	F,H;An	q,H;T	H,W;z$2,N;C	Z,F;AV	F,N;T	N,W;A	W,(D)(I*1);T$1336,G;t	S;A	8a,I;T$4,I
A	l1+12(FP),F
A	l3+20(FP),H
A	l2+16(FP),M
A	l4+24(FP),N
A	4a,P;a1:K	S,P;X	a3;A	I,8a;A	I,W;E-4(G),Z;A	Z,Z;A	G,d;A(W)(D*1),W;A(Z)(D*1),Z;A(d)(D*1),d;J	S,S;Az	R15B;Q	R15B,q;E(M)(q*4),P;E	16(P),P;A	P,P;E(M)(q*4),I;E	24(I),I;A	I,I;E(M)(q*4),q;E	32(q),q;A	q,q;A(P)(D*1),P;A(I)(D*1),I;A(q)(D*1),q;AE$0,H;AD	a2;J	d,d;X	a2;A	S,12a;C	F,M;B	M,F;A$1,S;z	F,S;J$131077,S;AU	DIB;Q	DIB,M;A	H,S;r	M,S
A	l1+12(FP),F
A	l2+16(FP),M
A	S,H;A	12a,S;a2:AE$0,N;AD	a0;J	Z,Z;X	a0;C	F,F;A$1,M;z	F,M;J$65539,M;AU	DIB;Q	DIB,M;A	N,F;r	M,F
A	l2+16(FP),M
A	F,N
A	l1+12(FP),F
U	a0;a3:
Y

TEXT ·Fn26827(SB),$160-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),N
B	32(D),G;E-3(I),P;A$4,I;U	a1;a0:A	88a,W
A	l1+12(FP),F
E(F)(W*1),P;A	68a,I;AF	I
B	m+0(FP),D
A	l3+20(FP),H
A	l2+16(FP),M
a1:J	I,I;X	a4;A	I,68a;A	P,88a;A	H,W;Q(G)(W*1),W;A	M,Z;Q(G)(Z*1),Z;A	Z,132a;A	P,d;Q(G)(d*1),d;A	d,128a;E	1(P),q;A	q,84a;A	q,S;Q(G)(S*1),D;A	D,124a;E	2(P),q;A	q,80a;A	q,q;B	q,144a;Q(G)(q*1),M;A	M,120a;E	3(P),H;A	H,76a;A	H,H;Q(G)(H*1),I;E	4(P),F;A	F,72a;A	F,F;B	F,136a;Q(G)(F*1),F;A	F,116a;T$5,P;A	P,P;Q(G)(P*1),P;A	P,112a;r	D,d;A	d,64a;AV$31,d;r	M,D;A	D,108a;AV$31,D;r	I,F;A	F,104a;AV$31,F;A	116a,q;r	q,P;A	P,100a;AV$31,P;A	124a,Z;r	q,Z;A	Z,96a;AV$31,Z;r	I,M;A	M,92a;AV$31,M;A	64a,q;V	d,q;r	d,q;A	108a,d;V	D,d;r	D,d;A	d,D;A	104a,d;V	F,d;r	F,d;A	d,F;A	100a,d;V	P,d;r	P,d;A	96a,P;V	Z,P;r	Z,P;s$1,P;A	92a,Z;V	M,Z;r	M,Z;E(P)(Z*2),P;A	N,Z;Q(G)(Z*1),Z;K	W,q;Ay	R15B;Q	R15B,q;K	W,D;Ay	AL;Q	AL,D;l	D,q;K	W,F;Ay	AL;Q	AL,D;l	D,q;K	W,d;Ay	R11B;Q	R11B,W;l	W,q;A	132a,W;K	W,P;Ay	R10B;Q	R10B,P;l	q,P;Aq	P;J	P,P;X	a2;A	108a,W;t	W;A	104a,d;t	d;A	128a,q;A	P,D;A	120a,P;A	q,F;r	P,q;t	q;A	Z,M;A	112a,Z;r	I,Z;t	Z;K	W,$3;Ar	R11B;Q	R11B,W;K	d,$3;Ar	R13B;Q	R13B,d;l	d,W;K	q,$3;Ar	R13B;Q	R13B,d;l	d,W;K	Z,$3;Ar	R12B;Q	R12B,Z;J	Z,W;X	a3;E(F)(F*2),W;E(W)(P*2),W;A	124a,Z;E(W)(Z*2),W;E(W)(I*1),W;E	4(W),W;s$3,W;v	R11B,(G)(S*1);E(F)(P*2),W;E(W)(Z*2),W;E(W)(I*2),W;A	116a,d;E(W)(d*1),W;E	4(W),W;s$3,W;B	144a,q;v	R11B,(G)(q*1);E(Z)(P*2),W;E(W)(I*2),W;E(W)(d*2),W;A	112a,Z;E(W)(Z*1),W;E	4(W),W;s$3,W;v	R11B,(G)(H*1);E(P)(I*2),P;E(P)(d*2),P;E(Z)(Z*2),W;E(P)(W*1),P;E	4(P),P;s$3,P;B	136a,W;v	R10B,(G)(W*1);U	a0;a2:A	P,D;A	Z,M;a3:A	D,I;A	M,F;A	84a,M;A	80a,H;A	76a,N;A	72a,S
B	m+0(FP),D
B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;A S,28a;O ·gcasmFwdFn26811(SB)
B	m+0(FP),D
B	32(D),G
A	l4+24(FP),N
U	a0;a4:
Y

TEXT ·Fn2685(SB),$160-36
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),N
AI	AL,(D);J	H,H;X	ac
A	N,l4+24(FP)
B	32(D),G;A	F,S;B	S,136a;A(G)(S*1),P;T	I,P;A	P,P;A	M,W;A	N,M;Am$16,N;V	M,N;l$-16711936,N;s$8,N;A	M,Z;Am$24,Z;V	N,Z;A	Z,(G)(P*1);A(S)(G*1),N;A(W)(G*1),P;E(I)(N*1),N;E	4(N),N;A	N,N;A	P,(G)(N*1);J	M,M;X	a0
A	I,l0+8(FP)
B	G,144a;A(G)(S*1),G;E(G)(I*1),I;E	8(I),I;A	H,F;B D,(c);A I,8a;A F,12a;A M,16a;O Hp12(SB);B	144a,G
A	l0+8(FP),I
A	l4+24(FP),M
B	136a,S;a0:A(S)(G*1),F;E(I)(F*1),H;E(I)(F*1),N;E	4(N),N;K	H,$-4;X	ab;E	4(M),P;K	P,$23;AH	aa;J$3,N;R	a1;A	N,Z;A$-1,N;U	a8;a1:A	N,N;Q(N)(G*1),N;NOTL	N;Q	R8B,N;B	·_consts+160(SB),P;E(P)(N*4),N;A	N,N;A(G)(N*1),N;A	N,W;V$16777215,N;E(I)(F*1),Z;E	5(Z),Z;K	M,$-3;X	a2;J$3,Z;R	a3;a2:E	3(M),P;U	a8;a3:E(I)(F*1),Z;E	5(Z),Z;A	Z,Z;Q(Z)(G*1),Z;V	Z,W;V$16777215,W;Q	R11B,W;E(P)(W*4),W;A	W,W;s$8,N;V(G)(W*1),N;E(I)(F*1),W;E	6(W),W;K	M,$-2;X	a4;J$3,W;R	a5;a4:E	2(M),P;A	W,Z;U	a8;a5:E(I)(F*1),W;E	6(W),W;A	W,W;Q(W)(G*1),W;V	N,W;Q	R11B,W;E(P)(W*4),W;A	W,W;s$8,N;V(G)(W*1),N;E(I)(F*1),W;E	7(W),W;K	M,$-1;X	a6;J$3,W;R	a7;a6:E	1(M),P;A	W,Z;U	a8;a7:E(I)(F*1),W;E	7(W),W;A	W,W;Q(W)(G*1),W;V	N,W;Q	R11B,W;E(P)(W*4),W;A	W,W;s$8,N;E(I)(F*1),F;E	8(F),F;V(G)(W*1),N;A	M,P;A	F,Z;a8:A	H,52a;A	P,56a;A	P,F;A$3435973837,I;Ak	I,F;Aw$36,F;K	F,$1;R	a9;V	D,D;V	I,I;V	W,W;V	d,d;U	al;a9:B	F,128a;A	Z,68a;E-1(F),I;V	W,W;V	d,d;V	q,q;V	D,D;A	D,76a;U	ak;aa:A$-1,D;U	ae;ab:V	D,D;U	ad;ac:A$-6,D
A D,r0+32(FP)
Y
ad:E(M)(H*1),F;E	8(F),F;A	F,F;A	D,I;Am$16,D;V	I,D;l$-16711936,D;s$8,D;Am$24,I;V	D,I;A	I,(G)(F*1);A(G)(S*1),F;E(M)(F*1),F;E	12(F),F;A	F,(G)(S*1);V	D,D
A D,r0+32(FP)
Y
ae:K	P,$8;AD	ai;af:J	P,P;X	ag;A	N,F;Q(F)(G*1),F;V	D,F;Q	CL,F;B	·_consts+160(SB),I;E(I)(F*4),F;A	F,F;s$8,D;V(G)(F*1),D;K	P,$1;X	ag;E	1(N),F;Q(F)(G*1),F;V	D,F;Q	CL,F;E(I)(F*4),F;A	F,F;s$8,D;V(G)(F*1),D;K	P,$2;X	ag;E	2(N),F;Q(F)(G*1),F;V	D,F;Q	CL,F;E(I)(F*4),F;A	F,F;s$8,D;V(G)(F*1),D;K	P,$3;X	ag;E	3(N),F;Q(F)(G*1),F;V	D,F;Q	CL,F;E(I)(F*4),F;A	F,F;s$8,D;V(G)(F*1),D;K	P,$4;X	ag;E	4(N),F;Q(G)(F*1),F;V	D,F;Q	CL,F;E(I)(F*4),F;A	F,F;s$8,D;V(G)(F*1),D;K	P,$5;X	ag;E	5(N),F;Q(F)(G*1),F;V	D,F;Q	CL,F;E(I)(F*4),F;A	F,F;s$8,D;V(G)(F*1),D;K	P,$6;X	ag;E	6(N),F;Q(F)(G*1),F;V	D,F;Q	CL,F;E(I)(F*4),F;A	F,F;s$8,D;V(G)(F*1),D;ag:NOTL	D;U	ad;ah:A	F,N;A	I,P;ai:A	N,F;Q(F)(G*1),F;V	D,F;Q	CL,F;s$8,D;E	1(N),I;A	I,I;Q(I)(G*1),I;E	2(N),W;A	W,W;Q(W)(G*1),W;E	3(N),Z;A	Z,Z;Q(Z)(G*1),Z;E	4(N),d;A	d,d;Q(d)(G*1),d;B	·_consts+160(SB),q;E(q)(F*4),F;A	F,F;V(G)(F*1),D;V	D,I;Q	BL,F;E(q)(F*4),F;A	F,F;s$8,D;V(G)(F*1),D;V	D,W;Q	R11B,F;E(q)(F*4),F;A	F,F;s$8,D;V(G)(F*1),D;V	D,Z;Q	R12B,F;E(q)(F*4),F;A	F,F;s$8,D;V(G)(F*1),D;V	D,d;Q	R13B,F;E(q)(F*4),F;A	F,F;s$8,D;V(G)(F*1),D;E	5(N),F;A	F,F;Q(F)(G*1),F;V	D,F;Q	CL,F;E(q)(F*4),F;A	F,F;s$8,D;V(G)(F*1),D;E	6(N),F;A	F,F;Q(F)(G*1),F;V	D,F;Q	CL,F;E(q)(F*4),F;A	F,F;s$8,D;V(G)(F*1),D;E	7(N),F;A	F,F;Q(F)(G*1),F;V	D,F;Q	CL,F;E(q)(F*4),F;A	F,F;s$8,D;V(G)(F*1),D;E	8(N),F;E-8(P),I;K	I,$7;AT	ah;A	I,P;A	F,N;U	af;aj:E-1(M),D;A	64a,Z;T$20,Z
A	l4+24(FP),M
B	136a,S;A	I,W;A	F,d;A	N,q;A	P,76a;B	128a,F;A	56a,P;A	H,N;A	D,I;A	52a,H;ak:A	Z,64a;A	I,72a;A	Z,S;V(G)(S*1),N;A	N,92a;A	N,S;s$22,N;l$1020,N;s$14,S;l$1020,S;A	S,116a;A	92a,H;s$6,H;l$1020,H;A	92a,M;Q	DIB,M;E	16(Z),P;A	P,P;V(G)(P*1),W;A	W,88a;A	W,P;s$22,W;l$1020,W;s$14,P;l$1020,P;A	P,112a;A	88a,F;s$6,F;l$1020,F;A	88a,I;Q	BL,I;E	12(Z),D;A	D,D;V(G)(D*1),d;A	d,84a;A	d,D;s$22,d;l$1020,d;A	d,108a;s$14,D;l$1020,D;A	D,104a;A	84a,P;s$6,P;l$1020,P;B	·_consts+184(SB),D;T	D,H;A(G)(H*1),H;T	D,F;T	D,P;A	84a,S;Q	R9B,S;B	·_consts+192(SB),d;B	d,120a;E(d)(M*4),M;A	M,M;V(G)(M*1),H;E(d)(I*4),I;A	I,I;A(I)(G*1),I;V(G)(F*1),I;E(d)(S*4),F;A	F,F;A(F)(G*1),F;V(G)(P*1),F;E	8(Z),M;A	M,M;V(G)(M*1),q;A	q,M;s$22,q;l$1020,q;A	M,S;s$14,M;l$1020,M;A	S,P;s$6,S;l$1020,S;T	D,S;Q	R10B,P;E(d)(P*4),P;A	P,P;A(P)(G*1),P;V(G)(S*1),P;A	P,100a;E	4(Z),S;A	S,S;A	76a,Z;V(G)(S*1),Z;A	Z,80a;A	Z,S;s$22,Z;l$1020,Z;B	·_consts+168(SB),d;T	d,N;T	d,W;A	108a,P;T	d,P;T	d,q;T	d,Z;A	Z,96a;s$14,S;l$1020,S;B	·_consts+176(SB),Z;A	116a,d;T	Z,d;V(G)(d*1),H;V(G)(N*1),H;A	112a,N;T	Z,N;V(G)(N*1),I;V(G)(W*1),I;A	104a,N;T	Z,N;V(G)(N*1),F;V(G)(P*1),F;T	Z,M;A	100a,N;V(G)(M*1),N;V(G)(q*1),N;E(Z)(S*1),M;A	80a,S;A	S,P;s$6,S;l$1020,S;T	D,S;Q	R10B,P;B	120a,W;E(W)(P*4),P;A	P,P;A(P)(G*1),P;V(G)(S*1),P;V(G)(M*1),P;A	96a,M;V(G)(M*1),P;A	72a,M;K	M,$1;R	aj;B	128a,M;E(M)(M*4),S;A	68a,W;E(W)(S*4),Z;E-20(Z),Z;B	136a,S;A	P,D;A	F,W;A	I,d;B	M,F
A	l4+24(FP),M
A	56a,P;A	N,I;A	H,N;A	52a,H;al:A	Z,60a;E	16(Z),q;E	12(Z),S;E	8(Z),H;E	4(Z),M;A	Z,P;V(G)(P*1),N;Q	R8B,P;s$8,N;B	·_consts+160(SB),Z;E(Z)(P*4),P;A	P,P;V(G)(P*1),N;Q	R8B,P;E(Z)(P*4),P;A	P,P;s$8,N;V(G)(P*1),N;Q	R8B,P;E(Z)(P*4),P;A	P,P;s$8,N;V(G)(P*1),N;Q	R8B,P;E(Z)(P*4),P;A	P,P;V(G)(P*1),D;V(G)(M*1),D;s$8,N;V	N,D;Q	AL,M;E(Z)(M*4),M;A	M,M;s$8,D;V(G)(M*1),D;Q	AL,M;E(Z)(M*4),M;A	M,M;s$8,D;V(G)(M*1),D;Q	AL,M;E(Z)(M*4),M;A	M,M;s$8,D;V(G)(M*1),D;Q	AL,M;E(Z)(M*4),M;A	M,M;V(G)(M*1),I;V(G)(H*1),I;s$8,D;V	I,D;Q	AL,I;E(Z)(I*4),I;A	I,I;s$8,D;V(G)(I*1),D;Q	AL,I;E(Z)(I*4),I;A	I,I;s$8,D;V(G)(I*1),D;Q	AL,I;E(Z)(I*4),I;A	I,I;s$8,D;V(G)(I*1),D;Q	AL,I;E(Z)(I*4),I;A	I,I;V(G)(I*1),W;V(G)(S*1),W;s$8,D;V	W,D;Q	AL,I;E(Z)(I*4),I;A	I,I;s$8,D;V(G)(I*1),D;Q	AL,I;E(Z)(I*4),I;A	I,I;s$8,D;V(G)(I*1),D;Q	AL,I;E(Z)(I*4),I;A	I,I;s$8,D;V(G)(I*1),D;Q	AL,I;E(Z)(I*4),I;A	I,I;V(G)(I*1),d;V(G)(q*1),d;s$8,D;V	d,D;Q	AL,I;E(Z)(I*4),I;A	I,I;s$8,D;V(G)(I*1),D;Q	AL,I;E(Z)(I*4),I;A	I,I;s$8,D;V(G)(I*1),D;Q	AL,I;E(Z)(I*4),I;A	I,I;s$8,D;V(G)(I*1),D;Q	AL,I;E(Z)(I*4),I;A	I,I;AZ$-20,F,F;s$8,D;A	60a,N;T$20,N;A	56a,W;E(F)(W*1),P;V(G)(I*1),D;A	52a,H
A	l4+24(FP),M
B	136a,S;U	ae

TEXT ·Fn27070(SB),$56-12
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),F;V	G,G;U	a1;a0:A$0,(F)(H*1);T$4,G;a1:K	G,$8;X	a3;E(G)(I*1),H;E	252900(H),H;A	H,H;B	·_consts+1280(SB),M;T	I,M;A(F)(M*1),M;A(F)(H*1),N;J	M,M;X	a2;T	N,N;a2:J	N,N;X	a0;B	H,40a;A	G,36a;E-4(N),G;A	G,G;A(F)(G*1),I;B D,(c);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),F;A	36a,G
A	l0+8(FP),I
B	40a,H;U	a0;a3:B	·_consts+1288(SB),G;T	I,G;B$0,(F)(G*1);B	·_consts+1296(SB),G;T	I,G;A(F)(G*1),G;J	G,G;X	a4;T$-4,G;A	G,G;A(F)(G*1),I;B D,(c);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),F
A	l0+8(FP),I
a4:B	·_consts+1296(SB),G;T	I,G;A$0,(F)(G*1);B	·_consts+1304(SB),G;T	I,G;A(F)(G*1),G;J	G,G;X	a5;T$-4,G;A	G,G;A(F)(G*1),I;B D,(c);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),F
A	l0+8(FP),I
a5:B	·_consts+1304(SB),G;T	I,G;A$0,(F)(G*1);V	G,G;U	a7;a6:A$0,(F)(H*1);T$4,G;a7:K	G,$8;X	a8;E(G)(I*1),H;E	252924(H),H;A	H,H;A(F)(H*1),M;J	M,M;X	a6;B	H,40a;A	G,32a;E-4(M),G;A	G,G;A(F)(G*1),I;B D,(c);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),F;A	32a,G
A	l0+8(FP),I
B	40a,H;U	a6;a8:
Y

TEXT ·Fn27081(SB),$80-24
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(D),G;A	80(D),N;A	N,64a;E-16(N),S;A	S,80(D);B	·_consts+1312(SB),S;T	I,S;A(S)(G*1),S;J	F,F;R	a0;E	8(S),P;A(P)(G*1),P;E-4(N),W;A	P,(G)(W*1);T$12,S;A(S)(G*1),S;E-8(N),P;A	S,(G)(P*1);U	a2;a0:A	S,68a;A	S,P;A(P)(G*1),F;T$4,S;A(S)(G*1),M;E-4(N),G;T$-8,N;A	H,I;A	G,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn27084(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),G;A	64a,M;E-4(M),N;A(N)(G*1),N;A	68a,S;E	8(S),P;A(P)(G*1),P;K	P,N;AS	a1;E-8(M),N;A(N)(G*1),N;T$12,S;A(S)(G*1),S;K	S,N;AS	a1
A	l0+8(FP),I
A	l3+20(FP),H
A	M,N;U	a2;a1:
A	l0+8(FP),N
T$44,N;A(N)(G*1),I;A$7,F;A$8580210,M;V	H,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn26098(SB)
B	m+0(FP),D
K	40(D),$0;R	a3
A	l0+8(FP),I
A	l3+20(FP),H
A	64a,N;a2:E-4(N),M;E-8(N),G;A	H,F;A	G,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn27082(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),G;A	64a,N;E-4(N),S;A(S)(G*1),F;T$-8,N;A(N)(G*1),M
A	l0+8(FP),I
A	l2+16(FP),H
B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn27083(SB)
B	m+0(FP),D
K	40(D),$0;R	a3
A	l0+8(FP),I
A	l3+20(FP),F
B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn27085(SB)
B	m+0(FP),D
K	40(D),$0;R	a3
A	l0+8(FP),I
B D,(c);A I,8a;O ·gcasmFwdFn27086(SB)
B	m+0(FP),F
K	40(F),$0;R	a3;A	64a,D;A	D,80(F)
Y
a3:
Y

TEXT ·Fn27099(SB),$8-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),F;A	80(D),G;E-16(G),H;A	H,80(D);A	I,H;A(F)(H*1),H;K	G,$4;R	a0;O Hp13(SB);U	a1;a0:E	220(I),M;E-4(G),N;E	224(I),S;A$1,(F)(S*1);A	M,M;A	N,(F)(M*1);B	·_consts+1320(SB),M;T	H,M;A$17317,(F)(M*1);B	·_consts+1328(SB),M;T	H,M;A$17318,(F)(M*1);B	·_consts+1336(SB),M;T	H,M;A$17319,(F)(M*1);B	·_consts+1344(SB),M;T	H,M;A$17319,(F)(M*1);B	·_consts+1352(SB),M;T	H,M;A$17319,(F)(M*1);B	·_consts+1360(SB),M;T	H,M;A$17319,(F)(M*1);B	·_consts+1344(SB),M;T	H,M;A$17320,(F)(M*1);B	·_consts+1360(SB),M;T	H,M;A$17321,(F)(M*1);B	·_consts+1320(SB),M;T	H,M;A$17322,(F)(M*1);B	·_consts+1328(SB),M;T	H,M;A$17323,(F)(M*1);B	·_consts+1336(SB),M;T	H,M;A$17324,(F)(M*1);B	·_consts+1352(SB),M;T	H,M;A$17325,(F)(M*1);T$216,I;A$0,(F)(I*1);B	·_consts+1368(SB),I;T	H,I;A(F)(I*1),F;A	G,80(D);J	F,F;AY	CL;Q	CL,D
A D,r0+16(FP)
Y
a1:U	a1

TEXT ·Fn27135(SB),$176-36
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),P
B	32(D),G;B	·_consts+1376(SB),Z;T	I,Z;A(Z)(G*1),Z;E	4076(F),d;A	Z,(G)(d*1);An	M,Z;B	·_consts+1384(SB),d;T	I,d;A(d)(G*1),d;E	4072(F),q;T	Z,d;T	H,d;A	d,(G)(q*1);B	·_consts+1392(SB),d;T	I,d;A(d)(G*1),d;E	4048(F),q;E(d)(Z*4),Z;E(Z)(H*4),Z;A	Z,(G)(q*1);B	·_consts+1400(SB),Z;T	P,Z;B	·_consts+1408(SB),d;T	P,d;B	·_consts+1416(SB),S;T	I,S;A(S)(G*1),S;T$77,S;Q(G)(S*1),S;Q(Z)(G*1),Z;v	R12B,119a;Q(d)(G*1),d;v	R13B,118a;E	133(F),W;J	S,S;A	q,S;A$3,q;A$1,Z;u	Z,q;A	q,140a;Q	119a,Z;U	a1;a0:E-109(W),N;A	N,N;k	G,N;C(N),N;z$2,d;B	N,F;s	F,d;Q	R13B,F;A	W,N;E-113(W),d;A	d,d;k	G,d;z$2,Z;E-1(W),D;A	D,D;T$1336,W;AF	q;K	F,$4;A$4,P;BA	P,F;v	CL,(G)(N*1);C(d),F;s	F,Z;Q	R12B,F;K	F,$4;BA	P,F;v	CL,(G)(D*1)
B	m+0(FP),D
A	l1+12(FP),F
A	l4+24(FP),N
A	l6+32(FP),P
Q	119a,Z;Q	118a,d;a1:J	q,q;R	a0
A	I,l0+8(FP)
A	M,l2+16(FP)
B	G,160a;A	S,156a;E	4024(F),q;B	·_consts+1424(SB),W;T	I,W;A(W)(G*1),W;B	·_consts+1432(SB),N;T	I,N;A(N)(G*1),N;E	4(F),D;A	H,(G)(D*1);A	F,D;A	M,(G)(D*1);E	4088(F),D;z$5,M;Aq	M;A	M,(G)(D*1);E	4080(F),D;A	H,M;z$5,H;Aq	H;A	H,(G)(D*1);A	q,q;A(q)(G*1),q;E	4052(F),D;E	4054(F),H;E	4032(F),P;E	4053(F),I;E	4092(F),S
A	l2+16(FP),G
T	G,d;r	d,W;z$5,W;E(M)(Z*1),d;A	d,148a;T$4084,F;r	d,N;z$5,N;K	G,q;Az	R13B;B	160a,G;v	R13B,(G)(D*1);v	R13B,(G)(H*1);A(P)(G*1),D;K	M,D;Az	R10B;v	R10B,(G)(I*1);A	W,(G)(S*1);A	N,(G)(F*1);Q	R10B,F;K	Z,$1;y	a2;A	F,I;U	a3;a2:E-1(M),I;K	D,I;Av	BL;Q	BL,I;A	I,N;A	F,I;A	N,F;a3:A	Z,N
A	l1+12(FP),Z
E	1356(Z),S;A(S)(G*1),S;E	4055(Z),P;E	1360(Z),W;Q	R13B,d;J	S,S;u	F,I;v	BL,(G)(P*1);A(W)(G*1),F;J	F,F;R	a4
A	l2+16(FP),P
K	P,q;Q	118a,H;A	Z,P
A	l2+16(FP),Z
U	a6;a4:A	Z,P;Q	118a,Z;K	Z,$1;y	a5;A	Z,H
A	l2+16(FP),Z
K	Z,q;U	a6;a5:A	Z,W
A	l2+16(FP),Z
E-1(Z),d;K	q,d;Av	R13B;v	R13B,(G)(H*1);Q	R13B,d;K	Z,q;A	W,H;a6:A	I,128a;AR	a7;A	156a,q;A(q)(G*1),W;E	8(P),I;A(I)(G*1),I;z$2,I;r	I,W;A	W,I;A(I)(G*1),I;U	a8;a7:A	156a,q;V	I,I;a8:E	4060(P),W;A	I,(G)(W*1);K	M,D;AR	a9;A(q)(G*1),D;T$-4,D;A	D,D;A(D)(G*1),D;U	aa;a9:V	D,D;aa:E	4056(P),I;A	D,(G)(I*1);AE$0,Z;AH	ab;AE$0,H;AD	ab;J	F,F;X	ab;E	12(P),d;v$0,(G)(d*1);A	M,W;U	ak;ab:AE$0,N;AD	ac;AE$0,M;AD	ad;ac:E	12(P),D;v$1,(G)(D*1);U	ae;ad:E	12(P),D;k	G,D;J	S,S;AY(D);R	aj;ae:A(q)(G*1),q;E	8(P),D;A(D)(G*1),D;A	F,I;l	Z,F;An	D,F;A	M,W;l	S,M;T	M,F;z$2,F;r	F,q;J	d,d;X	af;r	D,S;E(q)(S*4),d;A	d,d;A(d)(G*1),d;U	ag;af:V	d,d;ag:E	4068(P),F;A	d,(G)(F*1);A	128a,d;J	d,d;X	ah;An	I,D;E(q)(D*4),d;E-4(d),d;A	d,d;A(d)(G*1),d;U	ai;ah:V	d,d;ai:E	4064(P),q;A	d,(G)(q*1);U	ak;aj:A	M,W;ak:B	·_consts+1440(SB),d;T	P,d;v$0,(G)(d*1);B	·_consts+1448(SB),d;T	P,d;v	R8B,(G)(d*1);B	·_consts+1456(SB),d;T	P,d;v	SIB,(G)(d*1);K	H,N;y	al;E-1(H),d;A	148a,q;J	q,d;R	al;B	·_consts+1440(SB),d;T	P,d;v$1,(G)(d*1);al:B	·_consts+1464(SB),d;T	P,d;v$0,(G)(d*1);K	H,N;AD	am;E-1(N),d;J	Z,d;R	am;B	·_consts+1464(SB),d;T	P,d;v$1,(G)(d*1);am:A	W,152a;B	·_consts+1472(SB),d
A	l0+8(FP),I
T	I,d;A(d)(G*1),d;A	d,136a;E	24(P),q;E	1268(d),D;A	Z,F;A	140a,Z;K	Z,$3;A	d,H;A$3,d;Af	d,Z;A	Z,124a;V	M,M;U	ao;an:A	D,Z;A(G)(Z*1),Z;E-4(q),d;A	d,d;A(G)(d*1),d;A	q,I;A(G)(I*1),I;E	4(q),N;T$1336,q;A	q,144a;E	1(M),q;A	q,132a;E	4(D),q;A	q,120a;J	M,M;Az	R15B;Q	R15B,q;E(H)(q*4),D;E	1244(D),D;A	D,D;A(G)(D*1),D;E(H)(q*4),M;E	1252(M),M;A	M,M;A(G)(M*1),M;E(H)(q*4),q;E	1260(q),q;A	q,q;A(G)(q*1),S;A$0,56a;A	d,60a;A	I,64a;A	N,I;A	D,H;A	M,N;A	F,P
B	m+0(FP),D
A	l6+32(FP),F
A	Z,M;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;A S,28a;A P,32a;A W,36a;A 56a,Z;A Z,40a;A 60a,Z;A Z,44a;A 64a,Z;A Z,48a;O ·gcasmFwdFn26793(SB)
B	m+0(FP),D
B	32(D),G
A	l2+16(FP),F
A	l0+8(FP),I
A	136a,H
A	l1+12(FP),P
A	152a,W;A	124a,Z;A	132a,M;A	144a,q;A	120a,D;ao:K	M,Z;R	an
B	m+0(FP),D
A	P,F
A	l4+24(FP),M
A	l6+32(FP),H
B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn27134(SB)
B	m+0(FP),G
K	40(G),$0;X	ap
Y
ap:
Y

TEXT ·Fn27147(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),F;E	4056(I),G;E	4060(I),H;E	4053(I),M;Q(M)(F*1),M;T$4052,I;Q(I)(F*1),I;A	M,N;l	I,M;A(G)(F*1),G;A(H)(F*1),H;AE$0,M;AD	a4;E	155(H),I;Q(I)(F*1),I;AE$7,I;AH	a0;E	16(H),I;k	F,I;AB(I),I;J	I,I;SETLE	BL;Q	BL,I;U	a1;a0:V	I,I;a1:E	155(G),H;Q(H)(F*1),H;AE$7,H;AH	a2;T$16,G;k	G,F;AB(F),F;J	F,F;SETLE	CL;Q	CL,F;U	a3;a2:V	F,F;a3:A	I,D;AM	F,D;l$1,D;J$1,I;A$3,G;A	D,I;u	G,I;J	F,F;u	I,D
A D,r0+16(FP)
Y
a4:AM	I,N;Q	R8B,M;J	M,M;R	a5;V	F,F;U	a8;a5:AE$0,I;AH	a6;A	G,H;a6:E	155(H),G;Q(G)(F*1),G;AE$7,G;AD	a7;V	F,F;U	a8;a7:E	16(H),G;k	G,F;AB(F),F;J	F,F;A$0,F;A$2,G;As	G,F;a8:A	F,D
A D,r0+16(FP)
Y

TEXT ·Fn2715(SB),$0-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(D),G;B	·_consts+200(SB),N;T	I,N;A(G)(N*1),N;J	N,N;R	a0;E	12(I),N;A(G)(N*1),S;J	S,S;AR	a1;E	3088(I),P;V	D,D;U	a5;a0:z$8,M;z$16,F;T	M,F;E(H)(F*1),D
A D,r0+24(FP)
Y
a1:E	1(S),P;A	P,(G)(N*1);a2:E(I)(S*4),N;E(I)(S*4),P;E	1040(P),P;A	P,P;A	M,(G)(P*1);E(I)(S*4),M;E	16(M),M;A	M,M;A	F,(G)(M*1);E(I)(S*4),F;E	2064(F),F;A	F,F;A	H,(G)(F*1);B	·_consts+208(SB),F;T	N,F;A$0,(G)(F*1);E(I)(S*4),F;E	3088(F),F;A	F,F;A$0,(G)(F*1);a3:A	S,D
A D,r0+24(FP)
Y
a4:T$4,P;A	W,D;a5:A	P,W;A(G)(W*1),W;J	W,W;R	a6;E	1(D),W;K	S,W;R	a4;K	S,$256;R	a1;A$-1,S;U	a3;a6:A	D,S;U	a2

TEXT ·Fn27219(SB),$0-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
AI	AL,(D);J	F,F;X	a2;J	M,M;X	a1;B	32(D),G;J	I,I;X	a0;A	F,H;A$0,(G)(H*1);A	M,M;A$0,(G)(M*1);A(G)(H*1),N;A$4,D;V	F,F;U	a6;a0:A	M,I;A$1,(G)(I*1);A	F,F;A$1,(G)(F*1);U	a4;a1:A$8,D;U	a3;a2:A$8,D;a3:
A D,r0+24(FP)
Y
a4:V	D,D;U	a3;a5:A	F,S;AM$8,F;C	F,F;A	I,P;s	F,P;l$1,P;T	P,N;AF	D;E	1(S),F;a6:J	D,D;R	a5;A	N,(G)(H*1);A(G)(M*1),H;V	D,D;U	a8;a7:C	D,F;A	I,N;s	F,N;l$1,N;T	N,H;t	D;a8:K	D,$8;R	a7;A	H,(G)(M*1);U	a4

TEXT ·Fn2856(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
AI	AL,(D);J	M,M;X	a1;B	32(D),D;A	I,G;A(D)(G*1),I;K	M,$1;X	a0;V	H,H;U	a4;a0:V	H,H;U	a2;a1:
Y
a2:T	H,F;A	F,F;Q(D)(F*1),F;V	I,F;Q	CL,F;B	·_consts+216(SB),H;E(H)(F*4),F;A	F,F;s$8,I;V(D)(F*1),I;A	I,(D)(G*1);U	a1;a3:A	H,M;A	I,H;A	N,I;a4:E(F)(H*1),N;A	N,N;Q(D)(N*1),N;V	I,N;Q	R8B,N;B	·_consts+216(SB),S;E(S)(N*4),N;A	N,N;s$8,I;V(D)(N*1),I;A	I,(D)(G*1);E(F)(H*1),N;E	1(N),N;A	N,N;Q(D)(N*1),N;V	I,N;Q	R8B,N;B	·_consts+216(SB),S;E(S)(N*4),N;A	N,N;A(D)(N*1),N;s$8,I;V	I,N;A	N,(D)(G*1);E	2(H),I;A	M,H;l$-2,M;K	M,I;R	a3;AE$0,H;AD	a1;A	I,H;A	N,I;U	a2

TEXT ·Fn2857(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
AI	AL,(D);J	M,M;X	a1;B	32(D),D;A	I,G;A(D)(G*1),I;K	M,$1;X	a0;V	H,H;U	a4;a0:V	H,H;U	a2;a1:
Y
a2:T	H,F;A	F,F;Q(D)(F*1),F;V	I,F;Q	CL,F;B	·_consts+224(SB),H;E(H)(F*4),F;A	F,F;s$8,I;V(D)(F*1),I;A	I,(D)(G*1);U	a1;a3:A	H,M;A	I,H;A	N,I;a4:E(F)(H*1),N;A	N,N;Q(D)(N*1),N;V	I,N;Q	R8B,N;B	·_consts+224(SB),S;E(S)(N*4),N;A	N,N;s$8,I;V(D)(N*1),I;A	I,(D)(G*1);E(F)(H*1),N;E	1(N),N;A	N,N;Q(D)(N*1),N;V	I,N;Q	R8B,N;B	·_consts+224(SB),S;E(S)(N*4),N;A	N,N;A(D)(N*1),N;s$8,I;V	I,N;A	N,(D)(G*1);E	2(H),I;A	M,H;l$-2,M;K	M,I;R	a3;AE$0,H;AD	a1;A	I,H;A	N,I;U	a2

TEXT ·Fn28616(SB),$16-24
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(D),D;B	·_consts+1480(SB),G;T	I,G;A$0,(D)(G*1);E	15376(I),G;E	15636(I),N;C	M,M;A	F,S;B	M,F;A	S,P;AV	F,S;J	H,H;u	G,N;X	a0;A$15324,G;U	a1;a0:A$15328,G;a1:
A	I,l0+8(FP)
A	S,4a;T	I,G;A	G,G;A(D)(G*1),G;A	S,W;V	Z,Z;V	d,d;V	q,q;U	a3;a2:E(q)(N*1),I;A	I,I;A	Z,(D)(I*1);A$1,I;z	F,I;r	P,I;C	I,I;z	F,W;C	W,W;k	W,I;E	1(d),W;T$4,q;K	d,I;AY	BL;Q	BL,I;T	I,S;K	G,S;A	G,I;Aa	S,I;T	I,Z
A	l0+8(FP),I
A	W,d;A	4a,W;a3:K	P,Z;AR	a4;K	d,$63;y	a2;J	H,H;U	a5;a4:J	H,H;a5:A$15320,F;A$15316,G;u	G,F;T	I,F;A	F,F;A	d,(D)(F*1);E(q)(N*1),F;A	F,F;A	P,(D)(F*1)
Y

TEXT ·Fn29065(SB),$0-12
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),D;B	·_consts+1488(SB),G;T	I,G;A(G)(D*1),G;B	·_consts+1496(SB),H;T	I,H;A(H)(D*1),H;K	H,G;AJ	G,H;K	H,$16;A$16,G;A	H,M;As	G,H;A$-1,F;U	a1;a0:A	S,H;A	N,F;a1:E	1(F),N;C	N,F;A	H,S;z	F,H;K	H,$1023;AS	a0;B	·_consts+1504(SB),H;T	I,H;K	N,$9;A$9,S;Au	S,N;A	N,(D)(H*1);B	·_consts+1512(SB),H;T	I,H;A(H)(D*1),H;J	H,H;X	a3;B	·_consts+1520(SB),N;T	I,N;Q(N)(D*1),N;J$253,N;X	a4;B	·_consts+1528(SB),N;T	I,N;A(D)(N*1),N;J	N,N;R	a2;A	I,N;B	·_consts+1536(SB),P;T	I,P;Q(P)(D*1),P;T(D)(N*1),P;E	256(P),N;Q(N)(D*1),N;K	N,$6;R	a5;a2:K	H,$2;AS	a5;B	·_consts+1544(SB),H;T	I,H;A(D)(H*1),H;K	H,$-1;X	a5;T	H,H;K	M,H;AJ	M,H;K	H,$16;As	G,H;A$-1,F;U	a7;a3:
Y
a4:B	·_consts+1544(SB),F;T	I,F;A	M,(D)(F*1);U	a3;a5:B	·_consts+1552(SB),F;T	I,F;Q(F)(D*1),F;K	F,$1;R	a3;A$-1,M;U	a4;a6:A	M,H;A	G,F;a7:E	1(F),G;C	G,F;A	H,M;z	F,H;K	H,$1023;AS	a6;B	·_consts+1504(SB),F;T	I,F;K	G,$9;Au	S,G;A	G,(D)(F*1);U	a5

TEXT ·Fn29087(SB),$64-12
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),G;B	·_consts+1560(SB),H;T	I,H;Q(H)(G*1),H;K	H,$2;R	a3;B	·_consts+1568(SB),H;T	I,H;Q(H)(G*1),H;J	H,H;X	a0;B	·_consts+1624(SB),H;T	I,H;A(H)(G*1),H;Ah	X0,X0;CVTSL2SD	H,X0;w	·gcf64_bfd0000000000000(SB),X1;MULSD	X1,X0;w	·gcf64_3ff0000000000000(SB),X1;ADDSD	X1,X0;Ah	X1,X1;AQ	X0,X1;AD	a3;B	·_consts+1632(SB),H;T	I,H;A(H)(G*1),H;J	H,H;X	a0;B	·_consts+1640(SB),H;T	I,H;A(H)(G*1),H;J	H,H;X	a3;a0:B	·_consts+1576(SB),H;T	I,H;A(G)(H*1),H;J	H,H;R	a2
B	D,m+0(FP)
A	I,l0+8(FP)
B	·_consts+1584(SB),H;T	I,H;A(H)(G*1),H;T$28,H;Q(H)(G*1),H;B	·_consts+1592(SB),M;T	H,M;Q(M)(G*1),F;B	·_consts+1600(SB),M;T	M,H;Q(H)(G*1),G;An	G,F;z$4,F;A$8,I;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn26111(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;J	D,D;R	a1;A	D,52a;B	·_consts+1608(SB),N
A	l0+8(FP),S
T	S,N;A(N)(H*1),I;B	G,D;A$2,F;A$8702390,M;V	H,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn26098(SB)
B	m+0(FP),G
K	40(G),$0;R	a4;B	32(G),H;A	52a,D;a1:B	·_consts+1576(SB),F
A	l0+8(FP),I
T	I,F;A	D,(H)(F*1);B	H,G;A	D,H;a2:B	·_consts+1616(SB),D;T	I,D;A	H,(G)(D*1);a3:
Y
a4:
Y

TEXT ·Fn2918(SB),$64-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
AI	AL,(D);J	F,F;R	a0;B	32(D),D;E	8(I),F;B$0,(D)(F*1);A	I,F;B$0,(D)(F*1);U	a4;a0:
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,I;A$9072615,F;A$4,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13251(SB);C 24a,D
B	m+0(FP),G
B	32(G),H;J	D,D;R	a1
A	l0+8(FP),F
E	8(F),G;B$0,(H)(G*1);A	F,G;B$0,(H)(G*1);A	F,I;B	H,D;U	a4;a1:E	8(D),N;Q(N)(H*1),N;K	N,$10;R	a2;A	D,S;A(H)(S*1),D;E	16(D),S;Q(S)(H*1),N;T$8,D;a2:Q	R8B,N;K	N,$4;R	a3;A	D,F;B(H)(F*1),F
A	l0+8(FP),G
E	8(G),I;B	F,(H)(I*1);A	G,I;B	F,(H)(I*1);A	G,I;B	H,D;U	a4;a3:B	G,D;V	I,I;A$8192,F;A$9435162,M;A	I,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn10898(SB)
B	m+0(FP),G
K	40(G),$0;R	a5;B	32(G),D
A	l0+8(FP),F
E	8(F),G;B$0,(D)(G*1);A	F,G;B$0,(D)(G*1);A	F,I;a4:E	32(I),F;A$0,(D)(F*1);E	24(I),F;B$0,(D)(F*1);E	16(I),F;B$0,(D)(F*1)
Y
a5:
Y

TEXT ·Fn29399(SB),$72-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(D),G;A	H,N;An	M,H;A	F,S;An	H,S;A	I,P;A(P)(G*1),W;K	W,S;AN	a1
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	N,52a;A	H,40a;A	S,44a;B	P,56a;J	W,W;X	a0;E	20(I),F;A	F,48a;A(F)(G*1),I;B D,(c);A I,8a;O ·gcasmFwdFn26114(SB)
B	m+0(FP),D
B	32(D),F;B	56a,G;A$0,(F)(G*1);A	48a,H;A$0,(F)(H*1);A	44a,S;a0:A	S,F;z$2,F;A$8,I;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn26111(SB);C 16a,D
B	m+0(FP),G
B	32(G),G
A	l0+8(FP),H
E	20(H),M;A	D,(G)(M*1);J	D,D;X	a2;B	56a,F;A	44a,I;A	I,(G)(F*1)
A	l1+12(FP),F
A	H,I;A	40a,H
A	l2+16(FP),M
A	52a,N;a1:E	16(I),S;A	M,(G)(S*1);E	12(I),S;A	N,(G)(S*1);E	8(I),N;A	M,(G)(N*1);E	4(I),M;A	F,(G)(M*1);A	H,M;z$2,H;E	24(I),N;K	F,$1;A$1,S;As	S,F;AF	F;U	a5;a2:V	D,D;a3:
A D,r0+24(FP)
Y
a4:E	20(I),S;A(G)(S*1),S;A	N,P;T	H,S;A	S,(G)(P*1);E(H)(M*4),H;AF	F;T$4,N;a5:J	F,F;R	a4;A$1,D;U	a3

TEXT ·Fn29507(SB),$88-12
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),F;A	I,G;B	·_consts+1528(SB),H;T	I,H;A(H)(F*1),H;A(G)(F*1),M;J	H,H;R	a0;B	·_consts+1648(SB),H;T	M,H;B(F)(H*1),H;U	a1;a0:B	·_consts+1648(SB),N;T	M,N;B	·_consts+1656(SB),S;T	I,S;k	F,S;C(S),H;k(F)(N*1),H;a1:B	·_consts+1664(SB),N;T	M,N;B(N)(F*1),N;B	·_consts+1648(SB),S;T	M,S;j	H,N;B	N,P;CMOVQLT	H,N;B	N,(F)(S*1);B	·_consts+1672(SB),H;T	I,H;A(H)(F*1),H;K	H,$1;R	a2;NEGQ	P;B	·_consts+1648(SB),S;T	M,S;j	N,P;CMOVQGT	N,P;B	P,(F)(S*1);U	a3;a2:B	N,P;a3:B	·_consts+1680(SB),N;T	M,N;B	P,(F)(N*1);B	·_consts+1688(SB),N;T	N,M;A(M)(F*1),M;J	M,M;X	a4
B	D,m+0(FP)
A	I,l0+8(FP)
B	G,72a;A	H,60a;B	·_consts+1696(SB),M;T	I,M;A(M)(F*1),M;B	·_consts+1704(SB),N;T	I,N;AZ$13568,M,S;A(F)(N*1),N;A	N,40a;t	M;T$22808,S;U	a9;a4:B	·_consts+1744(SB),D;T	I,D;B$0,(F)(D*1);B	·_consts+1752(SB),D;T	I,D;A$1,(F)(D*1);B	·_consts+1656(SB),D;T	I,D;A(F)(D*1),D;B	·_consts+1760(SB),H;T	I,H;A	D,(F)(H*1);B	·_consts+1488(SB),D;T	I,D;B(F)(D*1),D;B	·_consts+1768(SB),H;T	I,H;B	D,(F)(H*1);B	·_consts+1776(SB),D;T	I,D;A(F)(D*1),D;J	D,D;X	a5;B	·_consts+1784(SB),D;T	I,D;B$0,(F)(D*1);a5:B	·_consts+1792(SB),D;T	I,D;B	·_consts+1688(SB),H;T(F)(G*1),H;A	H,G;A(F)(G*1),G;A(D)(F*1),D;J	G,G;X	a6;K	D,$2;AS	a6;B	·_consts+1720(SB),G;T	I,G;A(F)(G*1),G;T	I,G;B	·_consts+1800(SB),H;T	G,H;v$1,(F)(H*1);B	·_consts+1808(SB),H;T	H,G;v$1,(F)(G*1);a6:B	·_consts+1720(SB),G;T	I,G;A(F)(G*1),G;E-1(D),H;K	G,H;R	a7;B	·_consts+1816(SB),G;T	I,G;A	D,(F)(G*1);a7:B	·_consts+1704(SB),D;T	I,D;A(F)(D*1),D;B	·_consts+1824(SB),G;T	I,G;A	D,(F)(G*1)
Y
a8:A	48a,M;t	M;E	13568(N),S;B	72a,G
A	l0+8(FP),I
A	60a,H;A	40a,N;a9:K	M,N;AN	a4;A	S,44a;A	M,48a;B	·_consts+1712(SB),G;T	I,G;B	·_consts+1720(SB),H;T	H,I;A(F)(I*1),I;An	N,I;AZ$13568,I,I;T(F)(G*1),I;A	I,56a;E(S)(I*1),G;A	G,52a;B	·_consts+1728(SB),H;T	G,H;B(F)(H*1),H;B	·_consts+1736(SB),M;T	M,G;k	G,F;E(I)(S*1),G;E	216(G),G;A	G,G;B	G,64a;Ah	X0,X0;Ag	H,X0;DIVSD(F),X0;B D,(c);w X0,8a;O ·gcasmFwdFn37889(SB);w 16a,X0
B	m+0(FP),D
B	32(D),F;B	64a,G;B(G)(F*1),I;AQ	X0,X0;R	aa;JPC	ab;aa:V	H,H;U	ae;ab:w	·gcf64_c1e0000000000000(SB),X1;AQ	X0,X1;AH	ac;A$-2147483648,H;U	ae;ac:w	·gcf64_41e0000000000000(SB),X1;AQ	X1,X0;AH	ad;A$2147483647,H;U	ae;ad:CVTTSD2SL	X0,H;ae:A	52a,M;A	M,M;B(M)(F*1),M;A	44a,N;A	56a,S;E(S)(N*1),S;E	184(S),S;A	S,S;C	H,H;k	H,I;j	M,I;B	M,H;CMOVQGT	I,M;B	M,(F)(G*1);B	M,(F)(S*1);A	60a,I;K	I,$1;R	a8;NEGQ	H;j	M,H;CMOVQGT	M,H;B	H,(F)(S*1);B	H,(F)(G*1);U	a8

TEXT ·Fn29544(SB),$96-48
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B l3+24(FP),H
C l4+32(FP),N
AI	AL,(D);AW	H,H;AS	a9
B	D,m+0(FP)
A	M,l2+16(FP)
A	N,l4+32(FP)
B	32(D),G;B	·_consts+1848(SB),P;T	F,P;Q(P)(G*1),S;A	F,G;A	M,F;A	N,M;A	G,N;B D,(c);A I,8a;A F,12a;A M,16a;B H,24a;A N,32a;A S,36a;O ·gcasmFwdFn29721(SB);B 40a,D
B	m+0(FP),G
K	40(G),$0;R	a8;B$9223372036854775807,F;j	D,F;X	a6;B	32(G),F;B	·_consts+1856(SB),G
A	l2+16(FP),I
T	I,G;B	·_consts+1864(SB),H;T	I,H;A(H)(F*1),H;A(G)(F*1),G;J	H,H;X	a0;T$132,H;Q(H)(F*1),H;U	a1;a0:V	H,H;a1:J	G,G;X	a2;T$132,G;Q(G)(F*1),G;U	a3;a2:V	G,G;a3:
A	l4+32(FP),M
E	32(M),N;Q(N)(F*1),N;T	H,G;J	N,N;X	a4;E(I)(G*8),G;B	·_consts+1872(SB),I;T	I,G;A(G)(F*1),G;U	a5;a4:A	M,H;A(H)(F*1),H;E(I)(G*8),I;B	·_consts+1880(SB),N;T	N,I;T(F)(I*1),H;A	H,G;a5:A	M,I;A	G,(F)(I*1);U	a7;a6:B$9223372036854775807,D;a7:
B D,r0+40(FP)
Y
a8:V	D,D
B D,r0+40(FP)
Y
a9:B$9223372036854775807,D
B D,r0+40(FP)
Y

TEXT ·Fn29615(SB),$0-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(D),G;A	M,N;k	G,N;E	1(M),S;k	G,S;AB(S),S;AB(N),N;J	S,S;AR	a3;K	N,$5;Av	R10B;Q	R10B,P;K	S,$5;Ay	R11B;Q	R11B,W;J	P,W;R	a2;V	D,D;U	a1;a0:t	D;a1:K	D,$9;X	a2;B	·_consts+1888(SB),P;T	D,P;Q(P)(G*1),P;Q	R8B,W;K	P,W;R	a0;B	·_consts+1896(SB),P;T	D,P;Q(P)(G*1),P;Q	R9B,W;K	P,W;R	a0;E	20(D),N;U	a3;a2:E(N)(S*4),N;E-13(N),N;a3:AB	R8B,N;Q	R8B,N;E(I)(N*1),S;E	1160(S),S;A	S,S;Q(G)(S*1),S;K	H,$13;X	a8;K	H,$14;X	a7;K	H,$15;R	ab;J	S,S;X	a6;K	S,$1;X	ab;J	F,F;X	a4;A$4,D;U	a5;a4:V	D,D;a5:z$5,N;E(N)(I*1),H;T	D,H;K	S,$4;A$4,N;Au	N,S;E	1(S),N;U	ad;a6:A$1,D;U	a9;a7:K	S,$2;AD	ab;U	aa;a8:V	D,D;a9:
A D,r0+24(FP)
Y
aa:A$1,D
A D,r0+24(FP)
Y
ab:V	D,D;U	a9;ac:AF	N;T$8,H;ad:K	N,$1;X	ab;A	H,S;A(G)(S*1),S;E(M)(F*1),P;A	P,P;k	G,P;AB(P),P;E(I)(P*4),P;E	1192(P),P;A	P,P;A(G)(P*1),P;K	P,S;R	ac;U	aa

TEXT ·Fn29765(SB),$0-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
AI	AL,(D);K	I,$15;AH	a0;A$15,G;U	a1;a0:A	I,G;a1:B	32(D),H;AT	a3;A	M,N;A(H)(N*1),S;E(F)(G*4),P;E	40(P),P;A	P,P;T(H)(P*1),S;A	S,(H)(N*1);K	I,$15;R	a2;A$1,D;U	a5;a2:V	N,N;U	a7;a3:A	M,N;E-14(I),S;A(H)(N*1),N;K	I,$45;y	a4;T$-15,I;A	S,P;Ad(P)(P*1),P;Ad	1(P),P;J	S,I;A$1024,I;A$0,S;u	S,I;T	N,I;BSRQ	P,N;k$-32,N;NEGQ	N;z$10,N;V$32256,N;U	a6;a4:A	S,D;A	N,S;a5:B	·_consts+1904(SB),P;E(P)(D*4),P;A	P,P;B	·_consts+1912(SB),W;E(W)(D*4),W;A	W,W;A(H)(W*1),N;T(H)(P*1),S;A	S,I;a6:A	M,M;A	I,(H)(M*1);a7:E(F)(G*4),F;E-12(F),F;A	F,F;T(H)(F*1),N;A	N,D
A D,r0+24(FP)
Y

TEXT ·Fn29786(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;E	84(F),H;T$88,F;A(F)(G*1),F;A(H)(G*1),D;J	F,F;X	a6;B	·_consts+1736(SB),F;T	I,F;A(G)(F*1),F;A(F)(G*1),F;T$2,F;B	·_consts+1968(SB),H;T	I,H;Q(H)(G*1),H;Q(F)(G*1),F;K	H,$1;R	a0;B	·_consts+1856(SB),H;T	I,H;A(H)(G*1),H;T$2,H;Q(H)(G*1),H;Q	CL,M;K	H,M;AU	SIB;Q	SIB,H;U	a1;a0:V	H,H;a1:B	·_consts+1976(SB),M;T	I,M;Q(M)(G*1),M;K	M,$1;R	a2;B	·_consts+1864(SB),M;T	I,M;A(M)(G*1),M;T$2,M;Q(M)(G*1),M;Q	CL,F;K	M,F;AU	CL;Q	CL,F;U	a3;a2:V	F,F;a3:B	·_consts+1984(SB),M;T	M,I;A(I)(G*1),G;E-1(D),I;K	G,$127;AO	a4;AM	H,F;AE$0,F;AD	a5;K	D,$2;A$2,F;As	F,D;T$-2,D
A D,r0+16(FP)
Y
a4:J	F,H;X	a5;K	D,$2;A$2,F;As	F,D;E-2(D),I;a5:A	I,D
A D,r0+16(FP)
Y
a6:AF	D
A D,r0+16(FP)
Y

TEXT ·Fn29858(SB),$56-24
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
AI	AL,(D);J	H,H;AR	a3
B	D,m+0(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
B	32(D),N;A	H,S;l$3,H;K	S,$4;AH	a1;A	H,36a;l$2147483644,S;U	a7;a0:B	32(D),N;A	40a,S
A	l1+12(FP),F
E(F)(S*1),I;AF	H
A	l2+16(FP),M
a1:k	·_consts+1992(SB),N;C(N),N;B	64(D),S;j	S,N;y	a5;B	56(D),S;AA$4,N;B(N)(S*1),P;B	8(N)(S*1),G;B	Ty7(SB),N;j	P,N;R	a4;A	H,24a;A	I,40a;B(G),H;A	M,F;V	M,M;O	H
B	m+0(FP),D
K	40(D),$0;R	a2;A	24a,H;K	H,$1;R	a0;U	a3;a2:
Y
a3:
Y
a4:B	P,D;B	N,I;B	Ty1(SB),F;O	Tsig(SB);a5:O	Tbnd(SB);a6:T$-4,P;A	N,F
A	l2+16(FP),M
B	H,N;A	S,I;A	P,S;A	36a,H;a7:k	·_consts+1992(SB),N;C(N),N;B	64(D),P;j	P,N;y	af;B	56(D),P;AA$4,N;B(N)(P*1),W;B	8(N)(P*1),G;B	Ty7(SB),N;j	W,N;R	ae;A	S,32a;A	I,44a;B(G),H;A	M,F;V	M,M;O	H
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),H;k	·_consts+1992(SB),H;C(H),H;B	64(D),N;A	44a,S
A	l1+12(FP),P
E(P)(S*1),I;j	N,H;y	ad;B	56(D),N;AA$4,H;B(H)(N*1),W;B	8(H)(N*1),G;B	Ty7(SB),H;j	W,H;R	ac;B(G),H
A	l2+16(FP),F
V	M,M;O	H
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),H;k	·_consts+1992(SB),H;C(H),H;B	64(D),N
A	l1+12(FP),S
A	44a,P;E(P)(S*2),I;j	N,H;y	ab;B	56(D),N;AA$4,H;B(H)(N*1),P;B	8(H)(N*1),G;B	Ty7(SB),H;j	P,H;R	aa;A	I,28a;B(G),H
A	l2+16(FP),F
V	M,M;O	H
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),H;k	·_consts+1992(SB),H;C(H),H;B	64(D),N;A	28a,S
A	l1+12(FP),P
E(P)(S*1),I;j	N,H;y	a9;B	56(D),N;AA$4,H;B(H)(N*1),W;B	8(H)(N*1),G;B	Ty7(SB),H;j	W,H;R	a8;B(G),H
A	l2+16(FP),F
V	M,M;O	H
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),H
A	l1+12(FP),N
A	28a,S;E(S)(N*2),S;A	32a,P;K	P,$4;R	a6;A	36a,P;J	P,P;X	a3;A	N,F
A	l2+16(FP),M
B	H,N;A	S,I;A	P,H;U	a1;a8:B	W,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a9:O	Tbnd(SB);aa:B	P,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);ab:O	Tbnd(SB);ac:B	W,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);ad:O	Tbnd(SB);ae:B	W,D;B	N,I;B	Ty1(SB),F;O	Tsig(SB);af:O	Tbnd(SB);AP	D,D

TEXT ·Fn29860(SB),$0-8
L
B m+0(FP),D
B	32(D),D;B	·_consts+2000(SB),F;A(D)(F*1),F;B	·_consts+2008(SB),G;A(D)(G*1),G;K	G,F;X	a0;B	·_consts+2016(SB),G;A$18828,(D)(G*1);B	·_consts+1992(SB),G;A$18829,(D)(G*1);B	·_consts+2024(SB),G;A$18830,(D)(G*1);B	·_consts+2032(SB),G;A$18831,(D)(G*1);B	·_consts+2040(SB),G;A$18832,(D)(G*1);B	·_consts+2048(SB),G;A$18833,(D)(G*1);B	·_consts+2056(SB),G;A$18834,(D)(G*1);B	·_consts+2064(SB),G;A$18835,(D)(G*1);B	·_consts+2072(SB),G;A$18836,(D)(G*1);B	·_consts+2080(SB),G;A$18837,(D)(G*1);B	·_consts+2088(SB),G;A$18838,(D)(G*1);B	·_consts+2096(SB),G;A$18839,(D)(G*1);B	·_consts+2008(SB),G;A	F,(D)(G*1);a0:
Y

TEXT ·Fn29910(SB),$0-12
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),D;E	31(I),F;Q(F)(D*1),F;E	32(I),G;B$72340172838076673,H;Ak	H,F;B	F,(D)(G*1);E	63(I),F;Q(F)(D*1),F;E	64(I),G;Ak	H,F;B	F,(D)(G*1);E	95(I),F;Q(F)(D*1),F;E	96(I),G;Ak	H,F;B	F,(D)(G*1);E	127(I),F;Q(F)(D*1),F;E	128(I),G;Ak	H,F;B	F,(D)(G*1);E	159(I),F;Q(F)(D*1),F;E	160(I),G;Ak	H,F;B	F,(D)(G*1);E	191(I),F;Q(F)(D*1),F;E	192(I),G;Ak	H,F;B	F,(D)(G*1);E	223(I),F;Q(F)(D*1),F;E	224(I),G;Ak	H,F;B	F,(D)(G*1);E-1(I),F;A	F,F;Q(F)(D*1),F;A	I,G;Ak	H,F;B	F,(D)(G*1)
Y

TEXT ·Fn29911(SB),$0-12
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),D;E	223(I),F;A	F,F;Q(F)(D*1),F;E	191(I),G;A	G,G;Q(G)(D*1),G;E	159(I),H;A	H,H;Q(H)(D*1),H;E	127(I),M;A	M,M;Q(M)(D*1),M;E	95(I),N;A	N,N;Q(N)(D*1),N;E	63(I),S;A	S,S;Q(S)(D*1),S;E-1(I),P;A	P,P;Q(P)(D*1),P;E	31(I),W;A	W,W;Q(W)(D*1),W;T	W,P;T	P,S;T	S,N;T	N,M;T	M,H;T	H,G;E(F)(G*1),F;E	4(F),F;l$65528,F;s$3,F;B$72340172838076673,G;Ak	G,F;E	224(I),G;A	G,G;B	F,(D)(G*1);E	192(I),G;A	G,G;B	F,(D)(G*1);E	160(I),G;A	G,G;B	F,(D)(G*1);E	128(I),G;A	G,G;B	F,(D)(G*1);E	96(I),G;A	G,G;B	F,(D)(G*1);E	64(I),G;A	G,G;B	F,(D)(G*1);E	32(I),G;A	G,G;B	F,(D)(G*1);A	I,G;B	F,(D)(G*1)
Y

TEXT ·Fn3000(SB),$0-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(D),G;A	I,I;A(G)(I*1),N;A	N,S;k	G,S;AB(S),S;B	·_consts+232(SB),P;T	P,S;Q(S)(G*1),S;A	M,M;A	S,(G)(M*1);A	F,F;A(G)(F*1),M;E-1(S),P;l	M,P;A	S,W;r	P,S;A	H,H;E	1(N),Z;t	N;J	P,P;A$0,P;u	S,P;T	P,M;A	M,(G)(F*1);A(G)(H*1),F;K	F,W;Al	F,W;A	W,(G)(H*1);Q(Z)(G*1),F;E-48(F),H;Q	SIB,H;K	H,$9;AT	a0;V	D,D;U	a2;a0:A	N,(G)(I*1);A$1,D
A D,r0+24(FP)
Y
a1:A	F,N;A	H,F;a2:E(D)(D*1),H;E(H)(H*4),H;Q	CL,F;E(H)(F*1),D;E-48(D),D;E	1(N),F;A	F,H;Q(G)(H*1),H;E-48(H),M;Q	DIB,M;K	M,$10;AH	a1;A	F,(G)(I*1)
A D,r0+24(FP)
Y

TEXT ·Fn30310(SB),$0-24
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(D),D;E	328(I),G;A	H,I;l$3,H;A(D)(G*1),G;J	H,H;R	a5;A	I,H;a0:AF	H;K	H,$3;AD	a3;a1:
Y
a2:T$-4,I;E	8(S),F;T$8,M;a3:A	F,H;k	D,H;AK(H),H;C	G,N;A	F,S;B	N,F;AV	F,H;A	M,P;AG	H,(D)(P*1);E	2(S),H;A	H,H;k	D,H;AK(H),H;AV	F,H;E	2(M),P;A	P,P;AG	H,(D)(P*1);E	4(S),H;A	H,H;k	D,H;AK(H),H;AV	F,H;E	4(M),P;A	P,P;AG	H,(D)(P*1);E	6(S),H;A	H,H;k	D,H;AK(H),H;AV	F,H;E	6(M),N;A	N,N;AG	H,(D)(N*1);K	I,$4;R	a2;U	a1;a4:AF	H;A	N,F;a5:A	F,N;k	D,N;AK(N),N;C	G,S;A	F,P;B	S,F;AV	F,N;A	M,S;AG	N,(D)(S*1);T$2,M;E	2(P),N;K	H,$1;R	a4;A	I,H;l$-4,I;A	N,F;U	a0

TEXT ·Fn30321(SB),$0-24
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(D),D;E	328(I),G;A	H,I;l$3,H;A(D)(G*1),G;J	H,H;R	a5;A	I,H;a0:AF	H;K	H,$3;AD	a3;a1:
Y
a2:T$-4,I;E	8(S),F;T$8,M;a3:A	F,H;g(D)(H*1),H;C	G,N;A	F,S;B	N,F;s	F,H;A	M,P;AG	H,(D)(P*1);E	2(S),H;A	H,H;g(D)(H*1),H;s	F,H;E	2(M),P;A	P,P;AG	H,(D)(P*1);E	4(S),H;A	H,H;g(D)(H*1),H;s	F,H;E	4(M),P;A	P,P;AG	H,(D)(P*1);E	6(S),H;A	H,H;g(D)(H*1),H;s	F,H;E	6(M),N;A	N,N;AG	H,(D)(N*1);K	I,$4;R	a2;U	a1;a4:AF	H;A	N,F;a5:A	F,N;g(N)(D*1),N;C	G,S;A	F,P;B	S,F;s	F,N;A	M,S;AG	N,(D)(S*1);T$2,M;E	2(P),N;K	H,$1;R	a4;A	I,H;l$-4,I;A	N,F;U	a0

TEXT ·Fn30403(SB),$64-20
L
B m+0(FP),D
C l0+8(FP),I
A	80(D),H;A	96(D),M;A	H,N;r	M,H;K	H,$65536;AN	a0;O Hp13(SB);U	ad;a0:
B	D,m+0(FP)
B	32(D),H;E-32(N),M;A	M,80(D);E	416(I),M;A	M,52a;A(M)(H*1),N;J	N,N;R	a1
A	I,l0+8(FP)
B D,(c);A I,8a;O ·gcasmFwdFn30401(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a3;J	D,D;X	a7;B	32(F),H;A	52a,M;A(M)(H*1),N;B	F,D
A	l0+8(FP),I
a1:E	440(I),S;A	S,48a;A(S)(H*1),P;T$20,P;A(H)(P*1),F;E	208(F),P;K	N,P;R	a2;A	I,N;A(N)(H*1),P;E	24(P),W;A	F,(H)(W*1);T$20,P;A$98,(H)(P*1);A(N)(H*1),N;T$4,N;k	N,H;C(H),H;B	64(D),N;j	N,H;y	ac;B	56(D),N;AA$4,H;B(H)(N*1),P;B	8(H)(N*1),G;B	Ty6(SB),H;j	P,H;R	ab;B(G),H;A$3,F;n$-24;O	H;n$24
B	m+0(FP),H
K	40(H),$0;R	a3;B	32(H),F;A	52a,G;A$0,(F)(G*1);U	a5;a2:E	24(I),M;A(H)(M*1),M;T$20,M;k	M,H;C(H),H;B	64(D),M;j	M,H;y	aa;B	56(D),M;AA$4,H;B(H)(M*1),N;B	8(H)(M*1),G;B	Ty4(SB),H;j	N,H;R	a9;B(G),H;n$-24;O	H;n$24
B	m+0(FP),H
K	40(H),$0;X	a4;a3:V	D,D
A D,r0+16(FP)
Y
a4:J	D,D;X	a6;B	32(H),F;a5:A	48a,G;A(F)(G*1),G;T$20,G;A(F)(G*1),I;t	I;l$7,I;A	I,(F)(G*1);A$1,D;U	a8;a6:B	H,F;a7:B	F,H;V	D,D;a8:T$32,80(H)
A D,r0+16(FP)
Y
a9:B	N,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);aa:O	Tbnd(SB);ab:B	P,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);ac:O	Tbnd(SB);ad:U	ad

TEXT ·Fn30493(SB),$0-24
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(D),D;E	412(I),G;A	H,I;l$3,H;A(G)(D*1),G;J	H,H;R	a5;A	I,H;a0:AF	H;K	H,$3;AD	a3;a1:
Y
a2:T$-4,I;E	16(S),F;T$8,M;a3:A	F,H;A(D)(H*1),H;C	G,N;A	F,S;B	N,F;z	F,H;A	M,P;AG	H,(D)(P*1);E	4(S),H;A	H,H;A(D)(H*1),H;z	F,H;E	2(M),P;A	P,P;AG	H,(D)(P*1);E	8(S),H;A	H,H;A(D)(H*1),H;z	F,H;E	4(M),P;A	P,P;AG	H,(D)(P*1);E	12(S),H;A	H,H;A(D)(H*1),H;z	F,H;E	6(M),N;A	N,N;AG	H,(D)(N*1);K	I,$4;R	a2;U	a1;a4:AF	H;A	N,F;a5:A	F,N;A(D)(N*1),N;C	G,S;A	F,P;B	S,F;z	F,N;A	M,S;AG	N,(D)(S*1);T$2,M;E	4(P),N;K	H,$1;R	a4;A	I,H;l$-4,I;A	N,F;U	a0

TEXT ·Fn30838(SB),$0-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
A	M,G;AV$31,M;A	G,N;V	M,G;r	M,G;A	H,M;AV$31,H;A	M,S;V	H,M;r	H,M;A	I,H;AV$31,I;A	H,P;V	I,H;r	I,H;A	F,I;AV$31,F;A	I,W;V	F,I;r	F,I;E(N)(P*1),F;A	F,N;AV$31,F;V	F,N;r	F,N;E(S)(W*1),F;A	F,S;AV$31,F;V	F,S;r	F,S;K	M,G;A	M,F;Al	G,M;Aj	G,F;E(M)(M*2),G;s$3,G;T	G,F;K	I,H;A	I,G;Al	H,I;Aj	H,G;E(I)(I*2),I;s$3,I;T	I,G;T	G,F;K	S,N;A	S,G;Al	N,S;Aj	N,G;E(S)(S*2),I;s$3,I;T	I,G;r	G,F;s$4,G;K	G,F;Az	CL;Q	CL,D
A D,r0+24(FP)
Y

TEXT ·Fn30952(SB),$112-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(D),G;A	80(D),S;E-16(S),P;A	P,80(D);E	308(I),P;A(P)(G*1),P;K	P,$3;R	a2;E	348(I),P;A(P)(G*1),N;E	340(I),W;A(W)(G*1),Z;K	Z,N;X	a2
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	S,76a;A	P,92a;A	W,88a;E	8(I),P;A(P)(G*1),P;E	344(I),W;A	W,84a;A(W)(G*1),M;E	336(I),W;A	W,80a;A(W)(G*1),H;T$-4,S;A	P,I;A$4,F;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;A S,28a;O ·gcasmFwdFn30786(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;R	a4;B	32(G),H;A	92a,N;A	D,(H)(N*1);A	76a,S;E-4(S),P;A(P)(H*1),P
A	l0+8(FP),W
E	16(W),Z;A	P,(H)(Z*1);J	P,P;X	a0;B	G,D
A	l1+12(FP),F
A	W,I
A	l2+16(FP),M
B	H,G;U	a2;a0:A	80a,P;A(P)(H*1),M;A	84a,P;A	M,(H)(P*1);z$2,M;J	M,M;X	a1;B	H,96a;A	88a,N;A(N)(H*1),F;A	D,I;B	G,D;B D,(c);A I,8a;A F,12a;A M,16a;O Hp12(SB)
B	m+0(FP),G
B	96a,H;A	92a,N;A	76a,S
A	l0+8(FP),W
a1:A(N)(H*1),D;A	88a,F;A	D,(H)(F*1);B	G,D
A	l1+12(FP),F
A	W,I
A	l2+16(FP),M
B	H,G;a2:E	16(I),H;A(G)(H*1),H;J	H,H;R	a3;T$340,I;A(G)(I*1),I;E(I)(F*4),F;A	F,F;A	M,(G)(F*1);a3:A	S,80(D)
Y
a4:
Y

TEXT ·Fn31030(SB),$48-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
AI	AL,(D);J	F,F;X	a4
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
B	32(D),G;E	604(F),H;A(H)(G*1),H;J	H,H;X	a1;E	28(H),M;E	636(F),N;A	N,36a;A(G)(N*1),S;A(M)(G*1),M;J	S,S;X	a0;A	M,32a;T$636,F;A	H,I;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn30820(SB)
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),G
A	l1+12(FP),F
A	32a,M;a0:E	632(F),H;A(H)(G*1),F;A	M,I;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn30730(SB)
B	m+0(FP),D
K	40(D),$0;R	a2
A	l1+12(FP),H
E	604(H),M;B	32(D),G;A	36a,N;A$0,(G)(N*1);E	628(H),N;B$0,(G)(N*1);E	620(H),N;B$0,(G)(N*1);E	612(H),N;B$0,(G)(N*1);A	M,M;B$0,(G)(M*1);A	H,F
A	l0+8(FP),I
a1:E	640(F),H;A	H,36a;A(H)(G*1),F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn30730(SB)
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),G;A	36a,H;A$0,(G)(H*1)
A	l1+12(FP),H
T$568,H;A	H,36a;A(H)(G*1),F
A	l0+8(FP),I
B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn30730(SB)
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),G;A	36a,H;A$0,(G)(H*1)
A	l1+12(FP),H
T$576,H;A	H,36a;A(H)(G*1),F
A	l0+8(FP),I
B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn30730(SB)
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),G;A	36a,H;A$0,(G)(H*1)
A	l1+12(FP),H
T$588,H;A	H,36a;A(H)(G*1),F
A	l0+8(FP),I
B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn30730(SB)
B	m+0(FP),G
K	40(G),$0;X	a3;a2:
Y
a3:B	32(G),D;A	36a,F;A$0,(D)(F*1);a4:
Y

TEXT ·Fn31277(SB),$64-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	80(D),F;A	F,44a;E-16(F),H;A	H,80(D);E-4(F),H;A	H,52a;A$0,(G)(H*1);T$-4,F;A	F,48a;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn30827(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a3;B	32(G),H;A	52a,M;A(M)(H*1),N;J	N,N;X	a0;A	N,I;U	a6;a0:K	D,$253;X	a2;K	D,$254;X	a1;K	D,$255;R	a5;B	G,D
A	l0+8(FP),I
A	48a,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn30827(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a3;B	32(G),F;A	52a,I;A(I)(F*1),I;J	I,I;R	a6;T$253,D;B	F,H;U	a5;a1:B	G,D
A	l0+8(FP),I
A	48a,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn30827(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a3;B	32(G),F;A	52a,I;A(I)(F*1),I;J	I,I;R	a6;T$506,D;B	F,H;U	a5;a2:B	G,D
A	l0+8(FP),I
A	48a,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn30802(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;X	a4;a3:V	D,D
A D,r0+16(FP)
Y
a4:B	32(G),F;A	52a,I;A(I)(F*1),I;J	I,I;R	a6;B	F,H;a5:
A	l1+12(FP),F
A	F,F;AG	D,(H)(F*1);V	I,I;a6:A	44a,F;A	F,80(G);A	I,D
A D,r0+16(FP)
Y

TEXT ·Fn31329(SB),$128-36
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),N
C l5+28(FP),S
B	32(D),G;A	80(D),P;E-16(P),W;A	W,80(D);E-4(P),W;A$0,(G)(W*1);A	M,Z;A(Z)(G*1),d;E(N)(d*1),q;K	q,$31457280;y	a0;A$10,S;U	a4;a0:
B	D,m+0(FP)
A	N,l4+24(FP)
A	P,76a;A	W,84a;B	Z,104a;A	I,I;B	I,96a;A	F,F;B	F,88a;A(F)(G*1),M;A(I)(G*1),F;K	M,q;AD	a2
A	H,l3+20(FP)
E-4(P),G;A	S,I;A	q,H;A	F,N;A	G,S;A$1,F;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;A S,28a;O ·gcasmFwdFn30786(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;R	a5;B	32(G),H;A	84a,N;A(N)(H*1),S;J	S,S;X	a1;B	G,D;A	76a,P;U	a4;a1:B	104a,S;A(S)(H*1),P
A	l4+24(FP),M
T	M,P;B	88a,W;A	P,(H)(W*1);A(S)(H*1),d;B	96a,I;A	M,N;A	76a,P;A	84a,W;B	S,Z;B	H,G;A	D,F
B	m+0(FP),D
A	l3+20(FP),H
a2:J	N,N;X	a3;A	F,80a;B	G,112a;E(F)(d*1),I;A	H,F;A	N,M;B D,(c);A I,8a;A F,12a;A M,16a;O Hp12(SB)
B	m+0(FP),D
A	80a,F;B	112a,G;B	96a,I
A	l4+24(FP),N
A	76a,P;A	84a,W;B	104a,Z;a3:A	F,(G)(I*1);T	N,(G)(Z*1);A(G)(W*1),S;a4:A	P,80(D);A	S,D
A D,r0+32(FP)
Y
a5:V	D,D
A D,r0+32(FP)
Y

TEXT ·Fn3141(SB),$56-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
A	80(D),H;A	96(D),N;A	H,S;r	N,H;K	H,$65536;AN	a0;O Hp13(SB);U	ac;a0:B	32(D),H;E-16(S),N;A	N,80(D);B	·_consts+56(SB),P;A(P)(H*1),P;J	P,P;X	a1;V	G,G;U	a9;a1:B	·_consts+240(SB),P;A(H)(P*1),P;T$4,P;A(P)(H*1),P;J	P,P;AR	a2;V	G,G;U	a9;a2:B	·_consts+248(SB),P;k	P,H;C(H),H;B	64(D),P;j	P,H;y	ab;B	56(D),P;AA$4,H;B(P)(H*1),W;B	8(P)(H*1),G;B	Ty10(SB),H;j	W,H;R	aa
B	D,m+0(FP)
A	S,44a;A	N,40a;B(G),H;A	F,M;A	I,F;A	N,I;n$-16;O	H;n$16
B	m+0(FP),H
K	40(H),$0;R	a6;K	D,$-1;R	a3;B	H,D;A	44a,S;V	G,G;U	a9;a3:B	32(H),F;A	44a,G;E-8(G),M;Q(F)(M*1),M;K	M,$5;R	a5;A	40a,I;A	I,I;w(F)(I*1),X0;Ah	X1,X1;AQ	X0,X1;y	a4;B	H,D;A	G,S;A$-1,G;U	a9;a4:AQ	X1,X0;SETHI	CL;Q	CL,F;B	H,D;A	G,S;A	F,G;U	a9;a5:B	H,D;A	40a,I;B D,(c);A I,8a;O ·gcasmFwdFn13640(SB)
B	m+0(FP),F
K	40(F),$0;X	a7;a6:V	D,D
A D,r0+16(FP)
Y
a7:B	32(F),G;A	40a,I;A	I,I;B(G)(I*1),G;AW	G,G;AN	a8;B	F,D;A	44a,S;A$-1,G;U	a9;a8:AU	DL;Q	DL,G;B	F,D;A	44a,S;a9:A	S,80(D);A	G,D
A D,r0+16(FP)
Y
aa:B	W,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);ab:O	Tbnd(SB);ac:AP	D,D;U	ac

TEXT ·Fn31450(SB),$0-24
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(D),D;E	4(I),G;A(G)(D*1),G;A	G,N;Aq	G;E(M)(N*1),N;E-1(N),N;l	G,N;K	M,N;X	a0;A	F,S;U	a1;a0:A	I,N;k	D,N;C(N),N;A	F,S;B	N,F;AV	F,M;J	M,M;AS	a1;E	104(I),N;A(D)(N*1),N;K	N,M;AS	a1;E	116(I),N;E	112(I),P;A(D)(P*1),P;A	S,F;AV$3,S;T(D)(N*1),S;An	M,P;r	P,S;A	F,M;l$7,M;A	F,N;B	M,F;A$128,P;s	F,P;A	S,M;Q(D)(M*1),S;AM	P,S;v	R9B,(D)(M*1);A	N,S;a1:l	H,G;K	H,G;R	a2;A	I,G;k	D,G;C(G),F;AV	F,H;J	H,H;AS	a2;E	104(I),G;A(D)(G*1),G;K	G,H;AS	a2;E	116(I),G;T$112,I;A(D)(I*1),I;A	S,F;AV$3,S;T(D)(G*1),S;An	H,I;r	I,S;A	S,G;Q(D)(G*1),I;l$7,F;A$128,H;s	F,H;AM	H,I;v	BL,(D)(G*1);a2:
Y

TEXT ·Fn31494(SB),$96-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(D),S;A	S,72a;E-16(S),G;E	28(I),P;k	32(D),P;A	G,80(D);A	M,(P);T$-4,S;A	S,84a;A	M,I;V	M,M;A	F,H;A	M,N;A$4,F;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;A S,28a;O ·gcasmFwdFn30732(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;R	a1;B	32(G),P
A	l0+8(FP),W
E	20(W),Z;A	Z,80a;A	D,(P)(Z*1);A	72a,d;E-4(d),q;A	q,76a;A(q)(P*1),D;J	D,D;R	a0;B	G,D
A	l2+16(FP),I
A$4,F;V	M,M
A	l1+12(FP),H
A	M,N;A	84a,S;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;A S,28a;O ·gcasmFwdFn30732(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;R	a1;B	32(G),H
A	l0+8(FP),M
E	24(M),N;A	D,(H)(N*1);A	76a,N;A(N)(H*1),S;J	S,S;X	a3;A	80a,Z;B	H,P;a0:A(P)(Z*1),F;B	G,D
A	l2+16(FP),I
B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn30730(SB)
B	m+0(FP),G
K	40(G),$0;X	a2;a1:V	D,D
A D,r0+24(FP)
Y
a2:B	32(G),F;A	80a,I;A$0,(F)(I*1);A	76a,I;A(I)(F*1),F;U	a4;a3:E	16(M),I
A	l1+12(FP),N
A	N,(H)(I*1);E	8(M),I;B$-2401053092612145152,N;B	N,(H)(I*1);A	M,I;B$0,(H)(I*1);B	·_consts+2104(SB),I;B(I)(H*1),I;E	32(M),N;B	I,(H)(N*1);B	·_consts+2112(SB),I;B(I)(H*1),I;T$40,M;B	I,(H)(M*1);V	F,F;a4:A	72a,I;A	I,80(G);A	F,D
A D,r0+24(FP)
Y

TEXT ·Fn31591(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;E	16(I),H;A(H)(G*1),H;J	H,H;X	a0;T$20,I;A(I)(G*1),I;A	H,M;z$2,H;l$-8,H;T	I,H;E(I)(M*8),M;V	D,D;U	a2;a0:V	D,D
A D,r0+16(FP)
Y
a1:A	P,F;A	N,M;A	H,S;A	D,H;A	S,D;a2:A	H,N;A(N)(G*1),N;K	F,N;X	aa;A	N,S;l$2147483647,N;K	F,N;R	a3;A	H,D;U	a4;a3:A	D,P;A	H,D;A	P,H;a4:y	a5;E	8(D),I;K	F,N;a5:AT	a6;A	D,M;a6:A	M,N;r	I,M;AV$4,M;A	F,P;r	S,F;E(D)(F*8),F;E(I)(M*8),M;K	I,F;y	a7;A	M,D;U	a8;a7:A	M,D;A	F,M;a8:K	N,F;y	a9;A	M,D;a9:K	N,I;AT	a1;J	H,H;X	a0;aa:E	4(H),F;A(F)(G*1),D
A D,r0+16(FP)
Y

TEXT ·Fn31649(SB),$144-8
L
B m+0(FP),D
B	32(D),G;A	80(D),I;A	I,80a;E-304(I),S;A	S,80(D);E-4(I),S;A	S,100a;A$0,(G)(S*1);T$-300,I;A$8460855,F;V	M,M;A	M,H;A	H,N;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn34401(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;R	a9;A	D,84a;A	80a,I;E-264(I),H;E-4(I),M;A	M,96a;A	H,I;A	D,F;B	G,D;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn32112(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a9;A	D,92a;B	32(G),F;A	D,H;A$25829096,(F)(H*1);B	G,D;A	84a,I;B D,(c);A I,8a;O ·gcasmFwdFn34397(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a9;B	32(D),F;A	100a,G;A(G)(F*1),F;J	F,F;AO	a8;A	80(D),I;A	I,76a;T$-16,I;A	I,88a;A	I,80(D);B D,(c);A I,8a;O ·gcasmFwdFn37732(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;B	G,128a;A	88a,H;A	H,H;B(H)(G*1),H;B	H,112a;A	76a,H;E-8(H),M;B(M)(G*1),D;A	H,80(F);A$1000,I;B D,(c);B I,8a;O Hp268(SB);B 16a,D;B	112a,F;At$1000,F,F;A	96a,H;A	H,G;B	128a,M;A(G)(M*1),N;k	D,F;J	N,N;AO	a6;Ah	X0,X0;Ag	F,X0;w	·gcf64_43846a3eddf8cd80(SB),X1;AQ	X1,X0;y	a1;A	92a,I;E	140(I),N;Q(M)(N*1),N;AE$4,N;AD	a0;w	·gcf64_43846a3eddf8cd80(SB),X0;U	a5;a0:A$1,(M)(G*1);U	a7;a1:w	·gcf64_c384763b62073280(SB),X1;AQ	X0,X1;y	a3;A	92a,I;E	140(I),N;Q(M)(N*1),N;AE$4,N;AD	a2;w	·gcf64_c384763b62073280(SB),X0;U	a5;a2:A$1,(M)(G*1);U	a7;a3:w	X0,104a;B	G,120a
B	m+0(FP),D
B D,(c);w X0,8a;O ·gcasmFwdFn34592(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;J	D,D;X	a4;B	120a,N;A$1,(G)(N*1);A	92a,I;A	96a,H;U	a7;a4:A	92a,I;E	140(I),H;Q(H)(G*1),N;B	G,M;w	104a,X0;a5:B	M,128a;E	128(I),G;w	X0,(M)(G*1);l$240,N;AM$9,N;E	140(I),G;v	R8B,(M)(G*1);T$4,I
B	m+0(FP),D
V	F,F;A$120,M;B D,(c);A I,8a;A F,12a;A M,16a;O Hp20(SB);A	92a,I;E	124(I),G;B	128a,H;v$2,(H)(G*1);A	96a,H;U	a7;a6:A	92a,I;a7:
B	m+0(FP),D
A$1,F;A$-80,M;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn31703(SB)
B	m+0(FP),D
K	40(D),$0;R	a9;A	92a,I;A	96a,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn31681(SB);w 16a,X0
B	m+0(FP),D
K	40(D),$0;R	a9;B	32(D),G;k	·_consts+2120(SB),G;w	X0,(G);A	92a,I;A$1,F;A	96a,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn31686(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a9;B	32(G),F;k	·_consts+2128(SB),F;A	D,(F);B	G,D;a8:A	92a,I;B D,(c);A I,8a;O ·gcasmFwdFn31667(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;X	aa;a9:
Y
aa:A	80a,D;A	D,80(F)
Y

TEXT ·Fn31687(SB),$48-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
A	80(D),H;A	96(D),M;A	H,N;r	M,H;K	H,$65536;AN	a0;O Hp13(SB);U	aa;a0:B	32(D),H;E-32(N),M;A	M,80(D);A	F,M;A(M)(H*1),N;J	N,N;AO	a5
B	D,m+0(FP)
B	M,32a;E	140(I),N;A	N,28a;Q(N)(H*1),S;AE$0,S;AH	a1;A	I,S;A(S)(H*1),S;T$124,S;k	S,H;C(H),H;B	64(D),S;j	S,H;y	a9;B	56(D),S;AA$4,H;B(H)(S*1),P;B	8(H)(S*1),G;B	Ty6(SB),H;j	P,H;R	a8
A	I,l0+8(FP)
A	F,l1+12(FP)
B(G),H;O	H
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),H;B	32a,M;A(M)(H*1),N;J	N,N;AO	a5;A	28a,N;Q(N)(H*1),S;A	S,P;l$20,S;K	S,$4;A$-12,S;A$-10,W;Ac	W,S;l	P,S;AM$1,S;v	R9B,(H)(N*1);A(M)(H*1),P;J	P,P;AO	a5;Q	R9B,S
A	l1+12(FP),F
A	l0+8(FP),I
a1:AE$1,S;AH	a5;A	I,S;A(H)(S*1),S;r$-128,S;k	S,H;C(H),H;B	64(D),S;j	S,H;y	a7;B	56(D),S;AA$4,H;B(H)(S*1),P;B	8(H)(S*1),G;B	Ty6(SB),H;j	P,H;R	a6;B(G),H;O	H
B	m+0(FP),H
K	40(H),$0;X	a3;a2:
Y
a3:B	32(H),D;B	32a,F;A(F)(D*1),F;J	F,F;AR	a4;B	H,D;U	a5;a4:A	28a,F;Q(F)(D*1),G;AM$6,G;v	DL,(D)(F*1);B	H,D;a5:T$32,80(D)
Y
a6:B	P,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a7:O	Tbnd(SB);a8:B	P,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a9:O	Tbnd(SB);aa:U	aa

TEXT ·Fn31708(SB),$0-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(D),G;A	M,H;A(H)(G*1),M;J	M,M;AR	a0;V	F,F;U	a7;a0:E-8(F),M;K	M,$-8;y	a9;E	141(I),H;g(G)(H*1),H;A	H,M;s$7,H;l$15,H;s$11,M;l$15,M;K	M,H;R	a2;K	F,H;X	a1;V	F,F;U	a7;a1:E	144(I),F;A(G)(F*1),F;J	F,F;A$1,D;A$2,F;u	F,D
A D,r0+24(FP)
Y
a2:y	a4;K	F,H;AD	a3;V	F,F;U	a7;a3:K	F,M;y	a5;V	F,F;U	a7;a4:K	F,M;y	a5;K	F,H;AD	a5;V	F,F;U	a7;a5:K	F,H;X	a8;K	F,M;X	a6;A$1,F;U	a7;a6:E	148(I),F;A(F)(G*1),F;K	F,$86399999;A$3,F;A$1,G;Aa	G,F;a7:A	F,D
A D,r0+24(FP)
Y
a8:E	144(I),F;A(G)(F*1),F;J	F,F;A$1,D;A$2,F;u	F,D
A D,r0+24(FP)
Y
a9:A$1,(G)(H*1);V	D,D
A D,r0+24(FP)
Y

TEXT ·Fn31816(SB),$144-8
L
B m+0(FP),D
B	32(D),G;A	80(D),I;A	I,80a;E-288(I),S;A	S,80(D);E-4(I),S;A	S,100a;A$0,(G)(S*1);T$-276,I;A$9113282,F;V	M,M;A	M,H;A	H,N;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn34401(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;R	a9;A	D,84a;A	80a,I;E-240(I),H;E-4(I),M;A	M,96a;A	H,I;A	D,F;B	G,D;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn31804(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a9;A	D,92a;B	32(G),F;A	D,H;A$25836684,(F)(H*1);B	G,D;A	84a,I;B D,(c);A I,8a;O ·gcasmFwdFn34397(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a9;B	32(D),F;A	100a,G;A(G)(F*1),F;J	F,F;AO	a8;A	80(D),I;A	I,76a;T$-16,I;A	I,88a;A	I,80(D);B D,(c);A I,8a;O ·gcasmFwdFn37732(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;B	G,128a;A	88a,H;A	H,H;B(H)(G*1),H;B	H,112a;A	76a,H;E-8(H),M;B(M)(G*1),D;A	H,80(F);A$1000,I;B D,(c);B I,8a;O Hp268(SB);B 16a,D;B	112a,F;At$1000,F,F;A	96a,H;A	H,G;B	128a,M;A(G)(M*1),N;k	D,F;J	N,N;AO	a6;Ah	X0,X0;Ag	F,X0;w	·gcf64_43846a3eddf8cd80(SB),X1;AQ	X1,X0;y	a1;A	92a,I;E	140(I),N;Q(M)(N*1),N;AE$4,N;AD	a0;w	·gcf64_43846a3eddf8cd80(SB),X0;U	a5;a0:A$1,(M)(G*1);U	a7;a1:w	·gcf64_c384763b62073280(SB),X1;AQ	X0,X1;y	a3;A	92a,I;E	140(I),N;Q(M)(N*1),N;AE$4,N;AD	a2;w	·gcf64_c384763b62073280(SB),X0;U	a5;a2:A$1,(M)(G*1);U	a7;a3:w	X0,104a;B	G,120a
B	m+0(FP),D
B D,(c);w X0,8a;O ·gcasmFwdFn34592(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;J	D,D;X	a4;B	120a,N;A$1,(G)(N*1);A	92a,I;A	96a,H;U	a7;a4:A	92a,I;E	140(I),H;Q(H)(G*1),N;B	G,M;w	104a,X0;a5:B	M,128a;E	128(I),G;w	X0,(M)(G*1);l$240,N;AM$9,N;E	140(I),G;v	R8B,(M)(G*1);T$4,I
B	m+0(FP),D
V	F,F;A$120,M;B D,(c);A I,8a;A F,12a;A M,16a;O Hp20(SB);A	92a,I;E	124(I),G;B	128a,H;v$2,(H)(G*1);A	96a,H;U	a7;a6:A	92a,I;a7:
B	m+0(FP),D
A$1,F;A$-80,M;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn31703(SB)
B	m+0(FP),D
K	40(D),$0;R	a9;A	92a,I;A	96a,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn31681(SB);w 16a,X0
B	m+0(FP),D
K	40(D),$0;R	a9;B	32(D),G;k	·_consts+2136(SB),G;w	X0,(G);A	92a,I;A$1,F;A	96a,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn31686(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a9;B	32(G),F;k	·_consts+2144(SB),F;A	D,(F);B	G,D;a8:A	92a,I;B D,(c);A I,8a;O ·gcasmFwdFn31667(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;X	aa;a9:
Y
aa:A	80a,D;A	D,80(F)
Y

TEXT ·Fn31900(SB),$96-20
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),F;A	I,G;A(G)(F*1),F;J	F,F;AO	a7
B	D,m+0(FP)
A	I,l0+8(FP)
B	G,80a;A$56,I;B D,(c);A I,8a;O ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a4;B	32(F),G;J	D,D;X	a6;A	D,S;A$0,(G)(S*1);B	80a,P;A(P)(G*1),G;J	G,G;AO	a3;A	D,68a;B	S,72a;E	4(D),I;A	I,64a;B	F,D;A$20619,F;A$20620,M;V	H,H
A	l0+8(FP),N
B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn35243(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;B	32(D),F;B	80a,G;A(G)(F*1),H;J	H,H;AR	a0;A	68a,I;B	72a,H;U	a1;a0:B	72a,H;A	64a,M;A	M,(F)(H*1);A	68a,I;E	20(I),M;A$20621,(F)(M*1);A(G)(F*1),G;J	G,G;AR	a5;a1:A(H)(F*1),F;J	F,F;R	a2;A	I,D
B	m+0(FP),F
U	a3;a2:A	F,I;B D,(c);A I,8a;O ·gcasmFwdFn35245(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;A	68a,D
B	m+0(FP),F
a3:A	D,I;B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn33742(SB)
B	m+0(FP),F
K	40(F),$0;X	a7;a4:V	D,D
A D,r0+16(FP)
Y
a5:A(H)(F*1),G;T$12,G;A$20622,(F)(G*1);A	I,D
A D,r0+16(FP)
Y
a6:B	80a,F;A(F)(G*1),I;J	I,I;AR	a8;a7:V	D,D
A D,r0+16(FP)
Y
a8:A$7,(G)(F*1);V	D,D
A D,r0+16(FP)
Y

TEXT ·Fn32023(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	80(D),H;E-16(H),M;A	M,80(D);A	F,F;A(G)(F*1),M;J	M,M;AR	a0;V	F,F;U	a8;a0:E	101(I),M;A	M,M;k	G,M;AB(M),M;E	119(I),N;A	N,N;k	G,N;AB(N),N;K	N,M;A$19,M;A$1,N;AJ	N,M;K	M,$19;R	a2;E	119(I),F;k	G,F;AB(F),F;J	F,F;AO	a1;A$1,F;U	a8;a1:E	80(I),F;A(F)(G*1),F;U	a8;a2:E	100(I),M;k	G,M;AB(M),M;J	M,M;AR	a6;E	4(I),M;A(M)(G*1),M;K	M,$1;X	a6;E	101(I),M;k	G,M;AB(M),M;J	M,M;AR	a3;T$8,I;A(G)(I*1),I;U	a4;a3:A$1,I;a4:E-4(H),M;A	I,(G)(M*1);E-5500(I),N;E-4(H),S;A	S,S;A	N,(G)(S*1);K	I,N;Az	BL;Q	BL,I;V$1,I;J	I,I;X	a5;A$1,(G)(F*1);V	F,F;U	a8;a5:A(M)(G*1),F;U	a8;a6:E	101(I),F;k	G,F;AB(F),F;J	F,F;AO	a7;A$1,F;U	a8;a7:T$8,I;A(G)(I*1),F;a8:A	H,80(D);A	F,D
A D,r0+16(FP)
Y

TEXT ·Fn32025(SB),$144-8
L
B m+0(FP),D
B	32(D),G;A	80(D),I;A	I,80a;E-288(I),S;A	S,80(D);E-4(I),S;A	S,100a;A$0,(G)(S*1);T$-276,I;A$9113930,F;V	M,M;A	M,H;A	H,N;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn34401(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;R	a9;A	D,84a;A	80a,I;E-240(I),H;E-4(I),M;A	M,96a;A	H,I;A	D,F;B	G,D;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn31804(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a9;A	D,92a;B	32(G),F;A	D,H;A$25841560,(F)(H*1);B	G,D;A	84a,I;B D,(c);A I,8a;O ·gcasmFwdFn34397(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a9;B	32(D),F;A	100a,G;A(G)(F*1),F;J	F,F;AO	a8;A	80(D),I;A	I,76a;T$-16,I;A	I,88a;A	I,80(D);B D,(c);A I,8a;O ·gcasmFwdFn37732(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;B	G,128a;A	88a,H;A	H,H;B(H)(G*1),H;B	H,112a;A	76a,H;E-8(H),M;B(M)(G*1),D;A	H,80(F);A$1000,I;B D,(c);B I,8a;O Hp268(SB);B 16a,D;B	112a,F;At$1000,F,F;A	96a,H;A	H,G;B	128a,M;A(G)(M*1),N;k	D,F;J	N,N;AO	a6;Ah	X0,X0;Ag	F,X0;w	·gcf64_43846a3eddf8cd80(SB),X1;AQ	X1,X0;y	a1;A	92a,I;E	140(I),N;Q(M)(N*1),N;AE$4,N;AD	a0;w	·gcf64_43846a3eddf8cd80(SB),X0;U	a5;a0:A$1,(M)(G*1);U	a7;a1:w	·gcf64_c384763b62073280(SB),X1;AQ	X0,X1;y	a3;A	92a,I;E	140(I),N;Q(M)(N*1),N;AE$4,N;AD	a2;w	·gcf64_c384763b62073280(SB),X0;U	a5;a2:A$1,(M)(G*1);U	a7;a3:w	X0,104a;B	G,120a
B	m+0(FP),D
B D,(c);w X0,8a;O ·gcasmFwdFn34592(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;J	D,D;X	a4;B	120a,N;A$1,(G)(N*1);A	92a,I;A	96a,H;U	a7;a4:A	92a,I;E	140(I),H;Q(H)(G*1),N;B	G,M;w	104a,X0;a5:B	M,128a;E	128(I),G;w	X0,(M)(G*1);l$240,N;AM$9,N;E	140(I),G;v	R8B,(M)(G*1);T$4,I
B	m+0(FP),D
V	F,F;A$120,M;B D,(c);A I,8a;A F,12a;A M,16a;O Hp20(SB);A	92a,I;E	124(I),G;B	128a,H;v$2,(H)(G*1);A	96a,H;U	a7;a6:A	92a,I;a7:
B	m+0(FP),D
A$1,F;A$-80,M;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn31703(SB)
B	m+0(FP),D
K	40(D),$0;R	a9;A	92a,I;A	96a,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn31681(SB);w 16a,X0
B	m+0(FP),D
K	40(D),$0;R	a9;B	32(D),G;k	·_consts+2152(SB),G;w	X0,(G);A	92a,I;A$1,F;A	96a,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn31686(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a9;B	32(G),F;k	·_consts+2160(SB),F;A	D,(F);B	G,D;a8:A	92a,I;B D,(c);A I,8a;O ·gcasmFwdFn31667(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;X	aa;a9:
Y
aa:A	80a,D;A	D,80(F)
Y

TEXT ·Fn32181(SB),$144-8
L
B m+0(FP),D
B	32(D),G;A	80(D),I;A	I,80a;E-288(I),S;A	S,80(D);E-4(I),S;A	S,100a;A$0,(G)(S*1);T$-276,I;A$8766590,F;V	M,M;A	M,H;A	H,N;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn34401(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;R	a8;A	D,84a;A	80a,I;E-240(I),H;A	H,96a;E-4(I),M;A	M,92a;A	H,I;A	D,F;B	G,D;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn32173(SB)
B	m+0(FP),D
K	40(D),$0;R	a8;A	84a,I;B D,(c);A I,8a;O ·gcasmFwdFn34397(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a8;B	32(D),F;A	100a,G;A(G)(F*1),F;J	F,F;AO	a7;A	80(D),I;A	I,76a;T$-16,I;A	I,88a;A	I,80(D);B D,(c);A I,8a;O ·gcasmFwdFn37732(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;B	G,128a;A	88a,H;A	H,H;B(H)(G*1),H;B	H,112a;A	76a,H;E-8(H),M;B(M)(G*1),D;A	H,80(F);A$1000,I;B D,(c);B I,8a;O Hp268(SB);B 16a,D;B	112a,F;At$1000,F,F;A	92a,H;A	H,G;B	128a,M;A(G)(M*1),N;k	D,F;J	N,N;AO	a6;Ah	X0,X0;Ag	F,X0;w	·gcf64_43846a3eddf8cd80(SB),X1;AQ	X1,X0;y	a1;A	80a,I;E-100(I),N;Q(M)(N*1),N;AE$4,N;AD	a0;w	·gcf64_43846a3eddf8cd80(SB),X0;U	a5;a0:A$1,(M)(G*1);U	a6;a1:w	·gcf64_c384763b62073280(SB),X1;AQ	X0,X1;y	a3;A	80a,I;E-100(I),N;Q(M)(N*1),N;AE$4,N;AD	a2;w	·gcf64_c384763b62073280(SB),X0;U	a5;a2:A$1,(M)(G*1);U	a6;a3:w	X0,104a;B	G,120a
B	m+0(FP),D
B D,(c);w X0,8a;O ·gcasmFwdFn34592(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;J	D,D;X	a4;B	120a,N;A$1,(G)(N*1);A	92a,H;U	a6;a4:A	80a,I;E-100(I),H;Q(H)(G*1),N;B	G,M;w	104a,X0;a5:B	M,128a;E-112(I),G;w	X0,(M)(G*1);l$240,N;AM$9,N;E-100(I),G;v	R8B,(M)(G*1);T$-236,I
B	m+0(FP),D
V	F,F;A$120,M;B D,(c);A I,8a;A F,12a;A M,16a;O Hp20(SB);A	80a,G;E-116(G),H;B	128a,N;v$2,(N)(H*1);A	92a,H;a6:
B	m+0(FP),D
A	96a,I;A$1,F;A$-80,M;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn31703(SB)
B	m+0(FP),D
K	40(D),$0;R	a8;A	96a,I;A	92a,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn31681(SB);w 16a,X0
B	m+0(FP),D
K	40(D),$0;R	a8;B	32(D),G;k	·_consts+2168(SB),G;w	X0,(G);A	96a,I;A$1,F;A	92a,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn31686(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a8;B	32(G),F;k	·_consts+2176(SB),F;A	D,(F);B	G,D;a7:A	96a,I;B D,(c);A I,8a;O ·gcasmFwdFn31667(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;X	a9;a8:
Y
a9:A	80a,D;A	D,80(F)
Y

TEXT ·Fn32202(SB),$144-8
L
B m+0(FP),D
B	32(D),G;A	80(D),I;A	I,80a;E-288(I),S;A	S,80(D);E-4(I),S;A	S,100a;A$0,(G)(S*1);T$-276,I;A$8796913,F;V	M,M;A	M,H;A	H,N;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn34401(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;R	a8;A	D,84a;A	80a,I;E-240(I),H;A	H,96a;E-4(I),M;A	M,92a;A	H,I;A	D,F;B	G,D;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn32187(SB)
B	m+0(FP),D
K	40(D),$0;R	a8;A	84a,I;B D,(c);A I,8a;O ·gcasmFwdFn34397(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a8;B	32(D),F;A	100a,G;A(G)(F*1),F;J	F,F;AO	a7;A	80(D),I;A	I,76a;T$-16,I;A	I,88a;A	I,80(D);B D,(c);A I,8a;O ·gcasmFwdFn37732(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;B	G,128a;A	88a,H;A	H,H;B(H)(G*1),H;B	H,112a;A	76a,H;E-8(H),M;B(M)(G*1),D;A	H,80(F);A$1000,I;B D,(c);B I,8a;O Hp268(SB);B 16a,D;B	112a,F;At$1000,F,F;A	92a,H;A	H,G;B	128a,M;A(G)(M*1),N;k	D,F;J	N,N;AO	a6;Ah	X0,X0;Ag	F,X0;w	·gcf64_43846a3eddf8cd80(SB),X1;AQ	X1,X0;y	a1;A	80a,I;E-100(I),N;Q(M)(N*1),N;AE$4,N;AD	a0;w	·gcf64_43846a3eddf8cd80(SB),X0;U	a5;a0:A$1,(M)(G*1);U	a6;a1:w	·gcf64_c384763b62073280(SB),X1;AQ	X0,X1;y	a3;A	80a,I;E-100(I),N;Q(M)(N*1),N;AE$4,N;AD	a2;w	·gcf64_c384763b62073280(SB),X0;U	a5;a2:A$1,(M)(G*1);U	a6;a3:w	X0,104a;B	G,120a
B	m+0(FP),D
B D,(c);w X0,8a;O ·gcasmFwdFn34592(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;J	D,D;X	a4;B	120a,N;A$1,(G)(N*1);A	92a,H;U	a6;a4:A	80a,I;E-100(I),H;Q(H)(G*1),N;B	G,M;w	104a,X0;a5:B	M,128a;E-112(I),G;w	X0,(M)(G*1);l$240,N;AM$9,N;E-100(I),G;v	R8B,(M)(G*1);T$-236,I
B	m+0(FP),D
V	F,F;A$120,M;B D,(c);A I,8a;A F,12a;A M,16a;O Hp20(SB);A	80a,G;E-116(G),H;B	128a,N;v$2,(N)(H*1);A	92a,H;a6:
B	m+0(FP),D
A	96a,I;A$1,F;A$-80,M;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn31703(SB)
B	m+0(FP),D
K	40(D),$0;R	a8;A	96a,I;A	92a,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn31681(SB);w 16a,X0
B	m+0(FP),D
K	40(D),$0;R	a8;B	32(D),G;k	·_consts+2184(SB),G;w	X0,(G);A	96a,I;A$1,F;A	92a,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn31686(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a8;B	32(G),F;k	·_consts+2192(SB),F;A	D,(F);B	G,D;a7:A	96a,I;B D,(c);A I,8a;O ·gcasmFwdFn31667(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;X	a9;a8:
Y
a9:A	80a,D;A	D,80(F)
Y

TEXT ·Fn32271(SB),$96-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;E	8(F),N;A(N)(G*1),S;E	4(F),P;Ad(P)(G*1),W;AK(W),W;A	W,Z;s$5,W;J	Z,Z;AJ	S,W;A	W,S;AV$31,W;l	S,W;A	S,d;r	W,S;AE$0,Z;AD	a0;A$-1,H;U	a4;a0:A	N,84a;A	P,80a;E	16(F),q;A(q)(G*1),G;AE$1,Z;AD	a1;E	6(F),G;a1:A	G,60a;K	d,W;A	d,N;Aa	W,d;J	W,W;A$0,F;Af	d,F;r	F,N;E(G)(F*2),I;K	N,S;Aa	S,N;J	S,S;A$0,F;Af	N,F;A$25849712,M;A$12,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn35764(SB);C 24a,D;J	D,D;X	a2;A	60a,G;r	G,D;AV$1,D;U	a3;a2:A$-1,D;a3:
B	m+0(FP),N
B	32(N),G
A	l1+12(FP),F
A	l0+8(FP),I
A	84a,N;A	80a,P;A	D,H
B	m+0(FP),D
a4:J	H,H;AS	af;Ad(G)(P*1),S;AK(S),W;A(G)(N*1),Z;J	W,W;AN	a5;A	Z,M;U	a6;a5:s$5,W;A	Z,M;A	W,Z;a6:E	12(H),W;K	Z,W;AR	a7;A	W,d;U	a8;a7:A	W,d;A	Z,W;a8:E	16(F),q;A	q,84a;g(G)(P*1),P;r	W,Z;A(G)(q*1),q;AE$1,P;AD	a9;E	6(F),q;a9:AK	P,P;J	P,P;AS	aa;s$5,P;A	P,M;aa:K	M,W;AR	ab;A	W,P;U	ac;ab:A	W,P;A	M,W;ac:J	P,P;AN	ad;V	W,W;ad:A	d,76a;A	80(D),P;E-16(P),F;A	F,80(D);E-2(P),d;AG$47,(G)(d*1);r	W,M;K	M,Z;Aa	Z,M;J	Z,Z;A$0,Z;Af	M,Z;J	Z,Z;AR	ae;T	Z,Z;E(q)(W*2),W;U	ao;ae:V	M,M;U	ag;af:
Y
ag:A	P,80(D);J	M,M;X	ah;r	q,M;AV$1,M;U	ai;ah:A$-1,M;ai:J	M,M;AN	aj;A(G)(N*1),W;AK(S),M;A	M,Z;s$5,Z;J	M,M;AJ	W,Z;U	ak;aj:A	M,Z;ak:A	F,80(D);r	H,Z;K	I,$-260;X	am;A	P,68a;E-12(Z),W;A(G)(N*1),N;AK(S),S;A	S,Z;s$5,S;E	260(I),F;J	Z,Z;AJ	N,S;A	76a,N;K	S,N;A	S,d;Aa	N,S;J	N,N;A$0,M;Af	S,M;r	M,d;K	d,W;Aa	W,d;J	W,W;A$0,N;Af	d,N;K	N,$25;AO	al;A	F,72a;A	N,64a;A	84a,H;A(G)(H*1),G
A	l1+12(FP),H
T$6,H;J$2,Z;u	H,G;E(G)(M*2),I;A	N,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn35272(SB)
B	m+0(FP),D
B	32(D),G;A	72a,F;A	64a,N;A	68a,P;al:E-4(P),S;A$0,(G)(S*1);E-4(P),H;A	F,I;A$25,F;A	N,M;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn35781(SB);C 24a,D
B	m+0(FP),G
B	32(G),N;B	G,D
A	l0+8(FP),I
A	68a,P;B	N,G;am:A	P,80(D);E	284(I),D;v$0,(G)(D*1);U	af;an:T$-2,Z;T$2,W;ao:A	W,d;g(G)(d*1),d;K	d,$47;X	ap;K	Z,$2;R	an;V	M,M;U	ag;ap:A	W,M;U	ag

TEXT ·Fn32313(SB),$56-20
L
B m+0(FP),D
C l0+8(FP),I
A	80(D),F;A	96(D),G;A	F,H;r	G,F;K	F,$65536;AN	a0;O Hp13(SB);U	a9;a0:
B	D,m+0(FP)
A	I,l0+8(FP)
B	32(D),F;E-32(H),G;A	G,80(D);A	I,G;A$25852304,(F)(G*1);E	244(I),G;A(G)(F*1),I;B D,(c);A I,8a;O ·gcasmFwdFn35245(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),F
A	l0+8(FP),G
T$248,G;A(G)(F*1),I;B D,(c);A I,8a;O ·gcasmFwdFn35245(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),F
A	l0+8(FP),G
T$220,G;A(G)(F*1),I;B D,(c);A I,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),F
A	l0+8(FP),G
T$212,G;A(G)(F*1),I;B D,(c);A I,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),H
A	l0+8(FP),I
E	236(I),M;A(M)(H*1),M;J	M,M;X	a1;A	M,N;A(N)(H*1),N;T$4,N;k	N,H;C(H),H;B	64(D),N;j	N,H;y	a8;B	56(D),N;AA$4,H;B(H)(N*1),S;B	8(H)(N*1),G;B	Ty2(SB),H;j	S,H;R	a7;B(G),F;A	M,I;n$-24;O	F;n$24
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),H
A	l0+8(FP),I
a1:E	240(I),M;A(M)(H*1),M;J	M,M;X	a2;A	M,N;A(H)(N*1),N;T$4,N;k	N,H;C(H),H;B	64(D),N;j	N,H;y	a6;B	56(D),N;AA$4,H;B(H)(N*1),S;B	8(H)(N*1),G;B	Ty2(SB),H;j	S,H;R	a5;B(G),F;A	M,I;n$-24;O	F;n$24
B	m+0(FP),D
K	40(D),$0;R	a3
A	l0+8(FP),I
a2:T$268,I;B D,(c);A I,8a;O ·gcasmFwdFn32350(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a3
A	l0+8(FP),I
T$252,I;B D,(c);A I,8a;O ·gcasmFwdFn32350(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a3
A	l0+8(FP),I
T$112,I;B D,(c);A I,8a;O ·gcasmFwdFn34476(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a3
A	l0+8(FP),I
T$76,I;B D,(c);A I,8a;O ·gcasmFwdFn34397(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a3
A	l0+8(FP),I
B D,(c);A I,8a;O ·gcasmFwdFn32061(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;X	a4;a3:V	D,D
A D,r0+16(FP)
Y
a4:T$32,80(F)
A D,r0+16(FP)
Y
a5:B	S,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a6:O	Tbnd(SB);a7:B	S,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a8:O	Tbnd(SB);a9:U	a9

TEXT ·Fn32321(SB),$80-24
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(D),N;A	H,S;A(S)(N*1),P;J	P,P;AR	a0;J	M,M;X	a6;A	M,H;A(N)(H*1),H;T$4,H;k	N,H;C(H),H;B	64(D),N;j	N,H;y	aa;B	56(D),N;AA$4,H;B(H)(N*1),S;B	8(H)(N*1),G;B	Ty2(SB),I;j	S,I;R	a9;B(G),F;A	M,I;n$-32;O	F;n$32
B	m+0(FP),F
K	40(F),$0;R	a5
Y
a0:
A	F,l1+12(FP)
A	H,l3+20(FP)
E	244(I),G;A	G,60a;A(G)(N*1),P;J	P,P;R	a2
A	M,l2+16(FP)
B	S,64a;A$20423,I;A$20424,F;A$20874,M;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn35240(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a5;B	32(G),N;A	60a,S;A	D,(N)(S*1);B	64a,P;A(P)(N*1),P;J	P,P;AR	a1
A	l2+16(FP),I
J	I,I;X	a6;A	I,H;A(N)(H*1),H;T$4,H;k	N,H;C(H),H;B	64(G),M;j	M,H;y	a8;B	56(G),M;AA$4,H;B(H)(M*1),D;B	8(H)(M*1),H;B	Ty2(SB),M;j	D,M;R	a7;B(H),F;B	G,D;B	H,G;n$-32;O	F;n$32
B	m+0(FP),F
K	40(F),$0;R	a5
Y
a1:E	20(D),P;A$20621,(N)(P*1);B	G,D
A	l1+12(FP),F
A	S,G
A	l3+20(FP),H
A	l2+16(FP),M
a2:J	M,M;R	a4;A$76,I;B D,(c);A I,8a;O ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a5;J	D,D;R	a3;B	32(F),N;B	F,D
A	l1+12(FP),F
A	60a,G
A	l3+20(FP),H
V	M,M;U	a4;a3:A	D,56a;A	D,I;A$76,M;B	F,D;V	F,F;B D,(c);A I,8a;A F,12a;A M,16a;O Hp20(SB)
B	m+0(FP),D
A	56a,I;B D,(c);A I,8a;O ·gcasmFwdFn32060(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a5;B	32(G),N;A	D,S;A$25852716,(N)(S*1)
A	l1+12(FP),F
A	60a,G
A	l3+20(FP),H
A	D,M
B	m+0(FP),D
a4:A(N)(G*1),I;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn35255(SB)
B	m+0(FP),G
K	40(G),$0;X	a6;a5:
Y
a6:
Y
a7:B	M,I;B	Ty1(SB),F;O	Tsig(SB);a8:O	Tbnd(SB);a9:B	S,D;B	Ty1(SB),F;O	Tsig(SB);aa:O	Tbnd(SB);AP	D,D

TEXT ·Fn32478(SB),$96-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	80(D),H;A	H,68a;E-64(H),N;A	N,80(D);E-8(H),S;B$0,(G)(S*1);E-12(H),S;A	S,84a;A$0,(G)(S*1);E-48(H),S;A	S,80a;v$0,(G)(S*1);E-52(H),S;A$8,(G)(S*1);A	N,S;B$0,(G)(S*1);E-56(H),S;A	S,76a;T$-44,H;A	H,(G)(S*1);A	F,M;A	N,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn32464(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a0;B	32(G),F;A	D,H;A	84a,M;A(M)(F*1),I;A(H)(F*1),F;A	F,60a;B	G,D;B D,(c);A I,8a;O ·gcasmFwdFn33742(SB)
B	m+0(FP),D
K	40(D),$0;R	a0;B	32(D),F;A	68a,G;E-60(G),H;A(H)(F*1),M;J	M,M;AR	a1;A	H,84a;A	76a,N;V	I,I;V	S,S;U	a4;a0:V	D,D
A D,r0+16(FP)
Y
a1:A	80a,H;Q(F)(H*1),H;J	H,H;X	a2;A	76a,G;A(F)(G*1),I;B D,(c);A I,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),F
K	40(F),$0;R	a0;B	F,D;A	68a,G;a2:A	G,80(D);A	60a,D
A D,r0+16(FP)
Y
a3:T$4,I;a4:A(F)(N*1),P;T	I,P;A	P,P;A(F)(P*1),P;J	P,P;X	a5;A	I,72a;A	S,64a;A	P,I;B D,(c);A I,8a;O ·gcasmFwdFn33742(SB)
B	m+0(FP),D
K	40(D),$0;R	a0;B	32(D),F;A	84a,G;A(G)(F*1),M;A	68a,G;A	72a,I;A	84a,H;A	76a,N;A	64a,S;a5:t	S;K	M,S;AO	a3;U	a1

TEXT ·Fn32486(SB),$88-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),N
B	32(D),F;A	80(D),G;A	G,60a;E-32(G),M;A	M,64a;A	M,80(D);E	52(H),M;A$0,(F)(M*1);A	H,H;A(F)(H*1),H;v$0,(F)(H*1);T$-8,G;A	G,G;B	G,72a;A$9437044,(F)(G*1);A$9437044,I;B D,(c);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;A	60a,H;T$-4,H;A	D,(G)(H*1);B	72a,H;A(H)(G*1),G
A	l3+20(FP),I
A	D,M
A	l4+24(FP),H
B	F,D;A	G,F;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn34270(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),G;A	60a,N;E-16(N),S;A	S,S
A	l0+8(FP),I
A	I,(G)(S*1);J	I,I;R	a0;E-12(N),P;A$0,(G)(P*1);U	a1;a0:B	S,72a;B D,(c);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;A	60a,H;E-12(H),M;A	D,(G)(M*1);B	F,D;A	H,N;B	72a,S;a1:A(G)(S*1),F;T$-12,N;A(G)(N*1),M
A	l3+20(FP),I
A	l4+24(FP),H
B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn34270(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),F;A	60a,G;E-24(G),H;A	H,H;B	H,72a;T$-20,G;A	G,68a
A	l1+12(FP),G
J	G,G;A$8469579,I;A$8842471,G;u	G,I;A	I,(F)(H*1);B D,(c);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;A	68a,H;A	D,(G)(H*1);B	72a,M;A(M)(G*1),M;A(H)(G*1),G;B	F,D
A	l3+20(FP),I
A	M,F;A	G,M
A	l4+24(FP),H
B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn34270(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),F;A	64a,G;A	G,G;B	G,72a;A	60a,H;T$-28,H;A	H,68a
A	l2+16(FP),H
J	H,H;A$8526615,I;A$8526450,H;u	H,I;A	I,(F)(G*1);B D,(c);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;A	68a,H;A	D,(G)(H*1);B	72a,M;A(M)(G*1),M;A(H)(G*1),G;B	F,D
A	l3+20(FP),I
A	M,F;A	G,M
A	l4+24(FP),H
B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn34270(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;X	a3;a2:
Y
a3:A	60a,D;A	D,80(F)
Y

TEXT ·Fn32489(SB),$72-20
L
B m+0(FP),D
C l0+8(FP),I
A	80(D),H;A	96(D),M;A	H,N;r	M,H;K	H,$65536;AS	a0
B	D,m+0(FP)
A	I,l0+8(FP)
B	32(D),H;E-32(N),M;A	M,80(D);A	I,M;A$25856052,(H)(M*1);E	120(I),M;A(M)(H*1),N;J	N,N;AR	a2;A	M,60a;V	F,F;V	G,G;U	a6;a0:O Hp13(SB);a1:AP	D,D;U	a1;a2:E	824(I),F;A$25858952,(H)(F*1);T$1112,I;B D,(c);A I,8a;O ·gcasmFwdFn32393(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a4
A	l0+8(FP),I
T$952,I;B D,(c);A I,8a;O ·gcasmFwdFn32393(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a4
A	l0+8(FP),I
T$828,I;B D,(c);A I,8a;O ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a4;B	32(D),F
A	l0+8(FP),G
E	20(G),H;Q(F)(H*1),H;J	H,H;X	a3;T$12,G;A(G)(F*1),I;B D,(c);A I,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),F
K	40(F),$0;R	a4;B	F,D
A	l0+8(FP),G
a3:T$32,80(D);A	G,D
A D,r0+16(FP)
Y
a4:V	D,D
A D,r0+16(FP)
Y
a5:T$8,F;A	S,G;a6:E	12(I),S;A(H)(S*1),S;T	F,S;A	S,S;A(S)(H*1),S;J	S,S;X	a7;A	S,N;A(N)(H*1),N;T$4,N;k	N,H;C(H),H;B	64(D),N;j	N,H;y	a9;B	56(D),N;AA$4,H;B(N)(H*1),P;B	8(N)(H*1),H;B	Ty2(SB),N;j	P,N;R	a8;A	F,56a;A	G,52a;B(H),F;A	S,I;B	H,G;n$-24;O	F;n$24
B	m+0(FP),D
K	40(D),$0;R	a4;B	32(D),H;A	60a,M;A(M)(H*1),N;A	56a,F;A	52a,G
A	l0+8(FP),I
a7:E	1(G),S;K	N,S;AO	a5;U	a2;a8:B	P,D;B	N,I;B	Ty1(SB),F;O	Tsig(SB);a9:O	Tbnd(SB);AP	D,D

TEXT ·Fn32539(SB),$88-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),N
A	80(D),G;A	96(D),H;A	G,S;r	H,G;K	G,$65536;AN	a0;O Hp13(SB);U	al;a0:
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	N,l4+24(FP)
A	S,76a;E-80(S),G;A	G,80(D);A	F,I;A$8907198,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn37990(SB);C 16a,D;J	D,D;R	a1
B	m+0(FP),D
U	ai;a1:
B	m+0(FP),D
B	32(D),H
A	l1+12(FP),I
A	I,N;Q(N)(H*1),N;K	N,$100;X	a4;K	N,$103;X	a2;K	N,$112;R	a5;E	1(I),N;Q(N)(H*1),N;K	N,$101;R	a5;E	2(I),N;Q(N)(H*1),N;K	N,$114;R	a5;E	3(I),N;Q(N)(H*1),N;J	N,N;R	a5;A$9,F;U	a7;a2:t	I;A$8676787,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn37990(SB);C 16a,D;J	D,D;X	a3
B	m+0(FP),D
A	l1+12(FP),I
U	a5;a3:
B	m+0(FP),D
B	32(D),H;A$10,F;U	a7;a4:t	I;A$8781194,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn37990(SB);C 16a,D;J	D,D;X	a6
B	m+0(FP),D
A	l1+12(FP),I
a5:
A	l4+24(FP),F
B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn33535(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;A	D,F;B	G,D;U	a7;a6:
B	m+0(FP),D
B	32(D),H;A$8,F;a7:
A	l4+24(FP),M
A	M,N;A(H)(N*1),N;J	N,N;AO	ai;z$6,F
A	l0+8(FP),N
T$4,N;A(N)(H*1),S;E(F)(S*1),S;E	4(S),S;A	S,S;Q(H)(S*1),S;AE$0,S;AD	ai;A	76a,S;E-4(S),P;A$0,(H)(P*1)
A	l2+16(FP),I
A	I,W;A(H)(W*1),W;T$16,W;k	W,H;C(H),H;B	64(D),W;j	W,H;y	ak;B	56(D),W;AA$4,H;B(W)(H*1),Z;B	8(W)(H*1),G;B	Ty10(SB),H;j	Z,H;R	aj;A	F,52a;A	N,72a;A	P,68a;B(G),H;E-4(S),F;n$-24;O	H;n$24
B	m+0(FP),H
K	40(H),$0;R	ag;B	32(H),G;A	76a,F;E-8(F),M;A	D,(G)(M*1);E-72(F),N;A	N,60a;E-68(F),S;A	N,P;E-8(F),W;A	W,W;A	68a,Z;A(Z)(G*1),Z;AG$8,(G)(S*1);A$26254004,(G)(P*1);A(W)(G*1),I;J	I,I;R	a8;AG$2,(G)(S*1);U	af;a8:K	Z,$-1;AS	a9;X	ab;E(I)(Z*2),P;A	P,P;g(P)(G*1),P;J	P,P;X	aa;a9:AG$1,(G)(S*1);E-60(F),S;B$0,(G)(S*1);U	af;aa:A$8,D;U	ac;ab:A	M,68a;A	S,64a;A	I,56a;B	H,D;B D,(c);A I,8a;O ·gcasmFwdFn35766(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;A	64a,H;g(H)(G*1),M;A	76a,F;A	56a,I;A	60a,N;A	H,S;A	D,Z;A	M,D
B	m+0(FP),H
A	68a,M;ac:K	Z,$1023;AO	ad;l$31,D;A	Z,P;z$5,Z;AM	Z,D;U	ae;ad:E-64(F),P;A	Z,(G)(P*1);AM$-32,D;A	Z,P;ae:E-56(F),W;A	I,(G)(W*1);AG	D,(G)(S*1);E-60(F),S;t	P;A	P,(G)(S*1);af:A(G)(M*1),M;E-76(F),S;A	M,(G)(S*1);A	72a,M;A(G)(M*1),G;A	52a,M;E(G)(M*1),I;B	H,D;A	N,F;B D,(c);A I,8a;A F,12a;O ·Fn35529(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	ag;A	60a,I;B D,(c);A I,8a;O ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;X	ah;ag:
Y
ah:B	F,D;ai:A	76a,F;A	F,80(D)
Y
aj:B	Z,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);ak:O	Tbnd(SB);al:U	al

TEXT ·Fn32579(SB),$104-36
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),N
B	32(D),G;E	72(I),Z;E	76(I),d;A(G)(d*1),q;A(Z)(G*1),S;K	q,$-1;R	a0;E	80(I),q;A(q)(G*1),q;T	S,q;J	q,q;AO	a3;a0:A	Z,92a;J	S,S;AR	a1
A	I,l0+8(FP)
A	F,l1+12(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
A	d,88a;E	68(I),W;Q(G)(W*1),G;E	4(I),W;E	2(S),Z;A	F,I;A	M,F;A	W,M;A$2,H;A	G,S;A	N,P;A	Z,N;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;A S,28a;A P,32a;O ·gcasmFwdFn32078(SB);C 40a,D
B	m+0(FP),D
K	40(D),$0;R	a4;B	32(D),G;A	92a,W;A(W)(G*1),S
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),H
A	l4+24(FP),N
A	W,Z;A	88a,d;a1:E	80(I),W;A(G)(W*1),q;J	q,q;AR	a2;A	W,88a;A(G)(d*1),W;E	1(W),Z;E	68(I),d;Q(G)(d*1),G;E(S)(H*1),d;E	4(I),M;E(W)(q*1),W;E	1(W),W;A	F,I;A	d,F;A	Z,H;A	G,S;A	N,P;A	W,N;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;A S,28a;A P,32a;O ·gcasmFwdFn32078(SB);C 40a,D
B	m+0(FP),G
K	40(G),$0;R	a4;B	32(G),F;A	92a,G;A(G)(F*1),S;A	88a,G;A(G)(F*1),q;a2:E(q)(S*1),F;U	a6;a3:E	68(I),Z;Q(G)(Z*1),P;E	4(I),G;T$2,S;A	F,I;A	M,F;A	H,M;A	G,H;A	N,W;A$2,N;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;A S,28a;A P,32a;A W,36a;O ·gcasmFwdFn32079(SB);C 40a,D
B	m+0(FP),G
K	40(G),$0;X	a5;a4:V	D,D
A D,r0+32(FP)
Y
a5:A	D,F;a6:A	F,D
A D,r0+32(FP)
Y

TEXT ·Fn32639(SB),$88-24
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(D),G;A	80(D),N;A	N,52a;E-128(N),S;A	S,80(D);E	8(I),P;A(P)(G*1),P;J	P,P;R	a0;E	4(I),F;A(F)(G*1),F;A	F,48a;A	M,I;B D,(c);A I,8a;O ·gcasmFwdFn32424(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a3;B	32(F),G;A	48a,I;E(I)(D*4),D;E	108(D),D;A	D,D;A(D)(G*1),D;U	a5;a0:
A	I,l0+8(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	P,68a;A	S,I;A	M,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn32395(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a3;A	D,72a
A	l1+12(FP),I
T$96,I;A	D,F
A	l3+20(FP),M
B	G,D;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn32696(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),G
A	l3+20(FP),H
A	H,H;A(G)(H*1),G;J	G,G;AR	a1;A$5,F;U	a2;a1:A	52a,I;T$-64,I;A	I,76a;A	68a,F;A	72a,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn33117(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;A	76a,I;B D,(c);A I,8a;O ·gcasmFwdFn33534(SB);C 16a,D;A	D,64a
B	m+0(FP),D
A	76a,I;B D,(c);A I,8a;O ·gcasmFwdFn35521(SB);C 16a,D;A	64a,F;J	F,F;A$5,G;AJ	G,F
B	m+0(FP),D
K	40(D),$0;R	a3;a2:A	F,60a;A	72a,I;B D,(c);A I,8a;O ·gcasmFwdFn32393(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),F
A	l0+8(FP),G
T$4,G;A(G)(F*1),F;A	F,56a
A	l2+16(FP),I
B D,(c);A I,8a;O ·gcasmFwdFn32424(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a3;B	32(F),H;A	56a,I;A	I,N;A(N)(H*1),N;T$8,N;k	N,H;C(H),H;B	64(F),N;j	N,H;y	a7;B	56(F),N;AA$4,H;B(N)(H*1),S;B	8(N)(H*1),G;B	Ty10(SB),H;j	S,H;R	a6;B(G),H;A	60a,M;A	D,N;B	F,D;A	N,F;n$-24;O	H;n$24
B	m+0(FP),H
K	40(H),$0;X	a4;a3:
Y
a4:B	32(H),G;B	H,F;a5:
A	l1+12(FP),I
T$184,I;A	D,(G)(I*1);A	52a,D;A	D,80(F)
Y
a6:B	S,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a7:O	Tbnd(SB);AP	D,D

TEXT ·Fn32712(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(D),G;A	G,56a;E-16(G),N;A	I,S;AM	F,I;B	32(D),P;A	N,80(D);J	I,I;R	a0;A	M,I;A$25860648,F;V	M,M;A$-1,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn35502(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a4;B	32(G),D;A	56a,F;E-8(F),I;A$25860648,(D)(I*1);U	a3;a0:A	S,68a
A	F,l1+12(FP)
A	M,l2+16(FP)
E-4(G),N;AG$46,(P)(N*1);E-4(G),F;A	M,I;V	M,M;A$1,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn35502(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;R	a4;A	68a,G;J	G,G;AO	a8;B	32(D),N;a1:
A	l1+12(FP),S
K	S,$-1;X	a2;r	G,S;J	S,S;AO	a6;A	56a,F;B	D,G;U	a3;a2:A	56a,F;E-2(F),G;AG$42,(N)(G*1);T$-2,F
A	l2+16(FP),I
V	M,M;A$1,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn35502(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a4;A	56a,F;a3:A	F,80(G)
Y
a4:
Y
a5:E-1(G),S;a6:A	S,60a
A	l2+16(FP),I
A$35,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn35532(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a4;A	60a,G;K	G,$1;R	a5;A	56a,F;B	D,G;U	a3;a7:AF	G;a8:A	G,64a
A	l2+16(FP),I
A$48,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn35532(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a4;A	64a,G;K	G,$1;R	a7;B	32(D),N;A	68a,G;U	a1

TEXT ·Fn32964(SB),$64-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	F,H;B(G)(H*1),H;k$6,H;j	H,$5;AT	a8
A	F,l1+12(FP)
E-1(H),N;K	N,$1;AO	a4;K	H,$1;R	a1;E	96(I),H;A(H)(G*1),I;J	I,I;X	a0;A	H,52a;B D,(c);A I,8a;O ·gcasmFwdFn33070(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a9;A	D,I;B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn33742(SB)
B	m+0(FP),F
K	40(F),$0;R	a9;B	32(F),G
A	l1+12(FP),F
A	52a,H;a0:A	F,(G)(H*1)
Y
a1:K	H,$2;X	a3;E	100(I),H;A(H)(G*1),I;J	I,I;X	a2;A	H,52a;B D,(c);A I,8a;O ·gcasmFwdFn33070(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a9;A	D,I;B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn33742(SB)
B	m+0(FP),F
K	40(F),$0;R	a9;B	32(F),G
A	l1+12(FP),F
A	52a,H;a2:A	F,(G)(H*1)
Y
a3:A	F,M;A$3,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn32965(SB)
B	m+0(FP),G
K	40(G),$0;R	a9
Y
a4:K	H,$3;X	a7;K	H,$4;X	a6;E	80(I),H;A(H)(G*1),I;J	I,I;X	a5;A	H,52a;B D,(c);A I,8a;O ·gcasmFwdFn33070(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a9;A	D,I;B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn33742(SB)
B	m+0(FP),F
K	40(F),$0;R	a9;B	32(F),G
A	l1+12(FP),F
A	52a,H;a5:A	F,(G)(H*1)
Y
a6:A	F,M;A$1,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn32965(SB)
B	m+0(FP),G
K	40(G),$0;R	a9
Y
a7:A	F,M;A$2,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn32965(SB)
B	m+0(FP),G
K	40(G),$0;R	a9
Y
a8:A	F,I;B D,(c);A I,8a;O ·gcasmFwdFn33070(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a9;A	D,I;B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn33742(SB)
B	m+0(FP),F
K	40(F),$0;X	aa;a9:
Y
aa:
Y

TEXT ·Fn32993(SB),$80-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
A	80(D),H;A	96(D),M;A	H,N;r	M,H;K	H,$65536;AN	a0;O Hp13(SB);U	aa;a0:
B	D,m+0(FP)
A	N,60a;B	32(D),H;E-16(N),M;A	M,80(D);E	24(I),M;A(H)(M*1),M;J	M,M;X	a1;E	4(F),M;g(H)(M*1),S;A	S,P;l$30,S;A	I,W;J$1,P;A$2,P;u	P,S;AG	S,(H)(M*1);A(W)(H*1),M;T$52,M;k	M,H;C(H),H;B	64(D),M;j	M,H;y	a9;B	56(D),M;AA$4,H;B(H)(M*1),S;B	8(H)(M*1),G;B	Ty8(SB),H;j	S,H;R	a8
A	I,l0+8(FP)
A	F,l1+12(FP)
B	W,64a;B(G),F;n$-32;O	F;n$32
B	m+0(FP),F
K	40(F),$0;R	a2;B	32(F),G;A	60a,N;E-6(N),S;AG	D,(G)(S*1);E-6(N),G;B	F,D
A	l1+12(FP),I
A	G,F;V	M,M;A$1,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn35502(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),H;B	64a,M;A(M)(H*1),N;T$52,N;k	N,H;C(H),H;B	64(D),N;j	N,H;y	a7;B	56(D),N;AA$4,H;B(H)(N*1),S;B	8(H)(N*1),G;B	Ty8(SB),I;j	S,I;R	a6;B(G),F
A	l0+8(FP),I
n$-32;O	F;n$32
B	m+0(FP),F
K	40(F),$0;R	a2;B	32(F),G;A	60a,N;E-4(N),S;AG	D,(G)(S*1);E-4(N),G;B	F,D
A	l1+12(FP),I
A	G,F;V	M,M;A$1,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn35502(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),H;B	64a,M;A(M)(H*1),M;T$52,M;k	M,H;C(H),H;B	64(D),M;j	M,H;y	a5;B	56(D),M;AA$4,H;B(H)(M*1),N;B	8(H)(M*1),G;B	Ty8(SB),I;j	N,I;R	a4;B(G),F
A	l0+8(FP),I
n$-32;O	F;n$32
B	m+0(FP),F
K	40(F),$0;R	a2;B	32(F),G;A	60a,N;E-2(N),S;AG	D,(G)(S*1);E-2(N),G;B	F,D
A	l1+12(FP),I
A	G,F;V	M,M;A$1,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn35502(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a2;U	a3;a1:B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn32981(SB)
B	m+0(FP),G
K	40(G),$0;X	a3;a2:
Y
a3:A	60a,D;A	D,80(G)
Y
a4:B	N,D;B	Ty1(SB),F;O	Tsig(SB);a5:O	Tbnd(SB);a6:B	S,D;B	Ty1(SB),F;O	Tsig(SB);a7:O	Tbnd(SB);a8:B	S,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a9:O	Tbnd(SB);aa:U	aa

TEXT ·Fn33052(SB),$88-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(D),G;A	80(D),F;A	F,60a;E-176(F),H;A	H,80(D);E-168(F),H;A	H,76a;A	M,(G)(H*1);E	80(I),M;A	M,68a;E-164(F),I;T$-168,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn34966(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a1;A	D,72a;B	32(G),H;A	76a,M;A(M)(H*1),M;A	60a,N;T$-172,N;A	M,(H)(N*1);A	D,I;A	68a,F;B	G,D;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn34968(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a1;J	D,D;X	a0;B	32(G),H;U	a3;a0:B	G,D;A	72a,I;B D,(c);A I,8a;O ·gcasmFwdFn34967(SB)
B	m+0(FP),F
K	40(F),$0;R	a1;A	60a,D;A	D,80(F)
Y
a1:
Y
a2:B	32(G),H;a3:
A	l0+8(FP),F
E	8(F),M;A	60a,I;T$-64,I;T$12,F;A(M)(H*1),H;A	H,56a;B	G,D;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn35514(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a1;A	D,64a;A	D,I
A	l1+12(FP),F
B	G,D;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn35532(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a1;B	32(G),N;A	72a,F;E	32(F),S;A(S)(N*1),S;E	28(F),P;k	P,N;AK(N),H;A	H,N;s$5,N;T$24,F;J	H,H;AJ	S,N;A	D,I;V	M,M;A	N,H;B	G,D;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn35560(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a1;A	56a,I;A	D,F;B	G,D;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn35440(SB)
B	m+0(FP),D
K	40(D),$0;R	a1;A	64a,I;B D,(c);A I,8a;O ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a1;A	72a,I;A	68a,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn34968(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a1;J	D,D;R	a2;U	a0

TEXT ·Fn33093(SB),$112-24
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(D),F;A	80(D),I;A	I,88a;E-176(I),G;A	G,92a;A	G,80(D);E-4(I),H;A$0,(F)(H*1);E-12(I),H;A$4294967295,M;B	M,(F)(H*1);E-16(I),H;A$25842244,(F)(H*1);E-76(I),H;AG$2,(F)(H*1);E-80(I),H;A$26254004,(F)(H*1);E-144(I),H;AG$2,(F)(H*1);E-152(I),H;A$2,(F)(H*1);E-168(I),H;A	H,100a;B$0,(F)(H*1);E-160(I),H;B$0,(F)(H*1);E-148(I),H;A$26254004,(F)(H*1);A	G,G;A$25842148,(F)(G*1);T$-148,I;B D,(c);A I,8a;O ·gcasmFwdFn35503(SB)
B	m+0(FP),D
K	40(D),$0;R	a0;B	32(D),G;A	88a,M;E-80(M),S;A	S,96a;E-16(M),H
A	l2+16(FP),P
C	P,W;Ah	X0,X0;CVTSL2SD	P,X0;A	100a,P;B	W,(G)(P*1)
A	l1+12(FP),I
A	92a,F;A	S,M
A	l3+20(FP),N
B D,(c);A I,8a;A F,12a;w X0,16a;A M,24a;A H,28a;A N,32a;O ·gcasmFwdFn33091(SB);C 40a,D
B	m+0(FP),G
K	40(G),$0;R	a0
A	l0+8(FP),I
A	D,F;B	G,D;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn35514(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a0;A	92a,I;B D,(c);A I,8a;O ·gcasmFwdFn32044(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a0;A	96a,I;B D,(c);A I,8a;O ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;X	a1;a0:
Y
a1:A	88a,D;A	D,80(F)
Y

TEXT ·Fn33316(SB),$72-20
L
B m+0(FP),D
C l0+8(FP),I
A	80(D),F;A	96(D),G;A	F,H;r	G,F;K	F,$65536;AN	a0;O Hp13(SB);U	a7;a0:
B	D,m+0(FP)
A	I,l0+8(FP)
E-32(H),F;A	F,80(D);A$88,I;B D,(c);A I,8a;O ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a1;J	D,D;X	a4;A	D,56a;A	80(F),G;A	G,52a;T$-16,G;A	G,80(F);A	D,I;B	F,D
A	l0+8(FP),F
B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn32918(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a1;B	32(G),H;A	D,M;A$25880088,(H)(M*1)
A	l0+8(FP),M
E	68(M),N;A(N)(H*1),I;A	I,N;A(N)(H*1),N;T$12,N;k	N,H;C(H),H;B	64(G),N;j	N,H;y	a6;B	56(G),N;AA$4,H;B(N)(H*1),S;B	8(N)(H*1),H;B	Ty8(SB),N;j	S,N;R	a5;A	D,60a;B(H),F;B	G,D;B	H,G;n$-24;O	F;n$24
B	m+0(FP),F
K	40(F),$0;R	a1;B	32(F),G;A	60a,H;E	84(H),M;v$0,(G)(M*1);E	80(H),M;A$0,(G)(M*1);T$68,H;A	D,(G)(H*1)
A	l0+8(FP),H
T$72,H;A(H)(G*1),I;B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn33309(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a1;B	32(F),G;A	60a,H;T$72,H;A	D,(G)(H*1)
A	l0+8(FP),H
T$76,H;A(H)(G*1),I;B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn33309(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a1;B	32(F),G;A	60a,I;E	76(I),H;A	D,(G)(H*1)
A	l0+8(FP),H
T$84,H;Q(G)(H*1),H;J	H,H;X	a3;A	52a,H;E-4(H),M;A$0,(G)(M*1);E-4(H),G;B	F,D;A	G,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn33310(SB)
B	m+0(FP),G
K	40(G),$0;X	a2;a1:V	D,D
A D,r0+16(FP)
Y
a2:B	G,F;a3:A	52a,G;A	G,80(F);A	56a,D;a4:T$32,80(F)
A D,r0+16(FP)
Y
a5:B	S,D;B	N,I;B	Ty1(SB),F;O	Tsig(SB);a6:O	Tbnd(SB);a7:U	a7

TEXT ·Fn33521(SB),$88-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(D),G;A	80(D),H;E-80(H),N;A	N,80(D);E	320(I),S;E-68(H),P;E-72(H),W;A(G)(S*1),S;A	S,68a;AG$2,(G)(P*1);A$26254004,(G)(W*1);B	·_consts+2200(SB),P;g(P)(G*1),P;J	P,P;X	a0;A$25882146,P;V	W,W;U	a5;a0:V	P,P;a1:
B	D,m+0(FP)
A	H,72a;E-4(H),M;A	P,(G)(M*1);E-8(H),M;A$25882144,(G)(M*1);B(G)(M*1),M;A	N,S;B	M,(G)(S*1);E-72(H),I;A	I,76a;A	N,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn35561(SB)
B	m+0(FP),D
K	40(D),$0;R	a2
A	l0+8(FP),F
T$92,F;A	68a,M;T$352,M
A	l1+12(FP),I
A	76a,H
A	l2+16(FP),N
B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn33517(SB)
B	m+0(FP),D
K	40(D),$0;R	a2;A	76a,I;B D,(c);A I,8a;O ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;X	a3;a2:
Y
a3:A	72a,D;A	D,80(F)
Y
a4:T$2,P;a5:t	W;A	P,Z;g(G)(Z*1),Z;J	Z,Z;R	a4;A	W,P;U	a1

TEXT ·Fn33547(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;E	4(I),H;A(G)(H*1),H;A	I,M;A(G)(M*1),M;E	8(M),N;A(G)(N*1),N;E	4(M),S;k	G,S;AK(S),S;A	S,P;s$5,S;J	P,P;AJ	N,S;K	H,S;AH	a0;A$65535,Z;U	a3;a0:E	16(M),N;A(N)(G*1),N;AE$1,P;AD	a1;E	6(M),W;U	a2;a1:A	N,W;a2:E(W)(H*2),W;A	W,W;g(W)(G*1),W;A	W,Z;l$64512,W;K	W,$55296;R	a3;E	8(I),W;A(G)(W*1),W;E	1(H),d;K	W,d;AO	a4;a3:A	Z,H;l$63488,Z;K	Z,$55296;R	a9;A$-1,H;U	a9;a4:K	H,S;AH	a5;A$65535,P;U	a8;a5:AE$1,P;AD	a6;E	6(M),N;a6:E(N)(H*2),M;A	M,M;g(M)(G*1),M;A	M,P;l$63488,M;K	M,$55296;R	a8;AE$10,P;AH	a7;K	S,d;X	a8;E(N)(H*2),H;E	2(H),H;A	H,H;g(H)(G*1),H;A	H,M;l$64512,H;K	H,$56320;R	a8;z$10,P;E(M)(P*1),H;E-56613888(H),H;U	a9;a7:J	H,H;AR	a8;E(N)(H*2),H;E-2(H),H;A	H,H;g(H)(G*1),H;A	H,M;l$64512,H;K	H,$55296;R	a8;z$10,M;E(P)(M*1),M;E-56613888(M),M;A	M,P;a8:A	P,H;a9:K	F,H;AY	DIB;Q	DIB,M;X	ba;T$12,I;Q(I)(G*1),I;AE$0,I;AD	ba;K	H,$55295;AT	aa;A	H,I;s$4,H;l$268435454,H;B	·_consts+2216(SB),M;T	M,H;g(H)(G*1),H;A	I,M;l$31,I;E(I)(H*4),I;A	M,N;U	ag;aa:K	H,$65535;AT	ad;K	H,$56320;AD	ab;A$640,D;U	ac;ab:V	D,D;ac:A	H,M;s$4,H;l$268435454,H;T	D,H;B	·_consts+2216(SB),N;T	N,H;g(H)(G*1),H;A	M,N;l$31,M;E(M)(H*4),I;U	ag;ad:K	H,$1114111;y	ae;A	H,N;A$3596,I;U	ag;ae:K	H,$919551;y	af;A	H,N;A$13540,I;U	ag;af:A	H,M;s$10,H;l$4194302,H;B	·_consts+2208(SB),N;T	N,H;g(H)(G*1),H;A	M,N;s$4,M;l$126,M;E(M)(H*2),H;B	·_consts+2216(SB),M;T	M,H;g(H)(G*1),H;A	N,M;l$31,N;E(N)(H*4),I;A	M,N;ag:B	·_consts+2216(SB),H;E(H)(I*2),I;A	I,I;g(I)(G*1),I;AE$3,I;AH	ah;AE$1,I;AD	ar;AK	I,I;AV$7,I;T	N,I;A	I,N;U	ar;ah:A	I,M;s$3,I;l$8190,I;B	·_consts+2224(SB),S;T	I,S;k	G,S;AK(S),S;J	S,S;AN	aj;K	N,$73;R	ai;A$305,N;U	ar;ai:K	N,$304;X	aq;aj:AE$9,S;AH	ar;l$2,M;J$16,S;A$0,P;u	M,P;J	P,P;R	an;AE$1,S;AH	ak;AE$0,S;AD	ar;V	D,D;U	al;ak:A$1,D;al:C	D,M;A	F,D;B	M,F;A$-1,N;z	F,N;C	N,M;NOTQ	M;l	S,M;g	M,M;B	·_consts+2232(SB),N;T	N,M;Q(M)(G*1),M;AE$8,S;AH	am;E(I)(M*2),M;E	26021906(M),M;A	M,M;g(M)(G*1),I;A	D,F;A	I,N;U	ar;am:E(I)(M*4),N;E	26021906(N),N;A	N,N;g(N)(G*1),N;E(I)(M*4),I;E	26021908(I),I;A	I,I;g(I)(G*1),I;z$16,N;AM	N,I;A	D,F;A	I,N;U	ar;an:A	S,M;l$15,S;B	·_consts+2232(SB),P;T	P,S;Q(S)(G*1),S;AE$8,M;AH	ao;E(I)(S*2),I;E	26021906(I),I;A	I,I;g(I)(G*1),I;U	ap;ao:E(I)(S*4),P;E	26021906(P),P;A	P,P;g(P)(G*1),P;E(I)(S*4),S;E	26021908(S),S;A	S,S;g(S)(G*1),I;z$16,P;AM	P,I;ap:A	I,S;Aq	I;J$1024,M;u	I,S;T	S,N;U	ar;aq:A$105,N;ar:K	F,$55295;AT	as;A	F,I;s$4,F;l$268435454,F;E(H)(F*1),M;g(M)(G*1),M;A	I,S;l$31,I;E(I)(M*4),I;A	S,P;U	ay;as:K	F,$65535;AT	av;K	F,$56320;AD	at;A$640,D;U	au;at:V	D,D;au:A	F,M;s$4,F;l$268435454,F;E(D)(F*1),S;T	H,S;g(S)(G*1),S;A	M,P;l$31,M;E(M)(S*4),I;U	ay;av:K	F,$1114111;y	aw;A	F,P;A$3596,I;U	ay;aw:K	F,$919551;y	ax;A	F,P;A$13540,I;U	ay;ax:A	F,M;s$10,F;l$4194302,F;B	·_consts+2208(SB),S;T	F,S;g(S)(G*1),S;A	M,P;s$4,M;l$126,M;E(M)(S*2),M;T	H,M;g(M)(G*1),M;A	P,S;l$31,P;E(P)(M*4),I;A	S,P;ay:E(H)(I*2),I;A	I,I;g(I)(G*1),I;AE$3,I;AH	az;AE$1,I;AD	b9;AK	I,F;AV$7,F;T	P,F;A	F,P;U	b9;az:A	I,H;s$3,I;l$8190,I;B	·_consts+2224(SB),M;T	I,M;k	G,M;AK(M),M;J	M,M;AN	b1;K	P,$73;R	b0;A$305,P;U	b9;b0:K	P,$304;X	b8;b1:AE$9,M;AH	b9;l$2,H;J$16,M;A$0,S;u	H,S;J	S,S;R	b5;AE$1,M;AH	b2;AE$0,M;AD	b9;V	D,D;U	b3;b2:A$1,D;b3:C	D,F;A$-1,H;z	F,H;C	H,H;NOTQ	H;l	M,H;g	H,H;B	·_consts+2232(SB),S;T	S,H;Q(H)(G*1),H;AE$8,M;AH	b4;E(I)(H*2),I;E	26021906(I),I;A	I,I;g(I)(G*1),F;A	F,P;U	b9;b4:E(I)(H*4),M;E	26021906(M),M;A	M,M;g(M)(G*1),F;E(I)(H*4),I;E	26021908(I),I;A	I,I;g(I)(G*1),G;z$16,F;AM	G,F;A	F,P;U	b9;b5:A	M,F;l$15,M;B	·_consts+2232(SB),H;T	M,H;Q(H)(G*1),H;AE$8,F;AH	b6;E(I)(H*2),I;E	26021906(I),I;A	I,I;g(I)(G*1),G;U	b7;b6:E(I)(H*4),M;E	26021906(M),M;A	M,M;g(M)(G*1),M;E(I)(H*4),I;E	26021908(I),I;A	I,I;g(I)(G*1),G;z$16,M;AM	M,G;b7:A	G,I;Aq	G;J$1024,F;u	G,I;T	I,P;U	b9;b8:A$105,P;b9:K	P,N;AY	CL;Q	CL,M;ba:A	M,D
A D,r0+16(FP)
Y

TEXT ·Fn33559(SB),$144-8
L
B m+0(FP),D
B	32(D),G;A	80(D),I;A	I,80a;E-304(I),S;A	S,80(D);E-4(I),S;A	S,100a;A$0,(G)(S*1);T$-300,I;A$9107734,F;V	M,M;A	M,H;A	H,N;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn34401(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;R	a9;A	D,84a;A	80a,I;E-264(I),H;E-4(I),M;A	M,96a;A	H,I;A	D,F;B	G,D;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn32112(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a9;A	D,92a;B	32(G),F;A	D,H;A$25884908,(F)(H*1);B	G,D;A	84a,I;B D,(c);A I,8a;O ·gcasmFwdFn34397(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a9;B	32(D),F;A	100a,G;A(G)(F*1),F;J	F,F;AO	a8;A	80(D),I;A	I,76a;T$-16,I;A	I,88a;A	I,80(D);B D,(c);A I,8a;O ·gcasmFwdFn37732(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;B	G,128a;A	88a,H;A	H,H;B(H)(G*1),H;B	H,112a;A	76a,H;E-8(H),M;B(M)(G*1),D;A	H,80(F);A$1000,I;B D,(c);B I,8a;O Hp268(SB);B 16a,D;B	112a,F;At$1000,F,F;A	96a,H;A	H,G;B	128a,M;A(G)(M*1),N;k	D,F;J	N,N;AO	a6;Ah	X0,X0;Ag	F,X0;w	·gcf64_43846a3eddf8cd80(SB),X1;AQ	X1,X0;y	a1;A	92a,I;E	140(I),N;Q(M)(N*1),N;AE$4,N;AD	a0;w	·gcf64_43846a3eddf8cd80(SB),X0;U	a5;a0:A$1,(M)(G*1);U	a7;a1:w	·gcf64_c384763b62073280(SB),X1;AQ	X0,X1;y	a3;A	92a,I;E	140(I),N;Q(M)(N*1),N;AE$4,N;AD	a2;w	·gcf64_c384763b62073280(SB),X0;U	a5;a2:A$1,(M)(G*1);U	a7;a3:w	X0,104a;B	G,120a
B	m+0(FP),D
B D,(c);w X0,8a;O ·gcasmFwdFn34592(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;J	D,D;X	a4;B	120a,N;A$1,(G)(N*1);A	92a,I;A	96a,H;U	a7;a4:A	92a,I;E	140(I),H;Q(H)(G*1),N;B	G,M;w	104a,X0;a5:B	M,128a;E	128(I),G;w	X0,(M)(G*1);l$240,N;AM$9,N;E	140(I),G;v	R8B,(M)(G*1);T$4,I
B	m+0(FP),D
V	F,F;A$120,M;B D,(c);A I,8a;A F,12a;A M,16a;O Hp20(SB);A	92a,I;E	124(I),G;B	128a,H;v$2,(H)(G*1);A	96a,H;U	a7;a6:A	92a,I;a7:
B	m+0(FP),D
A$1,F;A$-80,M;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn31703(SB)
B	m+0(FP),D
K	40(D),$0;R	a9;A	92a,I;A	96a,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn31681(SB);w 16a,X0
B	m+0(FP),D
K	40(D),$0;R	a9;B	32(D),G;k	·_consts+2240(SB),G;w	X0,(G);A	92a,I;A$1,F;A	96a,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn31686(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a9;B	32(G),F;k	·_consts+2248(SB),F;A	D,(F);B	G,D;a8:A	92a,I;B D,(c);A I,8a;O ·gcasmFwdFn31667(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;X	aa;a9:
Y
aa:A	80a,D;A	D,80(F)
Y

TEXT ·Fn33569(SB),$112-20
L
B m+0(FP),D
C l0+8(FP),I
A	80(D),F;A	F,72a;E-80(F),G;A	G,100a;A	G,80(D);E-4(F),G;E-8(F),M;E-12(F),H;E-16(F),N;A	G,F;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn33570(SB);C 32a,D;J	D,D;R	a0;V	D,D;U	a4;a0:
B	m+0(FP),D
B	32(D),G;A	72a,S;E-76(S),P;AG$2,(G)(P*1);A	100a,N;A	N,P;A$26254004,(G)(P*1);E-8(S),P;A(P)(G*1),I;A	I,92a;E-12(S),P;A(P)(G*1),F;A	F,88a;E-16(S),P;A(P)(G*1),M;A	M,84a;T$-4,S;A(S)(G*1),H;A	H,80a;A	H,G;s$31,G;A	G,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn33571(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;R	a2;A	D,76a;B	G,D;A$136,I;B D,(c);A I,8a;O ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a2;A	D,96a;J	D,D;X	a1;A	92a,G;AZ$60,G,G;A	88a,H;T	H,G;AZ$60,G,G;A	84a,H;T	H,G;A	80a,H;An	G,H;AZ$1000,H,G;A	D,I;A	76a,M;B	F,D;A	G,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn33420(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;R	a2;B	D,F;a1:B	F,D;A	76a,I;B D,(c);A I,8a;O ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;X	a3;a2:V	D,D
A D,r0+16(FP)
Y
a3:A	96a,D;a4:A	72a,F
B	m+0(FP),G
A	F,80(G)
A D,r0+16(FP)
Y

TEXT ·Fn33590(SB),$88-20
L
B m+0(FP),D
C l0+8(FP),I
AI	AL,(D);A$124,I;B D,(c);A I,8a;O ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a1;J	D,D;X	a5;B	32(F),G;E	104(D),H;A$32,(G)(H*1);E	8(D),H;AG$2,(G)(H*1);E	100(D),H;E	68(D),M;A	M,(G)(H*1);E	4(D),H;A$26254004,(G)(H*1);A	D,H;E	108(D),M;B$0,(G)(M*1);E	116(D),N;B$0,(G)(N*1);A$25885296,(G)(H*1)
A	l0+8(FP),H
E	112(H),S;A(G)(S*1),P;J	P,P;R	a0;E	112(D),F;A$0,(G)(F*1);E	108(H),F;A(F)(G*1),F;A	F,(G)(M*1);E	116(H),F;B(G)(F*1),F;B	F,(G)(N*1);U	a5;a0:A	D,52a;A	M,68a;A	N,64a;A	S,60a;T$116,H;A	H,56a;A(H)(G*1),I;z$2,I;B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;X	a2;a1:V	D,D
A D,r0+16(FP)
Y
a2:B	32(F),G;A	52a,H;E	112(H),N;A	D,(G)(N*1);J	D,D;X	a4;A	56a,N;A(N)(G*1),M;A	64a,N;A	M,(G)(N*1);z$2,M;J	M,M;X	a3;A	D,48a;B	G,72a;A	60a,H;A(H)(G*1),G;A	D,I;B	F,D;A	G,F;B D,(c);A I,8a;A F,12a;A M,16a;O Hp12(SB);A	48a,D;B	72a,G;A	52a,H;a3:A	68a,F;A	D,(G)(F*1)
A	l0+8(FP),F
T$120,F;A(F)(G*1),F;E	120(H),I;A	F,(G)(I*1);A	H,D
A D,r0+16(FP)
Y
a4:A	68a,F;A$0,(G)(F*1);A	64a,F;B$0,(G)(F*1);A	H,D
A D,r0+16(FP)
Y
a5:
A D,r0+16(FP)
Y

TEXT ·Fn3361(SB),$80-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),F;A	80(D),G;A	G,56a;E-32(G),H;A	H,64a;A	H,80(D);T$-8,G;A	G,68a;A$0,(F)(G*1);V	I,I;B D,(c);A I,8a;O ·gcasmFwdFn3096(SB)
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),G
A	l0+8(FP),N
E	28(N),S;A(S)(G*1),I;E	24(N),S;Q(S)(G*1),S;B	·_consts+256(SB),P;A(P)(G*1),P;A	56a,W;E-28(W),Z;A	P,(G)(Z*1);A	64a,H;A	H,P;E-8(W),Z;A	Z,(G)(P*1);E-24(W),P;AF	W;A	W,(G)(P*1);E	16(N),G;K	S,$8;A$0,F;Ac	G,F;A$9140414,M;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn11539(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a2;K	D,$-1;R	a0;B	G,D;A	56a,F;U	a4;a0:B	32(G),F;A	68a,H;A(F)(H*1),H;A(H)(F*1),I;A	I,60a;T$-16,I;B	G,D;B D,(c);A I,8a;O ·gcasmFwdFn3096(SB)
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),G;A	60a,H;T$-8,H;A	H,H;A(H)(G*1),H;J	H,H;X	a1;A	56a,F;E-1(F),I;k	G,I;AB(I),I;T$140,H;Q(H)(G*1),M;l$239,M
A	l1+12(FP),N
T$8,N;J	I,I;A$0,I;A$16,S;u	S,I;AM	I,M;v	DIB,(G)(H*1);A$3,(G)(N*1);U	a4;a1:V	I,I;A$8684739,F;A	I,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;X	a3;a2:
Y
a3:B	G,D;A	56a,F;a4:A	F,80(D)
Y

TEXT ·Fn33881(SB),$56-12
L
B m+0(FP),D
C l0+8(FP),I
AI	AL,(D);J	I,I;X	a6
B	D,m+0(FP)
A	I,l0+8(FP)
B	32(D),F;E	20(I),G;A(G)(F*1),G;E	24(I),H;K	G,H;X	a0;J	G,G;X	a0;A	G,I;B D,(c);A I,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;B	32(D),F
A	l0+8(FP),I
a0:E	1052(I),G;A(G)(F*1),G;J	G,G;X	a1;E	1056(I),H;K	G,H;X	a1;A	G,I;B D,(c);A I,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;B	32(D),F
A	l0+8(FP),I
a1:E	3124(I),G;A(G)(F*1),G;J	G,G;X	a2;A	G,I;B D,(c);A I,8a;O ·gcasmFwdFn33872(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a5;A	D,I;B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn33742(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;B	32(D),F
A	l0+8(FP),I
a2:E	3120(I),G;A(G)(F*1),I;B D,(c);A I,8a;O ·gcasmFwdFn33874(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;B	32(D),F
A	l0+8(FP),G
T$3128,G;A(G)(F*1),I;B D,(c);A I,8a;O ·gcasmFwdFn33874(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;B	32(D),F
A	l0+8(FP),G
E	3132(G),H;Q(F)(H*1),H;J	H,H;X	a3;E	3112(G),H;A(H)(F*1),I;J	I,I;X	a3;B D,(c);A I,8a;O ·gcasmFwdFn32794(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;B	32(D),F
A	l0+8(FP),G
a3:A	G,H;A(H)(F*1),M;E	12(M),N;A(N)(F*1),I;J	I,I;X	a4;B	H,40a;B D,(c);A I,8a;O ·gcasmFwdFn32794(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;B	32(D),F;B	40a,G;A(G)(F*1),M;a4:A	M,I;B D,(c);A I,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),D
K	40(D),$0;R	a5
A	l0+8(FP),I
B D,(c);A I,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),F
K	40(F),$0;X	a6;a5:
Y
a6:
Y

TEXT ·Fn34238(SB),$0-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(D),G;A	I,I;A	F,F;A(F)(G*1),F;A(I)(G*1),I;J	F,F;AS	a0;E(F)(I*1),H;A	H,H;Q(H)(G*1),H;t	F;U	a1;a0:A	I,N;r	F,I;A	I,I;Q(I)(G*1),H;A	F,I;NOTL	I;T	N,I;A	I,I;Q(I)(G*1),I;AF	F;z$8,I;Aq	F;AM	I,H;A	N,I;a1:A	M,M;A(M)(G*1),M;J	M,M;AS	a2;E(M)(I*1),N;A	N,N;Q(N)(G*1),N;t	M;U	a3;a2:A	I,S;r	M,I;A	I,I;Q(I)(G*1),N;A	M,I;NOTL	I;T	S,I;A	I,I;Q(I)(G*1),I;AF	M;z$8,I;Aq	M;AM	I,N;A	S,I;a3:A	H,D;r	N,D;J	D,D;As	H,N;J	N,N;X	a4;T	I,F;T	M,I;U	a7;a4:V	F,F;a5:J	F,F;u	F,D
A D,r0+24(FP)
Y
a6:AF	N;t	F;t	I;a7:A	F,H;Q(H)(G*1),H;A	I,M;Q(M)(G*1),M;K	M,H;R	a8;K	N,$1;R	a6;V	F,F;U	a5;a8:r	M,H;A	H,F;U	a5

TEXT ·Fn34244(SB),$0-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
AI	AL,(D);E	1(F),G;K	M,G;AR	a0;B	32(D),N;E	8(I),S;A(N)(S*1),S;T$12,I;A(I)(N*1),I;E(I)(F*8),F;A	F,F;A(F)(N*1),F;A	F,P;AV$31,F;V	F,P;A(S)(N*1),S;r	F,P;V	D,D;U	a3;a0:V	D,D;a1:t	D
A D,r0+24(FP)
Y
a2:A	Z,P;A	G,D;A	F,G;a3:E(S)(P*1),F;E(F)(H*1),F;E	1(F),F;A	F,F;Q(F)(N*1),F;E(I)(G*8),P;U	a5;a4:T$8,P;a5:A	P,W;A(W)(N*1),W;A	W,Z;AV$31,W;V	W,Z;r	W,Z;E(Z)(S*1),W;E(W)(H*1),W;E	1(W),W;A	W,W;Q(W)(N*1),W;K	W,F;R	a6;t	G;K	M,G;AO	a4;U	a1;a6:E	1(G),F;E	1(D),G;K	M,F;AO	a2;A	G,D;U	a1

TEXT ·Fn34287(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
AI	AL,(D);J	I,I;X	a1;J	F,F;X	a0;B	32(D),G;A	F,H;A	I,M;Q(M)(G*1),M;Q(H)(G*1),H;J	M,M;X	a2;t	I;t	F;U	a5;a0:A$1,D
A D,r0+16(FP)
Y
a1:J	F,F;A$0,D;A$-1,F;u	F,D
A D,r0+16(FP)
Y
a2:Q	SIB,F;J	F,F;A$0,F;A$-1,G;u	G,F;a3:A	F,D
A D,r0+16(FP)
Y
a4:t	I;t	F;a5:Q	SIB,N;J	N,N;X	a7;E-65(M),N;Q	R8B,N;E-65(H),S;Q	R9B,S;A	M,P;AM$32,M;A	H,W;AM$32,H;K	N,$26;Aj	M,P;Q	R10B,M;K	S,$26;Aj	H,W;Q	R11B,H;r	H,M;J	M,M;R	a6;A	F,H;A	I,M;Q(M)(G*1),M;Q(H)(G*1),H;J	M,M;R	a4;U	a2;a6:A	M,F;U	a3;a7:A$1,D
A D,r0+16(FP)
Y

TEXT ·Fn34370(SB),$56-20
L
B m+0(FP),D
C l0+8(FP),I
A	80(D),H;A	96(D),M;A	H,N;r	M,H;K	H,$65536;AN	a0;O Hp13(SB);U	a6;a0:
B	D,m+0(FP)
A	I,l0+8(FP)
B	32(D),H;E-32(N),M;A	M,80(D);A	I,M;A$25896752,(H)(M*1);E	332(I),M;A(M)(H*1),M;J	M,M;X	a1;A	M,N;A(H)(N*1),N;T$4,N;k	N,H;C(H),H;B	64(D),N;j	N,H;y	a5;B	56(D),N;AA$4,H;B(N)(H*1),S;B	8(N)(H*1),G;B	Ty2(SB),H;j	S,H;R	a4;B(G),F;A	M,I;n$-24;O	F;n$24
B	m+0(FP),D
K	40(D),$0;R	a2
A	l0+8(FP),I
a1:T$528,I;B D,(c);A I,8a;O ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a2
A	l0+8(FP),I
T$464,I;B D,(c);A I,8a;O ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a2
A	l0+8(FP),I
T$400,I;B D,(c);A I,8a;O ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a2
A	l0+8(FP),I
T$336,I;B D,(c);A I,8a;O ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a2
A	l0+8(FP),I
T$260,I;B D,(c);A I,8a;O ·gcasmFwdFn34827(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a2
A	l0+8(FP),I
T$192,I;B D,(c);A I,8a;O ·gcasmFwdFn34827(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a2
A	l0+8(FP),I
T$124,I;B D,(c);A I,8a;O ·gcasmFwdFn34827(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a2
A	l0+8(FP),I
T$88,I;B D,(c);A I,8a;O ·gcasmFwdFn34397(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a2
A	l0+8(FP),I
T$48,I;B D,(c);A I,8a;O ·gcasmFwdFn34397(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a2
A	l0+8(FP),I
T$4,I;B D,(c);A I,8a;O ·gcasmFwdFn34397(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;X	a3;a2:V	D,D
A D,r0+16(FP)
Y
a3:T$32,80(F)
A	l0+8(FP),D
A D,r0+16(FP)
Y
a4:B	S,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a5:O	Tbnd(SB);a6:U	a6

TEXT ·Fn34405(SB),$48-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
AI	AL,(D);K	F,I;X	a3
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
T$4,I;A	I,36a;B D,(c);A I,8a;O ·gcasmFwdFn34395(SB)
B	m+0(FP),F
K	40(F),$0;R	a4;B	32(F),F;A	36a,G;A	G,G;v$0,(F)(G*1)
A	l1+12(FP),I
E	4(I),H;A	H,H;Q(F)(H*1),M;J	M,M;X	a2;K	M,$1;X	a1;K	M,$2;X	a0;O Hp13(SB);U	a5;a0:
A	l0+8(FP),D
E	4(D),G;v$2,(F)(G*1);E	28(I),G;A(F)(G*1),G;E	28(D),H;A	G,(F)(H*1);E	4(I),G;v$0,(F)(G*1);E	13(I),G;A(F)(G*1),G;E	13(D),H;A	G,(F)(H*1);E	5(I),G;B(F)(G*1),G;E	5(D),H;B	G,(F)(H*1);E	21(I),G;g(F)(G*1),G;E	21(D),H;AG	G,(F)(H*1);E	17(I),G;A(F)(G*1),G;E	17(D),H;A	G,(F)(H*1);E	23(I),G;A(F)(G*1),G;E	23(D),I;A	G,(F)(I*1)
A D,r0+16(FP)
Y
a1:E	28(I),M;B(F)(M*1),M
A	l0+8(FP),D
E	28(D),N;B	M,(F)(N*1);E	20(I),M;B(F)(M*1),M;E	20(D),N;B	M,(F)(N*1);T$12,I;B(F)(I*1),I;E	12(D),M;B	I,(F)(M*1);B(F)(H*1),I;B	I,(F)(G*1);A	D,I;U	a3;a2:
A	l0+8(FP),I
a3:A	I,D
A D,r0+16(FP)
Y
a4:V	D,D
A D,r0+16(FP)
Y
a5:U	a5

TEXT ·Fn34429(SB),$96-20
L
B m+0(FP),D
C l0+8(FP),I
AI	AL,(D);A$120,I;B D,(c);A I,8a;O ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a1;J	D,D;X	a5;A	D,68a;B	32(F),G
A	l0+8(FP),H
E	116(H),M;E	108(H),N;T$112,H;A(H)(G*1),H;E	104(D),S;E	8(D),P;E	100(D),W;E	68(D),Z;E	4(D),d;E	116(D),q;E	112(D),I;E	108(D),F;A	D,D;A(M)(G*1),M;A(N)(G*1),N;A$32,(G)(S*1);AG$2,(G)(P*1);A	Z,(G)(W*1);A$26254004,(G)(d*1);A$0,(G)(q*1);A	H,(G)(I*1);A$0,(G)(F*1);A$25897764,(G)(D*1);J	H,H;AO	a0;A	68a,D;U	a5;a0:A	M,52a;A	N,56a;A	H,64a;A	q,76a;A	F,72a
B	m+0(FP),D
V	I,I;B D,(c);A I,8a;O ·gcasmFwdFn33742(SB)
B	m+0(FP),D
K	40(D),$0;R	a1;A	64a,I;t	I;B D,(c);A I,8a;O ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;X	a2;a1:V	D,D
A D,r0+16(FP)
Y
a2:B	32(F),G;A	72a,H;A	D,(G)(H*1);J	D,D;R	a3;A	68a,D;U	a5;a3:B	G,80a;A	56a,G;J	G,G;A$9844351,H;u	G,H;A	H,60a;A	D,I;A	64a,M;B	F,D;A	H,F;B D,(c);A I,8a;A F,12a;A M,16a;O Hp12(SB);B	80a,G;A	72a,H;A(H)(G*1),N;A	64a,S;T	S,N;A	N,N;v$0,(G)(N*1);A(H)(G*1),H;J	H,H;R	a4;A	68a,D;U	a5;a4:A	52a,F;A	60a,I;r	I,F;T	H,F;A	76a,I;A	F,(G)(I*1);A	68a,D;a5:
A D,r0+16(FP)
Y

TEXT ·Fn34517(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;T$4,I;A	F,H;l$-1024,F;A(I)(G*1),I;K	F,$55296;X	a8;E	32(I),M;A(M)(G*1),M;E	4(M),N;A(N)(G*1),N;K	H,$65535;AT	a0;A	M,F;A	H,M;s$5,H;l$134217726,H;T(G)(F*1),H;A	H,F;g(F)(G*1),F;l$63,M;T	M,F;U	a7;a0:K	H,$1114111;AT	a6;E	16(M),S;A(G)(S*1),S;K	S,H;AO	a1;E	12(M),F;A(G)(F*1),F;T$-2,F;U	a7;a1:A	M,S;T$22,M;Q(G)(M*1),M;A(G)(S*1),S;J	M,M;X	a2;A$128,D;U	a3;a2:A$2040,D;a3:A	H,M;s$14,H;E(S)(H*2),H;T	D,H;A	H,H;g(H)(G*1),H;A	M,P;s$8,M;l$62,M;T	S,M;E(M)(H*2),H;A	H,H;k	G,H;AK(H),H;J	H,H;AS	a4;g	H,F;A	P,H;s$3,P;l$62,P;E(P)(S*1),M;E(M)(F*2),F;A	F,F;g(F)(G*1),F;U	a5;a4:A	P,M;s$4,P;l$31,P;l$32767,H;E(S)(H*2),H;s$2,P;l$6,P;A	M,S;s$3,M;A	M,W;l$48,M;T	M,H;T	P,H;A	H,M;g(M)(G*1),F;l$14,W;E(W)(H*1),H;E	2(H),H;A	H,H;g(H)(G*1),H;E	2(W),M;C	M,M;A	F,D;B	M,F;z	F,D;l$196608,D;AM	H,D;A	S,H;A	D,F;a5:l$15,H;T	H,F;U	a7;a6:E	12(M),H;A(G)(H*1),F;AF	F;a7:E(N)(F*2),F;A	F,F;g(F)(G*1),F;U	a9;a8:A$1,F;a9:g	F,F;E	10(I),H;g(H)(G*1),H;T$30,I;g(I)(G*1),G;K	F,$65024;AY	BL;Q	BL,D;K	H,F;SETHI	BL;Q	BL,I;AM	I,D;K	F,$64513;Ar	BL;Q	BL,I;K	G,F;SETLS	CL;Q	CL,F;l	F,I;AM	I,D
A D,r0+16(FP)
Y

TEXT ·Fn34533(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;T$4,I;A	F,H;l$-1024,F;A(I)(G*1),I;K	F,$55296;X	a8;E	32(I),M;A(M)(G*1),M;E	4(M),N;A(N)(G*1),N;K	H,$65535;AT	a0;A	M,F;A	H,M;s$5,H;l$134217726,H;T(G)(F*1),H;A	H,F;g(F)(G*1),F;l$63,M;T	M,F;U	a7;a0:K	H,$1114111;AT	a6;E	16(M),S;A(G)(S*1),S;K	S,H;AO	a1;E	12(M),F;A(G)(F*1),F;T$-2,F;U	a7;a1:A	M,S;T$22,M;Q(G)(M*1),M;A(G)(S*1),S;J	M,M;X	a2;A$128,D;U	a3;a2:A$2040,D;a3:A	H,M;s$14,H;E(S)(H*2),H;T	D,H;A	H,H;g(H)(G*1),H;A	M,P;s$8,M;l$62,M;T	S,M;E(M)(H*2),H;A	H,H;k	G,H;AK(H),H;J	H,H;AS	a4;g	H,F;A	P,H;s$3,P;l$62,P;E(P)(S*1),M;E(M)(F*2),F;A	F,F;g(F)(G*1),F;U	a5;a4:A	P,M;s$4,P;l$31,P;l$32767,H;E(S)(H*2),H;A	M,S;s$3,M;A	M,W;l$48,M;T	M,H;s$2,P;l$6,P;T	P,H;A	H,M;g(M)(G*1),F;l$14,W;E(W)(H*1),H;E	2(H),H;A	H,H;g(H)(G*1),H;E	2(W),M;C	M,M;A	F,D;B	M,F;z	F,D;l$196608,D;AM	H,D;A	S,H;A	D,F;a5:l$15,H;T	H,F;U	a7;a6:E	12(M),H;A(G)(H*1),F;AF	F;a7:E(N)(F*2),F;A	F,F;g(F)(G*1),F;U	a9;a8:A$1,F;a9:g	F,F;E	26(I),H;g(H)(G*1),H;T$14,I;g(I)(G*1),G;K	H,F;A$0,D;A$2,I;BA	I,D;K	G,F;A$1,G;Al	G,D;K	F,$65025;Al	G,D
A D,r0+16(FP)
Y

TEXT ·Fn34583(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
AI	AL,(D);J	F,F;AR	a0;B	32(D),G;E	1(F),H;A	I,D;U	a2;a0:A	I,D
A D,r0+16(FP)
Y
a1:T$2,I;a2:A	I,M;g(G)(M*1),M;K	M,$255;AT	a3;B	·_consts+2256(SB),N;T	N,M;Q(M)(G*1),M;l$1,M;U	a5;a3:K	M,$8206;AH	a6;K	M,$12336;AT	a4;E-8192(M),N;s$5,N;B	·_consts+2264(SB),S;T	S,N;Q(N)(G*1),N;B	·_consts+2272(SB),S;E(S)(N*4),N;A	N,N;A(G)(N*1),N;C	M,S;A	F,M;B	S,F;s	F,N;l$1,N;A	M,F;A	N,M;U	a5;a4:E	706(M),N;g	N,N;K	N,$264;AT	a6;E	443(M),N;g	N,N;K	N,$65275;Ar	R8B;Q	R8B,M;a5:J	M,M;R	a0;a6:AF	H;K	H,$1;AO	a1;E(D)(F*2),I;U	a0

TEXT ·Fn34663(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(D),G;A	96(D),H;A	G,N;r	H,G;K	G,$65536;AN	a0;O Hp13(SB);U	a8;a0:B	32(D),G;E-16(N),H;A	H,80(D);A	M,H;A(G)(H*1),H;J	H,H;AO	a2
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	N,68a;E	240(I),F;A(F)(G*1),F;E	536(F),H;AG$0,(G)(H*1);E	24(F),H;A$0,(G)(H*1);E	20(F),H;A$0,(G)(H*1);E	16(F),H;A$0,(G)(H*1);T$8,F;B$0,(G)(F*1);E	244(I),F;A(F)(G*1),I;E	28(I),F;B$0,(G)(F*1);E	24(I),F;A$-1,(G)(F*1);E	36(I),F;B$0,(G)(F*1);T$4,I;B D,(c);A I,8a;O ·gcasmFwdFn24989(SB)
A	l0+8(FP),I
T$112,I
B	m+0(FP),D
A	l1+12(FP),F
A	l2+16(FP),M
B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn35799(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),H;A	68a,M;E-4(M),N;A$25985740,(H)(N*1)
A	l0+8(FP),I
E	264(I),S;E	272(I),P;B$0,(H)(P*1);E-4(M),P;A	P,P;A(P)(H*1),P;E	284(I),W;A	P,(H)(W*1);E	280(I),P;A$0,(H)(P*1);E	268(I),P;A$0,(H)(P*1);A(N)(H*1),N;E-8(M),P;A	N,(H)(P*1);E	260(I),N;A(N)(H*1),P;K	P,S;X	a1;J	P,P;X	a1;A	P,W;A(W)(H*1),W;T$4,W;k	W,H;C(H),H;B	64(D),W;j	W,H;y	a7;B	56(D),W;AA$4,H;B(H)(W*1),Z;B	8(H)(W*1),G;B	Ty2(SB),H;j	Z,H;R	a6;A	S,60a;A	N,64a;B(G),F;A	P,I;n$-32;O	F;n$32
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),H
A	l0+8(FP),I
A	68a,M;A	64a,N;A	60a,S;a1:A	S,(H)(N*1);A	I,N;A(H)(N*1),N;T$40,N;k	N,H;C(H),H;B	64(D),N;j	N,H;y	a5;B	56(D),N;AA$4,H;B(H)(N*1),S;B	8(H)(N*1),G;B	Ty8(SB),H;j	S,H;R	a4;B(G),F;n$-32;O	F;n$32
B	m+0(FP),F
K	40(F),$0;R	a3;B	F,D;A	68a,N;a2:A	N,80(D)
Y
a3:
Y
a4:B	S,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a5:O	Tbnd(SB);a6:B	Z,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a7:O	Tbnd(SB);a8:U	a8

TEXT ·Fn34672(SB),$56-20
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),F;E	240(I),G;A(G)(F*1),G;E	20(G),H;A(H)(F*1),M;E	12(G),N;A(F)(N*1),N;K	N,M;X	a0;t	M;l$127,M;A	M,(F)(H*1);E	4(G),H;A(H)(F*1),H;E(G)(M*4),N;E	24(N),N;A	N,N;A(N)(F*1),N;E	232(H),S;A	N,(F)(S*1);E(G)(M*2),M;E	536(M),M;A	M,M;g(M)(F*1),M;T$236,H;A	M,(F)(H*1);T$16,G;A	N,(F)(G*1);U	a1;a0:
B	D,m+0(FP)
A	I,l0+8(FP)
A	G,40a;A	H,44a;A	G,I;B D,(c);A I,8a;O ·gcasmFwdFn34694(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a4;B	32(F),F;A	40a,G;E	4(G),I;A(I)(F*1),I;V$1,D;E	288(I),H;v	AL,(F)(H*1);E	16(G),H;A(H)(F*1),H;E	232(I),M;A	H,(F)(M*1);A	44a,H;A(H)(F*1),H;E(G)(H*2),G;E	536(G),G;A	G,G;g(G)(F*1),G;T$236,I;A	G,(F)(I*1)
A	l0+8(FP),I
a1:E	288(I),G;Q(F)(G*1),G;J	G,G;X	a2;A$-1,F;U	a3;a2:E	232(I),G;A(G)(F*1),F;a3:A	F,D
A D,r0+16(FP)
Y
a4:V	D,D
A D,r0+16(FP)
Y

TEXT ·Fn34811(SB),$56-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(D),G;A	96(D),H;A	G,N;r	H,G;K	G,$65536;AN	a0;O Hp13(SB);U	ae;a0:B	32(D),G;E-32(N),H;A	H,80(D);A	M,H;A(H)(G*1),M;J	M,M;AO	a2;J	F,F;R	a1;A$1,(G)(H*1);U	a2;a1:
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A$28250484,I;B D,(c);A I,8a;O ·gcasmFwdFn35368(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),G
A	l0+8(FP),H
T$4,H;A(H)(G*1),I;J	I,I;X	a4;E	4(I),M;A(G)(M*1),M;J	M,M;AR	a4
A	l1+12(FP),N
V	F,F;U	a6;a2:T$32,80(D)
Y
a3:
Y
a4:k	·_consts+2280(SB),G;A(G),I;B D,(c);A I,8a;O ·gcasmFwdFn37808(SB)
B	m+0(FP),D
U	a2;a5:A	S,F;a6:J	F,F;AN	a7;V	S,S;U	a9;a7:K	F,M;AS	a8;V	S,S;U	a9;a8:E	12(I),S;A(S)(G*1),S;E(S)(F*4),S;A	S,S;A(S)(G*1),S;a9:K	N,S;X	aa;E	1(F),S;K	M,S;R	a5;U	a4;aa:A	H,44a;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn35884(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),H;A	44a,M;A(M)(H*1),I;E	4(I),N;A(H)(N*1),N;J	N,N;X	ab;B	H,G;U	a4;ab:A	I,N;A(N)(H*1),N;T$4,N;k	N,H;C(H),H;B	64(D),N;j	N,H;y	ad;B	56(D),N;AA$4,H;B(N)(H*1),S;B	8(N)(H*1),G;B	Ty2(SB),H;j	S,H;R	ac;B(G),F;n$-16;O	F;n$16
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),G;A	44a,F;A$0,(G)(F*1);U	a4;ac:B	S,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);ad:O	Tbnd(SB);ae:U	ae

TEXT ·Fn34905(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),F;K	I,$55295;AT	a0;A	I,G;s$4,I;l$268435454,I;B	·_consts+2216(SB),H;T	H,I;g(I)(F*1),I;l$31,G;E(G)(I*4),G;U	a6;a0:K	I,$65535;AT	a3;K	I,$56320;AD	a1;A$640,D;U	a2;a1:V	D,D;a2:A	I,G;s$4,I;l$268435454,I;T	D,I;B	·_consts+2216(SB),H;T	H,I;g(I)(F*1),I;l$31,G;E(G)(I*4),G;U	a6;a3:K	I,$1114111;y	a4;A$3596,G;U	a6;a4:K	I,$919551;y	a5;A$13540,G;U	a6;a5:A	I,G;s$10,I;l$4194302,I;B	·_consts+2208(SB),H;T	H,I;g(I)(F*1),I;A	G,H;s$4,G;l$126,G;E(G)(I*2),G;B	·_consts+2216(SB),I;T	I,G;g(G)(F*1),G;l$31,H;E(H)(G*4),G;a6:B	·_consts+2216(SB),I;E(I)(G*2),G;A	G,G;g(G)(F*1),D;l$3,D
A D,r0+16(FP)
Y

TEXT ·Fn34906(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),F;K	I,$55295;AT	a0;A	I,G;s$4,I;l$268435454,I;B	·_consts+2216(SB),H;T	H,I;g(I)(F*1),I;l$31,G;E(G)(I*4),G;U	a6;a0:K	I,$65535;AT	a3;K	I,$56320;AD	a1;A$640,D;U	a2;a1:V	D,D;a2:A	I,G;s$4,I;l$268435454,I;T	D,I;B	·_consts+2216(SB),H;T	H,I;g(I)(F*1),I;l$31,G;E(G)(I*4),G;U	a6;a3:K	I,$1114111;y	a4;A$3596,G;U	a6;a4:K	I,$919551;y	a5;A$13540,G;U	a6;a5:A	I,G;s$10,I;l$4194302,I;B	·_consts+2208(SB),H;T	H,I;g(I)(F*1),I;A	G,H;s$4,G;l$126,G;E(G)(I*2),G;B	·_consts+2216(SB),I;T	I,G;g(G)(F*1),G;l$31,H;E(H)(G*4),G;a6:B	·_consts+2216(SB),I;E(I)(G*2),G;A	G,G;g(G)(F*1),D;l$7,D
A D,r0+16(FP)
Y

TEXT ·Fn34926(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),F;K	I,$55295;AT	a0;A	I,G;s$4,I;l$268435454,I;B	·_consts+2288(SB),H;T	H,I;g(I)(F*1),I;l$31,G;E(G)(I*4),G;U	a5;a0:K	I,$65535;AT	a3;K	I,$56320;AD	a1;A$640,D;U	a2;a1:V	D,D;a2:A	I,G;s$4,I;l$268435454,I;T	D,I;B	·_consts+2288(SB),H;T	H,I;g(I)(F*1),I;l$31,G;E(G)(I*4),G;U	a5;a3:K	I,$1114111;y	a4;A$6052,G;U	a5;a4:A	I,G;s$10,I;l$4194302,I;B	·_consts+2296(SB),H;T	H,I;g(I)(F*1),I;A	G,H;s$4,G;l$126,G;E(G)(I*2),G;B	·_consts+2288(SB),I;T	I,G;g(G)(F*1),G;l$31,H;E(H)(G*4),G;a5:B	·_consts+2288(SB),I;E(I)(G*2),G;A	G,G;g(F)(G*1),G;B	·_consts+2304(SB),I;E(I)(G*4),G;A	G,G;A(F)(G*1),D;l$1,D
A D,r0+16(FP)
Y

TEXT ·Fn34927(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),F;K	I,$55295;AT	a0;A	I,G;s$4,I;l$268435454,I;B	·_consts+2312(SB),H;T	H,I;g(I)(F*1),I;l$31,G;E(G)(I*4),G;U	a5;a0:K	I,$65535;AT	a3;K	I,$56320;AD	a1;A$640,D;U	a2;a1:V	D,D;a2:A	I,G;s$4,I;l$268435454,I;T	D,I;B	·_consts+2312(SB),H;T	H,I;g(I)(F*1),I;l$31,G;E(G)(I*4),G;U	a5;a3:K	I,$1114111;y	a4;A$4756,G;U	a5;a4:A	I,G;s$10,I;l$4194302,I;B	·_consts+2320(SB),H;T	H,I;g(I)(F*1),I;A	G,H;s$4,G;l$126,G;E(G)(I*2),G;B	·_consts+2312(SB),I;T	I,G;g(G)(F*1),G;l$31,H;E(H)(G*4),G;a5:B	·_consts+2312(SB),I;E(I)(G*2),G;A	G,G;g(G)(F*1),F;K	F,$704;AH	a6;A$-1,F;U	a7;a6:s$6,F;AF	F;a7:A	F,D
A D,r0+16(FP)
Y

TEXT ·Fn34961(SB),$80-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(D),G;A	80(D),N;E-64(N),S;A	S,80(D);E	72(I),P;A(P)(G*1),P;E(P)(F*8),P;A	P,P;A(P)(G*1),P;E	16(I),W;A(W)(G*1),Z;E	12(I),d;Ad(G)(d*1),q;AK(q),q;A	q,F;s$5,q;J	F,F;AJ	Z,q;K	P,q;AD	a1;E	24(I),Z;A(Z)(G*1),Z;AE$1,F;AD	a0;E	14(I),Z;a0:E(Z)(P*2),Z;A	Z,Z;g(Z)(G*1),Z;U	a2;a1:A$65535,Z;a2:
A	I,l0+8(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
t	P;E-80(N),q;A	q,80(D);A(W)(G*1),W;g(G)(d*1),d;AK	d,q;A	q,F;s$5,q;J	F,F;AJ	W,q;K	q,P;A	q,W;Aa	P,q;J	P,P;A$0,P;Af	q,P;J$17,d;R	a4;r	P,W;K	Z,W;AJ	Z,W;AE$1,F;AD	a3;E	14(I),Z;U	a5;a3:E	24(I),Z;A(Z)(G*1),Z;J	Z,Z;R	a5;a4:E	14(I),Z;A$-2,W;a5:
B	D,m+0(FP)
A	N,56a;A	S,60a;E-68(N),d;A	d,68a;E(Z)(P*2),P;A	P,(G)(d*1);E-68(N),M;A	S,I;V	F,F;A	W,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn35510(SB);C 24a,D
B	m+0(FP),D
B	32(D),G;A	68a,N;A(N)(G*1),N;A	56a,S;E-72(S),P;A	N,(G)(P*1);A	60a,N;A	N,80(D);E-60(S),P;g(P)(G*1),P;J$17,P;X	a6;V	G,G;U	a8;a6:AE$1,P;AD	a7;E-58(S),G;U	a8;a7:E-48(S),H;A(H)(G*1),G;a8:
A	l2+16(FP),H
E(G)(H*2),F
A	l0+8(FP),I
A	l3+20(FP),M
B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn34958(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a9;A	D,64a;B	G,D;A	60a,I;B D,(c);A I,8a;O ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;X	aa;a9:V	D,D
A D,r0+24(FP)
Y
aa:A	56a,G;A	G,80(F);A	64a,D
A D,r0+24(FP)
Y

TEXT ·Fn35190(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	I,H;T$22,I;Q(G)(I*1),I;A(G)(H*1),H;J	I,I;X	a0;A$128,D;U	a1;a0:A$2040,D;a1:A	F,I;AV$14,F;E(H)(F*2),M;T	D,M;A	M,M;g(M)(G*1),M;A	I,N;s$8,I;l$62,I;T	H,I;E(I)(M*2),I;A	I,I;k	G,I;AK(I),I;J	I,I;AS	a2;g	I,F;A	N,I;s$3,N;l$62,N;T	N,H;E(H)(F*2),F;A	F,F;g(F)(G*1),F;U	a3;a2:A	N,M;s$4,N;l$31,N;l$32767,I;E(H)(I*2),I;s$2,N;l$6,N;A	M,H;s$3,M;A	M,S;l$48,M;T	M,I;T	N,I;A	I,M;g(M)(G*1),F;l$14,S;E(S)(I*1),I;E	2(I),I;A	I,I;g(I)(G*1),G;E	2(S),I;C	I,I;A	F,D;B	I,F;z	F,D;l$196608,D;AM	G,D;A	H,I;A	D,F;a3:l$15,I;E(I)(F*1),D
A D,r0+16(FP)
Y

TEXT ·Fn35370(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),F;A	80(D),G;A	G,36a;E-16(G),H;A	H,80(D);B	·_consts+2328(SB),H;A(H)(F*1),H;K	H,$-1;X	a0;E-12(G),H;A$22867,(F)(H*1);E-4(G),H;E-12(G),M;A	M,(F)(H*1);E-4(G),I;B D,(c);A I,8a;O ·gcasmFwdFn35360(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),F;A	36a,G;a0:E-8(G),H;A	H,60a;v$1,(F)(H*1);B	·_consts+2336(SB),H;A(H)(F*1),I;T$-12,G;A	G,56a;A	I,(F)(G*1);B D,(c);A I,8a;O ·gcasmFwdFn35364(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),G
A	l0+8(FP),H
A	H,H;A(H)(G*1),M;J	M,M;X	a2;K	M,$1;X	a1;V	F,F;U	a4;a1:B	H,64a;U	ad;a2:A$1,(G)(H*1);A$1,F;U	a4;a3:V	D,D
A D,r0+16(FP)
Y
a4:A	60a,I;Q(G)(I*1),I;K	I,$1;R	ac;A	56a,I;A(G)(I*1),I;A	I,H;A(G)(H*1),H;A	H,M;l$128,H;J$15,M;R	a5;V	N,N;V	S,S;U	aa;a5:B	·_consts+2352(SB),N;A(N)(G*1),N;K	N,$28255056;X	a6;A	I,48a;A	M,52a;A	H,40a;A	F,44a;B D,(c);O ·gcasmFwdFn37797(SB)
B	m+0(FP),F
B	32(F),G;B	F,D;A	44a,F;A	48a,I;A	40a,H;A	52a,M;a6:B	·_consts+2360(SB),N;E	4(I),S;A(S)(G*1),S;A(N)(G*1),N;A	S,P;l$1073741823,S;K	N,S;R	ac;A	M,N;l$3,M;K	M,$1;R	a7;E	20(I),M;A(M)(G*1),S;J	S,S;R	ab;a7:J	H,H;X	a8;B	·_consts+2368(SB),M;E	16(I),S;A	S,(G)(M*1);a8:E(P)(P*1),M;A	N,S;z$29,N;l	N,M;AV$31,M;E	12(I),N;A(N)(G*1),N;E	16(I),P;A(P)(G*1),P;A	N,W;A	P,(G)(W*1);l$2147483647,M;K	P,$28255128;R	a9;A	M,N;A	S,M;A$28255056,S;U	aa;a9:T$-4,P;A	P,P;A	N,(G)(P*1);A	M,N;A	S,M;A$28255056,S;aa:T$4,I;A	I,I;A	N,(G)(I*1);J$15,M;X	ac;J	H,H;X	ac;E	80(S),I;A$0,(G)(I*1);U	ac;ab:E-1(S),I;A	I,(G)(M*1);ac:A	36a,G;A	G,80(D);A	F,D
A D,r0+16(FP)
Y
ad:k	·_consts+2344(SB),G;A(G),I;A	36a,F;T$-12,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn35363(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),G;B	64a,H;A(H)(G*1),M;K	M,$1;X	ad;V	F,F;U	a4

TEXT ·Fn35373(SB),$96-20
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),F;A	I,G;A(G)(F*1),H;J	H,H;AO	a9;B	·_consts+2376(SB),H;A(H)(F*1),H;K	H,$2;X	a0
B	D,m+0(FP)
A	I,l0+8(FP)
B	G,80a;A$28251680,I;B D,(c);A I,8a;O ·Fn35370(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a7;J	D,D;R	a1;B	32(F),F;B	80a,G;a0:B	·_consts+2384(SB),I;A(F)(I*1),I;J	I,I;AR	a9;A	I,(F)(G*1);U	a9;a1:B	F,D;V	I,I;A$26253396,F;A$26253400,M;A$22869,H;A	I,N
A	l0+8(FP),S
B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;A S,28a;O ·gcasmFwdFn35224(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;R	a7;B	32(G),H;B	·_consts+2392(SB),M;A	D,(H)(M*1);B	80a,M;A(M)(H*1),N;J	N,N;AR	a2;B	·_consts+2392(SB),N;A$0,(H)(N*1);U	a6;a2:J	D,D;R	a3;V	D,D;U	a5;a3:E	4(D),N;A(N)(H*1),I;J	I,I;R	a4;V	D,D;U	a5;a4:A	I,76a;B	G,D;B D,(c);A I,8a;O ·gcasmFwdFn35210(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;A	76a,G;T	D,G;B	80a,M;A	G,D;B	F,G;a5:k	·_consts+2400(SB),H;A	D,(H);a6:B	G,D;A$18,I;A$22870,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn34999(SB)
B	m+0(FP),D
K	40(D),$0;R	a7;B	32(D),F;B	80a,G;A(G)(F*1),G;B	·_consts+2384(SB),H;A	G,(F)(H*1);A$28251680,I;B D,(c);A I,8a;O ·gcasmFwdFn35371(SB)
B	m+0(FP),F
K	40(F),$0;X	a8;a7:V	D,D
A D,r0+16(FP)
Y
a8:B	32(F),F;B	80a,G;a9:A(F)(G*1),F;J	F,F;SETLE	CL;Q	CL,D
A D,r0+16(FP)
Y

TEXT ·Fn35517(SB),$80-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(D),G;E	4(I),P;AG$2,(G)(P*1);A	I,P;A$26254004,(G)(P*1);E	4(F),P;k	G,P;AK(P),P;J	M,M;AN	a0;E	8(F),W;A(G)(W*1),W;A	P,Z;s$5,P;J	Z,Z;AJ	W,P;A	P,W;AV$31,P;l	W,P;A	W,q;U	a1;a0:E	8(F),W;A(G)(W*1),W;A	P,Z;s$5,Z;J	P,P;AJ	W,Z;K	M,Z;A	Z,W;AJ	M,Z;A	W,d;r	Z,W;K	Z,d;A	d,q;AJ	Z,d;J	q,q;A$0,S;Af	d,S;A	P,Z;A	S,P;a1:
B	D,m+0(FP)
A	I,l0+8(FP)
E	16(F),d;A(d)(G*1),H;E	6(F),G;r	P,q;J$2,Z;u	G,H;K	W,q;AJ	W,q;J	W,W;A$0,S;Af	q,S;V	F,F;A	F,M;A	P,N;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;A S,28a;O ·gcasmFwdFn35518(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;X	a2;V	D,D
A D,r0+24(FP)
Y
a2:
A	l0+8(FP),D
A D,r0+24(FP)
Y

TEXT ·Fn35529(SB),$64-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;E	4(I),H;Q(G)(H*1),N;AE$2,N;AD	a0;E	16(I),N;A(N)(G*1),S;T$-4,S;A	S,S;A(S)(G*1),P;E-1(P),W;A	W,(G)(S*1);K	P,$1;R	a0
B	D,m+0(FP)
A	F,l1+12(FP)
A	H,52a;A(N)(G*1),I;T$-4,I;B D,(c);A I,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;B	32(D),G
A	l1+12(FP),F
A	l0+8(FP),I
A	52a,H;a0:E	4(F),N;g(G)(N*1),S;AG	S,(G)(H*1);AK	S,H;AE$1,S;AD	a1;K	F,I;X	a3;AV$5,H;E(H)(H*1),M;J	M,M;X	a3;T$6,I;T$6,F;B D,(c);A I,8a;A F,12a;A M,16a;O Hp12(SB)
A	l0+8(FP),D
A D,r0+16(FP)
Y
a1:E	16(F),M;A(G)(M*1),M;E	16(I),S;A	M,(G)(S*1);E	12(F),M;A(G)(M*1),S;E	12(I),P;A	S,(G)(P*1);J	H,H;AN	a2;T$8,F;A(G)(F*1),F;E	8(I),H;A	F,(G)(H*1);a2:AG$1,(G)(N*1);B$0,(G)(M*1);a3:A	I,D
A D,r0+16(FP)
Y
a4:V	D,D
A D,r0+16(FP)
Y

TEXT ·Fn35545(SB),$64-24
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(D),G;A	80(D),N;E-16(N),S;A	S,80(D);E	8(F),S;A(S)(G*1),S;E	4(F),P;g(G)(P*1),P;AK	P,W;A	W,Z;s$5,W;J	Z,Z;AJ	S,W;K	M,W;A	W,S;AJ	M,W;J	M,M;A$0,M;Af	W,M;J$17,P;R	a1;r	M,S;K	H,S;AJ	H,S;J	H,H;A$0,H;Af	S,H;AE$1,Z;AD	a0;T$6,F;U	a2;a0:E	16(F),S;A(S)(G*1),S;J	S,S;X	a1;A	S,F;U	a2;a1:E	6(F),S;A	S,F;A$-2,H;a2:E-4(N),S;E(F)(M*2),F;A	F,(G)(S*1);E	4(I),F;AG$8,(G)(F*1);A	I,M;A$26254004,(G)(M*1);E-4(N),M;A	M,M;A(M)(G*1),M;J	M,M;R	a3;AG$2,(G)(F*1);U	aa;a3:K	H,$-1;AS	a4;AY	R10B;Q	R10B,P;AE$0,P;AD	a5;a4:AG$1,(G)(F*1);E	12(I),F;B$0,(G)(F*1);U	aa;a5:K	H,$-1;X	a6;A$8,P;U	a7;a6:
B	D,m+0(FP)
A	I,l0+8(FP)
A	N,40a;A	S,52a;A	F,48a;A	M,44a;A	M,I;B D,(c);A I,8a;O ·gcasmFwdFn35766(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;A	48a,H;g(G)(H*1),M
A	l0+8(FP),I
A	40a,N;A	52a,S;A	M,P;A	44a,M;A	D,W;B	F,D;A	H,F;A	W,H;a7:K	H,$1023;AO	a8;l$31,P;A	H,W;z$5,H;AM	H,P;U	a9;a8:E	8(I),W;A	H,(G)(W*1);AM$-32,P;A	H,W;a9:E	16(I),H;A	M,(G)(H*1);AG	P,(G)(F*1);E	12(I),F;A	W,(G)(F*1);aa:A(G)(S*1),F;E-8(N),I;A	F,(G)(I*1);A	N,80(D)
Y

TEXT ·Fn35549(SB),$72-36
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),N
C l5+28(FP),S
AI	AL,(D);J	H,H;R	a0;A$-1,D;U	a6;a0:J	M,M;AN	a1;A$-1,D;U	a6;a1:J	F,F;R	a2;A$-1,D;U	a6;a2:B	32(D),G;E	4(I),P;k	G,P;AK(P),P;AE$0,P;AD	a3;A$-1,D;U	a6;a3:J	H,H;AN	a4;E(F)(M*2),W;A	W,W;g(G)(W*1),W;J	W,W;R	a4;A$-1,D;U	a6;a4:E	16(I),W;A(W)(G*1),W;E	8(I),Z;A(Z)(G*1),G;A	P,Z;s$5,P;E(F)(M*2),M;E	6(I),d;J$2,Z;u	d,W;A	W,60a;J	Z,Z;AJ	G,P;K	N,P;A	P,G;AJ	N,P;J	N,N;A$0,F;Af	P,F;r	F,G;E(W)(F*2),I;K	S,G;AJ	S,G;J	S,S;A$0,F;Af	G,F;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn35764(SB);C 24a,D;J	D,D;X	a5;A	60a,F;r	F,D;AV$1,D;U	a6;a5:A$-1,D;a6:
A D,r0+32(FP)
Y

TEXT ·Fn35721(SB),$88-36
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),N
B	32(D),G;A	80(D),S;E-16(S),P;A	P,80(D);A	N,P;A(P)(G*1),W;J	W,W;AR	a0;V	G,G;U	ab;a0:J	F,F;AN	a1;A$1,(G)(P*1);A$-1,G;U	ab;a1:
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
B	G,72a;A	S,56a;B	P,64a;E	16(I),F;A(F)(G*1),D;A$2,I;A D,(c);A I,4a;O Hp38(SB);C 8a,D
A	l1+12(FP),F
K	D,F;AR	a2
A	l0+8(FP),G
T$8,G;B	72a,I;A(G)(I*1),H;E(H)(F*8),H;A	H,H;A(H)(I*1),H
A	l2+16(FP),M
A	M,M;A	H,(I)(M*1);A(G)(I*1),G;E(G)(F*8),F;E	4(F),F;A	F,F;A(F)(I*1),F
A	l3+20(FP),G
A	G,G;AF	F;A	F,(I)(G*1)
B	m+0(FP),D
A	56a,S;V	G,G;U	ab;a2:
A	l0+8(FP),G
T$44,G;B	72a,N;A(G)(N*1),G;r	D,F;J	G,G;R	a3;V	S,S;U	a4;a3:E	4(G),S;A(N)(S*1),S;a4:K	S,F;AR	aa;J	F,F;AN	a5;V	G,G;U	a7;a5:E	4(G),S;A(N)(S*1),S;K	S,F;AO	a6;V	G,G;U	a7;a6:T$12,G;A(G)(N*1),G;E(G)(F*4),G;A	G,G;A(G)(N*1),G;a7:A	56a,S;E-4(S),P;A$0,(N)(P*1);E	8(G),W;A(W)(N*1),W;T$4,G;k	N,G;AK(G),M;A	M,G;s$5,G;B	64a,Z;A(Z)(N*1),d;J	M,M;AJ	W,G;J	d,d;AO	a9;AE$0,M;AD	a8;A$1,(N)(Z*1);U	a9;a8:A	P,60a;T$-4,S;A	S,S;A(S)(N*1),I
B	m+0(FP),D
V	F,F;A	G,M
A	l4+24(FP),H
B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn35780(SB);C 24a,D
B	m+0(FP),G
B	32(G),N;A	56a,S;A	60a,P;A	D,G;a9:A(N)(P*1),F;E-8(S),I;A	F,(N)(I*1)
B	m+0(FP),D
U	ab;aa:B	64a,F;A$8,(N)(F*1)
B	m+0(FP),D
A	56a,S;A$-1,G;ab:A	S,80(D);A	G,D
A D,r0+32(FP)
Y

TEXT ·Fn35802(SB),$80-36
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B l2+16(FP),M
C l3+24(FP),H
B	32(D),G;A	H,N;A(N)(G*1),S;J	S,S;AR	a0;V	D,D;U	a2;a0:Ad-2147483648(M),S;B$-2147483649,P;j	P,S;AT	a4;AW	M,M;A$26275056,S;A	F,P;Ac	S,F;J	P,P;u	P,F;J	F,F;X	a4
B	D,m+0(FP)
B	M,l2+16(FP)
B	N,64a;A	F,60a;A$480,F;A	H,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn35800(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a3;B	32(G),F;B	64a,G;A(G)(F*1),G;J	G,G;AO	a2;E	60(D),G;A	60a,I;A	I,(F)(G*1);E	52(D),G;A$26275060,(F)(G*1);E	92(D),G
B	l2+16(FP),I
A	I,(F)(G*1);E	88(D),H;A	I,(F)(H*1);AW	I,I;AN	a1;A$0,(F)(G*1);E	8(D),G;AM$2,(F)(G*1);a1:E	56(D),G;A(F)(G*1),G;E	64(D),I;A	G,(F)(I*1);E	68(D),I;T$240,G;A	G,(F)(I*1);a2:
A D,r0+32(FP)
Y
a3:V	D,D
A D,r0+32(FP)
Y
a4:A$1,(G)(N*1);V	D,D
A D,r0+32(FP)
Y

TEXT ·Fn35842(SB),$104-24
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
A	80(D),N;E-64(N),S;B	32(D),P;A	S,80(D);J	F,F;X	a0;E-60(N),W;AG$2,(P)(W*1);A	S,W;A$26254004,(P)(W*1);A	F,W;A(W)(P*1),W;T$12,W;k	W,P;C(P),P;B	64(D),W;j	W,P;y	a7;B	56(D),W;AA$4,P;B(W)(P*1),Z;B	8(W)(P*1),G;B	Ty10(SB),P;j	Z,P;R	a6
B	D,m+0(FP)
A	I,l0+8(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,68a;A	S,84a;B(G),H;A	F,I;A	S,F;n$-32;O	H;n$32
B	m+0(FP),H
K	40(H),$0;R	a2;B	32(H),G;E	8(D),S;A(S)(G*1),P;E	4(D),W;Ad(W)(G*1),Z;AK(Z),Z;A	Z,d;s$5,Z;J	d,d;AJ	P,Z;J	Z,Z;AR	a1;A	D,80a;A	S,92a;A	W,88a;V	F,F;V	I,I;U	a4;a0:A	N,80(D)
Y
a1:B	H,D;A	84a,I;B D,(c);A I,8a;O ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a2;B	F,D;A	68a,N;U	a0;a2:
Y
a3:A	76a,F;T$2,F;A	80a,D
B	m+0(FP),H
A	Z,W;A	q,d;A	S,I;A	P,S;a4:A	I,72a;E	16(D),P;A(P)(G*1),P;AE$1,d;AD	a5;E	6(D),P;a5:A	F,76a;E(P)(F*1),S;A	S,S;g(G)(S*1),F;B	H,D
A	l0+8(FP),I
A$1,M
A	l2+16(FP),H
A	l3+20(FP),N
B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn35840(SB)
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),G;A	72a,S;t	S;A	92a,P;A(P)(G*1),W;A	88a,Z;Ad(G)(Z*1),d;AK(d),d;A	d,q;s$5,d;J	q,q;AJ	W,d;K	d,S;AO	a3;B	D,H;U	a1;a6:B	Z,D;B	P,I;B	Ty1(SB),F;O	Tsig(SB);a7:O	Tbnd(SB);AP	D,D

TEXT ·Fn35963(SB),$64-20
L
B m+0(FP),D
C l0+8(FP),I
AI	AL,(D);J	I,I;X	a0;B	32(D),G;V	F,F;U	a2;a0:V	D,D
A D,r0+16(FP)
Y
a1:A	H,F;a2:E	4(F),H;E(F)(I*1),M;A	M,M;A(G)(M*1),M;J	M,M;R	a1;J	F,F;R	a3;V	D,D;U	a7;a3:
B	D,m+0(FP)
A	I,l0+8(FP)
A	H,I;V	F,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn36085(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	ab;J	D,D;R	a4;V	D,D;U	a7;a4:B	32(G),F
A	l0+8(FP),H
A	H,M;A(M)(F*1),M;J	M,M;X	a5;A	D,52a;V	F,F;V	I,I;U	a9;a5:V	G,G;a6:E(D)(G*4),G;A	G,G;A$0,(F)(G*1);a7:
A D,r0+16(FP)
Y
a8:T$4,H;B	F,G;A	N,M;A	H,F;A	S,I;a9:A	I,44a;A	F,48a;B	G,D;A	M,I;B D,(c);A I,8a;O ·gcasmFwdFn36095(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	ab;B	32(F),G;A	52a,I;A	48a,H;E(H)(I*1),M;A	M,M;A	D,(G)(M*1);J	D,D;X	aa
A	l0+8(FP),M
E(M)(H*1),N;E	4(N),N;A	N,N;A(N)(G*1),N;A	44a,S;t	S;J	N,N;R	a8;A	I,D;B	G,F;A	S,G;U	a6;aa:B	F,D;V	F,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn36084(SB)
B	m+0(FP),G
K	40(G),$0;R	ab;V	D,D
A D,r0+16(FP)
Y
ab:V	D,D
A D,r0+16(FP)
Y

TEXT ·Fn36047(SB),$56-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(D),N;A	96(D),S;A	N,P;r	S,N;B	32(D),S;K	N,$65536;AN	a0;O Hp13(SB);U	ad;a0:
B	D,m+0(FP)
E-32(P),N;A	N,80(D);J	I,I;X	a7;E	12(I),N;A(N)(S*1),N;J	N,N;X	a6;K	F,$7;R	a1;A	N,F;A(S)(F*1),F;A	M,G;A	F,(S)(G*1);A$1,F;U	a5;a1:K	F,$8;R	a2
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	N,F;A(S)(F*1),I;B D,(c);A I,8a;O ·gcasmFwdFn16442(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a8;J	D,D;AO	a4;B	32(F),S;B	F,D
A	l1+12(FP),F
A	l0+8(FP),I
A	l2+16(FP),M
a2:E	16(I),H;A(H)(S*1),I;J	I,I;R	a3;V	F,F;U	a5;a3:E	8(I),H;A(S)(H*1),H;T$8,H;k	S,H;C(H),H;B	64(D),N;j	N,H;y	ac;B	56(D),N;AA$4,H;B(N)(H*1),S;B	8(N)(H*1),G;B	Ty10(SB),H;j	S,H;R	ab;B(G),H;n$-24;O	H;n$24
B	m+0(FP),H
K	40(H),$0;R	a8;A	D,F;B	H,D;U	a5;a4:B	F,D;A$1,F;a5:T$32,80(D);A	F,D
A D,r0+24(FP)
Y
a6:A$9260281,I;A$9125277,F;A$1599,M;A$8785682,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn37790(SB)
B	m+0(FP),G
K	40(G),$0;R	a8;O Hp13(SB);U	aa;a7:A$9260818,I;A$9125277,F;A$1598,M;A$8785682,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn37790(SB)
B	m+0(FP),G
K	40(G),$0;R	a8;O Hp13(SB);U	a9;a8:V	D,D
A D,r0+24(FP)
Y
a9:U	a9;aa:U	aa;ab:B	S,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);ac:O	Tbnd(SB);ad:U	ad

TEXT ·Fn36103(SB),$64-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
AI	AL,(D);J	F,F;X	a3;J	I,I;X	a2;B	32(D),N;E	8(I),S;A(S)(N*1),P;J	P,P;X	a1;A	I,P;g(N)(P*1),P;K	P,$3;R	a0
A	F,l1+12(FP)
A	M,l2+16(FP)
A	S,52a;U	aa;a0:A$9560313,I;A$9130324,F;A$420,M;A$9089665,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn37790(SB)
B	m+0(FP),G
K	40(G),$0;R	a4;O Hp13(SB);U	a8;a1:A$9260832,I;A$9130324,F;A$419,M;A$9089665,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn37790(SB)
B	m+0(FP),G
K	40(G),$0;R	a4;O Hp13(SB);U	a7;a2:A$9260885,I;A$9130324,F;A$418,M;A$9089665,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn37790(SB)
B	m+0(FP),G
K	40(G),$0;R	a4;O Hp13(SB);U	a6;a3:A$9260748,I;A$9130324,F;A$417,M;A$9089665,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn37790(SB)
B	m+0(FP),G
K	40(G),$0;R	a4;O Hp13(SB);U	a5;a4:V	D,D
A D,r0+24(FP)
Y
a5:U	a5;a6:U	a6;a7:U	a7;a8:U	a8;a9:B	H,D
A	l1+12(FP),F
A	l2+16(FP),M
A	52a,S;aa:A(N)(S*1),I;E	8(I),H;A(H)(N*1),H;T$12,H;k	N,H;C(H),H;B	64(D),N;j	N,H;y	ad;B	56(D),N;AA$4,H;B(N)(H*1),P;B	8(N)(H*1),G;B	Ty10(SB),H;j	P,H;R	ac;B(G),H;n$-24;O	H;n$24
B	m+0(FP),H
K	40(H),$0;R	a4;J	D,D;AN	ab;B	32(H),N;B	·_consts+336(SB),S;A(S)(N*1),S;K	S,$27;X	a9;ab:
A D,r0+24(FP)
Y
ac:B	P,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);ad:O	Tbnd(SB);AP	D,D

TEXT ·Fn36143(SB),$104-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(D),F;A	I,G;B	G,80a;A$0,(F)(G*1);A$56,I;B D,(c);A I,8a;O ·gcasmFwdFn38022(SB);C 16a,D;A	D,68a
B	m+0(FP),F
B	32(F),G;J	D,D;X	a1;E-4(D),H;A	H,H;Q(G)(H*1),H;J$3,H;R	a0;J	D,D;U	a1;a0:B	G,88a;A	D,I;A$56,M;B	F,D;V	F,F;B D,(c);A I,8a;A F,12a;A M,16a;O Hp20(SB);A	68a,I;J	I,I;A	I,D
B	m+0(FP),F
B	88a,G;a1:X	a2;A	D,H;A$1,(G)(H*1)
A	l2+16(FP),H
J	H,H;AR	a3
A	l3+20(FP),I
U	a5;a2:A$-5,D
A D,r0+24(FP)
Y
a3:B	80a,F;A	D,(G)(F*1);V	D,D
A D,r0+24(FP)
Y
a4:AF	N;A	64a,S;T$4,S;A	I,D
B	m+0(FP),F
B	H,G;A	S,I;A	N,H;a5:A	H,60a;A	I,64a
A	l1+12(FP),N
E	12(N),S;A(G)(S*1),S;K	S,$1;AO	a7;A	I,M;E	24(N),S;k	G,S;C(S),S;B	64(F),P;A(G)(M*1),W;j	P,S;y	ab;B	56(F),P;AA$4,S;B(P)(S*1),Z;B	8(P)(S*1),G;B	Ty8(SB),S;j	Z,S;R	aa;B	M,72a;B(G),H;B	F,D;A	W,I;n$-32;O	H;n$32
B	m+0(FP),F
K	40(F),$0;R	a9;B	32(F),H;K	D,$1;R	a6;B	72a,N;A(N)(H*1),N;A	N,S;s$3,N;l$536870908,N;A	68a,I;E(N)(I*1),N;E	16(N),N;A	N,N;Ad(N)(H*1),P;C(P),P;C	S,S;B	F,D;B	S,F;A$1,W;z	F,W;C	W,S;ORQ	S,P;A	P,(H)(N*1);U	a8;a6:A	68a,D;A	64a,I;B	H,G;a7:A	I,H;A(G)(H*1),M;E	48(D),I;B	F,D;A	M,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn36144(SB);C 24a,D
B	m+0(FP),D
B	32(D),H;A	68a,I;a8:A	60a,N;K	N,$1;R	a4;A	I,D;B	H,G;U	a3;a9:V	D,D
A D,r0+24(FP)
Y
aa:B	Z,D;B	S,I;B	Ty1(SB),F;O	Tsig(SB);ab:O	Tbnd(SB);AP	D,D

TEXT ·Fn36221(SB),$104-12
L
B m+0(FP),D
C l0+8(FP),I
A	80(D),G;A	96(D),H;A	G,N;r	H,G;K	G,$65536;AS	a0
B	D,m+0(FP)
A	I,l0+8(FP)
B	32(D),G;E-32(N),H;A	H,80(D);E	16(I),H;A	H,84a;A(H)(G*1),N;J	N,N;AR	a2;V	F,F;V	M,M;U	a6;a0:O Hp13(SB);a1:AP	D,D;U	a1;a2:E	20(I),N;E	12(I),S;A(G)(S*1),M;A(G)(N*1),N;J	M,M;AR	a3;z$2,M;J	M,M;X	a3;B	G,88a;A	N,60a;A	N,I;V	F,F;B D,(c);A I,8a;A F,12a;A M,16a;O Hp20(SB)
B	m+0(FP),D
B	88a,G
A	l0+8(FP),I
A	84a,H;A	60a,N;a3:E	8(I),F;A$-1,(G)(F*1);A$0,(G)(H*1);A	I,F;B$-1,(G)(F*1);J	N,N;X	a4;A	N,I;B D,(c);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	l0+8(FP),I
a4:B D,(c);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),F
T$32,80(F)
Y
a5:T$4,F;A	S,M;a6:E	20(I),S;A(G)(S*1),S;T	F,S;A	S,S;A(G)(S*1),S;J	S,S;X	a7;A	80(D),N;A	96(D),P;A	N,W;r	P,N;K	N,$65536;AS	a8;A	F,72a;A	S,76a;A	M,56a;E-32(W),N;A	N,80(D);E	16(S),N;A	N,80a;A(G)(N*1),P;J	P,P;AR	aa;V	W,W;V	Z,Z;U	ae;a7:E	1(M),S;K	N,S;AO	a5;U	a2;a8:O Hp13(SB);a9:AP	D,D;U	a9;aa:E	20(S),P;E	12(S),W;A(G)(W*1),W;A(G)(P*1),P;J	W,W;AR	ab;z$2,W;J	W,W;X	ab;B	G,88a;A	P,64a;A	P,I;V	F,F;A	W,M;B D,(c);A I,8a;A F,12a;A M,16a;O Hp20(SB)
B	m+0(FP),D
A	72a,F;B	88a,G
A	l0+8(FP),I
A	84a,H;A	56a,M;A	80a,N;A	76a,S;A	64a,P;ab:E	8(S),W;A$-1,(G)(W*1);A$0,(G)(N*1);A	S,N;B$-1,(G)(N*1);J	P,P;X	ac;A	P,I;B D,(c);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	76a,S;ac:A	S,I;B D,(c);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;T$32,80(D);A	84a,H;A(H)(G*1),N;A	72a,F
A	l0+8(FP),I
A	56a,M;U	a7;ad:T$4,W;ae:E	20(S),d;A(G)(d*1),d;T	W,d;A	d,d;A(G)(d*1),d;J	d,d;X	af;A	W,68a;A	Z,52a;A	d,I;B D,(c);A I,8a;O ·Fn36221(SB)
B	m+0(FP),D
B	32(D),G;A	80a,F;A(F)(G*1),P;A	72a,F
A	l0+8(FP),I
A	84a,H;A	56a,M;A	80a,N;A	76a,S;A	68a,W;A	52a,Z;af:t	Z;K	P,Z;AO	ad;U	aa

TEXT ·Fn36334(SB),$80-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(D),I;E-32(I),G;r	F,M;B	32(D),H;A	G,80(D);K	M,$30;y	a0;A$-223,F;U	a9;a0:
B	D,m+0(FP)
A	I,48a;J	M,M;X	a1;B	H,64a;A	G,60a;A	M,56a;A	G,I;B D,(c);A I,8a;A F,12a;A M,16a;O Hp12(SB)
B	m+0(FP),D
A	60a,G;A	48a,I;B	64a,H;A	56a,M;a1:E(M)(I*1),N;E-32(N),N;A	N,N;v$0,(H)(N*1);E-4(M),N;K	N,$4;y	a2;V	F,F;U	a7;a2:E-30(I),N;Q(N)(H*1),N;B	·_consts+2408(SB),S;T	S,N;Q(N)(H*1),N;A	G,G;Q(G)(H*1),G;T	G,S;Q(S)(H*1),S;T	N,M;T	S,M;K	M,$55;y	a3;V	F,F;U	a7;a3:B	·_consts+2416(SB),N;E(N)(M*8),N;A	N,N;A(N)(H*1),F;A	F,N;Q(N)(H*1),N;K	N,G;X	a4;V	F,F;U	a7;a4:A	M,52a;T$-31,I;t	F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn37990(SB);C 16a,D;J	D,D;X	a5;V	F,F;U	a6;a5:A	52a,F;z$3,F;T$27953296,F;a6:
B	m+0(FP),G
B	32(G),H;B	G,D;A	48a,I;a7:J	F,F;R	a8;A$-223,F;U	a9;a8:T$4,F;A(H)(F*1),F;a9:A	I,80(D);A	F,D
A D,r0+24(FP)
Y

TEXT ·Fn36345(SB),$80-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(D),I;E-32(I),G;r	F,M;B	32(D),H;A	G,80(D);K	M,$30;y	a0;A$-223,F;U	a9;a0:
B	D,m+0(FP)
A	I,48a;J	M,M;X	a1;B	H,64a;A	G,60a;A	M,56a;A	G,I;B D,(c);A I,8a;A F,12a;A M,16a;O Hp12(SB)
B	m+0(FP),D
A	60a,G;A	48a,I;B	64a,H;A	56a,M;a1:E(M)(I*1),N;E-32(N),N;A	N,N;v$0,(H)(N*1);E-4(M),N;K	N,$4;y	a2;V	F,F;U	a7;a2:E-30(I),N;Q(N)(H*1),N;B	·_consts+2424(SB),S;T	S,N;Q(N)(H*1),N;A	G,G;Q(G)(H*1),G;T	G,S;Q(S)(H*1),S;T	N,M;T	S,M;K	M,$55;y	a3;V	F,F;U	a7;a3:B	·_consts+2432(SB),N;E(N)(M*8),N;A	N,N;A(N)(H*1),F;A	F,N;Q(N)(H*1),N;K	N,G;X	a4;V	F,F;U	a7;a4:A	M,52a;T$-31,I;t	F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn37990(SB);C 16a,D;J	D,D;X	a5;V	F,F;U	a6;a5:A	52a,F;z$3,F;T$27953840,F;a6:
B	m+0(FP),G
B	32(G),H;B	G,D;A	48a,I;a7:J	F,F;R	a8;A$-223,F;U	a9;a8:T$4,F;A(H)(F*1),F;a9:A	I,80(D);A	F,D
A D,r0+24(FP)
Y

TEXT ·Fn36405(SB),$40-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
A	80(D),H;A	96(D),M;A	H,N;r	M,H;K	H,$65536;AN	a0;O Hp13(SB);U	aa;a0:E-32(N),H;B	32(D),M;A	H,80(D);K	I,$16777216;AH	a1;A	I,H;s$24,I;A	F,N;v	BL,(M)(N*1);E	1(F),N;U	a3;a1:K	I,$65536;AD	a2;A	I,S;A	F,H;U	a4;a2:A	I,H;A	F,N;a3:A	H,S;s$16,H;A	N,P;v	SIB,(M)(P*1);E	1(N),H;a4:J$65280,S;R	a5;K	F,H;R	a5;A	F,G;U	a6;a5:A	S,N;s$8,S;A	H,P;v	R9B,(M)(P*1);t	H;A	F,G;A	N,S;A	H,F;a6:A	F,H;v	R9B,(M)(H*1);B	·_consts+2440(SB),H;k	M,H;C(H),H;B	64(D),M;r	G,F;j	M,H;y	a9;B	56(D),M;AA$4,H;B(M)(H*1),N;B	8(M)(H*1),H;B	Ty8(SB),I;j	N,I;R	a8
B	D,m+0(FP)
A	F,28a;B(H),F;A	G,I;B	H,G;O	F
B	m+0(FP),F
K	40(F),$0;X	a7;V	D,D
A D,r0+16(FP)
Y
a7:T$32,80(F);A	28a,F;t	F;K	D,F;A$-400,G;u	G,F;A	F,D
A D,r0+16(FP)
Y
a8:B	N,D;B	Ty1(SB),F;O	Tsig(SB);a9:O	Tbnd(SB);aa:AP	D,D;U	aa

TEXT ·Fn36659(SB),$96-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
AI	AL,(D);J	I,I;R	a0;A$-1,D;U	a7;a0:
B	D,m+0(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
B	32(D),G;E	260(I),H;A(H)(G*1),G;K	G,$4;X	a1;K	G,$6;R	a4;a1:
A	I,l0+8(FP)
B D,(c);A I,8a;O ·gcasmFwdFn36719(SB)
B	m+0(FP),D
K	40(D),$0;R	a5
A	l2+16(FP),G
J	G,G;AR	a6;B	32(D),H
A	l0+8(FP),I
E	816(I),M;A(M)(H*1),N;E	820(I),S;A	S,76a;r(H)(S*1),N;T$-5,N;K	G,N;AR	a9;A	M,72a;B D,(c);A I,8a;O ·gcasmFwdFn36714(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a5;J	D,D;AS	a3;B	32(F),G;A	76a,H;A(H)(G*1),M
A	l2+16(FP),N
E(N)(M*1),M;E	5(M),M;A	72a,S;A(S)(G*1),P;K	P,M;AD	a2;A	P,D;U	ah;a2:V	D,D;U	a8;a3:A$-1,D;U	a7;a4:A$8545051,F;V	M,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn36713(SB)
B	m+0(FP),G
K	40(G),$0;R	a5;A$-1,D
A D,r0+24(FP)
Y
a5:V	D,D
A D,r0+24(FP)
Y
a6:A$1,D;a7:
A D,r0+24(FP)
Y
a8:J	D,D;R	ag;B	F,D
A	l0+8(FP),I
A	H,S;B	G,H;a9:A(H)(S*1),G;A	G,52a;T$5,G;A	G,48a;A	I,F;A	G,I;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn36699(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;J	D,D;X	aa
A	l0+8(FP),F
A$-1,D;U	ab;aa:
A	l0+8(FP),F
E	812(F),M;A(M)(H*1),M;A	76a,N;T(H)(N*1),M;A	M,M;v$100,(H)(M*1);E	828(F),M;A	48a,N;A	N,(H)(M*1);E	824(F),M;A	52a,N;t	N;A	N,(H)(M*1);V	D,D;ab:J	D,D;AN	ac;A$-1,D;U	a7;ac:E	828(F),M;A	M,76a;A(M)(H*1),H
A	l2+16(FP),M
E(M)(H*1),I;B	G,D;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn36699(SB);C 16a,D;J	D,D;X	ad;A$-1,D;U	ae;ad:
B	m+0(FP),D
B	32(D),G;B	G,80a
A	l0+8(FP),H
T$812,H;A(H)(G*1),I;A	76a,H;T(G)(H*1),I
A	l1+12(FP),F
A	l2+16(FP),M
B D,(c);A I,8a;A F,12a;A M,16a;O Hp12(SB);A	76a,G
A	l2+16(FP),H
B	80a,N;T	H,(N)(G*1);V	D,D;ae:J	D,D;AN	af;A$-1,D;U	a7;af:
B	m+0(FP),D
A	l0+8(FP),I
B D,(c);A I,8a;O ·gcasmFwdFn36709(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a5;J	D,D;AN	a6;A$-1,D;U	a7;ag:
A	l0+8(FP),F
T$275,F;Q(G)(F*1),D;V$1,D;Aq	D
A D,r0+24(FP)
Y
ah:T	P,P;J	P,P;AR	ai;K	M,P;AT	ah;ai:K	M,P;AT	al;J	P,P;AR	al;A	M,64a;A	P,60a
A	l0+8(FP),H
T$812,H;A	H,68a;A(H)(G*1),I;B	F,D;A	P,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn38025(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;J	D,D;R	aj;A	72a,M;A(M)(H*1),P;B	G,F;A	64a,M
A	l2+16(FP),N
A	72a,S;B	H,G;A	P,D;A	76a,H;U	al;aj:A	72a,M;A	60a,S;A	S,(H)(M*1);A	68a,M;A	D,(H)(M*1);B	G,F
A	l2+16(FP),N
V	D,D;B	H,G;A	76a,H;U	a8;ak:A	P,D;al:E	8192(D),P;J	P,P;AR	am;K	M,P;AT	ak;am:K	M,P;AT	an;J	P,P;AR	an;A	P,56a
A	l0+8(FP),H
T$812,H;A	H,68a;A(G)(H*1),I;B	F,D;A	P,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn38025(SB);C 16a,D;J	D,D;R	ao
B	m+0(FP),F
an:
A	l0+8(FP),I
T$884,I;B	F,D;A$9742989,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn36746(SB)
B	m+0(FP),F
B	32(F),G;A	76a,H
A	l2+16(FP),N
A$-1,D;U	a8;ao:
B	m+0(FP),F
B	32(F),G;A	72a,M;A	56a,S;A	S,(G)(M*1);A	68a,M;A	D,(G)(M*1);A	76a,H
A	l2+16(FP),N
V	D,D;U	a8

TEXT ·Fn36674(SB),$64-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(D),G;E-32(G),H;B	32(D),N;A	H,80(D);J	I,I;R	a0;V	I,I;U	a3;a0:
B	D,m+0(FP)
A	G,52a;A	I,S;A(S)(N*1),S;K	F,S;Av	R10B;Q	R10B,P;J	F,F;SETGE	R11B;Q	R11B,W;J	P,W;X	a2;E	4(I),S;A(S)(N*1),S;K	M,S;Av	R10B;Q	R10B,P;J	M,M;SETGE	R11B;Q	R11B,W;J	P,W;X	a1;T$12,I;A(I)(N*1),I;E(I)(F*4),F;A	F,F;A(F)(N*1),F;E(F)(M*8),F;A	F,F;A(F)(N*1),F;K	F,$-1;A$0,I;u	F,I;U	a3;a1:A	H,P;A	M,(N)(P*1);T$-28,G;AF	S;A	S,(N)(G*1);T$100,I;A$9095395,F;A	H,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn36630(SB)
B	m+0(FP),G
K	40(G),$0;R	a4;B	G,D;A	52a,G;V	I,I;U	a3;a2:E-16(G),H;A	F,(N)(H*1);E-12(G),H;AF	S;A	S,(N)(H*1);T$100,I;E-16(G),M;A$9095359,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn36630(SB)
B	m+0(FP),G
K	40(G),$0;R	a4;B	G,D;A	52a,G;V	I,I;a3:A	G,80(D);A	I,D
A D,r0+24(FP)
Y
a4:V	D,D
A D,r0+24(FP)
Y

TEXT ·Fn36675(SB),$64-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(D),G;E-32(G),H;B	32(D),N;A	H,80(D);J	I,I;R	a0;A$1,F;U	a3;a0:
B	D,m+0(FP)
A	G,52a;A	I,S;A(S)(N*1),S;K	F,S;Av	R10B;Q	R10B,P;J	F,F;SETGE	R11B;Q	R11B,W;J	P,W;X	a2;E	4(I),S;A(S)(N*1),S;K	M,S;Av	R10B;Q	R10B,P;J	M,M;SETGE	R11B;Q	R11B,W;J	P,W;X	a1;T$12,I;A(I)(N*1),I;E(I)(F*4),F;A	F,F;A(F)(N*1),F;E(F)(M*8),F;A	F,F;A(N)(F*1),F;K	F,$-1;AY	CL;Q	CL,F;U	a3;a1:A	H,P;A	M,(N)(P*1);T$-28,G;AF	S;A	S,(N)(G*1);T$100,I;A$9095395,F;A	H,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn36630(SB)
B	m+0(FP),G
K	40(G),$0;R	a4;B	G,D;A	52a,G;A$1,F;U	a3;a2:E-16(G),H;A	F,(N)(H*1);E-12(G),H;AF	S;A	S,(N)(H*1);T$100,I;E-16(G),M;A$9095359,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn36630(SB)
B	m+0(FP),G
K	40(G),$0;R	a4;B	G,D;A	52a,G;A$1,F;a3:A	G,80(D);A	F,D
A D,r0+24(FP)
Y
a4:V	D,D
A D,r0+24(FP)
Y

TEXT ·Fn36832(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
AI	AL,(D);J	F,F;AR	a0;B	32(D),G;A	I,D;U	a2;a0:A	I,D;a1:r	D,I;A	I,D
A D,r0+16(FP)
Y
a2:A	I,H;k	G,H;AB(H),H;J	H,H;AS	a3;X	a1;A$1,H;U	a9;a3:E	95(H),M;Q	DIB,M;K	M,$63;AH	a4;K	F,$2;AD	a6;K	M,$63;a4:AD	a5;A$1,H;U	a9;a5:K	F,$2;AH	a1;A$1,H;U	a9;a6:E	127(H),M;Q	DIB,M;K	M,$31;AH	a7;T$32,H;Q	SIB,H;K	H,$28;AT	a1;a7:E	1(I),H;k	G,H;AB(H),H;K	H,$-3;AN	a8;A$2,H;U	a9;a8:T$-64,H;Q	SIB,H;K	H,$63;AD	a1;A$2,H;a9:r	H,F;T	H,I;J	F,F;AO	a2;U	a1

TEXT ·Fn36848(SB),$64-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
AI	AL,(D);J	I,I;R	a0;A$-1,D;U	ad;a0:B	32(D),G;A	I,H;A(H)(G*1),H;K	H,$2;AO	a3;J	H,H;R	a1;K	M,$16;AD	a6;A$1,D;U	ac;a1:K	H,$1;R	a2;K	M,$20;AD	a6;A$1,D;U	ac;a2:K	H,$2;R	a6;K	M,$28;AD	a6;A$1,D;U	ac;a3:K	H,$3;R	a4;K	M,$32;AD	a6;A$1,D;U	ac;a4:K	H,$4;R	a5;K	M,$48;AD	a6;A$1,D;U	ac;a5:K	H,$5;R	a6;K	M,$64;AD	a6;A$1,D;U	ac;a6:
B	D,m+0(FP)
A	I,l0+8(FP)
E	12(I),H;A(H)(G*1),I;V	M,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17994(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a9;J	D,D;AR	a7;V	D,D;U	ad;a7:B	G,D;B D,(c);O ·gcasmFwdFn17917(SB);C 8a,D
B	m+0(FP),F
K	40(F),$0;R	a9;J	D,D;R	a8;B	32(F),F;V	D,D;U	ab;a8:A	D,I;B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn17923(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;X	aa;a9:V	D,D
A D,r0+24(FP)
Y
aa:B	32(F),F;ab:
A	l0+8(FP),G
E	8(G),I;A	D,(F)(I*1);A	G,I;A$2,D;B	F,G;ac:E	4(I),F;A	D,(G)(F*1);A$-1,D;ad:
A D,r0+24(FP)
Y

TEXT ·Fn36996(SB),$40-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(D),H;A	96(D),N;A	H,S;r	N,H;K	H,$65536;AN	a0;O Hp13(SB);U	a8;a0:B	32(D),H;E-16(S),N;A	N,80(D);E-1(S),N;v$0,(H)(N*1);B	·_consts+2448(SB),P;k	P,H;C(H),H;B	64(D),P;j	P,H;y	a7;B	56(D),P;AA$4,H;B(P)(H*1),W;B	8(P)(H*1),G;B	Ty10(SB),H;j	W,H;R	a6
B	D,m+0(FP)
A	I,l0+8(FP)
A	S,28a;A	N,24a;B(G),H;O	H
B	m+0(FP),H
K	40(H),$0;R	a2;J	D,D;R	a1;B	32(H),F
A	l0+8(FP),G
A	24a,I;V	D,D;U	a5;a1:A$-1,D;U	a3;a2:V	D,D
A D,r0+24(FP)
Y
a3:A	28a,F;A	F,80(H)
A D,r0+24(FP)
Y
a4:T$4,D;a5:E(D)(G*1),M;A	M,M;Q(M)(F*1),M;Q(I)(F*1),N;AM	N,M;v	DIB,(F)(I*1);E(D)(G*1),N;E	1(N),N;A	N,N;Q(N)(F*1),N;Q	DIB,M;AM	M,N;v	R8B,(F)(I*1);E(D)(G*1),M;E	2(M),M;A	M,M;Q(M)(F*1),M;Q	R8B,N;AM	N,M;v	DIB,(F)(I*1);E(D)(G*1),N;E	3(N),N;A	N,N;Q(N)(F*1),N;Q	DIB,M;AM	M,N;v	R8B,(F)(I*1);K	D,$28;R	a4;Q	R8B,D;z$23,D;T$-8388608,D;AV$31,D;U	a3;a6:B	W,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a7:O	Tbnd(SB);a8:AP	D,D;U	a8

TEXT ·Fn37016(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	80(D),H;E-4(H),M;A	I,(G)(M*1);E-8(H),I;A	F,(G)(I*1);E-10(H),F;AG$0,(G)(F*1);V	D,D;U	a1;a0:T$2,D;a1:g(F)(G*1),H;A(M)(G*1),N;E(D)(N*1),S;A	S,S;Q(S)(G*1),S;A(I)(G*1),P;E(D)(P*1),W;A	W,W;Q(W)(G*1),W;V	W,S;AM	H,S;AG	S,(G)(F*1);g	S,H;E(D)(N*1),N;E	1(N),N;A	N,N;Q(N)(G*1),N;E(D)(P*1),S;E	1(S),S;A	S,S;Q(S)(G*1),S;V	S,N;AM	H,N;AG	N,(G)(F*1);K	D,$14;R	a0;g	N,I;AF	I;AG	I,(G)(F*1);B	·_consts+2456(SB),H;g(H)(G*1),H;g	I,I;s$2,H;s$15,I;V	H,I;AG	I,(G)(F*1);g	I,D;AF	D
A D,r0+16(FP)
Y

TEXT ·Fn37017(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	80(D),H;E-4(H),M;A	I,(G)(M*1);E-8(H),I;A	F,(G)(I*1);E-10(H),F;AG$0,(G)(F*1);V	D,D;U	a1;a0:T$2,D;a1:g(F)(G*1),H;A(M)(G*1),N;E(D)(N*1),S;A	S,S;Q(S)(G*1),S;A(I)(G*1),P;E(D)(P*1),W;A	W,W;Q(W)(G*1),W;V	W,S;AM	H,S;AG	S,(G)(F*1);g	S,H;E(D)(N*1),N;E	1(N),N;A	N,N;Q(N)(G*1),N;E(D)(P*1),S;E	1(S),S;A	S,S;Q(S)(G*1),S;V	S,N;AM	H,N;AG	N,(G)(F*1);K	D,$30;R	a0;g	N,I;AF	I;AG	I,(G)(F*1);B	·_consts+2456(SB),H;g(H)(G*1),H;g	I,I;s$2,H;s$15,I;V	H,I;AG	I,(G)(F*1);g	I,D;AF	D
A D,r0+16(FP)
Y

TEXT ·Fn37156(SB),$72-20
L
B m+0(FP),D
C l0+8(FP),I
AI	AL,(D);J	I,I;X	a0;B	32(D),G;E	68(I),H;A(H)(G*1),N;T$24,N;A(N)(G*1),N;E	216(I),S;A(G)(S*1),S;K	S,N;X	a1;A	I,N;A(N)(G*1),N;J	N,N;X	a1
B	D,m+0(FP)
A	I,l0+8(FP)
A	H,60a;U	a3;a0:A$-1,D
A D,r0+16(FP)
Y
a1:V	D,D
A D,r0+16(FP)
Y
a2:A	S,N;a3:E	92(N),S;A(S)(G*1),S;J	S,S;X	a4;A	N,52a;U	a9;a4:J	N,N;X	a5;E	8(N),S;A(G)(S*1),S;J	S,S;R	a6;U	a7;a5:V	S,S;a6:J	S,S;R	a2;U	a1;a7:E	4(N),S;A(G)(S*1),S;J	S,S;R	a6;A	N,N;A(G)(N*1),N;J	N,N;R	a7;U	a5;a8:
A	l0+8(FP),I
A	52a,N;A	H,S;A	60a,H;a9:A	S,56a;A(G)(H*1),P;T$12,P;A(P)(G*1),P;J	P,P;R	ae;aa:E	8(S),H;A(G)(H*1),F;E	12(S),H;A(G)(H*1),M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn37157(SB)
B	m+0(FP),D
K	40(D),$0;R	ac;B	32(D),G;ab:A	56a,H;A	H,H;A(H)(G*1),H;J	H,H;R	a8;U	ad;ac:V	D,D
A D,r0+16(FP)
Y
ad:
A	l0+8(FP),I
A	60a,H;A	52a,N;U	a4;ae:E	8(P),W;A(W)(G*1),W;E	12(S),Z;A(G)(Z*1),Z;J	W,W;AY	R13B;Q	R13B,d;J	Z,Z;AU	R15B;Q	R15B,q;K	d,q;X	ar;E	8(S),d;A(G)(d*1),d;E	4(P),q;A(q)(G*1),q;K	q,d;R	af;A$1,F;U	ak;af:J	d,d;R	ag;V	F,F;U	ak;ag:J	q,q;R	ai;V	F,F;U	ak;ah:t	d;t	q;ai:A	d,F;Q(F)(G*1),F;A	q,M;Q(M)(G*1),M;K	M,F;R	aj;J	F,F;R	ah;A$1,F;U	ak;aj:V	F,F;ak:J	F,F;X	ar;K	Z,W;R	al;A$1,F;U	aq;al:J	Z,Z;R	am;V	F,F;U	aq;am:J	W,W;R	ao;V	F,F;U	aq;an:t	Z;t	W;ao:A	Z,d;Q(d)(G*1),d;A	W,q;Q(q)(G*1),q;K	q,d;R	ap;J	d,d;R	an;A$1,F;U	aq;ap:V	F,F;aq:J	F,F;R	ab;ar:A	P,P;A(P)(G*1),P;J	P,P;R	ae;U	aa

TEXT ·Fn37388(SB),$80-28
L
B m+0(FP),D
B l0+8(FP),I
C l1+16(FP),F
C l2+20(FP),M
B	32(D),G;A	80(D),H;E-64(H),N;A	N,80(D);E-8(H),N;B	I,(G)(N*1);E-8(H),N;A	N,N;B(G)(N*1),N;B$-67908586878892801,S;k	N,S;B$-135817173789408001,P;j	P,S;AT	a1
B	D,m+0(FP)
A	F,l1+16(FP)
A	M,l2+20(FP)
A	H,60a;B	N,64a;E-56(H),G;A	G,56a;E-24(H),I;E-20(H),F;T$-16,H;V	M,M;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn37816(SB);A	60a,G;T$-20,G
B	m+0(FP),D
k	32(D),G;C(G),G;B	64a,N;Ad(G)(N*1),I;A	56a,F;B D,(c);B I,8a;A F,16a;O ·gcasmFwdFn37813(SB);C 24a,D
B	m+0(FP),G
B	32(G),N;J	D,D;AS	a0;B	G,D
A	l1+16(FP),F
A	60a,H
A	l2+20(FP),M
A	56a,I;B	N,G;U	a2;a0:B	G,D
A	l1+16(FP),F
A	60a,H
A	l2+20(FP),M
B	N,G;a1:B	·_consts+336(SB),I;A$61,(G)(I*1);V	I,I;a2:J	I,I;R	a4;A	F,F;A$2162688,(G)(F*1);J	M,M;R	a3;A$-1,F;U	a6;a3:B	·_consts+336(SB),F;A(G)(F*1),F;E	4(M),I;A	F,(G)(I*1);A	M,F;A$18,(G)(F*1);A$-1,F;U	a6;a4:E	20(I),M;A(G)(M*1),N;K	N,$79;AO	a5;A$80,(G)(M*1);A$80,N;a5:E	4(I),M;A(G)(M*1),M;E	8(I),S;A(G)(S*1),S;A	I,P;A(G)(P*1),P;z$5,M;z$11,S;T	S,M;s$1,P;T	P,M;A	F,S;AG	M,(G)(S*1);E	12(I),M;T$16,I;A(G)(I*1),I;z$9,N;z$5,I;T	N,I;T(G)(M*1),I;T$24608,I;T$2,F;AG	I,(G)(F*1);V	F,F;a6:A	H,80(D);A	F,D
A D,r0+24(FP)
Y

TEXT ·Fn37480(SB),$80-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(D),F;A	F,60a;T$-16,F;A	F,64a;A	F,80(D);A$64,I;B D,(c);A I,8a;O ·gcasmFwdFn38022(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;J	D,D;R	a0
A	l2+16(FP),I
J	I,I;X	a4;E	4(I),H;A$0,(G)(H*1);A	I,I;A$14,(G)(I*1);U	a4;a0:A	D,N;B$0,(G)(N*1);E	32(D),N;B$0,(G)(N*1);E	40(D),N;v$0,(G)(N*1);E	44(D),N;B$4294967296,S;B	S,(G)(N*1);E	12(D),N;E	20(D),S;A$0,(G)(S*1);A	N,N;B$0,(G)(N*1);E	56(D),N;B$0,(G)(N*1);E	52(D),N;AG$0,(G)(N*1);E	8(D),N
A	l1+12(FP),I
A	I,(G)(N*1);E	4(D),N
A	l0+8(FP),S
A	S,(G)(N*1);B	64(F),N;C	S,S;j	N,S;y	a6;B	56(F),N;AA$4,S;B(N)(S*1),P;B	8(N)(S*1),G;B	Ty13(SB),N;j	P,N;R	a5;A	D,68a;B(G),N;B	F,D;V	F,F;V	M,M;A$14,H;n$-24;O	N;n$24
B	m+0(FP),N
K	40(N),$0;R	a1;B	32(N),G;A	68a,I;E	24(I),H;A	64a,F;A	F,M;AW	D,D;A$63,S;CMOVQLT	S,D;B	D,(G)(H*1);A$-1,(G)(M*1);A	80(N),M;T$-4,M;A	F,(G)(M*1);A$16384,D;U	a3;a1:V	D,D
A D,r0+24(FP)
Y
a2:BTSQ	F,D;A	S,F;a3:E	4(F),S;A	S,(G)(M*1);A	F,F;k	G,F;C(F),F;AW	F,F;AN	a2;ORQ	D,(G)(H*1);A	I,D;B	N,F;a4:A	60a,G;A	G,80(F)
A D,r0+24(FP)
Y
a5:B	P,D;B	N,I;B	Ty1(SB),F;O	Tsig(SB);a6:O	Tbnd(SB);AP	D,D

TEXT ·Fn37998(SB),$0-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
AI	AL,(D);J	M,M;X	a0;B	32(D),G;A	I,H;Q(H)(G*1),H;J	H,H;X	a1;t	I;AF	M;U	a4;a0:V	D,D
A D,r0+24(FP)
Y
a1:V	D,D;a2:E-65(D),I;A	F,F;Q(F)(G*1),F;E-65(F),G;A	D,H;AM$32,H;A	F,M;AM$32,F;K	I,$26;Aj	H,D;K	G,$26;Aj	F,M;r	M,D
A D,r0+24(FP)
Y
a3:t	I;AF	M;a4:A	F,N;Q(N)(G*1),N;J	N,N;X	a8;J	M,M;X	a7;K	H,N;X	a5;E-65(H),S;E-65(N),P;A	H,W;AM$32,H;A	N,Z;AM$32,N;K	S,$26;A	W,S;Aj	H,W;K	P,$26;Aj	N,Z;K	Z,W;R	a6;a5:A	I,H;Q(H)(G*1),H;t	F;J	H,H;R	a3;U	a1;a6:A	S,D;U	a2;a7:A	H,D;U	a2;a8:A	H,D;U	a2

TEXT ·Fn3866(SB),$40-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(D),N;A	96(D),S;A	N,P;r	S,N;K	N,$65536;AN	a0;O Hp13(SB);U	ab;a0:B	32(D),N;E-32(P),S;A	S,80(D);E	49(M),S;v$1,(N)(S*1);E	4(M),P;A(P)(N*1),P;K	P,$2682;X	a1;E	60(F),G;A(G)(N*1),G;E	108(I),H;A	G,(N)(H*1);E	48(I),F;U	a6;a1:E	16(M),P;E	51(M),W;E	28(M),Z;A(Z)(N*1),Z;T$4,Z;k	N,Z;C(Z),Z;B	64(D),d;A(P)(N*1),M;Q(N)(W*1),H;j	d,Z;y	aa;B	56(D),N;AA$4,Z;B(Z)(N*1),P;B	8(Z)(N*1),G;B	Ty5(SB),N;j	P,N;R	a9
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	S,28a;B(G),N;O	N
B	m+0(FP),N
K	40(N),$0;R	a4;B	32(N),H;J	D,D;X	a2
A	l0+8(FP),G
T$164,G;A	D,(H)(G*1);B	N,D;V	F,F;U	a6;a2:A	28a,S;v$0,(H)(S*1)
A	l0+8(FP),I
E	20(I),S;A(S)(H*1),M;E-52(M),P;A	P,(H)(S*1);E	12(I),S;A(S)(H*1),S;K	S,P;AH	a3;E-48(M),G;A	G,G;A$2718,(H)(G*1);B	N,D
A	l1+12(FP),F
U	a6;a3:E-44(M),S;A	S,S;k	S,H;C(H),H;B	64(N),S;j	S,H;y	a8;B	56(N),S;AA$4,H;B(H)(S*1),D;B	8(H)(S*1),G;B	Ty10(SB),H;j	D,H;R	a7;B(G),H;B	N,D
A	l1+12(FP),F
A	P,M;O	H
B	m+0(FP),H
K	40(H),$0;X	a5;a4:V	D,D
A D,r0+24(FP)
Y
a5:A	D,F;B	H,D;a6:T$32,80(D);A	F,D
A D,r0+24(FP)
Y
a7:B	H,I;B	Ty1(SB),F;O	Tsig(SB);a8:O	Tbnd(SB);a9:B	P,D;B	N,I;B	Ty1(SB),F;O	Tsig(SB);aa:O	Tbnd(SB);ab:AP	D,D;U	ab

TEXT ·Fn4163(SB),$72-12
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),G;E	32(I),H;A(H)(G*1),H;E	24(H),N;A(N)(G*1),S;T$28,H;A(H)(G*1),P;K	P,S;X	a0;E	16(P),W;A(W)(G*1),W;U	a1;a0:
Y
a1:E	16(S),Z;A(Z)(G*1),Z;K	Z,W;X	a2;T$28,S;A(S)(G*1),S;K	S,P;R	a1;U	a0;a2:
B	D,m+0(FP)
A	I,l0+8(FP)
A	N,60a;A	H,56a;A	P,52a;E	44(I),H;A(H)(G*1),I;A	P,H;A(H)(G*1),F;A$9,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn3912(SB)
B	m+0(FP),D
K	40(D),$0;R	a7;B	32(D),G;A	60a,H;A(H)(G*1),M;A	52a,I;K	M,I;R	a3;E	28(I),M;A(M)(G*1),M;A	M,(G)(H*1);a3:A	56a,H;A(H)(G*1),M;K	M,I;R	a4;E	32(I),M;A(M)(G*1),M;A	M,(G)(H*1);a4:E	32(I),H;E	28(I),M;A(M)(G*1),N;A(H)(G*1),H;J	N,N;X	a5;E	32(N),S;A	H,(G)(S*1);a5:J	H,H;X	a6;T$28,H;A	N,(G)(H*1);a6:B$0,(G)(M*1)
A	l0+8(FP),H
T$40,H;A(H)(G*1),F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn4149(SB)
B	m+0(FP),G
K	40(G),$0;X	a0;a7:
Y

TEXT ·Fn4196(SB),$72-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(D),G;A	F,H;Q(G)(H*1),H;B	·_consts+264(SB),N;E(N)(H*4),H;A	H,H;A(G)(H*1),H;K	H,$255;R	a0;E	68(I),H;A(H)(G*1),H;A$3119,N;U	a1;a0:E	56(I),N;A	F,(G)(N*1);E	68(I),N;A(N)(G*1),H;E	64(I),N;A(N)(G*1),N;E	100(I),S;NOTL	N;T	H,N;A	N,(G)(S*1);A$3122,N;a1:A	I,S;A	N,(G)(S*1);E	72(I),N;A(N)(G*1),S;E	1(H),P;K	S,P;AD	a2
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	N,60a;A	H,48a;E	64(I),H;A	H,56a;A(H)(G*1),I;A	I,44a;r	I,S;A	S,52a;E	4097(S),F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn4328(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a4;B	32(G),F;A	56a,G;A	D,(F)(G*1);J	D,D;X	a3;A	52a,I;E(D)(I*1),I;E	4097(I),I;A	60a,M;A	I,(F)(M*1);A	48a,I;A	44a,M;r	M,I;E(D)(I*1),H
A	l0+8(FP),I
B	F,G
A	l1+12(FP),F
a2:A	H,M;v$47,(G)(M*1);T$68,I;t	H;A	H,(G)(I*1);A	F,D
A D,r0+24(FP)
Y
a3:
A	l0+8(FP),G
T$124,G;A$2,(F)(G*1)
A	l2+16(FP),D
A D,r0+24(FP)
Y
a4:V	D,D
A D,r0+24(FP)
Y

TEXT ·Fn4201(SB),$72-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(D),G;A	F,H;Q(G)(H*1),H;B	·_consts+264(SB),N;E(N)(H*4),H;A	H,H;A(G)(H*1),H;K	H,$255;R	a0;E	68(I),H;A(H)(G*1),H;A$3125,N;U	a1;a0:E	56(I),N;A	F,(G)(N*1);E	68(I),N;A(N)(G*1),H;E	64(I),N;A(N)(G*1),N;E	100(I),S;NOTL	N;T	H,N;A	N,(G)(S*1);A$3129,N;a1:A	I,S;A	N,(G)(S*1);E	72(I),N;A(N)(G*1),S;E	1(H),P;K	S,P;AD	a2
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	N,60a;A	H,48a;E	64(I),H;A	H,56a;A(H)(G*1),I;A	I,44a;r	I,S;A	S,52a;E	4097(S),F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn4328(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a4;B	32(G),F;A	56a,G;A	D,(F)(G*1);J	D,D;X	a3;A	52a,I;E(D)(I*1),I;E	4097(I),I;A	60a,M;A	I,(F)(M*1);A	48a,I;A	44a,M;r	M,I;E(D)(I*1),H
A	l0+8(FP),I
B	F,G
A	l1+12(FP),F
a2:A	H,M;v$47,(G)(M*1);T$68,I;t	H;A	H,(G)(I*1);A	F,D
A D,r0+24(FP)
Y
a3:
A	l0+8(FP),G
T$124,G;A$2,(F)(G*1)
A	l2+16(FP),D
A D,r0+24(FP)
Y
a4:V	D,D
A D,r0+24(FP)
Y

TEXT ·Fn4206(SB),$72-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(D),G;E	68(I),H;A	F,N;Q(G)(N*1),N;B	·_consts+264(SB),S;E(S)(N*4),N;A	N,N;A(G)(N*1),N;A(H)(G*1),S;K	N,$255;X	a0;E	56(I),N;A	F,(G)(N*1);E	64(I),N;A(N)(G*1),N;E	100(I),P;NOTL	N;T	S,N;A	N,(G)(P*1);A$3134,N;U	a1;a0:A$3130,N;a1:A	I,P;A	N,(G)(P*1);E	72(I),N;A(N)(G*1),P;E	1(S),W;K	P,W;AD	a2
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	H,60a;A	S,44a;A	N,56a;E	64(I),H;A	H,52a;A(H)(G*1),I;A	I,40a;r	I,P;A	P,48a;E	4097(P),F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn4328(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a4;B	32(G),F;A	52a,G;A	D,(F)(G*1);J	D,D;X	a3;A	48a,I;E(D)(I*1),I;E	4097(I),I;A	56a,H;A	I,(F)(H*1);A	44a,I;A	40a,H;r	H,I;E(D)(I*1),S;A	60a,H;B	F,G
A	l1+12(FP),F
a2:A	S,I;v$47,(G)(I*1);E	1(S),I;A	I,(G)(H*1);A	F,D
A D,r0+24(FP)
Y
a3:
A	l0+8(FP),G
T$124,G;A$2,(F)(G*1)
A	l2+16(FP),D
A D,r0+24(FP)
Y
a4:V	D,D
A D,r0+24(FP)
Y

TEXT ·Fn4213(SB),$72-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(D),G;A	F,H;Q(G)(H*1),H;B	·_consts+264(SB),N;E(N)(H*4),H;A	H,H;A(G)(H*1),H;K	H,$255;R	a0;E	68(I),H;A(H)(G*1),H;A$3138,N;U	a1;a0:E	56(I),N;A	F,(G)(N*1);E	68(I),N;A(N)(G*1),H;E	64(I),N;A(N)(G*1),N;E	100(I),S;NOTL	N;T	H,N;A	N,(G)(S*1);A$3142,N;a1:A	I,S;A	N,(G)(S*1);E	72(I),N;A(N)(G*1),S;E	1(H),P;K	S,P;AD	a2
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	N,60a;A	H,48a;E	64(I),H;A	H,56a;A(H)(G*1),I;A	I,44a;r	I,S;A	S,52a;E	4097(S),F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn4328(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a4;B	32(G),F;A	56a,G;A	D,(F)(G*1);J	D,D;X	a3;A	52a,I;E(D)(I*1),I;E	4097(I),I;A	60a,M;A	I,(F)(M*1);A	48a,I;A	44a,M;r	M,I;E(D)(I*1),H
A	l0+8(FP),I
B	F,G
A	l1+12(FP),F
a2:A	H,M;v$47,(G)(M*1);T$68,I;t	H;A	H,(G)(I*1);A	F,D
A D,r0+24(FP)
Y
a3:
A	l0+8(FP),G
T$124,G;A$2,(F)(G*1)
A	l2+16(FP),D
A D,r0+24(FP)
Y
a4:V	D,D
A D,r0+24(FP)
Y

TEXT ·Fn434(SB),$72-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;k	·_consts+8(SB),G;A(G),F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn11547(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;R	a4;B	32(D),G
A	l1+12(FP),N
T$12,N;A(G)(N*1),H
A	l0+8(FP),I
A$8798479,F;A$5,M;B D,(c);A I,8a;A F,12a;A M,16a;B H,24a;O ·gcasmFwdFn11574(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;B	32(D),G
A	l1+12(FP),N
T$4,N;k	N,G;C(G),H
A	l0+8(FP),I
A$8984818,F;A$4,M;B D,(c);A I,8a;A F,12a;A M,16a;B H,24a;O ·gcasmFwdFn11574(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;B	32(D),G
A	l1+12(FP),N
T$40,N;k	N,G;C(G),H
A	l0+8(FP),I
A$8746707,F;A$6,M;B D,(c);A I,8a;A F,12a;A M,16a;B H,24a;O ·gcasmFwdFn11574(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;B	32(D),G
A	l1+12(FP),N
E	8(N),S;A(S)(G*1),H;J	H,H;X	a0
A	l0+8(FP),I
A$8965495,F;A$7,M;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn11577(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;B	32(D),G;U	a1;a0:B	·_consts+16(SB),N;A(N)(G*1),H
A	l0+8(FP),I
A$8965495,F;A$7,M;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn11576(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;B	32(D),G;a1:
A	l1+12(FP),N
E	16(N),S;A(S)(G*1),H;J	H,H;X	a2
A	l0+8(FP),I
A$8947381,F;A$4,M;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn11577(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;B	32(D),G;U	a3;a2:B	·_consts+16(SB),N;A(G)(N*1),H
A	l0+8(FP),I
A$8947381,F;A$4,M;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn11576(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;B	32(D),G;a3:
A	l1+12(FP),N
T$20,N;k	N,G;C(G),H
A	l0+8(FP),I
A$8928476,F;A$4,M;B D,(c);A I,8a;A F,12a;A M,16a;B H,24a;O ·gcasmFwdFn11574(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:
Y
a5:
Y

TEXT ·Fn457(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
AI	AL,(D);J	F,F;X	a0;B	32(D),G;U	a2;a0:A$1,D
A D,r0+16(FP)
Y
a1:AF	F;t	I;a2:A	I,H;Q(G)(H*1),H;E-33(H),M;K	M,$10;AO	a3;K	H,$33;X	a6;E-35(H),N;K	N,$4;y	a6;K	M,$9;AN	a6;U	a5;a3:K	M,$63;AO	a4;E-45(H),N;K	N,$1;y	a6;K	M,$61;AN	a6;U	a5;a4:K	H,$124;X	a6;K	H,$126;X	a6;a5:E-48(H),M;Q	DIB,M;K	M,$10;AH	a6;l$223,H;T$-65,H;Q	SIB,H;K	H,$25;AT	a7;a6:K	F,$1;R	a1;V	D,D
A D,r0+16(FP)
Y
a7:A$1,D
A D,r0+16(FP)
Y

TEXT ·Fn4825(SB),$72-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
A	80(D),H;A	96(D),N;A	H,S;r	N,H;K	H,$65536;AN	a0;O Hp13(SB);U	a7;a0:
B	D,m+0(FP)
B	32(D),H;E-32(S),N;A	N,80(D);E	28(I),N;A(H)(N*1),N;J	N,N;R	a2;E	16(I),N;A(N)(H*1),N;T$-16,N;A	N,N;A(N)(H*1),I;J	I,I;X	a1;E	480(I),N;E	508(I),S;E	496(I),P;k	H,P;C(P),P;B	64(D),W;A(N)(H*1),Z;A(S)(H*1),M;j	W,P;y	a6;B	56(D),H;AA$4,P;B(H)(P*1),S;B	8(H)(P*1),G;B	Ty7(SB),H;j	S,H;R	a5
A	F,l1+12(FP)
A	I,52a;A	N,60a;B(G),H;A	Z,F;n$-24;O	H;n$24
B	m+0(FP),D
K	40(D),$0;R	a4;B	32(D),G;A	52a,H;E	460(H),M;B$0,(G)(M*1);A	60a,M;A$0,(G)(M*1);E	40(H),M;A	M,60a;A(M)(G*1),I;T$36,H;A	H,56a;A(H)(G*1),F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn36549(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;B	32(D),F;A	56a,G;A$0,(F)(G*1);A	60a,G;A$0,(F)(G*1);A	52a,G;T$44,G;A	G,60a;A(G)(F*1),I;B D,(c);A I,8a;O ·gcasmFwdFn36491(SB)
B	m+0(FP),F
K	40(F),$0;R	a4
A	l1+12(FP),D
T$8,D;B	32(F),G;A	60a,I;A$0,(G)(I*1);A$3,(G)(D*1);U	a3;a1:V	I,I;A$9058008,F;A	I,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;R	a4;B	G,F;U	a3;a2:B D,(c);O ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;R	a4;a3:T$32,80(F)
Y
a4:
Y
a5:B	S,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a6:O	Tbnd(SB);a7:U	a7

TEXT ·Fn4883(SB),$48-12
L
B m+0(FP),D
C l0+8(FP),I
A	80(D),F;A	F,32a;T$-80,F;A	F,36a;A	F,80(D);B D,(c);O ·gcasmFwdFn9005(SB)
B	m+0(FP),D
K	40(D),$0;R	a0;B	32(D),G;A	32a,F;E-12(F),H;A$9066992,(G)(H*1);E-16(F),H;A$8467375,(G)(H*1);T$-16,F;A$2,I;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;R	a0;B	32(D),G;A	32a,F;E-28(F),H;A$9066992,(G)(H*1);E-32(F),H;A$8467359,(G)(H*1);T$-32,F;A$2,I;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;R	a0;B	32(D),G;A	32a,F;E-44(F),H;A$9436744,(G)(H*1);E-48(F),H;A$9272472,(G)(H*1);T$-48,F;A$2,I;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;R	a0;B	32(D),G;A	32a,F;E-60(F),H;A$9425597,(G)(H*1);E-64(F),H;A$8743292,(G)(H*1);T$-64,F;A$2,I;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;R	a0;B	32(D),G;A	32a,H;T$-76,H;A$9433073,(G)(H*1);A	36a,F;A	F,H;A$8743254,(G)(H*1);A$2,I;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;R	a0;B D,(c);O ·gcasmFwdFn9008(SB)
B	m+0(FP),D
K	40(D),$0;R	a0
A	l0+8(FP),I
B D,(c);A I,8a;O ·gcasmFwdFn11006(SB)
B	m+0(FP),F
K	40(F),$0;X	a1;a0:
Y
a1:A	32a,D;A	D,80(F)
Y

TEXT ·Fn5119(SB),$64-12
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),F;E-8(I),G;A	G,G;A(G)(F*1),H;J	H,H;X	a1
A	I,l0+8(FP)
A	H,M;A(F)(M*1),N;J	N,N;X	a0;T$4,H;A(H)(F*1),H;J	H,H;X	a3;B	G,48a;B	M,40a;U	a5;a0:A	H,I;B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;R	a2
A	l0+8(FP),I
a1:B D,(c);A I,8a;O ·gcasmFwdFn13600(SB)
B	m+0(FP),F
K	40(F),$0;R	a2
Y
a2:
Y
a3:A$0,(F)(M*1);A(F)(G*1),F;J	F,F;X	a1;A	F,H;U	a0;a4:B	48a,G
A	l0+8(FP),I
B	40a,M;A	36a,H;a5:A	H,36a;E	9(H),N;Q(N)(F*1),N;J	N,N;X	a6;A	H,N;A(F)(N*1),S;A(S)(F*1),P;E-1(P),W;A	W,(F)(S*1);K	P,$1;R	a6;A(F)(N*1),I;B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),F;B	48a,G
A	l0+8(FP),I
A	36a,H;B	40a,M;a6:E	25(H),N;Q(N)(F*1),N;J	N,N;X	a7;E	16(H),N;A(N)(F*1),S;A(F)(S*1),P;E-1(P),W;A	W,(F)(S*1);K	P,$1;R	a7;A(N)(F*1),I;B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),F;A	36a,H;a7:E	36(H),G;A(G)(F*1),F;A	F,36a;A	H,I;B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;R	a2;B	32(D),F;A	36a,G;J	G,G;R	a4;B	48a,G
A	l0+8(FP),I
B	40a,M;U	a3

TEXT ·Fn5150(SB),$72-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;E	28(I),H;A(G)(H*1),H;J	H,H;R	a2
A	F,l1+12(FP)
B	·_consts+272(SB),H;A(H)(G*1),I;J	I,I;X	a6;A	I,H;Q(H)(G*1),H;J	H,H;X	a6;A	I,60a;B D,(c);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;k	·_consts+280(SB),G;A(G),I;J	I,I;X	a4;A	D,56a;A	I,52a;B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,D;A	56a,F;K	D,F;AH	a1
B	m+0(FP),D
B	32(D),G;J	F,F;X	a0;A	52a,I;A	60a,H;U	ab;a0:V	F,F;U	a5;a1:
B	m+0(FP),F
U	a4;a2:B D,(c);O ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;R	a3
Y
a3:
Y
a4:B	F,D;A$2,I;A$8874591,F;V	M,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13870(SB)
B	m+0(FP),G
K	40(G),$0;R	a3;B	32(G),D
A	l1+12(FP),F
T$8,F;A$2,(D)(F*1)
Y
a5:J	F,F;R	a9
A	l1+12(FP),F
a6:B	·_consts+288(SB),I;Q(I)(G*1),I;K	I,$1;R	a7;B	·_consts+296(SB),I;Q(I)(G*1),I;AE$0,I;AD	a7;B	·_consts+304(SB),I;A(I)(G*1),I;T$104,I;Q(I)(G*1),I;J	I,I;R	a8;a7:E	8(F),D;A$2,(G)(D*1)
Y
a8:B D,(c);O ·gcasmFwdFn5224(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;A$2,I;B D,(c);A I,8a;O ·gcasmFwdFn5232(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;B D,(c);O ·gcasmFwdFn5223(SB)
B	m+0(FP),F
K	40(F),$0;R	a3;B	32(F),D
A	l1+12(FP),F
T$8,F;A$3,(D)(F*1)
Y
a9:B	D,F;U	a4;aa:AF	F;t	I;t	H;ab:A	I,N;Q(N)(G*1),N;A	H,S;Q(S)(G*1),S;K	S,N;R	ac;K	F,$1;R	aa;V	F,F;U	a5;ac:r	S,N;A	N,F;U	a5

TEXT ·Fn5204(SB),$40-8
L
B m+0(FP),D
B	32(D),F;B	·_consts+312(SB),G;A(F)(G*1),G;E	20(G),H;A(H)(F*1),H;J	H,H;X	a0;E	16(G),M;A(M)(F*1),M;V	I,I;U	a5;a0:
B	D,m+0(FP)
A	G,I;B D,(c);A I,8a;O ·gcasmFwdFn13313(SB)
B	m+0(FP),D
K	40(D),$0;R	a1;B	32(D),F;k	·_consts+312(SB),F;A(F),I;B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;X	a2;a1:
Y
a2:B	32(F),D;k	·_consts+312(SB),D;A$0,(D);a3:
Y
a4:AF	H;A	S,M;A	N,I;a5:E	8(G),N;Q(N)(F*1),N;AE$2,N;AD	a6;E	1(I),N;E	16(M),S;U	a7;a6:E	16(M),N;A(N)(F*1),N;E	32(M),S;A	I,P;A	N,I;A	P,N;a7:E	8(M),P;Q(P)(F*1),P;J	P,P;X	a8;A	M,M;B(F)(M*1),M;A	I,P;A	M,(F)(P*1);E	4(I),M;AM$32,(F)(M*1);a8:K	H,$1;R	a4;B	·_consts+312(SB),G;A(F)(G*1),F;J	F,F;X	a3;A	F,G;U	a0

TEXT ·Fn5337(SB),$72-20
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),G;A	80(D),M;E-48(M),H;A	H,80(D);E	8(I),N;B(G)(N*1),N;j	N,$20240423;R	a1
A	I,l0+8(FP)
A	M,60a;A$28088176,I;A$8706570,F;A$3,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13251(SB);C 24a,D;J	D,D;R	a0
B	m+0(FP),D
A$1,I;A$8551570,F;V	M,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13872(SB)
B	m+0(FP),G
K	40(G),$0;R	a2;O Hp13(SB);U	a4;a0:
B	m+0(FP),D
B	32(D),G
A	l0+8(FP),N
E	4(N),S;A(S)(G*1),M;A	N,S;A(S)(G*1),F;A	60a,H;E-8(H),S;A$13,(G)(S*1);E-16(H),S;A	N,(G)(S*1);T$-16,H;A$27991232,I;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn13291(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a2;A	60a,F;A	F,80(G);J	D,D;A$-1,D;A$0,F;u	F,D
A D,r0+16(FP)
Y
a1:A	I,S;A(S)(G*1),S;E-32(M),P;A	P,P;A$20240423,(G)(P*1);E-40(M),P;B	N,(G)(P*1);A	H,N;A	S,(G)(N*1);A$1,I;A$9099243,F;A	H,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13872(SB)
B	m+0(FP),G
K	40(G),$0;R	a2;O Hp13(SB);U	a3;a2:V	D,D
A D,r0+16(FP)
Y
a3:U	a3;a4:U	a4

TEXT ·Fn5403(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),H;E	28(I),M;A(M)(H*1),N;J	N,N;X	a0;A	M,68a;E	32(I),F;A(F)(H*1),G;J	G,G;AR	a6;A	F,64a;V	S,S;U	a8;a0:B$0,(H)(M*1);A	I,M;A(H)(M*1),M;T$36,M;k	M,H;C(H),H;B	64(D),M;j	M,H;y	a5;B	56(D),M;AA$4,H;B(M)(H*1),N;B	8(M)(H*1),G;B	Ty8(SB),H;j	N,H;R	a4;B(G),F;n$-24;O	F;n$24
B	m+0(FP),F
K	40(F),$0;R	a3;J	D,D;R	a1;B	32(F),F
A	l0+8(FP),G
T$14,G;g(F)(G*1),I;l$65534,I;AG	I,(F)(G*1);J	D,D;U	a2;a1:A	D,52a;B	F,D
A	l0+8(FP),I
B D,(c);A I,8a;O ·gcasmFwdFn5373(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a3;A	52a,F;J	F,F;a2:AU	CL;Q	CL,D
A D,r0+16(FP)
Y
a3:V	D,D
A D,r0+16(FP)
Y
a4:B	N,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a5:O	Tbnd(SB);a6:A	N,I;B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),H
A	l0+8(FP),I
A	68a,M;U	a0;a7:T$24,N;a8:A	N,P;A(P)(H*1),P;J	P,P;X	a9;E	4(P),W;Q(H)(W*1),W;AE$6,W;AH	a9;A	P,W;A(W)(H*1),Z;E-1(Z),d;A	d,(H)(W*1);K	Z,$1;R	a9;A	N,60a;A	S,56a;A	P,I;B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),H;A	64a,F;A(F)(H*1),G
A	l0+8(FP),I
A	68a,M;A	60a,N;A	56a,S;a9:t	S;K	G,S;AO	a7;A(H)(M*1),N;U	a6

TEXT ·Fn5547(SB),$56-36
L
B m+0(FP),D
C l0+8(FP),I
B l1+16(FP),F
C l2+24(FP),M
A	80(D),G;A	G,40a;E-16(G),H;E	4(I),N;k	32(D),N;A	H,80(D);Ad-1002(F),H;A(N),N;A	N,44a;j	H,$3;y	a2;j	F,$2;X	a0;V	F,F;U	ab;a0:E-8(G),I;A	M,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn5354(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a7;J	D,D;R	a1;B	G,D;A	40a,G;V	F,F;U	ab;a1:B	32(G),F;A	44a,I;A	I,I;A(I)(F*1),I;A	40a,H;E-8(H),M;A(M)(F*1),M;AZ$1000,M,M;E	456(I),N;A$0,(F)(N*1);E	500(I),N;E	452(I),S;E	448(I),P;J	M,M;A$0,W;Aa	M,W;A	W,(F)(N*1);A$0,M;Aa	I,M;A	M,(F)(S*1);A$0,I;A$15582,M;Aa	M,I;A	I,(F)(P*1);U	aa;a2:E-1(H),S;K	S,$1;AT	a3;V	F,F;U	ab;a3:K	H,$3;R	a6;E-8(G),I;A	M,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn5354(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a7;J	D,D;R	a4;B	G,D;A	40a,G;V	F,F;U	ab;a4:B	32(G),F;A	40a,I;E-8(I),H;B(F)(H*1),H;j	H,$2;y	a5;B	G,D;A	I,G;V	F,F;U	ab;a5:A	44a,M;T$48,M;A	H,(F)(M*1);A	I,H;U	aa;a6:E-8(G),I;A	M,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn5354(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;X	a8;a7:V	D,D
A D,r0+32(FP)
Y
a8:J	D,D;R	a9;B	G,D;A	40a,G;V	F,F;U	ab;a9:B	32(G),F;A	44a,I;A	I,I;A(I)(F*1),I;A	40a,H;E-8(H),M;A(F)(M*1),M;T$72,I;J	M,M;A$255,M;A$-1,N;u	N,M;A	M,(F)(I*1);aa:B	G,D;A	H,G;A$1,F;ab:A	G,80(D);A	F,D
A D,r0+32(FP)
Y

TEXT ·Fn5576(SB),$64-20
L
B m+0(FP),D
C l0+8(FP),I
B	32(D),G;A	I,H;A(H)(G*1),H;E	16(H),M;A(M)(G*1),M;B	·_consts+320(SB),N;A(N)(G*1),N;K	N,M;R	a3;T$20,H;A(H)(G*1),I;J	I,I;R	a0;V	H,H;U	a1;a0:E	236(I),H;A(H)(G*1),H;a1:K	H,$4192;R	a2;J	I,I;X	a2;E	240(I),H;A$0,(G)(H*1);E	236(I),H;A$4192,(G)(H*1);a2:
B	D,m+0(FP)
A	I,52a;V	F,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn36676(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a4;J	D,D;X	a6;B	G,D;A$8786451,I;A$8,F;A$8971465,M;V	H,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn10898(SB)
B	m+0(FP),G
K	40(G),$0;R	a4;A$-1,D
A D,r0+16(FP)
Y
a3:V	D,D
A D,r0+16(FP)
Y
a4:V	D,D
A D,r0+16(FP)
Y
a5:B	D,G;a6:B	G,D;A	52a,I;B D,(c);A I,8a;O ·gcasmFwdFn36648(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a4;J	D,D;X	a7;A	D,I;B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn36628(SB)
B	m+0(FP),D
K	40(D),$0;X	a5;U	a4;a7:B	32(F),G;A	52a,I;J	I,I;R	a8;A$4,H;U	ab;a8:E	256(I),H;A(H)(G*1),H;J	H,H;X	a9;A$4,H;U	ab;a9:E	260(I),H;A(H)(G*1),H;J	H,H;X	aa;A$1,H;U	ab;aa:E	264(I),H;A(H)(G*1),H;ab:J	H,H;X	ac;B	·_consts+328(SB),H;Q(G)(H*1),M;v	DIB,51a;v$1,(G)(H*1);B	F,D;A$9359331,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn36649(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a4;A	D,I;B	G,D;B D,(c);A I,8a;O ·gcasmFwdFn36628(SB)
B	m+0(FP),F
K	40(F),$0;R	a4;B	32(F),F;k	·_consts+328(SB),F;Q	51a,G;v	DL,(F);U	a3;ac:V	D,D
A D,r0+16(FP)
Y

TEXT ·Fn5929(SB),$80-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	80(D),H;A	H,48a;E-32(H),M;A	M,80(D);E	28(I),N;A(G)(N*1),N;J	N,N;R	a4
A	F,l1+12(FP)
A	M,60a;K	H,$32;R	a0;A$27832080,I;U	a1;a0:A	M,I;A$27832080,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn37985(SB);C 16a,D
B	m+0(FP),D
B	32(D),G
A	l1+12(FP),F
A	48a,H;A	60a,M;A	M,I;a1:J	I,I;R	a2;T$8,F;A$2,(G)(F*1);B	·_consts+336(SB),F;A(G)(F*1),F;B	·_consts+344(SB),I;A	F,(G)(I*1);U	a5;a2:A	M,I;B D,(c);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,D;A	D,56a;E	28(D),I;l$-8,I
B	m+0(FP),D
B D,(c);A I,8a;O ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a6;B	32(F),G;E	16(D),H;A	56a,M;A	M,(G)(H*1);E	8(D),H;B$0,(G)(H*1);A	D,H;B$94489280513,N;B	N,(G)(H*1);J	M,M;X	a3;A	D,52a;B	G,64a;E	20(D),I;B	F,D;A	60a,F;B D,(c);A I,8a;A F,12a;A M,16a;O Hp12(SB);A	52a,D
B	m+0(FP),F
B	64a,G;A	56a,M;a3:
A	l1+12(FP),I
E	8(I),H;A$262,(G)(H*1);A	I,I;A	D,(G)(I*1);E(D)(M*1),D;E	20(D),D;A	D,D;v$0,(G)(D*1);B	F,D;A	48a,H;U	a5;a4:B D,(c);O ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;R	a6;B	F,D;A	48a,H;a5:A	H,80(D)
Y
a6:
Y

TEXT ·Fn6056(SB),$136-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;E	28(I),P;A(P)(G*1),P;K	P,$2;AD	a5;J	P,P;R	a0;V	P,P;U	a2;a0:E	56(I),P;Q(G)(P*1),P;E	48(I),W;K	P,$7;R	a1;A	W,P;A(P)(G*1),P;U	a2;a1:K	P,$1;R	a4;V	P,P;a2:A	P,124a;E	16(I),P;A(P)(G*1),G;A	G,120a;A$9425603,I;A$9,F;A$6379,M;Ah	X0,X0;MOVUPS	X0,X1;V	H,H;A	H,N;V	S,S;B D,(c);A I,8a;A F,12a;A M,16a;w X0,24a;w X1,32a;A H,40a;A N,44a;B S,48a;O ·gcasmFwdFn6589(SB);C 56a,D
B	m+0(FP),G
K	40(G),$0;R	a7;B	32(G),H;A	120a,M;T$-8,M;A	M,M;A	D,(H)(M*1);A	124a,F;J	F,F;X	a3;A	D,I;B	G,D;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn6587(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a7;a3:
Y
a4:A$9,F;A$1,G;A$7,I;U	a6;a5:V	I,I;A$1,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),D
K	40(D),$0;R	a7;A$1,F;V	G,G;V	I,I;V	W,W;a6:V	M,M;A	I,H;A	W,N;A	F,I;A	G,F;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),G
K	40(G),$0;R	a7
Y
a7:
Y

TEXT ·Fn633(SB),$104-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(D),G;A	80(D),M;A	M,76a;T$-16,M;A	M,84a;A	M,80(D);A	H,H;B	H,88a;A$0,(G)(H*1);B	·_consts+24(SB),H;A(H)(G*1),F;T$24,I;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn18785(SB);C 16a,D;J	D,D;R	a0
B	m+0(FP),G
A	76a,H;A$1,D;U	aa;a0:
B	m+0(FP),G
B	32(G),S;E	4(D),P;A(P)(S*1),P;J	P,P;R	a1;A	76a,H;A$1,D;U	aa;a1:T$100,P;A(P)(S*1),F;J	F,F;R	a2;A	76a,H;A$1,D;U	aa;a2:E	24(F),P;A(S)(P*1),S;J	S,S;R	a3;A	76a,H;A$1,D;U	aa;a3:T$24,F;A	D,I
A	l1+12(FP),M
A	l2+16(FP),H
A	84a,N;B	G,D;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn636(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;R	a6;J	D,D;X	a4;A	76a,H;V	D,D;U	aa;a4:B	32(G),F;A	76a,H;E-8(H),M;Q(F)(M*1),F;K	F,$1;X	a9;B	G,D;A	84a,I;B D,(c);A I,8a;O ·gcasmFwdFn464(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a6;J	D,D;R	a5;B	F,D;A	84a,I;B D,(c);A I,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),F
K	40(F),$0;R	a6;B	F,G;A	76a,H;V	D,D;U	aa;a5:B	32(F),G;E	16(D),N;A(N)(G*1),M;E	20(D),G;B	F,D
A	l0+8(FP),I
A	G,F;V	H,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn637(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a6;A	D,80a;B	G,D;A	84a,I;B D,(c);A I,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),F
K	40(F),$0;X	a7;a6:V	D,D
A D,r0+24(FP)
Y
a7:A	80a,G;J	G,G;R	a8;B	F,G;A	76a,H;V	D,D;U	aa;a8:B	32(F),I;B	88a,H;A	G,(I)(H*1);B	F,G;A	76a,H;a9:A$1,D;aa:A	H,80(G)
A D,r0+24(FP)
Y

TEXT ·Fn634(SB),$104-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(D),F;A	F,84a;T$-32,F;A	F,92a;A	F,80(D);A$24107920,I;B D,(c);A I,8a;O ·gcasmFwdFn16470(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a4;J	D,D;R	a0;B	F,D
A	l0+8(FP),I
V	F,F;A$2,M;A$1,H;A$22,N;A$8450000,S;A	F,P;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;A S,28a;A P,32a;O ·gcasmFwdFn11193(SB)
B	m+0(FP),G
K	40(G),$0;R	a4;V	D,D;U	a6;a0:A	D,88a;A	D,I;B	F,D
A	l1+12(FP),F
B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn16546(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a4;K	D,$1;X	a1;B	32(G),W;A	84a,P;E-16(P),Z
A	l1+12(FP),d
A	d,(W)(Z*1);T$-16,P;B	G,D
A	l0+8(FP),I
V	F,F;A$2,M;A$1,H;A$3,N;A$8655297,S;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;A S,28a;A P,32a;O ·gcasmFwdFn11193(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;U	a3;a1:B	G,D;A	88a,I
A	l2+16(FP),F
A$1,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn16545(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a4;K	D,$1;R	a2;A	88a,D;U	a6;a2:B	32(G),W;A	92a,P;A	P,Z
A	l2+16(FP),d
A	d,(W)(Z*1);B	G,D
A	l0+8(FP),I
V	F,F;A$2,M;A$1,H;A$3,N;A$9562564,S;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;A S,28a;A P,32a;O ·gcasmFwdFn11193(SB)
B	m+0(FP),D
K	40(D),$0;R	a4;a3:A	88a,I;B D,(c);A I,8a;O ·gcasmFwdFn16427(SB)
B	m+0(FP),F
K	40(F),$0;X	a5;a4:V	D,D
A D,r0+24(FP)
Y
a5:B	F,G;V	D,D;a6:A	84a,F;A	F,80(G)
A D,r0+24(FP)
Y

TEXT ·Fn6364(SB),$80-52
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B l4+24(FP),N
C l5+32(FP),S
C l6+36(FP),P
B l7+40(FP),W
B	32(D),G;A	80(D),H;A	H,52a;E-16(H),M;A	M,60a;A	M,80(D);T$-8,H;A$0,(G)(H*1);A	M,H;B	H,64a;B$0,(G)(H*1);B	·_consts+352(SB),H;E(H)(F*4),F;A	F,F;A(F)(G*1),I;A	I,56a;B D,(c);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,D
A	l6+36(FP),F
J	F,F;A$0,F;A$2,G;Aa	G,F
A	l1+12(FP),H
J	H,H;A$1,H;u	G,H;T	H,F
B	l7+40(FP),H
AW	H,H;A$0,H;Aa	G,H;T	H,F;A	60a,I;A	56a,M;A	D,H
B	m+0(FP),D
B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn6483(SB)
B	m+0(FP),D
K	40(D),$0;R	a3
A	l1+12(FP),G
J	G,G;X	a0;A	60a,I
A	l2+16(FP),F
A	l3+20(FP),M
B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn6484(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;a0:A	60a,I
B	l4+24(FP),F
B D,(c);A I,8a;B F,16a;O ·gcasmFwdFn6522(SB)
B	m+0(FP),D
K	40(D),$0;R	a3
B	l7+40(FP),G
AW	G,G;R	a1;B	32(D),G
A	l6+36(FP),H
J	H,H;U	a2;a1:A	60a,I;A$9187542,F;A$5,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn6484(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;A	60a,I
B	l7+40(FP),F
B D,(c);A I,8a;B F,16a;O ·gcasmFwdFn6521(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),G
A	l6+36(FP),H
J	H,H;a2:X	a5;A	60a,I;A$9277085,F;A$5,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn6484(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;A	60a,I
A	l5+32(FP),F
A	l6+36(FP),M
B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn6484(SB)
B	m+0(FP),G
K	40(G),$0;X	a4;a3:V	D,D
A D,r0+48(FP)
Y
a4:B	32(G),F;B	G,D;B	F,G;a5:B	64a,F;A(G)(F*1),F
A	l0+8(FP),I
A	I,I;A	F,(G)(I*1);A	52a,F;E-12(F),I;A(I)(G*1),G;A	F,80(D);A	G,D
A D,r0+48(FP)
Y

TEXT ·Fn6414(SB),$96-36
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),N
B	32(D),G;A	80(D),M;A	M,76a;E-80(M),H;A	H,80a;A	H,80(D);E-16(M),H;A	H,84a;B$0,(G)(H*1);E	28(I),H;A(H)(G*1),I;E-36(M),H;E-16(M),N;A	N,(G)(H*1);E-40(M),H;E-20(M),N;A	N,(G)(H*1);E-44(M),H;E-8(M),N;A	N,(G)(H*1);E-48(M),H;E-4(M),N;A	N,(G)(H*1);T$-48,M;A$8784294,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a1;K	D,$-1;R	a0;A$-1,D;U	a3;a0:B	32(G),P;A	76a,W;E-20(W),Z;A(Z)(P*1),Z;E-64(W),d;A	d,d;A	Z,(P)(d*1);E-4(W),Z;A(Z)(P*1),Z;A	80a,S;A	S,d;A	Z,(P)(d*1);E-8(W),Z;A(Z)(P*1),Z;E-76(W),d;A	Z,(P)(d*1);A	84a,Z;B(P)(Z*1),Z;T$-72,W;B	Z,(P)(W*1);B	G,D
A	l1+12(FP),I
A	l4+24(FP),F
A	l2+16(FP),M
A$9254436,H;A$8438506,N;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;A S,28a;O ·gcasmFwdFn6514(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;X	a2;a1:V	D,D
A D,r0+32(FP)
Y
a2:B	32(G),F
A	l3+20(FP),I
A	I,I;A	D,(F)(I*1);V	D,D;a3:A	76a,F;A	F,80(G)
A D,r0+32(FP)
Y

TEXT ·Fn6495(SB),$88-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
AI	AL,(D);K	F,$-1;R	a0;V	D,D;U	a3;a0:
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A$1,F;V	M,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn6486(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	aa;K	D,$-1;R	a1;V	D,D;U	a3;a1:
A	l1+12(FP),I
T$2,I;A	I,56a;B	G,D;B D,(c);A I,8a;O ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	aa;B	32(F),G
A	l1+12(FP),M
K	M,$-1;AS	a2;A	D,68a;V	I,I;U	a5;a2:E(M)(D*1),F;A	F,F;v$0,(G)(F*1);a3:
A D,r0+16(FP)
Y
a4:A	68a,D;B	G,F
A	l1+12(FP),M
A	S,I;B	H,G;a5:A	I,64a
A	l0+8(FP),H
A	H,H;B	H,72a;A(G)(H*1),G;E(I)(D*1),H;A	M,N;r	I,N;E	2(N),M;B	F,D;A	G,I;A	H,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11211(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	aa;B	32(G),H;J	D,D;AR	a6
A	l0+8(FP),N
E	196(N),S;T	D,(H)(S*1);U	a7;a6:AS	a8;A	D,60a;B	72a,F;A(F)(H*1),I;B	G,D;B D,(c);A I,8a;O ·gcasmFwdFn11213(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	aa;B	32(F),G;J	D,D;R	a9;A	60a,D
A	l0+8(FP),N
B	G,H;B	F,G;a7:A	64a,S;T	D,S;A	56a,P;K	P,S;AO	a4;A	68a,D
A	l1+12(FP),M
B	H,G;U	a2;a8:B	G,F;B	H,G;a9:k	·_consts+360(SB),G;A(G),I;B	F,D;A$8512405,F;V	M,M;B D,(c);A I,8a;A F,12a;B M,16a;O ·gcasmFwdFn11970(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;R	aa;A	68a,I;B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;R	aa;V	D,D
A D,r0+16(FP)
Y
aa:V	D,D
A D,r0+16(FP)
Y

TEXT ·Fn6540(SB),$96-36
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),N
A	80(D),I;A	I,76a;E-32(I),G;A	G,80(D);K	N,$-559038242;X	a4;J	N,N;X	a0;A	F,I;A	M,F;A	H,M;A$1,H;A$2,N;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn6498(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;R	a5;A	76a,F;U	a7;a0:
A	F,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
E-4(I),F;A	M,I;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn6501(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a5;B	32(G),N;J	D,D;R	a1;A	76a,F;E-16(F),H;A$2,(N)(H*1);A$-1,D;U	a2;a1:A	D,84a;A	76a,H;E-4(H),S;A(S)(N*1),M;T$-24,H
A	l2+16(FP),I
A	D,F;B	G,D;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn6502(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;A	84a,I;B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;B	32(D),N;A	76a,F;B	D,G;V	D,D;a2:
A	l2+16(FP),H
T$148,H;g(N)(H*1),H;J	H,H;R	a3;E-16(F),I;A(N)(I*1),I
A	l1+12(FP),H
E	8(H),M;A	I,(N)(M*1);E-24(F),I;B(N)(I*1),I;A	H,H;B	I,(N)(H*1);U	a7;a3:A	D,80a
A	l3+20(FP),H
A	H,H;A(N)(H*1),I;T$-24,F;B	G,D;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn13302(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a5;A	76a,F;A	80a,D;U	a7;a4:A	G,I;A	I,N;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn6496(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;X	a6;a5:V	D,D
A D,r0+32(FP)
Y
a6:A	76a,F;a7:A	F,80(G)
A D,r0+32(FP)
Y

TEXT ·Fn6543(SB),$96-36
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),N
A	80(D),I;A	I,76a;E-32(I),G;A	G,80(D);K	N,$-559038242;X	a4;J	N,N;X	a0;A	F,I;A	M,F;A	H,M;V	H,H;A	H,N;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn6498(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;R	a5;A	76a,F;U	a7;a0:
A	F,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
E-4(I),F;A	M,I;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn6501(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a5;B	32(G),N;J	D,D;R	a1;A	76a,F;E-16(F),H;A$2,(N)(H*1);A$-1,D;U	a2;a1:A	D,84a;A	76a,H;E-4(H),S;A(S)(N*1),M;T$-24,H
A	l2+16(FP),I
A	D,F;B	G,D;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn6502(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;A	84a,I;B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;B	32(D),N;A	76a,F;B	D,G;V	D,D;a2:
A	l2+16(FP),H
T$148,H;g(N)(H*1),H;J	H,H;R	a3;E-16(F),I;A(N)(I*1),I
A	l1+12(FP),H
E	8(H),M;A	I,(N)(M*1);E-24(F),I;B(N)(I*1),I;A	H,H;B	I,(N)(H*1);U	a7;a3:A	D,80a
A	l3+20(FP),H
A	H,H;A(N)(H*1),I;T$-24,F;B	G,D;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn13302(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a5;A	76a,F;A	80a,D;U	a7;a4:A	G,I;A	I,N;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn6496(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;X	a6;a5:V	D,D
A D,r0+32(FP)
Y
a6:A	76a,F;a7:A	F,80(G)
A D,r0+32(FP)
Y

TEXT ·Fn7024(SB),$64-24
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(D),G;B	·_consts+368(SB),N;T	M,N;A(G)(N*1),N;K	N,$43;R	a3;E	8(H),N;g(N)(G*1),N;J	N,N;X	a2;A	M,N;A(N)(G*1),N;T$148,N;g(N)(G*1),N;K	N,$1;X	a0;A	H,F;A(G)(F*1),I;B D,(c);A I,8a;O ·gcasmFwdFn13668(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a5;B	32(F),G
A	l1+12(FP),H
T$8,H;J	D,D;A$2,M;A$3,N;u	N,M;A	M,(G)(H*1);U	a1;a0:
A	M,l2+16(FP)
A	H,F;A(G)(F*1),I;B D,(c);A I,8a;O ·gcasmFwdFn13668(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a5
A	l2+16(FP),I
T$81960,I;A	D,G;B	F,D;A	G,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn11567(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;B	32(D),G;B	D,F;a1:
A	l3+20(FP),H
A	H,H;A(G)(H*1),I;B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;R	a5
A	l3+20(FP),H
a2:A	H,I;B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;R	a5
Y
a3:V	I,I;A$1,F;A$9007929,M;A	I,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn10898(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;B	32(D),F
A	l3+20(FP),G
A	G,H;A(H)(F*1),M;E	9(M),N;Q(F)(N*1),N;J	N,N;X	a4;A	M,N;A(F)(N*1),S;A(S)(F*1),P;E-1(P),W;A	W,(F)(S*1);K	P,$1;R	a4;B	H,48a;A(N)(F*1),I;B D,(c);A I,8a;O ·gcasmFwdFn13802(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;B	32(D),F;B	48a,G;A(G)(F*1),M;a4:A	M,I;B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;R	a5
A	l3+20(FP),I
B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;X	a6;a5:
Y
a6:B	32(F),D
A	l1+12(FP),F
T$8,F;A$2,(D)(F*1)
Y

TEXT ·Fn7389(SB),$72-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),N;A	80(D),M;A	M,56a;E-16(M),S;A	S,80(D);E	28(I),S;A(S)(N*1),S;J	S,S;R	a4
A	F,l1+12(FP)
B	·_consts+376(SB),S;A(S)(N*1),S;K	S,$2;R	a3;E-8(M),H;B$-1,(N)(H*1);B	·_consts+384(SB),S;A(S)(N*1),S;J	S,S;R	a0;B	·_consts+408(SB),S;Q(N)(S*1),S;AE$0,S;AD	a2;a0:B	·_consts+392(SB),S;B	·_consts+400(SB),P;A(N)(P*1),P;T$24,P;k	N,P;C(P),P;B	64(D),W;B(S)(N*1),N;j	W,P;y	a8;B	56(D),S;AA$4,P;B(S)(P*1),W;B	8(S)(P*1),G;B	Ty14(SB),I;j	W,I;R	a7;A	H,60a;B(G),H;T$-8,M;A$27996956,I;B	N,F;n$-24;O	H;n$24
B	m+0(FP),H
K	40(H),$0;R	a6;B	32(H),D;A	60a,F;B(F)(D*1),F;AW	F,F;AS	a1
A	l1+12(FP),G
E	8(G),I;A$4,(D)(I*1);A	G,G;B	F,(D)(G*1);B	H,D;A	56a,M;U	a5;a1:
A	l1+12(FP),F
A	56a,M;B	D,N;B	H,D;a2:T$8,F;A$2,(N)(F*1);U	a5;a3:V	I,I;A$2,F;A$8737136,M;A	I,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn10898(SB)
B	m+0(FP),G
K	40(G),$0;R	a6;B	32(G),D
A	l1+12(FP),F
T$8,F;A$2,(D)(F*1);B	G,D;A	56a,M;U	a5;a4:B D,(c);O ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;R	a6;B	F,D;A	56a,M;a5:A	M,80(D)
Y
a6:
Y
a7:B	W,D;B	Ty1(SB),F;O	Tsig(SB);a8:O	Tbnd(SB);AP	D,D

TEXT ·Fn7633(SB),$88-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	F,H;B	H,72a;A(H)(G*1),N;J	N,N;R	a0;B D,(c);O ·gcasmFwdFn11434(SB);C 8a,D
B	m+0(FP),F
K	40(F),$0;R	a1;B	32(F),G;B	72a,H;A	D,(G)(H*1)
A	l0+8(FP),I
A	D,N;B	F,D;a0:A	N,N;B$0,(G)(N*1);E	44(I),N;A(N)(G*1),S;J	S,S;X	a2;A	N,68a;U	al;a1:
Y
a2:V	F,F;a3:A(G)(H*1),S;T$4,S;v$0,(G)(S*1);J	F,F;X	ad;E	12(F),P;A(G)(P*1),P;T$40,P;A(G)(P*1),P;A	P,W;Q(W)(G*1),W;J	W,W;R	a4;A$8879606,q;V	F,F;U	ab;a4:E	1(P),Z;A	W,F;A$8879606,M;A$4,d;U	a6;a5:t	Z;AF	d;A	q,M;a6:A	M,q;Q(q)(G*1),q;K	W,q;R	a9;J	q,q;X	a8;J	d,d;X	a7;A	Z,W;Q(W)(G*1),W;E	1(M),q;J	W,W;R	a5;V	W,W;U	aa;a7:A	M,q;U	aa;a8:A	M,q;U	aa;a9:A	M,q;aa:A	W,M;A	F,W;A	M,F;ab:A	q,Z;Q(Z)(G*1),Z;K	F,Z;X	ac;K	W,$49;R	ad;t	P;Q(P)(G*1),P;J	P,P;R	ad;ac:v$1,(G)(S*1);ad:A(G)(N*1),N;J	N,N;R	ah;ae:V	F,F;af:J	F,F;R	ag;A	F,56a;A$1,I;A$8882527,F;V	M,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13870(SB)
B	m+0(FP),D
K	40(D),$0;R	a1;B	32(D),G;A	56a,F
A	l0+8(FP),I
ag:E	12(F),H;A(G)(H*1),H;T$40,H;A(G)(H*1),H;E	8(I),N;A(N)(G*1),F;A	H,I;A$1,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn7621(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a1;B	32(G),F;B	72a,G;A(F)(G*1),G;A	D,(F)(G*1)
Y
ah:E	8(N),S;A(S)(G*1),S;J	S,S;X	aj;A	N,60a;A	S,I;A$8884994,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn37990(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;J	D,D;X	ai;B	G,D
A	l0+8(FP),I
A	60a,N;B	H,G;B	72a,H;U	aj;ai:A	60a,N;E	36(N),S;A(S)(H*1),S;J	S,S;X	ak;B	G,D
A	l0+8(FP),I
B	H,G;B	72a,H;aj:T$24,N;A(G)(N*1),N;J	N,N;R	ah;U	ae;ak:B	G,D
A	l0+8(FP),I
A	N,F;B	H,G;B	72a,H;U	af;al:E	8(S),P;A(P)(G*1),P;J	P,P;X	an;A	S,64a;A	P,I;A$9023392,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn37990(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;J	D,D;X	am;B	G,D
A	l0+8(FP),I
A	68a,N;A	64a,S;B	H,G;B	72a,H;U	an;am:A	64a,N;E	36(N),S;A(S)(H*1),S;J	S,S;X	ao;B	G,D
A	l0+8(FP),I
A	N,S;B	H,G;B	72a,H;A	68a,N;an:T$24,S;A(G)(S*1),S;J	S,S;R	al;U	a2;ao:B	G,D
A	l0+8(FP),I
A	68a,N;B	H,G;A	64a,F;B	72a,H;U	a3

TEXT ·Fn7660(SB),$48-12
L
B m+0(FP),D
C l0+8(FP),I
AI	AL,(D);B D,(c);A I,8a;O ·gcasmFwdFn13313(SB)
B	m+0(FP),D
K	40(D),$0;R	a8;B	32(D),F
A	l0+8(FP),I
E	84(I),G;A(G)(F*1),G;J	G,G;X	a0;A	G,I;B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;R	a8;B	32(D),F
A	l0+8(FP),I
a0:E	80(I),G;A(G)(F*1),G;J	G,G;X	a1;A	G,I;B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;R	a8;B	32(D),F
A	l0+8(FP),I
a1:E	60(I),G;A(G)(F*1),H;J	H,H;X	a2;A	G,36a;A	H,I;B D,(c);A I,8a;O ·gcasmFwdFn13313(SB)
B	m+0(FP),D
K	40(D),$0;R	a8;B	32(D),F;A	36a,G;A(G)(F*1),I;B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;R	a8;B	32(D),F
A	l0+8(FP),I
a2:E	64(I),G;A(G)(F*1),H;J	H,H;X	a3;A	G,36a;A	H,I;B D,(c);A I,8a;O ·gcasmFwdFn13313(SB)
B	m+0(FP),D
K	40(D),$0;R	a8;B	32(D),F;A	36a,G;A(G)(F*1),I;B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;R	a8;B	32(D),F
A	l0+8(FP),I
a3:E	56(I),G;A(G)(F*1),H;J	H,H;X	a4;A	G,36a;A	H,I;B D,(c);A I,8a;O ·gcasmFwdFn13313(SB)
B	m+0(FP),D
K	40(D),$0;R	a8;B	32(D),F;A	36a,G;A(G)(F*1),I;B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;R	a8;B	32(D),F
A	l0+8(FP),I
a4:E	76(I),G;A(G)(F*1),H;J	H,H;X	a5;A	G,36a;A	H,I;B D,(c);A I,8a;O ·gcasmFwdFn13313(SB)
B	m+0(FP),D
K	40(D),$0;R	a8;B	32(D),F;A	36a,G;A(G)(F*1),I;B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;R	a8;B	32(D),F
A	l0+8(FP),I
a5:E	68(I),G;A(G)(F*1),H;J	H,H;X	a6;A	G,36a;A	H,I;B D,(c);A I,8a;O ·gcasmFwdFn13313(SB)
B	m+0(FP),D
K	40(D),$0;R	a8;B	32(D),F;A	36a,G;A(G)(F*1),I;B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;R	a8;B	32(D),F
A	l0+8(FP),I
a6:E	72(I),G;A(G)(F*1),F;J	F,F;X	a7;A	G,36a;A	F,I;B D,(c);A I,8a;O ·gcasmFwdFn13313(SB)
B	m+0(FP),D
K	40(D),$0;R	a8;B	32(D),F;A	36a,G;A(G)(F*1),I;B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;R	a8
A	l0+8(FP),I
a7:B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;X	a9;a8:
Y
a9:
Y

TEXT ·Fn7754(SB),$72-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	80(D),M;A	M,56a;E-16(M),H;A	H,80(D);E-4(M),N;A	N,60a;A$0,(G)(N*1);E	28(I),N;A(N)(G*1),I;A	H,N;E-4(M),S;A	S,(G)(N*1);A$9602890,F;A	H,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a5;K	D,$-1;X	a4;B	32(G),D
A	l0+8(FP),F
T$16,F;A(F)(D*1),I;E	80(I),H;B(D)(H*1),H;T$88,I;A(I)(D*1),I
A	l1+12(FP),M
E	8(M),N;A	I,(D)(N*1);A	M,I;B	H,(D)(I*1);A	60a,I;A(I)(D*1),I;J	I,I;X	a0;E	16(I),H;A(D)(H*1),H;J	H,H;R	a1;a0:A(F)(D*1),F;A$1,I;U	a3;a1:A(F)(D*1),F;E	80(F),H;A	I,(D)(H*1);E	4(I),H;Q(D)(H*1),H;AE$6,H;AD	a2;A$6,I;U	a3;a2:A	I,I;t(D)(I*1);A$262,I;a3:T$88,F;A	I,(D)(F*1);a4:A	56a,D;A	D,80(G)
Y
a5:
Y

TEXT ·Fn7833(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(D),G;A	80(D),H;E-16(H),N;A	N,80(D);A	I,I;A(G)(I*1),I;J	I,I;R	a0;T$8,F;A$1,(G)(F*1);U	a7;a0:A	I,S;g(S)(G*1),P;J	P,P;R	a1;T$8,F;A$1,(G)(F*1);U	a7;a1:
B	D,m+0(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	H,52a;A	N,56a;A	I,60a;B	S,64a;B D,(c);O ·gcasmFwdFn13254(SB);C 8a,D
B	m+0(FP),F
K	40(F),$0;R	a5;B	32(F),G
A	l1+12(FP),N
E	8(N),S;A$775,(G)(S*1);A	N,S;A	D,(G)(S*1);B	64a,S;g(S)(G*1),S;K	S,$1;X	a4;K	S,$2;X	a3;K	S,$3;R	a2;B	F,D;A	60a,I;A	N,F;A$23386576,M
A	l2+16(FP),H
B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn7832(SB)
B	m+0(FP),G
K	40(G),$0;R	a5;B	G,D;A	52a,H;U	a7;a2:A	56a,M;A	M,H;A	S,(G)(H*1);B	F,D
A	l2+16(FP),I
A$9032534,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn7834(SB)
B	m+0(FP),G
K	40(G),$0;R	a5;B	G,D;A	52a,H;U	a7;a3:B	F,D;A	60a,I;A	N,F;A$23386432,M
A	l2+16(FP),H
B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn7832(SB)
B	m+0(FP),G
K	40(G),$0;R	a5;B	G,D;A	52a,H;U	a7;a4:B	F,D;A	60a,I;A	N,F;A$23386336,M
A	l2+16(FP),H
B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn7832(SB)
B	m+0(FP),G
K	40(G),$0;X	a6;a5:
Y
a6:B	G,D;A	52a,H;a7:A	H,80(D)
Y

TEXT ·Fn7963(SB),$120-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	80(D),M;A	M,56a;E-16(M),H;A	H,80(D);E	28(I),N;A(N)(G*1),I;E-12(M),N;E-8(M),S;A	S,(G)(N*1);A	H,N;E-4(M),S;A	S,(G)(N*1);A$8635180,F;A	H,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a2;B	32(G),N;K	D,$-1;X	a1;A	56a,S;E-8(S),P;A(N)(P*1),P;K	P,$64;X	a0;B	·_consts+416(SB),S;A(S)(N*1),I;B	G,D;A$1,F;A$8840010,M;V	H,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn11514(SB)
B	m+0(FP),G
K	40(G),$0;R	a2;U	a4;a0:B	G,D;B D,(c);O ·gcasmFwdFn11440(SB);C 8a,D
B	m+0(FP),F
K	40(F),$0;R	a2;A	D,100a;B	32(F),G;E	16(D),H;A$32,(G)(H*1);E	8(D),H;B$0,(G)(H*1);A	D,H;B$94489280513,M;B	M,(G)(H*1);A	56a,H;T$-4,H;A(H)(G*1),G;A	G,92a;A	80(F),I;A	I,108a;E-896(I),H;A	H,104a;A	H,80(F);T$-48,I;A	I,88a;B	F,D;A	G,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn36966(SB);A	108a,I;T$-96,I;A	I,84a;A	92a,F;T$32,F
B	m+0(FP),D
B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn36966(SB);A	108a,I;T$-576,I;A	I,80a
B	m+0(FP),D
A	88a,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn36993(SB);A	108a,I;T$-736,I;A	I,76a
B	m+0(FP),D
A	84a,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn36993(SB);A	108a,I;T$-256,I;A	I,72a
B	m+0(FP),D
A	76a,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn36975(SB);A	108a,I;T$-416,I;A	I,96a
B	m+0(FP),D
A	80a,F;A	72a,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn36971(SB);A	108a,M;T$-296,M;A	M,68a
B	m+0(FP),D
A	104a,I;A	96a,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn36970(SB);A	108a,F;E-376(F),G;A	G,64a;E-336(F),M;A	M,60a;E-856(F),I
B	m+0(FP),D
A	G,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn36970(SB);A	108a,I;T$-816,I
B	m+0(FP),D
A	60a,F;A	68a,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn36970(SB);A	108a,I;T$-776,I
B	m+0(FP),D
A	96a,F;A	64a,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn36970(SB);A	100a,I;T$20,I
B	m+0(FP),D
A	104a,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn36991(SB)
B	m+0(FP),G
B	32(G),H;A	108a,M;A	M,80(G)
A	l1+12(FP),M
E	8(M),N;A$262,(H)(N*1);A	M,M;A	100a,N;A	N,(H)(M*1);E	52(N),M;v$0,(H)(M*1);U	a4;a1:B	·_consts+56(SB),F;A(F)(N*1),I;B	G,D;B D,(c);A I,8a;O ·gcasmFwdFn7880(SB)
B	m+0(FP),F
K	40(F),$0;X	a3;a2:
Y
a3:B	F,G;a4:A	56a,D;A	D,80(G)
Y

TEXT ·Fn7984(SB),$72-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	80(D),M;A	M,60a;E-48(M),H;A	H,80(D);E	28(I),N;A(N)(G*1),I;E-44(M),N;E-8(M),S;A	S,(G)(N*1);A	H,N;E-4(M),S;A	S,(G)(N*1);A$8635180,F;A	H,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a2;K	D,$-1;R	a0;B	G,F;A	60a,I;U	a4;a0:B	32(G),H;A	60a,I;E-4(I),N;A(N)(H*1),F;E-8(I),N;A(N)(H*1),M;T$-32,I;B	G,D;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn37033(SB);C 24a,D;J	D,D;X	a1
B	m+0(FP),D
B	32(D),G;k	·_consts+416(SB),G;A(G),I;A$1,F;A$8545462,M;V	H,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn11514(SB)
B	m+0(FP),G
K	40(G),$0;R	a2;B	G,F;A	60a,I;U	a4;a1:
B	m+0(FP),D
B D,(c);O ·gcasmFwdFn11438(SB);C 8a,D
B	m+0(FP),F
K	40(F),$0;X	a3;a2:
Y
a3:B	32(F),G;E	16(D),I;A$16,(G)(I*1);E	8(D),I;B$0,(G)(I*1);A	D,I;B$94489280513,H;B	H,(G)(I*1);E	36(D),I;v$0,(G)(I*1)
A	l1+12(FP),I
E	8(I),H;A$262,(G)(H*1);A	I,I;A	D,(G)(I*1);A	60a,I;E-32(I),H;B(H)(G*1),H;E	20(D),M;B	H,(G)(M*1);E-24(I),H;B(H)(G*1),H;T$28,D;B	H,(G)(D*1);a4:A	I,80(F)
Y

TEXT ·Fn8127(SB),$80-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;E	28(I),H;A(G)(H*1),H;J	H,H;R	a5
A	F,l1+12(FP)
E	16(I),H;A(H)(G*1),I;E-4144(I),H;A	H,H;A(H)(G*1),H;l$240,H;E-4168(I),M;J	H,H;X	a2;K	H,$32;X	a0;A	I,D;t(G)(D*1);E	8(F),D;A$776,(G)(D*1);A	F,D;A	I,(G)(D*1);U	a3;a0:A	I,68a;A	M,I;B D,(c);A I,8a;O ·gcasmFwdFn8125(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a6;K	D,$-1;X	a3;B	32(F),D;A	68a,F;T$-4152,F;A	F,F;A(F)(D*1),F
A	l1+12(FP),G
A	G,I;A	F,(D)(I*1);E	4(F),I;Q(D)(I*1),I;AE$6,I;AH	a1;A	F,F;t(D)(F*1);E	8(G),F;A$262,(D)(F*1)
Y
a1:E	8(G),F;A$6,(D)(F*1)
Y
a2:A	M,64a;A	M,I;B D,(c);A I,8a;O ·gcasmFwdFn8125(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a6;K	D,$-1;R	a4;a3:
Y
a4:B	F,D;V	I,I;A	64a,F;A	I,M;A	I,H
A	l1+12(FP),N
B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn8128(SB)
B	m+0(FP),G
K	40(G),$0;R	a6
Y
a5:B D,(c);O ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;X	a7;a6:
Y
a7:
Y

TEXT ·Fn8273(SB),$64-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;E	8(F),H;Q(H)(G*1),H;K	H,$4;R	a0;A	F,H;B(G)(H*1),H;U	a1;a0:
A	I,l0+8(FP)
A	F,I;B D,(c);A I,8a;O ·gcasmFwdFn8268(SB);B 16a,D
B	m+0(FP),F
K	40(F),$0;R	a6;B	32(F),G;B	·_consts+56(SB),H;A(G)(H*1),H;J	H,H;R	a4
A	l0+8(FP),I
B	D,H;B	F,D;a1:A	I,N;B(G)(N*1),N;j	N,H;y	a5;E	8(I),F;z$4,H;T(G)(F*1),H;E	9(H),F;Q(F)(G*1),F;J	F,F;X	a3;E	4(H),F;B$4294967296,M;B	M,(G)(F*1);A	H,F;A(G)(F*1),I;A$0,(G)(F*1);A	I,F;A(G)(F*1),H;E-1(H),M;A	M,(G)(F*1);K	H,$1;X	a2;E	4(I),F;A(F)(G*1),F;J$-1008,F;R	a4;B D,(c);A I,8a;O ·gcasmFwdFn13207(SB)
B	m+0(FP),F
K	40(F),$0;R	a6
Y
a2:B D,(c);A I,8a;O ·gcasmFwdFn13802(SB)
B	m+0(FP),F
K	40(F),$0;R	a6
Y
a3:E	8(H),D;A$1,(G)(D*1);A	H,D;B$0,(G)(D*1);a4:
Y
a5:B	·_consts+424(SB),H;A(H)(G*1),I;A$8961318,F;V	M,M;B D,(c);A I,8a;A F,12a;B M,16a;O ·gcasmFwdFn11970(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;X	a7;a6:
Y
a7:
Y

TEXT ·Fn8302(SB),$80-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	80(D),H;A	H,60a;E-32(H),N;A	N,80(D);E	28(I),S;A(G)(S*1),S;J	S,S;R	a4;E	16(I),M;A	M,S;A(S)(G*1),S;E-16(S),P;A	P,P;A(P)(G*1),I;E	20(I),P;A(P)(G*1),P;AE$0,P;AD	a0;A$9477748,F;U	a1;a0:AE$1,P;AD	a2;A$9478948,F;a1:B	·_consts+432(SB),H;A(G)(H*1),I;V	M,M;B D,(c);A I,8a;A F,12a;B M,16a;O ·gcasmFwdFn11970(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a6;U	a5;a2:
A	F,l1+12(FP)
A	N,68a;A	S,64a;A	N,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn8297(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a6;B	32(G),H;K	D,$-1;R	a3;B	·_consts+432(SB),N;A(H)(N*1),I;B	G,D;A$8695615,F;V	M,M;B D,(c);A I,8a;A F,12a;B M,16a;O ·gcasmFwdFn11970(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a6;U	a5;a3:A	64a,N;T$-12,N;A	N,N;A(N)(H*1),M;B	G,D
A	l1+12(FP),I
A	68a,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn8303(SB)
B	m+0(FP),D
K	40(D),$0;R	a6;A	68a,I;B D,(c);A I,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),D
K	40(D),$0;R	a6;A	60a,I;T$-16,I;B D,(c);A I,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),F
K	40(F),$0;R	a6;B	F,G;U	a5;a4:B D,(c);O ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;R	a6;B	F,G;a5:A	60a,D;A	D,80(G)
Y
a6:
Y

TEXT ·Fn850(SB),$48-12
L
B m+0(FP),D
C l0+8(FP),I
A	80(D),F;A	F,32a;T$-80,F;A	F,36a;A	F,80(D);B D,(c);O ·gcasmFwdFn9005(SB)
B	m+0(FP),D
K	40(D),$0;R	a0;B	32(D),G;A	32a,F;E-12(F),H;A$9066992,(G)(H*1);E-16(F),H;A$8467598,(G)(H*1);T$-16,F;A$2,I;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;R	a0;B	32(D),G;A	32a,F;E-28(F),H;A$9439302,(G)(H*1);E-32(F),H;A$8662022,(G)(H*1);T$-32,F;A$2,I;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;R	a0;B	32(D),G;A	32a,F;E-44(F),H;A$8894522,(G)(H*1);E-48(F),H;A$8658329,(G)(H*1);T$-48,F;A$2,I;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;R	a0;B	32(D),G;A	32a,F;E-60(F),H;A$9412154,(G)(H*1);E-64(F),H;A$8743502,(G)(H*1);T$-64,F;A$2,I;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;R	a0;B	32(D),G;A	32a,H;T$-76,H;A$9412154,(G)(H*1);A	36a,F;A	F,H;A$8743519,(G)(H*1);A$2,I;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;R	a0;B D,(c);O ·gcasmFwdFn9008(SB)
B	m+0(FP),D
K	40(D),$0;R	a0
A	l0+8(FP),I
B D,(c);A I,8a;O ·gcasmFwdFn11006(SB)
B	m+0(FP),F
K	40(F),$0;X	a1;a0:
Y
a1:A	32a,D;A	D,80(F)
Y

TEXT ·Fn8526(SB),$96-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(D),G;E	8(I),S;Q(S)(G*1),S;K	S,$6;R	a0;A	I,S;A(S)(G*1),S;V	I,I;U	a1;a0:
A	F,l1+12(FP)
B D,(c);A I,8a;O ·gcasmFwdFn13655(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a5;B	32(F),G
A	l1+12(FP),F
A	l2+16(FP),M
A	D,S;A	S,I
B	m+0(FP),D
a1:A	I,84a;E	8(F),P;Q(G)(P*1),P;K	P,$6;R	a2;A	F,P;A(G)(P*1),P;V	F,F;U	a3;a2:A	S,76a;A	F,I;B D,(c);A I,8a;O ·gcasmFwdFn13655(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a5;B	32(F),G
A	l2+16(FP),M
A	76a,S;A	D,P;A	P,F
B	m+0(FP),D
a3:A	F,80a;E	16(S),W;A(W)(G*1),F;E	16(P),W;A(W)(G*1),H;E	20(S),I;E	20(P),G;A	M,N;A	G,M;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn9360(SB);C 32a,D;A	D,72a
B	m+0(FP),G
B	32(G),S;A	84a,I;J	I,I;X	a4;E	4(I),F;Q(F)(S*1),F;AE$6,F;AH	a4;A	I,F;A(F)(S*1),H;E-1(H),M;A	M,(S)(F*1);K	H,$1;R	a4;B	G,D;B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;B	32(D),S;A	72a,D
B	m+0(FP),G
a4:A	80a,I;J	I,I;X	a7;E	4(I),F;Q(S)(F*1),F;AE$6,F;AH	a7;A	I,F;A(S)(F*1),H;E-1(H),M;A	M,(S)(F*1);K	H,$1;R	a7;B	G,D;B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;X	a6;a5:V	D,D
A D,r0+24(FP)
Y
a6:A	72a,D;a7:
A D,r0+24(FP)
Y

TEXT ·Fn8628(SB),$48-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
AI	AL,(D);B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn13685(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a8;B	32(G),F
A	l1+12(FP),G
E	8(G),I;Q(I)(F*1),I;K	I,$10;R	a0;A	G,G;A(G)(F*1),G;E	16(G),H;Q(H)(F*1),I;T$8,G;a0:Q	BL,I;K	I,$8;X	a1;A	D,G;U	a7;a1:K	D,$1;X	a2;A	D,G;U	a7;a2:A	G,G;A(G)(F*1),G;E	16(G),I;A(I)(F*1),I;T$19,I;Q(I)(F*1),I;AE$4,I;AH	a3;A$1,G;U	a7;a3:
A	l0+8(FP),I
E	8(I),H;Q(H)(F*1),H;K	H,$10;R	a4;A	I,M;A(M)(F*1),I;E	16(I),M;Q(M)(F*1),H;T$8,I;a4:Q	SIB,H;K	H,$8;X	a5;A$-1,G;U	a7;a5:A	I,I;A(I)(F*1),I;E	16(I),H;A(H)(F*1),H;T$19,H;Q(H)(F*1),F;AE$4,F;AH	a6;A$-1,G;U	a7;a6:K	I,G;A$1,F;A$-1,G;Aj	G,F;A$0,G;u	F,G;a7:A	G,D
A D,r0+16(FP)
Y
a8:V	D,D
A D,r0+16(FP)
Y

TEXT ·Fn8705(SB),$88-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	80(D),M;A	M,64a;E-16(M),H;A	H,80(D);E	28(I),N;A(G)(N*1),N;K	N,$1;R	a6;E	56(I),N;Q(G)(N*1),N;T$48,I;K	N,$4;R	a0;A	I,N;B(N)(G*1),N;E-8(M),S;B	N,(G)(S*1);U	a1;a0:A	H,72a;A	I,68a;E-8(M),F;A$1,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11526(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a9;J	D,D;X	a5;B	32(G),H;A	64a,S;E-8(S),P;B(P)(H*1),N;B	G,D;A	S,M;B	H,G;A	72a,H;a1:B$4294967296,S;j	N,S;AH	a2;A	H,N;A$-1,(G)(N*1);A$1,I;A$8446915,F;A	H,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11511(SB)
B	m+0(FP),G
K	40(G),$0;R	a9;U	a8;a2:A	80(D),I;A	I,76a;E-16(I),F;A	F,80(D);E-4(I),H;A$0,(G)(H*1);A	F,H;E-8(I),M;A	N,S;A$2251799814,P;Ak	P,S;Aw$51,S;AZ$1000000,S,P;r	P,N;AZ$1000,N,N;B	S,(G)(H*1);A	N,(G)(M*1);A	F,I;B D,(c);A I,8a;O ·gcasmFwdFn37735(SB);C 16a,D;J	D,D;X	a3
B	m+0(FP),F
B	32(F),G;k	·_consts+336(SB),G;A	D,(G);U	a4;a3:
B	m+0(FP),F
a4:A	76a,D;A	D,80(F);B	F,G;U	a8;a5:B	G,D;A$9,F;A$1,G;A	68a,I;U	a7;a6:A$1,I;A	I,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),D
K	40(D),$0;R	a9;A$1,F;V	G,G;V	I,I;a7:V	M,M;A	M,H;A	I,N;A	F,I;A	G,F;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),G
K	40(G),$0;R	a9;a8:A	64a,D;A	D,80(G)
Y
a9:
Y

TEXT ·Fn8718(SB),$56-8
L
B m+0(FP),D
A	80(D),G;A	G,36a;E-192(G),H;A	H,44a;B	32(D),M;A	H,80(D);A$-1,F;V	I,I;V	N,N;U	a1;a0:A	M,H;B	G,M;A	F,I;A	40a,N;A	36a,G;A	S,F;a1:K	F,$1;X	a2;B	·_consts+448(SB),N;A(M)(N*1),N;J	N,N;X	ab;B	·_consts+440(SB),N;E-176(G),S;A(M)(N*1),P;A	S,(M)(N*1);K	G,$180;X	a4;E-180(G),W;E-172(G),Z;A$1,(M)(Z*1);A	S,S;A	W,(M)(S*1);V	I,I;U	a3;a2:A	N,P;a3:J	I,I;R	aa;A	P,40a;B	·_consts+448(SB),G;A(M)(G*1),I;A$6648,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn13318(SB)
B	m+0(FP),D
B	32(D),G;K	40(D),$0;X	a9;B	48(D),H;K	44(D),$0;A$0,40(D);R	a7;A	44a,M;A	M,80(D);E	4(H),N;A	N,N;A	H,H;A(H)(G*1),I;E	4(I),H;A(H)(G*1),H;A(N)(G*1),F;J	H,H;X	a6;A	36a,N;K	N,$180;X	a6;E-180(N),S;A	I,P;A(P)(G*1),P;K	P,S;A$0,S;Ac	H,S;J	S,S;R	a0;U	a5;a4:O Hp13(SB);U	ae;a5:B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn14365(SB)
B	m+0(FP),G
K	40(G),$0;R	a8;O Hp13(SB);U	ad;a6:O Hp13(SB);U	ac;a7:A$1,40(D);a8:
Y
a9:A	40a,P;B	G,M;A	36a,G;aa:k	·_consts+440(SB),M;A	P,(M);ab:A	G,80(D)
Y
ac:U	ac;ad:U	ad;ae:U	ae

TEXT ·Fn8750(SB),$112-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;E	28(I),H;A(H)(G*1),H;K	H,$1;R	a8
A	F,l1+12(FP)
E	56(I),H;Q(G)(H*1),H;T$48,I;A	I,72a;K	H,$6;R	a0;A	I,H;A(H)(G*1),H;J	H,H;R	a1;V	I,I;U	a2;a0:A$1,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn11520(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	aa;J	D,D;X	a7;B	32(G),F;A	D,H;B	F,G
B	m+0(FP),D
a1:A	H,80a;E	16(H),F;A(G)(F*1),F;A	F,88a;E	20(H),I;B D,(c);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,D;A	88a,F;K	D,F;R	a6
B	m+0(FP),D
B	32(D),G
A	l1+12(FP),F
A	80a,I;a2:B	·_consts+456(SB),H;A(H)(G*1),H;J	H,H;X	a5;A	I,84a;E	8(I),N;B(N)(G*1),S;AW	S,S;R	a3;A	H,68a;A	N,92a;B D,(c);A I,8a;O ·gcasmFwdFn13772(SB);B 16a,D
B	m+0(FP),D
B	32(D),G;A	92a,F;B(F)(G*1),S
A	l1+12(FP),F
A	84a,I;A	68a,H;a3:E	16(H),N;A(G)(N*1),N;T$12,H;A(H)(G*1),H;AM	S,H;E(N)(H*4),H;A	H,H;A(H)(G*1),H;K	H,$-1;X	a4;E(N)(H*1),P;E	24(P),P;A	P,P;A(P)(G*1),P;T	N,H;K	I,P;X	ac;A	N,64a;B	S,96a;U	ad;a4:V	D,D;U	ab;a5:E	8(F),D;A$2,(G)(D*1)
Y
a6:
B	m+0(FP),G
a7:B	G,D;A$9,F;A$1,G;A$16,I;A	72a,H;U	a9;a8:A$1,I;A	I,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),D
K	40(D),$0;R	aa;A$1,F;V	G,G;V	I,I;V	H,H;a9:V	M,M;A	H,N;A	I,H;A	F,I;A	G,F;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),G
K	40(G),$0;R	aa
Y
aa:
Y
ab:T$8,F;J	D,D;A$2,D;A$3,I;u	I,D;A	D,(G)(F*1)
Y
ac:A	H,D;U	ab;ad:E	16(H),W;B(G)(W*1),W;j	W,S;R	ae;J	P,P;X	ae;E	16(P),W;A(G)(W*1),M;E	16(I),W;A(G)(W*1),W;K	W,M;R	ae;A	H,76a;E	20(P),G;E	20(I),F;A	G,I;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn37983(SB);C 24a,D
B	m+0(FP),G
B	32(G),H;J	D,D;X	ag;B	G,D
A	l1+12(FP),F
A	84a,I;A	64a,N;B	96a,S;B	H,G;A	76a,H;ae:T$12,H;A(H)(G*1),H;K	H,$-1;X	af;E(H)(N*1),P;E	24(P),P;A	P,P;A(G)(P*1),P;T	N,H;K	I,P;R	ad;U	ac;af:V	D,D;U	ab;ag:
A	l1+12(FP),F
B	H,G;A	76a,H;U	ac

TEXT ·Fn879(SB),$80-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;E	28(I),H;A(G)(H*1),H;K	H,$2;AD	a6
A	F,l1+12(FP)
J	H,H;R	a0;V	N,N;U	a3;a0:E	56(I),H;Q(G)(H*1),H;K	H,$3;R	a1;A$1,N;U	a3;a1:K	H,$2;R	a2;V	N,N;U	a3;a2:T$48,I;A	I,68a;A$1,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn11523(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a8;K	D,$2;X	a5;B	32(G),H;J	D,D;AU	R8B;Q	R8B,N;B	G,D
A	l1+12(FP),F
B	H,G;a3:k	·_consts+32(SB),G;A(G),G;A	F,I;A	G,F;A	N,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn917(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a8;J	D,D;R	a4;B	G,D;V	I,I;A$2,F;A$8945727,M;A	I,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn10898(SB)
B	m+0(FP),G
K	40(G),$0;R	a8;B	32(G),D
A	l1+12(FP),F
T$8,F;A$2,(D)(F*1);a4:
Y
a5:B	G,D;A$9,F;A$1,G;A$2,I;A	68a,H;U	a7;a6:V	I,I;A$1,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),D
K	40(D),$0;R	a8;A$1,F;V	G,G;V	I,I;V	H,H;a7:V	M,M;A	H,N;A	I,H;A	F,I;A	G,F;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),G
K	40(G),$0;R	a8
Y
a8:
Y

TEXT ·Fn8818(SB),$80-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;E	28(I),S;A(S)(G*1),S;K	S,$1;R	a3;E	56(I),S;Q(G)(S*1),S;E	48(I),P;K	S,$9;R	a2
A	F,l1+12(FP)
B	·_consts+464(SB),H;A(H)(G*1),H;A	P,N;A(N)(G*1),N;E	16(N),S;A(S)(G*1),S;K	H,S;X	a0;B	·_consts+472(SB),H;A(H)(G*1),H;K	H,S;R	a1;a0:E	20(N),F;A(F)(G*1),F;A	F,64a;B D,(c);O ·gcasmFwdFn11185(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;A	64a,I;B D,(c);A I,8a;O ·gcasmFwdFn11213(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a5;B	32(F),G
A	l1+12(FP),H
T$8,H;J	D,D;A$2,M;A$3,N;u	N,M;A	M,(G)(H*1);B	F,D;A	64a,I;B D,(c);A I,8a;O ·gcasmFwdFn11188(SB)
B	m+0(FP),F
K	40(F),$0;R	a5
Y
a1:A	P,68a;A$1,I;A$8987137,F;V	M,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11510(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;B	32(D),G;A	68a,P;a2:k	·_consts+56(SB),G;K(G),$0;A$9,G;A$1,S;u	S,G;A$14,S;A$0,M;u	M,S;A$1,F;U	a4;a3:A$1,I;A	I,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;V	M,M;A$1,G;V	F,F;V	S,S;V	P,P;a4:A	G,I;A	S,H;A	P,N;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),G
K	40(G),$0;R	a5
Y
a5:
Y

TEXT ·Fn8984(SB),$96-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
AI	AL,(D);V	F,F;V	M,M;B D,(c);A I,8a;B F,16a;A M,24a;O ·gcasmFwdFn11225(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;R	a3;J	D,D;X	a0;V	D,D;U	a4;a0:B	G,D
A	l0+8(FP),I
B D,(c);A I,8a;O ·gcasmFwdFn11218(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a3;J	D,D;X	a1;V	D,D;U	a4;a1:B	F,D
A	l0+8(FP),I
B D,(c);A I,8a;O ·gcasmFwdFn11218(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a3;J	D,D;AS	a2;AE$7,D;AH	a1;V	D,D;U	a6;a2:V	D,D;U	a4;a3:V	D,D
A D,r0+24(FP)
Y
a4:
A D,r0+24(FP)
Y
a5:A	H,D;a6:A	D,80a;B	F,D
A	l0+8(FP),I
B D,(c);A I,8a;O ·gcasmFwdFn11218(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a3;J	D,D;AS	a8;A	D,G;l$127,D;A	80a,H;z$7,H;AM	D,H;K	H,$2048;AT	a7;AE$7,G;AH	a5;A	H,84a;V	D,D;U	aa;a7:V	D,D;U	a4;a8:V	D,D;U	a4;a9:A	H,D;aa:A	D,76a;B	F,D
A	l0+8(FP),I
B D,(c);A I,8a;O ·gcasmFwdFn11218(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a3;J	D,D;AS	af;A	D,G;l$127,D;A	76a,H;z$7,H;AM	D,H;K	H,$2048;AT	ae;AE$7,G;AH	a9;A	84a,G;J	G,G;R	ab;V	D,D;U	a4;ab:J	H,H;R	ac;V	D,D;U	a4;ac:
A	l2+16(FP),I
J	I,I;X	ad;A$15,D;U	a4;ad:B	32(F),F
A	l1+12(FP),I
A	I,I;A(F)(I*1),I;E	4(I),M;A	H,(F)(M*1);A	I,I;A	G,(F)(I*1);A$15,D;U	a4;ae:V	D,D;U	a4;af:V	D,D;U	a4

TEXT ·Fn9022(SB),$88-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	80(D),H;A	H,68a;E-16(H),N;A	N,80(D);E-8(H),N;A$4294967295,S;B	S,(G)(N*1);E	28(I),S;A(G)(S*1),S;K	S,$2;AD	a4
A	F,l1+12(FP)
J	S,S;R	a0;A$4294967295,M;U	a2;a0:E	56(I),S;Q(G)(S*1),S;T$48,I;K	S,$4;R	a1;A	I,M;B(M)(G*1),M;B	M,(G)(N*1);U	a2;a1:A	N,76a;A	I,72a;E-8(H),F;A$1,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11526(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a7;J	D,D;X	a3;B	32(G),F;A	76a,H;B(H)(F*1),M;B	G,D;a2:B	M,I;B D,(c);A I,8a;O ·gcasmFwdFn8766(SB)
B	m+0(FP),F
K	40(F),$0;R	a7;B	32(F),D
A	l1+12(FP),G
T$8,G;A$3,(D)(G*1);U	a6;a3:B	G,D;A$9,F;A$1,G;A	72a,I;U	a5;a4:V	I,I;A$1,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),D
K	40(D),$0;R	a7;A$1,F;V	G,G;V	I,I;a5:V	M,M;A	M,H;A	I,N;A	F,I;A	G,F;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),G
K	40(G),$0;R	a7;B	G,F;a6:A	68a,D;A	D,80(F)
Y
a7:
Y

TEXT ·Fn9150(SB),$32-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
E	28(I),G;k	32(D),G;K(G),$0;X	a0;B D,(c);O ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;R	a1
Y
a0:
A	F,l1+12(FP)
B D,(c);O ·gcasmFwdFn11079(SB);C 8a,D
B	m+0(FP),F
K	40(F),$0;X	a2;a1:
Y
a2:B	32(F),G;B	·_consts+480(SB),I;B(G)(I*1),H;j	H,$-1;X	a3;B	·_consts+488(SB),M;B(G)(M*1),M;j	M,$-1;R	a5;a3:J	D,D;X	a4;E	28(D),F;A(F)(G*1),F;B	F,(G)(I*1);E	32(D),I;A(I)(G*1),I;B	·_consts+488(SB),H;B	I,(G)(H*1);E	8(D),I;B(I)(G*1),I;B	·_consts+496(SB),H;B	I,(G)(H*1);T$88,D;B(D)(G*1),D;B	·_consts+504(SB),I;B	D,(G)(I*1);U	a6;a4:B	F,D;B D,(c);O ·gcasmFwdFn14085(SB);C 8a,D
B	m+0(FP),F
B	32(F),G;k	·_consts+480(SB),G;A	D,I;B	I,(G);B	F,D;B D,(c);O ·gcasmFwdFn14086(SB);C 8a,D
B	m+0(FP),F
B	32(F),G;B	·_consts+488(SB),F;A	D,I;B	I,(G)(F*1);B	·_consts+480(SB),F;B(G)(F*1),H;a5:AW	H,H;AS	a7;B	H,F;a6:
A	l1+12(FP),D
E	8(D),I;A$4,(G)(I*1);A	D,D;B	F,(G)(D*1)
Y
a7:
A	l1+12(FP),D
T$8,D;A$2,(G)(D*1)
Y

TEXT ·Fn9153(SB),$32-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
E	28(I),G;k	32(D),G;K(G),$0;X	a0;B D,(c);O ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;R	a1
Y
a0:
A	F,l1+12(FP)
B D,(c);O ·gcasmFwdFn11079(SB);C 8a,D
B	m+0(FP),F
K	40(F),$0;X	a2;a1:
Y
a2:B	32(F),G;B	·_consts+480(SB),I;B(I)(G*1),H;j	H,$-1;X	a3;B	·_consts+488(SB),H;B(G)(H*1),H;j	H,$-1;R	a5;a3:J	D,D;X	a4;E	28(D),F;A(F)(G*1),F;B	F,(G)(I*1);E	32(D),F;A(F)(G*1),F;B	·_consts+488(SB),I;B	F,(G)(I*1);E	8(D),F;B(F)(G*1),F;B	·_consts+496(SB),I;B	F,(G)(I*1);T$88,D;B(D)(G*1),D;B	·_consts+504(SB),I;B	D,(G)(I*1);U	a6;a4:B	F,D;B D,(c);O ·gcasmFwdFn14085(SB);C 8a,D
B	m+0(FP),F
B	32(F),G;k	·_consts+480(SB),G;A	D,I;B	I,(G);B	F,D;B D,(c);O ·gcasmFwdFn14086(SB);C 8a,D
B	m+0(FP),F
B	32(F),G;B	·_consts+488(SB),F;A	D,I;B	I,(G)(F*1);a5:B	·_consts+496(SB),D;B(G)(D*1),F;a6:AW	F,F;AN	a7
A	l1+12(FP),D
T$8,D;A$2,(G)(D*1)
Y
a7:
A	l1+12(FP),D
E	8(D),I;A$4,(G)(I*1);A	D,D;B	F,(G)(D*1)
Y

TEXT ·Fn9154(SB),$32-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
E	28(I),G;k	32(D),G;K(G),$0;X	a0;B D,(c);O ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;R	a1
Y
a0:
A	F,l1+12(FP)
B D,(c);O ·gcasmFwdFn11079(SB);C 8a,D
B	m+0(FP),F
K	40(F),$0;X	a2;a1:
Y
a2:B	32(F),G;B	·_consts+480(SB),I;B(I)(G*1),H;j	H,$-1;X	a3;B	·_consts+488(SB),H;B(G)(H*1),H;j	H,$-1;R	a5;a3:J	D,D;X	a4;E	28(D),F;A(F)(G*1),F;B	F,(G)(I*1);E	32(D),F;A(F)(G*1),F;B	·_consts+488(SB),I;B	F,(G)(I*1);E	8(D),F;B(F)(G*1),F;B	·_consts+496(SB),I;B	F,(G)(I*1);T$88,D;B(D)(G*1),D;B	·_consts+504(SB),F;B	D,(G)(F*1);U	a6;a4:B	F,D;B D,(c);O ·gcasmFwdFn14085(SB);C 8a,D
B	m+0(FP),F
B	32(F),G;k	·_consts+480(SB),G;A	D,I;B	I,(G);B	F,D;B D,(c);O ·gcasmFwdFn14086(SB);C 8a,D
B	m+0(FP),F
B	32(F),G;B	·_consts+488(SB),F;A	D,I;B	I,(G)(F*1);a5:B	·_consts+504(SB),F;B(G)(F*1),D;a6:AW	D,D;AN	a7
A	l1+12(FP),D
T$8,D;A$2,(G)(D*1)
Y
a7:
A	l1+12(FP),F
E	8(F),I;A$4,(G)(I*1);A	F,F;B	D,(G)(F*1)
Y

TEXT ·Fn9249(SB),$88-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;E	28(I),H;A(G)(H*1),H;K	H,$2;R	a7
A	F,l1+12(FP)
E	56(I),H;Q(H)(G*1),H;E	48(I),M;K	H,$6;R	a0;A	M,H;A(H)(G*1),H;U	a2;a0:
A	I,l0+8(FP)
A	M,76a;A	M,I;A$1,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn11520(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a9;J	D,D;R	a1;A$1,D;A	76a,F;U	a6;a1:B	32(G),H
A	l1+12(FP),F
A	l0+8(FP),I
B	H,G;A	D,H
B	m+0(FP),D
a2:E	72(I),M;Q(M)(G*1),M;T$64,I;K	M,$6;R	a3;A	I,M;A(G)(M*1),G;U	a4;a3:A	I,72a;A	H,68a;A$2,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn11520(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a9;J	D,D;X	a5;A	68a,H;A	D,G
B	m+0(FP),D
a4:E	20(H),I;E	20(G),F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn14222(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a9;B	32(G),F
A	l1+12(FP),G
E	8(G),I;A$4,(F)(I*1);A	G,G;C	D,D;B	D,(F)(G*1)
Y
a5:A$2,D;A	72a,F;a6:A$9,I;A$4,H;U	a8;a7:A$2,I;A	I,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),D
K	40(D),$0;R	a9;B	D,G;A$1,I;V	D,D;V	H,H;V	F,F;a8:V	M,M;A	F,N;A	D,F;B	G,D;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),G
K	40(G),$0;R	a9
Y
a9:
Y

TEXT ·Fn9413(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;J	F,F;X	a0;A	I,D;A	D,H;U	a3;a0:A	I,D;a1:A	I,F;v$0,(G)(F*1);r	D,I;A	I,D
A D,r0+16(FP)
Y
a2:t	I;A	F,H;A	N,F;a3:A	I,M;E-1(F),N;Q(G)(M*1),M;K	N,$2;AH	a4;K	M,$37;R	a4;E	1(I),S;Q(S)(G*1),S;E-48(S),P;A	S,W;AM$32,S;T$-97,S;K	P,$10;Ar	R10B;Q	R10B,P;K	S,$6;Ar	R9B;Q	R9B,S;AM	S,P;J	P,P;X	a4;E	2(I),S;Q(S)(G*1),S;E-48(S),P;A	S,Z;AM$32,S;T$-97,S;K	P,$10;Ar	R10B;Q	R10B,P;K	S,$6;Ar	R9B;Q	R9B,S;AM	S,P;J	P,P;R	a5;a4:A	H,F;v	DIB,(G)(F*1);U	a6;a5:A	Z,M;s$6,Z;E(Z)(Z*8),S;l$15,M;A	W,P;s$6,W;E(W)(W*8),W;T	W,P;z$4,P;AM	M,P;E(P)(S*1),M;A	H,S;v	DIB,(G)(S*1);T$2,I;E-3(F),N;a6:E	1(H),F;J	N,N;R	a2;A	F,I;U	a1

TEXT ·Fn9444(SB),$56-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;E	9(F),H;Q(G)(H*1),H;J	H,H;X	a4;A	I,H;A(H)(G*1),M;J	M,M;X	a4
A	F,l1+12(FP)
B	H,40a;T$8,M;A(G)(M*1),M;J	M,M;X	a0;A	M,N;B(N)(G*1),N;j	N,$255;AS	a3;a0:
B	D,m+0(FP)
A$4096,I;B D,(c);A I,8a;O ·gcasmFwdFn11454(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a5;B	32(F),F;E	8(D),G;A$0,(F)(G*1);A	D,G;B$0,(F)(G*1);B	40a,G;A(G)(F*1),G;E	4(G),I;A(F)(I*1),H;J	H,H;R	a1;A	D,(F)(I*1);U	a2;a1:E	8(G),I;A(F)(I*1),I;T$8,I;A	D,(F)(I*1);a2:T$8,G;A	D,(F)(G*1);B	F,G;A	D,M;V	N,N
A	l1+12(FP),F
a3:A	M,D;Ad	1(N),I;B	I,(G)(D*1);z$4,N;E(N)(M*1),D;E	24(D),D;A	F,I;T$8,F;A	D,D;B$0,(G)(D*1);B(G)(I*1),I;A(F)(G*1),F;A	F,(G)(D*1);E(N)(M*1),D;E	16(D),D;A	D,D;B	I,(G)(D*1);a4:
Y
a5:
Y

TEXT ·Fn9508(SB),$72-32
L
B m+0(FP),D
C l0+8(FP),I
B l1+16(FP),F
AI	AL,(D);V	F,F;A$40,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn14139(SB)
B	m+0(FP),D
B	32(D),G
A	l0+8(FP),I
E	8(I),H;B(H)(G*1),H;j	H,$40;AD	a0;B$-1,H;U	aa;a0:E	16(I),N;B(N)(G*1),S;E-8(I),P;A	P,P;B(P)(G*1),G;j	G,S;AD	a1;B$-1,H;U	aa;a1:j	S,H;AT	a2;B$-1,H;U	aa;a2:SUBQ	H,S;j	S,$32;AD	a3;B$-1,H;U	aa;a3:A	N,52a;U	a5;a4:B	G,H;a5:B	H,56a;B	H,F;A$24,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn14139(SB)
B	m+0(FP),D
B	32(D),G
A	l0+8(FP),I
B	56a,H;E(H)(I*1),N;E	16(N),N;A	N,N;B(N)(G*1),N;E(H)(I*1),S;j	N,$32;AH	a9;A	52a,P;B(P)(G*1),W;B	W,Z;SUBQ	H,W;j	N,W;AT	a8;E(H)(I*1),W;E	8(W),W;A	W,W;Ad-24(N),d;B(W)(G*1),W;j	W,d;AT	a7;A	S,S;B(S)(G*1),G
B	l1+16(FP),S
j	G,S;X	aa;Ad(H)(N*1),G;j	Z,G;y	a6;SUBQ	G,Z;j	Z,$32;AD	a4;B$-1,H;U	aa;a6:B$-1,H;U	aa;a7:B$-1,H;U	aa;a8:B$-1,H;U	aa;a9:B$-1,H;aa:B	H,D
B D,r0+24(FP)
Y

TEXT ·Fn970(SB),$56-12
L
B m+0(FP),D
C l0+8(FP),I
A	80(D),F;A	F,36a;T$-48,F;A	F,44a;A	F,80(D);B D,(c);O ·gcasmFwdFn960(SB);C 8a,D
B	m+0(FP),F
K	40(F),$0;R	a1;A	D,40a;B	F,D;B D,(c);O ·gcasmFwdFn9005(SB)
B	m+0(FP),D
K	40(D),$0;R	a1;B	32(D),G;A	36a,F;E-12(F),H;A$9066992,(G)(H*1);E-16(F),H;A$8466303,(G)(H*1);T$-16,F;A$2,I;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;R	a1;B	32(D),G;A	36a,F;E-28(F),H;A$9396407,(G)(H*1);E-32(F),H;A$8741372,(G)(H*1);T$-32,F;A$2,I;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;R	a1;B	32(D),G;A	36a,H;T$-44,H;A	40a,M;T$20,M;A	M,(G)(H*1);A	44a,F;A	F,H;A$8742296,(G)(H*1);A$2,I;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;R	a1;B D,(c);O ·gcasmFwdFn9008(SB)
B	m+0(FP),D
K	40(D),$0;R	a1;B	32(D),F;A	40a,I;E	4(I),G;A(G)(F*1),G;AE$6,G;AH	a3;A	I,H;A(H)(F*1),M;E-1(M),N;A	N,(F)(H*1);K	M,$1;R	a3;AE$7,G;AD	a0;B D,(c);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
U	a3;a0:B D,(c);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;X	a2;a1:
Y
a2:B	F,D;a3:A	36a,F;A	F,80(D)
Y

TEXT ·Fn9720(SB),$88-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(D),G;E	36(I),H;A(H)(G*1),H;J	H,H;R	a1;E	44(I),F;A(G)(F*1),F;J	F,F;X	a0;B	·_consts+16(SB),F;A(F)(G*1),F;U	a3;a0:A$1,F;U	a4;a1:E	32(I),N;A(N)(G*1),N;K	H,$1;R	a2;A	N,I;Q(I)(G*1),I;B	·_consts+512(SB),H;E(H)(I*4),I;A	I,I;A(I)(G*1),F;U	a3;a2:
B	D,m+0(FP)
A	M,l2+16(FP)
A	H,68a;A	N,60a;A	H,I;A$1,F;A$24,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11465(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a5;A	D,64a;B	32(G),H;B	H,72a;E	16(D),N;A	68a,M;A	M,(H)(N*1);E	8(D),N;B$0,(H)(N*1);A	D,N;B$94489280513,S;B	S,(H)(N*1);E	20(D),I;B	G,D;A	60a,F;B D,(c);A I,8a;A F,12a;A M,16a;O Hp12(SB);A	68a,G;A	64a,D;E(D)(G*1),G;E	20(G),G;A	G,G;B	72a,H;v$0,(H)(G*1)
A	l2+16(FP),M
B	H,G;A	D,F;a3:A	M,I;A	F,(G)(I*1);T$4,F;Q(F)(G*1),F;J$64,F;A$262,F;A$6,I;u	I,F;a4:E	8(M),I;A	F,(G)(I*1);V	D,D
A D,r0+24(FP)
Y
a5:V	D,D
A D,r0+24(FP)
Y

TEXT ·Fn9721(SB),$88-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(D),G;E	44(I),H;A(H)(G*1),H;E	36(I),N;A(N)(G*1),N;AM	H,N;J	N,N;X	a4;E	40(I),N;A(N)(G*1),N;K	H,$2;AD	a1;J	H,H;R	a0;B	·_consts+16(SB),F;A(F)(G*1),F;U	a2;a0:A	N,I;Q(I)(G*1),I;B	·_consts+512(SB),H;E(H)(I*4),I;A	I,I;A(I)(G*1),F;U	a2;a1:
B	D,m+0(FP)
A	M,l2+16(FP)
A	H,68a;A	N,60a;A	H,I;A$1,F;A$24,M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11465(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a3;A	D,64a;B	32(G),H;B	H,72a;E	16(D),N;A	68a,M;A	M,(H)(N*1);E	8(D),N;B$0,(H)(N*1);A	D,N;B$94489280513,S;B	S,(H)(N*1);E	20(D),I;B	G,D;A	60a,F;B D,(c);A I,8a;A F,12a;A M,16a;O Hp12(SB);A	68a,G;A	64a,F;E(F)(G*1),G;E	20(G),G;A	G,G;B	72a,H;v$0,(H)(G*1)
A	l2+16(FP),M
B	H,G;a2:A	M,I;A	F,(G)(I*1);T$4,F;Q(F)(G*1),F;J$64,F;A$262,F;A$6,I;u	I,F;U	a5;a3:V	D,D
A D,r0+24(FP)
Y
a4:A$1,F;a5:E	8(M),I;A	F,(G)(I*1);V	D,D
A D,r0+24(FP)
Y

TEXT ·Fn9746(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C	I,G;j	G,$14;AT	af;Ad ·Fn9746_jt13(SB),D;U(D)(G*8);f$0x0F;f$0x1F;f$0x80;AC$0x2D705359;f$0x0F;f$0x1F;f$0x80;AC$0xD28FACA6;U a0;f$0x0F;f$0x1F;f$0x80;AC$0x2D73697C;f$0x0F;f$0x1F;f$0x80;AC$0xD28C9683;U a1;f$0x0F;f$0x1F;f$0x80;AC$0x2D81D5E3;f$0x0F;f$0x1F;f$0x80;AC$0xD27E2A1C;U a2;f$0x0F;f$0x1F;f$0x80;AC$0x2D81E6E1;f$0x0F;f$0x1F;f$0x80;AC$0xD27E191E;U a3;f$0x0F;f$0x1F;f$0x80;AC$0x2D84E8A0;f$0x0F;f$0x1F;f$0x80;AC$0xD27B175F;U a4;f$0x0F;f$0x1F;f$0x80;AC$0x2D7BDC97;f$0x0F;f$0x1F;f$0x80;AC$0xD2842368;U a5;f$0x0F;f$0x1F;f$0x80;AC$0x2D7BD931;f$0x0F;f$0x1F;f$0x80;AC$0xD28426CE;U a6;f$0x0F;f$0x1F;f$0x80;AC$0x2D7EEF54;f$0x0F;f$0x1F;f$0x80;AC$0xD28110AB;U a7;f$0x0F;f$0x1F;f$0x80;AC$0x2D7EE522;f$0x0F;f$0x1F;f$0x80;AC$0xD2811ADD;U a8;f$0x0F;f$0x1F;f$0x80;AC$0x2D8D5F21;f$0x0F;f$0x1F;f$0x80;AC$0xD272A0DE;U a9;f$0x0F;f$0x1F;f$0x80;AC$0x2D9045B0;f$0x0F;f$0x1F;f$0x80;AC$0xD26FBA4F;U aa;f$0x0F;f$0x1F;f$0x80;AC$0x45A22FB9;f$0x0F;f$0x1F;f$0x80;AC$0xBA5DD046;U ab;f$0x0F;f$0x1F;f$0x80;AC$0x45A83F1C;f$0x0F;f$0x1F;f$0x80;AC$0xBA57C0E3;U ac;f$0x0F;f$0x1F;f$0x80;AC$0x45AD902F;f$0x0F;f$0x1F;f$0x80;AC$0xBA526FD0;U ad;f$0x0F;f$0x1F;f$0x80;AC$0x45AA8957;f$0x0F;f$0x1F;f$0x80;AC$0xBA5576A8;U ae;a0:A$48,F;U	ag;a1:A$49,D
A D,r0+16(FP)
Y
a2:A$50,D
A D,r0+16(FP)
Y
a3:A$51,D
A D,r0+16(FP)
Y
a4:A$52,D
A D,r0+16(FP)
Y
a5:A$53,D
A D,r0+16(FP)
Y
a6:A$54,D
A D,r0+16(FP)
Y
a7:A$55,D
A D,r0+16(FP)
Y
a8:A$56,D
A D,r0+16(FP)
Y
a9:A$57,D
A D,r0+16(FP)
Y
aa:K	F,$1;A$97,D;A$65,F;Ac	F,D
A D,r0+16(FP)
Y
ab:K	F,$1;A$98,D;A$66,F;Ac	F,D
A D,r0+16(FP)
Y
ac:K	F,$1;A$99,D;A$67,F;Ac	F,D
A D,r0+16(FP)
Y
ad:K	F,$1;A$100,D;A$68,F;Ac	F,D
A D,r0+16(FP)
Y
ae:K	F,$1;A$101,D;A$69,F;Ac	F,D
A D,r0+16(FP)
Y
af:K	F,$1;A$102,F;A$70,G;Ac	G,F;ag:A	F,D
A D,r0+16(FP)
Y

TEXT ·Fn9794(SB),$88-28
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
AI	AL,(D);J	I,I;R	a0;A$2,D;U	ah;a0:J	F,F;AY	DL;Q	DL,G;J	M,M;AU	R9B;Q	R9B,S;K	G,S;R	a1;A$2,D;U	ah;a1:B	32(D),G;B	·_consts+520(SB),S;A(S)(G*1),S;J	S,S;R	a2;V	S,S;U	a6;a2:B	·_consts+528(SB),S;A(S)(G*1),S;J	S,S;R	a3;V	S,S;U	a6;a3:B	·_consts+536(SB),S;A(S)(G*1),S;J	S,S;R	a4;V	S,S;U	a6;a4:B	·_consts+544(SB),S;A(S)(G*1),S;J	S,S;R	a5;V	S,S;U	a6;a5:B	·_consts+552(SB),S;A(S)(G*1),S;J	S,S;AU	R9B;Q	R9B,S;a6:K	S,$1;X	a7;A$10,D;U	ah;a7:
B	D,m+0(FP)
K	M,F;A$0,S;Al	F,S;J	S,S;X	ai;A	F,S;Q(S)(G*1),S;K	S,$91;R	ac;A	M,S;r	F,M;K	M,$2;AN	a8;A$1,D;U	ah;a8:AF	S;A	S,P;Q(P)(G*1),P;K	P,$93;X	a9;A$1,D;U	ah;a9:E	1(F),P;K	P,S;AH	aa;A$1,D;U	ah;aa:A	P,W;Q(W)(G*1),G;AM$32,G;K	G,$118;R	ab;A$2,G;U	ag;ab:A$1,G;U	ag;ac:A	80(D),G;E-16(G),S;A	S,80(D);J	F,F;R	ad;V	H,H;U	af;ad:J	M,M;R	ae;V	H,H;U	af;ae:
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	G,76a;E-4(G),I;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn9754(SB);C 24a,D;J	D,D;AY	DL;Q	DL,G
B	m+0(FP),D
A	l1+12(FP),F
A	l0+8(FP),I
A	l2+16(FP),M
A	G,H;A	76a,G;af:A	G,80(D);J	H,H;A$3,G;A$0,S;u	S,G;A	F,P;A	M,S;ag:A	G,F;A	P,M;A	S,H;A$23633176,N;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn9795(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;R	aj;ah:
A D,r0+24(FP)
Y
ai:A	M,H;A$23633176,N;A	F,M;A$3,F;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn9795(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;X	ak;aj:V	D,D
A D,r0+24(FP)
Y
ak:
A D,r0+24(FP)
Y

TEXT ·Fn9839(SB),$64-12
L
B m+0(FP),D
C l0+8(FP),I
A	80(D),H;A	96(D),M;A	H,N;r	M,H;K	H,$65536;AN	a0;O Hp13(SB);U	ac;a0:
B	D,m+0(FP)
A	I,l0+8(FP)
B	32(D),H;E-32(N),M;A	M,80(D);E	12(I),M;A(M)(H*1),M;A	M,N;Q(N)(H*1),N;K	N,$1;X	a4;E	32(I),N;T$104,M;A(M)(H*1),F;A(N)(H*1),M;J	F,F;X	a2;A	M,52a;T$20,F;A$8800854,I;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn37990(SB);C 16a,D;J	D,D;R	a1
B	m+0(FP),D
A	l0+8(FP),I
U	a4;a1:
B	m+0(FP),D
B	32(D),H
A	l0+8(FP),I
A	52a,M;a2:J	M,M;X	a3;E	12(M),N;A(H)(N*1),N;J	N,N;X	a3;A	N,N;Q(H)(N*1),N;K	N,$1;X	a3;A	M,M;A(H)(M*1),M;J	M,M;X	a3;T$24,M;Q(H)(M*1),M;K	M,$101;X	a4;a3:B	·_consts+560(SB),M;k	M,H;C(H),H;B	64(D),M;j	M,H;y	ab;B	56(D),M;AA$4,H;B(H)(M*1),N;B	8(H)(M*1),G;B	Ty2(SB),H;j	N,H;R	aa;B(G),F;n$-24;O	F;n$24
B	m+0(FP),F
K	40(F),$0;R	a5;U	a7;a4:B D,(c);A I,8a;O ·gcasmFwdFn9848(SB)
B	m+0(FP),D
K	40(D),$0;R	a5;B	32(D),H;k	·_consts+560(SB),H;C(H),H;B	64(D),M;j	M,H;y	a9;B	56(D),M;AA$4,H;B(H)(M*1),N;B	8(H)(M*1),G;B	Ty2(SB),I;j	N,I;R	a8;B(G),F
A	l0+8(FP),I
n$-24;O	F;n$24
B	m+0(FP),D
K	40(D),$0;R	a5;B	32(D),G
A	l0+8(FP),I
E	8(I),H;A(H)(G*1),F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn9849(SB)
B	m+0(FP),G
K	40(G),$0;X	a6;a5:
Y
a6:B	G,F;a7:T$32,80(F)
Y
a8:B	N,D;B	Ty1(SB),F;O	Tsig(SB);a9:O	Tbnd(SB);aa:B	N,D;B	H,I;B	Ty1(SB),F;O	Tsig(SB);ab:O	Tbnd(SB);ac:U	ac

TEXT ·Fn986(SB),$88-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
A	80(D),F;A	F,56a;T$-16,F;A	F,64a;A	F,80(D);B D,(c);A I,8a;O ·gcasmFwdFn13540(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a3;A	D,I;B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn13279(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;R	a3;A	D,60a;B	32(F),G
A	l0+8(FP),H
E-16(H),N;A	N,N;A(N)(G*1),S;J	S,S;R	a0;B	N,72a;E-8(H),M;A	M,M;A(M)(G*1),I;T$-12,H;A	H,H;A(G)(H*1),G;B	F,D;A	G,F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn1051(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;R	a3;B	32(G),H;B	72a,N;A	D,(H)(N*1);B	G,F;B	H,G;A	D,S;A	60a,D
A	l0+8(FP),H
a0:A	64a,M;A	M,N;B	N,72a;A	S,(G)(N*1);E	4(S),P;Q(G)(P*1),P;AE$6,P;AD	a1;A$6,I;U	a2;a1:A	S,S;t(G)(S*1);A$262,I;a2:A	56a,H;T$-8,H;A	H,68a;A	I,(G)(H*1);B	·_consts+40(SB),H;A(H)(G*1),H;T$92,H;A(H)(G*1),G;A	D,I;B	F,D;A	G,F;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13286(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),G;A	68a,N;A$4,(G)(N*1)
A	l0+8(FP),N
T$-12,N;A	N,N;A(G)(N*1),N;B	72a,S;B	N,(G)(S*1);A	60a,I;A$8956244,F;A$5,M;A	64a,H;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn13293(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;X	a4;a3:V	D,D
A D,r0+16(FP)
Y
a4:A	56a,F;A	F,80(G);A	60a,D
A D,r0+16(FP)
Y

TEXT ·Fn9881(SB),$88-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(D),G;A	80(D),N;A	N,68a;E-32(N),S;A	S,80(D);A	I,P;A(P)(G*1),P;K	P,$1;X	a1;K	P,$2;R	a0
A	I,l0+8(FP)
E-4(N),H;A	M,(G)(H*1);B	·_consts+568(SB),H;A(H)(G*1),H;E-8(N),S;A	H,(G)(S*1);B	·_consts+576(SB),H;B(H)(G*1),H;E-16(N),S;A	S,76a;B	H,(G)(S*1);B	·_consts+584(SB),H;B(H)(G*1),H;E-24(N),S;A	S,72a;B	H,(G)(S*1);E-24(N),I;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn9947(SB)
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),G
A	l0+8(FP),H
T$8,H;A(H)(G*1),I;A	76a,H;A(H)(G*1),F;A	72a,H;A(H)(G*1),M;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn15033(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;R	a3;B	32(D),F;A	76a,G;A(G)(F*1),I;J	I,I;X	a2;B D,(c);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
U	a2;a0:E	12(I),P;A(P)(G*1),P;A	S,W;A	P,(G)(W*1);A$7,I;V	F,F;A$9296876,M;A$9567204,H;A	S,N;B D,(c);A I,8a;A F,12a;A M,16a;A H,20a;A N,24a;O ·gcasmFwdFn9927(SB)
B	m+0(FP),G
K	40(G),$0;R	a3;B	G,D;U	a2;a1:E-4(N),H;A	M,(G)(H*1);E	4(I),H;A(H)(G*1),I;B D,(c);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn38011(SB);C 24a,D
B	m+0(FP),G
K	40(G),$0;R	a3;B	G,D;a2:A	68a,F;A	F,80(D)
Y
a3:
Y

TEXT ·Fn9903(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;J	F,F;R	a0;V	H,H;U	a8;a0:A	I,H;Q(G)(H*1),H;J	H,H;R	a1;V	H,H;A$8866974,S;U	a7;a1:E	1(I),M;E-1(F),N;A$8866974,D;U	a3;a2:t	M;AF	N;A	S,D;a3:A	D,S;Q(S)(G*1),S;K	H,S;R	a6;J	S,S;X	a5;J	N,N;X	a4;A	M,H;Q(H)(G*1),H;E	1(D),S;J	H,H;R	a2;V	H,H;U	a7;a4:A	D,S;U	a7;a5:A	D,S;U	a7;a6:A	D,S;a7:A	S,M;Q(M)(G*1),M;r	M,H;a8:J	H,H;X	ab;J	F,F;R	a9;V	H,H;U	ai;a9:A	I,H;Q(G)(H*1),H;J	H,H;R	aa;V	H,H;A$8690115,S;U	ah;aa:E	1(I),M;E-1(F),N;A$8690115,D;U	ad;ab:A$1,D
A D,r0+16(FP)
Y
ac:t	M;AF	N;A	S,D;ad:A	D,S;Q(S)(G*1),S;K	H,S;R	ag;J	S,S;X	af;J	N,N;X	ae;A	M,H;Q(H)(G*1),H;E	1(D),S;J	H,H;R	ac;V	H,H;U	ah;ae:A	D,S;U	ah;af:A	D,S;U	ah;ag:A	D,S;ah:A	S,M;Q(M)(G*1),M;r	M,H;ai:J	H,H;X	al;J	F,F;R	aj;V	H,H;U	at;aj:A	I,H;Q(G)(H*1),H;J	H,H;R	ak;V	H,H;A$8965893,S;U	as;ak:E	1(I),M;E-1(F),N;A$8965893,D;U	ao;al:A$1,D;am:B	·_consts+592(SB),F;AM	D,(G)(F*1);A$1,D
A D,r0+16(FP)
Y
an:t	M;AF	N;A	S,D;ao:A	D,S;Q(S)(G*1),S;K	H,S;R	ar;J	S,S;X	aq;J	N,N;X	ap;A	M,H;Q(H)(G*1),H;E	1(D),S;J	H,H;R	an;V	H,H;U	as;ap:A	D,S;U	as;aq:A	D,S;U	as;ar:A	D,S;as:A	S,M;Q(M)(G*1),M;r	M,H;at:J	H,H;X	aw;J	F,F;R	au;V	H,H;U	b3;au:A	I,H;Q(G)(H*1),H;J	H,H;R	av;V	H,H;A$8835718,S;U	b2;av:E	1(I),M;E-1(F),N;A$8835718,D;U	ay;aw:A$2,D;U	am;ax:t	M;AF	N;A	S,D;ay:A	D,S;Q(S)(G*1),S;K	H,S;R	b1;J	S,S;X	b0;J	N,N;X	az;A	M,H;Q(H)(G*1),H;E	1(D),S;J	H,H;R	ax;V	H,H;U	b2;az:A	D,S;U	b2;b0:A	D,S;U	b2;b1:A	D,S;b2:A	S,M;Q(M)(G*1),M;r	M,H;b3:J	H,H;X	b6;J	F,F;R	b4;V	H,H;U	bd;b4:A	I,H;Q(G)(H*1),H;J	H,H;R	b5;V	H,H;A$8542833,S;U	bc;b5:E	1(I),M;E-1(F),N;A$8542833,D;U	b8;b6:A$4,D;U	am;b7:t	M;AF	N;A	S,D;b8:A	D,S;Q(S)(G*1),S;K	H,S;R	bb;J	S,S;X	ba;J	N,N;X	b9;A	M,H;Q(H)(G*1),H;E	1(D),S;J	H,H;R	b7;V	H,H;U	bc;b9:A	D,S;U	bc;ba:A	D,S;U	bc;bb:A	D,S;bc:A	S,M;Q(M)(G*1),M;r	M,H;bd:J	H,H;X	bg;J	F,F;R	be;V	H,H;U	bn;be:A	I,H;Q(G)(H*1),H;J	H,H;R	bf;V	H,H;A$8942718,S;U	bm;bf:E	1(I),M;E-1(F),N;A$8942718,D;U	bi;bg:A$8,D;U	am;bh:t	M;AF	N;A	S,D;bi:A	D,S;Q(S)(G*1),S;K	H,S;R	bl;J	S,S;X	bk;J	N,N;X	bj;A	M,H;Q(H)(G*1),H;E	1(D),S;J	H,H;R	bh;V	H,H;U	bm;bj:A	D,S;U	bm;bk:A	D,S;U	bm;bl:A	D,S;bm:A	S,M;Q(M)(G*1),M;r	M,H;bn:J	H,H;X	bq;J	F,F;X	bp;A	I,H;Q(G)(H*1),H;J	H,H;X	bo;t	I;AF	F;A$8993585,D;U	bv;bo:A$8993585,D;V	F,F;U	bt;bp:V	D,D;U	br;bq:A$16,D;U	am;br:J	D,D;R	bs;A$32,D;U	am;bs:V	D,D
A D,r0+16(FP)
Y
bt:A	D,I;Q(I)(G*1),I;r	I,F;A	F,D;U	br;bu:t	I;AF	F;A	M,D;bv:A	D,M;Q(M)(G*1),M;K	H,M;R	by;J	M,M;X	bx;J	F,F;X	bw;A	I,H;Q(H)(G*1),H;E	1(D),M;J	H,H;R	bu;V	H,H;U	bz;bw:A	D,M;U	bz;bx:A	D,M;U	bz;by:A	D,M;bz:A	M,D;A	H,F;U	bt

TEXT ·Fn9936(SB),$104-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	I,H;A(H)(G*1),M;K	F,M;AH	a5;E	8(I),N;Q(N)(G*1),N;J	N,N;X	a5;E	1(F),N;A	N,S;s$3,N;A	M,P;s$3,M;J$7,S;AU	R11B;Q	R11B,W;T	W,N;J$7,P;AU	R11B;Q	R11B,W;T	W,M;K	M,N;X	a4
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
B	H,80a;A	P,76a;A	S,72a;A	N,56a;A	M,52a;A	N,I;B D,(c);A I,8a;O ·gcasmFwdFn38022(SB);C 16a,D;A	D,64a
B	m+0(FP),F
B	32(F),G;J	D,D;X	a0;E-4(D),H;A	H,H;Q(H)(G*1),H;J$3,H;X	a0;A	56a,M;J	M,M;X	a0;B	G,88a;A	D,I;B	F,D;V	F,F;B D,(c);A I,8a;A F,12a;A M,16a;O Hp20(SB);A	64a,D
B	m+0(FP),F
B	88a,G;a0:
A	l0+8(FP),H
E	4(H),N;A	N,68a;A(N)(G*1),I;A	76a,S;J	S,S;X	a1;J	I,I;X	a3;A	52a,M;J	M,M;X	a2;A	I,60a;A	D,G;B	F,D;A	I,H;A	G,I;A	H,F;B D,(c);A I,8a;A F,12a;A M,16a;O Hp12(SB)
B	m+0(FP),F
A	60a,I;U	a2;a1:J	I,I;X	a3;a2:B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),G;A	64a,D
A	l0+8(FP),H
A	68a,N;a3:A	D,(G)(N*1)
A	l1+12(FP),F
A	H,I;B	80a,H;A	72a,S;a4:A	S,(G)(H*1);a5:E	4(I),D;A	F,I;s$3,I;T(G)(D*1),I;A	I,D;Q(G)(D*1),I;C	I,I;l$7,F;A$1,H;z	F,H;C	H,H;ORQ	H,I;v	BL,(G)(D*1)
Y

TEXT ·Fn9937(SB),$104-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	I,H;A(H)(G*1),M;K	F,M;AH	a5;E	8(I),N;Q(N)(G*1),N;J	N,N;X	a5;E	1(F),N;A	N,S;s$3,N;A	M,P;s$3,M;J$7,S;AU	R11B;Q	R11B,W;T	W,N;J$7,P;AU	R11B;Q	R11B,W;T	W,M;K	M,N;X	a4
B	D,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
B	H,80a;A	P,76a;A	S,72a;A	N,56a;A	M,52a;A	N,I;B D,(c);A I,8a;O ·gcasmFwdFn38022(SB);C 16a,D;A	D,64a
B	m+0(FP),F
B	32(F),G;J	D,D;X	a0;E-4(D),H;A	H,H;Q(H)(G*1),H;J$3,H;X	a0;A	56a,M;J	M,M;X	a0;B	G,88a;A	D,I;B	F,D;V	F,F;B D,(c);A I,8a;A F,12a;A M,16a;O Hp20(SB);A	64a,D
B	m+0(FP),F
B	88a,G;a0:
A	l0+8(FP),H
E	4(H),N;A	N,68a;A(N)(G*1),I;A	76a,S;J	S,S;X	a1;J	I,I;X	a3;A	52a,M;J	M,M;X	a2;A	I,60a;A	D,G;B	F,D;A	I,H;A	G,I;A	H,F;B D,(c);A I,8a;A F,12a;A M,16a;O Hp12(SB)
B	m+0(FP),F
A	60a,I;U	a2;a1:J	I,I;X	a3;a2:B	F,D;B D,(c);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),G;A	64a,D
A	l0+8(FP),H
A	68a,N;a3:A	D,(G)(N*1)
A	l1+12(FP),F
A	H,I;B	80a,H;A	72a,S;a4:A	S,(G)(H*1);a5:E	4(I),D;A	F,I;s$3,I;T(G)(D*1),I;A	I,D;Q(G)(D*1),I;l$7,F;A$-2,H;Am	F,H;l	I,H;v	SIB,(G)(D*1)
Y

TEXT ·Fn9943(SB),$80-16
L
B m+0(FP),D
C l0+8(FP),I
C l1+12(FP),F
B	32(D),G;A	F,H;E	8(F),N;E	4(I),S;A	S,60a;A(S)(G*1),P;A(H)(G*1),M;A	M,52a;A(N)(G*1),F;A	F,48a;J	P,P;X	a0;A	I,H;A(G)(H*1),H;J	H,H;X	a0;E-1(P),N;E(H)(M*1),W;K	N,W;AD	a2;a0:
B	D,m+0(FP)
E	8(I),H;A	H,56a;A(G)(H*1),I;E(P)(M*1),F;E	1024(F),F;B D,(c);A I,8a;A F,12a;O ·gcasmFwdFn38025(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;A	56a,M;A	D,(H)(M*1);A	60a,M;A(M)(H*1),N;A	52a,S;E(N)(S*1),N;E	1024(N),N;A	N,(H)(M*1)
A	l0+8(FP),M
A	M,N;A(N)(H*1),N;J	N,N;X	a1;A	48a,F;A	M,I;A	S,M;A	D,P;B	G,D;B	H,G;A	N,H;A	P,N;U	a3;a1:A	D,N;v$0,(H)(N*1);A	48a,F;A	M,I;A	S,M;A	D,N;B	G,D;B	H,G;V	H,H;U	a3;a2:E	8(I),N;A(G)(N*1),N;a3:J	M,M;X	a4;B	G,64a;E(H)(N*1),I;B D,(c);A I,8a;A F,12a;A M,16a;O Hp12(SB);B	64a,G
A	l0+8(FP),I
A	52a,M;a4:E	8(I),D;A(G)(D*1),D;A	I,F;T(G)(F*1),D;T	M,D;A	D,D;v$0,(G)(D*1);T	M,(G)(F*1)
Y

DATA ·gcf64_c097d20000000000+0(SB)/8,$0xc097d20000000000
GLOBL ·gcf64_c097d20000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4194997000000000+0(SB)/8,$0x4194997000000000
GLOBL ·gcf64_4194997000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c3e0000000000000+0(SB)/8,$0xc3e0000000000000
GLOBL ·gcf64_c3e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_43e0000000000000+0(SB)/8,$0x43e0000000000000
GLOBL ·gcf64_43e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_408f400000000000+0(SB)/8,$0x408f400000000000
GLOBL ·gcf64_408f400000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fe0000000000000+0(SB)/8,$0x3fe0000000000000
GLOBL ·gcf64_3fe0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_bfd0000000000000+0(SB)/8,$0xbfd0000000000000
GLOBL ·gcf64_bfd0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ff0000000000000+0(SB)/8,$0x3ff0000000000000
GLOBL ·gcf64_3ff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c1e0000000000000+0(SB)/8,$0xc1e0000000000000
GLOBL ·gcf64_c1e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41e0000000000000+0(SB)/8,$0x41e0000000000000
GLOBL ·gcf64_41e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_43846a3eddf8cd80+0(SB)/8,$0x43846a3eddf8cd80
GLOBL ·gcf64_43846a3eddf8cd80(SB),RODATA|NOPTR,$8
DATA ·gcf64_c384763b62073280+0(SB)/8,$0xc384763b62073280
GLOBL ·gcf64_c384763b62073280(SB),RODATA|NOPTR,$8
TEXT ·Fn11500_jtpc(SB),NOSPLIT,$0-8
Ad ·Fn11500(SB),D
B D,ret+0(FP)
Y
TEXT ·Fn11508_jtpc(SB),NOSPLIT,$0-8
Ad ·Fn11508(SB),D
B D,ret+0(FP)
Y
TEXT ·Fn13002_jtpc(SB),NOSPLIT,$0-8
Ad ·Fn13002(SB),D
B D,ret+0(FP)
Y
TEXT ·Fn2248_jtpc(SB),NOSPLIT,$0-8
Ad ·Fn2248(SB),D
B D,ret+0(FP)
Y
TEXT ·Fn9746_jtpc(SB),NOSPLIT,$0-8
Ad ·Fn9746(SB),D
B D,ret+0(FP)
Y
